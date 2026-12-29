//go:build !arm64 && !amd64

package p18

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/guest/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p17"
	"unsafe"
)

func Fn1141(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var cF, w, x, cG, cH, aZ, v, a0, a1, a2, a3, a4, S, a5, cI, a6 int32
	var cJ, T, b, a7, U, V, cK, cL, cM, a8, a9, cN, W, y, ba, bb int32
	var c, bc, X, Y, cO, cP, cQ, bd, be, cR, Z, z, bf, bg, d, bh int32
	var aa, ab, cS, cT, cU, bi, bj, cV, ac, A, bk, bl, e, bm, ad, ae int32
	var cW, cX, cY, bn, bo, cZ, af, B, bp, bq, f, br, ag, ah, c0, c1 int32
	var c2, bs, bt, c3, ai, C, bu, bv, g, bw, aj, ak, c4, c5, c6, bx int32
	var by, c7, al, D, bz, bA, h, bB, am, an, c8, c9, da, bC, bD, db int32
	var ao, E, bE, bF, i, bG, ap, aq, dc, dd, de, bH, bI, df, ar, F int32
	var bJ, bK, j, bL, as, at, dg, dh, di, bM, bN, dj, au, G, bO, bP int32
	var k, bQ, av, aw, dk, dl, dm, bR, bS, dn, ax, H, bT, bU, l, bV int32
	var ay, az, do, dp, dq, bW, bX, dr, aA, I, bY, bZ, n, b0, aB, aC int32
	var ds, dt, du, b1, b2, dv, aD, J, b3, b4, o, b5, aE, aF, dw, dx int32
	var dy, b6, b7, dz, aG, K, b8, b9, p, ca, aH, aI, dA, dB, dC, cb int32
	var cc, dD, aJ, L, cd, ce, q, cf, aK, aL, dE, dF, dG, cg, ch, dH int32
	var aM, N, ci, cj, r, ck, aN, aO, dI, dJ, dK, cl, cm, dL, aP, O int32
	var cn, co, s, cp, aQ, aR, dM, dN, dO, cq, cr, dP, aS, P, cs, ct int32
	var t, cu, aT, aU, dQ, dR, dS, cv, cw, dT, aV, Q, cx, cy, u, cz int32
	var aW, aX, dU, dV, dW, cA, cB, dX, aY, R, cC, cD int32
	var cE int64
	cF = 0
	w = *(*int32)(unsafe.Add(a, _consts[0]))
	x = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[1])))
	if x == cF {
		goto af
	}
	cG = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[1]))) = cG
	cH = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[2])))
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[2]))) = cH + -1
	Fn2197(m, x)
	a = m.M
	v = x
ag:
	a0 = 0
	a1 = *(*int32)(unsafe.Add(a, _consts[0]))
	a2 = *(*int32)(unsafe.Add(a, uint32(a1+3836)))
	a3 = a2 + 4
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	S = v + -8
	*(*int32)(unsafe.Add(a, uint32(a4))) = S
	a5 = v + -4
	cI = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a4 | cI&3
	*(*int32)(unsafe.Add(a, uint32(v+28))) = a0
	*(*int32)(unsafe.Add(a, uint32(v+24))) = 20193444
	*(*int64)(unsafe.Add(a, uint32(v+16))) = 0
	*(*int32)(unsafe.Add(a, uint32(v+8))) = a0
	a6 = a1 + 3824
	cJ = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = cJ + 1
	*(*int32)(unsafe.Add(a, uint32(S))) = a2
	*(*int32)(unsafe.Add(a, uint32(a3))) = S
	T = v
ah:
	*(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[3]))) = T
	if T != 0 {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 16952822
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 16914583
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	return
af:
	aZ = Fn4220(m, 20190240)
	a = m.M
	if aZ != 0 {
		v = aZ
		goto ag
	}
	Fn1777(m, 20193444)
	a = m.M
	T = 0
	goto ah
ai:
	b = Fn1648(m, 6)
	a = m.M
	if b == 0 {
		goto a
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[3])))
	U = *(*int32)(unsafe.Add(a, _consts[4]))
	V = *(*int32)(unsafe.Add(a, uint32(a7+4)))
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(V+87))))
	if cK&32 != 0 {
		goto aj
	}
	if V == 20193232 {
		goto ak
	}
	cL = Fn2627(m, V, 20193232)
	a = m.M
	if cL == 0 {
		goto al
	}
ak:
	cM = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4116(m, cM, 16792923)
	a = m.M
	W = -1
t:
	y = *(*int32)(unsafe.Add(a, uint32(b)))
	if W == 0 {
		goto am
	}
	if 1073741823 < y {
		goto a
	}
	ba = y + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = ba
	if ba != 0 {
		goto a
	}
	Fn2144(m, b)
	a = m.M
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 17010832
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 16914583
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	return
am:
	if 1073741823 < y {
		goto u
	}
	bb = y + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = bb
	if bb != 0 {
		goto u
	}
	Fn2144(m, b)
	a = m.M
u:
	c = Fn1648(m, 7)
	a = m.M
	if c == 0 {
		goto b
	}
	bc = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[3])))
	X = *(*int32)(unsafe.Add(a, _consts[4]))
	Y = *(*int32)(unsafe.Add(a, uint32(bc+4)))
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(Y+87))))
	if cO&32 != 0 {
		goto an
	}
	if Y == 20193232 {
		goto ao
	}
	cP = Fn2627(m, Y, 20193232)
	a = m.M
	if cP == 0 {
		goto ap
	}
ao:
	cQ = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4116(m, cQ, 16792923)
	a = m.M
	Z = -1
v:
	z = *(*int32)(unsafe.Add(a, uint32(c)))
	if Z == 0 {
		goto aq
	}
	if 1073741823 < z {
		goto b
	}
	bf = z + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bf
	if bf != 0 {
		goto b
	}
	Fn2144(m, c)
	a = m.M
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 17010832
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 16914583
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	return
aj:
	a8 = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < a8 {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = a8 + 1
ar:
	a9 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < a9 {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = a9 + 1
as:
	cN = Fn1792(m, a7, b, U)
	a = m.M
	W = cN
	goto t
al:
	Fn4147(m, 16960634, 2799)
	a = m.M
	W = -1
	goto t
aq:
	if 1073741823 < z {
		goto w
	}
	bg = z + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bg
	if bg != 0 {
		goto w
	}
	Fn2144(m, c)
	a = m.M
w:
	d = Fn1648(m, 26)
	a = m.M
	if d == 0 {
		goto c
	}
	bh = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[3])))
	aa = *(*int32)(unsafe.Add(a, _consts[4]))
	ab = *(*int32)(unsafe.Add(a, uint32(bh+4)))
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(ab+87))))
	if cS&32 != 0 {
		goto at
	}
	if ab == 20193232 {
		goto au
	}
	cT = Fn2627(m, ab, 20193232)
	a = m.M
	if cT == 0 {
		goto av
	}
au:
	cU = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4116(m, cU, 16792923)
	a = m.M
	ac = -1
x:
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	if ac == 0 {
		goto aw
	}
	if 1073741823 < A {
		goto c
	}
	bk = A + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bk
	if bk != 0 {
		goto c
	}
	Fn2144(m, d)
	a = m.M
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 17010832
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 16914583
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	return
an:
	bd = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bd {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bd + 1
ax:
	be = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < be {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = be + 1
ay:
	cR = Fn1792(m, bc, c, X)
	a = m.M
	Z = cR
	goto v
ap:
	Fn4147(m, 16960634, 2799)
	a = m.M
	Z = -1
	goto v
aw:
	if 1073741823 < A {
		goto y
	}
	bl = A + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bl
	if bl != 0 {
		goto y
	}
	Fn2144(m, d)
	a = m.M
y:
	e = Fn1648(m, 6)
	a = m.M
	if e == 0 {
		goto d
	}
	bm = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[3])))
	ad = *(*int32)(unsafe.Add(a, _consts[4]))
	ae = *(*int32)(unsafe.Add(a, uint32(bm+4)))
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(ae+87))))
	if cW&32 != 0 {
		goto az
	}
	if ae == 20193232 {
		goto aA
	}
	cX = Fn2627(m, ae, 20193232)
	a = m.M
	if cX == 0 {
		goto aB
	}
aA:
	cY = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4116(m, cY, 16792923)
	a = m.M
	af = -1
z:
	B = *(*int32)(unsafe.Add(a, uint32(e)))
	if af == 0 {
		goto aC
	}
	if 1073741823 < B {
		goto d
	}
	bp = B + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bp
	if bp != 0 {
		goto d
	}
	Fn2144(m, e)
	a = m.M
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 17010832
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 16914583
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	return
at:
	bi = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bi {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bi + 1
aD:
	bj = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < bj {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = bj + 1
aE:
	cV = Fn1792(m, bh, d, aa)
	a = m.M
	ac = cV
	goto x
av:
	Fn4147(m, 16960634, 2799)
	a = m.M
	ac = -1
	goto x
aC:
	if 1073741823 < B {
		goto A
	}
	bq = B + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bq
	if bq != 0 {
		goto A
	}
	Fn2144(m, e)
	a = m.M
A:
	f = Fn1648(m, 64)
	a = m.M
	if f == 0 {
		goto e
	}
	br = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[3])))
	ag = *(*int32)(unsafe.Add(a, _consts[6]))
	ah = *(*int32)(unsafe.Add(a, uint32(br+4)))
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(ah+87))))
	if c0&32 != 0 {
		goto aF
	}
	if ah == 20193232 {
		goto aG
	}
	c1 = Fn2627(m, ah, 20193232)
	a = m.M
	if c1 == 0 {
		goto aH
	}
aG:
	c2 = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4116(m, c2, 16792923)
	a = m.M
	ai = -1
B:
	C = *(*int32)(unsafe.Add(a, uint32(f)))
	if ai == 0 {
		goto aI
	}
	if 1073741823 < C {
		goto e
	}
	bu = C + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bu
	if bu != 0 {
		goto e
	}
	Fn2144(m, f)
	a = m.M
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 17010832
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 16914583
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	return
az:
	bn = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bn {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = bn + 1
aJ:
	bo = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < bo {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = bo + 1
aK:
	cZ = Fn1792(m, bm, e, ad)
	a = m.M
	af = cZ
	goto z
aB:
	Fn4147(m, 16960634, 2799)
	a = m.M
	af = -1
	goto z
aI:
	if 1073741823 < C {
		goto C
	}
	bv = C + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bv
	if bv != 0 {
		goto C
	}
	Fn2144(m, f)
	a = m.M
C:
	g = Fn1648(m, 12)
	a = m.M
	if g == 0 {
		goto f
	}
	bw = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[3])))
	aj = *(*int32)(unsafe.Add(a, _consts[7]))
	ak = *(*int32)(unsafe.Add(a, uint32(bw+4)))
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(ak+87))))
	if c4&32 != 0 {
		goto aL
	}
	if ak == 20193232 {
		goto aM
	}
	c5 = Fn2627(m, ak, 20193232)
	a = m.M
	if c5 == 0 {
		goto aN
	}
aM:
	c6 = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4116(m, c6, 16792923)
	a = m.M
	al = -1
D:
	D = *(*int32)(unsafe.Add(a, uint32(g)))
	if al == 0 {
		goto aO
	}
	if 1073741823 < D {
		goto f
	}
	bz = D + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bz
	if bz != 0 {
		goto f
	}
	Fn2144(m, g)
	a = m.M
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 17010832
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 16914583
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	return
aF:
	bs = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bs {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = bs + 1
aP:
	bt = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < bt {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = bt + 1
aQ:
	c3 = Fn1792(m, br, f, ag)
	a = m.M
	ai = c3
	goto B
aH:
	Fn4147(m, 16960634, 2799)
	a = m.M
	ai = -1
	goto B
aO:
	if 1073741823 < D {
		goto E
	}
	bA = D + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bA
	if bA != 0 {
		goto E
	}
	Fn2144(m, g)
	a = m.M
E:
	h = Fn1648(m, 13)
	a = m.M
	if h == 0 {
		goto g
	}
	bB = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[3])))
	am = *(*int32)(unsafe.Add(a, _consts[8]))
	an = *(*int32)(unsafe.Add(a, uint32(bB+4)))
	c8 = int32(*(*uint8)(unsafe.Add(a, uint32(an+87))))
	if c8&32 != 0 {
		goto aR
	}
	if an == 20193232 {
		goto aS
	}
	c9 = Fn2627(m, an, 20193232)
	a = m.M
	if c9 == 0 {
		goto aT
	}
aS:
	da = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4116(m, da, 16792923)
	a = m.M
	ao = -1
F:
	E = *(*int32)(unsafe.Add(a, uint32(h)))
	if ao == 0 {
		goto aU
	}
	if 1073741823 < E {
		goto g
	}
	bE = E + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bE
	if bE != 0 {
		goto g
	}
	Fn2144(m, h)
	a = m.M
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 17010832
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 16914583
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	return
aL:
	bx = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bx {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = bx + 1
aV:
	by = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < by {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = by + 1
aW:
	c7 = Fn1792(m, bw, g, aj)
	a = m.M
	al = c7
	goto D
aN:
	Fn4147(m, 16960634, 2799)
	a = m.M
	al = -1
	goto D
aU:
	if 1073741823 < E {
		goto G
	}
	bF = E + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bF
	if bF != 0 {
		goto G
	}
	Fn2144(m, h)
	a = m.M
G:
	i = Fn1648(m, 14)
	a = m.M
	if i == 0 {
		goto h
	}
	bG = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[3])))
	ap = *(*int32)(unsafe.Add(a, _consts[9]))
	aq = *(*int32)(unsafe.Add(a, uint32(bG+4)))
	dc = int32(*(*uint8)(unsafe.Add(a, uint32(aq+87))))
	if dc&32 != 0 {
		goto aX
	}
	if aq == 20193232 {
		goto aY
	}
	dd = Fn2627(m, aq, 20193232)
	a = m.M
	if dd == 0 {
		goto aZ
	}
aY:
	de = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4116(m, de, 16792923)
	a = m.M
	ar = -1
H:
	F = *(*int32)(unsafe.Add(a, uint32(i)))
	if ar == 0 {
		goto a0
	}
	if 1073741823 < F {
		goto h
	}
	bJ = F + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bJ
	if bJ != 0 {
		goto h
	}
	Fn2144(m, i)
	a = m.M
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 17010832
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 16914583
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	return
aR:
	bC = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bC {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = bC + 1
a1:
	bD = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < bD {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = bD + 1
a2:
	db = Fn1792(m, bB, h, am)
	a = m.M
	ao = db
	goto F
aT:
	Fn4147(m, 16960634, 2799)
	a = m.M
	ao = -1
	goto F
a0:
	if 1073741823 < F {
		goto I
	}
	bK = F + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bK
	if bK != 0 {
		goto I
	}
	Fn2144(m, i)
	a = m.M
I:
	j = Fn1648(m, 15)
	a = m.M
	if j == 0 {
		goto i
	}
	bL = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[3])))
	as = *(*int32)(unsafe.Add(a, _consts[10]))
	at = *(*int32)(unsafe.Add(a, uint32(bL+4)))
	dg = int32(*(*uint8)(unsafe.Add(a, uint32(at+87))))
	if dg&32 != 0 {
		goto a3
	}
	if at == 20193232 {
		goto a4
	}
	dh = Fn2627(m, at, 20193232)
	a = m.M
	if dh == 0 {
		goto a5
	}
a4:
	di = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4116(m, di, 16792923)
	a = m.M
	au = -1
J:
	G = *(*int32)(unsafe.Add(a, uint32(j)))
	if au == 0 {
		goto a6
	}
	if 1073741823 < G {
		goto i
	}
	bO = G + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bO
	if bO != 0 {
		goto i
	}
	Fn2144(m, j)
	a = m.M
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 17010832
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 16914583
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	return
aX:
	bH = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bH {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = bH + 1
a7:
	bI = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < bI {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = bI + 1
a8:
	df = Fn1792(m, bG, i, ap)
	a = m.M
	ar = df
	goto H
aZ:
	Fn4147(m, 16960634, 2799)
	a = m.M
	ar = -1
	goto H
a6:
	if 1073741823 < G {
		goto K
	}
	bP = G + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bP
	if bP != 0 {
		goto K
	}
	Fn2144(m, j)
	a = m.M
K:
	k = Fn1648(m, 20)
	a = m.M
	if k == 0 {
		goto j
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[3])))
	av = *(*int32)(unsafe.Add(a, _consts[11]))
	aw = *(*int32)(unsafe.Add(a, uint32(bQ+4)))
	dk = int32(*(*uint8)(unsafe.Add(a, uint32(aw+87))))
	if dk&32 != 0 {
		goto a9
	}
	if aw == 20193232 {
		goto ba
	}
	dl = Fn2627(m, aw, 20193232)
	a = m.M
	if dl == 0 {
		goto bb
	}
ba:
	dm = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4116(m, dm, 16792923)
	a = m.M
	ax = -1
L:
	H = *(*int32)(unsafe.Add(a, uint32(k)))
	if ax == 0 {
		goto bc
	}
	if 1073741823 < H {
		goto j
	}
	bT = H + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bT
	if bT != 0 {
		goto j
	}
	Fn2144(m, k)
	a = m.M
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 17010832
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 16914583
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	return
a3:
	bM = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bM {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = bM + 1
bd:
	bN = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < bN {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = bN + 1
be:
	dj = Fn1792(m, bL, j, as)
	a = m.M
	au = dj
	goto J
a5:
	Fn4147(m, 16960634, 2799)
	a = m.M
	au = -1
	goto J
bc:
	if 1073741823 < H {
		goto M
	}
	bU = H + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bU
	if bU != 0 {
		goto M
	}
	Fn2144(m, k)
	a = m.M
M:
	l = Fn1648(m, 44)
	a = m.M
	if l == 0 {
		goto k
	}
	bV = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[3])))
	ay = *(*int32)(unsafe.Add(a, _consts[12]))
	az = *(*int32)(unsafe.Add(a, uint32(bV+4)))
	do = int32(*(*uint8)(unsafe.Add(a, uint32(az+87))))
	if do&32 != 0 {
		goto bf
	}
	if az == 20193232 {
		goto bg
	}
	dp = Fn2627(m, az, 20193232)
	a = m.M
	if dp == 0 {
		goto bh
	}
bg:
	dq = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4116(m, dq, 16792923)
	a = m.M
	aA = -1
N:
	I = *(*int32)(unsafe.Add(a, uint32(l)))
	if aA == 0 {
		goto bi
	}
	if 1073741823 < I {
		goto k
	}
	bY = I + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bY
	if bY != 0 {
		goto k
	}
	Fn2144(m, l)
	a = m.M
k:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 17010832
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 16914583
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	return
a9:
	bR = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bR {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = bR + 1
bj:
	bS = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < bS {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = bS + 1
bk:
	dn = Fn1792(m, bQ, k, av)
	a = m.M
	ax = dn
	goto L
bb:
	Fn4147(m, 16960634, 2799)
	a = m.M
	ax = -1
	goto L
bi:
	if 1073741823 < I {
		goto O
	}
	bZ = I + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bZ
	if bZ != 0 {
		goto O
	}
	Fn2144(m, l)
	a = m.M
O:
	n = Fn1648(m, 31)
	a = m.M
	if n == 0 {
		goto l
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[3])))
	aB = *(*int32)(unsafe.Add(a, _consts[13]))
	aC = *(*int32)(unsafe.Add(a, uint32(b0+4)))
	ds = int32(*(*uint8)(unsafe.Add(a, uint32(aC+87))))
	if ds&32 != 0 {
		goto bl
	}
	if aC == 20193232 {
		goto bm
	}
	dt = Fn2627(m, aC, 20193232)
	a = m.M
	if dt == 0 {
		goto bn
	}
bm:
	du = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4116(m, du, 16792923)
	a = m.M
	aD = -1
P:
	J = *(*int32)(unsafe.Add(a, uint32(n)))
	if aD == 0 {
		goto bo
	}
	if 1073741823 < J {
		goto l
	}
	b3 = J + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = b3
	if b3 != 0 {
		goto l
	}
	Fn2144(m, n)
	a = m.M
l:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 17010832
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 16914583
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	return
bf:
	bW = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bW {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = bW + 1
bp:
	bX = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < bX {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = bX + 1
bq:
	dr = Fn1792(m, bV, l, ay)
	a = m.M
	aA = dr
	goto N
bh:
	Fn4147(m, 16960634, 2799)
	a = m.M
	aA = -1
	goto N
bo:
	if 1073741823 < J {
		goto Q
	}
	b4 = J + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = b4
	if b4 != 0 {
		goto Q
	}
	Fn2144(m, n)
	a = m.M
Q:
	o = Fn1648(m, 54)
	a = m.M
	if o == 0 {
		goto m
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[3])))
	aE = *(*int32)(unsafe.Add(a, _consts[14]))
	aF = *(*int32)(unsafe.Add(a, uint32(b5+4)))
	dw = int32(*(*uint8)(unsafe.Add(a, uint32(aF+87))))
	if dw&32 != 0 {
		goto br
	}
	if aF == 20193232 {
		goto bs
	}
	dx = Fn2627(m, aF, 20193232)
	a = m.M
	if dx == 0 {
		goto bt
	}
bs:
	dy = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4116(m, dy, 16792923)
	a = m.M
	aG = -1
R:
	K = *(*int32)(unsafe.Add(a, uint32(o)))
	if aG == 0 {
		goto bu
	}
	if 1073741823 < K {
		goto m
	}
	b8 = K + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = b8
	if b8 != 0 {
		goto m
	}
	Fn2144(m, o)
	a = m.M
m:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 17010832
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 16914583
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	return
bl:
	b1 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < b1 {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = b1 + 1
bv:
	b2 = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < b2 {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = b2 + 1
bw:
	dv = Fn1792(m, b0, n, aB)
	a = m.M
	aD = dv
	goto P
bn:
	Fn4147(m, 16960634, 2799)
	a = m.M
	aD = -1
	goto P
bu:
	if 1073741823 < K {
		goto S
	}
	b9 = K + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = b9
	if b9 != 0 {
		goto S
	}
	Fn2144(m, o)
	a = m.M
S:
	p = Fn1648(m, 27)
	a = m.M
	if p == 0 {
		goto n
	}
	ca = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[3])))
	aH = *(*int32)(unsafe.Add(a, _consts[15]))
	aI = *(*int32)(unsafe.Add(a, uint32(ca+4)))
	dA = int32(*(*uint8)(unsafe.Add(a, uint32(aI+87))))
	if dA&32 != 0 {
		goto bx
	}
	if aI == 20193232 {
		goto by
	}
	dB = Fn2627(m, aI, 20193232)
	a = m.M
	if dB == 0 {
		goto bz
	}
by:
	dC = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4116(m, dC, 16792923)
	a = m.M
	aJ = -1
T:
	L = *(*int32)(unsafe.Add(a, uint32(p)))
	if aJ == 0 {
		goto bA
	}
	if 1073741823 < L {
		goto n
	}
	cd = L + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cd
	if cd != 0 {
		goto n
	}
	Fn2144(m, p)
	a = m.M
n:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 17010832
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 16914583
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	return
br:
	b6 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < b6 {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = b6 + 1
bB:
	b7 = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < b7 {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = b7 + 1
bC:
	dz = Fn1792(m, b5, o, aE)
	a = m.M
	aG = dz
	goto R
bt:
	Fn4147(m, 16960634, 2799)
	a = m.M
	aG = -1
	goto R
bA:
	if 1073741823 < L {
		goto U
	}
	ce = L + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ce
	if ce != 0 {
		goto U
	}
	Fn2144(m, p)
	a = m.M
U:
	q = Fn1648(m, 2)
	a = m.M
	if q == 0 {
		goto o
	}
	cf = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[3])))
	aK = *(*int32)(unsafe.Add(a, _consts[16]))
	aL = *(*int32)(unsafe.Add(a, uint32(cf+4)))
	dE = int32(*(*uint8)(unsafe.Add(a, uint32(aL+87))))
	if dE&32 != 0 {
		goto bD
	}
	if aL == 20193232 {
		goto bE
	}
	dF = Fn2627(m, aL, 20193232)
	a = m.M
	if dF == 0 {
		goto bF
	}
bE:
	dG = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4116(m, dG, 16792923)
	a = m.M
	aM = -1
V:
	N = *(*int32)(unsafe.Add(a, uint32(q)))
	if aM == 0 {
		goto bG
	}
	if 1073741823 < N {
		goto o
	}
	ci = N + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ci
	if ci != 0 {
		goto o
	}
	Fn2144(m, q)
	a = m.M
o:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 17010832
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 16914583
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	return
bx:
	cb = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cb {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = cb + 1
bH:
	cc = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < cc {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = cc + 1
bI:
	dD = Fn1792(m, ca, p, aH)
	a = m.M
	aJ = dD
	goto T
bz:
	Fn4147(m, 16960634, 2799)
	a = m.M
	aJ = -1
	goto T
bG:
	if 1073741823 < N {
		goto W
	}
	cj = N + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cj
	if cj != 0 {
		goto W
	}
	Fn2144(m, q)
	a = m.M
W:
	r = Fn1648(m, 63)
	a = m.M
	if r == 0 {
		goto p
	}
	ck = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[3])))
	aN = *(*int32)(unsafe.Add(a, _consts[16]))
	aO = *(*int32)(unsafe.Add(a, uint32(ck+4)))
	dI = int32(*(*uint8)(unsafe.Add(a, uint32(aO+87))))
	if dI&32 != 0 {
		goto bJ
	}
	if aO == 20193232 {
		goto bK
	}
	dJ = Fn2627(m, aO, 20193232)
	a = m.M
	if dJ == 0 {
		goto bL
	}
bK:
	dK = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4116(m, dK, 16792923)
	a = m.M
	aP = -1
X:
	O = *(*int32)(unsafe.Add(a, uint32(r)))
	if aP == 0 {
		goto bM
	}
	if 1073741823 < O {
		goto p
	}
	cn = O + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cn
	if cn != 0 {
		goto p
	}
	Fn2144(m, r)
	a = m.M
p:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 17010832
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 16914583
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	return
bD:
	cg = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cg {
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = cg + 1
bN:
	ch = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < ch {
		goto bO
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = ch + 1
bO:
	dH = Fn1792(m, cf, q, aK)
	a = m.M
	aM = dH
	goto V
bF:
	Fn4147(m, 16960634, 2799)
	a = m.M
	aM = -1
	goto V
bM:
	if 1073741823 < O {
		goto Y
	}
	co = O + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = co
	if co != 0 {
		goto Y
	}
	Fn2144(m, r)
	a = m.M
Y:
	s = Fn1648(m, 76)
	a = m.M
	if s == 0 {
		goto q
	}
	cp = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[3])))
	aQ = *(*int32)(unsafe.Add(a, _consts[16]))
	aR = *(*int32)(unsafe.Add(a, uint32(cp+4)))
	dM = int32(*(*uint8)(unsafe.Add(a, uint32(aR+87))))
	if dM&32 != 0 {
		goto bP
	}
	if aR == 20193232 {
		goto bQ
	}
	dN = Fn2627(m, aR, 20193232)
	a = m.M
	if dN == 0 {
		goto bR
	}
bQ:
	dO = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4116(m, dO, 16792923)
	a = m.M
	aS = -1
Z:
	P = *(*int32)(unsafe.Add(a, uint32(s)))
	if aS == 0 {
		goto bS
	}
	if 1073741823 < P {
		goto q
	}
	cs = P + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cs
	if cs != 0 {
		goto q
	}
	Fn2144(m, s)
	a = m.M
q:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 17010832
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 16914583
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	return
bJ:
	cl = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cl {
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = cl + 1
bT:
	cm = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < cm {
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = cm + 1
bU:
	dL = Fn1792(m, ck, r, aN)
	a = m.M
	aP = dL
	goto X
bL:
	Fn4147(m, 16960634, 2799)
	a = m.M
	aP = -1
	goto X
bS:
	if 1073741823 < P {
		goto aa
	}
	ct = P + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ct
	if ct != 0 {
		goto aa
	}
	Fn2144(m, s)
	a = m.M
aa:
	t = Fn1648(m, 71)
	a = m.M
	if t == 0 {
		goto r
	}
	cu = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[3])))
	aT = *(*int32)(unsafe.Add(a, _consts[17]))
	aU = *(*int32)(unsafe.Add(a, uint32(cu+4)))
	dQ = int32(*(*uint8)(unsafe.Add(a, uint32(aU+87))))
	if dQ&32 != 0 {
		goto bV
	}
	if aU == 20193232 {
		goto bW
	}
	dR = Fn2627(m, aU, 20193232)
	a = m.M
	if dR == 0 {
		goto bX
	}
bW:
	dS = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4116(m, dS, 16792923)
	a = m.M
	aV = -1
ab:
	Q = *(*int32)(unsafe.Add(a, uint32(t)))
	if aV == 0 {
		goto bY
	}
	if 1073741823 < Q {
		goto r
	}
	cx = Q + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cx
	if cx != 0 {
		goto r
	}
	Fn2144(m, t)
	a = m.M
r:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 17010832
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 16914583
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	return
bP:
	cq = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cq {
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = cq + 1
bZ:
	cr = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < cr {
		goto b0
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = cr + 1
b0:
	dP = Fn1792(m, cp, s, aQ)
	a = m.M
	aS = dP
	goto Z
bR:
	Fn4147(m, 16960634, 2799)
	a = m.M
	aS = -1
	goto Z
bY:
	if 1073741823 < Q {
		goto ac
	}
	cy = Q + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cy
	if cy != 0 {
		goto ac
	}
	Fn2144(m, t)
	a = m.M
ac:
	u = Fn1648(m, 73)
	a = m.M
	if u == 0 {
		goto s
	}
	cz = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[3])))
	aW = *(*int32)(unsafe.Add(a, _consts[18]))
	aX = *(*int32)(unsafe.Add(a, uint32(cz+4)))
	dU = int32(*(*uint8)(unsafe.Add(a, uint32(aX+87))))
	if dU&32 != 0 {
		goto b1
	}
	if aX == 20193232 {
		goto b2
	}
	dV = Fn2627(m, aX, 20193232)
	a = m.M
	if dV == 0 {
		goto b3
	}
b2:
	dW = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4116(m, dW, 16792923)
	a = m.M
	aY = -1
ad:
	R = *(*int32)(unsafe.Add(a, uint32(u)))
	if aY == 0 {
		goto b4
	}
	if 1073741823 < R {
		goto s
	}
	cC = R + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cC
	if cC != 0 {
		goto s
	}
	Fn2144(m, u)
	a = m.M
s:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 17010832
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 16914583
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	return
bV:
	cv = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cv {
		goto b5
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = cv + 1
b5:
	cw = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < cw {
		goto b6
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = cw + 1
b6:
	dT = Fn1792(m, cu, t, aT)
	a = m.M
	aV = dT
	goto ab
bX:
	Fn4147(m, 16960634, 2799)
	a = m.M
	aV = -1
	goto ab
b4:
	if 1073741823 < R {
		goto ae
	}
	cD = R + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cD
	if cD != 0 {
		goto ae
	}
	Fn2144(m, u)
	a = m.M
ae:
	cE = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cE
	*(*int64)(unsafe.Add(a, uint32(l0))) = cE
	return
b1:
	cA = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cA {
		goto b7
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = cA + 1
b7:
	cB = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < cB {
		goto b8
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = cB + 1
b8:
	dX = Fn1792(m, cz, u, aW)
	a = m.M
	aY = dX
	goto ad
b3:
	Fn4147(m, 16960634, 2799)
	a = m.M
	aY = -1
	goto ad
}
func Fn6457(m *base.Module, l0 int32, l1 int32) int32 {
	return 65535
}
func Fn10000(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var t, me, b, mf, mg, gr, mh, mi, bs, gs, gt, mj, mk, ml, mm, eC int32
	var O, eD, gu, mn, F, mo, gv, cT, mp, mq, mr, cU, bM, cf, ms, H int32
	var mt, mu, gw, mv, gx, gy, gz, gA, eE, eF, eG, gB, eH, cg, mw, eI int32
	var gC, gD, cV, cW, cX, cY, cZ, c0, c1, c2, gE, gF, mx, my, gG, ch int32
	var eJ, mz, mA, gH, c3, mB, mC, mD, mE, bN, gI, gJ, mF, mG, mH, mI int32
	var c4, gK, mJ, gL, y, mK, gM, mL, mM, bO, gN, gO, ci, c5, eK, mN int32
	var gP, mO, gQ, eL, mP, gR, gS, gT, gU, c6, gV, mQ, mR, gW, bP, c7 int32
	var gX, mS, P, gY, gZ, c8, mT, mU, g0, g1, mV, cj, eM, mW, mX, c9 int32
	var da, mY, mZ, g2, aF, g3, g4, g5, g6, g7, eN, g8, m0, g9, m1, u int32
	var ha, hb, hc, m2, m3, m4, hd, m5, m6, bt, he, hf, m7, m8, m9, na int32
	var hg, nb, nc, nd, ne, nf, hh, hi, eO, db, dc, hj, hk, eP, hl, hm int32
	var eQ, ng, eR, bQ, bR, hn, bu, ho, hp, dd, hq, nh, eS, ni, nj, bv int32
	var hr, ad, hs, nk, eT, ht, hu, ck, hv, hw, nl, eU, nm, nn, hx, no int32
	var bw, np, nq, nr, hy, ns, eV, nt, nu, hz, nv, bx, nw, nx, ny, de int32
	var df, nz, nA, hA, aG, hB, hC, hD, hE, hF, eW, hG, nB, hH, nC, z int32
	var hI, dg, dh, nD, nE, hJ, aH, hK, hL, hM, hN, hO, eX, hP, nF, hQ int32
	var nG, x, hR, hS, hT, r, cl, hU, eY, cm, eZ, e0, e1, ae, af, e2 int32
	var e3, e4, e5, e6, bS, bT, bU, bV, by, bz, bA, aI, aJ, aK, aL, nH int32
	var nI, A, nJ, di, nK, bB, e7, hV, nL, hW, e8, hX, nM, nN, nO, nP int32
	var dj, e9, hY, nQ, nR, dk, fa, nS, dl, dm, nT, nU, cn, nV, hZ, dn int32
	var h0, h1, fb, fc, I, fd, nW, nX, nY, h2, h3, nZ, co, n0, n1, n2 int32
	var h4, do, n3, n4, n5, n6, bW, h5, h6, n7, n8, n9, oa, h7, ob, h8 int32
	var B, oc, bX, dp, h9, od, oe, of, og, fe, ff, fg, fh, ia, ib, ic int32
	var id, ie, ig, fi, fj, fk, ih, ii, ij, ik, fl, v, il, cp, J, im int32
	var oh, in, fm, oi, dq, dr, oj, ok, cq, ol, io, ds, ip, iq, fn, fo int32
	var K, ir, aM, is, it, om, cr, on, oo, iu, iv, bC, iw, op, ix, fp int32
	var oq, iy, iz, iA, or, os, iB, dt, ot, ou, ov, ow, bY, iC, iD, ox int32
	var oy, oz, oA, oB, bZ, iE, fq, oC, cs, du, dv, oD, iF, iG, iH, oE int32
	var oF, oG, oH, dw, fr, fs, oI, dx, dy, oJ, oK, ct, oL, iI, dz, iJ int32
	var iK, ft, fu, L, fv, oM, oN, oO, iL, iM, oP, dA, oQ, fw, dB, oR int32
	var oS, oT, b0, dC, iN, oU, oV, oW, oX, cu, cv, cw, cx, iO, iP, iQ int32
	var iR, dD, dE, dF, dG, iS, iT, fx, oY, oZ, o0, iU, iV, o1, cy, o2 int32
	var o3, o4, iW, dH, o5, o6, o7, o8, b1, iX, iY, o9, pa, pb, pc, iZ int32
	var pd, i0, C, pe, b2, dI, i1, pf, pg, ph, dJ, b3, ag, i2, i3, i4 int32
	var pi, pj, pk, i5, i6, fy, i7, pl, i8, fz, pm, dK, pn, bD, fA, i9 int32
	var po, ja, fB, pp, pq, pr, ps, jb, jc, jd, je, pt, jf, D, pu, pv int32
	var b4, fC, jg, pw, px, py, jh, ji, cz, dL, pz, b5, cA, pA, dM, pB int32
	var pC, pD, dN, jj, jk, jl, jm, pE, pF, pG, pH, pI, fD, pJ, dO, dP int32
	var pK, pL, cB, pM, jn, dQ, jo, jp, fE, fF, N, fG, pN, pO, pP, jq int32
	var jr, pQ, cC, pR, pS, fH, dR, pT, pU, pV, b6, dS, js, pW, pX, pY int32
	var pZ, fI, fJ, fK, fL, jt, ju, aN, aO, aP, aQ, aR, aS, aT, aU, aV int32
	var aW, aX, aY, aZ, fM, jv, jw, cD, dT, dU, dV, dW, dX, dY, dZ, d0 int32
	var d1, d2, d3, d4, p0, a0, p1, b7, b8, Q, p2, p3, jx, d5, p4, p5 int32
	var p6, p7, b9, jy, jz, p8, p9, qa, qb, d6, jA, qc, jB, E, qd, d7 int32
	var jC, jD, jE, cE, jF, jG, jH, jI, jJ, fN, jK, jL, jM, jN, cF, fO int32
	var jO, jP, jQ, jR, cG, jS, jT, qe, qf, qg, qh, qi, jU, jV, jW, qj int32
	var fP, d8, qk, ql, qm, jX, qn, qo, jY, jZ, qp, qq, qr, j0, qs, bE int32
	var qt, d9, ea, j1, qu, bF, fQ, j2, j3, qv, j4, j5, fR, fS, qw, qx int32
	var qy, qz, qA, eb, qB, fT, qC, R, qD, S, qE, T, qF, U, qG, ec int32
	var qH, bG, fU, j6, qI, j7, fV, qJ, qK, qL, qM, qN, fW, j8, j9, qO int32
	var qP, ka, kb, qQ, kc, qR, qS, a1, qT, bH, bI, bJ, bK, fX, kd, ke int32
	var ed, ee, ef, eg, kf, cH, fY, kg, kh, ki, kj, cI, kk, kl, km, eh int32
	var kn, ko, cJ, kp, kq, qU, kr, ks, fZ, kt, ei, qV, qW, ku, kv, kw int32
	var qX, kx, ky, f0, kz, f1, f2, f3, kA, f4, kB, kC, kD, kE, f5, kF int32
	var qY, qZ, kG, kH, q0, f6, kI, q1, f7, kJ, ej, kK, f8, kL, f9, ek int32
	var kM, q2, ga, kN, el, em, kO, kP, gb, kQ, en, q3, gc, gd, q4, cK int32
	var q5, kR, kS, cL, kT, kU, ge, kV, eo, q6, q7, kW, kX, kY, kZ, q8 int32
	var cM, q9, k0, k1, cN, ra, k2, rb, k3, s, rc, ah, rd, re, ca, rf int32
	var rg, k4, k5, rh, ai, ri, rj, k6, rk, rl, rm, rn, ro, rp, rq, rr int32
	var k7, k8, k9, la, rs, lb, G, lc, rt, ld, le, lf, gf, lg, lh, ep int32
	var ru, rv, li, lj, rw, rx, ry, rz, lk, ll, rA, eq, lm, gg, ln, bL int32
	var er, gh, lo, rB, lp, w, rC, rD, lq, rE, lr, es, ls, rF, rG, lt int32
	var lu, cO, rH, lv, lw, lx, gi, ly, lz, et, rI, rJ, lA, lB int32
	var rK, rL, rM, rN, rO, rP, rQ, rR, rS, rT, rU, rV, rW, rX, rY, rZ int64
	var r0, r1, r2, r3, r4, r5, lC, lD, lE, lF, lG, lH, lI, r6, r7, r8 int64
	var r9, sa, sb, sc, lJ, lK, lL, lM, sd, se, sf, sg, sh, si, cP, cQ int64
	var c, d, e, f, g, h, i, aj, a2, ak, eu, lN, al, a3, lO, am int64
	var a4, V, an, ev, a5, ew, lP, ao, a6, lQ, ap, a7, W, a8, aq, a9 int64
	var ar, ba, X, bb, as, bc, at, bd, Y, be, sj, sk, cR, cS, j, k int64
	var l, n, o, p, q, au, bf, av, ex, lR, aw, bg, lS, ax, bh, Z int64
	var ay, ey, bi, ez, lT, az, bj, lU, aA, bk, aa, bl, aB, bm, aC, bn int64
	var ab, bo, aD, bp, aE, bq, ac, br, cb, gj, lV, sl, sm, sn, so, sp int64
	var sq, sr, ss, st, su, sv, sw, sx, sy, sz, sA, sB, sC, sD, sE, sF int64
	var sG, sH, cc, gk, lW, sI, lX, eA, sJ, sK, sL, sM, sN, sO, cd, gl int64
	var lY, lZ, sP, sQ, sR, sS, sT, sU, sV, sW, sX, sY, sZ, s0, s1, s2 int64
	var s3, s4, s5, s6, s7, s8, s9, ta, tb, tc, td, l4, te, tf, ce, gm int64
	var l5, l6, tg, th, ti, tj, tk, tl, tm, tn, to, tp, tq, tr, ts, tt int64
	var tu, tv, tw, tx, ty, tz, tA, tB, tC, l7, l8, l9, ma, tD, gn, tE int64
	var mb, mc, eB, tF, tG, tH, tI, tJ, tK, tL, tM, tN, tO, tP, gp, gq int64
	var md, tQ, tR, tS, tT, tU, tV, tW, tX, tY, tZ, t0, t1, t2, t3, t4 int64
	var t5, t6, t7, t8, t9, ua, ub, uc, ud, ue, uf, ug, uh, ui, uj, uk int64
	var ul, um, un, uo, up, uq, ur, us, ut, uu, uv, uw, ux int64
	_, _, _, _, _, _, _, _, _, _ = nr, nV, n0, oh, ol, oL, o2, pM, pR, rd
	t = 0
	me = m.G0
	b = me - 640
	m.G0 = b
	rK = *(*int64)(unsafe.Add(a, _consts[19]))
	*(*int64)(unsafe.Add(a, uint32(b)+388)) = rK
	mf = *(*int32)(unsafe.Add(a, _consts[20]))
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = b + 639
	if mf == 2 {
		eC = 20512948
		goto aL
	}
	mg = 20512944
	gr = b + 384
	mh = 0
	mi = m.G0
	bs = mi - 32
	m.G0 = bs
	gs = *(*int32)(unsafe.Add(a, _consts[21]))
	*(*int32)(unsafe.Add(a, _consts[21])) = mh
	gt = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bs)+24)) = gt
	*(*int32)(unsafe.Add(a, uint32(bs)+20)) = gs
	mj = *(*int32)(unsafe.Add(a, uint32(gr)+8))
	*(*int32)(unsafe.Add(a, uint32(bs)+16)) = mj
	rL = *(*int64)(unsafe.Add(a, uint32(gr)))
	*(*int64)(unsafe.Add(a, uint32(bs)+8)) = rL
	mk = *(*int32)(unsafe.Add(a, _consts[20]))
	if mk != 2 {
		goto aM
	}
	Fn4273(m, gt)
	a = m.M
	ml = 0
	*(*int32)(unsafe.Add(a, _consts[21])) = gs
	mm = int32(*(*uint8)(unsafe.Add(a, _consts[22])))
	if mm == ml {
		goto I
	}
	Fn8563(m)
	a = m.M
I:
	m.G0 = bs + 32
	eC = 20512948
aL:
	O = b + 112
	eD = *(*int32)(unsafe.Add(a, uint32(l1)))
	gu = 0
	mn = m.G0
	F = mn - 64
	m.G0 = F
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = eC
	mo = *(*int32)(unsafe.Add(a, uint32(eC)))
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = gu
	gv = Fn1799(m, eD, mo, F+8)
	a = m.M
	if gv < gu {
		goto aN
	}
	if gv != 0 {
		goto aO
	}
	*(*int64)(unsafe.Add(a, uint32(F)+8)) = base.I64_extend_i32_u(int32(4722))<<32 | base.I64_extend_i32_u(F+4)
	Fn9433(m, b+120, 16780778, F+8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(O))) = 1
c:
	m.G0 = F + 64
	ms = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if ms != 1 {
		goto aP
	}
	rQ = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = rQ
	rR = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = rR
	rS = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = rS
	rT = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = rT
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
a:
	m.G0 = b + 640
	return
aM:
	Fn8670(m, mg, bs+8)
	a = m.M
	goto I
aQ:
	Fn8570(m, cT)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aO:
	bM = *(*int32)(unsafe.Add(a, uint32(F)+8))
	cf = *(*int32)(unsafe.Add(a, uint32(bM)))
	if cf < 1073741824 {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = 0
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = bM
	goto c
aN:
	cT = Fn4125(m)
	a = m.M
	if cT == 0 {
		goto aS
	}
	mp = *(*int32)(unsafe.Add(a, uint32(cT)+4))
	mq = *(*int32)(unsafe.Add(a, _consts[23]))
	if mq == 2 {
		goto aT
	}
	Fn8564(m, F+63)
	a = m.M
aT:
	mr = *(*int32)(unsafe.Add(a, _consts[24]))
	if mp == mr {
		goto aQ
	}
	Fn8565(m, F+24, cT)
	a = m.M
aU:
	*(*int32)(unsafe.Add(a, uint32(O))) = 1
	cU = F + 24
	rM = *(*int64)(unsafe.Add(a, uint32(cU)+24))
	*(*int64)(unsafe.Add(a, uint32(O)+32)) = rM
	rN = *(*int64)(unsafe.Add(a, uint32(cU)+16))
	*(*int64)(unsafe.Add(a, uint32(O)+24)) = rN
	rO = *(*int64)(unsafe.Add(a, uint32(cU)+8))
	*(*int64)(unsafe.Add(a, uint32(O)+16)) = rO
	rP = *(*int64)(unsafe.Add(a, uint32(cU)))
	*(*int64)(unsafe.Add(a, uint32(O)+8)) = rP
	goto c
aS:
	Fn8566(m, F+24)
	a = m.M
	goto aU
aR:
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = bM
	*(*int32)(unsafe.Add(a, uint32(O))) = 0
	*(*int32)(unsafe.Add(a, uint32(bM))) = cf + 1
	if cf == 1073741823 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(bM))) = cf
	if cf != 0 {
		goto c
	}
	Fn2144(m, bM)
	a = m.M
	goto c
aP:
	H = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if H != 0 {
		goto aV
	}
	gw = 0
aW:
	if gw != 0 {
		goto aX
	}
	Fn9491(m, b+112, H)
	a = m.M
	mv = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if mv != 0 {
		goto aY
	}
	gx = *(*int32)(unsafe.Add(a, uint32(b)+140))
	gy = *(*int32)(unsafe.Add(a, uint32(b)+136))
	gz = *(*int32)(unsafe.Add(a, uint32(b)+132))
	gA = 1
	eE = *(*int32)(unsafe.Add(a, uint32(b)+128))
	eF = *(*int32)(unsafe.Add(a, uint32(b)+124))
	eG = *(*int32)(unsafe.Add(a, uint32(b)+120))
	gB = 2
	eH = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if uint32(eH) < uint32(gB) {
		goto aZ
	}
	cg = eH + -2
a0:
	switch cg {
	default:
		cV = cg
		cW = 4
		cX = gA
		cY = eE
		cZ = eF
		c0 = eG
		c1 = cg
		c2 = cg
	case 1:
		goto a1
	case 2:
		goto a2
	}
r:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cX
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cY
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = cZ
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = c0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = cV
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = cW
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c2
	gE = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < gE {
		goto J
	}
	gF = gE + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = gF
	if gF != 0 {
		goto J
	}
	Fn2144(m, H)
	a = m.M
J:
	mx = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if mx != 2 {
		goto a3
	}
	my = *(*int32)(unsafe.Add(a, uint32(b)+28))
	gG = 0
	ch = Fn3050(m, 19765763, 8, 1, gG, gG)
	a = m.M
	if ch == 0 {
		goto a4
	}
	eJ = Fn2167(m, my, ch)
	a = m.M
	if eJ != 0 {
		goto K
	}
	mz = 0
	mA = *(*int32)(unsafe.Add(a, _consts[25]))
	gH = mA + 88
	c3 = *(*int32)(unsafe.Add(a, uint32(gH)))
	*(*int32)(unsafe.Add(a, uint32(gH))) = mz
	if c3 == 0 {
		goto a5
	}
	mB = *(*int32)(unsafe.Add(a, uint32(c3)+4))
	mC = *(*int32)(unsafe.Add(a, _consts[23]))
	if mC == 2 {
		goto a6
	}
	mD = 0
	mE = m.G0
	bN = mE - 16
	m.G0 = bN
	gI = *(*int32)(unsafe.Add(a, _consts[21]))
	*(*int32)(unsafe.Add(a, _consts[21])) = mD
	gJ = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bN)+12)) = gJ
	*(*int32)(unsafe.Add(a, uint32(bN)+8)) = gI
	*(*int32)(unsafe.Add(a, uint32(bN)+4)) = b + 639
	mF = *(*int32)(unsafe.Add(a, _consts[23]))
	if mF != 2 {
		goto a7
	}
	Fn4273(m, gJ)
	a = m.M
	mG = 0
	*(*int32)(unsafe.Add(a, _consts[21])) = gI
	mH = int32(*(*uint8)(unsafe.Add(a, _consts[22])))
	if mH == mG {
		goto L
	}
	Fn8563(m)
	a = m.M
L:
	m.G0 = bN + 16
a6:
	mI = *(*int32)(unsafe.Add(a, _consts[24]))
	if mB == mI {
		goto a8
	}
	c4 = b + 120
	gK = 0
	mJ = m.G0
	gL = 48
	y = mJ - gL
	m.G0 = y
	*(*int32)(unsafe.Add(a, uint32(y)+32)) = c3
	*(*int64)(unsafe.Add(a, uint32(y)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(y)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(y)+8)) = uint8(gK)
	*(*uint8)(unsafe.Add(a, uint32(y)+36)) = uint8(gK)
	mK = 1
	*(*uint8)(unsafe.Add(a, uint32(y)+47)) = uint8(mK)
	Fn11411(m, y+36, y+47)
	a = m.M
	rY = *(*int64)(unsafe.Add(a, uint32(y)+32))
	*(*int64)(unsafe.Add(a, uint32(c4)+24)) = rY
	rZ = *(*int64)(unsafe.Add(a, uint32(y)+24))
	*(*int64)(unsafe.Add(a, uint32(c4)+16)) = rZ
	r0 = *(*int64)(unsafe.Add(a, uint32(y)+16))
	*(*int64)(unsafe.Add(a, uint32(c4)+8)) = r0
	r1 = *(*int64)(unsafe.Add(a, uint32(y)+8))
	*(*int64)(unsafe.Add(a, uint32(c4))) = r1
	m.G0 = y + gL
	r2 = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = r2
	r3 = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = r3
	r4 = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = r4
	r5 = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = r5
K:
	gY = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < gY {
		goto M
	}
	gZ = gY + -1
	*(*int32)(unsafe.Add(a, uint32(ch))) = gZ
	if gZ != 0 {
		goto M
	}
	Fn2144(m, ch)
	a = m.M
M:
	if eJ != 0 {
		goto a9
	}
	lF = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = lF
	lG = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = lG
	lH = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = lH
	lI = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = lI
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = lH
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = lG
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = lF
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = lI
g:
	cO = b + 24
	rH = *(*int32)(unsafe.Add(a, uint32(cO)))
	if rH == 2 {
		goto ba
	}
	lv = *(*int32)(unsafe.Add(a, uint32(cO)+28))
	if 1 < uint32(lv) {
		goto bb
	}
	if lv == 0 {
		goto h
	}
	Fn8886(m, b+28)
	a = m.M
s:
	goto a
a1:
	cV = eE
	cW = eF
	cX = gA
	cY = gx
	cZ = gy
	c0 = gz
	c1 = eG
	c2 = 0
	goto r
aY:
	rU = *(*int64)(unsafe.Add(a, uint32(b)+120))
	rV = *(*int64)(unsafe.Add(a, uint32(b)+128))
	rW = *(*int64)(unsafe.Add(a, uint32(b)+136))
	rX = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = rX
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = rW
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = rV
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = rU
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	gC = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < gC {
		goto a
	}
	gD = gC + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = gD
	if gD != 0 {
		goto a
	}
	Fn2144(m, H)
	a = m.M
	goto a
aX:
	eI = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741824 <= eI {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = eI + 1
bc:
	cV = eI
	cW = t
	cX = t
	cY = t
	cZ = t
	c0 = t
	c1 = H
	c2 = 2
	goto r
aV:
	mt = *(*int32)(unsafe.Add(a, uint32(H+4)))
	mu = *(*int32)(unsafe.Add(a, uint32(mt+64)))
	gw = base.B2i32(mu != 0)
	goto aW
aZ:
	cg = gB
	goto a0
a2:
	mw = *(*int32)(unsafe.Add(a, uint32(b)+144))
	cV = eE
	cW = eF
	cX = mw
	cY = gx
	cZ = gy
	c0 = gz
	c1 = eG
	c2 = eH
	goto r
t:
	cj = *(*int32)(unsafe.Add(a, uint32(b)+388))
	eM = *(*int32)(unsafe.Add(a, uint32(b)+392))
	mW = *(*int32)(unsafe.Add(a, uint32(b)+396))
	mX = 0
	c9 = *(*int32)(unsafe.Add(a, _consts[0]))
	da = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[1])))
	if da == mX {
		goto bd
	}
	mY = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[1]))) = mY
	mZ = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[2])))
	*(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[2]))) = mZ + -1
	Fn2197(m, da)
	a = m.M
	aF = da
be:
	g3 = 0
	g4 = *(*int32)(unsafe.Add(a, _consts[0]))
	g5 = *(*int32)(unsafe.Add(a, uint32(g4+3836)))
	g6 = g5 + 4
	g7 = *(*int32)(unsafe.Add(a, uint32(g6)))
	eN = aF + -8
	*(*int32)(unsafe.Add(a, uint32(g7))) = eN
	g8 = aF + -4
	m0 = *(*int32)(unsafe.Add(a, uint32(g8)))
	*(*int32)(unsafe.Add(a, uint32(g8))) = g7 | m0&3
	*(*int32)(unsafe.Add(a, uint32(aF+28))) = g3
	*(*int32)(unsafe.Add(a, uint32(aF+24))) = 20193444
	*(*int64)(unsafe.Add(a, uint32(aF+16))) = 0
	*(*int32)(unsafe.Add(a, uint32(aF+8))) = g3
	g9 = g4 + 3824
	m1 = *(*int32)(unsafe.Add(a, uint32(g9)))
	*(*int32)(unsafe.Add(a, uint32(g9))) = m1 + 1
	*(*int32)(unsafe.Add(a, uint32(eN))) = g5
	*(*int32)(unsafe.Add(a, uint32(g6))) = eN
	u = aF
bf:
	if u == 0 {
		goto bg
	}
	ha = Fn12723(m, 50)
	a = m.M
	if ha == 0 {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ha
	hb = 50
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = hb
	hc = Fn12723(m, hb)
	a = m.M
	if hc == 0 {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = hc
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 50
	m2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = m2
	r7 = *(*int64)(unsafe.Add(a, _consts[26]))
	*(*int64)(unsafe.Add(a, uint32(b)+388)) = r7
	m3 = *(*int32)(unsafe.Add(a, _consts[27]))
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = b + 639
	if m3 == 2 {
		hg = 20512980
		goto bj
	}
	m4 = 20512976
	hd = b + 384
	m5 = 0
	m6 = m.G0
	bt = m6 - 32
	m.G0 = bt
	he = *(*int32)(unsafe.Add(a, _consts[21]))
	*(*int32)(unsafe.Add(a, _consts[21])) = m5
	hf = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bt)+24)) = hf
	*(*int32)(unsafe.Add(a, uint32(bt)+20)) = he
	m7 = *(*int32)(unsafe.Add(a, uint32(hd)+8))
	*(*int32)(unsafe.Add(a, uint32(bt)+16)) = m7
	r8 = *(*int64)(unsafe.Add(a, uint32(hd)))
	*(*int64)(unsafe.Add(a, uint32(bt)+8)) = r8
	m8 = *(*int32)(unsafe.Add(a, _consts[27]))
	if m8 != 2 {
		goto bk
	}
	Fn4273(m, hf)
	a = m.M
	m9 = 0
	*(*int32)(unsafe.Add(a, _consts[21])) = he
	na = int32(*(*uint8)(unsafe.Add(a, _consts[22])))
	if na == m9 {
		goto N
	}
	Fn8563(m)
	a = m.M
N:
	m.G0 = bt + 32
	hg = 20512980
bj:
	Fn9425(m, b+112, eD, hg)
	a = m.M
	nb = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if nb != 1 {
		goto bl
	}
	r9 = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = r9
	sa = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = sa
	sb = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = sb
	sc = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = sc
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	nc = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if nc != 0 {
		nd = *(*int32)(unsafe.Add(a, uint32(b)+72))
		Fn12726(m, nd)
		a = m.M
	}
	ne = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if ne != 0 {
		nf = *(*int32)(unsafe.Add(a, uint32(b)+60))
		Fn12726(m, nf)
		a = m.M
	}
	hh = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < hh {
		goto O
	}
	hi = hh + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = hi
	if hi != 0 {
		goto O
	}
	Fn2144(m, u)
	a = m.M
O:
	if cj != 0 {
		goto u
	}
	goto g
a8:
	Fn8570(m, c3)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
P:
	mS = m.G0
	P = mS - 32
	m.G0 = P
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(P))) = 20089860
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = 19589428
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = b + 639
	lE = 32
	*(*int64)(unsafe.Add(a, uint32(P)+24)) = base.I64_extend_i32_u(int32(4626))<<(uint(lE)%64) | base.I64_extend_i32_u(P+8)
	*(*int64)(unsafe.Add(a, uint32(P)+16)) = base.I64_extend_i32_u(int32(4606))<<(uint(lE)%64) | base.I64_extend_i32_u(P)
	Fn8594(m, 16780435, P+16, 20089916)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bm:
	Fn8571(m, 4, gO)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a5:
	bP = b + 336
	c7 = Fn12722(m, 8)
	a = m.M
	if c7 != 0 {
		goto bn
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a4:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a3:
	gM = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if 2 <= uint32(gM) {
		goto bo
	}
	bO = gM
	gN = b + 28
bp:
	if bO != 0 {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(b)+396)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+388)) = 4294967296
	goto t
a7:
	Fn11406(m, bN+4)
	a = m.M
	goto L
bo:
	mL = *(*int32)(unsafe.Add(a, uint32(b)+28))
	mM = *(*int32)(unsafe.Add(a, uint32(b)+32))
	bO = mL
	gN = mM
	goto bp
bq:
	gO = bO * 12
	ci = Fn12723(m, gO)
	a = m.M
	if ci == 0 {
		goto bm
	}
	lC = 32
	c5 = 0
br:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = 4294967296
	eK = gN + c5*24
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = base.I64_extend_i32_u(int32(4886))<<(uint(lC)%64) | base.I64_extend_i32_u(eK+12)
	mN = Fn8682(m, b+112, 19618064, 16780778, b+336)
	a = m.M
	if mN != 0 {
		goto P
	}
	gP = *(*int32)(unsafe.Add(a, uint32(eK)+8))
	if gP == 0 {
		goto bs
	}
	mO = *(*int32)(unsafe.Add(a, uint32(eK)+4))
	gQ = gP << 4
	eL = mO
bt:
	*(*int32)(unsafe.Add(a, uint32(b)+520)) = eL
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = base.I64_extend_i32_u(int32(4887))<<(uint(lC)%64) | base.I64_extend_i32_u(b+520)
	mP = Fn8682(m, b+112, 19618064, 16777398, b+336)
	a = m.M
	if mP != 0 {
		goto P
	}
	gR = gQ + -16
	if gR != 0 {
		gQ = gR
		eL = eL + 16
		goto bt
	}
bs:
	gS = *(*int32)(unsafe.Add(a, uint32(b)+120))
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = gS
	lD = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = lD
	gT = ci + c5*12
	*(*int32)(unsafe.Add(a, uint32(gT)+8)) = gS
	*(*int64)(unsafe.Add(a, uint32(gT))) = lD
	gU = c5 + 1
	if gU != bO {
		c5 = gU
		goto br
	}
	Fn8796(m, b+384|4, ci, bO, 19765536, 3)
	a = m.M
	c6 = ci
	gV = bO
bu:
	mQ = *(*int32)(unsafe.Add(a, uint32(c6)))
	if mQ != 0 {
		mR = *(*int32)(unsafe.Add(a, uint32(c6+4)))
		Fn12726(m, mR)
		a = m.M
	}
	gW = gV + -1
	if gW != 0 {
		c6 = c6 + 12
		gV = gW
		goto bu
	}
	Fn12726(m, ci)
	a = m.M
	goto t
bn:
	*(*int32)(unsafe.Add(a, uint32(c7)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(c7))) = 19765396
	gX = 0
	*(*uint8)(unsafe.Add(a, uint32(bP)+28)) = uint8(gX)
	*(*int32)(unsafe.Add(a, uint32(bP)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(bP)+20)) = c7
	*(*int32)(unsafe.Add(a, uint32(bP)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(bP)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(bP))) = uint8(gX)
	goto K
a9:
	*(*int32)(unsafe.Add(a, uint32(b)+520)) = eJ
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = base.I64_extend_i32_u(int32(4888))<<32 | base.I64_extend_i32_u(b+520)
	Fn8591(m, b+592, 17040219, b+112)
	a = m.M
	c8 = *(*int32)(unsafe.Add(a, uint32(b)+520))
	mT = 0
	mU = *(*int32)(unsafe.Add(a, _consts[21]))
	if mT < mU {
		goto bv
	}
	Fn8601(m, c8)
	a = m.M
v:
	r6 = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+388)) = r6
	mV = *(*int32)(unsafe.Add(a, uint32(b)+600))
	*(*int32)(unsafe.Add(a, uint32(b)+396)) = mV
	goto t
bv:
	g0 = *(*int32)(unsafe.Add(a, uint32(c8)))
	if 1073741823 < g0 {
		goto v
	}
	g1 = g0 + -1
	*(*int32)(unsafe.Add(a, uint32(c8))) = g1
	if g1 != 0 {
		goto v
	}
	Fn2144(m, c8)
	a = m.M
	goto v
bw:
	k9 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+257)))
	uf = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = uf
	ug = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = ug
	uh = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = uh
	ui = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = ui
	la = 32
	rs = m.G0
	lb = rs - 16
	m.G0 = lb
	G = Fn12722(m, la)
	a = m.M
	if G != 0 {
		goto bx
	}
	Fn8571(m, 4, la)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
u:
	Fn12726(m, eM)
	a = m.M
	goto g
Q:
	ro = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if ro != 0 {
		rp = *(*int32)(unsafe.Add(a, uint32(b)+72))
		Fn12726(m, rp)
		a = m.M
	}
	rq = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if rq != 0 {
		rr = *(*int32)(unsafe.Add(a, uint32(b)+60))
		Fn12726(m, rr)
		a = m.M
	}
	k7 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < k7 {
		goto R
	}
	k8 = k7 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = k8
	if k8 != 0 {
		goto R
	}
	Fn2144(m, u)
	a = m.M
R:
	if cj == 0 {
		goto g
	}
	goto u
S:
	if hv != 0 {
		Fn12726(m, ck)
		a = m.M
	}
	if ej == 1 {
		f9 = ej
		goto T
	}
	if f7 == 1 {
		f9 = ej
		goto T
	}
	f9 = 2
T:
	ek = *(*int32)(unsafe.Add(a, uint32(b)+340))
	kM = *(*int32)(unsafe.Add(a, uint32(b)+336))
	q2 = *(*int32)(unsafe.Add(a, uint32(b)+348))
	if q2 != 0 {
		goto by
	}
	ga = 0
	if ek != 0 {
		goto bz
	}
	el = ga
w:
	em = *(*int32)(unsafe.Add(a, uint32(b)+388))
	kO = *(*int32)(unsafe.Add(a, uint32(b)+384))
	kP = *(*int32)(unsafe.Add(a, uint32(b)+396))
	if kP != 0 {
		goto bA
	}
	gb = 0
	if em == gb {
		goto U
	}
	kQ = em << 4
	if kQ+em == -25 {
		goto U
	}
	Fn12726(m, kO-kQ+-16)
	a = m.M
	gc = f8
	gd = gb
V:
	q4 = *(*int32)(unsafe.Add(a, uint32(z)+8))
	if q4 == 0 {
		goto bB
	}
	cL = z
i:
	gp = *(*int64)(unsafe.Add(a, uint32(b)+440))
	kT = *(*int32)(unsafe.Add(a, uint32(b)+436))
	if kK == 0 {
		goto bC
	}
	kZ = kT
	md = gp
bD:
	q8 = *(*int32)(unsafe.Add(a, uint32(x)+8))
	if q8 == 0 {
		goto bE
	}
	cN = x
j:
	ra = *(*int32)(unsafe.Add(a, uint32(b)+456))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ra
	tQ = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = tQ
	tR = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = tR
	tS = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = tS
	tT = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = tT
	tU = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = tU
	tV = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = tV
	k2 = 144
	rb = m.G0
	k3 = rb - 16
	m.G0 = k3
	s = Fn12722(m, k2)
	a = m.M
	if s != 0 {
		goto bF
	}
	Fn8571(m, 8, k2)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	if hT == dj {
		goto bG
	}
	kf = int32(uint32(ck-dj+dd) >> 3)
	cH = cm + 12
bH:
	fY = *(*int32)(unsafe.Add(a, uint32(cH+-4)))
	kg = *(*int32)(unsafe.Add(a, uint32(fY)))
	if 1073741823 < kg {
		goto W
	}
	kh = kg + -1
	*(*int32)(unsafe.Add(a, uint32(fY))) = kh
	if kh != 0 {
		goto W
	}
	Fn2144(m, fY)
	a = m.M
W:
	ki = *(*int32)(unsafe.Add(a, uint32(cH)))
	kj = *(*int32)(unsafe.Add(a, uint32(ki)))
	*(*int32)(unsafe.Add(a, uint32(ki))) = kj + -1
	if kj != 1 {
		goto x
	}
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	Fn9752(m, cI+8)
	a = m.M
	if cI == -1 {
		goto x
	}
	kk = *(*int32)(unsafe.Add(a, uint32(cI)+4))
	*(*int32)(unsafe.Add(a, uint32(cI)+4)) = kk + -1
	if kk != 1 {
		goto x
	}
	Fn12725(m, cI)
	a = m.M
x:
	kl = kf + -1
	if kl != 0 {
		kf = kl
		cH = cH + 8
		goto bH
	}
bG:
	if hv != 0 {
		Fn12726(m, ck)
		a = m.M
	}
	km = A + 1
	eh = e9
bI:
	kn = *(*int32)(unsafe.Add(a, uint32(eh)))
	ko = *(*int32)(unsafe.Add(a, uint32(kn)))
	*(*int32)(unsafe.Add(a, uint32(kn))) = ko + -1
	if ko != 1 {
		goto y
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(eh)))
	Fn9752(m, cJ+8)
	a = m.M
	if cJ == -1 {
		goto y
	}
	kp = *(*int32)(unsafe.Add(a, uint32(cJ)+4))
	*(*int32)(unsafe.Add(a, uint32(cJ)+4)) = kp + -1
	if kp != 1 {
		goto y
	}
	Fn12725(m, cJ)
	a = m.M
y:
	kq = km + -1
	if kq != 0 {
		km = kq
		eh = eh + 4
		goto bI
	}
	qU = *(*int32)(unsafe.Add(a, uint32(b)+448))
	if qU != 0 {
		Fn12726(m, e9)
		a = m.M
	}
	kr = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < kr {
		goto X
	}
	ks = kr + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = ks
	if ks != 0 {
		goto X
	}
	Fn2144(m, x)
	a = m.M
X:
	if ae == 0 {
		goto bJ
	}
	fZ = af
	kt = ae
bK:
	ei = *(*int32)(unsafe.Add(a, uint32(fZ)))
	qV = 0
	qW = *(*int32)(unsafe.Add(a, _consts[21]))
	if qV < qW {
		goto bL
	}
	Fn8601(m, ei)
	a = m.M
z:
	kw = kt + -1
	if kw != 0 {
		fZ = fZ + 8
		kt = kw
		goto bK
	}
bJ:
	qX = *(*int32)(unsafe.Add(a, uint32(b)+436))
	if qX != 0 {
		Fn12726(m, af)
		a = m.M
	}
	kx = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < kx {
		goto Y
	}
	ky = kx + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = ky
	if ky != 0 {
		goto Y
	}
	Fn2144(m, z)
	a = m.M
Y:
	f0 = *(*int32)(unsafe.Add(a, uint32(b)+388))
	if f0 == 0 {
		goto bM
	}
	kz = *(*int32)(unsafe.Add(a, uint32(b)+396))
	if kz == 0 {
		goto bN
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(b)+384))
	tD = *(*int64)(unsafe.Add(a, uint32(f1)))
	f2 = f1 + 8
	f3 = f1
	kA = kz
	gn = (tD ^ -1) & -9187201950435737472
bO:
	if gn != 0 {
		kE = f2
		f5 = f3
		eB = gn
		goto bP
	}
	f4 = f2
	kB = f3
bQ:
	kC = f4 + 8
	kD = kB + -128
	tE = *(*int64)(unsafe.Add(a, uint32(f4)))
	mb = -9187201950435737472
	mc = tE & mb
	if mc == mb {
		f4 = kC
		kB = kD
		goto bQ
	}
	kE = kC
	f5 = kD
	eB = mc ^ -9187201950435737472
bP:
	kF = f5 - base.I32_wrap_i64(base.I64_ctz(eB))<<1&240
	qY = *(*int32)(unsafe.Add(a, uint32(kF+-16)))
	if qY != 0 {
		qZ = *(*int32)(unsafe.Add(a, uint32(kF+-12)))
		Fn12726(m, qZ)
		a = m.M
	}
	kG = kA + -1
	if kG != 0 {
		f2 = kE
		f3 = f5
		kA = kG
		gn = (eB + -1) & eB
		goto bO
	}
bN:
	kH = f0 << 4
	if kH+f0 != -25 {
		q0 = *(*int32)(unsafe.Add(a, uint32(b)+384))
		Fn12726(m, q0-kH+-16)
		a = m.M
	}
bM:
	f6 = *(*int32)(unsafe.Add(a, uint32(b)+340))
	if f6 == 0 {
		goto bR
	}
	kI = f6 << 4
	if kI+f6 != -25 {
		q1 = *(*int32)(unsafe.Add(a, uint32(b)+336))
		Fn12726(m, q1-kI+-16)
		a = m.M
	}
bR:
	tF = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = tF
	tG = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = tG
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = eg
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = ef
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = ee
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = ed
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto Q
d:
	fX = *(*int32)(unsafe.Add(a, uint32(b)+460))
	kd = *(*int32)(unsafe.Add(a, uint32(fX)))
	if 1073741823 < kd {
		ed = bH
		ee = bI
		ef = bJ
		eg = bK
		goto k
	}
	ke = kd + -1
	*(*int32)(unsafe.Add(a, uint32(fX))) = ke
	if ke != 0 {
		ed = bH
		ee = bI
		ef = bJ
		eg = bK
		goto k
	}
	Fn2144(m, fX)
	a = m.M
	ed = bH
	ee = bI
	ef = bJ
	eg = bK
	goto k
bg:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bd:
	g2 = Fn4220(m, 20190240)
	a = m.M
	if g2 != 0 {
		aF = g2
		goto be
	}
	Fn1777(m, 20193444)
	a = m.M
	u = 0
	goto bf
bh:
	Fn8571(m, 1, 50)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bi:
	Fn8571(m, 1, 50)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bk:
	Fn8670(m, m4, bt+8)
	a = m.M
	goto N
bl:
	eO = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if 536870911 < uint32(eO) {
		goto Z
	}
	db = eO << 3
	if 2147483645 <= uint32(db) {
		goto Z
	}
	dc = *(*int32)(unsafe.Add(a, uint32(b)+116))
	hj = 0
	if db == hj {
		eP = 4
		hl = hj
		goto bS
	}
	hk = Fn12723(m, db)
	a = m.M
	if hk == 0 {
		goto bT
	}
	eP = hk
	hl = eO
bS:
	hm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = hm
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = eP
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = hl
	eQ = *(*int32)(unsafe.Add(a, uint32(dc)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = eQ
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = eQ
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = hm
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = dc
	ng = *(*int32)(unsafe.Add(a, uint32(dc)+8))
	if eQ != ng {
		goto aa
	}
	eR = b + 232
	lJ = 32
	lK = base.I64_extend_i32_u(int32(4606)) << (uint(lJ) % 64)
	lL = base.I64_extend_i32_u(int32(4631)) << (uint(lJ) % 64)
	lM = lL | base.I64_extend_i32_u(b+520)
	bQ = b + 392
	bR = b + 120
	hn = 0
	bu = hn
	ho = dc
	hp = eP
	dd = hn
	hq = 1
bU:
	nh = *(*int32)(unsafe.Add(a, uint32(b)+348))
	if nh == -1 {
		goto bV
	}
	eS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = eS
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = eS
	ni = Fn1785(m, ho, b+340, b+384, b+112, eS)
	a = m.M
	if ni == 0 {
		goto bW
	}
	nj = *(*int32)(unsafe.Add(a, uint32(b)+348))
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = nj + -1
	bv = *(*int32)(unsafe.Add(a, uint32(b)+384))
	hr = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < hr {
		goto bX
	}
	*(*int32)(unsafe.Add(a, uint32(bv))) = hr + 1
bX:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+112))
	hs = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < hs {
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = hs + 1
bY:
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = ad
	Fn9804(m, b+112, b+504, l2, l3)
	a = m.M
	nk = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if nk == 0 {
		goto bZ
	}
	sd = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = sd
	se = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = se
	sf = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = sf
	sg = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = sg
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
ab:
	jG = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < jG {
		goto ac
	}
	jH = jG + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = jH
	if jH != 0 {
		goto ac
	}
	Fn2144(m, ad)
	a = m.M
ac:
	jI = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < jI {
		goto ad
	}
	jJ = jI + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = jJ
	if jJ != 0 {
		goto ad
	}
	Fn2144(m, bv)
	a = m.M
ad:
	fN = *(*int32)(unsafe.Add(a, uint32(b)+336))
	jK = *(*int32)(unsafe.Add(a, uint32(fN)))
	if 1073741823 < jK {
		goto ae
	}
	jL = jK + -1
	*(*int32)(unsafe.Add(a, uint32(fN))) = jL
	if jL != 0 {
		goto ae
	}
	Fn2144(m, fN)
	a = m.M
ae:
	jM = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if bu == 0 {
		goto b0
	}
	jN = bu
	cF = jM + 4
b1:
	fO = *(*int32)(unsafe.Add(a, uint32(cF+-4)))
	jO = *(*int32)(unsafe.Add(a, uint32(fO)))
	if 1073741823 < jO {
		goto af
	}
	jP = jO + -1
	*(*int32)(unsafe.Add(a, uint32(fO))) = jP
	if jP != 0 {
		goto af
	}
	Fn2144(m, fO)
	a = m.M
af:
	jQ = *(*int32)(unsafe.Add(a, uint32(cF)))
	jR = *(*int32)(unsafe.Add(a, uint32(jQ)))
	*(*int32)(unsafe.Add(a, uint32(jQ))) = jR + -1
	if jR != 1 {
		goto A
	}
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	Fn9752(m, cG+8)
	a = m.M
	if cG == -1 {
		goto A
	}
	jS = *(*int32)(unsafe.Add(a, uint32(cG)+4))
	*(*int32)(unsafe.Add(a, uint32(cG)+4)) = jS + -1
	if jS != 1 {
		goto A
	}
	Fn12725(m, cG)
	a = m.M
A:
	jT = jN + -1
	if jT != 0 {
		jN = jT
		cF = cF + 8
		goto b1
	}
b0:
	qe = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if qe != 0 {
		Fn12726(m, jM)
		a = m.M
	}
	qf = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if qf != 0 {
		qg = *(*int32)(unsafe.Add(a, uint32(b)+72))
		Fn12726(m, qg)
		a = m.M
	}
	qh = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if qh != 0 {
		qi = *(*int32)(unsafe.Add(a, uint32(b)+60))
		Fn12726(m, qi)
		a = m.M
	}
	jU = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < jU {
		goto ag
	}
	jV = jU + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = jV
	if jV != 0 {
		goto ag
	}
	Fn2144(m, u)
	a = m.M
ag:
	if cj != 0 {
		goto u
	}
	goto g
Z:
	Fn8594(m, 19759052, 35, 19624024)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bT:
	Fn8571(m, 4, db)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	qS = m.G0
	a1 = qS - 32
	m.G0 = a1
	*(*int32)(unsafe.Add(a, uint32(a1)+16)) = 81
	*(*int32)(unsafe.Add(a, uint32(a1)+12)) = 19590536
	qT = 1
	*(*uint16)(unsafe.Add(a, uint32(a1)+28)) = uint16(qT)
	*(*int32)(unsafe.Add(a, uint32(a1)+24)) = 19590576
	*(*int32)(unsafe.Add(a, uint32(a1)+20)) = a1 + 12
	Fn11145(m, a1+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b2:
	goto aa
ah:
	qG = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if bu != qG {
		fW = hp
		goto ai
	}
	ec = b + 80
	qH = m.G0
	bG = qH - 16
	m.G0 = bG
	fU = 4
	j6 = *(*int32)(unsafe.Add(a, uint32(ec)))
	qI = *(*int32)(unsafe.Add(a, uint32(ec)+4))
	j7 = j6 << 1
	if uint32(fU) < uint32(j7) {
		goto b3
	}
	fV = fU
b4:
	Fn8635(m, bG+fU, j6, qI, fV, 4, 8)
	a = m.M
	qJ = *(*int32)(unsafe.Add(a, uint32(bG)+4))
	if qJ != 1 {
		goto b5
	}
	qK = *(*int32)(unsafe.Add(a, uint32(bG)+8))
	qL = *(*int32)(unsafe.Add(a, uint32(bG)+12))
	Fn8633(m, qK, qL)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b6:
	qF = m.G0
	U = qF - 32
	m.G0 = U
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = 43
	*(*int32)(unsafe.Add(a, uint32(U))) = 20105300
	*(*int32)(unsafe.Add(a, uint32(U)+12)) = 19589428
	*(*int32)(unsafe.Add(a, uint32(U)+8)) = b + 639
	ma = 32
	*(*int64)(unsafe.Add(a, uint32(U)+24)) = base.I64_extend_i32_u(int32(4626))<<(uint(ma)%64) | base.I64_extend_i32_u(U+8)
	*(*int64)(unsafe.Add(a, uint32(U)+16)) = base.I64_extend_i32_u(int32(4606))<<(uint(ma)%64) | base.I64_extend_i32_u(U)
	Fn8594(m, 16780435, U+16, 19614392)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b7:
	qE = m.G0
	T = qE - 32
	m.G0 = T
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = 43
	*(*int32)(unsafe.Add(a, uint32(T))) = 20105300
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = 19589428
	*(*int32)(unsafe.Add(a, uint32(T)+8)) = b + 639
	l9 = 32
	*(*int64)(unsafe.Add(a, uint32(T)+24)) = base.I64_extend_i32_u(int32(4626))<<(uint(l9)%64) | base.I64_extend_i32_u(T+8)
	*(*int64)(unsafe.Add(a, uint32(T)+16)) = base.I64_extend_i32_u(int32(4606))<<(uint(l9)%64) | base.I64_extend_i32_u(T)
	Fn8594(m, 16780435, T+16, 19614360)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b8:
	qD = m.G0
	S = qD - 32
	m.G0 = S
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = 43
	*(*int32)(unsafe.Add(a, uint32(S))) = 20105300
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = 19589428
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = b + 639
	l8 = 32
	*(*int64)(unsafe.Add(a, uint32(S)+24)) = base.I64_extend_i32_u(int32(4626))<<(uint(l8)%64) | base.I64_extend_i32_u(S+8)
	*(*int64)(unsafe.Add(a, uint32(S)+16)) = base.I64_extend_i32_u(int32(4606))<<(uint(l8)%64) | base.I64_extend_i32_u(S)
	Fn8594(m, 16780435, S+16, 19614376)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b9:
	qC = m.G0
	R = qC - 32
	m.G0 = R
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(R))) = 20089860
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = 19589428
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = b + 639
	l7 = 32
	*(*int64)(unsafe.Add(a, uint32(R)+24)) = base.I64_extend_i32_u(int32(4626))<<(uint(l7)%64) | base.I64_extend_i32_u(R+8)
	*(*int64)(unsafe.Add(a, uint32(R)+16)) = base.I64_extend_i32_u(int32(4606))<<(uint(l7)%64) | base.I64_extend_i32_u(R)
	Fn8594(m, 16780435, R+16, 20089916)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ca:
	Fn8570(m, d5)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cb:
	*(*int32)(unsafe.Add(a, uint32(b)+600)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = 4294967296
	jW = Fn2152(m, b8)
	a = m.M
	if jW != 0 {
		goto cc
	}
	qj = m.G0
	fP = qj - 16
	m.G0 = fP
	d8 = Fn4125(m)
	a = m.M
	if d8 == 0 {
		goto cd
	}
	qk = *(*int32)(unsafe.Add(a, uint32(d8)+4))
	ql = *(*int32)(unsafe.Add(a, _consts[23]))
	if ql == 2 {
		goto ce
	}
	Fn8564(m, fP+15)
	a = m.M
ce:
	qm = *(*int32)(unsafe.Add(a, _consts[24]))
	if qk == qm {
		goto cf
	}
	Fn8565(m, bR, d8)
	a = m.M
cg:
	m.G0 = fP + 16
	tx = *(*int64)(unsafe.Add(a, uint32(bR)+24))
	*(*int64)(unsafe.Add(a, uint32(bQ)+24)) = tx
	ty = *(*int64)(unsafe.Add(a, uint32(bR)+16))
	*(*int64)(unsafe.Add(a, uint32(bQ)+16)) = ty
	tz = *(*int64)(unsafe.Add(a, uint32(bR)+8))
	*(*int64)(unsafe.Add(a, uint32(bQ)+8)) = tz
	tA = *(*int64)(unsafe.Add(a, uint32(bR)))
	*(*int64)(unsafe.Add(a, uint32(bQ))) = tA
	jX = 1
ch:
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = jX
	qn = Fn8801(m, b8, b+384, b+592, 19618064)
	a = m.M
	if qn != 0 {
		goto b9
	}
	qo = *(*int32)(unsafe.Add(a, uint32(b)+600))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = qo
	tB = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = tB
	jY = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < jY {
		goto aj
	}
	jZ = jY + -1
	*(*int32)(unsafe.Add(a, uint32(b8))) = jZ
	if jZ != 0 {
		goto aj
	}
	Fn2144(m, b8)
	a = m.M
aj:
	if hq&1 != 0 {
		goto ci
	}
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = lM
	qp = Fn8682(m, b+56, 19618064, 16780441, b+112)
	a = m.M
	if qp != 0 {
		goto b8
	}
	Fn9805(m, b+16, b7+8)
	a = m.M
	tC = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = tC
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = lK | base.I64_extend_i32_u(b+384)
	qq = Fn8682(m, b+68, 19618064, 16777407, b+112)
	a = m.M
	if qq != 0 {
		goto b7
	}
	goto ah
bZ:
	b7 = *(*int32)(unsafe.Add(a, uint32(b)+116))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = b7
	b8 = Fn2153(m, bv)
	a = m.M
	if b8 != 0 {
		goto cb
	}
	Q = b + 120
	p2 = 0
	p3 = *(*int32)(unsafe.Add(a, _consts[25]))
	jx = p3 + 88
	d5 = *(*int32)(unsafe.Add(a, uint32(jx)))
	*(*int32)(unsafe.Add(a, uint32(jx))) = p2
	if d5 == 0 {
		goto cj
	}
	p4 = *(*int32)(unsafe.Add(a, uint32(d5)+4))
	p5 = *(*int32)(unsafe.Add(a, _consts[23]))
	if p5 == 2 {
		goto ck
	}
	p6 = 0
	p7 = m.G0
	b9 = p7 - 16
	m.G0 = b9
	jy = *(*int32)(unsafe.Add(a, _consts[21]))
	*(*int32)(unsafe.Add(a, _consts[21])) = p6
	jz = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b9)+12)) = jz
	*(*int32)(unsafe.Add(a, uint32(b9)+8)) = jy
	*(*int32)(unsafe.Add(a, uint32(b9)+4)) = b + 639
	p8 = *(*int32)(unsafe.Add(a, _consts[23]))
	if p8 != 2 {
		goto cl
	}
	Fn4273(m, jz)
	a = m.M
	p9 = 0
	*(*int32)(unsafe.Add(a, _consts[21])) = jy
	qa = int32(*(*uint8)(unsafe.Add(a, _consts[22])))
	if qa == p9 {
		goto ak
	}
	Fn8563(m)
	a = m.M
ak:
	m.G0 = b9 + 16
ck:
	qb = *(*int32)(unsafe.Add(a, _consts[24]))
	if p4 == qb {
		goto ca
	}
	d6 = b + 120
	jA = 0
	qc = m.G0
	jB = 48
	E = qc - jB
	m.G0 = E
	*(*int32)(unsafe.Add(a, uint32(E)+32)) = d5
	*(*int64)(unsafe.Add(a, uint32(E)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(E)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(E)+8)) = uint8(jA)
	*(*uint8)(unsafe.Add(a, uint32(E)+36)) = uint8(jA)
	qd = 1
	*(*uint8)(unsafe.Add(a, uint32(E)+47)) = uint8(qd)
	Fn11411(m, E+36, E+47)
	a = m.M
	tp = *(*int64)(unsafe.Add(a, uint32(E)+32))
	*(*int64)(unsafe.Add(a, uint32(d6)+24)) = tp
	tq = *(*int64)(unsafe.Add(a, uint32(E)+24))
	*(*int64)(unsafe.Add(a, uint32(d6)+16)) = tq
	tr = *(*int64)(unsafe.Add(a, uint32(E)+16))
	*(*int64)(unsafe.Add(a, uint32(d6)+8)) = tr
	ts = *(*int64)(unsafe.Add(a, uint32(E)+8))
	*(*int64)(unsafe.Add(a, uint32(d6))) = ts
	m.G0 = E + jB
cm:
	tt = *(*int64)(unsafe.Add(a, uint32(Q)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = tt
	tu = *(*int64)(unsafe.Add(a, uint32(Q)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = tu
	tv = *(*int64)(unsafe.Add(a, uint32(Q)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = tv
	tw = *(*int64)(unsafe.Add(a, uint32(Q)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = tw
	jD = 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = jD
	jE = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = jE + -1
	if jE != jD {
		goto ab
	}
	cE = *(*int32)(unsafe.Add(a, uint32(b+464)))
	Fn9752(m, cE+8)
	a = m.M
	if cE == -1 {
		goto al
	}
	jF = *(*int32)(unsafe.Add(a, uint32(cE)+4))
	*(*int32)(unsafe.Add(a, uint32(cE)+4)) = jF + -1
	if jF != 1 {
		goto al
	}
	Fn12725(m, cE)
	a = m.M
al:
	goto ab
bV:
	p0 = m.G0
	a0 = p0 - 32
	m.G0 = a0
	*(*int32)(unsafe.Add(a, uint32(a0)+16)) = 81
	*(*int32)(unsafe.Add(a, uint32(a0)+12)) = 19590479
	p1 = 1
	*(*uint16)(unsafe.Add(a, uint32(a0)+28)) = uint16(p1)
	*(*int32)(unsafe.Add(a, uint32(a0)+24)) = 19590520
	*(*int32)(unsafe.Add(a, uint32(a0)+20)) = a0 + 12
	Fn11145(m, a0+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bW:
	eT = *(*int32)(unsafe.Add(a, uint32(b)+336))
	ht = *(*int32)(unsafe.Add(a, uint32(eT)))
	if 1073741823 < ht {
		goto am
	}
	hu = ht + -1
	*(*int32)(unsafe.Add(a, uint32(eT))) = hu
	if hu != 0 {
		goto am
	}
	Fn2144(m, eT)
	a = m.M
am:
	ck = *(*int32)(unsafe.Add(a, uint32(b)+84))
	hv = *(*int32)(unsafe.Add(a, uint32(b)+80))
	hw = *(*int32)(unsafe.Add(a, _consts[28]))
	if hw != 0 {
		eU = hw
		goto cn
	}
	nl = Fn8643(m)
	a = m.M
	eU = nl
cn:
	nm = *(*int32)(unsafe.Add(a, uint32(eU)+4))
	nn = *(*int32)(unsafe.Add(a, uint32(eU)))
	hx = *(*int32)(unsafe.Add(a, _consts[29]))
	if hx != 0 {
		bw = hx
		goto co
	}
	no = Fn8644(m)
	a = m.M
	bw = no
co:
	np = *(*int32)(unsafe.Add(a, uint32(nm)+12))
	nq = m.T0[np].(func(*base.Module, int32) int32)(m, nn)
	a = m.M
	nr = 0
	sh = *(*int64)(unsafe.Add(a, _consts[30]))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = sh
	si = *(*int64)(unsafe.Add(a, _consts[31]))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = si
	cP = *(*int64)(unsafe.Add(a, uint32(bw+8)))
	cQ = cP ^ base.I64_extend_i32_u(nq)
	c = 56
	d = 65280
	e = 40
	f = 16711680
	g = 24
	h = 4278190080
	i = 8
	aj = -6364136223846793006
	a2 = (cQ<<(uint(c)%64) | cQ&d<<(uint(e)%64) | (cQ&f<<(uint(g)%64) | cQ&h<<(uint(i)%64)) | (int64(uint64(cP)>>(uint(i)%64))&h | int64(uint64(cP)>>(uint(g)%64))&f | (int64(uint64(cP)>>(uint(e)%64))&d | int64(uint64(cP)>>(uint(c)%64))))) * aj
	ak = 3278503208170049880
	eu = a2<<(uint(c)%64) | a2&d<<(uint(e)%64) | (a2&f<<(uint(g)%64) | a2&h<<(uint(i)%64)) | (int64(uint64(a2)>>(uint(i)%64))&h | int64(uint64(a2)>>(uint(g)%64))&f | (int64(uint64(a2)>>(uint(e)%64))&d | int64(uint64(a2)>>(uint(c)%64)))) ^ cQ*ak
	lN = *(*int64)(unsafe.Add(a, uint32(bw)+56))
	al = eu ^ lN
	a3 = (al<<(uint(c)%64) | al&d<<(uint(e)%64) | (al&f<<(uint(g)%64) | al&h<<(uint(i)%64)) | (int64(uint64(al)>>(uint(i)%64))&h | int64(uint64(al)>>(uint(g)%64))&f | (int64(uint64(al)>>(uint(e)%64))&d | int64(uint64(al)>>(uint(c)%64))))) * aj
	lO = *(*int64)(unsafe.Add(a, uint32(bw)+32))
	am = al*ak ^ (a3<<(uint(c)%64) | a3&d<<(uint(e)%64) | (a3&f<<(uint(g)%64) | a3&h<<(uint(i)%64)) | (int64(uint64(a3)>>(uint(i)%64))&h | int64(uint64(a3)>>(uint(g)%64))&f | (int64(uint64(a3)>>(uint(e)%64))&d | int64(uint64(a3)>>(uint(c)%64))))) ^ lO
	a4 = (am<<(uint(c)%64) | am&d<<(uint(e)%64) | (am&f<<(uint(g)%64) | am&h<<(uint(i)%64)) | (int64(uint64(am)>>(uint(i)%64))&h | int64(uint64(am)>>(uint(g)%64))&f | (int64(uint64(am)>>(uint(e)%64))&d | int64(uint64(am)>>(uint(c)%64))))) * aj
	V = a4<<(uint(c)%64) | a4&d<<(uint(e)%64) | (a4&f<<(uint(g)%64) | a4&h<<(uint(i)%64)) | (int64(uint64(a4)>>(uint(i)%64))&h | int64(uint64(a4)>>(uint(g)%64))&f | (int64(uint64(a4)>>(uint(e)%64))&d | int64(uint64(a4)>>(uint(c)%64)))) ^ am*ak
	an = *(*int64)(unsafe.Add(a, uint32(bw)))
	ev = an ^ -1
	a5 = (V<<(uint(c)%64) | V&d<<(uint(e)%64) | (V&f<<(uint(g)%64) | V&h<<(uint(i)%64)) | (int64(uint64(V)>>(uint(i)%64))&h | int64(uint64(V)>>(uint(g)%64))&f | (int64(uint64(V)>>(uint(e)%64))&d | int64(uint64(V)>>(uint(c)%64))))) * ev
	ew = an<<(uint(c)%64) | an&d<<(uint(e)%64) | (an&f<<(uint(g)%64) | an&h<<(uint(i)%64)) | (int64(uint64(an)>>(uint(i)%64))&h | int64(uint64(an)>>(uint(g)%64))&f | (int64(uint64(an)>>(uint(e)%64))&d | int64(uint64(an)>>(uint(c)%64))))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = base.I64_rotl(a5<<(uint(c)%64)|a5&d<<(uint(e)%64)|(a5&f<<(uint(g)%64)|a5&h<<(uint(i)%64))|(int64(uint64(a5)>>(uint(i)%64))&h|int64(uint64(a5)>>(uint(g)%64))&f|(int64(uint64(a5)>>(uint(e)%64))&d|int64(uint64(a5)>>(uint(c)%64))))^V*ew, V)
	lP = *(*int64)(unsafe.Add(a, uint32(bw)+48))
	ao = eu ^ lP
	a6 = (ao<<(uint(c)%64) | ao&d<<(uint(e)%64) | (ao&f<<(uint(g)%64) | ao&h<<(uint(i)%64)) | (int64(uint64(ao)>>(uint(i)%64))&h | int64(uint64(ao)>>(uint(g)%64))&f | (int64(uint64(ao)>>(uint(e)%64))&d | int64(uint64(ao)>>(uint(c)%64))))) * aj
	lQ = *(*int64)(unsafe.Add(a, uint32(bw)+40))
	ap = ao*ak ^ (a6<<(uint(c)%64) | a6&d<<(uint(e)%64) | (a6&f<<(uint(g)%64) | a6&h<<(uint(i)%64)) | (int64(uint64(a6)>>(uint(i)%64))&h | int64(uint64(a6)>>(uint(g)%64))&f | (int64(uint64(a6)>>(uint(e)%64))&d | int64(uint64(a6)>>(uint(c)%64))))) ^ lQ
	a7 = (ap<<(uint(c)%64) | ap&d<<(uint(e)%64) | (ap&f<<(uint(g)%64) | ap&h<<(uint(i)%64)) | (int64(uint64(ap)>>(uint(i)%64))&h | int64(uint64(ap)>>(uint(g)%64))&f | (int64(uint64(ap)>>(uint(e)%64))&d | int64(uint64(ap)>>(uint(c)%64))))) * aj
	W = a7<<(uint(c)%64) | a7&d<<(uint(e)%64) | (a7&f<<(uint(g)%64) | a7&h<<(uint(i)%64)) | (int64(uint64(a7)>>(uint(i)%64))&h | int64(uint64(a7)>>(uint(g)%64))&f | (int64(uint64(a7)>>(uint(e)%64))&d | int64(uint64(a7)>>(uint(c)%64)))) ^ ap*ak
	a8 = (W<<(uint(c)%64) | W&d<<(uint(e)%64) | (W&f<<(uint(g)%64) | W&h<<(uint(i)%64)) | (int64(uint64(W)>>(uint(i)%64))&h | int64(uint64(W)>>(uint(g)%64))&f | (int64(uint64(W)>>(uint(e)%64))&d | int64(uint64(W)>>(uint(c)%64))))) * ev
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = base.I64_rotl(a8<<(uint(c)%64)|a8&d<<(uint(e)%64)|(a8&f<<(uint(g)%64)|a8&h<<(uint(i)%64))|(int64(uint64(a8)>>(uint(i)%64))&h|int64(uint64(a8)>>(uint(g)%64))&f|(int64(uint64(a8)>>(uint(e)%64))&d|int64(uint64(a8)>>(uint(c)%64))))^W*ew, W)
	aq = eu ^ lQ
	a9 = (aq<<(uint(c)%64) | aq&d<<(uint(e)%64) | (aq&f<<(uint(g)%64) | aq&h<<(uint(i)%64)) | (int64(uint64(aq)>>(uint(i)%64))&h | int64(uint64(aq)>>(uint(g)%64))&f | (int64(uint64(aq)>>(uint(e)%64))&d | int64(uint64(aq)>>(uint(c)%64))))) * aj
	ar = lN ^ (aq*ak ^ (a9<<(uint(c)%64) | a9&d<<(uint(e)%64) | (a9&f<<(uint(g)%64) | a9&h<<(uint(i)%64)) | (int64(uint64(a9)>>(uint(i)%64))&h | int64(uint64(a9)>>(uint(g)%64))&f | (int64(uint64(a9)>>(uint(e)%64))&d | int64(uint64(a9)>>(uint(c)%64))))))
	ba = (ar<<(uint(c)%64) | ar&d<<(uint(e)%64) | (ar&f<<(uint(g)%64) | ar&h<<(uint(i)%64)) | (int64(uint64(ar)>>(uint(i)%64))&h | int64(uint64(ar)>>(uint(g)%64))&f | (int64(uint64(ar)>>(uint(e)%64))&d | int64(uint64(ar)>>(uint(c)%64))))) * aj
	X = ba<<(uint(c)%64) | ba&d<<(uint(e)%64) | (ba&f<<(uint(g)%64) | ba&h<<(uint(i)%64)) | (int64(uint64(ba)>>(uint(i)%64))&h | int64(uint64(ba)>>(uint(g)%64))&f | (int64(uint64(ba)>>(uint(e)%64))&d | int64(uint64(ba)>>(uint(c)%64)))) ^ ar*ak
	bb = (X<<(uint(c)%64) | X&d<<(uint(e)%64) | (X&f<<(uint(g)%64) | X&h<<(uint(i)%64)) | (int64(uint64(X)>>(uint(i)%64))&h | int64(uint64(X)>>(uint(g)%64))&f | (int64(uint64(X)>>(uint(e)%64))&d | int64(uint64(X)>>(uint(c)%64))))) * ev
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = base.I64_rotl(bb<<(uint(c)%64)|bb&d<<(uint(e)%64)|(bb&f<<(uint(g)%64)|bb&h<<(uint(i)%64))|(int64(uint64(bb)>>(uint(i)%64))&h|int64(uint64(bb)>>(uint(g)%64))&f|(int64(uint64(bb)>>(uint(e)%64))&d|int64(uint64(bb)>>(uint(c)%64))))^X*ew, X)
	as = eu ^ lO
	bc = (as<<(uint(c)%64) | as&d<<(uint(e)%64) | (as&f<<(uint(g)%64) | as&h<<(uint(i)%64)) | (int64(uint64(as)>>(uint(i)%64))&h | int64(uint64(as)>>(uint(g)%64))&f | (int64(uint64(as)>>(uint(e)%64))&d | int64(uint64(as)>>(uint(c)%64))))) * aj
	at = lP ^ (as*ak ^ (bc<<(uint(c)%64) | bc&d<<(uint(e)%64) | (bc&f<<(uint(g)%64) | bc&h<<(uint(i)%64)) | (int64(uint64(bc)>>(uint(i)%64))&h | int64(uint64(bc)>>(uint(g)%64))&f | (int64(uint64(bc)>>(uint(e)%64))&d | int64(uint64(bc)>>(uint(c)%64))))))
	bd = (at<<(uint(c)%64) | at&d<<(uint(e)%64) | (at&f<<(uint(g)%64) | at&h<<(uint(i)%64)) | (int64(uint64(at)>>(uint(i)%64))&h | int64(uint64(at)>>(uint(g)%64))&f | (int64(uint64(at)>>(uint(e)%64))&d | int64(uint64(at)>>(uint(c)%64))))) * aj
	Y = bd<<(uint(c)%64) | bd&d<<(uint(e)%64) | (bd&f<<(uint(g)%64) | bd&h<<(uint(i)%64)) | (int64(uint64(bd)>>(uint(i)%64))&h | int64(uint64(bd)>>(uint(g)%64))&f | (int64(uint64(bd)>>(uint(e)%64))&d | int64(uint64(bd)>>(uint(c)%64)))) ^ at*ak
	be = (Y<<(uint(c)%64) | Y&d<<(uint(e)%64) | (Y&f<<(uint(g)%64) | Y&h<<(uint(i)%64)) | (int64(uint64(Y)>>(uint(i)%64))&h | int64(uint64(Y)>>(uint(g)%64))&f | (int64(uint64(Y)>>(uint(e)%64))&d | int64(uint64(Y)>>(uint(c)%64))))) * ev
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = base.I64_rotl(be<<(uint(c)%64)|be&d<<(uint(e)%64)|(be&f<<(uint(g)%64)|be&h<<(uint(i)%64))|(int64(uint64(be)>>(uint(i)%64))&h|int64(uint64(be)>>(uint(g)%64))&f|(int64(uint64(be)>>(uint(e)%64))&d|int64(uint64(be)>>(uint(c)%64))))^Y*ew, Y)
	hy = *(*int32)(unsafe.Add(a, _consts[28]))
	if hy != 0 {
		eV = hy
		goto cp
	}
	ns = Fn8643(m)
	a = m.M
	eV = ns
cp:
	nt = *(*int32)(unsafe.Add(a, uint32(eV)+4))
	nu = *(*int32)(unsafe.Add(a, uint32(eV)))
	hz = *(*int32)(unsafe.Add(a, _consts[29]))
	if hz != 0 {
		bx = hz
		goto cq
	}
	nv = Fn8644(m)
	a = m.M
	bx = nv
cq:
	nw = *(*int32)(unsafe.Add(a, uint32(nt)+12))
	nx = m.T0[nw].(func(*base.Module, int32) int32)(m, nu)
	a = m.M
	ny = 0
	sj = *(*int64)(unsafe.Add(a, _consts[30]))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = sj
	sk = *(*int64)(unsafe.Add(a, _consts[31]))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = sk
	cR = *(*int64)(unsafe.Add(a, uint32(bx+8)))
	cS = cR ^ base.I64_extend_i32_u(nx)
	j = 56
	k = 65280
	l = 40
	n = 16711680
	o = 24
	p = 4278190080
	q = 8
	au = -6364136223846793006
	bf = (cS<<(uint(j)%64) | cS&k<<(uint(l)%64) | (cS&n<<(uint(o)%64) | cS&p<<(uint(q)%64)) | (int64(uint64(cR)>>(uint(q)%64))&p | int64(uint64(cR)>>(uint(o)%64))&n | (int64(uint64(cR)>>(uint(l)%64))&k | int64(uint64(cR)>>(uint(j)%64))))) * au
	av = 3278503208170049880
	ex = bf<<(uint(j)%64) | bf&k<<(uint(l)%64) | (bf&n<<(uint(o)%64) | bf&p<<(uint(q)%64)) | (int64(uint64(bf)>>(uint(q)%64))&p | int64(uint64(bf)>>(uint(o)%64))&n | (int64(uint64(bf)>>(uint(l)%64))&k | int64(uint64(bf)>>(uint(j)%64)))) ^ cS*av
	lR = *(*int64)(unsafe.Add(a, uint32(bx)+56))
	aw = ex ^ lR
	bg = (aw<<(uint(j)%64) | aw&k<<(uint(l)%64) | (aw&n<<(uint(o)%64) | aw&p<<(uint(q)%64)) | (int64(uint64(aw)>>(uint(q)%64))&p | int64(uint64(aw)>>(uint(o)%64))&n | (int64(uint64(aw)>>(uint(l)%64))&k | int64(uint64(aw)>>(uint(j)%64))))) * au
	lS = *(*int64)(unsafe.Add(a, uint32(bx)+32))
	ax = aw*av ^ (bg<<(uint(j)%64) | bg&k<<(uint(l)%64) | (bg&n<<(uint(o)%64) | bg&p<<(uint(q)%64)) | (int64(uint64(bg)>>(uint(q)%64))&p | int64(uint64(bg)>>(uint(o)%64))&n | (int64(uint64(bg)>>(uint(l)%64))&k | int64(uint64(bg)>>(uint(j)%64))))) ^ lS
	bh = (ax<<(uint(j)%64) | ax&k<<(uint(l)%64) | (ax&n<<(uint(o)%64) | ax&p<<(uint(q)%64)) | (int64(uint64(ax)>>(uint(q)%64))&p | int64(uint64(ax)>>(uint(o)%64))&n | (int64(uint64(ax)>>(uint(l)%64))&k | int64(uint64(ax)>>(uint(j)%64))))) * au
	Z = bh<<(uint(j)%64) | bh&k<<(uint(l)%64) | (bh&n<<(uint(o)%64) | bh&p<<(uint(q)%64)) | (int64(uint64(bh)>>(uint(q)%64))&p | int64(uint64(bh)>>(uint(o)%64))&n | (int64(uint64(bh)>>(uint(l)%64))&k | int64(uint64(bh)>>(uint(j)%64)))) ^ ax*av
	ay = *(*int64)(unsafe.Add(a, uint32(bx)))
	ey = ay ^ -1
	bi = (Z<<(uint(j)%64) | Z&k<<(uint(l)%64) | (Z&n<<(uint(o)%64) | Z&p<<(uint(q)%64)) | (int64(uint64(Z)>>(uint(q)%64))&p | int64(uint64(Z)>>(uint(o)%64))&n | (int64(uint64(Z)>>(uint(l)%64))&k | int64(uint64(Z)>>(uint(j)%64))))) * ey
	ez = ay<<(uint(j)%64) | ay&k<<(uint(l)%64) | (ay&n<<(uint(o)%64) | ay&p<<(uint(q)%64)) | (int64(uint64(ay)>>(uint(q)%64))&p | int64(uint64(ay)>>(uint(o)%64))&n | (int64(uint64(ay)>>(uint(l)%64))&k | int64(uint64(ay)>>(uint(j)%64))))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = base.I64_rotl(bi<<(uint(j)%64)|bi&k<<(uint(l)%64)|(bi&n<<(uint(o)%64)|bi&p<<(uint(q)%64))|(int64(uint64(bi)>>(uint(q)%64))&p|int64(uint64(bi)>>(uint(o)%64))&n|(int64(uint64(bi)>>(uint(l)%64))&k|int64(uint64(bi)>>(uint(j)%64))))^Z*ez, Z)
	lT = *(*int64)(unsafe.Add(a, uint32(bx)+48))
	az = ex ^ lT
	bj = (az<<(uint(j)%64) | az&k<<(uint(l)%64) | (az&n<<(uint(o)%64) | az&p<<(uint(q)%64)) | (int64(uint64(az)>>(uint(q)%64))&p | int64(uint64(az)>>(uint(o)%64))&n | (int64(uint64(az)>>(uint(l)%64))&k | int64(uint64(az)>>(uint(j)%64))))) * au
	lU = *(*int64)(unsafe.Add(a, uint32(bx)+40))
	aA = az*av ^ (bj<<(uint(j)%64) | bj&k<<(uint(l)%64) | (bj&n<<(uint(o)%64) | bj&p<<(uint(q)%64)) | (int64(uint64(bj)>>(uint(q)%64))&p | int64(uint64(bj)>>(uint(o)%64))&n | (int64(uint64(bj)>>(uint(l)%64))&k | int64(uint64(bj)>>(uint(j)%64))))) ^ lU
	bk = (aA<<(uint(j)%64) | aA&k<<(uint(l)%64) | (aA&n<<(uint(o)%64) | aA&p<<(uint(q)%64)) | (int64(uint64(aA)>>(uint(q)%64))&p | int64(uint64(aA)>>(uint(o)%64))&n | (int64(uint64(aA)>>(uint(l)%64))&k | int64(uint64(aA)>>(uint(j)%64))))) * au
	aa = bk<<(uint(j)%64) | bk&k<<(uint(l)%64) | (bk&n<<(uint(o)%64) | bk&p<<(uint(q)%64)) | (int64(uint64(bk)>>(uint(q)%64))&p | int64(uint64(bk)>>(uint(o)%64))&n | (int64(uint64(bk)>>(uint(l)%64))&k | int64(uint64(bk)>>(uint(j)%64)))) ^ aA*av
	bl = (aa<<(uint(j)%64) | aa&k<<(uint(l)%64) | (aa&n<<(uint(o)%64) | aa&p<<(uint(q)%64)) | (int64(uint64(aa)>>(uint(q)%64))&p | int64(uint64(aa)>>(uint(o)%64))&n | (int64(uint64(aa)>>(uint(l)%64))&k | int64(uint64(aa)>>(uint(j)%64))))) * ey
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = base.I64_rotl(bl<<(uint(j)%64)|bl&k<<(uint(l)%64)|(bl&n<<(uint(o)%64)|bl&p<<(uint(q)%64))|(int64(uint64(bl)>>(uint(q)%64))&p|int64(uint64(bl)>>(uint(o)%64))&n|(int64(uint64(bl)>>(uint(l)%64))&k|int64(uint64(bl)>>(uint(j)%64))))^aa*ez, aa)
	aB = ex ^ lU
	bm = (aB<<(uint(j)%64) | aB&k<<(uint(l)%64) | (aB&n<<(uint(o)%64) | aB&p<<(uint(q)%64)) | (int64(uint64(aB)>>(uint(q)%64))&p | int64(uint64(aB)>>(uint(o)%64))&n | (int64(uint64(aB)>>(uint(l)%64))&k | int64(uint64(aB)>>(uint(j)%64))))) * au
	aC = lR ^ (aB*av ^ (bm<<(uint(j)%64) | bm&k<<(uint(l)%64) | (bm&n<<(uint(o)%64) | bm&p<<(uint(q)%64)) | (int64(uint64(bm)>>(uint(q)%64))&p | int64(uint64(bm)>>(uint(o)%64))&n | (int64(uint64(bm)>>(uint(l)%64))&k | int64(uint64(bm)>>(uint(j)%64))))))
	bn = (aC<<(uint(j)%64) | aC&k<<(uint(l)%64) | (aC&n<<(uint(o)%64) | aC&p<<(uint(q)%64)) | (int64(uint64(aC)>>(uint(q)%64))&p | int64(uint64(aC)>>(uint(o)%64))&n | (int64(uint64(aC)>>(uint(l)%64))&k | int64(uint64(aC)>>(uint(j)%64))))) * au
	ab = bn<<(uint(j)%64) | bn&k<<(uint(l)%64) | (bn&n<<(uint(o)%64) | bn&p<<(uint(q)%64)) | (int64(uint64(bn)>>(uint(q)%64))&p | int64(uint64(bn)>>(uint(o)%64))&n | (int64(uint64(bn)>>(uint(l)%64))&k | int64(uint64(bn)>>(uint(j)%64)))) ^ aC*av
	bo = (ab<<(uint(j)%64) | ab&k<<(uint(l)%64) | (ab&n<<(uint(o)%64) | ab&p<<(uint(q)%64)) | (int64(uint64(ab)>>(uint(q)%64))&p | int64(uint64(ab)>>(uint(o)%64))&n | (int64(uint64(ab)>>(uint(l)%64))&k | int64(uint64(ab)>>(uint(j)%64))))) * ey
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = base.I64_rotl(bo<<(uint(j)%64)|bo&k<<(uint(l)%64)|(bo&n<<(uint(o)%64)|bo&p<<(uint(q)%64))|(int64(uint64(bo)>>(uint(q)%64))&p|int64(uint64(bo)>>(uint(o)%64))&n|(int64(uint64(bo)>>(uint(l)%64))&k|int64(uint64(bo)>>(uint(j)%64))))^ab*ez, ab)
	aD = ex ^ lS
	bp = (aD<<(uint(j)%64) | aD&k<<(uint(l)%64) | (aD&n<<(uint(o)%64) | aD&p<<(uint(q)%64)) | (int64(uint64(aD)>>(uint(q)%64))&p | int64(uint64(aD)>>(uint(o)%64))&n | (int64(uint64(aD)>>(uint(l)%64))&k | int64(uint64(aD)>>(uint(j)%64))))) * au
	aE = lT ^ (aD*av ^ (bp<<(uint(j)%64) | bp&k<<(uint(l)%64) | (bp&n<<(uint(o)%64) | bp&p<<(uint(q)%64)) | (int64(uint64(bp)>>(uint(q)%64))&p | int64(uint64(bp)>>(uint(o)%64))&n | (int64(uint64(bp)>>(uint(l)%64))&k | int64(uint64(bp)>>(uint(j)%64))))))
	bq = (aE<<(uint(j)%64) | aE&k<<(uint(l)%64) | (aE&n<<(uint(o)%64) | aE&p<<(uint(q)%64)) | (int64(uint64(aE)>>(uint(q)%64))&p | int64(uint64(aE)>>(uint(o)%64))&n | (int64(uint64(aE)>>(uint(l)%64))&k | int64(uint64(aE)>>(uint(j)%64))))) * au
	ac = bq<<(uint(j)%64) | bq&k<<(uint(l)%64) | (bq&n<<(uint(o)%64) | bq&p<<(uint(q)%64)) | (int64(uint64(bq)>>(uint(q)%64))&p | int64(uint64(bq)>>(uint(o)%64))&n | (int64(uint64(bq)>>(uint(l)%64))&k | int64(uint64(bq)>>(uint(j)%64)))) ^ aE*av
	br = (ac<<(uint(j)%64) | ac&k<<(uint(l)%64) | (ac&n<<(uint(o)%64) | ac&p<<(uint(q)%64)) | (int64(uint64(ac)>>(uint(q)%64))&p | int64(uint64(ac)>>(uint(o)%64))&n | (int64(uint64(ac)>>(uint(l)%64))&k | int64(uint64(ac)>>(uint(j)%64))))) * ey
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = base.I64_rotl(br<<(uint(j)%64)|br&k<<(uint(l)%64)|(br&n<<(uint(o)%64)|br&p<<(uint(q)%64))|(int64(uint64(br)>>(uint(q)%64))&p|int64(uint64(br)>>(uint(o)%64))&n|(int64(uint64(br)>>(uint(l)%64))&k|int64(uint64(br)>>(uint(j)%64))))^ac*ez, ac)
	de = *(*int32)(unsafe.Add(a, _consts[0]))
	df = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[1])))
	if df == ny {
		goto cr
	}
	nz = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[1]))) = nz
	nA = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[2])))
	*(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[2]))) = nA + -1
	Fn2197(m, df)
	a = m.M
	aG = df
cs:
	hB = 0
	hC = *(*int32)(unsafe.Add(a, _consts[0]))
	hD = *(*int32)(unsafe.Add(a, uint32(hC+3836)))
	hE = hD + 4
	hF = *(*int32)(unsafe.Add(a, uint32(hE)))
	eW = aG + -8
	*(*int32)(unsafe.Add(a, uint32(hF))) = eW
	hG = aG + -4
	nB = *(*int32)(unsafe.Add(a, uint32(hG)))
	*(*int32)(unsafe.Add(a, uint32(hG))) = hF | nB&3
	*(*int32)(unsafe.Add(a, uint32(aG+28))) = hB
	*(*int32)(unsafe.Add(a, uint32(aG+24))) = 20193444
	*(*int64)(unsafe.Add(a, uint32(aG+16))) = 0
	*(*int32)(unsafe.Add(a, uint32(aG+8))) = hB
	hH = hC + 3824
	nC = *(*int32)(unsafe.Add(a, uint32(hH)))
	*(*int32)(unsafe.Add(a, uint32(hH))) = nC + 1
	*(*int32)(unsafe.Add(a, uint32(eW))) = hD
	*(*int32)(unsafe.Add(a, uint32(hE))) = eW
	z = aG
ct:
	if z == 0 {
		goto cu
	}
	hI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+444)) = hI
	*(*int64)(unsafe.Add(a, uint32(b)+436)) = 17179869184
	dg = *(*int32)(unsafe.Add(a, _consts[0]))
	dh = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[1])))
	if dh == hI {
		goto cv
	}
	nD = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[1]))) = nD
	nE = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[2])))
	*(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[2]))) = nE + -1
	Fn2197(m, dh)
	a = m.M
	aH = dh
cw:
	hK = 0
	hL = *(*int32)(unsafe.Add(a, _consts[0]))
	hM = *(*int32)(unsafe.Add(a, uint32(hL+3836)))
	hN = hM + 4
	hO = *(*int32)(unsafe.Add(a, uint32(hN)))
	eX = aH + -8
	*(*int32)(unsafe.Add(a, uint32(hO))) = eX
	hP = aH + -4
	nF = *(*int32)(unsafe.Add(a, uint32(hP)))
	*(*int32)(unsafe.Add(a, uint32(hP))) = hO | nF&3
	*(*int32)(unsafe.Add(a, uint32(aH+28))) = hK
	*(*int32)(unsafe.Add(a, uint32(aH+24))) = 20193444
	*(*int64)(unsafe.Add(a, uint32(aH+16))) = 0
	*(*int32)(unsafe.Add(a, uint32(aH+8))) = hK
	hQ = hL + 3824
	nG = *(*int32)(unsafe.Add(a, uint32(hQ)))
	*(*int32)(unsafe.Add(a, uint32(hQ))) = nG + 1
	*(*int32)(unsafe.Add(a, uint32(eX))) = hM
	*(*int32)(unsafe.Add(a, uint32(hN))) = eX
	x = aH
cx:
	if x == 0 {
		goto cy
	}
	hR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+456)) = hR
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = 17179869184
	if bu != 0 {
		goto cz
	}
	hS = 0
	f7 = hS
	kJ = bQ
	ej = hS
	kK = hR
	f8 = t
	kL = t
	goto S
cu:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cr:
	hA = Fn4220(m, 20190240)
	a = m.M
	if hA != 0 {
		aG = hA
		goto cs
	}
	Fn1777(m, 20193444)
	a = m.M
	z = 0
	goto ct
cy:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cv:
	hJ = Fn4220(m, 20190240)
	a = m.M
	if hJ != 0 {
		aH = hJ
		goto cw
	}
	Fn1777(m, 20193444)
	a = m.M
	x = 0
	goto cx
cz:
	hT = ck + bu<<3
	r = b + 120
	cl = b + 608
	hU = b + 480
	eY = 0
	cm = ck
	eZ = eY
	e0 = bQ
	e1 = eY
	ae = eY
	af = 4
	e2 = t
	e3 = t
	e4 = t
	e5 = t
	e6 = t
	bS = t
	bT = t
	bU = t
	bV = t
	by = t
	bz = t
	bA = t
	aI = t
	aJ = t
	aK = t
	aL = t
cA:
	nH = *(*int32)(unsafe.Add(a, uint32(cm+4)))
	nI = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(b)+460)) = nI
	A = *(*int32)(unsafe.Add(a, uint32(b)+456))
	nJ = *(*int32)(unsafe.Add(a, uint32(b)+448))
	if A != nJ {
		goto an
	}
	di = b + 448
	nK = m.G0
	bB = nK - 16
	m.G0 = bB
	e7 = 4
	hV = *(*int32)(unsafe.Add(a, uint32(di)))
	nL = *(*int32)(unsafe.Add(a, uint32(di)+4))
	hW = hV << 1
	if uint32(e7) < uint32(hW) {
		goto cB
	}
	e8 = e7
cC:
	hX = 4
	Fn8635(m, bB+e7, hV, nL, e8, hX, hX)
	a = m.M
	nM = *(*int32)(unsafe.Add(a, uint32(bB)+4))
	if nM != 1 {
		goto cD
	}
	nN = *(*int32)(unsafe.Add(a, uint32(bB)+8))
	nO = *(*int32)(unsafe.Add(a, uint32(bB)+12))
	Fn8633(m, nN, nO)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
an:
	dj = cm + 8
	e9 = *(*int32)(unsafe.Add(a, uint32(b)+452))
	*(*int32)(unsafe.Add(a, uint32(e9+A<<2))) = nH
	hY = 1
	*(*int32)(unsafe.Add(a, uint32(b)+456)) = A + hY
	nQ = *(*int32)(unsafe.Add(a, uint32(b)+460))
	Fn10073(m, b+592, nQ, hY)
	a = m.M
	nR = *(*int32)(unsafe.Add(a, uint32(b)+592))
	if nR != -1 {
		goto cE
	}
	dk = int32(*(*uint8)(unsafe.Add(a, uint32(b)+596)))
	fa = *(*int32)(unsafe.Add(a, uint32(b)+460))
	cb = base.I64_extend_i32_u(A)
	if 1024 < uint64(cb) {
		goto cF
	}
	I = base.I32_wrap_i64(cb)<<4 + 20252432
l:
	if I == 0 {
		goto cG
	}
	fd = *(*int32)(unsafe.Add(a, uint32(x+4)))
	nW = int32(*(*uint8)(unsafe.Add(a, uint32(fd+87))))
	if nW&32 != 0 {
		goto cH
	}
	if fd == 20193232 {
		goto cI
	}
	nX = Fn2627(m, fd, 20193232)
	a = m.M
	if nX == 0 {
		goto cJ
	}
cI:
	nY = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4116(m, nY, 16792923)
	a = m.M
	co = -1
ao:
	n0 = base.B2i32(-1 < co)
	if -1 < co {
		fe = e2
		ff = e3
		fg = e4
		fh = e5
		goto cK
	}
	n1 = 0
	n2 = *(*int32)(unsafe.Add(a, _consts[25]))
	h4 = n2 + 88
	do = *(*int32)(unsafe.Add(a, uint32(h4)))
	*(*int32)(unsafe.Add(a, uint32(h4))) = n1
	if do == 0 {
		goto cL
	}
	n3 = *(*int32)(unsafe.Add(a, uint32(do)+4))
	n4 = *(*int32)(unsafe.Add(a, _consts[23]))
	if n4 == 2 {
		goto cM
	}
	n5 = 0
	n6 = m.G0
	bW = n6 - 16
	m.G0 = bW
	h5 = *(*int32)(unsafe.Add(a, _consts[21]))
	*(*int32)(unsafe.Add(a, _consts[21])) = n5
	h6 = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bW)+12)) = h6
	*(*int32)(unsafe.Add(a, uint32(bW)+8)) = h5
	*(*int32)(unsafe.Add(a, uint32(bW)+4)) = b + 639
	n7 = *(*int32)(unsafe.Add(a, _consts[23]))
	if n7 != 2 {
		goto cN
	}
	Fn4273(m, h6)
	a = m.M
	n8 = 0
	*(*int32)(unsafe.Add(a, _consts[21])) = h5
	n9 = int32(*(*uint8)(unsafe.Add(a, _consts[22])))
	if n9 == n8 {
		goto ap
	}
	Fn8563(m)
	a = m.M
ap:
	m.G0 = bW + 16
cM:
	oa = *(*int32)(unsafe.Add(a, _consts[24]))
	if n3 == oa {
		goto cO
	}
	h7 = 0
	ob = m.G0
	h8 = 48
	B = ob - h8
	m.G0 = B
	*(*int32)(unsafe.Add(a, uint32(B)+32)) = do
	*(*int64)(unsafe.Add(a, uint32(B)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(B)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(B)+8)) = uint8(h7)
	*(*uint8)(unsafe.Add(a, uint32(B)+36)) = uint8(h7)
	oc = 1
	*(*uint8)(unsafe.Add(a, uint32(B)+47)) = uint8(oc)
	Fn11411(m, B+36, B+47)
	a = m.M
	sl = *(*int64)(unsafe.Add(a, uint32(B)+32))
	*(*int64)(unsafe.Add(a, uint32(r)+24)) = sl
	sm = *(*int64)(unsafe.Add(a, uint32(B)+24))
	*(*int64)(unsafe.Add(a, uint32(r)+16)) = sm
	sn = *(*int64)(unsafe.Add(a, uint32(B)+16))
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = sn
	so = *(*int64)(unsafe.Add(a, uint32(B)+8))
	*(*int64)(unsafe.Add(a, uint32(r))) = so
	m.G0 = B + h8
	sp = *(*int64)(unsafe.Add(a, uint32(r)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = sp
	sq = *(*int64)(unsafe.Add(a, uint32(r)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = sq
	sr = *(*int64)(unsafe.Add(a, uint32(r)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = sr
	ss = *(*int64)(unsafe.Add(a, uint32(r)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = ss
cP:
	st = *(*int64)(unsafe.Add(a, uint32(hU)))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = st
	su = *(*int64)(unsafe.Add(a, uint32(hU)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = su
	od = *(*int32)(unsafe.Add(a, uint32(b)+464))
	oe = *(*int32)(unsafe.Add(a, uint32(b)+468))
	of = *(*int32)(unsafe.Add(a, uint32(b)+472))
	og = *(*int32)(unsafe.Add(a, uint32(b)+476))
	fe = od
	ff = oe
	fg = of
	fh = og
cK:
	ia = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ia {
		goto aq
	}
	ib = ia + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = ib
	if ib != 0 {
		goto aq
	}
	Fn2144(m, I)
	a = m.M
aq:
	if -1 < co {
		goto cQ
	}
	sv = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = sv
	sw = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = sw
	bH = fe
	bI = ff
	bJ = fg
	bK = fh
	goto d
cB:
	e8 = hW
	goto cC
cD:
	nP = *(*int32)(unsafe.Add(a, uint32(bB)+8))
	*(*int32)(unsafe.Add(a, uint32(di))) = e8
	*(*int32)(unsafe.Add(a, uint32(di)+4)) = nP
	m.G0 = bB + 16
	goto an
ar:
	v = *(*int32)(unsafe.Add(a, uint32(b)+460))
	il = *(*int32)(unsafe.Add(a, uint32(v)+4))
	if il == 20189268 {
		goto cR
	}
	if il == 20225472 {
		goto cS
	}
	cp = *(*int32)(unsafe.Add(a, _consts[32]))
	if 1073741823 < cp {
		goto B
	}
	*(*int32)(unsafe.Add(a, _consts[32])) = cp + 1
	if cp == 1073741823 {
		goto B
	}
	*(*int32)(unsafe.Add(a, _consts[32])) = cp
	if cp != 0 {
		goto B
	}
	Fn2144(m, 20225472)
	a = m.M
B:
	J = Fn12723(m, 72)
	a = m.M
	if J == 0 {
		goto cT
	}
	im = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < im {
		goto cU
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = im + 1
cU:
	oh = 0
	sx = *(*int64)(unsafe.Add(a, _consts[33]))
	*(*int64)(unsafe.Add(a, uint32(r))) = sx
	sy = *(*int64)(unsafe.Add(a, _consts[34]))
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = sy
	sz = *(*int64)(unsafe.Add(a, _consts[35]))
	*(*int64)(unsafe.Add(a, uint32(r)+16)) = sz
	sA = *(*int64)(unsafe.Add(a, _consts[36]))
	*(*int64)(unsafe.Add(a, uint32(r)+24)) = sA
	sB = *(*int64)(unsafe.Add(a, _consts[37]))
	*(*int64)(unsafe.Add(a, uint32(r)+32)) = sB
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = v
	in = -1
	*(*int32)(unsafe.Add(a, uint32(J))) = in
	sC = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(J)+8)) = sC
	sD = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(J)+16)) = sD
	sE = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(J)+24)) = sE
	sF = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(J)+32)) = sF
	sG = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(J)+40)) = sG
	sH = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(J)+48)) = sH
	*(*int32)(unsafe.Add(a, uint32(J)+56)) = in
	*(*int32)(unsafe.Add(a, uint32(b)+472)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+476)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = 4294967296
	Fn9637(m, b+464)
	a = m.M
	fm = *(*int32)(unsafe.Add(a, uint32(b)+460))
	cc = base.I64_extend_i32_u(A)
	if 1024 < uint64(cc) {
		goto cV
	}
	K = base.I32_wrap_i64(cc)<<4 + 20252432
m:
	if K != 0 {
		goto cW
	}
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cE:
	Fn9637(m, b+592)
	a = m.M
	fi = eZ
	fj = e0
	fk = e1
	ih = e2
	ii = e3
	ij = e4
	ik = e5
	fl = e6
	goto ar
cO:
	Fn8570(m, do)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cG:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cF:
	if 1073741823 < uint64(cb) {
		goto cX
	}
	nS = 0
	dl = *(*int32)(unsafe.Add(a, _consts[0]))
	dm = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[38])))
	if dm == nS {
		goto cY
	}
	nT = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[38]))) = nT
	nU = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[39]))) = nU + -1
	Fn2197(m, dm)
	a = m.M
	dn = dm
cZ:
	*(*int32)(unsafe.Add(a, uint32(dn+12))) = base.I32_wrap_i64(cb)
	h0 = 8
	*(*int32)(unsafe.Add(a, uint32(dn+h0))) = h0
	I = dn
	goto l
cX:
	if uint64(cb) < 1152921504606846976 {
		goto c0
	}
	h1 = 3
c1:
	fb = Fn1646(m, h1)
	a = m.M
	if fb != 0 {
		goto c2
	}
	I = 0
	goto l
cY:
	cn = Fn2372(m, 16)
	a = m.M
	if cn == 0 {
		nV = Fn4137(m)
		a = m.M
		I = 0
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(cn+4))) = 20189268
	hZ = *(*int32)(unsafe.Add(a, _consts[40]))
	if 1073741823 < hZ {
		goto c3
	}
	*(*int32)(unsafe.Add(a, _consts[40])) = hZ + 1
c3:
	Fn2197(m, cn)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cn+8))) = 1
	dn = cn
	goto cZ
c2:
	gj = cb
	fc = fb + 12
c4:
	*(*int32)(unsafe.Add(a, uint32(fc))) = base.I32_wrap_i64(gj) & 1073741823
	lV = int64(uint64(gj) >> 30)
	if lV != 0 {
		gj = lV
		fc = fc + 4
		goto c4
	}
	I = fb
	goto l
c0:
	h1 = 2
	goto c1
cH:
	h2 = *(*int32)(unsafe.Add(a, uint32(fa)))
	if 1073741823 < h2 {
		goto c5
	}
	*(*int32)(unsafe.Add(a, uint32(fa))) = h2 + 1
c5:
	h3 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < h3 {
		goto c6
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = h3 + 1
c6:
	nZ = Fn1792(m, x, fa, I)
	a = m.M
	co = nZ
	goto ao
cJ:
	Fn4147(m, 16960634, 2799)
	a = m.M
	co = -1
	goto ao
cL:
	bX = b + 464
	dp = Fn12722(m, 8)
	a = m.M
	if dp != 0 {
		goto c7
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cN:
	Fn11406(m, bW+4)
	a = m.M
	goto ap
c7:
	*(*int32)(unsafe.Add(a, uint32(dp)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(dp))) = 19765396
	h9 = 0
	*(*uint8)(unsafe.Add(a, uint32(bX)+28)) = uint8(h9)
	*(*int32)(unsafe.Add(a, uint32(bX)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(bX)+20)) = dp
	*(*int32)(unsafe.Add(a, uint32(bX)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(bX)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(bX))) = uint8(h9)
	goto cP
cQ:
	if dk != 0 {
		goto c8
	}
	ic = e1
c9:
	if dk != 0 {
		goto da
	}
	id = e6
db:
	if dk != 0 {
		goto dc
	}
	ie = 1
dd:
	if dk != 0 {
		goto de
	}
	ig = A
df:
	fi = ie
	fj = ig
	fk = ic
	ih = fe
	ii = ff
	ij = fg
	ik = fh
	fl = id
	goto ar
c8:
	ic = 1
	goto c9
da:
	id = A
	goto db
dc:
	ie = eZ
	goto dd
de:
	ig = e0
	goto df
n:
	if dj == hT {
		f7 = fi
		kJ = fj
		ej = fk
		kK = cD
		f8 = cl
		kL = fl
		goto S
	}
	cm = dj
	eZ = fi
	e0 = fj
	e1 = fk
	ae = cD
	af = dT
	e2 = ih
	e3 = ii
	e4 = ij
	e5 = ik
	e6 = fl
	bS = dU
	bT = dV
	bU = dW
	bV = dX
	by = dY
	bz = dZ
	bA = d0
	aI = d1
	aJ = d2
	aK = d3
	aL = d4
	goto cA
b:
	fM = *(*int32)(unsafe.Add(a, uint32(b)+460))
	jv = *(*int32)(unsafe.Add(a, uint32(fM)))
	if 1073741823 < jv {
		cD = aN
		dT = aO
		dU = aP
		dV = aQ
		dW = aR
		dX = aS
		dY = aT
		dZ = aU
		d0 = aV
		d1 = aW
		d2 = aX
		d3 = aY
		d4 = aZ
		goto n
	}
	jw = jv + -1
	*(*int32)(unsafe.Add(a, uint32(fM))) = jw
	if jw != 0 {
		cD = aN
		dT = aO
		dU = aP
		dV = aQ
		dW = aR
		dX = aS
		dY = aT
		dZ = aU
		d0 = aV
		d1 = aW
		d2 = aX
		d3 = aY
		d4 = aZ
		goto n
	}
	Fn2144(m, fM)
	a = m.M
	cD = aN
	dT = aO
	dU = aP
	dV = aQ
	dW = aR
	dX = aS
	dY = aT
	dZ = aU
	d0 = aV
	d1 = aW
	d2 = aX
	d3 = aY
	d4 = aZ
	goto n
dg:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dh:
	Fn8570(m, dH)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
di:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dj:
	Fn8571(m, 1, aM)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cT:
	Fn11121(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
as:
	Fn10078(m, b+336, eA, A)
	a = m.M
	fD = *(*int32)(unsafe.Add(a, uint32(b)+460))
	ce = base.I64_extend_i32_u(A)
	if 1024 < uint64(ce) {
		goto dk
	}
	N = base.I32_wrap_i64(ce)<<4 + 20252432
o:
	if N == 0 {
		goto dg
	}
	fG = *(*int32)(unsafe.Add(a, uint32(x+4)))
	pN = int32(*(*uint8)(unsafe.Add(a, uint32(fG+87))))
	if pN&32 != 0 {
		goto dl
	}
	if fG == 20193232 {
		goto dm
	}
	pO = Fn2627(m, fG, 20193232)
	a = m.M
	if pO == 0 {
		goto dn
	}
dm:
	pP = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4116(m, pP, 16792923)
	a = m.M
	cC = -1
at:
	pR = base.B2i32(-1 < cC)
	if -1 < cC {
		fI = aI
		fJ = aJ
		fK = aK
		fL = aL
		goto do
	}
	pS = m.G0
	fH = pS - 16
	m.G0 = fH
	dR = Fn4125(m)
	a = m.M
	if dR == 0 {
		l6 = 0
		goto dp
	}
	pT = *(*int32)(unsafe.Add(a, uint32(dR)+4))
	pU = *(*int32)(unsafe.Add(a, _consts[23]))
	if pU == 2 {
		goto dq
	}
	Fn8564(m, fH+15)
	a = m.M
dq:
	pV = *(*int32)(unsafe.Add(a, _consts[24]))
	if pT == pV {
		goto dr
	}
	Fn8565(m, b+120, dR)
	a = m.M
	l6 = 1
dp:
	*(*int64)(unsafe.Add(a, uint32(b+112))) = l6
	m.G0 = fH + 16
	tg = *(*int64)(unsafe.Add(a, uint32(b)+112))
	if tg != 1 {
		goto ds
	}
	th = *(*int64)(unsafe.Add(a, uint32(r)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = th
	ti = *(*int64)(unsafe.Add(a, uint32(r)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = ti
	tj = *(*int64)(unsafe.Add(a, uint32(r)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = tj
	tk = *(*int64)(unsafe.Add(a, uint32(r)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = tk
dt:
	tl = *(*int64)(unsafe.Add(a, uint32(cl)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = tl
	tm = *(*int64)(unsafe.Add(a, uint32(cl)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = tm
	pW = *(*int32)(unsafe.Add(a, uint32(b)+592))
	pX = *(*int32)(unsafe.Add(a, uint32(b)+596))
	pY = *(*int32)(unsafe.Add(a, uint32(b)+600))
	pZ = *(*int32)(unsafe.Add(a, uint32(b)+604))
	fI = pW
	fJ = pX
	fK = pY
	fL = pZ
do:
	jt = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < jt {
		goto au
	}
	ju = jt + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = ju
	if ju != 0 {
		goto au
	}
	Fn2144(m, N)
	a = m.M
au:
	if -1 < cC {
		aN = ae
		aO = af
		aP = bS
		aQ = bT
		aR = bU
		aS = bV
		aT = by
		aU = bz
		aV = bA
		aW = fI
		aX = fJ
		aY = fK
		aZ = fL
		goto b
	}
	tn = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = tn
	to = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = to
	bH = fI
	bI = fJ
	bJ = fK
	bK = fL
	goto d
du:
	je = 0
	pt = m.G0
	jf = 48
	D = pt - jf
	m.G0 = D
	*(*int32)(unsafe.Add(a, uint32(D)+32)) = dt
	*(*int64)(unsafe.Add(a, uint32(D)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(D)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(D)+8)) = uint8(je)
	*(*uint8)(unsafe.Add(a, uint32(D)+36)) = uint8(je)
	pu = 1
	*(*uint8)(unsafe.Add(a, uint32(D)+47)) = uint8(pu)
	Fn11411(m, D+36, D+47)
	a = m.M
	s6 = *(*int64)(unsafe.Add(a, uint32(D)+32))
	*(*int64)(unsafe.Add(a, uint32(r)+24)) = s6
	s7 = *(*int64)(unsafe.Add(a, uint32(D)+24))
	*(*int64)(unsafe.Add(a, uint32(r)+16)) = s7
	s8 = *(*int64)(unsafe.Add(a, uint32(D)+16))
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = s8
	s9 = *(*int64)(unsafe.Add(a, uint32(D)+8))
	*(*int64)(unsafe.Add(a, uint32(r))) = s9
	m.G0 = D + jf
	pv = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if pv == 0 {
		goto e
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(b)+144))
	fC = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if fC == 0 {
		goto dv
	}
	jg = *(*int32)(unsafe.Add(a, uint32(b4)))
	if jg == 0 {
		goto dw
	}
	m.T0[jg].(func(*base.Module, int32))(m, fC)
	a = m.M
dw:
	pw = *(*int32)(unsafe.Add(a, uint32(b4)+4))
	if pw != 0 {
		Fn12726(m, fC)
		a = m.M
	}
e:
	cz = b + 112
	dL = *(*int32)(unsafe.Add(a, uint32(b)+460))
	pz = m.G0
	b5 = pz - 48
	m.G0 = b5
	cA = Fn1650(m, base.I64_extend_i32_u(A))
	a = m.M
	if cA == 0 {
		goto dx
	}
	pA = Fn1807(m, z, dL, cA)
	a = m.M
	if -1 < pA {
		l4 = 0
		goto dy
	}
	dM = Fn4125(m)
	a = m.M
	if dM == 0 {
		goto dz
	}
	pB = *(*int32)(unsafe.Add(a, uint32(dM)+4))
	pC = *(*int32)(unsafe.Add(a, _consts[23]))
	if pC == 2 {
		goto dA
	}
	Fn8564(m, b5+47)
	a = m.M
dA:
	pD = *(*int32)(unsafe.Add(a, _consts[24]))
	if pB == pD {
		goto dB
	}
	Fn8565(m, b5+8, dM)
	a = m.M
dC:
	dN = b5 + 8
	ta = *(*int64)(unsafe.Add(a, uint32(dN)+24))
	*(*int64)(unsafe.Add(a, uint32(cz)+32)) = ta
	tb = *(*int64)(unsafe.Add(a, uint32(dN)+16))
	*(*int64)(unsafe.Add(a, uint32(cz)+24)) = tb
	tc = *(*int64)(unsafe.Add(a, uint32(dN)+8))
	*(*int64)(unsafe.Add(a, uint32(cz)+16)) = tc
	td = *(*int64)(unsafe.Add(a, uint32(dN)))
	*(*int64)(unsafe.Add(a, uint32(cz)+8)) = td
	l4 = 1
dy:
	*(*int64)(unsafe.Add(a, uint32(cz))) = l4
	jj = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < jj {
		goto av
	}
	jk = jj + -1
	*(*int32)(unsafe.Add(a, uint32(cA))) = jk
	if jk != 0 {
		goto av
	}
	Fn2144(m, cA)
	a = m.M
av:
	jl = *(*int32)(unsafe.Add(a, uint32(dL)))
	if 1073741823 < jl {
		goto aw
	}
	jm = jl + -1
	*(*int32)(unsafe.Add(a, uint32(dL))) = jm
	if jm != 0 {
		goto aw
	}
	Fn2144(m, dL)
	a = m.M
aw:
	m.G0 = b5 + 48
	pE = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if pE == 0 {
		cD = ae
		dT = af
		dU = bS
		dV = bT
		dW = bU
		dX = bV
		dY = by
		dZ = bz
		d0 = bA
		d1 = aI
		d2 = aJ
		d3 = aK
		d4 = aL
		goto n
	}
	te = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = te
	tf = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = tf
	pF = *(*int32)(unsafe.Add(a, uint32(b)+132))
	pG = *(*int32)(unsafe.Add(a, uint32(b)+128))
	pH = *(*int32)(unsafe.Add(a, uint32(b)+124))
	pI = *(*int32)(unsafe.Add(a, uint32(b)+120))
	ed = pI
	ee = pH
	ef = pG
	eg = pF
	goto k
cW:
	fx = *(*int32)(unsafe.Add(a, uint32(z+4)))
	oY = int32(*(*uint8)(unsafe.Add(a, uint32(fx+87))))
	if oY&32 != 0 {
		goto dD
	}
	if fx == 20193232 {
		goto dE
	}
	oZ = Fn2627(m, fx, 20193232)
	a = m.M
	if oZ == 0 {
		goto dF
	}
dE:
	o0 = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4116(m, o0, 16792923)
	a = m.M
	cy = -1
ax:
	o2 = base.B2i32(-1 < cy)
	if -1 < cy {
		dJ = by
		b3 = bz
		ag = bA
		goto dG
	}
	o3 = 0
	o4 = *(*int32)(unsafe.Add(a, _consts[25]))
	iW = o4 + 88
	dH = *(*int32)(unsafe.Add(a, uint32(iW)))
	*(*int32)(unsafe.Add(a, uint32(iW))) = o3
	if dH == 0 {
		goto dH
	}
	o5 = *(*int32)(unsafe.Add(a, uint32(dH)+4))
	o6 = *(*int32)(unsafe.Add(a, _consts[23]))
	if o6 == 2 {
		goto dI
	}
	o7 = 0
	o8 = m.G0
	b1 = o8 - 16
	m.G0 = b1
	iX = *(*int32)(unsafe.Add(a, _consts[21]))
	*(*int32)(unsafe.Add(a, _consts[21])) = o7
	iY = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b1)+12)) = iY
	*(*int32)(unsafe.Add(a, uint32(b1)+8)) = iX
	*(*int32)(unsafe.Add(a, uint32(b1)+4)) = b + 639
	o9 = *(*int32)(unsafe.Add(a, _consts[23]))
	if o9 != 2 {
		goto dJ
	}
	Fn4273(m, iY)
	a = m.M
	pa = 0
	*(*int32)(unsafe.Add(a, _consts[21])) = iX
	pb = int32(*(*uint8)(unsafe.Add(a, _consts[22])))
	if pb == pa {
		goto ay
	}
	Fn8563(m)
	a = m.M
ay:
	m.G0 = b1 + 16
dI:
	pc = *(*int32)(unsafe.Add(a, _consts[24]))
	if o5 == pc {
		goto dh
	}
	iZ = 0
	pd = m.G0
	i0 = 48
	C = pd - i0
	m.G0 = C
	*(*int32)(unsafe.Add(a, uint32(C)+32)) = dH
	*(*int64)(unsafe.Add(a, uint32(C)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(C)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(C)+8)) = uint8(iZ)
	*(*uint8)(unsafe.Add(a, uint32(C)+36)) = uint8(iZ)
	pe = 1
	*(*uint8)(unsafe.Add(a, uint32(C)+47)) = uint8(pe)
	Fn11411(m, C+36, C+47)
	a = m.M
	sY = *(*int64)(unsafe.Add(a, uint32(C)+32))
	*(*int64)(unsafe.Add(a, uint32(r)+24)) = sY
	sZ = *(*int64)(unsafe.Add(a, uint32(C)+24))
	*(*int64)(unsafe.Add(a, uint32(r)+16)) = sZ
	s0 = *(*int64)(unsafe.Add(a, uint32(C)+16))
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = s0
	s1 = *(*int64)(unsafe.Add(a, uint32(C)+8))
	*(*int64)(unsafe.Add(a, uint32(r))) = s1
	m.G0 = C + i0
	s2 = *(*int64)(unsafe.Add(a, uint32(r)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = s2
	s3 = *(*int64)(unsafe.Add(a, uint32(r)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = s3
	s4 = *(*int64)(unsafe.Add(a, uint32(r)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = s4
	s5 = *(*int64)(unsafe.Add(a, uint32(r)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = s5
dK:
	pf = *(*int32)(unsafe.Add(a, uint32(b)+608))
	pg = *(*int32)(unsafe.Add(a, uint32(b)+612))
	ph = *(*int32)(unsafe.Add(a, uint32(b)+616))
	dJ = pf
	b3 = pg
	ag = ph
dG:
	i2 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < i2 {
		goto az
	}
	i3 = i2 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = i3
	if i3 != 0 {
		goto az
	}
	Fn2144(m, K)
	a = m.M
az:
	if -1 < cy {
		aN = ae
		aO = af
		aP = bS
		aQ = bT
		aR = bU
		aS = bV
		aT = dJ
		aU = b3
		aV = ag
		aW = aI
		aX = aJ
		aY = aK
		aZ = aL
		goto b
	}
	if dJ == 0 {
		goto f
	}
	if b3 == 0 {
		goto dL
	}
	i4 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if i4 == 0 {
		goto dM
	}
	m.T0[i4].(func(*base.Module, int32))(m, b3)
	a = m.M
dM:
	pi = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	if pi != 0 {
		Fn12726(m, b3)
		a = m.M
	}
f:
	fy = *(*int32)(unsafe.Add(a, uint32(b)+460))
	i7 = *(*int32)(unsafe.Add(a, uint32(fy)))
	if 1073741823 < i7 {
		i8 = fy
		goto dN
	}
	*(*int32)(unsafe.Add(a, uint32(fy))) = i7 + 1
	pl = *(*int32)(unsafe.Add(a, uint32(b)+460))
	i8 = pl
dN:
	fz = *(*int32)(unsafe.Add(a, uint32(b)+444))
	pm = *(*int32)(unsafe.Add(a, uint32(b)+436))
	if fz != pm {
		goto aA
	}
	dK = b + 436
	pn = m.G0
	bD = pn - 16
	m.G0 = bD
	fA = 4
	i9 = *(*int32)(unsafe.Add(a, uint32(dK)))
	po = *(*int32)(unsafe.Add(a, uint32(dK)+4))
	ja = i9 << 1
	if uint32(fA) < uint32(ja) {
		goto dO
	}
	fB = fA
dP:
	Fn8635(m, bD+fA, i9, po, fB, 4, 8)
	a = m.M
	pp = *(*int32)(unsafe.Add(a, uint32(bD)+4))
	if pp != 1 {
		goto dQ
	}
	pq = *(*int32)(unsafe.Add(a, uint32(bD)+8))
	pr = *(*int32)(unsafe.Add(a, uint32(bD)+12))
	Fn8633(m, pq, pr)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aB:
	iS = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < iS {
		bH = dD
		bI = dE
		bJ = dF
		bK = dG
		goto d
	}
	iT = iS + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = iT
	if iT != 0 {
		bH = dD
		bI = dE
		bJ = dF
		bK = dG
		goto d
	}
	Fn2144(m, v)
	a = m.M
	bH = dD
	bI = dE
	bJ = dF
	bK = dG
	goto d
C:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aM
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = fr
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aM
	Fn10075(m, b+384, b+112, A)
	a = m.M
	fs = *(*int32)(unsafe.Add(a, uint32(b)+460))
	cd = base.I64_extend_i32_u(A)
	if 1024 < uint64(cd) {
		goto dR
	}
	L = base.I32_wrap_i64(cd)<<4 + 20252432
p:
	if L == 0 {
		goto di
	}
	fv = *(*int32)(unsafe.Add(a, uint32(x+4)))
	oM = int32(*(*uint8)(unsafe.Add(a, uint32(fv+87))))
	if oM&32 != 0 {
		goto dS
	}
	if fv == 20193232 {
		goto dT
	}
	oN = Fn2627(m, fv, 20193232)
	a = m.M
	if oN == 0 {
		goto dU
	}
dT:
	oO = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4116(m, oO, 16792923)
	a = m.M
	dA = -1
aC:
	if -1 < dA {
		cu = bS
		cv = bT
		cw = bU
		cx = bV
		goto dV
	}
	oQ = m.G0
	fw = oQ - 16
	m.G0 = fw
	dB = Fn4125(m)
	a = m.M
	if dB == 0 {
		lZ = 0
		goto dW
	}
	oR = *(*int32)(unsafe.Add(a, uint32(dB)+4))
	oS = *(*int32)(unsafe.Add(a, _consts[23]))
	if oS == 2 {
		goto dX
	}
	Fn8564(m, fw+15)
	a = m.M
dX:
	oT = *(*int32)(unsafe.Add(a, _consts[24]))
	if oR == oT {
		goto dY
	}
	Fn8565(m, b+120, dB)
	a = m.M
	lZ = 1
dW:
	*(*int64)(unsafe.Add(a, uint32(b+112))) = lZ
	m.G0 = fw + 16
	sP = *(*int64)(unsafe.Add(a, uint32(b)+112))
	if sP != 1 {
		goto dZ
	}
	sQ = *(*int64)(unsafe.Add(a, uint32(r)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = sQ
	sR = *(*int64)(unsafe.Add(a, uint32(r)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = sR
	sS = *(*int64)(unsafe.Add(a, uint32(r)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = sS
	sT = *(*int64)(unsafe.Add(a, uint32(r)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = sT
d0:
	sU = *(*int64)(unsafe.Add(a, uint32(cl)))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = sU
	sV = *(*int64)(unsafe.Add(a, uint32(cl)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = sV
	oU = *(*int32)(unsafe.Add(a, uint32(b)+592))
	oV = *(*int32)(unsafe.Add(a, uint32(b)+596))
	oW = *(*int32)(unsafe.Add(a, uint32(b)+600))
	oX = *(*int32)(unsafe.Add(a, uint32(b)+604))
	cu = oU
	cv = oV
	cw = oW
	cx = oX
dV:
	iO = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < iO {
		goto aD
	}
	iP = iO + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = iP
	if iP != 0 {
		goto aD
	}
	Fn2144(m, L)
	a = m.M
aD:
	if dA < 0 {
		goto d1
	}
	iQ = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < iQ {
		aN = ae
		aO = af
		aP = cu
		aQ = cv
		aR = cw
		aS = cx
		aT = by
		aU = bz
		aV = bA
		aW = aI
		aX = aJ
		aY = aK
		aZ = aL
		goto b
	}
	iR = iQ + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = iR
	if iR != 0 {
		aN = ae
		aO = af
		aP = cu
		aQ = cv
		aR = cw
		aS = cx
		aT = by
		aU = bz
		aV = bA
		aW = aI
		aX = aJ
		aY = aK
		aZ = aL
		goto b
	}
	Fn2144(m, v)
	a = m.M
	aN = ae
	aO = af
	aP = cu
	aQ = cv
	aR = cw
	aS = cx
	aT = by
	aU = bz
	aV = bA
	aW = aI
	aX = aJ
	aY = aK
	aZ = aL
	goto b
d2:
	dw = Fn12723(m, aM)
	a = m.M
	if dw == 0 {
		goto dj
	}
	if aM == 0 {
		fr = dw
		goto C
	}
	base.MemoryCopy(m, dw, is, aM)
	fr = dw
	goto C
d3:
	oB = *(*int32)(unsafe.Add(a, uint32(b)+124))
	sJ = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = sJ
	sK = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = sK
	sL = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = sL
	*(*int32)(unsafe.Add(a, uint32(b)+604)) = oB
	*(*int32)(unsafe.Add(a, uint32(b)+600)) = aM
	*(*int32)(unsafe.Add(a, uint32(b)+596)) = is
	*(*int32)(unsafe.Add(a, uint32(b)+592)) = it
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = base.I64_extend_i32_u(int32(4889))<<32 | base.I64_extend_i32_u(b+460)
	bZ = b + 112
	iE = 16778347
	fq = b + 504
	oC = m.G0
	cs = oC - 16
	m.G0 = cs
	if fq&1 == 0 {
		goto d4
	}
	du = Fn12722(m, 8)
	a = m.M
	if du == 0 {
		goto d5
	}
	*(*int32)(unsafe.Add(a, uint32(du))) = iE
	*(*int32)(unsafe.Add(a, uint32(du)+4)) = int32(uint32(fq) >> 1)
	iF = 19578008
	iG = du
d6:
	iH = 0
	*(*uint8)(unsafe.Add(a, uint32(bZ)+28)) = uint8(iH)
	*(*int32)(unsafe.Add(a, uint32(bZ)+24)) = iF
	*(*int32)(unsafe.Add(a, uint32(bZ)+20)) = iG
	*(*int32)(unsafe.Add(a, uint32(bZ)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(bZ)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(bZ))) = uint8(iH)
	m.G0 = cs + 16
	Fn9637(m, b+592)
	a = m.M
	sN = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = sN
	sO = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = sO
	oE = *(*int32)(unsafe.Add(a, uint32(b)+112))
	oF = *(*int32)(unsafe.Add(a, uint32(b)+116))
	oG = *(*int32)(unsafe.Add(a, uint32(b)+120))
	oH = *(*int32)(unsafe.Add(a, uint32(b)+124))
	dD = oE
	dE = oF
	dF = oG
	dG = oH
	goto aB
cR:
	om = m.G0
	cr = om - 16
	m.G0 = cr
	if v != 0 {
		goto d7
	}
	Fn4147(m, 16960771, 1591)
	a = m.M
	eA = -1
aE:
	m.G0 = cr + 16
	if eA != -1 {
		goto as
	}
	or = 0
	os = *(*int32)(unsafe.Add(a, _consts[25]))
	iB = os + 88
	dt = *(*int32)(unsafe.Add(a, uint32(iB)))
	*(*int32)(unsafe.Add(a, uint32(iB))) = or
	if dt == 0 {
		goto as
	}
	ot = *(*int32)(unsafe.Add(a, uint32(dt)+4))
	ou = *(*int32)(unsafe.Add(a, _consts[23]))
	if ou == 2 {
		goto d8
	}
	ov = 0
	ow = m.G0
	bY = ow - 16
	m.G0 = bY
	iC = *(*int32)(unsafe.Add(a, _consts[21]))
	*(*int32)(unsafe.Add(a, _consts[21])) = ov
	iD = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bY)+12)) = iD
	*(*int32)(unsafe.Add(a, uint32(bY)+8)) = iC
	*(*int32)(unsafe.Add(a, uint32(bY)+4)) = b + 639
	ox = *(*int32)(unsafe.Add(a, _consts[23]))
	if ox != 2 {
		goto d9
	}
	Fn4273(m, iD)
	a = m.M
	oy = 0
	*(*int32)(unsafe.Add(a, _consts[21])) = iC
	oz = int32(*(*uint8)(unsafe.Add(a, _consts[22])))
	if oz == oy {
		goto aF
	}
	Fn8563(m)
	a = m.M
aF:
	m.G0 = bY + 16
d8:
	oA = *(*int32)(unsafe.Add(a, _consts[24]))
	if ot != oA {
		goto du
	}
	Fn8570(m, dt)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cS:
	ir = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ir {
		goto ea
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = ir + 1
ea:
	*(*int32)(unsafe.Add(a, uint32(b)+472)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = -4294967297
	Fn9641(m, b+112, v)
	a = m.M
	aM = *(*int32)(unsafe.Add(a, uint32(b)+120))
	is = *(*int32)(unsafe.Add(a, uint32(b)+116))
	it = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if it != -1 {
		goto d3
	}
	if aM != 0 {
		goto d2
	}
	fr = 1
	goto C
cV:
	if 1073741823 < uint64(cc) {
		goto eb
	}
	oi = 0
	dq = *(*int32)(unsafe.Add(a, _consts[0]))
	dr = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[38])))
	if dr == oi {
		goto ec
	}
	oj = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[38]))) = oj
	ok = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[39]))) = ok + -1
	Fn2197(m, dr)
	a = m.M
	ds = dr
ed:
	*(*int32)(unsafe.Add(a, uint32(ds+12))) = base.I32_wrap_i64(cc)
	ip = 8
	*(*int32)(unsafe.Add(a, uint32(ds+ip))) = ip
	K = ds
	goto m
eb:
	if uint64(cc) < 1152921504606846976 {
		goto ee
	}
	iq = 3
ef:
	fn = Fn1646(m, iq)
	a = m.M
	if fn != 0 {
		goto eg
	}
	K = 0
	goto m
ec:
	cq = Fn2372(m, 16)
	a = m.M
	if cq == 0 {
		ol = Fn4137(m)
		a = m.M
		K = 0
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(cq+4))) = 20189268
	io = *(*int32)(unsafe.Add(a, _consts[40]))
	if 1073741823 < io {
		goto eh
	}
	*(*int32)(unsafe.Add(a, _consts[40])) = io + 1
eh:
	Fn2197(m, cq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cq+8))) = 1
	ds = cq
	goto ed
eg:
	gk = cc
	fo = fn + 12
ei:
	*(*int32)(unsafe.Add(a, uint32(fo))) = base.I32_wrap_i64(gk) & 1073741823
	lW = int64(uint64(gk) >> 30)
	if lW != 0 {
		gk = lW
		fo = fo + 4
		goto ei
	}
	K = fn
	goto m
ee:
	iq = 2
	goto ef
d7:
	on = *(*int32)(unsafe.Add(a, uint32(v+4)))
	oo = *(*int32)(unsafe.Add(a, uint32(on+84)))
	iu = oo & 16777216
	if iu != 0 {
		bC = v
		goto aG
	}
	iv = Fn507(m, v)
	a = m.M
	if iv != 0 {
		bC = iv
		goto aG
	}
	eA = -1
	goto aE
aG:
	iw = *(*int32)(unsafe.Add(a, uint32(bC+8)))
	if 15 < uint32(iw) {
		goto ej
	}
	op = *(*int32)(unsafe.Add(a, uint32(bC+12)))
	*(*int64)(unsafe.Add(a, uint32(cr)+8)) = base.I64_extend_i32_s(op * (1 - iw&3))
	iy = 0
ek:
	if iu != 0 {
		goto D
	}
	iz = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < iz {
		goto D
	}
	iA = iz + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = iA
	if iA != 0 {
		goto D
	}
	Fn2144(m, bC)
	a = m.M
D:
	sI = *(*int64)(unsafe.Add(a, uint32(cr)+8))
	if iy != 0 {
		goto el
	}
	lX = sI
em:
	eA = lX
	goto aE
ej:
	ix = 8
	fp = 1
	oq = Fn1664(m, bC, cr+ix, ix, fp, fp, fp)
	a = m.M
	iy = int32(uint32(oq) >> 31)
	goto ek
el:
	lX = -1
	goto em
d9:
	Fn11406(m, bY+4)
	a = m.M
	goto aF
en:
	Fn8571(m, 4, 12)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d5:
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d4:
	Fn8591(m, cs+4, iE, fq)
	a = m.M
	dv = Fn12722(m, 12)
	a = m.M
	if dv == 0 {
		goto en
	}
	oD = *(*int32)(unsafe.Add(a, uint32(cs)+12))
	*(*int32)(unsafe.Add(a, uint32(dv)+8)) = oD
	sM = *(*int64)(unsafe.Add(a, uint32(cs)+4))
	*(*int64)(unsafe.Add(a, uint32(dv))) = sM
	iF = 19578024
	iG = dv
	goto d6
dR:
	if 1073741823 < uint64(cd) {
		goto eo
	}
	oI = 0
	dx = *(*int32)(unsafe.Add(a, _consts[0]))
	dy = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[38])))
	if dy == oI {
		goto ep
	}
	oJ = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[38]))) = oJ
	oK = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[39]))) = oK + -1
	Fn2197(m, dy)
	a = m.M
	dz = dy
eq:
	*(*int32)(unsafe.Add(a, uint32(dz+12))) = base.I32_wrap_i64(cd)
	iJ = 8
	*(*int32)(unsafe.Add(a, uint32(dz+iJ))) = iJ
	L = dz
	goto p
eo:
	if uint64(cd) < 1152921504606846976 {
		goto er
	}
	iK = 3
es:
	ft = Fn1646(m, iK)
	a = m.M
	if ft != 0 {
		goto et
	}
	L = 0
	goto p
ep:
	ct = Fn2372(m, 16)
	a = m.M
	if ct == 0 {
		oL = Fn4137(m)
		a = m.M
		L = 0
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(ct+4))) = 20189268
	iI = *(*int32)(unsafe.Add(a, _consts[40]))
	if 1073741823 < iI {
		goto eu
	}
	*(*int32)(unsafe.Add(a, _consts[40])) = iI + 1
eu:
	Fn2197(m, ct)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ct+8))) = 1
	dz = ct
	goto eq
et:
	gl = cd
	fu = ft + 12
ev:
	*(*int32)(unsafe.Add(a, uint32(fu))) = base.I32_wrap_i64(gl) & 1073741823
	lY = int64(uint64(gl) >> 30)
	if lY != 0 {
		gl = lY
		fu = fu + 4
		goto ev
	}
	L = ft
	goto p
er:
	iK = 2
	goto es
dS:
	iL = *(*int32)(unsafe.Add(a, uint32(fs)))
	if 1073741823 < iL {
		goto ew
	}
	*(*int32)(unsafe.Add(a, uint32(fs))) = iL + 1
ew:
	iM = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < iM {
		goto ex
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = iM + 1
ex:
	oP = Fn1792(m, x, fs, L)
	a = m.M
	dA = oP
	goto aC
dU:
	Fn4147(m, 16960634, 2799)
	a = m.M
	dA = -1
	goto aC
dY:
	Fn8570(m, dB)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dZ:
	b0 = b + 592
	dC = Fn12722(m, 8)
	a = m.M
	if dC != 0 {
		goto ey
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ez:
	goto d0
ey:
	*(*int32)(unsafe.Add(a, uint32(dC)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(dC))) = 19765396
	iN = 0
	*(*uint8)(unsafe.Add(a, uint32(b0)+28)) = uint8(iN)
	*(*int32)(unsafe.Add(a, uint32(b0)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(b0)+20)) = dC
	*(*int32)(unsafe.Add(a, uint32(b0)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(b0)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(b0))) = uint8(iN)
	goto ez
d1:
	sW = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = sW
	sX = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = sX
	dD = cu
	dE = cv
	dF = cw
	dG = cx
	goto aB
dD:
	iU = *(*int32)(unsafe.Add(a, uint32(fm)))
	if 1073741823 < iU {
		goto eA
	}
	*(*int32)(unsafe.Add(a, uint32(fm))) = iU + 1
eA:
	iV = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < iV {
		goto eB
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = iV + 1
eB:
	o1 = Fn1792(m, z, fm, K)
	a = m.M
	cy = o1
	goto ax
dF:
	Fn4147(m, 16960634, 2799)
	a = m.M
	cy = -1
	goto ax
dH:
	b2 = b + 592
	dI = Fn12722(m, 8)
	a = m.M
	if dI != 0 {
		goto eC
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dJ:
	Fn11406(m, b1+4)
	a = m.M
	goto ay
eC:
	*(*int32)(unsafe.Add(a, uint32(dI)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(dI))) = 19765396
	i1 = 0
	*(*uint8)(unsafe.Add(a, uint32(b2)+28)) = uint8(i1)
	*(*int32)(unsafe.Add(a, uint32(b2)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(b2)+20)) = dI
	*(*int32)(unsafe.Add(a, uint32(b2)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(b2)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(b2))) = uint8(i1)
	goto dK
dL:
	pj = 0
	pk = *(*int32)(unsafe.Add(a, _consts[21]))
	if !(pj < pk) {
		Fn8601(m, ag)
		a = m.M
		goto f
	}
	i5 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < i5 {
		goto f
	}
	i6 = i5 + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = i6
	if i6 != 0 {
		goto f
	}
	Fn2144(m, ag)
	a = m.M
	goto f
aA:
	jb = *(*int32)(unsafe.Add(a, uint32(b)+440))
	jc = jb + fz<<3
	*(*int32)(unsafe.Add(a, uint32(jc)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(jc))) = i8
	jd = fz + 1
	*(*int32)(unsafe.Add(a, uint32(b)+444)) = jd
	aN = jd
	aO = jb
	aP = bS
	aQ = bT
	aR = bU
	aS = bV
	aT = dJ
	aU = b3
	aV = ag
	aW = aI
	aX = aJ
	aY = aK
	aZ = aL
	goto b
dO:
	fB = ja
	goto dP
dQ:
	ps = *(*int32)(unsafe.Add(a, uint32(bD)+8))
	*(*int32)(unsafe.Add(a, uint32(dK))) = fB
	*(*int32)(unsafe.Add(a, uint32(dK)+4)) = ps
	m.G0 = bD + 16
	goto aA
dv:
	px = 0
	py = *(*int32)(unsafe.Add(a, _consts[21]))
	if !(px < py) {
		Fn8601(m, b4)
		a = m.M
		goto e
	}
	jh = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < jh {
		goto e
	}
	ji = jh + -1
	*(*int32)(unsafe.Add(a, uint32(b4))) = ji
	if ji != 0 {
		goto e
	}
	Fn2144(m, b4)
	a = m.M
	goto e
dB:
	Fn8570(m, dM)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dx:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dz:
	Fn8566(m, b5+8)
	a = m.M
	goto dC
dk:
	if 1073741823 < uint64(ce) {
		goto eD
	}
	pJ = 0
	dO = *(*int32)(unsafe.Add(a, _consts[0]))
	dP = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[38])))
	if dP == pJ {
		goto eE
	}
	pK = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[38]))) = pK
	pL = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[39]))) = pL + -1
	Fn2197(m, dP)
	a = m.M
	dQ = dP
eF:
	*(*int32)(unsafe.Add(a, uint32(dQ+12))) = base.I32_wrap_i64(ce)
	jo = 8
	*(*int32)(unsafe.Add(a, uint32(dQ+jo))) = jo
	N = dQ
	goto o
eD:
	if uint64(ce) < 1152921504606846976 {
		goto eG
	}
	jp = 3
eH:
	fE = Fn1646(m, jp)
	a = m.M
	if fE != 0 {
		goto eI
	}
	N = 0
	goto o
eE:
	cB = Fn2372(m, 16)
	a = m.M
	if cB == 0 {
		pM = Fn4137(m)
		a = m.M
		N = 0
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(cB+4))) = 20189268
	jn = *(*int32)(unsafe.Add(a, _consts[40]))
	if 1073741823 < jn {
		goto eJ
	}
	*(*int32)(unsafe.Add(a, _consts[40])) = jn + 1
eJ:
	Fn2197(m, cB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cB+8))) = 1
	dQ = cB
	goto eF
eI:
	gm = ce
	fF = fE + 12
eK:
	*(*int32)(unsafe.Add(a, uint32(fF))) = base.I32_wrap_i64(gm) & 1073741823
	l5 = int64(uint64(gm) >> 30)
	if l5 != 0 {
		gm = l5
		fF = fF + 4
		goto eK
	}
	N = fE
	goto o
eG:
	jp = 2
	goto eH
dl:
	jq = *(*int32)(unsafe.Add(a, uint32(fD)))
	if 1073741823 < jq {
		goto eL
	}
	*(*int32)(unsafe.Add(a, uint32(fD))) = jq + 1
eL:
	jr = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < jr {
		goto eM
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = jr + 1
eM:
	pQ = Fn1792(m, x, fD, N)
	a = m.M
	cC = pQ
	goto at
dn:
	Fn4147(m, 16960634, 2799)
	a = m.M
	cC = -1
	goto at
dr:
	Fn8570(m, dR)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ds:
	b6 = b + 592
	dS = Fn12722(m, 8)
	a = m.M
	if dS != 0 {
		goto eN
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
eO:
	goto dt
eN:
	*(*int32)(unsafe.Add(a, uint32(dS)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(dS))) = 19765396
	js = 0
	*(*uint8)(unsafe.Add(a, uint32(b6)+28)) = uint8(js)
	*(*int32)(unsafe.Add(a, uint32(b6)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(b6)+20)) = dS
	*(*int32)(unsafe.Add(a, uint32(b6)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(b6)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(b6))) = uint8(js)
	goto eO
cj:
	d7 = Fn12722(m, 8)
	a = m.M
	if d7 != 0 {
		goto eP
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cl:
	Fn11406(m, b9+4)
	a = m.M
	goto ak
eP:
	*(*int32)(unsafe.Add(a, uint32(d7)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(d7))) = 19765396
	jC = 0
	*(*uint8)(unsafe.Add(a, uint32(Q)+28)) = uint8(jC)
	*(*int32)(unsafe.Add(a, uint32(Q)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(Q)+20)) = d7
	*(*int32)(unsafe.Add(a, uint32(Q)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(Q)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(Q))) = uint8(jC)
	goto cm
cc:
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = jW
	jX = 0
	goto ch
cf:
	Fn8570(m, d8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cd:
	Fn8566(m, bR)
	a = m.M
	goto cg
ci:
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = lM
	qr = Fn8682(m, b+56, 19618064, 16780778, b+112)
	a = m.M
	if qr != 0 {
		goto b6
	}
	j0 = 8
	Fn9805(m, b+j0, b7+j0)
	a = m.M
	qs = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bE = *(*int32)(unsafe.Add(a, uint32(b)+12))
	qt = *(*int32)(unsafe.Add(a, uint32(b)+68))
	d9 = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if uint32(bE) <= uint32(qt-d9) {
		goto eQ
	}
	ea = b + 68
	j1 = 1
	qu = m.G0
	bF = qu - 16
	m.G0 = bF
	fQ = bE + d9
	if uint32(bE) <= uint32(fQ) {
		goto eR
	}
	j2 = 0
	Fn8633(m, j2, j2)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
E:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = fT + bE
	goto ah
aH:
	if bE == 0 {
		fT = eb
		goto E
	}
	qB = *(*int32)(unsafe.Add(a, uint32(b)+72))
	base.MemoryCopy(m, qB+eb, qs, bE)
	fT = eb
	goto E
eQ:
	if bE == 0 {
		fT = d9
		goto E
	}
	eb = d9
	goto aH
eS:
	qA = *(*int32)(unsafe.Add(a, uint32(b)+76))
	eb = qA
	goto aH
eR:
	j3 = *(*int32)(unsafe.Add(a, uint32(ea)))
	qv = *(*int32)(unsafe.Add(a, uint32(ea)+4))
	j4 = 8
	j5 = j3 << 1
	if uint32(fQ) < uint32(j5) {
		goto eT
	}
	fR = fQ
eU:
	if uint32(fR) < uint32(j4) {
		goto eV
	}
	fS = fR
eW:
	Fn8635(m, bF+4, j3, qv, fS, j1, j1)
	a = m.M
	qw = *(*int32)(unsafe.Add(a, uint32(bF)+4))
	if qw != 1 {
		goto eX
	}
	qx = *(*int32)(unsafe.Add(a, uint32(bF)+8))
	qy = *(*int32)(unsafe.Add(a, uint32(bF)+12))
	Fn8633(m, qx, qy)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
eT:
	fR = j5
	goto eU
eV:
	fS = j4
	goto eW
eX:
	qz = *(*int32)(unsafe.Add(a, uint32(bF)+8))
	*(*int32)(unsafe.Add(a, uint32(ea))) = fS
	*(*int32)(unsafe.Add(a, uint32(ea)+4)) = qz
	m.G0 = bF + 16
	goto eS
ai:
	j8 = fW + dd
	*(*int32)(unsafe.Add(a, uint32(j8))) = bv
	*(*int32)(unsafe.Add(a, uint32(j8+4))) = b7
	j9 = bu + 1
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = j9
	qO = *(*int32)(unsafe.Add(a, uint32(b)+520))
	if qO != 0 {
		qP = *(*int32)(unsafe.Add(a, uint32(b)+524))
		Fn12726(m, qP)
		a = m.M
	}
	ka = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < ka {
		goto aI
	}
	kb = ka + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = kb
	if kb != 0 {
		goto aI
	}
	Fn2144(m, ad)
	a = m.M
aI:
	qQ = *(*int32)(unsafe.Add(a, uint32(b)+344))
	kc = *(*int32)(unsafe.Add(a, uint32(b)+336))
	qR = *(*int32)(unsafe.Add(a, uint32(kc)+8))
	if qQ == qR {
		bu = j9
		ho = kc
		hp = fW
		dd = dd + 8
		hq = 0
		goto bU
	}
	goto b2
eY:
	qN = *(*int32)(unsafe.Add(a, uint32(b)+84))
	fW = qN
	goto ai
b3:
	fV = j7
	goto b4
b5:
	qM = *(*int32)(unsafe.Add(a, uint32(bG)+8))
	*(*int32)(unsafe.Add(a, uint32(ec))) = fV
	*(*int32)(unsafe.Add(a, uint32(ec)+4)) = qM
	m.G0 = bG + 16
	goto eY
bL:
	ku = *(*int32)(unsafe.Add(a, uint32(ei)))
	if 1073741823 < ku {
		goto z
	}
	kv = ku + -1
	*(*int32)(unsafe.Add(a, uint32(ei))) = kv
	if kv != 0 {
		goto z
	}
	Fn2144(m, ei)
	a = m.M
	goto z
by:
	tH = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = tH
	tI = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = tI
	tJ = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = tJ
	tK = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = tK
	tL = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = tL
	el = kM
	goto w
bz:
	kN = ek << 4
	if kN+ek == -25 {
		el = ga
		goto w
	}
	Fn12726(m, kM-kN+-16)
	a = m.M
	el = ga
	goto w
U:
	gc = f8
	gd = gb
	goto V
bA:
	en = b + 400
	tM = *(*int64)(unsafe.Add(a, uint32(en)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = tM
	tN = *(*int64)(unsafe.Add(a, uint32(en)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = tN
	tO = *(*int64)(unsafe.Add(a, uint32(en)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = tO
	tP = *(*int64)(unsafe.Add(a, uint32(en)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = tP
	q3 = *(*int32)(unsafe.Add(a, uint32(b)+392))
	gc = q3
	gd = kO
	goto V
bB:
	cK = 0
	q5 = *(*int32)(unsafe.Add(a, _consts[21]))
	if !(cK < q5) {
		Fn8601(m, z)
		a = m.M
		cL = cK
		goto i
	}
	kR = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < kR {
		cL = cK
		goto i
	}
	kS = kR + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = kS
	if kS != 0 {
		cL = cK
		goto i
	}
	Fn2144(m, z)
	a = m.M
	cL = cK
	goto i
bC:
	kU = base.I32_wrap_i64(gp)
	gq = int64(uint64(gp) >> 32)
	if gq == 0 {
		goto eZ
	}
	ge = kU
	kV = base.I32_wrap_i64(gq)
e0:
	eo = *(*int32)(unsafe.Add(a, uint32(ge)))
	q6 = 0
	q7 = *(*int32)(unsafe.Add(a, _consts[21]))
	if q6 < q7 {
		goto e1
	}
	Fn8601(m, eo)
	a = m.M
F:
	kY = kV + -1
	if kY != 0 {
		ge = ge + 8
		kV = kY
		goto e0
	}
eZ:
	if kT != 0 {
		Fn12726(m, kU)
		a = m.M
	}
	kZ = -1
	md = gq
	goto bD
e1:
	kW = *(*int32)(unsafe.Add(a, uint32(eo)))
	if 1073741823 < kW {
		goto F
	}
	kX = kW + -1
	*(*int32)(unsafe.Add(a, uint32(eo))) = kX
	if kX != 0 {
		goto F
	}
	Fn2144(m, eo)
	a = m.M
	goto F
bE:
	cM = 0
	q9 = *(*int32)(unsafe.Add(a, _consts[21]))
	if !(cM < q9) {
		Fn8601(m, x)
		a = m.M
		cN = cM
		goto j
	}
	k0 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < k0 {
		cN = cM
		goto j
	}
	k1 = k0 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = k1
	if k1 != 0 {
		cN = cM
		goto j
	}
	Fn2144(m, x)
	a = m.M
	cN = cM
	goto j
e2:
	*(*int32)(unsafe.Add(a, uint32(s)+20)) = ek
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = el
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = kJ
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = f7
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = kL
	*(*int32)(unsafe.Add(a, uint32(s))) = f9
	*(*int32)(unsafe.Add(a, uint32(s)+76)) = kP
	*(*int32)(unsafe.Add(a, uint32(s)+72)) = gc
	*(*int32)(unsafe.Add(a, uint32(s)+68)) = em
	*(*int32)(unsafe.Add(a, uint32(s)+64)) = gd
	tW = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(s)+24)) = tW
	tX = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(s)+32)) = tX
	tY = *(*int64)(unsafe.Add(a, uint32(eR)))
	*(*int64)(unsafe.Add(a, uint32(s)+40)) = tY
	tZ = *(*int64)(unsafe.Add(a, uint32(eR)+8))
	*(*int64)(unsafe.Add(a, uint32(s)+48)) = tZ
	t0 = *(*int64)(unsafe.Add(a, uint32(eR)+16))
	*(*int64)(unsafe.Add(a, uint32(s)+56)) = t0
	*(*int32)(unsafe.Add(a, uint32(s)+124)) = kZ
	*(*int64)(unsafe.Add(a, uint32(s)+128)) = md
	*(*int32)(unsafe.Add(a, uint32(s)+136)) = cL
	*(*int32)(unsafe.Add(a, uint32(s)+140)) = cN
	t1 = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(s)+104)) = t1
	t2 = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(s)+96)) = t2
	t3 = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(s)+88)) = t3
	t4 = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(s)+80)) = t4
	t5 = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(s)+112)) = t5
	rc = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*int32)(unsafe.Add(a, uint32(s)+120)) = rc
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = s
	ah = b + 256
	rd = 20512952
	re = m.G0
	ca = re - 16
	m.G0 = ca
	t6 = *(*int64)(unsafe.Add(a, _consts[41]))
	*(*int64)(unsafe.Add(a, uint32(ca)+4)) = t6
	rf = *(*int32)(unsafe.Add(a, _consts[42]))
	*(*int32)(unsafe.Add(a, uint32(ca))) = ca + 15
	if rf != 2 {
		goto e3
	}
	k4 = 20512964
e4:
	m.G0 = ca + 16
	k5 = *(*int32)(unsafe.Add(a, uint32(k4)))
	rh = m.G0
	ai = rh - 48
	m.G0 = ai
	Fn9349(m, ai+8, eD, k5)
	a = m.M
	ri = int32(*(*uint8)(unsafe.Add(a, uint32(ai)+8)))
	if ri != 1 {
		goto e5
	}
	t7 = *(*int64)(unsafe.Add(a, uint32(ai)+40))
	*(*int64)(unsafe.Add(a, uint32(ah)+32)) = t7
	t8 = *(*int64)(unsafe.Add(a, uint32(ai)+32))
	*(*int64)(unsafe.Add(a, uint32(ah)+24)) = t8
	t9 = *(*int64)(unsafe.Add(a, uint32(ai)+24))
	*(*int64)(unsafe.Add(a, uint32(ah)+16)) = t9
	ua = *(*int64)(unsafe.Add(a, uint32(ai)+16))
	*(*int64)(unsafe.Add(a, uint32(ah)+8)) = ua
	rj = 1
	*(*uint8)(unsafe.Add(a, uint32(ah))) = uint8(rj)
G:
	m.G0 = ai + 48
	rn = int32(*(*uint8)(unsafe.Add(a, uint32(b)+256)))
	if rn != 1 {
		goto bw
	}
	ub = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = ub
	uc = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = uc
	ud = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = ud
	ue = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ue
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	Fn9800(m, b+92)
	a = m.M
	goto Q
bF:
	m.G0 = k3 + 16
	goto e2
e3:
	rg = Fn8648(m, 20512960, ca)
	a = m.M
	k4 = rg
	goto e4
e5:
	k6 = int32(*(*uint8)(unsafe.Add(a, uint32(ai)+9)))
	if k6 != 2 {
		rk = 0
		*(*uint8)(unsafe.Add(a, uint32(ah))) = uint8(rk)
		*(*uint8)(unsafe.Add(a, uint32(ah)+1)) = uint8(k6)
		goto G
	}
	if l2 != 0 {
		rl = *(*int32)(unsafe.Add(a, uint32(l2)))
		Fn9349(m, ah, rl, k5)
		a = m.M
		goto G
	}
	rm = 512
	*(*uint16)(unsafe.Add(a, uint32(ah))) = uint16(rm)
	goto G
e6:
	uj = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(G)+24)) = uj
	uk = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(G)+16)) = uk
	ul = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(G)+8)) = ul
	um = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(G))) = um
	*(*int32)(unsafe.Add(a, uint32(b)+520)) = s
	Fn10069(m, b+296, l1)
	a = m.M
	lc = *(*int32)(unsafe.Add(a, uint32(b)+296))
	if lc != -3 {
		goto e7
	}
	un = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = un
	uo = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = uo
	up = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = up
	uq = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = uq
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	Fn9800(m, b+520)
	a = m.M
	rt = *(*int32)(unsafe.Add(a, uint32(G)))
	if rt == 2 {
		goto e8
	}
	ld = *(*int32)(unsafe.Add(a, uint32(G)+28))
	if 1 < uint32(ld) {
		goto e9
	}
	if ld == 0 {
		goto q
	}
	Fn8886(m, G+4)
	a = m.M
H:
	Fn12726(m, G)
	a = m.M
	rw = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if rw != 0 {
		rx = *(*int32)(unsafe.Add(a, uint32(b)+72))
		Fn12726(m, rx)
		a = m.M
	}
	ry = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if ry != 0 {
		rz = *(*int32)(unsafe.Add(a, uint32(b)+60))
		Fn12726(m, rz)
		a = m.M
	}
	lk = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < lk {
		goto aJ
	}
	ll = lk + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ll
	if ll != 0 {
		goto aJ
	}
	Fn2144(m, u)
	a = m.M
aJ:
	if cj == 0 {
		goto a
	}
	Fn12726(m, eM)
	a = m.M
	goto a
bx:
	m.G0 = lb + 16
	goto e6
e7:
	rA = *(*int32)(unsafe.Add(a, uint32(b)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = rA
	ur = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = ur
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = lL | base.I64_extend_i32_u(b+68)
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = lK | base.I64_extend_i32_u(int32(19614352))
	eq = b + 592
	lm = 16968084
	gg = b + 384
	ln = 1
	if gg&ln == 0 {
		goto fa
	}
	bL = int32(uint32(gg) >> 1)
	if bL == 0 {
		gh = ln
		goto aK
	}
	er = Fn12722(m, bL)
	a = m.M
	if er == 0 {
		goto fb
	}
	if bL == 0 {
		gh = er
		goto aK
	}
	base.MemoryCopy(m, er, lm, bL)
	gh = er
aK:
	*(*int32)(unsafe.Add(a, uint32(eq)+8)) = bL
	*(*int32)(unsafe.Add(a, uint32(eq)+4)) = gh
	*(*int32)(unsafe.Add(a, uint32(eq))) = bL
fc:
	lo = 88
	rB = m.G0
	lp = rB - 16
	m.G0 = lp
	w = Fn12722(m, lo)
	a = m.M
	if w != 0 {
		goto fd
	}
	Fn8571(m, 8, lo)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	goto H
e8:
	ep = *(*int32)(unsafe.Add(a, uint32(G)+4))
	ru = 0
	rv = *(*int32)(unsafe.Add(a, _consts[21]))
	if ru < rv {
		goto fe
	}
	Fn8601(m, ep)
	a = m.M
	goto H
e9:
	le = *(*int32)(unsafe.Add(a, uint32(G)+8))
	lf = *(*int32)(unsafe.Add(a, uint32(G)+4))
	if lf == 0 {
		goto ff
	}
	gf = le
	lg = lf
fg:
	Fn8886(m, gf)
	a = m.M
	lh = lg + -1
	if lh != 0 {
		gf = gf + 24
		lg = lh
		goto fg
	}
ff:
	Fn12725(m, le)
	a = m.M
	goto H
fe:
	li = *(*int32)(unsafe.Add(a, uint32(ep)))
	if 1073741823 < li {
		goto q
	}
	lj = li + -1
	*(*int32)(unsafe.Add(a, uint32(ep))) = lj
	if lj != 0 {
		goto q
	}
	Fn2144(m, ep)
	a = m.M
	goto q
fb:
	Fn8633(m, 1, bL)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
fa:
	Fn8591(m, eq, lm, gg)
	a = m.M
	goto fc
fh:
	*(*int32)(unsafe.Add(a, uint32(w))) = lc
	*(*int32)(unsafe.Add(a, uint32(w)+44)) = s
	*(*int32)(unsafe.Add(a, uint32(w)+40)) = G
	*(*int32)(unsafe.Add(a, uint32(w)+68)) = mW
	*(*int32)(unsafe.Add(a, uint32(w)+64)) = eM
	*(*int32)(unsafe.Add(a, uint32(w)+60)) = cj
	us = *(*int64)(unsafe.Add(a, uint32(b)+300))
	*(*int64)(unsafe.Add(a, uint32(w)+4)) = us
	ut = *(*int64)(unsafe.Add(a, uint32(b)+308))
	*(*int64)(unsafe.Add(a, uint32(w)+12)) = ut
	uu = *(*int64)(unsafe.Add(a, uint32(b)+316))
	*(*int64)(unsafe.Add(a, uint32(w)+20)) = uu
	uv = *(*int64)(unsafe.Add(a, uint32(b)+324))
	*(*int64)(unsafe.Add(a, uint32(w)+28)) = uv
	rC = *(*int32)(unsafe.Add(a, uint32(b)+332))
	*(*int32)(unsafe.Add(a, uint32(w)+36)) = rC
	uw = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(w)+48)) = uw
	rD = *(*int32)(unsafe.Add(a, uint32(b)+344))
	*(*int32)(unsafe.Add(a, uint32(w)+56)) = rD
	if k9&255 == 2 {
		goto fi
	}
	lq = k9
fj:
	*(*uint8)(unsafe.Add(a, uint32(w)+84)) = uint8(lq)
	rE = *(*int32)(unsafe.Add(a, uint32(b)+600))
	*(*int32)(unsafe.Add(a, uint32(w)+80)) = rE
	ux = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(w)+72)) = ux
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 5
	lr = 112
	es = Fn12722(m, lr)
	a = m.M
	if es != 0 {
		goto fk
	}
	Fn8571(m, 8, 112)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
fd:
	m.G0 = lp + 16
	goto fh
fi:
	lq = 1
	goto fj
fl:
	ls = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = ls
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = es
	rF = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if rF != ls {
		rG = *(*int32)(unsafe.Add(a, uint32(b)+72))
		Fn12726(m, rG)
		a = m.M
	}
	lt = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < lt {
		goto a
	}
	lu = lt + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = lu
	if lu != 0 {
		goto a
	}
	Fn2144(m, u)
	a = m.M
	goto a
fk:
	*(*int64)(unsafe.Add(a, uint32(es))) = 4294967297
	base.MemoryCopy(m, es+8, b+lr, int32(104))
	goto fl
h:
	goto s
ba:
	et = *(*int32)(unsafe.Add(a, uint32(cO)+4))
	rI = 0
	rJ = *(*int32)(unsafe.Add(a, _consts[21]))
	if rI < rJ {
		goto fm
	}
	Fn8601(m, et)
	a = m.M
	goto s
bb:
	lw = *(*int32)(unsafe.Add(a, uint32(cO)+8))
	lx = *(*int32)(unsafe.Add(a, uint32(cO)+4))
	if lx == 0 {
		goto fn
	}
	gi = lw
	ly = lx
fo:
	Fn8886(m, gi)
	a = m.M
	lz = ly + -1
	if lz != 0 {
		gi = gi + 24
		ly = lz
		goto fo
	}
fn:
	Fn12725(m, lw)
	a = m.M
	goto s
fm:
	lA = *(*int32)(unsafe.Add(a, uint32(et)))
	if 1073741823 < lA {
		goto h
	}
	lB = lA + -1
	*(*int32)(unsafe.Add(a, uint32(et))) = lB
	if lB != 0 {
		goto h
	}
	Fn2144(m, et)
	a = m.M
	goto h
}
func Fn10293(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var fg, sP, sQ, sR, sS, sT, sU, sV, sW, sX, sY, sZ, s0, s1, s2, fh int64
	var iC, fi, iD, s3, s4, s5, s6, s7, s8, s9, ta, tb, tc, td, te, tf int64
	var iE, iF, fj, iG, iH, tg, th, ti, tj, tk, tl, tm, tn, to, tp, tq int64
	var tr, ts, tt, fk, iI, fl, iJ, tu, tv, tw, tx, ty, iK, iL, fm, iM int64
	var iN, tz, tA, iO, iP, fn, iQ, tB, tC, tD, tE, tF, tG, tH, tI, iR int64
	var iS, iT, fo, iU, tJ, tK, tL, tM, aH, tN, tO, tP, iV, iW, tQ, iX int64
	var iY, iZ, tR, tS, tT, tU, tV, tW, tX, tY, tZ, t0, t1, t2, t3, t4 int64
	var t5, t6, t7, t8, t9, ua, ub, uc, ud, ue, uf, ug, uh, ui, uj, uk int64
	var ul, um, un, uo, up, uq, ur, us, ut, i0, uu, uv, uw, ux, uy, uz int64
	var uA, uB, uC, uD, uE, fp, uF, uG, fq, uH, uI, uJ, uK, i1, uL, uM int64
	var uN, uO, uP, uQ, uR, uS, uT, cq, T, uU, fr, uV, uW, i2, i3, uX int64
	var uY, uZ, u0, u1, u2, u3, u4, u5, u6, i4, u7, u8, u9, va, vb, vc int64
	var vd, ve, vf, vg, vh, vi, vj, vk, vl, vm, vn, vo, vp, vq, vr, vs int64
	var vt, vu, vv, i5, vw, vx, vy, vz, vA, vB, vC, vD, vE, vF, vG, fs int64
	var vH, vI, ft, vJ, vK, vL, vM, i6, vN, vO, vP, vQ, vR, vS, vT, vU int64
	var vV, cr, U, de, cs, aI, vW, vX, vY, vZ, v0, v1, v2, v3, v4, i7 int64
	var v5, v6, i8, i9, v7, v8, v9, wa, wb, wc, wd, we, wf, wg, ja, wh int64
	var wi, wj, wk, wl, wm, wn, wo, wp, wq, wr, ws, wt, wu, wv, ww, wx int64
	var wy, wz, wA, wB, wC, wD, wE, wF, jb, wG, wH, wI, wJ, wK, wL, wM int64
	var wN, wO, wP, wQ, fu, wR, wS, fv, wT, wU, wV, wW, jc, wX, wY, wZ int64
	var w0, w1, w2, w3, w4, w5, ct, V, df, cu, aJ, w6, w7, dg, cv, W int64
	var w8, w9 int64
	var xa, b, xb, jd, je, xc, at, xd, jf, xe, xf, x, jg, jh, xg, ji int32
	var xh, jj, xi, jk, xj, jl, xk, xl, jm, bi, xm, xn, jn, xo, xp, jo int32
	var dh, xq, xr, xs, xt, b9, jp, jq, xu, xv, xw, xx, di, jr, xy, js int32
	var r, xz, ca, dj, jt, xA, ju, cw, xB, xC, xD, jv, bj, jw, xE, f int32
	var xF, xG, dk, xH, jx, jy, jz, jA, au, xI, jB, xJ, xK, y, jC, jD int32
	var xL, jE, xM, jF, xN, jG, xO, jH, xP, xQ, jI, dl, cx, G, jJ, jK int32
	var xR, jL, jM, xS, av, xT, jN, xU, xV, z, jO, jP, xW, jQ, xX, jR int32
	var xY, jS, xZ, jT, x0, x1, jU, cb, x2, x3, jV, x4, x5, jW, dm, x6 int32
	var x7, x8, x9, cc, jX, jY, ya, yb, yc, yd, dn, jZ, ye, j0, s, yf int32
	var cd, do, j1, yg, H, j2, j3, yh, yi, yj, j4, bk, j5, yk, g, yl int32
	var ym, dp, yn, j6, j7, j8, j9, yo, yp, X, fw, yq, fx, ka, yr, kb int32
	var ys, dq, dr, cy, yt, yu, fy, fz, yv, yw, kc, ce, yx, fA, fB, cf int32
	var fC, cg, fD, kd, fE, fF, yy, fG, ke, kf, ds, dt, yz, yA, kg, aK int32
	var kh, ki, kj, kk, kl, fH, km, yB, kn, yC, o, fI, ko, bl, kp, kq int32
	var yD, n, fJ, yE, yF, kr, yG, fK, yH, du, ks, dv, kt, fL, fM, fN int32
	var fO, ku, fP, aL, kv, kw, bm, I, J, aw, Y, aM, k, yI, l, yJ int32
	var fQ, yK, yL, kx, ky, fR, yM, dw, kz, dx, kA, fS, fT, fU, kB, yN int32
	var yO, kC, kD, yP, yQ, kE, fV, yR, t, c, yS, yT, kF, kG, dy, yU int32
	var kH, kI, dz, fW, kJ, fX, dA, K, dB, yV, cz, yW, yX, yY, fY, dC int32
	var yZ, bn, fZ, kK, y0, kL, f0, y1, y2, y3, y4, y5, f1, cA, kM, kN int32
	var kO, kP, kQ, f2, y6, bo, f3, kR, y7, kS, f4, y8, y9, za, zb, zc int32
	var kT, dD, kU, zd, dE, ze, bp, f5, kV, zf, kW, f6, zg, zh, zi, zj int32
	var kX, f7, dF, kY, cB, kZ, zk, cC, f8, k0, k1, k2, f9, ga, k3, k4 int32
	var k5, k6, gb, k7, zl, ax, zm, k8, zn, zo, A, k9, la, zp, lb, zq int32
	var lc, zr, ld, zs, le, zt, zu, lf, zv, dG, dH, zw, zx, zy, gc, Z int32
	var lg, lh, zz, gd, dI, zA, zB, zC, zD, ch, dJ, li, zE, zF, zG, zH int32
	var zI, zJ, ge, lj, lk, zK, gf, ll, lm, ln, bq, lo, zL, zM, dK, zN int32
	var zO, lp, lq, lr, zP, gg, ls, lt, lu, br, lv, zQ, zR, dL, zS, zT int32
	var lw, lx, ly, zU, gh, gi, gj, gk, gl, dM, lz, gm, zV, bs, lA, lB int32
	var zW, zX, dN, zY, zZ, lC, lD, lE, z0, z1, ay, D, ci, gn, h, az int32
	var lF, lG, z2, z3, lH, lI, lJ, lK, lL, lM, cD, gp, lN, lO, lP, gq int32
	var gr, lQ, lR, lS, lT, dO, lU, gs, gt, lV, lW, lX, lY, dP, aN, cE int32
	var z4, cj, z5, dQ, z6, z7, z8, dR, lZ, l4, l5, l6, z9, Aa, Ab, Ac int32
	var Ad, gu, dS, Ae, dT, Af, Ag, Ah, gv, aa, l7, l8, aO, l9, ma, mb int32
	var mc, bt, gw, md, Ai, cF, Aj, dU, Ak, bu, gx, me, gy, mf, Al, mg int32
	var gz, gA, Am, An, Ao, Ap, Aq, Ar, gB, gC, mh, gD, gE, mi, mj, mk int32
	var ml, mm, mn, gF, As, bv, gG, mo, At, mp, gH, Au, Av, Aw, Ax, Ay int32
	var mq, dV, mr, dW, ms, mt, mu, mv, mw, gI, dX, mx, my, mz, bw, mA int32
	var Az, AA, dY, AB, AC, mB, mC, mD, AD, AE, cG, cH, AF, AG, mE, mF int32
	var bx, by, bz, bA, bB, AH, AI, mG, mH, aP, aQ, aR, aS, aT, mI, mJ int32
	var mK, mL, ab, ac, ad, mM, mN, mO, mP, mQ, mR, mS, mT, mU, aU, mV int32
	var AJ, L, dZ, aV, d0, AK, AL, AM, aA, mW, mX, AN, cI, AO, gJ, d1 int32
	var mY, mZ, gK, AP, AQ, d2, d3, AR, AS, m0, aW, m1, m2, m3, m4, m5 int32
	var gL, m6, AT, m7, AU, p, gM, d4, m8, gN, m9, gO, aX, bC, N, O int32
	var ae, AV, d, gP, u, AW, AX, AY, AZ, A0, A1, na, nb, d5, A2, nc int32
	var nd, d6, gQ, ne, d7, P, d8, A3, cJ, A4, A5, A6, gR, d9, A7, bD int32
	var gS, nf, A8, ng, gT, A9, Ba, Bb, Bc, Bd, gU, cK, nh, ni, nj, nk int32
	var nl, gV, Be, bE, gW, nm, Bf, nn, gX, Bg, Bh, Bi, Bj, Bk, no, ea int32
	var np, Bl, eb, Bm, bF, gY, nq, Bn, nr, gZ, Bo, Bp, Bq, Br, Bs, ec int32
	var ns, cL, nt, Bt, cM, g0, nu, nv, nw, g1, g2, nx, ny, nz, nA, g3 int32
	var nB, Bu, aB, Bv, nC, Bw, Bx, B, nD, nE, By, nF, Bz, nG, BA, nH int32
	var BB, nI, BC, BD, nJ, BE, ed, ee, BF, BG, BH, g4, af, nK, nL, BI int32
	var g5, ef, BJ, BK, BL, BM, ck, eg, nM, BN, BO, BP, BQ, BR, BS, g6 int32
	var nN, nO, BT, g7, nP, nQ, nR, bG, nS, BU, BV, eh, BW, BX, nT, nU int32
	var nV, BY, g8, nW, nX, nY, bH, nZ, BZ, B0, ei, B1, B2, n0, n1, n2 int32
	var B3, g9, ha, hb, hc, ej, n3, hd, B4, bI, n4, n5, B5, B6, ek, B7 int32
	var B8, n6, n7, n8, B9, Ca, aC, E, i, he, n9, aD, oa, ob, Cb, Cc int32
	var oc, od, oe, of, og, oh, cN, hf, oi, oj, ok, hg, hh, ol, om, on int32
	var oo, el, op, hi, hj, oq, or, os, ot, em, aY, cO, Cd, cl, Ce, en int32
	var Cf, Cg, Ch, eo, ou, ov, ow, ox, Ci, Cj, Ck, Cl, Cm, hk, ep, Cn int32
	var eq, Co, Cp, Cq, hl, ag, oy, oz, aZ, oA, oB, oC, oD, bJ, hm, oE int32
	var Cr, cP, Cs, er, Ct, bK, hn, oF, ho, oG, Cu, oH, hp, hq, Cv, Cw int32
	var Cx, Cy, Cz, CA, hr, hs, oI, ht, hu, oJ, oK, oL, oM, oN, oO, hv int32
	var CB, bL, hw, oP, CC, oQ, hx, CD, CE, CF, CG, CH, oR, es, oS, et int32
	var oT, oU, oV, oW, oX, oY, eu, oZ, o0, o1, bM, o2, CI, CJ, ev, CK int32
	var CL, o3, o4, o5, CM, CN, cQ, cR, CO, CP, o6, o7, bN, bO, bP, bQ int32
	var CQ, CR, o8, o9, a0, a1, a2, a3, pa, pb, pc, pd, ah, ai, aj, pe int32
	var pf, pg, ph, pi, pj, pk, pl, ew, ex, ey, cS, hy, pm, pn, po, hz int32
	var hA, pp, pq, pr, ps, cT, cU, cV, hB, pt, pu, pv, bR, pw, CS, CT int32
	var ez, CU, CV, px, py, pz, CW, pA, pB, a4, a5, a6, CX, CY, hC, CZ int32
	var C0, pC, eA, pD, C1, C2, C3, cm, pE, pF, C4, C5, C6, C7, eB, pG int32
	var C8, pH, v, C9, cn, eC, pI, pJ, hD, Da, Db, Dc, pK, pL, pM, pN int32
	var Dd, De, hE, pO, pP, eD, pQ, pR, Df, Dg, eE, eF, Dh, Di, pS, a7 int32
	var pT, pU, pV, pW, pX, hF, pY, Dj, pZ, Dk, q, hG, cW, p0, p1, hH int32
	var p2, hI, a8, bS, Q, R, ak, Dl, e, hJ, w, Dm, Dn, Do, Dp, Dq int32
	var Dr, p3, p4, eG, Ds, p5, p6, eH, hK, p7, eI, S, eJ, Dt, cX, Du int32
	var Dv, Dw, hL, eK, Dx, bT, hM, p8, Dy, p9, hN, Dz, DA, DB, DC, DD int32
	var hO, cY, qa, qb, qc, qd, qe, hP, DE, bU, hQ, qf, DF, qg, hR, DG int32
	var DH, DI, DJ, DK, qh, eL, qi, DL, eM, DM, bV, hS, qj, DN, qk, hT int32
	var DO, DP, DQ, DR, DS, eN, ql, cZ, qm, DT, c0, hU, qn, qo, qp, hV int32
	var hW, qq, qr, qs, qt, hX, qu, DU, aE, DV, qv, DW, DX, C, qw, qx int32
	var DY, qy, DZ, qz, D0, qA, D1, qB, D2, D3, qC, D4, eO, eP, D5, D6 int32
	var D7, hY, al, qD, qE, D8, hZ, eQ, D9, Ea, Eb, Ec, co, eR, qF, Ed int32
	var Ee, Ef, Eg, Eh, Ei, h0, qG, qH, Ej, h1, qI, qJ, qK, bW, qL, Ek int32
	var El, eS, Em, En, qM, qN, qO, Eo, h2, qP, qQ, qR, bX, qS, Ep, Eq int32
	var eT, Er, Es, qT, qU, qV, Et, h3, h4, h5, h6, eU, qW, h7, Eu, bY int32
	var qX, qY, Ev, Ew, eV, Ex, Ey, qZ, q0, q1, Ez, EA, aF, F, j, h8 int32
	var q2, aG, q3, q4, EB, EC, q5, q6, q7, q8, q9, ra, c1, h9, rb, rc int32
	var rd, ia, ib, re, rf, rg, rh, eW, ri, ic, id, rj, rk, rl, rm, eX int32
	var a9, c2, ED, cp, EE, eY, EF, EG, EH, eZ, rn, ro, rp, rq, EI, EJ int32
	var EK, EL, EM, ie, e0, EN, e1, EO, EP, EQ, ig, am, rr, rs, ba, rt int32
	var ru, rv, rw, bZ, ih, rx, ER, c3, ES, e2, ET, b0, ii, ry, ij, rz int32
	var EU, rA, ik, il, EV, EW, EX, EY, EZ, E0, im, in, rB, io, ip, rC int32
	var rD, rE, rF, rG, rH, iq, E1, b1, ir, rI, E2, rJ, is, E3, E4, E5 int32
	var E6, E7, rK, e3, rL, e4, rM, rN, rO, rP, rQ, rR, e5, rS, rT, rU int32
	var b2, rV, E8, E9, e6, Fa, Fb, rW, rX, rY, Fc, Fd, c4, c5, Fe, Ff int32
	var rZ, r0, b3, b4, b5, b6, Fg, Fh, r1, r2, bb, bc, bd, be, r3, r4 int32
	var r5, r6, an, ao, ap, r7, r8, r9, sa, sb, sc, sd, se, e7, e8, e9 int32
	var c6, it, sf, sg, sh, iu, iv, si, sj, sk, sl, c7, c8, c9, iw, sm int32
	var sn, so, b7, sp, Fi, Fj, fa, Fk, Fl, sq, sr, ss, Fm, st, su, bf int32
	var bg, bh, Fn, fb, fc, fd, da, ix, sv, sw, sx, iy, iz, sy, sz, sA int32
	var sB, db, dc, dd, iA, sC, sD, sE, b8, sF, Fo, Fp, fe, Fq, Fr, sG int32
	var sH, sI, Fs, sJ, sK, aq, ar, as, Ft, Fu, iB, sL, sM, ff, sN, sO int32
	_, _, _, _, _, _, _, _, _, _, _ = xR, yh, yW, zw, Af, A4, BF, Co, Du, D5, EO
	fg = 0
	xa = m.G0
	b = xa - 720
	m.G0 = b
	xb = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+36)))
	jd = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+14)))
	if jd == 2 {
		goto b8
	}
	je = jd
b9:
	if je&1 != 0 {
		goto ca
	}
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = 7
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = 19580388
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = 11
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = 19582823
	xc = *(*int32)(unsafe.Add(a, _consts[43]))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = b + 384
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = b + 128
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = b + 719
	if xc != 2 {
		goto cb
	}
	jm = 20539416
cc:
	bi = *(*int32)(unsafe.Add(a, uint32(l2)))
	xm = *(*int32)(unsafe.Add(a, uint32(jm)))
	xn = *(*int32)(unsafe.Add(a, _consts[25]))
	jn = Fn586(m, xn, bi, xm)
	a = m.M
	if -1 < jn {
		goto cd
	}
	xo = 0
	xp = *(*int32)(unsafe.Add(a, _consts[25]))
	jo = xp + 88
	dh = *(*int32)(unsafe.Add(a, uint32(jo)))
	*(*int32)(unsafe.Add(a, uint32(jo))) = xo
	if dh == 0 {
		goto ce
	}
	xq = *(*int32)(unsafe.Add(a, uint32(dh)+4))
	xr = *(*int32)(unsafe.Add(a, _consts[23]))
	if xr == 2 {
		goto cf
	}
	xs = 0
	xt = m.G0
	b9 = xt - 16
	m.G0 = b9
	jp = *(*int32)(unsafe.Add(a, _consts[21]))
	*(*int32)(unsafe.Add(a, _consts[21])) = xs
	jq = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b9)+12)) = jq
	*(*int32)(unsafe.Add(a, uint32(b9)+8)) = jp
	*(*int32)(unsafe.Add(a, uint32(b9)+4)) = b + 719
	xu = *(*int32)(unsafe.Add(a, _consts[23]))
	if xu != 2 {
		goto cg
	}
	Fn4273(m, jq)
	a = m.M
	xv = 0
	*(*int32)(unsafe.Add(a, _consts[21])) = jp
	xw = int32(*(*uint8)(unsafe.Add(a, _consts[22])))
	if xw == xv {
		goto am
	}
	Fn8563(m)
	a = m.M
am:
	m.G0 = b9 + 16
cf:
	xx = *(*int32)(unsafe.Add(a, _consts[24]))
	if xq == xx {
		goto ch
	}
	di = b + 608
	jr = 0
	xy = m.G0
	js = 48
	r = xy - js
	m.G0 = r
	*(*int32)(unsafe.Add(a, uint32(r)+32)) = dh
	*(*int64)(unsafe.Add(a, uint32(r)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(r)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(r)+8)) = uint8(jr)
	*(*uint8)(unsafe.Add(a, uint32(r)+36)) = uint8(jr)
	xz = 1
	*(*uint8)(unsafe.Add(a, uint32(r)+47)) = uint8(xz)
	Fn11411(m, r+36, r+47)
	a = m.M
	sV = *(*int64)(unsafe.Add(a, uint32(r)+32))
	*(*int64)(unsafe.Add(a, uint32(di)+24)) = sV
	sW = *(*int64)(unsafe.Add(a, uint32(r)+24))
	*(*int64)(unsafe.Add(a, uint32(di)+16)) = sW
	sX = *(*int64)(unsafe.Add(a, uint32(r)+16))
	*(*int64)(unsafe.Add(a, uint32(di)+8)) = sX
	sY = *(*int64)(unsafe.Add(a, uint32(r)+8))
	*(*int64)(unsafe.Add(a, uint32(di))) = sY
	m.G0 = r + js
	sZ = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = sZ
	s0 = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = s0
	s1 = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = s1
	s2 = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = s2
ci:
	fh = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+446)) = fh
	iC = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+270)) = iC
	fi = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+278)) = fi
	*(*int64)(unsafe.Add(a, uint32(b)+286)) = fh
	iD = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+294)) = iD
	*(*int64)(unsafe.Add(a, uint32(b)+628)) = iD
	*(*int64)(unsafe.Add(a, uint32(b)+620)) = fh
	*(*int64)(unsafe.Add(a, uint32(b)+612)) = fi
	*(*int64)(unsafe.Add(a, uint32(b)+604)) = iC
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = 1
	xA = *(*int32)(unsafe.Add(a, uint32(b)+632))
	*(*int32)(unsafe.Add(a, uint32(b)+564)) = xA
	s3 = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+556)) = s3
	s4 = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+548)) = s4
	s5 = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+540)) = s5
	s6 = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+532)) = s6
	aH = fi
g:
	fx = b + 528 | 4
	ka = *(*int32)(unsafe.Add(a, uint32(b)+528))
	if ka != -1 {
		goto cj
	}
	yr = int32(*(*uint8)(unsafe.Add(a, uint32(b)+544)))
	dr = fx
	cy = yr
	iW = aH
ck:
	yt = *(*int32)(unsafe.Add(a, uint32(dr)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = yt
	tQ = *(*int64)(unsafe.Add(a, uint32(dr)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = tQ
	yu = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+38)))
	switch yu {
	default:
		fz = cy
	case 1:
		goto cl
	case 2:
		fy = cy
		goto an
	}
ao:
	yv = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = yv
	iX = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b))) = iX
	yw = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	kc = 8
	ce = yw + kc
	yx = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	fA = yx + kc
	fB = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+37)))
	cf = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	fC = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cg = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	fD = *(*int32)(unsafe.Add(a, uint32(l1)))
	switch base.I32_wrap_i64(iX) {
	default:
	case 1:
		goto cm
	case 2:
		goto cn
	}
	kd = *(*int32)(unsafe.Add(a, uint32(b)+4))
	fE = *(*int32)(unsafe.Add(a, uint32(kd)))
	fF = *(*int32)(unsafe.Add(a, uint32(fE)))
	if 1073741824 <= fF {
		fG = fE
		goto co
	}
	*(*int32)(unsafe.Add(a, uint32(fE))) = fF + 1
	yy = *(*int32)(unsafe.Add(a, uint32(kd)))
	fG = yy
co:
	ke = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ke
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = fG
	kf = *(*int32)(unsafe.Add(a, uint32(fG)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = kf
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = kf
	ds = *(*int32)(unsafe.Add(a, _consts[0]))
	dt = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[1])))
	if dt == ke {
		goto cp
	}
	yz = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[1]))) = yz
	yA = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[2])))
	*(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[2]))) = yA + -1
	Fn2197(m, dt)
	a = m.M
	aK = dt
cq:
	kh = 0
	ki = *(*int32)(unsafe.Add(a, _consts[0]))
	kj = *(*int32)(unsafe.Add(a, uint32(ki+3836)))
	kk = kj + 4
	kl = *(*int32)(unsafe.Add(a, uint32(kk)))
	fH = aK + -8
	*(*int32)(unsafe.Add(a, uint32(kl))) = fH
	km = aK + -4
	yB = *(*int32)(unsafe.Add(a, uint32(km)))
	*(*int32)(unsafe.Add(a, uint32(km))) = kl | yB&3
	*(*int32)(unsafe.Add(a, uint32(aK+28))) = kh
	*(*int32)(unsafe.Add(a, uint32(aK+24))) = 20193444
	*(*int64)(unsafe.Add(a, uint32(aK+16))) = 0
	*(*int32)(unsafe.Add(a, uint32(aK+8))) = kh
	kn = ki + 3824
	yC = *(*int32)(unsafe.Add(a, uint32(kn)))
	*(*int32)(unsafe.Add(a, uint32(kn))) = yC + 1
	*(*int32)(unsafe.Add(a, uint32(fH))) = kj
	*(*int32)(unsafe.Add(a, uint32(kk))) = fH
	o = aK
cr:
	if o == 0 {
		goto cs
	}
	fI = b + 508
	ko = 0
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = ko
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = 34359738368
	bl = b + 200
	kp = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+37)))
	kq = b + 56
	yD = m.G0
	n = yD - 32
	m.G0 = n
	iY = *(*int64)(unsafe.Add(a, uint32(kq)+8))
	*(*int64)(unsafe.Add(a, uint32(n)+16)) = iY
	iZ = *(*int64)(unsafe.Add(a, uint32(kq)))
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = iZ
	fJ = base.I32_wrap_i64(iZ)
	yE = *(*int32)(unsafe.Add(a, uint32(fJ)+8))
	if base.I32_wrap_i64(iY) != yE {
		goto ct
	}
	yF = *(*int32)(unsafe.Add(a, uint32(n)+20))
	if yF == -1 {
		goto cu
	}
	kr = 0
	*(*int32)(unsafe.Add(a, uint32(n)+24)) = kr
	*(*int32)(unsafe.Add(a, uint32(n)+28)) = kr
	yG = Fn1786(m, fJ, n+8|4, n+24, n+28)
	a = m.M
	if yG != 0 {
		goto cv
	}
	fL = fJ
	fM = -2
	fN = ko
ap:
	tR = *(*int64)(unsafe.Add(a, uint32(n)+16))
	*(*int64)(unsafe.Add(a, uint32(bl)+48)) = tR
	tS = *(*int64)(unsafe.Add(a, uint32(n)+8))
	*(*int64)(unsafe.Add(a, uint32(bl)+40)) = tS
	*(*int32)(unsafe.Add(a, uint32(bl)+56)) = 0
	*(*uint8)(unsafe.Add(a, uint32(bl)+60)) = uint8(kp)
	*(*int32)(unsafe.Add(a, uint32(bl)+8)) = fL
	*(*int32)(unsafe.Add(a, uint32(bl)+4)) = fN
	*(*int32)(unsafe.Add(a, uint32(bl))) = fM
	m.G0 = n + 32
	tT = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = tT
	tU = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = tU
	tV = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = tV
	tW = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = tW
	tX = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = tX
	tY = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = tY
	tZ = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = tZ
	t0 = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = t0
	fO = b + 424 | 4
	ku = b + 484
	fP = b + 356
	aL = b + 656
	kv = 8
	kw = 0
	bm = fF
	I = kv
	J = kw
	aw = kv
	Y = kw
o:
	aM = b + 328
	k = b + 264
	yI = m.G0
	l = yI - 48
	m.G0 = l
	yJ = *(*int32)(unsafe.Add(a, uint32(k)+48))
	fQ = *(*int32)(unsafe.Add(a, uint32(k)+40))
	yK = *(*int32)(unsafe.Add(a, uint32(fQ)+8))
	if yJ != yK {
		goto cw
	}
	yL = *(*int32)(unsafe.Add(a, uint32(k)+52))
	if yL == -1 {
		goto cx
	}
	kx = 0
	*(*int32)(unsafe.Add(a, uint32(l)+40)) = kx
	*(*int32)(unsafe.Add(a, uint32(l)+44)) = kx
	ky = Fn1786(m, fQ, b+308, l+40, l+44)
	a = m.M
	if ky != 0 {
		goto cy
	}
	fS = fQ
	fT = -2
	fU = 0
aq:
	t1 = *(*int64)(unsafe.Add(a, uint32(k)+4))
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = fS
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = fU
	kB = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = fT
	*(*int64)(unsafe.Add(a, uint32(l))) = t1
	t2 = *(*int64)(unsafe.Add(a, uint32(k)+12))
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = t2
	t3 = *(*int64)(unsafe.Add(a, uint32(k)+20))
	*(*int64)(unsafe.Add(a, uint32(l)+16)) = t3
	t4 = *(*int64)(unsafe.Add(a, uint32(k)+28))
	*(*int64)(unsafe.Add(a, uint32(l)+24)) = t4
	yN = *(*int32)(unsafe.Add(a, uint32(k)+36))
	*(*int32)(unsafe.Add(a, uint32(l)+32)) = yN
	if kB == -2 {
		goto cz
	}
	yO = *(*int32)(unsafe.Add(a, uint32(l)+32))
	*(*int32)(unsafe.Add(a, uint32(aM)+44)) = yO
	t5 = *(*int64)(unsafe.Add(a, uint32(l)+24))
	*(*int64)(unsafe.Add(a, uint32(aM)+36)) = t5
	t6 = *(*int64)(unsafe.Add(a, uint32(l)+16))
	*(*int64)(unsafe.Add(a, uint32(aM)+28)) = t6
	t7 = *(*int64)(unsafe.Add(a, uint32(l)+8))
	*(*int64)(unsafe.Add(a, uint32(aM)+20)) = t7
	t8 = *(*int64)(unsafe.Add(a, uint32(l)))
	*(*int64)(unsafe.Add(a, uint32(aM)+12)) = t8
	kC = *(*int32)(unsafe.Add(a, uint32(k)+56))
	*(*int32)(unsafe.Add(a, uint32(aM))) = kC
	*(*int32)(unsafe.Add(a, uint32(k)+56)) = kC + 1
	kD = 0
	yP = int32(*(*uint8)(unsafe.Add(a, uint32(k)+60)))
	yQ = base.B2i32(ky == kD) & base.B2i32(yP != kD)
	*(*uint8)(unsafe.Add(a, uint32(aM)+4)) = uint8(yQ)
	kE = kB
cA:
	*(*int32)(unsafe.Add(a, uint32(aM)+8)) = kE
	m.G0 = l + 48
	fV = *(*int32)(unsafe.Add(a, uint32(b)+336))
	if fV == -2 {
		goto cB
	}
	yR = 0
	*(*uint8)(unsafe.Add(a, uint32(l3)+37)) = uint8(yR)
	t = *(*int32)(unsafe.Add(a, uint32(b)+344))
	c = *(*int32)(unsafe.Add(a, uint32(b)+340))
	if fV == -1 {
		goto cC
	}
	t9 = *(*int64)(unsafe.Add(a, uint32(b)+348))
	yS = *(*int32)(unsafe.Add(a, uint32(fP)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = yS
	ua = *(*int64)(unsafe.Add(a, uint32(fP)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ua
	ub = *(*int64)(unsafe.Add(a, uint32(fP)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ub
	fb = fV
	fc = c
	dg = t9
	fd = t
U:
	da = b + 264
	ix = *(*int32)(unsafe.Add(a, uint32(da)+40))
	sv = *(*int32)(unsafe.Add(a, uint32(ix)))
	if 1073741823 < sv {
		goto ar
	}
	sw = sv + -1
	*(*int32)(unsafe.Add(a, uint32(ix))) = sw
	if sw != 0 {
		goto ar
	}
	Fn2144(m, ix)
	a = m.M
ar:
	sx = *(*int32)(unsafe.Add(a, uint32(da)))
	if sx == -2 {
		goto r
	}
	if sx != -1 {
		goto cD
	}
	iy = *(*int32)(unsafe.Add(a, uint32(da)+8))
	iz = *(*int32)(unsafe.Add(a, uint32(da)+4))
	sy = *(*int32)(unsafe.Add(a, uint32(iz)))
	if 1073741823 < sy {
		goto as
	}
	sz = sy + -1
	*(*int32)(unsafe.Add(a, uint32(iz))) = sz
	if sz != 0 {
		goto as
	}
	Fn2144(m, iz)
	a = m.M
as:
	sA = *(*int32)(unsafe.Add(a, uint32(iy)))
	if 1073741823 < sA {
		goto r
	}
	sB = sA + -1
	*(*int32)(unsafe.Add(a, uint32(iy))) = sB
	if sB != 0 {
		goto r
	}
	Fn2144(m, iy)
	a = m.M
cE:
	db = fb
	dc = fc
	cv = dg
	dd = fd
at:
	iA = b + 152
	sC = *(*int32)(unsafe.Add(a, uint32(iA)+4))
	sD = *(*int32)(unsafe.Add(a, uint32(iA)+8))
	if sD == 0 {
		goto cF
	}
	sE = sD
	b8 = sC
cG:
	Fn9357(m, b8+16)
	a = m.M
	sF = b8 + 56
	Fo = *(*int32)(unsafe.Add(a, uint32(sF)))
	if Fo == -1 {
		goto cH
	}
	Fn9358(m, sF)
	a = m.M
cH:
	Fp = *(*int32)(unsafe.Add(a, uint32(b8)))
	if Fp != -1 {
		goto cI
	}
	fe = *(*int32)(unsafe.Add(a, uint32(b8+4)))
	Fq = 0
	Fr = *(*int32)(unsafe.Add(a, _consts[21]))
	if Fq < Fr {
		goto cJ
	}
	Fn8601(m, fe)
	a = m.M
s:
	sI = sE + -1
	if sI != 0 {
		sE = sI
		b8 = b8 + 72
		goto cG
	}
cF:
	Fs = *(*int32)(unsafe.Add(a, uint32(iA)))
	if Fs == 0 {
		goto cK
	}
	Fn12725(m, sC)
	a = m.M
cK:
	sJ = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < sJ {
		aq = db
		ar = dc
		W = cv
		as = dd
		goto b
	}
	sK = sJ + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = sK
	if sK != 0 {
		aq = db
		ar = dc
		W = cv
		as = dd
		goto b
	}
	Fn2144(m, o)
	a = m.M
	aq = db
	ar = dc
	W = cv
	as = dd
b:
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = W
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = as
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ar
	*(*int32)(unsafe.Add(a, uint32(l0))) = aq
	w8 = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = w8
	w9 = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = w9
	Ft = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = Ft
	Fu = *(*int32)(unsafe.Add(a, uint32(b)))
	if uint32(Fu) < 2 {
		goto a
	}
	iB = *(*int32)(unsafe.Add(a, uint32(b)+8))
	sL = *(*int32)(unsafe.Add(a, uint32(iB)))
	if 1073741823 < sL {
		goto au
	}
	sM = sL + -1
	*(*int32)(unsafe.Add(a, uint32(iB))) = sM
	if sM != 0 {
		goto au
	}
	Fn2144(m, iB)
	a = m.M
au:
	ff = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if ff == 0 {
		goto a
	}
	sN = *(*int32)(unsafe.Add(a, uint32(ff)))
	if 1073741823 < sN {
		goto a
	}
	sO = sN + -1
	*(*int32)(unsafe.Add(a, uint32(ff))) = sO
	if sO != 0 {
		goto a
	}
	Fn2144(m, ff)
	a = m.M
a:
	m.G0 = b + 720
	return
t:
	dr = b + 528 | 4
	cy = dq
	iW = fg
	goto ck
cL:
	Fn11121(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cM:
	Fn8570(m, dm)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cN:
	iS = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = iS
	iT = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = iT
	fo = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = fo
	iU = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = iU
	*(*int64)(unsafe.Add(a, uint32(b)+628)) = iS
	*(*int64)(unsafe.Add(a, uint32(b)+620)) = iT
	*(*int64)(unsafe.Add(a, uint32(b)+612)) = fo
	*(*int64)(unsafe.Add(a, uint32(b)+604)) = iU
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = 1
	yq = *(*int32)(unsafe.Add(a, uint32(b)+632))
	*(*int32)(unsafe.Add(a, uint32(b)+564)) = yq
	tJ = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+556)) = tJ
	tK = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+548)) = tK
	tL = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+540)) = tL
	tM = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+532)) = tM
	aH = fo
	goto g
cO:
	Fn11121(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cP:
	fw = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+544)) = uint8(fw)
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = fw
	dq = fw
	goto t
cQ:
	tF = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = tF
	tG = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = tG
	tH = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = tH
	tI = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = tI
	yp = m.G0
	X = yp - 32
	m.G0 = X
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = 43
	*(*int32)(unsafe.Add(a, uint32(X))) = 20105300
	*(*int32)(unsafe.Add(a, uint32(X)+12)) = 19575860
	*(*int32)(unsafe.Add(a, uint32(X)+8)) = b + 424
	iR = 32
	*(*int64)(unsafe.Add(a, uint32(X)+24)) = base.I64_extend_i32_u(int32(4626))<<(uint(iR)%64) | base.I64_extend_i32_u(X+8)
	*(*int64)(unsafe.Add(a, uint32(X)+16)) = base.I64_extend_i32_u(int32(4606))<<(uint(iR)%64) | base.I64_extend_i32_u(X)
	Fn8594(m, 16780435, X+16, 19608896)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ch:
	Fn8570(m, dh)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cR:
	iO = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = iO
	iP = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = iP
	fn = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = fn
	iQ = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = iQ
	*(*int64)(unsafe.Add(a, uint32(b)+628)) = iO
	*(*int64)(unsafe.Add(a, uint32(b)+620)) = iP
	*(*int64)(unsafe.Add(a, uint32(b)+612)) = fn
	*(*int64)(unsafe.Add(a, uint32(b)+604)) = iQ
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = 1
	yo = *(*int32)(unsafe.Add(a, uint32(b)+632))
	*(*int32)(unsafe.Add(a, uint32(b)+564)) = yo
	tB = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+556)) = tB
	tC = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+548)) = tC
	tD = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+540)) = tD
	tE = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+532)) = tE
	aH = fn
	goto g
ca:
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = 7
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = 19580388
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = 11
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = 19582823
	xS = *(*int32)(unsafe.Add(a, _consts[43]))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = b + 384
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = b + 128
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = b + 719
	if xS != 2 {
		goto cS
	}
	jU = 20539416
cT:
	cb = *(*int32)(unsafe.Add(a, uint32(l2)))
	x2 = *(*int32)(unsafe.Add(a, uint32(jU)))
	x3 = *(*int32)(unsafe.Add(a, _consts[25]))
	jV = Fn586(m, x3, cb, x2)
	a = m.M
	if -1 < jV {
		goto cU
	}
	x4 = 0
	x5 = *(*int32)(unsafe.Add(a, _consts[25]))
	jW = x5 + 88
	dm = *(*int32)(unsafe.Add(a, uint32(jW)))
	*(*int32)(unsafe.Add(a, uint32(jW))) = x4
	if dm == 0 {
		goto cV
	}
	x6 = *(*int32)(unsafe.Add(a, uint32(dm)+4))
	x7 = *(*int32)(unsafe.Add(a, _consts[23]))
	if x7 == 2 {
		goto cW
	}
	x8 = 0
	x9 = m.G0
	cc = x9 - 16
	m.G0 = cc
	jX = *(*int32)(unsafe.Add(a, _consts[21]))
	*(*int32)(unsafe.Add(a, _consts[21])) = x8
	jY = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cc)+12)) = jY
	*(*int32)(unsafe.Add(a, uint32(cc)+8)) = jX
	*(*int32)(unsafe.Add(a, uint32(cc)+4)) = b + 719
	ya = *(*int32)(unsafe.Add(a, _consts[23]))
	if ya != 2 {
		goto cX
	}
	Fn4273(m, jY)
	a = m.M
	yb = 0
	*(*int32)(unsafe.Add(a, _consts[21])) = jX
	yc = int32(*(*uint8)(unsafe.Add(a, _consts[22])))
	if yc == yb {
		goto av
	}
	Fn8563(m)
	a = m.M
av:
	m.G0 = cc + 16
cW:
	yd = *(*int32)(unsafe.Add(a, _consts[24]))
	if x6 == yd {
		goto cM
	}
	dn = b + 608
	jZ = 0
	ye = m.G0
	j0 = 48
	s = ye - j0
	m.G0 = s
	*(*int32)(unsafe.Add(a, uint32(s)+32)) = dm
	*(*int64)(unsafe.Add(a, uint32(s)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(s)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(s)+8)) = uint8(jZ)
	*(*uint8)(unsafe.Add(a, uint32(s)+36)) = uint8(jZ)
	yf = 1
	*(*uint8)(unsafe.Add(a, uint32(s)+47)) = uint8(yf)
	Fn11411(m, s+36, s+47)
	a = m.M
	tm = *(*int64)(unsafe.Add(a, uint32(s)+32))
	*(*int64)(unsafe.Add(a, uint32(dn)+24)) = tm
	tn = *(*int64)(unsafe.Add(a, uint32(s)+24))
	*(*int64)(unsafe.Add(a, uint32(dn)+16)) = tn
	to = *(*int64)(unsafe.Add(a, uint32(s)+16))
	*(*int64)(unsafe.Add(a, uint32(dn)+8)) = to
	tp = *(*int64)(unsafe.Add(a, uint32(s)+8))
	*(*int64)(unsafe.Add(a, uint32(dn))) = tp
	m.G0 = s + j0
	tq = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = tq
	tr = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = tr
	ts = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ts
	tt = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = tt
cY:
	fk = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+446)) = fk
	iI = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+270)) = iI
	fl = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+278)) = fl
	*(*int64)(unsafe.Add(a, uint32(b)+286)) = fk
	iJ = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+294)) = iJ
	*(*int64)(unsafe.Add(a, uint32(b)+628)) = iJ
	*(*int64)(unsafe.Add(a, uint32(b)+620)) = fk
	*(*int64)(unsafe.Add(a, uint32(b)+612)) = fl
	*(*int64)(unsafe.Add(a, uint32(b)+604)) = iI
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = 1
	yg = *(*int32)(unsafe.Add(a, uint32(b)+632))
	*(*int32)(unsafe.Add(a, uint32(b)+564)) = yg
	tu = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+556)) = tu
	tv = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+548)) = tv
	tw = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+540)) = tw
	tx = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+532)) = tx
	aH = fl
	goto g
b8:
	je = xb
	goto b9
cb:
	at = b + 600
	xd = 20539412
	jf = b + 200
	xe = 0
	xf = m.G0
	x = xf - 64
	m.G0 = x
	jg = *(*int32)(unsafe.Add(a, _consts[21]))
	*(*int32)(unsafe.Add(a, _consts[21])) = xe
	jh = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = jh
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = jg
	sP = *(*int64)(unsafe.Add(a, uint32(jf)))
	*(*int64)(unsafe.Add(a, uint32(x))) = sP
	xg = *(*int32)(unsafe.Add(a, uint32(jf)+8))
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = xg
	ji = 20539416
	xh = *(*int32)(unsafe.Add(a, _consts[43]))
	if xh != 2 {
		goto cZ
	}
	jj = 0
	*(*int32)(unsafe.Add(a, uint32(at))) = jj
	*(*int32)(unsafe.Add(a, uint32(at)+4)) = ji
	Fn4273(m, jh)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[21])) = jg
	xi = int32(*(*uint8)(unsafe.Add(a, _consts[22])))
	if xi == jj {
		goto V
	}
	Fn8563(m)
	a = m.M
V:
	m.G0 = x + 64
	xk = *(*int32)(unsafe.Add(a, uint32(b)+600))
	if xk != 0 {
		goto cR
	}
	xl = *(*int32)(unsafe.Add(a, uint32(b)+604))
	jm = xl
	goto cc
cZ:
	Fn9145(m, x+24, xd, x)
	a = m.M
	sQ = *(*int64)(unsafe.Add(a, uint32(x)+24))
	if sQ == 1 {
		sR = *(*int64)(unsafe.Add(a, uint32(x)+56))
		*(*int64)(unsafe.Add(a, uint32(at)+32)) = sR
		sS = *(*int64)(unsafe.Add(a, uint32(x)+48))
		*(*int64)(unsafe.Add(a, uint32(at)+24)) = sS
		sT = *(*int64)(unsafe.Add(a, uint32(x)+40))
		*(*int64)(unsafe.Add(a, uint32(at)+16)) = sT
		sU = *(*int64)(unsafe.Add(a, uint32(x)+32))
		*(*int64)(unsafe.Add(a, uint32(at)+8)) = sU
		*(*int32)(unsafe.Add(a, uint32(at))) = 1
		goto V
	}
	jk = 0
	*(*int32)(unsafe.Add(a, uint32(at))) = jk
	xj = *(*int32)(unsafe.Add(a, _consts[44]))
	if xj != 0 {
		goto c0
	}
	jl = jk
c1:
	*(*int32)(unsafe.Add(a, uint32(at)+4)) = jl
	goto V
c0:
	jl = ji
	goto c1
cd:
	ju = *(*int32)(unsafe.Add(a, uint32(bi)+4))
	if jn == 1 {
		goto c2
	}
	if ju == 20190240 {
		goto cP
	}
	cw = *(*int32)(unsafe.Add(a, _consts[45]))
	if 1073741824 <= cw {
		goto W
	}
	*(*int32)(unsafe.Add(a, _consts[45])) = cw + 1
	if cw == 1073741823 {
		goto W
	}
	*(*int32)(unsafe.Add(a, _consts[45])) = cw
	if cw != 0 {
		goto W
	}
	Fn2144(m, 20190240)
	a = m.M
W:
	xB = Fn8824(m, bi)
	a = m.M
	if xB != 0 {
		goto c3
	}
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = 7
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = 19608888
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = 15
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = 19759534
	xC = *(*int32)(unsafe.Add(a, _consts[46]))
	*(*int32)(unsafe.Add(a, uint32(b)+432)) = b + 264
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = b + 200
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = b + 719
	if xC != 2 {
		goto c4
	}
	jI = 20539704
c5:
	dl = *(*int32)(unsafe.Add(a, uint32(jI)))
	cx = *(*int32)(unsafe.Add(a, uint32(dl)))
	if 1073741824 <= cx {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(dl))) = cx + 1
	if cx == 1073741823 {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(dl))) = cx
	if cx != 0 {
		goto X
	}
	Fn2144(m, dl)
	a = m.M
X:
	G = Fn12723(m, 72)
	a = m.M
	if G == 0 {
		goto cO
	}
	jJ = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < jJ {
		goto c6
	}
	*(*int32)(unsafe.Add(a, uint32(bi))) = jJ + 1
c6:
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = bi
	jK = -1
	*(*int32)(unsafe.Add(a, uint32(G))) = jK
	tf = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(G)+8)) = tf
	xR = 0
	iE = *(*int64)(unsafe.Add(a, _consts[47]))
	*(*int64)(unsafe.Add(a, uint32(G)+16)) = iE
	iF = *(*int64)(unsafe.Add(a, _consts[48]))
	*(*int64)(unsafe.Add(a, uint32(G)+24)) = iF
	fj = *(*int64)(unsafe.Add(a, _consts[49]))
	*(*int64)(unsafe.Add(a, uint32(G)+32)) = fj
	iG = *(*int64)(unsafe.Add(a, _consts[50]))
	*(*int64)(unsafe.Add(a, uint32(G)+40)) = iG
	iH = *(*int64)(unsafe.Add(a, _consts[51]))
	*(*int64)(unsafe.Add(a, uint32(G)+48)) = iH
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = iH
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = iG
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = fj
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = iF
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = iE
	*(*int32)(unsafe.Add(a, uint32(G)+56)) = jK
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(b)+540)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = G
	aH = fj
	goto g
ce:
	ca = b + 200
	dj = Fn12722(m, 8)
	a = m.M
	if dj != 0 {
		goto c7
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cg:
	Fn11406(m, b9+4)
	a = m.M
	goto am
c7:
	*(*int32)(unsafe.Add(a, uint32(dj)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(dj))) = 19765396
	jt = 0
	*(*uint8)(unsafe.Add(a, uint32(ca)+28)) = uint8(jt)
	*(*int32)(unsafe.Add(a, uint32(ca)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(ca)+20)) = dj
	*(*int32)(unsafe.Add(a, uint32(ca)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(ca)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(ca))) = uint8(jt)
	goto ci
c8:
	jM = 2
	*(*uint8)(unsafe.Add(a, uint32(b)+544)) = uint8(jM)
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = 0
	dq = jM
	goto t
c3:
	jL = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+544)) = uint8(jL)
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = 1
	dq = jL
	goto t
c4:
	au = b + 600
	xI = 20539700
	jB = b + 424
	xJ = 0
	xK = m.G0
	y = xK - 64
	m.G0 = y
	jC = *(*int32)(unsafe.Add(a, _consts[21]))
	*(*int32)(unsafe.Add(a, _consts[21])) = xJ
	jD = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = jD
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = jC
	s9 = *(*int64)(unsafe.Add(a, uint32(jB)))
	*(*int64)(unsafe.Add(a, uint32(y))) = s9
	xL = *(*int32)(unsafe.Add(a, uint32(jB)+8))
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = xL
	jE = 20539704
	xM = *(*int32)(unsafe.Add(a, _consts[46]))
	if xM != 2 {
		goto c9
	}
	jF = 0
	*(*int32)(unsafe.Add(a, uint32(au))) = jF
	*(*int32)(unsafe.Add(a, uint32(au)+4)) = jE
	Fn4273(m, jD)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[21])) = jC
	xN = int32(*(*uint8)(unsafe.Add(a, _consts[22])))
	if xN == jF {
		goto Y
	}
	Fn8563(m)
	a = m.M
Y:
	m.G0 = y + 64
	xP = *(*int32)(unsafe.Add(a, uint32(b)+600))
	if xP != 0 {
		goto cQ
	}
	xQ = *(*int32)(unsafe.Add(a, uint32(b)+604))
	jI = xQ
	goto c5
c2:
	xD = int32(*(*uint8)(unsafe.Add(a, uint32(ju)+87)))
	if xD&32 != 0 {
		goto c8
	}
	jv = *(*int32)(unsafe.Add(a, _consts[45]))
	if 1073741823 < jv {
		goto da
	}
	*(*int32)(unsafe.Add(a, _consts[45])) = jv + 1
da:
	bj = b + 528
	jw = 20190240
	xE = m.G0
	f = xE - 64
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = jw
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = bi
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = 0
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(f)+48)) = 19618064
	*(*int64)(unsafe.Add(a, uint32(f)+52)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(f)+44)) = f + 32
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = f + 12
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = f + 8
	xF = Fn9156(m, f+16, f+44)
	a = m.M
	if xF != 0 {
		goto db
	}
	xG = *(*int32)(unsafe.Add(a, uint32(f)+40))
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = xG
	s7 = *(*int64)(unsafe.Add(a, uint32(f)+32))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = s7
	dk = Fn12722(m, 12)
	a = m.M
	if dk == 0 {
		goto dc
	}
	xH = *(*int32)(unsafe.Add(a, uint32(f)+24))
	*(*int32)(unsafe.Add(a, uint32(dk)+8)) = xH
	s8 = *(*int64)(unsafe.Add(a, uint32(f)+16))
	*(*int64)(unsafe.Add(a, uint32(dk))) = s8
	jx = 0
	*(*uint8)(unsafe.Add(a, uint32(bj)+36)) = uint8(jx)
	*(*int32)(unsafe.Add(a, uint32(bj)+32)) = 19577000
	*(*int32)(unsafe.Add(a, uint32(bj)+28)) = dk
	jy = 1
	*(*int32)(unsafe.Add(a, uint32(bj)+24)) = jy
	*(*int64)(unsafe.Add(a, uint32(bj)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(bj)+8)) = uint8(jx)
	*(*int32)(unsafe.Add(a, uint32(bj))) = jy
	jz = *(*int32)(unsafe.Add(a, _consts[45]))
	if 1073741823 < jz {
		goto aw
	}
	jA = jz + -1
	*(*int32)(unsafe.Add(a, _consts[45])) = jA
	if jA != 0 {
		goto aw
	}
	Fn2144(m, jw)
	a = m.M
aw:
	m.G0 = f + 64
	aH = fg
	goto g
dc:
	Fn8571(m, 4, 12)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
db:
	Fn8600(m, 20089860, 55, f+63, 19589428, 20089916)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c9:
	Fn9145(m, y+24, xI, y)
	a = m.M
	ta = *(*int64)(unsafe.Add(a, uint32(y)+24))
	if ta == 1 {
		tb = *(*int64)(unsafe.Add(a, uint32(y)+56))
		*(*int64)(unsafe.Add(a, uint32(au)+32)) = tb
		tc = *(*int64)(unsafe.Add(a, uint32(y)+48))
		*(*int64)(unsafe.Add(a, uint32(au)+24)) = tc
		td = *(*int64)(unsafe.Add(a, uint32(y)+40))
		*(*int64)(unsafe.Add(a, uint32(au)+16)) = td
		te = *(*int64)(unsafe.Add(a, uint32(y)+32))
		*(*int64)(unsafe.Add(a, uint32(au)+8)) = te
		*(*int32)(unsafe.Add(a, uint32(au))) = 1
		goto Y
	}
	jG = 0
	*(*int32)(unsafe.Add(a, uint32(au))) = jG
	xO = *(*int32)(unsafe.Add(a, _consts[52]))
	if xO != 0 {
		goto dd
	}
	jH = jG
de:
	*(*int32)(unsafe.Add(a, uint32(au)+4)) = jH
	goto Y
dd:
	jH = jE
	goto de
cS:
	av = b + 600
	xT = 20539412
	jN = b + 200
	xU = 0
	xV = m.G0
	z = xV - 64
	m.G0 = z
	jO = *(*int32)(unsafe.Add(a, _consts[21]))
	*(*int32)(unsafe.Add(a, _consts[21])) = xU
	jP = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = jP
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = jO
	tg = *(*int64)(unsafe.Add(a, uint32(jN)))
	*(*int64)(unsafe.Add(a, uint32(z))) = tg
	xW = *(*int32)(unsafe.Add(a, uint32(jN)+8))
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = xW
	jQ = 20539416
	xX = *(*int32)(unsafe.Add(a, _consts[43]))
	if xX != 2 {
		goto df
	}
	jR = 0
	*(*int32)(unsafe.Add(a, uint32(av))) = jR
	*(*int32)(unsafe.Add(a, uint32(av)+4)) = jQ
	Fn4273(m, jP)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[21])) = jO
	xY = int32(*(*uint8)(unsafe.Add(a, _consts[22])))
	if xY == jR {
		goto Z
	}
	Fn8563(m)
	a = m.M
Z:
	m.G0 = z + 64
	x0 = *(*int32)(unsafe.Add(a, uint32(b)+600))
	if x0 != 0 {
		goto cN
	}
	x1 = *(*int32)(unsafe.Add(a, uint32(b)+604))
	jU = x1
	goto cT
df:
	Fn9145(m, z+24, xT, z)
	a = m.M
	th = *(*int64)(unsafe.Add(a, uint32(z)+24))
	if th == 1 {
		ti = *(*int64)(unsafe.Add(a, uint32(z)+56))
		*(*int64)(unsafe.Add(a, uint32(av)+32)) = ti
		tj = *(*int64)(unsafe.Add(a, uint32(z)+48))
		*(*int64)(unsafe.Add(a, uint32(av)+24)) = tj
		tk = *(*int64)(unsafe.Add(a, uint32(z)+40))
		*(*int64)(unsafe.Add(a, uint32(av)+16)) = tk
		tl = *(*int64)(unsafe.Add(a, uint32(z)+32))
		*(*int64)(unsafe.Add(a, uint32(av)+8)) = tl
		*(*int32)(unsafe.Add(a, uint32(av))) = 1
		goto Z
	}
	jS = 0
	*(*int32)(unsafe.Add(a, uint32(av))) = jS
	xZ = *(*int32)(unsafe.Add(a, _consts[44]))
	if xZ != 0 {
		goto dg
	}
	jT = jS
dh:
	*(*int32)(unsafe.Add(a, uint32(av)+4)) = jT
	goto Z
dg:
	jT = jQ
	goto dh
cU:
	if jV == 1 {
		goto di
	}
	H = Fn12723(m, 72)
	a = m.M
	if H == 0 {
		goto cL
	}
	j2 = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < j2 {
		goto dj
	}
	*(*int32)(unsafe.Add(a, uint32(cb))) = j2 + 1
dj:
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = cb
	j3 = -1
	*(*int32)(unsafe.Add(a, uint32(H))) = j3
	ty = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(H)+8)) = ty
	yh = 0
	iK = *(*int64)(unsafe.Add(a, _consts[47]))
	*(*int64)(unsafe.Add(a, uint32(H)+16)) = iK
	iL = *(*int64)(unsafe.Add(a, _consts[48]))
	*(*int64)(unsafe.Add(a, uint32(H)+24)) = iL
	fm = *(*int64)(unsafe.Add(a, _consts[49]))
	*(*int64)(unsafe.Add(a, uint32(H)+32)) = fm
	iM = *(*int64)(unsafe.Add(a, _consts[50]))
	*(*int64)(unsafe.Add(a, uint32(H)+40)) = iM
	iN = *(*int64)(unsafe.Add(a, _consts[51]))
	*(*int64)(unsafe.Add(a, uint32(H)+48)) = iN
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = iN
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = iM
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = fm
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = iL
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = iK
	*(*int32)(unsafe.Add(a, uint32(H)+56)) = j3
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(b)+540)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = H
	aH = fm
	goto g
cV:
	cd = b + 200
	do = Fn12722(m, 8)
	a = m.M
	if do != 0 {
		goto dk
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cX:
	Fn11406(m, cc+4)
	a = m.M
	goto av
dk:
	*(*int32)(unsafe.Add(a, uint32(do)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(do))) = 19765396
	j1 = 0
	*(*uint8)(unsafe.Add(a, uint32(cd)+28)) = uint8(j1)
	*(*int32)(unsafe.Add(a, uint32(cd)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(cd)+20)) = do
	*(*int32)(unsafe.Add(a, uint32(cd)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(cd)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(cd))) = uint8(j1)
	goto cY
di:
	yi = *(*int32)(unsafe.Add(a, uint32(cb)+4))
	yj = int32(*(*uint8)(unsafe.Add(a, uint32(yi)+87)))
	if yj&32 != 0 {
		goto dl
	}
	j4 = *(*int32)(unsafe.Add(a, _consts[45]))
	if 1073741823 < j4 {
		goto dm
	}
	*(*int32)(unsafe.Add(a, _consts[45])) = j4 + 1
dm:
	bk = b + 528
	j5 = 20190240
	yk = m.G0
	g = yk - 64
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = j5
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = cb
	*(*int32)(unsafe.Add(a, uint32(g)+40)) = 0
	*(*int64)(unsafe.Add(a, uint32(g)+32)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = 19618064
	*(*int64)(unsafe.Add(a, uint32(g)+52)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(g)+44)) = g + 32
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = g + 12
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = g + 8
	yl = Fn9156(m, g+16, g+44)
	a = m.M
	if yl != 0 {
		goto dn
	}
	ym = *(*int32)(unsafe.Add(a, uint32(g)+40))
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = ym
	tz = *(*int64)(unsafe.Add(a, uint32(g)+32))
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = tz
	dp = Fn12722(m, 12)
	a = m.M
	if dp == 0 {
		goto do
	}
	yn = *(*int32)(unsafe.Add(a, uint32(g)+24))
	*(*int32)(unsafe.Add(a, uint32(dp)+8)) = yn
	tA = *(*int64)(unsafe.Add(a, uint32(g)+16))
	*(*int64)(unsafe.Add(a, uint32(dp))) = tA
	j6 = 0
	*(*uint8)(unsafe.Add(a, uint32(bk)+36)) = uint8(j6)
	*(*int32)(unsafe.Add(a, uint32(bk)+32)) = 19577000
	*(*int32)(unsafe.Add(a, uint32(bk)+28)) = dp
	j7 = 1
	*(*int32)(unsafe.Add(a, uint32(bk)+24)) = j7
	*(*int64)(unsafe.Add(a, uint32(bk)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(bk)+8)) = uint8(j6)
	*(*int32)(unsafe.Add(a, uint32(bk))) = j7
	j8 = *(*int32)(unsafe.Add(a, _consts[45]))
	if 1073741823 < j8 {
		goto ax
	}
	j9 = j8 + -1
	*(*int32)(unsafe.Add(a, _consts[45])) = j9
	if j9 != 0 {
		goto ax
	}
	Fn2144(m, j5)
	a = m.M
ax:
	m.G0 = g + 64
	aH = fg
	goto g
dl:
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = 0
	dq = 2
	goto t
do:
	Fn8571(m, 4, 12)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dn:
	Fn8600(m, 20089860, 55, g+63, 19589428, 20089916)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cj:
	tN = *(*int64)(unsafe.Add(a, uint32(b)+545))
	*(*int64)(unsafe.Add(a, uint32(l0)+17)) = tN
	tO = *(*int64)(unsafe.Add(a, uint32(b)+553))
	*(*int64)(unsafe.Add(a, uint32(l0)+25)) = tO
	tP = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = tP
	kb = *(*int32)(unsafe.Add(a, uint32(fx)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = kb
	iV = *(*int64)(unsafe.Add(a, uint32(fx)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = iV
	ys = int32(*(*uint8)(unsafe.Add(a, uint32(b)+544)))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = kb
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = iV
	*(*uint8)(unsafe.Add(a, uint32(l0)+16)) = uint8(ys)
	*(*int32)(unsafe.Add(a, uint32(l0))) = ka
	goto a
an:
	*(*uint8)(unsafe.Add(a, uint32(l3)+38)) = uint8(fy)
	fz = fy
	goto ao
cl:
	if cy&255 != 0 {
		fz = cy
		goto ao
	}
	fy = 0
	goto an
c:
	w6 = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = w6
	w7 = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = w7
	Fn = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Fn
	aq = bf
	ar = bg
	W = aJ
	as = bh
	goto b
aa:
	iw = b + 116
	sm = *(*int32)(unsafe.Add(a, uint32(iw)+4))
	sn = *(*int32)(unsafe.Add(a, uint32(iw)+8))
	if sn == 0 {
		goto dp
	}
	so = sn
	b7 = sm
dq:
	Fn9357(m, b7+16)
	a = m.M
	sp = b7 + 56
	Fi = *(*int32)(unsafe.Add(a, uint32(sp)))
	if Fi == -1 {
		goto dr
	}
	Fn9358(m, sp)
	a = m.M
dr:
	Fj = *(*int32)(unsafe.Add(a, uint32(b7)))
	if Fj != -1 {
		goto ds
	}
	fa = *(*int32)(unsafe.Add(a, uint32(b7+4)))
	Fk = 0
	Fl = *(*int32)(unsafe.Add(a, _consts[21]))
	if Fk < Fl {
		goto dt
	}
	Fn8601(m, fa)
	a = m.M
u:
	ss = so + -1
	if ss != 0 {
		so = ss
		b7 = b7 + 72
		goto dq
	}
dp:
	Fm = *(*int32)(unsafe.Add(a, uint32(iw)))
	if Fm == 0 {
		goto du
	}
	Fn12725(m, sm)
	a = m.M
du:
	st = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < st {
		bf = c7
		bg = c8
		aJ = cu
		bh = c9
		goto c
	}
	su = st + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = su
	if su != 0 {
		bf = c7
		bg = c8
		aJ = cu
		bh = c9
		goto c
	}
	Fn2144(m, q)
	a = m.M
	bf = c7
	bg = c8
	aJ = cu
	bh = c9
	goto c
v:
	c6 = b + 264
	it = *(*int32)(unsafe.Add(a, uint32(c6)+40))
	sf = *(*int32)(unsafe.Add(a, uint32(it)))
	if 1073741823 < sf {
		goto ay
	}
	sg = sf + -1
	*(*int32)(unsafe.Add(a, uint32(it))) = sg
	if sg != 0 {
		goto ay
	}
	Fn2144(m, it)
	a = m.M
ay:
	sh = *(*int32)(unsafe.Add(a, uint32(c6)))
	if sh == -2 {
		goto w
	}
	if sh != -1 {
		goto dv
	}
	iu = *(*int32)(unsafe.Add(a, uint32(c6)+8))
	iv = *(*int32)(unsafe.Add(a, uint32(c6)+4))
	si = *(*int32)(unsafe.Add(a, uint32(iv)))
	if 1073741823 < si {
		goto az
	}
	sj = si + -1
	*(*int32)(unsafe.Add(a, uint32(iv))) = sj
	if sj != 0 {
		goto az
	}
	Fn2144(m, iv)
	a = m.M
az:
	sk = *(*int32)(unsafe.Add(a, uint32(iu)))
	if 1073741823 < sk {
		goto w
	}
	sl = sk + -1
	*(*int32)(unsafe.Add(a, uint32(iu))) = sl
	if sl != 0 {
		goto w
	}
	Fn2144(m, iu)
	a = m.M
dw:
	c7 = e7
	c8 = e8
	cu = df
	c9 = e9
	goto aa
dx:
	Fn8570(m, eA)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dy:
	Df = *(*int32)(unsafe.Add(a, uint32(hC)+8))
	Dg = 0
	eE = *(*int32)(unsafe.Add(a, _consts[0]))
	eF = *(*int32)(unsafe.Add(a, uint32(eE)+uint32(_consts[1])))
	if eF == Dg {
		goto dz
	}
	Dh = *(*int32)(unsafe.Add(a, uint32(eF)))
	*(*int32)(unsafe.Add(a, uint32(eE)+uint32(_consts[1]))) = Dh
	Di = *(*int32)(unsafe.Add(a, uint32(eE)+uint32(_consts[2])))
	*(*int32)(unsafe.Add(a, uint32(eE)+uint32(_consts[2]))) = Di + -1
	Fn2197(m, eF)
	a = m.M
	a7 = eF
dA:
	pT = 0
	pU = *(*int32)(unsafe.Add(a, _consts[0]))
	pV = *(*int32)(unsafe.Add(a, uint32(pU+3836)))
	pW = pV + 4
	pX = *(*int32)(unsafe.Add(a, uint32(pW)))
	hF = a7 + -8
	*(*int32)(unsafe.Add(a, uint32(pX))) = hF
	pY = a7 + -4
	Dj = *(*int32)(unsafe.Add(a, uint32(pY)))
	*(*int32)(unsafe.Add(a, uint32(pY))) = pX | Dj&3
	*(*int32)(unsafe.Add(a, uint32(a7+28))) = pT
	*(*int32)(unsafe.Add(a, uint32(a7+24))) = 20193444
	*(*int64)(unsafe.Add(a, uint32(a7+16))) = 0
	*(*int32)(unsafe.Add(a, uint32(a7+8))) = pT
	pZ = pU + 3824
	Dk = *(*int32)(unsafe.Add(a, uint32(pZ)))
	*(*int32)(unsafe.Add(a, uint32(pZ))) = Dk + 1
	*(*int32)(unsafe.Add(a, uint32(hF))) = pV
	*(*int32)(unsafe.Add(a, uint32(pW))) = hF
	q = a7
dB:
	if q == 0 {
		goto dC
	}
	hG = b + 92
	cW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cW
	*(*int64)(unsafe.Add(a, uint32(b)+116)) = 34359738368
	p0 = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+37)))
	p1 = 8
	*(*int32)(unsafe.Add(a, uint32(b)+612)) = b + p1
	*(*int32)(unsafe.Add(a, uint32(b)+608)) = Df
	*(*int32)(unsafe.Add(a, uint32(b)+604)) = cW
	*(*int32)(unsafe.Add(a, uint32(b)+600)) = hC
	Fn10351(m, b+200, b+600)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(b)+260)) = uint8(p0)
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = cW
	i8 = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = i8
	i9 = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = i9
	v7 = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = v7
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = i8
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = i9
	v8 = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = v8
	v9 = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = v9
	wa = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = wa
	wb = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = wb
	wc = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = wc
	hH = b + 424 | 4
	p2 = b + 484
	hI = b + 284
	a8 = b + 656
	bS = fz
	Q = p1
	R = cW
	ak = cW
p:
	Fn10351(m, b+600, b+304)
	a = m.M
	wd = *(*int64)(unsafe.Add(a, uint32(hI)+8))
	we = *(*int64)(unsafe.Add(a, uint32(hI)))
	wf = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = wf
	Dl = *(*int32)(unsafe.Add(a, uint32(hI)+16))
	wg = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = wg
	ja = *(*int64)(unsafe.Add(a, uint32(b)+276))
	wh = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = wh
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = we
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = wd
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = Dl
	e = *(*int32)(unsafe.Add(a, uint32(b)+268))
	hJ = *(*int32)(unsafe.Add(a, uint32(b)+264))
	wi = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = wi
	w = *(*int32)(unsafe.Add(a, uint32(b)+272))
	wj = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = wj
	if hJ == -2 {
		goto dD
	}
	Dm = *(*int32)(unsafe.Add(a, uint32(b)+544))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = Dm
	wk = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = wk
	wl = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = wl
	Dn = 0
	*(*uint8)(unsafe.Add(a, uint32(l3)+37)) = uint8(Dn)
	Do = *(*int32)(unsafe.Add(a, uint32(b)+320))
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = Do + 1
	if hJ == -1 {
		goto dE
	}
	Dp = *(*int32)(unsafe.Add(a, uint32(b)+144))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Dp
	wm = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = wm
	wn = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = wn
	e7 = hJ
	e8 = e
	df = ja
	e9 = w
	goto v
aA:
	Dd = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = Dd
	v5 = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = v5
	v6 = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = v6
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = pK
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = pL
	*(*int32)(unsafe.Add(a, uint32(l0))) = pM
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = i7<<32 | base.I64_extend_i32_u(pN)
	De = *(*int32)(unsafe.Add(a, uint32(b)))
	if uint32(De) < 2 {
		goto a
	}
	hE = *(*int32)(unsafe.Add(a, uint32(b)+8))
	pO = *(*int32)(unsafe.Add(a, uint32(hE)))
	if 1073741823 < pO {
		goto aB
	}
	pP = pO + -1
	*(*int32)(unsafe.Add(a, uint32(hE))) = pP
	if pP != 0 {
		goto aB
	}
	Fn2144(m, hE)
	a = m.M
aB:
	eD = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if eD == 0 {
		goto a
	}
	pQ = *(*int32)(unsafe.Add(a, uint32(eD)))
	if 1073741823 < pQ {
		goto a
	}
	pR = pQ + -1
	*(*int32)(unsafe.Add(a, uint32(eD))) = pR
	if pR != 0 {
		goto a
	}
	Fn2144(m, eD)
	a = m.M
	goto a
cn:
	CY = *(*int32)(unsafe.Add(a, uint32(b)+8))
	hC = Fn2185(m, CY)
	a = m.M
	if hC != 0 {
		goto dy
	}
	CZ = 0
	C0 = *(*int32)(unsafe.Add(a, _consts[25]))
	pC = C0 + 88
	eA = *(*int32)(unsafe.Add(a, uint32(pC)))
	*(*int32)(unsafe.Add(a, uint32(pC))) = CZ
	if eA == 0 {
		goto dF
	}
	pD = *(*int32)(unsafe.Add(a, uint32(eA)+4))
	C1 = *(*int32)(unsafe.Add(a, _consts[23]))
	if C1 == 2 {
		goto dG
	}
	C2 = 0
	C3 = m.G0
	cm = C3 - 16
	m.G0 = cm
	pE = *(*int32)(unsafe.Add(a, _consts[21]))
	*(*int32)(unsafe.Add(a, _consts[21])) = C2
	pF = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cm)+12)) = pF
	*(*int32)(unsafe.Add(a, uint32(cm)+8)) = pE
	*(*int32)(unsafe.Add(a, uint32(cm)+4)) = b + 719
	C4 = *(*int32)(unsafe.Add(a, _consts[23]))
	if C4 != 2 {
		goto dH
	}
	Fn4273(m, pF)
	a = m.M
	C5 = 0
	*(*int32)(unsafe.Add(a, _consts[21])) = pE
	C6 = int32(*(*uint8)(unsafe.Add(a, _consts[22])))
	if C6 == C5 {
		goto aC
	}
	Fn8563(m)
	a = m.M
aC:
	m.G0 = cm + 16
dG:
	C7 = *(*int32)(unsafe.Add(a, _consts[24]))
	if pD == C7 {
		goto dx
	}
	eB = b + 680
	pG = 0
	C8 = m.G0
	pH = 48
	v = C8 - pH
	m.G0 = v
	*(*int32)(unsafe.Add(a, uint32(v)+32)) = eA
	*(*int64)(unsafe.Add(a, uint32(v)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(v)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(v)+8)) = uint8(pG)
	*(*uint8)(unsafe.Add(a, uint32(v)+36)) = uint8(pG)
	C9 = 1
	*(*uint8)(unsafe.Add(a, uint32(v)+47)) = uint8(C9)
	Fn11411(m, v+36, v+47)
	a = m.M
	vY = *(*int64)(unsafe.Add(a, uint32(v)+32))
	*(*int64)(unsafe.Add(a, uint32(eB)+24)) = vY
	vZ = *(*int64)(unsafe.Add(a, uint32(v)+24))
	*(*int64)(unsafe.Add(a, uint32(eB)+16)) = vZ
	v0 = *(*int64)(unsafe.Add(a, uint32(v)+16))
	*(*int64)(unsafe.Add(a, uint32(eB)+8)) = v0
	v1 = *(*int64)(unsafe.Add(a, uint32(v)+8))
	*(*int64)(unsafe.Add(a, uint32(eB))) = v1
	m.G0 = v + pH
	pJ = pD
dI:
	hD = b + 692
	v2 = *(*int64)(unsafe.Add(a, uint32(hD)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = v2
	v3 = *(*int64)(unsafe.Add(a, uint32(hD)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = v3
	Da = *(*int32)(unsafe.Add(a, uint32(hD)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Da
	v4 = int64(*(*uint32)(unsafe.Add(a, uint32(b)+688)))
	Db = *(*int32)(unsafe.Add(a, uint32(b)+684))
	Dc = *(*int32)(unsafe.Add(a, uint32(b)+680))
	pK = Dc
	pL = pJ
	pM = 1
	i7 = v4
	pN = Db
	goto aA
cm:
	aU = b + 600
	mV = *(*int32)(unsafe.Add(a, uint32(b)+4))
	AJ = m.G0
	L = AJ - 64
	m.G0 = L
	dZ = *(*int32)(unsafe.Add(a, uint32(mV)))
	aV = Fn584(m, dZ)
	a = m.M
	if aV != 0 {
		goto dJ
	}
	d0 = Fn4125(m)
	a = m.M
	if d0 == 0 {
		goto dK
	}
	AK = *(*int32)(unsafe.Add(a, uint32(d0)+4))
	AL = *(*int32)(unsafe.Add(a, _consts[23]))
	if AL == 2 {
		goto dL
	}
	Fn8564(m, L+63)
	a = m.M
dL:
	AM = *(*int32)(unsafe.Add(a, _consts[24]))
	if AK == AM {
		goto dM
	}
	Fn8565(m, L+16, d0)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(L)+8)) = 1
dN:
	Fn10400(m, L+48, L+16)
	a = m.M
	aA = Fn12722(m, 72)
	a = m.M
	if aA == 0 {
		goto dO
	}
	mW = *(*int32)(unsafe.Add(a, uint32(dZ)))
	if 1073741823 < mW {
		goto dP
	}
	*(*int32)(unsafe.Add(a, uint32(dZ))) = mW + 1
dP:
	*(*int32)(unsafe.Add(a, uint32(aA)+16)) = -2147483608
	*(*int32)(unsafe.Add(a, uint32(aA)+4)) = dZ
	mX = -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = mX
	uU = *(*int64)(unsafe.Add(a, uint32(L)+48))
	*(*int64)(unsafe.Add(a, uint32(aA)+20)) = uU
	AN = *(*int32)(unsafe.Add(a, uint32(L)+56))
	*(*int32)(unsafe.Add(a, uint32(aA)+28)) = AN
	*(*int32)(unsafe.Add(a, uint32(aA)+56)) = mX
	*(*int32)(unsafe.Add(a, uint32(aA)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(aU)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(aU)+8)) = aA
	*(*int64)(unsafe.Add(a, uint32(aU))) = 4294967296
dQ:
	m.G0 = L + 64
	fr = *(*int64)(unsafe.Add(a, uint32(b)+612))
	mY = *(*int32)(unsafe.Add(a, uint32(b)+608))
	mZ = *(*int32)(unsafe.Add(a, uint32(b)+604))
	gK = *(*int32)(unsafe.Add(a, uint32(b)+600))
	if gK == -1 {
		goto dR
	}
	AP = *(*int32)(unsafe.Add(a, uint32(b)+636))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = AP
	uV = *(*int64)(unsafe.Add(a, uint32(b)+628))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = uV
	uW = *(*int64)(unsafe.Add(a, uint32(b)+620))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = uW
	pK = mY
	pL = mZ
	pM = gK
	i7 = int64(uint64(fr) >> 32)
	pN = base.I32_wrap_i64(fr)
	goto aA
cs:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cp:
	kg = Fn4220(m, 20190240)
	a = m.M
	if kg != 0 {
		aK = kg
		goto cq
	}
	Fn1777(m, 20193444)
	a = m.M
	o = 0
	goto cr
cu:
	Fn8594(m, 19590479, 81, 19590520)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ct:
	Fn8594(m, 19590536, 81, 19590576)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cv:
	fK = -1
	yH = *(*int32)(unsafe.Add(a, uint32(n)+20))
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = yH + fK
	du = *(*int32)(unsafe.Add(a, uint32(n)+24))
	ks = *(*int32)(unsafe.Add(a, uint32(du)))
	if 1073741823 < ks {
		goto dS
	}
	*(*int32)(unsafe.Add(a, uint32(du))) = ks + 1
dS:
	dv = *(*int32)(unsafe.Add(a, uint32(n)+28))
	kt = *(*int32)(unsafe.Add(a, uint32(dv)))
	if 1073741823 < kt {
		fL = dv
		fM = fK
		fN = du
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(dv))) = kt + 1
	fL = dv
	fM = fK
	fN = du
	goto ap
cx:
	*(*int32)(unsafe.Add(a, uint32(k)+48)) = -1
	Fn8594(m, 19590479, 81, 19590520)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cw:
	*(*int32)(unsafe.Add(a, uint32(k)+48)) = -1
	Fn8594(m, 19590536, 81, 19590576)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cy:
	fR = -1
	yM = *(*int32)(unsafe.Add(a, uint32(k)+52))
	*(*int32)(unsafe.Add(a, uint32(k)+52)) = yM + fR
	dw = *(*int32)(unsafe.Add(a, uint32(l)+40))
	kz = *(*int32)(unsafe.Add(a, uint32(dw)))
	if 1073741823 < kz {
		goto dT
	}
	*(*int32)(unsafe.Add(a, uint32(dw))) = kz + 1
dT:
	dx = *(*int32)(unsafe.Add(a, uint32(l)+44))
	kA = *(*int32)(unsafe.Add(a, uint32(dx)))
	if 1073741823 < kA {
		fS = dx
		fT = fR
		fU = dw
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(dx))) = kA + 1
	fS = dx
	fT = fR
	fU = dw
	goto aq
cz:
	kE = -2
	goto cA
aD:
	Fn2144(m, c)
	a = m.M
	bm = mQ
	I = mR
	J = mS
	aw = mT
	Y = mU
	goto o
d:
	mM = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < mM {
		goto aE
	}
	mN = mM + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = mN
	if mN != 0 {
		goto aE
	}
	Fn2144(m, t)
	a = m.M
aE:
	mO = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < mO {
		fb = ab
		fc = ac
		dg = T
		fd = ad
		goto U
	}
	mP = mO + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = mP
	if mP != 0 {
		fb = ab
		fc = ac
		dg = T
		fd = ad
		goto U
	}
	Fn2144(m, c)
	a = m.M
	fb = ab
	fc = ac
	dg = T
	fd = ad
	goto U
i:
	mI = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < mI {
		goto aF
	}
	mJ = mI + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = mJ
	if mJ != 0 {
		goto aF
	}
	Fn2144(m, t)
	a = m.M
aF:
	mK = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < mK {
		bm = aP
		I = aQ
		J = aR
		aw = aS
		Y = aT
		goto o
	}
	mL = mK + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = mL
	if mL != 0 {
		bm = aP
		I = aQ
		J = aR
		aw = aS
		Y = aT
		goto o
	}
	mQ = aP
	mR = aQ
	mS = aR
	mT = aS
	mU = aT
	goto aD
aG:
	switch bt {
	case 0:
		goto dU
	default:
	case 2:
		goto dV
	}
	uS = *(*int64)(unsafe.Add(a, uint32(b)+444))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = uS
	uT = *(*int64)(unsafe.Add(a, uint32(b)+452))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = uT
	AE = *(*int32)(unsafe.Add(a, uint32(b)+460))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = AE
	cq = *(*int64)(unsafe.Add(a, uint32(b)+436))
	cG = *(*int32)(unsafe.Add(a, uint32(b)+432))
	cH = *(*int32)(unsafe.Add(a, uint32(b)+428))
	if h == 0 {
		ab = bt
		ac = cH
		T = cq
		ad = cG
		goto d
	}
	AF = 0
	AG = *(*int32)(unsafe.Add(a, _consts[21]))
	if AF < AG {
		goto dW
	}
	Fn8601(m, h)
	a = m.M
	ab = bt
	ac = cH
	T = cq
	ad = cG
	goto d
aH:
	aN = *(*int32)(unsafe.Add(a, uint32(b)+428))
	if h == 0 {
		goto dX
	}
	cE = b + 600
	z4 = m.G0
	cj = z4 - 48
	m.G0 = cj
	z5 = Fn1807(m, o, h, aN)
	a = m.M
	if -1 < z5 {
		i1 = 0
		goto dY
	}
	dQ = Fn4125(m)
	a = m.M
	if dQ == 0 {
		goto dZ
	}
	z6 = *(*int32)(unsafe.Add(a, uint32(dQ)+4))
	z7 = *(*int32)(unsafe.Add(a, _consts[23]))
	if z7 == 2 {
		goto d0
	}
	Fn8564(m, cj+47)
	a = m.M
d0:
	z8 = *(*int32)(unsafe.Add(a, _consts[24]))
	if z6 == z8 {
		goto d1
	}
	Fn8565(m, cj+8, dQ)
	a = m.M
d2:
	dR = cj + 8
	uH = *(*int64)(unsafe.Add(a, uint32(dR)+24))
	*(*int64)(unsafe.Add(a, uint32(cE)+32)) = uH
	uI = *(*int64)(unsafe.Add(a, uint32(dR)+16))
	*(*int64)(unsafe.Add(a, uint32(cE)+24)) = uI
	uJ = *(*int64)(unsafe.Add(a, uint32(dR)+8))
	*(*int64)(unsafe.Add(a, uint32(cE)+16)) = uJ
	uK = *(*int64)(unsafe.Add(a, uint32(dR)))
	*(*int64)(unsafe.Add(a, uint32(cE)+8)) = uK
	i1 = 1
dY:
	*(*int64)(unsafe.Add(a, uint32(cE))) = i1
	lZ = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < lZ {
		goto aI
	}
	l4 = lZ + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = l4
	if l4 != 0 {
		goto aI
	}
	Fn2144(m, aN)
	a = m.M
aI:
	l5 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < l5 {
		goto aJ
	}
	l6 = l5 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = l6
	if l6 != 0 {
		goto aJ
	}
	Fn2144(m, h)
	a = m.M
aJ:
	m.G0 = cj + 48
	z9 = *(*int32)(unsafe.Add(a, uint32(b)+600))
	if z9 == 0 {
		goto d3
	}
	uL = *(*int64)(unsafe.Add(a, uint32(b)+620))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = uL
	uM = *(*int64)(unsafe.Add(a, uint32(b)+628))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = uM
	Aa = *(*int32)(unsafe.Add(a, uint32(b)+636))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Aa
	uN = *(*int64)(unsafe.Add(a, uint32(b)+612))
	Ab = *(*int32)(unsafe.Add(a, uint32(b)+608))
	ab = 1
	ac = az
	T = uN
	ad = Ab
	goto d
d4:
	Fn10267(m, b+424, ce, b+116, l3)
	a = m.M
	lX = 0
	lY = *(*int32)(unsafe.Add(a, uint32(b)+424))
	if lY != -1 {
		bt = lY
		gw = lX
		goto aG
	}
	dP = lX
	goto aH
aK:
	gs = *(*int32)(unsafe.Add(a, uint32(b)+152))
	fq = base.I64_extend_i32_u(lU)
	gt = 0
	lV = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < lV {
		aq = gt
		ar = gs
		W = fq
		as = dO
		goto b
	}
	lW = lV + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = lW
	if lW != 0 {
		aq = gt
		ar = gs
		W = fq
		as = dO
		goto b
	}
	Fn2144(m, o)
	a = m.M
	aq = gt
	ar = gs
	W = fq
	as = dO
	goto b
aL:
	az = yT & 1
	if az != 0 {
		goto d5
	}
	lF = 0
d6:
	*(*uint8)(unsafe.Add(a, uint32(l3)+37)) = uint8(lF)
	if fB&1 != 0 {
		goto d7
	}
	Fn10267(m, b+424, ce, b+116, l3)
	a = m.M
	lG = *(*int32)(unsafe.Add(a, uint32(b)+424))
	if lG == -1 {
		dP = gn
		goto aH
	}
	bt = lG
	gw = gn
	goto aG
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = gl
	dM = b + 128
	lz = *(*int32)(unsafe.Add(a, uint32(dM)+12))
	gm = *(*int32)(unsafe.Add(a, uint32(dM)+4))
	zV = base.I32_div_u_s(lz-gm, int32(72))
	if lz == gm {
		goto d8
	}
	bs = gm
	lA = zV
d9:
	Fn9357(m, bs+16)
	a = m.M
	lB = bs + 56
	zW = *(*int32)(unsafe.Add(a, uint32(lB)))
	if zW == -1 {
		goto ea
	}
	Fn9358(m, lB)
	a = m.M
ea:
	zX = *(*int32)(unsafe.Add(a, uint32(bs)))
	if zX != -1 {
		goto eb
	}
	dN = *(*int32)(unsafe.Add(a, uint32(bs+4)))
	zY = 0
	zZ = *(*int32)(unsafe.Add(a, _consts[21]))
	if zY < zZ {
		goto ec
	}
	Fn8601(m, dN)
	a = m.M
x:
	lE = lA + -1
	if lE != 0 {
		bs = bs + 72
		lA = lE
		goto d9
	}
d8:
	z0 = *(*int32)(unsafe.Add(a, uint32(dM)+8))
	if z0 == 0 {
		goto ed
	}
	z1 = *(*int32)(unsafe.Add(a, uint32(dM)))
	Fn12725(m, z1)
	a = m.M
ed:
	ay = gh
	D = gi
	ci = gj
	gn = gk
	h = 0
	goto aL
ee:
	gh = fW
	gi = kJ
	gj = fX
	gk = dA
	gl = K + 72
	goto ab
aM:
	lj = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < lj {
		goto aN
	}
	lk = lj + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = lk
	if lk != 0 {
		goto aN
	}
	Fn2144(m, o)
	a = m.M
aN:
	if dG != 0 {
		goto ef
	}
	zK = *(*int32)(unsafe.Add(a, uint32(fI)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = zK
	uF = *(*int64)(unsafe.Add(a, uint32(fI)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = uF
	uG = *(*int64)(unsafe.Add(a, uint32(fI)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = uG
	gf = b + 152
	ll = *(*int32)(unsafe.Add(a, uint32(gf)+4))
	lm = *(*int32)(unsafe.Add(a, uint32(gf)+8))
	if lm == 0 {
		goto eg
	}
	ln = lm
	bq = ll
eh:
	Fn9357(m, bq+16)
	a = m.M
	lo = bq + 56
	zL = *(*int32)(unsafe.Add(a, uint32(lo)))
	if zL == -1 {
		goto ei
	}
	Fn9358(m, lo)
	a = m.M
ei:
	zM = *(*int32)(unsafe.Add(a, uint32(bq)))
	if zM != -1 {
		goto ej
	}
	dK = *(*int32)(unsafe.Add(a, uint32(bq+4)))
	zN = 0
	zO = *(*int32)(unsafe.Add(a, _consts[21]))
	if zN < zO {
		goto ek
	}
	Fn8601(m, dK)
	a = m.M
y:
	lr = ln + -1
	if lr != 0 {
		ln = lr
		bq = bq + 72
		goto eh
	}
eg:
	zP = *(*int32)(unsafe.Add(a, uint32(gf)))
	if zP == 0 {
		goto el
	}
	Fn12725(m, ll)
	a = m.M
el:
	aq = 1
	ar = dG
	W = fp
	as = ge
	goto b
aO:
	uE = *(*int64)(unsafe.Add(a, uint32(b)+500))
	zJ = *(*int32)(unsafe.Add(a, uint32(b)+496))
	fp = uE
	ge = zJ
	goto aM
em:
	uA = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = uA
	uB = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = uB
	uC = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = uC
	uD = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = uD
	goto aO
en:
	Fn11121(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
eo:
	Fn8571(m, 1, 7)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ep:
	Fn8571(m, 8, 48)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
eq:
	Fn8571(m, 8, 48)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
er:
	Fn8571(m, 1, 5)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
es:
	Fn9637(m, b+384)
	a = m.M
	aP = bm
	aQ = I
	aR = J
	aS = aw
	aT = Y
	goto i
et:
	ux = *(*int64)(unsafe.Add(a, uint32(b)+404))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ux
	uy = *(*int64)(unsafe.Add(a, uint32(b)+412))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = uy
	zG = *(*int32)(unsafe.Add(a, uint32(b)+420))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = zG
	uz = *(*int64)(unsafe.Add(a, uint32(b)+396))
	zH = *(*int32)(unsafe.Add(a, uint32(b)+392))
	zI = *(*int32)(unsafe.Add(a, uint32(b)+388))
	ab = kF
	ac = zI
	T = uz
	ad = zH
	goto d
cB:
	cC = b + 264
	f8 = *(*int32)(unsafe.Add(a, uint32(cC)+40))
	k0 = *(*int32)(unsafe.Add(a, uint32(f8)))
	if 1073741823 < k0 {
		goto aP
	}
	k1 = k0 + -1
	*(*int32)(unsafe.Add(a, uint32(f8))) = k1
	if k1 != 0 {
		goto aP
	}
	Fn2144(m, f8)
	a = m.M
aP:
	k2 = *(*int32)(unsafe.Add(a, uint32(cC)))
	if k2 == -2 {
		goto z
	}
	if k2 != -1 {
		goto eu
	}
	f9 = *(*int32)(unsafe.Add(a, uint32(cC)+8))
	ga = *(*int32)(unsafe.Add(a, uint32(cC)+4))
	k3 = *(*int32)(unsafe.Add(a, uint32(ga)))
	if 1073741823 < k3 {
		goto aQ
	}
	k4 = k3 + -1
	*(*int32)(unsafe.Add(a, uint32(ga))) = k4
	if k4 != 0 {
		goto aQ
	}
	Fn2144(m, ga)
	a = m.M
aQ:
	k5 = *(*int32)(unsafe.Add(a, uint32(f9)))
	if 1073741823 < k5 {
		goto z
	}
	k6 = k5 + -1
	*(*int32)(unsafe.Add(a, uint32(f9))) = k6
	if k6 != 0 {
		goto z
	}
	Fn2144(m, f9)
	a = m.M
ev:
	if J != 0 {
		dO = I
		lU = J
		goto aK
	}
	if fD == 0 {
		k7 = bm
		goto ew
	}
	gb = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if uint32(gb) < uint32(cg) {
		goto ex
	}
	k7 = gb
ew:
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = 7
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = 19580388
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = 11
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = 19582823
	zl = *(*int32)(unsafe.Add(a, _consts[43]))
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = b + 424
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = b + 264
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = b + 719
	if zl != 2 {
		goto ey
	}
	lf = 20539416
ez:
	zv = *(*int32)(unsafe.Add(a, uint32(lf)))
	dG = Fn862(m, zv, o)
	a = m.M
	if dG == 0 {
		goto eA
	}
	fp = iW
	ge = I
	goto aM
cC:
	yT = int32(*(*uint8)(unsafe.Add(a, uint32(b)+332)))
	*(*int32)(unsafe.Add(a, uint32(b)+380)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = t
	Fn10267(m, b+384, fA, b+380, l3)
	a = m.M
	kF = *(*int32)(unsafe.Add(a, uint32(b)+384))
	switch kF + 1 {
	case 0:
	case 1:
		goto eB
	default:
		goto et
	case 3:
		goto es
	}
	zk = *(*int32)(unsafe.Add(a, uint32(b)+388))
	ay = I
	D = J
	ci = aw
	gn = Y
	h = zk
	goto aL
eB:
	kG = *(*int32)(unsafe.Add(a, uint32(b)+396))
	dy = *(*int32)(unsafe.Add(a, uint32(b)+392))
	yU = *(*int32)(unsafe.Add(a, uint32(b)+388))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = yU
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = dy
	kH = kG * 72
	kI = dy + kH
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = kI
	if kG == 0 {
		gh = I
		gi = J
		gj = aw
		gk = Y
		gl = dy
		goto ab
	}
	dz = 0
	fW = I
	kJ = J
	fX = aw
	dA = Y
eC:
	K = dy + dz
	dB = *(*int32)(unsafe.Add(a, uint32(K+56)))
	if dB == -2 {
		goto ee
	}
	uc = *(*int64)(unsafe.Add(a, uint32(K+60)))
	*(*int64)(unsafe.Add(a, uint32(ku))) = uc
	yV = *(*int32)(unsafe.Add(a, uint32(K+68)))
	*(*int32)(unsafe.Add(a, uint32(ku)+8)) = yV
	*(*int32)(unsafe.Add(a, uint32(b)+480)) = dB
	ud = *(*int64)(unsafe.Add(a, uint32(K)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = ud
	ue = *(*int64)(unsafe.Add(a, uint32(K)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = ue
	uf = *(*int64)(unsafe.Add(a, uint32(K)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = uf
	ug = *(*int64)(unsafe.Add(a, uint32(K)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = ug
	uh = *(*int64)(unsafe.Add(a, uint32(K)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = uh
	ui = *(*int64)(unsafe.Add(a, uint32(K)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = ui
	uj = *(*int64)(unsafe.Add(a, uint32(K)))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = uj
	cz = Fn12723(m, 5)
	a = m.M
	if cz == 0 {
		goto er
	}
	yW = 0
	yX = int32(*(*uint8)(unsafe.Add(a, _consts[53])))
	*(*uint8)(unsafe.Add(a, uint32(cz)+4)) = uint8(yX)
	yY = *(*int32)(unsafe.Add(a, _consts[54]))
	*(*int32)(unsafe.Add(a, uint32(cz))) = yY
	if dB == -1 {
		goto eD
	}
	fY = *(*int32)(unsafe.Add(a, uint32(b)+488))
	if fY != dB {
		goto aR
	}
	dC = b + 480
	yZ = m.G0
	bn = yZ - 16
	m.G0 = bn
	fZ = 4
	kK = *(*int32)(unsafe.Add(a, uint32(dC)))
	y0 = *(*int32)(unsafe.Add(a, uint32(dC)+4))
	kL = kK << 1
	if uint32(fZ) < uint32(kL) {
		goto eE
	}
	f0 = fZ
eF:
	Fn8635(m, bn+fZ, kK, y0, f0, 8, 16)
	a = m.M
	y1 = *(*int32)(unsafe.Add(a, uint32(bn)+4))
	if y1 != 1 {
		goto eG
	}
	y2 = *(*int32)(unsafe.Add(a, uint32(bn)+8))
	y3 = *(*int32)(unsafe.Add(a, uint32(bn)+12))
	Fn8633(m, y2, y3)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
eH:
	gh = f7
	gi = cB
	gj = dF
	gk = cB
	gl = kI
	goto ab
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = kM
	base.MemoryCopy(m, b+600, b+424, int32(72))
	kN = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < kN {
		goto eI
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = kN + 1
eI:
	Fn9690(m, b+528, c)
	a = m.M
	kO = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < kO {
		goto aT
	}
	kP = kO + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = kP
	if kP != 0 {
		goto aT
	}
	Fn2144(m, c)
	a = m.M
aT:
	kQ = *(*int32)(unsafe.Add(a, uint32(b)+656))
	if kQ == -1 {
		goto eJ
	}
	f2 = *(*int32)(unsafe.Add(a, uint32(b)+664))
	if f2 != kQ {
		goto aU
	}
	y6 = m.G0
	bo = y6 - 16
	m.G0 = bo
	f3 = 4
	kR = *(*int32)(unsafe.Add(a, uint32(aL)))
	y7 = *(*int32)(unsafe.Add(a, uint32(aL)+4))
	kS = kR << 1
	if uint32(f3) < uint32(kS) {
		goto eK
	}
	f4 = f3
eL:
	Fn8635(m, bo+f3, kR, y7, f4, 8, 16)
	a = m.M
	y8 = *(*int32)(unsafe.Add(a, uint32(bo)+4))
	if y8 != 1 {
		goto eM
	}
	y9 = *(*int32)(unsafe.Add(a, uint32(bo)+8))
	za = *(*int32)(unsafe.Add(a, uint32(bo)+12))
	Fn8633(m, y9, za)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
eD:
	cA = Fn12723(m, 48)
	a = m.M
	if cA == 0 {
		goto eq
	}
	*(*int32)(unsafe.Add(a, uint32(cA)+12)) = 5
	*(*int32)(unsafe.Add(a, uint32(cA)+8)) = cz
	*(*int64)(unsafe.Add(a, uint32(cA))) = 21474836480
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = cA
	*(*int32)(unsafe.Add(a, uint32(b)+480)) = 3
	kM = 1
	goto aS
aR:
	y5 = *(*int32)(unsafe.Add(a, uint32(b)+484))
	f1 = y5 + fY<<4
	*(*int32)(unsafe.Add(a, uint32(f1)+12)) = 5
	*(*int32)(unsafe.Add(a, uint32(f1)+8)) = cz
	*(*int64)(unsafe.Add(a, uint32(f1))) = 21474836480
	kM = fY + 1
	goto aS
eE:
	f0 = kL
	goto eF
eG:
	y4 = *(*int32)(unsafe.Add(a, uint32(bn)+8))
	*(*int32)(unsafe.Add(a, uint32(dC))) = f0
	*(*int32)(unsafe.Add(a, uint32(dC)+4)) = y4
	m.G0 = bn + 16
	goto aR
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+664)) = kU
	base.MemoryCopy(m, b+528, b+600, int32(72))
	zd = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if dA != zd {
		f7 = fW
		dF = fX
		goto aW
	}
	dE = b + 152
	ze = m.G0
	bp = ze - 16
	m.G0 = bp
	f5 = 4
	kV = *(*int32)(unsafe.Add(a, uint32(dE)))
	zf = *(*int32)(unsafe.Add(a, uint32(dE)+4))
	kW = kV << 1
	if uint32(f5) < uint32(kW) {
		goto eN
	}
	f6 = f5
eO:
	Fn8635(m, bp+f5, kV, zf, f6, 8, 72)
	a = m.M
	zg = *(*int32)(unsafe.Add(a, uint32(bp)+4))
	if zg != 1 {
		goto eP
	}
	zh = *(*int32)(unsafe.Add(a, uint32(bp)+8))
	zi = *(*int32)(unsafe.Add(a, uint32(bp)+12))
	Fn8633(m, zh, zi)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
eJ:
	dD = Fn12723(m, 48)
	a = m.M
	if dD == 0 {
		goto ep
	}
	um = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(dD)+8)) = um
	un = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(dD))) = un
	*(*int32)(unsafe.Add(a, uint32(b)+660)) = dD
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = 3
	kU = 1
	goto aV
aU:
	zc = *(*int32)(unsafe.Add(a, uint32(b)+660))
	kT = zc + f2<<4
	uk = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(kT))) = uk
	ul = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(kT)+8)) = ul
	kU = f2 + 1
	goto aV
eK:
	f4 = kS
	goto eL
eM:
	zb = *(*int32)(unsafe.Add(a, uint32(bo)+8))
	*(*int32)(unsafe.Add(a, uint32(aL))) = f4
	*(*int32)(unsafe.Add(a, uint32(aL)+4)) = zb
	m.G0 = bo + 16
	goto aU
aW:
	kY = 72
	base.MemoryCopy(m, dF+Y*72+dz, b+528, kY)
	cB = dA + 1
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = cB
	kZ = dz + kY
	if kH != kZ {
		dz = kZ
		fW = f7
		kJ = cB
		fX = dF
		dA = cB
		goto eC
	}
	goto eH
eQ:
	kX = *(*int32)(unsafe.Add(a, uint32(b)+156))
	f7 = kX
	dF = kX
	goto aW
eN:
	f6 = kW
	goto eO
eP:
	zj = *(*int32)(unsafe.Add(a, uint32(bp)+8))
	*(*int32)(unsafe.Add(a, uint32(dE))) = f6
	*(*int32)(unsafe.Add(a, uint32(dE)+4)) = zj
	m.G0 = bp + 16
	goto eQ
z:
	goto ev
eu:
	Fn9637(m, cC)
	a = m.M
	goto z
eR:
	uu = *(*int64)(unsafe.Add(a, uint32(b)+620))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = uu
	uv = *(*int64)(unsafe.Add(a, uint32(b)+628))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = uv
	zE = *(*int32)(unsafe.Add(a, uint32(b)+636))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = zE
	uw = *(*int64)(unsafe.Add(a, uint32(b)+612))
	zF = *(*int32)(unsafe.Add(a, uint32(b)+608))
	db = 1
	dc = k7
	cv = uw
	dd = zF
	goto at
eA:
	zz = m.G0
	gd = zz - 16
	m.G0 = gd
	dI = Fn4125(m)
	a = m.M
	if dI == 0 {
		i0 = 0
		goto eS
	}
	zA = *(*int32)(unsafe.Add(a, uint32(dI)+4))
	zB = *(*int32)(unsafe.Add(a, _consts[23]))
	if zB == 2 {
		goto eT
	}
	Fn8564(m, gd+15)
	a = m.M
eT:
	zC = *(*int32)(unsafe.Add(a, _consts[24]))
	if zA == zC {
		goto eU
	}
	Fn8565(m, b+608, dI)
	a = m.M
	i0 = 1
eS:
	*(*int64)(unsafe.Add(a, uint32(b+600))) = i0
	m.G0 = gd + 16
	zD = *(*int32)(unsafe.Add(a, uint32(b)+600))
	if zD != 0 {
		goto em
	}
	ch = b + 496
	dJ = Fn12722(m, 8)
	a = m.M
	if dJ != 0 {
		goto eV
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ex:
	dH = Fn12723(m, 7)
	a = m.M
	if dH == 0 {
		goto eo
	}
	zw = 0
	zx = *(*int32)(unsafe.Add(a, _consts[55]))
	*(*int32)(unsafe.Add(a, uint32(dH)+3)) = zx
	zy = *(*int32)(unsafe.Add(a, _consts[56]))
	*(*int32)(unsafe.Add(a, uint32(dH))) = zy
	gc = *(*int32)(unsafe.Add(a, uint32(l2)))
	Z = Fn12723(m, 72)
	a = m.M
	if Z == 0 {
		goto en
	}
	lg = *(*int32)(unsafe.Add(a, uint32(gc)))
	if 1073741823 < lg {
		goto eW
	}
	*(*int32)(unsafe.Add(a, uint32(gc))) = lg + 1
eW:
	lh = -1
	*(*int32)(unsafe.Add(a, uint32(Z)+56)) = lh
	*(*int32)(unsafe.Add(a, uint32(Z)+40)) = gb
	*(*int32)(unsafe.Add(a, uint32(Z)+36)) = cg
	*(*int64)(unsafe.Add(a, uint32(Z)+28)) = 7
	*(*int32)(unsafe.Add(a, uint32(Z)+24)) = dH
	*(*int64)(unsafe.Add(a, uint32(Z)+16)) = 32212254745
	*(*int32)(unsafe.Add(a, uint32(Z)+4)) = gc
	*(*int32)(unsafe.Add(a, uint32(Z))) = lh
	db = 0
	dc = 1
	cv = 1
	dd = Z
	goto at
ey:
	ax = b + 600
	zm = 20539412
	k8 = b + 528
	zn = 0
	zo = m.G0
	A = zo - 64
	m.G0 = A
	k9 = *(*int32)(unsafe.Add(a, _consts[21]))
	*(*int32)(unsafe.Add(a, _consts[21])) = zn
	la = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = la
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = k9
	uo = *(*int64)(unsafe.Add(a, uint32(k8)))
	*(*int64)(unsafe.Add(a, uint32(A))) = uo
	zp = *(*int32)(unsafe.Add(a, uint32(k8)+8))
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = zp
	lb = 20539416
	zq = *(*int32)(unsafe.Add(a, _consts[43]))
	if zq != 2 {
		goto eX
	}
	lc = 0
	*(*int32)(unsafe.Add(a, uint32(ax))) = lc
	*(*int32)(unsafe.Add(a, uint32(ax)+4)) = lb
	Fn4273(m, la)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[21])) = k9
	zr = int32(*(*uint8)(unsafe.Add(a, _consts[22])))
	if zr == lc {
		goto ac
	}
	Fn8563(m)
	a = m.M
ac:
	m.G0 = A + 64
	zt = *(*int32)(unsafe.Add(a, uint32(b)+600))
	if zt != 0 {
		goto eR
	}
	zu = *(*int32)(unsafe.Add(a, uint32(b)+604))
	lf = zu
	goto ez
eX:
	Fn9145(m, A+24, zm, A)
	a = m.M
	up = *(*int64)(unsafe.Add(a, uint32(A)+24))
	if up == 1 {
		uq = *(*int64)(unsafe.Add(a, uint32(A)+56))
		*(*int64)(unsafe.Add(a, uint32(ax)+32)) = uq
		ur = *(*int64)(unsafe.Add(a, uint32(A)+48))
		*(*int64)(unsafe.Add(a, uint32(ax)+24)) = ur
		us = *(*int64)(unsafe.Add(a, uint32(A)+40))
		*(*int64)(unsafe.Add(a, uint32(ax)+16)) = us
		ut = *(*int64)(unsafe.Add(a, uint32(A)+32))
		*(*int64)(unsafe.Add(a, uint32(ax)+8)) = ut
		*(*int32)(unsafe.Add(a, uint32(ax))) = 1
		goto ac
	}
	ld = 0
	*(*int32)(unsafe.Add(a, uint32(ax))) = ld
	zs = *(*int32)(unsafe.Add(a, _consts[44]))
	if zs != 0 {
		goto eY
	}
	le = ld
eZ:
	*(*int32)(unsafe.Add(a, uint32(ax)+4)) = le
	goto ac
eY:
	le = lb
	goto eZ
eU:
	Fn8570(m, dI)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e0:
	goto aO
eV:
	*(*int32)(unsafe.Add(a, uint32(dJ)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(dJ))) = 19765396
	li = 0
	*(*uint8)(unsafe.Add(a, uint32(ch)+28)) = uint8(li)
	*(*int32)(unsafe.Add(a, uint32(ch)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(ch)+20)) = dJ
	*(*int32)(unsafe.Add(a, uint32(ch)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(ch)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(ch))) = uint8(li)
	goto e0
ef:
	gg = b + 152
	ls = *(*int32)(unsafe.Add(a, uint32(gg)+4))
	lt = *(*int32)(unsafe.Add(a, uint32(gg)+8))
	if lt == 0 {
		goto e1
	}
	lu = lt
	br = ls
e2:
	Fn9357(m, br+16)
	a = m.M
	lv = br + 56
	zQ = *(*int32)(unsafe.Add(a, uint32(lv)))
	if zQ == -1 {
		goto e3
	}
	Fn9358(m, lv)
	a = m.M
e3:
	zR = *(*int32)(unsafe.Add(a, uint32(br)))
	if zR != -1 {
		goto e4
	}
	dL = *(*int32)(unsafe.Add(a, uint32(br+4)))
	zS = 0
	zT = *(*int32)(unsafe.Add(a, _consts[21]))
	if zS < zT {
		goto e5
	}
	Fn8601(m, dL)
	a = m.M
A:
	ly = lu + -1
	if ly != 0 {
		lu = ly
		br = br + 72
		goto e2
	}
e1:
	zU = *(*int32)(unsafe.Add(a, uint32(gg)))
	if zU == 0 {
		goto e6
	}
	Fn12725(m, ls)
	a = m.M
e6:
	aq = -1
	ar = dG
	W = fp
	as = ge
	goto b
ej:
	Fn9645(m, bq)
	a = m.M
	goto y
ek:
	lp = *(*int32)(unsafe.Add(a, uint32(dK)))
	if 1073741823 < lp {
		goto y
	}
	lq = lp + -1
	*(*int32)(unsafe.Add(a, uint32(dK))) = lq
	if lq != 0 {
		goto y
	}
	Fn2144(m, dK)
	a = m.M
	goto y
e4:
	Fn9645(m, br)
	a = m.M
	goto A
e5:
	lw = *(*int32)(unsafe.Add(a, uint32(dL)))
	if 1073741823 < lw {
		goto A
	}
	lx = lw + -1
	*(*int32)(unsafe.Add(a, uint32(dL))) = lx
	if lx != 0 {
		goto A
	}
	Fn2144(m, dL)
	a = m.M
	goto A
eb:
	Fn9645(m, bs)
	a = m.M
	goto x
ec:
	lC = *(*int32)(unsafe.Add(a, uint32(dN)))
	if 1073741823 < lC {
		goto x
	}
	lD = lC + -1
	*(*int32)(unsafe.Add(a, uint32(dN))) = lD
	if lD != 0 {
		goto x
	}
	Fn2144(m, dN)
	a = m.M
	goto x
d5:
	lF = kp
	goto d6
d7:
	if D == 0 {
		goto d4
	}
	if h == 0 {
		goto B
	}
	z2 = 0
	z3 = *(*int32)(unsafe.Add(a, _consts[21]))
	if z2 < z3 {
		goto e7
	}
	Fn8601(m, h)
	a = m.M
B:
	lJ = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < lJ {
		goto aX
	}
	lK = lJ + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = lK
	if lK != 0 {
		goto aX
	}
	Fn2144(m, t)
	a = m.M
aX:
	lL = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < lL {
		goto aY
	}
	lM = lL + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = lM
	if lM != 0 {
		goto aY
	}
	Fn2144(m, c)
	a = m.M
aY:
	cD = b + 264
	gp = *(*int32)(unsafe.Add(a, uint32(cD)+40))
	lN = *(*int32)(unsafe.Add(a, uint32(gp)))
	if 1073741823 < lN {
		goto aZ
	}
	lO = lN + -1
	*(*int32)(unsafe.Add(a, uint32(gp))) = lO
	if lO != 0 {
		goto aZ
	}
	Fn2144(m, gp)
	a = m.M
aZ:
	lP = *(*int32)(unsafe.Add(a, uint32(cD)))
	if lP == -2 {
		goto C
	}
	if lP != -1 {
		goto e8
	}
	gq = *(*int32)(unsafe.Add(a, uint32(cD)+8))
	gr = *(*int32)(unsafe.Add(a, uint32(cD)+4))
	lQ = *(*int32)(unsafe.Add(a, uint32(gr)))
	if 1073741823 < lQ {
		goto a0
	}
	lR = lQ + -1
	*(*int32)(unsafe.Add(a, uint32(gr))) = lR
	if lR != 0 {
		goto a0
	}
	Fn2144(m, gr)
	a = m.M
a0:
	lS = *(*int32)(unsafe.Add(a, uint32(gq)))
	if 1073741823 < lS {
		goto C
	}
	lT = lS + -1
	*(*int32)(unsafe.Add(a, uint32(gq))) = lT
	if lT != 0 {
		goto C
	}
	Fn2144(m, gq)
	a = m.M
e9:
	dO = ay
	lU = D
	goto aK
e7:
	lH = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < lH {
		goto B
	}
	lI = lH + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = lI
	if lI != 0 {
		goto B
	}
	Fn2144(m, h)
	a = m.M
	goto B
C:
	goto e9
e8:
	Fn9637(m, cD)
	a = m.M
	goto C
j:
	l9 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < l9 {
		goto a1
	}
	ma = l9 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ma
	if ma != 0 {
		goto a1
	}
	Fn2144(m, t)
	a = m.M
a1:
	mb = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < mb {
		bm = aO
		I = ay
		J = D
		aw = ci
		Y = dP
		goto o
	}
	mc = mb + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = mc
	if mc != 0 {
		bm = aO
		I = ay
		J = D
		aw = ci
		Y = dP
		goto o
	}
	mQ = aO
	mR = ay
	mS = D
	mT = ci
	mU = dP
	goto aD
d3:
	if fC == 0 {
		aO = az
		goto j
	}
	Ae = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if uint32(Ae) <= uint32(cf) {
		aO = az
		goto j
	}
	dT = Fn12723(m, 7)
	a = m.M
	if dT == 0 {
		goto fa
	}
	Af = 0
	Ag = *(*int32)(unsafe.Add(a, _consts[55]))
	*(*int32)(unsafe.Add(a, uint32(dT)+3)) = Ag
	Ah = *(*int32)(unsafe.Add(a, _consts[56]))
	*(*int32)(unsafe.Add(a, uint32(dT))) = Ah
	gv = *(*int32)(unsafe.Add(a, uint32(l2)))
	aa = Fn12723(m, 72)
	a = m.M
	if aa == 0 {
		goto fb
	}
	l7 = *(*int32)(unsafe.Add(a, uint32(gv)))
	if 1073741823 < l7 {
		goto fc
	}
	*(*int32)(unsafe.Add(a, uint32(gv))) = l7 + 1
fc:
	l8 = -1
	*(*int32)(unsafe.Add(a, uint32(aa)+56)) = l8
	*(*int32)(unsafe.Add(a, uint32(aa)+44)) = cf
	*(*int64)(unsafe.Add(a, uint32(aa)+36)) = 7
	*(*int32)(unsafe.Add(a, uint32(aa)+32)) = dT
	*(*int32)(unsafe.Add(a, uint32(aa)+28)) = 7
	*(*int64)(unsafe.Add(a, uint32(aa)+16)) = 2147483674
	*(*int32)(unsafe.Add(a, uint32(aa)+4)) = gv
	*(*int32)(unsafe.Add(a, uint32(aa))) = l8
	ab = 0
	ac = 1
	T = 1
	ad = aa
	goto d
dX:
	Ac = 0
	Ad = *(*int32)(unsafe.Add(a, _consts[21]))
	if Ac < Ad {
		goto fd
	}
	Fn8601(m, aN)
	a = m.M
	aO = az
	goto j
d1:
	Fn8570(m, dQ)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dZ:
	Fn8566(m, cj+8)
	a = m.M
	goto d2
fd:
	gu = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < gu {
		aO = gu
		goto j
	}
	dS = gu + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = dS
	if dS != 0 {
		aO = dS
		goto j
	}
	Fn2144(m, aN)
	a = m.M
	aO = dS
	goto j
fb:
	Fn11121(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
fa:
	Fn8571(m, 1, 7)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ad:
	if h == 0 {
		aP = bx
		aQ = by
		aR = bz
		aS = bA
		aT = bB
		goto i
	}
	AH = 0
	AI = *(*int32)(unsafe.Add(a, _consts[21]))
	if AH < AI {
		goto fe
	}
	Fn8601(m, h)
	a = m.M
	aP = bx
	aQ = by
	aR = bz
	aS = bA
	aT = bB
	goto i
dV:
	Fn9637(m, b+424)
	a = m.M
	bx = az
	by = ay
	bz = D
	bA = ci
	bB = gw
	goto ad
ff:
	Fn8571(m, 8, 48)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dU:
	if az != 0 {
		goto fg
	}
	md = *(*int32)(unsafe.Add(a, uint32(b)+432))
	Ai = *(*int32)(unsafe.Add(a, uint32(b)+428))
	cF = *(*int32)(unsafe.Add(a, uint32(b)+436))
	Aj = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if uint32(cF) <= uint32(Aj-D) {
		goto fh
	}
	dU = b + 152
	Ak = m.G0
	bu = Ak - 16
	m.G0 = bu
	gx = cF + D
	if uint32(cF) <= uint32(gx) {
		goto fi
	}
	me = 0
	Fn8633(m, me, me)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
fg:
	mx = *(*int32)(unsafe.Add(a, uint32(fO)+4))
	my = *(*int32)(unsafe.Add(a, uint32(fO)+8))
	if my == 0 {
		goto fj
	}
	mz = my
	bw = mx
fk:
	Fn9357(m, bw+16)
	a = m.M
	mA = bw + 56
	Az = *(*int32)(unsafe.Add(a, uint32(mA)))
	if Az == -1 {
		goto fl
	}
	Fn9358(m, mA)
	a = m.M
fl:
	AA = *(*int32)(unsafe.Add(a, uint32(bw)))
	if AA != -1 {
		goto fm
	}
	dY = *(*int32)(unsafe.Add(a, uint32(bw+4)))
	AB = 0
	AC = *(*int32)(unsafe.Add(a, _consts[21]))
	if AB < AC {
		goto fn
	}
	Fn8601(m, dY)
	a = m.M
D:
	mD = mz + -1
	if mD != 0 {
		mz = mD
		bw = bw + 72
		goto fk
	}
fj:
	AD = *(*int32)(unsafe.Add(a, uint32(fO)))
	if AD == 0 {
		goto fo
	}
	Fn12725(m, mx)
	a = m.M
fo:
	bx = az
	by = ay
	bz = D
	bA = ci
	bB = gw
	goto ad
a2:
	if Ai != 0 {
		Fn12726(m, md)
		a = m.M
	}
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = dX
	bx = mw
	by = gI
	bz = dX
	bA = gI
	bB = dX
	goto ad
a3:
	mh = 72
	gD = gB + gC*mh
	gE = md
	mi = cF * mh
	mj = gC
fp:
	base.MemoryCopy(m, b+600, gE, int32(72))
	mk = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < mk {
		goto fq
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = mk + 1
fq:
	Fn9690(m, b+528, c)
	a = m.M
	ml = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ml {
		goto a4
	}
	mm = ml + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = mm
	if mm != 0 {
		goto a4
	}
	Fn2144(m, c)
	a = m.M
a4:
	mn = *(*int32)(unsafe.Add(a, uint32(b)+656))
	if mn == -1 {
		goto fr
	}
	gF = *(*int32)(unsafe.Add(a, uint32(b)+664))
	if gF != mn {
		goto a5
	}
	As = m.G0
	bv = As - 16
	m.G0 = bv
	gG = 4
	mo = *(*int32)(unsafe.Add(a, uint32(aL)))
	At = *(*int32)(unsafe.Add(a, uint32(aL)+4))
	mp = mo << 1
	if uint32(gG) < uint32(mp) {
		goto fs
	}
	gH = gG
ft:
	Fn8635(m, bv+gG, mo, At, gH, 8, 16)
	a = m.M
	Au = *(*int32)(unsafe.Add(a, uint32(bv)+4))
	if Au != 1 {
		goto fu
	}
	Av = *(*int32)(unsafe.Add(a, uint32(bv)+8))
	Aw = *(*int32)(unsafe.Add(a, uint32(bv)+12))
	Fn8633(m, Av, Aw)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
fh:
	if cF == 0 {
		mw = az
		gI = ay
		dX = D
		goto a2
	}
	gB = ay
	gC = D
	goto a3
fv:
	Aq = *(*int32)(unsafe.Add(a, uint32(b)+156))
	Ar = *(*int32)(unsafe.Add(a, uint32(b)+160))
	gB = Aq
	gC = Ar
	goto a3
fi:
	gy = 4
	mf = *(*int32)(unsafe.Add(a, uint32(dU)))
	Al = *(*int32)(unsafe.Add(a, uint32(dU)+4))
	mg = mf << 1
	if uint32(gx) < uint32(mg) {
		goto fw
	}
	gz = gx
fx:
	if uint32(gz) < uint32(gy) {
		goto fy
	}
	gA = gz
fz:
	Fn8635(m, bu+gy, mf, Al, gA, 8, 72)
	a = m.M
	Am = *(*int32)(unsafe.Add(a, uint32(bu)+4))
	if Am != 1 {
		goto fA
	}
	An = *(*int32)(unsafe.Add(a, uint32(bu)+8))
	Ao = *(*int32)(unsafe.Add(a, uint32(bu)+12))
	Fn8633(m, An, Ao)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
fw:
	gz = mg
	goto fx
fy:
	gA = gy
	goto fz
fA:
	Ap = *(*int32)(unsafe.Add(a, uint32(bu)+8))
	*(*int32)(unsafe.Add(a, uint32(dU))) = gA
	*(*int32)(unsafe.Add(a, uint32(dU)+4)) = Ap
	m.G0 = bu + 16
	goto fv
fB:
	mw = ms
	gI = gB
	dX = mu
	goto a2
a6:
	dW = 72
	ms = gE + dW
	*(*int32)(unsafe.Add(a, uint32(b)+664)) = mr
	mt = b + 528
	base.MemoryCopy(m, mt, b+600, dW)
	base.MemoryCopy(m, gD, mt, dW)
	mu = mj + 1
	mv = mi + -72
	if mv != 0 {
		gD = gD + dW
		gE = ms
		mi = mv
		mj = mu
		goto fp
	}
	goto fB
fr:
	dV = Fn12723(m, 48)
	a = m.M
	if dV == 0 {
		goto ff
	}
	uQ = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(dV)+8)) = uQ
	uR = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(dV))) = uR
	*(*int32)(unsafe.Add(a, uint32(b)+660)) = dV
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = 3
	mr = 1
	goto a6
a5:
	Ay = *(*int32)(unsafe.Add(a, uint32(b)+660))
	mq = Ay + gF<<4
	uO = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(mq))) = uO
	uP = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(mq)+8)) = uP
	mr = gF + 1
	goto a6
fs:
	gH = mp
	goto ft
fu:
	Ax = *(*int32)(unsafe.Add(a, uint32(bv)+8))
	*(*int32)(unsafe.Add(a, uint32(aL))) = gH
	*(*int32)(unsafe.Add(a, uint32(aL)+4)) = Ax
	m.G0 = bv + 16
	goto a5
fm:
	Fn9645(m, bw)
	a = m.M
	goto D
fn:
	mB = *(*int32)(unsafe.Add(a, uint32(dY)))
	if 1073741823 < mB {
		goto D
	}
	mC = mB + -1
	*(*int32)(unsafe.Add(a, uint32(dY))) = mC
	if mC != 0 {
		goto D
	}
	Fn2144(m, dY)
	a = m.M
	goto D
dW:
	mE = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < mE {
		ab = bt
		ac = cH
		T = cq
		ad = cG
		goto d
	}
	mF = mE + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = mF
	if mF != 0 {
		ab = bt
		ac = cH
		T = cq
		ad = cG
		goto d
	}
	Fn2144(m, h)
	a = m.M
	ab = bt
	ac = cH
	T = cq
	ad = cG
	goto d
fe:
	mG = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < mG {
		aP = bx
		aQ = by
		aR = bz
		aS = bA
		aT = bB
		goto i
	}
	mH = mG + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = mH
	if mH != 0 {
		aP = bx
		aQ = by
		aR = bz
		aS = bA
		aT = bB
		goto i
	}
	Fn2144(m, h)
	a = m.M
	aP = bx
	aQ = by
	aR = bz
	aS = bA
	aT = bB
	goto i
dO:
	Fn8571(m, 8, 72)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dM:
	Fn8570(m, d0)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dJ:
	cI = *(*int32)(unsafe.Add(a, uint32(aV)))
	if cI < 1073741824 {
		goto fC
	}
	AO = *(*int32)(unsafe.Add(a, uint32(aV)+8))
	d1 = AO
ae:
	*(*int32)(unsafe.Add(a, uint32(aU)+16)) = mV
	*(*int32)(unsafe.Add(a, uint32(aU)+12)) = d1
	*(*int32)(unsafe.Add(a, uint32(aU)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(aU)+4)) = aV
	*(*int32)(unsafe.Add(a, uint32(aU))) = -1
	goto dQ
dK:
	*(*int64)(unsafe.Add(a, uint32(L)+8)) = 0
	Fn8566(m, L+16)
	a = m.M
	goto dN
fC:
	*(*int32)(unsafe.Add(a, uint32(aV))) = cI + 1
	gJ = *(*int32)(unsafe.Add(a, uint32(aV)+8))
	if cI == 1073741823 {
		d1 = gJ
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = cI
	if cI != 0 {
		d1 = gJ
		goto ae
	}
	Fn2144(m, aV)
	a = m.M
	d1 = gJ
	goto ae
dR:
	AQ = 0
	d2 = *(*int32)(unsafe.Add(a, _consts[0]))
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[1])))
	if d3 == AQ {
		goto fD
	}
	AR = *(*int32)(unsafe.Add(a, uint32(d3)))
	*(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[1]))) = AR
	AS = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[2])))
	*(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[2]))) = AS + -1
	Fn2197(m, d3)
	a = m.M
	aW = d3
fE:
	m1 = 0
	m2 = *(*int32)(unsafe.Add(a, _consts[0]))
	m3 = *(*int32)(unsafe.Add(a, uint32(m2+3836)))
	m4 = m3 + 4
	m5 = *(*int32)(unsafe.Add(a, uint32(m4)))
	gL = aW + -8
	*(*int32)(unsafe.Add(a, uint32(m5))) = gL
	m6 = aW + -4
	AT = *(*int32)(unsafe.Add(a, uint32(m6)))
	*(*int32)(unsafe.Add(a, uint32(m6))) = m5 | AT&3
	*(*int32)(unsafe.Add(a, uint32(aW+28))) = m1
	*(*int32)(unsafe.Add(a, uint32(aW+24))) = 20193444
	*(*int64)(unsafe.Add(a, uint32(aW+16))) = 0
	*(*int32)(unsafe.Add(a, uint32(aW+8))) = m1
	m7 = m2 + 3824
	AU = *(*int32)(unsafe.Add(a, uint32(m7)))
	*(*int32)(unsafe.Add(a, uint32(m7))) = AU + 1
	*(*int32)(unsafe.Add(a, uint32(gL))) = m3
	*(*int32)(unsafe.Add(a, uint32(m4))) = gL
	p = aW
fF:
	if p == 0 {
		goto fG
	}
	gM = b + 180
	d4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = d4
	*(*int64)(unsafe.Add(a, uint32(b)+116)) = 34359738368
	m8 = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+37)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = fr
	*(*int32)(unsafe.Add(a, uint32(b)+604)) = mY
	*(*int32)(unsafe.Add(a, uint32(b)+600)) = mZ
	Fn10376(m, b+200, b+600)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(b)+260)) = uint8(m8)
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = d4
	i2 = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = i2
	i3 = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = i3
	uX = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = uX
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = i2
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = i3
	uY = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = uY
	uZ = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = uZ
	u0 = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = u0
	u1 = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = u1
	u2 = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = u2
	gN = b + 424 | 4
	m9 = b + 484
	gO = b + 284
	aX = b + 656
	bC = gK
	N = 8
	O = d4
	ae = d4
q:
	Fn10376(m, b+600, b+304)
	a = m.M
	u3 = *(*int64)(unsafe.Add(a, uint32(gO)+8))
	u4 = *(*int64)(unsafe.Add(a, uint32(gO)))
	u5 = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = u5
	AV = *(*int32)(unsafe.Add(a, uint32(gO)+16))
	u6 = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = u6
	i4 = *(*int64)(unsafe.Add(a, uint32(b)+276))
	u7 = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = u7
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = u4
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = u3
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = AV
	d = *(*int32)(unsafe.Add(a, uint32(b)+268))
	gP = *(*int32)(unsafe.Add(a, uint32(b)+264))
	u8 = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = u8
	u = *(*int32)(unsafe.Add(a, uint32(b)+272))
	u9 = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = u9
	if gP == -2 {
		goto fH
	}
	AW = *(*int32)(unsafe.Add(a, uint32(b)+544))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = AW
	va = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = va
	vb = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = vb
	AX = 0
	*(*uint8)(unsafe.Add(a, uint32(l3)+37)) = uint8(AX)
	AY = *(*int32)(unsafe.Add(a, uint32(b)+320))
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = AY + 1
	if gP == -1 {
		goto fI
	}
	AZ = *(*int32)(unsafe.Add(a, uint32(b)+144))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = AZ
	vc = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = vc
	vd = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = vd
	ew = gP
	ex = d
	de = i4
	ey = u
af:
	cS = b + 264
	hy = *(*int32)(unsafe.Add(a, uint32(cS)+40))
	pm = *(*int32)(unsafe.Add(a, uint32(hy)))
	if 1073741823 < pm {
		goto a7
	}
	pn = pm + -1
	*(*int32)(unsafe.Add(a, uint32(hy))) = pn
	if pn != 0 {
		goto a7
	}
	Fn2144(m, hy)
	a = m.M
a7:
	po = *(*int32)(unsafe.Add(a, uint32(cS)))
	if po == -2 {
		goto E
	}
	if po != -1 {
		goto fJ
	}
	hz = *(*int32)(unsafe.Add(a, uint32(cS)+8))
	hA = *(*int32)(unsafe.Add(a, uint32(cS)+4))
	pp = *(*int32)(unsafe.Add(a, uint32(hA)))
	if 1073741823 < pp {
		goto a8
	}
	pq = pp + -1
	*(*int32)(unsafe.Add(a, uint32(hA))) = pq
	if pq != 0 {
		goto a8
	}
	Fn2144(m, hA)
	a = m.M
a8:
	pr = *(*int32)(unsafe.Add(a, uint32(hz)))
	if 1073741823 < pr {
		goto E
	}
	ps = pr + -1
	*(*int32)(unsafe.Add(a, uint32(hz))) = ps
	if ps != 0 {
		goto E
	}
	Fn2144(m, hz)
	a = m.M
fK:
	cT = ew
	cU = ex
	cs = de
	cV = ey
a9:
	hB = b + 116
	pt = *(*int32)(unsafe.Add(a, uint32(hB)+4))
	pu = *(*int32)(unsafe.Add(a, uint32(hB)+8))
	if pu == 0 {
		goto fL
	}
	pv = pu
	bR = pt
fM:
	Fn9357(m, bR+16)
	a = m.M
	pw = bR + 56
	CS = *(*int32)(unsafe.Add(a, uint32(pw)))
	if CS == -1 {
		goto fN
	}
	Fn9358(m, pw)
	a = m.M
fN:
	CT = *(*int32)(unsafe.Add(a, uint32(bR)))
	if CT != -1 {
		goto fO
	}
	ez = *(*int32)(unsafe.Add(a, uint32(bR+4)))
	CU = 0
	CV = *(*int32)(unsafe.Add(a, _consts[21]))
	if CU < CV {
		goto fP
	}
	Fn8601(m, ez)
	a = m.M
F:
	pz = pv + -1
	if pz != 0 {
		pv = pz
		bR = bR + 72
		goto fM
	}
fL:
	CW = *(*int32)(unsafe.Add(a, uint32(hB)))
	if CW == 0 {
		goto fQ
	}
	Fn12725(m, pt)
	a = m.M
fQ:
	pA = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < pA {
		a4 = cT
		a5 = cU
		aI = cs
		a6 = cV
		goto h
	}
	pB = pA + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = pB
	if pB != 0 {
		a4 = cT
		a5 = cU
		aI = cs
		a6 = cV
		goto h
	}
	Fn2144(m, p)
	a = m.M
	a4 = cT
	a5 = cU
	aI = cs
	a6 = cV
h:
	vW = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = vW
	vX = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = vX
	CX = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = CX
	aq = a4
	ar = a5
	W = aI
	as = a6
	goto b
fG:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
fD:
	m0 = Fn4220(m, 20190240)
	a = m.M
	if m0 != 0 {
		aW = m0
		goto fE
	}
	Fn1777(m, 20193444)
	a = m.M
	p = 0
	goto fF
ba:
	Fn2144(m, d)
	a = m.M
	bC = pi
	N = pj
	O = pk
	ae = pl
	goto q
e:
	pe = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < pe {
		goto bb
	}
	pf = pe + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = pf
	if pf != 0 {
		goto bb
	}
	Fn2144(m, u)
	a = m.M
bb:
	pg = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < pg {
		ew = ah
		ex = ai
		de = U
		ey = aj
		goto af
	}
	ph = pg + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ph
	if ph != 0 {
		ew = ah
		ex = ai
		de = U
		ey = aj
		goto af
	}
	Fn2144(m, d)
	a = m.M
	ew = ah
	ex = ai
	de = U
	ey = aj
	goto af
k:
	pa = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < pa {
		goto bc
	}
	pb = pa + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = pb
	if pb != 0 {
		goto bc
	}
	Fn2144(m, u)
	a = m.M
bc:
	pc = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < pc {
		bC = a0
		N = a1
		O = a2
		ae = a3
		goto q
	}
	pd = pc + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = pd
	if pd != 0 {
		bC = a0
		N = a1
		O = a2
		ae = a3
		goto q
	}
	pi = a0
	pj = a1
	pk = a2
	pl = a3
	goto ba
bd:
	switch bJ {
	case 0:
		goto fR
	default:
	case 2:
		goto fS
	}
	vU = *(*int64)(unsafe.Add(a, uint32(b)+444))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = vU
	vV = *(*int64)(unsafe.Add(a, uint32(b)+452))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = vV
	CN = *(*int32)(unsafe.Add(a, uint32(b)+460))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = CN
	cr = *(*int64)(unsafe.Add(a, uint32(b)+436))
	cQ = *(*int32)(unsafe.Add(a, uint32(b)+432))
	cR = *(*int32)(unsafe.Add(a, uint32(b)+428))
	if i == 0 {
		ah = bJ
		ai = cR
		U = cr
		aj = cQ
		goto e
	}
	CO = 0
	CP = *(*int32)(unsafe.Add(a, _consts[21]))
	if CO < CP {
		goto fT
	}
	Fn8601(m, i)
	a = m.M
	ah = bJ
	ai = cR
	U = cr
	aj = cQ
	goto e
be:
	aY = *(*int32)(unsafe.Add(a, uint32(b)+428))
	if i == 0 {
		goto fU
	}
	cO = b + 600
	Cd = m.G0
	cl = Cd - 48
	m.G0 = cl
	Ce = Fn1807(m, p, i, aY)
	a = m.M
	if -1 < Ce {
		i6 = 0
		goto fV
	}
	en = Fn4125(m)
	a = m.M
	if en == 0 {
		goto fW
	}
	Cf = *(*int32)(unsafe.Add(a, uint32(en)+4))
	Cg = *(*int32)(unsafe.Add(a, _consts[23]))
	if Cg == 2 {
		goto fX
	}
	Fn8564(m, cl+47)
	a = m.M
fX:
	Ch = *(*int32)(unsafe.Add(a, _consts[24]))
	if Cf == Ch {
		goto fY
	}
	Fn8565(m, cl+8, en)
	a = m.M
fZ:
	eo = cl + 8
	vJ = *(*int64)(unsafe.Add(a, uint32(eo)+24))
	*(*int64)(unsafe.Add(a, uint32(cO)+32)) = vJ
	vK = *(*int64)(unsafe.Add(a, uint32(eo)+16))
	*(*int64)(unsafe.Add(a, uint32(cO)+24)) = vK
	vL = *(*int64)(unsafe.Add(a, uint32(eo)+8))
	*(*int64)(unsafe.Add(a, uint32(cO)+16)) = vL
	vM = *(*int64)(unsafe.Add(a, uint32(eo)))
	*(*int64)(unsafe.Add(a, uint32(cO)+8)) = vM
	i6 = 1
fV:
	*(*int64)(unsafe.Add(a, uint32(cO))) = i6
	ou = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < ou {
		goto bf
	}
	ov = ou + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = ov
	if ov != 0 {
		goto bf
	}
	Fn2144(m, aY)
	a = m.M
bf:
	ow = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ow {
		goto bg
	}
	ox = ow + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ox
	if ox != 0 {
		goto bg
	}
	Fn2144(m, i)
	a = m.M
bg:
	m.G0 = cl + 48
	Ci = *(*int32)(unsafe.Add(a, uint32(b)+600))
	if Ci == 0 {
		goto f0
	}
	vN = *(*int64)(unsafe.Add(a, uint32(b)+620))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = vN
	vO = *(*int64)(unsafe.Add(a, uint32(b)+628))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = vO
	Cj = *(*int32)(unsafe.Add(a, uint32(b)+636))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Cj
	vP = *(*int64)(unsafe.Add(a, uint32(b)+612))
	Ck = *(*int32)(unsafe.Add(a, uint32(b)+608))
	ah = 1
	ai = aD
	U = vP
	aj = Ck
	goto e
f1:
	Fn10267(m, b+424, ce, b+380, l3)
	a = m.M
	os = 0
	ot = *(*int32)(unsafe.Add(a, uint32(b)+424))
	if ot != -1 {
		bJ = ot
		hm = os
		goto bd
	}
	em = os
	goto be
bh:
	hi = *(*int32)(unsafe.Add(a, uint32(b)+116))
	ft = base.I64_extend_i32_u(op)
	hj = 0
	oq = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < oq {
		a4 = hj
		a5 = hi
		aI = ft
		a6 = el
		goto h
	}
	or = oq + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = or
	if or != 0 {
		a4 = hj
		a5 = hi
		aI = ft
		a6 = el
		goto h
	}
	Fn2144(m, p)
	a = m.M
	a4 = hj
	a5 = hi
	aI = ft
	a6 = el
	goto h
bi:
	n9 = 0
	aD = base.B2i32(A0 != n9) & base.B2i32(A1 == -2)
	if aD != 0 {
		goto f2
	}
	oa = n9
f3:
	*(*uint8)(unsafe.Add(a, uint32(l3)+37)) = uint8(oa)
	if fB&1 != 0 {
		goto f4
	}
	Fn10267(m, b+424, ce, b+380, l3)
	a = m.M
	ob = *(*int32)(unsafe.Add(a, uint32(b)+424))
	if ob == -1 {
		em = he
		goto be
	}
	bJ = ob
	hm = he
	goto bd
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = hc
	ej = b + 152
	n3 = *(*int32)(unsafe.Add(a, uint32(ej)+12))
	hd = *(*int32)(unsafe.Add(a, uint32(ej)+4))
	B4 = base.I32_div_u_s(n3-hd, int32(72))
	if n3 == hd {
		goto f5
	}
	bI = hd
	n4 = B4
f6:
	Fn9357(m, bI+16)
	a = m.M
	n5 = bI + 56
	B5 = *(*int32)(unsafe.Add(a, uint32(n5)))
	if B5 == -1 {
		goto f7
	}
	Fn9358(m, n5)
	a = m.M
f7:
	B6 = *(*int32)(unsafe.Add(a, uint32(bI)))
	if B6 != -1 {
		goto f8
	}
	ek = *(*int32)(unsafe.Add(a, uint32(bI+4)))
	B7 = 0
	B8 = *(*int32)(unsafe.Add(a, _consts[21]))
	if B7 < B8 {
		goto f9
	}
	Fn8601(m, ek)
	a = m.M
G:
	n8 = n4 + -1
	if n8 != 0 {
		bI = bI + 72
		n4 = n8
		goto f6
	}
f5:
	B9 = *(*int32)(unsafe.Add(a, uint32(ej)+8))
	if B9 == 0 {
		goto ga
	}
	Ca = *(*int32)(unsafe.Add(a, uint32(ej)))
	Fn12725(m, Ca)
	a = m.M
ga:
	aC = g9
	E = ha
	i = 0
	he = hb
	goto bi
gb:
	g9 = gQ
	ha = ne
	hb = d7
	hc = P + 72
	goto ag
bj:
	nN = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < nN {
		goto bk
	}
	nO = nN + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = nO
	if nO != 0 {
		goto bk
	}
	Fn2144(m, p)
	a = m.M
bk:
	if ed != 0 {
		goto gc
	}
	BT = *(*int32)(unsafe.Add(a, uint32(gM)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = BT
	vH = *(*int64)(unsafe.Add(a, uint32(gM)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = vH
	vI = *(*int64)(unsafe.Add(a, uint32(gM)))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = vI
	g7 = b + 116
	nP = *(*int32)(unsafe.Add(a, uint32(g7)+4))
	nQ = *(*int32)(unsafe.Add(a, uint32(g7)+8))
	if nQ == 0 {
		goto gd
	}
	nR = nQ
	bG = nP
ge:
	Fn9357(m, bG+16)
	a = m.M
	nS = bG + 56
	BU = *(*int32)(unsafe.Add(a, uint32(nS)))
	if BU == -1 {
		goto gf
	}
	Fn9358(m, nS)
	a = m.M
gf:
	BV = *(*int32)(unsafe.Add(a, uint32(bG)))
	if BV != -1 {
		goto gg
	}
	eh = *(*int32)(unsafe.Add(a, uint32(bG+4)))
	BW = 0
	BX = *(*int32)(unsafe.Add(a, _consts[21]))
	if BW < BX {
		goto gh
	}
	Fn8601(m, eh)
	a = m.M
H:
	nV = nR + -1
	if nV != 0 {
		nR = nV
		bG = bG + 72
		goto ge
	}
gd:
	BY = *(*int32)(unsafe.Add(a, uint32(g7)))
	if BY == 0 {
		goto gi
	}
	Fn12725(m, nP)
	a = m.M
gi:
	a4 = 1
	a5 = ed
	aI = fs
	a6 = g6
	goto h
bl:
	vG = *(*int64)(unsafe.Add(a, uint32(b)+172))
	BS = *(*int32)(unsafe.Add(a, uint32(b)+168))
	fs = vG
	g6 = BS
	goto bj
gj:
	vC = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = vC
	vD = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = vD
	vE = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = vE
	vF = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = vF
	goto bl
gk:
	Fn11121(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
gl:
	Fn8571(m, 1, 7)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
gm:
	Fn8571(m, 8, 48)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
gn:
	Fn8571(m, 8, 48)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
gp:
	Fn8571(m, 1, 5)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
gq:
	Fn9637(m, b+384)
	a = m.M
	a0 = bC
	a1 = N
	a2 = O
	a3 = ae
	goto k
gr:
	vz = *(*int64)(unsafe.Add(a, uint32(b)+404))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = vz
	vA = *(*int64)(unsafe.Add(a, uint32(b)+412))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = vA
	BP = *(*int32)(unsafe.Add(a, uint32(b)+420))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = BP
	vB = *(*int64)(unsafe.Add(a, uint32(b)+396))
	BQ = *(*int32)(unsafe.Add(a, uint32(b)+392))
	BR = *(*int32)(unsafe.Add(a, uint32(b)+388))
	ah = na
	ai = BR
	U = vB
	aj = BQ
	goto e
fH:
	cM = b + 264
	g0 = *(*int32)(unsafe.Add(a, uint32(cM)+40))
	nu = *(*int32)(unsafe.Add(a, uint32(g0)))
	if 1073741823 < nu {
		goto bm
	}
	nv = nu + -1
	*(*int32)(unsafe.Add(a, uint32(g0))) = nv
	if nv != 0 {
		goto bm
	}
	Fn2144(m, g0)
	a = m.M
bm:
	nw = *(*int32)(unsafe.Add(a, uint32(cM)))
	if nw == -2 {
		goto I
	}
	if nw != -1 {
		goto gs
	}
	g1 = *(*int32)(unsafe.Add(a, uint32(cM)+8))
	g2 = *(*int32)(unsafe.Add(a, uint32(cM)+4))
	nx = *(*int32)(unsafe.Add(a, uint32(g2)))
	if 1073741823 < nx {
		goto bn
	}
	ny = nx + -1
	*(*int32)(unsafe.Add(a, uint32(g2))) = ny
	if ny != 0 {
		goto bn
	}
	Fn2144(m, g2)
	a = m.M
bn:
	nz = *(*int32)(unsafe.Add(a, uint32(g1)))
	if 1073741823 < nz {
		goto I
	}
	nA = nz + -1
	*(*int32)(unsafe.Add(a, uint32(g1))) = nA
	if nA != 0 {
		goto I
	}
	Fn2144(m, g1)
	a = m.M
gt:
	if O != 0 {
		el = N
		op = O
		goto bh
	}
	if fD == 0 {
		nB = bC
		goto gu
	}
	g3 = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if uint32(g3) < uint32(cg) {
		goto gv
	}
	nB = g3
gu:
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = 7
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = 19580388
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = 11
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = 19582823
	Bu = *(*int32)(unsafe.Add(a, _consts[43]))
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = b + 424
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = b + 264
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = b + 719
	if Bu != 2 {
		goto gw
	}
	nJ = 20539416
gx:
	BE = *(*int32)(unsafe.Add(a, uint32(nJ)))
	ed = Fn862(m, BE, p)
	a = m.M
	if ed == 0 {
		goto gy
	}
	fs = i4
	g6 = N
	goto bj
fI:
	A0 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+324)))
	A1 = *(*int32)(unsafe.Add(a, uint32(b)+264))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+380)) = u
	Fn10267(m, b+384, fA, b+148, l3)
	a = m.M
	na = *(*int32)(unsafe.Add(a, uint32(b)+384))
	switch na + 1 {
	case 0:
	case 1:
		goto gz
	default:
		goto gr
	case 3:
		goto gq
	}
	Bt = *(*int32)(unsafe.Add(a, uint32(b)+388))
	aC = N
	E = O
	i = Bt
	he = ae
	goto bi
gz:
	nb = *(*int32)(unsafe.Add(a, uint32(b)+396))
	d5 = *(*int32)(unsafe.Add(a, uint32(b)+392))
	A2 = *(*int32)(unsafe.Add(a, uint32(b)+388))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = A2
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = d5
	nc = nb * 72
	nd = d5 + nc
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = nd
	if nb == 0 {
		g9 = N
		ha = O
		hb = ae
		hc = d5
		goto ag
	}
	d6 = 0
	gQ = N
	ne = O
	d7 = ae
gA:
	P = d5 + d6
	d8 = *(*int32)(unsafe.Add(a, uint32(P+56)))
	if d8 == -2 {
		goto gb
	}
	ve = *(*int64)(unsafe.Add(a, uint32(P+60)))
	*(*int64)(unsafe.Add(a, uint32(m9))) = ve
	A3 = *(*int32)(unsafe.Add(a, uint32(P+68)))
	*(*int32)(unsafe.Add(a, uint32(m9)+8)) = A3
	*(*int32)(unsafe.Add(a, uint32(b)+480)) = d8
	vf = *(*int64)(unsafe.Add(a, uint32(P)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = vf
	vg = *(*int64)(unsafe.Add(a, uint32(P)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = vg
	vh = *(*int64)(unsafe.Add(a, uint32(P)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = vh
	vi = *(*int64)(unsafe.Add(a, uint32(P)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = vi
	vj = *(*int64)(unsafe.Add(a, uint32(P)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = vj
	vk = *(*int64)(unsafe.Add(a, uint32(P)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = vk
	vl = *(*int64)(unsafe.Add(a, uint32(P)))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = vl
	cJ = Fn12723(m, 5)
	a = m.M
	if cJ == 0 {
		goto gp
	}
	A4 = 0
	A5 = int32(*(*uint8)(unsafe.Add(a, _consts[53])))
	*(*uint8)(unsafe.Add(a, uint32(cJ)+4)) = uint8(A5)
	A6 = *(*int32)(unsafe.Add(a, _consts[54]))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = A6
	if d8 == -1 {
		goto gB
	}
	gR = *(*int32)(unsafe.Add(a, uint32(b)+488))
	if gR != d8 {
		goto bo
	}
	d9 = b + 480
	A7 = m.G0
	bD = A7 - 16
	m.G0 = bD
	gS = 4
	nf = *(*int32)(unsafe.Add(a, uint32(d9)))
	A8 = *(*int32)(unsafe.Add(a, uint32(d9)+4))
	ng = nf << 1
	if uint32(gS) < uint32(ng) {
		goto gC
	}
	gT = gS
gD:
	Fn8635(m, bD+gS, nf, A8, gT, 8, 16)
	a = m.M
	A9 = *(*int32)(unsafe.Add(a, uint32(bD)+4))
	if A9 != 1 {
		goto gE
	}
	Ba = *(*int32)(unsafe.Add(a, uint32(bD)+8))
	Bb = *(*int32)(unsafe.Add(a, uint32(bD)+12))
	Fn8633(m, Ba, Bb)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
gF:
	g9 = ec
	ha = cL
	hb = cL
	hc = nd
	goto ag
bp:
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = nh
	base.MemoryCopy(m, b+600, b+424, int32(72))
	ni = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ni {
		goto gG
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ni + 1
gG:
	Fn9690(m, b+528, d)
	a = m.M
	nj = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < nj {
		goto bq
	}
	nk = nj + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = nk
	if nk != 0 {
		goto bq
	}
	Fn2144(m, d)
	a = m.M
bq:
	nl = *(*int32)(unsafe.Add(a, uint32(b)+656))
	if nl == -1 {
		goto gH
	}
	gV = *(*int32)(unsafe.Add(a, uint32(b)+664))
	if gV != nl {
		goto br
	}
	Be = m.G0
	bE = Be - 16
	m.G0 = bE
	gW = 4
	nm = *(*int32)(unsafe.Add(a, uint32(aX)))
	Bf = *(*int32)(unsafe.Add(a, uint32(aX)+4))
	nn = nm << 1
	if uint32(gW) < uint32(nn) {
		goto gI
	}
	gX = gW
gJ:
	Fn8635(m, bE+gW, nm, Bf, gX, 8, 16)
	a = m.M
	Bg = *(*int32)(unsafe.Add(a, uint32(bE)+4))
	if Bg != 1 {
		goto gK
	}
	Bh = *(*int32)(unsafe.Add(a, uint32(bE)+8))
	Bi = *(*int32)(unsafe.Add(a, uint32(bE)+12))
	Fn8633(m, Bh, Bi)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
gB:
	cK = Fn12723(m, 48)
	a = m.M
	if cK == 0 {
		goto gn
	}
	*(*int32)(unsafe.Add(a, uint32(cK)+12)) = 5
	*(*int32)(unsafe.Add(a, uint32(cK)+8)) = cJ
	*(*int64)(unsafe.Add(a, uint32(cK))) = 21474836480
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = cK
	*(*int32)(unsafe.Add(a, uint32(b)+480)) = 3
	nh = 1
	goto bp
bo:
	Bd = *(*int32)(unsafe.Add(a, uint32(b)+484))
	gU = Bd + gR<<4
	*(*int32)(unsafe.Add(a, uint32(gU)+12)) = 5
	*(*int32)(unsafe.Add(a, uint32(gU)+8)) = cJ
	*(*int64)(unsafe.Add(a, uint32(gU))) = 21474836480
	nh = gR + 1
	goto bp
gC:
	gT = ng
	goto gD
gE:
	Bc = *(*int32)(unsafe.Add(a, uint32(bD)+8))
	*(*int32)(unsafe.Add(a, uint32(d9))) = gT
	*(*int32)(unsafe.Add(a, uint32(d9)+4)) = Bc
	m.G0 = bD + 16
	goto bo
bs:
	*(*int32)(unsafe.Add(a, uint32(b)+664)) = np
	base.MemoryCopy(m, b+528, b+600, int32(72))
	Bl = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if d7 != Bl {
		ec = gQ
		goto bt
	}
	eb = b + 116
	Bm = m.G0
	bF = Bm - 16
	m.G0 = bF
	gY = 4
	nq = *(*int32)(unsafe.Add(a, uint32(eb)))
	Bn = *(*int32)(unsafe.Add(a, uint32(eb)+4))
	nr = nq << 1
	if uint32(gY) < uint32(nr) {
		goto gL
	}
	gZ = gY
gM:
	Fn8635(m, bF+gY, nq, Bn, gZ, 8, 72)
	a = m.M
	Bo = *(*int32)(unsafe.Add(a, uint32(bF)+4))
	if Bo != 1 {
		goto gN
	}
	Bp = *(*int32)(unsafe.Add(a, uint32(bF)+8))
	Bq = *(*int32)(unsafe.Add(a, uint32(bF)+12))
	Fn8633(m, Bp, Bq)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
gH:
	ea = Fn12723(m, 48)
	a = m.M
	if ea == 0 {
		goto gm
	}
	vo = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(ea)+8)) = vo
	vp = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(ea))) = vp
	*(*int32)(unsafe.Add(a, uint32(b)+660)) = ea
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = 3
	np = 1
	goto bs
br:
	Bk = *(*int32)(unsafe.Add(a, uint32(b)+660))
	no = Bk + gV<<4
	vm = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(no))) = vm
	vn = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(no)+8)) = vn
	np = gV + 1
	goto bs
gI:
	gX = nn
	goto gJ
gK:
	Bj = *(*int32)(unsafe.Add(a, uint32(bE)+8))
	*(*int32)(unsafe.Add(a, uint32(aX))) = gX
	*(*int32)(unsafe.Add(a, uint32(aX)+4)) = Bj
	m.G0 = bE + 16
	goto br
bt:
	ns = 72
	base.MemoryCopy(m, ec+ae*72+d6, b+528, ns)
	cL = d7 + 1
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cL
	nt = d6 + ns
	if nc != nt {
		d6 = nt
		gQ = ec
		ne = cL
		d7 = cL
		goto gA
	}
	goto gF
gO:
	Bs = *(*int32)(unsafe.Add(a, uint32(b)+120))
	ec = Bs
	goto bt
gL:
	gZ = nr
	goto gM
gN:
	Br = *(*int32)(unsafe.Add(a, uint32(bF)+8))
	*(*int32)(unsafe.Add(a, uint32(eb))) = gZ
	*(*int32)(unsafe.Add(a, uint32(eb)+4)) = Br
	m.G0 = bF + 16
	goto gO
I:
	goto gt
gs:
	Fn9637(m, cM)
	a = m.M
	goto I
gP:
	vw = *(*int64)(unsafe.Add(a, uint32(b)+620))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = vw
	vx = *(*int64)(unsafe.Add(a, uint32(b)+628))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = vx
	BN = *(*int32)(unsafe.Add(a, uint32(b)+636))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = BN
	vy = *(*int64)(unsafe.Add(a, uint32(b)+612))
	BO = *(*int32)(unsafe.Add(a, uint32(b)+608))
	cT = 1
	cU = nB
	cs = vy
	cV = BO
	goto a9
gy:
	BI = m.G0
	g5 = BI - 16
	m.G0 = g5
	ef = Fn4125(m)
	a = m.M
	if ef == 0 {
		i5 = 0
		goto gQ
	}
	BJ = *(*int32)(unsafe.Add(a, uint32(ef)+4))
	BK = *(*int32)(unsafe.Add(a, _consts[23]))
	if BK == 2 {
		goto gR
	}
	Fn8564(m, g5+15)
	a = m.M
gR:
	BL = *(*int32)(unsafe.Add(a, _consts[24]))
	if BJ == BL {
		goto gS
	}
	Fn8565(m, b+608, ef)
	a = m.M
	i5 = 1
gQ:
	*(*int64)(unsafe.Add(a, uint32(b+600))) = i5
	m.G0 = g5 + 16
	BM = *(*int32)(unsafe.Add(a, uint32(b)+600))
	if BM != 0 {
		goto gj
	}
	ck = b + 168
	eg = Fn12722(m, 8)
	a = m.M
	if eg != 0 {
		goto gT
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
gv:
	ee = Fn12723(m, 7)
	a = m.M
	if ee == 0 {
		goto gl
	}
	BF = 0
	BG = *(*int32)(unsafe.Add(a, _consts[55]))
	*(*int32)(unsafe.Add(a, uint32(ee)+3)) = BG
	BH = *(*int32)(unsafe.Add(a, _consts[56]))
	*(*int32)(unsafe.Add(a, uint32(ee))) = BH
	g4 = *(*int32)(unsafe.Add(a, uint32(l2)))
	af = Fn12723(m, 72)
	a = m.M
	if af == 0 {
		goto gk
	}
	nK = *(*int32)(unsafe.Add(a, uint32(g4)))
	if 1073741823 < nK {
		goto gU
	}
	*(*int32)(unsafe.Add(a, uint32(g4))) = nK + 1
gU:
	nL = -1
	*(*int32)(unsafe.Add(a, uint32(af)+56)) = nL
	*(*int32)(unsafe.Add(a, uint32(af)+40)) = g3
	*(*int32)(unsafe.Add(a, uint32(af)+36)) = cg
	*(*int64)(unsafe.Add(a, uint32(af)+28)) = 7
	*(*int32)(unsafe.Add(a, uint32(af)+24)) = ee
	*(*int64)(unsafe.Add(a, uint32(af)+16)) = 32212254745
	*(*int32)(unsafe.Add(a, uint32(af)+4)) = g4
	*(*int32)(unsafe.Add(a, uint32(af))) = nL
	cT = 0
	cU = 1
	cs = 1
	cV = af
	goto a9
gw:
	aB = b + 600
	Bv = 20539412
	nC = b + 528
	Bw = 0
	Bx = m.G0
	B = Bx - 64
	m.G0 = B
	nD = *(*int32)(unsafe.Add(a, _consts[21]))
	*(*int32)(unsafe.Add(a, _consts[21])) = Bw
	nE = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = nE
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = nD
	vq = *(*int64)(unsafe.Add(a, uint32(nC)))
	*(*int64)(unsafe.Add(a, uint32(B))) = vq
	By = *(*int32)(unsafe.Add(a, uint32(nC)+8))
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = By
	nF = 20539416
	Bz = *(*int32)(unsafe.Add(a, _consts[43]))
	if Bz != 2 {
		goto gV
	}
	nG = 0
	*(*int32)(unsafe.Add(a, uint32(aB))) = nG
	*(*int32)(unsafe.Add(a, uint32(aB)+4)) = nF
	Fn4273(m, nE)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[21])) = nD
	BA = int32(*(*uint8)(unsafe.Add(a, _consts[22])))
	if BA == nG {
		goto ah
	}
	Fn8563(m)
	a = m.M
ah:
	m.G0 = B + 64
	BC = *(*int32)(unsafe.Add(a, uint32(b)+600))
	if BC != 0 {
		goto gP
	}
	BD = *(*int32)(unsafe.Add(a, uint32(b)+604))
	nJ = BD
	goto gx
gV:
	Fn9145(m, B+24, Bv, B)
	a = m.M
	vr = *(*int64)(unsafe.Add(a, uint32(B)+24))
	if vr == 1 {
		vs = *(*int64)(unsafe.Add(a, uint32(B)+56))
		*(*int64)(unsafe.Add(a, uint32(aB)+32)) = vs
		vt = *(*int64)(unsafe.Add(a, uint32(B)+48))
		*(*int64)(unsafe.Add(a, uint32(aB)+24)) = vt
		vu = *(*int64)(unsafe.Add(a, uint32(B)+40))
		*(*int64)(unsafe.Add(a, uint32(aB)+16)) = vu
		vv = *(*int64)(unsafe.Add(a, uint32(B)+32))
		*(*int64)(unsafe.Add(a, uint32(aB)+8)) = vv
		*(*int32)(unsafe.Add(a, uint32(aB))) = 1
		goto ah
	}
	nH = 0
	*(*int32)(unsafe.Add(a, uint32(aB))) = nH
	BB = *(*int32)(unsafe.Add(a, _consts[44]))
	if BB != 0 {
		goto gW
	}
	nI = nH
gX:
	*(*int32)(unsafe.Add(a, uint32(aB)+4)) = nI
	goto ah
gW:
	nI = nF
	goto gX
gS:
	Fn8570(m, ef)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
gY:
	goto bl
gT:
	*(*int32)(unsafe.Add(a, uint32(eg)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(eg))) = 19765396
	nM = 0
	*(*uint8)(unsafe.Add(a, uint32(ck)+28)) = uint8(nM)
	*(*int32)(unsafe.Add(a, uint32(ck)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(ck)+20)) = eg
	*(*int32)(unsafe.Add(a, uint32(ck)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(ck)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(ck))) = uint8(nM)
	goto gY
gc:
	g8 = b + 116
	nW = *(*int32)(unsafe.Add(a, uint32(g8)+4))
	nX = *(*int32)(unsafe.Add(a, uint32(g8)+8))
	if nX == 0 {
		goto gZ
	}
	nY = nX
	bH = nW
g0:
	Fn9357(m, bH+16)
	a = m.M
	nZ = bH + 56
	BZ = *(*int32)(unsafe.Add(a, uint32(nZ)))
	if BZ == -1 {
		goto g1
	}
	Fn9358(m, nZ)
	a = m.M
g1:
	B0 = *(*int32)(unsafe.Add(a, uint32(bH)))
	if B0 != -1 {
		goto g2
	}
	ei = *(*int32)(unsafe.Add(a, uint32(bH+4)))
	B1 = 0
	B2 = *(*int32)(unsafe.Add(a, _consts[21]))
	if B1 < B2 {
		goto g3
	}
	Fn8601(m, ei)
	a = m.M
J:
	n2 = nY + -1
	if n2 != 0 {
		nY = n2
		bH = bH + 72
		goto g0
	}
gZ:
	B3 = *(*int32)(unsafe.Add(a, uint32(g8)))
	if B3 == 0 {
		goto g4
	}
	Fn12725(m, nW)
	a = m.M
g4:
	a4 = -1
	a5 = ed
	aI = fs
	a6 = g6
	goto h
gg:
	Fn9645(m, bG)
	a = m.M
	goto H
gh:
	nT = *(*int32)(unsafe.Add(a, uint32(eh)))
	if 1073741823 < nT {
		goto H
	}
	nU = nT + -1
	*(*int32)(unsafe.Add(a, uint32(eh))) = nU
	if nU != 0 {
		goto H
	}
	Fn2144(m, eh)
	a = m.M
	goto H
g2:
	Fn9645(m, bH)
	a = m.M
	goto J
g3:
	n0 = *(*int32)(unsafe.Add(a, uint32(ei)))
	if 1073741823 < n0 {
		goto J
	}
	n1 = n0 + -1
	*(*int32)(unsafe.Add(a, uint32(ei))) = n1
	if n1 != 0 {
		goto J
	}
	Fn2144(m, ei)
	a = m.M
	goto J
f8:
	Fn9645(m, bI)
	a = m.M
	goto G
f9:
	n6 = *(*int32)(unsafe.Add(a, uint32(ek)))
	if 1073741823 < n6 {
		goto G
	}
	n7 = n6 + -1
	*(*int32)(unsafe.Add(a, uint32(ek))) = n7
	if n7 != 0 {
		goto G
	}
	Fn2144(m, ek)
	a = m.M
	goto G
f2:
	oa = m8
	goto f3
f4:
	if E == 0 {
		goto f1
	}
	if i == 0 {
		goto K
	}
	Cb = 0
	Cc = *(*int32)(unsafe.Add(a, _consts[21]))
	if Cb < Cc {
		goto g5
	}
	Fn8601(m, i)
	a = m.M
K:
	oe = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < oe {
		goto bu
	}
	of = oe + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = of
	if of != 0 {
		goto bu
	}
	Fn2144(m, u)
	a = m.M
bu:
	og = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < og {
		goto bv
	}
	oh = og + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = oh
	if oh != 0 {
		goto bv
	}
	Fn2144(m, d)
	a = m.M
bv:
	cN = b + 264
	hf = *(*int32)(unsafe.Add(a, uint32(cN)+40))
	oi = *(*int32)(unsafe.Add(a, uint32(hf)))
	if 1073741823 < oi {
		goto bw
	}
	oj = oi + -1
	*(*int32)(unsafe.Add(a, uint32(hf))) = oj
	if oj != 0 {
		goto bw
	}
	Fn2144(m, hf)
	a = m.M
bw:
	ok = *(*int32)(unsafe.Add(a, uint32(cN)))
	if ok == -2 {
		goto L
	}
	if ok != -1 {
		goto g6
	}
	hg = *(*int32)(unsafe.Add(a, uint32(cN)+8))
	hh = *(*int32)(unsafe.Add(a, uint32(cN)+4))
	ol = *(*int32)(unsafe.Add(a, uint32(hh)))
	if 1073741823 < ol {
		goto bx
	}
	om = ol + -1
	*(*int32)(unsafe.Add(a, uint32(hh))) = om
	if om != 0 {
		goto bx
	}
	Fn2144(m, hh)
	a = m.M
bx:
	on = *(*int32)(unsafe.Add(a, uint32(hg)))
	if 1073741823 < on {
		goto L
	}
	oo = on + -1
	*(*int32)(unsafe.Add(a, uint32(hg))) = oo
	if oo != 0 {
		goto L
	}
	Fn2144(m, hg)
	a = m.M
g7:
	el = aC
	op = E
	goto bh
g5:
	oc = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < oc {
		goto K
	}
	od = oc + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = od
	if od != 0 {
		goto K
	}
	Fn2144(m, i)
	a = m.M
	goto K
L:
	goto g7
g6:
	Fn9637(m, cN)
	a = m.M
	goto L
l:
	oA = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < oA {
		goto by
	}
	oB = oA + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = oB
	if oB != 0 {
		goto by
	}
	Fn2144(m, u)
	a = m.M
by:
	oC = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < oC {
		bC = aZ
		N = aC
		O = E
		ae = em
		goto q
	}
	oD = oC + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = oD
	if oD != 0 {
		bC = aZ
		N = aC
		O = E
		ae = em
		goto q
	}
	pi = aZ
	pj = aC
	pk = E
	pl = em
	goto ba
f0:
	if fC == 0 {
		aZ = aD
		goto l
	}
	Cn = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if uint32(Cn) <= uint32(cf) {
		aZ = aD
		goto l
	}
	eq = Fn12723(m, 7)
	a = m.M
	if eq == 0 {
		goto g8
	}
	Co = 0
	Cp = *(*int32)(unsafe.Add(a, _consts[55]))
	*(*int32)(unsafe.Add(a, uint32(eq)+3)) = Cp
	Cq = *(*int32)(unsafe.Add(a, _consts[56]))
	*(*int32)(unsafe.Add(a, uint32(eq))) = Cq
	hl = *(*int32)(unsafe.Add(a, uint32(l2)))
	ag = Fn12723(m, 72)
	a = m.M
	if ag == 0 {
		goto g9
	}
	oy = *(*int32)(unsafe.Add(a, uint32(hl)))
	if 1073741823 < oy {
		goto ha
	}
	*(*int32)(unsafe.Add(a, uint32(hl))) = oy + 1
ha:
	oz = -1
	*(*int32)(unsafe.Add(a, uint32(ag)+56)) = oz
	*(*int32)(unsafe.Add(a, uint32(ag)+44)) = cf
	*(*int64)(unsafe.Add(a, uint32(ag)+36)) = 7
	*(*int32)(unsafe.Add(a, uint32(ag)+32)) = eq
	*(*int32)(unsafe.Add(a, uint32(ag)+28)) = 7
	*(*int64)(unsafe.Add(a, uint32(ag)+16)) = 2147483674
	*(*int32)(unsafe.Add(a, uint32(ag)+4)) = hl
	*(*int32)(unsafe.Add(a, uint32(ag))) = oz
	ah = 0
	ai = 1
	U = 1
	aj = ag
	goto e
fU:
	Cl = 0
	Cm = *(*int32)(unsafe.Add(a, _consts[21]))
	if Cl < Cm {
		goto hb
	}
	Fn8601(m, aY)
	a = m.M
	aZ = aD
	goto l
fY:
	Fn8570(m, en)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
fW:
	Fn8566(m, cl+8)
	a = m.M
	goto fZ
hb:
	hk = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < hk {
		aZ = hk
		goto l
	}
	ep = hk + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = ep
	if ep != 0 {
		aZ = ep
		goto l
	}
	Fn2144(m, aY)
	a = m.M
	aZ = ep
	goto l
g9:
	Fn11121(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g8:
	Fn8571(m, 1, 7)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ai:
	if i == 0 {
		a0 = bN
		a1 = bO
		a2 = bP
		a3 = bQ
		goto k
	}
	CQ = 0
	CR = *(*int32)(unsafe.Add(a, _consts[21]))
	if CQ < CR {
		goto hc
	}
	Fn8601(m, i)
	a = m.M
	a0 = bN
	a1 = bO
	a2 = bP
	a3 = bQ
	goto k
fS:
	Fn9637(m, b+424)
	a = m.M
	bN = aD
	bO = aC
	bP = E
	bQ = hm
	goto ai
hd:
	Fn8571(m, 8, 48)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
fR:
	if aD != 0 {
		goto he
	}
	oE = *(*int32)(unsafe.Add(a, uint32(b)+432))
	Cr = *(*int32)(unsafe.Add(a, uint32(b)+428))
	cP = *(*int32)(unsafe.Add(a, uint32(b)+436))
	Cs = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if uint32(cP) <= uint32(Cs-E) {
		goto hf
	}
	er = b + 116
	Ct = m.G0
	bK = Ct - 16
	m.G0 = bK
	hn = cP + E
	if uint32(cP) <= uint32(hn) {
		goto hg
	}
	oF = 0
	Fn8633(m, oF, oF)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
he:
	oZ = *(*int32)(unsafe.Add(a, uint32(gN)+4))
	o0 = *(*int32)(unsafe.Add(a, uint32(gN)+8))
	if o0 == 0 {
		goto hh
	}
	o1 = o0
	bM = oZ
hi:
	Fn9357(m, bM+16)
	a = m.M
	o2 = bM + 56
	CI = *(*int32)(unsafe.Add(a, uint32(o2)))
	if CI == -1 {
		goto hj
	}
	Fn9358(m, o2)
	a = m.M
hj:
	CJ = *(*int32)(unsafe.Add(a, uint32(bM)))
	if CJ != -1 {
		goto hk
	}
	ev = *(*int32)(unsafe.Add(a, uint32(bM+4)))
	CK = 0
	CL = *(*int32)(unsafe.Add(a, _consts[21]))
	if CK < CL {
		goto hl
	}
	Fn8601(m, ev)
	a = m.M
M:
	o5 = o1 + -1
	if o5 != 0 {
		o1 = o5
		bM = bM + 72
		goto hi
	}
hh:
	CM = *(*int32)(unsafe.Add(a, uint32(gN)))
	if CM == 0 {
		goto hm
	}
	Fn12725(m, oZ)
	a = m.M
hm:
	bN = aD
	bO = aC
	bP = E
	bQ = hm
	goto ai
bz:
	if Cr != 0 {
		Fn12726(m, oE)
		a = m.M
	}
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = eu
	bN = oX
	bO = oY
	bP = eu
	bQ = eu
	goto ai
bA:
	oI = 72
	ht = oE
	hu = hr + hs*oI
	oJ = cP * oI
	oK = hs
hn:
	base.MemoryCopy(m, b+600, ht, int32(72))
	oL = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < oL {
		goto ho
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = oL + 1
ho:
	Fn9690(m, b+528, d)
	a = m.M
	oM = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < oM {
		goto bB
	}
	oN = oM + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = oN
	if oN != 0 {
		goto bB
	}
	Fn2144(m, d)
	a = m.M
bB:
	oO = *(*int32)(unsafe.Add(a, uint32(b)+656))
	if oO == -1 {
		goto hp
	}
	hv = *(*int32)(unsafe.Add(a, uint32(b)+664))
	if hv != oO {
		goto bC
	}
	CB = m.G0
	bL = CB - 16
	m.G0 = bL
	hw = 4
	oP = *(*int32)(unsafe.Add(a, uint32(aX)))
	CC = *(*int32)(unsafe.Add(a, uint32(aX)+4))
	oQ = oP << 1
	if uint32(hw) < uint32(oQ) {
		goto hq
	}
	hx = hw
hr:
	Fn8635(m, bL+hw, oP, CC, hx, 8, 16)
	a = m.M
	CD = *(*int32)(unsafe.Add(a, uint32(bL)+4))
	if CD != 1 {
		goto hs
	}
	CE = *(*int32)(unsafe.Add(a, uint32(bL)+8))
	CF = *(*int32)(unsafe.Add(a, uint32(bL)+12))
	Fn8633(m, CE, CF)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
hf:
	if cP == 0 {
		oX = aD
		oY = aC
		eu = E
		goto bz
	}
	hr = aC
	hs = E
	goto bA
ht:
	Cz = *(*int32)(unsafe.Add(a, uint32(b)+120))
	CA = *(*int32)(unsafe.Add(a, uint32(b)+124))
	hr = Cz
	hs = CA
	goto bA
hg:
	ho = 4
	oG = *(*int32)(unsafe.Add(a, uint32(er)))
	Cu = *(*int32)(unsafe.Add(a, uint32(er)+4))
	oH = oG << 1
	if uint32(hn) < uint32(oH) {
		goto hu
	}
	hp = hn
hv:
	if uint32(hp) < uint32(ho) {
		goto hw
	}
	hq = hp
hx:
	Fn8635(m, bK+ho, oG, Cu, hq, 8, 72)
	a = m.M
	Cv = *(*int32)(unsafe.Add(a, uint32(bK)+4))
	if Cv != 1 {
		goto hy
	}
	Cw = *(*int32)(unsafe.Add(a, uint32(bK)+8))
	Cx = *(*int32)(unsafe.Add(a, uint32(bK)+12))
	Fn8633(m, Cw, Cx)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
hu:
	hp = oH
	goto hv
hw:
	hq = ho
	goto hx
hy:
	Cy = *(*int32)(unsafe.Add(a, uint32(bK)+8))
	*(*int32)(unsafe.Add(a, uint32(er))) = hq
	*(*int32)(unsafe.Add(a, uint32(er)+4)) = Cy
	m.G0 = bK + 16
	goto ht
hz:
	oX = oU
	oY = hr
	eu = oV
	goto bz
bD:
	et = 72
	*(*int32)(unsafe.Add(a, uint32(b)+664)) = oS
	oT = b + 528
	base.MemoryCopy(m, oT, b+600, et)
	base.MemoryCopy(m, hu, oT, et)
	oU = hu + et
	oV = oK + 1
	oW = oJ + -72
	if oW != 0 {
		ht = ht + et
		hu = oU
		oJ = oW
		oK = oV
		goto hn
	}
	goto hz
hp:
	es = Fn12723(m, 48)
	a = m.M
	if es == 0 {
		goto hd
	}
	vS = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(es)+8)) = vS
	vT = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(es))) = vT
	*(*int32)(unsafe.Add(a, uint32(b)+660)) = es
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = 3
	oS = 1
	goto bD
bC:
	CH = *(*int32)(unsafe.Add(a, uint32(b)+660))
	oR = CH + hv<<4
	vQ = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(oR))) = vQ
	vR = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(oR)+8)) = vR
	oS = hv + 1
	goto bD
hq:
	hx = oQ
	goto hr
hs:
	CG = *(*int32)(unsafe.Add(a, uint32(bL)+8))
	*(*int32)(unsafe.Add(a, uint32(aX))) = hx
	*(*int32)(unsafe.Add(a, uint32(aX)+4)) = CG
	m.G0 = bL + 16
	goto bC
hk:
	Fn9645(m, bM)
	a = m.M
	goto M
hl:
	o3 = *(*int32)(unsafe.Add(a, uint32(ev)))
	if 1073741823 < o3 {
		goto M
	}
	o4 = o3 + -1
	*(*int32)(unsafe.Add(a, uint32(ev))) = o4
	if o4 != 0 {
		goto M
	}
	Fn2144(m, ev)
	a = m.M
	goto M
fT:
	o6 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < o6 {
		ah = bJ
		ai = cR
		U = cr
		aj = cQ
		goto e
	}
	o7 = o6 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = o7
	if o7 != 0 {
		ah = bJ
		ai = cR
		U = cr
		aj = cQ
		goto e
	}
	Fn2144(m, i)
	a = m.M
	ah = bJ
	ai = cR
	U = cr
	aj = cQ
	goto e
hc:
	o8 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < o8 {
		a0 = bN
		a1 = bO
		a2 = bP
		a3 = bQ
		goto k
	}
	o9 = o8 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = o9
	if o9 != 0 {
		a0 = bN
		a1 = bO
		a2 = bP
		a3 = bQ
		goto k
	}
	Fn2144(m, i)
	a = m.M
	a0 = bN
	a1 = bO
	a2 = bP
	a3 = bQ
	goto k
E:
	goto fK
fJ:
	Fn9637(m, cS)
	a = m.M
	goto E
fO:
	Fn9645(m, bR)
	a = m.M
	goto F
fP:
	px = *(*int32)(unsafe.Add(a, uint32(ez)))
	if 1073741823 < px {
		goto F
	}
	py = px + -1
	*(*int32)(unsafe.Add(a, uint32(ez))) = py
	if py != 0 {
		goto F
	}
	Fn2144(m, ez)
	a = m.M
	goto F
dF:
	cn = b + 680
	eC = Fn12722(m, 8)
	a = m.M
	if eC != 0 {
		goto hA
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dH:
	Fn11406(m, cm+4)
	a = m.M
	goto aC
hB:
	pJ = dr
	goto dI
hA:
	*(*int32)(unsafe.Add(a, uint32(eC)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(eC))) = 19765396
	pI = 0
	*(*uint8)(unsafe.Add(a, uint32(cn)+28)) = uint8(pI)
	*(*int32)(unsafe.Add(a, uint32(cn)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(cn)+20)) = eC
	*(*int32)(unsafe.Add(a, uint32(cn)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(cn)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(cn))) = uint8(pI)
	goto hB
dC:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dz:
	pS = Fn4220(m, 20190240)
	a = m.M
	if pS != 0 {
		a7 = pS
		goto dA
	}
	Fn1777(m, 20193444)
	a = m.M
	q = 0
	goto dB
bE:
	Fn2144(m, e)
	a = m.M
	bS = sb
	Q = sc
	R = sd
	ak = se
	goto p
f:
	r7 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < r7 {
		goto bF
	}
	r8 = r7 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = r8
	if r8 != 0 {
		goto bF
	}
	Fn2144(m, w)
	a = m.M
bF:
	r9 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < r9 {
		e7 = an
		e8 = ao
		df = V
		e9 = ap
		goto v
	}
	sa = r9 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = sa
	if sa != 0 {
		e7 = an
		e8 = ao
		df = V
		e9 = ap
		goto v
	}
	Fn2144(m, e)
	a = m.M
	e7 = an
	e8 = ao
	df = V
	e9 = ap
	goto v
m:
	r3 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < r3 {
		goto bG
	}
	r4 = r3 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = r4
	if r4 != 0 {
		goto bG
	}
	Fn2144(m, w)
	a = m.M
bG:
	r5 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < r5 {
		bS = bb
		Q = bc
		R = bd
		ak = be
		goto p
	}
	r6 = r5 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = r6
	if r6 != 0 {
		bS = bb
		Q = bc
		R = bd
		ak = be
		goto p
	}
	sb = bb
	sc = bc
	sd = bd
	se = be
	goto bE
bH:
	switch bZ {
	case 0:
		goto hC
	default:
	case 2:
		goto hD
	}
	w4 = *(*int64)(unsafe.Add(a, uint32(b)+444))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = w4
	w5 = *(*int64)(unsafe.Add(a, uint32(b)+452))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = w5
	Fd = *(*int32)(unsafe.Add(a, uint32(b)+460))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Fd
	ct = *(*int64)(unsafe.Add(a, uint32(b)+436))
	c4 = *(*int32)(unsafe.Add(a, uint32(b)+432))
	c5 = *(*int32)(unsafe.Add(a, uint32(b)+428))
	if j == 0 {
		an = bZ
		ao = c5
		V = ct
		ap = c4
		goto f
	}
	Fe = 0
	Ff = *(*int32)(unsafe.Add(a, _consts[21]))
	if Fe < Ff {
		goto hE
	}
	Fn8601(m, j)
	a = m.M
	an = bZ
	ao = c5
	V = ct
	ap = c4
	goto f
bI:
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+428))
	if j == 0 {
		goto hF
	}
	c2 = b + 600
	ED = m.G0
	cp = ED - 48
	m.G0 = cp
	EE = Fn1807(m, q, j, a9)
	a = m.M
	if -1 < EE {
		jc = 0
		goto hG
	}
	eY = Fn4125(m)
	a = m.M
	if eY == 0 {
		goto hH
	}
	EF = *(*int32)(unsafe.Add(a, uint32(eY)+4))
	EG = *(*int32)(unsafe.Add(a, _consts[23]))
	if EG == 2 {
		goto hI
	}
	Fn8564(m, cp+47)
	a = m.M
hI:
	EH = *(*int32)(unsafe.Add(a, _consts[24]))
	if EF == EH {
		goto hJ
	}
	Fn8565(m, cp+8, eY)
	a = m.M
hK:
	eZ = cp + 8
	wT = *(*int64)(unsafe.Add(a, uint32(eZ)+24))
	*(*int64)(unsafe.Add(a, uint32(c2)+32)) = wT
	wU = *(*int64)(unsafe.Add(a, uint32(eZ)+16))
	*(*int64)(unsafe.Add(a, uint32(c2)+24)) = wU
	wV = *(*int64)(unsafe.Add(a, uint32(eZ)+8))
	*(*int64)(unsafe.Add(a, uint32(c2)+16)) = wV
	wW = *(*int64)(unsafe.Add(a, uint32(eZ)))
	*(*int64)(unsafe.Add(a, uint32(c2)+8)) = wW
	jc = 1
hG:
	*(*int64)(unsafe.Add(a, uint32(c2))) = jc
	rn = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < rn {
		goto bJ
	}
	ro = rn + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = ro
	if ro != 0 {
		goto bJ
	}
	Fn2144(m, a9)
	a = m.M
bJ:
	rp = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < rp {
		goto bK
	}
	rq = rp + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = rq
	if rq != 0 {
		goto bK
	}
	Fn2144(m, j)
	a = m.M
bK:
	m.G0 = cp + 48
	EI = *(*int32)(unsafe.Add(a, uint32(b)+600))
	if EI == 0 {
		goto hL
	}
	wX = *(*int64)(unsafe.Add(a, uint32(b)+620))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = wX
	wY = *(*int64)(unsafe.Add(a, uint32(b)+628))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = wY
	EJ = *(*int32)(unsafe.Add(a, uint32(b)+636))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = EJ
	wZ = *(*int64)(unsafe.Add(a, uint32(b)+612))
	EK = *(*int32)(unsafe.Add(a, uint32(b)+608))
	an = 1
	ao = aG
	V = wZ
	ap = EK
	goto f
hM:
	Fn10267(m, b+424, ce, b+380, l3)
	a = m.M
	rl = 0
	rm = *(*int32)(unsafe.Add(a, uint32(b)+424))
	if rm != -1 {
		bZ = rm
		ih = rl
		goto bH
	}
	eX = rl
	goto bI
bL:
	ic = *(*int32)(unsafe.Add(a, uint32(b)+116))
	fv = base.I64_extend_i32_u(ri)
	id = 0
	rj = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < rj {
		bf = id
		bg = ic
		aJ = fv
		bh = eW
		goto c
	}
	rk = rj + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = rk
	if rk != 0 {
		bf = id
		bg = ic
		aJ = fv
		bh = eW
		goto c
	}
	Fn2144(m, q)
	a = m.M
	bf = id
	bg = ic
	aJ = fv
	bh = eW
	goto c
bM:
	q2 = 0
	aG = base.B2i32(Dq != q2) & base.B2i32(Dr == -2)
	if aG != 0 {
		goto hN
	}
	q3 = q2
hO:
	*(*uint8)(unsafe.Add(a, uint32(l3)+37)) = uint8(q3)
	if fB&1 != 0 {
		goto hP
	}
	Fn10267(m, b+424, ce, b+380, l3)
	a = m.M
	q4 = *(*int32)(unsafe.Add(a, uint32(b)+424))
	if q4 == -1 {
		eX = h8
		goto bI
	}
	bZ = q4
	ih = h8
	goto bH
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = h6
	eU = b + 152
	qW = *(*int32)(unsafe.Add(a, uint32(eU)+12))
	h7 = *(*int32)(unsafe.Add(a, uint32(eU)+4))
	Eu = base.I32_div_u_s(qW-h7, int32(72))
	if qW == h7 {
		goto hQ
	}
	bY = h7
	qX = Eu
hR:
	Fn9357(m, bY+16)
	a = m.M
	qY = bY + 56
	Ev = *(*int32)(unsafe.Add(a, uint32(qY)))
	if Ev == -1 {
		goto hS
	}
	Fn9358(m, qY)
	a = m.M
hS:
	Ew = *(*int32)(unsafe.Add(a, uint32(bY)))
	if Ew != -1 {
		goto hT
	}
	eV = *(*int32)(unsafe.Add(a, uint32(bY+4)))
	Ex = 0
	Ey = *(*int32)(unsafe.Add(a, _consts[21]))
	if Ex < Ey {
		goto hU
	}
	Fn8601(m, eV)
	a = m.M
N:
	q1 = qX + -1
	if q1 != 0 {
		bY = bY + 72
		qX = q1
		goto hR
	}
hQ:
	Ez = *(*int32)(unsafe.Add(a, uint32(eU)+8))
	if Ez == 0 {
		goto hV
	}
	EA = *(*int32)(unsafe.Add(a, uint32(eU)))
	Fn12725(m, EA)
	a = m.M
hV:
	aF = h3
	F = h4
	j = 0
	h8 = h5
	goto bM
hW:
	h3 = hK
	h4 = p7
	h5 = eI
	h6 = S + 72
	goto aj
bN:
	qG = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < qG {
		goto bO
	}
	qH = qG + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = qH
	if qH != 0 {
		goto bO
	}
	Fn2144(m, q)
	a = m.M
bO:
	if eO != 0 {
		goto hX
	}
	Ej = *(*int32)(unsafe.Add(a, uint32(hG)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Ej
	wR = *(*int64)(unsafe.Add(a, uint32(hG)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = wR
	wS = *(*int64)(unsafe.Add(a, uint32(hG)))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = wS
	h1 = b + 116
	qI = *(*int32)(unsafe.Add(a, uint32(h1)+4))
	qJ = *(*int32)(unsafe.Add(a, uint32(h1)+8))
	if qJ == 0 {
		goto hY
	}
	qK = qJ
	bW = qI
hZ:
	Fn9357(m, bW+16)
	a = m.M
	qL = bW + 56
	Ek = *(*int32)(unsafe.Add(a, uint32(qL)))
	if Ek == -1 {
		goto h0
	}
	Fn9358(m, qL)
	a = m.M
h0:
	El = *(*int32)(unsafe.Add(a, uint32(bW)))
	if El != -1 {
		goto h1
	}
	eS = *(*int32)(unsafe.Add(a, uint32(bW+4)))
	Em = 0
	En = *(*int32)(unsafe.Add(a, _consts[21]))
	if Em < En {
		goto h2
	}
	Fn8601(m, eS)
	a = m.M
O:
	qO = qK + -1
	if qO != 0 {
		qK = qO
		bW = bW + 72
		goto hZ
	}
hY:
	Eo = *(*int32)(unsafe.Add(a, uint32(h1)))
	if Eo == 0 {
		goto h3
	}
	Fn12725(m, qI)
	a = m.M
h3:
	bf = 1
	bg = eO
	aJ = fu
	bh = h0
	goto c
bP:
	wQ = *(*int64)(unsafe.Add(a, uint32(b)+84))
	Ei = *(*int32)(unsafe.Add(a, uint32(b)+80))
	fu = wQ
	h0 = Ei
	goto bN
h4:
	wM = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = wM
	wN = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = wN
	wO = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = wO
	wP = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = wP
	goto bP
h5:
	Fn11121(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h6:
	Fn8571(m, 1, 7)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h7:
	Fn8571(m, 8, 48)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h8:
	Fn8571(m, 8, 48)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h9:
	Fn8571(m, 1, 5)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ia:
	Fn9637(m, b+384)
	a = m.M
	bb = bS
	bc = Q
	bd = R
	be = ak
	goto m
ib:
	wJ = *(*int64)(unsafe.Add(a, uint32(b)+404))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = wJ
	wK = *(*int64)(unsafe.Add(a, uint32(b)+412))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = wK
	Ef = *(*int32)(unsafe.Add(a, uint32(b)+420))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Ef
	wL = *(*int64)(unsafe.Add(a, uint32(b)+396))
	Eg = *(*int32)(unsafe.Add(a, uint32(b)+392))
	Eh = *(*int32)(unsafe.Add(a, uint32(b)+388))
	an = p3
	ao = Eh
	V = wL
	ap = Eg
	goto f
dD:
	c0 = b + 264
	hU = *(*int32)(unsafe.Add(a, uint32(c0)+40))
	qn = *(*int32)(unsafe.Add(a, uint32(hU)))
	if 1073741823 < qn {
		goto bQ
	}
	qo = qn + -1
	*(*int32)(unsafe.Add(a, uint32(hU))) = qo
	if qo != 0 {
		goto bQ
	}
	Fn2144(m, hU)
	a = m.M
bQ:
	qp = *(*int32)(unsafe.Add(a, uint32(c0)))
	if qp == -2 {
		goto P
	}
	if qp != -1 {
		goto ic
	}
	hV = *(*int32)(unsafe.Add(a, uint32(c0)+8))
	hW = *(*int32)(unsafe.Add(a, uint32(c0)+4))
	qq = *(*int32)(unsafe.Add(a, uint32(hW)))
	if 1073741823 < qq {
		goto bR
	}
	qr = qq + -1
	*(*int32)(unsafe.Add(a, uint32(hW))) = qr
	if qr != 0 {
		goto bR
	}
	Fn2144(m, hW)
	a = m.M
bR:
	qs = *(*int32)(unsafe.Add(a, uint32(hV)))
	if 1073741823 < qs {
		goto P
	}
	qt = qs + -1
	*(*int32)(unsafe.Add(a, uint32(hV))) = qt
	if qt != 0 {
		goto P
	}
	Fn2144(m, hV)
	a = m.M
id:
	if R != 0 {
		eW = Q
		ri = R
		goto bL
	}
	if fD == 0 {
		qu = bS
		goto ie
	}
	hX = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if uint32(hX) < uint32(cg) {
		goto ig
	}
	qu = hX
ie:
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = 7
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = 19580388
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = 11
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = 19582823
	DU = *(*int32)(unsafe.Add(a, _consts[43]))
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = b + 424
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = b + 264
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = b + 719
	if DU != 2 {
		goto ih
	}
	qC = 20539416
ii:
	D4 = *(*int32)(unsafe.Add(a, uint32(qC)))
	eO = Fn862(m, D4, q)
	a = m.M
	if eO == 0 {
		goto ij
	}
	fu = ja
	h0 = Q
	goto bN
dE:
	Dq = int32(*(*uint8)(unsafe.Add(a, uint32(b)+324)))
	Dr = *(*int32)(unsafe.Add(a, uint32(b)+264))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+380)) = w
	Fn10267(m, b+384, fA, b+148, l3)
	a = m.M
	p3 = *(*int32)(unsafe.Add(a, uint32(b)+384))
	switch p3 + 1 {
	case 0:
	case 1:
		goto ik
	default:
		goto ib
	case 3:
		goto ia
	}
	DT = *(*int32)(unsafe.Add(a, uint32(b)+388))
	aF = Q
	F = R
	j = DT
	h8 = ak
	goto bM
ik:
	p4 = *(*int32)(unsafe.Add(a, uint32(b)+396))
	eG = *(*int32)(unsafe.Add(a, uint32(b)+392))
	Ds = *(*int32)(unsafe.Add(a, uint32(b)+388))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = Ds
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = eG
	p5 = p4 * 72
	p6 = eG + p5
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = p6
	if p4 == 0 {
		h3 = Q
		h4 = R
		h5 = ak
		h6 = eG
		goto aj
	}
	eH = 0
	hK = Q
	p7 = R
	eI = ak
il:
	S = eG + eH
	eJ = *(*int32)(unsafe.Add(a, uint32(S+56)))
	if eJ == -2 {
		goto hW
	}
	wo = *(*int64)(unsafe.Add(a, uint32(S+60)))
	*(*int64)(unsafe.Add(a, uint32(p2))) = wo
	Dt = *(*int32)(unsafe.Add(a, uint32(S+68)))
	*(*int32)(unsafe.Add(a, uint32(p2)+8)) = Dt
	*(*int32)(unsafe.Add(a, uint32(b)+480)) = eJ
	wp = *(*int64)(unsafe.Add(a, uint32(S)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = wp
	wq = *(*int64)(unsafe.Add(a, uint32(S)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = wq
	wr = *(*int64)(unsafe.Add(a, uint32(S)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = wr
	ws = *(*int64)(unsafe.Add(a, uint32(S)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = ws
	wt = *(*int64)(unsafe.Add(a, uint32(S)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = wt
	wu = *(*int64)(unsafe.Add(a, uint32(S)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = wu
	wv = *(*int64)(unsafe.Add(a, uint32(S)))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = wv
	cX = Fn12723(m, 5)
	a = m.M
	if cX == 0 {
		goto h9
	}
	Du = 0
	Dv = int32(*(*uint8)(unsafe.Add(a, _consts[53])))
	*(*uint8)(unsafe.Add(a, uint32(cX)+4)) = uint8(Dv)
	Dw = *(*int32)(unsafe.Add(a, _consts[54]))
	*(*int32)(unsafe.Add(a, uint32(cX))) = Dw
	if eJ == -1 {
		goto im
	}
	hL = *(*int32)(unsafe.Add(a, uint32(b)+488))
	if hL != eJ {
		goto bS
	}
	eK = b + 480
	Dx = m.G0
	bT = Dx - 16
	m.G0 = bT
	hM = 4
	p8 = *(*int32)(unsafe.Add(a, uint32(eK)))
	Dy = *(*int32)(unsafe.Add(a, uint32(eK)+4))
	p9 = p8 << 1
	if uint32(hM) < uint32(p9) {
		goto in
	}
	hN = hM
io:
	Fn8635(m, bT+hM, p8, Dy, hN, 8, 16)
	a = m.M
	Dz = *(*int32)(unsafe.Add(a, uint32(bT)+4))
	if Dz != 1 {
		goto ip
	}
	DA = *(*int32)(unsafe.Add(a, uint32(bT)+8))
	DB = *(*int32)(unsafe.Add(a, uint32(bT)+12))
	Fn8633(m, DA, DB)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
iq:
	h3 = eN
	h4 = cZ
	h5 = cZ
	h6 = p6
	goto aj
bT:
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = qa
	base.MemoryCopy(m, b+600, b+424, int32(72))
	qb = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < qb {
		goto ir
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = qb + 1
ir:
	Fn9690(m, b+528, e)
	a = m.M
	qc = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < qc {
		goto bU
	}
	qd = qc + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = qd
	if qd != 0 {
		goto bU
	}
	Fn2144(m, e)
	a = m.M
bU:
	qe = *(*int32)(unsafe.Add(a, uint32(b)+656))
	if qe == -1 {
		goto is
	}
	hP = *(*int32)(unsafe.Add(a, uint32(b)+664))
	if hP != qe {
		goto bV
	}
	DE = m.G0
	bU = DE - 16
	m.G0 = bU
	hQ = 4
	qf = *(*int32)(unsafe.Add(a, uint32(a8)))
	DF = *(*int32)(unsafe.Add(a, uint32(a8)+4))
	qg = qf << 1
	if uint32(hQ) < uint32(qg) {
		goto it
	}
	hR = hQ
iu:
	Fn8635(m, bU+hQ, qf, DF, hR, 8, 16)
	a = m.M
	DG = *(*int32)(unsafe.Add(a, uint32(bU)+4))
	if DG != 1 {
		goto iv
	}
	DH = *(*int32)(unsafe.Add(a, uint32(bU)+8))
	DI = *(*int32)(unsafe.Add(a, uint32(bU)+12))
	Fn8633(m, DH, DI)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
im:
	cY = Fn12723(m, 48)
	a = m.M
	if cY == 0 {
		goto h8
	}
	*(*int32)(unsafe.Add(a, uint32(cY)+12)) = 5
	*(*int32)(unsafe.Add(a, uint32(cY)+8)) = cX
	*(*int64)(unsafe.Add(a, uint32(cY))) = 21474836480
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = cY
	*(*int32)(unsafe.Add(a, uint32(b)+480)) = 3
	qa = 1
	goto bT
bS:
	DD = *(*int32)(unsafe.Add(a, uint32(b)+484))
	hO = DD + hL<<4
	*(*int32)(unsafe.Add(a, uint32(hO)+12)) = 5
	*(*int32)(unsafe.Add(a, uint32(hO)+8)) = cX
	*(*int64)(unsafe.Add(a, uint32(hO))) = 21474836480
	qa = hL + 1
	goto bT
in:
	hN = p9
	goto io
ip:
	DC = *(*int32)(unsafe.Add(a, uint32(bT)+8))
	*(*int32)(unsafe.Add(a, uint32(eK))) = hN
	*(*int32)(unsafe.Add(a, uint32(eK)+4)) = DC
	m.G0 = bT + 16
	goto bS
bW:
	*(*int32)(unsafe.Add(a, uint32(b)+664)) = qi
	base.MemoryCopy(m, b+528, b+600, int32(72))
	DL = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if eI != DL {
		eN = hK
		goto bX
	}
	eM = b + 116
	DM = m.G0
	bV = DM - 16
	m.G0 = bV
	hS = 4
	qj = *(*int32)(unsafe.Add(a, uint32(eM)))
	DN = *(*int32)(unsafe.Add(a, uint32(eM)+4))
	qk = qj << 1
	if uint32(hS) < uint32(qk) {
		goto iw
	}
	hT = hS
ix:
	Fn8635(m, bV+hS, qj, DN, hT, 8, 72)
	a = m.M
	DO = *(*int32)(unsafe.Add(a, uint32(bV)+4))
	if DO != 1 {
		goto iy
	}
	DP = *(*int32)(unsafe.Add(a, uint32(bV)+8))
	DQ = *(*int32)(unsafe.Add(a, uint32(bV)+12))
	Fn8633(m, DP, DQ)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
is:
	eL = Fn12723(m, 48)
	a = m.M
	if eL == 0 {
		goto h7
	}
	wy = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(eL)+8)) = wy
	wz = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(eL))) = wz
	*(*int32)(unsafe.Add(a, uint32(b)+660)) = eL
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = 3
	qi = 1
	goto bW
bV:
	DK = *(*int32)(unsafe.Add(a, uint32(b)+660))
	qh = DK + hP<<4
	ww = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(qh))) = ww
	wx = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(qh)+8)) = wx
	qi = hP + 1
	goto bW
it:
	hR = qg
	goto iu
iv:
	DJ = *(*int32)(unsafe.Add(a, uint32(bU)+8))
	*(*int32)(unsafe.Add(a, uint32(a8))) = hR
	*(*int32)(unsafe.Add(a, uint32(a8)+4)) = DJ
	m.G0 = bU + 16
	goto bV
bX:
	ql = 72
	base.MemoryCopy(m, eN+ak*72+eH, b+528, ql)
	cZ = eI + 1
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cZ
	qm = eH + ql
	if p5 != qm {
		eH = qm
		hK = eN
		p7 = cZ
		eI = cZ
		goto il
	}
	goto iq
iz:
	DS = *(*int32)(unsafe.Add(a, uint32(b)+120))
	eN = DS
	goto bX
iw:
	hT = qk
	goto ix
iy:
	DR = *(*int32)(unsafe.Add(a, uint32(bV)+8))
	*(*int32)(unsafe.Add(a, uint32(eM))) = hT
	*(*int32)(unsafe.Add(a, uint32(eM)+4)) = DR
	m.G0 = bV + 16
	goto iz
P:
	goto id
ic:
	Fn9637(m, c0)
	a = m.M
	goto P
iA:
	wG = *(*int64)(unsafe.Add(a, uint32(b)+620))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = wG
	wH = *(*int64)(unsafe.Add(a, uint32(b)+628))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = wH
	Ed = *(*int32)(unsafe.Add(a, uint32(b)+636))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Ed
	wI = *(*int64)(unsafe.Add(a, uint32(b)+612))
	Ee = *(*int32)(unsafe.Add(a, uint32(b)+608))
	c7 = 1
	c8 = qu
	cu = wI
	c9 = Ee
	goto aa
ij:
	D8 = m.G0
	hZ = D8 - 16
	m.G0 = hZ
	eQ = Fn4125(m)
	a = m.M
	if eQ == 0 {
		jb = 0
		goto iB
	}
	D9 = *(*int32)(unsafe.Add(a, uint32(eQ)+4))
	Ea = *(*int32)(unsafe.Add(a, _consts[23]))
	if Ea == 2 {
		goto iC
	}
	Fn8564(m, hZ+15)
	a = m.M
iC:
	Eb = *(*int32)(unsafe.Add(a, _consts[24]))
	if D9 == Eb {
		goto iD
	}
	Fn8565(m, b+608, eQ)
	a = m.M
	jb = 1
iB:
	*(*int64)(unsafe.Add(a, uint32(b+600))) = jb
	m.G0 = hZ + 16
	Ec = *(*int32)(unsafe.Add(a, uint32(b)+600))
	if Ec != 0 {
		goto h4
	}
	co = b + 80
	eR = Fn12722(m, 8)
	a = m.M
	if eR != 0 {
		goto iE
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ig:
	eP = Fn12723(m, 7)
	a = m.M
	if eP == 0 {
		goto h6
	}
	D5 = 0
	D6 = *(*int32)(unsafe.Add(a, _consts[55]))
	*(*int32)(unsafe.Add(a, uint32(eP)+3)) = D6
	D7 = *(*int32)(unsafe.Add(a, _consts[56]))
	*(*int32)(unsafe.Add(a, uint32(eP))) = D7
	hY = *(*int32)(unsafe.Add(a, uint32(l2)))
	al = Fn12723(m, 72)
	a = m.M
	if al == 0 {
		goto h5
	}
	qD = *(*int32)(unsafe.Add(a, uint32(hY)))
	if 1073741823 < qD {
		goto iF
	}
	*(*int32)(unsafe.Add(a, uint32(hY))) = qD + 1
iF:
	qE = -1
	*(*int32)(unsafe.Add(a, uint32(al)+56)) = qE
	*(*int32)(unsafe.Add(a, uint32(al)+40)) = hX
	*(*int32)(unsafe.Add(a, uint32(al)+36)) = cg
	*(*int64)(unsafe.Add(a, uint32(al)+28)) = 7
	*(*int32)(unsafe.Add(a, uint32(al)+24)) = eP
	*(*int64)(unsafe.Add(a, uint32(al)+16)) = 32212254745
	*(*int32)(unsafe.Add(a, uint32(al)+4)) = hY
	*(*int32)(unsafe.Add(a, uint32(al))) = qE
	c7 = 0
	c8 = 1
	cu = 1
	c9 = al
	goto aa
ih:
	aE = b + 600
	DV = 20539412
	qv = b + 528
	DW = 0
	DX = m.G0
	C = DX - 64
	m.G0 = C
	qw = *(*int32)(unsafe.Add(a, _consts[21]))
	*(*int32)(unsafe.Add(a, _consts[21])) = DW
	qx = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(C)+16)) = qx
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = qw
	wA = *(*int64)(unsafe.Add(a, uint32(qv)))
	*(*int64)(unsafe.Add(a, uint32(C))) = wA
	DY = *(*int32)(unsafe.Add(a, uint32(qv)+8))
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = DY
	qy = 20539416
	DZ = *(*int32)(unsafe.Add(a, _consts[43]))
	if DZ != 2 {
		goto iG
	}
	qz = 0
	*(*int32)(unsafe.Add(a, uint32(aE))) = qz
	*(*int32)(unsafe.Add(a, uint32(aE)+4)) = qy
	Fn4273(m, qx)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[21])) = qw
	D0 = int32(*(*uint8)(unsafe.Add(a, _consts[22])))
	if D0 == qz {
		goto ak
	}
	Fn8563(m)
	a = m.M
ak:
	m.G0 = C + 64
	D2 = *(*int32)(unsafe.Add(a, uint32(b)+600))
	if D2 != 0 {
		goto iA
	}
	D3 = *(*int32)(unsafe.Add(a, uint32(b)+604))
	qC = D3
	goto ii
iG:
	Fn9145(m, C+24, DV, C)
	a = m.M
	wB = *(*int64)(unsafe.Add(a, uint32(C)+24))
	if wB == 1 {
		wC = *(*int64)(unsafe.Add(a, uint32(C)+56))
		*(*int64)(unsafe.Add(a, uint32(aE)+32)) = wC
		wD = *(*int64)(unsafe.Add(a, uint32(C)+48))
		*(*int64)(unsafe.Add(a, uint32(aE)+24)) = wD
		wE = *(*int64)(unsafe.Add(a, uint32(C)+40))
		*(*int64)(unsafe.Add(a, uint32(aE)+16)) = wE
		wF = *(*int64)(unsafe.Add(a, uint32(C)+32))
		*(*int64)(unsafe.Add(a, uint32(aE)+8)) = wF
		*(*int32)(unsafe.Add(a, uint32(aE))) = 1
		goto ak
	}
	qA = 0
	*(*int32)(unsafe.Add(a, uint32(aE))) = qA
	D1 = *(*int32)(unsafe.Add(a, _consts[44]))
	if D1 != 0 {
		goto iH
	}
	qB = qA
iI:
	*(*int32)(unsafe.Add(a, uint32(aE)+4)) = qB
	goto ak
iH:
	qB = qy
	goto iI
iD:
	Fn8570(m, eQ)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
iJ:
	goto bP
iE:
	*(*int32)(unsafe.Add(a, uint32(eR)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(eR))) = 19765396
	qF = 0
	*(*uint8)(unsafe.Add(a, uint32(co)+28)) = uint8(qF)
	*(*int32)(unsafe.Add(a, uint32(co)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(co)+20)) = eR
	*(*int32)(unsafe.Add(a, uint32(co)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(co)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(co))) = uint8(qF)
	goto iJ
hX:
	h2 = b + 116
	qP = *(*int32)(unsafe.Add(a, uint32(h2)+4))
	qQ = *(*int32)(unsafe.Add(a, uint32(h2)+8))
	if qQ == 0 {
		goto iK
	}
	qR = qQ
	bX = qP
iL:
	Fn9357(m, bX+16)
	a = m.M
	qS = bX + 56
	Ep = *(*int32)(unsafe.Add(a, uint32(qS)))
	if Ep == -1 {
		goto iM
	}
	Fn9358(m, qS)
	a = m.M
iM:
	Eq = *(*int32)(unsafe.Add(a, uint32(bX)))
	if Eq != -1 {
		goto iN
	}
	eT = *(*int32)(unsafe.Add(a, uint32(bX+4)))
	Er = 0
	Es = *(*int32)(unsafe.Add(a, _consts[21]))
	if Er < Es {
		goto iO
	}
	Fn8601(m, eT)
	a = m.M
Q:
	qV = qR + -1
	if qV != 0 {
		qR = qV
		bX = bX + 72
		goto iL
	}
iK:
	Et = *(*int32)(unsafe.Add(a, uint32(h2)))
	if Et == 0 {
		goto iP
	}
	Fn12725(m, qP)
	a = m.M
iP:
	bf = -1
	bg = eO
	aJ = fu
	bh = h0
	goto c
h1:
	Fn9645(m, bW)
	a = m.M
	goto O
h2:
	qM = *(*int32)(unsafe.Add(a, uint32(eS)))
	if 1073741823 < qM {
		goto O
	}
	qN = qM + -1
	*(*int32)(unsafe.Add(a, uint32(eS))) = qN
	if qN != 0 {
		goto O
	}
	Fn2144(m, eS)
	a = m.M
	goto O
iN:
	Fn9645(m, bX)
	a = m.M
	goto Q
iO:
	qT = *(*int32)(unsafe.Add(a, uint32(eT)))
	if 1073741823 < qT {
		goto Q
	}
	qU = qT + -1
	*(*int32)(unsafe.Add(a, uint32(eT))) = qU
	if qU != 0 {
		goto Q
	}
	Fn2144(m, eT)
	a = m.M
	goto Q
hT:
	Fn9645(m, bY)
	a = m.M
	goto N
hU:
	qZ = *(*int32)(unsafe.Add(a, uint32(eV)))
	if 1073741823 < qZ {
		goto N
	}
	q0 = qZ + -1
	*(*int32)(unsafe.Add(a, uint32(eV))) = q0
	if q0 != 0 {
		goto N
	}
	Fn2144(m, eV)
	a = m.M
	goto N
hN:
	q3 = p0
	goto hO
hP:
	if F == 0 {
		goto hM
	}
	if j == 0 {
		goto R
	}
	EB = 0
	EC = *(*int32)(unsafe.Add(a, _consts[21]))
	if EB < EC {
		goto iQ
	}
	Fn8601(m, j)
	a = m.M
R:
	q7 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < q7 {
		goto bY
	}
	q8 = q7 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = q8
	if q8 != 0 {
		goto bY
	}
	Fn2144(m, w)
	a = m.M
bY:
	q9 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < q9 {
		goto bZ
	}
	ra = q9 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ra
	if ra != 0 {
		goto bZ
	}
	Fn2144(m, e)
	a = m.M
bZ:
	c1 = b + 264
	h9 = *(*int32)(unsafe.Add(a, uint32(c1)+40))
	rb = *(*int32)(unsafe.Add(a, uint32(h9)))
	if 1073741823 < rb {
		goto b0
	}
	rc = rb + -1
	*(*int32)(unsafe.Add(a, uint32(h9))) = rc
	if rc != 0 {
		goto b0
	}
	Fn2144(m, h9)
	a = m.M
b0:
	rd = *(*int32)(unsafe.Add(a, uint32(c1)))
	if rd == -2 {
		goto S
	}
	if rd != -1 {
		goto iR
	}
	ia = *(*int32)(unsafe.Add(a, uint32(c1)+8))
	ib = *(*int32)(unsafe.Add(a, uint32(c1)+4))
	re = *(*int32)(unsafe.Add(a, uint32(ib)))
	if 1073741823 < re {
		goto b1
	}
	rf = re + -1
	*(*int32)(unsafe.Add(a, uint32(ib))) = rf
	if rf != 0 {
		goto b1
	}
	Fn2144(m, ib)
	a = m.M
b1:
	rg = *(*int32)(unsafe.Add(a, uint32(ia)))
	if 1073741823 < rg {
		goto S
	}
	rh = rg + -1
	*(*int32)(unsafe.Add(a, uint32(ia))) = rh
	if rh != 0 {
		goto S
	}
	Fn2144(m, ia)
	a = m.M
iS:
	eW = aF
	ri = F
	goto bL
iQ:
	q5 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < q5 {
		goto R
	}
	q6 = q5 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = q6
	if q6 != 0 {
		goto R
	}
	Fn2144(m, j)
	a = m.M
	goto R
S:
	goto iS
iR:
	Fn9637(m, c1)
	a = m.M
	goto S
n:
	rt = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < rt {
		goto b2
	}
	ru = rt + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = ru
	if ru != 0 {
		goto b2
	}
	Fn2144(m, w)
	a = m.M
b2:
	rv = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < rv {
		bS = ba
		Q = aF
		R = F
		ak = eX
		goto p
	}
	rw = rv + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = rw
	if rw != 0 {
		bS = ba
		Q = aF
		R = F
		ak = eX
		goto p
	}
	sb = ba
	sc = aF
	sd = F
	se = eX
	goto bE
hL:
	if fC == 0 {
		ba = aG
		goto n
	}
	EN = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if uint32(EN) <= uint32(cf) {
		ba = aG
		goto n
	}
	e1 = Fn12723(m, 7)
	a = m.M
	if e1 == 0 {
		goto iT
	}
	EO = 0
	EP = *(*int32)(unsafe.Add(a, _consts[55]))
	*(*int32)(unsafe.Add(a, uint32(e1)+3)) = EP
	EQ = *(*int32)(unsafe.Add(a, _consts[56]))
	*(*int32)(unsafe.Add(a, uint32(e1))) = EQ
	ig = *(*int32)(unsafe.Add(a, uint32(l2)))
	am = Fn12723(m, 72)
	a = m.M
	if am == 0 {
		goto iU
	}
	rr = *(*int32)(unsafe.Add(a, uint32(ig)))
	if 1073741823 < rr {
		goto iV
	}
	*(*int32)(unsafe.Add(a, uint32(ig))) = rr + 1
iV:
	rs = -1
	*(*int32)(unsafe.Add(a, uint32(am)+56)) = rs
	*(*int32)(unsafe.Add(a, uint32(am)+44)) = cf
	*(*int64)(unsafe.Add(a, uint32(am)+36)) = 7
	*(*int32)(unsafe.Add(a, uint32(am)+32)) = e1
	*(*int32)(unsafe.Add(a, uint32(am)+28)) = 7
	*(*int64)(unsafe.Add(a, uint32(am)+16)) = 2147483674
	*(*int32)(unsafe.Add(a, uint32(am)+4)) = ig
	*(*int32)(unsafe.Add(a, uint32(am))) = rs
	an = 0
	ao = 1
	V = 1
	ap = am
	goto f
hF:
	EL = 0
	EM = *(*int32)(unsafe.Add(a, _consts[21]))
	if EL < EM {
		goto iW
	}
	Fn8601(m, a9)
	a = m.M
	ba = aG
	goto n
hJ:
	Fn8570(m, eY)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
hH:
	Fn8566(m, cp+8)
	a = m.M
	goto hK
iW:
	ie = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < ie {
		ba = ie
		goto n
	}
	e0 = ie + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = e0
	if e0 != 0 {
		ba = e0
		goto n
	}
	Fn2144(m, a9)
	a = m.M
	ba = e0
	goto n
iU:
	Fn11121(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
iT:
	Fn8571(m, 1, 7)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
al:
	if j == 0 {
		bb = b3
		bc = b4
		bd = b5
		be = b6
		goto m
	}
	Fg = 0
	Fh = *(*int32)(unsafe.Add(a, _consts[21]))
	if Fg < Fh {
		goto iX
	}
	Fn8601(m, j)
	a = m.M
	bb = b3
	bc = b4
	bd = b5
	be = b6
	goto m
hD:
	Fn9637(m, b+424)
	a = m.M
	b3 = aG
	b4 = aF
	b5 = F
	b6 = ih
	goto al
iY:
	Fn8571(m, 8, 48)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
hC:
	if aG != 0 {
		goto iZ
	}
	rx = *(*int32)(unsafe.Add(a, uint32(b)+432))
	ER = *(*int32)(unsafe.Add(a, uint32(b)+428))
	c3 = *(*int32)(unsafe.Add(a, uint32(b)+436))
	ES = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if uint32(c3) <= uint32(ES-F) {
		goto i0
	}
	e2 = b + 116
	ET = m.G0
	b0 = ET - 16
	m.G0 = b0
	ii = c3 + F
	if uint32(c3) <= uint32(ii) {
		goto i1
	}
	ry = 0
	Fn8633(m, ry, ry)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
iZ:
	rS = *(*int32)(unsafe.Add(a, uint32(hH)+4))
	rT = *(*int32)(unsafe.Add(a, uint32(hH)+8))
	if rT == 0 {
		goto i2
	}
	rU = rT
	b2 = rS
i3:
	Fn9357(m, b2+16)
	a = m.M
	rV = b2 + 56
	E8 = *(*int32)(unsafe.Add(a, uint32(rV)))
	if E8 == -1 {
		goto i4
	}
	Fn9358(m, rV)
	a = m.M
i4:
	E9 = *(*int32)(unsafe.Add(a, uint32(b2)))
	if E9 != -1 {
		goto i5
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(b2+4)))
	Fa = 0
	Fb = *(*int32)(unsafe.Add(a, _consts[21]))
	if Fa < Fb {
		goto i6
	}
	Fn8601(m, e6)
	a = m.M
T:
	rY = rU + -1
	if rY != 0 {
		rU = rY
		b2 = b2 + 72
		goto i3
	}
i2:
	Fc = *(*int32)(unsafe.Add(a, uint32(hH)))
	if Fc == 0 {
		goto i7
	}
	Fn12725(m, rS)
	a = m.M
i7:
	b3 = aG
	b4 = aF
	b5 = F
	b6 = ih
	goto al
b3:
	if ER != 0 {
		Fn12726(m, rx)
		a = m.M
	}
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = e5
	b3 = rQ
	b4 = rR
	b5 = e5
	b6 = e5
	goto al
b4:
	rB = 72
	io = rx
	ip = im + in*rB
	rC = c3 * rB
	rD = in
i8:
	base.MemoryCopy(m, b+600, io, int32(72))
	rE = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < rE {
		goto i9
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = rE + 1
i9:
	Fn9690(m, b+528, e)
	a = m.M
	rF = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < rF {
		goto b5
	}
	rG = rF + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = rG
	if rG != 0 {
		goto b5
	}
	Fn2144(m, e)
	a = m.M
b5:
	rH = *(*int32)(unsafe.Add(a, uint32(b)+656))
	if rH == -1 {
		goto ja
	}
	iq = *(*int32)(unsafe.Add(a, uint32(b)+664))
	if iq != rH {
		goto b6
	}
	E1 = m.G0
	b1 = E1 - 16
	m.G0 = b1
	ir = 4
	rI = *(*int32)(unsafe.Add(a, uint32(a8)))
	E2 = *(*int32)(unsafe.Add(a, uint32(a8)+4))
	rJ = rI << 1
	if uint32(ir) < uint32(rJ) {
		goto jb
	}
	is = ir
jc:
	Fn8635(m, b1+ir, rI, E2, is, 8, 16)
	a = m.M
	E3 = *(*int32)(unsafe.Add(a, uint32(b1)+4))
	if E3 != 1 {
		goto jd
	}
	E4 = *(*int32)(unsafe.Add(a, uint32(b1)+8))
	E5 = *(*int32)(unsafe.Add(a, uint32(b1)+12))
	Fn8633(m, E4, E5)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i0:
	if c3 == 0 {
		rQ = aG
		rR = aF
		e5 = F
		goto b3
	}
	im = aF
	in = F
	goto b4
je:
	EZ = *(*int32)(unsafe.Add(a, uint32(b)+120))
	E0 = *(*int32)(unsafe.Add(a, uint32(b)+124))
	im = EZ
	in = E0
	goto b4
i1:
	ij = 4
	rz = *(*int32)(unsafe.Add(a, uint32(e2)))
	EU = *(*int32)(unsafe.Add(a, uint32(e2)+4))
	rA = rz << 1
	if uint32(ii) < uint32(rA) {
		goto jf
	}
	ik = ii
jg:
	if uint32(ik) < uint32(ij) {
		goto jh
	}
	il = ik
ji:
	Fn8635(m, b0+ij, rz, EU, il, 8, 72)
	a = m.M
	EV = *(*int32)(unsafe.Add(a, uint32(b0)+4))
	if EV != 1 {
		goto jj
	}
	EW = *(*int32)(unsafe.Add(a, uint32(b0)+8))
	EX = *(*int32)(unsafe.Add(a, uint32(b0)+12))
	Fn8633(m, EW, EX)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
jf:
	ik = rA
	goto jg
jh:
	il = ij
	goto ji
jj:
	EY = *(*int32)(unsafe.Add(a, uint32(b0)+8))
	*(*int32)(unsafe.Add(a, uint32(e2))) = il
	*(*int32)(unsafe.Add(a, uint32(e2)+4)) = EY
	m.G0 = b0 + 16
	goto je
jk:
	rQ = rN
	rR = im
	e5 = rO
	goto b3
b7:
	e4 = 72
	*(*int32)(unsafe.Add(a, uint32(b)+664)) = rL
	rM = b + 528
	base.MemoryCopy(m, rM, b+600, e4)
	base.MemoryCopy(m, ip, rM, e4)
	rN = ip + e4
	rO = rD + 1
	rP = rC + -72
	if rP != 0 {
		io = io + e4
		ip = rN
		rC = rP
		rD = rO
		goto i8
	}
	goto jk
ja:
	e3 = Fn12723(m, 48)
	a = m.M
	if e3 == 0 {
		goto iY
	}
	w2 = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(e3)+8)) = w2
	w3 = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(e3))) = w3
	*(*int32)(unsafe.Add(a, uint32(b)+660)) = e3
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = 3
	rL = 1
	goto b7
b6:
	E7 = *(*int32)(unsafe.Add(a, uint32(b)+660))
	rK = E7 + iq<<4
	w0 = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(rK))) = w0
	w1 = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(rK)+8)) = w1
	rL = iq + 1
	goto b7
jb:
	is = rJ
	goto jc
jd:
	E6 = *(*int32)(unsafe.Add(a, uint32(b1)+8))
	*(*int32)(unsafe.Add(a, uint32(a8))) = is
	*(*int32)(unsafe.Add(a, uint32(a8)+4)) = E6
	m.G0 = b1 + 16
	goto b6
i5:
	Fn9645(m, b2)
	a = m.M
	goto T
i6:
	rW = *(*int32)(unsafe.Add(a, uint32(e6)))
	if 1073741823 < rW {
		goto T
	}
	rX = rW + -1
	*(*int32)(unsafe.Add(a, uint32(e6))) = rX
	if rX != 0 {
		goto T
	}
	Fn2144(m, e6)
	a = m.M
	goto T
hE:
	rZ = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < rZ {
		an = bZ
		ao = c5
		V = ct
		ap = c4
		goto f
	}
	r0 = rZ + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = r0
	if r0 != 0 {
		an = bZ
		ao = c5
		V = ct
		ap = c4
		goto f
	}
	Fn2144(m, j)
	a = m.M
	an = bZ
	ao = c5
	V = ct
	ap = c4
	goto f
iX:
	r1 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < r1 {
		bb = b3
		bc = b4
		bd = b5
		be = b6
		goto m
	}
	r2 = r1 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = r2
	if r2 != 0 {
		bb = b3
		bc = b4
		bd = b5
		be = b6
		goto m
	}
	Fn2144(m, j)
	a = m.M
	bb = b3
	bc = b4
	bd = b5
	be = b6
	goto m
w:
	goto dw
dv:
	Fn9637(m, c6)
	a = m.M
	goto w
ds:
	Fn9645(m, b7)
	a = m.M
	goto u
dt:
	sq = *(*int32)(unsafe.Add(a, uint32(fa)))
	if 1073741823 < sq {
		goto u
	}
	sr = sq + -1
	*(*int32)(unsafe.Add(a, uint32(fa))) = sr
	if sr != 0 {
		goto u
	}
	Fn2144(m, fa)
	a = m.M
	goto u
r:
	goto cE
cD:
	Fn9637(m, da)
	a = m.M
	goto r
cI:
	Fn9645(m, b8)
	a = m.M
	goto s
cJ:
	sG = *(*int32)(unsafe.Add(a, uint32(fe)))
	if 1073741823 < sG {
		goto s
	}
	sH = sG + -1
	*(*int32)(unsafe.Add(a, uint32(fe))) = sH
	if sH != 0 {
		goto s
	}
	Fn2144(m, fe)
	a = m.M
	goto s
}
func Fn10317(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var bM, pV, b, t, pW, pX, cn, pY, pZ, hi, bN, p0, p1, hj, eF, cQ int32
	var eG, eH, hk, hl, hm, eI, hn, p2, ho, eJ, eK, p3, p4, hp, bO, p5 int32
	var p6, hq, cR, co, p7, cS, cp, p8, p9, cT, cq, I, hr, hs, qa, ht int32
	var eL, hu, qb, cU, cV, hv, qc, hw, qd, qe, qf, qg, qh, eM, qi, bP int32
	var qj, bQ, q, l, ae, cr, hx, hy, hz, hA, cW, cX, qk, ql, hB, av int32
	var hC, hD, hE, hF, hG, eN, hH, qm, hI, qn, r, qo, aw, hJ, qp, eO int32
	var qq, qr, hK, qs, aX, qt, qu, hL, bR, qv, cs, qw, qx, hM, hN, hO int32
	var bS, hP, cY, hQ, aY, qy, qz, qA, eP, hR, hS, hT, hU, qB, hV, eQ int32
	var qC, hW, eR, hX, cZ, eS, hY, eT, hZ, qD, eU, h0, h1, h2, aZ, h3 int32
	var qE, qF, c0, qG, qH, h4, h5, h6, qI, h7, h8, h9, ct, ia, ib, ic int32
	var id, k, bT, c1, n, a0, a1, a2, cu, ie, ig, qJ, qK, c2, cv, qL int32
	var eV, ih, ii, ij, ik, qM, il, im, in, eW, eX, eY, eZ, a3, e0, e1 int32
	var e2, R, io, e3, qN, a4, e4, qO, qP, qQ, ip, iq, bU, qR, ir, is int32
	var qS, it, qT, iu, iv, qU, iw, ix, iy, qV, cw, iz, iA, iB, c3, c4 int32
	var bV, qW, qX, iC, qY, qZ, iD, bW, q0, q1, q2, q3, bX, iE, iF, q4 int32
	var q5, q6, q7, iG, q8, iH, w, q9, bY, c5, iI, c6, iJ, iK, ra, rb int32
	var a5, e5, bZ, c7, c8, c9, e6, rc, rd, cx, re, da, iL, rf, db, dc int32
	var rg, rh, cy, ri, iM, dd, iN, iO, e7, e8, b0, rj, de, df, rk, rl int32
	var cz, rm, iP, dg, e9, iQ, iR, fa, dh, fb, b1, a6, di, rn, ro, iS int32
	var dj, rp, rq, rr, rs, b2, iT, iU, rt, ru, rv, rw, iV, rx, iW, x int32
	var ry, b3, dk, iX, rz, rA, rB, ax, a7, G, iY, iZ, i0, rC, rD, rE int32
	var fc, i1, i2, dl, a8, a9, ba, bb, i3, i4, fd, fe, ff, i5, ay, dm int32
	var b4, b5, b6, bc, rF, J, b7, i6, i7, fg, rG, i8, b8, rH, rI, rJ int32
	var dn, i9, ja, do, rK, rL, fh, b9, fi, jb, jc, jd, je, fj, rM, jf int32
	var jg, dp, jh, ji, jj, rN, rO, rP, rQ, rR, rS, jk, jl, rT, bd, cA int32
	var cB, cC, u, fk, jm, rU, jn, jo, rV, rW, rX, rY, rZ, r0, r1, af int32
	var jp, dq, fl, r2, r3, r4, jq, jr, r5, dr, r6, r7, js, ds, r8, r9 int32
	var sa, sb, ca, jt, ju, sc, sd, se, sf, jv, sg, jw, y, sh, cb, dt int32
	var jx, jy, jz, si, fm, sj, du, sk, be, fn, jA, sl, jB, fo, jC, sm int32
	var sn, so, sp, sq, sr, ss, st, jD, dv, su, fp, sv, dw, sw, bf, fq int32
	var jE, sx, jF, fr, sy, sz, sA, sB, sC, K, jG, sD, jH, sE, sF, jI int32
	var jJ, dx, cc, fs, sG, sH, sI, jK, jL, sJ, dy, sK, sL, jM, dz, sM int32
	var sN, sO, sP, cd, jN, jO, sQ, sR, sS, sT, jP, sU, jQ, z, sV, ce int32
	var dA, jR, jS, jT, sW, sX, jU, cD, sY, dB, dC, sZ, bg, ft, jV, fu int32
	var jW, s0, jX, fv, fw, s1, s2, s3, s4, s5, s6, s7, jY, fx, jZ, fy int32
	var fz, j0, j1, j2, dD, j3, j4, s8, s9, j5, j6, j7, j8, j9, ta, tb int32
	var fA, ka, tc, td, kb, cf, te, fB, tf, dE, tg, bh, fC, kc, th, kd int32
	var fD, ti, tj, tk, tl, tm, L, ke, kf, kg, tn, fE, to, dF, tp, bi int32
	var fF, kh, tq, ki, fG, kj, tr, ts, tt, tu, tv, tw, kk, cE, tx, dG int32
	var dH, ty, bj, fH, kl, fI, km, tz, kn, fJ, fK, tA, tB, tC, tD, tE int32
	var tF, tG, ko, fL, kp, fM, fN, kq, kr, ks, fO, tH, bk, fP, kt, tI int32
	var ku, fQ, tJ, tK, tL, tM, tN, kv, dI, kw, dJ, kx, ky, kz, kA, kB int32
	var kC, kD, kE, fR, tO, dK, tP, bl, fS, kF, tQ, kG, fT, tR, tS, tT int32
	var tU, tV, S, tW, dL, kH, kI, kJ, bm, fU, kK, dM, kL, fV, cF, cG int32
	var kM, kN, kO, fW, fX, tX, fY, tY, tZ, fZ, t0, dN, t1, bn, f0, kP int32
	var t2, kQ, f1, kR, t3, t4, t5, t6, t7, t8, kS, cH, t9, dO, dP, ua int32
	var bo, f2, kT, f3, kU, ub, kV, f4, f5, uc, ud, ue, uf, ug, uh, ui int32
	var f6, kW, kX, f7, f8, kY, kZ, k0, f9, uj, bp, ga, k1, uk, k2, gb int32
	var ul, um, un, uo, up, k3, dQ, k4, dR, k5, k6, k7, k8, gc, k9, gd int32
	var la, dS, T, uq, dT, ur, dU, us, bq, ge, lb, ut, lc, gf, uu, uv int32
	var uw, ux, ld, le, N, lf, dV, gg, lg, gh, gi, gj, lh, dW, uy, uz int32
	var dX, uA, br, gk, li, uB, lj, gl, uC, uD, uE, uF, uG, gm, O, lk int32
	var gn, ll, uH, dY, dZ, uI, uJ, lm, az, ln, lo, lp, lq, lr, gp, ls int32
	var uK, lt, uL, H, d0, uM, lu, uN, lv, lw, cg, lx, uO, ly, uP, lz int32
	var uQ, gq, uR, uS, p, lA, s, lB, lC, uT, gr, lD, lE, o, ag, D int32
	var uU, lF, lG, lH, uV, lI, lJ, uW, lK, uX, lL, lM, uY, lN, uZ, lO int32
	var u0, lP, u1, lQ, u2, lR, u3, lS, u4, lT, u5, lU, gs, U, u6, lV int32
	var bs, lW, cI, u7, ch, u8, d1, u9, va, vb, d2, lX, lY, lZ, l4, vc int32
	var vd, ve, l5, V, vf, cJ, l6, l7, l8, d3, vg, l9, ma, gt, vh, d4 int32
	var vi, bt, gu, mb, vj, mc, gv, vk, vl, vm, vn, vo, md, me, mf, mg int32
	var mh, d5, mi, vp, mj, mk, vq, ml, vr, mm, vs, mn, vt, mo, vu, mp int32
	var vv, mq, vw, mr, vx, ms, gw, W, vy, mt, bu, cK, vz, ci, vA, d6 int32
	var vB, vC, vD, d7, mu, mv, mw, mx, vE, my, d8, vF, mz, mA, mB, d9 int32
	var mC, gx, vG, bv, mD, mE, vH, vI, ea, vJ, vK, mF, mG, mH, vL, vM int32
	var E, mI, mJ, vN, mK, aA, vO, bw, mL, mM, mN, gy, vP, mO, eb, gz int32
	var vQ, ec, vR, bx, gA, mP, vS, mQ, gB, vT, vU, vV, vW, gC, vX, mR int32
	var cL, mS, mT, mU, ed, vY, mV, mW, F, mX, mY, vZ, mZ, aB, v0, by int32
	var m0, m1, m2, gD, v1, m3, ee, v2, gE, v3, ef, v4, bz, gF, m4, v5 int32
	var m5, gG, v6, v7, v8, v9, gH, wa, m6, gI, m7, eg, m8, gJ, wb, bA int32
	var m9, na, wc, wd, eh, we, wf, nb, nc, nd, wg, wh, ne, nf, ng, nh int32
	var wi, aC, wj, ni, nj, nk, nl, gK, nm, nn, no, np, ei, nq, gL, wk int32
	var bB, nr, ns, wl, wm, ej, wn, wo, nt, nu, nv, wp, wq, nw, nx, ny int32
	var nz, nA, nB, wr, nC, ws, wt, aD, wu, c, A, B, C, v, wv, nD int32
	var ww, ek, wx, wy, nE, wz, X, cM, wA, cj, wB, el, wC, wD, wE, em int32
	var wF, wG, en, wH, nF, nG, wI, eo, wJ, nH, nI, wK, gM, wL, nJ, ck int32
	var ep, nK, gN, gO, gP, wM, eq, wN, er, wO, gQ, wP, wQ, wR, wS, nL int32
	var nM, gR, nN, wT, nO, nP, nQ, nR, gS, nS, es, wU, wV, nT, nU, nV int32
	var wW, nW, gT, nX, wX, Y, wY, gU, cN, gV, nY, gW, gX, et, gY, wZ int32
	var nZ, gZ, g0, n0, w0, n1, n2, w1, w2, n3, n4, w3, g1, n5, g2, n6 int32
	var n7, n8, bC, n9, w4, w5, eu, w6, w7, oa, ob, oc, w8, od, oe, of int32
	var w9, ev, xa, xb, og, oh, xc, g3, oi, g4, oj, ok, ol, bD, om, xd int32
	var xe, ew, xf, xg, on, oo, op, xh, xi, oq, or, xj, g5, os, g6, ot int32
	var ou, ov, bE, ow, xk, xl, ex, xm, xn, ox, oy, oz, xo, oA, oB, oC int32
	var oD, Z, bF, bG, bH, bI, oE, oF, g7, oG, xp, g8, oH, oI, oJ, bJ int32
	var oK, xq, xr, ey, xs, xt, oL, oM, oN, xu, oO, oP, ez, oQ, oR, P int32
	var aE, aF, aG, g9, oS, xv, ha, oT, oU, oV, bK, oW, xw, xx, eA, xy int32
	var xz, oX, oY, oZ, xA, o0, o1, hb, hc, hd, he, Q, aH, aI, o2, o3 int32
	var hf, o4, eB, xB, xC, o5, o6, o7, xD, ah, ai, aj, o8, o9, pa, pb int32
	var pc, pd, aJ int32
	var xE, pe, pf, pg, ph, pi, cO, cP, d, e, f, g, h, i, j, ak int64
	var aK, al, eC, pj, am, aL, pk, an, aM, aa, ao, eD, aN, eE, pl, ap int64
	var aO, pm, aq, aP, ab, aQ, ar, aR, as, aS, ac, aT, at, aU, au, aV int64
	var ad, aW, xF, xG, pn, xH, xI, xJ, xK, xL, xM, cl, xN, xO, xP, xQ int64
	var xR, xS, xT, xU, cm, hg, po, xV, bL, pp, pq, hh, pr, xW, xX, xY int64
	var xZ, x0, x1, x2, x3, x4, x5, x6, x7, x8, x9, ya, yb, yc, yd, ye int64
	var yf, yg, yh, yi, yj, yk, yl, ym, yn, yo, yp, yq, yr, ys, yt, yu int64
	var yv, yw, yx, yy, yz, yA, yB, yC, yD, yE, yF, yG, yH, yI, yJ, yK int64
	var yL, yM, yN, yO, yP, yQ, yR, yS, yT, yU, yV, yW, yX, yY, yZ, y0 int64
	var y1, y2, y3, y4, y5, y6, y7, ps, pt, pu, pv, y8, y9, za, zb, zc int64
	var zd, ze, zf, zg, zh, zi, zj, zk, zl, zm, zn, zo, zp, zq, zr, zs int64
	var zt, zu, zv, zw, zx, zy, zz, zA, zB, zC, zD, zE, zF, zG, zH, zI int64
	var pw, zJ, zK, zL, zM, zN, zO, zP, zQ, zR, zS, zT, zU, zV, zW, zX int64
	var zY, zZ, z0, z1, z2, z3, z4, z5, z6, z7, z8, z9, Aa, Ab, Ac, Ad int64
	var Ae, Af, Ag, px, py, pz, pA, pB, Ah, Ai, Aj, Ak, Al, Am, An, Ao int64
	var Ap, Aq, Ar, As, At, Au, Av, pC, Aw, pD, pE, pF, pG, Ax, Ay, Az int64
	var AA, AB, AC, AD, AE, AF, AG, AH, AI, AJ, AK, AL, AM, AN, AO, AP int64
	var AQ, AR, AS, AT, AU, AV, AW, AX, AY, AZ, A0, A1, A2, A3, A4, A5 int64
	var A6, A7, A8, A9, Ba, Bb, Bc, Bd, pH, Be, Bf, Bg, Bh, pI, Bi, pJ int64
	var pK, pL, pM, Bj, Bk, Bl, Bm, Bn, pN, pO, pP, pQ, Bo, Bp, Bq, Br int64
	var pR, pS, pT, pU, Bs, Bt, Bu, Bv, Bw, Bx, By, Bz, BA int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = qa, qw, qU, qW, ri, rm, st, su, sD, te, uq, uy, uU, vg, v2
	bM = 0
	pV = m.G0
	b = pV - 528
	m.G0 = b
	*(*uint8)(unsafe.Add(a, uint32(l3)+37)) = uint8(bM)
	t = *(*int32)(unsafe.Add(a, uint32(l2)))
	pW = *(*int32)(unsafe.Add(a, uint32(t)+4))
	pX = int32(*(*uint8)(unsafe.Add(a, uint32(pW)+87)))
	if pX&32 != 0 {
		goto bF
	}
	cn = *(*int32)(unsafe.Add(a, _consts[45]))
	if 1073741823 < cn {
		goto G
	}
	*(*int32)(unsafe.Add(a, _consts[45])) = cn + 1
	if cn == 1073741823 {
		goto G
	}
	*(*int32)(unsafe.Add(a, _consts[45])) = cn
	if cn != 0 {
		goto G
	}
	Fn2144(m, 20190240)
	a = m.M
G:
	pY = int32(*(*uint8)(unsafe.Add(a, _consts[57])))
	if pY == 3 {
		hj = 20512664
		goto bG
	}
	pZ = m.G0
	hi = 16
	bN = pZ - hi
	m.G0 = bN
	*(*int32)(unsafe.Add(a, uint32(bN)+8)) = 19602384
	*(*int32)(unsafe.Add(a, uint32(bN)+4)) = 19601556
	*(*int32)(unsafe.Add(a, uint32(bN)+12)) = 0
	Fn8573(m, b+448, 20512624, 4599, 19579800, 10, bN+4)
	a = m.M
	m.G0 = bN + hi
	p0 = *(*int32)(unsafe.Add(a, uint32(b)+448))
	if p0 != 0 {
		goto bH
	}
	p1 = *(*int32)(unsafe.Add(a, uint32(b)+452))
	hj = p1
bG:
	eF = *(*int32)(unsafe.Add(a, uint32(t)+4))
	cQ = *(*int32)(unsafe.Add(a, uint32(hj)))
	if eF == cQ {
		goto ae
	}
	eG = *(*int32)(unsafe.Add(a, uint32(eF+172)))
	if eG != 0 {
		goto bI
	}
	eH = eF
bJ:
	if eH != cQ {
		goto bK
	}
	eK = 1
af:
	if eK != 0 {
		goto ae
	}
	p3 = int32(*(*uint8)(unsafe.Add(a, _consts[57])))
	if p3 == 3 {
		hq = 20512664
		goto bL
	}
	p4 = m.G0
	hp = 16
	bO = p4 - hp
	m.G0 = bO
	*(*int32)(unsafe.Add(a, uint32(bO)+8)) = 19602384
	*(*int32)(unsafe.Add(a, uint32(bO)+4)) = 19601556
	*(*int32)(unsafe.Add(a, uint32(bO)+12)) = 0
	Fn8573(m, b+448, 20512624, 4599, 19579800, 10, bO+4)
	a = m.M
	m.G0 = bO + hp
	p5 = *(*int32)(unsafe.Add(a, uint32(b)+448))
	if p5 != 0 {
		goto bM
	}
	p6 = *(*int32)(unsafe.Add(a, uint32(b)+452))
	hq = p6
bL:
	cR = *(*int32)(unsafe.Add(a, uint32(hq)))
	co = *(*int32)(unsafe.Add(a, uint32(cR)))
	if 1073741824 <= co {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(cR))) = co + 1
	if co == 1073741823 {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(cR))) = co
	if co != 0 {
		goto H
	}
	Fn2144(m, cR)
	a = m.M
H:
	p7 = *(*int32)(unsafe.Add(a, uint32(t)+4))
	cS = *(*int32)(unsafe.Add(a, uint32(p7)+84))
	if cS&67108864 != 0 {
		goto bN
	}
	cp = *(*int32)(unsafe.Add(a, _consts[58]))
	if 1073741824 <= cp {
		cT = cS
		goto I
	}
	*(*int32)(unsafe.Add(a, _consts[58])) = cp + 1
	if cp == 1073741823 {
		cT = cS
		goto I
	}
	*(*int32)(unsafe.Add(a, _consts[58])) = cp
	if cp != 0 {
		cT = cS
		goto I
	}
	Fn2144(m, 20216096)
	a = m.M
	p8 = *(*int32)(unsafe.Add(a, uint32(t)+4))
	p9 = *(*int32)(unsafe.Add(a, uint32(p8)+84))
	cT = p9
I:
	if cT&33554432 != 0 {
		goto bO
	}
	cq = *(*int32)(unsafe.Add(a, _consts[59]))
	if 1073741824 <= cq {
		goto J
	}
	*(*int32)(unsafe.Add(a, _consts[59])) = cq + 1
	if cq == 1073741823 {
		goto J
	}
	*(*int32)(unsafe.Add(a, _consts[59])) = cq
	if cq != 0 {
		goto J
	}
	Fn2144(m, 20187664)
	a = m.M
J:
	I = Fn12723(m, 72)
	a = m.M
	if I == 0 {
		goto bP
	}
	hr = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < hr {
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = hr + 1
bQ:
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = t
	hs = -1
	*(*int32)(unsafe.Add(a, uint32(I))) = hs
	xE = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(I)+8)) = xE
	qa = 0
	pe = *(*int64)(unsafe.Add(a, _consts[60]))
	*(*int64)(unsafe.Add(a, uint32(I)+16)) = pe
	pf = *(*int64)(unsafe.Add(a, _consts[61]))
	*(*int64)(unsafe.Add(a, uint32(I)+24)) = pf
	pg = *(*int64)(unsafe.Add(a, _consts[62]))
	*(*int64)(unsafe.Add(a, uint32(I)+32)) = pg
	ph = *(*int64)(unsafe.Add(a, _consts[63]))
	*(*int64)(unsafe.Add(a, uint32(I)+40)) = ph
	pi = *(*int64)(unsafe.Add(a, _consts[64]))
	*(*int64)(unsafe.Add(a, uint32(I)+48)) = pi
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = pi
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = ph
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = pg
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = pf
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = pe
	*(*int32)(unsafe.Add(a, uint32(I)+56)) = hs
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = I
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	aJ = b
e:
	m.G0 = aJ + 528
	return
g:
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if 1073741823 < uint32(ae) {
		goto ag
	}
	cr = ae << 2
	if 2147483645 <= uint32(cr) {
		goto ag
	}
	if cr != 0 {
		goto bR
	}
	hy = 4
	hz = 0
bS:
	hA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = hA
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = hy
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = hz
	cW = *(*int32)(unsafe.Add(a, _consts[0]))
	cX = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[1])))
	if cX == hA {
		goto bT
	}
	qk = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[1]))) = qk
	ql = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[2])))
	*(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[2]))) = ql + -1
	Fn2197(m, cX)
	a = m.M
	av = cX
bU:
	hC = 0
	hD = *(*int32)(unsafe.Add(a, _consts[0]))
	hE = *(*int32)(unsafe.Add(a, uint32(hD+3836)))
	hF = hE + 4
	hG = *(*int32)(unsafe.Add(a, uint32(hF)))
	eN = av + -8
	*(*int32)(unsafe.Add(a, uint32(hG))) = eN
	hH = av + -4
	qm = *(*int32)(unsafe.Add(a, uint32(hH)))
	*(*int32)(unsafe.Add(a, uint32(hH))) = hG | qm&3
	*(*int32)(unsafe.Add(a, uint32(av+28))) = hC
	*(*int32)(unsafe.Add(a, uint32(av+24))) = 20193444
	*(*int64)(unsafe.Add(a, uint32(av+16))) = 0
	*(*int32)(unsafe.Add(a, uint32(av+8))) = hC
	hI = hD + 3824
	qn = *(*int32)(unsafe.Add(a, uint32(hI)))
	*(*int32)(unsafe.Add(a, uint32(hI))) = qn + 1
	*(*int32)(unsafe.Add(a, uint32(eN))) = hE
	*(*int32)(unsafe.Add(a, uint32(hF))) = eN
	r = av
bV:
	if r == 0 {
		goto bW
	}
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 34359738368
	qo = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = qo
	aw = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	hJ = *(*int32)(unsafe.Add(a, _consts[28]))
	if hJ != 0 {
		eO = hJ
		goto bX
	}
	qp = Fn8643(m)
	a = m.M
	eO = qp
bX:
	qq = *(*int32)(unsafe.Add(a, uint32(eO)+4))
	qr = *(*int32)(unsafe.Add(a, uint32(eO)))
	hK = *(*int32)(unsafe.Add(a, _consts[29]))
	if hK != 0 {
		aX = hK
		goto bY
	}
	qs = Fn8644(m)
	a = m.M
	aX = qs
bY:
	qt = *(*int32)(unsafe.Add(a, uint32(qq)+12))
	qu = m.T0[qt].(func(*base.Module, int32) int32)(m, qr)
	a = m.M
	hL = 8
	cO = *(*int64)(unsafe.Add(a, uint32(aX+hL)))
	cP = cO ^ base.I64_extend_i32_u(qu)
	d = 56
	e = 65280
	f = 40
	g = 16711680
	h = 24
	i = 4278190080
	j = 8
	ak = -6364136223846793006
	aK = (cP<<(uint(d)%64) | cP&e<<(uint(f)%64) | (cP&g<<(uint(h)%64) | cP&i<<(uint(j)%64)) | (int64(uint64(cO)>>(uint(j)%64))&i | int64(uint64(cO)>>(uint(h)%64))&g | (int64(uint64(cO)>>(uint(f)%64))&e | int64(uint64(cO)>>(uint(d)%64))))) * ak
	al = 3278503208170049880
	eC = aK<<(uint(d)%64) | aK&e<<(uint(f)%64) | (aK&g<<(uint(h)%64) | aK&i<<(uint(j)%64)) | (int64(uint64(aK)>>(uint(j)%64))&i | int64(uint64(aK)>>(uint(h)%64))&g | (int64(uint64(aK)>>(uint(f)%64))&e | int64(uint64(aK)>>(uint(d)%64)))) ^ cP*al
	pj = *(*int64)(unsafe.Add(a, uint32(aX)+56))
	am = eC ^ pj
	aL = (am<<(uint(d)%64) | am&e<<(uint(f)%64) | (am&g<<(uint(h)%64) | am&i<<(uint(j)%64)) | (int64(uint64(am)>>(uint(j)%64))&i | int64(uint64(am)>>(uint(h)%64))&g | (int64(uint64(am)>>(uint(f)%64))&e | int64(uint64(am)>>(uint(d)%64))))) * ak
	pk = *(*int64)(unsafe.Add(a, uint32(aX)+32))
	an = am*al ^ (aL<<(uint(d)%64) | aL&e<<(uint(f)%64) | (aL&g<<(uint(h)%64) | aL&i<<(uint(j)%64)) | (int64(uint64(aL)>>(uint(j)%64))&i | int64(uint64(aL)>>(uint(h)%64))&g | (int64(uint64(aL)>>(uint(f)%64))&e | int64(uint64(aL)>>(uint(d)%64))))) ^ pk
	aM = (an<<(uint(d)%64) | an&e<<(uint(f)%64) | (an&g<<(uint(h)%64) | an&i<<(uint(j)%64)) | (int64(uint64(an)>>(uint(j)%64))&i | int64(uint64(an)>>(uint(h)%64))&g | (int64(uint64(an)>>(uint(f)%64))&e | int64(uint64(an)>>(uint(d)%64))))) * ak
	aa = aM<<(uint(d)%64) | aM&e<<(uint(f)%64) | (aM&g<<(uint(h)%64) | aM&i<<(uint(j)%64)) | (int64(uint64(aM)>>(uint(j)%64))&i | int64(uint64(aM)>>(uint(h)%64))&g | (int64(uint64(aM)>>(uint(f)%64))&e | int64(uint64(aM)>>(uint(d)%64)))) ^ an*al
	ao = *(*int64)(unsafe.Add(a, uint32(aX)))
	eD = ao ^ -1
	aN = (aa<<(uint(d)%64) | aa&e<<(uint(f)%64) | (aa&g<<(uint(h)%64) | aa&i<<(uint(j)%64)) | (int64(uint64(aa)>>(uint(j)%64))&i | int64(uint64(aa)>>(uint(h)%64))&g | (int64(uint64(aa)>>(uint(f)%64))&e | int64(uint64(aa)>>(uint(d)%64))))) * eD
	eE = ao<<(uint(d)%64) | ao&e<<(uint(f)%64) | (ao&g<<(uint(h)%64) | ao&i<<(uint(j)%64)) | (int64(uint64(ao)>>(uint(j)%64))&i | int64(uint64(ao)>>(uint(h)%64))&g | (int64(uint64(ao)>>(uint(f)%64))&e | int64(uint64(ao)>>(uint(d)%64))))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = base.I64_rotl(aN<<(uint(d)%64)|aN&e<<(uint(f)%64)|(aN&g<<(uint(h)%64)|aN&i<<(uint(j)%64))|(int64(uint64(aN)>>(uint(j)%64))&i|int64(uint64(aN)>>(uint(h)%64))&g|(int64(uint64(aN)>>(uint(f)%64))&e|int64(uint64(aN)>>(uint(d)%64))))^aa*eE, aa)
	pl = *(*int64)(unsafe.Add(a, uint32(aX)+48))
	ap = eC ^ pl
	aO = (ap<<(uint(d)%64) | ap&e<<(uint(f)%64) | (ap&g<<(uint(h)%64) | ap&i<<(uint(j)%64)) | (int64(uint64(ap)>>(uint(j)%64))&i | int64(uint64(ap)>>(uint(h)%64))&g | (int64(uint64(ap)>>(uint(f)%64))&e | int64(uint64(ap)>>(uint(d)%64))))) * ak
	pm = *(*int64)(unsafe.Add(a, uint32(aX)+40))
	aq = ap*al ^ (aO<<(uint(d)%64) | aO&e<<(uint(f)%64) | (aO&g<<(uint(h)%64) | aO&i<<(uint(j)%64)) | (int64(uint64(aO)>>(uint(j)%64))&i | int64(uint64(aO)>>(uint(h)%64))&g | (int64(uint64(aO)>>(uint(f)%64))&e | int64(uint64(aO)>>(uint(d)%64))))) ^ pm
	aP = (aq<<(uint(d)%64) | aq&e<<(uint(f)%64) | (aq&g<<(uint(h)%64) | aq&i<<(uint(j)%64)) | (int64(uint64(aq)>>(uint(j)%64))&i | int64(uint64(aq)>>(uint(h)%64))&g | (int64(uint64(aq)>>(uint(f)%64))&e | int64(uint64(aq)>>(uint(d)%64))))) * ak
	ab = aP<<(uint(d)%64) | aP&e<<(uint(f)%64) | (aP&g<<(uint(h)%64) | aP&i<<(uint(j)%64)) | (int64(uint64(aP)>>(uint(j)%64))&i | int64(uint64(aP)>>(uint(h)%64))&g | (int64(uint64(aP)>>(uint(f)%64))&e | int64(uint64(aP)>>(uint(d)%64)))) ^ aq*al
	aQ = (ab<<(uint(d)%64) | ab&e<<(uint(f)%64) | (ab&g<<(uint(h)%64) | ab&i<<(uint(j)%64)) | (int64(uint64(ab)>>(uint(j)%64))&i | int64(uint64(ab)>>(uint(h)%64))&g | (int64(uint64(ab)>>(uint(f)%64))&e | int64(uint64(ab)>>(uint(d)%64))))) * eD
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = base.I64_rotl(aQ<<(uint(d)%64)|aQ&e<<(uint(f)%64)|(aQ&g<<(uint(h)%64)|aQ&i<<(uint(j)%64))|(int64(uint64(aQ)>>(uint(j)%64))&i|int64(uint64(aQ)>>(uint(h)%64))&g|(int64(uint64(aQ)>>(uint(f)%64))&e|int64(uint64(aQ)>>(uint(d)%64))))^ab*eE, ab)
	ar = eC ^ pm
	aR = (ar<<(uint(d)%64) | ar&e<<(uint(f)%64) | (ar&g<<(uint(h)%64) | ar&i<<(uint(j)%64)) | (int64(uint64(ar)>>(uint(j)%64))&i | int64(uint64(ar)>>(uint(h)%64))&g | (int64(uint64(ar)>>(uint(f)%64))&e | int64(uint64(ar)>>(uint(d)%64))))) * ak
	as = pj ^ (ar*al ^ (aR<<(uint(d)%64) | aR&e<<(uint(f)%64) | (aR&g<<(uint(h)%64) | aR&i<<(uint(j)%64)) | (int64(uint64(aR)>>(uint(j)%64))&i | int64(uint64(aR)>>(uint(h)%64))&g | (int64(uint64(aR)>>(uint(f)%64))&e | int64(uint64(aR)>>(uint(d)%64))))))
	aS = (as<<(uint(d)%64) | as&e<<(uint(f)%64) | (as&g<<(uint(h)%64) | as&i<<(uint(j)%64)) | (int64(uint64(as)>>(uint(j)%64))&i | int64(uint64(as)>>(uint(h)%64))&g | (int64(uint64(as)>>(uint(f)%64))&e | int64(uint64(as)>>(uint(d)%64))))) * ak
	ac = aS<<(uint(d)%64) | aS&e<<(uint(f)%64) | (aS&g<<(uint(h)%64) | aS&i<<(uint(j)%64)) | (int64(uint64(aS)>>(uint(j)%64))&i | int64(uint64(aS)>>(uint(h)%64))&g | (int64(uint64(aS)>>(uint(f)%64))&e | int64(uint64(aS)>>(uint(d)%64)))) ^ as*al
	aT = (ac<<(uint(d)%64) | ac&e<<(uint(f)%64) | (ac&g<<(uint(h)%64) | ac&i<<(uint(j)%64)) | (int64(uint64(ac)>>(uint(j)%64))&i | int64(uint64(ac)>>(uint(h)%64))&g | (int64(uint64(ac)>>(uint(f)%64))&e | int64(uint64(ac)>>(uint(d)%64))))) * eD
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = base.I64_rotl(aT<<(uint(d)%64)|aT&e<<(uint(f)%64)|(aT&g<<(uint(h)%64)|aT&i<<(uint(j)%64))|(int64(uint64(aT)>>(uint(j)%64))&i|int64(uint64(aT)>>(uint(h)%64))&g|(int64(uint64(aT)>>(uint(f)%64))&e|int64(uint64(aT)>>(uint(d)%64))))^ac*eE, ac)
	at = eC ^ pk
	aU = (at<<(uint(d)%64) | at&e<<(uint(f)%64) | (at&g<<(uint(h)%64) | at&i<<(uint(j)%64)) | (int64(uint64(at)>>(uint(j)%64))&i | int64(uint64(at)>>(uint(h)%64))&g | (int64(uint64(at)>>(uint(f)%64))&e | int64(uint64(at)>>(uint(d)%64))))) * ak
	au = pl ^ (at*al ^ (aU<<(uint(d)%64) | aU&e<<(uint(f)%64) | (aU&g<<(uint(h)%64) | aU&i<<(uint(j)%64)) | (int64(uint64(aU)>>(uint(j)%64))&i | int64(uint64(aU)>>(uint(h)%64))&g | (int64(uint64(aU)>>(uint(f)%64))&e | int64(uint64(aU)>>(uint(d)%64))))))
	aV = (au<<(uint(d)%64) | au&e<<(uint(f)%64) | (au&g<<(uint(h)%64) | au&i<<(uint(j)%64)) | (int64(uint64(au)>>(uint(j)%64))&i | int64(uint64(au)>>(uint(h)%64))&g | (int64(uint64(au)>>(uint(f)%64))&e | int64(uint64(au)>>(uint(d)%64))))) * ak
	ad = aV<<(uint(d)%64) | aV&e<<(uint(f)%64) | (aV&g<<(uint(h)%64) | aV&i<<(uint(j)%64)) | (int64(uint64(aV)>>(uint(j)%64))&i | int64(uint64(aV)>>(uint(h)%64))&g | (int64(uint64(aV)>>(uint(f)%64))&e | int64(uint64(aV)>>(uint(d)%64)))) ^ au*al
	aW = (ad<<(uint(d)%64) | ad&e<<(uint(f)%64) | (ad&g<<(uint(h)%64) | ad&i<<(uint(j)%64)) | (int64(uint64(ad)>>(uint(j)%64))&i | int64(uint64(ad)>>(uint(h)%64))&g | (int64(uint64(ad)>>(uint(f)%64))&e | int64(uint64(ad)>>(uint(d)%64))))) * eD
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = base.I64_rotl(aW<<(uint(d)%64)|aW&e<<(uint(f)%64)|(aW&g<<(uint(h)%64)|aW&i<<(uint(j)%64))|(int64(uint64(aW)>>(uint(j)%64))&i|int64(uint64(aW)>>(uint(h)%64))&g|(int64(uint64(aW)>>(uint(f)%64))&e|int64(uint64(aW)>>(uint(d)%64))))^ad*eE, ad)
	bR = b + 448
	qv = m.G0
	cs = qv - 16
	m.G0 = cs
	if aw != 0 {
		goto bZ
	}
	qw = 0
	xF = *(*int64)(unsafe.Add(a, _consts[31]))
	*(*int64)(unsafe.Add(a, uint32(bR)+8)) = xF
	xG = *(*int64)(unsafe.Add(a, _consts[30]))
	*(*int64)(unsafe.Add(a, uint32(bR))) = xG
b0:
	m.G0 = cs + 16
	xH = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = xH
	xI = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = xI
	xJ = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = xJ
	xK = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = xK
	xL = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = xL
	xM = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = xM
	qB = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+28)))
	hV = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+18)))
	if hV == 2 {
		goto b1
	}
	eQ = hV
b2:
	qC = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	hW = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+17)))
	if hW == 2 {
		goto b3
	}
	eR = hW
b4:
	if eR&3 == 2 {
		goto ah
	}
	hX = 1
	if eR&hX != 0 {
		goto ah
	}
	if eQ&1 != 0 {
		ct = hX
		goto ai
	}
	cZ = Fn12723(m, 8)
	a = m.M
	if cZ == 0 {
		goto b5
	}
	*(*int32)(unsafe.Add(a, uint32(cZ)+4)) = 73
	*(*int32)(unsafe.Add(a, uint32(cZ))) = 19593827
	eS = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(eS)
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 19578088
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = cZ
	hY = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = hY
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(eS)
	*(*int32)(unsafe.Add(a, uint32(l0))) = hY
	eT = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if eT == eS {
		goto b6
	}
	hZ = eT << 3
	if hZ+eT != -17 {
		qD = *(*int32)(unsafe.Add(a, uint32(b)+24))
		Fn12726(m, qD-hZ+-8)
		a = m.M
	}
b6:
	eU = b + 12
	h0 = *(*int32)(unsafe.Add(a, uint32(eU)+4))
	h1 = *(*int32)(unsafe.Add(a, uint32(eU)+8))
	if h1 == 0 {
		goto b7
	}
	h2 = h1
	aZ = h0
b8:
	Fn9357(m, aZ+16)
	a = m.M
	h3 = aZ + 56
	qE = *(*int32)(unsafe.Add(a, uint32(h3)))
	if qE == -1 {
		goto b9
	}
	Fn9358(m, h3)
	a = m.M
b9:
	qF = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if qF != -1 {
		goto ca
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(aZ+4)))
	qG = 0
	qH = *(*int32)(unsafe.Add(a, _consts[21]))
	if qG < qH {
		goto cb
	}
	Fn8601(m, c0)
	a = m.M
p:
	h6 = h2 + -1
	if h6 != 0 {
		h2 = h6
		aZ = aZ + 72
		goto b8
	}
b7:
	qI = *(*int32)(unsafe.Add(a, uint32(eU)))
	if qI == 0 {
		goto cc
	}
	Fn12725(m, h0)
	a = m.M
cc:
	h7 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < h7 {
		Q = b
		aH = q
		aI = l
		goto h
	}
	h8 = h7 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = h8
	if h8 == 0 {
		hb = b
		hc = q
		hd = l
		he = r
		goto K
	}
	Q = b
	aH = q
	aI = l
h:
	o2 = *(*int32)(unsafe.Add(a, uint32(Q)+264))
	o3 = *(*int32)(unsafe.Add(a, uint32(Q)+268))
	if o3 == 0 {
		goto cd
	}
	hf = o2
	o4 = o3
ce:
	eB = *(*int32)(unsafe.Add(a, uint32(hf)))
	xB = 0
	xC = *(*int32)(unsafe.Add(a, _consts[21]))
	if xB < xC {
		goto cf
	}
	Fn8601(m, eB)
	a = m.M
L:
	o7 = o4 + -1
	if o7 != 0 {
		hf = hf + 4
		o4 = o7
		goto ce
	}
cd:
	xD = *(*int32)(unsafe.Add(a, uint32(Q)+260))
	if xD == 0 {
		ah = Q
		ai = aH
		aj = aI
		goto l
	}
	Fn12726(m, o2)
	a = m.M
	ah = Q
	ai = aH
	aj = aI
l:
	if ai == 0 {
		goto M
	}
	o8 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < o8 {
		goto M
	}
	o9 = o8 + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = o9
	if o9 != 0 {
		goto M
	}
	Fn2144(m, ai)
	a = m.M
M:
	if aj == 0 {
		aJ = ah
		goto e
	}
	pa = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < pa {
		aJ = ah
		goto e
	}
	pb = pa + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = pb
	if pb != 0 {
		aJ = ah
		goto e
	}
	pc = ah
	pd = aj
cg:
	Fn2144(m, pd)
	a = m.M
	aJ = pc
	goto e
bP:
	Fn11121(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bM:
	qj = m.G0
	bQ = qj - 16
	m.G0 = bQ
	*(*int32)(unsafe.Add(a, uint32(bQ)+4)) = 10
	*(*int32)(unsafe.Add(a, uint32(bQ))) = 19579800
	Fn11408(m, b+456)
	a = m.M
	Fn4155(m, 0)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(bQ)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(bQ)
	Fn8594(m, 16963262, bQ+8, 19765732)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bH:
	qi = m.G0
	bP = qi - 16
	m.G0 = bP
	*(*int32)(unsafe.Add(a, uint32(bP)+4)) = 10
	*(*int32)(unsafe.Add(a, uint32(bP))) = 19579800
	Fn11408(m, b+456)
	a = m.M
	Fn4155(m, 0)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(bP)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(bP)
	Fn8594(m, 16963262, bP+8, 19765732)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bO:
	if t == 0 {
		goto ch
	}
	qd = *(*int32)(unsafe.Add(a, uint32(t+4)))
	qe = int32(*(*uint8)(unsafe.Add(a, uint32(qd+87))))
	if qe&2 != 0 {
		goto ci
	}
ch:
	Fn4147(m, 16960581, 3284)
	a = m.M
	eM = 0
cj:
	if eM == 0 {
		goto ck
	}
	q = eM
	l = 0
	goto g
bN:
	hw = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < hw {
		goto cl
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = hw + 1
cl:
	q = t
	l = 0
	goto g
ae:
	eL = *(*int32)(unsafe.Add(a, uint32(t)+8))
	hu = *(*int32)(unsafe.Add(a, uint32(eL)))
	if 1073741823 < hu {
		cU = eL
		goto cm
	}
	*(*int32)(unsafe.Add(a, uint32(eL))) = hu + 1
	qb = *(*int32)(unsafe.Add(a, uint32(t)+8))
	cU = qb
cm:
	cV = *(*int32)(unsafe.Add(a, uint32(t)+12))
	if cV != 0 {
		goto cn
	}
	q = cU
	l = 0
	goto g
bF:
	ht = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ht {
		goto co
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = ht + 1
co:
	q = bM
	l = t
	goto g
N:
	eK = eJ
	goto af
bI:
	hl = 0
	hm = *(*int32)(unsafe.Add(a, uint32(eG+8)))
	if hm < 1 {
		eJ = hl
		goto N
	}
	eI = eG + 16
	hn = hm
cp:
	p2 = *(*int32)(unsafe.Add(a, uint32(eI)))
	if p2 == cQ {
		goto cq
	}
	ho = hn + -1
	if ho == 0 {
		eJ = hl
		goto N
	}
	eI = eI + 4
	hn = ho
	goto cp
cr:
	eJ = base.B2i32(cQ == 20217688)
	goto N
bK:
	hk = *(*int32)(unsafe.Add(a, uint32(eH+128)))
	if hk != 0 {
		eH = hk
		goto bJ
	}
	goto cr
cq:
	eK = 1
	goto af
cn:
	hv = *(*int32)(unsafe.Add(a, uint32(cV)))
	if 1073741823 < hv {
		q = cU
		l = cV
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(cV))) = hv + 1
	qc = *(*int32)(unsafe.Add(a, uint32(t)+12))
	q = cU
	l = qc
	goto g
ck:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ci:
	qf = *(*int32)(unsafe.Add(a, uint32(t+12)))
	qg = *(*int32)(unsafe.Add(a, uint32(t+8)))
	qh = Fn2575(m, qf, qg)
	a = m.M
	eM = qh
	goto cj
K:
	Fn2144(m, he)
	a = m.M
	Q = hb
	aH = hc
	aI = hd
	goto h
i:
	g9 = *(*int32)(unsafe.Add(a, uint32(P)+28))
	if g9 == 0 {
		goto cs
	}
	oS = g9 << 3
	if oS+g9 != -17 {
		xv = *(*int32)(unsafe.Add(a, uint32(P)+24))
		Fn12726(m, xv-oS+-8)
		a = m.M
	}
cs:
	ha = P + 12
	oT = *(*int32)(unsafe.Add(a, uint32(ha)+4))
	oU = *(*int32)(unsafe.Add(a, uint32(ha)+8))
	if oU == 0 {
		goto ct
	}
	oV = oU
	bK = oT
cu:
	Fn9357(m, bK+16)
	a = m.M
	oW = bK + 56
	xw = *(*int32)(unsafe.Add(a, uint32(oW)))
	if xw == -1 {
		goto cv
	}
	Fn9358(m, oW)
	a = m.M
cv:
	xx = *(*int32)(unsafe.Add(a, uint32(bK)))
	if xx != -1 {
		goto cw
	}
	eA = *(*int32)(unsafe.Add(a, uint32(bK+4)))
	xy = 0
	xz = *(*int32)(unsafe.Add(a, _consts[21]))
	if xy < xz {
		goto cx
	}
	Fn8601(m, eA)
	a = m.M
q:
	oZ = oV + -1
	if oZ != 0 {
		oV = oZ
		bK = bK + 72
		goto cu
	}
ct:
	xA = *(*int32)(unsafe.Add(a, uint32(ha)))
	if xA == 0 {
		goto cy
	}
	Fn12725(m, oT)
	a = m.M
cy:
	o0 = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < o0 {
		Q = P
		aH = aE
		aI = aF
		goto h
	}
	o1 = o0 + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = o1
	if o1 != 0 {
		Q = P
		aH = aE
		aI = aF
		goto h
	}
	hb = P
	hc = aE
	hd = aF
	he = aG
	goto K
j:
	ez = *(*int32)(unsafe.Add(a, uint32(l3)+24))
	*(*int32)(unsafe.Add(a, uint32(l3)+24)) = jo
	if ez == 0 {
		P = b
		aE = q
		aF = l
		aG = r
		goto i
	}
	oQ = *(*int32)(unsafe.Add(a, uint32(ez)))
	if 1073741823 < oQ {
		P = b
		aE = q
		aF = l
		aG = r
		goto i
	}
	oR = oQ + -1
	*(*int32)(unsafe.Add(a, uint32(ez))) = oR
	if oR != 0 {
		P = b
		aE = q
		aF = l
		aG = r
		goto i
	}
	Fn2144(m, ez)
	a = m.M
	P = b
	aE = q
	aF = l
	aG = r
	goto i
f:
	uH = 0
	dY = *(*int32)(unsafe.Add(a, _consts[0]))
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)+uint32(_consts[1])))
	if dZ == uH {
		goto cz
	}
	uI = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(dY)+uint32(_consts[1]))) = uI
	uJ = *(*int32)(unsafe.Add(a, uint32(dY)+uint32(_consts[2])))
	*(*int32)(unsafe.Add(a, uint32(dY)+uint32(_consts[2]))) = uJ + -1
	Fn2197(m, dZ)
	a = m.M
	az = dZ
cA:
	ln = 0
	lo = *(*int32)(unsafe.Add(a, _consts[0]))
	lp = *(*int32)(unsafe.Add(a, uint32(lo+3836)))
	lq = lp + 4
	lr = *(*int32)(unsafe.Add(a, uint32(lq)))
	gp = az + -8
	*(*int32)(unsafe.Add(a, uint32(lr))) = gp
	ls = az + -4
	uK = *(*int32)(unsafe.Add(a, uint32(ls)))
	*(*int32)(unsafe.Add(a, uint32(ls))) = lr | uK&3
	*(*int32)(unsafe.Add(a, uint32(az+28))) = ln
	*(*int32)(unsafe.Add(a, uint32(az+24))) = 20193444
	*(*int64)(unsafe.Add(a, uint32(az+16))) = 0
	*(*int32)(unsafe.Add(a, uint32(az+8))) = ln
	lt = lo + 3824
	uL = *(*int32)(unsafe.Add(a, uint32(lt)))
	*(*int32)(unsafe.Add(a, uint32(lt))) = uL + 1
	*(*int32)(unsafe.Add(a, uint32(gp))) = lp
	*(*int32)(unsafe.Add(a, uint32(lq))) = gp
	H = az
cB:
	if H == 0 {
		goto cC
	}
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = H
	if l == 0 {
		c = b
		A = q
		B = l
		C = r
		v = H
		goto m
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(l)+8))
	uM = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if uint32(d0) <= uint32(uM) {
		c = b
		A = q
		B = l
		C = r
		v = H
		goto m
	}
	lu = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < lu {
		goto cD
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = lu + 1
cD:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = d0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = d0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = l
	uN = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if d0 != uN {
		goto aj
	}
	lv = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	lw = b + 436
	cg = b + 464
	lx = b + 244
	uO = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+24)))
	ly = 1
	uP = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+26)))
	lz = l
cE:
	uQ = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if uQ == -1 {
		goto cF
	}
	gq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+376)) = gq
	*(*int32)(unsafe.Add(a, uint32(b)+448)) = gq
	uR = Fn1785(m, lz, b+164, b+376, b+448, gq)
	a = m.M
	if uR == 0 {
		goto cG
	}
	uS = *(*int32)(unsafe.Add(a, uint32(b)+172))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = uS + -1
	p = *(*int32)(unsafe.Add(a, uint32(b)+376))
	lA = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < lA {
		goto cH
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = lA + 1
cH:
	s = *(*int32)(unsafe.Add(a, uint32(b)+448))
	lB = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < lB {
		goto cI
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = lB + 1
cI:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = s
	lC = 1
	Fn10343(m, b+272, b+176, lC, 0)
	a = m.M
	uT = *(*int32)(unsafe.Add(a, uint32(b)+272))
	switch uT + lC {
	case 0:
		goto cJ
	case 1:
		goto cK
	default:
	}
	AS = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = AS
	AT = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = AT
	AU = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = AU
	AV = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = AV
	AW = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(l0))) = AW
cL:
	ni = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ni {
		goto ak
	}
	nj = ni + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = nj
	if nj != 0 {
		goto ak
	}
	Fn2144(m, s)
	a = m.M
ak:
	nk = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < nk {
		goto al
	}
	nl = nk + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = nl
	if nl != 0 {
		goto al
	}
	Fn2144(m, p)
	a = m.M
al:
	gK = *(*int32)(unsafe.Add(a, uint32(b)+160))
	nm = *(*int32)(unsafe.Add(a, uint32(gK)))
	if 1073741823 < nm {
		Z = b
		bF = q
		bG = l
		bH = r
		bI = H
		goto r
	}
	nn = nm + -1
	*(*int32)(unsafe.Add(a, uint32(gK))) = nn
	if nn != 0 {
		Z = b
		bF = q
		bG = l
		bH = r
		bI = H
		goto r
	}
	Fn2144(m, gK)
	a = m.M
	Z = b
	bF = q
	bG = l
	bH = r
	bI = H
r:
	oE = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < oE {
		goto am
	}
	oF = oE + -1
	*(*int32)(unsafe.Add(a, uint32(bI))) = oF
	if oF != 0 {
		goto am
	}
	Fn2144(m, bI)
	a = m.M
am:
	g7 = *(*int32)(unsafe.Add(a, uint32(Z)+28))
	if g7 == 0 {
		goto cM
	}
	oG = g7 << 3
	if oG+g7 != -17 {
		xp = *(*int32)(unsafe.Add(a, uint32(Z)+24))
		Fn12726(m, xp-oG+-8)
		a = m.M
	}
cM:
	g8 = Z + 12
	oH = *(*int32)(unsafe.Add(a, uint32(g8)+4))
	oI = *(*int32)(unsafe.Add(a, uint32(g8)+8))
	if oI == 0 {
		goto cN
	}
	oJ = oI
	bJ = oH
cO:
	Fn9357(m, bJ+16)
	a = m.M
	oK = bJ + 56
	xq = *(*int32)(unsafe.Add(a, uint32(oK)))
	if xq == -1 {
		goto cP
	}
	Fn9358(m, oK)
	a = m.M
cP:
	xr = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if xr != -1 {
		goto cQ
	}
	ey = *(*int32)(unsafe.Add(a, uint32(bJ+4)))
	xs = 0
	xt = *(*int32)(unsafe.Add(a, _consts[21]))
	if xs < xt {
		goto cR
	}
	Fn8601(m, ey)
	a = m.M
s:
	oN = oJ + -1
	if oN != 0 {
		oJ = oN
		bJ = bJ + 72
		goto cO
	}
cN:
	xu = *(*int32)(unsafe.Add(a, uint32(g8)))
	if xu == 0 {
		goto cS
	}
	Fn12725(m, oH)
	a = m.M
cS:
	oO = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < oO {
		Q = Z
		aH = bF
		aI = bG
		goto h
	}
	oP = oO + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = oP
	if oP != 0 {
		Q = Z
		aH = bF
		aI = bG
		goto h
	}
	hb = Z
	hc = bF
	hd = bG
	he = bH
	goto K
cT:
	if ae == 0 {
		gc = 1
		k9 = fU
		goto cU
	}
	gc = ae + 1
	k9 = fU + ae<<2
cU:
	gd = *(*int32)(unsafe.Add(a, uint32(k9)))
	la = *(*int32)(unsafe.Add(a, uint32(gd)))
	if 1073741823 < la {
		goto cV
	}
	*(*int32)(unsafe.Add(a, uint32(gd))) = la + 1
cV:
	dS = Fn12723(m, 48)
	a = m.M
	if dS == 0 {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(dS))) = 2
	*(*int64)(unsafe.Add(a, uint32(dS)+8)) = base.I64_extend_i32_u(ae)
	T = b + 456
	uq = 0
	zO = *(*int64)(unsafe.Add(a, _consts[65]))
	*(*int64)(unsafe.Add(a, uint32(T))) = zO
	zP = *(*int64)(unsafe.Add(a, _consts[66]))
	*(*int64)(unsafe.Add(a, uint32(T)+8)) = zP
	zQ = *(*int64)(unsafe.Add(a, _consts[67]))
	*(*int64)(unsafe.Add(a, uint32(T)+16)) = zQ
	zR = *(*int64)(unsafe.Add(a, _consts[68]))
	*(*int64)(unsafe.Add(a, uint32(T)+24)) = zR
	zS = *(*int64)(unsafe.Add(a, _consts[69]))
	*(*int64)(unsafe.Add(a, uint32(T)+32)) = zS
	dT = *(*int32)(unsafe.Add(a, uint32(b)+20))
	ur = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if dT != ur {
		goto ao
	}
	dU = b + 12
	us = m.G0
	bq = us - 16
	m.G0 = bq
	ge = 4
	lb = *(*int32)(unsafe.Add(a, uint32(dU)))
	ut = *(*int32)(unsafe.Add(a, uint32(dU)+4))
	lc = lb << 1
	if uint32(ge) < uint32(lc) {
		goto cW
	}
	gf = ge
cX:
	Fn8635(m, bq+ge, lb, ut, gf, 8, 72)
	a = m.M
	uu = *(*int32)(unsafe.Add(a, uint32(bq)+4))
	if uu != 1 {
		goto cY
	}
	uv = *(*int32)(unsafe.Add(a, uint32(bq)+8))
	uw = *(*int32)(unsafe.Add(a, uint32(bq)+12))
	Fn8633(m, uv, uw)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ag:
	Fn8594(m, 19759052, 35, 19624024)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cZ:
	Fn8571(m, 4, cr)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bR:
	hx = Fn12723(m, cr)
	a = m.M
	if hx == 0 {
		goto cZ
	}
	hy = hx
	hz = ae
	goto bS
bW:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bT:
	hB = Fn4220(m, 20190240)
	a = m.M
	if hB != 0 {
		av = hB
		goto bU
	}
	Fn1777(m, 20193444)
	a = m.M
	r = 0
	goto bV
bZ:
	if uint32(aw) < 15 {
		goto c0
	}
	if 536870911 < uint32(aw) {
		goto c1
	}
	qx = base.I32_div_u_s(aw<<3, int32(7))
	bS = int32(1) << (uint(32-base.I32_clz(qx+-1)) % 32)
c2:
	pn = base.I64_extend_i32_u(hL) * base.I64_extend_i32_u(bS)
	if base.I32_wrap_i64(int64(uint64(pn)>>32)) != 0 {
		goto t
	}
	hP = base.I32_wrap_i64(pn)
	if 4294967288 < uint32(hP) {
		goto t
	}
	cY = bS + 8
	hQ = (hP + 7) & -8
	aY = cY + hQ
	if uint32(aY) < uint32(cY) {
		goto t
	}
	if 2147483640 < uint32(aY) {
		goto t
	}
	if aY != 0 {
		goto c3
	}
	hR = 8
c4:
	hS = hR + hQ
	if cY == 0 {
		goto c5
	}
	base.MemoryFill(m, hS, int32(255), cY)
c5:
	*(*int32)(unsafe.Add(a, uint32(bR)+12)) = 0
	hT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(bR)+4)) = hT
	*(*int32)(unsafe.Add(a, uint32(bR))) = hS
	if uint32(bS) < 9 {
		goto c6
	}
	hU = int32(uint32(bS)>>3) * 7
c7:
	*(*int32)(unsafe.Add(a, uint32(bR)+8)) = hU
	goto b0
t:
	Fn8594(m, 19643026, 57, 19643056)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c1:
	Fn8594(m, 19643026, 57, 19643056)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c0:
	hM = 4
	hN = 8
	if uint32(aw) < uint32(hM) {
		goto c8
	}
	hO = aw&hN + hN
c9:
	bS = hO
	goto c2
c8:
	hO = hM
	goto c9
c3:
	if 7 < uint32(aY) {
		goto da
	}
	*(*int32)(unsafe.Add(a, uint32(cs)+12)) = 0
	qy = Fn12730(m, cs+12, 8, aY)
	a = m.M
	if qy != 0 {
		goto db
	}
	qz = *(*int32)(unsafe.Add(a, uint32(cs)+12))
	eP = qz
dc:
	if eP != 0 {
		hR = eP
		goto c4
	}
db:
	Fn8571(m, 8, aY)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
da:
	qA = Fn12722(m, aY)
	a = m.M
	eP = qA
	goto dc
c6:
	hU = hT
	goto c7
b1:
	eQ = qB
	goto b2
b5:
	Fn11121(m, 8, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ai:
	if aw == 0 {
		goto ap
	}
	ia = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ib = 1
	ic = ct & ib
	id = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	k = b + 456
	bT = *(*int32)(unsafe.Add(a, uint32(l2)))
	c1 = b + 504
	n = ia
	cl = 0
	a0 = bM
	a1 = bM
	a2 = bM
	cu = bM
dd:
	ie = 0
	if q == ie {
		c2 = ie
		goto aq
	}
	ig = 0
	qJ = int32(*(*uint8)(unsafe.Add(a, uint32(n)+76)))
	if qJ == ig {
		c2 = ig
		goto aq
	}
	qK = Fn10364(m, q, base.I32_wrap_i64(cl))
	a = m.M
	c2 = qK
aq:
	cv = 0
	if l == cv {
		bd = cv
		cA = a0
		cB = a1
		cC = a2
		u = cu
		goto n
	}
	qL = *(*int32)(unsafe.Add(a, uint32(n)))
	if qL == 2 {
		bd = cv
		cA = a0
		cB = a1
		cC = a2
		u = cu
		goto n
	}
	eV = *(*int32)(unsafe.Add(a, uint32(n)+28))
	if uint32(eV) < 2 {
		goto de
	}
	ih = n + 32
	ii = 0
	ij = *(*int32)(unsafe.Add(a, uint32(n)+4))
	ik = base.B2i32(ic == ii) & base.B2i32(ij != ii)
	if uint32(ct) < 2 {
		ay = ih
		dm = ik
		b4 = a0
		b5 = a1
		b6 = a2
		goto u
	}
	qM = *(*int32)(unsafe.Add(a, uint32(n)+8))
	eW = ij
	eX = ih
	eY = ik
	eZ = qM
df:
	if eW == 0 {
		ay = eX
		dm = eY
		b4 = a0
		b5 = a1
		b6 = a2
		goto u
	}
	a3 = eZ
	e0 = a0
	e1 = a1
	e2 = a2
dg:
	R = *(*int32)(unsafe.Add(a, uint32(a3)+12))
	io = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < io {
		goto dh
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = io + 1
dh:
	*(*int32)(unsafe.Add(a, uint32(b)+376)) = 0
	e3 = b + 376
	qN = m.G0
	a4 = qN - 16
	m.G0 = a4
	e4 = *(*int32)(unsafe.Add(a, uint32(l+4)))
	if e4 == 20193232 {
		goto O
	}
	qO = *(*int32)(unsafe.Add(a, uint32(e4+84)))
	if qO&536870912 != 0 {
		goto O
	}
	qP = Fn2627(m, e4, 20193232)
	a = m.M
	if qP != 0 {
		goto O
	}
	Fn4147(m, 16960634, 2568)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e3))) = 0
	bV = -1
ar:
	m.G0 = a4 + 16
	qW = base.B2i32(bV < 0)
	if bV < 0 {
		goto di
	}
	qX = *(*int32)(unsafe.Add(a, uint32(b)+376))
	if bV != 0 {
		goto dj
	}
	iC = 0
dk:
	c6 = iC
as:
	iJ = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < iJ {
		goto at
	}
	iK = iJ + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = iK
	if iK != 0 {
		goto at
	}
	Fn2144(m, R)
	a = m.M
at:
	if bV < 0 {
		goto dl
	}
	if c6 == 0 {
		fd = e0
		fe = e1
		ff = e2
		goto au
	}
	ra = *(*int32)(unsafe.Add(a, uint32(a3)+8))
	rb = *(*int32)(unsafe.Add(a, uint32(a3)+4))
	a5 = c6
	e5 = ra << 4
	bZ = rb
	c7 = e0
	c8 = e1
	c9 = e2
dm:
	if e5 == 0 {
		jg = a5
		dp = a3
		jh = c7
		ji = c8
		jj = c9
		goto av
	}
	e6 = 0
	rc = *(*int32)(unsafe.Add(a, uint32(a5)+4))
	rd = int32(*(*uint8)(unsafe.Add(a, uint32(rc)+87)))
	if rd&16 != 0 {
		a8 = e6
		a9 = c7
		ba = c8
		bb = c9
		goto k
	}
	cx = *(*int32)(unsafe.Add(a, _consts[32]))
	if 1073741823 < cx {
		goto P
	}
	*(*int32)(unsafe.Add(a, _consts[32])) = cx + 1
	if cx == 1073741823 {
		goto P
	}
	*(*int32)(unsafe.Add(a, _consts[32])) = cx
	if cx != 0 {
		goto P
	}
	Fn2144(m, 20225472)
	a = m.M
P:
	re = *(*int32)(unsafe.Add(a, uint32(bZ)))
	switch re {
	default:
	case 1:
		goto dn
	case 2:
		goto do
	}
	da = *(*int32)(unsafe.Add(a, uint32(bZ+4)))
	iL = *(*int32)(unsafe.Add(a, uint32(da)))
	if 1073741823 < iL {
		a6 = da
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(da))) = iL + 1
	a6 = da
Q:
	di = Fn504(m, a5, a6)
	a = m.M
	if di != 0 {
		ax = c7
		a7 = c8
		G = c9
		goto aw
	}
	rn = 0
	ro = *(*int32)(unsafe.Add(a, _consts[25]))
	iS = ro + 88
	dj = *(*int32)(unsafe.Add(a, uint32(iS)))
	*(*int32)(unsafe.Add(a, uint32(iS))) = rn
	if dj == 0 {
		goto dp
	}
	rp = *(*int32)(unsafe.Add(a, uint32(dj)+4))
	rq = *(*int32)(unsafe.Add(a, _consts[23]))
	if rq == 2 {
		goto dq
	}
	rr = 0
	rs = m.G0
	b2 = rs - 16
	m.G0 = b2
	iT = *(*int32)(unsafe.Add(a, _consts[21]))
	*(*int32)(unsafe.Add(a, _consts[21])) = rr
	iU = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b2)+12)) = iU
	*(*int32)(unsafe.Add(a, uint32(b2)+8)) = iT
	*(*int32)(unsafe.Add(a, uint32(b2)+4)) = b + 527
	rt = *(*int32)(unsafe.Add(a, _consts[23]))
	if rt != 2 {
		goto dr
	}
	Fn4273(m, iU)
	a = m.M
	ru = 0
	*(*int32)(unsafe.Add(a, _consts[21])) = iT
	rv = int32(*(*uint8)(unsafe.Add(a, _consts[22])))
	if rv == ru {
		goto ax
	}
	Fn8563(m)
	a = m.M
ax:
	m.G0 = b2 + 16
dq:
	rw = *(*int32)(unsafe.Add(a, _consts[24]))
	if rp != rw {
		goto ds
	}
	Fn8570(m, dj)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ah:
	if eQ&1 != 0 {
		goto dt
	}
	h9 = 2
du:
	ct = h9
	goto ai
b3:
	eR = qC
	goto b4
ca:
	Fn9645(m, aZ)
	a = m.M
	goto p
cb:
	h4 = *(*int32)(unsafe.Add(a, uint32(c0)))
	if 1073741823 < h4 {
		goto p
	}
	h5 = h4 + -1
	*(*int32)(unsafe.Add(a, uint32(c0))) = h5
	if h5 != 0 {
		goto p
	}
	Fn2144(m, c0)
	a = m.M
	goto p
dt:
	h9 = 3
	goto du
ap:
	if q == 0 {
		goto f
	}
	bm = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if uint32(bm) <= uint32(ae) {
		goto f
	}
	fU = q + 16
	kK = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if kK == 0 {
		goto cT
	}
	dM = b + 504
	kL = 0
	fV = kL
	cF = ae
	cG = kL
dv:
	if cF != 0 {
		goto dw
	}
	if uint32(bm) <= uint32(cG) {
		goto f
	}
	fW = fV
	fX = cG
dx:
	tX = *(*int32)(unsafe.Add(a, uint32(fU+fX<<2)))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = tX
	Fn10267(m, b+184, kK+8, b+72, l3)
	a = m.M
	fY = 1
	tY = *(*int32)(unsafe.Add(a, uint32(b)+184))
	switch tY + fY {
	case 0:
		goto dy
	case 1:
		goto dz
	default:
	}
	zJ = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = zJ
	zK = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = zK
	zL = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = zL
	zM = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = zM
	zN = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(l0))) = zN
	P = b
	aE = q
	aF = l
	aG = r
	goto i
n:
	fk = *(*int32)(unsafe.Add(a, uint32(n)+56))
	jm = *(*int32)(unsafe.Add(a, uint32(fk)))
	if 1073741824 <= jm {
		jn = fk
		goto dA
	}
	*(*int32)(unsafe.Add(a, uint32(fk))) = jm + 1
	rU = *(*int32)(unsafe.Add(a, uint32(n)+56))
	jn = rU
dA:
	jo = *(*int32)(unsafe.Add(a, uint32(l3)+24))
	*(*int32)(unsafe.Add(a, uint32(l3)+24)) = jn
	if c2 == 0 {
		goto dB
	}
	if bd != 0 {
		goto dC
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c2
	rV = *(*int32)(unsafe.Add(a, uint32(n)+68))
	Fn10267(m, b+184, rV+8, b+72, l3)
	a = m.M
	rW = *(*int32)(unsafe.Add(a, uint32(b)+184))
	switch rW + 1 {
	case 0:
		goto dD
	case 1:
		goto dE
	default:
	}
	zs = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = zs
	zt = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = zt
	zu = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = zu
	zv = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = zv
	zw = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(l0))) = zw
	goto j
ay:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = jk
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = jl
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	ye = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = ye
	yf = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = yf
	yg = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = yg
	rT = *(*int32)(unsafe.Add(a, uint32(b)+336))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = rT
	P = b
	aE = q
	aF = l
	aG = r
	goto i
dl:
	yb = *(*int64)(unsafe.Add(a, uint32(b)+188))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = yb
	yc = *(*int64)(unsafe.Add(a, uint32(b)+196))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = yc
	yd = *(*int64)(unsafe.Add(a, uint32(b)+204))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = yd
	rR = *(*int32)(unsafe.Add(a, uint32(b)+212))
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = rR
	rS = *(*int32)(unsafe.Add(a, uint32(b)+184))
	jk = rS
	jl = a3
	goto ay
dF:
	x8 = *(*int64)(unsafe.Add(a, uint32(b)+460))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = x8
	x9 = *(*int64)(unsafe.Add(a, uint32(b)+468))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = x9
	ya = *(*int64)(unsafe.Add(a, uint32(b)+476))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ya
	rP = *(*int32)(unsafe.Add(a, uint32(b)+484))
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = rP
	rQ = *(*int32)(unsafe.Add(a, uint32(b)+456))
	jk = rQ
	jl = ay
	goto ay
av:
	rN = *(*int32)(unsafe.Add(a, uint32(dp+16)))
	rO = *(*int32)(unsafe.Add(a, uint32(dp+20)))
	Fn10336(m, b+24, rN, rO)
	a = m.M
	bd = dp
	cA = jh
	cB = ji
	cC = jj
	u = jg
	goto n
u:
	if dm != 0 {
		bd = cv
		cA = b4
		cB = b5
		cC = b6
		u = cu
		goto n
	}
	bc = b + 448
	rF = m.G0
	J = rF - 64
	m.G0 = J
	b7 = *(*int32)(unsafe.Add(a, uint32(ay)+12))
	i6 = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < i6 {
		goto dG
	}
	*(*int32)(unsafe.Add(a, uint32(b7))) = i6 + 1
dG:
	i7 = 0
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = i7
	fg = Fn1799(m, l, b7, J+12)
	a = m.M
	if fg < i7 {
		goto dH
	}
	rG = *(*int32)(unsafe.Add(a, uint32(J)+12))
	if fg != 0 {
		goto dI
	}
	i8 = 0
dJ:
	dn = i8
az:
	i9 = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < i9 {
		goto aA
	}
	ja = i9 + -1
	*(*int32)(unsafe.Add(a, uint32(b7))) = ja
	if ja != 0 {
		goto aA
	}
	Fn2144(m, b7)
	a = m.M
aA:
	if -1 < fg {
		goto dK
	}
	do = J + 24
	x4 = *(*int64)(unsafe.Add(a, uint32(do)+24))
	*(*int64)(unsafe.Add(a, uint32(bc)+32)) = x4
	x5 = *(*int64)(unsafe.Add(a, uint32(do)+16))
	*(*int64)(unsafe.Add(a, uint32(bc)+24)) = x5
	x6 = *(*int64)(unsafe.Add(a, uint32(do)+8))
	*(*int64)(unsafe.Add(a, uint32(bc)+16)) = x6
	x7 = *(*int64)(unsafe.Add(a, uint32(do)))
	*(*int64)(unsafe.Add(a, uint32(bc)+8)) = x7
	fj = 1
aB:
	*(*int32)(unsafe.Add(a, uint32(bc))) = fj
	m.G0 = J + 64
	rM = *(*int32)(unsafe.Add(a, uint32(b)+448))
	if rM != 0 {
		goto dF
	}
	jf = *(*int32)(unsafe.Add(a, uint32(b)+452))
	if jf == 0 {
		bd = cv
		cA = b4
		cB = b5
		cC = b6
		u = cu
		goto n
	}
	jg = jf
	dp = ay
	jh = b4
	ji = b5
	jj = b6
	goto av
de:
	il = n + 32
	im = 0
	in = base.B2i32(ic == im) & base.B2i32(eV != im)
	if uint32(ct) < 2 {
		ay = il
		dm = in
		b4 = a0
		b5 = a1
		b6 = a2
		goto u
	}
	eW = eV
	eX = il
	eY = in
	eZ = n + 4
	goto df
dL:
	ay = eX
	dm = eY
	b4 = fd
	b5 = fe
	b6 = ff
	goto u
di:
	qY = 0
	qZ = *(*int32)(unsafe.Add(a, _consts[25]))
	iD = qZ + 88
	bW = *(*int32)(unsafe.Add(a, uint32(iD)))
	*(*int32)(unsafe.Add(a, uint32(iD))) = qY
	if bW == 0 {
		goto dM
	}
	q0 = *(*int32)(unsafe.Add(a, uint32(bW)+4))
	q1 = *(*int32)(unsafe.Add(a, _consts[23]))
	if q1 == 2 {
		goto dN
	}
	q2 = 0
	q3 = m.G0
	bX = q3 - 16
	m.G0 = bX
	iE = *(*int32)(unsafe.Add(a, _consts[21]))
	*(*int32)(unsafe.Add(a, _consts[21])) = q2
	iF = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bX)+12)) = iF
	*(*int32)(unsafe.Add(a, uint32(bX)+8)) = iE
	*(*int32)(unsafe.Add(a, uint32(bX)+4)) = b + 527
	q4 = *(*int32)(unsafe.Add(a, _consts[23]))
	if q4 != 2 {
		goto dO
	}
	Fn4273(m, iF)
	a = m.M
	q5 = 0
	*(*int32)(unsafe.Add(a, _consts[21])) = iE
	q6 = int32(*(*uint8)(unsafe.Add(a, _consts[22])))
	if q6 == q5 {
		goto aC
	}
	Fn8563(m)
	a = m.M
aC:
	m.G0 = bX + 16
dN:
	q7 = *(*int32)(unsafe.Add(a, _consts[24]))
	if q0 == q7 {
		goto dP
	}
	iG = 0
	q8 = m.G0
	iH = 48
	w = q8 - iH
	m.G0 = w
	*(*int32)(unsafe.Add(a, uint32(w)+32)) = bW
	*(*int64)(unsafe.Add(a, uint32(w)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(w)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(w)+8)) = uint8(iG)
	*(*uint8)(unsafe.Add(a, uint32(w)+36)) = uint8(iG)
	q9 = 1
	*(*uint8)(unsafe.Add(a, uint32(w)+47)) = uint8(q9)
	Fn11411(m, w+36, w+47)
	a = m.M
	xN = *(*int64)(unsafe.Add(a, uint32(w)+32))
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = xN
	xO = *(*int64)(unsafe.Add(a, uint32(w)+24))
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = xO
	xP = *(*int64)(unsafe.Add(a, uint32(w)+16))
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = xP
	xQ = *(*int64)(unsafe.Add(a, uint32(w)+8))
	*(*int64)(unsafe.Add(a, uint32(k))) = xQ
	m.G0 = w + iH
	xR = *(*int64)(unsafe.Add(a, uint32(k)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = xR
	xS = *(*int64)(unsafe.Add(a, uint32(k)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = xS
	xT = *(*int64)(unsafe.Add(a, uint32(k)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = xT
	xU = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = xU
	c6 = bW
	goto as
O:
	qQ = *(*int32)(unsafe.Add(a, uint32(R+4)))
	if qQ != 20225472 {
		goto dQ
	}
	ip = *(*int32)(unsafe.Add(a, uint32(R+12)))
	if ip != -1 {
		iy = ip
		goto aD
	}
dQ:
	iq = Fn2165(m, R)
	a = m.M
	if iq != -1 {
		iy = iq
		goto aD
	}
	bU = Fn4125(m)
	a = m.M
	qR = *(*int32)(unsafe.Add(a, uint32(bU+4)))
	ir = *(*int32)(unsafe.Add(a, _consts[5]))
	if qR == ir {
		goto dR
	}
	Fn4105(m, bU)
	a = m.M
R:
	*(*int32)(unsafe.Add(a, uint32(e3))) = 0
	bV = -1
	goto ar
aD:
	qV = Fn1781(m, l, R, iy, a4+12)
	a = m.M
	if qV != -3 {
		goto dS
	}
	c3 = 0
	c4 = -1
S:
	*(*int32)(unsafe.Add(a, uint32(e3))) = c3
	bV = c4
	goto ar
dR:
	is = *(*int32)(unsafe.Add(a, uint32(l+4)))
	if is != 20193232 {
		goto dT
	}
	iu = 17036955
	iv = ir
dU:
	*(*int32)(unsafe.Add(a, uint32(a4))) = R
	*(*int32)(unsafe.Add(a, uint32(a4)+4)) = bU
	qU = Fn4103(m, iv, iu, a4)
	a = m.M
	iw = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < iw {
		goto R
	}
	ix = iw + -1
	*(*int32)(unsafe.Add(a, uint32(bU))) = ix
	if ix != 0 {
		goto R
	}
	Fn2144(m, bU)
	a = m.M
	goto R
dT:
	qS = Fn2627(m, is, 20193232)
	a = m.M
	if qS != 0 {
		goto dV
	}
	it = 17036996
dW:
	qT = *(*int32)(unsafe.Add(a, _consts[5]))
	iu = it
	iv = qT
	goto dU
dV:
	it = 17036955
	goto dW
dS:
	cw = *(*int32)(unsafe.Add(a, uint32(a4)+12))
	if cw == 0 {
		iz = 0
		c3 = iz
		c4 = iz
		goto S
	}
	iA = 1
	iB = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < iB {
		c3 = cw
		c4 = iA
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(cw))) = iB + 1
	c3 = cw
	c4 = iA
	goto S
dj:
	iC = qX
	goto dk
dP:
	Fn8570(m, bW)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dM:
	bY = b + 184
	c5 = Fn12722(m, 8)
	a = m.M
	if c5 != 0 {
		goto dX
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dO:
	Fn11406(m, bX+4)
	a = m.M
	goto aC
dY:
	c6 = bW
	goto as
dX:
	*(*int32)(unsafe.Add(a, uint32(c5)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(c5))) = 19765396
	iI = 0
	*(*uint8)(unsafe.Add(a, uint32(bY)+28)) = uint8(iI)
	*(*int32)(unsafe.Add(a, uint32(bY)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(bY)+20)) = c5
	*(*int32)(unsafe.Add(a, uint32(bY)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(bY)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(bY))) = uint8(iI)
	goto dY
au:
	i5 = a3 + 24
	if i5 != eZ+eW*24 {
		a3 = i5
		e0 = fd
		e1 = fe
		e2 = ff
		goto dg
	}
	goto dL
dZ:
	fd = a9
	fe = ba
	ff = bb
	goto au
k:
	i3 = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < i3 {
		goto aE
	}
	i4 = i3 + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = i4
	if i4 != 0 {
		goto aE
	}
	Fn2144(m, a5)
	a = m.M
aE:
	if a8 != 0 {
		a5 = a8
		e5 = e5 + -16
		bZ = bZ + 16
		c7 = a9
		c8 = ba
		c9 = bb
		goto dm
	}
	goto dZ
aw:
	iY = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < iY {
		goto aF
	}
	iZ = iY + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = iZ
	if iZ != 0 {
		goto aF
	}
	Fn2144(m, a6)
	a = m.M
aF:
	if di == 0 {
		goto d0
	}
	a8 = di
	a9 = ax
	ba = a7
	bb = G
	goto k
d1:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
do:
	xV = int64(*(*uint32)(unsafe.Add(a, uint32(bZ+4))))
	bL = 0 - xV
	if 1029 < uint64(bL+5) {
		goto d2
	}
	b1 = base.I32_wrap_i64(bL)<<4 + 20252432
v:
	if b1 == 0 {
		goto d1
	}
	a6 = b1
	goto Q
dn:
	cm = int64(*(*uint32)(unsafe.Add(a, uint32(bZ+4))))
	if 1024 < uint64(cm) {
		goto d3
	}
	b0 = base.I32_wrap_i64(cm)<<4 + 20252432
w:
	if b0 != 0 {
		a6 = b0
		goto Q
	}
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d3:
	if 1073741823 < uint64(cm) {
		goto d4
	}
	rf = 0
	db = *(*int32)(unsafe.Add(a, _consts[0]))
	dc = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[38])))
	if dc == rf {
		goto d5
	}
	rg = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[38]))) = rg
	rh = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[39]))) = rh + -1
	Fn2197(m, dc)
	a = m.M
	dd = dc
d6:
	*(*int32)(unsafe.Add(a, uint32(dd+12))) = base.I32_wrap_i64(cm)
	iN = 8
	*(*int32)(unsafe.Add(a, uint32(dd+iN))) = iN
	b0 = dd
	goto w
d4:
	if uint64(cm) < 1152921504606846976 {
		goto d7
	}
	iO = 3
d8:
	e7 = Fn1646(m, iO)
	a = m.M
	if e7 != 0 {
		goto d9
	}
	b0 = 0
	goto w
d5:
	cy = Fn2372(m, 16)
	a = m.M
	if cy == 0 {
		ri = Fn4137(m)
		a = m.M
		b0 = 0
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(cy+4))) = 20189268
	iM = *(*int32)(unsafe.Add(a, _consts[40]))
	if 1073741823 < iM {
		goto ea
	}
	*(*int32)(unsafe.Add(a, _consts[40])) = iM + 1
ea:
	Fn2197(m, cy)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cy+8))) = 1
	dd = cy
	goto d6
d9:
	hg = cm
	e8 = e7 + 12
eb:
	*(*int32)(unsafe.Add(a, uint32(e8))) = base.I32_wrap_i64(hg) & 1073741823
	po = int64(uint64(hg) >> 30)
	if po != 0 {
		hg = po
		e8 = e8 + 4
		goto eb
	}
	b0 = e7
	goto w
d7:
	iO = 2
	goto d8
d2:
	if 2147483646 < uint64(bL+1073741823) {
		goto ec
	}
	rj = 0
	de = *(*int32)(unsafe.Add(a, _consts[0]))
	df = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[38])))
	if df == rj {
		goto ed
	}
	rk = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[38]))) = rk
	rl = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[39]))) = rl + -1
	Fn2197(m, df)
	a = m.M
	dg = df
ee:
	e9 = base.I32_wrap_i64(bL)
	iQ = e9 >> 31
	*(*int32)(unsafe.Add(a, uint32(dg+12))) = e9 ^ iQ - iQ
	iR = 8
	*(*int32)(unsafe.Add(a, uint32(dg+iR))) = int32(uint32(e9)>>30)&2 | iR
	b1 = dg
	goto v
ec:
	pp = bL >> 63
	pq = bL ^ pp - pp
	if uint64(pq) < 1152921504606846976 {
		goto ef
	}
	fa = 3
eg:
	dh = Fn1646(m, fa)
	a = m.M
	if dh != 0 {
		goto eh
	}
	b1 = 0
	goto v
ed:
	cz = Fn2372(m, 16)
	a = m.M
	if cz == 0 {
		rm = Fn4137(m)
		a = m.M
		b1 = 0
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(cz+4))) = 20189268
	iP = *(*int32)(unsafe.Add(a, _consts[40]))
	if 1073741823 < iP {
		goto ei
	}
	*(*int32)(unsafe.Add(a, _consts[40])) = iP + 1
ei:
	Fn2197(m, cz)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cz+8))) = 1
	dg = cz
	goto ee
eh:
	*(*int32)(unsafe.Add(a, uint32(dh+8))) = fa<<3 | base.I32_wrap_i64(int64(uint64(bL)>>62))&2
	fb = dh + 12
	hh = pq
ej:
	*(*int32)(unsafe.Add(a, uint32(fb))) = base.I32_wrap_i64(hh) & 1073741823
	pr = int64(uint64(hh) >> 30)
	if pr != 0 {
		fb = fb + 4
		hh = pr
		goto ej
	}
	b1 = dh
	goto v
ef:
	fa = 2
	goto eg
aG:
	rz = *(*int32)(unsafe.Add(a, uint32(b)+392))
	rA = *(*int32)(unsafe.Add(a, uint32(b)+396))
	rB = *(*int32)(unsafe.Add(a, uint32(b)+400))
	ax = rA
	a7 = rz
	G = rB
	goto aw
dp:
	b3 = b + 376
	dk = Fn12722(m, 8)
	a = m.M
	if dk != 0 {
		goto ek
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dr:
	Fn11406(m, b2+4)
	a = m.M
	goto ax
ds:
	iV = 0
	rx = m.G0
	iW = 48
	x = rx - iW
	m.G0 = x
	*(*int32)(unsafe.Add(a, uint32(x)+32)) = dj
	*(*int64)(unsafe.Add(a, uint32(x)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(x)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(x)+8)) = uint8(iV)
	*(*uint8)(unsafe.Add(a, uint32(x)+36)) = uint8(iV)
	ry = 1
	*(*uint8)(unsafe.Add(a, uint32(x)+47)) = uint8(ry)
	Fn11411(m, x+36, x+47)
	a = m.M
	xW = *(*int64)(unsafe.Add(a, uint32(x)+32))
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = xW
	xX = *(*int64)(unsafe.Add(a, uint32(x)+24))
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = xX
	xY = *(*int64)(unsafe.Add(a, uint32(x)+16))
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = xY
	xZ = *(*int64)(unsafe.Add(a, uint32(x)+8))
	*(*int64)(unsafe.Add(a, uint32(k))) = xZ
	m.G0 = x + iW
	x0 = *(*int64)(unsafe.Add(a, uint32(k)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = x0
	x1 = *(*int64)(unsafe.Add(a, uint32(k)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = x1
	x2 = *(*int64)(unsafe.Add(a, uint32(k)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = x2
	x3 = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = x3
	goto aG
ek:
	*(*int32)(unsafe.Add(a, uint32(dk)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(dk))) = 19765396
	iX = 0
	*(*uint8)(unsafe.Add(a, uint32(b3)+28)) = uint8(iX)
	*(*int32)(unsafe.Add(a, uint32(b3)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(b3)+20)) = dk
	*(*int32)(unsafe.Add(a, uint32(b3)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(b3)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(b3))) = uint8(iX)
	goto aG
d0:
	if a7 == 0 {
		a8 = di
		a9 = ax
		ba = a7
		bb = G
		goto k
	}
	if ax == 0 {
		goto el
	}
	i0 = *(*int32)(unsafe.Add(a, uint32(G)))
	if i0 == 0 {
		goto em
	}
	m.T0[i0].(func(*base.Module, int32))(m, ax)
	a = m.M
em:
	rC = *(*int32)(unsafe.Add(a, uint32(G)+4))
	if rC == 0 {
		a8 = e6
		a9 = ax
		ba = a7
		bb = G
		goto k
	}
	Fn12726(m, ax)
	a = m.M
	a8 = e6
	a9 = ax
	ba = a7
	bb = G
	goto k
el:
	rD = 0
	rE = *(*int32)(unsafe.Add(a, _consts[21]))
	if rD < rE {
		goto en
	}
	Fn8601(m, G)
	a = m.M
	dl = 0
T:
	a8 = 0
	a9 = dl
	ba = a7
	bb = G
	goto k
en:
	fc = 0
	i1 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < i1 {
		dl = fc
		goto T
	}
	i2 = i1 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = i2
	if i2 != 0 {
		dl = fc
		goto T
	}
	Fn2144(m, G)
	a = m.M
	dl = fc
	goto T
dH:
	b8 = Fn4125(m)
	a = m.M
	if b8 == 0 {
		goto eo
	}
	rH = *(*int32)(unsafe.Add(a, uint32(b8)+4))
	rI = *(*int32)(unsafe.Add(a, _consts[23]))
	if rI == 2 {
		goto ep
	}
	Fn8564(m, J+63)
	a = m.M
ep:
	rJ = *(*int32)(unsafe.Add(a, _consts[24]))
	if rH == rJ {
		goto eq
	}
	Fn8565(m, J+24, b8)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(J)+16)) = 1
	dn = b8
	goto az
dI:
	i8 = rG
	goto dJ
eq:
	Fn8570(m, b8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
eo:
	*(*int64)(unsafe.Add(a, uint32(J)+16)) = 0
	Fn8566(m, J+24)
	a = m.M
	dn = b8
	goto az
dK:
	if dn == 0 {
		goto er
	}
	rK = *(*int32)(unsafe.Add(a, uint32(ay)+8))
	rL = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	fh = rL
	b9 = dn
	fi = rK << 4
es:
	if fi == 0 {
		goto et
	}
	jb = Fn8993(m, fh, b9)
	a = m.M
	jc = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < jc {
		goto aH
	}
	jd = jc + -1
	*(*int32)(unsafe.Add(a, uint32(b9))) = jd
	if jd != 0 {
		goto aH
	}
	Fn2144(m, b9)
	a = m.M
aH:
	if jb != 0 {
		fh = fh + 16
		b9 = jb
		fi = fi + -16
		goto es
	}
er:
	je = 0
	*(*int32)(unsafe.Add(a, uint32(bc)+4)) = je
	fj = je
	goto aB
et:
	*(*int32)(unsafe.Add(a, uint32(bc)+4)) = b9
	fj = 0
	goto aB
a:
	dL = *(*int32)(unsafe.Add(a, uint32(l3)+24))
	*(*int32)(unsafe.Add(a, uint32(l3)+24)) = jo
	if dL == 0 {
		goto U
	}
	kH = *(*int32)(unsafe.Add(a, uint32(dL)))
	if 1073741823 < kH {
		goto U
	}
	kI = kH + -1
	*(*int32)(unsafe.Add(a, uint32(dL))) = kI
	if kI != 0 {
		goto U
	}
	Fn2144(m, dL)
	a = m.M
U:
	kJ = n + 80
	if kJ != ia+aw*80 {
		n = kJ
		cl = cl + 1
		a0 = cA
		a1 = cB
		a2 = cC
		cu = u
		goto dd
	}
	goto ap
aI:
	Fn10342(m, b+144, kD)
	a = m.M
	kE = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < kE {
		goto eu
	}
	*(*int32)(unsafe.Add(a, uint32(bT))) = kE + 1
eu:
	zx = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(k)+32)) = zx
	zy = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = zy
	zz = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = zz
	zA = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = zA
	zB = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(k))) = zB
	fR = *(*int32)(unsafe.Add(a, uint32(b)+20))
	tO = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if fR != tO {
		goto aJ
	}
	dK = b + 12
	tP = m.G0
	bl = tP - 16
	m.G0 = bl
	fS = 4
	kF = *(*int32)(unsafe.Add(a, uint32(dK)))
	tQ = *(*int32)(unsafe.Add(a, uint32(dK)+4))
	kG = kF << 1
	if uint32(fS) < uint32(kG) {
		goto ev
	}
	fT = fS
ew:
	Fn8635(m, bl+fS, kF, tQ, fT, 8, 72)
	a = m.M
	tR = *(*int32)(unsafe.Add(a, uint32(bl)+4))
	if tR != 1 {
		goto ex
	}
	tS = *(*int32)(unsafe.Add(a, uint32(bl)+8))
	tT = *(*int32)(unsafe.Add(a, uint32(bl)+12))
	Fn8633(m, tS, tT)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aK:
	kD = n + 32
	goto aI
aL:
	kB = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < kB {
		goto j
	}
	kC = kB + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = kC
	if kC != 0 {
		goto j
	}
	Fn2144(m, u)
	a = m.M
	goto j
ey:
	Fn8571(m, 8, 48)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ez:
	Fn8571(m, 8, 48)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
eA:
	Fn8594(m, 19765812, 145, 19619776)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
eB:
	zn = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = zn
	zo = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = zo
	zp = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = zp
	zq = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = zq
	zr = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(l0))) = zr
	goto aL
eC:
	Fn8672(m, 19631636, 43, 19580396)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
eD:
	Fn8570(m, dz)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
eE:
	Fn8571(m, 8, 48)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
eF:
	Fn8570(m, ds)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dE:
	tw = *(*int32)(unsafe.Add(a, uint32(b)+188))
	kk = *(*int32)(unsafe.Add(a, uint32(b)+192))
	cE = *(*int32)(unsafe.Add(a, uint32(b)+196))
	tx = *(*int32)(unsafe.Add(a, uint32(b)+12))
	dG = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if uint32(cE) <= uint32(tx-dG) {
		goto eG
	}
	dH = b + 12
	ty = m.G0
	bj = ty - 16
	m.G0 = bj
	fH = cE + dG
	if uint32(cE) <= uint32(fH) {
		goto eH
	}
	kl = 0
	Fn8633(m, kl, kl)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dD:
	tn = *(*int32)(unsafe.Add(a, uint32(b)+188))
	fE = *(*int32)(unsafe.Add(a, uint32(b)+268))
	to = *(*int32)(unsafe.Add(a, uint32(b)+260))
	if fE != to {
		goto aM
	}
	dF = b + 260
	tp = m.G0
	bi = tp - 16
	m.G0 = bi
	fF = 4
	kh = *(*int32)(unsafe.Add(a, uint32(dF)))
	tq = *(*int32)(unsafe.Add(a, uint32(dF)+4))
	ki = kh << 1
	if uint32(fF) < uint32(ki) {
		goto eI
	}
	fG = fF
eJ:
	kj = 4
	Fn11412(m, bi+fF, kh, tq, fG, kj, kj)
	a = m.M
	tr = *(*int32)(unsafe.Add(a, uint32(bi)+4))
	if tr != 1 {
		goto eK
	}
	ts = *(*int32)(unsafe.Add(a, uint32(bi)+8))
	tt = *(*int32)(unsafe.Add(a, uint32(bi)+12))
	Fn8633(m, ts, tt)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dC:
	ta = 0
	tb = *(*int32)(unsafe.Add(a, _consts[21]))
	if tb <= ta {
		goto eA
	}
	fA = *(*int32)(unsafe.Add(a, uint32(n)+56))
	ka = *(*int32)(unsafe.Add(a, uint32(fA)))
	if 1073741823 < ka {
		goto eL
	}
	*(*int32)(unsafe.Add(a, uint32(fA))) = ka + 1
eL:
	tc = *(*int32)(unsafe.Add(a, uint32(n)+64))
	td = *(*int32)(unsafe.Add(a, uint32(n)+60))
	kb = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < kb {
		goto eM
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = kb + 1
eM:
	cf = Fn12723(m, 48)
	a = m.M
	if cf == 0 {
		goto ez
	}
	*(*int32)(unsafe.Add(a, uint32(cf)+12)) = tc
	*(*int32)(unsafe.Add(a, uint32(cf)+8)) = td
	*(*int32)(unsafe.Add(a, uint32(cf)+4)) = fA
	*(*int32)(unsafe.Add(a, uint32(cf))) = 1
	te = 0
	zc = *(*int64)(unsafe.Add(a, _consts[70]))
	*(*int64)(unsafe.Add(a, uint32(k))) = zc
	zd = *(*int64)(unsafe.Add(a, _consts[71]))
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = zd
	ze = *(*int64)(unsafe.Add(a, _consts[72]))
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = ze
	zf = *(*int64)(unsafe.Add(a, _consts[73]))
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = zf
	zg = *(*int64)(unsafe.Add(a, _consts[74]))
	*(*int64)(unsafe.Add(a, uint32(k)+32)) = zg
	fB = *(*int32)(unsafe.Add(a, uint32(b)+20))
	tf = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if fB != tf {
		goto aN
	}
	dE = b + 12
	tg = m.G0
	bh = tg - 16
	m.G0 = bh
	fC = 4
	kc = *(*int32)(unsafe.Add(a, uint32(dE)))
	th = *(*int32)(unsafe.Add(a, uint32(dE)+4))
	kd = kc << 1
	if uint32(fC) < uint32(kd) {
		goto eN
	}
	fD = fC
eO:
	Fn8635(m, bh+fC, kc, th, fD, 8, 72)
	a = m.M
	ti = *(*int32)(unsafe.Add(a, uint32(bh)+4))
	if ti != 1 {
		goto eP
	}
	tj = *(*int32)(unsafe.Add(a, uint32(bh)+8))
	tk = *(*int32)(unsafe.Add(a, uint32(bh)+12))
	Fn8633(m, tj, tk)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dB:
	if bd == 0 {
		goto eQ
	}
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = u
	rX = *(*int32)(unsafe.Add(a, uint32(n)+68))
	Fn10267(m, b+184, rX+8, b+160, l3)
	a = m.M
	rY = *(*int32)(unsafe.Add(a, uint32(b)+184))
	switch rY + 1 {
	case 0:
		goto eR
	case 1:
		goto eS
	default:
		goto eB
	}
aO:
	j8 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < j8 {
		goto a
	}
	j9 = j8 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = j9
	if j9 != 0 {
		goto a
	}
	Fn2144(m, u)
	a = m.M
	goto a
eS:
	sX = *(*int32)(unsafe.Add(a, uint32(b)+188))
	jU = *(*int32)(unsafe.Add(a, uint32(b)+192))
	cD = *(*int32)(unsafe.Add(a, uint32(b)+196))
	sY = *(*int32)(unsafe.Add(a, uint32(b)+12))
	dB = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if uint32(cD) <= uint32(sY-dB) {
		goto eT
	}
	dC = b + 12
	sZ = m.G0
	bg = sZ - 16
	m.G0 = bg
	ft = cD + dB
	if uint32(cD) <= uint32(ft) {
		goto eU
	}
	jV = 0
	Fn8633(m, jV, jV)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
eR:
	dx = *(*int32)(unsafe.Add(a, uint32(n)+72))
	if dx == 0 {
		goto eC
	}
	cc = *(*int32)(unsafe.Add(a, uint32(b)+188))
	fs = *(*int32)(unsafe.Add(a, uint32(r+4)))
	sG = int32(*(*uint8)(unsafe.Add(a, uint32(fs+87))))
	if sG&32 != 0 {
		goto eV
	}
	if fs == 20193232 {
		goto eW
	}
	sH = Fn2627(m, fs, 20193232)
	a = m.M
	if sH == 0 {
		goto eX
	}
eW:
	sI = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4116(m, sI, 16792923)
	a = m.M
	dy = -1
aP:
	if -1 < dy {
		goto eY
	}
	sK = 0
	sL = *(*int32)(unsafe.Add(a, _consts[25]))
	jM = sL + 88
	dz = *(*int32)(unsafe.Add(a, uint32(jM)))
	*(*int32)(unsafe.Add(a, uint32(jM))) = sK
	if dz == 0 {
		goto eZ
	}
	sM = *(*int32)(unsafe.Add(a, uint32(dz)+4))
	sN = *(*int32)(unsafe.Add(a, _consts[23]))
	if sN == 2 {
		goto e0
	}
	sO = 0
	sP = m.G0
	cd = sP - 16
	m.G0 = cd
	jN = *(*int32)(unsafe.Add(a, _consts[21]))
	*(*int32)(unsafe.Add(a, _consts[21])) = sO
	jO = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cd)+12)) = jO
	*(*int32)(unsafe.Add(a, uint32(cd)+8)) = jN
	*(*int32)(unsafe.Add(a, uint32(cd)+4)) = b + 527
	sQ = *(*int32)(unsafe.Add(a, _consts[23]))
	if sQ != 2 {
		goto e1
	}
	Fn4273(m, jO)
	a = m.M
	sR = 0
	*(*int32)(unsafe.Add(a, _consts[21])) = jN
	sS = int32(*(*uint8)(unsafe.Add(a, _consts[22])))
	if sS == sR {
		goto aQ
	}
	Fn8563(m)
	a = m.M
aQ:
	m.G0 = cd + 16
e0:
	sT = *(*int32)(unsafe.Add(a, _consts[24]))
	if sM == sT {
		goto eD
	}
	jP = 0
	sU = m.G0
	jQ = 48
	z = sU - jQ
	m.G0 = z
	*(*int32)(unsafe.Add(a, uint32(z)+32)) = dz
	*(*int64)(unsafe.Add(a, uint32(z)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(z)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(z)+8)) = uint8(jP)
	*(*uint8)(unsafe.Add(a, uint32(z)+36)) = uint8(jP)
	sV = 1
	*(*uint8)(unsafe.Add(a, uint32(z)+47)) = uint8(sV)
	Fn11411(m, z+36, z+47)
	a = m.M
	yW = *(*int64)(unsafe.Add(a, uint32(z)+32))
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = yW
	yX = *(*int64)(unsafe.Add(a, uint32(z)+24))
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = yX
	yY = *(*int64)(unsafe.Add(a, uint32(z)+16))
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = yY
	yZ = *(*int64)(unsafe.Add(a, uint32(z)+8))
	*(*int64)(unsafe.Add(a, uint32(k))) = yZ
	m.G0 = z + jQ
	y0 = *(*int64)(unsafe.Add(a, uint32(k)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = y0
	y1 = *(*int64)(unsafe.Add(a, uint32(k)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = y1
	y2 = *(*int64)(unsafe.Add(a, uint32(k)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = y2
	y3 = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = y3
e2:
	y4 = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = y4
	y5 = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = y5
	y6 = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = y6
	y7 = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = y7
eY:
	jS = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < jS {
		goto aR
	}
	jT = jS + -1
	*(*int32)(unsafe.Add(a, uint32(cc))) = jT
	if jT != 0 {
		goto aR
	}
	Fn2144(m, cc)
	a = m.M
aR:
	if 0 <= dy {
		goto aO
	}
	ps = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = ps
	pt = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = pt
	pu = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = pu
	pv = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = pv
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+452)) = pv
	y8 = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = y8
	*(*int64)(unsafe.Add(a, uint32(b)+460)) = pu
	y9 = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = y9
	*(*int64)(unsafe.Add(a, uint32(b)+468)) = pt
	za = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = za
	*(*int64)(unsafe.Add(a, uint32(b)+476)) = ps
	zb = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = zb
	sW = *(*int32)(unsafe.Add(a, uint32(b)+480))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = sW
	goto aL
eQ:
	rZ = *(*int32)(unsafe.Add(a, uint32(n)+68))
	r0 = *(*int32)(unsafe.Add(a, uint32(n)+60))
	r1 = *(*int32)(unsafe.Add(a, uint32(n)+64))
	Fn10341(m, b+448, rZ+8, r0, r1, l3)
	a = m.M
	af = *(*int32)(unsafe.Add(a, uint32(b)+452))
	jp = *(*int32)(unsafe.Add(a, uint32(b)+448))
	if jp != -1 {
		yh = *(*int64)(unsafe.Add(a, uint32(b)+480))
		*(*int64)(unsafe.Add(a, uint32(l0)+32)) = yh
		yi = *(*int64)(unsafe.Add(a, uint32(b)+472))
		*(*int64)(unsafe.Add(a, uint32(l0)+24)) = yi
		yj = *(*int64)(unsafe.Add(a, uint32(b)+464))
		*(*int64)(unsafe.Add(a, uint32(l0)+16)) = yj
		yk = *(*int64)(unsafe.Add(a, uint32(b)+456))
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = yk
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = af
		*(*int32)(unsafe.Add(a, uint32(l0))) = jp
		goto j
	}
	if af == 0 {
		goto e3
	}
	dq = *(*int32)(unsafe.Add(a, uint32(n)+72))
	if dq == 0 {
		goto e4
	}
	fl = *(*int32)(unsafe.Add(a, uint32(r+4)))
	r2 = int32(*(*uint8)(unsafe.Add(a, uint32(fl+87))))
	if r2&32 != 0 {
		goto e5
	}
	if fl == 20193232 {
		goto e6
	}
	r3 = Fn2627(m, fl, 20193232)
	a = m.M
	if r3 == 0 {
		goto e7
	}
e6:
	r4 = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4116(m, r4, 16792923)
	a = m.M
	dr = -1
aS:
	if -1 < dr {
		goto aT
	}
	r6 = 0
	r7 = *(*int32)(unsafe.Add(a, _consts[25]))
	js = r7 + 88
	ds = *(*int32)(unsafe.Add(a, uint32(js)))
	*(*int32)(unsafe.Add(a, uint32(js))) = r6
	if ds == 0 {
		goto e8
	}
	r8 = *(*int32)(unsafe.Add(a, uint32(ds)+4))
	r9 = *(*int32)(unsafe.Add(a, _consts[23]))
	if r9 == 2 {
		goto e9
	}
	sa = 0
	sb = m.G0
	ca = sb - 16
	m.G0 = ca
	jt = *(*int32)(unsafe.Add(a, _consts[21]))
	*(*int32)(unsafe.Add(a, _consts[21])) = sa
	ju = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ca)+12)) = ju
	*(*int32)(unsafe.Add(a, uint32(ca)+8)) = jt
	*(*int32)(unsafe.Add(a, uint32(ca)+4)) = b + 527
	sc = *(*int32)(unsafe.Add(a, _consts[23]))
	if sc != 2 {
		goto fa
	}
	Fn4273(m, ju)
	a = m.M
	sd = 0
	*(*int32)(unsafe.Add(a, _consts[21])) = jt
	se = int32(*(*uint8)(unsafe.Add(a, _consts[22])))
	if se == sd {
		goto aU
	}
	Fn8563(m)
	a = m.M
aU:
	m.G0 = ca + 16
e9:
	sf = *(*int32)(unsafe.Add(a, _consts[24]))
	if r8 == sf {
		goto eF
	}
	jv = 0
	sg = m.G0
	jw = 48
	y = sg - jw
	m.G0 = y
	*(*int32)(unsafe.Add(a, uint32(y)+32)) = ds
	*(*int64)(unsafe.Add(a, uint32(y)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(y)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(y)+8)) = uint8(jv)
	*(*uint8)(unsafe.Add(a, uint32(y)+36)) = uint8(jv)
	sh = 1
	*(*uint8)(unsafe.Add(a, uint32(y)+47)) = uint8(sh)
	Fn11411(m, y+36, y+47)
	a = m.M
	yl = *(*int64)(unsafe.Add(a, uint32(y)+32))
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = yl
	ym = *(*int64)(unsafe.Add(a, uint32(y)+24))
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = ym
	yn = *(*int64)(unsafe.Add(a, uint32(y)+16))
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = yn
	yo = *(*int64)(unsafe.Add(a, uint32(y)+8))
	*(*int64)(unsafe.Add(a, uint32(k))) = yo
	m.G0 = y + jw
	yp = *(*int64)(unsafe.Add(a, uint32(k)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = yp
	yq = *(*int64)(unsafe.Add(a, uint32(k)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = yq
	yr = *(*int64)(unsafe.Add(a, uint32(k)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = yr
	ys = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ys
aT:
	jy = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < jy {
		goto aV
	}
	jz = jy + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = jz
	if jz != 0 {
		goto aV
	}
	Fn2144(m, af)
	a = m.M
aV:
	if 0 <= dr {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	yt = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+452)) = yt
	yu = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = yu
	yv = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+460)) = yv
	yw = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = yw
	yx = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+468)) = yx
	yy = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = yy
	yz = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+476)) = yz
	yA = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = yA
	si = *(*int32)(unsafe.Add(a, uint32(b)+480))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = si
	goto j
e3:
	sr = *(*int32)(unsafe.Add(a, uint32(n)))
	if sr == 2 {
		goto fb
	}
	ss = int32(*(*uint8)(unsafe.Add(a, uint32(n)+76)))
	if ss != 0 {
		goto fc
	}
	st = 0
	yB = *(*int64)(unsafe.Add(a, _consts[75]))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = yB
	yC = *(*int64)(unsafe.Add(a, _consts[76]))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = yC
	yD = *(*int64)(unsafe.Add(a, _consts[77]))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = yD
	yE = *(*int64)(unsafe.Add(a, _consts[78]))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = yE
	yF = *(*int64)(unsafe.Add(a, _consts[79]))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = yF
fd:
	if base.B2i32(uint32(ib) < uint32(ct))&id == 0 {
		goto aK
	}
	jH = *(*int32)(unsafe.Add(a, uint32(n)+28))
	if uint32(jH) < 2 {
		goto fe
	}
	sE = *(*int32)(unsafe.Add(a, uint32(n)+4))
	sF = *(*int32)(unsafe.Add(a, uint32(n)+8))
	jI = sF
	jJ = sE
ff:
	if jJ == 0 {
		goto aK
	}
	kD = jI
	goto aI
e4:
	fm = *(*int32)(unsafe.Add(a, uint32(b)+268))
	sj = *(*int32)(unsafe.Add(a, uint32(b)+260))
	if fm != sj {
		goto aW
	}
	du = b + 260
	sk = m.G0
	be = sk - 16
	m.G0 = be
	fn = 4
	jA = *(*int32)(unsafe.Add(a, uint32(du)))
	sl = *(*int32)(unsafe.Add(a, uint32(du)+4))
	jB = jA << 1
	if uint32(fn) < uint32(jB) {
		goto fg
	}
	fo = fn
fh:
	jC = 4
	Fn11412(m, be+fn, jA, sl, fo, jC, jC)
	a = m.M
	sm = *(*int32)(unsafe.Add(a, uint32(be)+4))
	if sm != 1 {
		goto fi
	}
	sn = *(*int32)(unsafe.Add(a, uint32(be)+8))
	so = *(*int32)(unsafe.Add(a, uint32(be)+12))
	Fn8633(m, sn, so)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e5:
	jq = *(*int32)(unsafe.Add(a, uint32(dq)))
	if 1073741823 < jq {
		goto fj
	}
	*(*int32)(unsafe.Add(a, uint32(dq))) = jq + 1
fj:
	jr = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < jr {
		goto fk
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = jr + 1
fk:
	r5 = Fn1792(m, r, dq, af)
	a = m.M
	dr = r5
	goto aS
e7:
	Fn4147(m, 16960634, 2799)
	a = m.M
	dr = -1
	goto aS
e8:
	cb = b + 344
	dt = Fn12722(m, 8)
	a = m.M
	if dt != 0 {
		goto fl
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
fa:
	Fn11406(m, ca+4)
	a = m.M
	goto aU
fl:
	*(*int32)(unsafe.Add(a, uint32(dt)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(dt))) = 19765396
	jx = 0
	*(*uint8)(unsafe.Add(a, uint32(cb)+28)) = uint8(jx)
	*(*int32)(unsafe.Add(a, uint32(cb)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(cb)+20)) = dt
	*(*int32)(unsafe.Add(a, uint32(cb)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(cb)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(cb))) = uint8(jx)
	goto aT
aW:
	sq = *(*int32)(unsafe.Add(a, uint32(b)+264))
	*(*int32)(unsafe.Add(a, uint32(sq+fm<<2))) = af
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = fm + 1
	goto a
fg:
	fo = jB
	goto fh
fi:
	sp = *(*int32)(unsafe.Add(a, uint32(be)+8))
	*(*int32)(unsafe.Add(a, uint32(du))) = fo
	*(*int32)(unsafe.Add(a, uint32(du)+4)) = sp
	m.G0 = be + 16
	goto aW
fc:
	sD = 0
	yR = *(*int64)(unsafe.Add(a, _consts[80]))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = yR
	yS = *(*int64)(unsafe.Add(a, _consts[81]))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = yS
	yT = *(*int64)(unsafe.Add(a, _consts[82]))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = yT
	yU = *(*int64)(unsafe.Add(a, _consts[83]))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = yU
	yV = *(*int64)(unsafe.Add(a, _consts[84]))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = yV
	goto fd
fb:
	jD = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < jD {
		goto fm
	}
	*(*int32)(unsafe.Add(a, uint32(bT))) = jD + 1
fm:
	dv = Fn12723(m, 48)
	a = m.M
	if dv == 0 {
		goto eE
	}
	*(*int64)(unsafe.Add(a, uint32(dv)+8)) = cl
	*(*int32)(unsafe.Add(a, uint32(dv))) = 2
	su = 0
	yG = *(*int64)(unsafe.Add(a, _consts[85]))
	*(*int64)(unsafe.Add(a, uint32(k))) = yG
	yH = *(*int64)(unsafe.Add(a, _consts[86]))
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = yH
	yI = *(*int64)(unsafe.Add(a, _consts[87]))
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = yI
	yJ = *(*int64)(unsafe.Add(a, _consts[88]))
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = yJ
	yK = *(*int64)(unsafe.Add(a, _consts[89]))
	*(*int64)(unsafe.Add(a, uint32(k)+32)) = yK
	fp = *(*int32)(unsafe.Add(a, uint32(b)+20))
	sv = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if fp != sv {
		goto aX
	}
	dw = b + 12
	sw = m.G0
	bf = sw - 16
	m.G0 = bf
	fq = 4
	jE = *(*int32)(unsafe.Add(a, uint32(dw)))
	sx = *(*int32)(unsafe.Add(a, uint32(dw)+4))
	jF = jE << 1
	if uint32(fq) < uint32(jF) {
		goto fn
	}
	fr = fq
fo:
	Fn8635(m, bf+fq, jE, sx, fr, 8, 72)
	a = m.M
	sy = *(*int32)(unsafe.Add(a, uint32(bf)+4))
	if sy != 1 {
		goto fp
	}
	sz = *(*int32)(unsafe.Add(a, uint32(bf)+8))
	sA = *(*int32)(unsafe.Add(a, uint32(bf)+12))
	Fn8633(m, sz, sA)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aX:
	sC = *(*int32)(unsafe.Add(a, uint32(b)+16))
	K = sC + fp*72
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = bT
	*(*int32)(unsafe.Add(a, uint32(K))) = -1
	yL = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(K)+8)) = yL
	jG = 1
	*(*int32)(unsafe.Add(a, uint32(K)+64)) = jG
	*(*int32)(unsafe.Add(a, uint32(K)+60)) = dv
	*(*int32)(unsafe.Add(a, uint32(K)+56)) = 3
	yM = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(K)+16)) = yM
	yN = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(K)+24)) = yN
	yO = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(K)+32)) = yO
	yP = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(K)+40)) = yP
	yQ = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(K)+48)) = yQ
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = fp + jG
	goto a
fn:
	fr = jF
	goto fo
fp:
	sB = *(*int32)(unsafe.Add(a, uint32(bf)+8))
	*(*int32)(unsafe.Add(a, uint32(dw))) = fr
	*(*int32)(unsafe.Add(a, uint32(dw)+4)) = sB
	m.G0 = bf + 16
	goto aX
fe:
	jI = n + 4
	jJ = jH
	goto ff
eV:
	jK = *(*int32)(unsafe.Add(a, uint32(dx)))
	if 1073741823 < jK {
		goto fq
	}
	*(*int32)(unsafe.Add(a, uint32(dx))) = jK + 1
fq:
	jL = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < jL {
		goto fr
	}
	*(*int32)(unsafe.Add(a, uint32(cc))) = jL + 1
fr:
	sJ = Fn1792(m, r, dx, cc)
	a = m.M
	dy = sJ
	goto aP
eX:
	Fn4147(m, 16960634, 2799)
	a = m.M
	dy = -1
	goto aP
eZ:
	ce = b + 376
	dA = Fn12722(m, 8)
	a = m.M
	if dA != 0 {
		goto fs
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e1:
	Fn11406(m, cd+4)
	a = m.M
	goto aQ
fs:
	*(*int32)(unsafe.Add(a, uint32(dA)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(dA))) = 19765396
	jR = 0
	*(*uint8)(unsafe.Add(a, uint32(ce)+28)) = uint8(jR)
	*(*int32)(unsafe.Add(a, uint32(ce)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(ce)+20)) = dA
	*(*int32)(unsafe.Add(a, uint32(ce)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(ce)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(ce))) = uint8(jR)
	goto e2
aY:
	if sX != 0 {
		Fn12726(m, jU)
		a = m.M
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j7
	goto aO
aZ:
	jZ = 72
	fy = jY + fx*jZ
	fz = jU
	j0 = fx
	j1 = cD * jZ
ft:
	j2 = b + 448
	dD = 72
	base.MemoryCopy(m, j2, fz, dD)
	j3 = b + 376
	j4 = 1
	s8 = *(*int32)(unsafe.Add(a, uint32(n)+60))
	s9 = *(*int32)(unsafe.Add(a, uint32(n)+64))
	Fn10339(m, j3, bd, j2, id&j4, s8, s9)
	a = m.M
	base.MemoryCopy(m, fy, j3, dD)
	j5 = j0 + j4
	j6 = j1 + -72
	if j6 != 0 {
		fy = fy + dD
		fz = fz + dD
		j0 = j5
		j1 = j6
		goto ft
	}
	j7 = j5
	goto aY
eT:
	if cD == 0 {
		j7 = dB
		goto aY
	}
	s7 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	jY = s7
	fx = dB
	goto aZ
fu:
	s5 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	s6 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	jY = s5
	fx = s6
	goto aZ
eU:
	fu = 4
	jW = *(*int32)(unsafe.Add(a, uint32(dC)))
	s0 = *(*int32)(unsafe.Add(a, uint32(dC)+4))
	jX = jW << 1
	if uint32(ft) < uint32(jX) {
		goto fv
	}
	fv = ft
fw:
	if uint32(fv) < uint32(fu) {
		goto fx
	}
	fw = fv
fy:
	Fn8635(m, bg+fu, jW, s0, fw, 8, 72)
	a = m.M
	s1 = *(*int32)(unsafe.Add(a, uint32(bg)+4))
	if s1 != 1 {
		goto fz
	}
	s2 = *(*int32)(unsafe.Add(a, uint32(bg)+8))
	s3 = *(*int32)(unsafe.Add(a, uint32(bg)+12))
	Fn8633(m, s2, s3)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
fv:
	fv = jX
	goto fw
fx:
	fw = fu
	goto fy
fz:
	s4 = *(*int32)(unsafe.Add(a, uint32(bg)+8))
	*(*int32)(unsafe.Add(a, uint32(dC))) = fw
	*(*int32)(unsafe.Add(a, uint32(dC)+4)) = s4
	m.G0 = bg + 16
	goto fu
aN:
	tm = *(*int32)(unsafe.Add(a, uint32(b)+16))
	L = tm + fB*72
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(L))) = -1
	zh = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(L)+8)) = zh
	ke = 1
	*(*int32)(unsafe.Add(a, uint32(L)+64)) = ke
	*(*int32)(unsafe.Add(a, uint32(L)+60)) = cf
	*(*int32)(unsafe.Add(a, uint32(L)+56)) = 3
	zi = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(L)+16)) = zi
	zj = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(L)+24)) = zj
	zk = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(L)+32)) = zk
	zl = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(L)+40)) = zl
	zm = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(L)+48)) = zm
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = fB + ke
	kf = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < kf {
		goto a
	}
	kg = kf + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = kg
	if kg != 0 {
		goto a
	}
	Fn2144(m, u)
	a = m.M
	goto a
eN:
	fD = kd
	goto eO
eP:
	tl = *(*int32)(unsafe.Add(a, uint32(bh)+8))
	*(*int32)(unsafe.Add(a, uint32(dE))) = fD
	*(*int32)(unsafe.Add(a, uint32(dE)+4)) = tl
	m.G0 = bh + 16
	goto aN
aM:
	tv = *(*int32)(unsafe.Add(a, uint32(b)+264))
	*(*int32)(unsafe.Add(a, uint32(tv+fE<<2))) = tn
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = fE + 1
	goto a
eI:
	fG = ki
	goto eJ
eK:
	tu = *(*int32)(unsafe.Add(a, uint32(bi)+8))
	*(*int32)(unsafe.Add(a, uint32(dF))) = fG
	*(*int32)(unsafe.Add(a, uint32(dF)+4)) = tu
	m.G0 = bi + 16
	goto aM
a0:
	if tw != 0 {
		Fn12726(m, kk)
		a = m.M
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = kA
	goto a
a1:
	kp = 72
	fM = kk
	fN = ko + fL*kp
	kq = fL
	kr = cE * kp
fA:
	base.MemoryCopy(m, b+448, fM, int32(72))
	ks = *(*int32)(unsafe.Add(a, uint32(b)+504))
	if ks == -1 {
		goto fB
	}
	fO = *(*int32)(unsafe.Add(a, uint32(b)+512))
	if fO != ks {
		goto a2
	}
	tH = m.G0
	bk = tH - 16
	m.G0 = bk
	fP = 4
	kt = *(*int32)(unsafe.Add(a, uint32(c1)))
	tI = *(*int32)(unsafe.Add(a, uint32(c1)+4))
	ku = kt << 1
	if uint32(fP) < uint32(ku) {
		goto fC
	}
	fQ = fP
fD:
	Fn8635(m, bk+fP, kt, tI, fQ, 8, 16)
	a = m.M
	tJ = *(*int32)(unsafe.Add(a, uint32(bk)+4))
	if tJ != 1 {
		goto fE
	}
	tK = *(*int32)(unsafe.Add(a, uint32(bk)+8))
	tL = *(*int32)(unsafe.Add(a, uint32(bk)+12))
	Fn8633(m, tK, tL)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
eG:
	if cE == 0 {
		kA = dG
		goto a0
	}
	tG = *(*int32)(unsafe.Add(a, uint32(b)+16))
	ko = tG
	fL = dG
	goto a1
fF:
	tE = *(*int32)(unsafe.Add(a, uint32(b)+16))
	tF = *(*int32)(unsafe.Add(a, uint32(b)+20))
	ko = tE
	fL = tF
	goto a1
eH:
	fI = 4
	km = *(*int32)(unsafe.Add(a, uint32(dH)))
	tz = *(*int32)(unsafe.Add(a, uint32(dH)+4))
	kn = km << 1
	if uint32(fH) < uint32(kn) {
		goto fG
	}
	fJ = fH
fH:
	if uint32(fJ) < uint32(fI) {
		goto fI
	}
	fK = fJ
fJ:
	Fn8635(m, bj+fI, km, tz, fK, 8, 72)
	a = m.M
	tA = *(*int32)(unsafe.Add(a, uint32(bj)+4))
	if tA != 1 {
		goto fK
	}
	tB = *(*int32)(unsafe.Add(a, uint32(bj)+8))
	tC = *(*int32)(unsafe.Add(a, uint32(bj)+12))
	Fn8633(m, tB, tC)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
fG:
	fJ = kn
	goto fH
fI:
	fK = fI
	goto fJ
fK:
	tD = *(*int32)(unsafe.Add(a, uint32(bj)+8))
	*(*int32)(unsafe.Add(a, uint32(dH))) = fK
	*(*int32)(unsafe.Add(a, uint32(dH)+4)) = tD
	m.G0 = bj + 16
	goto fF
fL:
	kA = ky
	goto a0
a3:
	dJ = 72
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = kw
	kx = b + 376
	base.MemoryCopy(m, kx, b+448, dJ)
	base.MemoryCopy(m, fN, kx, dJ)
	ky = kq + 1
	kz = kr + -72
	if kz != 0 {
		fM = fM + dJ
		fN = fN + dJ
		kq = ky
		kr = kz
		goto fA
	}
	goto fL
fB:
	dI = Fn12723(m, 48)
	a = m.M
	if dI == 0 {
		goto ey
	}
	*(*int64)(unsafe.Add(a, uint32(dI)+8)) = cl
	*(*int32)(unsafe.Add(a, uint32(dI))) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = dI
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = 3
	kw = 1
	goto a3
a2:
	tN = *(*int32)(unsafe.Add(a, uint32(b)+508))
	kv = tN + fO<<4
	*(*int64)(unsafe.Add(a, uint32(kv)+8)) = cl
	*(*int32)(unsafe.Add(a, uint32(kv))) = 2
	kw = fO + 1
	goto a3
fC:
	fQ = ku
	goto fD
fE:
	tM = *(*int32)(unsafe.Add(a, uint32(bk)+8))
	*(*int32)(unsafe.Add(a, uint32(c1))) = fQ
	*(*int32)(unsafe.Add(a, uint32(c1)+4)) = tM
	m.G0 = bk + 16
	goto a2
aJ:
	tV = *(*int32)(unsafe.Add(a, uint32(b)+16))
	S = tV + fR*72
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = bT
	*(*int32)(unsafe.Add(a, uint32(S))) = -1
	zC = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(S)+8)) = zC
	zD = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(S)+56)) = zD
	tW = *(*int32)(unsafe.Add(a, uint32(b)+152))
	*(*int32)(unsafe.Add(a, uint32(S)+64)) = tW
	zE = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(S)+16)) = zE
	zF = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(S)+24)) = zF
	zG = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(S)+32)) = zG
	zH = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(S)+40)) = zH
	zI = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(S)+48)) = zI
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = fR + 1
	goto a
ev:
	fT = kG
	goto ew
ex:
	tU = *(*int32)(unsafe.Add(a, uint32(bl)+8))
	*(*int32)(unsafe.Add(a, uint32(dK))) = fT
	*(*int32)(unsafe.Add(a, uint32(dK)+4)) = tU
	m.G0 = bl + 16
	goto aJ
dw:
	kM = bm - cG
	if uint32(bm) < uint32(kM) {
		goto fM
	}
	kN = kM
fN:
	if uint32(kN) <= uint32(cF+-1) {
		goto f
	}
	kO = cF + cG
	if uint32(bm) <= uint32(kO) {
		goto f
	}
	fW = cF + fV
	fX = kO
	goto dx
fM:
	kN = 0
	goto fN
a4:
	fV = fW + fY
	cF = 0
	cG = fX + fY
	goto dv
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k8
	goto a4
fO:
	Fn8571(m, 8, 48)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dz:
	t8 = *(*int32)(unsafe.Add(a, uint32(b)+188))
	kS = *(*int32)(unsafe.Add(a, uint32(b)+192))
	cH = *(*int32)(unsafe.Add(a, uint32(b)+196))
	t9 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	dO = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if uint32(cH) <= uint32(t9-dO) {
		goto fP
	}
	dP = b + 12
	ua = m.G0
	bo = ua - 16
	m.G0 = bo
	f2 = cH + dO
	if uint32(cH) <= uint32(f2) {
		goto fQ
	}
	kT = 0
	Fn8633(m, kT, kT)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dy:
	tZ = *(*int32)(unsafe.Add(a, uint32(b)+188))
	fZ = *(*int32)(unsafe.Add(a, uint32(b)+268))
	t0 = *(*int32)(unsafe.Add(a, uint32(b)+260))
	if fZ != t0 {
		goto a6
	}
	dN = b + 260
	t1 = m.G0
	bn = t1 - 16
	m.G0 = bn
	f0 = 4
	kP = *(*int32)(unsafe.Add(a, uint32(dN)))
	t2 = *(*int32)(unsafe.Add(a, uint32(dN)+4))
	kQ = kP << 1
	if uint32(f0) < uint32(kQ) {
		goto fR
	}
	f1 = f0
fS:
	kR = 4
	Fn11412(m, bn+f0, kP, t2, f1, kR, kR)
	a = m.M
	t3 = *(*int32)(unsafe.Add(a, uint32(bn)+4))
	if t3 != 1 {
		goto fT
	}
	t4 = *(*int32)(unsafe.Add(a, uint32(bn)+8))
	t5 = *(*int32)(unsafe.Add(a, uint32(bn)+12))
	Fn8633(m, t4, t5)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a6:
	t7 = *(*int32)(unsafe.Add(a, uint32(b)+264))
	*(*int32)(unsafe.Add(a, uint32(t7+fZ<<2))) = tZ
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = fZ + 1
	goto a4
fR:
	f1 = kQ
	goto fS
fT:
	t6 = *(*int32)(unsafe.Add(a, uint32(bn)+8))
	*(*int32)(unsafe.Add(a, uint32(dN))) = f1
	*(*int32)(unsafe.Add(a, uint32(dN)+4)) = t6
	m.G0 = bn + 16
	goto a6
a7:
	if t8 == 0 {
		goto a5
	}
	Fn12726(m, kS)
	a = m.M
	goto a5
a8:
	kX = 72
	pw = base.I64_extend_i32_u(fW)
	f7 = kW + f6*kX
	f8 = kS
	kY = f6
	kZ = cH * kX
fU:
	base.MemoryCopy(m, b+448, f8, int32(72))
	k0 = *(*int32)(unsafe.Add(a, uint32(b)+504))
	if k0 == -1 {
		goto fV
	}
	f9 = *(*int32)(unsafe.Add(a, uint32(b)+512))
	if f9 != k0 {
		goto a9
	}
	uj = m.G0
	bp = uj - 16
	m.G0 = bp
	ga = 4
	k1 = *(*int32)(unsafe.Add(a, uint32(dM)))
	uk = *(*int32)(unsafe.Add(a, uint32(dM)+4))
	k2 = k1 << 1
	if uint32(ga) < uint32(k2) {
		goto fW
	}
	gb = ga
fX:
	Fn8635(m, bp+ga, k1, uk, gb, 8, 16)
	a = m.M
	ul = *(*int32)(unsafe.Add(a, uint32(bp)+4))
	if ul != 1 {
		goto fY
	}
	um = *(*int32)(unsafe.Add(a, uint32(bp)+8))
	un = *(*int32)(unsafe.Add(a, uint32(bp)+12))
	Fn8633(m, um, un)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
fP:
	if cH == 0 {
		k8 = dO
		goto a7
	}
	ui = *(*int32)(unsafe.Add(a, uint32(b)+16))
	f6 = dO
	kW = ui
	goto a8
fZ:
	ug = *(*int32)(unsafe.Add(a, uint32(b)+16))
	uh = *(*int32)(unsafe.Add(a, uint32(b)+20))
	f6 = uh
	kW = ug
	goto a8
fQ:
	f3 = 4
	kU = *(*int32)(unsafe.Add(a, uint32(dP)))
	ub = *(*int32)(unsafe.Add(a, uint32(dP)+4))
	kV = kU << 1
	if uint32(f2) < uint32(kV) {
		goto f0
	}
	f4 = f2
f1:
	if uint32(f4) < uint32(f3) {
		goto f2
	}
	f5 = f4
f3:
	Fn8635(m, bo+f3, kU, ub, f5, 8, 72)
	a = m.M
	uc = *(*int32)(unsafe.Add(a, uint32(bo)+4))
	if uc != 1 {
		goto f4
	}
	ud = *(*int32)(unsafe.Add(a, uint32(bo)+8))
	ue = *(*int32)(unsafe.Add(a, uint32(bo)+12))
	Fn8633(m, ud, ue)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f0:
	f4 = kV
	goto f1
f2:
	f5 = f3
	goto f3
f4:
	uf = *(*int32)(unsafe.Add(a, uint32(bo)+8))
	*(*int32)(unsafe.Add(a, uint32(dP))) = f5
	*(*int32)(unsafe.Add(a, uint32(dP)+4)) = uf
	m.G0 = bo + 16
	goto fZ
f5:
	k8 = k6
	goto a7
ba:
	dR = 72
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = k4
	k5 = b + 376
	base.MemoryCopy(m, k5, b+448, dR)
	base.MemoryCopy(m, f7, k5, dR)
	k6 = kY + 1
	k7 = kZ + -72
	if k7 != 0 {
		f7 = f7 + dR
		f8 = f8 + dR
		kY = k6
		kZ = k7
		goto fU
	}
	goto f5
fV:
	dQ = Fn12723(m, 48)
	a = m.M
	if dQ == 0 {
		goto fO
	}
	*(*int64)(unsafe.Add(a, uint32(dQ)+8)) = pw
	*(*int32)(unsafe.Add(a, uint32(dQ))) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = dQ
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = 3
	k4 = 1
	goto ba
a9:
	up = *(*int32)(unsafe.Add(a, uint32(b)+508))
	k3 = up + f9<<4
	*(*int64)(unsafe.Add(a, uint32(k3)+8)) = pw
	*(*int32)(unsafe.Add(a, uint32(k3))) = 2
	k4 = f9 + 1
	goto ba
fW:
	gb = k2
	goto fX
fY:
	uo = *(*int32)(unsafe.Add(a, uint32(bp)+8))
	*(*int32)(unsafe.Add(a, uint32(dM))) = gb
	*(*int32)(unsafe.Add(a, uint32(dM)+4)) = uo
	m.G0 = bp + 16
	goto a9
an:
	Fn8571(m, 8, 48)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ao:
	ld = *(*int32)(unsafe.Add(a, uint32(b)+16))
	le = dT * 72
	N = ld + le
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = gd
	*(*int32)(unsafe.Add(a, uint32(N))) = -1
	zT = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(N)+8)) = zT
	lf = 1
	*(*int32)(unsafe.Add(a, uint32(N)+64)) = lf
	*(*int32)(unsafe.Add(a, uint32(N)+60)) = dS
	*(*int32)(unsafe.Add(a, uint32(N)+56)) = 3
	zU = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(N)+16)) = zU
	zV = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(N)+24)) = zV
	zW = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(N)+32)) = zW
	zX = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(N)+40)) = zX
	zY = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(N)+48)) = zY
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = dT + lf
	if uint32(bm) <= uint32(gc) {
		goto f
	}
	dV = dT + 2
	gg = gc
	lg = ld
	gh = cr + q + 20
	gi = le
f6:
	gj = *(*int32)(unsafe.Add(a, uint32(gh)))
	lh = *(*int32)(unsafe.Add(a, uint32(gj)))
	if 1073741823 < lh {
		goto f7
	}
	*(*int32)(unsafe.Add(a, uint32(gj))) = lh + 1
f7:
	dW = Fn12723(m, 48)
	a = m.M
	if dW == 0 {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(dW))) = 2
	*(*int64)(unsafe.Add(a, uint32(dW)+8)) = base.I64_extend_i32_u(gg)
	uy = 0
	zZ = *(*int64)(unsafe.Add(a, _consts[65]))
	*(*int64)(unsafe.Add(a, uint32(T))) = zZ
	z0 = *(*int64)(unsafe.Add(a, _consts[66]))
	*(*int64)(unsafe.Add(a, uint32(T)+8)) = z0
	z1 = *(*int64)(unsafe.Add(a, _consts[67]))
	*(*int64)(unsafe.Add(a, uint32(T)+16)) = z1
	z2 = *(*int64)(unsafe.Add(a, _consts[68]))
	*(*int64)(unsafe.Add(a, uint32(T)+24)) = z2
	z3 = *(*int64)(unsafe.Add(a, _consts[69]))
	*(*int64)(unsafe.Add(a, uint32(T)+32)) = z3
	uz = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if dV+-1 != uz {
		gm = lg
		goto bb
	}
	dX = b + 12
	uA = m.G0
	br = uA - 16
	m.G0 = br
	gk = 4
	li = *(*int32)(unsafe.Add(a, uint32(dX)))
	uB = *(*int32)(unsafe.Add(a, uint32(dX)+4))
	lj = li << 1
	if uint32(gk) < uint32(lj) {
		goto f8
	}
	gl = gk
f9:
	Fn8635(m, br+gk, li, uB, gl, 8, 72)
	a = m.M
	uC = *(*int32)(unsafe.Add(a, uint32(br)+4))
	if uC != 1 {
		goto ga
	}
	uD = *(*int32)(unsafe.Add(a, uint32(br)+8))
	uE = *(*int32)(unsafe.Add(a, uint32(br)+12))
	Fn8633(m, uD, uE)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
gb:
	goto ao
cW:
	gf = lc
	goto cX
cY:
	ux = *(*int32)(unsafe.Add(a, uint32(bq)+8))
	*(*int32)(unsafe.Add(a, uint32(dU))) = gf
	*(*int32)(unsafe.Add(a, uint32(dU)+4)) = ux
	m.G0 = bq + 16
	goto gb
bb:
	O = gm + gi
	*(*int32)(unsafe.Add(a, uint32(O+76))) = gj
	lk = 72
	*(*int32)(unsafe.Add(a, uint32(O+lk))) = -1
	z4 = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(O+80))) = z4
	z5 = *(*int64)(unsafe.Add(a, uint32(b)+488))
	z6 = *(*int64)(unsafe.Add(a, uint32(b)+480))
	z7 = *(*int64)(unsafe.Add(a, uint32(b)+472))
	z8 = *(*int64)(unsafe.Add(a, uint32(b)+464))
	z9 = *(*int64)(unsafe.Add(a, uint32(b)+456))
	gn = 1
	*(*int32)(unsafe.Add(a, uint32(O+136))) = gn
	*(*int32)(unsafe.Add(a, uint32(O+132))) = dW
	*(*int32)(unsafe.Add(a, uint32(O+128))) = 3
	*(*int64)(unsafe.Add(a, uint32(O+88))) = z9
	*(*int64)(unsafe.Add(a, uint32(O+96))) = z8
	*(*int64)(unsafe.Add(a, uint32(O+104))) = z7
	*(*int64)(unsafe.Add(a, uint32(O+112))) = z6
	*(*int64)(unsafe.Add(a, uint32(O+120))) = z5
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = dV
	ll = gg + gn
	if bm == ll {
		goto f
	}
	dV = dV + gn
	gg = ll
	lg = gm
	gh = gh + 4
	gi = gi + lk
	goto f6
gc:
	uG = *(*int32)(unsafe.Add(a, uint32(b)+16))
	gm = uG
	goto bb
f8:
	gl = lj
	goto f9
ga:
	uF = *(*int32)(unsafe.Add(a, uint32(br)+8))
	*(*int32)(unsafe.Add(a, uint32(dX))) = gl
	*(*int32)(unsafe.Add(a, uint32(dX)+4)) = uF
	m.G0 = br + 16
	goto gc
m:
	wv = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+24)))
	if wv == 0 {
		goto V
	}
	nD = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if nD == 0 {
		goto gd
	}
	Fn10267(m, c+376, nD+8, c+156, l3)
	a = m.M
	ww = *(*int32)(unsafe.Add(a, uint32(c)+376))
	switch ww + 1 {
	case 0:
		goto ge
	case 1:
		goto gf
	default:
	}
	Bw = *(*int64)(unsafe.Add(a, uint32(c)+408))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = Bw
	Bx = *(*int64)(unsafe.Add(a, uint32(c)+400))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = Bx
	By = *(*int64)(unsafe.Add(a, uint32(c)+392))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = By
	Bz = *(*int64)(unsafe.Add(a, uint32(c)+384))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = Bz
	BA = *(*int64)(unsafe.Add(a, uint32(c)+376))
	*(*int64)(unsafe.Add(a, uint32(l0))) = BA
	Z = c
	bF = A
	bG = B
	bH = C
	bI = v
	goto r
cC:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cz:
	lm = Fn4220(m, 20190240)
	a = m.M
	if lm != 0 {
		az = lm
		goto cA
	}
	Fn1777(m, 20193444)
	a = m.M
	H = 0
	goto cB
aj:
	wt = m.G0
	aD = wt - 32
	m.G0 = aD
	*(*int32)(unsafe.Add(a, uint32(aD)+16)) = 81
	*(*int32)(unsafe.Add(a, uint32(aD)+12)) = 19590536
	wu = 1
	*(*uint16)(unsafe.Add(a, uint32(aD)+28)) = uint16(wu)
	*(*int32)(unsafe.Add(a, uint32(aD)+24)) = 19590576
	*(*int32)(unsafe.Add(a, uint32(aD)+20)) = aD + 12
	Fn11145(m, aD+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
gg:
	goto aj
o:
	wr = *(*int32)(unsafe.Add(a, uint32(b)+168))
	nC = *(*int32)(unsafe.Add(a, uint32(b)+160))
	ws = *(*int32)(unsafe.Add(a, uint32(nC)+8))
	if wr == ws {
		lz = nC
		goto cE
	}
	goto gg
bc:
	Fn2144(m, p)
	a = m.M
	goto o
x:
	nA = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < nA {
		goto o
	}
	nB = nA + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = nB
	if nB != 0 {
		goto o
	}
	goto bc
b:
	ny = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ny {
		goto x
	}
	nz = ny + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = nz
	if nz != 0 {
		goto x
	}
	Fn2144(m, s)
	a = m.M
	goto x
bd:
	Fn2144(m, o)
	a = m.M
	goto b
W:
	if D == -2 {
		goto gh
	}
	if D < 1 {
		goto b
	}
	Fn12726(m, o)
	a = m.M
	goto b
be:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = no
	np = 72
	ei = b + np
	nq = *(*int32)(unsafe.Add(a, uint32(ei)+12))
	gL = *(*int32)(unsafe.Add(a, uint32(ei)+4))
	wk = base.I32_div_u_s(nq-gL, np)
	if nq == gL {
		goto gi
	}
	bB = gL
	nr = wk
gj:
	Fn9357(m, bB+16)
	a = m.M
	ns = bB + 56
	wl = *(*int32)(unsafe.Add(a, uint32(ns)))
	if wl == -1 {
		goto gk
	}
	Fn9358(m, ns)
	a = m.M
gk:
	wm = *(*int32)(unsafe.Add(a, uint32(bB)))
	if wm != -1 {
		goto gl
	}
	ej = *(*int32)(unsafe.Add(a, uint32(bB+4)))
	wn = 0
	wo = *(*int32)(unsafe.Add(a, _consts[21]))
	if wn < wo {
		goto gm
	}
	Fn8601(m, ej)
	a = m.M
y:
	nv = nr + -1
	if nv != 0 {
		bB = bB + 72
		nr = nv
		goto gj
	}
gi:
	wp = *(*int32)(unsafe.Add(a, uint32(ei)+8))
	if wp == 0 {
		goto gn
	}
	wq = *(*int32)(unsafe.Add(a, uint32(ei)))
	Fn12725(m, wq)
	a = m.M
gn:
	goto W
gp:
	no = E + 72
	goto be
cF:
	wi = m.G0
	aC = wi - 32
	m.G0 = aC
	*(*int32)(unsafe.Add(a, uint32(aC)+16)) = 81
	*(*int32)(unsafe.Add(a, uint32(aC)+12)) = 19590479
	wj = 1
	*(*uint16)(unsafe.Add(a, uint32(aC)+28)) = uint16(wj)
	*(*int32)(unsafe.Add(a, uint32(aC)+24)) = 19590520
	*(*int32)(unsafe.Add(a, uint32(aC)+20)) = aC + 12
	Fn11145(m, aC+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cK:
	mU = *(*int32)(unsafe.Add(a, uint32(b)+284))
	ed = *(*int32)(unsafe.Add(a, uint32(b)+280))
	vY = *(*int32)(unsafe.Add(a, uint32(b)+276))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = vY
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ed
	mV = mU * 72
	mW = ed + mV
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = mW
	if mU == 0 {
		gI = ed
		goto X
	}
	F = ed
	mX = mV
gq:
	mY = *(*int32)(unsafe.Add(a, uint32(F+56)))
	if mY == -2 {
		goto gr
	}
	AX = *(*int64)(unsafe.Add(a, uint32(F+60)))
	*(*int64)(unsafe.Add(a, uint32(lx))) = AX
	vZ = *(*int32)(unsafe.Add(a, uint32(F+68)))
	*(*int32)(unsafe.Add(a, uint32(lx)+8)) = vZ
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = mY
	AY = *(*int64)(unsafe.Add(a, uint32(F)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = AY
	AZ = *(*int64)(unsafe.Add(a, uint32(F)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = AZ
	A0 = *(*int64)(unsafe.Add(a, uint32(F)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = A0
	A1 = *(*int64)(unsafe.Add(a, uint32(F)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = A1
	A2 = *(*int64)(unsafe.Add(a, uint32(F)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = A2
	A3 = *(*int64)(unsafe.Add(a, uint32(F)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = A3
	A4 = *(*int64)(unsafe.Add(a, uint32(F)))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = A4
	mZ = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < mZ {
		goto gs
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = mZ + 1
gs:
	aB = b + 184
	v0 = m.G0
	by = v0 - 16
	m.G0 = by
	Fn9690(m, by, p)
	a = m.M
	m0 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < m0 {
		goto bf
	}
	m1 = m0 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = m1
	if m1 != 0 {
		goto bf
	}
	Fn2144(m, p)
	a = m.M
bf:
	m2 = *(*int32)(unsafe.Add(a, uint32(aB)+56))
	if m2 == -1 {
		goto gt
	}
	gD = *(*int32)(unsafe.Add(a, uint32(aB)+64))
	if gD != m2 {
		goto gu
	}
	Fn10260(m, b+240)
	a = m.M
gu:
	*(*int32)(unsafe.Add(a, uint32(aB)+64)) = gD + 1
	v1 = *(*int32)(unsafe.Add(a, uint32(aB)+60))
	m3 = v1 + gD<<4
	A5 = *(*int64)(unsafe.Add(a, uint32(by)))
	*(*int64)(unsafe.Add(a, uint32(m3))) = A5
	A6 = *(*int64)(unsafe.Add(a, uint32(by)+8))
	*(*int64)(unsafe.Add(a, uint32(m3)+8)) = A6
gv:
	base.MemoryCopy(m, b+448, aB, int32(72))
	m.G0 = by + 16
	Fn9357(m, cg)
	a = m.M
	v2 = 0
	A9 = *(*int64)(unsafe.Add(a, _consts[90]))
	*(*int64)(unsafe.Add(a, uint32(cg)+32)) = A9
	Ba = *(*int64)(unsafe.Add(a, _consts[91]))
	*(*int64)(unsafe.Add(a, uint32(cg)+24)) = Ba
	Bb = *(*int64)(unsafe.Add(a, _consts[92]))
	*(*int64)(unsafe.Add(a, uint32(cg)+16)) = Bb
	Bc = *(*int64)(unsafe.Add(a, _consts[93]))
	*(*int64)(unsafe.Add(a, uint32(cg)+8)) = Bc
	Bd = *(*int64)(unsafe.Add(a, _consts[94]))
	*(*int64)(unsafe.Add(a, uint32(cg))) = Bd
	base.MemoryCopy(m, b+376, b+448, int32(72))
	gE = *(*int32)(unsafe.Add(a, uint32(b)+20))
	v3 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if gE != v3 {
		goto bg
	}
	ef = b + 12
	v4 = m.G0
	bz = v4 - 16
	m.G0 = bz
	gF = 4
	m4 = *(*int32)(unsafe.Add(a, uint32(ef)))
	v5 = *(*int32)(unsafe.Add(a, uint32(ef)+4))
	m5 = m4 << 1
	if uint32(gF) < uint32(m5) {
		goto gw
	}
	gG = gF
gx:
	Fn8635(m, bz+gF, m4, v5, gG, 8, 72)
	a = m.M
	v6 = *(*int32)(unsafe.Add(a, uint32(bz)+4))
	if v6 != 1 {
		goto gy
	}
	v7 = *(*int32)(unsafe.Add(a, uint32(bz)+8))
	v8 = *(*int32)(unsafe.Add(a, uint32(bz)+12))
	Fn8633(m, v7, v8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cJ:
	o = *(*int32)(unsafe.Add(a, uint32(b)+280))
	ag = *(*int32)(unsafe.Add(a, uint32(b)+284))
	D = *(*int32)(unsafe.Add(a, uint32(b)+276))
	uU = base.B2i32(D != -2)
	if D != -2 {
		lI = o
		lJ = ag
		goto bh
	}
	Fn9641(m, b+448, o)
	a = m.M
	lF = *(*int32)(unsafe.Add(a, uint32(b)+456))
	lG = *(*int32)(unsafe.Add(a, uint32(b)+452))
	lH = *(*int32)(unsafe.Add(a, uint32(b)+448))
	if lH == -1 {
		lI = lG
		lJ = lF
		goto bh
	}
	Aa = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = Aa
	Ab = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = Ab
	Ac = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = Ac
	uV = *(*int32)(unsafe.Add(a, uint32(b)+460))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = uV
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = lF
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = lG
	*(*int32)(unsafe.Add(a, uint32(l0))) = lH
	cL = -2
Y:
	if cL == -2 {
		goto gz
	}
	if 4294967293 < uint32(cL+-1) {
		goto z
	}
	Fn12725(m, o)
	a = m.M
gA:
	goto cL
cG:
	gr = *(*int32)(unsafe.Add(a, uint32(b)+160))
	lD = *(*int32)(unsafe.Add(a, uint32(gr)))
	if 1073741823 < lD {
		c = b
		A = q
		B = l
		C = r
		v = H
		goto m
	}
	lE = lD + -1
	*(*int32)(unsafe.Add(a, uint32(gr))) = lE
	if lE != 0 {
		c = b
		A = q
		B = l
		C = r
		v = H
		goto m
	}
	Fn2144(m, gr)
	a = m.M
	c = b
	A = q
	B = l
	C = r
	v = H
	goto m
bh:
	uW = Fn10344(m, b+24, lI, lJ)
	a = m.M
	if uW != 0 {
		goto Z
	}
	if uO&ly == 0 {
		goto gB
	}
	if D != -2 {
		goto gC
	}
	lK = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741824 <= lK {
		bs = o
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = lK + 1
	bs = o
aa:
	lW = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < lW {
		goto gD
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = lW + 1
gD:
	cI = b + 448
	u7 = m.G0
	ch = u7 - 48
	m.G0 = ch
	u8 = Fn1807(m, H, bs, s)
	a = m.M
	if -1 < u8 {
		px = 0
		goto gE
	}
	d1 = Fn4125(m)
	a = m.M
	if d1 == 0 {
		goto gF
	}
	u9 = *(*int32)(unsafe.Add(a, uint32(d1)+4))
	va = *(*int32)(unsafe.Add(a, _consts[23]))
	if va == 2 {
		goto gG
	}
	Fn8564(m, ch+47)
	a = m.M
gG:
	vb = *(*int32)(unsafe.Add(a, _consts[24]))
	if u9 == vb {
		goto gH
	}
	Fn8565(m, ch+8, d1)
	a = m.M
gI:
	d2 = ch + 8
	Ad = *(*int64)(unsafe.Add(a, uint32(d2)+24))
	*(*int64)(unsafe.Add(a, uint32(cI)+32)) = Ad
	Ae = *(*int64)(unsafe.Add(a, uint32(d2)+16))
	*(*int64)(unsafe.Add(a, uint32(cI)+24)) = Ae
	Af = *(*int64)(unsafe.Add(a, uint32(d2)+8))
	*(*int64)(unsafe.Add(a, uint32(cI)+16)) = Af
	Ag = *(*int64)(unsafe.Add(a, uint32(d2)))
	*(*int64)(unsafe.Add(a, uint32(cI)+8)) = Ag
	px = 1
gE:
	*(*int64)(unsafe.Add(a, uint32(cI))) = px
	lX = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < lX {
		goto bi
	}
	lY = lX + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = lY
	if lY != 0 {
		goto bi
	}
	Fn2144(m, s)
	a = m.M
bi:
	lZ = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < lZ {
		goto bj
	}
	l4 = lZ + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = l4
	if l4 != 0 {
		goto bj
	}
	Fn2144(m, bs)
	a = m.M
bj:
	m.G0 = ch + 48
	vc = *(*int32)(unsafe.Add(a, uint32(b)+448))
	if vc == 0 {
		goto Z
	}
	py = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = py
	pz = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = pz
	pA = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = pA
	pB = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = pB
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+452)) = pB
	Ah = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = Ah
	*(*int64)(unsafe.Add(a, uint32(b)+460)) = pA
	Ai = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = Ai
	*(*int64)(unsafe.Add(a, uint32(b)+468)) = pz
	Aj = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = Aj
	*(*int64)(unsafe.Add(a, uint32(b)+476)) = py
	Ak = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = Ak
	vd = *(*int32)(unsafe.Add(a, uint32(b)+480))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = vd
	cL = D
	goto Y
gJ:
	AN = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = AN
	AO = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = AO
	AP = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = AP
	AQ = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = AQ
	AR = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(l0))) = AR
	cL = D
	goto Y
gK:
	my = *(*int32)(unsafe.Add(a, uint32(b)+196))
	d8 = *(*int32)(unsafe.Add(a, uint32(b)+192))
	vF = *(*int32)(unsafe.Add(a, uint32(b)+188))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = vF
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = d8
	mz = my * 72
	mA = d8 + mz
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = mA
	if my != 0 {
		goto gL
	}
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = d8
	mB = 72
	d9 = b + mB
	mC = *(*int32)(unsafe.Add(a, uint32(d9)+12))
	gx = *(*int32)(unsafe.Add(a, uint32(d9)+4))
	vG = base.I32_div_u_s(mC-gx, mB)
	if mC == gx {
		goto gM
	}
	bv = gx
	mD = vG
gN:
	Fn9357(m, bv+16)
	a = m.M
	mE = bv + 56
	vH = *(*int32)(unsafe.Add(a, uint32(mE)))
	if vH == -1 {
		goto gO
	}
	Fn9358(m, mE)
	a = m.M
gO:
	vI = *(*int32)(unsafe.Add(a, uint32(bv)))
	if vI != -1 {
		goto gP
	}
	ea = *(*int32)(unsafe.Add(a, uint32(bv+4)))
	vJ = 0
	vK = *(*int32)(unsafe.Add(a, _consts[21]))
	if vJ < vK {
		goto gQ
	}
	Fn8601(m, ea)
	a = m.M
A:
	mH = mD + -1
	if mH != 0 {
		bv = bv + 72
		mD = mH
		goto gN
	}
gM:
	vL = *(*int32)(unsafe.Add(a, uint32(d9)+8))
	if vL == 0 {
		goto gR
	}
	vM = *(*int32)(unsafe.Add(a, uint32(d9)))
	Fn12725(m, vM)
	a = m.M
gR:
	goto W
gS:
	d5 = *(*int32)(unsafe.Add(a, uint32(b)+188))
	if D != -2 {
		goto gT
	}
	mi = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741824 <= mi {
		bu = o
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = mi + 1
	bu = o
ab:
	cK = b + 448
	vz = m.G0
	ci = vz - 48
	m.G0 = ci
	vA = Fn1807(m, r, bu, d5)
	a = m.M
	if -1 < vA {
		pC = 0
		goto gU
	}
	d6 = Fn4125(m)
	a = m.M
	if d6 == 0 {
		goto gV
	}
	vB = *(*int32)(unsafe.Add(a, uint32(d6)+4))
	vC = *(*int32)(unsafe.Add(a, _consts[23]))
	if vC == 2 {
		goto gW
	}
	Fn8564(m, ci+47)
	a = m.M
gW:
	vD = *(*int32)(unsafe.Add(a, _consts[24]))
	if vB == vD {
		goto gX
	}
	Fn8565(m, ci+8, d6)
	a = m.M
gY:
	d7 = ci + 8
	As = *(*int64)(unsafe.Add(a, uint32(d7)+24))
	*(*int64)(unsafe.Add(a, uint32(cK)+32)) = As
	At = *(*int64)(unsafe.Add(a, uint32(d7)+16))
	*(*int64)(unsafe.Add(a, uint32(cK)+24)) = At
	Au = *(*int64)(unsafe.Add(a, uint32(d7)+8))
	*(*int64)(unsafe.Add(a, uint32(cK)+16)) = Au
	Av = *(*int64)(unsafe.Add(a, uint32(d7)))
	*(*int64)(unsafe.Add(a, uint32(cK)+8)) = Av
	pC = 1
gU:
	*(*int64)(unsafe.Add(a, uint32(cK))) = pC
	mu = *(*int32)(unsafe.Add(a, uint32(d5)))
	if 1073741823 < mu {
		goto bk
	}
	mv = mu + -1
	*(*int32)(unsafe.Add(a, uint32(d5))) = mv
	if mv != 0 {
		goto bk
	}
	Fn2144(m, d5)
	a = m.M
bk:
	mw = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < mw {
		goto bl
	}
	mx = mw + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = mx
	if mx != 0 {
		goto bl
	}
	Fn2144(m, bu)
	a = m.M
bl:
	m.G0 = ci + 48
	Aw = *(*int64)(unsafe.Add(a, uint32(b)+448))
	if Aw != 1 {
		goto W
	}
	pD = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = pD
	pE = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = pE
	pF = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = pF
	pG = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = pG
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+452)) = pG
	Ax = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = Ax
	*(*int64)(unsafe.Add(a, uint32(b)+460)) = pF
	Ay = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = Ay
	*(*int64)(unsafe.Add(a, uint32(b)+468)) = pE
	Az = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = Az
	*(*int64)(unsafe.Add(a, uint32(b)+476)) = pD
	AA = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = AA
	vE = *(*int32)(unsafe.Add(a, uint32(b)+480))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = vE
	cL = D
	goto Y
Z:
	if D == -2 {
		goto gZ
	}
	if D < 1 {
		goto b
	}
	Fn12726(m, o)
	a = m.M
	goto b
gB:
	if lv == 0 {
		goto g0
	}
	Fn10267(m, b+184, lv+8, b+180, l3)
	a = m.M
	ve = *(*int32)(unsafe.Add(a, uint32(b)+184))
	switch ve + 1 {
	case 0:
		goto gS
	case 1:
		goto gK
	default:
		goto gJ
	}
gC:
	uX = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+16)))
	if uX == 0 {
		goto g1
	}
	lL = Fn3049(m, o, ag)
	a = m.M
	if lL == 0 {
		goto g2
	}
	bs = lL
	goto aa
g1:
	if uint32(ag+-2) < 62 {
		goto g3
	}
	lM = Fn3049(m, o, ag)
	a = m.M
	if lM != 0 {
		lV = lM
		goto bm
	}
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g2:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g4:
	bs = lV
	goto aa
g5:
	Fn8571(m, 8, 40)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bm:
	goto g4
g3:
	uY = 0
	lN = *(*int32)(unsafe.Add(a, _consts[95]))
	*(*int32)(unsafe.Add(a, _consts[95])) = uY
	if lN != 0 {
		U = lN
		goto c
	}
	uZ = 0
	lO = *(*int32)(unsafe.Add(a, _consts[96]))
	*(*int32)(unsafe.Add(a, _consts[96])) = uZ
	if lO != 0 {
		U = lO
		goto c
	}
	u0 = 0
	lP = *(*int32)(unsafe.Add(a, _consts[97]))
	*(*int32)(unsafe.Add(a, _consts[97])) = u0
	if lP != 0 {
		U = lP
		goto c
	}
	u1 = 0
	lQ = *(*int32)(unsafe.Add(a, _consts[98]))
	*(*int32)(unsafe.Add(a, _consts[98])) = u1
	if lQ != 0 {
		U = lQ
		goto c
	}
	u2 = 0
	lR = *(*int32)(unsafe.Add(a, _consts[99]))
	*(*int32)(unsafe.Add(a, _consts[99])) = u2
	if lR != 0 {
		U = lR
		goto c
	}
	u3 = 0
	lS = *(*int32)(unsafe.Add(a, _consts[100]))
	*(*int32)(unsafe.Add(a, _consts[100])) = u3
	if lS != 0 {
		U = lS
		goto c
	}
	u4 = 0
	lT = *(*int32)(unsafe.Add(a, _consts[101]))
	*(*int32)(unsafe.Add(a, _consts[101])) = u4
	if lT != 0 {
		U = lT
		goto c
	}
	u5 = 0
	lU = *(*int32)(unsafe.Add(a, _consts[102]))
	*(*int32)(unsafe.Add(a, _consts[102])) = u5
	if lU != 0 {
		U = lU
		goto c
	}
	gs = Fn12722(m, 40)
	a = m.M
	if gs == 0 {
		goto g5
	}
	Fn11346(m, gs)
	a = m.M
	U = gs
c:
	u6 = Fn11347(m, U, o, ag, 0)
	a = m.M
	Fn11297(m, U)
	a = m.M
	lV = u6
	goto bm
gH:
	Fn8570(m, d1)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
gF:
	Fn8566(m, ch+8)
	a = m.M
	goto gI
g0:
	if uP&255 != ly {
		goto Z
	}
	l5 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < l5 {
		goto g6
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = l5 + 1
g6:
	V = b + 448
	vf = m.G0
	cJ = vf - 16
	m.G0 = cJ
	l6 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < l6 {
		goto g7
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = l6 + 1
g7:
	Fn9690(m, cJ, p)
	a = m.M
	l7 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < l7 {
		goto bn
	}
	l8 = l7 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = l8
	if l8 != 0 {
		goto bn
	}
	Fn2144(m, p)
	a = m.M
bn:
	d3 = Fn12722(m, 48)
	a = m.M
	if d3 == 0 {
		goto g8
	}
	Al = *(*int64)(unsafe.Add(a, uint32(cJ)+8))
	*(*int64)(unsafe.Add(a, uint32(d3)+8)) = Al
	Am = *(*int64)(unsafe.Add(a, uint32(cJ)))
	*(*int64)(unsafe.Add(a, uint32(d3))) = Am
	vg = 0
	An = *(*int64)(unsafe.Add(a, _consts[103]))
	*(*int64)(unsafe.Add(a, uint32(V)+48)) = An
	Ao = *(*int64)(unsafe.Add(a, _consts[104]))
	*(*int64)(unsafe.Add(a, uint32(V)+40)) = Ao
	Ap = *(*int64)(unsafe.Add(a, _consts[105]))
	*(*int64)(unsafe.Add(a, uint32(V)+32)) = Ap
	Aq = *(*int64)(unsafe.Add(a, _consts[106]))
	*(*int64)(unsafe.Add(a, uint32(V)+24)) = Aq
	Ar = *(*int64)(unsafe.Add(a, _consts[107]))
	*(*int64)(unsafe.Add(a, uint32(V)+16)) = Ar
	*(*int32)(unsafe.Add(a, uint32(V)+64)) = 1
	*(*int32)(unsafe.Add(a, uint32(V)+60)) = d3
	*(*int32)(unsafe.Add(a, uint32(V)+56)) = 3
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(V))) = -1
	l9 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < l9 {
		goto bo
	}
	ma = l9 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ma
	if ma != 0 {
		goto bo
	}
	Fn2144(m, s)
	a = m.M
bo:
	m.G0 = cJ + 16
	gt = *(*int32)(unsafe.Add(a, uint32(b)+20))
	vh = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if gt != vh {
		goto bp
	}
	d4 = b + 12
	vi = m.G0
	bt = vi - 16
	m.G0 = bt
	gu = 4
	mb = *(*int32)(unsafe.Add(a, uint32(d4)))
	vj = *(*int32)(unsafe.Add(a, uint32(d4)+4))
	mc = mb << 1
	if uint32(gu) < uint32(mc) {
		goto g9
	}
	gv = gu
ha:
	Fn8635(m, bt+gu, mb, vj, gv, 8, 72)
	a = m.M
	vk = *(*int32)(unsafe.Add(a, uint32(bt)+4))
	if vk != 1 {
		goto hb
	}
	vl = *(*int32)(unsafe.Add(a, uint32(bt)+8))
	vm = *(*int32)(unsafe.Add(a, uint32(bt)+12))
	Fn8633(m, vl, vm)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g8:
	Fn8633(m, 8, 48)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bp:
	vo = *(*int32)(unsafe.Add(a, uint32(b)+16))
	md = 72
	base.MemoryCopy(m, vo+gt*md, b+448, md)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = gt + 1
	if D == -2 {
		goto hc
	}
	if 4294967293 < uint32(D+-1) {
		goto B
	}
	Fn12725(m, o)
	a = m.M
hd:
	goto x
g9:
	gv = mc
	goto ha
hb:
	vn = *(*int32)(unsafe.Add(a, uint32(bt)+8))
	*(*int32)(unsafe.Add(a, uint32(d4))) = gv
	*(*int32)(unsafe.Add(a, uint32(d4)+4)) = vn
	m.G0 = bt + 16
	goto bp
B:
	goto hd
hc:
	me = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < me {
		goto B
	}
	mf = me + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = mf
	if mf != 0 {
		goto B
	}
	Fn2144(m, o)
	a = m.M
	goto B
gZ:
	mg = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < mg {
		goto b
	}
	mh = mg + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = mh
	if mh == 0 {
		goto bd
	}
	goto b
gT:
	vp = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+16)))
	if vp == 0 {
		goto he
	}
	mj = Fn3049(m, o, ag)
	a = m.M
	if mj == 0 {
		goto hf
	}
	bu = mj
	goto ab
he:
	if uint32(ag+-2) < 62 {
		goto hg
	}
	mk = Fn3049(m, o, ag)
	a = m.M
	if mk != 0 {
		mt = mk
		goto bq
	}
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
hf:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
hh:
	bu = mt
	goto ab
hi:
	Fn8571(m, 8, 40)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bq:
	goto hh
hg:
	vq = 0
	ml = *(*int32)(unsafe.Add(a, _consts[95]))
	*(*int32)(unsafe.Add(a, _consts[95])) = vq
	if ml != 0 {
		W = ml
		goto d
	}
	vr = 0
	mm = *(*int32)(unsafe.Add(a, _consts[96]))
	*(*int32)(unsafe.Add(a, _consts[96])) = vr
	if mm != 0 {
		W = mm
		goto d
	}
	vs = 0
	mn = *(*int32)(unsafe.Add(a, _consts[97]))
	*(*int32)(unsafe.Add(a, _consts[97])) = vs
	if mn != 0 {
		W = mn
		goto d
	}
	vt = 0
	mo = *(*int32)(unsafe.Add(a, _consts[98]))
	*(*int32)(unsafe.Add(a, _consts[98])) = vt
	if mo != 0 {
		W = mo
		goto d
	}
	vu = 0
	mp = *(*int32)(unsafe.Add(a, _consts[99]))
	*(*int32)(unsafe.Add(a, _consts[99])) = vu
	if mp != 0 {
		W = mp
		goto d
	}
	vv = 0
	mq = *(*int32)(unsafe.Add(a, _consts[100]))
	*(*int32)(unsafe.Add(a, _consts[100])) = vv
	if mq != 0 {
		W = mq
		goto d
	}
	vw = 0
	mr = *(*int32)(unsafe.Add(a, _consts[101]))
	*(*int32)(unsafe.Add(a, _consts[101])) = vw
	if mr != 0 {
		W = mr
		goto d
	}
	vx = 0
	ms = *(*int32)(unsafe.Add(a, _consts[102]))
	*(*int32)(unsafe.Add(a, _consts[102])) = vx
	if ms != 0 {
		W = ms
		goto d
	}
	gw = Fn12722(m, 40)
	a = m.M
	if gw == 0 {
		goto hi
	}
	Fn11346(m, gw)
	a = m.M
	W = gw
d:
	vy = Fn11347(m, W, o, ag, 0)
	a = m.M
	Fn11297(m, W)
	a = m.M
	mt = vy
	goto bq
gX:
	Fn8570(m, d6)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
gV:
	Fn8566(m, ci+8)
	a = m.M
	goto gY
gL:
	E = d8
	mI = mz
hj:
	mJ = *(*int32)(unsafe.Add(a, uint32(E+56)))
	if mJ == -2 {
		goto gp
	}
	AB = *(*int64)(unsafe.Add(a, uint32(E+60)))
	*(*int64)(unsafe.Add(a, uint32(lw))) = AB
	vN = *(*int32)(unsafe.Add(a, uint32(E+68)))
	*(*int32)(unsafe.Add(a, uint32(lw)+8)) = vN
	*(*int32)(unsafe.Add(a, uint32(b)+432)) = mJ
	AC = *(*int64)(unsafe.Add(a, uint32(E)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = AC
	AD = *(*int64)(unsafe.Add(a, uint32(E)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = AD
	AE = *(*int64)(unsafe.Add(a, uint32(E)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = AE
	AF = *(*int64)(unsafe.Add(a, uint32(E)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = AF
	AG = *(*int64)(unsafe.Add(a, uint32(E)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = AG
	AH = *(*int64)(unsafe.Add(a, uint32(E)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = AH
	AI = *(*int64)(unsafe.Add(a, uint32(E)))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = AI
	mK = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < mK {
		goto hk
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = mK + 1
hk:
	aA = b + 376
	vO = m.G0
	bw = vO - 16
	m.G0 = bw
	Fn9690(m, bw, p)
	a = m.M
	mL = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < mL {
		goto br
	}
	mM = mL + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = mM
	if mM != 0 {
		goto br
	}
	Fn2144(m, p)
	a = m.M
br:
	mN = *(*int32)(unsafe.Add(a, uint32(aA)+56))
	if mN == -1 {
		goto hl
	}
	gy = *(*int32)(unsafe.Add(a, uint32(aA)+64))
	if gy != mN {
		goto hm
	}
	Fn10260(m, b+432)
	a = m.M
hm:
	*(*int32)(unsafe.Add(a, uint32(aA)+64)) = gy + 1
	vP = *(*int32)(unsafe.Add(a, uint32(aA)+60))
	mO = vP + gy<<4
	AJ = *(*int64)(unsafe.Add(a, uint32(bw)))
	*(*int64)(unsafe.Add(a, uint32(mO))) = AJ
	AK = *(*int64)(unsafe.Add(a, uint32(bw)+8))
	*(*int64)(unsafe.Add(a, uint32(mO)+8)) = AK
hn:
	base.MemoryCopy(m, b+448, aA, int32(72))
	m.G0 = bw + 16
	gz = *(*int32)(unsafe.Add(a, uint32(b)+20))
	vQ = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if gz != vQ {
		goto bs
	}
	ec = b + 12
	vR = m.G0
	bx = vR - 16
	m.G0 = bx
	gA = 4
	mP = *(*int32)(unsafe.Add(a, uint32(ec)))
	vS = *(*int32)(unsafe.Add(a, uint32(ec)+4))
	mQ = mP << 1
	if uint32(gA) < uint32(mQ) {
		goto ho
	}
	gB = gA
hp:
	Fn8635(m, bx+gA, mP, vS, gB, 8, 72)
	a = m.M
	vT = *(*int32)(unsafe.Add(a, uint32(bx)+4))
	if vT != 1 {
		goto hq
	}
	vU = *(*int32)(unsafe.Add(a, uint32(bx)+8))
	vV = *(*int32)(unsafe.Add(a, uint32(bx)+12))
	Fn8633(m, vU, vV)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
gP:
	Fn9645(m, bv)
	a = m.M
	goto A
gQ:
	mF = *(*int32)(unsafe.Add(a, uint32(ea)))
	if 1073741823 < mF {
		goto A
	}
	mG = mF + -1
	*(*int32)(unsafe.Add(a, uint32(ea))) = mG
	if mG != 0 {
		goto A
	}
	Fn2144(m, ea)
	a = m.M
	goto A
hr:
	Fn8633(m, 8, 48)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
hl:
	eb = Fn12722(m, 48)
	a = m.M
	if eb == 0 {
		goto hr
	}
	AL = *(*int64)(unsafe.Add(a, uint32(bw)+8))
	*(*int64)(unsafe.Add(a, uint32(eb)+8)) = AL
	AM = *(*int64)(unsafe.Add(a, uint32(bw)))
	*(*int64)(unsafe.Add(a, uint32(eb))) = AM
	*(*int32)(unsafe.Add(a, uint32(aA)+64)) = 1
	*(*int32)(unsafe.Add(a, uint32(aA)+60)) = eb
	*(*int32)(unsafe.Add(a, uint32(aA)+56)) = 3
	goto hn
bs:
	gC = 72
	vX = *(*int32)(unsafe.Add(a, uint32(b)+16))
	base.MemoryCopy(m, vX+gz*gC, b+448, gC)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = gz + 1
	mR = mI + -72
	if mR == 0 {
		no = mA
		goto be
	}
	E = E + gC
	mI = mR
	goto hj
ho:
	gB = mQ
	goto hp
hq:
	vW = *(*int32)(unsafe.Add(a, uint32(bx)+8))
	*(*int32)(unsafe.Add(a, uint32(ec))) = gB
	*(*int32)(unsafe.Add(a, uint32(ec)+4)) = vW
	m.G0 = bx + 16
	goto bs
z:
	goto gA
gz:
	mS = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < mS {
		goto z
	}
	mT = mS + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = mT
	if mT != 0 {
		goto z
	}
	Fn2144(m, o)
	a = m.M
	goto z
X:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = gI
	m7 = 72
	eg = b + m7
	m8 = *(*int32)(unsafe.Add(a, uint32(eg)+12))
	gJ = *(*int32)(unsafe.Add(a, uint32(eg)+4))
	wb = base.I32_div_u_s(m8-gJ, m7)
	if m8 == gJ {
		goto hs
	}
	bA = gJ
	m9 = wb
ht:
	Fn9357(m, bA+16)
	a = m.M
	na = bA + 56
	wc = *(*int32)(unsafe.Add(a, uint32(na)))
	if wc == -1 {
		goto hu
	}
	Fn9358(m, na)
	a = m.M
hu:
	wd = *(*int32)(unsafe.Add(a, uint32(bA)))
	if wd != -1 {
		goto hv
	}
	eh = *(*int32)(unsafe.Add(a, uint32(bA+4)))
	we = 0
	wf = *(*int32)(unsafe.Add(a, _consts[21]))
	if we < wf {
		goto hw
	}
	Fn8601(m, eh)
	a = m.M
C:
	nd = m9 + -1
	if nd != 0 {
		bA = bA + 72
		m9 = nd
		goto ht
	}
hs:
	wg = *(*int32)(unsafe.Add(a, uint32(eg)+8))
	if wg == 0 {
		goto hx
	}
	wh = *(*int32)(unsafe.Add(a, uint32(eg)))
	Fn12725(m, wh)
	a = m.M
hx:
	ne = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ne {
		goto bt
	}
	nf = ne + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = nf
	if nf != 0 {
		goto bt
	}
	Fn2144(m, s)
	a = m.M
bt:
	ng = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ng {
		goto o
	}
	nh = ng + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = nh
	if nh == 0 {
		goto bc
	}
	goto o
gr:
	gI = F + 72
	goto X
hy:
	gI = mW
	goto X
hz:
	Fn8633(m, 8, 48)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
gt:
	ee = Fn12722(m, 48)
	a = m.M
	if ee == 0 {
		goto hz
	}
	A7 = *(*int64)(unsafe.Add(a, uint32(by)+8))
	*(*int64)(unsafe.Add(a, uint32(ee)+8)) = A7
	A8 = *(*int64)(unsafe.Add(a, uint32(by)))
	*(*int64)(unsafe.Add(a, uint32(ee))) = A8
	*(*int32)(unsafe.Add(a, uint32(aB)+64)) = 1
	*(*int32)(unsafe.Add(a, uint32(aB)+60)) = ee
	*(*int32)(unsafe.Add(a, uint32(aB)+56)) = 3
	goto gv
bg:
	gH = 72
	wa = *(*int32)(unsafe.Add(a, uint32(b)+16))
	base.MemoryCopy(m, wa+gE*gH, b+376, gH)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = gE + 1
	m6 = mX + -72
	if m6 != 0 {
		F = F + gH
		mX = m6
		goto gq
	}
	goto hy
gw:
	gG = m5
	goto gx
gy:
	v9 = *(*int32)(unsafe.Add(a, uint32(bz)+8))
	*(*int32)(unsafe.Add(a, uint32(ef))) = gG
	*(*int32)(unsafe.Add(a, uint32(ef)+4)) = v9
	m.G0 = bz + 16
	goto bg
hv:
	Fn9645(m, bA)
	a = m.M
	goto C
hw:
	nb = *(*int32)(unsafe.Add(a, uint32(eh)))
	if 1073741823 < nb {
		goto C
	}
	nc = nb + -1
	*(*int32)(unsafe.Add(a, uint32(eh))) = nc
	if nc != 0 {
		goto C
	}
	Fn2144(m, eh)
	a = m.M
	goto C
gl:
	Fn9645(m, bB)
	a = m.M
	goto y
gm:
	nt = *(*int32)(unsafe.Add(a, uint32(ej)))
	if 1073741823 < nt {
		goto y
	}
	nu = nt + -1
	*(*int32)(unsafe.Add(a, uint32(ej))) = nu
	if nu != 0 {
		goto y
	}
	Fn2144(m, ej)
	a = m.M
	goto y
gh:
	nw = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < nw {
		goto b
	}
	nx = nw + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = nx
	if nx != 0 {
		goto b
	}
	goto bd
V:
	wR = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if wR == 0 {
		goto hA
	}
	wS = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = wS
	Bn = *(*int64)(unsafe.Add(a, uint32(c)+12))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = Bn
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	nL = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < nL {
		goto bu
	}
	nM = nL + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = nM
	if nM != 0 {
		goto bu
	}
	Fn2144(m, v)
	a = m.M
bu:
	gR = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if gR == 0 {
		goto hB
	}
	nN = gR << 3
	if nN+gR != -17 {
		wT = *(*int32)(unsafe.Add(a, uint32(c)+24))
		Fn12726(m, wT-nN+-8)
		a = m.M
	}
hB:
	nO = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < nO {
		goto bv
	}
	nP = nO + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = nP
	if nP != 0 {
		goto bv
	}
	Fn2144(m, C)
	a = m.M
bv:
	nQ = *(*int32)(unsafe.Add(a, uint32(c)+264))
	nR = *(*int32)(unsafe.Add(a, uint32(c)+268))
	if nR == 0 {
		goto hC
	}
	gS = nQ
	nS = nR
hD:
	es = *(*int32)(unsafe.Add(a, uint32(gS)))
	wU = 0
	wV = *(*int32)(unsafe.Add(a, _consts[21]))
	if wU < wV {
		goto hE
	}
	Fn8601(m, es)
	a = m.M
ac:
	nV = nS + -1
	if nV != 0 {
		gS = gS + 4
		nS = nV
		goto hD
	}
hC:
	wW = *(*int32)(unsafe.Add(a, uint32(c)+260))
	if wW != 0 {
		Fn12726(m, nQ)
		a = m.M
	}
hF:
	if A == 0 {
		goto ad
	}
	oA = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < oA {
		goto ad
	}
	oB = oA + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = oB
	if oB != 0 {
		goto ad
	}
	Fn2144(m, A)
	a = m.M
ad:
	if B == 0 {
		aJ = c
		goto e
	}
	oC = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < oC {
		aJ = c
		goto e
	}
	oD = oC + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = oD
	if oD != 0 {
		aJ = c
		goto e
	}
	pc = c
	pd = B
	goto cg
gf:
	wK = *(*int32)(unsafe.Add(a, uint32(c)+388))
	gM = *(*int32)(unsafe.Add(a, uint32(c)+384))
	wL = *(*int32)(unsafe.Add(a, uint32(c)+380))
	*(*int32)(unsafe.Add(a, uint32(c)+456)) = wL
	*(*int32)(unsafe.Add(a, uint32(c)+448)) = gM
	*(*int32)(unsafe.Add(a, uint32(c)+452)) = gM
	nJ = 72
	*(*int32)(unsafe.Add(a, uint32(c)+460)) = gM + wK*nJ
	ck = c + 12
	ep = c + 448
	nK = *(*int32)(unsafe.Add(a, uint32(ep)+12))
	gN = *(*int32)(unsafe.Add(a, uint32(ep)+4))
	gO = nK - gN
	gP = base.I32_div_u_s(gO, nJ)
	wM = *(*int32)(unsafe.Add(a, uint32(ck)))
	eq = *(*int32)(unsafe.Add(a, uint32(ck)+8))
	if uint32(gP) <= uint32(wM-eq) {
		goto hG
	}
	Fn8631(m, ck, eq, gP, 8, 72)
	a = m.M
	wN = *(*int32)(unsafe.Add(a, uint32(ck)+8))
	er = wN
hH:
	if gO == 0 {
		gQ = er
		goto bw
	}
	wO = *(*int32)(unsafe.Add(a, uint32(ck)+4))
	base.MemoryCopy(m, wO+er*72, gN, gO)
	gQ = er
bw:
	*(*int32)(unsafe.Add(a, uint32(ck)+8)) = gQ + gP
	wP = *(*int32)(unsafe.Add(a, uint32(ep)+8))
	if wP == 0 {
		goto hI
	}
	wQ = *(*int32)(unsafe.Add(a, uint32(ep)))
	Fn12725(m, wQ)
	a = m.M
hI:
	goto V
ge:
	ek = *(*int32)(unsafe.Add(a, uint32(c)+380))
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = ek
	wx = *(*int32)(unsafe.Add(a, uint32(ek)+4))
	wy = int32(*(*uint8)(unsafe.Add(a, uint32(wx)+87)))
	if wy&32 != 0 {
		goto hJ
	}
	nE = *(*int32)(unsafe.Add(a, _consts[45]))
	if 1073741823 < nE {
		goto hK
	}
	*(*int32)(unsafe.Add(a, _consts[45])) = nE + 1
hK:
	*(*int32)(unsafe.Add(a, uint32(c)+188)) = 20190240
	*(*int32)(unsafe.Add(a, uint32(c)+184)) = ek
	wz = m.G0
	X = wz - 32
	m.G0 = X
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = 43
	*(*int32)(unsafe.Add(a, uint32(X))) = 20105300
	*(*int32)(unsafe.Add(a, uint32(X)+12)) = 19576592
	*(*int32)(unsafe.Add(a, uint32(X)+8)) = c + 184
	pH = 32
	*(*int64)(unsafe.Add(a, uint32(X)+24)) = base.I64_extend_i32_u(int32(4626))<<(uint(pH)%64) | base.I64_extend_i32_u(X+8)
	*(*int64)(unsafe.Add(a, uint32(X)+16)) = base.I64_extend_i32_u(int32(4606))<<(uint(pH)%64) | base.I64_extend_i32_u(X)
	Fn8594(m, 16780435, X+16, 19580428)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
gd:
	Fn8672(m, 19631636, 43, 19580412)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
hJ:
	cM = c + 448
	wA = m.G0
	cj = wA - 48
	m.G0 = cj
	wB = Fn1840(m, C, ek)
	a = m.M
	if -1 < wB {
		pI = 0
		goto hL
	}
	el = Fn4125(m)
	a = m.M
	if el == 0 {
		goto hM
	}
	wC = *(*int32)(unsafe.Add(a, uint32(el)+4))
	wD = *(*int32)(unsafe.Add(a, _consts[23]))
	if wD == 2 {
		goto hN
	}
	Fn8564(m, cj+47)
	a = m.M
hN:
	wE = *(*int32)(unsafe.Add(a, _consts[24]))
	if wC == wE {
		goto hO
	}
	Fn8565(m, cj+8, el)
	a = m.M
hP:
	em = cj + 8
	Be = *(*int64)(unsafe.Add(a, uint32(em)+24))
	*(*int64)(unsafe.Add(a, uint32(cM)+32)) = Be
	Bf = *(*int64)(unsafe.Add(a, uint32(em)+16))
	*(*int64)(unsafe.Add(a, uint32(cM)+24)) = Bf
	Bg = *(*int64)(unsafe.Add(a, uint32(em)+8))
	*(*int64)(unsafe.Add(a, uint32(cM)+16)) = Bg
	Bh = *(*int64)(unsafe.Add(a, uint32(em)))
	*(*int64)(unsafe.Add(a, uint32(cM)+8)) = Bh
	pI = 1
hL:
	*(*int64)(unsafe.Add(a, uint32(cM))) = pI
	m.G0 = cj + 48
	Bi = *(*int64)(unsafe.Add(a, uint32(c)+448))
	if Bi != 1 {
		goto hQ
	}
	pJ = *(*int64)(unsafe.Add(a, uint32(c)+480))
	*(*int64)(unsafe.Add(a, uint32(c)+208)) = pJ
	pK = *(*int64)(unsafe.Add(a, uint32(c)+472))
	*(*int64)(unsafe.Add(a, uint32(c)+200)) = pK
	pL = *(*int64)(unsafe.Add(a, uint32(c)+464))
	*(*int64)(unsafe.Add(a, uint32(c)+192)) = pL
	pM = *(*int64)(unsafe.Add(a, uint32(c)+456))
	*(*int64)(unsafe.Add(a, uint32(c)+184)) = pM
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int64)(unsafe.Add(a, uint32(c)+452)) = pM
	Bj = *(*int64)(unsafe.Add(a, uint32(c)+448))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = Bj
	*(*int64)(unsafe.Add(a, uint32(c)+460)) = pL
	Bk = *(*int64)(unsafe.Add(a, uint32(c)+456))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = Bk
	*(*int64)(unsafe.Add(a, uint32(c)+468)) = pK
	Bl = *(*int64)(unsafe.Add(a, uint32(c)+464))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = Bl
	*(*int64)(unsafe.Add(a, uint32(c)+476)) = pJ
	Bm = *(*int64)(unsafe.Add(a, uint32(c)+472))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = Bm
	wF = *(*int32)(unsafe.Add(a, uint32(c)+480))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = wF
	wG = 0
	en = *(*int32)(unsafe.Add(a, uint32(c+72)))
	wH = *(*int32)(unsafe.Add(a, _consts[21]))
	if wG < wH {
		goto hR
	}
	Fn8601(m, en)
	a = m.M
hS:
	Z = c
	bF = A
	bG = B
	bH = C
	bI = v
	goto r
hO:
	Fn8570(m, el)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
hM:
	Fn8566(m, cj+8)
	a = m.M
	goto hP
hQ:
	wI = 0
	eo = *(*int32)(unsafe.Add(a, uint32(c+72)))
	wJ = *(*int32)(unsafe.Add(a, _consts[21]))
	if wI < wJ {
		goto hT
	}
	Fn8601(m, eo)
	a = m.M
hU:
	goto V
hR:
	nF = *(*int32)(unsafe.Add(a, uint32(en)))
	if 1073741823 < nF {
		goto bx
	}
	nG = nF + -1
	*(*int32)(unsafe.Add(a, uint32(en))) = nG
	if nG != 0 {
		goto bx
	}
	Fn2144(m, en)
	a = m.M
bx:
	goto hS
hT:
	nH = *(*int32)(unsafe.Add(a, uint32(eo)))
	if 1073741823 < nH {
		goto by
	}
	nI = nH + -1
	*(*int32)(unsafe.Add(a, uint32(eo))) = nI
	if nI != 0 {
		goto by
	}
	Fn2144(m, eo)
	a = m.M
by:
	goto hU
hG:
	if nK == gN {
		gQ = eq
		goto bw
	}
	er = eq
	goto hH
hA:
	nW = c + 448
	gT = c + 260
	nX = 19580444
	wX = m.G0
	Y = wX - 48
	m.G0 = Y
	wY = *(*int32)(unsafe.Add(a, uint32(gT)))
	gU = *(*int32)(unsafe.Add(a, uint32(gT)+4))
	cN = *(*int32)(unsafe.Add(a, uint32(gT)+8))
	*(*int32)(unsafe.Add(a, uint32(Y))) = cN
	gV = Fn2567(m, cN)
	a = m.M
	if gV == 0 {
		goto hV
	}
	if cN == 0 {
		goto hW
	}
	nY = cN << 2
	gW = nY
	gX = gV + 16
	et = 0
	gY = gU
hX:
	if gW != 0 {
		goto hY
	}
	*(*int32)(unsafe.Add(a, uint32(Y)+4)) = et
	n1 = et
hZ:
	if cN != n1 {
		goto h0
	}
hW:
	n2 = 0
	*(*int32)(unsafe.Add(a, uint32(nW))) = n2
	*(*int32)(unsafe.Add(a, uint32(nW)+4)) = gV
	if wY == n2 {
		goto h1
	}
	Fn12725(m, gU)
	a = m.M
h1:
	m.G0 = Y + 48
	w1 = *(*int32)(unsafe.Add(a, uint32(c)+448))
	if w1 != 1 {
		goto h2
	}
	pN = *(*int64)(unsafe.Add(a, uint32(c)+480))
	*(*int64)(unsafe.Add(a, uint32(c)+208)) = pN
	pO = *(*int64)(unsafe.Add(a, uint32(c)+472))
	*(*int64)(unsafe.Add(a, uint32(c)+200)) = pO
	pP = *(*int64)(unsafe.Add(a, uint32(c)+464))
	*(*int64)(unsafe.Add(a, uint32(c)+192)) = pP
	pQ = *(*int64)(unsafe.Add(a, uint32(c)+456))
	*(*int64)(unsafe.Add(a, uint32(c)+184)) = pQ
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int64)(unsafe.Add(a, uint32(c)+452)) = pQ
	Bo = *(*int64)(unsafe.Add(a, uint32(c)+448))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = Bo
	*(*int64)(unsafe.Add(a, uint32(c)+460)) = pP
	Bp = *(*int64)(unsafe.Add(a, uint32(c)+456))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = Bp
	*(*int64)(unsafe.Add(a, uint32(c)+468)) = pO
	Bq = *(*int64)(unsafe.Add(a, uint32(c)+464))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = Bq
	*(*int64)(unsafe.Add(a, uint32(c)+476)) = pN
	Br = *(*int64)(unsafe.Add(a, uint32(c)+472))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = Br
	w2 = *(*int32)(unsafe.Add(a, uint32(c)+480))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = w2
	n3 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < n3 {
		goto bz
	}
	n4 = n3 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = n4
	if n4 != 0 {
		goto bz
	}
	Fn2144(m, v)
	a = m.M
bz:
	w3 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	g1 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if g1 == 0 {
		goto bA
	}
	n5 = g1 << 3
	if n5+g1 == -17 {
		goto bA
	}
	Fn12725(m, w3-n5+-8)
	a = m.M
bA:
	g2 = c + 12
	n6 = *(*int32)(unsafe.Add(a, uint32(g2)+4))
	n7 = *(*int32)(unsafe.Add(a, uint32(g2)+8))
	if n7 == 0 {
		goto h3
	}
	n8 = n7
	bC = n6
h4:
	Fn9357(m, bC+16)
	a = m.M
	n9 = bC + 56
	w4 = *(*int32)(unsafe.Add(a, uint32(n9)))
	if w4 == -1 {
		goto h5
	}
	Fn9358(m, n9)
	a = m.M
h5:
	w5 = *(*int32)(unsafe.Add(a, uint32(bC)))
	if w5 != -1 {
		goto h6
	}
	eu = *(*int32)(unsafe.Add(a, uint32(bC+4)))
	w6 = 0
	w7 = *(*int32)(unsafe.Add(a, _consts[21]))
	if w6 < w7 {
		goto h7
	}
	Fn8601(m, eu)
	a = m.M
D:
	oc = n8 + -1
	if oc != 0 {
		n8 = oc
		bC = bC + 72
		goto h4
	}
h3:
	w8 = *(*int32)(unsafe.Add(a, uint32(g2)))
	if w8 == 0 {
		goto h8
	}
	Fn12725(m, n6)
	a = m.M
h8:
	od = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < od {
		ah = c
		ai = A
		aj = B
		goto l
	}
	oe = od + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = oe
	if oe != 0 {
		ah = c
		ai = A
		aj = B
		goto l
	}
	Fn2144(m, C)
	a = m.M
	ah = c
	ai = A
	aj = B
	goto l
hE:
	nT = *(*int32)(unsafe.Add(a, uint32(es)))
	if 1073741823 < nT {
		goto ac
	}
	nU = nT + -1
	*(*int32)(unsafe.Add(a, uint32(es))) = nU
	if nU != 0 {
		goto ac
	}
	Fn2144(m, es)
	a = m.M
	goto ac
h0:
	Fn8840(m, Y, Y+4, 19579554, 223, nX)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
hV:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h9:
	*(*int32)(unsafe.Add(a, uint32(Y)+4)) = gZ
	if g0 == gU+nY {
		n1 = gZ
		goto hZ
	}
	*(*int32)(unsafe.Add(a, uint32(Y)+8)) = 0
	w0 = *(*int32)(unsafe.Add(a, uint32(g0)))
	*(*int32)(unsafe.Add(a, uint32(Y)+12)) = w0
	Fn8859(m, Y+8)
	a = m.M
	Fn8594(m, 19579444, 221, nX)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
hY:
	wZ = *(*int32)(unsafe.Add(a, uint32(gY)))
	*(*int32)(unsafe.Add(a, uint32(gX))) = wZ
	nZ = 4
	gZ = et + 1
	g0 = gY + nZ
	n0 = gW + -4
	if n0 != 0 {
		gW = n0
		gX = gX + nZ
		et = gZ
		gY = g0
		goto hX
	}
	goto h9
h2:
	of = c + 376
	w9 = *(*int32)(unsafe.Add(a, uint32(c)+452))
	ev = Fn2567(m, 2)
	a = m.M
	if ev != 0 {
		goto ia
	}
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h6:
	Fn9645(m, bC)
	a = m.M
	goto D
h7:
	oa = *(*int32)(unsafe.Add(a, uint32(eu)))
	if 1073741823 < oa {
		goto D
	}
	ob = oa + -1
	*(*int32)(unsafe.Add(a, uint32(eu))) = ob
	if ob != 0 {
		goto D
	}
	Fn2144(m, eu)
	a = m.M
	goto D
ib:
	xa = *(*int32)(unsafe.Add(a, uint32(c)+376))
	if xa != 1 {
		goto ic
	}
	pR = *(*int64)(unsafe.Add(a, uint32(c)+408))
	*(*int64)(unsafe.Add(a, uint32(c)+208)) = pR
	pS = *(*int64)(unsafe.Add(a, uint32(c)+400))
	*(*int64)(unsafe.Add(a, uint32(c)+200)) = pS
	pT = *(*int64)(unsafe.Add(a, uint32(c)+392))
	*(*int64)(unsafe.Add(a, uint32(c)+192)) = pT
	pU = *(*int64)(unsafe.Add(a, uint32(c)+384))
	*(*int64)(unsafe.Add(a, uint32(c)+184)) = pU
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int64)(unsafe.Add(a, uint32(c)+452)) = pU
	Bs = *(*int64)(unsafe.Add(a, uint32(c)+448))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = Bs
	*(*int64)(unsafe.Add(a, uint32(c)+460)) = pT
	Bt = *(*int64)(unsafe.Add(a, uint32(c)+456))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = Bt
	*(*int64)(unsafe.Add(a, uint32(c)+468)) = pS
	Bu = *(*int64)(unsafe.Add(a, uint32(c)+464))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = Bu
	*(*int64)(unsafe.Add(a, uint32(c)+476)) = pR
	Bv = *(*int64)(unsafe.Add(a, uint32(c)+472))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = Bv
	xb = *(*int32)(unsafe.Add(a, uint32(c)+480))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = xb
	og = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < og {
		goto bB
	}
	oh = og + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = oh
	if oh != 0 {
		goto bB
	}
	Fn2144(m, v)
	a = m.M
bB:
	xc = *(*int32)(unsafe.Add(a, uint32(c)+24))
	g3 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if g3 == 0 {
		goto bC
	}
	oi = g3 << 3
	if oi+g3 == -17 {
		goto bC
	}
	Fn12725(m, xc-oi+-8)
	a = m.M
bC:
	g4 = c + 12
	oj = *(*int32)(unsafe.Add(a, uint32(g4)+4))
	ok = *(*int32)(unsafe.Add(a, uint32(g4)+8))
	if ok == 0 {
		goto id
	}
	ol = ok
	bD = oj
ie:
	Fn9357(m, bD+16)
	a = m.M
	om = bD + 56
	xd = *(*int32)(unsafe.Add(a, uint32(om)))
	if xd == -1 {
		goto ig
	}
	Fn9358(m, om)
	a = m.M
ig:
	xe = *(*int32)(unsafe.Add(a, uint32(bD)))
	if xe != -1 {
		goto ih
	}
	ew = *(*int32)(unsafe.Add(a, uint32(bD+4)))
	xf = 0
	xg = *(*int32)(unsafe.Add(a, _consts[21]))
	if xf < xg {
		goto ii
	}
	Fn8601(m, ew)
	a = m.M
E:
	op = ol + -1
	if op != 0 {
		ol = op
		bD = bD + 72
		goto ie
	}
id:
	xh = *(*int32)(unsafe.Add(a, uint32(g4)))
	if xh == 0 {
		goto ij
	}
	Fn12725(m, oj)
	a = m.M
ij:
	ah = c
	ai = A
	aj = B
	goto l
ia:
	*(*int32)(unsafe.Add(a, uint32(ev)+20)) = C
	*(*int32)(unsafe.Add(a, uint32(ev)+16)) = w9
	*(*int32)(unsafe.Add(a, uint32(of)+4)) = ev
	*(*int32)(unsafe.Add(a, uint32(of))) = 0
	goto ib
ic:
	xi = *(*int32)(unsafe.Add(a, uint32(c)+380))
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = xi
	oq = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < oq {
		goto bD
	}
	or = oq + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = or
	if or != 0 {
		goto bD
	}
	Fn2144(m, v)
	a = m.M
bD:
	xj = *(*int32)(unsafe.Add(a, uint32(c)+24))
	g5 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if g5 == 0 {
		goto bE
	}
	os = g5 << 3
	if os+g5 == -17 {
		goto bE
	}
	Fn12725(m, xj-os+-8)
	a = m.M
bE:
	g6 = c + 12
	ot = *(*int32)(unsafe.Add(a, uint32(g6)+4))
	ou = *(*int32)(unsafe.Add(a, uint32(g6)+8))
	if ou == 0 {
		goto ik
	}
	ov = ou
	bE = ot
il:
	Fn9357(m, bE+16)
	a = m.M
	ow = bE + 56
	xk = *(*int32)(unsafe.Add(a, uint32(ow)))
	if xk == -1 {
		goto im
	}
	Fn9358(m, ow)
	a = m.M
im:
	xl = *(*int32)(unsafe.Add(a, uint32(bE)))
	if xl != -1 {
		goto in
	}
	ex = *(*int32)(unsafe.Add(a, uint32(bE+4)))
	xm = 0
	xn = *(*int32)(unsafe.Add(a, _consts[21]))
	if xm < xn {
		goto io
	}
	Fn8601(m, ex)
	a = m.M
F:
	oz = ov + -1
	if oz != 0 {
		ov = oz
		bE = bE + 72
		goto il
	}
ik:
	xo = *(*int32)(unsafe.Add(a, uint32(g6)))
	if xo == 0 {
		goto ip
	}
	Fn12725(m, ot)
	a = m.M
ip:
	goto hF
ih:
	Fn9645(m, bD)
	a = m.M
	goto E
ii:
	on = *(*int32)(unsafe.Add(a, uint32(ew)))
	if 1073741823 < on {
		goto E
	}
	oo = on + -1
	*(*int32)(unsafe.Add(a, uint32(ew))) = oo
	if oo != 0 {
		goto E
	}
	Fn2144(m, ew)
	a = m.M
	goto E
in:
	Fn9645(m, bE)
	a = m.M
	goto F
io:
	ox = *(*int32)(unsafe.Add(a, uint32(ex)))
	if 1073741823 < ox {
		goto F
	}
	oy = ox + -1
	*(*int32)(unsafe.Add(a, uint32(ex))) = oy
	if oy != 0 {
		goto F
	}
	Fn2144(m, ex)
	a = m.M
	goto F
cQ:
	Fn9645(m, bJ)
	a = m.M
	goto s
cR:
	oL = *(*int32)(unsafe.Add(a, uint32(ey)))
	if 1073741823 < oL {
		goto s
	}
	oM = oL + -1
	*(*int32)(unsafe.Add(a, uint32(ey))) = oM
	if oM != 0 {
		goto s
	}
	Fn2144(m, ey)
	a = m.M
	goto s
cw:
	Fn9645(m, bK)
	a = m.M
	goto q
cx:
	oX = *(*int32)(unsafe.Add(a, uint32(eA)))
	if 1073741823 < oX {
		goto q
	}
	oY = oX + -1
	*(*int32)(unsafe.Add(a, uint32(eA))) = oY
	if oY != 0 {
		goto q
	}
	Fn2144(m, eA)
	a = m.M
	goto q
cf:
	o5 = *(*int32)(unsafe.Add(a, uint32(eB)))
	if 1073741823 < o5 {
		goto L
	}
	o6 = o5 + -1
	*(*int32)(unsafe.Add(a, uint32(eB))) = o6
	if o6 != 0 {
		goto L
	}
	Fn2144(m, eB)
	a = m.M
	goto L
}
func Fn11496(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var I, sj, b, sk, sl, fY, sm, kc, h, cd, n, bt, kd, bu, bv, Y int32
	var J, fZ, sn, f0, so, bw, ce, f1, sp, Z, sq, dm, cf, sr, ke, f2 int32
	var ss, kf, st, cg, f3, su, bx, ch, f4, sv, aa, sw, dn, ci, sx, kg int32
	var f5, sy, kh, sz, cj, sA, f6, sB, by, ck, f7, sC, ab, sD, do, cl int32
	var sE, ki, f8, sF, kj, sG, bz, kk, dp, kl, km, sH, f9, sI, bA, cm int32
	var ga, sJ, ac, sK, dq, cn, sL, kn, gb, sM, ko, sN, co, sO, cp, bB int32
	var kp, bC, kq, gc, sP, kr, ks, kt, gd, ku, ge, ad, gf, sQ, sR, sS int32
	var kv, sT, kw, kx, sU, sV, gg, sW, bD, cq, gh, sX, ae, sY, dr, cr int32
	var sZ, ky, gi, s0, kz, s1, bE, kA, ds, gj, kB, s2, gk, s3, bF, cs int32
	var gl, s4, af, s5, dt, ct, s6, kC, gm, s7, kD, s8, cu, s9, cv, bG int32
	var kE, bH, kF, gn, ta, kG, kH, kI, gp, kJ, gq, ag, gr, tb, tc, kK int32
	var td, kL, kM, te, gs, tf, bI, cw, gt, tg, ah, th, du, cx, ti, kN int32
	var gu, tj, kO, tk, bJ, kP, dv, gv, kQ, tl, gw, tm, bK, cy, gx, tn int32
	var ai, to, dw, cz, tp, kR, gy, tq, kS, tr, cA, ts, cB, bL, kT, bM int32
	var kU, gz, tt, kV, kW, kX, gA, kY, gB, aj, gC, tu, tv, tw, kZ, tx int32
	var k0, k1, ty, gD, tz, bN, cC, gE, tA, ak, tB, dx, cD, tC, k2, gF int32
	var tD, k3, tE, bO, k4, dy, gG, k5, tF, gH, tG, bP, cE, gI, tH, al int32
	var tI, dz, cF, tJ, k6, gJ, tK, k7, tL, cG, tM, cH, bQ, k8, bR, k9 int32
	var gK, tN, la, lb, lc, gL, ld, gM, am, gN, tO, tP, tQ, le, gO, lf int32
	var dA, dB, tR, lg, lh, li, lj, lk, tS, tT, tU, tV, ll, lm, ln, lo int32
	var lp, lq, tW, tX, lr, ls, lt, lu, lv, lw, tY, tZ, lx, ly, lz, lA int32
	var lB, lC, t0, t1, lD, lE, lF, lG, lH, lI, lJ, lK, t2, g, t3, t4 int32
	var dC, t5, aN, gP, lL, t6, lM, gQ, t7, t8, t9, ua, ub, gR, lN, uc int32
	var lO, lP, lQ, lR, lS, lT, ud, ue, lU, lV, lW, lX, lY, lZ, uf, ug int32
	var l4, l5, l6, l7, l8, l9, uh, ui, ma, mb, mc, md, me, mf, uj, uk int32
	var gS, gT, gU, gV, dD, gW, mg, gX, gY, mh, mi, ul, um, gZ, g0, mj int32
	var un, uo, up, uq, ur, g1, us, ut, uu, uv, uw, ux, uy, uz, uA, uB int32
	var uC, uD, dE, g2, mk, ml, mm, g3, mn, mo, mp, dF, uE, uF, mq, g4 int32
	var uG, mr, dG, uH, aO, g5, ms, uI, mt, g6, uJ, uK, uL, uM, g7, mu int32
	var mv, mw, uN, uO, mx, k, f, d, cI, my, g8, g9, mz, dH, mA, dI int32
	var mB, dJ, dK, ha, hb, mC, mD, mE, mF, mG, dL, hc, hd, he, hf, mH int32
	var uP, uQ, uR, cJ, cK, c, bS, aP, K, cL, cM, e, cN, bT, L, cO int32
	var N, cP, cQ, cR, cS, y, hg, dM, uS, uT, hh, uU, hi, dN, uV, aQ int32
	var mI, uW, mJ, hj, uX, uY, uZ, u0, u1, u2, dO, u3, hk, dP, u4, aR int32
	var mK, u5, mL, hl, u6, u7, u8, u9, va, mM, hm, vb, mN, vc, vd, hn int32
	var ve, ho, dQ, vf, aS, mO, vg, mP, hp, vh, vi, vj, vk, vl, vm, vn int32
	var vo, hq, vp, hr, dR, vq, aT, mQ, vr, mR, hs, vs, vt, vu, vv, vw int32
	var ht, vx, vy, hu, vz, hv, dS, vA, aU, mS, vB, mT, hw, vC, vD, vE int32
	var vF, vG, hx, vH, vI, vJ, vK, vL, vM, vN, vO, hy, dT, vP, aV, mU int32
	var vQ, mV, hz, vR, vS, vT, vU, vV, vW, dU, vX, dV, vY, dW, vZ, dX int32
	var v0, dY, v1, dZ, hA, hB, hC, hD, hE, hF, mW, v2, bU, mX, o, hG int32
	var an, ao, ap, aq, ar, as, v3, at, z, A, B, C, D, E, mY, mZ int32
	var m0, m1, m2, m3, m4, m5, m6, hH, m7, m8, m9, na, nb, hI, nc, nd int32
	var hJ, ne, v4, hK, v5, hL, d0, v6, aW, nf, v7, ng, hM, v8, v9, wa int32
	var wb, wc, aX, wd, d1, bV, bW, bX, bY, we, aY, aZ, a0, F, wf, nh int32
	var wg, ni, u, d2, nj, hN, bZ, b0, d3, wh, wi, wj, nk, nl, hO, wk int32
	var wl, d4, wm, wn, nm, nn, hP, wo, wp, d5, wq, wr, ws, wt, no, np int32
	var hQ, wu, wv, d6, ww, wx, nq, nr, hR, wy, wz, d7, ns, nt, nu, hS int32
	var d8, wA, a1, nv, wB, nw, hT, wC, wD, wE, wF, d9, ea, hU, wG, hV int32
	var nx, wH, ny, nz, hW, wI, nA, nB, nC, nD, nE, nF, nG, wJ, hX, hY int32
	var v, cT, cU, cV, wK, b1, wL, wM, eb, wN, ec, wO, ed, wP, ee, nH int32
	var hZ, cW, ef, h0, h1, eg, h2, nI, h3, cX, eh, h4, nJ, wQ, wR, wS int32
	var wT, nK, nL, h5, wU, wV, ei, wW, wX, nM, nN, h6, wY, wZ, ej, h7 int32
	var nO, w0, au, w1, nP, nQ, nR, h8, ek, w2, a2, nS, w3, nT, h9, w4 int32
	var w5, w6, w7, el, em, ia, w8, ib, nU, w9, nV, xa, nW, nX, nY, nZ int32
	var n0, n1, ic, id, en, ie, xb, av, xc, n2, eo, ig, xd, aw, xe, xf int32
	var xg, n3, ih, ep, n4, xh, n5, xi, xj, n6, xk, xl, n7, ii, eq, n8 int32
	var xm, n9, xn, xo, oa, xp, cY, O, er, es, ij, xq, P, ob, et, oc int32
	var eu, xr, xs, od, xt, xu, oe, of, og, xv, ev, xw, a3, ik, oh, il int32
	var oi, xx, oj, im, in, xy, xz, xA, xB, xC, xD, io, ip, xE, xF, ok int32
	var ew, xG, xH, ex, ey, ax, ez, cZ, xI, eA, ol, eB, xJ, xK, om, xL int32
	var xM, on, oo, op, xN, eC, xO, a4, iq, oq, ir, or, xP, os, is, it int32
	var xQ, xR, xS, xT, xU, eD, xV, xW, xX, ot, eE, eF, xY, iu, xZ, iv int32
	var eG, x0, a5, ou, x1, ov, iw, x2, x3, x4, x5, x6, ix, ow, x7, x8 int32
	var x9, ya, yb, yc, ay, yd, ye, az, yf, aA, yg, eH, ox, eI, iy, yh int32
	var aB, yi, yj, r, yk, iz, eJ, iA, a6, iB, oy, eK, oz, iC, eL, oA int32
	var iD, oB, yl, ym, yn, yo, iE, oC, oD, oE, oF, c0, oG, iF, oH, iG int32
	var oI, yp, yq, yr, ys, oJ, oK, oL, oM, oN, oO, yt, s, yu, iH, eM int32
	var iI, a7, iJ, oP, eN, oQ, iK, eO, oR, iL, oS, yv, yw, yx, yy, iM int32
	var oT, oU, oV, oW, c1, oX, iN, oY, iO, oZ, yz, yA, yB, yC, o0, o1 int32
	var o2, o3, o4, o5, yD, c2, Q, eP, eQ, iP, yE, R, o6, eR, o7, eS int32
	var yF, yG, o8, yH, o9, yI, pa, pb, pc, yJ, eT, yK, a8, iQ, pd, iR int32
	var pe, yL, pf, iS, iT, yM, yN, yO, yP, yQ, yR, iU, iV, yS, yT, pg int32
	var eU, yU, yV, eV, eW, aC, eX, c3, yW, eY, ph, eZ, yX, yY, pi, yZ int32
	var pj, y0, pk, pl, pm, y1, e0, y2, a9, iW, pn, iX, po, y3, pp, iY int32
	var iZ, y4, y5, y6, y7, y8, e1, y9, za, zb, pq, e2, e3, zc, i0, zd int32
	var i1, e4, ze, ba, pr, zf, ps, i2, zg, zh, zi, zj, zk, i3, pt, zl int32
	var zm, zn, zo, zp, c4, c5, zq, aD, zr, zs, e5, i4, pu, pv, pw, px int32
	var py, pz, i5, e6, zt, bb, pA, zu, pB, i6, zv, zw, zx, zy, e7, e8 int32
	var i7, zz, i8, pC, zA, i9, pD, zB, pE, zC, ja, jb, e9, fa, jc, fb int32
	var jd, zD, zE, bc, je, pF, zF, pG, jf, zG, zH, zI, zJ, zK, b2, pH int32
	var pI, pJ, pK, pL, jg, zL, zM, jh, ji, jj, zN, fc, zO, bd, jk, pM int32
	var zP, pN, jl, zQ, zR, zS, zT, zU, jm, fd, pO, b3, b4, aE, aF, zV int32
	var zW, pP, jn, fe, jo, ff, jp, fg, jq, jr, S, js, pQ, zX, zY, pR int32
	var zZ, jt, z0, ju, fh, z1, be, pS, z2, pT, jv, z3, z4, z5, z6, z7 int32
	var pU, z8, z9, fi, pV, T, Aa, Ab, Ac, jw, jx, pW, Ad, Ae, pX, pY int32
	var pZ, Af, Ag, Ah, Ai, Aj, Ak, Al, Am, An, Ao, Ap, Aq, p0, p1, Ar int32
	var As, jy, p2, p3, p4, b5, p5, b6, p6, b7, p7, jz, jA, jB, p8, jC int32
	var p9, qa, l, qb, jD, c6, qc, At, qd, qe, qf, qg, Au, Av, qh, qi int32
	var jE, qj, Aw, qk, Ax, Ay, ql, qm, fj, qn, Az, AA, c7, AB, fk, qo int32
	var jF, AC, fl, AD, p, qp, c8, jG, AE, jH, qq, jI, qr, jJ, jK, AF int32
	var AG, jL, qs, jM, qt, jN, aG, AH, b8, qu, qv, qw, i, AI, qx, qy int32
	var qz, c9, AJ, qA, AK, AL, AM, AN, AO, fm, AP, qB, AQ, fn, AR, qC int32
	var qD, qE, da, AS, qF, AT, b9, AU, qG, AV, qH, qI, qJ, jO, qK, AW int32
	var qL, qM, qN, fo, qO, qP, qQ, qR, fp, db, qS, qT, AX, aH, AY, AZ int32
	var dc, A0, fq, A1, U, qU, qV, A2, jP, A3, t, dd, A4, A5, x, qW int32
	var jQ, qX, bf, qY, qZ, q0, A6, A7, A8, fr, A9, Ba, Bb, Bc, Bd, fs int32
	var Be, ft, q1, Bf, de, q2, fu, fv, G, fw, fx, fy, fz, fA, fB, fC int32
	var fD, fE, fF, fG, fH, fI, fJ, fK, Bg, Bh, Bi, H, q3, q, jR, jS int32
	var jT, q4, q5, q6, q7, q8, q9, jU, ra, rb, rc, rd, re, rf, rg, rh int32
	var Bj, Bk, Bl, Bm, jV, ri, rj, rk, V, rl, rm, rn, Bn, Bo, Bp, ro int32
	var Bq, rp, Br, jW, rq, rr, rs, W, rt, ru, rv, Bs, Bt, Bu, rw, Bv int32
	var rx, Bw, jX, Bx, fL, By, bg, jY, ry, Bz, rz, jZ, BA, BB, BC, BD int32
	var BE, df, bh, bi, aI, aJ, bj, bk, bl, bm, bn, bo, bp, BF, fM, fN int32
	var fO, fP, fQ, fR, fS, rA, X, rB, rC, rD, j, BG, rE, rF, rG, dg int32
	var BH, rH, BI, BJ, BK, BL, BM, fT, BN, rI, BO, fU, BP, rJ, rK, rL int32
	var dh, BQ, rM, BR, ca, BS, rN, BT, rO, rP, rQ, j0, rR, BU, rS, rT int32
	var j1, cb, fV, cc, BV, di, dj, aK, aL, BW, bq, aM, BX, w, BY, dk int32
	var dl, BZ, fW, B0, br, j2, rU, B1, rV, j3, B2, B3, B4, B5, rW, rX int32
	var rY, rZ int32
	var bs, j4, r0, fX, r1, r2, B6, B7, B8, B9, Ca, Cb, r3, r4, r5, j5 int64
	var Cc, Cd, Ce, Cf, Cg, Ch, Ci, Cj, Ck, Cl, Cm, Cn, Co, Cp, Cq, Cr int64
	var Cs, Ct, Cu, Cv, Cw, Cx, Cy, Cz, CA, CB, CC, CD, CE, CF, CG, CH int64
	var CI, CJ, CK, CL, CM, CN, CO, CP, CQ, CR, CS, CT, CU, CV, CW, CX int64
	var CY, CZ, C0, C1, C2, C3, C4, C5, C6, C7, C8, C9, Da, Db, Dc, Dd int64
	var De, Df, Dg, Dh, Di, Dj, Dk, Dl, Dm, Dn, Do, Dp, Dq, Dr, Ds, Dt int64
	var Du, Dv, Dw, Dx, Dy, Dz, DA, DB, DC, DD, DE, DF, DG, DH, DI, DJ int64
	var DK, DL, DM, DN, DO, DP, DQ, DR, DS, DT, DU, DV, DW, DX, DY, DZ int64
	var r6, D0, D1, D2, D3, D4, D5, D6, D7, D8, D9, Ea, Eb, r7, r8, r9 int64
	var sa, Ec, Ed, Ee, Ef, Eg, Eh, Ei, Ej, Ek, El, Em, En, Eo, Ep, Eq int64
	var Er, Es, Et, Eu, Ev, Ew, Ex, Ey, Ez, EA, EB, EC, ED, EE, EF, EG int64
	var EH, EI, EJ, EK, EL, EM, EN, EO, EP, EQ, ER, ES, ET, EU, EV, EW int64
	var sb, sc, EX, EY, EZ, E0, E1, E2, E3, E4, E5, E6, E7, E8, E9, Fa int64
	var Fb, Fc, Fd, sd, j6, Fe, Ff, Fg, Fh, Fi, Fj, Fk, Fl, Fm, Fn, Fo int64
	var Fp, Fq, Fr, j7, j8, se, Fs, Ft, Fu, Fv, Fw, j9, ka, kb, sf, sg int64
	var sh, si, Fx, Fy, Fz, FA, FB, FC, FD, FE, FF, FG, FH, FI, FJ int64
	_ = AB
	I = 0
	bs = 0
	sj = m.G0
	b = sj - 592
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = I
	j4 = 17179869184
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = j4
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = j4
	sk = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	sl = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+89)))
	fY = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+88)))
	sm = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+90)))
	*(*uint8)(unsafe.Add(a, uint32(b)+183)) = uint8(sm)
	*(*uint8)(unsafe.Add(a, uint32(b)+182)) = uint8(fY)
	*(*uint8)(unsafe.Add(a, uint32(b)+181)) = uint8(sl)
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = sk
	r0 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = r0
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = 4294967296
	*(*uint8)(unsafe.Add(a, uint32(b)+180)) = uint8(fY)
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = r0
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bs
	fX = 4
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = fX
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bs
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = fX
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bs
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = fX
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bs
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = fX
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bs
	r1 = -4294967296
	*(*int64)(unsafe.Add(a, uint32(b)+92)) = r1
	*(*int64)(unsafe.Add(a, uint32(b)+108)) = r1
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = l2
	*(*int64)(unsafe.Add(a, uint32(b)+164)) = 4294967297
	*(*uint8)(unsafe.Add(a, uint32(b)+180)) = uint8(fY)
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = b + 80
	kc = 1
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = kc
	r2 = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+292)) = r2
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = kc
	*(*int64)(unsafe.Add(a, uint32(b)+252)) = r2
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = j4
	B6 = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+260)) = B6
	B7 = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+268)) = B7
	h = b + 304
	cd = b + 308
	n = b + 260
	bt = b + 320
	kd = b + 292
	bu = b + 288
	bv = b + 348
	Y = b + 160
	J = I
	fZ = 4
as:
	Fn11567(m, b+188)
	a = m.M
	sn = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if sn == l3 {
		goto bu
	}
	f0 = b + 188
	so = m.G0
	bw = so - 16
	m.G0 = bw
	ce = *(*int32)(unsafe.Add(a, uint32(f0)+8))
	f1 = *(*int32)(unsafe.Add(a, uint32(f0)+4))
	sp = *(*int32)(unsafe.Add(a, uint32(f0)))
	Z = *(*int32)(unsafe.Add(a, uint32(sp)+80))
	*(*int32)(unsafe.Add(a, uint32(bw)+4)) = Z
	if Z == 0 {
		goto w
	}
	if uint32(Z) < uint32(ce) {
		goto bv
	}
	if Z == ce {
		goto w
	}
bw:
	Fn8634(m, f1, ce, Z, ce, 19779940)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
at:
	rZ = J + 1
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = rZ
	J = rZ
	fZ = rY
	goto as
au:
	Fx = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = Fx
	Fy = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = Fy
	Fz = *(*int64)(unsafe.Add(a, uint32(bt)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = Fz
	FA = *(*int64)(unsafe.Add(a, uint32(bt)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = FA
	BV = *(*int32)(unsafe.Add(a, uint32(bt)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = BV
	di = *(*int32)(unsafe.Add(a, uint32(b)+296))
	dj = *(*int32)(unsafe.Add(a, uint32(b)+292))
	if uint32(fV) < 2147483650 {
		goto av
	}
	switch fV + 2147483646 {
	default:
	case 1:
		goto bx
	case 2:
		goto by
	case 3:
		goto bz
	case 4:
		goto av
	}
	aK = Fn12723(m, 32)
	a = m.M
	if aK == 0 {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(aK)+12)) = cb
	*(*int32)(unsafe.Add(a, uint32(aK)+8)) = di
	*(*int32)(unsafe.Add(a, uint32(aK)+4)) = dj
	*(*int32)(unsafe.Add(a, uint32(aK))) = cc
	FB = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(aK)+16)) = FB
	FC = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(aK)+24)) = FC
	dk = aK
	dl = 2
k:
	BZ = *(*int32)(unsafe.Add(a, uint32(b)+240))
	if J != BZ {
		goto aw
	}
	fW = b + 240
	B0 = m.G0
	br = B0 - 16
	m.G0 = br
	j2 = 4
	rU = *(*int32)(unsafe.Add(a, uint32(fW)))
	B1 = *(*int32)(unsafe.Add(a, uint32(fW)+4))
	rV = rU << 1
	if uint32(j2) < uint32(rV) {
		goto bB
	}
	j3 = j2
bC:
	Fn12063(m, br+j2, rU, B1, j3, 4, 8)
	a = m.M
	B2 = *(*int32)(unsafe.Add(a, uint32(br)+4))
	if B2 != 1 {
		goto bD
	}
	B3 = *(*int32)(unsafe.Add(a, uint32(br)+8))
	B4 = *(*int32)(unsafe.Add(a, uint32(br)+12))
	Fn8633(m, B3, B4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
x:
	m.G0 = j1 + 592
	return
ax:
	Fn12726(m, rT)
	a = m.M
	j1 = rS
	goto x
ay:
	rB = *(*int32)(unsafe.Add(a, uint32(X)+32))
	rC = *(*int32)(unsafe.Add(a, uint32(X)+36))
	if rC == 0 {
		goto bE
	}
	rD = rC
	j = rB
bF:
	Fn11599(m, j)
	a = m.M
	BG = *(*int32)(unsafe.Add(a, uint32(j)))
	switch BG {
	default:
	case 1:
		goto bG
	case 2:
		goto bH
	case 4:
		goto bI
	case 5:
		goto bJ
	case 6:
		goto bK
	case 7:
		goto bL
	}
g:
	BS = *(*int32)(unsafe.Add(a, uint32(j+24)))
	Fn12726(m, BS)
	a = m.M
	rN = rD + -1
	if rN != 0 {
		rD = rN
		j = j + 28
		goto bF
	}
bE:
	BT = *(*int32)(unsafe.Add(a, uint32(X)+28))
	if BT != 0 {
		Fn12726(m, rB)
		a = m.M
	}
	rO = *(*int32)(unsafe.Add(a, uint32(X)+20))
	rP = *(*int32)(unsafe.Add(a, uint32(X)+24))
	if rP == 0 {
		goto bM
	}
	rQ = rP
	j0 = rO
bN:
	Fn11601(m, j0)
	a = m.M
	rR = rQ + -1
	if rR != 0 {
		rQ = rR
		j0 = j0 + 8
		goto bN
	}
bM:
	BU = *(*int32)(unsafe.Add(a, uint32(X)+16))
	if BU == 0 {
		j1 = X
		goto x
	}
	rS = X
	rT = rO
	goto ax
l:
	rA = *(*int32)(unsafe.Add(a, uint32(b)+232))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = rA
	sf = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = sf
	sg = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = sg
	sh = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = sh
	si = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = si
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = fM
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = fP
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = fR
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = fO
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = fN
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = si
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = sh
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = sg
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = sf
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = rA
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = fS
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = fQ
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	Fn11581(m, b+80)
	a = m.M
	X = b
	goto ay
a:
	BF = *(*int32)(unsafe.Add(a, uint32(b)+340))
	fM = bk
	fN = bl
	fO = bn
	fP = bo
	fQ = bp
	fR = bm
	fS = BF
	goto l
b:
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = bh
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = bj
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = aI
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = aJ
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = bi
	J = aI
	fZ = aJ
	goto as
az:
	if g2 == 0 {
		goto bO
	}
	mp = g2
	dF = g3
bP:
	uE = *(*int32)(unsafe.Add(a, uint32(dF)))
	if uE != 0 {
		uF = *(*int32)(unsafe.Add(a, uint32(dF+4)))
		Fn12726(m, uF)
		a = m.M
	}
	mq = mp + -1
	if mq != 0 {
		mp = mq
		dF = dF + 36
		goto bP
	}
bO:
	if mo != 0 {
		Fn12726(m, g3)
		a = m.M
	}
	Fn11581(m, b+80)
	a = m.M
	g4 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	uG = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if g4 != uG {
		goto aA
	}
	mr = 16
	dG = b + mr
	uH = m.G0
	aO = uH - mr
	m.G0 = aO
	g5 = 4
	ms = *(*int32)(unsafe.Add(a, uint32(dG)))
	uI = *(*int32)(unsafe.Add(a, uint32(dG)+4))
	mt = ms << 1
	if uint32(g5) < uint32(mt) {
		goto bQ
	}
	g6 = g5
bR:
	Fn12063(m, aO+g5, ms, uI, g6, 4, 8)
	a = m.M
	uJ = *(*int32)(unsafe.Add(a, uint32(aO)+4))
	if uJ != 1 {
		goto bS
	}
	uK = *(*int32)(unsafe.Add(a, uint32(aO)+8))
	uL = *(*int32)(unsafe.Add(a, uint32(aO)+12))
	Fn8633(m, uK, uL)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bT:
	Fn11121(m, 116, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bU:
	Fn8672(m, 19631636, 43, 19780144)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bV:
	Fn8672(m, 19631636, 43, 19780160)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bW:
	Fn8672(m, 19631636, 43, 19780144)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bX:
	Fn8672(m, 19631636, 43, 19780160)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bY:
	Fn8672(m, 19631636, 43, 19780144)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bZ:
	Fn8672(m, 19631636, 43, 19780160)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b0:
	Fn8672(m, 19631636, 43, 19780144)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b1:
	Fn8672(m, 19631636, 43, 19780160)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bu:
	um = *(*int32)(unsafe.Add(a, uint32(b)+272))
	*(*int32)(unsafe.Add(a, uint32(b)+584)) = um
	D0 = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = D0
	D1 = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = D1
	D2 = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = D2
	D3 = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = D3
	Fn11579(m, b+280, b+188, b+552)
	a = m.M
	gZ = *(*int32)(unsafe.Add(a, uint32(b)+288))
	g0 = *(*int32)(unsafe.Add(a, uint32(b)+284))
	mj = *(*int32)(unsafe.Add(a, uint32(b)+280))
	if mj == -1 {
		goto b2
	}
	D4 = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = D4
	D5 = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = D5
	D6 = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = D6
	D7 = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = D7
	un = *(*int32)(unsafe.Add(a, uint32(b)+336))
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = un
	uo = *(*int32)(unsafe.Add(a, uint32(b)+300))
	up = *(*int32)(unsafe.Add(a, uint32(b)+296))
	uq = *(*int32)(unsafe.Add(a, uint32(b)+292))
	ur = *(*int32)(unsafe.Add(a, uint32(b)+340))
	fM = uo
	fN = g0
	fO = gZ
	fP = up
	fQ = mj
	fR = uq
	fS = ur
	goto l
aB:
	gX = *(*int32)(unsafe.Add(a, uint32(b)+244))
	if J == 0 {
		goto b3
	}
	gY = gX
	mh = J
b4:
	Fn11578(m, gY)
	a = m.M
	mi = mh + -1
	if mi != 0 {
		gY = gY + 8
		mh = mi
		goto b4
	}
b3:
	ul = *(*int32)(unsafe.Add(a, uint32(b)+240))
	if ul != 0 {
		Fn12726(m, gX)
		a = m.M
	}
	if dD != -1 {
		fM = gS
		fN = gT
		fO = gU
		fP = gV
		fQ = dD
		fR = gW
		fS = mg
		goto l
	}
	g2 = gS
	mk = gT
	ml = gX
	mm = gU
	g3 = gV
	mn = dD
	r7 = r6
	mo = gW
	goto az
b5:
	DW = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = DW
	DX = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = DX
	DY = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = DY
	DZ = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = DZ
	uk = *(*int32)(unsafe.Add(a, uint32(b)+584))
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = uk
	gS = lE
	gT = lI
	gU = lH
	gV = lF
	dD = lJ
	r6 = bs
	gW = lG
	mg = lD
	goto aB
b6:
	ui = *(*int32)(unsafe.Add(a, uint32(b)+272))
	*(*int32)(unsafe.Add(a, uint32(b)+584)) = ui
	DK = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = DK
	DL = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = DL
	DM = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = DM
	DN = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = DN
	Fn11577(m, b+280, b+188, b+552)
	a = m.M
	DO = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = DO
	DP = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = DP
	ma = *(*int32)(unsafe.Add(a, uint32(b)+300))
	mb = *(*int32)(unsafe.Add(a, uint32(b)+296))
	mc = *(*int32)(unsafe.Add(a, uint32(b)+292))
	md = *(*int32)(unsafe.Add(a, uint32(b)+288))
	me = *(*int32)(unsafe.Add(a, uint32(b)+284))
	mf = *(*int32)(unsafe.Add(a, uint32(b)+280))
	if mf == -1 {
		goto b7
	}
	uj = *(*int32)(unsafe.Add(a, uint32(b)+336))
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = uj
	DQ = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = DQ
	DR = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = DR
	DS = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = DS
	DT = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = DT
	bk = ma
	bl = me
	bm = mc
	bn = md
	bo = mb
	bp = mf
	goto a
b8:
	ug = *(*int32)(unsafe.Add(a, uint32(b)+272))
	*(*int32)(unsafe.Add(a, uint32(b)+584)) = ug
	Dy = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = Dy
	Dz = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = Dz
	DA = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = DA
	DB = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = DB
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = 5
	Fn11576(m, b+280, b+188, b+552, b+484)
	a = m.M
	DC = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = DC
	DD = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = DD
	l4 = *(*int32)(unsafe.Add(a, uint32(b)+300))
	l5 = *(*int32)(unsafe.Add(a, uint32(b)+296))
	l6 = *(*int32)(unsafe.Add(a, uint32(b)+292))
	l7 = *(*int32)(unsafe.Add(a, uint32(b)+288))
	l8 = *(*int32)(unsafe.Add(a, uint32(b)+284))
	l9 = *(*int32)(unsafe.Add(a, uint32(b)+280))
	if l9 == -1 {
		goto b9
	}
	uh = *(*int32)(unsafe.Add(a, uint32(b)+336))
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = uh
	DE = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = DE
	DF = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = DF
	DG = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = DG
	DH = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = DH
	bk = l4
	bl = l8
	bm = l6
	bn = l7
	bo = l5
	bp = l9
	goto a
ca:
	ue = *(*int32)(unsafe.Add(a, uint32(b)+272))
	*(*int32)(unsafe.Add(a, uint32(b)+584)) = ue
	Dm = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = Dm
	Dn = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = Dn
	Do = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = Do
	Dp = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = Dp
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = 4
	Fn11576(m, b+280, b+188, b+552, b+484)
	a = m.M
	Dq = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = Dq
	Dr = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = Dr
	lU = *(*int32)(unsafe.Add(a, uint32(b)+300))
	lV = *(*int32)(unsafe.Add(a, uint32(b)+296))
	lW = *(*int32)(unsafe.Add(a, uint32(b)+292))
	lX = *(*int32)(unsafe.Add(a, uint32(b)+288))
	lY = *(*int32)(unsafe.Add(a, uint32(b)+284))
	lZ = *(*int32)(unsafe.Add(a, uint32(b)+280))
	if lZ == -1 {
		goto cb
	}
	uf = *(*int32)(unsafe.Add(a, uint32(b)+336))
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = uf
	Ds = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = Ds
	Dt = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = Dt
	Du = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = Du
	Dv = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = Dv
	bk = lU
	bl = lY
	bm = lW
	bn = lX
	bo = lV
	bp = lZ
	goto a
cc:
	uc = *(*int32)(unsafe.Add(a, uint32(b)+272))
	*(*int32)(unsafe.Add(a, uint32(b)+584)) = uc
	Da = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = Da
	Db = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = Db
	Dc = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = Dc
	Dd = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = Dd
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = 3
	Fn11576(m, b+280, b+188, b+552, b+484)
	a = m.M
	De = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = De
	Df = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = Df
	lO = *(*int32)(unsafe.Add(a, uint32(b)+300))
	lP = *(*int32)(unsafe.Add(a, uint32(b)+296))
	lQ = *(*int32)(unsafe.Add(a, uint32(b)+292))
	lR = *(*int32)(unsafe.Add(a, uint32(b)+288))
	lS = *(*int32)(unsafe.Add(a, uint32(b)+284))
	lT = *(*int32)(unsafe.Add(a, uint32(b)+280))
	if lT == -1 {
		goto cd
	}
	ud = *(*int32)(unsafe.Add(a, uint32(b)+336))
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = ud
	Dg = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = Dg
	Dh = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = Dh
	Di = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = Di
	Dj = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = Dj
	bk = lO
	bl = lS
	bm = lQ
	bn = lR
	bo = lP
	bp = lT
	goto a
ce:
	Fn11574(m, b+280, b+188)
	a = m.M
	CM = *(*int64)(unsafe.Add(a, uint32(cd)))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = CM
	CN = *(*int64)(unsafe.Add(a, uint32(cd)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = CN
	CO = *(*int64)(unsafe.Add(a, uint32(cd)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = CO
	CP = *(*int64)(unsafe.Add(a, uint32(cd)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = CP
	t1 = *(*int32)(unsafe.Add(a, uint32(cd)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+584)) = t1
	lD = *(*int32)(unsafe.Add(a, uint32(b)+344))
	lE = *(*int32)(unsafe.Add(a, uint32(b)+304))
	lF = *(*int32)(unsafe.Add(a, uint32(b)+300))
	lG = *(*int32)(unsafe.Add(a, uint32(b)+296))
	lH = *(*int32)(unsafe.Add(a, uint32(b)+292))
	lI = *(*int32)(unsafe.Add(a, uint32(b)+288))
	lJ = *(*int32)(unsafe.Add(a, uint32(b)+284))
	lK = *(*int32)(unsafe.Add(a, uint32(b)+280))
	if lK == -2 {
		goto b5
	}
	CQ = *(*int64)(unsafe.Add(a, uint32(bv)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = CQ
	CR = *(*int64)(unsafe.Add(a, uint32(bv)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = CR
	CS = *(*int64)(unsafe.Add(a, uint32(bv)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = CS
	CT = *(*int64)(unsafe.Add(a, uint32(bv)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = CT
	CU = *(*int64)(unsafe.Add(a, uint32(bv)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = CU
	CV = *(*int64)(unsafe.Add(a, uint32(bv)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = CV
	CW = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = CW
	CX = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = CX
	CY = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = CY
	CZ = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = CZ
	t2 = *(*int32)(unsafe.Add(a, uint32(b)+584))
	*(*int32)(unsafe.Add(a, uint32(b)+480)) = t2
	g = Fn12723(m, 116)
	a = m.M
	if g == 0 {
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = lE
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = lF
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = lG
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = lH
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = lI
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = lJ
	*(*int32)(unsafe.Add(a, uint32(g))) = lK
	C0 = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(g)+28)) = C0
	C1 = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(g)+36)) = C1
	C2 = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(g)+44)) = C2
	C3 = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(g)+52)) = C3
	t3 = *(*int32)(unsafe.Add(a, uint32(b)+480))
	*(*int32)(unsafe.Add(a, uint32(g)+60)) = t3
	*(*int32)(unsafe.Add(a, uint32(g)+64)) = lD
	C4 = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(g)+108)) = C4
	C5 = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(g)+100)) = C5
	C6 = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(g)+92)) = C6
	C7 = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(g)+84)) = C7
	C8 = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(g)+76)) = C8
	C9 = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(g)+68)) = C9
	t4 = *(*int32)(unsafe.Add(a, uint32(b)+240))
	if J != t4 {
		gR = fZ
		goto aC
	}
	dC = b + 240
	t5 = m.G0
	aN = t5 - 16
	m.G0 = aN
	gP = 4
	lL = *(*int32)(unsafe.Add(a, uint32(dC)))
	t6 = *(*int32)(unsafe.Add(a, uint32(dC)+4))
	lM = lL << 1
	if uint32(gP) < uint32(lM) {
		goto cf
	}
	gQ = gP
cg:
	Fn12063(m, aN+gP, lL, t6, gQ, 4, 8)
	a = m.M
	t7 = *(*int32)(unsafe.Add(a, uint32(aN)+4))
	if t7 != 1 {
		goto ch
	}
	t8 = *(*int32)(unsafe.Add(a, uint32(aN)+8))
	t9 = *(*int32)(unsafe.Add(a, uint32(aN)+12))
	Fn8633(m, t8, t9)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ci:
	tZ = *(*int32)(unsafe.Add(a, uint32(b)+272))
	*(*int32)(unsafe.Add(a, uint32(b)+584)) = tZ
	CA = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = CA
	CB = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = CB
	CC = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = CC
	CD = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = CD
	Fn11573(m, b+280, b+188, b+552)
	a = m.M
	CE = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = CE
	CF = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = CF
	lx = *(*int32)(unsafe.Add(a, uint32(b)+300))
	ly = *(*int32)(unsafe.Add(a, uint32(b)+296))
	lz = *(*int32)(unsafe.Add(a, uint32(b)+292))
	lA = *(*int32)(unsafe.Add(a, uint32(b)+288))
	lB = *(*int32)(unsafe.Add(a, uint32(b)+284))
	lC = *(*int32)(unsafe.Add(a, uint32(b)+280))
	if lC == -1 {
		goto cj
	}
	t0 = *(*int32)(unsafe.Add(a, uint32(b)+336))
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = t0
	CG = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = CG
	CH = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = CH
	CI = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = CI
	CJ = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = CJ
	bk = lx
	bl = lB
	bm = lz
	bn = lA
	bo = ly
	bp = lC
	goto a
ck:
	tX = *(*int32)(unsafe.Add(a, uint32(b)+272))
	*(*int32)(unsafe.Add(a, uint32(b)+584)) = tX
	Co = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = Co
	Cp = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = Cp
	Cq = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = Cq
	Cr = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = Cr
	Fn11572(m, b+280, b+188, b+552)
	a = m.M
	Cs = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = Cs
	Ct = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = Ct
	lr = *(*int32)(unsafe.Add(a, uint32(b)+300))
	ls = *(*int32)(unsafe.Add(a, uint32(b)+296))
	lt = *(*int32)(unsafe.Add(a, uint32(b)+292))
	lu = *(*int32)(unsafe.Add(a, uint32(b)+288))
	lv = *(*int32)(unsafe.Add(a, uint32(b)+284))
	lw = *(*int32)(unsafe.Add(a, uint32(b)+280))
	if lw == -1 {
		goto cl
	}
	tY = *(*int32)(unsafe.Add(a, uint32(b)+336))
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = tY
	Cu = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = Cu
	Cv = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = Cv
	Cw = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = Cw
	Cx = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = Cx
	bk = lr
	bl = lv
	bm = lt
	bn = lu
	bo = ls
	bp = lw
	goto a
cm:
	tV = *(*int32)(unsafe.Add(a, uint32(b)+272))
	*(*int32)(unsafe.Add(a, uint32(b)+584)) = tV
	Cc = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = Cc
	Cd = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = Cd
	Ce = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = Ce
	Cf = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = Cf
	Fn11571(m, b+280, b+188, b+552)
	a = m.M
	Cg = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = Cg
	Ch = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = Ch
	ll = *(*int32)(unsafe.Add(a, uint32(b)+300))
	lm = *(*int32)(unsafe.Add(a, uint32(b)+296))
	ln = *(*int32)(unsafe.Add(a, uint32(b)+292))
	lo = *(*int32)(unsafe.Add(a, uint32(b)+288))
	lp = *(*int32)(unsafe.Add(a, uint32(b)+284))
	lq = *(*int32)(unsafe.Add(a, uint32(b)+280))
	if lq == -1 {
		goto cn
	}
	tW = *(*int32)(unsafe.Add(a, uint32(b)+336))
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = tW
	Ci = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = Ci
	Cj = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = Cj
	Ck = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = Ck
	Cl = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = Cl
	bk = ll
	bl = lp
	bm = ln
	bn = lo
	bo = lm
	bp = lq
	goto a
aD:
	f3 = b + 188
	su = m.G0
	bx = su - 16
	m.G0 = bx
	ch = *(*int32)(unsafe.Add(a, uint32(f3)+8))
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)+4))
	sv = *(*int32)(unsafe.Add(a, uint32(f3)))
	aa = *(*int32)(unsafe.Add(a, uint32(sv)+80))
	*(*int32)(unsafe.Add(a, uint32(bx)+4)) = aa
	if aa == 0 {
		goto y
	}
	if uint32(aa) < uint32(ch) {
		goto co
	}
	if aa == ch {
		goto y
	}
cp:
	Fn8634(m, f4, ch, aa, ch, 19779940)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cq:
	switch cg + -123 {
	case 0:
		goto b6
	case 1:
		goto ci
	default:
		goto aD
	}
cr:
	switch cg + -40 {
	case 0:
		goto cm
	case 1:
		goto ck
	case 2:
		goto ca
	case 3:
		goto b8
	case 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 47, 48, 49, 50:
		goto aD
	case 23:
		goto cc
	case 51:
		goto ce
	default:
		goto cq
	}
w:
	if Z == ce {
		goto cs
	}
	dm = f1 + Z
	cf = int32(*(*int8)(unsafe.Add(a, uint32(dm))))
	if cf <= -1 {
		goto ct
	}
	cg = cf & 255
z:
	m.G0 = bw + 16
	goto cr
bv:
	sq = int32(*(*int8)(unsafe.Add(a, uint32(f1+Z))))
	if sq < -64 {
		goto bw
	}
	goto w
cu:
	st = int32(*(*uint8)(unsafe.Add(a, uint32(dm)+3)))
	cg = kf<<6 | st&63 | f2<<18&1835008
	goto z
cs:
	*(*int64)(unsafe.Add(a, uint32(bw)+8)) = base.I64_extend_i32_u(int32(4630))<<32 | base.I64_extend_i32_u(bw+4)
	Fn8594(m, 16778016, bw+8, 19779956)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ct:
	sr = int32(*(*uint8)(unsafe.Add(a, uint32(dm)+1)))
	ke = sr & 63
	f2 = cf & 31
	if !(4294967263 < uint32(cf)) {
		cg = f2<<6 | ke
		goto z
	}
	ss = int32(*(*uint8)(unsafe.Add(a, uint32(dm)+2)))
	kf = ke<<6 | ss&63
	if 4294967280 <= uint32(cf) {
		goto cu
	}
	cg = kf | f2<<12
	goto z
cv:
	Fn11570(m, b+280, b+188)
	a = m.M
	lg = *(*int32)(unsafe.Add(a, uint32(b)+300))
	lh = *(*int32)(unsafe.Add(a, uint32(b)+288))
	li = *(*int32)(unsafe.Add(a, uint32(b)+284))
	lj = *(*int32)(unsafe.Add(a, uint32(b)+280))
	if lj == -1 {
		cb = lg
		fV = li
		cc = lh
		goto au
	}
	r3 = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = r3
	r4 = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = r4
	r5 = *(*int64)(unsafe.Add(a, uint32(bt)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = r5
	j5 = *(*int64)(unsafe.Add(a, uint32(bt)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = j5
	lk = *(*int32)(unsafe.Add(a, uint32(bt)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = lk
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = r3
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = r4
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = lk
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = j5
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = r5
	tS = *(*int32)(unsafe.Add(a, uint32(b)+296))
	tT = *(*int32)(unsafe.Add(a, uint32(b)+292))
	tU = *(*int32)(unsafe.Add(a, uint32(b)+340))
	gS = lg
	gT = li
	gU = lh
	gV = tS
	dD = lj
	r6 = j5
	gW = tT
	mg = tU
	goto aB
m:
	tR = *(*int32)(unsafe.Add(a, uint32(b)+288))
	cb = dA
	fV = dB
	cc = tR
	goto au
cw:
	ty = *(*int32)(unsafe.Add(a, uint32(b)+160))
	gD = b + 188
	tz = m.G0
	bN = tz - 16
	m.G0 = bN
	cC = *(*int32)(unsafe.Add(a, uint32(gD)+8))
	gE = *(*int32)(unsafe.Add(a, uint32(gD)+4))
	tA = *(*int32)(unsafe.Add(a, uint32(gD)))
	ak = *(*int32)(unsafe.Add(a, uint32(tA)+80))
	*(*int32)(unsafe.Add(a, uint32(bN)+4)) = ak
	if ak == 0 {
		goto A
	}
	if uint32(ak) < uint32(cC) {
		goto cx
	}
	if ak == cC {
		goto A
	}
cy:
	Fn8634(m, gE, cC, ak, cC, 19779940)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cz:
	te = *(*int32)(unsafe.Add(a, uint32(b)+160))
	gs = b + 188
	tf = m.G0
	bI = tf - 16
	m.G0 = bI
	cw = *(*int32)(unsafe.Add(a, uint32(gs)+8))
	gt = *(*int32)(unsafe.Add(a, uint32(gs)+4))
	tg = *(*int32)(unsafe.Add(a, uint32(gs)))
	ah = *(*int32)(unsafe.Add(a, uint32(tg)+80))
	*(*int32)(unsafe.Add(a, uint32(bI)+4)) = ah
	if ah == 0 {
		goto B
	}
	if uint32(ah) < uint32(cw) {
		goto cA
	}
	if ah == cw {
		goto B
	}
cB:
	Fn8634(m, gt, cw, ah, cw, 19779940)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cC:
	sV = *(*int32)(unsafe.Add(a, uint32(b)+160))
	gg = b + 188
	sW = m.G0
	bD = sW - 16
	m.G0 = bD
	cq = *(*int32)(unsafe.Add(a, uint32(gg)+8))
	gh = *(*int32)(unsafe.Add(a, uint32(gg)+4))
	sX = *(*int32)(unsafe.Add(a, uint32(gg)))
	ae = *(*int32)(unsafe.Add(a, uint32(sX)+80))
	*(*int32)(unsafe.Add(a, uint32(bD)+4)) = ae
	if ae == 0 {
		goto C
	}
	if uint32(ae) < uint32(cq) {
		goto cD
	}
	if ae == cq {
		goto C
	}
cE:
	Fn8634(m, gh, cq, ae, cq, 19779940)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cF:
	sA = *(*int32)(unsafe.Add(a, uint32(b)+160))
	f6 = b + 188
	sB = m.G0
	by = sB - 16
	m.G0 = by
	ck = *(*int32)(unsafe.Add(a, uint32(f6)+8))
	f7 = *(*int32)(unsafe.Add(a, uint32(f6)+4))
	sC = *(*int32)(unsafe.Add(a, uint32(f6)))
	ab = *(*int32)(unsafe.Add(a, uint32(sC)+80))
	*(*int32)(unsafe.Add(a, uint32(by)+4)) = ab
	if ab == 0 {
		goto D
	}
	if uint32(ab) < uint32(ck) {
		goto cG
	}
	if ab == ck {
		goto D
	}
cH:
	Fn8634(m, f7, ck, ab, ck, 19779940)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cI:
	switch base.I32_rotl(cj+-36, int32(31)) {
	case 0:
		goto cw
	default:
		goto cF
	case 5:
		goto cC
	case 28:
		goto cv
	case 29:
		goto cz
	}
y:
	if aa == ch {
		goto cJ
	}
	dn = f4 + aa
	ci = int32(*(*int8)(unsafe.Add(a, uint32(dn))))
	if ci <= -1 {
		goto cK
	}
	cj = ci & 255
E:
	m.G0 = bx + 16
	goto cI
co:
	sw = int32(*(*int8)(unsafe.Add(a, uint32(f4+aa))))
	if sw < -64 {
		goto cp
	}
	goto y
cL:
	sz = int32(*(*uint8)(unsafe.Add(a, uint32(dn)+3)))
	cj = kh<<6 | sz&63 | f5<<18&1835008
	goto E
cJ:
	*(*int64)(unsafe.Add(a, uint32(bx)+8)) = base.I64_extend_i32_u(int32(4630))<<32 | base.I64_extend_i32_u(bx+4)
	Fn8594(m, 16778016, bx+8, 19779956)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cK:
	sx = int32(*(*uint8)(unsafe.Add(a, uint32(dn)+1)))
	kg = sx & 63
	f5 = ci & 31
	if !(4294967263 < uint32(ci)) {
		cj = f5<<6 | kg
		goto E
	}
	sy = int32(*(*uint8)(unsafe.Add(a, uint32(dn)+2)))
	kh = kg<<6 | sy&63
	if 4294967280 <= uint32(ci) {
		goto cL
	}
	cj = kh | f5<<12
	goto E
F:
	kl = dp + sA
	if uint32(kl) < uint32(dp) {
		goto b1
	}
	km = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if km == -1 {
		goto b0
	}
	sH = *(*int32)(unsafe.Add(a, uint32(b)+164))
	f9 = b + 188
	sI = m.G0
	bA = sI - 16
	m.G0 = bA
	cm = *(*int32)(unsafe.Add(a, uint32(f9)+8))
	ga = *(*int32)(unsafe.Add(a, uint32(f9)+4))
	sJ = *(*int32)(unsafe.Add(a, uint32(f9)))
	ac = *(*int32)(unsafe.Add(a, uint32(sJ)+80))
	*(*int32)(unsafe.Add(a, uint32(bA)+4)) = ac
	if ac == 0 {
		goto G
	}
	if uint32(ac) < uint32(cm) {
		goto cM
	}
	if ac == cm {
		goto G
	}
cN:
	Fn8634(m, ga, cm, ac, cm, 19779940)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cO:
	if 2048 <= uint32(bz) {
		goto cP
	}
	dp = 2
	goto F
cQ:
	if 128 <= uint32(bz) {
		goto cO
	}
	dp = 1
	goto F
D:
	if ab == ck {
		goto cR
	}
	do = f7 + ab
	cl = int32(*(*int8)(unsafe.Add(a, uint32(do))))
	if cl <= -1 {
		goto cS
	}
	bz = cl & 255
H:
	m.G0 = by + 16
	goto cQ
cG:
	sD = int32(*(*int8)(unsafe.Add(a, uint32(f7+ab))))
	if sD < -64 {
		goto cH
	}
	goto D
cT:
	sG = int32(*(*uint8)(unsafe.Add(a, uint32(do)+3)))
	bz = kj<<6 | sG&63 | f8<<18&1835008
	goto H
cR:
	*(*int64)(unsafe.Add(a, uint32(by)+8)) = base.I64_extend_i32_u(int32(4630))<<32 | base.I64_extend_i32_u(by+4)
	Fn8594(m, 16778016, by+8, 19779956)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cS:
	sE = int32(*(*uint8)(unsafe.Add(a, uint32(do)+1)))
	ki = sE & 63
	f8 = cl & 31
	if !(4294967263 < uint32(cl)) {
		bz = f8<<6 | ki
		goto H
	}
	sF = int32(*(*uint8)(unsafe.Add(a, uint32(do)+2)))
	kj = ki<<6 | sF&63
	if 4294967280 <= uint32(cl) {
		goto cT
	}
	bz = kj | f8<<12
	goto H
cP:
	if uint32(bz) < 65536 {
		goto cU
	}
	kk = 4
cV:
	dp = kk
	goto F
cU:
	kk = 3
	goto cV
cW:
	sO = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	*(*int32)(unsafe.Add(a, uint32(kd)+8)) = sO
	B8 = *(*int64)(unsafe.Add(a, uint32(Y)))
	*(*int64)(unsafe.Add(a, uint32(kd))) = B8
	cp = b + 188
	bB = *(*int32)(unsafe.Add(a, uint32(cp)))
	kp = *(*int32)(unsafe.Add(a, uint32(bB)+80))
	bC = *(*int32)(unsafe.Add(a, uint32(cp)+8))
	if kp == bC {
		goto n
	}
	kq = *(*int32)(unsafe.Add(a, uint32(bB)+88))
	gc = *(*int32)(unsafe.Add(a, uint32(bB)+84))
	sP = Fn11568(m, cp)
	a = m.M
	if sP != 10 {
		goto cX
	}
	if gc == -1 {
		goto cY
	}
	kr = 1
	ks = kr
	kt = gc + kr
cZ:
	gd = Fn11568(m, cp)
	a = m.M
	if 128 <= uint32(gd) {
		goto c0
	}
	ge = 1
aE:
	*(*int32)(unsafe.Add(a, uint32(bB)+88)) = ks
	*(*int32)(unsafe.Add(a, uint32(bB)+84)) = kt
	ad = ge + kp
	*(*int32)(unsafe.Add(a, uint32(bB)+80)) = ad
	gf = *(*int32)(unsafe.Add(a, uint32(cp)+4))
	if ad == 0 {
		goto I
	}
	if uint32(ad) < uint32(bC) {
		goto c1
	}
	if ad == bC {
		goto I
	}
c2:
	Fn8634(m, gf, bC, ad, bC, 19779876)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
G:
	if ac == cm {
		goto c3
	}
	dq = ga + ac
	cn = int32(*(*int8)(unsafe.Add(a, uint32(dq))))
	if cn <= -1 {
		goto c4
	}
	co = cn & 255
J:
	m.G0 = bA + 16
	goto cW
cM:
	sK = int32(*(*int8)(unsafe.Add(a, uint32(ga+ac))))
	if sK < -64 {
		goto cN
	}
	goto G
c5:
	sN = int32(*(*uint8)(unsafe.Add(a, uint32(dq)+3)))
	co = ko<<6 | sN&63 | gb<<18&1835008
	goto J
c3:
	*(*int64)(unsafe.Add(a, uint32(bA)+8)) = base.I64_extend_i32_u(int32(4630))<<32 | base.I64_extend_i32_u(bA+4)
	Fn8594(m, 16778016, bA+8, 19779956)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c4:
	sL = int32(*(*uint8)(unsafe.Add(a, uint32(dq)+1)))
	kn = sL & 63
	gb = cn & 31
	if !(4294967263 < uint32(cn)) {
		co = gb<<6 | kn
		goto J
	}
	sM = int32(*(*uint8)(unsafe.Add(a, uint32(dq)+2)))
	ko = kn<<6 | sM&63
	if 4294967280 <= uint32(cn) {
		goto c5
	}
	co = ko | gb<<12
	goto J
c6:
	sS = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+316)) = uint8(sS)
	kv = 1
	sT = base.B2i32(co == 10)
	if co == 10 {
		goto c7
	}
	kw = km + kv
c8:
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = kw
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = sH + sT
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = kl
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = cj
	kx = -2147483646
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = kx
	sU = *(*int32)(unsafe.Add(a, uint32(b)+300))
	dA = sU
	dB = kx
	goto m
n:
	goto c6
cY:
	Fn8624(m, 19779860)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cX:
	if kq != -1 {
		ks = kq + 1
		kt = gc
		goto cZ
	}
	Fn8624(m, 19779892)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c0:
	if !(2048 <= uint32(gd)) {
		ge = 2
		goto aE
	}
	if uint32(gd) < 65536 {
		goto c9
	}
	ku = 4
da:
	ge = ku
	goto aE
c9:
	ku = 3
	goto da
I:
	if ad == bC {
		goto n
	}
	sR = int32(*(*int8)(unsafe.Add(a, uint32(gf+ad))))
	if -1 < sR {
		goto n
	}
	goto n
c1:
	sQ = int32(*(*int8)(unsafe.Add(a, uint32(gf+ad))))
	if sQ < -64 {
		goto c2
	}
	goto I
c7:
	kw = kv
	goto c8
K:
	gj = ds + sV
	if uint32(gj) < uint32(ds) {
		goto bZ
	}
	kB = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if kB == -1 {
		goto bY
	}
	s2 = *(*int32)(unsafe.Add(a, uint32(b)+164))
	gk = b + 188
	s3 = m.G0
	bF = s3 - 16
	m.G0 = bF
	cs = *(*int32)(unsafe.Add(a, uint32(gk)+8))
	gl = *(*int32)(unsafe.Add(a, uint32(gk)+4))
	s4 = *(*int32)(unsafe.Add(a, uint32(gk)))
	af = *(*int32)(unsafe.Add(a, uint32(s4)+80))
	*(*int32)(unsafe.Add(a, uint32(bF)+4)) = af
	if af == 0 {
		goto L
	}
	if uint32(af) < uint32(cs) {
		goto db
	}
	if af == cs {
		goto L
	}
dc:
	Fn8634(m, gl, cs, af, cs, 19779940)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dd:
	if 2048 <= uint32(bE) {
		goto de
	}
	ds = 2
	goto K
df:
	if 128 <= uint32(bE) {
		goto dd
	}
	ds = 1
	goto K
C:
	if ae == cq {
		goto dg
	}
	dr = gh + ae
	cr = int32(*(*int8)(unsafe.Add(a, uint32(dr))))
	if cr <= -1 {
		goto dh
	}
	bE = cr & 255
M:
	m.G0 = bD + 16
	goto df
cD:
	sY = int32(*(*int8)(unsafe.Add(a, uint32(gh+ae))))
	if sY < -64 {
		goto cE
	}
	goto C
di:
	s1 = int32(*(*uint8)(unsafe.Add(a, uint32(dr)+3)))
	bE = kz<<6 | s1&63 | gi<<18&1835008
	goto M
dg:
	*(*int64)(unsafe.Add(a, uint32(bD)+8)) = base.I64_extend_i32_u(int32(4630))<<32 | base.I64_extend_i32_u(bD+4)
	Fn8594(m, 16778016, bD+8, 19779956)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dh:
	sZ = int32(*(*uint8)(unsafe.Add(a, uint32(dr)+1)))
	ky = sZ & 63
	gi = cr & 31
	if !(4294967263 < uint32(cr)) {
		bE = gi<<6 | ky
		goto M
	}
	s0 = int32(*(*uint8)(unsafe.Add(a, uint32(dr)+2)))
	kz = ky<<6 | s0&63
	if 4294967280 <= uint32(cr) {
		goto di
	}
	bE = kz | gi<<12
	goto M
de:
	if uint32(bE) < 65536 {
		goto dj
	}
	kA = 4
dk:
	ds = kA
	goto K
dj:
	kA = 3
	goto dk
dl:
	s9 = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	*(*int32)(unsafe.Add(a, uint32(bu)+8)) = s9
	B9 = *(*int64)(unsafe.Add(a, uint32(Y)))
	*(*int64)(unsafe.Add(a, uint32(bu))) = B9
	cv = b + 188
	bG = *(*int32)(unsafe.Add(a, uint32(cv)))
	kE = *(*int32)(unsafe.Add(a, uint32(bG)+80))
	bH = *(*int32)(unsafe.Add(a, uint32(cv)+8))
	if kE == bH {
		goto o
	}
	kF = *(*int32)(unsafe.Add(a, uint32(bG)+88))
	gn = *(*int32)(unsafe.Add(a, uint32(bG)+84))
	ta = Fn11568(m, cv)
	a = m.M
	if ta != 10 {
		goto dm
	}
	if gn == -1 {
		goto dn
	}
	kG = 1
	kH = kG
	kI = gn + kG
do:
	gp = Fn11568(m, cv)
	a = m.M
	if 128 <= uint32(gp) {
		goto dp
	}
	gq = 1
aF:
	*(*int32)(unsafe.Add(a, uint32(bG)+88)) = kH
	*(*int32)(unsafe.Add(a, uint32(bG)+84)) = kI
	ag = gq + kE
	*(*int32)(unsafe.Add(a, uint32(bG)+80)) = ag
	gr = *(*int32)(unsafe.Add(a, uint32(cv)+4))
	if ag == 0 {
		goto N
	}
	if uint32(ag) < uint32(bH) {
		goto dq
	}
	if ag == bH {
		goto N
	}
dr:
	Fn8634(m, gr, bH, ag, bH, 19779876)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
L:
	if af == cs {
		goto ds
	}
	dt = gl + af
	ct = int32(*(*int8)(unsafe.Add(a, uint32(dt))))
	if ct <= -1 {
		goto dt
	}
	cu = ct & 255
O:
	m.G0 = bF + 16
	goto dl
db:
	s5 = int32(*(*int8)(unsafe.Add(a, uint32(gl+af))))
	if s5 < -64 {
		goto dc
	}
	goto L
du:
	s8 = int32(*(*uint8)(unsafe.Add(a, uint32(dt)+3)))
	cu = kD<<6 | s8&63 | gm<<18&1835008
	goto O
ds:
	*(*int64)(unsafe.Add(a, uint32(bF)+8)) = base.I64_extend_i32_u(int32(4630))<<32 | base.I64_extend_i32_u(bF+4)
	Fn8594(m, 16778016, bF+8, 19779956)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dt:
	s6 = int32(*(*uint8)(unsafe.Add(a, uint32(dt)+1)))
	kC = s6 & 63
	gm = ct & 31
	if !(4294967263 < uint32(ct)) {
		cu = gm<<6 | kC
		goto O
	}
	s7 = int32(*(*uint8)(unsafe.Add(a, uint32(dt)+2)))
	kD = kC<<6 | s7&63
	if 4294967280 <= uint32(ct) {
		goto du
	}
	cu = kD | gm<<12
	goto O
dv:
	kK = 1
	td = base.B2i32(cu == 10)
	if cu == 10 {
		goto dw
	}
	kL = kB + kK
dx:
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = kL
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = s2 + td
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = gj
	kM = -2147483644
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = kM
	dA = gj
	dB = kM
	goto m
o:
	goto dv
dn:
	Fn8624(m, 19779860)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dm:
	if kF != -1 {
		kH = kF + 1
		kI = gn
		goto do
	}
	Fn8624(m, 19779892)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dp:
	if !(2048 <= uint32(gp)) {
		gq = 2
		goto aF
	}
	if uint32(gp) < 65536 {
		goto dy
	}
	kJ = 4
dz:
	gq = kJ
	goto aF
dy:
	kJ = 3
	goto dz
N:
	if ag == bH {
		goto o
	}
	tc = int32(*(*int8)(unsafe.Add(a, uint32(gr+ag))))
	if -1 < tc {
		goto o
	}
	goto o
dq:
	tb = int32(*(*int8)(unsafe.Add(a, uint32(gr+ag))))
	if tb < -64 {
		goto dr
	}
	goto N
dw:
	kL = kK
	goto dx
P:
	gv = dv + te
	if uint32(gv) < uint32(dv) {
		goto bX
	}
	kQ = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if kQ == -1 {
		goto bW
	}
	tl = *(*int32)(unsafe.Add(a, uint32(b)+164))
	gw = b + 188
	tm = m.G0
	bK = tm - 16
	m.G0 = bK
	cy = *(*int32)(unsafe.Add(a, uint32(gw)+8))
	gx = *(*int32)(unsafe.Add(a, uint32(gw)+4))
	tn = *(*int32)(unsafe.Add(a, uint32(gw)))
	ai = *(*int32)(unsafe.Add(a, uint32(tn)+80))
	*(*int32)(unsafe.Add(a, uint32(bK)+4)) = ai
	if ai == 0 {
		goto Q
	}
	if uint32(ai) < uint32(cy) {
		goto dA
	}
	if ai == cy {
		goto Q
	}
dB:
	Fn8634(m, gx, cy, ai, cy, 19779940)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dC:
	if 2048 <= uint32(bJ) {
		goto dD
	}
	dv = 2
	goto P
dE:
	if 128 <= uint32(bJ) {
		goto dC
	}
	dv = 1
	goto P
B:
	if ah == cw {
		goto dF
	}
	du = gt + ah
	cx = int32(*(*int8)(unsafe.Add(a, uint32(du))))
	if cx <= -1 {
		goto dG
	}
	bJ = cx & 255
R:
	m.G0 = bI + 16
	goto dE
cA:
	th = int32(*(*int8)(unsafe.Add(a, uint32(gt+ah))))
	if th < -64 {
		goto cB
	}
	goto B
dH:
	tk = int32(*(*uint8)(unsafe.Add(a, uint32(du)+3)))
	bJ = kO<<6 | tk&63 | gu<<18&1835008
	goto R
dF:
	*(*int64)(unsafe.Add(a, uint32(bI)+8)) = base.I64_extend_i32_u(int32(4630))<<32 | base.I64_extend_i32_u(bI+4)
	Fn8594(m, 16778016, bI+8, 19779956)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dG:
	ti = int32(*(*uint8)(unsafe.Add(a, uint32(du)+1)))
	kN = ti & 63
	gu = cx & 31
	if !(4294967263 < uint32(cx)) {
		bJ = gu<<6 | kN
		goto R
	}
	tj = int32(*(*uint8)(unsafe.Add(a, uint32(du)+2)))
	kO = kN<<6 | tj&63
	if 4294967280 <= uint32(cx) {
		goto dH
	}
	bJ = kO | gu<<12
	goto R
dD:
	if uint32(bJ) < 65536 {
		goto dI
	}
	kP = 4
dJ:
	dv = kP
	goto P
dI:
	kP = 3
	goto dJ
dK:
	ts = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	*(*int32)(unsafe.Add(a, uint32(bu)+8)) = ts
	Ca = *(*int64)(unsafe.Add(a, uint32(Y)))
	*(*int64)(unsafe.Add(a, uint32(bu))) = Ca
	cB = b + 188
	bL = *(*int32)(unsafe.Add(a, uint32(cB)))
	kT = *(*int32)(unsafe.Add(a, uint32(bL)+80))
	bM = *(*int32)(unsafe.Add(a, uint32(cB)+8))
	if kT == bM {
		goto p
	}
	kU = *(*int32)(unsafe.Add(a, uint32(bL)+88))
	gz = *(*int32)(unsafe.Add(a, uint32(bL)+84))
	tt = Fn11568(m, cB)
	a = m.M
	if tt != 10 {
		goto dL
	}
	if gz == -1 {
		goto dM
	}
	kV = 1
	kW = kV
	kX = gz + kV
dN:
	gA = Fn11568(m, cB)
	a = m.M
	if 128 <= uint32(gA) {
		goto dO
	}
	gB = 1
aG:
	*(*int32)(unsafe.Add(a, uint32(bL)+88)) = kW
	*(*int32)(unsafe.Add(a, uint32(bL)+84)) = kX
	aj = gB + kT
	*(*int32)(unsafe.Add(a, uint32(bL)+80)) = aj
	gC = *(*int32)(unsafe.Add(a, uint32(cB)+4))
	if aj == 0 {
		goto S
	}
	if uint32(aj) < uint32(bM) {
		goto dP
	}
	if aj == bM {
		goto S
	}
dQ:
	Fn8634(m, gC, bM, aj, bM, 19779876)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	if ai == cy {
		goto dR
	}
	dw = gx + ai
	cz = int32(*(*int8)(unsafe.Add(a, uint32(dw))))
	if cz <= -1 {
		goto dS
	}
	cA = cz & 255
T:
	m.G0 = bK + 16
	goto dK
dA:
	to = int32(*(*int8)(unsafe.Add(a, uint32(gx+ai))))
	if to < -64 {
		goto dB
	}
	goto Q
dT:
	tr = int32(*(*uint8)(unsafe.Add(a, uint32(dw)+3)))
	cA = kS<<6 | tr&63 | gy<<18&1835008
	goto T
dR:
	*(*int64)(unsafe.Add(a, uint32(bK)+8)) = base.I64_extend_i32_u(int32(4630))<<32 | base.I64_extend_i32_u(bK+4)
	Fn8594(m, 16778016, bK+8, 19779956)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dS:
	tp = int32(*(*uint8)(unsafe.Add(a, uint32(dw)+1)))
	kR = tp & 63
	gy = cz & 31
	if !(4294967263 < uint32(cz)) {
		cA = gy<<6 | kR
		goto T
	}
	tq = int32(*(*uint8)(unsafe.Add(a, uint32(dw)+2)))
	kS = kR<<6 | tq&63
	if 4294967280 <= uint32(cz) {
		goto dT
	}
	cA = kS | gy<<12
	goto T
dU:
	tw = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+312)) = uint8(tw)
	kZ = 1
	tx = base.B2i32(cA == 10)
	if cA == 10 {
		goto dV
	}
	k0 = kQ + kZ
dW:
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = k0
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = tl + tx
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = gv
	k1 = -2147483645
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = k1
	dA = gv
	dB = k1
	goto m
p:
	goto dU
dM:
	Fn8624(m, 19779860)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dL:
	if kU != -1 {
		kW = kU + 1
		kX = gz
		goto dN
	}
	Fn8624(m, 19779892)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dO:
	if !(2048 <= uint32(gA)) {
		gB = 2
		goto aG
	}
	if uint32(gA) < 65536 {
		goto dX
	}
	kY = 4
dY:
	gB = kY
	goto aG
dX:
	kY = 3
	goto dY
S:
	if aj == bM {
		goto p
	}
	tv = int32(*(*int8)(unsafe.Add(a, uint32(gC+aj))))
	if -1 < tv {
		goto p
	}
	goto p
dP:
	tu = int32(*(*int8)(unsafe.Add(a, uint32(gC+aj))))
	if tu < -64 {
		goto dQ
	}
	goto S
dV:
	k0 = kZ
	goto dW
U:
	gG = dy + ty
	if uint32(gG) < uint32(dy) {
		goto bV
	}
	k5 = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if k5 == -1 {
		goto bU
	}
	tF = *(*int32)(unsafe.Add(a, uint32(b)+164))
	gH = b + 188
	tG = m.G0
	bP = tG - 16
	m.G0 = bP
	cE = *(*int32)(unsafe.Add(a, uint32(gH)+8))
	gI = *(*int32)(unsafe.Add(a, uint32(gH)+4))
	tH = *(*int32)(unsafe.Add(a, uint32(gH)))
	al = *(*int32)(unsafe.Add(a, uint32(tH)+80))
	*(*int32)(unsafe.Add(a, uint32(bP)+4)) = al
	if al == 0 {
		goto V
	}
	if uint32(al) < uint32(cE) {
		goto dZ
	}
	if al == cE {
		goto V
	}
d0:
	Fn8634(m, gI, cE, al, cE, 19779940)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d1:
	if 2048 <= uint32(bO) {
		goto d2
	}
	dy = 2
	goto U
d3:
	if 128 <= uint32(bO) {
		goto d1
	}
	dy = 1
	goto U
A:
	if ak == cC {
		goto d4
	}
	dx = gE + ak
	cD = int32(*(*int8)(unsafe.Add(a, uint32(dx))))
	if cD <= -1 {
		goto d5
	}
	bO = cD & 255
W:
	m.G0 = bN + 16
	goto d3
cx:
	tB = int32(*(*int8)(unsafe.Add(a, uint32(gE+ak))))
	if tB < -64 {
		goto cy
	}
	goto A
d6:
	tE = int32(*(*uint8)(unsafe.Add(a, uint32(dx)+3)))
	bO = k3<<6 | tE&63 | gF<<18&1835008
	goto W
d4:
	*(*int64)(unsafe.Add(a, uint32(bN)+8)) = base.I64_extend_i32_u(int32(4630))<<32 | base.I64_extend_i32_u(bN+4)
	Fn8594(m, 16778016, bN+8, 19779956)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d5:
	tC = int32(*(*uint8)(unsafe.Add(a, uint32(dx)+1)))
	k2 = tC & 63
	gF = cD & 31
	if !(4294967263 < uint32(cD)) {
		bO = gF<<6 | k2
		goto W
	}
	tD = int32(*(*uint8)(unsafe.Add(a, uint32(dx)+2)))
	k3 = k2<<6 | tD&63
	if 4294967280 <= uint32(cD) {
		goto d6
	}
	bO = k3 | gF<<12
	goto W
d2:
	if uint32(bO) < 65536 {
		goto d7
	}
	k4 = 4
d8:
	dy = k4
	goto U
d7:
	k4 = 3
	goto d8
d9:
	tM = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	*(*int32)(unsafe.Add(a, uint32(bu)+8)) = tM
	Cb = *(*int64)(unsafe.Add(a, uint32(Y)))
	*(*int64)(unsafe.Add(a, uint32(bu))) = Cb
	cH = b + 188
	bQ = *(*int32)(unsafe.Add(a, uint32(cH)))
	k8 = *(*int32)(unsafe.Add(a, uint32(bQ)+80))
	bR = *(*int32)(unsafe.Add(a, uint32(cH)+8))
	if k8 == bR {
		goto q
	}
	k9 = *(*int32)(unsafe.Add(a, uint32(bQ)+88))
	gK = *(*int32)(unsafe.Add(a, uint32(bQ)+84))
	tN = Fn11568(m, cH)
	a = m.M
	if tN != 10 {
		goto ea
	}
	if gK == -1 {
		goto eb
	}
	la = 1
	lb = la
	lc = gK + la
ec:
	gL = Fn11568(m, cH)
	a = m.M
	if 128 <= uint32(gL) {
		goto ed
	}
	gM = 1
aH:
	*(*int32)(unsafe.Add(a, uint32(bQ)+88)) = lb
	*(*int32)(unsafe.Add(a, uint32(bQ)+84)) = lc
	am = gM + k8
	*(*int32)(unsafe.Add(a, uint32(bQ)+80)) = am
	gN = *(*int32)(unsafe.Add(a, uint32(cH)+4))
	if am == 0 {
		goto X
	}
	if uint32(am) < uint32(bR) {
		goto ee
	}
	if am == bR {
		goto X
	}
ef:
	Fn8634(m, gN, bR, am, bR, 19779876)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
V:
	if al == cE {
		goto eg
	}
	dz = gI + al
	cF = int32(*(*int8)(unsafe.Add(a, uint32(dz))))
	if cF <= -1 {
		goto eh
	}
	cG = cF & 255
Y:
	m.G0 = bP + 16
	goto d9
dZ:
	tI = int32(*(*int8)(unsafe.Add(a, uint32(gI+al))))
	if tI < -64 {
		goto d0
	}
	goto V
ei:
	tL = int32(*(*uint8)(unsafe.Add(a, uint32(dz)+3)))
	cG = k7<<6 | tL&63 | gJ<<18&1835008
	goto Y
eg:
	*(*int64)(unsafe.Add(a, uint32(bP)+8)) = base.I64_extend_i32_u(int32(4630))<<32 | base.I64_extend_i32_u(bP+4)
	Fn8594(m, 16778016, bP+8, 19779956)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
eh:
	tJ = int32(*(*uint8)(unsafe.Add(a, uint32(dz)+1)))
	k6 = tJ & 63
	gJ = cF & 31
	if !(4294967263 < uint32(cF)) {
		cG = gJ<<6 | k6
		goto Y
	}
	tK = int32(*(*uint8)(unsafe.Add(a, uint32(dz)+2)))
	k7 = k6<<6 | tK&63
	if 4294967280 <= uint32(cF) {
		goto ei
	}
	cG = k7 | gJ<<12
	goto Y
ej:
	tQ = base.B2i32(cG == 10)
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = tF + tQ
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = gG
	le = -2147483645
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = le
	gO = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+312)) = uint8(gO)
	if cG == 10 {
		goto ek
	}
	lf = k5 + gO
el:
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = lf
	dA = gG
	dB = le
	goto m
q:
	goto ej
eb:
	Fn8624(m, 19779860)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ea:
	if k9 != -1 {
		lb = k9 + 1
		lc = gK
		goto ec
	}
	Fn8624(m, 19779892)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ed:
	if !(2048 <= uint32(gL)) {
		gM = 2
		goto aH
	}
	if uint32(gL) < 65536 {
		goto em
	}
	ld = 4
en:
	gM = ld
	goto aH
em:
	ld = 3
	goto en
X:
	if am == bR {
		goto q
	}
	tP = int32(*(*int8)(unsafe.Add(a, uint32(gN+am))))
	if -1 < tP {
		goto q
	}
	goto q
ee:
	tO = int32(*(*int8)(unsafe.Add(a, uint32(gN+am))))
	if tO < -64 {
		goto ef
	}
	goto X
ek:
	lf = gO
	goto el
cn:
	Cm = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(n))) = Cm
	Cn = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = Cn
	bh = ll
	bi = lp
	aI = ln
	aJ = lo
	bj = lm
	goto b
cl:
	Cy = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(n))) = Cy
	Cz = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = Cz
	bh = lr
	bi = lv
	aI = lt
	aJ = lu
	bj = ls
	goto b
cj:
	CK = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(n))) = CK
	CL = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = CL
	bh = lx
	bi = lB
	aI = lz
	aJ = lA
	bj = ly
	goto b
aC:
	lN = gR + J<<3
	*(*int32)(unsafe.Add(a, uint32(lN)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(lN))) = 7
	rY = gR
	goto at
eo:
	ub = *(*int32)(unsafe.Add(a, uint32(b)+244))
	gR = ub
	goto aC
cf:
	gQ = lM
	goto cg
ch:
	ua = *(*int32)(unsafe.Add(a, uint32(aN)+8))
	*(*int32)(unsafe.Add(a, uint32(dC))) = gQ
	*(*int32)(unsafe.Add(a, uint32(dC)+4)) = ua
	m.G0 = aN + 16
	goto eo
cd:
	Dk = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(n))) = Dk
	Dl = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = Dl
	bh = lO
	bi = lS
	aI = lQ
	aJ = lR
	bj = lP
	goto b
cb:
	Dw = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(n))) = Dw
	Dx = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = Dx
	bh = lU
	bi = lY
	aI = lW
	aJ = lX
	bj = lV
	goto b
b9:
	DI = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(n))) = DI
	DJ = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = DJ
	bh = l4
	bi = l8
	aI = l6
	aJ = l7
	bj = l5
	goto b
b7:
	DU = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(n))) = DU
	DV = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = DV
	bh = ma
	bi = me
	aI = mc
	aJ = md
	bj = mb
	goto b
b2:
	*(*int32)(unsafe.Add(a, uint32(b)+500)) = gZ
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = g0
	Fn11580(m, b+280, b+188, b+496)
	a = m.M
	g1 = *(*int32)(unsafe.Add(a, uint32(b)+280))
	if g1 != -1 {
		D8 = *(*int64)(unsafe.Add(a, uint32(b)+304))
		*(*int64)(unsafe.Add(a, uint32(b)+200)) = D8
		D9 = *(*int64)(unsafe.Add(a, uint32(b)+312))
		*(*int64)(unsafe.Add(a, uint32(b)+208)) = D9
		Ea = *(*int64)(unsafe.Add(a, uint32(b)+320))
		*(*int64)(unsafe.Add(a, uint32(b)+216)) = Ea
		Eb = *(*int64)(unsafe.Add(a, uint32(b)+328))
		*(*int64)(unsafe.Add(a, uint32(b)+224)) = Eb
		us = *(*int32)(unsafe.Add(a, uint32(b)+336))
		*(*int32)(unsafe.Add(a, uint32(b)+232)) = us
		ut = *(*int32)(unsafe.Add(a, uint32(b)+300))
		uu = *(*int32)(unsafe.Add(a, uint32(b)+296))
		uv = *(*int32)(unsafe.Add(a, uint32(b)+292))
		uw = *(*int32)(unsafe.Add(a, uint32(b)+288))
		ux = *(*int32)(unsafe.Add(a, uint32(b)+284))
		uy = *(*int32)(unsafe.Add(a, uint32(b)+340))
		Fn11578(m, b+496)
		a = m.M
		fM = ut
		fN = ux
		fO = uw
		fP = uu
		fQ = g1
		fR = uv
		fS = uy
		goto l
	}
	uz = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if uz == 0 {
		uA = *(*int32)(unsafe.Add(a, uint32(b)+92))
		*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
		uB = *(*int32)(unsafe.Add(a, uint32(b)+88))
		uC = *(*int32)(unsafe.Add(a, uint32(b)+84))
		*(*int64)(unsafe.Add(a, uint32(b)+84)) = 17179869184
		g2 = uA
		mk = g0
		ml = h
		mm = gZ
		g3 = uB
		mn = g1
		r7 = bs
		mo = uC
		goto az
	}
	uD = m.G0
	dE = uD - 16
	m.G0 = dE
	*(*int64)(unsafe.Add(a, uint32(dE))) = base.I64_extend_i32_u(int32(4667))<<32 | base.I64_extend_i32_u(dE+15)
	Fn8594(m, 16780778, dE, 19781388)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aA:
	g7 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	mu = 3
	mv = g7 + g4<<(uint(mu)%32)
	*(*int32)(unsafe.Add(a, uint32(mv)+4)) = mm
	*(*int32)(unsafe.Add(a, uint32(mv))) = mk
	mw = g4 + 1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = mw
	uN = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+83)))
	uO = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+76)))
	mx = 0
	k = l0
	f = l1
	d = b
	cI = g7
	my = ml
	g8 = n
	g9 = mx
	mz = b + 284
	dH = b + 568
	mA = mn
	r8 = r7
	dI = mx
	mB = b + 412
	dJ = l1 + 77
	dK = g7 + mw<<(uint(mu)%32)
	ha = uN
	hb = uO
	mC = I
ep:
	mD = d + 536
	if dI != 8 {
		goto eq
	}
	dL = mD
	hc = 0
	hd = g9
	he = cI
	hf = 8
aI:
	*(*int32)(unsafe.Add(a, uint32(dL))) = hc
	mH = *(*int32)(unsafe.Add(a, uint32(d)+536))
	if mH == 0 {
		goto er
	}
	uP = *(*int32)(unsafe.Add(a, uint32(d)+496))
	uQ = int32(*(*uint16)(unsafe.Add(a, uint32(dJ)+4)))
	*(*uint16)(unsafe.Add(a, uint32(dH)+4)) = uint16(uQ)
	uR = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(dH))) = uR
	*(*uint8)(unsafe.Add(a, uint32(d)+575)) = uint8(hb)
	r9 = 4
	*(*int64)(unsafe.Add(a, uint32(d)+560)) = r9
	sa = 0
	*(*int64)(unsafe.Add(a, uint32(d)+552)) = sa
	*(*uint8)(unsafe.Add(a, uint32(d)+574)) = uint8(ha)
	Ec = *(*int64)(unsafe.Add(a, uint32(mH)))
	*(*int64)(unsafe.Add(a, uint32(d)+516)) = Ec
	*(*int32)(unsafe.Add(a, uint32(d)+512)) = d + 552
	*(*int64)(unsafe.Add(a, uint32(d)+400)) = 17179869184
	*(*int64)(unsafe.Add(a, uint32(d)+416)) = r9
	*(*int64)(unsafe.Add(a, uint32(d)+408)) = sa
	cJ = k
	cK = f
	c = d
	bS = 4
	aP = uP
	K = g8
	cL = hd
	cM = he
	e = mz
	cN = dH
	bT = 0
	L = mA
	Ed = r8
	cO = hf
	N = mB
	cP = dJ
	cQ = dK
	cR = ha
	cS = hb
	y = mC
aJ:
	hg = aP + 4
	dM = *(*int32)(unsafe.Add(a, uint32(hg)))
	uS = *(*int32)(unsafe.Add(a, uint32(aP)))
	switch uS + -7 {
	case 0:
		goto es
	case 1:
		goto et
	case 2:
		goto eu
	case 3:
		goto ev
	case 4:
		goto ew
	default:
		aY = K
		aZ = L
		a0 = y
	}
aK:
	F = *(*int32)(unsafe.Add(a, uint32(hg)))
	wf = *(*int32)(unsafe.Add(a, uint32(aP)))
	switch wf + -7 {
	case 0:
		goto ex
	case 1:
		goto ey
	case 2:
		goto ez
	case 3:
		goto eA
	case 4:
		goto eB
	default:
		b3 = bS
		b4 = aY
		aE = aZ
		aF = a0
	}
r:
	zV = *(*int32)(unsafe.Add(a, uint32(aP)))
	zW = *(*int32)(unsafe.Add(a, uint32(hg)))
	Fn11595(m, c+280, c+512, zV, zW)
	a = m.M
	pP = *(*int32)(unsafe.Add(a, uint32(c)+280))
	if pP != -1 {
		fu = cJ
		fv = cK
		G = c
		fw = pP
		fx = b3
		fy = b4
		fz = cL
		fA = cM
		fB = e
		fC = cN
		fD = aE
		fE = cO
		fF = N
		fG = cP
		fH = cQ
		fI = cR
		fJ = cS
		fK = aF
		goto s
	}
	jn = *(*int32)(unsafe.Add(a, uint32(c)+408))
	if jn == 0 {
		qM = b3
		qN = b4
		goto eC
	}
	fe = *(*int32)(unsafe.Add(a, uint32(c)+404))
	jo = jn * 20
	ff = jn
eD:
	jp = ff + -1
	fg = fe + jo
	jq = *(*int32)(unsafe.Add(a, uint32(fg+-4)))
	jr = *(*int32)(unsafe.Add(a, uint32(fg+-8)))
	S = fg + -20
	js = *(*int32)(unsafe.Add(a, uint32(S)))
	pQ = *(*int32)(unsafe.Add(a, uint32(fg+-16)))
	switch pQ {
	default:
	case 2:
		goto eE
	case 3:
		goto eF
	}
aL:
	zX = *(*int32)(unsafe.Add(a, uint32(js)))
	zY = *(*int32)(unsafe.Add(a, uint32(js+4)))
	Fn11595(m, c+280, c+512, zX, zY)
	a = m.M
	pR = *(*int32)(unsafe.Add(a, uint32(c)+280))
	if pR != -1 {
		fu = cJ
		fv = cK
		G = c
		fw = pR
		fx = fe
		fy = S
		fz = cL
		fA = cM
		fB = e
		fC = cN
		fD = aE
		fE = cO
		fF = N
		fG = cP
		fH = cQ
		fI = cR
		fJ = cS
		fK = aF
		goto s
	}
	if jp != 0 {
		jo = jo + -20
		ff = jp
		goto eD
	}
	qM = fe
	qN = S
eC:
	fo = *(*int32)(unsafe.Add(a, uint32(c)+552))
	if 2147483647 <= uint32(fo) {
		goto eG
	}
	qO = *(*int32)(unsafe.Add(a, uint32(c)+564))
	*(*int32)(unsafe.Add(a, uint32(c)+280)) = qO
	qP = 1
	*(*int32)(unsafe.Add(a, uint32(c)+552)) = fo + qP
	if qO != qP {
		goto eH
	}
	*(*int32)(unsafe.Add(a, uint32(c)+552)) = fo
	if fo != 0 {
		goto eI
	}
	qQ = 0
	*(*int32)(unsafe.Add(a, uint32(c)+564)) = qQ
	qR = -1
	*(*int32)(unsafe.Add(a, uint32(c)+552)) = qR
	fp = *(*int32)(unsafe.Add(a, uint32(c)+560))
	db = *(*int32)(unsafe.Add(a, uint32(fp)))
	*(*int32)(unsafe.Add(a, uint32(c)+552)) = qQ
	if db == qR {
		goto eJ
	}
	Fm = *(*int64)(unsafe.Add(a, uint32(fp)+4))
	*(*int64)(unsafe.Add(a, uint32(e))) = Fm
	Fn = *(*int64)(unsafe.Add(a, uint32(fp)+12))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = Fn
	Fo = *(*int64)(unsafe.Add(a, uint32(fp)+20))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = Fo
	*(*int32)(unsafe.Add(a, uint32(c)+280)) = db
	qS = db + -7
	if uint32(db) < uint32(qS) {
		goto eK
	}
	qT = qS
eL:
	switch qT {
	case 0:
		goto eM
	case 1:
		goto eN
	default:
	}
	*(*int64)(unsafe.Add(a, uint32(c)+80)) = base.I64_extend_i32_u(int32(4955))<<32 | base.I64_extend_i32_u(c+280)
	AX = m.G0
	aH = AX - 32
	m.G0 = aH
	*(*int32)(unsafe.Add(a, uint32(aH)+16)) = c + 80
	*(*int32)(unsafe.Add(a, uint32(aH)+12)) = 16779315
	AY = 1
	*(*uint16)(unsafe.Add(a, uint32(aH)+28)) = uint16(AY)
	*(*int32)(unsafe.Add(a, uint32(aH)+24)) = 19779252
	*(*int32)(unsafe.Add(a, uint32(aH)+20)) = aH + 12
	Fn11145(m, aH+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
eO:
	goto aA
bQ:
	g6 = mt
	goto bR
bS:
	uM = *(*int32)(unsafe.Add(a, uint32(aO)+8))
	*(*int32)(unsafe.Add(a, uint32(dG))) = g6
	*(*int32)(unsafe.Add(a, uint32(dG)+4)) = uM
	m.G0 = aO + 16
	goto eO
aM:
	Bj = *(*int32)(unsafe.Add(a, uint32(q)+400))
	if Bj != 0 {
		Bk = *(*int32)(unsafe.Add(a, uint32(q)+404))
		Fn12726(m, Bk)
		a = m.M
	}
	Bl = *(*int32)(unsafe.Add(a, uint32(q)+412))
	if Bl != 0 {
		Bm = *(*int32)(unsafe.Add(a, uint32(q)+416))
		Fn12726(m, Bm)
		a = m.M
	}
	if jT == -1 {
		goto eP
	}
	*(*int64)(unsafe.Add(a, uint32(H)+44)) = kb
	*(*int64)(unsafe.Add(a, uint32(H)+36)) = j9
	*(*int32)(unsafe.Add(a, uint32(H)+32)) = jR
	*(*int64)(unsafe.Add(a, uint32(H)+24)) = ka
	*(*int32)(unsafe.Add(a, uint32(H)+20)) = jS
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = -1
	*(*int64)(unsafe.Add(a, uint32(H))) = 0
	*(*int64)(unsafe.Add(a, uint32(H)+12)) = base.I64_extend_i32_u(jU)<<32 | base.I64_extend_i32_u(jT)
	jV = q + 552
	ri = *(*int32)(unsafe.Add(a, uint32(jV)+8))
	rj = *(*int32)(unsafe.Add(a, uint32(jV)+12))
	if rj == 0 {
		goto eQ
	}
	rk = rj
	V = ri
eR:
	rl = *(*int32)(unsafe.Add(a, uint32(V)))
	rm = rl + -7
	if uint32(rl) < uint32(rm) {
		goto eS
	}
	rn = rm
eT:
	switch rn {
	case 0:
		goto eU
	case 1:
		goto eV
	case 2:
		goto eW
	case 3:
		goto eX
	default:
	}
t:
	rp = rk + -1
	if rp != 0 {
		rk = rp
		V = V + 28
		goto eR
	}
eQ:
	Br = *(*int32)(unsafe.Add(a, uint32(jV)+4))
	if Br == 0 {
		goto eY
	}
	Fn12725(m, ri)
	a = m.M
eY:
	X = q
	goto ay
s:
	Fu = *(*int64)(unsafe.Add(a, uint32(G)+312))
	Fv = *(*int64)(unsafe.Add(a, uint32(G)+304))
	Bg = *(*int32)(unsafe.Add(a, uint32(G)+300))
	Fw = *(*int64)(unsafe.Add(a, uint32(G)+292))
	Bh = *(*int32)(unsafe.Add(a, uint32(G)+288))
	Bi = *(*int32)(unsafe.Add(a, uint32(G)+284))
	H = fu
	q3 = fv
	q = G
	jR = Bg
	jS = Bh
	jT = fw
	j9 = Fv
	q4 = fx
	q5 = fy
	q6 = fz
	q7 = fA
	q8 = fB
	q9 = fC
	jU = Bi
	ra = fD
	ka = Fw
	kb = Fu
	rb = fE
	rc = fF
	rd = fG
	re = fH
	rf = fI
	rg = fJ
	rh = fK
	goto aM
eZ:
	Fn11121(m, 20, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e0:
	qL = 4
	Fn11121(m, qL, qL)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e1:
	Fn11121(m, 8, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e2:
	Fn8571(m, 4, p4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aN:
	base.Wasm_trap_unreachable()
	for {
	}
er:
	pV = *(*int32)(unsafe.Add(a, uint32(d)+32))
	T = *(*int32)(unsafe.Add(a, uint32(d)+36))
	Aa = int32(*(*uint8)(unsafe.Add(a, uint32(f)+68)))
	Ab = int32(*(*uint8)(unsafe.Add(a, uint32(f)+67)))
	Ac = int32(*(*uint8)(unsafe.Add(a, uint32(f)+66)))
	jw = int32(*(*uint8)(unsafe.Add(a, uint32(f)+60)))
	if jw == 255 {
		goto aO
	}
	if jw == 2 {
		goto aO
	}
	jx = *(*int32)(unsafe.Add(a, uint32(f)+48))
	pW = *(*int32)(unsafe.Add(a, uint32(jx)))
	*(*int32)(unsafe.Add(a, uint32(jx))) = pW + 1
	if pW <= -1 {
		goto aN
	}
	Ad = *(*int32)(unsafe.Add(a, uint32(f)+56))
	Ae = *(*int32)(unsafe.Add(a, uint32(f)+52))
	pX = jx
	pY = Ae
	pZ = Ad
e3:
	*(*int32)(unsafe.Add(a, uint32(d)+328)) = pX
	*(*int32)(unsafe.Add(a, uint32(d)+332)) = pY
	*(*int32)(unsafe.Add(a, uint32(d)+336)) = pZ
	*(*uint8)(unsafe.Add(a, uint32(d)+340)) = uint8(jw)
	*(*uint8)(unsafe.Add(a, uint32(d)+348)) = uint8(Aa)
	*(*uint8)(unsafe.Add(a, uint32(d)+347)) = uint8(Ab)
	*(*uint8)(unsafe.Add(a, uint32(d)+346)) = uint8(Ac)
	Af = *(*int32)(unsafe.Add(a, uint32(f)+32))
	*(*int32)(unsafe.Add(a, uint32(d)+312)) = Af
	Ag = *(*int32)(unsafe.Add(a, uint32(f)+40))
	*(*int32)(unsafe.Add(a, uint32(d)+320)) = Ag
	Ah = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(d)+280)) = Ah
	Ai = *(*int32)(unsafe.Add(a, uint32(f)+69))
	*(*int32)(unsafe.Add(a, uint32(d)+349)) = Ai
	Aj = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+296)) = Aj
	Ak = *(*int32)(unsafe.Add(a, uint32(f)+24))
	*(*int32)(unsafe.Add(a, uint32(d)+304)) = Ak
	Al = int32(*(*uint16)(unsafe.Add(a, uint32(f)+73)))
	*(*uint16)(unsafe.Add(a, uint32(d)+353)) = uint16(Al)
	Am = *(*int32)(unsafe.Add(a, uint32(f)+36))
	*(*int32)(unsafe.Add(a, uint32(d)+316)) = Am
	An = *(*int32)(unsafe.Add(a, uint32(f)+44))
	*(*int32)(unsafe.Add(a, uint32(d)+324)) = An
	Ao = *(*int32)(unsafe.Add(a, uint32(f)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+284)) = Ao
	Ap = *(*int32)(unsafe.Add(a, uint32(f)+20))
	*(*int32)(unsafe.Add(a, uint32(d)+300)) = Ap
	Aq = *(*int32)(unsafe.Add(a, uint32(f)+28))
	*(*int32)(unsafe.Add(a, uint32(d)+308)) = Aq
	p0 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	p1 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	Ar = int32(*(*uint8)(unsafe.Add(a, uint32(f)+64)))
	As = int32(*(*uint8)(unsafe.Add(a, uint32(f)+65)))
	*(*uint8)(unsafe.Add(a, uint32(d)+345)) = uint8(As)
	*(*uint8)(unsafe.Add(a, uint32(d)+344)) = uint8(Ar)
	*(*int32)(unsafe.Add(a, uint32(d)+288)) = p1
	*(*int32)(unsafe.Add(a, uint32(d)+292)) = p0
	if T != 0 {
		goto e4
	}
	jy = 4
	p2 = 0
	p3 = Fn11596(m, d+280, jy, p2)
	a = m.M
	Fn11597(m, d+80, p3, jy, p2)
	a = m.M
	l = p3
	qb = jy
e5:
	jD = *(*int32)(unsafe.Add(a, uint32(d)+88))
	c6 = *(*int32)(unsafe.Add(a, uint32(d)+84))
	qc = *(*int32)(unsafe.Add(a, uint32(d)+80))
	if qc == 2 {
		goto e6
	}
	At = *(*int32)(unsafe.Add(a, uint32(d)+148))
	*(*int32)(unsafe.Add(a, uint32(k)+68)) = At
	Fe = *(*int64)(unsafe.Add(a, uint32(d)+140))
	*(*int64)(unsafe.Add(a, uint32(k)+60)) = Fe
	Ff = *(*int64)(unsafe.Add(a, uint32(d)+132))
	*(*int64)(unsafe.Add(a, uint32(k)+52)) = Ff
	Fg = *(*int64)(unsafe.Add(a, uint32(d)+124))
	*(*int64)(unsafe.Add(a, uint32(k)+44)) = Fg
	Fh = *(*int64)(unsafe.Add(a, uint32(d)+116))
	*(*int64)(unsafe.Add(a, uint32(k)+36)) = Fh
	Fi = *(*int64)(unsafe.Add(a, uint32(d)+108))
	*(*int64)(unsafe.Add(a, uint32(k)+28)) = Fi
	Fj = *(*int64)(unsafe.Add(a, uint32(d)+100))
	*(*int64)(unsafe.Add(a, uint32(k)+20)) = Fj
	Fk = *(*int64)(unsafe.Add(a, uint32(d)+92))
	*(*int64)(unsafe.Add(a, uint32(k)+12)) = Fk
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = jD
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = c6
	*(*int32)(unsafe.Add(a, uint32(k))) = qc
	qd = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = qd + -1
	if qd != 1 {
		goto Z
	}
	qe = int32(*(*uint8)(unsafe.Add(a, uint32(l)+68)))
	if qe == 255 {
		goto aa
	}
	if qe == 2 {
		goto aa
	}
	qf = *(*int32)(unsafe.Add(a, uint32(l)+56))
	qg = *(*int32)(unsafe.Add(a, uint32(qf)))
	*(*int32)(unsafe.Add(a, uint32(qf))) = qg + -1
	if qg != 1 {
		goto aa
	}
	Au = *(*int32)(unsafe.Add(a, uint32(l)+56))
	Av = *(*int32)(unsafe.Add(a, uint32(l+60)))
	Fn11505(m, Au, Av)
	a = m.M
aa:
	qh = *(*int32)(unsafe.Add(a, uint32(l)+88))
	qi = *(*int32)(unsafe.Add(a, uint32(l)+92))
	if qi == 0 {
		goto e7
	}
	jE = qh
	qj = qi
e8:
	Aw = *(*int32)(unsafe.Add(a, uint32(jE)))
	Fn12725(m, Aw)
	a = m.M
	qk = qj + -1
	if qk != 0 {
		jE = jE + 4
		qj = qk
		goto e8
	}
e7:
	Ax = *(*int32)(unsafe.Add(a, uint32(l)+84))
	if Ax == 0 {
		goto e9
	}
	Fn12725(m, qh)
	a = m.M
e9:
	Ay = *(*int32)(unsafe.Add(a, uint32(l)+96))
	Fn12725(m, Ay)
	a = m.M
	if l == -1 {
		goto Z
	}
	ql = *(*int32)(unsafe.Add(a, uint32(l)+4))
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = ql + -1
	if ql != 1 {
		goto Z
	}
	Fn12725(m, l)
	a = m.M
Z:
	if T != 0 {
		goto aP
	}
aQ:
	qu = *(*int32)(unsafe.Add(a, uint32(d)+32))
	qv = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if qv == 0 {
		goto fa
	}
	qw = qv
	i = qu
fb:
	Fn11599(m, i)
	a = m.M
	AI = *(*int32)(unsafe.Add(a, uint32(i)))
	switch AI {
	default:
	case 1:
		goto fc
	case 2:
		goto fd
	case 4:
		goto fe
	case 5:
		goto ff
	case 6:
		goto fg
	case 7:
		goto fh
	}
h:
	AU = *(*int32)(unsafe.Add(a, uint32(i+24)))
	Fn12726(m, AU)
	a = m.M
	qG = qw + -1
	if qG != 0 {
		qw = qG
		i = i + 28
		goto fb
	}
fa:
	AV = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if AV != 0 {
		Fn12726(m, qu)
		a = m.M
	}
	qH = *(*int32)(unsafe.Add(a, uint32(d)+20))
	qI = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if qI == 0 {
		goto fi
	}
	qJ = qI
	jO = qH
fj:
	Fn11601(m, jO)
	a = m.M
	qK = qJ + -1
	if qK != 0 {
		qJ = qK
		jO = jO + 8
		goto fj
	}
fi:
	AW = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if AW == 0 {
		j1 = d
		goto x
	}
	rS = d
	rT = qH
	goto ax
fk:
	Fn8672(m, 19631636, 43, 19769300)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
eq:
	if g9 != 0 {
		goto fk
	}
	mE = dI + 8
	mF = 1
	if cI == dK {
		dL = mD
		hc = 0
		hd = mF
		he = dK
		hf = mE
		goto aI
	}
	mG = 8
	*(*int32)(unsafe.Add(a, uint32(d)+536)) = d + mG + dI
	dL = d + 496
	hc = cI
	hd = mF
	he = cI + mG
	hf = mE
	goto aI
fl:
	z9 = m.G0
	fi = z9 - 16
	m.G0 = fi
	*(*int64)(unsafe.Add(a, uint32(fi))) = base.I64_extend_i32_u(int32(4667))<<32 | base.I64_extend_i32_u(fi+15)
	Fn8594(m, 16780778, fi, 19830452)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	*(*int32)(unsafe.Add(a, uint32(c)+564)) = bV
	we = *(*int32)(unsafe.Add(a, uint32(c)+552))
	*(*int32)(unsafe.Add(a, uint32(c)+552)) = we + 1
	aY = bW
	aZ = bX
	a0 = bY
	goto aK
aR:
	v4 = *(*int32)(unsafe.Add(a, uint32(c)+552))
	if v4 != 0 {
		goto fm
	}
	*(*int32)(unsafe.Add(a, uint32(c)+552)) = -1
	hK = *(*int32)(unsafe.Add(a, uint32(c)+564))
	v5 = *(*int32)(unsafe.Add(a, uint32(c)+556))
	if hK != v5 {
		goto aS
	}
	hL = 4
	d0 = c + 556
	v6 = m.G0
	aW = v6 - 16
	m.G0 = aW
	nf = *(*int32)(unsafe.Add(a, uint32(d0)))
	v7 = *(*int32)(unsafe.Add(a, uint32(d0)+4))
	ng = nf << 1
	if uint32(hL) < uint32(ng) {
		goto fn
	}
	hM = hL
fo:
	Fn12063(m, aW+hL, nf, v7, hM, 4, 28)
	a = m.M
	v8 = *(*int32)(unsafe.Add(a, uint32(aW)+4))
	if v8 != 1 {
		goto fp
	}
	v9 = *(*int32)(unsafe.Add(a, uint32(aW)+8))
	wa = *(*int32)(unsafe.Add(a, uint32(aW)+12))
	Fn8633(m, v9, wa)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
fq:
	hA = int32(*(*uint8)(unsafe.Add(a, uint32(c)+572)))
	hB = int32(*(*uint8)(unsafe.Add(a, uint32(c)+570)))
	hC = int32(*(*uint8)(unsafe.Add(a, uint32(c)+568)))
	hD = int32(*(*uint8)(unsafe.Add(a, uint32(c)+569)))
	hE = int32(*(*uint8)(unsafe.Add(a, uint32(c)+571)))
	hF = int32(*(*uint8)(unsafe.Add(a, uint32(c)+573)))
	mW = *(*int32)(unsafe.Add(a, uint32(dM+12)))
	if mW == 0 {
		m5 = hA
		m6 = hB
		hH = hC
		m7 = hD
		m8 = hE
		m9 = hF
		goto fr
	}
	v2 = *(*int32)(unsafe.Add(a, uint32(dM+8)))
	bU = 2
	mX = mW * 28
	o = 1
	hG = v2 + 24
	an = bU
	ao = bU
	ap = bU
	aq = bU
	ar = bU
	as = bU
fs:
	v3 = int32(*(*uint8)(unsafe.Add(a, uint32(hG))))
	switch v3 {
	case 0:
		goto ft
	case 1:
		goto fu
	case 2:
		goto fv
	case 3:
		goto fw
	case 4:
		goto fx
	case 5:
		goto fy
	case 6:
		at = o
		z = an
		A = ao
		B = ap
		C = aq
		D = ar
		E = as
		goto c
	default:
	}
	at = 0
	z = an
	A = ao
	B = ap
	C = aq
	D = ar
	E = as
c:
	mY = mX + -28
	if mY != 0 {
		mX = mY
		o = at
		hG = hG + 28
		an = z
		ao = A
		ap = B
		aq = C
		ar = D
		as = E
		goto fs
	}
	if z&255 == 2 {
		goto fz
	}
	mZ = z
fA:
	if A&255 == 2 {
		goto fB
	}
	m0 = A
fC:
	if B&255 == 2 {
		goto fD
	}
	m1 = B
fE:
	if C&255 == 2 {
		goto fF
	}
	m2 = C
fG:
	if D&255 == 2 {
		goto fH
	}
	m3 = D
fI:
	if E&255 == 2 {
		goto fJ
	}
	m4 = E
fK:
	m5 = m0
	m6 = m2
	hH = m4
	m7 = m3
	m8 = m1
	m9 = mZ
fr:
	*(*uint8)(unsafe.Add(a, uint32(c)+573)) = uint8(m9)
	*(*uint8)(unsafe.Add(a, uint32(c)+572)) = uint8(m5)
	*(*uint8)(unsafe.Add(a, uint32(c)+571)) = uint8(m8)
	*(*uint8)(unsafe.Add(a, uint32(c)+570)) = uint8(m6)
	*(*uint8)(unsafe.Add(a, uint32(c)+569)) = uint8(m7)
	*(*uint8)(unsafe.Add(a, uint32(c)+568)) = uint8(hH)
	na = hD
	nb = hA
	hI = hC
	nc = hF
	nd = hB
	hJ = hE
	ne = hH
	goto aR
fL:
	v1 = m.G0
	dZ = v1 - 16
	m.G0 = dZ
	*(*int64)(unsafe.Add(a, uint32(dZ))) = base.I64_extend_i32_u(int32(4667))<<32 | base.I64_extend_i32_u(dZ+15)
	Fn8594(m, 16780778, dZ, 19830452)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
fM:
	v0 = m.G0
	dY = v0 - 16
	m.G0 = dY
	*(*int64)(unsafe.Add(a, uint32(dY))) = base.I64_extend_i32_u(int32(4667))<<32 | base.I64_extend_i32_u(dY+15)
	Fn8594(m, 16780778, dY, 19830452)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
fN:
	vZ = m.G0
	dX = vZ - 16
	m.G0 = dX
	*(*int64)(unsafe.Add(a, uint32(dX))) = base.I64_extend_i32_u(int32(4667))<<32 | base.I64_extend_i32_u(dX+15)
	Fn8594(m, 16780778, dX, 19830452)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
fO:
	vY = m.G0
	dW = vY - 16
	m.G0 = dW
	*(*int64)(unsafe.Add(a, uint32(dW))) = base.I64_extend_i32_u(int32(4667))<<32 | base.I64_extend_i32_u(dW+15)
	Fn8594(m, 16780778, dW, 19830452)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
fP:
	vX = m.G0
	dV = vX - 16
	m.G0 = dV
	*(*int64)(unsafe.Add(a, uint32(dV))) = base.I64_extend_i32_u(int32(4667))<<32 | base.I64_extend_i32_u(dV+15)
	Fn8594(m, 16780778, dV, 19830452)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
fQ:
	vW = m.G0
	dU = vW - 16
	m.G0 = dU
	*(*int64)(unsafe.Add(a, uint32(dU))) = base.I64_extend_i32_u(int32(4667))<<32 | base.I64_extend_i32_u(dU+15)
	Fn8594(m, 16780778, dU, 19830452)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
fR:
	if mN != 0 {
		goto fL
	}
	*(*int32)(unsafe.Add(a, uint32(c)+552)) = -1
	vO = *(*int32)(unsafe.Add(a, uint32(c)+556))
	if hm != vO {
		goto aT
	}
	hy = 4
	dT = c + 556
	vP = m.G0
	aV = vP - 16
	m.G0 = aV
	mU = *(*int32)(unsafe.Add(a, uint32(dT)))
	vQ = *(*int32)(unsafe.Add(a, uint32(dT)+4))
	mV = mU << 1
	if uint32(hy) < uint32(mV) {
		goto fS
	}
	hz = hy
fT:
	Fn12063(m, aV+hy, mU, vQ, hz, 4, 28)
	a = m.M
	vR = *(*int32)(unsafe.Add(a, uint32(aV)+4))
	if vR != 1 {
		goto fU
	}
	vS = *(*int32)(unsafe.Add(a, uint32(aV)+8))
	vT = *(*int32)(unsafe.Add(a, uint32(aV)+12))
	Fn8633(m, vS, vT)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
eu:
	vH = *(*int32)(unsafe.Add(a, uint32(dM)))
	if vH == -2147483646 {
		goto fq
	}
	vI = int32(*(*uint8)(unsafe.Add(a, uint32(c)+573)))
	vJ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+572)))
	vK = int32(*(*uint8)(unsafe.Add(a, uint32(c)+571)))
	vL = int32(*(*uint8)(unsafe.Add(a, uint32(c)+570)))
	vM = int32(*(*uint8)(unsafe.Add(a, uint32(c)+569)))
	vN = int32(*(*uint8)(unsafe.Add(a, uint32(c)+568)))
	na = vM
	nb = vJ
	hI = vN
	nc = vI
	nd = vL
	hJ = vK
	ne = y
	goto aR
es:
	vm = int32(*(*uint8)(unsafe.Add(a, uint32(c)+572)))
	if vm == 0 {
		goto fV
	}
	vn = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+292)) = uint8(vn)
	*(*int32)(unsafe.Add(a, uint32(c)+288)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+280)) = 17179869184
	Fn11583(m, c+280)
	a = m.M
	vo = *(*int32)(unsafe.Add(a, uint32(c)+552))
	if vo != 0 {
		goto fN
	}
	*(*int32)(unsafe.Add(a, uint32(c)+552)) = -1
	hq = *(*int32)(unsafe.Add(a, uint32(c)+564))
	vp = *(*int32)(unsafe.Add(a, uint32(c)+556))
	if hq != vp {
		goto aU
	}
	hr = 4
	dR = c + 556
	vq = m.G0
	aT = vq - 16
	m.G0 = aT
	mQ = *(*int32)(unsafe.Add(a, uint32(dR)))
	vr = *(*int32)(unsafe.Add(a, uint32(dR)+4))
	mR = mQ << 1
	if uint32(hr) < uint32(mR) {
		goto fW
	}
	hs = hr
fX:
	Fn12063(m, aT+hr, mQ, vr, hs, 4, 28)
	a = m.M
	vs = *(*int32)(unsafe.Add(a, uint32(aT)+4))
	if vs != 1 {
		goto fY
	}
	vt = *(*int32)(unsafe.Add(a, uint32(aT)+8))
	vu = *(*int32)(unsafe.Add(a, uint32(aT)+12))
	Fn8633(m, vt, vu)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ew:
	vd = *(*int32)(unsafe.Add(a, uint32(c)+552))
	if vd != 0 {
		goto fO
	}
	*(*int32)(unsafe.Add(a, uint32(c)+552)) = -1
	hn = *(*int32)(unsafe.Add(a, uint32(c)+564))
	ve = *(*int32)(unsafe.Add(a, uint32(c)+556))
	if hn != ve {
		goto aV
	}
	ho = 4
	dQ = c + 556
	vf = m.G0
	aS = vf - 16
	m.G0 = aS
	mO = *(*int32)(unsafe.Add(a, uint32(dQ)))
	vg = *(*int32)(unsafe.Add(a, uint32(dQ)+4))
	mP = mO << 1
	if uint32(ho) < uint32(mP) {
		goto fZ
	}
	hp = ho
f0:
	Fn12063(m, aS+ho, mO, vg, hp, 4, 28)
	a = m.M
	vh = *(*int32)(unsafe.Add(a, uint32(aS)+4))
	if vh != 1 {
		goto f1
	}
	vi = *(*int32)(unsafe.Add(a, uint32(aS)+8))
	vj = *(*int32)(unsafe.Add(a, uint32(aS)+12))
	Fn8633(m, vi, vj)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ev:
	u2 = *(*int32)(unsafe.Add(a, uint32(c)+552))
	if u2 != 0 {
		goto fP
	}
	*(*int32)(unsafe.Add(a, uint32(c)+552)) = -1
	dO = *(*int32)(unsafe.Add(a, uint32(c)+564))
	u3 = *(*int32)(unsafe.Add(a, uint32(c)+556))
	if dO != u3 {
		goto aW
	}
	hk = 4
	dP = c + 556
	u4 = m.G0
	aR = u4 - 16
	m.G0 = aR
	mK = *(*int32)(unsafe.Add(a, uint32(dP)))
	u5 = *(*int32)(unsafe.Add(a, uint32(dP)+4))
	mL = mK << 1
	if uint32(hk) < uint32(mL) {
		goto f2
	}
	hl = hk
f3:
	Fn12063(m, aR+hk, mK, u5, hl, 4, 28)
	a = m.M
	u6 = *(*int32)(unsafe.Add(a, uint32(aR)+4))
	if u6 != 1 {
		goto f4
	}
	u7 = *(*int32)(unsafe.Add(a, uint32(aR)+8))
	u8 = *(*int32)(unsafe.Add(a, uint32(aR)+12))
	Fn8633(m, u7, u8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
et:
	uT = *(*int32)(unsafe.Add(a, uint32(c)+552))
	if uT != 0 {
		goto fQ
	}
	*(*int32)(unsafe.Add(a, uint32(c)+552)) = -1
	hh = *(*int32)(unsafe.Add(a, uint32(c)+564))
	uU = *(*int32)(unsafe.Add(a, uint32(c)+556))
	if hh != uU {
		goto aX
	}
	hi = 4
	dN = c + 556
	uV = m.G0
	aQ = uV - 16
	m.G0 = aQ
	mI = *(*int32)(unsafe.Add(a, uint32(dN)))
	uW = *(*int32)(unsafe.Add(a, uint32(dN)+4))
	mJ = mI << 1
	if uint32(hi) < uint32(mJ) {
		goto f5
	}
	hj = hi
f6:
	Fn12063(m, aQ+hi, mI, uW, hj, 4, 28)
	a = m.M
	uX = *(*int32)(unsafe.Add(a, uint32(aQ)+4))
	if uX != 1 {
		goto f7
	}
	uY = *(*int32)(unsafe.Add(a, uint32(aQ)+8))
	uZ = *(*int32)(unsafe.Add(a, uint32(aQ)+12))
	Fn8633(m, uY, uZ)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aX:
	u1 = *(*int32)(unsafe.Add(a, uint32(c)+560))
	*(*int32)(unsafe.Add(a, uint32(u1+hh*28))) = 11
	bV = hh + 1
	bW = K
	bX = L
	bY = y
	goto d
f5:
	hj = mJ
	goto f6
f7:
	u0 = *(*int32)(unsafe.Add(a, uint32(aQ)+8))
	*(*int32)(unsafe.Add(a, uint32(dN))) = hj
	*(*int32)(unsafe.Add(a, uint32(dN)+4)) = u0
	m.G0 = aQ + 16
	goto aX
aW:
	va = *(*int32)(unsafe.Add(a, uint32(c)+560))
	*(*int32)(unsafe.Add(a, uint32(va+dO*28))) = 14
	mM = 1
	hm = dO + mM
	*(*int32)(unsafe.Add(a, uint32(c)+564)) = hm
	vb = *(*int32)(unsafe.Add(a, uint32(c)+552))
	mN = vb + mM
	*(*int32)(unsafe.Add(a, uint32(c)+552)) = mN
	vc = *(*int32)(unsafe.Add(a, uint32(dM)+8))
	if vc != 0 {
		goto fR
	}
	aY = K
	aZ = L
	a0 = y
	goto aK
f2:
	hl = mL
	goto f3
f4:
	u9 = *(*int32)(unsafe.Add(a, uint32(aR)+8))
	*(*int32)(unsafe.Add(a, uint32(dP))) = hl
	*(*int32)(unsafe.Add(a, uint32(dP)+4)) = u9
	m.G0 = aR + 16
	goto aW
aV:
	vl = *(*int32)(unsafe.Add(a, uint32(c)+560))
	*(*int32)(unsafe.Add(a, uint32(vl+hn*28))) = 13
	bV = hn + 1
	bW = K
	bX = L
	bY = y
	goto d
fZ:
	hp = mP
	goto f0
f1:
	vk = *(*int32)(unsafe.Add(a, uint32(aS)+8))
	*(*int32)(unsafe.Add(a, uint32(dQ))) = hp
	*(*int32)(unsafe.Add(a, uint32(dQ)+4)) = vk
	m.G0 = aS + 16
	goto aV
fV:
	vx = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+292)) = uint8(vx)
	*(*int32)(unsafe.Add(a, uint32(c)+288)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+280)) = 4294967296
	Fn11584(m, c+280)
	a = m.M
	vy = *(*int32)(unsafe.Add(a, uint32(c)+552))
	if vy != 0 {
		goto fM
	}
	*(*int32)(unsafe.Add(a, uint32(c)+552)) = -1
	hu = *(*int32)(unsafe.Add(a, uint32(c)+564))
	vz = *(*int32)(unsafe.Add(a, uint32(c)+556))
	if hu != vz {
		goto aY
	}
	hv = 4
	dS = c + 556
	vA = m.G0
	aU = vA - 16
	m.G0 = aU
	mS = *(*int32)(unsafe.Add(a, uint32(dS)))
	vB = *(*int32)(unsafe.Add(a, uint32(dS)+4))
	mT = mS << 1
	if uint32(hv) < uint32(mT) {
		goto f8
	}
	hw = hv
f9:
	Fn12063(m, aU+hv, mS, vB, hw, 4, 28)
	a = m.M
	vC = *(*int32)(unsafe.Add(a, uint32(aU)+4))
	if vC != 1 {
		goto ga
	}
	vD = *(*int32)(unsafe.Add(a, uint32(aU)+8))
	vE = *(*int32)(unsafe.Add(a, uint32(aU)+12))
	Fn8633(m, vD, vE)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aU:
	vw = *(*int32)(unsafe.Add(a, uint32(c)+560))
	ht = vw + hq*28
	*(*int32)(unsafe.Add(a, uint32(ht))) = 9
	Ee = *(*int64)(unsafe.Add(a, uint32(c)+280))
	*(*int64)(unsafe.Add(a, uint32(ht)+4)) = Ee
	Ef = *(*int64)(unsafe.Add(a, uint32(c)+288))
	*(*int64)(unsafe.Add(a, uint32(ht)+12)) = Ef
	bV = hq + 1
	bW = K
	bX = L
	bY = y
	goto d
fW:
	hs = mR
	goto fX
fY:
	vv = *(*int32)(unsafe.Add(a, uint32(aT)+8))
	*(*int32)(unsafe.Add(a, uint32(dR))) = hs
	*(*int32)(unsafe.Add(a, uint32(dR)+4)) = vv
	m.G0 = aT + 16
	goto aU
aY:
	vG = *(*int32)(unsafe.Add(a, uint32(c)+560))
	hx = vG + hu*28
	*(*int32)(unsafe.Add(a, uint32(hx))) = 10
	Eg = *(*int64)(unsafe.Add(a, uint32(c)+280))
	*(*int64)(unsafe.Add(a, uint32(hx)+4)) = Eg
	Eh = *(*int64)(unsafe.Add(a, uint32(c)+288))
	*(*int64)(unsafe.Add(a, uint32(hx)+12)) = Eh
	bV = hu + 1
	bW = K
	bX = L
	bY = y
	goto d
f8:
	hw = mT
	goto f9
ga:
	vF = *(*int32)(unsafe.Add(a, uint32(aU)+8))
	*(*int32)(unsafe.Add(a, uint32(dS))) = hw
	*(*int32)(unsafe.Add(a, uint32(dS)+4)) = vF
	m.G0 = aU + 16
	goto aY
aT:
	vV = *(*int32)(unsafe.Add(a, uint32(c)+560))
	*(*int32)(unsafe.Add(a, uint32(vV+hm*28))) = 15
	bV = dO + 2
	bW = K
	bX = L
	bY = y
	goto d
fS:
	hz = mV
	goto fT
fU:
	vU = *(*int32)(unsafe.Add(a, uint32(aV)+8))
	*(*int32)(unsafe.Add(a, uint32(dT))) = hz
	*(*int32)(unsafe.Add(a, uint32(dT)+4)) = vU
	m.G0 = aV + 16
	goto aT
fy:
	at = o
	z = o
	A = ao
	B = ap
	C = aq
	D = ar
	E = as
	goto c
fx:
	at = o
	z = an
	A = o
	B = ap
	C = aq
	D = ar
	E = as
	goto c
fw:
	at = o
	z = an
	A = ao
	B = o
	C = aq
	D = ar
	E = as
	goto c
fv:
	at = o
	z = an
	A = ao
	B = ap
	C = o
	D = ar
	E = as
	goto c
fu:
	at = o
	z = an
	A = ao
	B = ap
	C = aq
	D = o
	E = as
	goto c
ft:
	at = o
	z = an
	A = ao
	B = ap
	C = aq
	D = ar
	E = o
	goto c
fz:
	mZ = hF
	goto fA
fB:
	m0 = hA
	goto fC
fD:
	m1 = hE
	goto fE
fF:
	m2 = hB
	goto fG
fH:
	m3 = hD
	goto fI
fJ:
	m4 = hC
	goto fK
fm:
	wd = m.G0
	d1 = wd - 16
	m.G0 = d1
	*(*int64)(unsafe.Add(a, uint32(d1))) = base.I64_extend_i32_u(int32(4667))<<32 | base.I64_extend_i32_u(d1+15)
	Fn8594(m, 16780778, d1, 19830452)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aS:
	wc = *(*int32)(unsafe.Add(a, uint32(c)+560))
	aX = wc + hK*28
	*(*uint8)(unsafe.Add(a, uint32(aX)+9)) = uint8(nc)
	*(*uint8)(unsafe.Add(a, uint32(aX)+8)) = uint8(nb)
	*(*uint8)(unsafe.Add(a, uint32(aX)+7)) = uint8(hJ)
	*(*uint8)(unsafe.Add(a, uint32(aX)+6)) = uint8(nd)
	*(*uint8)(unsafe.Add(a, uint32(aX)+5)) = uint8(na)
	*(*uint8)(unsafe.Add(a, uint32(aX)+4)) = uint8(hI)
	*(*int32)(unsafe.Add(a, uint32(aX))) = 12
	bV = hK + 1
	bW = hI
	bX = hJ
	bY = ne
	goto d
fn:
	hM = ng
	goto fo
fp:
	wb = *(*int32)(unsafe.Add(a, uint32(aW)+8))
	*(*int32)(unsafe.Add(a, uint32(d0))) = hM
	*(*int32)(unsafe.Add(a, uint32(d0)+4)) = wb
	m.G0 = aW + 16
	goto aS
ab:
	zN = *(*int32)(unsafe.Add(a, uint32(c)+400))
	if bT != zN {
		jm = bS
		goto aZ
	}
	fc = c + 400
	zO = m.G0
	bd = zO - 16
	m.G0 = bd
	jk = 4
	pM = *(*int32)(unsafe.Add(a, uint32(fc)))
	zP = *(*int32)(unsafe.Add(a, uint32(fc)+4))
	pN = pM << 1
	if uint32(jk) < uint32(pN) {
		goto gb
	}
	jl = jk
gc:
	Fn12063(m, bd+jk, pM, zP, jl, 4, 20)
	a = m.M
	zQ = *(*int32)(unsafe.Add(a, uint32(bd)+4))
	if zQ != 1 {
		goto gd
	}
	zR = *(*int32)(unsafe.Add(a, uint32(bd)+8))
	zS = *(*int32)(unsafe.Add(a, uint32(bd)+12))
	Fn8633(m, zR, zS)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ey:
	zM = *(*int32)(unsafe.Add(a, uint32(F)+36))
	jh = zM
	ji = 0
	jj = F
	j6 = 0
	goto ab
ez:
	zL = *(*int32)(unsafe.Add(a, uint32(F)+44))
	jh = zL
	ji = 1
	jj = F
	j6 = 0
	goto ab
a0:
	jh = jg
	ji = pL
	jj = jg
	j6 = sd
	goto ab
eB:
	pJ = *(*int32)(unsafe.Add(a, uint32(F)+8))
	if pJ == 0 {
		b3 = bS
		b4 = aY
		aE = aZ
		aF = a0
		goto r
	}
	pK = *(*int32)(unsafe.Add(a, uint32(F)+4))
	pL = 2
	jg = pK
	sd = base.I64_extend_i32_u(pJ+-1)<<32 | base.I64_extend_i32_u(pK+8)
	goto a0
eA:
	pH = *(*int32)(unsafe.Add(a, uint32(F)+8))
	if pH == 0 {
		b3 = bS
		b4 = aY
		aE = aZ
		aF = a0
		goto r
	}
	pI = *(*int32)(unsafe.Add(a, uint32(F)+4))
	pL = 3
	jg = pI
	sd = base.I64_extend_i32_u(pH+-1)<<32 | base.I64_extend_i32_u(pI+8)
	goto a0
ex:
	nh = *(*int32)(unsafe.Add(a, uint32(F)))
	wg = base.B2i32(nh == -1)
	if nh == -1 {
		goto ge
	}
	ni = 0
gf:
	u = F + ni
	d2 = aY
	nj = bT
	hN = wg
	bZ = aZ
	b0 = a0
a1:
	d3 = hN & 1
	if d3 == 0 {
		goto gg
	}
	wh = int32(*(*uint8)(unsafe.Add(a, uint32(c)+572)))
	if wh == 0 {
		goto gh
	}
	wi = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+292)) = uint8(wi)
	*(*int32)(unsafe.Add(a, uint32(c)+288)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+280)) = 17179869184
	Fn11583(m, c+280)
	a = m.M
	wj = *(*int32)(unsafe.Add(a, uint32(c)+552))
	if wj != 0 {
		goto gi
	}
	*(*int32)(unsafe.Add(a, uint32(c)+552)) = -1
	nk = c + 280
	nl = 9
	hO = *(*int32)(unsafe.Add(a, uint32(c)+564))
	wk = *(*int32)(unsafe.Add(a, uint32(c)+556))
	if hO != wk {
		e7 = hO
		e8 = nk
		i7 = nl
		goto ac
	}
	px = hO
	py = nk
	pz = nl
gj:
	i5 = 4
	e6 = c + 556
	zt = m.G0
	bb = zt - 16
	m.G0 = bb
	pA = *(*int32)(unsafe.Add(a, uint32(e6)))
	zu = *(*int32)(unsafe.Add(a, uint32(e6)+4))
	pB = pA << 1
	if uint32(i5) < uint32(pB) {
		goto gk
	}
	i6 = i5
gl:
	Fn12063(m, bb+i5, pA, zu, i6, 4, 28)
	a = m.M
	zv = *(*int32)(unsafe.Add(a, uint32(bb)+4))
	if zv != 1 {
		goto gm
	}
	zw = *(*int32)(unsafe.Add(a, uint32(bb)+8))
	zx = *(*int32)(unsafe.Add(a, uint32(bb)+12))
	Fn8633(m, zw, zx)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ge:
	ni = 4
	goto gf
ad:
	jd = *(*int32)(unsafe.Add(a, uint32(c)+420))
	zD = *(*int32)(unsafe.Add(a, uint32(c)+412))
	if jd != zD {
		goto a2
	}
	zE = m.G0
	bc = zE - 16
	m.G0 = bc
	je = 4
	pF = *(*int32)(unsafe.Add(a, uint32(N)))
	zF = *(*int32)(unsafe.Add(a, uint32(N)+4))
	pG = pF << 1
	if uint32(je) < uint32(pG) {
		goto gn
	}
	jf = je
gp:
	Fn12063(m, bc+je, pF, zF, jf, 4, 24)
	a = m.M
	zG = *(*int32)(unsafe.Add(a, uint32(bc)+4))
	if zG != 1 {
		goto gq
	}
	zH = *(*int32)(unsafe.Add(a, uint32(bc)+8))
	zI = *(*int32)(unsafe.Add(a, uint32(bc)+12))
	Fn8633(m, zH, zI)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	zz = *(*int32)(unsafe.Add(a, uint32(c)+560))
	i8 = zz + e7*28
	*(*int32)(unsafe.Add(a, uint32(i8))) = i7
	Fc = *(*int64)(unsafe.Add(a, uint32(e8)+8))
	*(*int64)(unsafe.Add(a, uint32(i8)+12)) = Fc
	Fd = *(*int64)(unsafe.Add(a, uint32(e8)))
	*(*int64)(unsafe.Add(a, uint32(i8)+4)) = Fd
	pC = 1
	*(*int32)(unsafe.Add(a, uint32(c)+564)) = e7 + pC
	zA = *(*int32)(unsafe.Add(a, uint32(c)+552))
	*(*int32)(unsafe.Add(a, uint32(c)+552)) = zA + pC
	i9 = *(*int32)(unsafe.Add(a, uint32(u)))
	pD = *(*int32)(unsafe.Add(a, uint32(i9)))
	zB = base.B2i32(pD == -1)
	if pD == -1 {
		goto gr
	}
	pE = 0
gs:
	zC = *(*int32)(unsafe.Add(a, uint32(u)+4))
	ja = i9 + pE
	jb = u
	e9 = 2
	fa = i9
	jc = zB
	fb = zC
	goto ad
gg:
	wq = *(*int32)(unsafe.Add(a, uint32(u)))
	if wq != 1114118 {
		goto a3
	}
	wr = int32(*(*uint8)(unsafe.Add(a, uint32(c)+572)))
	if wr == 0 {
		goto gt
	}
	ws = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+292)) = uint8(ws)
	*(*int32)(unsafe.Add(a, uint32(c)+288)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+280)) = 17179869184
	Fn11583(m, c+280)
	a = m.M
	wt = *(*int32)(unsafe.Add(a, uint32(c)+552))
	if wt != 0 {
		goto gu
	}
	*(*int32)(unsafe.Add(a, uint32(c)+552)) = -1
	no = c + 280
	np = 9
	hQ = *(*int32)(unsafe.Add(a, uint32(c)+564))
	wu = *(*int32)(unsafe.Add(a, uint32(c)+556))
	if hQ != wu {
		d9 = hQ
		ea = no
		hU = np
		goto ae
	}
	ns = hQ
	nt = no
	nu = np
gv:
	hS = 4
	d8 = c + 556
	wA = m.G0
	a1 = wA - 16
	m.G0 = a1
	nv = *(*int32)(unsafe.Add(a, uint32(d8)))
	wB = *(*int32)(unsafe.Add(a, uint32(d8)+4))
	nw = nv << 1
	if uint32(hS) < uint32(nw) {
		goto gw
	}
	hT = hS
gx:
	Fn12063(m, a1+hS, nv, wB, hT, 4, 28)
	a = m.M
	wC = *(*int32)(unsafe.Add(a, uint32(a1)+4))
	if wC != 1 {
		goto gy
	}
	wD = *(*int32)(unsafe.Add(a, uint32(a1)+8))
	wE = *(*int32)(unsafe.Add(a, uint32(a1)+12))
	Fn8633(m, wD, wE)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
gh:
	wm = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+292)) = uint8(wm)
	*(*int32)(unsafe.Add(a, uint32(c)+288)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+280)) = 4294967296
	Fn11584(m, c+280)
	a = m.M
	wn = *(*int32)(unsafe.Add(a, uint32(c)+552))
	if wn != 0 {
		goto gz
	}
	*(*int32)(unsafe.Add(a, uint32(c)+552)) = -1
	nm = c + 280
	nn = 10
	hP = *(*int32)(unsafe.Add(a, uint32(c)+564))
	wo = *(*int32)(unsafe.Add(a, uint32(c)+556))
	if hP == wo {
		px = hP
		py = nm
		pz = nn
		goto gj
	}
	e7 = hP
	e8 = nm
	i7 = nn
	goto ac
gi:
	wl = m.G0
	d4 = wl - 16
	m.G0 = d4
	*(*int64)(unsafe.Add(a, uint32(d4))) = base.I64_extend_i32_u(int32(4667))<<32 | base.I64_extend_i32_u(d4+15)
	Fn8594(m, 16780778, d4, 19830452)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
gz:
	wp = m.G0
	d5 = wp - 16
	m.G0 = d5
	*(*int64)(unsafe.Add(a, uint32(d5))) = base.I64_extend_i32_u(int32(4667))<<32 | base.I64_extend_i32_u(d5+15)
	Fn8594(m, 16780778, d5, 19830452)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a3:
	ny = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1114111 < uint32(ny) {
		goto gA
	}
	nz = 2
gB:
	switch nz + -6 {
	case 0:
		goto gC
	case 1:
		goto gD
	default:
	}
gE:
	Fn11585(m, c+280, c+512, u)
	a = m.M
	nF = *(*int32)(unsafe.Add(a, uint32(c)+280))
	if nF != -1 {
		fu = cJ
		fv = cK
		G = c
		fw = nF
		fx = d3
		fy = d2
		fz = cL
		fA = cM
		fB = e
		fC = cN
		fD = bZ
		fE = cO
		fF = N
		fG = cP
		fH = cQ
		fI = cR
		fJ = cS
		fK = b0
		goto s
	}
	nG = *(*int32)(unsafe.Add(a, uint32(c)+420))
	if nG == 0 {
		b3 = d3
		b4 = d2
		aE = bZ
		aF = b0
		goto r
	}
	wJ = *(*int32)(unsafe.Add(a, uint32(c)+416))
	hX = nG
gF:
	hY = hX + -1
	v = wJ + hY*24
	cT = *(*int32)(unsafe.Add(a, uint32(v)+20))
	cU = *(*int32)(unsafe.Add(a, uint32(v)+4))
	cV = *(*int32)(unsafe.Add(a, uint32(v)))
	wK = *(*int32)(unsafe.Add(a, uint32(v)+8))
	switch wK {
	default:
	case 1, 3:
		goto gG
	case 2:
		goto gH
	}
	if cT != 0 {
		goto gI
	}
gG:
	if cV != 1 {
		goto gJ
	}
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(cU+32))))
	wL = int32(*(*uint8)(unsafe.Add(a, uint32(c)+572)))
	if wL == 0 {
		goto gK
	}
	wM = *(*int32)(unsafe.Add(a, uint32(c)+552))
	if wM != 0 {
		goto gL
	}
	*(*int32)(unsafe.Add(a, uint32(c)+552)) = -1
	eb = *(*int32)(unsafe.Add(a, uint32(c)+564))
	if eb != 0 {
		goto gM
	}
	*(*int32)(unsafe.Add(a, uint32(c)+552)) = 0
gN:
	Fn8672(m, 19631636, 43, 20089596)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ae:
	wG = *(*int32)(unsafe.Add(a, uint32(c)+560))
	hV = wG + d9*28
	*(*int32)(unsafe.Add(a, uint32(hV))) = hU
	Ei = *(*int64)(unsafe.Add(a, uint32(ea)+8))
	*(*int64)(unsafe.Add(a, uint32(hV)+12)) = Ei
	Ej = *(*int64)(unsafe.Add(a, uint32(ea)))
	*(*int64)(unsafe.Add(a, uint32(hV)+4)) = Ej
	nx = 1
	*(*int32)(unsafe.Add(a, uint32(c)+564)) = d9 + nx
	wH = *(*int32)(unsafe.Add(a, uint32(c)+552))
	*(*int32)(unsafe.Add(a, uint32(c)+552)) = wH + nx
	goto a3
gt:
	ww = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+292)) = uint8(ww)
	*(*int32)(unsafe.Add(a, uint32(c)+288)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+280)) = 4294967296
	Fn11584(m, c+280)
	a = m.M
	wx = *(*int32)(unsafe.Add(a, uint32(c)+552))
	if wx != 0 {
		goto gO
	}
	*(*int32)(unsafe.Add(a, uint32(c)+552)) = -1
	nq = c + 280
	nr = 10
	hR = *(*int32)(unsafe.Add(a, uint32(c)+564))
	wy = *(*int32)(unsafe.Add(a, uint32(c)+556))
	if hR == wy {
		ns = hR
		nt = nq
		nu = nr
		goto gv
	}
	d9 = hR
	ea = nq
	hU = nr
	goto ae
gu:
	wv = m.G0
	d6 = wv - 16
	m.G0 = d6
	*(*int64)(unsafe.Add(a, uint32(d6))) = base.I64_extend_i32_u(int32(4667))<<32 | base.I64_extend_i32_u(d6+15)
	Fn8594(m, 16780778, d6, 19830452)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
gO:
	wz = m.G0
	d7 = wz - 16
	m.G0 = d7
	*(*int64)(unsafe.Add(a, uint32(d7))) = base.I64_extend_i32_u(int32(4667))<<32 | base.I64_extend_i32_u(d7+15)
	Fn8594(m, 16780778, d7, 19830452)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
gP:
	d9 = ns
	ea = nt
	hU = nu
	goto ae
gw:
	hT = nw
	goto gx
gy:
	wF = *(*int32)(unsafe.Add(a, uint32(a1)+8))
	*(*int32)(unsafe.Add(a, uint32(d8))) = hT
	*(*int32)(unsafe.Add(a, uint32(d8)+4)) = wF
	m.G0 = a1 + 16
	goto gP
a4:
	ja = i4
	jb = i4
	e9 = pu
	fa = pv
	jc = 0
	fb = pw
	goto ad
gQ:
	nD = 1
	nE = hW + 4
	ja = nE
	jb = nE
	e9 = nD
	fa = nj
	jc = nD
	fb = bZ
	goto ad
gD:
	nB = *(*int32)(unsafe.Add(a, uint32(u)+12))
	if nB == 0 {
		goto gE
	}
	nC = *(*int32)(unsafe.Add(a, uint32(u)+8))
	i4 = nC
	pu = 0
	pv = nC + 88
	pw = nB + -1
	goto a4
gC:
	hW = *(*int32)(unsafe.Add(a, uint32(u)+4))
	wI = *(*int32)(unsafe.Add(a, uint32(hW)))
	if wI == -1 {
		goto gQ
	}
	nA = 0
	i4 = hW
	pu = nA
	pv = 4
	pw = nA
	goto a4
gA:
	nz = ny + -1114112
	goto gB
a5:
	Fn8672(m, 19631636, 43, 20089548)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
gR:
	zs = m.G0
	e5 = zs - 16
	m.G0 = e5
	*(*int64)(unsafe.Add(a, uint32(e5))) = base.I64_extend_i32_u(int32(4667))<<32 | base.I64_extend_i32_u(e5+15)
	Fn8594(m, 16780778, e5, 19830452)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
gS:
	Fn8571(m, 1, eP)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
gT:
	*(*int64)(unsafe.Add(a, uint32(c)+80)) = base.I64_extend_i32_u(int32(4955))<<32 | base.I64_extend_i32_u(c+280)
	zq = m.G0
	aD = zq - 32
	m.G0 = aD
	*(*int32)(unsafe.Add(a, uint32(aD)+16)) = c + 80
	*(*int32)(unsafe.Add(a, uint32(aD)+12)) = 16779212
	zr = 1
	*(*uint16)(unsafe.Add(a, uint32(aD)+28)) = uint16(zr)
	*(*int32)(unsafe.Add(a, uint32(aD)+24)) = 19779300
	*(*int32)(unsafe.Add(a, uint32(aD)+20)) = aD + 12
	Fn11145(m, aD+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
gU:
	*(*int32)(unsafe.Add(a, uint32(c)+420)) = 0
	b3 = c4
	b4 = c5
	aE = bZ
	aF = b0
	goto r
i:
	if hY != 0 {
		hX = hY
		goto gF
	}
	goto gU
gV:
	EX = *(*int64)(unsafe.Add(a, uint32(c)+80))
	*(*int64)(unsafe.Add(a, uint32(e))) = EX
	EY = *(*int64)(unsafe.Add(a, uint32(c)+88))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = EY
	EZ = *(*int64)(unsafe.Add(a, uint32(c)+96))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = EZ
	*(*int32)(unsafe.Add(a, uint32(c)+280)) = h2
	if h2 != 10 {
		goto gW
	}
	E0 = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+248)) = E0
	E1 = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(c)+240)) = E1
	*(*int32)(unsafe.Add(a, uint32(c)+552)) = -1
	if h1 != 0 {
		goto gX
	}
	*(*int32)(unsafe.Add(a, uint32(c)+552)) = 0
gY:
	Fn8672(m, 19631636, 43, 20089580)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
gZ:
	EA = *(*int64)(unsafe.Add(a, uint32(c)+80))
	*(*int64)(unsafe.Add(a, uint32(e))) = EA
	EB = *(*int64)(unsafe.Add(a, uint32(c)+88))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = EB
	EC = *(*int64)(unsafe.Add(a, uint32(c)+96))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = EC
	*(*int32)(unsafe.Add(a, uint32(c)+280)) = h4
	if h4 != 9 {
		goto g0
	}
	ED = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+208)) = ED
	EE = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(c)+200)) = EE
	*(*int32)(unsafe.Add(a, uint32(c)+552)) = -1
	if h3 != 0 {
		goto g1
	}
	*(*int32)(unsafe.Add(a, uint32(c)+552)) = 0
g2:
	Fn8672(m, 19631636, 43, 20089612)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a6:
	*(*int32)(unsafe.Add(a, uint32(v)+20)) = ic
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = nY
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = nZ
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = n0
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = cU
	*(*int32)(unsafe.Add(a, uint32(v))) = cV
	*(*int32)(unsafe.Add(a, uint32(c)+420)) = hX
	u = nX
	d2 = cV
	hN = n1
	b0 = ic
	goto a1
af:
	w8 = *(*int32)(unsafe.Add(a, uint32(c)+560))
	ib = w8 + em*28
	*(*int32)(unsafe.Add(a, uint32(ib))) = ia
	Ey = *(*int64)(unsafe.Add(a, uint32(el)+8))
	*(*int64)(unsafe.Add(a, uint32(ib)+12)) = Ey
	Ez = *(*int64)(unsafe.Add(a, uint32(el)))
	*(*int64)(unsafe.Add(a, uint32(ib)+4)) = Ez
	nU = 1
	*(*int32)(unsafe.Add(a, uint32(c)+564)) = em + nU
	w9 = *(*int32)(unsafe.Add(a, uint32(c)+552))
	*(*int32)(unsafe.Add(a, uint32(c)+552)) = w9 + nU
	nV = *(*int32)(unsafe.Add(a, uint32(cT)))
	xa = base.B2i32(nV == -1)
	if nV == -1 {
		goto g3
	}
	nW = 0
g4:
	nX = cT + nW
	nY = cT
	nZ = wQ
	n0 = 3
	n1 = xa
	ic = b0
	goto a6
a7:
	h8 = 4
	ek = c + 556
	w2 = m.G0
	a2 = w2 - 16
	m.G0 = a2
	nS = *(*int32)(unsafe.Add(a, uint32(ek)))
	w3 = *(*int32)(unsafe.Add(a, uint32(ek)+4))
	nT = nS << 1
	if uint32(h8) < uint32(nT) {
		goto g5
	}
	h9 = h8
g6:
	Fn12063(m, a2+h8, nS, w3, h9, 4, 28)
	a = m.M
	w4 = *(*int32)(unsafe.Add(a, uint32(a2)+4))
	if w4 != 1 {
		goto g7
	}
	w5 = *(*int32)(unsafe.Add(a, uint32(a2)+8))
	w6 = *(*int32)(unsafe.Add(a, uint32(a2)+12))
	Fn8633(m, w5, w6)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g8:
	*(*int64)(unsafe.Add(a, uint32(c)+80)) = base.I64_extend_i32_u(int32(4955))<<32 | base.I64_extend_i32_u(c+280)
	w0 = m.G0
	au = w0 - 32
	m.G0 = au
	*(*int32)(unsafe.Add(a, uint32(au)+16)) = c + 80
	*(*int32)(unsafe.Add(a, uint32(au)+12)) = 16779212
	w1 = 1
	*(*uint16)(unsafe.Add(a, uint32(au)+28)) = uint16(w1)
	*(*int32)(unsafe.Add(a, uint32(au)+24)) = 19779300
	*(*int32)(unsafe.Add(a, uint32(au)+20)) = au + 12
	Fn11145(m, au+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
gI:
	h7 = *(*int32)(unsafe.Add(a, uint32(v)+16))
	nO = 0
	nX = h7
	nY = h7 + 88
	nZ = h7
	n0 = nO
	n1 = nO
	ic = cT + -1
	goto a6
gH:
	wQ = *(*int32)(unsafe.Add(a, uint32(v)+12))
	wR = int32(*(*uint8)(unsafe.Add(a, uint32(c)+572)))
	if wR == 0 {
		goto g9
	}
	wS = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+292)) = uint8(wS)
	*(*int32)(unsafe.Add(a, uint32(c)+288)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+280)) = 17179869184
	Fn11583(m, c+280)
	a = m.M
	wT = *(*int32)(unsafe.Add(a, uint32(c)+552))
	if wT != 0 {
		goto ha
	}
	*(*int32)(unsafe.Add(a, uint32(c)+552)) = -1
	nK = c + 280
	nL = 9
	h5 = *(*int32)(unsafe.Add(a, uint32(c)+564))
	wU = *(*int32)(unsafe.Add(a, uint32(c)+556))
	if h5 != wU {
		el = nK
		em = h5
		ia = nL
		goto af
	}
	nP = nK
	nQ = h5
	nR = nL
	goto a7
gJ:
	Fn11585(m, c+280, c+512, cU)
	a = m.M
	nJ = *(*int32)(unsafe.Add(a, uint32(c)+280))
	if nJ != -1 {
		fu = cJ
		fv = cK
		G = c
		fw = nJ
		fx = cU
		fy = cV
		fz = cL
		fA = cM
		fB = e
		fC = cN
		fD = bZ
		fE = cO
		fF = N
		fG = cP
		fH = cQ
		fI = cR
		fJ = cS
		fK = b0
		goto s
	}
	c4 = cU
	c5 = cV
	goto i
gM:
	nI = -1
	h3 = eb + nI
	*(*int32)(unsafe.Add(a, uint32(c)+564)) = h3
	cX = *(*int32)(unsafe.Add(a, uint32(c)+560))
	eh = cX + h3*28
	h4 = *(*int32)(unsafe.Add(a, uint32(eh)))
	Ev = *(*int64)(unsafe.Add(a, uint32(eh)+20))
	Ew = *(*int64)(unsafe.Add(a, uint32(eh)+12))
	Ex = *(*int64)(unsafe.Add(a, uint32(eh)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+552)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+80)) = Ex
	*(*int64)(unsafe.Add(a, uint32(c)+88)) = Ew
	*(*int64)(unsafe.Add(a, uint32(c)+96)) = Ev
	if h4 != nI {
		goto gZ
	}
	goto gN
gK:
	wO = *(*int32)(unsafe.Add(a, uint32(c)+552))
	if wO != 0 {
		goto hb
	}
	*(*int32)(unsafe.Add(a, uint32(c)+552)) = -1
	ed = *(*int32)(unsafe.Add(a, uint32(c)+564))
	if ed != 0 {
		goto hc
	}
	*(*int32)(unsafe.Add(a, uint32(c)+552)) = 0
	goto a5
gL:
	wN = m.G0
	ec = wN - 16
	m.G0 = ec
	*(*int64)(unsafe.Add(a, uint32(ec))) = base.I64_extend_i32_u(int32(4667))<<32 | base.I64_extend_i32_u(ec+15)
	Fn8594(m, 16780778, ec, 19830436)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
hc:
	nH = -1
	hZ = ed + nH
	*(*int32)(unsafe.Add(a, uint32(c)+564)) = hZ
	cW = *(*int32)(unsafe.Add(a, uint32(c)+560))
	ef = cW + hZ*28
	h0 = *(*int32)(unsafe.Add(a, uint32(ef)))
	Ek = *(*int64)(unsafe.Add(a, uint32(ef)+20))
	El = *(*int64)(unsafe.Add(a, uint32(ef)+12))
	Em = *(*int64)(unsafe.Add(a, uint32(ef)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+552)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+80)) = Em
	*(*int64)(unsafe.Add(a, uint32(c)+88)) = El
	*(*int64)(unsafe.Add(a, uint32(c)+96)) = Ek
	if h0 == nH {
		goto a5
	}
	En = *(*int64)(unsafe.Add(a, uint32(c)+80))
	*(*int64)(unsafe.Add(a, uint32(e))) = En
	Eo = *(*int64)(unsafe.Add(a, uint32(c)+88))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = Eo
	Ep = *(*int64)(unsafe.Add(a, uint32(c)+96))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = Ep
	*(*int32)(unsafe.Add(a, uint32(c)+280)) = h0
	if h0 != 10 {
		goto g8
	}
	Eq = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+208)) = Eq
	Er = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(c)+200)) = Er
	*(*int32)(unsafe.Add(a, uint32(c)+552)) = -1
	if hZ != 0 {
		goto hd
	}
	*(*int32)(unsafe.Add(a, uint32(c)+552)) = 0
he:
	Fn8672(m, 19631636, 43, 20089564)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
hb:
	wP = m.G0
	ee = wP - 16
	m.G0 = ee
	*(*int64)(unsafe.Add(a, uint32(ee))) = base.I64_extend_i32_u(int32(4667))<<32 | base.I64_extend_i32_u(ee+15)
	Fn8594(m, 16780778, ee, 19830436)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
hd:
	h1 = ed + -2
	*(*int32)(unsafe.Add(a, uint32(c)+564)) = h1
	eg = cW + h1*28
	Es = *(*int64)(unsafe.Add(a, uint32(eg)+4))
	*(*int64)(unsafe.Add(a, uint32(c)+80)) = Es
	Et = *(*int64)(unsafe.Add(a, uint32(eg)+12))
	*(*int64)(unsafe.Add(a, uint32(c)+88)) = Et
	Eu = *(*int64)(unsafe.Add(a, uint32(eg)+20))
	*(*int64)(unsafe.Add(a, uint32(c)+96)) = Eu
	h2 = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(c)+552)) = 0
	if h2 != -1 {
		goto gV
	}
	goto he
g9:
	wW = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+292)) = uint8(wW)
	*(*int32)(unsafe.Add(a, uint32(c)+288)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+280)) = 4294967296
	Fn11584(m, c+280)
	a = m.M
	wX = *(*int32)(unsafe.Add(a, uint32(c)+552))
	if wX != 0 {
		goto hf
	}
	*(*int32)(unsafe.Add(a, uint32(c)+552)) = -1
	nM = c + 280
	nN = 10
	h6 = *(*int32)(unsafe.Add(a, uint32(c)+564))
	wY = *(*int32)(unsafe.Add(a, uint32(c)+556))
	if h6 == wY {
		nP = nM
		nQ = h6
		nR = nN
		goto a7
	}
	el = nM
	em = h6
	ia = nN
	goto af
ha:
	wV = m.G0
	ei = wV - 16
	m.G0 = ei
	*(*int64)(unsafe.Add(a, uint32(ei))) = base.I64_extend_i32_u(int32(4667))<<32 | base.I64_extend_i32_u(ei+15)
	Fn8594(m, 16780778, ei, 19830452)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
hf:
	wZ = m.G0
	ej = wZ - 16
	m.G0 = ej
	*(*int64)(unsafe.Add(a, uint32(ej))) = base.I64_extend_i32_u(int32(4667))<<32 | base.I64_extend_i32_u(ej+15)
	Fn8594(m, 16780778, ej, 19830452)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
hg:
	el = nP
	em = nQ
	ia = nR
	goto af
g5:
	h9 = nT
	goto g6
g7:
	w7 = *(*int32)(unsafe.Add(a, uint32(a2)+8))
	*(*int32)(unsafe.Add(a, uint32(ek))) = h9
	*(*int32)(unsafe.Add(a, uint32(ek)+4)) = w7
	m.G0 = a2 + 16
	goto hg
g3:
	nW = 4
	goto g4
hh:
	EI = *(*int64)(unsafe.Add(a, uint32(c)+80))
	*(*int64)(unsafe.Add(a, uint32(e))) = EI
	EJ = *(*int64)(unsafe.Add(a, uint32(c)+88))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = EJ
	EK = *(*int64)(unsafe.Add(a, uint32(c)+96))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = EK
	*(*int32)(unsafe.Add(a, uint32(c)+280)) = ie
	if ie != 9 {
		goto hi
	}
	EL = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+248)) = EL
	EM = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(c)+240)) = EM
	*(*int32)(unsafe.Add(a, uint32(c)+552)) = -1
	if id != 0 {
		goto hj
	}
	*(*int32)(unsafe.Add(a, uint32(c)+552)) = 0
hk:
	Fn8672(m, 19631636, 43, 20089628)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g0:
	*(*int64)(unsafe.Add(a, uint32(c)+80)) = base.I64_extend_i32_u(int32(4955))<<32 | base.I64_extend_i32_u(c+280)
	xb = m.G0
	av = xb - 32
	m.G0 = av
	*(*int32)(unsafe.Add(a, uint32(av)+16)) = c + 80
	*(*int32)(unsafe.Add(a, uint32(av)+12)) = 16779262
	xc = 1
	*(*uint16)(unsafe.Add(a, uint32(av)+28)) = uint16(xc)
	*(*int32)(unsafe.Add(a, uint32(av)+24)) = 19779316
	*(*int32)(unsafe.Add(a, uint32(av)+20)) = av + 12
	Fn11145(m, av+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g1:
	id = eb + -2
	*(*int32)(unsafe.Add(a, uint32(c)+564)) = id
	en = cX + id*28
	EF = *(*int64)(unsafe.Add(a, uint32(en)+4))
	*(*int64)(unsafe.Add(a, uint32(c)+80)) = EF
	EG = *(*int64)(unsafe.Add(a, uint32(en)+12))
	*(*int64)(unsafe.Add(a, uint32(c)+88)) = EG
	EH = *(*int64)(unsafe.Add(a, uint32(en)+20))
	*(*int64)(unsafe.Add(a, uint32(c)+96)) = EH
	ie = *(*int32)(unsafe.Add(a, uint32(en)))
	*(*int32)(unsafe.Add(a, uint32(c)+552)) = 0
	if ie != -1 {
		goto hh
	}
	goto g2
hl:
	EQ = *(*int64)(unsafe.Add(a, uint32(c)+80))
	*(*int64)(unsafe.Add(a, uint32(e))) = EQ
	ER = *(*int64)(unsafe.Add(a, uint32(c)+88))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = ER
	ES = *(*int64)(unsafe.Add(a, uint32(c)+96))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = ES
	*(*int32)(unsafe.Add(a, uint32(c)+280)) = ig
	if ig != 9 {
		goto hm
	}
	ET = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = ET
	EU = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = EU
	xf = int32(*(*uint8)(unsafe.Add(a, uint32(c)+568)))
	if xf&1 == 0 {
		goto a8
	}
	xg = int32(*(*uint8)(unsafe.Add(a, uint32(c)+212)))
	if xg != 0 {
		goto hn
	}
	n3 = *(*int32)(unsafe.Add(a, uint32(c)+208))
	if n3 == 0 {
		goto ho
	}
	ih = 4
	ep = 0
hp:
	n4 = *(*int32)(unsafe.Add(a, uint32(c)+208))
	if uint32(n4) <= uint32(ep) {
		goto hq
	}
	xh = *(*int32)(unsafe.Add(a, uint32(c)+204))
	n5 = xh + ih
	xi = *(*int32)(unsafe.Add(a, uint32(n5+-4)))
	xj = *(*int32)(unsafe.Add(a, uint32(n5)))
	Fn11587(m, xi, xj, c+200)
	a = m.M
	n6 = ep + 1
	if n3 != n6 {
		ih = ih + 8
		ep = n6
		goto hp
	}
ho:
	Fn11583(m, c+200)
	a = m.M
	xk = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+212)) = uint8(xk)
hn:
	xl = int32(*(*uint8)(unsafe.Add(a, uint32(c)+252)))
	if xl != 0 {
		goto a8
	}
	n7 = *(*int32)(unsafe.Add(a, uint32(c)+248))
	if n7 == 0 {
		goto hr
	}
	ii = 4
	eq = 0
hs:
	n8 = *(*int32)(unsafe.Add(a, uint32(c)+248))
	if uint32(n8) <= uint32(eq) {
		goto ht
	}
	xm = *(*int32)(unsafe.Add(a, uint32(c)+244))
	n9 = xm + ii
	xn = *(*int32)(unsafe.Add(a, uint32(n9+-4)))
	xo = *(*int32)(unsafe.Add(a, uint32(n9)))
	Fn11587(m, xn, xo, c+240)
	a = m.M
	oa = eq + 1
	if n7 != oa {
		ii = ii + 8
		eq = oa
		goto hs
	}
hr:
	Fn11583(m, c+240)
	a = m.M
	xp = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+252)) = uint8(xp)
a8:
	switch b1 {
	default:
	case 1:
		goto hu
	case 2:
		goto hv
	}
	Fn11588(m, c+240, c+200)
	a = m.M
	ex = b1
	ey = cX
ag:
	ax = *(*int32)(unsafe.Add(a, uint32(c)+248))
	if ax == 0 {
		eE = ex
		eF = ey
		goto ah
	}
	ez = *(*int32)(unsafe.Add(a, uint32(c)+244))
	cZ = *(*int32)(unsafe.Add(a, uint32(c)+48))
	if cZ != ax {
		goto ai
	}
	xI = *(*int32)(unsafe.Add(a, uint32(c)+44))
	eA = ez
	ol = ax
	eB = xI
hw:
	xJ = *(*int32)(unsafe.Add(a, uint32(eB)))
	xK = *(*int32)(unsafe.Add(a, uint32(eA)))
	if xJ != xK {
		goto ai
	}
	om = 4
	xL = *(*int32)(unsafe.Add(a, uint32(eB+om)))
	xM = *(*int32)(unsafe.Add(a, uint32(eA+om)))
	if xL != xM {
		goto ai
	}
	on = 8
	oo = ol + -1
	if oo == 0 {
		eE = cZ
		eF = ez
		goto ah
	}
	eA = eA + on
	ol = oo
	eB = eB + on
	goto hw
hi:
	*(*int64)(unsafe.Add(a, uint32(c)+80)) = base.I64_extend_i32_u(int32(4955))<<32 | base.I64_extend_i32_u(c+280)
	xd = m.G0
	aw = xd - 32
	m.G0 = aw
	*(*int32)(unsafe.Add(a, uint32(aw)+16)) = c + 80
	*(*int32)(unsafe.Add(a, uint32(aw)+12)) = 16779262
	xe = 1
	*(*uint16)(unsafe.Add(a, uint32(aw)+28)) = uint16(xe)
	*(*int32)(unsafe.Add(a, uint32(aw)+24)) = 19779316
	*(*int32)(unsafe.Add(a, uint32(aw)+20)) = aw + 12
	Fn11145(m, aw+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
hj:
	n2 = eb + -3
	*(*int32)(unsafe.Add(a, uint32(c)+564)) = n2
	eo = cX + n2*28
	EN = *(*int64)(unsafe.Add(a, uint32(eo)+4))
	*(*int64)(unsafe.Add(a, uint32(c)+80)) = EN
	EO = *(*int64)(unsafe.Add(a, uint32(eo)+12))
	*(*int64)(unsafe.Add(a, uint32(c)+88)) = EO
	EP = *(*int64)(unsafe.Add(a, uint32(eo)+20))
	*(*int64)(unsafe.Add(a, uint32(c)+96)) = EP
	ig = *(*int32)(unsafe.Add(a, uint32(eo)))
	*(*int32)(unsafe.Add(a, uint32(c)+552)) = 0
	if ig != -1 {
		goto hl
	}
	goto hk
hx:
	yg = m.G0
	eH = yg - 16
	m.G0 = eH
	*(*int64)(unsafe.Add(a, uint32(eH))) = base.I64_extend_i32_u(int32(4667))<<32 | base.I64_extend_i32_u(eH+15)
	Fn8594(m, 16780778, eH, 19830452)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
hy:
	Fn8571(m, 4, er)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ht:
	yf = m.G0
	aA = yf - 32
	m.G0 = aA
	*(*int32)(unsafe.Add(a, uint32(aA)+12)) = n8
	*(*int32)(unsafe.Add(a, uint32(aA)+8)) = eq
	sc = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(aA)+24)) = sc | base.I64_extend_i32_u(aA+8)
	*(*int64)(unsafe.Add(a, uint32(aA)+16)) = sc | base.I64_extend_i32_u(aA+12)
	Fn8594(m, 16778292, aA+16, 19779140)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
hq:
	ye = m.G0
	az = ye - 32
	m.G0 = az
	*(*int32)(unsafe.Add(a, uint32(az)+12)) = n4
	*(*int32)(unsafe.Add(a, uint32(az)+8)) = ep
	sb = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(az)+24)) = sb | base.I64_extend_i32_u(az+8)
	*(*int64)(unsafe.Add(a, uint32(az)+16)) = sb | base.I64_extend_i32_u(az+12)
	Fn8594(m, 16778292, az+16, 19779140)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
hm:
	*(*int64)(unsafe.Add(a, uint32(c)+80)) = base.I64_extend_i32_u(int32(4955))<<32 | base.I64_extend_i32_u(c+280)
	yc = m.G0
	ay = yc - 32
	m.G0 = ay
	*(*int32)(unsafe.Add(a, uint32(ay)+16)) = c + 80
	*(*int32)(unsafe.Add(a, uint32(ay)+12)) = 16779262
	yd = 1
	*(*uint16)(unsafe.Add(a, uint32(ay)+28)) = uint16(yd)
	*(*int32)(unsafe.Add(a, uint32(ay)+24)) = 19779316
	*(*int32)(unsafe.Add(a, uint32(ay)+20)) = ay + 12
	Fn11145(m, ay+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
hv:
	cY = *(*int32)(unsafe.Add(a, uint32(c)+244))
	O = *(*int32)(unsafe.Add(a, uint32(c)+248))
	if O != 0 {
		goto hz
	}
	ij = 4
a9:
	xq = int32(*(*uint8)(unsafe.Add(a, uint32(c)+252)))
	*(*uint8)(unsafe.Add(a, uint32(c)+292)) = uint8(xq)
	*(*int32)(unsafe.Add(a, uint32(c)+288)) = O
	*(*int32)(unsafe.Add(a, uint32(c)+284)) = ij
	*(*int32)(unsafe.Add(a, uint32(c)+280)) = O
	Fn11588(m, c+280, c+200)
	a = m.M
	P = *(*int32)(unsafe.Add(a, uint32(c)+208))
	if P == 0 {
		ew = cY
		goto aj
	}
	ob = *(*int32)(unsafe.Add(a, uint32(c)+204))
	if O != P {
		goto ak
	}
	et = ob
	oc = O
	eu = cY
hA:
	xr = *(*int32)(unsafe.Add(a, uint32(eu)))
	xs = *(*int32)(unsafe.Add(a, uint32(et)))
	if xr != xs {
		goto ak
	}
	od = 4
	xt = *(*int32)(unsafe.Add(a, uint32(eu+od)))
	xu = *(*int32)(unsafe.Add(a, uint32(et+od)))
	if xt != xu {
		goto ak
	}
	oe = 8
	of = oc + -1
	if of == 0 {
		ew = cY
		goto aj
	}
	et = et + oe
	oc = of
	eu = eu + oe
	goto hA
hu:
	Fn11589(m, c+240, c+200)
	a = m.M
	ex = b1
	ey = cX
	goto ag
hz:
	er = O << 3
	es = Fn12723(m, er)
	a = m.M
	if es == 0 {
		goto hy
	}
	if er == 0 {
		ij = es
		goto a9
	}
	base.MemoryCopy(m, es, cY, er)
	ij = es
	goto a9
aj:
	Fn11589(m, c+240, c+280)
	a = m.M
	xG = *(*int32)(unsafe.Add(a, uint32(c)+280))
	if xG == 0 {
		ex = P
		ey = ew
		goto ag
	}
	xH = *(*int32)(unsafe.Add(a, uint32(c)+284))
	Fn12726(m, xH)
	a = m.M
	ex = P
	ey = ew
	goto ag
ak:
	og = P << 3
	xv = *(*int32)(unsafe.Add(a, uint32(c)+240))
	if uint32(P) <= uint32(xv-O) {
		io = cY
		ip = O
		goto ba
	}
	ev = c + 240
	xw = m.G0
	a3 = xw - 16
	m.G0 = a3
	ik = P + O
	if uint32(P) <= uint32(ik) {
		goto hB
	}
	oh = 0
	Fn8633(m, oh, oh)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ba:
	if og == 0 {
		goto hC
	}
	base.MemoryCopy(m, io+ip<<3, ob, og)
hC:
	*(*int32)(unsafe.Add(a, uint32(c)+248)) = ip + P
	Fn11583(m, c+240)
	a = m.M
	xE = int32(*(*uint8)(unsafe.Add(a, uint32(c)+212)))
	xF = int32(*(*uint8)(unsafe.Add(a, uint32(c)+252)))
	if xF != 0 {
		goto hD
	}
	ok = 0
hE:
	*(*uint8)(unsafe.Add(a, uint32(c)+252)) = uint8(ok)
	ew = io
	goto aj
hF:
	xC = *(*int32)(unsafe.Add(a, uint32(c)+244))
	xD = *(*int32)(unsafe.Add(a, uint32(c)+248))
	io = xC
	ip = xD
	goto ba
hB:
	il = 4
	oi = *(*int32)(unsafe.Add(a, uint32(ev)))
	xx = *(*int32)(unsafe.Add(a, uint32(ev)+4))
	oj = oi << 1
	if uint32(ik) < uint32(oj) {
		goto hG
	}
	im = ik
hH:
	if uint32(im) < uint32(il) {
		goto hI
	}
	in = im
hJ:
	Fn12063(m, a3+il, oi, xx, in, 4, 8)
	a = m.M
	xy = *(*int32)(unsafe.Add(a, uint32(a3)+4))
	if xy != 1 {
		goto hK
	}
	xz = *(*int32)(unsafe.Add(a, uint32(a3)+8))
	xA = *(*int32)(unsafe.Add(a, uint32(a3)+12))
	Fn8633(m, xz, xA)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
hG:
	im = oj
	goto hH
hI:
	in = il
	goto hJ
hK:
	xB = *(*int32)(unsafe.Add(a, uint32(a3)+8))
	*(*int32)(unsafe.Add(a, uint32(ev))) = in
	*(*int32)(unsafe.Add(a, uint32(ev)+4)) = xB
	m.G0 = a3 + 16
	goto hF
hD:
	ok = xE
	goto hE
ah:
	xY = *(*int32)(unsafe.Add(a, uint32(c)+552))
	if xY != 0 {
		goto hx
	}
	*(*int32)(unsafe.Add(a, uint32(c)+552)) = -1
	iu = *(*int32)(unsafe.Add(a, uint32(c)+564))
	xZ = *(*int32)(unsafe.Add(a, uint32(c)+556))
	if iu != xZ {
		goto bb
	}
	iv = 4
	eG = c + 556
	x0 = m.G0
	a5 = x0 - 16
	m.G0 = a5
	ou = *(*int32)(unsafe.Add(a, uint32(eG)))
	x1 = *(*int32)(unsafe.Add(a, uint32(eG)+4))
	ov = ou << 1
	if uint32(iv) < uint32(ov) {
		goto hL
	}
	iw = iv
hM:
	Fn12063(m, a5+iv, ou, x1, iw, 4, 28)
	a = m.M
	x2 = *(*int32)(unsafe.Add(a, uint32(a5)+4))
	if x2 != 1 {
		goto hN
	}
	x3 = *(*int32)(unsafe.Add(a, uint32(a5)+8))
	x4 = *(*int32)(unsafe.Add(a, uint32(a5)+12))
	Fn8633(m, x3, x4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ai:
	op = ax << 3
	xN = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if uint32(ax) <= uint32(xN-cZ) {
		eD = cZ
		goto bc
	}
	eC = c + 40
	xO = m.G0
	a4 = xO - 16
	m.G0 = a4
	iq = ax + cZ
	if uint32(ax) <= uint32(iq) {
		goto hO
	}
	oq = 0
	Fn8633(m, oq, oq)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bc:
	if op == 0 {
		goto hP
	}
	xV = *(*int32)(unsafe.Add(a, uint32(c)+44))
	base.MemoryCopy(m, xV+eD<<3, ez, op)
hP:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = eD + ax
	Fn11583(m, c+40)
	a = m.M
	xW = int32(*(*uint8)(unsafe.Add(a, uint32(c)+252)))
	xX = int32(*(*uint8)(unsafe.Add(a, uint32(c)+52)))
	if xX != 0 {
		goto hQ
	}
	ot = 0
hR:
	*(*uint8)(unsafe.Add(a, uint32(c)+52)) = uint8(ot)
	eE = eD
	eF = ez
	goto ah
hS:
	xU = *(*int32)(unsafe.Add(a, uint32(c)+48))
	eD = xU
	goto bc
hO:
	ir = 4
	or = *(*int32)(unsafe.Add(a, uint32(eC)))
	xP = *(*int32)(unsafe.Add(a, uint32(eC)+4))
	os = or << 1
	if uint32(iq) < uint32(os) {
		goto hT
	}
	is = iq
hU:
	if uint32(is) < uint32(ir) {
		goto hV
	}
	it = is
hW:
	Fn12063(m, a4+ir, or, xP, it, 4, 8)
	a = m.M
	xQ = *(*int32)(unsafe.Add(a, uint32(a4)+4))
	if xQ != 1 {
		goto hX
	}
	xR = *(*int32)(unsafe.Add(a, uint32(a4)+8))
	xS = *(*int32)(unsafe.Add(a, uint32(a4)+12))
	Fn8633(m, xR, xS)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
hT:
	is = os
	goto hU
hV:
	it = ir
	goto hW
hX:
	xT = *(*int32)(unsafe.Add(a, uint32(a4)+8))
	*(*int32)(unsafe.Add(a, uint32(eC))) = it
	*(*int32)(unsafe.Add(a, uint32(eC)+4)) = xT
	m.G0 = a4 + 16
	goto hS
hQ:
	ot = xW
	goto hR
bb:
	x6 = *(*int32)(unsafe.Add(a, uint32(c)+560))
	ix = x6 + iu*28
	EV = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(ix)+4)) = EV
	*(*int32)(unsafe.Add(a, uint32(ix))) = 9
	EW = *(*int64)(unsafe.Add(a, uint32(c)+48))
	*(*int64)(unsafe.Add(a, uint32(ix)+12)) = EW
	ow = 1
	*(*int32)(unsafe.Add(a, uint32(c)+564)) = iu + ow
	x7 = *(*int32)(unsafe.Add(a, uint32(c)+552))
	*(*int32)(unsafe.Add(a, uint32(c)+552)) = x7 + ow
	x8 = *(*int32)(unsafe.Add(a, uint32(c)+240))
	if x8 != 0 {
		x9 = *(*int32)(unsafe.Add(a, uint32(c)+244))
		Fn12726(m, x9)
		a = m.M
	}
	ya = *(*int32)(unsafe.Add(a, uint32(c)+200))
	if ya == 0 {
		c4 = eE
		c5 = eF
		goto i
	}
	yb = *(*int32)(unsafe.Add(a, uint32(c)+204))
	Fn12726(m, yb)
	a = m.M
	c4 = eE
	c5 = eF
	goto i
hL:
	iw = ov
	goto hM
hN:
	x5 = *(*int32)(unsafe.Add(a, uint32(a5)+8))
	*(*int32)(unsafe.Add(a, uint32(eG))) = iw
	*(*int32)(unsafe.Add(a, uint32(eG)+4)) = x5
	m.G0 = a5 + 16
	goto bb
hY:
	E5 = *(*int64)(unsafe.Add(a, uint32(c)+80))
	*(*int64)(unsafe.Add(a, uint32(e))) = E5
	E6 = *(*int64)(unsafe.Add(a, uint32(c)+88))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = E6
	E7 = *(*int64)(unsafe.Add(a, uint32(c)+96))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = E7
	*(*int32)(unsafe.Add(a, uint32(c)+280)) = iy
	if iy != 10 {
		goto gT
	}
	E8 = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+456)) = E8
	E9 = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(c)+448)) = E9
	yj = int32(*(*uint8)(unsafe.Add(a, uint32(c)+568)))
	if yj&1 == 0 {
		goto bd
	}
	r = c + 200
	yk = int32(*(*uint8)(unsafe.Add(a, uint32(r)+12)))
	if yk != 0 {
		goto hZ
	}
	iz = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if iz == 0 {
		goto h0
	}
	eJ = 0
	iA = 1
	a6 = iz
h1:
	if uint32(a6) <= uint32(eJ) {
		goto h2
	}
	iB = *(*int32)(unsafe.Add(a, uint32(r)+4))
	oy = iB + iA
	eK = int32(*(*uint8)(unsafe.Add(a, uint32(oy+-1))))
	oz = 97
	if uint32(oz) < uint32(eK) {
		goto h3
	}
	iC = oz
h4:
	eL = int32(*(*uint8)(unsafe.Add(a, uint32(oy))))
	oA = 122
	if uint32(eL) < uint32(oA) {
		goto h5
	}
	iD = oA
h6:
	if uint32(iC) <= uint32(iD) {
		goto h7
	}
	oF = iB
	c0 = a6
h8:
	oG = 65
	if uint32(oG) < uint32(eK) {
		goto h9
	}
	iF = oG
ia:
	oH = 90
	if uint32(eL) < uint32(oH) {
		goto ib
	}
	iG = oH
ic:
	if uint32(iF) <= uint32(iG) {
		goto id
	}
	oN = c0
ie:
	oO = eJ + 1
	if iz != oO {
		eJ = oO
		iA = iA + 2
		a6 = oN
		goto h1
	}
h0:
	Fn11584(m, r)
	a = m.M
	yt = 1
	*(*uint8)(unsafe.Add(a, uint32(r)+12)) = uint8(yt)
hZ:
	s = c + 240
	yu = int32(*(*uint8)(unsafe.Add(a, uint32(s)+12)))
	if yu != 0 {
		goto bd
	}
	iH = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if iH == 0 {
		goto ig
	}
	eM = 0
	iI = 1
	a7 = iH
ih:
	if uint32(a7) <= uint32(eM) {
		goto ii
	}
	iJ = *(*int32)(unsafe.Add(a, uint32(s)+4))
	oP = iJ + iI
	eN = int32(*(*uint8)(unsafe.Add(a, uint32(oP+-1))))
	oQ = 97
	if uint32(oQ) < uint32(eN) {
		goto ij
	}
	iK = oQ
ik:
	eO = int32(*(*uint8)(unsafe.Add(a, uint32(oP))))
	oR = 122
	if uint32(eO) < uint32(oR) {
		goto il
	}
	iL = oR
im:
	if uint32(iK) <= uint32(iL) {
		goto in
	}
	oW = iJ
	c1 = a7
io:
	oX = 65
	if uint32(oX) < uint32(eN) {
		goto ip
	}
	iN = oX
iq:
	oY = 90
	if uint32(eO) < uint32(oY) {
		goto ir
	}
	iO = oY
is:
	if uint32(iN) <= uint32(iO) {
		goto it
	}
	o4 = c1
iu:
	o5 = eM + 1
	if iH != o5 {
		eM = o5
		iI = iI + 2
		a7 = o4
		goto ih
	}
ig:
	Fn11584(m, s)
	a = m.M
	yD = 1
	*(*uint8)(unsafe.Add(a, uint32(s)+12)) = uint8(yD)
bd:
	switch b1 {
	default:
	case 1:
		goto iv
	case 2:
		goto iw
	}
	Fn11591(m, c+240, c+200)
	a = m.M
	eV = b1
	eW = cW
al:
	aC = *(*int32)(unsafe.Add(a, uint32(c)+248))
	if aC == 0 {
		e2 = eV
		e3 = eW
		goto am
	}
	eX = *(*int32)(unsafe.Add(a, uint32(c)+244))
	c3 = *(*int32)(unsafe.Add(a, uint32(c)+456))
	if c3 != aC {
		goto an
	}
	yW = *(*int32)(unsafe.Add(a, uint32(c)+452))
	eY = eX
	ph = aC
	eZ = yW
ix:
	yX = int32(*(*uint8)(unsafe.Add(a, uint32(eZ))))
	yY = int32(*(*uint8)(unsafe.Add(a, uint32(eY))))
	if yX != yY {
		goto an
	}
	pi = 1
	yZ = int32(*(*uint8)(unsafe.Add(a, uint32(eZ+pi))))
	pj = 255
	y0 = int32(*(*uint8)(unsafe.Add(a, uint32(eY+pi))))
	if yZ&pj != y0&pj {
		goto an
	}
	pk = 2
	pl = ph + -1
	if pl == 0 {
		e2 = c3
		e3 = eX
		goto am
	}
	eY = eY + pk
	ph = pl
	eZ = eZ + pk
	goto ix
gW:
	*(*int64)(unsafe.Add(a, uint32(c)+80)) = base.I64_extend_i32_u(int32(4955))<<32 | base.I64_extend_i32_u(c+280)
	yh = m.G0
	aB = yh - 32
	m.G0 = aB
	*(*int32)(unsafe.Add(a, uint32(aB)+16)) = c + 80
	*(*int32)(unsafe.Add(a, uint32(aB)+12)) = 16779212
	yi = 1
	*(*uint16)(unsafe.Add(a, uint32(aB)+28)) = uint16(yi)
	*(*int32)(unsafe.Add(a, uint32(aB)+24)) = 19779300
	*(*int32)(unsafe.Add(a, uint32(aB)+20)) = aB + 12
	Fn11145(m, aB+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
gX:
	ox = ed + -3
	*(*int32)(unsafe.Add(a, uint32(c)+564)) = ox
	eI = cW + ox*28
	E2 = *(*int64)(unsafe.Add(a, uint32(eI)+4))
	*(*int64)(unsafe.Add(a, uint32(c)+80)) = E2
	E3 = *(*int64)(unsafe.Add(a, uint32(eI)+12))
	*(*int64)(unsafe.Add(a, uint32(c)+88)) = E3
	E4 = *(*int64)(unsafe.Add(a, uint32(eI)+20))
	*(*int64)(unsafe.Add(a, uint32(c)+96)) = E4
	iy = *(*int32)(unsafe.Add(a, uint32(eI)))
	*(*int32)(unsafe.Add(a, uint32(c)+552)) = 0
	if iy != -1 {
		goto hY
	}
	goto gY
h2:
	Fn8611(m, eJ, a6, 19779140)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h7:
	oB = -32
	yl = iD + oB
	ym = iC + oB
	yn = *(*int32)(unsafe.Add(a, uint32(r)))
	if a6 != yn {
		iE = iB
		goto iy
	}
	Fn11922(m, r)
	a = m.M
	yo = *(*int32)(unsafe.Add(a, uint32(r)+4))
	iE = yo
iy:
	oC = 1
	oD = a6 + oC
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = oD
	oE = iE + a6<<(uint(oC)%32)
	*(*uint8)(unsafe.Add(a, uint32(oE)+1)) = uint8(yl)
	*(*uint8)(unsafe.Add(a, uint32(oE))) = uint8(ym)
	oF = iE
	c0 = oD
	goto h8
h3:
	iC = eK
	goto h4
h5:
	iD = eL
	goto h6
id:
	oI = 32
	yp = iG + oI
	yq = iF + oI
	yr = *(*int32)(unsafe.Add(a, uint32(r)))
	if c0 != yr {
		oJ = oF
		goto iz
	}
	Fn11922(m, r)
	a = m.M
	ys = *(*int32)(unsafe.Add(a, uint32(r)+4))
	oJ = ys
iz:
	oK = 1
	oL = c0 + oK
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = oL
	oM = oJ + c0<<(uint(oK)%32)
	*(*uint8)(unsafe.Add(a, uint32(oM)+1)) = uint8(yp)
	*(*uint8)(unsafe.Add(a, uint32(oM))) = uint8(yq)
	oN = oL
	goto ie
h9:
	iF = eK
	goto ia
ib:
	iG = eL
	goto ic
ii:
	Fn8611(m, eM, a7, 19779140)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
in:
	oS = -32
	yv = iL + oS
	yw = iK + oS
	yx = *(*int32)(unsafe.Add(a, uint32(s)))
	if a7 != yx {
		iM = iJ
		goto iA
	}
	Fn11922(m, s)
	a = m.M
	yy = *(*int32)(unsafe.Add(a, uint32(s)+4))
	iM = yy
iA:
	oT = 1
	oU = a7 + oT
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = oU
	oV = iM + a7<<(uint(oT)%32)
	*(*uint8)(unsafe.Add(a, uint32(oV)+1)) = uint8(yv)
	*(*uint8)(unsafe.Add(a, uint32(oV))) = uint8(yw)
	oW = iM
	c1 = oU
	goto io
ij:
	iK = eN
	goto ik
il:
	iL = eO
	goto im
it:
	oZ = 32
	yz = iO + oZ
	yA = iN + oZ
	yB = *(*int32)(unsafe.Add(a, uint32(s)))
	if c1 != yB {
		o0 = oW
		goto iB
	}
	Fn11922(m, s)
	a = m.M
	yC = *(*int32)(unsafe.Add(a, uint32(s)+4))
	o0 = yC
iB:
	o1 = 1
	o2 = c1 + o1
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = o2
	o3 = o0 + c1<<(uint(o1)%32)
	*(*uint8)(unsafe.Add(a, uint32(o3)+1)) = uint8(yz)
	*(*uint8)(unsafe.Add(a, uint32(o3))) = uint8(yA)
	o4 = o2
	goto iu
ip:
	iN = eN
	goto iq
ir:
	iO = eO
	goto is
iw:
	c2 = *(*int32)(unsafe.Add(a, uint32(c)+244))
	Q = *(*int32)(unsafe.Add(a, uint32(c)+248))
	if Q == 0 {
		iP = 1
		goto be
	}
	eP = Q << 1
	eQ = Fn12723(m, eP)
	a = m.M
	if eQ == 0 {
		goto gS
	}
	if eP == 0 {
		iP = eQ
		goto be
	}
	base.MemoryCopy(m, eQ, c2, eP)
	iP = eQ
be:
	yE = int32(*(*uint8)(unsafe.Add(a, uint32(c)+252)))
	*(*uint8)(unsafe.Add(a, uint32(c)+292)) = uint8(yE)
	*(*int32)(unsafe.Add(a, uint32(c)+288)) = Q
	*(*int32)(unsafe.Add(a, uint32(c)+284)) = iP
	*(*int32)(unsafe.Add(a, uint32(c)+280)) = Q
	Fn11591(m, c+280, c+200)
	a = m.M
	R = *(*int32)(unsafe.Add(a, uint32(c)+208))
	if R == 0 {
		eU = c2
		goto ao
	}
	o6 = *(*int32)(unsafe.Add(a, uint32(c)+204))
	if Q != R {
		goto ap
	}
	eR = o6
	o7 = Q
	eS = c2
iC:
	yF = int32(*(*uint8)(unsafe.Add(a, uint32(eS))))
	yG = int32(*(*uint8)(unsafe.Add(a, uint32(eR))))
	if yF != yG {
		goto ap
	}
	o8 = 1
	yH = int32(*(*uint8)(unsafe.Add(a, uint32(eS+o8))))
	o9 = 255
	yI = int32(*(*uint8)(unsafe.Add(a, uint32(eR+o8))))
	if yH&o9 != yI&o9 {
		goto ap
	}
	pa = 2
	pb = o7 + -1
	if pb == 0 {
		eU = c2
		goto ao
	}
	eR = eR + pa
	o7 = pb
	eS = eS + pa
	goto iC
iv:
	Fn11592(m, c+240, c+200)
	a = m.M
	eV = b1
	eW = cW
	goto al
ao:
	Fn11592(m, c+240, c+280)
	a = m.M
	yU = *(*int32)(unsafe.Add(a, uint32(c)+280))
	if yU == 0 {
		eV = R
		eW = eU
		goto al
	}
	yV = *(*int32)(unsafe.Add(a, uint32(c)+284))
	Fn12726(m, yV)
	a = m.M
	eV = R
	eW = eU
	goto al
ap:
	pc = R << 1
	yJ = *(*int32)(unsafe.Add(a, uint32(c)+240))
	if uint32(R) <= uint32(yJ-Q) {
		iU = c2
		iV = Q
		goto bf
	}
	eT = c + 240
	yK = m.G0
	a8 = yK - 16
	m.G0 = a8
	iQ = R + Q
	if uint32(R) <= uint32(iQ) {
		goto iD
	}
	pd = 0
	Fn8633(m, pd, pd)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bf:
	if pc == 0 {
		goto iE
	}
	base.MemoryCopy(m, iU+iV<<1, o6, pc)
iE:
	*(*int32)(unsafe.Add(a, uint32(c)+248)) = iV + R
	Fn11584(m, c+240)
	a = m.M
	yS = int32(*(*uint8)(unsafe.Add(a, uint32(c)+212)))
	yT = int32(*(*uint8)(unsafe.Add(a, uint32(c)+252)))
	if yT != 0 {
		goto iF
	}
	pg = 0
iG:
	*(*uint8)(unsafe.Add(a, uint32(c)+252)) = uint8(pg)
	eU = iU
	goto ao
iH:
	yQ = *(*int32)(unsafe.Add(a, uint32(c)+244))
	yR = *(*int32)(unsafe.Add(a, uint32(c)+248))
	iU = yQ
	iV = yR
	goto bf
iD:
	iR = 4
	pe = *(*int32)(unsafe.Add(a, uint32(eT)))
	yL = *(*int32)(unsafe.Add(a, uint32(eT)+4))
	pf = pe << 1
	if uint32(iQ) < uint32(pf) {
		goto iI
	}
	iS = iQ
iJ:
	if uint32(iS) < uint32(iR) {
		goto iK
	}
	iT = iS
iL:
	Fn12063(m, a8+iR, pe, yL, iT, 1, 2)
	a = m.M
	yM = *(*int32)(unsafe.Add(a, uint32(a8)+4))
	if yM != 1 {
		goto iM
	}
	yN = *(*int32)(unsafe.Add(a, uint32(a8)+8))
	yO = *(*int32)(unsafe.Add(a, uint32(a8)+12))
	Fn8633(m, yN, yO)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
iI:
	iS = pf
	goto iJ
iK:
	iT = iR
	goto iL
iM:
	yP = *(*int32)(unsafe.Add(a, uint32(a8)+8))
	*(*int32)(unsafe.Add(a, uint32(eT))) = iT
	*(*int32)(unsafe.Add(a, uint32(eT)+4)) = yP
	m.G0 = a8 + 16
	goto iH
iF:
	pg = yS
	goto iG
am:
	zc = *(*int32)(unsafe.Add(a, uint32(c)+552))
	if zc != 0 {
		goto gR
	}
	*(*int32)(unsafe.Add(a, uint32(c)+552)) = -1
	i0 = *(*int32)(unsafe.Add(a, uint32(c)+564))
	zd = *(*int32)(unsafe.Add(a, uint32(c)+556))
	if i0 != zd {
		goto bg
	}
	i1 = 4
	e4 = c + 556
	ze = m.G0
	ba = ze - 16
	m.G0 = ba
	pr = *(*int32)(unsafe.Add(a, uint32(e4)))
	zf = *(*int32)(unsafe.Add(a, uint32(e4)+4))
	ps = pr << 1
	if uint32(i1) < uint32(ps) {
		goto iN
	}
	i2 = i1
iO:
	Fn12063(m, ba+i1, pr, zf, i2, 4, 28)
	a = m.M
	zg = *(*int32)(unsafe.Add(a, uint32(ba)+4))
	if zg != 1 {
		goto iP
	}
	zh = *(*int32)(unsafe.Add(a, uint32(ba)+8))
	zi = *(*int32)(unsafe.Add(a, uint32(ba)+12))
	Fn8633(m, zh, zi)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
an:
	pm = aC << 1
	y1 = *(*int32)(unsafe.Add(a, uint32(c)+448))
	if uint32(aC) <= uint32(y1-c3) {
		e1 = c3
		goto bh
	}
	e0 = c + 448
	y2 = m.G0
	a9 = y2 - 16
	m.G0 = a9
	iW = aC + c3
	if uint32(aC) <= uint32(iW) {
		goto iQ
	}
	pn = 0
	Fn8633(m, pn, pn)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bh:
	if pm == 0 {
		goto iR
	}
	y9 = *(*int32)(unsafe.Add(a, uint32(c)+452))
	base.MemoryCopy(m, y9+e1<<1, eX, pm)
iR:
	*(*int32)(unsafe.Add(a, uint32(c)+456)) = e1 + aC
	Fn11584(m, c+448)
	a = m.M
	za = int32(*(*uint8)(unsafe.Add(a, uint32(c)+252)))
	zb = int32(*(*uint8)(unsafe.Add(a, uint32(c)+460)))
	if zb != 0 {
		goto iS
	}
	pq = 0
iT:
	*(*uint8)(unsafe.Add(a, uint32(c)+460)) = uint8(pq)
	e2 = e1
	e3 = eX
	goto am
iU:
	y8 = *(*int32)(unsafe.Add(a, uint32(c)+456))
	e1 = y8
	goto bh
iQ:
	iX = 4
	po = *(*int32)(unsafe.Add(a, uint32(e0)))
	y3 = *(*int32)(unsafe.Add(a, uint32(e0)+4))
	pp = po << 1
	if uint32(iW) < uint32(pp) {
		goto iV
	}
	iY = iW
iW:
	if uint32(iY) < uint32(iX) {
		goto iX
	}
	iZ = iY
iY:
	Fn12063(m, a9+iX, po, y3, iZ, 1, 2)
	a = m.M
	y4 = *(*int32)(unsafe.Add(a, uint32(a9)+4))
	if y4 != 1 {
		goto iZ
	}
	y5 = *(*int32)(unsafe.Add(a, uint32(a9)+8))
	y6 = *(*int32)(unsafe.Add(a, uint32(a9)+12))
	Fn8633(m, y5, y6)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
iV:
	iY = pp
	goto iW
iX:
	iZ = iX
	goto iY
iZ:
	y7 = *(*int32)(unsafe.Add(a, uint32(a9)+8))
	*(*int32)(unsafe.Add(a, uint32(e0))) = iZ
	*(*int32)(unsafe.Add(a, uint32(e0)+4)) = y7
	m.G0 = a9 + 16
	goto iU
iS:
	pq = za
	goto iT
bg:
	zk = *(*int32)(unsafe.Add(a, uint32(c)+560))
	i3 = zk + i0*28
	Fa = *(*int64)(unsafe.Add(a, uint32(c)+448))
	*(*int64)(unsafe.Add(a, uint32(i3)+4)) = Fa
	*(*int32)(unsafe.Add(a, uint32(i3))) = 10
	Fb = *(*int64)(unsafe.Add(a, uint32(c)+456))
	*(*int64)(unsafe.Add(a, uint32(i3)+12)) = Fb
	pt = 1
	*(*int32)(unsafe.Add(a, uint32(c)+564)) = i0 + pt
	zl = *(*int32)(unsafe.Add(a, uint32(c)+552))
	*(*int32)(unsafe.Add(a, uint32(c)+552)) = zl + pt
	zm = *(*int32)(unsafe.Add(a, uint32(c)+240))
	if zm != 0 {
		zn = *(*int32)(unsafe.Add(a, uint32(c)+244))
		Fn12726(m, zn)
		a = m.M
	}
	zo = *(*int32)(unsafe.Add(a, uint32(c)+200))
	if zo == 0 {
		c4 = e2
		c5 = e3
		goto i
	}
	zp = *(*int32)(unsafe.Add(a, uint32(c)+204))
	Fn12726(m, zp)
	a = m.M
	c4 = e2
	c5 = e3
	goto i
iN:
	i2 = ps
	goto iO
iP:
	zj = *(*int32)(unsafe.Add(a, uint32(ba)+8))
	*(*int32)(unsafe.Add(a, uint32(e4))) = i2
	*(*int32)(unsafe.Add(a, uint32(e4)+4)) = zj
	m.G0 = ba + 16
	goto bg
i0:
	e7 = px
	e8 = py
	i7 = pz
	goto ac
gk:
	i6 = pB
	goto gl
gm:
	zy = *(*int32)(unsafe.Add(a, uint32(bb)+8))
	*(*int32)(unsafe.Add(a, uint32(e6))) = i6
	*(*int32)(unsafe.Add(a, uint32(e6)+4)) = zy
	m.G0 = bb + 16
	goto i0
gr:
	pE = 4
	goto gs
a2:
	zK = *(*int32)(unsafe.Add(a, uint32(c)+416))
	b2 = zK + jd*24
	*(*int32)(unsafe.Add(a, uint32(b2)+20)) = fb
	*(*int32)(unsafe.Add(a, uint32(b2)+16)) = fa
	*(*int32)(unsafe.Add(a, uint32(b2)+12)) = jb
	*(*int32)(unsafe.Add(a, uint32(b2)+8)) = e9
	*(*int32)(unsafe.Add(a, uint32(b2)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(b2))) = d3
	*(*int32)(unsafe.Add(a, uint32(c)+420)) = jd + 1
	u = ja
	d2 = e9
	nj = fa
	hN = jc
	bZ = fb
	goto a1
gn:
	jf = pG
	goto gp
gq:
	zJ = *(*int32)(unsafe.Add(a, uint32(bc)+8))
	*(*int32)(unsafe.Add(a, uint32(N))) = jf
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = zJ
	m.G0 = bc + 16
	goto a2
aZ:
	fd = jm + bT*20
	*(*int64)(unsafe.Add(a, uint32(fd)+12)) = j6
	*(*int32)(unsafe.Add(a, uint32(fd)+8)) = jj
	*(*int32)(unsafe.Add(a, uint32(fd)+4)) = ji
	*(*int32)(unsafe.Add(a, uint32(fd))) = aP
	pO = bT + 1
	*(*int32)(unsafe.Add(a, uint32(c)+408)) = pO
	bS = jm
	aP = jh
	K = aY
	bT = pO
	L = aZ
	y = a0
	goto aJ
i1:
	zU = *(*int32)(unsafe.Add(a, uint32(c)+404))
	jm = zU
	goto aZ
gb:
	jl = pN
	goto gc
gd:
	zT = *(*int32)(unsafe.Add(a, uint32(bd)+8))
	*(*int32)(unsafe.Add(a, uint32(fc))) = jl
	*(*int32)(unsafe.Add(a, uint32(fc)+4)) = zT
	m.G0 = bd + 16
	goto i1
bi:
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = jr
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = pQ
	*(*int32)(unsafe.Add(a, uint32(S))) = js
	*(*int32)(unsafe.Add(a, uint32(S)+16)) = jq + -1
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = jr + 8
	*(*int32)(unsafe.Add(a, uint32(c)+408)) = ff
	bS = fe
	aP = jr
	K = S
	bT = ff
	L = aE
	y = aF
	goto aJ
i2:
	*(*int32)(unsafe.Add(a, uint32(c)+408)) = jp
	zZ = *(*int32)(unsafe.Add(a, uint32(c)+552))
	if zZ != 0 {
		goto fl
	}
	*(*int32)(unsafe.Add(a, uint32(c)+552)) = -1
	jt = *(*int32)(unsafe.Add(a, uint32(c)+564))
	z0 = *(*int32)(unsafe.Add(a, uint32(c)+556))
	if jt != z0 {
		goto bj
	}
	ju = 4
	fh = c + 556
	z1 = m.G0
	be = z1 - 16
	m.G0 = be
	pS = *(*int32)(unsafe.Add(a, uint32(fh)))
	z2 = *(*int32)(unsafe.Add(a, uint32(fh)+4))
	pT = pS << 1
	if uint32(ju) < uint32(pT) {
		goto i3
	}
	jv = ju
i4:
	Fn12063(m, be+ju, pS, z2, jv, 4, 28)
	a = m.M
	z3 = *(*int32)(unsafe.Add(a, uint32(be)+4))
	if z3 != 1 {
		goto i5
	}
	z4 = *(*int32)(unsafe.Add(a, uint32(be)+8))
	z5 = *(*int32)(unsafe.Add(a, uint32(be)+12))
	Fn8633(m, z4, z5)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
eF:
	if jq != 0 {
		goto i2
	}
	goto aL
eE:
	if jq == 0 {
		goto aL
	}
	goto bi
bj:
	z7 = *(*int32)(unsafe.Add(a, uint32(c)+560))
	*(*int32)(unsafe.Add(a, uint32(z7+jt*28))) = 15
	pU = 1
	*(*int32)(unsafe.Add(a, uint32(c)+564)) = jt + pU
	z8 = *(*int32)(unsafe.Add(a, uint32(c)+552))
	*(*int32)(unsafe.Add(a, uint32(c)+552)) = z8 + pU
	goto bi
i3:
	jv = pT
	goto i4
i5:
	z6 = *(*int32)(unsafe.Add(a, uint32(be)+8))
	*(*int32)(unsafe.Add(a, uint32(fh))) = jv
	*(*int32)(unsafe.Add(a, uint32(fh)+4)) = z6
	m.G0 = be + 16
	goto bj
aO:
	pX = dL
	pY = my
	pZ = g8
	goto e3
e4:
	p4 = T << 2
	b5 = Fn12723(m, p4)
	a = m.M
	if b5 == 0 {
		goto e2
	}
	p5 = T & 3
	if uint32(T) < 4 {
		jA = 0
		goto i6
	}
	b6 = b5
	p6 = 0
	b7 = pV + 84
i7:
	*(*int32)(unsafe.Add(a, uint32(b6+12))) = b7
	*(*int32)(unsafe.Add(a, uint32(b6+8))) = b7 + -28
	p7 = 4
	*(*int32)(unsafe.Add(a, uint32(b6+p7))) = b7 + -56
	*(*int32)(unsafe.Add(a, uint32(b6))) = b7 + -84
	jz = p6 + p7
	if T&-4 != jz {
		b6 = b6 + 16
		p6 = jz
		b7 = b7 + 112
		goto i7
	}
	if p5 == 0 {
		goto i8
	}
	jA = jz
i6:
	jB = b5 + jA<<2
	p8 = p5
	jC = pV + jA*28
i9:
	*(*int32)(unsafe.Add(a, uint32(jB))) = jC
	p9 = p8 + -1
	if p9 != 0 {
		jB = jB + 4
		p8 = p9
		jC = jC + 28
		goto i9
	}
i8:
	qa = Fn11596(m, d+280, b5, T)
	a = m.M
	Fn11597(m, d+80, qa, b5, T)
	a = m.M
	l = qa
	qb = b5
	goto e5
aP:
	Fn12726(m, qb)
	a = m.M
	goto aQ
e6:
	qm = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = qm + 1
	if qm < 0 {
		goto aN
	}
	fj = Fn12723(m, 8)
	a = m.M
	if fj == 0 {
		goto e1
	}
	*(*int32)(unsafe.Add(a, uint32(fj)+4)) = jD
	*(*int32)(unsafe.Add(a, uint32(fj))) = c6
	if p1 != 0 {
		fl = p0
		goto ja
	}
	qn = *(*int32)(unsafe.Add(a, _consts[108]))
	if qn != 0 {
		jF = qn
		goto bk
	}
	Az = *(*int32)(unsafe.Add(a, _consts[109]))
	AA = m.T0[Az].(func(*base.Module) int32)(m)
	a = m.M
	c7 = Fn12723(m, 4)
	a = m.M
	if c7 == 0 {
		goto e0
	}
	*(*int32)(unsafe.Add(a, uint32(c7))) = AA
	AB = 0
	fk = *(*int32)(unsafe.Add(a, _consts[108]))
	if fk != 0 {
		goto jb
	}
	qo = c7
jc:
	*(*int32)(unsafe.Add(a, _consts[108])) = qo
	if fk != 0 {
		goto jd
	}
	jF = c7
bk:
	AC = *(*int32)(unsafe.Add(a, uint32(jF)))
	fl = AC
ja:
	AD = m.G0
	p = AD - 16
	m.G0 = p
	if 67108863 < uint32(fl) {
		goto bl
	}
	qp = 1
	if uint32(qp) < uint32(fl) {
		goto je
	}
	c8 = qp
jf:
	jG = c8 << 6
	if 2147483585 <= uint32(jG) {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = 0
	AE = Fn12730(m, p+12, 64, jG)
	a = m.M
	if AE != 0 {
		goto bm
	}
	jH = *(*int32)(unsafe.Add(a, uint32(p)+12))
	if jH == 0 {
		goto bm
	}
	qq = 0
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = qq
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = jH
	*(*int32)(unsafe.Add(a, uint32(p))) = c8
	jI = qq
	qr = jH
	jJ = 12
	jK = c8
jg:
	if jI != jK {
		jL = qr
		qs = jK
		goto jh
	}
	Fn11652(m, p)
	a = m.M
	AF = *(*int32)(unsafe.Add(a, uint32(p)+4))
	AG = *(*int32)(unsafe.Add(a, uint32(p)))
	jL = AF
	qs = AG
jh:
	jM = jL + jJ
	qt = 0
	*(*int32)(unsafe.Add(a, uint32(jM))) = qt
	*(*int64)(unsafe.Add(a, uint32(jM+-8))) = 17179869184
	*(*uint8)(unsafe.Add(a, uint32(jM+-12))) = uint8(qt)
	jN = jI + 1
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = jN
	if c8 != jN {
		jI = jN
		qr = jL
		jJ = jJ + 64
		jK = qs
		goto jg
	}
	aG = Fn12722(m, 776)
	a = m.M
	if aG == 0 {
		goto ji
	}
	*(*int32)(unsafe.Add(a, uint32(aG)+760)) = 0
	*(*int32)(unsafe.Add(a, uint32(aG)+756)) = 19767364
	*(*int32)(unsafe.Add(a, uint32(aG)+752)) = fj
	*(*int32)(unsafe.Add(a, uint32(aG))) = 2
	Fl = *(*int64)(unsafe.Add(a, uint32(p)))
	*(*int64)(unsafe.Add(a, uint32(aG)+764)) = Fl
	AH = *(*int32)(unsafe.Add(a, uint32(p)+8))
	*(*int32)(unsafe.Add(a, uint32(aG)+772)) = AH
	m.G0 = p + 16
	b8 = Fn12723(m, 20)
	a = m.M
	if b8 == 0 {
		goto eZ
	}
	*(*int32)(unsafe.Add(a, uint32(b8)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(b8)+12)) = jD
	*(*int32)(unsafe.Add(a, uint32(b8)+8)) = c6
	*(*int64)(unsafe.Add(a, uint32(b8))) = 4294967297
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = aG
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = b8
	*(*int32)(unsafe.Add(a, uint32(k))) = 2
	if T == 0 {
		goto aQ
	}
	goto aP
jb:
	qo = fk
	goto jc
jd:
	Fn12726(m, c7)
	a = m.M
	jF = fk
	goto bk
ji:
	Fn8571(m, 8, 776)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bm:
	Fn8633(m, 64, jG)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bl:
	Fn8632(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
je:
	c8 = fl
	goto jf
e:
	Fn12725(m, b9)
	a = m.M
	goto h
fg:
	qC = *(*int32)(unsafe.Add(a, uint32(i)+8))
	qD = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if qD == 0 {
		goto jj
	}
	qE = qD
	da = qC
jk:
	Fn11599(m, da)
	a = m.M
	Fn11600(m, da)
	a = m.M
	AS = *(*int32)(unsafe.Add(a, uint32(da+24)))
	Fn12725(m, AS)
	a = m.M
	qF = qE + -1
	if qF != 0 {
		qE = qF
		da = da + 28
		goto jk
	}
jj:
	AT = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if AT == 0 {
		goto h
	}
	b9 = qC
	goto e
ff:
	qB = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if qB == 0 {
		goto bn
	}
	AQ = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if AQ == 0 {
		goto bn
	}
	Fn12725(m, qB)
	a = m.M
bn:
	fn = *(*int32)(unsafe.Add(a, uint32(i)+4))
	Fn11599(m, fn)
	a = m.M
	Fn11600(m, fn)
	a = m.M
	AR = *(*int32)(unsafe.Add(a, uint32(fn)+24))
	Fn12725(m, AR)
	a = m.M
	b9 = fn
	goto e
fe:
	fm = *(*int32)(unsafe.Add(a, uint32(i)+12))
	Fn11599(m, fm)
	a = m.M
	Fn11600(m, fm)
	a = m.M
	AP = *(*int32)(unsafe.Add(a, uint32(fm)+24))
	Fn12725(m, AP)
	a = m.M
	b9 = fm
	goto e
fd:
	AN = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if AN == 0 {
		goto h
	}
	AO = *(*int32)(unsafe.Add(a, uint32(i)+12))
	b9 = AO
	goto e
fc:
	AL = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if AL == 0 {
		goto h
	}
	AM = *(*int32)(unsafe.Add(a, uint32(i)+4))
	b9 = AM
	goto e
fh:
	qx = *(*int32)(unsafe.Add(a, uint32(i)+8))
	qy = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if qy == 0 {
		goto jl
	}
	qz = qy
	c9 = qx
jm:
	Fn11599(m, c9)
	a = m.M
	Fn11600(m, c9)
	a = m.M
	AJ = *(*int32)(unsafe.Add(a, uint32(c9+24)))
	Fn12725(m, AJ)
	a = m.M
	qA = qz + -1
	if qA != 0 {
		qz = qA
		c9 = c9 + 28
		goto jm
	}
jl:
	AK = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if AK == 0 {
		goto h
	}
	b9 = qx
	goto e
eJ:
	Fn8672(m, 19631636, 43, 20089664)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
eH:
	q1 = 0
	Bf = m.G0
	de = Bf - 16
	m.G0 = de
	*(*int32)(unsafe.Add(a, uint32(de)+12)) = 20089660
	*(*int32)(unsafe.Add(a, uint32(de)+8)) = c + 280
	q2 = 19630168
	Fn9160(m, q1, de+8, q2, de+12, q2, q1, c, 20089680)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
eI:
	Be = m.G0
	ft = Be - 16
	m.G0 = ft
	*(*int64)(unsafe.Add(a, uint32(ft))) = base.I64_extend_i32_u(int32(4667))<<32 | base.I64_extend_i32_u(ft+15)
	Fn8594(m, 16780778, ft, 19830436)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
eG:
	Bd = m.G0
	fs = Bd - 16
	m.G0 = fs
	*(*int64)(unsafe.Add(a, uint32(fs))) = base.I64_extend_i32_u(int32(4938))<<32 | base.I64_extend_i32_u(fs+15)
	Fn8594(m, 16780778, fs, 20089644)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bo:
	if uint32(db) < 9 {
		goto j
	}
	bf = c + 280
	qY = *(*int32)(unsafe.Add(a, uint32(bf)))
	qZ = qY + -7
	if uint32(qY) < uint32(qZ) {
		goto jn
	}
	q0 = qZ
jo:
	switch q0 {
	case 0:
		goto jp
	case 1:
		goto jq
	case 2:
		goto jr
	case 3:
		goto js
	default:
	}
j:
	Ba = *(*int32)(unsafe.Add(a, uint32(c)+80))
	Bb = *(*int32)(unsafe.Add(a, uint32(c)+84))
	Fs = *(*int64)(unsafe.Add(a, uint32(c)+88))
	Bc = *(*int32)(unsafe.Add(a, uint32(c)+96))
	Ft = *(*int64)(unsafe.Add(a, uint32(c)+100))
	H = cJ
	q3 = cK
	q = c
	jR = Bc
	jS = Bb
	jT = -1
	j9 = Ft
	q4 = qM
	q5 = qN
	q6 = cL
	q7 = cM
	q8 = e
	q9 = cN
	jU = Ba
	ra = aE
	ka = Fs
	kb = Ed
	rb = cO
	rc = N
	rd = cP
	re = cQ
	rf = cR
	rg = cS
	rh = aF
	goto aM
eN:
	dc = c + 80
	A0 = m.G0
	fq = A0 - 16
	m.G0 = fq
	A1 = *(*int32)(unsafe.Add(a, uint32(e)))
	U = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if uint32(A1) <= uint32(U) {
		goto jt
	}
	qU = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if U != 0 {
		goto ju
	}
	Fn12725(m, qU)
	a = m.M
jv:
	x = Fn12722(m, 52)
	a = m.M
	if x == 0 {
		goto jw
	}
	j8 = 0
	*(*int64)(unsafe.Add(a, uint32(x)+20)) = j8
	qW = 1
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = qW
	se = 1
	*(*int64)(unsafe.Add(a, uint32(x)+8)) = se
	*(*int64)(unsafe.Add(a, uint32(x))) = se
	*(*int64)(unsafe.Add(a, uint32(x)+28)) = j8
	*(*int64)(unsafe.Add(a, uint32(x)+36)) = j8
	jQ = 0
	*(*int32)(unsafe.Add(a, uint32(x)+44)) = jQ
	*(*uint8)(unsafe.Add(a, uint32(x)+50)) = uint8(jQ)
	*(*uint16)(unsafe.Add(a, uint32(x)+48)) = uint16(qW)
	*(*int32)(unsafe.Add(a, uint32(dc))) = jQ
	qX = x
jx:
	*(*int32)(unsafe.Add(a, uint32(dc)+24)) = qX
	m.G0 = fq + 16
	goto bo
eM:
	AZ = *(*int32)(unsafe.Add(a, uint32(c)+304))
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = AZ
	Fp = *(*int64)(unsafe.Add(a, uint32(c)+296))
	*(*int64)(unsafe.Add(a, uint32(c)+96)) = Fp
	Fq = *(*int64)(unsafe.Add(a, uint32(c)+288))
	*(*int64)(unsafe.Add(a, uint32(c)+88)) = Fq
	Fr = *(*int64)(unsafe.Add(a, uint32(c)+280))
	*(*int64)(unsafe.Add(a, uint32(c)+80)) = Fr
	goto bo
eK:
	qT = 0
	goto eL
jw:
	Fn8571(m, 4, 52)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bp:
	Fn8838(m, fq+4, jP, U)
	a = m.M
	A3 = *(*int32)(unsafe.Add(a, uint32(fq)+4))
	t = Fn12722(m, 52)
	a = m.M
	if t == 0 {
		goto jy
	}
	j7 = 0
	*(*int64)(unsafe.Add(a, uint32(t)+20)) = j7
	dd = 1
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = dd
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = U
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = dd
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = U
	*(*int32)(unsafe.Add(a, uint32(t))) = dd
	*(*int64)(unsafe.Add(a, uint32(t)+28)) = j7
	*(*int64)(unsafe.Add(a, uint32(t)+36)) = j7
	*(*int32)(unsafe.Add(a, uint32(t)+44)) = 0
	A4 = 257
	*(*uint16)(unsafe.Add(a, uint32(t)+49)) = uint16(A4)
	*(*int32)(unsafe.Add(a, uint32(dc)+8)) = U
	*(*int32)(unsafe.Add(a, uint32(dc)+4)) = jP
	*(*int32)(unsafe.Add(a, uint32(dc))) = dd
	A5 = A3 ^ dd
	*(*uint8)(unsafe.Add(a, uint32(t)+48)) = uint8(A5)
	qX = t
	goto jx
jt:
	if U == 0 {
		goto jv
	}
	A2 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	jP = A2
	goto bp
ju:
	qV = Fn12728(m, qU, U)
	a = m.M
	if qV != 0 {
		jP = qV
		goto bp
	}
	Fn8633(m, 1, U)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
jy:
	Fn8571(m, 4, 52)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
u:
	A9 = *(*int32)(unsafe.Add(a, uint32(bf+fr)))
	Fn12725(m, A9)
	a = m.M
	goto j
js:
	A8 = *(*int32)(unsafe.Add(a, uint32(bf)+4))
	if A8 == 0 {
		goto j
	}
	fr = 8
	goto u
jr:
	A7 = *(*int32)(unsafe.Add(a, uint32(bf)+4))
	if A7 == 0 {
		goto j
	}
	fr = 8
	goto u
jq:
	A6 = *(*int32)(unsafe.Add(a, uint32(bf)+4))
	if A6 == 0 {
		goto j
	}
	fr = 8
	goto u
jp:
	Fn11599(m, bf)
	a = m.M
	Fn12085(m, bf)
	a = m.M
	fr = 24
	goto u
jn:
	q0 = 0
	goto jo
eP:
	jW = q + 552
	rq = *(*int32)(unsafe.Add(a, uint32(jW)+8))
	rr = *(*int32)(unsafe.Add(a, uint32(jW)+12))
	if rr == 0 {
		goto jz
	}
	rs = rr
	W = rq
jA:
	rt = *(*int32)(unsafe.Add(a, uint32(W)))
	ru = rt + -7
	if uint32(rt) < uint32(ru) {
		goto jB
	}
	rv = ru
jC:
	switch rv {
	case 0:
		goto jD
	case 1:
		goto jE
	case 2:
		goto jF
	case 3:
		goto jG
	default:
	}
v:
	rx = rs + -1
	if rx != 0 {
		rs = rx
		W = W + 28
		goto jA
	}
jz:
	Bw = *(*int32)(unsafe.Add(a, uint32(jW)+4))
	if Bw == 0 {
		goto jH
	}
	Fn12725(m, rq)
	a = m.M
jH:
	jX = *(*int32)(unsafe.Add(a, uint32(q)+36))
	Bx = *(*int32)(unsafe.Add(a, uint32(q)+28))
	if jX != Bx {
		goto bq
	}
	fL = q + 28
	By = m.G0
	bg = By - 16
	m.G0 = bg
	jY = 4
	ry = *(*int32)(unsafe.Add(a, uint32(fL)))
	Bz = *(*int32)(unsafe.Add(a, uint32(fL)+4))
	rz = ry << 1
	if uint32(jY) < uint32(rz) {
		goto jI
	}
	jZ = jY
jJ:
	Fn12063(m, bg+jY, ry, Bz, jZ, 4, 28)
	a = m.M
	BA = *(*int32)(unsafe.Add(a, uint32(bg)+4))
	if BA != 1 {
		goto jK
	}
	BB = *(*int32)(unsafe.Add(a, uint32(bg)+8))
	BC = *(*int32)(unsafe.Add(a, uint32(bg)+12))
	Fn8633(m, BB, BC)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
br:
	Bq = *(*int32)(unsafe.Add(a, uint32(V+ro)))
	Fn12725(m, Bq)
	a = m.M
	goto t
aq:
	ro = 8
	goto br
eX:
	Bp = *(*int32)(unsafe.Add(a, uint32(V+4)))
	if Bp == 0 {
		goto t
	}
	goto aq
eW:
	Bo = *(*int32)(unsafe.Add(a, uint32(V+4)))
	if Bo != 0 {
		goto aq
	}
	goto t
eV:
	Bn = *(*int32)(unsafe.Add(a, uint32(V+4)))
	if Bn != 0 {
		goto aq
	}
	goto t
eU:
	Fn11599(m, V)
	a = m.M
	Fn11600(m, V)
	a = m.M
	ro = 24
	goto br
eS:
	rn = 0
	goto eT
bs:
	Bv = *(*int32)(unsafe.Add(a, uint32(W+rw)))
	Fn12725(m, Bv)
	a = m.M
	goto v
ar:
	rw = 8
	goto bs
jG:
	Bu = *(*int32)(unsafe.Add(a, uint32(W+4)))
	if Bu == 0 {
		goto v
	}
	goto ar
jF:
	Bt = *(*int32)(unsafe.Add(a, uint32(W+4)))
	if Bt != 0 {
		goto ar
	}
	goto v
jE:
	Bs = *(*int32)(unsafe.Add(a, uint32(W+4)))
	if Bs != 0 {
		goto ar
	}
	goto v
jD:
	Fn11599(m, W)
	a = m.M
	Fn11600(m, W)
	a = m.M
	rw = 24
	goto bs
jB:
	rv = 0
	goto jC
bq:
	BE = *(*int32)(unsafe.Add(a, uint32(q)+32))
	df = BE + jX*28
	*(*int64)(unsafe.Add(a, uint32(df)+20)) = j9
	*(*int32)(unsafe.Add(a, uint32(df)+16)) = jR
	*(*int64)(unsafe.Add(a, uint32(df)+8)) = ka
	*(*int32)(unsafe.Add(a, uint32(df)+4)) = jS
	*(*int32)(unsafe.Add(a, uint32(df))) = jU
	*(*int32)(unsafe.Add(a, uint32(q)+36)) = jX + 1
	k = H
	f = q3
	d = q
	cI = q7
	my = q4
	g8 = q5
	g9 = q6
	mz = q8
	dH = q9
	mA = ra
	r8 = kb
	dI = rb
	mB = rc
	dJ = rd
	dK = re
	ha = rf
	hb = rg
	mC = rh
	goto ep
jI:
	jZ = rz
	goto jJ
jK:
	BD = *(*int32)(unsafe.Add(a, uint32(bg)+8))
	*(*int32)(unsafe.Add(a, uint32(fL))) = jZ
	*(*int32)(unsafe.Add(a, uint32(fL)+4)) = BD
	m.G0 = bg + 16
	goto bq
f:
	Fn12725(m, ca)
	a = m.M
	goto g
bK:
	rJ = *(*int32)(unsafe.Add(a, uint32(j)+8))
	rK = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if rK == 0 {
		goto jL
	}
	rL = rK
	dh = rJ
jM:
	Fn11599(m, dh)
	a = m.M
	Fn11600(m, dh)
	a = m.M
	BQ = *(*int32)(unsafe.Add(a, uint32(dh+24)))
	Fn12725(m, BQ)
	a = m.M
	rM = rL + -1
	if rM != 0 {
		rL = rM
		dh = dh + 28
		goto jM
	}
jL:
	BR = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if BR == 0 {
		goto g
	}
	ca = rJ
	goto f
bJ:
	rI = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if rI == 0 {
		goto bt
	}
	BO = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if BO == 0 {
		goto bt
	}
	Fn12725(m, rI)
	a = m.M
bt:
	fU = *(*int32)(unsafe.Add(a, uint32(j)+4))
	Fn11599(m, fU)
	a = m.M
	Fn11600(m, fU)
	a = m.M
	BP = *(*int32)(unsafe.Add(a, uint32(fU)+24))
	Fn12725(m, BP)
	a = m.M
	ca = fU
	goto f
bI:
	fT = *(*int32)(unsafe.Add(a, uint32(j)+12))
	Fn11599(m, fT)
	a = m.M
	Fn11600(m, fT)
	a = m.M
	BN = *(*int32)(unsafe.Add(a, uint32(fT)+24))
	Fn12725(m, BN)
	a = m.M
	ca = fT
	goto f
bH:
	BL = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if BL == 0 {
		goto g
	}
	BM = *(*int32)(unsafe.Add(a, uint32(j)+12))
	ca = BM
	goto f
bG:
	BJ = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if BJ == 0 {
		goto g
	}
	BK = *(*int32)(unsafe.Add(a, uint32(j)+4))
	ca = BK
	goto f
bL:
	rE = *(*int32)(unsafe.Add(a, uint32(j)+8))
	rF = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if rF == 0 {
		goto jN
	}
	rG = rF
	dg = rE
jO:
	Fn11599(m, dg)
	a = m.M
	Fn11600(m, dg)
	a = m.M
	BH = *(*int32)(unsafe.Add(a, uint32(dg+24)))
	Fn12725(m, BH)
	a = m.M
	rH = rG + -1
	if rH != 0 {
		rG = rH
		dg = dg + 28
		goto jO
	}
jN:
	BI = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if BI == 0 {
		goto g
	}
	ca = rE
	goto f
jP:
	Fn11121(m, 56, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
jQ:
	Fn11121(m, 28, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
jR:
	Fn11121(m, 24, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
jS:
	Fn11121(m, 28, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bA:
	Fn11121(m, 32, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
av:
	w = Fn12723(m, 56)
	a = m.M
	if w == 0 {
		goto jP
	}
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = cb
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = di
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = dj
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = cc
	*(*int32)(unsafe.Add(a, uint32(w))) = fV
	FG = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(w)+20)) = FG
	FH = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(w)+28)) = FH
	FI = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(w)+36)) = FI
	FJ = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(w)+44)) = FJ
	BY = *(*int32)(unsafe.Add(a, uint32(b)+528))
	*(*int32)(unsafe.Add(a, uint32(w)+52)) = BY
	dk = w
	dl = 5
	goto k
bz:
	aM = Fn12723(m, 28)
	a = m.M
	if aM == 0 {
		goto jQ
	}
	*(*int32)(unsafe.Add(a, uint32(aM)+12)) = cb
	*(*int32)(unsafe.Add(a, uint32(aM)+8)) = di
	*(*int32)(unsafe.Add(a, uint32(aM)+4)) = dj
	*(*int32)(unsafe.Add(a, uint32(aM))) = cc
	FF = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(aM)+16)) = FF
	BX = *(*int32)(unsafe.Add(a, uint32(b)+544))
	*(*int32)(unsafe.Add(a, uint32(aM)+24)) = BX
	dk = aM
	dl = 6
	goto k
by:
	bq = Fn12723(m, 24)
	a = m.M
	if bq == 0 {
		goto jR
	}
	*(*int32)(unsafe.Add(a, uint32(bq)+12)) = cb
	*(*int32)(unsafe.Add(a, uint32(bq)+8)) = di
	*(*int32)(unsafe.Add(a, uint32(bq)+4)) = dj
	*(*int32)(unsafe.Add(a, uint32(bq))) = cc
	FE = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(bq)+16)) = FE
	dk = bq
	dl = 3
	goto k
bx:
	aL = Fn12723(m, 28)
	a = m.M
	if aL == 0 {
		goto jS
	}
	*(*int32)(unsafe.Add(a, uint32(aL)+12)) = cb
	*(*int32)(unsafe.Add(a, uint32(aL)+8)) = di
	*(*int32)(unsafe.Add(a, uint32(aL)+4)) = dj
	*(*int32)(unsafe.Add(a, uint32(aL))) = cc
	FD = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(aL)+16)) = FD
	BW = *(*int32)(unsafe.Add(a, uint32(b)+544))
	*(*int32)(unsafe.Add(a, uint32(aL)+24)) = BW
	dk = aL
	dl = 4
	goto k
aw:
	rW = *(*int32)(unsafe.Add(a, uint32(b)+244))
	rX = rW + J<<3
	*(*int32)(unsafe.Add(a, uint32(rX)+4)) = dk
	*(*int32)(unsafe.Add(a, uint32(rX))) = dl
	rY = rW
	goto at
bB:
	j3 = rV
	goto bC
bD:
	B5 = *(*int32)(unsafe.Add(a, uint32(br)+8))
	*(*int32)(unsafe.Add(a, uint32(fW))) = j3
	*(*int32)(unsafe.Add(a, uint32(fW)+4)) = B5
	m.G0 = br + 16
	goto aw
}
