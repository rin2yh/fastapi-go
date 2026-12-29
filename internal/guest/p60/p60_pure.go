//go:build !arm64 && !amd64

package p60

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/guest/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p59"
	"math"
	"unsafe"
)

func Fn842(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ba, b, bb, D, s, ac, E, ad, t, bc, k, F, bd, be, ae, bf int32
	var bg, af, ag, bh, bi, bj, i, ah, bk, bl, G, bm, bn, ai, aj, bo int32
	var l, H, c, bp, bq, br, bs, j, ak, bt, al, am, an, e, ao, w int32
	var n, I, J, K, L, ap, bu, bv, aq, ar, as, at, au, av, aw, o int32
	var p, ax, bw, bx, ay, by, bz, az, bA, bB, aA, bC, bD, aB, aC, bE int32
	var N, O, P, aD, aE, aF, aG, aH, Q, aI, aJ, aK, R, q, S, x int32
	var bF, aL, bG, bH, bI, aM, f, g, aN, aO, aP, aQ, aR, T, y, z int32
	var bJ, u, A, bK, bL, bM, U, aS, V, aT, bN, aU, aV, aW, r, B int32
	var v, aX, aY, W, aZ, a0, a1, X, a2, a3, a4, Y, Z, bO, aa, a5 int32
	var a6, a7, bP, bQ, C, ab, a8, a9, d int32
	var h int64
	ba = m.G0
	b = ba - 1152
	m.G0 = b
	if l3 == 0 {
		goto p
	}
	bb = *(*int32)(unsafe.Add(a, uint32(l3+8)))
	D = bb + l2
d:
	s = 0
	ac = Fn4244(m, l1, l2, s, l3, 20155272, 1, 2, s, s, b+8)
	a = m.M
	if ac == s {
		d = s
		goto a
	}
	E = ac
	ad = D
q:
	t = *(*int32)(unsafe.Add(a, uint32(E)))
	if ad == 1 {
		k = 0
		goto r
	}
	bc = *(*int32)(unsafe.Add(a, uint32(E+4)))
	k = bc
r:
	F = 0
	*(*int32)(unsafe.Add(a, uint32(b)+1144)) = F
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+1096)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = h
	bd = *(*int32)(unsafe.Add(a, uint32(t+4)))
	be = int32(*(*uint8)(unsafe.Add(a, uint32(bd+87))))
	if be&8 == F {
		goto s
	}
	af = t
	ag = t + 16
t:
	bh = *(*int32)(unsafe.Add(a, uint32(af+8)))
	if bh == 256 {
		i = ag
		goto e
	}
	bi = 0
	bj = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4116(m, bj, 16900221)
	a = m.M
	Fn515(m, b+1104)
	a = m.M
	d = bi
a:
	m.G0 = b + 1152
	return d
p:
	if l1 == 0 {
		D = l2
		goto d
	}
	if 2 <= uint32(l2+-1) {
		D = l2
		goto d
	}
	E = l1
	ad = l2
	goto q
e:
	if k != 0 {
		goto u
	}
	ah = 0
	l = ah
	H = ah
v:
	c = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if -1 < c {
		goto w
	}
	bp = 0
	bq = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4116(m, bq, 16907759)
	a = m.M
	e = bp
b:
	*(*int32)(unsafe.Add(a, uint32(b)+1052)) = e
	if e != 0 {
		goto x
	}
	Fn515(m, b+1056)
	a = m.M
	Fn515(m, b+1104)
	a = m.M
	d = 0
	goto a
s:
	if t == 20198636 {
		i = 0
		goto e
	}
	ae = 0
	bf = Fn516(m, t, b+1104, ae)
	a = m.M
	if bf != 0 {
		d = ae
		goto a
	}
	bg = *(*int32)(unsafe.Add(a, uint32(b)+1104))
	af = b + 1104
	ag = bg
	goto t
u:
	bk = *(*int32)(unsafe.Add(a, uint32(k+4)))
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(bk+87))))
	if bl&8 == 0 {
		goto y
	}
	ai = k
	aj = k + 16
z:
	bo = *(*int32)(unsafe.Add(a, uint32(ai+8)))
	l = bo
	H = aj
	goto v
y:
	G = 0
	bm = Fn516(m, k, b+1056, G)
	a = m.M
	if bm != G {
		Fn515(m, b+1104)
		a = m.M
		d = G
		goto a
	}
	bn = *(*int32)(unsafe.Add(a, uint32(b)+1056))
	ai = b + 1056
	aj = bn
	goto z
w:
	if c == 0 {
		e = 20268832
		goto b
	}
	if !(uint32(c) < 2147483631) {
		br = 0
		bs = *(*int32)(unsafe.Add(a, _consts[2]))
		Fn4116(m, bs, 16928966)
		a = m.M
		e = br
		goto b
	}
	j = Fn2372(m, c+17)
	a = m.M
	if j == 0 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(j+4))) = 20154224
	ak = *(*int32)(unsafe.Add(a, _consts[3]))
	if 1073741823 < ak {
		goto B
	}
	*(*int32)(unsafe.Add(a, _consts[3])) = ak + 1
B:
	Fn2197(m, j)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(j+8))) = c
	bt = 0
	*(*uint8)(unsafe.Add(a, uint32(j+c+16))) = uint8(bt)
	am = j
C:
	an = am
D:
	e = an
	goto b
A:
	al = Fn4137(m)
	a = m.M
	if al != 0 {
		am = al
		goto C
	}
	an = 0
	goto D
x:
	ao = 16
	w = l0 + ao
	n = e + ao
	if l != 0 {
		goto f
	}
	if i == 0 {
		goto f
	}
	I = c + -1
	if I < 0 {
		goto g
	}
	J = c & 3
	if J == 0 {
		au = w
		av = n
		aw = I
		goto E
	}
	K = w
	L = n
	ap = J
F:
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(i+bu))))
	*(*uint8)(unsafe.Add(a, uint32(L))) = uint8(bv)
	aq = 1
	ar = L + aq
	as = K + aq
	at = ap + -1
	if at != 0 {
		K = as
		L = ar
		ap = at
		goto F
	}
	au = as
	av = ar
	aw = J ^ -1 + c
E:
	if uint32(I) < 3 {
		goto g
	}
	o = au
	p = av
	ax = aw + 1
G:
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(i+bw))))
	*(*uint8)(unsafe.Add(a, uint32(p))) = uint8(bx)
	ay = 1
	by = int32(*(*uint8)(unsafe.Add(a, uint32(o+ay))))
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(i+by))))
	*(*uint8)(unsafe.Add(a, uint32(p+ay))) = uint8(bz)
	az = 2
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(o+az))))
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(i+bA))))
	*(*uint8)(unsafe.Add(a, uint32(p+az))) = uint8(bB)
	aA = 3
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(o+aA))))
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(i+bC))))
	*(*uint8)(unsafe.Add(a, uint32(p+aA))) = uint8(bD)
	aB = 4
	aC = ax + -4
	if aC != 0 {
		o = o + aB
		p = p + aB
		ax = aC
		goto G
	}
g:
	bE = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if bE != 20154224 {
		R = e
		goto h
	}
	N = 0
	if c == N {
		Q = N
		goto i
	}
	O = w
	P = n
	aD = c
H:
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	if aE != aF {
		goto I
	}
	aG = 1
	aH = aD + -1
	if aH != 0 {
		O = O + aG
		P = P + aG
		aD = aH
		goto H
	}
	Q = N
i:
	if Q != 0 {
		R = e
		goto h
	}
	aI = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < aI {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = aI + 1
J:
	aJ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aJ {
		goto j
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aK
	if aK != 0 {
		goto j
	}
	Fn2144(m, e)
	a = m.M
j:
	R = l0
h:
	Fn515(m, b+1056)
	a = m.M
	Fn515(m, b+1104)
	a = m.M
	d = R
	goto a
f:
	if i == 0 {
		goto K
	}
	q = b + 16
	S = -256
L:
	x = i + S
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(x+256))))
	*(*int32)(unsafe.Add(a, uint32(q))) = bF
	aL = 4
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(x+257))))
	*(*int32)(unsafe.Add(a, uint32(q+aL))) = bG
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(x+258))))
	*(*int32)(unsafe.Add(a, uint32(q+8))) = bH
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(x+259))))
	*(*int32)(unsafe.Add(a, uint32(q+12))) = bI
	aM = S + aL
	if aM != 0 {
		q = q + 16
		S = aM
		goto L
	}
M:
	aQ = 1
	Fn515(m, b+1104)
	a = m.M
	if l < aQ {
		goto k
	}
	aR = l & 3
	if uint32(l) < 4 {
		aS = 0
		goto N
	}
	T = 0
O:
	y = b + 16
	z = H + T
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	u = 2
	A = -1
	*(*int32)(unsafe.Add(a, uint32(y+bJ<<(uint(u)%32)))) = A
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(z+1))))
	*(*int32)(unsafe.Add(a, uint32(y+bK<<(uint(u)%32)))) = A
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(z+u))))
	*(*int32)(unsafe.Add(a, uint32(y+bL<<(uint(u)%32)))) = A
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(z+3))))
	*(*int32)(unsafe.Add(a, uint32(y+bM<<(uint(u)%32)))) = A
	U = T + 4
	if l&2147483644 != U {
		T = U
		goto O
	}
	if aR == 0 {
		goto k
	}
	aS = U
N:
	V = H + aS
	aT = aR
P:
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	aU = -1
	*(*int32)(unsafe.Add(a, uint32(b+16+bN<<2))) = aU
	aV = aT + aU
	if aV != 0 {
		V = V + 1
		aT = aV
		goto P
	}
k:
	Fn515(m, b+1056)
	a = m.M
	aW = c + -1
	if aW < 0 {
		Y = n
		Z = aQ
		goto c
	}
	r = n
	B = aW
	v = w
	aX = 1
l:
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	W = *(*int32)(unsafe.Add(a, uint32(b+16+aY<<2)))
	if W == -1 {
		X = r
		goto m
	}
	*(*uint8)(unsafe.Add(a, uint32(r))) = uint8(W)
	if aY != W&255 {
		goto Q
	}
	aZ = 1
	a0 = r + aZ
	a1 = B + -1
	if a1 < 0 {
		Y = a0
		Z = aX
		goto c
	}
	r = a0
	B = a1
	v = v + aZ
	goto l
I:
	Q = aE - aF
	goto i
K:
	f = 0
	g = b + 16
R:
	*(*int32)(unsafe.Add(a, uint32(g))) = f
	*(*int32)(unsafe.Add(a, uint32(g+28))) = f + 7
	*(*int32)(unsafe.Add(a, uint32(g+24))) = f + 6
	*(*int32)(unsafe.Add(a, uint32(g+20))) = f + 5
	aN = 4
	*(*int32)(unsafe.Add(a, uint32(g+16))) = f + aN
	*(*int32)(unsafe.Add(a, uint32(g+12))) = f + 3
	aO = 8
	*(*int32)(unsafe.Add(a, uint32(g+aO))) = f + 2
	*(*int32)(unsafe.Add(a, uint32(g+aN))) = f + 1
	aP = f + aO
	if aP != 256 {
		f = aP
		g = g + 32
		goto R
	}
	goto M
c:
	if Z&1 == 0 {
		goto n
	}
	bO = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if bO != 20154224 {
		goto n
	}
	aa = *(*int32)(unsafe.Add(a, uint32(b)+1052))
	a5 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < a5 {
		goto o
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = a6
	if a6 != 0 {
		goto o
	}
	Fn2144(m, aa)
	a = m.M
o:
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if a7 <= 1073741823 {
		goto S
	}
	d = l0
	goto a
T:
	Y = X
	Z = a2
	goto c
m:
	a2 = 0
	a3 = -1
	a4 = B + a3
	if a3 < a4 {
		r = X
		B = a4
		v = v + 1
		aX = a2
		goto l
	}
	goto T
Q:
	X = r + 1
	goto m
n:
	if 0 < c {
		goto U
	}
	bP = *(*int32)(unsafe.Add(a, uint32(b)+1052))
	d = bP
	goto a
S:
	*(*int32)(unsafe.Add(a, uint32(l0))) = a7 + 1
	d = l0
	goto a
U:
	bQ = Fn779(m, b+1052, Y-n)
	a = m.M
	C = *(*int32)(unsafe.Add(a, uint32(b)+1052))
	if !(bQ <= -1) {
		d = C
		goto a
	}
	ab = 0
	a8 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < a8 {
		d = ab
		goto a
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = a9
	if a9 != 0 {
		d = ab
		goto a
	}
	Fn2144(m, C)
	a = m.M
	d = ab
	goto a
}
func Fn988(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var eX, b, a0, b4, a1, a2, b5, b6, b7, a3, b8, eY, b9, a4, a5, a6 int32
	var ca, a7, a8, cb, cc, cd, a9, ce, eZ, cf, ba, bb, cg, ch, e0, e1 int32
	var bc, e2, ci, cj, bd, be, e3, aq, bf, ck, bg, bh, cl, cm, cn, bi int32
	var co, e4, cp, bj, bk, bl, bm, bn, cq, bo, bp, cr, cs, ct, bq, cu int32
	var e5, cv, br, bs, cw, cx, e6, e7, bt, e8, cy, cz, bu, bv, e9, fa int32
	var fb, fc, fd, ar, fe, bw, as, cA, cB, cC, at, cD, cE, cF, cG, bx int32
	var ff, by, bz, au, cH, cI, cJ, av, cK, cL, cM, cN, bA, fg, f, v int32
	var cO, fh, aa, bB, aw, bC, cP, cQ, ax, ab, ay, fi, ac, cR, fj, cS int32
	var fk, ad, bD, fl, fm, ae, bE, fn, fo, fp, fq, az, bF, fr, fs, aA int32
	var ft, fu, cT, S, fv, fw, B int32
	var fx, fy, fz, fA, fB, fC, fD, fE, fF, fG, fH, fI, fJ, fK, cU, cV int64
	var fL, fM, fN, fO, fP, fQ, fR, fS, fT, fU, fV, fW, cW, cX, fX, fY int64
	var fZ, f0, f1, f2, cY, cZ, c0, bG, bH, c1, c2, c3, bI, bJ, f3, c4 int64
	var f4, c5, f5, c6, w, af, T, C, c7, ag, D, c8, bK, c9, da, bL float64
	var db, dc, dd, de, i, x, j, r, df, dg, dh, di, dj, dk, dl, dm float64
	var aB, aC, aD, aE, dn, U, E, do, ah, F, dp, bM, dq, dr, bN, ds float64
	var dt, du, dv, k, y, l, s, dw, dx, dy, dz, dA, dB, dC, dD, aF float64
	var aG, aH, aI, dE, V, G, dF, ai, H, dG, bO, dH, dI, bP, dJ, dK float64
	var dL, dM, n, z, o, t, dN, dO, dP, dQ, dR, dS, dT, dU, aJ, aK float64
	var aL, aM, dV, W, I, dW, aj, J, dX, bQ, dY, dZ, bR, d0, d1, d2 float64
	var d3, p, A, q, u, d4, d5, d6, d7, d8, d9, ea, eb, aN, aO, aP float64
	var aQ, ec, c, bS, g, ed, bT, ee, bU, ef, eg, eh, ei, bV, ej, ek float64
	var el, aR, bW, ak, em, en, f6, aS, eo, ep, bX, eq, er, es, et, eu float64
	var ev, ew, ex, ey, ez, eA, eB, eC, eD, h, K, eE, eF, f7, f8, f9 float64
	var al, ga, bY, d, eG, X, Y, Z, L, eH, eI, N, O, bZ, eJ, eK float64
	var eL, eM, am, b0, eN, an, b1, eO, ao, eP, gb, aT, gc, gd, ge, eQ float64
	var eR, eS, gf, gg, ap, b2, gh, gi, gj, gk, gl, eT, gm, eU, P, b3 float64
	var e, gn, aU, aV, gp, gq, gr, gs, Q, gt, aW, aX, gu, gv, gw, gx float64
	var R, eV, eW, aY, aZ float64
	_, _, _, _ = fe, fg, fi, fj
	eX = m.G0
	b = eX - 272
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = l0
	a0 = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if a0 == 20158236 {
		goto Y
	}
	b4 = 20158236
	a1 = *(*int32)(unsafe.Add(a, uint32(a0+172)))
	if a1 != 0 {
		goto Z
	}
	a2 = a0
aa:
	if a2 != b4 {
		goto ab
	}
	a5 = 1
w:
	if a5 == 0 {
		goto ac
	}
Y:
	fx = *(*int64)(unsafe.Add(a, uint32(l0+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = fx
	fy = *(*int64)(unsafe.Add(a, uint32(l0+8)))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = fy
	aq = l1
x:
	bf = *(*int32)(unsafe.Add(a, uint32(aq+4)))
	if bf == 20158236 {
		bm = aq
		goto ad
	}
	ck = 20158236
	bg = *(*int32)(unsafe.Add(a, uint32(bf+172)))
	if bg != 0 {
		goto ae
	}
	bh = bf
af:
	if bh != ck {
		goto ag
	}
	bk = 1
y:
	bl = *(*int32)(unsafe.Add(a, uint32(b)+216))
	if bk == 0 {
		goto ah
	}
	bm = bl
ad:
	fz = *(*int64)(unsafe.Add(a, uint32(bm+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = fz
	fA = *(*int64)(unsafe.Add(a, uint32(bm+8)))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = fA
z:
	if l2 == 20198636 {
		goto ai
	}
	fb = 0
	fc = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4116(m, fc, 16876082)
	a = m.M
	B = fb
b:
	m.G0 = b + 272
	return B
aj:
	fa = *(*int32)(unsafe.Add(a, uint32(b)+220))
	B = fa
	goto b
ac:
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = 0
	a6 = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if a6 == 20182860 {
		goto ak
	}
	ca = 20182860
	a7 = *(*int32)(unsafe.Add(a, uint32(a6+172)))
	if a7 != 0 {
		goto al
	}
	a8 = a6
am:
	if a8 != ca {
		goto an
	}
	bb = 1
A:
	if bb == 0 {
		goto ao
	}
ak:
	f4 = *(*float64)(unsafe.Add(a, uint32(l0+8)))
	*(*float64)(unsafe.Add(a, uint32(b)+200)) = f4
	aq = l1
	goto x
h:
	a5 = a4
	goto w
Z:
	b6 = 0
	b7 = *(*int32)(unsafe.Add(a, uint32(a1+8)))
	if b7 < 1 {
		a4 = b6
		goto h
	}
	a3 = a1 + 16
	b8 = b7
ap:
	eY = *(*int32)(unsafe.Add(a, uint32(a3)))
	if eY == b4 {
		goto aq
	}
	b9 = b8 + -1
	if b9 == 0 {
		a4 = b6
		goto h
	}
	a3 = a3 + 4
	b8 = b9
	goto ap
ar:
	a4 = 0
	goto h
ab:
	b5 = *(*int32)(unsafe.Add(a, uint32(a2+128)))
	if b5 != 0 {
		a2 = b5
		goto aa
	}
	goto ar
aq:
	a5 = 1
	goto w
ao:
	cg = b + 220
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	e0 = *(*int32)(unsafe.Add(a, uint32(ch+4)))
	e1 = int32(*(*uint8)(unsafe.Add(a, uint32(e0+87))))
	if e1&1 == 0 {
		goto as
	}
	c5 = Fn1696(m, ch)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b+200))) = c5
	bc = 0
	if base.F64_ne(c5, float64(-1)) != 0 {
		be = bc
		goto B
	}
	e2 = Fn4117(m)
	a = m.M
	if e2 != 0 {
		bd = bc
		goto i
	}
	be = bc
B:
	if be < 0 {
		goto aj
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(b)+216))
	aq = e3
	goto x
j:
	bb = ba
	goto A
al:
	cc = 0
	cd = *(*int32)(unsafe.Add(a, uint32(a7+8)))
	if cd < 1 {
		ba = cc
		goto j
	}
	a9 = a7 + 16
	ce = cd
at:
	eZ = *(*int32)(unsafe.Add(a, uint32(a9)))
	if eZ == ca {
		goto au
	}
	cf = ce + -1
	if cf == 0 {
		ba = cc
		goto j
	}
	a9 = a9 + 4
	ce = cf
	goto at
av:
	ba = 0
	goto j
an:
	cb = *(*int32)(unsafe.Add(a, uint32(a8+128)))
	if cb != 0 {
		a8 = cb
		goto am
	}
	goto av
au:
	bb = 1
	goto A
i:
	*(*int32)(unsafe.Add(a, uint32(cg))) = bd
	be = -1
	goto B
as:
	ci = 20199428
	cj = *(*int32)(unsafe.Add(a, _consts[4]))
	if 1073741823 < cj {
		bd = ci
		goto i
	}
	*(*int32)(unsafe.Add(a, _consts[4])) = cj + 1
	bd = ci
	goto i
ah:
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = 0
	bn = *(*int32)(unsafe.Add(a, uint32(bl+4)))
	if bn == 20182860 {
		goto aw
	}
	cq = 20182860
	bo = *(*int32)(unsafe.Add(a, uint32(bn+172)))
	if bo != 0 {
		goto ax
	}
	bp = bn
ay:
	if bp != cq {
		goto az
	}
	bs = 1
C:
	if bs == 0 {
		goto aA
	}
aw:
	f5 = *(*float64)(unsafe.Add(a, uint32(bl+8)))
	*(*float64)(unsafe.Add(a, uint32(b)+184)) = f5
	goto z
k:
	bk = bj
	goto y
ae:
	cm = 0
	cn = *(*int32)(unsafe.Add(a, uint32(bg+8)))
	if cn < 1 {
		bj = cm
		goto k
	}
	bi = bg + 16
	co = cn
aB:
	e4 = *(*int32)(unsafe.Add(a, uint32(bi)))
	if e4 == ck {
		goto aC
	}
	cp = co + -1
	if cp == 0 {
		bj = cm
		goto k
	}
	bi = bi + 4
	co = cp
	goto aB
aD:
	bj = 0
	goto k
ag:
	cl = *(*int32)(unsafe.Add(a, uint32(bh+128)))
	if cl != 0 {
		bh = cl
		goto af
	}
	goto aD
aC:
	bk = 1
	goto y
aA:
	cw = b + 216
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	e6 = *(*int32)(unsafe.Add(a, uint32(cx+4)))
	e7 = int32(*(*uint8)(unsafe.Add(a, uint32(e6+87))))
	if e7&1 == 0 {
		goto aE
	}
	c6 = Fn1696(m, cx)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b+184))) = c6
	bt = 0
	if base.F64_ne(c6, float64(-1)) != 0 {
		bv = bt
		goto D
	}
	e8 = Fn4117(m)
	a = m.M
	if e8 != 0 {
		bu = bt
		goto l
	}
	bv = bt
D:
	if -1 < bv {
		goto z
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(b)+216))
	B = e9
	goto b
m:
	bs = br
	goto C
ax:
	cs = 0
	ct = *(*int32)(unsafe.Add(a, uint32(bo+8)))
	if ct < 1 {
		br = cs
		goto m
	}
	bq = bo + 16
	cu = ct
aF:
	e5 = *(*int32)(unsafe.Add(a, uint32(bq)))
	if e5 == cq {
		goto aG
	}
	cv = cu + -1
	if cv == 0 {
		br = cs
		goto m
	}
	bq = bq + 4
	cu = cv
	goto aF
aH:
	br = 0
	goto m
az:
	cr = *(*int32)(unsafe.Add(a, uint32(bp+128)))
	if cr != 0 {
		bp = cr
		goto ay
	}
	goto aH
aG:
	bs = 1
	goto C
l:
	*(*int32)(unsafe.Add(a, uint32(cw))) = bu
	bv = -1
	goto D
aE:
	cy = 20199428
	cz = *(*int32)(unsafe.Add(a, _consts[4]))
	if 1073741823 < cz {
		bu = cy
		goto l
	}
	*(*int32)(unsafe.Add(a, _consts[4])) = cz + 1
	bu = cy
	goto l
ai:
	fd = 0
	*(*int32)(unsafe.Add(a, _consts[5])) = fd
	w = *(*float64)(unsafe.Add(a, uint32(b)+184))
	af = *(*float64)(unsafe.Add(a, uint32(b)+192))
	if base.F64_ne(af, float64(0)) != 0 {
		goto E
	}
	if base.F64_ne(base.F64_trunc(w), w) != 0 {
		goto F
	}
	if base.F64_le(base.F64_abs(w), float64(100)) == 0 {
		goto F
	}
	ar = base.I32_trunc_sat_f64_s(w)
	if ar < 1 {
		goto aI
	}
	fB = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = fB
	fC = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = fC
	fe = 0
	fD = *(*int64)(unsafe.Add(a, _consts[6]))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = fD
	fE = *(*int64)(unsafe.Add(a, _consts[7]))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = fE
	bw = 1
aJ:
	if bw&ar == 0 {
		goto aK
	}
	fF = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = fF
	fG = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = fG
	fH = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = fH
	fI = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = fI
	as = b + 240
	cA = b + 56
	cB = b + 40
	T = *(*float64)(unsafe.Add(a, uint32(cA)+8))
	C = *(*float64)(unsafe.Add(a, uint32(cB)))
	c7 = base.F64_mul(T, C)
	ag = *(*float64)(unsafe.Add(a, uint32(cA)))
	D = *(*float64)(unsafe.Add(a, uint32(cB)+8))
	c8 = base.F64_mul(ag, D)
	bK = base.F64_add(c7, c8)
	*(*float64)(unsafe.Add(a, uint32(as)+8)) = bK
	c9 = base.F64_mul(ag, C)
	da = base.F64_mul(T, D)
	bL = base.F64_sub(c9, da)
	*(*float64)(unsafe.Add(a, uint32(as))) = bL
	if base.F64_eq(bL, bL) != 0 {
		goto n
	}
	if base.F64_eq(bK, bK) != 0 {
		goto n
	}
	if base.F64_eq(base.F64_abs(ag), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		db = float64(1)
		goto aL
	}
	if base.F64_ne(base.F64_abs(T), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		cC = 1
		i = T
		x = C
		j = ag
		r = D
		goto aM
	}
	db = float64(0)
aL:
	if base.F64_ne(D, D) != 0 {
		goto aN
	}
	dc = D
aO:
	if base.F64_ne(C, C) != 0 {
		goto aP
	}
	dd = C
aQ:
	if base.F64_eq(base.F64_abs(T), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto aR
	}
	de = float64(0)
aS:
	cC = 0
	i = base.F64_copysign(de, T)
	x = dd
	j = base.F64_copysign(db, ag)
	r = dc
aM:
	if base.F64_eq(base.F64_abs(x), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		df = float64(1)
		goto aT
	}
	if base.F64_ne(base.F64_abs(r), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto aU
	}
	df = float64(0)
aT:
	if base.F64_ne(i, i) != 0 {
		goto aV
	}
	dg = i
aW:
	if base.F64_ne(j, j) != 0 {
		goto aX
	}
	dh = j
aY:
	if base.F64_eq(base.F64_abs(r), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto aZ
	}
	di = float64(0)
a0:
	aB = dg
	aC = base.F64_copysign(df, x)
	aD = dh
	aE = base.F64_copysign(di, r)
G:
	dn = math.Float64frombits(uint64(0x7ff0000000000000))
	*(*float64)(unsafe.Add(a, uint32(as)+8)) = base.F64_mul(base.F64_add(base.F64_mul(aD, aE), base.F64_mul(aC, aB)), dn)
	*(*float64)(unsafe.Add(a, uint32(as))) = base.F64_mul(base.F64_sub(base.F64_mul(aD, aC), base.F64_mul(aB, aE)), dn)
n:
	fJ = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = fJ
	fK = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = fK
aK:
	cU = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cV
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cU
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cV
	at = b + 240
	cD = b + 24
	cE = b + 8
	U = *(*float64)(unsafe.Add(a, uint32(cD)+8))
	E = *(*float64)(unsafe.Add(a, uint32(cE)))
	do = base.F64_mul(U, E)
	ah = *(*float64)(unsafe.Add(a, uint32(cD)))
	F = *(*float64)(unsafe.Add(a, uint32(cE)+8))
	dp = base.F64_mul(ah, F)
	bM = base.F64_add(do, dp)
	*(*float64)(unsafe.Add(a, uint32(at)+8)) = bM
	dq = base.F64_mul(ah, E)
	dr = base.F64_mul(U, F)
	bN = base.F64_sub(dq, dr)
	*(*float64)(unsafe.Add(a, uint32(at))) = bN
	if base.F64_eq(bN, bN) != 0 {
		goto o
	}
	if base.F64_eq(bM, bM) != 0 {
		goto o
	}
	if base.F64_eq(base.F64_abs(ah), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		ds = float64(1)
		goto a1
	}
	if base.F64_ne(base.F64_abs(U), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		cF = 1
		k = U
		y = E
		l = ah
		s = F
		goto a2
	}
	ds = float64(0)
a1:
	if base.F64_ne(F, F) != 0 {
		goto a3
	}
	dt = F
a4:
	if base.F64_ne(E, E) != 0 {
		goto a5
	}
	du = E
a6:
	if base.F64_eq(base.F64_abs(U), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto a7
	}
	dv = float64(0)
a8:
	cF = 0
	k = base.F64_copysign(dv, U)
	y = du
	l = base.F64_copysign(ds, ah)
	s = dt
a2:
	if base.F64_eq(base.F64_abs(y), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		dw = float64(1)
		goto a9
	}
	if base.F64_ne(base.F64_abs(s), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto ba
	}
	dw = float64(0)
a9:
	if base.F64_ne(k, k) != 0 {
		goto bb
	}
	dx = k
bc:
	if base.F64_ne(l, l) != 0 {
		goto bd
	}
	dy = l
be:
	if base.F64_eq(base.F64_abs(s), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto bf
	}
	dz = float64(0)
bg:
	aF = dx
	aG = base.F64_copysign(dw, y)
	aH = dy
	aI = base.F64_copysign(dz, s)
H:
	dE = math.Float64frombits(uint64(0x7ff0000000000000))
	*(*float64)(unsafe.Add(a, uint32(at)+8)) = base.F64_mul(base.F64_add(base.F64_mul(aH, aI), base.F64_mul(aG, aF)), dE)
	*(*float64)(unsafe.Add(a, uint32(at))) = base.F64_mul(base.F64_sub(base.F64_mul(aH, aG), base.F64_mul(aF, aI)), dE)
o:
	fL = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = fL
	fM = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = fM
	cG = 1
	bx = bw << (uint(cG) % 32)
	if bx < cG {
		goto bh
	}
	if bx <= ar {
		bw = bx
		goto aJ
	}
bh:
	aa = 0
bi:
	eB = *(*float64)(unsafe.Add(a, uint32(b)+176))
	eC = *(*float64)(unsafe.Add(a, uint32(b)+168))
	if base.F64_eq(base.F64_abs(eC), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto bj
	}
	if base.F64_ne(base.F64_abs(eB), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto bk
	}
bj:
	if aa != 0 {
		aw = aa
		goto I
	}
	bB = 68
bl:
	*(*int32)(unsafe.Add(a, _consts[5])) = bB
	aw = bB
I:
	if aw == 68 {
		goto J
	}
	if aw != 18 {
		aY = eB
		aZ = eC
		goto g
	}
bm:
	fv = 0
	fw = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4116(m, fw, 16864828)
	a = m.M
	B = fv
	goto b
g:
	fq = 0
	az = *(*int32)(unsafe.Add(a, _consts[9]))
	bF = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[10])))
	if bF == fq {
		goto bn
	}
	fr = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[10]))) = fr
	fs = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[11]))) = fs + -1
	S = bF
K:
	Fn2197(m, S)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(S+16))) = aY
	*(*float64)(unsafe.Add(a, uint32(S+8))) = aZ
	B = S
	goto b
J:
	fo = 0
	fp = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4116(m, fp, 16886319)
	a = m.M
	B = fo
	goto b
E:
	h = *(*float64)(unsafe.Add(a, uint32(b)+208))
	K = *(*float64)(unsafe.Add(a, uint32(b)+200))
	if base.F64_ne(K, float64(0)) != 0 {
		goto L
	}
	if base.F64_ne(h, float64(0)) != 0 {
		goto L
	}
	eE = float64(0)
	if base.F64_ne(af, eE) != 0 {
		goto bo
	}
	eF = float64(0)
	if base.F64_lt(w, eF) == 0 {
		aY = eF
		aZ = eE
		goto g
	}
bo:
	*(*int32)(unsafe.Add(a, _consts[5])) = 18
	goto bm
F:
	eD = float64(0)
	if base.F64_eq(w, eD) != 0 {
		aY = eD
		aZ = float64(1)
		goto g
	}
	goto E
aI:
	fN = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = fN
	fO = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = fO
	ff = 0
	fP = *(*int64)(unsafe.Add(a, _consts[6]))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = fP
	fQ = *(*int64)(unsafe.Add(a, _consts[7]))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = fQ
	by = ff - ar
	if by < 1 {
		goto M
	}
	bz = 1
bp:
	if bz&by == 0 {
		goto bq
	}
	fR = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = fR
	fS = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = fS
	fT = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = fT
	fU = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = fU
	au = b + 240
	cH = b + 152
	cI = b + 136
	V = *(*float64)(unsafe.Add(a, uint32(cH)+8))
	G = *(*float64)(unsafe.Add(a, uint32(cI)))
	dF = base.F64_mul(V, G)
	ai = *(*float64)(unsafe.Add(a, uint32(cH)))
	H = *(*float64)(unsafe.Add(a, uint32(cI)+8))
	dG = base.F64_mul(ai, H)
	bO = base.F64_add(dF, dG)
	*(*float64)(unsafe.Add(a, uint32(au)+8)) = bO
	dH = base.F64_mul(ai, G)
	dI = base.F64_mul(V, H)
	bP = base.F64_sub(dH, dI)
	*(*float64)(unsafe.Add(a, uint32(au))) = bP
	if base.F64_eq(bP, bP) != 0 {
		goto p
	}
	if base.F64_eq(bO, bO) != 0 {
		goto p
	}
	if base.F64_eq(base.F64_abs(ai), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		dJ = float64(1)
		goto br
	}
	if base.F64_ne(base.F64_abs(V), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		cJ = 1
		n = V
		z = G
		o = ai
		t = H
		goto bs
	}
	dJ = float64(0)
br:
	if base.F64_ne(H, H) != 0 {
		goto bt
	}
	dK = H
bu:
	if base.F64_ne(G, G) != 0 {
		goto bv
	}
	dL = G
bw:
	if base.F64_eq(base.F64_abs(V), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto bx
	}
	dM = float64(0)
by:
	cJ = 0
	n = base.F64_copysign(dM, V)
	z = dL
	o = base.F64_copysign(dJ, ai)
	t = dK
bs:
	if base.F64_eq(base.F64_abs(z), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		dN = float64(1)
		goto bz
	}
	if base.F64_ne(base.F64_abs(t), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto bA
	}
	dN = float64(0)
bz:
	if base.F64_ne(n, n) != 0 {
		goto bB
	}
	dO = n
bC:
	if base.F64_ne(o, o) != 0 {
		goto bD
	}
	dP = o
bE:
	if base.F64_eq(base.F64_abs(t), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto bF
	}
	dQ = float64(0)
bG:
	aJ = dO
	aK = base.F64_copysign(dN, z)
	aL = dP
	aM = base.F64_copysign(dQ, t)
N:
	dV = math.Float64frombits(uint64(0x7ff0000000000000))
	*(*float64)(unsafe.Add(a, uint32(au)+8)) = base.F64_mul(base.F64_add(base.F64_mul(aL, aM), base.F64_mul(aK, aJ)), dV)
	*(*float64)(unsafe.Add(a, uint32(au))) = base.F64_mul(base.F64_sub(base.F64_mul(aL, aK), base.F64_mul(aJ, aM)), dV)
p:
	fV = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = fV
	fW = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = fW
bq:
	cW = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cX
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cW
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cX
	av = b + 240
	cK = b + 120
	cL = b + 104
	W = *(*float64)(unsafe.Add(a, uint32(cK)+8))
	I = *(*float64)(unsafe.Add(a, uint32(cL)))
	dW = base.F64_mul(W, I)
	aj = *(*float64)(unsafe.Add(a, uint32(cK)))
	J = *(*float64)(unsafe.Add(a, uint32(cL)+8))
	dX = base.F64_mul(aj, J)
	bQ = base.F64_add(dW, dX)
	*(*float64)(unsafe.Add(a, uint32(av)+8)) = bQ
	dY = base.F64_mul(aj, I)
	dZ = base.F64_mul(W, J)
	bR = base.F64_sub(dY, dZ)
	*(*float64)(unsafe.Add(a, uint32(av))) = bR
	if base.F64_eq(bR, bR) != 0 {
		goto q
	}
	if base.F64_eq(bQ, bQ) != 0 {
		goto q
	}
	if base.F64_eq(base.F64_abs(aj), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		d0 = float64(1)
		goto bH
	}
	if base.F64_ne(base.F64_abs(W), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		cM = 1
		p = W
		A = I
		q = aj
		u = J
		goto bI
	}
	d0 = float64(0)
bH:
	if base.F64_ne(J, J) != 0 {
		goto bJ
	}
	d1 = J
bK:
	if base.F64_ne(I, I) != 0 {
		goto bL
	}
	d2 = I
bM:
	if base.F64_eq(base.F64_abs(W), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto bN
	}
	d3 = float64(0)
bO:
	cM = 0
	p = base.F64_copysign(d3, W)
	A = d2
	q = base.F64_copysign(d0, aj)
	u = d1
bI:
	if base.F64_eq(base.F64_abs(A), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		d4 = float64(1)
		goto bP
	}
	if base.F64_ne(base.F64_abs(u), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto bQ
	}
	d4 = float64(0)
bP:
	if base.F64_ne(p, p) != 0 {
		goto bR
	}
	d5 = p
bS:
	if base.F64_ne(q, q) != 0 {
		goto bT
	}
	d6 = q
bU:
	if base.F64_eq(base.F64_abs(u), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto bV
	}
	d7 = float64(0)
bW:
	aN = d5
	aO = base.F64_copysign(d4, A)
	aP = d6
	aQ = base.F64_copysign(d7, u)
O:
	ec = math.Float64frombits(uint64(0x7ff0000000000000))
	*(*float64)(unsafe.Add(a, uint32(av)+8)) = base.F64_mul(base.F64_add(base.F64_mul(aP, aQ), base.F64_mul(aO, aN)), ec)
	*(*float64)(unsafe.Add(a, uint32(av))) = base.F64_mul(base.F64_sub(base.F64_mul(aP, aO), base.F64_mul(aN, aQ)), ec)
q:
	fX = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = fX
	fY = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = fY
	cN = 1
	bA = bz << (uint(cN) % 32)
	if bA < cN {
		goto M
	}
	if bA <= by {
		bz = bA
		goto bp
	}
M:
	fZ = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = fZ
	f0 = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = f0
	fg = 0
	f1 = *(*int64)(unsafe.Add(a, _consts[6]))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = f1
	f2 = *(*int64)(unsafe.Add(a, _consts[7]))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = f2
	f = b + 168
	v = b + 88
	cO = b + 72
	c = *(*float64)(unsafe.Add(a, uint32(cO)))
	if base.F64_lt(c, float64(0)) != 0 {
		goto bX
	}
	bS = c
bY:
	g = *(*float64)(unsafe.Add(a, uint32(cO)+8))
	ed = base.F64_neg(g)
	if base.F64_lt(g, float64(0)) != 0 {
		goto bZ
	}
	bT = g
b0:
	if base.F64_ge(bS, bT) == 0 {
		goto b1
	}
	if base.F64_ne(c, float64(0)) != 0 {
		goto b2
	}
	cY = 0
	*(*int64)(unsafe.Add(a, uint32(f))) = cY
	*(*int32)(unsafe.Add(a, _consts[5])) = 18
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = cY
P:
	fh = *(*int32)(unsafe.Add(a, _consts[5]))
	aa = fh
	goto bi
aN:
	dc = base.F64_copysign(float64(0), D)
	goto aO
aP:
	dd = base.F64_copysign(float64(0), C)
	goto aQ
aR:
	de = float64(1)
	goto aS
aU:
	if cC == 0 {
		aB = i
		aC = x
		aD = j
		aE = r
		goto G
	}
	if base.F64_eq(base.F64_abs(c7), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto r
	}
	if base.F64_eq(base.F64_abs(c8), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto r
	}
	if base.F64_eq(base.F64_abs(c9), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto r
	}
	if base.F64_ne(base.F64_abs(da), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto n
	}
r:
	if base.F64_ne(r, r) != 0 {
		goto b3
	}
	dj = r
b4:
	if base.F64_ne(x, x) != 0 {
		goto b5
	}
	dk = x
b6:
	if base.F64_ne(i, i) != 0 {
		goto b7
	}
	dl = i
b8:
	if base.F64_ne(j, j) != 0 {
		goto b9
	}
	dm = j
ca:
	aB = dl
	aC = dk
	aD = dm
	aE = dj
	goto G
aV:
	dg = base.F64_copysign(float64(0), i)
	goto aW
aX:
	dh = base.F64_copysign(float64(0), j)
	goto aY
aZ:
	di = float64(1)
	goto a0
b3:
	dj = base.F64_copysign(float64(0), r)
	goto b4
b5:
	dk = base.F64_copysign(float64(0), x)
	goto b6
b7:
	dl = base.F64_copysign(float64(0), i)
	goto b8
b9:
	dm = base.F64_copysign(float64(0), j)
	goto ca
a3:
	dt = base.F64_copysign(float64(0), F)
	goto a4
a5:
	du = base.F64_copysign(float64(0), E)
	goto a6
a7:
	dv = float64(1)
	goto a8
ba:
	if cF == 0 {
		aF = k
		aG = y
		aH = l
		aI = s
		goto H
	}
	if base.F64_eq(base.F64_abs(do), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto s
	}
	if base.F64_eq(base.F64_abs(dp), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto s
	}
	if base.F64_eq(base.F64_abs(dq), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto s
	}
	if base.F64_ne(base.F64_abs(dr), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto o
	}
s:
	if base.F64_ne(s, s) != 0 {
		goto cb
	}
	dA = s
cc:
	if base.F64_ne(y, y) != 0 {
		goto cd
	}
	dB = y
ce:
	if base.F64_ne(k, k) != 0 {
		goto cf
	}
	dC = k
cg:
	if base.F64_ne(l, l) != 0 {
		goto ch
	}
	dD = l
ci:
	aF = dC
	aG = dB
	aH = dD
	aI = dA
	goto H
bb:
	dx = base.F64_copysign(float64(0), k)
	goto bc
bd:
	dy = base.F64_copysign(float64(0), l)
	goto be
bf:
	dz = float64(1)
	goto bg
cb:
	dA = base.F64_copysign(float64(0), s)
	goto cc
cd:
	dB = base.F64_copysign(float64(0), y)
	goto ce
cf:
	dC = base.F64_copysign(float64(0), k)
	goto cg
ch:
	dD = base.F64_copysign(float64(0), l)
	goto ci
bt:
	dK = base.F64_copysign(float64(0), H)
	goto bu
bv:
	dL = base.F64_copysign(float64(0), G)
	goto bw
bx:
	dM = float64(1)
	goto by
bA:
	if cJ == 0 {
		aJ = n
		aK = z
		aL = o
		aM = t
		goto N
	}
	if base.F64_eq(base.F64_abs(dF), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto t
	}
	if base.F64_eq(base.F64_abs(dG), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto t
	}
	if base.F64_eq(base.F64_abs(dH), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto t
	}
	if base.F64_ne(base.F64_abs(dI), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto p
	}
t:
	if base.F64_ne(t, t) != 0 {
		goto cj
	}
	dR = t
ck:
	if base.F64_ne(z, z) != 0 {
		goto cl
	}
	dS = z
cm:
	if base.F64_ne(n, n) != 0 {
		goto cn
	}
	dT = n
co:
	if base.F64_ne(o, o) != 0 {
		goto cp
	}
	dU = o
cq:
	aJ = dT
	aK = dS
	aL = dU
	aM = dR
	goto N
bB:
	dO = base.F64_copysign(float64(0), n)
	goto bC
bD:
	dP = base.F64_copysign(float64(0), o)
	goto bE
bF:
	dQ = float64(1)
	goto bG
cj:
	dR = base.F64_copysign(float64(0), t)
	goto ck
cl:
	dS = base.F64_copysign(float64(0), z)
	goto cm
cn:
	dT = base.F64_copysign(float64(0), n)
	goto co
cp:
	dU = base.F64_copysign(float64(0), o)
	goto cq
bJ:
	d1 = base.F64_copysign(float64(0), J)
	goto bK
bL:
	d2 = base.F64_copysign(float64(0), I)
	goto bM
bN:
	d3 = float64(1)
	goto bO
bQ:
	if cM == 0 {
		aN = p
		aO = A
		aP = q
		aQ = u
		goto O
	}
	if base.F64_eq(base.F64_abs(dW), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto u
	}
	if base.F64_eq(base.F64_abs(dX), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto u
	}
	if base.F64_eq(base.F64_abs(dY), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto u
	}
	if base.F64_ne(base.F64_abs(dZ), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto q
	}
u:
	if base.F64_ne(u, u) != 0 {
		goto cr
	}
	d8 = u
cs:
	if base.F64_ne(A, A) != 0 {
		goto ct
	}
	d9 = A
cu:
	if base.F64_ne(p, p) != 0 {
		goto cv
	}
	ea = p
cw:
	if base.F64_ne(q, q) != 0 {
		goto cx
	}
	eb = q
cy:
	aN = ea
	aO = d9
	aP = eb
	aQ = d8
	goto O
bR:
	d5 = base.F64_copysign(float64(0), p)
	goto bS
bT:
	d6 = base.F64_copysign(float64(0), q)
	goto bU
bV:
	d7 = float64(1)
	goto bW
cr:
	d8 = base.F64_copysign(float64(0), u)
	goto cs
ct:
	d9 = base.F64_copysign(float64(0), A)
	goto cu
cv:
	ea = base.F64_copysign(float64(0), p)
	goto cw
cx:
	eb = base.F64_copysign(float64(0), q)
	goto cy
cz:
	ev = *(*float64)(unsafe.Add(a, uint32(v)+8))
	if base.F64_eq(base.F64_abs(ev), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto cA
	}
	ew = float64(0)
cB:
	ex = base.F64_copysign(ew, ev)
	if base.F64_eq(em, math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto cC
	}
	ey = float64(0)
cD:
	ez = base.F64_copysign(ey, ak)
	eA = math.Float64frombits(uint64(0x7ff0000000000000))
	*(*float64)(unsafe.Add(a, uint32(f)+8)) = base.F64_mul(base.F64_add(base.F64_mul(ex, c), base.F64_mul(ez, ed)), eA)
	*(*float64)(unsafe.Add(a, uint32(f))) = base.F64_mul(base.F64_add(base.F64_mul(ez, c), base.F64_mul(g, ex)), eA)
	goto P
c:
	goto P
Q:
	ak = *(*float64)(unsafe.Add(a, uint32(v)))
	em = base.F64_abs(ak)
	if base.F64_eq(em, math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto cE
	}
	en = base.F64_abs(c)
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(c)<<1) {
		aS = en
		goto R
	}
	f6 = *(*float64)(unsafe.Add(a, uint32(v)+8))
	if base.F64_eq(base.F64_abs(f6), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto S
	}
	aS = en
R:
	eo = math.Float64frombits(uint64(0x7ff0000000000000))
	ep = base.F64_abs(g)
	if base.F64_ne(aS, eo)&base.F64_ne(ep, eo) != 0 {
		goto c
	}
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(ak)<<1) {
		goto c
	}
	bX = *(*float64)(unsafe.Add(a, uint32(v)+8))
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(bX)<<1) {
		goto c
	}
	if base.F64_ne(aS, math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto cF
	}
	eq = float64(1)
cG:
	er = base.F64_copysign(eq, c)
	if base.F64_ne(ep, math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto cH
	}
	es = float64(1)
cI:
	et = base.F64_copysign(es, g)
	eu = float64(0)
	*(*float64)(unsafe.Add(a, uint32(f)+8)) = base.F64_mul(base.F64_sub(base.F64_mul(bX, er), base.F64_mul(ak, et)), eu)
	*(*float64)(unsafe.Add(a, uint32(f))) = base.F64_mul(base.F64_add(base.F64_mul(ak, er), base.F64_mul(et, bX)), eu)
	goto c
T:
	*(*float64)(unsafe.Add(a, uint32(f)+8)) = aR
	if base.F64_eq(bW, bW) != 0 {
		goto c
	}
	if base.F64_eq(aR, aR) != 0 {
		goto c
	}
	goto Q
b2:
	ei = *(*float64)(unsafe.Add(a, uint32(v)+8))
	bV = base.F64_div(g, c)
	ej = *(*float64)(unsafe.Add(a, uint32(v)))
	ek = base.F64_add(base.F64_mul(g, bV), c)
	el = base.F64_div(base.F64_add(base.F64_mul(ei, bV), ej), ek)
	*(*float64)(unsafe.Add(a, uint32(f))) = el
	aR = base.F64_div(base.F64_sub(ei, base.F64_mul(ej, bV)), ek)
	bW = el
	goto T
b1:
	if base.F64_ge(bT, bS) == 0 {
		goto cJ
	}
	ee = *(*float64)(unsafe.Add(a, uint32(v)))
	bU = base.F64_div(c, g)
	ef = *(*float64)(unsafe.Add(a, uint32(v)+8))
	eg = base.F64_add(base.F64_mul(c, bU), g)
	eh = base.F64_div(base.F64_add(base.F64_mul(ee, bU), ef), eg)
	*(*float64)(unsafe.Add(a, uint32(f))) = eh
	aR = base.F64_div(base.F64_sub(base.F64_mul(ef, bU), ee), eg)
	bW = eh
	goto T
bX:
	bS = base.F64_neg(c)
	goto bY
bZ:
	bT = ed
	goto b0
cJ:
	cZ = 9221120237041090560
	*(*int64)(unsafe.Add(a, uint32(f))) = cZ
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = cZ
	goto Q
U:
	aS = base.F64_abs(c)
	goto R
S:
	if uint64(base.I64_reinterpret_f64(g)<<1) < 18437736874454810624 {
		goto cz
	}
	goto U
cE:
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(c)<<1) {
		goto U
	}
	goto S
cF:
	eq = float64(0)
	goto cG
cH:
	es = float64(0)
	goto cI
cA:
	ew = float64(1)
	goto cB
cC:
	ey = float64(1)
	goto cD
bk:
	if aa != 68 {
		aw = aa
		goto I
	}
	bB = 0
	goto bl
L:
	if base.F64_eq(K, K)&base.F64_eq(h, h) != 0 {
		goto cK
	}
	d = base.F64_add(h, K)
a:
	eG = base.F64_mul(w, d)
	X = base.F64_abs(K)
	Y = base.F64_abs(h)
	fi = base.B2i32(uint64(base.I64_reinterpret_f64(X)) < uint64(base.I64_reinterpret_f64(Y)))
	if uint64(base.I64_reinterpret_f64(X)) < uint64(base.I64_reinterpret_f64(Y)) {
		goto cL
	}
	Z = Y
cM:
	bH = base.I64_reinterpret_f64(Z)
	c1 = int64(uint64(bH) >> 52)
	if c1 == 2047 {
		eO = Z
		goto V
	}
	if uint64(base.I64_reinterpret_f64(X)) < uint64(base.I64_reinterpret_f64(Y)) {
		goto cN
	}
	L = X
cO:
	if base.B2i32(bH == 0) == 0 {
		goto cP
	}
	ao = L
v:
	eP = Fn12592(m, ao, w)
	a = m.M
	if base.F64_eq(af, float64(0)) != 0 {
		b3 = eP
		e = eG
		goto cQ
	}
	gb = Fn12586(m, ao)
	a = m.M
	aT = base.F64_mul(af, base.F64_neg(d))
	bI = base.I64_reinterpret_f64(aT)
	ac = base.I32_wrap_i64(int64(uint64(bI)>>52)) & 2047
	if 63 <= uint32(ac+-969) {
		goto cR
	}
	cR = ac
cS:
	fj = 0
	ge = *(*float64)(unsafe.Add(a, _consts[12]))
	eQ = *(*float64)(unsafe.Add(a, _consts[13]))
	eR = base.F64_add(base.F64_mul(aT, ge), eQ)
	eS = base.F64_sub(eR, eQ)
	gf = *(*float64)(unsafe.Add(a, _consts[14]))
	gg = *(*float64)(unsafe.Add(a, _consts[15]))
	ap = base.F64_add(base.F64_mul(eS, gf), base.F64_add(base.F64_mul(eS, gg), aT))
	b2 = base.F64_mul(ap, ap)
	gh = *(*float64)(unsafe.Add(a, _consts[16]))
	gi = *(*float64)(unsafe.Add(a, _consts[17]))
	gj = *(*float64)(unsafe.Add(a, _consts[18]))
	gk = *(*float64)(unsafe.Add(a, _consts[19]))
	bJ = base.I64_reinterpret_f64(eR)
	cS = base.I32_wrap_i64(bJ) << 4 & 2032
	gl = *(*float64)(unsafe.Add(a, uint32(cS)+uint32(_consts[20])))
	eT = base.F64_add(base.F64_mul(base.F64_mul(b2, b2), base.F64_add(base.F64_mul(ap, gh), gi)), base.F64_add(base.F64_mul(b2, base.F64_add(base.F64_mul(ap, gj), gk)), base.F64_add(gl, ap)))
	f3 = *(*int64)(unsafe.Add(a, uint32(cS)+uint32(_consts[21])))
	c4 = f3 + bJ<<45
	if cR != 0 {
		goto cT
	}
	gm = Fn12575(m, eT, c4, bJ)
	a = m.M
	P = gm
d:
	b3 = base.F64_mul(P, eP)
	e = base.F64_add(base.F64_mul(af, gb), eG)
cQ:
	fk = m.G0
	ad = fk - 16
	m.G0 = ad
	bD = base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(e))>>32)) & 2147483647
	if 1072243195 < uint32(bD) {
		goto cU
	}
	if uint32(bD) < 1045430272 {
		Q = e
		goto e
	}
	gn = Fn12564(m, e, float64(0), 0)
	a = m.M
	Q = gn
e:
	m.G0 = ad + 16
	fm = m.G0
	ae = fm - 16
	m.G0 = ae
	bE = base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(e))>>32)) & 2147483647
	if 1072243195 < uint32(bE) {
		goto cV
	}
	if uint32(bE) < 1044816030 {
		R = float64(1)
		goto f
	}
	gt = Fn12561(m, e, float64(0))
	a = m.M
	R = gt
f:
	m.G0 = ae + 16
	eV = base.F64_mul(b3, R)
	if base.F64_eq(base.F64_abs(eV), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto cW
	}
	eW = base.F64_mul(b3, Q)
	if base.F64_ne(base.F64_abs(eW), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		aY = eW
		aZ = eV
		goto g
	}
cW:
	*(*int32)(unsafe.Add(a, _consts[5])) = 68
	goto J
cK:
	c0 = base.I64_reinterpret_f64(K)
	bC = base.I32_wrap_i64(int64(uint64(c0) >> 32))
	cP = base.I32_wrap_i64(c0)
	if bC+-1072693248|cP == 0 {
		f7 = Fn12557(m, h)
		a = m.M
		d = f7
		goto a
	}
	cQ = int32(uint32(bC)>>30) & 2
	bG = base.I64_reinterpret_f64(h)
	ax = cQ | base.I32_wrap_i64(int64(uint64(bG)>>63))
	ab = base.I32_wrap_i64(int64(uint64(bG)>>32)) & 2147483647
	if ab|base.I32_wrap_i64(bG) != 0 {
		goto cX
	}
	switch ax {
	default:
		bY = h
	case 2:
		goto cY
	case 3:
		goto cZ
	}
W:
	d = bY
	goto a
c0:
	ga = *(*float64)(unsafe.Add(a, uint32(ax<<3)+uint32(_consts[22])))
	bY = ga
	goto W
c1:
	if ab == 2146435072 {
		goto c2
	}
	if uint32(ab) <= uint32(ay+67108864) {
		goto c3
	}
c2:
	d = base.F64_copysign(float64(1.5707963267948966), h)
	goto a
cZ:
	d = float64(-3.141592653589793)
	goto a
cY:
	d = float64(3.141592653589793)
	goto a
cX:
	ay = bC & 2147483647
	if ay|cP == 0 {
		d = base.F64_copysign(float64(1.5707963267948966), h)
		goto a
	}
	if ay != 2146435072 {
		goto c1
	}
	if ab != 2146435072 {
		goto c0
	}
	f8 = *(*float64)(unsafe.Add(a, uint32(ax<<3)+uint32(_consts[23])))
	d = f8
	goto a
c3:
	if cQ == 0 {
		goto c4
	}
	if uint32(ab+67108864) < uint32(ay) {
		al = float64(0)
		goto c5
	}
c4:
	f9 = Fn12557(m, base.F64_abs(base.F64_div(h, K)))
	a = m.M
	al = f9
c5:
	switch ax {
	default:
		bY = al
		goto W
	case 1:
		goto c6
	case 2:
		goto c7
	case 3:
	}
	d = base.F64_add(base.F64_add(al, float64(-1.2246467991473532e-16)), float64(-3.141592653589793))
	goto a
c7:
	d = base.F64_sub(float64(3.141592653589793), base.F64_add(al, float64(-1.2246467991473532e-16)))
	goto a
c6:
	d = base.F64_neg(al)
	goto a
V:
	ao = eO
	goto v
cL:
	Z = X
	goto cM
cN:
	L = Y
	goto cO
cP:
	c2 = base.I64_reinterpret_f64(L)
	c3 = int64(uint64(c2) >> 52)
	if c3 == 2047 {
		ao = L
		goto v
	}
	if !(base.I32_wrap_i64(c3)-base.I32_wrap_i64(c1) < 65) {
		ao = base.F64_add(X, Y)
		goto v
	}
	if uint64(c2) < 6908521828386340864 {
		goto c8
	}
	eH = float64(1.90109156629516e-211)
	N = base.F64_mul(Z, eH)
	O = base.F64_mul(L, eH)
	bZ = float64(5.260135901548374e+210)
X:
	eJ = base.F64_mul(O, O)
	eK = base.F64_mul(N, N)
	eL = float64(1.34217729e+08)
	eM = base.F64_mul(N, eL)
	am = base.F64_add(eM, base.F64_sub(N, eM))
	b0 = base.F64_sub(N, am)
	eN = base.F64_mul(O, eL)
	an = base.F64_add(eN, base.F64_sub(O, eN))
	b1 = base.F64_sub(O, an)
	eO = base.F64_mul(bZ, base.F64_sqrt(base.F64_add(eJ, base.F64_add(eK, base.F64_add(base.F64_add(base.F64_mul(b0, b0), base.F64_add(base.F64_mul(base.F64_add(am, am), b0), base.F64_sub(base.F64_mul(am, am), eK))), base.F64_add(base.F64_mul(b1, b1), base.F64_add(base.F64_mul(base.F64_add(an, an), b1), base.F64_sub(base.F64_mul(an, an), eJ))))))))
	goto V
c8:
	if 2580562586483294207 < uint64(bH) {
		N = Z
		O = L
		bZ = float64(1)
		goto X
	}
	eI = float64(5.260135901548374e+210)
	N = base.F64_mul(Z, eI)
	O = base.F64_mul(L, eI)
	bZ = float64(1.90109156629516e-211)
	goto X
cR:
	if !(969 <= uint32(ac)) {
		P = float64(1)
		goto d
	}
	if uint32(ac) < 1033 {
		cR = 0
		goto cS
	}
	if bI == -4503599627370496 {
		P = float64(0)
		goto d
	}
	if ac == 2047 {
		P = base.F64_add(aT, float64(1))
		goto d
	}
	if !(-1 < bI) {
		gc = Fn12572(m, 0)
		a = m.M
		P = gc
		goto d
	}
	gd = Fn12573(m, 0)
	a = m.M
	P = gd
	goto d
cT:
	eU = base.F64_reinterpret_i64(c4)
	P = base.F64_add(base.F64_mul(eU, eT), eU)
	goto d
cU:
	if !(uint32(bD) < 2146435072) {
		Q = base.F64_sub(e, e)
		goto e
	}
	fl = Fn12563(m, e, ad)
	a = m.M
	aU = *(*float64)(unsafe.Add(a, uint32(ad)+8))
	aV = *(*float64)(unsafe.Add(a, uint32(ad)))
	switch fl & 3 {
	default:
	case 1:
		goto c9
	case 2:
		goto da
	case 3:
		goto db
	}
	gp = Fn12564(m, aV, aU, 1)
	a = m.M
	Q = gp
	goto e
db:
	gs = Fn12561(m, aV, aU)
	a = m.M
	Q = base.F64_neg(gs)
	goto e
da:
	gr = Fn12564(m, aV, aU, 1)
	a = m.M
	Q = base.F64_neg(gr)
	goto e
c9:
	gq = Fn12561(m, aV, aU)
	a = m.M
	Q = gq
	goto e
cV:
	if !(uint32(bE) < 2146435072) {
		R = base.F64_sub(e, e)
		goto f
	}
	fn = Fn12563(m, e, ae)
	a = m.M
	aW = *(*float64)(unsafe.Add(a, uint32(ae)+8))
	aX = *(*float64)(unsafe.Add(a, uint32(ae)))
	switch fn & 3 {
	default:
	case 1:
		goto dc
	case 2:
		goto dd
	case 3:
		goto de
	}
	gu = Fn12561(m, aX, aW)
	a = m.M
	R = gu
	goto f
de:
	gx = Fn12564(m, aX, aW, 1)
	a = m.M
	R = gx
	goto f
dd:
	gw = Fn12561(m, aX, aW)
	a = m.M
	R = base.F64_neg(gw)
	goto f
dc:
	gv = Fn12564(m, aX, aW, 1)
	a = m.M
	R = base.F64_neg(gv)
	goto f
bn:
	aA = Fn2372(m, 24)
	a = m.M
	if aA == 0 {
		ft = *(*int32)(unsafe.Add(a, _consts[24]))
		fu = Fn1132(m, ft)
		a = m.M
		B = fu
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(aA+4))) = 20158236
	cT = *(*int32)(unsafe.Add(a, _consts[25]))
	if 1073741823 < cT {
		S = aA
		goto K
	}
	*(*int32)(unsafe.Add(a, _consts[25])) = cT + 1
	S = aA
	goto K
}
func Fn1379(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var bh, f, V, bi, W, b, bj, bk, as, I, c, bl, bm, bn, bo, bp int32
	var bq, r, br, bs, bt, bu, bv, bw, bx, by, bz, bA, at, x, bB, bC int32
	var bD, bE, s, au, av, aw, ax, bF, y, ay, j, bG, z, az, aA, aB int32
	var aC, aD, A, aE, bH, X, Y, bI, bJ, B, C, D, bK, J, aF, aG int32
	var bL, aH, aI, aJ, Z, bM, bN, p, k, K, e, bO, aa, E, bP, aK int32
	var g, q, aL, t, aM, u, ab, aN, bQ, ac, aO, aP, aQ, aR, bR, v int32
	var aS, aT, aU, bS, bT, ad, L, N, bU, ae, bV, bW, bX, aV, af, O int32
	var d, aW, bY, bZ, ag, P, Q, b0, ah, b1, b2, b3, aX, b4, aY, ai int32
	var aZ, a0, b5, b6, R, aj, b7, l, n, a1, ak, b8, b9, ca, S, al int32
	var cb, cc, T, cd, ce, a2, F, o, am, a3, a4, cf, cg, ch, ci, cj int32
	var ck, h int32
	var G, a5, a6, w, a7, an, cl, ao, a8, a9, ba, bb, cm, ap, bc, bd float64
	var be, aq, U, bf, ar, cn, H, co, i, bg float64
	var cp int64
	bh = m.G0
	f = bh - 16
	m.G0 = f
	V = Fn3114(m, l1, f+8)
	a = m.M
	if V != 0 {
		goto o
	}
	h = 0
a:
	m.G0 = f + 16
	return h
o:
	bi = *(*int32)(unsafe.Add(a, uint32(f)+8))
	W = V + -1
p:
	b = W + 1
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(bj<<2)+uint32(_consts[26]))))
	if bk&8 != 0 {
		W = b
		goto p
	}
	as = f + 12
	G = float64(-1)
	I = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	c = b + (base.B2i32(I == 45) | base.B2i32(I == 43))
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(bl)+uint32(_consts[27]))))
	switch bm + -105 {
	case 0:
		goto q
	default:
		s = b
		w = G
	case 5:
		goto r
	}
c:
	*(*int32)(unsafe.Add(a, uint32(as))) = s
	a7 = w
s:
	au = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if b == au {
		goto t
	}
	i = a7
	l = au
	n = 0
b:
	a1 = l + -1
u:
	ak = a1 + 1
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(ak))))
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(b8<<2)+uint32(_consts[26]))))
	if b9&8 != 0 {
		a1 = ak
		goto u
	}
	if ak != V+bi {
		goto f
	}
	ca = 0
	S = *(*int32)(unsafe.Add(a, _consts[9]))
	al = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[28])))
	if al == ca {
		goto v
	}
	cb = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[28]))) = cb
	cc = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[29]))) = cc + -1
	F = al
i:
	Fn2197(m, F)
	a = m.M
	if n != 0 {
		goto w
	}
	bg = i
x:
	*(*float64)(unsafe.Add(a, uint32(F+8))) = bg
	o = F
y:
	if l0 != 20182860 {
		goto z
	}
	h = o
	goto a
r:
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(c+1))))
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(bB)+uint32(_consts[27]))))
	if bC != 97 {
		s = b
		w = G
		goto c
	}
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(c+2))))
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(bD)+uint32(_consts[27]))))
	if bE != 110 {
		s = b
		w = G
		goto c
	}
	if I == 45 {
		goto A
	}
	a6 = math.Float64frombits(uint64(0x7ff8000000000000))
B:
	s = c + 3
	w = a6
	goto c
q:
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(c+1))))
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(bn)+uint32(_consts[27]))))
	if bo != 110 {
		s = b
		w = G
		goto c
	}
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(c+2))))
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(bp)+uint32(_consts[27]))))
	if bq != 102 {
		s = b
		w = G
		goto c
	}
	r = c + 3
	br = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(br)+uint32(_consts[27]))))
	if bs != 105 {
		x = r
		goto e
	}
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(c+4))))
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(bt)+uint32(_consts[27]))))
	if bu != 110 {
		x = r
		goto e
	}
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(c+5))))
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(bv)+uint32(_consts[27]))))
	if bw != 105 {
		x = r
		goto e
	}
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(c+6))))
	by = int32(*(*uint8)(unsafe.Add(a, uint32(bx)+uint32(_consts[27]))))
	if by != 116 {
		x = r
		goto e
	}
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(c+7))))
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(bz)+uint32(_consts[27]))))
	if bA == 121 {
		goto C
	}
	at = r
D:
	x = at
e:
	*(*int32)(unsafe.Add(a, uint32(as))) = x
	if I == 45 {
		goto E
	}
	a5 = math.Float64frombits(uint64(0x7ff0000000000000))
F:
	a7 = a5
	goto s
C:
	at = c + 8
	goto D
E:
	a5 = math.Float64frombits(uint64(0xfff0000000000000))
	goto F
A:
	a6 = math.Float64frombits(uint64(0xfff8000000000000))
	goto B
G:
	cj = 0
	ck = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4116(m, ck, 16789548)
	a = m.M
	h = cj
	goto a
f:
	ch = 0
	ci = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4116(m, ci, 16901598)
	a = m.M
	h = ch
	goto a
g:
	cf = 0
	cg = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4116(m, cg, 16802568)
	a = m.M
	h = cf
	goto a
t:
	av = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	switch av + -43 {
	case 0:
		goto H
	default:
	case 2:
		aw = 1
		goto j
	}
	y = b
	ay = av
	j = 0
I:
	if ay&255 != 48 {
		z = y
		goto k
	}
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(y+1))))
	if bG|32 != 120 {
		z = y
		goto k
	}
	z = y + 2
k:
	az = z + -1
	aA = az
	aB = az
J:
	aC = 1
	aD = aB + aC
	A = aA + aC
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	bH = *(*int32)(unsafe.Add(a, uint32(aE<<2)+uint32(_consts[30])))
	if -1 < bH {
		aA = A
		aB = aD
		goto J
	}
	if aE == 46 {
		goto K
	}
	B = A
	C = A
L:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = C
	D = C - z
	if D == 0 {
		goto f
	}
	if 268435187 < D {
		goto G
	}
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if bK|32 == 112 {
		goto M
	}
	k = B
	K = 0
N:
	e = C - aD
	if D < 1 {
		g = D
		goto l
	}
	bO = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aa = z - C + bO + 1
	E = D
O:
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(aa-base.B2i32(e < E)))))
	if bP != 48 {
		g = E
		goto l
	}
	aK = 1
	if aK < E {
		aa = aa + aK
		E = E + -1
		goto O
	}
	i = float64(0)
	l = k
	n = j
	goto b
j:
	ax = W + 2
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(ax))))
	y = ax
	ay = bF
	j = aw
	goto I
H:
	aw = 0
	goto j
K:
	X = A
P:
	Y = X + 1
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	bJ = *(*int32)(unsafe.Add(a, uint32(bI<<2)+uint32(_consts[30])))
	if -1 < bJ {
		X = Y
		goto P
	}
	B = Y
	C = X + 0
	goto L
M:
	J = B + 1
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	switch aF + -43 {
	case 0, 2:
		goto Q
	default:
		aH = aF
		aI = J
	}
R:
	if 9 < uint32((aH+-48)&255) {
		goto f
	}
	aJ = aI
S:
	Z = aJ + 1
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	if uint32((bM+-48)&255) < 10 {
		aJ = Z
		goto S
	}
	bN = m.G0
	p = bN - 128
	m.G0 = p
	*(*int32)(unsafe.Add(a, uint32(p)+40)) = J
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = J
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = -1
	Fn12665(m, p, 0)
	a = m.M
	cp = Fn12667(m, p, 10, 1, 2147483648)
	a = m.M
	m.G0 = p + 128
	k = Z
	K = base.I32_wrap_i64(cp)
	goto N
Q:
	aG = B + 2
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(aG))))
	aH = bL
	aI = aG
	goto R
l:
	an = float64(0)
	if g == 0 {
		i = an
		l = k
		n = j
		goto b
	}
	if K < -1073741824 {
		i = an
		l = k
		n = j
		goto b
	}
	if 1073741823 < K {
		goto g
	}
	q = g + -1
	aL = 2
	t = K - e<<(uint(aL)%32)
	aM = q<<(uint(aL)%32) + t
	u = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ab = u - base.B2i32(e <= q) - g
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(ab+1))))
	if aN == 48 {
		v = aM
		goto T
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(aN<<2)+uint32(_consts[30])))
	ac = bQ
	aO = aM
U:
	aP = 1
	aQ = aO + aP
	aR = 2
	bR = base.I32_div_s(ac, aR)
	if uint32(aR) < uint32(ac+aP) {
		ac = bR
		aO = aQ
		goto U
	}
	v = aQ
T:
	if v < -1074 {
		i = an
		l = k
		n = j
		goto b
	}
	if 1024 < v {
		goto g
	}
	aS = -1021
	if aS < v {
		goto V
	}
	aT = aS
W:
	aU = aT + -53
	if t < aU {
		goto X
	}
	if 0 <= q {
		goto Y
	}
	cl = Fn12596(m, float64(0), t)
	a = m.M
	i = cl
	l = k
	n = j
	goto b
X:
	af = aU + (t ^ -1)
	O = af & 3
	d = base.I32_div_s(af, int32(4))
	if q <= d {
		aq = float64(0)
		goto m
	}
	aW = g + -2
	if (d-g)&1 == 0 {
		goto Z
	}
	ap = float64(0)
	ag = q
aa:
	if aW == d {
		aq = ap
		goto m
	}
	P = u - ag
	bc = ap
	Q = ag
ab:
	bd = float64(16)
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(P-base.B2i32(e <= Q)))))
	ah = 2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0<<(uint(ah)%32))+uint32(_consts[30])))
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(P-base.B2i32(e < Q)+1))))
	b3 = *(*int32)(unsafe.Add(a, uint32(b2<<(uint(ah)%32))+uint32(_consts[30])))
	be = base.F64_add(base.F64_mul(base.F64_add(base.F64_mul(bc, bd), base.F64_convert_i32_s(b1)), bd), base.F64_convert_i32_s(b3))
	aX = Q + -2
	if d < aX {
		P = P + ah
		bc = be
		Q = aX
		goto ab
	}
	aq = be
m:
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(u-base.B2i32(e <= d)-d))))
	aY = 2
	ai = *(*int32)(unsafe.Add(a, uint32(b4<<(uint(aY)%32))+uint32(_consts[30])))
	aZ = aY << (uint(O) % 32)
	U = base.F64_add(base.F64_mul(aq, float64(16)), base.F64_convert_i32_u(ai&(16-aZ)))
	if ai&(int32(1)<<(uint(O)%32)) == 0 {
		H = U
		goto d
	}
	if ai&int32(int64(int32(3)<<(uint(O)%32))+int64(int32(-1))) != 0 {
		goto h
	}
	if O != 3 {
		goto n
	}
	a0 = d + 1
	if g <= a0 {
		goto n
	}
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(u-base.B2i32(e <= a0)+(d^-1)))))
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(b5<<2)+uint32(_consts[30]))))
	if b6&1 != 0 {
		goto h
	}
n:
	if af < 4 {
		H = U
		goto d
	}
	R = d
	aj = u - d + 1
ac:
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(aj-base.B2i32(e < R)))))
	if b7 != 48 {
		goto h
	}
	if R < 2 {
		H = U
		goto d
	}
	R = R + -1
	aj = aj + 1
	goto ac
V:
	aT = v
	goto W
Y:
	if g&1 != 0 {
		goto ad
	}
	ad = q
	ao = float64(0)
ae:
	if q == 0 {
		bb = ao
		goto af
	}
	L = ad
	a8 = ao
	N = u - ad
ag:
	a9 = float64(16)
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(N-base.B2i32(e <= L)))))
	ae = 2
	bV = *(*int32)(unsafe.Add(a, uint32(bU<<(uint(ae)%32))+uint32(_consts[30])))
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(N-base.B2i32(e < L)+1))))
	bX = *(*int32)(unsafe.Add(a, uint32(bW<<(uint(ae)%32))+uint32(_consts[30])))
	ba = base.F64_add(base.F64_mul(base.F64_add(base.F64_mul(a8, a9), base.F64_convert_i32_s(bV)), a9), base.F64_convert_i32_s(bX))
	aV = L + -2
	if aV != -1 {
		L = aV
		a8 = ba
		N = N + ae
		goto ag
	}
	bb = ba
af:
	cm = Fn12596(m, bb, t)
	a = m.M
	i = cm
	l = k
	n = j
	goto b
ad:
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(ab+1))))
	bT = *(*int32)(unsafe.Add(a, uint32(bS<<2)+uint32(_consts[30])))
	ad = g + -2
	ao = base.F64_convert_i32_s(bT)
	goto ae
Z:
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(ab+1))))
	bZ = *(*int32)(unsafe.Add(a, uint32(bY<<2)+uint32(_consts[30])))
	ap = base.F64_convert_i32_s(bZ)
	ag = aW
	goto aa
d:
	co = Fn12596(m, H, d<<2+t)
	a = m.M
	i = co
	l = k
	n = j
	goto b
h:
	bf = base.F64_convert_i32_u(aZ)
	ar = base.F64_add(U, bf)
	if v != 1024 {
		H = ar
		goto d
	}
	cn = Fn12596(m, bf, 53)
	a = m.M
	if base.F64_eq(ar, cn) != 0 {
		goto g
	}
	H = ar
	goto d
v:
	T = Fn2372(m, 16)
	a = m.M
	if T == 0 {
		cd = *(*int32)(unsafe.Add(a, _consts[24]))
		ce = Fn1132(m, cd)
		a = m.M
		o = ce
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(T+4))) = 20182860
	a2 = *(*int32)(unsafe.Add(a, _consts[31]))
	if 1073741823 < a2 {
		F = T
		goto i
	}
	*(*int32)(unsafe.Add(a, _consts[31])) = a2 + 1
	F = T
	goto i
w:
	bg = base.F64_neg(i)
	goto x
z:
	if o == 0 {
		h = o
		goto a
	}
	am = Fn862(m, l0, o)
	a = m.M
	a3 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < a3 {
		h = am
		goto a
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = a4
	if a4 != 0 {
		h = am
		goto a
	}
	Fn2144(m, o)
	a = m.M
	h = am
	goto a
}
func Fn2308(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var cG, o, cH, a5, a6, a7, a8, cI, h, k, a9, cJ, ba, bb, ab, bc int32
	var bd, be, ac, bf, cK, bg, bh, bi, l, bj, cL, ad, bk, cM, bl, cN int32
	var ae, bm, cO, p, bn, bo, af, cP, bp, bq, ag, cQ, br, bs, cR, bt int32
	var bu, b, ah, cS, q, bv, bw, ai, cT, bx, by, cU, bz, bA, aj, cV int32
	var bB, B, cW, bC, e, cX, f, r, ak, C, al, cY, am, D, an, cZ int32
	var ao, E, ap, c0, aq, F, ar, c1, as, G, H, bD, I, at, c2, bE int32
	var au, av, c3, bF, aw, ax, c4, bG, ay, az, c5, bH, aA, aB, bI, c int32
	var aC, bJ, bK, aD, c6, bL, s, c7, bM, d, J, bN, K, aE, c8, bO int32
	var bP, L, aF, c9, bQ, bR, N, aG, da, bS, bT, O, aH, db, bU, aI int32
	var bV, dc, aJ, dd, t, P, bW, u, aK, bX, bY, Q, aL, aM, bZ, n int32
	var R, aN, de, b0, df, dg, dh, b1, b2, di, b3, dj, dk, b4, dl, dm int32
	var dn, v, aO, b5, b6, b7, b8, b9, aP, w, ca, cb, cc, aQ, cd, do int32
	var ce, dp, dq, cf, cg, dr, ds, ch, dt, ci, aR, x, cj, du, i, ck int32
	var cl, cm, cn, S, dv, y, z, co, cp, cq, cr, cs, aS, aT, A, ct int32
	var aU, aV, cu, cv, aW, g, cw, cx, cy, dw, dx, dy, dz, dA, cz, dB int32
	var dC, j, dD, cA, dE, cB int32
	var dF, aX, dG, T, U, cC, dH, dI, aY, dJ, dK, dL, aZ, dM, V, W int64
	var cD, dN, a0, dO, dP, a1, dQ, X, Y, cE, dR, a2, dS, dT, a3, dU int64
	var Z, aa, cF, dV, a4, dW int64
	_, _, _, _, _ = cY, cZ, c0, c1, c7
	cG = m.G0
	o = cG - 16
	m.G0 = o
	if l3 == 0 {
		goto v
	}
	cH = 0
	*(*uint8)(unsafe.Add(a, uint32(l3))) = uint8(cH)
v:
	a5 = 20203648
	*(*int32)(unsafe.Add(a, uint32(l0+120))) = a5
	a6 = 0
	*(*int32)(unsafe.Add(a, uint32(l0+84))) = a6
	a7 = 1
	*(*uint8)(unsafe.Add(a, uint32(l0+76))) = uint8(a7)
	a8 = l4 + 448
	cI = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = cI + a7
	h = *(*int32)(unsafe.Add(a, uint32(l4+456)))
	k = h + 352
	a9 = base.B2i32(20199488 <= uint32(k)) & base.B2i32(uint32(k) < uint32(a5))
	cJ = *(*int32)(unsafe.Add(a, uint32(l0+104)))
	ba = cJ << 15
	if ba < a6 {
		goto w
	}
	if a9 == 0 {
		goto x
	}
	bb = h + 368
	dF = *(*int64)(unsafe.Add(a, uint32(bb)))
	aX = dF + 1
	*(*int64)(unsafe.Add(a, uint32(bb))) = aX
	ab = h + 360
	dG = *(*int64)(unsafe.Add(a, uint32(ab)))
	T = dG
y:
	if aX <= T {
		goto z
	}
	U = *(*int64)(unsafe.Add(a, uint32(ab)))
	if U == T {
		goto A
	}
	cC = U
B:
	*(*int64)(unsafe.Add(a, uint32(ab))) = cC
	if U != T {
		T = U
		goto y
	}
z:
	dH = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(k))) = dH + 1
	l = 1
d:
	bj = l4 + 432
	cL = *(*int32)(unsafe.Add(a, uint32(bj)))
	ad = cL + l
	*(*int32)(unsafe.Add(a, uint32(bj))) = ad
	bk = l4 + 436
	cM = *(*int32)(unsafe.Add(a, uint32(bk)))
	if uint32(ad) <= uint32(cM) {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(bk))) = ad
C:
	bl = l4 + 440
	cN = *(*int32)(unsafe.Add(a, uint32(bl)))
	ae = cN + ba
	*(*int32)(unsafe.Add(a, uint32(bl))) = ae
	bm = l4 + 444
	cO = *(*int32)(unsafe.Add(a, uint32(bm)))
	if uint32(ae) <= uint32(cO) {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(bm))) = ae
D:
	p = *(*int32)(unsafe.Add(a, uint32(l4+456)))
	bn = p + 376
	if uint32(bn) < 20199488 {
		goto j
	}
	if 20203648 <= uint32(bn) {
		goto j
	}
	bo = p + 392
	dP = *(*int64)(unsafe.Add(a, uint32(bo)))
	a1 = dP + -1
	*(*int64)(unsafe.Add(a, uint32(bo))) = a1
	af = p + 384
	dQ = *(*int64)(unsafe.Add(a, uint32(af)))
	X = dQ
E:
	if a1 <= X {
		goto g
	}
	Y = *(*int64)(unsafe.Add(a, uint32(af)))
	cP = base.B2i32(Y == X)
	if Y == X {
		goto F
	}
	cE = Y
G:
	*(*int64)(unsafe.Add(a, uint32(af))) = cE
	if cP == 0 {
		X = Y
		goto E
	}
g:
	ag = l0 + 124
	cQ = *(*int32)(unsafe.Add(a, uint32(ag)))
	br = 60
	bs = ag + cQ*br
	cR = *(*int32)(unsafe.Add(a, uint32(l0+116)))
	bt = ag + cR*br
	if uint32(bt) <= uint32(bs) {
		goto H
	}
	bu = l0 + 80
	b = bs
I:
	ah = b + 32
	cS = *(*int32)(unsafe.Add(a, uint32(ah)))
	if cS == 0 {
		goto J
	}
	q = *(*int32)(unsafe.Add(a, uint32(l4+456)))
	bv = q + 120
	if uint32(bv) < 20199488 {
		goto k
	}
	if 20203648 <= uint32(bv) {
		goto k
	}
	bw = q + 136
	dT = *(*int64)(unsafe.Add(a, uint32(bw)))
	a3 = dT + -1
	*(*int64)(unsafe.Add(a, uint32(bw))) = a3
	ai = q + 128
	dU = *(*int64)(unsafe.Add(a, uint32(ai)))
	Z = dU
K:
	if a3 <= Z {
		goto h
	}
	aa = *(*int64)(unsafe.Add(a, uint32(ai)))
	cT = base.B2i32(aa == Z)
	if aa == Z {
		goto L
	}
	cF = aa
M:
	*(*int64)(unsafe.Add(a, uint32(ai))) = cF
	if cT == 0 {
		Z = aa
		goto K
	}
h:
	cU = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = cU + -1
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(l1+193))))
	bA = b + 27
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(bA))))
	if bz == aj {
		e = l1
		goto l
	}
	cV = *(*int32)(unsafe.Add(a, uint32(l1)))
	bB = *(*int32)(unsafe.Add(a, uint32(cV+16)))
	if bB == 0 {
		goto N
	}
	B = bB
O:
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(B+193))))
	if cW == aj {
		e = B
		goto l
	}
	bC = *(*int32)(unsafe.Add(a, uint32(B+188)))
	if bC != 0 {
		B = bC
		goto O
	}
N:
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = bz
	*(*int32)(unsafe.Add(a, uint32(o))) = aj
	Fn2215(m, 21, 17058549, o)
	a = m.M
	e = l1
l:
	*(*int32)(unsafe.Add(a, uint32(b+44))) = e
	cX = int32(*(*uint8)(unsafe.Add(a, uint32(e+193))))
	*(*uint8)(unsafe.Add(a, uint32(bA))) = uint8(cX)
	f = 0
	r = 1
	ak = b + 40
P:
	C = *(*int32)(unsafe.Add(a, uint32(ak)))
	al = C & 3
	if al != 1 {
		goto Q
	}
	cY = Fn12314(m)
	a = m.M
	am = b + 40
R:
	D = *(*int32)(unsafe.Add(a, uint32(am)))
	an = D & 3
	if an != 1 {
		goto S
	}
	cZ = Fn12314(m)
	a = m.M
	ao = b + 40
T:
	E = *(*int32)(unsafe.Add(a, uint32(ao)))
	ap = E & 3
	if ap != 1 {
		goto U
	}
	c0 = Fn12314(m)
	a = m.M
	aq = b + 40
V:
	F = *(*int32)(unsafe.Add(a, uint32(aq)))
	ar = F & 3
	if ar != 1 {
		goto W
	}
	c1 = Fn12314(m)
	a = m.M
	as = b + 40
X:
	G = *(*int32)(unsafe.Add(a, uint32(as)))
	H = G & 3
	bD = 1
	I = base.B2i32(H != bD)
	if H == bD {
		c = I
		goto a
	}
	if f == H {
		c = I
		goto a
	}
	if r|base.B2i32(H != 3) == 0 {
		c = I
		goto a
	}
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	c2 = base.B2i32(at == G)
	if at == G {
		goto Y
	}
	bE = at
Z:
	*(*int32)(unsafe.Add(a, uint32(as))) = bE
	if c2 == 0 {
		goto X
	}
	c = I
a:
	if c != 0 {
		goto b
	}
	aC = 0
aa:
	bJ = aC + -1
	if uint32(aC) < 2 {
		goto ab
	}
	bK = Fn12373(m)
	a = m.M
	if bK != 0 {
		goto ac
	}
m:
	if uint32(bJ) < 10 {
		goto ad
	}
	bM = 10
n:
	d = b + 40
	J = *(*int32)(unsafe.Add(a, uint32(d)))
	switch J & 3 {
	case 0:
		goto b
	case 1:
		goto ae
	default:
	}
	aI = *(*int32)(unsafe.Add(a, uint32(d)))
	if aI == J {
		goto af
	}
	bV = aI
ag:
	*(*int32)(unsafe.Add(a, uint32(d))) = bV
	if aI != J {
		goto n
	}
b:
	dc = *(*int32)(unsafe.Add(a, uint32(b+40)))
	if uint32(dc) < 4 {
		goto e
	}
	aJ = b + 40
	dd = *(*int32)(unsafe.Add(a, uint32(aJ)))
	t = dd
ah:
	P = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if P == t {
		goto ai
	}
	bW = P
aj:
	*(*int32)(unsafe.Add(a, uint32(aJ))) = bW
	if P != t {
		t = P
		goto ah
	}
	u = t & -4
	if u == 0 {
		goto e
	}
	aK = int32(*(*uint16)(unsafe.Add(a, uint32(b+10))))
	bX = 1
	bY = *(*int32)(unsafe.Add(a, uint32(u)))
	if bY != 0 {
		goto ak
	}
	n = bX
	R = u
i:
	if uint32(n) <= uint32(aK) {
		goto al
	}
	Fn2215(m, 21, 17058476, 0)
	a = m.M
e:
	b1 = *(*int32)(unsafe.Add(a, uint32(b+20)))
	if b1 == 0 {
		goto o
	}
	b2 = b + 16
	di = *(*int32)(unsafe.Add(a, uint32(b2)))
	if di == 0 {
		goto am
	}
o:
	b4 = b + 24
	dl = int32(*(*uint16)(unsafe.Add(a, uint32(b4))))
	if dl != 0 {
		goto an
	}
	dm = Fn2274(m, b, l4)
	a = m.M
	j = dm
c:
	dD = *(*int32)(unsafe.Add(a, uint32(j)))
	cA = j + dD*60
	if uint32(cA) < uint32(bt) {
		b = cA
		goto I
	}
H:
	dE = *(*int32)(unsafe.Add(a, uint32(l0+88)))
	if dE != 0 {
		cB = l0
		goto ao
	}
	Fn2275(m, l0, l4)
	a = m.M
	cB = 0
ao:
	m.G0 = o + 16
	return cB
w:
	if a9 == 0 {
		goto ap
	}
	be = h + 368
	dL = *(*int64)(unsafe.Add(a, uint32(be)))
	aZ = dL + -1
	*(*int64)(unsafe.Add(a, uint32(be))) = aZ
	ac = h + 360
	dM = *(*int64)(unsafe.Add(a, uint32(ac)))
	V = dM
aq:
	bf = -1
	if aZ <= V {
		l = bf
		goto d
	}
	W = *(*int64)(unsafe.Add(a, uint32(ac)))
	cK = base.B2i32(W == V)
	if W == V {
		goto ar
	}
	cD = W
as:
	*(*int64)(unsafe.Add(a, uint32(ac))) = cD
	if cK == 0 {
		V = W
		goto aq
	}
	l = bf
	goto d
x:
	bc = h + 368
	dI = *(*int64)(unsafe.Add(a, uint32(bc)))
	aY = dI + 1
	*(*int64)(unsafe.Add(a, uint32(bc))) = aY
	bd = h + 360
	dJ = *(*int64)(unsafe.Add(a, uint32(bd)))
	if aY <= dJ {
		goto at
	}
	*(*int64)(unsafe.Add(a, uint32(bd))) = aY
at:
	dK = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(k))) = dK + 1
	l = 1
	goto d
A:
	cC = aX
	goto B
ap:
	bg = h + 368
	dN = *(*int64)(unsafe.Add(a, uint32(bg)))
	a0 = dN + -1
	*(*int64)(unsafe.Add(a, uint32(bg))) = a0
	bh = -1
	bi = h + 360
	dO = *(*int64)(unsafe.Add(a, uint32(bi)))
	if a0 <= dO {
		l = bh
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(bi))) = a0
	l = bh
	goto d
ar:
	cD = aZ
	goto as
j:
	bp = p + 392
	dR = *(*int64)(unsafe.Add(a, uint32(bp)))
	a2 = dR + -1
	*(*int64)(unsafe.Add(a, uint32(bp))) = a2
	bq = p + 384
	dS = *(*int64)(unsafe.Add(a, uint32(bq)))
	if a2 <= dS {
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(bq))) = a2
	goto g
F:
	cE = a1
	goto G
J:
	dC = Fn2306(m, b, l4)
	a = m.M
	j = dC
	goto c
k:
	bx = q + 136
	dV = *(*int64)(unsafe.Add(a, uint32(bx)))
	a4 = dV + -1
	*(*int64)(unsafe.Add(a, uint32(bx))) = a4
	by = q + 128
	dW = *(*int64)(unsafe.Add(a, uint32(by)))
	if a4 <= dW {
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(by))) = a4
	goto h
L:
	cF = a3
	goto M
au:
	c = aA
	goto a
Q:
	aA = 1
	if f == al {
		c = aA
		goto a
	}
	if r|base.B2i32(al != 3) == 0 {
		c = aA
		goto a
	}
	aB = *(*int32)(unsafe.Add(a, uint32(ak)))
	if aB == C {
		goto av
	}
	bI = aB
aw:
	*(*int32)(unsafe.Add(a, uint32(ak))) = bI
	if aB != C {
		goto P
	}
	goto au
S:
	ay = 1
	if f == an {
		c = ay
		goto a
	}
	if r|base.B2i32(an != 3) == 0 {
		c = ay
		goto a
	}
	az = *(*int32)(unsafe.Add(a, uint32(am)))
	c5 = base.B2i32(az == D)
	if az == D {
		goto ax
	}
	bH = az
ay:
	*(*int32)(unsafe.Add(a, uint32(am))) = bH
	if c5 == 0 {
		goto R
	}
	c = ay
	goto a
U:
	aw = 1
	if f == ap {
		c = aw
		goto a
	}
	if r|base.B2i32(ap != 3) == 0 {
		c = aw
		goto a
	}
	ax = *(*int32)(unsafe.Add(a, uint32(ao)))
	c4 = base.B2i32(ax == E)
	if ax == E {
		goto az
	}
	bG = ax
aA:
	*(*int32)(unsafe.Add(a, uint32(ao))) = bG
	if c4 == 0 {
		goto T
	}
	c = aw
	goto a
W:
	au = 1
	if f == ar {
		c = au
		goto a
	}
	if r|base.B2i32(ar != 3) == 0 {
		c = au
		goto a
	}
	av = *(*int32)(unsafe.Add(a, uint32(aq)))
	c3 = base.B2i32(av == F)
	if av == F {
		goto aB
	}
	bF = av
aC:
	*(*int32)(unsafe.Add(a, uint32(aq))) = bF
	if c3 == 0 {
		goto V
	}
	c = au
	goto a
Y:
	bE = G&-4 | f
	goto Z
aB:
	bF = F&-4 | f
	goto aC
az:
	bG = E&-4 | f
	goto aA
ax:
	bH = D&-4 | f
	goto ay
av:
	bI = C&-4 | f
	goto aw
ab:
	aD = 0
	c6 = m.G0
	bL = 16
	s = c6 - bL
	m.G0 = s
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(s))) = base.I64_extend_i32_u(aD)
	c7 = Fn12325(m, 20130276, aD, s, aD)
	a = m.M
	m.G0 = s + bL
	goto m
ac:
	*(*int32)(unsafe.Add(a, _consts[5])) = bK
	goto m
ad:
	bM = bJ
	goto n
ae:
	bN = Fn12373(m)
	a = m.M
	if bN != 0 {
		goto aD
	}
p:
	K = *(*int32)(unsafe.Add(a, uint32(d)))
	switch K & 3 {
	case 0:
		goto b
	case 1:
		goto aE
	default:
	}
	aE = *(*int32)(unsafe.Add(a, uint32(d)))
	c8 = base.B2i32(aE == K)
	if aE == K {
		goto aF
	}
	bO = aE
aG:
	*(*int32)(unsafe.Add(a, uint32(d))) = bO
	if c8 == 0 {
		goto p
	}
	goto b
aD:
	*(*int32)(unsafe.Add(a, _consts[5])) = bN
	goto p
aE:
	bP = Fn12373(m)
	a = m.M
	if bP != 0 {
		goto aH
	}
q:
	L = *(*int32)(unsafe.Add(a, uint32(d)))
	switch L & 3 {
	case 0:
		goto b
	case 1:
		goto aI
	default:
	}
	aF = *(*int32)(unsafe.Add(a, uint32(d)))
	c9 = base.B2i32(aF == L)
	if aF == L {
		goto aJ
	}
	bQ = aF
aK:
	*(*int32)(unsafe.Add(a, uint32(d))) = bQ
	if c9 == 0 {
		goto q
	}
	goto b
aF:
	bO = K & -4
	goto aG
aH:
	*(*int32)(unsafe.Add(a, _consts[5])) = bP
	goto q
aI:
	bR = Fn12373(m)
	a = m.M
	if bR != 0 {
		goto aL
	}
r:
	N = *(*int32)(unsafe.Add(a, uint32(d)))
	switch N & 3 {
	case 0:
		goto b
	case 1:
		goto aM
	default:
	}
	aG = *(*int32)(unsafe.Add(a, uint32(d)))
	da = base.B2i32(aG == N)
	if aG == N {
		goto aN
	}
	bS = aG
aO:
	*(*int32)(unsafe.Add(a, uint32(d))) = bS
	if da == 0 {
		goto r
	}
	goto b
aJ:
	bQ = L & -4
	goto aK
aL:
	*(*int32)(unsafe.Add(a, _consts[5])) = bR
	goto r
aM:
	bT = Fn12373(m)
	a = m.M
	if bT != 0 {
		goto aP
	}
s:
	O = *(*int32)(unsafe.Add(a, uint32(d)))
	switch O & 3 {
	case 0:
		goto b
	case 1:
		aC = bM
		goto aa
	default:
	}
	aH = *(*int32)(unsafe.Add(a, uint32(d)))
	db = base.B2i32(aH == O)
	if aH == O {
		goto aQ
	}
	bU = aH
aR:
	*(*int32)(unsafe.Add(a, uint32(d))) = bU
	if db == 0 {
		goto s
	}
	goto b
aN:
	bS = N & -4
	goto aO
aP:
	*(*int32)(unsafe.Add(a, _consts[5])) = bT
	goto s
aQ:
	bU = O & -4
	goto aR
af:
	bV = J & -4
	goto ag
ai:
	bW = t & 3
	goto aj
ak:
	if aK == 0 {
		n = bX
		R = u
		goto i
	}
	Q = bY
	aL = 1
aS:
	aM = aL + 1
	bZ = *(*int32)(unsafe.Add(a, uint32(Q)))
	if bZ == 0 {
		n = aM
		R = Q
		goto i
	}
	if uint32(aL) < uint32(aK) {
		Q = bZ
		aL = aM
		goto aS
	}
	n = aM
	R = Q
	goto i
al:
	aN = b + 24
	de = int32(*(*uint16)(unsafe.Add(a, uint32(aN))))
	if !(uint32(n) <= uint32(de)) {
		Fn2215(m, 21, 17053793, 0)
		a = m.M
		goto e
	}
	b0 = b + 20
	df = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(R))) = df
	*(*int32)(unsafe.Add(a, uint32(b0))) = u
	dg = int32(*(*uint16)(unsafe.Add(a, uint32(aN))))
	dh = dg - n
	*(*uint16)(unsafe.Add(a, uint32(aN))) = uint16(dh)
	goto e
am:
	*(*int32)(unsafe.Add(a, uint32(b+20))) = 0
	*(*int32)(unsafe.Add(a, uint32(b2))) = b1
	b3 = b + 15
	dj = int32(*(*uint8)(unsafe.Add(a, uint32(b3))))
	dk = dj & 254
	*(*uint8)(unsafe.Add(a, uint32(b3))) = uint8(dk)
	goto o
an:
	dn = *(*int32)(unsafe.Add(a, uint32(ah)))
	v = dn + 3
	aO = int32(uint32(v) >> 2)
	if 19 < uint32(v) {
		goto aT
	}
	b5 = 1
	if 7 < uint32(v) {
		goto aU
	}
	b6 = b5
aV:
	aP = b6
t:
	w = e + aP*12
	ca = w + 712
	cb = *(*int32)(unsafe.Add(a, uint32(w+720)))
	cc = base.B2i32(cb == 32776)
	aQ = b + 14
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(aQ))))
	if cc == cd&1 {
		ch = cd
		goto aW
	}
	do = *(*int32)(unsafe.Add(a, uint32(b+44)))
	ce = do + 176
	dp = *(*int32)(unsafe.Add(a, uint32(b+32)))
	dq = int32(*(*uint16)(unsafe.Add(a, uint32(b+12))))
	cf = dp * dq
	if cb == 32776 {
		goto aX
	}
	cg = 0 - cf
aY:
	dr = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = cg + dr
	ds = int32(*(*uint8)(unsafe.Add(a, uint32(aQ))))
	ch = ds
aW:
	dt = ch&254 | cc
	*(*uint8)(unsafe.Add(a, uint32(aQ))) = uint8(dt)
	ci = 0
	*(*int32)(unsafe.Add(a, uint32(b+52))) = ci
	aR = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b+48))) = aR
	if aR == ci {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(aR+52))) = b
a0:
	*(*int32)(unsafe.Add(a, uint32(ca))) = b
	x = *(*int32)(unsafe.Add(a, uint32(w+720)))
	if 512 < uint32(x) {
		goto f
	}
	cj = x + 3
	du = *(*int32)(unsafe.Add(a, uint32(e+cj&-4+196)))
	if du == b {
		goto f
	}
	i = int32(uint32(cj) >> 2)
	if uint32(x) < 5 {
		A = 0
		goto a1
	}
	if 16 < uint32(x) {
		goto a2
	}
	cn = (i + 1) & 14
a3:
	S = w + 700
a4:
	dv = *(*int32)(unsafe.Add(a, uint32(S+8)))
	y = dv + 3
	z = int32(uint32(y) >> 2)
	if 19 < uint32(y) {
		goto a5
	}
	co = 1
	if 7 < uint32(y) {
		goto a6
	}
	cp = co
a7:
	aS = cp
u:
	if uint32(S) <= uint32(e+712) {
		goto a8
	}
	if cn == aS {
		S = S + -12
		goto a4
	}
a8:
	if uint32(z) < uint32(i) {
		goto a9
	}
	aT = i
ba:
	if uint32(i) < uint32(aT) {
		goto f
	}
	A = aT
a1:
	ct = i - A
	aU = (ct + 1) & 7
	if aU == 0 {
		aW = A
		goto bb
	}
	aV = A<<2 + e + 196
	cu = aU
bc:
	*(*int32)(unsafe.Add(a, uint32(aV))) = b
	cv = cu + -1
	if cv != 0 {
		aV = aV + 4
		cu = cv
		goto bc
	}
	aW = A + aU
bb:
	if uint32(ct) < 7 {
		goto f
	}
	g = e + aW<<2
	cw = i - aW + 1
bd:
	*(*int32)(unsafe.Add(a, uint32(g+224))) = b
	*(*int32)(unsafe.Add(a, uint32(g+220))) = b
	*(*int32)(unsafe.Add(a, uint32(g+216))) = b
	*(*int32)(unsafe.Add(a, uint32(g+212))) = b
	*(*int32)(unsafe.Add(a, uint32(g+208))) = b
	*(*int32)(unsafe.Add(a, uint32(g+204))) = b
	*(*int32)(unsafe.Add(a, uint32(g+200))) = b
	*(*int32)(unsafe.Add(a, uint32(g+196))) = b
	cx = cw + -8
	if cx != 0 {
		g = g + 32
		cw = cx
		goto bd
	}
f:
	cy = e + 164
	dw = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = dw + 1
	dx = *(*int32)(unsafe.Add(a, uint32(ah)))
	if l2 != dx {
		j = b
		goto c
	}
	dy = int32(*(*uint16)(unsafe.Add(a, uint32(b4))))
	dz = int32(*(*uint16)(unsafe.Add(a, uint32(b+12))))
	if uint32(dy) < uint32(dz) {
		cz = base.B2i32(uint32(l2) < 32769)
		goto be
	}
	dA = *(*int32)(unsafe.Add(a, uint32(b+40)))
	cz = base.B2i32(3 < uint32(dA)) & base.B2i32(uint32(l2) < 32769)
be:
	if l3 == 0 {
		j = b
		goto c
	}
	if l1 != e {
		j = b
		goto c
	}
	if cz == 0 {
		j = b
		goto c
	}
	dB = 1
	*(*uint8)(unsafe.Add(a, uint32(l3))) = uint8(dB)
	j = b
	goto c
aT:
	if uint32(v) <= 32771 {
		goto bf
	}
	aP = 73
	goto t
aU:
	b6 = (aO + b5) & 14
	goto aV
bf:
	if uint32(v) < 68 {
		goto bg
	}
	b7 = aO
bh:
	b8 = b7 + -1
	b9 = base.I32_clz(b8)
	aP = int32(uint32(b8)>>(uint(29-b9)%32))&3 - b9<<2 + 121
	goto t
bg:
	b7 = (aO + 3) & 60
	goto bh
aX:
	cg = cf
	goto aY
aZ:
	*(*int32)(unsafe.Add(a, uint32(w+716))) = b
	goto a0
a2:
	if uint32(x) < 65 {
		goto bi
	}
	ck = i
bj:
	cl = ck + -1
	cm = base.I32_clz(cl)
	cn = int32(uint32(cl)>>(uint(29-cm)%32))&3 - cm<<2 + 121
	goto a3
bi:
	ck = (i + 3) & 60
	goto bj
a5:
	if uint32(y) <= 32771 {
		goto bk
	}
	aS = 73
	goto u
a6:
	cp = (z + co) & 14
	goto a7
bk:
	if uint32(y) < 68 {
		goto bl
	}
	cq = z
bm:
	cr = cq + -1
	cs = base.I32_clz(cr)
	aS = int32(uint32(cr)>>(uint(29-cs)%32))&3 - cs<<2 + 121
	goto u
bl:
	cq = (z + 3) & 60
	goto bm
a9:
	aT = z + 1
	goto ba
}
func Fn3416(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var aN, cY, b, H, aO, cZ, aP, al, aQ, c0, aR, c1, aS, c2, c3, c4 int32
	var c5, am, aT, l, aU, c6, c7, aV, c8, aW, aX, aY, I, aZ, S, d int32
	var c9, da, w, a0, T, a1, a2, db, dc, dd, de, an, a3, n, a4, U int32
	var df, a5, o, a6, dg, dh, a7, di, a8, a9, ba, J, bb, h, bc, bd int32
	var dj, dk, x, be, p, bf, bg, ao, dl, dm, dn, do, dp, dq, bh, ap int32
	var bi, bj, aq, dr, y, ds, dt, du, dv, dw, dx, dy, dz, dA, V, bk int32
	var bl, bm, bn, bo, z, ar, bp, W, dB, bq, q, br, dC, dD, bs, dE int32
	var bt, bu, bv, K, bw, r, bx, by, A, as, bz, B, bA, X, dF, bB int32
	var s, bC, dG, dH, bD, dI, bE, bF, bG, L, bH, j, bI, bJ, dJ, dK int32
	var C, bK, Y, bL, bM, dL, dM, dN, dO, e, bN, bO, at, dP, N, bP int32
	var bQ, bR, dQ, au, av, dR, dS, bS, Z, bT, bU, dT, bV, bW, bX, dU int32
	var dV, bY, dW, aw, aa, f, c, ax, ay, dX, t, az, dY, dZ, d0, bZ int32
	var b0, D, d1, b1, b2, d2, b3, d3, b4, b5, d4, b6, b7, b8, d5, O int32
	var b9, ca, cb, ab, ac, aA, d6, d7, ad, ae, d8, d9, cc, k, cd, ce int32
	var cf, cg, ch, aB, ci, ea, cj, eb, E, ec, aC, ed, ee, ef, ck, cl int32
	var eg, aD, aE, aF, eh, u, aG, ei, ej, ek, cm, cn, F, el, co, cp int32
	var em, cq, en, cr, cs, eo, ct, cu, cv, ep, P, cw, cx, cy, af, ag int32
	var ah, Q, eq, er, cz, cA, cB, cC, es, et, cD, eu, aH, ai, cE, cF int32
	var aj, cG, cH, aI, cI, cJ, cK, v, ev, aJ, cL, ew, ex, ey, aK, g int32
	var cM, cN, ak, ez, cO, cP, R, G, eA, cQ, cR, cS, aL, cT, cU, aM int32
	var cV, cW, i int32
	var cX, eB, eC, eD int64
	_, _, _, _, _, _, _, _ = c5, dv, dz, d4, eo, ew, ez, eA
	aN = 0
	cY = m.G0
	b = cY - 16
	m.G0 = b
	H = *(*int32)(unsafe.Add(a, _consts[24]))
	if H == aN {
		goto Z
	}
	aO = *(*int32)(unsafe.Add(a, uint32(H+8)))
	if aO != 0 {
		goto aa
	}
Z:
	cZ = *(*int32)(unsafe.Add(a, _consts[32]))
	Fn4116(m, cZ, 16865825)
	a = m.M
	i = aN
a:
	m.G0 = b + 16
	return i
aa:
	if l4 == 0 {
		goto B
	}
	aP = *(*int32)(unsafe.Add(a, uint32(l4+8)))
	if aP < 1 {
		goto B
	}
	al = l4 + 16
	aQ = aP
ab:
	c0 = *(*int32)(unsafe.Add(a, uint32(al)))
	aR = *(*int32)(unsafe.Add(a, uint32(c0+4)))
	c1 = int32(*(*uint8)(unsafe.Add(a, uint32(aR+87))))
	if c1&16 == 0 {
		goto ac
	}
	aS = aQ + -1
	if aS != 0 {
		al = al + 4
		aQ = aS
		goto ab
	}
B:
	am = 0
	aT = *(*int32)(unsafe.Add(a, uint32(H+56)))
	if aT == am {
		S = am
		goto h
	}
	l = aT
ad:
	aU = int32(*(*int8)(unsafe.Add(a, uint32(l+38))))
	if 2 < aU {
		goto ae
	}
	if aU == 1 {
		goto C
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(l+28)))
	c7 = *(*int32)(unsafe.Add(a, uint32(l)))
	aV = c7 & -2
	c8 = *(*int32)(unsafe.Add(a, uint32(aV+120)))
	if uint32(aV+c8<<1+128) <= uint32(c6) {
		goto C
	}
ae:
	aW = *(*int32)(unsafe.Add(a, uint32(l+4)))
	if aW != 0 {
		l = aW
		goto ad
	}
	S = am
h:
	d = S
af:
	if l2 < 1 {
		goto D
	}
	if d == 0 {
		goto d
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(d+12)))
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	w = da & -2
	a0 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < a0 {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = a0 + 1
ag:
	T = *(*int32)(unsafe.Add(a, uint32(w+80)))
	a1 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < a1 {
		goto E
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = a2
	if a2 != 0 {
		goto E
	}
	Fn2144(m, w)
	a = m.M
E:
	if T == 0 {
		goto i
	}
	db = *(*int32)(unsafe.Add(a, uint32(T+4)))
	dc = int32(*(*uint8)(unsafe.Add(a, uint32(db+87))))
	if dc&16 == 0 {
		goto i
	}
	dd = Fn3174(m, T, 20291508)
	a = m.M
	if dd < 1 {
		goto i
	}
	de = Fn3174(m, T, 20282476)
	a = m.M
	if 0 < de {
		goto D
	}
i:
	if l2 == 1 {
		e = d
		goto j
	}
	if l4 == 0 {
		goto ah
	}
	an = l2
	a3 = d
ai:
	n = a3
F:
	a4 = *(*int32)(unsafe.Add(a, uint32(n+8)))
	if a4 != 0 {
		J = a4
		goto k
	}
	U = 0
	df = *(*int32)(unsafe.Add(a, uint32(n+12)))
	a5 = *(*int32)(unsafe.Add(a, uint32(df+4)))
	if a5 == U {
		h = U
		goto l
	}
	o = a5
aj:
	a6 = int32(*(*int8)(unsafe.Add(a, uint32(o+38))))
	if 2 < a6 {
		goto ak
	}
	if a6 == 1 {
		goto G
	}
	dg = *(*int32)(unsafe.Add(a, uint32(o+28)))
	dh = *(*int32)(unsafe.Add(a, uint32(o)))
	a7 = dh & -2
	di = *(*int32)(unsafe.Add(a, uint32(a7+120)))
	if uint32(a7+di<<1+128) <= uint32(dg) {
		goto G
	}
ak:
	a8 = *(*int32)(unsafe.Add(a, uint32(o+4)))
	if a8 != 0 {
		o = a8
		goto aj
	}
	h = U
l:
	bc = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bc {
		goto H
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bd
	if bd != 0 {
		goto H
	}
	Fn2144(m, n)
	a = m.M
H:
	if h == 0 {
		goto d
	}
	dj = *(*int32)(unsafe.Add(a, uint32(h+12)))
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	x = dk & -2
	be = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < be {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = be + 1
al:
	p = *(*int32)(unsafe.Add(a, uint32(x+80)))
	bf = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bf {
		goto I
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bg
	if bg != 0 {
		goto I
	}
	Fn2144(m, x)
	a = m.M
I:
	if p == 0 {
		goto b
	}
	ao = p + 4
	dl = *(*int32)(unsafe.Add(a, uint32(ao)))
	dm = int32(*(*uint8)(unsafe.Add(a, uint32(dl+87))))
	if dm&16 == 0 {
		goto J
	}
	dn = Fn3174(m, p, 20291508)
	a = m.M
	if dn < 1 {
		goto J
	}
	do = Fn3174(m, p, 20282476)
	a = m.M
	if 0 < do {
		n = h
		goto F
	}
J:
	dp = *(*int32)(unsafe.Add(a, uint32(ao)))
	dq = int32(*(*uint8)(unsafe.Add(a, uint32(dp+87))))
	if dq&16 == 0 {
		goto b
	}
	bh = *(*int32)(unsafe.Add(a, uint32(l4+8)))
	if bh < 1 {
		goto b
	}
	ap = l4 + 16
	bi = ao
	bj = bh
am:
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	dr = m.G0
	y = dr - 32
	m.G0 = y
	ds = *(*int32)(unsafe.Add(a, uint32(p+4)))
	dt = int32(*(*uint8)(unsafe.Add(a, uint32(ds+87))))
	if dt&16 != 0 {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = p
	du = *(*int32)(unsafe.Add(a, _consts[33]))
	dv = Fn4103(m, du, 16974082, y)
	a = m.M
	V = -1
K:
	m.G0 = y + 32
	bk = base.B2i32(V == 1)
	bl = base.B2i32(-1 < V)
	bm = bk | bl&bi
	if bk^bl == 0 {
		goto ao
	}
	bn = bj + -1
	if bn == 0 {
		goto b
	}
	ap = ap + 4
	bi = bm
	bj = bn
	goto am
ac:
	c2 = *(*int32)(unsafe.Add(a, uint32(aR+12)))
	*(*int32)(unsafe.Add(a, uint32(b))) = c2
	c3 = 0
	c4 = *(*int32)(unsafe.Add(a, _consts[33]))
	c5 = Fn4103(m, c4, 17006680, b)
	a = m.M
	i = c3
	goto a
C:
	aX = *(*int32)(unsafe.Add(a, uint32(l+24)))
	if aX != 0 {
		I = aX
		goto ap
	}
	aY = Fn4187(m, l)
	a = m.M
	if aY == 0 {
		goto aq
	}
	I = aY
ap:
	aZ = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aZ {
		S = I
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = aZ + 1
	d = I
	goto af
aq:
	Fn4127(m)
	a = m.M
	S = 0
	goto h
e:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	ax = 20282064
	ay = b + 8
	dX = m.G0
	t = dX - 16
	m.G0 = t
	az = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if az == 20193232 {
		goto m
	}
	dY = *(*int32)(unsafe.Add(a, uint32(az+84)))
	if dY&536870912 != 0 {
		goto m
	}
	dZ = Fn2627(m, az, 20193232)
	a = m.M
	if dZ != 0 {
		goto m
	}
	Fn4147(m, 16960634, 2568)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ay))) = 0
	aA = -1
L:
	m.G0 = t + 16
	if aA < 0 {
		goto n
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if d6 != 0 {
		goto ar
	}
	d7 = 0
	ad = *(*int32)(unsafe.Add(a, _consts[9]))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[34])))
	if ae == d7 {
		goto as
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[34]))) = d8
	d9 = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[35]))) = d9 + -1
	Fn2197(m, ae)
	a = m.M
	k = ae
at:
	cd = 0
	ce = *(*int32)(unsafe.Add(a, _consts[9]))
	cf = *(*int32)(unsafe.Add(a, uint32(ce+3836)))
	cg = cf + 4
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	aB = k + -8
	*(*int32)(unsafe.Add(a, uint32(ch))) = aB
	ci = k + -4
	ea = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = ch | ea&3
	*(*int32)(unsafe.Add(a, uint32(k+28))) = cd
	*(*int32)(unsafe.Add(a, uint32(k+24))) = 20193444
	*(*int64)(unsafe.Add(a, uint32(k+16))) = 0
	*(*int32)(unsafe.Add(a, uint32(k+8))) = cd
	cj = ce + 3824
	eb = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = eb + 1
	*(*int32)(unsafe.Add(a, uint32(aB))) = cf
	*(*int32)(unsafe.Add(a, uint32(cg))) = aB
	E = k
au:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = E
	if E == 0 {
		goto f
	}
	ec = 20282064
	aC = *(*int32)(unsafe.Add(a, uint32(c+4)))
	ed = int32(*(*uint8)(unsafe.Add(a, uint32(aC+87))))
	if ed&32 != 0 {
		goto av
	}
	if aC == 20193232 {
		goto aw
	}
	ee = Fn2627(m, aC, 20193232)
	a = m.M
	if ee == 0 {
		goto ax
	}
aw:
	ef = *(*int32)(unsafe.Add(a, _consts[33]))
	Fn4116(m, ef, 16792923)
	a = m.M
	aD = -1
M:
	if aD < 0 {
		goto n
	}
ar:
	aE = 20280032
	aF = b + 12
	eh = m.G0
	u = eh - 16
	m.G0 = u
	aG = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if aG == 20193232 {
		goto o
	}
	ei = *(*int32)(unsafe.Add(a, uint32(aG+84)))
	if ei&536870912 != 0 {
		goto o
	}
	ej = Fn2627(m, aG, 20193232)
	a = m.M
	if ej != 0 {
		goto o
	}
	Fn4147(m, 16960634, 2568)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aF))) = 0
	ah = -1
N:
	m.G0 = u + 16
	if ah < 0 {
		goto n
	}
	if ah == 0 {
		goto p
	}
	Q = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if Q == 20198636 {
		goto q
	}
	eq = *(*int32)(unsafe.Add(a, uint32(Q+4)))
	er = int32(*(*uint8)(unsafe.Add(a, uint32(eq+87))))
	if er&16 != 0 {
		goto q
	}
	cz = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < cz {
		goto p
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = cA
	if cA != 0 {
		goto p
	}
	Fn2144(m, Q)
	a = m.M
p:
	cB = 16998288
	cC = Fn12685(m, cB)
	a = m.M
	if -1 < cC {
		goto ay
	}
	es = 0
	et = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4116(m, et, 16900328)
	a = m.M
	aH = es
az:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aH
	if aH != 0 {
		goto q
	}
n:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if ai == 0 {
		goto f
	}
	cE = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < cE {
		goto f
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = cF
	if cF != 0 {
		goto f
	}
	Fn2144(m, ai)
	a = m.M
f:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if aj == 0 {
		goto r
	}
	cG = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < cG {
		goto r
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = cH
	if cH != 0 {
		goto r
	}
	Fn2144(m, aj)
	a = m.M
r:
	aI = 0
	cI = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cI {
		i = aI
		goto a
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cJ
	if cJ != 0 {
		i = aI
		goto a
	}
	Fn2144(m, f)
	a = m.M
	i = aI
	goto a
d:
	dT = *(*int32)(unsafe.Add(a, uint32(aO+3840)))
	bV = 0
	bW = 16997209
	bX = Fn12685(m, bW)
	a = m.M
	if -1 < bX {
		goto aA
	}
	dU = 0
	dV = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4116(m, dV, 16900328)
	a = m.M
	aw = dU
aB:
	if aw == 0 {
		i = bV
		goto a
	}
	aa = bV
	f = aw
	c = dT
	goto e
j:
	bN = 12
	bO = *(*int32)(unsafe.Add(a, uint32(e+bN)))
	at = *(*int32)(unsafe.Add(a, uint32(bO+bN)))
	dP = *(*int32)(unsafe.Add(a, uint32(bO)))
	N = *(*int32)(unsafe.Add(a, uint32(dP&-2+80)))
	bP = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bP {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = bP + 1
aC:
	bQ = e + 20
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if bR != -1 {
		av = bR
		goto O
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(e+12)))
	au = Fn4190(m, dQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bQ))) = au
	if -1 < au {
		av = au
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(e+20))) = 0
	Z = -1
aD:
	bT = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bT {
		aa = Z
		f = N
		c = at
		goto e
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bU
	if bU != 0 {
		aa = Z
		f = N
		c = at
		goto e
	}
	Fn2144(m, e)
	a = m.M
	aa = Z
	f = N
	c = at
	goto e
ah:
	as = l2
	bz = d
aE:
	B = bz
aF:
	bA = *(*int32)(unsafe.Add(a, uint32(B+8)))
	if bA != 0 {
		L = bA
		goto s
	}
	X = 0
	dF = *(*int32)(unsafe.Add(a, uint32(B+12)))
	bB = *(*int32)(unsafe.Add(a, uint32(dF+4)))
	if bB == X {
		j = X
		goto t
	}
	s = bB
aG:
	bC = int32(*(*int8)(unsafe.Add(a, uint32(s+38))))
	if 2 < bC {
		goto aH
	}
	if bC == 1 {
		goto P
	}
	dG = *(*int32)(unsafe.Add(a, uint32(s+28)))
	dH = *(*int32)(unsafe.Add(a, uint32(s)))
	bD = dH & -2
	dI = *(*int32)(unsafe.Add(a, uint32(bD+120)))
	if uint32(bD+dI<<1+128) <= uint32(dG) {
		goto P
	}
aH:
	bE = *(*int32)(unsafe.Add(a, uint32(s+4)))
	if bE != 0 {
		s = bE
		goto aG
	}
	j = X
t:
	bI = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bI {
		goto Q
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bJ
	if bJ != 0 {
		goto Q
	}
	Fn2144(m, B)
	a = m.M
Q:
	if j == 0 {
		goto d
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(j+12)))
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	C = dK & -2
	bK = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bK {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = bK + 1
aI:
	Y = *(*int32)(unsafe.Add(a, uint32(C+80)))
	bL = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bL {
		goto R
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bM
	if bM != 0 {
		goto R
	}
	Fn2144(m, C)
	a = m.M
R:
	if Y == 0 {
		goto u
	}
	dL = *(*int32)(unsafe.Add(a, uint32(Y+4)))
	dM = int32(*(*uint8)(unsafe.Add(a, uint32(dL+87))))
	if dM&16 == 0 {
		goto u
	}
	dN = Fn3174(m, Y, 20291508)
	a = m.M
	if dN < 1 {
		goto u
	}
	dO = Fn3174(m, Y, 20282476)
	a = m.M
	if 0 < dO {
		B = j
		goto aF
	}
u:
	if 2 < as {
		as = as + -1
		bz = j
		goto aE
	}
	e = j
	goto j
c:
	if A != 0 {
		e = A
		goto j
	}
	goto d
D:
	bo = l2 + -1
	if bo < 1 {
		A = d
		goto c
	}
	if d == 0 {
		A = d
		goto c
	}
	z = d
	ar = bo
aJ:
	bp = *(*int32)(unsafe.Add(a, uint32(z+8)))
	if bp != 0 {
		K = bp
		goto v
	}
	W = 0
	dB = *(*int32)(unsafe.Add(a, uint32(z+12)))
	bq = *(*int32)(unsafe.Add(a, uint32(dB+4)))
	if bq == W {
		r = W
		goto w
	}
	q = bq
aK:
	br = int32(*(*int8)(unsafe.Add(a, uint32(q+38))))
	if 2 < br {
		goto aL
	}
	if br == 1 {
		goto S
	}
	dC = *(*int32)(unsafe.Add(a, uint32(q+28)))
	dD = *(*int32)(unsafe.Add(a, uint32(q)))
	bs = dD & -2
	dE = *(*int32)(unsafe.Add(a, uint32(bs+120)))
	if uint32(bs+dE<<1+128) <= uint32(dC) {
		goto S
	}
aL:
	bt = *(*int32)(unsafe.Add(a, uint32(q+4)))
	if bt != 0 {
		q = bt
		goto aK
	}
	r = W
w:
	bx = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bx {
		goto T
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = by
	if by != 0 {
		goto T
	}
	Fn2144(m, z)
	a = m.M
T:
	if ar < 2 {
		A = r
		goto c
	}
	if r != 0 {
		z = r
		ar = ar + -1
		goto aJ
	}
	A = r
	goto c
aM:
	if 2 < an {
		an = an + -1
		a3 = h
		goto ai
	}
	A = h
	goto c
k:
	bb = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bb {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = bb + 1
aN:
	h = J
	goto l
G:
	a9 = *(*int32)(unsafe.Add(a, uint32(o+24)))
	if a9 != 0 {
		J = a9
		goto k
	}
	ba = Fn4187(m, o)
	a = m.M
	if ba == 0 {
		h = U
		goto l
	}
	J = ba
	goto k
b:
	goto aM
ao:
	if bm != 0 {
		n = h
		goto F
	}
	goto b
an:
	dw = *(*int32)(unsafe.Add(a, uint32(aq+4)))
	dx = int32(*(*uint8)(unsafe.Add(a, uint32(dw+87))))
	if dx&16 == 0 {
		*(*int32)(unsafe.Add(a, uint32(y)+16)) = aq
		dy = *(*int32)(unsafe.Add(a, _consts[33]))
		dz = Fn4103(m, dy, 16974082, y+16)
		a = m.M
		V = -1
		goto K
	}
	dA = Fn3161(m, p, aq, 0, 2147483647, -1)
	a = m.M
	V = dA
	goto K
v:
	bw = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bw {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = bw + 1
aO:
	r = K
	goto w
S:
	bu = *(*int32)(unsafe.Add(a, uint32(q+24)))
	if bu != 0 {
		K = bu
		goto v
	}
	bv = Fn4187(m, q)
	a = m.M
	if bv == 0 {
		r = W
		goto w
	}
	K = bv
	goto v
s:
	bH = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bH {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = bH + 1
aP:
	j = L
	goto t
P:
	bF = *(*int32)(unsafe.Add(a, uint32(s+24)))
	if bF != 0 {
		L = bF
		goto s
	}
	bG = Fn4187(m, s)
	a = m.M
	if bG == 0 {
		j = X
		goto t
	}
	L = bG
	goto s
O:
	if 0 < av {
		bS = av
		goto aQ
	}
	dR = *(*int32)(unsafe.Add(a, uint32(e+12)))
	dS = Fn4190(m, dR)
	a = m.M
	bS = dS
aQ:
	Z = bS
	goto aD
aA:
	bY = 0
	dW = Fn3050(m, bW, bX, 1, bY, bY)
	a = m.M
	aw = dW
	goto aB
q:
	cK = H + 8
	v = *(*int32)(unsafe.Add(a, uint32(cK)))
	cX = Fn5114(m)
	a = m.M
	eB = *(*int64)(unsafe.Add(a, uint32(v)+uint32(_consts[36])))
	if cX != eB {
		goto aR
	}
	ev = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[37]))) = ev + 1
aS:
	ex = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ey = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aK = Fn3420(m, H, l1, l0, f, aa, ex, ey, 0, l3)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(cK)))
	cM = g + 5576
	eC = Fn5114(m)
	a = m.M
	eD = *(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[36])))
	if eC != eD {
		goto g
	}
	cN = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[37])))
	if cN == 0 {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[37]))) = cN + -1
g:
	cR = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cR {
		goto U
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cS
	if cS != 0 {
		goto U
	}
	Fn2144(m, f)
	a = m.M
U:
	aL = *(*int32)(unsafe.Add(a, uint32(b)+8))
	cT = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < cT {
		goto V
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = cU
	if cU != 0 {
		goto V
	}
	Fn2144(m, aL)
	a = m.M
V:
	aM = *(*int32)(unsafe.Add(a, uint32(b)+12))
	cV = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < cV {
		i = aK
		goto a
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = cW
	if cW != 0 {
		i = aK
		goto a
	}
	Fn2144(m, aM)
	a = m.M
	i = aK
	goto a
m:
	d0 = *(*int32)(unsafe.Add(a, _consts[38]))
	if d0 != 20225472 {
		goto aU
	}
	bZ = *(*int32)(unsafe.Add(a, _consts[39]))
	if bZ != -1 {
		b8 = bZ
		goto W
	}
aU:
	b0 = Fn2165(m, ax)
	a = m.M
	if b0 != -1 {
		b8 = b0
		goto W
	}
	D = Fn4125(m)
	a = m.M
	d1 = *(*int32)(unsafe.Add(a, uint32(D+4)))
	b1 = *(*int32)(unsafe.Add(a, _consts[33]))
	if d1 == b1 {
		goto aV
	}
	Fn4105(m, D)
	a = m.M
x:
	*(*int32)(unsafe.Add(a, uint32(ay))) = 0
	aA = -1
	goto L
W:
	d5 = Fn1781(m, c, ax, b8, t+12)
	a = m.M
	if d5 != -3 {
		goto aW
	}
	ab = 0
	ac = -1
y:
	*(*int32)(unsafe.Add(a, uint32(ay))) = ab
	aA = ac
	goto L
aV:
	b2 = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if b2 != 20193232 {
		goto aX
	}
	b4 = 17036955
	b5 = b1
aY:
	*(*int32)(unsafe.Add(a, uint32(t))) = ax
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = D
	d4 = Fn4103(m, b5, b4, t)
	a = m.M
	b6 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < b6 {
		goto x
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = b7
	if b7 != 0 {
		goto x
	}
	Fn2144(m, D)
	a = m.M
	goto x
aX:
	d2 = Fn2627(m, b2, 20193232)
	a = m.M
	if d2 != 0 {
		goto aZ
	}
	b3 = 17036996
a0:
	d3 = *(*int32)(unsafe.Add(a, _consts[33]))
	b4 = b3
	b5 = d3
	goto aY
aZ:
	b3 = 17036955
	goto a0
aW:
	O = *(*int32)(unsafe.Add(a, uint32(t)+12))
	if O == 0 {
		b9 = 0
		ab = b9
		ac = b9
		goto y
	}
	ca = 1
	cb = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < cb {
		ab = O
		ac = ca
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = cb + 1
	ab = O
	ac = ca
	goto y
as:
	cc = Fn4220(m, 20190240)
	a = m.M
	if cc != 0 {
		k = cc
		goto at
	}
	Fn1777(m, 20193444)
	a = m.M
	E = 0
	goto au
av:
	ck = *(*int32)(unsafe.Add(a, _consts[40]))
	if 1073741823 < ck {
		goto a1
	}
	*(*int32)(unsafe.Add(a, _consts[40])) = ck + 1
a1:
	cl = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < cl {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = cl + 1
a2:
	eg = Fn1792(m, c, ec, E)
	a = m.M
	aD = eg
	goto M
ax:
	Fn4147(m, 16960634, 2799)
	a = m.M
	aD = -1
	goto M
o:
	ek = *(*int32)(unsafe.Add(a, _consts[41]))
	if ek != 20225472 {
		goto a3
	}
	cm = *(*int32)(unsafe.Add(a, _consts[42]))
	if cm != -1 {
		cv = cm
		goto X
	}
a3:
	cn = Fn2165(m, aE)
	a = m.M
	if cn != -1 {
		cv = cn
		goto X
	}
	F = Fn4125(m)
	a = m.M
	el = *(*int32)(unsafe.Add(a, uint32(F+4)))
	co = *(*int32)(unsafe.Add(a, _consts[33]))
	if el == co {
		goto a4
	}
	Fn4105(m, F)
	a = m.M
z:
	*(*int32)(unsafe.Add(a, uint32(aF))) = 0
	ah = -1
	goto N
X:
	ep = Fn1781(m, c, aE, cv, u+12)
	a = m.M
	if ep != -3 {
		goto a5
	}
	af = 0
	ag = -1
A:
	*(*int32)(unsafe.Add(a, uint32(aF))) = af
	ah = ag
	goto N
a4:
	cp = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if cp != 20193232 {
		goto a6
	}
	cr = 17036955
	cs = co
a7:
	*(*int32)(unsafe.Add(a, uint32(u))) = aE
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = F
	eo = Fn4103(m, cs, cr, u)
	a = m.M
	ct = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ct {
		goto z
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = cu
	if cu != 0 {
		goto z
	}
	Fn2144(m, F)
	a = m.M
	goto z
a6:
	em = Fn2627(m, cp, 20193232)
	a = m.M
	if em != 0 {
		goto a8
	}
	cq = 17036996
a9:
	en = *(*int32)(unsafe.Add(a, _consts[33]))
	cr = cq
	cs = en
	goto a7
a8:
	cq = 17036955
	goto a9
a5:
	P = *(*int32)(unsafe.Add(a, uint32(u)+12))
	if P == 0 {
		cw = 0
		af = cw
		ag = cw
		goto A
	}
	cx = 1
	cy = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < cy {
		af = P
		ag = cx
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = cy + 1
	af = P
	ag = cx
	goto A
ay:
	cD = 0
	eu = Fn3050(m, cB, cC, 1, cD, cD)
	a = m.M
	aH = eu
	goto az
aR:
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(v)+uint32(_consts[43]))))
	if aJ != 0 {
		goto ba
	}
	cL = 1
bb:
	*(*uint8)(unsafe.Add(a, uint32(v)+uint32(_consts[43]))) = uint8(cL)
	if aJ == 0 {
		goto bc
	}
	ew = Fn4595(m, v+5576, -1, 1)
	a = m.M
bc:
	*(*int64)(unsafe.Add(a, uint32(v)+uint32(_consts[36]))) = cX
	goto aS
ba:
	cL = aJ
	goto bb
aT:
	*(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[36]))) = 0
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[43]))))
	ez = base.B2i32(ak == 1)
	if ak == 1 {
		goto bd
	}
	cO = ak
be:
	*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[43]))) = uint8(cO)
	if ak == 1 {
		goto g
	}
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[43]))))
	if cP&1 == 0 {
		goto Y
	}
	R = cP
bf:
	if R&2 == 0 {
		goto bg
	}
	Fn4674(m, cM, 1904, cM)
	a = m.M
	goto g
bd:
	cO = 0
	goto be
Y:
	Fn4734(m, 16895877, 16953874)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bh:
	goto Y
bg:
	G = int32(*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[43]))))
	eA = base.B2i32(G == R&255)
	if G == R&255 {
		goto bi
	}
	cQ = G
bj:
	*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[43]))) = uint8(cQ)
	if G == R&255 {
		goto g
	}
	if G&1 != 0 {
		R = G
		goto bf
	}
	goto bh
bi:
	cQ = 0
	goto bj
}
func Fn3558(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var cu, b, p, aG, cv, cw, ag, aH, H, cx, y, ah, cy, cz, cA, cB int32
	var aI, aJ, z, cC, aK, cD, aL, ai, aM, aN, cE, q, aO, aP, cF, aj int32
	var I, ak, cG, aQ, aR, S, aS, aT, A, aU, aV, T, cH, cI, j, J int32
	var U, al, e, aW, cJ, aX, aY, aZ, a0, a1, a2, a3, am, a4, cK, a5 int32
	var cL, V, c, a6, an, ao, n, cM, ap, a7, cN, cO, a8, W, aq, a9 int32
	var ba, cP, ar, cQ, as, at, cR, r, cS, bb, cT, bc, cU, cV, au, cW int32
	var cX, cY, cZ, c0, bd, K, c1, be, X, c2, c3, av, c4, c5, c6, c7 int32
	var l, L, aw, c8, c9, da, db, ax, bf, dc, dd, de, bg, bh, bi, df int32
	var dg, dh, N, B, Y, bj, bk, bl, bm, O, h, Z, k, bn, bo, bp int32
	var bq, ay, br, di, bs, dj, d, az, bt, bu, aA, dk, i, dl, s, aB int32
	var dm, dn, do, bv, bw, aa, C, dp, bx, by, dq, bz, dr, bA, bB, ds int32
	var bC, bD, bE, dt, du, o, bF, dv, bG, dw, bH, dx, dy, bI, bJ, bK int32
	var ab, ac, dz, dA, bL, t, bM, bN, bO, bP, aC, bQ, dB, bR, dC, D int32
	var bS, bT, bU, dD, dE, bV, bW, dF, dG, bX, dH, dI, dJ, dK, dL, bY int32
	var bZ, b0, b1, aD, b2, dM, b3, dN, dO, ad, u, b4, aE, P, b5, dP int32
	var dQ, b6, b7, b8, b9, ca, cb, aF, cc, cd, E, F, dR, dS, ce, cf int32
	var cg, ch, dT, v, ci, cj, ck, cl, ae, cm, cn, w, x, Q, R, co int32
	var cp, af, f, g, cq, cr, cs, ct, G int32
	_, _, _, _, _, _, _, _ = cD, cY, c7, ds, dt, dy, dQ, dT
	cu = m.G0
	b = cu - 112
	m.G0 = b
	p = *(*int32)(unsafe.Add(a, _consts[9]))
	aG = p + 41388
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(p)+uint32(_consts[44]))))
	if cv == 4 {
		goto N
	}
	cw = Fn4604(m, aG, 1588, aG)
	a = m.M
	if cw < 0 {
		goto n
	}
N:
	ag = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[45])))
	aH = 4
	H = *(*int32)(unsafe.Add(a, uint32(l0+aH)))
	cx = m.G0
	y = cx - 16
	m.G0 = y
	ah = *(*int32)(unsafe.Add(a, uint32(ag+aH)))
	if ah == 20213584 {
		goto i
	}
	if ah == 20214160 {
		goto i
	}
	cy = Fn2627(m, ah, 20213584)
	a = m.M
	if cy != 0 {
		goto i
	}
	cz = *(*int32)(unsafe.Add(a, uint32(ag+4)))
	cA = Fn2627(m, cz, 20214160)
	a = m.M
	if cA != 0 {
		goto i
	}
	Fn4147(m, 16960608, 3069)
	a = m.M
	q = -1
e:
	m.G0 = y + 16
	switch q + 1 {
	case 0:
		G = q
		goto f
	default:
	case 2:
		goto O
	}
P:
	cH = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	cI = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[46])))
	j = Fn2167(m, cH, cI)
	a = m.M
	if j == 0 {
		goto n
	}
	J = -1
	U = Fn565(m, j)
	a = m.M
	if U != J {
		goto Q
	}
	f = J
	g = 0
a:
	cq = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cq {
		goto y
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cr
	if cr != 0 {
		goto y
	}
	Fn2144(m, j)
	a = m.M
y:
	if g == 0 {
		G = f
		goto f
	}
	cs = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cs {
		G = f
		goto f
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ct
	if ct != 0 {
		G = f
		goto f
	}
	Fn2144(m, g)
	a = m.M
	G = f
f:
	m.G0 = b + 112
	return G
n:
	G = -1
	goto f
O:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = l0
	aO = *(*int32)(unsafe.Add(a, _consts[47]))
	aP = b + 80
	cF = m.G0
	aj = cF - 16
	m.G0 = aj
	*(*int32)(unsafe.Add(a, uint32(aj)+12)) = aP
	I = Fn3064(m, 17002692, aP)
	a = m.M
	if I != 0 {
		goto R
	}
	T = -1
o:
	m.G0 = aj + 16
	if T < 0 {
		goto n
	}
	goto P
i:
	cB = *(*int32)(unsafe.Add(a, uint32(H+4)))
	if cB != 20225472 {
		goto S
	}
	aI = *(*int32)(unsafe.Add(a, uint32(H+12)))
	if aI != -1 {
		aN = aI
		goto z
	}
S:
	aJ = Fn2165(m, H)
	a = m.M
	if aJ != -1 {
		aN = aJ
		goto z
	}
	z = Fn4125(m)
	a = m.M
	cC = *(*int32)(unsafe.Add(a, uint32(z+4)))
	aK = *(*int32)(unsafe.Add(a, _consts[33]))
	if cC == aK {
		goto T
	}
	Fn4105(m, z)
	a = m.M
	q = -1
	goto e
z:
	cE = Fn2442(m, ag, H, aN, y+12)
	a = m.M
	q = cE
	goto e
T:
	*(*int32)(unsafe.Add(a, uint32(y))) = H
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = z
	cD = Fn4103(m, aK, 17037031, y)
	a = m.M
	aL = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aL {
		q = -1
		goto e
	}
	ai = -1
	aM = aL + ai
	*(*int32)(unsafe.Add(a, uint32(z))) = aM
	if aM != 0 {
		q = ai
		goto e
	}
	Fn2144(m, z)
	a = m.M
	q = ai
	goto e
R:
	ak = 0
	cG = *(*int32)(unsafe.Add(a, _consts[48]))
	if aO != 0 {
		goto U
	}
	aQ = cG
V:
	aR = 0
	S = Fn3416(m, I, aQ, 1, aR, aR)
	a = m.M
	if S != 0 {
		goto W
	}
	A = -1
p:
	aU = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aU {
		T = A
		goto o
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = aV
	if aV != 0 {
		T = A
		goto o
	}
	Fn2144(m, I)
	a = m.M
	T = A
	goto o
W:
	aS = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < aS {
		A = ak
		goto p
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = aT
	if aT != 0 {
		A = ak
		goto p
	}
	Fn2144(m, S)
	a = m.M
	A = ak
	goto p
U:
	aQ = aO
	goto V
Q:
	al = 0
	e = Fn2624(m, 20213584, al)
	a = m.M
	if e == al {
		V = al
		goto j
	}
	aW = 0
	*(*int32)(unsafe.Add(a, uint32(e+96))) = aW
	*(*int64)(unsafe.Add(a, uint32(e+24))) = 4294967295
	*(*int32)(unsafe.Add(a, uint32(e+20))) = e + 32
	*(*int32)(unsafe.Add(a, uint32(e+16))) = 7
	*(*int64)(unsafe.Add(a, uint32(e+8))) = 0
	if j == aW {
		goto A
	}
	cJ = Fn2452(m, e, j)
	a = m.M
	if cJ == 0 {
		goto A
	}
	aX = 0
	aY = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aY {
		V = aX
		goto j
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aZ
	if aZ != 0 {
		V = aX
		goto j
	}
	Fn2144(m, e)
	a = m.M
	c = 0
X:
	if c == 0 {
		f = J
		g = 0
		goto a
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if U < a6 {
		goto Y
	}
	an = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = an
	if a6 < 1 {
		as = an
		goto B
	}
	ao = 0
Z:
	n = Fn506(m, j, ao)
	a = m.M
	if n != 0 {
		goto aa
	}
	f = -1
	g = c
	goto a
j:
	c = V
	goto X
A:
	a0 = *(*int32)(unsafe.Add(a, _consts[9]))
	a1 = *(*int32)(unsafe.Add(a, uint32(a0+3836)))
	a2 = a1 + 4
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	am = e + -8
	*(*int32)(unsafe.Add(a, uint32(a3))) = am
	a4 = e + -4
	cK = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a3 | cK&3
	a5 = a0 + 3824
	cL = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = cL + 1
	*(*int32)(unsafe.Add(a, uint32(am))) = a1
	*(*int32)(unsafe.Add(a, uint32(a2))) = am
	V = e
	goto j
k:
	f = af
	g = c
	goto a
q:
	co = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < co {
		af = Q
		goto k
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = cp
	if cp != 0 {
		af = Q
		goto k
	}
	Fn2144(m, R)
	a = m.M
	af = Q
	goto k
c:
	if x == 0 {
		af = w
		goto k
	}
	Q = w
	R = x
	goto q
l:
	if v == 0 {
		goto r
	}
	ci = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ci {
		goto r
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cj
	if cj != 0 {
		goto r
	}
	Fn2144(m, v)
	a = m.M
r:
	if h == 0 {
		goto s
	}
	ck = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ck {
		goto s
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cl
	if cl != 0 {
		goto s
	}
	Fn2144(m, h)
	a = m.M
s:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if ae == 0 {
		goto t
	}
	cm = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cm {
		goto t
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = cn
	if cn != 0 {
		goto t
	}
	Fn2144(m, ae)
	a = m.M
t:
	w = bf
	x = l
	goto c
b:
	v = d
	goto l
Y:
	dR = *(*int32)(unsafe.Add(a, _consts[33]))
	dS = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	ce = *(*int32)(unsafe.Add(a, uint32(dS+12)))
	cf = Fn12692(m, ce, 46)
	a = m.M
	if cf != 0 {
		goto ab
	}
	cg = ce
ac:
	*(*int32)(unsafe.Add(a, uint32(b))) = cg
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = U
	if U == 1 {
		goto ad
	}
	ch = 16859381
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ch
	dT = Fn4103(m, dR, 16856500, b)
	a = m.M
	f = J
	g = c
	goto a
B:
	if l2 == 0 {
		l = an
		L = as
		goto u
	}
	at = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = at
	cR = Fn1785(m, l2, b+108, b+104, b+100, at)
	a = m.M
	if cR == 0 {
		l = at
		L = as
		goto u
	}
	r = 0
af:
	cS = *(*int32)(unsafe.Add(a, uint32(b)+104))
	bb = Fn577(m, j, cS)
	a = m.M
	switch bb + 1 {
	case 0:
		w = bb
		x = r
		goto c
	default:
	case 2:
		goto ag
	}
	if r != 0 {
		K = r
		goto ah
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	c0 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[49])))
	bd = Fn2167(m, cZ, c0)
	a = m.M
	if bd == 0 {
		f = J
		g = c
		goto a
	}
	K = bd
ah:
	c1 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	be = Fn577(m, K, c1)
	a = m.M
	switch be + 1 {
	case 0:
		Q = be
		R = K
		goto q
	case 1:
		goto ai
	default:
		X = K
	}
aj:
	c2 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	c3 = *(*int32)(unsafe.Add(a, uint32(b)+100))
	av = Fn2171(m, l0, c2, c3)
	a = m.M
	if av < 0 {
		E = X
		F = av
		goto d
	}
	c4 = Fn1785(m, l2, b+108, b+104, b+100, 0)
	a = m.M
	if c4 == 0 {
		l = X
		L = av
		goto u
	}
	r = X
	goto af
ak:
	as = ap
	goto B
aa:
	cM = *(*int32)(unsafe.Add(a, uint32(l1+16+ao<<2)))
	ap = Fn2171(m, l0, n, cM)
	a = m.M
	a7 = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if a7 == 20213584 {
		goto C
	}
	cN = Fn2627(m, a7, 20213584)
	a = m.M
	if cN != 0 {
		goto C
	}
	Fn4147(m, 16960608, 3086)
	a = m.M
	a8 = -1
al:
	W = *(*int32)(unsafe.Add(a, uint32(n)))
	if -1 < a8 {
		goto am
	}
	if W <= 1073741823 {
		goto an
	}
	f = -1
	g = c
	goto a
C:
	cO = Fn2468(m, c, n)
	a = m.M
	a8 = cO
	goto al
am:
	if 1073741823 < W {
		goto D
	}
	ba = W + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ba
	if ba != 0 {
		goto D
	}
	Fn2144(m, n)
	a = m.M
D:
	if 0 <= ap {
		goto ao
	}
	f = ap
	g = c
	goto a
an:
	aq = -1
	a9 = W + aq
	*(*int32)(unsafe.Add(a, uint32(n))) = a9
	if a9 != 0 {
		f = aq
		g = c
		goto a
	}
	Fn2144(m, n)
	a = m.M
	f = aq
	g = c
	goto a
ao:
	cP = *(*int32)(unsafe.Add(a, uint32(b)+108))
	ar = cP + 1
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ar
	cQ = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if ar < cQ {
		ao = ar
		goto Z
	}
	goto ak
d:
	w = F
	x = E
	goto c
u:
	aw = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if aw == 20213584 {
		goto m
	}
	if aw == 20214160 {
		goto m
	}
	c8 = Fn2627(m, aw, 20213584)
	a = m.M
	if c8 != 0 {
		goto m
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(c+4)))
	da = Fn2627(m, c9, 20214160)
	a = m.M
	if da != 0 {
		goto m
	}
	Fn4147(m, 16960608, 3042)
	a = m.M
	ax = -1
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 0
	if ax < 1 {
		E = l
		F = L
		goto d
	}
	bf = -1
	dc = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	dd = Fn2158(m, dc, 20282620, b+96)
	a = m.M
	if dd < 0 {
		w = bf
		x = l
		goto c
	}
	de = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if de == 0 {
		E = l
		F = L
		goto d
	}
	if c != 0 {
		goto aq
	}
	bg = 0
	bh = *(*int32)(unsafe.Add(a, _consts[24]))
	bi = *(*int32)(unsafe.Add(a, uint32(bh+88)))
	if bi == bg {
		goto ar
	}
	df = *(*int32)(unsafe.Add(a, uint32(bi+4)))
	if df != 0 {
		O = bg
		goto g
	}
ar:
	dg = 0
	dh = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4115(m, bh, dh, 16920368)
	a = m.M
	h = dg
E:
	if h != 0 {
		goto as
	}
	v = 0
	goto l
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l0
	c5 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = c5
	c6 = *(*int32)(unsafe.Add(a, _consts[33]))
	c7 = Fn4103(m, c6, 16981369, b+48)
	a = m.M
	Q = -1
	R = K
	goto q
ag:
	cT = *(*int32)(unsafe.Add(a, uint32(b)+104))
	bc = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if bc == 20213584 {
		goto F
	}
	cU = Fn2627(m, bc, 20213584)
	a = m.M
	if cU != 0 {
		goto F
	}
	Fn4147(m, 16960608, 3086)
	a = m.M
	au = -1
at:
	switch au + 1 {
	case 0:
		w = au
		x = r
		goto c
	case 1:
	default:
		X = r
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l0
	cW = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cW
	cX = *(*int32)(unsafe.Add(a, _consts[33]))
	cY = Fn4103(m, cX, 16981330, b+64)
	a = m.M
	w = -1
	x = r
	goto c
F:
	cV = Fn2468(m, c, cT)
	a = m.M
	au = cV
	goto at
m:
	db = *(*int32)(unsafe.Add(a, uint32(c+12)))
	ax = db
	goto ap
as:
	Z = 0
	k = Fn2624(m, 20213584, Z)
	a = m.M
	if k == Z {
		d = Z
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(k+96))) = 0
	*(*int64)(unsafe.Add(a, uint32(k+24))) = 4294967295
	*(*int32)(unsafe.Add(a, uint32(k+20))) = k + 32
	*(*int32)(unsafe.Add(a, uint32(k+16))) = 7
	*(*int64)(unsafe.Add(a, uint32(k+8))) = 0
	bn = *(*int32)(unsafe.Add(a, _consts[9]))
	bo = *(*int32)(unsafe.Add(a, uint32(bn+3836)))
	bp = bo + 4
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	ay = k + -8
	*(*int32)(unsafe.Add(a, uint32(bq))) = ay
	br = k + -4
	di = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bq | di&3
	bs = bn + 3824
	dj = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = dj + 1
	*(*int32)(unsafe.Add(a, uint32(ay))) = bo
	*(*int32)(unsafe.Add(a, uint32(bp))) = ay
	d = k
au:
	if d == 0 {
		v = Z
		goto l
	}
	az = 0
	bt = ax
	bu = L
av:
	aA = *(*int32)(unsafe.Add(a, uint32(b)+96))
	dk = *(*int32)(unsafe.Add(a, uint32(h+12)))
	i = *(*int32)(unsafe.Add(a, uint32(dk+az)))
	dl = m.G0
	s = dl - 16
	m.G0 = s
	aB = *(*int32)(unsafe.Add(a, uint32(aA+4)))
	if aB == 20193232 {
		goto v
	}
	dm = *(*int32)(unsafe.Add(a, uint32(aB+84)))
	if dm&536870912 != 0 {
		goto v
	}
	dn = Fn2627(m, aB, 20193232)
	a = m.M
	if dn != 0 {
		goto v
	}
	Fn4147(m, 16960634, 2624)
	a = m.M
	o = 0
h:
	m.G0 = s + 16
	if o != 0 {
		goto aw
	}
	bF = 0
	dv = *(*int32)(unsafe.Add(a, _consts[24]))
	bG = *(*int32)(unsafe.Add(a, uint32(dv+88)))
	if bG == bF {
		bH = bF
		goto ax
	}
	dw = *(*int32)(unsafe.Add(a, uint32(bG+4)))
	bH = dw
ax:
	if bH != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l0
	dx = *(*int32)(unsafe.Add(a, _consts[33]))
	dy = Fn4103(m, dx, 16843030, b+16)
	a = m.M
	goto b
g:
	h = O
	goto E
aq:
	N = 0
	B = Fn1558(m, N)
	a = m.M
	if B == N {
		O = N
		goto g
	}
	Y = Fn1575(m, B, c)
	a = m.M
	if Y != 0 {
		goto ay
	}
	bj = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bj {
		O = N
		goto g
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bk
	if bk != 0 {
		O = N
		goto g
	}
	Fn2144(m, B)
	a = m.M
	h = 0
	goto E
ay:
	bl = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < bl {
		goto G
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = bm
	if bm != 0 {
		goto G
	}
	Fn2144(m, Y)
	a = m.M
G:
	O = B
	goto g
az:
	aE = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if aE < 1 {
		goto aA
	}
	P = Fn3559(m, d, j)
	a = m.M
	if P == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aE
	if aE == 1 {
		goto aB
	}
	b5 = 16859381
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = b5
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = P
	dP = *(*int32)(unsafe.Add(a, _consts[33]))
	dQ = Fn4103(m, dP, 16970341, b+32)
	a = m.M
	b6 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < b6 {
		goto b
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = b7
	if b7 != 0 {
		goto b
	}
	Fn2144(m, P)
	a = m.M
	v = d
	goto l
aw:
	bI = *(*int32)(unsafe.Add(a, uint32(o+4)))
	if bI == 20227892 {
		u = bu
		goto w
	}
	if bI != 20179100 {
		goto aD
	}
	bJ = 0
	bK = 0
	ab = *(*int32)(unsafe.Add(a, _consts[9]))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[50])))
	if ac == bK {
		goto aE
	}
	dz = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[50]))) = dz
	dA = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[51])))
	*(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[51]))) = dA + -1
	Fn2197(m, ac)
	a = m.M
	t = ac
aF:
	*(*int32)(unsafe.Add(a, uint32(t+12))) = 0
	bM = *(*int32)(unsafe.Add(a, _consts[9]))
	bN = *(*int32)(unsafe.Add(a, uint32(bM+3836)))
	bO = bN + 4
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	aC = t + -8
	*(*int32)(unsafe.Add(a, uint32(bP))) = aC
	bQ = t + -4
	dB = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bP | dB&3
	*(*int32)(unsafe.Add(a, uint32(t+16))) = bJ
	*(*int32)(unsafe.Add(a, uint32(t+8))) = bJ
	bR = bM + 3824
	dC = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = dC + 1
	*(*int32)(unsafe.Add(a, uint32(aC))) = bN
	*(*int32)(unsafe.Add(a, uint32(bO))) = aC
	D = t
aG:
	if D == 0 {
		goto b
	}
	bS = Fn2171(m, l0, i, D)
	a = m.M
	bT = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bT {
		goto H
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bU
	if bU != 0 {
		goto H
	}
	Fn2144(m, D)
	a = m.M
H:
	if bS <= -1 {
		goto b
	}
	u = bS
w:
	b4 = bt + -1
	if b4 != 0 {
		az = az + 4
		bt = b4
		bu = u
		goto av
	}
	goto az
v:
	do = *(*int32)(unsafe.Add(a, uint32(i+4)))
	if do != 20225472 {
		goto aH
	}
	bv = *(*int32)(unsafe.Add(a, uint32(i+12)))
	if bv != -1 {
		bE = bv
		goto I
	}
aH:
	bw = Fn2165(m, i)
	a = m.M
	if bw != -1 {
		bE = bw
		goto I
	}
	aa = 0
	C = Fn4125(m)
	a = m.M
	dp = *(*int32)(unsafe.Add(a, uint32(C+4)))
	bx = *(*int32)(unsafe.Add(a, _consts[33]))
	if dp == bx {
		goto aI
	}
	Fn4105(m, C)
	a = m.M
	o = aa
	goto h
I:
	dt = Fn1781(m, aA, i, bE, s+12)
	a = m.M
	du = *(*int32)(unsafe.Add(a, uint32(s)+12))
	o = du
	goto h
aI:
	by = *(*int32)(unsafe.Add(a, uint32(aA+4)))
	if by != 20193232 {
		goto aJ
	}
	bA = 17036955
	bB = bx
aK:
	*(*int32)(unsafe.Add(a, uint32(s))) = i
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = C
	ds = Fn4103(m, bB, bA, s)
	a = m.M
	bC = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bC {
		o = aa
		goto h
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bD
	if bD != 0 {
		o = aa
		goto h
	}
	Fn2144(m, C)
	a = m.M
	o = aa
	goto h
aJ:
	dq = Fn2627(m, by, 20193232)
	a = m.M
	if dq != 0 {
		goto aL
	}
	bz = 17036996
aM:
	dr = *(*int32)(unsafe.Add(a, _consts[33]))
	bA = bz
	bB = dr
	goto aK
aL:
	bz = 17036955
	goto aM
aD:
	dD = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[52])))
	if o != dD {
		goto aN
	}
	dE = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[53])))
	bV = Fn2171(m, l0, i, dE)
	a = m.M
	if bV < 0 {
		goto b
	}
	u = bV
	goto w
aO:
	D = bK
	goto aG
aE:
	bL = Fn4220(m, 20187664)
	a = m.M
	if bL == 0 {
		goto aO
	}
	t = bL
	goto aF
aN:
	bW = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if bW == 20213584 {
		goto aP
	}
	dF = Fn2627(m, bW, 20213584)
	a = m.M
	if dF == 0 {
		goto aQ
	}
aP:
	dG = Fn2470(m, d, i)
	a = m.M
	ad = dG
J:
	if ad < 0 {
		goto b
	}
	u = ad
	goto w
aQ:
	bX = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if bX == 20214160 {
		goto aR
	}
	dH = Fn2627(m, bX, 20214160)
	a = m.M
	if dH == 0 {
		goto K
	}
aR:
	dI = *(*int32)(unsafe.Add(a, uint32(d)))
	if dI != 1 {
		goto K
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if dJ != 20214160 {
		goto x
	}
	dK = Fn4225(m, d)
	a = m.M
	if dK != 0 {
		goto x
	}
	dL = Fn4225(m, i)
	a = m.M
	if dL == 0 {
		goto x
	}
	bY = *(*int32)(unsafe.Add(a, _consts[9]))
	bZ = *(*int32)(unsafe.Add(a, uint32(bY+3836)))
	b0 = bZ + 4
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	aD = d + -8
	*(*int32)(unsafe.Add(a, uint32(b1))) = aD
	b2 = d + -4
	dM = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = b1 | dM&3
	b3 = bY + 3824
	dN = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = dN + 1
	*(*int32)(unsafe.Add(a, uint32(aD))) = bZ
	*(*int32)(unsafe.Add(a, uint32(b0))) = aD
x:
	dO = Fn2470(m, d, i)
	a = m.M
	ad = dO
	goto J
K:
	Fn4147(m, 16960608, 3121)
	a = m.M
	ad = -1
	goto J
aA:
	b8 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < b8 {
		goto L
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = b9
	if b9 != 0 {
		goto L
	}
	Fn2144(m, d)
	a = m.M
L:
	ca = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ca {
		goto M
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cb
	if cb != 0 {
		goto M
	}
	Fn2144(m, h)
	a = m.M
M:
	aF = *(*int32)(unsafe.Add(a, uint32(b)+96))
	cc = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < cc {
		E = l
		F = u
		goto d
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = cd
	if cd != 0 {
		E = l
		F = u
		goto d
	}
	Fn2144(m, aF)
	a = m.M
	E = l
	F = u
	goto d
aB:
	b5 = 17063712
	goto aC
ab:
	cg = cf + 1
	goto ac
ad:
	ch = 17063712
	goto ae
}
func Fn3967(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var E, F, G, H, e, f, d, g, h, I, J, i, j, b, k, K int32
	var l, n, o, p, q, r, s, t, u, v, w, L, N, O, P, Q int32
	var R, c, S, x, y, z, A, B, T, C, U int32
	var D int64
	E = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(E+87))))
	if F&16 == 0 {
		G = 0
		H = *(*int32)(unsafe.Add(a, _consts[33]))
		Fn4116(m, H, 16859799)
		a = m.M
		return G
	}
	e = 20233416
	f = 0
	d = *(*int32)(unsafe.Add(a, _consts[54]))
	g = *(*int32)(unsafe.Add(a, _consts[55]))
	if d&4 == f {
		j = g
		goto e
	}
	h = *(*int32)(unsafe.Add(a, _consts[56]))
	I = *(*int32)(unsafe.Add(a, uint32(h+16)))
	J = *(*int32)(unsafe.Add(a, uint32(h+12)))
	i = I + J
	j = g + i<<2 + (i+3)&-4 + 4
e:
	b = Fn4221(m, j, (int32(uint32(d)>>14)&1+base.B2i32(d&24 != f))<<3)
	a = m.M
	if b == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b+4))) = e
	k = *(*int32)(unsafe.Add(a, _consts[57]))
	if 1073741823 < k {
		goto f
	}
	*(*int32)(unsafe.Add(a, _consts[57])) = k + 1
f:
	Fn2197(m, b)
	a = m.M
	K = int32(*(*uint8)(unsafe.Add(a, _consts[54])))
	if K&4 == 0 {
		goto c
	}
	Fn1893(m, b, e)
	a = m.M
c:
	if b == 0 {
		return 0
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < l {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l + 1
g:
	*(*int32)(unsafe.Add(a, uint32(b+8))) = l0
	if l1 == 0 {
		goto d
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < n {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = n + 1
d:
	D = 0
	*(*int64)(unsafe.Add(a, uint32(b+24))) = D
	*(*int32)(unsafe.Add(a, uint32(b+16))) = 0
	*(*int32)(unsafe.Add(a, uint32(b+12))) = l1
	*(*int64)(unsafe.Add(a, uint32(b+32))) = D
	o = Fn2165(m, l0)
	a = m.M
	if o != -1 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b+40))) = -1
	p = *(*int32)(unsafe.Add(a, uint32(b)))
	if p < 1073741824 {
		goto i
	}
	return 0
h:
	r = base.I32_rotl(b, int32(28))
	s = -2
	if uint32(r) < uint32(s) {
		goto j
	}
	t = s
k:
	u = t ^ o
	v = -2
	if uint32(u) < uint32(v) {
		goto l
	}
	w = v
m:
	*(*int32)(unsafe.Add(a, uint32(b+40))) = w
	L = Fn4217(m, l0)
	a = m.M
	if L == 0 {
		goto n
	}
	N = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if N != 20216096 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(l0+-8)))
	if O != 0 {
		goto b
	}
n:
	if l1 == 0 {
		goto a
	}
	P = Fn4217(m, l1)
	a = m.M
	if P == 0 {
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if Q != 20216096 {
		goto b
	}
	R = *(*int32)(unsafe.Add(a, uint32(l1+-8)))
	if R == 0 {
		goto a
	}
b:
	c = b + -8
	S = *(*int32)(unsafe.Add(a, uint32(c)))
	if S == 0 {
		goto o
	}
	Fn2141(m, b, 0, 16860797, 16961392, 1941, 16896913)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = q
	if q != 0 {
		return 0
	}
	Fn2144(m, b)
	a = m.M
	return 0
j:
	t = r
	goto k
l:
	w = u
	goto m
a:
	return b
o:
	x = *(*int32)(unsafe.Add(a, _consts[9]))
	y = *(*int32)(unsafe.Add(a, uint32(x+3836)))
	z = y + 4
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(A))) = c
	B = b + -4
	T = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(B))) = A | T&3
	C = x + 3824
	U = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(C))) = U + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = y
	*(*int32)(unsafe.Add(a, uint32(z))) = c
	goto a
}
func Fn4038(m *base.Module, l0 int32) int32 {
	a := m.M
	var dM, dN, b, c, at, dO, dP, j, au, a1, a2, a3, a4, av, a5, dQ int32
	var a6, dR, dS, dT, a7, a8, q, a9, ba, aw, bb, bc, ax, r, E, bd int32
	var be, ay, F, az, bf, bg, w, bh, bi, bj, bk, bl, l, aA, bm, aB int32
	var bn, h, aC, s, dU, bo, aD, aE, dV, W, dW, bp, dX, G, bq, br int32
	var H, X, bs, bt, bu, aF, bv, dY, dZ, bw, bx, d0, I, d1, d2, d3 int32
	var d4, d5, n, Y, g, by, d6, d7, d8, bz, bA, bB, bC, bD, bE, d9 int32
	var bF, Z, bG, bH, o, aG, bI, ea, bJ, aa, bK, bL, bM, bN, bO, bP int32
	var aH, x, aI, J, bQ, bR, bS, bT, ab, ac, bU, bV, eb, bW, bX, ec int32
	var ed, K, bY, bZ, ee, y, b0, ef, L, eg, b1, b2, b3, eh, ei, b4 int32
	var d, ej, ek, el, b5, N, em, b6, aJ, b7, O, aK, b8, b9, aL, ca int32
	var aM, en, t, cb, cc, eo, ep, cd, eq, e, ce, cf, er, u, aN, es int32
	var et, eu, cg, ch, z, ev, ci, cj, ew, ck, ex, cl, cm, ey, cn, co int32
	var cp, ez, P, cq, cr, cs, ad, ae, aO, ct, cu, cv, cw, eA, A, f int32
	var aP, cx, cy, af, eB, cz, eC, eD, eE, cA, cB, cC, B, ag, aQ, aR int32
	var eF, C, p, Q, cD, cE, aS, aT, cF, cG, cH, cI, cJ, cK, i, aU int32
	var eG, eH, eI, eJ, aV, cL, cM, aW, aX, eK, eL, eM, cN, cO, eN, aY int32
	var cP, cQ, eO, cR, cS, eP, eQ, cT, eR, cU, ah, cV, cW, ai, cX, cY int32
	var cZ, R, c0, aj, c1, c2, c3, c4, c5, c6, c7, c8, eS, eT, eU, c9 int32
	var eV, aZ, eW, da, a0, db, ak, dc, dd, de, df, dg, eX, dh, di, S int32
	var dj, dk, al, dl, dm, dn, am, do, dp, dq, an, dr, ds, k, dt, du int32
	var ao, dv, dw, ap, dx, dy, aq, dz, dA, dB, v, dC, dD, eY, eZ, dE int32
	var e0, D, ar, dF, T, e1, e2, as, dG, dH, dI, dJ, dK, dL, U int32
	var V int64
	_, _, _, _, _, _ = dS, eg, ek, em, ey, eE
	dM = 0
	dN = m.G0
	b = dN - 4128
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, _consts[24]))
	at = *(*int32)(unsafe.Add(a, uint32(l0)))
	dO = *(*int32)(unsafe.Add(a, uint32(at)))
	dP = *(*int32)(unsafe.Add(a, uint32(at+4)))
	j = Fn4220(m, 20195516)
	a = m.M
	if j != 0 {
		goto ah
	}
	q = 0
ai:
	if q == 0 {
		U = dM
		goto g
	}
	a9 = 0
	ba = 8
	base.MemoryFill(m, b+12, a9, int32(4112))
	aw = *(*int32)(unsafe.Add(a, uint32(at+ba)))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aw
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = c
	bb = *(*int32)(unsafe.Add(a, uint32(c+ba)))
	bc = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[58])))
	if bc != 0 {
		aA = bc
		goto aj
	}
	ax = 0
	r = Fn3052(m, 16925335)
	a = m.M
	if r == ax {
		l = ax
		goto c
	}
	E = Fn3052(m, 16846567)
	a = m.M
	if E != 0 {
		goto ak
	}
	bd = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bd {
		l = ax
		goto c
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = be
	ay = 0
	if be == ay {
		bl = ay
		goto G
	}
	l = ay
c:
	if l == 0 {
		k = a9
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[58]))) = l
	aA = l
aj:
	bm = Fn862(m, aA, q)
	a = m.M
	if bm != 0 {
		k = bm
		goto h
	}
	aB = 0
	bn = c + 88
	h = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = aB
	aC = 0
	s = *(*int32)(unsafe.Add(a, _consts[59]))
	if h == aC {
		n = aC
		goto b
	}
	if s == 0 {
		n = aC
		goto b
	}
	dU = *(*int32)(unsafe.Add(a, uint32(s+4)))
	bo = *(*int32)(unsafe.Add(a, uint32(dU+84)))
	if bo&67108864 == 0 {
		goto al
	}
	aD = 0
	aE = *(*int32)(unsafe.Add(a, _consts[24]))
	dV = Fn3721(m, aE, 2)
	a = m.M
	if dV == aD {
		goto am
	}
	W = aE + 88
	dW = *(*int32)(unsafe.Add(a, uint32(W)))
	bp = 0
	*(*int32)(unsafe.Add(a, uint32(W))) = bp
	dX = *(*int32)(unsafe.Add(a, _consts[60]))
	G = Fn3052(m, 16924155)
	a = m.M
	if G == bp {
		goto l
	}
	Fn4107(m, aE, dX, G)
	a = m.M
	bq = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bq {
		goto l
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = br
	if br != 0 {
		goto l
	}
	Fn2144(m, G)
	a = m.M
l:
	H = 0
	Fn4119(m, 16924106, H)
	a = m.M
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(W))) = dW
	if X == H {
		n = H
		goto b
	}
	bs = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bs {
		n = H
		goto b
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = bt
	if bt != 0 {
		n = H
		goto b
	}
	Fn2144(m, X)
	a = m.M
	Y = 0
m:
	if Y == 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(h+12)))
	by = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < by {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = by + 1
an:
	if g == 0 {
		goto H
	}
	if g == 20198636 {
		goto H
	}
	d6 = Fn501(m, g)
	a = m.M
	if d6 < 1 {
		goto I
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(g+4)))
	d8 = int32(*(*uint8)(unsafe.Add(a, uint32(d7+87))))
	if d8&16 == 0 {
		goto ao
	}
	o = g
ap:
	aG = Fn3114(m, o, 0)
	a = m.M
	if aG != 0 {
		goto aq
	}
	bI = 0
	ea = *(*int32)(unsafe.Add(a, _consts[24]))
	bJ = ea + 88
	aa = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bI
	if aa == bI {
		goto n
	}
	bK = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < bK {
		goto n
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = bL
	if bL != 0 {
		goto n
	}
	Fn2144(m, aa)
	a = m.M
n:
	bM = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bM {
		goto a
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bN
	if bN != 0 {
		goto a
	}
	Fn2144(m, o)
	a = m.M
a:
	if h == 0 {
		k = aB
		goto h
	}
	dg = *(*int32)(unsafe.Add(a, uint32(c+88)))
	if dg == 0 {
		goto J
	}
	eX = *(*int32)(unsafe.Add(a, uint32(dg+4)))
	if eX == 0 {
		goto J
	}
	dh = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	di = c + 88
	S = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(di))) = 0
	dj = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < dj {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = dj + 1
ar:
	dk = c + 88
	al = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = S
	if al == 0 {
		goto o
	}
	dl = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < dl {
		goto o
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = dm
	if dm != 0 {
		goto o
	}
	Fn2144(m, al)
	a = m.M
o:
	if dh == 0 {
		goto i
	}
	dn = S + 24
	am = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(dn))) = dh
	if am == 0 {
		goto i
	}
	do = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < do {
		goto i
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = dp
	if dp != 0 {
		goto i
	}
	Fn2144(m, am)
	a = m.M
i:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = S
J:
	dq = c + 88
	an = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dq))) = h
	if an == 0 {
		goto p
	}
	dr = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < dr {
		goto p
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = ds
	if ds != 0 {
		goto p
	}
	Fn2144(m, an)
	a = m.M
p:
	k = aB
h:
	dt = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < dt {
		goto K
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = du
	if du != 0 {
		goto K
	}
	Fn2144(m, q)
	a = m.M
K:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	if ao == 0 {
		goto q
	}
	dv = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < dv {
		goto q
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = dw
	if dw != 0 {
		goto q
	}
	Fn2144(m, ao)
	a = m.M
q:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[63])))
	if ap == 0 {
		goto r
	}
	dx = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < dx {
		goto r
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = dy
	if dy != 0 {
		goto r
	}
	Fn2144(m, ap)
	a = m.M
r:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	if aq == 0 {
		goto s
	}
	dz = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < dz {
		goto s
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = dA
	if dA != 0 {
		goto s
	}
	Fn2144(m, aq)
	a = m.M
s:
	if k != 0 {
		U = k
		goto g
	}
	dB = c + 88
	v = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = 0
	dC = 16952503
	dD = Fn12685(m, dC)
	a = m.M
	if -1 < dD {
		goto as
	}
	eY = 0
	eZ = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4116(m, eZ, 16900328)
	a = m.M
	D = eY
at:
	if D == 0 {
		goto t
	}
	ar = Fn4110(m, c)
	a = m.M
	dF = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if dF != -5524 {
		goto au
	}
	Fn4127(m)
	a = m.M
av:
	e2 = *(*int32)(unsafe.Add(a, _consts[33]))
	as = e2
u:
	Fn4107(m, c, as, D)
	a = m.M
	Fn4130(m, c, ar)
	a = m.M
	if v == 0 {
		goto aw
	}
	dG = Fn4110(m, c)
	a = m.M
	dH = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < dH {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = dH + 1
ax:
	Fn1102(m, dG, v)
	a = m.M
	Fn4100(m, c, dG)
	a = m.M
aw:
	dI = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < dI {
		goto t
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = dJ
	if dJ != 0 {
		goto t
	}
	Fn2144(m, D)
	a = m.M
t:
	dK = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < dK {
		U = k
		goto g
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = dL
	if dL != 0 {
		U = k
		goto g
	}
	Fn2144(m, v)
	a = m.M
	U = k
g:
	m.G0 = b + 4128
	return U
ah:
	au = 0
	a1 = *(*int32)(unsafe.Add(a, _consts[9]))
	a2 = *(*int32)(unsafe.Add(a, uint32(a1+3836)))
	a3 = a2 + 4
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	av = j + -8
	*(*int32)(unsafe.Add(a, uint32(a4))) = av
	a5 = j + -4
	dQ = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a4 | dQ&3
	*(*int32)(unsafe.Add(a, uint32(j+20))) = au
	*(*int64)(unsafe.Add(a, uint32(j+8))) = 0
	a6 = a1 + 3824
	dR = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = dR + 1
	*(*int32)(unsafe.Add(a, uint32(av))) = a2
	*(*int32)(unsafe.Add(a, uint32(a3))) = av
	dS = Fn518(m, j+16, au, dO, dP, 1, 284)
	a = m.M
	dT = Fn1996(m, j, au)
	a = m.M
	a7 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < a7 {
		goto L
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = a8
	if a8 != 0 {
		goto L
	}
	Fn2144(m, j)
	a = m.M
L:
	q = dT
	goto ai
G:
	Fn2144(m, r)
	a = m.M
	l = bl
	goto c
ak:
	F = Fn4396(m, r)
	a = m.M
	if F != 0 {
		goto ay
	}
	w = 0
v:
	bh = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bh {
		goto M
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bi
	if bi != 0 {
		goto M
	}
	Fn2144(m, E)
	a = m.M
M:
	bj = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bj {
		l = w
		goto c
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bk
	if bk != 0 {
		l = w
		goto c
	}
	bl = w
	goto G
ay:
	az = Fn2167(m, F, E)
	a = m.M
	bf = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bf {
		w = az
		goto v
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bg
	if bg != 0 {
		w = az
		goto v
	}
	Fn2144(m, F)
	a = m.M
	w = az
	goto v
b:
	Y = n
	goto m
al:
	bx = *(*int32)(unsafe.Add(a, uint32(h+4)))
	d0 = int32(*(*uint8)(unsafe.Add(a, uint32(bx+87))))
	if d0&64 != 0 {
		goto az
	}
	I = h
aA:
	d1 = *(*int32)(unsafe.Add(a, uint32(I+4)))
	d2 = *(*int32)(unsafe.Add(a, uint32(d1+84)))
	if -1 < d2 {
		goto j
	}
	if -1 < bo {
		goto j
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(I+84)))
	if d3&1073741824 == 0 {
		goto j
	}
	d4 = int32(*(*uint8)(unsafe.Add(a, uint32(s+87))))
	if d4&64 == 0 {
		goto j
	}
	d5 = Fn2627(m, I, s)
	a = m.M
	Y = d5
	goto m
am:
	bu = *(*int32)(unsafe.Add(a, uint32(s+8)))
	if bu < 1 {
		n = aD
		goto b
	}
	aF = s + 16
	bv = bu
aB:
	dY = *(*int32)(unsafe.Add(a, uint32(aF)))
	dZ = Fn4118(m, h, dY)
	a = m.M
	if dZ != 0 {
		goto aC
	}
	bw = bv + -1
	if bw == 0 {
		n = aD
		goto b
	}
	aF = aF + 4
	bv = bw
	goto aB
aC:
	Y = 1
	goto m
j:
	n = base.B2i32(I == s)
	goto b
az:
	I = bx
	goto aA
ao:
	bB = Fn506(m, g, 0)
	a = m.M
	bC = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bC {
		goto N
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bD
	if bD != 0 {
		goto N
	}
	Fn2144(m, g)
	a = m.M
N:
	if bB != 0 {
		o = bB
		goto ap
	}
	bE = 0
	d9 = *(*int32)(unsafe.Add(a, _consts[24]))
	bF = d9 + 88
	Z = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bE
	if Z == bE {
		goto w
	}
	bG = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < bG {
		goto w
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = bH
	if bH != 0 {
		goto w
	}
	Fn2144(m, Z)
	a = m.M
w:
	goto a
I:
	bz = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bz {
		goto a
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bA
	if bA != 0 {
		goto a
	}
	Fn2144(m, g)
	a = m.M
	goto a
H:
	if g == 0 {
		goto a
	}
	goto I
aq:
	bO = 17050972
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(aG))))
	if bP != 0 {
		goto aD
	}
	bU = bO
	bV = 0
aE:
	eb = int32(*(*uint8)(unsafe.Add(a, uint32(bU))))
	bW = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bW {
		goto O
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bX
	if bX != 0 {
		goto O
	}
	Fn2144(m, o)
	a = m.M
O:
	if bV-eb != 0 {
		goto a
	}
	if aw != 0 {
		goto aF
	}
	ec = 0
	ed = *(*int32)(unsafe.Add(a, _consts[64]))
	K = Fn3052(m, 17063712)
	a = m.M
	if K == ec {
		goto x
	}
	Fn4107(m, c, ed, K)
	a = m.M
	bY = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bY {
		goto x
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bZ
	if bZ != 0 {
		goto x
	}
	Fn2144(m, K)
	a = m.M
x:
	goto a
aD:
	aH = aG + 1
	x = bO
	aI = 35
	J = bP
aG:
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if J&255 != bQ {
		ab = x
		ac = J
		goto y
	}
	if bQ == 0 {
		ab = x
		ac = J
		goto y
	}
	if aI == 0 {
		ab = x
		ac = J
		goto y
	}
	bR = 1
	bS = x + bR
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(aH))))
	if bT != 0 {
		aH = aH + bR
		x = bS
		aI = aI + -1
		J = bT
		goto aG
	}
	ab = bS
	ac = 0
y:
	bU = ab
	bV = ac & 255
	goto aE
aF:
	ee = m.G0
	y = ee - 16
	m.G0 = y
	b0 = 20198636
	ef = *(*int32)(unsafe.Add(a, uint32(c+8)))
	L = Fn4346(m, ef)
	a = m.M
	if L == b0 {
		d = b0
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = 0
	eg = Fn508(m, L, 20279776, y+12)
	a = m.M
	b1 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < b1 {
		goto Q
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = b2
	if b2 != 0 {
		goto Q
	}
	Fn2144(m, L)
	a = m.M
Q:
	b3 = *(*int32)(unsafe.Add(a, uint32(y)+12))
	if b3 != 0 {
		d = b3
		goto P
	}
	eh = Fn4117(m)
	a = m.M
	ei = *(*int32)(unsafe.Add(a, uint32(y)+12))
	if eh != 0 {
		goto aH
	}
	b4 = 20198636
aI:
	d = b4
P:
	m.G0 = y + 16
	if d == 0 {
		goto aJ
	}
	if d != 20198636 {
		goto aK
	}
aJ:
	ej = Fn4117(m)
	a = m.M
	if ej != 0 {
		O = -1
		goto d
	}
	ek = Fn4146(m, 20279776)
	a = m.M
	aK = -1
R:
	if -1 < aK {
		goto aL
	}
	if d == 0 {
		goto a
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < b8 {
		goto a
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = b9
	if b9 != 0 {
		goto a
	}
	Fn2144(m, d)
	a = m.M
	goto a
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = 0
	aL = *(*int32)(unsafe.Add(a, uint32(c+8)))
	ca = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[66])))
	if ca != 0 {
		t = ca
		goto S
	}
	aM = Fn1776(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[66]))) = aM
	if aM != 0 {
		t = aM
		goto S
	}
	Fn4127(m)
	a = m.M
	en = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[66])))
	t = en
S:
	cb = 16965636
	cc = Fn12685(m, cb)
	a = m.M
	if -1 < cc {
		goto aM
	}
	eo = 0
	ep = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4116(m, ep, 16900328)
	a = m.M
	e = eo
aN:
	if e != 0 {
		goto aO
	}
	ce = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ce {
		goto a
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cf
	if cf != 0 {
		goto a
	}
	Fn2144(m, d)
	a = m.M
	goto a
aH:
	b4 = ei
	goto aI
d:
	aK = O
	goto R
aK:
	el = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if el == 20198044 {
		aK = 0
		goto R
	}
	b5 = -1
	N = Fn3052(m, 16923571)
	a = m.M
	if N == 0 {
		O = b5
		goto d
	}
	em = Fn4145(m, N, 20279776, 0)
	a = m.M
	b6 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < b6 {
		O = b5
		goto d
	}
	aJ = -1
	b7 = b6 + aJ
	*(*int32)(unsafe.Add(a, uint32(N))) = b7
	if b7 != 0 {
		O = aJ
		goto d
	}
	Fn2144(m, N)
	a = m.M
	O = aJ
	goto d
aO:
	er = m.G0
	u = er - 16
	m.G0 = u
	aN = *(*int32)(unsafe.Add(a, uint32(t+4)))
	if aN == 20193232 {
		goto z
	}
	es = *(*int32)(unsafe.Add(a, uint32(aN+84)))
	if es&536870912 != 0 {
		goto z
	}
	et = Fn2627(m, aN, 20193232)
	a = m.M
	if et != 0 {
		goto z
	}
	Fn4147(m, 16960634, 2568)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = 0
	aO = -1
T:
	m.G0 = u + 16
	if -1 < aO {
		goto aP
	}
	ct = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ct {
		goto U
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cu
	if cu != 0 {
		goto U
	}
	Fn2144(m, d)
	a = m.M
U:
	cv = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cv {
		goto a
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cw
	if cw == 0 {
		goto V
	}
	goto a
aM:
	cd = 0
	eq = Fn3050(m, cb, cc, 1, cd, cd)
	a = m.M
	e = eq
	goto aN
aQ:
	c7 = Fn862(m, aA, q)
	a = m.M
	c8 = c + 88
	eS = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = 0
	eT = *(*int32)(unsafe.Add(a, _consts[24]))
	eU = *(*int32)(unsafe.Add(a, uint32(eT+8)))
	c9 = *(*int32)(unsafe.Add(a, uint32(eU+3848)))
	if c9 != 0 {
		goto aR
	}
	Fn4734(m, 16798323, 16782772)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
V:
	Fn2144(m, e)
	a = m.M
	goto a
aP:
	eA = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[65])))
	if eA != 0 {
		goto aS
	}
	A = 0
	f = Fn2624(m, 20198044, A)
	a = m.M
	if f == A {
		B = A
		goto e
	}
	V = 0
	*(*int64)(unsafe.Add(a, uint32(f+17))) = V
	*(*int64)(unsafe.Add(a, uint32(f+12))) = V
	*(*int64)(unsafe.Add(a, uint32(f+28))) = V
	*(*int64)(unsafe.Add(a, uint32(f+36))) = V
	*(*int64)(unsafe.Add(a, uint32(f+44))) = V
	aP = Fn1776(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f+8))) = aP
	if aP != 0 {
		goto aT
	}
	cx = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cx {
		B = A
		goto e
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cy
	if cy == 0 {
		cC = A
		goto W
	}
	B = A
e:
	ag = B
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = ag
	if ag == 0 {
		goto k
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(ag+8)))
	aR = 0
	eF = m.G0
	C = eF - 16
	m.G0 = C
	p = Fn4415(m, 16783082, 16899197)
	a = m.M
	if p == aR {
		i = aR
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = 16998737
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = 20198636
	*(*int32)(unsafe.Add(a, uint32(C))) = aw
	Q = Fn4647(m, 17026862, C)
	a = m.M
	if Q != 0 {
		goto aV
	}
	cD = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cD {
		i = aR
		goto f
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cE
	aS = 0
	if cE == aS {
		cJ = aS
		cK = p
		goto X
	}
	i = aS
f:
	m.G0 = C + 16
	if i == 0 {
		goto k
	}
	if aQ == 0 {
		goto Y
	}
	aU = *(*int32)(unsafe.Add(a, uint32(aQ+4)))
	if i == 0 {
		goto aW
	}
	eG = *(*int32)(unsafe.Add(a, uint32(aU+84)))
	if eG&536870912 != 0 {
		goto aX
	}
aW:
	if aU == 20193232 {
		goto aY
	}
	eH = Fn2627(m, aU, 20193232)
	a = m.M
	if eH == 0 {
		goto Y
	}
aY:
	eI = *(*int32)(unsafe.Add(a, _consts[33]))
	Fn4116(m, eI, 16792923)
	a = m.M
	aV = -1
Z:
	cL = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cL {
		goto aa
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cM
	if cM != 0 {
		goto aa
	}
	Fn2144(m, i)
	a = m.M
aa:
	if aV < 0 {
		goto k
	}
	aW = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[65])))
	aX = *(*int32)(unsafe.Add(a, uint32(t+4)))
	eK = int32(*(*uint8)(unsafe.Add(a, uint32(aX+87))))
	if eK&32 != 0 {
		goto aZ
	}
	if aX == 20193232 {
		goto a0
	}
	eL = Fn2627(m, aX, 20193232)
	a = m.M
	if eL == 0 {
		goto a1
	}
a0:
	eM = *(*int32)(unsafe.Add(a, _consts[33]))
	Fn4116(m, eM, 16792923)
	a = m.M
	aY = -1
ab:
	if aY < 0 {
		goto k
	}
aS:
	cP = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cP {
		goto ac
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cQ
	if cQ != 0 {
		goto ac
	}
	Fn2144(m, e)
	a = m.M
ac:
	eO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = eO
	cR = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = cR
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = d
	cS = 20279776
	eP = *(*int32)(unsafe.Add(a, _consts[24]))
	eQ = *(*int32)(unsafe.Add(a, uint32(eP+8)))
	cT = *(*int32)(unsafe.Add(a, uint32(eQ+3848)))
	if cT != 0 {
		goto a2
	}
	Fn4734(m, 16798323, 16782772)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
z:
	eu = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if eu != 20225472 {
		goto a3
	}
	cg = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if cg != -1 {
		cp = cg
		goto ad
	}
a3:
	ch = Fn2165(m, e)
	a = m.M
	if ch != -1 {
		cp = ch
		goto ad
	}
	z = Fn4125(m)
	a = m.M
	ev = *(*int32)(unsafe.Add(a, uint32(z+4)))
	ci = *(*int32)(unsafe.Add(a, _consts[33]))
	if ev == ci {
		goto a4
	}
	Fn4105(m, z)
	a = m.M
A:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = 0
	aO = -1
	goto T
ad:
	ez = Fn1781(m, t, e, cp, u+12)
	a = m.M
	if ez != -3 {
		goto a5
	}
	ad = 0
	ae = -1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = ad
	aO = ae
	goto T
a4:
	cj = *(*int32)(unsafe.Add(a, uint32(t+4)))
	if cj != 20193232 {
		goto a6
	}
	cl = 17036955
	cm = ci
a7:
	*(*int32)(unsafe.Add(a, uint32(u))) = e
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = z
	ey = Fn4103(m, cm, cl, u)
	a = m.M
	cn = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < cn {
		goto A
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = co
	if co != 0 {
		goto A
	}
	Fn2144(m, z)
	a = m.M
	goto A
a6:
	ew = Fn2627(m, cj, 20193232)
	a = m.M
	if ew != 0 {
		goto a8
	}
	ck = 17036996
a9:
	ex = *(*int32)(unsafe.Add(a, _consts[33]))
	cl = ck
	cm = ex
	goto a7
a8:
	ck = 17036955
	goto a9
a5:
	P = *(*int32)(unsafe.Add(a, uint32(u)+12))
	if P == 0 {
		cq = 0
		ad = cq
		ae = cq
		goto B
	}
	cr = 1
	cs = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < cs {
		ad = P
		ae = cr
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = cs + 1
	ad = P
	ae = cr
	goto B
k:
	cZ = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	R = Fn4110(m, c)
	a = m.M
	c0 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < c0 {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = c0 + 1
ba:
	Fn4100(m, c, R)
	a = m.M
	if cZ == 0 {
		goto bb
	}
	Fn1104(m, R, cZ)
	a = m.M
bb:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = R
	aj = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[65])))
	if aj == 0 {
		goto C
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < c1 {
		goto C
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = c2
	if c2 != 0 {
		goto C
	}
	Fn2144(m, aj)
	a = m.M
C:
	c3 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < c3 {
		goto ae
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = c4
	if c4 != 0 {
		goto ae
	}
	Fn2144(m, d)
	a = m.M
ae:
	c5 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < c5 {
		goto a
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = c6
	if c6 != 0 {
		goto a
	}
	goto V
W:
	Fn2144(m, f)
	a = m.M
	B = cC
	goto e
aT:
	af = 0
	eB = Fn2092(m, f, aP, 20279776, af)
	a = m.M
	if eB == 0 {
		cz = f + 8
		eC = *(*int32)(unsafe.Add(a, uint32(cz)))
		Fn1787(m, eC)
		a = m.M
		Fn2201(m, f)
		a = m.M
		eD = *(*int32)(unsafe.Add(a, uint32(cz)))
		eE = Fn1911(m, 2, eD)
		a = m.M
		Fn4215(m, f)
		a = m.M
		ag = f
		goto aU
	}
	cA = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cA {
		B = af
		goto e
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cB
	if cB != 0 {
		B = af
		goto e
	}
	cC = af
	goto W
X:
	Fn2144(m, cK)
	a = m.M
	i = cJ
	goto f
aV:
	aT = Fn861(m, p, Q, 0)
	a = m.M
	cF = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cF {
		goto af
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cG
	if cG != 0 {
		goto af
	}
	Fn2144(m, p)
	a = m.M
af:
	cH = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < cH {
		i = aT
		goto f
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = cI
	if cI != 0 {
		i = aT
		goto f
	}
	cJ = aT
	cK = Q
	goto X
aX:
	eJ = Fn1825(m, aQ, i, 1, 0)
	a = m.M
	aV = eJ
	goto Z
Y:
	Fn4147(m, 16960634, 4369)
	a = m.M
	aV = -1
	goto Z
aZ:
	cN = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cN {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = cN + 1
bc:
	cO = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < cO {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = cO + 1
bd:
	eN = Fn1792(m, t, e, aW)
	a = m.M
	aY = eN
	goto ab
a1:
	Fn4147(m, 16960634, 2799)
	a = m.M
	aY = -1
	goto ab
be:
	if -1 < eR {
		goto aQ
	}
	cU = c + 88
	ah = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = 0
	cV = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cV {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = cV + 1
bf:
	cW = c + 88
	ai = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = ah
	if ai == 0 {
		goto D
	}
	cX = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < cX {
		goto D
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = cY
	if cY != 0 {
		goto D
	}
	Fn2144(m, ai)
	a = m.M
D:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = ah
	goto a
a2:
	eR = Fn510(m, cT, cS, cR)
	a = m.M
	goto be
ag:
	db = c + 88
	ak = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(db))) = eS
	if ak == 0 {
		goto E
	}
	dc = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < dc {
		goto E
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = dd
	if dd != 0 {
		goto E
	}
	Fn2144(m, ak)
	a = m.M
E:
	if c7 == 0 {
		goto a
	}
	if h == 0 {
		goto F
	}
	de = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < de {
		goto F
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = df
	if df != 0 {
		goto F
	}
	Fn2144(m, h)
	a = m.M
F:
	k = c7
	goto h
bg:
	if -1 < eV {
		goto ag
	}
	aZ = 0
	eW = m.G0
	da = 16
	a0 = eW - da
	m.G0 = a0
	*(*int32)(unsafe.Add(a, uint32(a0)+12)) = aZ
	Fn4120(m, 16965700, aZ, aZ)
	a = m.M
	m.G0 = a0 + da
	goto ag
aR:
	eV = Fn510(m, c9, cS, d)
	a = m.M
	goto bg
as:
	dE = 0
	e0 = Fn3050(m, dC, dD, 1, dE, dE)
	a = m.M
	D = e0
	goto at
au:
	T = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[67])))
	if T == 0 {
		goto av
	}
	if ar == 0 {
		as = T
		goto u
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(ar+4)))
	if e1 != T {
		as = T
		goto u
	}
	Fn4100(m, c, ar)
	a = m.M
	as = T
	goto u
}
func Fn4157(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var br, b, n, c, j, o, K, L, N, bs, O, p, P, Q, R, S int32
	var T, U, V, W, X, q, g, Y, Z, d, aa, bt, ab, r, ac, ad int32
	var ae, af, ag, ah, ai, aj, s, h, ak, al, e, am, bu, an, t, ao int32
	var ap, aq, ar, as, at, au, av, u, i, aw, ax, f, ay, bv, az, v int32
	var aA, aB, aC, aD, aE, bw, aF, w, aG, aH, aI, aJ, k, bx, aK, x int32
	var aL, aM, aN, aO, aP, aQ, y, aR, aS, aT, aU, by, bz, bA, z, aV int32
	var A, aW, aX, aY, B, aZ, a0, a1, l, bB, a2, C, a3, a4, a5, a6 int32
	var a7, a8, D, a9, ba, bb, J, bC, E, bc, F, bd, be, bf, G, bg int32
	var bh, bi, bD, bj, H, bk, bl, bm, bn, bo, I, bp, bq int32
	br = 0
	b = *(*int32)(unsafe.Add(a, _consts[24]))
	n = b + 88
	c = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = br
	j = Fn1648(m, l1)
	a = m.M
	if j != 0 {
		goto z
	}
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	K = 0
	*(*int32)(unsafe.Add(a, uint32(n))) = K
	if o == K {
		goto c
	}
	L = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < L {
		goto c
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = N
	if N == 0 {
		U = o
		goto w
	}
c:
	V = 0
	if l2 < V {
		d = V
		goto d
	}
	W = Fn1648(m, l2)
	a = m.M
	if W != 0 {
		d = W
		goto d
	}
	X = b + 88
	q = *(*int32)(unsafe.Add(a, uint32(X)))
	g = 0
	*(*int32)(unsafe.Add(a, uint32(X))) = g
	if q == g {
		d = g
		goto d
	}
	Y = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < Y {
		d = g
		goto d
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = Z
	if Z != 0 {
		d = g
		goto d
	}
	Fn2144(m, q)
	a = m.M
	d = g
d:
	if d != 0 {
		goto A
	}
	aa = 20198636
B:
	bt = Fn2171(m, c, 20295580, aa)
	a = m.M
	if bt == 0 {
		goto h
	}
	ab = b + 88
	r = *(*int32)(unsafe.Add(a, uint32(ab)))
	ac = 0
	*(*int32)(unsafe.Add(a, uint32(ab))) = ac
	if r == ac {
		goto h
	}
	ad = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ad {
		goto h
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ae
	if ae != 0 {
		goto h
	}
	Fn2144(m, r)
	a = m.M
h:
	if d == 0 {
		goto p
	}
	af = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < af {
		goto p
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ag
	if ag != 0 {
		goto p
	}
	Fn2144(m, d)
	a = m.M
p:
	ah = 0
	if l3 < ah {
		e = ah
		goto e
	}
	ai = Fn1648(m, l3)
	a = m.M
	if ai != 0 {
		e = ai
		goto e
	}
	aj = b + 88
	s = *(*int32)(unsafe.Add(a, uint32(aj)))
	h = 0
	*(*int32)(unsafe.Add(a, uint32(aj))) = h
	if s == h {
		e = h
		goto e
	}
	ak = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ak {
		e = h
		goto e
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = al
	if al != 0 {
		e = h
		goto e
	}
	Fn2144(m, s)
	a = m.M
	e = h
e:
	if e != 0 {
		goto C
	}
	am = 20198636
D:
	bu = Fn2171(m, c, 20288788, am)
	a = m.M
	if bu == 0 {
		goto i
	}
	an = b + 88
	t = *(*int32)(unsafe.Add(a, uint32(an)))
	ao = 0
	*(*int32)(unsafe.Add(a, uint32(an))) = ao
	if t == ao {
		goto i
	}
	ap = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ap {
		goto i
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aq
	if aq != 0 {
		goto i
	}
	Fn2144(m, t)
	a = m.M
i:
	if e == 0 {
		goto q
	}
	ar = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ar {
		goto q
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = as
	if as != 0 {
		goto q
	}
	Fn2144(m, e)
	a = m.M
q:
	at = 0
	if l4 < at {
		f = at
		goto f
	}
	au = Fn1648(m, l4)
	a = m.M
	if au != 0 {
		f = au
		goto f
	}
	av = b + 88
	u = *(*int32)(unsafe.Add(a, uint32(av)))
	i = 0
	*(*int32)(unsafe.Add(a, uint32(av))) = i
	if u == i {
		f = i
		goto f
	}
	aw = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aw {
		f = i
		goto f
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ax
	if ax != 0 {
		f = i
		goto f
	}
	Fn2144(m, u)
	a = m.M
	f = i
f:
	if f != 0 {
		goto E
	}
	ay = 20198636
F:
	bv = Fn2171(m, c, 20288820, ay)
	a = m.M
	if bv == 0 {
		goto j
	}
	az = b + 88
	v = *(*int32)(unsafe.Add(a, uint32(az)))
	aA = 0
	*(*int32)(unsafe.Add(a, uint32(az))) = aA
	if v == aA {
		goto j
	}
	aB = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aB {
		goto j
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aC
	if aC != 0 {
		goto j
	}
	Fn2144(m, v)
	a = m.M
j:
	if f == 0 {
		goto r
	}
	aD = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aD {
		goto r
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aE
	if aE != 0 {
		goto r
	}
	Fn2144(m, f)
	a = m.M
r:
	if l0 == 0 {
		goto b
	}
	bw = Fn2171(m, c, 20289824, l0)
	a = m.M
	if bw == 0 {
		goto k
	}
	aF = b + 88
	w = *(*int32)(unsafe.Add(a, uint32(aF)))
	aG = 0
	*(*int32)(unsafe.Add(a, uint32(aF))) = aG
	if w == aG {
		goto k
	}
	aH = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aH {
		goto k
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aI
	if aI != 0 {
		goto k
	}
	Fn2144(m, w)
	a = m.M
k:
	aJ = 0
	k = Fn4159(m, l0, l1, aJ)
	a = m.M
	if k == aJ {
		goto G
	}
	bx = Fn2171(m, c, 20300620, k)
	a = m.M
	if bx == 0 {
		goto l
	}
	aK = b + 88
	x = *(*int32)(unsafe.Add(a, uint32(aK)))
	aL = 0
	*(*int32)(unsafe.Add(a, uint32(aK))) = aL
	if x == aL {
		goto l
	}
	aM = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aM {
		goto l
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aN
	if aN != 0 {
		goto l
	}
	Fn2144(m, x)
	a = m.M
l:
	aO = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aO {
		goto b
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aP
	if aP == 0 {
		aU = k
		goto x
	}
b:
	by = *(*int32)(unsafe.Add(a, uint32(c+4)))
	bz = *(*int32)(unsafe.Add(a, _consts[68]))
	if by == bz {
		goto g
	}
	bA = m.G0
	z = bA - 16
	m.G0 = z
	aV = Fn2158(m, c, 20294740, z+12)
	a = m.M
	A = *(*int32)(unsafe.Add(a, uint32(z)+12))
	if A == 0 {
		goto s
	}
	aW = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aW {
		goto s
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aX
	if aX != 0 {
		goto s
	}
	Fn2144(m, A)
	a = m.M
s:
	m.G0 = z + 16
	if -1 < aV {
		goto H
	}
	aY = b + 88
	B = *(*int32)(unsafe.Add(a, uint32(aY)))
	aZ = 0
	*(*int32)(unsafe.Add(a, uint32(aY))) = aZ
	if B == aZ {
		goto a
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < a0 {
		goto a
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = a1
	if a1 == 0 {
		J = B
		goto t
	}
a:
	bC = m.G0
	E = bC - 16
	m.G0 = E
	bc = Fn2158(m, c, 20296928, E+12)
	a = m.M
	F = *(*int32)(unsafe.Add(a, uint32(E)+12))
	if F == 0 {
		goto u
	}
	bd = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bd {
		goto u
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = be
	if be != 0 {
		goto u
	}
	Fn2144(m, F)
	a = m.M
u:
	m.G0 = E + 16
	if -1 < bc {
		goto I
	}
	bf = b + 88
	G = *(*int32)(unsafe.Add(a, uint32(bf)))
	bg = 0
	*(*int32)(unsafe.Add(a, uint32(bf))) = bg
	if G == bg {
		goto m
	}
	bh = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bh {
		goto m
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bi
	if bi == 0 {
		bn = G
		goto y
	}
g:
	bo = b + 88
	I = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = c
	if I == 0 {
		goto v
	}
	bp = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bp {
		goto v
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bq
	if bq != 0 {
		goto v
	}
	Fn2144(m, I)
	a = m.M
v:
	return
w:
	Fn2144(m, U)
	a = m.M
	goto c
z:
	bs = Fn2171(m, c, 20293544, j)
	a = m.M
	if bs == 0 {
		goto n
	}
	O = b + 88
	p = *(*int32)(unsafe.Add(a, uint32(O)))
	P = 0
	*(*int32)(unsafe.Add(a, uint32(O))) = P
	if p == P {
		goto n
	}
	Q = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < Q {
		goto n
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = R
	if R != 0 {
		goto n
	}
	Fn2144(m, p)
	a = m.M
n:
	S = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < S {
		goto c
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = T
	if T != 0 {
		goto c
	}
	U = j
	goto w
A:
	aa = d
	goto B
C:
	am = e
	goto D
E:
	ay = f
	goto F
x:
	Fn2144(m, aU)
	a = m.M
	goto b
G:
	aQ = b + 88
	y = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aR = 0
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aR
	if y == aR {
		goto b
	}
	aS = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aS {
		goto b
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aT
	if aT != 0 {
		goto b
	}
	aU = y
	goto x
m:
	*(*int32)(unsafe.Add(a, uint32(b+88))) = c
	return
t:
	Fn2144(m, J)
	a = m.M
	goto a
H:
	if aV != 0 {
		goto a
	}
	l = Fn2152(m, c)
	a = m.M
	if l == 0 {
		goto J
	}
	bB = Fn2171(m, c, 20294740, l)
	a = m.M
	if bB == 0 {
		goto o
	}
	a2 = b + 88
	C = *(*int32)(unsafe.Add(a, uint32(a2)))
	a3 = 0
	*(*int32)(unsafe.Add(a, uint32(a2))) = a3
	if C == a3 {
		goto o
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < a4 {
		goto o
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = a5
	if a5 != 0 {
		goto o
	}
	Fn2144(m, C)
	a = m.M
o:
	a6 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < a6 {
		goto a
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = a7
	if a7 == 0 {
		J = l
		goto t
	}
	goto a
J:
	a8 = b + 88
	D = *(*int32)(unsafe.Add(a, uint32(a8)))
	a9 = 0
	*(*int32)(unsafe.Add(a, uint32(a8))) = a9
	if D == a9 {
		goto a
	}
	ba = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < ba {
		goto a
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bb
	if bb != 0 {
		goto a
	}
	J = D
	goto t
y:
	Fn2144(m, bn)
	a = m.M
	goto g
I:
	if bc != 0 {
		goto g
	}
	bD = Fn2171(m, c, 20296928, 20198636)
	a = m.M
	if bD == 0 {
		goto g
	}
	bj = b + 88
	H = *(*int32)(unsafe.Add(a, uint32(bj)))
	bk = 0
	*(*int32)(unsafe.Add(a, uint32(bj))) = bk
	if H == bk {
		goto m
	}
	bl = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bl {
		goto m
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bm
	if bm != 0 {
		goto g
	}
	bn = H
	goto y
}
func Fn5172(m *base.Module) int32 {
	a := m.M
	var R, bs, q, S, E, ar, F, T, as, at, bt, au, U, av, bu, aw int32
	var f, ax, ay, r, az, bv, bw, aA, bx, aB, aC, aD, G, l, V, by int32
	var aE, W, s, b, h, bz, bA, j, u, i, bB, aF, bC, v, bD, k int32
	var bE, aG, aH, bF, bG, bH, aI, aJ, aK, bI, bJ, w, aL, aM, g, n int32
	var bK, bL, H, aN, aO, aP, aQ, bM, I, J, bN, bO, x, c, X, aR int32
	var Y, Z, bP, bQ, bR, d, bS, bT, aS, aT, bU, bV, bW, aa, ab, bX int32
	var bY, bZ, b0, y, aU, b1, b2, e, aV, aW, b3, aX, b4, ac, b5, b6 int32
	var K, b7, L, b8, aY, N, b9, ad, t, aZ, a0, a1, a2, ae, a3, a4 int32
	var a5, af, a6, a7, ca, z, a8, ag, cb, A, cc, cd, ce, cf, B, cg int32
	var ch, a9, ci, ba, cj, C, ah, ai, bb, aj, bc, o, bd, ck, cl, be int32
	var cm, bf, O, ak, bg, cn, bh, bi, co, al, am, bj, an, P, ao, Q int32
	var ap, cp, bk, bl, bm, cq, bn, bo, cr, bp, cs, bq, ct, cu, cv, aq int32
	var cw, D, br, cx, cy, cz, cA, p int32
	R = 0
	bs = m.G0
	q = bs - 16
	m.G0 = q
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = R
	S = *(*int32)(unsafe.Add(a, _consts[24]))
	if S != 0 {
		aw = S
		goto k
	}
	E = *(*int32)(unsafe.Add(a, _consts[69]))
p:
	ar = -1
	F = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[70])))
	if F == ar {
		at = ar
		goto q
	}
	T = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[70])))
	if T == F {
		goto r
	}
	as = T
s:
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[70]))) = as
	if T != F {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(q+12))) = E
	at = 0
q:
	if -1 < at {
		goto t
	}
	bt = *(*int32)(unsafe.Add(a, _consts[71]))
	p = bt
c:
	m.G0 = q + 16
	return p
k:
	f = *(*int32)(unsafe.Add(a, _consts[72]))
	ax = 0
	*(*int32)(unsafe.Add(a, uint32(f+4))) = ax
	ay = *(*int32)(unsafe.Add(a, uint32(aw+56)))
	if ay == ax {
		O = R
		goto g
	}
	r = ay
u:
	az = int32(*(*int8)(unsafe.Add(a, uint32(r+38))))
	if 2 < az {
		goto v
	}
	if az == 1 {
		goto l
	}
	bv = *(*int32)(unsafe.Add(a, uint32(r+28)))
	bw = *(*int32)(unsafe.Add(a, uint32(r)))
	aA = bw & -2
	bx = *(*int32)(unsafe.Add(a, uint32(aA+120)))
	if uint32(aA+bx<<1+128) <= uint32(bv) {
		goto l
	}
v:
	aB = *(*int32)(unsafe.Add(a, uint32(r+4)))
	if aB != 0 {
		r = aB
		goto u
	}
	O = R
g:
	if S != 0 {
		bh = O
		goto w
	}
	ak = *(*int32)(unsafe.Add(a, uint32(q+12)))
	bg = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[70]))) = bg + -1
	if bg != 1 {
		goto x
	}
	Fn4675(m, ak+114852)
	a = m.M
x:
	cn = int32(*(*uint16)(unsafe.Add(a, uint32(f+4))))
	bh = cn
w:
	bi = bh & 65535
	if bi != 0 {
		goto y
	}
	co = *(*int32)(unsafe.Add(a, _consts[71]))
	p = co
	goto c
t:
	au = *(*int32)(unsafe.Add(a, _consts[73]))
	if au != 0 {
		aw = au
		goto k
	}
	U = *(*int32)(unsafe.Add(a, uint32(q+12)))
	av = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[70]))) = av + -1
	if av != 1 {
		goto z
	}
	Fn4675(m, U+114852)
	a = m.M
z:
	bu = *(*int32)(unsafe.Add(a, _consts[71]))
	p = bu
	goto c
r:
	as = F + 1
	goto s
l:
	aC = f + 6
	aD = 0
	G = aD
	l = r
	V = aD
m:
	by = *(*int32)(unsafe.Add(a, _consts[74]))
	aE = G & 65535
	if by <= aE {
		C = G
		ah = V
		goto A
	}
	W = f + 8 + aE<<3
	*(*int32)(unsafe.Add(a, uint32(W))) = 17503524
	s = *(*int32)(unsafe.Add(a, uint32(l)))
	b = s & -2
	h = 0
	bz = *(*int32)(unsafe.Add(a, uint32(l+12)))
	if bz == h {
		g = h
		goto a
	}
	bA = *(*int32)(unsafe.Add(a, uint32(l+16)))
	if bA == 0 {
		g = h
		goto a
	}
	if uint32(s) < 256 {
		g = h
		goto a
	}
	if s == -842150451 {
		g = h
		goto a
	}
	if s == -572662307 {
		g = h
		goto a
	}
	if s == -33686019 {
		g = h
		goto a
	}
	if 4294967039 < uint32(s) {
		g = h
		goto a
	}
	j = 1
	if uint32(b) < 256 {
		i = j
		goto b
	}
	if b == -842150451 {
		i = j
		goto b
	}
	if b == -572662307 {
		i = j
		goto b
	}
	if b == -33686019 {
		i = j
		goto b
	}
	if 4294967039 < uint32(b) {
		i = j
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if uint32(u) < 256 {
		i = j
		goto b
	}
	if u == -842150451 {
		i = j
		goto b
	}
	if u == -572662307 {
		i = j
		goto b
	}
	if u == -33686019 {
		i = j
		goto b
	}
	i = base.B2i32(4294967039 < uint32(u))
b:
	if i != 0 {
		g = h
		goto a
	}
	bB = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if bB != 20157512 {
		g = h
		goto a
	}
	aF = 0
	bC = *(*int32)(unsafe.Add(a, uint32(l+28)))
	v = bC - b + -128
	if v < aF {
		g = aF
		goto a
	}
	bD = m.G0
	k = bD - 32
	m.G0 = k
	if -1 < v {
		goto B
	}
	bE = *(*int32)(unsafe.Add(a, uint32(b+44)))
	w = bE
h:
	m.G0 = k + 32
	aL = 0
	if aL < w {
		goto C
	}
	aM = aL
D:
	g = aM
a:
	*(*int32)(unsafe.Add(a, uint32(W+4))) = g
	n = *(*int32)(unsafe.Add(a, uint32(b+80)))
	if n == 0 {
		goto d
	}
	bK = *(*int32)(unsafe.Add(a, uint32(n+4)))
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(bK+87))))
	if bL&16 == 0 {
		goto d
	}
	H = *(*int32)(unsafe.Add(a, uint32(n+16)))
	aN = H & 64
	aO = 96
	if H&aO != aO {
		goto E
	}
	if aN != 0 {
		goto F
	}
	aP = 28
G:
	e = n + aP
	aV = 0
H:
	aW = *(*int32)(unsafe.Add(a, _consts[75]))
	b3 = *(*int32)(unsafe.Add(a, uint32(aW+12)))
	aX = m.T0[b3].(func(*base.Module, int32, int32) int32)(m, aW, e)
	a = m.M
	if aX == 0 {
		goto I
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(aX+8)))
	B = b4
i:
	cg = *(*int32)(unsafe.Add(a, _consts[76]))
	ch = *(*int32)(unsafe.Add(a, _consts[77]))
	m.T0[ch].(func(*base.Module, int32, int32))(m, cg, aV)
	a = m.M
	if B == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = B
d:
	a9 = f + 4
	ci = int32(*(*uint16)(unsafe.Add(a, uint32(a9))))
	ba = ci + 1
	*(*uint16)(unsafe.Add(a, uint32(a9))) = uint16(ba)
	cj = int32(*(*uint16)(unsafe.Add(a, uint32(aC))))
	C = ba
	ah = cj
A:
	ai = 65535
	if ah&ai == ai {
		aj = ai
		goto J
	}
	bb = ah + 1
	*(*uint16)(unsafe.Add(a, uint32(aC))) = uint16(bb)
	aj = bb
J:
	bc = *(*int32)(unsafe.Add(a, uint32(l+4)))
	if bc == 0 {
		O = C
		goto g
	}
	o = bc
K:
	bd = int32(*(*int8)(unsafe.Add(a, uint32(o+38))))
	if 2 < bd {
		goto n
	}
	if bd != 1 {
		goto L
	}
	G = C
	l = o
	V = aj
	goto m
M:
	O = C
	goto g
B:
	aG = *(*int32)(unsafe.Add(a, uint32(b+112)))
	if aG == 0 {
		goto N
	}
	aH = *(*int32)(unsafe.Add(a, uint32(aG+68)))
	if aH != 0 {
		bF = Fn4506(m, b, aH, int32(uint32(v)>>1))
		a = m.M
		w = bF
		goto h
	}
N:
	bG = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if bG<<1 <= v {
		w = -1
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = 4294967295
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = -1
	bH = *(*int32)(unsafe.Add(a, uint32(b+44)))
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = bH
	aI = *(*int32)(unsafe.Add(a, uint32(b+92)))
	aJ = aI + 16
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = aJ
	aK = 8
	bI = *(*int32)(unsafe.Add(a, uint32(aI+aK)))
	*(*int32)(unsafe.Add(a, uint32(k)+28)) = aJ + bI
	bJ = Fn927(m, v, k+aK)
	a = m.M
	w = bJ
	goto h
C:
	aM = w
	goto D
E:
	if H&32 == 0 {
		goto O
	}
	if aN != 0 {
		goto P
	}
	aQ = 28
Q:
	I = n + aQ
R:
	J = *(*int32)(unsafe.Add(a, uint32(n+8)))
	if 1073741823 < uint32(J) {
		goto d
	}
	bN = *(*int32)(unsafe.Add(a, _consts[76]))
	bO = *(*int32)(unsafe.Add(a, _consts[78]))
	x = m.T0[bO].(func(*base.Module, int32, int32) int32)(m, bN, J<<2|1)
	a = m.M
	if x == 0 {
		goto d
	}
	if J == 0 {
		goto S
	}
	c = x
	X = I
	aR = J
	Y = I
	Z = I
T:
	switch int32(uint32(H)>>2)&7 + -1 {
	case 0:
		goto U
	case 1:
		goto V
	default:
	}
	bR = *(*int32)(unsafe.Add(a, uint32(Z)))
	d = bR
o:
	if 127 < uint32(d) {
		goto W
	}
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(d)
	y = c + 1
j:
	aU = aR + -1
	if aU != 0 {
		c = y
		X = X + 2
		aR = aU
		Y = Y + 1
		Z = Z + 4
		goto T
	}
	b1 = 0
	*(*uint8)(unsafe.Add(a, uint32(y))) = uint8(b1)
X:
	e = x
	aV = x
	goto H
F:
	aP = 20
	goto G
O:
	bM = *(*int32)(unsafe.Add(a, uint32(n+28)))
	I = bM
	goto R
P:
	aQ = 20
	goto Q
S:
	b2 = 0
	*(*uint8)(unsafe.Add(a, uint32(x))) = uint8(b2)
	goto X
V:
	bQ = int32(*(*uint16)(unsafe.Add(a, uint32(X))))
	d = bQ
	goto o
U:
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	d = bP
	goto o
W:
	if !(2047 < uint32(d)) {
		bS = d&63 | 128
		*(*uint8)(unsafe.Add(a, uint32(c+1))) = uint8(bS)
		bT = int32(uint32(d)>>6) | 192
		*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(bT)
		y = c + 2
		goto j
	}
	if !(65535 < uint32(d)) {
		aS = 63
		aT = 128
		bU = d&aS | aT
		*(*uint8)(unsafe.Add(a, uint32(c+2))) = uint8(bU)
		bV = int32(uint32(d)>>12) | 224
		*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(bV)
		bW = int32(uint32(d)>>6)&aS | aT
		*(*uint8)(unsafe.Add(a, uint32(c+1))) = uint8(bW)
		y = c + 3
		goto j
	}
	aa = 63
	ab = 128
	bX = d&aa | ab
	*(*uint8)(unsafe.Add(a, uint32(c+3))) = uint8(bX)
	bY = int32(uint32(d)>>18) | 240
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(bY)
	bZ = int32(uint32(d)>>6)&aa | ab
	*(*uint8)(unsafe.Add(a, uint32(c+2))) = uint8(bZ)
	b0 = int32(uint32(d)>>12)&aa | ab
	*(*uint8)(unsafe.Add(a, uint32(c+1))) = uint8(b0)
	y = c + 4
	goto j
I:
	ac = 0
	b5 = *(*int32)(unsafe.Add(a, _consts[76]))
	if e&3 == ac {
		t = e
		goto e
	}
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if b6 != 0 {
		goto Y
	}
	a8 = e - e
Z:
	ag = a8 + 1
	cb = *(*int32)(unsafe.Add(a, _consts[78]))
	A = m.T0[cb].(func(*base.Module, int32, int32) int32)(m, b5, ag)
	a = m.M
	if A == 0 {
		B = ac
		goto i
	}
	if ag == 0 {
		goto aa
	}
	base.MemoryCopy(m, A, e, ag)
aa:
	cc = *(*int32)(unsafe.Add(a, _consts[75]))
	cd = Fn4336(m, cc, A, 0)
	a = m.M
	if cd <= -1 {
		goto ab
	}
	B = A
	goto i
f:
	a8 = z - e
	goto Z
e:
	aZ = t + -5
	a0 = t + -4
ac:
	a1 = 4
	a2 = aZ + a1
	ae = a0 + a1
	a3 = *(*int32)(unsafe.Add(a, uint32(ae)))
	a4 = -2139062144
	if (16843008-a3|a3)&a4 == a4 {
		aZ = a2
		a0 = ae
		goto ac
	}
	a5 = a2
	af = ae
ad:
	a6 = 1
	a7 = a5 + a6
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	if ca != 0 {
		a5 = a7
		af = af + a6
		goto ad
	}
	z = a7
	goto f
Y:
	K = e + 1
	if K&3 == 0 {
		t = K
		goto e
	}
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	if b7 == 0 {
		z = K
		goto f
	}
	L = e + 2
	if L&3 == 0 {
		t = L
		goto e
	}
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	if b8 == 0 {
		z = L
		goto f
	}
	aY = 3
	N = e + aY
	if N&aY == 0 {
		t = N
		goto e
	}
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	if b9 == 0 {
		z = N
		goto f
	}
	ad = e + 4
	if ad&3 != 0 {
		z = ad
		goto f
	}
	t = ad
	goto e
ab:
	ce = *(*int32)(unsafe.Add(a, _consts[76]))
	cf = *(*int32)(unsafe.Add(a, _consts[77]))
	m.T0[cf].(func(*base.Module, int32, int32))(m, ce, A)
	a = m.M
	B = ac
	goto i
n:
	bf = *(*int32)(unsafe.Add(a, uint32(o+4)))
	if bf != 0 {
		o = bf
		goto K
	}
	goto M
L:
	ck = *(*int32)(unsafe.Add(a, uint32(o+28)))
	cl = *(*int32)(unsafe.Add(a, uint32(o)))
	be = cl & -2
	cm = *(*int32)(unsafe.Add(a, uint32(be+120)))
	if uint32(ck) < uint32(be+cm<<1+128) {
		goto n
	}
	G = C
	l = o
	V = aj
	goto m
y:
	am = 1000003
	an = 3430008
	ao = bi
	ap = f + 12
	al = am
	bj = an
	P = ao
	Q = ap
ae:
	cp = *(*int32)(unsafe.Add(a, uint32(Q+-4)))
	bk = base.I32_rotl(cp, int32(28))
	bl = -2
	if uint32(bk) < uint32(bl) {
		goto af
	}
	bm = bl
ag:
	cq = *(*int32)(unsafe.Add(a, uint32(Q)))
	bn = (bm ^ bj ^ cq) * al
	bo = P + -1
	if 1 < uint32(P) {
		am = al + P + bo + 82519
		an = bn
		ao = bo
		ap = Q + 8
		al = am
		bj = an
		P = ao
		Q = ap
		goto ae
	}
	cr = int32(*(*uint16)(unsafe.Add(a, uint32(f+6))))
	*(*int32)(unsafe.Add(a, uint32(f))) = bn ^ cr + 97531
	bp = *(*int32)(unsafe.Add(a, _consts[79]))
	cs = *(*int32)(unsafe.Add(a, uint32(bp+12)))
	bq = m.T0[cs].(func(*base.Module, int32, int32) int32)(m, bp, f)
	a = m.M
	if bq == 0 {
		goto ah
	}
	ct = *(*int32)(unsafe.Add(a, uint32(bq+8)))
	p = ct
	goto c
af:
	bm = bk
	goto ag
ah:
	cu = *(*int32)(unsafe.Add(a, _consts[76]))
	cv = int32(*(*uint16)(unsafe.Add(a, uint32(f+4))))
	aq = cv<<3 + 8
	cw = *(*int32)(unsafe.Add(a, _consts[78]))
	D = m.T0[cw].(func(*base.Module, int32, int32) int32)(m, cu, aq)
	a = m.M
	if D == 0 {
		p = 0
		goto c
	}
	if aq == 0 {
		goto ai
	}
	base.MemoryCopy(m, D, f, aq)
ai:
	br = 0
	cx = *(*int32)(unsafe.Add(a, _consts[79]))
	cy = Fn4336(m, cx, D, br)
	a = m.M
	if !(cy <= -1) {
		p = D
		goto c
	}
	cz = *(*int32)(unsafe.Add(a, _consts[76]))
	cA = *(*int32)(unsafe.Add(a, _consts[77]))
	m.T0[cA].(func(*base.Module, int32, int32))(m, cz, D)
	a = m.M
	p = br
	goto c
}
func Fn5209(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ct, cu, o, I, cv, cw, aE, aF, aG, u, v, R, cx, S, aH, T int32
	var e, aI, cy, U, aJ, cz, cA, aK, cB, cC, cD, cE, w, aL, aM, cF int32
	var V, aN, aO, W, aP, aQ, cG, cH, aR, J, cI, c, aS, cJ, cK, p int32
	var cL, x, X, cM, Y, aT, Z, aU, cN, aV, cO, g, aW, aX, cP, aY int32
	var aZ, aa, a0, cQ, ab, k, ac, cR, a1, a2, cS, a3, cT, K, a4, a5 int32
	var cU, a6, cV, a7, a8, a9, cW, ba, bb, ad, bc, cX, ae, af, l, cY int32
	var bd, be, cZ, bf, c0, ag, bg, i, q, bh, bi, c1, y, c2, ah, r int32
	var c3, ai, s, c4, aj, t, c5, ak, al, bj, bk, z, A, c6, L, bl int32
	var bm, bn, bo, bp, bq, f, br, bs, bt, c7, bu, c8, bv, c9, bw, da int32
	var bx, db, by, dc, b, bz, bA, bB, am, N, bC, bD, bE, bF, bG, bH int32
	var B, bI, h, an, bJ, dd, bK, de, ao, bL, df, bM, bN, bO, bP, j int32
	var C, bQ, ap, bR, aq, ar, dg, bS, O, P, as, bT, bU, dh, di, bV int32
	var at, au, dj, bW, bX, D, E, F, bY, bZ, b0, av, aw, b1, b2, Q int32
	var ax, b3, b4, b5, b6, dk, b7, ay, az, dl, b8, b9, aA, G, ca, dm int32
	var dn, aB, n, H, cb, do, cc, dp, cd, dq, ce, dr, aC, cf, ds, cg int32
	var dt, ch, aD, d int32
	var ci, cj, ck, du, dv, cl, cm, cn, co, dw, dx, cp int64
	var dy, cq, cr, cs float64
	_, _, _, _, _ = c2, c3, c4, c5, c6
	ct = 0
	cu = m.G0
	o = cu - 16
	m.G0 = o
	I = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	cv = *(*int32)(unsafe.Add(a, uint32(l2)))
	cw = *(*int32)(unsafe.Add(a, uint32(l2+8)))
	aE = -1
	aF = 12
	aG = *(*int32)(unsafe.Add(a, uint32(l2+aF)))
	u = o + aF
	v = *(*int32)(unsafe.Add(a, _consts[9]))
	R = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[80])))
	if R == ct {
		goto t
	}
	cx = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[80]))) = cx
	e = R
u:
	*(*int64)(unsafe.Add(a, uint32(e+12))) = 8589934592
	aI = 20
	cy = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(e+aI))) = cy
	U = e + 24
	aJ = l0 + 4
	cz = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(U))) = cz & 1048575
	cA = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aK = int32(uint32(cA)>>(uint(aI)%32)) & 2047
	*(*int32)(unsafe.Add(a, uint32(u))) = aK + -1075
	if aK != 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = -1074
w:
	if aG == 0 {
		goto d
	}
	cC = *(*int32)(unsafe.Add(a, uint32(e+20)))
	if cC != 0 {
		goto x
	}
	cD = *(*int32)(unsafe.Add(a, uint32(e+24)))
	if cD == 0 {
		goto y
	}
x:
	cE = *(*int32)(unsafe.Add(a, uint32(u)))
	w = cE - aG
	*(*int32)(unsafe.Add(a, uint32(u))) = w
	if -1075 < w {
		goto d
	}
	aL = -1074
	*(*int32)(unsafe.Add(a, uint32(u))) = aL
	if 4294966190 < uint32(w) {
		V = aL
		goto z
	}
	aM = e + 24
	cF = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = 0
	*(*int32)(unsafe.Add(a, uint32(e+20))) = cF
	V = -1106
z:
	if V == w {
		goto d
	}
	aN = e + 24
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	W = V - w
	aP = int32(uint32(aO) >> (uint(W) % 32))
	*(*int32)(unsafe.Add(a, uint32(aN))) = aP
	aQ = e + 20
	cG = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = int32(int64(aO<<(uint(32-W)%32)) | int64(int32(uint32(cG)>>(uint(W)%32))))
	aR = aP
A:
	if aR != 0 {
		goto B
	}
y:
	*(*int32)(unsafe.Add(a, uint32(e+16))) = 1
B:
	J = e
C:
	if J == 0 {
		d = aE
		goto a
	}
	cI = *(*int32)(unsafe.Add(a, uint32(J+20)))
	c = Fn5206(m, J, 1)
	a = m.M
	if c == 0 {
		d = aE
		goto a
	}
	aS = c + 20
	cJ = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = cJ | 1
	cK = *(*int32)(unsafe.Add(a, uint32(o)+12))
	p = cv + I
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = cK + (p ^ -1)
	cL = 0
	x = *(*int32)(unsafe.Add(a, _consts[9]))
	X = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[80])))
	if X == cL {
		goto D
	}
	cM = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[80]))) = cM
	g = X
E:
	aW = 1
	*(*int32)(unsafe.Add(a, uint32(g+20))) = aW
	*(*int64)(unsafe.Add(a, uint32(g+12))) = 4294967296
	if p < aW {
		goto F
	}
	aX = p & 3
	if aX == 0 {
		aa = g
		goto G
	}
	cP = *(*int32)(unsafe.Add(a, uint32(aX<<2)+uint32(_consts[81])))
	aY = 0
	aZ = Fn5203(m, g, cP, aY)
	a = m.M
	if aZ == aY {
		goto e
	}
	aa = aZ
G:
	a0 = int32(uint32(p) >> 2)
	if a0 == 0 {
		i = aa
		q = c
		goto b
	}
	cQ = *(*int32)(unsafe.Add(a, _consts[9]))
	ab = a0
	k = aa
	ac = cQ + 6160
H:
	if ab&1 != 0 {
		goto I
	}
	K = k
J:
	a4 = int32(uint32(ab) >> 1)
	if a4 != 0 {
		ab = a4
		k = K
		ac = ac + 4
		goto H
	}
	if K == 0 {
		goto e
	}
	i = K
	q = c
b:
	bh = 16
	bi = i + bh
	c1 = *(*int32)(unsafe.Add(a, uint32(bi)))
	y = *(*int32)(unsafe.Add(a, uint32(bi+c1<<2)))
	c2 = base.B2i32(uint32(y) < 65536)
	if uint32(y) < 65536 {
		goto K
	}
	ah = 0
L:
	if uint32(y) < 65536 {
		goto M
	}
	r = y
N:
	c3 = base.B2i32(uint32(r) < 16777216)
	if uint32(r) < 16777216 {
		goto O
	}
	ai = ah
P:
	if uint32(r) < 16777216 {
		goto Q
	}
	s = r
R:
	c4 = base.B2i32(uint32(s) < 268435456)
	if uint32(s) < 268435456 {
		goto S
	}
	aj = ai
T:
	if uint32(s) < 268435456 {
		goto U
	}
	t = s
V:
	c5 = base.B2i32(uint32(t) < 1073741824)
	if uint32(t) < 1073741824 {
		goto W
	}
	ak = aj
X:
	if uint32(t) < 1073741824 {
		goto Y
	}
	al = t
Z:
	if uint32(al) < 1073741824 {
		goto aa
	}
	bj = ak + 1
ab:
	if al < 0 {
		goto ac
	}
	bk = bj
ad:
	z = 0
	A = *(*int32)(unsafe.Add(a, uint32(o)+12))
	c6 = base.B2i32(z < A)
	if z < A {
		goto ae
	}
	L = z - A
af:
	bl = 0
	if bl < L {
		goto ag
	}
	bm = bl
ah:
	bn = (bk - bm + 28) & 31
	if z < A {
		goto ai
	}
	bo = 0
aj:
	bp = bn + bo
	if bp < 1 {
		f = q
		goto ak
	}
	bq = Fn5206(m, q, bp)
	a = m.M
	if bq == 0 {
		goto al
	}
	f = bq
ak:
	br = bn + L
	if br < 1 {
		b = i
		goto i
	}
	bs = Fn5206(m, i, br)
	a = m.M
	if bs != 0 {
		b = bs
		goto i
	}
	bt = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if 8 <= bt {
		aD = f
		goto f
	}
	c7 = *(*int32)(unsafe.Add(a, _consts[9]))
	bu = c7 + bt<<2
	c8 = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(f))) = c8
	*(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[82]))) = f
	d = -1
a:
	m.G0 = o + 16
	return d
t:
	S = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[83])))
	if 288 < uint32((S-v+-6224)>>3+4) {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[83]))) = S + 32
	T = S
an:
	*(*int64)(unsafe.Add(a, uint32(T+4))) = 8589934593
	e = T
	goto u
am:
	aH = Fn2362(m, 32)
	a = m.M
	if aH != 0 {
		T = aH
		goto an
	}
	J = 0
	goto C
v:
	cB = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(U))) = cB | 1048576
	goto w
d:
	cH = *(*int32)(unsafe.Add(a, uint32(e+24)))
	aR = cH
	goto A
f:
	Fn2365(m, aD)
	a = m.M
	d = -1
	goto a
D:
	Y = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[83])))
	if 288 < uint32((Y-x+-6224)>>3+4) {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[83]))) = Y + 32
	Z = Y
ap:
	*(*int64)(unsafe.Add(a, uint32(Z+4))) = 8589934593
	g = Z
	goto E
aq:
	aU = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if 8 <= aU {
		aD = c
		goto f
	}
	cN = *(*int32)(unsafe.Add(a, _consts[9]))
	aV = cN + aU<<2
	cO = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(c))) = cO
	*(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[82]))) = c
	d = -1
	goto a
ao:
	aT = Fn2362(m, 32)
	a = m.M
	if aT == 0 {
		goto aq
	}
	Z = aT
	goto ap
j:
	Fn2365(m, ch)
	a = m.M
	d = -1
	goto a
i:
	bz = 16
	bA = *(*int32)(unsafe.Add(a, uint32(f+bz)))
	bB = b + bz
	am = *(*int32)(unsafe.Add(a, uint32(bB)))
	if bA != am {
		goto ar
	}
	N = am << 2
as:
	bC = *(*int32)(unsafe.Add(a, uint32(f+N+16)))
	bD = *(*int32)(unsafe.Add(a, uint32(bB+N)))
	if bC == bD {
		goto at
	}
	if uint32(bC) < uint32(bD) {
		goto k
	}
	aB = f
l:
	n = aB
	H = -1
g:
	cb = *(*int32)(unsafe.Add(a, uint32(n+4)))
	if cb < 8 {
		goto au
	}
	Fn2365(m, n)
	a = m.M
av:
	if b == 0 {
		goto m
	}
	cd = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if cd < 8 {
		goto aw
	}
	Fn2365(m, b)
	a = m.M
m:
	aC = 0
	if aC < H {
		goto ax
	}
	cf = 0
	if base.B2i32(H == cf)&cI == cf {
		d = aC
		goto a
	}
ax:
	dy = *(*float64)(unsafe.Add(a, uint32(l0)))
	ds = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	cg = ds & 2146435072
	cq = base.F64_reinterpret_i64(base.I64_extend_i32_u(cg+-54525952) << 32)
	if uint32(cg) < 112197632 {
		goto ay
	}
	cr = cq
az:
	dt = *(*int32)(unsafe.Add(a, uint32(l2+12)))
	if dt != 0 {
		goto aA
	}
	cs = cq
aB:
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_add(dy, cs)
	d = aC
	goto a
al:
	bx = *(*int32)(unsafe.Add(a, uint32(i+4)))
	if 8 <= bx {
		ch = i
		goto j
	}
	db = *(*int32)(unsafe.Add(a, _consts[9]))
	by = db + bx<<2
	dc = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(i))) = dc
	*(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[82]))) = i
	d = -1
	goto a
n:
	bv = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if 8 <= bv {
		ch = g
		goto j
	}
	c9 = *(*int32)(unsafe.Add(a, _consts[9]))
	bw = c9 + bv<<2
	da = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(g))) = da
	*(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[82]))) = g
	d = -1
	goto a
F:
	if -1 < p {
		i = g
		q = c
		goto b
	}
	a7 = 0
	a8 = a7 - p
	a9 = a8 & 3
	if a9 == a7 {
		ad = c
		goto aC
	}
	cW = *(*int32)(unsafe.Add(a, uint32(a9<<2)+uint32(_consts[81])))
	ba = 0
	bb = Fn5203(m, c, cW, ba)
	a = m.M
	if bb == ba {
		goto n
	}
	ad = bb
aC:
	bc = a8 >> 2
	if bc == 0 {
		i = g
		q = ad
		goto b
	}
	cX = *(*int32)(unsafe.Add(a, _consts[9]))
	ae = cX + 6160
	af = bc
	l = ad
aD:
	if af&1 != 0 {
		goto aE
	}
	ag = l
aF:
	bg = af >> 1
	if bg != 0 {
		ae = ae + 4
		af = bg
		l = ag
		goto aD
	}
	i = g
	q = ag
	goto b
e:
	a5 = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if 8 <= a5 {
		aD = c
		goto f
	}
	cU = *(*int32)(unsafe.Add(a, _consts[9]))
	a6 = cU + a5<<2
	cV = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(c))) = cV
	*(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[82]))) = c
	d = -1
	goto a
I:
	cR = *(*int32)(unsafe.Add(a, uint32(ac)))
	a1 = Fn5205(m, k, cR)
	a = m.M
	if k == 0 {
		goto o
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(k+4)))
	if a2 < 8 {
		goto aG
	}
	Fn2365(m, k)
	a = m.M
o:
	if a1 == 0 {
		goto e
	}
	K = a1
	goto J
aG:
	cS = *(*int32)(unsafe.Add(a, _consts[9]))
	a3 = cS + a2<<2
	cT = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(k))) = cT
	*(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[82]))) = k
	goto o
aE:
	cY = *(*int32)(unsafe.Add(a, uint32(ae)))
	bd = Fn5205(m, l, cY)
	a = m.M
	be = *(*int32)(unsafe.Add(a, uint32(l+4)))
	if be < 8 {
		goto aH
	}
	Fn2365(m, l)
	a = m.M
aI:
	if bd == 0 {
		goto n
	}
	ag = bd
	goto aF
aH:
	cZ = *(*int32)(unsafe.Add(a, _consts[9]))
	bf = cZ + be<<2
	c0 = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(l))) = c0
	*(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[82]))) = l
	goto aI
K:
	ah = bh
	goto L
M:
	r = y << 16
	goto N
O:
	ai = ah | 8
	goto P
Q:
	s = r << 8
	goto R
S:
	aj = ai | 4
	goto T
U:
	t = s << 4
	goto V
W:
	ak = aj | 2
	goto X
Y:
	al = t << 2
	goto Z
aa:
	bj = 1073741824
	goto ab
ac:
	bk = ak
	goto ad
ae:
	L = z
	goto af
ag:
	bm = L
	goto ah
ai:
	bo = A
	goto aj
k:
	bG = 1
	if bG < I {
		goto aJ
	}
	bH = bG
aK:
	B = 0
	bI = f
aL:
	h = Fn5203(m, bI, 10, 0)
	a = m.M
	if h != 0 {
		goto aM
	}
	an = -1
	if b == 0 {
		d = an
		goto a
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if bJ < 8 {
		goto aN
	}
	Fn2365(m, b)
	a = m.M
	d = an
	goto a
ar:
	bF = -1
	if bF < bA-am {
		n = f
		H = bF
		goto g
	}
	goto k
at:
	bE = N + -4
	if uint32(f+20) < uint32(f+bE+20) {
		N = bE
		goto as
	}
	aB = f
	goto l
aJ:
	bH = I
	goto aK
aO:
	aB = h
	goto l
aM:
	ao = B + 1
	if B < cw {
		goto aP
	}
	bL = ao
aQ:
	df = int32(*(*int8)(unsafe.Add(a, uint32(l1+bL))))
	bM = 16
	bN = *(*int32)(unsafe.Add(a, uint32(h+bM)))
	bO = *(*int32)(unsafe.Add(a, uint32(b+bM)))
	if bN < bO {
		G = 0
		goto c
	}
	bP = 20
	j = h + bP
	C = bO + -1
	bQ = C << 2
	ap = j + bQ
	bR = *(*int32)(unsafe.Add(a, uint32(ap)))
	aq = b + bP
	ar = aq + bQ
	dg = *(*int32)(unsafe.Add(a, uint32(ar)))
	bS = dg + 1
	O = base.I32_div_u_s(bR, bS)
	if uint32(bR) < uint32(bS) {
		E = bN
		F = C
		goto p
	}
	ci = 0
	P = j
	as = aq
	cj = ci
	ck = ci
aR:
	du = int64(*(*uint32)(unsafe.Add(a, uint32(P))))
	dv = int64(*(*uint32)(unsafe.Add(a, uint32(as))))
	cl = dv*base.I64_extend_i32_u(O) + ck
	cm = du - (cj + cl&4294967295)
	*(*uint32)(unsafe.Add(a, uint32(P))) = uint32(cm)
	bT = 4
	cn = 32
	bU = as + bT
	if uint32(bU) <= uint32(ar) {
		P = P + bT
		as = bU
		cj = int64(uint64(cm)>>(uint(cn)%64)) & 1
		ck = int64(uint64(cl) >> (uint(cn) % 64))
		goto aR
	}
	dh = *(*int32)(unsafe.Add(a, uint32(ap)))
	if dh == 0 {
		goto aS
	}
	di = *(*int32)(unsafe.Add(a, uint32(h+16)))
	E = di
	F = C
p:
	bY = *(*int32)(unsafe.Add(a, uint32(b+16)))
	if E != bY {
		goto aT
	}
	bZ = E << 2
	b0 = j + bZ
	av = bZ + b + 16
aU:
	aw = b0 + -4
	b1 = *(*int32)(unsafe.Add(a, uint32(aw)))
	b2 = *(*int32)(unsafe.Add(a, uint32(av)))
	if b1 == b2 {
		goto aV
	}
	if uint32(b2) <= uint32(b1) {
		goto h
	}
	G = O
c:
	ca = df - G + -48
	if ca != 0 {
		n = h
		H = ca
		goto g
	}
	dm = *(*int32)(unsafe.Add(a, uint32(h+20)))
	if dm != 0 {
		goto q
	}
	dn = *(*int32)(unsafe.Add(a, uint32(h+16)))
	if dn != 1 {
		goto q
	}
	n = h
	H = base.B2i32(B+1 < I)
	goto g
aN:
	dd = *(*int32)(unsafe.Add(a, _consts[9]))
	bK = dd + bJ<<2
	de = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b))) = de
	*(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[82]))) = b
	d = an
	goto a
aP:
	bL = B
	goto aQ
aS:
	bV = ap + -4
	if uint32(j) < uint32(bV) {
		goto aW
	}
	D = C
r:
	*(*int32)(unsafe.Add(a, uint32(h+16))) = D
	E = D
	F = D
	goto p
aW:
	at = C
	au = bV
aX:
	dj = *(*int32)(unsafe.Add(a, uint32(au)))
	if dj != 0 {
		D = at
		goto r
	}
	bW = at + -1
	bX = au + -4
	if uint32(j) < uint32(bX) {
		at = bW
		au = bX
		goto aX
	}
	D = bW
	goto r
h:
	Q = j
	ax = aq
	co = 0
aY:
	dw = int64(*(*uint32)(unsafe.Add(a, uint32(Q))))
	dx = int64(*(*uint32)(unsafe.Add(a, uint32(ax))))
	cp = dw - (co + dx)
	*(*uint32)(unsafe.Add(a, uint32(Q))) = uint32(cp)
	b3 = 4
	b4 = ax + b3
	if uint32(b4) <= uint32(ar) {
		Q = Q + b3
		ax = b4
		co = int64(uint64(cp)>>32) & 1
		goto aY
	}
	b5 = O + 1
	b6 = j + F<<2
	dk = *(*int32)(unsafe.Add(a, uint32(b6)))
	if dk != 0 {
		G = b5
		goto c
	}
	b7 = b6 + -4
	if uint32(b7) <= uint32(j) {
		aA = F
		goto s
	}
	ay = b7
	az = F
aZ:
	dl = *(*int32)(unsafe.Add(a, uint32(ay)))
	if dl != 0 {
		aA = az
		goto s
	}
	b8 = az + -1
	b9 = ay + -4
	if uint32(j) < uint32(b9) {
		ay = b9
		az = b8
		goto aZ
	}
	aA = b8
s:
	*(*int32)(unsafe.Add(a, uint32(h+16))) = aA
	G = b5
	goto c
aT:
	if E-bY < 0 {
		G = O
		goto c
	}
	goto h
aV:
	if uint32(j) < uint32(aw) {
		b0 = aw
		av = av + -4
		goto aU
	}
	goto h
q:
	if bH != ao {
		B = ao
		bI = h
		goto aL
	}
	goto aO
au:
	do = *(*int32)(unsafe.Add(a, _consts[9]))
	cc = do + cb<<2
	dp = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(n))) = dp
	*(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[82]))) = n
	goto av
aw:
	dq = *(*int32)(unsafe.Add(a, _consts[9]))
	ce = dq + cd<<2
	dr = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b))) = dr
	*(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[82]))) = b
	goto m
ay:
	cr = float64(4.008336720017946e-292)
	goto az
aA:
	cs = cr
	goto aB
}
func Fn5456(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var cS, b, D, aN, cT, E, cU, U, cV, aO, aP, V, aQ, aR, cW, W int32
	var cX, aS, cY, cZ, c0, c1, X, c2, c3, aT, c4, aU, aV, c5, F, r int32
	var aW, c6, Y, aX, aY, c7, c8, c9, da, aZ, db, dc, dd, v, a0, a1 int32
	var n, a2, de, a3, df, a4, dg, dh, G, a5, a6, H, a7, di, Z, dj int32
	var aa, a8, a9, dk, ba, dl, dm, bb, ab, s, I, ac, o, ad, bc, bd int32
	var J, ae, af, t, K, dn, do, p, ag, L, ah, ai, be, bf, bg, aj int32
	var bh, dp, bi, ak, al, bj, am, N, bk, dq, O, dr, an, ds, bl, bm int32
	var ao, bn, bo, dt, ap, du, bp, dv, dw, dx, dy, aq, dz, dA, bq, ar int32
	var P, as, br, q, bs, bt, dB, at, g, bu, bv, bw, bx, dC, by, h int32
	var dD, bz, bA, bB, dE, dF, bC, bD, bE, bF, au, bG, dG, bH, dH, av int32
	var bI, bJ, bK, dI, dJ, dK, dL, dM, w, bL, bM, dN, dO, dP, dQ, x int32
	var dR, Q, y, dS, bN, dT, bO, bP, z, bQ, dU, dV, dW, dX, R, dY int32
	var dZ, aw, ax, ay, az, d0, bR, bS, bT, bU, bV, bW, c, f, d, i int32
	var d1, d2, bX, d3, bY, bZ, b0, d4, d5, j, d6, d7, d8, d9, ea, eb int32
	var ec, b1, ed, b2, b3, b4, ee, b5, aA, b6, ef, b7, eg, A, b8, eh int32
	var k, ei, ej, ek, el, em, en, eo, b9, ep, ca, cb, cc, eq, cd, aB int32
	var ce, er, cf, es, B, et, eu, cg, ch, ci, ev, aC, cj, ck, ew, ex int32
	var ey, aD, cl, cm, aE, aF, cn, u, aG, aH, co, cp, cq, cr, cs, aI int32
	var ct, ez, cu, cv, aJ, S, cw, cx, eA, cy, l, eB, eC, eD, eE, eF int32
	var eG, eH, cz, eI, cA, cB, cC, eJ, cD, aK, cE, eK, cF, eL, C, eM int32
	var eN, cG, cH, cI, T, aL, cJ, cK, cL, cM, eO, eP, eQ, eR, cN, eS int32
	var eT, eU, cO, aM, cP, cQ, cR, eV, eW, e int32
	_, _, _, _, _, _, _, _, _ = c1, dd, dy, dQ, eg, es, eL, eN, eO
	cS = m.G0
	b = cS - 32
	m.G0 = b
	D = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	aN = 20434968
	cT = m.G0
	E = cT - 16
	m.G0 = E
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(D+85))))
	if cU&2 == 0 {
		goto n
	}
	U = *(*int32)(unsafe.Add(a, uint32(D+448)))
	if U == 0 {
		goto Q
	}
	cV = *(*int32)(unsafe.Add(a, uint32(U+44)))
	if cV == aN {
		X = U
		goto o
	}
Q:
	aO = *(*int32)(unsafe.Add(a, uint32(D+172)))
	aP = *(*int32)(unsafe.Add(a, uint32(aO+8)))
	if aP < 2 {
		goto n
	}
	V = aO + 20
	aQ = aP + -1
R:
	aR = *(*int32)(unsafe.Add(a, uint32(V)))
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(aR+85))))
	if cW&2 == 0 {
		goto p
	}
	W = *(*int32)(unsafe.Add(a, uint32(aR+448)))
	if W == 0 {
		goto p
	}
	cX = *(*int32)(unsafe.Add(a, uint32(W+44)))
	if cX == aN {
		X = W
		goto o
	}
p:
	aS = aQ + -1
	if aS != 0 {
		V = V + 4
		aQ = aS
		goto R
	}
n:
	cY = *(*int32)(unsafe.Add(a, uint32(D+12)))
	*(*int32)(unsafe.Add(a, uint32(E))) = cY
	cZ = 0
	c0 = *(*int32)(unsafe.Add(a, _consts[33]))
	c1 = Fn4103(m, c0, 16923199, E)
	a = m.M
	X = cZ
o:
	m.G0 = E + 16
	c2 = *(*int32)(unsafe.Add(a, uint32(X+12)))
	c3 = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	aT = *(*int32)(unsafe.Add(a, uint32(c3+48)))
	if aT != 0 {
		goto S
	}
	aU = 0
T:
	if aU == 0 {
		goto U
	}
	aV = *(*int32)(unsafe.Add(a, _consts[84]))
	c5 = m.G0
	F = c5 - 16
	m.G0 = F
	r = Fn507(m, l1)
	a = m.M
	if r != 0 {
		goto V
	}
	n = -1
i:
	m.G0 = F + 16
	if n != -1 {
		goto W
	}
	a2 = 0
	de = *(*int32)(unsafe.Add(a, _consts[24]))
	a3 = *(*int32)(unsafe.Add(a, uint32(de+88)))
	if a3 == a2 {
		a4 = a2
		goto X
	}
	df = *(*int32)(unsafe.Add(a, uint32(a3+4)))
	a4 = df
X:
	if a4 != 0 {
		e = -1
		goto a
	}
Y:
	bO = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	bP = bO + n
	if bP < 0 {
		goto Z
	}
	z = bP
	bQ = bO
aa:
	if z < bQ {
		goto ab
	}
Z:
	dU = *(*int32)(unsafe.Add(a, _consts[84]))
	Fn4116(m, dU, 16929287)
	a = m.M
	e = -1
a:
	m.G0 = b + 32
	return e
b:
	if f == 0 {
		goto ac
	}
	if f == d {
		goto q
	}
ac:
	d1 = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	if d1 < 1 {
		goto q
	}
	d2 = *(*int32)(unsafe.Add(a, _consts[85]))
	Fn4116(m, d2, 16811542)
	a = m.M
	e = -1
	goto a
r:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bS
	c = bT
	f = bU
	d = bV
	i = bW
	goto b
s:
	d0 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	bR = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if bR <= d0 {
		c = aw
		f = ax
		d = ay
		i = az
		goto b
	}
	bS = bR
	bT = aw
	bU = ax
	bV = ay
	bW = az
	goto r
ab:
	if l2 == 0 {
		goto ad
	}
	dV = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	dW = *(*int32)(unsafe.Add(a, uint32(dV+12)))
	dX = m.T0[dW].(func(*base.Module, int32, int32, int32) int32)(m, l0, z, l2)
	a = m.M
	e = dX
	goto a
U:
	dh = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if dh != 20214992 {
		goto ae
	}
	G = -1
	a5 = b + 28
	a6 = b + 24
	H = b + 20
	a7 = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	if a7 != 20198636 {
		goto af
	}
	aa = 1
ag:
	*(*int32)(unsafe.Add(a, uint32(H))) = aa
	a8 = aa
ah:
	a9 = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if a9 != 20198636 {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = a8 >> 31 & 2147483647
aj:
	ba = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	if ba != 20198636 {
		goto ak
	}
	dl = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = dl>>31 ^ 2147483647
al:
	ab = 0
t:
	if ab < 0 {
		e = G
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	I = b + 28
	ac = b + 24
	o = *(*int32)(unsafe.Add(a, uint32(b)+20))
	ad = *(*int32)(unsafe.Add(a, uint32(I)))
	if -1 < ad {
		goto am
	}
	bc = ad + s
	*(*int32)(unsafe.Add(a, uint32(I))) = bc
	if -1 < bc {
		goto u
	}
	bd = o >> 31
an:
	*(*int32)(unsafe.Add(a, uint32(I))) = bd
u:
	J = *(*int32)(unsafe.Add(a, uint32(ac)))
	if -1 < J {
		goto ao
	}
	ae = J + s
	*(*int32)(unsafe.Add(a, uint32(ac))) = ae
	if -1 < ae {
		t = ae
		goto v
	}
	af = o >> 31
ap:
	*(*int32)(unsafe.Add(a, uint32(ac))) = af
	t = af
v:
	K = *(*int32)(unsafe.Add(a, uint32(I)))
	if -1 < o {
		goto aq
	}
	if t < K {
		goto ar
	}
	p = 0
j:
	if l2 == 0 {
		x = 0
		goto w
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	L = *(*int32)(unsafe.Add(a, uint32(c2)))
	if ag == L {
		goto as
	}
	ah = *(*int32)(unsafe.Add(a, uint32(ag+172)))
	if ah != 0 {
		goto at
	}
	ai = ag
au:
	if ai != L {
		goto av
	}
	al = 1
x:
	if al == 0 {
		goto aw
	}
as:
	bj = l2 + 8
	am = *(*int32)(unsafe.Add(a, uint32(bj)))
	if l0 != l2 {
		goto ax
	}
	N = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	bk = 20434968
	dq = m.G0
	O = dq - 16
	m.G0 = O
	dr = int32(*(*uint8)(unsafe.Add(a, uint32(N+85))))
	if dr&2 == 0 {
		goto y
	}
	an = *(*int32)(unsafe.Add(a, uint32(N+448)))
	if an == 0 {
		goto ay
	}
	ds = *(*int32)(unsafe.Add(a, uint32(an+44)))
	if ds == bk {
		aq = an
		goto z
	}
ay:
	bl = *(*int32)(unsafe.Add(a, uint32(N+172)))
	bm = *(*int32)(unsafe.Add(a, uint32(bl+8)))
	if bm < 2 {
		goto y
	}
	ao = bl + 20
	bn = bm + -1
az:
	bo = *(*int32)(unsafe.Add(a, uint32(ao)))
	dt = int32(*(*uint8)(unsafe.Add(a, uint32(bo+85))))
	if dt&2 == 0 {
		goto A
	}
	ap = *(*int32)(unsafe.Add(a, uint32(bo+448)))
	if ap == 0 {
		goto A
	}
	du = *(*int32)(unsafe.Add(a, uint32(ap+44)))
	if du == bk {
		aq = ap
		goto z
	}
A:
	bp = bn + -1
	if bp != 0 {
		ao = ao + 4
		bn = bp
		goto az
	}
y:
	dv = *(*int32)(unsafe.Add(a, uint32(N+12)))
	*(*int32)(unsafe.Add(a, uint32(O))) = dv
	dw = 0
	dx = *(*int32)(unsafe.Add(a, _consts[33]))
	dy = Fn4103(m, dx, 16923199, O)
	a = m.M
	aq = dw
z:
	m.G0 = O + 16
	dz = *(*int32)(unsafe.Add(a, uint32(aq+12)))
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	bq = 0
	if bq < am {
		goto aA
	}
	ar = bq
aB:
	P = *(*int32)(unsafe.Add(a, uint32(bj)))
	if ar < P {
		goto aC
	}
	as = P
aD:
	br = P & (P >> 31)
	q = as - br
	bs = *(*int32)(unsafe.Add(a, uint32(l2+20)))
	if -1 < q {
		goto aE
	}
	Fn4147(m, 16961284, 807)
	a = m.M
	h = 0
B:
	if h == 0 {
		e = G
		goto a
	}
	if as < 1 {
		goto C
	}
	dD = *(*int32)(unsafe.Add(a, uint32(l2+20)))
	bz = *(*int32)(unsafe.Add(a, uint32(dD+4)))
	bA = bz * q
	if bA == 0 {
		goto C
	}
	bB = 12
	dE = *(*int32)(unsafe.Add(a, uint32(h+bB)))
	dF = *(*int32)(unsafe.Add(a, uint32(l2+bB)))
	base.MemoryCopy(m, dE, dF+bz*br, bA)
C:
	bC = *(*int32)(unsafe.Add(a, _consts[9]))
	bD = *(*int32)(unsafe.Add(a, uint32(bC+3836)))
	bE = bD + 4
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	au = h + -8
	*(*int32)(unsafe.Add(a, uint32(bF))) = au
	bG = h + -4
	dG = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bF | dG&3
	bH = bC + 3824
	dH = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = dH + 1
	*(*int32)(unsafe.Add(a, uint32(au))) = bD
	*(*int32)(unsafe.Add(a, uint32(bE))) = au
	av = Fn5456(m, l0, l1, h)
	a = m.M
	bI = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bI {
		e = av
		goto a
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bJ
	if bJ != 0 {
		e = av
		goto a
	}
	Fn2144(m, h)
	a = m.M
	e = av
	goto a
S:
	c4 = *(*int32)(unsafe.Add(a, uint32(aT+132)))
	aU = base.B2i32(c4 != 0)
	goto T
W:
	if n < 0 {
		goto Y
	}
	dg = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	z = n
	bQ = dg
	goto aa
V:
	aW = Fn1656(m, r)
	a = m.M
	if aW != -1 {
		v = aW
		goto D
	}
	c6 = 0
	Y = *(*int32)(unsafe.Add(a, _consts[24]))
	aX = *(*int32)(unsafe.Add(a, uint32(Y+88)))
	if aX == c6 {
		goto c
	}
	aY = *(*int32)(unsafe.Add(a, uint32(aX+4)))
	if aY == 0 {
		goto c
	}
	c7 = 0
	c8 = *(*int32)(unsafe.Add(a, _consts[2]))
	c9 = Fn4118(m, aY, c8)
	a = m.M
	if c9 == c7 {
		goto c
	}
	Fn4109(m, Y)
	a = m.M
	if aV != 0 {
		goto aF
	}
	da = *(*int32)(unsafe.Add(a, uint32(r+8)))
	if da&3 == 2 {
		goto aG
	}
	aZ = 2147483647
aH:
	v = aZ
D:
	a0 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < a0 {
		n = v
		goto i
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = a1
	if a1 != 0 {
		n = v
		goto i
	}
	Fn2144(m, r)
	a = m.M
	n = v
	goto i
c:
	v = -1
	goto D
aF:
	db = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	dc = *(*int32)(unsafe.Add(a, uint32(db+12)))
	*(*int32)(unsafe.Add(a, uint32(F))) = dc
	dd = Fn4108(m, Y, aV, 16871016, F)
	a = m.M
	goto c
aG:
	aZ = -2147483648
	goto aH
ae:
	dT = *(*int32)(unsafe.Add(a, _consts[33]))
	Fn4116(m, dT, 16811424)
	a = m.M
	e = -1
	goto a
E:
	ab = bb
	goto t
af:
	di = Fn3784(m, a7, H)
	a = m.M
	if di == 0 {
		bb = -1
		goto E
	}
	Z = *(*int32)(unsafe.Add(a, uint32(H)))
	if Z == -2147483648 {
		aa = -2147483647
		goto ag
	}
	if Z != 0 {
		a8 = Z
		goto ah
	}
	dj = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4116(m, dj, 16875844)
	a = m.M
	ab = -1
	goto t
F:
	bb = -1
	goto E
ai:
	dk = Fn3784(m, a9, a5)
	a = m.M
	if dk == 0 {
		goto F
	}
	goto aj
ak:
	dm = Fn3784(m, ba, a6)
	a = m.M
	if dm != 0 {
		goto al
	}
	goto F
am:
	if ad < s {
		goto u
	}
	bd = o>>31 + s
	goto an
ao:
	if J < s {
		t = J
		goto v
	}
	af = o>>31 + s
	goto ap
aq:
	if K < t {
		goto aI
	}
	p = 0
	goto j
ar:
	dn = base.I32_div_s(K+(t^-1), 0-o)
	p = dn + 1
	goto j
aI:
	do = base.I32_div_s(t+(K^-1), o)
	p = do + 1
	goto j
w:
	dR = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	Q = *(*int32)(unsafe.Add(a, uint32(dR+4)))
	y = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if 1 <= y {
		aw = Q
		ax = x
		ay = p
		az = y
		goto s
	}
	if y <= -1 {
		goto aJ
	}
	c = Q
	f = x
	d = p
	i = 0
	goto b
aw:
	dN = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	dO = *(*int32)(unsafe.Add(a, uint32(dN+12)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = dO
	dP = *(*int32)(unsafe.Add(a, _consts[33]))
	dQ = Fn4103(m, dP, 16936499, b+16)
	a = m.M
	e = G
	goto a
k:
	al = ak
	goto x
at:
	bf = 0
	bg = *(*int32)(unsafe.Add(a, uint32(ah+8)))
	if bg < 1 {
		ak = bf
		goto k
	}
	aj = ah + 16
	bh = bg
aK:
	dp = *(*int32)(unsafe.Add(a, uint32(aj)))
	if dp == L {
		goto aL
	}
	bi = bh + -1
	if bi == 0 {
		ak = bf
		goto k
	}
	aj = aj + 4
	bh = bi
	goto aK
aM:
	ak = base.B2i32(L == 20217688)
	goto k
av:
	be = *(*int32)(unsafe.Add(a, uint32(ai+128)))
	if be != 0 {
		ai = be
		goto au
	}
	goto aM
aL:
	al = 1
	goto x
ax:
	bK = 20
	dI = *(*int32)(unsafe.Add(a, uint32(l2+bK)))
	dJ = *(*int32)(unsafe.Add(a, uint32(l0+bK)))
	if dI == dJ {
		x = am
		goto w
	}
	dK = 0
	dL = *(*int32)(unsafe.Add(a, _consts[33]))
	dM = *(*int32)(unsafe.Add(a, _consts[24]))
	w = Fn3052(m, 16885718)
	a = m.M
	if w == dK {
		goto l
	}
	Fn4107(m, dM, dL, w)
	a = m.M
	bL = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bL {
		goto l
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bM
	if bM != 0 {
		goto l
	}
	Fn2144(m, w)
	a = m.M
l:
	e = G
	goto a
aA:
	ar = am
	goto aB
aC:
	as = ar
	goto aD
aE:
	bt = *(*int32)(unsafe.Add(a, uint32(bs+4)))
	dB = base.I32_div_s(int32(2147483647), bt)
	if dB < q {
		goto d
	}
	at = 0
	g = Fn2624(m, dA, at)
	a = m.M
	if g == at {
		by = at
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(g+24))) = 0
	*(*int32)(unsafe.Add(a, uint32(g+16))) = q
	*(*int32)(unsafe.Add(a, uint32(g+20))) = bs
	*(*int32)(unsafe.Add(a, uint32(g+8))) = q
	if q != 0 {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(g+12))) = 0
aO:
	*(*int32)(unsafe.Add(a, uint32(g+28))) = 0
	h = g
	goto B
G:
	h = by
	goto B
d:
	dC = Fn4137(m)
	a = m.M
	by = dC
	goto G
aN:
	bu = bt * q
	if -1 < bu {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(g+12))) = 0
aQ:
	bw = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bw {
		goto d
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bx
	if bx != 0 {
		goto d
	}
	Fn2144(m, g)
	a = m.M
	goto d
aP:
	bv = Fn2362(m, bu)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g+12))) = bv
	if bv != 0 {
		goto aO
	}
	goto aQ
aJ:
	dS = *(*int32)(unsafe.Add(a, uint32(b)+24))
	bN = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if dS <= bN {
		c = Q
		f = x
		d = p
		i = y
		goto b
	}
	bS = bN
	bT = Q
	bU = x
	bV = p
	bW = y
	goto r
ad:
	R = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = z + R
	dY = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	dZ = *(*int32)(unsafe.Add(a, uint32(dY+4)))
	aw = dZ
	ax = 0
	ay = R
	az = R
	goto s
q:
	if i != 1 {
		goto aR
	}
	if d <= f {
		goto aS
	}
	bX = l0 + 8
	d3 = *(*int32)(unsafe.Add(a, uint32(bX)))
	bY = *(*int32)(unsafe.Add(a, uint32(b)+24))
	bZ = (d3 - bY) * c
	if bZ == 0 {
		goto aT
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	d4 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	base.MemoryCopy(m, b0+(d4+f)*c, b0+bY*c, bZ)
aT:
	d5 = *(*int32)(unsafe.Add(a, uint32(bX)))
	j = f - d + d5
	d6 = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	if d6 < 1 {
		goto H
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if j == d7 {
		goto H
	}
	d8 = *(*int32)(unsafe.Add(a, _consts[85]))
	Fn4116(m, d8, 16811542)
	a = m.M
	A = -1
e:
	if 0 <= A {
		goto f
	}
	e = -1
	goto a
aR:
	if f != 0 {
		goto aU
	}
	aD = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if i <= -1 {
		goto aV
	}
	aE = aD
	aF = i
aW:
	if d < 1 {
		cu = aE
		cv = aF
		goto aX
	}
	cn = 0
	u = aE
	aG = cn
	aH = aF
aY:
	co = -1
	cp = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if uint32(aH+u) < uint32(cp) {
		goto aZ
	}
	cq = cp + (u ^ co)
a0:
	cr = cq * c
	if cr == 0 {
		goto a1
	}
	cs = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	base.MemoryCopy(m, cs+(u+aG)*c, cs+(u+1)*c, cr)
a1:
	aI = *(*int32)(unsafe.Add(a, uint32(b)+20))
	ct = aG + -1
	if cn-d != ct {
		u = aI + u
		aG = ct
		aH = aI
		goto aY
	}
	ez = *(*int32)(unsafe.Add(a, uint32(b)+28))
	cu = ez
	cv = aI
aX:
	aJ = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	S = cv*d + cu
	if uint32(aJ) <= uint32(S) {
		cy = aJ
		goto a2
	}
	cw = (aJ - S) * c
	if cw == 0 {
		goto a3
	}
	cx = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	base.MemoryCopy(m, cx+(S-d)*c, cx+S*c, cw)
a3:
	eA = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	cy = eA
a2:
	l = cy - d
	eB = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	if eB < 1 {
		goto I
	}
	eC = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if l == eC {
		goto I
	}
	eD = *(*int32)(unsafe.Add(a, _consts[85]))
	Fn4116(m, eD, 16811542)
	a = m.M
	C = -1
g:
	e = C
	goto a
f:
	aC = 0
	if f < 1 {
		e = aC
		goto a
	}
	cj = c * f
	if cj == 0 {
		e = aC
		goto a
	}
	ck = 12
	ew = *(*int32)(unsafe.Add(a, uint32(l0+ck)))
	ex = *(*int32)(unsafe.Add(a, uint32(b)+28))
	ey = *(*int32)(unsafe.Add(a, uint32(l2+ck)))
	base.MemoryCopy(m, ew+ex*c, ey, cj)
	e = aC
	goto a
aS:
	if f <= d {
		goto f
	}
	b8 = l0 + 8
	eh = *(*int32)(unsafe.Add(a, uint32(b8)))
	k = f - d + eh
	ei = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	if ei < 1 {
		goto J
	}
	ej = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if k == ej {
		goto J
	}
	ek = *(*int32)(unsafe.Add(a, _consts[85]))
	Fn4116(m, ek, 16811542)
	a = m.M
	B = -1
h:
	if 0 <= B {
		goto a4
	}
	e = -1
	goto a
H:
	d9 = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if d9 < j {
		goto K
	}
	ea = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if j+16 <= ea {
		goto K
	}
	eb = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if eb != 0 {
		*(*int32)(unsafe.Add(a, uint32(l0+8))) = j
		A = 0
		goto e
	}
K:
	if j == 0 {
		ec = *(*int32)(unsafe.Add(a, uint32(l0+12)))
		Fn2365(m, ec)
		a = m.M
		b1 = 0
		*(*int32)(unsafe.Add(a, uint32(l0+16))) = b1
		*(*int64)(unsafe.Add(a, uint32(l0+8))) = 0
		A = b1
		goto e
	}
	ed = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	b2 = 4
	b3 = *(*int32)(unsafe.Add(a, uint32(ed+b2)))
	b4 = 7
	ee = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if b4 < ee {
		goto a5
	}
	b5 = 3
a6:
	aA = j>>(uint(b2)%32) + j + b5
	if base.I32_wrap_i64(int64(uint64(base.I64_extend_i32_u(b3)*base.I64_extend_i32_u(aA))>>32)) != 0 {
		goto L
	}
	b6 = aA * b3
	if b6 < 0 {
		goto L
	}
	ef = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	b7 = Fn2364(m, ef, b6)
	a = m.M
	if b7 != 0 {
		goto a7
	}
L:
	eg = Fn4137(m)
	a = m.M
	A = -1
	goto e
a7:
	*(*int32)(unsafe.Add(a, uint32(l0+16))) = aA
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = j
	*(*int32)(unsafe.Add(a, uint32(l0+12))) = b7
	A = 0
	goto e
a5:
	b5 = b4
	goto a6
a4:
	et = *(*int32)(unsafe.Add(a, uint32(b8)))
	eu = *(*int32)(unsafe.Add(a, uint32(b)+28))
	cg = eu + f
	ch = (et - cg) * c
	if ch == 0 {
		goto f
	}
	ci = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	ev = *(*int32)(unsafe.Add(a, uint32(b)+24))
	base.MemoryCopy(m, ci+cg*c, ci+ev*c, ch)
	goto f
J:
	el = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if el < k {
		goto M
	}
	em = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if k+16 <= em {
		goto M
	}
	en = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if en != 0 {
		*(*int32)(unsafe.Add(a, uint32(l0+8))) = k
		B = 0
		goto h
	}
M:
	if k == 0 {
		eo = *(*int32)(unsafe.Add(a, uint32(l0+12)))
		Fn2365(m, eo)
		a = m.M
		b9 = 0
		*(*int32)(unsafe.Add(a, uint32(l0+16))) = b9
		*(*int64)(unsafe.Add(a, uint32(l0+8))) = 0
		B = b9
		goto h
	}
	ep = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	ca = 4
	cb = *(*int32)(unsafe.Add(a, uint32(ep+ca)))
	cc = 7
	eq = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if cc < eq {
		goto a8
	}
	cd = 3
a9:
	aB = k>>(uint(ca)%32) + k + cd
	if base.I32_wrap_i64(int64(uint64(base.I64_extend_i32_u(cb)*base.I64_extend_i32_u(aB))>>32)) != 0 {
		goto N
	}
	ce = aB * cb
	if ce < 0 {
		goto N
	}
	er = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	cf = Fn2364(m, er, ce)
	a = m.M
	if cf != 0 {
		goto ba
	}
N:
	es = Fn4137(m)
	a = m.M
	B = -1
	goto h
ba:
	*(*int32)(unsafe.Add(a, uint32(l0+16))) = aB
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = k
	*(*int32)(unsafe.Add(a, uint32(l0+12))) = cf
	B = 0
	goto h
a8:
	cd = cc
	goto a9
aU:
	if f == d {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = d
	eM = *(*int32)(unsafe.Add(a, _consts[0]))
	eN = Fn4103(m, eM, 16942358, b)
	a = m.M
	e = -1
	goto a
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aD + 1
	cl = 0 - i
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cl
	cm = aD + i*(d+-1)
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = cm
	aE = cm
	aF = cl
	goto aW
aZ:
	cq = aH + co
	goto a0
I:
	eE = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if eE < l {
		goto O
	}
	eF = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if l+16 <= eF {
		goto O
	}
	eG = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if eG != 0 {
		*(*int32)(unsafe.Add(a, uint32(l0+8))) = l
		C = 0
		goto g
	}
O:
	if l == 0 {
		eH = *(*int32)(unsafe.Add(a, uint32(l0+12)))
		Fn2365(m, eH)
		a = m.M
		cz = 0
		*(*int32)(unsafe.Add(a, uint32(l0+16))) = cz
		*(*int64)(unsafe.Add(a, uint32(l0+8))) = 0
		C = cz
		goto g
	}
	eI = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	cA = 4
	cB = *(*int32)(unsafe.Add(a, uint32(eI+cA)))
	cC = 7
	eJ = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if cC < eJ {
		goto bc
	}
	cD = 3
bd:
	aK = l>>(uint(cA)%32) + l + cD
	if base.I32_wrap_i64(int64(uint64(base.I64_extend_i32_u(cB)*base.I64_extend_i32_u(aK))>>32)) != 0 {
		goto P
	}
	cE = aK * cB
	if cE < 0 {
		goto P
	}
	eK = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	cF = Fn2364(m, eK, cE)
	a = m.M
	if cF != 0 {
		goto be
	}
P:
	eL = Fn4137(m)
	a = m.M
	C = -1
	goto g
be:
	*(*int32)(unsafe.Add(a, uint32(l0+16))) = aK
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = l
	*(*int32)(unsafe.Add(a, uint32(l0+12))) = cF
	C = 0
	goto g
bc:
	cD = cC
	goto bd
bb:
	if d < 1 {
		goto m
	}
	cG = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if d == 1 {
		cP = cG
		cQ = 0
		goto bf
	}
	cH = 1
	cI = 0
	T = cI
	aL = cG
	cJ = cI
bg:
	cK = 12
	cL = l0 + cK
	cM = l2 + cK
	eO = base.B2i32(c == 0)
	if c == 0 {
		goto bh
	}
	eP = *(*int32)(unsafe.Add(a, uint32(cL)))
	eQ = *(*int32)(unsafe.Add(a, uint32(cM)))
	base.MemoryCopy(m, eP+aL*c, eQ+T, c)
bh:
	eR = *(*int32)(unsafe.Add(a, uint32(b)+20))
	cN = eR + aL
	if c == 0 {
		goto bi
	}
	eS = *(*int32)(unsafe.Add(a, uint32(cL)))
	eT = *(*int32)(unsafe.Add(a, uint32(cM)))
	base.MemoryCopy(m, eS+cN*c, eT+c+T, c)
bi:
	eU = *(*int32)(unsafe.Add(a, uint32(b)+20))
	cO = eU + cN
	aM = cJ + 2
	if d&2147483646 != aM {
		T = T + c<<(uint(cH)%32)
		aL = cO
		cJ = aM
		goto bg
	}
	if d&cH == 0 {
		goto m
	}
	cP = cO
	cQ = aM
bf:
	if c == 0 {
		goto m
	}
	cR = 12
	eV = *(*int32)(unsafe.Add(a, uint32(l0+cR)))
	eW = *(*int32)(unsafe.Add(a, uint32(l2+cR)))
	base.MemoryCopy(m, eV+cP*c, eW+cQ*c, c)
m:
	e = 0
	goto a
}
func Fn5516(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b6, e, d, b7, b8, at, au, av, b9, aw, ca, ax, ay, az, cb, f int32
	var cc, cd, aA, aB, aC, A, l, ce, cf, aD, aE, T, cg, ch, ci, cj int32
	var ck, cl, aF, aG, cm, aH, cn, aI, aJ, aK, co, g, cp, cq, aL, aM int32
	var aN, B, n, cr, cs, aO, aP, U, ct, C, s, aQ, cu, cv, cw, cx int32
	var D, aR, cy, V, cz, cA, aS, W, X, t, aT, cB, cC, cD, cE, E int32
	var aU, cF, Y, cG, cH, cI, aV, Z, u, aW, cJ, cK, cL, cM, F, aX int32
	var cN, aa, cO, cP, cQ, aY, ab, aZ, a0, a1, a2, a3, cR, a4, cS, a5 int32
	var a6, a7, cT, h, cU, cV, a8, a9, ba, G, o, cW, cX, bb, bc, ac int32
	var bd, cY, cZ, be, bf, c0, bg, c1, bh, bi, bj, c2, i, c3, c4, bk int32
	var bl, bm, H, p, c5, c6, bn, bo, ad, c7, I, v, bp, c8, c9, da int32
	var db, J, bq, dc, ae, dd, de, br, af, ag, df, dg, dh, di, bs, dj int32
	var K, w, bt, dk, dl, dm, dn, L, bu, do, ah, dp, dq, bv, ai, aj int32
	var x, bw, dr, ds, dt, du, N, bx, dv, ak, dw, dx, dy, by, al, bz int32
	var dz, dA, y, bA, dB, dC, dD, dE, O, bB, dF, am, dG, dH, dI, bC int32
	var an, bD, bE, bF, dJ, bG, dK, bH, bI, bJ, dL, j, dM, dN, bK, bL int32
	var bM, P, q, dO, dP, bN, bO, ao, bP, bQ, bR, dQ, bS, dR, bT, bU int32
	var bV, dS, k, dT, dU, bW, bX, bY, Q, r, dV, dW, bZ, b0, ap, b1 int32
	var dX, dY, R, z, b2, dZ, d0, d1, d2, S, b3, d3, aq, d4, d5, b4 int32
	var ar, as, d6, d7, d8, d9, ea, b5, c, b int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = cv, cz, cC, cH, cK, cP, c9, dd, dl, dp, ds, dx, dC, dH, d0, d4
	_, _ = d8, ea
	b6 = m.G0
	e = b6 - 80
	m.G0 = e
	d = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	b7 = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	switch b7 {
	case 0:
		goto Z
	case 1:
		goto p
	case 2:
		goto aa
	case 3:
		goto q
	case 4:
		goto ab
	case 5:
		goto ac
	case 6:
		goto ad
	case 7:
		goto ae
	case 8:
		goto af
	default:
	}
c:
	b = 0
a:
	m.G0 = e + 80
	return b
b:
	*(*int32)(unsafe.Add(a, uint32(l0+20))) = c
	goto c
ag:
	if l2 == -2 {
		goto ah
	}
	b5 = 7
ai:
	c = b5
	goto b
ae:
	switch l2 + 2 {
	case 0:
		c = 0
		goto b
	default:
	case 12, 15:
		goto c
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(l1)))
	ea = Fn4103(m, d9, 16996761, 0)
	a = m.M
	b = -1
	goto a
ad:
	dz = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if dz == 3 {
		goto r
	}
	dA = *(*int32)(unsafe.Add(a, uint32(d+20)))
	if l2 != dA {
		goto r
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	bA = *(*int32)(unsafe.Add(a, uint32(l1+20)))
	if y < bA {
		goto aj
	}
	dB = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(e)+64)) = bA
	dC = Fn4103(m, dB, 17033288, e+64)
	a = m.M
	b = -1
	goto a
ac:
	x = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	bw = *(*int32)(unsafe.Add(a, uint32(l1+20)))
	if x < bw {
		goto ak
	}
	dr = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = bw
	ds = Fn4103(m, dr, 17033288, e+32)
	a = m.M
	b = -1
	goto a
ab:
	if l2 == -2 {
		goto c
	}
	df = *(*int32)(unsafe.Add(a, uint32(d+24)))
	if l2 != df {
		goto al
	}
	c = 5
	goto b
q:
	a0 = 2
	a1 = l2 + a0
	if 15 < uint32(a1) {
		goto s
	}
	if int32(1)<<(uint(a1)%32)&36865 == 0 {
		goto s
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	a3 = 12
	cR = *(*int32)(unsafe.Add(a, uint32(l0+a3)))
	a4 = *(*int32)(unsafe.Add(a, uint32(cR+a3)))
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(l0+36))))
	if cS != 1 {
		goto d
	}
	if a2 != 0 {
		goto d
	}
	if a4&-2 != 4 {
		goto d
	}
	a5 = 20198636
	a6 = *(*int32)(unsafe.Add(a, _consts[86]))
	if 1073741823 < a6 {
		o = a5
		goto t
	}
	*(*int32)(unsafe.Add(a, _consts[86])) = a6 + 1
	o = a5
t:
	cW = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	cX = Fn1567(m, cW, o)
	a = m.M
	bb = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bb {
		goto u
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bc
	if bc != 0 {
		goto u
	}
	Fn2144(m, o)
	a = m.M
u:
	ac = cX >> 31
v:
	if 0 <= ac {
		goto am
	}
	b = -1
	goto a
af:
	if l2 == -2 {
		goto c
	}
	goto q
aa:
	switch l2 + -10 {
	case 0, 3:
		goto an
	default:
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	aW = *(*int32)(unsafe.Add(a, uint32(l1+20)))
	if u < aW {
		goto ao
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(e))) = aW
	cK = Fn4103(m, cJ, 17033288, e)
	a = m.M
	b = -1
	goto a
p:
	b8 = 1
	*(*uint8)(unsafe.Add(a, uint32(l0+36))) = uint8(b8)
	at = l2 + 2
	if 15 < uint32(at) {
		goto w
	}
	if int32(1)<<(uint(at)%32)&36865 == 0 {
		goto w
	}
	au = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	av = 12
	b9 = *(*int32)(unsafe.Add(a, uint32(l0+av)))
	aw = *(*int32)(unsafe.Add(a, uint32(b9+av)))
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(l0+36))))
	if ca != 1 {
		goto e
	}
	if au != 0 {
		goto e
	}
	if aw&-2 != 4 {
		goto e
	}
	ax = 20198636
	ay = *(*int32)(unsafe.Add(a, _consts[86]))
	if 1073741823 < ay {
		l = ax
		goto x
	}
	*(*int32)(unsafe.Add(a, _consts[86])) = ay + 1
	l = ax
x:
	ce = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	cf = Fn1567(m, ce, l)
	a = m.M
	aD = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aD {
		goto y
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aE
	if aE != 0 {
		goto y
	}
	Fn2144(m, l)
	a = m.M
y:
	T = cf >> 31
z:
	if 0 <= T {
		goto ag
	}
	b = -1
	goto a
Z:
	switch l2 + 2 {
	case 0:
		goto c
	default:
	case 12, 15:
		c = 7
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0+20))) = 1
	goto p
w:
	cg = *(*int32)(unsafe.Add(a, uint32(d+20)))
	if l2 != cg {
		goto A
	}
	ch = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if ch == 3 {
		goto A
	}
	ci = 0
	*(*uint8)(unsafe.Add(a, uint32(l0+36))) = uint8(ci)
	c = 4
	goto b
e:
	az = -1
	cb = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	f = Fn3056(m, 4, cb, au)
	a = m.M
	if f == 0 {
		T = az
		goto z
	}
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(l0+36))))
	if cc == 1 {
		goto ap
	}
	A = f
f:
	*(*int32)(unsafe.Add(a, uint32(l0+32))) = 0
	l = A
	goto x
ap:
	cd = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	if cd == 0 {
		A = f
		goto f
	}
	switch aw + -2 {
	case 0, 2:
	default:
		A = f
		goto f
	}
	aA = Fn562(m, f)
	a = m.M
	aB = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aB {
		goto B
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aC
	if aC != 0 {
		goto B
	}
	Fn2144(m, f)
	a = m.M
B:
	if aA == 0 {
		T = az
		goto z
	}
	A = aA
	goto f
A:
	cj = *(*int32)(unsafe.Add(a, uint32(d+24)))
	if l2 == cj {
		c = 2
		goto b
	}
	if l2 != 32 {
		goto aq
	}
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(d+9))))
	if ck != 0 {
		goto c
	}
aq:
	cl = *(*int32)(unsafe.Add(a, uint32(d+16)))
	if l2 != cl {
		goto ar
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	aG = 12
	cm = *(*int32)(unsafe.Add(a, uint32(l0+aG)))
	aH = *(*int32)(unsafe.Add(a, uint32(cm+aG)))
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(l0+36))))
	if cn != 1 {
		goto g
	}
	if aF != 0 {
		goto g
	}
	if aH&-2 != 4 {
		goto g
	}
	aI = 20198636
	aJ = *(*int32)(unsafe.Add(a, _consts[86]))
	if 1073741823 < aJ {
		n = aI
		goto C
	}
	*(*int32)(unsafe.Add(a, _consts[86])) = aJ + 1
	n = aI
C:
	cr = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	cs = Fn1567(m, cr, n)
	a = m.M
	aO = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aO {
		goto D
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aP
	if aP != 0 {
		goto D
	}
	Fn2144(m, n)
	a = m.M
D:
	U = cs >> 31
E:
	if 0 <= U {
		goto c
	}
	b = -1
	goto a
ar:
	ct = m.G0
	C = ct - 16
	m.G0 = C
	s = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	aQ = *(*int32)(unsafe.Add(a, uint32(l1+20)))
	if s < aQ {
		goto as
	}
	cu = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(C))) = aQ
	cv = Fn4103(m, cu, 17033288, C)
	a = m.M
	X = -1
F:
	m.G0 = C + 16
	if X < 0 {
		goto at
	}
	c = 3
	goto b
g:
	aK = -1
	co = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	g = Fn3056(m, 4, co, aF)
	a = m.M
	if g == 0 {
		U = aK
		goto E
	}
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(l0+36))))
	if cp == 1 {
		goto au
	}
	B = g
h:
	*(*int32)(unsafe.Add(a, uint32(l0+32))) = 0
	n = B
	goto C
au:
	cq = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	if cq == 0 {
		B = g
		goto h
	}
	switch aH + -2 {
	case 0, 2:
	default:
		B = g
		goto h
	}
	aL = Fn562(m, g)
	a = m.M
	aM = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aM {
		goto G
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aN
	if aN != 0 {
		goto G
	}
	Fn2144(m, g)
	a = m.M
G:
	if aL == 0 {
		U = aK
		goto E
	}
	B = aL
	goto h
at:
	b = -1
	goto a
as:
	cw = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	if s == cw {
		goto av
	}
	cx = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	aS = cx
	W = s
aw:
	*(*int32)(unsafe.Add(a, uint32(l0+32))) = W + 1
	*(*int32)(unsafe.Add(a, uint32(aS+W<<2))) = l2
	X = 0
	goto F
av:
	if s != 0 {
		goto ax
	}
	D = 4096
ay:
	if 536870911 < uint32(D) {
		goto az
	}
	aR = l0 + 24
	cy = *(*int32)(unsafe.Add(a, uint32(aR)))
	V = Fn2364(m, cy, D<<2)
	a = m.M
	if V != 0 {
		goto aA
	}
az:
	cz = Fn4137(m)
	a = m.M
	X = -1
	goto F
aA:
	*(*int32)(unsafe.Add(a, uint32(l0+28))) = D
	*(*int32)(unsafe.Add(a, uint32(aR))) = V
	cA = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	aS = V
	W = cA
	goto aw
ax:
	D = s << 1
	goto ay
an:
	t = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	aT = *(*int32)(unsafe.Add(a, uint32(l1+20)))
	if !(t < aT) {
		cB = *(*int32)(unsafe.Add(a, uint32(l1)))
		*(*int32)(unsafe.Add(a, uint32(e)+16)) = aT
		cC = Fn4103(m, cB, 17033288, e+16)
		a = m.M
		b = -1
		goto a
	}
	cD = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	if t == cD {
		goto aB
	}
	cE = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	aV = cE
	Z = t
aC:
	*(*int32)(unsafe.Add(a, uint32(l0+32))) = Z + 1
	*(*int32)(unsafe.Add(a, uint32(aV+Z<<2))) = l2
	c = 8
	goto b
aB:
	if t != 0 {
		goto aD
	}
	E = 4096
aE:
	if 536870911 < uint32(E) {
		goto aF
	}
	aU = l0 + 24
	cF = *(*int32)(unsafe.Add(a, uint32(aU)))
	Y = Fn2364(m, cF, E<<2)
	a = m.M
	if Y != 0 {
		goto aG
	}
aF:
	cG = *(*int32)(unsafe.Add(a, _consts[24]))
	cH = Fn1132(m, cG)
	a = m.M
	b = -1
	goto a
aG:
	*(*int32)(unsafe.Add(a, uint32(l0+28))) = E
	*(*int32)(unsafe.Add(a, uint32(aU))) = Y
	cI = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	aV = Y
	Z = cI
	goto aC
aD:
	E = t << 1
	goto aE
ao:
	cL = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	if u == cL {
		goto aH
	}
	cM = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	aY = cM
	ab = u
aI:
	*(*int32)(unsafe.Add(a, uint32(l0+32))) = ab + 1
	if l2 == -2 {
		goto aJ
	}
	aZ = l2
aK:
	*(*int32)(unsafe.Add(a, uint32(aY+ab<<2))) = aZ
	c = 3
	goto b
aH:
	if u != 0 {
		goto aL
	}
	F = 4096
aM:
	if 536870911 < uint32(F) {
		goto aN
	}
	aX = l0 + 24
	cN = *(*int32)(unsafe.Add(a, uint32(aX)))
	aa = Fn2364(m, cN, F<<2)
	a = m.M
	if aa != 0 {
		goto aO
	}
aN:
	cO = *(*int32)(unsafe.Add(a, _consts[24]))
	cP = Fn1132(m, cO)
	a = m.M
	b = -1
	goto a
aO:
	*(*int32)(unsafe.Add(a, uint32(l0+28))) = F
	*(*int32)(unsafe.Add(a, uint32(aX))) = aa
	cQ = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	aY = aa
	ab = cQ
	goto aI
aL:
	F = u << 1
	goto aM
aJ:
	aZ = 10
	goto aK
s:
	cY = *(*int32)(unsafe.Add(a, uint32(d+24)))
	if l2 == cY {
		c = a0
		goto b
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(d+16)))
	if l2 != cZ {
		goto aP
	}
	be = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	bf = 12
	c0 = *(*int32)(unsafe.Add(a, uint32(l0+bf)))
	bg = *(*int32)(unsafe.Add(a, uint32(c0+bf)))
	c1 = int32(*(*uint8)(unsafe.Add(a, uint32(l0+36))))
	if c1 != 1 {
		goto i
	}
	if be != 0 {
		goto i
	}
	if bg&-2 != 4 {
		goto i
	}
	bh = 20198636
	bi = *(*int32)(unsafe.Add(a, _consts[86]))
	if 1073741823 < bi {
		p = bh
		goto H
	}
	*(*int32)(unsafe.Add(a, _consts[86])) = bi + 1
	p = bh
H:
	c5 = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	c6 = Fn1567(m, c5, p)
	a = m.M
	bn = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bn {
		goto I
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bo
	if bo != 0 {
		goto I
	}
	Fn2144(m, p)
	a = m.M
I:
	ad = c6 >> 31
J:
	if ad < 0 {
		goto aQ
	}
	c = 1
	goto b
am:
	if l2 == -2 {
		goto aR
	}
	bd = 7
aS:
	c = bd
	goto b
d:
	a7 = -1
	cT = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	h = Fn3056(m, 4, cT, a2)
	a = m.M
	if h == 0 {
		ac = a7
		goto v
	}
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(l0+36))))
	if cU == 1 {
		goto aT
	}
	G = h
j:
	*(*int32)(unsafe.Add(a, uint32(l0+32))) = 0
	o = G
	goto t
aT:
	cV = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	if cV == 0 {
		G = h
		goto j
	}
	switch a4 + -2 {
	case 0, 2:
	default:
		G = h
		goto j
	}
	a8 = Fn562(m, h)
	a = m.M
	a9 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < a9 {
		goto K
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ba
	if ba != 0 {
		goto K
	}
	Fn2144(m, h)
	a = m.M
K:
	if a8 == 0 {
		ac = a7
		goto v
	}
	G = a8
	goto j
aR:
	bd = 0
	goto aS
aP:
	c7 = m.G0
	I = c7 - 16
	m.G0 = I
	v = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	bp = *(*int32)(unsafe.Add(a, uint32(l1+20)))
	if v < bp {
		goto aU
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(I))) = bp
	c9 = Fn4103(m, c8, 17033288, I)
	a = m.M
	ag = -1
L:
	m.G0 = I + 16
	if 0 <= ag {
		goto c
	}
	b = -1
	goto a
aQ:
	b = -1
	goto a
i:
	bj = -1
	c2 = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	i = Fn3056(m, 4, c2, be)
	a = m.M
	if i == 0 {
		ad = bj
		goto J
	}
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(l0+36))))
	if c3 == 1 {
		goto aV
	}
	H = i
k:
	*(*int32)(unsafe.Add(a, uint32(l0+32))) = 0
	p = H
	goto H
aV:
	c4 = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	if c4 == 0 {
		H = i
		goto k
	}
	switch bg + -2 {
	case 0, 2:
	default:
		H = i
		goto k
	}
	bk = Fn562(m, i)
	a = m.M
	bl = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bl {
		goto M
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bm
	if bm != 0 {
		goto M
	}
	Fn2144(m, i)
	a = m.M
M:
	if bk == 0 {
		ad = bj
		goto J
	}
	H = bk
	goto k
aU:
	da = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	if v == da {
		goto aW
	}
	db = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	br = db
	af = v
aX:
	*(*int32)(unsafe.Add(a, uint32(l0+32))) = af + 1
	*(*int32)(unsafe.Add(a, uint32(br+af<<2))) = l2
	ag = 0
	goto L
aW:
	if v != 0 {
		goto aY
	}
	J = 4096
aZ:
	if 536870911 < uint32(J) {
		goto a0
	}
	bq = l0 + 24
	dc = *(*int32)(unsafe.Add(a, uint32(bq)))
	ae = Fn2364(m, dc, J<<2)
	a = m.M
	if ae != 0 {
		goto a1
	}
a0:
	dd = Fn4137(m)
	a = m.M
	ag = -1
	goto L
a1:
	*(*int32)(unsafe.Add(a, uint32(l0+28))) = J
	*(*int32)(unsafe.Add(a, uint32(bq))) = ae
	de = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	br = ae
	af = de
	goto aX
aY:
	J = v << 1
	goto aZ
al:
	dg = *(*int32)(unsafe.Add(a, uint32(d+20)))
	if l2 != dg {
		goto N
	}
	dh = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if dh == 3 {
		goto N
	}
	di = int32(*(*uint8)(unsafe.Add(a, uint32(d+8))))
	if di != 0 {
		goto a2
	}
	bs = 3
a3:
	c = bs
	goto b
N:
	dj = m.G0
	K = dj - 16
	m.G0 = K
	w = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	bt = *(*int32)(unsafe.Add(a, uint32(l1+20)))
	if w < bt {
		goto a4
	}
	dk = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(K))) = bt
	dl = Fn4103(m, dk, 17033288, K)
	a = m.M
	aj = -1
O:
	m.G0 = K + 16
	if 0 <= aj {
		goto c
	}
	b = -1
	goto a
a2:
	bs = 6
	goto a3
a4:
	dm = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	if w == dm {
		goto a5
	}
	dn = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	bv = dn
	ai = w
a6:
	*(*int32)(unsafe.Add(a, uint32(l0+32))) = ai + 1
	*(*int32)(unsafe.Add(a, uint32(bv+ai<<2))) = l2
	aj = 0
	goto O
a5:
	if w != 0 {
		goto a7
	}
	L = 4096
a8:
	if 536870911 < uint32(L) {
		goto a9
	}
	bu = l0 + 24
	do = *(*int32)(unsafe.Add(a, uint32(bu)))
	ah = Fn2364(m, do, L<<2)
	a = m.M
	if ah != 0 {
		goto ba
	}
a9:
	dp = Fn4137(m)
	a = m.M
	aj = -1
	goto O
ba:
	*(*int32)(unsafe.Add(a, uint32(l0+28))) = L
	*(*int32)(unsafe.Add(a, uint32(bu))) = ah
	dq = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	bv = ah
	ai = dq
	goto a6
a7:
	L = w << 1
	goto a8
ak:
	dt = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	if x == dt {
		goto bb
	}
	du = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	by = du
	al = x
bc:
	*(*int32)(unsafe.Add(a, uint32(l0+32))) = al + 1
	if l2 == -2 {
		goto bd
	}
	bz = l2
be:
	*(*int32)(unsafe.Add(a, uint32(by+al<<2))) = bz
	c = 4
	goto b
bb:
	if x != 0 {
		goto bf
	}
	N = 4096
bg:
	if 536870911 < uint32(N) {
		goto bh
	}
	bx = l0 + 24
	dv = *(*int32)(unsafe.Add(a, uint32(bx)))
	ak = Fn2364(m, dv, N<<2)
	a = m.M
	if ak != 0 {
		goto bi
	}
bh:
	dw = *(*int32)(unsafe.Add(a, _consts[24]))
	dx = Fn1132(m, dw)
	a = m.M
	b = -1
	goto a
bi:
	*(*int32)(unsafe.Add(a, uint32(l0+28))) = N
	*(*int32)(unsafe.Add(a, uint32(bx))) = ak
	dy = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	by = ak
	al = dy
	goto bc
bf:
	N = x << 1
	goto bg
bd:
	bz = 10
	goto be
r:
	bD = *(*int32)(unsafe.Add(a, uint32(d+16)))
	if l2 != bD {
		goto bj
	}
	bE = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	bF = 12
	dJ = *(*int32)(unsafe.Add(a, uint32(l0+bF)))
	bG = *(*int32)(unsafe.Add(a, uint32(dJ+bF)))
	dK = int32(*(*uint8)(unsafe.Add(a, uint32(l0+36))))
	if dK != 1 {
		goto l
	}
	if bE != 0 {
		goto l
	}
	if bG&-2 != 4 {
		goto l
	}
	bH = 20198636
	bI = *(*int32)(unsafe.Add(a, _consts[86]))
	if 1073741823 < bI {
		q = bH
		goto P
	}
	*(*int32)(unsafe.Add(a, _consts[86])) = bI + 1
	q = bH
P:
	dO = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	dP = Fn1567(m, dO, q)
	a = m.M
	bN = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bN {
		goto Q
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bO
	if bO != 0 {
		goto Q
	}
	Fn2144(m, q)
	a = m.M
Q:
	ao = dP >> 31
R:
	if ao < 0 {
		goto bk
	}
	c = 1
	goto b
aj:
	dD = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	if y == dD {
		goto bl
	}
	dE = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	bC = dE
	an = y
bm:
	*(*int32)(unsafe.Add(a, uint32(l0+32))) = an + 1
	*(*int32)(unsafe.Add(a, uint32(bC+an<<2))) = l2
	c = 4
	goto b
bl:
	if y != 0 {
		goto bn
	}
	O = 4096
bo:
	if 536870911 < uint32(O) {
		goto bp
	}
	bB = l0 + 24
	dF = *(*int32)(unsafe.Add(a, uint32(bB)))
	am = Fn2364(m, dF, O<<2)
	a = m.M
	if am != 0 {
		goto bq
	}
bp:
	dG = *(*int32)(unsafe.Add(a, _consts[24]))
	dH = Fn1132(m, dG)
	a = m.M
	b = -1
	goto a
bq:
	*(*int32)(unsafe.Add(a, uint32(l0+28))) = O
	*(*int32)(unsafe.Add(a, uint32(bB))) = am
	dI = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	bC = am
	an = dI
	goto bm
bn:
	O = y << 1
	goto bo
bj:
	bP = l2 + 2
	if 15 < uint32(bP) {
		goto S
	}
	if int32(1)<<(uint(bP)%32)&36865 == 0 {
		goto S
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	bR = 12
	dQ = *(*int32)(unsafe.Add(a, uint32(l0+bR)))
	bS = *(*int32)(unsafe.Add(a, uint32(dQ+bR)))
	dR = int32(*(*uint8)(unsafe.Add(a, uint32(l0+36))))
	if dR != 1 {
		goto m
	}
	if bQ != 0 {
		goto m
	}
	if bS&-2 != 4 {
		goto m
	}
	bT = 20198636
	bU = *(*int32)(unsafe.Add(a, _consts[86]))
	if 1073741823 < bU {
		r = bT
		goto T
	}
	*(*int32)(unsafe.Add(a, _consts[86])) = bU + 1
	r = bT
T:
	dV = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	dW = Fn1567(m, dV, r)
	a = m.M
	bZ = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bZ {
		goto U
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = b0
	if b0 != 0 {
		goto U
	}
	Fn2144(m, r)
	a = m.M
U:
	ap = dW >> 31
V:
	if 0 <= ap {
		goto br
	}
	b = -1
	goto a
bk:
	b = -1
	goto a
l:
	bJ = -1
	dL = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	j = Fn3056(m, 4, dL, bE)
	a = m.M
	if j == 0 {
		ao = bJ
		goto R
	}
	dM = int32(*(*uint8)(unsafe.Add(a, uint32(l0+36))))
	if dM == 1 {
		goto bs
	}
	P = j
n:
	*(*int32)(unsafe.Add(a, uint32(l0+32))) = 0
	q = P
	goto P
bs:
	dN = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	if dN == 0 {
		P = j
		goto n
	}
	switch bG + -2 {
	case 0, 2:
	default:
		P = j
		goto n
	}
	bK = Fn562(m, j)
	a = m.M
	bL = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bL {
		goto W
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bM
	if bM != 0 {
		goto W
	}
	Fn2144(m, j)
	a = m.M
W:
	if bK == 0 {
		ao = bJ
		goto R
	}
	P = bK
	goto n
S:
	dX = int32(*(*uint8)(unsafe.Add(a, uint32(d+10))))
	if dX != 0 {
		goto bt
	}
	dY = m.G0
	R = dY - 16
	m.G0 = R
	z = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	b2 = *(*int32)(unsafe.Add(a, uint32(l1+20)))
	if z < b2 {
		goto bu
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(R))) = b2
	d0 = Fn4103(m, dZ, 17033288, R)
	a = m.M
	as = -1
X:
	m.G0 = R + 16
	if as < 0 {
		goto bv
	}
	c = 3
	goto b
br:
	if l2 == -2 {
		goto bw
	}
	b1 = 7
bx:
	c = b1
	goto b
m:
	bV = -1
	dS = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	k = Fn3056(m, 4, dS, bQ)
	a = m.M
	if k == 0 {
		ap = bV
		goto V
	}
	dT = int32(*(*uint8)(unsafe.Add(a, uint32(l0+36))))
	if dT == 1 {
		goto by
	}
	Q = k
o:
	*(*int32)(unsafe.Add(a, uint32(l0+32))) = 0
	r = Q
	goto T
by:
	dU = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	if dU == 0 {
		Q = k
		goto o
	}
	switch bS + -2 {
	case 0, 2:
	default:
		Q = k
		goto o
	}
	bW = Fn562(m, k)
	a = m.M
	bX = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bX {
		goto Y
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bY
	if bY != 0 {
		goto Y
	}
	Fn2144(m, k)
	a = m.M
Y:
	if bW == 0 {
		ap = bV
		goto V
	}
	Q = bW
	goto o
bw:
	b1 = 0
	goto bx
bt:
	d6 = *(*int32)(unsafe.Add(a, uint32(l1)))
	d7 = *(*int32)(unsafe.Add(a, uint32(d+20)))
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = d7
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = bD
	d8 = Fn4103(m, d6, 17049012, e+48)
	a = m.M
	b = -1
	goto a
bv:
	b = -1
	goto a
bu:
	d1 = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	if z == d1 {
		goto bz
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	b4 = d2
	ar = z
bA:
	*(*int32)(unsafe.Add(a, uint32(l0+32))) = ar + 1
	*(*int32)(unsafe.Add(a, uint32(b4+ar<<2))) = l2
	as = 0
	goto X
bz:
	if z != 0 {
		goto bB
	}
	S = 4096
bC:
	if 536870911 < uint32(S) {
		goto bD
	}
	b3 = l0 + 24
	d3 = *(*int32)(unsafe.Add(a, uint32(b3)))
	aq = Fn2364(m, d3, S<<2)
	a = m.M
	if aq != 0 {
		goto bE
	}
bD:
	d4 = Fn4137(m)
	a = m.M
	as = -1
	goto X
bE:
	*(*int32)(unsafe.Add(a, uint32(l0+28))) = S
	*(*int32)(unsafe.Add(a, uint32(b3))) = aq
	d5 = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	b4 = aq
	ar = d5
	goto bA
bB:
	S = z << 1
	goto bC
ah:
	b5 = 0
	goto ai
}
func Fn6889(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, c, q, eD, bl, bm, bn, r, eE, bo, bp, s, eF, bq, br, t int32
	var eG, bs, bt, u, eH, bu, bv, v, eI, bw, bx, w, eJ, by, bz, x int32
	var eK, bA, bB, y, eL, bC, bD, z, eM, bE, bF, A, eN, bG, bH, B int32
	var eO, bI, bJ, C, eP, bK, bL, D, eQ, bM, bN, bO, E, eR, bP, bQ int32
	var F, eS, bR, bS, G, eT, bT, bU, H, eU, bV, bW, I, eV, bX, bY int32
	var J, eW, bZ, b0, b1, K, eX, b2, b3, b4, L, eY, b5, b6, N, eZ int32
	var b7, b8, O, e0, b9, ca, P, e1, cb, cc, cd, Q, e2, ce, cf, R int32
	var e3, cg, ch, S, e4, ci, cj, T, e5, ck, cl, U, e6, cm, cn, V int32
	var e7, co, cp, W, e8, cq, cr, X, e9, cs, ct, Y, fa, cu, cv, Z int32
	var fb, cw, cx, aa, fc, cy, cz, ab, fd, cA, cB, ac, fe, cC, cD, ad int32
	var ff, cE, cF, ae, fg, cG, cH, af, fh, cI, cJ, cK, ag, fi, cL, cM int32
	var ah, fj, cN, cO, ai, fk, cP, cQ, aj, fl, cR, cS, ak, fm, cT, cU int32
	var al, fn, cV, cW, am, fo, cX, cY, an, fp, cZ, c0, c1, ao, fq, c2 int32
	var c3, ap, fr, c4, c5, aq, fs, c6, c7, ar, ft, c8, c9, as, fu, da int32
	var db, at, fv, dc, dd, au, fw, de, df, av, fx, dg, dh, l, aE, di int32
	var fy, h, fz, fA, aF, dj, dk, dl, dm, dn, do, fB, aY, aZ, n, aG int32
	var dp, fC, i, fD, fE, aH, dq, dr, ds, dt, du, dv, fF, a0, a1, o int32
	var aI, dw, fG, j, fH, fI, aJ, dx, dy, dz, dA, dB, dC, fJ, a2, a3 int32
	var dD, fK, aK, dE, fL, fM, dF, fN, fO, dG, fP, fQ, fR, fS, aw, fT int32
	var a4, a5, dH, a6, fU, aL, dI, fV, fW, dJ, fX, fY, dK, fZ, f0, f1 int32
	var f2, ax, f3, dL, f4, a7, f5, aM, dM, f6, f7, dN, f8, f9, dO, ga int32
	var gb, gc, gd, ay, a8, ge, aN, dP, gf, gg, dQ, gh, gi, dR, gj, gk int32
	var gl, gm, az, a9, dS, ba, bb, gn, aO, dT, gp, gq, dU, gr, gs, dV int32
	var gt, gu, gv, gw, aA, bc, gx, aP, dW, gy, gz, dX, gA, gB, dY, gC int32
	var gD, gE, gF, aB, bd, gG, aQ, dZ, gH, gI, d0, gJ, gK, d1, gL, gM int32
	var gN, gO, aC, d2, d3, d4, gP, gQ, aR, d5, gR, gS, gT, d6, be, d7 int32
	var d8, aS, aT, gU, gV, d9, k, ea, eb, ec, ed, bf, ee, gW, ef, gX int32
	var d, aU, e, eg, gY, eh, gZ, aV, g0, aW, g1, ei, aX, g2, bg, p int32
	var ej, ek, el, em, bh, en, eo, ep, bi, eq, er, g3, aD, es, et, g int32
	var g4, g5, eu, g6, ev, bj, g7, g8, bk, ew, ex, ey, ez, eA, g9, ha int32
	var eB, eC, b int32
	_, _, _, _, _, _, _ = fR, f1, gc, gl, gv, gE, gN
	f = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	c = -1
	q = Fn6887(m)
	a = m.M
	eD = Fn4654(m, l0, 16877911, q)
	a = m.M
	if q == 0 {
		goto k
	}
	bl = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bl {
		goto k
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bm
	if bm != 0 {
		goto k
	}
	Fn2144(m, q)
	a = m.M
k:
	if eD != 0 {
		b = c
		goto a
	}
	bn = 0
	r = Fn1648(m, bn)
	a = m.M
	eE = Fn4654(m, l0, 16987187, r)
	a = m.M
	if r == bn {
		goto l
	}
	bo = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bo {
		goto l
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bp
	if bp != 0 {
		goto l
	}
	Fn2144(m, r)
	a = m.M
l:
	if eE != 0 {
		b = c
		goto a
	}
	s = Fn1648(m, 4)
	a = m.M
	eF = Fn4654(m, l0, 16987182, s)
	a = m.M
	if s == 0 {
		goto m
	}
	bq = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bq {
		goto m
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = br
	if br != 0 {
		goto m
	}
	Fn2144(m, s)
	a = m.M
m:
	if eF != 0 {
		b = c
		goto a
	}
	t = Fn1648(m, 2)
	a = m.M
	eG = Fn4654(m, l0, 16987177, t)
	a = m.M
	if t == 0 {
		goto n
	}
	bs = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bs {
		goto n
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bt
	if bt != 0 {
		goto n
	}
	Fn2144(m, t)
	a = m.M
n:
	if eG != 0 {
		b = c
		goto a
	}
	u = Fn1648(m, 1)
	a = m.M
	eH = Fn4654(m, l0, 16987172, u)
	a = m.M
	if u == 0 {
		goto o
	}
	bu = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bu {
		goto o
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bv
	if bv != 0 {
		goto o
	}
	Fn2144(m, u)
	a = m.M
o:
	if eH != 0 {
		b = c
		goto a
	}
	v = Fn1648(m, 32)
	a = m.M
	eI = Fn4654(m, l0, 16969214, v)
	a = m.M
	if v == 0 {
		goto p
	}
	bw = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bw {
		goto p
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bx
	if bx != 0 {
		goto p
	}
	Fn2144(m, v)
	a = m.M
p:
	if eI != 0 {
		b = c
		goto a
	}
	w = Fn1648(m, 67108864)
	a = m.M
	eJ = Fn4654(m, l0, 16968779, w)
	a = m.M
	if w == 0 {
		goto q
	}
	by = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < by {
		goto q
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bz
	if bz != 0 {
		goto q
	}
	Fn2144(m, w)
	a = m.M
q:
	if eJ != 0 {
		b = c
		goto a
	}
	x = Fn1648(m, 268435456)
	a = m.M
	eK = Fn4654(m, l0, 16968770, x)
	a = m.M
	if x == 0 {
		goto r
	}
	bA = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bA {
		goto r
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bB
	if bB != 0 {
		goto r
	}
	Fn2144(m, x)
	a = m.M
r:
	if eK != 0 {
		b = c
		goto a
	}
	y = Fn1648(m, 335544320)
	a = m.M
	eL = Fn4654(m, l0, 16978997, y)
	a = m.M
	if y == 0 {
		goto s
	}
	bC = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bC {
		goto s
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bD
	if bD != 0 {
		goto s
	}
	Fn2144(m, y)
	a = m.M
s:
	if eL != 0 {
		b = c
		goto a
	}
	z = Fn1648(m, 4)
	a = m.M
	eM = Fn4654(m, l0, 16987386, z)
	a = m.M
	if z == 0 {
		goto t
	}
	bE = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bE {
		goto t
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bF
	if bF != 0 {
		goto t
	}
	Fn2144(m, z)
	a = m.M
t:
	if eM != 0 {
		b = c
		goto a
	}
	A = Fn1648(m, 1)
	a = m.M
	eN = Fn4654(m, l0, 16991883, A)
	a = m.M
	if A == 0 {
		goto u
	}
	bG = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bG {
		goto u
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bH
	if bH != 0 {
		goto u
	}
	Fn2144(m, A)
	a = m.M
u:
	if eN != 0 {
		b = c
		goto a
	}
	B = Fn1648(m, 2)
	a = m.M
	eO = Fn4654(m, l0, 16993157, B)
	a = m.M
	if B == 0 {
		goto v
	}
	bI = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bI {
		goto v
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bJ
	if bJ != 0 {
		goto v
	}
	Fn2144(m, B)
	a = m.M
v:
	if eO != 0 {
		b = c
		goto a
	}
	C = Fn1648(m, 8)
	a = m.M
	eP = Fn4654(m, l0, 16993140, C)
	a = m.M
	if C == 0 {
		goto w
	}
	bK = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bK {
		goto w
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bL
	if bL != 0 {
		goto w
	}
	Fn2144(m, C)
	a = m.M
w:
	if eP != 0 {
		b = c
		goto a
	}
	D = Fn1648(m, 16)
	a = m.M
	eQ = Fn4654(m, l0, 16993133, D)
	a = m.M
	if D == 0 {
		goto x
	}
	bM = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bM {
		goto x
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bN
	if bN != 0 {
		goto x
	}
	Fn2144(m, D)
	a = m.M
x:
	if eQ != 0 {
		b = c
		goto a
	}
	bO = 0
	E = Fn1648(m, bO)
	a = m.M
	eR = Fn4654(m, l0, 16968451, E)
	a = m.M
	if E == bO {
		goto y
	}
	bP = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bP {
		goto y
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bQ
	if bQ != 0 {
		goto y
	}
	Fn2144(m, E)
	a = m.M
y:
	if eR != 0 {
		b = c
		goto a
	}
	F = Fn1648(m, 4096)
	a = m.M
	eS = Fn4654(m, l0, 16972763, F)
	a = m.M
	if F == 0 {
		goto z
	}
	bR = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bR {
		goto z
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bS
	if bS != 0 {
		goto z
	}
	Fn2144(m, F)
	a = m.M
z:
	if eS != 0 {
		b = c
		goto a
	}
	G = Fn1648(m, 16384)
	a = m.M
	eT = Fn4654(m, l0, 16986868, G)
	a = m.M
	if G == 0 {
		goto A
	}
	bT = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bT {
		goto A
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bU
	if bU != 0 {
		goto A
	}
	Fn2144(m, G)
	a = m.M
A:
	if eT != 0 {
		b = c
		goto a
	}
	H = Fn1648(m, 32768)
	a = m.M
	eU = Fn4654(m, l0, 16993169, H)
	a = m.M
	if H == 0 {
		goto B
	}
	bV = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bV {
		goto B
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bW
	if bW != 0 {
		goto B
	}
	Fn2144(m, H)
	a = m.M
B:
	if eU != 0 {
		b = c
		goto a
	}
	I = Fn1648(m, 33554432)
	a = m.M
	eV = Fn4654(m, l0, 16993364, I)
	a = m.M
	if I == 0 {
		goto C
	}
	bX = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bX {
		goto C
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bY
	if bY != 0 {
		goto C
	}
	Fn2144(m, I)
	a = m.M
C:
	if eV != 0 {
		b = c
		goto a
	}
	J = Fn1648(m, 134217728)
	a = m.M
	eW = Fn4654(m, l0, 16988047, J)
	a = m.M
	if J == 0 {
		goto D
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bZ {
		goto D
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = b0
	if b0 != 0 {
		goto D
	}
	Fn2144(m, J)
	a = m.M
D:
	if eW != 0 {
		b = c
		goto a
	}
	b1 = 0
	K = Fn1648(m, b1)
	a = m.M
	eX = Fn4654(m, l0, 16971910, K)
	a = m.M
	if K == b1 {
		goto E
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < b2 {
		goto E
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = b3
	if b3 != 0 {
		goto E
	}
	Fn2144(m, K)
	a = m.M
E:
	if eX != 0 {
		b = c
		goto a
	}
	b4 = 0
	L = Fn1648(m, b4)
	a = m.M
	eY = Fn4654(m, l0, 16993379, L)
	a = m.M
	if L == b4 {
		goto F
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < b5 {
		goto F
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = b6
	if b6 != 0 {
		goto F
	}
	Fn2144(m, L)
	a = m.M
F:
	if eY != 0 {
		b = c
		goto a
	}
	N = Fn1648(m, 503316480)
	a = m.M
	eZ = Fn4654(m, l0, 16991379, N)
	a = m.M
	if N == 0 {
		goto G
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < b7 {
		goto G
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = b8
	if b8 != 0 {
		goto G
	}
	Fn2144(m, N)
	a = m.M
G:
	if eZ != 0 {
		b = c
		goto a
	}
	O = Fn1648(m, 8192)
	a = m.M
	e0 = Fn4654(m, l0, 16968550, O)
	a = m.M
	if O == 0 {
		goto H
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < b9 {
		goto H
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = ca
	if ca != 0 {
		goto H
	}
	Fn2144(m, O)
	a = m.M
H:
	if e0 != 0 {
		b = c
		goto a
	}
	P = Fn1648(m, 16777216)
	a = m.M
	e1 = Fn4654(m, l0, 16969868, P)
	a = m.M
	if P == 0 {
		goto I
	}
	cb = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < cb {
		goto I
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = cc
	if cc != 0 {
		goto I
	}
	Fn2144(m, P)
	a = m.M
I:
	if e1 != 0 {
		b = c
		goto a
	}
	cd = 0
	Q = Fn1648(m, cd)
	a = m.M
	e2 = Fn4654(m, l0, 16987171, Q)
	a = m.M
	if Q == cd {
		goto J
	}
	ce = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ce {
		goto J
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = cf
	if cf != 0 {
		goto J
	}
	Fn2144(m, Q)
	a = m.M
J:
	if e2 != 0 {
		b = c
		goto a
	}
	R = Fn1648(m, 64)
	a = m.M
	e3 = Fn4654(m, l0, 16991320, R)
	a = m.M
	if R == 0 {
		goto K
	}
	cg = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < cg {
		goto K
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = ch
	if ch != 0 {
		goto K
	}
	Fn2144(m, R)
	a = m.M
K:
	if e3 != 0 {
		b = c
		goto a
	}
	S = Fn1648(m, 65)
	a = m.M
	e4 = Fn4654(m, l0, 16979107, S)
	a = m.M
	if S == 0 {
		goto L
	}
	ci = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ci {
		goto L
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = cj
	if cj != 0 {
		goto L
	}
	Fn2144(m, S)
	a = m.M
L:
	if e4 != 0 {
		b = c
		goto a
	}
	T = Fn1648(m, 66)
	a = m.M
	e5 = Fn4654(m, l0, 16971129, T)
	a = m.M
	if T == 0 {
		goto M
	}
	ck = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ck {
		goto M
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = cl
	if cl != 0 {
		goto M
	}
	Fn2144(m, T)
	a = m.M
M:
	if e5 != 0 {
		b = c
		goto a
	}
	U = Fn1648(m, 67)
	a = m.M
	e6 = Fn4654(m, l0, 16979441, U)
	a = m.M
	if U == 0 {
		goto N
	}
	cm = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < cm {
		goto N
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = cn
	if cn != 0 {
		goto N
	}
	Fn2144(m, U)
	a = m.M
N:
	if e6 != 0 {
		b = c
		goto a
	}
	V = Fn1648(m, 68)
	a = m.M
	e7 = Fn4654(m, l0, 16971186, V)
	a = m.M
	if V == 0 {
		goto O
	}
	co = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < co {
		goto O
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = cp
	if cp != 0 {
		goto O
	}
	Fn2144(m, V)
	a = m.M
O:
	if e7 != 0 {
		b = c
		goto a
	}
	W = Fn1648(m, 69)
	a = m.M
	e8 = Fn4654(m, l0, 16991186, W)
	a = m.M
	if W == 0 {
		goto P
	}
	cq = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cq {
		goto P
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = cr
	if cr != 0 {
		goto P
	}
	Fn2144(m, W)
	a = m.M
P:
	if e8 != 0 {
		b = c
		goto a
	}
	X = Fn1648(m, 70)
	a = m.M
	e9 = Fn4654(m, l0, 16990408, X)
	a = m.M
	if X == 0 {
		goto Q
	}
	cs = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cs {
		goto Q
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = ct
	if ct != 0 {
		goto Q
	}
	Fn2144(m, X)
	a = m.M
Q:
	if e9 != 0 {
		b = c
		goto a
	}
	Y = Fn1648(m, 71)
	a = m.M
	fa = Fn4654(m, l0, 16979081, Y)
	a = m.M
	if Y == 0 {
		goto R
	}
	cu = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cu {
		goto R
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = cv
	if cv != 0 {
		goto R
	}
	Fn2144(m, Y)
	a = m.M
R:
	if fa != 0 {
		b = c
		goto a
	}
	Z = Fn1648(m, 72)
	a = m.M
	fb = Fn4654(m, l0, 16990967, Z)
	a = m.M
	if Z == 0 {
		goto S
	}
	cw = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cw {
		goto S
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = cx
	if cx != 0 {
		goto S
	}
	Fn2144(m, Z)
	a = m.M
S:
	if fb != 0 {
		b = c
		goto a
	}
	aa = Fn1648(m, 73)
	a = m.M
	fc = Fn4654(m, l0, 16972771, aa)
	a = m.M
	if aa == 0 {
		goto T
	}
	cy = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cy {
		goto T
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = cz
	if cz != 0 {
		goto T
	}
	Fn2144(m, aa)
	a = m.M
T:
	if fc != 0 {
		b = c
		goto a
	}
	ab = Fn1648(m, 74)
	a = m.M
	fd = Fn4654(m, l0, 16979090, ab)
	a = m.M
	if ab == 0 {
		goto U
	}
	cA = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cA {
		goto U
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = cB
	if cB != 0 {
		goto U
	}
	Fn2144(m, ab)
	a = m.M
U:
	if fd != 0 {
		b = c
		goto a
	}
	ac = Fn1648(m, 75)
	a = m.M
	fe = Fn4654(m, l0, 16986819, ac)
	a = m.M
	if ac == 0 {
		goto V
	}
	cC = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cC {
		goto V
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = cD
	if cD != 0 {
		goto V
	}
	Fn2144(m, ac)
	a = m.M
V:
	if fe != 0 {
		b = c
		goto a
	}
	ad = Fn1648(m, 76)
	a = m.M
	ff = Fn4654(m, l0, 16986229, ad)
	a = m.M
	if ad == 0 {
		goto W
	}
	cE = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cE {
		goto W
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = cF
	if cF != 0 {
		goto W
	}
	Fn2144(m, ad)
	a = m.M
W:
	if ff != 0 {
		b = c
		goto a
	}
	ae = Fn1648(m, 77)
	a = m.M
	fg = Fn4654(m, l0, 16985953, ae)
	a = m.M
	if ae == 0 {
		goto X
	}
	cG = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cG {
		goto X
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = cH
	if cH != 0 {
		goto X
	}
	Fn2144(m, ae)
	a = m.M
X:
	if fg != 0 {
		b = c
		goto a
	}
	af = Fn1648(m, 78)
	a = m.M
	fh = Fn4654(m, l0, 16988781, af)
	a = m.M
	if af == 0 {
		goto Y
	}
	cI = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < cI {
		goto Y
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = cJ
	if cJ != 0 {
		goto Y
	}
	Fn2144(m, af)
	a = m.M
Y:
	if fh != 0 {
		b = c
		goto a
	}
	cK = 0
	ag = Fn1648(m, cK)
	a = m.M
	fi = Fn4654(m, l0, 16986959, ag)
	a = m.M
	if ag == cK {
		goto Z
	}
	cL = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cL {
		goto Z
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = cM
	if cM != 0 {
		goto Z
	}
	Fn2144(m, ag)
	a = m.M
Z:
	if fi != 0 {
		b = c
		goto a
	}
	ah = Fn1648(m, 1)
	a = m.M
	fj = Fn4654(m, l0, 16986991, ah)
	a = m.M
	if ah == 0 {
		goto aa
	}
	cN = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cN {
		goto aa
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = cO
	if cO != 0 {
		goto aa
	}
	Fn2144(m, ah)
	a = m.M
aa:
	if fj != 0 {
		b = c
		goto a
	}
	ai = Fn1648(m, 2)
	a = m.M
	fk = Fn4654(m, l0, 16985986, ai)
	a = m.M
	if ai == 0 {
		goto ab
	}
	cP = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < cP {
		goto ab
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = cQ
	if cQ != 0 {
		goto ab
	}
	Fn2144(m, ai)
	a = m.M
ab:
	if fk != 0 {
		b = c
		goto a
	}
	aj = Fn1648(m, 5)
	a = m.M
	fl = Fn4654(m, l0, 16990318, aj)
	a = m.M
	if aj == 0 {
		goto ac
	}
	cR = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < cR {
		goto ac
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = cS
	if cS != 0 {
		goto ac
	}
	Fn2144(m, aj)
	a = m.M
ac:
	if fl != 0 {
		b = c
		goto a
	}
	ak = Fn1648(m, 3)
	a = m.M
	fm = Fn4654(m, l0, 16992653, ak)
	a = m.M
	if ak == 0 {
		goto ad
	}
	cT = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < cT {
		goto ad
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = cU
	if cU != 0 {
		goto ad
	}
	Fn2144(m, ak)
	a = m.M
ad:
	if fm != 0 {
		b = c
		goto a
	}
	al = Fn1648(m, 4)
	a = m.M
	fn = Fn4654(m, l0, 16992633, al)
	a = m.M
	if al == 0 {
		goto ae
	}
	cV = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < cV {
		goto ae
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = cW
	if cW != 0 {
		goto ae
	}
	Fn2144(m, al)
	a = m.M
ae:
	if fn != 0 {
		b = c
		goto a
	}
	am = Fn1648(m, 1)
	a = m.M
	fo = Fn4654(m, l0, 16987344, am)
	a = m.M
	if am == 0 {
		goto af
	}
	cX = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < cX {
		goto af
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = cY
	if cY != 0 {
		goto af
	}
	Fn2144(m, am)
	a = m.M
af:
	if fo != 0 {
		b = c
		goto a
	}
	an = Fn1648(m, 2)
	a = m.M
	fp = Fn4654(m, l0, 16987359, an)
	a = m.M
	if an == 0 {
		goto ag
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < cZ {
		goto ag
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = c0
	if c0 != 0 {
		goto ag
	}
	Fn2144(m, an)
	a = m.M
ag:
	if fp != 0 {
		b = c
		goto a
	}
	c1 = 0
	ao = Fn1648(m, c1)
	a = m.M
	fq = Fn4654(m, l0, 16987351, ao)
	a = m.M
	if ao == c1 {
		goto ah
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < c2 {
		goto ah
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = c3
	if c3 != 0 {
		goto ah
	}
	Fn2144(m, ao)
	a = m.M
ah:
	if fq != 0 {
		b = c
		goto a
	}
	ap = Fn1648(m, 3)
	a = m.M
	fr = Fn4654(m, l0, 16971233, ap)
	a = m.M
	if ap == 0 {
		goto ai
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < c4 {
		goto ai
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = c5
	if c5 != 0 {
		goto ai
	}
	Fn2144(m, ap)
	a = m.M
ai:
	if fr != 0 {
		b = c
		goto a
	}
	aq = Fn1648(m, 1)
	a = m.M
	fs = Fn4654(m, l0, 16968434, aq)
	a = m.M
	if aq == 0 {
		goto aj
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < c6 {
		goto aj
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = c7
	if c7 != 0 {
		goto aj
	}
	Fn2144(m, aq)
	a = m.M
aj:
	if fs != 0 {
		b = c
		goto a
	}
	ar = Fn1648(m, 2)
	a = m.M
	ft = Fn4654(m, l0, 16969859, ar)
	a = m.M
	if ar == 0 {
		goto ak
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < c8 {
		goto ak
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = c9
	if c9 != 0 {
		goto ak
	}
	Fn2144(m, ar)
	a = m.M
ak:
	if ft != 0 {
		b = c
		goto a
	}
	as = Fn1648(m, 256)
	a = m.M
	fu = Fn4654(m, l0, 16987085, as)
	a = m.M
	if as == 0 {
		goto al
	}
	da = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < da {
		goto al
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = db
	if db != 0 {
		goto al
	}
	Fn2144(m, as)
	a = m.M
al:
	if fu != 0 {
		b = c
		goto a
	}
	at = Fn1648(m, 8)
	a = m.M
	fv = Fn4654(m, l0, 16987050, at)
	a = m.M
	if at == 0 {
		goto am
	}
	dc = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < dc {
		goto am
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = dd
	if dd != 0 {
		goto am
	}
	Fn2144(m, at)
	a = m.M
am:
	if fv != 0 {
		b = c
		goto a
	}
	au = Fn1648(m, 4096)
	a = m.M
	fw = Fn4654(m, l0, 16990195, au)
	a = m.M
	if au == 0 {
		goto an
	}
	de = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < de {
		goto an
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = df
	if df != 0 {
		goto an
	}
	Fn2144(m, au)
	a = m.M
an:
	if fw != 0 {
		b = c
		goto a
	}
	av = Fn1648(m, 4)
	a = m.M
	fx = Fn4654(m, l0, 16992794, av)
	a = m.M
	if av == 0 {
		goto ao
	}
	dg = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < dg {
		goto ao
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = dh
	if dh != 0 {
		goto ao
	}
	Fn2144(m, av)
	a = m.M
ao:
	if fx != 0 {
		b = c
		goto a
	}
	l = Fn1776(m)
	a = m.M
	if l != 0 {
		goto aM
	}
	aZ = -1
ax:
	if aZ != 0 {
		b = c
		goto a
	}
	n = Fn1776(m)
	a = m.M
	if n != 0 {
		goto aN
	}
	a1 = -1
ay:
	if a1 != 0 {
		b = c
		goto a
	}
	o = Fn1776(m)
	a = m.M
	if o != 0 {
		goto aO
	}
	a3 = -1
az:
	if a3 != 0 {
		b = c
		goto a
	}
	dD = *(*int32)(unsafe.Add(a, _consts[87]))
	fK = m.G0
	aK = fK - 16
	m.G0 = aK
	dE = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if dE == 20198044 {
		goto aA
	}
	fL = Fn2627(m, dE, 20198044)
	a = m.M
	if fL != 0 {
		goto aA
	}
	fM = *(*int32)(unsafe.Add(a, _consts[33]))
	Fn4116(m, fM, 16923486)
	a = m.M
	aw = -1
d:
	m.G0 = aK + 16
	if aw < 0 {
		b = c
		goto a
	}
	fT = 0
	a4 = *(*int32)(unsafe.Add(a, _consts[88]))
	a5 = *(*int32)(unsafe.Add(a, _consts[89]))
	*(*int32)(unsafe.Add(a, uint32(a4+72))) = a5
	*(*int32)(unsafe.Add(a, uint32(a4+64))) = a5
	*(*int32)(unsafe.Add(a, uint32(a4+56))) = a5
	dH = f + 16
	a6 = Fn2549(m, 20471552, fT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dH))) = a6
	fU = m.G0
	aL = fU - 16
	m.G0 = aL
	dI = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if dI == 20198044 {
		goto aB
	}
	fV = Fn2627(m, dI, 20198044)
	a = m.M
	if fV != 0 {
		goto aB
	}
	fW = *(*int32)(unsafe.Add(a, _consts[33]))
	Fn4116(m, fW, 16923486)
	a = m.M
	ax = -1
e:
	m.G0 = aL + 16
	if ax < 0 {
		b = c
		goto a
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(dH)))
	dL = f3 + 156
	f4 = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(f+12))) = f4
	*(*int32)(unsafe.Add(a, uint32(dL))) = 3401
	a7 = Fn2549(m, 20471568, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f+20))) = a7
	f5 = m.G0
	aM = f5 - 16
	m.G0 = aM
	dM = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if dM == 20198044 {
		goto aC
	}
	f6 = Fn2627(m, dM, 20198044)
	a = m.M
	if f6 != 0 {
		goto aC
	}
	f7 = *(*int32)(unsafe.Add(a, _consts[33]))
	Fn4116(m, f7, 16923486)
	a = m.M
	ay = -1
f:
	m.G0 = aM + 16
	if ay < 0 {
		b = c
		goto a
	}
	a8 = Fn2549(m, 20471584, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f+24))) = a8
	ge = m.G0
	aN = ge - 16
	m.G0 = aN
	dP = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if dP == 20198044 {
		goto aD
	}
	gf = Fn2627(m, dP, 20198044)
	a = m.M
	if gf != 0 {
		goto aD
	}
	gg = *(*int32)(unsafe.Add(a, _consts[33]))
	Fn4116(m, gg, 16923486)
	a = m.M
	az = -1
g:
	m.G0 = aN + 16
	if az < 0 {
		b = c
		goto a
	}
	a9 = 0
	dS = Fn2642(m, a9, 20471600, a9, l0, a9)
	a = m.M
	if dS == 0 {
		b = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f+8))) = dS
	ba = 0
	bb = Fn2642(m, ba, 20471620, ba, l0, ba)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f+4))) = bb
	gn = m.G0
	aO = gn - 16
	m.G0 = aO
	dT = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if dT == 20198044 {
		goto aE
	}
	gp = Fn2627(m, dT, 20198044)
	a = m.M
	if gp != 0 {
		goto aE
	}
	gq = *(*int32)(unsafe.Add(a, _consts[33]))
	Fn4116(m, gq, 16923486)
	a = m.M
	aA = -1
h:
	m.G0 = aO + 16
	if aA < 0 {
		b = c
		goto a
	}
	bc = Fn2549(m, 20471640, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f+28))) = bc
	gx = m.G0
	aP = gx - 16
	m.G0 = aP
	dW = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if dW == 20198044 {
		goto aF
	}
	gy = Fn2627(m, dW, 20198044)
	a = m.M
	if gy != 0 {
		goto aF
	}
	gz = *(*int32)(unsafe.Add(a, _consts[33]))
	Fn4116(m, gz, 16923486)
	a = m.M
	aB = -1
i:
	m.G0 = aP + 16
	if aB < 0 {
		b = c
		goto a
	}
	bd = Fn2549(m, 20471656, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f+32))) = bd
	gG = m.G0
	aQ = gG - 16
	m.G0 = aQ
	dZ = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if dZ == 20198044 {
		goto aG
	}
	gH = Fn2627(m, dZ, 20198044)
	a = m.M
	if gH != 0 {
		goto aG
	}
	gI = *(*int32)(unsafe.Add(a, _consts[33]))
	Fn4116(m, gI, 16923486)
	a = m.M
	aC = -1
j:
	m.G0 = aQ + 16
	if aC < 0 {
		b = c
		goto a
	}
	d2 = Fn1648(m, 1000000000)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f))) = d2
	if d2 == 0 {
		b = c
		goto a
	}
	d3 = 16933658
	d4 = Fn12685(m, d3)
	a = m.M
	if -1 < d4 {
		goto aP
	}
	gP = 0
	gQ = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4116(m, gQ, 16900328)
	a = m.M
	be = gP
aQ:
	*(*int32)(unsafe.Add(a, uint32(f+36))) = be
	if be == 0 {
		b = c
		goto a
	}
	d7 = 0
	d8 = 0
	aS = *(*int32)(unsafe.Add(a, _consts[9]))
	aT = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[50])))
	if aT == d8 {
		goto aR
	}
	gU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[50]))) = gU
	gV = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[51])))
	*(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[51]))) = gV + -1
	Fn2197(m, aT)
	a = m.M
	k = aT
aS:
	*(*int32)(unsafe.Add(a, uint32(k+12))) = 0
	ea = *(*int32)(unsafe.Add(a, _consts[9]))
	eb = *(*int32)(unsafe.Add(a, uint32(ea+3836)))
	ec = eb + 4
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	bf = k + -8
	*(*int32)(unsafe.Add(a, uint32(ed))) = bf
	ee = k + -4
	gW = *(*int32)(unsafe.Add(a, uint32(ee)))
	*(*int32)(unsafe.Add(a, uint32(ee))) = ed | gW&3
	*(*int32)(unsafe.Add(a, uint32(k+16))) = d7
	*(*int32)(unsafe.Add(a, uint32(k+8))) = d7
	ef = ea + 3824
	gX = *(*int32)(unsafe.Add(a, uint32(ef)))
	*(*int32)(unsafe.Add(a, uint32(ef))) = gX + 1
	*(*int32)(unsafe.Add(a, uint32(bf))) = eb
	*(*int32)(unsafe.Add(a, uint32(ec))) = bf
	d = k
aT:
	if d == 0 {
		b = c
		goto a
	}
	aU = 18982564
	e = 16972636
aU:
	eg = *(*int32)(unsafe.Add(a, uint32(aU)))
	if eg == 0 {
		goto aV
	}
	gY = m.T0[eg].(func(*base.Module) int32)(m)
	a = m.M
	if gY == 0 {
		goto ap
	}
aV:
	eh = -1
	if e&3 == 0 {
		p = e
		goto b
	}
	gZ = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if gZ != 0 {
		goto aW
	}
	es = e - e
aX:
	et = 0
	g = Fn3082(m, e, es, et)
	a = m.M
	if g == et {
		b = eh
		goto a
	}
	if g == 0 {
		goto aH
	}
	g4 = *(*int32)(unsafe.Add(a, uint32(d+4)))
	g5 = *(*int32)(unsafe.Add(a, uint32(g4+84)))
	if g5&33554432 == 0 {
		goto aH
	}
	eu = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < eu {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = eu + 1
aY:
	g6 = *(*int32)(unsafe.Add(a, uint32(d+16)))
	ev = d + 8
	bj = *(*int32)(unsafe.Add(a, uint32(ev)))
	if g6 <= bj {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(ev))) = bj + 1
	g7 = *(*int32)(unsafe.Add(a, uint32(d+12)))
	*(*int32)(unsafe.Add(a, uint32(g7+bj<<2))) = g
	bk = 0
aI:
	if bk != 0 {
		b = eh
		goto a
	}
	ew = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ew {
		goto ap
	}
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ex
	if ex != 0 {
		goto ap
	}
	Fn2144(m, g)
	a = m.M
ap:
	ey = *(*int32)(unsafe.Add(a, uint32(aU+4)))
	if ey != 0 {
		aU = aU + 8
		e = ey
		goto aU
	}
	ez = Fn12538(m, 2)
	a = m.M
	if 1 <= ez {
		goto a0
	}
	eA = -1
a1:
	if -1 < eA {
		goto a2
	}
	g9 = *(*int32)(unsafe.Add(a, _consts[32]))
	Fn4116(m, g9, 16944630)
	a = m.M
	return -1
a:
	return b
aM:
	aE = 20471680
	di = 20
a3:
	fy = *(*int32)(unsafe.Add(a, uint32(aE+4)))
	h = Fn1648(m, fy)
	a = m.M
	if h == 0 {
		goto aq
	}
	fz = *(*int32)(unsafe.Add(a, uint32(aE)))
	fA = Fn1870(m, l, fz, h)
	a = m.M
	aF = *(*int32)(unsafe.Add(a, uint32(h)))
	if fA != -1 {
		goto a4
	}
	if 1073741823 < aF {
		goto aq
	}
	dj = aF + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = dj
	if dj != 0 {
		goto aq
	}
	Fn2144(m, h)
	a = m.M
aq:
	dk = -1
	dl = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < dl {
		aY = dk
		goto ar
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = dm
	if dm != 0 {
		aY = dk
		goto ar
	}
	Fn2144(m, l)
	a = m.M
	aZ = -1
	goto ax
ar:
	aZ = aY
	goto ax
a5:
	fB = Fn4655(m, l0, 16844428, l)
	a = m.M
	aY = fB
	goto ar
a4:
	if 1073741823 < aF {
		goto aJ
	}
	dn = aF + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = dn
	if dn != 0 {
		goto aJ
	}
	Fn2144(m, h)
	a = m.M
aJ:
	do = di + -1
	if do != 0 {
		aE = aE + 8
		di = do
		goto a3
	}
	goto a5
aN:
	aG = 20471840
	dp = 3
a6:
	fC = *(*int32)(unsafe.Add(a, uint32(aG+4)))
	i = Fn1648(m, fC)
	a = m.M
	if i == 0 {
		goto as
	}
	fD = *(*int32)(unsafe.Add(a, uint32(aG)))
	fE = Fn1870(m, n, fD, i)
	a = m.M
	aH = *(*int32)(unsafe.Add(a, uint32(i)))
	if fE != -1 {
		goto a7
	}
	if 1073741823 < aH {
		goto as
	}
	dq = aH + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = dq
	if dq != 0 {
		goto as
	}
	Fn2144(m, i)
	a = m.M
as:
	dr = -1
	ds = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ds {
		a0 = dr
		goto at
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = dt
	if dt != 0 {
		a0 = dr
		goto at
	}
	Fn2144(m, n)
	a = m.M
	a1 = -1
	goto ay
at:
	a1 = a0
	goto ay
a8:
	fF = Fn4655(m, l0, 16844391, n)
	a = m.M
	a0 = fF
	goto at
a7:
	if 1073741823 < aH {
		goto aK
	}
	du = aH + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = du
	if du != 0 {
		goto aK
	}
	Fn2144(m, i)
	a = m.M
aK:
	dv = dp + -1
	if dv != 0 {
		aG = aG + 8
		dp = dv
		goto a6
	}
	goto a8
aO:
	aI = 20471872
	dw = 96
a9:
	fG = *(*int32)(unsafe.Add(a, uint32(aI+4)))
	j = Fn1648(m, fG)
	a = m.M
	if j == 0 {
		goto au
	}
	fH = *(*int32)(unsafe.Add(a, uint32(aI)))
	fI = Fn1870(m, o, fH, j)
	a = m.M
	aJ = *(*int32)(unsafe.Add(a, uint32(j)))
	if fI != -1 {
		goto ba
	}
	if 1073741823 < aJ {
		goto au
	}
	dx = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = dx
	if dx != 0 {
		goto au
	}
	Fn2144(m, j)
	a = m.M
au:
	dy = -1
	dz = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < dz {
		a2 = dy
		goto av
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = dA
	if dA != 0 {
		a2 = dy
		goto av
	}
	Fn2144(m, o)
	a = m.M
	a3 = -1
	goto az
av:
	a3 = a2
	goto az
bb:
	fJ = Fn4655(m, l0, 16844414, o)
	a = m.M
	a2 = fJ
	goto av
ba:
	if 1073741823 < aJ {
		goto aL
	}
	dB = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = dB
	if dB != 0 {
		goto aL
	}
	Fn2144(m, j)
	a = m.M
aL:
	dC = dw + -1
	if dC != 0 {
		aI = aI + 8
		dw = dC
		goto a9
	}
	goto bb
aA:
	if dD != 0 {
		goto bc
	}
	dF = -1
	fN = Fn4117(m)
	a = m.M
	if fN != 0 {
		aw = dF
		goto d
	}
	fO = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4116(m, fO, 16986391)
	a = m.M
	aw = dF
	goto d
bc:
	dG = Fn2105(m, l0)
	a = m.M
	if dG == 0 {
		fP = *(*int32)(unsafe.Add(a, _consts[1]))
		fQ = Fn2106(m, l0)
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(aK))) = fQ
		fR = Fn4103(m, fP, 16964383, aK)
		a = m.M
		aw = -1
		goto d
	}
	fS = Fn1870(m, dG, 16862873, dD)
	a = m.M
	aw = fS
	goto d
aB:
	if a6 != 0 {
		goto bd
	}
	dJ = -1
	fX = Fn4117(m)
	a = m.M
	if fX != 0 {
		ax = dJ
		goto e
	}
	fY = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4116(m, fY, 16986391)
	a = m.M
	ax = dJ
	goto e
bd:
	dK = Fn2105(m, l0)
	a = m.M
	if dK == 0 {
		fZ = *(*int32)(unsafe.Add(a, _consts[1]))
		f0 = Fn2106(m, l0)
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(aL))) = f0
		f1 = Fn4103(m, fZ, 16964383, aL)
		a = m.M
		ax = -1
		goto e
	}
	f2 = Fn1870(m, dK, 16794920, a6)
	a = m.M
	ax = f2
	goto e
aC:
	if a7 != 0 {
		goto be
	}
	dN = -1
	f8 = Fn4117(m)
	a = m.M
	if f8 != 0 {
		ay = dN
		goto f
	}
	f9 = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4116(m, f9, 16986391)
	a = m.M
	ay = dN
	goto f
be:
	dO = Fn2105(m, l0)
	a = m.M
	if dO == 0 {
		ga = *(*int32)(unsafe.Add(a, _consts[1]))
		gb = Fn2106(m, l0)
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(aM))) = gb
		gc = Fn4103(m, ga, 16964383, aM)
		a = m.M
		ay = -1
		goto f
	}
	gd = Fn1870(m, dO, 16794935, a7)
	a = m.M
	ay = gd
	goto f
aD:
	if a8 != 0 {
		goto bf
	}
	dQ = -1
	gh = Fn4117(m)
	a = m.M
	if gh != 0 {
		az = dQ
		goto g
	}
	gi = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4116(m, gi, 16986391)
	a = m.M
	az = dQ
	goto g
bf:
	dR = Fn2105(m, l0)
	a = m.M
	if dR == 0 {
		gj = *(*int32)(unsafe.Add(a, _consts[1]))
		gk = Fn2106(m, l0)
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(aN))) = gk
		gl = Fn4103(m, gj, 16964383, aN)
		a = m.M
		az = -1
		goto g
	}
	gm = Fn1870(m, dR, 16907215, a8)
	a = m.M
	az = gm
	goto g
aE:
	if bb != 0 {
		goto bg
	}
	dU = -1
	gr = Fn4117(m)
	a = m.M
	if gr != 0 {
		aA = dU
		goto h
	}
	gs = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4116(m, gs, 16986391)
	a = m.M
	aA = dU
	goto h
bg:
	dV = Fn2105(m, l0)
	a = m.M
	if dV == 0 {
		gt = *(*int32)(unsafe.Add(a, _consts[1]))
		gu = Fn2106(m, l0)
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(aO))) = gu
		gv = Fn4103(m, gt, 16964383, aO)
		a = m.M
		aA = -1
		goto h
	}
	gw = Fn1870(m, dV, 16782337, bb)
	a = m.M
	aA = gw
	goto h
aF:
	if bc != 0 {
		goto bh
	}
	dX = -1
	gA = Fn4117(m)
	a = m.M
	if gA != 0 {
		aB = dX
		goto i
	}
	gB = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4116(m, gB, 16986391)
	a = m.M
	aB = dX
	goto i
bh:
	dY = Fn2105(m, l0)
	a = m.M
	if dY == 0 {
		gC = *(*int32)(unsafe.Add(a, _consts[1]))
		gD = Fn2106(m, l0)
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(aP))) = gD
		gE = Fn4103(m, gC, 16964383, aP)
		a = m.M
		aB = -1
		goto i
	}
	gF = Fn1870(m, dY, 16794956, bc)
	a = m.M
	aB = gF
	goto i
aG:
	if bd != 0 {
		goto bi
	}
	d0 = -1
	gJ = Fn4117(m)
	a = m.M
	if gJ != 0 {
		aC = d0
		goto j
	}
	gK = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4116(m, gK, 16986391)
	a = m.M
	aC = d0
	goto j
bi:
	d1 = Fn2105(m, l0)
	a = m.M
	if d1 == 0 {
		gL = *(*int32)(unsafe.Add(a, _consts[1]))
		gM = Fn2106(m, l0)
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(aQ))) = gM
		gN = Fn4103(m, gL, 16964383, aQ)
		a = m.M
		aC = -1
		goto j
	}
	gO = Fn1870(m, d1, 16794975, bd)
	a = m.M
	aC = gO
	goto j
aP:
	aR = 0
	d5 = Fn3050(m, d3, d4, 1, aR, aR)
	a = m.M
	if d5 == aR {
		d6 = aR
		goto bj
	}
	gR = 0
	gS = *(*int32)(unsafe.Add(a, _consts[9]))
	gT = Fn3053(m, gS, d5, gR)
	a = m.M
	d6 = gT
bj:
	be = d6
	goto aQ
bk:
	d = d8
	goto aT
aR:
	d9 = Fn4220(m, 20187664)
	a = m.M
	if d9 == 0 {
		goto bk
	}
	k = d9
	goto aS
c:
	es = aD - e
	goto aX
b:
	ej = p + -5
	ek = p + -4
bl:
	el = 4
	em = ej + el
	bh = ek + el
	en = *(*int32)(unsafe.Add(a, uint32(bh)))
	eo = -2139062144
	if (16843008-en|en)&eo == eo {
		ej = em
		ek = bh
		goto bl
	}
	ep = em
	bi = bh
bm:
	eq = 1
	er = ep + eq
	g3 = int32(*(*uint8)(unsafe.Add(a, uint32(bi))))
	if g3 != 0 {
		ep = er
		bi = bi + eq
		goto bm
	}
	aD = er
	goto c
aW:
	aV = e + 1
	if aV&3 == 0 {
		p = aV
		goto b
	}
	g0 = int32(*(*uint8)(unsafe.Add(a, uint32(aV))))
	if g0 == 0 {
		aD = aV
		goto c
	}
	aW = e + 2
	if aW&3 == 0 {
		p = aW
		goto b
	}
	g1 = int32(*(*uint8)(unsafe.Add(a, uint32(aW))))
	if g1 == 0 {
		aD = aW
		goto c
	}
	ei = 3
	aX = e + ei
	if aX&ei == 0 {
		p = aX
		goto b
	}
	g2 = int32(*(*uint8)(unsafe.Add(a, uint32(aX))))
	if g2 == 0 {
		aD = aX
		goto c
	}
	bg = e + 4
	if bg&3 != 0 {
		aD = bg
		goto c
	}
	p = bg
	goto b
aH:
	Fn4147(m, 16960581, 569)
	a = m.M
	bk = -1
	goto aI
aZ:
	g8 = Fn1566(m, d, g)
	a = m.M
	bk = g8
	goto aI
a2:
	ha = Fn4654(m, l0, 16835120, d)
	a = m.M
	if d == 0 {
		goto aw
	}
	eB = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < eB {
		goto aw
	}
	eC = eB + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = eC
	if eC != 0 {
		goto aw
	}
	Fn2144(m, d)
	a = m.M
aw:
	b = ha
	goto a
a0:
	*(*int32)(unsafe.Add(a, uint32(f+40))) = ez
	eA = 0
	goto a1
}
func Fn7069(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var U, ap, V, W, aq, ar, as, X, at, co, au, Y, Z, av, aw, cp int32
	var ax, cq, cr, ay, az, aA, aB, B, aC, cs, aa, aD, ct, i, aE, e int32
	var aF, cu, aG, cv, cw, aH, cx, cy, aI, aJ, cz, cA, aK, cB, cC, aL int32
	var aM, c, cD, cE, ab, ac, aN, cF, j, aO, f, aP, cG, aQ, cH, cI int32
	var aR, cJ, cK, aS, aT, cL, cM, aU, cN, cO, aV, aW, b, ad, aX, ae int32
	var af, aY, aZ, a0, ag, a1, cP, a2, ah, ai, aj, a3, ak, al, a4, a5 int32
	var a6, am, a7, cQ, a8, an, ao, a9, cR, cS, ba, cT, cU, bb, cV, cW int32
	var bc, bd, be, C, bf, x, bg, cX, cY, D, bh, bi, bj, bk, g, bl int32
	var cZ, c0, bm, c1, c2, bn, c3, c4, bo, bp, k, bq, br, c5, c6, bs int32
	var c7, c8, bt, c9, da, l, n, bu, bv, z, s, bw, bx, by, bz, bA int32
	var bB, bC, bD, bE, bF, db, dc, bG, E, bH, h, bI, dd, de, bJ, df int32
	var dg, bK, dh, di, bL, bM, o, bN, bO, dj, dk, bP, dl, dm, bQ, dn int32
	var do, p, q, bR, bS, A, r, bT, bU, bV, bW, bX, bY, d, bZ, b0 int32
	var b1, b2, b3, y, b4, b5, b6, b7, b8, b9 int32
	var t, F, G, H, I, J, K, L, ca, u, cb, cc, cd, ce, v, N int64
	var O, P, Q, R, S, T, cf, w, cg, ch, ci, cj, ck, cl, cm, cn int64
	_, _, _, _ = cy, cC, cK, cO
	U = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if U == 20477916 {
		goto E
	}
	ap = 20477916
	V = *(*int32)(unsafe.Add(a, uint32(U+172)))
	if V != 0 {
		goto F
	}
	W = U
G:
	if W != ap {
		goto H
	}
	Z = 1
n:
	if Z == 0 {
		return 20199428
	}
E:
	av = 20198636
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(l0+12))))
	if aw == 0 {
		ax = av
		goto I
	}
	cp = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	ax = cp
I:
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(l1+12))))
	if cq == 0 {
		ay = av
		goto J
	}
	cr = *(*int32)(unsafe.Add(a, uint32(l1+24)))
	ay = cr
J:
	if ax != ay {
		goto K
	}
	az = 13
	t = *(*int64)(unsafe.Add(a, uint32(l0+az)))
	F = 56
	G = 65280
	H = 40
	I = 16711680
	J = 24
	K = 4278190080
	L = 8
	ca = t<<(uint(F)%64) | t&G<<(uint(H)%64) | (t&I<<(uint(J)%64) | t&K<<(uint(L)%64)) | (int64(uint64(t)>>(uint(L)%64))&K | int64(uint64(t)>>(uint(J)%64))&I | (int64(uint64(t)>>(uint(H)%64))&G | int64(uint64(t)>>(uint(F)%64))))
	u = *(*int64)(unsafe.Add(a, uint32(l1+az)))
	cb = u<<(uint(F)%64) | u&G<<(uint(H)%64) | (u&I<<(uint(J)%64) | u&K<<(uint(L)%64)) | (int64(uint64(u)>>(uint(L)%64))&K | int64(uint64(u)>>(uint(J)%64))&I | (int64(uint64(u)>>(uint(H)%64))&G | int64(uint64(u)>>(uint(F)%64))))
	if ca != cb {
		cm = cb
		cn = ca
		goto o
	}
	aA = 21
	aB = int32(*(*uint16)(unsafe.Add(a, uint32(l0+aA))))
	B = 8
	cc = 65535
	cd = base.I64_extend_i32_u(aB<<(uint(B)%32)|int32(uint32(aB)>>(uint(B)%32))) & cc
	aC = int32(*(*uint16)(unsafe.Add(a, uint32(l1+aA))))
	ce = base.I64_extend_i32_u(aC<<(uint(B)%32)|int32(uint32(aC)>>(uint(B)%32))) & cc
	if cd != ce {
		cm = ce
		cn = cd
		goto o
	}
	y = 0
L:
	switch l2 {
	default:
	case 1:
		goto M
	case 2:
		goto N
	case 3:
		goto O
	case 4:
		goto P
	case 5:
		goto Q
	}
	if y < 0 {
		goto R
	}
	b6 = 20150632
S:
	return b6
i:
	Z = Y
	goto n
F:
	ar = 0
	as = *(*int32)(unsafe.Add(a, uint32(V+8)))
	if as < 1 {
		Y = ar
		goto i
	}
	X = V + 16
	at = as
T:
	co = *(*int32)(unsafe.Add(a, uint32(X)))
	if co == ap {
		goto U
	}
	au = at + -1
	if au == 0 {
		Y = ar
		goto i
	}
	X = X + 4
	at = au
	goto T
V:
	Y = 0
	goto i
H:
	aq = *(*int32)(unsafe.Add(a, uint32(W+128)))
	if aq != 0 {
		W = aq
		goto G
	}
	goto V
U:
	Z = 1
	goto n
o:
	if uint64(cn) < uint64(cm) {
		goto W
	}
	b3 = 1
X:
	y = b3
	goto L
K:
	if aw != 0 {
		goto Y
	}
	aa = 20198636
Z:
	aD = 16796775
	ct = m.G0
	i = ct - 48
	m.G0 = i
	aE = 20198636
	if aa == aE {
		c = aE
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(i)+32)) = l0
	e = Fn869(m, aa, aD, 16985065, i+32)
	a = m.M
	if e != 20198636 {
		goto aa
	}
	c = e
b:
	m.G0 = i + 48
	if c != 0 {
		goto ab
	}
	return 0
Y:
	cs = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	aa = cs
	goto Z
ab:
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(l1+12))))
	if cD != 0 {
		goto ac
	}
	ab = 20198636
ad:
	ac = 0
	aN = 16796775
	cF = m.G0
	j = cF - 48
	m.G0 = j
	aO = 20198636
	if ab == aO {
		b = aO
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(j)+32)) = l1
	f = Fn869(m, ab, aN, 16985065, j+32)
	a = m.M
	if f != 20198636 {
		goto ae
	}
	b = f
c:
	m.G0 = j + 48
	if b == 0 {
		d = ac
		goto a
	}
	if c == b {
		goto af
	}
	ad = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if ad == 20474960 {
		goto ag
	}
	aX = 20474960
	ae = *(*int32)(unsafe.Add(a, uint32(ad+172)))
	if ae != 0 {
		goto ah
	}
	af = ad
ai:
	if af != aX {
		goto aj
	}
	ai = 1
p:
	if ai == 0 {
		goto f
	}
ag:
	aj = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if aj == 20474960 {
		goto ak
	}
	a3 = 20474960
	ak = *(*int32)(unsafe.Add(a, uint32(aj+172)))
	if ak != 0 {
		goto al
	}
	al = aj
am:
	if al != a3 {
		goto an
	}
	ao = 1
q:
	if ao == 0 {
		goto f
	}
ak:
	a9 = 12
	cR = *(*int32)(unsafe.Add(a, uint32(c+a9)))
	cS = *(*int32)(unsafe.Add(a, uint32(b+a9)))
	if cR != cS {
		goto f
	}
	ba = 16
	cT = *(*int32)(unsafe.Add(a, uint32(c+ba)))
	cU = *(*int32)(unsafe.Add(a, uint32(b+ba)))
	if cT != cU {
		goto f
	}
	bb = 20
	cV = *(*int32)(unsafe.Add(a, uint32(c+bb)))
	cW = *(*int32)(unsafe.Add(a, uint32(b+bb)))
	if cV != cW {
		goto f
	}
af:
	bc = 13
	v = *(*int64)(unsafe.Add(a, uint32(l0+bc)))
	N = 56
	O = 65280
	P = 40
	Q = 16711680
	R = 24
	S = 4278190080
	T = 8
	cf = v<<(uint(N)%64) | v&O<<(uint(P)%64) | (v&Q<<(uint(R)%64) | v&S<<(uint(T)%64)) | (int64(uint64(v)>>(uint(T)%64))&S | int64(uint64(v)>>(uint(R)%64))&Q | (int64(uint64(v)>>(uint(P)%64))&O | int64(uint64(v)>>(uint(N)%64))))
	w = *(*int64)(unsafe.Add(a, uint32(l1+bc)))
	cg = w<<(uint(N)%64) | w&O<<(uint(P)%64) | (w&Q<<(uint(R)%64) | w&S<<(uint(T)%64)) | (int64(uint64(w)>>(uint(T)%64))&S | int64(uint64(w)>>(uint(R)%64))&Q | (int64(uint64(w)>>(uint(P)%64))&O | int64(uint64(w)>>(uint(N)%64))))
	if cf != cg {
		ck = cg
		cl = cf
		goto r
	}
	bd = 21
	be = int32(*(*uint16)(unsafe.Add(a, uint32(l0+bd))))
	C = 8
	ch = 65535
	ci = base.I64_extend_i32_u(be<<(uint(C)%32)|int32(uint32(be)>>(uint(C)%32))) & ch
	bf = int32(*(*uint16)(unsafe.Add(a, uint32(l1+bd))))
	cj = base.I64_extend_i32_u(bf<<(uint(C)%32)|int32(uint32(bf)>>(uint(C)%32))) & ch
	if ci != cj {
		ck = cj
		cl = ci
		goto r
	}
	E = 0
ao:
	if l2&-2 != 2 {
		r = E
		goto j
	}
	if E != 0 {
		r = E
		goto j
	}
	bH = -1
	h = Fn7076(m, l0)
	a = m.M
	if h == 0 {
		A = bH
		goto g
	}
	if h == c {
		goto s
	}
	bI = 12
	dd = *(*int32)(unsafe.Add(a, uint32(h+bI)))
	de = *(*int32)(unsafe.Add(a, uint32(c+bI)))
	if dd == de {
		goto ap
	}
	p = h
	q = 1
d:
	bR = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bR {
		A = q
		goto g
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bS
	if bS != 0 {
		A = q
		goto g
	}
	Fn2144(m, p)
	a = m.M
	A = q
g:
	switch A + 1 {
	case 0:
		d = ac
		goto a
	case 1:
		goto aq
	default:
		r = 1
	}
j:
	switch l2 {
	default:
	case 1:
		goto ar
	case 2:
		goto as
	case 3:
		goto at
	case 4:
		goto au
	case 5:
		goto av
	}
	if r < 0 {
		goto aw
	}
	bV = 20150632
ax:
	d = bV
a:
	bZ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bZ {
		goto t
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = b0
	if b0 != 0 {
		goto t
	}
	Fn2144(m, c)
	a = m.M
t:
	if b == 0 {
		goto k
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < b1 {
		goto k
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = b2
	if b2 != 0 {
		goto k
	}
	Fn2144(m, b)
	a = m.M
k:
	return d
aa:
	if e == 0 {
		c = e
		goto b
	}
	aF = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if aF == 20474960 {
		goto ay
	}
	cu = Fn2627(m, aF, 20474960)
	a = m.M
	if cu == 0 {
		goto az
	}
ay:
	aG = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if aG != -1 {
		goto aA
	}
	cv = *(*int32)(unsafe.Add(a, uint32(e+16)))
	if cv == 0 {
		goto aB
	}
	c = e
	goto b
u:
	Fn2144(m, e)
	a = m.M
	c = 0
	goto b
az:
	cz = *(*int32)(unsafe.Add(a, uint32(e+4)))
	cA = *(*int32)(unsafe.Add(a, uint32(cz+12)))
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = aD
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = cA
	aK = 0
	cB = *(*int32)(unsafe.Add(a, _consts[33]))
	cC = Fn4103(m, cB, 17044639, i+16)
	a = m.M
	aL = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aL {
		c = aK
		goto b
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aM
	if aM != 0 {
		c = aK
		goto b
	}
	goto u
v:
	*(*int32)(unsafe.Add(a, uint32(i))) = e
	aH = 0
	cx = *(*int32)(unsafe.Add(a, _consts[0]))
	cy = Fn4103(m, cx, 16980265, i)
	a = m.M
	aI = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aI {
		c = aH
		goto b
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aJ
	if aJ == 0 {
		goto u
	}
	c = aH
	goto b
aA:
	if uint32(aG+-1) <= 4294967293 {
		goto v
	}
	c = e
	goto b
aB:
	cw = *(*int32)(unsafe.Add(a, uint32(e+20)))
	if cw < 1 {
		goto v
	}
	c = e
	goto b
ac:
	cE = *(*int32)(unsafe.Add(a, uint32(l1+24)))
	ab = cE
	goto ad
ae:
	if f == 0 {
		b = f
		goto c
	}
	aP = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if aP == 20474960 {
		goto aC
	}
	cG = Fn2627(m, aP, 20474960)
	a = m.M
	if cG == 0 {
		goto aD
	}
aC:
	aQ = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if aQ != -1 {
		goto aE
	}
	cH = *(*int32)(unsafe.Add(a, uint32(f+16)))
	if cH == 0 {
		goto aF
	}
	b = f
	goto c
w:
	Fn2144(m, f)
	a = m.M
	b = 0
	goto c
aD:
	cL = *(*int32)(unsafe.Add(a, uint32(f+4)))
	cM = *(*int32)(unsafe.Add(a, uint32(cL+12)))
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = aN
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = cM
	aU = 0
	cN = *(*int32)(unsafe.Add(a, _consts[33]))
	cO = Fn4103(m, cN, 17044639, j+16)
	a = m.M
	aV = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aV {
		b = aU
		goto c
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aW
	if aW != 0 {
		b = aU
		goto c
	}
	goto w
x:
	*(*int32)(unsafe.Add(a, uint32(j))) = f
	aR = 0
	cJ = *(*int32)(unsafe.Add(a, _consts[0]))
	cK = Fn4103(m, cJ, 16980265, j)
	a = m.M
	aS = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aS {
		b = aR
		goto c
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aT
	if aT == 0 {
		goto w
	}
	b = aR
	goto c
aE:
	if uint32(aQ+-1) <= 4294967293 {
		goto x
	}
	b = f
	goto c
aF:
	cI = *(*int32)(unsafe.Add(a, uint32(f+20)))
	if cI < 1 {
		goto x
	}
	b = f
	goto c
r:
	if uint64(cl) < uint64(ck) {
		goto aG
	}
	bG = 1
aH:
	E = bG
	goto ao
f:
	if c == 20198636 {
		goto y
	}
	if b == 20198636 {
		goto y
	}
	x = Fn7070(m, l0, l1)
	a = m.M
	if x == 0 {
		d = ac
		goto a
	}
	bg = *(*int32)(unsafe.Add(a, uint32(x+12)))
	if bg != 0 {
		D = bg
		goto aI
	}
	cX = *(*int32)(unsafe.Add(a, uint32(x+20)))
	cY = *(*int32)(unsafe.Add(a, uint32(x+16)))
	D = cX | cY
aI:
	bh = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bh {
		goto z
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bi
	if bi != 0 {
		goto z
	}
	Fn2144(m, x)
	a = m.M
z:
	if l2&-2 != 2 {
		s = D
		goto A
	}
	if D != 0 {
		s = D
		goto A
	}
	bj = 0
	bk = -1
	g = Fn7076(m, l0)
	a = m.M
	if g == bj {
		z = bk
		goto h
	}
	if g == c {
		goto B
	}
	bl = 12
	cZ = *(*int32)(unsafe.Add(a, uint32(g+bl)))
	c0 = *(*int32)(unsafe.Add(a, uint32(c+bl)))
	if cZ == c0 {
		goto aJ
	}
	l = g
	n = 1
e:
	bu = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bu {
		z = n
		goto h
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bv
	if bv != 0 {
		z = n
		goto h
	}
	Fn2144(m, l)
	a = m.M
	z = n
h:
	if z == -1 {
		d = bj
		goto a
	}
	s = base.B2i32(z != 0)
A:
	switch l2 {
	default:
	case 1:
		goto aK
	case 2:
		goto aL
	case 3:
		goto aM
	case 4:
		goto aN
	case 5:
		goto aO
	}
	if s < 0 {
		goto aP
	}
	by = 20150632
aQ:
	d = by
	goto a
l:
	ai = ah
	goto p
ah:
	aZ = 0
	a0 = *(*int32)(unsafe.Add(a, uint32(ae+8)))
	if a0 < 1 {
		ah = aZ
		goto l
	}
	ag = ae + 16
	a1 = a0
aR:
	cP = *(*int32)(unsafe.Add(a, uint32(ag)))
	if cP == aX {
		goto aS
	}
	a2 = a1 + -1
	if a2 == 0 {
		ah = aZ
		goto l
	}
	ag = ag + 4
	a1 = a2
	goto aR
aT:
	ah = 0
	goto l
aj:
	aY = *(*int32)(unsafe.Add(a, uint32(af+128)))
	if aY != 0 {
		af = aY
		goto ai
	}
	goto aT
aS:
	ai = 1
	goto p
m:
	ao = an
	goto q
al:
	a5 = 0
	a6 = *(*int32)(unsafe.Add(a, uint32(ak+8)))
	if a6 < 1 {
		an = a5
		goto m
	}
	am = ak + 16
	a7 = a6
aU:
	cQ = *(*int32)(unsafe.Add(a, uint32(am)))
	if cQ == a3 {
		goto aV
	}
	a8 = a7 + -1
	if a8 == 0 {
		an = a5
		goto m
	}
	am = am + 4
	a7 = a8
	goto aU
aW:
	an = 0
	goto m
an:
	a4 = *(*int32)(unsafe.Add(a, uint32(al+128)))
	if a4 != 0 {
		al = a4
		goto am
	}
	goto aW
aV:
	ao = 1
	goto q
y:
	switch l2 + -2 {
	case 0:
		goto aX
	case 1:
		goto aY
	default:
	}
	db = 0
	dc = *(*int32)(unsafe.Add(a, _consts[33]))
	Fn4116(m, dc, 16844122)
	a = m.M
	d = db
	goto a
B:
	bo = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bo {
		goto C
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bp
	if bp != 0 {
		goto C
	}
	Fn2144(m, g)
	a = m.M
C:
	k = Fn7076(m, l1)
	a = m.M
	if k == 0 {
		z = bk
		goto h
	}
	if k != b {
		goto aZ
	}
	l = k
	n = 0
	goto e
aJ:
	bm = 16
	c1 = *(*int32)(unsafe.Add(a, uint32(g+bm)))
	c2 = *(*int32)(unsafe.Add(a, uint32(c+bm)))
	if c1 != c2 {
		l = g
		n = 1
		goto e
	}
	bn = 20
	c3 = *(*int32)(unsafe.Add(a, uint32(g+bn)))
	c4 = *(*int32)(unsafe.Add(a, uint32(c+bn)))
	if c3 == c4 {
		goto B
	}
	l = g
	n = 1
	goto e
aZ:
	bq = 1
	br = 12
	c5 = *(*int32)(unsafe.Add(a, uint32(k+br)))
	c6 = *(*int32)(unsafe.Add(a, uint32(b+br)))
	if c5 != c6 {
		l = k
		n = bq
		goto e
	}
	bs = 16
	c7 = *(*int32)(unsafe.Add(a, uint32(k+bs)))
	c8 = *(*int32)(unsafe.Add(a, uint32(b+bs)))
	if c7 != c8 {
		l = k
		n = bq
		goto e
	}
	bt = 20
	c9 = *(*int32)(unsafe.Add(a, uint32(k+bt)))
	da = *(*int32)(unsafe.Add(a, uint32(b+bt)))
	l = k
	n = base.B2i32(c9 != da)
	goto e
aO:
	if -1 < s {
		goto a0
	}
	bB = 20150632
a1:
	d = bB
	goto a
aK:
	if s < 1 {
		goto a2
	}
	bA = 20150632
a3:
	d = bA
	goto a
aN:
	if 0 < s {
		goto a4
	}
	bz = 20150632
a5:
	d = bz
	goto a
aM:
	if s != 0 {
		goto a6
	}
	bx = 20150632
a7:
	d = bx
	goto a
aL:
	if s != 0 {
		goto a8
	}
	bw = 20150616
a9:
	d = bw
	goto a
a8:
	bw = 20150632
	goto a9
a6:
	bx = 20150616
	goto a7
aP:
	by = 20150616
	goto aQ
a4:
	bz = 20150616
	goto a5
a2:
	bA = 20150616
	goto a3
a0:
	bB = 20150616
	goto a1
aY:
	bE = 20150616
	bF = *(*int32)(unsafe.Add(a, _consts[90]))
	if 1073741823 < bF {
		d = bE
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[90])) = bF + 1
	d = bE
	goto a
aX:
	bC = 20150632
	bD = *(*int32)(unsafe.Add(a, _consts[91]))
	if 1073741823 < bD {
		d = bC
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[91])) = bD + 1
	d = bC
	goto a
aG:
	bG = -1
	goto aH
aq:
	r = 0
	goto j
s:
	bL = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bL {
		goto D
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bM
	if bM != 0 {
		goto D
	}
	Fn2144(m, h)
	a = m.M
D:
	o = Fn7076(m, l1)
	a = m.M
	if o == 0 {
		A = bH
		goto g
	}
	if o != b {
		goto ba
	}
	p = o
	q = 0
	goto d
ap:
	bJ = 16
	df = *(*int32)(unsafe.Add(a, uint32(h+bJ)))
	dg = *(*int32)(unsafe.Add(a, uint32(c+bJ)))
	if df != dg {
		p = h
		q = 1
		goto d
	}
	bK = 20
	dh = *(*int32)(unsafe.Add(a, uint32(h+bK)))
	di = *(*int32)(unsafe.Add(a, uint32(c+bK)))
	if dh == di {
		goto s
	}
	p = h
	q = 1
	goto d
ba:
	bN = 1
	bO = 12
	dj = *(*int32)(unsafe.Add(a, uint32(o+bO)))
	dk = *(*int32)(unsafe.Add(a, uint32(b+bO)))
	if dj != dk {
		p = o
		q = bN
		goto d
	}
	bP = 16
	dl = *(*int32)(unsafe.Add(a, uint32(o+bP)))
	dm = *(*int32)(unsafe.Add(a, uint32(b+bP)))
	if dl != dm {
		p = o
		q = bN
		goto d
	}
	bQ = 20
	dn = *(*int32)(unsafe.Add(a, uint32(o+bQ)))
	do = *(*int32)(unsafe.Add(a, uint32(b+bQ)))
	p = o
	q = base.B2i32(dn != do)
	goto d
av:
	if -1 < r {
		goto bb
	}
	bY = 20150632
bc:
	d = bY
	goto a
ar:
	if r < 1 {
		goto bd
	}
	bX = 20150632
be:
	d = bX
	goto a
au:
	if 0 < r {
		goto bf
	}
	bW = 20150632
bg:
	d = bW
	goto a
at:
	if r != 0 {
		goto bh
	}
	bU = 20150632
bi:
	d = bU
	goto a
as:
	if r != 0 {
		goto bj
	}
	bT = 20150616
bk:
	d = bT
	goto a
bj:
	bT = 20150632
	goto bk
bh:
	bU = 20150616
	goto bi
aw:
	bV = 20150616
	goto ax
bf:
	bW = 20150616
	goto bg
bd:
	bX = 20150616
	goto be
bb:
	bY = 20150616
	goto bc
W:
	b3 = -1
	goto X
Q:
	if -1 < y {
		goto bl
	}
	b9 = 20150632
bm:
	return b9
M:
	if y < 1 {
		goto bn
	}
	b8 = 20150632
bo:
	return b8
P:
	if 0 < y {
		goto bp
	}
	b7 = 20150632
bq:
	return b7
O:
	if y != 0 {
		goto br
	}
	b5 = 20150632
bs:
	return b5
N:
	if y != 0 {
		goto bt
	}
	b4 = 20150616
bu:
	return b4
bt:
	b4 = 20150632
	goto bu
br:
	b5 = 20150616
	goto bs
R:
	b6 = 20150616
	goto S
bp:
	b7 = 20150616
	goto bq
bn:
	b8 = 20150616
	goto bo
bl:
	b9 = 20150616
	goto bm
}
func Fn7477(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var cO, b, aU, am, cP, an, cQ, L, aV, aW, cR, cS, cT, aX, cU, cV int32
	var cW, cX, cY, N, cZ, z, c0, ao, c1, c2, c3, c4, c5, c6, c7, aY int32
	var c8, t, c9, da, aZ, E, a0, a1, a2, a3, a4, a5, a6, db, dc, dd int32
	var F, a7, de, a8, ap, a9, ba, df, dg, bb, bc, bd, dh, di, dj, aq int32
	var dk, dl, O, u, ar, be, dm, bf, as, bg, bh, l, dn, bi, bj, do int32
	var P, dp, dq, dr, ds, bk, dt, h, Q, bl, du, dv, dw, bm, dx, G int32
	var dy, bn, at, R, dz, bo, dA, bp, au, S, dB, bq, T, dC, br, r int32
	var d, bs, bt, av, dD, U, bu, dE, dF, dG, dH, bv, aw, bw, H, v int32
	var dI, dJ, V, W, bx, by, ax, bz, dK, bA, ay, az, bB, bC, bD, bE int32
	var bF, dL, bG, dM, bH, bI, X, bJ, bK, Y, bL, bM, i, dN, o, aA int32
	var aB, bN, Z, aa, dO, aC, dP, dQ, bO, I, ab, dR, bP, bQ, bR, bS int32
	var bT, A, bU, bV, dS, bW, bX, bY, dT, bZ, dU, ac, w, b0, ad, b1 int32
	var dV, aD, aE, dW, b2, aF, B, e, C, b3, aG, dX, aH, dY, dZ, J int32
	var b4, d0, b5, b6, aI, b7, b8, ae, af, d1, d2, b9, x, ca, cb, cc int32
	var cd, aJ, ce, d3, cf, d4, aK, n, d5, d6, d7, cg, d8, ch, aL, d9 int32
	var ea, aM, ci, cj, j, eb, p, aN, aO, ag, ah, ec, aP, ed, ee, ck int32
	var K, ai, ef, cl, cm, cn, co, cp, D, cq, cr, eg, cs, ct, cu, eh int32
	var cv, ei, aj, y, cw, ak, ej, aQ, al, ek, cx, q, k, el, em, cy int32
	var en, cz, aR, eo, ep, aS, s, eq, er, es, cA, et, eu, cB, cC, aT int32
	var cD, cE, cF, cG, ev, cH, cI, cJ, f, g, cK, cL, cM, cN, c int32
	_, _ = cY, dH
	cO = m.G0
	b = cO - 32
	m.G0 = b
	aU = -1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aU
	if uint32(l2) < 2 {
		goto V
	}
	am = 0
	cP = Fn4245(m, 16956163, l2, am, 1)
	a = m.M
	if cP == am {
		c = am
		goto a
	}
V:
	if l2 < 1 {
		z = aU
		goto r
	}
	an = *(*int32)(unsafe.Add(a, uint32(l1)))
	cQ = m.G0
	L = cQ - 16
	m.G0 = L
	if an == 20198636 {
		N = 1
		goto k
	}
	aV = *(*int32)(unsafe.Add(a, uint32(an+4)))
	aW = *(*int32)(unsafe.Add(a, uint32(aV+48)))
	if aW == 0 {
		goto s
	}
	cR = *(*int32)(unsafe.Add(a, uint32(aW+132)))
	if cR == 0 {
		goto s
	}
	cS = 0
	cT = *(*int32)(unsafe.Add(a, _consts[2]))
	aX = Fn505(m, an, cT)
	a = m.M
	if aX != -1 {
		goto W
	}
	cU = Fn4117(m)
	a = m.M
	if cU != 0 {
		N = cS
		goto k
	}
W:
	*(*int32)(unsafe.Add(a, uint32(b+24))) = aX
	N = 1
k:
	m.G0 = L + 16
	if N != 0 {
		goto X
	}
	c = 0
a:
	m.G0 = b + 32
	return c
r:
	c0 = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	ao = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ao
	if ao < c0 {
		goto Y
	}
	c1 = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4116(m, c1, 16801249)
	a = m.M
	c = ao
	goto a
X:
	cZ = *(*int32)(unsafe.Add(a, uint32(b)+24))
	z = cZ
	goto r
s:
	cV = *(*int32)(unsafe.Add(a, uint32(aV+12)))
	*(*int32)(unsafe.Add(a, uint32(L))) = cV
	cW = 0
	cX = *(*int32)(unsafe.Add(a, _consts[33]))
	cY = Fn4103(m, cX, 17044222, L)
	a = m.M
	N = cW
	goto k
Y:
	c2 = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if c2 != 0 {
		c3 = 0
		c4 = *(*int32)(unsafe.Add(a, _consts[0]))
		Fn4116(m, c4, 16954031)
		a = m.M
		c = c3
		goto a
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	c6 = *(*int32)(unsafe.Add(a, uint32(l0+108)))
	c7 = *(*int32)(unsafe.Add(a, uint32(c6+60)))
	if c5 != c7 {
		goto Z
	}
	aY = *(*int32)(unsafe.Add(a, uint32(l0+96)))
	if aY == 0 {
		goto aa
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(aY+8)))
	a6 = int32(uint32(c8) >> 31)
ab:
	if !(a6 < 1) {
		db = 0
		dc = *(*int32)(unsafe.Add(a, _consts[0]))
		Fn4116(m, dc, 17015398)
		a = m.M
		c = db
		goto a
	}
ac:
	dh = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	if dh != 0 {
		goto ad
	}
	di = *(*int32)(unsafe.Add(a, uint32(l0+108)))
	dj = *(*int32)(unsafe.Add(a, uint32(di+4)))
	Fn4116(m, dj, 16928511)
	a = m.M
	c = 0
	goto a
Z:
	dd = m.G0
	F = dd - 16
	m.G0 = F
	a7 = Fn2158(m, l0, 20286236, F+12)
	a = m.M
	if a7 < 1 {
		bb = a7
		goto t
	}
	de = *(*int32)(unsafe.Add(a, uint32(F)+12))
	a8 = Fn2163(m, de)
	a = m.M
	ap = *(*int32)(unsafe.Add(a, uint32(F)+12))
	a9 = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < a9 {
		goto u
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = ba
	if ba != 0 {
		goto u
	}
	Fn2144(m, ap)
	a = m.M
u:
	if a8 < 1 {
		bb = a8
		goto t
	}
	df = 0
	dg = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4116(m, dg, 17015398)
	a = m.M
	bd = df
ae:
	m.G0 = F + 16
	if bd != 0 {
		goto ac
	}
	c = 0
	goto a
aa:
	t = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if t == 0 {
		c9 = 0
		da = *(*int32)(unsafe.Add(a, _consts[0]))
		Fn4116(m, da, 16954031)
		a = m.M
		c = c9
		goto a
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aZ {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = aZ + 1
af:
	E = Fn2167(m, t, 20286236)
	a = m.M
	a0 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < a0 {
		goto v
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = a1
	if a1 != 0 {
		goto v
	}
	Fn2144(m, t)
	a = m.M
v:
	if E == 0 {
		c = 0
		goto a
	}
	a2 = Fn2163(m, E)
	a = m.M
	a3 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < a3 {
		goto w
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = a4
	if a4 != 0 {
		goto w
	}
	Fn2144(m, E)
	a = m.M
w:
	a5 = 0
	if a2 < a5 {
		c = a5
		goto a
	}
	a6 = a2
	goto ab
t:
	if bb != 0 {
		goto ag
	}
	bc = 20198636
ah:
	bd = bc
	goto ae
ag:
	bc = 0
	goto ah
ad:
	aq = 0
	dk = Fn7466(m, l0)
	a = m.M
	if dk < aq {
		c = aq
		goto a
	}
	if -1 < z {
		goto ai
	}
	dl = m.G0
	O = dl - 16
	m.G0 = O
	u = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if u != 0 {
		goto aj
	}
	ar = 0
	be = *(*int32)(unsafe.Add(a, _consts[0]))
	dm = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if ar < dm {
		goto ak
	}
	Fn4116(m, be, 16801249)
	a = m.M
	l = ar
g:
	m.G0 = O + 16
	if l == 0 {
		goto x
	}
	if l != 20198636 {
		goto al
	}
	dn = 0
	bi = *(*int32)(unsafe.Add(a, _consts[86]))
	if 1073741823 < bi {
		goto y
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, _consts[86])) = bj
	if bj != 0 {
		goto y
	}
	Fn2144(m, 20198636)
	a = m.M
y:
	do = *(*int32)(unsafe.Add(a, _consts[92]))
	Fn4116(m, do, 17014924)
	a = m.M
	c = dn
	goto a
b:
	if f == 0 {
		goto l
	}
	cK = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cK {
		goto l
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cL
	if cL != 0 {
		goto l
	}
	Fn2144(m, f)
	a = m.M
l:
	if g == 0 {
		goto m
	}
	cM = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cM {
		goto m
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cN
	if cN != 0 {
		goto m
	}
	Fn2144(m, g)
	a = m.M
m:
	c = aq
	goto a
x:
	cJ = 0
	f = cJ
	g = cJ
	goto b
z:
	cI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = cI
	f = cI
	g = cH
	goto b
c:
	ev = *(*int32)(unsafe.Add(a, uint32(b)+28))
	c = ev
	goto a
ai:
	i = *(*int32)(unsafe.Add(a, uint32(l0+68)))
	if i == 0 {
		goto am
	}
	dN = *(*int32)(unsafe.Add(a, uint32(i+8)))
	o = *(*int32)(unsafe.Add(a, uint32(l0+72)))
	aA = dN - o
	if z < aA {
		goto an
	}
	aB = aA
ao:
	bN = 0
	if bN < o {
		goto ap
	}
	if aA <= z {
		goto aq
	}
ap:
	Z = aB + o
	aa = *(*int32)(unsafe.Add(a, uint32(i+8)))
	if o != 0 {
		goto A
	}
	if Z < aa {
		goto A
	}
	dO = Fn3182(m, i)
	a = m.M
	w = dO
e:
	if w != 0 {
		ad = w
		goto n
	}
	cH = bN
	goto z
aj:
	bf = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bf {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = bf + 1
ar:
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = u
	as = Fn873(m, 20297392, O+12, -2147483647, 0)
	a = m.M
	bg = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bg {
		l = as
		goto g
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bh
	if bh != 0 {
		l = as
		goto g
	}
	Fn2144(m, u)
	a = m.M
	l = as
	goto g
ak:
	Fn4116(m, be, 16954031)
	a = m.M
	l = ar
	goto g
al:
	P = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	dp = *(*int32)(unsafe.Add(a, uint32(P+4)))
	dq = *(*int32)(unsafe.Add(a, uint32(l0+108)))
	dr = *(*int32)(unsafe.Add(a, uint32(dq+12)))
	if dp != dr {
		goto as
	}
	ds = Fn7435(m, P, l, 1)
	a = m.M
	d = ds
at:
	bs = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bs {
		goto B
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bt
	if bt != 0 {
		goto B
	}
	Fn2144(m, l)
	a = m.M
B:
	av = 0
	dD = m.G0
	U = dD - 16
	m.G0 = U
	if d == av {
		H = -1
		goto h
	}
	bu = *(*int32)(unsafe.Add(a, uint32(d+4)))
	dE = int32(*(*uint8)(unsafe.Add(a, uint32(bu+87))))
	if dE&16 != 0 {
		H = 0
		goto h
	}
	dF = *(*int32)(unsafe.Add(a, uint32(bu+12)))
	*(*int32)(unsafe.Add(a, uint32(U))) = dF
	dG = *(*int32)(unsafe.Add(a, _consts[33]))
	dH = Fn4103(m, dG, 17043143, U)
	a = m.M
	bv = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bv {
		H = -1
		goto h
	}
	aw = -1
	bw = bv + aw
	*(*int32)(unsafe.Add(a, uint32(d))) = bw
	if bw != 0 {
		H = aw
		goto h
	}
	Fn2144(m, d)
	a = m.M
	H = aw
h:
	m.G0 = U + 16
	if 0 <= H {
		goto au
	}
	f = av
	g = 0
	goto b
as:
	bk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bk
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 20150616
	*(*int32)(unsafe.Add(a, uint32(b))) = l
	dt = m.G0
	h = dt - 16
	m.G0 = h
	Q = *(*int32)(unsafe.Add(a, _consts[24]))
	if P == bk {
		goto av
	}
	bm = 1
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = bm
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = P | bm
	dx = Fn2179(m, Q, h+12, 20287728, h+8)
	a = m.M
	G = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if -1 < dx {
		goto aw
	}
	if G&1 != 0 {
		goto C
	}
	dy = *(*int32)(unsafe.Add(a, uint32(G)))
	bn = dy + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bn
	if bn != 0 {
		goto C
	}
	Fn2144(m, G)
	a = m.M
C:
	at = 0
	R = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if R&1 != 0 {
		r = at
		goto d
	}
	dz = *(*int32)(unsafe.Add(a, uint32(R)))
	bo = dz + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bo
	if bo != 0 {
		r = at
		goto d
	}
	Fn2144(m, R)
	a = m.M
	r = at
d:
	m.G0 = h + 16
	d = r
	goto at
av:
	bl = *(*int32)(unsafe.Add(a, uint32(Q+88)))
	if bl == 0 {
		goto ax
	}
	du = *(*int32)(unsafe.Add(a, uint32(bl+4)))
	if du != 0 {
		r = 0
		goto d
	}
ax:
	dv = 0
	dw = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4115(m, Q, dw, 16920368)
	a = m.M
	r = dv
	goto d
aw:
	dA = *(*int32)(unsafe.Add(a, uint32(h)+12))
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = b
	bp = -2
	au = Fn875(m, Q, dA&bp, G&bp, b)
	a = m.M
	S = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if S&1 != 0 {
		goto D
	}
	dB = *(*int32)(unsafe.Add(a, uint32(S)))
	bq = dB + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bq
	if bq != 0 {
		goto D
	}
	Fn2144(m, S)
	a = m.M
D:
	T = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if T&1 != 0 {
		r = au
		goto d
	}
	dC = *(*int32)(unsafe.Add(a, uint32(T)))
	br = dC + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = br
	if br != 0 {
		r = au
		goto d
	}
	Fn2144(m, T)
	a = m.M
	r = au
	goto d
au:
	v = *(*int32)(unsafe.Add(a, uint32(l0+68)))
	if v != 0 {
		goto ay
	}
	dI = Fn2208(m, 7)
	a = m.M
	ay = dI
az:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ay
	if ay != 0 {
		goto aA
	}
	az = 0
	bB = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bB {
		c = az
		goto a
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bC
	if bC != 0 {
		c = az
		goto a
	}
	Fn2144(m, d)
	a = m.M
	c = az
	goto a
ay:
	dJ = *(*int32)(unsafe.Add(a, uint32(v+8)))
	V = *(*int32)(unsafe.Add(a, uint32(l0+72)))
	W = dJ - V
	if 0 < V {
		goto aB
	}
	if W <= W {
		goto aC
	}
aB:
	bx = Fn3181(m, v, V, W+V)
	a = m.M
	if bx != 0 {
		ax = bx
		goto o
	}
	bA = 0
aD:
	ay = bA
	goto az
o:
	bz = l0 + 72
	dK = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = dK + W
	bA = ax
	goto aD
aC:
	by = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < by {
		ax = v
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = by + 1
	ax = v
	goto o
aA:
	Fn3176(m, b+28, d)
	a = m.M
	if d == 0 {
		goto p
	}
	bD = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bD {
		goto p
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bE
	if bE != 0 {
		goto p
	}
	Fn2144(m, d)
	a = m.M
p:
	bF = 0
	dL = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if dL == bF {
		f = av
		g = bF
		goto b
	}
	bG = l0 + 84
	dM = *(*int32)(unsafe.Add(a, uint32(bG)))
	if dM == 0 {
		goto c
	}
	bH = 0
	bI = l0 + 68
	X = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bH
	if X == bH {
		goto q
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bJ {
		goto q
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = bK
	if bK != 0 {
		goto q
	}
	Fn2144(m, X)
	a = m.M
q:
	*(*int32)(unsafe.Add(a, uint32(l0+72))) = 0
	Y = *(*int32)(unsafe.Add(a, uint32(bG)))
	if Y == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0+84))) = 0
	bL = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < bL {
		goto c
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = bM
	if bM != 0 {
		goto c
	}
	Fn2144(m, Y)
	a = m.M
	goto c
E:
	dW = *(*int32)(unsafe.Add(a, uint32(aE+8)))
	b2 = z - dW
	if b2 < 1 {
		goto c
	}
	aF = l0 + 72
	B = b2
	e = aE
	C = 0
F:
	b3 = Fn7467(m, l0, B)
	a = m.M
	if -1 < b3 {
		goto aE
	}
	aG = 0
	dX = m.G0
	aH = dX - 16
	m.G0 = aH
	dY = *(*int32)(unsafe.Add(a, _consts[87]))
	dZ = Fn4122(m, dY)
	a = m.M
	if dZ == aG {
		aI = aG
		goto G
	}
	J = Fn4125(m)
	a = m.M
	b4 = *(*int32)(unsafe.Add(a, uint32(J+36)))
	if b4 == 0 {
		goto H
	}
	d0 = Fn1653(m, b4, aH+12)
	a = m.M
	Fn4127(m)
	a = m.M
	if d0 != 27 {
		goto H
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < b5 {
		goto I
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = b6
	if b6 != 0 {
		goto I
	}
	Fn2144(m, J)
	a = m.M
I:
	aI = 1
G:
	m.G0 = aH + 16
	if aI == 0 {
		f = e
		g = C
		goto b
	}
	goto F
am:
	aD = *(*int32)(unsafe.Add(a, _consts[93]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aD
	if aD == 0 {
		goto x
	}
	aE = aD
	goto E
an:
	aB = z
	goto ao
n:
	b1 = l0 + 72
	dV = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = dV + aB
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ad
	aE = ad
	goto E
aq:
	b0 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < b0 {
		ad = i
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = b0 + 1
	ad = i
	goto n
A:
	if o < 0 {
		goto aF
	}
	if Z < aa {
		goto aG
	}
	aC = aa
aH:
	if -1 < aC {
		goto aI
	}
aF:
	dP = 0
	dQ = *(*int32)(unsafe.Add(a, _consts[84]))
	Fn4116(m, dQ, 16929449)
	a = m.M
	w = dP
	goto e
aI:
	bO = 20275416
	if Z < o {
		ac = bO
		goto i
	}
	if aa <= o {
		ac = bO
		goto i
	}
	I = aC - o
	ab = *(*int32)(unsafe.Add(a, uint32(i+16)))
	if ab&64 == 0 {
		goto aJ
	}
	if ab&32 == 0 {
		goto aK
	}
	bP = i + 20
aL:
	bQ = bP + o
	if I != 1 {
		goto aM
	}
	bR = int32(*(*int8)(unsafe.Add(a, uint32(bQ))))
	bS = bR & 255
	if bR < 0 {
		goto aN
	}
	bT = bS*24 + 20302276
aO:
	w = bT
	goto e
aG:
	aC = Z
	goto aH
i:
	w = ac
	goto e
aJ:
	bX = i + 28
	bY = int32(uint32(ab)>>2) & 7
	if ab&32 != 0 {
		bZ = bX
		goto aP
	}
	dT = *(*int32)(unsafe.Add(a, uint32(bX)))
	bZ = dT
aP:
	dU = Fn3056(m, bY, bZ+bY*o, I)
	a = m.M
	ac = dU
	goto i
aK:
	dR = *(*int32)(unsafe.Add(a, uint32(i+28)))
	bP = dR
	goto aL
aM:
	A = Fn3042(m, I, 127)
	a = m.M
	if A != 0 {
		goto aQ
	}
	w = 0
	goto e
aN:
	bT = bS<<5 + 20301252
	goto aO
aQ:
	bU = *(*int32)(unsafe.Add(a, uint32(A+16)))
	if bU&32 == 0 {
		goto aR
	}
	if bU&64 != 0 {
		goto aS
	}
	bV = 28
aT:
	bW = A + bV
aU:
	if I == 0 {
		ac = A
		goto i
	}
	base.MemoryCopy(m, bW, bQ, I)
	w = A
	goto e
aR:
	dS = *(*int32)(unsafe.Add(a, uint32(A+28)))
	bW = dS
	goto aU
aS:
	bV = 20
	goto aT
aV:
	if q == 0 {
		goto J
	}
	el = *(*int32)(unsafe.Add(a, uint32(k+4)))
	em = *(*int32)(unsafe.Add(a, uint32(el+84)))
	if em&33554432 == 0 {
		goto J
	}
	cy = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cy {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = cy + 1
aW:
	en = *(*int32)(unsafe.Add(a, uint32(k+16)))
	cz = k + 8
	aR = *(*int32)(unsafe.Add(a, uint32(cz)))
	if en <= aR {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(cz))) = aR + 1
	eo = *(*int32)(unsafe.Add(a, uint32(k+12)))
	*(*int32)(unsafe.Add(a, uint32(eo+aR<<2))) = q
	aS = 0
K:
	if aS < 0 {
		f = q
		g = k
		goto b
	}
	s = Fn574(m, k, 16927446)
	a = m.M
	if s != 0 {
		goto aY
	}
	aT = 0
aZ:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aT
	cD = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cD {
		goto L
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cE
	if cE != 0 {
		goto L
	}
	Fn2144(m, q)
	a = m.M
L:
	if aT != 0 {
		goto a0
	}
	f = 0
	g = k
	goto b
aE:
	if b3 == 0 {
		goto a1
	}
	if C != 0 {
		n = C
		goto M
	}
	b7 = 0
	b8 = 0
	ae = *(*int32)(unsafe.Add(a, _consts[9]))
	af = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[50])))
	if af == b8 {
		goto a2
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[50]))) = d1
	d2 = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[51])))
	*(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[51]))) = d2 + -1
	Fn2197(m, af)
	a = m.M
	x = af
a3:
	*(*int32)(unsafe.Add(a, uint32(x+12))) = 0
	ca = *(*int32)(unsafe.Add(a, _consts[9]))
	cb = *(*int32)(unsafe.Add(a, uint32(ca+3836)))
	cc = cb + 4
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	aJ = x + -8
	*(*int32)(unsafe.Add(a, uint32(cd))) = aJ
	ce = x + -4
	d3 = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = cd | d3&3
	*(*int32)(unsafe.Add(a, uint32(x+16))) = b7
	*(*int32)(unsafe.Add(a, uint32(x+8))) = b7
	cf = ca + 3824
	d4 = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = d4 + 1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = cb
	*(*int32)(unsafe.Add(a, uint32(cc))) = aJ
	aK = x
a4:
	if aK != 0 {
		n = aK
		goto M
	}
	f = e
	g = 0
	goto b
H:
	Fn4105(m, J)
	a = m.M
	aI = aG
	goto G
N:
	goto aV
O:
	ek = *(*int32)(unsafe.Add(a, uint32(al+8)))
	cx = B - ek
	if 0 < cx {
		B = cx
		e = al
		C = n
		goto F
	}
	q = al
	k = n
	goto N
a1:
	if C == 0 {
		goto c
	}
	q = e
	k = C
	goto N
M:
	d5 = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if d5 < 1 {
		goto a5
	}
	if e == 0 {
		goto P
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(n+4)))
	d7 = *(*int32)(unsafe.Add(a, uint32(d6+84)))
	if d7&33554432 == 0 {
		goto P
	}
	cg = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cg {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = cg + 1
a6:
	d8 = *(*int32)(unsafe.Add(a, uint32(n+16)))
	ch = n + 8
	aL = *(*int32)(unsafe.Add(a, uint32(ch)))
	if d8 <= aL {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(ch))) = aL + 1
	d9 = *(*int32)(unsafe.Add(a, uint32(n+12)))
	*(*int32)(unsafe.Add(a, uint32(d9+aL<<2))) = e
	aM = 0
Q:
	if aM < 0 {
		f = e
		g = n
		goto b
	}
a5:
	ci = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ci {
		goto R
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cj
	if cj != 0 {
		goto R
	}
	Fn2144(m, e)
	a = m.M
R:
	j = *(*int32)(unsafe.Add(a, uint32(l0+68)))
	if j == 0 {
		goto a8
	}
	eb = *(*int32)(unsafe.Add(a, uint32(j+8)))
	p = *(*int32)(unsafe.Add(a, uint32(aF)))
	aN = eb - p
	if B < aN {
		goto a9
	}
	aO = aN
ba:
	if 0 < p {
		goto bb
	}
	if aN <= B {
		goto bc
	}
bb:
	ag = aO + p
	ah = *(*int32)(unsafe.Add(a, uint32(j+8)))
	if p != 0 {
		goto S
	}
	if ag < ah {
		goto S
	}
	ec = Fn3182(m, j)
	a = m.M
	y = ec
f:
	if y == 0 {
		cH = n
		goto z
	}
	ak = y
T:
	ej = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = ej + aO
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ak
	al = ak
	goto O
bd:
	aK = b8
	goto a4
a2:
	b9 = Fn4220(m, 20187664)
	a = m.M
	if b9 == 0 {
		goto bd
	}
	x = b9
	goto a3
P:
	Fn4147(m, 16960581, 569)
	a = m.M
	aM = -1
	goto Q
a7:
	ea = Fn1566(m, n, e)
	a = m.M
	aM = ea
	goto Q
a8:
	aQ = *(*int32)(unsafe.Add(a, _consts[93]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aQ
	if aQ != 0 {
		al = aQ
		goto O
	}
	f = 0
	g = n
	goto b
a9:
	aO = B
	goto ba
bc:
	cw = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cw {
		ak = j
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = cw + 1
	ak = j
	goto T
S:
	if p < 0 {
		goto be
	}
	if ag < ah {
		goto bf
	}
	aP = ah
bg:
	if -1 < aP {
		goto bh
	}
be:
	ed = 0
	ee = *(*int32)(unsafe.Add(a, _consts[84]))
	Fn4116(m, ee, 16929449)
	a = m.M
	y = ed
	goto f
bh:
	ck = 20275416
	if ag < p {
		aj = ck
		goto j
	}
	if ah <= p {
		aj = ck
		goto j
	}
	K = aP - p
	ai = *(*int32)(unsafe.Add(a, uint32(j+16)))
	if ai&64 == 0 {
		goto bi
	}
	if ai&32 == 0 {
		goto bj
	}
	cl = j + 20
bk:
	cm = cl + p
	if K != 1 {
		goto bl
	}
	cn = int32(*(*int8)(unsafe.Add(a, uint32(cm))))
	co = cn & 255
	if cn < 0 {
		goto bm
	}
	cp = co*24 + 20302276
bn:
	y = cp
	goto f
bf:
	aP = ag
	goto bg
j:
	y = aj
	goto f
bi:
	ct = j + 28
	cu = int32(uint32(ai)>>2) & 7
	if ai&32 != 0 {
		cv = ct
		goto bo
	}
	eh = *(*int32)(unsafe.Add(a, uint32(ct)))
	cv = eh
bo:
	ei = Fn3056(m, cu, cv+cu*p, K)
	a = m.M
	aj = ei
	goto j
bj:
	ef = *(*int32)(unsafe.Add(a, uint32(j+28)))
	cl = ef
	goto bk
bl:
	D = Fn3042(m, K, 127)
	a = m.M
	if D != 0 {
		goto bp
	}
	y = 0
	goto f
bm:
	cp = co<<5 + 20301252
	goto bn
bp:
	cq = *(*int32)(unsafe.Add(a, uint32(D+16)))
	if cq&32 == 0 {
		goto bq
	}
	if cq&64 != 0 {
		goto br
	}
	cr = 28
bs:
	cs = D + cr
bt:
	if K == 0 {
		aj = D
		goto j
	}
	base.MemoryCopy(m, cs, cm, K)
	y = D
	goto f
bq:
	eg = *(*int32)(unsafe.Add(a, uint32(D+28)))
	cs = eg
	goto bt
br:
	cr = 20
	goto bs
J:
	Fn4147(m, 16960581, 569)
	a = m.M
	aS = -1
	goto K
aX:
	ep = Fn1566(m, k, q)
	a = m.M
	aS = ep
	goto K
aY:
	eq = *(*int32)(unsafe.Add(a, uint32(s+4)))
	er = int32(*(*uint8)(unsafe.Add(a, uint32(eq+87))))
	if er&2 == 0 {
		goto bu
	}
	es = *(*int32)(unsafe.Add(a, uint32(s+12)))
	cA = es
bv:
	et = *(*int32)(unsafe.Add(a, uint32(s+8)))
	eu = Fn3163(m, 20275416, cA, et)
	a = m.M
	cB = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cB {
		goto U
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cC
	if cC != 0 {
		goto U
	}
	Fn2144(m, s)
	a = m.M
U:
	aT = eu
	goto aZ
bu:
	cA = s + 16
	goto bv
a0:
	cF = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cF {
		goto c
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cG
	if cG != 0 {
		goto c
	}
	Fn2144(m, k)
	a = m.M
	goto c
}
func Fn7646(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, Z, aW, aX, aa, F, ab, ac, l, i, n, f, aY, u, G int32
	var z, aZ, a0, a1, a2, ad, ae, af, a3, o, d, a4, ag, H, p, ah int32
	var ai, q, aj, ak, I, al, A, v, J, B, K, L, a5, N, a6, am int32
	var an, O, ao, ap, aq, ar, as, at, a7, P, a8, w, a9, x, Q, au int32
	var av, C, R, S, ba, aw, ax, ay, bb, az, aA, aB, bc, T, bd, aC int32
	var aD, aE, be, aF, aG, aH, U, bf, aI, aJ, aK, aL, aM, bg, aN, aO int32
	var aP, bh, V, bi, aQ, W, bj, aR, D, aS, X, k, j, r, g, bk int32
	var y, Y, E, bl, bm, bn, bo, aT, aU, aV, bp, s, e, bq, h, t int32
	if !(uint32(l0) <= uint32(l1)) {
		return -1
	}
	if uint32(l1) <= uint32(l0) {
		goto h
	}
	b = l0
p:
	c = b + 4
	Z = *(*int32)(unsafe.Add(a, uint32(b)))
	switch Z {
	case 0, 1, 2, 3:
		h = c
		goto c
	case 4, 5:
		goto q
	case 6:
		goto r
	case 7:
		goto s
	default:
		t = -1
	case 11, 30, 34, 38:
		goto t
	case 12:
		goto u
	case 13, 31, 35, 39:
		goto v
	case 14:
		goto w
	case 15:
		goto x
	case 16, 20, 32, 33, 36, 37, 40, 41:
		goto y
	case 17:
		goto z
	case 23, 28:
		goto A
	case 24, 26, 29:
		goto B
	case 27:
		goto C
	}
d:
	return t
h:
	t = 0
	goto d
c:
	if uint32(h) < uint32(l1) {
		b = h
		goto p
	}
	goto h
i:
	aS = H + ah
	X = aS + -4
	if uint32(p) < 4 {
		goto D
	}
	k = aS + -8
	if uint32(k) <= uint32(D) {
		goto j
	}
	j = D
E:
	r = j + 4
	g = -1
	bk = *(*int32)(unsafe.Add(a, uint32(j)))
	switch bk + -8 {
	case 0:
		goto F
	case 1:
		goto G
	case 2:
		goto H
	default:
		e = g
	case 8:
		goto I
	case 13:
		s = r
		goto e
	case 14, 34:
		goto J
	}
a:
	if e == 0 {
		goto K
	}
	return -1
k:
	D = al + I
	goto i
L:
	aQ = q
	W = al
M:
	bj = *(*int32)(unsafe.Add(a, uint32(W)))
	if uint32(q) <= uint32(bj) {
		goto N
	}
	aR = aQ + -1
	if aR == 0 {
		goto k
	}
	aQ = aR
	W = W + 4
	goto M
B:
	if uint32(c) < uint32(l1) {
		goto O
	}
	return -1
A:
	if uint32(c) < uint32(l1) {
		goto P
	}
	return -1
C:
	if uint32(c) < uint32(l1) {
		goto Q
	}
	return -1
g:
	h = b + 8
	goto c
t:
	if uint32(c) < uint32(l1) {
		goto R
	}
	return -1
u:
	if uint32(c) < uint32(l1) {
		goto S
	}
	return -1
q:
	if uint32(c) < uint32(l1) {
		goto T
	}
	return -1
x:
	if b+8 == l1 {
		goto U
	}
	aq = -1
V:
	return aq
W:
	A = c
	v = 0
X:
	J = *(*int32)(unsafe.Add(a, uint32(A)))
	if uint32(J) <= uint32((l1-A)>>2) {
		goto Y
	}
	return -1
w:
	if uint32(c) < uint32(l1) {
		goto Z
	}
	return -1
v:
	if uint32(c) < uint32(l1) {
		goto aa
	}
	return -1
r:
	if uint32(c) < uint32(l1) {
		goto ab
	}
	return -1
y:
	if uint32(c) < uint32(l1) {
		goto g
	}
	return -1
z:
	if uint32(c) < uint32(l1) {
		goto ac
	}
	return -1
s:
	if uint32(c) < uint32(l1) {
		goto W
	}
	return -1
ac:
	aW = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if uint32(aW) < uint32(l2<<1) {
		goto g
	}
	return -1
ab:
	aX = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if uint32(aX) < 12 {
		goto g
	}
	return -1
aa:
	aa = *(*int32)(unsafe.Add(a, uint32(c)))
	if !(uint32(aa) <= uint32((l1-c)>>2)) {
		return -1
	}
	F = b + 8
	ab = aa << 2
	ac = F + ab
	l = ac + -8
	if uint32(l) <= uint32(F) {
		goto l
	}
	i = F
ad:
	n = i + 4
	f = -1
	aY = *(*int32)(unsafe.Add(a, uint32(i)))
	switch aY + -8 {
	case 0:
		goto ae
	case 1:
		goto af
	case 2:
		goto ag
	default:
		d = f
	case 8:
		goto ah
	case 13:
		o = n
		goto f
	case 14, 34:
		goto ai
	}
b:
	if d != 0 {
		return -1
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(b+ab)))
	if a4 == 0 {
		goto aj
	}
	return -1
l:
	d = 0
	goto b
f:
	if uint32(o) < uint32(l) {
		i = o
		goto ad
	}
	goto l
m:
	o = i + 8
	goto f
ae:
	if uint32(l) <= uint32(n) {
		d = f
		goto b
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(i+4)))
	if 17 < uint32(a3) {
		d = f
		goto b
	}
	goto m
ag:
	if uint32(l) <= uint32(n) {
		d = f
		goto b
	}
	if uint32(l-i+-8) < 256 {
		d = f
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(i+4)))
	G = 0
ak:
	z = i + G
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(z+8))))
	if uint32(u) <= uint32(aZ) {
		d = f
		goto b
	}
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(z+9))))
	if uint32(u) <= uint32(a0) {
		d = f
		goto b
	}
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(z+10))))
	if uint32(u) <= uint32(a1) {
		d = f
		goto b
	}
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(z+11))))
	if uint32(u) <= uint32(a2) {
		d = f
		goto b
	}
	ad = G + 4
	if ad != 256 {
		G = ad
		goto ak
	}
	ae = u << 3
	af = i + 264
	if uint32((l-af)>>2) < uint32(ae) {
		d = f
		goto b
	}
	o = af + ae<<2
	goto f
af:
	if uint32(l-n) < 32 {
		d = f
		goto b
	}
	o = i + 36
	goto f
ai:
	if uint32(l) <= uint32(n) {
		d = f
		goto b
	}
	if uint32(l) <= uint32(i+8) {
		d = f
		goto b
	}
	o = i + 12
	goto f
ah:
	if uint32(n) < uint32(l) {
		goto m
	}
	d = f
	goto b
aj:
	h = ac + -4
	goto c
Z:
	ag = *(*int32)(unsafe.Add(a, uint32(c)))
	if !(uint32(ag) <= uint32((l1-c)>>2)) {
		return -1
	}
	H = b + 8
	if !(uint32(H) < uint32(l1)) {
		return -1
	}
	if !(uint32(b+12) < uint32(l1)) {
		return -1
	}
	if !(uint32(b+16) < uint32(l1)) {
		return -1
	}
	p = *(*int32)(unsafe.Add(a, uint32(H)))
	if !(uint32(p) <= 7) {
		return -1
	}
	if base.B2i32(3 < uint32(p))&p != 0 {
		return -1
	}
	if p&3 == 2 {
		return -1
	}
	ah = ag << 2
	ai = b + 20
	if p&1 == 0 {
		D = ai
		goto i
	}
	if !(uint32(ai) < uint32(l1)) {
		return -1
	}
	if !(uint32(b+24) < uint32(l1)) {
		return -1
	}
	q = *(*int32)(unsafe.Add(a, uint32(b+20)))
	aj = ah + -24
	if !(uint32(q) <= uint32(aj>>2)) {
		return -1
	}
	ak = 2
	I = q << (uint(ak) % 32)
	if !(uint32(q) <= uint32((aj-I)>>(uint(ak)%32))) {
		return -1
	}
	al = b + I + 28
	if q != 0 {
		goto L
	}
	goto k
al:
	return -1
Y:
	B = A + 4
	if J == 0 {
		goto am
	}
	K = B + J<<2
	L = K + -12
	a5 = Fn7646(m, B, L, l2)
	a = m.M
	if uint32(L) < uint32(l1) {
		goto an
	}
	return -1
n:
	if uint32(O) < uint32(l1) {
		A = O
		v = ap
		goto X
	}
	goto al
am:
	if B == v {
		h = B
		goto c
	}
	return -1
an:
	if a5 != 0 {
		return -1
	}
	N = K + -8
	if !(uint32(N) < uint32(l1)) {
		return -1
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(L)))
	if a6 != 15 {
		return -1
	}
	am = *(*int32)(unsafe.Add(a, uint32(N)))
	if !(uint32(am) <= uint32((l1-N)>>2)) {
		return -1
	}
	an = -4
	O = K + an
	ao = O + am<<2 + an
	if v == 0 {
		ap = ao
		goto n
	}
	if ao == v {
		ap = v
		goto n
	}
	return -1
U:
	aq = 1
	goto V
T:
	ar = b + 8
	if !(uint32(ar) < uint32(l1)) {
		return -1
	}
	as = *(*int32)(unsafe.Add(a, uint32(c)))
	if !(uint32(as) <= uint32((l1-c)>>2)) {
		return -1
	}
	at = as << 2
	a7 = Fn7646(m, b+12, ar+at+-8, l2)
	a = m.M
	if a7 != 0 {
		return -1
	}
	P = b + at
	if !(uint32(P) < uint32(l1)) {
		return -1
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(P)))
	if a8 != 1 {
		return -1
	}
	h = P + 4
	goto c
S:
	w = b + 8
	if !(uint32(w) < uint32(l1)) {
		return -1
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if !(uint32(a9) < uint32(l2)) {
		return -1
	}
	x = -1
	Q = *(*int32)(unsafe.Add(a, uint32(w)))
	if uint32((l1-w)>>2) < uint32(Q+x) {
		t = x
		goto d
	}
	au = Q << 2
	av = Fn7646(m, b+12, w+au+-4, l2)
	a = m.M
	if av != 1 {
		aw = w
		ax = Q
		ay = av
		goto ao
	}
	C = b + au
	if uint32(l1) <= uint32(C) {
		t = x
		goto d
	}
	R = *(*int32)(unsafe.Add(a, uint32(C)))
	if uint32((l1-C)>>2) < uint32(R) {
		t = x
		goto d
	}
	S = C + 4
	ba = Fn7646(m, S, S+R<<2+-4, l2)
	a = m.M
	aw = S
	ax = R
	ay = ba
ao:
	if ay != 0 {
		t = x
		goto d
	}
	h = aw + ax<<2 + -4
	goto c
R:
	bb = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if uint32(bb) < uint32(l2) {
		goto g
	}
	return -1
Q:
	az = *(*int32)(unsafe.Add(a, uint32(c)))
	if !(uint32(az) <= uint32((l1-c)>>2)) {
		return -1
	}
	aA = b + 8
	aB = az << 2
	bc = Fn7646(m, aA, aA+aB+-8, l2)
	a = m.M
	if bc != 0 {
		return -1
	}
	T = b + aB
	if !(uint32(T) < uint32(l1)) {
		return -1
	}
	bd = *(*int32)(unsafe.Add(a, uint32(T)))
	if bd != 1 {
		return -1
	}
	h = T + 4
	goto c
P:
	aC = *(*int32)(unsafe.Add(a, uint32(c)))
	if !(uint32(aC) <= uint32((l1-c)>>2)) {
		return -1
	}
	aD = b + 8
	if !(uint32(aD) < uint32(l1)) {
		return -1
	}
	aE = b + 12
	if !(uint32(aE) < uint32(l1)) {
		return -1
	}
	be = *(*int32)(unsafe.Add(a, uint32(aD)))
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	if !(uint32(be) <= uint32(aF)) {
		return -1
	}
	if !(0 <= aF) {
		return -1
	}
	aG = b + 16
	aH = aG + aC<<2
	U = aH + -12
	bf = Fn7646(m, aG, U, l2)
	a = m.M
	if !(uint32(U) < uint32(l1)) {
		return -1
	}
	if bf != 0 {
		return -1
	}
	aI = aH + -8
	aJ = *(*int32)(unsafe.Add(a, uint32(U)))
	if Z != 28 {
		goto ap
	}
	if aJ == 1 {
		h = aI
		goto c
	}
	return -1
ap:
	if 4294967294 <= uint32(aJ+-20) {
		h = aI
		goto c
	}
	return -1
O:
	aK = *(*int32)(unsafe.Add(a, uint32(c)))
	if !(uint32(aK) <= uint32((l1-c)>>2)) {
		return -1
	}
	aL = b + 8
	if !(uint32(aL) < uint32(l1)) {
		return -1
	}
	aM = b + 12
	if !(uint32(aM) < uint32(l1)) {
		return -1
	}
	bg = *(*int32)(unsafe.Add(a, uint32(aL)))
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	if !(uint32(bg) <= uint32(aN)) {
		return -1
	}
	if !(0 <= aN) {
		return -1
	}
	aO = b + 16
	aP = aK << 2
	bh = Fn7646(m, aO, aO+aP+-16, l2)
	a = m.M
	if bh != 0 {
		return -1
	}
	V = b + aP
	if !(uint32(V) < uint32(l1)) {
		return -1
	}
	bi = *(*int32)(unsafe.Add(a, uint32(V)))
	if bi != 1 {
		return -1
	}
	h = V + 4
	goto c
N:
	return -1
D:
	if D == X {
		h = X
		goto c
	}
	return -1
K:
	bq = *(*int32)(unsafe.Add(a, uint32(k)))
	if bq == 0 {
		h = X
		goto c
	}
	return -1
j:
	e = 0
	goto a
e:
	if uint32(s) < uint32(k) {
		j = s
		goto E
	}
	goto j
o:
	s = j + 8
	goto e
F:
	if uint32(k) <= uint32(r) {
		e = g
		goto a
	}
	bp = *(*int32)(unsafe.Add(a, uint32(j+4)))
	if 17 < uint32(bp) {
		e = g
		goto a
	}
	goto o
H:
	if uint32(k) <= uint32(r) {
		e = g
		goto a
	}
	if uint32(k-j+-8) < 256 {
		e = g
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(j+4)))
	Y = 0
aq:
	E = j + Y
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(E+8))))
	if uint32(y) <= uint32(bl) {
		e = g
		goto a
	}
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(E+9))))
	if uint32(y) <= uint32(bm) {
		e = g
		goto a
	}
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(E+10))))
	if uint32(y) <= uint32(bn) {
		e = g
		goto a
	}
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(E+11))))
	if uint32(y) <= uint32(bo) {
		e = g
		goto a
	}
	aT = Y + 4
	if aT != 256 {
		Y = aT
		goto aq
	}
	aU = y << 3
	aV = j + 264
	if uint32((k-aV)>>2) < uint32(aU) {
		e = g
		goto a
	}
	s = aV + aU<<2
	goto e
G:
	if uint32(k-r) < 32 {
		e = g
		goto a
	}
	s = j + 36
	goto e
J:
	if uint32(k) <= uint32(r) {
		e = g
		goto a
	}
	if uint32(k) <= uint32(j+8) {
		e = g
		goto a
	}
	s = j + 12
	goto e
I:
	if uint32(r) < uint32(k) {
		goto o
	}
	e = g
	goto a
}
func Fn8086(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var bM, al, am, an, bN, ao, D, s, ap, bO, aq, ar, as, V, bP, E int32
	var at, F, au, g, av, G, H, bQ, aw, ax, ay, bR, az, bS, bT, aA int32
	var aB, bU, aC, W, X, aD, aE, bV, aF, bW, bX, aG, bY, Y, aH, I int32
	var bZ, aI, b0, aJ, b1, b2, aK, b3, b4, b5, b6, b7, b8, b9, aL, ca int32
	var cb, cc, aM, aN, cd, ce, cf, j, b, aO, aP, aQ, cg, ch, aR, ci int32
	var cj, aS, aT, ck, cl, cm, cn, aU, aV, aW, h, co, cp, cq, cr, cs int32
	var ct, aX, cu, n, cv, cw, cx, cy, cz, t, cA, cB, cC, r, d, J int32
	var K, o, cD, cE, cF, cG, cH, cI, cJ, cK, cL, aY, cM, u, aZ, cN int32
	var cO, cP, z, v, a0, cQ, p, w, cR, cS, Z, cT, aa, ab, a1, a2 int32
	var cU, L, ac, cV, cW, cX, cY, a3, cZ, a4, a5, a6, ad, q, c0, c1 int32
	var c2, c3, c4, c5, c6, N, a7, O, ae, a8, a9, c7, ba, c8, P, A int32
	var B, e, af, f, c9, ag, da, db, dc, dd, de, df, dg, dh, di, dj int32
	var bb, dk, bc, bd, be, C, dl, ah, Q, dm, dn, bf, bg, x, bh, bi int32
	var R, do, dp, k, bj, dq, dr, y, ds, S, dt, bk, bl, bm, du, bn int32
	var dv, dw, bo, bp, dx, bq, ai, aj, br, bs, dy, bt, dz, dA, bu, dB int32
	var ak, bv, T, dC, bw, dD, bx, dE, by, dF, bz, bA, dG, dH, dI, dJ int32
	var dK, dL, l, c, bB, bC, bD, dM, dN, bE, dO, dP, bF, bG, dQ, dR int32
	var dS, dT, bH, bI, bJ, i, dU, dV, dW, dX, dY, dZ, bK, d0, bL, U int32
	bM = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	al = bM + -5
	am = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if uint32(al) < uint32(am) {
		goto n
	}
	an = am
o:
	bN = *(*int32)(unsafe.Add(a, uint32(l0)))
	ao = *(*int32)(unsafe.Add(a, uint32(bN)+4))
p:
	D = 1
	s = *(*int32)(unsafe.Add(a, uint32(l0)))
	ap = *(*int32)(unsafe.Add(a, uint32(s)+16))
	bO = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[94])))
	aq = (bO + 42) >> 3
	if uint32(ap) < uint32(aq) {
		z = D
		v = s
		goto a
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	as = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	V = ar - as
	bP = *(*int32)(unsafe.Add(a, uint32(s)+4))
	E = V + bP
	at = ap - aq
	if uint32(E) < uint32(at) {
		goto q
	}
	F = at
r:
	au = 65535
	if uint32(F) < uint32(au) {
		goto s
	}
	g = au
t:
	if uint32(an) <= uint32(g) {
		goto u
	}
	if base.B2i32(l1 != 4)&base.B2i32(F == 0) != 0 {
		z = D
		v = s
		goto a
	}
	if g != E {
		z = D
		v = s
		goto a
	}
	if l1 == 0 {
		z = D
		v = s
		goto a
	}
u:
	av = 0
	G = base.B2i32(l1 == 4) & base.B2i32(g == E)
	H = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[94])))
	if H < 14 {
		goto v
	}
	bQ = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[95]))))
	aw = int32(int64(bQ) | int64(G<<(uint(H)%32)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[95]))) = uint16(aw)
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	ay = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = ax + ay
	bR = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(ax+bR))) = uint8(aw)
	az = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = az + ay
	bS = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[96]))))
	*(*uint8)(unsafe.Add(a, uint32(az+bS))) = uint8(bT)
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[94])))
	aB = int32(uint32(G&65535) >> (uint(16-aA) % 32))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[95]))) = uint16(aB)
	W = aA + -13
	X = aB
w:
	if W < 9 {
		goto x
	}
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	aE = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = aD + aE
	bV = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(aD+bV))) = uint8(X)
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = aF + aE
	bW = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[96]))))
	*(*uint8)(unsafe.Add(a, uint32(aF+bW))) = uint8(bX)
d:
	Y = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[94]))) = Y
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[95]))) = uint16(Y)
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	I = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = aH + I
	bZ = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(aH+bZ))) = uint8(av)
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = aI + I
	b0 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(aI+b0))) = uint8(Y)
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = aJ + I
	b1 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	b2 = 65535
	*(*uint8)(unsafe.Add(a, uint32(aJ+b1))) = uint8(b2)
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = aK + I
	b3 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	b4 = 255
	*(*uint8)(unsafe.Add(a, uint32(aK+b3))) = uint8(b4)
	b5 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = b5 + av
	b6 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	b7 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*uint8)(unsafe.Add(a, uint32(b6+b7+-4))) = uint8(g)
	b8 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	b9 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	aL = 8
	ca = int32(uint32(g) >> (uint(aL) % 32))
	*(*uint8)(unsafe.Add(a, uint32(b8+b9+-3))) = uint8(ca)
	cb = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	cc = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	aM = -1
	aN = g ^ aM
	*(*uint8)(unsafe.Add(a, uint32(cb+cc+-2))) = uint8(aN)
	cd = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ce = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	cf = int32(uint32(aN) >> (uint(aL) % 32))
	*(*uint8)(unsafe.Add(a, uint32(cd+ce+aM))) = uint8(cf)
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	b = *(*int32)(unsafe.Add(a, uint32(j)+28))
	aO = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[94])))
	if aO != 16 {
		goto y
	}
	aP = *(*int32)(unsafe.Add(a, uint32(b)+20))
	aQ = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aP + aQ
	cg = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))))
	*(*uint8)(unsafe.Add(a, uint32(aP+cg))) = uint8(ch)
	aR = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aR + aQ
	ci = *(*int32)(unsafe.Add(a, uint32(b)+8))
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))))
	*(*uint8)(unsafe.Add(a, uint32(aR+ci))) = uint8(cj)
	aS = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = uint16(aS)
	aU = aS
z:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[94]))) = aU
A:
	aV = *(*int32)(unsafe.Add(a, uint32(b)+20))
	aW = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if uint32(aV) < uint32(aW) {
		goto B
	}
	h = aW
C:
	if h == 0 {
		goto e
	}
	if h == 0 {
		goto D
	}
	co = *(*int32)(unsafe.Add(a, uint32(j)+12))
	cp = *(*int32)(unsafe.Add(a, uint32(b)+16))
	base.MemoryCopy(m, co, cp, h)
D:
	cq = *(*int32)(unsafe.Add(a, uint32(j)+12))
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = cq + h
	cr = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = cr + h
	cs = *(*int32)(unsafe.Add(a, uint32(j)+20))
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = cs + h
	ct = *(*int32)(unsafe.Add(a, uint32(j)+16))
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = ct - h
	aX = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aX - h
	if aX != h {
		goto e
	}
	cu = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = cu
e:
	if ar == as {
		r = g
		goto E
	}
	if uint32(V) < uint32(g) {
		goto F
	}
	n = g
G:
	if n == 0 {
		goto H
	}
	cv = *(*int32)(unsafe.Add(a, uint32(l0)))
	cw = *(*int32)(unsafe.Add(a, uint32(cv)+12))
	cx = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	cy = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	base.MemoryCopy(m, cw, cx+cy, n)
H:
	cz = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = cz + n
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	cA = *(*int32)(unsafe.Add(a, uint32(t)+12))
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = cA + n
	cB = *(*int32)(unsafe.Add(a, uint32(t)+16))
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = cB - n
	cC = *(*int32)(unsafe.Add(a, uint32(t)+20))
	*(*int32)(unsafe.Add(a, uint32(t)+20)) = cC + n
	r = g - n
E:
	if r == 0 {
		goto I
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	J = *(*int32)(unsafe.Add(a, uint32(d)+12))
	K = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if K == 0 {
		u = d
		aZ = J
		goto J
	}
	if uint32(K) < uint32(r) {
		goto K
	}
	o = r
L:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = K - o
	if o == 0 {
		goto M
	}
	cD = *(*int32)(unsafe.Add(a, uint32(d)))
	base.MemoryCopy(m, J, cD, o)
M:
	cE = *(*int32)(unsafe.Add(a, uint32(d)+28))
	cF = *(*int32)(unsafe.Add(a, uint32(cE)+24))
	switch cF + -1 {
	case 0:
		goto N
	case 1:
		goto O
	default:
	}
f:
	cK = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = cK + o
	cL = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = cL + o
	aY = *(*int32)(unsafe.Add(a, uint32(l0)))
	cM = *(*int32)(unsafe.Add(a, uint32(aY)+12))
	u = aY
	aZ = cM
J:
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = aZ + r
	cN = *(*int32)(unsafe.Add(a, uint32(u)+16))
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = cN - r
	cO = *(*int32)(unsafe.Add(a, uint32(u)+20))
	*(*int32)(unsafe.Add(a, uint32(u)+20)) = cO + r
I:
	if G == 0 {
		goto p
	}
	cP = *(*int32)(unsafe.Add(a, uint32(l0)))
	z = 0
	v = cP
a:
	a0 = *(*int32)(unsafe.Add(a, uint32(v)+4))
	if ao != a0 {
		goto P
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	q = cQ
Q:
	c0 = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[97])))
	if uint32(q) <= uint32(c0) {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[97]))) = q
R:
	if z != 0 {
		goto S
	}
	return 3
n:
	an = al
	goto o
q:
	F = E
	goto r
s:
	g = F
	goto t
v:
	bU = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[95]))))
	aC = int32(int64(bU) | int64(G<<(uint(H)%32)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[95]))) = uint16(aC)
	W = H + 3
	X = aC
	goto w
x:
	if W < 1 {
		goto d
	}
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = aG + 1
	bY = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(aG+bY))) = uint8(X)
	goto d
y:
	if aO < 8 {
		goto A
	}
	aT = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aT + 1
	ck = *(*int32)(unsafe.Add(a, uint32(b)+8))
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))))
	*(*uint8)(unsafe.Add(a, uint32(aT+ck))) = uint8(cl)
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))))
	*(*uint16)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = uint16(cm)
	cn = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[94])))
	aU = cn + -8
	goto z
B:
	h = aV
	goto C
F:
	n = V
	goto G
K:
	o = K
	goto L
O:
	cI = *(*int32)(unsafe.Add(a, uint32(d)+48))
	cJ = Fn8075(m, cI, J, o)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = cJ
	goto f
N:
	cG = *(*int32)(unsafe.Add(a, uint32(d)+48))
	cH = Fn8072(m, cG, J, o)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = cH
	goto f
P:
	p = ao - a0
	w = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if uint32(p) < uint32(w) {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[98]))) = 2
	if w == 0 {
		goto U
	}
	cR = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	cS = *(*int32)(unsafe.Add(a, uint32(v)))
	base.MemoryCopy(m, cR, cS-w, w)
U:
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[99]))) = Z
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = Z
	ad = Z
V:
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = ad
	q = ad
	goto Q
T:
	cT = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	if uint32(p) < uint32(cT-aa) {
		ac = aa
		goto g
	}
	ab = aa - w
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = ab
	if ab == 0 {
		goto W
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	base.MemoryCopy(m, a1, a1+w, ab)
W:
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[98])))
	if 1 < uint32(a2) {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[98]))) = a2 + 1
X:
	cU = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[99])))
	L = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	if uint32(cU) <= uint32(L) {
		ac = L
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[99]))) = L
	ac = L
g:
	if p == 0 {
		goto Y
	}
	cV = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	cW = *(*int32)(unsafe.Add(a, uint32(l0)))
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	base.MemoryCopy(m, cV+ac, cX-p, p)
Y:
	cY = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	a3 = cY + p
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = a3
	cZ = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[99])))
	a5 = cZ - a4
	if uint32(p) < uint32(a5) {
		goto Z
	}
	a6 = a5
aa:
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[99]))) = a6 + a4
	ad = a3
	goto V
Z:
	a6 = p
	goto aa
S:
	switch l1 {
	case 0, 4:
		goto h
	default:
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(l0)))
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)+4))
	if c2 != 0 {
		goto h
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	if q == c3 {
		return 1
	}
h:
	c4 = *(*int32)(unsafe.Add(a, uint32(l0)))
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)+4))
	c6 = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	N = c6 - q
	if uint32(c5) <= uint32(N) {
		A = q
		B = N
		goto b
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	O = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if a7 < O {
		A = q
		B = N
		goto b
	}
	ae = q - O
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = ae
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = a7 - O
	if ae == 0 {
		goto ab
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	base.MemoryCopy(m, a8, a8+O, ae)
ab:
	a9 = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[98])))
	if 1 < uint32(a9) {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[98]))) = a9 + 1
ac:
	c7 = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	ba = c7 + N
	c8 = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[99])))
	P = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	if uint32(c8) <= uint32(P) {
		A = P
		B = ba
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[99]))) = P
	A = P
	B = ba
b:
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	af = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if uint32(B) < uint32(af) {
		goto ad
	}
	f = af
ae:
	if f == 0 {
		C = A
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = af - f
	c9 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	ag = c9 + A
	if f == 0 {
		goto ag
	}
	da = *(*int32)(unsafe.Add(a, uint32(e)))
	base.MemoryCopy(m, ag, da, f)
ag:
	db = *(*int32)(unsafe.Add(a, uint32(e)+28))
	dc = *(*int32)(unsafe.Add(a, uint32(db)+24))
	switch dc + -1 {
	case 0:
		goto ah
	case 1:
		goto ai
	default:
	}
i:
	dh = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = dh + f
	di = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = di + f
	dj = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	bb = dj + f
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = bb
	dk = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	bc = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[99])))
	bd = dk - bc
	if uint32(f) < uint32(bd) {
		goto aj
	}
	be = bd
ak:
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[99]))) = be + bc
	C = bb
af:
	dl = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[97])))
	if uint32(C) <= uint32(dl) {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[97]))) = C
al:
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	Q = C - ah
	dm = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	dn = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[94])))
	bf = dm - (dn+42)>>3
	bg = 65535
	if uint32(bf) < uint32(bg) {
		goto am
	}
	x = bg
an:
	bh = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if uint32(x) < uint32(bh) {
		goto ao
	}
	bi = bh
ap:
	if uint32(bi) <= uint32(Q) {
		goto aq
	}
	R = 0
	if l1 == R {
		U = R
		goto c
	}
	if base.B2i32(l1 == 4)|base.B2i32(C != ah) == 0 {
		U = R
		goto c
	}
	do = *(*int32)(unsafe.Add(a, uint32(l0)))
	dp = *(*int32)(unsafe.Add(a, uint32(do)+4))
	if dp != 0 {
		U = R
		goto c
	}
aq:
	if uint32(Q) < uint32(x) {
		goto ar
	}
	k = x
as:
	bj = 0
	if l1 != 4 {
		y = bj
		goto j
	}
	dq = *(*int32)(unsafe.Add(a, uint32(l0)))
	dr = *(*int32)(unsafe.Add(a, uint32(dq)+4))
	if dr != 0 {
		y = bj
		goto j
	}
	y = base.B2i32(uint32(Q) <= uint32(x))
j:
	ds = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	S = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[94])))
	if S < 14 {
		goto at
	}
	dt = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[95]))))
	bk = int32(int64(dt) | int64(y<<(uint(S)%32)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[95]))) = uint16(bk)
	bl = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	bm = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = bl + bm
	du = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(bl+du))) = uint8(bk)
	bn = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = bn + bm
	dv = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	dw = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[96]))))
	*(*uint8)(unsafe.Add(a, uint32(bn+dv))) = uint8(dw)
	bo = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[94])))
	bp = int32(uint32(y&65535) >> (uint(16-bo) % 32))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[95]))) = uint16(bp)
	ai = bo + -13
	aj = bp
au:
	if ai < 9 {
		goto av
	}
	br = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	bs = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = br + bs
	dy = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(br+dy))) = uint8(aj)
	bt = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = bt + bs
	dz = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	dA = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[96]))))
	*(*uint8)(unsafe.Add(a, uint32(bt+dz))) = uint8(dA)
k:
	ak = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[94]))) = ak
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[95]))) = uint16(ak)
	bv = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	T = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = bv + T
	dC = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(bv+dC))) = uint8(k)
	bw = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = bw + T
	dD = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bx = 8
	dE = int32(uint32(k) >> (uint(bx) % 32))
	*(*uint8)(unsafe.Add(a, uint32(bw+dD))) = uint8(dE)
	by = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = by + T
	dF = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bz = k ^ 65535
	*(*uint8)(unsafe.Add(a, uint32(by+dF))) = uint8(bz)
	bA = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = bA + T
	dG = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	dH = int32(uint32(bz) >> (uint(bx) % 32))
	*(*uint8)(unsafe.Add(a, uint32(bA+dG))) = uint8(dH)
	if k == ak {
		goto l
	}
	if k == 0 {
		goto l
	}
	dI = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	dJ = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	base.MemoryCopy(m, dI+dJ, ds+ah, k)
l:
	dK = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = dK + k
	dL = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = dL + k
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = *(*int32)(unsafe.Add(a, uint32(l)+28))
	bB = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[94])))
	if bB != 16 {
		goto aw
	}
	bC = *(*int32)(unsafe.Add(a, uint32(c)+20))
	bD = 1
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = bC + bD
	dM = *(*int32)(unsafe.Add(a, uint32(c)+8))
	dN = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[95]))))
	*(*uint8)(unsafe.Add(a, uint32(bC+dM))) = uint8(dN)
	bE = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = bE + bD
	dO = *(*int32)(unsafe.Add(a, uint32(c)+8))
	dP = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[96]))))
	*(*uint8)(unsafe.Add(a, uint32(bE+dO))) = uint8(dP)
	bF = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+uint32(_consts[95]))) = uint16(bF)
	bH = bF
ax:
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[94]))) = bH
ay:
	bI = *(*int32)(unsafe.Add(a, uint32(c)+20))
	bJ = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if uint32(bI) < uint32(bJ) {
		goto az
	}
	i = bJ
aA:
	if i == 0 {
		goto m
	}
	if i == 0 {
		goto aB
	}
	dU = *(*int32)(unsafe.Add(a, uint32(l)+12))
	dV = *(*int32)(unsafe.Add(a, uint32(c)+16))
	base.MemoryCopy(m, dU, dV, i)
aB:
	dW = *(*int32)(unsafe.Add(a, uint32(l)+12))
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = dW + i
	dX = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = dX + i
	dY = *(*int32)(unsafe.Add(a, uint32(l)+20))
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = dY + i
	dZ = *(*int32)(unsafe.Add(a, uint32(l)+16))
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = dZ - i
	bK = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = bK - i
	if bK != i {
		goto m
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = d0
m:
	if y != 0 {
		goto aC
	}
	bL = 0
aD:
	U = bL
c:
	return U
ad:
	f = B
	goto ae
ai:
	df = *(*int32)(unsafe.Add(a, uint32(e)+48))
	dg = Fn8075(m, df, ag, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = dg
	goto i
ah:
	dd = *(*int32)(unsafe.Add(a, uint32(e)+48))
	de = Fn8072(m, dd, ag, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = de
	goto i
aj:
	be = f
	goto ak
am:
	x = bf
	goto an
ao:
	bi = x
	goto ap
ar:
	k = Q
	goto as
at:
	dx = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[95]))))
	bq = int32(int64(dx) | int64(y<<(uint(S)%32)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[95]))) = uint16(bq)
	ai = S + 3
	aj = bq
	goto au
av:
	if ai < 1 {
		goto k
	}
	bu = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = bu + 1
	dB = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(bu+dB))) = uint8(aj)
	goto k
aw:
	if bB < 8 {
		goto ay
	}
	bG = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = bG + 1
	dQ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	dR = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[95]))))
	*(*uint8)(unsafe.Add(a, uint32(bG+dQ))) = uint8(dR)
	dS = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[96]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+uint32(_consts[95]))) = uint16(dS)
	dT = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[94])))
	bH = dT + -8
	goto ax
az:
	i = bI
	goto aA
aC:
	bL = 2
	goto aD
}
func Fn9200(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var an, ao, ap, j, D, aq, bi, G, J, bj, c, k, b, K, bk, bl int32
	var ar, bm, as, bn, g, bo, at, H, bp, I, bq, br, bs, bt, bu, au int32
	var bv, bw, bx, by, bz, av, bA, bB, bC, bD, bE, aw, bF, bG, bH, ax int32
	var bI, bJ, bK, ay, bL, bM, bN, bO, bP, ab, L, bQ, d, ac, ad, az int32
	var N, E, F, l, O, bR, e, n, P, ae, aA, Q, bS, aB, af, bT int32
	var aC, aD, bU, aE, bV, h, R, bW, f, aF, aG, bX, ag, bY, o, bZ int32
	var p, aH, aI, b0, ah, aJ, aK, b1, ai, aL, aM, aN, b2, aO, b3, q int32
	var b4, r, b5, s int32
	var S, aP, aQ, t, u, aR, T, v, w, aS, U, x, aT, aU, y, i int64
	var aV, V, z, A, aW, aj, W, aX, X, aY, ak, B, aZ, a0, a1, a2 int64
	var al, C, a3, a4, a5, a6, am, Y, a7, a8, Z, a9, ba, aa, bb, bc int64
	var bd, be, bf, bg, bh int64
	if 27 <= uint32(l1) {
		goto b
	}
	ac = 0
	ad = 0
c:
	az = base.I32_rem_u_s(l1, int32(3))
	N = l1 - az
	if uint32(ad) < uint32(N) {
		goto d
	}
	h = ac
e:
	switch az + -1 {
	case 0:
		goto f
	case 1:
		goto g
	default:
		aO = h
	}
h:
	return aO
b:
	an = l1 + -26
	if uint32(l1) < uint32(an) {
		goto i
	}
	ao = an
j:
	ap = 0
	j = ap
	D = ap
k:
	if uint32(j+26) <= uint32(l1) {
		goto l
	}
	aq = 24
	bi = base.I32_rem_u_s(l1+-2, aq)
	G = l1 - bi + aq
	J = 19624224
	bj = m.G0
	c = bj - 32
	m.G0 = c
	if uint32(l1) < uint32(j) {
		goto m
	}
	if uint32(l1) < uint32(G) {
		goto n
	}
	S = base.I64_extend_i32_u(int32(4630)) << 32
	if uint32(j) <= uint32(G) {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = G
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = S | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = S | base.I64_extend_i32_u(c+8)
	Fn8594(m, 16778123, c+16, J)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	ao = 0
	goto j
p:
	L = 19624208
	bQ = m.G0
	d = bQ - 32
	m.G0 = d
	if uint32(l3) < uint32(D) {
		goto q
	}
	if uint32(l3) < uint32(k) {
		goto r
	}
	Y = base.I64_extend_i32_u(int32(4630)) << 32
	if uint32(D) <= uint32(k) {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = k
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = Y | base.I64_extend_i32_u(d+12)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = Y | base.I64_extend_i32_u(d+8)
	Fn8594(m, 16778123, d+16, L)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	k = D + 32
	if uint32(l3) < uint32(k) {
		goto t
	}
	b = l2 + D
	K = l0 + j
	t = *(*int64)(unsafe.Add(a, uint32(K)))
	u = 56
	aR = t << (uint(u) % 64)
	T = 58
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aR)>>(uint(T)%64))))+uint32(_consts[100]))))
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(bk)
	v = 4278190080
	w = 8
	aS = t & v << (uint(w) % 64)
	U = 34
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aS)>>(uint(U)%64))))+uint32(_consts[100]))))
	*(*uint8)(unsafe.Add(a, uint32(b+4))) = uint8(bl)
	ar = 6
	x = *(*int64)(unsafe.Add(a, uint32(K+ar)))
	aT = x << (uint(u) % 64)
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aT)>>(uint(T)%64))))+uint32(_consts[100]))))
	*(*uint8)(unsafe.Add(a, uint32(b+8))) = uint8(bm)
	as = 12
	aU = x & v << (uint(w) % 64)
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aU)>>(uint(U)%64))))+uint32(_consts[100]))))
	*(*uint8)(unsafe.Add(a, uint32(b+as))) = uint8(bn)
	y = 65280
	i = 40
	aV = aR | t&y<<(uint(i)%64)
	V = 52
	g = 63
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aV)>>(uint(V)%64)))&g)+uint32(_consts[100]))))
	*(*uint8)(unsafe.Add(a, uint32(b+1))) = uint8(bo)
	z = 24
	A = 16711680
	aW = int64(uint64(t)>>(uint(w)%64))&v | int64(uint64(t)>>(uint(z)%64))&A | (int64(uint64(t)>>(uint(i)%64))&y | int64(uint64(t)>>(uint(u)%64)))
	at = base.I32_wrap_i64(aW)
	H = 16
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(at)>>(uint(H)%32))&g)+uint32(_consts[100]))))
	*(*uint8)(unsafe.Add(a, uint32(b+7))) = uint8(bp)
	I = 22
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(at)>>(uint(I)%32))&g)+uint32(_consts[100]))))
	*(*uint8)(unsafe.Add(a, uint32(b+ar))) = uint8(bq)
	aj = aV | (t&A<<(uint(z)%64) | aS)
	br = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aj)>>(uint(i)%64)))&g)+uint32(_consts[100]))))
	*(*uint8)(unsafe.Add(a, uint32(b+3))) = uint8(br)
	W = 46
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aj)>>(uint(W)%64)))&g)+uint32(_consts[100]))))
	*(*uint8)(unsafe.Add(a, uint32(b+2))) = uint8(bs)
	aX = aT | x&y<<(uint(i)%64)
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aX)>>(uint(V)%64)))&g)+uint32(_consts[100]))))
	*(*uint8)(unsafe.Add(a, uint32(b+9))) = uint8(bt)
	X = 28
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aj|aW)>>(uint(X)%64)))&g)+uint32(_consts[100]))))
	*(*uint8)(unsafe.Add(a, uint32(b+5))) = uint8(bu)
	aY = int64(uint64(x)>>(uint(w)%64))&v | int64(uint64(x)>>(uint(z)%64))&A | (int64(uint64(x)>>(uint(i)%64))&y | int64(uint64(x)>>(uint(u)%64)))
	au = base.I32_wrap_i64(aY)
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(au)>>(uint(H)%32))&g)+uint32(_consts[100]))))
	*(*uint8)(unsafe.Add(a, uint32(b+15))) = uint8(bv)
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(au)>>(uint(I)%32))&g)+uint32(_consts[100]))))
	*(*uint8)(unsafe.Add(a, uint32(b+14))) = uint8(bw)
	ak = aX | (x&A<<(uint(z)%64) | aU)
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ak)>>(uint(i)%64)))&g)+uint32(_consts[100]))))
	*(*uint8)(unsafe.Add(a, uint32(b+11))) = uint8(bx)
	by = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ak)>>(uint(W)%64)))&g)+uint32(_consts[100]))))
	*(*uint8)(unsafe.Add(a, uint32(b+10))) = uint8(by)
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ak|aY)>>(uint(X)%64)))&g)+uint32(_consts[100]))))
	*(*uint8)(unsafe.Add(a, uint32(b+13))) = uint8(bz)
	B = *(*int64)(unsafe.Add(a, uint32(K+as)))
	aZ = int64(uint64(B)>>(uint(w)%64))&v | int64(uint64(B)>>(uint(z)%64))&A | (int64(uint64(B)>>(uint(i)%64))&y | int64(uint64(B)>>(uint(u)%64)))
	av = base.I32_wrap_i64(aZ)
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(av)>>(uint(H)%32))&g)+uint32(_consts[100]))))
	*(*uint8)(unsafe.Add(a, uint32(b+23))) = uint8(bA)
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(av)>>(uint(I)%32))&g)+uint32(_consts[100]))))
	*(*uint8)(unsafe.Add(a, uint32(b+I))) = uint8(bB)
	a0 = B << (uint(u) % 64)
	a1 = a0 | B&y<<(uint(i)%64)
	a2 = B & v << (uint(w) % 64)
	al = a1 | (B&A<<(uint(z)%64) | a2)
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(al|aZ)>>(uint(X)%64)))&g)+uint32(_consts[100]))))
	*(*uint8)(unsafe.Add(a, uint32(b+21))) = uint8(bC)
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a2)>>(uint(U)%64))))+uint32(_consts[100]))))
	*(*uint8)(unsafe.Add(a, uint32(b+20))) = uint8(bD)
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(al)>>(uint(i)%64)))&g)+uint32(_consts[100]))))
	*(*uint8)(unsafe.Add(a, uint32(b+19))) = uint8(bE)
	aw = 18
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(al)>>(uint(W)%64)))&g)+uint32(_consts[100]))))
	*(*uint8)(unsafe.Add(a, uint32(b+aw))) = uint8(bF)
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a1)>>(uint(V)%64)))&g)+uint32(_consts[100]))))
	*(*uint8)(unsafe.Add(a, uint32(b+17))) = uint8(bG)
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a0)>>(uint(T)%64))))+uint32(_consts[100]))))
	*(*uint8)(unsafe.Add(a, uint32(b+H))) = uint8(bH)
	ax = 24
	C = *(*int64)(unsafe.Add(a, uint32(K+aw)))
	a3 = C << (uint(u) % 64)
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a3)>>(uint(T)%64))))+uint32(_consts[100]))))
	*(*uint8)(unsafe.Add(a, uint32(b+ax))) = uint8(bI)
	a4 = C & v << (uint(w) % 64)
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a4)>>(uint(U)%64))))+uint32(_consts[100]))))
	*(*uint8)(unsafe.Add(a, uint32(b+28))) = uint8(bJ)
	a5 = a3 | C&y<<(uint(i)%64)
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a5)>>(uint(V)%64)))&g)+uint32(_consts[100]))))
	*(*uint8)(unsafe.Add(a, uint32(b+25))) = uint8(bK)
	a6 = int64(uint64(C)>>(uint(w)%64))&v | int64(uint64(C)>>(uint(z)%64))&A | (int64(uint64(C)>>(uint(i)%64))&y | int64(uint64(C)>>(uint(u)%64)))
	ay = base.I32_wrap_i64(a6)
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(ay)>>(uint(H)%32))&g)+uint32(_consts[100]))))
	*(*uint8)(unsafe.Add(a, uint32(b+31))) = uint8(bL)
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(ay)>>(uint(I)%32))&g)+uint32(_consts[100]))))
	*(*uint8)(unsafe.Add(a, uint32(b+30))) = uint8(bM)
	am = a5 | (C&A<<(uint(z)%64) | a4)
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(am)>>(uint(i)%64)))&g)+uint32(_consts[100]))))
	*(*uint8)(unsafe.Add(a, uint32(b+27))) = uint8(bN)
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(am)>>(uint(W)%64)))&g)+uint32(_consts[100]))))
	*(*uint8)(unsafe.Add(a, uint32(b+26))) = uint8(bO)
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(am|a6)>>(uint(X)%64)))&g)+uint32(_consts[100]))))
	*(*uint8)(unsafe.Add(a, uint32(b+29))) = uint8(bP)
	ab = j + ax
	if uint32(ao) < uint32(ab) {
		ac = k
		ad = ab
		goto c
	}
	j = ab
	D = k
	goto k
o:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = G
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l1
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = S | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = S | base.I64_extend_i32_u(c+8)
	Fn8594(m, 16778798, c+16, J)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = G
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l1
	aQ = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = aQ | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = aQ | base.I64_extend_i32_u(c+8)
	Fn8594(m, 16778798, c+16, J)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l1
	aP = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = aP | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = aP | base.I64_extend_i32_u(c+8)
	Fn8594(m, 16778741, c+16, J)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
t:
	goto p
s:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l3
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = Y | base.I64_extend_i32_u(d+12)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = Y | base.I64_extend_i32_u(d+8)
	Fn8594(m, 16778798, d+16, L)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
r:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l3
	a8 = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = a8 | base.I64_extend_i32_u(d+12)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = a8 | base.I64_extend_i32_u(d+8)
	Fn8594(m, 16778798, d+16, L)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l3
	a7 = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = a7 | base.I64_extend_i32_u(d+12)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = a7 | base.I64_extend_i32_u(d+8)
	Fn8594(m, 16778741, d+16, L)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
u:
	b5 = m.G0
	s = b5 - 32
	m.G0 = s
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = l3
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = ai
	bh = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(s)+24)) = bh | base.I64_extend_i32_u(s+8)
	*(*int64)(unsafe.Add(a, uint32(s)+16)) = bh | base.I64_extend_i32_u(s+12)
	Fn8594(m, 16778292, s+16, 19624128)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
v:
	b4 = m.G0
	r = b4 - 32
	m.G0 = r
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = l3
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = ah
	bg = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(r)+24)) = bg | base.I64_extend_i32_u(r+8)
	*(*int64)(unsafe.Add(a, uint32(r)+16)) = bg | base.I64_extend_i32_u(r+12)
	Fn8594(m, 16778292, r+16, 19624112)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
w:
	b3 = m.G0
	q = b3 - 32
	m.G0 = q
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = l3
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = h
	bf = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(q)+24)) = bf | base.I64_extend_i32_u(q+8)
	*(*int64)(unsafe.Add(a, uint32(q)+16)) = bf | base.I64_extend_i32_u(q+12)
	Fn8594(m, 16778292, q+16, 19624096)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(aL)+uint32(_consts[100]))))
	*(*uint8)(unsafe.Add(a, uint32(l2+aN))) = uint8(b2)
	aO = aM + h
	goto h
g:
	if uint32(l3) <= uint32(h) {
		goto w
	}
	aH = l0 + N
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(aH))))
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aI)>>2))+uint32(_consts[100]))))
	*(*uint8)(unsafe.Add(a, uint32(l2+h))) = uint8(b0)
	ah = h + 1
	if uint32(l3) <= uint32(ah) {
		goto v
	}
	aJ = 4
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(aH)+1)))
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32((aI<<(uint(aJ)%32)|int32(uint32(aK)>>(uint(aJ)%32))&15)&63)+uint32(_consts[100]))))
	*(*uint8)(unsafe.Add(a, uint32(l2+ah))) = uint8(b1)
	ai = h + 2
	if uint32(l3) <= uint32(ai) {
		goto u
	}
	aL = aK << 2 & 60
	aM = 3
	aN = ai
	goto a
f:
	if uint32(l3) <= uint32(h) {
		goto x
	}
	aF = 2
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(l0+N))))
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aG)>>(uint(aF)%32)))+uint32(_consts[100]))))
	*(*uint8)(unsafe.Add(a, uint32(l2+h))) = uint8(bX)
	ag = h + 1
	if uint32(l3) <= uint32(ag) {
		goto y
	}
	aL = aG << 4 & 48
	aM = aF
	aN = ag
	goto a
z:
	R = 19624176
	bW = m.G0
	f = bW - 32
	m.G0 = f
	if uint32(l3) < uint32(E) {
		goto A
	}
	if uint32(l3) < uint32(n) {
		goto B
	}
	aa = base.I64_extend_i32_u(int32(4630)) << 32
	if uint32(E) <= uint32(n) {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = n
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = aa | base.I64_extend_i32_u(f+12)
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = aa | base.I64_extend_i32_u(f+8)
	Fn8594(m, 16778123, f+16, R)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	E = ac
	F = ad
D:
	l = F + 3
	if uint32(l) <= uint32(l1) {
		goto E
	}
	O = 19624192
	bR = m.G0
	e = bR - 32
	m.G0 = e
	if uint32(l1) < uint32(F) {
		goto F
	}
	if uint32(l1) < uint32(l) {
		goto G
	}
	Z = base.I64_extend_i32_u(int32(4630)) << 32
	if uint32(F) <= uint32(l) {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = F
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = l
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = Z | base.I64_extend_i32_u(e+12)
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = Z | base.I64_extend_i32_u(e+8)
	Fn8594(m, 16778123, e+16, O)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
I:
	h = n
	goto e
E:
	n = E + 4
	if uint32(l3) < uint32(n) {
		goto z
	}
	P = l2 + E
	ae = l0 + F
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	Q = 2
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aA)>>(uint(Q)%32)))+uint32(_consts[100]))))
	*(*uint8)(unsafe.Add(a, uint32(P))) = uint8(bS)
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(ae+Q))))
	af = 63
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(aB&af)+uint32(_consts[100]))))
	*(*uint8)(unsafe.Add(a, uint32(P+3))) = uint8(bT)
	aC = 1
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(ae+aC))))
	bU = int32(*(*uint8)(unsafe.Add(a, uint32((aD<<(uint(Q)%32)|int32(uint32(aB)>>6))&af)+uint32(_consts[100]))))
	*(*uint8)(unsafe.Add(a, uint32(P+Q))) = uint8(bU)
	aE = 4
	bV = int32(*(*uint8)(unsafe.Add(a, uint32((aA<<(uint(aE)%32)|int32(uint32(aD)>>(uint(aE)%32))&15)&af)+uint32(_consts[100]))))
	*(*uint8)(unsafe.Add(a, uint32(P+aC))) = uint8(bV)
	if uint32(l) < uint32(N) {
		E = n
		F = l
		goto D
	}
	goto I
H:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = l1
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = Z | base.I64_extend_i32_u(e+12)
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = Z | base.I64_extend_i32_u(e+8)
	Fn8594(m, 16778798, e+16, O)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
G:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = l1
	ba = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = ba | base.I64_extend_i32_u(e+12)
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = ba | base.I64_extend_i32_u(e+8)
	Fn8594(m, 16778798, e+16, O)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
F:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = F
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = l1
	a9 = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = a9 | base.I64_extend_i32_u(e+12)
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = a9 | base.I64_extend_i32_u(e+8)
	Fn8594(m, 16778741, e+16, O)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
C:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = l3
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = aa | base.I64_extend_i32_u(f+12)
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = aa | base.I64_extend_i32_u(f+8)
	Fn8594(m, 16778798, f+16, R)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
B:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = l3
	bc = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = bc | base.I64_extend_i32_u(f+12)
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = bc | base.I64_extend_i32_u(f+8)
	Fn8594(m, 16778798, f+16, R)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
A:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = l3
	bb = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = bb | base.I64_extend_i32_u(f+12)
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = bb | base.I64_extend_i32_u(f+8)
	Fn8594(m, 16778741, f+16, R)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
x:
	bZ = m.G0
	p = bZ - 32
	m.G0 = p
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = l3
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = h
	be = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(p)+24)) = be | base.I64_extend_i32_u(p+8)
	*(*int64)(unsafe.Add(a, uint32(p)+16)) = be | base.I64_extend_i32_u(p+12)
	Fn8594(m, 16778292, p+16, 19624144)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
y:
	bY = m.G0
	o = bY - 32
	m.G0 = o
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = l3
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = ag
	bd = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(o)+24)) = bd | base.I64_extend_i32_u(o+8)
	*(*int64)(unsafe.Add(a, uint32(o)+16)) = bd | base.I64_extend_i32_u(o+12)
	Fn8594(m, 16778292, o+16, 19624160)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn9450(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var aY, aZ, b, a0, a1, K, a2, a3, i, L, N, a4, a5, a6, a7, O int32
	var u, a8, a9, ba, bb, bc, bd, P, be, bf, j, Q, R, bg, bh, bi int32
	var bj, S, bk, k, bl, bm, bn, T, bo, bp, l, U, V, bq, br, bs int32
	var bt, W, bu, g, bv, X, bw, n, bx, by, bz, Y, bA, bB, o, Z int32
	var aa, bC, bD, bE, bF, ab, e, bG, ac, bH, c, ad, v, bI, w, bJ int32
	var bK, bL, bM, x, bN, bO, ae, af, ag, bP, ah, bQ, bR, bS, ai, bT int32
	var bU, p, aj, ak, bV, bW, bX, bY, al, bZ, f, b0, G, y, b1, b2 int32
	var b3, r, z, am, d, b4, h, b5, b6, an, ao, A, ap, aq, ar, H int32
	var q, B, I, J, b7, as, at, au, s, av, aw, ax, b8, b9, ca, ay int32
	var az, aA, aB, cb, aC, cc, aD, aE, t, aF, cd, C, ce, aG, aH, aI int32
	var aJ, aK, cf, cg, D, aL, aM, E, aN, aO, aP, aQ, F, aR, aS int32
	var ch, ci, cj, ck, cl, cm, cn, co, cp, cq, cr, cs, ct, cu, cv, cw int64
	var cx, cy, cz, cA, cB, cC, cD, cE, cF, cG, cH, cI, cJ, cK, cL, cM int64
	var cN, cO, cP, cQ, cR, cS, aT, cT, cU, cV, cW, cX, cY, cZ, c0, c1 int64
	var c2, c3, c4, c5, c6, c7, c8, c9, aU, aV, aW, aX int64
	_, _, _, _, _ = aY, bb, bl, bx, bQ
	aY = 0
	aZ = m.G0
	b = aZ - 336
	m.G0 = b
	ch = *(*int64)(unsafe.Add(a, _consts[101]))
	*(*int64)(unsafe.Add(a, uint32(b)+292)) = ch
	a0 = *(*int32)(unsafe.Add(a, _consts[102]))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = b + 335
	if a0 == 2 {
		O = 20514068
		goto t
	}
	a1 = 20514064
	K = b + 288
	a2 = 0
	a3 = m.G0
	i = a3 - 32
	m.G0 = i
	L = *(*int32)(unsafe.Add(a, _consts[103]))
	*(*int32)(unsafe.Add(a, _consts[103])) = a2
	N = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = N
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = L
	a4 = *(*int32)(unsafe.Add(a, uint32(K)+8))
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = a4
	ci = *(*int64)(unsafe.Add(a, uint32(K)))
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = ci
	a5 = *(*int32)(unsafe.Add(a, _consts[102]))
	if a5 != 2 {
		goto u
	}
	Fn4273(m, N)
	a = m.M
	a6 = 0
	*(*int32)(unsafe.Add(a, _consts[103])) = L
	a7 = int32(*(*uint8)(unsafe.Add(a, _consts[104])))
	if a7 == a6 {
		goto h
	}
	Fn8563(m)
	a = m.M
h:
	m.G0 = i + 32
	O = 20514068
t:
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	a8 = *(*int32)(unsafe.Add(a, uint32(O)))
	Fn9338(m, b+24, u, a8)
	a = m.M
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if a9 != 1 {
		goto v
	}
	cj = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cm
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
b:
	m.G0 = b + 336
	return
u:
	Fn8670(m, a1, i+8)
	a = m.M
	goto h
v:
	ba = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ba
	bb = 0
	cn = *(*int64)(unsafe.Add(a, _consts[105]))
	*(*int64)(unsafe.Add(a, uint32(b)+292)) = cn
	bc = *(*int32)(unsafe.Add(a, _consts[106]))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = b + 335
	if bc == 2 {
		S = 20514132
		goto w
	}
	bd = 20514128
	P = b + 288
	be = 0
	bf = m.G0
	j = bf - 32
	m.G0 = j
	Q = *(*int32)(unsafe.Add(a, _consts[103]))
	*(*int32)(unsafe.Add(a, _consts[103])) = be
	R = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = R
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = Q
	bg = *(*int32)(unsafe.Add(a, uint32(P)+8))
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = bg
	co = *(*int64)(unsafe.Add(a, uint32(P)))
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = co
	bh = *(*int32)(unsafe.Add(a, _consts[106]))
	if bh != 2 {
		goto x
	}
	Fn4273(m, R)
	a = m.M
	bi = 0
	*(*int32)(unsafe.Add(a, _consts[103])) = Q
	bj = int32(*(*uint8)(unsafe.Add(a, _consts[104])))
	if bj == bi {
		goto i
	}
	Fn8563(m)
	a = m.M
i:
	m.G0 = j + 32
	S = 20514132
w:
	Fn9350(m, b+24, u, S)
	a = m.M
	bk = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if bk != 1 {
		goto y
	}
	cp = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cs
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
a:
	F = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if F == 0 {
		goto b
	}
	aR = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aR {
		goto b
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = aS
	if aS != 0 {
		goto b
	}
	Fn2144(m, F)
	a = m.M
	goto b
x:
	Fn8670(m, bd, j+8)
	a = m.M
	goto i
y:
	k = *(*int32)(unsafe.Add(a, uint32(b)+28))
	bl = 0
	ct = *(*int64)(unsafe.Add(a, _consts[107]))
	*(*int64)(unsafe.Add(a, uint32(b)+292)) = ct
	bm = *(*int32)(unsafe.Add(a, _consts[108]))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = b + 335
	if bm == 2 {
		W = 20514084
		goto z
	}
	bn = 20514080
	T = b + 288
	bo = 0
	bp = m.G0
	l = bp - 32
	m.G0 = l
	U = *(*int32)(unsafe.Add(a, _consts[103]))
	*(*int32)(unsafe.Add(a, _consts[103])) = bo
	V = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = V
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = U
	bq = *(*int32)(unsafe.Add(a, uint32(T)+8))
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = bq
	cu = *(*int64)(unsafe.Add(a, uint32(T)))
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = cu
	br = *(*int32)(unsafe.Add(a, _consts[108]))
	if br != 2 {
		goto A
	}
	Fn4273(m, V)
	a = m.M
	bs = 0
	*(*int32)(unsafe.Add(a, _consts[103])) = U
	bt = int32(*(*uint8)(unsafe.Add(a, _consts[104])))
	if bt == bs {
		goto j
	}
	Fn8563(m)
	a = m.M
j:
	m.G0 = l + 32
	W = 20514084
z:
	Fn9425(m, b+24, u, W)
	a = m.M
	bu = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if bu != 1 {
		goto B
	}
	cv = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cy
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
e:
	b8 = 0
	b9 = *(*int32)(unsafe.Add(a, _consts[103]))
	if b8 < b9 {
		goto C
	}
	Fn8601(m, k)
	a = m.M
	goto a
A:
	Fn8670(m, bn, l+8)
	a = m.M
	goto j
C:
	aP = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aP {
		goto a
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aQ
	if aQ != 0 {
		goto a
	}
	Fn2144(m, k)
	a = m.M
	goto a
D:
	ca = *(*int32)(unsafe.Add(a, uint32(b)+300))
	ay = *(*int32)(unsafe.Add(a, uint32(b)+296))
	az = *(*int32)(unsafe.Add(a, uint32(b)+292))
	aA = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aA {
		goto k
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aB
	if aB != 0 {
		goto k
	}
	Fn2144(m, f)
	a = m.M
k:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = n
	cb = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if cb != 0 {
		goto E
	}
	aC = 0
F:
	Fn9486(m, b+288, l1, aC, 2)
	a = m.M
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(b)+288)))
	if cc != 1 {
		goto G
	}
	aU = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+146)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+154)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+162)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+170)) = aX
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = aX
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = aW
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = aV
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aU
	aD = 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = aD
	aE = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = aE + -1
	if aE != aD {
		goto f
	}
	t = *(*int32)(unsafe.Add(a, uint32(b+136)))
	Fn8868(m, t+8)
	a = m.M
	if t == -1 {
		goto f
	}
	aF = *(*int32)(unsafe.Add(a, uint32(t)+4))
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = aF + -1
	if aF != 1 {
		goto f
	}
	Fn12725(m, t)
	a = m.M
f:
	cd = 0
	C = *(*int32)(unsafe.Add(a, uint32(b+132)))
	ce = *(*int32)(unsafe.Add(a, _consts[103]))
	if cd < ce {
		goto H
	}
	Fn8601(m, C)
	a = m.M
I:
	if az != 0 {
		Fn12726(m, ay)
		a = m.M
	}
	aI = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aI {
		goto a
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aJ
	if aJ != 0 {
		goto a
	}
	Fn2144(m, g)
	a = m.M
	goto a
B:
	g = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = g
	bv = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if bv != 0 {
		goto J
	}
	X = 0
K:
	Fn9226(m, b+24, b+16, X, l2)
	a = m.M
	bw = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if bw != 1 {
		goto L
	}
	cz = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cC
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
l:
	aw = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aw {
		goto e
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ax
	if ax != 0 {
		goto e
	}
	Fn2144(m, g)
	a = m.M
	goto e
J:
	X = b + 12
	goto K
L:
	n = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = n
	bx = 0
	cD = *(*int64)(unsafe.Add(a, _consts[109]))
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = cD
	by = *(*int32)(unsafe.Add(a, _consts[110]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + 335
	if by == 2 {
		ab = 20514100
		goto M
	}
	bz = 20514096
	Y = b + 24
	bA = 0
	bB = m.G0
	o = bB - 32
	m.G0 = o
	Z = *(*int32)(unsafe.Add(a, _consts[103]))
	*(*int32)(unsafe.Add(a, _consts[103])) = bA
	aa = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+24)) = aa
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = Z
	bC = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = bC
	cE = *(*int64)(unsafe.Add(a, uint32(Y)))
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = cE
	bD = *(*int32)(unsafe.Add(a, _consts[110]))
	if bD != 2 {
		goto N
	}
	Fn4273(m, aa)
	a = m.M
	bE = 0
	*(*int32)(unsafe.Add(a, _consts[103])) = Z
	bF = int32(*(*uint8)(unsafe.Add(a, _consts[104])))
	if bF == bE {
		goto m
	}
	Fn8563(m)
	a = m.M
m:
	m.G0 = o + 32
	ab = 20514100
M:
	e = b + 216
	bG = *(*int32)(unsafe.Add(a, uint32(ab)))
	ac = 0
	bH = m.G0
	c = bH - 96
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = ac
	ad = Fn1799(m, u, bG, c+44)
	a = m.M
	if ad < ac {
		goto O
	}
	if ad == 0 {
		goto P
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)+44))
	Fn8690(m, c, v)
	a = m.M
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if bI == 0 {
		goto Q
	}
	cF = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = cI
	ae = 1
R:
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(ae)
	af = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < af {
		goto c
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ag
	if ag != 0 {
		goto c
	}
	Fn2144(m, v)
	a = m.M
c:
	m.G0 = c + 96
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(b)+216)))
	if bP != 1 {
		goto S
	}
	cN = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cQ
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
d:
	au = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = au + -1
	if au != 1 {
		goto l
	}
	s = *(*int32)(unsafe.Add(a, uint32(b+20)))
	Fn8868(m, s+8)
	a = m.M
	if s == -1 {
		goto n
	}
	av = *(*int32)(unsafe.Add(a, uint32(s)+4))
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = av + -1
	if av != 1 {
		goto n
	}
	Fn12725(m, s)
	a = m.M
n:
	goto l
N:
	Fn8670(m, bz, o+8)
	a = m.M
	goto m
T:
	Fn8570(m, w)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	*(*uint8)(unsafe.Add(a, uint32(e)+1)) = uint8(bO)
	ae = 0
	goto R
P:
	bN = 512
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(bN)
	goto c
O:
	w = Fn4125(m)
	a = m.M
	if w == 0 {
		goto U
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(w)+4))
	bK = *(*int32)(unsafe.Add(a, _consts[113]))
	if bK == 2 {
		goto V
	}
	Fn8564(m, c+95)
	a = m.M
V:
	bL = *(*int32)(unsafe.Add(a, _consts[114]))
	if bJ == bL {
		goto T
	}
	Fn8565(m, c+56, w)
	a = m.M
W:
	bM = 1
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(bM)
	x = c + 56
	cJ = *(*int64)(unsafe.Add(a, uint32(x)+24))
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(x)+16))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(x)+8))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(x)))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = cM
	goto c
U:
	Fn8566(m, c+56)
	a = m.M
	goto W
S:
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(b)+217)))
	bQ = 0
	cR = *(*int64)(unsafe.Add(a, _consts[111]))
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = cR
	bR = *(*int32)(unsafe.Add(a, _consts[112]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + 335
	if bR == 2 {
		al = 20514116
		goto X
	}
	bS = 20514112
	ai = b + 24
	bT = 0
	bU = m.G0
	p = bU - 32
	m.G0 = p
	aj = *(*int32)(unsafe.Add(a, _consts[103]))
	*(*int32)(unsafe.Add(a, _consts[103])) = bT
	ak = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+24)) = ak
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = aj
	bV = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = bV
	cS = *(*int64)(unsafe.Add(a, uint32(ai)))
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = cS
	bW = *(*int32)(unsafe.Add(a, _consts[112]))
	if bW != 2 {
		goto Y
	}
	Fn4273(m, ak)
	a = m.M
	bX = 0
	*(*int32)(unsafe.Add(a, _consts[103])) = aj
	bY = int32(*(*uint8)(unsafe.Add(a, _consts[104])))
	if bY == bX {
		goto o
	}
	Fn8563(m)
	a = m.M
o:
	m.G0 = p + 32
	al = 20514116
X:
	bZ = *(*int32)(unsafe.Add(a, uint32(al)))
	f = Fn2167(m, k, bZ)
	a = m.M
	if f != 0 {
		goto Z
	}
	b0 = m.G0
	G = b0 - 16
	m.G0 = G
	y = Fn4125(m)
	a = m.M
	if y == 0 {
		aT = 0
		goto aa
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(y)+4))
	b2 = *(*int32)(unsafe.Add(a, _consts[113]))
	if b2 == 2 {
		goto ab
	}
	Fn8564(m, G+15)
	a = m.M
ab:
	b3 = *(*int32)(unsafe.Add(a, _consts[114]))
	if b1 == b3 {
		goto ac
	}
	Fn8565(m, b+32, y)
	a = m.M
	aT = 1
aa:
	*(*int64)(unsafe.Add(a, uint32(b+24))) = aT
	m.G0 = G + 16
	cT = *(*int64)(unsafe.Add(a, uint32(b)+24))
	if cT != 1 {
		goto ad
	}
	cU = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = cX
ae:
	cY = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c1
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto d
Y:
	Fn8670(m, bS, p+8)
	a = m.M
	goto o
Z:
	d = b + 288
	b4 = m.G0
	h = b4 - 48
	m.G0 = h
	b5 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(b5)+87)))
	if b6&16 != 0 {
		goto af
	}
	an = *(*int32)(unsafe.Add(a, _consts[115]))
	if 1073741823 < an {
		goto ag
	}
	*(*int32)(unsafe.Add(a, _consts[115])) = an + 1
ag:
	ao = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ao {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = ao + 1
ah:
	A = Fn12722(m, 8)
	a = m.M
	if A == 0 {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = 20225472
	*(*int32)(unsafe.Add(a, uint32(A))) = f
	ap = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+36)) = uint8(ap)
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = 19765972
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = A
	aq = 1
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = aq
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(ap)
	J = aq
p:
	*(*int32)(unsafe.Add(a, uint32(d))) = J
	m.G0 = h + 48
	b7 = *(*int32)(unsafe.Add(a, uint32(b)+288))
	if b7 != 1 {
		goto D
	}
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c9
	as = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < as {
		goto d
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = at
	if at != 0 {
		goto d
	}
	Fn2144(m, f)
	a = m.M
	goto d
ac:
	Fn8570(m, y)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ad:
	r = b + 256
	z = Fn12722(m, 8)
	a = m.M
	if z != 0 {
		goto aj
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ak:
	goto ae
aj:
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(z))) = 19765396
	am = 0
	*(*uint8)(unsafe.Add(a, uint32(r)+28)) = uint8(am)
	*(*int32)(unsafe.Add(a, uint32(r)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(r)+20)) = z
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(r))) = uint8(am)
	goto ak
al:
	Fn8633(m, 1, q)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ai:
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
af:
	*(*int32)(unsafe.Add(a, uint32(h)+44)) = 0
	ar = Fn3114(m, f, h+44)
	a = m.M
	if ar == 0 {
		Fn8616(m, h+8)
		a = m.M
		c2 = *(*int64)(unsafe.Add(a, uint32(h)+8))
		*(*int64)(unsafe.Add(a, uint32(d)+8)) = c2
		H = h + 16
		c3 = *(*int64)(unsafe.Add(a, uint32(H)))
		*(*int64)(unsafe.Add(a, uint32(d)+16)) = c3
		c4 = *(*int64)(unsafe.Add(a, uint32(H)+8))
		*(*int64)(unsafe.Add(a, uint32(d)+24)) = c4
		c5 = *(*int64)(unsafe.Add(a, uint32(H)+16))
		*(*int64)(unsafe.Add(a, uint32(d)+32)) = c5
		J = 1
		goto p
	}
	q = *(*int32)(unsafe.Add(a, uint32(h)+44))
	if q != 0 {
		goto am
	}
	I = 1
q:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = I
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = q
	J = 0
	goto p
am:
	B = Fn12722(m, q)
	a = m.M
	if B == 0 {
		goto al
	}
	if q == 0 {
		I = B
		goto q
	}
	base.MemoryCopy(m, B, ar, q)
	I = B
	goto q
E:
	aC = b + 12
	goto F
G:
	if ah == 2 {
		goto an
	}
	aK = ah
ao:
	*(*uint8)(unsafe.Add(a, uint32(b)+49)) = uint8(aK)
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ca
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ay
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = az
	cf = 27
	*(*uint8)(unsafe.Add(a, uint32(b)+24)) = uint8(cf)
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(b)+289)))
	*(*uint8)(unsafe.Add(a, uint32(b)+48)) = uint8(base.B2i32(cg == 0))
	D = Fn12722(m, 112)
	a = m.M
	if D != 0 {
		goto ap
	}
	Fn8571(m, 8, 112)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
H:
	aG = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aG {
		goto r
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aH
	if aH != 0 {
		goto r
	}
	Fn2144(m, C)
	a = m.M
r:
	goto I
an:
	aK = 0
	goto ao
aq:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = D
	aL = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aL {
		goto s
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aM
	if aM != 0 {
		goto s
	}
	Fn2144(m, g)
	a = m.M
s:
	E = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if E == 0 {
		goto g
	}
	aN = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aN {
		goto g
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = aO
	if aO != 0 {
		goto g
	}
	Fn2144(m, E)
	a = m.M
g:
	goto b
ap:
	*(*int64)(unsafe.Add(a, uint32(D))) = 4294967297
	base.MemoryCopy(m, D+8, b+24, int32(104))
	goto aq
}
func Fn9504(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var aR, aS, b, aT, aU, N, aV, aW, e, O, P, aX, aY, aZ, a0, Q int32
	var a1, a2, a3, c, R, u, S, T, U, V, W, v, a4, w, X, x int32
	var Y, Z, y, aa, ab, a5, a6, a7, l, z, A, ac, ad, a8, a9, d int32
	var ba, bb, bc, ae, B, af, ag, ah, ai, aj, C, q, ak, n, bd, D int32
	var al, E, am, an, F, ao, ap, be, bf, bg, bh, bi, r, aq, bj, f int32
	var G, ar, H, as, bk, at, I, J, bl, bm, bn, bo, bp, K, g, bq int32
	var br, au, bs, L, av, aw, ax, ay, bt, i, az, aA, bu, bv, bw, o int32
	var j, k, bx, by, h, aB, bz, s, bA, aC, aD, aE, aF, t, bB, bC int32
	var aG, aH, p, bD, bE, aI, aJ, aK, aL, aM, aN, aO int32
	var bF, bG, bH, bI, bJ, bK, bL, bM, bN, bO, bP, bQ, bR, bS, bT, bU int64
	var bV, bW, bX, aP, aQ, bY, bZ, b0, b1, b2, b3, b4, b5, b6, b7, b8 int64
	var b9, ca, cb, cc, cd, ce, cf, cg int64
	_ = aR
	aR = 0
	aS = m.G0
	b = aS - 240
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l2
	bF = *(*int64)(unsafe.Add(a, _consts[116]))
	*(*int64)(unsafe.Add(a, uint32(b)+204)) = bF
	aT = *(*int32)(unsafe.Add(a, _consts[117]))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = b + 239
	if aT == 2 {
		Q = 20504900
		goto m
	}
	aU = 20504896
	N = b + 200
	aV = 0
	aW = m.G0
	e = aW - 32
	m.G0 = e
	O = *(*int32)(unsafe.Add(a, _consts[103]))
	*(*int32)(unsafe.Add(a, _consts[103])) = aV
	P = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = P
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = O
	aX = *(*int32)(unsafe.Add(a, uint32(N)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = aX
	bG = *(*int64)(unsafe.Add(a, uint32(N)))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = bG
	aY = *(*int32)(unsafe.Add(a, _consts[117]))
	if aY != 2 {
		goto n
	}
	Fn4273(m, P)
	a = m.M
	aZ = 0
	*(*int32)(unsafe.Add(a, _consts[103])) = O
	a0 = int32(*(*uint8)(unsafe.Add(a, _consts[104])))
	if a0 == aZ {
		goto g
	}
	Fn8563(m)
	a = m.M
g:
	m.G0 = e + 32
	Q = 20504900
m:
	a1 = *(*int32)(unsafe.Add(a, uint32(l1)))
	a2 = *(*int32)(unsafe.Add(a, uint32(Q)))
	Fn9513(m, b+40, a1, a2)
	a = m.M
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if a3 != 1 {
		goto o
	}
	bH = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bK
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
a:
	m.G0 = b + 240
	return
n:
	Fn8670(m, aU, e+8)
	a = m.M
	goto g
p:
	Fn8571(m, 4, 144)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	c = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if c == 0 {
		goto q
	}
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741824 <= R {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = R + 1
r:
	u = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = u
	S = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = c
	T = b + 40
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = b + 96
	U = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = b + 239
	if uint32(u) < uint32(U) {
		goto s
	}
	V = U
t:
	if V == 0 {
		l = c
		goto h
	}
	W = c
	v = S
u:
	a4 = *(*int32)(unsafe.Add(a, uint32(W)+12))
	w = *(*int32)(unsafe.Add(a, uint32(a4+v<<2)))
	X = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < X {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = X + 1
v:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = v + 1
	Fn9514(m, b+200, b+120, w)
	a = m.M
	x = int32(*(*uint8)(unsafe.Add(a, uint32(b)+232)))
	if x != 254 {
		goto w
	}
	Y = *(*int32)(unsafe.Add(a, uint32(b)+88))
	Z = *(*int32)(unsafe.Add(a, uint32(b)+92))
	y = *(*int32)(unsafe.Add(a, uint32(b)+84))
	aa = *(*int32)(unsafe.Add(a, uint32(y)+8))
	if uint32(Z) < uint32(aa) {
		goto x
	}
	ab = aa
y:
	if uint32(Y) < uint32(ab) {
		W = y
		v = Y
		goto u
	}
	l = y
h:
	z = 4
	A = 0
	ac = *(*int32)(unsafe.Add(a, uint32(l)))
	if ac <= 1073741823 {
		goto z
	}
	o = 0
	j = z
	k = A
c:
	ca = *(*int64)(unsafe.Add(a, uint32(b)+40))
	if ca != 1 {
		goto A
	}
	cb = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cd
	bx = *(*int32)(unsafe.Add(a, uint32(b)+52))
	by = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if k == 0 {
		goto B
	}
	h = j
	aB = k
C:
	bz = 0
	s = *(*int32)(unsafe.Add(a, uint32(h)))
	bA = *(*int32)(unsafe.Add(a, _consts[103]))
	if bz < bA {
		goto D
	}
	Fn8601(m, s)
	a = m.M
d:
	aE = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aF + -1
	if aF != 1 {
		goto E
	}
	Fn8865(m, h+12)
	a = m.M
E:
	t = *(*int32)(unsafe.Add(a, uint32(h)+16))
	bB = 0
	bC = *(*int32)(unsafe.Add(a, _consts[103]))
	if bB < bC {
		goto F
	}
	Fn8601(m, t)
	a = m.M
e:
	p = *(*int32)(unsafe.Add(a, uint32(h)+28))
	if p == 0 {
		goto b
	}
	bD = 0
	bE = *(*int32)(unsafe.Add(a, _consts[103]))
	if bD < bE {
		goto G
	}
	Fn8601(m, p)
	a = m.M
H:
	aK = aB + -1
	if aK != 0 {
		h = h + 36
		aB = aK
		goto C
	}
B:
	if o != 0 {
		Fn12726(m, j)
		a = m.M
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = bx
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = by
	ce = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = cg
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	aL = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aL {
		goto a
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aM
	if aM == 0 {
		goto i
	}
	goto a
q:
	*(*int64)(unsafe.Add(a, uint32(l0))) = -4294967296
	goto a
I:
	bP = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bS
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+190)))
	*(*uint8)(unsafe.Add(a, uint32(b)+122)) = uint8(a8)
	a9 = int32(*(*uint16)(unsafe.Add(a, uint32(b)+188)))
	*(*uint16)(unsafe.Add(a, uint32(b)+120)) = uint16(a9)
	d = Fn12723(m, 144)
	a = m.M
	if d == 0 {
		goto p
	}
	bT = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(d))) = bW
	*(*uint8)(unsafe.Add(a, uint32(d)+32)) = uint8(x)
	ba = int32(*(*uint16)(unsafe.Add(a, uint32(b)+120)))
	*(*uint16)(unsafe.Add(a, uint32(d)+33)) = uint16(ba)
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(b)+122)))
	*(*uint8)(unsafe.Add(a, uint32(d)+35)) = uint8(bb)
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 4
	bX = *(*int64)(unsafe.Add(a, uint32(b)+100))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bX
	aP = *(*int64)(unsafe.Add(a, uint32(b)+92))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+84))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aQ
	bc = *(*int32)(unsafe.Add(a, uint32(b)+140))
	ae = b + 132
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = bc
	B = base.I32_wrap_i64(aQ)
	af = *(*int32)(unsafe.Add(a, uint32(B)+8))
	ag = *(*int32)(unsafe.Add(a, uint32(b)+124))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = b + 239
	ah = base.I32_wrap_i64(aP)
	if uint32(ah) < uint32(af) {
		goto J
	}
	ai = af
K:
	if uint32(ai) <= uint32(ag) {
		i = B
		goto f
	}
	aj = b + 233
	C = B
	q = ag
	ak = d
	n = 1
j:
	bd = *(*int32)(unsafe.Add(a, uint32(C)+12))
	D = *(*int32)(unsafe.Add(a, uint32(bd+q<<2)))
	al = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < al {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = al + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = q + 1
	Fn9514(m, b+200, b+188, D)
	a = m.M
	E = int32(*(*uint8)(unsafe.Add(a, uint32(b)+232)))
	if E != 254 {
		goto M
	}
	am = *(*int32)(unsafe.Add(a, uint32(b)+124))
	an = *(*int32)(unsafe.Add(a, uint32(b)+128))
	F = *(*int32)(unsafe.Add(a, uint32(b)+120))
	ao = *(*int32)(unsafe.Add(a, uint32(F)+8))
	if uint32(an) < uint32(ao) {
		goto N
	}
	ap = ao
O:
	if uint32(am) < uint32(ap) {
		C = F
		q = am
		goto j
	}
	i = F
f:
	az = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < az {
		goto k
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aA
	if aA != 0 {
		goto k
	}
	Fn2144(m, i)
	a = m.M
k:
	bu = *(*int32)(unsafe.Add(a, uint32(b)+108))
	bv = *(*int32)(unsafe.Add(a, uint32(b)+112))
	bw = *(*int32)(unsafe.Add(a, uint32(b)+116))
	o = bu
	j = bv
	k = bw
	goto c
s:
	V = u
	goto t
w:
	bL = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bO
	a5 = int32(*(*uint16)(unsafe.Add(a, uint32(b)+233)))
	*(*uint16)(unsafe.Add(a, uint32(b)+188)) = uint16(a5)
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+235)))
	*(*uint8)(unsafe.Add(a, uint32(b)+190)) = uint8(a6)
	if x != 255 {
		goto I
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	l = a7
	goto h
x:
	ab = Z
	goto y
z:
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ad
	if ad != 0 {
		o = 0
		j = z
		k = A
		goto c
	}
	Fn2144(m, l)
	a = m.M
	o = 0
	j = z
	k = A
	goto c
J:
	ai = ah
	goto K
P:
	bt = *(*int32)(unsafe.Add(a, uint32(b)+120))
	i = bt
	goto f
M:
	bY = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = b1
	be = int32(*(*uint16)(unsafe.Add(a, uint32(aj))))
	*(*uint16)(unsafe.Add(a, uint32(b)+148)) = uint16(be)
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(aj)+2)))
	*(*uint8)(unsafe.Add(a, uint32(b)+150)) = uint8(bf)
	if E == 255 {
		goto P
	}
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = b5
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(b)+150)))
	*(*uint8)(unsafe.Add(a, uint32(b)+190)) = uint8(bg)
	bh = int32(*(*uint16)(unsafe.Add(a, uint32(b)+148)))
	*(*uint16)(unsafe.Add(a, uint32(b)+188)) = uint16(bh)
	bi = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if n != bi {
		K = ak
		goto l
	}
	r = b + 108
	aq = 1
	bj = m.G0
	f = bj - 16
	m.G0 = f
	G = aq + n
	if uint32(aq) <= uint32(G) {
		goto Q
	}
	ar = 0
	Fn8633(m, ar, ar)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
N:
	ap = an
	goto O
l:
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+200))
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+208))
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+216))
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+224))
	g = K + n*36
	*(*uint8)(unsafe.Add(a, uint32(g)+32)) = uint8(E)
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = b9
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = b8
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = b7
	*(*int64)(unsafe.Add(a, uint32(g))) = b6
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(b)+190)))
	*(*uint8)(unsafe.Add(a, uint32(g)+35)) = uint8(bq)
	br = int32(*(*uint16)(unsafe.Add(a, uint32(b)+188)))
	*(*uint16)(unsafe.Add(a, uint32(g)+33)) = uint16(br)
	au = n + 1
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = au
	bs = *(*int32)(unsafe.Add(a, uint32(b)+140))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = bs
	L = *(*int32)(unsafe.Add(a, uint32(b)+120))
	av = *(*int32)(unsafe.Add(a, uint32(L)+8))
	aw = *(*int32)(unsafe.Add(a, uint32(b)+128))
	ax = *(*int32)(unsafe.Add(a, uint32(b)+124))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = b + 239
	if uint32(aw) < uint32(av) {
		goto R
	}
	ay = av
S:
	if uint32(ax) < uint32(ay) {
		C = L
		q = ax
		ak = K
		n = au
		goto j
	}
	i = L
	goto f
T:
	bp = *(*int32)(unsafe.Add(a, uint32(b)+112))
	K = bp
	goto l
Q:
	H = 4
	as = *(*int32)(unsafe.Add(a, uint32(r)))
	bk = *(*int32)(unsafe.Add(a, uint32(r)+4))
	at = as << 1
	if uint32(G) < uint32(at) {
		goto U
	}
	I = G
V:
	if uint32(I) < uint32(H) {
		goto W
	}
	J = I
X:
	Fn8635(m, f+H, as, bk, J, 4, 36)
	a = m.M
	bl = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if bl != 1 {
		goto Y
	}
	bm = *(*int32)(unsafe.Add(a, uint32(f)+8))
	bn = *(*int32)(unsafe.Add(a, uint32(f)+12))
	Fn8633(m, bm, bn)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
U:
	I = at
	goto V
W:
	J = H
	goto X
Y:
	bo = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(r))) = J
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = bo
	m.G0 = f + 16
	goto T
R:
	ay = aw
	goto S
i:
	Fn2144(m, c)
	a = m.M
	goto a
A:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	aN = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aN {
		goto a
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aO
	if aO != 0 {
		goto a
	}
	goto i
D:
	aC = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aC {
		goto d
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aD
	if aD != 0 {
		goto d
	}
	Fn2144(m, s)
	a = m.M
	goto d
F:
	aG = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aG {
		goto e
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aH
	if aH != 0 {
		goto e
	}
	Fn2144(m, t)
	a = m.M
	goto e
b:
	goto H
G:
	aI = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aI {
		goto b
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aJ
	if aJ != 0 {
		goto b
	}
	Fn2144(m, p)
	a = m.M
	goto b
}
func Fn9527(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) {
	a := m.M
	var aU, b, i, Z, aa, ab, H, aV, ac, ad, j, x, aW, q, I, y int32
	var ae, aX, o, J, af, ag, aY, ah, ai, K, L, aZ, a0, a1, a2, a3 int32
	var a4, z, A, B, N, aj, ak, t, a5, O, a6, a7, a8, al, am, P int32
	var C, a9, Q, ba, bb, bc, an, ao, bd, be, bf, bg, R, ap, k, D int32
	var aq, ar, u, bh, bi, bj, bk, S, T, as, bl, at, bm, au, bn, bo int32
	var d, bp, e, bq, av, br, bs, bt, aw, ax, bu, bv, U, bw, V, ay int32
	var v, az, aA, bx, by, bz, bA, bB, bC, bD, bE, bF, aB, bG, p, aC int32
	var bH, c, bI, bJ, E, w, aD, F, aE, bK, bL, f, bM, bN, r, W int32
	var aF, bO, bP, bQ, aG, aH, bR, s, X, aI, bS, bT, bU, aJ, aK, bV int32
	var g, bW, bX, h, bY, bZ, b0, l, b1, b2, n, b3, G, b4, aL int32
	var aM, aN, b5, aO, aP, b6, Y, aQ, b7, b8, b9, ca, cb, cc, cd, ce int64
	var aR, cf, cg, ch, ci, cj, ck, cl, cm, cn, aS, aT, co int64
	_, _ = a6, ba
	aU = m.G0
	b = aU - 208
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	i = *(*int32)(unsafe.Add(a, uint32(l5+4)))
	Z = 3
	aa = i + (l6+-1)&Z*Z
	if uint32(aa) < uint32(i) {
		goto c
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l5+12)))
	H = ab + aa
	if uint32(H) < uint32(ab) {
		goto c
	}
	aV = *(*int32)(unsafe.Add(a, uint32(l5)))
	if l6 == 2 {
		j = H
		goto o
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l5+20)))
	ad = ac + H
	if uint32(ad) < uint32(ac) {
		goto c
	}
	j = ad
o:
	if j <= -1 {
		goto p
	}
	x = Fn12723(m, j)
	a = m.M
	if x != 0 {
		goto q
	}
	Fn8571(m, 1, j)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
r:
	G = Fn12723(m, 12)
	a = m.M
	if G == 0 {
		goto s
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = b4
	co = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(G))) = co
	aL = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+28)) = uint8(aL)
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 19764056
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = G
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(aL)
	m.G0 = b + 208
	return
p:
	Fn8594(m, 19759052, 35, 19624024)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	I = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = j
	if uint32(i) <= uint32(j) {
		goto t
	}
	y = b + 96
	ae = 1
	aX = m.G0
	o = aX - 16
	m.G0 = o
	J = i + 0
	if uint32(i) <= uint32(J) {
		goto u
	}
	af = 0
	Fn8633(m, af, af)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	aW = m.G0
	q = aW - 16
	m.G0 = q
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = 53
	*(*int32)(unsafe.Add(a, uint32(q))) = 19778660
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(q)
	Fn8594(m, 16780778, q+8, 19778716)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aj = N + i
	ak = j - aj
	if uint32(ak) <= 2 {
		goto f
	}
	t = *(*int32)(unsafe.Add(a, uint32(l5+12)))
	a5 = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	O = B + aj
	a6 = 0
	a7 = int32(*(*uint8)(unsafe.Add(a, _consts[118])))
	*(*uint8)(unsafe.Add(a, uint32(O)+2)) = uint8(a7)
	a8 = int32(*(*uint16)(unsafe.Add(a, _consts[119])))
	*(*uint16)(unsafe.Add(a, uint32(O))) = uint16(a8)
	al = ak + -3
	if uint32(al) < uint32(t) {
		goto g
	}
	am = O + 3
	if t == 0 {
		goto v
	}
	base.MemoryCopy(m, am, a5, t)
v:
	P = al - t
	if l6 == 2 {
		ao = P
		goto w
	}
	if uint32(P) < 3 {
		goto f
	}
	C = *(*int32)(unsafe.Add(a, uint32(l5+20)))
	a9 = *(*int32)(unsafe.Add(a, uint32(l5)+16))
	Q = am + t
	ba = 0
	bb = int32(*(*uint8)(unsafe.Add(a, _consts[118])))
	*(*uint8)(unsafe.Add(a, uint32(Q)+2)) = uint8(bb)
	bc = int32(*(*uint16)(unsafe.Add(a, _consts[119])))
	*(*uint16)(unsafe.Add(a, uint32(Q))) = uint16(bc)
	an = P + -3
	if uint32(an) < uint32(C) {
		goto g
	}
	if C == 0 {
		goto x
	}
	base.MemoryCopy(m, Q+3, a9, C)
x:
	ao = an - C
w:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = B
	bd = *(*int32)(unsafe.Add(a, uint32(b)+96))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bd
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = j - ao
	aM = 32
	aN = base.I64_extend_i32_u(int32(4631)) << (uint(aM) % 64)
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aN | base.I64_extend_i32_u(b+168)
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = base.I64_extend_i32_u(int32(4606))<<(uint(aM)%64) | base.I64_extend_i32_u(b)
	Fn8591(m, b+136, 17040565, b+96)
	a = m.M
	be = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if be != 0 {
		bf = *(*int32)(unsafe.Add(a, uint32(b)+172))
		Fn12726(m, bf)
		a = m.M
	}
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = b5
	bg = *(*int32)(unsafe.Add(a, uint32(b)+144))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bg
	if uint32(l4) < uint32(l6) {
		goto y
	}
	R = l6
z:
	if uint32(R) < uint32(l8) {
		goto A
	}
	ap = l8
B:
	aO = 32
	aP = base.I64_extend_i32_u(int32(4732)) << (uint(aO) % 64)
	k = b + 104
	D = 0
C:
	aq = 3
	ar = D << (uint(aq) % 32)
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l3 + ar
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l5 + ar
	u = l7 + D<<5
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(u)+28)))
	if bh == aq {
		goto D
	}
	bi = Fn8991(m, u)
	a = m.M
	S = bi
E:
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	as = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < as {
		at = T
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = as + 1
	bl = *(*int32)(unsafe.Add(a, uint32(S)))
	at = bl
F:
	Fn8565(m, b+48, at)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 19766200
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = b + 168
	bm = Fn8814(m, b+48, b+96)
	a = m.M
	if bm != 0 {
		goto G
	}
	au = D + 1
	bn = *(*int32)(unsafe.Add(a, uint32(b)+176))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bn
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = b6
H:
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(b)+76)))
	if bo == 3 {
		goto I
	}
	d = b + 48
	bp = m.G0
	e = bp - 16
	m.G0 = e
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	av = 1
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(av)
	if bq != av {
		goto h
	}
	br = 0
	bs = *(*int32)(unsafe.Add(a, _consts[103]))
	*(*int32)(unsafe.Add(a, _consts[103])) = br
	bt = Fn4272(m)
	a = m.M
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	ax = 1
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(ax)
	*(*uint8)(unsafe.Add(a, uint32(e)+8)) = uint8(aw)
	if aw == ax {
		goto J
	}
	Fn4273(m, bt)
	a = m.M
	bu = 0
	*(*int32)(unsafe.Add(a, _consts[103])) = bs
	bv = int32(*(*uint8)(unsafe.Add(a, _consts[104])))
	if bv == bu {
		goto h
	}
	Fn8563(m)
	a = m.M
h:
	Y = *(*int64)(unsafe.Add(a, uint32(d)+8))
	if Y == 0 {
		goto K
	}
	*(*int64)(unsafe.Add(a, uint32(e))) = Y
	U = *(*int32)(unsafe.Add(a, _consts[120]))
	if 2 < uint32(U) {
		goto L
	}
	bw = Fn11390(m, U)
	a = m.M
	v = bw
M:
	az = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(v))) = az + -1
	aQ = *(*int64)(unsafe.Add(a, uint32(v)+8))
	if az != 1 {
		goto N
	}
	Fn11391(m, v)
	a = m.M
N:
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = aQ
	if Y == aQ {
		goto O
	}
K:
	aA = 0
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(aA)
	bx = *(*int32)(unsafe.Add(a, _consts[103]))
	*(*int32)(unsafe.Add(a, _consts[103])) = aA
	by = Fn4272(m)
	a = m.M
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(d)+28)))
	if bz == 3 {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = d
	Fn11404(m, b+76, e+8)
	a = m.M
P:
	Fn4273(m, by)
	a = m.M
	bA = 0
	*(*int32)(unsafe.Add(a, _consts[103])) = bx
	bB = int32(*(*uint8)(unsafe.Add(a, _consts[104])))
	if bB == bA {
		goto Q
	}
	Fn8563(m)
	a = m.M
Q:
	bC = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if bC != 1 {
		goto i
	}
	bD = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if bD != 0 {
		goto i
	}
	m.G0 = e + 16
	aB = b + 72
R:
	bG = *(*int32)(unsafe.Add(a, uint32(aB)))
	p = *(*int32)(unsafe.Add(a, uint32(bG+28)))
	if p == 0 {
		goto j
	}
	aC = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aC {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = aC + 1
j:
	if p == 0 {
		goto S
	}
	bH = m.G0
	c = bH - 32
	m.G0 = c
	bI = *(*int32)(unsafe.Add(a, uint32(p)+4))
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(bI)+87)))
	if bJ&64 != 0 {
		goto T
	}
	E = *(*int32)(unsafe.Add(a, _consts[121]))
	w = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741824 <= w {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = w + 1
	if w == 1073741823 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = w
	if w != 0 {
		goto e
	}
	Fn2144(m, E)
	a = m.M
e:
	aD = *(*int32)(unsafe.Add(a, _consts[86]))
	if 1073741823 < aD {
		goto U
	}
	*(*int32)(unsafe.Add(a, _consts[86])) = aD + 1
U:
	F = Fn12722(m, 8)
	a = m.M
	if F == 0 {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = 20198636
	*(*int32)(unsafe.Add(a, uint32(F))) = p
	aE = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+28)) = uint8(aE)
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 19764944
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = F
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(aE)
W:
	b7 = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(k))) = ca
	m.G0 = c + 32
	cb = *(*int64)(unsafe.Add(a, uint32(k)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(k)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(k)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ce
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = base.I64_extend_i32_u(int32(4658))<<(uint(aO)%64) | base.I64_extend_i32_u(b+136)
	bK = Fn8682(m, b+80, 19766200, 16777496, b+168)
	a = m.M
	if bK == 0 {
		goto X
	}
	bL = m.G0
	f = bL - 32
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 43
	*(*int32)(unsafe.Add(a, uint32(f))) = 20105300
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 19765504
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = b + 207
	aR = 32
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = base.I64_extend_i32_u(int32(4626))<<(uint(aR)%64) | base.I64_extend_i32_u(f+8)
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = base.I64_extend_i32_u(int32(4606))<<(uint(aR)%64) | base.I64_extend_i32_u(f)
	Fn8594(m, 16780435, f+16, 19765520)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	if i == 0 {
		B = z
		N = A
		goto d
	}
	base.MemoryCopy(m, z+A, aV, i)
	B = z
	N = A
	goto d
t:
	if i == 0 {
		B = x
		N = I
		goto d
	}
	z = x
	A = I
	goto k
Y:
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+100))
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	z = a3
	A = a4
	goto k
u:
	ag = *(*int32)(unsafe.Add(a, uint32(y)))
	aY = *(*int32)(unsafe.Add(a, uint32(y)+4))
	ah = 8
	ai = ag << 1
	if uint32(J) < uint32(ai) {
		goto Z
	}
	K = J
aa:
	if uint32(K) < uint32(ah) {
		goto ab
	}
	L = K
ac:
	Fn11412(m, o+4, ag, aY, L, ae, ae)
	a = m.M
	aZ = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if aZ != 1 {
		goto ad
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(o)+8))
	a1 = *(*int32)(unsafe.Add(a, uint32(o)+12))
	Fn8633(m, a0, a1)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	K = ai
	goto aa
ab:
	L = ah
	goto ac
ad:
	a2 = *(*int32)(unsafe.Add(a, uint32(o)+8))
	*(*int32)(unsafe.Add(a, uint32(y))) = L
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = a2
	m.G0 = o + 16
	goto Y
f:
	b2 = m.G0
	n = b2 - 32
	m.G0 = n
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = 19
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = 19778828
	b3 = 1
	*(*uint16)(unsafe.Add(a, uint32(n)+28)) = uint16(b3)
	*(*int32)(unsafe.Add(a, uint32(n)+24)) = 19778644
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = n + 12
	Fn11145(m, n+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	b0 = m.G0
	l = b0 - 32
	m.G0 = l
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = 19
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = 19778828
	b1 = 1
	*(*uint16)(unsafe.Add(a, uint32(l)+28)) = uint16(b1)
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = 19778644
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = l + 12
	Fn11145(m, l+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
y:
	R = l4
	goto z
A:
	ap = R
	goto B
l:
	Fn8672(m, 19779544, 40, 19764356)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
D:
	bj = *(*int32)(unsafe.Add(a, uint32(u)+16))
	if bj != 1 {
		goto l
	}
	bk = *(*int32)(unsafe.Add(a, uint32(u)+20))
	if bk != 0 {
		goto l
	}
	S = u + 24
	goto E
a:
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aN | base.I64_extend_i32_u(b+32)
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aP | base.I64_extend_i32_u(b+28)
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aP | base.I64_extend_i32_u(b+24)
	bW = Fn8682(m, b+8, 19766200, 16780392, b+96)
	a = m.M
	if bW == 0 {
		goto ae
	}
	bX = m.G0
	h = bX - 32
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = 43
	*(*int32)(unsafe.Add(a, uint32(h))) = 20105300
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = 19765504
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = b + 207
	aT = 32
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = base.I64_extend_i32_u(int32(4626))<<(uint(aT)%64) | base.I64_extend_i32_u(h+8)
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = base.I64_extend_i32_u(int32(4606))<<(uint(aT)%64) | base.I64_extend_i32_u(h)
	Fn8594(m, 16780435, h+16, 19765540)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	Fn8594(m, 19779544, 81, 19764356)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
G:
	bV = m.G0
	g = bV - 32
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(g))) = 20089860
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = 19765504
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = b + 207
	aS = 32
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = base.I64_extend_i32_u(int32(4626))<<(uint(aS)%64) | base.I64_extend_i32_u(g+8)
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = base.I64_extend_i32_u(int32(4606))<<(uint(aS)%64) | base.I64_extend_i32_u(g)
	Fn8594(m, 16780435, g+16, 20089916)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
I:
	bE = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if bE != 1 {
		goto m
	}
	bF = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if bF != 0 {
		goto m
	}
	aB = b + 72
	goto R
i:
	Fn8672(m, 19779544, 40, 19764436)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
O:
	Fn11405(m, e, e+8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	base.Wasm_trap_unreachable()
	for {
	}
J:
	Fn10203(m, e+8, 17063712, 20103702, 20103736)
	a = m.M
	goto n
L:
	V = U + -8
	ay = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(V))) = ay + 1
	if ay <= -1 {
		goto n
	}
	v = V
	goto M
X:
	cg = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = cj
	bR = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if bR == 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+72))
	X = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if X == 0 {
		goto af
	}
	aI = *(*int32)(unsafe.Add(a, uint32(s)))
	if aI == 0 {
		goto ag
	}
	m.T0[aI].(func(*base.Module, int32))(m, X)
	a = m.M
ag:
	bS = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if bS != 0 {
		Fn12726(m, X)
		a = m.M
	}
b:
	ck = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cn
	goto H
S:
	cf = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cf
	bM = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bM
	bN = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if bN == 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+72))
	W = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if W == 0 {
		goto ah
	}
	aF = *(*int32)(unsafe.Add(a, uint32(r)))
	if aF == 0 {
		goto ai
	}
	m.T0[aF].(func(*base.Module, int32))(m, W)
	a = m.M
ai:
	bO = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if bO == 0 {
		goto a
	}
	Fn12726(m, W)
	a = m.M
	goto a
V:
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
T:
	Fn8565(m, c, p)
	a = m.M
	goto W
ah:
	bP = 0
	bQ = *(*int32)(unsafe.Add(a, _consts[103]))
	if !(bP < bQ) {
		Fn8601(m, r)
		a = m.M
		goto a
	}
	aG = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aG {
		goto a
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aH
	if aH != 0 {
		goto a
	}
	Fn2144(m, r)
	a = m.M
	goto a
af:
	bT = 0
	bU = *(*int32)(unsafe.Add(a, _consts[103]))
	if !(bT < bU) {
		Fn8601(m, s)
		a = m.M
		goto b
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aJ {
		goto b
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aK
	if aK != 0 {
		goto b
	}
	Fn2144(m, s)
	a = m.M
	goto b
ae:
	bY = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if bY != 0 {
		bZ = *(*int32)(unsafe.Add(a, uint32(b)+36))
		Fn12726(m, bZ)
		a = m.M
	}
	if au == ap {
		goto r
	}
	D = au
	goto C
s:
	Fn11121(m, 12, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn10210(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var a6, a7, b, a8, x, Q, h, R, a9, d, o, y, S, z, A, T int32
	var U, V, W, ba, p, X, Y, bb, Z, aa, ab, bc, bd, ac, ad, ae int32
	var af, ag, q, i, be, bf, bg, B, ah, j, ai, bh, e, r, C, aj int32
	var D, E, ak, al, am, an, bi, s, ao, ap, bj, aq, ar, as, bk, bl int32
	var k, at, f, t, F, au, G, H, av, aw, ax, ay, bm, u, az, aA int32
	var bn, aB, I, bo, bp, l, aC, g, v, J, aD, K, L, aE, aF, aG int32
	var aH, bq, w, aI, aJ, br, aK, N, bs, bt, n, aL, aM, c, O, aN int32
	var bu, aO, bv, aP, bw, bx, aQ, by, bz, aR, P, aS, aT, bA, bB int32
	var bC, bD, bE, aU, bF, aV, aW, bG, bH, bI, bJ, aX, bK, aY, aZ, bL int64
	var bM, bN, bO, a0, bP, a1, a2, bQ, bR, bS, bT, a3, bU, a4, a5, bV int64
	var bW, bX int64
	a6 = 0
	a7 = m.G0
	b = a7 - 176
	m.G0 = b
	a8 = *(*int32)(unsafe.Add(a, _consts[103]))
	if a8 <= a6 {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	Q = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < Q {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = Q + 1
c:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = x
	bC = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bC
	Fn10220(m, b+16, l0, b+4)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if h == 0 {
		goto d
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+16))
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = a9
	bD = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bD
	Fn10221(m, b+56)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(h)))
	o = *(*int32)(unsafe.Add(a, uint32(h)+4))
	y = R & o
	bE = *(*int64)(unsafe.Add(a, uint32(d+y)))
	aU = bE & -9187201950435737472
	if aU != 0 {
		T = y
		aW = aU
		goto e
	}
	S = y
	z = 8
f:
	A = (S + z) & o
	bF = *(*int64)(unsafe.Add(a, uint32(d+A)))
	aV = bF & -9187201950435737472
	if aV == 0 {
		S = A
		z = z + 8
		goto f
	}
	T = A
	aW = aV
e:
	U = (int32(uint32(base.I32_wrap_i64(base.I64_ctz(aW)))>>3) + T) & o
	V = int32(*(*int8)(unsafe.Add(a, uint32(d+U))))
	if V < 0 {
		p = U
		X = V
		goto g
	}
	bG = *(*int64)(unsafe.Add(a, uint32(d)))
	W = int32(uint32(base.I32_wrap_i64(base.I64_ctz(bG&-9187201950435737472))) >> 3)
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(d+W))))
	p = W
	X = ba
g:
	Y = int32(uint32(R) >> 25)
	*(*uint8)(unsafe.Add(a, uint32(d+p))) = uint8(Y)
	bb = *(*int32)(unsafe.Add(a, uint32(h)+8))
	Z = 1
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = bb - X&Z
	*(*uint8)(unsafe.Add(a, uint32(d+(p+-8)&o+8))) = uint8(Y)
	aa = 136
	ab = d + (0-p)*aa
	base.MemoryCopy(m, ab+-136, b+40, aa)
	bc = *(*int32)(unsafe.Add(a, uint32(h)+12))
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = bc + Z
	ac = ab
h:
	ad = ac + -120
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if ae == 0 {
		c = ad
		goto i
	}
	af = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ag = b + 24
	q = ad
	i = af
j:
	be = *(*int32)(unsafe.Add(a, uint32(i)))
	switch be {
	default:
	case 1:
		goto k
	case 2:
		goto l
	}
	bf = 0
	bg = *(*int32)(unsafe.Add(a, _consts[103]))
	if bg <= bf {
		goto m
	}
	B = *(*int32)(unsafe.Add(a, uint32(i)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ah {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = ah + 1
n:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = B
	bH = *(*int64)(unsafe.Add(a, uint32(i)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bH
	Fn10220(m, b+16, q, b+4)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if j == 0 {
		goto o
	}
	ai = *(*int32)(unsafe.Add(a, uint32(b)+16))
	bh = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bh
	bI = *(*int64)(unsafe.Add(a, uint32(ag)))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bI
	Fn10221(m, b+56)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(j)))
	r = *(*int32)(unsafe.Add(a, uint32(j)+4))
	C = ai & r
	bJ = *(*int64)(unsafe.Add(a, uint32(e+C)))
	aX = bJ & -9187201950435737472
	if aX != 0 {
		ak = C
		aZ = aX
		goto p
	}
	aj = C
	D = 8
q:
	E = (aj + D) & r
	bK = *(*int64)(unsafe.Add(a, uint32(e+E)))
	aY = bK & -9187201950435737472
	if aY == 0 {
		aj = E
		D = D + 8
		goto q
	}
	ak = E
	aZ = aY
p:
	al = (int32(uint32(base.I32_wrap_i64(base.I64_ctz(aZ)))>>3) + ak) & r
	am = int32(*(*int8)(unsafe.Add(a, uint32(e+al))))
	if am < 0 {
		s = al
		ao = am
		goto r
	}
	bL = *(*int64)(unsafe.Add(a, uint32(e)))
	an = int32(uint32(base.I32_wrap_i64(base.I64_ctz(bL&-9187201950435737472))) >> 3)
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(e+an))))
	s = an
	ao = bi
r:
	ap = int32(uint32(ai) >> 25)
	*(*uint8)(unsafe.Add(a, uint32(e+s))) = uint8(ap)
	bj = *(*int32)(unsafe.Add(a, uint32(j)+8))
	aq = 1
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = bj - ao&aq
	*(*uint8)(unsafe.Add(a, uint32(e+(s+-8)&r+8))) = uint8(ap)
	ar = 136
	as = e + (0-s)*ar
	base.MemoryCopy(m, as+-136, b+40, ar)
	bk = *(*int32)(unsafe.Add(a, uint32(j)+12))
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = bk + aq
	n = as
a:
	aL = n + -120
	aM = i + 16
	if aM != af+ae<<4 {
		q = aL
		i = aM
		goto j
	}
	c = aL
i:
	O = *(*int32)(unsafe.Add(a, uint32(c)+112))
	if uint32(O) < 2 {
		goto s
	}
	aN = *(*int32)(unsafe.Add(a, uint32(c)+100))
	if aN != O {
		aO = aN
		goto t
	}
	Fn10219(m, c+96)
	a = m.M
	bu = *(*int32)(unsafe.Add(a, uint32(c)+100))
	aO = bu
t:
	bv = *(*int32)(unsafe.Add(a, uint32(c)+104))
	aP = bv + aO*12
	bw = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int32)(unsafe.Add(a, uint32(aP)+8)) = bw
	bW = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(aP))) = bW
	bx = *(*int32)(unsafe.Add(a, uint32(c)+100))
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = bx + 1
u:
	m.G0 = b + 176
	return
b:
	Fn8594(m, 19765812, 145, 19619776)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bd = *(*int32)(unsafe.Add(a, uint32(b)+16))
	ac = bd
	goto h
m:
	Fn8594(m, 19765812, 145, 19619776)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	bR = int64(*(*uint32)(unsafe.Add(a, uint32(i)+4)))
	Fn10222(m, b+40, q+48, 0-bR)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if l == 0 {
		goto v
	}
	bS = *(*int64)(unsafe.Add(a, uint32(b)+48))
	aC = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Fn10221(m, b+40)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(l)))
	v = *(*int32)(unsafe.Add(a, uint32(l)+4))
	J = aC & v
	bT = *(*int64)(unsafe.Add(a, uint32(g+J)))
	a3 = bT & -9187201950435737472
	if a3 != 0 {
		aE = J
		a5 = a3
		goto w
	}
	aD = J
	K = 8
x:
	L = (aD + K) & v
	bU = *(*int64)(unsafe.Add(a, uint32(g+L)))
	a4 = bU & -9187201950435737472
	if a4 == 0 {
		aD = L
		K = K + 8
		goto x
	}
	aE = L
	a5 = a4
w:
	aF = (int32(uint32(base.I32_wrap_i64(base.I64_ctz(a5)))>>3) + aE) & v
	aG = int32(*(*int8)(unsafe.Add(a, uint32(g+aF))))
	if aG < 0 {
		w = aF
		aI = aG
		goto y
	}
	bV = *(*int64)(unsafe.Add(a, uint32(g)))
	aH = int32(uint32(base.I32_wrap_i64(base.I64_ctz(bV&-9187201950435737472))) >> 3)
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(g+aH))))
	w = aH
	aI = bq
y:
	aJ = int32(uint32(aC) >> 25)
	*(*uint8)(unsafe.Add(a, uint32(g+w))) = uint8(aJ)
	*(*uint8)(unsafe.Add(a, uint32(g+(w+-8)&v+8))) = uint8(aJ)
	br = *(*int32)(unsafe.Add(a, uint32(l)+8))
	aK = 1
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = br - aI&aK
	N = g - w<<7
	*(*int64)(unsafe.Add(a, uint32(N+-128))) = bS
	base.MemoryCopy(m, N+-120, b+40, int32(120))
	bs = *(*int32)(unsafe.Add(a, uint32(l)+12))
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = bs + aK
	n = N
	goto a
k:
	bM = int64(*(*uint32)(unsafe.Add(a, uint32(i)+4)))
	Fn10222(m, b+40, q+48, bM)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if k == 0 {
		goto z
	}
	bN = *(*int64)(unsafe.Add(a, uint32(b)+48))
	at = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Fn10221(m, b+40)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(k)))
	t = *(*int32)(unsafe.Add(a, uint32(k)+4))
	F = at & t
	bO = *(*int64)(unsafe.Add(a, uint32(f+F)))
	a0 = bO & -9187201950435737472
	if a0 != 0 {
		av = F
		a2 = a0
		goto A
	}
	au = F
	G = 8
B:
	H = (au + G) & t
	bP = *(*int64)(unsafe.Add(a, uint32(f+H)))
	a1 = bP & -9187201950435737472
	if a1 == 0 {
		au = H
		G = G + 8
		goto B
	}
	av = H
	a2 = a1
A:
	aw = (int32(uint32(base.I32_wrap_i64(base.I64_ctz(a2)))>>3) + av) & t
	ax = int32(*(*int8)(unsafe.Add(a, uint32(f+aw))))
	if ax < 0 {
		u = aw
		az = ax
		goto C
	}
	bQ = *(*int64)(unsafe.Add(a, uint32(f)))
	ay = int32(uint32(base.I32_wrap_i64(base.I64_ctz(bQ&-9187201950435737472))) >> 3)
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(f+ay))))
	u = ay
	az = bm
C:
	aA = int32(uint32(at) >> 25)
	*(*uint8)(unsafe.Add(a, uint32(f+u))) = uint8(aA)
	*(*uint8)(unsafe.Add(a, uint32(f+(u+-8)&t+8))) = uint8(aA)
	bn = *(*int32)(unsafe.Add(a, uint32(k)+8))
	aB = 1
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = bn - az&aB
	I = f - u<<7
	*(*int64)(unsafe.Add(a, uint32(I+-128))) = bN
	base.MemoryCopy(m, I+-120, b+40, int32(120))
	bo = *(*int32)(unsafe.Add(a, uint32(k)+12))
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = bo + aB
	n = I
	goto a
o:
	bl = *(*int32)(unsafe.Add(a, uint32(b)+16))
	n = bl
	goto a
z:
	bp = *(*int32)(unsafe.Add(a, uint32(b)+40))
	n = bp
	goto a
v:
	bt = *(*int32)(unsafe.Add(a, uint32(b)+40))
	n = bt
	goto a
s:
	aQ = c + 100
	if O == 1 {
		goto D
	}
	aR = aQ
	P = c + 112
	aS = 0
E:
	aT = aR + aS*12
	bA = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int32)(unsafe.Add(a, uint32(aT)+8)) = bA
	bX = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(aT))) = bX
	bB = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(P))) = bB + 1
	goto u
D:
	Fn10219(m, c+96)
	a = m.M
	by = *(*int32)(unsafe.Add(a, uint32(c)+100))
	bz = *(*int32)(unsafe.Add(a, uint32(c)+104))
	aR = bz
	P = aQ
	aS = by
	goto E
}
func Fn10305(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var bf, b, af, z, A, ag, bg, ah, S, bh, bi, bj, T, F, bk, l int32
	var U, n, bl, G, V, f, ai, aj, bm, H, W, bn, bo, I, bp, ak int32
	var B, g, X, bq, o, Y, br, bs, bt, al, am, r, bu, an, ao, bv int32
	var ap, bw, aq, ar, bx, as, at, au, by, C, av, aw, ax, J, K, D int32
	var bz, bA, ay, E, bB, bC, bD, bE, s, az, aA, bF, bG, bH, bI, aB int32
	var L, aC, bJ, aD, d, bK, t, N, aE, p, aF, aG, e, bL, c, bM int32
	var bN, O, bO, aH, aI, Z, bP, aa, aJ, bQ, aK, aL, aM, aN, aO, ab int32
	var aP, aQ, aR, aS, aT, aU, u, bR, v, aV, P, bS, bT, bU, Q, aW int32
	var aX, aY, bV, j, w, aZ, bW, bX, bY, bZ, a0, b0, x, a1, b1, a2 int32
	var a3, a4, a5, b2, b3, y, ac, b4, q, b5, R, ad, h, a6, a7, a8 int32
	var a9, b6, b7, b8, ba, bb, b9, i, ca, k int32
	var cb, cc, bc float64
	var cd, ce, cf, cg, ch, ci, cj, ck, cl, cm, cn, co, ae, cp, cq, cr int64
	var cs, ct, cu, cv, cw, cx, cy, cz, cA, cB, cC, cD, cE, cF, cG, cH int64
	var cI, cJ, cK, bd, be int64
	_ = bx
	bf = m.G0
	b = bf - 176
	m.G0 = b
	af = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	z = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < A {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = A + 1
	if A == 1073741823 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = A
	if A != 0 {
		goto c
	}
	Fn2144(m, z)
	a = m.M
c:
	if z != af {
		goto x
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741824 <= ag {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = ag + 1
y:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l2
a:
	m.G0 = b + 176
	return
z:
	Fn11121(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
A:
	Fn8571(m, 1, q)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
B:
	ca = m.G0
	k = ca - 32
	m.G0 = k
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = aJ
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = aa
	be = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = be | base.I64_extend_i32_u(k+8)
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = be | base.I64_extend_i32_u(k+12)
	Fn8594(m, 16778292, k+16, 19575972)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
C:
	cH = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cK
	b9 = m.G0
	i = b9 - 32
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = 43
	*(*int32)(unsafe.Add(a, uint32(i))) = 20105300
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = 19575860
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = b + 96
	bd = 32
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = base.I64_extend_i32_u(int32(4626))<<(uint(bd)%64) | base.I64_extend_i32_u(i+8)
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = base.I64_extend_i32_u(int32(4606))<<(uint(bd)%64) | base.I64_extend_i32_u(i)
	Fn8594(m, 16780435, i+16, 19575988)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
x:
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+44)))
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+14)))
	if ah == 2 {
		goto D
	}
	S = ah
E:
	if S&1 == 0 {
		goto F
	}
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+13)))
	if bh&255 == 0 {
		goto G
	}
F:
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+38)))
	if 254 <= uint32((bi+-1)&255) {
		goto H
	}
	bj = 0
	*(*uint8)(unsafe.Add(a, uint32(l3)+38)) = uint8(bj)
H:
	T = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	F = *(*int32)(unsafe.Add(a, uint32(T)+136))
	if F == 0 {
		goto b
	}
	Fn10385(m, b+8, l2, S&1)
	a = m.M
	bk = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if bk != -1 {
		goto I
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)+20))
	U = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if U == 1 {
		goto J
	}
	cb = *(*float64)(unsafe.Add(a, uint32(b)+24))
	bc = cb
K:
	bm = 0
	H = *(*int32)(unsafe.Add(a, _consts[9]))
	W = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[28])))
	if W == bm {
		goto L
	}
	bn = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[28]))) = bn
	bo = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[29]))) = bo + -1
	B = W
h:
	Fn2197(m, B)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(B+8))) = bc
	g = B
M:
	if g == 0 {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	X = b + 92
	bq = m.G0
	o = bq - 16
	m.G0 = o
	Y = *(*int32)(unsafe.Add(a, uint32(F+4)))
	if Y == 20193232 {
		goto d
	}
	br = *(*int32)(unsafe.Add(a, uint32(Y+84)))
	if br&536870912 != 0 {
		goto d
	}
	bs = Fn2627(m, Y, 20193232)
	a = m.M
	if bs != 0 {
		goto d
	}
	Fn4147(m, 16960634, 2568)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(X))) = 0
	D = -1
i:
	m.G0 = o + 16
	if D < 0 {
		goto O
	}
	if D != 0 {
		goto P
	}
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = 0
	p = 0
j:
	aF = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aF {
		goto k
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aG
	if aG != 0 {
		goto k
	}
	Fn2144(m, g)
	a = m.M
k:
	if D < 0 {
		goto Q
	}
	if p == 0 {
		goto l
	}
	e = b + 128
	bL = m.G0
	c = bL - 80
	m.G0 = c
	Fn9706(m, c+8, p)
	a = m.M
	ae = *(*int64)(unsafe.Add(a, uint32(c)+16))
	cp = *(*int64)(unsafe.Add(a, uint32(c)+8))
	if cp != 1 {
		goto R
	}
	cq = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = cs
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = ae
	Z = 1
m:
	*(*int32)(unsafe.Add(a, uint32(e))) = Z
	m.G0 = c + 80
	bP = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if bP == 1 {
		goto C
	}
	aa = *(*int32)(unsafe.Add(a, uint32(b)+132))
	aJ = *(*int32)(unsafe.Add(a, uint32(T)+120))
	if uint32(aJ) <= uint32(aa) {
		goto B
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(T)+116))
	aK = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aK {
		goto n
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aL
	if aL != 0 {
		goto n
	}
	Fn2144(m, p)
	a = m.M
n:
	aM = bQ + aa<<2
	if U == 0 {
		goto e
	}
	aN = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aN {
		goto e
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aO
	if aO != 0 {
		goto e
	}
	Fn2144(m, l)
	a = m.M
e:
	ab = *(*int32)(unsafe.Add(a, uint32(aM)))
	aP = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < aP {
		aR = ab
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = aP + 1
	aQ = *(*int32)(unsafe.Add(a, uint32(aM)))
	if aQ == 0 {
		goto b
	}
	aR = aQ
S:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aR
	goto a
b:
	aU = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < aU {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = aU + 1
T:
	u = b + 128
	bR = m.G0
	v = bR - 48
	m.G0 = v
	aV = Fn862(m, af, l2)
	a = m.M
	if aV == 0 {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = aV
	aW = 0
V:
	*(*int32)(unsafe.Add(a, uint32(u))) = aW
	aX = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < aX {
		goto o
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(l2))) = aY
	if aY != 0 {
		goto o
	}
	Fn2144(m, l2)
	a = m.M
o:
	m.G0 = v + 48
	bV = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if bV != 1 {
		goto W
	}
	j = b + 136
	w = *(*int32)(unsafe.Add(a, _consts[0]))
	aZ = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aZ {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = aZ + 1
X:
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(j)+28)))
	if bW == 3 {
		goto Y
	}
	bX = Fn8991(m, j)
	a = m.M
	a0 = bX
Z:
	b0 = *(*int32)(unsafe.Add(a, uint32(a0)))
	x = *(*int32)(unsafe.Add(a, uint32(b0)+4))
	a1 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < a1 {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = a1 + 1
aa:
	b1 = Fn4118(m, x, w)
	a = m.M
	a2 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < a2 {
		goto p
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = a3
	if a3 != 0 {
		goto p
	}
	Fn2144(m, x)
	a = m.M
p:
	a4 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < a4 {
		goto q
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = a5
	if a5 != 0 {
		goto q
	}
	Fn2144(m, w)
	a = m.M
q:
	if b1 != 0 {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	cz = *(*int64)(unsafe.Add(a, uint32(j)))
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(j)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+60)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(j)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+68)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(j)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+76)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = cG
	b2 = *(*int32)(unsafe.Add(a, uint32(b)+80))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = b2
	goto a
N:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	Fn11121(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ad:
	Fn8571(m, 1, n)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
I:
	Fn9637(m, b+8)
	a = m.M
	goto b
J:
	cc = *(*float64)(unsafe.Add(a, uint32(l)+8))
	bc = cc
	goto K
G:
	n = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if n != 0 {
		goto ae
	}
	V = 1
r:
	f = Fn12723(m, 72)
	a = m.M
	if f == 0 {
		goto ac
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < ai {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = ai + 1
af:
	aj = -1
	*(*int32)(unsafe.Add(a, uint32(f)+56)) = aj
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = n
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = V
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = -2147483564
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(f))) = aj
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = f
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	goto a
D:
	S = bg
	goto E
ae:
	bl = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	G = Fn12723(m, n)
	a = m.M
	if G == 0 {
		goto ad
	}
	if n == 0 {
		V = G
		goto r
	}
	base.MemoryCopy(m, G, bl, n)
	V = G
	goto r
L:
	I = Fn2372(m, 16)
	a = m.M
	if I == 0 {
		bp = Fn4137(m)
		a = m.M
		g = bp
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(I+4))) = 20182860
	ak = *(*int32)(unsafe.Add(a, _consts[31]))
	if 1073741823 < ak {
		B = I
		goto h
	}
	*(*int32)(unsafe.Add(a, _consts[31])) = ak + 1
	B = I
	goto h
s:
	cl = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = co
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 1
	p = E
	goto j
ag:
	t = b + 96
	N = Fn12722(m, 8)
	a = m.M
	if N != 0 {
		goto ah
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ai:
	L = b + 136
	aC = 0
	bJ = m.G0
	aD = 48
	d = bJ - aD
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = E
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(aC)
	*(*uint8)(unsafe.Add(a, uint32(d)+36)) = uint8(aC)
	bK = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+47)) = uint8(bK)
	Fn11411(m, d+36, d+47)
	a = m.M
	cd = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(L)+24)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(L)+16)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(L)+8)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(L))) = cg
	m.G0 = d + aD
	ch = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ck
	goto s
P:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+92))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	p = aB
	goto j
O:
	bz = 0
	bA = *(*int32)(unsafe.Add(a, _consts[24]))
	ay = bA + 88
	E = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = bz
	if E == 0 {
		goto ag
	}
	bB = *(*int32)(unsafe.Add(a, uint32(E)+4))
	bC = *(*int32)(unsafe.Add(a, _consts[113]))
	if bC == 2 {
		goto aj
	}
	bD = 0
	bE = m.G0
	s = bE - 16
	m.G0 = s
	az = *(*int32)(unsafe.Add(a, _consts[103]))
	*(*int32)(unsafe.Add(a, _consts[103])) = bD
	aA = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = aA
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = az
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = b + 175
	bF = *(*int32)(unsafe.Add(a, _consts[113]))
	if bF != 2 {
		goto ak
	}
	Fn4273(m, aA)
	a = m.M
	bG = 0
	*(*int32)(unsafe.Add(a, _consts[103])) = az
	bH = int32(*(*uint8)(unsafe.Add(a, _consts[104])))
	if bH == bG {
		goto t
	}
	Fn8563(m)
	a = m.M
t:
	m.G0 = s + 16
aj:
	bI = *(*int32)(unsafe.Add(a, _consts[114]))
	if bB != bI {
		goto ai
	}
	Fn8570(m, E)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bt = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if bt != 20225472 {
		goto al
	}
	al = *(*int32)(unsafe.Add(a, uint32(g+12)))
	if al != -1 {
		au = al
		goto u
	}
al:
	am = Fn2165(m, g)
	a = m.M
	if am != -1 {
		au = am
		goto u
	}
	r = Fn4125(m)
	a = m.M
	bu = *(*int32)(unsafe.Add(a, uint32(r+4)))
	an = *(*int32)(unsafe.Add(a, _consts[33]))
	if bu == an {
		goto am
	}
	Fn4105(m, r)
	a = m.M
f:
	*(*int32)(unsafe.Add(a, uint32(X))) = 0
	D = -1
	goto i
u:
	by = Fn1781(m, F, g, au, o+12)
	a = m.M
	if by != -3 {
		goto an
	}
	J = 0
	K = -1
g:
	*(*int32)(unsafe.Add(a, uint32(X))) = J
	D = K
	goto i
am:
	ao = *(*int32)(unsafe.Add(a, uint32(F+4)))
	if ao != 20193232 {
		goto ao
	}
	aq = 17036955
	ar = an
ap:
	*(*int32)(unsafe.Add(a, uint32(o))) = g
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = r
	bx = Fn4103(m, ar, aq, o)
	a = m.M
	as = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < as {
		goto f
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = at
	if at != 0 {
		goto f
	}
	Fn2144(m, r)
	a = m.M
	goto f
ao:
	bv = Fn2627(m, ao, 20193232)
	a = m.M
	if bv != 0 {
		goto aq
	}
	ap = 17036996
ar:
	bw = *(*int32)(unsafe.Add(a, _consts[33]))
	aq = ap
	ar = bw
	goto ap
aq:
	ap = 17036955
	goto ar
an:
	C = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if C == 0 {
		av = 0
		J = av
		K = av
		goto g
	}
	aw = 1
	ax = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ax {
		J = C
		K = aw
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = ax + 1
	J = C
	K = aw
	goto g
ak:
	Fn11406(m, s+4)
	a = m.M
	goto t
ah:
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(N))) = 19765396
	aE = 0
	*(*uint8)(unsafe.Add(a, uint32(t)+28)) = uint8(aE)
	*(*int32)(unsafe.Add(a, uint32(t)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(t)+20)) = N
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(t))) = uint8(aE)
	goto s
l:
	if U == 0 {
		goto b
	}
	aS = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aS {
		goto b
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aT
	if aT != 0 {
		goto b
	}
	Fn2144(m, l)
	a = m.M
	goto b
Q:
	Fn8988(m, b+48)
	a = m.M
	goto l
as:
	Fn8571(m, 4, 12)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
at:
	Fn8600(m, 20089860, 55, c+79, 19765504, 20089916)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
R:
	if !(4294967295 < uint64(ae)) {
		*(*uint32)(unsafe.Add(a, uint32(e)+4)) = uint32(ae)
		Z = 0
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 19766200
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = c + 64
	bM = Fn8815(m, c+8, 19642000, 38)
	a = m.M
	if bM != 0 {
		goto at
	}
	bN = *(*int32)(unsafe.Add(a, uint32(c)+72))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = bN
	ct = *(*int64)(unsafe.Add(a, uint32(c)+64))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = ct
	O = Fn12722(m, 12)
	a = m.M
	if O == 0 {
		goto as
	}
	bO = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = bO
	cu = *(*int64)(unsafe.Add(a, uint32(c)+48))
	*(*int64)(unsafe.Add(a, uint32(O))) = cu
	aH = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+36)) = uint8(aH)
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = 19765956
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = O
	aI = 1
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = aI
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+8)) = uint8(aH)
	Z = aI
	goto m
U:
	P = Fn4125(m)
	a = m.M
	if P == 0 {
		goto au
	}
	bS = *(*int32)(unsafe.Add(a, uint32(P)+4))
	bT = *(*int32)(unsafe.Add(a, _consts[113]))
	if bT == 2 {
		goto av
	}
	Fn8564(m, v+47)
	a = m.M
av:
	bU = *(*int32)(unsafe.Add(a, _consts[114]))
	if bS == bU {
		goto aw
	}
	Fn8565(m, v+8, P)
	a = m.M
ax:
	Q = v + 8
	cv = *(*int64)(unsafe.Add(a, uint32(Q)+24))
	*(*int64)(unsafe.Add(a, uint32(u)+32)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(Q)+16))
	*(*int64)(unsafe.Add(a, uint32(u)+24)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(Q)+8))
	*(*int64)(unsafe.Add(a, uint32(u)+16)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(Q)))
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = cy
	aW = 1
	goto V
aw:
	Fn8570(m, P)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
au:
	Fn8566(m, v+8)
	a = m.M
	goto ax
ab:
	y = *(*int32)(unsafe.Add(a, uint32(b)+160))
	ac = *(*int32)(unsafe.Add(a, uint32(b)+156))
	b4 = *(*int32)(unsafe.Add(a, uint32(b)+152))
	q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if q != 0 {
		goto ay
	}
	ad = 1
v:
	h = Fn12723(m, 72)
	a = m.M
	if h == 0 {
		goto z
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < a6 {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = a6 + 1
az:
	a7 = -1
	*(*int32)(unsafe.Add(a, uint32(h)+56)) = a7
	a8 = 0
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = a8
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = q
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = ad
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = q
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = -2147483613
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(h))) = a7
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = h
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	if b4 == a8 {
		goto a
	}
	if ac == 0 {
		goto aA
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(y)))
	if a9 == 0 {
		goto aB
	}
	m.T0[a9].(func(*base.Module, int32))(m, ac)
	a = m.M
aB:
	b6 = *(*int32)(unsafe.Add(a, uint32(y)+4))
	if b6 == 0 {
		goto a
	}
	Fn12726(m, ac)
	a = m.M
	goto a
W:
	b3 = *(*int32)(unsafe.Add(a, uint32(b)+132))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = b3
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto a
w:
	Fn8672(m, 19779544, 40, 19764356)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	bY = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if bY != 1 {
		goto w
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(j)+20))
	if bZ != 0 {
		goto w
	}
	a0 = b + 160
	goto Z
ay:
	b5 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	R = Fn12723(m, q)
	a = m.M
	if R == 0 {
		goto A
	}
	if q == 0 {
		ad = R
		goto v
	}
	base.MemoryCopy(m, R, b5, q)
	ad = R
	goto v
aA:
	b7 = 0
	b8 = *(*int32)(unsafe.Add(a, _consts[103]))
	if !(b7 < b8) {
		Fn8601(m, y)
		a = m.M
		goto a
	}
	ba = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ba {
		goto a
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bb
	if bb != 0 {
		goto a
	}
	Fn2144(m, y)
	a = m.M
	goto a
}
func Fn10525(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var aR, b, G, Q, aS, aT, aU, aV, R, g, aW, aX, S, aY, aZ, e int32
	var a0, a1, T, U, k, a2, a3, V, W, l, a4, a5, X, Y, n, a6 int32
	var a7, Z, aa, o, a8, a9, ab, ac, ba, H, ad, bb, bc, t, ae, bd int32
	var be, bf, u, bg, af, I, bh, bi, ag, v, bj, bk, bl, bm, h, ah int32
	var ai, bn, bo, bp, bq, w, aj, br, ak, c, bs, x, al, y, bt, bu int32
	var am, J, an, z, K, ao, L, N, ap, bv, i, j, A, aq, bw, O int32
	var B, ar, bx, by, bz, C, bA, D, bB, as, at, p, bC, bD, au, av int32
	var q, bE, bF, aw, ax, r, bG, bH, ay, az, bI, bJ, bK, bL, aA, aB int32
	var E, bM, d, bN, s, F, aC, aD, bO, bP, aE, aF, P, aG, aH, bQ int32
	var f int32
	var bR, bS, bT, bU, bV, bW, bX, bY, bZ, b0, b1, b2, aI, aJ, aK, aL int64
	var b3, b4, b5, b6, b7, b8, b9, ca, aM, aN, aO, aP, cb, cc, cd, ce int64
	var cf, cg, ch, ci, cj, ck, cl, cm, cn, co, cp, aQ int64
	aR = m.G0
	b = aR - 384
	m.G0 = b
	G = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	Q = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(G))) = Q + 1
	if Q < 0 {
		goto v
	}
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+29)))
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+30)))
	Fn10418(m, b+8, 19579860, 17, G, l3, aS, aT)
	a = m.M
	aU = int32(*(*uint8)(unsafe.Add(a, _consts[122])))
	if aU == 3 {
		S = 20514816
		goto w
	}
	aV = m.G0
	R = 16
	g = aV - R
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 19605888
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = 19619716
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = 0
	Fn8573(m, b+336, 20514776, 4897, 19579860, 17, g+4)
	a = m.M
	m.G0 = g + R
	aW = *(*int32)(unsafe.Add(a, uint32(b)+336))
	if aW != 0 {
		goto x
	}
	aX = *(*int32)(unsafe.Add(a, uint32(b)+340))
	S = aX
w:
	aY = *(*int32)(unsafe.Add(a, uint32(S)))
	Fn8599(m, b+336, 20217688, aY)
	a = m.M
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+336))
	if aZ == 0 {
		goto y
	}
	bR = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bU
	e = b + 8
	a0 = *(*int32)(unsafe.Add(a, uint32(e)+152))
	if a0 == 0 {
		goto z
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(e)+156))
	Fn12725(m, a1)
	a = m.M
z:
	T = *(*int32)(unsafe.Add(a, uint32(e)+164))
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(T))) = U + -1
	if U != 1 {
		goto A
	}
	Fn9750(m, b+172)
	a = m.M
A:
	k = *(*int32)(unsafe.Add(a, uint32(e)+168))
	if k == 0 {
		goto a
	}
	a2 = 0
	a3 = *(*int32)(unsafe.Add(a, _consts[103]))
	if a2 < a3 {
		goto B
	}
	Fn8601(m, k)
	a = m.M
a:
	l = *(*int32)(unsafe.Add(a, uint32(e)+172))
	if l == 0 {
		goto b
	}
	a4 = 0
	a5 = *(*int32)(unsafe.Add(a, _consts[103]))
	if a4 < a5 {
		goto C
	}
	Fn8601(m, l)
	a = m.M
b:
	n = *(*int32)(unsafe.Add(a, uint32(e)+176))
	if n == 0 {
		goto c
	}
	a6 = 0
	a7 = *(*int32)(unsafe.Add(a, _consts[103]))
	if a6 < a7 {
		goto D
	}
	Fn8601(m, n)
	a = m.M
c:
	o = *(*int32)(unsafe.Add(a, uint32(e)+180))
	if o == 0 {
		goto d
	}
	a8 = 0
	a9 = *(*int32)(unsafe.Add(a, _consts[103]))
	if a8 < a9 {
		goto E
	}
	Fn8601(m, o)
	a = m.M
d:
	ba = *(*int32)(unsafe.Add(a, uint32(e)))
	if ba == 0 {
		goto i
	}
	H = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if H == 0 {
		goto i
	}
	ad = H << 3
	if ad+H == -17 {
		goto i
	}
	bb = *(*int32)(unsafe.Add(a, uint32(e)+8))
	Fn12725(m, bb-ad+-8)
	a = m.M
i:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	bV = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+340)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+348)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+356)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+364)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = b2
	bc = *(*int32)(unsafe.Add(a, uint32(b)+368))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = bc
j:
	m.G0 = b + 384
	return
F:
	bQ = m.G0
	f = bQ - 32
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 24
	*(*int32)(unsafe.Add(a, uint32(f))) = 19766285
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 19589496
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = b + 383
	aQ = 32
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = base.I64_extend_i32_u(int32(4626))<<(uint(aQ)%64) | base.I64_extend_i32_u(f+8)
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = base.I64_extend_i32_u(int32(4606))<<(uint(aQ)%64) | base.I64_extend_i32_u(f)
	Fn8594(m, 16780435, f+16, 19580716)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	d = *(*int32)(unsafe.Add(a, uint32(b)+212))
	bN = *(*int32)(unsafe.Add(a, uint32(d)+208))
	s = bN
G:
	if s == -1 {
		goto F
	}
	F = *(*int32)(unsafe.Add(a, uint32(d)+208))
	if F == s {
		goto H
	}
	aC = F
I:
	*(*int32)(unsafe.Add(a, uint32(d)+208)) = aC
	if F != s {
		s = F
		goto G
	}
	aD = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aD {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aD + 1
J:
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(d)+201)))
	*(*uint8)(unsafe.Add(a, uint32(l3)+38)) = uint8(bO)
	cp = *(*int64)(unsafe.Add(a, uint32(d)+152))
	*(*int64)(unsafe.Add(a, uint32(l3))) = cp
	bP = *(*int32)(unsafe.Add(a, uint32(d)+208))
	*(*int32)(unsafe.Add(a, uint32(d)+208)) = bP + -1
	aE = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aE {
		goto o
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aF
	if aF != 0 {
		goto o
	}
	Fn2144(m, d)
	a = m.M
o:
	P = *(*int32)(unsafe.Add(a, uint32(b)+212))
	aG = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < aG {
		goto j
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = aH
	if aH != 0 {
		goto j
	}
	Fn2144(m, P)
	a = m.M
	goto j
p:
	bM = *(*int32)(unsafe.Add(a, uint32(b)+340))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bM
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto e
K:
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = I
	goto p
q:
	cl = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = co
	Fn10570(m, l0, b+264, l2)
	a = m.M
	goto e
k:
	aA = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aA {
		goto r
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aB
	if aB != 0 {
		goto r
	}
	Fn2144(m, u)
	a = m.M
r:
	if I != 0 {
		goto K
	}
	E = b + 304
	ch = *(*int64)(unsafe.Add(a, uint32(E)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(E)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(E)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(E)))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ck
	goto q
l:
	B = *(*int32)(unsafe.Add(a, uint32(l3)+28))
	if B == 0 {
		goto s
	}
	ar = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ar {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = ar + 1
s:
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = K
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+13)))
	*(*uint8)(unsafe.Add(a, uint32(b)+232)) = uint8(bx)
	Fn10563(m, b+336, l2)
	a = m.M
	by = *(*int32)(unsafe.Add(a, uint32(b)+336))
	if by != 1 {
		goto L
	}
	aM = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aP
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+340)) = aP
	cb = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = cb
	*(*int64)(unsafe.Add(a, uint32(b)+348)) = aO
	cc = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = cc
	*(*int64)(unsafe.Add(a, uint32(b)+356)) = aN
	cd = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = cd
	*(*int64)(unsafe.Add(a, uint32(b)+364)) = aM
	ce = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = ce
	bz = *(*int32)(unsafe.Add(a, uint32(b)+368))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = bz
	C = b + 216
	bA = 0
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	bB = *(*int32)(unsafe.Add(a, _consts[103]))
	if bA < bB {
		goto M
	}
	Fn8601(m, D)
	a = m.M
m:
	p = *(*int32)(unsafe.Add(a, uint32(C)+4))
	if p == 0 {
		goto f
	}
	bC = 0
	bD = *(*int32)(unsafe.Add(a, _consts[103]))
	if bC < bD {
		goto N
	}
	Fn8601(m, p)
	a = m.M
f:
	q = *(*int32)(unsafe.Add(a, uint32(C)+8))
	if q == 0 {
		goto g
	}
	bE = 0
	bF = *(*int32)(unsafe.Add(a, _consts[103]))
	if bE < bF {
		goto O
	}
	Fn8601(m, q)
	a = m.M
g:
	r = *(*int32)(unsafe.Add(a, uint32(C)+12))
	if r == 0 {
		goto h
	}
	bG = 0
	bH = *(*int32)(unsafe.Add(a, _consts[103]))
	if bG < bH {
		goto P
	}
	Fn8601(m, r)
	a = m.M
Q:
	goto e
R:
	Fn8570(m, v)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
S:
	*(*int32)(unsafe.Add(a, uint32(N))) = ap + 1
	bw = *(*int32)(unsafe.Add(a, uint32(L)))
	O = bw
	goto l
T:
	Fn8594(m, 19765812, 145, 19581392)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
U:
	j = b + 304
	A = Fn12722(m, 8)
	a = m.M
	if A != 0 {
		goto V
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
v:
	base.Wasm_trap_unreachable()
	for {
	}
x:
	bv = m.G0
	i = bv - 16
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = 17
	*(*int32)(unsafe.Add(a, uint32(i))) = 19579860
	Fn11408(m, b+344)
	a = m.M
	Fn4155(m, 0)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(i)
	Fn8594(m, 16963262, i+8, 19765732)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
y:
	t = *(*int32)(unsafe.Add(a, uint32(b)+340))
	ae = 8
	base.MemoryCopy(m, t+ae, b+ae, int32(200))
	*(*int32)(unsafe.Add(a, uint32(t)+208)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = t
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+28)))
	if bd != 0 {
		goto W
	}
	Fn10563(m, b+336, l2)
	a = m.M
	be = *(*int32)(unsafe.Add(a, uint32(b)+336))
	if be == 0 {
		goto X
	}
	aI = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aL
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+340)) = aL
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = b3
	*(*int64)(unsafe.Add(a, uint32(b)+348)) = aK
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = b4
	*(*int64)(unsafe.Add(a, uint32(b)+356)) = aJ
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = b5
	*(*int64)(unsafe.Add(a, uint32(b)+364)) = aI
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = b6
	bf = *(*int32)(unsafe.Add(a, uint32(b)+368))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = bf
	goto e
B:
	V = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < V {
		goto a
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = W
	if W != 0 {
		goto a
	}
	Fn2144(m, k)
	a = m.M
	goto a
C:
	X = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < X {
		goto b
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = Y
	if Y != 0 {
		goto b
	}
	Fn2144(m, l)
	a = m.M
	goto b
D:
	Z = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < Z {
		goto c
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aa
	if aa != 0 {
		goto c
	}
	Fn2144(m, n)
	a = m.M
	goto c
E:
	ab = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ab {
		goto d
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ac
	if ac != 0 {
		goto d
	}
	Fn2144(m, o)
	a = m.M
	goto d
W:
	x = *(*int32)(unsafe.Add(a, uint32(l3)+24))
	if x == 0 {
		goto Y
	}
	al = *(*int32)(unsafe.Add(a, uint32(x)))
	if al < 1073741824 {
		J = x
		an = al
		goto t
	}
	z = x
n:
	K = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	ao = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ao {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ao + 1
Z:
	L = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if L != 0 {
		goto aa
	}
	O = 0
	goto l
X:
	u = *(*int32)(unsafe.Add(a, uint32(b)+340))
	bg = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = u
	af = 0
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = af
	I = Fn859(m, bg, b+340, -2147483646, af)
	a = m.M
	if I != 0 {
		goto k
	}
	bh = 0
	bi = *(*int32)(unsafe.Add(a, _consts[24]))
	ag = bi + 88
	v = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = bh
	if v == 0 {
		goto U
	}
	bj = *(*int32)(unsafe.Add(a, uint32(v)+4))
	bk = *(*int32)(unsafe.Add(a, _consts[113]))
	if bk == 2 {
		goto ab
	}
	bl = 0
	bm = m.G0
	h = bm - 16
	m.G0 = h
	ah = *(*int32)(unsafe.Add(a, _consts[103]))
	*(*int32)(unsafe.Add(a, _consts[103])) = bl
	ai = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = ai
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = ah
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = b + 383
	bn = *(*int32)(unsafe.Add(a, _consts[113]))
	if bn != 2 {
		goto ac
	}
	Fn4273(m, ai)
	a = m.M
	bo = 0
	*(*int32)(unsafe.Add(a, _consts[103])) = ah
	bp = int32(*(*uint8)(unsafe.Add(a, _consts[104])))
	if bp == bo {
		goto u
	}
	Fn8563(m)
	a = m.M
u:
	m.G0 = h + 16
ab:
	bq = *(*int32)(unsafe.Add(a, _consts[114]))
	if bj == bq {
		goto R
	}
	w = b + 304
	aj = 0
	br = m.G0
	ak = 48
	c = br - ak
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = v
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(aj)
	*(*uint8)(unsafe.Add(a, uint32(c)+36)) = uint8(aj)
	bs = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+47)) = uint8(bs)
	Fn11411(m, c+36, c+47)
	a = m.M
	b7 = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(w)+24)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(w)+16)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(w))) = ca
	m.G0 = c + ak
	goto k
ac:
	Fn11406(m, h+4)
	a = m.M
	goto u
t:
	*(*int32)(unsafe.Add(a, uint32(J))) = an + 1
	z = J
	goto n
Y:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if y == 0 {
		z = 0
		goto n
	}
	bt = 0
	bu = *(*int32)(unsafe.Add(a, _consts[103]))
	if bu <= bt {
		goto T
	}
	am = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < am {
		z = y
		goto n
	}
	J = y
	an = am
	goto t
aa:
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	ap = *(*int32)(unsafe.Add(a, uint32(N)))
	if ap < 1073741824 {
		goto S
	}
	O = N
	goto l
V:
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(A))) = 19765396
	aq = 0
	*(*uint8)(unsafe.Add(a, uint32(j)+28)) = uint8(aq)
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = A
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(aq)
	goto k
L:
	cf = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+244)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+252)) = cg
	bI = *(*int32)(unsafe.Add(a, uint32(b)+232))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = bI
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+340))
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = bJ
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = b + 212
	bK = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	Fn10594(m, b+336, bK, b+236)
	a = m.M
	bL = *(*int32)(unsafe.Add(a, uint32(b)+336))
	if bL == 0 {
		goto p
	}
	goto q
M:
	as = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < as {
		goto m
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = at
	if at != 0 {
		goto m
	}
	Fn2144(m, D)
	a = m.M
	goto m
N:
	au = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < au {
		goto f
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = av
	if av != 0 {
		goto f
	}
	Fn2144(m, p)
	a = m.M
	goto f
O:
	aw = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aw {
		goto g
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ax
	if ax != 0 {
		goto g
	}
	Fn2144(m, q)
	a = m.M
	goto g
h:
	goto Q
P:
	ay = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ay {
		goto h
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = az
	if az != 0 {
		goto h
	}
	Fn2144(m, r)
	a = m.M
	goto h
H:
	aC = s + 1
	goto I
}
func Fn10584(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var cf, b, aK, cg, o, ch, aL, ci, cj, i, aM, aN, ck, aO, cl, aP int32
	var cm, aQ, cn, aR, co, cp, aS, cq, cr, aT, cs, ct, aU, Q, cu, cv int32
	var cw, cx, C, aV, aW, cy, cz, cA, cB, R, aX, cC, aY, h, cD, D int32
	var S, aZ, cE, p, cF, a0, cG, cH, j, a1, a2, cI, a3, cJ, a4, cK int32
	var a5, cL, a6, cM, cN, a7, v, cO, cP, l, cQ, a8, cR, cS, cT, a9 int32
	var ba, cU, cV, ag, cW, ah, bb, G, bc, bd, cX, cY, cZ, c0, c1, c2 int32
	var c3, w, x, y, c4, E, ai, be, c5, c6, c7, bf, bg, c8, c9, bh int32
	var da, q, bi, aj, db, bj, ak, al, dc, T, dd, bk, de, H, bl, bm int32
	var I, U, bn, bo, bp, am, bq, df, dg, br, bs, dh, J, di, dj, dk int32
	var dl, dm, s, V, bt, bu, k, bv, dn, do, n, dp, bw, dq, dr, ds int32
	var bx, by, dt, du, an, dv, ao, bz, K, bA, bB, dw, dx, dy, dz, dA int32
	var dB, dC, ap, c, bC, bD, dD, dE, W, dF, X, Y, aq, bE, z, bF int32
	var dG, ar, as, at, au, bG, av, bH, bI, dH, dI, dJ, bJ, dK, r, bK int32
	var aw, dL, bL, ax, ay, dM, Z, dN, bM, dO, L, bN, bO, N, aa, bP int32
	var bQ, bR, az, bS, dP, dQ, bT, bU, dR, O, dS, dT, dU, dV, dW, t int32
	var ab, bV, bW, bX, bY, dX, dY, aA, d, bZ, b0, dZ, d0, ac, d1, ad int32
	var ae, aB, b1, A, b2, d2, aC, aD, aE, aF, b3, aG, b4, b5, d3, u int32
	var B, af, d4, F, aH, b6, d5, P, d6, b7, b8, e, f, g, d7 int32
	var d8, d9, ea, eb, ec, ed, ee, ef, eg, eh, ei, ej, ek, el, em, en int64
	var eo, ep, eq, er, es, et, eu, ev, aI, b9, ew, ex, ey, aJ, ca, ez int64
	var eA, eB, eC, eD, eE, eF, eG, eH, eI, eJ, eK, eL, eM, eN, eO, eP int64
	var eQ, cb, cc, cd, ce, eR, eS, eT, eU int64
	var eV, eW float64
	_, _ = dH, d3
	cf = m.G0
	b = cf - 160
	m.G0 = b
	aK = 7
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aK
	*(*int32)(unsafe.Add(a, uint32(b))) = 19760459
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aK
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 19760452
	cg = *(*int32)(unsafe.Add(a, _consts[123]))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = b
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = b + 72
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + 159
	if cg != 2 {
		goto H
	}
	aS = 20539212
I:
	cq = *(*int32)(unsafe.Add(a, uint32(aS)))
	cr = *(*int32)(unsafe.Add(a, uint32(l1)))
	aT = Fn862(m, cq, cr)
	a = m.M
	if aT != 0 {
		goto J
	}
	cs = 0
	ct = *(*int32)(unsafe.Add(a, _consts[24]))
	aU = ct + 88
	Q = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = cs
	if Q == 0 {
		goto K
	}
	cu = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	cv = *(*int32)(unsafe.Add(a, _consts[113]))
	if cv == 2 {
		goto L
	}
	cw = 0
	cx = m.G0
	C = cx - 16
	m.G0 = C
	aV = *(*int32)(unsafe.Add(a, _consts[103]))
	*(*int32)(unsafe.Add(a, _consts[103])) = cw
	aW = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = aW
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = aV
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = b + 159
	cy = *(*int32)(unsafe.Add(a, _consts[113]))
	if cy != 2 {
		goto M
	}
	Fn4273(m, aW)
	a = m.M
	cz = 0
	*(*int32)(unsafe.Add(a, _consts[103])) = aV
	cA = int32(*(*uint8)(unsafe.Add(a, _consts[104])))
	if cA == cz {
		goto n
	}
	Fn8563(m)
	a = m.M
n:
	m.G0 = C + 16
L:
	cB = *(*int32)(unsafe.Add(a, _consts[114]))
	if cu == cB {
		goto N
	}
	R = b + 88
	aX = 0
	cC = m.G0
	aY = 48
	h = cC - aY
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = Q
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(h)+8)) = uint8(aX)
	*(*uint8)(unsafe.Add(a, uint32(h)+36)) = uint8(aX)
	cD = 1
	*(*uint8)(unsafe.Add(a, uint32(h)+47)) = uint8(cD)
	Fn11411(m, h+36, h+47)
	a = m.M
	ee = *(*int64)(unsafe.Add(a, uint32(h)+32))
	*(*int64)(unsafe.Add(a, uint32(R)+24)) = ee
	ef = *(*int64)(unsafe.Add(a, uint32(h)+24))
	*(*int64)(unsafe.Add(a, uint32(R)+16)) = ef
	eg = *(*int64)(unsafe.Add(a, uint32(h)+16))
	*(*int64)(unsafe.Add(a, uint32(R)+8)) = eg
	eh = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, uint32(R))) = eh
	m.G0 = h + aY
	ei = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ei
	ej = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ej
	ek = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ek
	el = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = el
O:
	em = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = em
	en = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = en
	eo = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = eo
	ep = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b))) = ep
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 16
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 19598576
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 7
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 19760452
	cE = *(*int32)(unsafe.Add(a, _consts[124]))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = b + 72
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = b + 64
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + 159
	if cE != 2 {
		goto P
	}
	a7 = 20539220
Q:
	v = *(*int32)(unsafe.Add(a, uint32(a7)))
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(b)+28)))
	if cO == 3 {
		goto R
	}
	cP = m.G0
	l = cP - 16
	m.G0 = l
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	a8 = 1
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(a8)
	if cQ != a8 {
		goto o
	}
	cR = 0
	cS = *(*int32)(unsafe.Add(a, _consts[103]))
	*(*int32)(unsafe.Add(a, _consts[103])) = cR
	cT = Fn4272(m)
	a = m.M
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	ba = 1
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(ba)
	*(*uint8)(unsafe.Add(a, uint32(l)+8)) = uint8(a9)
	if a9 == ba {
		goto S
	}
	Fn4273(m, cT)
	a = m.M
	cU = 0
	*(*int32)(unsafe.Add(a, _consts[103])) = cS
	cV = int32(*(*uint8)(unsafe.Add(a, _consts[104])))
	if cV == cU {
		goto o
	}
	Fn8563(m)
	a = m.M
o:
	aI = *(*int64)(unsafe.Add(a, uint32(b)+8))
	if aI == 0 {
		goto T
	}
	*(*int64)(unsafe.Add(a, uint32(l))) = aI
	ag = *(*int32)(unsafe.Add(a, _consts[120]))
	if 2 < uint32(ag) {
		goto U
	}
	cW = Fn11390(m, ag)
	a = m.M
	G = cW
V:
	bc = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(G))) = bc + -1
	b9 = *(*int64)(unsafe.Add(a, uint32(G)+8))
	if bc != 1 {
		goto W
	}
	Fn11391(m, G)
	a = m.M
W:
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = b9
	if aI == b9 {
		goto X
	}
T:
	bd = 0
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(bd)
	cX = *(*int32)(unsafe.Add(a, _consts[103]))
	*(*int32)(unsafe.Add(a, _consts[103])) = bd
	cY = Fn4272(m)
	a = m.M
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+28)))
	if cZ == 3 {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = b
	Fn11404(m, b+28, l+8)
	a = m.M
Y:
	Fn4273(m, cY)
	a = m.M
	c0 = 0
	*(*int32)(unsafe.Add(a, _consts[103])) = cX
	c1 = int32(*(*uint8)(unsafe.Add(a, _consts[104])))
	if c1 == c0 {
		goto Z
	}
	Fn8563(m)
	a = m.M
Z:
	c2 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if c2 != 1 {
		goto p
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if c3 != 0 {
		goto p
	}
	m.G0 = l + 16
	bh = b + 24
aa:
	da = *(*int32)(unsafe.Add(a, uint32(bh)))
	q = *(*int32)(unsafe.Add(a, uint32(da)+4))
	bi = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bi {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = bi + 1
ab:
	aj = 0
	if q == aj {
		s = aj
		goto b
	}
	if v == 0 {
		s = aj
		goto b
	}
	db = *(*int32)(unsafe.Add(a, uint32(v+4)))
	bj = *(*int32)(unsafe.Add(a, uint32(db+84)))
	if bj&67108864 == 0 {
		goto ac
	}
	ak = 0
	al = *(*int32)(unsafe.Add(a, _consts[24]))
	dc = Fn3721(m, al, 2)
	a = m.M
	if dc == ak {
		goto ad
	}
	T = al + 88
	dd = *(*int32)(unsafe.Add(a, uint32(T)))
	bk = 0
	*(*int32)(unsafe.Add(a, uint32(T))) = bk
	de = *(*int32)(unsafe.Add(a, _consts[60]))
	H = Fn3052(m, 16924155)
	a = m.M
	if H == bk {
		goto h
	}
	Fn4107(m, al, de, H)
	a = m.M
	bl = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bl {
		goto h
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bm
	if bm != 0 {
		goto h
	}
	Fn2144(m, H)
	a = m.M
h:
	I = 0
	Fn4119(m, 16924106, I)
	a = m.M
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(T))) = dd
	if U == I {
		s = I
		goto b
	}
	bn = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bn {
		s = I
		goto b
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = bo
	if bo != 0 {
		s = I
		goto b
	}
	Fn2144(m, U)
	a = m.M
	V = 0
i:
	bt = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bt {
		goto q
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bu
	if bu != 0 {
		goto q
	}
	Fn2144(m, q)
	a = m.M
q:
	if V != 0 {
		goto ae
	}
	k = *(*int32)(unsafe.Add(a, _consts[33]))
	bv = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741824 <= bv {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = bv + 1
af:
	dn = int32(*(*uint8)(unsafe.Add(a, uint32(b)+28)))
	if dn == 3 {
		goto ag
	}
	do = m.G0
	n = do - 16
	m.G0 = n
	dp = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	bw = 1
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(bw)
	if dp != bw {
		goto r
	}
	dq = 0
	dr = *(*int32)(unsafe.Add(a, _consts[103]))
	*(*int32)(unsafe.Add(a, _consts[103])) = dq
	ds = Fn4272(m)
	a = m.M
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	by = 1
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(by)
	*(*uint8)(unsafe.Add(a, uint32(n)+8)) = uint8(bx)
	if bx == by {
		goto ah
	}
	Fn4273(m, ds)
	a = m.M
	dt = 0
	*(*int32)(unsafe.Add(a, _consts[103])) = dr
	du = int32(*(*uint8)(unsafe.Add(a, _consts[104])))
	if du == dt {
		goto r
	}
	Fn8563(m)
	a = m.M
r:
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+8))
	if aJ == 0 {
		goto ai
	}
	*(*int64)(unsafe.Add(a, uint32(n))) = aJ
	an = *(*int32)(unsafe.Add(a, _consts[120]))
	if 2 < uint32(an) {
		goto aj
	}
	dv = Fn11390(m, an)
	a = m.M
	K = dv
ak:
	bA = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(K))) = bA + -1
	ca = *(*int64)(unsafe.Add(a, uint32(K)+8))
	if bA != 1 {
		goto al
	}
	Fn11391(m, K)
	a = m.M
al:
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = ca
	if aJ == ca {
		goto am
	}
ai:
	bB = 0
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(bB)
	dw = *(*int32)(unsafe.Add(a, _consts[103]))
	*(*int32)(unsafe.Add(a, _consts[103])) = bB
	dx = Fn4272(m)
	a = m.M
	dy = int32(*(*uint8)(unsafe.Add(a, uint32(b)+28)))
	if dy == 3 {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = b
	Fn11404(m, b+28, n+8)
	a = m.M
an:
	Fn4273(m, dx)
	a = m.M
	dz = 0
	*(*int32)(unsafe.Add(a, _consts[103])) = dw
	dA = int32(*(*uint8)(unsafe.Add(a, _consts[104])))
	if dA == dz {
		goto ao
	}
	Fn8563(m)
	a = m.M
ao:
	dB = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if dB != 1 {
		goto s
	}
	dC = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if dC != 0 {
		goto s
	}
	m.G0 = n + 16
	bJ = b + 24
ap:
	dK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	r = *(*int32)(unsafe.Add(a, uint32(dK)+4))
	bK = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bK {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = bK + 1
aq:
	aw = 0
	if r == aw {
		t = aw
		goto c
	}
	if k == 0 {
		t = aw
		goto c
	}
	dL = *(*int32)(unsafe.Add(a, uint32(k+4)))
	bL = *(*int32)(unsafe.Add(a, uint32(dL+84)))
	if bL&67108864 == 0 {
		goto ar
	}
	ax = 0
	ay = *(*int32)(unsafe.Add(a, _consts[24]))
	dM = Fn3721(m, ay, 2)
	a = m.M
	if dM == ax {
		goto as
	}
	Z = ay + 88
	dN = *(*int32)(unsafe.Add(a, uint32(Z)))
	bM = 0
	*(*int32)(unsafe.Add(a, uint32(Z))) = bM
	dO = *(*int32)(unsafe.Add(a, _consts[60]))
	L = Fn3052(m, 16924155)
	a = m.M
	if L == bM {
		goto j
	}
	Fn4107(m, ay, dO, L)
	a = m.M
	bN = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bN {
		goto j
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bO
	if bO != 0 {
		goto j
	}
	Fn2144(m, L)
	a = m.M
j:
	N = 0
	Fn4119(m, 16924106, N)
	a = m.M
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = dN
	if aa == N {
		t = N
		goto c
	}
	bP = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < bP {
		t = N
		goto c
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = bQ
	if bQ != 0 {
		t = N
		goto c
	}
	Fn2144(m, aa)
	a = m.M
	ab = 0
k:
	bV = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bV {
		goto t
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bW
	if bW != 0 {
		goto t
	}
	Fn2144(m, r)
	a = m.M
t:
	bX = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bX {
		goto u
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bY
	if bY != 0 {
		goto u
	}
	Fn2144(m, k)
	a = m.M
u:
	if ab != 0 {
		goto at
	}
	eF = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = eF
	eG = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = eG
	eH = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = eH
	dX = *(*int32)(unsafe.Add(a, uint32(b)+4))
	dY = *(*int32)(unsafe.Add(a, uint32(b)))
	e = 1
	f = dX
	g = dY
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = e
	eO = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = eO
	eP = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = eP
	eQ = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = eQ
v:
	m.G0 = b + 160
	return
au:
	Fn11121(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
w:
	Fn8594(m, 19779544, 81, 19764356)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
av:
	Fn11121(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
x:
	Fn8594(m, 19779544, 81, 19764356)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
N:
	Fn8570(m, Q)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aw:
	cb = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ce
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+84)) = ce
	eR = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = eR
	*(*int64)(unsafe.Add(a, uint32(b)+92)) = cd
	eS = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = eS
	*(*int64)(unsafe.Add(a, uint32(b)+100)) = cc
	eT = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = eT
	*(*int64)(unsafe.Add(a, uint32(b)+108)) = cb
	eU = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = eU
	d7 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = d7
	goto v
H:
	o = b + 80
	ch = 20539208
	aL = b + 32
	ci = 0
	cj = m.G0
	i = cj - 64
	m.G0 = i
	aM = *(*int32)(unsafe.Add(a, _consts[103]))
	*(*int32)(unsafe.Add(a, _consts[103])) = ci
	aN = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = aN
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = aM
	d8 = *(*int64)(unsafe.Add(a, uint32(aL)))
	*(*int64)(unsafe.Add(a, uint32(i))) = d8
	ck = *(*int32)(unsafe.Add(a, uint32(aL)+8))
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = ck
	aO = 20539212
	cl = *(*int32)(unsafe.Add(a, _consts[123]))
	if cl != 2 {
		goto ax
	}
	aP = 0
	*(*int32)(unsafe.Add(a, uint32(o))) = aP
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = aO
	Fn4273(m, aN)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[103])) = aM
	cm = int32(*(*uint8)(unsafe.Add(a, _consts[104])))
	if cm == aP {
		goto l
	}
	Fn8563(m)
	a = m.M
l:
	m.G0 = i + 64
	co = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if co != 0 {
		goto aw
	}
	cp = *(*int32)(unsafe.Add(a, uint32(b)+84))
	aS = cp
	goto I
ax:
	Fn9145(m, i+24, ch, i)
	a = m.M
	d9 = *(*int64)(unsafe.Add(a, uint32(i)+24))
	if d9 == 1 {
		ea = *(*int64)(unsafe.Add(a, uint32(i)+56))
		*(*int64)(unsafe.Add(a, uint32(o)+32)) = ea
		eb = *(*int64)(unsafe.Add(a, uint32(i)+48))
		*(*int64)(unsafe.Add(a, uint32(o)+24)) = eb
		ec = *(*int64)(unsafe.Add(a, uint32(i)+40))
		*(*int64)(unsafe.Add(a, uint32(o)+16)) = ec
		ed = *(*int64)(unsafe.Add(a, uint32(i)+32))
		*(*int64)(unsafe.Add(a, uint32(o)+8)) = ed
		*(*int32)(unsafe.Add(a, uint32(o))) = 1
		goto l
	}
	aQ = 0
	*(*int32)(unsafe.Add(a, uint32(o))) = aQ
	cn = *(*int32)(unsafe.Add(a, _consts[125]))
	if cn != 0 {
		goto ay
	}
	aR = aQ
az:
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = aR
	goto l
ay:
	aR = aO
	goto az
J:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aT
	goto v
K:
	D = b + 32
	S = Fn12722(m, 8)
	a = m.M
	if S != 0 {
		goto aA
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
M:
	Fn11406(m, C+4)
	a = m.M
	goto n
aA:
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(S))) = 19765396
	aZ = 0
	*(*uint8)(unsafe.Add(a, uint32(D)+28)) = uint8(aZ)
	*(*int32)(unsafe.Add(a, uint32(D)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(D)+20)) = S
	*(*int32)(unsafe.Add(a, uint32(D)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(D)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(D))) = uint8(aZ)
	goto O
R:
	c8 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if c8 != 1 {
		goto x
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if c9 != 0 {
		goto x
	}
	bh = b + 24
	goto aa
aB:
	ew = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ew
	ex = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ex
	ey = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ey
	w = *(*int32)(unsafe.Add(a, uint32(b)+92))
	x = *(*int32)(unsafe.Add(a, uint32(b)+88))
	y = 1
	c4 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if c4 == 0 {
		e = y
		f = w
		g = x
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(b)+24))
	ai = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if ai == 0 {
		goto aC
	}
	be = *(*int32)(unsafe.Add(a, uint32(E)))
	if be == 0 {
		goto aD
	}
	m.T0[be].(func(*base.Module, int32))(m, ai)
	a = m.M
aD:
	c5 = *(*int32)(unsafe.Add(a, uint32(E)+4))
	if c5 == 0 {
		e = y
		f = w
		g = x
		goto a
	}
	Fn12726(m, ai)
	a = m.M
	e = y
	f = w
	g = x
	goto a
P:
	p = b + 80
	cF = 20539216
	a0 = b + 32
	cG = 0
	cH = m.G0
	j = cH - 64
	m.G0 = j
	a1 = *(*int32)(unsafe.Add(a, _consts[103]))
	*(*int32)(unsafe.Add(a, _consts[103])) = cG
	a2 = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = a2
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = a1
	eq = *(*int64)(unsafe.Add(a, uint32(a0)))
	*(*int64)(unsafe.Add(a, uint32(j))) = eq
	cI = *(*int32)(unsafe.Add(a, uint32(a0)+8))
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = cI
	a3 = 20539220
	cJ = *(*int32)(unsafe.Add(a, _consts[124]))
	if cJ != 2 {
		goto aE
	}
	a4 = 0
	*(*int32)(unsafe.Add(a, uint32(p))) = a4
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = a3
	Fn4273(m, a2)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[103])) = a1
	cK = int32(*(*uint8)(unsafe.Add(a, _consts[104])))
	if cK == a4 {
		goto m
	}
	Fn8563(m)
	a = m.M
m:
	m.G0 = j + 64
	cM = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if cM != 0 {
		goto aB
	}
	cN = *(*int32)(unsafe.Add(a, uint32(b)+84))
	a7 = cN
	goto Q
aE:
	Fn9145(m, j+24, cF, j)
	a = m.M
	er = *(*int64)(unsafe.Add(a, uint32(j)+24))
	if er == 1 {
		es = *(*int64)(unsafe.Add(a, uint32(j)+56))
		*(*int64)(unsafe.Add(a, uint32(p)+32)) = es
		et = *(*int64)(unsafe.Add(a, uint32(j)+48))
		*(*int64)(unsafe.Add(a, uint32(p)+24)) = et
		eu = *(*int64)(unsafe.Add(a, uint32(j)+40))
		*(*int64)(unsafe.Add(a, uint32(p)+16)) = eu
		ev = *(*int64)(unsafe.Add(a, uint32(j)+32))
		*(*int64)(unsafe.Add(a, uint32(p)+8)) = ev
		*(*int32)(unsafe.Add(a, uint32(p))) = 1
		goto m
	}
	a5 = 0
	*(*int32)(unsafe.Add(a, uint32(p))) = a5
	cL = *(*int32)(unsafe.Add(a, _consts[126]))
	if cL != 0 {
		goto aF
	}
	a6 = a5
aG:
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = a6
	goto m
aF:
	a6 = a3
	goto aG
p:
	Fn8672(m, 19779544, 40, 19764436)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
X:
	Fn11405(m, l, l+8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
y:
	base.Wasm_trap_unreachable()
	for {
	}
S:
	Fn10203(m, l+8, 17063712, 20103702, 20103736)
	a = m.M
	goto y
U:
	ah = ag + -8
	bb = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = bb + 1
	if bb <= -1 {
		goto y
	}
	G = ah
	goto V
aC:
	c6 = 0
	c7 = *(*int32)(unsafe.Add(a, _consts[103]))
	if !(c6 < c7) {
		Fn8601(m, E)
		a = m.M
		e = y
		f = w
		g = x
		goto a
	}
	bf = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bf {
		e = y
		f = w
		g = x
		goto a
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bg
	if bg != 0 {
		e = y
		f = w
		g = x
		goto a
	}
	Fn2144(m, E)
	a = m.M
	e = y
	f = w
	g = x
	goto a
b:
	V = s
	goto i
ac:
	bs = *(*int32)(unsafe.Add(a, uint32(q+4)))
	dh = int32(*(*uint8)(unsafe.Add(a, uint32(bs+87))))
	if dh&64 != 0 {
		goto aH
	}
	J = q
aI:
	di = *(*int32)(unsafe.Add(a, uint32(J+4)))
	dj = *(*int32)(unsafe.Add(a, uint32(di+84)))
	if -1 < dj {
		goto f
	}
	if -1 < bj {
		goto f
	}
	dk = *(*int32)(unsafe.Add(a, uint32(J+84)))
	if dk&1073741824 == 0 {
		goto f
	}
	dl = int32(*(*uint8)(unsafe.Add(a, uint32(v+87))))
	if dl&64 == 0 {
		goto f
	}
	dm = Fn2627(m, J, v)
	a = m.M
	V = dm
	goto i
ad:
	bp = *(*int32)(unsafe.Add(a, uint32(v+8)))
	if bp < 1 {
		s = ak
		goto b
	}
	am = v + 16
	bq = bp
aJ:
	df = *(*int32)(unsafe.Add(a, uint32(am)))
	dg = Fn4118(m, q, df)
	a = m.M
	if dg != 0 {
		goto aK
	}
	br = bq + -1
	if br == 0 {
		s = ak
		goto b
	}
	am = am + 4
	bq = br
	goto aJ
aK:
	V = 1
	goto i
f:
	s = base.B2i32(J == v)
	goto b
aH:
	J = bs
	goto aI
z:
	B = 1
	af = 0
	d4 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if d4 == af {
		e = af
		f = B
		g = u
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(b)+24))
	aH = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if aH == 0 {
		goto aL
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(F)))
	if b6 == 0 {
		goto aM
	}
	m.T0[b6].(func(*base.Module, int32))(m, aH)
	a = m.M
aM:
	d5 = *(*int32)(unsafe.Add(a, uint32(F)+4))
	if d5 == 0 {
		e = af
		f = B
		g = u
		goto a
	}
	Fn12726(m, aH)
	a = m.M
	e = af
	f = B
	g = u
	goto a
ag:
	dI = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if dI != 1 {
		goto w
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if dJ != 0 {
		goto w
	}
	bJ = b + 24
	goto ap
ae:
	ap = Fn12723(m, 72)
	a = m.M
	if ap == 0 {
		goto av
	}
	c = b + 32
	bC = *(*int32)(unsafe.Add(a, uint32(l2)))
	if bC < 0 {
		goto aN
	}
	bD = 3
aO:
	switch bD {
	default:
	case 1:
		goto aP
	case 2:
		goto aQ
	case 3:
		goto aR
	case 4:
		goto aS
	case 5:
		goto aT
	case 6:
		goto aU
	case 7:
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = -2147483648
d:
	bI = b + 80
	Fn10560(m, bI, b+32)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = -1
	dH = 0
	eA = *(*int64)(unsafe.Add(a, _consts[127]))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = eA
	eB = *(*int64)(unsafe.Add(a, _consts[128]))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = eB
	eC = *(*int64)(unsafe.Add(a, _consts[129]))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = eC
	eD = *(*int64)(unsafe.Add(a, _consts[130]))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = eD
	eE = *(*int64)(unsafe.Add(a, _consts[131]))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = eE
	base.MemoryCopy(m, ap, bI, int32(72))
	u = ap
	goto z
s:
	Fn8672(m, 19779544, 40, 19764436)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
am:
	Fn11405(m, n, n+8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
A:
	base.Wasm_trap_unreachable()
	for {
	}
ah:
	Fn10203(m, n+8, 17063712, 20103702, 20103736)
	a = m.M
	goto A
aj:
	ao = an + -8
	bz = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = bz + 1
	if bz <= -1 {
		goto A
	}
	K = ao
	goto ak
aW:
	*(*int32)(unsafe.Add(a, uint32(c))) = -2147483642
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = au
	goto d
B:
	base.Wasm_trap_unreachable()
	for {
	}
aX:
	Fn8633(m, 1, z)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aY:
	Fn8633(m, 4, X)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aV:
	av = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	bH = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(av))) = bH + 1
	if bH < 0 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = -2147483641
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = av
	goto d
aU:
	au = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	bG = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(au))) = bG + 1
	if 0 <= bG {
		goto aW
	}
	goto B
aT:
	bE = -1
	z = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	bF = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	dG = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if dG != bE {
		goto aZ
	}
	as = bF
	at = bE
C:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = z
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = as
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = at
	*(*int32)(unsafe.Add(a, uint32(c))) = -2147483643
	goto d
aS:
	*(*int32)(unsafe.Add(a, uint32(c))) = -2147483644
	eV = *(*float64)(unsafe.Add(a, uint32(l2)+8))
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = eV
	goto d
aR:
	dE = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+12)))
	W = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if W != 0 {
		goto a0
	}
	aq = 4
D:
	*(*uint8)(unsafe.Add(a, uint32(c)+12)) = uint8(dE)
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = W
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aq
	*(*int32)(unsafe.Add(a, uint32(c))) = W
	goto d
aQ:
	*(*int32)(unsafe.Add(a, uint32(c))) = -2147483646
	ez = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = ez
	goto d
aP:
	*(*int32)(unsafe.Add(a, uint32(c))) = -2147483647
	dD = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+4)))
	*(*uint8)(unsafe.Add(a, uint32(c)+4)) = uint8(dD)
	goto d
aN:
	bD = bC ^ -2147483648
	goto aO
a0:
	dF = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	X = W << 2
	Y = Fn12722(m, X)
	a = m.M
	if Y == 0 {
		goto aY
	}
	if X == 0 {
		aq = Y
		goto D
	}
	base.MemoryCopy(m, Y, dF, X)
	aq = Y
	goto D
aZ:
	if z == 0 {
		as = 1
		at = 0
		goto C
	}
	ar = Fn12722(m, z)
	a = m.M
	if ar == 0 {
		goto aX
	}
	if z == 0 {
		goto a1
	}
	base.MemoryCopy(m, ar, bF, z)
a1:
	as = ar
	at = z
	goto C
c:
	ab = t
	goto k
ar:
	bU = *(*int32)(unsafe.Add(a, uint32(r+4)))
	dR = int32(*(*uint8)(unsafe.Add(a, uint32(bU+87))))
	if dR&64 != 0 {
		goto a2
	}
	O = r
a3:
	dS = *(*int32)(unsafe.Add(a, uint32(O+4)))
	dT = *(*int32)(unsafe.Add(a, uint32(dS+84)))
	if -1 < dT {
		goto g
	}
	if -1 < bL {
		goto g
	}
	dU = *(*int32)(unsafe.Add(a, uint32(O+84)))
	if dU&1073741824 == 0 {
		goto g
	}
	dV = int32(*(*uint8)(unsafe.Add(a, uint32(k+87))))
	if dV&64 == 0 {
		goto g
	}
	dW = Fn2627(m, O, k)
	a = m.M
	ab = dW
	goto k
as:
	bR = *(*int32)(unsafe.Add(a, uint32(k+8)))
	if bR < 1 {
		t = ax
		goto c
	}
	az = k + 16
	bS = bR
a4:
	dP = *(*int32)(unsafe.Add(a, uint32(az)))
	dQ = Fn4118(m, r, dP)
	a = m.M
	if dQ != 0 {
		goto a5
	}
	bT = bS + -1
	if bT == 0 {
		t = ax
		goto c
	}
	az = az + 4
	bS = bT
	goto a4
a5:
	ab = 1
	goto k
g:
	t = base.B2i32(O == k)
	goto c
a2:
	O = bU
	goto a3
at:
	aA = Fn12723(m, 72)
	a = m.M
	if aA == 0 {
		goto au
	}
	d = b + 32
	bZ = *(*int32)(unsafe.Add(a, uint32(l2)))
	if bZ < 0 {
		goto a6
	}
	b0 = 3
a7:
	switch b0 {
	default:
	case 1:
		goto a8
	case 2:
		goto a9
	case 3:
		goto ba
	case 4:
		goto bb
	case 5:
		goto bc
	case 6:
		goto bd
	case 7:
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = -2147483648
e:
	b5 = b + 80
	Fn10560(m, b5, b+32)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = -1
	d3 = 0
	eJ = *(*int64)(unsafe.Add(a, _consts[132]))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = eJ
	eK = *(*int64)(unsafe.Add(a, _consts[133]))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = eK
	eL = *(*int64)(unsafe.Add(a, _consts[134]))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = eL
	eM = *(*int64)(unsafe.Add(a, _consts[135]))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = eM
	eN = *(*int64)(unsafe.Add(a, _consts[136]))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = eN
	base.MemoryCopy(m, aA, b5, int32(72))
	u = aA
	goto z
bf:
	*(*int32)(unsafe.Add(a, uint32(d))) = -2147483642
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = aF
	goto e
E:
	base.Wasm_trap_unreachable()
	for {
	}
bg:
	Fn8633(m, 1, A)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bh:
	Fn8633(m, 4, ad)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
be:
	aG = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	b4 = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = b4 + 1
	if b4 < 0 {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = -2147483641
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = aG
	goto e
bd:
	aF = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	b3 = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = b3 + 1
	if 0 <= b3 {
		goto bf
	}
	goto E
bc:
	b1 = -1
	A = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	b2 = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	d2 = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if d2 != b1 {
		goto bi
	}
	aD = b2
	aE = b1
F:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = A
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aD
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = aE
	*(*int32)(unsafe.Add(a, uint32(d))) = -2147483643
	goto e
bb:
	*(*int32)(unsafe.Add(a, uint32(d))) = -2147483644
	eW = *(*float64)(unsafe.Add(a, uint32(l2)+8))
	*(*float64)(unsafe.Add(a, uint32(d)+8)) = eW
	goto e
ba:
	d0 = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+12)))
	ac = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if ac != 0 {
		goto bj
	}
	aB = 4
G:
	*(*uint8)(unsafe.Add(a, uint32(d)+12)) = uint8(d0)
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = ac
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = aB
	*(*int32)(unsafe.Add(a, uint32(d))) = ac
	goto e
a9:
	*(*int32)(unsafe.Add(a, uint32(d))) = -2147483646
	eI = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = eI
	goto e
a8:
	*(*int32)(unsafe.Add(a, uint32(d))) = -2147483647
	dZ = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+4)))
	*(*uint8)(unsafe.Add(a, uint32(d)+4)) = uint8(dZ)
	goto e
a6:
	b0 = bZ ^ -2147483648
	goto a7
bj:
	d1 = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	ad = ac << 2
	ae = Fn12722(m, ad)
	a = m.M
	if ae == 0 {
		goto bh
	}
	if ad == 0 {
		aB = ae
		goto G
	}
	base.MemoryCopy(m, ae, d1, ad)
	aB = ae
	goto G
bi:
	if A == 0 {
		aD = 1
		aE = 0
		goto F
	}
	aC = Fn12722(m, A)
	a = m.M
	if aC == 0 {
		goto bg
	}
	if A == 0 {
		goto bk
	}
	base.MemoryCopy(m, aC, b2, A)
bk:
	aD = aC
	aE = A
	goto F
aL:
	P = 0
	d6 = *(*int32)(unsafe.Add(a, _consts[103]))
	if !(P < d6) {
		Fn8601(m, F)
		a = m.M
		e = P
		f = B
		g = u
		goto a
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < b7 {
		e = P
		f = B
		g = u
		goto a
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = b8
	if b8 != 0 {
		e = P
		f = B
		g = u
		goto a
	}
	Fn2144(m, F)
	a = m.M
	e = P
	f = B
	g = u
	goto a
}
func Fn10600(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var cW, D, cX, b, aV, aW, cY, cZ, aX, aY, c0, c1, ad, aZ, a0, a1 int32
	var a2, a3, y, a4, ae, a5, a6, a7, a8, a9, z, af, A, ba, bb, p int32
	var c2, bc, E, bd, c3, c4, be, bf, bg, bh, F, bi, c5, c6, ag, bj int32
	var ah, c7, c8, c9, da, bk, bl, c, bm, bn, bo, bp, bq, br, bs, bt int32
	var bu, bv, bw, e, f, db, dc, dd, G, v, de, df, ai, i, bx, by int32
	var dg, dh, H, di, I, J, aj, bz, q, bA, dj, ak, al, am, an, bB int32
	var ao, bC, bD, B, dk, k, ap, bE, bF, dl, dm, bG, dn, bH, bI, do int32
	var dp, dq, j, bJ, bK, dr, ds, K, dt, L, N, aq, bL, r, bM, du int32
	var ar, as, at, au, bN, av, bO, bP, dv, bQ, bR, O, s, dw, bS, P int32
	var bT, dx, dy, bU, bV, bW, bX, Q, bY, dz, dA, aw, bZ, ax, dB, dC int32
	var dD, dE, b0, b1, d, b2, b3, b4, b5, b6, b7, b8, b9, ca, cb, cc int32
	var g, h, dF, dG, dH, R, S, dI, dJ, ay, cd, ce, dK, dL, T, dM int32
	var U, V, az, cf, t, cg, dN, aA, aB, aC, aD, ch, aE, ci, cj, ck int32
	var cl, cm, cn, dO, dP, aF, co, cp, dQ, dR, W, dS, X, Y, aG, cq int32
	var u, cr, dT, aH, aI, aJ, aK, cs, aL, ct, cu, dU int32
	var l, aM, dV, cv, cw, cx, aN, aO, cy, n, aP, dW, cz, cA, cB, aQ int64
	var w, cC, cD, x, cE, cF, dX, cG, aR, dY, dZ, cH, cI, aS, cJ, d0 int64
	var d1, d2, d3, d4, d5, d6, d7, d8, d9, ea, eb, ec, ed, ee, ef, o int64
	var cK, cL, eg, cM, aT, eh, ei, cN, cO, aU, cP, ej, ek, el, em, en int64
	var eo, ep, eq int64
	var C, cQ, cR, Z, aa, ab, cS, ac, cT, cU, cV, er, es, et, eu float64
	_ = dU
	cW = l3
	D = l4
	cX = m.G0
	b = cX - 144
	m.G0 = b
	aV = *(*int32)(unsafe.Add(a, uint32(l1)))
	if aV < 0 {
		goto I
	}
	aW = 3
J:
	switch aW + -2 {
	case 0:
		goto K
	default:
	case 2:
		goto L
	case 3:
		goto M
	}
l:
	aF = Fn12723(m, 72)
	a = m.M
	if aF == 0 {
		goto N
	}
	co = *(*int32)(unsafe.Add(a, uint32(l1)))
	if co < 0 {
		goto O
	}
	cp = 3
P:
	switch cp {
	default:
	case 1:
		goto Q
	case 2:
		goto R
	case 3:
		goto S
	case 4:
		goto T
	case 5:
		goto U
	case 6:
		goto V
	case 7:
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = -2147483648
c:
	cu = b + 56
	Fn10560(m, cu, b)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = -1
	dU = 0
	em = *(*int64)(unsafe.Add(a, _consts[137]))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = em
	en = *(*int64)(unsafe.Add(a, _consts[138]))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = en
	eo = *(*int64)(unsafe.Add(a, _consts[139]))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = eo
	ep = *(*int64)(unsafe.Add(a, _consts[140]))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ep
	eq = *(*int64)(unsafe.Add(a, _consts[141]))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = eq
	base.MemoryCopy(m, aF, cu, int32(72))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aF
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
g:
	m.G0 = b + 144
	return
N:
	Fn11121(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
X:
	Fn11121(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	ek = int64(*(*uint32)(unsafe.Add(a, uint32(b)+60)))
	ck = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+24)) = uint8(ck)
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = O
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = ck
	*(*int64)(unsafe.Add(a, uint32(l0))) = 8589934591
	cl = 3600
	cm = base.I32_div_u_s(R, cl)
	cn = 60
	dO = base.I32_div_u_s((R-cm*cl)&65535, cn)
	dP = base.I32_rem_u_s(R, cn)
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = ek<<32 | base.I64_extend_i32_u(cm|dO<<8&65280|dP<<16)
	goto g
j:
	dI = *(*int32)(unsafe.Add(a, uint32(S<<2)+uint32(_consts[142])))
	dJ = int32(*(*uint8)(unsafe.Add(a, uint32(S)+uint32(_consts[143]))))
	ay = Fn12723(m, 72)
	a = m.M
	if ay == 0 {
		goto X
	}
	cd = *(*int32)(unsafe.Add(a, uint32(l1)))
	if cd < 0 {
		goto Z
	}
	ce = 3
aa:
	switch ce {
	default:
	case 1:
		goto ab
	case 2:
		goto ac
	case 3:
		goto ad
	case 4:
		goto ae
	case 5:
		goto af
	case 6:
		goto ag
	case 7:
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = -2147483648
d:
	cj = b + 56
	Fn10560(m, cj, b)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = -1
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = dJ
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = dI
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = -2147483575
	base.MemoryCopy(m, ay, cj, int32(72))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = ay
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	goto g
h:
	s = b + 56
	if o < -62167219200 {
		goto ai
	}
	if 253402300799 < o {
		goto aj
	}
	cK = o + 62167219200
	cL = base.I64_div_u_s(cK, int64(31536000))
	eg = base.I64_div_u_s(cK, int64(86400))
	if o < -62135683200 {
		cN = 0
		goto ak
	}
	cM = -1
	aT = cL + cM
	eh = base.I64_div_u_s(aT, int64(100))
	ei = base.I64_div_u_s(aT, int64(400))
	cN = int64(uint64(aT)>>2) - eh + ei ^ cM
ak:
	dw = base.I32_rem_u_s(base.I32_wrap_i64(eg), int32(365))
	bS = base.I32_wrap_i64(cN + base.I64_extend_i32_u(dw))
	P = base.I32_wrap_i64(cL)
	bT = P & 65535
	dx = base.I32_rem_u_s(bT, int32(100))
	if dx == 0 {
		goto al
	}
	bU = P & 3
am:
	bV = bS + 1
	if 32767 <= uint32(bS&65535) {
		goto an
	}
	b0 = base.B2i32(bU == 0)
	b1 = P
	d = bV
ao:
	if b0 != 0 {
		goto ap
	}
	b2 = d & 65535
	if uint32(b2) < 32 {
		goto aq
	}
	if uint32(b2) < 60 {
		goto ar
	}
	b3 = d & 65535
	if uint32(b3) < 91 {
		goto as
	}
	if uint32(b3) < 121 {
		goto at
	}
	b4 = d & 65535
	if uint32(b4) < 152 {
		goto au
	}
	if uint32(b4) < 182 {
		goto av
	}
	b5 = d & 65535
	if uint32(b5) < 213 {
		goto aw
	}
	if uint32(b5) < 244 {
		goto ax
	}
	b6 = d & 65535
	if uint32(b6) < 274 {
		goto ay
	}
	if uint32(b6) < 305 {
		goto az
	}
	if uint32(d&65535) < 335 {
		goto aA
	}
	g = 786432
	h = d + -78
a:
	cO = 86400
	aU = base.I64_rem_s(o, cO)
	if aU < 0 {
		goto aB
	}
	cP = aU
aC:
	*(*uint32)(unsafe.Add(a, uint32(s)+8)) = uint32(cP)
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = h<<24 | g | b1&65535
	dF = 0
	*(*uint8)(unsafe.Add(a, uint32(s))) = uint8(dF)
m:
	dG = int32(*(*uint8)(unsafe.Add(a, uint32(b)+56)))
	if dG == 0 {
		goto aD
	}
	dH = int32(*(*uint8)(unsafe.Add(a, uint32(b)+57)))
	S = dH
	goto j
aE:
	Fn11121(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aF:
	bQ = 1000000
	bR = base.I32_div_u_s(y, bQ)
	O = y - bR*bQ
	o = aO + base.I64_extend_i32_u(bR)
	goto h
aG:
	ee = *(*int64)(unsafe.Add(a, uint32(b)+4))
	ef = *(*int64)(unsafe.Add(a, uint32(b)+12))
	dv = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+24)) = uint8(dv)
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = ef
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ee
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aX
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto g
aH:
	j = b + 128
	bJ = *(*int32)(unsafe.Add(a, uint32(l1)))
	if bJ < 0 {
		goto aI
	}
	bK = 3
aJ:
	switch bK {
	default:
	case 1:
		goto aK
	case 2:
		goto aL
	case 3:
		goto aM
	case 4:
		goto aN
	case 5:
		goto aO
	case 6:
		goto aP
	case 7:
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = -2147483648
e:
	bP = b + 56
	Fn10560(m, bP, b+128)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = -1
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = c1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c0
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = -2147483575
	base.MemoryCopy(m, ad, bP, int32(72))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = ad
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	goto g
L:
	if l2 != 0 {
		goto l
	}
	C = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	if base.F64_ne(C, C) != 0 {
		goto aR
	}
	cQ = base.F64_floor(C)
	if D&255 == 2 {
		goto aS
	}
	a4 = D
aT:
	ae = a4 & 255
	if ae == 1 {
		goto aU
	}
	cR = float64(1e+06)
aV:
	Z = base.F64_mul(base.F64_sub(C, cQ), cR)
	cy = base.I64_reinterpret_f64(Z)
	a5 = base.I32_wrap_i64(int64(uint64(cy)>>52)) & 2047
	if 1074 < uint32(a5) {
		cU = Z
		goto n
	}
	if 1021 < uint32(a5) {
		goto aW
	}
	cV = base.F64_mul(Z, float64(0))
aX:
	n = base.I64_trunc_sat_f64_s(cQ)
	switch ae {
	default:
		z = ae
		w = n
	case 1:
		goto aY
	case 2:
		goto aZ
	}
k:
	af = 39
	A = z + base.I32_trunc_sat_f64_u(cV)
	if uint32(A) < uint32(z) {
		v = af
		goto i
	}
	if 1000000 <= uint32(A) {
		goto a0
	}
	bb = A
	x = w
a1:
	p = b + 56
	if x < -62167219200 {
		goto a2
	}
	if 253402300799 < x {
		goto a3
	}
	cE = x + 62167219200
	cF = base.I64_div_u_s(cE, int64(31536000))
	dX = base.I64_div_u_s(cE, int64(86400))
	if x < -62135683200 {
		cH = 0
		goto a4
	}
	cG = -1
	aR = cF + cG
	dY = base.I64_div_u_s(aR, int64(100))
	dZ = base.I64_div_u_s(aR, int64(400))
	cH = int64(uint64(aR)>>2) - dY + dZ ^ cG
a4:
	c2 = base.I32_rem_u_s(base.I32_wrap_i64(dX), int32(365))
	bc = base.I32_wrap_i64(cH + base.I64_extend_i32_u(c2))
	E = base.I32_wrap_i64(cF)
	bd = E & 65535
	c3 = base.I32_rem_u_s(bd, int32(100))
	if c3 == 0 {
		goto a5
	}
	be = E & 3
a6:
	bf = bc + 1
	if 32767 <= uint32(bc&65535) {
		goto a7
	}
	bk = base.B2i32(be == 0)
	bl = E
	c = bf
a8:
	if bk != 0 {
		goto a9
	}
	bm = c & 65535
	if uint32(bm) < 32 {
		goto ba
	}
	if uint32(bm) < 60 {
		goto bb
	}
	bn = c & 65535
	if uint32(bn) < 91 {
		goto bc
	}
	if uint32(bn) < 121 {
		goto bd
	}
	bo = c & 65535
	if uint32(bo) < 152 {
		goto be
	}
	if uint32(bo) < 182 {
		goto bf
	}
	bp = c & 65535
	if uint32(bp) < 213 {
		goto bg
	}
	if uint32(bp) < 244 {
		goto bh
	}
	bq = c & 65535
	if uint32(bq) < 274 {
		goto bi
	}
	if uint32(bq) < 305 {
		goto bj
	}
	if uint32(c&65535) < 335 {
		goto bk
	}
	e = 786432
	f = c + -78
b:
	cI = 86400
	aS = base.I64_rem_s(x, cI)
	if aS < 0 {
		goto bl
	}
	cJ = aS
bm:
	*(*uint32)(unsafe.Add(a, uint32(p)+8)) = uint32(cJ)
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = f<<24 | e | bl&65535
	db = 0
	*(*uint8)(unsafe.Add(a, uint32(p))) = uint8(db)
o:
	dc = int32(*(*uint8)(unsafe.Add(a, uint32(b)+56)))
	if dc == 0 {
		goto bn
	}
	dd = int32(*(*uint8)(unsafe.Add(a, uint32(b)+57)))
	v = dd
i:
	de = *(*int32)(unsafe.Add(a, uint32(v<<2)+uint32(_consts[144])))
	df = int32(*(*uint8)(unsafe.Add(a, uint32(v)+uint32(_consts[145]))))
	ai = Fn12723(m, 72)
	a = m.M
	if ai == 0 {
		goto aE
	}
	i = b + 128
	bx = *(*int32)(unsafe.Add(a, uint32(l1)))
	if bx < 0 {
		goto bo
	}
	by = 3
bp:
	switch by {
	default:
	case 1:
		goto bq
	case 2:
		goto br
	case 3:
		goto bs
	case 4:
		goto bt
	case 5:
		goto bu
	case 6:
		goto bv
	case 7:
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = -2147483648
f:
	bD = b + 56
	Fn10560(m, bD, b+128)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = -1
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = df
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = de
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = -2147483575
	base.MemoryCopy(m, ai, bD, int32(72))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ai
	*(*int64)(unsafe.Add(a, uint32(b))) = 4294967296
bx:
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = d6
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = d7
	d8 = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = d8
	d9 = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = d9
	ea = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ea
	goto g
by:
	l = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	aZ = D & 255
	switch aZ {
	default:
		O = aZ
		o = l
		goto h
	case 1:
		goto bz
	case 2:
		goto bA
	}
M:
	cY = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	cZ = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*uint8)(unsafe.Add(a, uint32(b)+48)) = uint8(cW)
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+52)) = uint8(D)
	Fn10160(m, b, cZ, cY, b+40)
	a = m.M
	aX = *(*int32)(unsafe.Add(a, uint32(b)))
	if aX != 2 {
		goto aG
	}
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	c0 = *(*int32)(unsafe.Add(a, uint32(aY<<2)+uint32(_consts[146])))
	c1 = int32(*(*uint8)(unsafe.Add(a, uint32(aY)+uint32(_consts[147]))))
	ad = Fn12723(m, 72)
	a = m.M
	if ad != 0 {
		goto aH
	}
	Fn11121(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
K:
	if l2 == 0 {
		goto by
	}
	goto l
I:
	aW = aV ^ -2147483648
	goto J
p:
	if 999999 < uint32(y) {
		goto aF
	}
	O = y
	o = aO
	goto h
bA:
	if -1 < l {
		cv = l
		goto q
	}
	if l != int64(-9223372036854775807-1) {
		goto bB
	}
	S = 37
	goto j
bz:
	aM = base.I64_rem_s(l, int64(1000))
	a0 = base.I32_wrap_i64(aM) * 1000
	if aM < 0 {
		goto bC
	}
	a1 = a0
bD:
	dV = base.I64_div_s(l, int64(1000))
	y = a1
	aO = aM>>63 + dV
	goto p
bC:
	a1 = a0 + 1000000
	goto bD
q:
	if uint64(cv) < 20000000001 {
		O = 0
		o = l
		goto h
	}
	cw = 1000
	cx = base.I64_div_s(l, cw)
	aN = l - cx*cw
	a2 = base.I32_wrap_i64(aN) * 1000
	if aN < 0 {
		goto bE
	}
	a3 = a2
bF:
	y = a3
	aO = aN>>63 + cx
	goto p
bB:
	cv = 0 - l
	goto q
bE:
	a3 = a2 + 1000000
	goto bF
r:
	dp = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = dp
	eb = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = eb
	ec = *(*int64)(unsafe.Add(a, uint32(b)+4))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = ec
	dq = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+24)) = uint8(dq)
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto g
bG:
	dm = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = dm
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bb
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(b))) = 8589934591
	bG = 60
	dn = base.I32_rem_u_s(G, bG)
	*(*uint8)(unsafe.Add(a, uint32(b)+18)) = uint8(dn)
	bH = 3600
	bI = base.I32_div_u_s(G, bH)
	*(*uint8)(unsafe.Add(a, uint32(b)+16)) = uint8(bI)
	do = base.I32_div_u_s((G-bI*bH)&65535, bG)
	*(*uint8)(unsafe.Add(a, uint32(b)+17)) = uint8(do)
	goto r
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 19579394
	*(*int64)(unsafe.Add(a, uint32(b)+68)) = 24
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = -2147483575
	B = b + 56
	dk = m.G0
	k = dk - 96
	m.G0 = k
	ap = Fn12722(m, 72)
	a = m.M
	if ap != 0 {
		goto bH
	}
	Fn8571(m, 8, 72)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aS:
	a4 = base.F64_gt(base.F64_abs(C), float64(2e+10))
	goto aT
aU:
	cR = float64(1000)
	goto aV
n:
	cV = cU
	goto aX
aW:
	aa = base.F64_abs(Z)
	ab = base.F64_sub(base.F64_add(base.F64_add(aa, float64(4.503599627370496e+15)), float64(-4.503599627370496e+15)), aa)
	if base.F64_gt(ab, float64(0.5)) == 0 {
		goto bI
	}
	ac = base.F64_add(base.F64_add(aa, ab), float64(-1))
s:
	if cy < 0 {
		goto bJ
	}
	cT = ac
bK:
	cU = cT
	goto n
bI:
	cS = base.F64_add(aa, ab)
	if base.F64_le(ab, float64(-0.5)) == 0 {
		ac = cS
		goto s
	}
	ac = base.F64_add(cS, float64(1))
	goto s
bJ:
	cT = base.F64_neg(ac)
	goto bK
aZ:
	if -1 < n {
		cz = n
		goto t
	}
	if n != int64(-9223372036854775807-1) {
		goto bL
	}
	v = 37
	goto i
aY:
	aP = base.I64_rem_s(n, int64(1000))
	a6 = base.I32_wrap_i64(aP) * 1000
	if aP < 0 {
		goto bM
	}
	a7 = a6
bN:
	dW = base.I64_div_s(n, int64(1000))
	z = a7
	w = aP>>63 + dW
	goto k
bM:
	a7 = a6 + 1000000
	goto bN
t:
	if uint64(cz) < 20000000001 {
		z = 0
		w = n
		goto k
	}
	cA = 1000
	cB = base.I64_div_s(n, cA)
	aQ = n - cB*cA
	a8 = base.I32_wrap_i64(aQ) * 1000
	if aQ < 0 {
		goto bO
	}
	a9 = a8
bP:
	z = a9
	w = aQ>>63 + cB
	goto k
bL:
	cz = 0 - n
	goto t
bO:
	a9 = a8 + 1000000
	goto bP
a0:
	ba = base.I32_div_u_s(A, int32(1000000))
	cC = base.I64_extend_i32_u(ba)
	cD = w + cC
	if base.B2i32(cC < 0)^base.B2i32(cD < w) != 0 {
		v = af
		goto i
	}
	bb = A - ba*1000000
	x = cD
	goto a1
a3:
	c9 = 38
	*(*uint8)(unsafe.Add(a, uint32(p)+1)) = uint8(c9)
	da = 1
	*(*uint8)(unsafe.Add(a, uint32(p))) = uint8(da)
	goto o
a2:
	c7 = 37
	*(*uint8)(unsafe.Add(a, uint32(p)+1)) = uint8(c7)
	c8 = 1
	*(*uint8)(unsafe.Add(a, uint32(p))) = uint8(c8)
	goto o
a5:
	c4 = base.I32_rem_u_s(bd, int32(400))
	be = c4
	goto a6
a7:
	bg = E
	bh = bf
bQ:
	F = bg + -1
	bi = F & 65535
	c5 = base.I32_rem_u_s(bi, int32(100))
	if c5 == 0 {
		goto bR
	}
	ag = F & 3
bS:
	if ag != 0 {
		goto bT
	}
	bj = 366
bU:
	ah = base.I32_extend16_s(bj + bh)
	if ah < 1 {
		bg = F
		bh = ah
		goto bQ
	}
	bk = base.B2i32(ag == 0)
	bl = F
	c = ah
	goto a8
bR:
	c6 = base.I32_rem_u_s(bi, int32(400))
	ag = c6
	goto bS
bT:
	bj = 365
	goto bU
bV:
	e = 655360
	f = c + -18
	goto b
bW:
	e = 589824
	f = c + 12
	goto b
bX:
	e = 524288
	f = c + 43
	goto b
bY:
	e = 458752
	f = c + 74
	goto b
bZ:
	e = 393216
	f = c + 104
	goto b
b0:
	e = 327680
	f = c + -121
	goto b
b1:
	e = 262144
	f = c + -91
	goto b
b2:
	e = 196608
	f = c + -60
	goto b
b3:
	e = 131072
	f = c + -31
	goto b
b4:
	e = 65536
	f = c
	goto b
bj:
	e = 655360
	f = c + -17
	goto b
bi:
	e = 589824
	f = c + 13
	goto b
bh:
	e = 524288
	f = c + 44
	goto b
bg:
	e = 458752
	f = c + 75
	goto b
bf:
	e = 393216
	f = c + 105
	goto b
be:
	e = 327680
	f = c + -120
	goto b
bd:
	e = 262144
	f = c + -90
	goto b
bc:
	e = 196608
	f = c + -59
	goto b
bb:
	e = 131072
	f = c + -31
	goto b
ba:
	e = 65536
	f = c
	goto b
u:
	e = 720896
	f = bw
	goto b
a9:
	br = c & 65535
	if uint32(br) < 32 {
		goto b4
	}
	if uint32(br) < 61 {
		goto b3
	}
	bs = c & 65535
	if uint32(bs) < 92 {
		goto b2
	}
	if uint32(bs) < 122 {
		goto b1
	}
	bt = c & 65535
	if uint32(bt) < 153 {
		goto b0
	}
	if uint32(bt) < 183 {
		goto bZ
	}
	bu = c & 65535
	if uint32(bu) < 214 {
		goto bY
	}
	if uint32(bu) < 245 {
		goto bX
	}
	bv = c & 65535
	if uint32(bv) < 275 {
		goto bW
	}
	if uint32(bv) < 306 {
		goto bV
	}
	if uint32(c&65535) < 336 {
		goto b5
	}
	e = 786432
	f = c + -79
	goto b
bk:
	bw = c + -48
	goto u
b5:
	bw = c + -49
	goto u
bl:
	cJ = aS + cI
	goto bm
bn:
	G = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if uint32(G) < 86400 {
		goto bG
	}
	v = af
	goto i
b6:
	*(*int32)(unsafe.Add(a, uint32(i))) = -2147483642
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = an
	goto f
v:
	base.Wasm_trap_unreachable()
	for {
	}
b7:
	Fn8633(m, 1, q)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b8:
	Fn8633(m, 4, I)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bw:
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bC = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = bC + 1
	if bC < 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = -2147483641
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = ao
	goto f
bv:
	an = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bB = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(an))) = bB + 1
	if 0 <= bB {
		goto b6
	}
	goto v
bu:
	bz = -1
	q = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	bA = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	dj = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if dj != bz {
		goto b9
	}
	al = bA
	am = bz
w:
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = al
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = am
	*(*int32)(unsafe.Add(a, uint32(i))) = -2147483643
	goto f
bt:
	*(*int32)(unsafe.Add(a, uint32(i))) = -2147483644
	er = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	*(*float64)(unsafe.Add(a, uint32(i)+8)) = er
	goto f
bs:
	dh = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+12)))
	H = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if H != 0 {
		goto ca
	}
	aj = 4
x:
	*(*uint8)(unsafe.Add(a, uint32(i)+12)) = uint8(dh)
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = H
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = aj
	*(*int32)(unsafe.Add(a, uint32(i))) = H
	goto f
br:
	*(*int32)(unsafe.Add(a, uint32(i))) = -2147483646
	d0 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = d0
	goto f
bq:
	*(*int32)(unsafe.Add(a, uint32(i))) = -2147483647
	dg = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	*(*uint8)(unsafe.Add(a, uint32(i)+4)) = uint8(dg)
	goto f
bo:
	by = bx ^ -2147483648
	goto bp
ca:
	di = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	I = H << 2
	J = Fn12722(m, I)
	a = m.M
	if J == 0 {
		goto b8
	}
	if I == 0 {
		aj = J
		goto x
	}
	base.MemoryCopy(m, J, di, I)
	aj = J
	goto x
b9:
	if q == 0 {
		al = 1
		am = 0
		goto w
	}
	ak = Fn12722(m, q)
	a = m.M
	if ak == 0 {
		goto b7
	}
	if q == 0 {
		goto cb
	}
	base.MemoryCopy(m, ak, bA, q)
cb:
	al = ak
	am = q
	goto w
cc:
	dl = *(*int32)(unsafe.Add(a, uint32(b)))
	if dl == -1 {
		goto r
	}
	goto bx
bH:
	bE = k + 80
	Fn10559(m, bE, l1)
	a = m.M
	bF = k + 8
	Fn10560(m, bF, bE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+64)) = -1
	d1 = *(*int64)(unsafe.Add(a, uint32(B)))
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = d1
	d2 = *(*int64)(unsafe.Add(a, uint32(B)+8))
	*(*int64)(unsafe.Add(a, uint32(k)+32)) = d2
	d3 = *(*int64)(unsafe.Add(a, uint32(B)+16))
	*(*int64)(unsafe.Add(a, uint32(k)+40)) = d3
	d4 = *(*int64)(unsafe.Add(a, uint32(B)+24))
	*(*int64)(unsafe.Add(a, uint32(k)+48)) = d4
	d5 = *(*int64)(unsafe.Add(a, uint32(B)+32))
	*(*int64)(unsafe.Add(a, uint32(k)+56)) = d5
	base.MemoryCopy(m, ap, bF, int32(72))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ap
	*(*int64)(unsafe.Add(a, uint32(b))) = 4294967296
	m.G0 = k + 96
	goto cc
cd:
	*(*int32)(unsafe.Add(a, uint32(j))) = -2147483642
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = au
	goto e
y:
	base.Wasm_trap_unreachable()
	for {
	}
ce:
	Fn8633(m, 1, r)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cf:
	Fn8633(m, 4, L)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aQ:
	av = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bO = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(av))) = bO + 1
	if bO < 0 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = -2147483641
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = av
	goto e
aP:
	au = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bN = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(au))) = bN + 1
	if 0 <= bN {
		goto cd
	}
	goto y
aO:
	bL = -1
	r = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	bM = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	du = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if du != bL {
		goto cg
	}
	as = bM
	at = bL
z:
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = as
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = at
	*(*int32)(unsafe.Add(a, uint32(j))) = -2147483643
	goto e
aN:
	*(*int32)(unsafe.Add(a, uint32(j))) = -2147483644
	es = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	*(*float64)(unsafe.Add(a, uint32(j)+8)) = es
	goto e
aM:
	ds = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+12)))
	K = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if K != 0 {
		goto ch
	}
	aq = 4
A:
	*(*uint8)(unsafe.Add(a, uint32(j)+12)) = uint8(ds)
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = K
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = aq
	*(*int32)(unsafe.Add(a, uint32(j))) = K
	goto e
aL:
	*(*int32)(unsafe.Add(a, uint32(j))) = -2147483646
	ed = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = ed
	goto e
aK:
	*(*int32)(unsafe.Add(a, uint32(j))) = -2147483647
	dr = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	*(*uint8)(unsafe.Add(a, uint32(j)+4)) = uint8(dr)
	goto e
aI:
	bK = bJ ^ -2147483648
	goto aJ
ch:
	dt = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	L = K << 2
	N = Fn12722(m, L)
	a = m.M
	if N == 0 {
		goto cf
	}
	if L == 0 {
		aq = N
		goto A
	}
	base.MemoryCopy(m, N, dt, L)
	aq = N
	goto A
cg:
	if r == 0 {
		as = 1
		at = 0
		goto z
	}
	ar = Fn12722(m, r)
	a = m.M
	if ar == 0 {
		goto ce
	}
	if r == 0 {
		goto ci
	}
	base.MemoryCopy(m, ar, bM, r)
ci:
	as = ar
	at = r
	goto z
aj:
	dD = 38
	*(*uint8)(unsafe.Add(a, uint32(s)+1)) = uint8(dD)
	dE = 1
	*(*uint8)(unsafe.Add(a, uint32(s))) = uint8(dE)
	goto m
ai:
	dB = 37
	*(*uint8)(unsafe.Add(a, uint32(s)+1)) = uint8(dB)
	dC = 1
	*(*uint8)(unsafe.Add(a, uint32(s))) = uint8(dC)
	goto m
al:
	dy = base.I32_rem_u_s(bT, int32(400))
	bU = dy
	goto am
an:
	bW = P
	bX = bV
cj:
	Q = bW + -1
	bY = Q & 65535
	dz = base.I32_rem_u_s(bY, int32(100))
	if dz == 0 {
		goto ck
	}
	aw = Q & 3
cl:
	if aw != 0 {
		goto cm
	}
	bZ = 366
cn:
	ax = base.I32_extend16_s(bZ + bX)
	if ax < 1 {
		bW = Q
		bX = ax
		goto cj
	}
	b0 = base.B2i32(aw == 0)
	b1 = Q
	d = ax
	goto ao
ck:
	dA = base.I32_rem_u_s(bY, int32(400))
	aw = dA
	goto cl
cm:
	bZ = 365
	goto cn
co:
	g = 655360
	h = d + -18
	goto a
cp:
	g = 589824
	h = d + 12
	goto a
cq:
	g = 524288
	h = d + 43
	goto a
cr:
	g = 458752
	h = d + 74
	goto a
cs:
	g = 393216
	h = d + 104
	goto a
ct:
	g = 327680
	h = d + -121
	goto a
cu:
	g = 262144
	h = d + -91
	goto a
cv:
	g = 196608
	h = d + -60
	goto a
cw:
	g = 131072
	h = d + -31
	goto a
cx:
	g = 65536
	h = d
	goto a
az:
	g = 655360
	h = d + -17
	goto a
ay:
	g = 589824
	h = d + 13
	goto a
ax:
	g = 524288
	h = d + 44
	goto a
aw:
	g = 458752
	h = d + 75
	goto a
av:
	g = 393216
	h = d + 105
	goto a
au:
	g = 327680
	h = d + -120
	goto a
at:
	g = 262144
	h = d + -90
	goto a
as:
	g = 196608
	h = d + -59
	goto a
ar:
	g = 131072
	h = d + -31
	goto a
aq:
	g = 65536
	h = d
	goto a
B:
	g = 720896
	h = cc
	goto a
ap:
	b7 = d & 65535
	if uint32(b7) < 32 {
		goto cx
	}
	if uint32(b7) < 61 {
		goto cw
	}
	b8 = d & 65535
	if uint32(b8) < 92 {
		goto cv
	}
	if uint32(b8) < 122 {
		goto cu
	}
	b9 = d & 65535
	if uint32(b9) < 153 {
		goto ct
	}
	if uint32(b9) < 183 {
		goto cs
	}
	ca = d & 65535
	if uint32(ca) < 214 {
		goto cr
	}
	if uint32(ca) < 245 {
		goto cq
	}
	cb = d & 65535
	if uint32(cb) < 275 {
		goto cp
	}
	if uint32(cb) < 306 {
		goto co
	}
	if uint32(d&65535) < 336 {
		goto cy
	}
	g = 786432
	h = d + -79
	goto a
aA:
	cc = d + -48
	goto B
cy:
	cc = d + -49
	goto B
aB:
	cP = aU + cO
	goto aC
aD:
	R = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if uint32(R) < 86400 {
		goto Y
	}
	S = 39
	goto j
cz:
	*(*int32)(unsafe.Add(a, uint32(b))) = -2147483642
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aD
	goto d
C:
	base.Wasm_trap_unreachable()
	for {
	}
cA:
	Fn8633(m, 1, t)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cB:
	Fn8633(m, 4, U)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ah:
	aE = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ci = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = ci + 1
	if ci < 0 {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = -2147483641
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aE
	goto d
ag:
	aD = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ch = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = ch + 1
	if 0 <= ch {
		goto cz
	}
	goto C
af:
	cf = -1
	t = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	cg = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	dN = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if dN != cf {
		goto cC
	}
	aB = cg
	aC = cf
D:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aC
	*(*int32)(unsafe.Add(a, uint32(b))) = -2147483643
	goto d
ae:
	*(*int32)(unsafe.Add(a, uint32(b))) = -2147483644
	et = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+8)) = et
	goto d
ad:
	dL = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+12)))
	T = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if T != 0 {
		goto cD
	}
	az = 4
E:
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(dL)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = az
	*(*int32)(unsafe.Add(a, uint32(b))) = T
	goto d
ac:
	*(*int32)(unsafe.Add(a, uint32(b))) = -2147483646
	ej = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ej
	goto d
ab:
	*(*int32)(unsafe.Add(a, uint32(b))) = -2147483647
	dK = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	*(*uint8)(unsafe.Add(a, uint32(b)+4)) = uint8(dK)
	goto d
Z:
	ce = cd ^ -2147483648
	goto aa
cD:
	dM = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	U = T << 2
	V = Fn12722(m, U)
	a = m.M
	if V == 0 {
		goto cB
	}
	if U == 0 {
		az = V
		goto E
	}
	base.MemoryCopy(m, V, dM, U)
	az = V
	goto E
cC:
	if t == 0 {
		aB = 1
		aC = 0
		goto D
	}
	aA = Fn12722(m, t)
	a = m.M
	if aA == 0 {
		goto cA
	}
	if t == 0 {
		goto cE
	}
	base.MemoryCopy(m, aA, cg, t)
cE:
	aB = aA
	aC = t
	goto D
cF:
	*(*int32)(unsafe.Add(a, uint32(b))) = -2147483642
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aK
	goto c
F:
	base.Wasm_trap_unreachable()
	for {
	}
cG:
	Fn8633(m, 1, u)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cH:
	Fn8633(m, 4, X)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
W:
	aL = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ct = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = ct + 1
	if ct < 0 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = -2147483641
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aL
	goto c
V:
	aK = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cs = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = cs + 1
	if 0 <= cs {
		goto cF
	}
	goto F
U:
	cq = -1
	u = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	cr = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	dT = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if dT != cq {
		goto cI
	}
	aI = cr
	aJ = cq
G:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aI
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aJ
	*(*int32)(unsafe.Add(a, uint32(b))) = -2147483643
	goto c
T:
	*(*int32)(unsafe.Add(a, uint32(b))) = -2147483644
	eu = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+8)) = eu
	goto c
S:
	dR = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+12)))
	W = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if W != 0 {
		goto cJ
	}
	aG = 4
H:
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(dR)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = W
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aG
	*(*int32)(unsafe.Add(a, uint32(b))) = W
	goto c
R:
	*(*int32)(unsafe.Add(a, uint32(b))) = -2147483646
	el = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = el
	goto c
Q:
	*(*int32)(unsafe.Add(a, uint32(b))) = -2147483647
	dQ = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	*(*uint8)(unsafe.Add(a, uint32(b)+4)) = uint8(dQ)
	goto c
O:
	cp = co ^ -2147483648
	goto P
cJ:
	dS = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	X = W << 2
	Y = Fn12722(m, X)
	a = m.M
	if Y == 0 {
		goto cH
	}
	if X == 0 {
		aG = Y
		goto H
	}
	base.MemoryCopy(m, Y, dS, X)
	aG = Y
	goto H
cI:
	if u == 0 {
		aI = 1
		aJ = 0
		goto G
	}
	aH = Fn12722(m, u)
	a = m.M
	if aH == 0 {
		goto cG
	}
	if u == 0 {
		goto cK
	}
	base.MemoryCopy(m, aH, cr, u)
cK:
	aI = aH
	aJ = u
	goto G
}
func Fn10628(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var am, b, an, ao, ap, aq, t, ar, as, at, au, av, i, u, v, aw int32
	var ax, ay, s, w, az, j, e, n, aA, aB, x, y, z, f, A, aC int32
	var g, aD, B, aE, aF, d, C, D, aG, E, aH, F, aI, G, aJ, H int32
	var aK, aL, I, aM, J, aN, aO, K, o, aP, aQ, aR, aS, k, L, N int32
	var aT, aU, aV, aW, p, O, aX, P, c, aY, l, q, Q, r, aZ, h int32
	var a0, a1, a2, a3, R, S, a4, T, a5, U, a6, a7, a8, V, W, a9 int32
	var ba, X, Y int32
	var Z, aa, ab, ac, bb, bc, bd, be, bf, bg, bh, bi, bj, bk, bl, bm int64
	var bn, bo, bp, bq, br, bs, bt, bu, ad, ae, af, ag, ah, bv, bw, bx int64
	var by, bz, bA, bB, bC, bD, bE, bF, bG, bH, bI, bJ, bK, bL, bM, bN int64
	var bO, bP, bQ, bR, ai, aj, ak, al, bS, bT, bU, bV, bW, bX, bY, bZ int64
	var b0 int64
	_, _ = aA, aB
	am = m.G0
	b = am - 240
	m.G0 = b
	an = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+12)))
	if an != 2 {
		goto f
	}
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+13)))
	if ao != 1 {
		goto f
	}
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+36)))
	if ap&1 != 0 {
		goto k
	}
f:
	aq = *(*int32)(unsafe.Add(a, uint32(l4)+28))
	if aq != 0 {
		goto l
	}
	t = 0
m:
	Fn9153(m, b+128, l1+12, t)
	a = m.M
	ar = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if ar == 0 {
		goto n
	}
	Z = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ac
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+132)) = ac
	bb = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+140)) = ab
	bc = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+148)) = aa
	bd = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+156)) = Z
	be = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = be
	as = *(*int32)(unsafe.Add(a, uint32(b)+160))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = as
a:
	m.G0 = b + 240
	return
b:
	if A == 0 {
		goto a
	}
	a9 = 0
	ba = *(*int32)(unsafe.Add(a, _consts[103]))
	if a9 < ba {
		goto o
	}
	Fn8601(m, f)
	a = m.M
	goto a
p:
	a4 = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	Fn10267(m, b+56, a4+8, b+52, l4)
	a = m.M
	T = *(*int32)(unsafe.Add(a, uint32(b)+56))
	switch T + 1 {
	case 0:
		goto q
	default:
	case 4:
		U = T
		goto g
	}
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+30)))
	if a5 == 1 {
		U = 2
		goto g
	}
	if l2 == 0 {
		goto r
	}
	Fn10424(m, l0, b+56, l2, l3)
	a = m.M
c:
	a7 = 0
	a8 = *(*int32)(unsafe.Add(a, _consts[103]))
	if a7 < a8 {
		goto s
	}
	Fn8601(m, h)
	a = m.M
	goto b
t:
	Fn8570(m, o)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
u:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967295
	goto a
v:
	Fn11121(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	f = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if f == 0 {
		goto u
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+29)))
	if A == 0 {
		h = f
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = 8
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = 19580516
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = 19580512
	aC = *(*int32)(unsafe.Add(a, _consts[148]))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = b + 184
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = b + 176
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = b + 239
	if aC != 2 {
		goto w
	}
	I = 20539188
x:
	aM = *(*int32)(unsafe.Add(a, uint32(I)))
	J = Fn862(m, aM, f)
	a = m.M
	if J != 0 {
		h = J
		goto h
	}
	aN = 0
	aO = *(*int32)(unsafe.Add(a, _consts[24]))
	K = aO + 88
	o = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(K))) = aN
	if o == 0 {
		goto y
	}
	aP = *(*int32)(unsafe.Add(a, uint32(o)+4))
	aQ = *(*int32)(unsafe.Add(a, _consts[113]))
	if aQ == 2 {
		goto z
	}
	aR = 0
	aS = m.G0
	k = aS - 16
	m.G0 = k
	L = *(*int32)(unsafe.Add(a, _consts[103]))
	*(*int32)(unsafe.Add(a, _consts[103])) = aR
	N = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = N
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = L
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = b + 239
	aT = *(*int32)(unsafe.Add(a, _consts[113]))
	if aT != 2 {
		goto A
	}
	Fn4273(m, N)
	a = m.M
	aU = 0
	*(*int32)(unsafe.Add(a, _consts[103])) = L
	aV = int32(*(*uint8)(unsafe.Add(a, _consts[104])))
	if aV == aU {
		goto i
	}
	Fn8563(m)
	a = m.M
i:
	m.G0 = k + 16
z:
	aW = *(*int32)(unsafe.Add(a, _consts[114]))
	if aP == aW {
		goto t
	}
	p = b + 200
	O = 0
	aX = m.G0
	P = 48
	c = aX - P
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = o
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(O)
	*(*uint8)(unsafe.Add(a, uint32(c)+36)) = uint8(O)
	aY = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+47)) = uint8(aY)
	Fn11411(m, c+36, c+47)
	a = m.M
	bG = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(p)+24)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(p)+16)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(p))) = bJ
	m.G0 = c + P
B:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	r = b + 200
	bK = *(*int64)(unsafe.Add(a, uint32(r)))
	*(*int64)(unsafe.Add(a, uint32(b)+132)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(r)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+140)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(r)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+148)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(r)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+156)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = bR
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+160))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = aZ
C:
	a2 = 0
	a3 = *(*int32)(unsafe.Add(a, _consts[103]))
	if a2 < a3 {
		goto D
	}
	Fn8601(m, f)
	a = m.M
	goto a
k:
	at = *(*int32)(unsafe.Add(a, _consts[149]))
	if at == 2 {
		goto E
	}
	au = 0
	av = m.G0
	i = av - 16
	m.G0 = i
	u = *(*int32)(unsafe.Add(a, _consts[103]))
	*(*int32)(unsafe.Add(a, _consts[103])) = au
	v = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = v
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = b + 239
	aw = *(*int32)(unsafe.Add(a, _consts[149]))
	if aw != 2 {
		goto F
	}
	Fn4273(m, v)
	a = m.M
	ax = 0
	*(*int32)(unsafe.Add(a, _consts[103])) = u
	ay = int32(*(*uint8)(unsafe.Add(a, _consts[104])))
	if ay == ax {
		goto j
	}
	Fn8563(m)
	a = m.M
j:
	m.G0 = i + 16
E:
	s = *(*int32)(unsafe.Add(a, _consts[150]))
	w = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < w {
		j = s
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = w + 1
	az = *(*int32)(unsafe.Add(a, _consts[150]))
	j = az
G:
	e = Fn12723(m, 72)
	a = m.M
	if e == 0 {
		goto v
	}
	n = *(*int32)(unsafe.Add(a, uint32(j)))
	if n < 1073741824 {
		goto H
	}
	aA = 0
	bf = *(*int64)(unsafe.Add(a, _consts[151]))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bf
	bg = *(*int64)(unsafe.Add(a, _consts[152]))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bg
	bh = *(*int64)(unsafe.Add(a, _consts[153]))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bh
	bi = *(*int64)(unsafe.Add(a, _consts[154]))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bi
	bj = *(*int64)(unsafe.Add(a, _consts[155]))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bj
d:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = j
	x = -1
	*(*int32)(unsafe.Add(a, uint32(e))) = x
	bp = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(e)+48)) = bu
	*(*int32)(unsafe.Add(a, uint32(e)+56)) = x
	y = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = y
	z = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = z
	if l2 == z {
		goto I
	}
	Fn10424(m, b+128, b+8, l2, l3)
	a = m.M
	ad = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ah
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = ad
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = ae
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = af
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ag
	*(*int64)(unsafe.Add(a, uint32(l0))) = ah
	goto a
l:
	t = l4 + 28
	goto m
F:
	Fn8595(m, i+4)
	a = m.M
	goto j
H:
	*(*int32)(unsafe.Add(a, uint32(j))) = n + 1
	aB = 0
	bk = *(*int64)(unsafe.Add(a, _consts[155]))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bk
	bl = *(*int64)(unsafe.Add(a, _consts[154]))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bl
	bm = *(*int64)(unsafe.Add(a, _consts[153]))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bm
	bn = *(*int64)(unsafe.Add(a, _consts[152]))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bn
	bo = *(*int64)(unsafe.Add(a, _consts[151]))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bo
	if n == 1073741823 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = n
	if n != 0 {
		goto d
	}
	Fn2144(m, j)
	a = m.M
	goto d
I:
	bv = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bz
	goto a
J:
	ai = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = al
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+132)) = al
	bS = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = bS
	*(*int64)(unsafe.Add(a, uint32(b)+140)) = ak
	bT = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = bT
	*(*int64)(unsafe.Add(a, uint32(b)+148)) = aj
	bU = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = bU
	*(*int64)(unsafe.Add(a, uint32(b)+156)) = ai
	bV = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = bV
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+160))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = a1
	goto C
h:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = h
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+28)))
	if a0 != 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = h
	goto b
w:
	g = b + 128
	aD = 20539184
	B = b + 96
	aE = 0
	aF = m.G0
	d = aF - 64
	m.G0 = d
	C = *(*int32)(unsafe.Add(a, _consts[103]))
	*(*int32)(unsafe.Add(a, _consts[103])) = aE
	D = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = D
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = C
	bA = *(*int64)(unsafe.Add(a, uint32(B)))
	*(*int64)(unsafe.Add(a, uint32(d))) = bA
	aG = *(*int32)(unsafe.Add(a, uint32(B)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aG
	E = 20539188
	aH = *(*int32)(unsafe.Add(a, _consts[148]))
	if aH != 2 {
		goto K
	}
	F = 0
	*(*int32)(unsafe.Add(a, uint32(g))) = F
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = E
	Fn4273(m, D)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[103])) = C
	aI = int32(*(*uint8)(unsafe.Add(a, _consts[104])))
	if aI == F {
		goto e
	}
	Fn8563(m)
	a = m.M
e:
	m.G0 = d + 64
	aK = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if aK != 0 {
		goto J
	}
	aL = *(*int32)(unsafe.Add(a, uint32(b)+132))
	I = aL
	goto x
K:
	Fn8982(m, d+24, aD, d)
	a = m.M
	bB = *(*int64)(unsafe.Add(a, uint32(d)+24))
	if bB == 1 {
		bC = *(*int64)(unsafe.Add(a, uint32(d)+56))
		*(*int64)(unsafe.Add(a, uint32(g)+32)) = bC
		bD = *(*int64)(unsafe.Add(a, uint32(d)+48))
		*(*int64)(unsafe.Add(a, uint32(g)+24)) = bD
		bE = *(*int64)(unsafe.Add(a, uint32(d)+40))
		*(*int64)(unsafe.Add(a, uint32(g)+16)) = bE
		bF = *(*int64)(unsafe.Add(a, uint32(d)+32))
		*(*int64)(unsafe.Add(a, uint32(g)+8)) = bF
		*(*int32)(unsafe.Add(a, uint32(g))) = 1
		goto e
	}
	G = 0
	*(*int32)(unsafe.Add(a, uint32(g))) = G
	aJ = *(*int32)(unsafe.Add(a, _consts[156]))
	if aJ != 0 {
		goto L
	}
	H = G
M:
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = H
	goto e
L:
	H = E
	goto M
y:
	l = b + 200
	q = Fn12722(m, 8)
	a = m.M
	if q != 0 {
		goto N
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
A:
	Fn11406(m, k+4)
	a = m.M
	goto i
N:
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(q))) = 19765396
	Q = 0
	*(*uint8)(unsafe.Add(a, uint32(l)+28)) = uint8(Q)
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = q
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(Q)
	goto B
D:
	R = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < R {
		goto a
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = S
	if S != 0 {
		goto a
	}
	Fn2144(m, f)
	a = m.M
	goto a
q:
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = a6
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto c
g:
	*(*int32)(unsafe.Add(a, uint32(l0))) = U
	Fn9637(m, b+56)
	a = m.M
	goto c
r:
	bW = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0))) = b0
	goto c
s:
	V = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < V {
		goto b
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = W
	if W != 0 {
		goto b
	}
	Fn2144(m, h)
	a = m.M
	goto b
o:
	X = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < X {
		goto a
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = Y
	if Y != 0 {
		goto a
	}
	Fn2144(m, f)
	a = m.M
	goto a
}
func Fn10658(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var az, b, X, aA, g, v, L, aB, aC, aD, Y, aE, aF, aG, k, aH int32
	var i, aI, aJ, Z, w, aK, aL, aM, aN, t, aa, ab, aO, aP, aQ, aR int32
	var x, ac, aS, ad, d, aT, u, y, ae, af, ag, aU, aV, ah, aW, aX int32
	var aY, aZ, a0, ai, aj, a1, e, a2, ak, l, a3, z, N, n, a4, A int32
	var O, B, a5, a6, al, o, a7, C, P, h, D, Q, a8, a9, ba, f int32
	var bb, am, p, bc, E, R, q, bd, F, S, G, be, bf, an, r, bg int32
	var H, T, ao, ap, aq, bh, U, I, bi, bj, bk, ar, bl, bm, s, bn int32
	var J, V, c, K, W, bo, bp, bq, as, at, br, j int32
	var bs, bt, bu, bv, bw, bx, by, bz, bA, bB, bC, bD, bE, bF, bG, bH int64
	var bI, bJ, bK, bL, bM, bN, bO, au, av, aw, ax, bP, bQ, bR, bS, bT int64
	var bU, bV, bW, bX, bY, ay int64
	_ = aB
	az = m.G0
	b = az - 128
	m.G0 = b
	X = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	aA = *(*int32)(unsafe.Add(a, uint32(X)))
	if aA == 2 {
		goto s
	}
	g = Fn12723(m, 72)
	a = m.M
	if g == 0 {
		goto t
	}
	if l3 == 0 {
		L = 1
		goto e
	}
	v = Fn12723(m, l3)
	a = m.M
	if v == 0 {
		goto u
	}
	if l3 == 0 {
		L = v
		goto e
	}
	base.MemoryCopy(m, v, l2, l3)
	L = v
e:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = l3
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = L
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = l3
	*(*int32)(unsafe.Add(a, uint32(g))) = -2147483643
	*(*int32)(unsafe.Add(a, uint32(g)+56)) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = g
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	aB = 0
	bs = *(*int64)(unsafe.Add(a, _consts[157]))
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = bs
	bt = *(*int64)(unsafe.Add(a, _consts[158]))
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = bt
	bu = *(*int64)(unsafe.Add(a, _consts[159]))
	*(*int64)(unsafe.Add(a, uint32(g)+32)) = bu
	bv = *(*int64)(unsafe.Add(a, _consts[160]))
	*(*int64)(unsafe.Add(a, uint32(g)+40)) = bv
	bw = *(*int64)(unsafe.Add(a, _consts[161]))
	*(*int64)(unsafe.Add(a, uint32(g)+48)) = bw
a:
	m.G0 = b + 128
	return
c:
	af = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < af {
		goto f
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ag
	if ag != 0 {
		goto f
	}
	Fn2144(m, k)
	a = m.M
f:
	if i == 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i
	if i == 20198636 {
		goto w
	}
	aU = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	Fn10425(m, b+40, aU, b+4)
	a = m.M
	aV = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if aV == -1 {
		goto x
	}
	Fn9637(m, b+40)
	a = m.M
y:
	a9 = *(*int32)(unsafe.Add(a, uint32(l1)))
	if a9 == -2 {
		goto z
	}
	ba = m.G0
	f = ba - 80
	m.G0 = f
	bb = *(*int32)(unsafe.Add(a, uint32(l1)))
	if bb == -1 {
		goto A
	}
	Fn9666(m, f, l1)
	a = m.M
	Fn10723(m, l0, f, l2, l3)
	a = m.M
B:
	m.G0 = f + 80
b:
	bp = 0
	bq = *(*int32)(unsafe.Add(a, _consts[103]))
	if bp < bq {
		goto C
	}
	Fn8601(m, i)
	a = m.M
	goto a
D:
	Fn8570(m, w)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
E:
	u = b + 40
	y = Fn12722(m, 8)
	a = m.M
	if y != 0 {
		goto F
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
G:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
u:
	Fn8571(m, 1, l3)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
t:
	Fn11121(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
s:
	if -1 < l3 {
		goto H
	}
	aC = 0
	aD = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4116(m, aD, 16907809)
	a = m.M
	k = aC
d:
	if k == 0 {
		goto G
	}
	aH = *(*int32)(unsafe.Add(a, uint32(X)+4))
	i = Fn862(m, aH, k)
	a = m.M
	if i != 0 {
		goto c
	}
	aI = 0
	aJ = *(*int32)(unsafe.Add(a, _consts[24]))
	Z = aJ + 88
	w = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = aI
	if w == 0 {
		goto E
	}
	aK = *(*int32)(unsafe.Add(a, uint32(w)+4))
	aL = *(*int32)(unsafe.Add(a, _consts[113]))
	if aL == 2 {
		goto I
	}
	aM = 0
	aN = m.G0
	t = aN - 16
	m.G0 = t
	aa = *(*int32)(unsafe.Add(a, _consts[103]))
	*(*int32)(unsafe.Add(a, _consts[103])) = aM
	ab = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = ab
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = aa
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = b + 127
	aO = *(*int32)(unsafe.Add(a, _consts[113]))
	if aO != 2 {
		goto J
	}
	Fn4273(m, ab)
	a = m.M
	aP = 0
	*(*int32)(unsafe.Add(a, _consts[103])) = aa
	aQ = int32(*(*uint8)(unsafe.Add(a, _consts[104])))
	if aQ == aP {
		goto g
	}
	Fn8563(m)
	a = m.M
g:
	m.G0 = t + 16
I:
	aR = *(*int32)(unsafe.Add(a, _consts[114]))
	if aK == aR {
		goto D
	}
	x = b + 88
	ac = 0
	aS = m.G0
	ad = 48
	d = aS - ad
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = w
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(ac)
	*(*uint8)(unsafe.Add(a, uint32(d)+36)) = uint8(ac)
	aT = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+47)) = uint8(aT)
	Fn11411(m, d+36, d+47)
	a = m.M
	bx = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(x)+24)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(x)+16)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(x)+8)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(x))) = bA
	m.G0 = d + ad
	bB = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bE
	goto c
H:
	if l2 != 0 {
		Y = 0
		aE = Fn3050(m, l2, l3, 1, Y, Y)
		a = m.M
		k = aE
		goto d
	}
	if l3 == 0 {
		k = 20275416
		goto d
	}
	aF = 0
	aG = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4116(m, aG, 16907861)
	a = m.M
	k = aF
	goto d
J:
	Fn11406(m, t+4)
	a = m.M
	goto g
F:
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(y))) = 19765396
	ae = 0
	*(*uint8)(unsafe.Add(a, uint32(u)+28)) = uint8(ae)
	*(*int32)(unsafe.Add(a, uint32(u)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(u)+20)) = y
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(u))) = uint8(ae)
	goto c
K:
	Fn8571(m, 1, l3)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
L:
	Fn11121(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
M:
	Fn8571(m, 1, s)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
N:
	br = m.G0
	j = br - 32
	m.G0 = j
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(j))) = 20089860
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = 19589428
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = b + 127
	ay = 32
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = base.I64_extend_i32_u(int32(4626))<<(uint(ay)%64) | base.I64_extend_i32_u(j+8)
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = base.I64_extend_i32_u(int32(4606))<<(uint(ay)%64) | base.I64_extend_i32_u(j)
	Fn8594(m, 16780435, j+16, 20089916)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
O:
	Fn8571(m, 1, r)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
P:
	Fn8571(m, 1, l3)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	Fn11121(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
R:
	Fn8571(m, 1, o)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
v:
	au = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ax
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+84)) = ax
	bP = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = bP
	*(*int64)(unsafe.Add(a, uint32(b)+92)) = aw
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = bQ
	*(*int64)(unsafe.Add(a, uint32(b)+100)) = av
	bR = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = bR
	*(*int64)(unsafe.Add(a, uint32(b)+108)) = au
	bS = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = bS
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = a8
	goto a
w:
	a0 = *(*int32)(unsafe.Add(a, uint32(l1)))
	if a0 == -2 {
		goto S
	}
	ai = 80
	aj = b + ai
	a1 = m.G0
	e = a1 - ai
	m.G0 = e
	a2 = *(*int32)(unsafe.Add(a, uint32(l1)))
	if a2 == -1 {
		goto T
	}
	Fn9666(m, e, l1)
	a = m.M
	Fn10723(m, aj, e, l2, l3)
	a = m.M
U:
	m.G0 = e + 80
V:
	bK = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bO
	goto b
x:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if ah == 0 {
		goto y
	}
	aW = *(*int32)(unsafe.Add(a, uint32(b)+48))
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	Fn10592(m, l0, aX+8, l2, l3, l4)
	a = m.M
	aY = *(*int32)(unsafe.Add(a, uint32(l0)))
	if aY == -1 {
		goto b
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(ah)))
	Fn10717(m, b+80, l0, aZ)
	a = m.M
	bF = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bJ
	goto b
S:
	o = *(*int32)(unsafe.Add(a, uint32(l1)+68))
	if o != 0 {
		goto W
	}
	P = 1
h:
	h = Fn12723(m, 72)
	a = m.M
	if h == 0 {
		goto Q
	}
	if l3 == 0 {
		Q = 1
		goto i
	}
	D = Fn12723(m, l3)
	a = m.M
	if D == 0 {
		goto P
	}
	if l3 == 0 {
		Q = D
		goto i
	}
	base.MemoryCopy(m, D, l2, l3)
	Q = D
i:
	*(*int32)(unsafe.Add(a, uint32(h)+56)) = -1
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = o
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = P
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = o
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = -2147483560
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = l3
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = Q
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = l3
	*(*int32)(unsafe.Add(a, uint32(h))) = -2147483643
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 4294967296
	goto V
X:
	Fn8971(m, 19581392)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	Fn8633(m, 1, n)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	Fn8633(m, 1, l)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
T:
	ak = 1
	l = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if l == 0 {
		N = ak
		goto j
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	z = Fn12722(m, l)
	a = m.M
	if z == 0 {
		goto Z
	}
	if l == 0 {
		N = z
		goto j
	}
	base.MemoryCopy(m, z, a3, l)
	N = z
j:
	n = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if n == 0 {
		O = ak
		goto k
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	A = Fn12722(m, n)
	a = m.M
	if A == 0 {
		goto Y
	}
	if n == 0 {
		O = A
		goto k
	}
	base.MemoryCopy(m, A, a4, n)
	O = A
k:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	if B == 0 {
		goto l
	}
	a5 = 0
	a6 = *(*int32)(unsafe.Add(a, _consts[103]))
	if a6 <= a5 {
		goto X
	}
	al = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < al {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = al + 1
l:
	*(*int32)(unsafe.Add(a, uint32(e)+64)) = n
	*(*int32)(unsafe.Add(a, uint32(e)+60)) = O
	*(*int32)(unsafe.Add(a, uint32(e)+56)) = n
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = l
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = N
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = l
	*(*int32)(unsafe.Add(a, uint32(e)+68)) = B
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = -2147483588
	Fn10723(m, aj, e+40, l2, l3)
	a = m.M
	goto U
W:
	a7 = *(*int32)(unsafe.Add(a, uint32(l1)+64))
	C = Fn12723(m, o)
	a = m.M
	if C == 0 {
		goto R
	}
	if o == 0 {
		P = C
		goto h
	}
	base.MemoryCopy(m, C, a7, o)
	P = C
	goto h
z:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+68))
	if r != 0 {
		goto aa
	}
	T = 1
m:
	ao = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 4294967296
	ap = Fn2152(m, i)
	a = m.M
	if ap != 0 {
		goto ab
	}
	aq = b + 88
	bh = m.G0
	U = bh - 16
	m.G0 = U
	I = Fn4125(m)
	a = m.M
	if I == 0 {
		goto ac
	}
	bi = *(*int32)(unsafe.Add(a, uint32(I)+4))
	bj = *(*int32)(unsafe.Add(a, _consts[113]))
	if bj == 2 {
		goto ad
	}
	Fn8564(m, U+15)
	a = m.M
ad:
	bk = *(*int32)(unsafe.Add(a, _consts[114]))
	if bi == bk {
		goto ae
	}
	Fn8565(m, aq, I)
	a = m.M
af:
	m.G0 = U + 16
	bT = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bW
	ar = 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ar
	bl = Fn8801(m, i, b+40, b+8, 19618064)
	a = m.M
	if bl != 0 {
		goto N
	}
	bm = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bm
	bX = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bX
	s = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	if s != 0 {
		goto ah
	}
	V = 1
n:
	c = Fn12723(m, 72)
	a = m.M
	if c == 0 {
		goto L
	}
	if l3 == 0 {
		W = 1
		goto o
	}
	K = Fn12723(m, l3)
	a = m.M
	if K == 0 {
		goto K
	}
	if l3 == 0 {
		W = K
		goto o
	}
	base.MemoryCopy(m, K, l2, l3)
	W = K
o:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = r
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = T
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = r
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l3
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = W
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l3
	*(*int32)(unsafe.Add(a, uint32(c))) = -2147483643
	bY = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(c)+28)) = bY
	bo = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = bo
	*(*int64)(unsafe.Add(a, uint32(c)+52)) = -4294967296
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = s
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = V
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = s
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	goto b
ai:
	Fn8971(m, 19581392)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aj:
	Fn8633(m, 1, q)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ak:
	Fn8633(m, 1, p)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
A:
	am = 1
	p = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if p == 0 {
		R = am
		goto p
	}
	bc = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	E = Fn12722(m, p)
	a = m.M
	if E == 0 {
		goto ak
	}
	if p == 0 {
		R = E
		goto p
	}
	base.MemoryCopy(m, E, bc, p)
	R = E
p:
	q = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if q == 0 {
		S = am
		goto q
	}
	bd = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	F = Fn12722(m, q)
	a = m.M
	if F == 0 {
		goto aj
	}
	if q == 0 {
		S = F
		goto q
	}
	base.MemoryCopy(m, F, bd, q)
	S = F
q:
	G = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	if G == 0 {
		goto r
	}
	be = 0
	bf = *(*int32)(unsafe.Add(a, _consts[103]))
	if bf <= be {
		goto ai
	}
	an = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < an {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = an + 1
r:
	*(*int32)(unsafe.Add(a, uint32(f)+64)) = q
	*(*int32)(unsafe.Add(a, uint32(f)+60)) = S
	*(*int32)(unsafe.Add(a, uint32(f)+56)) = q
	*(*int32)(unsafe.Add(a, uint32(f)+52)) = p
	*(*int32)(unsafe.Add(a, uint32(f)+48)) = R
	*(*int32)(unsafe.Add(a, uint32(f)+44)) = p
	*(*int32)(unsafe.Add(a, uint32(f)+68)) = G
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = -2147483588
	Fn10723(m, l0, f+40, l2, l3)
	a = m.M
	goto B
aa:
	bg = *(*int32)(unsafe.Add(a, uint32(l1)+64))
	H = Fn12723(m, r)
	a = m.M
	if H == 0 {
		goto O
	}
	if r == 0 {
		T = H
		goto m
	}
	base.MemoryCopy(m, H, bg, r)
	T = H
	goto m
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ap
	ar = ao
	goto ag
ae:
	Fn8570(m, I)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	Fn8566(m, aq)
	a = m.M
	goto af
ah:
	bn = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	J = Fn12723(m, s)
	a = m.M
	if J == 0 {
		goto M
	}
	if s == 0 {
		V = J
		goto n
	}
	base.MemoryCopy(m, J, bn, s)
	V = J
	goto n
C:
	as = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < as {
		goto a
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = at
	if at != 0 {
		goto a
	}
	Fn2144(m, i)
	a = m.M
	goto a
}
func Fn10709(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var N, az, b, i, aA, f, aB, c, l, u, aC, aD, aE, aF, v, aG int32
	var O, P, aH, aI, aJ, aK, aL, Q, k, aM, R, g, S, aN, aO, h int32
	var n, T, aP, aQ, o, p, U, V, w, x, y, z, A, W, X, Y int32
	var Z, aR, B, aa, ab, ac, d, q, C, ad, aS, aT, aU, aV, aW, aX int32
	var j, D, ae, af, ag, aY, aZ, a0, ah, ai, a1, a2, E, a3, a4, a5 int32
	var r, s, aj, F, G, H, I, J, ak, al, am, an, a6, K, ao, ap int32
	var aq, e, t, L, ar, a7, a8, a9, ba, as, at, bb, au, av int32
	var bc, bd, be, bf, bg, bh, bi, bj, bk, bl, aw, bm, bn, bo, bp, bq int64
	var br, bs, ax, bt, bu, bv, bw, bx, by, bz, bA, bB, bC, ay, bD, bE int64
	var bF, bG, bH int64
	N = 0
	az = m.G0
	b = az - 144
	m.G0 = b
	i = b + 80
	aA = m.G0
	f = aA - 48
	m.G0 = f
	Fn9642(m, f+8, N, l2, l3)
	a = m.M
	aB = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if aB == -1 {
		goto n
	}
	c = Fn12722(m, 72)
	a = m.M
	if c == 0 {
		goto o
	}
	if l3 == 0 {
		u = 1
		goto e
	}
	l = Fn12722(m, l3)
	a = m.M
	if l == 0 {
		goto p
	}
	if l3 == 0 {
		u = l
		goto e
	}
	base.MemoryCopy(m, l, l2, l3)
	u = l
e:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l3
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l3
	*(*int32)(unsafe.Add(a, uint32(c))) = -2147483643
	bc = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(f)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(f)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(f)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(f)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = bg
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = -1
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(i))) = 4294967296
q:
	m.G0 = f + 48
	aE = *(*int32)(unsafe.Add(a, uint32(b)+80))
	switch aE + 1 {
	case 0:
		goto r
	case 1:
		goto s
	default:
	}
	bi = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bl
	aw = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b))) = aw
	O = base.I32_wrap_i64(aw)
	if O == -1 {
		goto f
	}
	P = O
t:
	aH = int32(*(*uint16)(unsafe.Add(a, uint32(b)+17)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+17)) = uint16(aH)
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(b)+19)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+19)) = uint8(aI)
	bm = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+28))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = bn
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = aJ
	bo = *(*int64)(unsafe.Add(a, uint32(b)+4))
	aK = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+16)) = uint8(aL)
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = aK
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = bo
	*(*int32)(unsafe.Add(a, uint32(l0))) = P
a:
	m.G0 = b + 144
	return
p:
	Fn8633(m, 1, l3)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	Fn8571(m, 8, 72)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	aC = *(*int32)(unsafe.Add(a, uint32(f)+20))
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = aC
	bh = *(*int64)(unsafe.Add(a, uint32(f)+12))
	*(*int64)(unsafe.Add(a, uint32(i)+4)) = bh
	aD = 1
	*(*uint8)(unsafe.Add(a, uint32(i)+16)) = uint8(aD)
	*(*int32)(unsafe.Add(a, uint32(i))) = -1
	goto q
f:
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	k = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+38)))
	switch aM {
	default:
	case 1:
		goto u
	case 2:
		R = Q
		goto g
	}
h:
	g = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if k == -2 {
		goto v
	}
	S = 0
w:
	if k == -2 {
		goto x
	}
	aN = *(*int32)(unsafe.Add(a, uint32(b)+12))
	h = aN
y:
	n = g + S
	T = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if T == 0 {
		goto z
	}
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+37)))
	Fn10247(m, b, n, h, aP)
	a = m.M
	aQ = *(*int32)(unsafe.Add(a, uint32(b)))
	if aQ == 0 {
		goto A
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = o
	br = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+4))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bs
	if uint32(o) < uint32(h) {
		goto B
	}
	p = h
C:
	U = 1
	V = 0
	w = V
	x = V
	y = h
	z = n
	A = U
D:
	if y != 0 {
		goto E
	}
	W = p - x
	if uint32(p) < uint32(W) {
		goto F
	}
	X = W
G:
	ab = X
	ac = A
H:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ac
	ax = 32
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = base.I64_extend_i32_u(int32(4743))<<(uint(ax)%64) | base.I64_extend_i32_u(b+120)
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = base.I64_extend_i32_u(int32(4744))<<(uint(ax)%64) | base.I64_extend_i32_u(b+56)
	Fn8591(m, b+80|4, 16778238, b+128)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = -2147483647
	d = Fn12723(m, 72)
	a = m.M
	if d == 0 {
		goto I
	}
	if l3 != 0 {
		goto J
	}
	C = 1
i:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l3
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = C
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = l3
	*(*int32)(unsafe.Add(a, uint32(d))) = -2147483643
	bt = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = bx
	ad = -1
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = ad
	aS = *(*int32)(unsafe.Add(a, uint32(b)+56))
	switch aS + ad {
	case 0:
		goto K
	case 1:
		goto L
	default:
	}
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
M:
	if k == -2 {
		goto N
	}
	if 4294967293 < uint32(k+-1) {
		goto a
	}
	Fn12726(m, g)
	a = m.M
	goto a
r:
	bp = *(*int64)(unsafe.Add(a, uint32(b)+92))
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+84))
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = bq
	goto f
s:
	aF = *(*int32)(unsafe.Add(a, uint32(b)+92))
	v = *(*int32)(unsafe.Add(a, uint32(b)+88))
	aG = *(*int32)(unsafe.Add(a, uint32(b)+84))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aG
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = v + aF*72
	Fn10246(m, b|4, b+56)
	a = m.M
	P = N
	goto t
g:
	*(*uint8)(unsafe.Add(a, uint32(l4)+38)) = uint8(R)
	goto h
u:
	if Q&255 != 0 {
		goto h
	}
	R = 0
	goto g
v:
	S = 16
	goto w
x:
	aO = *(*int32)(unsafe.Add(a, uint32(g)+8))
	h = aO
	goto y
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	goto M
j:
	bb = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Fn12726(m, bb)
	a = m.M
	goto c
O:
	Fn8571(m, 1, l3)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
P:
	Fn11121(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	if k == -2 {
		goto Q
	}
	if 4294967293 < uint32(k+-1) {
		goto a
	}
	Fn12726(m, g)
	a = m.M
	goto a
z:
	a2 = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+120)) = uint8(a2)
	E = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+124)) = uint8(E)
	*(*uint8)(unsafe.Add(a, uint32(b)+121)) = uint8(E)
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+37)))
	*(*uint8)(unsafe.Add(a, uint32(b)+123)) = uint8(a3)
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+16)))
	*(*uint8)(unsafe.Add(a, uint32(b)+122)) = uint8(a4)
	Fn9638(m, b+56, b+120, n, h)
	a = m.M
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if a5 == -1 {
		goto R
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = r
	bB = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b))) = bC
	if uint32(r) < uint32(h) {
		goto S
	}
	s = h
T:
	aj = 1
	F = E
	G = 0
	H = h
	I = n
	J = aj
U:
	if H != 0 {
		goto V
	}
	ak = s - G
	if uint32(s) < uint32(ak) {
		goto W
	}
	al = ak
X:
	ap = al
	aq = J
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aq
	ay = 32
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = base.I64_extend_i32_u(int32(4743))<<(uint(ay)%64) | base.I64_extend_i32_u(b+40)
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = base.I64_extend_i32_u(int32(4744))<<(uint(ay)%64) | base.I64_extend_i32_u(b)
	Fn8591(m, b+80|4, 16778238, b+128)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = -2147483647
	e = Fn12723(m, 72)
	a = m.M
	if e == 0 {
		goto P
	}
	if l3 != 0 {
		goto Z
	}
	L = 1
l:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = l3
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = L
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = l3
	*(*int32)(unsafe.Add(a, uint32(e))) = -2147483643
	bD = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(e)+48)) = bH
	ar = -1
	*(*int32)(unsafe.Add(a, uint32(e)+56)) = ar
	a7 = *(*int32)(unsafe.Add(a, uint32(b)))
	switch a7 + ar {
	case 0:
		goto aa
	case 1:
		goto ab
	default:
		goto c
	}
m:
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	Fn12726(m, a1)
	a = m.M
	goto d
ac:
	Fn8571(m, 1, l3)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
I:
	Fn11121(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
A:
	by = *(*int64)(unsafe.Add(a, uint32(b)+8))
	bz = *(*int64)(unsafe.Add(a, uint32(b)+16))
	bA = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	aV = 1
	*(*uint8)(unsafe.Add(a, uint32(l4)+13)) = uint8(aV)
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bz
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = by
	aW = int32(*(*uint16)(unsafe.Add(a, uint32(l4)+16)))
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+18)))
	j = b + 40
	Fn10249(m, l0, T+8, j, l4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l4)+16)) = aW | aX<<16
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = bA
	D = *(*int32)(unsafe.Add(a, uint32(j)))
	if D < 0 {
		goto ad
	}
	ae = 3
ae:
	switch ae {
	case 0, 1, 2, 4:
		goto b
	case 3:
		goto af
	case 5:
		goto ag
	case 6:
		goto ah
	default:
	}
	af = *(*int32)(unsafe.Add(a, uint32(j)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(af))) = ag + -1
	if ag != 1 {
		goto b
	}
	Fn9646(m, b+44)
	a = m.M
b:
	goto k
B:
	p = o
	goto C
ai:
	ab = p + U - B
	ac = aa
	goto H
E:
	Y = w + 1
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	aR = base.B2i32(Z == 10)
	if Z == 10 {
		goto aj
	}
	B = x
ak:
	aa = A + aR
	if w != o {
		w = Y
		x = B
		y = y + -1
		z = z + 1
		A = aa
		goto D
	}
	goto ai
F:
	X = 0
	goto G
aj:
	B = Y
	goto ak
J:
	q = Fn12723(m, l3)
	a = m.M
	if q == 0 {
		goto ac
	}
	if l3 == 0 {
		C = q
		goto i
	}
	base.MemoryCopy(m, q, l2, l3)
	C = q
	goto i
L:
	aU = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aU != 0 {
		goto m
	}
	goto d
K:
	aT = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aT == 0 {
		goto d
	}
	goto m
ah:
	ah = *(*int32)(unsafe.Add(a, uint32(j)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = ai + -1
	if ai != 1 {
		goto b
	}
	Fn9647(m, b+44)
	a = m.M
	goto b
ag:
	aZ = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if aZ < 1 {
		goto b
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(j)+8))
	Fn12725(m, a0)
	a = m.M
	goto b
af:
	if D == 0 {
		goto b
	}
	aY = *(*int32)(unsafe.Add(a, uint32(j)+4))
	Fn12725(m, aY)
	a = m.M
	goto b
ad:
	ae = D ^ -2147483648
	goto ae
R:
	ba = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ba
	goto k
S:
	s = r
	goto T
al:
	ap = s + aj - K
	aq = ao
	goto Y
V:
	am = F + 1
	an = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	a6 = base.B2i32(an == 10)
	if an == 10 {
		goto am
	}
	K = G
an:
	ao = J + a6
	if F != r {
		F = am
		G = K
		H = H + -1
		I = I + 1
		J = ao
		goto U
	}
	goto al
W:
	al = 0
	goto X
am:
	K = am
	goto an
Z:
	t = Fn12723(m, l3)
	a = m.M
	if t == 0 {
		goto O
	}
	if l3 == 0 {
		L = t
		goto l
	}
	base.MemoryCopy(m, t, l2, l3)
	L = t
	goto l
ab:
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if a9 != 0 {
		goto j
	}
	goto c
aa:
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if a8 == 0 {
		goto c
	}
	goto j
Q:
	as = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < as {
		goto a
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = at
	if at != 0 {
		goto a
	}
	Fn2144(m, g)
	a = m.M
	goto a
N:
	au = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < au {
		goto a
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = av
	if av != 0 {
		goto a
	}
	Fn2144(m, g)
	a = m.M
	goto a
}
func Fn11033(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var bM, c, bN, bO, N, u, e, aj, ak, bP, al, am, bQ, bR, bS, an int32
	var bT, ao, k, ap, bU, aq, bV, bW, bX, bY, O, bZ, v, P, Q, ar int32
	var as, at, w, au, av, d, aw, ax, x, ay, az, aA, R, aB, aC, aD int32
	var aE, aF, l, n, i, aG, aH, y, aI, aJ, aK, aL, aM, aN, aO, z int32
	var A, b0, aP, S, b1, b2, g, b3, h, b4, aQ, aR, j, T, o, aS int32
	var aT, aU, aV, aW, aX, p, q, B, C, b5, aY, U, V, aZ, b6, a0 int32
	var a1, a2, a3, a4, a5, a6, r, D, b7, a7, a8, a9, ba, bb, b8, bc int32
	var bd, be, bf, bg, f, bh, s, E, bi, b9, ca, cb, bj, bk, F, t int32
	var G, cc, cd, ce, bl, W, cf, cg, ch, ci, cj, ck, bm, bn, cl, cm int32
	var H, bo, cn, co, bp, b, bq, X, cp, cq, Y, Z, cr, cs, aa, ct int32
	var br, bs, bt int32
	var bu, I, bv, ab, ac, cu, bw, bx, by, J, bz, ad, ae, cv, K, bA int64
	var bB, af, ag, bC, bD, bE, bF, L, bG, bH, ah, ai, bI, bJ, bK, bL int64
	_, _ = b0, b5
	bM = m.G0
	c = bM - 64
	m.G0 = c
	if l2 == 0 {
		goto j
	}
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+389)))
	if bN == 0 {
		goto b
	}
	bO = *(*int32)(unsafe.Add(a, uint32(l0)+320))
	*(*int32)(unsafe.Add(a, uint32(l0)+320)) = bO + 1
	N = *(*int32)(unsafe.Add(a, uint32(l0)+380))
	if 3 < uint32(N) {
		goto d
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+376))
	e = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if uint32(u) <= uint32(e) {
		goto k
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+372))
	ak = aj + e
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(ak))))
	if bP != 0 {
		an = N
		goto l
	}
	al = 1
	*(*uint8)(unsafe.Add(a, uint32(ak))) = uint8(al)
	am = N + al
	*(*int32)(unsafe.Add(a, uint32(l0)+380)) = am
	bQ = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+384)))
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[162]))))
	bS = bQ + bR
	*(*uint16)(unsafe.Add(a, uint32(l0)+384)) = uint16(bS)
	an = am
l:
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+386)))
	if bT != 1 {
		goto d
	}
	if uint32((e+-65)&255) < 26 {
		goto m
	}
	if uint32((e+-97)&255) < 26 {
		goto n
	}
	ao = e
o:
	k = ao
p:
	if uint32(u) <= uint32(k) {
		goto q
	}
	ap = aj + k
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(ap))))
	if bU != 0 {
		goto d
	}
	aq = 1
	*(*uint8)(unsafe.Add(a, uint32(ap))) = uint8(aq)
	*(*int32)(unsafe.Add(a, uint32(l0)+380)) = an + aq
	bV = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+384)))
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(k)+uint32(_consts[162]))))
	bX = bV + bW
	*(*uint16)(unsafe.Add(a, uint32(l0)+384)) = uint16(bX)
d:
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+295)))
	if bY != 1 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(l0)+288))
	if 3 < uint32(O) {
		goto r
	}
	if uint32(l2) <= 255 {
		goto s
	}
	bZ = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+295)) = uint8(bZ)
a:
	bl = *(*int32)(unsafe.Add(a, uint32(l0)+316))
	*(*int32)(unsafe.Add(a, uint32(l0)+316)) = bl + 1
	if bl != 0 {
		goto t
	}
	W = Fn12723(m, l2)
	a = m.M
	if W == 0 {
		goto u
	}
	if l2 == 0 {
		goto v
	}
	base.MemoryCopy(m, W, l1, l2)
v:
	cf = *(*int32)(unsafe.Add(a, uint32(l0)+304))
	if !(cf < 1) {
		cg = *(*int32)(unsafe.Add(a, uint32(l0)+308))
		Fn12726(m, cg)
		a = m.M
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+312)) = l2
	*(*int32)(unsafe.Add(a, uint32(l0)+308)) = W
	*(*int32)(unsafe.Add(a, uint32(l0)+304)) = l2
w:
	cj = *(*int32)(unsafe.Add(a, uint32(l0)+324))
	if cj == -1 {
		goto b
	}
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+365)))
	if ck != 0 {
		goto b
	}
	bm = *(*int32)(unsafe.Add(a, uint32(l0)+332))
	if uint32(bm) < 128 {
		goto x
	}
	bn = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+356)) = uint8(bn)
	cl = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+365)) = uint8(cl)
	*(*int32)(unsafe.Add(a, uint32(l0)+332)) = bn
	cm = *(*int32)(unsafe.Add(a, uint32(l0)+328))
	H = cm
	bo = bm
y:
	cn = *(*int32)(unsafe.Add(a, uint32(H)))
	if cn != 0 {
		co = *(*int32)(unsafe.Add(a, uint32(H+4)))
		Fn12726(m, co)
		a = m.M
	}
	bp = bo + -1
	if bp != 0 {
		H = H + 12
		bo = bp
		goto y
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+344)) = -4294967296
b:
	m.G0 = c + 64
	return
c:
	Fn8672(m, 19631636, 43, 19622616)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	bh = c + 16
	K = 1
	bA = 0
	s = f & 127
	if s&64 == 0 {
		goto z
	}
	af = 0
	ag = K << (uint(base.I64_extend_i32_u(s+-64)) % 64)
f:
	*(*int64)(unsafe.Add(a, uint32(bh))) = af
	*(*int64)(unsafe.Add(a, uint32(bh)+8)) = ag
	E = v + int32(uint32(f&128)>>3)
	bC = *(*int64)(unsafe.Add(a, uint32(E)))
	bD = *(*int64)(unsafe.Add(a, uint32(c)+16))
	bE = *(*int64)(unsafe.Add(a, uint32(E+8)))
	bF = *(*int64)(unsafe.Add(a, uint32(c)+24))
	if bC&bD|bE&bF != 0 {
		bj = O
		goto A
	}
	*(*int64)(unsafe.Add(a, uint32(E))) = bC | bD
	bi = O + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+288)) = bi
	*(*int64)(unsafe.Add(a, uint32(E)+8)) = bE | bF
	b9 = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+292)))
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(f&255)+uint32(_consts[162]))))
	cb = b9 + ca
	*(*uint16)(unsafe.Add(a, uint32(l0)+292)) = uint16(cb)
	bj = bi
A:
	if as&1 == 0 {
		goto a
	}
	if uint32((f+-65)&255) < 26 {
		goto B
	}
	if uint32((f+-97)&255) < 26 {
		goto C
	}
	bk = f
D:
	F = bk
E:
	L = 1
	bG = 0
	t = F & 127
	if t&64 == 0 {
		goto F
	}
	ah = 0
	ai = L << (uint(base.I64_extend_i32_u(t+-64)) % 64)
g:
	*(*int64)(unsafe.Add(a, uint32(c))) = ah
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = ai
	bI = *(*int64)(unsafe.Add(a, uint32(c)))
	G = v + int32(uint32(F&128)>>3)
	bJ = *(*int64)(unsafe.Add(a, uint32(G)))
	bK = *(*int64)(unsafe.Add(a, uint32(c)+8))
	bL = *(*int64)(unsafe.Add(a, uint32(G+8)))
	if bI&bJ|bK&bL != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(G))) = bI | bJ
	*(*int32)(unsafe.Add(a, uint32(l0)+288)) = bj + 1
	*(*int64)(unsafe.Add(a, uint32(G)+8)) = bK | bL
	cc = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+292)))
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(F&255)+uint32(_consts[162]))))
	ce = cc + cd
	*(*uint16)(unsafe.Add(a, uint32(l0)+292)) = uint16(ce)
	goto a
G:
	aQ = Q
	aR = ar
	j = 0
H:
	T = l1 + j
	o = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	aS = l0 + o
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(aS))))
	aU = j & 255
	if uint32(aU) < uint32(aT) {
		goto I
	}
	aV = aU
J:
	*(*uint8)(unsafe.Add(a, uint32(aS))) = uint8(aV)
	aW = c + 48
	aX = v + int32(uint32(o)>>3)&16
	by = *(*int64)(unsafe.Add(a, uint32(aX)))
	J = *(*int64)(unsafe.Add(a, uint32(aX+8)))
	p = o & 127
	if p&64 == 0 {
		goto K
	}
	ad = int64(uint64(J) >> (uint(base.I64_extend_i32_u(p+-64)) % 64))
	ae = 0
h:
	*(*int64)(unsafe.Add(a, uint32(aW))) = ad
	*(*int64)(unsafe.Add(a, uint32(aW)+8)) = ae
	q = j + 1
	cv = *(*int64)(unsafe.Add(a, uint32(c)+48))
	if base.B2i32(cv&1 == 0) == 0 {
		goto L
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(o)+uint32(_consts[162]))))
	C = aR & 255
	b5 = base.B2i32(uint32(B) < uint32(C))
	if uint32(B) < uint32(C) {
		goto M
	}
	aY = C
N:
	if uint32(B) < uint32(C) {
		goto O
	}
	U = aQ
P:
	if l2 == q {
		f = U
		goto e
	}
	aQ = U
	aR = aY
	j = q
	goto H
r:
	b4 = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+295)) = uint8(b4)
	goto a
q:
	b3 = m.G0
	h = b3 - 32
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = u
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = k
	bx = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = bx | base.I64_extend_i32_u(h+8)
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = bx | base.I64_extend_i32_u(h+12)
	Fn8594(m, 16778292, h+16, 19623160)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	b2 = m.G0
	g = b2 - 32
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = u
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = e
	bw = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = bw | base.I64_extend_i32_u(g+8)
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = bw | base.I64_extend_i32_u(g+12)
	Fn8594(m, 16778292, g+16, 19623160)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	b1 = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+389)) = uint8(b1)
	goto b
m:
	k = e | 32
	goto p
n:
	ao = e & 95
	goto o
s:
	v = l0 + 256
	P = l1 + l2
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+uint32(_consts[162]))))
	as = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+294)))
	if as&1 == 0 {
		goto G
	}
	at = Q
	w = 0
	au = ar
Q:
	av = l1 + w
	d = int32(*(*uint8)(unsafe.Add(a, uint32(av))))
	aw = l0 + d
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(aw))))
	x = w & 255
	if uint32(x) < uint32(ax) {
		goto R
	}
	ay = x
S:
	*(*uint8)(unsafe.Add(a, uint32(aw))) = uint8(ay)
	if uint32((d+-65)&255) < 26 {
		goto T
	}
	if uint32((d+-97)&255) < 26 {
		goto U
	}
	az = d
V:
	aA = az
W:
	R = w + 1
	aB = l0 + aA
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(aB))))
	if uint32(x) < uint32(aC) {
		goto X
	}
	aD = x
Y:
	*(*uint8)(unsafe.Add(a, uint32(aB))) = uint8(aD)
	aE = c + 32
	aF = v + int32(uint32(d)>>3)&16
	bu = *(*int64)(unsafe.Add(a, uint32(aF)))
	I = *(*int64)(unsafe.Add(a, uint32(aF+8)))
	l = d & 127
	if l&64 == 0 {
		goto Z
	}
	ab = int64(uint64(I) >> (uint(base.I64_extend_i32_u(l+-64)) % 64))
	ac = 0
i:
	*(*int64)(unsafe.Add(a, uint32(aE))) = ab
	*(*int64)(unsafe.Add(a, uint32(aE)+8)) = ac
	cu = *(*int64)(unsafe.Add(a, uint32(c)+32))
	if cu&1 == 0 {
		goto aa
	}
	if av+1 == P {
		goto a
	}
	n = R
ab:
	if n == 256 {
		goto c
	}
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l1+n))))
	aG = l0 + i
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(aG))))
	y = n & 255
	if uint32(y) < uint32(aH) {
		goto ac
	}
	aI = y
ad:
	*(*uint8)(unsafe.Add(a, uint32(aG))) = uint8(aI)
	if uint32((i+-65)&255) < 26 {
		goto ae
	}
	if uint32((i+-97)&255) < 26 {
		goto af
	}
	aJ = i
ag:
	aK = aJ
ah:
	aL = l0 + aK
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(aL))))
	if uint32(y) < uint32(aM) {
		goto ai
	}
	aN = y
aj:
	*(*uint8)(unsafe.Add(a, uint32(aL))) = uint8(aN)
	aO = n + 1
	if l2 != aO {
		n = aO
		goto ab
	}
	goto a
R:
	ay = ax
	goto S
T:
	aA = d | 32
	goto W
U:
	az = d & 95
	goto V
X:
	aD = aC
	goto Y
Z:
	if l == 0 {
		ab = bu
		ac = I
		goto i
	}
	bv = base.I64_extend_i32_u(l)
	ab = I<<(uint(base.I64_extend_i32_u(64-l))%64) | int64(uint64(bu)>>(uint(bv)%64))
	ac = int64(uint64(I) >> (uint(bv) % 64))
	goto i
aa:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[162]))))
	A = au & 255
	b0 = base.B2i32(uint32(z) < uint32(A))
	if uint32(z) < uint32(A) {
		goto ak
	}
	aP = A
al:
	if uint32(z) < uint32(A) {
		goto am
	}
	S = at
an:
	if l2 != R {
		at = S
		w = R
		au = aP
		goto Q
	}
	f = S
	goto e
ac:
	aI = aH
	goto ad
ae:
	aK = i | 32
	goto ah
af:
	aJ = i & 95
	goto ag
ai:
	aN = aM
	goto aj
ak:
	aP = z
	goto al
am:
	S = d
	goto an
L:
	V = T + 1
	if V == P {
		goto a
	}
	aZ = l2 + (j ^ -1)
	if aZ&1 == 0 {
		a5 = q
		a6 = V
		goto ao
	}
	if q == 256 {
		goto c
	}
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	a0 = l0 + b6
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(a0))))
	a2 = q & 255
	if uint32(a2) < uint32(a1) {
		goto ap
	}
	a3 = a2
aq:
	*(*uint8)(unsafe.Add(a, uint32(a0))) = uint8(a3)
	a4 = 2
	a5 = j + a4
	a6 = T + a4
ao:
	if aZ == 1 {
		goto a
	}
	r = a5
	D = a6
ar:
	if r == 256 {
		goto c
	}
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	a7 = l0 + b7
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(a7))))
	a9 = r & 255
	if uint32(a9) < uint32(a8) {
		goto as
	}
	ba = a9
at:
	*(*uint8)(unsafe.Add(a, uint32(a7))) = uint8(ba)
	bb = r + 1
	if bb == 256 {
		goto c
	}
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(D+1))))
	bc = l0 + b8
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(bc))))
	be = bb & 255
	if uint32(be) < uint32(bd) {
		goto au
	}
	bf = be
av:
	*(*uint8)(unsafe.Add(a, uint32(bc))) = uint8(bf)
	bt = 2
	bg = D + bt
	if bg != P {
		r = r + bt
		D = bg
		goto ar
	}
	goto a
I:
	aV = aT
	goto J
K:
	if p == 0 {
		ad = by
		ae = J
		goto h
	}
	bz = base.I64_extend_i32_u(p)
	ad = J<<(uint(base.I64_extend_i32_u(64-p))%64) | int64(uint64(by)>>(uint(bz)%64))
	ae = int64(uint64(J) >> (uint(bz) % 64))
	goto h
M:
	aY = B
	goto N
O:
	U = o
	goto P
ap:
	a3 = a1
	goto aq
as:
	ba = a8
	goto at
au:
	bf = bd
	goto av
z:
	if s == 0 {
		af = K
		ag = bA
		goto f
	}
	bB = base.I64_extend_i32_u(s)
	af = K << (uint(bB) % 64)
	ag = int64(uint64(K)>>(uint(base.I64_extend_i32_u(64-s))%64)) | bA<<(uint(bB)%64)
	goto f
B:
	F = f | 32
	goto E
C:
	bk = f & 95
	goto D
F:
	if t == 0 {
		ah = L
		ai = bG
		goto g
	}
	bH = base.I64_extend_i32_u(t)
	ah = L << (uint(bH) % 64)
	ai = int64(uint64(L)>>(uint(base.I64_extend_i32_u(64-t))%64)) | bG<<(uint(bH)%64)
	goto g
x:
	b = l0 + 324
	bq = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if 65536 <= uint32(bq) {
		goto aw
	}
	X = *(*int32)(unsafe.Add(a, uint32(b)+20))
	cp = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if X != cp {
		goto ax
	}
	Fn11028(m, l0+336)
	a = m.M
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = X + 1
	cq = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(cq+X<<2))) = bq
	Y = Fn12722(m, l2)
	a = m.M
	if Y == 0 {
		goto ay
	}
	if l2 == 0 {
		goto az
	}
	base.MemoryCopy(m, Y, l1, l2)
az:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+8))
	cr = *(*int32)(unsafe.Add(a, uint32(b)))
	if Z != cr {
		goto aA
	}
	Fn11029(m, b)
	a = m.M
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = Z + 1
	cs = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aa = cs + Z*12
	*(*int32)(unsafe.Add(a, uint32(aa)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(aa)+4)) = Y
	*(*int32)(unsafe.Add(a, uint32(aa))) = l2
	ct = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ct + l2
	br = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if uint32(br) < uint32(l2) {
		goto aB
	}
	bs = l2
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bs
	goto b
u:
	Fn8571(m, 1, l2)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
t:
	ch = *(*int32)(unsafe.Add(a, uint32(l0)+304))
	if !(ch < 1) {
		ci = *(*int32)(unsafe.Add(a, uint32(l0)+308))
		Fn12726(m, ci)
		a = m.M
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+304)) = -1
	goto w
ay:
	Fn8633(m, 1, l2)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aw:
	Fn8672(m, 19620972, 55, 19621028)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aB:
	bs = br
	goto aC
}
func Fn11381(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var Y, av, bE, J, h, bF, b, aw, bG, K, i, bH, L, N, bI, c int32
	var O, P, bJ, d, e, bK, ax, x, Z, aa, ay, q, Q, f, j, az int32
	var aA, aB, y, R, ab, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, ac int32
	var aM, ad, ae, aN, aO, aP, aQ, aR, aS, aT, S, aU, aV, aW, aX, af int32
	var ag, bL, bM, k, bN, aY, bO, ah, l, aZ, bP, bQ, bR, bS, r, T int32
	var g, n, a0, a1, a2, z, U, ai, a3, a4, a5, a6, a7, a8, a9, ba int32
	var bb, bc, aj, bd, ak, al, be, bf, bg, bh, bi, bj, bk, V, bl, bm int32
	var bn, bo, am, an, bT, bU, o, bV, bp, bq, bW, ao, p, br, bX, bY int32
	var bs, bt, A, bZ, bu, s, b0, B, ap, b1, aq, ar, b2, C, t, u int32
	var v, b3, b4, bv, bw, D, b5, bx, w, b6, E, as, b7, at, au, b8 int32
	var F, by, bz, G, H, I, b9 int32
	var W, bA, bB, X, bC, bD, ca int64
	_, _, _ = bR, bZ, b5
	Y = 0
	if l2 == Y {
		b = Y
		goto c
	}
	av = l2 << 2
	bE = *(*int32)(unsafe.Add(a, uint32(l1+av+-4)))
	if bE == 0 {
		goto s
	}
	b = l2
c:
	aw = l4 << 2
	bG = *(*int32)(unsafe.Add(a, uint32(l3+aw+-4)))
	if bG != 0 {
		e = l4
		goto j
	}
	K = aw
	i = l4
t:
	if K != 0 {
		goto u
	}
	e = 0
j:
	bK = base.B2i32(uint32(b) < uint32(e))
	if b == e {
		goto v
	}
	ay = base.B2i32(uint32(e) < uint32(b)) - bK
w:
	switch ay & 255 {
	case 0:
		goto k
	case 1:
		goto x
	default:
	}
	q = e << 2
	if e != 0 {
		goto y
	}
	f = 4
l:
	if uint32(e) < uint32(b) {
		goto z
	}
	j = b
A:
	az = j << 2
	if j == 0 {
		goto d
	}
	aA = 0
	if j == 1 {
		ae = aA
		aN = aA
		goto B
	}
	aB = 0
	y = f
	R = l1
	ab = aB
	aC = aB
C:
	aD = *(*int32)(unsafe.Add(a, uint32(y)))
	aE = *(*int32)(unsafe.Add(a, uint32(R)))
	aF = aD - aE
	*(*int32)(unsafe.Add(a, uint32(y))) = aF - ab
	aG = 4
	aH = y + aG
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	aJ = *(*int32)(unsafe.Add(a, uint32(R+aG)))
	aK = aI - aJ
	aL = base.B2i32(uint32(aD) < uint32(aE)) | base.B2i32(uint32(aF) < uint32(ab))
	*(*int32)(unsafe.Add(a, uint32(aH))) = aK - aL
	ac = base.B2i32(uint32(aI) < uint32(aJ)) | base.B2i32(uint32(aK) < uint32(aL))
	aM = 8
	ad = aC + 2
	if j&-2 != ad {
		y = y + aM
		R = R + aM
		ab = ac
		aC = ad
		goto C
	}
	if j&1 == 0 {
		goto D
	}
	ae = ac
	aN = ad
B:
	aO = aN << 2
	aP = f + aO
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = *(*int32)(unsafe.Add(a, uint32(l1+aO)))
	aS = aQ - aR
	*(*int32)(unsafe.Add(a, uint32(aP))) = aS - ae
	if uint32(aQ) < uint32(aR) {
		goto e
	}
	if uint32(aS) < uint32(ae) {
		goto e
	}
d:
	aX = 2
	af = b<<(uint(aX)%32) - j<<(uint(aX)%32)
	ag = l1 + az
E:
	if af == 0 {
		goto F
	}
	bL = *(*int32)(unsafe.Add(a, uint32(ag)))
	if bL == 0 {
		af = af + -4
		ag = ag + 4
		goto E
	}
m:
	bM = m.G0
	k = bM - 32
	m.G0 = k
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = 105
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = 19761600
	bN = 1
	*(*uint16)(unsafe.Add(a, uint32(k)+28)) = uint16(bN)
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = 19761652
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = k + 12
	Fn11145(m, k+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
G:
	O = 0
	P = 19761876
	bJ = m.G0
	d = bJ - 32
	m.G0 = d
	if uint32(l2) < uint32(O) {
		goto H
	}
	if uint32(l2) < uint32(h) {
		goto I
	}
	X = base.I64_extend_i32_u(int32(4630)) << 32
	if uint32(O) <= uint32(h) {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = O
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = h
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = X | base.I64_extend_i32_u(d+12)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = X | base.I64_extend_i32_u(d+8)
	Fn8594(m, 16778123, d+16, P)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
s:
	J = av
	h = l2
K:
	if J == 0 {
		b = Y
		goto c
	}
	bF = *(*int32)(unsafe.Add(a, uint32(l1+-4+J)))
	if bF == 0 {
		J = J + -4
		h = h + -1
		goto K
	}
	if uint32(l2) < uint32(h) {
		goto G
	}
	b = h
	goto c
L:
	if uint32(l4) < uint32(i) {
		goto M
	}
	e = i
	goto j
u:
	bH = *(*int32)(unsafe.Add(a, uint32(l3+-4+K)))
	if bH == 0 {
		K = K + -4
		i = i + -1
		goto t
	}
	goto L
M:
	L = 0
	N = 19761892
	bI = m.G0
	c = bI - 32
	m.G0 = c
	if uint32(l4) < uint32(L) {
		goto N
	}
	if uint32(l4) < uint32(i) {
		goto O
	}
	W = base.I64_extend_i32_u(int32(4630)) << 32
	if uint32(L) <= uint32(i) {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = L
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = i
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = W | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = W | base.I64_extend_i32_u(c+8)
	Fn8594(m, 16778123, c+16, N)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
P:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l4
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = W | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = W | base.I64_extend_i32_u(c+8)
	Fn8594(m, 16778798, c+16, N)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
O:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l4
	bB = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = bB | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = bB | base.I64_extend_i32_u(c+8)
	Fn8594(m, 16778798, c+16, N)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
N:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = L
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l4
	bA = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = bA | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = bA | base.I64_extend_i32_u(c+8)
	Fn8594(m, 16778741, c+16, N)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
J:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l2
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = X | base.I64_extend_i32_u(d+12)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = X | base.I64_extend_i32_u(d+8)
	Fn8594(m, 16778798, d+16, P)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
I:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l2
	bD = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = bD | base.I64_extend_i32_u(d+12)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = bD | base.I64_extend_i32_u(d+8)
	Fn8594(m, 16778798, d+16, P)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
H:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = O
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l2
	bC = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = bC | base.I64_extend_i32_u(d+12)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = bC | base.I64_extend_i32_u(d+8)
	Fn8594(m, 16778741, d+16, P)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = H
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = I
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = G
	b9 = 0
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(b9)
	return
n:
	bz = 0
	G = bz
	H = bz
	I = by
	goto b
Q:
	w = D << 2
	b6 = m.G0
	E = b6 - 16
	m.G0 = E
	if 4 <= uint32(w) {
		goto R
	}
	as = 0
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = as
	b7 = Fn12730(m, E+12, 4, w)
	a = m.M
	if b7 != 0 {
		F = as
		goto f
	}
	at = *(*int32)(unsafe.Add(a, uint32(E)+12))
	if at == 0 {
		F = as
		goto f
	}
	if uint32(q) < uint32(w) {
		goto S
	}
	au = w
T:
	if au == 0 {
		goto U
	}
	base.MemoryCopy(m, at, f, au)
U:
	Fn12725(m, f)
	a = m.M
	F = at
f:
	m.G0 = E + 16
	if F != 0 {
		G = D
		H = D
		I = F
		goto b
	}
	Fn8571(m, 4, w)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	Fn12726(m, f)
	a = m.M
	by = 4
	goto n
V:
	if uint32(l) < uint32(e) {
		goto W
	}
	D = e
X:
	b5 = base.B2i32(uint32(l) < uint32(int32(uint32(e)>>2)))
	if uint32(l) < uint32(int32(uint32(e)>>2)) {
		goto Y
	}
	if uint32(l) < uint32(int32(uint32(e)>>2)) {
		goto Z
	}
	bx = e
aa:
	G = bx
	H = D
	I = f
	goto b
ab:
	b4 = base.B2i32(uint32(e) < 4)
	if b4 == 0 {
		goto o
	}
	bv = 0
	if uint32(e) < 4 {
		goto ac
	}
	bw = bv
ad:
	G = bw
	H = bv
	I = f
	goto b
ae:
	Fn8571(m, 4, s)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = u
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = t
	b3 = 2
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(b3)
	return
af:
	s = A << 2
	b0 = m.G0
	B = b0 - 16
	m.G0 = B
	if 4 <= uint32(s) {
		goto ag
	}
	ap = 0
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = ap
	b1 = Fn12730(m, B+12, 4, s)
	a = m.M
	if b1 != 0 {
		C = ap
		goto g
	}
	aq = *(*int32)(unsafe.Add(a, uint32(B)+12))
	if aq == 0 {
		C = ap
		goto g
	}
	if uint32(r) < uint32(s) {
		goto ah
	}
	ar = s
ai:
	if ar == 0 {
		goto aj
	}
	base.MemoryCopy(m, aq, g, ar)
aj:
	Fn12725(m, g)
	a = m.M
	C = aq
g:
	m.G0 = B + 16
	if C == 0 {
		goto ae
	}
	t = A
	u = A
	v = C
	goto a
p:
	Fn12726(m, g)
	a = m.M
	t = 0
	u = bp
	v = 4
	goto a
ak:
	if uint32(p) < uint32(b) {
		goto al
	}
	A = b
am:
	bZ = base.B2i32(uint32(p) < uint32(int32(uint32(b)>>2)))
	if uint32(p) < uint32(int32(uint32(b)>>2)) {
		goto an
	}
	if uint32(p) < uint32(int32(uint32(b)>>2)) {
		goto ao
	}
	bu = b
ap:
	t = bu
	u = A
	v = g
	goto a
aq:
	bY = base.B2i32(uint32(b) < 4)
	if bY == 0 {
		goto p
	}
	bs = 0
	if uint32(b) < 4 {
		goto ar
	}
	bt = bs
as:
	t = bt
	u = bs
	v = g
	goto a
at:
	Fn8571(m, 4, r)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
au:
	Fn8571(m, 4, q)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
x:
	r = b << 2
	if b != 0 {
		goto av
	}
	g = 4
q:
	if uint32(b) < uint32(e) {
		goto aw
	}
	n = e
ax:
	a0 = n << 2
	if n == 0 {
		goto h
	}
	a1 = 0
	if n == 1 {
		al = a1
		be = a1
		goto ay
	}
	a2 = 0
	z = g
	U = l3
	ai = a2
	a3 = a2
az:
	a4 = *(*int32)(unsafe.Add(a, uint32(z)))
	a5 = *(*int32)(unsafe.Add(a, uint32(U)))
	a6 = a4 - a5
	*(*int32)(unsafe.Add(a, uint32(z))) = a6 - ai
	a7 = 4
	a8 = z + a7
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	ba = *(*int32)(unsafe.Add(a, uint32(U+a7)))
	bb = a9 - ba
	bc = base.B2i32(uint32(a4) < uint32(a5)) | base.B2i32(uint32(a6) < uint32(ai))
	*(*int32)(unsafe.Add(a, uint32(a8))) = bb - bc
	aj = base.B2i32(uint32(a9) < uint32(ba)) | base.B2i32(uint32(bb) < uint32(bc))
	bd = 8
	ak = a3 + 2
	if n&-2 != ak {
		z = z + bd
		U = U + bd
		ai = aj
		a3 = ak
		goto az
	}
	if n&1 == 0 {
		goto aA
	}
	al = aj
	be = ak
ay:
	bf = be << 2
	bg = g + bf
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	bi = *(*int32)(unsafe.Add(a, uint32(l3+bf)))
	bj = bh - bi
	*(*int32)(unsafe.Add(a, uint32(bg))) = bj - al
	if uint32(bh) < uint32(bi) {
		goto i
	}
	if uint32(bj) < uint32(al) {
		goto i
	}
h:
	bo = 2
	am = e<<(uint(bo)%32) - n<<(uint(bo)%32)
	an = l3 + a0
aB:
	if am == 0 {
		goto aC
	}
	bT = *(*int32)(unsafe.Add(a, uint32(an)))
	if bT == 0 {
		am = am + -4
		an = an + 4
		goto aB
	}
r:
	bU = m.G0
	o = bU - 32
	m.G0 = o
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = 105
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = 19761600
	bV = 1
	*(*uint16)(unsafe.Add(a, uint32(o)+28)) = uint16(bV)
	*(*int32)(unsafe.Add(a, uint32(o)+24)) = 19761652
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = o + 12
	Fn11145(m, o+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	bQ = 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(bQ)
	bR = 0
	ca = *(*int64)(unsafe.Add(a, _consts[163]))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = ca
	bS = *(*int32)(unsafe.Add(a, _consts[164]))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = bS
	return
v:
	ax = -4
	x = b << 2
aD:
	if x == 0 {
		goto k
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l1+ax+x)))
	aa = *(*int32)(unsafe.Add(a, uint32(l3+ax+x)))
	if Z == aa {
		x = x + -4
		goto aD
	}
	ay = base.B2i32(uint32(aa) < uint32(Z)) - base.B2i32(uint32(Z) < uint32(aa))
	goto w
y:
	Q = Fn12723(m, q)
	a = m.M
	if Q == 0 {
		goto au
	}
	if q == 0 {
		f = Q
		goto l
	}
	base.MemoryCopy(m, Q, l3, q)
	f = Q
	goto l
z:
	j = e
	goto A
F:
	if e == 0 {
		by = f
		goto n
	}
	aY = e << 2
	bO = *(*int32)(unsafe.Add(a, uint32(f+aY+-4)))
	if bO == 0 {
		goto aE
	}
	G = e
	H = e
	I = f
	goto b
e:
	if uint32(e) <= uint32(b) {
		goto m
	}
	aT = 2
	S = f + az
	aU = e<<(uint(aT)%32) - j<<(uint(aT)%32)
aF:
	aV = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(S))) = aV + -1
	if aV != 0 {
		goto d
	}
	aW = aU + -4
	if aW == 0 {
		goto m
	}
	S = S + 4
	aU = aW
	goto aF
D:
	if ac == 0 {
		goto d
	}
	goto e
aE:
	ah = aY
	l = e
aG:
	if ah == 0 {
		goto ab
	}
	aZ = ah + -4
	bP = *(*int32)(unsafe.Add(a, uint32(aZ+f)))
	if bP != 0 {
		goto V
	}
	ah = aZ
	l = l + -1
	goto aG
av:
	T = Fn12723(m, r)
	a = m.M
	if T == 0 {
		goto at
	}
	if r == 0 {
		g = T
		goto q
	}
	base.MemoryCopy(m, T, l1, r)
	g = T
	goto q
aw:
	n = b
	goto ax
aC:
	bp = 0
	if b != 0 {
		goto aH
	}
	t = 0
	u = bp
	v = g
	goto a
i:
	if uint32(b) <= uint32(e) {
		goto r
	}
	bk = 2
	V = g + a0
	bl = b<<(uint(bk)%32) - n<<(uint(bk)%32)
aI:
	bm = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(V))) = bm + -1
	if bm != 0 {
		goto h
	}
	bn = bl + -4
	if bn == 0 {
		goto r
	}
	V = V + 4
	bl = bn
	goto aI
aA:
	if aj == 0 {
		goto h
	}
	goto i
aH:
	bq = b << 2
	bW = *(*int32)(unsafe.Add(a, uint32(g+bq+-4)))
	if bW != 0 {
		t = b
		u = b
		v = g
		goto a
	}
	ao = bq
	p = b
aJ:
	if ao == 0 {
		goto aq
	}
	br = ao + -4
	bX = *(*int32)(unsafe.Add(a, uint32(br+g)))
	if bX != 0 {
		goto ak
	}
	ao = br
	p = p + -1
	goto aJ
ar:
	bt = b
	goto as
al:
	A = p
	goto am
an:
	if p != 0 {
		goto af
	}
	goto p
ao:
	bu = 0
	goto ap
ag:
	b2 = Fn12728(m, g, s)
	a = m.M
	C = b2
	goto g
ah:
	ar = r
	goto ai
ac:
	bw = e
	goto ad
W:
	D = l
	goto X
Y:
	if l != 0 {
		goto Q
	}
	goto o
Z:
	bx = 0
	goto aa
R:
	b8 = Fn12728(m, f, w)
	a = m.M
	F = b8
	goto f
S:
	au = q
	goto T
}
func Fn11892(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var J, ab, b, ac, ad, ae, af, ag, ah, w, q, ai, aj, e, ak, al int32
	var x, am, y, z, A, K, L, an, ao, ap, N, l, aq, r, O, P int32
	var ar, as, Q, R, S, at, au, T, s, U, B, C, av, t, aw, ax int32
	var ay, az, aA, p, n, aB, aC, aD, aE, f, aF, D, E, V, W, aG int32
	var aH, aI, g, aJ, aK, h, aL, aM, i, aN, aO, aP, F, G, aQ, aR int32
	var aS, u, aT, H, aU, I, aV, v, X, aW, aX, aY, o, aZ, a0, c int32
	var d, a1, j, a2, a3, k, a4 int32
	var a5, a6, a7, Y, a8, a9, Z, ba, bb, aa int64
	J = 0
	ab = m.G0
	b = ab - 112
	m.G0 = b
	ac = *(*int32)(unsafe.Add(a, uint32(l3)))
	if ac == J {
		goto f
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+1700))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)+324))
	af = *(*int32)(unsafe.Add(a, uint32(ae)+16))
	if uint32(af<<1) < uint32(l5) {
		goto g
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1708)))
	if ag == 1 {
		goto h
	}
	a5 = *(*int64)(unsafe.Add(a, uint32(l1)))
	a6 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if a5^2|a6 == 0 {
		goto i
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l2)+584))
	if ah == 2 {
		goto j
	}
	Fn11704(m, b+80, l1, l2+216, l3)
	a = m.M
	w = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if w != 2 {
		goto k
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+84))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = q
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if uint32(ai) < 2 {
		goto l
	}
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = base.I64_extend_i32_u(int32(4967))<<32 | base.I64_extend_i32_u(b+108)
	aj = m.G0
	e = aj - 32
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = b + 48
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 16779917
	ak = 1
	*(*uint16)(unsafe.Add(a, uint32(e)+28)) = uint16(ak)
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 19777360
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = e + 12
	Fn11145(m, e+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = I
	aa = 32
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = base.I64_extend_i32_u(int32(4630))<<(uint(aa)%64) | base.I64_extend_i32_u(b+48)
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = base.I64_extend_i32_u(int32(4956))<<(uint(aa)%64) | base.I64_extend_i32_u(b+64)
	a3 = m.G0
	k = a3 - 32
	m.G0 = k
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = b + 80
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = 16778523
	a4 = 1
	*(*uint16)(unsafe.Add(a, uint32(k)+28)) = uint16(a4)
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = 19766456
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = k + 12
	Fn11145(m, k+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = base.I64_extend_i32_u(int32(4967))<<32 | base.I64_extend_i32_u(b+48)
	a1 = m.G0
	j = a1 - 32
	m.G0 = j
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = b + 64
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = 16779917
	a2 = 1
	*(*uint16)(unsafe.Add(a, uint32(j)+28)) = uint16(a2)
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = 19777360
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = j + 12
	Fn11145(m, j+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	Fn8672(m, 19631636, 43, 19772728)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	Fn8594(m, 19779544, 81, 19769236)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(l0))) = c
	m.G0 = b + 112
	return
p:
	Fn11712(m, b+16, l1, l2, l3, l4, l5)
	a = m.M
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+20))
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	c = a0
	d = aZ
	goto a
q:
	aT = *(*int32)(unsafe.Add(a, uint32(b)+92))
	H = *(*int32)(unsafe.Add(a, uint32(b)+84))
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+24)))
	I = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	aV = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	v = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = H
	if uint32(v+1) < uint32(H) {
		goto d
	}
	if uint32(I) < uint32(v) {
		goto d
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+104)) = uint8(aU)
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aV
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aT
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 2
	Fn11712(m, b+32, l1, l2, b+80, l4, l5)
	a = m.M
	X = 1
	aW = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if aW != X {
		goto r
	}
	aX = *(*int32)(unsafe.Add(a, uint32(b)+36))
	c = X
	d = aX
	goto a
b:
	c = 0
	d = u
	goto a
s:
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1708)))
	if aO == 1 {
		goto o
	}
	ba = *(*int64)(unsafe.Add(a, uint32(l1)))
	bb = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if ba^2|bb == 0 {
		goto p
	}
	aP = *(*int32)(unsafe.Add(a, uint32(l2)+584))
	if aP == 2 {
		goto n
	}
	Fn11704(m, b+80, l1, l2+216, l3)
	a = m.M
	F = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if F != 2 {
		goto t
	}
	G = *(*int32)(unsafe.Add(a, uint32(b)+84))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = G
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	if 2 <= uint32(aQ) {
		goto m
	}
	Fn12726(m, G)
	a = m.M
	Fn11712(m, b+24, l1, l2, l3, l4, l5)
	a = m.M
	aR = *(*int32)(unsafe.Add(a, uint32(b)+28))
	aS = *(*int32)(unsafe.Add(a, uint32(b)+24))
	c = aS
	d = aR
	goto a
u:
	aM = m.G0
	i = aM - 32
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = 37
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = 19767312
	aN = 1
	*(*uint16)(unsafe.Add(a, uint32(i)+28)) = uint16(aN)
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = 19767332
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = i + 12
	Fn11145(m, i+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
v:
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = base.I64_extend_i32_u(int32(4967))<<32 | base.I64_extend_i32_u(b+108)
	aK = m.G0
	h = aK - 32
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = b + 64
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = 16779917
	aL = 1
	*(*uint16)(unsafe.Add(a, uint32(h)+28)) = uint16(aL)
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = 19777360
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = h + 12
	Fn11145(m, h+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
w:
	Fn8672(m, 19631636, 43, 19772760)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
x:
	aI = m.G0
	g = aI - 32
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = 149
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = 19770656
	aJ = 1
	*(*uint16)(unsafe.Add(a, uint32(g)+28)) = uint16(aJ)
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = 19770732
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = g + 12
	Fn11145(m, g+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
y:
	Fn8594(m, 19779544, 81, 19770748)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	Fn8672(m, 19631636, 43, 19772728)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	Fn8594(m, 19779544, 81, 19769236)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+24)))
	*(*uint8)(unsafe.Add(a, uint32(b)+104)) = uint8(N)
	l = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = l
	aq = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aq
	r = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = r
	O = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = O
	P = 1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = P
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1708)))
	if ar == P {
		goto y
	}
	a8 = *(*int64)(unsafe.Add(a, uint32(l1)))
	a9 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if a8^2|a9 == 0 {
		goto x
	}
	as = *(*int32)(unsafe.Add(a, uint32(l2)+584))
	if as == 2 {
		goto w
	}
	Q = l2 + 408
	R = l1 + 656
	S = *(*int32)(unsafe.Add(a, uint32(l1)+1296))
	at = int32(*(*uint8)(unsafe.Add(a, uint32(S)+354)))
	if at != 1 {
		T = 0
		goto z
	}
	au = int32(*(*uint8)(unsafe.Add(a, uint32(S)+355)))
	T = au
z:
	Fn11558(m, b+64, R, Q, b+80)
	a = m.M
	s = *(*int32)(unsafe.Add(a, uint32(b)+68))
	U = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if U == 2 {
		t = s
		goto A
	}
	if U != 1 {
		u = s
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if T&1 == 0 {
		p = s
		n = B
		goto e
	}
	Fn11557(m, b+48, b+80, s, B, B, R, Q)
	a = m.M
	C = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if C != 2 {
		goto B
	}
	av = *(*int32)(unsafe.Add(a, uint32(b)+52))
	t = av
A:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = t
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if 2 <= uint32(aw) {
		goto v
	}
	Fn12726(m, t)
	a = m.M
	Fn11712(m, b, l1, l2, l3, l4, l5)
	a = m.M
	ax = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(b)))
	c = ay
	d = ax
	goto a
g:
	an = *(*int32)(unsafe.Add(a, uint32(l1)+1380))
	if an == -1 {
		goto s
	}
	Fn11712(m, b+40, l1, l2, l3, l4, l5)
	a = m.M
	ao = *(*int32)(unsafe.Add(a, uint32(b)+44))
	ap = *(*int32)(unsafe.Add(a, uint32(b)+40))
	c = ap
	d = ao
	goto a
c:
	am = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if am == 0 {
		u = x
		goto b
	}
	y = 1
	z = *(*int32)(unsafe.Add(a, uint32(b)+76))
	A = z << (uint(y) % 32)
	K = A | y
	Y = *(*int64)(unsafe.Add(a, uint32(b)+68))
	if uint32(l5) <= uint32(A) {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(l4+A<<2))) = base.I32_wrap_i64(Y) + 1
C:
	if uint32(l5) <= uint32(K) {
		c = y
		d = z
		goto a
	}
	L = 1
	*(*int32)(unsafe.Add(a, uint32(l4+K<<2))) = base.I32_wrap_i64(int64(uint64(Y)>>32)) + L
	c = L
	d = z
	goto a
k:
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a7
	al = *(*int32)(unsafe.Add(a, uint32(b)+84))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = al
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = w
	x = w
	goto c
l:
	Fn12726(m, q)
	a = m.M
	Fn11706(m, b+64, l1, l2, l3)
	a = m.M
	x = q
	goto c
i:
	Fn11706(m, b+64, l1, l2, l3)
	a = m.M
	x = J
	goto c
e:
	aB = *(*int32)(unsafe.Add(a, uint32(l1)+1700))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+324))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)+16))
	if uint32(l5) <= uint32(aD<<1) {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = l
	if uint32(r) < uint32(l) {
		goto E
	}
	if uint32(n) <= uint32(l+1) {
		goto F
	}
E:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = r
	Z = 32
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = base.I64_extend_i32_u(int32(4630))<<(uint(Z)%64) | base.I64_extend_i32_u(b+48)
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = base.I64_extend_i32_u(int32(4956))<<(uint(Z)%64) | base.I64_extend_i32_u(b+64)
	aE = m.G0
	f = aE - 32
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = b + 80
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 16778523
	aF = 1
	*(*uint16)(unsafe.Add(a, uint32(f)+28)) = uint16(aF)
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = 19766456
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = f + 12
	Fn11145(m, f+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
B:
	if C == 0 {
		u = C
		goto b
	}
	az = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aA = *(*int32)(unsafe.Add(a, uint32(b)+52))
	p = aA
	n = az
	goto e
F:
	*(*uint8)(unsafe.Add(a, uint32(b)+104)) = uint8(N)
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 2
	Fn11712(m, b+8, l1, l2, b+80, l4, l5)
	a = m.M
	aG = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aH = *(*int32)(unsafe.Add(a, uint32(b)+8))
	c = aH
	d = aG
	goto a
D:
	if uint32(l) < uint32(n) {
		goto u
	}
	D = 1
	E = p << (uint(D) % 32)
	V = E | D
	if uint32(l5) <= uint32(E) {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(l4+E<<2))) = n + 1
G:
	if uint32(l5) <= uint32(V) {
		c = D
		d = p
		goto a
	}
	W = 1
	*(*int32)(unsafe.Add(a, uint32(l4+V<<2))) = l + W
	c = W
	d = p
	goto a
t:
	if F != 0 {
		goto q
	}
	u = F
	goto b
r:
	aY = m.G0
	o = aY - 16
	m.G0 = o
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = 19
	*(*int32)(unsafe.Add(a, uint32(o))) = 19775860
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(o)
	Fn8594(m, 16780778, o+8, 19775880)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn12064(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var cy, at, e, G, Y, H, I, f, au, av, aw, ax, ay, cz, Z, g int32
	var aa, az, aA, aB, aC, cA, ab, aD, aE, aF, cB, aG, h, aH, aI, aJ int32
	var aK, aL, cC, aM, i, ac, aN, aO, aP, aQ, cD, ad, aR, aS, aT, cE int32
	var aU, ae, aV, aW, J, aX, aY, cF, cG, aZ, a0, a1, c, a2, cH, cI int32
	var a3, cJ, cK, a4, cL, cM, a5, cN, cO, a6, af, a7, a8, a9, ba, K int32
	var bb, bc, cP, cQ, bd, be, bf, d, bg, cR, cS, bh, cT, cU, bi, cV int32
	var cW, bj, cX, cY, bk, bl, L, bm, t, ag, j, bn, cZ, bo, c0, c1 int32
	var bp, c2, bq, c3, br, bs, c4, bt, k, u, bu, v, c5, bv, c6, c7 int32
	var bw, c8, bx, c9, by, da, N, bz, bA, bB, bC, O, bD, w, ah, l int32
	var bE, db, bF, dc, dd, bG, de, bH, df, bI, bJ, dg, bK, n, x, bL int32
	var y, dh, bM, di, dj, bN, dk, bO, dl, bP, dm, P, bQ, bR, bS, s int32
	var z, Q, dn, bT, R, bU, do, dp, bV, bW, bX, b, A, q, ai, S int32
	var bY, dq, dr, bZ, aj, b0, b1, T, b2, ds, dt, b3, U, b4, du, r int32
	var ak, b5, al, b6, dv, b7, am, an, dw, dx, dy, dz, dA, ao, b8, ap int32
	var dB, B, aq, C, b9, ca, dC, cb, ar, cc, cd, ce, V, cf, dD, dE int32
	var cg, dF, ch, W, ci, D, as, o, cj, dG, ck, dH, dI, cl, dJ, cm int32
	var dK, cn, co, dL, cp, p, E, cq, F, dM, cr, dN, dO, cs, dP, ct int32
	var dQ, cu, dR, X, cv, cw, cx, dS, dT, dU int32
	var dV, dW, dX, dY, dZ, d0, d1, d2 int64
	cy = m.G0
	at = cy - 16
	m.G0 = at
	e = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	G = *(*int32)(unsafe.Add(a, uint32(l4)))
	Y = *(*int32)(unsafe.Add(a, uint32(l3)))
	if Y == -1 {
		bW = e
		bX = G
		goto e
	}
	if G == -1 {
		b = e
		A = G
		q = Y
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if uint32(e+H) <= uint32(l1) {
		b = e
		A = G
		q = Y
		goto a
	}
	I = H << 4
	if l2&1 == 0 {
		goto w
	}
	if H == 0 {
		goto f
	}
	f = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	au = I + -16
	if au&16 != 0 {
		Z = f
		goto g
	}
	av = f + 16
	aw = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if uint32(aw) < 5 {
		Z = av
		goto g
	}
	ax = 0
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = ax
	*(*uint8)(unsafe.Add(a, uint32(f)+12)) = uint8(ax)
	ay = *(*int32)(unsafe.Add(a, uint32(f)+4))
	cz = *(*int32)(unsafe.Add(a, uint32(ay+aw+-4)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = cz
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 4
	Z = av
g:
	if au == 0 {
		goto f
	}
	g = Z
x:
	aa = g + 8
	az = *(*int32)(unsafe.Add(a, uint32(aa)))
	if uint32(az) < 5 {
		goto y
	}
	aA = 0
	*(*int32)(unsafe.Add(a, uint32(aa))) = aA
	*(*uint8)(unsafe.Add(a, uint32(g+12))) = uint8(aA)
	aB = 4
	aC = *(*int32)(unsafe.Add(a, uint32(g+aB)))
	cA = *(*int32)(unsafe.Add(a, uint32(aC+az+-4)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = cA
	*(*int32)(unsafe.Add(a, uint32(aa))) = aB
y:
	ab = g + 24
	aD = *(*int32)(unsafe.Add(a, uint32(ab)))
	if uint32(aD) < 5 {
		goto z
	}
	aE = 0
	*(*int32)(unsafe.Add(a, uint32(ab))) = aE
	*(*uint8)(unsafe.Add(a, uint32(g+28))) = uint8(aE)
	aF = *(*int32)(unsafe.Add(a, uint32(g+20)))
	cB = *(*int32)(unsafe.Add(a, uint32(aF+aD+-4)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = cB
	*(*int32)(unsafe.Add(a, uint32(ab))) = 4
z:
	aG = g + 32
	if aG != f+I {
		g = aG
		goto x
	}
f:
	if e == 0 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	aH = e << 4
	aI = aH + -16
	if aI&16 != 0 {
		aM = h
		goto A
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if uint32(aJ) < 5 {
		goto B
	}
	aK = 0
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = aK
	*(*uint8)(unsafe.Add(a, uint32(h)+12)) = uint8(aK)
	aL = *(*int32)(unsafe.Add(a, uint32(h)+4))
	cC = *(*int32)(unsafe.Add(a, uint32(aL+aJ+-4)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = cC
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 4
B:
	if aI == 0 {
		goto b
	}
	aM = h + 16
A:
	i = aM
C:
	ac = i + 8
	aN = *(*int32)(unsafe.Add(a, uint32(ac)))
	if uint32(aN) < 5 {
		goto D
	}
	aO = 0
	*(*int32)(unsafe.Add(a, uint32(ac))) = aO
	*(*uint8)(unsafe.Add(a, uint32(i+12))) = uint8(aO)
	aP = 4
	aQ = *(*int32)(unsafe.Add(a, uint32(i+aP)))
	cD = *(*int32)(unsafe.Add(a, uint32(aQ+aN+-4)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = cD
	*(*int32)(unsafe.Add(a, uint32(ac))) = aP
D:
	ad = i + 24
	aR = *(*int32)(unsafe.Add(a, uint32(ad)))
	if uint32(aR) < 5 {
		goto E
	}
	aS = 0
	*(*int32)(unsafe.Add(a, uint32(ad))) = aS
	*(*uint8)(unsafe.Add(a, uint32(i+28))) = uint8(aS)
	aT = *(*int32)(unsafe.Add(a, uint32(i+20)))
	cE = *(*int32)(unsafe.Add(a, uint32(aT+aR+-4)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = cE
	*(*int32)(unsafe.Add(a, uint32(ad))) = 4
E:
	aU = i + 32
	if aU != h+aH {
		i = aU
		goto C
	}
b:
	bl = 2
	L = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if uint32(L) < uint32(bl) {
		goto h
	}
	bm = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	t = bl
	ag = 0
F:
	j = bm + ag
	bn = *(*int32)(unsafe.Add(a, uint32(j+24)))
	cZ = *(*int32)(unsafe.Add(a, uint32(j+8)))
	if bn != cZ {
		goto i
	}
	bo = *(*int32)(unsafe.Add(a, uint32(j+20)))
	c0 = *(*int32)(unsafe.Add(a, uint32(j+4)))
	c1 = Fn12675(m, bo, c0, bn)
	a = m.M
	if c1 != 0 {
		goto i
	}
	bp = j + 28
	c2 = int32(*(*uint8)(unsafe.Add(a, uint32(bp))))
	bq = j + 12
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(bq))))
	if c2 == c3 {
		goto G
	}
	br = 0
	*(*uint8)(unsafe.Add(a, uint32(bq))) = uint8(br)
	*(*uint8)(unsafe.Add(a, uint32(bp))) = uint8(br)
G:
	bs = t + -1
	c4 = *(*int32)(unsafe.Add(a, uint32(j+16)))
	if c4 == 0 {
		goto H
	}
	Fn12725(m, bo)
	a = m.M
H:
	if uint32(L) <= uint32(t+0) {
		bB = bs
		goto I
	}
	bt = L - t
	k = j + 32
	u = bs
J:
	bu = *(*int32)(unsafe.Add(a, uint32(k+8)))
	v = bm + u<<4
	c5 = *(*int32)(unsafe.Add(a, uint32(v+-8)))
	if bu != c5 {
		goto j
	}
	bv = *(*int32)(unsafe.Add(a, uint32(k+4)))
	c6 = *(*int32)(unsafe.Add(a, uint32(v+-12)))
	c7 = Fn12675(m, bv, c6, bu)
	a = m.M
	if c7 != 0 {
		goto j
	}
	bw = k + 12
	c8 = int32(*(*uint8)(unsafe.Add(a, uint32(bw))))
	bx = v + -4
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(bx))))
	if c8 == c9 {
		goto K
	}
	by = 0
	*(*uint8)(unsafe.Add(a, uint32(bx))) = uint8(by)
	*(*uint8)(unsafe.Add(a, uint32(bw))) = uint8(by)
K:
	da = *(*int32)(unsafe.Add(a, uint32(k)))
	if da == 0 {
		N = u
		goto k
	}
	Fn12725(m, bv)
	a = m.M
	N = u
k:
	bz = bt + -1
	if bz != 0 {
		bt = bz
		k = k + 16
		u = N
		goto J
	}
	bB = N
I:
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = bB
h:
	bC = 2
	O = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if uint32(O) < uint32(bC) {
		goto l
	}
	bD = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	w = bC
	ah = 0
L:
	l = bD + ah
	bE = *(*int32)(unsafe.Add(a, uint32(l+24)))
	db = *(*int32)(unsafe.Add(a, uint32(l+8)))
	if bE != db {
		goto m
	}
	bF = *(*int32)(unsafe.Add(a, uint32(l+20)))
	dc = *(*int32)(unsafe.Add(a, uint32(l+4)))
	dd = Fn12675(m, bF, dc, bE)
	a = m.M
	if dd != 0 {
		goto m
	}
	bG = l + 28
	de = int32(*(*uint8)(unsafe.Add(a, uint32(bG))))
	bH = l + 12
	df = int32(*(*uint8)(unsafe.Add(a, uint32(bH))))
	if de == df {
		goto M
	}
	bI = 0
	*(*uint8)(unsafe.Add(a, uint32(bH))) = uint8(bI)
	*(*uint8)(unsafe.Add(a, uint32(bG))) = uint8(bI)
M:
	bJ = w + -1
	dg = *(*int32)(unsafe.Add(a, uint32(l+16)))
	if dg == 0 {
		goto N
	}
	Fn12725(m, bF)
	a = m.M
N:
	if uint32(O) <= uint32(w+0) {
		bS = bJ
		goto O
	}
	bK = O - w
	n = l + 32
	x = bJ
P:
	bL = *(*int32)(unsafe.Add(a, uint32(n+8)))
	y = bD + x<<4
	dh = *(*int32)(unsafe.Add(a, uint32(y+-8)))
	if bL != dh {
		goto n
	}
	bM = *(*int32)(unsafe.Add(a, uint32(n+4)))
	di = *(*int32)(unsafe.Add(a, uint32(y+-12)))
	dj = Fn12675(m, bM, di, bL)
	a = m.M
	if dj != 0 {
		goto n
	}
	bN = n + 12
	dk = int32(*(*uint8)(unsafe.Add(a, uint32(bN))))
	bO = y + -4
	dl = int32(*(*uint8)(unsafe.Add(a, uint32(bO))))
	if dk == dl {
		goto Q
	}
	bP = 0
	*(*uint8)(unsafe.Add(a, uint32(bO))) = uint8(bP)
	*(*uint8)(unsafe.Add(a, uint32(bN))) = uint8(bP)
Q:
	dm = *(*int32)(unsafe.Add(a, uint32(n)))
	if dm == 0 {
		P = x
		goto o
	}
	Fn12725(m, bM)
	a = m.M
	P = x
o:
	bQ = bK + -1
	if bQ != 0 {
		bK = bQ
		n = n + 16
		x = P
		goto P
	}
	bS = P
O:
	*(*int32)(unsafe.Add(a, uint32(l4)+8)) = bS
l:
	s = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	z = *(*int32)(unsafe.Add(a, uint32(l4)))
	Q = *(*int32)(unsafe.Add(a, uint32(l3)))
	if Q == -1 {
		bW = s
		bX = z
		goto e
	}
	if z == -1 {
		b = s
		A = z
		q = Q
		goto a
	}
	dn = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if uint32(dn+s) <= uint32(l1) {
		b = s
		A = z
		q = Q
		goto a
	}
	bT = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	if s == 0 {
		goto R
	}
	R = bT
	bU = s
S:
	do = *(*int32)(unsafe.Add(a, uint32(R)))
	if do != 0 {
		dp = *(*int32)(unsafe.Add(a, uint32(R+4)))
		Fn12726(m, dp)
		a = m.M
	}
	bV = bU + -1
	if bV != 0 {
		R = R + 16
		bU = bV
		goto S
	}
R:
	if z != 0 {
		Fn12726(m, bT)
		a = m.M
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = -1
	aj = Q
T:
	if aj == -1 {
		goto U
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	b1 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if b1 == 0 {
		goto V
	}
	T = b0
	b2 = b1
W:
	ds = *(*int32)(unsafe.Add(a, uint32(T)))
	if ds != 0 {
		dt = *(*int32)(unsafe.Add(a, uint32(T+4)))
		Fn12726(m, dt)
		a = m.M
	}
	b3 = b2 + -1
	if b3 != 0 {
		T = T + 16
		b2 = b3
		goto W
	}
V:
	if aj != 0 {
		Fn12726(m, b0)
		a = m.M
	}
U:
	*(*int32)(unsafe.Add(a, uint32(l3))) = -1
c:
	dU = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = dU
	d2 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = d2
	m.G0 = at + 16
	return
X:
	Fn8594(m, 19778837, 137, 19778924)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	U = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if uint32(b) <= uint32(q-U) {
		goto Z
	}
	b4 = 16
	du = m.G0
	r = du - b4
	m.G0 = r
	ak = b + U
	if uint32(b) <= uint32(ak) {
		goto aa
	}
	b5 = 0
	Fn8633(m, b5, b5)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	if A == -1 {
		aj = q
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(l4)+8)) = 0
	ai = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	if q != -1 {
		goto Y
	}
	if b == 0 {
		goto c
	}
	S = ai
	bY = b
ab:
	dq = *(*int32)(unsafe.Add(a, uint32(S)))
	if dq != 0 {
		dr = *(*int32)(unsafe.Add(a, uint32(S+4)))
		Fn12726(m, dr)
		a = m.M
	}
	bZ = bY + -1
	if bZ != 0 {
		S = S + 16
		bY = bZ
		goto ab
	}
	goto c
e:
	b = bW
	A = bX
	q = -1
	goto a
w:
	if H == 0 {
		goto p
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	aV = I + -16
	aW = (int32(uint32(aV)>>4) + 1) & 3
	if aW == 0 {
		a1 = ae
		goto ac
	}
	J = ae
	aX = aW << 4
ad:
	aY = J + 8
	cF = *(*int32)(unsafe.Add(a, uint32(aY)))
	if uint32(cF) < 5 {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = 4
	cG = 0
	*(*uint8)(unsafe.Add(a, uint32(J+12))) = uint8(cG)
ae:
	aZ = J + 16
	a0 = aX + -16
	if a0 != 0 {
		J = aZ
		aX = a0
		goto ad
	}
	a1 = aZ
ac:
	if uint32(aV) < 48 {
		goto p
	}
	c = a1
af:
	a2 = c + 8
	cH = *(*int32)(unsafe.Add(a, uint32(a2)))
	if uint32(cH) < 5 {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = 4
	cI = 0
	*(*uint8)(unsafe.Add(a, uint32(c+12))) = uint8(cI)
ag:
	a3 = c + 24
	cJ = *(*int32)(unsafe.Add(a, uint32(a3)))
	if uint32(cJ) < 5 {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(a3))) = 4
	cK = 0
	*(*uint8)(unsafe.Add(a, uint32(c+28))) = uint8(cK)
ah:
	a4 = c + 40
	cL = *(*int32)(unsafe.Add(a, uint32(a4)))
	if uint32(cL) < 5 {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(a4))) = 4
	cM = 0
	*(*uint8)(unsafe.Add(a, uint32(c+44))) = uint8(cM)
ai:
	a5 = c + 56
	cN = *(*int32)(unsafe.Add(a, uint32(a5)))
	if uint32(cN) < 5 {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = 4
	cO = 0
	*(*uint8)(unsafe.Add(a, uint32(c+60))) = uint8(cO)
aj:
	a6 = c + 64
	if a6 != ae+I {
		c = a6
		goto af
	}
p:
	if e == 0 {
		goto b
	}
	af = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	a7 = 4
	a8 = e << (uint(a7) % 32)
	a9 = a8 + -16
	ba = (int32(uint32(a9)>>(uint(a7)%32)) + 1) & 3
	if ba == 0 {
		bf = af
		goto ak
	}
	K = af
	bb = ba << 4
al:
	bc = K + 8
	cP = *(*int32)(unsafe.Add(a, uint32(bc)))
	if uint32(cP) < 5 {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(bc))) = 4
	cQ = 0
	*(*uint8)(unsafe.Add(a, uint32(K+12))) = uint8(cQ)
am:
	bd = K + 16
	be = bb + -16
	if be != 0 {
		K = bd
		bb = be
		goto al
	}
	bf = bd
ak:
	if uint32(a9) < 48 {
		goto b
	}
	d = bf
an:
	bg = d + 8
	cR = *(*int32)(unsafe.Add(a, uint32(bg)))
	if uint32(cR) < 5 {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(bg))) = 4
	cS = 0
	*(*uint8)(unsafe.Add(a, uint32(d+12))) = uint8(cS)
ao:
	bh = d + 24
	cT = *(*int32)(unsafe.Add(a, uint32(bh)))
	if uint32(cT) < 5 {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(bh))) = 4
	cU = 0
	*(*uint8)(unsafe.Add(a, uint32(d+28))) = uint8(cU)
ap:
	bi = d + 40
	cV = *(*int32)(unsafe.Add(a, uint32(bi)))
	if uint32(cV) < 5 {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(bi))) = 4
	cW = 0
	*(*uint8)(unsafe.Add(a, uint32(d+44))) = uint8(cW)
aq:
	bj = d + 56
	cX = *(*int32)(unsafe.Add(a, uint32(bj)))
	if uint32(cX) < 5 {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(bj))) = 4
	cY = 0
	*(*uint8)(unsafe.Add(a, uint32(d+60))) = uint8(cY)
ar:
	bk = d + 64
	if bk != af+a8 {
		d = bk
		goto an
	}
	goto b
i:
	bA = ag + 16
	if L<<4+-16 != bA {
		t = t + 1
		ag = bA
		goto F
	}
	goto h
j:
	dV = *(*int64)(unsafe.Add(a, uint32(k)+8))
	*(*int64)(unsafe.Add(a, uint32(v)+8)) = dV
	dW = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(v))) = dW
	N = u + 1
	goto k
m:
	bR = ah + 16
	if O<<4+-16 != bR {
		w = w + 1
		ah = bR
		goto L
	}
	goto l
n:
	dX = *(*int64)(unsafe.Add(a, uint32(n)+8))
	*(*int64)(unsafe.Add(a, uint32(y)+8)) = dX
	dY = *(*int64)(unsafe.Add(a, uint32(n)))
	*(*int64)(unsafe.Add(a, uint32(y))) = dY
	P = x + 1
	goto o
d:
	dF = *(*int32)(unsafe.Add(a, uint32(l3)))
	if dF == -1 {
		goto c
	}
	ch = 2
	W = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if uint32(W) < uint32(ch) {
		goto q
	}
	ci = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	D = ch
	as = 0
as:
	o = ci + as
	cj = *(*int32)(unsafe.Add(a, uint32(o+24)))
	dG = *(*int32)(unsafe.Add(a, uint32(o+8)))
	if cj != dG {
		goto r
	}
	ck = *(*int32)(unsafe.Add(a, uint32(o+20)))
	dH = *(*int32)(unsafe.Add(a, uint32(o+4)))
	dI = Fn12675(m, ck, dH, cj)
	a = m.M
	if dI != 0 {
		goto r
	}
	cl = o + 28
	dJ = int32(*(*uint8)(unsafe.Add(a, uint32(cl))))
	cm = o + 12
	dK = int32(*(*uint8)(unsafe.Add(a, uint32(cm))))
	if dJ == dK {
		goto at
	}
	cn = 0
	*(*uint8)(unsafe.Add(a, uint32(cm))) = uint8(cn)
	*(*uint8)(unsafe.Add(a, uint32(cl))) = uint8(cn)
at:
	co = D + -1
	dL = *(*int32)(unsafe.Add(a, uint32(o+16)))
	if dL == 0 {
		goto au
	}
	Fn12725(m, ck)
	a = m.M
au:
	if uint32(W) <= uint32(D+0) {
		cx = co
		goto av
	}
	cp = W - D
	p = o + 32
	E = co
aw:
	cq = *(*int32)(unsafe.Add(a, uint32(p+8)))
	F = ci + E<<4
	dM = *(*int32)(unsafe.Add(a, uint32(F+-8)))
	if cq != dM {
		goto s
	}
	cr = *(*int32)(unsafe.Add(a, uint32(p+4)))
	dN = *(*int32)(unsafe.Add(a, uint32(F+-12)))
	dO = Fn12675(m, cr, dN, cq)
	a = m.M
	if dO != 0 {
		goto s
	}
	cs = p + 12
	dP = int32(*(*uint8)(unsafe.Add(a, uint32(cs))))
	ct = F + -4
	dQ = int32(*(*uint8)(unsafe.Add(a, uint32(ct))))
	if dP == dQ {
		goto ax
	}
	cu = 0
	*(*uint8)(unsafe.Add(a, uint32(ct))) = uint8(cu)
	*(*uint8)(unsafe.Add(a, uint32(cs))) = uint8(cu)
ax:
	dR = *(*int32)(unsafe.Add(a, uint32(p)))
	if dR == 0 {
		X = E
		goto t
	}
	Fn12725(m, cr)
	a = m.M
	X = E
t:
	cv = cp + -1
	if cv != 0 {
		cp = cv
		p = p + 16
		E = X
		goto aw
	}
	cx = X
av:
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = cx
q:
	dS = *(*int32)(unsafe.Add(a, uint32(l3)))
	if dS == -1 {
		goto c
	}
	dT = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if uint32(l1) < uint32(dT) {
		goto X
	}
	goto c
ay:
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = aq
	if ai+ap == C+16 {
		goto d
	}
	V = C + 20
	cf = int32(uint32(ap-B+-16) >> 4)
az:
	dD = *(*int32)(unsafe.Add(a, uint32(V+-4)))
	if dD != 0 {
		dE = *(*int32)(unsafe.Add(a, uint32(V)))
		Fn12726(m, dE)
		a = m.M
	}
	cg = cf + -1
	if cg != 0 {
		V = V + 16
		cf = cg
		goto az
	}
	goto d
u:
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = ce
	goto d
v:
	b8 = 4
	ap = b << (uint(b8) % 32)
	dB = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	B = 0
	aq = ao
aA:
	C = ai + B
	b9 = *(*int32)(unsafe.Add(a, uint32(C)))
	if b9 == -1 {
		goto ay
	}
	ca = 12
	dC = *(*int32)(unsafe.Add(a, uint32(C+ca)))
	cb = 4
	dZ = *(*int64)(unsafe.Add(a, uint32(C+cb)))
	ar = dB + ao<<(uint(b8)%32) + B
	*(*int32)(unsafe.Add(a, uint32(ar))) = b9
	*(*int64)(unsafe.Add(a, uint32(ar+cb))) = dZ
	*(*int32)(unsafe.Add(a, uint32(ar+ca))) = dC
	cc = aq + 1
	cd = B + 16
	if ap != cd {
		B = cd
		aq = cc
		goto aA
	}
	ce = cc
	goto u
Z:
	if b == 0 {
		ce = U
		goto u
	}
	ao = U
	goto v
aB:
	dA = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	ao = dA
	goto v
aa:
	al = 4
	b6 = *(*int32)(unsafe.Add(a, uint32(l3)))
	dv = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	b7 = b6 << 1
	if uint32(ak) < uint32(b7) {
		goto aC
	}
	am = ak
aD:
	if uint32(am) < uint32(al) {
		goto aE
	}
	an = am
aF:
	Fn12063(m, r+al, b6, dv, an, 4, b4)
	a = m.M
	dw = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if dw != 1 {
		goto aG
	}
	dx = *(*int32)(unsafe.Add(a, uint32(r)+8))
	dy = *(*int32)(unsafe.Add(a, uint32(r)+12))
	Fn8633(m, dx, dy)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aC:
	am = b7
	goto aD
aE:
	an = al
	goto aF
aG:
	dz = *(*int32)(unsafe.Add(a, uint32(r)+8))
	*(*int32)(unsafe.Add(a, uint32(l3))) = an
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = dz
	m.G0 = r + 16
	goto aB
r:
	cw = as + 16
	if W<<4+-16 != cw {
		D = D + 1
		as = cw
		goto as
	}
	goto q
s:
	d0 = *(*int64)(unsafe.Add(a, uint32(p)+8))
	*(*int64)(unsafe.Add(a, uint32(F)+8)) = d0
	d1 = *(*int64)(unsafe.Add(a, uint32(p)))
	*(*int64)(unsafe.Add(a, uint32(F))) = d1
	X = E + 1
	goto t
}
func Fn12278(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var bn, A, bo, p, c, v, d, w, B, bp, ap, W, bq, aq, br, j int32
	var C, ar, bs, bt, bu, bv, n, H, bw, q, X, as, at, bx, au, av int32
	var Y, Z, by, bz, bA, bB, I, D, bC, bD, aw, ax, bE, bF, J, K int32
	var ay, az, aA, bG, aB, aa, x, aC, bH, ab, e, f, ac, i, aD, b int32
	var bI, bJ, L, bK, bL, bM, bN, bO, bP, bQ, bR, bS, bT, bU, bV, bW int32
	var aE, bX, bY, bZ, b0, o, b1, b2, N, b3, r, ad, aF, aG, b4, aH int32
	var aI, ae, af, b5, b6, b7, b8, b9, aJ, ca, cb, g, O, aK, cc, ag int32
	var h, aL, ah, aM, aN, P, aO, ai, aj, aP, aQ, cd, aR, s, aS, aT int32
	var aU, ce, aV, cf, aW, aX, E, aY, cg, aZ, a0, a1, ch, y, F, ci int32
	var ak, a2, a3, a4, a5, a6, al, cj, a7, a8, a9, ba, ck, bb, Q, bc int32
	var R, bd, k, cl, G, z, S, cm, be, bf, bg, cn, T, co, U, cp int32
	var t, cq, cr, cs, V, ct, u, am, bh, bi, cu, bj, bk, an, ao, cv int32
	var cw, cx, cy, cz, cA, bl, bm, l int32
	bn = m.G0
	A = bn - 16
	m.G0 = A
	bo = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	p = l3
	c = bo
z:
	if p != l4 {
		goto A
	}
	ay = p
	az = p
	aA = 0
B:
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+32)))
	Fn12292(m, l1, ay, aA, 0, bG, 2)
	a = m.M
	aB = az
C:
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	x = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if uint32(x) < uint32(c) {
		goto D
	}
	aC = 0
	if c == aC {
		goto d
	}
	if c == x {
		goto d
	}
	bH = int32(*(*int8)(unsafe.Add(a, uint32(aa+c))))
	if -65 < bH {
		goto d
	}
D:
	Fn11158(m, aa, x, c, x, 20105668)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
E:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l4
	*(*int32)(unsafe.Add(a, uint32(l0))) = ab
	m.G0 = A + 16
	return
m:
	b = i + f
	switch f ^ -1 + aD {
	case 0:
		goto F
	case 1:
		goto G
	case 2:
		goto H
	case 3:
		goto I
	default:
		l = e
	case 5:
		goto J
	}
b:
	if ac != 0 {
		p = ab
		c = l
		goto z
	}
K:
	goto E
A:
	v = p
	d = p
	w = l4 - p
L:
	B = int32(*(*int8)(unsafe.Add(a, uint32(d))))
	if B <= -1 {
		goto M
	}
	j = d + 1
	C = B & 255
e:
	switch C + -9 {
	case 0, 1, 4:
		goto N
	default:
	case 26:
		goto O
	case 38:
		goto P
	case 54:
		goto Q
	}
f:
	ax = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if ax == 0 {
		J = v
		K = w
		goto n
	}
	bE = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	bF = *(*int32)(unsafe.Add(a, uint32(bE+20)))
	Fn12284(m, ax, bF, C, j, l4)
	a = m.M
	J = v
	K = w
n:
	if j != l4 {
		v = J
		d = j
		w = K
		goto L
	}
	ay = J
	az = j
	aA = K
	goto B
M:
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	ap = bp & 63
	W = B & 31
	if !(4294967263 < uint32(B)) {
		j = d + 2
		C = W<<6 | ap
		goto e
	}
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	aq = ap<<6 | bq&63
	if !(4294967280 <= uint32(B)) {
		j = d + 3
		C = aq | W<<12
		goto e
	}
	br = int32(*(*uint8)(unsafe.Add(a, uint32(d)+3)))
	j = d + 4
	C = aq<<6 | br&63 | W<<18&1835008
	goto e
R:
	Fn12292(m, l1, v, w, l4-d, ar, 2)
	a = m.M
	bv = *(*int32)(unsafe.Add(a, uint32(l1)))
	n = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if bv != n {
		goto o
	}
	H = 1
	bw = m.G0
	q = bw - 16
	m.G0 = q
	X = H + n
	if uint32(H) <= uint32(X) {
		goto S
	}
	as = 0
	Fn8633(m, as, as)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	Fn12292(m, l1, v, w, l4-d, 0, 2)
	a = m.M
	aB = d
	goto C
Q:
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+32)))
	if bu != 0 {
		goto f
	}
	goto p
N:
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+32)))
	Fn12292(m, l1, v, w, l4-d, bt, 2)
	a = m.M
	J = j
	K = l4 - j
	goto n
O:
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+32)))
	if bs != 0 {
		goto f
	}
	goto p
P:
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+32)))
	if ar != 2 {
		goto R
	}
	goto f
o:
	I = n + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = I
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bC = 47
	*(*uint8)(unsafe.Add(a, uint32(D+n))) = uint8(bC)
	if uint32(n) < uint32(c) {
		goto T
	}
	if c != 0 {
		goto U
	}
	aw = 0
V:
	ab = j
	e = I
	f = aw
	ac = 1
	i = D
	aD = n
	goto m
S:
	at = *(*int32)(unsafe.Add(a, uint32(l1)))
	bx = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	au = 8
	av = at << 1
	if uint32(X) < uint32(av) {
		goto W
	}
	Y = X
X:
	if uint32(Y) < uint32(au) {
		goto Y
	}
	Z = Y
Z:
	Fn12274(m, q+4, at, bx, Z, H, H)
	a = m.M
	by = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if by != 1 {
		goto aa
	}
	bz = *(*int32)(unsafe.Add(a, uint32(q)+8))
	bA = *(*int32)(unsafe.Add(a, uint32(q)+12))
	Fn8633(m, bz, bA)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
W:
	Y = av
	goto X
Y:
	Z = au
	goto Z
aa:
	bB = *(*int32)(unsafe.Add(a, uint32(q)+8))
	*(*int32)(unsafe.Add(a, uint32(l1))) = Z
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = bB
	m.G0 = q + 16
	goto o
ab:
	Fn11158(m, D, I, c, n, 20105684)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
T:
	Fn11158(m, D, I, c, n, 20105684)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
U:
	bD = int32(*(*int8)(unsafe.Add(a, uint32(D+c))))
	if bD <= -65 {
		goto ab
	}
	aw = c
	goto V
d:
	ab = aB
	e = x
	f = c
	ac = aC
	i = aa
	aD = x
	goto m
q:
	bm = bl + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = bm
	l = bm
	goto b
a:
	if uint32(f) <= uint32(e) {
		goto ac
	}
	g = e
ad:
	if g != 0 {
		goto ae
	}
	k = 0
c:
	if k == l2 {
		goto r
	}
	cl = m.G0
	G = cl - 16
	m.G0 = G
	z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if uint32(z) <= uint32(l2) {
		goto g
	}
	S = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if l2 == 0 {
		goto af
	}
	cm = int32(*(*int8)(unsafe.Add(a, uint32(S+l2))))
	if cm <= -65 {
		goto ag
	}
af:
	be = S + l2
	bf = z - l2
	bg = bf
ah:
	Fn11171(m, G+8, 47, be, bg)
	a = m.M
	cn = *(*int32)(unsafe.Add(a, uint32(G)+8))
	if cn != 1 {
		goto s
	}
	T = *(*int32)(unsafe.Add(a, uint32(G)+12))
	co = int32(*(*uint8)(unsafe.Add(a, uint32(be+T))))
	if co == 47 {
		goto ai
	}
	if uint32(bf) < uint32(T) {
		goto s
	}
	bg = T
	goto ah
h:
	if uint32(f) <= uint32(e) {
		goto aj
	}
	o = e
ak:
	if o == 0 {
		goto t
	}
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(i+o+-1))))
	if b1 != 47 {
		goto t
	}
	l = o
	goto b
H:
	bW = int32(*(*uint16)(unsafe.Add(a, uint32(b))))
	aE = b + 2
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(aE))))
	if (bW^12837|(bX^101))&65535 == 0 {
		goto h
	}
	bY = int32(*(*uint16)(unsafe.Add(a, uint32(b))))
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(aE))))
	if (bY^12837|(bZ^69))&65535 != 0 {
		l = e
		goto b
	}
	goto h
F:
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if bV != 46 {
		l = e
		goto b
	}
	goto h
I:
	bR = *(*int32)(unsafe.Add(a, uint32(b)))
	if bR == 778383909 {
		goto a
	}
	bS = *(*int32)(unsafe.Add(a, uint32(b)))
	if bS == 776286757 {
		goto a
	}
	bT = *(*int32)(unsafe.Add(a, uint32(b)))
	if bT == 1697785134 {
		goto a
	}
	bU = *(*int32)(unsafe.Add(a, uint32(b)))
	if bU == 1160914222 {
		goto a
	}
	l = e
	goto b
J:
	bJ = *(*int32)(unsafe.Add(a, uint32(b)))
	L = b + 4
	bK = int32(*(*uint16)(unsafe.Add(a, uint32(L))))
	if bJ^627388965|(bK^25906) == 0 {
		goto a
	}
	bL = *(*int32)(unsafe.Add(a, uint32(b)))
	bM = int32(*(*uint16)(unsafe.Add(a, uint32(L))))
	if bL^627388965|(bM^17714) == 0 {
		goto a
	}
	bN = *(*int32)(unsafe.Add(a, uint32(b)))
	bO = int32(*(*uint16)(unsafe.Add(a, uint32(L))))
	if bN^625291813|(bO^25906) == 0 {
		goto a
	}
	bP = *(*int32)(unsafe.Add(a, uint32(b)))
	bQ = int32(*(*uint16)(unsafe.Add(a, uint32(L))))
	if bP^625291813|(bQ^17714) == 0 {
		goto a
	}
	l = e
	goto b
G:
	bI = int32(*(*uint16)(unsafe.Add(a, uint32(b))))
	if bI != 11822 {
		l = e
		goto b
	}
	goto a
aj:
	if f == 0 {
		goto i
	}
	if uint32(e) <= uint32(f) {
		goto i
	}
	b0 = int32(*(*int8)(unsafe.Add(a, uint32(b))))
	if -65 < b0 {
		goto i
	}
	Fn8594(m, 20105404, 97, 20105716)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = f
	o = f
	goto ak
t:
	b2 = *(*int32)(unsafe.Add(a, uint32(l1)))
	if b2 != o {
		aJ = i
		goto u
	}
	N = 1
	b3 = m.G0
	r = b3 - 16
	m.G0 = r
	ad = N + o
	if uint32(N) <= uint32(ad) {
		goto al
	}
	aF = 0
	Fn8633(m, aF, aF)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
u:
	ca = 47
	*(*uint8)(unsafe.Add(a, uint32(aJ+o))) = uint8(ca)
	bl = o
	goto q
am:
	b9 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aJ = b9
	goto u
al:
	aG = *(*int32)(unsafe.Add(a, uint32(l1)))
	b4 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aH = 8
	aI = aG << 1
	if uint32(ad) < uint32(aI) {
		goto an
	}
	ae = ad
ao:
	if uint32(ae) < uint32(aH) {
		goto ap
	}
	af = ae
aq:
	Fn12274(m, r+4, aG, b4, af, N, N)
	a = m.M
	b5 = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if b5 != 1 {
		goto ar
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(r)+8))
	b7 = *(*int32)(unsafe.Add(a, uint32(r)+12))
	Fn8633(m, b6, b7)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
an:
	ae = aI
	goto ao
ap:
	af = aH
	goto aq
ar:
	b8 = *(*int32)(unsafe.Add(a, uint32(r)+8))
	*(*int32)(unsafe.Add(a, uint32(l1))) = af
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = b8
	m.G0 = r + 16
	goto am
ac:
	if f == 0 {
		goto j
	}
	if uint32(e) <= uint32(f) {
		goto j
	}
	cb = int32(*(*int8)(unsafe.Add(a, uint32(b))))
	if -65 < cb {
		goto j
	}
	Fn8594(m, 20105404, 97, 20105732)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = f
	g = f
	goto ad
ae:
	O = i + g
	aK = O + -1
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(aK))))
	if cc != 47 {
		k = g
		goto c
	}
	ag = g + -1
	h = ag
as:
	aL = A + 8
	ah = (i+3)&-4 - i
	if uint32(h) < uint32(ah) {
		P = h
		aO = h
		goto at
	}
	aM = (h - ah) & 7
	aN = h - aM
	if uint32(h) < uint32(aM) {
		goto au
	}
	P = aN
	aO = ah
at:
	ai = h - P
	aj = h + i + -1
av:
	if ai == 0 {
		goto aw
	}
	aP = -1
	aQ = ai + aP
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(aj))))
	if cd != 47 {
		ai = aQ
		aj = aj + aP
		goto av
	}
	aZ = aQ + P
ax:
	a0 = aZ
	a1 = 1
ay:
	*(*int32)(unsafe.Add(a, uint32(aL)+4)) = a0
	*(*int32)(unsafe.Add(a, uint32(aL))) = a1
	ch = *(*int32)(unsafe.Add(a, uint32(A)+8))
	if ch&1 == 0 {
		k = g
		goto c
	}
	y = *(*int32)(unsafe.Add(a, uint32(A)+12))
	if uint32(ag) <= uint32(y) {
		goto v
	}
	F = i + y
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if ci != 47 {
		goto v
	}
	if uint32(y) < uint32(l2) {
		k = g
		goto c
	}
	ak = g - y
	a2 = int32(*(*int8)(unsafe.Add(a, uint32(F)+1)))
	if a2 < -64 {
		goto az
	}
	a3 = ak + -1
	if uint32(a3) < 2 {
		goto k
	}
	if 25 < uint32((a2&223+-65)&255) {
		goto k
	}
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(F)+2)))
	if a4 == 124 {
		goto aA
	}
	if a4 != 58 {
		goto k
	}
aA:
	if a3 == 2 {
		k = g
		goto c
	}
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(F)+3)))
	a6 = a5 + -35
	if uint32(a6) <= 28 {
		goto aB
	}
aC:
	if a5 == 92 {
		k = g
		goto c
	}
k:
	al = -1
	cj = int32(*(*int8)(unsafe.Add(a, uint32(aK))))
	if al < cj {
		R = al
		goto l
	}
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(O+-2))))
	a8 = base.I32_extend8_s(a7)
	if a8 <= -65 {
		goto aD
	}
	Q = a7 & 31
aE:
	if uint32(Q) < 2 {
		R = al
		goto l
	}
	if uint32(Q) < 32 {
		R = -2
		goto l
	}
	if uint32(Q) < 1024 {
		goto aF
	}
	bc = -4
aG:
	R = bc
l:
	bd = R + g
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = bd
	k = bd
	goto c
az:
	Fn11158(m, F, ak, 1, ak, 20106632)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aB:
	if int32(1)<<(uint(a6)%32)&268439553 == 0 {
		goto aC
	}
	k = g
	goto c
aH:
	Fn8618(m, 0, s, h, 19631940)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
au:
	Fn8618(m, aN, h, h, 19631956)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aw:
	aR = 791621423
	s = P
aI:
	if uint32(s) <= uint32(aO) {
		goto aJ
	}
	aS = -8
	aT = 16843008
	aU = i + s
	ce = *(*int32)(unsafe.Add(a, uint32(aU+aS)))
	aV = ce ^ aR
	cf = *(*int32)(unsafe.Add(a, uint32(aU+-4)))
	aW = cf ^ aR
	aX = -2139062144
	if (aT-aV|aV)&(aT-aW|aW)&aX == aX {
		s = s + aS
		goto aI
	}
aJ:
	if uint32(h) < uint32(s) {
		goto aH
	}
	E = s
aK:
	if E == 0 {
		a0 = E
		a1 = 0
		goto ay
	}
	aY = E + -1
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(i+-1+E))))
	if cg == 47 {
		aZ = aY
		goto ax
	}
	E = aY
	goto aK
v:
	if uint32(y) <= uint32(ag) {
		h = y
		goto as
	}
	k = g
	goto c
aD:
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(O+-3))))
	ba = base.I32_extend8_s(a9)
	if ba < -64 {
		goto aL
	}
	bb = a9 & 15
aM:
	Q = bb<<6 | a8&63
	goto aE
aL:
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(O+-4))))
	bb = ck&7<<6 | ba&63
	goto aM
aF:
	bc = -3
	goto aG
r:
	if ac == 0 {
		goto K
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if t == 0 {
		goto w
	}
	cq = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(cq+t+-1))))
	if cr != 47 {
		goto w
	}
	l = t
	goto b
g:
	m.G0 = G + 16
	goto r
aN:
	if uint32(z) < uint32(U) {
		goto g
	}
	if uint32(z) <= uint32(U) {
		goto x
	}
	cp = int32(*(*int8)(unsafe.Add(a, uint32(S+U))))
	if -65 < cp {
		goto x
	}
	Fn8672(m, 20105404, 48, 20106312)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
s:
	Fn8624(m, 20106280)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ag:
	Fn8634(m, S, z, l2, z, 20106264)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ai:
	U = l2 + T + 1
	goto aN
x:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = U
	goto g
w:
	cs = *(*int32)(unsafe.Add(a, uint32(l1)))
	if cs != t {
		goto y
	}
	V = 1
	ct = m.G0
	u = ct - 16
	m.G0 = u
	am = V + t
	if uint32(V) <= uint32(am) {
		goto aO
	}
	bh = 0
	Fn8633(m, bh, bh)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
y:
	cz = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cA = 47
	*(*uint8)(unsafe.Add(a, uint32(cz+t))) = uint8(cA)
	bl = t
	goto q
aO:
	bi = *(*int32)(unsafe.Add(a, uint32(l1)))
	cu = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bj = 8
	bk = bi << 1
	if uint32(am) < uint32(bk) {
		goto aP
	}
	an = am
aQ:
	if uint32(an) < uint32(bj) {
		goto aR
	}
	ao = an
aS:
	Fn12274(m, u+4, bi, cu, ao, V, V)
	a = m.M
	cv = *(*int32)(unsafe.Add(a, uint32(u)+4))
	if cv != 1 {
		goto aT
	}
	cw = *(*int32)(unsafe.Add(a, uint32(u)+8))
	cx = *(*int32)(unsafe.Add(a, uint32(u)+12))
	Fn8633(m, cw, cx)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aP:
	an = bk
	goto aQ
aR:
	ao = bj
	goto aS
aT:
	cy = *(*int32)(unsafe.Add(a, uint32(u)+8))
	*(*int32)(unsafe.Add(a, uint32(l1))) = ao
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = cy
	m.G0 = u + 16
	goto y
}
func Fn12469(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b4, g, d, an, P, ao, b5, ap, u, k, aq, b6, Q, ar, as, at int32
	var v, b7, au, av, R, aw, b8, ax, w, l, ay, b9, S, az, aA, aB int32
	var x, ca, aC, aD, T, aE, cb, aF, y, n, aG, cc, U, aH, aI, aJ int32
	var z, cd, aK, aL, V, aM, ce, aN, A, o, aO, cf, W, aP, aQ, aR int32
	var cg, aS, ch, aT, f, h, X, i, aU, aV, aW, Y, aX, aY, aZ, Z int32
	var ci, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc, bd, B int32
	var C, aa, D, ab, be, bf, cj, ac, bg, bh, p, E, F, ad, bi, ae int32
	var bj, bk, bl, bm, bn, j, G, bo, c, ck, bp, cl, bq, cm, br, cn int32
	var bs, co, bt, cp, bu, cq, bv, cr, cs, bw, bx, by, e, bz, af, bA int32
	var ct, bB, H, q, bC, cu, ag, bD, bE, bF, I, cv, bG, bH, ah, bI int32
	var cw, bJ, J, r, bK, cx, ai, bL, bM, bN, K, cy, bO, bP, aj, bQ int32
	var cz, bR, L, s, bS, cA, ak, bT, bU, bV, N, cB, bW, bX, al, bY int32
	var cC, bZ, O, t, b0, cD, am, b1, b2, b3, cE, b int32
	_, _, _, _, _, _, _, _ = b6, b9, cc, cf, cu, cx, cA, cD
	b4 = m.G0
	g = b4 - 16
	switch l0 + -1 {
	case 0:
		goto j
	case 1:
		goto k
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[5])) = 5
	return -1
a:
	return b
k:
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if aS != 58 {
		aT = l1
		goto e
	}
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	if ch == 58 {
		goto l
	}
	return 0
j:
	d = 0
	an = int32(*(*int8)(unsafe.Add(a, uint32(l1))))
	P = an + -48
	if 9 < uint32(P) {
		b = d
		goto a
	}
	ao = int32(*(*int8)(unsafe.Add(a, uint32(l1)+1)))
	if uint32(ao+-48) <= 9 {
		goto m
	}
	as = P
	at = 1
n:
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(as)
	v = l1 + at
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if b7 != 46 {
		b = d
		goto a
	}
	au = v + 1
	av = int32(*(*int8)(unsafe.Add(a, uint32(au))))
	R = av + -48
	if 9 < uint32(R) {
		b = d
		goto a
	}
	aw = int32(*(*int8)(unsafe.Add(a, uint32(v)+2)))
	if uint32(aw+-48) <= 9 {
		goto o
	}
	aA = 1
	aB = R
p:
	*(*uint8)(unsafe.Add(a, uint32(l2)+1)) = uint8(aB)
	x = au + aA
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if ca != 46 {
		b = d
		goto a
	}
	aC = x + 1
	aD = int32(*(*int8)(unsafe.Add(a, uint32(aC))))
	T = aD + -48
	if 9 < uint32(T) {
		b = d
		goto a
	}
	aE = int32(*(*int8)(unsafe.Add(a, uint32(x)+2)))
	if uint32(aE+-48) <= 9 {
		goto q
	}
	aI = 1
	aJ = T
r:
	*(*uint8)(unsafe.Add(a, uint32(l2)+2)) = uint8(aJ)
	z = aC + aI
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if cd != 46 {
		b = d
		goto a
	}
	aK = z + 1
	aL = int32(*(*int8)(unsafe.Add(a, uint32(aK))))
	V = aL + -48
	if 9 < uint32(V) {
		b = d
		goto a
	}
	aM = int32(*(*int8)(unsafe.Add(a, uint32(z)+2)))
	if 9 < uint32(aM+-48) {
		aQ = V
		aR = 1
		goto s
	}
	if aL == 48 {
		b = d
		goto a
	}
	ce = int32(*(*int8)(unsafe.Add(a, uint32(z)+3)))
	aN = -48
	A = ce + aN
	o = 10
	aO = V*o + aM + aN
	cf = base.B2i32(uint32(A) < uint32(o))
	if uint32(A) < uint32(o) {
		goto t
	}
	W = aO
u:
	if 255 < uint32(W) {
		b = d
		goto a
	}
	if uint32(A) < uint32(o) {
		goto v
	}
	aP = 2
w:
	aQ = W
	aR = aP
s:
	*(*uint8)(unsafe.Add(a, uint32(l2)+3)) = uint8(aQ)
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(aK+aR))))
	return base.B2i32(cg == 0)
m:
	if an == 48 {
		b = d
		goto a
	}
	b5 = int32(*(*int8)(unsafe.Add(a, uint32(l1)+2)))
	ap = -48
	u = b5 + ap
	k = 10
	aq = P*k + ao + ap
	b6 = base.B2i32(uint32(u) < uint32(k))
	if uint32(u) < uint32(k) {
		goto x
	}
	Q = aq
y:
	if 255 < uint32(Q) {
		b = d
		goto a
	}
	if uint32(u) < uint32(k) {
		goto z
	}
	ar = 2
A:
	as = Q
	at = ar
	goto n
x:
	Q = u + aq*k
	goto y
z:
	ar = 3
	goto A
o:
	if av == 48 {
		b = d
		goto a
	}
	b8 = int32(*(*int8)(unsafe.Add(a, uint32(v)+3)))
	ax = -48
	w = b8 + ax
	l = 10
	ay = R*l + aw + ax
	b9 = base.B2i32(uint32(w) < uint32(l))
	if uint32(w) < uint32(l) {
		goto B
	}
	S = ay
C:
	if 255 < uint32(S) {
		b = d
		goto a
	}
	if uint32(w) < uint32(l) {
		goto D
	}
	az = 2
E:
	aA = az
	aB = S
	goto p
B:
	S = w + ay*l
	goto C
D:
	az = 3
	goto E
q:
	if aD == 48 {
		b = d
		goto a
	}
	cb = int32(*(*int8)(unsafe.Add(a, uint32(x)+3)))
	aF = -48
	y = cb + aF
	n = 10
	aG = T*n + aE + aF
	cc = base.B2i32(uint32(y) < uint32(n))
	if uint32(y) < uint32(n) {
		goto F
	}
	U = aG
G:
	if 255 < uint32(U) {
		b = d
		goto a
	}
	if uint32(y) < uint32(n) {
		goto H
	}
	aH = 2
I:
	aI = aH
	aJ = U
	goto r
F:
	U = y + aG*n
	goto G
H:
	aH = 3
	goto I
t:
	W = A + aO*o
	goto u
v:
	aP = 3
	goto w
e:
	f = 0
	h = aT
	X = aS
	i = -1
J:
	if X&255 != 58 {
		goto K
	}
	if i < 0 {
		goto L
	}
K:
	aU = base.I32_extend8_s(X)
	aV = aU + -48
	if uint32(aV) < 10 {
		Y = aV
		goto M
	}
	aW = aU | 32
	if 5 < uint32(aW+-97) {
		goto f
	}
	Y = aW + -87
M:
	aX = int32(*(*int8)(unsafe.Add(a, uint32(h)+1)))
	aY = aX + -48
	if uint32(aY) < 10 {
		a2 = aY
		goto g
	}
	aZ = aX | 32
	if uint32(aZ+-97) <= 5 {
		goto N
	}
	B = Y
	C = 1
c:
	*(*uint16)(unsafe.Add(a, uint32(g|f&7<<1))) = uint16(B)
	aa = h + C
	D = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	if D != 0 {
		goto O
	}
	if -1 < i {
		ac = f
		goto d
	}
	if f == 7 {
		ac = f
		goto d
	}
	return 0
l:
	aT = l1 + 1
	goto e
P:
	e = 0
	bz = int32(*(*int8)(unsafe.Add(a, uint32(j))))
	af = bz + -48
	if 9 < uint32(af) {
		b = e
		goto a
	}
	bA = int32(*(*int8)(unsafe.Add(a, uint32(j)+1)))
	if uint32(bA+-48) <= 9 {
		goto Q
	}
	bE = af
	bF = 1
R:
	*(*uint8)(unsafe.Add(a, uint32(l2)+12)) = uint8(bE)
	I = j + bF
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	if cv != 46 {
		b = e
		goto a
	}
	bG = I + 1
	bH = int32(*(*int8)(unsafe.Add(a, uint32(bG))))
	ah = bH + -48
	if 9 < uint32(ah) {
		b = e
		goto a
	}
	bI = int32(*(*int8)(unsafe.Add(a, uint32(I)+2)))
	if uint32(bI+-48) <= 9 {
		goto S
	}
	bM = 1
	bN = ah
T:
	*(*uint8)(unsafe.Add(a, uint32(l2)+13)) = uint8(bN)
	K = bG + bM
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	if cy != 46 {
		b = e
		goto a
	}
	bO = K + 1
	bP = int32(*(*int8)(unsafe.Add(a, uint32(bO))))
	aj = bP + -48
	if 9 < uint32(aj) {
		b = e
		goto a
	}
	bQ = int32(*(*int8)(unsafe.Add(a, uint32(K)+2)))
	if uint32(bQ+-48) <= 9 {
		goto U
	}
	bU = 1
	bV = aj
V:
	*(*uint8)(unsafe.Add(a, uint32(l2)+14)) = uint8(bV)
	N = bO + bU
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	if cB != 46 {
		b = e
		goto a
	}
	bW = N + 1
	bX = int32(*(*int8)(unsafe.Add(a, uint32(bW))))
	al = bX + -48
	if 9 < uint32(al) {
		b = e
		goto a
	}
	bY = int32(*(*int8)(unsafe.Add(a, uint32(N)+2)))
	if 9 < uint32(bY+-48) {
		b2 = al
		b3 = 1
		goto W
	}
	if bX == 48 {
		b = e
		goto a
	}
	cC = int32(*(*int8)(unsafe.Add(a, uint32(N)+3)))
	bZ = -48
	O = cC + bZ
	t = 10
	b0 = al*t + bY + bZ
	cD = base.B2i32(uint32(O) < uint32(t))
	if uint32(O) < uint32(t) {
		goto X
	}
	am = b0
Y:
	if 255 < uint32(am) {
		b = e
		goto a
	}
	if uint32(O) < uint32(t) {
		goto Z
	}
	b1 = 2
aa:
	b2 = am
	b3 = b1
W:
	*(*uint8)(unsafe.Add(a, uint32(l2)+15)) = uint8(b2)
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(bW+b3))))
	b = base.B2i32(cE == 0)
	goto a
h:
	f = f + 1
	h = bx
	X = bw
	i = by
	goto J
ab:
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+1)))
	bw = cs
	bx = aa + 1
	by = i
	goto h
b:
	bo = int32(*(*uint16)(unsafe.Add(a, uint32(g))))
	c = 8
	ck = bo<<(uint(c)%32) | int32(uint32(bo)>>(uint(c)%32))
	*(*uint16)(unsafe.Add(a, uint32(l2))) = uint16(ck)
	bp = int32(*(*uint16)(unsafe.Add(a, uint32(g)+2)))
	cl = bp<<(uint(c)%32) | int32(uint32(bp)>>(uint(c)%32))
	*(*uint16)(unsafe.Add(a, uint32(l2)+2)) = uint16(cl)
	bq = int32(*(*uint16)(unsafe.Add(a, uint32(g)+4)))
	cm = bq<<(uint(c)%32) | int32(uint32(bq)>>(uint(c)%32))
	*(*uint16)(unsafe.Add(a, uint32(l2)+4)) = uint16(cm)
	br = int32(*(*uint16)(unsafe.Add(a, uint32(g)+6)))
	cn = br<<(uint(c)%32) | int32(uint32(br)>>(uint(c)%32))
	*(*uint16)(unsafe.Add(a, uint32(l2)+6)) = uint16(cn)
	bs = int32(*(*uint16)(unsafe.Add(a, uint32(g)+8)))
	co = bs<<(uint(c)%32) | int32(uint32(bs)>>(uint(c)%32))
	*(*uint16)(unsafe.Add(a, uint32(l2)+8)) = uint16(co)
	bt = int32(*(*uint16)(unsafe.Add(a, uint32(g)+10)))
	cp = bt<<(uint(c)%32) | int32(uint32(bt)>>(uint(c)%32))
	*(*uint16)(unsafe.Add(a, uint32(l2)+10)) = uint16(cp)
	bu = int32(*(*uint16)(unsafe.Add(a, uint32(g)+12)))
	cq = bu<<(uint(c)%32) | int32(uint32(bu)>>(uint(c)%32))
	*(*uint16)(unsafe.Add(a, uint32(l2)+12)) = uint16(cq)
	bv = int32(*(*uint16)(unsafe.Add(a, uint32(g)+14)))
	cr = bv<<(uint(c)%32) | int32(uint32(bv)>>(uint(c)%32))
	*(*uint16)(unsafe.Add(a, uint32(l2)+14)) = uint16(cr)
	if G == 0 {
		goto P
	}
	return 1
i:
	bi = 1
	ae = g + ad<<(uint(bi)%32)
	bj = (p-ad)<<(uint(bi)%32) + 2
	if bj == 0 {
		goto ac
	}
	base.MemoryCopy(m, ae-p<<1+14, ae, bj)
ac:
	if 6 < p {
		j = E
		G = F
		goto b
	}
	bk = 7 - p
	bl = 1
	if bl < bk {
		goto ad
	}
	bm = bl
ae:
	bn = bm << 1
	if bn == 0 {
		j = E
		G = F
		goto b
	}
	base.MemoryFill(m, ae, int32(0), bn)
	j = E
	G = F
	goto b
g:
	a3 = a2 + Y<<4
	a4 = int32(*(*int8)(unsafe.Add(a, uint32(h)+2)))
	a5 = a4 + -48
	if uint32(a5) < 10 {
		a7 = a5
		goto af
	}
	a6 = a4 | 32
	if 5 < uint32(a6+-97) {
		goto ag
	}
	a7 = a6 + -87
af:
	a8 = a7 + a3<<4
	a9 = int32(*(*int8)(unsafe.Add(a, uint32(h)+3)))
	ba = a9 + -48
	if uint32(ba) < 10 {
		bc = ba
		goto ah
	}
	bb = a9 | 32
	if 5 < uint32(bb+-97) {
		goto ai
	}
	bc = bb + -87
ah:
	bd = 4
	B = bc + a8<<(uint(bd)%32)
	C = bd
	goto c
N:
	a2 = aZ + -87
	goto g
f:
	return 0
L:
	Z = 1
	ci = 0
	*(*uint16)(unsafe.Add(a, uint32(g|f&7<<(uint(Z)%32)))) = uint16(ci)
	a0 = h + Z
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1)))
	if a1 == 0 {
		p = f
		E = a0
		F = Z
		ad = f
		goto i
	}
	if f != 7 {
		bw = a1
		bx = a0
		by = f
		goto h
	}
	goto f
ai:
	B = a8
	C = 3
	goto c
ag:
	B = a3
	C = 2
	goto c
d:
	bg = 0
	bh = base.B2i32(D == bg)
	if i < bg {
		j = h
		G = bh
		goto b
	}
	p = ac
	E = h
	F = bh
	ad = i
	goto i
O:
	ab = 0
	if f == 7 {
		b = ab
		goto a
	}
	if D == 58 {
		goto ab
	}
	if D != 46 {
		b = ab
		goto a
	}
	if 5 < uint32(f) {
		goto aj
	}
	if i < 0 {
		b = ab
		goto a
	}
aj:
	be = 1
	bf = f + be
	cj = 0
	*(*uint16)(unsafe.Add(a, uint32(g|bf&7<<(uint(be)%32)))) = uint16(cj)
	ac = bf
	goto d
ad:
	bm = bk
	goto ae
Q:
	if bz == 48 {
		b = e
		goto a
	}
	ct = int32(*(*int8)(unsafe.Add(a, uint32(j)+2)))
	bB = -48
	H = ct + bB
	q = 10
	bC = af*q + bA + bB
	cu = base.B2i32(uint32(H) < uint32(q))
	if uint32(H) < uint32(q) {
		goto ak
	}
	ag = bC
al:
	if 255 < uint32(ag) {
		b = e
		goto a
	}
	if uint32(H) < uint32(q) {
		goto am
	}
	bD = 2
an:
	bE = ag
	bF = bD
	goto R
ak:
	ag = H + bC*q
	goto al
am:
	bD = 3
	goto an
S:
	if bH == 48 {
		b = e
		goto a
	}
	cw = int32(*(*int8)(unsafe.Add(a, uint32(I)+3)))
	bJ = -48
	J = cw + bJ
	r = 10
	bK = ah*r + bI + bJ
	cx = base.B2i32(uint32(J) < uint32(r))
	if uint32(J) < uint32(r) {
		goto ao
	}
	ai = bK
ap:
	if 255 < uint32(ai) {
		b = e
		goto a
	}
	if uint32(J) < uint32(r) {
		goto aq
	}
	bL = 2
ar:
	bM = bL
	bN = ai
	goto T
ao:
	ai = J + bK*r
	goto ap
aq:
	bL = 3
	goto ar
U:
	if bP == 48 {
		b = e
		goto a
	}
	cz = int32(*(*int8)(unsafe.Add(a, uint32(K)+3)))
	bR = -48
	L = cz + bR
	s = 10
	bS = aj*s + bQ + bR
	cA = base.B2i32(uint32(L) < uint32(s))
	if uint32(L) < uint32(s) {
		goto as
	}
	ak = bS
at:
	if 255 < uint32(ak) {
		b = e
		goto a
	}
	if uint32(L) < uint32(s) {
		goto au
	}
	bT = 2
av:
	bU = bT
	bV = ak
	goto V
as:
	ak = L + bS*s
	goto at
au:
	bT = 3
	goto av
X:
	am = O + b0*t
	goto Y
Z:
	b1 = 3
	goto aa
}
