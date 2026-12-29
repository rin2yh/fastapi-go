//go:build !arm64 && !amd64

package p80

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/guest/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p79"
	"unsafe"
)

func Fn185(m *base.Module, l0 int32) int32 {
	a := m.M
	var Q, R, i, t, S, T, be, U, V, W, X, bf, Y, bg, Z, bh int32
	var bi, j, aa, ab, bj, bk, ac, bl, ad, bm, ae, bn, bo, bp, k, af int32
	var bq, ag, ah, l, u, ai, aj, br, ak, al, am, an, bs, bt, ao, v int32
	var bu, bv, bw, ap, aq, ar, bx, by, bz, E, bA, as, bB, at, au, bC int32
	var n, av, aw, bD, bE, ax, bF, ay, bG, az, bH, bI, bJ, w, aA, bK int32
	var aB, o, p, aC, F, q, bL, aD, bM, aE, bN, aF, aG, r, aH, aI int32
	var aJ, aK, bO, bP, bQ, G, bR, aL, bS, aM, aN, aO, bT, s, aP, aQ int32
	var bU, bV, aR, bW, aS, bX, aT, bY, bZ, b0, x, aU, b1, d, y, b int32
	var b2, b3, H, b4, I, f, b5, c, aV, aW, e, aX, z, A, b6, B int32
	var b7, b8, b9, ca, aY, cb, cc, aZ, cd, J, a0, C, a1, a2, ce, cf int32
	var a3, a4, cg, ch, K, ci, cj, ck, g, cl, L, a5, h, N, O, a6 int32
	var cm, a7, cn, co, cp, cq, cr, a8, a9, ba, cs, bb, ct, cu, D, cv int32
	var cw, cx, cy, bc, cz, P, bd, cA int32
	_, _, _, _, _, _ = bv, b3, b4, b5, cw, cy
	Q = l0 + 88
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = R + 1
	if R == 4000 {
		goto f
	}
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	if i != 0 {
		goto t
	}
	Fn4734(m, 16797950, 17037819)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	Y = 0
	bg = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bg != 0 {
		P = Y
		goto c
	}
	Z = l0 + 8
	bh = *(*int32)(unsafe.Add(a, uint32(Z)))
	bi = m.G0
	j = bi - 16
	m.G0 = j
	aa = l0 + 88
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = ab + 1
	if ab == 4000 {
		goto u
	}
	bj = Fn4805(m)
	a = m.M
	bk = Fn3721(m, bj, 1)
	a = m.M
	if bk == 0 {
		goto v
	}
u:
	Fn95(m, l0)
	a = m.M
v:
	ac = 0
	bl = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bl != 0 {
		k = ac
		goto h
	}
	ad = l0 + 8
	bm = *(*int32)(unsafe.Add(a, uint32(ad)))
	ae = Fn165(m, l0)
	a = m.M
	if ae == 0 {
		goto i
	}
	bn = Fn405(m, l0)
	a = m.M
	bo = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bo != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = bn
	*(*int32)(unsafe.Add(a, uint32(j))) = ae
	bp = Fn96(m, l0, j)
	a = m.M
	k = bp
h:
	af = l0 + 88
	bq = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(af))) = bq + -1
	m.G0 = j + 16
	if k == 0 {
		goto j
	}
	ag = l0 + 88
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = ah + 1
	if ah == 4000 {
		goto k
	}
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	if l != 0 {
		goto w
	}
	Fn4734(m, 16797950, 17037819)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	bf = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4116(m, bf, 16915269)
	a = m.M
	goto g
t:
	t = m.G0
	S = *(*int32)(unsafe.Add(a, uint32(i+788)))
	T = 8192
	if uint32(S+T) < uint32(t) {
		X = 0
		goto x
	}
	be = *(*int32)(unsafe.Add(a, uint32(i+792)))
	if be != 0 {
		V = 1
		W = S
		goto y
	}
	Fn3722(m, i)
	a = m.M
	U = *(*int32)(unsafe.Add(a, uint32(i+788)))
	V = base.B2i32(uint32(t) <= uint32(U+T))
	W = U
y:
	X = V & base.B2i32(uint32(W+-16384) <= uint32(t))
x:
	m.G0 = t
	if X == 0 {
		goto g
	}
	goto f
c:
	bd = l0 + 88
	cA = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = cA + -1
	return P
j:
	*(*int32)(unsafe.Add(a, uint32(Z))) = bh
	P = Y
	goto c
i:
	*(*int32)(unsafe.Add(a, uint32(ad))) = bm
	k = ac
	goto h
l:
	bt = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bt != 0 {
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	v = Fn2362(m, 4)
	a = m.M
	if v != 0 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	bu = *(*int32)(unsafe.Add(a, _consts[0]))
	bv = Fn1132(m, bu)
	a = m.M
a:
	bc = l0 + 88
	cz = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = cz + -1
	goto j
k:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	bs = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4116(m, bs, 16915269)
	a = m.M
	goto l
w:
	u = m.G0
	ai = *(*int32)(unsafe.Add(a, uint32(l+788)))
	aj = 8192
	if uint32(ai+aj) < uint32(u) {
		an = 0
		goto A
	}
	br = *(*int32)(unsafe.Add(a, uint32(l+792)))
	if br != 0 {
		al = 1
		am = ai
		goto B
	}
	Fn3722(m, l)
	a = m.M
	ak = *(*int32)(unsafe.Add(a, uint32(l+788)))
	al = base.B2i32(uint32(u) <= uint32(ak+aj))
	am = ak
B:
	an = al & base.B2i32(uint32(am+-16384) <= uint32(u))
A:
	m.G0 = u
	if an == 0 {
		goto l
	}
	goto k
z:
	bw = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bw != 0 {
		goto a
	}
	ap = 0
	aq = 12
	ar = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	bx = *(*int32)(unsafe.Add(a, uint32(l0+aq)))
	if ar != bx {
		E = ar
		goto C
	}
	by = Fn64(m, l0)
	a = m.M
	if by < 0 {
		goto D
	}
	bz = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	E = bz
C:
	bA = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	as = *(*int32)(unsafe.Add(a, uint32(bA+E<<2)))
	bB = *(*int32)(unsafe.Add(a, uint32(as)))
	if bB != aq {
		at = 0
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = E + 1
	at = as
E:
	au = at
F:
	if au == 0 {
		d = v
		y = ao
		b = ap
		goto b
	}
	bC = m.G0
	n = bC - 16
	m.G0 = n
	av = l0 + 88
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(av))) = aw + 1
	if aw == 4000 {
		goto G
	}
	bD = Fn4805(m)
	a = m.M
	bE = Fn3721(m, bD, 1)
	a = m.M
	if bE == 0 {
		goto H
	}
G:
	Fn95(m, l0)
	a = m.M
H:
	ax = 0
	bF = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bF != 0 {
		w = ax
		goto m
	}
	ay = l0 + 8
	bG = *(*int32)(unsafe.Add(a, uint32(ay)))
	az = Fn165(m, l0)
	a = m.M
	if az == 0 {
		goto n
	}
	bH = Fn405(m, l0)
	a = m.M
	bI = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bI != 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = bH
	*(*int32)(unsafe.Add(a, uint32(n))) = az
	bJ = Fn96(m, l0, n)
	a = m.M
	w = bJ
m:
	aA = l0 + 88
	bK = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = bK + -1
	m.G0 = n + 16
	if w == 0 {
		d = v
		y = ao
		b = ap
		goto b
	}
	aB = 0
	o = v
	p = aB
	aC = w
	F = aB
	q = 1
I:
	bL = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bL == 0 {
		goto o
	}
	aD = 0
	bM = *(*int32)(unsafe.Add(a, _consts[0]))
	aE = *(*int32)(unsafe.Add(a, uint32(bM+88)))
	if aE == aD {
		aF = aD
		goto J
	}
	bN = *(*int32)(unsafe.Add(a, uint32(aE+4)))
	aF = bN
J:
	if aF == 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	Fn2365(m, o)
	a = m.M
	goto a
K:
	Fn2365(m, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	cx = *(*int32)(unsafe.Add(a, _consts[0]))
	cy = Fn1132(m, cx)
	a = m.M
	goto a
L:
	Fn2365(m, o)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	cv = *(*int32)(unsafe.Add(a, _consts[0]))
	cw = Fn1132(m, cv)
	a = m.M
	goto a
b:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = y
	b2 = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if uint32(b) < 1073741825 {
		goto M
	}
	b3 = Fn4137(m)
	a = m.M
	c = 0
d:
	if c == 0 {
		goto K
	}
	if b < 1 {
		goto p
	}
	aV = b & 3
	if uint32(b) < 4 {
		a0 = 0
		goto N
	}
	aW = 0
	e = aW
	aX = aW
O:
	z = 4
	A = c + z
	b6 = *(*int32)(unsafe.Add(a, uint32(A)))
	B = d + e
	b7 = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(b6+e))) = b7
	b8 = *(*int32)(unsafe.Add(a, uint32(A)))
	b9 = *(*int32)(unsafe.Add(a, uint32(B+z)))
	*(*int32)(unsafe.Add(a, uint32(b8+e+z))) = b9
	ca = *(*int32)(unsafe.Add(a, uint32(A)))
	aY = 8
	cb = *(*int32)(unsafe.Add(a, uint32(B+aY)))
	*(*int32)(unsafe.Add(a, uint32(ca+e+aY))) = cb
	cc = *(*int32)(unsafe.Add(a, uint32(A)))
	aZ = 12
	cd = *(*int32)(unsafe.Add(a, uint32(B+aZ)))
	*(*int32)(unsafe.Add(a, uint32(cc+e+aZ))) = cd
	J = aX + z
	if b&2147483644 != J {
		e = e + 16
		aX = J
		goto O
	}
	if aV == 0 {
		goto p
	}
	a0 = J
N:
	C = a0 << 2
	a1 = aV
P:
	a2 = 4
	ce = *(*int32)(unsafe.Add(a, uint32(c+a2)))
	cf = *(*int32)(unsafe.Add(a, uint32(d+C)))
	*(*int32)(unsafe.Add(a, uint32(ce+C))) = cf
	a3 = a1 + -1
	if a3 != 0 {
		C = C + a2
		a1 = a3
		goto P
	}
p:
	Fn2365(m, d)
	a = m.M
	a4 = l0 + 88
	cg = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = cg + -1
	if c != 0 {
		goto Q
	}
	ch = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	K = Fn3603(m, 1, ch)
	a = m.M
	if K != 0 {
		goto R
	}
	D = 0
e:
	P = D
	goto c
D:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	au = 0
	goto F
n:
	*(*int32)(unsafe.Add(a, uint32(ay))) = bG
	w = ax
	goto m
S:
	d = r
	y = aI
	b = p + 1
	goto b
T:
	d = r
	y = aI
	b = p + 1
	goto b
o:
	if p != q {
		r = o
		aH = q
		goto U
	}
	aG = Fn2364(m, o, q<<3)
	a = m.M
	if aG == 0 {
		goto L
	}
	r = aG
	aH = q << 1
U:
	*(*int32)(unsafe.Add(a, uint32(r+F))) = aC
	aI = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	aJ = 12
	aK = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	bO = *(*int32)(unsafe.Add(a, uint32(l0+aJ)))
	if aK != bO {
		G = aK
		goto V
	}
	bP = Fn64(m, l0)
	a = m.M
	if bP < 0 {
		goto W
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	G = bQ
V:
	bR = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	aL = *(*int32)(unsafe.Add(a, uint32(bR+G<<2)))
	bS = *(*int32)(unsafe.Add(a, uint32(aL)))
	if bS != aJ {
		aM = 0
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = G + 1
	aM = aL
X:
	aN = aM
Y:
	if aN == 0 {
		goto T
	}
	aO = 1
	bT = m.G0
	s = bT - 16
	m.G0 = s
	aP = l0 + 88
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aQ + aO
	if aQ == 4000 {
		goto Z
	}
	bU = Fn4805(m)
	a = m.M
	bV = Fn3721(m, bU, 1)
	a = m.M
	if bV == 0 {
		goto aa
	}
Z:
	Fn95(m, l0)
	a = m.M
aa:
	aR = 0
	bW = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bW != 0 {
		x = aR
		goto q
	}
	aS = l0 + 8
	bX = *(*int32)(unsafe.Add(a, uint32(aS)))
	aT = Fn165(m, l0)
	a = m.M
	if aT == 0 {
		goto r
	}
	bY = Fn405(m, l0)
	a = m.M
	bZ = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bZ != 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = bY
	*(*int32)(unsafe.Add(a, uint32(s))) = aT
	b0 = Fn96(m, l0, s)
	a = m.M
	x = b0
q:
	aU = l0 + 88
	b1 = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = b1 + -1
	m.G0 = s + 16
	if x == 0 {
		goto S
	}
	o = r
	p = p + aO
	aC = x
	F = F + 4
	q = aH
	goto I
W:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	aN = 0
	goto Y
r:
	*(*int32)(unsafe.Add(a, uint32(aS))) = bX
	x = aR
	goto q
M:
	if b != 0 {
		goto ab
	}
	H = 0
ac:
	if !(uint32(H) < 4294967284) {
		b4 = Fn4137(m)
		a = m.M
		c = 0
		goto d
	}
	I = H + 12
	f = Fn4698(m, b2, I)
	a = m.M
	if f != 0 {
		goto ad
	}
	b5 = Fn4137(m)
	a = m.M
	c = 0
	goto d
ab:
	H = b<<2 + -4
	goto ac
ad:
	if I == 0 {
		goto ae
	}
	base.MemoryFill(m, f, int32(0), I)
ae:
	*(*int32)(unsafe.Add(a, uint32(f+4))) = f + 8
	*(*int32)(unsafe.Add(a, uint32(f))) = b
	c = f
	goto d
Q:
	cj = *(*int32)(unsafe.Add(a, uint32(c)))
	ck = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	g = Fn3603(m, cj+1, ck)
	a = m.M
	if g != 0 {
		goto af
	}
	D = 0
	goto e
R:
	ci = *(*int32)(unsafe.Add(a, uint32(K+4)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = k
	D = K
	goto e
af:
	cl = *(*int32)(unsafe.Add(a, uint32(g+4)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = k
	L = *(*int32)(unsafe.Add(a, uint32(g)))
	if L < 2 {
		goto s
	}
	if L == 2 {
		a9 = 1
		goto ag
	}
	a5 = L + -1
	h = 4
	N = 0
ah:
	O = 4
	a6 = g + O
	cm = *(*int32)(unsafe.Add(a, uint32(a6)))
	a7 = c + O
	cn = *(*int32)(unsafe.Add(a, uint32(a7)))
	co = *(*int32)(unsafe.Add(a, uint32(cn+h+-4)))
	*(*int32)(unsafe.Add(a, uint32(cm+h))) = co
	cp = *(*int32)(unsafe.Add(a, uint32(a6)))
	cq = *(*int32)(unsafe.Add(a, uint32(a7)))
	cr = *(*int32)(unsafe.Add(a, uint32(cq+h)))
	*(*int32)(unsafe.Add(a, uint32(cp+h+O))) = cr
	a8 = N + 2
	if a5&-2 != a8 {
		h = h + 8
		N = a8
		goto ah
	}
	if a5&1 == 0 {
		goto s
	}
	a9 = N + 3
ag:
	ba = 4
	cs = *(*int32)(unsafe.Add(a, uint32(g+ba)))
	bb = a9 << 2
	ct = *(*int32)(unsafe.Add(a, uint32(c+ba)))
	cu = *(*int32)(unsafe.Add(a, uint32(ct+bb+-4)))
	*(*int32)(unsafe.Add(a, uint32(cs+bb))) = cu
s:
	D = g
	goto e
}
func Fn186(m *base.Module, l0 int32) int32 {
	a := m.M
	var Q, R, i, t, S, T, be, U, V, W, X, bf, Y, bg, Z, bh int32
	var bi, j, aa, ab, bj, bk, ac, bl, ad, bm, ae, bn, bo, bp, k, af int32
	var bq, ag, ah, l, u, ai, aj, br, ak, al, am, an, bs, bt, ao, v int32
	var bu, bv, bw, ap, aq, ar, bx, by, bz, E, bA, as, bB, at, au, bC int32
	var n, av, aw, bD, bE, ax, bF, ay, bG, az, bH, bI, bJ, w, aA, bK int32
	var aB, o, p, aC, F, q, bL, aD, bM, aE, bN, aF, aG, r, aH, aI int32
	var aJ, aK, bO, bP, bQ, G, bR, aL, bS, aM, aN, aO, bT, s, aP, aQ int32
	var bU, bV, aR, bW, aS, bX, aT, bY, bZ, b0, x, aU, b1, d, y, b int32
	var b2, b3, H, b4, I, f, b5, c, aV, aW, e, aX, z, A, b6, B int32
	var b7, b8, b9, ca, aY, cb, cc, aZ, cd, J, a0, C, a1, a2, ce, cf int32
	var a3, a4, cg, ch, K, ci, cj, ck, g, cl, L, a5, h, N, O, a6 int32
	var cm, a7, cn, co, cp, cq, cr, a8, a9, ba, cs, bb, ct, cu, D, cv int32
	var cw, cx, cy, bc, cz, P, bd, cA int32
	_, _, _, _, _, _ = bv, b3, b4, b5, cw, cy
	Q = l0 + 88
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = R + 1
	if R == 4000 {
		goto f
	}
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	if i != 0 {
		goto t
	}
	Fn4734(m, 16797950, 17037819)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	Y = 0
	bg = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bg != 0 {
		P = Y
		goto c
	}
	Z = l0 + 8
	bh = *(*int32)(unsafe.Add(a, uint32(Z)))
	bi = m.G0
	j = bi - 16
	m.G0 = j
	aa = l0 + 88
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = ab + 1
	if ab == 4000 {
		goto u
	}
	bj = Fn4805(m)
	a = m.M
	bk = Fn3721(m, bj, 1)
	a = m.M
	if bk == 0 {
		goto v
	}
u:
	Fn95(m, l0)
	a = m.M
v:
	ac = 0
	bl = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bl != 0 {
		k = ac
		goto h
	}
	ad = l0 + 8
	bm = *(*int32)(unsafe.Add(a, uint32(ad)))
	ae = Fn162(m, l0)
	a = m.M
	if ae == 0 {
		goto i
	}
	bn = Fn405(m, l0)
	a = m.M
	bo = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bo != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = bn
	*(*int32)(unsafe.Add(a, uint32(j))) = ae
	bp = Fn96(m, l0, j)
	a = m.M
	k = bp
h:
	af = l0 + 88
	bq = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(af))) = bq + -1
	m.G0 = j + 16
	if k == 0 {
		goto j
	}
	ag = l0 + 88
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = ah + 1
	if ah == 4000 {
		goto k
	}
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	if l != 0 {
		goto w
	}
	Fn4734(m, 16797950, 17037819)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	bf = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4116(m, bf, 16915269)
	a = m.M
	goto g
t:
	t = m.G0
	S = *(*int32)(unsafe.Add(a, uint32(i+788)))
	T = 8192
	if uint32(S+T) < uint32(t) {
		X = 0
		goto x
	}
	be = *(*int32)(unsafe.Add(a, uint32(i+792)))
	if be != 0 {
		V = 1
		W = S
		goto y
	}
	Fn3722(m, i)
	a = m.M
	U = *(*int32)(unsafe.Add(a, uint32(i+788)))
	V = base.B2i32(uint32(t) <= uint32(U+T))
	W = U
y:
	X = V & base.B2i32(uint32(W+-16384) <= uint32(t))
x:
	m.G0 = t
	if X == 0 {
		goto g
	}
	goto f
c:
	bd = l0 + 88
	cA = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = cA + -1
	return P
j:
	*(*int32)(unsafe.Add(a, uint32(Z))) = bh
	P = Y
	goto c
i:
	*(*int32)(unsafe.Add(a, uint32(ad))) = bm
	k = ac
	goto h
l:
	bt = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bt != 0 {
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	v = Fn2362(m, 4)
	a = m.M
	if v != 0 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	bu = *(*int32)(unsafe.Add(a, _consts[0]))
	bv = Fn1132(m, bu)
	a = m.M
a:
	bc = l0 + 88
	cz = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = cz + -1
	goto j
k:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	bs = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4116(m, bs, 16915269)
	a = m.M
	goto l
w:
	u = m.G0
	ai = *(*int32)(unsafe.Add(a, uint32(l+788)))
	aj = 8192
	if uint32(ai+aj) < uint32(u) {
		an = 0
		goto A
	}
	br = *(*int32)(unsafe.Add(a, uint32(l+792)))
	if br != 0 {
		al = 1
		am = ai
		goto B
	}
	Fn3722(m, l)
	a = m.M
	ak = *(*int32)(unsafe.Add(a, uint32(l+788)))
	al = base.B2i32(uint32(u) <= uint32(ak+aj))
	am = ak
B:
	an = al & base.B2i32(uint32(am+-16384) <= uint32(u))
A:
	m.G0 = u
	if an == 0 {
		goto l
	}
	goto k
z:
	bw = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bw != 0 {
		goto a
	}
	ap = 0
	aq = 12
	ar = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	bx = *(*int32)(unsafe.Add(a, uint32(l0+aq)))
	if ar != bx {
		E = ar
		goto C
	}
	by = Fn64(m, l0)
	a = m.M
	if by < 0 {
		goto D
	}
	bz = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	E = bz
C:
	bA = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	as = *(*int32)(unsafe.Add(a, uint32(bA+E<<2)))
	bB = *(*int32)(unsafe.Add(a, uint32(as)))
	if bB != aq {
		at = 0
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = E + 1
	at = as
E:
	au = at
F:
	if au == 0 {
		d = v
		y = ao
		b = ap
		goto b
	}
	bC = m.G0
	n = bC - 16
	m.G0 = n
	av = l0 + 88
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(av))) = aw + 1
	if aw == 4000 {
		goto G
	}
	bD = Fn4805(m)
	a = m.M
	bE = Fn3721(m, bD, 1)
	a = m.M
	if bE == 0 {
		goto H
	}
G:
	Fn95(m, l0)
	a = m.M
H:
	ax = 0
	bF = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bF != 0 {
		w = ax
		goto m
	}
	ay = l0 + 8
	bG = *(*int32)(unsafe.Add(a, uint32(ay)))
	az = Fn162(m, l0)
	a = m.M
	if az == 0 {
		goto n
	}
	bH = Fn405(m, l0)
	a = m.M
	bI = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bI != 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = bH
	*(*int32)(unsafe.Add(a, uint32(n))) = az
	bJ = Fn96(m, l0, n)
	a = m.M
	w = bJ
m:
	aA = l0 + 88
	bK = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = bK + -1
	m.G0 = n + 16
	if w == 0 {
		d = v
		y = ao
		b = ap
		goto b
	}
	aB = 0
	o = v
	p = aB
	aC = w
	F = aB
	q = 1
I:
	bL = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bL == 0 {
		goto o
	}
	aD = 0
	bM = *(*int32)(unsafe.Add(a, _consts[0]))
	aE = *(*int32)(unsafe.Add(a, uint32(bM+88)))
	if aE == aD {
		aF = aD
		goto J
	}
	bN = *(*int32)(unsafe.Add(a, uint32(aE+4)))
	aF = bN
J:
	if aF == 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	Fn2365(m, o)
	a = m.M
	goto a
K:
	Fn2365(m, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	cx = *(*int32)(unsafe.Add(a, _consts[0]))
	cy = Fn1132(m, cx)
	a = m.M
	goto a
L:
	Fn2365(m, o)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	cv = *(*int32)(unsafe.Add(a, _consts[0]))
	cw = Fn1132(m, cv)
	a = m.M
	goto a
b:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = y
	b2 = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if uint32(b) < 1073741825 {
		goto M
	}
	b3 = Fn4137(m)
	a = m.M
	c = 0
d:
	if c == 0 {
		goto K
	}
	if b < 1 {
		goto p
	}
	aV = b & 3
	if uint32(b) < 4 {
		a0 = 0
		goto N
	}
	aW = 0
	e = aW
	aX = aW
O:
	z = 4
	A = c + z
	b6 = *(*int32)(unsafe.Add(a, uint32(A)))
	B = d + e
	b7 = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(b6+e))) = b7
	b8 = *(*int32)(unsafe.Add(a, uint32(A)))
	b9 = *(*int32)(unsafe.Add(a, uint32(B+z)))
	*(*int32)(unsafe.Add(a, uint32(b8+e+z))) = b9
	ca = *(*int32)(unsafe.Add(a, uint32(A)))
	aY = 8
	cb = *(*int32)(unsafe.Add(a, uint32(B+aY)))
	*(*int32)(unsafe.Add(a, uint32(ca+e+aY))) = cb
	cc = *(*int32)(unsafe.Add(a, uint32(A)))
	aZ = 12
	cd = *(*int32)(unsafe.Add(a, uint32(B+aZ)))
	*(*int32)(unsafe.Add(a, uint32(cc+e+aZ))) = cd
	J = aX + z
	if b&2147483644 != J {
		e = e + 16
		aX = J
		goto O
	}
	if aV == 0 {
		goto p
	}
	a0 = J
N:
	C = a0 << 2
	a1 = aV
P:
	a2 = 4
	ce = *(*int32)(unsafe.Add(a, uint32(c+a2)))
	cf = *(*int32)(unsafe.Add(a, uint32(d+C)))
	*(*int32)(unsafe.Add(a, uint32(ce+C))) = cf
	a3 = a1 + -1
	if a3 != 0 {
		C = C + a2
		a1 = a3
		goto P
	}
p:
	Fn2365(m, d)
	a = m.M
	a4 = l0 + 88
	cg = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = cg + -1
	if c != 0 {
		goto Q
	}
	ch = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	K = Fn3603(m, 1, ch)
	a = m.M
	if K != 0 {
		goto R
	}
	D = 0
e:
	P = D
	goto c
D:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	au = 0
	goto F
n:
	*(*int32)(unsafe.Add(a, uint32(ay))) = bG
	w = ax
	goto m
S:
	d = r
	y = aI
	b = p + 1
	goto b
T:
	d = r
	y = aI
	b = p + 1
	goto b
o:
	if p != q {
		r = o
		aH = q
		goto U
	}
	aG = Fn2364(m, o, q<<3)
	a = m.M
	if aG == 0 {
		goto L
	}
	r = aG
	aH = q << 1
U:
	*(*int32)(unsafe.Add(a, uint32(r+F))) = aC
	aI = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	aJ = 12
	aK = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	bO = *(*int32)(unsafe.Add(a, uint32(l0+aJ)))
	if aK != bO {
		G = aK
		goto V
	}
	bP = Fn64(m, l0)
	a = m.M
	if bP < 0 {
		goto W
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	G = bQ
V:
	bR = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	aL = *(*int32)(unsafe.Add(a, uint32(bR+G<<2)))
	bS = *(*int32)(unsafe.Add(a, uint32(aL)))
	if bS != aJ {
		aM = 0
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = G + 1
	aM = aL
X:
	aN = aM
Y:
	if aN == 0 {
		goto T
	}
	aO = 1
	bT = m.G0
	s = bT - 16
	m.G0 = s
	aP = l0 + 88
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aQ + aO
	if aQ == 4000 {
		goto Z
	}
	bU = Fn4805(m)
	a = m.M
	bV = Fn3721(m, bU, 1)
	a = m.M
	if bV == 0 {
		goto aa
	}
Z:
	Fn95(m, l0)
	a = m.M
aa:
	aR = 0
	bW = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bW != 0 {
		x = aR
		goto q
	}
	aS = l0 + 8
	bX = *(*int32)(unsafe.Add(a, uint32(aS)))
	aT = Fn162(m, l0)
	a = m.M
	if aT == 0 {
		goto r
	}
	bY = Fn405(m, l0)
	a = m.M
	bZ = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bZ != 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = bY
	*(*int32)(unsafe.Add(a, uint32(s))) = aT
	b0 = Fn96(m, l0, s)
	a = m.M
	x = b0
q:
	aU = l0 + 88
	b1 = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = b1 + -1
	m.G0 = s + 16
	if x == 0 {
		goto S
	}
	o = r
	p = p + aO
	aC = x
	F = F + 4
	q = aH
	goto I
W:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	aN = 0
	goto Y
r:
	*(*int32)(unsafe.Add(a, uint32(aS))) = bX
	x = aR
	goto q
M:
	if b != 0 {
		goto ab
	}
	H = 0
ac:
	if !(uint32(H) < 4294967284) {
		b4 = Fn4137(m)
		a = m.M
		c = 0
		goto d
	}
	I = H + 12
	f = Fn4698(m, b2, I)
	a = m.M
	if f != 0 {
		goto ad
	}
	b5 = Fn4137(m)
	a = m.M
	c = 0
	goto d
ab:
	H = b<<2 + -4
	goto ac
ad:
	if I == 0 {
		goto ae
	}
	base.MemoryFill(m, f, int32(0), I)
ae:
	*(*int32)(unsafe.Add(a, uint32(f+4))) = f + 8
	*(*int32)(unsafe.Add(a, uint32(f))) = b
	c = f
	goto d
Q:
	cj = *(*int32)(unsafe.Add(a, uint32(c)))
	ck = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	g = Fn3603(m, cj+1, ck)
	a = m.M
	if g != 0 {
		goto af
	}
	D = 0
	goto e
R:
	ci = *(*int32)(unsafe.Add(a, uint32(K+4)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = k
	D = K
	goto e
af:
	cl = *(*int32)(unsafe.Add(a, uint32(g+4)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = k
	L = *(*int32)(unsafe.Add(a, uint32(g)))
	if L < 2 {
		goto s
	}
	if L == 2 {
		a9 = 1
		goto ag
	}
	a5 = L + -1
	h = 4
	N = 0
ah:
	O = 4
	a6 = g + O
	cm = *(*int32)(unsafe.Add(a, uint32(a6)))
	a7 = c + O
	cn = *(*int32)(unsafe.Add(a, uint32(a7)))
	co = *(*int32)(unsafe.Add(a, uint32(cn+h+-4)))
	*(*int32)(unsafe.Add(a, uint32(cm+h))) = co
	cp = *(*int32)(unsafe.Add(a, uint32(a6)))
	cq = *(*int32)(unsafe.Add(a, uint32(a7)))
	cr = *(*int32)(unsafe.Add(a, uint32(cq+h)))
	*(*int32)(unsafe.Add(a, uint32(cp+h+O))) = cr
	a8 = N + 2
	if a5&-2 != a8 {
		h = h + 8
		N = a8
		goto ah
	}
	if a5&1 == 0 {
		goto s
	}
	a9 = N + 3
ag:
	ba = 4
	cs = *(*int32)(unsafe.Add(a, uint32(g+ba)))
	bb = a9 << 2
	ct = *(*int32)(unsafe.Add(a, uint32(c+ba)))
	cu = *(*int32)(unsafe.Add(a, uint32(ct+bb+-4)))
	*(*int32)(unsafe.Add(a, uint32(cs+bb))) = cu
s:
	D = g
	goto e
}
func Fn228(m *base.Module, l0 int32) int32 {
	a := m.M
	var bb, g, S, T, o, w, U, V, bc, W, X, Y, Z, bd, aa, ab int32
	var be, bf, bg, ac, bh, bi, ad, p, bj, ae, bk, bl, af, z, ag, bm int32
	var e, h, ah, ai, bn, bo, aj, q, bp, ak, bq, i, al, br, am, bs int32
	var an, bt, ao, bu, bv, ap, bw, A, x, f, B, aq, r, y, ar, as int32
	var bx, at, au, av, aw, by, s, bz, j, bA, bB, bC, bD, ax, ay, az int32
	var C, aA, bE, bF, bG, D, bH, aB, bI, aC, aD, E, F, G, bJ, H int32
	var aE, I, aF, aG, t, aH, bK, bL, bM, bN, bO, bP, bQ, c, k, bR int32
	var aI, bS, aJ, bT, aK, bU, J, aL, bV, bW, bX, K, bY, aM, bZ, aN int32
	var aO, L, N, O, b0, P, aP, Q, aQ, aR, u, aS, b1, b2, b3, b4 int32
	var b5, b6, b7, d, l, b8, aT, b9, aU, ca, aV, cb, cc, cd, aW, b int32
	var aX, aY, ce, aZ, a0, cf, cg, a1, v, ch, a2, ci, n, a3, cj, a4 int32
	var ck, a5, cl, a6, cm, cn, a7, co, R, a8, cp, cq, cr, a9, ba int32
	bb = m.G0
	g = bb - 16
	m.G0 = g
	S = l0 + 88
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(S))) = T + 1
	if T == 4000 {
		goto g
	}
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	if o != 0 {
		goto u
	}
	Fn4734(m, 16797950, 17037819)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = 0
	aa = 12
	ab = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	be = *(*int32)(unsafe.Add(a, uint32(l0+aa)))
	if ab != be {
		ac = ab
		goto v
	}
	bf = Fn64(m, l0)
	a = m.M
	if bf < 0 {
		goto w
	}
	bg = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	ac = bg
v:
	bh = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	bi = *(*int32)(unsafe.Add(a, uint32(bh+ac<<2)))
	ad = *(*int32)(unsafe.Add(a, uint32(bi+28)))
	if ad == 0 {
		goto i
	}
	p = ad
x:
	bj = *(*int32)(unsafe.Add(a, uint32(p)))
	if bj != 1138 {
		goto y
	}
	ae = 8
	bk = *(*int32)(unsafe.Add(a, uint32(p+ae)))
	*(*int32)(unsafe.Add(a, uint32(l0+ae))) = bk
	bl = *(*int32)(unsafe.Add(a, uint32(p+4)))
	*(*int32)(unsafe.Add(a, uint32(g+aa))) = bl
	z = 1
j:
	if z == 0 {
		goto z
	}
	ag = l0 + 88
	bm = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = bm + -1
k:
	cq = *(*int32)(unsafe.Add(a, uint32(g)+12))
	ba = cq
A:
	m.G0 = g + 16
	return ba
g:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	bd = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4116(m, bd, 16915269)
	a = m.M
	goto h
u:
	w = m.G0
	U = *(*int32)(unsafe.Add(a, uint32(o+788)))
	V = 8192
	if uint32(U+V) < uint32(w) {
		Z = 0
		goto B
	}
	bc = *(*int32)(unsafe.Add(a, uint32(o+792)))
	if bc != 0 {
		X = 1
		Y = U
		goto C
	}
	Fn3722(m, o)
	a = m.M
	W = *(*int32)(unsafe.Add(a, uint32(o+788)))
	X = base.B2i32(uint32(w) <= uint32(W+V))
	Y = W
C:
	Z = X & base.B2i32(uint32(Y+-16384) <= uint32(w))
B:
	m.G0 = w
	if Z == 0 {
		goto h
	}
	goto g
l:
	*(*int32)(unsafe.Add(a, uint32(l0+88))) = a9 + -1
	ba = 0
	goto A
b:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	cr = *(*int32)(unsafe.Add(a, uint32(l0+88)))
	a9 = cr + -1
	goto l
z:
	e = l0 + 8
	h = *(*int32)(unsafe.Add(a, uint32(e)))
	ah = 1138
	ai = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bn = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	bo = *(*int32)(unsafe.Add(a, uint32(bn+h<<2)))
	aj = *(*int32)(unsafe.Add(a, uint32(bo+28)))
	if aj == 0 {
		goto D
	}
	q = aj
E:
	bp = *(*int32)(unsafe.Add(a, uint32(q)))
	if bp == ah {
		goto F
	}
	ak = *(*int32)(unsafe.Add(a, uint32(q+12)))
	if ak != 0 {
		q = ak
		goto E
	}
D:
	bq = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	i = Fn4698(m, bq, 16)
	a = m.M
	if i != 0 {
		goto G
	}
	A = -1
m:
	if A != 0 {
		goto n
	}
	x = l0 + 88
	f = l0 + 60
	B = h
H:
	*(*int32)(unsafe.Add(a, uint32(e))) = h
	aq = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(x))) = aq + 1
	if aq == 4000 {
		goto o
	}
	r = *(*int32)(unsafe.Add(a, _consts[0]))
	if r != 0 {
		goto I
	}
	Fn4734(m, 16797950, 17037819)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
w:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	z = -1
	goto j
i:
	z = 0
	goto j
y:
	af = *(*int32)(unsafe.Add(a, uint32(p+12)))
	if af != 0 {
		p = af
		goto x
	}
	goto i
p:
	*(*int32)(unsafe.Add(a, uint32(l0+88))) = aX + -2
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = B
	goto k
n:
	a8 = l0 + 88
	cp = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = cp + -1
	goto k
F:
	*(*int32)(unsafe.Add(a, uint32(q+4))) = ai
	ap = 8
	bw = *(*int32)(unsafe.Add(a, uint32(l0+ap)))
	*(*int32)(unsafe.Add(a, uint32(q+ap))) = bw
	A = 0
	goto m
G:
	al = 4
	*(*int32)(unsafe.Add(a, uint32(i+al))) = ai
	br = *(*int32)(unsafe.Add(a, uint32(l0+al)))
	am = br + h<<2
	bs = *(*int32)(unsafe.Add(a, uint32(am)))
	an = 28
	bt = *(*int32)(unsafe.Add(a, uint32(bs+an)))
	*(*int32)(unsafe.Add(a, uint32(i+12))) = bt
	*(*int32)(unsafe.Add(a, uint32(i))) = ah
	ao = 8
	bu = *(*int32)(unsafe.Add(a, uint32(l0+ao)))
	*(*int32)(unsafe.Add(a, uint32(i+ao))) = bu
	bv = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(bv+an))) = i
	A = 0
	goto m
q:
	s = 0
	bz = *(*int32)(unsafe.Add(a, uint32(f)))
	if bz != 0 {
		b = s
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(e)))
	bA = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if j != bA {
		goto J
	}
	bB = Fn64(m, l0)
	a = m.M
	if bB < 0 {
		goto b
	}
	bC = *(*int32)(unsafe.Add(a, uint32(f)))
	if bC != 0 {
		b = s
		goto a
	}
J:
	bD = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	ax = *(*int32)(unsafe.Add(a, uint32(bD+j<<2)))
	ay = *(*int32)(unsafe.Add(a, uint32(ax+16)))
	az = *(*int32)(unsafe.Add(a, uint32(ax+12)))
	C = Fn228(m, l0)
	a = m.M
	if C == 0 {
		goto c
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	bE = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if aA != bE {
		D = aA
		goto K
	}
	bF = Fn64(m, l0)
	a = m.M
	if bF < 0 {
		goto L
	}
	bG = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	D = bG
K:
	bH = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	aB = *(*int32)(unsafe.Add(a, uint32(bH+D<<2)))
	bI = *(*int32)(unsafe.Add(a, uint32(aB)))
	if bI != 33 {
		aC = 0
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = D + 1
	aC = aB
M:
	aD = aC
N:
	if aD == 0 {
		goto c
	}
	E = Fn229(m, l0)
	a = m.M
	if E == 0 {
		goto c
	}
	F = 0
	G = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if G+-1 < F {
		t = F
		goto r
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	H = G<<2 + bJ + -4
	aE = G
O:
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	aF = *(*int32)(unsafe.Add(a, uint32(I)))
	if uint32(aF+-4) < 3 {
		goto P
	}
	if aF != 0 {
		t = I
		goto r
	}
P:
	aG = aE + -1
	if 0 < aG {
		H = H + -4
		aE = aG
		goto O
	}
	t = I
r:
	if t == 0 {
		b = F
		goto a
	}
	aH = 20
	bK = *(*int32)(unsafe.Add(a, uint32(t+aH)))
	bL = *(*int32)(unsafe.Add(a, uint32(t+24)))
	bM = *(*int32)(unsafe.Add(a, uint32(l0+aH)))
	if C != 0 {
		goto Q
	}
	bN = 0
	bO = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4116(m, bO, 16875078)
	a = m.M
	k = bN
d:
	if k == 0 {
		goto R
	}
	bR = *(*int32)(unsafe.Add(a, uint32(f)))
	if bR == 0 {
		b = k
		goto a
	}
R:
	aI = 0
	bS = *(*int32)(unsafe.Add(a, _consts[0]))
	aJ = *(*int32)(unsafe.Add(a, uint32(bS+88)))
	if aJ == aI {
		aK = aI
		goto S
	}
	bT = *(*int32)(unsafe.Add(a, uint32(aJ+4)))
	aK = bT
S:
	if aK == 0 {
		b = k
		goto a
	}
	goto b
o:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	by = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4116(m, by, 16915269)
	a = m.M
	goto q
I:
	y = m.G0
	ar = *(*int32)(unsafe.Add(a, uint32(r+788)))
	as = 8192
	if uint32(ar+as) < uint32(y) {
		aw = 0
		goto T
	}
	bx = *(*int32)(unsafe.Add(a, uint32(r+792)))
	if bx != 0 {
		au = 1
		av = ar
		goto U
	}
	Fn3722(m, r)
	a = m.M
	at = *(*int32)(unsafe.Add(a, uint32(r+788)))
	au = base.B2i32(uint32(y) <= uint32(at+as))
	av = at
U:
	aw = au & base.B2i32(uint32(av+-16384) <= uint32(y))
T:
	m.G0 = y
	if aw == 0 {
		goto q
	}
	goto o
a:
	aX = *(*int32)(unsafe.Add(a, uint32(x)))
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aY
	ce = *(*int32)(unsafe.Add(a, uint32(f)))
	if ce != 0 {
		a9 = aY
		goto l
	}
	if b == 0 {
		goto p
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(e)))
	if aZ <= B {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = b
	a0 = 1138
	cf = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	cg = *(*int32)(unsafe.Add(a, uint32(cf+h<<2)))
	a1 = *(*int32)(unsafe.Add(a, uint32(cg+28)))
	if a1 == 0 {
		goto V
	}
	v = a1
W:
	ch = *(*int32)(unsafe.Add(a, uint32(v)))
	if ch == a0 {
		goto X
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(v+12)))
	if a2 != 0 {
		v = a2
		goto W
	}
V:
	ci = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	n = Fn4698(m, ci, 16)
	a = m.M
	if n != 0 {
		goto Y
	}
	R = -1
s:
	if R == 0 {
		B = aZ
		goto H
	}
	goto n
c:
	*(*int32)(unsafe.Add(a, uint32(e))) = j
	bU = *(*int32)(unsafe.Add(a, uint32(f)))
	if bU != 0 {
		b = s
		goto a
	}
	J = Fn228(m, l0)
	a = m.M
	if J == 0 {
		goto e
	}
	aL = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	bV = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if aL != bV {
		K = aL
		goto Z
	}
	bW = Fn64(m, l0)
	a = m.M
	if bW < 0 {
		goto aa
	}
	bX = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	K = bX
Z:
	bY = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	aM = *(*int32)(unsafe.Add(a, uint32(bY+K<<2)))
	bZ = *(*int32)(unsafe.Add(a, uint32(aM)))
	if bZ != 34 {
		aN = 0
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = K + 1
	aN = aM
ab:
	aO = aN
ac:
	if aO == 0 {
		goto e
	}
	L = Fn229(m, l0)
	a = m.M
	if L == 0 {
		goto e
	}
	N = 0
	O = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if O+-1 < N {
		u = N
		goto t
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	P = O<<2 + b0 + -4
	aP = O
ad:
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	aQ = *(*int32)(unsafe.Add(a, uint32(Q)))
	if uint32(aQ+-4) < 3 {
		goto ae
	}
	if aQ != 0 {
		u = Q
		goto t
	}
ae:
	aR = aP + -1
	if 0 < aR {
		P = P + -4
		aP = aR
		goto ad
	}
	u = Q
t:
	if u == 0 {
		b = N
		goto a
	}
	aS = 20
	b1 = *(*int32)(unsafe.Add(a, uint32(u+aS)))
	b2 = *(*int32)(unsafe.Add(a, uint32(u+24)))
	b3 = *(*int32)(unsafe.Add(a, uint32(l0+aS)))
	if J != 0 {
		goto af
	}
	b4 = 0
	b5 = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4116(m, b5, 16875078)
	a = m.M
	l = b4
f:
	if l == 0 {
		goto ag
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(f)))
	if b8 == 0 {
		b = l
		goto a
	}
ag:
	aT = 0
	b9 = *(*int32)(unsafe.Add(a, _consts[0]))
	aU = *(*int32)(unsafe.Add(a, uint32(b9+88)))
	if aU == aT {
		aV = aT
		goto ah
	}
	ca = *(*int32)(unsafe.Add(a, uint32(aU+4)))
	aV = ca
ah:
	if aV != 0 {
		goto b
	}
	b = l
	goto a
L:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	aD = 0
	goto N
Q:
	if E == 0 {
		bP = 0
		bQ = *(*int32)(unsafe.Add(a, _consts[2]))
		Fn4116(m, bQ, 16875042)
		a = m.M
		k = bP
		goto d
	}
	c = Fn4698(m, bM, 36)
	a = m.M
	if c == 0 {
		k = 0
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 3
	*(*int32)(unsafe.Add(a, uint32(c+32))) = bL
	*(*int32)(unsafe.Add(a, uint32(c+28))) = bK
	*(*int32)(unsafe.Add(a, uint32(c+24))) = ay
	*(*int32)(unsafe.Add(a, uint32(c+20))) = az
	*(*int32)(unsafe.Add(a, uint32(c+12))) = E
	*(*int32)(unsafe.Add(a, uint32(c+8))) = 8
	*(*int32)(unsafe.Add(a, uint32(c+4))) = C
	k = c
	goto d
e:
	*(*int32)(unsafe.Add(a, uint32(e))) = j
	cb = *(*int32)(unsafe.Add(a, uint32(l0+92)))
	if cb == 0 {
		goto ai
	}
	cc = *(*int32)(unsafe.Add(a, uint32(f)))
	if cc != 0 {
		b = s
		goto a
	}
	Fn230(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e))) = j
ai:
	cd = *(*int32)(unsafe.Add(a, uint32(f)))
	if cd != 0 {
		b = s
		goto a
	}
	aW = Fn229(m, l0)
	a = m.M
	if aW != 0 {
		b = aW
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = j
	b = 0
	goto a
aa:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	aO = 0
	goto ac
af:
	if L == 0 {
		b6 = 0
		b7 = *(*int32)(unsafe.Add(a, _consts[2]))
		Fn4116(m, b7, 16875042)
		a = m.M
		l = b6
		goto f
	}
	d = Fn4698(m, b3, 36)
	a = m.M
	if d == 0 {
		l = 0
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 3
	*(*int32)(unsafe.Add(a, uint32(d+32))) = b2
	*(*int32)(unsafe.Add(a, uint32(d+28))) = b1
	*(*int32)(unsafe.Add(a, uint32(d+24))) = ay
	*(*int32)(unsafe.Add(a, uint32(d+20))) = az
	*(*int32)(unsafe.Add(a, uint32(d+12))) = L
	*(*int32)(unsafe.Add(a, uint32(d+8))) = 9
	*(*int32)(unsafe.Add(a, uint32(d+4))) = J
	l = d
	goto f
X:
	*(*int32)(unsafe.Add(a, uint32(v+4))) = b
	a7 = 8
	co = *(*int32)(unsafe.Add(a, uint32(l0+a7)))
	*(*int32)(unsafe.Add(a, uint32(v+a7))) = co
	R = 0
	goto s
Y:
	a3 = 4
	*(*int32)(unsafe.Add(a, uint32(n+a3))) = b
	cj = *(*int32)(unsafe.Add(a, uint32(l0+a3)))
	a4 = cj + h<<2
	ck = *(*int32)(unsafe.Add(a, uint32(a4)))
	a5 = 28
	cl = *(*int32)(unsafe.Add(a, uint32(ck+a5)))
	*(*int32)(unsafe.Add(a, uint32(n+12))) = cl
	*(*int32)(unsafe.Add(a, uint32(n))) = a0
	a6 = 8
	cm = *(*int32)(unsafe.Add(a, uint32(l0+a6)))
	*(*int32)(unsafe.Add(a, uint32(n+a6))) = cm
	cn = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(cn+a5))) = n
	R = 0
	goto s
}
func Fn271(m *base.Module, l0 int32) int32 {
	a := m.M
	var W, X, i, o, Y, Z, bJ, aa, ab, ac, ad, bK, ae, bL, af, bM int32
	var ag, ah, bN, bO, bP, ai, aj, ak, al, z, bQ, bR, bS, bT, am, bU int32
	var an, bV, ao, ap, bW, aq, ar, bX, as, bY, at, bZ, p, b0, q, au int32
	var av, aw, j, r, ax, ay, b1, az, aA, aB, aC, b2, b3, b4, A, b5 int32
	var b6, b7, aD, aE, b8, b9, ca, B, cb, aF, cc, aG, aH, aI, aJ, cd int32
	var ce, cf, aK, aL, aM, aN, C, cg, ch, ci, cj, aO, ck, aP, cl, aQ int32
	var aR, cm, aS, aT, cn, aU, co, aV, cp, s, cq, D, aW, E, aX, k int32
	var aY, F, G, l, H, I, cr, aZ, cs, a0, ct, a1, a2, cu, cv, n int32
	var a3, a4, a5, a6, cw, cx, cy, J, cz, a7, cA, a8, a9, ba, bb, bc int32
	var cB, cC, cD, bd, be, bf, bg, K, cE, cF, cG, cH, bh, cI, bi, cJ int32
	var bj, bk, cK, bl, bm, cL, bn, cM, bo, cN, t, cO, L, bp, e, N int32
	var b, cP, cQ, O, cR, P, f, cS, c, bq, br, d, bs, u, v, cT int32
	var w, cU, cV, cW, cX, bt, cY, cZ, bu, c0, Q, bv, x, bw, bx, c1 int32
	var c2, by, bz, c3, c4, R, c5, c6, c7, g, c8, S, bA, h, T, U int32
	var bB, c9, bC, da, db, dc, dd, de, bD, bE, bF, df, bG, dg, dh, y int32
	var di, dj, bH, dk, V, bI, dl int32
	_, _, _, _, _, _ = b6, cv, cQ, cR, cS, dj
	W = l0 + 88
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(W))) = X + 1
	if X == 4000 {
		goto l
	}
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	if i != 0 {
		goto x
	}
	Fn4734(m, 16797950, 17037819)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	ae = 0
	bL = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bL != 0 {
		V = ae
		goto e
	}
	af = l0 + 8
	bM = *(*int32)(unsafe.Add(a, uint32(af)))
	ag = l0 + 88
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = ah + 1
	if ah == 4000 {
		goto y
	}
	bN = Fn4805(m)
	a = m.M
	bO = Fn3721(m, bN, 1)
	a = m.M
	if bO == 0 {
		goto z
	}
y:
	Fn95(m, l0)
	a = m.M
z:
	bP = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bP != 0 {
		p = 0
		goto f
	}
	ai = l0 + 8
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	ak = Fn241(m, l0)
	a = m.M
	if ak != 0 {
		p = ak
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = aj
	al = l0 + 88
	z = *(*int32)(unsafe.Add(a, uint32(al)))
	bQ = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bQ != 0 {
		q = 0
		au = z
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = z + 1
	if z == 4000 {
		goto B
	}
	bR = Fn4805(m)
	a = m.M
	bS = Fn3721(m, bR, 1)
	a = m.M
	if bS == 0 {
		goto C
	}
B:
	Fn95(m, l0)
	a = m.M
C:
	bT = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bT != 0 {
		goto b
	}
	am = l0 + 8
	bU = *(*int32)(unsafe.Add(a, uint32(am)))
	an = Fn209(m, l0)
	a = m.M
	if an != 0 {
		aq = an
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = bU
	bV = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bV != 0 {
		goto b
	}
	ao = Fn165(m, l0)
	a = m.M
	if ao == 0 {
		goto b
	}
	ap = 0
	bW = Fn68(m, ap, 6, l0, 53)
	a = m.M
	if bW == ap {
		goto b
	}
	aq = ao
D:
	ar = l0 + 88
	bX = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = bX + -1
	as = 0
	bY = Fn68(m, as, 6, l0, 22)
	a = m.M
	if bY == as {
		goto n
	}
	p = aq
f:
	b0 = *(*int32)(unsafe.Add(a, uint32(l0+88)))
	q = p
	au = b0
A:
	*(*int32)(unsafe.Add(a, uint32(l0+88))) = au + -1
	if q == 0 {
		goto o
	}
	av = l0 + 88
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(av))) = aw + 1
	if aw == 4000 {
		goto p
	}
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	if j != 0 {
		goto E
	}
	Fn4734(m, 16797950, 17037819)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	bK = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4116(m, bK, 16915269)
	a = m.M
	goto m
x:
	o = m.G0
	Y = *(*int32)(unsafe.Add(a, uint32(i+788)))
	Z = 8192
	if uint32(Y+Z) < uint32(o) {
		ad = 0
		goto F
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(i+792)))
	if bJ != 0 {
		ab = 1
		ac = Y
		goto G
	}
	Fn3722(m, i)
	a = m.M
	aa = *(*int32)(unsafe.Add(a, uint32(i+788)))
	ab = base.B2i32(uint32(o) <= uint32(aa+Z))
	ac = aa
G:
	ad = ab & base.B2i32(uint32(ac+-16384) <= uint32(o))
F:
	m.G0 = o
	if ad == 0 {
		goto m
	}
	goto l
e:
	bI = l0 + 88
	dl = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = dl + -1
	return V
o:
	*(*int32)(unsafe.Add(a, uint32(af))) = bM
	V = ae
	goto e
n:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = aj
	p = 0
	goto f
b:
	at = l0 + 88
	bZ = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(at))) = bZ + -1
	goto n
q:
	b3 = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if b3 != 0 {
		goto a
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	A = Fn2362(m, 4)
	a = m.M
	if A != 0 {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	b5 = *(*int32)(unsafe.Add(a, _consts[0]))
	b6 = Fn1132(m, b5)
	a = m.M
a:
	bH = l0 + 88
	dk = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = dk + -1
	goto o
p:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	b2 = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4116(m, b2, 16915269)
	a = m.M
	goto q
E:
	r = m.G0
	ax = *(*int32)(unsafe.Add(a, uint32(j+788)))
	ay = 8192
	if uint32(ax+ay) < uint32(r) {
		aC = 0
		goto I
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(j+792)))
	if b1 != 0 {
		aA = 1
		aB = ax
		goto J
	}
	Fn3722(m, j)
	a = m.M
	az = *(*int32)(unsafe.Add(a, uint32(j+788)))
	aA = base.B2i32(uint32(r) <= uint32(az+ay))
	aB = az
J:
	aC = aA & base.B2i32(uint32(aB+-16384) <= uint32(r))
I:
	m.G0 = r
	if aC == 0 {
		goto q
	}
	goto p
H:
	b7 = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if b7 != 0 {
		goto a
	}
	aD = 12
	aE = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	b8 = *(*int32)(unsafe.Add(a, uint32(l0+aD)))
	if aE != b8 {
		B = aE
		goto K
	}
	b9 = Fn64(m, l0)
	a = m.M
	if b9 < 0 {
		goto L
	}
	ca = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	B = ca
K:
	cb = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	aF = *(*int32)(unsafe.Add(a, uint32(cb+B<<2)))
	cc = *(*int32)(unsafe.Add(a, uint32(aF)))
	if cc != aD {
		aG = 0
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = B + 1
	aG = aF
M:
	aH = aG
N:
	if aH == 0 {
		goto r
	}
	aI = l0 + 88
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = aJ + 1
	if aJ == 4000 {
		goto O
	}
	cd = Fn4805(m)
	a = m.M
	ce = Fn3721(m, cd, 1)
	a = m.M
	if ce == 0 {
		goto P
	}
O:
	Fn95(m, l0)
	a = m.M
P:
	cf = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if cf != 0 {
		s = 0
		goto g
	}
	aK = l0 + 8
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	aM = Fn241(m, l0)
	a = m.M
	if aM != 0 {
		s = aM
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = aL
	aN = l0 + 88
	C = *(*int32)(unsafe.Add(a, uint32(aN)))
	cg = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if cg != 0 {
		D = 0
		aW = C
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = C + 1
	if C == 4000 {
		goto R
	}
	ch = Fn4805(m)
	a = m.M
	ci = Fn3721(m, ch, 1)
	a = m.M
	if ci == 0 {
		goto S
	}
R:
	Fn95(m, l0)
	a = m.M
S:
	cj = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if cj != 0 {
		goto c
	}
	aO = l0 + 8
	ck = *(*int32)(unsafe.Add(a, uint32(aO)))
	aP = Fn209(m, l0)
	a = m.M
	if aP != 0 {
		aS = aP
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = ck
	cl = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if cl != 0 {
		goto c
	}
	aQ = Fn165(m, l0)
	a = m.M
	if aQ == 0 {
		goto c
	}
	aR = 0
	cm = Fn68(m, aR, 6, l0, 53)
	a = m.M
	if cm == aR {
		goto c
	}
	aS = aQ
T:
	aT = l0 + 88
	cn = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = cn + -1
	aU = 0
	co = Fn68(m, aU, 6, l0, 22)
	a = m.M
	if co == aU {
		goto s
	}
	s = aS
g:
	cq = *(*int32)(unsafe.Add(a, uint32(l0+88)))
	D = s
	aW = cq
Q:
	*(*int32)(unsafe.Add(a, uint32(l0+88))) = aW + -1
	if D == 0 {
		goto r
	}
	E = 0
	aX = 1
	k = A
	aY = D
	F = E
	G = E
	l = aX
	H = E
	I = aX
U:
	cr = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if cr == 0 {
		goto t
	}
	aZ = 0
	cs = *(*int32)(unsafe.Add(a, _consts[0]))
	a0 = *(*int32)(unsafe.Add(a, uint32(cs+88)))
	if a0 == aZ {
		a1 = aZ
		goto V
	}
	ct = *(*int32)(unsafe.Add(a, uint32(a0+4)))
	a1 = ct
V:
	if a1 == 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	Fn2365(m, k)
	a = m.M
	goto a
h:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = N
	cP = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if uint32(b) < 1073741825 {
		goto W
	}
	cQ = Fn4137(m)
	a = m.M
	c = 0
i:
	if c == 0 {
		goto X
	}
	if b < 1 {
		goto u
	}
	bq = b & 3
	if uint32(b) < 4 {
		bv = 0
		goto Y
	}
	br = 0
	d = br
	bs = br
Z:
	u = 4
	v = c + u
	cT = *(*int32)(unsafe.Add(a, uint32(v)))
	w = e + d
	cU = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(cT+d))) = cU
	cV = *(*int32)(unsafe.Add(a, uint32(v)))
	cW = *(*int32)(unsafe.Add(a, uint32(w+u)))
	*(*int32)(unsafe.Add(a, uint32(cV+d+u))) = cW
	cX = *(*int32)(unsafe.Add(a, uint32(v)))
	bt = 8
	cY = *(*int32)(unsafe.Add(a, uint32(w+bt)))
	*(*int32)(unsafe.Add(a, uint32(cX+d+bt))) = cY
	cZ = *(*int32)(unsafe.Add(a, uint32(v)))
	bu = 12
	c0 = *(*int32)(unsafe.Add(a, uint32(w+bu)))
	*(*int32)(unsafe.Add(a, uint32(cZ+d+bu))) = c0
	Q = bs + u
	if b&2147483644 != Q {
		d = d + 16
		bs = Q
		goto Z
	}
	if bq == 0 {
		goto u
	}
	bv = Q
Y:
	x = bv << 2
	bw = bq
aa:
	bx = 4
	c1 = *(*int32)(unsafe.Add(a, uint32(c+bx)))
	c2 = *(*int32)(unsafe.Add(a, uint32(e+x)))
	*(*int32)(unsafe.Add(a, uint32(c1+x))) = c2
	by = bw + -1
	if by != 0 {
		x = x + bx
		bw = by
		goto aa
	}
u:
	Fn2365(m, e)
	a = m.M
	bz = l0 + 88
	c3 = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = c3 + -1
	if c != 0 {
		goto ab
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	R = Fn3603(m, 1, c4)
	a = m.M
	if R != 0 {
		goto ac
	}
	y = 0
j:
	V = y
	goto e
r:
	e = A
	N = b4
	b = 0
	goto h
L:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	aH = 0
	goto N
s:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = aL
	s = 0
	goto g
c:
	aV = l0 + 88
	cp = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = cp + -1
	goto s
t:
	if l+-1 == I {
		goto ad
	}
	n = k
	a3 = I
ae:
	*(*int32)(unsafe.Add(a, uint32(n+H))) = aY
	a4 = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	a5 = 12
	a6 = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	cw = *(*int32)(unsafe.Add(a, uint32(l0+a5)))
	if a6 != cw {
		J = a6
		goto af
	}
	cx = Fn64(m, l0)
	a = m.M
	if cx < 0 {
		goto ag
	}
	cy = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	J = cy
af:
	cz = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	a7 = *(*int32)(unsafe.Add(a, uint32(cz+J<<2)))
	cA = *(*int32)(unsafe.Add(a, uint32(a7)))
	if cA != a5 {
		a8 = 0
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = J + 1
	a8 = a7
ah:
	a9 = a8
ai:
	if a9 == 0 {
		e = n
		N = a4
		b = l
		goto h
	}
	ba = 1
	bb = l0 + 88
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bc + ba
	if bc == 4000 {
		goto aj
	}
	cB = Fn4805(m)
	a = m.M
	cC = Fn3721(m, cB, 1)
	a = m.M
	if cC == 0 {
		goto ak
	}
aj:
	Fn95(m, l0)
	a = m.M
ak:
	cD = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if cD != 0 {
		t = 0
		goto k
	}
	bd = l0 + 8
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	bf = Fn241(m, l0)
	a = m.M
	if bf != 0 {
		t = bf
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(bd))) = be
	bg = l0 + 88
	K = *(*int32)(unsafe.Add(a, uint32(bg)))
	cE = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if cE != 0 {
		L = 0
		bp = K
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(bg))) = K + 1
	if K == 4000 {
		goto am
	}
	cF = Fn4805(m)
	a = m.M
	cG = Fn3721(m, cF, 1)
	a = m.M
	if cG == 0 {
		goto an
	}
am:
	Fn95(m, l0)
	a = m.M
an:
	cH = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if cH != 0 {
		goto d
	}
	bh = l0 + 8
	cI = *(*int32)(unsafe.Add(a, uint32(bh)))
	bi = Fn209(m, l0)
	a = m.M
	if bi != 0 {
		bl = bi
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(bh))) = cI
	cJ = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if cJ != 0 {
		goto d
	}
	bj = Fn165(m, l0)
	a = m.M
	if bj == 0 {
		goto d
	}
	bk = 0
	cK = Fn68(m, bk, 6, l0, 53)
	a = m.M
	if cK == bk {
		goto d
	}
	bl = bj
ao:
	bm = l0 + 88
	cL = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = cL + -1
	bn = 0
	cM = Fn68(m, bn, 6, l0, 22)
	a = m.M
	if cM == bn {
		goto v
	}
	t = bl
k:
	cO = *(*int32)(unsafe.Add(a, uint32(l0+88)))
	L = t
	bp = cO
al:
	*(*int32)(unsafe.Add(a, uint32(l0+88))) = bp + -1
	if L == 0 {
		e = n
		N = a4
		b = l
		goto h
	}
	k = n
	aY = L
	F = F + 2
	G = G + 8
	l = l + ba
	H = H + 4
	I = a3
	goto U
ad:
	a2 = Fn2364(m, k, G)
	a = m.M
	if a2 != 0 {
		n = a2
		a3 = F
		goto ae
	}
	Fn2365(m, k)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	cu = *(*int32)(unsafe.Add(a, _consts[0]))
	cv = Fn1132(m, cu)
	a = m.M
	goto a
ag:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	a9 = 0
	goto ai
v:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = be
	t = 0
	goto k
d:
	bo = l0 + 88
	cN = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = cN + -1
	goto v
X:
	Fn2365(m, e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	di = *(*int32)(unsafe.Add(a, _consts[0]))
	dj = Fn1132(m, di)
	a = m.M
	goto a
W:
	if b != 0 {
		goto ap
	}
	O = 0
aq:
	if !(uint32(O) < 4294967284) {
		cR = Fn4137(m)
		a = m.M
		c = 0
		goto i
	}
	P = O + 12
	f = Fn4698(m, cP, P)
	a = m.M
	if f != 0 {
		goto ar
	}
	cS = Fn4137(m)
	a = m.M
	c = 0
	goto i
ap:
	O = b<<2 + -4
	goto aq
ar:
	if P == 0 {
		goto as
	}
	base.MemoryFill(m, f, int32(0), P)
as:
	*(*int32)(unsafe.Add(a, uint32(f+4))) = f + 8
	*(*int32)(unsafe.Add(a, uint32(f))) = b
	c = f
	goto i
ab:
	c6 = *(*int32)(unsafe.Add(a, uint32(c)))
	c7 = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	g = Fn3603(m, c6+1, c7)
	a = m.M
	if g != 0 {
		goto at
	}
	y = 0
	goto j
ac:
	c5 = *(*int32)(unsafe.Add(a, uint32(R+4)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = q
	y = R
	goto j
at:
	c8 = *(*int32)(unsafe.Add(a, uint32(g+4)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = q
	S = *(*int32)(unsafe.Add(a, uint32(g)))
	if S < 2 {
		goto w
	}
	if S == 2 {
		bE = 1
		goto au
	}
	bA = S + -1
	h = 4
	T = 0
av:
	U = 4
	bB = g + U
	c9 = *(*int32)(unsafe.Add(a, uint32(bB)))
	bC = c + U
	da = *(*int32)(unsafe.Add(a, uint32(bC)))
	db = *(*int32)(unsafe.Add(a, uint32(da+h+-4)))
	*(*int32)(unsafe.Add(a, uint32(c9+h))) = db
	dc = *(*int32)(unsafe.Add(a, uint32(bB)))
	dd = *(*int32)(unsafe.Add(a, uint32(bC)))
	de = *(*int32)(unsafe.Add(a, uint32(dd+h)))
	*(*int32)(unsafe.Add(a, uint32(dc+h+U))) = de
	bD = T + 2
	if bA&-2 != bD {
		h = h + 8
		T = bD
		goto av
	}
	if bA&1 == 0 {
		goto w
	}
	bE = T + 3
au:
	bF = 4
	df = *(*int32)(unsafe.Add(a, uint32(g+bF)))
	bG = bE << 2
	dg = *(*int32)(unsafe.Add(a, uint32(c+bF)))
	dh = *(*int32)(unsafe.Add(a, uint32(dg+bG+-4)))
	*(*int32)(unsafe.Add(a, uint32(df+bG))) = dh
w:
	y = g
	goto j
}
func Fn277(m *base.Module, l0 int32) int32 {
	a := m.M
	var O, P, i, o, Q, R, aT, S, T, U, V, aU, W, aV, X, aW int32
	var v, Y, Z, j, p, aa, ab, aX, ac, ad, ae, af, aY, aZ, a0, w int32
	var a1, a2, a3, ag, ah, a4, a5, a6, x, a7, ai, a8, aj, ak, al, y int32
	var am, k, an, z, A, l, B, C, a9, ao, ba, ap, bb, aq, ar, bc int32
	var bd, n, as, at, au, av, be, bf, bg, D, bh, aw, bi, ax, ay, az int32
	var e, E, b, bj, bk, F, bl, G, f, bm, c, aA, aB, d, aC, q int32
	var r, bn, s, bo, bp, bq, br, aD, bs, bt, aE, bu, H, aF, t, aG int32
	var aH, bv, bw, aI, aJ, bx, by, I, bz, bA, bB, g, bC, J, aK, h int32
	var K, L, aL, bD, aM, bE, bF, bG, bH, bI, aN, aO, aP, bJ, aQ, bK int32
	var bL, u, bM, bN, aR, bO, N, aS, bP int32
	_, _, _, _, _, _ = a2, bd, bk, bl, bm, bN
	O = l0 + 88
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(O))) = P + 1
	if P == 4000 {
		goto f
	}
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	if i != 0 {
		goto o
	}
	Fn4734(m, 16797950, 17037819)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	W = 0
	aV = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aV != 0 {
		N = W
		goto b
	}
	X = l0 + 8
	aW = *(*int32)(unsafe.Add(a, uint32(X)))
	v = Fn279(m, l0)
	a = m.M
	if v == 0 {
		goto h
	}
	Y = l0 + 88
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = Z + 1
	if Z == 4000 {
		goto i
	}
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	if j != 0 {
		goto p
	}
	Fn4734(m, 16797950, 17037819)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	aU = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4116(m, aU, 16915269)
	a = m.M
	goto g
o:
	o = m.G0
	Q = *(*int32)(unsafe.Add(a, uint32(i+788)))
	R = 8192
	if uint32(Q+R) < uint32(o) {
		V = 0
		goto q
	}
	aT = *(*int32)(unsafe.Add(a, uint32(i+792)))
	if aT != 0 {
		T = 1
		U = Q
		goto r
	}
	Fn3722(m, i)
	a = m.M
	S = *(*int32)(unsafe.Add(a, uint32(i+788)))
	T = base.B2i32(uint32(o) <= uint32(S+R))
	U = S
r:
	V = T & base.B2i32(uint32(U+-16384) <= uint32(o))
q:
	m.G0 = o
	if V == 0 {
		goto g
	}
	goto f
b:
	aS = l0 + 88
	bP = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = bP + -1
	return N
h:
	*(*int32)(unsafe.Add(a, uint32(X))) = aW
	N = W
	goto b
j:
	aZ = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aZ != 0 {
		goto a
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	w = Fn2362(m, 4)
	a = m.M
	if w != 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	a1 = *(*int32)(unsafe.Add(a, _consts[0]))
	a2 = Fn1132(m, a1)
	a = m.M
a:
	aR = l0 + 88
	bO = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = bO + -1
	goto h
i:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	aY = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4116(m, aY, 16915269)
	a = m.M
	goto j
p:
	p = m.G0
	aa = *(*int32)(unsafe.Add(a, uint32(j+788)))
	ab = 8192
	if uint32(aa+ab) < uint32(p) {
		af = 0
		goto t
	}
	aX = *(*int32)(unsafe.Add(a, uint32(j+792)))
	if aX != 0 {
		ad = 1
		ae = aa
		goto u
	}
	Fn3722(m, j)
	a = m.M
	ac = *(*int32)(unsafe.Add(a, uint32(j+788)))
	ad = base.B2i32(uint32(p) <= uint32(ac+ab))
	ae = ac
u:
	af = ad & base.B2i32(uint32(ae+-16384) <= uint32(p))
t:
	m.G0 = p
	if af == 0 {
		goto j
	}
	goto i
s:
	a3 = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if a3 != 0 {
		goto a
	}
	ag = 12
	ah = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	a4 = *(*int32)(unsafe.Add(a, uint32(l0+ag)))
	if ah != a4 {
		x = ah
		goto v
	}
	a5 = Fn64(m, l0)
	a = m.M
	if a5 < 0 {
		goto w
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	x = a6
v:
	a7 = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	ai = *(*int32)(unsafe.Add(a, uint32(a7+x<<2)))
	a8 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if a8 != ag {
		aj = 0
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = x + 1
	aj = ai
x:
	ak = aj
y:
	if ak == 0 {
		goto k
	}
	al = Fn279(m, l0)
	a = m.M
	if al == 0 {
		goto k
	}
	y = 0
	am = 1
	k = w
	an = al
	z = y
	A = y
	l = am
	B = y
	C = am
z:
	a9 = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if a9 == 0 {
		goto l
	}
	ao = 0
	ba = *(*int32)(unsafe.Add(a, _consts[0]))
	ap = *(*int32)(unsafe.Add(a, uint32(ba+88)))
	if ap == ao {
		aq = ao
		goto A
	}
	bb = *(*int32)(unsafe.Add(a, uint32(ap+4)))
	aq = bb
A:
	if aq == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	Fn2365(m, k)
	a = m.M
	goto a
c:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = E
	bj = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if uint32(b) < 1073741825 {
		goto B
	}
	bk = Fn4137(m)
	a = m.M
	c = 0
d:
	if c == 0 {
		goto C
	}
	if b < 1 {
		goto m
	}
	aA = b & 3
	if uint32(b) < 4 {
		aF = 0
		goto D
	}
	aB = 0
	d = aB
	aC = aB
E:
	q = 4
	r = c + q
	bn = *(*int32)(unsafe.Add(a, uint32(r)))
	s = e + d
	bo = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(bn+d))) = bo
	bp = *(*int32)(unsafe.Add(a, uint32(r)))
	bq = *(*int32)(unsafe.Add(a, uint32(s+q)))
	*(*int32)(unsafe.Add(a, uint32(bp+d+q))) = bq
	br = *(*int32)(unsafe.Add(a, uint32(r)))
	aD = 8
	bs = *(*int32)(unsafe.Add(a, uint32(s+aD)))
	*(*int32)(unsafe.Add(a, uint32(br+d+aD))) = bs
	bt = *(*int32)(unsafe.Add(a, uint32(r)))
	aE = 12
	bu = *(*int32)(unsafe.Add(a, uint32(s+aE)))
	*(*int32)(unsafe.Add(a, uint32(bt+d+aE))) = bu
	H = aC + q
	if b&2147483644 != H {
		d = d + 16
		aC = H
		goto E
	}
	if aA == 0 {
		goto m
	}
	aF = H
D:
	t = aF << 2
	aG = aA
F:
	aH = 4
	bv = *(*int32)(unsafe.Add(a, uint32(c+aH)))
	bw = *(*int32)(unsafe.Add(a, uint32(e+t)))
	*(*int32)(unsafe.Add(a, uint32(bv+t))) = bw
	aI = aG + -1
	if aI != 0 {
		t = t + aH
		aG = aI
		goto F
	}
m:
	Fn2365(m, e)
	a = m.M
	aJ = l0 + 88
	bx = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = bx + -1
	if c != 0 {
		goto G
	}
	by = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	I = Fn3603(m, 1, by)
	a = m.M
	if I != 0 {
		goto H
	}
	u = 0
e:
	N = u
	goto b
k:
	e = w
	E = a0
	b = 0
	goto c
w:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	ak = 0
	goto y
l:
	if l+-1 == C {
		goto I
	}
	n = k
	as = C
J:
	*(*int32)(unsafe.Add(a, uint32(n+B))) = an
	at = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	au = 12
	av = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	be = *(*int32)(unsafe.Add(a, uint32(l0+au)))
	if av != be {
		D = av
		goto K
	}
	bf = Fn64(m, l0)
	a = m.M
	if bf < 0 {
		goto L
	}
	bg = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	D = bg
K:
	bh = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	aw = *(*int32)(unsafe.Add(a, uint32(bh+D<<2)))
	bi = *(*int32)(unsafe.Add(a, uint32(aw)))
	if bi != au {
		ax = 0
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = D + 1
	ax = aw
M:
	ay = ax
N:
	if ay == 0 {
		e = n
		E = at
		b = l
		goto c
	}
	az = Fn279(m, l0)
	a = m.M
	if az == 0 {
		e = n
		E = at
		b = l
		goto c
	}
	k = n
	an = az
	z = z + 2
	A = A + 8
	l = l + 1
	B = B + 4
	C = as
	goto z
I:
	ar = Fn2364(m, k, A)
	a = m.M
	if ar != 0 {
		n = ar
		as = z
		goto J
	}
	Fn2365(m, k)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	bc = *(*int32)(unsafe.Add(a, _consts[0]))
	bd = Fn1132(m, bc)
	a = m.M
	goto a
L:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	ay = 0
	goto N
C:
	Fn2365(m, e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	bM = *(*int32)(unsafe.Add(a, _consts[0]))
	bN = Fn1132(m, bM)
	a = m.M
	goto a
B:
	if b != 0 {
		goto O
	}
	F = 0
P:
	if !(uint32(F) < 4294967284) {
		bl = Fn4137(m)
		a = m.M
		c = 0
		goto d
	}
	G = F + 12
	f = Fn4698(m, bj, G)
	a = m.M
	if f != 0 {
		goto Q
	}
	bm = Fn4137(m)
	a = m.M
	c = 0
	goto d
O:
	F = b<<2 + -4
	goto P
Q:
	if G == 0 {
		goto R
	}
	base.MemoryFill(m, f, int32(0), G)
R:
	*(*int32)(unsafe.Add(a, uint32(f+4))) = f + 8
	*(*int32)(unsafe.Add(a, uint32(f))) = b
	c = f
	goto d
G:
	bA = *(*int32)(unsafe.Add(a, uint32(c)))
	bB = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	g = Fn3603(m, bA+1, bB)
	a = m.M
	if g != 0 {
		goto S
	}
	u = 0
	goto e
H:
	bz = *(*int32)(unsafe.Add(a, uint32(I+4)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = v
	u = I
	goto e
S:
	bC = *(*int32)(unsafe.Add(a, uint32(g+4)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = v
	J = *(*int32)(unsafe.Add(a, uint32(g)))
	if J < 2 {
		goto n
	}
	if J == 2 {
		aO = 1
		goto T
	}
	aK = J + -1
	h = 4
	K = 0
U:
	L = 4
	aL = g + L
	bD = *(*int32)(unsafe.Add(a, uint32(aL)))
	aM = c + L
	bE = *(*int32)(unsafe.Add(a, uint32(aM)))
	bF = *(*int32)(unsafe.Add(a, uint32(bE+h+-4)))
	*(*int32)(unsafe.Add(a, uint32(bD+h))) = bF
	bG = *(*int32)(unsafe.Add(a, uint32(aL)))
	bH = *(*int32)(unsafe.Add(a, uint32(aM)))
	bI = *(*int32)(unsafe.Add(a, uint32(bH+h)))
	*(*int32)(unsafe.Add(a, uint32(bG+h+L))) = bI
	aN = K + 2
	if aK&-2 != aN {
		h = h + 8
		K = aN
		goto U
	}
	if aK&1 == 0 {
		goto n
	}
	aO = K + 3
T:
	aP = 4
	bJ = *(*int32)(unsafe.Add(a, uint32(g+aP)))
	aQ = aO << 2
	bK = *(*int32)(unsafe.Add(a, uint32(c+aP)))
	bL = *(*int32)(unsafe.Add(a, uint32(bK+aQ+-4)))
	*(*int32)(unsafe.Add(a, uint32(bJ+aQ))) = bL
n:
	u = g
	goto e
}
func Fn278(m *base.Module, l0 int32) int32 {
	a := m.M
	var O, P, i, o, Q, R, aT, S, T, U, V, aU, W, aV, X, aW int32
	var v, Y, Z, j, p, aa, ab, aX, ac, ad, ae, af, aY, aZ, a0, w int32
	var a1, a2, a3, ag, ah, a4, a5, a6, x, a7, ai, a8, aj, ak, al, y int32
	var am, k, an, z, A, l, B, C, a9, ao, ba, ap, bb, aq, ar, bc int32
	var bd, n, as, at, au, av, be, bf, bg, D, bh, aw, bi, ax, ay, az int32
	var e, E, b, bj, bk, F, bl, G, f, bm, c, aA, aB, d, aC, q int32
	var r, bn, s, bo, bp, bq, br, aD, bs, bt, aE, bu, H, aF, t, aG int32
	var aH, bv, bw, aI, aJ, bx, by, I, bz, bA, bB, g, bC, J, aK, h int32
	var K, L, aL, bD, aM, bE, bF, bG, bH, bI, aN, aO, aP, bJ, aQ, bK int32
	var bL, u, bM, bN, aR, bO, N, aS, bP int32
	_, _, _, _, _, _ = a2, bd, bk, bl, bm, bN
	O = l0 + 88
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(O))) = P + 1
	if P == 4000 {
		goto f
	}
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	if i != 0 {
		goto o
	}
	Fn4734(m, 16797950, 17037819)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	W = 0
	aV = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aV != 0 {
		N = W
		goto b
	}
	X = l0 + 8
	aW = *(*int32)(unsafe.Add(a, uint32(X)))
	v = Fn280(m, l0)
	a = m.M
	if v == 0 {
		goto h
	}
	Y = l0 + 88
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = Z + 1
	if Z == 4000 {
		goto i
	}
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	if j != 0 {
		goto p
	}
	Fn4734(m, 16797950, 17037819)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	aU = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4116(m, aU, 16915269)
	a = m.M
	goto g
o:
	o = m.G0
	Q = *(*int32)(unsafe.Add(a, uint32(i+788)))
	R = 8192
	if uint32(Q+R) < uint32(o) {
		V = 0
		goto q
	}
	aT = *(*int32)(unsafe.Add(a, uint32(i+792)))
	if aT != 0 {
		T = 1
		U = Q
		goto r
	}
	Fn3722(m, i)
	a = m.M
	S = *(*int32)(unsafe.Add(a, uint32(i+788)))
	T = base.B2i32(uint32(o) <= uint32(S+R))
	U = S
r:
	V = T & base.B2i32(uint32(U+-16384) <= uint32(o))
q:
	m.G0 = o
	if V == 0 {
		goto g
	}
	goto f
b:
	aS = l0 + 88
	bP = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = bP + -1
	return N
h:
	*(*int32)(unsafe.Add(a, uint32(X))) = aW
	N = W
	goto b
j:
	aZ = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aZ != 0 {
		goto a
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	w = Fn2362(m, 4)
	a = m.M
	if w != 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	a1 = *(*int32)(unsafe.Add(a, _consts[0]))
	a2 = Fn1132(m, a1)
	a = m.M
a:
	aR = l0 + 88
	bO = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = bO + -1
	goto h
i:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	aY = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4116(m, aY, 16915269)
	a = m.M
	goto j
p:
	p = m.G0
	aa = *(*int32)(unsafe.Add(a, uint32(j+788)))
	ab = 8192
	if uint32(aa+ab) < uint32(p) {
		af = 0
		goto t
	}
	aX = *(*int32)(unsafe.Add(a, uint32(j+792)))
	if aX != 0 {
		ad = 1
		ae = aa
		goto u
	}
	Fn3722(m, j)
	a = m.M
	ac = *(*int32)(unsafe.Add(a, uint32(j+788)))
	ad = base.B2i32(uint32(p) <= uint32(ac+ab))
	ae = ac
u:
	af = ad & base.B2i32(uint32(ae+-16384) <= uint32(p))
t:
	m.G0 = p
	if af == 0 {
		goto j
	}
	goto i
s:
	a3 = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if a3 != 0 {
		goto a
	}
	ag = 12
	ah = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	a4 = *(*int32)(unsafe.Add(a, uint32(l0+ag)))
	if ah != a4 {
		x = ah
		goto v
	}
	a5 = Fn64(m, l0)
	a = m.M
	if a5 < 0 {
		goto w
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	x = a6
v:
	a7 = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	ai = *(*int32)(unsafe.Add(a, uint32(a7+x<<2)))
	a8 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if a8 != ag {
		aj = 0
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = x + 1
	aj = ai
x:
	ak = aj
y:
	if ak == 0 {
		goto k
	}
	al = Fn280(m, l0)
	a = m.M
	if al == 0 {
		goto k
	}
	y = 0
	am = 1
	k = w
	an = al
	z = y
	A = y
	l = am
	B = y
	C = am
z:
	a9 = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if a9 == 0 {
		goto l
	}
	ao = 0
	ba = *(*int32)(unsafe.Add(a, _consts[0]))
	ap = *(*int32)(unsafe.Add(a, uint32(ba+88)))
	if ap == ao {
		aq = ao
		goto A
	}
	bb = *(*int32)(unsafe.Add(a, uint32(ap+4)))
	aq = bb
A:
	if aq == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	Fn2365(m, k)
	a = m.M
	goto a
c:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = E
	bj = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if uint32(b) < 1073741825 {
		goto B
	}
	bk = Fn4137(m)
	a = m.M
	c = 0
d:
	if c == 0 {
		goto C
	}
	if b < 1 {
		goto m
	}
	aA = b & 3
	if uint32(b) < 4 {
		aF = 0
		goto D
	}
	aB = 0
	d = aB
	aC = aB
E:
	q = 4
	r = c + q
	bn = *(*int32)(unsafe.Add(a, uint32(r)))
	s = e + d
	bo = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(bn+d))) = bo
	bp = *(*int32)(unsafe.Add(a, uint32(r)))
	bq = *(*int32)(unsafe.Add(a, uint32(s+q)))
	*(*int32)(unsafe.Add(a, uint32(bp+d+q))) = bq
	br = *(*int32)(unsafe.Add(a, uint32(r)))
	aD = 8
	bs = *(*int32)(unsafe.Add(a, uint32(s+aD)))
	*(*int32)(unsafe.Add(a, uint32(br+d+aD))) = bs
	bt = *(*int32)(unsafe.Add(a, uint32(r)))
	aE = 12
	bu = *(*int32)(unsafe.Add(a, uint32(s+aE)))
	*(*int32)(unsafe.Add(a, uint32(bt+d+aE))) = bu
	H = aC + q
	if b&2147483644 != H {
		d = d + 16
		aC = H
		goto E
	}
	if aA == 0 {
		goto m
	}
	aF = H
D:
	t = aF << 2
	aG = aA
F:
	aH = 4
	bv = *(*int32)(unsafe.Add(a, uint32(c+aH)))
	bw = *(*int32)(unsafe.Add(a, uint32(e+t)))
	*(*int32)(unsafe.Add(a, uint32(bv+t))) = bw
	aI = aG + -1
	if aI != 0 {
		t = t + aH
		aG = aI
		goto F
	}
m:
	Fn2365(m, e)
	a = m.M
	aJ = l0 + 88
	bx = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = bx + -1
	if c != 0 {
		goto G
	}
	by = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	I = Fn3603(m, 1, by)
	a = m.M
	if I != 0 {
		goto H
	}
	u = 0
e:
	N = u
	goto b
k:
	e = w
	E = a0
	b = 0
	goto c
w:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	ak = 0
	goto y
l:
	if l+-1 == C {
		goto I
	}
	n = k
	as = C
J:
	*(*int32)(unsafe.Add(a, uint32(n+B))) = an
	at = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	au = 12
	av = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	be = *(*int32)(unsafe.Add(a, uint32(l0+au)))
	if av != be {
		D = av
		goto K
	}
	bf = Fn64(m, l0)
	a = m.M
	if bf < 0 {
		goto L
	}
	bg = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	D = bg
K:
	bh = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	aw = *(*int32)(unsafe.Add(a, uint32(bh+D<<2)))
	bi = *(*int32)(unsafe.Add(a, uint32(aw)))
	if bi != au {
		ax = 0
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = D + 1
	ax = aw
M:
	ay = ax
N:
	if ay == 0 {
		e = n
		E = at
		b = l
		goto c
	}
	az = Fn280(m, l0)
	a = m.M
	if az == 0 {
		e = n
		E = at
		b = l
		goto c
	}
	k = n
	an = az
	z = z + 2
	A = A + 8
	l = l + 1
	B = B + 4
	C = as
	goto z
I:
	ar = Fn2364(m, k, A)
	a = m.M
	if ar != 0 {
		n = ar
		as = z
		goto J
	}
	Fn2365(m, k)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	bc = *(*int32)(unsafe.Add(a, _consts[0]))
	bd = Fn1132(m, bc)
	a = m.M
	goto a
L:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	ay = 0
	goto N
C:
	Fn2365(m, e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	bM = *(*int32)(unsafe.Add(a, _consts[0]))
	bN = Fn1132(m, bM)
	a = m.M
	goto a
B:
	if b != 0 {
		goto O
	}
	F = 0
P:
	if !(uint32(F) < 4294967284) {
		bl = Fn4137(m)
		a = m.M
		c = 0
		goto d
	}
	G = F + 12
	f = Fn4698(m, bj, G)
	a = m.M
	if f != 0 {
		goto Q
	}
	bm = Fn4137(m)
	a = m.M
	c = 0
	goto d
O:
	F = b<<2 + -4
	goto P
Q:
	if G == 0 {
		goto R
	}
	base.MemoryFill(m, f, int32(0), G)
R:
	*(*int32)(unsafe.Add(a, uint32(f+4))) = f + 8
	*(*int32)(unsafe.Add(a, uint32(f))) = b
	c = f
	goto d
G:
	bA = *(*int32)(unsafe.Add(a, uint32(c)))
	bB = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	g = Fn3603(m, bA+1, bB)
	a = m.M
	if g != 0 {
		goto S
	}
	u = 0
	goto e
H:
	bz = *(*int32)(unsafe.Add(a, uint32(I+4)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = v
	u = I
	goto e
S:
	bC = *(*int32)(unsafe.Add(a, uint32(g+4)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = v
	J = *(*int32)(unsafe.Add(a, uint32(g)))
	if J < 2 {
		goto n
	}
	if J == 2 {
		aO = 1
		goto T
	}
	aK = J + -1
	h = 4
	K = 0
U:
	L = 4
	aL = g + L
	bD = *(*int32)(unsafe.Add(a, uint32(aL)))
	aM = c + L
	bE = *(*int32)(unsafe.Add(a, uint32(aM)))
	bF = *(*int32)(unsafe.Add(a, uint32(bE+h+-4)))
	*(*int32)(unsafe.Add(a, uint32(bD+h))) = bF
	bG = *(*int32)(unsafe.Add(a, uint32(aL)))
	bH = *(*int32)(unsafe.Add(a, uint32(aM)))
	bI = *(*int32)(unsafe.Add(a, uint32(bH+h)))
	*(*int32)(unsafe.Add(a, uint32(bG+h+L))) = bI
	aN = K + 2
	if aK&-2 != aN {
		h = h + 8
		K = aN
		goto U
	}
	if aK&1 == 0 {
		goto n
	}
	aO = K + 3
T:
	aP = 4
	bJ = *(*int32)(unsafe.Add(a, uint32(g+aP)))
	aQ = aO << 2
	bK = *(*int32)(unsafe.Add(a, uint32(c+aP)))
	bL = *(*int32)(unsafe.Add(a, uint32(bK+aQ+-4)))
	*(*int32)(unsafe.Add(a, uint32(bJ+aQ))) = bL
n:
	u = g
	goto e
}
func Fn289(m *base.Module, l0 int32) int32 {
	a := m.M
	var T, U, l, r, V, W, bo, X, Y, Z, aa, bp, ab, bq, ac, br int32
	var ad, ae, bs, bt, af, bu, ag, ah, bv, ai, aj, y, bw, bx, by, ak int32
	var d, al, bz, am, an, n, s, ao, ap, bA, aq, ar, as, at, bB, bC int32
	var bD, z, bE, bF, bG, au, av, bH, bI, bJ, A, bK, aw, bL, ax, ay int32
	var az, aA, bM, bN, aB, bO, aC, aD, bP, aE, aF, B, bQ, bR, bS, aG int32
	var e, aH, bT, C, aI, o, aJ, D, E, p, F, G, bU, aK, bV, aL int32
	var bW, aM, aN, bX, bY, q, aO, aP, aQ, aR, bZ, b0, b1, H, b2, aS int32
	var b3, aT, aU, aV, aW, aX, b4, b5, aY, b6, aZ, a0, b7, a1, a2, I int32
	var b8, b9, ca, a3, f, a4, cb, h, J, b, cc, cd, K, ce, L, i int32
	var cf, c, a5, a6, g, a7, t, u, cg, v, ch, ci, cj, ck, a8, cl int32
	var cm, a9, cn, N, ba, w, bb, bc, co, cp, bd, be, cq, cr, O, cs int32
	var ct, cu, j, cv, P, bf, k, Q, R, bg, cw, bh, cx, cy, cz, cA int32
	var cB, bi, bj, bk, cC, bl, cD, cE, x, cF, cG, bm, cH, S, bn, cI int32
	_, _, _, _, _, _ = bF, bY, cd, ce, cf, cG
	T = l0 + 88
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(T))) = U + 1
	if U == 4000 {
		goto i
	}
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	if l != 0 {
		goto u
	}
	Fn4734(m, 16797950, 17037819)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	ab = 0
	bq = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bq != 0 {
		S = ab
		goto e
	}
	ac = l0 + 8
	br = *(*int32)(unsafe.Add(a, uint32(ac)))
	ad = l0 + 88
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = ae + 1
	if ae == 4000 {
		goto v
	}
	bs = Fn4805(m)
	a = m.M
	bt = Fn3721(m, bs, 1)
	a = m.M
	if bt == 0 {
		goto w
	}
v:
	Fn95(m, l0)
	a = m.M
w:
	af = 0
	bu = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bu != 0 {
		d = af
		goto a
	}
	ag = l0 + 8
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	bv = Fn70(m, l0, 35)
	a = m.M
	if bv == 0 {
		goto k
	}
	ai = Fn210(m, l0)
	a = m.M
	if ai == 0 {
		goto k
	}
	aj = 0
	y = Fn111(m, l0, aj, ai)
	a = m.M
	if y == aj {
		goto x
	}
	bw = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bw == 0 {
		d = y
		goto a
	}
x:
	bx = Fn4117(m)
	a = m.M
	if bx == 0 {
		d = y
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
y:
	d = 0
a:
	al = l0 + 88
	bz = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(al))) = bz + -1
	if d == 0 {
		goto l
	}
	am = l0 + 88
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(am))) = an + 1
	if an == 4000 {
		goto m
	}
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	if n != 0 {
		goto z
	}
	Fn4734(m, 16797950, 17037819)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	bp = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4116(m, bp, 16915269)
	a = m.M
	goto j
u:
	r = m.G0
	V = *(*int32)(unsafe.Add(a, uint32(l+788)))
	W = 8192
	if uint32(V+W) < uint32(r) {
		aa = 0
		goto A
	}
	bo = *(*int32)(unsafe.Add(a, uint32(l+792)))
	if bo != 0 {
		Y = 1
		Z = V
		goto B
	}
	Fn3722(m, l)
	a = m.M
	X = *(*int32)(unsafe.Add(a, uint32(l+788)))
	Y = base.B2i32(uint32(r) <= uint32(X+W))
	Z = X
B:
	aa = Y & base.B2i32(uint32(Z+-16384) <= uint32(r))
A:
	m.G0 = r
	if aa == 0 {
		goto j
	}
	goto i
e:
	bn = l0 + 88
	cI = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = cI + -1
	return S
l:
	*(*int32)(unsafe.Add(a, uint32(ac))) = br
	S = ab
	goto e
k:
	*(*int32)(unsafe.Add(a, uint32(ag))) = ah
	by = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if by != 0 {
		d = af
		goto a
	}
	ak = Fn288(m, l0)
	a = m.M
	if ak != 0 {
		d = ak
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = ah
	goto y
n:
	bC = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bC != 0 {
		goto b
	}
	bD = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	z = Fn2362(m, 4)
	a = m.M
	if z != 0 {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	bE = *(*int32)(unsafe.Add(a, _consts[0]))
	bF = Fn1132(m, bE)
	a = m.M
b:
	bm = l0 + 88
	cH = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = cH + -1
	goto l
m:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	bB = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4116(m, bB, 16915269)
	a = m.M
	goto n
z:
	s = m.G0
	ao = *(*int32)(unsafe.Add(a, uint32(n+788)))
	ap = 8192
	if uint32(ao+ap) < uint32(s) {
		at = 0
		goto D
	}
	bA = *(*int32)(unsafe.Add(a, uint32(n+792)))
	if bA != 0 {
		ar = 1
		as = ao
		goto E
	}
	Fn3722(m, n)
	a = m.M
	aq = *(*int32)(unsafe.Add(a, uint32(n+788)))
	ar = base.B2i32(uint32(s) <= uint32(aq+ap))
	as = aq
E:
	at = ar & base.B2i32(uint32(as+-16384) <= uint32(s))
D:
	m.G0 = s
	if at == 0 {
		goto n
	}
	goto m
C:
	bG = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bG != 0 {
		goto b
	}
	au = 12
	av = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	bH = *(*int32)(unsafe.Add(a, uint32(l0+au)))
	if av != bH {
		A = av
		goto F
	}
	bI = Fn64(m, l0)
	a = m.M
	if bI < 0 {
		goto G
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	A = bJ
F:
	bK = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	aw = *(*int32)(unsafe.Add(a, uint32(bK+A<<2)))
	bL = *(*int32)(unsafe.Add(a, uint32(aw)))
	if bL != au {
		ax = 0
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = A + 1
	ax = aw
H:
	ay = ax
I:
	if ay == 0 {
		goto o
	}
	az = l0 + 88
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(az))) = aA + 1
	if aA == 4000 {
		goto J
	}
	bM = Fn4805(m)
	a = m.M
	bN = Fn3721(m, bM, 1)
	a = m.M
	if bN == 0 {
		goto K
	}
J:
	Fn95(m, l0)
	a = m.M
K:
	aB = 0
	bO = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bO != 0 {
		e = aB
		goto c
	}
	aC = l0 + 8
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	bP = Fn70(m, l0, 35)
	a = m.M
	if bP == 0 {
		goto p
	}
	aE = Fn210(m, l0)
	a = m.M
	if aE == 0 {
		goto p
	}
	aF = 0
	B = Fn111(m, l0, aF, aE)
	a = m.M
	if B == aF {
		goto L
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bQ == 0 {
		e = B
		goto c
	}
L:
	bR = Fn4117(m)
	a = m.M
	if bR == 0 {
		e = B
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
M:
	e = 0
c:
	aH = l0 + 88
	bT = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = bT + -1
	if e == 0 {
		goto o
	}
	C = 0
	aI = 1
	o = z
	aJ = e
	D = C
	E = C
	p = aI
	F = C
	G = aI
N:
	bU = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bU == 0 {
		goto q
	}
	aK = 0
	bV = *(*int32)(unsafe.Add(a, _consts[0]))
	aL = *(*int32)(unsafe.Add(a, uint32(bV+88)))
	if aL == aK {
		aM = aK
		goto O
	}
	bW = *(*int32)(unsafe.Add(a, uint32(aL+4)))
	aM = bW
O:
	if aM == 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	Fn2365(m, o)
	a = m.M
	goto b
f:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = J
	cc = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if uint32(b) < 1073741825 {
		goto P
	}
	cd = Fn4137(m)
	a = m.M
	c = 0
g:
	if c == 0 {
		goto Q
	}
	if b < 1 {
		goto r
	}
	a5 = b & 3
	if uint32(b) < 4 {
		ba = 0
		goto R
	}
	a6 = 0
	g = a6
	a7 = a6
S:
	t = 4
	u = c + t
	cg = *(*int32)(unsafe.Add(a, uint32(u)))
	v = h + g
	ch = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(cg+g))) = ch
	ci = *(*int32)(unsafe.Add(a, uint32(u)))
	cj = *(*int32)(unsafe.Add(a, uint32(v+t)))
	*(*int32)(unsafe.Add(a, uint32(ci+g+t))) = cj
	ck = *(*int32)(unsafe.Add(a, uint32(u)))
	a8 = 8
	cl = *(*int32)(unsafe.Add(a, uint32(v+a8)))
	*(*int32)(unsafe.Add(a, uint32(ck+g+a8))) = cl
	cm = *(*int32)(unsafe.Add(a, uint32(u)))
	a9 = 12
	cn = *(*int32)(unsafe.Add(a, uint32(v+a9)))
	*(*int32)(unsafe.Add(a, uint32(cm+g+a9))) = cn
	N = a7 + t
	if b&2147483644 != N {
		g = g + 16
		a7 = N
		goto S
	}
	if a5 == 0 {
		goto r
	}
	ba = N
R:
	w = ba << 2
	bb = a5
T:
	bc = 4
	co = *(*int32)(unsafe.Add(a, uint32(c+bc)))
	cp = *(*int32)(unsafe.Add(a, uint32(h+w)))
	*(*int32)(unsafe.Add(a, uint32(co+w))) = cp
	bd = bb + -1
	if bd != 0 {
		w = w + bc
		bb = bd
		goto T
	}
r:
	Fn2365(m, h)
	a = m.M
	be = l0 + 88
	cq = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(be))) = cq + -1
	if c != 0 {
		goto U
	}
	cr = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	O = Fn3603(m, 1, cr)
	a = m.M
	if O != 0 {
		goto V
	}
	x = 0
h:
	S = x
	goto e
o:
	h = z
	J = bD
	b = 0
	goto f
G:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	ay = 0
	goto I
p:
	*(*int32)(unsafe.Add(a, uint32(aC))) = aD
	bS = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bS != 0 {
		e = aB
		goto c
	}
	aG = Fn288(m, l0)
	a = m.M
	if aG != 0 {
		e = aG
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = aD
	goto M
q:
	if p+-1 == G {
		goto W
	}
	q = o
	aO = G
X:
	*(*int32)(unsafe.Add(a, uint32(q+F))) = aJ
	aP = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	aQ = 12
	aR = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	bZ = *(*int32)(unsafe.Add(a, uint32(l0+aQ)))
	if aR != bZ {
		H = aR
		goto Y
	}
	b0 = Fn64(m, l0)
	a = m.M
	if b0 < 0 {
		goto Z
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	H = b1
Y:
	b2 = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	aS = *(*int32)(unsafe.Add(a, uint32(b2+H<<2)))
	b3 = *(*int32)(unsafe.Add(a, uint32(aS)))
	if b3 != aQ {
		aT = 0
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = H + 1
	aT = aS
aa:
	aU = aT
ab:
	if aU == 0 {
		h = q
		J = aP
		b = p
		goto f
	}
	aV = 1
	aW = l0 + 88
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aX + aV
	if aX == 4000 {
		goto ac
	}
	b4 = Fn4805(m)
	a = m.M
	b5 = Fn3721(m, b4, 1)
	a = m.M
	if b5 == 0 {
		goto ad
	}
ac:
	Fn95(m, l0)
	a = m.M
ad:
	aY = 0
	b6 = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if b6 != 0 {
		f = aY
		goto d
	}
	aZ = l0 + 8
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	b7 = Fn70(m, l0, 35)
	a = m.M
	if b7 == 0 {
		goto s
	}
	a1 = Fn210(m, l0)
	a = m.M
	if a1 == 0 {
		goto s
	}
	a2 = 0
	I = Fn111(m, l0, a2, a1)
	a = m.M
	if I == a2 {
		goto ae
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if b8 == 0 {
		f = I
		goto d
	}
ae:
	b9 = Fn4117(m)
	a = m.M
	if b9 == 0 {
		f = I
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
af:
	f = 0
d:
	a4 = l0 + 88
	cb = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = cb + -1
	if f == 0 {
		h = q
		J = aP
		b = p
		goto f
	}
	o = q
	aJ = f
	D = D + 2
	E = E + 8
	p = p + aV
	F = F + 4
	G = aO
	goto N
W:
	aN = Fn2364(m, o, E)
	a = m.M
	if aN != 0 {
		q = aN
		aO = D
		goto X
	}
	Fn2365(m, o)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	bX = *(*int32)(unsafe.Add(a, _consts[0]))
	bY = Fn1132(m, bX)
	a = m.M
	goto b
Z:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	aU = 0
	goto ab
s:
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a0
	ca = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if ca != 0 {
		f = aY
		goto d
	}
	a3 = Fn288(m, l0)
	a = m.M
	if a3 != 0 {
		f = a3
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = a0
	goto af
Q:
	Fn2365(m, h)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	cF = *(*int32)(unsafe.Add(a, _consts[0]))
	cG = Fn1132(m, cF)
	a = m.M
	goto b
P:
	if b != 0 {
		goto ag
	}
	K = 0
ah:
	if !(uint32(K) < 4294967284) {
		ce = Fn4137(m)
		a = m.M
		c = 0
		goto g
	}
	L = K + 12
	i = Fn4698(m, cc, L)
	a = m.M
	if i != 0 {
		goto ai
	}
	cf = Fn4137(m)
	a = m.M
	c = 0
	goto g
ag:
	K = b<<2 + -4
	goto ah
ai:
	if L == 0 {
		goto aj
	}
	base.MemoryFill(m, i, int32(0), L)
aj:
	*(*int32)(unsafe.Add(a, uint32(i+4))) = i + 8
	*(*int32)(unsafe.Add(a, uint32(i))) = b
	c = i
	goto g
U:
	ct = *(*int32)(unsafe.Add(a, uint32(c)))
	cu = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	j = Fn3603(m, ct+1, cu)
	a = m.M
	if j != 0 {
		goto ak
	}
	x = 0
	goto h
V:
	cs = *(*int32)(unsafe.Add(a, uint32(O+4)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = d
	x = O
	goto h
ak:
	cv = *(*int32)(unsafe.Add(a, uint32(j+4)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = d
	P = *(*int32)(unsafe.Add(a, uint32(j)))
	if P < 2 {
		goto t
	}
	if P == 2 {
		bj = 1
		goto al
	}
	bf = P + -1
	k = 4
	Q = 0
am:
	R = 4
	bg = j + R
	cw = *(*int32)(unsafe.Add(a, uint32(bg)))
	bh = c + R
	cx = *(*int32)(unsafe.Add(a, uint32(bh)))
	cy = *(*int32)(unsafe.Add(a, uint32(cx+k+-4)))
	*(*int32)(unsafe.Add(a, uint32(cw+k))) = cy
	cz = *(*int32)(unsafe.Add(a, uint32(bg)))
	cA = *(*int32)(unsafe.Add(a, uint32(bh)))
	cB = *(*int32)(unsafe.Add(a, uint32(cA+k)))
	*(*int32)(unsafe.Add(a, uint32(cz+k+R))) = cB
	bi = Q + 2
	if bf&-2 != bi {
		k = k + 8
		Q = bi
		goto am
	}
	if bf&1 == 0 {
		goto t
	}
	bj = Q + 3
al:
	bk = 4
	cC = *(*int32)(unsafe.Add(a, uint32(j+bk)))
	bl = bj << 2
	cD = *(*int32)(unsafe.Add(a, uint32(c+bk)))
	cE = *(*int32)(unsafe.Add(a, uint32(cD+bl+-4)))
	*(*int32)(unsafe.Add(a, uint32(cC+bl))) = cE
t:
	x = j
	goto h
}
func Fn337(m *base.Module, l0 int32) int32 {
	a := m.M
	var ac, ad, l, v, ae, af, bq, ag, ah, ai, aj, br, ak, bs, al, bt int32
	var am, an, bu, bv, n, bw, E, bx, by, bz, bA, ao, bB, bC, ap, F int32
	var bD, G, aq, bE, bF, bG, H, bH, bI, c, ar, bJ, as, at, o, w int32
	var au, av, bK, aw, ax, ay, az, bL, bM, aA, x, bN, bO, bP, aB, aC int32
	var aD, bQ, bR, bS, I, bT, aE, bU, aF, aG, aH, aI, bV, bW, p, bX int32
	var J, bY, bZ, b0, b1, aJ, b2, b3, aK, K, b4, L, aL, b5, b6, b7 int32
	var N, b8, b9, e, aM, ca, aN, q, r, aO, O, s, cb, aP, cc, aQ int32
	var cd, aR, aS, t, aT, aU, aV, aW, ce, cf, cg, P, ch, aX, ci, aY int32
	var aZ, a0, a1, a2, cj, ck, u, cl, Q, cm, cn, co, cp, a3, cq, cr int32
	var a4, R, cs, S, a5, ct, cu, cv, T, cw, cx, f, a6, cy, g, y int32
	var b, cz, cA, U, cB, V, i, cC, d, a7, a8, h, a9, z, A, cD int32
	var B, cE, cF, cG, cH, ba, cI, cJ, bb, cK, W, bc, C, bd, be, cL int32
	var cM, bf, bg, cN, cO, X, cP, cQ, cR, j, cS, Y, bh, k, Z, aa int32
	var bi, cT, bj, cU, cV, cW, cX, cY, bk, bl, bm, cZ, bn, c0, c1, D int32
	var c2, c3, c4, c5, bo, c6, ab, bp, c7 int32
	_, _, _, _, _, _ = bO, cA, cB, cC, c3, c5
	ac = l0 + 88
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = ad + 1
	if ad == 4000 {
		goto i
	}
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	if l != 0 {
		goto t
	}
	Fn4734(m, 16797950, 17037819)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	ak = 0
	bs = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bs != 0 {
		ab = ak
		goto f
	}
	al = l0 + 8
	bt = *(*int32)(unsafe.Add(a, uint32(al)))
	am = l0 + 88
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(am))) = an + 1
	if an == 4000 {
		goto u
	}
	bu = Fn4805(m)
	a = m.M
	bv = Fn3721(m, bu, 1)
	a = m.M
	if bv == 0 {
		goto v
	}
u:
	Fn95(m, l0)
	a = m.M
v:
	n = 0
	bw = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bw != 0 {
		c = n
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	bx = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if E != bx {
		goto k
	}
	by = Fn64(m, l0)
	a = m.M
	if -1 < by {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	c = n
a:
	ar = l0 + 88
	bJ = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = bJ + -1
	if c == 0 {
		goto l
	}
	as = l0 + 88
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(as))) = at + 1
	if at == 4000 {
		goto m
	}
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	if o != 0 {
		goto x
	}
	Fn4734(m, 16797950, 17037819)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	br = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4116(m, br, 16915269)
	a = m.M
	goto j
t:
	v = m.G0
	ae = *(*int32)(unsafe.Add(a, uint32(l+788)))
	af = 8192
	if uint32(ae+af) < uint32(v) {
		aj = 0
		goto y
	}
	bq = *(*int32)(unsafe.Add(a, uint32(l+792)))
	if bq != 0 {
		ah = 1
		ai = ae
		goto z
	}
	Fn3722(m, l)
	a = m.M
	ag = *(*int32)(unsafe.Add(a, uint32(l+788)))
	ah = base.B2i32(uint32(v) <= uint32(ag+af))
	ai = ag
z:
	aj = ah & base.B2i32(uint32(ai+-16384) <= uint32(v))
y:
	m.G0 = v
	if aj == 0 {
		goto j
	}
	goto i
f:
	bp = l0 + 88
	c7 = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = c7 + -1
	return ab
l:
	*(*int32)(unsafe.Add(a, uint32(al))) = bt
	ab = ak
	goto f
k:
	bA = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	ao = *(*int32)(unsafe.Add(a, uint32(bA+E<<2)))
	bB = *(*int32)(unsafe.Add(a, uint32(ao+16)))
	bC = *(*int32)(unsafe.Add(a, uint32(ao+12)))
	ap = Fn74(m, l0)
	a = m.M
	if ap == 0 {
		goto A
	}
	F = Fn76(m, l0)
	a = m.M
	if F == 0 {
		c = n
		goto a
	}
	bD = *(*int32)(unsafe.Add(a, uint32(ap+4)))
	G = 0
	aq = 20
	bE = *(*int32)(unsafe.Add(a, uint32(F+aq)))
	bF = *(*int32)(unsafe.Add(a, uint32(F+24)))
	bG = *(*int32)(unsafe.Add(a, uint32(l0+aq)))
	H = Fn3517(m, bD, G, G, bC, bB, bE, bF, bG)
	a = m.M
	if H == G {
		goto B
	}
	bH = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bH == 0 {
		c = H
		goto a
	}
B:
	bI = Fn4117(m)
	a = m.M
	if bI == 0 {
		c = H
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	c = 0
	goto a
w:
	bz = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bz != 0 {
		c = n
		goto a
	}
	goto k
A:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = E
	c = n
	goto a
n:
	bM = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bM != 0 {
		goto d
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	x = Fn2362(m, 4)
	a = m.M
	if x != 0 {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	bN = *(*int32)(unsafe.Add(a, _consts[0]))
	bO = Fn1132(m, bN)
	a = m.M
d:
	bo = l0 + 88
	c6 = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = c6 + -1
	goto l
m:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	bL = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4116(m, bL, 16915269)
	a = m.M
	goto n
x:
	w = m.G0
	au = *(*int32)(unsafe.Add(a, uint32(o+788)))
	av = 8192
	if uint32(au+av) < uint32(w) {
		az = 0
		goto D
	}
	bK = *(*int32)(unsafe.Add(a, uint32(o+792)))
	if bK != 0 {
		ax = 1
		ay = au
		goto E
	}
	Fn3722(m, o)
	a = m.M
	aw = *(*int32)(unsafe.Add(a, uint32(o+788)))
	ax = base.B2i32(uint32(w) <= uint32(aw+av))
	ay = aw
E:
	az = ax & base.B2i32(uint32(ay+-16384) <= uint32(w))
D:
	m.G0 = w
	if az == 0 {
		goto n
	}
	goto m
C:
	bP = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bP != 0 {
		goto d
	}
	aB = 0
	aC = 12
	aD = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	bQ = *(*int32)(unsafe.Add(a, uint32(l0+aC)))
	if aD != bQ {
		I = aD
		goto F
	}
	bR = Fn64(m, l0)
	a = m.M
	if bR < 0 {
		goto G
	}
	bS = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	I = bS
F:
	bT = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	aE = *(*int32)(unsafe.Add(a, uint32(bT+I<<2)))
	bU = *(*int32)(unsafe.Add(a, uint32(aE)))
	if bU != aC {
		aF = 0
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = I + 1
	aF = aE
H:
	aG = aF
I:
	if aG == 0 {
		g = x
		y = aA
		b = aB
		goto e
	}
	aH = l0 + 88
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = aI + 1
	if aI == 4000 {
		goto J
	}
	bV = Fn4805(m)
	a = m.M
	bW = Fn3721(m, bV, 1)
	a = m.M
	if bW == 0 {
		goto K
	}
J:
	Fn95(m, l0)
	a = m.M
K:
	p = 0
	bX = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bX != 0 {
		e = p
		goto b
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	bY = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if J != bY {
		goto o
	}
	bZ = Fn64(m, l0)
	a = m.M
	if -1 < bZ {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	e = p
b:
	aM = l0 + 88
	ca = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = ca + -1
	if e == 0 {
		g = x
		y = aA
		b = aB
		goto e
	}
	aN = 0
	q = x
	r = aN
	aO = e
	O = aN
	s = 1
M:
	cb = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if cb == 0 {
		goto p
	}
	aP = 0
	cc = *(*int32)(unsafe.Add(a, _consts[0]))
	aQ = *(*int32)(unsafe.Add(a, uint32(cc+88)))
	if aQ == aP {
		aR = aP
		goto N
	}
	cd = *(*int32)(unsafe.Add(a, uint32(aQ+4)))
	aR = cd
N:
	if aR == 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	Fn2365(m, q)
	a = m.M
	goto d
O:
	Fn2365(m, g)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	c4 = *(*int32)(unsafe.Add(a, _consts[0]))
	c5 = Fn1132(m, c4)
	a = m.M
	goto d
P:
	Fn2365(m, q)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	c2 = *(*int32)(unsafe.Add(a, _consts[0]))
	c3 = Fn1132(m, c2)
	a = m.M
	goto d
e:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = y
	cz = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if uint32(b) < 1073741825 {
		goto Q
	}
	cA = Fn4137(m)
	a = m.M
	d = 0
g:
	if d == 0 {
		goto O
	}
	if b < 1 {
		goto q
	}
	a7 = b & 3
	if uint32(b) < 4 {
		bc = 0
		goto R
	}
	a8 = 0
	h = a8
	a9 = a8
S:
	z = 4
	A = d + z
	cD = *(*int32)(unsafe.Add(a, uint32(A)))
	B = g + h
	cE = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(cD+h))) = cE
	cF = *(*int32)(unsafe.Add(a, uint32(A)))
	cG = *(*int32)(unsafe.Add(a, uint32(B+z)))
	*(*int32)(unsafe.Add(a, uint32(cF+h+z))) = cG
	cH = *(*int32)(unsafe.Add(a, uint32(A)))
	ba = 8
	cI = *(*int32)(unsafe.Add(a, uint32(B+ba)))
	*(*int32)(unsafe.Add(a, uint32(cH+h+ba))) = cI
	cJ = *(*int32)(unsafe.Add(a, uint32(A)))
	bb = 12
	cK = *(*int32)(unsafe.Add(a, uint32(B+bb)))
	*(*int32)(unsafe.Add(a, uint32(cJ+h+bb))) = cK
	W = a9 + z
	if b&2147483644 != W {
		h = h + 16
		a9 = W
		goto S
	}
	if a7 == 0 {
		goto q
	}
	bc = W
R:
	C = bc << 2
	bd = a7
T:
	be = 4
	cL = *(*int32)(unsafe.Add(a, uint32(d+be)))
	cM = *(*int32)(unsafe.Add(a, uint32(g+C)))
	*(*int32)(unsafe.Add(a, uint32(cL+C))) = cM
	bf = bd + -1
	if bf != 0 {
		C = C + be
		bd = bf
		goto T
	}
q:
	Fn2365(m, g)
	a = m.M
	bg = l0 + 88
	cN = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = cN + -1
	if d != 0 {
		goto U
	}
	cO = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	X = Fn3603(m, 1, cO)
	a = m.M
	if X != 0 {
		goto V
	}
	D = 0
h:
	ab = D
	goto f
G:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	aG = 0
	goto I
o:
	b1 = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	aJ = *(*int32)(unsafe.Add(a, uint32(b1+J<<2)))
	b2 = *(*int32)(unsafe.Add(a, uint32(aJ+16)))
	b3 = *(*int32)(unsafe.Add(a, uint32(aJ+12)))
	aK = Fn74(m, l0)
	a = m.M
	if aK == 0 {
		goto W
	}
	K = Fn76(m, l0)
	a = m.M
	if K == 0 {
		e = p
		goto b
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(aK+4)))
	L = 0
	aL = 20
	b5 = *(*int32)(unsafe.Add(a, uint32(K+aL)))
	b6 = *(*int32)(unsafe.Add(a, uint32(K+24)))
	b7 = *(*int32)(unsafe.Add(a, uint32(l0+aL)))
	N = Fn3517(m, b4, L, L, b3, b2, b5, b6, b7)
	a = m.M
	if N == L {
		goto X
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if b8 == 0 {
		e = N
		goto b
	}
X:
	b9 = Fn4117(m)
	a = m.M
	if b9 == 0 {
		e = N
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	e = 0
	goto b
L:
	b0 = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if b0 != 0 {
		e = p
		goto b
	}
	goto o
W:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = J
	e = p
	goto b
Y:
	g = t
	y = aU
	b = r + 1
	goto e
Z:
	g = t
	y = aU
	b = r + 1
	goto e
p:
	if r != s {
		t = q
		aT = s
		goto aa
	}
	aS = Fn2364(m, q, s<<3)
	a = m.M
	if aS == 0 {
		goto P
	}
	t = aS
	aT = s << 1
aa:
	*(*int32)(unsafe.Add(a, uint32(t+O))) = aO
	aU = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	aV = 12
	aW = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	ce = *(*int32)(unsafe.Add(a, uint32(l0+aV)))
	if aW != ce {
		P = aW
		goto ab
	}
	cf = Fn64(m, l0)
	a = m.M
	if cf < 0 {
		goto ac
	}
	cg = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	P = cg
ab:
	ch = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	aX = *(*int32)(unsafe.Add(a, uint32(ch+P<<2)))
	ci = *(*int32)(unsafe.Add(a, uint32(aX)))
	if ci != aV {
		aY = 0
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = P + 1
	aY = aX
ad:
	aZ = aY
ae:
	if aZ == 0 {
		goto Z
	}
	a0 = 1
	a1 = l0 + 88
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a2 + a0
	if a2 == 4000 {
		goto af
	}
	cj = Fn4805(m)
	a = m.M
	ck = Fn3721(m, cj, 1)
	a = m.M
	if ck == 0 {
		goto ag
	}
af:
	Fn95(m, l0)
	a = m.M
ag:
	u = 0
	cl = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if cl != 0 {
		f = u
		goto c
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	cm = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if Q != cm {
		goto r
	}
	cn = Fn64(m, l0)
	a = m.M
	if -1 < cn {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	f = u
c:
	a6 = l0 + 88
	cy = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = cy + -1
	if f == 0 {
		goto Y
	}
	q = t
	r = r + a0
	aO = f
	O = O + 4
	s = aT
	goto M
ac:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	aZ = 0
	goto ae
r:
	cp = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	a3 = *(*int32)(unsafe.Add(a, uint32(cp+Q<<2)))
	cq = *(*int32)(unsafe.Add(a, uint32(a3+16)))
	cr = *(*int32)(unsafe.Add(a, uint32(a3+12)))
	a4 = Fn74(m, l0)
	a = m.M
	if a4 == 0 {
		goto ai
	}
	R = Fn76(m, l0)
	a = m.M
	if R == 0 {
		f = u
		goto c
	}
	cs = *(*int32)(unsafe.Add(a, uint32(a4+4)))
	S = 0
	a5 = 20
	ct = *(*int32)(unsafe.Add(a, uint32(R+a5)))
	cu = *(*int32)(unsafe.Add(a, uint32(R+24)))
	cv = *(*int32)(unsafe.Add(a, uint32(l0+a5)))
	T = Fn3517(m, cs, S, S, cr, cq, ct, cu, cv)
	a = m.M
	if T == S {
		goto aj
	}
	cw = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if cw == 0 {
		f = T
		goto c
	}
aj:
	cx = Fn4117(m)
	a = m.M
	if cx == 0 {
		f = T
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	f = 0
	goto c
ah:
	co = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if co != 0 {
		f = u
		goto c
	}
	goto r
ai:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = Q
	f = u
	goto c
Q:
	if b != 0 {
		goto ak
	}
	U = 0
al:
	if !(uint32(U) < 4294967284) {
		cB = Fn4137(m)
		a = m.M
		d = 0
		goto g
	}
	V = U + 12
	i = Fn4698(m, cz, V)
	a = m.M
	if i != 0 {
		goto am
	}
	cC = Fn4137(m)
	a = m.M
	d = 0
	goto g
ak:
	U = b<<2 + -4
	goto al
am:
	if V == 0 {
		goto an
	}
	base.MemoryFill(m, i, int32(0), V)
an:
	*(*int32)(unsafe.Add(a, uint32(i+4))) = i + 8
	*(*int32)(unsafe.Add(a, uint32(i))) = b
	d = i
	goto g
U:
	cQ = *(*int32)(unsafe.Add(a, uint32(d)))
	cR = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	j = Fn3603(m, cQ+1, cR)
	a = m.M
	if j != 0 {
		goto ao
	}
	D = 0
	goto h
V:
	cP = *(*int32)(unsafe.Add(a, uint32(X+4)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = c
	D = X
	goto h
ao:
	cS = *(*int32)(unsafe.Add(a, uint32(j+4)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = c
	Y = *(*int32)(unsafe.Add(a, uint32(j)))
	if Y < 2 {
		goto s
	}
	if Y == 2 {
		bl = 1
		goto ap
	}
	bh = Y + -1
	k = 4
	Z = 0
aq:
	aa = 4
	bi = j + aa
	cT = *(*int32)(unsafe.Add(a, uint32(bi)))
	bj = d + aa
	cU = *(*int32)(unsafe.Add(a, uint32(bj)))
	cV = *(*int32)(unsafe.Add(a, uint32(cU+k+-4)))
	*(*int32)(unsafe.Add(a, uint32(cT+k))) = cV
	cW = *(*int32)(unsafe.Add(a, uint32(bi)))
	cX = *(*int32)(unsafe.Add(a, uint32(bj)))
	cY = *(*int32)(unsafe.Add(a, uint32(cX+k)))
	*(*int32)(unsafe.Add(a, uint32(cW+k+aa))) = cY
	bk = Z + 2
	if bh&-2 != bk {
		k = k + 8
		Z = bk
		goto aq
	}
	if bh&1 == 0 {
		goto s
	}
	bl = Z + 3
ap:
	bm = 4
	cZ = *(*int32)(unsafe.Add(a, uint32(j+bm)))
	bn = bl << 2
	c0 = *(*int32)(unsafe.Add(a, uint32(d+bm)))
	c1 = *(*int32)(unsafe.Add(a, uint32(c0+bn+-4)))
	*(*int32)(unsafe.Add(a, uint32(cZ+bn))) = c1
s:
	D = j
	goto h
}
func Fn351(m *base.Module, l0 int32) int32 {
	a := m.M
	var U, V, n, v, W, X, bd, Y, Z, aa, ab, be, ac, bf, ad, E int32
	var bg, bh, bi, F, bj, f, bk, bl, ae, af, bm, bn, ag, bo, bp, bq int32
	var br, ah, g, ai, aj, o, w, ak, al, bs, am, an, ao, ap, bt, bu int32
	var aq, x, bv, bw, bx, ar, as, at, by, bz, bA, G, bB, au, bC, av int32
	var aw, ax, bD, bE, bF, H, bG, h, bH, bI, ay, az, bJ, bK, aA, bL int32
	var bM, bN, bO, aB, p, aC, q, r, aD, I, s, bP, aE, bQ, aF, bR int32
	var aG, aH, t, aI, aJ, aK, aL, bS, bT, bU, J, bV, aM, bW, aN, aO int32
	var aP, bX, bY, bZ, K, b0, i, b1, b2, aQ, aR, b3, b4, aS, b5, b6 int32
	var b7, b8, aT, u, d, y, b, b9, ca, L, cb, N, j, cc, c, aU int32
	var aV, e, aW, z, A, cd, B, ce, cf, cg, ch, aX, ci, cj, aY, ck int32
	var O, aZ, C, a0, a1, cl, cm, a2, a3, cn, co, P, cp, cq, cr, k int32
	var cs, Q, a4, l, R, S, a5, ct, a6, cu, cv, cw, cx, cy, a7, a8 int32
	var a9, cz, ba, cA, cB, D, cC, cD, cE, cF, bb, cG, T, bc, cH int32
	_, _, _, _, _, _ = bw, ca, cb, cc, cD, cF
	U = l0 + 88
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(U))) = V + 1
	if V == 4000 {
		goto i
	}
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	if n != 0 {
		goto t
	}
	Fn4734(m, 16797950, 17037819)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	ac = 0
	bf = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bf != 0 {
		T = ac
		goto c
	}
	ad = l0 + 8
	E = *(*int32)(unsafe.Add(a, uint32(ad)))
	bg = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if E != bg {
		F = E
		goto u
	}
	bh = Fn64(m, l0)
	a = m.M
	if bh < 0 {
		goto v
	}
	bi = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	F = bi
u:
	bj = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	f = *(*int32)(unsafe.Add(a, uint32(bj+F<<2)))
	bk = *(*int32)(unsafe.Add(a, uint32(f)))
	if bk != 1 {
		ah = 0
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = F + 1
	bl = *(*int32)(unsafe.Add(a, uint32(f+4)))
	ae = Fn759(m, bl)
	a = m.M
	if ae != 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	g = 0
d:
	if g == 0 {
		goto l
	}
	ai = l0 + 88
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = aj + 1
	if aj == 4000 {
		goto m
	}
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	if o != 0 {
		goto x
	}
	Fn4734(m, 16797950, 17037819)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	be = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4116(m, be, 16915269)
	a = m.M
	goto j
t:
	v = m.G0
	W = *(*int32)(unsafe.Add(a, uint32(n+788)))
	X = 8192
	if uint32(W+X) < uint32(v) {
		ab = 0
		goto y
	}
	bd = *(*int32)(unsafe.Add(a, uint32(n+792)))
	if bd != 0 {
		Z = 1
		aa = W
		goto z
	}
	Fn3722(m, n)
	a = m.M
	Y = *(*int32)(unsafe.Add(a, uint32(n+788)))
	Z = base.B2i32(uint32(v) <= uint32(Y+X))
	aa = Y
z:
	ab = Z & base.B2i32(uint32(aa+-16384) <= uint32(v))
y:
	m.G0 = v
	if ab == 0 {
		goto j
	}
	goto i
c:
	bc = l0 + 88
	cH = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = cH + -1
	return T
l:
	*(*int32)(unsafe.Add(a, uint32(ad))) = E
	T = ac
	goto c
v:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	g = 0
	goto d
k:
	g = ah
	goto d
w:
	af = Fn75(m, l0, ae)
	a = m.M
	if af == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
		g = 0
		goto d
	}
	bm = *(*int32)(unsafe.Add(a, uint32(f+12)))
	bn = *(*int32)(unsafe.Add(a, uint32(f+16)))
	ag = 20
	bo = *(*int32)(unsafe.Add(a, uint32(f+ag)))
	bp = *(*int32)(unsafe.Add(a, uint32(f+24)))
	bq = *(*int32)(unsafe.Add(a, uint32(l0+ag)))
	br = Fn3510(m, af, 1, bm, bn, bo, bp, bq)
	a = m.M
	ah = br
	goto k
n:
	bu = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bu != 0 {
		goto a
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	x = Fn2362(m, 4)
	a = m.M
	if x != 0 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	bv = *(*int32)(unsafe.Add(a, _consts[0]))
	bw = Fn1132(m, bv)
	a = m.M
a:
	bb = l0 + 88
	cG = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = cG + -1
	goto l
m:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	bt = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4116(m, bt, 16915269)
	a = m.M
	goto n
x:
	w = m.G0
	ak = *(*int32)(unsafe.Add(a, uint32(o+788)))
	al = 8192
	if uint32(ak+al) < uint32(w) {
		ap = 0
		goto B
	}
	bs = *(*int32)(unsafe.Add(a, uint32(o+792)))
	if bs != 0 {
		an = 1
		ao = ak
		goto C
	}
	Fn3722(m, o)
	a = m.M
	am = *(*int32)(unsafe.Add(a, uint32(o+788)))
	an = base.B2i32(uint32(w) <= uint32(am+al))
	ao = am
C:
	ap = an & base.B2i32(uint32(ao+-16384) <= uint32(w))
B:
	m.G0 = w
	if ap == 0 {
		goto n
	}
	goto m
A:
	bx = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bx != 0 {
		goto a
	}
	ar = 0
	as = 12
	at = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	by = *(*int32)(unsafe.Add(a, uint32(l0+as)))
	if at != by {
		G = at
		goto D
	}
	bz = Fn64(m, l0)
	a = m.M
	if bz < 0 {
		goto E
	}
	bA = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	G = bA
D:
	bB = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	au = *(*int32)(unsafe.Add(a, uint32(bB+G<<2)))
	bC = *(*int32)(unsafe.Add(a, uint32(au)))
	if bC != as {
		av = 0
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = G + 1
	av = au
F:
	aw = av
G:
	if aw == 0 {
		d = x
		y = aq
		b = ar
		goto b
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	bD = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if ax != bD {
		H = ax
		goto H
	}
	bE = Fn64(m, l0)
	a = m.M
	if bE < 0 {
		goto I
	}
	bF = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	H = bF
H:
	bG = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	h = *(*int32)(unsafe.Add(a, uint32(bG+H<<2)))
	bH = *(*int32)(unsafe.Add(a, uint32(h)))
	if bH != 1 {
		aB = 0
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = H + 1
	bI = *(*int32)(unsafe.Add(a, uint32(h+4)))
	ay = Fn759(m, bI)
	a = m.M
	if ay != 0 {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	p = 0
e:
	if p == 0 {
		d = x
		y = aq
		b = ar
		goto b
	}
	aC = 0
	q = x
	r = aC
	aD = p
	I = aC
	s = 1
K:
	bP = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bP == 0 {
		goto p
	}
	aE = 0
	bQ = *(*int32)(unsafe.Add(a, _consts[0]))
	aF = *(*int32)(unsafe.Add(a, uint32(bQ+88)))
	if aF == aE {
		aG = aE
		goto L
	}
	bR = *(*int32)(unsafe.Add(a, uint32(aF+4)))
	aG = bR
L:
	if aG == 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	Fn2365(m, q)
	a = m.M
	goto a
M:
	Fn2365(m, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	cE = *(*int32)(unsafe.Add(a, _consts[0]))
	cF = Fn1132(m, cE)
	a = m.M
	goto a
N:
	Fn2365(m, q)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	cC = *(*int32)(unsafe.Add(a, _consts[0]))
	cD = Fn1132(m, cC)
	a = m.M
	goto a
b:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = y
	b9 = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if uint32(b) < 1073741825 {
		goto O
	}
	ca = Fn4137(m)
	a = m.M
	c = 0
f:
	if c == 0 {
		goto M
	}
	if b < 1 {
		goto q
	}
	aU = b & 3
	if uint32(b) < 4 {
		aZ = 0
		goto P
	}
	aV = 0
	e = aV
	aW = aV
Q:
	z = 4
	A = c + z
	cd = *(*int32)(unsafe.Add(a, uint32(A)))
	B = d + e
	ce = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(cd+e))) = ce
	cf = *(*int32)(unsafe.Add(a, uint32(A)))
	cg = *(*int32)(unsafe.Add(a, uint32(B+z)))
	*(*int32)(unsafe.Add(a, uint32(cf+e+z))) = cg
	ch = *(*int32)(unsafe.Add(a, uint32(A)))
	aX = 8
	ci = *(*int32)(unsafe.Add(a, uint32(B+aX)))
	*(*int32)(unsafe.Add(a, uint32(ch+e+aX))) = ci
	cj = *(*int32)(unsafe.Add(a, uint32(A)))
	aY = 12
	ck = *(*int32)(unsafe.Add(a, uint32(B+aY)))
	*(*int32)(unsafe.Add(a, uint32(cj+e+aY))) = ck
	O = aW + z
	if b&2147483644 != O {
		e = e + 16
		aW = O
		goto Q
	}
	if aU == 0 {
		goto q
	}
	aZ = O
P:
	C = aZ << 2
	a0 = aU
R:
	a1 = 4
	cl = *(*int32)(unsafe.Add(a, uint32(c+a1)))
	cm = *(*int32)(unsafe.Add(a, uint32(d+C)))
	*(*int32)(unsafe.Add(a, uint32(cl+C))) = cm
	a2 = a0 + -1
	if a2 != 0 {
		C = C + a1
		a0 = a2
		goto R
	}
q:
	Fn2365(m, d)
	a = m.M
	a3 = l0 + 88
	cn = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = cn + -1
	if c != 0 {
		goto S
	}
	co = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	P = Fn3603(m, 1, co)
	a = m.M
	if P != 0 {
		goto T
	}
	D = 0
g:
	T = D
	goto c
E:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	aw = 0
	goto G
I:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	p = 0
	goto e
o:
	p = aB
	goto e
J:
	az = Fn75(m, l0, ay)
	a = m.M
	if az == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
		p = 0
		goto e
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(h+12)))
	bK = *(*int32)(unsafe.Add(a, uint32(h+16)))
	aA = 20
	bL = *(*int32)(unsafe.Add(a, uint32(h+aA)))
	bM = *(*int32)(unsafe.Add(a, uint32(h+24)))
	bN = *(*int32)(unsafe.Add(a, uint32(l0+aA)))
	bO = Fn3510(m, az, 1, bJ, bK, bL, bM, bN)
	a = m.M
	aB = bO
	goto o
U:
	d = t
	y = aJ
	b = r + 1
	goto b
V:
	d = t
	y = aJ
	b = r + 1
	goto b
p:
	if r != s {
		t = q
		aI = s
		goto W
	}
	aH = Fn2364(m, q, s<<3)
	a = m.M
	if aH == 0 {
		goto N
	}
	t = aH
	aI = s << 1
W:
	*(*int32)(unsafe.Add(a, uint32(t+I))) = aD
	aJ = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	aK = 12
	aL = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	bS = *(*int32)(unsafe.Add(a, uint32(l0+aK)))
	if aL != bS {
		J = aL
		goto X
	}
	bT = Fn64(m, l0)
	a = m.M
	if bT < 0 {
		goto Y
	}
	bU = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	J = bU
X:
	bV = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	aM = *(*int32)(unsafe.Add(a, uint32(bV+J<<2)))
	bW = *(*int32)(unsafe.Add(a, uint32(aM)))
	if bW != aK {
		aN = 0
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = J + 1
	aN = aM
Z:
	aO = aN
aa:
	if aO == 0 {
		goto V
	}
	aP = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	bX = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if aP != bX {
		K = aP
		goto ab
	}
	bY = Fn64(m, l0)
	a = m.M
	if bY < 0 {
		goto ac
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	K = bZ
ab:
	b0 = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	i = *(*int32)(unsafe.Add(a, uint32(b0+K<<2)))
	b1 = *(*int32)(unsafe.Add(a, uint32(i)))
	if b1 != 1 {
		aT = 0
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = K + 1
	b2 = *(*int32)(unsafe.Add(a, uint32(i+4)))
	aQ = Fn759(m, b2)
	a = m.M
	if aQ != 0 {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	u = 0
h:
	if u == 0 {
		goto U
	}
	q = t
	r = r + 1
	aD = u
	I = I + 4
	s = aI
	goto K
Y:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	aO = 0
	goto aa
ac:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	u = 0
	goto h
r:
	u = aT
	goto h
ad:
	aR = Fn75(m, l0, aQ)
	a = m.M
	if aR == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
		u = 0
		goto h
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(i+12)))
	b4 = *(*int32)(unsafe.Add(a, uint32(i+16)))
	aS = 20
	b5 = *(*int32)(unsafe.Add(a, uint32(i+aS)))
	b6 = *(*int32)(unsafe.Add(a, uint32(i+24)))
	b7 = *(*int32)(unsafe.Add(a, uint32(l0+aS)))
	b8 = Fn3510(m, aR, 1, b3, b4, b5, b6, b7)
	a = m.M
	aT = b8
	goto r
O:
	if b != 0 {
		goto ae
	}
	L = 0
af:
	if !(uint32(L) < 4294967284) {
		cb = Fn4137(m)
		a = m.M
		c = 0
		goto f
	}
	N = L + 12
	j = Fn4698(m, b9, N)
	a = m.M
	if j != 0 {
		goto ag
	}
	cc = Fn4137(m)
	a = m.M
	c = 0
	goto f
ae:
	L = b<<2 + -4
	goto af
ag:
	if N == 0 {
		goto ah
	}
	base.MemoryFill(m, j, int32(0), N)
ah:
	*(*int32)(unsafe.Add(a, uint32(j+4))) = j + 8
	*(*int32)(unsafe.Add(a, uint32(j))) = b
	c = j
	goto f
S:
	cq = *(*int32)(unsafe.Add(a, uint32(c)))
	cr = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	k = Fn3603(m, cq+1, cr)
	a = m.M
	if k != 0 {
		goto ai
	}
	D = 0
	goto g
T:
	cp = *(*int32)(unsafe.Add(a, uint32(P+4)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = g
	D = P
	goto g
ai:
	cs = *(*int32)(unsafe.Add(a, uint32(k+4)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = g
	Q = *(*int32)(unsafe.Add(a, uint32(k)))
	if Q < 2 {
		goto s
	}
	if Q == 2 {
		a8 = 1
		goto aj
	}
	a4 = Q + -1
	l = 4
	R = 0
ak:
	S = 4
	a5 = k + S
	ct = *(*int32)(unsafe.Add(a, uint32(a5)))
	a6 = c + S
	cu = *(*int32)(unsafe.Add(a, uint32(a6)))
	cv = *(*int32)(unsafe.Add(a, uint32(cu+l+-4)))
	*(*int32)(unsafe.Add(a, uint32(ct+l))) = cv
	cw = *(*int32)(unsafe.Add(a, uint32(a5)))
	cx = *(*int32)(unsafe.Add(a, uint32(a6)))
	cy = *(*int32)(unsafe.Add(a, uint32(cx+l)))
	*(*int32)(unsafe.Add(a, uint32(cw+l+S))) = cy
	a7 = R + 2
	if a4&-2 != a7 {
		l = l + 8
		R = a7
		goto ak
	}
	if a4&1 == 0 {
		goto s
	}
	a8 = R + 3
aj:
	a9 = 4
	cz = *(*int32)(unsafe.Add(a, uint32(k+a9)))
	ba = a8 << 2
	cA = *(*int32)(unsafe.Add(a, uint32(c+a9)))
	cB = *(*int32)(unsafe.Add(a, uint32(cA+ba+-4)))
	*(*int32)(unsafe.Add(a, uint32(cz+ba))) = cB
s:
	D = k
	goto g
}
func Fn485(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var aB, J, b, aC, aD, k, K, aE, aF, g, L, aG, h, aH, N, O int32
	var P, Q, R, S, u, n, aI, o, aJ, aK, aL, v, w, T, U, V int32
	var x, W, aM, X, Y, i, aN, j, Z, aa, ab, ac, y, p, aO, q int32
	var aP, aQ, aR, z, A, ad, ae, af, B, ag, aS, ah, ai, l, d, aT int32
	var aU, e, C, aV, aW, D, E, aj, aX, ak, al, am, F, G, aY, H int32
	var an, r, ao, aZ, ap, aq, a0, ar, as, at, au, av, aw, I, a1, c int32
	var s, a2, a3, a4, f, a5, a6, a7, ax, ay, az, aA int32
	var t int64
	_, _ = aT, a5
	aB = m.G0
	J = 32
	b = aB - J
	m.G0 = b
	aC = *(*int32)(unsafe.Add(a, uint32(l0+J)))
	if aC == 17 {
		goto h
	}
	aD = m.G0
	k = aD - 48
	m.G0 = k
	K = k + 12
	Fn2994(m, K)
	a = m.M
	aE = Fn3065(m, K, l1, l4)
	a = m.M
	if -1 < aE {
		goto i
	}
	Fn2998(m, k+12)
	a = m.M
	g = 0
j:
	m.G0 = k + 48
	if g == 0 {
		goto d
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0+2708)))
	aG = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	h = Fn3050(m, L, aG-L, 0, 16936858, 0)
	a = m.M
	if h == 0 {
		goto a
	}
	if l2 != -1 {
		goto k
	}
	aH = *(*int32)(unsafe.Add(a, uint32(h+8)))
	i = aH
b:
	if l3 != -1 {
		goto l
	}
	aN = *(*int32)(unsafe.Add(a, uint32(l0+2708)))
	l = i
	d = aN
c:
	aT = 17063705
	aU = m.G0
	e = aU - 32
	m.G0 = e
	C = int32(*(*uint8)(unsafe.Add(a, _consts[3])))
	if C == 0 {
		goto m
	}
	aV = int32(*(*uint8)(unsafe.Add(a, _consts[4])))
	if aV != 0 {
		goto n
	}
m:
	aW = Fn12678(m, d, base.I32_extend8_s(C))
	a = m.M
	r = aW
e:
	m.G0 = e + 32
	ao = r - d
	aZ = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if ao == aZ-d {
		as = h
		goto o
	}
	ap = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ap {
		goto g
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aq
	if aq != 0 {
		goto g
	}
	Fn2144(m, h)
	a = m.M
g:
	a0 = *(*int32)(unsafe.Add(a, uint32(l0+2708)))
	ar = Fn3050(m, a0, ao, 0, 16936858, 0)
	a = m.M
	if ar == 0 {
		goto a
	}
	as = ar
o:
	at = *(*int32)(unsafe.Add(a, uint32(l0+2284)))
	au = *(*int32)(unsafe.Add(a, uint32(l0+464)))
	*(*int32)(unsafe.Add(a, uint32(b+24))) = l
	*(*int32)(unsafe.Add(a, uint32(b+20))) = au
	*(*int32)(unsafe.Add(a, uint32(b+16))) = as
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = au
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	if at != 0 {
		goto p
	}
	av = 20198636
q:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = av
	aw = 17038958
	I = 0
	a1 = m.G0
	c = a1 - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c))) = b
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aw
	s = Fn4648(m, aw, I)
	a = m.M
	if s < I {
		f = I
		goto f
	}
	if s != 0 {
		goto r
	}
	f = 20198636
f:
	m.G0 = c + 16
	if f == 0 {
		goto a
	}
	a5 = 0
	a6 = *(*int32)(unsafe.Add(a, _consts[5]))
	a7 = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4107(m, a7, a6, f)
	a = m.M
	ax = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ax {
		goto a
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ay
	if ay != 0 {
		goto a
	}
	Fn2144(m, f)
	a = m.M
a:
	az = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < az {
		goto d
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aA
	if aA != 0 {
		goto d
	}
	Fn2144(m, g)
	a = m.M
d:
	*(*int32)(unsafe.Add(a, uint32(l0+32))) = 17
h:
	m.G0 = b + 32
	return
i:
	aF = Fn3011(m, k+12)
	a = m.M
	g = aF
	goto j
k:
	N = 1
	if !(N <= l2) {
		i = l2
		goto b
	}
	if l2 == 1 {
		i = N
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(l0+2708)))
	P = l2 + -1
	Q = 3
	R = P & Q
	if uint32(l2+-2) < uint32(Q) {
		T = 1
		U = 0
		goto s
	}
	S = 1
	u = 0
t:
	n = O + u
	aI = int32(*(*int8)(unsafe.Add(a, uint32(n))))
	o = -65
	aJ = int32(*(*int8)(unsafe.Add(a, uint32(n+1))))
	aK = int32(*(*int8)(unsafe.Add(a, uint32(n+2))))
	aL = int32(*(*int8)(unsafe.Add(a, uint32(n+3))))
	v = S + base.B2i32(o < aI) + base.B2i32(o < aJ) + base.B2i32(o < aK) + base.B2i32(o < aL)
	w = u + 4
	if P&-4 != w {
		S = v
		u = w
		goto t
	}
	if R == 0 {
		i = v
		goto b
	}
	T = v
	U = w
s:
	V = R
	x = O + U
	W = T
u:
	aM = int32(*(*int8)(unsafe.Add(a, uint32(x))))
	X = W + base.B2i32(-65 < aM)
	Y = V + -1
	if Y != 0 {
		V = Y
		x = x + 1
		W = X
		goto u
	}
	i = X
	goto b
l:
	j = *(*int32)(unsafe.Add(a, uint32(l0+2708)))
	if l3 < 1 {
		l = l3
		d = j
		goto c
	}
	if l3 == 1 {
		l = 1
		d = j
		goto c
	}
	Z = l3 + -1
	aa = 3
	ab = Z & aa
	if uint32(l3+-2) < uint32(aa) {
		ad = 1
		ae = 0
		goto v
	}
	ac = 1
	y = 0
w:
	p = j + y
	aO = int32(*(*int8)(unsafe.Add(a, uint32(p))))
	q = -65
	aP = int32(*(*int8)(unsafe.Add(a, uint32(p+1))))
	aQ = int32(*(*int8)(unsafe.Add(a, uint32(p+2))))
	aR = int32(*(*int8)(unsafe.Add(a, uint32(p+3))))
	z = ac + base.B2i32(q < aO) + base.B2i32(q < aP) + base.B2i32(q < aQ) + base.B2i32(q < aR)
	A = y + 4
	if Z&-4 != A {
		ac = z
		y = A
		goto w
	}
	if ab == 0 {
		l = z
		d = j
		goto c
	}
	ad = z
	ae = A
v:
	af = ab
	B = j + ae
	ag = ad
x:
	aS = int32(*(*int8)(unsafe.Add(a, uint32(B))))
	ah = ag + base.B2i32(-65 < aS)
	ai = af + -1
	if ai != 0 {
		af = ai
		B = B + 1
		ag = ah
		goto x
	}
	l = ah
	d = j
	goto c
n:
	t = 0
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = t
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = t
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = t
	*(*int64)(unsafe.Add(a, uint32(e))) = t
	D = 17063706
	E = C
y:
	aj = e + int32(uint32(E)>>3)&28
	aX = *(*int32)(unsafe.Add(a, uint32(aj)))
	ak = 1
	*(*int32)(unsafe.Add(a, uint32(aj))) = int32(int64(aX) | int64(ak<<(uint(E)%32)))
	al = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	if al != 0 {
		D = D + ak
		E = al
		goto y
	}
	am = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if am == 0 {
		r = d
		goto e
	}
	F = d
	G = am
z:
	aY = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(G)>>3)&28)))
	if int32(uint32(aY)>>(uint(G)%32))&1 != 0 {
		r = F
		goto e
	}
	H = F + 1
	an = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	if an != 0 {
		F = H
		G = an
		goto z
	}
	r = H
	goto e
p:
	av = at
	goto q
r:
	a2 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = a2
	if s == 1 {
		a3 = Fn4649(m, c+8, c+4)
		a = m.M
		f = a3
		goto f
	}
	a4 = Fn4650(m, c+8, c+4, 0, s)
	a = m.M
	f = a4
	goto f
}
func Fn779(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, C, D, E, F, n, g, G, H, I, d, i, J, e, o, K int32
	var L, p, q, r, N, O, P, f, s, Q, R, t, S, u, T, U int32
	var h, v, V, W, X, Y, w, j, k, x, y, z, l, A, B, c int32
	_, _, _, _, _ = E, I, U, W, Y
	if l1 < 0 {
		goto d
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	C = *(*int32)(unsafe.Add(a, uint32(b+4)))
	D = *(*int32)(unsafe.Add(a, uint32(C+84)))
	if D&134217728 != 0 {
		goto e
	}
d:
	E = 0
	F = m.G0
	n = 16
	g = F - n
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g))) = 16960689
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = 3424
	G = *(*int32)(unsafe.Add(a, _consts[0]))
	H = *(*int32)(unsafe.Add(a, _consts[6]))
	I = Fn4108(m, G, H, 16879944, g)
	a = m.M
	m.G0 = g + n
	return -1
e:
	d = 0
	i = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if i == l1 {
		c = d
		goto a
	}
	if i != 0 {
		goto f
	}
	if l1 != 0 {
		goto g
	}
	l = 20268832
b:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l
	A = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < A {
		c = d
		goto a
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = B
	if B != 0 {
		c = d
		goto a
	}
	Fn2144(m, b)
	a = m.M
	return 0
a:
	return c
f:
	if l1 != 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 20268832
	q = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < q {
		c = d
		goto a
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	if r != 0 {
		c = d
		goto a
	}
	Fn2144(m, b)
	a = m.M
	return 0
g:
	if !(uint32(l1) < 2147483631) {
		J = *(*int32)(unsafe.Add(a, _consts[7]))
		Fn4116(m, J, 16928966)
		a = m.M
		return -1
	}
	e = Fn2372(m, l1+17)
	a = m.M
	if e == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(e+4))) = 20154224
	o = *(*int32)(unsafe.Add(a, _consts[8]))
	if 1073741823 < o {
		goto j
	}
	*(*int32)(unsafe.Add(a, _consts[8])) = o + 1
j:
	Fn2197(m, e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(e+8))) = l1
	K = 0
	*(*uint8)(unsafe.Add(a, uint32(e+l1+16))) = uint8(K)
	l = e
	goto b
i:
	L = *(*int32)(unsafe.Add(a, _consts[0]))
	p = Fn1132(m, L)
	a = m.M
	if p != 0 {
		l = p
		goto b
	}
	return -1
h:
	N = *(*int32)(unsafe.Add(a, uint32(b)))
	if N != 1 {
		goto k
	}
	O = *(*int32)(unsafe.Add(a, uint32(b+12)))
	if O == -1 {
		goto l
	}
k:
	if uint32(l1) < 2147483631 {
		goto m
	}
	P = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4116(m, P, 16928966)
	a = m.M
	return -1
c:
	if i < l1 {
		goto n
	}
	k = l1
o:
	if k == 0 {
		goto p
	}
	x = 16
	base.MemoryCopy(m, j+x, b+x, k)
p:
	*(*int32)(unsafe.Add(a, uint32(l0))) = j
	y = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < y {
		c = d
		goto a
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = z
	if z != 0 {
		c = d
		goto a
	}
	Fn2144(m, b)
	a = m.M
	return 0
l:
	if uint32(l1) < 2147483631 {
		goto q
	}
	S = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4116(m, S, 16928966)
	a = m.M
	return -1
m:
	f = Fn2372(m, l1+17)
	a = m.M
	if f == 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(f+4))) = 20154224
	s = *(*int32)(unsafe.Add(a, _consts[8]))
	if 1073741823 < s {
		goto s
	}
	*(*int32)(unsafe.Add(a, _consts[8])) = s + 1
s:
	Fn2197(m, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(f+8))) = l1
	Q = 0
	*(*uint8)(unsafe.Add(a, uint32(f+l1+16))) = uint8(Q)
	j = f
	goto c
r:
	R = *(*int32)(unsafe.Add(a, _consts[0]))
	t = Fn1132(m, R)
	a = m.M
	if t != 0 {
		j = t
		goto c
	}
	return -1
q:
	u = *(*int32)(unsafe.Add(a, _consts[9]))
	if u == 0 {
		goto t
	}
	T = *(*int32)(unsafe.Add(a, _consts[10]))
	U = m.T0[u].(func(*base.Module, int32, int32, int32) int32)(m, b, 1, T)
	a = m.M
t:
	h = Fn2374(m, b, l1+17)
	a = m.M
	if h != 0 {
		goto u
	}
	v = *(*int32)(unsafe.Add(a, _consts[9]))
	if v == 0 {
		goto v
	}
	V = *(*int32)(unsafe.Add(a, _consts[10]))
	W = m.T0[v].(func(*base.Module, int32, int32, int32) int32)(m, b, 0, V)
	a = m.M
v:
	X = *(*int32)(unsafe.Add(a, _consts[0]))
	Y = Fn1132(m, X)
	a = m.M
	return -1
u:
	*(*int32)(unsafe.Add(a, uint32(l0))) = h
	Fn2198(m, h)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h+8))) = l1
	w = 0
	*(*uint8)(unsafe.Add(a, uint32(h+l1+16))) = uint8(w)
	c = w
	goto a
n:
	k = i
	goto o
}
func Fn1250(m *base.Module, l0 int32) {
	a := m.M
	var l, n, b, ap, o, c, p, q, aq, r, s, t, ar, u, as, at int32
	var v, au, j, w, x, y, z, A, av, aw, B, C, D, E, ax, ay int32
	var az, F, aA, aB, G, H, d, I, J, aC, K, L, e, N, O, P int32
	var aD, aE, Q, R, aF, S, aG, T, aH, U, V, f, W, X, Y, g int32
	var Z, aI, aa, ab, h, ac, ad, ae, i, af, ag, aJ, ah, ai, k, aj int32
	var aK, ak, aL, al, aM, aN, am, aO, aP, an, ao int32
	l = 0
	n = -4
	b = l0 + n
	ap = *(*int32)(unsafe.Add(a, uint32(b)))
	o = ap & n
	c = l0 + -8
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(o))) = p
	q = p + 4
	aq = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(q))) = aq&3 | o
	*(*int32)(unsafe.Add(a, uint32(c))) = l
	r = *(*int32)(unsafe.Add(a, _consts[11]))
	s = r + 3824
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(s))) = t + -1
	ar = *(*int32)(unsafe.Add(a, uint32(b)))
	u = ar & 1
	*(*int32)(unsafe.Add(a, uint32(b))) = u
	as = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if as == l {
		j = r
		w = t
		x = u
	} else {
		Fn3367(m, l0)
		a = m.M
		at = *(*int32)(unsafe.Add(a, uint32(b)))
		v = *(*int32)(unsafe.Add(a, _consts[11]))
		au = *(*int32)(unsafe.Add(a, uint32(v+3824)))
		j = v
		w = au + 1
		x = at & 3
	}
	y = *(*int32)(unsafe.Add(a, uint32(j+3836)))
	z = y + 4
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(A))) = c
	*(*int32)(unsafe.Add(a, uint32(b))) = x | A
	*(*int32)(unsafe.Add(a, uint32(j+3824))) = w
	*(*int32)(unsafe.Add(a, uint32(c))) = y
	*(*int32)(unsafe.Add(a, uint32(z))) = c
	av = Fn2150(m, l0)
	a = m.M
	if av != 0 {
	} else {
		aw = *(*int32)(unsafe.Add(a, uint32(b)))
		B = aw & -4
		C = *(*int32)(unsafe.Add(a, uint32(c)))
		*(*int32)(unsafe.Add(a, uint32(B))) = C
		D = 4
		E = C + D
		ax = *(*int32)(unsafe.Add(a, uint32(E)))
		*(*int32)(unsafe.Add(a, uint32(E))) = ax&3 | B
		ay = 0
		*(*int32)(unsafe.Add(a, uint32(c))) = ay
		az = *(*int32)(unsafe.Add(a, _consts[11]))
		F = az + 3824
		aA = *(*int32)(unsafe.Add(a, uint32(F)))
		*(*int32)(unsafe.Add(a, uint32(F))) = aA + -1
		aB = *(*int32)(unsafe.Add(a, uint32(b)))
		*(*int32)(unsafe.Add(a, uint32(b))) = aB & 1
		G = *(*int32)(unsafe.Add(a, uint32(l0+D)))
		if G != 20180992 {
			K = G
		} else {
			H = l0 + 28
			d = *(*int32)(unsafe.Add(a, uint32(H)))
			if d == 0 {
			} else {
				*(*int32)(unsafe.Add(a, uint32(H))) = 0
				I = *(*int32)(unsafe.Add(a, uint32(d)))
				if 1073741823 < I {
				} else {
					J = I + -1
					*(*int32)(unsafe.Add(a, uint32(d))) = J
					if J != 0 {
					} else {
						Fn2144(m, d)
						a = m.M
					}
				}
			}
			aC = *(*int32)(unsafe.Add(a, uint32(l0+4)))
			K = aC
		}
		if K != 20180164 {
		} else {
			L = l0 + 28
			e = *(*int32)(unsafe.Add(a, uint32(L)))
			if e == 0 {
			} else {
				*(*int32)(unsafe.Add(a, uint32(L))) = 0
				N = *(*int32)(unsafe.Add(a, uint32(e)))
				if 1073741823 < N {
				} else {
					O = N + -1
					*(*int32)(unsafe.Add(a, uint32(e))) = O
					if O != 0 {
					} else {
						Fn2144(m, e)
						a = m.M
					}
				}
			}
		}
		P = l0 + 35
		aD = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
		if aD == 5 {
		} else {
			aE = 5
			*(*uint8)(unsafe.Add(a, uint32(P))) = uint8(aE)
			Q = *(*int32)(unsafe.Add(a, _consts[0]))
			R = Q + 64
			aF = *(*int32)(unsafe.Add(a, uint32(R)))
			S = l0 + 36
			if aF != S {
			} else {
				aG = *(*int32)(unsafe.Add(a, uint32(l0+40)))
				*(*int32)(unsafe.Add(a, uint32(R))) = aG
				T = Q + 68
				aH = *(*int32)(unsafe.Add(a, uint32(T)))
				*(*int32)(unsafe.Add(a, uint32(T))) = aH + 1
			}
			U = 0
			*(*int32)(unsafe.Add(a, uint32(l0+40))) = U
			Fn4188(m, S)
			a = m.M
			V = l0 + 20
			f = *(*int32)(unsafe.Add(a, uint32(V)))
			if f == U {
			} else {
				*(*int32)(unsafe.Add(a, uint32(V))) = 0
				W = *(*int32)(unsafe.Add(a, uint32(f)))
				if 1073741823 < W {
				} else {
					X = W + -1
					*(*int32)(unsafe.Add(a, uint32(f))) = X
					if X != 0 {
					} else {
						Fn2144(m, f)
						a = m.M
					}
				}
			}
		}
		Y = l0 + 36
		g = *(*int32)(unsafe.Add(a, uint32(Y)))
		Z = 1
		*(*int32)(unsafe.Add(a, uint32(Y))) = Z
		if g&Z != 0 {
		} else {
			aI = *(*int32)(unsafe.Add(a, uint32(g)))
			aa = aI + -1
			*(*int32)(unsafe.Add(a, uint32(g))) = aa
			if aa != 0 {
			} else {
				Fn2144(m, g)
				a = m.M
			}
		}
		ab = l0 + 12
		h = *(*int32)(unsafe.Add(a, uint32(ab)))
		if h == 0 {
		} else {
			*(*int32)(unsafe.Add(a, uint32(ab))) = 0
			ac = *(*int32)(unsafe.Add(a, uint32(h)))
			if 1073741823 < ac {
			} else {
				ad = ac + -1
				*(*int32)(unsafe.Add(a, uint32(h))) = ad
				if ad != 0 {
				} else {
					Fn2144(m, h)
					a = m.M
				}
			}
		}
		ae = l0 + 16
		i = *(*int32)(unsafe.Add(a, uint32(ae)))
		if i == 0 {
		} else {
			*(*int32)(unsafe.Add(a, uint32(ae))) = 0
			af = *(*int32)(unsafe.Add(a, uint32(i)))
			if 1073741823 < af {
			} else {
				ag = af + -1
				*(*int32)(unsafe.Add(a, uint32(i))) = ag
				if ag != 0 {
				} else {
					Fn2144(m, i)
					a = m.M
				}
			}
		}
		aJ = *(*int32)(unsafe.Add(a, uint32(l0+4)))
		ah = *(*int32)(unsafe.Add(a, uint32(aJ+84)))
		ai = l0 + -8
		k = *(*int32)(unsafe.Add(a, uint32(ai)))
		if k == 0 {
		} else {
			aj = -4
			aK = *(*int32)(unsafe.Add(a, uint32(l0+aj)))
			ak = aK & aj
			*(*int32)(unsafe.Add(a, uint32(ak))) = k
			aL = 0
			*(*int32)(unsafe.Add(a, uint32(ai))) = aL
			al = k + 4
			aM = *(*int32)(unsafe.Add(a, uint32(al)))
			*(*int32)(unsafe.Add(a, uint32(al))) = aM&3 | ak
			aN = *(*int32)(unsafe.Add(a, _consts[11]))
			am = aN + 3824
			aO = *(*int32)(unsafe.Add(a, uint32(am)))
			*(*int32)(unsafe.Add(a, uint32(am))) = aO + -1
		}
		aP = *(*int32)(unsafe.Add(a, _consts[11]))
		an = aP + 3752
		ao = *(*int32)(unsafe.Add(a, uint32(an)))
		if ao < 1 {
		} else {
			*(*int32)(unsafe.Add(a, uint32(an))) = ao + -1
		}
		Fn2375(m, l0+(ah<<17>>31-base.B2i32(ah&24 != 0))<<3)
		a = m.M
	}
	return
}
func Fn1319(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var aq, c, ar, as, C, k, at, au, av, aw, D, E, ax, ay, l, q int32
	var F, az, aA, aB, e, aC, aD, aE, aF, aG, aH, aI, r, G, H, g int32
	var d, aJ, aK, aL, aM, aN, I, J, s, aO, aP, K, L, N, aQ, O int32
	var aR, w, aS, x, P, Q, h, b, aT, aU, R, S, T, aV, U, f int32
	var n, y, V, aW, W, aX, X, aY, Y, aZ, Z, a0, aa, a1, z, o int32
	var t, a2, A, a3, a4, ab, p, u, a5, ac, ad, ae, af, ag, i, ah int32
	var ai, a6, aj, ak, al, a7, am, a8, v, j, B, an, ao, a9, ap int32
	_, _, _, _ = ar, av, aH, aN
	aq = m.G0
	c = aq - 32
	m.G0 = c
	if l0 != 0 {
		goto k
	}
	ar = 0
	as = m.G0
	C = 16
	k = as - C
	m.G0 = k
	*(*int32)(unsafe.Add(a, uint32(k))) = 16960912
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = 59
	at = *(*int32)(unsafe.Add(a, _consts[0]))
	au = *(*int32)(unsafe.Add(a, _consts[6]))
	av = Fn4108(m, at, au, 16879944, k)
	a = m.M
	m.G0 = k + C
	ap = 0
l:
	m.G0 = c + 32
	return ap
k:
	if 0 < l1 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = l0
	aw = Fn873(m, 20297572, c+28, -2147483647, 0)
	a = m.M
	d = aw
n:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = d
	if d == 0 {
		goto f
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(d+4)))
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(aJ+87))))
	if aK&24 != 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = l0
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = d
	aL = 0
	aM = *(*int32)(unsafe.Add(a, _consts[12]))
	aN = Fn4103(m, aM, 16974102, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = aL
	I = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < I {
		goto f
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = J
	if J != 0 {
		goto f
	}
	Fn2144(m, d)
	a = m.M
f:
	h = int32(uint32(l1) >> 31)
b:
	if h == 0 {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if b == 0 {
		goto a
	}
	aT = *(*int32)(unsafe.Add(a, uint32(b+4)))
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(aT+87))))
	if aU&16 == 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if R != 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 0
	S = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < S {
		goto h
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = T
	if T != 0 {
		goto h
	}
	Fn2144(m, b)
	a = m.M
h:
	aV = *(*int32)(unsafe.Add(a, _consts[13]))
	Fn4116(m, aV, 16920597)
	a = m.M
a:
	a9 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	ap = a9
	goto l
m:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l1
	D = 16
	E = c + D
	ax = 0
	ay = m.G0
	l = ay - D
	m.G0 = l
	q = *(*int32)(unsafe.Add(a, _consts[0]))
	if l0 == ax {
		goto q
	}
	e = Fn2167(m, l0, 20297572)
	a = m.M
	if e != 0 {
		goto r
	}
	g = 0
c:
	m.G0 = l + 16
	d = g
	goto n
q:
	F = *(*int32)(unsafe.Add(a, uint32(q+88)))
	if F == 0 {
		goto s
	}
	az = *(*int32)(unsafe.Add(a, uint32(F+4)))
	if az != 0 {
		g = 0
		goto c
	}
s:
	aA = 0
	aB = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4115(m, q, aB, 16920368)
	a = m.M
	g = aA
	goto c
r:
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = E
	aC = Fn2184(m, e)
	a = m.M
	if aC != 0 {
		goto t
	}
	aD = *(*int32)(unsafe.Add(a, uint32(e+4)))
	aE = *(*int32)(unsafe.Add(a, uint32(aD+12)))
	*(*int32)(unsafe.Add(a, uint32(l))) = aE
	aF = 0
	aG = *(*int32)(unsafe.Add(a, _consts[12]))
	aH = Fn4108(m, q, aG, 16927714, l)
	a = m.M
	r = aF
u:
	G = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < G {
		g = r
		goto c
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = H
	if H != 0 {
		g = r
		goto c
	}
	Fn2144(m, e)
	a = m.M
	g = r
	goto c
t:
	aI = Fn868(m, q, e, 16898522, E)
	a = m.M
	r = aI
	goto u
o:
	if -1 < l1 {
		h = 0
		goto b
	}
	s = 1
	aO = *(*int32)(unsafe.Add(a, uint32(d+4)))
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(aO+87))))
	if aP&8 == 0 {
		h = s
		goto b
	}
	K = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if K != 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 0
	L = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < L {
		goto i
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = N
	if N != 0 {
		goto i
	}
	Fn2144(m, d)
	a = m.M
i:
	aQ = *(*int32)(unsafe.Add(a, _consts[13]))
	Fn4116(m, aQ, 16920597)
	a = m.M
	h = s
	goto b
v:
	O = K + -1
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(d+O+16))))
	if aR != 10 {
		h = s
		goto b
	}
	w = c + 28
	aS = Fn779(m, w, O)
	a = m.M
	if -1 < aS {
		goto g
	}
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(w))) = 0
	P = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < P {
		goto g
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = Q
	if Q != 0 {
		goto g
	}
	Fn2144(m, x)
	a = m.M
g:
	h = s
	goto b
p:
	U = -1
	f = R + U
	n = *(*int32)(unsafe.Add(a, uint32(b+16)))
	y = n & 32
	switch int32(uint32(n)>>2)&7 + U {
	case 0:
		goto w
	case 1:
		goto x
	default:
	}
	if y == 0 {
		goto y
	}
	if n&64 != 0 {
		goto z
	}
	Z = 28
A:
	aa = b + Z
B:
	a1 = *(*int32)(unsafe.Add(a, uint32(aa+f<<2)))
	z = a1
j:
	if z != 10 {
		goto a
	}
	o = 0
	t = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if f < t {
		goto C
	}
	a2 = Fn3182(m, b)
	a = m.M
	j = a2
d:
	B = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = j
	an = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < an {
		goto a
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = ao
	if ao != 0 {
		goto a
	}
	Fn2144(m, B)
	a = m.M
	goto a
x:
	if y == 0 {
		goto D
	}
	if n&64 != 0 {
		goto E
	}
	X = 28
F:
	Y = b + X
G:
	aZ = int32(*(*uint16)(unsafe.Add(a, uint32(Y+f<<1))))
	z = aZ
	goto j
w:
	if y == 0 {
		goto H
	}
	if n&64 != 0 {
		goto I
	}
	V = 28
J:
	W = b + V
K:
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(W+f))))
	z = aX
	goto j
H:
	aW = *(*int32)(unsafe.Add(a, uint32(b+28)))
	W = aW
	goto K
I:
	V = 20
	goto J
D:
	aY = *(*int32)(unsafe.Add(a, uint32(b+28)))
	Y = aY
	goto G
E:
	X = 20
	goto F
y:
	a0 = *(*int32)(unsafe.Add(a, uint32(b+28)))
	aa = a0
	goto B
z:
	Z = 20
	goto A
C:
	if f < t {
		goto L
	}
	A = t
M:
	if !(-1 < A) {
		a3 = 0
		a4 = *(*int32)(unsafe.Add(a, _consts[14]))
		Fn4116(m, a4, 16929449)
		a = m.M
		j = a3
		goto d
	}
	ab = 20275416
	if f < o {
		v = ab
		goto e
	}
	if t <= o {
		v = ab
		goto e
	}
	p = A - o
	u = *(*int32)(unsafe.Add(a, uint32(b+16)))
	if u&64 == 0 {
		goto N
	}
	if u&32 == 0 {
		goto O
	}
	ac = b + 20
P:
	ad = ac + o
	if p != 1 {
		goto Q
	}
	ae = int32(*(*int8)(unsafe.Add(a, uint32(ad))))
	af = ae & 255
	if ae < 0 {
		goto R
	}
	ag = af*24 + 20302276
S:
	j = ag
	goto d
L:
	A = f
	goto M
e:
	j = v
	goto d
N:
	ak = b + 28
	al = int32(uint32(u)>>2) & 7
	if u&32 != 0 {
		am = ak
		goto T
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(ak)))
	am = a7
T:
	a8 = Fn3056(m, al, am+al*o, p)
	a = m.M
	v = a8
	goto e
O:
	a5 = *(*int32)(unsafe.Add(a, uint32(b+28)))
	ac = a5
	goto P
Q:
	i = Fn3042(m, p, 127)
	a = m.M
	if i != 0 {
		goto U
	}
	j = 0
	goto d
R:
	ag = af<<5 + 20301252
	goto S
U:
	ah = *(*int32)(unsafe.Add(a, uint32(i+16)))
	if ah&32 == 0 {
		goto V
	}
	if ah&64 != 0 {
		goto W
	}
	ai = 28
X:
	aj = i + ai
Y:
	if p == 0 {
		v = i
		goto e
	}
	base.MemoryCopy(m, aj, ad, p)
	j = i
	goto d
V:
	a6 = *(*int32)(unsafe.Add(a, uint32(i+28)))
	aj = a6
	goto Y
W:
	ai = 20
	goto X
}
func Fn1764(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aF, r, aG, s, h, J, i, j, K, e, aH, aI, aJ, k, aK, L int32
	var N, O, P, aL, t, u, Q, aM, l, R, S, aN, f, T, U, v int32
	var aO, V, aP, W, aQ, aR, w, X, n, Y, b, aS, aT, aU, g, aV int32
	var aW, aX, Z, aY, aa, aZ, ab, ac, ad, a0, ae, x, af, ag, a1, ah int32
	var y, ai, aj, z, ak, al, a2, am, an, a3, ao, a4, A, ap, aq, ar int32
	var a5, as, B, at, au, C, av, aw, a6, ax, ay, a7, az, a8, D, aA int32
	var E, F, G, o, H, c, I, a9, ba, aB, aC, bb, p, aD, aE, q int32
	var bc, bd, be, bf, bg, bh, d int32
	_ = aY
	aF = m.G0
	r = aF - 16
	m.G0 = r
	if l3 == 0 {
		goto n
	}
	aG = *(*int32)(unsafe.Add(a, uint32(l3+8)))
	s = aG + l2
e:
	h = 0
	J = Fn4244(m, l1, l2, h, l3, 20189532, h, 2, h, h, r+4)
	a = m.M
	if J == h {
		d = h
		goto a
	}
	i = J
	j = s
o:
	if j != 0 {
		goto p
	}
	E = 0
	F = 1
f:
	G = E
	o = F
	H = 0
g:
	c = Fn743(m, o, 0)
	a = m.M
	if c != 0 {
		goto q
	}
	d = 0
a:
	m.G0 = r + 16
	return d
n:
	if l1 == 0 {
		s = l2
		goto e
	}
	if 3 <= uint32(l2) {
		s = l2
		goto e
	}
	i = l1
	j = l2
	goto o
r:
	bg = 0
	bh = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4116(m, bh, 17048069)
	a = m.M
	d = bg
	goto a
p:
	K = *(*int32)(unsafe.Add(a, uint32(i)))
	if K != 0 {
		goto s
	}
	n = 1
	Y = j
t:
	b = *(*int32)(unsafe.Add(a, uint32(i+4)))
	if b == 0 {
		goto u
	}
	aS = *(*int32)(unsafe.Add(a, uint32(b+4)))
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(aS+87))))
	if aT&16 != 0 {
		goto v
	}
	aU = m.G0
	g = aU - 16
	m.G0 = g
	aV = *(*int32)(unsafe.Add(a, _consts[12]))
	if b != 20198636 {
		goto w
	}
	Z = 16920033
x:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = Z
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 16859831
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = 17047632
	*(*int32)(unsafe.Add(a, uint32(g))) = 16840989
	aY = Fn4103(m, aV, 16847981, g)
	a = m.M
	m.G0 = g + 16
	d = 0
	goto a
s:
	e = Fn507(m, K)
	a = m.M
	if e == 0 {
		goto y
	}
	aH = *(*int32)(unsafe.Add(a, uint32(e+4)))
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(aH+87))))
	if aI&1 != 0 {
		goto z
	}
	aJ = *(*int32)(unsafe.Add(a, _consts[12]))
	Fn4116(m, aJ, 16951298)
	a = m.M
A:
	f = -1
b:
	T = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < T {
		goto h
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = U
	if U != 0 {
		goto h
	}
	Fn2144(m, e)
	a = m.M
h:
	if f != -1 {
		goto B
	}
y:
	v = 0
	aO = *(*int32)(unsafe.Add(a, _consts[0]))
	V = *(*int32)(unsafe.Add(a, uint32(aO+88)))
	if V == v {
		W = v
		goto C
	}
	aP = *(*int32)(unsafe.Add(a, uint32(V+4)))
	W = aP
C:
	if W == 0 {
		goto i
	}
	d = v
	goto a
D:
	w = 0
	X = j + -1
	if X == w {
		G = w
		o = f
		H = w
		goto g
	}
	n = f
	Y = X
	goto t
i:
	aQ = 0
	aR = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4116(m, aR, 16908703)
	a = m.M
	d = aQ
	goto a
B:
	if -1 < f {
		goto D
	}
	goto i
z:
	k = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if !(15 < uint32(k)) {
		aK = *(*int32)(unsafe.Add(a, uint32(e+12)))
		f = aK * (1 - k&3)
		goto b
	}
	L = 3
	N = int32(uint32(k) >> (uint(L) % 32))
	O = k & L
	P = N<<2 + e
	aL = *(*int32)(unsafe.Add(a, uint32(P+8)))
	t = aL
	u = P + 4
	Q = N + -1
E:
	if 3 < uint32(t) {
		goto c
	}
	aM = *(*int32)(unsafe.Add(a, uint32(u)))
	l = aM | t<<30
	R = Q + -1
	if 0 < R {
		t = l
		u = u + -4
		Q = R
		goto E
	}
	if l < 0 {
		goto F
	}
	f = l * (1 - O)
	goto b
c:
	aN = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4116(m, aN, 16803312)
	a = m.M
	goto A
F:
	if uint32(O) < 2 {
		goto c
	}
	S = -2147483648
	if l == S {
		f = S
		goto b
	}
	goto c
v:
	ac = 1
	if Y == ac {
		x = 0
		goto G
	}
	ad = 0
	a0 = *(*int32)(unsafe.Add(a, uint32(i+8)))
	ae = Fn2163(m, a0)
	a = m.M
	if ae < ad {
		d = ad
		goto a
	}
	x = ae
G:
	af = 20293572
	if b != af {
		goto H
	}
	ap = 1
I:
	if ap != 0 {
		G = x
		o = n
		H = ac
		goto g
	}
	aq = 20284744
	if b != aq {
		goto J
	}
	aA = 1
K:
	if aA == 0 {
		goto r
	}
	E = x
	F = n
	goto f
u:
	aa = 0
	aZ = *(*int32)(unsafe.Add(a, uint32(i+8)))
	ab = Fn2163(m, aZ)
	a = m.M
	if aa <= ab {
		E = ab
		F = n
		goto f
	}
	d = aa
	goto a
w:
	aW = *(*int32)(unsafe.Add(a, uint32(b+4)))
	aX = *(*int32)(unsafe.Add(a, uint32(aW+12)))
	Z = aX
	goto x
H:
	ag = 0
	a1 = *(*int32)(unsafe.Add(a, _consts[15]))
	ah = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if a1 != ah {
		A = ag
		goto j
	}
	y = *(*int32)(unsafe.Add(a, _consts[16]))
	ai = 2
	aj = 7
	z = *(*int32)(unsafe.Add(a, uint32(b+16)))
	ak = int32(uint32(z)>>(uint(ai)%32)) & aj
	if int32(uint32(y)>>(uint(ai)%32))&aj != ak {
		A = ag
		goto j
	}
	if z&32 == 0 {
		goto L
	}
	if z&64 != 0 {
		goto M
	}
	al = 28
N:
	am = b + al
O:
	if y&32 == 0 {
		goto P
	}
	if y&64 != 0 {
		goto Q
	}
	an = 28
R:
	ao = af + an
S:
	a4 = Fn12675(m, am, ao, ak*ah)
	a = m.M
	A = base.B2i32(a4 == 0)
j:
	ap = A
	goto I
L:
	a2 = *(*int32)(unsafe.Add(a, uint32(b+28)))
	am = a2
	goto O
M:
	al = 20
	goto N
P:
	a3 = *(*int32)(unsafe.Add(a, _consts[17]))
	ao = a3
	goto S
Q:
	an = 20
	goto R
J:
	ar = 0
	a5 = *(*int32)(unsafe.Add(a, _consts[18]))
	as = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if a5 != as {
		D = ar
		goto k
	}
	B = *(*int32)(unsafe.Add(a, _consts[19]))
	at = 2
	au = 7
	C = *(*int32)(unsafe.Add(a, uint32(b+16)))
	av = int32(uint32(C)>>(uint(at)%32)) & au
	if int32(uint32(B)>>(uint(at)%32))&au != av {
		D = ar
		goto k
	}
	if C&32 == 0 {
		goto T
	}
	if C&64 != 0 {
		goto U
	}
	aw = 28
V:
	ax = b + aw
W:
	if B&32 == 0 {
		goto X
	}
	if B&64 != 0 {
		goto Y
	}
	ay = 28
Z:
	az = aq + ay
aa:
	a8 = Fn12675(m, ax, az, av*as)
	a = m.M
	D = base.B2i32(a8 == 0)
k:
	aA = D
	goto K
T:
	a6 = *(*int32)(unsafe.Add(a, uint32(b+28)))
	ax = a6
	goto W
U:
	aw = 20
	goto V
X:
	a7 = *(*int32)(unsafe.Add(a, _consts[20]))
	az = a7
	goto aa
Y:
	ay = 20
	goto Z
q:
	I = *(*int32)(unsafe.Add(a, uint32(c+256)))
	if I == 0 {
		aB = c
		goto l
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(c+264)))
	if a9 == 0 {
		goto ab
	}
	ba = *(*int32)(unsafe.Add(a, uint32(I+20)))
	aC = ba
ac:
	bb = Fn1664(m, l0, aC, o, H, G, 1)
	a = m.M
	if -1 < bb {
		goto ad
	}
	if c == 0 {
		goto m
	}
	p = *(*int32)(unsafe.Add(a, uint32(c+256)))
	if p == 0 {
		goto d
	}
	aD = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aD {
		goto d
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aE
	if aE != 0 {
		goto d
	}
	Fn2144(m, p)
	a = m.M
d:
	q = *(*int32)(unsafe.Add(a, _consts[11]))
	bc = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[21])))
	if bc != 0 {
		goto ae
	}
	bd = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(c))) = bd
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[21]))) = 1
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[22]))) = c
af:
	d = 0
	goto a
ad:
	be = *(*int32)(unsafe.Add(a, uint32(c+260)))
	bf = Fn744(m, c, be)
	a = m.M
	d = bf
	goto a
l:
	aC = aB
	goto ac
ab:
	aB = I + 16
	goto l
m:
	goto af
ae:
	Fn2365(m, c)
	a = m.M
	goto m
}
func Fn1863(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ax, h, i, ay, D, o, p, E, F, G, q, H, az, I, r, s int32
	var j, aA, J, t, u, K, L, N, v, O, aB, P, w, x, Q, aC int32
	var aD, R, S, T, U, aE, d, y, V, z, A, aF, W, aG, X, B int32
	var Y, Z, C, aH, aa, b, ab, c, aI, ac, ad, aJ, e, ae, af, ag int32
	var ah, k, aK, ai, aL, aj, ak, al, am, an, ao, ap, aq, ar, aM, l int32
	var as, at, aN, au, g, av, f, aw, n int32
	_ = aJ
	ax = m.G0
	h = ax - 16
	m.G0 = h
	i = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if i == 20193232 {
		goto b
	}
	ay = *(*int32)(unsafe.Add(a, uint32(i+84)))
	if ay&536870912 != 0 {
		goto b
	}
	D = 20193232
	o = *(*int32)(unsafe.Add(a, uint32(i+172)))
	if o != 0 {
		goto p
	}
	p = i
q:
	if p != D {
		goto r
	}
	s = 1
i:
	if s != 0 {
		goto b
	}
	f = 20199428
c:
	aw = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aw {
		n = f
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = aw + 1
	n = f
d:
	m.G0 = h + 16
	return n
b:
	j = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if j == 20193232 {
		goto e
	}
	aA = *(*int32)(unsafe.Add(a, uint32(j+84)))
	if aA&536870912 != 0 {
		goto e
	}
	J = 20193232
	t = *(*int32)(unsafe.Add(a, uint32(j+172)))
	if t != 0 {
		goto s
	}
	u = j
t:
	if u != J {
		goto u
	}
	x = 1
j:
	if x != 0 {
		goto e
	}
	f = 20199428
	goto c
f:
	s = r
	goto i
p:
	F = 0
	G = *(*int32)(unsafe.Add(a, uint32(o+8)))
	if G < 1 {
		r = F
		goto f
	}
	q = o + 16
	H = G
v:
	az = *(*int32)(unsafe.Add(a, uint32(q)))
	if az == D {
		goto w
	}
	I = H + -1
	if I == 0 {
		r = F
		goto f
	}
	q = q + 4
	H = I
	goto v
x:
	r = 0
	goto f
r:
	E = *(*int32)(unsafe.Add(a, uint32(p+128)))
	if E != 0 {
		p = E
		goto q
	}
	goto x
w:
	s = 1
	goto i
e:
	if l2&-2 == 2 {
		goto y
	}
	f = 20199428
	goto c
g:
	x = w
	goto j
s:
	L = 0
	N = *(*int32)(unsafe.Add(a, uint32(t+8)))
	if N < 1 {
		w = L
		goto g
	}
	v = t + 16
	O = N
z:
	aB = *(*int32)(unsafe.Add(a, uint32(v)))
	if aB == J {
		goto A
	}
	P = O + -1
	if P == 0 {
		w = L
		goto g
	}
	v = v + 4
	O = P
	goto z
B:
	w = 0
	goto g
u:
	K = *(*int32)(unsafe.Add(a, uint32(u+128)))
	if K != 0 {
		u = K
		goto t
	}
	goto B
A:
	x = 1
	goto j
y:
	Q = 8
	aC = *(*int32)(unsafe.Add(a, uint32(l0+Q)))
	aD = *(*int32)(unsafe.Add(a, uint32(l1+Q)))
	if aC != aD {
		g = 0
		goto a
	}
	R = 24
	S = 1
	T = l0 + R
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	aE = *(*int32)(unsafe.Add(a, uint32(U+16)))
	if aE < S {
		g = S
		goto a
	}
	d = U
	y = R
	V = 0
	z = 20
	A = 4
C:
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(d+5))))
	W = int32(1) << (uint(aF) % 32)
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(d+6))))
	if aG == 0 {
		goto D
	}
	X = int32(int64(d)+int64(W)) + y
	B = *(*int32)(unsafe.Add(a, uint32(X+-4)))
	if B == 0 {
		l = d
		goto h
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	if Y != 0 {
		goto E
	}
	Z = X
F:
	aa = Z
	b = B
	ab = B + 12
G:
	c = *(*int32)(unsafe.Add(a, uint32(aa)))
	if c == 0 {
		l = d
		goto h
	}
	aI = *(*int32)(unsafe.Add(a, uint32(ab)))
	ac = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ac {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ac + 1
H:
	ad = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < ad {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = ad + 1
I:
	aJ = Fn1781(m, l1, b, aI, h+12)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if e != 0 {
		goto J
	}
	ae = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < ae {
		goto k
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = af
	if af != 0 {
		goto k
	}
	Fn2144(m, b)
	a = m.M
k:
	ag = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ag {
		goto l
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ah
	if ah != 0 {
		goto l
	}
	Fn2144(m, c)
	a = m.M
l:
	k = 0
	aK = *(*int32)(unsafe.Add(a, _consts[0]))
	ai = *(*int32)(unsafe.Add(a, uint32(aK+88)))
	if ai == k {
		aj = k
		goto K
	}
	aL = *(*int32)(unsafe.Add(a, uint32(ai+4)))
	aj = aL
K:
	if aj == 0 {
		g = k
		goto a
	}
	n = k
	goto d
a:
	if g == base.B2i32(l2 == 2) {
		goto L
	}
	av = 20150632
M:
	f = av
	goto c
N:
	au = 0
	if al != 0 {
		n = au
		goto d
	}
	g = au
	goto a
h:
	as = 1
	at = V + as
	aN = *(*int32)(unsafe.Add(a, uint32(l+16)))
	if at < aN {
		d = l
		y = y + 8
		V = at
		z = z + 12
		A = A + 4
		goto C
	}
	g = as
	goto a
D:
	C = int32(int64(d)+int64(W)) + z
	aH = *(*int32)(unsafe.Add(a, uint32(C+4)))
	aa = C + 8
	b = aH
	ab = C
	goto G
E:
	Z = Y + A
	goto F
J:
	ak = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ak {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = ak + 1
O:
	al = Fn2162(m, c, e, 2)
	a = m.M
	am = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < am {
		goto m
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = an
	if an != 0 {
		goto m
	}
	Fn2144(m, b)
	a = m.M
m:
	ao = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ao {
		goto n
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ap
	if ap != 0 {
		goto n
	}
	Fn2144(m, c)
	a = m.M
n:
	aq = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aq {
		goto o
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ar
	if ar != 0 {
		goto o
	}
	Fn2144(m, e)
	a = m.M
o:
	if al < 1 {
		goto N
	}
	aM = *(*int32)(unsafe.Add(a, uint32(T)))
	l = aM
	goto h
L:
	av = 20150616
	goto M
}
func Fn1900(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bf, o, U, d, V, bg, b, bh, W, bi, bj, j, X, bk, Y, Z int32
	var x, p, e, k, bl, aa, ab, ac, ad, ae, y, bm, af, ag, bn, ah int32
	var ai, aj, ak, z, bo, al, am, A, bp, an, ao, ap, aq, B, bq, ar int32
	var as, q, br, at, au, bs, av, bt, l, aw, ax, bu, bv, r, ay, az int32
	var aA, aB, aC, n, aD, bw, s, bx, by, bz, C, D, aE, aF, aG, E int32
	var aH, bA, aI, aJ, F, bB, t, u, bC, bD, aK, g, aL, aM, aN, aO int32
	var G, aP, bE, aQ, bF, h, aR, bG, aS, H, aT, bH, aU, I, i, bI int32
	var bJ, bK, bL, bM, bN, bO, bP, f, bQ, bR, bS, bT, bU, bV, aV, aW int32
	var aX, aY, aZ, a0, a1, a2, a3, a4, bW, bX, J, a5, bY, K, L, v int32
	var w, bZ, N, O, a6, P, a7, b0, Q, R, S, a8, a9, ba, b1, bb int32
	var bc, b2, T, bd, be, c int32
	_ = bM
	bf = m.G0
	o = bf - 16
	m.G0 = o
	U = l0 + -12
	d = *(*int32)(unsafe.Add(a, uint32(U)))
	V = 4
	bg = *(*int32)(unsafe.Add(a, uint32(l0+V)))
	b = *(*int32)(unsafe.Add(a, uint32(bg+444)))
	bh = *(*int32)(unsafe.Add(a, uint32(l2+V)))
	if bh != 20225472 {
		goto k
	}
	W = *(*int32)(unsafe.Add(a, uint32(l2+12)))
	if W != -1 {
		j = W
		goto l
	}
	bi = *(*int32)(unsafe.Add(a, _consts[23]))
	bj = m.T0[bi].(func(*base.Module, int32) int32)(m, l2)
	a = m.M
	j = bj
l:
	X = Fn1778(m, b, l2, j)
	a = m.M
	if X != -1 {
		l = X
		goto e
	}
	bk = *(*int32)(unsafe.Add(a, uint32(b+12)))
	if bk < 1 {
		l = -1
		goto e
	}
	Y = 8
	*(*int32)(unsafe.Add(a, uint32(b+Y))) = 0
	Z = -1
	x = int32(*(*uint8)(unsafe.Add(a, uint32(b+4))))
	p = int32(int64(Z<<(uint(x)%32)) ^ int64(Z))
	e = j & p
	if uint32(x) < uint32(Y) {
		goto m
	}
	k = b + 20
	if 15 < uint32(x) {
		goto n
	}
	bl = int32(*(*int16)(unsafe.Add(a, uint32(k+e<<1))))
	if bl < 0 {
		af = e
		goto o
	}
	aa = j
	ab = e
p:
	ac = 5
	ad = int32(uint32(aa) >> (uint(ac) % 32))
	ae = 1
	y = (ad + ab*ac + ae) & p
	bm = int32(*(*int16)(unsafe.Add(a, uint32(k+y<<(uint(ae)%32)))))
	if 0 <= bm {
		aa = ad
		ab = y
		goto p
	}
	af = y
o:
	ag = *(*int32)(unsafe.Add(a, uint32(b+16)))
	*(*uint16)(unsafe.Add(a, uint32(k+af<<1))) = uint16(ag)
	q = ag
f:
	br = int32(*(*uint8)(unsafe.Add(a, uint32(b+5))))
	at = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < at {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = at + 1
q:
	*(*int32)(unsafe.Add(a, uint32(int32(int64(b)+int64(int32(1)<<(uint(br)%32)))+q<<3+20))) = l2
	au = b + 12
	bs = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(au))) = bs + -1
	av = b + 16
	bt = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(av))) = bt + 1
	l = q
e:
	if l != -1 {
		goto r
	}
k:
	if d != 0 {
		goto s
	}
	aw = 0
	ax = *(*int32)(unsafe.Add(a, uint32(b)))
	if ax < aw {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = ax + 1
t:
	bu = *(*int32)(unsafe.Add(a, uint32(b+16)))
	bv = *(*int32)(unsafe.Add(a, uint32(b+12)))
	r = bu + bv
	if r == 0 {
		F = aw
		goto g
	}
	ay = 3
	az = r & ay
	aA = 0
	if uint32(r+-1) < uint32(ay) {
		aE = aA
		aF = aA
		goto u
	}
	aB = 0
	aC = aB
	n = l1 + 16
	aD = aB
v:
	bw = *(*int32)(unsafe.Add(a, uint32(n+-12)))
	s = 0
	bx = *(*int32)(unsafe.Add(a, uint32(n+-8)))
	by = *(*int32)(unsafe.Add(a, uint32(n+-4)))
	bz = *(*int32)(unsafe.Add(a, uint32(n)))
	C = aC + base.B2i32(bw != s) + base.B2i32(bx != s) + base.B2i32(by != s) + base.B2i32(bz != s)
	D = aD + 4
	if r&-4 != D {
		aC = C
		n = n + 16
		aD = D
		goto v
	}
	if az == 0 {
		F = C
		goto g
	}
	aE = C
	aF = D
u:
	aG = aE
	E = aF<<2 + l1 + 4
	aH = az
w:
	bA = *(*int32)(unsafe.Add(a, uint32(E)))
	aI = aG + base.B2i32(bA != 0)
	aJ = aH + -1
	if aJ != 0 {
		aG = aI
		E = E + 4
		aH = aJ
		goto w
	}
	F = aI
g:
	bB = 0
	t = *(*int32)(unsafe.Add(a, _consts[11]))
	u = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[24])))
	if u == bB {
		goto x
	}
	bC = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[24]))) = bC
	bD = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[25]))) = bD + -1
	Fn2197(m, u)
	a = m.M
	g = u
y:
	aL = *(*int32)(unsafe.Add(a, _consts[11]))
	aM = *(*int32)(unsafe.Add(a, uint32(aL+3836)))
	aN = aM + 4
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	G = g + -8
	*(*int32)(unsafe.Add(a, uint32(aO))) = G
	aP = g + -4
	bE = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aO | bE&3
	*(*int32)(unsafe.Add(a, uint32(g+28))) = l1
	*(*int32)(unsafe.Add(a, uint32(g+24))) = b
	*(*int64)(unsafe.Add(a, uint32(g+16))) = 0
	*(*int32)(unsafe.Add(a, uint32(g+8))) = F
	aQ = aL + 3824
	bF = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = bF + 1
	*(*int32)(unsafe.Add(a, uint32(G))) = aM
	*(*int32)(unsafe.Add(a, uint32(aN))) = G
	h = g
z:
	if h != 0 {
		goto A
	}
	c = -1
a:
	m.G0 = o + 16
	return c
r:
	aU = l1 + 4
	I = aU + l<<2
	i = *(*int32)(unsafe.Add(a, uint32(I)))
	if l3|i != 0 {
		goto B
	}
	bI = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	bJ = *(*int32)(unsafe.Add(a, uint32(bI+12)))
	*(*int32)(unsafe.Add(a, uint32(o))) = bJ
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = l2
	bK = 0
	bL = *(*int32)(unsafe.Add(a, _consts[26]))
	bM = Fn4103(m, bL, 17049664, o)
	a = m.M
	bN = *(*int32)(unsafe.Add(a, _consts[26]))
	bO = Fn4122(m, bN)
	a = m.M
	if bO == bK {
		goto b
	}
	bP = 0
	f = Fn4125(m)
	a = m.M
	bQ = *(*int32)(unsafe.Add(a, _consts[26]))
	bR = Fn4118(m, f, bQ)
	a = m.M
	if bR == bP {
		goto c
	}
	bS = *(*int32)(unsafe.Add(a, uint32(f+40)))
	if bS != 0 {
		goto c
	}
	bT = *(*int32)(unsafe.Add(a, uint32(f+36)))
	if bT != 0 {
		goto c
	}
	bU = Fn2171(m, f, 20294932, l2)
	a = m.M
	if bU != 0 {
		goto C
	}
	bV = Fn2171(m, f, 20295528, l0)
	a = m.M
	if bV == 0 {
		goto c
	}
C:
	aV = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aV {
		goto b
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aW
	if aW != 0 {
		goto b
	}
	Fn2144(m, f)
	a = m.M
D:
	c = -1
	goto a
m:
	A = b + 20
	bp = int32(*(*int8)(unsafe.Add(a, uint32(A+e))))
	if bp < 0 {
		ar = e
		goto E
	}
	an = j
	ao = e
F:
	ap = 5
	aq = int32(uint32(an) >> (uint(ap) % 32))
	B = (aq + ao*ap + 1) & p
	bq = int32(*(*int8)(unsafe.Add(a, uint32(A+B))))
	if 0 <= bq {
		an = aq
		ao = B
		goto F
	}
	ar = B
E:
	as = *(*int32)(unsafe.Add(a, uint32(b+16)))
	*(*uint8)(unsafe.Add(a, uint32(A+ar))) = uint8(as)
	q = as
	goto f
n:
	bn = *(*int32)(unsafe.Add(a, uint32(k+e<<2)))
	if bn < 0 {
		al = e
		goto G
	}
	ah = j
	ai = e
H:
	aj = 5
	ak = int32(uint32(ah) >> (uint(aj) % 32))
	z = (ak + ai*aj + 1) & p
	bo = *(*int32)(unsafe.Add(a, uint32(k+z<<2)))
	if 0 <= bo {
		ah = ak
		ai = z
		goto H
	}
	al = z
G:
	am = *(*int32)(unsafe.Add(a, uint32(b+16)))
	*(*int32)(unsafe.Add(a, uint32(k+al<<2))) = am
	q = am
	goto f
s:
	bH = Fn1897(m, d, l2, l3)
	a = m.M
	c = bH
	goto a
A:
	aR = -1
	bG = Fn1897(m, h, l2, l3)
	a = m.M
	if aR < bG {
		goto I
	}
	aS = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aS {
		c = aR
		goto a
	}
	H = -1
	aT = aS + H
	*(*int32)(unsafe.Add(a, uint32(h))) = aT
	if aT != 0 {
		c = H
		goto a
	}
	Fn2144(m, h)
	a = m.M
	c = H
	goto a
x:
	aK = Fn4220(m, 20190240)
	a = m.M
	if aK != 0 {
		g = aK
		goto y
	}
	Fn1777(m, b)
	a = m.M
	h = 0
	goto z
I:
	*(*int32)(unsafe.Add(a, uint32(U))) = h
	c = 0
	goto a
B:
	if d == 0 {
		goto h
	}
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(d+16))))
	if aX == 0 {
		goto h
	}
	if l3 != 0 {
		goto J
	}
	aY = 2
K:
	if i != 0 {
		goto L
	}
	aZ = 0
M:
	Fn1789(m, aX, aZ, d, l2, l3)
	a = m.M
h:
	if l3 == 0 {
		goto N
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 1073741823 < a0 {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = a0 + 1
O:
	*(*int32)(unsafe.Add(a, uint32(I))) = l3
	if i == 0 {
		goto d
	}
i:
	T = 0
	bd = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bd {
		c = T
		goto a
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = be
	if be != 0 {
		c = T
		goto a
	}
	Fn2144(m, i)
	a = m.M
	c = T
	goto a
b:
	goto D
c:
	Fn4105(m, f)
	a = m.M
	goto b
J:
	aY = 1
	goto K
L:
	aZ = aY
	goto M
P:
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l1+1))))
	v = a1
Q:
	w = v + 1
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(l1+K<<2+v+4))))
	if l != bZ {
		v = w
		goto Q
	}
	N = v + 0
	O = L + -1
	if O <= N {
		goto j
	}
	a6 = L - w
	if a6&3 == 0 {
		R = N
		goto R
	}
	P = 0
S:
	a7 = l1 + K<<2 + w + P
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(a7+4))))
	*(*uint8)(unsafe.Add(a, uint32(a7+3))) = uint8(b0)
	Q = P + 1
	if (N^-1+L)&3 != Q {
		P = Q
		goto S
	}
	R = w + Q + -1
R:
	if uint32(a6+-1) < 3 {
		goto j
	}
	S = l1 + K<<2
	a8 = O
T:
	a9 = S + R
	ba = 4
	b1 = *(*int32)(unsafe.Add(a, uint32(a9+5)))
	*(*int32)(unsafe.Add(a, uint32(a9+ba))) = b1
	bb = a8 + -4
	if R != bb {
		S = S + ba
		a8 = bb
		goto T
	}
j:
	*(*uint8)(unsafe.Add(a, uint32(l1+1))) = uint8(O)
	if d == 0 {
		goto i
	}
	bc = d + 8
	b2 = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = b2 + -1
	goto i
d:
	a2 = 1
	a3 = l1 + a2
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(a3))))
	bW = a4 + a2
	*(*uint8)(unsafe.Add(a, uint32(a3))) = uint8(bW)
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	*(*uint8)(unsafe.Add(a, uint32(a4+(aU+bX<<2)))) = uint8(l)
	J = 0
	if d == J {
		c = J
		goto a
	}
	a5 = d + 8
	bY = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = bY + 1
	c = J
	goto a
N:
	a1 = 0
	*(*int32)(unsafe.Add(a, uint32(I))) = a1
	if i != 0 {
		goto P
	}
	goto d
	goto d
}
func Fn1907(m *base.Module, l0 int32) {
	a := m.M
	var J, z, aJ, d, aK, h, K, aL, L, aM, i, N, j, O, P, Q int32
	var aN, c, aO, A, R, e, S, T, U, aP, B, V, f, W, k, l int32
	var X, n, aQ, Y, aR, Z, aS, C, aT, aa, ab, ac, D, ad, E, aU int32
	var ae, af, aV, aW, F, ag, ah, ai, aX, aY, G, aZ, aj, H, ak, al int32
	var b, I, a0, am, o, a1, p, an, q, ao, ap, r, aq, ar, as, s int32
	var at, t, au, av, u, aw, ax, ay, a2, a3, v, az, a4, aA, a5, a6 int32
	var g, a7, aB, a8, w, aC, x, aD, aE, aF, a9, aG, y, aH, aI int32
	_ = aY
	J = 4
	z = *(*int32)(unsafe.Add(a, uint32(l0+J)))
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(z+84))))
	if aJ&J == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0+-12)))
	if d != 0 {
		goto m
	}
	aK = *(*int32)(unsafe.Add(a, uint32(z+16)))
	h = l0 + aK
	K = h + 3
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	if aL == 0 {
		goto b
	}
	L = 0
	*(*uint8)(unsafe.Add(a, uint32(K))) = uint8(L)
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if aM == L {
		goto b
	}
	i = h + 4
	N = 0
n:
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	if j == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = 0
	O = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < O {
		goto c
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = P
	if P != 0 {
		goto c
	}
	Fn2144(m, j)
	a = m.M
c:
	Q = N + 1
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if uint32(Q) < uint32(aN) {
		i = i + 4
		N = Q
		goto n
	}
o:
	if d == 0 {
		goto b
	}
a:
	aG = l0 + -12
	y = *(*int32)(unsafe.Add(a, uint32(aG)))
	if y == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = 0
	aH = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aH {
		goto b
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aI
	if aI != 0 {
		goto b
	}
	Fn2144(m, y)
	a = m.M
b:
	return
m:
	c = *(*int32)(unsafe.Add(a, uint32(d+28)))
	aO = *(*int32)(unsafe.Add(a, uint32(z+16)))
	if c != l0+aO {
		goto a
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	R = A << 2
	e = Fn2362(m, R+(A+3)&508+4)
	a = m.M
	if e == 0 {
		goto p
	}
	S = 1
	T = e + S
	U = 0
	*(*uint16)(unsafe.Add(a, uint32(T))) = uint16(U)
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(A)
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(c+S))))
	*(*uint8)(unsafe.Add(a, uint32(T))) = uint8(aP)
	B = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if B == U {
		goto q
	}
	V = 4
	base.MemoryCopy(m, e+R+V, c+B<<2+V, B)
q:
	f = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if f == 0 {
		goto l
	}
	W = f & 3
	if uint32(f) < 4 {
		ab = 0
		goto r
	}
	k = 0
s:
	l = e + k
	X = 4
	n = c + k
	aQ = *(*int32)(unsafe.Add(a, uint32(n+X)))
	*(*int32)(unsafe.Add(a, uint32(l+X))) = aQ
	Y = 8
	aR = *(*int32)(unsafe.Add(a, uint32(n+Y)))
	*(*int32)(unsafe.Add(a, uint32(l+Y))) = aR
	Z = 12
	aS = *(*int32)(unsafe.Add(a, uint32(n+Z)))
	*(*int32)(unsafe.Add(a, uint32(l+Z))) = aS
	C = 16
	aT = *(*int32)(unsafe.Add(a, uint32(n+C)))
	*(*int32)(unsafe.Add(a, uint32(l+C))) = aT
	aa = k + C
	if f<<2&1008 != aa {
		k = aa
		goto s
	}
	if W == 0 {
		goto l
	}
	ab = f & 252
r:
	ac = ab<<2 + 4
	D = c + ac
	ad = W
	E = e + ac
t:
	aU = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(E))) = aU
	ae = 4
	af = ad + -1
	if af != 0 {
		D = D + ae
		ad = af
		E = E + ae
		goto t
	}
l:
	*(*int32)(unsafe.Add(a, uint32(d+28))) = e
	aV = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	aW = *(*int32)(unsafe.Add(a, uint32(aV+16)))
	F = l0 + aW
	ag = 0
	*(*uint8)(unsafe.Add(a, uint32(F+3))) = uint8(ag)
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if ah == ag {
		goto a
	}
	ai = ah << 2
	if ai == 0 {
		goto a
	}
	base.MemoryFill(m, F+4, int32(0), ai)
	goto a
p:
	aX = *(*int32)(unsafe.Add(a, _consts[0]))
	aY = Fn1132(m, aX)
	a = m.M
	G = 0
	aZ = m.G0
	aj = 16
	H = aZ - aj
	m.G0 = H
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = G
	Fn4120(m, 16798553, G, G)
	a = m.M
	m.G0 = H + aj
	ak = 0
	*(*int32)(unsafe.Add(a, uint32(d+28))) = ak
	al = d + 24
	b = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(al))) = 20193444
	I = *(*int32)(unsafe.Add(a, uint32(b)))
	if I < ak {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = I + -1
	if I != 1 {
		goto d
	}
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(b+5))))
	am = int32(1) << (uint(a0) % 32)
	o = *(*int32)(unsafe.Add(a, uint32(b+16)))
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(b+6))))
	if a1 == 0 {
		goto u
	}
	if o < 1 {
		goto e
	}
	p = int32(int64(am)+int64(b)) + 24
	an = o
v:
	q = *(*int32)(unsafe.Add(a, uint32(p+-4)))
	if q == 0 {
		goto f
	}
	ao = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ao {
		goto f
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ap
	if ap != 0 {
		goto f
	}
	Fn2144(m, q)
	a = m.M
f:
	r = *(*int32)(unsafe.Add(a, uint32(p)))
	if r == 0 {
		goto g
	}
	aq = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aq {
		goto g
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ar
	if ar != 0 {
		goto g
	}
	Fn2144(m, r)
	a = m.M
g:
	as = an + -1
	if as != 0 {
		p = p + 8
		an = as
		goto v
	}
e:
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(b+4))))
	if a2 != 3 {
		goto h
	}
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(b+6))))
	if a3 != 1 {
		goto h
	}
	v = *(*int32)(unsafe.Add(a, _consts[11]))
	az = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[27])))
	if 79 < uint32(az) {
		goto h
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b))) = a4
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[27]))) = az + 1
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[28]))) = b
w:
	aA = 0
	*(*int32)(unsafe.Add(a, uint32(d+8))) = aA
	a5 = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	a6 = *(*int32)(unsafe.Add(a, uint32(a5+16)))
	g = l0 + a6
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(g+3))))
	if a7 == aA {
		goto a
	}
	aB = 0
	*(*uint8)(unsafe.Add(a, uint32(g+3))) = uint8(aB)
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if a8 == aB {
		goto a
	}
	w = g + 4
	aC = 0
x:
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	if x == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = 0
	aD = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aD {
		goto i
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aE
	if aE != 0 {
		goto i
	}
	Fn2144(m, x)
	a = m.M
i:
	aF = aC + 1
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if uint32(aF) < uint32(a9) {
		w = w + 4
		aC = aF
		goto x
	}
	goto o
d:
	goto w
u:
	if o < 1 {
		goto e
	}
	s = int32(int64(am)+int64(b)) + 28
	at = o
y:
	t = *(*int32)(unsafe.Add(a, uint32(s+-4)))
	if t == 0 {
		goto j
	}
	au = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < au {
		goto j
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = av
	if av != 0 {
		goto j
	}
	Fn2144(m, t)
	a = m.M
j:
	u = *(*int32)(unsafe.Add(a, uint32(s)))
	if u == 0 {
		goto k
	}
	aw = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aw {
		goto k
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ax
	if ax != 0 {
		goto k
	}
	Fn2144(m, u)
	a = m.M
k:
	ay = at + -1
	if ay != 0 {
		s = s + 12
		at = ay
		goto y
	}
	goto e
h:
	Fn2365(m, b)
	a = m.M
	goto d
}
func Fn2476(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, r, z, am, an, ao, ap, A, B, C, D, s, E, t, aq, F int32
	var f, ar, G, as, at, j, H, I, J, k, g, K, d, u, au, L int32
	var l, v, N, n, o, O, av, P, aw, Q, w, R, S, ax, ay, T int32
	var U, x, p, h, V, y, W, X, az, q, Y, c, Z, aA, aa, aB int32
	var ab, aC, ac, aD, ad, aE, ae, aF, af, aG, ag, aH, ah, aI, ai, aj int32
	var ak, al, aJ, b, e int32
	i = 0
	if l1 == l0 {
		e = i
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	if r == 0 {
		e = i
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	am = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if (z+r)*5 < am*3 {
		A = z
		goto d
	}
	an = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	ao = Fn2437(m, l0, (an+r)<<1)
	a = m.M
	if ao == 0 {
		goto h
	}
	return -1
b:
	return e
d:
	if A == 0 {
		goto i
	}
	B = 0
	C = l1 + 16
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	if D < B {
		e = B
		goto b
	}
	s = 4
	E = 0
	t = D
j:
	aq = *(*int32)(unsafe.Add(a, uint32(l1+20)))
	F = aq + s
	f = *(*int32)(unsafe.Add(a, uint32(F+-4)))
	if f == 0 {
		j = t
		goto c
	}
	if f == 20214372 {
		j = t
		goto c
	}
	ar = *(*int32)(unsafe.Add(a, uint32(F)))
	G = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < G {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = G + 1
k:
	as = Fn2436(m, l0, f, ar)
	a = m.M
	if as == 0 {
		goto l
	}
	return -1
h:
	ap = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	A = ap
	goto d
e:
	e = 0
	goto b
i:
	I = 20
	J = *(*int32)(unsafe.Add(a, uint32(l1+I)))
	k = *(*int32)(unsafe.Add(a, uint32(l0+I)))
	g = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	K = 16
	d = *(*int32)(unsafe.Add(a, uint32(l0+K)))
	u = *(*int32)(unsafe.Add(a, uint32(l1+K)))
	if d != u {
		goto f
	}
	au = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if au != g {
		goto f
	}
	L = 0
	if d < L {
		T = g
		U = g
		goto m
	}
	l = J
	v = d
	N = L
	n = k
n:
	o = *(*int32)(unsafe.Add(a, uint32(l)))
	if o == 0 {
		w = v
		goto o
	}
	O = 4
	av = *(*int32)(unsafe.Add(a, uint32(l+O)))
	*(*int32)(unsafe.Add(a, uint32(n+O))) = av
	P = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < P {
		Q = v
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = P + 1
	aw = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	Q = aw
p:
	*(*int32)(unsafe.Add(a, uint32(n))) = o
	w = Q
o:
	R = 8
	S = N + 1
	if S <= w {
		l = l + R
		v = w
		N = S
		n = n + R
		goto n
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	ay = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	T = ax
	U = ay
m:
	*(*int32)(unsafe.Add(a, uint32(l0+12))) = T
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = U
	goto e
c:
	H = E + 1
	if H <= j {
		s = s + 8
		E = H
		t = j
		goto j
	}
	goto e
l:
	at = *(*int32)(unsafe.Add(a, uint32(C)))
	j = at
	goto c
f:
	*(*int32)(unsafe.Add(a, uint32(l0+12))) = g
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = g
	if 2147483646 < uint32(u) {
		e = i
		goto b
	}
	x = u + 1
	p = J
q:
	h = *(*int32)(unsafe.Add(a, uint32(p)))
	if h == 0 {
		goto g
	}
	if h == 20214372 {
		goto g
	}
	V = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < V {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = V + 1
r:
	y = *(*int32)(unsafe.Add(a, uint32(p+4)))
	W = y & d
	X = k + W<<3
	az = *(*int32)(unsafe.Add(a, uint32(X)))
	if az == 0 {
		b = X
		goto a
	}
	q = W
	Y = y
s:
	if uint32(d) < uint32(q+9) {
		goto t
	}
	c = k + q<<3
	Z = c + 8
	aA = *(*int32)(unsafe.Add(a, uint32(Z)))
	if aA == 0 {
		b = Z
		goto a
	}
	aa = c + 16
	aB = *(*int32)(unsafe.Add(a, uint32(aa)))
	if aB == 0 {
		b = aa
		goto a
	}
	ab = c + 24
	aC = *(*int32)(unsafe.Add(a, uint32(ab)))
	if aC == 0 {
		b = ab
		goto a
	}
	ac = c + 32
	aD = *(*int32)(unsafe.Add(a, uint32(ac)))
	if aD == 0 {
		b = ac
		goto a
	}
	ad = c + 40
	aE = *(*int32)(unsafe.Add(a, uint32(ad)))
	if aE == 0 {
		b = ad
		goto a
	}
	ae = c + 48
	aF = *(*int32)(unsafe.Add(a, uint32(ae)))
	if aF == 0 {
		b = ae
		goto a
	}
	af = c + 56
	aG = *(*int32)(unsafe.Add(a, uint32(af)))
	if aG == 0 {
		b = af
		goto a
	}
	ag = c + 64
	aH = *(*int32)(unsafe.Add(a, uint32(ag)))
	if aH == 0 {
		b = ag
		goto a
	}
	ah = c + 72
	aI = *(*int32)(unsafe.Add(a, uint32(ah)))
	if aI == 0 {
		b = ah
		goto a
	}
t:
	ai = 5
	aj = int32(uint32(Y) >> (uint(ai) % 32))
	ak = (q*ai + aj + 1) & d
	al = k + ak<<3
	aJ = *(*int32)(unsafe.Add(a, uint32(al)))
	if aJ != 0 {
		q = ak
		Y = aj
		goto s
	}
	b = al
a:
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	*(*int32)(unsafe.Add(a, uint32(b+4))) = y
g:
	if 1 < x {
		x = x + -1
		p = p + 8
		goto q
	}
	e = i
	goto b
}
func Fn2741(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ak, b, al, am, y, an, ao, ap, aq, ar, as, z, e, A, at, B int32
	var au, av, aw, ax, p, q, C, D, r, E, ay, F, i, s, G, az int32
	var H, I, aA, aB, t, aC, aD, aE, aF, f, aG, aH, j, k, aI, aJ int32
	var J, K, u, g, L, N, l, O, P, n, aK, aL, v, Q, R, S int32
	var T, U, V, w, W, aM, X, aN, Y, d, Z, aO, aa, x, ab, ac int32
	var h, aP, o, ad, ae, af, ag, ah, ai, aj, aQ, aR, aS, c int32
	_, _, _, _, _, _ = ao, as, ax, aB, aF, aS
	ak = m.G0
	b = ak - 80
	m.G0 = b
	if l0 == 0 {
		goto k
	}
	al = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	am = *(*int32)(unsafe.Add(a, uint32(al+84)))
	if am < 0 {
		goto l
	}
k:
	y = 0
	an = *(*int32)(unsafe.Add(a, _consts[6]))
	ao = Fn4103(m, an, 17048112, y)
	a = m.M
	c = y
a:
	m.G0 = b + 80
	return c
l:
	if !(0 < l2) {
		ap = *(*int32)(unsafe.Add(a, uint32(l0+12)))
		*(*int32)(unsafe.Add(a, uint32(b))) = ap
		aq = 0
		ar = *(*int32)(unsafe.Add(a, _consts[12]))
		as = Fn4103(m, ar, 16806719, b)
		a = m.M
		c = aq
		goto a
	}
	z = 0
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = *(*int32)(unsafe.Add(a, uint32(e+4)))
	at = *(*int32)(unsafe.Add(a, uint32(A+84)))
	if !(at < z) {
		B = 12
		au = *(*int32)(unsafe.Add(a, uint32(A+B)))
		av = *(*int32)(unsafe.Add(a, uint32(l0+B)))
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = av
		*(*int32)(unsafe.Add(a, uint32(b)+20)) = au
		aw = *(*int32)(unsafe.Add(a, _consts[12]))
		ax = Fn4103(m, aw, 17027466, b+16)
		a = m.M
		c = z
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(e+172)))
	if p != 0 {
		goto m
	}
	q = e
n:
	if q == l0 {
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(q+128)))
	if C != 0 {
		q = C
		goto n
	}
	if l0 == 20217688 {
		goto b
	}
c:
	ah = 12
	ai = *(*int32)(unsafe.Add(a, uint32(e+ah)))
	aj = *(*int32)(unsafe.Add(a, uint32(l0+ah)))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aj
	aQ = 0
	aR = *(*int32)(unsafe.Add(a, _consts[12]))
	aS = Fn4103(m, aR, 16858860, b+64)
	a = m.M
	c = aQ
	goto a
b:
	if e == 0 {
		goto d
	}
	i = e
o:
	s = *(*int32)(unsafe.Add(a, uint32(i+156)))
	if s != 1178 {
		goto p
	}
	G = *(*int32)(unsafe.Add(a, uint32(i+128)))
	if G != 0 {
		i = G
		goto o
	}
d:
	f = l2 + -1
	if f != 0 {
		goto q
	}
	d = 20309452
e:
	if d != 0 {
		goto r
	}
	c = 0
	goto a
m:
	D = *(*int32)(unsafe.Add(a, uint32(p+8)))
	if D < 1 {
		goto c
	}
	r = p + 16
	E = D
s:
	ay = *(*int32)(unsafe.Add(a, uint32(r)))
	if ay == l0 {
		goto b
	}
	F = E + -1
	if F == 0 {
		goto c
	}
	r = r + 4
	E = F
	goto s
p:
	az = *(*int32)(unsafe.Add(a, uint32(l0+156)))
	if s == az {
		goto d
	}
	H = 0
	I = *(*int32)(unsafe.Add(a, _consts[12]))
	if s == 0 {
		aA = *(*int32)(unsafe.Add(a, uint32(e+12)))
		*(*int32)(unsafe.Add(a, uint32(b)+32)) = aA
		aB = Fn4103(m, I, 16845673, b+32)
		a = m.M
		c = H
		goto a
	}
	t = 12
	aC = *(*int32)(unsafe.Add(a, uint32(l0+t)))
	aD = *(*int32)(unsafe.Add(a, uint32(e+t)))
	aE = *(*int32)(unsafe.Add(a, uint32(i+t)))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aE
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aD
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aC
	aF = Fn4103(m, I, 17039999, b+48)
	a = m.M
	c = H
	goto a
r:
	if l3 != 0 {
		goto t
	}
	h = 0
u:
	aP = *(*int32)(unsafe.Add(a, uint32(l0+156)))
	o = m.T0[aP].(func(*base.Module, int32, int32, int32) int32)(m, e, d, h)
	a = m.M
	ad = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ad {
		goto f
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ae
	if ae != 0 {
		goto f
	}
	Fn2144(m, d)
	a = m.M
f:
	if h == 0 {
		c = o
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < af {
		c = o
		goto a
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ag
	if ag != 0 {
		c = o
		goto a
	}
	Fn2144(m, h)
	a = m.M
	c = o
	goto a
q:
	if -1 < f {
		goto v
	}
	Fn4147(m, 16960884, 40)
	a = m.M
g:
	Y = 0
w:
	d = Y
	goto e
h:
	L = 0
	N = f
	l = L
	O = L
x:
	P = 1
	n = *(*int32)(unsafe.Add(a, uint32(l1+4+l)))
	if O&P != 0 {
		v = P
		goto y
	}
	aK = *(*int32)(unsafe.Add(a, uint32(n+4)))
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(aK+85))))
	v = int32(uint32(aL&64) >> 6)
y:
	Q = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < Q {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = Q + 1
z:
	*(*int32)(unsafe.Add(a, uint32(g+l+16))) = n
	R = N + -1
	if R != 0 {
		N = R
		l = l + 4
		O = v
		goto x
	}
	if v == 0 {
		Y = g
		goto w
	}
	S = *(*int32)(unsafe.Add(a, _consts[11]))
	T = *(*int32)(unsafe.Add(a, uint32(S+3836)))
	U = T + 4
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	w = g + -8
	*(*int32)(unsafe.Add(a, uint32(V))) = w
	W = g + -4
	aM = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(W))) = V | aM&3
	X = S + 3824
	aN = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(X))) = aN + 1
	*(*int32)(unsafe.Add(a, uint32(w))) = T
	*(*int32)(unsafe.Add(a, uint32(U))) = w
	d = g
	goto e
i:
	*(*int32)(unsafe.Add(a, uint32(u+12))) = -1
	g = u
	goto h
v:
	if 20 < uint32(f) {
		goto A
	}
	aG = 0
	aH = *(*int32)(unsafe.Add(a, _consts[11]))
	j = aH + f<<3
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[29])))
	if k == aG {
		goto j
	}
	aI = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[29]))) = aI
	aJ = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[30]))) = aJ + -1
	Fn2197(m, k)
	a = m.M
	u = k
	goto i
B:
	K = Fn4137(m)
	a = m.M
	if K != 0 {
		g = K
		goto h
	}
	goto g
j:
	J = Fn4222(m, 20216096, f)
	a = m.M
	if J != 0 {
		u = J
		goto i
	}
	goto g
A:
	if 536870907 < uint32(f) {
		goto B
	}
	goto j
t:
	Z = 1
	aO = *(*int32)(unsafe.Add(a, uint32(l3+8)))
	aa = Fn1791(m, l3+16, Z, l1+l2<<2, Z, aO)
	a = m.M
	if aa != 0 {
		h = aa
		goto u
	}
	x = 0
	ab = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ab {
		c = x
		goto a
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ac
	if ac != 0 {
		c = x
		goto a
	}
	Fn2144(m, d)
	a = m.M
	c = x
	goto a
}
func Fn2758(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aa, i, B, ab, ac, q, C, D, ad, ae, E, af, F, G, H, ag int32
	var ah, I, ai, aj, ak, J, u, al, d, K, L, am, e, v, j, w int32
	var an, N, ao, ap, O, aq, P, k, f, Q, ar, g, x, l, y, as int32
	var R, at, au, S, av, T, U, r, h, V, n, aw, p, ax, W, o int32
	var ay, az, X, s, aA, aB, z, Y, aC, aD, t, aE, aF, b, c, Z int32
	var aG, aH, aI, aJ, aK, A int32
	_ = aK
	aa = m.G0
	i = aa - 16
	m.G0 = i
	if l3 == 0 {
		goto h
	}
	B = 160
	ab = *(*int32)(unsafe.Add(a, uint32(l1+B)))
	ac = *(*int32)(unsafe.Add(a, uint32(l0+B)))
	if ab == ac {
		goto i
	}
	b = 17046696
	c = l0
a:
	Z = 12
	aG = *(*int32)(unsafe.Add(a, uint32(c+Z)))
	aH = *(*int32)(unsafe.Add(a, uint32(l1+Z)))
	*(*int32)(unsafe.Add(a, uint32(i))) = l2
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = aH
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = aG
	aI = 0
	aJ = *(*int32)(unsafe.Add(a, _consts[12]))
	aK = Fn4103(m, aJ, b, i)
	a = m.M
	A = aI
d:
	m.G0 = i + 16
	return A
e:
	K = 0
	L = *(*int32)(unsafe.Add(a, uint32(l1+128)))
	if L == K {
		k = K
		f = l1
		goto b
	}
	am = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	v = L
	w = l1
	e = v
	j = w
j:
	an = *(*int32)(unsafe.Add(a, uint32(e+16)))
	if am != an {
		k = e
		f = j
		goto b
	}
	N = 20
	ao = *(*int32)(unsafe.Add(a, uint32(j+N)))
	ap = *(*int32)(unsafe.Add(a, uint32(e+N)))
	if ao != ap {
		k = e
		f = j
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(j+24)))
	if O == 1167 {
		goto k
	}
	aq = *(*int32)(unsafe.Add(a, uint32(e+24)))
	if O != aq {
		k = e
		f = j
		goto b
	}
k:
	P = *(*int32)(unsafe.Add(a, uint32(e+128)))
	if P != 0 {
		v = P
		w = e
		e = v
		j = w
		goto j
	}
	k = 0
	f = e
b:
	Q = *(*int32)(unsafe.Add(a, uint32(d+128)))
	if Q != 0 {
		goto l
	}
	U = d
m:
	r = 0
	h = U
c:
	V = 1
	if f == h {
		A = V
		goto d
	}
	n = 17046644
	if k != r {
		b = n
		c = d
		goto a
	}
	aw = *(*int32)(unsafe.Add(a, uint32(f+144)))
	p = *(*int32)(unsafe.Add(a, uint32(k+16)))
	if aw != p {
		o = p
		goto n
	}
	ax = *(*int32)(unsafe.Add(a, uint32(h+144)))
	if ax == p {
		goto o
	}
	W = p
p:
	o = W
n:
	ay = *(*int32)(unsafe.Add(a, uint32(f+104)))
	if ay != o {
		s = o
		goto q
	}
	az = *(*int32)(unsafe.Add(a, uint32(h+104)))
	if az == o {
		goto r
	}
	X = o
s:
	s = X
q:
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(f+85))))
	if aA&2 == 0 {
		b = n
		c = d
		goto a
	}
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(h+85))))
	if aB&2 == 0 {
		b = n
		c = d
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(f+436)))
	if z == 0 {
		t = s
		goto f
	}
	Y = *(*int32)(unsafe.Add(a, uint32(h+436)))
	if Y == 0 {
		t = s
		goto f
	}
	aC = Fn2162(m, z, Y, 2)
	a = m.M
	if aC != 1 {
		b = n
		c = d
		goto a
	}
	aD = *(*int32)(unsafe.Add(a, uint32(z+8)))
	t = aD<<2 + s
f:
	aE = *(*int32)(unsafe.Add(a, uint32(f+16)))
	if t != aE {
		b = n
		c = d
		goto a
	}
	aF = *(*int32)(unsafe.Add(a, uint32(h+16)))
	if t == aF {
		A = V
		goto d
	}
	b = n
	c = d
	goto a
g:
	al = *(*int32)(unsafe.Add(a, uint32(l0+104)))
	if al == J {
		d = u
		goto e
	}
	b = 17046644
	c = u
	goto a
i:
	G = 17046644
	H = 84
	ag = *(*int32)(unsafe.Add(a, uint32(l1+H)))
	ah = *(*int32)(unsafe.Add(a, uint32(l0+H)))
	if (ag^ah)&16412 == 0 {
		goto t
	}
	b = G
	c = l0
	goto a
h:
	q = *(*int32)(unsafe.Add(a, uint32(l0+128)))
	C = 17046644
	D = 84
	ad = *(*int32)(unsafe.Add(a, uint32(l0+D)))
	ae = *(*int32)(unsafe.Add(a, uint32(l1+D)))
	if (ad^-1)&ae&16412 != 0 {
		b = C
		c = q
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1+144)))
	if E == 0 {
		goto u
	}
	af = *(*int32)(unsafe.Add(a, uint32(l0+144)))
	if af != E {
		b = C
		c = q
		goto a
	}
u:
	F = *(*int32)(unsafe.Add(a, uint32(l1+104)))
	if F != 0 {
		J = F
		u = q
		goto g
	}
	d = q
	goto e
t:
	I = 144
	ai = *(*int32)(unsafe.Add(a, uint32(l0+I)))
	aj = *(*int32)(unsafe.Add(a, uint32(l1+I)))
	if ai != aj {
		b = G
		c = l0
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l1+104)))
	J = ak
	u = l0
	goto g
l:
	ar = *(*int32)(unsafe.Add(a, uint32(d+16)))
	x = Q
	y = d
	g = x
	l = y
v:
	as = *(*int32)(unsafe.Add(a, uint32(g+16)))
	if ar != as {
		r = g
		h = l
		goto c
	}
	R = 20
	at = *(*int32)(unsafe.Add(a, uint32(l+R)))
	au = *(*int32)(unsafe.Add(a, uint32(g+R)))
	if at != au {
		r = g
		h = l
		goto c
	}
	S = *(*int32)(unsafe.Add(a, uint32(l+24)))
	if S == 1167 {
		goto w
	}
	av = *(*int32)(unsafe.Add(a, uint32(g+24)))
	if S != av {
		r = g
		h = l
		goto c
	}
w:
	T = *(*int32)(unsafe.Add(a, uint32(g+128)))
	if T != 0 {
		x = T
		y = g
		g = x
		l = y
		goto v
	}
	U = g
	goto m
o:
	W = p + 4
	goto p
r:
	X = o + 4
	goto s
}
func Fn3112(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var e, t, aN, ad, K, u, aO, ae, v, w, aP, af, ag, aQ, ah, ai int32
	var L, aj, N, x, aR, ak, y, i, j, aS, O, P, al, am, an, aT int32
	var z, A, Q, R, aU, ao, ap, B, aV, aq, ar, S, as, T, C, aW int32
	var at, D, k, l, aX, U, V, au, av, aw, aY, E, F, W, X, aZ int32
	var G, ax, a0, ay, Y, az, a1, n, aA, aB, o, a2, p, aC, aD, q int32
	var a3, r, aE, aF, aG, s, a4, aH, f, c, d, a5, H, Z, a6, aI int32
	var aJ, aK, aa, ab, I, g, h, J, aL, a7, aM, ac, b int32
	e = -1
	switch l1 + e {
	default:
	case 1:
		goto m
	case 2:
		goto n
	case 3:
		goto o
	}
	if 255 < uint32(l3) {
		b = e
		goto a
	}
	if l4 < 1 {
		goto p
	}
	if 15 < l2 {
		goto q
	}
	if uint32(l0+l2) <= uint32(l0) {
		b = e
		goto a
	}
	t = 0
r:
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(l0+t))))
	if aN != l3&255 {
		goto s
	}
	return t
a:
	return b
q:
	az = 0
	if l0&3 == az {
		goto j
	}
	if l2 == 0 {
		goto j
	}
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if a1 != l3&255 {
		goto t
	}
	g = l0
	h = l2
c:
	J = g
	aL = h
u:
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	if a7 != l3&255 {
		goto v
	}
	ac = J
w:
	if ac == 0 {
		b = e
		goto a
	}
	return ac - l0
x:
	if l2 == 0 {
		goto k
	}
	G = l0
	ax = l2
y:
	a0 = *(*int32)(unsafe.Add(a, uint32(G)))
	if a0 != l3 {
		goto z
	}
	Y = G
A:
	if Y != 0 {
		goto B
	}
	return -1
n:
	base.Wasm_trap_unreachable()
	for {
	}
o:
	if l4 < 1 {
		goto C
	}
	if 15 < l2 {
		goto x
	}
	ao = -1
	ap = l0 + l2<<2
	if uint32(ap) <= uint32(l0) {
		b = ao
		goto a
	}
	B = 0
D:
	aV = *(*int32)(unsafe.Add(a, uint32(l0+B)))
	if aV != l3 {
		goto E
	}
	return B >> 2
m:
	if 65535 < uint32(l3) {
		b = e
		goto a
	}
	if l4 < 1 {
		goto F
	}
	aQ = Fn3113(m, l0, l2, l3&65535)
	a = m.M
	return aQ
p:
	if l2 < 16 {
		goto G
	}
	K = 0
	if l2 == K {
		v = K
		goto g
	}
	u = l2
H:
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(l0+-1+u))))
	if aO == l3&255 {
		goto I
	}
	ae = u + -1
	if ae == 0 {
		v = K
		goto g
	}
	u = ae
	goto H
s:
	ad = t + 1
	if l2 != ad {
		t = ad
		goto r
	}
	b = e
	goto a
G:
	if uint32(l0+l2) <= uint32(l0) {
		b = e
		goto a
	}
	w = l2 + -1
J:
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(l0+w))))
	if aP == l3&255 {
		goto K
	}
	af = -1
	ag = w + af
	if uint32(l0+ag+1) <= uint32(l0) {
		b = af
		goto a
	}
	w = ag
	goto J
L:
	if v == 0 {
		b = e
		goto a
	}
	return v - l0
g:
	goto L
I:
	v = l0 + u + -1
	goto g
K:
	return w
F:
	if l2 < 41 {
		A = l2
		goto d
	}
	ah = l3 & 255
	if ah == 0 {
		A = l2
		goto d
	}
	ai = l3 & 65535
	L = l2
M:
	aj = L << 1
	N = 0
	if aj == N {
		y = N
		goto h
	}
	x = aj
N:
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(l0+-1+x))))
	if aR == ah&255 {
		goto O
	}
	ak = x + -1
	if ak == 0 {
		y = N
		goto h
	}
	x = ak
	goto N
d:
	Q = A << 1
P:
	if uint32(l0+Q) <= uint32(l0) {
		b = e
		goto a
	}
	R = Q + -2
	aU = int32(*(*uint16)(unsafe.Add(a, uint32(R+l0))))
	if aU != l3&65535 {
		Q = R
		goto P
	}
	return R >> 1
Q:
	A = z
	goto d
R:
	if y == 0 {
		b = e
		goto a
	}
	i = y & -2
	j = (i - l0) >> 1
	aS = int32(*(*uint16)(unsafe.Add(a, uint32(i))))
	if aS != ai {
		goto S
	}
	return j
h:
	goto R
O:
	y = l0 + x + -1
	goto h
S:
	if L-j <= 40 {
		goto T
	}
	z = j
U:
	if 40 < z {
		L = z
		goto M
	}
	goto Q
T:
	if j < 41 {
		A = j
		goto d
	}
	O = i
	P = 0 - l0 + i
V:
	if uint32(O) <= uint32(i+-80) {
		goto W
	}
	al = -2
	am = P + al
	an = O + al
	aT = int32(*(*uint16)(unsafe.Add(a, uint32(an))))
	if aT != ai {
		O = an
		P = am
		goto V
	}
	return am >> 1
W:
	z = P >> 1
	goto U
C:
	if l2 < 41 {
		F = l2
		goto e
	}
	ar = l3 & 255
	if ar == 0 {
		F = l2
		goto e
	}
	S = l2
X:
	as = S << 2
	T = 0
	if as == T {
		D = T
		goto i
	}
	C = as
Y:
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(l0+-1+C))))
	if aW == ar&255 {
		goto Z
	}
	at = C + -1
	if at == 0 {
		D = T
		goto i
	}
	C = at
	goto Y
E:
	aq = B + 4
	if uint32(l0+aq) < uint32(ap) {
		B = aq
		goto D
	}
	b = ao
	goto a
e:
	W = F << 2
aa:
	if uint32(l0) < uint32(l0+W) {
		goto ab
	}
	return -1
ac:
	F = E
	goto e
ad:
	k = D & -4
	l = (k - l0) >> 2
	aX = *(*int32)(unsafe.Add(a, uint32(k)))
	if aX == l3 {
		b = l
		goto a
	}
	if S-l <= 40 {
		goto ae
	}
	E = l
af:
	if 40 < E {
		S = E
		goto X
	}
	goto ac
ag:
	if D != 0 {
		goto ad
	}
	return -1
i:
	goto ag
Z:
	D = l0 + C + -1
	goto i
ae:
	if l < 41 {
		F = l
		goto e
	}
	U = k
	V = 0 - l0 + k
ah:
	if uint32(U) <= uint32(k+-160) {
		goto ai
	}
	au = -4
	av = V + au
	aw = U + au
	aY = *(*int32)(unsafe.Add(a, uint32(aw)))
	if aY != l3 {
		U = aw
		V = av
		goto ah
	}
	return av >> 2
ai:
	E = V >> 2
	goto af
aj:
	return X >> 2
ab:
	X = W + -4
	aZ = *(*int32)(unsafe.Add(a, uint32(X+l0)))
	if aZ != l3 {
		W = X
		goto aa
	}
	goto aj
B:
	b = (Y - l0) >> 2
	goto a
k:
	Y = 0
	goto A
z:
	ay = ax + -1
	if ay != 0 {
		G = G + 4
		ax = ay
		goto y
	}
	goto k
f:
	ac = 0
	goto w
b:
	if f == 0 {
		goto f
	}
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if a5 == l3&255 {
		ab = c
		I = d
		goto l
	}
	if uint32(d) < 4 {
		ab = c
		I = d
		goto l
	}
	H = c
	Z = d
ak:
	a6 = *(*int32)(unsafe.Add(a, uint32(H)))
	aI = a6 ^ l3&255*16843009
	aJ = -2139062144
	if (16843008-aI|aI)&aJ != aJ {
		g = H
		h = Z
		goto c
	}
	aK = H + 4
	aa = Z + -4
	if 3 < uint32(aa) {
		H = aK
		Z = aa
		goto ak
	}
	ab = aK
	I = aa
l:
	if I == 0 {
		goto f
	}
	g = ab
	h = I
	goto c
j:
	f = base.B2i32(l2 != az)
	c = l0
	d = l2
	goto b
t:
	n = l2 + -1
	aA = 0
	aB = base.B2i32(n != aA)
	o = l0 + 1
	if o&3 == aA {
		f = aB
		c = o
		d = n
		goto b
	}
	if n == 0 {
		f = aB
		c = o
		d = n
		goto b
	}
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if a2 == l3&255 {
		g = o
		h = n
		goto c
	}
	p = l2 + -2
	aC = 0
	aD = base.B2i32(p != aC)
	q = l0 + 2
	if q&3 == aC {
		f = aD
		c = q
		d = p
		goto b
	}
	if p == 0 {
		f = aD
		c = q
		d = p
		goto b
	}
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if a3 == l3&255 {
		g = q
		h = p
		goto c
	}
	r = l2 + -3
	aE = 0
	aF = base.B2i32(r != aE)
	aG = 3
	s = l0 + aG
	if s&aG == aE {
		f = aF
		c = s
		d = r
		goto b
	}
	if r == 0 {
		f = aF
		c = s
		d = r
		goto b
	}
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if a4 == l3&255 {
		g = s
		h = r
		goto c
	}
	aH = l2 + -4
	f = base.B2i32(aH != 0)
	c = l0 + 4
	d = aH
	goto b
v:
	aM = aL + -1
	if aM != 0 {
		J = J + 1
		aL = aM
		goto u
	}
	goto f
	goto f
}
func Fn3114(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ae, G, c, af, ag, ah, ai, aj, h, H, I, z, f, J, ak, K int32
	var al, i, d, am, an, e, L, A, ao, ap, N, o, j, B, O, p int32
	var aq, k, P, q, ar, r, Q, C, l, R, s, as, S, T, at, au int32
	var b, D, av, aw, U, E, ax, n, t, u, V, W, v, ay, az, aA int32
	var aB, F, X, w, Y, Z, x, aC, aD, aE, y, aa, ab, aF, aG, ac int32
	var ad, aH, g int32
	_, _ = an, aB
	ae = m.G0
	G = 16
	c = ae - G
	m.G0 = c
	af = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(af+87))))
	if ag&G != 0 {
		goto m
	}
	ah = 0
	ai = *(*int32)(unsafe.Add(a, _consts[12]))
	aj = *(*int32)(unsafe.Add(a, _consts[0]))
	h = Fn3052(m, 16885718)
	a = m.M
	if h == ah {
		goto c
	}
	Fn4107(m, aj, ai, h)
	a = m.M
	H = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < H {
		goto c
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = I
	if I != 0 {
		goto c
	}
	Fn2144(m, h)
	a = m.M
c:
	z = 0
	if l1 == z {
		g = z
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = -1
	g = z
a:
	m.G0 = c + 16
	return g
m:
	f = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	J = 96
	if f&J != J {
		goto n
	}
	if l0 == -20 {
		goto f
	}
	y = f
g:
	if l1 == 0 {
		ac = y
		goto o
	}
	aa = 96
	if y&aa == aa {
		goto p
	}
	ab = 20
q:
	aF = *(*int32)(unsafe.Add(a, uint32(l0+ab)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = aF
	aG = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	ac = aG
o:
	ad = 96
	if ac&ad != ad {
		goto r
	}
	g = l0 + 20
	goto a
f:
	if f&32 == 0 {
		goto s
	}
	if f&64 != 0 {
		goto t
	}
	K = 28
u:
	i = l0 + K
v:
	d = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	switch int32(uint32(f)>>2)&7 + -1 {
	default:
	case 1:
		goto w
	case 2:
		goto x
	case 3:
		goto y
	}
	if d < 1073741824 {
		goto z
	}
	am = *(*int32)(unsafe.Add(a, _consts[0]))
	an = Fn1132(m, am)
	a = m.M
A:
	L = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = L
	b = L
b:
	if b == 0 {
		goto B
	}
	D = *(*int32)(unsafe.Add(a, uint32(b+256)))
	if D == 0 {
		U = b
		goto h
	}
	av = *(*int32)(unsafe.Add(a, uint32(b+264)))
	if av == 0 {
		goto C
	}
	aw = *(*int32)(unsafe.Add(a, uint32(D+20)))
	E = aw
D:
	ax = *(*int32)(unsafe.Add(a, uint32(c)+12))
	n = ax - E
	t = Fn2362(m, n+1)
	a = m.M
	if t != 0 {
		goto E
	}
	if b == 0 {
		goto i
	}
	u = *(*int32)(unsafe.Add(a, uint32(b+256)))
	if u == 0 {
		goto d
	}
	V = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < V {
		goto d
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = W
	if W != 0 {
		goto d
	}
	Fn2144(m, u)
	a = m.M
d:
	v = *(*int32)(unsafe.Add(a, _consts[11]))
	ay = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[21])))
	if ay != 0 {
		goto F
	}
	az = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(b))) = az
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[21]))) = 1
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[22]))) = b
G:
	aA = *(*int32)(unsafe.Add(a, _consts[0]))
	aB = Fn1132(m, aA)
	a = m.M
B:
	F = 0
	if l1 == F {
		g = F
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = -1
	g = F
	goto a
n:
	ak = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	if ak != 0 {
		y = f
		goto g
	}
	goto f
s:
	al = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	i = al
	goto v
t:
	K = 20
	goto u
y:
	au = Fn3096(m, l0, i, d, 1, 0, c+12)
	a = m.M
	b = au
	goto b
w:
	at = Fn3095(m, l0, i, d, 1, 0, c+12)
	a = m.M
	b = at
	goto b
x:
	base.Wasm_trap_unreachable()
	for {
	}
H:
	A = *(*int32)(unsafe.Add(a, uint32(e+256)))
	if A == 0 {
		N = e
		goto j
	}
	ao = *(*int32)(unsafe.Add(a, uint32(e+264)))
	if ao == 0 {
		goto I
	}
	ap = *(*int32)(unsafe.Add(a, uint32(A+20)))
	o = ap
J:
	if 1 <= d {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = o
	b = e
	goto b
z:
	e = Fn743(m, d<<1, 0)
	a = m.M
	if e != 0 {
		goto H
	}
	goto A
j:
	o = N
	goto J
I:
	N = A + 16
	goto j
K:
	if d == 1 {
		l = o
		R = 0
		goto k
	}
	j = o
	B = 0
L:
	O = i + B
	p = int32(*(*int8)(unsafe.Add(a, uint32(O))))
	if p < 0 {
		goto M
	}
	k = j + 1
	P = p
N:
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(P)
	q = int32(*(*int8)(unsafe.Add(a, uint32(O+1))))
	if -1 < q {
		goto O
	}
	ar = q & 191
	*(*uint8)(unsafe.Add(a, uint32(k+1))) = uint8(ar)
	r = k + 2
	Q = int32(uint32(q&192)>>6) | -64
P:
	*(*uint8)(unsafe.Add(a, uint32(k))) = uint8(Q)
	C = B + 2
	if d&2147483646 != C {
		j = r
		B = C
		goto L
	}
	if d&1 != 0 {
		l = r
		R = C
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = r
	b = e
	goto b
k:
	s = int32(*(*int8)(unsafe.Add(a, uint32(i+R))))
	if -1 < s {
		goto Q
	}
	as = s & 191
	*(*uint8)(unsafe.Add(a, uint32(l+1))) = uint8(as)
	S = int32(uint32(s&192)>>6) | -64
	T = l + 2
R:
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(S)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = T
	b = e
	goto b
M:
	aq = p & 191
	*(*uint8)(unsafe.Add(a, uint32(j+1))) = uint8(aq)
	k = j + 2
	P = int32(uint32(p&192)>>6) | -64
	goto N
O:
	r = k + 1
	Q = q
	goto P
Q:
	S = s
	T = l + 1
	goto R
E:
	if n == 0 {
		goto S
	}
	base.MemoryCopy(m, t, E, n)
S:
	X = 0
	*(*uint8)(unsafe.Add(a, uint32(t+n))) = uint8(X)
	*(*int32)(unsafe.Add(a, uint32(l0+24))) = t
	*(*int32)(unsafe.Add(a, uint32(l0+20))) = n
	if b == X {
		goto l
	}
	w = *(*int32)(unsafe.Add(a, uint32(b+256)))
	if w == 0 {
		goto e
	}
	Y = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < Y {
		goto e
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = Z
	if Z != 0 {
		goto e
	}
	Fn2144(m, w)
	a = m.M
e:
	x = *(*int32)(unsafe.Add(a, _consts[11]))
	aC = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[21])))
	if aC != 0 {
		goto T
	}
	aD = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aD
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[21]))) = 1
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[22]))) = b
U:
	aE = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	y = aE
	goto g
h:
	E = U
	goto D
C:
	U = D + 16
	goto h
i:
	goto G
F:
	Fn2365(m, b)
	a = m.M
	goto i
l:
	goto U
T:
	Fn2365(m, b)
	a = m.M
	goto l
p:
	ab = 8
	goto q
r:
	aH = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	g = aH
	goto a
}
func Fn3134(m *base.Module, l0 int32) int32 {
	a := m.M
	var I, J, K, L, N, h, v, w, i, O, k, x, y, P, j, z int32
	var Q, R, S, e, l, T, U, A, n, b, B, o, p, q, V, W int32
	var X, c, f, Y, Z, r, aa, ab, ac, ad, ae, af, C, ag, ah, ai int32
	var aj, ak, al, am, an, ao, s, ap, D, aq, ar, as, at, au, av, E int32
	var aw, ax, g, ay, az, aA, aB, aC, aD, F, aE, aF, aG, aH, aI, d int32
	var G, H, t, aJ, aK, u, aL int32
	_, _, _ = ae, al, aw
	I = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(I+87))))
	if J&16 != 0 {
		goto e
	}
	K = 0
	L = *(*int32)(unsafe.Add(a, _consts[12]))
	N = *(*int32)(unsafe.Add(a, _consts[0]))
	h = Fn3052(m, 16885718)
	a = m.M
	if h == K {
		goto b
	}
	Fn4107(m, N, L, h)
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < v {
		goto b
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = w
	if w != 0 {
		goto b
	}
	Fn2144(m, h)
	a = m.M
b:
	return 0
e:
	i = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if i == 0 {
		O = *(*int32)(unsafe.Add(a, _consts[31]))
		return O
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	x = int32(uint32(k)>>2) & 7
	if k&32 == 0 {
		goto f
	}
	if k&64 != 0 {
		goto g
	}
	y = 28
h:
	j = l0 + y
i:
	z = x<<1 + 2
	Q = base.I32_div_u_s(int32(2147483647), z)
	if i <= Q {
		goto j
	}
	R = *(*int32)(unsafe.Add(a, _consts[0]))
	S = Fn1132(m, R)
	a = m.M
	return S
f:
	P = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	j = P
	goto i
g:
	y = 20
	goto h
j:
	e = Fn743(m, z*i, 0)
	a = m.M
	if e == 0 {
		return 0
	}
	l = *(*int32)(unsafe.Add(a, uint32(e+256)))
	if l == 0 {
		A = e
		goto c
	}
	T = *(*int32)(unsafe.Add(a, uint32(e+264)))
	if T == 0 {
		goto k
	}
	U = *(*int32)(unsafe.Add(a, uint32(l+20)))
	n = U
l:
	if i < 1 {
		H = n
		goto m
	}
	b = n
	B = i
	o = j
	p = j
	q = j
n:
	switch x + -1 {
	case 0:
		goto o
	case 1:
		goto p
	default:
	}
	X = *(*int32)(unsafe.Add(a, uint32(p)))
	c = X
q:
	if 255 < uint32(c) {
		goto r
	}
	f = c
s:
	if 94 < uint32(f+-32) {
		goto t
	}
	if f == 92 {
		goto u
	}
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(f)
	d = b + 1
a:
	G = B + -1
	if G != 0 {
		b = d
		B = G
		o = o + 1
		p = p + 4
		q = q + 2
		goto n
	}
	H = d
m:
	t = *(*int32)(unsafe.Add(a, uint32(e+256)))
	if t == 0 {
		u = e
		goto d
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(e+264)))
	if aJ == 0 {
		goto v
	}
	aK = *(*int32)(unsafe.Add(a, uint32(t+20)))
	u = aK
d:
	aL = Fn744(m, e, H-u)
	a = m.M
	return aL
c:
	n = A
	goto l
k:
	A = l + 16
	goto c
r:
	aj = 92
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(aj)
	if 65535 < uint32(c) {
		goto w
	}
	ak = 117
	*(*uint8)(unsafe.Add(a, uint32(b+1))) = uint8(ak)
	al = 0
	am = *(*int32)(unsafe.Add(a, _consts[32]))
	an = int32(*(*uint8)(unsafe.Add(a, uint32(am+int32(uint32(c)>>12)))))
	*(*uint8)(unsafe.Add(a, uint32(b+2))) = uint8(an)
	ao = *(*int32)(unsafe.Add(a, _consts[32]))
	s = 15
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(ao+int32(uint32(c)>>8)&s))))
	*(*uint8)(unsafe.Add(a, uint32(b+3))) = uint8(ap)
	D = 4
	aq = *(*int32)(unsafe.Add(a, _consts[32]))
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(aq+int32(uint32(c)>>(uint(D)%32))&s))))
	*(*uint8)(unsafe.Add(a, uint32(b+D))) = uint8(ar)
	as = *(*int32)(unsafe.Add(a, _consts[32]))
	at = int32(*(*uint8)(unsafe.Add(a, uint32(as+c&s))))
	*(*uint8)(unsafe.Add(a, uint32(b+5))) = uint8(at)
	d = b + 6
	goto a
p:
	W = int32(*(*uint16)(unsafe.Add(a, uint32(q))))
	c = W
	goto q
o:
	V = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	f = V
	goto s
t:
	Z = 92
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(Z)
	r = b + 2
	switch f + -9 {
	case 0:
		goto x
	case 1:
		goto y
	default:
	case 4:
		goto z
	}
	ad = 120
	*(*uint8)(unsafe.Add(a, uint32(b+1))) = uint8(ad)
	ae = 0
	af = *(*int32)(unsafe.Add(a, _consts[32]))
	C = 4
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(af+int32(uint32(f)>>(uint(C)%32))))))
	*(*uint8)(unsafe.Add(a, uint32(b+2))) = uint8(ag)
	ah = *(*int32)(unsafe.Add(a, _consts[32]))
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(ah+f&15))))
	*(*uint8)(unsafe.Add(a, uint32(b+3))) = uint8(ai)
	d = b + C
	goto a
u:
	Y = 23644
	*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(Y)
	d = b + 2
	goto a
z:
	ac = 114
	*(*uint8)(unsafe.Add(a, uint32(b+1))) = uint8(ac)
	d = r
	goto a
y:
	ab = 110
	*(*uint8)(unsafe.Add(a, uint32(b+1))) = uint8(ab)
	d = r
	goto a
x:
	aa = 116
	*(*uint8)(unsafe.Add(a, uint32(b+1))) = uint8(aa)
	d = r
	goto a
w:
	au = 48
	*(*uint8)(unsafe.Add(a, uint32(b+3))) = uint8(au)
	av = 12373
	*(*uint16)(unsafe.Add(a, uint32(b+1))) = uint16(av)
	E = 4
	aw = 0
	ax = *(*int32)(unsafe.Add(a, _consts[32]))
	g = 15
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(ax+int32(uint32(c)>>20)&g))))
	*(*uint8)(unsafe.Add(a, uint32(b+E))) = uint8(ay)
	az = *(*int32)(unsafe.Add(a, _consts[32]))
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(az+int32(uint32(c)>>16)&g))))
	*(*uint8)(unsafe.Add(a, uint32(b+5))) = uint8(aA)
	aB = *(*int32)(unsafe.Add(a, _consts[32]))
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(aB+int32(uint32(c)>>12)&g))))
	*(*uint8)(unsafe.Add(a, uint32(b+6))) = uint8(aC)
	aD = *(*int32)(unsafe.Add(a, _consts[32]))
	F = 8
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(aD+int32(uint32(c)>>(uint(F)%32))&g))))
	*(*uint8)(unsafe.Add(a, uint32(b+7))) = uint8(aE)
	aF = *(*int32)(unsafe.Add(a, _consts[32]))
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(aF+int32(uint32(c)>>(uint(E)%32))&g))))
	*(*uint8)(unsafe.Add(a, uint32(b+F))) = uint8(aG)
	aH = *(*int32)(unsafe.Add(a, _consts[32]))
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(aH+c&g))))
	*(*uint8)(unsafe.Add(a, uint32(b+9))) = uint8(aI)
	d = b + 10
	goto a
v:
	u = t + 16
	goto d
}
func Fn3138(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var j, H, aj, d, I, k, l, J, ak, n, K, L, o, p, N, O int32
	var P, q, Q, R, S, r, al, am, s, T, an, t, ao, ap, u, h int32
	var v, aq, ar, w, U, as, x, at, au, y, z, V, A, av, aw, B int32
	var W, ax, C, ay, az, D, X, Y, Z, E, F, b, G, aA, aB, aa int32
	var aC, c, aD, aE, aF, aG, aH, aI, f, aJ, aK, aL, aM, aN, aO, aP int32
	var aQ, ab, aR, e, aS, aT, aU, aV, aW, aX, aY, i, g, aZ, a0, ac int32
	var ad, a1, ae, a2, a3, af, ag, ah, ai, a4, a5 int32
	_, _, _ = aF, aT, aZ
	j = *(*int32)(unsafe.Add(a, uint32(l2+16)))
	if j&32 == 0 {
		goto k
	}
	if j&64 != 0 {
		goto l
	}
	H = 28
m:
	d = l2 + H
n:
	if l4 <= l3 {
		goto o
	}
	I = int32(uint32(j)>>2) & 7
	switch I + -1 {
	case 0:
		goto p
	case 1:
		goto q
	default:
	}
	o = 0
	p = d + l3<<2
	N = l4 - l3
r:
	O = *(*int32)(unsafe.Add(a, uint32(p)))
	if uint32(O) < 65536 {
		goto s
	}
	P = 10
t:
	if uint32(O) < 256 {
		goto u
	}
	q = P
v:
	if q^2147483647 < o {
		goto a
	}
	Q = q + o
	R = N + -1
	if R != 0 {
		o = Q
		p = p + 4
		N = R
		goto r
	}
	S = Q
w:
	r = *(*int32)(unsafe.Add(a, uint32(l0+256)))
	if r == 0 {
		s = l0
		goto b
	}
	al = *(*int32)(unsafe.Add(a, uint32(l0+264)))
	if al == 0 {
		goto x
	}
	am = *(*int32)(unsafe.Add(a, uint32(r+20)))
	s = am
b:
	T = 0
	an = Fn746(m, l0, S)
	a = m.M
	if an < T {
		h = T
		goto y
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0+256)))
	if t == 0 {
		u = l0
		goto c
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l0+264)))
	if ao == 0 {
		goto z
	}
	ap = *(*int32)(unsafe.Add(a, uint32(t+20)))
	u = ap
c:
	h = u + (l1 - s)
y:
	if h == 0 {
		ai = h
		goto A
	}
	Y = h
B:
	Z = l4 - l3
	E = d + l3<<1
	F = d + l3<<2
	b = Y
	G = d + l3
C:
	switch I + -1 {
	case 0:
		goto D
	case 1:
		goto E
	default:
	}
	c = *(*int32)(unsafe.Add(a, uint32(F)))
	aD = 92
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(aD)
	if uint32(c) < 65536 {
		e = c
		goto d
	}
	aE = 85
	*(*uint8)(unsafe.Add(a, uint32(b+1))) = uint8(aE)
	aF = 0
	aG = *(*int32)(unsafe.Add(a, _consts[32]))
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(aG+int32(uint32(c)>>28)))))
	*(*uint8)(unsafe.Add(a, uint32(b+2))) = uint8(aH)
	aI = *(*int32)(unsafe.Add(a, _consts[32]))
	f = 15
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(aI+int32(uint32(c)>>24)&f))))
	*(*uint8)(unsafe.Add(a, uint32(b+3))) = uint8(aJ)
	aK = *(*int32)(unsafe.Add(a, _consts[32]))
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(aK+int32(uint32(c)>>20)&f))))
	*(*uint8)(unsafe.Add(a, uint32(b+4))) = uint8(aL)
	aM = *(*int32)(unsafe.Add(a, _consts[32]))
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(aM+int32(uint32(c)>>16)&f))))
	*(*uint8)(unsafe.Add(a, uint32(b+5))) = uint8(aN)
	aO = *(*int32)(unsafe.Add(a, _consts[32]))
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(aO+int32(uint32(c)>>12)&f))))
	*(*uint8)(unsafe.Add(a, uint32(b+6))) = uint8(aP)
	aQ = *(*int32)(unsafe.Add(a, _consts[32]))
	ab = 8
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(aQ+int32(uint32(c)>>(uint(ab)%32))&f))))
	*(*uint8)(unsafe.Add(a, uint32(b+7))) = uint8(aR)
	i = c
	g = b + ab
e:
	aZ = 0
	a0 = *(*int32)(unsafe.Add(a, _consts[32]))
	ac = 4
	ad = 15
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(a0+int32(uint32(i)>>(uint(ac)%32))&ad))))
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(a1)
	ae = 1
	a2 = *(*int32)(unsafe.Add(a, _consts[32]))
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(a2+i&ad))))
	*(*uint8)(unsafe.Add(a, uint32(g+ae))) = uint8(a3)
	af = 2
	ag = g + af
	ah = Z + -1
	if ah != 0 {
		Z = ah
		E = E + af
		F = F + ac
		b = ag
		G = G + ae
		goto C
	}
	ai = ag
A:
	return ai
k:
	aj = *(*int32)(unsafe.Add(a, uint32(l2+28)))
	d = aj
	goto n
l:
	H = 20
	goto m
a:
	a4 = 0
	a5 = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4116(m, a5, 16902128)
	a = m.M
	return a4
o:
	V = 0
	A = *(*int32)(unsafe.Add(a, uint32(l0+256)))
	if A == V {
		B = l0
		goto f
	}
	av = *(*int32)(unsafe.Add(a, uint32(l0+264)))
	if av == 0 {
		goto F
	}
	aw = *(*int32)(unsafe.Add(a, uint32(A+20)))
	B = aw
f:
	W = 0
	ax = Fn746(m, l0, V)
	a = m.M
	if ax < W {
		X = W
		goto G
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0+256)))
	if C == 0 {
		D = l0
		goto g
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l0+264)))
	if ay == 0 {
		goto H
	}
	az = *(*int32)(unsafe.Add(a, uint32(C+20)))
	D = az
g:
	X = D + (l1 - B)
G:
	return X
p:
	if uint32(l3-l4) < 3758096385 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0+256)))
	if v == 0 {
		w = l0
		goto h
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l0+264)))
	if aq == 0 {
		goto I
	}
	ar = *(*int32)(unsafe.Add(a, uint32(v+20)))
	w = ar
h:
	U = 0
	as = Fn746(m, l0, (l4-l3)<<2)
	a = m.M
	if as < U {
		z = U
		goto J
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0+256)))
	if x == 0 {
		y = l0
		goto i
	}
	at = *(*int32)(unsafe.Add(a, uint32(l0+264)))
	if at == 0 {
		goto K
	}
	au = *(*int32)(unsafe.Add(a, uint32(x+20)))
	y = au
i:
	z = y + (l1 - w)
J:
	if z != 0 {
		Y = z
		goto B
	}
	return 0
q:
	k = 0
	l = d + l3<<1
	J = l4 - l3
L:
	ak = int32(*(*uint16)(unsafe.Add(a, uint32(l))))
	if uint32(ak) < 256 {
		goto M
	}
	n = 6
N:
	if n^2147483647 < k {
		goto a
	}
	K = n + k
	L = J + -1
	if L != 0 {
		k = K
		l = l + 2
		J = L
		goto L
	}
	S = K
	goto w
M:
	n = 4
	goto N
s:
	P = 6
	goto t
u:
	q = 4
	goto v
x:
	s = r + 16
	goto b
z:
	u = t + 16
	goto c
I:
	w = v + 16
	goto h
K:
	y = x + 16
	goto i
F:
	B = A + 16
	goto f
H:
	D = C + 16
	goto g
d:
	if uint32(e) < 256 {
		goto O
	}
	aS = 117
	*(*uint8)(unsafe.Add(a, uint32(b+1))) = uint8(aS)
	aT = 0
	aU = *(*int32)(unsafe.Add(a, _consts[32]))
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(aU+int32(uint32(e)>>12)))))
	*(*uint8)(unsafe.Add(a, uint32(b+2))) = uint8(aV)
	aW = *(*int32)(unsafe.Add(a, _consts[32]))
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(aW+int32(uint32(e)>>8)&15))))
	*(*uint8)(unsafe.Add(a, uint32(b+3))) = uint8(aX)
	i = e
	g = b + 4
	goto e
j:
	aC = 92
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(aC)
	e = aa
	goto d
E:
	aB = int32(*(*uint16)(unsafe.Add(a, uint32(E))))
	aa = aB
	goto j
D:
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	aa = aA
	goto j
O:
	aY = 120
	*(*uint8)(unsafe.Add(a, uint32(b+1))) = uint8(aY)
	i = e
	g = b + 2
	goto e
}
func Fn3157(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.M
	var r, s, n, t, u, h, o, j, v, c, l, w, x, y, i, z int32
	var A, B, a, e, C, aj, f, D, ak, k, al, am, an, p, E, F int32
	var G, ao, H, g, ap, aq, I, J, K, L, N, O, P, Q, R, S int32
	var ar, as, T, U, V, W, X, Y, Z, aa, ab, ac, ad, ae, af, ag int32
	var ah, ai, d, q int32
	_ = ao
	r = -1
	s = 16
	n = *(*int32)(unsafe.Add(b, uint32(l0+s)))
	t = 2
	u = 7
	h = int32(uint32(n)>>(uint(t)%32)) & u
	o = *(*int32)(unsafe.Add(b, uint32(l1+s)))
	j = int32(uint32(o)>>(uint(t)%32)) & u
	if uint32(h) < uint32(j) {
		q = r
		goto b
	}
	v = 8
	c = *(*int32)(unsafe.Add(b, uint32(l1+v)))
	l = *(*int32)(unsafe.Add(b, uint32(l0+v)))
	if l < l3 {
		i = l
		goto c
	}
	if l3 <= -1 {
		goto i
	}
	i = l3
c:
	z = l + l2
	A = 0
	if A < z {
		goto j
	}
	B = A
k:
	if l2 < 0 {
		goto l
	}
	a = l2
m:
	e = i - a
	if e < c {
		q = r
		goto b
	}
	if n&32 == 0 {
		goto n
	}
	if n&64 != 0 {
		goto o
	}
	C = 28
p:
	f = l0 + C
q:
	if o&32 == 0 {
		goto r
	}
	if o&64 != 0 {
		goto s
	}
	D = 28
t:
	k = l1 + D
u:
	if c != 1 {
		goto v
	}
	switch j + -1 {
	case 0:
		goto w
	case 1:
		goto x
	default:
	}
	an = *(*int32)(unsafe.Add(b, uint32(k)))
	p = an
d:
	E = -1
	F = Fn3112(m, f+a*h, h, e, p, l4)
	b = m.M
	if F == E {
		goto y
	}
	G = F + a
z:
	return G
b:
	return q
i:
	w = l + l3
	x = 0
	if x < w {
		goto A
	}
	y = x
B:
	i = y
	goto c
A:
	y = w
	goto B
j:
	B = z
	goto k
l:
	a = B
	goto m
n:
	aj = *(*int32)(unsafe.Add(b, uint32(l0+28)))
	f = aj
	goto q
o:
	C = 20
	goto p
r:
	ak = *(*int32)(unsafe.Add(b, uint32(l1+28)))
	k = ak
	goto u
s:
	D = 20
	goto t
v:
	ao = base.B2i32(j == h)
	if j == h {
		g = k
		goto e
	}
	H = Fn3152(m, j, k, c, h)
	b = m.M
	if H != 0 {
		g = H
		goto e
	}
	return -2
x:
	am = int32(*(*uint16)(unsafe.Add(b, uint32(k))))
	p = am
	goto d
w:
	al = int32(*(*uint8)(unsafe.Add(b, uint32(k))))
	p = al
	goto d
y:
	G = E
	goto z
e:
	if l4 < 1 {
		goto C
	}
	switch h + -1 {
	default:
	case 1:
		goto D
	case 2:
		goto f
	case 3:
		goto E
	}
	ap = int32(*(*uint8)(unsafe.Add(b, uint32(l0+16))))
	if ap&64 == 0 {
		goto g
	}
	aq = int32(*(*uint8)(unsafe.Add(b, uint32(l1+16))))
	if aq&64 == 0 {
		goto g
	}
	if c != 0 {
		goto F
	}
	d = a
a:
	if j == h {
		goto G
	}
	Fn2365(m, g)
	b = m.M
G:
	q = d
	goto b
F:
	ag = 0
	ah = Fn3158(m, f+a, e, g, c, 1)
	b = m.M
	if ah < ag {
		goto H
	}
	ai = a
I:
	d = ai + ah
	goto a
f:
	base.Wasm_trap_unreachable()
	for {
	}
C:
	switch h + -1 {
	default:
	case 1:
		goto J
	case 2:
		goto f
	case 3:
		goto K
	}
	ar = int32(*(*uint8)(unsafe.Add(b, uint32(l0+16))))
	if ar&64 == 0 {
		goto h
	}
	as = int32(*(*uint8)(unsafe.Add(b, uint32(l1+16))))
	if as&64 == 0 {
		goto h
	}
	if c == 0 {
		d = i
		goto a
	}
	T = 0
	U = Fn3158(m, f+a, e, g, c, 2)
	b = m.M
	if U < T {
		goto L
	}
	V = a
M:
	d = V + U
	goto a
E:
	if c != 0 {
		goto N
	}
	d = a
	goto a
D:
	if c != 0 {
		goto O
	}
	d = a
	goto a
g:
	if c == 0 {
		d = a
		goto a
	}
	I = 0
	J = Fn3155(m, f+a, e, g, c, -1, 1)
	b = m.M
	if J < I {
		goto P
	}
	K = a
Q:
	d = K + J
	goto a
P:
	K = I
	goto Q
O:
	L = 0
	N = 1
	O = Fn3153(m, f+a<<(uint(N)%32), e, g, c, -1, N)
	b = m.M
	if O < L {
		goto R
	}
	P = a
S:
	d = P + O
	goto a
R:
	P = L
	goto S
N:
	Q = 0
	R = Fn3154(m, f+a<<2, e, g, c, -1, 1)
	b = m.M
	if R < Q {
		goto T
	}
	S = a
U:
	d = S + R
	goto a
T:
	S = Q
	goto U
K:
	if c == 0 {
		d = i
		goto a
	}
	ac = 0
	ad = 2
	ae = Fn3154(m, f+a<<(uint(ad)%32), e, g, c, -1, ad)
	b = m.M
	if ae < ac {
		goto V
	}
	af = a
W:
	d = af + ae
	goto a
J:
	if c == 0 {
		d = i
		goto a
	}
	Z = 0
	aa = Fn3153(m, f+a<<1, e, g, c, -1, 2)
	b = m.M
	if aa < Z {
		goto X
	}
	ab = a
Y:
	d = ab + aa
	goto a
h:
	if c == 0 {
		d = i
		goto a
	}
	W = 0
	X = Fn3155(m, f+a, e, g, c, -1, 2)
	b = m.M
	if X < W {
		goto Z
	}
	Y = a
aa:
	d = Y + X
	goto a
L:
	V = T
	goto M
Z:
	Y = W
	goto aa
X:
	ab = Z
	goto Y
V:
	af = ac
	goto W
H:
	ai = ag
	goto I
}
func Fn3570(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var w, x, X, c, i, y, Y, r, z, Z, aa, ab, ac, ad, v, ae int32
	var af, A, ag, ah, s, ai, d, aj, j, ak, al, B, C, D, g, E int32
	var am, an, F, G, ao, k, ap, aq, H, I, b, ar, l, as, at, J int32
	var K, au, n, av, aw, L, N, ax, o, ay, az, O, P, aA, p, aB int32
	var aC, Q, R, e, f, S, T, q, U, h, t, V, W, u int32
	_, _ = ac, ag
	if l1 == 0 {
		return 20198636
	}
	w = 16879720
	x = 0
	X = m.G0
	c = X - 112
	m.G0 = c
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	y = *(*int32)(unsafe.Add(a, uint32(i+788)))
	if uint32(y) <= uint32(c) {
		v = x
		goto f
	}
	if uint32(c) < uint32(y+-16384) {
		v = x
		goto f
	}
	Y = *(*int32)(unsafe.Add(a, uint32(i+792)))
	if uint32(c) < uint32(Y) {
		goto n
	}
	r = i + 44
	z = *(*int32)(unsafe.Add(a, uint32(r)))
	if z != 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = 1
	Z = *(*int32)(unsafe.Add(a, uint32(i+784)))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = w
	aa = base.I32_div_s(Z-c, int32(1024))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aa
	ab = *(*int32)(unsafe.Add(a, _consts[33]))
	ac = Fn4108(m, i, ab, 16857192, c+16)
	a = m.M
	ad = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = ad + -1
o:
	v = base.B2i32(z == 0)
f:
	m.G0 = c + 112
	if v != 0 {
		return 0
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l1)))
	if ah != 1 {
		b = 0
		goto d
	}
	s = 0
	ai = *(*int32)(unsafe.Add(a, uint32(l0+156)))
	d = Fn2626(m, ai, s, s)
	a = m.M
	if d == s {
		U = s
		goto g
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	j = Fn3540(m, l0, aj)
	a = m.M
	if j == 0 {
		q = d
		goto b
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l0+952)))
	al = Fn2171(m, d, ak, j)
	a = m.M
	if al == -1 {
		e = d
		f = j
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < B {
		goto h
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = C
	if C != 0 {
		goto h
	}
	Fn2144(m, j)
	a = m.M
h:
	D = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if D != 0 {
		goto p
	}
	g = 20198636
q:
	E = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < E {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = E + 1
r:
	am = *(*int32)(unsafe.Add(a, uint32(l0+852)))
	an = Fn2171(m, d, am, g)
	a = m.M
	if an == -1 {
		e = d
		f = g
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < F {
		goto i
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = G
	if G != 0 {
		goto i
	}
	Fn2144(m, g)
	a = m.M
i:
	ao = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	k = Fn3539(m, l0, ao, 1590)
	a = m.M
	if k == 0 {
		q = d
		goto b
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l0+636)))
	aq = Fn2171(m, d, ap, k)
	a = m.M
	if aq == -1 {
		e = d
		f = k
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < H {
		b = d
		goto d
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = I
	if I != 0 {
		b = d
		goto d
	}
	Fn2144(m, k)
	a = m.M
	b = d
d:
	ar = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	l = Fn1648(m, ar)
	a = m.M
	if l == 0 {
		q = b
		goto b
	}
	as = *(*int32)(unsafe.Add(a, uint32(l0+828)))
	at = Fn2171(m, b, as, l)
	a = m.M
	if at < 0 {
		e = b
		f = l
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < J {
		goto j
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = K
	if K != 0 {
		goto j
	}
	Fn2144(m, l)
	a = m.M
j:
	au = *(*int32)(unsafe.Add(a, uint32(l1+20)))
	n = Fn1648(m, au)
	a = m.M
	if n == 0 {
		q = b
		goto b
	}
	av = *(*int32)(unsafe.Add(a, uint32(l0+664)))
	aw = Fn2171(m, b, av, n)
	a = m.M
	if aw < 0 {
		e = b
		f = n
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < L {
		goto k
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = N
	if N != 0 {
		goto k
	}
	Fn2144(m, n)
	a = m.M
k:
	ax = *(*int32)(unsafe.Add(a, uint32(l1+24)))
	o = Fn1648(m, ax)
	a = m.M
	if o == 0 {
		q = b
		goto b
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l0+712)))
	az = Fn2171(m, b, ay, o)
	a = m.M
	if az < 0 {
		e = b
		f = o
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < O {
		goto l
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = P
	if P != 0 {
		goto l
	}
	Fn2144(m, o)
	a = m.M
l:
	aA = *(*int32)(unsafe.Add(a, uint32(l1+28)))
	p = Fn1648(m, aA)
	a = m.M
	if p == 0 {
		q = b
		goto b
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l0+708)))
	aC = Fn2171(m, b, aB, p)
	a = m.M
	if aC < 0 {
		e = b
		f = p
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < Q {
		goto m
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = R
	if R != 0 {
		goto m
	}
	Fn2144(m, p)
	a = m.M
m:
	u = b
e:
	return u
n:
	ae = *(*int32)(unsafe.Add(a, uint32(i+784)))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = w
	af = base.I32_div_s(ae-c, int32(1024))
	*(*int32)(unsafe.Add(a, uint32(c))) = af
	A = c + 32
	ag = Fn12657(m, A, 80, 16857148, c)
	a = m.M
	Fn4734(m, 16893317, A)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	t = 0
	if h == t {
		u = t
		goto e
	}
	V = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < V {
		u = t
		goto e
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = W
	if W != 0 {
		u = t
		goto e
	}
	Fn2144(m, h)
	a = m.M
	return 0
g:
	h = U
	goto c
b:
	U = q
	goto g
a:
	S = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < S {
		h = e
		goto c
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = T
	if T != 0 {
		h = e
		goto c
	}
	Fn2144(m, f)
	a = m.M
	h = e
	goto c
p:
	g = D
	goto q
}
func Fn3905(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b6, b, b7, b8, aI, b9, s, ca, V, cb, u, aJ, cc, aK, h, aL int32
	var W, cd, ce, aM, cf, aN, aO, v, X, cg, Y, ch, w, aP, ci, aQ int32
	var i, aR, Z, cj, ck, aS, cl, aT, aU, x, aa, cm, ab, cn, y, aV int32
	var co, aW, j, aX, ac, cp, cq, aY, cr, aZ, a0, z, ad, cs, A, ct int32
	var e, a1, B, a2, cu, a3, cv, ae, a4, a5, af, a6, cw, cx, a7, cy int32
	var ag, cz, C, a8, cA, a9, k, ba, ah, cB, cC, bb, cD, bc, bd, D int32
	var ai, cE, aj, cF, E, be, cG, bf, l, bg, ak, cH, cI, bh, cJ, bi int32
	var bj, F, al, cK, am, cL, G, bk, cM, bl, n, bm, an, cN, cO, bn int32
	var cP, bo, bp, H, ao, cQ, ap, cR, I, bq, cS, br, o, bs, aq, cT int32
	var cU, bt, cV, bu, bv, J, ar, cW, as, cX, K, bw, cY, bx, p, by int32
	var at, cZ, c0, bz, c1, bA, bB, L, au, c2, av, c3, N, bC, c4, bD int32
	var q, bE, aw, c5, c6, bF, c7, bG, bH, O, ax, c8, c9, bI, da, t int32
	var db, ay, dc, P, az, bJ, dd, r, bK, aA, de, df, bL, dg, bM, bN int32
	var Q, aB, dh, R, di, f, bO, S, bP, dj, bQ, dk, aC, bR, bS, aD int32
	var bT, dl, dm, bU, dn, aE, do, d, dp, dq, dr, bV, ds, dt, bW, du int32
	var bX, aF, dv, T, dw, g, bY, U, bZ, dx, b0, dy, aG, b1, b2, aH int32
	var b3, dz, dA, b4, b5, c int32
	var dB, dC, dD, dE, dF, dG, dH, dI, dJ, dK, dL, dM, dN, dO, dP, dQ int64
	var dR, dS, dT, dU, dV, dW, dX, dY, dZ, d0, d1, d2, d3, d4, d5, d6 int64
	var d7, d8, d9, ea, eb, ec, ed, ee, ef, eg, eh, ei, ej, ek, el, em int64
	var en, eo, ep, eq, er, es, et, eu, ev, ew int64
	_, _, _, _ = ch, cn, dc, dn
	b6 = m.G0
	b = b6 - 176
	m.G0 = b
	b7 = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	b8 = *(*int32)(unsafe.Add(a, uint32(b7+28)))
	aI = b8 + 20
	b9 = *(*int32)(unsafe.Add(a, uint32(aI)))
	s = b9 + 1
	*(*int32)(unsafe.Add(a, uint32(aI))) = s
	if s == -1 {
		c = -1
	} else {
		ca = *(*int32)(unsafe.Add(a, uint32(l0+48)))
		V = *(*int32)(unsafe.Add(a, uint32(ca+28)))
		cb = 0
		dB = *(*int64)(unsafe.Add(a, _consts[34]))
		*(*int64)(unsafe.Add(a, uint32(b)+168)) = dB
		dC = *(*int64)(unsafe.Add(a, _consts[35]))
		*(*int64)(unsafe.Add(a, uint32(b)+160)) = dC
		u = -1
		aJ = b + 160
		cc = m.G0
		aK = 16
		h = cc - aK
		m.G0 = h
		*(*int64)(unsafe.Add(a, uint32(h)+8)) = 429496729644
		aL = V + 8
		dD = *(*int64)(unsafe.Add(a, uint32(aL)))
		*(*int64)(unsafe.Add(a, uint32(h))) = dD
		W = V + aK
		cd = *(*int32)(unsafe.Add(a, uint32(W)))
		ce = Fn3828(m, h, cd+1)
		a = m.M
		if ce == u {
			X = u
		} else {
			aM = *(*int32)(unsafe.Add(a, uint32(h)))
			*(*int32)(unsafe.Add(a, uint32(aL))) = aM
			cf = *(*int32)(unsafe.Add(a, uint32(h)+4))
			*(*int32)(unsafe.Add(a, uint32(V+12))) = cf
			aN = *(*int32)(unsafe.Add(a, uint32(W)))
			aO = aN + 1
			*(*int32)(unsafe.Add(a, uint32(W))) = aO
			if aO == 0 {
				X = u
			} else {
				v = aM + aN*44
				*(*int32)(unsafe.Add(a, uint32(v))) = 37
				*(*int32)(unsafe.Add(a, uint32(v+4))) = cb
				dE = *(*int64)(unsafe.Add(a, uint32(aJ)))
				*(*int64)(unsafe.Add(a, uint32(v+8))) = dE
				dF = *(*int64)(unsafe.Add(a, uint32(aJ)+8))
				*(*int64)(unsafe.Add(a, uint32(v+16))) = dF
				X = 0
			}
		}
		m.G0 = h + 16
		if X == -1 {
			c = u
		} else {
			cg = *(*int32)(unsafe.Add(a, uint32(l0+48)))
			Y = *(*int32)(unsafe.Add(a, uint32(cg+28)))
			ch = 0
			dG = *(*int64)(unsafe.Add(a, _consts[34]))
			*(*int64)(unsafe.Add(a, uint32(b)+152)) = dG
			dH = *(*int64)(unsafe.Add(a, _consts[35]))
			*(*int64)(unsafe.Add(a, uint32(b)+144)) = dH
			w = -1
			aP = b + 144
			ci = m.G0
			aQ = 16
			i = ci - aQ
			m.G0 = i
			*(*int64)(unsafe.Add(a, uint32(i)+8)) = 429496729644
			aR = Y + 8
			dI = *(*int64)(unsafe.Add(a, uint32(aR)))
			*(*int64)(unsafe.Add(a, uint32(i))) = dI
			Z = Y + aQ
			cj = *(*int32)(unsafe.Add(a, uint32(Z)))
			ck = Fn3828(m, i, cj+1)
			a = m.M
			if ck == w {
				aa = w
			} else {
				aS = *(*int32)(unsafe.Add(a, uint32(i)))
				*(*int32)(unsafe.Add(a, uint32(aR))) = aS
				cl = *(*int32)(unsafe.Add(a, uint32(i)+4))
				*(*int32)(unsafe.Add(a, uint32(Y+12))) = cl
				aT = *(*int32)(unsafe.Add(a, uint32(Z)))
				aU = aT + 1
				*(*int32)(unsafe.Add(a, uint32(Z))) = aU
				if aU == 0 {
					aa = w
				} else {
					x = aS + aT*44
					*(*int32)(unsafe.Add(a, uint32(x))) = 102
					*(*int32)(unsafe.Add(a, uint32(x+4))) = s
					dJ = *(*int64)(unsafe.Add(a, uint32(aP)))
					*(*int64)(unsafe.Add(a, uint32(x+8))) = dJ
					dK = *(*int64)(unsafe.Add(a, uint32(aP)+8))
					*(*int64)(unsafe.Add(a, uint32(x+16))) = dK
					aa = 0
				}
			}
			m.G0 = i + 16
			if aa == -1 {
				c = w
			} else {
				cm = *(*int32)(unsafe.Add(a, uint32(l0+48)))
				ab = *(*int32)(unsafe.Add(a, uint32(cm+28)))
				cn = 0
				dL = *(*int64)(unsafe.Add(a, _consts[34]))
				*(*int64)(unsafe.Add(a, uint32(b)+136)) = dL
				dM = *(*int64)(unsafe.Add(a, _consts[35]))
				*(*int64)(unsafe.Add(a, uint32(b)+128)) = dM
				y = -1
				aV = b + 128
				co = m.G0
				aW = 16
				j = co - aW
				m.G0 = j
				*(*int64)(unsafe.Add(a, uint32(j)+8)) = 429496729644
				aX = ab + 8
				dN = *(*int64)(unsafe.Add(a, uint32(aX)))
				*(*int64)(unsafe.Add(a, uint32(j))) = dN
				ac = ab + aW
				cp = *(*int32)(unsafe.Add(a, uint32(ac)))
				cq = Fn3828(m, j, cp+1)
				a = m.M
				if cq == y {
					ad = y
				} else {
					aY = *(*int32)(unsafe.Add(a, uint32(j)))
					*(*int32)(unsafe.Add(a, uint32(aX))) = aY
					cr = *(*int32)(unsafe.Add(a, uint32(j)+4))
					*(*int32)(unsafe.Add(a, uint32(ab+12))) = cr
					aZ = *(*int32)(unsafe.Add(a, uint32(ac)))
					a0 = aZ + 1
					*(*int32)(unsafe.Add(a, uint32(ac))) = a0
					if a0 == 0 {
						ad = y
					} else {
						z = aY + aZ*44
						*(*int32)(unsafe.Add(a, uint32(z))) = 104
						*(*int32)(unsafe.Add(a, uint32(z+4))) = 2
						dO = *(*int64)(unsafe.Add(a, uint32(aV)))
						*(*int64)(unsafe.Add(a, uint32(z+8))) = dO
						dP = *(*int64)(unsafe.Add(a, uint32(aV)+8))
						*(*int64)(unsafe.Add(a, uint32(z+16))) = dP
						ad = 0
					}
				}
				m.G0 = j + 16
				if ad == -1 {
					c = y
				} else {
					cs = *(*int32)(unsafe.Add(a, uint32(l0+48)))
					A = *(*int32)(unsafe.Add(a, uint32(cs+28)))
					ct = m.G0
					e = ct - 16
					m.G0 = e
					a1 = A + 28
					B = *(*int32)(unsafe.Add(a, uint32(a1)))
					*(*int64)(unsafe.Add(a, uint32(e)+8)) = 42949672964
					*(*int32)(unsafe.Add(a, uint32(e)+4)) = B
					a2 = A + 24
					cu = *(*int32)(unsafe.Add(a, uint32(a2)))
					*(*int32)(unsafe.Add(a, uint32(e))) = cu
					a3 = -1
					cv = Fn3828(m, e, s)
					a = m.M
					if cv == a3 {
						a7 = a3
					} else {
						ae = *(*int32)(unsafe.Add(a, uint32(e)))
						*(*int32)(unsafe.Add(a, uint32(a2))) = ae
						a4 = *(*int32)(unsafe.Add(a, uint32(e)+4))
						*(*int32)(unsafe.Add(a, uint32(a1))) = a4
						if a4 <= B {
						} else {
							a5 = B
							af = ae + B<<2
							for {
								*(*int32)(unsafe.Add(a, uint32(af))) = -111
								a6 = a5 + 1
								cw = *(*int32)(unsafe.Add(a, uint32(A+28)))
								if a6 < cw {
									a5 = a6
									af = af + 4
									continue
								}
								break
								break
							}
						}
						cx = *(*int32)(unsafe.Add(a, uint32(A+16)))
						*(*int32)(unsafe.Add(a, uint32(ae+s<<2))) = cx
						a7 = 0
					}
					m.G0 = e + 16
					if a7 == -1 {
						c = -1
					} else {
						cy = *(*int32)(unsafe.Add(a, uint32(l0+48)))
						ag = *(*int32)(unsafe.Add(a, uint32(cy+28)))
						cz = 0
						dQ = *(*int64)(unsafe.Add(a, _consts[34]))
						*(*int64)(unsafe.Add(a, uint32(b)+120)) = dQ
						dR = *(*int64)(unsafe.Add(a, _consts[35]))
						*(*int64)(unsafe.Add(a, uint32(b)+112)) = dR
						C = -1
						a8 = b + 112
						cA = m.G0
						a9 = 16
						k = cA - a9
						m.G0 = k
						*(*int64)(unsafe.Add(a, uint32(k)+8)) = 429496729644
						ba = ag + 8
						dS = *(*int64)(unsafe.Add(a, uint32(ba)))
						*(*int64)(unsafe.Add(a, uint32(k))) = dS
						ah = ag + a9
						cB = *(*int32)(unsafe.Add(a, uint32(ah)))
						cC = Fn3828(m, k, cB+1)
						a = m.M
						if cC == C {
							ai = C
						} else {
							bb = *(*int32)(unsafe.Add(a, uint32(k)))
							*(*int32)(unsafe.Add(a, uint32(ba))) = bb
							cD = *(*int32)(unsafe.Add(a, uint32(k)+4))
							*(*int32)(unsafe.Add(a, uint32(ag+12))) = cD
							bc = *(*int32)(unsafe.Add(a, uint32(ah)))
							bd = bc + 1
							*(*int32)(unsafe.Add(a, uint32(ah))) = bd
							if bd == 0 {
								ai = C
							} else {
								D = bb + bc*44
								*(*int32)(unsafe.Add(a, uint32(D))) = 29
								*(*int32)(unsafe.Add(a, uint32(D+4))) = cz
								dT = *(*int64)(unsafe.Add(a, uint32(a8)))
								*(*int64)(unsafe.Add(a, uint32(D+8))) = dT
								dU = *(*int64)(unsafe.Add(a, uint32(a8)+8))
								*(*int64)(unsafe.Add(a, uint32(D+16))) = dU
								ai = 0
							}
						}
						m.G0 = k + 16
						if ai == -1 {
							c = C
						} else {
							cE = *(*int32)(unsafe.Add(a, uint32(l0+48)))
							aj = *(*int32)(unsafe.Add(a, uint32(cE+28)))
							cF = 0
							dV = *(*int64)(unsafe.Add(a, _consts[34]))
							*(*int64)(unsafe.Add(a, uint32(b)+104)) = dV
							dW = *(*int64)(unsafe.Add(a, _consts[35]))
							*(*int64)(unsafe.Add(a, uint32(b)+96)) = dW
							E = -1
							be = b + 96
							cG = m.G0
							bf = 16
							l = cG - bf
							m.G0 = l
							*(*int64)(unsafe.Add(a, uint32(l)+8)) = 429496729644
							bg = aj + 8
							dX = *(*int64)(unsafe.Add(a, uint32(bg)))
							*(*int64)(unsafe.Add(a, uint32(l))) = dX
							ak = aj + bf
							cH = *(*int32)(unsafe.Add(a, uint32(ak)))
							cI = Fn3828(m, l, cH+1)
							a = m.M
							if cI == E {
								al = E
							} else {
								bh = *(*int32)(unsafe.Add(a, uint32(l)))
								*(*int32)(unsafe.Add(a, uint32(bg))) = bh
								cJ = *(*int32)(unsafe.Add(a, uint32(l)+4))
								*(*int32)(unsafe.Add(a, uint32(aj+12))) = cJ
								bi = *(*int32)(unsafe.Add(a, uint32(ak)))
								bj = bi + 1
								*(*int32)(unsafe.Add(a, uint32(ak))) = bj
								if bj == 0 {
									al = E
								} else {
									F = bh + bi*44
									*(*int32)(unsafe.Add(a, uint32(F))) = 262
									*(*int32)(unsafe.Add(a, uint32(F+4))) = cF
									dY = *(*int64)(unsafe.Add(a, uint32(be)))
									*(*int64)(unsafe.Add(a, uint32(F+8))) = dY
									dZ = *(*int64)(unsafe.Add(a, uint32(be)+8))
									*(*int64)(unsafe.Add(a, uint32(F+16))) = dZ
									al = 0
								}
							}
							m.G0 = l + 16
							if al == -1 {
								c = E
							} else {
								cK = *(*int32)(unsafe.Add(a, uint32(l0+48)))
								am = *(*int32)(unsafe.Add(a, uint32(cK+28)))
								cL = 0
								d0 = *(*int64)(unsafe.Add(a, _consts[34]))
								*(*int64)(unsafe.Add(a, uint32(b)+88)) = d0
								d1 = *(*int64)(unsafe.Add(a, _consts[35]))
								*(*int64)(unsafe.Add(a, uint32(b)+80)) = d1
								G = -1
								bk = b + 80
								cM = m.G0
								bl = 16
								n = cM - bl
								m.G0 = n
								*(*int64)(unsafe.Add(a, uint32(n)+8)) = 429496729644
								bm = am + 8
								d2 = *(*int64)(unsafe.Add(a, uint32(bm)))
								*(*int64)(unsafe.Add(a, uint32(n))) = d2
								an = am + bl
								cN = *(*int32)(unsafe.Add(a, uint32(an)))
								cO = Fn3828(m, n, cN+1)
								a = m.M
								if cO == G {
									ao = G
								} else {
									bn = *(*int32)(unsafe.Add(a, uint32(n)))
									*(*int32)(unsafe.Add(a, uint32(bm))) = bn
									cP = *(*int32)(unsafe.Add(a, uint32(n)+4))
									*(*int32)(unsafe.Add(a, uint32(am+12))) = cP
									bo = *(*int32)(unsafe.Add(a, uint32(an)))
									bp = bo + 1
									*(*int32)(unsafe.Add(a, uint32(an))) = bp
									if bp == 0 {
										ao = G
									} else {
										H = bn + bo*44
										*(*int32)(unsafe.Add(a, uint32(H))) = 27
										*(*int32)(unsafe.Add(a, uint32(H+4))) = cL
										d3 = *(*int64)(unsafe.Add(a, uint32(bk)))
										*(*int64)(unsafe.Add(a, uint32(H+8))) = d3
										d4 = *(*int64)(unsafe.Add(a, uint32(bk)+8))
										*(*int64)(unsafe.Add(a, uint32(H+16))) = d4
										ao = 0
									}
								}
								m.G0 = n + 16
								if ao == -1 {
									c = G
								} else {
									cQ = *(*int32)(unsafe.Add(a, uint32(l0+48)))
									ap = *(*int32)(unsafe.Add(a, uint32(cQ+28)))
									cR = 0
									d5 = *(*int64)(unsafe.Add(a, _consts[34]))
									*(*int64)(unsafe.Add(a, uint32(b)+72)) = d5
									d6 = *(*int64)(unsafe.Add(a, _consts[35]))
									*(*int64)(unsafe.Add(a, uint32(b)+64)) = d6
									I = -1
									bq = b + 64
									cS = m.G0
									br = 16
									o = cS - br
									m.G0 = o
									*(*int64)(unsafe.Add(a, uint32(o)+8)) = 429496729644
									bs = ap + 8
									d7 = *(*int64)(unsafe.Add(a, uint32(bs)))
									*(*int64)(unsafe.Add(a, uint32(o))) = d7
									aq = ap + br
									cT = *(*int32)(unsafe.Add(a, uint32(aq)))
									cU = Fn3828(m, o, cT+1)
									a = m.M
									if cU == I {
										ar = I
									} else {
										bt = *(*int32)(unsafe.Add(a, uint32(o)))
										*(*int32)(unsafe.Add(a, uint32(bs))) = bt
										cV = *(*int32)(unsafe.Add(a, uint32(o)+4))
										*(*int32)(unsafe.Add(a, uint32(ap+12))) = cV
										bu = *(*int32)(unsafe.Add(a, uint32(aq)))
										bv = bu + 1
										*(*int32)(unsafe.Add(a, uint32(aq))) = bv
										if bv == 0 {
											ar = I
										} else {
											J = bt + bu*44
											*(*int32)(unsafe.Add(a, uint32(J))) = 29
											*(*int32)(unsafe.Add(a, uint32(J+4))) = cR
											d8 = *(*int64)(unsafe.Add(a, uint32(bq)))
											*(*int64)(unsafe.Add(a, uint32(J+8))) = d8
											d9 = *(*int64)(unsafe.Add(a, uint32(bq)+8))
											*(*int64)(unsafe.Add(a, uint32(J+16))) = d9
											ar = 0
										}
									}
									m.G0 = o + 16
									if ar == -1 {
										c = I
									} else {
										cW = *(*int32)(unsafe.Add(a, uint32(l0+48)))
										as = *(*int32)(unsafe.Add(a, uint32(cW+28)))
										cX = 0
										ea = *(*int64)(unsafe.Add(a, _consts[34]))
										*(*int64)(unsafe.Add(a, uint32(b)+56)) = ea
										eb = *(*int64)(unsafe.Add(a, _consts[35]))
										*(*int64)(unsafe.Add(a, uint32(b)+48)) = eb
										K = -1
										bw = b + 48
										cY = m.G0
										bx = 16
										p = cY - bx
										m.G0 = p
										*(*int64)(unsafe.Add(a, uint32(p)+8)) = 429496729644
										by = as + 8
										ec = *(*int64)(unsafe.Add(a, uint32(by)))
										*(*int64)(unsafe.Add(a, uint32(p))) = ec
										at = as + bx
										cZ = *(*int32)(unsafe.Add(a, uint32(at)))
										c0 = Fn3828(m, p, cZ+1)
										a = m.M
										if c0 == K {
											au = K
										} else {
											bz = *(*int32)(unsafe.Add(a, uint32(p)))
											*(*int32)(unsafe.Add(a, uint32(by))) = bz
											c1 = *(*int32)(unsafe.Add(a, uint32(p)+4))
											*(*int32)(unsafe.Add(a, uint32(as+12))) = c1
											bA = *(*int32)(unsafe.Add(a, uint32(at)))
											bB = bA + 1
											*(*int32)(unsafe.Add(a, uint32(at))) = bB
											if bB == 0 {
												au = K
											} else {
												L = bz + bA*44
												*(*int32)(unsafe.Add(a, uint32(L))) = 29
												*(*int32)(unsafe.Add(a, uint32(L+4))) = cX
												ed = *(*int64)(unsafe.Add(a, uint32(bw)))
												*(*int64)(unsafe.Add(a, uint32(L+8))) = ed
												ee = *(*int64)(unsafe.Add(a, uint32(bw)+8))
												*(*int64)(unsafe.Add(a, uint32(L+16))) = ee
												au = 0
											}
										}
										m.G0 = p + 16
										if au == -1 {
											c = K
										} else {
											c2 = *(*int32)(unsafe.Add(a, uint32(l0+48)))
											av = *(*int32)(unsafe.Add(a, uint32(c2+28)))
											c3 = 0
											ef = *(*int64)(unsafe.Add(a, _consts[34]))
											*(*int64)(unsafe.Add(a, uint32(b)+40)) = ef
											eg = *(*int64)(unsafe.Add(a, _consts[35]))
											*(*int64)(unsafe.Add(a, uint32(b)+32)) = eg
											N = -1
											bC = b + 32
											c4 = m.G0
											bD = 16
											q = c4 - bD
											m.G0 = q
											*(*int64)(unsafe.Add(a, uint32(q)+8)) = 429496729644
											bE = av + 8
											eh = *(*int64)(unsafe.Add(a, uint32(bE)))
											*(*int64)(unsafe.Add(a, uint32(q))) = eh
											aw = av + bD
											c5 = *(*int32)(unsafe.Add(a, uint32(aw)))
											c6 = Fn3828(m, q, c5+1)
											a = m.M
											if c6 == N {
												ax = N
											} else {
												bF = *(*int32)(unsafe.Add(a, uint32(q)))
												*(*int32)(unsafe.Add(a, uint32(bE))) = bF
												c7 = *(*int32)(unsafe.Add(a, uint32(q)+4))
												*(*int32)(unsafe.Add(a, uint32(av+12))) = c7
												bG = *(*int32)(unsafe.Add(a, uint32(aw)))
												bH = bG + 1
												*(*int32)(unsafe.Add(a, uint32(aw))) = bH
												if bH == 0 {
													ax = N
												} else {
													O = bF + bG*44
													*(*int32)(unsafe.Add(a, uint32(O))) = 29
													*(*int32)(unsafe.Add(a, uint32(O+4))) = c3
													ei = *(*int64)(unsafe.Add(a, uint32(bC)))
													*(*int64)(unsafe.Add(a, uint32(O+8))) = ei
													ej = *(*int64)(unsafe.Add(a, uint32(bC)+8))
													*(*int64)(unsafe.Add(a, uint32(O+16))) = ej
													ax = 0
												}
											}
											m.G0 = q + 16
											if ax == -1 {
												c = N
											} else {
												c8 = *(*int32)(unsafe.Add(a, uint32(l0+48)))
												c9 = *(*int32)(unsafe.Add(a, uint32(c8+28)))
												bI = c9 + 20
												da = *(*int32)(unsafe.Add(a, uint32(bI)))
												t = da + 1
												*(*int32)(unsafe.Add(a, uint32(bI))) = t
												if t == -1 {
													c = -1
												} else {
													db = *(*int32)(unsafe.Add(a, uint32(l0+48)))
													ay = *(*int32)(unsafe.Add(a, uint32(db+28)))
													dc = 0
													ek = *(*int64)(unsafe.Add(a, _consts[34]))
													*(*int64)(unsafe.Add(a, uint32(b)+24)) = ek
													el = *(*int64)(unsafe.Add(a, _consts[35]))
													*(*int64)(unsafe.Add(a, uint32(b)+16)) = el
													P = -1
													az = 16
													bJ = b + az
													dd = m.G0
													r = dd - az
													m.G0 = r
													*(*int64)(unsafe.Add(a, uint32(r)+8)) = 429496729644
													bK = ay + 8
													em = *(*int64)(unsafe.Add(a, uint32(bK)))
													*(*int64)(unsafe.Add(a, uint32(r))) = em
													aA = ay + az
													de = *(*int32)(unsafe.Add(a, uint32(aA)))
													df = Fn3828(m, r, de+1)
													a = m.M
													if df == P {
														aB = P
													} else {
														bL = *(*int32)(unsafe.Add(a, uint32(r)))
														*(*int32)(unsafe.Add(a, uint32(bK))) = bL
														dg = *(*int32)(unsafe.Add(a, uint32(r)+4))
														*(*int32)(unsafe.Add(a, uint32(ay+12))) = dg
														bM = *(*int32)(unsafe.Add(a, uint32(aA)))
														bN = bM + 1
														*(*int32)(unsafe.Add(a, uint32(aA))) = bN
														if bN == 0 {
															aB = P
														} else {
															Q = bL + bM*44
															*(*int32)(unsafe.Add(a, uint32(Q))) = 260
															*(*int32)(unsafe.Add(a, uint32(Q+4))) = t
															en = *(*int64)(unsafe.Add(a, uint32(bJ)))
															*(*int64)(unsafe.Add(a, uint32(Q+8))) = en
															eo = *(*int64)(unsafe.Add(a, uint32(bJ)+8))
															*(*int64)(unsafe.Add(a, uint32(Q+16))) = eo
															aB = 0
														}
													}
													m.G0 = r + 16
													if aB == -1 {
														c = P
													} else {
														dh = *(*int32)(unsafe.Add(a, uint32(l0+48)))
														R = *(*int32)(unsafe.Add(a, uint32(dh+28)))
														di = m.G0
														f = di - 16
														m.G0 = f
														bO = R + 28
														S = *(*int32)(unsafe.Add(a, uint32(bO)))
														*(*int64)(unsafe.Add(a, uint32(f)+8)) = 42949672964
														*(*int32)(unsafe.Add(a, uint32(f)+4)) = S
														bP = R + 24
														dj = *(*int32)(unsafe.Add(a, uint32(bP)))
														*(*int32)(unsafe.Add(a, uint32(f))) = dj
														bQ = -1
														dk = Fn3828(m, f, l1)
														a = m.M
														if dk == bQ {
															bU = bQ
														} else {
															aC = *(*int32)(unsafe.Add(a, uint32(f)))
															*(*int32)(unsafe.Add(a, uint32(bP))) = aC
															bR = *(*int32)(unsafe.Add(a, uint32(f)+4))
															*(*int32)(unsafe.Add(a, uint32(bO))) = bR
															if bR <= S {
															} else {
																bS = S
																aD = aC + S<<2
																for {
																	*(*int32)(unsafe.Add(a, uint32(aD))) = -111
																	bT = bS + 1
																	dl = *(*int32)(unsafe.Add(a, uint32(R+28)))
																	if bT < dl {
																		bS = bT
																		aD = aD + 4
																		continue
																	}
																	break
																	break
																}
															}
															dm = *(*int32)(unsafe.Add(a, uint32(R+16)))
															*(*int32)(unsafe.Add(a, uint32(aC+l1<<2))) = dm
															bU = 0
														}
														m.G0 = f + 16
														if bU == -1 {
															c = -1
														} else {
															dn = 0
															ep = *(*int64)(unsafe.Add(a, _consts[34]))
															*(*int64)(unsafe.Add(a, uint32(b)+8)) = ep
															eq = *(*int64)(unsafe.Add(a, _consts[35]))
															*(*int64)(unsafe.Add(a, uint32(b))) = eq
															aE = -1
															do = m.G0
															d = do - 48
															m.G0 = d
															dp = Fn3941(m, l0)
															a = m.M
															er = *(*int64)(unsafe.Add(a, uint32(b)+8))
															*(*int64)(unsafe.Add(a, uint32(d)+40)) = er
															es = *(*int64)(unsafe.Add(a, uint32(b)))
															*(*int64)(unsafe.Add(a, uint32(d)+32)) = es
															dq = Fn4542(m, dp, 57, 3, d+32)
															a = m.M
															if dq == aE {
																aF = aE
															} else {
																dr = Fn3941(m, l0)
																a = m.M
																et = *(*int64)(unsafe.Add(a, uint32(b)+8))
																*(*int64)(unsafe.Add(a, uint32(d)+24)) = et
																eu = *(*int64)(unsafe.Add(a, uint32(b)))
																*(*int64)(unsafe.Add(a, uint32(d)+16)) = eu
																bV = -1
																ds = Fn4542(m, dr, 27, 0, d+16)
																a = m.M
																if ds == bV {
																	aF = bV
																} else {
																	dt = Fn3941(m, l0)
																	a = m.M
																	ev = *(*int64)(unsafe.Add(a, uint32(b)+8))
																	*(*int64)(unsafe.Add(a, uint32(d)+8)) = ev
																	ew = *(*int64)(unsafe.Add(a, uint32(b)))
																	*(*int64)(unsafe.Add(a, uint32(d))) = ew
																	bW = -1
																	du = Fn4542(m, dt, 104, 1, d)
																	a = m.M
																	if du == bW {
																		bX = bW
																	} else {
																		bX = 0
																	}
																	aF = bX
																}
															}
															m.G0 = d + 48
															if aF == -1 {
																c = aE
															} else {
																dv = *(*int32)(unsafe.Add(a, uint32(l0+48)))
																T = *(*int32)(unsafe.Add(a, uint32(dv+28)))
																dw = m.G0
																g = dw - 16
																m.G0 = g
																bY = T + 28
																U = *(*int32)(unsafe.Add(a, uint32(bY)))
																*(*int64)(unsafe.Add(a, uint32(g)+8)) = 42949672964
																*(*int32)(unsafe.Add(a, uint32(g)+4)) = U
																bZ = T + 24
																dx = *(*int32)(unsafe.Add(a, uint32(bZ)))
																*(*int32)(unsafe.Add(a, uint32(g))) = dx
																b0 = -1
																dy = Fn3828(m, g, t)
																a = m.M
																if dy == b0 {
																	b4 = b0
																} else {
																	aG = *(*int32)(unsafe.Add(a, uint32(g)))
																	*(*int32)(unsafe.Add(a, uint32(bZ))) = aG
																	b1 = *(*int32)(unsafe.Add(a, uint32(g)+4))
																	*(*int32)(unsafe.Add(a, uint32(bY))) = b1
																	if b1 <= U {
																	} else {
																		b2 = U
																		aH = aG + U<<2
																		for {
																			*(*int32)(unsafe.Add(a, uint32(aH))) = -111
																			b3 = b2 + 1
																			dz = *(*int32)(unsafe.Add(a, uint32(T+28)))
																			if b3 < dz {
																				b2 = b3
																				aH = aH + 4
																				continue
																			}
																			break
																			break
																		}
																	}
																	dA = *(*int32)(unsafe.Add(a, uint32(T+16)))
																	*(*int32)(unsafe.Add(a, uint32(aG+t<<2))) = dA
																	b4 = 0
																}
																m.G0 = g + 16
																if b4 == -1 {
																	b5 = -1
																} else {
																	b5 = 0
																}
																c = b5
															}
														}
													}
												}
											}
										}
									}
								}
							}
						}
					}
				}
			}
		}
	}
	m.G0 = b + 176
	return c
}
func Fn3918(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var s, t, u, bm, bn, Z, h, aa, ab, ac, ad, ae, D, af, bo, ag int32
	var bp, c, bq, i, E, br, bs, F, G, ah, ai, o, aj, bt, ak, al int32
	var am, an, v, bu, H, I, ao, bv, ap, bw, b, aq, ar, J, bx, by int32
	var as, w, at, au, K, av, aw, ax, ay, L, az, e, N, aA, bz, g int32
	var bA, j, O, bB, bC, bD, aB, aC, x, p, bE, aD, aE, bF, aF, bG int32
	var aG, aH, bH, aI, aJ, aK, bI, bJ, k, aL, bK, aM, bL, aN, bM, bN int32
	var bO, aO, aP, aQ, aR, P, bP, y, Q, bQ, bR, aS, bS, aT, bT, aU int32
	var aV, aW, aX, aY, R, bU, z, A, bV, bW, r, bX, aZ, B, a0, a1 int32
	var q, bY, a2, a3, S, T, a4, d, a5, a6, a7, a8, U, V, bZ, b0 int32
	var b1, a9, ba, b2, W, bb, bc, bd, be, bf, bg, X, Y, bh, bi, C int32
	var bj, bk, bl, l, n, f int32
	_, _, _, _, _ = bH, bI, bM, bX, bY
	s = 0
	t = *(*int32)(unsafe.Add(a, _consts[11]))
	u = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[24])))
	if u == s {
		goto v
	}
	bm = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[24]))) = bm
	bn = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[25]))) = bn + -1
	Fn2197(m, u)
	a = m.M
	h = u
w:
	aa = 0
	ab = *(*int32)(unsafe.Add(a, _consts[11]))
	ac = *(*int32)(unsafe.Add(a, uint32(ab+3836)))
	ad = ac + 4
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	D = h + -8
	*(*int32)(unsafe.Add(a, uint32(ae))) = D
	af = h + -4
	bo = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(af))) = ae | bo&3
	*(*int32)(unsafe.Add(a, uint32(h+28))) = aa
	*(*int32)(unsafe.Add(a, uint32(h+24))) = 20193444
	*(*int64)(unsafe.Add(a, uint32(h+16))) = 0
	*(*int32)(unsafe.Add(a, uint32(h+8))) = aa
	ag = ab + 3824
	bp = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = bp + 1
	*(*int32)(unsafe.Add(a, uint32(D))) = ac
	*(*int32)(unsafe.Add(a, uint32(ad))) = D
	c = h
x:
	if c == 0 {
		f = s
		goto a
	}
	bq = m.G0
	i = bq - 16
	m.G0 = i
	if l0 == 0 {
		goto y
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if E == 20193232 {
		goto f
	}
	br = *(*int32)(unsafe.Add(a, uint32(E+84)))
	if br&536870912 != 0 {
		goto f
	}
	bs = Fn2627(m, E, 20193232)
	a = m.M
	if bs != 0 {
		goto f
	}
y:
	Fn4147(m, 16960634, 3817)
	a = m.M
	b = 0
g:
	m.G0 = i + 16
	if b != 0 {
		goto z
	}
	aq = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aq {
		f = s
		goto a
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ar
	J = 0
	if ar == J {
		l = J
		n = c
		goto b
	}
	f = J
a:
	return f
v:
	Z = Fn4220(m, 20190240)
	a = m.M
	if Z != 0 {
		h = Z
		goto w
	}
	Fn1777(m, 20193444)
	a = m.M
	c = 0
	goto x
b:
	Fn2144(m, n)
	a = m.M
	f = l
	goto a
z:
	if b == 0 {
		goto A
	}
	bx = *(*int32)(unsafe.Add(a, uint32(b+4)))
	by = int32(*(*uint8)(unsafe.Add(a, uint32(bx+87))))
	if by&2 != 0 {
		goto B
	}
A:
	Fn4147(m, 16960581, 3235)
	a = m.M
	K = -1
i:
	if K == 0 {
		goto C
	}
	av = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < av {
		goto j
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = aw
	if aw != 0 {
		goto j
	}
	Fn2144(m, b)
	a = m.M
j:
	ax = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ax {
		f = s
		goto a
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ay
	L = 0
	if ay == L {
		l = L
		n = c
		goto b
	}
	f = L
	goto a
f:
	F = 0
	G = l0 + 8
	ah = *(*int32)(unsafe.Add(a, uint32(G)))
	ai = Fn1558(m, ah)
	a = m.M
	if ai == F {
		b = F
		goto g
	}
	o = ai
	aj = ah
D:
	bt = *(*int32)(unsafe.Add(a, uint32(G)))
	if aj == bt {
		goto E
	}
	ak = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ak {
		goto k
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = al
	if al != 0 {
		goto k
	}
	Fn2144(m, o)
	a = m.M
k:
	am = *(*int32)(unsafe.Add(a, uint32(G)))
	an = Fn1558(m, am)
	a = m.M
	if an != 0 {
		o = an
		aj = am
		goto D
	}
	b = F
	goto g
E:
	v = 0
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = v
	bu = Fn1785(m, l0, i+12, i+8, v, v)
	a = m.M
	if bu == v {
		goto F
	}
	H = 0
G:
	I = *(*int32)(unsafe.Add(a, uint32(i)+8))
	ao = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ao {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = ao + 1
H:
	bv = *(*int32)(unsafe.Add(a, uint32(o+12)))
	*(*int32)(unsafe.Add(a, uint32(bv+H))) = I
	ap = 0
	bw = Fn1785(m, l0, i+12, i+8, ap, ap)
	a = m.M
	if bw != 0 {
		H = H + 4
		goto G
	}
F:
	b = o
	goto g
C:
	az = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if az < 1 {
		goto l
	}
	e = l3
	N = 0
	aA = az
I:
	bz = *(*int32)(unsafe.Add(a, uint32(b+12)))
	g = *(*int32)(unsafe.Add(a, uint32(bz+N)))
	bA = m.G0
	j = bA - 16
	m.G0 = j
	O = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if O == 20193232 {
		goto h
	}
	bB = *(*int32)(unsafe.Add(a, uint32(O+84)))
	if bB&536870912 != 0 {
		goto h
	}
	bC = Fn2627(m, O, 20193232)
	a = m.M
	if bC != 0 {
		goto h
	}
	Fn4147(m, 16960634, 2624)
	a = m.M
	k = 0
c:
	m.G0 = j + 16
	if k != 0 {
		goto J
	}
	aL = 0
	bK = *(*int32)(unsafe.Add(a, _consts[0]))
	aM = *(*int32)(unsafe.Add(a, uint32(bK+88)))
	if aM == aL {
		aN = aL
		goto K
	}
	bL = *(*int32)(unsafe.Add(a, uint32(aM+4)))
	aN = bL
K:
	if aN == 0 {
		bM = 0
		bN = *(*int32)(unsafe.Add(a, _consts[36]))
		bO = *(*int32)(unsafe.Add(a, _consts[0]))
		Fn4107(m, bO, bN, g)
		a = m.M
	}
	aO = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aO {
		goto m
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = aP
	if aP != 0 {
		goto m
	}
	Fn2144(m, b)
	a = m.M
m:
	aQ = *(*int32)(unsafe.Add(a, uint32(c)))
	if aQ <= 1073741823 {
		goto L
	}
	return 0
B:
	as = 0
	w = Fn1586(m, b, as, as)
	a = m.M
	if w == 0 {
		K = -1
		goto i
	}
	at = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < at {
		goto n
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = au
	if au != 0 {
		goto n
	}
	Fn2144(m, w)
	a = m.M
n:
	K = 0
	goto i
l:
	bk = *(*int32)(unsafe.Add(a, uint32(b)))
	if bk <= 1073741823 {
		goto M
	}
	return c
J:
	bP = m.G0
	y = bP - 16
	m.G0 = y
	Q = Fn1653(m, k, y+12)
	a = m.M
	bQ = *(*int32)(unsafe.Add(a, uint32(y)+12))
	if bQ == 0 {
		goto N
	}
	bR = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4116(m, bR, 16900847)
	a = m.M
N:
	m.G0 = y + 16
	if Q != -1 {
		goto o
	}
	aS = 0
	bS = *(*int32)(unsafe.Add(a, _consts[0]))
	aT = *(*int32)(unsafe.Add(a, uint32(bS+88)))
	if aT == aS {
		aU = aS
		goto O
	}
	bT = *(*int32)(unsafe.Add(a, uint32(aT+4)))
	aU = bT
O:
	if aU == 0 {
		goto o
	}
	aV = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aV {
		goto p
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = aW
	if aW != 0 {
		goto p
	}
	Fn2144(m, b)
	a = m.M
p:
	aX = *(*int32)(unsafe.Add(a, uint32(c)))
	if aX <= 1073741823 {
		goto P
	}
	return 0
h:
	bD = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if bD != 20225472 {
		goto Q
	}
	aB = *(*int32)(unsafe.Add(a, uint32(g+12)))
	if aB != -1 {
		aK = aB
		goto q
	}
Q:
	aC = Fn2165(m, g)
	a = m.M
	if aC != -1 {
		aK = aC
		goto q
	}
	x = 0
	p = Fn4125(m)
	a = m.M
	bE = *(*int32)(unsafe.Add(a, uint32(p+4)))
	aD = *(*int32)(unsafe.Add(a, _consts[12]))
	if bE == aD {
		goto R
	}
	Fn4105(m, p)
	a = m.M
	k = x
	goto c
q:
	bI = Fn1781(m, l0, g, aK, j+12)
	a = m.M
	bJ = *(*int32)(unsafe.Add(a, uint32(j)+12))
	k = bJ
	goto c
R:
	aE = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if aE != 20193232 {
		goto S
	}
	aG = 17036955
	aH = aD
T:
	*(*int32)(unsafe.Add(a, uint32(j))) = g
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = p
	bH = Fn4103(m, aH, aG, j)
	a = m.M
	aI = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aI {
		k = x
		goto c
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aJ
	if aJ != 0 {
		k = x
		goto c
	}
	Fn2144(m, p)
	a = m.M
	k = x
	goto c
S:
	bF = Fn2627(m, aE, 20193232)
	a = m.M
	if bF != 0 {
		goto U
	}
	aF = 17036996
V:
	bG = *(*int32)(unsafe.Add(a, _consts[12]))
	aG = aF
	aH = bG
	goto T
U:
	aF = 17036955
	goto V
L:
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aR
	P = 0
	if aR == P {
		l = P
		n = c
		goto b
	}
	f = P
	goto a
o:
	if Q&l2 != 0 {
		goto W
	}
	if int32(uint32(Q)>>12)&15 != l1 {
		C = e
		goto d
	}
W:
	if 1029 < uint32(e+5) {
		goto X
	}
	d = e<<4 + 20252432
e:
	if d != 0 {
		goto Y
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < a5 {
		goto r
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = a6
	if a6 != 0 {
		goto r
	}
	Fn2144(m, b)
	a = m.M
r:
	a7 = *(*int32)(unsafe.Add(a, uint32(c)))
	if a7 <= 1073741823 {
		goto Z
	}
	return 0
P:
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aY
	R = 0
	if aY == R {
		l = R
		n = c
		goto b
	}
	f = R
	goto a
d:
	bj = aA + -1
	if bj != 0 {
		e = C
		N = N + 4
		aA = bj
		goto I
	}
	goto l
Y:
	V = *(*int32)(unsafe.Add(a, uint32(c+4)))
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(V+87))))
	if bZ&32 != 0 {
		goto aa
	}
	if V == 20193232 {
		goto ab
	}
	b0 = Fn2627(m, V, 20193232)
	a = m.M
	if b0 == 0 {
		goto ac
	}
ab:
	b1 = *(*int32)(unsafe.Add(a, _consts[12]))
	Fn4116(m, b1, 16792923)
	a = m.M
	W = -1
s:
	if -1 < W {
		goto ad
	}
	bb = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < bb {
		goto t
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = bc
	if bc != 0 {
		goto t
	}
	Fn2144(m, b)
	a = m.M
t:
	bd = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bd {
		goto u
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = be
	if be != 0 {
		goto u
	}
	Fn2144(m, d)
	a = m.M
u:
	bf = *(*int32)(unsafe.Add(a, uint32(c)))
	if bf <= 1073741823 {
		goto ae
	}
	return 0
X:
	if 2147483646 < uint32(e+1073741823) {
		goto af
	}
	bU = 0
	z = *(*int32)(unsafe.Add(a, _consts[11]))
	A = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[29])))
	if A == bU {
		goto ag
	}
	bV = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[29]))) = bV
	bW = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[30]))) = bW + -1
	Fn2197(m, A)
	a = m.M
	B = A
ah:
	a0 = e >> 31
	*(*int32)(unsafe.Add(a, uint32(B+12))) = e ^ a0 - a0
	a1 = 8
	*(*int32)(unsafe.Add(a, uint32(B+a1))) = int32(uint32(e)>>30)&2 | a1
	d = B
	goto e
af:
	q = Fn2372(m, 20)
	a = m.M
	if q != 0 {
		goto ai
	}
	bY = Fn4137(m)
	a = m.M
	d = 0
	goto e
ag:
	r = Fn2372(m, 16)
	a = m.M
	if r == 0 {
		bX = Fn4137(m)
		a = m.M
		d = 0
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(r+4))) = 20189268
	aZ = *(*int32)(unsafe.Add(a, _consts[37]))
	if 1073741823 < aZ {
		goto aj
	}
	*(*int32)(unsafe.Add(a, _consts[37])) = aZ + 1
aj:
	Fn2197(m, r)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r+8))) = 1
	B = r
	goto ah
ai:
	a2 = e >> 31
	*(*int32)(unsafe.Add(a, uint32(q+4))) = 20189268
	a3 = *(*int32)(unsafe.Add(a, _consts[37]))
	if 1073741823 < a3 {
		goto ak
	}
	*(*int32)(unsafe.Add(a, _consts[37])) = a3 + 1
ak:
	Fn2197(m, q)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q+8))) = int32(uint32(e)>>30)&2 | 16
	S = q + 12
	T = e ^ a2 - a2
al:
	*(*int32)(unsafe.Add(a, uint32(S))) = T & 1073741823
	a4 = int32(uint32(T) >> 30)
	if a4 != 0 {
		S = S + 4
		T = a4
		goto al
	}
	d = q
	goto e
Z:
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a8
	U = 0
	if a8 == U {
		l = U
		n = c
		goto b
	}
	f = U
	goto a
ad:
	Y = e + 1
	bh = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bh {
		C = Y
		goto d
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bi
	if bi != 0 {
		C = Y
		goto d
	}
	Fn2144(m, d)
	a = m.M
	C = Y
	goto d
aa:
	a9 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a9 {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = a9 + 1
am:
	ba = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ba {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ba + 1
an:
	b2 = Fn1792(m, c, g, d)
	a = m.M
	W = b2
	goto s
ac:
	Fn4147(m, 16960634, 2799)
	a = m.M
	W = -1
	goto s
ae:
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bg
	X = 0
	if bg == X {
		l = X
		n = c
		goto b
	}
	f = X
	goto a
M:
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = bl
	if bl != 0 {
		f = c
		goto a
	}
	l = c
	n = b
	goto b
}
func Fn3961(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, aD, ad, o, aE, i, p, ae, aF, aG, aH, e, aI, aJ, aK, aL int32
	var aM, aN, aO, q, af, ag, b, f, H, ah, ai, aj, c, j, aP, ak int32
	var r, I, k, s, al, J, am, an, l, aQ, t, aR, ao, K, L, N int32
	var O, P, aS, n, d, Q, ap, u, aq, ar, R, v, w, S, x, T int32
	var U, as, at, V, y, z, A, au, av, aT, aU, W, X, B, aw, aV int32
	var ax, C, Y, Z, ay, az, aa, D, E, F, ab, aA, aB, ac, aW, aX int32
	var aC, aY, aZ, a0, G, g int32
	_, _, _ = aN, aQ, aU
	h = 0
	aD = m.G0
	ad = 16
	o = aD - ad
	m.G0 = o
	aE = m.G0
	i = aE - ad
	m.G0 = i
	p = *(*int32)(unsafe.Add(a, _consts[0]))
	if l0 == h {
		goto k
	}
	e = Fn2166(m, l0, 16847118)
	a = m.M
	if e != 0 {
		goto l
	}
	b = 0
b:
	m.G0 = i + 16
	if b == 0 {
		g = h
		goto a
	}
	f = Fn3114(m, b, o+12)
	a = m.M
	if f != 0 {
		goto m
	}
	H = 0
	ah = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < ah {
		g = H
		goto a
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = ai
	if ai != 0 {
		g = H
		goto a
	}
	Fn2144(m, b)
	a = m.M
	g = H
a:
	m.G0 = o + 16
	return g
k:
	ae = *(*int32)(unsafe.Add(a, uint32(p+88)))
	if ae == 0 {
		goto n
	}
	aF = *(*int32)(unsafe.Add(a, uint32(ae+4)))
	if aF != 0 {
		b = 0
		goto b
	}
n:
	aG = 0
	aH = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4115(m, p, aH, 16920368)
	a = m.M
	b = aG
	goto b
l:
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = h
	aI = Fn2184(m, e)
	a = m.M
	if aI != 0 {
		goto o
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(e+4)))
	aK = *(*int32)(unsafe.Add(a, uint32(aJ+12)))
	*(*int32)(unsafe.Add(a, uint32(i))) = aK
	aL = 0
	aM = *(*int32)(unsafe.Add(a, _consts[12]))
	aN = Fn4108(m, p, aM, 16927714, i)
	a = m.M
	q = aL
p:
	af = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < af {
		b = q
		goto b
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ag
	if ag != 0 {
		b = q
		goto b
	}
	Fn2144(m, e)
	a = m.M
	b = q
	goto b
o:
	aO = Fn868(m, p, e, h, h)
	a = m.M
	q = aO
	goto p
m:
	aj = *(*int32)(unsafe.Add(a, uint32(o)+12))
	c = f + aj
	if uint32(c) <= uint32(f) {
		r = f
		goto c
	}
	j = f
q:
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if aP == 10 {
		goto r
	}
	ak = j + 1
	if uint32(c) <= uint32(ak) {
		goto s
	}
	j = ak
	goto q
c:
	if uint32(c) <= uint32(r) {
		N = 2147483647
		goto t
	}
	I = r
	k = 2147483647
u:
	s = 0
v:
	al = int32(*(*uint8)(unsafe.Add(a, uint32(I+s))))
	if al == 32 {
		s = s + 1
		goto v
	}
	J = s + 0
	if k < J {
		goto w
	}
	am = J
x:
	if al == 10 {
		goto y
	}
	an = am
z:
	l = J + I
	aQ = base.B2i32(uint32(c) <= uint32(l))
	if uint32(c) <= uint32(l) {
		K = l
		goto A
	}
	t = l
B:
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if aR == 10 {
		goto C
	}
	ao = t + 1
	if uint32(ao) < uint32(c) {
		t = ao
		goto B
	}
C:
	K = t + 1
A:
	if uint32(c) <= uint32(l) {
		goto D
	}
	L = an
E:
	if uint32(K) < uint32(c) {
		I = K
		k = L
		goto u
	}
	N = L
t:
	O = 0
F:
	P = O + 1
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(f+O))))
	if aS == 32 {
		O = P
		goto F
	}
	if N == 2147483647 {
		goto G
	}
	n = N
H:
	if P != 1 {
		goto e
	}
	if n != 0 {
		goto e
	}
	g = b
	goto a
s:
	r = j + 1
	goto c
r:
	r = j + 1
	goto c
w:
	am = k
	goto x
y:
	an = k
	goto z
D:
	L = k
	goto E
G:
	n = 0
	goto H
e:
	d = Fn2362(m, aj)
	a = m.M
	if d == 0 {
		goto I
	}
	Q = f + P
	ap = Q + -1
	if uint32(c) <= uint32(ap) {
		v = d
		w = ap
		goto J
	}
	u = 0
K:
	aq = Q + u
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(aq+-1))))
	*(*uint8)(unsafe.Add(a, uint32(d+u))) = uint8(ar)
	R = u + 1
	if ar == 10 {
		goto L
	}
	if uint32(aq) < uint32(c) {
		u = R
		goto K
	}
L:
	v = d + R
	w = Q + R + -1
J:
	if uint32(c) <= uint32(w) {
		ab = v
		goto f
	}
	if 0 < n {
		goto M
	}
	S = v
	x = w
N:
	if uint32(c) <= uint32(x) {
		z = S
		A = x
		goto g
	}
	T = S
	U = x
O:
	as = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	*(*uint8)(unsafe.Add(a, uint32(T))) = uint8(as)
	at = 1
	V = T + at
	y = U + at
	if as == 10 {
		z = V
		A = y
		goto g
	}
	if uint32(y) < uint32(c) {
		T = V
		U = y
		goto O
	}
	z = V
	A = y
g:
	if uint32(A) < uint32(c) {
		S = z
		x = A
		goto N
	}
	ab = z
f:
	aA = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aA {
		goto h
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = aB
	if aB != 0 {
		goto h
	}
	Fn2144(m, b)
	a = m.M
h:
	ac = ab - d
	if -1 < ac {
		goto P
	}
	aW = 0
	aX = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4116(m, aX, 16907809)
	a = m.M
	G = aW
d:
	Fn2365(m, d)
	a = m.M
	g = G
	goto a
M:
	W = v
	X = w
Q:
	B = X
	aw = n
R:
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if aV != 32 {
		C = B
		goto S
	}
	ax = aw + -1
	if ax != 0 {
		B = B + 1
		aw = ax
		goto R
	}
	C = X + n
S:
	if uint32(c) <= uint32(C) {
		E = W
		F = C
		goto i
	}
	Y = W
	Z = C
T:
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	*(*uint8)(unsafe.Add(a, uint32(Y))) = uint8(ay)
	az = 1
	aa = Y + az
	D = Z + az
	if ay == 10 {
		E = aa
		F = D
		goto i
	}
	if uint32(D) < uint32(c) {
		Y = aa
		Z = D
		goto T
	}
	E = aa
	F = D
i:
	if uint32(F) < uint32(c) {
		W = E
		X = F
		goto Q
	}
	ab = E
	goto f
I:
	au = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < au {
		goto j
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = av
	if av != 0 {
		goto j
	}
	Fn2144(m, b)
	a = m.M
j:
	aT = *(*int32)(unsafe.Add(a, _consts[0]))
	aU = Fn1132(m, aT)
	a = m.M
	g = 0
	goto a
P:
	if d != 0 {
		aC = 0
		aY = Fn3050(m, d, ac, 1, aC, aC)
		a = m.M
		G = aY
		goto d
	}
	if ac == 0 {
		G = 20275416
		goto d
	}
	aZ = 0
	a0 = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4116(m, a0, 16907861)
	a = m.M
	G = aZ
	goto d
}
func Fn4043(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bH, d, am, an, ao, o, ap, H, aq, ar, p, bI, c, Z, as, bJ int32
	var at, bK, au, bL, av, bM, aa, bN, bO, bP, bQ, ab, aw, I, q, bR int32
	var ax, bS, J, K, ay, az, bT, bU, f, L, ac, aA, bV, bW, r, aB int32
	var bX, aC, aD, bY, ad, aE, N, aF, aG, s, aH, aI, t, bZ, aJ, aK int32
	var ae, O, aL, aM, P, Q, b0, j, R, b1, b2, b3, b4, S, b5, b6 int32
	var b7, b8, aN, b9, ca, aO, cb, cc, aP, cd, ce, cf, cg, k, aQ, aR int32
	var aS, l, aT, ch, ci, aU, cj, aV, ck, cl, cm, aW, aX, af, aY, aZ int32
	var T, ag, cn, b, U, co, cp, cq, cr, cs, e, ct, u, a0, cu, a1 int32
	var cv, ah, ai, cw, a2, a3, v, cx, a4, a5, a6, cy, a7, w, cz, a8 int32
	var cA, cB, cC, a9, g, x, cD, cE, y, ba, bb, cF, cG, aj, z, cH int32
	var bc, bd, cI, be, bf, bg, cJ, V, h, W, A, bh, bi, bj, ak, bk int32
	var cK, cL, cM, cN, cO, cP, bl, B, bm, bn, bo, bp, C, D, bq, br int32
	var E, bs, bt, bu, i, bv, bw, cQ, cR, bx, cS, n, X, by, F, cT int32
	var cU, Y, bz, bA, bB, bC, bD, al, bE, bF, bG, G int32
	_, _, _, _ = bU, b4, b8, cN
	bH = m.G0
	d = bH - 32
	m.G0 = d
	am = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if am != 20157512 {
		goto C
	}
	an = 0
	ao = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < ao {
		P = l1
		Q = an
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = ao + 1
	P = l1
	Q = an
s:
	if l2 == 0 {
		goto D
	}
	aQ = P
	aR = Q
E:
	aS = *(*int32)(unsafe.Add(a, uint32(l0+56)))
	if aS == 0 {
		goto F
	}
	l = aS
G:
	aT = int32(*(*int8)(unsafe.Add(a, uint32(l+38))))
	if 2 < aT {
		goto H
	}
	if aT == 1 {
		goto t
	}
	ch = *(*int32)(unsafe.Add(a, uint32(l+28)))
	ci = *(*int32)(unsafe.Add(a, uint32(l)))
	aU = ci & -2
	cj = *(*int32)(unsafe.Add(a, uint32(aU+120)))
	if uint32(aU+cj<<1+128) <= uint32(ch) {
		goto t
	}
H:
	aV = *(*int32)(unsafe.Add(a, uint32(l+4)))
	if aV != 0 {
		l = aV
		goto G
	}
F:
	ck = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	cl = *(*int32)(unsafe.Add(a, uint32(ck+3844)))
	aW = cl
I:
	aX = aW
	af = aQ
	aY = aR
J:
	if aY != 0 {
		b = af
		goto K
	}
	aZ = aX
	T = af
L:
	ag = 0
	cn = Fn941(m, l0, T, ag, ag, aZ)
	a = m.M
	if cn < ag {
		E = T
		goto u
	}
	b = T
K:
	U = 16948252
	co = *(*int32)(unsafe.Add(a, uint32(b+28)))
	if 0 < co {
		x = U
		goto e
	}
	cp = *(*int32)(unsafe.Add(a, uint32(b+32)))
	if 0 < cp {
		x = U
		goto e
	}
	cq = *(*int32)(unsafe.Add(a, uint32(b+36)))
	if 0 < cq {
		x = U
		goto e
	}
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(b+24))))
	if cr&12 != 0 {
		x = U
		goto e
	}
	cs = m.G0
	e = cs - 16
	m.G0 = e
	ct = int32(*(*uint16)(unsafe.Add(a, uint32(b+24))))
	if ct&928 != 0 {
		g = 0
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(b+8)))
	a0 = b + 12
	cu = *(*int32)(unsafe.Add(a, uint32(a0)))
	a1 = Fn2568(m, cu)
	a = m.M
	if a1 < 1 {
		goto M
	}
	cv = *(*int32)(unsafe.Add(a, uint32(a0)))
	ah = cv + 16
	ai = 0
N:
	cw = *(*int32)(unsafe.Add(a, uint32(ah)))
	if cw == 20198636 {
		goto O
	}
	a2 = ai + 1
	if a1 != a2 {
		ah = ah + 4
		ai = a2
		goto N
	}
	a3 = 1
	if a3 <= u {
		goto v
	}
	g = a3
b:
	m.G0 = e + 16
	if g != 0 {
		goto P
	}
	x = 16790235
e:
	cD = 0
	cE = *(*int32)(unsafe.Add(a, _consts[2]))
	y = Fn3052(m, x)
	a = m.M
	if y == cD {
		goto j
	}
	Fn4107(m, l0, cE, y)
	a = m.M
	ba = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ba {
		goto j
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bb
	if bb != 0 {
		goto j
	}
	Fn2144(m, y)
	a = m.M
j:
	E = b
u:
	bs = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bs {
		goto c
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bt
	if bt != 0 {
		goto c
	}
	Fn2144(m, E)
	a = m.M
c:
	bu = l0 + 88
	i = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = 0
	bv = 16790209
	bw = Fn12685(m, bv)
	a = m.M
	if -1 < bw {
		goto Q
	}
	cQ = 0
	cR = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4116(m, cR, 16900328)
	a = m.M
	n = cQ
R:
	if n == 0 {
		goto k
	}
	X = Fn4110(m, l0)
	a = m.M
	by = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if by != -5524 {
		goto S
	}
	Fn4127(m)
	a = m.M
T:
	cU = *(*int32)(unsafe.Add(a, _consts[12]))
	Y = cU
l:
	Fn4107(m, l0, Y, n)
	a = m.M
	Fn4130(m, l0, X)
	a = m.M
	if i == 0 {
		goto U
	}
	bz = Fn4110(m, l0)
	a = m.M
	bA = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bA {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = bA + 1
V:
	Fn1102(m, bz, i)
	a = m.M
	Fn4100(m, l0, bz)
	a = m.M
U:
	bB = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bB {
		goto k
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bC
	if bC != 0 {
		goto k
	}
	Fn2144(m, n)
	a = m.M
k:
	bD = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bD {
		G = -1
		goto f
	}
	al = -1
	bE = bD + al
	*(*int32)(unsafe.Add(a, uint32(i))) = bE
	if bE != 0 {
		G = al
		goto f
	}
	bF = al
	bG = i
W:
	Fn2144(m, bG)
	a = m.M
	G = bF
f:
	m.G0 = d + 32
	return G
D:
	aX = 0
	af = P
	aY = Q
	goto J
X:
	b0 = m.G0
	j = b0 - 32
	m.G0 = j
	R = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if R == 0 {
		goto w
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(R+4)))
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(b1+87))))
	if b2&32 != 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = R
	b3 = *(*int32)(unsafe.Add(a, _consts[12]))
	b4 = Fn4108(m, l0, b3, 16981536, j+16)
	a = m.M
	k = -1
d:
	m.G0 = j + 32
	if 0 <= k {
		aQ = o
		aR = 1
		goto E
	}
	E = o
	goto u
C:
	if am != 20184656 {
		goto Y
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1+24)))
	ap = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ap {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = ap + 1
Z:
	if l2 != 0 {
		goto X
	}
	aZ = 0
	T = o
	goto L
Y:
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 64424509696
	H = 0
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = H
	aq = 16995433
	ar = d + 24
	p = d + 20
	bI = m.G0
	c = bI - 64
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(p))) = H
	Z = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	as = *(*int32)(unsafe.Add(a, uint32(Z+84)))
	if as&268435456 == H {
		goto aa
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = bJ | 2048
	at = Fn3114(m, l1, c+60)
	a = m.M
	if at == 0 {
		f = H
		goto a
	}
	bK = *(*int32)(unsafe.Add(a, uint32(c)+60))
	I = bK
	q = at
m:
	bR = Fn12685(m, q)
	a = m.M
	if bR == I {
		f = q
		goto a
	}
	ax = 0
	bS = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4116(m, bS, 16841304)
	a = m.M
	J = *(*int32)(unsafe.Add(a, uint32(p)))
	if J == ax {
		f = ax
		goto a
	}
	K = 0
	*(*int32)(unsafe.Add(a, uint32(p))) = K
	ay = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ay {
		f = K
		goto a
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = az
	if az != 0 {
		f = K
		goto a
	}
	Fn2144(m, J)
	a = m.M
	f = K
a:
	m.G0 = c + 64
	if f != 0 {
		goto ab
	}
	L = 1
	ac = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	aA = *(*int32)(unsafe.Add(a, uint32(ac+84)))
	if aA&268435456 != 0 {
		r = L
		goto g
	}
	if ac == 20152128 {
		r = L
		goto g
	}
	if aA&134217728 != 0 {
		r = L
		goto g
	}
	bV = Fn2627(m, ac, 20152128)
	a = m.M
	if bV != 0 {
		r = L
		goto g
	}
	bW = Fn514(m, l1)
	a = m.M
	r = base.B2i32(bW != 0)
g:
	if r != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = l1
	aB = 0
	bX = *(*int32)(unsafe.Add(a, _consts[12]))
	aC = 16
	aD = d + aC
	bY = m.G0
	ad = bY - aC
	m.G0 = ad
	aE = l0 + 88
	N = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aB
	*(*int32)(unsafe.Add(a, uint32(ad)+12)) = aD
	if N == aB {
		goto n
	}
	aF = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < aF {
		goto n
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = aG
	if aG != 0 {
		goto n
	}
	Fn2144(m, N)
	a = m.M
n:
	s = Fn3064(m, 16980124, aD)
	a = m.M
	if s == 0 {
		goto o
	}
	Fn4107(m, l0, bX, s)
	a = m.M
	aH = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aH {
		goto o
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aI
	if aI != 0 {
		goto o
	}
	Fn2144(m, s)
	a = m.M
o:
	m.G0 = ad + 16
	goto c
ab:
	t = Fn3107(m, 16997098)
	a = m.M
	if t != 0 {
		goto ac
	}
	ae = 0
ad:
	O = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if O == 0 {
		goto p
	}
	aL = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < aL {
		goto p
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = aM
	if aM != 0 {
		goto p
	}
	Fn2144(m, O)
	a = m.M
p:
	if ae == 0 {
		goto c
	}
	P = ae
	Q = l2 ^ 1
	goto s
ae:
	*(*int32)(unsafe.Add(a, uint32(c))) = aq
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aq
	bT = *(*int32)(unsafe.Add(a, _consts[12]))
	bU = Fn4103(m, bT, 16799440, c)
	a = m.M
	f = aa
	goto a
aa:
	if as&134217728 != 0 {
		au = *(*int32)(unsafe.Add(a, uint32(l1+8)))
		*(*int32)(unsafe.Add(a, uint32(c)+60)) = au
		I = au
		q = l1 + 16
		goto m
	}
	if Z == 20152128 {
		goto af
	}
	bL = Fn2627(m, Z, 20152128)
	a = m.M
	if bL == 0 {
		goto ag
	}
af:
	av = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = av
	bM = *(*int32)(unsafe.Add(a, uint32(l1+20)))
	I = av
	q = bM
	goto m
ag:
	aa = 0
	bN = Fn516(m, l1, c+16, aa)
	a = m.M
	if bN != 0 {
		goto ae
	}
	bO = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bP = *(*int32)(unsafe.Add(a, uint32(c)+24))
	bQ = Fn740(m, bO, bP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p))) = bQ
	Fn515(m, c+16)
	a = m.M
	ab = *(*int32)(unsafe.Add(a, uint32(p)))
	if ab == 0 {
		f = aa
		goto a
	}
	aw = *(*int32)(unsafe.Add(a, uint32(ab+8)))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = aw
	I = aw
	q = ab + 16
	goto m
ac:
	bZ = Fn4855(m, f, t, 257, d+24, 0, 0)
	a = m.M
	aJ = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aJ {
		goto x
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aK
	if aK != 0 {
		goto x
	}
	Fn2144(m, t)
	a = m.M
x:
	ae = bZ
	goto ad
w:
	S = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	if S == 0 {
		goto ah
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(S+4)))
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(b5+87))))
	if b6&32 == 0 {
		*(*int32)(unsafe.Add(a, uint32(j))) = S
		b7 = *(*int32)(unsafe.Add(a, _consts[12]))
		b8 = Fn4108(m, l0, b7, 16981512, j)
		a = m.M
		k = -1
		goto d
	}
ah:
	aN = *(*int32)(unsafe.Add(a, uint32(l1+28)))
	if aN == 0 {
		goto ai
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(aN+8)))
	if !(b9 < 1) {
		ca = *(*int32)(unsafe.Add(a, _consts[2]))
		Fn4115(m, l0, ca, 16947988)
		a = m.M
		k = -1
		goto d
	}
ai:
	aO = *(*int32)(unsafe.Add(a, uint32(l1+32)))
	if aO == 0 {
		goto aj
	}
	cb = Fn1848(m, aO)
	a = m.M
	if !(cb < 1) {
		cc = *(*int32)(unsafe.Add(a, _consts[2]))
		Fn4115(m, l0, cc, 16947980)
		a = m.M
		k = -1
		goto d
	}
aj:
	aP = *(*int32)(unsafe.Add(a, uint32(l1+36)))
	if aP == 0 {
		goto ak
	}
	cd = *(*int32)(unsafe.Add(a, uint32(aP+8)))
	if !(cd < 1) {
		ce = *(*int32)(unsafe.Add(a, _consts[2]))
		Fn4115(m, l0, ce, 16948281)
		a = m.M
		k = -1
		goto d
	}
ak:
	cf = *(*int32)(unsafe.Add(a, uint32(l1+24)))
	cg = Fn941(m, l0, cf, 0, R, S)
	a = m.M
	k = cg >> 31
	goto d
t:
	cm = *(*int32)(unsafe.Add(a, uint32(l+16)))
	aW = cm
	goto I
P:
	cF = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if cF == 20157512 {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = b
	cG = m.G0
	aj = cG - 16
	m.G0 = aj
	*(*int32)(unsafe.Add(a, uint32(aj)+12)) = d
	z = Fn3064(m, 16981134, d)
	a = m.M
	if z == 0 {
		goto q
	}
	cH = Fn4110(m, l0)
	a = m.M
	bc = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if bc != -5524 {
		goto am
	}
	Fn4127(m)
	a = m.M
an:
	cI = *(*int32)(unsafe.Add(a, _consts[12]))
	be = cI
ao:
	Fn4107(m, l0, be, z)
	a = m.M
	Fn4130(m, l0, cH)
	a = m.M
	bf = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bf {
		goto q
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bg
	if bg != 0 {
		goto q
	}
	Fn2144(m, z)
	a = m.M
q:
	m.G0 = aj + 16
	D = -1
y:
	bq = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < bq {
		G = D
		goto f
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = br
	if br == 0 {
		bF = D
		bG = b
		goto W
	}
	G = D
	goto f
h:
	g = 1
	goto b
v:
	w = 0
ap:
	Fn4498(m, e+14, b, w)
	a = m.M
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(e)+14)))
	if cz != 33 {
		goto aq
	}
	Fn4498(m, e+12, b, w+-1)
	a = m.M
	a8 = 0
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(e)+12)))
	if cA != 80 {
		g = a8
		goto b
	}
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(e)+13)))
	if cB&255 != 7 {
		g = a8
		goto b
	}
aq:
	cC = Fn4497(m, b, w)
	a = m.M
	a9 = cC + w
	if a9 < u {
		w = a9
		goto ap
	}
	goto h
M:
	if u < 1 {
		goto h
	}
	goto v
O:
	if u < 1 {
		goto h
	}
	v = 0
ar:
	Fn4498(m, e+14, b, v)
	a = m.M
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(e)+14)))
	if cx != 33 {
		goto z
	}
	Fn4498(m, e+12, b, v+-1)
	a = m.M
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+13)))
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+12)))
	if a5 != 80 {
		goto as
	}
	if a4 == 7 {
		goto z
	}
as:
	a6 = 0
	if a5 != 81 {
		g = a6
		goto b
	}
	if a4 != ai {
		g = a6
		goto b
	}
z:
	cy = Fn4497(m, b, v)
	a = m.M
	a7 = cy + v
	if a7 < u {
		v = a7
		goto ar
	}
	goto h
al:
	cJ = m.G0
	V = cJ - 16
	m.G0 = V
	h = Fn4624(m, b, 6)
	a = m.M
	if h != 0 {
		goto at
	}
	W = Fn4110(m, l0)
	a = m.M
	A = Fn3052(m, 16952328)
	a = m.M
	if A == 0 {
		goto r
	}
	Fn4024(m, l0, W, 0, A)
	a = m.M
	bh = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bh {
		goto r
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bi
	if bi != 0 {
		goto r
	}
	Fn2144(m, A)
	a = m.M
r:
	bj = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < bj {
		C = -1
		goto i
	}
	ak = -1
	bk = bj + ak
	*(*int32)(unsafe.Add(a, uint32(W))) = bk
	if bk == 0 {
		bo = ak
		bp = W
		goto A
	}
	C = ak
i:
	m.G0 = V + 16
	if 0 <= C {
		goto au
	}
	D = -1
	goto y
am:
	bd = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[38])))
	if bd != 0 {
		be = bd
		goto ao
	}
	goto an
au:
	*(*int32)(unsafe.Add(a, uint32(l3+16))) = 1760
	D = 0
	goto y
A:
	Fn2144(m, bp)
	a = m.M
	C = bo
	goto i
at:
	cK = *(*int32)(unsafe.Add(a, uint32(h+4)))
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(cK+87))))
	if cL&8 != 0 {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = h
	cM = *(*int32)(unsafe.Add(a, _consts[12]))
	cN = Fn4103(m, cM, 16980960, V)
	a = m.M
	B = -1
B:
	bm = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bm {
		C = B
		goto i
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bn
	if bn != 0 {
		C = B
		goto i
	}
	bo = B
	bp = h
	goto A
av:
	cO = Fn4021(m, l0, h, 8, 1756, l3)
	a = m.M
	if !(0 <= cO) {
		B = -1
		goto B
	}
	cP = *(*int32)(unsafe.Add(a, uint32(l3)))
	if cP != 0 {
		goto aw
	}
	bl = -1
ax:
	B = bl
	goto B
aw:
	bl = 0
	goto ax
Q:
	bx = 0
	cS = Fn3050(m, bv, bw, 1, bx, bx)
	a = m.M
	n = cS
	goto R
S:
	F = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[38])))
	if F == 0 {
		goto T
	}
	if X == 0 {
		Y = F
		goto l
	}
	cT = *(*int32)(unsafe.Add(a, uint32(X+4)))
	if cT != F {
		Y = F
		goto l
	}
	Fn4100(m, l0, X)
	a = m.M
	Y = F
	goto l
}
func Fn4266(m *base.Module, l0 int32) {
	a := m.M
	var bh, o, bi, bj, af, p, c, b, bk, z, ag, ah, bl, ai, bm, aj int32
	var ak, k, bn, al, am, an, bo, e, bp, bq, br, ao, bs, bt, ap, bu int32
	var q, A, bv, aq, bw, bx, ar, by, as, bz, at, au, B, av, C, D int32
	var E, f, aw, ax, F, ay, az, bA, aA, aB, bB, r, bC, d, bD, G int32
	var aC, aD, bE, aE, aF, bF, aG, bG, H, bH, bI, bJ, I, g, aH, aI int32
	var J, s, K, bK, aJ, bL, bM, aK, bN, aL, aM, aN, L, aO, N, O int32
	var P, h, aP, aQ, Q, aR, bO, t, R, bP, aS, bQ, bR, aT, bS, aU int32
	var bT, aV, aW, S, aX, T, U, V, i, aY, aZ, W, a0, a1, u, bU int32
	var a2, bV, bW, bX, v, bY, bZ, b0, b1, b2, b3, b4, a3, X, Y, l int32
	var n, b5, a4, a5, w, x, a6, y, Z, b6, a7, b7, b8, a8, b9, a9 int32
	var ca, ba, bb, aa, bc, ab, ac, ad, j, bd, be, ae, bf, cb, cc, cd int32
	var ce, cf, cg, ch, ci, cj, ck, cl, cm, cn, co, cp, cq int32
	var cr, cs, bg int64
	_, _, _, _, _, _, _ = bq, br, bx, bM, bR, b5, b8
	bh = m.G0
	o = bh - 16
	m.G0 = o
	bi = *(*int32)(unsafe.Add(a, _consts[39]))
	bj = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	if base.B2i32(bj == 3) == 0 {
		goto r
	}
	Fn4795(m, l0)
	a = m.M
	Fn5116(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
r:
	af = 8
	p = *(*int32)(unsafe.Add(a, uint32(l0+af)))
	c = *(*int32)(unsafe.Add(a, uint32(p+af)))
	b = c + 64
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if bk&15 != 0 {
		goto s
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if z != 0 {
		goto t
	}
	ag = 10
u:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ag
	ah = 0
	if z == ah {
		ai = ah
		goto v
	}
s:
	bl = Fn12505(m, b, 0)
	a = m.M
	ai = bl
v:
	if ai != 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(l0+24))) = 1
	bm = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if bm == 0 {
		goto b
	}
	aj = c + 12
	ak = c + 8
	k = 0
x:
	bn = *(*int32)(unsafe.Add(a, uint32(aj)))
	al = *(*int32)(unsafe.Add(a, uint32(c)))
	am = 1
	if uint32(am) < uint32(al) {
		goto y
	}
	an = am
z:
	bo = m.G0
	e = bo - 16
	m.G0 = e
	cr = Fn4870(m, base.I64_extend_i32_u(an))
	a = m.M
	bp = *(*int32)(unsafe.Add(a, _consts[40]))
	if bp == 0 {
		goto A
	}
	bq = Fn4889(m, e+8)
	a = m.M
B:
	cs = *(*int64)(unsafe.Add(a, uint32(e)+8))
	bg = Fn4861(m, cs, cr)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = bg
	Fn4882(m, bg, o)
	a = m.M
	m.G0 = e + 16
	ao = Fn12501(m, c+16, b, o)
	a = m.M
	if ao == 0 {
		r = k
		goto a
	}
	if ao != 73 {
		goto C
	}
	bs = *(*int32)(unsafe.Add(a, uint32(ak)))
	if bs == 0 {
		r = k
		goto a
	}
	bt = *(*int32)(unsafe.Add(a, uint32(aj)))
	if bt != bn {
		r = k
		goto a
	}
	ap = *(*int32)(unsafe.Add(a, uint32(c+4)))
	bu = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	if base.B2i32(bu == 3) == 0 {
		goto D
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)))
	A = q & 128
	bv = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aq = q & 15
	if aq != 0 {
		goto E
	}
	C = 0
	D = 0
c:
	E = c + 68
F:
	f = *(*int32)(unsafe.Add(a, uint32(E)))
	if f == f {
		goto G
	}
	aw = f
H:
	*(*int32)(unsafe.Add(a, uint32(E))) = aw
	if f != f {
		goto F
	}
	if aq == 0 {
		goto d
	}
	if A == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(D)+80)) = 0
d:
	ax = 0
	if bv != 0 {
		goto I
	}
	if -1 < f {
		F = ax
		goto e
	}
I:
	Fn12491(m, E, 1, A^128)
	a = m.M
	F = ax
e:
	ay = F
J:
	if ay != 0 {
		goto K
	}
	if k == 0 {
		goto L
	}
	az = ap + 12
	bA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(az))) = bA & -2
L:
	Fn4795(m, l0)
	a = m.M
	Fn5116(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
M:
	cp = *(*int32)(unsafe.Add(a, _consts[41]))
	cq = Fn12625(m, cp)
	a = m.M
	Fn4723(m, cq, 1, 16893482, 16953150, -1)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
N:
	cn = *(*int32)(unsafe.Add(a, _consts[41]))
	co = Fn12625(m, cn)
	a = m.M
	Fn4723(m, co, 1, 16893482, 16953150, -1)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
O:
	cl = *(*int32)(unsafe.Add(a, _consts[41]))
	cm = Fn12625(m, cl)
	a = m.M
	Fn4723(m, cm, 1, 16893482, 16953006, -1)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
P:
	cj = *(*int32)(unsafe.Add(a, _consts[41]))
	ck = Fn12625(m, cj)
	a = m.M
	Fn4723(m, ck, 1, 16893482, 16953290, -1)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	ch = *(*int32)(unsafe.Add(a, _consts[41]))
	ci = Fn12625(m, ch)
	a = m.M
	Fn4723(m, ci, 1, 16893482, 16952967, -1)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
K:
	cf = *(*int32)(unsafe.Add(a, _consts[41]))
	cg = Fn12625(m, cf)
	a = m.M
	Fn4723(m, cg, 1, 16893482, 16953150, -1)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
C:
	cd = *(*int32)(unsafe.Add(a, _consts[41]))
	ce = Fn12625(m, cd)
	a = m.M
	Fn4723(m, ce, 1, 16893482, 16953396, -1)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
w:
	cb = *(*int32)(unsafe.Add(a, _consts[41]))
	cc = Fn12625(m, cb)
	a = m.M
	Fn4723(m, cc, 1, 16893482, 16953118, -1)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
t:
	ag = z
	goto u
b:
	d = c + 136
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if bD&15 != 0 {
		goto R
	}
	G = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if G != 0 {
		goto S
	}
	aC = 10
T:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = aC
	aD = 0
	if G == aD {
		aE = aD
		goto U
	}
R:
	bE = Fn12505(m, d, 0)
	a = m.M
	aE = bE
U:
	if aE != 0 {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(c+8))) = 1
	aF = c + 4
	bF = *(*int32)(unsafe.Add(a, uint32(aF)))
	if l0 == bF {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = l0
	aG = c + 12
	bG = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = bG + 1
V:
	H = c + 88
	bH = *(*int32)(unsafe.Add(a, uint32(H)))
	if bH != 0 {
		goto W
	}
	bI = Fn12502(m, H, 1)
	a = m.M
	J = bI
f:
	if J != 0 {
		goto P
	}
	s = *(*int32)(unsafe.Add(a, uint32(d)))
	K = s & 128
	bK = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aJ = s & 15
	if aJ != 0 {
		goto X
	}
	N = 0
	O = 0
g:
	P = c + 140
Y:
	h = *(*int32)(unsafe.Add(a, uint32(P)))
	if h == h {
		goto Z
	}
	aP = h
aa:
	*(*int32)(unsafe.Add(a, uint32(P))) = aP
	if h != h {
		goto Y
	}
	if aJ == 0 {
		goto h
	}
	if K == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(O)+80)) = 0
h:
	aQ = 0
	if bK != 0 {
		goto ab
	}
	if -1 < h {
		Q = aQ
		goto i
	}
ab:
	Fn12491(m, P, 1, K^128)
	a = m.M
	Q = aQ
i:
	aR = Q
ac:
	if aR != 0 {
		goto O
	}
	bO = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	if base.B2i32(bO == 3) == 0 {
		goto ad
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)))
	R = t & 128
	bP = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aS = t & 15
	if aS != 0 {
		goto ae
	}
	T = 0
	U = 0
j:
	V = c + 68
af:
	i = *(*int32)(unsafe.Add(a, uint32(V)))
	if i == i {
		goto ag
	}
	aY = i
ah:
	*(*int32)(unsafe.Add(a, uint32(V))) = aY
	if i != i {
		goto af
	}
	if aS == 0 {
		goto k
	}
	if R == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(U)+80)) = 0
k:
	aZ = 0
	if bP != 0 {
		goto ai
	}
	if -1 < i {
		W = aZ
		goto l
	}
ai:
	Fn12491(m, V, 1, R^128)
	a = m.M
	W = aZ
l:
	a0 = W
aj:
	if a0 != 0 {
		goto N
	}
	a1 = 8
	u = *(*int32)(unsafe.Add(a, uint32(p+a1)))
	bU = *(*int32)(unsafe.Add(a, uint32(u+a1)))
	if bU == 0 {
		goto ak
	}
	a2 = u + 64
	bV = Fn12504(m, a2)
	a = m.M
	if bV != 0 {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(u+8))) = 0
	bW = Fn12495(m, u+16)
	a = m.M
	if bW != 0 {
		goto am
	}
	bX = Fn12508(m, a2)
	a = m.M
	if bX != 0 {
		goto an
	}
	Fn4795(m, l0)
	a = m.M
	Fn5116(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ao:
	goto b
y:
	an = al
	goto z
A:
	br = Fn4885(m, e+8)
	a = m.M
	goto B
a:
	bC = *(*int32)(unsafe.Add(a, uint32(ak)))
	if bC != 0 {
		k = r
		goto x
	}
	goto ao
D:
	aA = 1
	aB = ap + 12
	bB = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = bB | aA
	r = aA
	goto a
E:
	bw = *(*int32)(unsafe.Add(a, _consts[42]))
	if bw == 20541328 {
		goto ap
	}
	bx = Fn12480(m, 20541328)
	a = m.M
ap:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+4))
	by = *(*int32)(unsafe.Add(a, _consts[43]))
	if ar&1073741823 != by {
		F = 63
		goto e
	}
	if q&3 != 1 {
		goto aq
	}
	as = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if as != 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+20)) = as + -1
		ay = 0
		goto J
	}
aq:
	if A == 0 {
		goto ar
	}
	bz = 80
	*(*int32)(unsafe.Add(a, _consts[44])) = c + bz
ar:
	at = ar << 1 & (q << 29) >> 31 & 2147483647
	au = *(*int32)(unsafe.Add(a, uint32(b)+12))
	B = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(au))) = B
	av = 20541328
	if B == 20541400 {
		C = at
		D = av
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(B+-4))) = au
	C = at
	D = av
	goto c
G:
	aw = C
	goto H
S:
	aC = G
	goto T
W:
	bJ = *(*int32)(unsafe.Add(a, uint32(H)+12))
	if bJ == 0 {
		J = 0
		goto f
	}
	I = c + 96
as:
	g = *(*int32)(unsafe.Add(a, uint32(I)))
	if g == g {
		goto at
	}
	aH = g
au:
	*(*int32)(unsafe.Add(a, uint32(I))) = aH
	if g != g {
		goto as
	}
	aI = 0
	Fn12491(m, I, 1, aI)
	a = m.M
	J = aI
	goto f
at:
	aH = g + 1
	goto au
X:
	bL = *(*int32)(unsafe.Add(a, _consts[42]))
	if bL == 20541328 {
		goto av
	}
	bM = Fn12480(m, 20541328)
	a = m.M
av:
	aK = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bN = *(*int32)(unsafe.Add(a, _consts[43]))
	if aK&1073741823 != bN {
		Q = 63
		goto i
	}
	if s&3 != 1 {
		goto aw
	}
	aL = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if aL != 0 {
		*(*int32)(unsafe.Add(a, uint32(d)+20)) = aL + -1
		aR = 0
		goto ac
	}
aw:
	if K == 0 {
		goto ax
	}
	*(*int32)(unsafe.Add(a, _consts[44])) = c + 152
ax:
	aM = aK << 1 & (s << 29) >> 31 & 2147483647
	aN = *(*int32)(unsafe.Add(a, uint32(d)+12))
	L = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(aN))) = L
	aO = 20541328
	if L == 20541400 {
		N = aM
		O = aO
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(L+-4))) = aN
	N = aM
	O = aO
	goto g
Z:
	aP = N
	goto aa
ad:
	*(*int64)(unsafe.Add(a, uint32(l0+20))) = 1
	v = l0 + 12
	bY = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(v))) = bY & -2
	bZ = *(*int32)(unsafe.Add(a, uint32(p+24)))
	if bZ != 0 {
		goto ay
	}
	b0 = Fn5115(m)
	a = m.M
	b1 = *(*int32)(unsafe.Add(a, _consts[45]))
	if base.B2i32(b0 == b1) == 0 {
		goto m
	}
	b2 = *(*int32)(unsafe.Add(a, _consts[46]))
	if b2 == 0 {
		goto m
	}
ay:
	b3 = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(v))) = b3 | 4
m:
	b4 = *(*int32)(unsafe.Add(a, uint32(p)))
	a3 = -256
	X = b4 & a3
	Y = l0 + 12
	l = *(*int32)(unsafe.Add(a, uint32(Y)))
	if X == l&a3 {
		goto n
	}
	n = *(*int32)(unsafe.Add(a, uint32(Y)))
	b5 = base.B2i32(n == l)
	if n == l {
		goto az
	}
	a4 = n
aA:
	*(*int32)(unsafe.Add(a, uint32(Y))) = a4
	if n == l {
		goto n
	}
	a5 = l0 + 12
	w = n
aB:
	x = *(*int32)(unsafe.Add(a, uint32(a5)))
	if x == w {
		goto aC
	}
	a6 = x
aD:
	*(*int32)(unsafe.Add(a, uint32(a5))) = a6
	if x != w {
		w = x
		goto aB
	}
n:
	y = *(*int32)(unsafe.Add(a, uint32(b)))
	Z = y & 128
	b6 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	a7 = y & 15
	if a7 != 0 {
		goto aE
	}
	ab = 0
	ac = 0
o:
	ad = c + 68
aF:
	j = *(*int32)(unsafe.Add(a, uint32(ad)))
	if j == j {
		goto aG
	}
	bd = j
aH:
	*(*int32)(unsafe.Add(a, uint32(ad))) = bd
	if j != j {
		goto aF
	}
	if a7 == 0 {
		goto p
	}
	if Z == 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(ac)+80)) = 0
p:
	be = 0
	if b6 != 0 {
		goto aI
	}
	if -1 < j {
		ae = be
		goto q
	}
aI:
	Fn12491(m, ad, 1, Z^128)
	a = m.M
	ae = be
q:
	bf = ae
aJ:
	if bf != 0 {
		goto M
	}
	*(*int32)(unsafe.Add(a, _consts[39])) = bi
	m.G0 = o + 16
	return
ae:
	bQ = *(*int32)(unsafe.Add(a, _consts[42]))
	if bQ == 20541328 {
		goto aK
	}
	bR = Fn12480(m, 20541328)
	a = m.M
aK:
	aT = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bS = *(*int32)(unsafe.Add(a, _consts[43]))
	if aT&1073741823 != bS {
		W = 63
		goto l
	}
	if t&3 != 1 {
		goto aL
	}
	aU = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if aU != 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+20)) = aU + -1
		a0 = 0
		goto aj
	}
aL:
	if R == 0 {
		goto aM
	}
	bT = 80
	*(*int32)(unsafe.Add(a, _consts[44])) = c + bT
aM:
	aV = aT << 1 & (t << 29) >> 31 & 2147483647
	aW = *(*int32)(unsafe.Add(a, uint32(b)+12))
	S = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(aW))) = S
	aX = 20541328
	if S == 20541400 {
		T = aV
		U = aX
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(S+-4))) = aW
	T = aV
	U = aX
	goto j
ag:
	aY = T
	goto ah
an:
	Fn4734(m, 16892573, 16953150)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
am:
	Fn4734(m, 16892573, 16953426)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
al:
	Fn4734(m, 16892573, 16953118)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ak:
	Fn4734(m, 16893462, 16953909)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
az:
	a4 = l&255 | X
	goto aA
aC:
	a6 = w&255 | X
	goto aD
aE:
	b7 = *(*int32)(unsafe.Add(a, _consts[42]))
	if b7 == 20541328 {
		goto aN
	}
	b8 = Fn12480(m, 20541328)
	a = m.M
aN:
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	b9 = *(*int32)(unsafe.Add(a, _consts[43]))
	if a8&1073741823 != b9 {
		ae = 63
		goto q
	}
	if y&3 != 1 {
		goto aO
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if a9 != 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+20)) = a9 + -1
		bf = 0
		goto aJ
	}
aO:
	if Z == 0 {
		goto aP
	}
	ca = 80
	*(*int32)(unsafe.Add(a, _consts[44])) = c + ca
aP:
	ba = a8 << 1 & (y << 29) >> 31 & 2147483647
	bb = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aa = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(bb))) = aa
	bc = 20541328
	if aa == 20541400 {
		ab = ba
		ac = bc
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(aa+-4))) = bb
	ab = ba
	ac = bc
	goto o
aG:
	bd = ab
	goto aH
}
func Fn4385(m *base.Module, l0 int32) int32 {
	a := m.M
	var am, bJ, f, g, an, G, bK, q, ao, bL, bM, r, R, ap, bN, s int32
	var bO, aq, ar, as, S, at, au, bP, av, H, aw, ax, I, ay, bQ, t int32
	var bR, az, aA, aB, aC, bS, u, bT, bU, v, T, A, J, bV, aD, aE int32
	var U, bW, bX, bY, V, bZ, b0, aF, aG, b, b1, b2, j, b3, W, b4 int32
	var b5, b6, X, aH, b7, B, aI, aJ, Y, b8, K, aK, aL, c, aM, b9 int32
	var ca, C, aN, aO, L, N, cb, cc, aP, k, aQ, aR, aS, aT, Z, aU int32
	var cd, aV, ce, h, aW, aX, cf, w, aY, cg, aa, ch, ci, cj, ab, aZ int32
	var a0, ck, D, ac, a1, a2, O, a3, a4, a5, a6, ad, l, n, a7, a8 int32
	var cl, cm, a9, ba, bb, ae, bc, bd, be, bf, E, d, cn, x, P, bg int32
	var bh, co, o, cp, bi, cq, bj, bk, bl, bm, cr, cs, ct, cu, p, bn int32
	var bo, af, bp, cv, cw, bq, cx, ag, br, bs, i, cy, y, bt, cz, ah int32
	var cA, cB, cC, ai, bu, bv, cD, F, aj, bw, bx, Q, by, bz, bA, bB int32
	var ak, bC, bD, z, bE, bF, bG, al, bH, bI, e int32
	_, _, _, _, _ = bV, bW, b0, cq, cu
	am = 0
	bJ = m.G0
	f = bJ - 32
	m.G0 = f
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	an = Fn4386(m, l0, f+12)
	a = m.M
	if an&6 == 2 {
		e = am
		goto a
	}
	switch an {
	default:
	case 1:
		e = am
		goto a
	case 2:
		G = 16983107
		goto d
	case 3:
		goto D
	case 4:
		goto E
	case 5:
		goto F
	}
	aB = -1
	aC = f + 12
	bS = m.G0
	u = bS - 32
	m.G0 = u
	bT = *(*int32)(unsafe.Add(a, uint32(f+16)))
	bU = *(*int32)(unsafe.Add(a, uint32(f+20)))
	v = Fn4622(m, bT, bU)
	a = m.M
	if v != 0 {
		goto G
	}
	Fn4127(m)
	a = m.M
	T = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(u))) = T
	A = Fn3070(m, 16945859, u)
	a = m.M
	if A == 0 {
		goto H
	}
	J = 0
	bV = Fn4145(m, A, T, J)
	a = m.M
	aD = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aD {
		b = J
		goto b
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aE
	if aE != 0 {
		b = J
		goto b
	}
	Fn2144(m, A)
	a = m.M
	b = J
b:
	m.G0 = u + 32
	if b == 0 {
		e = aB
		goto a
	}
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+24)))
	if b1 != 1 {
		goto q
	}
	b2 = m.G0
	j = b2 - 16
	m.G0 = j
	b3 = *(*int32)(unsafe.Add(a, uint32(g+8)))
	W = *(*int32)(unsafe.Add(a, uint32(b3+3848)))
	if W != 0 {
		goto I
	}
	b4 = 0
	b5 = *(*int32)(unsafe.Add(a, _consts[47]))
	Fn4115(m, g, b5, 16844668)
	a = m.M
	c = b4
e:
	m.G0 = j + 16
	if c == 0 {
		goto c
	}
	aM = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if aM == 20198044 {
		goto r
	}
	b9 = Fn2627(m, aM, 20198044)
	a = m.M
	if b9 != 0 {
		goto r
	}
	Fn4147(m, 16960855, 833)
	a = m.M
	C = 0
J:
	aN = 0
	aO = 0
	L = *(*int32)(unsafe.Add(a, _consts[11]))
	N = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[48])))
	if N == aO {
		goto K
	}
	cb = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[48]))) = cb
	cc = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[49]))) = cc + -1
	Fn2197(m, N)
	a = m.M
	k = N
L:
	*(*int32)(unsafe.Add(a, uint32(k+12))) = 0
	aQ = *(*int32)(unsafe.Add(a, _consts[11]))
	aR = *(*int32)(unsafe.Add(a, uint32(aQ+3836)))
	aS = aR + 4
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	Z = k + -8
	*(*int32)(unsafe.Add(a, uint32(aT))) = Z
	aU = k + -4
	cd = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aT | cd&3
	*(*int32)(unsafe.Add(a, uint32(k+16))) = aN
	*(*int32)(unsafe.Add(a, uint32(k+8))) = aN
	aV = aQ + 3824
	ce = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = ce + 1
	*(*int32)(unsafe.Add(a, uint32(Z))) = aR
	*(*int32)(unsafe.Add(a, uint32(aS))) = Z
	h = k
M:
	if h != 0 {
		goto N
	}
	aW = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aW {
		goto i
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aX
	if aX != 0 {
		goto i
	}
	Fn2144(m, c)
	a = m.M
i:
	if C == 0 {
		goto c
	}
	z = C
j:
	bE = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bE {
		goto c
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bF
	if bF != 0 {
		goto c
	}
	Fn2144(m, z)
	a = m.M
c:
	bG = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < bG {
		e = aB
		goto a
	}
	al = -1
	bH = bG + al
	*(*int32)(unsafe.Add(a, uint32(b))) = bH
	if bH != 0 {
		e = al
		goto a
	}
	bI = al
O:
	Fn2144(m, b)
	a = m.M
	e = bI
a:
	m.G0 = f + 32
	return e
d:
	*(*int32)(unsafe.Add(a, uint32(f))) = l0
	bK = m.G0
	q = bK - 48
	m.G0 = q
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = f
	ao = q + 12
	Fn2994(m, ao)
	a = m.M
	bL = Fn3065(m, ao, G, f)
	a = m.M
	if -1 < bL {
		goto P
	}
	Fn2998(m, q+12)
	a = m.M
	r = 0
Q:
	m.G0 = q + 48
	if r == 0 {
		goto R
	}
	R = 0
	ap = *(*int32)(unsafe.Add(a, _consts[0]))
	bN = *(*int32)(unsafe.Add(a, _consts[50]))
	s = Fn4143(m, ap, bN, r, l0, R, R)
	a = m.M
	if s == R {
		goto k
	}
	bO = *(*int32)(unsafe.Add(a, uint32(s+4)))
	Fn4107(m, ap, bO, s)
	a = m.M
	aq = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aq {
		goto k
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ar
	if ar != 0 {
		goto k
	}
	Fn2144(m, s)
	a = m.M
k:
	as = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < as {
		e = -1
		goto a
	}
	S = -1
	at = as + S
	*(*int32)(unsafe.Add(a, uint32(r))) = at
	if at != 0 {
		e = S
		goto a
	}
	Fn2144(m, r)
	a = m.M
	e = S
	goto a
F:
	G = 16945859
	goto d
E:
	G = 16983138
	goto d
D:
	G = 16894884
	goto d
R:
	au = 0
	bP = *(*int32)(unsafe.Add(a, _consts[0]))
	av = bP + 88
	H = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(av))) = au
	if H == au {
		goto l
	}
	aw = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aw {
		goto l
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = ax
	if ax != 0 {
		goto l
	}
	Fn2144(m, H)
	a = m.M
l:
	I = 0
	ay = *(*int32)(unsafe.Add(a, _consts[0]))
	bQ = *(*int32)(unsafe.Add(a, _consts[50]))
	t = Fn4143(m, ay, bQ, I, l0, I, I)
	a = m.M
	if t == I {
		goto m
	}
	bR = *(*int32)(unsafe.Add(a, uint32(t+4)))
	Fn4107(m, ay, bR, t)
	a = m.M
	az = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < az {
		goto m
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aA
	if aA != 0 {
		goto m
	}
	Fn2144(m, t)
	a = m.M
m:
	e = -1
	goto a
P:
	bM = Fn3011(m, q+12)
	a = m.M
	r = bM
	goto Q
G:
	bX = *(*int32)(unsafe.Add(a, uint32(v+4)))
	if bX != 20157512 {
		goto S
	}
	b = v
	goto b
H:
	Fn4127(m)
	a = m.M
	U = 0
	bW = Fn4145(m, U, T, U)
	a = m.M
	b = U
	goto b
S:
	bY = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = bY
	V = 0
	bZ = *(*int32)(unsafe.Add(a, _consts[12]))
	b0 = Fn4103(m, bZ, 16801038, u+16)
	a = m.M
	aF = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aF {
		b = V
		goto b
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aG
	if aG != 0 {
		b = V
		goto b
	}
	Fn2144(m, v)
	a = m.M
	b = V
	goto b
q:
	ad = 0
	l = Fn4359(m, g, l0)
	a = m.M
	if l == ad {
		E = ad
		goto f
	}
	n = Fn2105(m, l)
	a = m.M
	a7 = 20277264
	a8 = Fn1855(m, n, a7)
	a = m.M
	if a8 != 0 {
		a9 = a8
		goto T
	}
	cl = Fn3776(m)
	a = m.M
	cm = Fn1807(m, n, a7, cl)
	a = m.M
	a9 = cm
T:
	if -1 < a9 {
		goto U
	}
	Fn4384(m, g, l0)
	a = m.M
	ba = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ba {
		E = ad
		goto f
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bb
	ae = 0
	if bb == ae {
		bf = ae
		goto s
	}
	E = ae
f:
	d = E
V:
	if d == 0 {
		goto c
	}
	cn = m.G0
	x = cn - 16
	m.G0 = x
	P = Fn3726(m, b, d, d)
	a = m.M
	if P != 0 {
		goto W
	}
	Fn4384(m, g, l0)
	a = m.M
	p = 0
n:
	m.G0 = x + 16
	if p == 0 {
		z = d
		goto j
	}
	bn = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bn {
		goto t
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bo
	if bo != 0 {
		goto t
	}
	Fn2144(m, p)
	a = m.M
t:
	af = *(*int32)(unsafe.Add(a, uint32(f)+28))
	if af == 0 {
		goto X
	}
	bp = Fn12685(m, af)
	a = m.M
	if -1 < bp {
		goto Y
	}
	cv = 0
	cw = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4116(m, cw, 16900328)
	a = m.M
	ag = cv
Z:
	if ag == 0 {
		z = d
		goto j
	}
	i = ag
u:
	cy = m.G0
	y = cy - 16
	m.G0 = y
	bt = Fn3052(m, 16966603)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = bt
	if bt != 0 {
		goto aa
	}
	Q = -1
o:
	m.G0 = y + 16
	by = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < by {
		goto v
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bz
	if bz != 0 {
		goto v
	}
	Fn2144(m, i)
	a = m.M
v:
	if Q != 0 {
		z = d
		goto j
	}
	bA = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bA {
		goto w
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bB
	if bB != 0 {
		goto w
	}
	Fn2144(m, d)
	a = m.M
w:
	ak = 1
	bC = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < bC {
		e = ak
		goto a
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = bD
	if bD != 0 {
		e = ak
		goto a
	}
	bI = ak
	goto O
I:
	b6 = Fn508(m, W, l0, j+12)
	a = m.M
	if b6 < 0 {
		goto g
	}
	X = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if X == 0 {
		goto h
	}
	aH = *(*int32)(unsafe.Add(a, uint32(X+4)))
	if aH == 20198044 {
		c = X
		goto e
	}
	b7 = Fn2627(m, aH, 20198044)
	a = m.M
	B = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if b7 != 0 {
		c = B
		goto e
	}
	if B == 0 {
		goto h
	}
	aI = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aI {
		goto h
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aJ
	if aJ != 0 {
		goto h
	}
	Fn2144(m, B)
	a = m.M
h:
	Y = Fn2091(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = Y
	if Y == 0 {
		goto g
	}
	b8 = Fn510(m, W, l0, Y)
	a = m.M
	K = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if b8 == 0 {
		c = K
		goto e
	}
	aK = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < aK {
		goto g
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = aL
	if aL != 0 {
		goto g
	}
	Fn2144(m, K)
	a = m.M
g:
	c = 0
	goto e
r:
	ca = *(*int32)(unsafe.Add(a, uint32(c+8)))
	C = ca
	goto J
N:
	cf = m.G0
	w = cf - 16
	m.G0 = w
	aY = Fn3052(m, 16966239)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = aY
	if aY != 0 {
		goto ab
	}
	O = -1
p:
	m.G0 = w + 16
	a3 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < a3 {
		goto x
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = a4
	if a4 != 0 {
		goto x
	}
	Fn2144(m, h)
	a = m.M
x:
	a5 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a5 {
		goto y
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a6
	if a6 != 0 {
		goto y
	}
	Fn2144(m, c)
	a = m.M
y:
	if O != 0 {
		goto i
	}
	goto q
ac:
	h = aO
	goto M
K:
	aP = Fn4220(m, 20187664)
	a = m.M
	if aP == 0 {
		goto ac
	}
	k = aP
	goto L
ab:
	cg = *(*int32)(unsafe.Add(a, _consts[11]))
	Fn3054(m, cg, w+12)
	a = m.M
	aa = *(*int32)(unsafe.Add(a, uint32(C+4)))
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(aa+87))))
	if ch&32 != 0 {
		goto ad
	}
	if aa == 20193232 {
		goto ae
	}
	ci = Fn2627(m, aa, 20193232)
	a = m.M
	if ci == 0 {
		goto af
	}
ae:
	cj = *(*int32)(unsafe.Add(a, _consts[12]))
	Fn4116(m, cj, 16792923)
	a = m.M
	D = -1
z:
	ac = *(*int32)(unsafe.Add(a, uint32(w)+12))
	a1 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < a1 {
		O = D
		goto p
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = a2
	if a2 != 0 {
		O = D
		goto p
	}
	Fn2144(m, ac)
	a = m.M
	O = D
	goto p
ad:
	ab = *(*int32)(unsafe.Add(a, uint32(w)+12))
	aZ = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < aZ {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = aZ + 1
ag:
	a0 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < a0 {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = a0 + 1
ah:
	ck = Fn1792(m, C, ab, h)
	a = m.M
	D = ck
	goto z
af:
	Fn4147(m, 16960634, 2799)
	a = m.M
	D = -1
	goto z
s:
	Fn2144(m, l)
	a = m.M
	E = bf
	goto f
U:
	bc = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bc {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = bc + 1
ai:
	bd = *(*int32)(unsafe.Add(a, uint32(l)))
	if !(bd <= 1073741823) {
		d = n
		goto V
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = be
	if be != 0 {
		E = n
		goto f
	}
	bf = n
	goto s
W:
	bg = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bg {
		goto A
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bh
	if bh != 0 {
		goto A
	}
	Fn2144(m, P)
	a = m.M
A:
	co = *(*int32)(unsafe.Add(a, uint32(g+8)))
	o = *(*int32)(unsafe.Add(a, uint32(co+3848)))
	if o != 0 {
		goto aj
	}
	cp = *(*int32)(unsafe.Add(a, _consts[47]))
	Fn4115(m, g, cp, 16844668)
	a = m.M
ak:
	bm = *(*int32)(unsafe.Add(a, uint32(g+88)))
	if bm == 0 {
		goto al
	}
	cr = *(*int32)(unsafe.Add(a, uint32(bm+4)))
	if cr != 0 {
		p = 0
		goto n
	}
al:
	*(*int32)(unsafe.Add(a, uint32(x))) = l0
	cs = 0
	ct = *(*int32)(unsafe.Add(a, _consts[50]))
	cu = Fn4108(m, g, ct, 16844694, x)
	a = m.M
	p = cs
	goto n
aj:
	bi = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bi {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = bi + 1
am:
	cq = Fn508(m, o, l0, x+12)
	a = m.M
	bj = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bj {
		goto B
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bk
	if bk != 0 {
		goto B
	}
	Fn2144(m, o)
	a = m.M
B:
	bl = *(*int32)(unsafe.Add(a, uint32(x)+12))
	if bl != 0 {
		p = bl
		goto n
	}
	goto ak
X:
	br = 20198636
	bs = *(*int32)(unsafe.Add(a, _consts[51]))
	if 1073741823 < bs {
		i = br
		goto u
	}
	*(*int32)(unsafe.Add(a, _consts[51])) = bs + 1
	i = br
	goto u
Y:
	bq = 0
	cx = Fn3050(m, af, bp, 1, bq, bq)
	a = m.M
	ag = cx
	goto Z
aa:
	cz = *(*int32)(unsafe.Add(a, _consts[11]))
	Fn3054(m, cz, y+12)
	a = m.M
	ah = *(*int32)(unsafe.Add(a, uint32(d+4)))
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(ah+87))))
	if cA&32 != 0 {
		goto an
	}
	if ah == 20193232 {
		goto ao
	}
	cB = Fn2627(m, ah, 20193232)
	a = m.M
	if cB == 0 {
		goto ap
	}
ao:
	cC = *(*int32)(unsafe.Add(a, _consts[12]))
	Fn4116(m, cC, 16792923)
	a = m.M
	F = -1
C:
	aj = *(*int32)(unsafe.Add(a, uint32(y)+12))
	bw = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < bw {
		Q = F
		goto o
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = bx
	if bx != 0 {
		Q = F
		goto o
	}
	Fn2144(m, aj)
	a = m.M
	Q = F
	goto o
an:
	ai = *(*int32)(unsafe.Add(a, uint32(y)+12))
	bu = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < bu {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = bu + 1
aq:
	bv = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bv {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = bv + 1
ar:
	cD = Fn1792(m, d, ai, i)
	a = m.M
	F = cD
	goto C
ap:
	Fn4147(m, 16960634, 2799)
	a = m.M
	F = -1
	goto C
}
func Fn4447(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bX, b, bY, bZ, b0, b1, ab, q, ac, ad, ae, r, af, ag, ah, s int32
	var ai, aj, ak, t, al, am, an, b2, b3, b4, b5, c, U, V, ao, ap int32
	var aq, W, ar, X, as, at, b6, au, av, aw, ax, u, e, v, b7, Y int32
	var b8, b9, ay, o, w, ca, az, aA, aB, aC, aD, j, aE, aF, cb, aG int32
	var aH, aI, cc, aJ, cd, x, f, aK, d, Z, aL, aM, ce, cf, aN, cg int32
	var aO, ch, aP, ci, aQ, y, aR, aS, aa, aT, g, aU, cj, ck, p, z int32
	var aV, cl, cm, cn, h, co, cp, cq, cr, cs, ct, cu, A, aW, aX, i int32
	var k, aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7, B, a8, a9, ba, C int32
	var bb, bc, bd, D, be, bf, bg, E, bh, bi, cv, cw, cx, cy, bj, F int32
	var bk, bl, bm, G, bn, bo, bp, H, bq, br, bs, I, bt, bu, bv, cz int32
	var l, cA, cB, cC, cD, bw, cE, cF, cG, cH, cI, cJ, J, bx, K, by int32
	var bz, bA, L, bB, bC, bD, N, bE, bF, bG, O, bH, bI, bJ, bK, bL int32
	var P, bM, bN, bO, Q, bP, bQ, bR, R, bS, bT, bU, S, bV, bW, n int32
	var T, cK, cL, cM, cN int64
	_, _ = b4, ct
	bX = m.G0
	b = bX - 48
	m.G0 = b
	T = 0
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l3
	bY = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(bY+87))))
	if bZ&16 != 0 {
		goto J
	}
	b0 = 0
	b1 = *(*int32)(unsafe.Add(a, _consts[12]))
	Fn4116(m, b1, 16902798)
	a = m.M
	ab = b + 16
	q = *(*int32)(unsafe.Add(a, uint32(ab)))
	if q == b0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = 0
	ac = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ac {
		goto f
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ad
	if ad != 0 {
		goto f
	}
	Fn2144(m, q)
	a = m.M
f:
	ae = b + 20
	r = *(*int32)(unsafe.Add(a, uint32(ae)))
	if r == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = 0
	af = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < af {
		goto g
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ag
	if ag != 0 {
		goto g
	}
	Fn2144(m, r)
	a = m.M
g:
	ah = b + 24
	s = *(*int32)(unsafe.Add(a, uint32(ah)))
	if s == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = 0
	ai = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ai {
		goto h
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aj
	if aj != 0 {
		goto h
	}
	Fn2144(m, s)
	a = m.M
h:
	ak = b + 28
	t = *(*int32)(unsafe.Add(a, uint32(ak)))
	if t == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = 0
	al = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < al {
		goto i
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = am
	if am != 0 {
		goto i
	}
	Fn2144(m, t)
	a = m.M
i:
	n = -1
b:
	m.G0 = b + 48
	return n
J:
	an = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < an {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = an + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	b2 = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(b2+87))))
	if b3&16 != 0 {
		goto L
	}
	b4 = Fn4136(m)
	a = m.M
	c = -1
M:
	if c < 0 {
		goto a
	}
	U = 0
	V = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if V < c {
		W = V
		goto B
	}
	if c <= -1 {
		goto N
	}
	W = c
B:
	ar = W - U
	if 1 <= ar {
		goto O
	}
	u = -1
P:
	if u < -1 {
		goto a
	}
	if u < 0 {
		goto Q
	}
	e = u + 1
	v = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if e != 0 {
		goto C
	}
	if c < v {
		goto C
	}
	b7 = Fn3182(m, l1)
	a = m.M
	f = b7
c:
	if f != 0 {
		d = f
		goto j
	}
a:
	bK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bK
	bL = b + 16
	P = *(*int32)(unsafe.Add(a, uint32(bL)))
	if P == bK {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(bL))) = 0
	bM = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bM {
		goto k
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bN
	if bN != 0 {
		goto k
	}
	Fn2144(m, P)
	a = m.M
k:
	bO = b + 20
	Q = *(*int32)(unsafe.Add(a, uint32(bO)))
	if Q == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(bO))) = 0
	bP = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bP {
		goto l
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bQ
	if bQ != 0 {
		goto l
	}
	Fn2144(m, Q)
	a = m.M
l:
	bR = b + 24
	R = *(*int32)(unsafe.Add(a, uint32(bR)))
	if R == 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(bR))) = 0
	bS = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bS {
		goto m
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bT
	if bT != 0 {
		goto m
	}
	Fn2144(m, R)
	a = m.M
m:
	bU = b + 28
	S = *(*int32)(unsafe.Add(a, uint32(bU)))
	if S == 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(bU))) = 0
	bV = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bV {
		goto n
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bW
	if bW != 0 {
		goto n
	}
	Fn2144(m, S)
	a = m.M
n:
	n = -1
	goto b
L:
	b5 = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	c = b5
	goto M
N:
	ao = V + c
	ap = 0
	if ap < ao {
		goto R
	}
	aq = ap
S:
	W = aq
	goto B
R:
	aq = ao
	goto S
O:
	X = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	as = int32(uint32(X)>>2) & 7
	if X&32 == 0 {
		goto T
	}
	if X&64 != 0 {
		goto U
	}
	at = 28
V:
	au = l1 + at
W:
	av = -1
	aw = Fn3112(m, au+as*U, as, ar, 46, -1)
	a = m.M
	if aw == av {
		goto X
	}
	ax = aw + U
Y:
	u = ax
	goto P
T:
	b6 = *(*int32)(unsafe.Add(a, uint32(l1+28)))
	au = b6
	goto W
U:
	at = 20
	goto V
X:
	ax = av
	goto Y
j:
	Z = 0
	aL = Fn3093(m, d, 16897990, Z)
	a = m.M
	if aL == Z {
		goto Z
	}
	g = aL
	aU = 17280664
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aU
	*(*int64)(unsafe.Add(a, uint32(b))) = 408021893165
	cj = 0
	ck = m.G0
	p = ck - 16
	m.G0 = p
	z = *(*int32)(unsafe.Add(a, _consts[0]))
	if g == cj {
		goto ab
	}
	h = Fn2167(m, g, 20297908)
	a = m.M
	if h != 0 {
		goto ac
	}
	i = 0
d:
	m.G0 = p + 16
	if i != 0 {
		goto ad
	}
	k = g
D:
	aY = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aY {
		goto E
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aZ
	if aZ != 0 {
		goto E
	}
	Fn2144(m, d)
	a = m.M
E:
	if k == 0 {
		goto a
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < a0 {
		goto a
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = a1
	if a1 != 0 {
		goto a
	}
	Fn2144(m, k)
	a = m.M
	goto a
Q:
	aK = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < aK {
		d = l1
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = aK + 1
	d = l1
	goto j
C:
	if e < 0 {
		goto ae
	}
	if c < v {
		goto af
	}
	Y = v
ag:
	if -1 < Y {
		goto ah
	}
ae:
	b8 = 0
	b9 = *(*int32)(unsafe.Add(a, _consts[14]))
	Fn4116(m, b9, 16929449)
	a = m.M
	f = b8
	goto c
ah:
	ay = 20275416
	if c < e {
		x = ay
		goto e
	}
	if v <= e {
		x = ay
		goto e
	}
	o = Y - e
	w = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	if w&64 == 0 {
		goto ai
	}
	if w&32 == 0 {
		goto aj
	}
	az = l1 + 20
ak:
	aA = az + e
	if o != 1 {
		goto al
	}
	aB = int32(*(*int8)(unsafe.Add(a, uint32(aA))))
	aC = aB & 255
	if aB < 0 {
		goto am
	}
	aD = aC*24 + 20302276
an:
	f = aD
	goto c
af:
	Y = c
	goto ag
e:
	f = x
	goto c
ai:
	aH = l1 + 28
	aI = int32(uint32(w)>>2) & 7
	if w&32 != 0 {
		aJ = aH
		goto ao
	}
	cc = *(*int32)(unsafe.Add(a, uint32(aH)))
	aJ = cc
ao:
	cd = Fn3056(m, aI, aJ+aI*e, o)
	a = m.M
	x = cd
	goto e
aj:
	ca = *(*int32)(unsafe.Add(a, uint32(l1+28)))
	az = ca
	goto ak
al:
	j = Fn3042(m, o, 127)
	a = m.M
	if j != 0 {
		goto ap
	}
	f = 0
	goto c
am:
	aD = aC<<5 + 20301252
	goto an
ap:
	aE = *(*int32)(unsafe.Add(a, uint32(j+16)))
	if aE&32 == 0 {
		goto aq
	}
	if aE&64 != 0 {
		goto ar
	}
	aF = 28
as:
	aG = j + aF
at:
	if o == 0 {
		x = j
		goto e
	}
	base.MemoryCopy(m, aG, aA, o)
	f = j
	goto c
aq:
	cb = *(*int32)(unsafe.Add(a, uint32(j+28)))
	aG = cb
	goto at
ar:
	aF = 20
	goto as
ad:
	a2 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a2 {
		goto F
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a3
	if a3 != 0 {
		goto F
	}
	Fn2144(m, d)
	a = m.M
F:
	a4 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a4 {
		goto G
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a5
	if a5 != 0 {
		goto G
	}
	Fn2144(m, g)
	a = m.M
G:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	a6 = Fn3114(m, l1, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = a6
	if a6 != 0 {
		goto au
	}
	a7 = b + 16
	B = *(*int32)(unsafe.Add(a, uint32(a7)))
	if B == 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(a7))) = 0
	a8 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < a8 {
		goto o
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = a9
	if a9 != 0 {
		goto o
	}
	Fn2144(m, B)
	a = m.M
o:
	ba = b + 20
	C = *(*int32)(unsafe.Add(a, uint32(ba)))
	if C == 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(ba))) = 0
	bb = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bb {
		goto p
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bc
	if bc != 0 {
		goto p
	}
	Fn2144(m, C)
	a = m.M
p:
	bd = b + 24
	D = *(*int32)(unsafe.Add(a, uint32(bd)))
	if D == 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(bd))) = 0
	be = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < be {
		goto q
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bf
	if bf != 0 {
		goto q
	}
	Fn2144(m, D)
	a = m.M
q:
	bg = b + 28
	E = *(*int32)(unsafe.Add(a, uint32(bg)))
	if E == 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(bg))) = 0
	bh = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bh {
		goto r
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bi
	if bi != 0 {
		goto r
	}
	Fn2144(m, E)
	a = m.M
r:
	n = -1
	goto b
Z:
	aM = 0
	ce = *(*int32)(unsafe.Add(a, _consts[52]))
	cf = *(*int32)(unsafe.Add(a, _consts[0]))
	aN = *(*int32)(unsafe.Add(a, uint32(cf+88)))
	if aN == aM {
		aO = aM
		goto av
	}
	cg = *(*int32)(unsafe.Add(a, uint32(aN+4)))
	aO = cg
av:
	ch = Fn4118(m, aO, ce)
	a = m.M
	if ch == 0 {
		k = Z
		goto D
	}
	aP = 0
	ci = *(*int32)(unsafe.Add(a, _consts[0]))
	aQ = ci + 88
	y = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aP
	if y == aP {
		goto s
	}
	aR = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aR {
		goto s
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aS
	if aS != 0 {
		goto s
	}
	Fn2144(m, y)
	a = m.M
s:
	aa = 0
	aT = Fn3093(m, d, 16933904, aa)
	a = m.M
	if aT == aa {
		k = aa
		goto D
	}
	g = aT
	aU = 17280672
	goto aa
ab:
	aV = *(*int32)(unsafe.Add(a, uint32(z+88)))
	if aV == 0 {
		goto aw
	}
	cl = *(*int32)(unsafe.Add(a, uint32(aV+4)))
	if cl != 0 {
		i = 0
		goto d
	}
aw:
	cm = 0
	cn = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4115(m, z, cn, 16920368)
	a = m.M
	i = cm
	goto d
ac:
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = b
	co = Fn2184(m, h)
	a = m.M
	if co != 0 {
		goto ax
	}
	cp = *(*int32)(unsafe.Add(a, uint32(h+4)))
	cq = *(*int32)(unsafe.Add(a, uint32(cp+12)))
	*(*int32)(unsafe.Add(a, uint32(p))) = cq
	cr = 0
	cs = *(*int32)(unsafe.Add(a, _consts[12]))
	ct = Fn4108(m, z, cs, 16927714, p)
	a = m.M
	A = cr
ay:
	aW = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aW {
		i = A
		goto d
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aX
	if aX != 0 {
		i = A
		goto d
	}
	Fn2144(m, h)
	a = m.M
	i = A
	goto d
ax:
	cu = Fn868(m, z, h, 16960420, b)
	a = m.M
	A = cu
	goto ay
au:
	if l2 == 0 {
		bJ = l1
		goto H
	}
	cv = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(cv+87))))
	if cw&16 != 0 {
		goto az
	}
	cx = 0
	cy = *(*int32)(unsafe.Add(a, _consts[12]))
	Fn4116(m, cy, 16902703)
	a = m.M
	bj = b + 16
	F = *(*int32)(unsafe.Add(a, uint32(bj)))
	if F == cx {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(bj))) = 0
	bk = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bk {
		goto t
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bl
	if bl != 0 {
		goto t
	}
	Fn2144(m, F)
	a = m.M
t:
	bm = b + 20
	G = *(*int32)(unsafe.Add(a, uint32(bm)))
	if G == 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(bm))) = 0
	bn = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bn {
		goto u
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bo
	if bo != 0 {
		goto u
	}
	Fn2144(m, G)
	a = m.M
u:
	bp = b + 24
	H = *(*int32)(unsafe.Add(a, uint32(bp)))
	if H == 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(bp))) = 0
	bq = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bq {
		goto v
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = br
	if br != 0 {
		goto v
	}
	Fn2144(m, H)
	a = m.M
v:
	bs = b + 28
	I = *(*int32)(unsafe.Add(a, uint32(bs)))
	if I == 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(bs))) = 0
	bt = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bt {
		goto w
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bu
	if bu != 0 {
		goto w
	}
	Fn2144(m, I)
	a = m.M
w:
	n = -1
	goto b
H:
	cK = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = cM
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bJ
	cN = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = cN
	n = 0
	goto b
az:
	bv = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < bv {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = bv + 1
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l2
	cz = 0
	l = *(*int32)(unsafe.Add(a, _consts[11]))
	cA = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[53])))
	if cA == cz {
		goto aB
	}
	cB = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[54])))
	cC = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[55])))
	cD = Fn3092(m, l2, cB, cC)
	a = m.M
	J = cD
I:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = J
	if J != 0 {
		bJ = l2
		goto H
	}
	bx = b + 16
	K = *(*int32)(unsafe.Add(a, uint32(bx)))
	if K == 0 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(bx))) = 0
	by = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < by {
		goto x
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bz
	if bz != 0 {
		goto x
	}
	Fn2144(m, K)
	a = m.M
x:
	bA = b + 20
	L = *(*int32)(unsafe.Add(a, uint32(bA)))
	if L == 0 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(bA))) = 0
	bB = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bB {
		goto y
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bC
	if bC != 0 {
		goto y
	}
	Fn2144(m, L)
	a = m.M
y:
	bD = b + 24
	N = *(*int32)(unsafe.Add(a, uint32(bD)))
	if N == 0 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(bD))) = 0
	bE = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bE {
		goto z
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bF
	if bF != 0 {
		goto z
	}
	Fn2144(m, N)
	a = m.M
z:
	bG = b + 28
	O = *(*int32)(unsafe.Add(a, uint32(bG)))
	if O == 0 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(bG))) = 0
	bH = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bH {
		goto A
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bI
	if bI != 0 {
		goto A
	}
	Fn2144(m, O)
	a = m.M
A:
	n = -1
	goto b
aB:
	bw = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[56])))
	if bw != 0 {
		cE = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[55])))
		cF = Fn3093(m, l2, bw, cE)
		a = m.M
		J = cF
		goto I
	}
	cG = Fn4789(m, l)
	a = m.M
	cH = *(*int32)(unsafe.Add(a, uint32(cG+76)))
	cI = Fn3094(m, cH)
	a = m.M
	cJ = Fn3090(m, l2, cI, 0)
	a = m.M
	J = cJ
	goto I
}
func Fn4634(m *base.Module, l0 int32) int32 {
	a := m.M
	var aY, e, J, l, n, aZ, K, a0, L, f, N, O, P, o, Q, a1 int32
	var a2, g, c, R, S, T, U, a3, V, h, W, X, Y, Z, b, p int32
	var aa, i, a4, q, ab, r, ac, ad, s, a5, ae, a6, af, ag, ah, ai int32
	var aj, t, ak, u, v, a7, al, a8, am, an, ao, ap, w, aq, x, ar int32
	var as, y, j, a9, at, au, ba, av, bb, aw, bc, ax, z, ay, A, az int32
	var aA, B, bd, aB, be, aC, aD, aE, aF, aG, aH, C, aI, D, E, bf int32
	var aJ, bg, aK, aL, aM, aN, F, aO, G, aP, aQ, H, k, bh, aR, aS int32
	var bi, aT, bj, aU, bk, aV, I, bl, aW, aX, bm, bn, d int32
	aY = m.G0
	e = aY - 16
	m.G0 = e
	J = Fn4618(m, 4, l0)
	a = m.M
	if J == 0 {
		goto n
	}
	l = *(*int32)(unsafe.Add(a, uint32(J)))
	if l == -2147483648 {
		goto o
	}
	if l != -1 {
		f = l
		goto p
	}
n:
	n = 0
	aZ = *(*int32)(unsafe.Add(a, _consts[0]))
	K = *(*int32)(unsafe.Add(a, uint32(aZ+88)))
	if K == n {
		L = n
		goto q
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(K+4)))
	L = a0
q:
	if L != 0 {
		d = n
		goto a
	}
	f = -1
p:
	N = 0
	O = 31
	P = f >> (uint(O) % 32)
	o = f ^ P - P
	Q = o + -1
	a1 = int32(*(*uint8)(unsafe.Add(a, _consts[57])))
	a2 = base.I32_div_u_s(a1, int32(15))
	g = a2 & 255
	c = base.I32_div_s(Q, g)
	R = c + 1
	S = e + 12
	T = 0
	if T < R {
		goto r
	}
	U = 0
	a3 = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4116(m, a3, 16908101)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(S))) = U
	b = U
s:
	if b == 0 {
		d = N
		goto a
	}
	p = c * g
	aa = Q - p
	i = *(*int32)(unsafe.Add(a, uint32(e)+12))
	a4 = int32(*(*uint8)(unsafe.Add(a, _consts[58])))
	if a4 != 4 {
		goto t
	}
	if c < 1 {
		goto u
	}
	q = 0
v:
	ab = 0
	r = ab
	ac = g
	ad = ab
w:
	s = Fn4618(m, 2, l0)
	a = m.M
	if s == 0 {
		goto b
	}
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(s+1))))
	ae = base.I32_extend16_s(a5 << 8)
	if ae < 0 {
		goto b
	}
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	af = int32(int64((ae|a6)&65535<<(uint(r)%32)) + int64(ad))
	ag = ac + -1
	if ag != 0 {
		r = r + 15
		ac = ag
		ad = af
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(i+q<<2))) = af
	ah = q + 1
	if ah != c {
		q = ah
		goto v
	}
u:
	ai = 0
	if aa < ai {
		ap = ai
		goto e
	}
	aj = 0
	t = o - p
	ak = aj
	u = aj
x:
	v = Fn4618(m, 2, l0)
	a = m.M
	if v == 0 {
		goto b
	}
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(v+1))))
	al = a7 << 8
	if base.I32_extend16_s(al) < 0 {
		goto b
	}
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	am = al | a8
	if t != 1 {
		goto f
	}
	if am&65535 != 0 {
		goto f
	}
	I = 17036540
g:
	bl = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4116(m, bl, I)
	a = m.M
h:
	if b == 0 {
		goto d
	}
	aW = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aW {
		goto d
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = aX
	if aX != 0 {
		goto d
	}
	Fn2144(m, b)
	a = m.M
d:
	d = N
a:
	m.G0 = e + 16
	return d
o:
	bm = 0
	bn = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4116(m, bn, 17032764)
	a = m.M
	d = bm
	goto a
r:
	V = 0
	h = Fn1646(m, R)
	a = m.M
	if h == V {
		Y = T
		Z = V
		goto y
	}
	if int32(uint32(f)>>(uint(O)%32)) == 0 {
		goto z
	}
	W = h + 8
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(W))) = 2 - X&3 | X&-8
z:
	Y = h + 12
	Z = h
y:
	*(*int32)(unsafe.Add(a, uint32(S))) = Y
	b = Z
	goto s
i:
	I = 17030403
	goto g
t:
	if c < 1 {
		goto A
	}
	z = 0
B:
	ay = 0
	A = ay
	az = g
	aA = ay
C:
	B = Fn4618(m, 2, l0)
	a = m.M
	if B == 0 {
		goto c
	}
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(B+1))))
	aB = base.I32_extend16_s(bd << 8)
	if aB < 0 {
		goto c
	}
	be = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	aC = int32(int64(aA) + int64((aB|be)<<(uint(A)%32)))
	aD = az + -1
	if aD != 0 {
		A = A + 15
		az = aD
		aA = aC
		goto C
	}
	aE = 1
	*(*uint16)(unsafe.Add(a, uint32(i+z<<(uint(aE)%32)))) = uint16(aC)
	aF = z + aE
	if aF != c {
		z = aF
		goto B
	}
A:
	aG = 0
	if aa < aG {
		aN = aG
		goto j
	}
	aH = 0
	C = o - p
	aI = aH
	D = aH
D:
	E = Fn4618(m, 2, l0)
	a = m.M
	if E == 0 {
		goto c
	}
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(E+1))))
	aJ = bf << 8
	if base.I32_extend16_s(aJ) < 0 {
		goto c
	}
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	aK = (aJ | bg) & 65535
	if C != 1 {
		goto k
	}
	if aK != 0 {
		goto k
	}
	I = 17036540
	goto g
b:
	av = 0
	bb = *(*int32)(unsafe.Add(a, _consts[0]))
	aw = *(*int32)(unsafe.Add(a, uint32(bb+88)))
	if aw == av {
		ax = av
		goto E
	}
	bc = *(*int32)(unsafe.Add(a, uint32(aw+4)))
	ax = bc
E:
	if ax == 0 {
		goto i
	}
	goto h
e:
	*(*int32)(unsafe.Add(a, uint32(i+c<<2))) = ap
	w = b + 8
	aq = *(*int32)(unsafe.Add(a, uint32(w)))
	x = int32(uint32(aq) >> 3)
	if x == 0 {
		goto l
	}
	ar = 3
	as = x << 2
	y = x<<(uint(ar)%32) | aq&ar
	j = 0
F:
	a9 = *(*int32)(unsafe.Add(a, uint32(w+as+j)))
	if a9 != 0 {
		goto G
	}
	at = j + -4
	if as+at != 0 {
		y = y + -8
		j = at
		goto F
	}
	au = 1
H:
	*(*int32)(unsafe.Add(a, uint32(w))) = au
l:
	ba = Fn1662(m, b)
	a = m.M
	d = ba
	goto a
I:
	ap = an
	goto e
f:
	an = int32(int64(base.I32_extend16_s(am)<<(uint(u)%32)) + int64(ak))
	ao = t + -1
	if ao != 0 {
		t = ao
		ak = an
		u = u + 15
		goto x
	}
	goto I
G:
	if j == 0 {
		goto l
	}
	au = y
	goto H
c:
	aT = 0
	bj = *(*int32)(unsafe.Add(a, _consts[0]))
	aU = *(*int32)(unsafe.Add(a, uint32(bj+88)))
	if aU == aT {
		aV = aT
		goto J
	}
	bk = *(*int32)(unsafe.Add(a, uint32(aU+4)))
	aV = bk
J:
	if aV != 0 {
		goto h
	}
	goto i
j:
	*(*uint16)(unsafe.Add(a, uint32(i+c<<1))) = uint16(aN)
	F = b + 8
	aO = *(*int32)(unsafe.Add(a, uint32(F)))
	G = int32(uint32(aO) >> 3)
	if G == 0 {
		goto m
	}
	aP = 3
	aQ = G << 2
	H = G<<(uint(aP)%32) | aO&aP
	k = 0
K:
	bh = *(*int32)(unsafe.Add(a, uint32(F+aQ+k)))
	if bh != 0 {
		goto L
	}
	aR = k + -4
	if aQ+aR != 0 {
		H = H + -8
		k = aR
		goto K
	}
	aS = 1
M:
	*(*int32)(unsafe.Add(a, uint32(F))) = aS
m:
	bi = Fn1662(m, b)
	a = m.M
	d = bi
	goto a
N:
	aN = aL
	goto j
k:
	aL = int32(int64(aI) + int64(aK<<(uint(D)%32)))
	aM = C + -1
	if aM != 0 {
		C = aM
		aI = aL
		D = D + 15
		goto D
	}
	goto N
L:
	if k == 0 {
		goto m
	}
	aS = H
	goto M
}
func Fn4720(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var am, b, an, z, ao, g, ap, aq, ar, as, at, A, au, av, aw, o int32
	var j, ax, p, ay, B, C, k, az, aA, aB, D, E, F, G, H, aC int32
	var I, J, d, aD, q, aE, f, h, K, l, i, aF, aG, L, N, O int32
	var aH, aI, aJ, P, Q, R, S, T, aK, aL, U, aM, aN, V, W, r int32
	var aO, aP, X, aQ, aR, c, aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1 int32
	var a2, a3, a4, a5, Y, Z, aa, ab, a6, e, a7, n, a8, a9, ba, bb int32
	var ac, bc, bd, be, s, bf, bg, bh, t, bi, bj, bk, u, v, w, x int32
	var bl, ad, ae, bm, af, y, bn, ag, ah, ai, bo, bp, aj, ak, al int64
	_ = at
	am = m.G0
	b = am - 48
	m.G0 = b
	an = *(*int32)(unsafe.Add(a, _consts[59]))
	if an == 0 {
		goto k
	}
	D = 16947033
	E = 16920751
	F = 1
	G = 0
l:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = G
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(l0))) = F
a:
	m.G0 = b + 48
	return
m:
	Fn4757(m, b+16, 0, b+44)
	a = m.M
	H = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if H != 0 {
		t = H
		goto b
	}
	aC = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(aC+3664))) = 1
	I = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(I+3672))) = 1
	*(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[60]))) = 955
	J = 16
	d = b + J
	aD = *(*int32)(unsafe.Add(a, uint32(b)+44))
	q = aD + 4136
	aE = m.G0
	f = aE - J
	m.G0 = f
	Fn4467(m, q)
	a = m.M
	h = 17280724
n:
	K = *(*int32)(unsafe.Add(a, uint32(h+-32)))
	l = l2 + K
	i = q + K
	aF = *(*int32)(unsafe.Add(a, uint32(h+-28)))
	switch aF {
	default:
	case 2:
		goto o
	case 4, 5, 6, 7, 8, 9:
		goto p
	case 10, 11:
		goto q
	case 12:
		goto r
	}
	aL = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(i))) = aL
c:
	aN = *(*int32)(unsafe.Add(a, uint32(h)))
	if aN != 0 {
		h = h + 36
		goto n
	}
	ah = 0
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = ah
	*(*int64)(unsafe.Add(a, uint32(d))) = ah
f:
	m.G0 = f + 16
	V = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if V != 0 {
		t = V
		goto b
	}
	W = b + 16
	r = *(*int32)(unsafe.Add(a, uint32(b)+44))
	aO = *(*int32)(unsafe.Add(a, _consts[61]))
	if r != aO {
		goto s
	}
	aP = *(*int32)(unsafe.Add(a, uint32(r+3720)))
	*(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[62]))) = r
s:
	ai = 0
	*(*int64)(unsafe.Add(a, uint32(W)+8)) = ai
	*(*int64)(unsafe.Add(a, uint32(W))) = ai
	X = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if X != 0 {
		t = X
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = 8589934592
	aQ = 0
	aR = *(*int32)(unsafe.Add(a, _consts[63]))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aR
	bo = *(*int64)(unsafe.Add(a, _consts[64]))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bo
	bp = *(*int64)(unsafe.Add(a, _consts[65]))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bp
	c = *(*int32)(unsafe.Add(a, uint32(b)+44))
	aS = *(*int32)(unsafe.Add(a, uint32(b+16)))
	if aS == aQ {
		goto t
	}
	aT = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[66]))) = aT | 32
u:
	aV = *(*int32)(unsafe.Add(a, uint32(b+20)))
	if aV == 0 {
		goto v
	}
	aW = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[66]))) = aW | 32768
v:
	aX = *(*int32)(unsafe.Add(a, uint32(b+24)))
	if aX == 0 {
		goto w
	}
	aY = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[66]))) = aY | 65536
w:
	aZ = *(*int32)(unsafe.Add(a, uint32(b+28)))
	if aZ == 0 {
		goto x
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[66]))) = a0 | 1024
x:
	a1 = *(*int32)(unsafe.Add(a, uint32(b+32)))
	if a1 == 0 {
		goto y
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[66]))) = a2 | 2048
y:
	a3 = *(*int32)(unsafe.Add(a, uint32(b+36)))
	if a3 == 0 {
		goto z
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[66]))) = a4 | 256
z:
	a5 = *(*int32)(unsafe.Add(a, uint32(b+40)))
	if uint32(a5) < 3 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 16912087
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 16839014
	*(*int32)(unsafe.Add(a, uint32(b))) = 1
g:
	Y = *(*int32)(unsafe.Add(a, uint32(b)))
	if Y != 0 {
		s = Y
		goto d
	}
	ak = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ak
	*(*int64)(unsafe.Add(a, uint32(b))) = ak
	Z = *(*int32)(unsafe.Add(a, uint32(b)))
	if Z != 0 {
		s = Z
		goto d
	}
	Fn5155(m, b)
	a = m.M
	aa = *(*int32)(unsafe.Add(a, uint32(b)))
	if aa != 0 {
		s = aa
		goto d
	}
	ab = 1
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	e = Fn4780(m, a6, ab)
	a = m.M
	if e != 0 {
		goto B
	}
	u = 16955753
	v = 16865799
	w = 0
	x = ab
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = w
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(l0))) = x
	goto a
k:
	Fn4479(m, b+16, l2, 20243040)
	a = m.M
	z = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if z != 0 {
		k = z
		goto e
	}
	*(*int64)(unsafe.Add(a, _consts[67])) = 0
	ao = m.G0
	g = ao - 16
	m.G0 = g
	ap = int32(*(*uint8)(unsafe.Add(a, _consts[68])))
	if ap != 0 {
		goto C
	}
	aq = 1
	*(*uint8)(unsafe.Add(a, _consts[68])) = uint8(aq)
	ar = Fn52(m)
	a = m.M
	as = Fn4256(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = as
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = ar
	*(*int32)(unsafe.Add(a, uint32(g))) = 17001846
	at = Fn4663(m, 20537056, 300, 16847961, g)
	a = m.M
C:
	m.G0 = g + 16
	Fn4903(m, b, l2)
	a = m.M
	bl = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bl
	ad = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ad
	A = base.I32_wrap_i64(ad)
	if A != 0 {
		k = A
		goto e
	}
	au = *(*int32)(unsafe.Add(a, _consts[69]))
	if au == 0 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 16947070
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 16795567
	*(*int32)(unsafe.Add(a, uint32(b))) = 1
i:
	bm = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bm
	af = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = af
	B = base.I32_wrap_i64(af)
	if B != 0 {
		k = B
		goto e
	}
	y = 0
	*(*int64)(unsafe.Add(a, uint32(b))) = y
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = y
	*(*int64)(unsafe.Add(a, _consts[70])) = y
	bn = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bn
	ag = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ag
	C = base.I32_wrap_i64(ag)
	if C == 0 {
		goto m
	}
	k = C
e:
	az = *(*int32)(unsafe.Add(a, uint32(b)+28))
	aA = *(*int32)(unsafe.Add(a, uint32(b)+24))
	aB = *(*int32)(unsafe.Add(a, uint32(b)+20))
	D = aA
	E = aB
	F = k
	G = az
	goto l
D:
	av = 0
	aw = *(*int32)(unsafe.Add(a, _consts[71]))
	o = av
E:
	j = o + 8
	ax = *(*int32)(unsafe.Add(a, uint32(aw+o)))
	if ax != 0 {
		o = j
		goto E
	}
	p = Fn2338(m, j)
	a = m.M
	if p == 0 {
		Fn4457(m, b)
		a = m.M
		goto i
	}
	if j == 0 {
		goto F
	}
	ay = *(*int32)(unsafe.Add(a, _consts[71]))
	base.MemoryCopy(m, p, ay, j)
F:
	ae = 0
	*(*int64)(unsafe.Add(a, uint32(b))) = ae
	*(*int32)(unsafe.Add(a, _consts[69])) = p
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ae
	goto i
b:
	bi = *(*int32)(unsafe.Add(a, uint32(b)+28))
	bj = *(*int32)(unsafe.Add(a, uint32(b)+24))
	bk = *(*int32)(unsafe.Add(a, uint32(b)+20))
	u = bj
	v = bk
	w = bi
	x = t
	goto h
j:
	aM = *(*int32)(unsafe.Add(a, uint32(i)))
	Fn2361(m, aM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i))) = U
	goto c
p:
	base.Wasm_trap_unreachable()
	for {
	}
r:
	aK = Fn4462(m, i, l, 0)
	a = m.M
	if -1 < aK {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 16952822
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 16783067
	*(*int32)(unsafe.Add(a, uint32(d))) = 1
	goto f
q:
	L = *(*int32)(unsafe.Add(a, uint32(l)))
	N = 0
	Fn4718(m, f, q, N)
	a = m.M
	O = *(*int32)(unsafe.Add(a, uint32(f)))
	if O == N {
		goto G
	}
	aH = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aI = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aJ = *(*int32)(unsafe.Add(a, uint32(f)+4))
	Q = aH
	R = aI
	S = aJ
	T = O
H:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = Q
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = R
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = S
	*(*int32)(unsafe.Add(a, uint32(d))) = T
	goto f
o:
	aG = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(i))) = aG
	goto c
G:
	if L == 0 {
		U = 0
		goto j
	}
	P = Fn2366(m, L)
	a = m.M
	if P != 0 {
		U = P
		goto j
	}
	Q = 0
	R = 16952822
	S = 16902907
	T = 1
	goto H
t:
	aU = *(*int32)(unsafe.Add(a, uint32(b+36)))
	if aU != 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 16844781
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 16839014
	*(*int32)(unsafe.Add(a, uint32(b))) = 1
	goto g
A:
	aj = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aj
	*(*int64)(unsafe.Add(a, uint32(b))) = aj
	goto g
d:
	bf = *(*int32)(unsafe.Add(a, uint32(b)+12))
	bg = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bh = *(*int32)(unsafe.Add(a, uint32(b)+4))
	u = bg
	v = bh
	w = bf
	x = s
	goto h
B:
	*(*int32)(unsafe.Add(a, _consts[72])) = e
	a7 = Fn5115(m)
	a = m.M
	n = e + 16
	a8 = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = a8 | 2
	*(*int32)(unsafe.Add(a, uint32(e+108))) = a7
	a9 = *(*int32)(unsafe.Add(a, _consts[73]))
	if a9 != 0 {
		goto I
	}
	*(*int32)(unsafe.Add(a, _consts[73])) = e
	ba = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = ba | 8
I:
	bb = *(*int32)(unsafe.Add(a, uint32(e+8)))
	Fn4264(m, bb)
	a = m.M
	Fn4816(m, e)
	a = m.M
	Fn4263(m, e, 1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	Fn4732(m, b+16, e)
	a = m.M
	ac = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if ac != 0 {
		bc = *(*int32)(unsafe.Add(a, uint32(b)+24))
		bd = *(*int32)(unsafe.Add(a, uint32(b)+20))
		be = *(*int32)(unsafe.Add(a, uint32(b)+28))
		*(*int32)(unsafe.Add(a, uint32(l0)+12)) = be
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = bc
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bd
		*(*int32)(unsafe.Add(a, uint32(l0))) = ac
		goto a
	}
	al = 0
	*(*int64)(unsafe.Add(a, uint32(l0))) = al
	*(*int32)(unsafe.Add(a, _consts[74])) = 1
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = al
	goto a
}
func Fn4724(m *base.Module) int32 {
	a := m.M
	var aS, r, aT, H, aU, aV, aW, aX, l, aY, s, aZ, a0, a1, t, a2 int32
	var f, a3, X, a4, u, a5, b, v, a6, I, Y, Z, a7, a8, J, a9 int32
	var h, K, aa, ba, ab, bb, w, L, N, x, bc, ac, O, ad, bd, g int32
	var y, be, ae, af, n, i, bf, ag, bg, z, P, d, ah, bh, bi, ai int32
	var bj, bk, bl, aj, ak, al, A, am, an, B, ao, ap, bm, C, bn, bo int32
	var bp, aq, bq, Q, R, br, ar, bs, bt, bu, D, bv, as, bw, bx, at int32
	var by, bz, bA, bB, bC, bD, bE, bF, au, bG, av, S, T, bH, o, bI int32
	var aw, bJ, bK, ax, E, ay, az, aA, bL, bM, e, bN, bO, bP, bQ, bR int32
	var bS, bT, c, bU, bV, bW, U, bX, bY, bZ, V, aB, b0, aC, aD, aE int32
	var aF, b1, aG, b2, F, b3, aH, aI, aJ, p, j, b4, aK, b5, W, aL int32
	var b6, aM, b7, G, b8, aN, aO, aP, q, k, b9, aQ, ca, cb, cc, cd int32
	var ce, cf, aR int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = ba, bc, be, bf, bl, bq, by, bA, bD, bK, bL, bT, bZ, b0, b2, b3
	_, _, _, _, _, _, _, _ = b4, b5, b6, b7, b8, b9, cc, ce
	aS = *(*int32)(unsafe.Add(a, _consts[59]))
	if aS == 0 {
		return 0
	}
	r = *(*int32)(unsafe.Add(a, _consts[72]))
	aT = *(*int32)(unsafe.Add(a, _consts[61]))
	H = *(*int32)(unsafe.Add(a, _consts[0]))
	aU = Fn5115(m)
	a = m.M
	aV = *(*int32)(unsafe.Add(a, _consts[45]))
	if base.B2i32(aU == aV) == 0 {
		goto q
	}
	if H != r {
		t = r
		goto g
	}
	b = r
a:
	v = b + 8
	a6 = *(*int32)(unsafe.Add(a, uint32(v)))
	I = 1
	*(*int32)(unsafe.Add(a, uint32(a6+3676))) = I
	Fn4725(m, b, I)
	a = m.M
	Y = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(Y+3724))) = b
	Z = b + 108
	a7 = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(Y+3728))) = a7
	*(*int32)(unsafe.Add(a, _consts[67])) = b
	a8 = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, _consts[75])) = a8
	*(*int64)(unsafe.Add(a, _consts[74])) = 0
	J = *(*int32)(unsafe.Add(a, uint32(v)))
	a9 = *(*int32)(unsafe.Add(a, uint32(J+3720)))
	h = a9 + 920
	K = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if K != 0 {
		goto r
	}
	aa = I
s:
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(aa)
	if K == 0 {
		goto t
	}
	ba = Fn4595(m, h, -1, 0)
	a = m.M
t:
	ab = *(*int32)(unsafe.Add(a, uint32(J+3696)))
	if ab != b {
		w = ab
		goto u
	}
	bb = *(*int32)(unsafe.Add(a, uint32(b+4)))
	w = bb
u:
	L = *(*int32)(unsafe.Add(a, uint32(b+4)))
	N = *(*int32)(unsafe.Add(a, uint32(b)))
	if N == 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(N+4))) = L
v:
	if L == 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = N
w:
	*(*int64)(unsafe.Add(a, uint32(b))) = 0
	*(*int32)(unsafe.Add(a, uint32(J+3696))) = b
	x = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	bc = base.B2i32(x == 1)
	if x == 1 {
		goto x
	}
	ac = x
y:
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(ac)
	if x == 1 {
		goto z
	}
	Fn4611(m, h)
	a = m.M
z:
	if w == 0 {
		goto A
	}
	O = w
B:
	*(*int32)(unsafe.Add(a, uint32(O+32))) = 3
	ad = *(*int32)(unsafe.Add(a, uint32(O+4)))
	if ad != 0 {
		O = ad
		goto B
	}
A:
	bd = *(*int32)(unsafe.Add(a, uint32(v)))
	g = bd + 20
	y = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	be = base.B2i32(y == 1)
	if y == 1 {
		goto C
	}
	ae = y
D:
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(ae)
	if y == 1 {
		goto h
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if af&1 == 0 {
		goto i
	}
	n = af
E:
	if n&2 == 0 {
		goto F
	}
	Fn4674(m, g, 1904, g)
	a = m.M
h:
	Fn4794(m, w, 0)
	a = m.M
	bg = Fn4726(m)
	a = m.M
	z = 20244228
	P = 1
G:
	d = *(*int32)(unsafe.Add(a, uint32(z+4)))
	*(*int64)(unsafe.Add(a, uint32(z))) = 0
	if d == 0 {
		goto j
	}
	if d == 20198636 {
		goto j
	}
	ah = *(*int32)(unsafe.Add(a, _consts[76]))
	if ah == 0 {
		goto k
	}
	bh = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if bh != 20189268 {
		goto k
	}
	bi = Fn2162(m, d, ah, 2)
	a = m.M
	if bi == 1 {
		goto b
	}
k:
	ai = *(*int32)(unsafe.Add(a, _consts[77]))
	if ai == 0 {
		goto l
	}
	bj = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if bj != 20189268 {
		goto l
	}
	bk = Fn2162(m, d, ai, 2)
	a = m.M
	if bk == 1 {
		goto b
	}
l:
	bl = Fn4742(m, P, 0)
	a = m.M
b:
	aj = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aj {
		goto c
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ak
	if ak != 0 {
		goto c
	}
	Fn2144(m, d)
	a = m.M
c:
	al = P + 1
	if al != 65 {
		z = z + 8
		P = al
		goto G
	}
	A = *(*int32)(unsafe.Add(a, _consts[76]))
	if A == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[76])) = 0
	am = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < am {
		goto d
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = an
	if an != 0 {
		goto d
	}
	Fn2144(m, A)
	a = m.M
d:
	B = *(*int32)(unsafe.Add(a, _consts[77]))
	if B == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, _consts[77])) = 0
	ao = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ao {
		goto e
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = ap
	if ap != 0 {
		goto e
	}
	Fn2144(m, B)
	a = m.M
e:
	bm = 0
	C = *(*int32)(unsafe.Add(a, _consts[0]))
	bn = *(*int32)(unsafe.Add(a, uint32(C+8)))
	bo = *(*int32)(unsafe.Add(a, uint32(bn+3732)))
	if bo == bm {
		goto H
	}
	bp = Fn4110(m, C)
	a = m.M
	aq = 2
	bq = Fn4207(m, C, aq, aq)
	a = m.M
	Fn4100(m, C, bp)
	a = m.M
H:
	Q = b + 8
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	br = Fn4789(m, R)
	a = m.M
	ar = *(*int32)(unsafe.Add(a, uint32(br+152)))
	bs = Fn5014(m, R, 16928761, ar)
	a = m.M
	if -1 < bs {
		goto I
	}
	Fn4119(m, 16928724, 0)
	a = m.M
I:
	bt = Fn5014(m, R, 16837738, ar)
	a = m.M
	if -1 < bt {
		goto J
	}
	Fn4119(m, 16837701, 0)
	a = m.M
J:
	Fn4727(m, b)
	a = m.M
	bu = Fn4726(m)
	a = m.M
	Fn5175(m)
	a = m.M
	D = *(*int32)(unsafe.Add(a, uint32(Q)))
	bv = Fn4789(m, D)
	a = m.M
	as = *(*int32)(unsafe.Add(a, uint32(bv+152)))
	bw = Fn5014(m, D, 16899253, as)
	a = m.M
	if -1 < bw {
		goto K
	}
	Fn4119(m, 16899216, 0)
	a = m.M
K:
	bx = Fn5014(m, D, 16844892, as)
	a = m.M
	if -1 < bx {
		goto L
	}
	Fn4119(m, 16844736, 0)
	a = m.M
L:
	Fn4412(m, D)
	a = m.M
	at = 0
	by = 1928
	bz = *(*int32)(unsafe.Add(a, _consts[78]))
	Fn4343(m, bz)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[78])) = at
	bA = 1916
	bB = *(*int32)(unsafe.Add(a, _consts[69]))
	*(*int32)(unsafe.Add(a, _consts[69])) = at
	Fn2340(m, bB)
	a = m.M
	bC = *(*int32)(unsafe.Add(a, _consts[79]))
	if bC == 0 {
		goto M
	}
	Fn6781(m)
	a = m.M
	bD = 5656
	bE = *(*int32)(unsafe.Add(a, _consts[79]))
	Fn5124(m, bE)
	a = m.M
	bF = *(*int32)(unsafe.Add(a, _consts[79]))
	Fn5122(m, bF)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[79])) = 0
M:
	au = *(*int32)(unsafe.Add(a, _consts[80]))
	if au == 0 {
		goto N
	}
	Fn5122(m, au)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[80])) = 0
N:
	bG = *(*int32)(unsafe.Add(a, _consts[81]))
	if bG == 0 {
		goto O
	}
	av = 0
	S = av
	T = av
P:
	bH = *(*int32)(unsafe.Add(a, _consts[81]))
	o = bH + S
	bI = *(*int32)(unsafe.Add(a, uint32(o)))
	if bI == 0 {
		goto Q
	}
	aw = 0
	*(*int32)(unsafe.Add(a, uint32(o))) = aw
	bJ = *(*int32)(unsafe.Add(a, uint32(o+20)))
	bK = Fn8062(m, T, bJ)
	a = m.M
	ax = o + 4
	E = *(*int32)(unsafe.Add(a, uint32(ax)))
	if E == aw {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = 0
	ay = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ay {
		goto f
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = az
	if az != 0 {
		goto f
	}
	Fn2144(m, E)
	a = m.M
f:
	*(*int32)(unsafe.Add(a, uint32(o+8))) = -1
Q:
	aA = T + 1
	if aA != 65 {
		S = S + 32
		T = aA
		goto P
	}
	bL = 5664
	bM = *(*int32)(unsafe.Add(a, _consts[81]))
	Fn2365(m, bM)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[81])) = 0
O:
	Fn6782(m)
	a = m.M
	e = b + 8
	bN = *(*int32)(unsafe.Add(a, uint32(e)))
	bO = Fn4809(m)
	a = m.M
	bP = *(*int32)(unsafe.Add(a, uint32(e)))
	Fn4088(m, bP)
	a = m.M
	bQ = *(*int32)(unsafe.Add(a, uint32(e)))
	Fn1143(m, bQ)
	a = m.M
	bR = *(*int32)(unsafe.Add(a, uint32(e)))
	Fn2901(m, bR)
	a = m.M
	bS = *(*int32)(unsafe.Add(a, uint32(e)))
	Fn2683(m, bS)
	a = m.M
	Fn4761(m, b)
	a = m.M
	if bN != bO {
		goto R
	}
	Fn5020(m, b)
	a = m.M
	Fn4904(m)
	a = m.M
	Fn4251(m)
	a = m.M
	Fn4680(m)
	a = m.M
	bT = Fn5263(m)
	a = m.M
R:
	c = *(*int32)(unsafe.Add(a, uint32(e)))
	Fn2679(m, c)
	a = m.M
	Fn3219(m, c)
	a = m.M
	Fn5037(m, c)
	a = m.M
	Fn4090(m, c)
	a = m.M
	Fn1144(m, c)
	a = m.M
	Fn1351(m, c)
	a = m.M
	Fn1723(m, c)
	a = m.M
	Fn5129(m, c)
	a = m.M
	Fn4152(m, c)
	a = m.M
	Fn2196(m, c)
	a = m.M
	Fn2616(m, c)
	a = m.M
	Fn952(m, c)
	a = m.M
	Fn3212(m, c)
	a = m.M
	Fn3220(m, c)
	a = m.M
	bU = *(*int32)(unsafe.Add(a, _consts[11]))
	Fn2156(m, bU+5792, 1)
	a = m.M
	bV = *(*int32)(unsafe.Add(a, uint32(e)))
	Fn5217(m, bV)
	a = m.M
	bW = *(*int32)(unsafe.Add(a, uint32(e)))
	Fn2371(m, bW)
	a = m.M
	Fn4790(m, b)
	a = m.M
	U = *(*int32)(unsafe.Add(a, uint32(Q)))
	bX = *(*int32)(unsafe.Add(a, _consts[61]))
	if U != bX {
		goto S
	}
	bY = *(*int32)(unsafe.Add(a, uint32(U+3720)))
	*(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[62]))) = 0
S:
	Fn4762(m, U)
	a = m.M
	bZ = 1780
	V = int32(*(*uint8)(unsafe.Add(a, _consts[82])))
	if V != 0 {
		goto T
	}
	aB = 1
U:
	*(*uint8)(unsafe.Add(a, _consts[82])) = uint8(aB)
	if V != 0 {
		b0 = Fn4595(m, 20244820, -1, 1)
		a = m.M
	}
	aC = *(*int32)(unsafe.Add(a, _consts[83]))
	if aC < 1 {
		goto V
	}
	aD = aC
W:
	aE = aD + -1
	aF = aE << 2
	b1 = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[84])))
	aG = 0
	*(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[84]))) = aG
	*(*int32)(unsafe.Add(a, _consts[83])) = aE
	b2 = 1780
	F = int32(*(*uint8)(unsafe.Add(a, _consts[82])))
	b3 = base.B2i32(F == 1)
	if F == 1 {
		goto X
	}
	aH = F
Y:
	*(*uint8)(unsafe.Add(a, _consts[82])) = uint8(aH)
	if F == 1 {
		goto m
	}
	aI = 20244820
	aJ = int32(*(*uint8)(unsafe.Add(a, _consts[82])))
	if aJ&1 == 0 {
		goto n
	}
	p = aJ
Z:
	if p&2 == 0 {
		goto aa
	}
	Fn4674(m, aI, 1904, aI)
	a = m.M
m:
	m.T0[b1].(func(*base.Module))(m)
	a = m.M
	b5 = 1780
	W = int32(*(*uint8)(unsafe.Add(a, _consts[82])))
	if W != 0 {
		goto ab
	}
	aL = 1
ac:
	*(*uint8)(unsafe.Add(a, _consts[82])) = uint8(aL)
	if W != 0 {
		b6 = Fn4595(m, 20244820, -1, 1)
		a = m.M
	}
	aM = *(*int32)(unsafe.Add(a, _consts[83]))
	if 0 < aM {
		aD = aM
		goto W
	}
V:
	b7 = 1780
	G = int32(*(*uint8)(unsafe.Add(a, _consts[82])))
	b8 = base.B2i32(G == 1)
	if G == 1 {
		goto ad
	}
	aN = G
ae:
	*(*uint8)(unsafe.Add(a, _consts[82])) = uint8(aN)
	if G == 1 {
		goto o
	}
	aO = 20244820
	aP = int32(*(*uint8)(unsafe.Add(a, _consts[82])))
	if aP&1 == 0 {
		goto p
	}
	q = aP
af:
	if q&2 == 0 {
		goto ag
	}
	Fn4674(m, aO, 1904, aO)
	a = m.M
o:
	ca = 0
	cb = *(*int32)(unsafe.Add(a, _consts[85]))
	cc = Fn12620(m, cb)
	a = m.M
	cd = *(*int32)(unsafe.Add(a, _consts[41]))
	ce = Fn12620(m, cd)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[73])) = ca
	cf = 0
	*(*uint8)(unsafe.Add(a, _consts[86])) = uint8(cf)
	if -1 < bu {
		goto ah
	}
	aR = -1
ai:
	return aR
g:
	a2 = 0
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	if f == a2 {
		goto aj
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(f+120)))
	if a3 == 0 {
		goto ak
	}
	Fn4009(m, f)
	a = m.M
ak:
	X = f + 16
	a4 = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(X))) = a4 & -17
	u = 0
	*(*int32)(unsafe.Add(a, uint32(f+32))) = u
	*(*int32)(unsafe.Add(a, _consts[11])) = u
	*(*int32)(unsafe.Add(a, _consts[0])) = u
	a5 = *(*int32)(unsafe.Add(a, uint32(f+8)))
	Fn4269(m, a5, f, u)
	a = m.M
aj:
	if t == 0 {
		goto al
	}
	Fn4781(m, t)
	a = m.M
al:
	b = t
	goto a
q:
	aW = *(*int32)(unsafe.Add(a, uint32(H+8)))
	aX = *(*int32)(unsafe.Add(a, _consts[61]))
	if aW == aX {
		b = r
		goto a
	}
	l = Fn4780(m, aT, 2)
	a = m.M
	if l == 0 {
		b = H
		goto a
	}
	aY = Fn5115(m)
	a = m.M
	s = l + 16
	aZ = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(s))) = aZ | 2
	*(*int32)(unsafe.Add(a, uint32(l+108))) = aY
	a0 = *(*int32)(unsafe.Add(a, _consts[73]))
	if a0 != 0 {
		goto am
	}
	*(*int32)(unsafe.Add(a, _consts[73])) = l
	a1 = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(s))) = a1 | 8
am:
	t = l
	goto g
r:
	aa = K
	goto s
x:
	ac = 0
	goto y
C:
	ae = 0
	goto D
i:
	Fn4734(m, 16895877, 16953874)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
an:
	goto i
F:
	i = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	bf = base.B2i32(i == n&255)
	if i == n&255 {
		goto ao
	}
	ag = i
ap:
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(ag)
	if i == n&255 {
		goto h
	}
	if i&1 != 0 {
		n = i
		goto E
	}
	goto an
ao:
	ag = 0
	goto ap
j:
	if d == 0 {
		goto c
	}
	goto b
T:
	aB = V
	goto U
X:
	aH = aG
	goto Y
n:
	Fn4734(m, 16895877, 16953874)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aq:
	goto n
aa:
	j = int32(*(*uint8)(unsafe.Add(a, _consts[82])))
	b4 = base.B2i32(j == p&255)
	if j == p&255 {
		goto ar
	}
	aK = j
as:
	*(*uint8)(unsafe.Add(a, _consts[82])) = uint8(aK)
	if j == p&255 {
		goto m
	}
	if j&1 != 0 {
		p = j
		goto Z
	}
	goto aq
ar:
	aK = 0
	goto as
ab:
	aL = W
	goto ac
ad:
	aN = 0
	goto ae
p:
	Fn4734(m, 16895877, 16953874)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
at:
	goto p
ag:
	k = int32(*(*uint8)(unsafe.Add(a, _consts[82])))
	b9 = base.B2i32(k == q&255)
	if k == q&255 {
		goto au
	}
	aQ = k
av:
	*(*uint8)(unsafe.Add(a, _consts[82])) = uint8(aQ)
	if k == q&255 {
		goto o
	}
	if k&1 != 0 {
		q = k
		goto af
	}
	goto at
au:
	aQ = 0
	goto av
ah:
	aR = bg
	goto ai
}
func Fn5366(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aC, b, p, U, V, W, q, aD, aE, c, X, t, aF, aG, aH, aI int32
	var aJ, aK, aL, aM, aN, aO, aP, aQ, aR, u, aS, aT, aU, aV, Y, v int32
	var Z, aW, G, w, aX, aa, d, aY, x, aZ, H, y, a0, ab, ac, a1 int32
	var a2, a3, I, l, J, ad, a4, ae, a5, K, af, a6, ag, a7, a8, L int32
	var h, n, N, O, z, a9, ah, ba, r, bb, bc, A, bd, ai, be, aj int32
	var ak, s, bf, bg, al, bh, bi, am, bj, an, B, ao, ap, bk, bl, aq int32
	var C, ar, as, bm, P, at, Q, au, e, i, j, bn, av, R, bo, f int32
	var D, bp, bq, br, E, aw, ax, ay, S, bs, g, F, bt, bu, bv, o int32
	var az, aA, k int32
	var bw, bx, T, aB, by int64
	_, _, _, _, _, _, _, _, _, _ = aK, aM, aR, aU, aX, a0, a2, a9, bb, bd
	aC = m.G0
	b = aC - 48
	m.G0 = b
	if l1 == 0 {
		goto h
	}
	if l2 != 1 {
		goto h
	}
	if l3 == 0 {
		W = l1
		goto m
	}
h:
	p = 0
	U = 1
	V = Fn4244(m, l1, l2, p, l3, 20434400, U, U, p, p, b+28)
	a = m.M
	if V == p {
		k = p
		goto b
	}
	W = V
m:
	q = *(*int32)(unsafe.Add(a, uint32(W)))
	aD = 0
	bw = *(*int64)(unsafe.Add(a, _consts[87]))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bw
	bx = *(*int64)(unsafe.Add(a, _consts[88]))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bx
	aE = m.G0
	c = aE - 64
	m.G0 = c
	X = *(*int32)(unsafe.Add(a, uint32(b+32)))
	if X != 0 {
		goto n
	}
	t = 16992139
o:
	aF = Fn559(m, q)
	a = m.M
	if aF == 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = 0
	T = Fn1673(m, q, c+60)
	a = m.M
	if T != -1 {
		goto q
	}
	aG = Fn4117(m)
	a = m.M
	if aG != 0 {
		goto i
	}
	aH = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if aH != 1 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(c+32))) = q
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = t
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 9223372036854775807
	aI = 0
	aJ = *(*int32)(unsafe.Add(a, _consts[7]))
	aK = Fn4103(m, aJ, 16981156, c+16)
	a = m.M
	u = aI
d:
	m.G0 = c + 64
	if u == 0 {
		k = aD
		goto b
	}
	aB = *(*int64)(unsafe.Add(a, uint32(b)+40))
	aS = 0
	aT = *(*int32)(unsafe.Add(a, _consts[89]))
	aU = Fn4595(m, aT, -1, 0)
	a = m.M
	aV = 0
	Y = *(*int32)(unsafe.Add(a, _consts[90]))
	if Y == aV {
		goto r
	}
	v = Y
s:
	by = *(*int64)(unsafe.Add(a, uint32(v+8)))
	if by == aB {
		goto t
	}
	Z = *(*int32)(unsafe.Add(a, uint32(v)))
	if Z != 0 {
		v = Z
		goto s
	}
r:
	aW = 0
	G = *(*int32)(unsafe.Add(a, _consts[89]))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	aX = base.B2i32(w == 1)
	if w == 1 {
		goto u
	}
	aa = w
v:
	*(*uint8)(unsafe.Add(a, uint32(G))) = uint8(aa)
	if w == 1 {
		goto w
	}
	Fn4611(m, G)
	a = m.M
w:
	e = aS
	i = -14
	j = 0
a:
	bn = Fn5359(m, i, l0, aB)
	a = m.M
	if bn != 0 {
		k = 0
		goto b
	}
	if e != 0 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(b))) = 20198636
	av = 16898118
	R = 0
	bo = m.G0
	f = bo - 16
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f))) = b
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = av
	D = Fn4648(m, av, R)
	a = m.M
	if D < R {
		E = R
		goto e
	}
	if D != 0 {
		goto y
	}
	E = 20198636
e:
	m.G0 = f + 16
	k = E
b:
	m.G0 = b + 48
	return k
n:
	t = X
	goto o
p:
	aN = *(*int32)(unsafe.Add(a, uint32(q+4)))
	aO = *(*int32)(unsafe.Add(a, uint32(aN+12)))
	*(*int32)(unsafe.Add(a, uint32(c))) = t
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aO
	aP = 0
	aQ = *(*int32)(unsafe.Add(a, _consts[12]))
	aR = Fn4103(m, aQ, 16855829, c)
	a = m.M
	u = aP
	goto d
z:
	*(*int64)(unsafe.Add(a, uint32(b+40))) = T
	u = 1
	goto d
i:
	u = 0
	goto d
j:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = t
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = q
	aL = *(*int32)(unsafe.Add(a, _consts[2]))
	aM = Fn4103(m, aL, 16980872, c+48)
	a = m.M
	goto i
q:
	if -1 < T {
		goto z
	}
	goto j
t:
	d = *(*int32)(unsafe.Add(a, uint32(v+20)))
	aY = *(*int32)(unsafe.Add(a, uint32(d)))
	x = 1
	*(*int32)(unsafe.Add(a, uint32(d))) = aY + x
	aZ = 0
	H = *(*int32)(unsafe.Add(a, _consts[89]))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	a0 = base.B2i32(y == x)
	if y == x {
		goto A
	}
	ab = y
B:
	*(*uint8)(unsafe.Add(a, uint32(H))) = uint8(ab)
	if y == x {
		goto C
	}
	Fn4611(m, H)
	a = m.M
C:
	ac = d + 4
	a1 = *(*int32)(unsafe.Add(a, uint32(ac)))
	a2 = Fn4595(m, a1, -1, 0)
	a = m.M
	a3 = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if a3 != 0 {
		goto D
	}
	I = 0
	L = -14
	h = I
	n = I
	N = I
k:
	O = *(*int32)(unsafe.Add(a, uint32(ac)))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	a9 = base.B2i32(z == 1)
	if z == 1 {
		goto E
	}
	ah = z
F:
	*(*uint8)(unsafe.Add(a, uint32(O))) = uint8(ah)
	if z == 1 {
		goto G
	}
	Fn4611(m, O)
	a = m.M
G:
	ba = 0
	r = *(*int32)(unsafe.Add(a, _consts[89]))
	if r == ba {
		goto H
	}
	bb = Fn4595(m, r, -1, 0)
	a = m.M
	bc = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = bc + -1
	A = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	bd = base.B2i32(A == 1)
	if A == 1 {
		goto I
	}
	ai = A
J:
	*(*uint8)(unsafe.Add(a, uint32(r))) = uint8(ai)
	if A == 1 {
		goto l
	}
	Fn4611(m, r)
	a = m.M
l:
	aj = 0
	if N == aj {
		e = aj
		i = L
		j = h
		goto a
	}
	ak = 0
	if n != 0 {
		goto K
	}
	e = 0
	i = ak
	j = h
	goto a
u:
	aa = aW
	goto v
A:
	ab = aZ
	goto B
D:
	l = *(*int32)(unsafe.Add(a, uint32(d+20)))
	if l == 0 {
		J = 0
		L = -21
		h = J
		n = J
		N = J
		goto k
	}
	ad = l + 16
	a4 = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(d+20))) = a4
	ae = d + 24
	a5 = *(*int32)(unsafe.Add(a, uint32(ae)))
	if a5 != l {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = 0
L:
	K = 0
	*(*int32)(unsafe.Add(a, uint32(ad))) = K
	af = l + 8
	a6 = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(af))) = K
	ag = d + 16
	a7 = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = a7 + -1
	a8 = *(*int32)(unsafe.Add(a, uint32(l+12)))
	Fn2361(m, l)
	a = m.M
	L = K
	h = a8
	n = a6
	N = 1
	goto k
E:
	ah = 0
	goto F
H:
	be = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = be + -1
	goto l
I:
	ai = 0
	goto J
K:
	s = Fn4044(m, n)
	a = m.M
	if s != 0 {
		goto M
	}
	bf = 0
	bg = *(*int32)(unsafe.Add(a, _consts[0]))
	al = bg + 88
	bh = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(al))) = bf
	bi = Fn4035(m, n, 1)
	a = m.M
	if -1 < bi {
		goto c
	}
	am = 0
	bj = *(*int32)(unsafe.Add(a, _consts[0]))
	an = bj + 88
	B = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(an))) = am
	if B == am {
		goto c
	}
	ao = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ao {
		goto c
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = ap
	if ap != 0 {
		goto c
	}
	Fn2144(m, B)
	a = m.M
c:
	bk = 0
	bl = *(*int32)(unsafe.Add(a, _consts[0]))
	aq = bl + 88
	C = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = bh
	if C == bk {
		goto f
	}
	ar = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ar {
		goto f
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = as
	if as != 0 {
		goto f
	}
	Fn2144(m, C)
	a = m.M
f:
	e = 0
	i = -1
	j = h
	goto a
M:
	bm = Fn4035(m, n, 1)
	a = m.M
	if !(bm <= -1) {
		e = s
		i = ak
		j = h
		goto a
	}
	P = 0
	at = *(*int32)(unsafe.Add(a, uint32(s)))
	if !(at <= 1073741823) {
		e = P
		i = -1
		j = h
		goto a
	}
	Q = -1
	au = at + Q
	*(*int32)(unsafe.Add(a, uint32(s))) = au
	if au != 0 {
		e = P
		i = Q
		j = h
		goto a
	}
	Fn2144(m, s)
	a = m.M
	e = P
	i = Q
	j = h
	goto a
x:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 20198636
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = e
	aw = 16984738
	ax = 16
	ay = b + ax
	S = 0
	bs = m.G0
	g = bs - ax
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g))) = ay
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = ay
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = aw
	F = Fn4648(m, aw, S)
	a = m.M
	if F < S {
		o = S
		goto g
	}
	if F != 0 {
		goto N
	}
	o = 20198636
g:
	m.G0 = g + 16
	az = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < az {
		k = o
		goto b
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aA
	if aA != 0 {
		k = o
		goto b
	}
	Fn2144(m, e)
	a = m.M
	k = o
	goto b
y:
	bp = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = bp
	if D == 1 {
		bq = Fn4649(m, f+8, f+4)
		a = m.M
		E = bq
		goto e
	}
	br = Fn4650(m, f+8, f+4, 0, D)
	a = m.M
	E = br
	goto e
N:
	bt = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = bt
	if F == 1 {
		bu = Fn4649(m, g+8, g+4)
		a = m.M
		o = bu
		goto g
	}
	bv = Fn4650(m, g+8, g+4, 0, F)
	a = m.M
	o = bv
	goto g
}
func Fn5640(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bm, j, bn, ag, bo, D, u, R, o, v, E, S, ah, ai, aj, ak int32
	var T, al, F, U, w, bp, bq, br, k, bs, bt, bu, am, bv, d, bw int32
	var G, bx, H, by, an, I, bz, V, p, ao, ap, aq, ar, W, as, at int32
	var au, X, av, aw, bA, x, ax, bB, bC, ay, Y, az, y, bD, bE, bF int32
	var l, bG, bH, bI, aA, bJ, e, bK, J, bL, K, bM, aB, L, bN, Z int32
	var q, aC, aD, aE, aF, aa, aG, aH, aI, ab, aJ, aK, bO, z, aL, bP int32
	var bQ, aM, bR, h, r, s, i, t, A, bS, aN, aO, bT, g, aP, aQ int32
	var aR, aS, aT, aU, B, bU, c, aV, aW, aX, ac, b, aY, ad, bV, bW int32
	var aZ, bX, a0, bY, bZ, b0, b1, a1, N, a2, a3, a4, O, a5, a6, a7 int32
	var P, a8, a9, ba, Q, bb, ae, bc, C, bd, b2, be, b3, b4, b5, bf int32
	var b6, af, bg, bh, bi, bj, bk, bl, f int32
	var n int64
	_, _, _, _ = bv, bJ, bS, b5
	bm = m.G0
	j = bm - 48
	m.G0 = j
	if l3 == 0 {
		goto s
	}
	bn = *(*int32)(unsafe.Add(a, uint32(l3+8)))
	D = bn + l2
n:
	u = 0
	R = 1
	o = Fn4244(m, l1, l2, u, l3, 20440256, R, R, u, u, j+16)
	a = m.M
	if o == u {
		f = u
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(o)))
	E = 0
	S = 16798100
	ah = 16987762
	ai = D + -1
	if ai == E {
		h = v
		r = ah
		s = R
		i = E
		t = S
		goto b
	}
	aj = *(*int32)(unsafe.Add(a, uint32(o+4)))
	if aj != 0 {
		goto t
	}
	F = 1
	U = ai
u:
	w = *(*int32)(unsafe.Add(a, uint32(o+8)))
	if w != 0 {
		goto v
	}
	Y = 16987762
	az = U
w:
	y = *(*int32)(unsafe.Add(a, uint32(o+12)))
	if y != 0 {
		goto x
	}
	aM = 16798100
y:
	bR = *(*int32)(unsafe.Add(a, uint32(o+16)))
	h = v
	r = Y
	s = F
	i = bR
	t = aM
b:
	A = Fn2362(m, 128)
	a = m.M
	if A != 0 {
		goto z
	}
	bS = Fn4137(m)
	a = m.M
	b = 0
i:
	if b != 0 {
		goto A
	}
	f = 0
a:
	m.G0 = j + 48
	return f
s:
	if l1 == 0 {
		D = l2
		goto n
	}
	ag = 1
	if l2 != ag {
		D = l2
		goto n
	}
	bo = *(*int32)(unsafe.Add(a, uint32(l1)))
	h = bo
	r = 16987762
	s = ag
	i = 0
	t = 16798100
	goto b
t:
	ak = 0
	T = Fn2163(m, aj)
	a = m.M
	if T < ak {
		f = ak
		goto a
	}
	al = D + -2
	if al != 0 {
		F = T
		U = al
		goto u
	}
	h = v
	r = ah
	s = T
	i = 0
	t = S
	goto b
v:
	bp = *(*int32)(unsafe.Add(a, uint32(w+4)))
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(bp+87))))
	if bq&16 != 0 {
		goto B
	}
	br = m.G0
	k = br - 16
	m.G0 = k
	bs = *(*int32)(unsafe.Add(a, _consts[12]))
	if w != 20198636 {
		goto C
	}
	am = 16920033
D:
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = am
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = 16859831
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = 17048049
	*(*int32)(unsafe.Add(a, uint32(k))) = 16955030
	bv = Fn4103(m, bs, 16847981, k)
	a = m.M
	m.G0 = k + 16
	f = 0
	goto a
B:
	d = Fn3114(m, w, j+12)
	a = m.M
	if d == 0 {
		goto E
	}
	if d&3 == 0 {
		p = d
		goto c
	}
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if bw != 0 {
		goto F
	}
	ax = d - d
G:
	bB = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if ax == bB {
		goto H
	}
	bC = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4116(m, bC, 16867040)
	a = m.M
E:
	f = 0
	goto a
C:
	bt = *(*int32)(unsafe.Add(a, uint32(w+4)))
	bu = *(*int32)(unsafe.Add(a, uint32(bt+12)))
	am = bu
	goto D
H:
	ay = U + -1
	if ay == 0 {
		h = v
		r = d
		s = F
		i = E
		t = S
		goto b
	}
	Y = d
	az = ay
	goto w
d:
	ax = x - d
	goto G
c:
	ao = p + -5
	ap = p + -4
I:
	aq = 4
	ar = ao + aq
	W = ap + aq
	as = *(*int32)(unsafe.Add(a, uint32(W)))
	at = -2139062144
	if (16843008-as|as)&at == at {
		ao = ar
		ap = W
		goto I
	}
	au = ar
	X = W
J:
	av = 1
	aw = au + av
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	if bA != 0 {
		au = aw
		X = X + av
		goto J
	}
	x = aw
	goto d
F:
	G = d + 1
	if G&3 == 0 {
		p = G
		goto c
	}
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	if bx == 0 {
		x = G
		goto d
	}
	H = d + 2
	if H&3 == 0 {
		p = H
		goto c
	}
	by = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	if by == 0 {
		x = H
		goto d
	}
	an = 3
	I = d + an
	if I&an == 0 {
		p = I
		goto c
	}
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	if bz == 0 {
		x = I
		goto d
	}
	V = d + 4
	if V&3 != 0 {
		x = V
		goto d
	}
	p = V
	goto c
x:
	bD = *(*int32)(unsafe.Add(a, uint32(y+4)))
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(bD+87))))
	if bE&16 != 0 {
		goto K
	}
	bF = m.G0
	l = bF - 16
	m.G0 = l
	bG = *(*int32)(unsafe.Add(a, _consts[12]))
	if y != 20198636 {
		goto L
	}
	aA = 16920033
M:
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = aA
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = 16859831
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = 17042723
	*(*int32)(unsafe.Add(a, uint32(l))) = 16955030
	bJ = Fn4103(m, bG, 16847981, l)
	a = m.M
	m.G0 = l + 16
	f = 0
	goto a
K:
	e = Fn3114(m, y, j+12)
	a = m.M
	if e == 0 {
		goto N
	}
	if e&3 == 0 {
		q = e
		goto e
	}
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if bK != 0 {
		goto O
	}
	aL = e - e
P:
	bP = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if aL == bP {
		goto Q
	}
	bQ = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4116(m, bQ, 16867040)
	a = m.M
N:
	f = 0
	goto a
L:
	bH = *(*int32)(unsafe.Add(a, uint32(y+4)))
	bI = *(*int32)(unsafe.Add(a, uint32(bH+12)))
	aA = bI
	goto M
Q:
	if az == 1 {
		h = v
		r = Y
		s = F
		i = E
		t = e
		goto b
	}
	aM = e
	goto y
f:
	aL = z - e
	goto P
e:
	aC = q + -5
	aD = q + -4
R:
	aE = 4
	aF = aC + aE
	aa = aD + aE
	aG = *(*int32)(unsafe.Add(a, uint32(aa)))
	aH = -2139062144
	if (16843008-aG|aG)&aH == aH {
		aC = aF
		aD = aa
		goto R
	}
	aI = aF
	ab = aa
S:
	aJ = 1
	aK = aI + aJ
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	if bO != 0 {
		aI = aK
		ab = ab + aJ
		goto S
	}
	z = aK
	goto f
O:
	J = e + 1
	if J&3 == 0 {
		q = J
		goto e
	}
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	if bL == 0 {
		z = J
		goto f
	}
	K = e + 2
	if K&3 == 0 {
		q = K
		goto e
	}
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	if bM == 0 {
		z = K
		goto f
	}
	aB = 3
	L = e + aB
	if L&aB == 0 {
		q = L
		goto e
	}
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	if bN == 0 {
		z = L
		goto f
	}
	Z = e + 4
	if Z&3 != 0 {
		z = Z
		goto f
	}
	q = Z
	goto e
A:
	aY = 0
	ad = b + 120
	bV = Fn2158(m, h, 20296508, ad)
	a = m.M
	if bV < aY {
		goto g
	}
	bW = Fn2158(m, h, 20297508, b+112)
	a = m.M
	if bW < 0 {
		goto g
	}
	aZ = b + 108
	bX = Fn2158(m, h, 20297392, aZ)
	a = m.M
	if bX < 0 {
		goto g
	}
	a0 = b + 116
	bY = Fn2158(m, h, 20297572, a0)
	a = m.M
	if bY < 0 {
		goto g
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(a0)))
	if bZ == 0 {
		goto T
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if b0 != 0 {
		C = 0
		goto h
	}
T:
	b1 = *(*int32)(unsafe.Add(a, _consts[12]))
	Fn4116(m, b1, 16842029)
	a = m.M
g:
	a1 = b + 108
	N = *(*int32)(unsafe.Add(a, uint32(a1)))
	if N == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = 0
	a2 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < a2 {
		goto j
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = a3
	if a3 != 0 {
		goto j
	}
	Fn2144(m, N)
	a = m.M
j:
	a4 = b + 112
	O = *(*int32)(unsafe.Add(a, uint32(a4)))
	if O == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(a4))) = 0
	a5 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < a5 {
		goto k
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = a6
	if a6 != 0 {
		goto k
	}
	Fn2144(m, O)
	a = m.M
k:
	a7 = b + 116
	P = *(*int32)(unsafe.Add(a, uint32(a7)))
	if P == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(a7))) = 0
	a8 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < a8 {
		goto l
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = a9
	if a9 != 0 {
		goto l
	}
	Fn2144(m, P)
	a = m.M
l:
	ba = -1
	Q = *(*int32)(unsafe.Add(a, uint32(ad)))
	if Q == 0 {
		C = ba
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = 0
	bb = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bb {
		C = ba
		goto h
	}
	ae = -1
	bc = bb + ae
	*(*int32)(unsafe.Add(a, uint32(Q))) = bc
	if bc != 0 {
		C = ae
		goto h
	}
	Fn2144(m, Q)
	a = m.M
	C = ae
h:
	if C < 0 {
		goto o
	}
	bd = b + 128
	b2 = Fn2368(m, r)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bd))) = b2
	be = Fn2368(m, t)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b+132))) = be
	b3 = *(*int32)(unsafe.Add(a, uint32(bd)))
	if b3 == 0 {
		goto U
	}
	if be != 0 {
		goto V
	}
U:
	b4 = *(*int32)(unsafe.Add(a, _consts[0]))
	b5 = Fn1132(m, b4)
	a = m.M
o:
	bi = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < bi {
		f = aY
		goto a
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = bj
	bk = 0
	if bj != 0 {
		f = bk
		goto a
	}
	bl = bk
W:
	Fn2144(m, b)
	a = m.M
	f = bl
	goto a
z:
	aN = 0
	base.MemoryFill(m, A, aN, int32(128))
	aO = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	bT = *(*int32)(unsafe.Add(a, uint32(aO+64)))
	g = Fn4220(m, bT)
	a = m.M
	if g == aN {
		goto p
	}
	aP = 8
	*(*int32)(unsafe.Add(a, uint32(g+24))) = aP
	*(*int64)(unsafe.Add(a, uint32(g+16))) = 0
	aQ = 0
	*(*int32)(unsafe.Add(a, uint32(g+aP))) = aQ
	aR = Fn2362(m, 32)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g+12))) = aR
	if aR == aQ {
		goto X
	}
	Fn4215(m, g)
	a = m.M
	B = g
Y:
	bU = *(*int32)(unsafe.Add(a, uint32(aO+60)))
	c = Fn4220(m, bU)
	a = m.M
	if c != 0 {
		goto Z
	}
	Fn2365(m, A)
	a = m.M
	aV = 0
	aW = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aW {
		ac = aV
		goto m
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aX
	if aX != 0 {
		ac = aV
		goto m
	}
	Fn2144(m, B)
	a = m.M
	b = 0
	goto i
p:
	Fn2365(m, A)
	a = m.M
	b = 0
	goto i
X:
	aS = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aS {
		goto q
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aT
	if aT != 0 {
		goto q
	}
	Fn2144(m, g)
	a = m.M
q:
	aU = Fn4137(m)
	a = m.M
	if aU != 0 {
		B = aU
		goto Y
	}
	goto p
m:
	b = ac
	goto i
Z:
	*(*int32)(unsafe.Add(a, uint32(c+16))) = 32
	*(*int32)(unsafe.Add(a, uint32(c+12))) = A
	*(*int32)(unsafe.Add(a, uint32(c+8))) = B
	base.MemoryFill(m, c+20, int32(0), int32(80))
	n = 0
	*(*int64)(unsafe.Add(a, uint32(c+104))) = n
	*(*int32)(unsafe.Add(a, uint32(c+100))) = -1
	*(*int64)(unsafe.Add(a, uint32(c+112))) = n
	*(*int64)(unsafe.Add(a, uint32(c+120))) = n
	*(*int64)(unsafe.Add(a, uint32(c+128))) = n
	*(*int64)(unsafe.Add(a, uint32(c+136))) = n
	*(*int64)(unsafe.Add(a, uint32(c+144))) = n
	*(*int64)(unsafe.Add(a, uint32(c+152))) = n
	Fn4215(m, c)
	a = m.M
	ac = c
	goto m
V:
	if i == 0 {
		goto aa
	}
	if i != 20198636 {
		goto ab
	}
aa:
	*(*int32)(unsafe.Add(a, uint32(b+124))) = 0
r:
	*(*int32)(unsafe.Add(a, uint32(b+152))) = s
	b6 = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	af = Fn5643(m, b6, b)
	a = m.M
	bg = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < bg {
		f = af
		goto a
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = bh
	if bh != 0 {
		f = af
		goto a
	}
	bl = af
	goto W
ab:
	bf = Fn571(m, i)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b+124))) = bf
	if bf == 0 {
		goto o
	}
	goto r
	goto r
}
func Fn5725(m *base.Module, l0 int32) int32 {
	a := m.M
	var r, c, s, t, u, d, v, w, x, e, y, z, A, f, B, C int32
	var D, g, E, F, G, h, H, I, J, i, K, L, N, j, O, P int32
	var n, ad, Q, k, R, S, T, o, U, p, V, q, l, W, X, Y int32
	var Z, ae, b, aa, af, ab, ag, ac, ah int32
	r = l0 + 116
	c = *(*int32)(unsafe.Add(a, uint32(r)))
	if c == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(r))) = 0
		s = *(*int32)(unsafe.Add(a, uint32(c)))
		if 1073741823 < s {
		} else {
			t = s + -1
			*(*int32)(unsafe.Add(a, uint32(c))) = t
			if t != 0 {
			} else {
				Fn2144(m, c)
				a = m.M
			}
		}
	}
	u = l0 + 112
	d = *(*int32)(unsafe.Add(a, uint32(u)))
	if d == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(u))) = 0
		v = *(*int32)(unsafe.Add(a, uint32(d)))
		if 1073741823 < v {
		} else {
			w = v + -1
			*(*int32)(unsafe.Add(a, uint32(d))) = w
			if w != 0 {
			} else {
				Fn2144(m, d)
				a = m.M
			}
		}
	}
	x = l0 + 108
	e = *(*int32)(unsafe.Add(a, uint32(x)))
	if e == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(x))) = 0
		y = *(*int32)(unsafe.Add(a, uint32(e)))
		if 1073741823 < y {
		} else {
			z = y + -1
			*(*int32)(unsafe.Add(a, uint32(e))) = z
			if z != 0 {
			} else {
				Fn2144(m, e)
				a = m.M
			}
		}
	}
	A = l0 + 120
	f = *(*int32)(unsafe.Add(a, uint32(A)))
	if f == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(A))) = 0
		B = *(*int32)(unsafe.Add(a, uint32(f)))
		if 1073741823 < B {
		} else {
			C = B + -1
			*(*int32)(unsafe.Add(a, uint32(f))) = C
			if C != 0 {
			} else {
				Fn2144(m, f)
				a = m.M
			}
		}
	}
	D = l0 + 8
	g = *(*int32)(unsafe.Add(a, uint32(D)))
	if g == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(D))) = 0
		E = *(*int32)(unsafe.Add(a, uint32(g)))
		if 1073741823 < E {
		} else {
			F = E + -1
			*(*int32)(unsafe.Add(a, uint32(g))) = F
			if F != 0 {
			} else {
				Fn2144(m, g)
				a = m.M
			}
		}
	}
	G = l0 + 28
	h = *(*int32)(unsafe.Add(a, uint32(G)))
	if h == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(G))) = 0
		H = *(*int32)(unsafe.Add(a, uint32(h)))
		if 1073741823 < H {
		} else {
			I = H + -1
			*(*int32)(unsafe.Add(a, uint32(h))) = I
			if I != 0 {
			} else {
				Fn2144(m, h)
				a = m.M
			}
		}
	}
	J = l0 + 32
	i = *(*int32)(unsafe.Add(a, uint32(J)))
	if i == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(J))) = 0
		K = *(*int32)(unsafe.Add(a, uint32(i)))
		if 1073741823 < K {
		} else {
			L = K + -1
			*(*int32)(unsafe.Add(a, uint32(i))) = L
			if L != 0 {
			} else {
				Fn2144(m, i)
				a = m.M
			}
		}
	}
	N = l0 + 124
	j = *(*int32)(unsafe.Add(a, uint32(N)))
	if j == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(N))) = 0
		O = *(*int32)(unsafe.Add(a, uint32(j)))
		if 1073741823 < O {
		} else {
			P = O + -1
			*(*int32)(unsafe.Add(a, uint32(j))) = P
			if P != 0 {
			} else {
				Fn2144(m, j)
				a = m.M
			}
		}
	}
	n = l0 + 36
	ad = *(*int32)(unsafe.Add(a, uint32(n)))
	if ad == 0 {
	} else {
		Fn515(m, n)
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(n))) = 0
	}
	Q = l0 + 24
	k = *(*int32)(unsafe.Add(a, uint32(Q)))
	if k == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(Q))) = 0
		R = *(*int32)(unsafe.Add(a, uint32(k)))
		if 1073741823 < R {
		} else {
			S = R + -1
			*(*int32)(unsafe.Add(a, uint32(k))) = S
			if S != 0 {
			} else {
				Fn2144(m, k)
				a = m.M
			}
		}
	}
	T = l0 + 12
	o = *(*int32)(unsafe.Add(a, uint32(T)))
	U = 0
	*(*int32)(unsafe.Add(a, uint32(T))) = U
	if o == U {
	} else {
		p = *(*int32)(unsafe.Add(a, uint32(l0+16)))
		if p+-1 < 0 {
		} else {
			V = p
			q = p<<2 + o + -4
			for {
				l = *(*int32)(unsafe.Add(a, uint32(q)))
				if l == 0 {
				} else {
					W = *(*int32)(unsafe.Add(a, uint32(l)))
					if 1073741823 < W {
					} else {
						X = W + -1
						*(*int32)(unsafe.Add(a, uint32(l))) = X
						if X != 0 {
						} else {
							Fn2144(m, l)
							a = m.M
						}
					}
				}
				Y = V + -1
				if 0 < Y {
					V = Y
					q = q + -4
					continue
				}
				break
				break
			}
		}
		Fn2365(m, o)
		a = m.M
	}
	Z = l0 + 136
	ae = *(*int32)(unsafe.Add(a, uint32(Z)))
	Fn2365(m, ae)
	a = m.M
	b = 0
	*(*int32)(unsafe.Add(a, uint32(Z))) = b
	aa = l0 + 84
	af = *(*int32)(unsafe.Add(a, uint32(aa)))
	Fn2365(m, af)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aa))) = b
	ab = l0 + 128
	ag = *(*int32)(unsafe.Add(a, uint32(ab)))
	Fn2365(m, ag)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ab))) = b
	ac = l0 + 132
	ah = *(*int32)(unsafe.Add(a, uint32(ac)))
	Fn2365(m, ah)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ac))) = b
	return b
}
func Fn6206(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var x, aq, ar, y, as, at, au, s, l, av, z, n, A, B, aw, ax int32
	var ay, C, D, E, i, az, o, p, aA, aB, F, f, G, H, I, J int32
	var t, K, aC, L, aD, b, N, O, P, aE, e, Q, R, S, T, aF int32
	var aG, j, U, V, W, aH, u, X, c, k, Y, Z, g, aa, ab, ac int32
	var ad, aI, ae, af, h, aJ, ag, ah, aK, aL, aM, v, q, aN, ai, r int32
	var aj, ak, aO, aP, aQ, al, am, an, w, ao, ap, d int32
	_ = aI
	x = -1
	aq = *(*int32)(unsafe.Add(a, uint32(l0+52)))
	ar = *(*int32)(unsafe.Add(a, uint32(aq+12)))
	if ar == 0 {
		d = x
		goto a
	}
	if l1 != 0 {
		goto m
	}
	i = 20198636
n:
	az = 0
	o = *(*int32)(unsafe.Add(a, _consts[11]))
	p = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[91])))
	if p == az {
		goto o
	}
	aA = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[91]))) = aA
	aB = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[92]))) = aB + -1
	Fn2197(m, p)
	a = m.M
	f = p
p:
	*(*int32)(unsafe.Add(a, uint32(f+12))) = -1
	base.MemoryFill(m, f+16, int32(0), int32(4))
	G = *(*int32)(unsafe.Add(a, _consts[11]))
	H = *(*int32)(unsafe.Add(a, uint32(G+3836)))
	I = H + 4
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	t = f + -8
	*(*int32)(unsafe.Add(a, uint32(J))) = t
	K = f + -4
	aC = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(K))) = J | aC&3
	L = G + 3824
	aD = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(L))) = aD + 1
	*(*int32)(unsafe.Add(a, uint32(t))) = H
	*(*int32)(unsafe.Add(a, uint32(I))) = t
	b = f
q:
	if b != 0 {
		goto r
	}
	N = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < N {
		d = x
		goto a
	}
	O = -1
	P = N + O
	*(*int32)(unsafe.Add(a, uint32(i))) = P
	if P != 0 {
		d = O
		goto a
	}
	Fn2144(m, i)
	a = m.M
	return -1
a:
	return d
m:
	y = Fn3050(m, l1, l2, 0, 16798100, 0)
	a = m.M
	if y != 0 {
		i = y
		goto n
	}
	as = *(*int32)(unsafe.Add(a, uint32(l0+52)))
	if as == 0 {
		goto f
	}
	at = 0
	au = *(*int32)(unsafe.Add(a, _consts[93]))
	if au == at {
		goto f
	}
	s = 0
	l = 20453936
s:
	av = *(*int32)(unsafe.Add(a, uint32(l0+52)))
	z = av + s
	n = *(*int32)(unsafe.Add(a, uint32(z)))
	if n == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = 0
	A = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < A {
		goto d
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = B
	if B != 0 {
		goto d
	}
	Fn2144(m, n)
	a = m.M
d:
	aw = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	ax = *(*int32)(unsafe.Add(a, uint32(l+-28)))
	m.T0[ax].(func(*base.Module, int32, int32))(m, aw, 0)
	a = m.M
	ay = *(*int32)(unsafe.Add(a, uint32(l)))
	if ay != 0 {
		s = s + 4
		l = l + 32
		goto s
	}
f:
	C = l0 + 8
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	if D == 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(D+132))) = 2863
t:
	E = *(*int32)(unsafe.Add(a, uint32(C)))
	if E == 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(E+80))) = 2864
u:
	return -1
r:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = i
	aE = *(*int32)(unsafe.Add(a, uint32(l0+52)))
	e = *(*int32)(unsafe.Add(a, uint32(aE+12)))
	if e != 0 {
		goto v
	}
	Q = 0
	R = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < R {
		d = Q
		goto a
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = S
	if S != 0 {
		d = Q
		goto a
	}
	Fn2144(m, b)
	a = m.M
	return 0
w:
	b = 0
	goto q
o:
	F = Fn4222(m, 20216096, 1)
	a = m.M
	if F != 0 {
		f = F
		goto p
	}
	goto w
v:
	*(*int32)(unsafe.Add(a, uint32(l0+24))) = 1
	T = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < T {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = T + 1
x:
	aF = 0
	aG = *(*int32)(unsafe.Add(a, _consts[0]))
	j = Fn860(m, aG, e, b, aF)
	a = m.M
	U = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < U {
		goto g
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = V
	if V != 0 {
		goto g
	}
	Fn2144(m, e)
	a = m.M
g:
	if j != 0 {
		goto b
	}
	W = 381
	aH = 0
	u = *(*int32)(unsafe.Add(a, _consts[0]))
	X = Fn4110(m, u)
	a = m.M
	c = Fn1776(m)
	a = m.M
	if c == aH {
		goto c
	}
	k = Fn925(m, 16961100, 16962567, W)
	a = m.M
	if k != 0 {
		goto y
	}
	Y = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Y {
		goto c
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Z
	if Z != 0 {
		goto c
	}
	Fn2144(m, c)
	a = m.M
c:
	Fn4131(m, X)
	a = m.M
z:
	h = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if h == 0 {
		goto b
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(h+520)))
	switch aJ {
	case 0:
		goto A
	case 1:
		goto B
	case 2:
		goto C
	case 3:
		goto D
	default:
	}
b:
	*(*int32)(unsafe.Add(a, uint32(l0+24))) = 0
	ag = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < ag {
		goto h
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = ah
	if ah != 0 {
		goto h
	}
	Fn2144(m, b)
	a = m.M
h:
	if j != 0 {
		goto E
	}
	aK = *(*int32)(unsafe.Add(a, uint32(l0+52)))
	if aK == 0 {
		goto i
	}
	aL = 0
	aM = *(*int32)(unsafe.Add(a, _consts[93]))
	if aM == aL {
		goto i
	}
	v = 0
	q = 20453936
F:
	aN = *(*int32)(unsafe.Add(a, uint32(l0+52)))
	ai = aN + v
	r = *(*int32)(unsafe.Add(a, uint32(ai)))
	if r == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = 0
	aj = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aj {
		goto e
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ak
	if ak != 0 {
		goto e
	}
	Fn2144(m, r)
	a = m.M
e:
	aO = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	aP = *(*int32)(unsafe.Add(a, uint32(q+-28)))
	m.T0[aP].(func(*base.Module, int32, int32))(m, aO, 0)
	a = m.M
	aQ = *(*int32)(unsafe.Add(a, uint32(q)))
	if aQ != 0 {
		v = v + 4
		q = q + 32
		goto F
	}
i:
	al = l0 + 8
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	if am == 0 {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(am+132))) = 2863
G:
	an = *(*int32)(unsafe.Add(a, uint32(al)))
	if an == 0 {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(an+80))) = 2864
H:
	return -1
y:
	g = Fn1402(m, u, k, c, 0)
	a = m.M
	aa = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aa {
		goto j
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ab
	if ab != 0 {
		goto j
	}
	Fn2144(m, c)
	a = m.M
j:
	ac = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ac {
		goto k
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ad
	if ad != 0 {
		goto k
	}
	Fn2144(m, k)
	a = m.M
k:
	if g == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(g+20))) = W
	Fn4100(m, u, X)
	a = m.M
	aI = Fn5136(m, g)
	a = m.M
	ae = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ae {
		goto l
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = af
	if af != 0 {
		goto l
	}
	Fn2144(m, g)
	a = m.M
l:
	goto z
B:
	*(*int32)(unsafe.Add(a, uint32(h+520))) = 2
	goto b
C:
	*(*int32)(unsafe.Add(a, uint32(h+304))) = 36
	goto b
D:
	*(*int32)(unsafe.Add(a, uint32(h+520))) = 2
	goto b
A:
	*(*int32)(unsafe.Add(a, uint32(h+304))) = 44
	goto b
E:
	w = 0
	ao = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ao {
		d = w
		goto a
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ap
	if ap != 0 {
		d = w
		goto a
	}
	Fn2144(m, j)
	a = m.M
	d = w
	goto a
}
func Fn6414(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var aS, A, v, d, e, aT, aU, ad, aV, aW, g, F, aX, aY, G, ae int32
	var af, c, H, f, ag, ah, ai, aj, ak, B, al, am, I, C, an, aZ int32
	var ao, a0, a1, w, a2, a3, ap, a4, a5, h, J, a6, a7, K, aq, ar int32
	var as, i, at, a8, a9, au, ba, bb, j, L, bc, bd, N, av, be, x int32
	var bf, bg, aw, bh, bi, k, O, bj, bk, P, ax, y, bl, bm, ay, bn int32
	var bo, l, Q, bp, bq, R, az, z, br, bs, aA, bt, bu, n, S, bv int32
	var bw, T, aB, U, aC, V, aD, bx, o, by, bz, aE, bA, bB, p, W int32
	var bC, bD, X, aF, q, aG, aH, bE, r, bF, bG, aI, bH, bI, s, Y int32
	var bJ, bK, Z, aJ, aa, aK, aL, bL, aM, t, bM, bN, aN, bO, bP, u int32
	var ab, bQ, bR, ac, aO, D, E, bS, aP, aQ, aR, b int32
	_ = be
	if !(1 <= l3) {
		return 0
	}
	aS = *(*int32)(unsafe.Add(a, uint32(l2)))
	A = l3
	v = aS
B:
	d = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	e = base.I32_extend8_s(d)
	if e < 0 {
		goto C
	}
	aT = *(*int32)(unsafe.Add(a, uint32(l4+12)))
	if uint32(aT) < uint32(d) {
		goto D
	}
	aU = *(*int32)(unsafe.Add(a, uint32(l4+16)))
	ad = *(*int32)(unsafe.Add(a, uint32(l4+20)))
	if 0 < aU-ad {
		g = ad
		goto g
	}
D:
	aV = Fn2996(m, l4, 1, d)
	a = m.M
	if 0 <= aV {
		goto E
	}
	ae = -1
F:
	if ae < 0 {
		goto b
	}
	D = 1
	E = -1
f:
	bS = *(*int32)(unsafe.Add(a, uint32(l2)))
	aP = bS + D
	*(*int32)(unsafe.Add(a, uint32(l2))) = aP
	aQ = A + E
	aR = 0
	if aR < aQ {
		A = aQ
		v = aP
		goto B
	}
	b = aR
a:
	return b
c:
	D = 2
	E = -2
	goto f
b:
	b = -4
	goto a
C:
	af = -2
	if A == 1 {
		b = af
		goto a
	}
	c = int32(*(*uint8)(unsafe.Add(a, uint32(v+1))))
	H = (c + -48) & 255
	if 9 < uint32(H) {
		goto G
	}
	if uint32(A) < 4 {
		b = af
		goto a
	}
	f = 1
	if e == -128 {
		b = f
		goto a
	}
	if e == -1 {
		b = f
		goto a
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(v+2))))
	if uint32((ag+1)&255) < 130 {
		b = f
		goto a
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(v+3))))
	if uint32((ah+-58)&255) < 246 {
		b = f
		goto a
	}
	ai = ah + -48
	aj = 127
	ak = ag + aj
	B = (e + aj) & 255
	if 3 < uint32(B) {
		goto H
	}
	al = 255
	am = 10
	I = ak&al*am + (B*am+H)*1260 + ai&al
	if 39419 < uint32(I) {
		b = f
		goto a
	}
	C = 17718436
I:
	an = C + 12
	aZ = int32(*(*uint16)(unsafe.Add(a, uint32(C+32))))
	if uint32(aZ) <= uint32(I&65535) {
		C = an
		goto I
	}
	ao = -4
	a0 = *(*int32)(unsafe.Add(a, uint32(an)))
	a1 = int32(*(*uint16)(unsafe.Add(a, uint32(C+20))))
	w = a0 + I - a1
	a2 = *(*int32)(unsafe.Add(a, uint32(l4+12)))
	if uint32(a2) < uint32(w) {
		goto J
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(l4+16)))
	ap = *(*int32)(unsafe.Add(a, uint32(l4+20)))
	if 0 < a3-ap {
		h = ap
		goto h
	}
J:
	a4 = Fn2996(m, l4, 1, w)
	a = m.M
	if 0 <= a4 {
		goto K
	}
	aq = -1
L:
	if aq < 0 {
		b = ao
		goto a
	}
	D = 4
	E = ao
	goto f
g:
	F = *(*int32)(unsafe.Add(a, uint32(l4+4)))
	aX = *(*int32)(unsafe.Add(a, uint32(l4+8)))
	switch aX + -1 {
	case 0:
		goto M
	case 1:
		goto N
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(F+g<<2))) = d
	G = g
i:
	*(*int32)(unsafe.Add(a, uint32(l4+20))) = G + 1
	ae = 0
	goto F
E:
	aW = *(*int32)(unsafe.Add(a, uint32(l4+20)))
	g = aW
	goto g
N:
	*(*uint16)(unsafe.Add(a, uint32(F+g<<1))) = uint16(d)
	G = g
	goto i
M:
	*(*uint8)(unsafe.Add(a, uint32(F+g))) = uint8(d)
	aY = *(*int32)(unsafe.Add(a, uint32(l4+20)))
	G = aY
	goto i
G:
	be = base.B2i32(e != -95)
	if e != -95 {
		goto j
	}
	if c != 170 {
		goto j
	}
	x = 8212
	bf = *(*int32)(unsafe.Add(a, uint32(l4+12)))
	if uint32(bf) < uint32(x) {
		goto O
	}
	bg = *(*int32)(unsafe.Add(a, uint32(l4+16)))
	aw = *(*int32)(unsafe.Add(a, uint32(l4+20)))
	if 0 < bg-aw {
		k = aw
		goto k
	}
O:
	bh = Fn2996(m, l4, 1, x)
	a = m.M
	if 0 <= bh {
		goto P
	}
	ax = -1
Q:
	if ax < 0 {
		goto b
	}
	goto c
H:
	if uint32(B) < 15 {
		b = f
		goto a
	}
	ar = 10
	as = 255
	i = (B*ar+H)*1260 + ak&as*ar + ai&as + -123464
	if 1114111 < uint32(i) {
		b = f
		goto a
	}
	at = -4
	a8 = *(*int32)(unsafe.Add(a, uint32(l4+12)))
	if uint32(a8) < uint32(i) {
		goto R
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(l4+16)))
	au = *(*int32)(unsafe.Add(a, uint32(l4+20)))
	if 0 < a9-au {
		j = au
		goto l
	}
R:
	ba = Fn2996(m, l4, 1, i)
	a = m.M
	if 0 <= ba {
		goto S
	}
	av = -1
T:
	if av < 0 {
		b = at
		goto a
	}
	D = 4
	E = at
	goto f
h:
	J = *(*int32)(unsafe.Add(a, uint32(l4+4)))
	a6 = *(*int32)(unsafe.Add(a, uint32(l4+8)))
	switch a6 + -1 {
	case 0:
		goto U
	case 1:
		goto V
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(J+h<<2))) = w
	K = h
m:
	*(*int32)(unsafe.Add(a, uint32(l4+20))) = K + 1
	aq = 0
	goto L
K:
	a5 = *(*int32)(unsafe.Add(a, uint32(l4+20)))
	h = a5
	goto h
V:
	*(*uint16)(unsafe.Add(a, uint32(J+h<<1))) = uint16(w)
	K = h
	goto m
U:
	*(*uint8)(unsafe.Add(a, uint32(J+h))) = uint8(w)
	a7 = *(*int32)(unsafe.Add(a, uint32(l4+20)))
	K = a7
	goto m
l:
	L = *(*int32)(unsafe.Add(a, uint32(l4+4)))
	bc = *(*int32)(unsafe.Add(a, uint32(l4+8)))
	switch bc + -1 {
	case 0:
		goto W
	case 1:
		goto X
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(L+j<<2))) = i
	N = j
n:
	*(*int32)(unsafe.Add(a, uint32(l4+20))) = N + 1
	av = 0
	goto T
S:
	bb = *(*int32)(unsafe.Add(a, uint32(l4+20)))
	j = bb
	goto l
X:
	*(*uint16)(unsafe.Add(a, uint32(L+j<<1))) = uint16(i)
	N = j
	goto n
W:
	*(*uint8)(unsafe.Add(a, uint32(L+j))) = uint8(i)
	bd = *(*int32)(unsafe.Add(a, uint32(l4+20)))
	N = bd
	goto n
j:
	if e != -88 {
		goto o
	}
	if c != 68 {
		goto o
	}
	y = 8213
	bl = *(*int32)(unsafe.Add(a, uint32(l4+12)))
	if uint32(bl) < uint32(y) {
		goto Y
	}
	bm = *(*int32)(unsafe.Add(a, uint32(l4+16)))
	ay = *(*int32)(unsafe.Add(a, uint32(l4+20)))
	if 0 < bm-ay {
		l = ay
		goto p
	}
Y:
	bn = Fn2996(m, l4, 1, y)
	a = m.M
	if 0 <= bn {
		goto Z
	}
	az = -1
aa:
	if 0 <= az {
		goto c
	}
	goto b
k:
	O = *(*int32)(unsafe.Add(a, uint32(l4+4)))
	bj = *(*int32)(unsafe.Add(a, uint32(l4+8)))
	switch bj + -1 {
	case 0:
		goto ab
	case 1:
		goto ac
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(O+k<<2))) = x
	P = k
q:
	*(*int32)(unsafe.Add(a, uint32(l4+20))) = P + 1
	ax = 0
	goto Q
P:
	bi = *(*int32)(unsafe.Add(a, uint32(l4+20)))
	k = bi
	goto k
ac:
	*(*uint16)(unsafe.Add(a, uint32(O+k<<1))) = uint16(x)
	P = k
	goto q
ab:
	*(*uint8)(unsafe.Add(a, uint32(O+k))) = uint8(x)
	bk = *(*int32)(unsafe.Add(a, uint32(l4+20)))
	P = bk
	goto q
o:
	if e != -95 {
		goto r
	}
	if c != 164 {
		goto r
	}
	z = 183
	br = *(*int32)(unsafe.Add(a, uint32(l4+12)))
	if uint32(br) < uint32(z) {
		goto ad
	}
	bs = *(*int32)(unsafe.Add(a, uint32(l4+16)))
	aA = *(*int32)(unsafe.Add(a, uint32(l4+20)))
	if 0 < bs-aA {
		n = aA
		goto s
	}
ad:
	bt = Fn2996(m, l4, 1, z)
	a = m.M
	if 0 <= bt {
		goto ae
	}
	aB = -1
af:
	if 0 <= aB {
		goto c
	}
	goto b
p:
	Q = *(*int32)(unsafe.Add(a, uint32(l4+4)))
	bp = *(*int32)(unsafe.Add(a, uint32(l4+8)))
	switch bp + -1 {
	case 0:
		goto ag
	case 1:
		goto ah
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(Q+l<<2))) = y
	R = l
t:
	*(*int32)(unsafe.Add(a, uint32(l4+20))) = R + 1
	az = 0
	goto aa
Z:
	bo = *(*int32)(unsafe.Add(a, uint32(l4+20)))
	l = bo
	goto p
ah:
	*(*uint16)(unsafe.Add(a, uint32(Q+l<<1))) = uint16(y)
	R = l
	goto t
ag:
	*(*uint8)(unsafe.Add(a, uint32(Q+l))) = uint8(y)
	bq = *(*int32)(unsafe.Add(a, uint32(l4+20)))
	R = bq
	goto t
r:
	U = d & 127 << 3
	aC = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[94])))
	if aC == 0 {
		goto d
	}
	V = c ^ 128
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(U)+uint32(_consts[95]))))
	if uint32(V) < uint32(aD) {
		goto d
	}
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(U)+uint32(_consts[96]))))
	if uint32(bx) < uint32(V) {
		goto d
	}
	o = int32(*(*uint16)(unsafe.Add(a, uint32(aC+(V-aD)<<1))))
	if o == 65534 {
		goto d
	}
	by = *(*int32)(unsafe.Add(a, uint32(l4+12)))
	if uint32(by) < uint32(o) {
		goto ai
	}
	bz = *(*int32)(unsafe.Add(a, uint32(l4+16)))
	aE = *(*int32)(unsafe.Add(a, uint32(l4+20)))
	if 0 < bz-aE {
		p = aE
		goto u
	}
ai:
	bA = Fn2996(m, l4, 1, o)
	a = m.M
	if 0 <= bA {
		goto aj
	}
	aF = -1
ak:
	if 0 <= aF {
		goto c
	}
	goto b
s:
	S = *(*int32)(unsafe.Add(a, uint32(l4+4)))
	bv = *(*int32)(unsafe.Add(a, uint32(l4+8)))
	switch bv + -1 {
	case 0:
		goto al
	case 1:
		goto am
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(S+n<<2))) = z
	T = n
v:
	*(*int32)(unsafe.Add(a, uint32(l4+20))) = T + 1
	aB = 0
	goto af
ae:
	bu = *(*int32)(unsafe.Add(a, uint32(l4+20)))
	n = bu
	goto s
am:
	*(*uint16)(unsafe.Add(a, uint32(S+n<<1))) = uint16(z)
	T = n
	goto v
al:
	*(*uint8)(unsafe.Add(a, uint32(S+n))) = uint8(z)
	bw = *(*int32)(unsafe.Add(a, uint32(l4+20)))
	T = bw
	goto v
d:
	q = d << 3
	aG = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[97])))
	if aG == 0 {
		goto e
	}
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(q)+uint32(_consts[98]))))
	if uint32(c) < uint32(aH) {
		goto e
	}
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(q)+uint32(_consts[99]))))
	if uint32(bE) < uint32(c) {
		goto e
	}
	r = int32(*(*uint16)(unsafe.Add(a, uint32(aG+(c-aH)<<1))))
	if r == 65534 {
		goto e
	}
	bF = *(*int32)(unsafe.Add(a, uint32(l4+12)))
	if uint32(bF) < uint32(r) {
		goto an
	}
	bG = *(*int32)(unsafe.Add(a, uint32(l4+16)))
	aI = *(*int32)(unsafe.Add(a, uint32(l4+20)))
	if 0 < bG-aI {
		s = aI
		goto w
	}
an:
	bH = Fn2996(m, l4, 1, r)
	a = m.M
	if 0 <= bH {
		goto ao
	}
	aJ = -1
ap:
	if 0 <= aJ {
		goto c
	}
	goto b
u:
	W = *(*int32)(unsafe.Add(a, uint32(l4+4)))
	bC = *(*int32)(unsafe.Add(a, uint32(l4+8)))
	switch bC + -1 {
	case 0:
		goto aq
	case 1:
		goto ar
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(W+p<<2))) = o
	X = p
x:
	*(*int32)(unsafe.Add(a, uint32(l4+20))) = X + 1
	aF = 0
	goto ak
aj:
	bB = *(*int32)(unsafe.Add(a, uint32(l4+20)))
	p = bB
	goto u
ar:
	*(*uint16)(unsafe.Add(a, uint32(W+p<<1))) = uint16(o)
	X = p
	goto x
aq:
	*(*uint8)(unsafe.Add(a, uint32(W+p))) = uint8(o)
	bD = *(*int32)(unsafe.Add(a, uint32(l4+20)))
	X = bD
	goto x
e:
	aa = 1
	aK = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[100])))
	if aK == 0 {
		b = aa
		goto a
	}
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(q)+uint32(_consts[101]))))
	if uint32(c) < uint32(aL) {
		b = aa
		goto a
	}
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(q)+uint32(_consts[102]))))
	if uint32(bL) < uint32(c) {
		b = aa
		goto a
	}
	aM = 1
	t = int32(*(*uint16)(unsafe.Add(a, uint32(aK+(c-aL)<<(uint(aM)%32)))))
	if t == 65534 {
		b = aM
		goto a
	}
	bM = *(*int32)(unsafe.Add(a, uint32(l4+12)))
	if uint32(bM) < uint32(t) {
		goto as
	}
	bN = *(*int32)(unsafe.Add(a, uint32(l4+16)))
	aN = *(*int32)(unsafe.Add(a, uint32(l4+20)))
	if 0 < bN-aN {
		u = aN
		goto y
	}
as:
	bO = Fn2996(m, l4, 1, t)
	a = m.M
	if 0 <= bO {
		goto at
	}
	aO = -1
au:
	if 0 <= aO {
		goto c
	}
	goto b
w:
	Y = *(*int32)(unsafe.Add(a, uint32(l4+4)))
	bJ = *(*int32)(unsafe.Add(a, uint32(l4+8)))
	switch bJ + -1 {
	case 0:
		goto av
	case 1:
		goto aw
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(Y+s<<2))) = r
	Z = s
z:
	*(*int32)(unsafe.Add(a, uint32(l4+20))) = Z + 1
	aJ = 0
	goto ap
ao:
	bI = *(*int32)(unsafe.Add(a, uint32(l4+20)))
	s = bI
	goto w
aw:
	*(*uint16)(unsafe.Add(a, uint32(Y+s<<1))) = uint16(r)
	Z = s
	goto z
av:
	*(*uint8)(unsafe.Add(a, uint32(Y+s))) = uint8(r)
	bK = *(*int32)(unsafe.Add(a, uint32(l4+20)))
	Z = bK
	goto z
y:
	ab = *(*int32)(unsafe.Add(a, uint32(l4+4)))
	bQ = *(*int32)(unsafe.Add(a, uint32(l4+8)))
	switch bQ + -1 {
	case 0:
		goto ax
	case 1:
		goto ay
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(ab+u<<2))) = t
	ac = u
A:
	*(*int32)(unsafe.Add(a, uint32(l4+20))) = ac + 1
	aO = 0
	goto au
at:
	bP = *(*int32)(unsafe.Add(a, uint32(l4+20)))
	u = bP
	goto y
ay:
	*(*uint16)(unsafe.Add(a, uint32(ab+u<<1))) = uint16(t)
	ac = u
	goto A
ax:
	*(*uint8)(unsafe.Add(a, uint32(ab+u))) = uint8(t)
	bR = *(*int32)(unsafe.Add(a, uint32(l4+20)))
	ac = bR
	goto A
}
func Fn6521(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var A, bm, s, bn, bo, bp, bq, B, C, l, br, bs, X, bt, bu, h int32
	var D, bv, bw, E, Y, Z, F, G, aa, ab, t, bx, by, bz, ac, e int32
	var bA, ad, H, bB, bC, n, ae, af, bD, bE, bF, ag, ah, I, bG, bH int32
	var o, ai, aj, bI, bJ, bK, ak, J, bL, p, al, am, bM, bN, bO, an int32
	var ao, u, q, ap, aq, i, K, ar, bP, bQ, v, L, bR, bS, j, bT int32
	var bU, N, bV, as, bW, bX, bY, f, c, at, au, av, bZ, b0, b1, aw int32
	var d, b2, b3, b4, b5, b6, b7, w, g, ax, ay, az, aA, aB, O, b8 int32
	var b9, aC, ca, cb, cc, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, cd int32
	var aN, aO, ce, cf, aP, aQ, aR, cg, aS, ch, ci, aT, aU, cj, aV, ck int32
	var aW, P, r, cl, cm, cn, x, co, aX, aY, aZ, a0, cp, Q, R, a1 int32
	var cq, y, a2, a3, cr, a4, k, cs, ct, a5, cu, a6, cv, a7, a8, a9 int32
	var S, T, ba, bb, bc, U, bd, cw, be, z, bf, bg, cx, cy, bh, V int32
	var bi, W, bj, bk, bl, b int32
	_, _, _, _, _ = bF, bK, bO, bY, cy
	A = 0
	bm = m.G0
	s = bm - 16
	m.G0 = s
	if A < l3 {
		B = l3
		C = 16935304
		goto f
	}
	switch l3 + 4 {
	case 0:
		goto g
	case 1:
		goto y
	case 2:
		goto z
	case 3:
		b = A
		goto a
	default:
	}
	bo = *(*int32)(unsafe.Add(a, _consts[47]))
	Fn4116(m, bo, 16862687)
	a = m.M
	b = -1
a:
	m.G0 = s + 16
	return b
f:
	if l2 != 3 {
		goto h
	}
	l = 65533
	br = *(*int32)(unsafe.Add(a, uint32(l1+28)))
	if uint32(br) < uint32(l) {
		goto A
	}
	bs = *(*int32)(unsafe.Add(a, uint32(l1+32)))
	X = *(*int32)(unsafe.Add(a, uint32(l1+36)))
	if 0 < bs-X {
		h = X
		goto i
	}
A:
	bt = Fn2996(m, l1+16, 1, l)
	a = m.M
	if 0 <= bt {
		goto B
	}
	Y = -1
C:
	if 0 <= Y {
		goto h
	}
	b = -1
	goto a
z:
	bp = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	bq = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = bp - bq
	C = 16935331
	goto f
g:
	b = -1
	goto a
y:
	bn = *(*int32)(unsafe.Add(a, _consts[47]))
	Fn4116(m, bn, 16862824)
	a = m.M
	goto g
h:
	Z = *(*int32)(unsafe.Add(a, uint32(l1)))
	if l2&-2 != 2 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = Z + B
	b = A
	goto a
i:
	D = *(*int32)(unsafe.Add(a, uint32(l1+20)))
	bv = *(*int32)(unsafe.Add(a, uint32(l1+24)))
	switch bv + -1 {
	case 0:
		goto E
	case 1:
		goto F
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(D+h<<2))) = l
	E = h
j:
	*(*int32)(unsafe.Add(a, uint32(l1+36))) = E + 1
	Y = 0
	goto C
B:
	bu = *(*int32)(unsafe.Add(a, uint32(l1+36)))
	h = bu
	goto i
F:
	*(*uint16)(unsafe.Add(a, uint32(D+h<<1))) = uint16(l)
	E = h
	goto j
E:
	*(*uint8)(unsafe.Add(a, uint32(D+h))) = uint8(l)
	bw = *(*int32)(unsafe.Add(a, uint32(l1+36)))
	E = bw
	goto j
D:
	F = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	G = Z - F
	aa = G + B
	ab = l1 + 12
	t = *(*int32)(unsafe.Add(a, uint32(ab)))
	if t != 0 {
		goto G
	}
	bx = *(*int32)(unsafe.Add(a, uint32(l0)))
	by = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	bz = m.G0
	ac = 32
	e = bz - ac
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e+16))) = aa
	*(*int32)(unsafe.Add(a, uint32(e+20))) = C
	*(*int32)(unsafe.Add(a, uint32(e))) = bx
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = F
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = by - F
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = G
	bA = *(*int32)(unsafe.Add(a, _consts[103]))
	ad = Fn867(m, bA, 16835669, e)
	a = m.M
	m.G0 = e + ac
	*(*int32)(unsafe.Add(a, uint32(ab))) = ad
	if ad == 0 {
		b = -1
		goto a
	}
H:
	K = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	if l2 != 1 {
		goto I
	}
	ar = *(*int32)(unsafe.Add(a, uint32(K+4)))
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(ar+87))))
	if bP&64 == 0 {
		goto J
	}
	Fn4111(m, ar, K)
	a = m.M
K:
	b = -1
	goto a
G:
	H = -1
	bB = 0
	bC = m.G0
	n = bC - 16
	m.G0 = n
	ae = *(*int32)(unsafe.Add(a, uint32(t+4)))
	af = *(*int32)(unsafe.Add(a, _consts[104]))
	if ae == af {
		goto k
	}
	bD = Fn2627(m, ae, af)
	a = m.M
	if bD != 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = 16863807
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = t
	bE = *(*int32)(unsafe.Add(a, _consts[12]))
	bF = Fn4103(m, bE, 16976946, n)
	a = m.M
	ag = -1
L:
	m.G0 = n + 16
	if ag != 0 {
		b = H
		goto a
	}
	ah = l1 + 12
	I = *(*int32)(unsafe.Add(a, uint32(ah)))
	bG = 0
	bH = m.G0
	o = bH - 16
	m.G0 = o
	ai = *(*int32)(unsafe.Add(a, uint32(I+4)))
	aj = *(*int32)(unsafe.Add(a, _consts[104]))
	if ai == aj {
		goto l
	}
	bI = Fn2627(m, ai, aj)
	a = m.M
	if bI != 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = 16863807
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = I
	bJ = *(*int32)(unsafe.Add(a, _consts[12]))
	bK = Fn4103(m, bJ, 16976946, o)
	a = m.M
	ak = -1
M:
	m.G0 = o + 16
	if ak != 0 {
		b = H
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(ah)))
	bL = m.G0
	p = bL - 16
	m.G0 = p
	al = *(*int32)(unsafe.Add(a, uint32(J+4)))
	am = *(*int32)(unsafe.Add(a, _consts[104]))
	if al == am {
		goto m
	}
	bM = Fn2627(m, al, am)
	a = m.M
	if bM != 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = 16863807
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = J
	bN = *(*int32)(unsafe.Add(a, _consts[12]))
	bO = Fn4103(m, bN, 16976946, p)
	a = m.M
	i = -1
b:
	m.G0 = p + 16
	if i != 0 {
		b = H
		goto a
	}
	goto H
k:
	*(*int32)(unsafe.Add(a, uint32(t+44))) = G
	ag = bB
	goto L
l:
	*(*int32)(unsafe.Add(a, uint32(I+48))) = aa
	ak = bG
	goto M
m:
	an = Fn3052(m, C)
	a = m.M
	if an == 0 {
		i = -1
		goto b
	}
	ao = J + 52
	u = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = an
	q = 0
	if u == q {
		i = q
		goto b
	}
	ap = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ap {
		i = q
		goto b
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aq
	if aq != 0 {
		i = q
		goto b
	}
	Fn2144(m, u)
	a = m.M
	i = q
	goto b
I:
	v = -1
	L = Fn3114(m, l2, 0)
	a = m.M
	if L == 0 {
		b = v
		goto a
	}
	bR = 0
	bS = m.G0
	j = bS - 16
	m.G0 = j
	bT = *(*int32)(unsafe.Add(a, _consts[11]))
	bU = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[105])))
	if L != 0 {
		goto N
	}
	N = 16798100
O:
	bV = Fn1869(m, bU, N, j+12)
	a = m.M
	if bV < 0 {
		f = bR
		goto n
	}
	as = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if as != 0 {
		f = as
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = N
	bW = 0
	bX = *(*int32)(unsafe.Add(a, _consts[106]))
	bY = Fn4103(m, bX, 17043047, j)
	a = m.M
	f = bW
n:
	m.G0 = j + 16
	if f == 0 {
		b = v
		goto a
	}
	c = Fn862(m, f, K)
	a = m.M
	at = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < at {
		goto o
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = au
	if au != 0 {
		goto o
	}
	Fn2144(m, f)
	a = m.M
o:
	if c == 0 {
		b = v
		goto a
	}
	av = 4
	bZ = *(*int32)(unsafe.Add(a, uint32(c+av)))
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(bZ+87))))
	if b0&av == 0 {
		goto d
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if b1 != 2 {
		goto d
	}
	aw = 16
	d = *(*int32)(unsafe.Add(a, uint32(c+aw)))
	b2 = *(*int32)(unsafe.Add(a, uint32(d+4)))
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(b2+87))))
	if b3&aw == 0 {
		goto d
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(c+20)))
	b5 = *(*int32)(unsafe.Add(a, uint32(b4+4)))
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(b5+87))))
	if b6&1 != 0 {
		goto P
	}
d:
	b7 = *(*int32)(unsafe.Add(a, _consts[12]))
	Fn4116(m, b7, 16924908)
	a = m.M
p:
	bh = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bh {
		b = v
		goto a
	}
	V = -1
	bi = bh + V
	*(*int32)(unsafe.Add(a, uint32(c))) = bi
	if bi == 0 {
		bl = V
		goto q
	}
	b = V
	goto a
J:
	bQ = *(*int32)(unsafe.Add(a, _consts[12]))
	Fn4116(m, bQ, 16935915)
	a = m.M
	goto K
N:
	N = L
	goto O
q:
	Fn2144(m, c)
	a = m.M
	b = bl
	goto a
Q:
	*(*int32)(unsafe.Add(a, uint32(l1))) = bc
	W = 0
	bj = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bj {
		b = W
		goto a
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bk
	if bk != 0 {
		b = W
		goto a
	}
	bl = W
	goto q
P:
	w = l1 + 16
	g = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if g != 0 {
		goto R
	}
	P = 0
r:
	if P < 0 {
		goto p
	}
	r = *(*int32)(unsafe.Add(a, uint32(c+20)))
	if r != 0 {
		goto S
	}
	Fn4147(m, 16960771, 714)
	a = m.M
s:
	a4 = -1
T:
	k = a4
t:
	if k < 0 {
		goto U
	}
	cs = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	ct = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	T = k
	ba = cs
	bb = ct
V:
	bc = bb + T
	if uint32(bc) <= uint32(ba) {
		goto Q
	}
	U = T
u:
	bd = 0
	cw = *(*int32)(unsafe.Add(a, _consts[0]))
	be = cw + 88
	z = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bd
	if z == bd {
		goto e
	}
	bf = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bf {
		goto e
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bg
	if bg != 0 {
		goto e
	}
	Fn2144(m, z)
	a = m.M
e:
	*(*int32)(unsafe.Add(a, uint32(s))) = U
	cx = *(*int32)(unsafe.Add(a, _consts[14]))
	cy = Fn4103(m, cx, 16845950, s)
	a = m.M
	goto p
R:
	ax = *(*int32)(unsafe.Add(a, uint32(d+16)))
	if ax&64 != 0 {
		O = 127
		goto W
	}
	ay = 2
	az = int32(uint32(ax)>>(uint(ay)%32)) & 7
	if az == ay {
		goto X
	}
	aA = 1114111
Y:
	if az == 1 {
		goto Z
	}
	aB = aA
aa:
	O = aB
W:
	b8 = *(*int32)(unsafe.Add(a, uint32(l1+28)))
	if uint32(b8) < uint32(O) {
		goto ab
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(l1+32)))
	aC = *(*int32)(unsafe.Add(a, uint32(l1+36)))
	if g <= b9-aC {
		aT = aC
		goto v
	}
ab:
	ca = *(*int32)(unsafe.Add(a, uint32(w)))
	if ca != 0 {
		goto w
	}
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(l1+48))))
	if cb != 0 {
		goto w
	}
	cc = 1
	*(*uint8)(unsafe.Add(a, uint32(l1+49))) = uint8(cc)
	aD = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aD {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aD + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(w))) = d
	aE = d + 16
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	if aF&64 != 0 {
		aK = 127
		goto ad
	}
	aG = 2
	aH = int32(uint32(aF)>>(uint(aG)%32)) & 7
	if aH == aG {
		goto ae
	}
	aI = 1114111
af:
	if aH == 1 {
		goto ag
	}
	aJ = aI
ah:
	aK = aJ
ad:
	*(*int32)(unsafe.Add(a, uint32(l1+28))) = aK
	aL = *(*int32)(unsafe.Add(a, uint32(aE)))
	if aL&32 == 0 {
		goto ai
	}
	if aL&64 != 0 {
		goto aj
	}
	aM = 28
ak:
	aN = d + aM
al:
	*(*int32)(unsafe.Add(a, uint32(l1+20))) = aN
	aO = 0
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(l1+49))))
	if ce != 0 {
		aP = aO
		aQ = aO
		goto am
	}
	cf = *(*int32)(unsafe.Add(a, uint32(d+16)))
	aP = int32(uint32(cf)>>2) & 7
	aQ = g
am:
	*(*int32)(unsafe.Add(a, uint32(l1+32))) = aQ
	*(*int32)(unsafe.Add(a, uint32(l1+24))) = aP
	aR = l1 + 36
	cg = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = cg + g
	P = 0
	goto r
X:
	aA = 65535
	goto Y
Z:
	aB = 255
	goto aa
x:
	P = aW
	goto r
v:
	aU = 0
	cj = *(*int32)(unsafe.Add(a, uint32(w)))
	Fn3044(m, cj, aT, d, aU, g)
	a = m.M
	aV = l1 + 36
	ck = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = ck + g
	aW = aU
	goto x
w:
	aS = -1
	ch = Fn2996(m, w, g, O)
	a = m.M
	if ch == aS {
		aW = aS
		goto x
	}
	ci = *(*int32)(unsafe.Add(a, uint32(l1+36)))
	aT = ci
	goto v
ae:
	aI = 65535
	goto af
ag:
	aJ = 255
	goto ah
ai:
	cd = *(*int32)(unsafe.Add(a, uint32(d+28)))
	aN = cd
	goto al
aj:
	aM = 20
	goto ak
U:
	a5 = 0
	cu = *(*int32)(unsafe.Add(a, _consts[0]))
	a6 = *(*int32)(unsafe.Add(a, uint32(cu+88)))
	if a6 == a5 {
		a7 = a5
		goto an
	}
	cv = *(*int32)(unsafe.Add(a, uint32(a6+4)))
	a7 = cv
an:
	if a7 != 0 {
		U = k
		goto u
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	a9 = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	S = a8 - a9 + k
	if S < 0 {
		U = S
		goto u
	}
	T = S
	ba = a8
	bb = a9
	goto V
S:
	cl = *(*int32)(unsafe.Add(a, uint32(r+4)))
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(cl+87))))
	if cm&1 == 0 {
		cn = *(*int32)(unsafe.Add(a, _consts[12]))
		Fn4116(m, cn, 16951298)
		a = m.M
		goto s
	}
	x = *(*int32)(unsafe.Add(a, uint32(r+8)))
	if !(15 < uint32(x)) {
		co = *(*int32)(unsafe.Add(a, uint32(r+12)))
		k = co * (1 - x&3)
		goto t
	}
	aX = 3
	aY = int32(uint32(x) >> (uint(aX) % 32))
	aZ = x & aX
	a0 = aY<<2 + r
	cp = *(*int32)(unsafe.Add(a, uint32(a0+8)))
	Q = cp
	R = a0 + 4
	a1 = aY + -1
ao:
	if 3 < uint32(Q) {
		goto c
	}
	cq = *(*int32)(unsafe.Add(a, uint32(R)))
	y = cq | Q<<30
	a2 = a1 + -1
	if 0 < a2 {
		Q = y
		R = R + -4
		a1 = a2
		goto ao
	}
	if y < 0 {
		goto ap
	}
	k = y * (1 - aZ)
	goto t
c:
	cr = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4116(m, cr, 16803312)
	a = m.M
	goto s
ap:
	if uint32(aZ) < 2 {
		goto c
	}
	a3 = -2147483648
	if y == a3 {
		a4 = a3
		goto T
	}
	goto c
	goto c
}
func Fn6578(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var aV, b, aW, aX, aY, f, aZ, a0, a1, T, a2, U, a3, a4, a5, i int32
	var C, V, a6, a7, a8, W, a9, ba, bb, X, bc, Y, bd, e, D, Z int32
	var E, F, aa, ab, ac, G, ad, be, ae, H, I, bf, bg, bh, bi, J int32
	var af, ag, ah, ai, aj, ak, bj, al, am, an, bk, o, bl, bm, bn, bo int32
	var p, bp, bq, br, ao, ap, bs, bt, aq, bu, ar, bv, bw, K, as, at int32
	var d, bx, q, by, r, bz, au, s, bA, L, g, av, aw, ax, ay, N int32
	var az, aA, aB, O, aC, aD, bB, j, k, aE, P, t, aF, bC, u, bD int32
	var c, v, bE, w, bF, bG, bH, bI, x, bJ, y, bK, aG, z, bL, Q int32
	var h, aH, aI, aJ, aK, R, aL, aM, aN, S, aO, aP, bM, l, aQ, aR int32
	var aS, A, aT, bN, bO, aU, bP, bQ, bR, B, n int32
	_, _, _, _, _ = a2, a5, bm, bq, bG
	aV = m.G0
	b = aV - 320
	m.G0 = b
	aW = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(aW+87))))
	if aX&16 != 0 {
		goto k
	}
	aY = m.G0
	f = aY - 16
	m.G0 = f
	aZ = *(*int32)(unsafe.Add(a, _consts[12]))
	if l1 != 20198636 {
		goto l
	}
	T = 16920033
m:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = T
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 16867139
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 16792816
	*(*int32)(unsafe.Add(a, uint32(f))) = 16879370
	a2 = Fn4103(m, aZ, 16847981, f)
	a = m.M
	m.G0 = f + 16
	n = 0
e:
	m.G0 = b + 320
	return n
k:
	U = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if U == 1 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = U
	a3 = 0
	a4 = *(*int32)(unsafe.Add(a, _consts[12]))
	a5 = Fn4103(m, a4, 16940798, b+48)
	a = m.M
	n = a3
	goto e
l:
	a0 = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	a1 = *(*int32)(unsafe.Add(a, uint32(a0+12)))
	T = a1
	goto m
n:
	i = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	C = i & 32
	switch int32(uint32(i)>>2)&7 + -1 {
	case 0:
		goto o
	case 1:
		goto p
	default:
	}
	if C == 0 {
		goto q
	}
	if i&64 != 0 {
		goto r
	}
	X = 28
s:
	Y = l1 + X
t:
	bd = *(*int32)(unsafe.Add(a, uint32(Y)))
	e = bd
f:
	if l0 == 0 {
		goto g
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if D == 20198044 {
		goto g
	}
	Z = 20198044
	E = *(*int32)(unsafe.Add(a, uint32(D+172)))
	if E != 0 {
		goto u
	}
	F = D
v:
	if F != Z {
		goto w
	}
	I = 1
j:
	if I != 0 {
		goto g
	}
	bf = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	bg = m.T0[bf].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(bg+1))))
	if bh != 0 {
		goto g
	}
	bi = *(*int32)(unsafe.Add(a, _consts[107]))
	n = bi
	goto e
p:
	if C == 0 {
		goto x
	}
	if i&64 != 0 {
		goto y
	}
	W = 28
z:
	a9 = int32(*(*uint16)(unsafe.Add(a, uint32(l1+W))))
	e = a9
	goto f
o:
	if C == 0 {
		goto A
	}
	if i&64 != 0 {
		goto B
	}
	V = 28
C:
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(l1+V))))
	e = a6
	goto f
A:
	a7 = *(*int32)(unsafe.Add(a, uint32(l1+28)))
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(a7))))
	e = a8
	goto f
B:
	V = 20
	goto C
x:
	ba = *(*int32)(unsafe.Add(a, uint32(l1+28)))
	bb = int32(*(*uint16)(unsafe.Add(a, uint32(ba))))
	e = bb
	goto f
y:
	W = 20
	goto z
q:
	bc = *(*int32)(unsafe.Add(a, uint32(l1+28)))
	Y = bc
	goto t
r:
	X = 20
	goto s
g:
	J = e + -44032
	if 11171 < uint32(J) {
		goto D
	}
	af = 65535
	ag = J & af
	ah = 588
	ai = base.I32_div_u_s(ag, ah)
	aj = ai | 4352
	ak = 28
	bj = base.I32_div_u_s((J-ai*ah)&af, ak)
	al = bj + 4449
	am = base.I32_rem_u_s(ag, ak)
	if am == 0 {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = al
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = am + 4519
	an = 16
	bk = m.G0
	o = bk - an
	m.G0 = o
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = b + an
	bl = *(*int32)(unsafe.Add(a, uint32(o)+12))
	bm = Fn12661(m, b+64, 256, 16969809, bl)
	a = m.M
	bn = 0
	*(*uint8)(unsafe.Add(a, uint32(b+319))) = uint8(bn)
	m.G0 = o + 16
F:
	ao = b + 64
	ap = Fn12685(m, ao)
	a = m.M
	if -1 < ap {
		goto G
	}
	bs = 0
	bt = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4116(m, bt, 16900328)
	a = m.M
	ar = bs
H:
	n = ar
	goto e
h:
	I = H
	goto j
u:
	ab = 0
	ac = *(*int32)(unsafe.Add(a, uint32(E+8)))
	if ac < 1 {
		H = ab
		goto h
	}
	G = E + 16
	ad = ac
I:
	be = *(*int32)(unsafe.Add(a, uint32(G)))
	if be == Z {
		goto J
	}
	ae = ad + -1
	if ae == 0 {
		H = ab
		goto h
	}
	G = G + 4
	ad = ae
	goto I
K:
	H = 0
	goto h
w:
	aa = *(*int32)(unsafe.Add(a, uint32(F+128)))
	if aa != 0 {
		F = aa
		goto v
	}
	goto K
J:
	I = 1
	goto j
D:
	if 1114111 < uint32(e) {
		K = 0
		goto L
	}
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(e)>>7))+uint32(_consts[108]))))
	bw = int32(*(*uint16)(unsafe.Add(a, uint32(bv<<8|e&127<<1)+uint32(_consts[109]))))
	K = bw
L:
	as = 2
	at = *(*int32)(unsafe.Add(a, uint32(K<<(uint(as)%32))+uint32(_consts[110])))
	d = *(*int32)(unsafe.Add(a, uint32(at&255<<(uint(as)%32))+uint32(_consts[111])))
	if d&3 == 0 {
		g = d
		goto a
	}
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if bx != 0 {
		goto M
	}
	k = d - d
N:
	if k == 0 {
		goto O
	}
	base.MemoryCopy(m, b+64, d, k)
O:
	aE = int32(uint32(at) >> 8)
	if aE == 0 {
		A = k
		goto P
	}
	P = K<<2 + 18359700
	t = k
	aF = aE + 1
Q:
	if t != 0 {
		goto R
	}
	u = 0
S:
	bD = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bD
	c = b + 64 + u
	v = 256 - u
	bE = m.G0
	w = bE - 16
	m.G0 = w
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = b + 32
	if 2147483646 < uint32(v) {
		goto T
	}
	bF = *(*int32)(unsafe.Add(a, uint32(w)+12))
	bG = Fn12661(m, c, v, 16969819, bF)
	a = m.M
	if v == 0 {
		goto U
	}
T:
	bH = 0
	*(*uint8)(unsafe.Add(a, uint32(c+v+-1))) = uint8(bH)
U:
	m.G0 = w + 16
	if c&3 == 0 {
		h = c
		goto b
	}
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if bI != 0 {
		goto V
	}
	aQ = c - c
W:
	aR = aQ + u
	aS = aF + -1
	if 1 < uint32(aS) {
		P = P + 4
		t = aR
		aF = aS
		goto Q
	}
	A = aR
P:
	aT = b + 64
	if -1 < A {
		goto X
	}
	bN = 0
	bO = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4116(m, bO, 16907809)
	a = m.M
	B = bN
i:
	n = B
	goto e
E:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = al
	*(*int32)(unsafe.Add(a, uint32(b))) = aj
	bo = m.G0
	p = bo - 16
	m.G0 = p
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = b
	bp = *(*int32)(unsafe.Add(a, uint32(p)+12))
	bq = Fn12661(m, b+64, 256, 16969814, bp)
	a = m.M
	br = 0
	*(*uint8)(unsafe.Add(a, uint32(b+319))) = uint8(br)
	m.G0 = p + 16
	goto F
G:
	aq = 0
	bu = Fn3050(m, ao, ap, 1, aq, aq)
	a = m.M
	ar = bu
	goto H
c:
	k = j - d
	goto N
a:
	av = g + -5
	aw = g + -4
Y:
	ax = 4
	ay = av + ax
	N = aw + ax
	az = *(*int32)(unsafe.Add(a, uint32(N)))
	aA = -2139062144
	if (16843008-az|az)&aA == aA {
		av = ay
		aw = N
		goto Y
	}
	aB = ay
	O = N
Z:
	aC = 1
	aD = aB + aC
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	if bB != 0 {
		aB = aD
		O = O + aC
		goto Z
	}
	j = aD
	goto c
M:
	q = d + 1
	if q&3 == 0 {
		g = q
		goto a
	}
	by = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if by == 0 {
		j = q
		goto c
	}
	r = d + 2
	if r&3 == 0 {
		g = r
		goto a
	}
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if bz == 0 {
		j = r
		goto c
	}
	au = 3
	s = d + au
	if s&au == 0 {
		g = s
		goto a
	}
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if bA == 0 {
		j = s
		goto c
	}
	L = d + 4
	if L&3 != 0 {
		j = L
		goto c
	}
	g = L
	goto a
R:
	bC = 32
	*(*uint8)(unsafe.Add(a, uint32(b+64+t))) = uint8(bC)
	u = t + 1
	goto S
d:
	aQ = l - c
	goto W
b:
	aH = h + -5
	aI = h + -4
aa:
	aJ = 4
	aK = aH + aJ
	R = aI + aJ
	aL = *(*int32)(unsafe.Add(a, uint32(R)))
	aM = -2139062144
	if (16843008-aL|aL)&aM == aM {
		aH = aK
		aI = R
		goto aa
	}
	aN = aK
	S = R
ab:
	aO = 1
	aP = aN + aO
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	if bM != 0 {
		aN = aP
		S = S + aO
		goto ab
	}
	l = aP
	goto d
V:
	x = c + 1
	if x&3 == 0 {
		h = x
		goto b
	}
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if bJ == 0 {
		l = x
		goto d
	}
	y = c + 2
	if y&3 == 0 {
		h = y
		goto b
	}
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if bK == 0 {
		l = y
		goto d
	}
	aG = 3
	z = c + aG
	if z&aG == 0 {
		h = z
		goto b
	}
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if bL == 0 {
		l = z
		goto d
	}
	Q = c + 4
	if Q&3 != 0 {
		l = Q
		goto d
	}
	h = Q
	goto b
X:
	if aT != 0 {
		aU = 0
		bP = Fn3050(m, aT, A, 1, aU, aU)
		a = m.M
		B = bP
		goto i
	}
	if A == 0 {
		B = 20275416
		goto i
	}
	bQ = 0
	bR = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4116(m, bR, 16907861)
	a = m.M
	B = bQ
	goto i
}
func Fn6874(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var N, aE, b, aF, aG, j, aH, O, aI, aJ, aK, P, E, aL, c, Q int32
	var aM, aN, d, R, S, T, U, e, aO, aP, aQ, aR, k, aS, aT, aU int32
	var aV, V, aW, aX, aY, aZ, a0, a1, l, W, X, a2, n, a3, a4, a5 int32
	var a6, Y, a7, a8, a9, ba, bb, bc, t, Z, aa, ab, bd, o, be, bf int32
	var bg, bh, ac, bi, bj, bk, bl, bm, bn, v, ad, ae, F, G, H, af int32
	var bo, u, bp, w, x, bq, br, ag, f, ah, I, ai, aj, ak, y, bs int32
	var bt, J, al, am, an, ao, ap, aq, K, ar, bu, as, bv, L, at, p int32
	var q, g, r, au, av, z, A, B, aw, ax, h, i, ay, az, s, bw int32
	var C, aA, aB, D, aC, aD int32
	var bx, by, bz, bA, bB, bC, bD int64
	N = 0
	aE = m.G0
	b = aE - 96
	m.G0 = b
	aF = *(*int32)(unsafe.Add(a, _consts[112]))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aF
	bx = *(*int64)(unsafe.Add(a, _consts[113]))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bx
	by = *(*int64)(unsafe.Add(a, _consts[114]))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = by
	bz = *(*int64)(unsafe.Add(a, _consts[115]))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bz
	bA = *(*int64)(unsafe.Add(a, _consts[116]))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bA
	bB = *(*int64)(unsafe.Add(a, _consts[117]))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bB
	bC = *(*int64)(unsafe.Add(a, _consts[118]))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bC
	bD = *(*int64)(unsafe.Add(a, _consts[119]))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bD
	aG = Fn6812(m, l1, b+24)
	a = m.M
	if aG == N {
		s = N
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aH = *(*int32)(unsafe.Add(a, uint32(b)+72))
	O = 0
	*(*int32)(unsafe.Add(a, uint32(b+92))) = O
	aI = *(*int32)(unsafe.Add(a, uint32(j)))
	if aI != 47 {
		E = O
		goto f
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(j+4)))
	if aJ != 47 {
		E = 1
		goto f
	}
	aK = *(*int32)(unsafe.Add(a, uint32(j+8)))
	if aK == 47 {
		goto p
	}
	P = 2
q:
	E = P
f:
	*(*int32)(unsafe.Add(a, uint32(b+88))) = E
	aL = *(*int32)(unsafe.Add(a, uint32(b)+92))
	c = Fn3047(m, j, aL)
	a = m.M
	if c != 0 {
		goto r
	}
	s = 0
a:
	bw = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fn2365(m, bw)
	a = m.M
	C = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if C == 0 {
		goto c
	}
	aA = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aA {
		goto c
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aB
	if aB != 0 {
		goto c
	}
	Fn2144(m, C)
	a = m.M
c:
	D = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if D == 0 {
		goto d
	}
	aC = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aC {
		goto d
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = aD
	if aD != 0 {
		goto d
	}
	Fn2144(m, D)
	a = m.M
d:
	m.G0 = b + 96
	return s
p:
	P = 1
	goto q
r:
	Q = 0
	aM = *(*int32)(unsafe.Add(a, uint32(b)+92))
	aN = *(*int32)(unsafe.Add(a, uint32(b)+88))
	d = Fn3047(m, j+aM<<2, aN)
	a = m.M
	if d != 0 {
		goto s
	}
	R = 0
	p = R
	q = Q
	g = c
	r = R
b:
	au = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < au {
		goto g
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = av
	if av != 0 {
		goto g
	}
	Fn2144(m, g)
	a = m.M
g:
	if r == 0 {
		h = p
		i = q
		goto e
	}
	z = p
	A = q
	B = r
t:
	aw = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aw {
		h = z
		i = A
		goto e
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = ax
	if ax != 0 {
		h = z
		i = A
		goto e
	}
	Fn2144(m, B)
	a = m.M
	h = z
	i = A
e:
	if h == 0 {
		s = i
		goto a
	}
	ay = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ay {
		s = i
		goto a
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = az
	if az != 0 {
		s = i
		goto a
	}
	Fn2144(m, h)
	a = m.M
	s = i
	goto a
s:
	S = *(*int32)(unsafe.Add(a, uint32(b)+92))
	T = 2
	U = *(*int32)(unsafe.Add(a, uint32(b)+88))
	e = Fn3047(m, j+S<<(uint(T)%32)+U<<(uint(T)%32), aH-(S+U))
	a = m.M
	if e == 0 {
		p = 0
		q = Q
		g = c
		r = d
		goto b
	}
	aO = *(*int32)(unsafe.Add(a, uint32(b)+76))
	aP = *(*int32)(unsafe.Add(a, uint32(aO+4)))
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(aP+87))))
	if aQ&8 != 0 {
		goto u
	}
	F = e
	G = c
	H = d
v:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = H
	*(*int32)(unsafe.Add(a, uint32(b))) = G
	af = 3
	bo = m.G0
	u = bo - 16
	m.G0 = u
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = b
	bp = 0
	w = *(*int32)(unsafe.Add(a, _consts[11]))
	x = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[120])))
	if x == bp {
		goto w
	}
	bq = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[120]))) = bq
	br = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[121]))) = br + -1
	Fn2197(m, x)
	a = m.M
	f = x
x:
	*(*int32)(unsafe.Add(a, uint32(f+12))) = -1
	ah = af
	I = f + 16
	ai = 0
y:
	aj = *(*int32)(unsafe.Add(a, uint32(u)+12))
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = aj + 4
	ak = 1
	y = *(*int32)(unsafe.Add(a, uint32(aj)))
	if ai&ak != 0 {
		J = ak
		goto z
	}
	bs = *(*int32)(unsafe.Add(a, uint32(y+4)))
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(bs+85))))
	J = int32(uint32(bt&64) >> 6)
z:
	al = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < al {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = al + 1
A:
	*(*int32)(unsafe.Add(a, uint32(I))) = y
	am = ah + -1
	if am != 0 {
		ah = am
		I = I + 4
		ai = J
		goto y
	}
	if J == 0 {
		L = f
		goto h
	}
	an = *(*int32)(unsafe.Add(a, _consts[11]))
	ao = *(*int32)(unsafe.Add(a, uint32(an+3836)))
	ap = ao + 4
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	K = f + -8
	*(*int32)(unsafe.Add(a, uint32(aq))) = K
	ar = f + -4
	bu = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = aq | bu&3
	as = an + 3824
	bv = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(as))) = bv + 1
	*(*int32)(unsafe.Add(a, uint32(K))) = ao
	*(*int32)(unsafe.Add(a, uint32(ap))) = K
	L = f
h:
	m.G0 = u + 16
	p = F
	q = L
	g = G
	r = H
	goto b
B:
	at = 0
	p = at
	q = at
	g = l
	r = t
	goto b
u:
	aR = 0
	k = *(*int32)(unsafe.Add(a, _consts[11]))
	aS = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[53])))
	if aS == aR {
		goto C
	}
	aT = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[54])))
	aU = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[55])))
	aV = Fn3092(m, c, aT, aU)
	a = m.M
	l = aV
i:
	W = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < W {
		goto j
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = X
	if X != 0 {
		goto j
	}
	Fn2144(m, c)
	a = m.M
j:
	if l != 0 {
		goto D
	}
	z = e
	A = 0
	B = d
	goto t
C:
	V = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[56])))
	if V != 0 {
		aW = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[55])))
		aX = Fn3093(m, c, V, aW)
		a = m.M
		l = aX
		goto i
	}
	aY = Fn4789(m, k)
	a = m.M
	aZ = *(*int32)(unsafe.Add(a, uint32(aY+76)))
	a0 = Fn3094(m, aZ)
	a = m.M
	a1 = Fn3090(m, c, a0, 0)
	a = m.M
	l = a1
	goto i
D:
	a2 = 0
	n = *(*int32)(unsafe.Add(a, _consts[11]))
	a3 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[53])))
	if a3 == a2 {
		goto E
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[54])))
	a5 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[55])))
	a6 = Fn3092(m, d, a4, a5)
	a = m.M
	t = a6
k:
	Z = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < Z {
		goto l
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aa
	if aa != 0 {
		goto l
	}
	Fn2144(m, d)
	a = m.M
l:
	if t != 0 {
		goto F
	}
	ab = 0
	p = e
	q = ab
	g = l
	r = ab
	goto b
E:
	Y = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[56])))
	if Y != 0 {
		a7 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[55])))
		a8 = Fn3093(m, d, Y, a7)
		a = m.M
		t = a8
		goto k
	}
	a9 = Fn4789(m, n)
	a = m.M
	ba = *(*int32)(unsafe.Add(a, uint32(a9+76)))
	bb = Fn3094(m, ba)
	a = m.M
	bc = Fn3090(m, d, bb, 0)
	a = m.M
	t = bc
	goto k
F:
	bd = 0
	o = *(*int32)(unsafe.Add(a, _consts[11]))
	be = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[53])))
	if be == bd {
		goto G
	}
	bf = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[54])))
	bg = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[55])))
	bh = Fn3092(m, e, bf, bg)
	a = m.M
	v = bh
m:
	ad = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ad {
		goto n
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ae
	if ae != 0 {
		goto n
	}
	Fn2144(m, e)
	a = m.M
n:
	if v == 0 {
		goto B
	}
	F = v
	G = l
	H = t
	goto v
G:
	ac = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[56])))
	if ac != 0 {
		bi = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[55])))
		bj = Fn3093(m, e, ac, bi)
		a = m.M
		v = bj
		goto m
	}
	bk = Fn4789(m, o)
	a = m.M
	bl = *(*int32)(unsafe.Add(a, uint32(bk+76)))
	bm = Fn3094(m, bl)
	a = m.M
	bn = Fn3090(m, e, bm, 0)
	a = m.M
	v = bn
	goto m
o:
	L = 0
	goto h
w:
	ag = Fn4222(m, 20216096, af)
	a = m.M
	if ag != 0 {
		f = ag
		goto x
	}
	goto o
	goto o
}
func Fn6980(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var J, aT, k, K, L, N, aU, d, O, P, aV, E, aW, F, Q, R int32
	var aX, aY, S, T, G, U, V, W, X, Y, v, aZ, Z, aa, H, w int32
	var I, a0, ab, a1, o, i, ac, ad, a2, a3, ae, a4, a5, af, ag, ah int32
	var ai, a6, a7, aj, ak, c, a8, a9, y, ba, bb, bc, p, al, bd, am int32
	var be, an, l, ao, ap, aq, bf, ar, bg, q, j, as, at, bh, bi, au int32
	var bj, bk, av, aw, ax, ay, bl, bm, az, aA, b, aB, aC, bn, bo, z int32
	var bp, bq, br, r, aD, bs, aE, bt, aF, f, aG, bu, A, bv, bw, bx int32
	var s, by, bz, bA, bB, bC, t, aH, bD, aI, bE, aJ, bF, x, B, aK int32
	var bG, aL, aM, e, g, h, aN, aO, C, D, aP, aQ, n, aR, aS, u int32
	_, _, _, _, _ = a5, a7, bk, bm, bA
	J = 0
	aT = m.G0
	k = aT - 16
	m.G0 = k
	K = *(*int32)(unsafe.Add(a, _consts[11]))
	if K != 0 {
		goto p
	}
	Fn4734(m, 16797927, 16865884)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	m.G0 = k + 16
	return u
p:
	L = k + 12
	N = 0
	aU = m.G0
	d = aU - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = N
	O = Fn4775(m, K)
	a = m.M
	if O == N {
		goto f
	}
	P = 0
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = P
	aV = Fn1799(m, O, 20285524, d+8)
	a = m.M
	if aV < P {
		goto f
	}
	E = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if E == 0 {
		goto e
	}
	if E == 20198636 {
		goto e
	}
	aW = Fn3366(m, E, d+12)
	a = m.M
	if -1 < aW {
		goto q
	}
	F = *(*int32)(unsafe.Add(a, uint32(d)+8))
	Q = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < Q {
		goto f
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = R
	if R != 0 {
		goto f
	}
	Fn2144(m, F)
	a = m.M
f:
	*(*int32)(unsafe.Add(a, uint32(L))) = 0
	X = -1
r:
	m.G0 = d + 16
	if X < 0 {
		u = J
		goto b
	}
	Y = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if Y != 0 {
		w = Y
		goto s
	}
	v = Fn3052(m, 16920845)
	a = m.M
	if v != 0 {
		goto t
	}
	H = 0
u:
	if H == 0 {
		u = J
		goto b
	}
	w = H
s:
	I = *(*int32)(unsafe.Add(a, uint32(w+12)))
	if I != 0 {
		goto v
	}
	u = 0
	goto b
e:
	W = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(L))) = W
	X = base.B2i32(W != 0)
	goto r
q:
	aX = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if aX != 20198636 {
		goto i
	}
	aY = 0
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aY
	S = *(*int32)(unsafe.Add(a, _consts[51]))
	if 1073741823 < S {
		goto i
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, _consts[51])) = T
	if T != 0 {
		goto i
	}
	Fn2144(m, 20198636)
	a = m.M
i:
	G = *(*int32)(unsafe.Add(a, uint32(d)+8))
	U = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < U {
		goto e
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = V
	if V != 0 {
		goto e
	}
	Fn2144(m, G)
	a = m.M
	goto e
t:
	aZ = Fn4396(m, v)
	a = m.M
	Z = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < Z {
		goto j
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aa
	if aa != 0 {
		goto j
	}
	Fn2144(m, v)
	a = m.M
j:
	H = aZ
	goto u
v:
	a0 = *(*int32)(unsafe.Add(a, uint32(I+8)))
	ab = 0
	a1 = m.G0
	o = a1 - 32
	m.G0 = o
	i = Fn530(m, l0, a0)
	a = m.M
	if i == ab {
		c = ab
		goto c
	}
	ac = 4
	ad = *(*int32)(unsafe.Add(a, uint32(i+ac)))
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(ad+87))))
	if a2&ac != 0 {
		goto w
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(ad+12)))
	*(*int32)(unsafe.Add(a, uint32(o))) = a3
	ae = 0
	a4 = *(*int32)(unsafe.Add(a, _consts[12]))
	a5 = Fn4103(m, a4, 17026925, o)
	a = m.M
	af = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < af {
		c = ae
		goto c
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ag
	if ag == 0 {
		goto k
	}
	c = ae
c:
	m.G0 = o + 32
	if c != 0 {
		goto x
	}
	n = 0
g:
	aR = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aR {
		u = n
		goto b
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aS
	if aS != 0 {
		u = n
		goto b
	}
	Fn2144(m, w)
	a = m.M
	u = n
	goto b
x:
	a8 = *(*int32)(unsafe.Add(a, uint32(c+20)))
	a9 = m.G0
	y = a9 - 16
	m.G0 = y
	ba = Fn1653(m, a8, y+12)
	a = m.M
	bb = *(*int32)(unsafe.Add(a, uint32(y)+12))
	if bb == 0 {
		p = ba
		goto y
	}
	bc = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4116(m, bc, 16791302)
	a = m.M
	p = -1
y:
	m.G0 = y + 16
	if p != -1 {
		goto z
	}
	al = 0
	bd = *(*int32)(unsafe.Add(a, _consts[0]))
	am = *(*int32)(unsafe.Add(a, uint32(bd+88)))
	if am == al {
		an = al
		goto A
	}
	be = *(*int32)(unsafe.Add(a, uint32(am+4)))
	an = be
A:
	if an == 0 {
		B = c
		goto h
	}
	aL = c
B:
	aM = 0
	e = aL
	g = aM
	h = aM
a:
	aN = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aN {
		goto l
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aO
	if aO != 0 {
		goto l
	}
	Fn2144(m, e)
	a = m.M
l:
	if h == 0 {
		n = g
		goto g
	}
	C = g
	D = h
C:
	aP = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aP {
		n = C
		goto g
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = aQ
	if aQ != 0 {
		n = C
		goto g
	}
	Fn2144(m, D)
	a = m.M
	n = C
	goto g
k:
	Fn2144(m, i)
	a = m.M
	c = 0
	goto c
w:
	ah = *(*int32)(unsafe.Add(a, uint32(i+8)))
	if ah == 2 {
		c = i
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = ah
	ai = 0
	a6 = *(*int32)(unsafe.Add(a, _consts[12]))
	a7 = Fn4103(m, a6, 16942320, o+16)
	a = m.M
	aj = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aj {
		c = ai
		goto c
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ak
	if ak != 0 {
		c = ai
		goto c
	}
	goto k
h:
	aK = 0
	bG = *(*int32)(unsafe.Add(a, _consts[12]))
	Fn4116(m, bG, 16929936)
	a = m.M
	e = B
	g = aK
	h = aK
	goto a
z:
	if 999999 < uint32(p) {
		B = c
		goto h
	}
	l = *(*int32)(unsafe.Add(a, uint32(c+16)))
	ao = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ao {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = ao + 1
D:
	ap = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ap {
		goto m
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aq
	if aq != 0 {
		goto m
	}
	Fn2144(m, c)
	a = m.M
m:
	bf = *(*int32)(unsafe.Add(a, uint32(I+28)))
	ar = 0
	bg = m.G0
	q = bg - 32
	m.G0 = q
	j = Fn530(m, l, bf)
	a = m.M
	if j == ar {
		b = ar
		goto d
	}
	as = 4
	at = *(*int32)(unsafe.Add(a, uint32(j+as)))
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(at+87))))
	if bh&as != 0 {
		goto E
	}
	bi = *(*int32)(unsafe.Add(a, uint32(at+12)))
	*(*int32)(unsafe.Add(a, uint32(q))) = bi
	au = 0
	bj = *(*int32)(unsafe.Add(a, _consts[12]))
	bk = Fn4103(m, bj, 17026925, q)
	a = m.M
	av = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < av {
		b = au
		goto d
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aw
	if aw == 0 {
		goto n
	}
	b = au
d:
	m.G0 = q + 32
	if b == 0 {
		C = 0
		D = l
		goto C
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aB {
		goto o
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aC
	if aC != 0 {
		goto o
	}
	Fn2144(m, l)
	a = m.M
o:
	bn = *(*int32)(unsafe.Add(a, uint32(b+20)))
	bo = m.G0
	z = bo - 16
	m.G0 = z
	bp = Fn1653(m, bn, z+12)
	a = m.M
	bq = *(*int32)(unsafe.Add(a, uint32(z)+12))
	if bq == 0 {
		r = bp
		goto F
	}
	br = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4116(m, br, 16791302)
	a = m.M
	r = -1
F:
	m.G0 = z + 16
	if r != -1 {
		goto G
	}
	aD = 0
	bs = *(*int32)(unsafe.Add(a, _consts[0]))
	aE = *(*int32)(unsafe.Add(a, uint32(bs+88)))
	if aE == aD {
		aF = aD
		goto H
	}
	bt = *(*int32)(unsafe.Add(a, uint32(aE+4)))
	aF = bt
H:
	if aF != 0 {
		aL = b
		goto B
	}
	B = b
	goto h
n:
	Fn2144(m, j)
	a = m.M
	b = 0
	goto d
E:
	ax = *(*int32)(unsafe.Add(a, uint32(j+8)))
	if ax == 2 {
		b = j
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = ax
	ay = 0
	bl = *(*int32)(unsafe.Add(a, _consts[12]))
	bm = Fn4103(m, bl, 16942320, q+16)
	a = m.M
	az = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < az {
		b = ay
		goto d
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aA
	if aA != 0 {
		b = ay
		goto d
	}
	goto n
G:
	if 86399 < uint32(r) {
		B = b
		goto h
	}
	f = *(*int32)(unsafe.Add(a, uint32(b+16)))
	aG = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aG {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = aG + 1
I:
	bu = m.G0
	A = bu - 16
	m.G0 = A
	bv = Fn1653(m, f, A+12)
	a = m.M
	bw = *(*int32)(unsafe.Add(a, uint32(A)+12))
	if bw == 0 {
		s = bv
		goto J
	}
	bx = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4116(m, bx, 16791302)
	a = m.M
	s = -1
J:
	m.G0 = A + 16
	if s == -1 {
		goto K
	}
	if uint32(s+999999999) < 1999999999 {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = s
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = 999999999
	by = 0
	bz = *(*int32)(unsafe.Add(a, _consts[7]))
	bA = Fn4103(m, bz, 16958502, k)
	a = m.M
	e = b
	g = by
	h = f
	goto a
K:
	aH = 0
	bD = *(*int32)(unsafe.Add(a, _consts[0]))
	aI = *(*int32)(unsafe.Add(a, uint32(bD+88)))
	if aI == aH {
		aJ = aH
		goto M
	}
	bE = *(*int32)(unsafe.Add(a, uint32(aI+4)))
	aJ = bE
M:
	if aJ == 0 {
		goto N
	}
	e = b
	g = 0
	h = f
	goto a
L:
	if r|p|s != 0 {
		goto O
	}
	bB = *(*int32)(unsafe.Add(a, _consts[122]))
	if l1 == bB {
		e = b
		g = 20475268
		h = f
		goto a
	}
O:
	bC = *(*int32)(unsafe.Add(a, uint32(l1+152)))
	t = m.T0[bC].(func(*base.Module, int32, int32) int32)(m, l1, 0)
	a = m.M
	if t == 0 {
		e = b
		g = 0
		h = f
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(t+20))) = p
	*(*int32)(unsafe.Add(a, uint32(t+16))) = r
	*(*int32)(unsafe.Add(a, uint32(t+12))) = s
	*(*int32)(unsafe.Add(a, uint32(t+8))) = -1
	e = b
	g = t
	h = f
	goto a
N:
	bF = *(*int32)(unsafe.Add(a, uint32(l1+152)))
	x = m.T0[bF].(func(*base.Module, int32, int32) int32)(m, l1, 0)
	a = m.M
	if x == 0 {
		e = b
		g = 0
		h = f
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(x+20))) = p
	*(*int32)(unsafe.Add(a, uint32(x+16))) = r
	*(*int64)(unsafe.Add(a, uint32(x+8))) = -1
	e = b
	g = x
	h = f
	goto a
}
func Fn7066(m *base.Module, l0 int32) int32 {
	a := m.M
	var aJ, b, aK, C, aL, aM, aN, G, aO, aP, aQ, aR, aS, aT, aU, H int32
	var aV, i, I, aW, aX, J, aY, aZ, K, L, N, O, P, Q, R, a0 int32
	var j, S, a1, a2, T, U, V, a3, k, W, a4, a5, X, c, Y, h int32
	var r, v, a6, D, a7, a8, Z, s, w, a9, aa, ab, ac, ad, ae, l int32
	var af, ag, ba, ah, ai, aj, bb, ak, bc, x, e, al, am, an, bd, n int32
	var ao, be, bf, E, ap, aq, d, bg, ar, o, t, y, bh, F, bi, bj int32
	var as, u, z, bk, at, au, av, aw, ax, p, ay, az, bl, aA, aB, aC int32
	var bm, aD, bn, A, f, aE, aF, bo, q, aG, bp, bq, B, aH, aI, g int32
	aJ = m.G0
	b = aJ - 128
	m.G0 = b
	aK = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	C = *(*int32)(unsafe.Add(a, uint32(aK+12)))
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(l0+21))))
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(l0+20))))
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(l0+22))))
	G = aL<<8 | aM<<16 | aN
	if G == 0 {
		goto j
	}
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(l0+14))))
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(l0+13))))
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(l0+15))))
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(l0+16))))
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(l0+17))))
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(l0+18))))
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(l0+19))))
	*(*int32)(unsafe.Add(a, uint32(b+124))) = G
	*(*int32)(unsafe.Add(a, uint32(b+120))) = aU
	H = b + 96
	*(*int32)(unsafe.Add(a, uint32(b+116))) = aT
	*(*int32)(unsafe.Add(a, uint32(b+112))) = aS
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aR
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aQ
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aO | aP<<8
	aV = m.G0
	i = aV - 48
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = H
	I = i + 12
	Fn2994(m, I)
	a = m.M
	aW = Fn3065(m, I, 17036309, H)
	a = m.M
	if -1 < aW {
		goto k
	}
	Fn2998(m, i+12)
	a = m.M
	J = 0
l:
	m.G0 = i + 48
	c = J
f:
	if c != 0 {
		goto m
	}
	g = 0
a:
	m.G0 = b + 128
	return g
j:
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(l0+13))))
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(l0+14))))
	K = aY<<8 | aZ
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0+18))))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l0+17))))
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l0+16))))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l0+15))))
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(l0+19))))
	if Q == 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b+88))) = Q
	*(*int32)(unsafe.Add(a, uint32(b+84))) = L
	*(*int32)(unsafe.Add(a, uint32(b+80))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = C
	R = b + 64
	a0 = m.G0
	j = a0 - 48
	m.G0 = j
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = R
	S = j + 12
	Fn2994(m, S)
	a = m.M
	a1 = Fn3065(m, S, 17036282, R)
	a = m.M
	if -1 < a1 {
		goto o
	}
	Fn2998(m, j+12)
	a = m.M
	T = 0
p:
	m.G0 = j + 48
	c = T
	goto f
k:
	aX = Fn3011(m, i+12)
	a = m.M
	J = aX
	goto l
n:
	*(*int32)(unsafe.Add(a, uint32(b+52))) = L
	U = 48
	*(*int32)(unsafe.Add(a, uint32(b+U))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = C
	V = b + 32
	a3 = m.G0
	k = a3 - U
	m.G0 = k
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = V
	W = k + 12
	Fn2994(m, W)
	a = m.M
	a4 = Fn3065(m, W, 17036259, V)
	a = m.M
	if -1 < a4 {
		goto q
	}
	Fn2998(m, k+12)
	a = m.M
	X = 0
r:
	m.G0 = k + 48
	c = X
	goto f
o:
	a2 = Fn3011(m, j+12)
	a = m.M
	T = a2
	goto p
q:
	a5 = Fn3011(m, k+12)
	a = m.M
	X = a5
	goto r
m:
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(l0+23))))
	if Y == 0 {
		d = c
		goto s
	}
	h = 0
	r = *(*int32)(unsafe.Add(a, uint32(c+8)))
	v = r + -1
	if v < r {
		goto t
	}
	a6 = Fn3182(m, c)
	a = m.M
	e = a6
b:
	al = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < al {
		goto g
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = am
	if am != 0 {
		goto g
	}
	Fn2144(m, c)
	a = m.M
g:
	if e == 0 {
		g = h
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = e
	an = b + 16
	bd = m.G0
	n = bd - 48
	m.G0 = n
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = an
	ao = n + 12
	Fn2994(m, ao)
	a = m.M
	be = Fn3065(m, ao, 17035331, an)
	a = m.M
	if -1 < be {
		goto u
	}
	Fn2998(m, n+12)
	a = m.M
	E = 0
v:
	m.G0 = n + 48
	ap = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ap {
		goto h
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aq
	if aq != 0 {
		goto h
	}
	Fn2144(m, e)
	a = m.M
h:
	if E == 0 {
		g = h
		goto a
	}
	d = E
s:
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(l0+12))))
	if bg != 0 {
		goto w
	}
	g = d
	goto a
t:
	if v < r {
		goto x
	}
	D = r
y:
	if !(-1 < D) {
		a7 = 0
		a8 = *(*int32)(unsafe.Add(a, _consts[14]))
		Fn4116(m, a8, 16929449)
		a = m.M
		e = a7
		goto b
	}
	Z = 20275416
	if v < h {
		x = Z
		goto d
	}
	if r <= h {
		x = Z
		goto d
	}
	s = D - h
	w = *(*int32)(unsafe.Add(a, uint32(c+16)))
	if w&64 == 0 {
		goto z
	}
	if w&32 == 0 {
		goto A
	}
	aa = c + 20
B:
	ab = aa + h
	if s != 1 {
		goto C
	}
	ac = int32(*(*int8)(unsafe.Add(a, uint32(ab))))
	ad = ac & 255
	if ac < 0 {
		goto D
	}
	ae = ad*24 + 20302276
E:
	e = ae
	goto b
x:
	D = v
	goto y
d:
	e = x
	goto b
z:
	ai = c + 28
	aj = int32(uint32(w)>>2) & 7
	if w&32 != 0 {
		ak = ai
		goto F
	}
	bb = *(*int32)(unsafe.Add(a, uint32(ai)))
	ak = bb
F:
	bc = Fn3056(m, aj, ak+aj*h, s)
	a = m.M
	x = bc
	goto d
A:
	a9 = *(*int32)(unsafe.Add(a, uint32(c+28)))
	aa = a9
	goto B
C:
	l = Fn3042(m, s, 127)
	a = m.M
	if l != 0 {
		goto G
	}
	e = 0
	goto b
D:
	ae = ad<<5 + 20301252
	goto E
G:
	af = *(*int32)(unsafe.Add(a, uint32(l+16)))
	if af&32 == 0 {
		goto H
	}
	if af&64 != 0 {
		goto I
	}
	ag = 28
J:
	ah = l + ag
K:
	if s == 0 {
		x = l
		goto d
	}
	base.MemoryCopy(m, ah, ab, s)
	e = l
	goto b
H:
	ba = *(*int32)(unsafe.Add(a, uint32(l+28)))
	ah = ba
	goto K
I:
	ag = 20
	goto J
u:
	bf = Fn3011(m, n+12)
	a = m.M
	E = bf
	goto v
w:
	ar = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	if ar == 20198636 {
		g = d
		goto a
	}
	o = 0
	t = *(*int32)(unsafe.Add(a, uint32(d+8)))
	y = t + -1
	if y < t {
		goto L
	}
	bh = Fn3182(m, d)
	a = m.M
	f = bh
c:
	aE = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aE {
		goto i
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aF
	if aF != 0 {
		goto i
	}
	Fn2144(m, d)
	a = m.M
i:
	if f == 0 {
		g = o
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ar
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	bo = m.G0
	q = bo - 48
	m.G0 = q
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = b
	aG = q + 12
	Fn2994(m, aG)
	a = m.M
	bp = Fn3065(m, aG, 17037294, b)
	a = m.M
	if -1 < bp {
		goto M
	}
	Fn2998(m, q+12)
	a = m.M
	B = 0
N:
	m.G0 = q + 48
	aH = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aH {
		g = B
		goto a
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aI
	if aI != 0 {
		g = B
		goto a
	}
	Fn2144(m, f)
	a = m.M
	g = B
	goto a
L:
	if y < t {
		goto O
	}
	F = t
P:
	if !(-1 < F) {
		bi = 0
		bj = *(*int32)(unsafe.Add(a, _consts[14]))
		Fn4116(m, bj, 16929449)
		a = m.M
		f = bi
		goto c
	}
	as = 20275416
	if y < o {
		A = as
		goto e
	}
	if t <= o {
		A = as
		goto e
	}
	u = F - o
	z = *(*int32)(unsafe.Add(a, uint32(d+16)))
	if z&64 == 0 {
		goto Q
	}
	if z&32 == 0 {
		goto R
	}
	at = d + 20
S:
	au = at + o
	if u != 1 {
		goto T
	}
	av = int32(*(*int8)(unsafe.Add(a, uint32(au))))
	aw = av & 255
	if av < 0 {
		goto U
	}
	ax = aw*24 + 20302276
V:
	f = ax
	goto c
O:
	F = y
	goto P
e:
	f = A
	goto c
Q:
	aB = d + 28
	aC = int32(uint32(z)>>2) & 7
	if z&32 != 0 {
		aD = aB
		goto W
	}
	bm = *(*int32)(unsafe.Add(a, uint32(aB)))
	aD = bm
W:
	bn = Fn3056(m, aC, aD+aC*o, u)
	a = m.M
	A = bn
	goto e
R:
	bk = *(*int32)(unsafe.Add(a, uint32(d+28)))
	at = bk
	goto S
T:
	p = Fn3042(m, u, 127)
	a = m.M
	if p != 0 {
		goto X
	}
	f = 0
	goto c
U:
	ax = aw<<5 + 20301252
	goto V
X:
	ay = *(*int32)(unsafe.Add(a, uint32(p+16)))
	if ay&32 == 0 {
		goto Y
	}
	if ay&64 != 0 {
		goto Z
	}
	az = 28
aa:
	aA = p + az
ab:
	if u == 0 {
		A = p
		goto e
	}
	base.MemoryCopy(m, aA, au, u)
	f = p
	goto c
Y:
	bl = *(*int32)(unsafe.Add(a, uint32(p+28)))
	aA = bl
	goto ab
Z:
	az = 20
	goto aa
M:
	bq = Fn3011(m, q+12)
	a = m.M
	B = bq
	goto N
}
func Fn7569(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aW, P, k, aX, v, Q, R, l, aj, w, S, b, f, T, U, x int32
	var y, aY, aZ, a0, a1, g, V, W, z, A, a2, a3, a4, a5, h, o int32
	var X, Y, B, C, a6, a7, a8, a9, i, Z, aa, ba, bb, bc, bd, ab int32
	var ac, D, E, be, bf, bg, bh, j, bi, bj, ak, ad, bk, bl, F, G int32
	var al, am, bm, bn, bo, H, bp, an, ao, ap, aq, bq, ae, af, ar, br int32
	var I, as, at, bs, au, J, av, bt, aw, bu, ax, ay, bv, az, K, aA int32
	var aB, ag, ah, aC, aD, aE, bw, bx, aF, aG, p, c, q, r, s, aH int32
	var e, aI, L, by, N, bz, bA, bB, aJ, bC, aK, bD, aL, aM, bE, aN int32
	var O, aO, aP, aQ, aR, d, t, bF, u, aS, aT, ai, aU, aV, n int32
	aW = m.G0
	P = aW - 16
	m.G0 = P
	k = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if l2 == 0 {
		goto u
	}
	aX = *(*int32)(unsafe.Add(a, uint32(l2+8)))
	Q = l1 + 16
	R = aX + k
n:
	l = 0
	aj = Fn4244(m, Q, k, l2, l, 20491328, l, 2, l, l, P+8)
	a = m.M
	if aj == l {
		n = l
		goto e
	}
	w = aj
	S = R
v:
	if S != 0 {
		goto w
	}
	aF = 20252432
x:
	aG = 0
	p = aG
	c = aF
	q = 1
	r = 1
	s = aG
f:
	aH = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aH {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aH + 1
y:
	if q != 0 {
		goto z
	}
	e = p
A:
	aI = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aI {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = aI + 1
B:
	L = 2147483647
	if r == 0 {
		d = c
		t = L
		goto g
	}
	by = m.G0
	N = by - 16
	m.G0 = N
	bz = Fn1653(m, e, N+12)
	a = m.M
	bA = *(*int32)(unsafe.Add(a, uint32(N)+12))
	if bA == 0 {
		goto C
	}
	bB = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4116(m, bB, 16900847)
	a = m.M
C:
	m.G0 = N + 16
	switch bz + 1 {
	case 0:
		goto D
	default:
		d = c
		t = L
	case 2:
		goto E
	}
g:
	bF = *(*int32)(unsafe.Add(a, uint32(l0+152)))
	u = m.T0[bF].(func(*base.Module, int32, int32) int32)(m, l0, 0)
	a = m.M
	if u != 0 {
		goto F
	}
	if d == 0 {
		goto h
	}
	aS = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aS {
		goto h
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aT
	if aT != 0 {
		goto h
	}
	Fn2144(m, d)
	a = m.M
h:
	ai = 0
	aU = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aU {
		n = ai
		goto e
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aV
	if aV != 0 {
		n = ai
		goto e
	}
	Fn2144(m, e)
	a = m.M
	n = ai
e:
	m.G0 = P + 16
	return n
u:
	v = l1 + 16
	if v == 0 {
		Q = v
		R = k
		goto n
	}
	if 3 <= uint32(k) {
		Q = v
		R = k
		goto n
	}
	w = v
	S = k
	goto v
w:
	b = *(*int32)(unsafe.Add(a, uint32(w)))
	if b == 0 {
		goto G
	}
	if S == 1 {
		goto H
	}
	f = *(*int32)(unsafe.Add(a, uint32(w+4)))
	T = 0
	if b == T {
		g = T
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(b+4)))
	x = *(*int32)(unsafe.Add(a, uint32(U+48)))
	if x == 0 {
		g = T
		goto a
	}
	y = 1
	aY = *(*int32)(unsafe.Add(a, uint32(x+132)))
	if aY != 0 {
		g = y
		goto a
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(x+64)))
	if aZ != 0 {
		g = y
		goto a
	}
	if U == 20158236 {
		g = y
		goto a
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(x+72)))
	if a0 != 0 {
		g = y
		goto a
	}
	a1 = Fn2627(m, U, 20158236)
	a = m.M
	g = base.B2i32(a1 != 0)
a:
	if g == 0 {
		goto i
	}
	if f == 0 {
		goto o
	}
	V = 0
	if f == V {
		h = V
		goto b
	}
	W = *(*int32)(unsafe.Add(a, uint32(f+4)))
	z = *(*int32)(unsafe.Add(a, uint32(W+48)))
	if z == 0 {
		h = V
		goto b
	}
	A = 1
	a2 = *(*int32)(unsafe.Add(a, uint32(z+132)))
	if a2 != 0 {
		h = A
		goto b
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(z+64)))
	if a3 != 0 {
		h = A
		goto b
	}
	if W == 20158236 {
		h = A
		goto b
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(z+72)))
	if a4 != 0 {
		h = A
		goto b
	}
	a5 = Fn2627(m, W, 20158236)
	a = m.M
	h = base.B2i32(a5 != 0)
b:
	if h != 0 {
		goto I
	}
i:
	bw = 0
	bx = *(*int32)(unsafe.Add(a, _consts[12]))
	Fn4116(m, bx, 16951423)
	a = m.M
	n = bw
	goto e
p:
	p = aC
	c = b
	q = aD
	r = 0
	s = aE
	goto f
j:
	aC = ag
	aD = ah
	aE = 0
	goto p
q:
	al = -1
	am = 1
	if b != 0 {
		goto J
	}
	Fn4147(m, 16960771, 714)
	a = m.M
r:
	au = -1
K:
	J = au
s:
	if J == -1 {
		goto L
	}
	p = F
	c = b
	q = G
	r = am
	s = J
	goto f
M:
	ad = 0
	bk = *(*int32)(unsafe.Add(a, uint32(f+4)))
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(bk+87))))
	if bl&1 == ad {
		ag = f
		ah = ad
		goto j
	}
	F = f
	G = ad
	goto q
N:
	ab = 0
	if o == ab {
		j = ab
		goto c
	}
	ac = *(*int32)(unsafe.Add(a, uint32(o+4)))
	D = *(*int32)(unsafe.Add(a, uint32(ac+48)))
	if D == 0 {
		j = ab
		goto c
	}
	E = 1
	be = *(*int32)(unsafe.Add(a, uint32(D+132)))
	if be != 0 {
		j = E
		goto c
	}
	bf = *(*int32)(unsafe.Add(a, uint32(D+64)))
	if bf != 0 {
		j = E
		goto c
	}
	if ac == 20158236 {
		j = E
		goto c
	}
	bg = *(*int32)(unsafe.Add(a, uint32(D+72)))
	if bg != 0 {
		j = E
		goto c
	}
	bh = Fn2627(m, ac, 20158236)
	a = m.M
	j = base.B2i32(bh != 0)
c:
	if j == 0 {
		goto i
	}
	bi = *(*int32)(unsafe.Add(a, uint32(o+4)))
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(bi+87))))
	ak = 0
	p = o
	c = 20252432
	q = ak
	r = bj & 1
	s = ak
	goto f
I:
	bc = *(*int32)(unsafe.Add(a, uint32(b+4)))
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(bc+87))))
	if bd&1 != 0 {
		goto M
	}
	ag = f
	ah = 0
	goto j
o:
	Z = 1
	aa = 0
	ba = *(*int32)(unsafe.Add(a, uint32(b+4)))
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(ba+87))))
	if bb&Z == aa {
		ag = aa
		ah = Z
		goto j
	}
	F = aa
	G = Z
	goto q
H:
	X = 0
	if b == X {
		i = X
		goto d
	}
	Y = *(*int32)(unsafe.Add(a, uint32(b+4)))
	B = *(*int32)(unsafe.Add(a, uint32(Y+48)))
	if B == 0 {
		i = X
		goto d
	}
	C = 1
	a6 = *(*int32)(unsafe.Add(a, uint32(B+132)))
	if a6 != 0 {
		i = C
		goto d
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(B+64)))
	if a7 != 0 {
		i = C
		goto d
	}
	if Y == 20158236 {
		i = C
		goto d
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(B+72)))
	if a8 != 0 {
		i = C
		goto d
	}
	a9 = Fn2627(m, Y, 20158236)
	a = m.M
	i = base.B2i32(a9 != 0)
d:
	if i == 0 {
		goto i
	}
	goto o
G:
	o = *(*int32)(unsafe.Add(a, uint32(w+4)))
	if o != 0 {
		goto N
	}
	aF = 20252432
	goto x
L:
	av = 0
	bt = *(*int32)(unsafe.Add(a, _consts[0]))
	aw = *(*int32)(unsafe.Add(a, uint32(bt+88)))
	if aw == av {
		ax = av
		goto O
	}
	bu = *(*int32)(unsafe.Add(a, uint32(aw+4)))
	ax = bu
O:
	if ax == 0 {
		p = F
		c = b
		q = G
		r = am
		s = al
		goto f
	}
	ay = 0
	bv = *(*int32)(unsafe.Add(a, _consts[0]))
	az = bv + 88
	K = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(az))) = ay
	if K == ay {
		goto k
	}
	aA = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < aA {
		goto k
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = aB
	if aB != 0 {
		goto k
	}
	Fn2144(m, K)
	a = m.M
k:
	aC = F
	aD = G
	aE = al
	goto p
J:
	bm = *(*int32)(unsafe.Add(a, uint32(b+4)))
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(bm+87))))
	if bn&1 == 0 {
		bo = *(*int32)(unsafe.Add(a, _consts[12]))
		Fn4116(m, bo, 16951298)
		a = m.M
		goto r
	}
	H = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if !(15 < uint32(H)) {
		bp = *(*int32)(unsafe.Add(a, uint32(b+12)))
		J = bp * (1 - H&3)
		goto s
	}
	an = 3
	ao = int32(uint32(H) >> (uint(an) % 32))
	ap = H & an
	aq = ao<<2 + b
	bq = *(*int32)(unsafe.Add(a, uint32(aq+8)))
	ae = bq
	af = aq + 4
	ar = ao + -1
P:
	if 3 < uint32(ae) {
		goto l
	}
	br = *(*int32)(unsafe.Add(a, uint32(af)))
	I = br | ae<<30
	as = ar + -1
	if 0 < as {
		ae = I
		af = af + -4
		ar = as
		goto P
	}
	if I < 0 {
		goto Q
	}
	J = I * (1 - ap)
	goto s
l:
	bs = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4116(m, bs, 16803312)
	a = m.M
	goto r
Q:
	if uint32(ap) < 2 {
		goto l
	}
	at = -2147483648
	if I == at {
		au = at
		goto K
	}
	goto l
z:
	e = 20252448
	goto A
E:
	aQ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aQ {
		goto t
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aR
	if aR != 0 {
		goto t
	}
	Fn2144(m, c)
	a = m.M
t:
	d = 0
	t = s
	goto g
D:
	aJ = 0
	bC = *(*int32)(unsafe.Add(a, _consts[0]))
	aK = *(*int32)(unsafe.Add(a, uint32(bC+88)))
	if aK == aJ {
		aL = aJ
		goto R
	}
	bD = *(*int32)(unsafe.Add(a, uint32(aK+4)))
	aL = bD
R:
	if aL == 0 {
		d = c
		t = L
		goto g
	}
	aM = 0
	bE = *(*int32)(unsafe.Add(a, _consts[0]))
	aN = bE + 88
	O = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = aM
	if O == aM {
		goto m
	}
	aO = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < aO {
		goto m
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = aP
	if aP != 0 {
		goto m
	}
	Fn2144(m, O)
	a = m.M
m:
	d = c
	t = L
	goto g
F:
	*(*int32)(unsafe.Add(a, uint32(u+16))) = e
	*(*int32)(unsafe.Add(a, uint32(u+12))) = d
	*(*int32)(unsafe.Add(a, uint32(u+8))) = t
	n = u
	goto e
}
func Fn7638(m *base.Module, l0 int32) int32 {
	a := m.M
	var p, b, az, c, aA, A, B, h, C, D, aB, i, q, E, F, aC int32
	var G, H, aD, I, aE, J, v, K, L, j, N, aF, O, P, f, Q int32
	var w, R, S, T, r, aG, U, V, W, X, Y, aH, Z, aI, aJ, aK int32
	var s, t, aL, aM, aa, ab, x, k, ac, ad, ae, af, ag, y, ah, aN int32
	var ai, aO, d, aj, ak, l, al, am, aP, n, u, an, ao, aQ, ap, aq int32
	var aR, ar, aS, as, z, at, au, o, av, aT, aw, ax, g, ay, e int32
	p = 0
	b = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if b == p {
		e = p
		goto a
	}
	az = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if az == 0 {
		e = p
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	aA = *(*int32)(unsafe.Add(a, uint32(c)))
	if aA != 1 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 2
	if b < 1 {
		goto i
	}
	A = l0 + 24
	B = l0 + 12
	h = 16
	C = b
j:
	D = l0 + 16
	aB = *(*int32)(unsafe.Add(a, uint32(D)))
	i = *(*int32)(unsafe.Add(a, uint32(aB+h)))
	if i != 0 {
		goto k
	}
	q = *(*int32)(unsafe.Add(a, uint32(A)))
	E = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < E {
		f = q
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = E + 1
	f = q
b:
	Q = c + h
	w = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = f
	R = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < R {
		goto e
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = S
	if S != 0 {
		goto e
	}
	Fn2144(m, w)
	a = m.M
e:
	T = C + -1
	if T != 0 {
		h = h + 4
		C = T
		goto j
	}
i:
	*(*int32)(unsafe.Add(a, uint32(c+12))) = -1
	r = c + -8
	aG = *(*int32)(unsafe.Add(a, uint32(r)))
	if aG == 0 {
		goto l
	}
	return c
a:
	return e
h:
	if b != 0 {
		goto m
	}
	d = 20309452
d:
	if d == 0 {
		e = p
		goto a
	}
	if b < 1 {
		goto n
	}
	aj = l0 + 24
	ak = l0 + 12
	l = 16
	al = b
o:
	am = l0 + 16
	aP = *(*int32)(unsafe.Add(a, uint32(am)))
	n = *(*int32)(unsafe.Add(a, uint32(aP+l)))
	if n != 0 {
		goto p
	}
	u = *(*int32)(unsafe.Add(a, uint32(aj)))
	an = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < an {
		g = u
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = an + 1
	g = u
c:
	*(*int32)(unsafe.Add(a, uint32(d+l))) = g
	ay = al + -1
	if ay != 0 {
		l = l + 4
		al = ay
		goto o
	}
n:
	e = d
	goto a
k:
	F = Fn572(m, i)
	a = m.M
	if F != 0 {
		f = F
		goto b
	}
	aC = *(*int32)(unsafe.Add(a, uint32(B)))
	G = aC + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = G
	if G == 0 {
		goto q
	}
	H = 0
	aD = *(*int32)(unsafe.Add(a, _consts[0]))
	I = *(*int32)(unsafe.Add(a, uint32(aD+88)))
	if I == H {
		J = H
		goto r
	}
	aE = *(*int32)(unsafe.Add(a, uint32(I+4)))
	J = aE
r:
	if J == 0 {
		goto s
	}
q:
	v = 0
	*(*int32)(unsafe.Add(a, uint32(l0+12))) = v
	K = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < K {
		e = v
		goto a
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = L
	if L != 0 {
		e = v
		goto a
	}
	Fn2144(m, c)
	a = m.M
	return 0
s:
	j = *(*int32)(unsafe.Add(a, uint32(A)))
	N = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < N {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = N + 1
t:
	aF = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(aF+h))) = 0
	O = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < O {
		f = j
		goto b
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = P
	if P != 0 {
		f = j
		goto b
	}
	Fn2144(m, i)
	a = m.M
	f = j
	goto b
l:
	U = *(*int32)(unsafe.Add(a, _consts[11]))
	V = *(*int32)(unsafe.Add(a, uint32(U+3836)))
	W = V + 4
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(X))) = r
	Y = c + -4
	aH = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = X | aH&3
	Z = U + 3824
	aI = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = aI + 1
	*(*int32)(unsafe.Add(a, uint32(r))) = V
	*(*int32)(unsafe.Add(a, uint32(W))) = r
	return c
m:
	if !(-1 < b) {
		Fn4147(m, 16960884, 40)
		a = m.M
		d = 0
		goto d
	}
	if 20 < uint32(b) {
		goto u
	}
	aJ = 0
	aK = *(*int32)(unsafe.Add(a, _consts[11]))
	s = aK + b<<3
	t = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[29])))
	if t == aJ {
		goto f
	}
	aL = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[29]))) = aL
	aM = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[30]))) = aM + -1
	Fn2197(m, t)
	a = m.M
	x = t
v:
	*(*int32)(unsafe.Add(a, uint32(x+12))) = -1
	k = x
w:
	ac = b << 2
	if ac == 0 {
		goto x
	}
	base.MemoryFill(m, k+16, int32(0), ac)
x:
	ad = *(*int32)(unsafe.Add(a, _consts[11]))
	ae = *(*int32)(unsafe.Add(a, uint32(ad+3836)))
	af = ae + 4
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	y = k + -8
	*(*int32)(unsafe.Add(a, uint32(ag))) = y
	ah = k + -4
	aN = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = ag | aN&3
	ai = ad + 3824
	aO = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = aO + 1
	*(*int32)(unsafe.Add(a, uint32(y))) = ae
	*(*int32)(unsafe.Add(a, uint32(af))) = y
	d = k
	goto d
g:
	d = 0
	goto d
y:
	ab = Fn4137(m)
	a = m.M
	if ab != 0 {
		k = ab
		goto w
	}
	goto g
f:
	aa = Fn4222(m, 20216096, b)
	a = m.M
	if aa != 0 {
		x = aa
		goto v
	}
	goto g
u:
	if 536870907 < uint32(b) {
		goto y
	}
	goto f
p:
	ao = Fn572(m, n)
	a = m.M
	if ao != 0 {
		g = ao
		goto c
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(ak)))
	ap = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = ap
	if ap == 0 {
		goto z
	}
	aq = 0
	aR = *(*int32)(unsafe.Add(a, _consts[0]))
	ar = *(*int32)(unsafe.Add(a, uint32(aR+88)))
	if ar == aq {
		as = aq
		goto A
	}
	aS = *(*int32)(unsafe.Add(a, uint32(ar+4)))
	as = aS
A:
	if as == 0 {
		goto B
	}
z:
	z = 0
	*(*int32)(unsafe.Add(a, uint32(l0+12))) = z
	at = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < at {
		e = z
		goto a
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = au
	if au != 0 {
		e = z
		goto a
	}
	Fn2144(m, d)
	a = m.M
	return 0
B:
	o = *(*int32)(unsafe.Add(a, uint32(aj)))
	av = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < av {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = av + 1
C:
	aT = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(aT+l))) = 0
	aw = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aw {
		g = o
		goto c
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ax
	if ax != 0 {
		g = o
		goto c
	}
	Fn2144(m, n)
	a = m.M
	g = o
	goto c
}
func Fn7986(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var I, b, i, J, j, c, d, K, L, N, O, k, l, P, Q, R int32
	var n, S, h, o, p, q, T, r, U, V, s, W, f, X, Y, Z int32
	var aa, t, ab, ac, ad, u, ae, v, af, w, ag, x, y, ah, z, ai int32
	var aj, ak, al, am, an, ao, ap, aq, ar, as, at, au, A, av, B, C int32
	var aw, D, ax, ay, E, az, g, aA, aB, aC, aD, F, aE, aF, G, H int32
	var e int32
	_ = an
	I = m.G0
	b = I - 112
	m.G0 = b
	if l2 == 2 {
		goto f
	}
	i = 2
	J = Fn4245(m, 16788738, l2, i, i)
	a = m.M
	if J == 0 {
		goto b
	}
f:
	j = 4
	c = *(*int32)(unsafe.Add(a, uint32(l1+j)))
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(d+j)))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(K+87))))
	if L&16 == 0 {
		goto c
	}
	N = *(*int32)(unsafe.Add(a, uint32(c+4)))
	O = int32(*(*uint8)(unsafe.Add(a, uint32(N+87))))
	if O&16 == 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(d+16)))
	if k&64 == 0 {
		goto g
	}
	l = *(*int32)(unsafe.Add(a, uint32(c+16)))
	if l&64 != 0 {
		goto h
	}
g:
	P = 0
	Q = *(*int32)(unsafe.Add(a, _consts[12]))
	Fn4116(m, Q, 16948033)
	a = m.M
	e = P
a:
	m.G0 = b + 112
	return e
d:
	if G&255 == 0 {
		goto i
	}
	H = 20150632
j:
	e = H
	goto a
k:
	A = *(*int32)(unsafe.Add(a, uint32(b)+16))
	av = *(*int32)(unsafe.Add(a, uint32(b)+60))
	B = *(*int32)(unsafe.Add(a, uint32(b)+68))
	C = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = C
	if B != C {
		D = 0
		goto l
	}
	aw = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+107)) = uint8(aw)
	D = av
l:
	ax = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if B == ax {
		E = D
		goto m
	}
	ay = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+107)) = uint8(ay)
	E = A
m:
	az = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if az < 1 {
		goto n
	}
	g = 0
o:
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(E+g))))
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(A+g))))
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(b)+107)))
	aD = aC | (aB ^ aA)
	*(*uint8)(unsafe.Add(a, uint32(b)+107)) = uint8(aD)
	F = g + 1
	aE = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if F < aE {
		g = F
		goto o
	}
n:
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(b)+107)))
	Fn515(m, b+60)
	a = m.M
	Fn515(m, b+16)
	a = m.M
	G = aF
	goto d
b:
	e = 0
	goto a
c:
	ad = *(*int32)(unsafe.Add(a, uint32(d+4)))
	u = *(*int32)(unsafe.Add(a, uint32(ad+80)))
	if u != 0 {
		goto p
	}
	v = 0
q:
	if v != 0 {
		goto e
	}
	af = *(*int32)(unsafe.Add(a, uint32(c+4)))
	w = *(*int32)(unsafe.Add(a, uint32(af+80)))
	if w != 0 {
		goto r
	}
	x = 0
s:
	if x != 0 {
		goto e
	}
	y = 4
	ah = *(*int32)(unsafe.Add(a, uint32(c+y)))
	z = 12
	ai = *(*int32)(unsafe.Add(a, uint32(ah+z)))
	aj = *(*int32)(unsafe.Add(a, uint32(d+y)))
	ak = *(*int32)(unsafe.Add(a, uint32(aj+z)))
	*(*int32)(unsafe.Add(a, uint32(b))) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ai
	al = 0
	am = *(*int32)(unsafe.Add(a, _consts[12]))
	an = Fn4103(m, am, 17045723, b)
	a = m.M
	e = al
	goto a
h:
	if k&32 == 0 {
		goto t
	}
	n = d + 20
u:
	if l&32 == 0 {
		goto v
	}
	h = c + 20
w:
	o = 8
	p = *(*int32)(unsafe.Add(a, uint32(d+o)))
	q = *(*int32)(unsafe.Add(a, uint32(c+o)))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = q
	if p != q {
		r = 0
		goto x
	}
	T = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+16)) = uint8(T)
	r = n
x:
	U = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if p == U {
		s = r
		goto y
	}
	V = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+16)) = uint8(V)
	s = h
y:
	W = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if W < 1 {
		goto z
	}
	f = 0
A:
	X = int32(*(*uint8)(unsafe.Add(a, uint32(s+f))))
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(h+f))))
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	aa = Z | (Y ^ X)
	*(*uint8)(unsafe.Add(a, uint32(b)+16)) = uint8(aa)
	t = f + 1
	ab = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if t < ab {
		f = t
		goto A
	}
z:
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	G = ac
	goto d
t:
	R = *(*int32)(unsafe.Add(a, uint32(d+28)))
	n = R
	goto u
v:
	S = *(*int32)(unsafe.Add(a, uint32(c+28)))
	h = S
	goto w
e:
	ao = Fn516(m, d, b+60, 0)
	a = m.M
	if ao == -1 {
		goto b
	}
	ap = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if ap < 2 {
		goto B
	}
	aq = 0
	ar = *(*int32)(unsafe.Add(a, _consts[123]))
	Fn4116(m, ar, 16887575)
	a = m.M
	Fn515(m, b+60)
	a = m.M
	e = aq
	goto a
p:
	ae = *(*int32)(unsafe.Add(a, uint32(u)))
	v = base.B2i32(ae != 0)
	goto q
r:
	ag = *(*int32)(unsafe.Add(a, uint32(w)))
	x = base.B2i32(ag != 0)
	goto s
B:
	as = Fn516(m, c, b+16, 0)
	a = m.M
	if as == -1 {
		Fn515(m, b+60)
		a = m.M
		e = 0
		goto a
	}
	at = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if at < 2 {
		goto k
	}
	au = *(*int32)(unsafe.Add(a, _consts[123]))
	Fn4116(m, au, 16887575)
	a = m.M
	Fn515(m, b+60)
	a = m.M
	Fn515(m, b+16)
	a = m.M
	goto b
i:
	H = 20150616
	goto j
}
func Fn8034(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bg, b, bh, ax, X, l, ay, az, n, aA, g, v, bi, bj, w, bk int32
	var bl, bm, h, bn, bo, bp, aB, bq, c, br, x, bs, y, bt, aC, z int32
	var bu, Y, j, aD, aE, aF, aG, Z, aH, aI, aJ, aa, aK, aL, bv, o int32
	var aM, bw, bx, by, bz, p, ab, q, aN, r, bA, e, ac, aO, bB, aP int32
	var bC, aQ, bD, aR, bE, ad, bF, bG, bH, bI, ae, aS, A, s, bJ, aT int32
	var bK, B, C, aU, aV, bL, bM, f, af, D, ag, ah, ai, E, aW, F int32
	var G, aj, H, ak, al, am, I, aX, J, K, an, L, ao, ap, aq, N int32
	var aY, O, P, t, bN, Q, aZ, a0, ar, bO, bP, u, bQ, bR, R, a1 int32
	var a2, a3, a4, as, bS, k, at, au, bT, bU, bV, bW, av, i, S, a5 int32
	var a6, aw, a7, T, a8, a9, U, ba, bb, V, bc, bd, d, W, be, bf int32
	_, _, _ = bq, bM, bR
	bg = m.G0
	b = bg - 48
	m.G0 = b
	if l3 == 0 {
		goto q
	}
	bh = *(*int32)(unsafe.Add(a, uint32(l3+8)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	X = bh + l2
n:
	l = 0
	ay = 3
	az = Fn4244(m, l1, l2, l, l3, 20503604, ay, ay, l, l, b+16)
	a = m.M
	if az == l {
		d = l
		goto a
	}
	n = az
	aA = X
r:
	g = *(*int32)(unsafe.Add(a, uint32(n)))
	v = 0
	bi = *(*int32)(unsafe.Add(a, uint32(n+4)))
	bj = Fn3111(m, bi, b+12)
	a = m.M
	if bj == v {
		d = v
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(n+8)))
	bk = *(*int32)(unsafe.Add(a, uint32(w+4)))
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(bk+87))))
	if bl&16 != 0 {
		goto s
	}
	bm = m.G0
	h = bm - 16
	m.G0 = h
	bn = *(*int32)(unsafe.Add(a, _consts[12]))
	if w != 20198636 {
		goto t
	}
	aB = 16920033
u:
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = aB
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 16859831
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = 17001364
	*(*int32)(unsafe.Add(a, uint32(h))) = 16927021
	bq = Fn4103(m, bn, 16847981, h)
	a = m.M
	m.G0 = h + 16
	d = v
a:
	W = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if W == 0 {
		goto e
	}
	be = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < be {
		goto e
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = bf
	if bf != 0 {
		goto e
	}
	Fn2144(m, W)
	a = m.M
e:
	m.G0 = b + 48
	return d
q:
	ax = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ax
	if l1 == ax {
		X = l2
		goto n
	}
	if l2 != 3 {
		X = l2
		goto n
	}
	n = l1
	aA = 3
	goto r
s:
	c = Fn3114(m, w, b+8)
	a = m.M
	if c == 0 {
		d = v
		goto a
	}
	if c&3 == 0 {
		j = c
		goto c
	}
	br = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if br != 0 {
		goto v
	}
	aM = c - c
w:
	bw = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if aM == bw {
		goto x
	}
	bx = 0
	by = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4116(m, by, 16867040)
	a = m.M
	d = bx
	goto a
t:
	bo = *(*int32)(unsafe.Add(a, uint32(w+4)))
	bp = *(*int32)(unsafe.Add(a, uint32(bo+12)))
	aB = bp
	goto u
x:
	if aA == 3 {
		p = 20198636
		goto y
	}
	bz = *(*int32)(unsafe.Add(a, uint32(n+12)))
	p = bz
y:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 64424509696
	q = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q
	aN = b + 40
	r = b + 36
	bA = m.G0
	e = bA - 64
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(r))) = q
	ac = *(*int32)(unsafe.Add(a, uint32(g+4)))
	aO = *(*int32)(unsafe.Add(a, uint32(ac+84)))
	if aO&268435456 == q {
		goto z
	}
	bB = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = bB | 2048
	aP = Fn3114(m, g, e+60)
	a = m.M
	if aP == 0 {
		f = q
		goto b
	}
	bC = *(*int32)(unsafe.Add(a, uint32(e)+60))
	A = bC
	s = aP
f:
	bJ = Fn12685(m, s)
	a = m.M
	if bJ == A {
		f = s
		goto b
	}
	aT = 0
	bK = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4116(m, bK, 16841304)
	a = m.M
	B = *(*int32)(unsafe.Add(a, uint32(r)))
	if B == aT {
		f = aT
		goto b
	}
	C = 0
	*(*int32)(unsafe.Add(a, uint32(r))) = C
	aU = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aU {
		f = C
		goto b
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aV
	if aV != 0 {
		f = C
		goto b
	}
	Fn2144(m, B)
	a = m.M
	f = C
b:
	m.G0 = e + 64
	if f == 0 {
		d = q
		goto a
	}
	af = int32(*(*uint8)(unsafe.Add(a, _consts[124])))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if D == 0 {
		F = af
		G = D
		goto g
	}
	if D != af&255 {
		F = af
		G = D
		goto g
	}
	ag = c + 1
	ah = 16959900
A:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(ah))))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(ag))))
	if E == 0 {
		F = ai
		G = E
		goto g
	}
	aW = 1
	if E == ai&255 {
		ag = ag + aW
		ah = ah + aW
		goto A
	}
	F = ai
	G = E
g:
	if G-F&255 != 0 {
		goto B
	}
	ar = 257
o:
	if p != 20198636 {
		goto C
	}
	a3 = 0
D:
	a4 = b + 40
	as = 0
	bS = m.G0
	k = bS - 32
	m.G0 = k
	at = Fn4696(m)
	a = m.M
	if at == as {
		i = as
		goto E
	}
	au = Fn445(m, f, ab, ar, a4, at, a3)
	a = m.M
	if au == 0 {
		av = as
		goto p
	}
	bT = Fn4191(m, au, ab, k+12)
	a = m.M
	if bT != 0 {
		goto F
	}
	av = 0
p:
	Fn4697(m, at)
	a = m.M
	i = av
E:
	m.G0 = k + 32
	S = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if S == 0 {
		goto h
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < a5 {
		goto h
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = a6
	if a6 != 0 {
		goto h
	}
	Fn2144(m, S)
	a = m.M
h:
	if i != 0 {
		goto G
	}
	d = 0
	goto a
d:
	aM = o - c
	goto w
c:
	aD = j + -5
	aE = j + -4
H:
	aF = 4
	aG = aD + aF
	Z = aE + aF
	aH = *(*int32)(unsafe.Add(a, uint32(Z)))
	aI = -2139062144
	if (16843008-aH|aH)&aI == aI {
		aD = aG
		aE = Z
		goto H
	}
	aJ = aG
	aa = Z
I:
	aK = 1
	aL = aJ + aK
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	if bv != 0 {
		aJ = aL
		aa = aa + aK
		goto I
	}
	o = aL
	goto d
v:
	x = c + 1
	if x&3 == 0 {
		j = x
		goto c
	}
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if bs == 0 {
		o = x
		goto d
	}
	y = c + 2
	if y&3 == 0 {
		j = y
		goto c
	}
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if bt == 0 {
		o = y
		goto d
	}
	aC = 3
	z = c + aC
	if z&aC == 0 {
		j = z
		goto c
	}
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if bu == 0 {
		o = z
		goto d
	}
	Y = c + 4
	if Y&3 != 0 {
		o = Y
		goto d
	}
	j = Y
	goto c
J:
	*(*int32)(unsafe.Add(a, uint32(e))) = 16927021
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 16841055
	bL = *(*int32)(unsafe.Add(a, _consts[12]))
	bM = Fn4103(m, bL, 16799440, e)
	a = m.M
	f = ad
	goto b
z:
	if aO&134217728 != 0 {
		aQ = *(*int32)(unsafe.Add(a, uint32(g+8)))
		*(*int32)(unsafe.Add(a, uint32(e)+60)) = aQ
		A = aQ
		s = g + 16
		goto f
	}
	if ac == 20152128 {
		goto K
	}
	bD = Fn2627(m, ac, 20152128)
	a = m.M
	if bD == 0 {
		goto L
	}
K:
	aR = *(*int32)(unsafe.Add(a, uint32(g+8)))
	*(*int32)(unsafe.Add(a, uint32(e)+60)) = aR
	bE = *(*int32)(unsafe.Add(a, uint32(g+20)))
	A = aR
	s = bE
	goto f
L:
	ad = 0
	bF = Fn516(m, g, e+16, ad)
	a = m.M
	if bF != 0 {
		goto J
	}
	bG = *(*int32)(unsafe.Add(a, uint32(e)+16))
	bH = *(*int32)(unsafe.Add(a, uint32(e)+24))
	bI = Fn740(m, bG, bH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r))) = bI
	Fn515(m, e+16)
	a = m.M
	ae = *(*int32)(unsafe.Add(a, uint32(r)))
	if ae == 0 {
		f = ad
		goto b
	}
	aS = *(*int32)(unsafe.Add(a, uint32(ae+8)))
	*(*int32)(unsafe.Add(a, uint32(e)+60)) = aS
	A = aS
	s = ae + 16
	goto f
B:
	aj = int32(*(*uint8)(unsafe.Add(a, _consts[125])))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if H == 0 {
		J = aj
		K = H
		goto i
	}
	if H != aj&255 {
		J = aj
		K = H
		goto i
	}
	ak = c + 1
	al = 16894247
M:
	am = int32(*(*uint8)(unsafe.Add(a, uint32(al))))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(ak))))
	if I == 0 {
		J = am
		K = I
		goto i
	}
	aX = 1
	if I == am&255 {
		ak = ak + aX
		al = al + aX
		goto M
	}
	J = am
	K = I
i:
	if K-J&255 == 0 {
		ar = 258
		goto o
	}
	an = int32(*(*uint8)(unsafe.Add(a, _consts[126])))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if L == 0 {
		O = an
		P = L
		goto j
	}
	if L != an&255 {
		O = an
		P = L
		goto j
	}
	ao = c + 1
	ap = 16925990
N:
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(ap))))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(ao))))
	if N == 0 {
		O = aq
		P = N
		goto j
	}
	aY = 1
	if N == aq&255 {
		ao = ao + aY
		ap = ap + aY
		goto N
	}
	O = aq
	P = N
j:
	if P-O&255 == 0 {
		ar = 256
		goto o
	}
	t = 0
	bN = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4116(m, bN, 17048406)
	a = m.M
	Q = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if Q == t {
		d = t
		goto a
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < aZ {
		d = t
		goto a
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = a0
	if a0 != 0 {
		d = t
		goto a
	}
	Fn2144(m, Q)
	a = m.M
	d = t
	goto a
C:
	bO = *(*int32)(unsafe.Add(a, uint32(p+4)))
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(bO+87))))
	if bP&16 != 0 {
		a3 = p
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = p
	u = 0
	bQ = *(*int32)(unsafe.Add(a, _consts[12]))
	bR = Fn4103(m, bQ, 16975843, b)
	a = m.M
	R = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if R == u {
		d = u
		goto a
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < a1 {
		d = u
		goto a
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = a2
	if a2 != 0 {
		d = u
		goto a
	}
	Fn2144(m, R)
	a = m.M
	d = u
	goto a
F:
	bU = *(*int32)(unsafe.Add(a, uint32(k)+12))
	bV = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = bU | bV
	bW = Fn4961(m, au, ab, k+12)
	a = m.M
	av = bW
	goto p
G:
	aw = *(*int32)(unsafe.Add(a, uint32(i+8)))
	a7 = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < a7 {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = a7 + 1
O:
	T = *(*int32)(unsafe.Add(a, uint32(i)))
	if T == 0 {
		goto k
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < a8 {
		goto k
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = a9
	if a9 != 0 {
		goto k
	}
	Fn2144(m, T)
	a = m.M
k:
	U = *(*int32)(unsafe.Add(a, uint32(i+12)))
	if U == 0 {
		goto l
	}
	ba = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < ba {
		goto l
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = bb
	if bb != 0 {
		goto l
	}
	Fn2144(m, U)
	a = m.M
l:
	V = *(*int32)(unsafe.Add(a, uint32(i+16)))
	if V == 0 {
		goto m
	}
	bc = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bc {
		goto m
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = bd
	if bd != 0 {
		goto m
	}
	Fn2144(m, V)
	a = m.M
m:
	Fn2365(m, i)
	a = m.M
	d = aw
	goto a
}
func Fn8219(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var a9, b, ab, K, L, ac, ad, N, ba, bb, bc, ae, af, bd, be, bf int32
	var ag, ah, bg, bh, bi, ai, aj, bj, bk, bl, ak, O, P, al, am, Q int32
	var bm, bn, bo, an, ao, bp, bq, br, ap, aq, bs, bt, bu, ar, as, bv int32
	var bw, bx, at, au, av, aw, by, ax, r, bz, ay, W, az, X, aA, aB int32
	var aC, aD, aE, aF, Y, aG, aH, Z, aI, I, aJ, aK, aL, bA, aM, s int32
	var bB, R, bC, aN, aO, J, aP, aa, aQ, aR, bD, aS, v, bE int32
	var aT, aU, S, t, aV, T, aW, aX, aY, aZ, a0, a1, U, u, a2, V int64
	var a3, a4, a5, a6, w, x, y, z, A, B, c, d, e, f, g, h int64
	var i, a7, a8, C, D, E, F, G, H, j, k, l, n, o, p, q int64
	_ = bC
	a9 = m.G0
	b = a9 - 544
	m.G0 = b
	ab = 128
	base.MemoryFill(m, b+416, int32(0), ab)
	if uint32(ab) < uint32(l2) {
		Fn8167(m, b+416, l1, l2)
		a = m.M
	} else {
		if l2 == 0 {
		} else {
			base.MemoryCopy(m, b+416, l1, l2)
		}
	}
	base.MemoryFill(m, b+288, int32(54), int32(128))
	K = -128
	for {
		L = b + 288 + K
		ac = 128
		ad = L + ac
		N = b + 416 + K
		ba = int32(*(*uint8)(unsafe.Add(a, uint32(N+ac))))
		bb = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
		bc = ba ^ bb
		*(*uint8)(unsafe.Add(a, uint32(ad))) = uint8(bc)
		ae = 129
		af = L + ae
		bd = int32(*(*uint8)(unsafe.Add(a, uint32(N+ae))))
		be = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
		bf = bd ^ be
		*(*uint8)(unsafe.Add(a, uint32(af))) = uint8(bf)
		ag = 130
		ah = L + ag
		bg = int32(*(*uint8)(unsafe.Add(a, uint32(N+ag))))
		bh = int32(*(*uint8)(unsafe.Add(a, uint32(ah))))
		bi = bg ^ bh
		*(*uint8)(unsafe.Add(a, uint32(ah))) = uint8(bi)
		ai = 131
		aj = L + ai
		bj = int32(*(*uint8)(unsafe.Add(a, uint32(N+ai))))
		bk = int32(*(*uint8)(unsafe.Add(a, uint32(aj))))
		bl = bj ^ bk
		*(*uint8)(unsafe.Add(a, uint32(aj))) = uint8(bl)
		ak = K + 4
		if ak != 0 {
			K = ak
			continue
		}
		break
		break
	}
	base.MemoryFill(m, b+160, int32(92), int32(128))
	O = -128
	for {
		P = b + 160 + O
		al = 128
		am = P + al
		Q = b + 416 + O
		bm = int32(*(*uint8)(unsafe.Add(a, uint32(Q+al))))
		bn = int32(*(*uint8)(unsafe.Add(a, uint32(am))))
		bo = bm ^ bn
		*(*uint8)(unsafe.Add(a, uint32(am))) = uint8(bo)
		an = 129
		ao = P + an
		bp = int32(*(*uint8)(unsafe.Add(a, uint32(Q+an))))
		bq = int32(*(*uint8)(unsafe.Add(a, uint32(ao))))
		br = bp ^ bq
		*(*uint8)(unsafe.Add(a, uint32(ao))) = uint8(br)
		ap = 130
		aq = P + ap
		bs = int32(*(*uint8)(unsafe.Add(a, uint32(Q+ap))))
		bt = int32(*(*uint8)(unsafe.Add(a, uint32(aq))))
		bu = bs ^ bt
		*(*uint8)(unsafe.Add(a, uint32(aq))) = uint8(bu)
		ar = 131
		as = P + ar
		bv = int32(*(*uint8)(unsafe.Add(a, uint32(Q+ar))))
		bw = int32(*(*uint8)(unsafe.Add(a, uint32(as))))
		bx = bv ^ bw
		*(*uint8)(unsafe.Add(a, uint32(as))) = uint8(bx)
		at = O + 4
		if at != 0 {
			O = at
			continue
		}
		break
		break
	}
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = 5167115440072839076
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = -2662702644619276377
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = -8163818279084223215
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = 7436329637833083697
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = 1526699215303891257
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = -7973340178411365097
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = 7105036623409894663
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = -3766243637369397544
	if l4 != 0 {
		ay = 1
		W = b + 288
		for {
			Fn8143(m, W, b+96)
			a = m.M
			az = ay + -1
			if az != 0 {
				ay = az
				W = W + 128
				continue
			}
			break
			break
		}
		X = int32(uint32(l4) >> 7)
		aA = X + -1
		aB = 0
		aC = l4 & 127
		aD = base.B2i32(X != aB) & base.B2i32(aC == aB)
		if aD != 0 {
			aE = aA
		} else {
			aE = X
		}
		aF = 7
		Y = aE << (uint(aF) % 32)
		aG = int32(uint32(Y) >> (uint(aF) % 32))
		if aG == 0 {
		} else {
			aH = aG
			Z = l3
			for {
				Fn8143(m, Z, b+96)
				a = m.M
				aI = aH + -1
				if aI != 0 {
					aH = aI
					Z = Z + 128
					continue
				}
				break
				break
			}
		}
		a0 = 0
		*(*int64)(unsafe.Add(a, uint32(b)+72)) = a0
		*(*int64)(unsafe.Add(a, uint32(b)+40)) = a0
		if aD != 0 {
			I = l4 - aA<<7
		} else {
			I = aC
		}
		a1 = base.I64_extend_i32_u(Y) + base.I64_extend_i32_u(I) + 128
		*(*int64)(unsafe.Add(a, uint32(b)+64)) = a1
		*(*int64)(unsafe.Add(a, uint32(b)+32)) = a1
		aJ = b + 32
		aK = b + 96
		aL = 0
		bA = m.G0
		aM = 256
		s = bA - aM
		m.G0 = s
		U = *(*int64)(unsafe.Add(a, uint32(aJ)+8))
		u = *(*int64)(unsafe.Add(a, uint32(aJ)))
		base.MemoryFill(m, s, aL, aM)
		if I == aL {
		} else {
			base.MemoryCopy(m, s, l3+Y, I)
		}
		bB = 128
		*(*uint8)(unsafe.Add(a, uint32(s+I))) = uint8(bB)
		R = I + -112
		bC = base.B2i32(uint32(R) < 4294967167)
		if uint32(R) < 4294967167 {
			aN = 240
		} else {
			aN = 112
		}
		a2 = U << 3
		V = a2 | int64(uint64(u)>>61)
		a3 = 56
		a4 = 65280
		a5 = 16711680
		a6 = 4278190080
		*(*int64)(unsafe.Add(a, uint32(s+aN))) = V<<(uint(a3)%64) | V&a4<<40 | (V&a5<<24 | V&a6<<8) | (int64(uint64(U)>>5)&a6 | int64(uint64(U)>>21)&a5 | (int64(uint64(U)>>37)&a4 | int64(uint64(a2)>>(uint(a3)%64))))
		if uint32(R) < 4294967167 {
			aO = 248
		} else {
			aO = 120
		}
		*(*int64)(unsafe.Add(a, uint32(s+aO))) = u<<59 | u<<43&71776119061217280 | (u<<27&280375465082880 | u<<11&1095216660480) | (int64(uint64(u)>>5)&4278190080 | int64(uint64(u)>>21)&16711680 | (int64(uint64(u)>>37)&65280 | int64(uint64(u<<3)>>56)))
		Fn8143(m, s, aK)
		a = m.M
		if 4294967166 < uint32(R) {
		} else {
			Fn8143(m, s+128, aK)
			a = m.M
		}
		m.G0 = s + 256
	} else {
		aT = 0
		*(*int64)(unsafe.Add(a, uint32(b)+88)) = aT
		aU = 128
		*(*int64)(unsafe.Add(a, uint32(b)+80)) = aU
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = aU
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = aT
		au = b + 16
		av = 128
		aw = b + 96
		by = m.G0
		ax = 256
		r = by - ax
		m.G0 = r
		S = *(*int64)(unsafe.Add(a, uint32(au)+8))
		t = *(*int64)(unsafe.Add(a, uint32(au)))
		base.MemoryFill(m, r, int32(0), ax)
		base.MemoryCopy(m, r, b+288, av)
		bz = 128
		*(*uint8)(unsafe.Add(a, uint32(r+av))) = uint8(bz)
		aV = S << 3
		T = aV | int64(uint64(t)>>61)
		aW = 56
		aX = 65280
		aY = 16711680
		aZ = 4278190080
		*(*int64)(unsafe.Add(a, uint32(r+240))) = T<<(uint(aW)%64) | T&aX<<40 | (T&aY<<24 | T&aZ<<8) | (int64(uint64(S)>>5)&aZ | int64(uint64(S)>>21)&aY | (int64(uint64(S)>>37)&aX | int64(uint64(aV)>>(uint(aW)%64))))
		*(*int64)(unsafe.Add(a, uint32(r+248))) = t<<59 | t<<43&71776119061217280 | (t<<27&280375465082880 | t<<11&1095216660480) | (int64(uint64(t)>>5)&4278190080 | int64(uint64(t)>>21)&16711680 | (int64(uint64(t)>>37)&65280 | int64(uint64(t<<3)>>56)))
		Fn8143(m, r, aw)
		a = m.M
		Fn8143(m, r+128, aw)
		a = m.M
		m.G0 = r + 256
	}
	J = b + 288
	w = *(*int64)(unsafe.Add(a, uint32(b+104)))
	x = *(*int64)(unsafe.Add(a, uint32(b+112)))
	y = *(*int64)(unsafe.Add(a, uint32(b+120)))
	z = *(*int64)(unsafe.Add(a, uint32(b+128)))
	A = *(*int64)(unsafe.Add(a, uint32(b+136)))
	B = *(*int64)(unsafe.Add(a, uint32(b+96)))
	c = 56
	d = 65280
	e = 40
	f = 16711680
	g = 24
	h = 4278190080
	i = 8
	*(*int64)(unsafe.Add(a, uint32(J))) = B<<(uint(c)%64) | B&d<<(uint(e)%64) | (B&f<<(uint(g)%64) | B&h<<(uint(i)%64)) | (int64(uint64(B)>>(uint(i)%64))&h | int64(uint64(B)>>(uint(g)%64))&f | (int64(uint64(B)>>(uint(e)%64))&d | int64(uint64(B)>>(uint(c)%64))))
	*(*int64)(unsafe.Add(a, uint32(J)+40)) = A<<(uint(c)%64) | A&d<<(uint(e)%64) | (A&f<<(uint(g)%64) | A&h<<(uint(i)%64)) | (int64(uint64(A)>>(uint(i)%64))&h | int64(uint64(A)>>(uint(g)%64))&f | (int64(uint64(A)>>(uint(e)%64))&d | int64(uint64(A)>>(uint(c)%64))))
	*(*int64)(unsafe.Add(a, uint32(J)+32)) = z<<(uint(c)%64) | z&d<<(uint(e)%64) | (z&f<<(uint(g)%64) | z&h<<(uint(i)%64)) | (int64(uint64(z)>>(uint(i)%64))&h | int64(uint64(z)>>(uint(g)%64))&f | (int64(uint64(z)>>(uint(e)%64))&d | int64(uint64(z)>>(uint(c)%64))))
	*(*int64)(unsafe.Add(a, uint32(J)+24)) = y<<(uint(c)%64) | y&d<<(uint(e)%64) | (y&f<<(uint(g)%64) | y&h<<(uint(i)%64)) | (int64(uint64(y)>>(uint(i)%64))&h | int64(uint64(y)>>(uint(g)%64))&f | (int64(uint64(y)>>(uint(e)%64))&d | int64(uint64(y)>>(uint(c)%64))))
	*(*int64)(unsafe.Add(a, uint32(J)+16)) = x<<(uint(c)%64) | x&d<<(uint(e)%64) | (x&f<<(uint(g)%64) | x&h<<(uint(i)%64)) | (int64(uint64(x)>>(uint(i)%64))&h | int64(uint64(x)>>(uint(g)%64))&f | (int64(uint64(x)>>(uint(e)%64))&d | int64(uint64(x)>>(uint(c)%64))))
	*(*int64)(unsafe.Add(a, uint32(J)+8)) = w<<(uint(c)%64) | w&d<<(uint(e)%64) | (w&f<<(uint(g)%64) | w&h<<(uint(i)%64)) | (int64(uint64(w)>>(uint(i)%64))&h | int64(uint64(w)>>(uint(g)%64))&f | (int64(uint64(w)>>(uint(e)%64))&d | int64(uint64(w)>>(uint(c)%64))))
	*(*int64)(unsafe.Add(a, uint32(b+96))) = -3766243637369397544
	*(*int64)(unsafe.Add(a, uint32(b+152))) = 5167115440072839076
	*(*int64)(unsafe.Add(a, uint32(b+144))) = -2662702644619276377
	*(*int64)(unsafe.Add(a, uint32(b+136))) = -8163818279084223215
	*(*int64)(unsafe.Add(a, uint32(b+128))) = 7436329637833083697
	*(*int64)(unsafe.Add(a, uint32(b+120))) = 1526699215303891257
	*(*int64)(unsafe.Add(a, uint32(b+112))) = -7973340178411365097
	*(*int64)(unsafe.Add(a, uint32(b+104))) = 7105036623409894663
	aP = 1
	aa = b + 160
	for {
		Fn8143(m, aa, b+96)
		a = m.M
		aQ = aP + -1
		if aQ != 0 {
			aP = aQ
			aa = aa + 128
			continue
		}
		break
		break
	}
	a7 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a7
	a8 = 176
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = a8
	*(*int64)(unsafe.Add(a, uint32(b))) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = a7
	aR = 48
	bD = m.G0
	aS = 256
	v = bD - aS
	m.G0 = v
	base.MemoryFill(m, v, int32(0), aS)
	base.MemoryCopy(m, v, b+288, aR)
	bE = 128
	*(*uint8)(unsafe.Add(a, uint32(v+aR))) = uint8(bE)
	*(*int64)(unsafe.Add(a, uint32(v+112))) = 0
	*(*int64)(unsafe.Add(a, uint32(v+120))) = -9221964661971222528
	Fn8143(m, v, b+96)
	a = m.M
	m.G0 = v + 256
	C = *(*int64)(unsafe.Add(a, uint32(b+104)))
	D = *(*int64)(unsafe.Add(a, uint32(b+112)))
	E = *(*int64)(unsafe.Add(a, uint32(b+120)))
	F = *(*int64)(unsafe.Add(a, uint32(b+128)))
	G = *(*int64)(unsafe.Add(a, uint32(b+136)))
	H = *(*int64)(unsafe.Add(a, uint32(b+96)))
	j = 56
	k = 65280
	l = 40
	n = 16711680
	o = 24
	p = 4278190080
	q = 8
	*(*int64)(unsafe.Add(a, uint32(l0))) = H<<(uint(j)%64) | H&k<<(uint(l)%64) | (H&n<<(uint(o)%64) | H&p<<(uint(q)%64)) | (int64(uint64(H)>>(uint(q)%64))&p | int64(uint64(H)>>(uint(o)%64))&n | (int64(uint64(H)>>(uint(l)%64))&k | int64(uint64(H)>>(uint(j)%64))))
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = G<<(uint(j)%64) | G&k<<(uint(l)%64) | (G&n<<(uint(o)%64) | G&p<<(uint(q)%64)) | (int64(uint64(G)>>(uint(q)%64))&p | int64(uint64(G)>>(uint(o)%64))&n | (int64(uint64(G)>>(uint(l)%64))&k | int64(uint64(G)>>(uint(j)%64))))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = F<<(uint(j)%64) | F&k<<(uint(l)%64) | (F&n<<(uint(o)%64) | F&p<<(uint(q)%64)) | (int64(uint64(F)>>(uint(q)%64))&p | int64(uint64(F)>>(uint(o)%64))&n | (int64(uint64(F)>>(uint(l)%64))&k | int64(uint64(F)>>(uint(j)%64))))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = E<<(uint(j)%64) | E&k<<(uint(l)%64) | (E&n<<(uint(o)%64) | E&p<<(uint(q)%64)) | (int64(uint64(E)>>(uint(q)%64))&p | int64(uint64(E)>>(uint(o)%64))&n | (int64(uint64(E)>>(uint(l)%64))&k | int64(uint64(E)>>(uint(j)%64))))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = D<<(uint(j)%64) | D&k<<(uint(l)%64) | (D&n<<(uint(o)%64) | D&p<<(uint(q)%64)) | (int64(uint64(D)>>(uint(q)%64))&p | int64(uint64(D)>>(uint(o)%64))&n | (int64(uint64(D)>>(uint(l)%64))&k | int64(uint64(D)>>(uint(j)%64))))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = C<<(uint(j)%64) | C&k<<(uint(l)%64) | (C&n<<(uint(o)%64) | C&p<<(uint(q)%64)) | (int64(uint64(C)>>(uint(q)%64))&p | int64(uint64(C)>>(uint(o)%64))&n | (int64(uint64(C)>>(uint(l)%64))&k | int64(uint64(C)>>(uint(j)%64))))
	m.G0 = b + 544
	return
}
func Fn8254(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var R, c, h, b, d, k, i, o, C, f, e, p, S, T, U, q int32
	var r, V, D, W, X, Y, E, Z, aa, ab, s, F, ac, ad, ae, af int32
	var t, G, ag, j, H, ah, I, ai, aj, ak, u, J, al, v, w, am int32
	var an, ao, ap, aq, K, g, L, l, N, ar, as, x, O, at, au, y int32
	var z, av, aw, ax, ay, A, n, B, az, aA, P, Q int32
	if l1 == 0 {
		goto a
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if R != 0 {
		goto e
	}
	return 1
b:
	return Q
a:
	Q = 0
	goto b
e:
	c = *(*int32)(unsafe.Add(a, uint32(l0+384)))
	h = l0 + 456
	b = l0 + 468
	d = l0 + 472
	k = l0 + 464
	i = c + 92
	o = c + 96
	C = l1
	f = l1
f:
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	switch p {
	case 0, 12:
		goto g
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11:
		goto h
	default:
	}
	if p == 61 {
		goto i
	}
h:
	Z = *(*int32)(unsafe.Add(a, uint32(k)))
	if e != Z {
		s = e
		goto j
	}
	aa = Fn8251(m, h)
	a = m.M
	if aa == 0 {
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(b)))
	s = ab
j:
	F = 1
	*(*int32)(unsafe.Add(a, uint32(b))) = s + F
	*(*uint8)(unsafe.Add(a, uint32(s))) = uint8(p)
	n = C
	B = f + F
c:
	az = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if az != 0 {
		C = n
		f = B
		goto f
	}
	return 1
d:
	*(*int32)(unsafe.Add(a, uint32(c+92))) = P
	goto a
k:
	aA = *(*int32)(unsafe.Add(a, uint32(c+96)))
	P = aA
	goto d
i:
	ac = *(*int32)(unsafe.Add(a, uint32(d)))
	if e == ac {
		K = c + 152
		goto l
	}
	ad = *(*int32)(unsafe.Add(a, uint32(k)))
	if e != ad {
		t = e
		goto m
	}
	ae = Fn8251(m, h)
	a = m.M
	if ae == 0 {
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(b)))
	t = af
m:
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 1
	G = 0
	*(*uint8)(unsafe.Add(a, uint32(t))) = uint8(G)
	ag = *(*int32)(unsafe.Add(a, uint32(d)))
	j = G
n:
	H = ag + j
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	I = *(*int32)(unsafe.Add(a, uint32(i)))
	ai = *(*int32)(unsafe.Add(a, uint32(c+88)))
	if I != ai {
		u = I
		goto o
	}
	aj = Fn8251(m, c+80)
	a = m.M
	if aj == 0 {
		goto p
	}
	ak = *(*int32)(unsafe.Add(a, uint32(i)))
	u = ak
o:
	J = 1
	*(*int32)(unsafe.Add(a, uint32(i))) = u + J
	*(*uint8)(unsafe.Add(a, uint32(u))) = uint8(ah)
	al = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	if al != 0 {
		j = j + J
		goto n
	}
	v = *(*int32)(unsafe.Add(a, uint32(o)))
	if v == 0 {
		goto a
	}
	w = Fn8252(m, l0, c+60, v, 8)
	a = m.M
	if w == 0 {
		goto k
	}
	am = *(*int32)(unsafe.Add(a, uint32(w)))
	if am == v {
		goto q
	}
	an = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(i))) = an
r:
	aq = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(b))) = aq
	K = w
l:
	g = f + 1
s:
	L = *(*int32)(unsafe.Add(a, uint32(k)))
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	switch N {
	case 0, 12:
		goto t
	default:
	}
	if l != L {
		x = l
		goto u
	}
	ar = Fn8251(m, h)
	a = m.M
	if ar == 0 {
		goto a
	}
	as = *(*int32)(unsafe.Add(a, uint32(b)))
	x = as
u:
	O = 1
	*(*int32)(unsafe.Add(a, uint32(b))) = x + O
	*(*uint8)(unsafe.Add(a, uint32(x))) = uint8(N)
	g = g + O
	goto s
g:
	S = *(*int32)(unsafe.Add(a, uint32(k)))
	if e != S {
		q = e
		goto v
	}
	T = Fn8251(m, h)
	a = m.M
	if T == 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)))
	q = U
v:
	*(*int32)(unsafe.Add(a, uint32(b))) = q + 1
	r = 0
	*(*uint8)(unsafe.Add(a, uint32(q))) = uint8(r)
	V = *(*int32)(unsafe.Add(a, uint32(d)))
	D = Fn8252(m, l0, c, V, r)
	a = m.M
	if D == r {
		goto w
	}
	W = 1
	*(*uint8)(unsafe.Add(a, uint32(D+32))) = uint8(W)
w:
	X = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	Y = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(b))) = Y
	E = f + base.B2i32(X != 0)
	n = E
	B = E
	goto c
q:
	ap = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(o))) = ap
	goto r
p:
	if j < 1 {
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(c+92)))
	P = ao - j
	goto d
t:
	if l != L {
		y = l
		goto x
	}
	at = Fn8251(m, h)
	a = m.M
	if at == 0 {
		goto a
	}
	au = *(*int32)(unsafe.Add(a, uint32(b)))
	y = au
x:
	*(*int32)(unsafe.Add(a, uint32(b))) = y + 1
	z = 0
	*(*uint8)(unsafe.Add(a, uint32(y))) = uint8(z)
	av = *(*int32)(unsafe.Add(a, uint32(d)))
	aw = Fn8257(m, l0, K, z, av, l0+400)
	a = m.M
	if aw != 0 {
		Q = z
		goto b
	}
	ax = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(b))) = ax
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if ay != 0 {
		goto y
	}
	A = g
z:
	n = A
	B = A
	goto c
y:
	A = g + 1
	goto z
}
func Fn8486(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var B, C, e, D, ak, al, am, an, E, i, v, f, w, ao, ap, aq int32
	var ar, F, as, G, H, r, at, I, s, au, J, av, aw, K, L, l int32
	var N, ax, ay, O, P, Q, az, R, S, n, T, aA, aB, U, V, W int32
	var h, t, x, aC, aD, aE, aF, X, aG, Y, c, d, b, Z, u, aa int32
	var aH, aI, aJ, ab, y, ac, ad, ae, af, o, aK, aL, z, aM, aN, aO int32
	var j, ag, g, p, ah, aP, aQ, aR, aS, q, aT, aU, aV, aW, k, ai int32
	var aj, A int32
	if !(uint32(l1) < uint32(l2)) {
		return -4
	}
	B = l2 - l1
	if B&1 == 0 {
		e = l2
		goto s
	}
	C = B & -2
	if C == 0 {
		goto t
	}
	e = l1 + C
s:
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l1+1))))
	switch D + -216 {
	case 0, 1, 2, 3:
		goto k
	case 4, 5, 6, 7:
		goto f
	case 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38:
		goto i
	case 39:
		goto u
	default:
	}
	if D == 0 {
		goto v
	}
i:
	j = l1 + 2
d:
	ag = e - j
	if ag < 2 {
		aj = j
		goto w
	}
	g = j
	p = ag
x:
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(g+1))))
	switch ah + -216 {
	case 0, 1, 2, 3:
		goto l
	case 4, 5, 6, 7:
		goto c
	case 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38:
		goto j
	case 39:
		goto y
	default:
	}
	if ah != 0 {
		goto j
	}
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(l0+72+aQ))))
	switch aR {
	case 0, 1, 2, 3, 8, 9, 10:
		goto c
	case 4:
		goto z
	default:
	case 6:
		goto A
	case 7:
		goto l
	}
j:
	k = g + 2
e:
	ai = e - k
	if 1 < ai {
		g = k
		p = ai
		goto x
	}
	aj = k
w:
	*(*int32)(unsafe.Add(a, uint32(l3))) = aj
B:
	A = 6
m:
	return A
C:
	j = l1 + 4
	goto d
f:
	*(*int32)(unsafe.Add(a, uint32(l3))) = l1
	return 0
k:
	if 4 <= e-l1 {
		goto D
	}
	return -2
v:
	al = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	am = int32(*(*uint8)(unsafe.Add(a, uint32(l0+al+72))))
	switch am {
	case 0, 1, 8:
		goto f
	case 2:
		goto E
	case 3:
		goto F
	case 4:
		goto G
	case 5:
		goto H
	case 6:
		goto I
	case 7:
		goto k
	case 9:
		goto J
	case 10:
		goto K
	default:
		goto i
	}
t:
	return -1
u:
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if 253 < uint32(ak) {
		goto f
	}
	goto i
I:
	if 3 <= e-l1 {
		goto L
	}
	return -2
H:
	if 2 <= e-l1 {
		goto M
	}
	return -2
G:
	ae = -5
	af = 2
	o = l1 + af
	if e-o < af {
		A = ae
		goto m
	}
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(l1+3))))
	if aK != 0 {
		j = o
		goto d
	}
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if aL != 93 {
		j = o
		goto d
	}
	z = l1 + 4
	if e-z < 2 {
		A = ae
		goto m
	}
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(l1+5))))
	if aM != 0 {
		j = o
		goto d
	}
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if aN != 62 {
		j = o
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = z
	return 0
K:
	*(*int32)(unsafe.Add(a, uint32(l3))) = l1 + 2
	return 7
J:
	Z = 2
	u = l1 + Z
	if Z <= e-u {
		goto N
	}
	return -3
F:
	E = 2
	i = l1 + E
	v = e - i
	if E <= v {
		goto O
	}
	b = -1
a:
	return b
E:
	an = Fn8487(m, l0, l1+2, e, l3)
	a = m.M
	return an
O:
	f = 0
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l1+3))))
	switch w + -216 {
	case 0, 1, 2, 3:
		goto n
	case 4, 5, 6, 7:
		c = i
		d = f
		goto b
	case 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38:
		goto g
	case 39:
		goto P
	default:
	}
	if w != 0 {
		goto g
	}
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(l0+ap+72))))
	switch aq + -6 {
	case 0:
		goto Q
	case 1:
		goto n
	default:
		c = i
		d = f
	case 13:
		goto R
	case 16, 18:
		goto o
	case 23:
		goto g
	}
b:
	*(*int32)(unsafe.Add(a, uint32(l3))) = c
	b = d
	goto a
S:
	h = G
	t = H
T:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(h+1))))
	switch x + -216 {
	case 0, 1, 2, 3:
		goto p
	case 4, 5, 6, 7:
		c = h
		d = f
		goto b
	case 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38:
		goto h
	case 39:
		goto U
	default:
	}
	if x != 0 {
		goto h
	}
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(l0+72+aD))))
	switch aE + -6 {
	case 0:
		goto V
	case 1:
		goto p
	default:
		c = h
		d = f
		goto b
	case 12:
		goto W
	case 16, 18, 19, 20, 21:
		goto q
	case 23:
		goto h
	}
R:
	r = l1 + 4
	if 2 <= e-r {
		goto X
	}
	b = -1
	goto a
n:
	if 4 <= uint32(v) {
		c = i
		d = f
		goto b
	}
	b = -2
	goto a
Q:
	if v != 2 {
		c = i
		d = f
		goto b
	}
	b = -2
	goto a
o:
	G = l1 + 4
	H = e - G
	if 2 <= H {
		goto S
	}
	b = -1
	goto a
g:
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(w)+uint32(_consts[127]))))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	as = *(*int32)(unsafe.Add(a, uint32(ar<<5|int32(uint32(F)>>3)&28)+uint32(_consts[128])))
	if int32(uint32(as)>>(uint(F)%32))&1 == 0 {
		c = i
		d = f
		goto b
	}
	goto o
P:
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if uint32(ao) <= 253 {
		goto g
	}
	c = i
	d = f
	goto b
X:
	at = int32(*(*uint8)(unsafe.Add(a, uint32(l1+5))))
	if at != 0 {
		*(*int32)(unsafe.Add(a, uint32(l3))) = r
		b = 0
		goto a
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if I != 120 {
		goto Y
	}
	s = l1 + 6
	if 2 <= e-s {
		goto Z
	}
	b = -1
	goto a
Y:
	Q = l0 + 72
	az = int32(*(*uint8)(unsafe.Add(a, uint32(Q+I))))
	if az == 25 {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = r
	b = 0
	goto a
Z:
	au = int32(*(*uint8)(unsafe.Add(a, uint32(l1+7))))
	if au != 0 {
		*(*int32)(unsafe.Add(a, uint32(l3))) = s
		b = 0
		goto a
	}
	J = l0 + 72
	av = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(J+av))))
	if aw&254 != 24 {
		*(*int32)(unsafe.Add(a, uint32(l3))) = s
		b = 0
		goto a
	}
	K = l1 + 8
	L = e - K
	if !(2 <= L) {
		b = -1
		goto a
	}
	l = K
	N = L
ab:
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(l+1))))
	if ax != 0 {
		c = l
		d = f
		goto b
	}
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	O = int32(*(*uint8)(unsafe.Add(a, uint32(J+ay))))
	if uint32(O+-24) < 2 {
		goto ac
	}
	if O != 18 {
		c = l
		d = f
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = l + 2
	b = 10
	goto a
ad:
	b = -1
	goto a
ac:
	P = N + -2
	if 1 < P {
		l = l + 2
		N = P
		goto ab
	}
	goto ad
aa:
	R = l1 + 6
	S = e - R
	if !(2 <= S) {
		b = -1
		goto a
	}
	n = R
	T = S
ae:
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(n+1))))
	if aA != 0 {
		c = n
		d = f
		goto b
	}
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	U = int32(*(*uint8)(unsafe.Add(a, uint32(Q+aB))))
	if U != 25 {
		goto af
	}
	V = 2
	W = T + -2
	if V <= W {
		n = n + V
		T = W
		goto ae
	}
	b = -1
	goto a
af:
	if U != 18 {
		c = n
		d = f
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = n + 2
	b = 10
	goto a
W:
	c = h + 2
	d = 9
	goto b
p:
	if 4 <= uint32(t) {
		c = h
		d = f
		goto b
	}
	b = -2
	goto a
V:
	if t != 2 {
		c = h
		d = f
		goto b
	}
	b = -2
	goto a
ag:
	b = -1
	goto a
q:
	Y = t + -2
	if 1 < Y {
		h = h + 2
		t = Y
		goto T
	}
	goto ag
h:
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(x)+uint32(_consts[129]))))
	X = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	aG = *(*int32)(unsafe.Add(a, uint32(aF<<5|int32(uint32(X)>>3)&28)+uint32(_consts[128])))
	if int32(uint32(aG)>>(uint(X)%32))&1 == 0 {
		c = h
		d = f
		goto b
	}
	goto q
U:
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if uint32(aC) <= 253 {
		goto h
	}
	c = h
	d = f
	goto b
N:
	aa = int32(*(*int8)(unsafe.Add(a, uint32(l1+3))))
	if aa != 0 {
		goto ah
	}
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(l0+aH+72))))
	ac = aI
ai:
	if ac == 10 {
		goto aj
	}
	ad = u
ak:
	*(*int32)(unsafe.Add(a, uint32(l3))) = ad
	return 7
ah:
	aJ = int32(*(*int8)(unsafe.Add(a, uint32(u))))
	switch aa + 40 {
	case 0, 1, 2, 3:
		ab = 7
		goto al
	case 4, 5, 6, 7:
		goto am
	default:
	case 39:
		goto an
	}
ao:
	ab = 29
al:
	y = ab
r:
	ac = y
	goto ai
an:
	if uint32(aJ) <= 4294967293 {
		goto ao
	}
	y = 0
	goto r
am:
	y = 8
	goto r
aj:
	ad = l1 + 4
	goto ak
M:
	j = l1 + 2
	goto d
L:
	j = l1 + 3
	goto d
D:
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(l1+3))))
	if aO&252 == 220 {
		goto C
	}
	goto f
c:
	*(*int32)(unsafe.Add(a, uint32(l3))) = g
	goto B
z:
	if uint32(p) < 4 {
		goto c
	}
	q = g + 2
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(g+3))))
	if aT != 0 {
		k = q
		goto e
	}
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if aU != 93 {
		k = q
		goto e
	}
	if uint32(p) < 6 {
		goto c
	}
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(g+5))))
	if aV != 0 {
		k = q
		goto e
	}
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(g+4))))
	if aW != 62 {
		k = q
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = g + 4
	return 0
l:
	if uint32(p) < 4 {
		goto c
	}
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(g+3))))
	if aS&252 != 220 {
		goto c
	}
	k = g + 4
	goto e
y:
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if 253 < uint32(aP) {
		goto c
	}
	goto j
A:
	if p == 2 {
		goto c
	}
	k = g + 3
	goto e
}
func Fn8514(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var B, C, e, D, am, an, ao, ap, E, k, u, f, v, aq, ar, as int32
	var at, F, au, G, H, r, av, I, s, aw, J, ax, ay, K, L, l int32
	var N, az, aA, O, P, Q, aB, R, S, n, T, aC, aD, U, V, W int32
	var h, t, w, aE, aF, aG, aH, X, Y, aI, Z, c, d, b, aa, x int32
	var ab, aJ, aK, aL, ac, y, ad, ae, af, ag, o, aM, aN, z, aO, aP int32
	var aQ, i, ah, g, p, ai, aR, aS, aT, aU, q, aV, aW, aX, aY, j int32
	var aj, ak, A, al int32
	if !(uint32(l1) < uint32(l2)) {
		return -4
	}
	B = l2 - l1
	if B&1 == 0 {
		e = l2
		goto s
	}
	C = B & -2
	if C == 0 {
		goto t
	}
	e = l1 + C
s:
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	switch D + -216 {
	case 0, 1, 2, 3:
		goto k
	case 4, 5, 6, 7:
		goto f
	case 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38:
		goto i
	case 39:
		goto u
	default:
	}
	if D == 0 {
		goto v
	}
i:
	i = l1 + 2
d:
	ah = e - i
	if ah < 2 {
		ak = i
		goto w
	}
	g = i
	p = ah
x:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	switch ai + -216 {
	case 0, 1, 2, 3:
		goto l
	case 4, 5, 6, 7:
		goto c
	case 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38:
		goto j
	case 39:
		goto y
	default:
	}
	if ai != 0 {
		goto j
	}
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(g+1))))
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(l0+72+aS))))
	switch aT {
	case 0, 1, 2, 3, 8, 9, 10:
		goto c
	case 4:
		goto z
	default:
	case 6:
		goto A
	case 7:
		goto l
	}
j:
	j = g + 2
e:
	aj = e - j
	if 1 < aj {
		g = j
		p = aj
		goto x
	}
	ak = j
w:
	*(*int32)(unsafe.Add(a, uint32(l3))) = ak
B:
	A = 6
m:
	return A
C:
	i = l1 + 4
	goto d
f:
	*(*int32)(unsafe.Add(a, uint32(l3))) = l1
	return 0
k:
	if 4 <= e-l1 {
		goto D
	}
	return -2
v:
	an = int32(*(*uint8)(unsafe.Add(a, uint32(l1+1))))
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(l0+an+72))))
	switch ao {
	case 0, 1, 8:
		goto f
	case 2:
		goto E
	case 3:
		goto F
	case 4:
		goto G
	case 5:
		goto H
	case 6:
		goto I
	case 7:
		goto k
	case 9:
		goto J
	case 10:
		goto K
	default:
		goto i
	}
t:
	return -1
u:
	am = int32(*(*uint8)(unsafe.Add(a, uint32(l1+1))))
	if 253 < uint32(am) {
		goto f
	}
	goto i
I:
	if 3 <= e-l1 {
		goto L
	}
	return -2
H:
	if 2 <= e-l1 {
		goto M
	}
	return -2
G:
	af = -5
	ag = 2
	o = l1 + ag
	if e-o < ag {
		A = af
		goto m
	}
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if aM != 0 {
		i = o
		goto d
	}
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(l1+3))))
	if aN != 93 {
		i = o
		goto d
	}
	z = l1 + 4
	if e-z < 2 {
		A = af
		goto m
	}
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if aO != 0 {
		i = o
		goto d
	}
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(l1+5))))
	if aP != 62 {
		i = o
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = z
	return 0
K:
	*(*int32)(unsafe.Add(a, uint32(l3))) = l1 + 2
	return 7
J:
	aa = 2
	x = l1 + aa
	if aa <= e-x {
		goto N
	}
	return -3
F:
	E = 2
	k = l1 + E
	u = e - k
	if E <= u {
		goto O
	}
	b = -1
a:
	return b
E:
	ap = Fn8515(m, l0, l1+2, e, l3)
	a = m.M
	return ap
O:
	f = 0
	v = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	switch v + -216 {
	case 0, 1, 2, 3:
		goto n
	case 4, 5, 6, 7:
		c = k
		d = f
		goto b
	case 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38:
		goto g
	case 39:
		goto P
	default:
	}
	if v != 0 {
		goto g
	}
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(l1+3))))
	as = int32(*(*uint8)(unsafe.Add(a, uint32(l0+ar+72))))
	switch as + -6 {
	case 0:
		goto Q
	case 1:
		goto n
	default:
		c = k
		d = f
	case 13:
		goto R
	case 16, 18:
		goto o
	case 23:
		goto g
	}
b:
	*(*int32)(unsafe.Add(a, uint32(l3))) = c
	b = d
	goto a
S:
	h = G
	t = H
T:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	switch w + -216 {
	case 0, 1, 2, 3:
		goto p
	case 4, 5, 6, 7:
		c = h
		d = f
		goto b
	case 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38:
		goto h
	case 39:
		goto U
	default:
	}
	if w != 0 {
		goto h
	}
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(h+1))))
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(l0+72+aF))))
	switch aG + -6 {
	case 0:
		goto V
	case 1:
		goto p
	default:
		c = h
		d = f
		goto b
	case 12:
		goto W
	case 16, 18, 19, 20, 21:
		goto q
	case 23:
		goto h
	}
R:
	r = l1 + 4
	if 2 <= e-r {
		goto X
	}
	b = -1
	goto a
n:
	if 4 <= uint32(u) {
		c = k
		d = f
		goto b
	}
	b = -2
	goto a
Q:
	if u != 2 {
		c = k
		d = f
		goto b
	}
	b = -2
	goto a
o:
	G = l1 + 4
	H = e - G
	if 2 <= H {
		goto S
	}
	b = -1
	goto a
g:
	at = int32(*(*uint8)(unsafe.Add(a, uint32(v)+uint32(_consts[127]))))
	al = 3
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l1+al))))
	au = *(*int32)(unsafe.Add(a, uint32(at<<5|int32(uint32(F)>>(uint(al)%32))&28)+uint32(_consts[128])))
	if int32(uint32(au)>>(uint(F)%32))&1 == 0 {
		c = k
		d = f
		goto b
	}
	goto o
P:
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(l1+3))))
	if uint32(aq) <= 253 {
		goto g
	}
	c = k
	d = f
	goto b
X:
	av = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if av != 0 {
		*(*int32)(unsafe.Add(a, uint32(l3))) = r
		b = 0
		goto a
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l1+5))))
	if I != 120 {
		goto Y
	}
	s = l1 + 6
	if 2 <= e-s {
		goto Z
	}
	b = -1
	goto a
Y:
	Q = l0 + 72
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(Q+I))))
	if aB == 25 {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = r
	b = 0
	goto a
Z:
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if aw != 0 {
		*(*int32)(unsafe.Add(a, uint32(l3))) = s
		b = 0
		goto a
	}
	J = l0 + 72
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(l1+7))))
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(J+ax))))
	if ay&254 != 24 {
		*(*int32)(unsafe.Add(a, uint32(l3))) = s
		b = 0
		goto a
	}
	K = l1 + 8
	L = e - K
	if !(2 <= L) {
		b = -1
		goto a
	}
	l = K
	N = L
ab:
	az = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if az != 0 {
		c = l
		d = f
		goto b
	}
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(l+1))))
	O = int32(*(*uint8)(unsafe.Add(a, uint32(J+aA))))
	if uint32(O+-24) < 2 {
		goto ac
	}
	if O != 18 {
		c = l
		d = f
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = l + 2
	b = 10
	goto a
ad:
	b = -1
	goto a
ac:
	P = N + -2
	if 1 < P {
		l = l + 2
		N = P
		goto ab
	}
	goto ad
aa:
	R = l1 + 6
	S = e - R
	if !(2 <= S) {
		b = -1
		goto a
	}
	n = R
	T = S
ae:
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if aC != 0 {
		c = n
		d = f
		goto b
	}
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(n+1))))
	U = int32(*(*uint8)(unsafe.Add(a, uint32(Q+aD))))
	if U != 25 {
		goto af
	}
	V = 2
	W = T + -2
	if V <= W {
		n = n + V
		T = W
		goto ae
	}
	b = -1
	goto a
af:
	if U != 18 {
		c = n
		d = f
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = n + 2
	b = 10
	goto a
W:
	c = h + 2
	d = 9
	goto b
p:
	if 4 <= uint32(t) {
		c = h
		d = f
		goto b
	}
	b = -2
	goto a
V:
	if t != 2 {
		c = h
		d = f
		goto b
	}
	b = -2
	goto a
ag:
	b = -1
	goto a
q:
	Z = t + -2
	if 1 < Z {
		h = h + 2
		t = Z
		goto T
	}
	goto ag
h:
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(w)+uint32(_consts[129]))))
	X = 1
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(h+X))))
	aI = *(*int32)(unsafe.Add(a, uint32(aH<<5|int32(uint32(Y)>>3)&28)+uint32(_consts[128])))
	if int32(uint32(aI)>>(uint(Y)%32))&X == 0 {
		c = h
		d = f
		goto b
	}
	goto q
U:
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(h+1))))
	if uint32(aE) <= 253 {
		goto h
	}
	c = h
	d = f
	goto b
N:
	ab = int32(*(*int8)(unsafe.Add(a, uint32(x))))
	if ab != 0 {
		goto ah
	}
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(l1+3))))
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(l0+aJ+72))))
	ad = aK
ai:
	if ad == 10 {
		goto aj
	}
	ae = x
ak:
	*(*int32)(unsafe.Add(a, uint32(l3))) = ae
	return 7
ah:
	aL = int32(*(*int8)(unsafe.Add(a, uint32(l1+3))))
	switch ab + 40 {
	case 0, 1, 2, 3:
		ac = 7
		goto al
	case 4, 5, 6, 7:
		goto am
	default:
	case 39:
		goto an
	}
ao:
	ac = 29
al:
	y = ac
r:
	ad = y
	goto ai
an:
	if uint32(aL) <= 4294967293 {
		goto ao
	}
	y = 0
	goto r
am:
	y = 8
	goto r
aj:
	ae = l1 + 4
	goto ak
M:
	i = l1 + 2
	goto d
L:
	i = l1 + 3
	goto d
D:
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(l1+2))))
	if aQ&252 == 220 {
		goto C
	}
	goto f
c:
	*(*int32)(unsafe.Add(a, uint32(l3))) = g
	goto B
z:
	if uint32(p) < 4 {
		goto c
	}
	q = g + 2
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if aV != 0 {
		j = q
		goto e
	}
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(g+3))))
	if aW != 93 {
		j = q
		goto e
	}
	if uint32(p) < 6 {
		goto c
	}
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(g+4))))
	if aX != 0 {
		j = q
		goto e
	}
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(g+5))))
	if aY != 62 {
		j = q
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = g + 4
	return 0
l:
	if uint32(p) < 4 {
		goto c
	}
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(g+2))))
	if aU&252 != 220 {
		goto c
	}
	j = g + 4
	goto e
y:
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(g+1))))
	if 253 < uint32(aR) {
		goto c
	}
	goto j
A:
	if p == 2 {
		goto c
	}
	j = g + 3
	goto e
}
func Fn8911(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, e, c, k, l, n, o, p, q, r, s, t, u, v, w, x int32
	var y, z, A, B, C, D, E, F, G, H, I, J, K, L, N, O int32
	var P, Q, R, S, T, d, f, U, g, h, i, b int32
	j = m.G0
	e = j - 16
	m.G0 = e
	c = *(*int32)(unsafe.Add(a, uint32(l2)))
	switch l3&255 + -1 {
	default:
	case 1:
		goto d
	case 2:
		goto e
	case 3:
		goto f
	case 4:
		goto g
	case 5:
		goto h
	case 6:
		goto i
	case 7:
		goto j
	case 8:
		goto k
	case 9:
		goto l
	case 10:
		goto m
	case 11:
		goto n
	case 12:
		goto o
	case 13:
		goto p
	case 14:
		goto q
	case 15:
		goto r
	case 16:
		goto s
	case 17:
		goto t
	case 18:
		goto u
	case 19:
		goto v
	case 20:
		goto w
	case 21:
		goto x
	case 22:
		goto y
	case 23:
		goto z
	case 24:
		goto A
	case 25:
		goto B
	case 26:
		goto C
	case 27:
		goto D
	case 28:
		goto E
	case 29:
		goto F
	case 30:
		goto G
	case 31:
		goto H
	case 32:
		goto I
	}
	S = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if S != c {
		goto a
	}
	b = 0
b:
	m.G0 = e + 16
	return b
a:
	d = *(*int32)(unsafe.Add(a, uint32(c)+128))
	if d != 0 {
		goto J
	}
	b = 2
	goto b
K:
	T = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if T != c {
		goto a
	}
	b = 1
	goto b
I:
	R = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if R != c {
		goto a
	}
	b = 0
	goto b
H:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if Q != c {
		goto a
	}
	b = 0
	goto b
G:
	P = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if P != c {
		goto a
	}
	b = 0
	goto b
F:
	O = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if O != c {
		goto a
	}
	b = 0
	goto b
E:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if N != c {
		goto a
	}
	b = 0
	goto b
D:
	L = Fn8706(m, l1)
	a = m.M
	if L == 0 {
		goto a
	}
	b = 0
	goto b
C:
	K = Fn8705(m, l1)
	a = m.M
	if K == 0 {
		goto a
	}
	b = 0
	goto b
B:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	if J != c {
		goto a
	}
	b = 0
	goto b
A:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	if I != c {
		goto a
	}
	b = 0
	goto b
z:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	if H != c {
		goto a
	}
	b = 0
	goto b
y:
	G = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	if G != c {
		goto a
	}
	b = 0
	goto b
x:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if F != c {
		goto a
	}
	b = 0
	goto b
w:
	E = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	if E != c {
		goto a
	}
	b = 0
	goto b
v:
	D = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if D != c {
		goto a
	}
	b = 0
	goto b
u:
	C = *(*int32)(unsafe.Add(a, uint32(l0)))
	if C != c {
		goto a
	}
	b = 0
	goto b
t:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if B != c {
		goto a
	}
	b = 0
	goto b
s:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if A != c {
		goto a
	}
	b = 0
	goto b
r:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if z != c {
		goto a
	}
	b = 0
	goto b
q:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	if y != c {
		goto a
	}
	b = 0
	goto b
p:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	if x != c {
		goto a
	}
	b = 0
	goto b
o:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	if w != c {
		goto a
	}
	b = 0
	goto b
n:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if v != c {
		goto a
	}
	b = 0
	goto b
m:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	if u != c {
		goto a
	}
	b = 0
	goto b
l:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if t != c {
		goto a
	}
	b = 0
	goto b
k:
	if l1 != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if s != c {
		goto a
	}
	b = 0
	goto b
j:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if r != c {
		goto a
	}
	b = 0
	goto b
i:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if q != c {
		goto a
	}
	b = 0
	goto b
h:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if p != c {
		goto a
	}
	b = 0
	goto b
g:
	if l1 != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if o != c {
		goto a
	}
	b = 0
	goto b
f:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if n != c {
		goto K
	}
	b = 0
	goto b
e:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if l != c {
		goto a
	}
	b = 0
	goto b
d:
	if l1 != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if k != c {
		goto a
	}
	b = 0
	goto b
J:
	f = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < f {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = f + 1
L:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = d
	U = Fn8911(m, l0, 0, e+12, l3)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < g {
		goto c
	}
	h = g + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = h
	if h != 0 {
		goto c
	}
	Fn2144(m, d)
	a = m.M
c:
	if U&255 == 2 {
		goto M
	}
	i = 1
N:
	b = i
	goto b
M:
	i = 2
	goto N
}
func Fn8964(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var Z, b, t, aa, g, ab, u, ac, ad, d, v, w, ae, x, af, y int32
	var ag, z, ah, A, ai, aj, B, i, ak, al, C, am, an, D, l, ao int32
	var ap, aq, ar, j, E, F, as, at, au, av, n, G, aw, H, c, ax int32
	var k, o, I, p, J, ay, az, h, aA, K, aB, aC, e, L, N, aD int32
	var O, aE, P, aF, Q, aG, R, aH, aI, S, s, T, U, q, V, W int32
	var X, aJ, f, r int32
	var aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ int64
	var a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, Y int64
	Z = m.G0
	b = Z - 144
	m.G0 = b
	t = 11
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 19580347
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 19582823
	aa = *(*int32)(unsafe.Add(a, _consts[130]))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = b + 88
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = b + 80
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = b + 143
	if aa != 2 {
		goto e
	}
	B = 20539392
f:
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	ak = *(*int32)(unsafe.Add(a, uint32(B)))
	al = *(*int32)(unsafe.Add(a, _consts[0]))
	C = Fn586(m, al, i, ak)
	a = m.M
	if -1 < C {
		goto g
	}
	am = 0
	an = *(*int32)(unsafe.Add(a, _consts[0]))
	D = an + 88
	l = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(D))) = am
	if l == 0 {
		goto h
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l)+4))
	ap = *(*int32)(unsafe.Add(a, _consts[134]))
	if ap == 2 {
		goto i
	}
	aq = 0
	ar = m.G0
	j = ar - 16
	m.G0 = j
	E = *(*int32)(unsafe.Add(a, _consts[131]))
	*(*int32)(unsafe.Add(a, _consts[131])) = aq
	F = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = F
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = b + 143
	as = *(*int32)(unsafe.Add(a, _consts[134]))
	if as != 2 {
		goto j
	}
	Fn4273(m, F)
	a = m.M
	at = 0
	*(*int32)(unsafe.Add(a, _consts[131])) = E
	au = int32(*(*uint8)(unsafe.Add(a, _consts[133])))
	if au == at {
		goto d
	}
	Fn8563(m)
	a = m.M
d:
	m.G0 = j + 16
i:
	av = *(*int32)(unsafe.Add(a, _consts[135]))
	if ao == av {
		goto k
	}
	n = b + 16
	G = 0
	aw = m.G0
	H = 48
	c = aw - H
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = l
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(G)
	*(*uint8)(unsafe.Add(a, uint32(c)+36)) = uint8(G)
	ax = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+47)) = uint8(ax)
	Fn11411(m, c+36, c+47)
	a = m.M
	aQ = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(n)+24)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(n)+16)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(n))) = aT
	m.G0 = c + H
l:
	p = b + 16
	aU = *(*int64)(unsafe.Add(a, uint32(p)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(p)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(p)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(p)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aX
m:
	r = 1
a:
	*(*int32)(unsafe.Add(a, uint32(l0))) = r
	m.G0 = b + 144
	return
n:
	Fn11121(m, 8, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bb
	aJ = m.G0
	f = aJ - 32
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 43
	*(*int32)(unsafe.Add(a, uint32(f))) = 20105300
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 19575860
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = b + 48
	Y = 32
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = base.I64_extend_i32_u(int32(4626))<<(uint(Y)%64) | base.I64_extend_i32_u(f+8)
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = base.I64_extend_i32_u(int32(4606))<<(uint(Y)%64) | base.I64_extend_i32_u(f)
	Fn8594(m, 16780435, f+16, 19608896)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	Fn8570(m, l)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	X = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < X {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = X + 1
q:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = i
	r = 0
	goto a
r:
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = a7
	goto m
e:
	g = b + 96
	ab = 20539388
	u = b + 48
	ac = 0
	ad = m.G0
	d = ad - 64
	m.G0 = d
	v = *(*int32)(unsafe.Add(a, _consts[131]))
	*(*int32)(unsafe.Add(a, _consts[131])) = ac
	w = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = w
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = v
	aK = *(*int64)(unsafe.Add(a, uint32(u)))
	*(*int64)(unsafe.Add(a, uint32(d))) = aK
	ae = *(*int32)(unsafe.Add(a, uint32(u)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = ae
	x = 20539392
	af = *(*int32)(unsafe.Add(a, _consts[130]))
	if af != 2 {
		goto s
	}
	y = 0
	*(*int32)(unsafe.Add(a, uint32(g))) = y
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = x
	Fn4273(m, w)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[131])) = v
	ag = int32(*(*uint8)(unsafe.Add(a, _consts[133])))
	if ag == y {
		goto b
	}
	Fn8563(m)
	a = m.M
b:
	m.G0 = d + 64
	ai = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if ai != 0 {
		goto r
	}
	aj = *(*int32)(unsafe.Add(a, uint32(b)+100))
	B = aj
	goto f
s:
	Fn9145(m, d+24, ab, d)
	a = m.M
	aL = *(*int64)(unsafe.Add(a, uint32(d)+24))
	if aL == 1 {
		aM = *(*int64)(unsafe.Add(a, uint32(d)+56))
		*(*int64)(unsafe.Add(a, uint32(g)+32)) = aM
		aN = *(*int64)(unsafe.Add(a, uint32(d)+48))
		*(*int64)(unsafe.Add(a, uint32(g)+24)) = aN
		aO = *(*int64)(unsafe.Add(a, uint32(d)+40))
		*(*int64)(unsafe.Add(a, uint32(g)+16)) = aO
		aP = *(*int64)(unsafe.Add(a, uint32(d)+32))
		*(*int64)(unsafe.Add(a, uint32(g)+8)) = aP
		*(*int32)(unsafe.Add(a, uint32(g))) = 1
		goto b
	}
	z = 0
	*(*int32)(unsafe.Add(a, uint32(g))) = z
	ah = *(*int32)(unsafe.Add(a, _consts[132]))
	if ah != 0 {
		goto t
	}
	A = z
u:
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = A
	goto b
t:
	A = x
	goto u
g:
	if C == 1 {
		goto v
	}
	J = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = J
	r = J
	goto a
h:
	k = b + 16
	o = Fn12722(m, 8)
	a = m.M
	if o != 0 {
		goto w
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	Fn11406(m, j+4)
	a = m.M
	goto d
w:
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(o))) = 19765396
	I = 0
	*(*uint8)(unsafe.Add(a, uint32(k)+28)) = uint8(I)
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = o
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(k))) = uint8(I)
	goto l
v:
	ay = Fn8824(m, i)
	a = m.M
	if ay != 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 7
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 19608888
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 15
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 19759534
	az = *(*int32)(unsafe.Add(a, _consts[136]))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = b + 88
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = b + 80
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = b + 143
	if az != 2 {
		goto x
	}
	S = 20539704
y:
	s = *(*int32)(unsafe.Add(a, uint32(S)))
	T = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < T {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = T + 1
z:
	U = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < U {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = U + 1
A:
	q = Fn12723(m, 8)
	a = m.M
	if q == 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(q))) = i
	V = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(V)
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 19765972
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = q
	W = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = W
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(V)
	r = W
	goto a
x:
	h = b + 96
	aA = 20539700
	K = b + 48
	aB = 0
	aC = m.G0
	e = aC - 64
	m.G0 = e
	L = *(*int32)(unsafe.Add(a, _consts[131]))
	*(*int32)(unsafe.Add(a, _consts[131])) = aB
	N = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = N
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = L
	aY = *(*int64)(unsafe.Add(a, uint32(K)))
	*(*int64)(unsafe.Add(a, uint32(e))) = aY
	aD = *(*int32)(unsafe.Add(a, uint32(K)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = aD
	O = 20539704
	aE = *(*int32)(unsafe.Add(a, _consts[136]))
	if aE != 2 {
		goto B
	}
	P = 0
	*(*int32)(unsafe.Add(a, uint32(h))) = P
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = O
	Fn4273(m, N)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[131])) = L
	aF = int32(*(*uint8)(unsafe.Add(a, _consts[133])))
	if aF == P {
		goto c
	}
	Fn8563(m)
	a = m.M
c:
	m.G0 = e + 64
	aH = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if aH != 0 {
		goto o
	}
	aI = *(*int32)(unsafe.Add(a, uint32(b)+100))
	S = aI
	goto y
B:
	Fn9145(m, e+24, aA, e)
	a = m.M
	aZ = *(*int64)(unsafe.Add(a, uint32(e)+24))
	if aZ == 1 {
		a0 = *(*int64)(unsafe.Add(a, uint32(e)+56))
		*(*int64)(unsafe.Add(a, uint32(h)+32)) = a0
		a1 = *(*int64)(unsafe.Add(a, uint32(e)+48))
		*(*int64)(unsafe.Add(a, uint32(h)+24)) = a1
		a2 = *(*int64)(unsafe.Add(a, uint32(e)+40))
		*(*int64)(unsafe.Add(a, uint32(h)+16)) = a2
		a3 = *(*int64)(unsafe.Add(a, uint32(e)+32))
		*(*int64)(unsafe.Add(a, uint32(h)+8)) = a3
		*(*int32)(unsafe.Add(a, uint32(h))) = 1
		goto c
	}
	Q = 0
	*(*int32)(unsafe.Add(a, uint32(h))) = Q
	aG = *(*int32)(unsafe.Add(a, _consts[137]))
	if aG != 0 {
		goto C
	}
	R = Q
D:
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = R
	goto c
C:
	R = O
	goto D
}
func Fn9162(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var N, h, x, r, O, y, z, b, s, n, t, o, e, u, A, i int32
	var P, B, v, Q, C, R, j, c, d, D, E, F, G, S, T, H int32
	var U, V, W, X, I, k, J, w, K, L, f, g, Y, Z, l, p int32
	var aa, ab, ac, q int32
	N = m.G0
	h = N - 16
	m.G0 = h
	x = 1
	r = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	O = m.T0[r].(func(*base.Module, int32, int32) int32)(m, l2, 34)
	a = m.M
	if O != 0 {
		q = x
		goto c
	}
	if l1 != 0 {
		goto k
	}
	y = 0
	l = y
	p = y
d:
	aa = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	ab = m.T0[aa].(func(*base.Module, int32, int32, int32) int32)(m, l2, l0+l, p-l)
	a = m.M
	if ab != 0 {
		q = x
		goto c
	}
	ac = m.T0[r].(func(*base.Module, int32, int32) int32)(m, l2, 34)
	a = m.M
	q = ac
c:
	m.G0 = h + 16
	return q
k:
	z = 0
	b = z
	s = z
	n = l1
	t = l0
l:
	o = 0
m:
	e = t + o
	u = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if uint32((u+-127)&255) < 161 {
		goto e
	}
	if u == 34 {
		goto e
	}
	if u == 92 {
		goto e
	}
	A = o + 1
	if n != A {
		o = A
		goto m
	}
	f = b
	g = s + n
n:
	if uint32(g) < uint32(f) {
		goto a
	}
	if uint32(l1) < uint32(g) {
		goto a
	}
	if f != l1 {
		goto o
	}
	l = l1
	p = g
	goto d
f:
	q = 1
	goto c
e:
	i = int32(*(*int8)(unsafe.Add(a, uint32(e))))
	if i <= -1 {
		goto p
	}
	j = e + 1
	c = i & 255
g:
	d = o + s
	D = 1
	Fn11160(m, h, c, 0, D)
	a = m.M
	E = int32(*(*uint8)(unsafe.Add(a, uint32(h)+13)))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(h)+12)))
	G = E - F
	if G&255 == D {
		k = b
		goto h
	}
	if uint32(d) < uint32(b) {
		goto b
	}
	if uint32(l1) < uint32(d) {
		goto b
	}
	if b == l1 {
		goto i
	}
	if b == 0 {
		goto q
	}
	S = int32(*(*int8)(unsafe.Add(a, uint32(l0+b))))
	if S <= -65 {
		goto b
	}
q:
	if d == l1 {
		goto i
	}
	T = int32(*(*int8)(unsafe.Add(a, uint32(l0+d))))
	if T <= -65 {
		goto b
	}
i:
	H = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	U = m.T0[H].(func(*base.Module, int32, int32, int32) int32)(m, l2, l0+b, d-b)
	a = m.M
	if U != 0 {
		goto f
	}
	if uint32(E) < 129 {
		goto r
	}
	V = *(*int32)(unsafe.Add(a, uint32(h)))
	W = m.T0[r].(func(*base.Module, int32, int32) int32)(m, l2, V)
	a = m.M
	if W != 0 {
		goto f
	}
s:
	if 128 <= uint32(c) {
		goto t
	}
	k = 1 + d
h:
	if 128 <= uint32(c) {
		goto u
	}
	w = 1
j:
	K = w + d
	L = t + n - j
	if L != 0 {
		b = k
		s = K
		n = L
		t = j
		goto l
	}
	f = k
	g = K
	goto n
p:
	P = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	B = P & 63
	v = i & 31
	if !(4294967263 < uint32(i)) {
		j = e + 2
		c = v<<6 | B
		goto g
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2)))
	C = B<<6 | Q&63
	if !(4294967280 <= uint32(i)) {
		j = e + 3
		c = C | v<<12
		goto g
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(e)+3)))
	j = e + 4
	c = C<<6 | R&63 | v<<18&1835008
	goto g
b:
	Fn11158(m, l0, l1, b, d, 19642228)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
r:
	X = m.T0[H].(func(*base.Module, int32, int32, int32) int32)(m, l2, h+F, G)
	a = m.M
	if X != 0 {
		goto f
	}
	goto s
t:
	if !(2048 <= uint32(c)) {
		k = 2 + d
		goto h
	}
	if uint32(c) < 65536 {
		goto v
	}
	I = 4
w:
	k = I + d
	goto h
v:
	I = 3
	goto w
u:
	if !(2048 <= uint32(c)) {
		w = 2
		goto j
	}
	if uint32(c) < 65536 {
		goto x
	}
	J = 4
y:
	w = J
	goto j
x:
	J = 3
	goto y
a:
	Fn11158(m, l0, l1, f, g, 19642244)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	if f == 0 {
		goto z
	}
	Y = int32(*(*int8)(unsafe.Add(a, uint32(l0+f))))
	if Y <= -65 {
		goto a
	}
z:
	if g == l1 {
		l = f
		p = l1
		goto d
	}
	Z = int32(*(*int8)(unsafe.Add(a, uint32(l0+g))))
	if -65 < Z {
		l = f
		p = g
		goto d
	}
	goto a
	goto a
}
func Fn9389(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var aN, b, E, aa, j, k, ab, o, p, q, r, ac, ad, ae, af, ag int32
	var ah, ai, aj, ak, al, am, F, an, s, ao, ap, aq, ar, G, as, aO int32
	var l, aP, aQ, at, aR, H, t, I, au, d, u, c, aS, aT, av, h int32
	var J, v, aw, aU, e, K, ax, ay, aV, az, aA, L, N, aW, aX, aY int32
	var aZ, a0, a1, a2, w, x, O, y, P, Q, n, z, aB, a3, f, R int32
	var aC, aD, a4, aE, aF, S, T, a5, a6, a7, a8, a9, ba, A, B, U int32
	var V, aG, i, bb, C, aH, bc, g, W, aI, aJ, bd, aK, aL, X, Y int32
	var be, bf, bg, bh, bi, bj, aM, D, Z int32
	var bk int64
	aN = m.G0
	b = aN - 96
	m.G0 = b
	E = 1
	if l4 != E {
		goto d
	}
	if l6 != 1 {
		goto d
	}
	if l2 <= -1 {
		goto e
	}
	if l2 != 0 {
		goto k
	}
	G = 1
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(l0))) = l2
l:
	m.G0 = b + 96
	return
m:
	Fn8571(m, 1, l2)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	Fn8571(m, 1, l2)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Fn8594(m, 19759052, 35, 19624024)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	if uint32(l4) <= uint32(l6) {
		goto o
	}
	t = E
	I = 0
g:
	au = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = au
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = I
	Fn8629(m, b+16, l1, l2, l3, l4)
	a = m.M
	d = au
	u = t
	c = 0
p:
	Fn8630(m, b+84, b+16)
	a = m.M
	aS = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if aS != 1 {
		goto q
	}
	aT = *(*int32)(unsafe.Add(a, uint32(b)+92))
	av = *(*int32)(unsafe.Add(a, uint32(b)+88))
	h = av - d
	J = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if uint32(h) <= uint32(J-c) {
		goto r
	}
	v = b + 4
	aw = 1
	aU = m.G0
	e = aU - 16
	m.G0 = e
	K = h + c
	if uint32(h) <= uint32(K) {
		goto s
	}
	ax = 0
	Fn8633(m, ax, ax)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l3))))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l5))))
	k = Fn12723(m, l2)
	a = m.M
	if k == 0 {
		goto n
	}
	ab = l2 & 3
	if uint32(l2) < 4 {
		an = 0
		goto t
	}
	o = aa & 255
	p = 0
u:
	q = k + p
	r = l1 + p
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if ac == o {
		goto v
	}
	ad = ac
w:
	*(*uint8)(unsafe.Add(a, uint32(q))) = uint8(ad)
	ae = 1
	af = int32(*(*uint8)(unsafe.Add(a, uint32(r+ae))))
	if af == o {
		goto x
	}
	ag = af
y:
	*(*uint8)(unsafe.Add(a, uint32(q+ae))) = uint8(ag)
	ah = 2
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(r+ah))))
	if ai == o {
		goto z
	}
	aj = ai
A:
	*(*uint8)(unsafe.Add(a, uint32(q+ah))) = uint8(aj)
	ak = 3
	al = int32(*(*uint8)(unsafe.Add(a, uint32(r+ak))))
	if al == o {
		goto B
	}
	am = al
C:
	*(*uint8)(unsafe.Add(a, uint32(q+ak))) = uint8(am)
	F = p + 4
	if l2&2147483644 != F {
		p = F
		goto u
	}
	if ab == 0 {
		G = k
		goto f
	}
	an = F
t:
	s = an
	ao = ab
D:
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(l1+s))))
	if ap == aa&255 {
		goto E
	}
	aq = ap
F:
	*(*uint8)(unsafe.Add(a, uint32(k+s))) = uint8(aq)
	ar = ao + -1
	if ar != 0 {
		s = s + 1
		ao = ar
		goto D
	}
	G = k
	goto f
v:
	ad = j
	goto w
x:
	ag = j
	goto y
z:
	aj = j
	goto A
B:
	am = j
	goto C
E:
	aq = j
	goto F
o:
	if l2 <= -1 {
		goto e
	}
	as = 0
	if l2 == as {
		t = E
		I = as
		goto g
	}
	aO = m.G0
	l = aO - 16
	m.G0 = l
	if 1 <= uint32(l2) {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = 0
	aP = Fn12730(m, l+12, 4, l2)
	a = m.M
	aQ = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if aP != 0 {
		goto H
	}
	at = aQ
I:
	H = at
J:
	m.G0 = l + 16
	if H == 0 {
		goto m
	}
	t = H
	I = l2
	goto g
G:
	aR = Fn12722(m, l2)
	a = m.M
	H = aR
	goto J
H:
	at = 0
	goto I
q:
	i = l2 - d
	bb = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if uint32(i) <= uint32(bb-c) {
		goto K
	}
	C = b + 4
	aH = 1
	bc = m.G0
	g = bc - 16
	m.G0 = g
	W = i + c
	if uint32(i) <= uint32(W) {
		goto L
	}
	aI = 0
	Fn8633(m, aI, aI)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	n = P + h
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n
	if uint32(l6) <= uint32(Q-n) {
		goto M
	}
	z = b + 4
	aB = 1
	a3 = m.G0
	f = a3 - 16
	m.G0 = f
	R = l6 + n
	if uint32(l6) <= uint32(R) {
		goto N
	}
	aC = 0
	Fn8633(m, aC, aC)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	if h == 0 {
		y = w
		P = x
		Q = O
		goto a
	}
	base.MemoryCopy(m, w+x, l1+d, h)
	y = w
	P = x
	Q = O
	goto a
r:
	if av == d {
		y = u
		P = c
		Q = J
		goto a
	}
	w = u
	x = c
	O = J
	goto h
O:
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	w = a1
	x = a2
	O = a0
	goto h
s:
	ay = *(*int32)(unsafe.Add(a, uint32(v)))
	aV = *(*int32)(unsafe.Add(a, uint32(v)+4))
	az = 8
	aA = ay << 1
	if uint32(K) < uint32(aA) {
		goto P
	}
	L = K
Q:
	if uint32(L) < uint32(az) {
		goto R
	}
	N = L
S:
	Fn8635(m, e+4, ay, aV, N, aw, aw)
	a = m.M
	aW = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if aW != 1 {
		goto T
	}
	aX = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aY = *(*int32)(unsafe.Add(a, uint32(e)+12))
	Fn8633(m, aX, aY)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
P:
	L = aA
	goto Q
R:
	N = az
	goto S
T:
	aZ = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(v))) = N
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = aZ
	m.G0 = e + 16
	goto O
b:
	aG = V + l6
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aG
	d = aT
	u = U
	c = aG
	goto p
i:
	if l6 == 0 {
		U = A
		V = B
		goto b
	}
	base.MemoryCopy(m, A+B, l5, l6)
	U = A
	V = B
	goto b
M:
	if l6 == 0 {
		U = y
		V = n
		goto b
	}
	A = y
	B = n
	goto i
U:
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ba = *(*int32)(unsafe.Add(a, uint32(b)+12))
	A = a9
	B = ba
	goto i
N:
	aD = *(*int32)(unsafe.Add(a, uint32(z)))
	a4 = *(*int32)(unsafe.Add(a, uint32(z)+4))
	aE = 8
	aF = aD << 1
	if uint32(R) < uint32(aF) {
		goto V
	}
	S = R
W:
	if uint32(S) < uint32(aE) {
		goto X
	}
	T = S
Y:
	Fn8635(m, f+4, aD, a4, T, aB, aB)
	a = m.M
	a5 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if a5 != 1 {
		goto Z
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	a7 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	Fn8633(m, a6, a7)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
V:
	S = aF
	goto W
X:
	T = aE
	goto Y
Z:
	a8 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(z))) = T
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = a8
	m.G0 = f + 16
	goto U
c:
	bk = *(*int64)(unsafe.Add(a, uint32(b)+4))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bk
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = Z + i
	goto l
j:
	if i == 0 {
		Z = D
		goto c
	}
	base.MemoryCopy(m, aM+D, l1+d, i)
	Z = D
	goto c
K:
	if l2 == d {
		Z = c
		goto c
	}
	aM = u
	D = c
	goto j
aa:
	bi = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bj = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aM = bi
	D = bj
	goto j
L:
	aJ = *(*int32)(unsafe.Add(a, uint32(C)))
	bd = *(*int32)(unsafe.Add(a, uint32(C)+4))
	aK = 8
	aL = aJ << 1
	if uint32(W) < uint32(aL) {
		goto ab
	}
	X = W
ac:
	if uint32(X) < uint32(aK) {
		goto ad
	}
	Y = X
ae:
	Fn8635(m, g+4, aJ, bd, Y, aH, aH)
	a = m.M
	be = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if be != 1 {
		goto af
	}
	bf = *(*int32)(unsafe.Add(a, uint32(g)+8))
	bg = *(*int32)(unsafe.Add(a, uint32(g)+12))
	Fn8633(m, bf, bg)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	X = aL
	goto ac
ad:
	Y = aK
	goto ae
af:
	bh = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(C))) = Y
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = bh
	m.G0 = g + 16
	goto aa
}
func Fn9429(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var aX, b, aY, aZ, K, y, Q, R, S, T, L, U, a0, V, a1, W int32
	var f, a2, a3, X, z, a4, a5, a6, a7, i, Y, Z, a8, a9, ba, bb int32
	var A, aa, bc, ab, c, bd, j, B, ac, C, be, bf, bg, ad, bh, bi int32
	var g, ae, af, bj, bk, bl, bm, ag, s, bn, t, bo, ah, ai, k, bp int32
	var aj, ak, bq, al, br, am, an, bs, ao, N, ap, aq, bt, u, bu, bv int32
	var ar, D, bw, bx, by, bz, l, as, at, bA, bB, bC, bD, E, au, bE int32
	var av, d, bF, aw, n, F, ax, G, ay, az, bG, bH, bI, aA, bJ, bK int32
	var h, aB, aC, bL, bM, bN, bO, aD, v, bP, w, bQ, aE, aF, o, bR int32
	var aG, aH, bS, aI, bT, aJ, aK, bU, aL, O, aM, aN, bV, x, bW, bX int32
	var aO, H, bY, bZ, b0, b1, p, aP, aQ, b2, b3, b4, b5, I, aR, b6 int32
	var aS, e, b7, q, J, aT, b8, r, P, aU, b9, ca, cb, aV, aW int32
	var cc, cd, ce, cf, cg, ch, ci, cj, ck, cl, cm, cn, co, cp, cq, cr int64
	var cs, ct, cu, cv, cw, cx, cy, cz int64
	_, _, _, _ = be, bs, bG, bU
	aX = m.G0
	b = aX - 144
	m.G0 = b
	if l1 == 0 {
		goto l
	}
	aY = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(aY+87))))
	if aZ&32 != 0 {
		goto m
	}
l:
	Fn4147(m, 16960634, 4552)
	a = m.M
	f = 0
n:
	if f != 0 {
		goto o
	}
	a2 = 0
	a3 = *(*int32)(unsafe.Add(a, _consts[0]))
	X = a3 + 88
	z = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(X))) = a2
	if z == 0 {
		goto p
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(z)+4))
	a5 = *(*int32)(unsafe.Add(a, _consts[134]))
	if a5 == 2 {
		goto q
	}
	a6 = 0
	a7 = m.G0
	i = a7 - 16
	m.G0 = i
	Y = *(*int32)(unsafe.Add(a, _consts[131]))
	*(*int32)(unsafe.Add(a, _consts[131])) = a6
	Z = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = Z
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = Y
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = b + 143
	a8 = *(*int32)(unsafe.Add(a, _consts[134]))
	if a8 != 2 {
		goto r
	}
	Fn4273(m, Z)
	a = m.M
	a9 = 0
	*(*int32)(unsafe.Add(a, _consts[131])) = Y
	ba = int32(*(*uint8)(unsafe.Add(a, _consts[133])))
	if ba == a9 {
		goto e
	}
	Fn8563(m)
	a = m.M
e:
	m.G0 = i + 16
q:
	bb = *(*int32)(unsafe.Add(a, _consts[135]))
	if a4 == bb {
		goto s
	}
	A = b + 104
	aa = 0
	bc = m.G0
	ab = 48
	c = bc - ab
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = z
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(aa)
	*(*uint8)(unsafe.Add(a, uint32(c)+36)) = uint8(aa)
	bd = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+47)) = uint8(bd)
	Fn11411(m, c+36, c+47)
	a = m.M
	cc = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(A)+24)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(A)+16)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(A)+8)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(A))) = cf
	m.G0 = c + ab
t:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	C = b + 104
	cg = *(*int64)(unsafe.Add(a, uint32(C)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(C)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(C)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(C)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cj
b:
	m.G0 = b + 144
	return
u:
	Fn8570(m, H)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
v:
	Fn8570(m, D)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
s:
	Fn8570(m, z)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	be = 0
	ck = *(*int64)(unsafe.Add(a, _consts[138]))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ck
	bf = *(*int32)(unsafe.Add(a, _consts[139]))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = b + 143
	if bf == 2 {
		ag = 20508068
		goto w
	}
	bg = 20508064
	ad = b + 44
	bh = 0
	bi = m.G0
	g = bi - 32
	m.G0 = g
	ae = *(*int32)(unsafe.Add(a, _consts[131]))
	*(*int32)(unsafe.Add(a, _consts[131])) = bh
	af = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = af
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = ae
	bj = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = bj
	cl = *(*int64)(unsafe.Add(a, uint32(ad)))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = cl
	bk = *(*int32)(unsafe.Add(a, _consts[139]))
	if bk != 2 {
		goto x
	}
	Fn4273(m, af)
	a = m.M
	bl = 0
	*(*int32)(unsafe.Add(a, _consts[131])) = ae
	bm = int32(*(*uint8)(unsafe.Add(a, _consts[133])))
	if bm == bl {
		goto f
	}
	Fn8563(m)
	a = m.M
f:
	m.G0 = g + 32
	ag = 20508068
w:
	s = *(*int32)(unsafe.Add(a, uint32(ag)))
	bn = m.G0
	t = bn - 16
	m.G0 = t
	bo = *(*int32)(unsafe.Add(a, uint32(s+4)))
	if bo != 20225472 {
		goto y
	}
	ah = *(*int32)(unsafe.Add(a, uint32(s+12)))
	if ah != -1 {
		aq = ah
		goto g
	}
y:
	ai = Fn2165(m, s)
	a = m.M
	if ai != -1 {
		aq = ai
		goto g
	}
	k = Fn4125(m)
	a = m.M
	bp = *(*int32)(unsafe.Add(a, uint32(k+4)))
	aj = *(*int32)(unsafe.Add(a, _consts[12]))
	if bp == aj {
		goto z
	}
	Fn4105(m, k)
	a = m.M
	u = -1
c:
	m.G0 = t + 16
	if -1 < u {
		goto A
	}
	bu = 0
	bv = *(*int32)(unsafe.Add(a, _consts[0]))
	ar = bv + 88
	D = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = bu
	if D == 0 {
		goto B
	}
	bw = *(*int32)(unsafe.Add(a, uint32(D)+4))
	bx = *(*int32)(unsafe.Add(a, _consts[134]))
	if bx == 2 {
		goto C
	}
	by = 0
	bz = m.G0
	l = bz - 16
	m.G0 = l
	as = *(*int32)(unsafe.Add(a, _consts[131]))
	*(*int32)(unsafe.Add(a, _consts[131])) = by
	at = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = at
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = as
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = b + 143
	bA = *(*int32)(unsafe.Add(a, _consts[134]))
	if bA != 2 {
		goto D
	}
	Fn4273(m, at)
	a = m.M
	bB = 0
	*(*int32)(unsafe.Add(a, _consts[131])) = as
	bC = int32(*(*uint8)(unsafe.Add(a, _consts[133])))
	if bC == bB {
		goto h
	}
	Fn8563(m)
	a = m.M
h:
	m.G0 = l + 16
C:
	bD = *(*int32)(unsafe.Add(a, _consts[135]))
	if bw == bD {
		goto v
	}
	E = b + 8
	au = 0
	bE = m.G0
	av = 48
	d = bE - av
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = D
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(au)
	*(*uint8)(unsafe.Add(a, uint32(d)+36)) = uint8(au)
	bF = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+47)) = uint8(bF)
	Fn11411(m, d+36, d+47)
	a = m.M
	cm = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(E)+24)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(E)+16)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(E)+8)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(E))) = cp
	m.G0 = d + av
E:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	G = b + 8
	cq = *(*int64)(unsafe.Add(a, uint32(G)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(G)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(G)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(G)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ct
	ay = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ay {
		goto b
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = az
	if az != 0 {
		goto b
	}
	Fn2144(m, f)
	a = m.M
	goto b
m:
	K = 0
	y = Fn1844(m, l1, K)
	a = m.M
	if y == K {
		W = K
		goto F
	}
	Q = *(*int32)(unsafe.Add(a, _consts[11]))
	R = *(*int32)(unsafe.Add(a, uint32(Q+3836)))
	S = R + 4
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	L = y + -8
	*(*int32)(unsafe.Add(a, uint32(T))) = L
	U = y + -4
	a0 = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(U))) = T | a0&3
	V = Q + 3824
	a1 = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(V))) = a1 + 1
	*(*int32)(unsafe.Add(a, uint32(L))) = R
	*(*int32)(unsafe.Add(a, uint32(S))) = L
	W = y
F:
	f = W
	goto n
p:
	j = b + 104
	B = Fn12722(m, 8)
	a = m.M
	if B != 0 {
		goto G
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
r:
	Fn11406(m, i+4)
	a = m.M
	goto e
G:
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(B))) = 19765396
	ac = 0
	*(*uint8)(unsafe.Add(a, uint32(j)+28)) = uint8(ac)
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = B
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(ac)
	goto t
x:
	Fn8670(m, bg, g+8)
	a = m.M
	goto f
A:
	bG = 0
	cu = *(*int64)(unsafe.Add(a, _consts[140]))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cu
	bH = *(*int32)(unsafe.Add(a, _consts[141]))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = b + 143
	if bH == 2 {
		aD = 20508084
		goto H
	}
	bI = 20508080
	aA = b + 44
	bJ = 0
	bK = m.G0
	h = bK - 32
	m.G0 = h
	aB = *(*int32)(unsafe.Add(a, _consts[131]))
	*(*int32)(unsafe.Add(a, _consts[131])) = bJ
	aC = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = aC
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = aB
	bL = *(*int32)(unsafe.Add(a, uint32(aA)+8))
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = bL
	cv = *(*int64)(unsafe.Add(a, uint32(aA)))
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = cv
	bM = *(*int32)(unsafe.Add(a, _consts[141]))
	if bM != 2 {
		goto I
	}
	Fn4273(m, aC)
	a = m.M
	bN = 0
	*(*int32)(unsafe.Add(a, _consts[131])) = aB
	bO = int32(*(*uint8)(unsafe.Add(a, _consts[133])))
	if bO == bN {
		goto i
	}
	Fn8563(m)
	a = m.M
i:
	m.G0 = h + 32
	aD = 20508084
H:
	v = *(*int32)(unsafe.Add(a, uint32(aD)))
	bP = m.G0
	w = bP - 16
	m.G0 = w
	bQ = *(*int32)(unsafe.Add(a, uint32(v+4)))
	if bQ != 20225472 {
		goto J
	}
	aE = *(*int32)(unsafe.Add(a, uint32(v+12)))
	if aE != -1 {
		aN = aE
		goto j
	}
J:
	aF = Fn2165(m, v)
	a = m.M
	if aF != -1 {
		aN = aF
		goto j
	}
	o = Fn4125(m)
	a = m.M
	bR = *(*int32)(unsafe.Add(a, uint32(o+4)))
	aG = *(*int32)(unsafe.Add(a, _consts[12]))
	if bR == aG {
		goto K
	}
	Fn4105(m, o)
	a = m.M
	x = -1
d:
	m.G0 = w + 16
	if -1 < x {
		goto a
	}
	bW = 0
	bX = *(*int32)(unsafe.Add(a, _consts[0]))
	aO = bX + 88
	H = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = bW
	if H == 0 {
		goto L
	}
	bY = *(*int32)(unsafe.Add(a, uint32(H)+4))
	bZ = *(*int32)(unsafe.Add(a, _consts[134]))
	if bZ == 2 {
		goto M
	}
	b0 = 0
	b1 = m.G0
	p = b1 - 16
	m.G0 = p
	aP = *(*int32)(unsafe.Add(a, _consts[131]))
	*(*int32)(unsafe.Add(a, _consts[131])) = b0
	aQ = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = aQ
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = aP
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = b + 143
	b2 = *(*int32)(unsafe.Add(a, _consts[134]))
	if b2 != 2 {
		goto N
	}
	Fn4273(m, aQ)
	a = m.M
	b3 = 0
	*(*int32)(unsafe.Add(a, _consts[131])) = aP
	b4 = int32(*(*uint8)(unsafe.Add(a, _consts[133])))
	if b4 == b3 {
		goto k
	}
	Fn8563(m)
	a = m.M
k:
	m.G0 = p + 16
M:
	b5 = *(*int32)(unsafe.Add(a, _consts[135]))
	if bY == b5 {
		goto u
	}
	I = b + 64
	aR = 0
	b6 = m.G0
	aS = 48
	e = b6 - aS
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = H
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+8)) = uint8(aR)
	*(*uint8)(unsafe.Add(a, uint32(e)+36)) = uint8(aR)
	b7 = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+47)) = uint8(b7)
	Fn11411(m, e+36, e+47)
	a = m.M
	cw = *(*int64)(unsafe.Add(a, uint32(e)+32))
	*(*int64)(unsafe.Add(a, uint32(I)+24)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(e)+24))
	*(*int64)(unsafe.Add(a, uint32(I)+16)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(I)+8)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(I))) = cz
	m.G0 = e + aS
O:
	b8 = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if b8 == 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+88))
	P = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if P == 0 {
		goto P
	}
	aU = *(*int32)(unsafe.Add(a, uint32(r)))
	if aU == 0 {
		goto Q
	}
	m.T0[aU].(func(*base.Module, int32))(m, P)
	a = m.M
Q:
	b9 = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if b9 != 0 {
		Fn12726(m, P)
		a = m.M
	}
a:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = f
	goto b
g:
	bt = Fn1813(m, f, s, aq)
	a = m.M
	u = bt
	goto c
z:
	ak = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if ak != 20193232 {
		goto R
	}
	am = 17036955
	an = aj
S:
	*(*int32)(unsafe.Add(a, uint32(t))) = s
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = k
	bs = Fn4103(m, an, am, t)
	a = m.M
	ao = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ao {
		u = -1
		goto c
	}
	N = -1
	ap = ao + N
	*(*int32)(unsafe.Add(a, uint32(k))) = ap
	if ap != 0 {
		u = N
		goto c
	}
	Fn2144(m, k)
	a = m.M
	u = N
	goto c
R:
	bq = Fn2627(m, ak, 20193232)
	a = m.M
	if bq != 0 {
		goto T
	}
	al = 17036996
U:
	br = *(*int32)(unsafe.Add(a, _consts[12]))
	am = al
	an = br
	goto S
T:
	al = 17036955
	goto U
B:
	aw = 8
	n = b + aw
	F = Fn12722(m, aw)
	a = m.M
	if F != 0 {
		goto V
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
D:
	Fn11406(m, l+4)
	a = m.M
	goto h
V:
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(F))) = 19765396
	ax = 0
	*(*uint8)(unsafe.Add(a, uint32(n)+28)) = uint8(ax)
	*(*int32)(unsafe.Add(a, uint32(n)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = F
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(n))) = uint8(ax)
	goto E
I:
	Fn8670(m, bI, h+8)
	a = m.M
	goto i
j:
	bV = Fn1813(m, f, v, aN)
	a = m.M
	x = bV
	goto d
K:
	aH = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if aH != 20193232 {
		goto W
	}
	aJ = 17036955
	aK = aG
X:
	*(*int32)(unsafe.Add(a, uint32(w))) = v
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = o
	bU = Fn4103(m, aK, aJ, w)
	a = m.M
	aL = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aL {
		x = -1
		goto d
	}
	O = -1
	aM = aL + O
	*(*int32)(unsafe.Add(a, uint32(o))) = aM
	if aM != 0 {
		x = O
		goto d
	}
	Fn2144(m, o)
	a = m.M
	x = O
	goto d
W:
	bS = Fn2627(m, aH, 20193232)
	a = m.M
	if bS != 0 {
		goto Y
	}
	aI = 17036996
Z:
	bT = *(*int32)(unsafe.Add(a, _consts[12]))
	aJ = aI
	aK = bT
	goto X
Y:
	aI = 17036955
	goto Z
L:
	q = b + 64
	J = Fn12722(m, 8)
	a = m.M
	if J != 0 {
		goto aa
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
N:
	Fn11406(m, p+4)
	a = m.M
	goto k
aa:
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(J))) = 19765396
	aT = 0
	*(*uint8)(unsafe.Add(a, uint32(q)+28)) = uint8(aT)
	*(*int32)(unsafe.Add(a, uint32(q)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(q)+20)) = J
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(q))) = uint8(aT)
	goto O
P:
	ca = 0
	cb = *(*int32)(unsafe.Add(a, _consts[131]))
	if !(ca < cb) {
		Fn8601(m, r)
		a = m.M
		goto a
	}
	aV = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aV {
		goto a
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aW
	if aW != 0 {
		goto a
	}
	Fn2144(m, r)
	a = m.M
	goto a
}
func Fn9560(m *base.Module, l0 int32) int32 {
	a := m.M
	var ag, b, t, ah, ai, aj, ak, k, u, B, al, C, D, E, F, G int32
	var H, am, v, w, I, J, K, an, ao, x, L, h, ap, aq, N, O int32
	var P, i, ar, as, Q, R, S, j, at, au, T, U, av, aw, V, l int32
	var ax, ay, az, aA, e, W, X, aB, aC, aD, aE, aF, aG, n, aH, f int32
	var o, Y, p, Z, aI, aa, c, aJ, q, aK, aL, aM, y, r, aN, aO int32
	var ab, s, ac, ad, aP, g, aQ, aR, aS, z, aT, d, A, ae, aU, aV int32
	var aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5, af int64
	_, _ = al, aU
	ag = m.G0
	b = ag - 112
	m.G0 = b
	t = *(*int32)(unsafe.Add(a, _consts[131]))
	if t <= -1 {
		goto k
	}
	ah = 0
	*(*int32)(unsafe.Add(a, _consts[131])) = t + 1
	ai = int32(*(*uint8)(unsafe.Add(a, _consts[133])))
	if ai == ah {
		goto l
	}
	aj = 0
	ak = m.G0
	k = ak - 16
	m.G0 = k
	u = int32(*(*uint8)(unsafe.Add(a, _consts[133])))
	if u == 1 {
		goto m
	}
	B = u
n:
	*(*uint8)(unsafe.Add(a, _consts[133])) = uint8(B)
	if u != 1 {
		goto d
	}
	al = 0
	C = int32(*(*uint8)(unsafe.Add(a, _consts[142])))
	D = 1
	*(*uint8)(unsafe.Add(a, _consts[142])) = uint8(D)
	*(*uint8)(unsafe.Add(a, uint32(k)+15)) = uint8(C)
	if C == D {
		goto o
	}
	E = 0
	F = *(*int32)(unsafe.Add(a, _consts[143]))
	if F == E {
		goto p
	}
	G = 0
	H = *(*int32)(unsafe.Add(a, _consts[144]))
	am = *(*int32)(unsafe.Add(a, _consts[145]))
	*(*int64)(unsafe.Add(a, _consts[145])) = 17179869184
	*(*int32)(unsafe.Add(a, _consts[143])) = G
	*(*uint8)(unsafe.Add(a, _consts[142])) = uint8(G)
	v = E
q:
	w = *(*int32)(unsafe.Add(a, uint32(H+v)))
	I = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < I {
		goto f
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = J
	if J != 0 {
		goto f
	}
	Fn2144(m, w)
	a = m.M
f:
	K = v + 4
	if F<<2 != K {
		v = K
		goto q
	}
	if am == 0 {
		goto d
	}
	Fn12725(m, H)
	a = m.M
d:
	m.G0 = k + 16
l:
	ao = Fn8891(m, l0, 4736)
	a = m.M
	if ao != 0 {
		goto r
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if x != 0 {
		goto s
	}
	L = -1
t:
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = L
	if x != 0 {
		goto u
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if h == 0 {
		goto a
	}
	ap = 0
	aq = *(*int32)(unsafe.Add(a, _consts[131]))
	if ap < aq {
		goto v
	}
	Fn8601(m, h)
	a = m.M
a:
	P = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = P
	i = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if i == P {
		goto b
	}
	ar = 0
	as = *(*int32)(unsafe.Add(a, _consts[131]))
	if ar < as {
		goto w
	}
	Fn8601(m, i)
	a = m.M
b:
	S = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = S
	j = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if j == S {
		goto c
	}
	at = 0
	au = *(*int32)(unsafe.Add(a, _consts[131]))
	if at < au {
		goto x
	}
	Fn8601(m, j)
	a = m.M
c:
	A = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = A
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = A
	ae = A
y:
	aU = 0
	aV = *(*int32)(unsafe.Add(a, _consts[131]))
	*(*int32)(unsafe.Add(a, _consts[131])) = aV + -1
	m.G0 = b + 112
	return ae
z:
	Fn11121(m, 12, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
A:
	aT = m.G0
	d = aT - 32
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(d))) = 20089860
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 19765504
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = b + 111
	af = 32
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = base.I64_extend_i32_u(int32(4626))<<(uint(af)%64) | base.I64_extend_i32_u(d+8)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = base.I64_extend_i32_u(int32(4606))<<(uint(af)%64) | base.I64_extend_i32_u(d)
	Fn8594(m, 16780435, d+16, 20089916)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	aS = m.G0
	z = aS - 16
	m.G0 = z
	if t != -1 {
		goto B
	}
	*(*int64)(unsafe.Add(a, uint32(z)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(int32(19764236))
	Fn8594(m, 16780778, z+8, 19764788)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	B = aj
	goto n
p:
	an = 0
	*(*uint8)(unsafe.Add(a, _consts[142])) = uint8(an)
	goto d
o:
	Fn10203(m, k+15, 17063712, 20103702, 20103736)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	ae = -1
	goto y
C:
	aQ = *(*int32)(unsafe.Add(a, uint32(r+4)))
	aR = *(*int32)(unsafe.Add(a, uint32(r+12)))
	Fn8567(m, y, aQ, aR)
	a = m.M
	goto g
D:
	aP = m.G0
	g = aP - 16
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = 60
	*(*int32)(unsafe.Add(a, uint32(g))) = 19764452
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(g)
	Fn8594(m, 16780778, g+8, 19764512)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	if y != 0 {
		goto C
	}
	aN = 0
	aO = *(*int32)(unsafe.Add(a, _consts[0]))
	ab = aO + 88
	s = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = r
	if s == aN {
		goto e
	}
	ac = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ac {
		goto e
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ad
	if ad != 0 {
		goto e
	}
	Fn2144(m, s)
	a = m.M
e:
	goto g
i:
	aK = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if aK != 1 {
		goto D
	}
	aL = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aM = *(*int32)(unsafe.Add(a, uint32(b)+68))
	y = aM
	r = aL
	goto h
E:
	p = b + 8
	Z = 0
	aI = m.G0
	aa = 48
	c = aI - aa
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = l
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(Z)
	*(*uint8)(unsafe.Add(a, uint32(c)+36)) = uint8(Z)
	aJ = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+47)) = uint8(aJ)
	Fn11411(m, c+36, c+47)
	a = m.M
	aY = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(p)+24)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(p)+16)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(p))) = a1
	m.G0 = c + aa
	q = b + 48
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(q)+24)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(q)+16)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(q))) = a5
	goto i
F:
	f = b + 48
	o = Fn12722(m, 8)
	a = m.M
	if o != 0 {
		goto G
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
u:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 19766200
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 96
	aF = Fn8815(m, b, 19766309, 16)
	a = m.M
	if aF != 0 {
		goto A
	}
	aG = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aG
	aW = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aW
	n = Fn12723(m, 12)
	a = m.M
	if n == 0 {
		goto z
	}
	aH = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = aH
	aX = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(n))) = aX
	y = n
	r = 19765380
	goto h
r:
	av = 0
	aw = *(*int32)(unsafe.Add(a, _consts[0]))
	V = aw + 88
	l = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(V))) = av
	if l == 0 {
		goto F
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l)+4))
	ay = *(*int32)(unsafe.Add(a, _consts[134]))
	if ay == 2 {
		goto H
	}
	az = 0
	aA = m.G0
	e = aA - 16
	m.G0 = e
	W = *(*int32)(unsafe.Add(a, _consts[131]))
	*(*int32)(unsafe.Add(a, _consts[131])) = az
	X = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = X
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = W
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = b + 111
	aB = *(*int32)(unsafe.Add(a, _consts[134]))
	if aB != 2 {
		goto I
	}
	Fn4273(m, X)
	a = m.M
	aC = 0
	*(*int32)(unsafe.Add(a, _consts[131])) = W
	aD = int32(*(*uint8)(unsafe.Add(a, _consts[133])))
	if aD == aC {
		goto j
	}
	Fn8563(m)
	a = m.M
j:
	m.G0 = e + 16
H:
	aE = *(*int32)(unsafe.Add(a, _consts[135]))
	if ax != aE {
		goto E
	}
	Fn8570(m, l)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
s:
	L = x
	goto t
v:
	N = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < N {
		goto a
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = O
	if O != 0 {
		goto a
	}
	Fn2144(m, h)
	a = m.M
	goto a
w:
	Q = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < Q {
		goto b
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = R
	if R != 0 {
		goto b
	}
	Fn2144(m, i)
	a = m.M
	goto b
x:
	T = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < T {
		goto c
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = U
	if U != 0 {
		goto c
	}
	Fn2144(m, j)
	a = m.M
	goto c
I:
	Fn11406(m, e+4)
	a = m.M
	goto j
G:
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(o))) = 19765396
	Y = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+28)) = uint8(Y)
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = o
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(Y)
	goto i
B:
	Fn8594(m, 19764804, 125, 19764868)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn9585(m *base.Module, l0 int32) int32 {
	a := m.M
	var ag, b, t, ah, ai, aj, ak, k, u, B, al, C, D, E, F, G int32
	var H, am, v, w, I, J, K, an, ao, x, L, h, ap, aq, N, O int32
	var P, i, ar, as, Q, R, S, j, at, au, T, U, av, aw, V, l int32
	var ax, ay, az, aA, e, W, X, aB, aC, aD, aE, aF, aG, n, aH, f int32
	var o, Y, p, Z, aI, aa, c, aJ, q, aK, aL, aM, y, r, aN, aO int32
	var ab, s, ac, ad, aP, g, aQ, aR, aS, z, aT, d, A, ae, aU, aV int32
	var aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5, af int64
	_, _ = al, aU
	ag = m.G0
	b = ag - 112
	m.G0 = b
	t = *(*int32)(unsafe.Add(a, _consts[131]))
	if t <= -1 {
		goto k
	}
	ah = 0
	*(*int32)(unsafe.Add(a, _consts[131])) = t + 1
	ai = int32(*(*uint8)(unsafe.Add(a, _consts[133])))
	if ai == ah {
		goto l
	}
	aj = 0
	ak = m.G0
	k = ak - 16
	m.G0 = k
	u = int32(*(*uint8)(unsafe.Add(a, _consts[133])))
	if u == 1 {
		goto m
	}
	B = u
n:
	*(*uint8)(unsafe.Add(a, _consts[133])) = uint8(B)
	if u != 1 {
		goto d
	}
	al = 0
	C = int32(*(*uint8)(unsafe.Add(a, _consts[142])))
	D = 1
	*(*uint8)(unsafe.Add(a, _consts[142])) = uint8(D)
	*(*uint8)(unsafe.Add(a, uint32(k)+15)) = uint8(C)
	if C == D {
		goto o
	}
	E = 0
	F = *(*int32)(unsafe.Add(a, _consts[143]))
	if F == E {
		goto p
	}
	G = 0
	H = *(*int32)(unsafe.Add(a, _consts[144]))
	am = *(*int32)(unsafe.Add(a, _consts[145]))
	*(*int64)(unsafe.Add(a, _consts[145])) = 17179869184
	*(*int32)(unsafe.Add(a, _consts[143])) = G
	*(*uint8)(unsafe.Add(a, _consts[142])) = uint8(G)
	v = E
q:
	w = *(*int32)(unsafe.Add(a, uint32(H+v)))
	I = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < I {
		goto f
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = J
	if J != 0 {
		goto f
	}
	Fn2144(m, w)
	a = m.M
f:
	K = v + 4
	if F<<2 != K {
		v = K
		goto q
	}
	if am == 0 {
		goto d
	}
	Fn12725(m, H)
	a = m.M
d:
	m.G0 = k + 16
l:
	ao = Fn8891(m, l0, 4740)
	a = m.M
	if ao != 0 {
		goto r
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+232))
	if x != 0 {
		goto s
	}
	L = -1
t:
	*(*int32)(unsafe.Add(a, uint32(l0)+232)) = L
	if x != 0 {
		goto u
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	if h == 0 {
		goto a
	}
	ap = 0
	aq = *(*int32)(unsafe.Add(a, _consts[131]))
	if ap < aq {
		goto v
	}
	Fn8601(m, h)
	a = m.M
a:
	P = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+184)) = P
	i = *(*int32)(unsafe.Add(a, uint32(l0)+192))
	if i == P {
		goto b
	}
	ar = 0
	as = *(*int32)(unsafe.Add(a, _consts[131]))
	if ar < as {
		goto w
	}
	Fn8601(m, i)
	a = m.M
b:
	S = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+192)) = S
	j = *(*int32)(unsafe.Add(a, uint32(l0)+196))
	if j == S {
		goto c
	}
	at = 0
	au = *(*int32)(unsafe.Add(a, _consts[131]))
	if at < au {
		goto x
	}
	Fn8601(m, j)
	a = m.M
c:
	A = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+232)) = A
	*(*int32)(unsafe.Add(a, uint32(l0)+196)) = A
	ae = A
y:
	aU = 0
	aV = *(*int32)(unsafe.Add(a, _consts[131]))
	*(*int32)(unsafe.Add(a, _consts[131])) = aV + -1
	m.G0 = b + 112
	return ae
z:
	Fn11121(m, 12, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
A:
	aT = m.G0
	d = aT - 32
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(d))) = 20089860
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 19765504
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = b + 111
	af = 32
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = base.I64_extend_i32_u(int32(4626))<<(uint(af)%64) | base.I64_extend_i32_u(d+8)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = base.I64_extend_i32_u(int32(4606))<<(uint(af)%64) | base.I64_extend_i32_u(d)
	Fn8594(m, 16780435, d+16, 20089916)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	aS = m.G0
	z = aS - 16
	m.G0 = z
	if t != -1 {
		goto B
	}
	*(*int64)(unsafe.Add(a, uint32(z)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(int32(19764236))
	Fn8594(m, 16780778, z+8, 19764788)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	B = aj
	goto n
p:
	an = 0
	*(*uint8)(unsafe.Add(a, _consts[142])) = uint8(an)
	goto d
o:
	Fn10203(m, k+15, 17063712, 20103702, 20103736)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	ae = -1
	goto y
C:
	aQ = *(*int32)(unsafe.Add(a, uint32(r+4)))
	aR = *(*int32)(unsafe.Add(a, uint32(r+12)))
	Fn8567(m, y, aQ, aR)
	a = m.M
	goto g
D:
	aP = m.G0
	g = aP - 16
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = 60
	*(*int32)(unsafe.Add(a, uint32(g))) = 19764452
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(g)
	Fn8594(m, 16780778, g+8, 19764512)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	if y != 0 {
		goto C
	}
	aN = 0
	aO = *(*int32)(unsafe.Add(a, _consts[0]))
	ab = aO + 88
	s = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = r
	if s == aN {
		goto e
	}
	ac = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ac {
		goto e
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ad
	if ad != 0 {
		goto e
	}
	Fn2144(m, s)
	a = m.M
e:
	goto g
i:
	aK = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if aK != 1 {
		goto D
	}
	aL = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aM = *(*int32)(unsafe.Add(a, uint32(b)+68))
	y = aM
	r = aL
	goto h
E:
	p = b + 8
	Z = 0
	aI = m.G0
	aa = 48
	c = aI - aa
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = l
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(Z)
	*(*uint8)(unsafe.Add(a, uint32(c)+36)) = uint8(Z)
	aJ = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+47)) = uint8(aJ)
	Fn11411(m, c+36, c+47)
	a = m.M
	aY = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(p)+24)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(p)+16)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(p))) = a1
	m.G0 = c + aa
	q = b + 48
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(q)+24)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(q)+16)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(q))) = a5
	goto i
F:
	f = b + 48
	o = Fn12722(m, 8)
	a = m.M
	if o != 0 {
		goto G
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
u:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 19766200
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 96
	aF = Fn8815(m, b, 19766309, 16)
	a = m.M
	if aF != 0 {
		goto A
	}
	aG = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aG
	aW = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aW
	n = Fn12723(m, 12)
	a = m.M
	if n == 0 {
		goto z
	}
	aH = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = aH
	aX = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(n))) = aX
	y = n
	r = 19765380
	goto h
r:
	av = 0
	aw = *(*int32)(unsafe.Add(a, _consts[0]))
	V = aw + 88
	l = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(V))) = av
	if l == 0 {
		goto F
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l)+4))
	ay = *(*int32)(unsafe.Add(a, _consts[134]))
	if ay == 2 {
		goto H
	}
	az = 0
	aA = m.G0
	e = aA - 16
	m.G0 = e
	W = *(*int32)(unsafe.Add(a, _consts[131]))
	*(*int32)(unsafe.Add(a, _consts[131])) = az
	X = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = X
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = W
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = b + 111
	aB = *(*int32)(unsafe.Add(a, _consts[134]))
	if aB != 2 {
		goto I
	}
	Fn4273(m, X)
	a = m.M
	aC = 0
	*(*int32)(unsafe.Add(a, _consts[131])) = W
	aD = int32(*(*uint8)(unsafe.Add(a, _consts[133])))
	if aD == aC {
		goto j
	}
	Fn8563(m)
	a = m.M
j:
	m.G0 = e + 16
H:
	aE = *(*int32)(unsafe.Add(a, _consts[135]))
	if ax != aE {
		goto E
	}
	Fn8570(m, l)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
s:
	L = x
	goto t
v:
	N = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < N {
		goto a
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = O
	if O != 0 {
		goto a
	}
	Fn2144(m, h)
	a = m.M
	goto a
w:
	Q = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < Q {
		goto b
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = R
	if R != 0 {
		goto b
	}
	Fn2144(m, i)
	a = m.M
	goto b
x:
	T = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < T {
		goto c
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = U
	if U != 0 {
		goto c
	}
	Fn2144(m, j)
	a = m.M
	goto c
I:
	Fn11406(m, e+4)
	a = m.M
	goto j
G:
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(o))) = 19765396
	Y = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+28)) = uint8(Y)
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = o
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(Y)
	goto i
B:
	Fn8594(m, 19764804, 125, 19764868)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn9620(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var A, aq, b, ar, as, at, H, au, av, e, I, J, aw, ax, ay, az int32
	var K, aA, aB, q, r, aC, aD, o, aE, L, s, N, O, B, C, d int32
	var P, D, aF, aG, Q, t, aH, aI, aJ, aK, g, R, S, aL, aM, aN int32
	var aO, u, T, aP, U, c, aQ, h, v, V, aR, aS, aT, i, W, aU int32
	var j, p, k, w, aV, aW, aX, X, Y, aY, x, Z, aa, aZ, a0, y int32
	var ab, ac, a1, l, E, ad, a2, a3, a4, ae, af, ag, ah, f, z, ai int32
	var aj, ak, al, a5, a6, a7, am, an, ao, F int32
	var a8, a9, n, G, ap, ba, bb, bc, bd, be, bf, bg, bh int64
	_, _ = ar, aE
	A = 0
	aq = m.G0
	b = aq - 96
	m.G0 = b
	if l2 != 1 {
		goto k
	}
	ar = 0
	a8 = *(*int64)(unsafe.Add(a, _consts[146]))
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = a8
	as = *(*int32)(unsafe.Add(a, _consts[147]))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 95
	if as == 2 {
		K = 20507460
		goto l
	}
	at = 20507456
	H = b + 8
	au = 0
	av = m.G0
	e = av - 32
	m.G0 = e
	I = *(*int32)(unsafe.Add(a, _consts[131]))
	*(*int32)(unsafe.Add(a, _consts[131])) = au
	J = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = J
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = I
	aw = *(*int32)(unsafe.Add(a, uint32(H)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = aw
	a9 = *(*int64)(unsafe.Add(a, uint32(H)))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = a9
	ax = *(*int32)(unsafe.Add(a, _consts[147]))
	if ax != 2 {
		goto m
	}
	Fn4273(m, J)
	a = m.M
	ay = 0
	*(*int32)(unsafe.Add(a, _consts[131])) = I
	az = int32(*(*uint8)(unsafe.Add(a, _consts[133])))
	if az == ay {
		goto e
	}
	Fn8563(m)
	a = m.M
e:
	m.G0 = e + 32
	K = 20507460
l:
	aA = *(*int32)(unsafe.Add(a, uint32(K)))
	n = base.I64_extend_i32_u(l3)
	if 1024 < uint64(n) {
		goto n
	}
	d = base.I32_wrap_i64(n)<<4 + 20252432
c:
	if d == 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
	P = 0
	D = Fn873(m, aA, b+8, -2147483646, P)
	a = m.M
	if D == P {
		goto p
	}
	ah = A
	f = A
	z = A
q:
	ai = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ai {
		goto f
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aj
	if aj != 0 {
		goto f
	}
	Fn2144(m, d)
	a = m.M
f:
	if D != 0 {
		ao = D
		goto r
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741824 <= ak {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = ak + 1
s:
	if ah&1 != 0 {
		goto b
	}
	if z == 0 {
		goto t
	}
	al = *(*int32)(unsafe.Add(a, uint32(f)))
	if al == 0 {
		goto u
	}
	m.T0[al].(func(*base.Module, int32))(m, z)
	a = m.M
u:
	a5 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if a5 != 0 {
		Fn12726(m, z)
		a = m.M
	}
b:
	ao = l1
r:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ao
	F = 0
g:
	*(*int32)(unsafe.Add(a, uint32(l0))) = F
	m.G0 = b + 96
	return
a:
	ag = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741824 <= ag {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = ag + 1
v:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l1
	F = 0
	goto g
w:
	Fn8570(m, t)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
x:
	Fn11121(m, 8, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	i = b + 8
	W = 0
	aU = m.G0
	j = aU - 48
	m.G0 = j
	p = Fn1648(m, W)
	a = m.M
	if p == W {
		goto y
	}
	k = Fn2159(m, l1, p, 0)
	a = m.M
	if k != 0 {
		goto h
	}
	w = Fn4125(m)
	a = m.M
	if w == 0 {
		goto z
	}
	aV = *(*int32)(unsafe.Add(a, uint32(w)+4))
	aW = *(*int32)(unsafe.Add(a, _consts[134]))
	if aW == 2 {
		goto A
	}
	Fn8564(m, j+47)
	a = m.M
A:
	aX = *(*int32)(unsafe.Add(a, _consts[135]))
	if aV == aX {
		goto B
	}
	Fn8565(m, j+8, w)
	a = m.M
h:
	X = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < X {
		goto i
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = Y
	if Y != 0 {
		goto i
	}
	Fn2144(m, p)
	a = m.M
i:
	if k != 0 {
		goto C
	}
	aY = 1
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(aY)
	x = j + 8
	be = *(*int64)(unsafe.Add(a, uint32(x)+24))
	*(*int64)(unsafe.Add(a, uint32(i)+32)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(x)+16))
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(x)+8))
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(x)))
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = bh
d:
	m.G0 = j + 48
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if aZ != 0 {
		goto D
	}
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	if a0 == 0 {
		goto a
	}
	y = Fn12723(m, 8)
	a = m.M
	if y == 0 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = 69
	*(*int32)(unsafe.Add(a, uint32(y))) = 19599140
	ab = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(ab)
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 19578088
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = y
	ac = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = ac
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(ab)
	F = ac
	goto g
m:
	Fn8670(m, at, e+8)
	a = m.M
	goto e
n:
	if 1073741823 < uint64(n) {
		goto E
	}
	aB = 0
	q = *(*int32)(unsafe.Add(a, _consts[11]))
	r = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[29])))
	if r == aB {
		goto F
	}
	aC = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[29]))) = aC
	aD = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[30]))) = aD + -1
	Fn2197(m, r)
	a = m.M
	s = r
G:
	*(*int32)(unsafe.Add(a, uint32(s+12))) = base.I32_wrap_i64(n)
	N = 8
	*(*int32)(unsafe.Add(a, uint32(s+N))) = N
	d = s
	goto c
E:
	if uint64(n) < 1152921504606846976 {
		goto H
	}
	O = 3
I:
	B = Fn1646(m, O)
	a = m.M
	if B != 0 {
		goto J
	}
	d = 0
	goto c
F:
	o = Fn2372(m, 16)
	a = m.M
	if o == 0 {
		aE = Fn4137(m)
		a = m.M
		d = 0
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(o+4))) = 20189268
	L = *(*int32)(unsafe.Add(a, _consts[37]))
	if 1073741823 < L {
		goto K
	}
	*(*int32)(unsafe.Add(a, _consts[37])) = L + 1
K:
	Fn2197(m, o)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o+8))) = 1
	s = o
	goto G
J:
	G = n
	C = B + 12
L:
	*(*int32)(unsafe.Add(a, uint32(C))) = base.I32_wrap_i64(G) & 1073741823
	ap = int64(uint64(G) >> 30)
	if ap != 0 {
		G = ap
		C = C + 4
		goto L
	}
	d = B
	goto c
H:
	O = 2
	goto I
p:
	aF = 0
	aG = *(*int32)(unsafe.Add(a, _consts[0]))
	Q = aG + 88
	t = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = aF
	if t == 0 {
		goto M
	}
	aH = *(*int32)(unsafe.Add(a, uint32(t)+4))
	aI = *(*int32)(unsafe.Add(a, _consts[134]))
	if aI == 2 {
		goto N
	}
	aJ = 0
	aK = m.G0
	g = aK - 16
	m.G0 = g
	R = *(*int32)(unsafe.Add(a, _consts[131]))
	*(*int32)(unsafe.Add(a, _consts[131])) = aJ
	S = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = S
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = R
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = b + 95
	aL = *(*int32)(unsafe.Add(a, _consts[134]))
	if aL != 2 {
		goto O
	}
	Fn4273(m, S)
	a = m.M
	aM = 0
	*(*int32)(unsafe.Add(a, _consts[131])) = R
	aN = int32(*(*uint8)(unsafe.Add(a, _consts[133])))
	if aN == aM {
		goto j
	}
	Fn8563(m)
	a = m.M
j:
	m.G0 = g + 16
N:
	aO = *(*int32)(unsafe.Add(a, _consts[135]))
	if aH == aO {
		goto w
	}
	u = b + 56
	T = 0
	aP = m.G0
	U = 48
	c = aP - U
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = t
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(T)
	*(*uint8)(unsafe.Add(a, uint32(c)+36)) = uint8(T)
	aQ = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+47)) = uint8(aQ)
	Fn11411(m, c+36, c+47)
	a = m.M
	ba = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(u)+24)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(u)+16)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(u))) = bd
	m.G0 = c + U
P:
	aR = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aS = *(*int32)(unsafe.Add(a, uint32(b)+80))
	aT = *(*int32)(unsafe.Add(a, uint32(b)+76))
	ah = base.B2i32(aR == 0)
	f = aS
	z = aT
	goto q
M:
	h = b + 56
	v = Fn12722(m, 8)
	a = m.M
	if v != 0 {
		goto Q
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
O:
	Fn11406(m, g+4)
	a = m.M
	goto j
Q:
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(v))) = 19765396
	V = 0
	*(*uint8)(unsafe.Add(a, uint32(h)+28)) = uint8(V)
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = v
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(V)
	goto P
B:
	Fn8570(m, w)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
z:
	Fn8566(m, j+8)
	a = m.M
	goto h
y:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
C:
	Fn8981(m, i, k)
	a = m.M
	Z = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < Z {
		goto d
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aa
	if aa != 0 {
		goto d
	}
	Fn2144(m, k)
	a = m.M
	goto d
D:
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if a1 == 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)+40))
	E = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if E == 0 {
		goto R
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l)))
	if ad == 0 {
		goto S
	}
	m.T0[ad].(func(*base.Module, int32))(m, E)
	a = m.M
S:
	a2 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if a2 == 0 {
		goto a
	}
	Fn12726(m, E)
	a = m.M
	goto a
R:
	a3 = 0
	a4 = *(*int32)(unsafe.Add(a, _consts[131]))
	if !(a3 < a4) {
		Fn8601(m, l)
		a = m.M
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ae {
		goto a
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = af
	if af != 0 {
		goto a
	}
	Fn2144(m, l)
	a = m.M
	goto a
t:
	a6 = 0
	a7 = *(*int32)(unsafe.Add(a, _consts[131]))
	if !(a6 < a7) {
		Fn8601(m, f)
		a = m.M
		goto b
	}
	am = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < am {
		goto b
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = an
	if an != 0 {
		goto b
	}
	Fn2144(m, f)
	a = m.M
	goto b
}
func Fn10075(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var bi, b, d, c, aI, aJ, am, aK, aL, aM, bj, bk, af, n, aN, ag int32
	var aO, aP, az, aA, bl, bm, aB, aC, aD, aQ, aR, aS, aT, aU, aE, an int32
	var aV, aW, bn, aX, ao, aY, bo, aZ, bp, a0, a1, bq, br, a2, a3, a4 int32
	var bs, a5, bt, bu, aF, a6, a7, bv, bw, bx, by, ap, aq, ah, ai, v int64
	var w, x, y, z, A, B, aj, ak, o, bz, bA, bB, f, C, D, E int64
	var F, G, H, I, bC, bD, g, p, bE, a8, bF, h, J, K, L, N int64
	var O, P, Q, a9, bG, i, q, ba, bb, bH, j, R, S, T, U, V int64
	var W, X, bI, k, r, bc, u, al, ar, as, at, au, av, aw, ax, s int64
	var l, Y, Z, aa, ab, ac, ad, ae, e, t, bd, be, aG, bf, bg, ay int64
	var bh, aH, bJ, bK int64
	_ = bk
	bi = m.G0
	b = bi - 32
	m.G0 = b
	bs = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bs
	a5 = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = a5
	bt = *(*int64)(unsafe.Add(a, uint32(l0)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	*(*int64)(unsafe.Add(a, uint32(b))) = bu
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aF = (a5 + base.I64_extend_i32_u(c)) * 6364136223846793005
	if 8 < uint32(c) {
		goto e
	}
	if 1 < uint32(c) {
		goto f
	}
	a6 = 0
	if c != 1 {
		ap = a6
		aq = a6
		goto a
	}
	a7 = int64(*(*uint8)(unsafe.Add(a, uint32(d))))
	ap = a7
	aq = a7
a:
	ah = *(*int64)(unsafe.Add(a, uint32(b)))
	ai = ah ^ ap
	v = 56
	w = 65280
	x = 40
	y = 16711680
	z = 24
	A = 4278190080
	B = 8
	aj = *(*int64)(unsafe.Add(a, uint32(b)+8))
	ak = aj ^ aq
	o = (ai<<(uint(v)%64) | ai&w<<(uint(x)%64) | (ai&y<<(uint(z)%64) | ai&A<<(uint(B)%64)) | (int64(uint64(ah)>>(uint(B)%64))&A | int64(uint64(ah)>>(uint(z)%64))&y | (int64(uint64(ah)>>(uint(x)%64))&w | int64(uint64(ah)>>(uint(v)%64))))) * (ak ^ -1)
	bz = *(*int64)(unsafe.Add(a, uint32(b)+24))
	u = base.I64_rotl(o<<(uint(v)%64)|o&w<<(uint(x)%64)|(o&y<<(uint(z)%64)|o&A<<(uint(B)%64))|(int64(uint64(o)>>(uint(B)%64))&A|int64(uint64(o)>>(uint(z)%64))&y|(int64(uint64(o)>>(uint(x)%64))&w|int64(uint64(o)>>(uint(v)%64))))^(bz+aF)^(ak<<(uint(v)%64)|ak&w<<(uint(x)%64)|(ak&y<<(uint(z)%64)|ak&A<<(uint(B)%64))|(int64(uint64(aj)>>(uint(B)%64))&A|int64(uint64(aj)>>(uint(z)%64))&y|(int64(uint64(aj)>>(uint(x)%64))&w|int64(uint64(aj)>>(uint(v)%64)))))*ai, int64(23))
c:
	al = u ^ 255
	ar = 56
	as = 65280
	at = 40
	au = 16711680
	av = 24
	aw = 4278190080
	ax = 8
	s = (al<<(uint(ar)%64) | al&as<<(uint(at)%64) | (al&au<<(uint(av)%64) | al&aw<<(uint(ax)%64)) | (int64(uint64(u)>>(uint(ax)%64))&aw | int64(uint64(u)>>(uint(av)%64))&au | (int64(uint64(u)>>(uint(at)%64))&as | int64(uint64(u)>>(uint(ar)%64))))) * -6364136223846793006
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = s<<(uint(ar)%64) | s&as<<(uint(at)%64) | (s&au<<(uint(av)%64) | s&aw<<(uint(ax)%64)) | (int64(uint64(s)>>(uint(ax)%64))&aw | int64(uint64(s)>>(uint(av)%64))&au | (int64(uint64(s)>>(uint(at)%64))&as | int64(uint64(s)>>(uint(ar)%64)))) ^ al*3278503208170049880
	l = *(*int64)(unsafe.Add(a, uint32(b)+24))
	Y = 56
	Z = 65280
	aa = 40
	ab = 16711680
	ac = 24
	ad = 4278190080
	ae = 8
	e = *(*int64)(unsafe.Add(a, uint32(b)+16))
	t = (e<<(uint(Y)%64) | e&Z<<(uint(aa)%64) | (e&ab<<(uint(ac)%64) | e&ad<<(uint(ae)%64)) | (int64(uint64(e)>>(uint(ae)%64))&ad | int64(uint64(e)>>(uint(ac)%64))&ab | (int64(uint64(e)>>(uint(aa)%64))&Z | int64(uint64(e)>>(uint(Y)%64))))) * (l ^ -1)
	bd = base.I64_rotl((l<<(uint(Y)%64)|l&Z<<(uint(aa)%64)|(l&ab<<(uint(ac)%64)|l&ad<<(uint(ae)%64))|(int64(uint64(l)>>(uint(ae)%64))&ad|int64(uint64(l)>>(uint(ac)%64))&ab|(int64(uint64(l)>>(uint(aa)%64))&Z|int64(uint64(l)>>(uint(Y)%64)))))*e^(t<<(uint(Y)%64)|t&Z<<(uint(aa)%64)|(t&ab<<(uint(ac)%64)|t&ad<<(uint(ae)%64))|(int64(uint64(t)>>(uint(ae)%64))&ad|int64(uint64(t)>>(uint(ac)%64))&ab|(int64(uint64(t)>>(uint(aa)%64))&Z|int64(uint64(t)>>(uint(Y)%64))))), e)
	bj = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if bj != 0 {
		goto g
	}
	bk = Fn9515(m, l0, l0+16)
	a = m.M
g:
	af = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	be = int64(uint64(bd) >> 25)
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	aN = 0
	ag = af & base.I32_wrap_i64(bd)
	aO = aN
	aP = aN
	az = 0
h:
	aG = *(*int64)(unsafe.Add(a, uint32(n+ag)))
	bf = aG ^ be&127*72340172838076673
	bg = (bf ^ -1) & (bf + -72340172838076673) & -9187201950435737472
	if bg == 0 {
		goto i
	}
	ay = bg
j:
	aA = n - (int32(uint32(base.I32_wrap_i64(base.I64_ctz(ay)))>>3)+ag)&af<<4
	bl = *(*int32)(unsafe.Add(a, uint32(aA+-8)))
	if c != bl {
		goto k
	}
	bm = *(*int32)(unsafe.Add(a, uint32(aA+-12)))
	aB = 0
	if c == aB {
		aE = aB
		goto d
	}
	aC = d
	aD = bm
	aQ = c
l:
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(aC))))
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(aD))))
	if aR != aS {
		goto m
	}
	aT = 1
	aU = aQ + -1
	if aU != 0 {
		aC = aC + aT
		aD = aD + aT
		aQ = aU
		goto l
	}
	aE = aB
d:
	if aE == 0 {
		goto n
	}
k:
	bh = (ay + -1) & ay
	if bh != 0 {
		ay = bh
		goto j
	}
i:
	aH = aG & -9187201950435737472
	if aO == 1 {
		an = az
		goto o
	}
	if aH == 0 {
		goto p
	}
	an = (int32(uint32(base.I32_wrap_i64(base.I64_ctz(aH)))>>3) + ag) & af
o:
	if aH&(aG<<1) != 0 {
		goto q
	}
	a2 = 1
	a3 = an
r:
	a4 = aP + 8
	ag = (a4 + ag) & af
	aO = a2
	aP = a4
	az = a3
	goto h
e:
	if 16 < uint32(c) {
		goto s
	}
	bA = *(*int64)(unsafe.Add(a, uint32(b)))
	bB = *(*int64)(unsafe.Add(a, uint32(d)))
	f = bA ^ bB
	C = 56
	D = 65280
	E = 40
	F = 16711680
	G = 24
	H = 4278190080
	I = 8
	bC = *(*int64)(unsafe.Add(a, uint32(b)+8))
	bD = *(*int64)(unsafe.Add(a, uint32(d+c+-8)))
	g = bC ^ bD
	p = (f<<(uint(C)%64) | f&D<<(uint(E)%64) | (f&F<<(uint(G)%64) | f&H<<(uint(I)%64)) | (int64(uint64(f)>>(uint(I)%64))&H | int64(uint64(f)>>(uint(G)%64))&F | (int64(uint64(f)>>(uint(E)%64))&D | int64(uint64(f)>>(uint(C)%64))))) * (g ^ -1)
	bE = *(*int64)(unsafe.Add(a, uint32(b)+24))
	u = base.I64_rotl(p<<(uint(C)%64)|p&D<<(uint(E)%64)|(p&F<<(uint(G)%64)|p&H<<(uint(I)%64))|(int64(uint64(p)>>(uint(I)%64))&H|int64(uint64(p)>>(uint(G)%64))&F|(int64(uint64(p)>>(uint(E)%64))&D|int64(uint64(p)>>(uint(C)%64))))^(bE+aF)^(g<<(uint(C)%64)|g&D<<(uint(E)%64)|(g&F<<(uint(G)%64)|g&H<<(uint(I)%64))|(int64(uint64(g)>>(uint(I)%64))&H|int64(uint64(g)>>(uint(G)%64))&F|(int64(uint64(g)>>(uint(E)%64))&D|int64(uint64(g)>>(uint(C)%64)))))*f, int64(23))
	goto c
f:
	aI = d + c
	if !(3 < uint32(c)) {
		bv = int64(*(*uint8)(unsafe.Add(a, uint32(aI+-1))))
		bw = int64(*(*uint16)(unsafe.Add(a, uint32(d))))
		ap = bw
		aq = bv
		goto a
	}
	bx = int64(*(*uint32)(unsafe.Add(a, uint32(aI+-4))))
	by = int64(*(*uint32)(unsafe.Add(a, uint32(d))))
	ap = by
	aq = bx
	goto a
s:
	a8 = *(*int64)(unsafe.Add(a, uint32(b)))
	aJ = d + c + -16
	bF = *(*int64)(unsafe.Add(a, uint32(aJ)))
	h = a8 ^ bF
	J = 56
	K = 65280
	L = 40
	N = 16711680
	O = 24
	P = 4278190080
	Q = 8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+8))
	bG = *(*int64)(unsafe.Add(a, uint32(aJ)+8))
	i = a9 ^ bG
	q = (h<<(uint(J)%64) | h&K<<(uint(L)%64) | (h&N<<(uint(O)%64) | h&P<<(uint(Q)%64)) | (int64(uint64(h)>>(uint(Q)%64))&P | int64(uint64(h)>>(uint(O)%64))&N | (int64(uint64(h)>>(uint(L)%64))&K | int64(uint64(h)>>(uint(J)%64))))) * (i ^ -1)
	ba = *(*int64)(unsafe.Add(a, uint32(b)+24))
	am = d
	aK = c
	bb = base.I64_rotl(q<<(uint(J)%64)|q&K<<(uint(L)%64)|(q&N<<(uint(O)%64)|q&P<<(uint(Q)%64))|(int64(uint64(q)>>(uint(Q)%64))&P|int64(uint64(q)>>(uint(O)%64))&N|(int64(uint64(q)>>(uint(L)%64))&K|int64(uint64(q)>>(uint(J)%64))))^(ba+aF)^(i<<(uint(J)%64)|i&K<<(uint(L)%64)|(i&N<<(uint(O)%64)|i&P<<(uint(Q)%64))|(int64(uint64(i)>>(uint(Q)%64))&P|int64(uint64(i)>>(uint(O)%64))&N|(int64(uint64(i)>>(uint(L)%64))&K|int64(uint64(i)>>(uint(J)%64)))))*h, int64(23))
t:
	bH = *(*int64)(unsafe.Add(a, uint32(am)))
	j = a8 ^ bH
	R = 56
	S = 65280
	T = 40
	U = 16711680
	V = 24
	W = 4278190080
	X = 8
	bI = *(*int64)(unsafe.Add(a, uint32(am)+8))
	k = a9 ^ bI
	r = (j<<(uint(R)%64) | j&S<<(uint(T)%64) | (j&U<<(uint(V)%64) | j&W<<(uint(X)%64)) | (int64(uint64(j)>>(uint(X)%64))&W | int64(uint64(j)>>(uint(V)%64))&U | (int64(uint64(j)>>(uint(T)%64))&S | int64(uint64(j)>>(uint(R)%64))))) * (k ^ -1)
	bc = base.I64_rotl(r<<(uint(R)%64)|r&S<<(uint(T)%64)|(r&U<<(uint(V)%64)|r&W<<(uint(X)%64))|(int64(uint64(r)>>(uint(X)%64))&W|int64(uint64(r)>>(uint(V)%64))&U|(int64(uint64(r)>>(uint(T)%64))&S|int64(uint64(r)>>(uint(R)%64))))^(bb+ba)^(k<<(uint(R)%64)|k&S<<(uint(T)%64)|(k&U<<(uint(V)%64)|k&W<<(uint(X)%64))|(int64(uint64(k)>>(uint(X)%64))&W|int64(uint64(k)>>(uint(V)%64))&U|(int64(uint64(k)>>(uint(T)%64))&S|int64(uint64(k)>>(uint(R)%64)))))*j, int64(23))
	aL = 16
	aM = aK + -16
	if uint32(aL) < uint32(aM) {
		am = am + aL
		aK = aM
		bb = bc
		goto t
	}
	u = bc
	goto c
p:
	a2 = 0
	a3 = az
	goto r
b:
	m.G0 = b + 32
	return
n:
	*(*int32)(unsafe.Add(a, uint32(aA+-4))) = l2
	br = *(*int32)(unsafe.Add(a, uint32(l1)))
	if br == 0 {
		goto b
	}
	Fn12726(m, d)
	a = m.M
	goto b
m:
	aE = aR - aS
	goto d
q:
	aV = int32(*(*int8)(unsafe.Add(a, uint32(n+an))))
	if aV < 0 {
		aX = aV
		ao = an
		goto u
	}
	bJ = *(*int64)(unsafe.Add(a, uint32(n)))
	aW = int32(uint32(base.I32_wrap_i64(base.I64_ctz(bJ&-9187201950435737472))) >> 3)
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(n+aW))))
	aX = bn
	ao = aW
u:
	aY = base.I32_wrap_i64(be) & 127
	*(*uint8)(unsafe.Add(a, uint32(n+ao))) = uint8(aY)
	*(*uint8)(unsafe.Add(a, uint32(n+(ao+-8)&af+8))) = uint8(aY)
	bo = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aZ = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = bo - aX&aZ
	bp = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = bp + aZ
	a0 = n - ao<<4
	*(*int32)(unsafe.Add(a, uint32(a0+-4))) = l2
	a1 = a0 + -16
	bq = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(a1)+8)) = bq
	bK = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(a1))) = bK
	goto b
}
func Fn10123(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var ag, b, j, u, ah, e, v, ai, aj, ak, x, y, f, al, z, A int32
	var am, B, an, C, D, ao, E, F, G, ap, k, H, I, J, l, n int32
	var o, g, aq, p, ar, as, K, q, at, au, av, aw, h, L, N, ax int32
	var ay, az, aA, r, O, aB, P, c, aC, i, s, Q, t, aD, d, R int32
	var w, aE, S, T, U, V, W, X, Y, Z, aF, aa, ab, ac, ad, ae int32
	var af int32
	var aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU int64
	_ = ao
	ag = m.G0
	b = ag - 160
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l2
	j = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	u = b + 8
	ah = m.G0
	e = ah - 16
	m.G0 = e
	v = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if v == 20193232 {
		goto d
	}
	ai = *(*int32)(unsafe.Add(a, uint32(v+84)))
	if ai&536870912 != 0 {
		goto d
	}
	aj = Fn2627(m, v, 20193232)
	a = m.M
	if aj != 0 {
		goto d
	}
	Fn4147(m, 16960634, 2568)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u))) = 0
	o = -1
g:
	m.G0 = e + 16
	if o < 0 {
		goto m
	}
	if o == 0 {
		goto n
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Fn10148(m, b+8, g, 0, 1)
	a = m.M
	aq = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if aq == -1 {
		goto o
	}
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = base.I64_extend_i32_u(int32(4722))<<32 | base.I64_extend_i32_u(b+4)
	Fn8591(m, b+100, 16936324, b+48)
	a = m.M
	p = Fn12723(m, 12)
	a = m.M
	if p != 0 {
		goto p
	}
	Fn11121(m, 12, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	m.G0 = b + 160
	return
h:
	Fn2144(m, g)
	a = m.M
	goto b
c:
	ae = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ae {
		goto b
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = af
	if af != 0 {
		goto b
	}
	goto h
i:
	Fn2144(m, d)
	a = m.M
	goto c
a:
	ac = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ac {
		goto b
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ad
	if ad != 0 {
		goto b
	}
	goto h
j:
	Fn2144(m, d)
	a = m.M
	goto a
q:
	Fn8570(m, q)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	aF = *(*int32)(unsafe.Add(a, uint32(b)+108))
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = aF
	aU = *(*int64)(unsafe.Add(a, uint32(b)+100))
	*(*int64)(unsafe.Add(a, uint32(p))) = aU
	aa = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(aa)
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 19578104
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = p
	ab = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = ab
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(aa)
	*(*int32)(unsafe.Add(a, uint32(l0))) = ab
	Fn9637(m, b+8)
	a = m.M
	goto a
o:
	d = *(*int32)(unsafe.Add(a, uint32(b)+12))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	Fn8854(m, b+56, b+8|4)
	a = m.M
	if 1 < uint32(R) {
		goto r
	}
	w = 0
s:
	aE = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if aE != 1 {
		goto t
	}
	aO = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aR
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	switch w {
	case 0:
		goto c
	case 1:
		goto u
	default:
	}
	S = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < S {
		goto c
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = T
	if T != 0 {
		goto c
	}
	goto i
n:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	aD = 2
	*(*uint8)(unsafe.Add(a, uint32(l0)+16)) = uint8(aD)
	goto b
m:
	ar = 0
	as = *(*int32)(unsafe.Add(a, _consts[0]))
	K = as + 88
	q = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(K))) = ar
	if q == 0 {
		goto v
	}
	at = *(*int32)(unsafe.Add(a, uint32(q)+4))
	au = *(*int32)(unsafe.Add(a, _consts[134]))
	if au == 2 {
		goto w
	}
	av = 0
	aw = m.G0
	h = aw - 16
	m.G0 = h
	L = *(*int32)(unsafe.Add(a, _consts[131]))
	*(*int32)(unsafe.Add(a, _consts[131])) = av
	N = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = N
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = L
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = b + 159
	ax = *(*int32)(unsafe.Add(a, _consts[134]))
	if ax != 2 {
		goto x
	}
	Fn4273(m, N)
	a = m.M
	ay = 0
	*(*int32)(unsafe.Add(a, _consts[131])) = L
	az = int32(*(*uint8)(unsafe.Add(a, _consts[133])))
	if az == ay {
		goto k
	}
	Fn8563(m)
	a = m.M
k:
	m.G0 = h + 16
w:
	aA = *(*int32)(unsafe.Add(a, _consts[135]))
	if at == aA {
		goto q
	}
	r = b + 120
	O = 0
	aB = m.G0
	P = 48
	c = aB - P
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = q
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(O)
	*(*uint8)(unsafe.Add(a, uint32(c)+36)) = uint8(O)
	aC = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+47)) = uint8(aC)
	Fn11411(m, c+36, c+47)
	a = m.M
	aG = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(r)+24)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(r)+16)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(r))) = aJ
	m.G0 = c + P
y:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	t = b + 120
	aK = *(*int64)(unsafe.Add(a, uint32(t)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(t)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(t)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(t)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aN
	goto b
d:
	ak = *(*int32)(unsafe.Add(a, uint32(j+4)))
	if ak != 20225472 {
		goto z
	}
	x = *(*int32)(unsafe.Add(a, uint32(j+12)))
	if x != -1 {
		G = x
		goto l
	}
z:
	y = Fn2165(m, j)
	a = m.M
	if y != -1 {
		G = y
		goto l
	}
	f = Fn4125(m)
	a = m.M
	al = *(*int32)(unsafe.Add(a, uint32(f+4)))
	z = *(*int32)(unsafe.Add(a, _consts[12]))
	if al == z {
		goto A
	}
	Fn4105(m, f)
	a = m.M
e:
	*(*int32)(unsafe.Add(a, uint32(u))) = 0
	o = -1
	goto g
l:
	ap = Fn1781(m, l1, j, G, e+12)
	a = m.M
	if ap != -3 {
		goto B
	}
	l = 0
	n = -1
f:
	*(*int32)(unsafe.Add(a, uint32(u))) = l
	o = n
	goto g
A:
	A = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if A != 20193232 {
		goto C
	}
	C = 17036955
	D = z
D:
	*(*int32)(unsafe.Add(a, uint32(e))) = j
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = f
	ao = Fn4103(m, D, C, e)
	a = m.M
	E = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < E {
		goto e
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = F
	if F != 0 {
		goto e
	}
	Fn2144(m, f)
	a = m.M
	goto e
C:
	am = Fn2627(m, A, 20193232)
	a = m.M
	if am != 0 {
		goto E
	}
	B = 17036996
F:
	an = *(*int32)(unsafe.Add(a, _consts[12]))
	C = B
	D = an
	goto D
E:
	B = 17036955
	goto F
B:
	k = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if k == 0 {
		H = 0
		l = H
		n = H
		goto f
	}
	I = 1
	J = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < J {
		l = k
		n = I
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = J + 1
	l = k
	n = I
	goto f
v:
	i = b + 120
	s = Fn12722(m, 8)
	a = m.M
	if s != 0 {
		goto G
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
x:
	Fn11406(m, h+4)
	a = m.M
	goto k
G:
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(s))) = 19765396
	Q = 0
	*(*uint8)(unsafe.Add(a, uint32(i)+28)) = uint8(Q)
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = s
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(Q)
	goto y
r:
	w = R + -1
	goto s
t:
	aS = *(*int64)(unsafe.Add(a, uint32(b)+68))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+60))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = aT
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	switch w {
	case 0:
		goto a
	case 1:
		goto H
	default:
	}
	W = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < W {
		goto a
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = X
	if X != 0 {
		goto a
	}
	goto j
u:
	U = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < U {
		goto c
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = V
	if V == 0 {
		goto i
	}
	goto c
H:
	Y = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < Y {
		goto a
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = Z
	if Z == 0 {
		goto j
	}
	goto a
	goto a
}
func Fn10191(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var Q, b, v, w, R, f, S, g, h, l, x, y, z, T, i, n int32
	var A, o, j, U, d, p, B, V, C, q, W, X, Y, Z, aa, ab int32
	var r, D, ac, ad, k, ae, e, s, af, c, E, F, ag, G, ah, ai int32
	var aj, H, I int32
	var ak, t, al, u, J, am, an, ao, ap, K, L, N, O, P int64
	Q = m.G0
	b = Q - 96
	m.G0 = b
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	if v < 0 {
		goto e
	}
	w = 2
f:
	switch w {
	default:
	case 1:
		goto g
	case 2:
		goto h
	case 3:
		goto i
	}
	x = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(l0))) = x
	ak = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = ak
a:
	m.G0 = b + 96
	return
j:
	e = *(*int32)(unsafe.Add(a, uint32(b)+40))
	s = *(*int32)(unsafe.Add(a, uint32(b)+36))
	af = *(*int32)(unsafe.Add(a, uint32(b)+32))
	c = Fn12723(m, 72)
	a = m.M
	if c == 0 {
		goto k
	}
	E = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < E {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = E + 1
l:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = k
	F = -1
	*(*int32)(unsafe.Add(a, uint32(c))) = F
	ap = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = ap
	ag = 0
	K = *(*int64)(unsafe.Add(a, _consts[150]))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = K
	L = *(*int64)(unsafe.Add(a, _consts[151]))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = L
	N = *(*int64)(unsafe.Add(a, _consts[152]))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = N
	O = *(*int64)(unsafe.Add(a, _consts[153]))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = O
	P = *(*int64)(unsafe.Add(a, _consts[154]))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = K
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = F
	if af == ag {
		goto b
	}
	if s == 0 {
		goto m
	}
	G = *(*int32)(unsafe.Add(a, uint32(e)))
	if G == 0 {
		goto n
	}
	m.T0[G].(func(*base.Module, int32))(m, s)
	a = m.M
n:
	ah = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if ah != 0 {
		Fn12726(m, s)
		a = m.M
	}
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	goto a
o:
	Fn8571(m, 4, g)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	k = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Fn8722(m, b+8, k)
	a = m.M
	ae = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if ae != 0 {
		goto j
	}
	an = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ao
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto a
g:
	t = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if t < 0 {
		goto p
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = t
	y = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = y
	*(*int32)(unsafe.Add(a, uint32(l0))) = y
	goto a
h:
	R = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+12)))
	f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if f != 0 {
		goto q
	}
	l = 4
c:
	*(*uint8)(unsafe.Add(a, uint32(l0)+20)) = uint8(R)
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = f
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto a
e:
	w = v ^ -2147483648
	goto f
q:
	S = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = f << 2
	h = Fn12723(m, g)
	a = m.M
	if h == 0 {
		goto o
	}
	if g == 0 {
		l = h
		goto c
	}
	base.MemoryCopy(m, h, S, g)
	l = h
	goto c
p:
	z = 0
	T = *(*int32)(unsafe.Add(a, _consts[148]))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = T
	al = *(*int64)(unsafe.Add(a, _consts[149]))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = al
	i = 1
	n = z
	A = 4
	o = z
	u = t
r:
	if i+-1 != o {
		r = A
		D = o
		goto d
	}
	j = b + 48
	U = m.G0
	d = U - 16
	m.G0 = d
	p = 4
	B = *(*int32)(unsafe.Add(a, uint32(j)))
	V = *(*int32)(unsafe.Add(a, uint32(j)+4))
	C = B << 1
	if uint32(p) < uint32(C) {
		goto s
	}
	q = p
t:
	Fn11199(m, d+p, B, V, q)
	a = m.M
	W = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if W != 1 {
		goto u
	}
	X = *(*int32)(unsafe.Add(a, uint32(d)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Fn8633(m, X, Y)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
v:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = ac
	am = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = am
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	ad = 2
	*(*uint8)(unsafe.Add(a, uint32(l0)+20)) = uint8(ad)
	goto a
d:
	*(*int32)(unsafe.Add(a, uint32(r+n))) = base.I32_wrap_i64(u)
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = i
	J = int64(uint64(u) >> 32)
	if J != 0 {
		i = i + 1
		n = n + 4
		A = r
		o = D
		u = J
		goto r
	}
	goto v
w:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+52))
	ab = *(*int32)(unsafe.Add(a, uint32(b)+48))
	r = aa
	D = ab
	goto d
s:
	q = C
	goto t
u:
	Z = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(j))) = q
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = Z
	m.G0 = d + 16
	goto w
k:
	Fn11121(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	ai = 0
	aj = *(*int32)(unsafe.Add(a, _consts[131]))
	if !(ai < aj) {
		Fn8601(m, e)
		a = m.M
		goto b
	}
	H = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < H {
		goto b
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = I
	if I != 0 {
		goto b
	}
	Fn2144(m, e)
	a = m.M
	goto b
}
func Fn10295(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var S, b, T, d, y, U, s, V, W, z, g, X, Y, Z, aa, e int32
	var A, B, ab, ac, ad, ae, h, C, af, D, c, ag, i, E, j, ah int32
	var ai, F, t, G, k, u, H, v, w, I, f, l, J, aj, x, n int32
	var K, ak, o, L, al, am, N, O, p, P, q, r, an, Q, R int32
	var ao, ap, aq, ar, as, at, au, av, aw, ax, ay, az, aA, aB, aC, aD int64
	var aE int64
	S = m.G0
	b = S - 160
	m.G0 = b
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+28)))
	if T != 0 {
		goto j
	}
	d = *(*int32)(unsafe.Add(a, uint32(l3)))
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < y {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = y + 1
k:
	U = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	s = Fn862(m, U, d)
	a = m.M
	if s != 0 {
		goto d
	}
	V = 0
	W = *(*int32)(unsafe.Add(a, _consts[0]))
	z = W + 88
	g = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(z))) = V
	if g == 0 {
		goto l
	}
	X = *(*int32)(unsafe.Add(a, uint32(g)+4))
	Y = *(*int32)(unsafe.Add(a, _consts[134]))
	if Y == 2 {
		goto m
	}
	Z = 0
	aa = m.G0
	e = aa - 16
	m.G0 = e
	A = *(*int32)(unsafe.Add(a, _consts[131]))
	*(*int32)(unsafe.Add(a, _consts[131])) = Z
	B = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = B
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = A
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = b + 159
	ab = *(*int32)(unsafe.Add(a, _consts[134]))
	if ab != 2 {
		goto n
	}
	Fn4273(m, B)
	a = m.M
	ac = 0
	*(*int32)(unsafe.Add(a, _consts[131])) = A
	ad = int32(*(*uint8)(unsafe.Add(a, _consts[133])))
	if ad == ac {
		goto e
	}
	Fn8563(m)
	a = m.M
e:
	m.G0 = e + 16
m:
	ae = *(*int32)(unsafe.Add(a, _consts[135]))
	if X == ae {
		goto o
	}
	h = b + 120
	C = 0
	af = m.G0
	D = 48
	c = af - D
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = g
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(C)
	*(*uint8)(unsafe.Add(a, uint32(c)+36)) = uint8(C)
	ag = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+47)) = uint8(ag)
	Fn11411(m, c+36, c+47)
	a = m.M
	ao = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(h))) = ar
	m.G0 = c + D
d:
	N = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < N {
		goto f
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = O
	if O != 0 {
		goto f
	}
	Fn2144(m, d)
	a = m.M
f:
	if s != 0 {
		goto p
	}
	p = b + 120
	as = *(*int64)(unsafe.Add(a, uint32(p)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = as
	at = *(*int64)(unsafe.Add(a, uint32(p)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = at
	au = *(*int64)(unsafe.Add(a, uint32(p)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = au
	av = *(*int64)(unsafe.Add(a, uint32(p)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = av
	P = d
q:
	aw = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = az
	Fn10417(m, b+72, b+40, P)
	a = m.M
	aA = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aA
	q = b + 80
	aB = *(*int64)(unsafe.Add(a, uint32(q)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(q)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(q)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(q)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = aE
a:
	m.G0 = b + 160
	return
g:
	r = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = r
	an = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	Fn10267(m, l0, an+8, b+40, l4)
	a = m.M
	Q = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < Q {
		goto a
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = R
	if R != 0 {
		goto a
	}
	Fn2144(m, r)
	a = m.M
	goto a
p:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = s
	goto g
b:
	n = *(*int32)(unsafe.Add(a, uint32(l4)+28))
	if n == 0 {
		goto h
	}
	K = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < K {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = K + 1
h:
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+13)))
	o = *(*int32)(unsafe.Add(a, uint32(l3)))
	L = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < L {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = L + 1
r:
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(ak)
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = o
	al = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	Fn10416(m, b, al, b+40)
	a = m.M
	am = *(*int32)(unsafe.Add(a, uint32(b)))
	if am == 0 {
		goto g
	}
	P = o
	goto q
o:
	Fn8570(m, g)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
s:
	*(*int32)(unsafe.Add(a, uint32(w))) = I + 1
	aj = *(*int32)(unsafe.Add(a, uint32(v)))
	x = aj
	goto b
t:
	Fn8594(m, 19765812, 145, 19581392)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	f = b + 120
	l = Fn12722(m, 8)
	a = m.M
	if l != 0 {
		goto u
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	i = *(*int32)(unsafe.Add(a, uint32(l4)+24))
	if i == 0 {
		goto v
	}
	E = *(*int32)(unsafe.Add(a, uint32(i)))
	if E < 1073741824 {
		t = i
		G = E
		goto i
	}
	k = i
c:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	H = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < H {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = H + 1
w:
	v = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if v != 0 {
		goto x
	}
	x = 0
	goto b
n:
	Fn11406(m, e+4)
	a = m.M
	goto e
i:
	*(*int32)(unsafe.Add(a, uint32(t))) = G + 1
	k = t
	goto c
v:
	j = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if j == 0 {
		k = 0
		goto c
	}
	ah = 0
	ai = *(*int32)(unsafe.Add(a, _consts[131]))
	if ai <= ah {
		goto t
	}
	F = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < F {
		k = j
		goto c
	}
	t = j
	G = F
	goto i
x:
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	I = *(*int32)(unsafe.Add(a, uint32(w)))
	if I < 1073741824 {
		goto s
	}
	x = w
	goto b
u:
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(l))) = 19765396
	J = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+28)) = uint8(J)
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = l
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(J)
	goto d
}
func Fn10536(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var aF, b, i, aG, aH, c, aI, aJ, aK, aL, aM, aN, C, X, Y, aO int32
	var D, Z, aa, E, h, g, o, ab, aP, ac, ad, aQ, aR, ae, s, aS int32
	var aT, aU, aV, p, af, ag, aW, aX, aY, aZ, t, ah, a0, ai, f, a1 int32
	var q, u, aj, v, a2, F, a3, ak, a4, al, G, d, am, an, a5, a6 int32
	var w, a7, x, y, H, ao, k, ap, a8, I, J, K, L, aq, N, ar int32
	var as, a9, ba, bb, bc, bd, l, at, be, au, r, O, j, P, Q, e int32
	var av, aw, bf, bg, z, bh, A, B, R, ax, n, ay, bi, S, T, U int32
	var V, az, W, aA, aB, aC, aD, aE int32
	var bj, bk, bl, bm, bn, bo, bp, bq, br, bs, bt, bu, bv, bw, bx, by int64
	var bz, bA, bB, bC, bD, bE, bF, bG, bH, bI, bJ, bK int64
	var bL, bM float64
	_ = aO
	aF = m.G0
	b = aF - 144
	m.G0 = b
	i = b + 8
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+17)))
	aH = m.G0
	c = aH - 128
	m.G0 = c
	aI = *(*int32)(unsafe.Add(a, uint32(l2)))
	if aI != -2147483643 {
		goto s
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	aK = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	Fn9642(m, c, aG, aJ, aK)
	a = m.M
	aL = *(*int32)(unsafe.Add(a, uint32(c)))
	if aL != -1 {
		goto t
	}
	aM = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = aM
	bj = *(*int64)(unsafe.Add(a, uint32(c)+4))
	*(*int64)(unsafe.Add(a, uint32(i)+4)) = bj
	aN = 1
	*(*uint8)(unsafe.Add(a, uint32(i)+16)) = uint8(aN)
	*(*int32)(unsafe.Add(a, uint32(i))) = -1
f:
	m.G0 = c + 128
	E = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	h = *(*int32)(unsafe.Add(a, uint32(b)+20))
	g = *(*int32)(unsafe.Add(a, uint32(b)+16))
	o = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ab = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if ab == -1 {
		goto u
	}
	bu = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+33))
	*(*int64)(unsafe.Add(a, uint32(l0)+25)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+25))
	*(*int64)(unsafe.Add(a, uint32(l0)+17)) = bw
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = o
	*(*uint8)(unsafe.Add(a, uint32(l0)+16)) = uint8(E)
	*(*int32)(unsafe.Add(a, uint32(l0))) = ab
c:
	m.G0 = b + 144
	return
v:
	Fn8571(m, 8, 72)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
w:
	Fn8571(m, 8, 72)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
t:
	D = Fn12722(m, 72)
	a = m.M
	if D == 0 {
		goto v
	}
	Z = c + 112
	Fn10559(m, Z, l2)
	a = m.M
	aa = c + 40
	Fn10560(m, aa, Z)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = -1
	bp = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+80)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+88)) = bt
	base.MemoryCopy(m, D, aa, int32(72))
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = D
	*(*int64)(unsafe.Add(a, uint32(i))) = 4294967296
	goto f
s:
	C = Fn12722(m, 72)
	a = m.M
	if C == 0 {
		goto w
	}
	X = c + 112
	Fn10559(m, X, l2)
	a = m.M
	Y = c + 40
	Fn10560(m, Y, X)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = -1
	aO = 0
	bk = *(*int64)(unsafe.Add(a, _consts[155]))
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = bk
	bl = *(*int64)(unsafe.Add(a, _consts[156]))
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = bl
	bm = *(*int64)(unsafe.Add(a, _consts[157]))
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = bm
	bn = *(*int64)(unsafe.Add(a, _consts[158]))
	*(*int64)(unsafe.Add(a, uint32(c)+80)) = bn
	bo = *(*int64)(unsafe.Add(a, _consts[159]))
	*(*int64)(unsafe.Add(a, uint32(c)+88)) = bo
	base.MemoryCopy(m, C, Y, int32(72))
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = C
	*(*int64)(unsafe.Add(a, uint32(i))) = 4294967296
	goto f
u:
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+38)))
	switch aP {
	default:
	case 1:
		goto x
	case 2:
		ac = E
		goto g
	}
h:
	if o != -2 {
		F = h
		goto i
	}
	ad = Fn501(m, g)
	a = m.M
	if -1 < ad {
		F = ad
		goto i
	}
	aQ = 0
	aR = *(*int32)(unsafe.Add(a, _consts[0]))
	ae = aR + 88
	s = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = aQ
	if s == 0 {
		goto y
	}
	aS = *(*int32)(unsafe.Add(a, uint32(s)+4))
	aT = *(*int32)(unsafe.Add(a, _consts[134]))
	if aT == 2 {
		goto z
	}
	aU = 0
	aV = m.G0
	p = aV - 16
	m.G0 = p
	af = *(*int32)(unsafe.Add(a, _consts[131]))
	*(*int32)(unsafe.Add(a, _consts[131])) = aU
	ag = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = ag
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = af
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = b + 143
	aW = *(*int32)(unsafe.Add(a, _consts[134]))
	if aW != 2 {
		goto A
	}
	Fn4273(m, ag)
	a = m.M
	aX = 0
	*(*int32)(unsafe.Add(a, _consts[131])) = af
	aY = int32(*(*uint8)(unsafe.Add(a, _consts[133])))
	if aY == aX {
		goto j
	}
	Fn8563(m)
	a = m.M
j:
	m.G0 = p + 16
z:
	aZ = *(*int32)(unsafe.Add(a, _consts[135]))
	if aS == aZ {
		goto B
	}
	t = b + 88
	ah = 0
	a0 = m.G0
	ai = 48
	f = a0 - ai
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = s
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+8)) = uint8(ah)
	*(*uint8)(unsafe.Add(a, uint32(f)+36)) = uint8(ah)
	a1 = 1
	*(*uint8)(unsafe.Add(a, uint32(f)+47)) = uint8(a1)
	Fn11411(m, f+36, f+47)
	a = m.M
	bx = *(*int64)(unsafe.Add(a, uint32(f)+32))
	*(*int64)(unsafe.Add(a, uint32(t)+24)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(f)+24))
	*(*int64)(unsafe.Add(a, uint32(t)+16)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(f)+16))
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(t))) = bA
	m.G0 = f + ai
C:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	v = b + 88
	bB = *(*int64)(unsafe.Add(a, uint32(v)))
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(v)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(v)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(v)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = bI
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = a2
D:
	aD = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aD {
		goto c
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aE
	if aE != 0 {
		goto c
	}
	Fn2144(m, g)
	a = m.M
	goto c
g:
	*(*uint8)(unsafe.Add(a, uint32(l3)+38)) = uint8(ac)
	goto h
x:
	if E&255 != 0 {
		goto h
	}
	ac = 0
	goto g
k:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aC
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	if o == -2 {
		goto D
	}
	if o < 1 {
		goto c
	}
	Fn12726(m, g)
	a = m.M
	goto c
E:
	Fn11121(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
F:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
G:
	Fn11121(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
B:
	Fn8570(m, s)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	a3 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if a3 != 1 {
		goto H
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if uint32(F) < uint32(ak) {
		goto I
	}
H:
	a4 = *(*int32)(unsafe.Add(a, uint32(l1)))
	if a4 == 0 {
		goto J
	}
	al = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if uint32(al) < uint32(F) {
		goto K
	}
J:
	if o != -2 {
		goto L
	}
	P = g
l:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = P
	goto c
y:
	q = b + 88
	u = Fn12722(m, 8)
	a = m.M
	if u != 0 {
		goto M
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
A:
	Fn11406(m, p+4)
	a = m.M
	goto j
M:
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(u))) = 19765396
	aj = 0
	*(*uint8)(unsafe.Add(a, uint32(q)+28)) = uint8(aj)
	*(*int32)(unsafe.Add(a, uint32(q)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(q)+20)) = u
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(q))) = uint8(aj)
	goto C
K:
	Q = Fn12723(m, 72)
	a = m.M
	if Q == 0 {
		goto E
	}
	e = b + 120
	av = *(*int32)(unsafe.Add(a, uint32(l2)))
	if av < 0 {
		goto N
	}
	aw = 3
O:
	switch aw {
	default:
	case 1:
		goto P
	case 2:
		goto Q
	case 3:
		goto R
	case 4:
		goto S
	case 5:
		goto T
	case 6:
		goto U
	case 7:
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = -2147483648
a:
	aB = b + 8
	Fn10560(m, aB, b+120)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = -1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 2147483704
	base.MemoryCopy(m, Q, aB, int32(72))
	aC = Q
	goto k
L:
	if -1 < h {
		goto W
	}
	a9 = 0
	ba = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4116(m, ba, 16907759)
	a = m.M
	j = a9
d:
	if j == 0 {
		goto F
	}
	if o < 1 {
		P = j
		goto l
	}
	Fn12726(m, g)
	a = m.M
	P = j
	goto l
I:
	G = Fn12723(m, 72)
	a = m.M
	if G == 0 {
		goto G
	}
	d = b + 120
	am = *(*int32)(unsafe.Add(a, uint32(l2)))
	if am < 0 {
		goto X
	}
	an = 3
Y:
	switch an {
	default:
	case 1:
		goto Z
	case 2:
		goto aa
	case 3:
		goto ab
	case 4:
		goto ac
	case 5:
		goto ad
	case 6:
		goto ae
	case 7:
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = -2147483648
b:
	as = b + 8
	Fn10560(m, as, b+120)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = -1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 2147483703
	base.MemoryCopy(m, G, as, int32(72))
	aC = G
	goto k
ag:
	*(*int32)(unsafe.Add(a, uint32(d))) = -2147483642
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = L
	goto b
m:
	base.Wasm_trap_unreachable()
	for {
	}
ah:
	Fn8633(m, 1, k)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ai:
	Fn8633(m, 4, x)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
af:
	N = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(N))) = ar + 1
	if ar < 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = -2147483641
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = N
	goto b
ae:
	L = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(L))) = aq + 1
	if 0 <= aq {
		goto ag
	}
	goto m
ad:
	ao = -1
	k = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	ap = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	a8 = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if a8 != ao {
		goto aj
	}
	J = ap
	K = ao
n:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = J
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = K
	*(*int32)(unsafe.Add(a, uint32(d))) = -2147483643
	goto b
ac:
	*(*int32)(unsafe.Add(a, uint32(d))) = -2147483644
	bL = *(*float64)(unsafe.Add(a, uint32(l2)+8))
	*(*float64)(unsafe.Add(a, uint32(d)+8)) = bL
	goto b
ab:
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+12)))
	w = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if w != 0 {
		goto ak
	}
	H = 4
o:
	*(*uint8)(unsafe.Add(a, uint32(d)+12)) = uint8(a6)
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = H
	*(*int32)(unsafe.Add(a, uint32(d))) = w
	goto b
aa:
	*(*int32)(unsafe.Add(a, uint32(d))) = -2147483646
	bJ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = bJ
	goto b
Z:
	*(*int32)(unsafe.Add(a, uint32(d))) = -2147483647
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+4)))
	*(*uint8)(unsafe.Add(a, uint32(d)+4)) = uint8(a5)
	goto b
X:
	an = am ^ -2147483648
	goto Y
ak:
	a7 = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	x = w << 2
	y = Fn12722(m, x)
	a = m.M
	if y == 0 {
		goto ai
	}
	if x == 0 {
		H = y
		goto o
	}
	base.MemoryCopy(m, y, a7, x)
	H = y
	goto o
aj:
	if k == 0 {
		J = 1
		K = 0
		goto n
	}
	I = Fn12722(m, k)
	a = m.M
	if I == 0 {
		goto ah
	}
	if k == 0 {
		goto al
	}
	base.MemoryCopy(m, I, ap, k)
al:
	J = I
	K = k
	goto n
W:
	if g == 0 {
		goto am
	}
	if h == 1 {
		bb = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
		j = bb*24 + 20268852
		goto d
	}
am:
	if h == 0 {
		j = 20268832
		goto d
	}
	if !(uint32(h) < 2147483631) {
		bc = 0
		bd = *(*int32)(unsafe.Add(a, _consts[7]))
		Fn4116(m, bd, 16928966)
		a = m.M
		j = bc
		goto d
	}
	l = Fn2372(m, h+17)
	a = m.M
	if l == 0 {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(l+4))) = 20154224
	at = *(*int32)(unsafe.Add(a, _consts[8]))
	if 1073741823 < at {
		goto ao
	}
	*(*int32)(unsafe.Add(a, _consts[8])) = at + 1
ao:
	Fn2197(m, l)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(l+8))) = h
	be = 0
	*(*uint8)(unsafe.Add(a, uint32(l+h+16))) = uint8(be)
	r = l
ap:
	if g == 0 {
		O = r
		goto e
	}
	if h == 0 {
		O = r
		goto e
	}
	base.MemoryCopy(m, r+16, g, h)
	j = r
	goto d
e:
	j = O
	goto d
an:
	au = Fn4137(m)
	a = m.M
	if au != 0 {
		r = au
		goto ap
	}
	O = 0
	goto e
aq:
	*(*int32)(unsafe.Add(a, uint32(e))) = -2147483642
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = V
	goto a
p:
	base.Wasm_trap_unreachable()
	for {
	}
ar:
	Fn8633(m, 1, n)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
as:
	Fn8633(m, 4, A)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
V:
	W = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(W))) = aA + 1
	if aA < 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = -2147483641
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = W
	goto a
U:
	V = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	az = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(V))) = az + 1
	if 0 <= az {
		goto aq
	}
	goto p
T:
	ax = -1
	n = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	ay = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	bi = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if bi != ax {
		goto at
	}
	T = ay
	U = ax
q:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = T
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = U
	*(*int32)(unsafe.Add(a, uint32(e))) = -2147483643
	goto a
S:
	*(*int32)(unsafe.Add(a, uint32(e))) = -2147483644
	bM = *(*float64)(unsafe.Add(a, uint32(l2)+8))
	*(*float64)(unsafe.Add(a, uint32(e)+8)) = bM
	goto a
R:
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+12)))
	z = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if z != 0 {
		goto au
	}
	R = 4
r:
	*(*uint8)(unsafe.Add(a, uint32(e)+12)) = uint8(bg)
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = R
	*(*int32)(unsafe.Add(a, uint32(e))) = z
	goto a
Q:
	*(*int32)(unsafe.Add(a, uint32(e))) = -2147483646
	bK = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = bK
	goto a
P:
	*(*int32)(unsafe.Add(a, uint32(e))) = -2147483647
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+4)))
	*(*uint8)(unsafe.Add(a, uint32(e)+4)) = uint8(bf)
	goto a
N:
	aw = av ^ -2147483648
	goto O
au:
	bh = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	A = z << 2
	B = Fn12722(m, A)
	a = m.M
	if B == 0 {
		goto as
	}
	if A == 0 {
		R = B
		goto r
	}
	base.MemoryCopy(m, B, bh, A)
	R = B
	goto r
at:
	if n == 0 {
		T = 1
		U = 0
		goto q
	}
	S = Fn12722(m, n)
	a = m.M
	if S == 0 {
		goto ar
	}
	if n == 0 {
		goto av
	}
	base.MemoryCopy(m, S, ay, n)
av:
	T = S
	U = n
	goto q
}
func Fn10681(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var R, b, S, h, y, T, U, z, V, W, X, d, Y, s, Z, aa int32
	var A, i, ab, ac, ad, ae, e, B, C, af, ag, ah, ai, j, D, aj int32
	var E, c, ak, k, al, am, F, t, G, l, u, H, v, w, I, f int32
	var n, J, an, x, o, K, ao, ap, aq, L, ar, as, at, g, au, av int32
	var N, O, p, q, r, aw, P, Q int32
	var ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM int64
	var aN int64
	R = m.G0
	b = R - 160
	m.G0 = b
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+28)))
	if S != 1 {
		goto l
	}
	h = *(*int32)(unsafe.Add(a, uint32(l5)+24))
	if h == 0 {
		goto m
	}
	y = *(*int32)(unsafe.Add(a, uint32(h)))
	if y < 1073741824 {
		t = h
		G = y
		goto f
	}
	l = h
a:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	H = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < H {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = H + 1
n:
	v = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	if v != 0 {
		goto o
	}
	x = 0
g:
	o = *(*int32)(unsafe.Add(a, uint32(l5)+28))
	if o == 0 {
		goto h
	}
	K = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < K {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = K + 1
h:
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(l5)+13)))
	if -1 < l4 {
		goto p
	}
	ap = 0
	aq = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4116(m, aq, 16907809)
	a = m.M
	g = ap
b:
	if g == 0 {
		goto q
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(ao)
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = g
	au = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	Fn10416(m, b, au, b+40)
	a = m.M
	av = *(*int32)(unsafe.Add(a, uint32(b)))
	if av == 0 {
		goto i
	}
r:
	aF = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aI
	Fn10727(m, b+72, b+40, l3, l4)
	a = m.M
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aJ
	q = b + 80
	aK = *(*int64)(unsafe.Add(a, uint32(q)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(q)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(q)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(q)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = aN
c:
	m.G0 = b + 160
	return
i:
	r = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = r
	aw = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	Fn10267(m, l0, aw+8, b+40, l5)
	a = m.M
	P = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < P {
		goto c
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = Q
	if Q != 0 {
		goto c
	}
	Fn2144(m, r)
	a = m.M
	goto c
s:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = s
	goto i
d:
	N = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < N {
		goto j
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = O
	if O != 0 {
		goto j
	}
	Fn2144(m, d)
	a = m.M
j:
	if s != 0 {
		goto s
	}
	p = b + 120
	aB = *(*int64)(unsafe.Add(a, uint32(p)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(p)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(p)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(p)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aE
	goto r
t:
	Fn8570(m, i)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
u:
	*(*int32)(unsafe.Add(a, uint32(w))) = I + 1
	an = *(*int32)(unsafe.Add(a, uint32(v)))
	x = an
	goto g
v:
	Fn8594(m, 19765812, 145, 19581392)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
w:
	f = b + 120
	n = Fn12722(m, 8)
	a = m.M
	if n != 0 {
		goto x
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
y:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	*(*int32)(unsafe.Add(a, uint32(t))) = G + 1
	l = t
	goto a
m:
	k = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if k != 0 {
		goto z
	}
	l = 0
	goto a
l:
	if -1 < l4 {
		goto A
	}
	T = 0
	U = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4116(m, U, 16907809)
	a = m.M
	d = T
e:
	if d == 0 {
		goto y
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	s = Fn862(m, Y, d)
	a = m.M
	if s != 0 {
		goto d
	}
	Z = 0
	aa = *(*int32)(unsafe.Add(a, _consts[0]))
	A = aa + 88
	i = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(A))) = Z
	if i == 0 {
		goto w
	}
	ab = *(*int32)(unsafe.Add(a, uint32(i)+4))
	ac = *(*int32)(unsafe.Add(a, _consts[134]))
	if ac == 2 {
		goto B
	}
	ad = 0
	ae = m.G0
	e = ae - 16
	m.G0 = e
	B = *(*int32)(unsafe.Add(a, _consts[131]))
	*(*int32)(unsafe.Add(a, _consts[131])) = ad
	C = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = C
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = B
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = b + 159
	af = *(*int32)(unsafe.Add(a, _consts[134]))
	if af != 2 {
		goto C
	}
	Fn4273(m, C)
	a = m.M
	ag = 0
	*(*int32)(unsafe.Add(a, _consts[131])) = B
	ah = int32(*(*uint8)(unsafe.Add(a, _consts[133])))
	if ah == ag {
		goto k
	}
	Fn8563(m)
	a = m.M
k:
	m.G0 = e + 16
B:
	ai = *(*int32)(unsafe.Add(a, _consts[135]))
	if ab == ai {
		goto t
	}
	j = b + 120
	D = 0
	aj = m.G0
	E = 48
	c = aj - E
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = i
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(D)
	*(*uint8)(unsafe.Add(a, uint32(c)+36)) = uint8(D)
	ak = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+47)) = uint8(ak)
	Fn11411(m, c+36, c+47)
	a = m.M
	ax = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(j))) = aA
	m.G0 = c + E
	goto d
A:
	if l3 != 0 {
		z = 0
		V = Fn3050(m, l3, l4, 1, z, z)
		a = m.M
		d = V
		goto e
	}
	if l4 == 0 {
		d = 20275416
		goto e
	}
	W = 0
	X = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4116(m, X, 16907861)
	a = m.M
	d = W
	goto e
C:
	Fn11406(m, e+4)
	a = m.M
	goto k
z:
	al = 0
	am = *(*int32)(unsafe.Add(a, _consts[131]))
	if am <= al {
		goto v
	}
	F = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < F {
		l = k
		goto a
	}
	t = k
	G = F
	goto f
o:
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	I = *(*int32)(unsafe.Add(a, uint32(w)))
	if I < 1073741824 {
		goto u
	}
	x = w
	goto g
x:
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(n))) = 19765396
	J = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+28)) = uint8(J)
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(J)
	goto d
q:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	if l3 != 0 {
		L = 0
		ar = Fn3050(m, l3, l4, 1, L, L)
		a = m.M
		g = ar
		goto b
	}
	if l4 == 0 {
		g = 20275416
		goto b
	}
	as = 0
	at = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4116(m, at, 16907861)
	a = m.M
	g = as
	goto b
}
func Fn10860(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var P, b, Q, R, w, S, q, T, U, x, f, V, W, X, Y, d int32
	var y, z, Z, aa, ab, ac, g, A, ad, B, c, ae, h, C, i, af int32
	var ag, D, r, E, j, s, F, t, u, G, e, k, H, ah, v, l int32
	var I, ai, J, aj, ak, K, L, n, o, p, N, O int32
	var al, am, an, ao, ap, aq, ar, as, at, au, av, aw, ax, ay, az, aA int64
	var aB int64
	P = m.G0
	b = P - 160
	m.G0 = b
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+28)))
	if R != 0 {
		goto j
	}
	w = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < w {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = w + 1
k:
	S = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	q = Fn862(m, S, l2)
	a = m.M
	if q != 0 {
		goto d
	}
	T = 0
	U = *(*int32)(unsafe.Add(a, _consts[0]))
	x = U + 88
	f = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(x))) = T
	if f == 0 {
		goto l
	}
	V = *(*int32)(unsafe.Add(a, uint32(f)+4))
	W = *(*int32)(unsafe.Add(a, _consts[134]))
	if W == 2 {
		goto m
	}
	X = 0
	Y = m.G0
	d = Y - 16
	m.G0 = d
	y = *(*int32)(unsafe.Add(a, _consts[131]))
	*(*int32)(unsafe.Add(a, _consts[131])) = X
	z = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = z
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = y
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = b + 159
	Z = *(*int32)(unsafe.Add(a, _consts[134]))
	if Z != 2 {
		goto n
	}
	Fn4273(m, z)
	a = m.M
	aa = 0
	*(*int32)(unsafe.Add(a, _consts[131])) = y
	ab = int32(*(*uint8)(unsafe.Add(a, _consts[133])))
	if ab == aa {
		goto e
	}
	Fn8563(m)
	a = m.M
e:
	m.G0 = d + 16
m:
	ac = *(*int32)(unsafe.Add(a, _consts[135]))
	if V == ac {
		goto o
	}
	g = b + 120
	A = 0
	ad = m.G0
	B = 48
	c = ad - B
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(A)
	*(*uint8)(unsafe.Add(a, uint32(c)+36)) = uint8(A)
	ae = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+47)) = uint8(ae)
	Fn11411(m, c+36, c+47)
	a = m.M
	al = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = al
	am = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = am
	an = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(g))) = ao
	m.G0 = c + B
d:
	K = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < K {
		goto f
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(l2))) = L
	if L != 0 {
		goto f
	}
	Fn2144(m, l2)
	a = m.M
f:
	if q != 0 {
		goto p
	}
	n = b + 120
	ap = *(*int64)(unsafe.Add(a, uint32(n)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(n)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(n)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(n)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = as
q:
	at = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aw
	Fn10417(m, b+72, b+40, l2)
	a = m.M
	ax = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ax
	o = b + 80
	ay = *(*int64)(unsafe.Add(a, uint32(o)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(o)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(o)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(o)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = aB
a:
	m.G0 = b + 160
	return
g:
	p = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = p
	Fn10267(m, l0, Q+8, b+40, l3)
	a = m.M
	N = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < N {
		goto a
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = O
	if O != 0 {
		goto a
	}
	Fn2144(m, p)
	a = m.M
	goto a
p:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q
	goto g
b:
	l = *(*int32)(unsafe.Add(a, uint32(l3)+28))
	if l == 0 {
		goto h
	}
	I = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < I {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = I + 1
h:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+13)))
	J = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < J {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = J + 1
r:
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(ai)
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = l2
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	Fn10416(m, b, aj, b+40)
	a = m.M
	ak = *(*int32)(unsafe.Add(a, uint32(b)))
	if ak == 0 {
		goto g
	}
	goto q
o:
	Fn8570(m, f)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
s:
	*(*int32)(unsafe.Add(a, uint32(u))) = G + 1
	ah = *(*int32)(unsafe.Add(a, uint32(t)))
	v = ah
	goto b
t:
	Fn8594(m, 19765812, 145, 19581392)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	e = b + 120
	k = Fn12722(m, 8)
	a = m.M
	if k != 0 {
		goto u
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	h = *(*int32)(unsafe.Add(a, uint32(l3)+24))
	if h == 0 {
		goto v
	}
	C = *(*int32)(unsafe.Add(a, uint32(h)))
	if C < 1073741824 {
		r = h
		E = C
		goto i
	}
	j = h
c:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	F = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < F {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = F + 1
w:
	t = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if t != 0 {
		goto x
	}
	v = 0
	goto b
n:
	Fn11406(m, d+4)
	a = m.M
	goto e
i:
	*(*int32)(unsafe.Add(a, uint32(r))) = E + 1
	j = r
	goto c
v:
	i = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if i == 0 {
		j = 0
		goto c
	}
	af = 0
	ag = *(*int32)(unsafe.Add(a, _consts[131]))
	if ag <= af {
		goto t
	}
	D = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < D {
		j = i
		goto c
	}
	r = i
	E = D
	goto i
x:
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	G = *(*int32)(unsafe.Add(a, uint32(u)))
	if G < 1073741824 {
		goto s
	}
	v = u
	goto b
u:
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(k))) = 19765396
	H = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+28)) = uint8(H)
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = k
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(H)
	goto d
}
func Fn10962(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var al, am, b, x, an, ao, ap, aq, p, y, H, ar, I, J, K, L int32
	var N, O, as, z, A, P, Q, R, at, au, j, S, e, B, q, C int32
	var D, r, av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, h int32
	var aI, s, o, k, t, u, aJ, i, f, aK, d, E, aL, T, U, V int32
	var W, aM, aN, aO, X, aP, aQ, c, l, Y, aR, aS, Z, aT, aU, aV int32
	var aW, aa, ab, ac, ad, ae, af, aX, aY, aZ, ag, F, v, a0, a1, ah int32
	var w, ai, aj, a2, n, a3, a4, ak, a5, a6, a7, G, a8, g, a9 int32
	var ba, bb, bc, bd, be, bf, bg, bh, bi, bj, bk, bl, bm, bn int64
	_, _ = ar, a5
	al = 0
	am = m.G0
	b = am - 144
	m.G0 = b
	x = *(*int32)(unsafe.Add(a, _consts[131]))
	if x <= -1 {
		goto j
	}
	an = 0
	*(*int32)(unsafe.Add(a, _consts[131])) = x + 1
	ao = int32(*(*uint8)(unsafe.Add(a, _consts[133])))
	if ao == an {
		goto k
	}
	ap = 0
	aq = m.G0
	p = aq - 16
	m.G0 = p
	y = int32(*(*uint8)(unsafe.Add(a, _consts[133])))
	if y == 1 {
		goto l
	}
	H = y
m:
	*(*uint8)(unsafe.Add(a, _consts[133])) = uint8(H)
	if y != 1 {
		goto c
	}
	ar = 0
	I = int32(*(*uint8)(unsafe.Add(a, _consts[142])))
	J = 1
	*(*uint8)(unsafe.Add(a, _consts[142])) = uint8(J)
	*(*uint8)(unsafe.Add(a, uint32(p)+15)) = uint8(I)
	if I == J {
		goto n
	}
	K = 0
	L = *(*int32)(unsafe.Add(a, _consts[143]))
	if L == K {
		goto o
	}
	N = 0
	O = *(*int32)(unsafe.Add(a, _consts[144]))
	as = *(*int32)(unsafe.Add(a, _consts[145]))
	*(*int64)(unsafe.Add(a, _consts[145])) = 17179869184
	*(*int32)(unsafe.Add(a, _consts[143])) = N
	*(*uint8)(unsafe.Add(a, _consts[142])) = uint8(N)
	z = K
p:
	A = *(*int32)(unsafe.Add(a, uint32(O+z)))
	P = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < P {
		goto e
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = Q
	if Q != 0 {
		goto e
	}
	Fn2144(m, A)
	a = m.M
e:
	R = z + 4
	if L<<2 != R {
		z = R
		goto p
	}
	if as == 0 {
		goto c
	}
	Fn12725(m, O)
	a = m.M
c:
	m.G0 = p + 16
k:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
	Fn8626(m, b+8, 19594888, l1, l2, l3, b+4, 1)
	a = m.M
	au = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if au != 0 {
		goto q
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if j == 0 {
		goto r
	}
	S = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < S {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = S + 1
s:
	e = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	if e != 0 {
		goto t
	}
	C = l3
	D = 1
f:
	r = 3
	av = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+96)))
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	az = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+36)))
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aG = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+38)))
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+92)))
	if aH == r {
		goto u
	}
	o = 0
	k = C
	t = al
d:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ay
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aA
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aC
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aD
	*(*uint16)(unsafe.Add(a, uint32(b)+38)) = uint16(aG)
	*(*uint16)(unsafe.Add(a, uint32(b)+36)) = uint16(az)
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aE
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aw
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aF
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ax
	u = l0 + 60
	ba = *(*int64)(unsafe.Add(a, uint32(u)))
	*(*int64)(unsafe.Add(a, uint32(b)+60)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(u)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+68)) = bb
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(u)+16)))
	*(*uint8)(unsafe.Add(a, uint32(b)+76)) = uint8(aJ)
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = k
	*(*uint8)(unsafe.Add(a, uint32(b)+96)) = uint8(av)
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = k
	*(*uint8)(unsafe.Add(a, uint32(b)+92)) = uint8(o)
	i = b + 104
	f = b + 8
	aK = m.G0
	d = aK - 48
	m.G0 = d
	E = int32(*(*uint8)(unsafe.Add(a, uint32(f)+84)))
	aL = *(*int32)(unsafe.Add(a, uint32(f)+80))
	T = *(*int32)(unsafe.Add(a, uint32(f)+76))
	U = *(*int32)(unsafe.Add(a, uint32(f)+72))
	V = *(*int32)(unsafe.Add(a, uint32(f)+20))
	W = *(*int32)(unsafe.Add(a, uint32(f)+16))
	aM = int32(*(*uint8)(unsafe.Add(a, _consts[160])))
	if aM == 3 {
		X = 20514352
		goto v
	}
	Fn8547(m, d+8)
	a = m.M
	aN = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if aN != 0 {
		goto w
	}
	aO = *(*int32)(unsafe.Add(a, uint32(d)+12))
	X = aO
v:
	aP = *(*int32)(unsafe.Add(a, uint32(X)))
	Fn8599(m, d+8, 20217688, aP)
	a = m.M
	aQ = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if aQ != 1 {
		goto x
	}
	bc = *(*int64)(unsafe.Add(a, uint32(d)+40))
	*(*int64)(unsafe.Add(a, uint32(i)+32)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = bf
	*(*int32)(unsafe.Add(a, uint32(i))) = 1
	if W == 0 {
		goto y
	}
	Fn12725(m, V)
	a = m.M
y:
	if uint32(E) < 2 {
		goto a
	}
	switch E + -2 {
	default:
	case 1:
		goto z
	}
	Fn8594(m, 20103324, 121, 20103384)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
A:
	Fn8571(m, 1, h)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
B:
	Fn8571(m, 1, e)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
r:
	a8 = m.G0
	g = a8 - 32
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = 155
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = 19759420
	a9 = 1
	*(*uint16)(unsafe.Add(a, uint32(g)+28)) = uint16(a9)
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = 19759500
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = g + 12
	Fn11145(m, g+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	a7 = m.G0
	G = a7 - 16
	m.G0 = G
	if x != -1 {
		goto C
	}
	*(*int64)(unsafe.Add(a, uint32(G)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(int32(19764236))
	Fn8594(m, 16780778, G+8, 19764788)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	H = ap
	goto m
o:
	at = 0
	*(*uint8)(unsafe.Add(a, _consts[142])) = uint8(at)
	goto c
n:
	Fn10203(m, p+15, 17063712, 20103702, 20103736)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	a5 = 0
	a6 = *(*int32)(unsafe.Add(a, _consts[131]))
	*(*int32)(unsafe.Add(a, _consts[131])) = a6 + -1
	m.G0 = b + 144
	return ak
h:
	if ag != 1 {
		goto D
	}
	if F != 0 {
		goto E
	}
	a0 = 0
	a1 = *(*int32)(unsafe.Add(a, _consts[0]))
	ah = a1 + 88
	w = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = v
	if w == a0 {
		goto b
	}
	ai = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ai {
		goto b
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aj
	if aj != 0 {
		goto b
	}
	Fn2144(m, w)
	a = m.M
b:
	ak = 0
	goto g
q:
	aX = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aY = *(*int32)(unsafe.Add(a, uint32(b)+36))
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+32))
	ag = aZ
	F = aY
	v = aX
	goto h
t:
	B = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	q = Fn12723(m, e)
	a = m.M
	if q == 0 {
		goto B
	}
	if e == 0 {
		C = B
		D = q
		goto f
	}
	base.MemoryCopy(m, q, B, e)
	C = B
	D = q
	goto f
u:
	h = *(*int32)(unsafe.Add(a, uint32(l0+88)))
	if h == 0 {
		o = r
		k = 0
		t = 1
		goto d
	}
	aI = *(*int32)(unsafe.Add(a, uint32(l0+84)))
	s = Fn12723(m, h)
	a = m.M
	if s == 0 {
		goto A
	}
	if h == 0 {
		o = r
		k = h
		t = s
		goto d
	}
	base.MemoryCopy(m, s, aI, h)
	o = r
	k = h
	t = s
	goto d
F:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if Z != 1 {
		goto G
	}
	aT = *(*int32)(unsafe.Add(a, uint32(b)+136))
	aU = *(*int32)(unsafe.Add(a, uint32(b)+132))
	aV = *(*int32)(unsafe.Add(a, uint32(b)+128))
	aa = u
	ab = aV
	ac = aU
	ad = aT
H:
	ae = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ae {
		goto i
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = af
	if af != 0 {
		goto i
	}
	Fn2144(m, j)
	a = m.M
i:
	if Z != 0 {
		ag = ab
		F = ac
		v = ad
		goto h
	}
	ak = aa
	goto g
w:
	Fn8602(m, d+16, 19579843, 3)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = d + 48
	goto F
x:
	c = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = V
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = W
	bg = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = bh
	l = b + 32
	bi = *(*int64)(unsafe.Add(a, uint32(l)))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(l)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(l)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(l)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(l)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(l)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = bn
	*(*uint8)(unsafe.Add(a, uint32(c)+92)) = uint8(E)
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = aL
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = T
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = U
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(i))) = 0
	Y = b + 93
	aR = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(c)+93)) = aR
	aS = *(*int32)(unsafe.Add(a, uint32(Y)+3))
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = aS
	goto a
z:
	if U == 0 {
		goto a
	}
	Fn12725(m, T)
	a = m.M
	goto a
G:
	aW = *(*int32)(unsafe.Add(a, uint32(b)+108))
	aa = aW
	ab = o
	ac = k
	ad = e
	goto H
E:
	a3 = *(*int32)(unsafe.Add(a, uint32(v+4)))
	a4 = *(*int32)(unsafe.Add(a, uint32(v+12)))
	Fn8567(m, F, a3, a4)
	a = m.M
	goto b
D:
	a2 = m.G0
	n = a2 - 16
	m.G0 = n
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = 60
	*(*int32)(unsafe.Add(a, uint32(n))) = 19764452
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(n)
	Fn8594(m, 16780778, n+8, 19764512)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
C:
	Fn8594(m, 19764804, 125, 19764868)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn11372(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var I, b, f, J, K, c, v, w, L, x, N, O, y, P, z, i int32
	var Q, A, g, j, d, h, B, e, k, l, C, R, D, S, T, U int32
	var E, V, W, X, F, n, o, Y, p, G, H, q, r, s, t, Z int32
	var aa, u, ab, ac, ad int32
	var ae, af, ag, ah, ai, aj, ak, al, am, an, ao int64
	I = m.G0
	b = I - 32
	m.G0 = b
	f = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+12)))
	if f != 1 {
		goto i
	}
	ae = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = af
	J = *(*int32)(unsafe.Add(a, uint32(l2)))
	if J != 0 {
		K = *(*int32)(unsafe.Add(a, uint32(l2)+4))
		Fn12726(m, K)
		a = m.M
	}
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
	R = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = R
	ak = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ak
	Fn11379(m, b+16, j, d)
	a = m.M
	D = *(*int32)(unsafe.Add(a, uint32(b)+24))
	S = *(*int32)(unsafe.Add(a, uint32(b)+20))
	T = *(*int32)(unsafe.Add(a, uint32(b)+16))
	U = *(*int32)(unsafe.Add(a, uint32(l1)))
	if U != 0 {
		Fn12726(m, j)
		a = m.M
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = S
	*(*int32)(unsafe.Add(a, uint32(l0))) = T
	if D != 0 {
		goto p
	}
	E = 1
q:
	*(*uint8)(unsafe.Add(a, uint32(l0)+12)) = uint8(E)
	goto a
b:
	ac = *(*int32)(unsafe.Add(a, uint32(l1)))
	if ac == 0 {
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Fn12726(m, ad)
	a = m.M
	goto a
c:
	*(*uint8)(unsafe.Add(a, uint32(l0)+12)) = uint8(u)
	ao = *(*int64)(unsafe.Add(a, uint32(b)+4))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ao
	ab = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = ab
	goto a
r:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	Z = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if uint32(Z) < 4 {
		u = i
		goto c
	}
	aa = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Fn12726(m, aa)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = 17179869184
	u = i
	goto c
d:
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = *(*int32)(unsafe.Add(a, uint32(l2)))
	if uint32(w) <= uint32(v) {
		goto s
	}
	L = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = L
	ai = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ai
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	N = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Fn11378(m, b+4, b+16, x, N)
	a = m.M
	if v != 0 {
		z = x
		goto f
	}
g:
	i = 1
	if c == i {
		goto r
	}
	Q = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if Q != 0 {
		goto t
	}
	A = 1
u:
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
	Fn12726(m, z)
	a = m.M
	goto g
s:
	O = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = O
	aj = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aj
	y = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	P = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	Fn11378(m, b+4, b+16, y, P)
	a = m.M
	if w == 0 {
		goto g
	}
	z = y
	goto f
t:
	A = c
	goto u
o:
	X = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = X
	an = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = an
	Fn11379(m, b+16, g, h)
	a = m.M
	F = *(*int32)(unsafe.Add(a, uint32(b)+24))
	n = *(*int32)(unsafe.Add(a, uint32(b)+20))
	o = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Y = *(*int32)(unsafe.Add(a, uint32(l2)))
	if Y != 0 {
		Fn12726(m, g)
		a = m.M
	}
	p = 1
	if c == p {
		goto v
	}
	if F != 0 {
		goto w
	}
	G = 1
x:
	q = o
	r = G
	s = n
	t = F
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(l0))) = q
	*(*uint8)(unsafe.Add(a, uint32(l0)+12)) = uint8(r)
	goto a
e:
	V = 0
	al = *(*int64)(unsafe.Add(a, _consts[161]))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = al
	am = *(*int64)(unsafe.Add(a, _consts[162]))
	*(*int64)(unsafe.Add(a, uint32(l0))) = am
	W = *(*int32)(unsafe.Add(a, uint32(l2)))
	if W == V {
		goto b
	}
	Fn12726(m, g)
	a = m.M
	goto b
m:
	B = -4
	e = d << 2
y:
	if e == 0 {
		goto e
	}
	k = *(*int32)(unsafe.Add(a, uint32(j+B+e)))
	l = *(*int32)(unsafe.Add(a, uint32(g+B+e)))
	if k == l {
		e = e + -4
		goto y
	}
	C = base.B2i32(uint32(l) < uint32(k)) - base.B2i32(uint32(k) < uint32(l))
	goto n
p:
	E = f
	goto q
v:
	if uint32(o) < 4 {
		q = o
		r = p
		s = n
		t = 0
		goto h
	}
	Fn12726(m, n)
	a = m.M
	H = 0
	q = H
	r = p
	s = 4
	t = H
	goto h
w:
	G = c
	goto x
}
func Fn11712(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var aY, b, aZ, a0, P, a1, a2, a3, e, o, v, a4, d, w, a5, a6 int32
	var a7, Q, R, a8, S, T, a9, F, l, G, U, ba, bb, V, bc, W int32
	var X, Y, bd, be, bf, H, Z, aa, bg, ab, ac, bh, ad, ae, af, bi int32
	var ag, bj, ah, bk, f, k, x, bl, h, i, bm, ai, aj, bn, bo, p int32
	var bp, ak, I, al, y, q, r, bq, am, br, z, an, ao, ap, aq, ar int32
	var as, at, au, j, bs, av, aw, bt, bu, s, bv, ax, J, ay, A, t int32
	var u, bw, az, bx, B, aA, aB, aC, aD, aE, aF, aG, aH, aI, by, c int32
	var C, bz, bA, bB, bC, aJ, aK, bD, bE, K, n, L, aL, aM, bF, bG int32
	var aN, bH, bI, bJ, D, E, bK, bL, bM, aO, bN, g, aP, bO, aQ, aR int32
	var aS, N, aT, bP, aU, O, aV, bQ, aW, bR, bS, bT, bU, bV, bW, bX int64
	var bY, bZ, b0, b1, b2, aX int64
	aY = m.G0
	b = aY - 112
	m.G0 = b
	aZ = *(*int32)(unsafe.Add(a, uint32(l1)+1380))
	if aZ == -1 {
		goto d
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(l3)))
	if a0 != 0 {
		goto i
	}
	P = *(*int32)(unsafe.Add(a, uint32(l1)+1416))
	a1 = *(*int32)(unsafe.Add(a, uint32(P)+304))
	a2 = *(*int32)(unsafe.Add(a, uint32(P)+308))
	if a1 != a2 {
		goto d
	}
i:
	a3 = *(*int32)(unsafe.Add(a, uint32(l2)+600))
	if a3 == -1 {
		goto j
	}
	e = b + 64
	o = l1 + 1380
	v = l2 + 600
	a4 = m.G0
	d = a4 - 16
	m.G0 = d
	w = *(*int32)(unsafe.Add(a, uint32(o)+36))
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(w)+354)))
	if a5 != 1 {
		goto k
	}
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(w)+355)))
	if a6 != 0 {
		goto l
	}
k:
	Fn11721(m, e, o, v, l3, l4, l5)
	a = m.M
a:
	m.G0 = d + 16
	X = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if X == 2 {
		goto m
	}
	aP = X
n:
	bO = *(*int32)(unsafe.Add(a, uint32(b)+68))
	aQ = bO
	aR = aP
o:
	*(*int32)(unsafe.Add(a, uint32(l0))) = aR
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aQ
	m.G0 = b + 112
	return
p:
	Fn8594(m, 19762028, 51, 19769216)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	bM = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bM
	aO = 16
	bN = m.G0
	g = bN - 32
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = 43
	*(*int32)(unsafe.Add(a, uint32(g))) = 20105300
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = 19769396
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = b + aO
	aX = 32
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = base.I64_extend_i32_u(int32(4626))<<(uint(aX)%64) | base.I64_extend_i32_u(g+8)
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = base.I64_extend_i32_u(int32(4606))<<(uint(aX)%64) | base.I64_extend_i32_u(g)
	Fn8594(m, 16780435, g+aO, 19772092)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	Fn8672(m, 19631636, 43, 19772076)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+1352))
	if Y == 2 {
		goto b
	}
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+24)))
	if bd != 1 {
		goto q
	}
	be = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	if 128 < uint32(be) {
		goto b
	}
q:
	bf = *(*int32)(unsafe.Add(a, uint32(l1)+1356))
	if Y&1 != 0 {
		goto r
	}
	H = 2097152
s:
	Z = int32(uint32(H)>>5) + base.B2i32(H&24 != 0)
	if 134217728 <= uint32(Z) {
		goto t
	}
	aa = Z << 5
u:
	bg = *(*int32)(unsafe.Add(a, uint32(l1)+1376))
	ab = *(*int32)(unsafe.Add(a, uint32(bg)+336))
	if ab == 0 {
		goto p
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	bh = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	ad = ac - bh
	if uint32(ac) < uint32(ad) {
		goto v
	}
	ae = ad
w:
	af = base.I32_div_u_s(aa, ab)
	if uint32(af-base.B2i32(af != 0)) < uint32(ae) {
		goto b
	}
	bi = *(*int32)(unsafe.Add(a, uint32(l2)+724))
	if bi != -1 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+748)) = 0
	*(*int64)(unsafe.Add(a, uint32(l2)+740)) = 4
	*(*int64)(unsafe.Add(a, uint32(l2)+732)) = 0
	*(*int64)(unsafe.Add(a, uint32(l2)+724)) = 17179869184
x:
	Fn11719(m, b+64, l1+1352, l2+724, l3, l4, l5)
	a = m.M
	ag = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if ag != 2 {
		aP = ag
		goto n
	}
	bj = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bj
	ah = 16
	bk = m.G0
	f = bk - 32
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 43
	*(*int32)(unsafe.Add(a, uint32(f))) = 20105300
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 19769396
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = b + ah
	aS = 32
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = base.I64_extend_i32_u(int32(4626))<<(uint(aS)%64) | base.I64_extend_i32_u(f+8)
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = base.I64_extend_i32_u(int32(4606))<<(uint(aS)%64) | base.I64_extend_i32_u(f)
	Fn8594(m, 16780435, f+ah, 19769412)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	a7 = *(*int32)(unsafe.Add(a, uint32(w)+324))
	Q = *(*int32)(unsafe.Add(a, uint32(a7)+16))
	R = Q << 1
	if uint32(R) <= uint32(l5) {
		goto y
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(w)+348))
	if a8 != 1 {
		goto z
	}
	*(*int64)(unsafe.Add(a, uint32(d))) = 0
	S = 2
	Fn11721(m, d+8, o, v, l3, d, S)
	a = m.M
	T = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if T != S {
		goto A
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(e))) = 2
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = a9
	goto a
B:
	Fn8618(m, 0, l5, 2, 19769316)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
C:
	Fn8633(m, 4, F)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
y:
	Fn11721(m, e, o, v, l3, l4, l5)
	a = m.M
	goto a
e:
	Fn12725(m, l)
	a = m.M
	goto a
D:
	bc = *(*int32)(unsafe.Add(a, uint32(d)+12))
	W = l5 << 2
	if W == 0 {
		goto E
	}
	base.MemoryCopy(m, l4, l, W)
E:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = bc
	*(*int32)(unsafe.Add(a, uint32(e))) = U
	goto e
A:
	if 3 <= uint32(l5) {
		goto B
	}
	bb = *(*int32)(unsafe.Add(a, uint32(d)+12))
	V = l5 << 2
	if V == 0 {
		goto F
	}
	base.MemoryCopy(m, l4, d, V)
F:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = bb
	*(*int32)(unsafe.Add(a, uint32(e))) = T
	goto a
z:
	F = Q << 3
	l = Fn12722(m, F)
	a = m.M
	if l == 0 {
		goto C
	}
	G = F + -4
	if G == 0 {
		goto G
	}
	base.MemoryFill(m, l, int32(0), G)
G:
	*(*int32)(unsafe.Add(a, uint32(G+l))) = 0
	Fn11721(m, d+8, o, v, l3, l, R)
	a = m.M
	U = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if U != 2 {
		goto D
	}
	ba = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(e))) = 2
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = ba
	goto e
b:
	k = l1 + 1328
	x = l2 + 616
	bl = *(*int32)(unsafe.Add(a, uint32(l2)+616))
	if bl != -1 {
		goto H
	}
	N = 0
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = N
	aT = 4
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 17179869184
	h = b + 16
	i = *(*int32)(unsafe.Add(a, uint32(k)))
	bm = *(*int32)(unsafe.Add(a, uint32(i)+336))
	Fn11628(m, h, bm)
	a = m.M
	ai = *(*int32)(unsafe.Add(a, uint32(i)+324))
	aj = *(*int32)(unsafe.Add(a, uint32(ai)+16))
	if aj != 0 {
		goto I
	}
	p = 0
J:
	*(*int32)(unsafe.Add(a, uint32(h)+40)) = p
	bp = *(*int32)(unsafe.Add(a, uint32(i)+348))
	ak = bp << 1
	if uint32(ak) < uint32(p) {
		goto K
	}
	I = ak
L:
	*(*int32)(unsafe.Add(a, uint32(h)+44)) = I
	bP = int64(*(*uint32)(unsafe.Add(a, uint32(i)+336)))
	aU = bP * base.I64_extend_i32_u(p)
	if base.I32_wrap_i64(int64(uint64(aU)>>32)) != 0 {
		goto f
	}
	al = base.I32_wrap_i64(aU)
	y = al + I
	if uint32(y) < uint32(al) {
		goto f
	}
	q = *(*int32)(unsafe.Add(a, uint32(h)+36))
	if uint32(y) <= uint32(q) {
		au = y
		goto M
	}
	r = y - q
	bq = *(*int32)(unsafe.Add(a, uint32(h)+28))
	if uint32(r) <= uint32(bq-q) {
		z = q
		goto N
	}
	am = 4
	Fn11525(m, b+44, q, r, am, am)
	a = m.M
	br = *(*int32)(unsafe.Add(a, uint32(h)+36))
	z = br
N:
	an = *(*int32)(unsafe.Add(a, uint32(h)+32))
	ao = 2
	ap = an + z<<(uint(ao)%32)
	if uint32(r) < uint32(ao) {
		as = z
		at = ap
		goto O
	}
	aq = r<<2 + -4
	if aq == 0 {
		goto P
	}
	base.MemoryFill(m, ap, int32(0), aq)
P:
	ar = z + r
	as = ar + -1
	at = an + ar<<2 + -4
O:
	*(*int32)(unsafe.Add(a, uint32(at))) = 0
	au = as + 1
M:
	*(*int32)(unsafe.Add(a, uint32(h)+36)) = au
	O = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = O
	aV = 4
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 17179869184
	j = b + 64
	bs = *(*int32)(unsafe.Add(a, uint32(i)+336))
	Fn11628(m, j, bs)
	a = m.M
	av = *(*int32)(unsafe.Add(a, uint32(i)+324))
	aw = *(*int32)(unsafe.Add(a, uint32(av)+16))
	if aw != 0 {
		goto Q
	}
	s = 0
R:
	*(*int32)(unsafe.Add(a, uint32(j)+40)) = s
	bv = *(*int32)(unsafe.Add(a, uint32(i)+348))
	ax = bv << 1
	if uint32(ax) < uint32(s) {
		goto S
	}
	J = ax
T:
	*(*int32)(unsafe.Add(a, uint32(j)+44)) = J
	bQ = int64(*(*uint32)(unsafe.Add(a, uint32(i)+336)))
	aW = bQ * base.I64_extend_i32_u(s)
	if base.I32_wrap_i64(int64(uint64(aW)>>32)) != 0 {
		goto g
	}
	ay = base.I32_wrap_i64(aW)
	A = ay + J
	if uint32(A) < uint32(ay) {
		goto g
	}
	t = *(*int32)(unsafe.Add(a, uint32(j)+36))
	if uint32(A) <= uint32(t) {
		aH = A
		goto U
	}
	u = A - t
	bw = *(*int32)(unsafe.Add(a, uint32(j)+28))
	if uint32(u) <= uint32(bw-t) {
		B = t
		goto V
	}
	az = 4
	Fn11525(m, b+92, t, u, az, az)
	a = m.M
	bx = *(*int32)(unsafe.Add(a, uint32(j)+36))
	B = bx
V:
	aA = *(*int32)(unsafe.Add(a, uint32(j)+32))
	aB = 2
	aC = aA + B<<(uint(aB)%32)
	if uint32(u) < uint32(aB) {
		aF = B
		aG = aC
		goto W
	}
	aD = u<<2 + -4
	if aD == 0 {
		goto X
	}
	base.MemoryFill(m, aC, int32(0), aD)
X:
	aE = B + u
	aF = aE + -1
	aG = aA + aE<<2 + -4
W:
	*(*int32)(unsafe.Add(a, uint32(aG))) = 0
	aH = aF + 1
U:
	*(*int32)(unsafe.Add(a, uint32(j)+36)) = aH
	*(*int32)(unsafe.Add(a, uint32(l2)+624)) = 0
	*(*int64)(unsafe.Add(a, uint32(l2)+616)) = 17179869184
	bR = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l2)+628)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l2)+636)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l2)+644)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l2)+652)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l2)+660)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l2)+668)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l2)+676)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l2)+684)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(l2)+692)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l2)+700)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l2)+708)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l2)+716)) = b2
H:
	aI = b + 8
	by = m.G0
	c = by - 32
	m.G0 = c
	C = *(*int32)(unsafe.Add(a, uint32(k)))
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(C)+354)))
	if bz != 1 {
		goto Y
	}
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(C)+355)))
	if bA != 0 {
		goto Z
	}
Y:
	Fn11723(m, c+20, k, x, l3, l4, l5)
	a = m.M
	bB = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if bB == 0 {
		goto h
	}
aa:
	bJ = *(*int32)(unsafe.Add(a, uint32(c)+24))
	D = bJ
	E = 1
c:
	*(*int32)(unsafe.Add(a, uint32(aI)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(aI))) = E
	m.G0 = c + 32
	bK = *(*int32)(unsafe.Add(a, uint32(b)+12))
	bL = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aQ = bK
	aR = bL
	goto o
t:
	aa = -1
	goto u
r:
	H = bf << 3
	goto s
v:
	ae = 0
	goto w
I:
	bn = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	bo = *(*int32)(unsafe.Add(a, uint32(bn+aj<<3+-4)))
	p = bo
	goto J
K:
	I = p
	goto L
f:
	Fn8568(m, 19772824, 34, 19772860)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	bt = *(*int32)(unsafe.Add(a, uint32(av)+12))
	bu = *(*int32)(unsafe.Add(a, uint32(bt+aw<<3+-4)))
	s = bu
	goto R
S:
	J = s
	goto T
g:
	Fn8568(m, 19772824, 34, 19772860)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	bE = *(*int32)(unsafe.Add(a, uint32(C)+348))
	if bE == 1 {
		goto ac
	}
	K = aJ << 3
	n = Fn12722(m, K)
	a = m.M
	if n == 0 {
		goto ad
	}
	L = K + -4
	if L == 0 {
		goto ae
	}
	base.MemoryFill(m, n, int32(0), L)
ae:
	aL = 0
	*(*int32)(unsafe.Add(a, uint32(L+n))) = aL
	Fn11723(m, c+20, k, x, l3, n, aK)
	a = m.M
	aM = l5 << 2
	if aM == aL {
		goto af
	}
	base.MemoryCopy(m, l4, n, aM)
af:
	bF = *(*int32)(unsafe.Add(a, uint32(c)+20))
	bG = *(*int32)(unsafe.Add(a, uint32(c)+24))
	Fn12725(m, n)
	a = m.M
	D = bG
	E = bF
	goto c
h:
	D = k
	E = 0
	goto c
Z:
	bC = *(*int32)(unsafe.Add(a, uint32(C)+324))
	aJ = *(*int32)(unsafe.Add(a, uint32(bC)+16))
	aK = aJ << 1
	if uint32(l5) < uint32(aK) {
		goto ab
	}
	Fn11723(m, c+20, k, x, l3, l4, l5)
	a = m.M
	bD = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if bD != 0 {
		goto aa
	}
	goto h
ag:
	Fn8618(m, 0, l5, 2, 19770128)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ad:
	Fn8633(m, 4, K)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = 0
	Fn11723(m, c+20, k, x, l3, c+12, 2)
	a = m.M
	if 3 <= uint32(l5) {
		goto ag
	}
	aN = l5 << 2
	if aN == 0 {
		goto ah
	}
	base.MemoryCopy(m, l4, c+12, aN)
ah:
	bH = *(*int32)(unsafe.Add(a, uint32(c)+20))
	bI = *(*int32)(unsafe.Add(a, uint32(c)+24))
	D = bI
	E = bH
	goto c
}
func Fn11895(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var X, k, Y, Z, aa, ab, ac, N, ad, O, ae, r, P, af, s, l int32
	var Q, ag, ah, t, aO, ai, aj, ak, al, x, y, i, z, am, R, an int32
	var u, S, ao, v, n, T, ap, aq, w, aP, ar, as, at, au, A, B int32
	var j, C, av, aQ, d, e, o, D, c, E, aw, aR, aS, U, V, F int32
	var G, H, ax, aT, aU, ay, az, aA, aB, I, J, aV, b, aC, aD, aW int32
	var aE, p, q, aX, f, aY, g, aZ, h, a0 int32
	var aF, K, a1, a2, a3, a4, W, aG, aH, a5, aI, aJ, L, aK, aL, aM int64
	var aN int64
	_, _, _ = aO, aP, aQ
	X = l2 & 3
	if uint32(l2) < 4 {
		aG = 0
		ab = l1
		goto e
	}
	aF = 0
	k = l1
	Y = l2 & 2147483644
f:
	K = 1
	a1 = int64(*(*uint8)(unsafe.Add(a, uint32(k+3))))
	a2 = int64(*(*uint8)(unsafe.Add(a, uint32(k+2))))
	a3 = int64(*(*uint8)(unsafe.Add(a, uint32(k+1))))
	a4 = int64(*(*uint8)(unsafe.Add(a, uint32(k))))
	W = K<<(uint(a1)%64) | (K<<(uint(a2)%64) | (K<<(uint(a3)%64) | (K<<(uint(a4)%64) | aF)))
	Z = k + 4
	aa = Y + -4
	if aa != 0 {
		aF = W
		k = Z
		Y = aa
		goto f
	}
	if X == 0 {
		aJ = W
		goto g
	}
	aG = W
	ab = Z
e:
	ac = X
	aH = aG
	N = ab
h:
	a5 = int64(*(*uint8)(unsafe.Add(a, uint32(N))))
	aI = int64(1)<<(uint(a5)%64) | aH
	ad = ac + -1
	if ad != 0 {
		ac = ad
		aH = aI
		N = N + 1
		goto h
	}
	aJ = aI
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
	aO = base.B2i32(t == l)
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
	aP = base.B2i32(w == n)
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
	aQ = base.B2i32(uint32(j) < uint32(i))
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
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aJ
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(l0))) = q
	return
D:
	aZ = m.G0
	h = aZ - 32
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = 19
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = 19778828
	a0 = 1
	*(*uint16)(unsafe.Add(a, uint32(h)+28)) = uint16(a0)
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = 19761456
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = h + 12
	Fn11145(m, h+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
r:
	aY = m.G0
	g = aY - 32
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = T
	aN = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = aN | base.I64_extend_i32_u(g+8)
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = aN | base.I64_extend_i32_u(g+12)
	Fn8594(m, 16778292, g+16, 19769284)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	aX = m.G0
	f = aX - 32
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = Q
	aM = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = aM | base.I64_extend_i32_u(f+8)
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = aM | base.I64_extend_i32_u(f+12)
	Fn8594(m, 16778292, f+16, 19769284)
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
	aW = base.B2i32(aC != aD)
	if aC != aD {
		goto J
	}
	aE = c
K:
	p = aE
	q = aW
	goto a
G:
	I = 0
	J = 19761472
	aV = m.G0
	b = aV - 32
	m.G0 = b
	if uint32(e) < uint32(I) {
		goto L
	}
	if uint32(e) < uint32(c) {
		goto M
	}
	L = base.I64_extend_i32_u(int32(4630)) << 32
	if uint32(I) <= uint32(c) {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = L | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = L | base.I64_extend_i32_u(b+8)
	Fn8594(m, 16778123, b+16, J)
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
	aT = int32(*(*uint16)(unsafe.Add(a, uint32(H))))
	aU = int32(*(*uint16)(unsafe.Add(a, uint32(F))))
	if aT == aU {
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
	aR = *(*int32)(unsafe.Add(a, uint32(E+c)))
	aS = *(*int32)(unsafe.Add(a, uint32(E)))
	if aR != aS {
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
	Fn8594(m, 16778798, b+16, J)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
M:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	aL = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aL | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aL | base.I64_extend_i32_u(b+8)
	Fn8594(m, 16778798, b+16, J)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
L:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	aK = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aK | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aK | base.I64_extend_i32_u(b+8)
	Fn8594(m, 16778741, b+16, J)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
J:
	aE = o
	goto K
}
func Fn12074(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var P, b, Q, R, S, y, f, l, n, o, B, C, p, q, D, E int32
	var d, z, g, r, s, t, F, G, u, v, H, I, J, A, w, T int32
	var h, e, U, c, V, W, K, L, N, i, x, j, k, O, X, Y int32
	var Z, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am, an int64
	P = m.G0
	b = P - 96
	m.G0 = b
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+20)))
	if R == 0 {
		goto e
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+24)))
	switch S {
	default:
	case 1:
		goto f
	case 2:
		goto g
	}
	y = Fn12723(m, 568)
	a = m.M
	if y == 0 {
		goto h
	}
	f = -560
i:
	l = y + f
	n = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[163])))
	o = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[164])))
	if uint32(o) < uint32(n) {
		goto j
	}
	B = o
k:
	*(*int32)(unsafe.Add(a, uint32(l+564))) = B
	if uint32(n) < uint32(o) {
		goto l
	}
	C = o
m:
	*(*int32)(unsafe.Add(a, uint32(l+560))) = C
	if f != 0 {
		goto n
	}
	A = y
	w = 71
d:
	T = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+92)) = uint8(T)
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = w
	h = b + 80
	Fn11583(m, h)
	a = m.M
	e = b + 24
	U = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	V = *(*int32)(unsafe.Add(a, uint32(h)))
	if V != -1 {
		goto o
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	switch W {
	default:
	case 1:
		goto p
	case 2:
		goto q
	}
	if c != 0 {
		goto r
	}
	j = 1
	k = 3
a:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(e))) = c
	*(*uint8)(unsafe.Add(a, uint32(e)+36)) = uint8(k)
	Z = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(e)+12)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(e)+20)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(l2)+16))
	*(*int64)(unsafe.Add(a, uint32(e)+28)) = ab
s:
	ae = *(*int64)(unsafe.Add(a, uint32(b)+28))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+36))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = af
	O = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if O == -1 {
		goto t
	}
	X = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = X
	ag = *(*int64)(unsafe.Add(a, uint32(b)+52))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+44))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = aj
	*(*int32)(unsafe.Add(a, uint32(l0))) = O
u:
	m.G0 = b + 96
	return
b:
	am = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = an
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto u
v:
	Fn12082(m, b+64)
	a = m.M
	goto b
w:
	Fn8571(m, 4, 6368)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
x:
	Fn8571(m, 4, 80)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	Fn8571(m, 4, 568)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	z = Fn12723(m, 6368)
	a = m.M
	if z == 0 {
		goto w
	}
	g = -6368
y:
	r = z + g
	s = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[167])))
	t = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[168])))
	if uint32(t) < uint32(s) {
		goto z
	}
	F = t
A:
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[169]))) = F
	if uint32(s) < uint32(t) {
		goto B
	}
	G = t
C:
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[170]))) = G
	u = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[171])))
	v = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[172])))
	if uint32(v) < uint32(u) {
		goto D
	}
	H = v
E:
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[173]))) = H
	if uint32(u) < uint32(v) {
		goto F
	}
	I = v
G:
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[174]))) = I
	J = g + 16
	if J != 0 {
		g = J
		goto y
	}
	A = z
	w = 796
	goto d
f:
	d = Fn12723(m, 80)
	a = m.M
	if d == 0 {
		goto x
	}
	*(*int64)(unsafe.Add(a, uint32(d)+72)) = 52776558145536
	*(*int64)(unsafe.Add(a, uint32(d)+64)) = 35592393990239
	*(*int64)(unsafe.Add(a, uint32(d)+56)) = 35386235559983
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = 35360465756200
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = 35227321769984
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = 24739011630720
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 687194767520
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 571230650501
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 137438953504
	*(*int64)(unsafe.Add(a, uint32(d))) = 55834574857
	A = d
	w = 10
	goto d
e:
	Fn8594(m, 19830380, 81, 19830420)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	B = n
	goto k
l:
	C = n
	goto m
n:
	p = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[165])))
	q = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[166])))
	if uint32(q) < uint32(p) {
		goto H
	}
	D = q
I:
	*(*int32)(unsafe.Add(a, uint32(l+572))) = D
	if uint32(p) < uint32(q) {
		goto J
	}
	E = q
K:
	*(*int32)(unsafe.Add(a, uint32(l+568))) = E
	f = f + 16
	goto i
H:
	D = p
	goto I
J:
	E = p
	goto K
z:
	F = s
	goto A
B:
	G = s
	goto C
D:
	H = u
	goto E
F:
	I = u
	goto G
L:
	Fn8633(m, 1, c)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	*(*int32)(unsafe.Add(a, uint32(e))) = -1
	ac = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, uint32(e)+12)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(e)+4)) = ad
	goto s
c:
	if c == 0 {
		j = i
		k = x
		goto a
	}
	base.MemoryCopy(m, i, U, c)
	j = i
	k = x
	goto a
q:
	if c != 0 {
		goto M
	}
	j = 1
	k = 5
	goto a
p:
	if c != 0 {
		goto N
	}
	j = 1
	k = 4
	goto a
r:
	K = Fn12722(m, c)
	a = m.M
	if K != 0 {
		i = K
		x = 3
		goto c
	}
	Fn8633(m, 1, c)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
N:
	L = Fn12722(m, c)
	a = m.M
	if L != 0 {
		i = L
		x = 4
		goto c
	}
	Fn8633(m, 1, c)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
M:
	N = Fn12722(m, c)
	a = m.M
	if N == 0 {
		goto L
	}
	i = N
	x = 5
	goto c
t:
	ak = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = al
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+25)))
	if Y != 0 {
		goto v
	}
	goto b
	goto b
}
func Fn12338(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, b, i, j, c, e, k, l, f, d, n, o, p, q, g int32
	h = m.G0
	b = h - 16
	m.G0 = b
	i = int32(*(*uint8)(unsafe.Add(a, _consts[175])))
	if i&1 != 0 {
		goto a
	}
	j = int32(*(*uint8)(unsafe.Add(a, _consts[175])))
	if j&1 != 0 {
		goto a
	}
	c = 3
d:
	e = Fn12352(m, c, b+8)
	a = m.M
	if e == 0 {
		goto e
	}
	if e != 8 {
		goto b
	}
	k = 1
	*(*uint8)(unsafe.Add(a, _consts[175])) = uint8(k)
a:
	m.G0 = b + 16
	g = Fn12344(m, l0)
	a = m.M
	if g != 0 {
		goto f
	}
	return 0
c:
	Fn12315(m, 70)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	Fn12315(m, 71)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	l = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if l != 0 {
		goto g
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+12))
	d = Fn12722(m, f+1)
	a = m.M
	if d == 0 {
		goto c
	}
	n = Fn12353(m, c, d, f)
	a = m.M
	if n != 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+12))
	p = 0
	*(*uint8)(unsafe.Add(a, uint32(d+o))) = uint8(p)
	q = Fn12441(m, c, d)
	a = m.M
	Fn12725(m, d)
	a = m.M
	if q != 0 {
		goto c
	}
g:
	c = c + 1
	goto d
f:
	*(*int32)(unsafe.Add(a, _consts[39])) = g
	return -1
}
func Fn12738(m *base.Module, l0 int32, l1 int64, l2 int64, l3 int64, l4 int64, l5 int32) {
	a := m.M
	var aO, b, U, V, W, c, X, s, Y int32
	var Z, f, t, o, aa, d, ab, ac, ad, ae, af, ag, u, g, ah, ai int64
	var v, w, aj, x, h, ak, al, y, am, i, z, p, an, e, ao, ap int64
	var aq, ar, as, at, A, j, au, av, B, C, aw, D, k, ax, ay, E int64
	var az, aA, aB, F, aC, aD, G, H, aP, aQ, q, I, J, K, l, L int64
	var n, N, aE, O, aF, aG, P, aH, aI, aJ, Q, aK, aL, aM, aN, R int64
	var r, S, T int64
	aO = m.G0
	b = aO - 16
	m.G0 = b
	if l4 == l2 {
		goto d
	}
	U = base.B2i32(uint64(l4) <= uint64(l2))
e:
	if U != 0 {
		goto f
	}
	if l5 != 0 {
		goto g
	}
	r = 0
a:
	S = r
	T = 0
b:
	*(*int64)(unsafe.Add(a, uint32(l0))) = S
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = T
	m.G0 = b + 16
	return
f:
	Z = 0
	if l4 != Z {
		goto h
	}
	if uint64(l3) <= uint64(l2) {
		goto i
	}
	f = base.I64_clz(l3)
	t = l2<<(uint(f)%64) | int64(uint64(int64(uint64(l1)>>1))>>(uint(f^-1)%64))
	o = l3 << (uint(f) % 64)
	aa = 32
	d = int64(uint64(o) >> (uint(aa) % 64))
	ab = base.I64_div_u_s(t, d)
	ac = l1 << (uint(f) % 64)
	ad = 4294967295
	ae = ac & ad
	af = int64(uint64(ac) >> (uint(aa) % 64))
	ag = o & ad
	u = t - ab*d
	g = ab
j:
	if 4294967295 < uint64(g) {
		goto k
	}
	if uint64(g*ag) <= uint64(u<<32|af) {
		v = g
		goto l
	}
k:
	ah = g + -1
	ai = u + d
	if uint64(ai) < 4294967296 {
		u = ai
		g = ah
		goto j
	}
	v = ah
l:
	w = af | t<<32 - v*o
	aj = base.I64_div_u_s(w, d)
	x = w - aj*d
	h = aj
m:
	if 4294967295 < uint64(h) {
		goto n
	}
	if uint64(h*ag) <= uint64(x<<32|ae) {
		y = h
		goto o
	}
n:
	ak = h + -1
	al = x + d
	if uint64(al) < 4294967296 {
		x = al
		h = ak
		goto m
	}
	y = ak
o:
	az = int64(uint64(w<<32|ae-y*o) >> (uint(f) % 64))
	aA = y
	aB = v
	F = 0
p:
	aC = aA + aB<<32
	if l5 == 0 {
		S = aC
		T = F
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(l5))) = az
	S = aC
	T = F
	goto b
d:
	U = base.B2i32(uint64(l3) <= uint64(l1))
	goto e
g:
	*(*int64)(unsafe.Add(a, uint32(l5))) = l1
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = l2
	r = 0
	goto a
h:
	V = base.I32_wrap_i64(base.I64_clz(l4))
	W = base.I32_wrap_i64(base.I64_clz(l2))
	c = V - W
	if c < 0 {
		aM = l1
		aN = l2
		R = Z
		goto q
	}
	if c&64 == 0 {
		goto r
	}
	G = 0
	H = l3 << (uint(base.I64_extend_i32_u(c+-64)) % 64)
c:
	*(*int64)(unsafe.Add(a, uint32(b))) = G
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = H
	aP = *(*int64)(unsafe.Add(a, uint32(b)))
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+8))
	I = l1
	K = l2
	L = aQ
	N = aP
	O = 0
	s = V ^ -1 + W
	q = I
	J = K
	l = L
	n = N
	aE = O
	X = s
s:
	aF = -1
	aG = l + (J ^ aF) + base.I64_extend_i32_u(base.B2i32(uint64(n+(q^aF)) < uint64(n)))
	P = 63
	aH = aG >> (uint(P) % 64)
	aI = aH & n
	aJ = J - aH&l - base.I64_extend_i32_u(base.B2i32(uint64(q) < uint64(aI)))
	Q = 1
	aK = aE<<(uint(Q)%64) | int64(uint64(aG)>>(uint(P)%64))
	aL = q - aI
	Y = X + 1
	if Y != 0 {
		I = aL
		K = aJ
		L = int64(uint64(l) >> (uint(Q) % 64))
		N = int64(uint64(n)>>(uint(Q)%64)) | l<<(uint(P)%64)
		O = aK
		s = Y
		q = I
		J = K
		l = L
		n = N
		aE = O
		X = s
		goto s
	}
	aM = aL
	aN = aJ
	R = aK
q:
	if l5 == 0 {
		r = R
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = aN
	*(*int64)(unsafe.Add(a, uint32(l5))) = aM
	r = R
	goto a
i:
	am = base.I64_div_u_s(l2, l3)
	i = base.I64_clz(l3)
	z = (l2-am*l3)<<(uint(i)%64) | int64(uint64(int64(uint64(l1)>>1))>>(uint(i^-1)%64))
	p = l3 << (uint(i) % 64)
	an = 32
	e = int64(uint64(p) >> (uint(an) % 64))
	ao = base.I64_div_u_s(z, e)
	ap = l1 << (uint(i) % 64)
	aq = 4294967295
	ar = ap & aq
	as = int64(uint64(ap) >> (uint(an) % 64))
	at = p & aq
	A = z - ao*e
	j = ao
t:
	if 4294967295 < uint64(j) {
		goto u
	}
	if uint64(j*at) <= uint64(A<<32|as) {
		B = j
		goto v
	}
u:
	au = j + -1
	av = A + e
	if uint64(av) < 4294967296 {
		A = av
		j = au
		goto t
	}
	B = au
v:
	C = z<<32 | as - B*p
	aw = base.I64_div_u_s(C, e)
	D = C - aw*e
	k = aw
w:
	if 4294967295 < uint64(k) {
		goto x
	}
	if uint64(k*at) <= uint64(D<<32|ar) {
		E = k
		goto y
	}
x:
	ax = k + -1
	ay = D + e
	if uint64(ay) < 4294967296 {
		D = ay
		k = ax
		goto w
	}
	E = ax
y:
	az = int64(uint64(C<<32|ar-E*p) >> (uint(i) % 64))
	aA = E
	aB = B
	F = am
	goto p
r:
	if c == 0 {
		G = l3
		H = l4
		goto c
	}
	aD = base.I64_extend_i32_u(c)
	G = l3 << (uint(aD) % 64)
	H = int64(uint64(l3)>>(uint(base.I64_extend_i32_u(64-c))%64)) | l4<<(uint(aD)%64)
	goto c
}
