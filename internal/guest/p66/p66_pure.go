//go:build !arm64 && !amd64

package p66

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/guest/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p65"
	"unsafe"
)

func Fn213(m *base.Module, l0 int32) int32 {
	a := m.M
	var bs, f, aa, ab, n, v, ac, ad, bt, ae, af, ag, ah, bu, bv, ai int32
	var bw, aj, ak, bx, by, bz, al, bA, bB, am, o, bC, an, bD, bE, ao int32
	var F, ap, bF, p, bG, bH, aq, bI, bJ, ar, bK, bL, as, bM, bN, G int32
	var at, au, q, w, av, aw, bO, ax, ay, az, aA, bP, bQ, bR, aB, bS int32
	var bT, H, bU, I, x, aC, d, b, J, K, r, aD, s, y, aE, aF int32
	var bV, aG, aH, aI, aJ, bW, bX, aK, bY, bZ, b0, L, b1, aL, b2, aM int32
	var aN, aO, b3, aP, b4, aQ, b5, aR, aS, b6, b7, b8, aT, N, aU, aV int32
	var b9, ca, cb, O, cc, P, i, cd, c, aW, g, aX, z, A, ce, B int32
	var cf, cg, ch, ci, aY, cj, ck, aZ, cl, Q, a0, C, a1, a2, cm, cn int32
	var a3, D, co, a4, a5, R, cp, S, a6, T, a7, a8, t, cq, cr, cs int32
	var ct, U, cu, cv, cw, j, cx, V, a9, k, W, X, ba, cy, bb, cz int32
	var cA, cB, cC, cD, bc, bd, be, cE, bf, cF, cG, u, cH, e, E, cI int32
	var bg, cJ, bh, cK, bi, cL, bj, cM, cN, cO, cP, cQ, bk, cR, cS, bl int32
	var cT, bm, Y, Z, cU, l, bn, cV, bo, cW, bp, cX, bq, cY, cZ, br int32
	var c0, c1, h int32
	_, _, _, _, _, _ = bT, cb, cc, cd, cO, cQ
	bs = m.G0
	f = bs - 16
	m.G0 = f
	aa = l0 + 88
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = ab + 1
	if ab == 4000 {
		goto g
	}
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	if n != 0 {
		goto u
	}
	Fn4734(m, 16797950, 17037819)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	bv = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bv == 0 {
		goto v
	}
	ai = l0 + 88
	bw = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = bw + -1
	h = 0
a:
	m.G0 = f + 16
	return h
g:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	bu = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4116(m, bu, 16915269)
	a = m.M
	goto h
u:
	v = m.G0
	ac = *(*int32)(unsafe.Add(a, uint32(n+788)))
	ad = 8192
	if uint32(ac+ad) < uint32(v) {
		ah = 0
		goto w
	}
	bt = *(*int32)(unsafe.Add(a, uint32(n+792)))
	if bt != 0 {
		af = 1
		ag = ac
		goto x
	}
	Fn3722(m, n)
	a = m.M
	ae = *(*int32)(unsafe.Add(a, uint32(n+788)))
	af = base.B2i32(uint32(v) <= uint32(ae+ad))
	ag = ae
x:
	ah = af & base.B2i32(uint32(ag+-16384) <= uint32(v))
w:
	m.G0 = v
	if ah == 0 {
		goto h
	}
	goto g
v:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 0
	aj = 12
	ak = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	bx = *(*int32)(unsafe.Add(a, uint32(l0+aj)))
	if ak != bx {
		al = ak
		goto y
	}
	by = Fn64(m, l0)
	a = m.M
	if by < 0 {
		goto z
	}
	bz = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	al = bz
y:
	bA = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	bB = *(*int32)(unsafe.Add(a, uint32(bA+al<<2)))
	am = *(*int32)(unsafe.Add(a, uint32(bB+28)))
	if am == 0 {
		goto i
	}
	o = am
A:
	bC = *(*int32)(unsafe.Add(a, uint32(o)))
	if bC != 1120 {
		goto B
	}
	an = 8
	bD = *(*int32)(unsafe.Add(a, uint32(o+an)))
	*(*int32)(unsafe.Add(a, uint32(l0+an))) = bD
	bE = *(*int32)(unsafe.Add(a, uint32(o+4)))
	*(*int32)(unsafe.Add(a, uint32(f+aj))) = bE
	F = 1
j:
	if F == 0 {
		goto C
	}
	ap = l0 + 88
	bF = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = bF + -1
D:
	c1 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	h = c1
	goto a
C:
	p = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	bG = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if p != bG {
		goto k
	}
	bH = Fn64(m, l0)
	a = m.M
	if -1 < bH {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	aq = l0 + 88
	bI = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = bI + -1
	h = 0
	goto a
z:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	F = -1
	goto j
i:
	F = 0
	goto j
B:
	ao = *(*int32)(unsafe.Add(a, uint32(o+12)))
	if ao != 0 {
		o = ao
		goto A
	}
	goto i
k:
	bJ = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bJ != 0 {
		ar = l0 + 88
		bK = *(*int32)(unsafe.Add(a, uint32(ar)))
		*(*int32)(unsafe.Add(a, uint32(ar))) = bK + -1
		h = 0
		goto a
	}
	bL = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	as = *(*int32)(unsafe.Add(a, uint32(bL+p<<2)))
	bM = *(*int32)(unsafe.Add(a, uint32(as+16)))
	bN = *(*int32)(unsafe.Add(a, uint32(as+12)))
	G = Fn259(m, l0)
	a = m.M
	if G == 0 {
		goto l
	}
	at = l0 + 88
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(at))) = au + 1
	if au == 4000 {
		goto m
	}
	q = *(*int32)(unsafe.Add(a, _consts[0]))
	if q != 0 {
		goto E
	}
	Fn4734(m, 16797950, 17037819)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	cU = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	l = Fn4698(m, cU, 16)
	a = m.M
	if l != 0 {
		goto F
	}
G:
	br = l0 + 88
	c0 = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(br))) = c0 + -1
	goto D
l:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = p
	cS = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if cS == 0 {
		goto H
	}
	bl = l0 + 88
	cT = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = cT + -1
	h = 0
	goto a
n:
	bQ = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bQ != 0 {
		goto b
	}
	bR = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	aB = Fn2362(m, 4)
	a = m.M
	if aB != 0 {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	bS = *(*int32)(unsafe.Add(a, _consts[0]))
	bT = Fn1132(m, bS)
	a = m.M
b:
	bk = l0 + 88
	cR = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = cR + -1
	goto l
m:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	bP = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4116(m, bP, 16915269)
	a = m.M
	goto n
E:
	w = m.G0
	av = *(*int32)(unsafe.Add(a, uint32(q+788)))
	aw = 8192
	if uint32(av+aw) < uint32(w) {
		aA = 0
		goto J
	}
	bO = *(*int32)(unsafe.Add(a, uint32(q+792)))
	if bO != 0 {
		ay = 1
		az = av
		goto K
	}
	Fn3722(m, q)
	a = m.M
	ax = *(*int32)(unsafe.Add(a, uint32(q+788)))
	ay = base.B2i32(uint32(w) <= uint32(ax+aw))
	az = ax
K:
	aA = ay & base.B2i32(uint32(az+-16384) <= uint32(w))
J:
	m.G0 = w
	if aA == 0 {
		goto n
	}
	goto m
I:
	H = l0 + 60
	bU = *(*int32)(unsafe.Add(a, uint32(H)))
	if bU != 0 {
		goto b
	}
	I = 0
	x = l0 + 88
	aC = bR
	d = aB
	b = I
	J = I
	K = I
	r = 1
L:
	aD = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(x))) = aD + 1
	if aD == 4000 {
		goto o
	}
	s = *(*int32)(unsafe.Add(a, _consts[0]))
	if s != 0 {
		goto M
	}
	Fn4734(m, 16797950, 17037819)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
N:
	Fn2365(m, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	cP = *(*int32)(unsafe.Add(a, _consts[0]))
	cQ = Fn1132(m, cP)
	a = m.M
	goto b
O:
	Fn2365(m, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	cN = *(*int32)(unsafe.Add(a, _consts[0]))
	cO = Fn1132(m, cN)
	a = m.M
	goto b
P:
	ca = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if uint32(b) < 1073741825 {
		goto Q
	}
	cb = Fn4137(m)
	a = m.M
	c = 0
d:
	if c == 0 {
		goto N
	}
	if b < 1 {
		goto p
	}
	if uint32(b) < 4 {
		a0 = 0
		goto R
	}
	aW = 0
	g = aW
	aX = aW
S:
	z = 4
	A = c + z
	ce = *(*int32)(unsafe.Add(a, uint32(A)))
	B = d + g
	cf = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(ce+g))) = cf
	cg = *(*int32)(unsafe.Add(a, uint32(A)))
	ch = *(*int32)(unsafe.Add(a, uint32(B+z)))
	*(*int32)(unsafe.Add(a, uint32(cg+g+z))) = ch
	ci = *(*int32)(unsafe.Add(a, uint32(A)))
	aY = 8
	cj = *(*int32)(unsafe.Add(a, uint32(B+aY)))
	*(*int32)(unsafe.Add(a, uint32(ci+g+aY))) = cj
	ck = *(*int32)(unsafe.Add(a, uint32(A)))
	aZ = 12
	cl = *(*int32)(unsafe.Add(a, uint32(B+aZ)))
	*(*int32)(unsafe.Add(a, uint32(ck+g+aZ))) = cl
	Q = aX + z
	if b&2147483644 != Q {
		g = g + 16
		aX = Q
		goto S
	}
	if b&3 == 0 {
		goto p
	}
	a0 = Q
R:
	C = a0 << 2
	a1 = K & 3
T:
	a2 = 4
	cm = *(*int32)(unsafe.Add(a, uint32(c+a2)))
	cn = *(*int32)(unsafe.Add(a, uint32(d+C)))
	*(*int32)(unsafe.Add(a, uint32(cm+C))) = cn
	a3 = a1 + -1
	if a3 != 0 {
		C = C + a2
		a1 = a3
		goto T
	}
p:
	Fn2365(m, d)
	a = m.M
	D = l0 + 88
	co = *(*int32)(unsafe.Add(a, uint32(D)))
	a4 = -1
	*(*int32)(unsafe.Add(a, uint32(D))) = co + a4
	a5 = 0
	R = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if R+a4 < a5 {
		t = a5
		goto q
	}
	cp = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	S = R<<2 + cp + -4
	a6 = R
U:
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	a7 = *(*int32)(unsafe.Add(a, uint32(T)))
	if uint32(a7+-4) < 3 {
		goto V
	}
	if a7 != 0 {
		t = T
		goto q
	}
V:
	a8 = a6 + -1
	if 0 < a8 {
		S = S + -4
		a6 = a8
		goto U
	}
	t = T
q:
	if t != 0 {
		goto W
	}
	cq = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(D))) = cq + -1
	h = 0
	goto a
r:
	bX = *(*int32)(unsafe.Add(a, uint32(H)))
	if bX != 0 {
		goto e
	}
	aK = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	bY = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if aK != bY {
		L = aK
		goto X
	}
	bZ = Fn64(m, l0)
	a = m.M
	if bZ < 0 {
		goto Y
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	L = b0
X:
	b1 = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	aL = *(*int32)(unsafe.Add(a, uint32(b1+L<<2)))
	b2 = *(*int32)(unsafe.Add(a, uint32(aL)))
	if b2 != 589 {
		aM = 0
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = L + 1
	aM = aL
Z:
	aN = aM
aa:
	if aN == 0 {
		goto e
	}
	aO = Fn259(m, l0)
	a = m.M
	if aO == 0 {
		goto e
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(H)))
	if b3 == 0 {
		goto s
	}
	aP = 0
	b4 = *(*int32)(unsafe.Add(a, _consts[0]))
	aQ = *(*int32)(unsafe.Add(a, uint32(b4+88)))
	if aQ == aP {
		aR = aP
		goto ab
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(aQ+4)))
	aR = b5
ab:
	if aR == 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
e:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = aC
	aS = l0 + 88
	b6 = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = b6 + -1
	if b == 0 {
		goto ac
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if b7 == 0 {
		goto P
	}
ac:
	Fn2365(m, d)
	a = m.M
	goto b
o:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	bW = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4116(m, bW, 16915269)
	a = m.M
	goto r
M:
	y = m.G0
	aE = *(*int32)(unsafe.Add(a, uint32(s+788)))
	aF = 8192
	if uint32(aE+aF) < uint32(y) {
		aJ = 0
		goto ad
	}
	bV = *(*int32)(unsafe.Add(a, uint32(s+792)))
	if bV != 0 {
		aH = 1
		aI = aE
		goto ae
	}
	Fn3722(m, s)
	a = m.M
	aG = *(*int32)(unsafe.Add(a, uint32(s+788)))
	aH = base.B2i32(uint32(y) <= uint32(aG+aF))
	aI = aG
ae:
	aJ = aH & base.B2i32(uint32(aI+-16384) <= uint32(y))
ad:
	m.G0 = y
	if aJ == 0 {
		goto r
	}
	goto o
s:
	b8 = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(x))) = b8 + -1
	if b != r {
		N = d
		aU = r
		goto af
	}
	aT = Fn2364(m, d, r<<3)
	a = m.M
	if aT == 0 {
		goto O
	}
	N = aT
	aU = r << 1
af:
	*(*int32)(unsafe.Add(a, uint32(N+J))) = aO
	aV = 1
	b9 = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	aC = b9
	d = N
	b = b + aV
	J = J + 4
	K = K + aV
	r = aU
	goto L
Y:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	aN = 0
	goto aa
Q:
	if b != 0 {
		goto ag
	}
	O = 0
ah:
	if !(uint32(O) < 4294967284) {
		cc = Fn4137(m)
		a = m.M
		c = 0
		goto d
	}
	P = O + 12
	i = Fn4698(m, ca, P)
	a = m.M
	if i != 0 {
		goto ai
	}
	cd = Fn4137(m)
	a = m.M
	c = 0
	goto d
ag:
	O = b<<2 + -4
	goto ah
ai:
	if P == 0 {
		goto aj
	}
	base.MemoryFill(m, i, int32(0), P)
aj:
	*(*int32)(unsafe.Add(a, uint32(i+4))) = i + 8
	*(*int32)(unsafe.Add(a, uint32(i))) = b
	c = i
	goto d
W:
	cr = *(*int32)(unsafe.Add(a, uint32(t+24)))
	cs = *(*int32)(unsafe.Add(a, uint32(t+20)))
	if c != 0 {
		goto ak
	}
	ct = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	U = Fn3603(m, 1, ct)
	a = m.M
	if U != 0 {
		goto al
	}
	u = 0
f:
	if u != 0 {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
am:
	cH = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	e = Fn4698(m, cH, 36)
	a = m.M
	if e != 0 {
		goto an
	}
	E = 0
ao:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = E
	if E == 0 {
		goto ap
	}
	cI = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if cI == 0 {
		Z = E
		goto c
	}
ap:
	bg = 0
	cJ = *(*int32)(unsafe.Add(a, _consts[0]))
	bh = *(*int32)(unsafe.Add(a, uint32(cJ+88)))
	if bh == bg {
		bi = bg
		goto aq
	}
	cK = *(*int32)(unsafe.Add(a, uint32(bh+4)))
	bi = cK
aq:
	if bi != 0 {
		goto ar
	}
	cL = *(*int32)(unsafe.Add(a, uint32(f)+12))
	Z = cL
	goto c
ak:
	cv = *(*int32)(unsafe.Add(a, uint32(c)))
	cw = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	j = Fn3603(m, cv+1, cw)
	a = m.M
	if j != 0 {
		goto as
	}
	u = 0
	goto f
al:
	cu = *(*int32)(unsafe.Add(a, uint32(U+4)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = G
	u = U
	goto f
as:
	cx = *(*int32)(unsafe.Add(a, uint32(j+4)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = G
	V = *(*int32)(unsafe.Add(a, uint32(j)))
	if V < 2 {
		goto t
	}
	if V == 2 {
		bd = 1
		goto at
	}
	a9 = V + -1
	k = 4
	W = 0
au:
	X = 4
	ba = j + X
	cy = *(*int32)(unsafe.Add(a, uint32(ba)))
	bb = c + X
	cz = *(*int32)(unsafe.Add(a, uint32(bb)))
	cA = *(*int32)(unsafe.Add(a, uint32(cz+k+-4)))
	*(*int32)(unsafe.Add(a, uint32(cy+k))) = cA
	cB = *(*int32)(unsafe.Add(a, uint32(ba)))
	cC = *(*int32)(unsafe.Add(a, uint32(bb)))
	cD = *(*int32)(unsafe.Add(a, uint32(cC+k)))
	*(*int32)(unsafe.Add(a, uint32(cB+k+X))) = cD
	bc = W + 2
	if a9&-2 != bc {
		k = k + 8
		W = bc
		goto au
	}
	if a9&1 == 0 {
		goto t
	}
	bd = W + 3
at:
	be = 4
	cE = *(*int32)(unsafe.Add(a, uint32(j+be)))
	bf = bd << 2
	cF = *(*int32)(unsafe.Add(a, uint32(c+be)))
	cG = *(*int32)(unsafe.Add(a, uint32(cF+bf+-4)))
	*(*int32)(unsafe.Add(a, uint32(cE+bf))) = cG
t:
	u = j
	goto f
an:
	*(*int32)(unsafe.Add(a, uint32(e))) = 1
	*(*int32)(unsafe.Add(a, uint32(e+32))) = cr
	*(*int32)(unsafe.Add(a, uint32(e+28))) = cs
	*(*int32)(unsafe.Add(a, uint32(e+24))) = bM
	*(*int32)(unsafe.Add(a, uint32(e+20))) = bN
	*(*int32)(unsafe.Add(a, uint32(e+8))) = u
	*(*int32)(unsafe.Add(a, uint32(e+4))) = 2
	E = e
	goto ao
ar:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	bj = l0 + 88
	cM = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = cM + -1
	h = 0
	goto a
H:
	bm = Fn259(m, l0)
	a = m.M
	if bm != 0 {
		Y = bm
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = p
	Y = 0
av:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = Y
	Z = Y
	goto c
F:
	bn = 4
	*(*int32)(unsafe.Add(a, uint32(l+bn))) = Z
	cV = *(*int32)(unsafe.Add(a, uint32(l0+bn)))
	bo = cV + p<<2
	cW = *(*int32)(unsafe.Add(a, uint32(bo)))
	bp = 28
	cX = *(*int32)(unsafe.Add(a, uint32(cW+bp)))
	*(*int32)(unsafe.Add(a, uint32(l+12))) = cX
	*(*int32)(unsafe.Add(a, uint32(l))) = 1120
	bq = 8
	cY = *(*int32)(unsafe.Add(a, uint32(l0+bq)))
	*(*int32)(unsafe.Add(a, uint32(l+bq))) = cY
	cZ = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(cZ+bp))) = l
	goto G
}
func Fn259(m *base.Module, l0 int32) int32 {
	a := m.M
	var bs, f, aa, ab, n, v, ac, ad, bt, ae, af, ag, ah, bu, bv, ai int32
	var bw, aj, ak, bx, by, bz, al, bA, bB, am, o, bC, an, bD, bE, ao int32
	var F, ap, bF, p, bG, bH, aq, bI, bJ, ar, bK, bL, as, bM, bN, G int32
	var at, au, q, w, av, aw, bO, ax, ay, az, aA, bP, bQ, bR, aB, bS int32
	var bT, H, bU, I, x, aC, d, b, J, K, r, aD, s, y, aE, aF int32
	var bV, aG, aH, aI, aJ, bW, bX, aK, bY, bZ, b0, L, b1, aL, b2, aM int32
	var aN, aO, b3, aP, b4, aQ, b5, aR, aS, b6, b7, b8, aT, N, aU, aV int32
	var b9, ca, cb, O, cc, P, i, cd, c, aW, g, aX, z, A, ce, B int32
	var cf, cg, ch, ci, aY, cj, ck, aZ, cl, Q, a0, C, a1, a2, cm, cn int32
	var a3, D, co, a4, a5, R, cp, S, a6, T, a7, a8, t, cq, cr, cs int32
	var ct, U, cu, cv, cw, j, cx, V, a9, k, W, X, ba, cy, bb, cz int32
	var cA, cB, cC, cD, bc, bd, be, cE, bf, cF, cG, u, cH, e, E, cI int32
	var bg, cJ, bh, cK, bi, cL, bj, cM, cN, cO, cP, cQ, bk, cR, cS, bl int32
	var cT, bm, Y, Z, cU, l, bn, cV, bo, cW, bp, cX, bq, cY, cZ, br int32
	var c0, c1, h int32
	_, _, _, _, _, _ = bT, cb, cc, cd, cO, cQ
	bs = m.G0
	f = bs - 16
	m.G0 = f
	aa = l0 + 88
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = ab + 1
	if ab == 4000 {
		goto g
	}
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	if n != 0 {
		goto u
	}
	Fn4734(m, 16797950, 17037819)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	bv = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bv == 0 {
		goto v
	}
	ai = l0 + 88
	bw = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = bw + -1
	h = 0
a:
	m.G0 = f + 16
	return h
g:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	bu = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4116(m, bu, 16915269)
	a = m.M
	goto h
u:
	v = m.G0
	ac = *(*int32)(unsafe.Add(a, uint32(n+788)))
	ad = 8192
	if uint32(ac+ad) < uint32(v) {
		ah = 0
		goto w
	}
	bt = *(*int32)(unsafe.Add(a, uint32(n+792)))
	if bt != 0 {
		af = 1
		ag = ac
		goto x
	}
	Fn3722(m, n)
	a = m.M
	ae = *(*int32)(unsafe.Add(a, uint32(n+788)))
	af = base.B2i32(uint32(v) <= uint32(ae+ad))
	ag = ae
x:
	ah = af & base.B2i32(uint32(ag+-16384) <= uint32(v))
w:
	m.G0 = v
	if ah == 0 {
		goto h
	}
	goto g
v:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 0
	aj = 12
	ak = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	bx = *(*int32)(unsafe.Add(a, uint32(l0+aj)))
	if ak != bx {
		al = ak
		goto y
	}
	by = Fn64(m, l0)
	a = m.M
	if by < 0 {
		goto z
	}
	bz = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	al = bz
y:
	bA = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	bB = *(*int32)(unsafe.Add(a, uint32(bA+al<<2)))
	am = *(*int32)(unsafe.Add(a, uint32(bB+28)))
	if am == 0 {
		goto i
	}
	o = am
A:
	bC = *(*int32)(unsafe.Add(a, uint32(o)))
	if bC != 1121 {
		goto B
	}
	an = 8
	bD = *(*int32)(unsafe.Add(a, uint32(o+an)))
	*(*int32)(unsafe.Add(a, uint32(l0+an))) = bD
	bE = *(*int32)(unsafe.Add(a, uint32(o+4)))
	*(*int32)(unsafe.Add(a, uint32(f+aj))) = bE
	F = 1
j:
	if F == 0 {
		goto C
	}
	ap = l0 + 88
	bF = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = bF + -1
D:
	c1 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	h = c1
	goto a
C:
	p = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	bG = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if p != bG {
		goto k
	}
	bH = Fn64(m, l0)
	a = m.M
	if -1 < bH {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	aq = l0 + 88
	bI = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = bI + -1
	h = 0
	goto a
z:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	F = -1
	goto j
i:
	F = 0
	goto j
B:
	ao = *(*int32)(unsafe.Add(a, uint32(o+12)))
	if ao != 0 {
		o = ao
		goto A
	}
	goto i
k:
	bJ = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bJ != 0 {
		ar = l0 + 88
		bK = *(*int32)(unsafe.Add(a, uint32(ar)))
		*(*int32)(unsafe.Add(a, uint32(ar))) = bK + -1
		h = 0
		goto a
	}
	bL = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	as = *(*int32)(unsafe.Add(a, uint32(bL+p<<2)))
	bM = *(*int32)(unsafe.Add(a, uint32(as+16)))
	bN = *(*int32)(unsafe.Add(a, uint32(as+12)))
	G = Fn232(m, l0)
	a = m.M
	if G == 0 {
		goto l
	}
	at = l0 + 88
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(at))) = au + 1
	if au == 4000 {
		goto m
	}
	q = *(*int32)(unsafe.Add(a, _consts[0]))
	if q != 0 {
		goto E
	}
	Fn4734(m, 16797950, 17037819)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	cU = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	l = Fn4698(m, cU, 16)
	a = m.M
	if l != 0 {
		goto F
	}
G:
	br = l0 + 88
	c0 = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(br))) = c0 + -1
	goto D
l:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = p
	cS = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if cS == 0 {
		goto H
	}
	bl = l0 + 88
	cT = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = cT + -1
	h = 0
	goto a
n:
	bQ = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bQ != 0 {
		goto b
	}
	bR = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	aB = Fn2362(m, 4)
	a = m.M
	if aB != 0 {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	bS = *(*int32)(unsafe.Add(a, _consts[0]))
	bT = Fn1132(m, bS)
	a = m.M
b:
	bk = l0 + 88
	cR = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = cR + -1
	goto l
m:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	bP = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4116(m, bP, 16915269)
	a = m.M
	goto n
E:
	w = m.G0
	av = *(*int32)(unsafe.Add(a, uint32(q+788)))
	aw = 8192
	if uint32(av+aw) < uint32(w) {
		aA = 0
		goto J
	}
	bO = *(*int32)(unsafe.Add(a, uint32(q+792)))
	if bO != 0 {
		ay = 1
		az = av
		goto K
	}
	Fn3722(m, q)
	a = m.M
	ax = *(*int32)(unsafe.Add(a, uint32(q+788)))
	ay = base.B2i32(uint32(w) <= uint32(ax+aw))
	az = ax
K:
	aA = ay & base.B2i32(uint32(az+-16384) <= uint32(w))
J:
	m.G0 = w
	if aA == 0 {
		goto n
	}
	goto m
I:
	H = l0 + 60
	bU = *(*int32)(unsafe.Add(a, uint32(H)))
	if bU != 0 {
		goto b
	}
	I = 0
	x = l0 + 88
	aC = bR
	d = aB
	b = I
	J = I
	K = I
	r = 1
L:
	aD = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(x))) = aD + 1
	if aD == 4000 {
		goto o
	}
	s = *(*int32)(unsafe.Add(a, _consts[0]))
	if s != 0 {
		goto M
	}
	Fn4734(m, 16797950, 17037819)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
N:
	Fn2365(m, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	cP = *(*int32)(unsafe.Add(a, _consts[0]))
	cQ = Fn1132(m, cP)
	a = m.M
	goto b
O:
	Fn2365(m, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	cN = *(*int32)(unsafe.Add(a, _consts[0]))
	cO = Fn1132(m, cN)
	a = m.M
	goto b
P:
	ca = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if uint32(b) < 1073741825 {
		goto Q
	}
	cb = Fn4137(m)
	a = m.M
	c = 0
d:
	if c == 0 {
		goto N
	}
	if b < 1 {
		goto p
	}
	if uint32(b) < 4 {
		a0 = 0
		goto R
	}
	aW = 0
	g = aW
	aX = aW
S:
	z = 4
	A = c + z
	ce = *(*int32)(unsafe.Add(a, uint32(A)))
	B = d + g
	cf = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(ce+g))) = cf
	cg = *(*int32)(unsafe.Add(a, uint32(A)))
	ch = *(*int32)(unsafe.Add(a, uint32(B+z)))
	*(*int32)(unsafe.Add(a, uint32(cg+g+z))) = ch
	ci = *(*int32)(unsafe.Add(a, uint32(A)))
	aY = 8
	cj = *(*int32)(unsafe.Add(a, uint32(B+aY)))
	*(*int32)(unsafe.Add(a, uint32(ci+g+aY))) = cj
	ck = *(*int32)(unsafe.Add(a, uint32(A)))
	aZ = 12
	cl = *(*int32)(unsafe.Add(a, uint32(B+aZ)))
	*(*int32)(unsafe.Add(a, uint32(ck+g+aZ))) = cl
	Q = aX + z
	if b&2147483644 != Q {
		g = g + 16
		aX = Q
		goto S
	}
	if b&3 == 0 {
		goto p
	}
	a0 = Q
R:
	C = a0 << 2
	a1 = K & 3
T:
	a2 = 4
	cm = *(*int32)(unsafe.Add(a, uint32(c+a2)))
	cn = *(*int32)(unsafe.Add(a, uint32(d+C)))
	*(*int32)(unsafe.Add(a, uint32(cm+C))) = cn
	a3 = a1 + -1
	if a3 != 0 {
		C = C + a2
		a1 = a3
		goto T
	}
p:
	Fn2365(m, d)
	a = m.M
	D = l0 + 88
	co = *(*int32)(unsafe.Add(a, uint32(D)))
	a4 = -1
	*(*int32)(unsafe.Add(a, uint32(D))) = co + a4
	a5 = 0
	R = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if R+a4 < a5 {
		t = a5
		goto q
	}
	cp = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	S = R<<2 + cp + -4
	a6 = R
U:
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	a7 = *(*int32)(unsafe.Add(a, uint32(T)))
	if uint32(a7+-4) < 3 {
		goto V
	}
	if a7 != 0 {
		t = T
		goto q
	}
V:
	a8 = a6 + -1
	if 0 < a8 {
		S = S + -4
		a6 = a8
		goto U
	}
	t = T
q:
	if t != 0 {
		goto W
	}
	cq = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(D))) = cq + -1
	h = 0
	goto a
r:
	bX = *(*int32)(unsafe.Add(a, uint32(H)))
	if bX != 0 {
		goto e
	}
	aK = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	bY = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if aK != bY {
		L = aK
		goto X
	}
	bZ = Fn64(m, l0)
	a = m.M
	if bZ < 0 {
		goto Y
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	L = b0
X:
	b1 = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	aL = *(*int32)(unsafe.Add(a, uint32(b1+L<<2)))
	b2 = *(*int32)(unsafe.Add(a, uint32(aL)))
	if b2 != 590 {
		aM = 0
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = L + 1
	aM = aL
Z:
	aN = aM
aa:
	if aN == 0 {
		goto e
	}
	aO = Fn232(m, l0)
	a = m.M
	if aO == 0 {
		goto e
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(H)))
	if b3 == 0 {
		goto s
	}
	aP = 0
	b4 = *(*int32)(unsafe.Add(a, _consts[0]))
	aQ = *(*int32)(unsafe.Add(a, uint32(b4+88)))
	if aQ == aP {
		aR = aP
		goto ab
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(aQ+4)))
	aR = b5
ab:
	if aR == 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
e:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = aC
	aS = l0 + 88
	b6 = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = b6 + -1
	if b == 0 {
		goto ac
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if b7 == 0 {
		goto P
	}
ac:
	Fn2365(m, d)
	a = m.M
	goto b
o:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	bW = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4116(m, bW, 16915269)
	a = m.M
	goto r
M:
	y = m.G0
	aE = *(*int32)(unsafe.Add(a, uint32(s+788)))
	aF = 8192
	if uint32(aE+aF) < uint32(y) {
		aJ = 0
		goto ad
	}
	bV = *(*int32)(unsafe.Add(a, uint32(s+792)))
	if bV != 0 {
		aH = 1
		aI = aE
		goto ae
	}
	Fn3722(m, s)
	a = m.M
	aG = *(*int32)(unsafe.Add(a, uint32(s+788)))
	aH = base.B2i32(uint32(y) <= uint32(aG+aF))
	aI = aG
ae:
	aJ = aH & base.B2i32(uint32(aI+-16384) <= uint32(y))
ad:
	m.G0 = y
	if aJ == 0 {
		goto r
	}
	goto o
s:
	b8 = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(x))) = b8 + -1
	if b != r {
		N = d
		aU = r
		goto af
	}
	aT = Fn2364(m, d, r<<3)
	a = m.M
	if aT == 0 {
		goto O
	}
	N = aT
	aU = r << 1
af:
	*(*int32)(unsafe.Add(a, uint32(N+J))) = aO
	aV = 1
	b9 = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	aC = b9
	d = N
	b = b + aV
	J = J + 4
	K = K + aV
	r = aU
	goto L
Y:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	aN = 0
	goto aa
Q:
	if b != 0 {
		goto ag
	}
	O = 0
ah:
	if !(uint32(O) < 4294967284) {
		cc = Fn4137(m)
		a = m.M
		c = 0
		goto d
	}
	P = O + 12
	i = Fn4698(m, ca, P)
	a = m.M
	if i != 0 {
		goto ai
	}
	cd = Fn4137(m)
	a = m.M
	c = 0
	goto d
ag:
	O = b<<2 + -4
	goto ah
ai:
	if P == 0 {
		goto aj
	}
	base.MemoryFill(m, i, int32(0), P)
aj:
	*(*int32)(unsafe.Add(a, uint32(i+4))) = i + 8
	*(*int32)(unsafe.Add(a, uint32(i))) = b
	c = i
	goto d
W:
	cr = *(*int32)(unsafe.Add(a, uint32(t+24)))
	cs = *(*int32)(unsafe.Add(a, uint32(t+20)))
	if c != 0 {
		goto ak
	}
	ct = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	U = Fn3603(m, 1, ct)
	a = m.M
	if U != 0 {
		goto al
	}
	u = 0
f:
	if u != 0 {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
am:
	cH = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	e = Fn4698(m, cH, 36)
	a = m.M
	if e != 0 {
		goto an
	}
	E = 0
ao:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = E
	if E == 0 {
		goto ap
	}
	cI = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if cI == 0 {
		Z = E
		goto c
	}
ap:
	bg = 0
	cJ = *(*int32)(unsafe.Add(a, _consts[0]))
	bh = *(*int32)(unsafe.Add(a, uint32(cJ+88)))
	if bh == bg {
		bi = bg
		goto aq
	}
	cK = *(*int32)(unsafe.Add(a, uint32(bh+4)))
	bi = cK
aq:
	if bi != 0 {
		goto ar
	}
	cL = *(*int32)(unsafe.Add(a, uint32(f)+12))
	Z = cL
	goto c
ak:
	cv = *(*int32)(unsafe.Add(a, uint32(c)))
	cw = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	j = Fn3603(m, cv+1, cw)
	a = m.M
	if j != 0 {
		goto as
	}
	u = 0
	goto f
al:
	cu = *(*int32)(unsafe.Add(a, uint32(U+4)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = G
	u = U
	goto f
as:
	cx = *(*int32)(unsafe.Add(a, uint32(j+4)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = G
	V = *(*int32)(unsafe.Add(a, uint32(j)))
	if V < 2 {
		goto t
	}
	if V == 2 {
		bd = 1
		goto at
	}
	a9 = V + -1
	k = 4
	W = 0
au:
	X = 4
	ba = j + X
	cy = *(*int32)(unsafe.Add(a, uint32(ba)))
	bb = c + X
	cz = *(*int32)(unsafe.Add(a, uint32(bb)))
	cA = *(*int32)(unsafe.Add(a, uint32(cz+k+-4)))
	*(*int32)(unsafe.Add(a, uint32(cy+k))) = cA
	cB = *(*int32)(unsafe.Add(a, uint32(ba)))
	cC = *(*int32)(unsafe.Add(a, uint32(bb)))
	cD = *(*int32)(unsafe.Add(a, uint32(cC+k)))
	*(*int32)(unsafe.Add(a, uint32(cB+k+X))) = cD
	bc = W + 2
	if a9&-2 != bc {
		k = k + 8
		W = bc
		goto au
	}
	if a9&1 == 0 {
		goto t
	}
	bd = W + 3
at:
	be = 4
	cE = *(*int32)(unsafe.Add(a, uint32(j+be)))
	bf = bd << 2
	cF = *(*int32)(unsafe.Add(a, uint32(c+be)))
	cG = *(*int32)(unsafe.Add(a, uint32(cF+bf+-4)))
	*(*int32)(unsafe.Add(a, uint32(cE+bf))) = cG
t:
	u = j
	goto f
an:
	*(*int32)(unsafe.Add(a, uint32(e))) = 1
	*(*int32)(unsafe.Add(a, uint32(e+32))) = cr
	*(*int32)(unsafe.Add(a, uint32(e+28))) = cs
	*(*int32)(unsafe.Add(a, uint32(e+24))) = bM
	*(*int32)(unsafe.Add(a, uint32(e+20))) = bN
	*(*int32)(unsafe.Add(a, uint32(e+8))) = u
	*(*int32)(unsafe.Add(a, uint32(e+4))) = 1
	E = e
	goto ao
ar:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	bj = l0 + 88
	cM = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = cM + -1
	h = 0
	goto a
H:
	bm = Fn232(m, l0)
	a = m.M
	if bm != 0 {
		Y = bm
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = p
	Y = 0
av:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = Y
	Z = Y
	goto c
F:
	bn = 4
	*(*int32)(unsafe.Add(a, uint32(l+bn))) = Z
	cV = *(*int32)(unsafe.Add(a, uint32(l0+bn)))
	bo = cV + p<<2
	cW = *(*int32)(unsafe.Add(a, uint32(bo)))
	bp = 28
	cX = *(*int32)(unsafe.Add(a, uint32(cW+bp)))
	*(*int32)(unsafe.Add(a, uint32(l+12))) = cX
	*(*int32)(unsafe.Add(a, uint32(l))) = 1121
	bq = 8
	cY = *(*int32)(unsafe.Add(a, uint32(l0+bq)))
	*(*int32)(unsafe.Add(a, uint32(l+bq))) = cY
	cZ = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(cZ+bp))) = l
	goto G
}
func Fn328(m *base.Module, l0 int32) int32 {
	a := m.M
	var cg, d, U, V, g, k, W, X, ch, Y, Z, aa, ab, ci, cj, l int32
	var ck, ac, cl, cm, r, cn, ad, co, cp, cq, ae, s, h, n, af, ag int32
	var cr, ah, ai, aj, ak, cs, al, am, ct, an, f, cu, cv, cw, t, cx int32
	var ao, cy, ap, aq, o, ar, cz, cA, cB, u, cC, as, cD, at, au, v int32
	var av, cE, aw, cF, cG, cH, ax, ay, cI, w, az, aA, aB, aC, cJ, aD int32
	var cK, aE, cL, aF, aG, aH, cM, aI, aJ, cN, aK, cO, cP, cQ, x, cR int32
	var aL, cS, aM, aN, cT, aO, aP, cU, cV, cW, y, cX, aQ, cY, aR, aS int32
	var p, aT, cZ, c0, c1, z, c2, aU, c3, aV, aW, A, aX, c4, aY, c5 int32
	var c6, c7, c8, B, aZ, a0, a1, a2, c9, a3, da, a4, db, a5, a6, a7 int32
	var dc, a8, a9, dd, ba, de, df, dg, C, dh, bb, di, bc, bd, D, be int32
	var dj, dk, dl, E, dm, bf, dn, bg, bh, F, bi, do, dp, bj, dq, bk int32
	var dr, G, bl, bm, bn, bo, ds, bp, dt, bq, du, br, bs, bt, dv, bu int32
	var bv, dw, bw, dx, dy, dz, H, dA, bx, dB, by, bz, dC, bA, bB, dD int32
	var dE, dF, I, dG, bC, dH, bD, bE, J, bF, dI, dJ, dK, K, dL, bG int32
	var dM, bH, bI, L, bJ, dN, dO, bK, dP, bL, dQ, N, bM, bN, bO, bP int32
	var dR, bQ, dS, bR, dT, bS, bT, bU, dU, bV, dV, dW, b, bW, bX, bY int32
	var dX, dY, dZ, O, d0, bZ, d1, b0, b1, P, b2, b3, d2, d3, d4, b4 int32
	var d5, d6, Q, d7, d8, q, b5, d9, ea, b6, R, eb, S, b7, T, b8 int32
	var b9, i, ca, ec, ed, ee, ef, eg, c, j, eh, cb, ei, cc, ej, cd int32
	var e, ek, ce, cf int32
	_, _, _, _ = cJ, c9, ds, dR
	cg = m.G0
	d = cg - 32
	m.G0 = d
	U = l0 + 88
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(U))) = V + 1
	if V == 4000 {
		goto j
	}
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	if g != 0 {
		goto s
	}
	Fn4734(m, 16797950, 17037819)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	cj = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if cj != 0 {
		e = 0
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	ck = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if l != ck {
		r = 0
		goto t
	}
	ac = 0
	cl = Fn64(m, l0)
	a = m.M
	if cl < ac {
		goto u
	}
	cm = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	r = cm
t:
	cn = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	ad = *(*int32)(unsafe.Add(a, uint32(cn+l<<2)))
	co = *(*int32)(unsafe.Add(a, uint32(ad+16)))
	cp = *(*int32)(unsafe.Add(a, uint32(ad+12)))
	cq = *(*int32)(unsafe.Add(a, uint32(l0+92)))
	if cq == 0 {
		bW = r
		goto l
	}
	ae = l0 + 88
	s = *(*int32)(unsafe.Add(a, uint32(ae)))
	if r != 0 {
		ce = 0
		cf = s
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = s + 1
	if s == 4000 {
		goto n
	}
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	if h != 0 {
		goto v
	}
	Fn4734(m, 16797950, 17037819)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	ci = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4116(m, ci, 16915269)
	a = m.M
	goto k
s:
	k = m.G0
	W = *(*int32)(unsafe.Add(a, uint32(g+788)))
	X = 8192
	if uint32(W+X) < uint32(k) {
		ab = 0
		goto w
	}
	ch = *(*int32)(unsafe.Add(a, uint32(g+792)))
	if ch != 0 {
		Z = 1
		aa = W
		goto x
	}
	Fn3722(m, g)
	a = m.M
	Y = *(*int32)(unsafe.Add(a, uint32(g+788)))
	Z = base.B2i32(uint32(k) <= uint32(Y+X))
	aa = Y
x:
	ab = Z & base.B2i32(uint32(aa+-16384) <= uint32(k))
w:
	m.G0 = k
	if ab == 0 {
		goto k
	}
	goto j
m:
	*(*int32)(unsafe.Add(a, uint32(l0+88))) = cf + -1
	m.G0 = d + 32
	return ce
b:
	ek = *(*int32)(unsafe.Add(a, uint32(l0+88)))
	ce = e
	cf = ek
	goto m
u:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	e = ac
	goto b
l:
	bX = 0
	if bW != 0 {
		e = bX
		goto b
	}
	bY = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	dX = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if bY != dX {
		O = bY
		goto y
	}
	dY = Fn64(m, l0)
	a = m.M
	if dY < 0 {
		goto z
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	O = dZ
y:
	d0 = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	bZ = *(*int32)(unsafe.Add(a, uint32(d0+O<<2)))
	d1 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if d1 != 638 {
		b0 = 0
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = O + 1
	b0 = bZ
A:
	b1 = b0
B:
	if b1 == 0 {
		goto h
	}
	P = Fn165(m, l0)
	a = m.M
	if P == 0 {
		goto h
	}
	b2 = l0 + 88
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = b3 + 1
	if b3 == 4000 {
		goto C
	}
	d2 = Fn4805(m)
	a = m.M
	d3 = Fn3721(m, d2, 1)
	a = m.M
	if d3 == 0 {
		goto D
	}
C:
	Fn95(m, l0)
	a = m.M
D:
	d4 = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if d4 != 0 {
		q = 0
		goto i
	}
	b4 = l0 + 8
	d5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	d6 = Fn70(m, l0, 12)
	a = m.M
	if d6 == 0 {
		goto o
	}
	Q = Fn165(m, l0)
	a = m.M
	if Q == 0 {
		goto o
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if d7 == 0 {
		q = Q
		goto i
	}
	d8 = Fn4117(m)
	a = m.M
	if d8 == 0 {
		q = Q
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
E:
	q = 0
i:
	b5 = l0 + 88
	d9 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = d9 + -1
	ea = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if ea != 0 {
		goto h
	}
	b6 = 0
	R = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if R+-1 < b6 {
		i = b6
		goto p
	}
	eb = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	S = R<<2 + eb + -4
	b7 = R
F:
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	b8 = *(*int32)(unsafe.Add(a, uint32(T)))
	if uint32(b8+-4) < 3 {
		goto G
	}
	if b8 != 0 {
		i = T
		goto p
	}
G:
	b9 = b7 + -1
	if 0 < b9 {
		S = S + -4
		b7 = b9
		goto F
	}
	i = T
p:
	if i == 0 {
		e = bX
		goto b
	}
	ca = 20
	ec = *(*int32)(unsafe.Add(a, uint32(i+ca)))
	ed = *(*int32)(unsafe.Add(a, uint32(i+24)))
	ee = *(*int32)(unsafe.Add(a, uint32(l0+ca)))
	if P != 0 {
		goto H
	}
	ef = 0
	eg = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4116(m, eg, 16789694)
	a = m.M
	j = ef
q:
	if j == 0 {
		goto I
	}
	eh = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if eh == 0 {
		e = j
		goto b
	}
I:
	cb = 0
	ei = *(*int32)(unsafe.Add(a, _consts[0]))
	cc = *(*int32)(unsafe.Add(a, uint32(ei+88)))
	if cc == cb {
		cd = cb
		goto J
	}
	ej = *(*int32)(unsafe.Add(a, uint32(cc+4)))
	cd = ej
J:
	if cd == 0 {
		e = j
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
K:
	e = 0
	goto b
r:
	al = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if al == 0 {
		goto L
	}
	am = l0 + 88
	ct = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(am))) = ct + -1
	b = al
a:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = l
	bW = b
	goto l
n:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	cs = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4116(m, cs, 16915269)
	a = m.M
	goto r
v:
	n = m.G0
	af = *(*int32)(unsafe.Add(a, uint32(h+788)))
	ag = 8192
	if uint32(af+ag) < uint32(n) {
		ak = 0
		goto M
	}
	cr = *(*int32)(unsafe.Add(a, uint32(h+792)))
	if cr != 0 {
		ai = 1
		aj = af
		goto N
	}
	Fn3722(m, h)
	a = m.M
	ah = *(*int32)(unsafe.Add(a, uint32(h+788)))
	ai = base.B2i32(uint32(n) <= uint32(ah+ag))
	aj = ah
N:
	ak = ai & base.B2i32(uint32(aj+-16384) <= uint32(n))
M:
	m.G0 = n
	if ak == 0 {
		goto r
	}
	goto n
L:
	an = l0 + 8
	f = *(*int32)(unsafe.Add(a, uint32(an)))
	cu = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if f != cu {
		t = f
		goto O
	}
	cv = Fn64(m, l0)
	a = m.M
	if cv < 0 {
		goto P
	}
	cw = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	t = cw
O:
	cx = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	ao = *(*int32)(unsafe.Add(a, uint32(cx+t<<2)))
	cy = *(*int32)(unsafe.Add(a, uint32(ao)))
	if cy != 638 {
		ap = 0
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = t + 1
	ap = ao
Q:
	aq = ap
R:
	if aq == 0 {
		goto e
	}
	o = Fn165(m, l0)
	a = m.M
	if o == 0 {
		goto e
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	cz = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if ar != cz {
		u = ar
		goto S
	}
	cA = Fn64(m, l0)
	a = m.M
	if cA < 0 {
		goto T
	}
	cB = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	u = cB
S:
	cC = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	as = *(*int32)(unsafe.Add(a, uint32(cC+u<<2)))
	cD = *(*int32)(unsafe.Add(a, uint32(as)))
	if cD != 22 {
		at = 0
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = u + 1
	at = as
U:
	au = at
V:
	if au == 0 {
		goto e
	}
	v = Fn165(m, l0)
	a = m.M
	if v == 0 {
		goto e
	}
	av = *(*int32)(unsafe.Add(a, uint32(v+32)))
	cE = *(*int32)(unsafe.Add(a, uint32(v+28)))
	aw = *(*int32)(unsafe.Add(a, uint32(o+24)))
	cF = *(*int32)(unsafe.Add(a, uint32(o+20)))
	cG = *(*int32)(unsafe.Add(a, _consts[3]))
	cH = Fn142(m, o)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = cH
	ax = 16
	ay = d + ax
	cI = m.G0
	w = cI - ax
	m.G0 = w
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = ay
	az = -5
	if aw == az {
		goto W
	}
	aA = aw + 1
X:
	aB = -5
	if av == aB {
		goto Y
	}
	aC = av + 1
Z:
	cJ = Fn89(m, l0, cG, cF, aA, cE, aC, 16996576, ay)
	a = m.M
	m.G0 = w + 16
	aD = 0
	cK = *(*int32)(unsafe.Add(a, _consts[0]))
	aE = *(*int32)(unsafe.Add(a, uint32(cK+88)))
	if aE == aD {
		aF = aD
		goto aa
	}
	cL = *(*int32)(unsafe.Add(a, uint32(aE+4)))
	aF = cL
aa:
	if aF != 0 {
		aG = 1
		*(*int32)(unsafe.Add(a, uint32(l0+60))) = aG
		aH = l0 + 88
		cM = *(*int32)(unsafe.Add(a, uint32(aH)))
		*(*int32)(unsafe.Add(a, uint32(aH))) = cM + -1
		b = aG
		goto a
	}
f:
	bV = l0 + 88
	dV = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = dV + -1
	dW = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	b = dW
	goto a
e:
	*(*int32)(unsafe.Add(a, uint32(an))) = f
	aI = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aI == 0 {
		goto ab
	}
	aJ = l0 + 88
	cN = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = cN + -1
	b = aI
	goto a
P:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	aq = 0
	goto R
T:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	au = 0
	goto V
W:
	aA = az
	goto X
Y:
	aC = aB
	goto Z
ab:
	aK = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	cO = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if aK != cO {
		x = aK
		goto ac
	}
	cP = Fn64(m, l0)
	a = m.M
	if cP < 0 {
		goto ad
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	x = cQ
ac:
	cR = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	aL = *(*int32)(unsafe.Add(a, uint32(cR+x<<2)))
	cS = *(*int32)(unsafe.Add(a, uint32(aL)))
	if cS != 638 {
		aM = 0
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = x + 1
	aM = aL
ae:
	aN = aM
af:
	if aN == 0 {
		goto c
	}
	cT = Fn165(m, l0)
	a = m.M
	if cT == 0 {
		goto c
	}
	aO = 12
	aP = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	cU = *(*int32)(unsafe.Add(a, uint32(l0+aO)))
	if aP != cU {
		y = aP
		goto ag
	}
	cV = Fn64(m, l0)
	a = m.M
	if cV < 0 {
		goto ah
	}
	cW = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	y = cW
ag:
	cX = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	aQ = *(*int32)(unsafe.Add(a, uint32(cX+y<<2)))
	cY = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if cY != aO {
		aR = 0
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = y + 1
	aR = aQ
ai:
	aS = aR
aj:
	if aS == 0 {
		goto c
	}
	p = Fn165(m, l0)
	a = m.M
	if p == 0 {
		goto c
	}
	aT = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	cZ = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if aT != cZ {
		z = aT
		goto ak
	}
	c0 = Fn64(m, l0)
	a = m.M
	if c0 < 0 {
		goto al
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	z = c1
ak:
	c2 = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	aU = *(*int32)(unsafe.Add(a, uint32(c2+z<<2)))
	c3 = *(*int32)(unsafe.Add(a, uint32(aU)))
	if c3 != 22 {
		aV = 0
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = z + 1
	aV = aU
am:
	aW = aV
an:
	if aW == 0 {
		goto c
	}
	A = Fn165(m, l0)
	a = m.M
	if A == 0 {
		goto c
	}
	aX = *(*int32)(unsafe.Add(a, uint32(A+32)))
	c4 = *(*int32)(unsafe.Add(a, uint32(A+28)))
	aY = *(*int32)(unsafe.Add(a, uint32(p+24)))
	c5 = *(*int32)(unsafe.Add(a, uint32(p+20)))
	c6 = *(*int32)(unsafe.Add(a, _consts[3]))
	c7 = Fn142(m, p)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d))) = c7
	c8 = m.G0
	B = c8 - 16
	m.G0 = B
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = d
	aZ = -5
	if aY == aZ {
		goto ao
	}
	a0 = aY + 1
ap:
	a1 = -5
	if aX == a1 {
		goto aq
	}
	a2 = aX + 1
ar:
	c9 = Fn89(m, l0, c6, c5, a0, c4, a2, 16996576, d)
	a = m.M
	m.G0 = B + 16
	a3 = 0
	da = *(*int32)(unsafe.Add(a, _consts[0]))
	a4 = *(*int32)(unsafe.Add(a, uint32(da+88)))
	if a4 == a3 {
		a5 = a3
		goto as
	}
	db = *(*int32)(unsafe.Add(a, uint32(a4+4)))
	a5 = db
as:
	if a5 == 0 {
		goto f
	}
	a6 = 1
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = a6
	a7 = l0 + 88
	dc = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = dc + -1
	b = a6
	goto a
c:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = f
	a8 = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if a8 == 0 {
		goto at
	}
	a9 = l0 + 88
	dd = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = dd + -1
	b = a8
	goto a
ad:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	aN = 0
	goto af
ah:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	aS = 0
	goto aj
al:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	aW = 0
	goto an
ao:
	a0 = aZ
	goto ap
aq:
	a2 = a1
	goto ar
at:
	ba = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	de = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if ba != de {
		C = ba
		goto au
	}
	df = Fn64(m, l0)
	a = m.M
	if df < 0 {
		goto av
	}
	dg = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	C = dg
au:
	dh = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	bb = *(*int32)(unsafe.Add(a, uint32(dh+C<<2)))
	di = *(*int32)(unsafe.Add(a, uint32(bb)))
	if di != 638 {
		bc = 0
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = C + 1
	bc = bb
aw:
	bd = bc
ax:
	if bd == 0 {
		goto g
	}
	D = Fn165(m, l0)
	a = m.M
	if D == 0 {
		goto g
	}
	be = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	dj = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if be != dj {
		E = be
		goto ay
	}
	dk = Fn64(m, l0)
	a = m.M
	if dk < 0 {
		goto az
	}
	dl = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	E = dl
ay:
	dm = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	bf = *(*int32)(unsafe.Add(a, uint32(dm+E<<2)))
	dn = *(*int32)(unsafe.Add(a, uint32(bf)))
	if dn != 53 {
		bg = 0
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = E + 1
	bg = bf
aA:
	bh = bg
aB:
	if bh == 0 {
		goto g
	}
	F = Fn165(m, l0)
	a = m.M
	if F == 0 {
		goto g
	}
	bi = 0
	do = *(*int32)(unsafe.Add(a, _consts[3]))
	dp = *(*int32)(unsafe.Add(a, uint32(D+20)))
	bj = *(*int32)(unsafe.Add(a, uint32(D+24)))
	dq = *(*int32)(unsafe.Add(a, uint32(F+28)))
	bk = *(*int32)(unsafe.Add(a, uint32(F+32)))
	dr = m.G0
	G = dr - 16
	m.G0 = G
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = bi
	bl = -5
	if bj == bl {
		goto aC
	}
	bm = bj + 1
aD:
	bn = -5
	if bk == bn {
		goto aE
	}
	bo = bk + 1
aF:
	ds = Fn89(m, l0, do, dp, bm, dq, bo, 16916364, bi)
	a = m.M
	m.G0 = G + 16
	bp = 0
	dt = *(*int32)(unsafe.Add(a, _consts[0]))
	bq = *(*int32)(unsafe.Add(a, uint32(dt+88)))
	if bq == bp {
		br = bp
		goto aG
	}
	du = *(*int32)(unsafe.Add(a, uint32(bq+4)))
	br = du
aG:
	if br == 0 {
		goto f
	}
	bs = 1
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = bs
	bt = l0 + 88
	dv = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = dv + -1
	b = bs
	goto a
g:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = f
	bu = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bu == 0 {
		goto aH
	}
	bv = l0 + 88
	dw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = dw + -1
	b = bu
	goto a
av:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	bd = 0
	goto ax
az:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	bh = 0
	goto aB
aC:
	bm = bl
	goto aD
aE:
	bo = bn
	goto aF
aH:
	bw = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	dx = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if bw != dx {
		H = bw
		goto aI
	}
	dy = Fn64(m, l0)
	a = m.M
	if dy < 0 {
		goto aJ
	}
	dz = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	H = dz
aI:
	dA = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	bx = *(*int32)(unsafe.Add(a, uint32(dA+H<<2)))
	dB = *(*int32)(unsafe.Add(a, uint32(bx)))
	if dB != 638 {
		by = 0
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = H + 1
	by = bx
aK:
	bz = by
aL:
	if bz == 0 {
		goto d
	}
	dC = Fn165(m, l0)
	a = m.M
	if dC == 0 {
		goto d
	}
	bA = 12
	bB = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	dD = *(*int32)(unsafe.Add(a, uint32(l0+bA)))
	if bB != dD {
		I = bB
		goto aM
	}
	dE = Fn64(m, l0)
	a = m.M
	if dE < 0 {
		goto aN
	}
	dF = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	I = dF
aM:
	dG = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	bC = *(*int32)(unsafe.Add(a, uint32(dG+I<<2)))
	dH = *(*int32)(unsafe.Add(a, uint32(bC)))
	if dH != bA {
		bD = 0
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = I + 1
	bD = bC
aO:
	bE = bD
aP:
	if bE == 0 {
		goto d
	}
	J = Fn165(m, l0)
	a = m.M
	if J == 0 {
		goto d
	}
	bF = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	dI = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if bF != dI {
		K = bF
		goto aQ
	}
	dJ = Fn64(m, l0)
	a = m.M
	if dJ < 0 {
		goto aR
	}
	dK = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	K = dK
aQ:
	dL = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	bG = *(*int32)(unsafe.Add(a, uint32(dL+K<<2)))
	dM = *(*int32)(unsafe.Add(a, uint32(bG)))
	if dM != 53 {
		bH = 0
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = K + 1
	bH = bG
aS:
	bI = bH
aT:
	if bI == 0 {
		goto d
	}
	L = Fn165(m, l0)
	a = m.M
	if L == 0 {
		goto d
	}
	bJ = 0
	dN = *(*int32)(unsafe.Add(a, _consts[3]))
	dO = *(*int32)(unsafe.Add(a, uint32(J+20)))
	bK = *(*int32)(unsafe.Add(a, uint32(J+24)))
	dP = *(*int32)(unsafe.Add(a, uint32(L+28)))
	bL = *(*int32)(unsafe.Add(a, uint32(L+32)))
	dQ = m.G0
	N = dQ - 16
	m.G0 = N
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = bJ
	bM = -5
	if bK == bM {
		goto aU
	}
	bN = bK + 1
aV:
	bO = -5
	if bL == bO {
		goto aW
	}
	bP = bL + 1
aX:
	dR = Fn89(m, l0, dN, dO, bN, dP, bP, 16916364, bJ)
	a = m.M
	m.G0 = N + 16
	bQ = 0
	dS = *(*int32)(unsafe.Add(a, _consts[0]))
	bR = *(*int32)(unsafe.Add(a, uint32(dS+88)))
	if bR == bQ {
		bS = bQ
		goto aY
	}
	dT = *(*int32)(unsafe.Add(a, uint32(bR+4)))
	bS = dT
aY:
	if bS == 0 {
		goto f
	}
	bT = 1
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = bT
	bU = l0 + 88
	dU = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = dU + -1
	b = bT
	goto a
d:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = f
	goto f
aJ:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	bz = 0
	goto aL
aN:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	bE = 0
	goto aP
aR:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	bI = 0
	goto aT
aU:
	bN = bM
	goto aV
aW:
	bP = bO
	goto aX
h:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = l
	goto K
z:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	b1 = 0
	goto B
o:
	*(*int32)(unsafe.Add(a, uint32(b4))) = d5
	goto E
H:
	c = Fn4698(m, ee, 48)
	a = m.M
	if c == 0 {
		j = 0
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 20
	*(*int32)(unsafe.Add(a, uint32(c+44))) = ed
	*(*int32)(unsafe.Add(a, uint32(c+40))) = ec
	*(*int32)(unsafe.Add(a, uint32(c+36))) = co
	*(*int32)(unsafe.Add(a, uint32(c+32))) = cp
	*(*int32)(unsafe.Add(a, uint32(c+8))) = q
	*(*int32)(unsafe.Add(a, uint32(c+4))) = P
	j = c
	goto q
}
func Fn356(m *base.Module, l0 int32) int32 {
	a := m.M
	var cD, c, ak, al, l, z, am, an, cE, ao, ap, aq, ar, cF, cG, as int32
	var cH, at, au, cI, cJ, cK, av, cL, cM, aw, n, cN, ax, cO, cP, ay int32
	var H, az, cQ, e, cR, cS, aA, cT, cU, aB, cV, cW, aC, I, aD, J int32
	var aE, cX, cY, cZ, K, c0, h, c1, c2, aF, aG, c3, c4, aH, c5, c6 int32
	var c7, c8, aI, o, c9, aJ, aK, p, A, aL, aM, da, aN, aO, aP, aQ int32
	var db, aR, aS, dc, aT, L, dd, de, df, N, dg, aU, dh, aV, aW, O int32
	var di, aX, dj, aY, dk, aZ, dl, a0, a1, dm, dn, a2, a3, do, a4, a5 int32
	var dp, q, a6, a7, dq, dr, ds, a8, dt, du, a9, dv, P, dw, ba, Q int32
	var dx, bb, dy, B, bc, dz, bd, be, R, dA, S, bf, T, bg, bh, r int32
	var bi, dB, bj, bk, dC, dD, dE, dF, dG, d, C, dH, bl, dI, bm, dJ int32
	var bn, bo, dK, s, dL, bp, bq, dM, dN, dO, br, bs, dP, dQ, U, bt int32
	var dR, dS, dT, bu, dU, bv, bw, dV, dW, dX, dY, V, bx, dZ, d0, d1 int32
	var by, d2, bz, bA, d3, bB, d4, d5, bC, bD, d6, bE, d7, bF, d8, d9 int32
	var ea, W, eb, bG, ec, bH, bI, bJ, ed, ee, ef, X, eg, i, eh, ei int32
	var bK, bL, ej, ek, bM, el, em, en, eo, bN, t, ep, u, bO, bP, eq int32
	var er, es, bQ, et, eu, bR, ev, Y, ew, bS, Z, ex, bT, ey, D, bU int32
	var ez, eA, bV, aa, eB, ab, bW, ac, bX, bY, v, bZ, eC, b0, b1, eD int32
	var eE, eF, eG, eH, f, E, eI, b2, eJ, b3, eK, b4, b5, eL, eM, b6 int32
	var eN, b7, eO, eP, eQ, ad, eR, b8, eS, b9, ca, cb, eT, eU, eV, ae int32
	var eW, j, eX, eY, cc, cd, eZ, e0, ce, e1, e2, e3, e4, cf, w, e5 int32
	var x, cg, ch, e6, e7, e8, ci, e9, fa, cj, fb, af, fc, ck, ag, fd int32
	var cl, fe, F, cm, ff, fg, cn, ah, fh, ai, co, aj, cp, cq, y, cr int32
	var fi, cs, ct, fj, fk, fl, fm, fn, g, G, fo, cu, fp, cv, fq, cw int32
	var cx, fr, fs, ft, k, cy, fu, cz, fv, cA, fw, cB, fx, fy, cC, fz int32
	var fA, b int32
	cD = m.G0
	c = cD - 16
	m.G0 = c
	ak = l0 + 88
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = al + 1
	if al == 4000 {
		goto n
	}
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	if l != 0 {
		goto K
	}
	Fn4734(m, 16797950, 17037819)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	cG = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if cG == 0 {
		goto L
	}
	as = l0 + 88
	cH = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(as))) = cH + -1
	b = 0
a:
	m.G0 = c + 16
	return b
n:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	cF = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4116(m, cF, 16915269)
	a = m.M
	goto o
K:
	z = m.G0
	am = *(*int32)(unsafe.Add(a, uint32(l+788)))
	an = 8192
	if uint32(am+an) < uint32(z) {
		ar = 0
		goto M
	}
	cE = *(*int32)(unsafe.Add(a, uint32(l+792)))
	if cE != 0 {
		ap = 1
		aq = am
		goto N
	}
	Fn3722(m, l)
	a = m.M
	ao = *(*int32)(unsafe.Add(a, uint32(l+788)))
	ap = base.B2i32(uint32(z) <= uint32(ao+an))
	aq = ao
N:
	ar = ap & base.B2i32(uint32(aq+-16384) <= uint32(z))
M:
	m.G0 = z
	if ar == 0 {
		goto o
	}
	goto n
L:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	at = 12
	au = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	cI = *(*int32)(unsafe.Add(a, uint32(l0+at)))
	if au != cI {
		av = au
		goto O
	}
	cJ = Fn64(m, l0)
	a = m.M
	if cJ < 0 {
		goto P
	}
	cK = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	av = cK
O:
	cL = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	cM = *(*int32)(unsafe.Add(a, uint32(cL+av<<2)))
	aw = *(*int32)(unsafe.Add(a, uint32(cM+28)))
	if aw == 0 {
		goto p
	}
	n = aw
Q:
	cN = *(*int32)(unsafe.Add(a, uint32(n)))
	if cN != 1104 {
		goto R
	}
	ax = 8
	cO = *(*int32)(unsafe.Add(a, uint32(n+ax)))
	*(*int32)(unsafe.Add(a, uint32(l0+ax))) = cO
	cP = *(*int32)(unsafe.Add(a, uint32(n+4)))
	*(*int32)(unsafe.Add(a, uint32(c+at))) = cP
	H = 1
q:
	if H == 0 {
		goto S
	}
	az = l0 + 88
	cQ = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(az))) = cQ + -1
T:
	fA = *(*int32)(unsafe.Add(a, uint32(c)+12))
	b = fA
	goto a
S:
	e = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	cR = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if e != cR {
		goto r
	}
	cS = Fn64(m, l0)
	a = m.M
	if -1 < cS {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	aA = l0 + 88
	cT = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = cT + -1
	b = 0
	goto a
P:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	H = -1
	goto q
p:
	H = 0
	goto q
R:
	ay = *(*int32)(unsafe.Add(a, uint32(n+12)))
	if ay != 0 {
		n = ay
		goto Q
	}
	goto p
r:
	cU = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if cU != 0 {
		aB = l0 + 88
		cV = *(*int32)(unsafe.Add(a, uint32(aB)))
		*(*int32)(unsafe.Add(a, uint32(aB))) = cV + -1
		b = 0
		goto a
	}
	cW = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	aC = *(*int32)(unsafe.Add(a, uint32(cW+e<<2)))
	I = *(*int32)(unsafe.Add(a, uint32(aC+16)))
	aD = 12
	J = *(*int32)(unsafe.Add(a, uint32(aC+aD)))
	aE = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	cX = *(*int32)(unsafe.Add(a, uint32(l0+aD)))
	if aE != cX {
		K = aE
		goto U
	}
	cY = Fn64(m, l0)
	a = m.M
	if cY < 0 {
		goto V
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	K = cZ
U:
	c0 = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	h = *(*int32)(unsafe.Add(a, uint32(c0+K<<2)))
	c1 = *(*int32)(unsafe.Add(a, uint32(h)))
	if c1 != 1 {
		aI = 0
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = K + 1
	c2 = *(*int32)(unsafe.Add(a, uint32(h+4)))
	aF = Fn759(m, c2)
	a = m.M
	if aF != 0 {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	o = 0
f:
	if o != 0 {
		goto X
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	s = c9
g:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = e
	dL = *(*int32)(unsafe.Add(a, uint32(l0+92)))
	if dL == 0 {
		bC = s
		goto Y
	}
	if s != 0 {
		goto t
	}
	bp = l0 + 88
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = bq + 1
	if bq == 4000 {
		goto Z
	}
	dM = Fn4805(m)
	a = m.M
	dN = Fn3721(m, dM, 1)
	a = m.M
	if dN == 0 {
		goto aa
	}
Z:
	Fn95(m, l0)
	a = m.M
aa:
	dO = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if dO != 0 {
		goto c
	}
	br = l0 + 8
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	dP = Fn70(m, l0, 16)
	a = m.M
	if dP == 0 {
		goto d
	}
	dQ = Fn74(m, l0)
	a = m.M
	if dQ == 0 {
		goto d
	}
	U = Fn70(m, l0, 11)
	a = m.M
	if U == 0 {
		goto d
	}
	bt = Fn165(m, l0)
	a = m.M
	if bt == 0 {
		goto d
	}
	dR = *(*int32)(unsafe.Add(a, _consts[3]))
	dS = *(*int32)(unsafe.Add(a, uint32(U+12)))
	dT = *(*int32)(unsafe.Add(a, uint32(U+16)))
	bu = -5
	dU = *(*int32)(unsafe.Add(a, uint32(bt)))
	if dU == 28 {
		goto ab
	}
	bv = 16925111
ac:
	bw = 0
	Fn198(m, l0, dR, dS, dT, bu, bu, bv, bw)
	a = m.M
	dV = Fn4117(m)
	a = m.M
	if dV == bw {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
c:
	bB = l0 + 88
	d4 = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = e
	d5 = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	bC = d5
Y:
	if bC == 0 {
		goto ad
	}
ae:
	bD = l0 + 88
	d6 = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = d6 + -1
	b = 0
	goto a
b:
	fs = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ft = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	k = Fn4698(m, ft, 16)
	a = m.M
	if k != 0 {
		goto af
	}
ag:
	cC = l0 + 88
	fz = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = fz + -1
	goto T
ad:
	bF = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	d8 = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if bF != d8 {
		W = bF
		goto ah
	}
	d9 = Fn64(m, l0)
	a = m.M
	if d9 < 0 {
		goto ai
	}
	ea = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	W = ea
ah:
	eb = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	bG = *(*int32)(unsafe.Add(a, uint32(eb+W<<2)))
	ec = *(*int32)(unsafe.Add(a, uint32(bG)))
	if ec != 16 {
		bH = 0
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = W + 1
	bH = bG
aj:
	bI = bH
ak:
	if bI == 0 {
		goto u
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	ed = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if bJ != ed {
		X = bJ
		goto al
	}
	ee = Fn64(m, l0)
	a = m.M
	if ee < 0 {
		goto am
	}
	ef = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	X = ef
al:
	eg = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	i = *(*int32)(unsafe.Add(a, uint32(eg+X<<2)))
	eh = *(*int32)(unsafe.Add(a, uint32(i)))
	if eh != 1 {
		bN = 0
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = X + 1
	ei = *(*int32)(unsafe.Add(a, uint32(i+4)))
	bK = Fn759(m, ei)
	a = m.M
	if bK != 0 {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	t = 0
h:
	if t == 0 {
		goto u
	}
	ep = m.G0
	u = ep - 16
	m.G0 = u
	bO = l0 + 88
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bP + 1
	if bP == 4000 {
		goto ao
	}
	eq = Fn4805(m)
	a = m.M
	er = Fn3721(m, eq, 1)
	a = m.M
	if er == 0 {
		goto ap
	}
ao:
	Fn95(m, l0)
	a = m.M
ap:
	es = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if es != 0 {
		D = 0
		goto i
	}
	bQ = l0 + 8
	et = *(*int32)(unsafe.Add(a, uint32(bQ)))
	eu = Fn70(m, l0, 22)
	a = m.M
	if eu == 0 {
		goto w
	}
	bR = Fn269(m, l0)
	a = m.M
	if bR == 0 {
		goto w
	}
	ev = *(*int32)(unsafe.Add(a, uint32(l0+68)))
	if 12 < ev {
		Z = bR
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	*(*int32)(unsafe.Add(a, uint32(u))) = 16916792
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = 13
	Y = 0
	ew = *(*int32)(unsafe.Add(a, _consts[3]))
	bS = Fn88(m, l0, ew, Y, 16867267, u)
	a = m.M
	if bS == Y {
		bT = Y
		goto ar
	}
	Z = bS
aq:
	ex = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if ex == 0 {
		D = Z
		goto i
	}
	bT = Z
ar:
	ey = Fn4117(m)
	a = m.M
	if ey == 0 {
		D = bT
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
as:
	D = 0
i:
	bU = l0 + 88
	ez = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = ez + -1
	m.G0 = u + 16
	eA = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if eA == 0 {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = e
au:
	b6 = l0 + 88
	eN = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = eN + -1
	b = 0
	goto a
t:
	bE = l0 + 88
	d7 = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = d7 + -1
	b = 0
	goto a
X:
	aJ = l0 + 88
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aK + 1
	if aK == 4000 {
		goto x
	}
	p = *(*int32)(unsafe.Add(a, _consts[0]))
	if p != 0 {
		goto av
	}
	Fn4734(m, 16797950, 17037819)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
V:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	o = 0
	goto f
s:
	o = aI
	goto f
W:
	aG = Fn75(m, l0, aF)
	a = m.M
	if aG == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
		o = 0
		goto f
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(h+12)))
	c4 = *(*int32)(unsafe.Add(a, uint32(h+16)))
	aH = 20
	c5 = *(*int32)(unsafe.Add(a, uint32(h+aH)))
	c6 = *(*int32)(unsafe.Add(a, uint32(h+24)))
	c7 = *(*int32)(unsafe.Add(a, uint32(l0+aH)))
	c8 = Fn3510(m, aG, 1, c3, c4, c5, c6, c7)
	a = m.M
	aI = c8
	goto s
y:
	aR = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aR == 0 {
		goto aw
	}
	aS = l0 + 88
	dc = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = dc + -1
	s = aR
	goto g
x:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	db = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4116(m, db, 16915269)
	a = m.M
	goto y
av:
	A = m.G0
	aL = *(*int32)(unsafe.Add(a, uint32(p+788)))
	aM = 8192
	if uint32(aL+aM) < uint32(A) {
		aQ = 0
		goto ax
	}
	da = *(*int32)(unsafe.Add(a, uint32(p+792)))
	if da != 0 {
		aO = 1
		aP = aL
		goto ay
	}
	Fn3722(m, p)
	a = m.M
	aN = *(*int32)(unsafe.Add(a, uint32(p+788)))
	aO = base.B2i32(uint32(A) <= uint32(aN+aM))
	aP = aN
ay:
	aQ = aO & base.B2i32(uint32(aP+-16384) <= uint32(A))
ax:
	m.G0 = A
	if aQ == 0 {
		goto y
	}
	goto x
aw:
	aT = l0 + 8
	L = *(*int32)(unsafe.Add(a, uint32(aT)))
	dd = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if L != dd {
		N = L
		goto az
	}
	de = Fn64(m, l0)
	a = m.M
	if de < 0 {
		goto aA
	}
	df = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	N = df
az:
	dg = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	aU = *(*int32)(unsafe.Add(a, uint32(dg+N<<2)))
	dh = *(*int32)(unsafe.Add(a, uint32(aU)))
	if dh != 11 {
		aV = 0
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = N + 1
	aV = aU
aB:
	aW = aV
aC:
	if aW == 0 {
		goto z
	}
	O = Fn165(m, l0)
	a = m.M
	if O == 0 {
		goto z
	}
	di = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if di != 0 {
		goto aD
	}
	aX = l0 + 88
	dj = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = dj + -1
	a5 = O
aE:
	dp = m.G0
	q = dp - 16
	m.G0 = q
	a6 = l0 + 88
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a7 + 1
	if a7 == 4000 {
		goto aF
	}
	dq = Fn4805(m)
	a = m.M
	dr = Fn3721(m, dq, 1)
	a = m.M
	if dr == 0 {
		goto aG
	}
aF:
	Fn95(m, l0)
	a = m.M
aG:
	ds = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if ds != 0 {
		B = 0
		goto j
	}
	a8 = l0 + 8
	dt = *(*int32)(unsafe.Add(a, uint32(a8)))
	du = Fn70(m, l0, 22)
	a = m.M
	if du == 0 {
		goto A
	}
	a9 = Fn165(m, l0)
	a = m.M
	if a9 == 0 {
		goto A
	}
	dv = *(*int32)(unsafe.Add(a, uint32(l0+68)))
	if 12 < dv {
		Q = a9
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	*(*int32)(unsafe.Add(a, uint32(q))) = 16916792
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = 13
	P = 0
	dw = *(*int32)(unsafe.Add(a, _consts[3]))
	ba = Fn88(m, l0, dw, P, 16867267, q)
	a = m.M
	if ba == P {
		bb = P
		goto aI
	}
	Q = ba
aH:
	dx = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if dx == 0 {
		B = Q
		goto j
	}
	bb = Q
aI:
	dy = Fn4117(m)
	a = m.M
	if dy == 0 {
		B = bb
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
aJ:
	B = 0
j:
	bc = l0 + 88
	dz = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = dz + -1
	m.G0 = q + 16
	bd = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bd != 0 {
		s = bd
		goto g
	}
	be = 0
	R = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if R+-1 < be {
		r = be
		goto B
	}
	dA = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	S = R<<2 + dA + -4
	bf = R
aK:
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	bg = *(*int32)(unsafe.Add(a, uint32(T)))
	if uint32(bg+-4) < 3 {
		goto aL
	}
	if bg != 0 {
		r = T
		goto B
	}
aL:
	bh = bf + -1
	if 0 < bh {
		S = S + -4
		bf = bh
		goto aK
	}
	r = T
B:
	if r != 0 {
		goto aM
	}
	bi = l0 + 88
	dB = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = dB + -1
	b = 0
	goto a
C:
	a3 = l0 + 88
	do = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = do + -1
	a4 = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if a4 != 0 {
		s = a4
		goto g
	}
	a5 = a2
	goto aE
aD:
	aY = 0
	dk = *(*int32)(unsafe.Add(a, _consts[0]))
	aZ = *(*int32)(unsafe.Add(a, uint32(dk+88)))
	if aZ == aY {
		a0 = aY
		goto aN
	}
	dl = *(*int32)(unsafe.Add(a, uint32(aZ+4)))
	a0 = dl
aN:
	if a0 == 0 {
		a2 = O
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = e
	a1 = l0 + 88
	dm = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = dm + -1
	dn = *(*int32)(unsafe.Add(a, uint32(l0+92)))
	if dn == 0 {
		goto ae
	}
	goto t
z:
	*(*int32)(unsafe.Add(a, uint32(aT))) = L
	a2 = 0
	goto C
aA:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	aW = 0
	goto aC
A:
	*(*int32)(unsafe.Add(a, uint32(a8))) = dt
	goto aJ
aM:
	bj = *(*int32)(unsafe.Add(a, uint32(o+4)))
	bk = 20
	dC = *(*int32)(unsafe.Add(a, uint32(r+bk)))
	dD = *(*int32)(unsafe.Add(a, uint32(r+24)))
	dE = *(*int32)(unsafe.Add(a, uint32(l0+bk)))
	if bj != 0 {
		goto aO
	}
	dF = 0
	dG = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4116(m, dG, 16872911)
	a = m.M
	C = dF
D:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = C
	if C == 0 {
		goto aP
	}
	dH = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if dH == 0 {
		goto b
	}
aP:
	bl = 0
	dI = *(*int32)(unsafe.Add(a, _consts[0]))
	bm = *(*int32)(unsafe.Add(a, uint32(dI+88)))
	if bm == bl {
		bn = bl
		goto aQ
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(bm+4)))
	bn = dJ
aQ:
	if bn == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	bo = l0 + 88
	dK = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = dK + -1
	b = 0
	goto a
aO:
	d = Fn4698(m, dE, 32)
	a = m.M
	if d == 0 {
		C = 0
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 1
	*(*int32)(unsafe.Add(a, uint32(d+28))) = dD
	*(*int32)(unsafe.Add(a, uint32(d+24))) = dC
	*(*int32)(unsafe.Add(a, uint32(d+20))) = I
	*(*int32)(unsafe.Add(a, uint32(d+16))) = J
	*(*int32)(unsafe.Add(a, uint32(d+12))) = B
	*(*int32)(unsafe.Add(a, uint32(d+8))) = a5
	*(*int32)(unsafe.Add(a, uint32(d+4))) = bj
	C = d
	goto D
d:
	*(*int32)(unsafe.Add(a, uint32(br))) = bs
	dW = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if dW != 0 {
		goto c
	}
	dX = Fn70(m, l0, 35)
	a = m.M
	if dX == 0 {
		goto e
	}
	dY = Fn74(m, l0)
	a = m.M
	if dY == 0 {
		goto e
	}
	V = Fn70(m, l0, 11)
	a = m.M
	if V == 0 {
		goto e
	}
	bx = Fn165(m, l0)
	a = m.M
	if bx == 0 {
		goto e
	}
	dZ = *(*int32)(unsafe.Add(a, _consts[3]))
	d0 = *(*int32)(unsafe.Add(a, uint32(V+12)))
	d1 = *(*int32)(unsafe.Add(a, uint32(V+16)))
	by = -5
	d2 = *(*int32)(unsafe.Add(a, uint32(bx)))
	if d2 == 28 {
		goto aR
	}
	bz = 16960110
aS:
	bA = 0
	Fn198(m, l0, dZ, d0, d1, by, by, bz, bA)
	a = m.M
	d3 = Fn4117(m)
	a = m.M
	if d3 == bA {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	goto c
ab:
	bv = 16925070
	goto ac
e:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = bs
	goto c
aR:
	bz = 16960072
	goto aS
aT:
	b7 = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	eO = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if b7 != eO {
		ad = b7
		goto aU
	}
	eP = Fn64(m, l0)
	a = m.M
	if eP < 0 {
		goto aV
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	ad = eQ
aU:
	eR = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	b8 = *(*int32)(unsafe.Add(a, uint32(eR+ad<<2)))
	eS = *(*int32)(unsafe.Add(a, uint32(b8)))
	if eS != 35 {
		b9 = 0
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = ad + 1
	b9 = b8
aW:
	ca = b9
aX:
	if ca == 0 {
		goto k
	}
	cb = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	eT = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if cb != eT {
		ae = cb
		goto aY
	}
	eU = Fn64(m, l0)
	a = m.M
	if eU < 0 {
		goto aZ
	}
	eV = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	ae = eV
aY:
	eW = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	j = *(*int32)(unsafe.Add(a, uint32(eW+ae<<2)))
	eX = *(*int32)(unsafe.Add(a, uint32(j)))
	if eX != 1 {
		cf = 0
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = ae + 1
	eY = *(*int32)(unsafe.Add(a, uint32(j+4)))
	cc = Fn759(m, eY)
	a = m.M
	if cc != 0 {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	w = 0
l:
	if w == 0 {
		goto k
	}
	e5 = m.G0
	x = e5 - 16
	m.G0 = x
	cg = l0 + 88
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ch + 1
	if ch == 4000 {
		goto a1
	}
	e6 = Fn4805(m)
	a = m.M
	e7 = Fn3721(m, e6, 1)
	a = m.M
	if e7 == 0 {
		goto a2
	}
a1:
	Fn95(m, l0)
	a = m.M
a2:
	e8 = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if e8 != 0 {
		F = 0
		goto m
	}
	ci = l0 + 8
	e9 = *(*int32)(unsafe.Add(a, uint32(ci)))
	fa = Fn70(m, l0, 22)
	a = m.M
	if fa == 0 {
		goto F
	}
	cj = Fn165(m, l0)
	a = m.M
	if cj == 0 {
		goto F
	}
	fb = *(*int32)(unsafe.Add(a, uint32(l0+68)))
	if 12 < fb {
		ag = cj
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	*(*int32)(unsafe.Add(a, uint32(x))) = 16916792
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = 13
	af = 0
	fc = *(*int32)(unsafe.Add(a, _consts[3]))
	ck = Fn88(m, l0, fc, af, 16867267, x)
	a = m.M
	if ck == af {
		cl = af
		goto a4
	}
	ag = ck
a3:
	fd = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if fd == 0 {
		F = ag
		goto m
	}
	cl = ag
a4:
	fe = Fn4117(m)
	a = m.M
	if fe == 0 {
		F = cl
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
a5:
	F = 0
m:
	cm = l0 + 88
	ff = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = ff + -1
	m.G0 = x + 16
	fg = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if fg != 0 {
		goto k
	}
	cn = 0
	ah = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if ah+-1 < cn {
		y = cn
		goto G
	}
	fh = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	ai = ah<<2 + fh + -4
	co = ah
a6:
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	cp = *(*int32)(unsafe.Add(a, uint32(aj)))
	if uint32(cp+-4) < 3 {
		goto a7
	}
	if cp != 0 {
		y = aj
		goto G
	}
a7:
	cq = co + -1
	if 0 < cq {
		ai = ai + -4
		co = cq
		goto a6
	}
	y = aj
G:
	if y != 0 {
		goto a8
	}
	cr = l0 + 88
	fi = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = fi + -1
	b = 0
	goto a
u:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = e
	eM = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if eM == 0 {
		goto aT
	}
	goto au
ai:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	bI = 0
	goto ak
am:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	t = 0
	goto h
v:
	t = bN
	goto h
an:
	bL = Fn75(m, l0, bK)
	a = m.M
	if bL == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
		t = 0
		goto h
	}
	ej = *(*int32)(unsafe.Add(a, uint32(i+12)))
	ek = *(*int32)(unsafe.Add(a, uint32(i+16)))
	bM = 20
	el = *(*int32)(unsafe.Add(a, uint32(i+bM)))
	em = *(*int32)(unsafe.Add(a, uint32(i+24)))
	en = *(*int32)(unsafe.Add(a, uint32(l0+bM)))
	eo = Fn3510(m, bL, 1, ej, ek, el, em, en)
	a = m.M
	bN = eo
	goto v
w:
	*(*int32)(unsafe.Add(a, uint32(bQ))) = et
	goto as
at:
	bV = 0
	aa = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if aa+-1 < bV {
		v = bV
		goto H
	}
	eB = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	ab = aa<<2 + eB + -4
	bW = aa
a9:
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	bX = *(*int32)(unsafe.Add(a, uint32(ac)))
	if uint32(bX+-4) < 3 {
		goto ba
	}
	if bX != 0 {
		v = ac
		goto H
	}
ba:
	bY = bW + -1
	if 0 < bY {
		ab = ab + -4
		bW = bY
		goto a9
	}
	v = ac
H:
	if v == 0 {
		bZ = l0 + 88
		eC = *(*int32)(unsafe.Add(a, uint32(bZ)))
		*(*int32)(unsafe.Add(a, uint32(bZ))) = eC + -1
		b = 0
		goto a
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(t+4)))
	b1 = 20
	eD = *(*int32)(unsafe.Add(a, uint32(v+b1)))
	eE = *(*int32)(unsafe.Add(a, uint32(v+24)))
	eF = *(*int32)(unsafe.Add(a, uint32(l0+b1)))
	if b0 != 0 {
		goto bb
	}
	eG = 0
	eH = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4116(m, eH, 16924980)
	a = m.M
	E = eG
I:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = E
	if E == 0 {
		goto bc
	}
	eI = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if eI == 0 {
		goto b
	}
bc:
	b2 = 0
	eJ = *(*int32)(unsafe.Add(a, _consts[0]))
	b3 = *(*int32)(unsafe.Add(a, uint32(eJ+88)))
	if b3 == b2 {
		b4 = b2
		goto bd
	}
	eK = *(*int32)(unsafe.Add(a, uint32(b3+4)))
	b4 = eK
bd:
	if b4 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	b5 = l0 + 88
	eL = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = eL + -1
	b = 0
	goto a
bb:
	f = Fn4698(m, eF, 32)
	a = m.M
	if f == 0 {
		E = 0
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = 3
	*(*int32)(unsafe.Add(a, uint32(f+28))) = eE
	*(*int32)(unsafe.Add(a, uint32(f+24))) = eD
	*(*int32)(unsafe.Add(a, uint32(f+20))) = I
	*(*int32)(unsafe.Add(a, uint32(f+16))) = J
	*(*int32)(unsafe.Add(a, uint32(f+8))) = D
	*(*int32)(unsafe.Add(a, uint32(f+4))) = b0
	E = f
	goto I
k:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = e
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	goto b
aV:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	ca = 0
	goto aX
aZ:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	w = 0
	goto l
E:
	w = cf
	goto l
a0:
	cd = Fn75(m, l0, cc)
	a = m.M
	if cd == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
		w = 0
		goto l
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(j+12)))
	e0 = *(*int32)(unsafe.Add(a, uint32(j+16)))
	ce = 20
	e1 = *(*int32)(unsafe.Add(a, uint32(j+ce)))
	e2 = *(*int32)(unsafe.Add(a, uint32(j+24)))
	e3 = *(*int32)(unsafe.Add(a, uint32(l0+ce)))
	e4 = Fn3510(m, cd, 1, eZ, e0, e1, e2, e3)
	a = m.M
	cf = e4
	goto E
F:
	*(*int32)(unsafe.Add(a, uint32(ci))) = e9
	goto a5
a8:
	cs = *(*int32)(unsafe.Add(a, uint32(w+4)))
	ct = 20
	fj = *(*int32)(unsafe.Add(a, uint32(y+ct)))
	fk = *(*int32)(unsafe.Add(a, uint32(y+24)))
	fl = *(*int32)(unsafe.Add(a, uint32(l0+ct)))
	if cs != 0 {
		goto be
	}
	fm = 0
	fn = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4116(m, fn, 16959988)
	a = m.M
	G = fm
J:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = G
	if G == 0 {
		goto bf
	}
	fo = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if fo == 0 {
		goto b
	}
bf:
	cu = 0
	fp = *(*int32)(unsafe.Add(a, _consts[0]))
	cv = *(*int32)(unsafe.Add(a, uint32(fp+88)))
	if cv == cu {
		cw = cu
		goto bg
	}
	fq = *(*int32)(unsafe.Add(a, uint32(cv+4)))
	cw = fq
bg:
	if cw == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	cx = l0 + 88
	fr = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = fr + -1
	b = 0
	goto a
be:
	g = Fn4698(m, fl, 32)
	a = m.M
	if g == 0 {
		G = 0
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = 2
	*(*int32)(unsafe.Add(a, uint32(g+28))) = fk
	*(*int32)(unsafe.Add(a, uint32(g+24))) = fj
	*(*int32)(unsafe.Add(a, uint32(g+20))) = I
	*(*int32)(unsafe.Add(a, uint32(g+16))) = J
	*(*int32)(unsafe.Add(a, uint32(g+8))) = F
	*(*int32)(unsafe.Add(a, uint32(g+4))) = cs
	G = g
	goto J
af:
	cy = 4
	*(*int32)(unsafe.Add(a, uint32(k+cy))) = fs
	fu = *(*int32)(unsafe.Add(a, uint32(l0+cy)))
	cz = fu + e<<2
	fv = *(*int32)(unsafe.Add(a, uint32(cz)))
	cA = 28
	fw = *(*int32)(unsafe.Add(a, uint32(fv+cA)))
	*(*int32)(unsafe.Add(a, uint32(k+12))) = fw
	*(*int32)(unsafe.Add(a, uint32(k))) = 1104
	cB = 8
	fx = *(*int32)(unsafe.Add(a, uint32(l0+cB)))
	*(*int32)(unsafe.Add(a, uint32(k+cB))) = fx
	fy = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(fy+cA))) = k
	goto ag
}
func Fn570(m *base.Module, l0 int32) int32 {
	a := m.M
	var bo, e, R, S, T, bp, U, bq, k, V, W, X, Y, br, bs, bt int32
	var bu, bv, Z, b, aa, ab, bw, bx, v, by, bz, w, ac, bA, bB, x int32
	var bC, bD, y, ad, bE, bF, z, ae, bG, bH, A, bI, bJ, B, bK, bL int32
	var C, D, af, l, n, bM, bN, ag, f, ah, ai, aj, bO, ak, al, am int32
	var an, ao, E, ap, bP, aq, bQ, c, F, G, ar, as, i, at, au, bR int32
	var bS, av, j, bT, H, bU, o, p, g, aw, ax, ay, q, az, bV, aA int32
	var bW, aB, aC, aD, bX, I, aE, aF, aG, J, aH, aI, bY, bZ, aJ, b0 int32
	var K, aK, b1, aL, aM, b2, b3, b4, aN, aO, aP, r, aQ, aR, aS, b5 int32
	var aT, b6, aU, aV, aW, L, aX, aY, aZ, a0, a1, b7, a2, b8, b9, s int32
	var a3, a4, h, ca, N, a5, cb, a6, a7, cc, cd, ce, a8, a9, ba, t int32
	var bb, bc, bd, cf, be, cg, bf, bg, bh, ch, u, bi, bj, O, bk, P int32
	var Q, bl, bm, bn, d int32
	_ = bW
	bo = m.G0
	e = bo - 32
	m.G0 = e
	if l0 != 0 {
		goto q
	}
	R = 0
	S = *(*int32)(unsafe.Add(a, _consts[0]))
	T = *(*int32)(unsafe.Add(a, uint32(S+88)))
	if T == R {
		goto r
	}
	bp = *(*int32)(unsafe.Add(a, uint32(T+4)))
	if bp != 0 {
		d = R
		goto a
	}
r:
	U = 0
	bq = *(*int32)(unsafe.Add(a, _consts[4]))
	k = Fn3052(m, 16920368)
	a = m.M
	if k == U {
		goto e
	}
	Fn4107(m, S, bq, k)
	a = m.M
	V = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < V {
		goto e
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = W
	if W != 0 {
		goto e
	}
	Fn2144(m, k)
	a = m.M
e:
	d = U
a:
	m.G0 = e + 32
	return d
q:
	X = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if X != 20216096 {
		goto s
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < Y {
		d = l0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = Y + 1
	d = l0
	goto a
s:
	if X != 20187664 {
		goto t
	}
	if l0 == 0 {
		goto u
	}
	br = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(br+87))))
	if bs&2 != 0 {
		goto v
	}
u:
	Fn4147(m, 16960581, 3284)
	a = m.M
	Z = 0
w:
	d = Z
	goto a
t:
	b = Fn571(m, l0)
	a = m.M
	if b != 0 {
		goto x
	}
	d = 0
	goto a
v:
	bt = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	bu = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	bv = Fn2575(m, bt, bu)
	a = m.M
	Z = bv
	goto w
x:
	aa = 0
	ab = b + 4
	bw = *(*int32)(unsafe.Add(a, uint32(ab)))
	bx = *(*int32)(unsafe.Add(a, uint32(bw+112)))
	v = m.T0[bx].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	if v == aa {
		h = aa
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = v
	by = *(*int32)(unsafe.Add(a, uint32(ab)))
	bz = *(*int32)(unsafe.Add(a, uint32(by+112)))
	w = m.T0[bz].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	if w != 0 {
		goto y
	}
	h = 1
b:
	ca = 0
	N = *(*int32)(unsafe.Add(a, _consts[0]))
	a5 = *(*int32)(unsafe.Add(a, uint32(N+88)))
	if a5 == ca {
		goto c
	}
	cb = *(*int32)(unsafe.Add(a, uint32(a5+4)))
	if cb == 0 {
		goto c
	}
	a6 = *(*int32)(unsafe.Add(a, _consts[5]))
	a7 = *(*int32)(unsafe.Add(a, uint32(N+88)))
	if a7 != 0 {
		goto z
	}
	cc = Fn4118(m, 0, a6)
	a = m.M
	a8 = cc
A:
	if a8 == 0 {
		goto c
	}
	a9 = 0
	ba = N + 88
	t = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = a9
	if t == a9 {
		goto c
	}
	bb = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bb {
		goto c
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bc
	if bc != 0 {
		goto c
	}
	Fn2144(m, t)
	a = m.M
c:
	bd = 0
	cf = *(*int32)(unsafe.Add(a, _consts[0]))
	be = *(*int32)(unsafe.Add(a, uint32(cf+88)))
	if be == bd {
		bf = bd
		goto B
	}
	cg = *(*int32)(unsafe.Add(a, uint32(be+4)))
	bf = cg
B:
	if bf != 0 {
		u = h
		goto f
	}
	bg = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < bg {
		goto g
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = bh
	if bh != 0 {
		goto g
	}
	Fn2144(m, b)
	a = m.M
g:
	ch = Fn2577(m, e, h)
	a = m.M
	d = ch
	goto a
f:
	bi = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < bi {
		goto h
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = bj
	if bj != 0 {
		goto h
	}
	Fn2144(m, b)
	a = m.M
h:
	O = 0
	if u == O {
		d = O
		goto a
	}
	bk = u + 1
	P = u<<2 + e + -4
C:
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	bl = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bl {
		goto i
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bm
	if bm != 0 {
		goto i
	}
	Fn2144(m, Q)
	a = m.M
i:
	bn = bk + -1
	if 1 < uint32(bn) {
		bk = bn
		P = P + -4
		goto C
	}
	d = O
	goto a
y:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = w
	ac = b + 4
	bA = *(*int32)(unsafe.Add(a, uint32(ac)))
	bB = *(*int32)(unsafe.Add(a, uint32(bA+112)))
	x = m.T0[bB].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	if x == 0 {
		h = 2
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = x
	bC = *(*int32)(unsafe.Add(a, uint32(ac)))
	bD = *(*int32)(unsafe.Add(a, uint32(bC+112)))
	y = m.T0[bD].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	if y == 0 {
		h = 3
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = y
	ad = 4
	bE = *(*int32)(unsafe.Add(a, uint32(b+ad)))
	bF = *(*int32)(unsafe.Add(a, uint32(bE+112)))
	z = m.T0[bF].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	if z == 0 {
		h = ad
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = z
	ae = b + 4
	bG = *(*int32)(unsafe.Add(a, uint32(ae)))
	bH = *(*int32)(unsafe.Add(a, uint32(bG+112)))
	A = m.T0[bH].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	if A == 0 {
		h = 5
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = A
	bI = *(*int32)(unsafe.Add(a, uint32(ae)))
	bJ = *(*int32)(unsafe.Add(a, uint32(bI+112)))
	B = m.T0[bJ].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	if B == 0 {
		h = 6
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = B
	bK = *(*int32)(unsafe.Add(a, uint32(b+4)))
	bL = *(*int32)(unsafe.Add(a, uint32(bK+112)))
	C = m.T0[bL].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	if C == 0 {
		h = 7
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = C
	D = 16
	af = 0
	l = *(*int32)(unsafe.Add(a, _consts[6]))
	n = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[7])))
	if n == af {
		goto D
	}
	bM = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[7]))) = bM
	bN = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[8]))) = bN + -1
	Fn2197(m, n)
	a = m.M
	f = n
E:
	ah = Fn2363(m, D, 4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f+12))) = ah
	if ah != 0 {
		goto F
	}
	ai = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ai {
		goto j
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aj
	if aj != 0 {
		goto j
	}
	Fn2144(m, f)
	a = m.M
j:
	bO = Fn4137(m)
	a = m.M
	ak = bO
G:
	c = ak
H:
	if c == 0 {
		u = 8
		goto f
	}
	F = 8
	G = c + F
	*(*int32)(unsafe.Add(a, uint32(G))) = F
	ar = 12
	as = c + ar
	i = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(i))) = v
	*(*int32)(unsafe.Add(a, uint32(i+28))) = C
	*(*int32)(unsafe.Add(a, uint32(i+24))) = B
	*(*int32)(unsafe.Add(a, uint32(i+20))) = A
	*(*int32)(unsafe.Add(a, uint32(i+16))) = z
	*(*int32)(unsafe.Add(a, uint32(i+ar))) = y
	*(*int32)(unsafe.Add(a, uint32(i+F))) = x
	at = 4
	*(*int32)(unsafe.Add(a, uint32(i+at))) = w
	au = b + at
	bR = *(*int32)(unsafe.Add(a, uint32(au)))
	bS = *(*int32)(unsafe.Add(a, uint32(bR+112)))
	av = m.T0[bS].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	if av == 0 {
		goto I
	}
	j = av
J:
	bT = *(*int32)(unsafe.Add(a, uint32(c+16)))
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	if bT <= H {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = H + 1
	bU = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(bU+H<<2))) = j
L:
	bY = *(*int32)(unsafe.Add(a, uint32(au)))
	bZ = *(*int32)(unsafe.Add(a, uint32(bY+112)))
	aJ = m.T0[bZ].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	if aJ != 0 {
		j = aJ
		goto J
	}
I:
	b0 = 0
	K = *(*int32)(unsafe.Add(a, _consts[0]))
	aK = *(*int32)(unsafe.Add(a, uint32(K+88)))
	if aK == b0 {
		goto d
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(aK+4)))
	if b1 == 0 {
		goto d
	}
	aL = *(*int32)(unsafe.Add(a, _consts[5]))
	aM = *(*int32)(unsafe.Add(a, uint32(K+88)))
	if aM != 0 {
		goto M
	}
	b2 = Fn4118(m, 0, aL)
	a = m.M
	aN = b2
N:
	if aN == 0 {
		goto d
	}
	aO = 0
	aP = K + 88
	r = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aO
	if r == aO {
		goto d
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aQ {
		goto d
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aR
	if aR != 0 {
		goto d
	}
	Fn2144(m, r)
	a = m.M
d:
	aS = 0
	b5 = *(*int32)(unsafe.Add(a, _consts[0]))
	aT = *(*int32)(unsafe.Add(a, uint32(b5+88)))
	if aT == aS {
		aU = aS
		goto O
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(aT+4)))
	aU = b6
O:
	if aU == 0 {
		goto P
	}
	aV = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aV {
		goto k
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aW
	if aW != 0 {
		goto k
	}
	Fn2144(m, c)
	a = m.M
k:
	L = 0
	aX = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aX {
		d = L
		goto a
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = aY
	if aY != 0 {
		d = L
		goto a
	}
	Fn2144(m, b)
	a = m.M
	d = L
	goto a
F:
	al = *(*int32)(unsafe.Add(a, _consts[6]))
	am = *(*int32)(unsafe.Add(a, uint32(al+3836)))
	an = am + 4
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	E = f + -8
	*(*int32)(unsafe.Add(a, uint32(ao))) = E
	ap = f + -4
	bP = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = ao | bP&3
	*(*int32)(unsafe.Add(a, uint32(f+16))) = D
	*(*int32)(unsafe.Add(a, uint32(f+8))) = D
	aq = al + 3824
	bQ = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = bQ + 1
	*(*int32)(unsafe.Add(a, uint32(E))) = am
	*(*int32)(unsafe.Add(a, uint32(an))) = E
	c = f
	goto H
D:
	ag = Fn4220(m, 20187664)
	a = m.M
	if ag == 0 {
		ak = af
		goto G
	}
	f = ag
	goto E
K:
	o = *(*int32)(unsafe.Add(a, uint32(c+16)))
	p = *(*int32)(unsafe.Add(a, uint32(c+8)))
	g = p + 1
	if o < g {
		goto l
	}
	if o < 33 {
		goto Q
	}
	if g < o>>1 {
		goto l
	}
Q:
	*(*int32)(unsafe.Add(a, uint32(c+8))) = g
m:
	bX = *(*int32)(unsafe.Add(a, uint32(c+12)))
	*(*int32)(unsafe.Add(a, uint32(bX+p<<2))) = j
	I = 0
n:
	aE = I
R:
	if -1 < aE {
		goto L
	}
	aF = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aF {
		goto o
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aG
	if aG != 0 {
		goto o
	}
	Fn2144(m, c)
	a = m.M
o:
	J = 0
	aH = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aH {
		d = J
		goto a
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = aI
	if aI != 0 {
		d = J
		goto a
	}
	Fn2144(m, b)
	a = m.M
	d = J
	goto a
l:
	aw = -4
	ax = (p + g>>3 + 7) & aw
	if ax-g < 1 {
		goto S
	}
	ay = ax
T:
	if g != 0 {
		goto U
	}
	q = 0
V:
	if 536870911 < uint32(q) {
		goto W
	}
	az = c + 12
	bV = *(*int32)(unsafe.Add(a, uint32(az)))
	aA = Fn2364(m, bV, q<<2)
	a = m.M
	if aA != 0 {
		goto X
	}
W:
	if o <= g {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(c+8))) = g
	goto m
X:
	*(*int32)(unsafe.Add(a, uint32(c+16))) = q
	*(*int32)(unsafe.Add(a, uint32(c+8))) = g
	*(*int32)(unsafe.Add(a, uint32(az))) = aA
	goto m
S:
	ay = p&aw + 4
	goto T
U:
	q = ay
	goto V
Y:
	bW = Fn4137(m)
	a = m.M
	aB = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aB {
		I = -1
		goto n
	}
	aC = -1
	aD = aB + aC
	*(*int32)(unsafe.Add(a, uint32(j))) = aD
	if aD != 0 {
		I = aC
		goto n
	}
	Fn2144(m, j)
	a = m.M
	aE = -1
	goto R
M:
	b3 = *(*int32)(unsafe.Add(a, uint32(aM+4)))
	b4 = Fn4118(m, b3, aL)
	a = m.M
	aN = b4
	goto N
P:
	aZ = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aZ {
		goto p
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = a0
	if a0 != 0 {
		goto p
	}
	Fn2144(m, b)
	a = m.M
p:
	a1 = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if a1 != 0 {
		goto Z
	}
	b7 = Fn2567(m, 0)
	a = m.M
	s = b7
aa:
	a3 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a3 {
		d = s
		goto a
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a4
	if a4 != 0 {
		d = s
		goto a
	}
	Fn2144(m, c)
	a = m.M
	d = s
	goto a
Z:
	a2 = c + 8
	b8 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = 0
	b9 = Fn2577(m, a1, b8)
	a = m.M
	s = b9
	goto aa
z:
	cd = *(*int32)(unsafe.Add(a, uint32(a7+4)))
	ce = Fn4118(m, cd, a6)
	a = m.M
	a8 = ce
	goto A
}
func Fn706(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var S, a0, s, a1, F, a2, a3, g, B, C, T, U, V, G, W, a4 int32
	var a5, a6, H, X, Y, Z, o, i, I, a7, a8, aa, a9, c, z, ba int32
	var D, E, bb, bc, ab, A, ac, ad, ae, af, J, ag, bd, ah, be, b int32
	var ai, h, bf, bg, d, bh, bi, bj, bk, t, aj, bl, ak, al, am, u int32
	var an, ao, ap, K, aq, bm, k, L, p, ar, bn, as, q, at, bo, au int32
	var av, bp, aw, bq, ax, N, ay, az, e, br, bs, bt, bu, v, aA, bv int32
	var aB, aC, aD, w, aE, aF, aG, O, aH, bw, r, aI, P, j, bx, by int32
	var f, bz, bA, bB, bC, x, aJ, bD, aK, aL, aM, y, aN, aO, aP, Q int32
	var aQ, bE, aR, l, aS, bF, aT, bG, aU, R, aV, aW, aX, n, aY, aZ int32
	S = 0
	a0 = m.G0
	s = a0 - 48
	m.G0 = s
	a1 = Fn516(m, l1, s+4, 284)
	a = m.M
	if a1 < S {
		i = S
		goto l
	}
	F = *(*int32)(unsafe.Add(a, uint32(s)+12))
	if -1 < F {
		goto m
	}
	a2 = 0
	a3 = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4116(m, a3, 16907705)
	a = m.M
	o = a2
d:
	Fn515(m, s+4)
	a = m.M
	i = o
l:
	m.G0 = s + 48
	if i == 0 {
		return 0
	}
	I = *(*int32)(unsafe.Add(a, uint32(i+8)))
	if I != 0 {
		goto n
	}
	a7 = 0
	a8 = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4116(m, a8, 16862115)
	a = m.M
	n = a7
a:
	aY = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aY {
		goto i
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aZ
	if aZ != 0 {
		goto i
	}
	Fn2144(m, i)
	a = m.M
i:
	return n
m:
	g = Fn2147(m, 20152128)
	a = m.M
	if g == 0 {
		o = 0
		goto d
	}
	B = 0
	*(*int32)(unsafe.Add(a, uint32(g+24))) = B
	C = Fn740(m, B, F)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g+28))) = C
	if C != 0 {
		goto o
	}
	T = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < T {
		o = B
		goto d
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = U
	if U == 0 {
		Z = B
		goto j
	}
	o = B
	goto d
j:
	Fn2144(m, g)
	a = m.M
	o = Z
	goto d
o:
	V = 16
	G = C + V
	*(*int32)(unsafe.Add(a, uint32(g+20))) = G
	*(*int32)(unsafe.Add(a, uint32(g+V))) = G
	W = 8
	a4 = *(*int32)(unsafe.Add(a, uint32(C+W)))
	*(*int32)(unsafe.Add(a, uint32(g+12))) = a4
	*(*int32)(unsafe.Add(a, uint32(g+W))) = F
	a5 = *(*int32)(unsafe.Add(a, uint32(s)+12))
	a6 = Fn2004(m, G, s+4, a5, 67)
	a = m.M
	if !(a6 <= -1) {
		o = g
		goto d
	}
	H = 0
	X = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < X {
		o = H
		goto d
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = Y
	if Y != 0 {
		o = H
		goto d
	}
	Z = H
	goto j
n:
	aa = 20
	a9 = *(*int32)(unsafe.Add(a, uint32(i+aa)))
	c = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	z = *(*int32)(unsafe.Add(a, uint32(l0+aa)))
	ba = 0
	D = *(*int32)(unsafe.Add(a, _consts[6]))
	E = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[9])))
	if E == ba {
		goto p
	}
	bb = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[9]))) = bb
	bc = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[10])))
	*(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[10]))) = bc + -1
	Fn2197(m, E)
	a = m.M
	A = E
q:
	*(*int32)(unsafe.Add(a, uint32(A+12))) = -1
	base.MemoryFill(m, A+16, int32(0), int32(12))
	ac = *(*int32)(unsafe.Add(a, _consts[6]))
	ad = *(*int32)(unsafe.Add(a, uint32(ac+3836)))
	ae = ad + 4
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	J = A + -8
	*(*int32)(unsafe.Add(a, uint32(af))) = J
	ag = A + -4
	bd = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = af | bd&3
	ah = ac + 3824
	be = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = be + 1
	*(*int32)(unsafe.Add(a, uint32(J))) = ad
	*(*int32)(unsafe.Add(a, uint32(ae))) = J
	b = A
r:
	if b == 0 {
		n = 0
		goto a
	}
	ai = -1
	h = Fn708(m, z, c, a9, I, ai, 1)
	a = m.M
	if ai < h {
		goto s
	}
	if -1 < c {
		goto t
	}
	bf = 0
	bg = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4116(m, bg, 16907705)
	a = m.M
	k = bf
b:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = k
	L = 0
	p = Fn2147(m, 20152128)
	a = m.M
	if p == L {
		as = L
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(p+24))) = 0
	*(*int32)(unsafe.Add(a, uint32(p+28))) = 20268832
	ar = 20268848
	*(*int32)(unsafe.Add(a, uint32(p+20))) = ar
	*(*int32)(unsafe.Add(a, uint32(p+16))) = ar
	bn = *(*int32)(unsafe.Add(a, _consts[11]))
	*(*int32)(unsafe.Add(a, uint32(p+12))) = bn
	*(*int32)(unsafe.Add(a, uint32(p+8))) = 0
	as = p
u:
	*(*int32)(unsafe.Add(a, uint32(b+20))) = as
	q = Fn2147(m, 20152128)
	a = m.M
	if q == 0 {
		au = L
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(q+24))) = 0
	*(*int32)(unsafe.Add(a, uint32(q+28))) = 20268832
	at = 20268848
	*(*int32)(unsafe.Add(a, uint32(q+20))) = at
	*(*int32)(unsafe.Add(a, uint32(q+16))) = at
	bo = *(*int32)(unsafe.Add(a, _consts[11]))
	*(*int32)(unsafe.Add(a, uint32(q+12))) = bo
	*(*int32)(unsafe.Add(a, uint32(q+8))) = 0
	au = q
v:
	*(*int32)(unsafe.Add(a, uint32(b+24))) = au
	av = 0
	bp = *(*int32)(unsafe.Add(a, _consts[0]))
	aw = *(*int32)(unsafe.Add(a, uint32(bp+88)))
	if aw == av {
		ax = av
		goto w
	}
	bq = *(*int32)(unsafe.Add(a, uint32(aw+4)))
	ax = bq
w:
	if ax != 0 {
		goto x
	}
	n = b
	goto a
y:
	b = 0
	goto r
p:
	ab = Fn4222(m, 20216096, 3)
	a = m.M
	if ab != 0 {
		A = ab
		goto q
	}
	goto y
k:
	Fn2144(m, b)
	a = m.M
	n = aX
	goto a
s:
	e = Fn2147(m, 20152128)
	a = m.M
	if e != 0 {
		goto z
	}
	r = 0
e:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = r
	aI = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aI {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = aI + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b+20))) = i
	P = h + I
	j = c - P
	if -1 < j {
		goto B
	}
	bx = 0
	by = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4116(m, by, 16907705)
	a = m.M
	l = bx
c:
	*(*int32)(unsafe.Add(a, uint32(b+24))) = l
	aS = 0
	bF = *(*int32)(unsafe.Add(a, _consts[0]))
	aT = *(*int32)(unsafe.Add(a, uint32(bF+88)))
	if aT == aS {
		aU = aS
		goto C
	}
	bG = *(*int32)(unsafe.Add(a, uint32(aT+4)))
	aU = bG
C:
	if aU != 0 {
		goto D
	}
	n = b
	goto a
t:
	d = Fn2147(m, 20152128)
	a = m.M
	if d == 0 {
		k = 0
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d+24))) = 0
	if -1 < c {
		goto E
	}
	bh = 0
	bi = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4116(m, bi, 16907759)
	a = m.M
	u = bh
f:
	*(*int32)(unsafe.Add(a, uint32(d+28))) = u
	if u != 0 {
		goto F
	}
	an = *(*int32)(unsafe.Add(a, uint32(d)))
	if an <= 1073741823 {
		goto G
	}
	k = 0
	goto b
E:
	if c == 0 {
		u = 20268832
		goto f
	}
	if !(uint32(c) < 2147483631) {
		bj = 0
		bk = *(*int32)(unsafe.Add(a, _consts[12]))
		Fn4116(m, bk, 16928966)
		a = m.M
		u = bj
		goto f
	}
	t = Fn2372(m, c+17)
	a = m.M
	if t == 0 {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(t+4))) = 20154224
	aj = *(*int32)(unsafe.Add(a, _consts[13]))
	if 1073741823 < aj {
		goto I
	}
	*(*int32)(unsafe.Add(a, _consts[13])) = aj + 1
I:
	Fn2197(m, t)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(t+8))) = c
	bl = 0
	*(*uint8)(unsafe.Add(a, uint32(t+c+16))) = uint8(bl)
	al = t
J:
	am = al
K:
	u = am
	goto f
H:
	ak = Fn4137(m)
	a = m.M
	if ak != 0 {
		al = ak
		goto J
	}
	am = 0
	goto K
F:
	ap = 16
	K = u + ap
	*(*int32)(unsafe.Add(a, uint32(d+20))) = K
	*(*int32)(unsafe.Add(a, uint32(d+ap))) = K
	aq = 8
	bm = *(*int32)(unsafe.Add(a, uint32(u+aq)))
	*(*int32)(unsafe.Add(a, uint32(d+12))) = bm
	*(*int32)(unsafe.Add(a, uint32(d+aq))) = c
	if z == 0 {
		k = d
		goto b
	}
	if c == 0 {
		k = d
		goto b
	}
	if c == 0 {
		k = d
		goto b
	}
	base.MemoryCopy(m, K, z, c)
	k = d
	goto b
G:
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ao
	if ao != 0 {
		k = 0
		goto b
	}
	Fn2144(m, d)
	a = m.M
	k = 0
	goto b
x:
	N = 0
	ay = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < ay {
		n = N
		goto a
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = az
	if az == 0 {
		aX = N
		goto k
	}
	n = N
	goto a
z:
	*(*int32)(unsafe.Add(a, uint32(e+24))) = 0
	if -1 < h {
		goto L
	}
	br = 0
	bs = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4116(m, bs, 16907759)
	a = m.M
	w = br
g:
	*(*int32)(unsafe.Add(a, uint32(e+28))) = w
	if w != 0 {
		goto M
	}
	aE = *(*int32)(unsafe.Add(a, uint32(e)))
	if aE <= 1073741823 {
		goto N
	}
	r = 0
	goto e
L:
	if h == 0 {
		w = 20268832
		goto g
	}
	if !(uint32(h) < 2147483631) {
		bt = 0
		bu = *(*int32)(unsafe.Add(a, _consts[12]))
		Fn4116(m, bu, 16928966)
		a = m.M
		w = bt
		goto g
	}
	v = Fn2372(m, h+17)
	a = m.M
	if v == 0 {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(v+4))) = 20154224
	aA = *(*int32)(unsafe.Add(a, _consts[13]))
	if 1073741823 < aA {
		goto P
	}
	*(*int32)(unsafe.Add(a, _consts[13])) = aA + 1
P:
	Fn2197(m, v)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(v+8))) = h
	bv = 0
	*(*uint8)(unsafe.Add(a, uint32(v+h+16))) = uint8(bv)
	aC = v
Q:
	aD = aC
R:
	w = aD
	goto g
O:
	aB = Fn4137(m)
	a = m.M
	if aB != 0 {
		aC = aB
		goto Q
	}
	aD = 0
	goto R
M:
	aG = 16
	O = w + aG
	*(*int32)(unsafe.Add(a, uint32(e+20))) = O
	*(*int32)(unsafe.Add(a, uint32(e+aG))) = O
	aH = 8
	bw = *(*int32)(unsafe.Add(a, uint32(w+aH)))
	*(*int32)(unsafe.Add(a, uint32(e+12))) = bw
	*(*int32)(unsafe.Add(a, uint32(e+aH))) = h
	if z == 0 {
		r = e
		goto e
	}
	if h == 0 {
		r = e
		goto e
	}
	if h == 0 {
		r = e
		goto e
	}
	base.MemoryCopy(m, O, z, h)
	r = e
	goto e
N:
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aF
	if aF != 0 {
		r = 0
		goto e
	}
	Fn2144(m, e)
	a = m.M
	r = 0
	goto e
B:
	f = Fn2147(m, 20152128)
	a = m.M
	if f == 0 {
		l = 0
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(f+24))) = 0
	if -1 < j {
		goto S
	}
	bz = 0
	bA = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4116(m, bA, 16907759)
	a = m.M
	y = bz
h:
	*(*int32)(unsafe.Add(a, uint32(f+28))) = y
	if y != 0 {
		goto T
	}
	aN = *(*int32)(unsafe.Add(a, uint32(f)))
	if aN <= 1073741823 {
		goto U
	}
	l = 0
	goto c
S:
	if j == 0 {
		y = 20268832
		goto h
	}
	if !(uint32(j) < 2147483631) {
		bB = 0
		bC = *(*int32)(unsafe.Add(a, _consts[12]))
		Fn4116(m, bC, 16928966)
		a = m.M
		y = bB
		goto h
	}
	x = Fn2372(m, j+17)
	a = m.M
	if x == 0 {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(x+4))) = 20154224
	aJ = *(*int32)(unsafe.Add(a, _consts[13]))
	if 1073741823 < aJ {
		goto W
	}
	*(*int32)(unsafe.Add(a, _consts[13])) = aJ + 1
W:
	Fn2197(m, x)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(x+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(x+8))) = j
	bD = 0
	*(*uint8)(unsafe.Add(a, uint32(x+j+16))) = uint8(bD)
	aL = x
X:
	aM = aL
Y:
	y = aM
	goto h
V:
	aK = Fn4137(m)
	a = m.M
	if aK != 0 {
		aL = aK
		goto X
	}
	aM = 0
	goto Y
T:
	aP = 16
	Q = y + aP
	*(*int32)(unsafe.Add(a, uint32(f+20))) = Q
	*(*int32)(unsafe.Add(a, uint32(f+aP))) = Q
	aQ = 8
	bE = *(*int32)(unsafe.Add(a, uint32(y+aQ)))
	*(*int32)(unsafe.Add(a, uint32(f+12))) = bE
	*(*int32)(unsafe.Add(a, uint32(f+aQ))) = j
	if c == P {
		l = f
		goto c
	}
	aR = z + P
	if aR == 0 {
		l = f
		goto c
	}
	if j == 0 {
		l = f
		goto c
	}
	base.MemoryCopy(m, Q, aR, j)
	l = f
	goto c
U:
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aO
	if aO != 0 {
		l = 0
		goto c
	}
	Fn2144(m, f)
	a = m.M
	l = 0
	goto c
D:
	R = 0
	aV = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aV {
		n = R
		goto a
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = aW
	if aW != 0 {
		n = R
		goto a
	}
	aX = R
	goto k
}
func Fn1256(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, q, am, r, s, an, t, ao, u, ap, v, w, h, x, y, aq int32
	var z, A, B, ar, as, at, c, C, au, D, E, F, d, G, av, l int32
	var aw, ax, ay, H, az, I, aA, aB, aC, aD, J, K, aE, aF, L, aG int32
	var N, O, i, P, Q, aH, aI, aJ, aK, e, R, S, n, aL, T, U int32
	var aM, aN, aO, o, aP, V, W, f, aQ, X, Y, aR, Z, aS, aT, b int32
	var aU, aa, ab, ac, ad, ae, af, aV, aW, p, aX, aY, ag, aZ, ah, a0 int32
	var ai, a1, aj, j, ak, al, g int32
	_ = aK
	k = l0 + 35
	q = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	switch q {
	case 0:
		goto i
	default:
	case 4:
		goto j
	case 5:
		g = 20198636
		goto b
	}
	ar = 4
	*(*uint8)(unsafe.Add(a, uint32(k))) = uint8(ar)
	if q != 2 {
		F = 1
		goto k
	}
	as = *(*int32)(unsafe.Add(a, uint32(l0+68)))
	at = *(*int32)(unsafe.Add(a, uint32(as+-8)))
	c = at & -2
	C = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < C {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = C + 1
l:
	au = Fn1286(m, c)
	a = m.M
	D = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < D {
		goto f
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = E
	if E != 0 {
		goto f
	}
	Fn2144(m, c)
	a = m.M
f:
	F = base.B2i32(au == 0)
k:
	d = l0 + 36
	G = l0 + 64
	av = *(*int32)(unsafe.Add(a, uint32(G)))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(av))))
	if uint32(l+-200) < 2 {
		goto g
	}
	if l == 244 {
		goto g
	}
	if l != 128 {
		goto d
	}
g:
	aw = 0
	ax = *(*int32)(unsafe.Add(a, _consts[0]))
	ay = *(*int32)(unsafe.Add(a, uint32(d)))
	H = *(*int32)(unsafe.Add(a, uint32(ay&-2+112)))
	if H == aw {
		goto m
	}
	I = H + 16
n:
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(I+13))))
	aB = *(*int32)(unsafe.Add(a, uint32(G)))
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(aB+1))))
	if aC&8 == 0 {
		goto d
	}
	if base.B2i32(aA == 0) == 0 {
		goto d
	}
	aD = 5
	*(*uint8)(unsafe.Add(a, uint32(l0+35))) = uint8(aD)
	J = *(*int32)(unsafe.Add(a, _consts[0]))
	K = J + 64
	aE = *(*int32)(unsafe.Add(a, uint32(K)))
	if aE != d {
		goto o
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l0+40)))
	*(*int32)(unsafe.Add(a, uint32(K))) = aF
	L = J + 68
	aG = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(L))) = aG + 1
o:
	N = 0
	*(*int32)(unsafe.Add(a, uint32(l0+40))) = N
	Fn4188(m, d)
	a = m.M
	O = l0 + 20
	i = *(*int32)(unsafe.Add(a, uint32(O)))
	if i == N {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = 0
	P = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < P {
		goto a
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = Q
	if Q != 0 {
		goto a
	}
	Fn2144(m, i)
	a = m.M
	return 20198636
b:
	return g
a:
	return 20198636
j:
	aq = *(*int32)(unsafe.Add(a, _consts[2]))
	z = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if z == 20180992 {
		goto p
	}
	A = 16901008
q:
	if z == 20180164 {
		goto r
	}
	B = A
s:
	Fn4116(m, aq, B)
	a = m.M
	return 0
i:
	am = 5
	*(*uint8)(unsafe.Add(a, uint32(k))) = uint8(am)
	r = *(*int32)(unsafe.Add(a, _consts[0]))
	s = r + 64
	an = *(*int32)(unsafe.Add(a, uint32(s)))
	t = l0 + 36
	if an != t {
		goto t
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l0+40)))
	*(*int32)(unsafe.Add(a, uint32(s))) = ao
	u = r + 68
	ap = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(u))) = ap + 1
t:
	v = 0
	*(*int32)(unsafe.Add(a, uint32(l0+40))) = v
	Fn4188(m, t)
	a = m.M
	w = l0 + 20
	h = *(*int32)(unsafe.Add(a, uint32(w)))
	if h == v {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = 0
	x = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < x {
		goto a
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = y
	if y != 0 {
		goto a
	}
	Fn2144(m, h)
	a = m.M
	return 20198636
p:
	A = 16901002
	goto q
r:
	B = 16901081
	goto s
d:
	if F != 0 {
		aH = 0
		aI = *(*int32)(unsafe.Add(a, _consts[14]))
		aJ = *(*int32)(unsafe.Add(a, _consts[0]))
		Fn4107(m, aJ, aI, aH)
		a = m.M
	}
	aK = 0
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	R = *(*int32)(unsafe.Add(a, _consts[15]))
	if R < 1073741824 {
		goto u
	}
	S = 20198637
v:
	n = l0 + 68
	aL = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = S
	T = 92
	U = e + T
	aM = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(U))) = l0 + 20
	*(*int32)(unsafe.Add(a, uint32(l0+24))) = aM
	aN = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = aN + 4
	aO = 0
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	aP = *(*int32)(unsafe.Add(a, uint32(o+T)))
	V = *(*int32)(unsafe.Add(a, uint32(aP)))
	if V == aO {
		goto c
	}
	if V == 20198636 {
		goto c
	}
	W = o + 88
	f = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(W))) = 0
	aQ = *(*int32)(unsafe.Add(a, uint32(f+4)))
	Fn4107(m, o, aQ, f)
	a = m.M
	X = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < X {
		goto c
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = Y
	if Y != 0 {
		goto c
	}
	Fn2144(m, f)
	a = m.M
c:
	aR = *(*int32)(unsafe.Add(a, uint32(e+8)))
	Z = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[16])))
	if Z != 0 {
		goto w
	}
	aS = Fn3728(m, e, d, 1)
	a = m.M
	b = aS
x:
	aU = *(*int32)(unsafe.Add(a, uint32(e+812)))
	if aU == 1 {
		goto y
	}
	aa = 20198636
	if b == aa {
		g = aa
		goto b
	}
	if b != 0 {
		g = b
		goto b
	}
z:
	p = 0
	aX = *(*int32)(unsafe.Add(a, _consts[14]))
	aY = *(*int32)(unsafe.Add(a, _consts[0]))
	ag = *(*int32)(unsafe.Add(a, uint32(aY+88)))
	if ag == p {
		ah = p
		goto A
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(ag+4)))
	ah = aZ
A:
	a0 = Fn4118(m, ah, aX)
	a = m.M
	if a0 == 0 {
		g = p
		goto b
	}
	ai = 0
	a1 = *(*int32)(unsafe.Add(a, _consts[0]))
	aj = a1 + 88
	j = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = ai
	if j == ai {
		goto e
	}
	ak = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ak {
		goto e
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = al
	if al != 0 {
		goto e
	}
	Fn2144(m, j)
	a = m.M
e:
	goto a
m:
	az = *(*int32)(unsafe.Add(a, uint32(ax+8)))
	I = az + 114036
	goto n
u:
	*(*int32)(unsafe.Add(a, _consts[15])) = R + 1
	S = 20198636
	goto v
w:
	aT = m.T0[Z].(func(*base.Module, int32, int32, int32) int32)(m, e, d, 1)
	a = m.M
	b = aT
	goto x
y:
	if b == 0 {
		goto z
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if ab == 20180992 {
		goto B
	}
	ac = 16795370
C:
	if ab == 20180164 {
		goto D
	}
	ad = ac
E:
	ae = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < ae {
		goto h
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = af
	if af != 0 {
		goto h
	}
	Fn2144(m, b)
	a = m.M
h:
	aV = 0
	aW = *(*int32)(unsafe.Add(a, _consts[17]))
	Fn4116(m, aW, ad)
	a = m.M
	g = aV
	goto b
B:
	ac = 16795364
	goto C
D:
	ad = 16795402
	goto E
}
func Fn1286(m *base.Module, l0 int32) int32 {
	a := m.M
	var G, c, t, u, H, I, v, l, d, J, f, w, K, L, x, n int32
	var N, i, g, O, b, j, P, o, y, Q, R, S, z, A, p, B int32
	var T, U, e, q, r, C, D, k, s, E, F, h int32
	_, _, _, _ = Q, R, T, U
	G = m.G0
	c = G - 16
	m.G0 = c
	t = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if t == 20179604 {
		goto f
	}
	if t != 20180164 {
		goto g
	}
f:
	u = Fn1256(m, l0, c)
	a = m.M
	if u != 0 {
		k = u
		goto c
	}
	h = -1
b:
	m.G0 = c + 16
	return h
c:
	s = 0
	E = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < E {
		h = s
		goto b
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = F
	if F != 0 {
		h = s
		goto b
	}
	Fn2144(m, k)
	a = m.M
	h = s
	goto b
g:
	H = Fn2158(m, l0, 20286208, c+12)
	a = m.M
	if !(-1 < H) {
		*(*int32)(unsafe.Add(a, uint32(c))) = l0
		I = m.G0
		v = 16
		l = I - v
		m.G0 = l
		*(*int32)(unsafe.Add(a, uint32(l)+12)) = c
		Fn4120(m, 16981691, c, 0)
		a = m.M
		m.G0 = l + v
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if d == 0 {
		h = 0
		goto b
	}
	J = 0
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	w = *(*int32)(unsafe.Add(a, uint32(d+4)))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(w+85))))
	if K&8 == J {
		goto h
	}
	L = *(*int32)(unsafe.Add(a, uint32(w+28)))
	x = *(*int32)(unsafe.Add(a, uint32(d+L)))
	if x != 0 {
		goto i
	}
h:
	n = 0
	N = Fn850(m, f, d, n, n, n)
	a = m.M
	q = N
j:
	r = *(*int32)(unsafe.Add(a, uint32(c)+12))
	C = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < C {
		goto d
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = D
	if D != 0 {
		goto d
	}
	Fn2144(m, r)
	a = m.M
d:
	if q != 0 {
		k = q
		goto c
	}
	h = -1
	goto b
i:
	i = 0
	g = m.T0[x].(func(*base.Module, int32, int32, int32, int32) int32)(m, d, i, i, i)
	a = m.M
	O = m.G0
	b = O - 64
	m.G0 = b
	j = *(*int32)(unsafe.Add(a, uint32(f+88)))
	if g != 0 {
		goto k
	}
	if j == 0 {
		goto l
	}
	P = *(*int32)(unsafe.Add(a, uint32(j+4)))
	if P != 0 {
		e = 0
		goto a
	}
l:
	o = 0
	y = *(*int32)(unsafe.Add(a, _consts[4]))
	if d == o {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	Q = Fn4108(m, f, y, 16878702, b+16)
	a = m.M
	e = o
a:
	m.G0 = b + 64
	q = e
	goto j
k:
	if j == 0 {
		e = g
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(j+4)))
	if S == 0 {
		e = g
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < z {
		goto e
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = A
	if A != 0 {
		goto e
	}
	Fn2144(m, g)
	a = m.M
e:
	p = 0
	B = *(*int32)(unsafe.Add(a, _consts[4]))
	if d == p {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = d
	T = Fn4133(m, f, B, 16797469, b+48)
	a = m.M
	e = p
	goto a
m:
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	R = Fn4108(m, f, y, 16878656, b)
	a = m.M
	e = o
	goto a
n:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = i
	U = Fn4133(m, f, B, 16797426, b+32)
	a = m.M
	e = p
	goto a
}
func Fn1781(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var o, az, b, I, aA, h, aB, J, K, y, L, N, s, O, z, t int32
	var P, aC, aD, aE, k, Q, c, aF, R, S, T, U, A, aG, aH, p int32
	var V, u, W, aI, aJ, aK, l, X, d, aL, Y, Z, aa, ab, B, aM int32
	var aN, C, ac, e, aO, ad, ae, D, af, ag, v, ah, E, w, ai, aP int32
	var aQ, aR, i, aj, ak, f, aS, al, am, an, ao, F, aT, aU, q, ap int32
	var x, aq, aV, aW, aX, j, ar, as, g, aY, at, au, av, aw, G, aZ int32
	var a0, H, ax, r, a1, a2, ay, n, a3, a4, a5, a6 int32
	o = l0 + 24
	az = *(*int32)(unsafe.Add(a, uint32(o)))
	b = az
a:
	I = int32(*(*uint8)(unsafe.Add(a, uint32(b+6))))
	if I == 0 {
		goto q
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if aA == 20225472 {
		goto r
	}
	h = b + 20
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(b+5))))
	J = int32(int64(h) + int64(int32(1)<<(uint(aB)%32)))
	K = -1
	y = b + 4
	L = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	N = int32(int64(K<<(uint(L)%32)) ^ int64(K))
	s = L
	O = l2
	z = l2
s:
	t = O & N
	P = s & 255
	if 7 < uint32(P) {
		goto t
	}
	aC = int32(*(*int8)(unsafe.Add(a, uint32(h+t))))
	k = aC
h:
	if k < 0 {
		goto u
	}
	Q = J + k<<3
	c = *(*int32)(unsafe.Add(a, uint32(Q)))
	aF = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if aF != l2 {
		p = s
		goto c
	}
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < R {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = R + 1
v:
	S = Fn2162(m, c, l1, 2)
	a = m.M
	T = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < T {
		goto i
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = U
	if U != 0 {
		goto i
	}
	Fn2144(m, c)
	a = m.M
i:
	if 0 <= S {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 0
	return -3
d:
	if I != 2 {
		goto x
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	a4 = *(*int32)(unsafe.Add(a, uint32(a3+n<<2+4)))
	*(*int32)(unsafe.Add(a, uint32(l3))) = a4
	return n
r:
	ay = Fn1778(m, b, l1, l2)
	a = m.M
	if 0 <= ay {
		n = ay
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 0
	return -1
j:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 0
	return -1
y:
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(b+5))))
	a2 = *(*int32)(unsafe.Add(a, uint32(int32(int64(e)+int64(int32(1)<<(uint(a1)%32)))+r*12+8)))
	*(*int32)(unsafe.Add(a, uint32(l3))) = a2
	return r
q:
	e = b + 20
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(b+5))))
	ad = int32(int64(e) + int64(int32(1)<<(uint(aO)%32)))
	ae = -1
	D = b + 4
	af = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	ag = int32(int64(ae<<(uint(af)%32)) ^ int64(ae))
	v = af
	ah = l2
	E = l2
z:
	w = ah & ag
	ai = v & 255
	if 7 < uint32(ai) {
		goto A
	}
	aP = int32(*(*int8)(unsafe.Add(a, uint32(e+w))))
	i = aP
k:
	if i < 0 {
		goto B
	}
	aj = ad + i*12
	ak = aj + 4
	f = *(*int32)(unsafe.Add(a, uint32(ak)))
	if f == l1 {
		r = i
		goto b
	}
	aS = *(*int32)(unsafe.Add(a, uint32(aj)))
	if aS != l2 {
		q = v
		goto e
	}
	al = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < al {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = al + 1
C:
	am = Fn2162(m, f, l1, 2)
	a = m.M
	an = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < an {
		goto l
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ao
	if ao != 0 {
		goto l
	}
	Fn2144(m, f)
	a = m.M
l:
	if 0 <= am {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 0
	return -3
t:
	if !(15 < uint32(P)) {
		aD = int32(*(*int16)(unsafe.Add(a, uint32(h+t<<1))))
		k = aD
		goto h
	}
	aE = *(*int32)(unsafe.Add(a, uint32(h+t<<2)))
	k = aE
	goto h
c:
	V = 5
	u = (int32(uint32(z)>>(uint(V)%32)) + t*V + 1) & N
	W = p & 255
	if 7 < uint32(W) {
		goto E
	}
	aI = int32(*(*int8)(unsafe.Add(a, uint32(h+u))))
	l = aI
m:
	if l < 0 {
		goto F
	}
	X = J + l<<3
	d = *(*int32)(unsafe.Add(a, uint32(X)))
	aL = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if aL != l2 {
		C = p
		goto f
	}
	Y = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < Y {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = Y + 1
G:
	Z = Fn2162(m, d, l1, 2)
	a = m.M
	aa = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aa {
		goto n
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ab
	if ab != 0 {
		goto n
	}
	Fn2144(m, d)
	a = m.M
n:
	if 0 <= Z {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 0
	return -3
u:
	if k != -1 {
		p = s
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 0
	return -1
w:
	A = *(*int32)(unsafe.Add(a, uint32(o)))
	if b != A {
		b = A
		goto a
	}
	aG = *(*int32)(unsafe.Add(a, uint32(Q)))
	if aG != c {
		b = A
		goto a
	}
	if S != 0 {
		n = k
		goto d
	}
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	p = aH
	goto c
E:
	if !(15 < uint32(W)) {
		aJ = int32(*(*int16)(unsafe.Add(a, uint32(h+u<<1))))
		l = aJ
		goto m
	}
	aK = *(*int32)(unsafe.Add(a, uint32(h+u<<2)))
	l = aK
	goto m
f:
	ac = int32(uint32(z) >> 10)
	s = C
	O = ac + u*5 + 1
	z = ac
	goto s
F:
	if l != -1 {
		C = p
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 0
	return -1
H:
	B = *(*int32)(unsafe.Add(a, uint32(o)))
	if b != B {
		b = B
		goto a
	}
	aM = *(*int32)(unsafe.Add(a, uint32(X)))
	if aM != d {
		b = B
		goto a
	}
	if Z != 0 {
		n = l
		goto d
	}
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	C = aN
	goto f
A:
	if !(15 < uint32(ai)) {
		aQ = int32(*(*int16)(unsafe.Add(a, uint32(e+w<<1))))
		i = aQ
		goto k
	}
	aR = *(*int32)(unsafe.Add(a, uint32(e+w<<2)))
	i = aR
	goto k
b:
	goto y
e:
	ap = 5
	x = (int32(uint32(E)>>(uint(ap)%32)) + w*ap + 1) & ag
	aq = q & 255
	if 7 < uint32(aq) {
		goto I
	}
	aV = int32(*(*int8)(unsafe.Add(a, uint32(e+x))))
	j = aV
o:
	if j < 0 {
		goto J
	}
	ar = ad + j*12
	as = ar + 4
	g = *(*int32)(unsafe.Add(a, uint32(as)))
	if g == l1 {
		r = j
		goto b
	}
	aY = *(*int32)(unsafe.Add(a, uint32(ar)))
	if aY != l2 {
		H = q
		goto g
	}
	at = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < at {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = at + 1
K:
	au = Fn2162(m, g, l1, 2)
	a = m.M
	av = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < av {
		goto p
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aw
	if aw != 0 {
		goto p
	}
	Fn2144(m, g)
	a = m.M
p:
	if 0 <= au {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 0
	return -3
B:
	if i == -1 {
		goto j
	}
	q = v
	goto e
D:
	F = *(*int32)(unsafe.Add(a, uint32(o)))
	if b != F {
		b = F
		goto a
	}
	aT = *(*int32)(unsafe.Add(a, uint32(ak)))
	if aT != f {
		b = F
		goto a
	}
	if am != 0 {
		r = i
		goto b
	}
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	q = aU
	goto e
I:
	if !(15 < uint32(aq)) {
		aW = int32(*(*int16)(unsafe.Add(a, uint32(e+x<<1))))
		j = aW
		goto o
	}
	aX = *(*int32)(unsafe.Add(a, uint32(e+x<<2)))
	j = aX
	goto o
g:
	ax = int32(uint32(E) >> 10)
	v = H
	ah = ax + x*5 + 1
	E = ax
	goto z
J:
	if j == -1 {
		goto j
	}
	H = q
	goto g
L:
	G = *(*int32)(unsafe.Add(a, uint32(o)))
	if b != G {
		b = G
		goto a
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(as)))
	if aZ != g {
		b = G
		goto a
	}
	if au != 0 {
		r = j
		goto b
	}
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	H = a0
	goto g
x:
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(b+5))))
	a6 = *(*int32)(unsafe.Add(a, uint32(int32(int64(b)+int64(int32(1)<<(uint(a5)%32)))+n<<3+24)))
	*(*int32)(unsafe.Add(a, uint32(l3))) = a6
	return n
}
func Fn2197(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d int32
	_ = d
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	b = *(*int32)(unsafe.Add(a, _consts[18]))
	if b == 0 {
	} else {
		c = *(*int32)(unsafe.Add(a, _consts[19]))
		d = m.T0[b].(func(*base.Module, int32, int32, int32) int32)(m, l0, 0, c)
		a = m.M
	}
	return
}
func Fn2484(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var bK, l, k, ad, bL, ae, t, u, f, v, bM, af, ag, ah, ai, aj int32
	var ak, w, al, bN, am, bO, n, an, j, x, y, z, ao, ap, aq, A int32
	var ar, bP, as, B, C, at, g, o, D, au, av, aw, ax, bQ, bR, ay int32
	var az, bS, bT, aA, E, F, bU, i, bV, aB, p, bW, bX, b, q, aC int32
	var G, H, aD, aE, aF, I, aG, bY, aH, J, K, aI, aJ, L, N, aK int32
	var aL, aM, O, aN, bZ, aO, P, Q, aP, R, S, b0, r, aQ, aR, T int32
	var aS, b1, s, U, d, aT, aU, aV, aW, aX, aY, V, aZ, a0, a1, b2 int32
	var a2, a3, W, a4, a5, a6, a7, a8, a9, ba, bb, bc, bd, X, be, b3 int32
	var bf, b4, h, bg, e, Y, bh, bi, b5, bj, b6, b7, bk, bl, bm, bn int32
	var bo, bp, bq, br, b8, bs, b9, bt, Z, bu, bv, bw, bx, by, bz, aa int32
	var bA, ca, bB, cb, bC, bD, bE, bF, ab, bG, bH, ac, bI, bJ, c int32
	_ = b0
	bK = m.G0
	l = bK - 16
	m.G0 = l
	if l0 != l1 {
		goto x
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if k == 20213584 {
		t = k
		goto i
	}
	if k == 20214160 {
		t = k
		goto i
	}
	ad = 20213584
	bL = Fn2627(m, k, ad)
	a = m.M
	if bL != 0 {
		goto y
	}
	ae = 20214160
z:
	t = ae
i:
	u = 0
	f = Fn2624(m, t, u)
	a = m.M
	if f == u {
		n = u
		goto b
	}
	v = 0
	*(*int32)(unsafe.Add(a, uint32(f+96))) = v
	*(*int64)(unsafe.Add(a, uint32(f+24))) = 4294967295
	*(*int32)(unsafe.Add(a, uint32(f+20))) = f + 32
	*(*int32)(unsafe.Add(a, uint32(f+16))) = 7
	*(*int64)(unsafe.Add(a, uint32(f+8))) = 0
	bM = Fn2476(m, f, l0)
	a = m.M
	if -1 < bM {
		goto A
	}
	af = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < af {
		n = v
		goto b
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ag
	if ag != 0 {
		n = v
		goto b
	}
	Fn2144(m, f)
	a = m.M
	an = 0
B:
	c = an
a:
	m.G0 = l + 16
	return c
x:
	j = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if j == 20213584 {
		g = j
		goto j
	}
	if j == 20214160 {
		g = j
		goto j
	}
	x = 20213584
	y = *(*int32)(unsafe.Add(a, uint32(j+172)))
	if y != 0 {
		goto C
	}
	z = j
D:
	if z != x {
		goto E
	}
	C = 1
k:
	if C != 0 {
		goto F
	}
	at = 20214160
G:
	g = at
j:
	o = 0
	D = *(*int32)(unsafe.Add(a, uint32(g+84)))
	au = 1
	av = int32(uint32(D)>>14)&au + base.B2i32(D&24 != o)
	aw = 3
	ax = av << (uint(aw) % 32)
	bQ = *(*int32)(unsafe.Add(a, uint32(g+16)))
	bR = *(*int32)(unsafe.Add(a, uint32(g+20)))
	ay = (bQ + bR*au + aw) & -4
	if D&4 == o {
		E = ay
		goto H
	}
	az = *(*int32)(unsafe.Add(a, uint32(g+444)))
	bS = *(*int32)(unsafe.Add(a, uint32(az+16)))
	bT = *(*int32)(unsafe.Add(a, uint32(az+12)))
	aA = bS + bT
	E = ay + aA<<2 + (aA+3)&-4 + 4
H:
	F = Fn2372(m, E+ax)
	a = m.M
	if F != 0 {
		goto I
	}
	bU = Fn4137(m)
	a = m.M
	b = bU
J:
	if b == 0 {
		c = o
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b+96))) = 0
	*(*int64)(unsafe.Add(a, uint32(b+24))) = 4294967295
	*(*int32)(unsafe.Add(a, uint32(b+20))) = b + 32
	*(*int32)(unsafe.Add(a, uint32(b+16))) = 7
	*(*int64)(unsafe.Add(a, uint32(b+8))) = 0
	q = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if q == 20213584 {
		goto d
	}
	if q == 20214160 {
		goto d
	}
	aC = 20213584
	G = *(*int32)(unsafe.Add(a, uint32(q+172)))
	if G != 0 {
		goto K
	}
	H = q
L:
	if H != aC {
		goto M
	}
	K = 1
l:
	if K != 0 {
		goto d
	}
	aI = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	aJ = 20214160
	L = *(*int32)(unsafe.Add(a, uint32(aI+172)))
	if L != 0 {
		goto N
	}
	N = aI
O:
	if N != aJ {
		goto P
	}
	Q = 1
m:
	if Q == 0 {
		goto Q
	}
d:
	aP = 12
	R = *(*int32)(unsafe.Add(a, uint32(l1+aP)))
	S = *(*int32)(unsafe.Add(a, uint32(l0+aP)))
	b0 = base.B2i32(S < R)
	if S < R {
		goto R
	}
	r = l1
S:
	aQ = *(*int32)(unsafe.Add(a, uint32(r+16)))
	if aQ < 0 {
		goto n
	}
	if S < R {
		goto T
	}
	aR = l0
U:
	T = 0
	aS = aQ
V:
	b1 = *(*int32)(unsafe.Add(a, uint32(r+20)))
	s = b1 + T<<3
	U = T
W:
	d = *(*int32)(unsafe.Add(a, uint32(s)))
	if d == 0 {
		goto X
	}
	if d != 20214372 {
		goto Y
	}
X:
	aT = U + 1
	if aT <= aS {
		s = s + 8
		U = aT
		goto W
	}
n:
	ba = *(*int32)(unsafe.Add(a, _consts[6]))
	bb = *(*int32)(unsafe.Add(a, uint32(ba+3836)))
	bc = bb + 4
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	X = b + -8
	*(*int32)(unsafe.Add(a, uint32(bd))) = X
	be = b + -4
	b3 = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bd | b3&3
	bf = ba + 3824
	b4 = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = b4 + 1
	*(*int32)(unsafe.Add(a, uint32(X))) = bb
	*(*int32)(unsafe.Add(a, uint32(bc))) = X
	c = b
	goto a
y:
	ae = ad
	goto z
b:
	an = n
	goto B
A:
	ah = *(*int32)(unsafe.Add(a, _consts[6]))
	ai = *(*int32)(unsafe.Add(a, uint32(ah+3836)))
	aj = ai + 4
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	w = f + -8
	*(*int32)(unsafe.Add(a, uint32(ak))) = w
	al = f + -4
	bN = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(al))) = ak | bN&3
	am = ah + 3824
	bO = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(am))) = bO + 1
	*(*int32)(unsafe.Add(a, uint32(w))) = ai
	*(*int32)(unsafe.Add(a, uint32(aj))) = w
	n = f
	goto b
e:
	C = B
	goto k
C:
	ap = 0
	aq = *(*int32)(unsafe.Add(a, uint32(y+8)))
	if aq < 1 {
		B = ap
		goto e
	}
	A = y + 16
	ar = aq
Z:
	bP = *(*int32)(unsafe.Add(a, uint32(A)))
	if bP == x {
		goto aa
	}
	as = ar + -1
	if as == 0 {
		B = ap
		goto e
	}
	A = A + 4
	ar = as
	goto Z
ab:
	B = 0
	goto e
E:
	ao = *(*int32)(unsafe.Add(a, uint32(z+128)))
	if ao != 0 {
		z = ao
		goto D
	}
	goto ab
aa:
	C = 1
	goto k
F:
	at = x
	goto G
I:
	if av == 0 {
		goto ac
	}
	*(*int64)(unsafe.Add(a, uint32(F))) = 0
ac:
	i = F + ax
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(g+85))))
	if bV&64 == 0 {
		goto ad
	}
	Fn4218(m, i)
	a = m.M
ad:
	aB = E + -8
	if aB == 0 {
		goto ae
	}
	base.MemoryFill(m, i+8, int32(0), aB)
ae:
	*(*int32)(unsafe.Add(a, uint32(i+4))) = g
	p = *(*int32)(unsafe.Add(a, uint32(g)))
	bW = *(*int32)(unsafe.Add(a, uint32(g+20)))
	if bW != 0 {
		goto af
	}
	if 1073741823 < p {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = p + 1
ag:
	Fn2197(m, i)
	a = m.M
ah:
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(g+84))))
	if bX&4 == 0 {
		goto ai
	}
	Fn1893(m, i, g)
	a = m.M
ai:
	b = i
	goto J
af:
	if 1073741823 < p {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = p + 1
aj:
	Fn2197(m, i)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i+8))) = o
	goto ah
Q:
	h = Fn571(m, l1)
	a = m.M
	if h == 0 {
		goto ak
	}
	bg = Fn572(m, h)
	a = m.M
	if bg == 0 {
		goto c
	}
	e = bg
al:
	Y = Fn2165(m, e)
	a = m.M
	if Y == -1 {
		goto f
	}
	bh = Fn2442(m, l0, e, Y, l+12)
	a = m.M
	if bh < 0 {
		goto f
	}
	if bh == 0 {
		goto o
	}
	bi = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bi {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = bi + 1
am:
	b5 = Fn2436(m, b, e, Y)
	a = m.M
	if b5 != 0 {
		goto f
	}
	bj = 12
	b6 = *(*int32)(unsafe.Add(a, uint32(b+bj)))
	b7 = *(*int32)(unsafe.Add(a, uint32(l0+bj)))
	if b6 < b7 {
		goto o
	}
	bk = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bk {
		goto c
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bl
	if bl != 0 {
		goto c
	}
	Fn2144(m, e)
	a = m.M
c:
	bp = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bp {
		goto p
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bq
	if bq != 0 {
		goto p
	}
	Fn2144(m, h)
	a = m.M
p:
	br = 0
	b8 = *(*int32)(unsafe.Add(a, _consts[0]))
	bs = *(*int32)(unsafe.Add(a, uint32(b8+88)))
	if bs == br {
		bt = br
		goto an
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(bs+4)))
	bt = b9
an:
	if bt == 0 {
		goto ao
	}
	Z = 0
	bu = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < bu {
		c = Z
		goto a
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = bv
	if bv != 0 {
		c = Z
		goto a
	}
	Fn2144(m, b)
	a = m.M
	c = Z
	goto a
g:
	K = J
	goto l
K:
	aE = 0
	aF = *(*int32)(unsafe.Add(a, uint32(G+8)))
	if aF < 1 {
		J = aE
		goto g
	}
	I = G + 16
	aG = aF
ap:
	bY = *(*int32)(unsafe.Add(a, uint32(I)))
	if bY == aC {
		goto aq
	}
	aH = aG + -1
	if aH == 0 {
		J = aE
		goto g
	}
	I = I + 4
	aG = aH
	goto ap
ar:
	J = 0
	goto g
M:
	aD = *(*int32)(unsafe.Add(a, uint32(H+128)))
	if aD != 0 {
		H = aD
		goto L
	}
	goto ar
aq:
	K = 1
	goto l
h:
	Q = P
	goto m
N:
	aL = 0
	aM = *(*int32)(unsafe.Add(a, uint32(L+8)))
	if aM < 1 {
		P = aL
		goto h
	}
	O = L + 16
	aN = aM
as:
	bZ = *(*int32)(unsafe.Add(a, uint32(O)))
	if bZ == aJ {
		goto at
	}
	aO = aN + -1
	if aO == 0 {
		P = aL
		goto h
	}
	O = O + 4
	aN = aO
	goto as
au:
	P = 0
	goto h
P:
	aK = *(*int32)(unsafe.Add(a, uint32(N+128)))
	if aK != 0 {
		N = aK
		goto O
	}
	goto au
at:
	Q = 1
	goto m
R:
	r = l0
	goto S
T:
	aR = l1
	goto U
Y:
	aU = *(*int32)(unsafe.Add(a, uint32(s+4)))
	aV = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aV {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aV + 1
av:
	aW = Fn2442(m, aR, d, aU, l+8)
	a = m.M
	if -1 < aW {
		goto aw
	}
	aX = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aX {
		goto q
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = aY
	if aY != 0 {
		goto q
	}
	Fn2144(m, b)
	a = m.M
q:
	V = 0
	aZ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aZ {
		c = V
		goto a
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a0
	if a0 != 0 {
		c = V
		goto a
	}
	Fn2144(m, d)
	a = m.M
	c = V
	goto a
aw:
	if aW == 0 {
		goto r
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a1 {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = a1 + 1
ax:
	b2 = Fn2436(m, b, d, aU)
	a = m.M
	if b2 == 0 {
		goto r
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < a2 {
		goto s
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = a3
	if a3 != 0 {
		goto s
	}
	Fn2144(m, b)
	a = m.M
s:
	W = 0
	a4 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a4 {
		c = W
		goto a
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a5
	if a5 != 0 {
		c = W
		goto a
	}
	Fn2144(m, d)
	a = m.M
	c = W
	goto a
r:
	a6 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a6 {
		goto t
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a7
	if a7 != 0 {
		goto t
	}
	Fn2144(m, d)
	a = m.M
t:
	a8 = U + 1
	a9 = *(*int32)(unsafe.Add(a, uint32(r+16)))
	if a8 <= a9 {
		T = a8
		aS = a9
		goto V
	}
	goto n
ak:
	ac = 0
	bI = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < bI {
		c = ac
		goto a
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = bJ
	if bJ != 0 {
		c = ac
		goto a
	}
	Fn2144(m, b)
	a = m.M
	c = ac
	goto a
f:
	bC = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bC {
		goto u
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bD
	if bD != 0 {
		goto u
	}
	Fn2144(m, h)
	a = m.M
u:
	bE = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < bE {
		goto v
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = bF
	if bF != 0 {
		goto v
	}
	Fn2144(m, b)
	a = m.M
v:
	ab = 0
	bG = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bG {
		c = ab
		goto a
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bH
	if bH != 0 {
		c = ab
		goto a
	}
	Fn2144(m, e)
	a = m.M
	c = ab
	goto a
o:
	bm = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bm {
		goto w
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bn
	if bn != 0 {
		goto w
	}
	Fn2144(m, e)
	a = m.M
w:
	bo = Fn572(m, h)
	a = m.M
	if bo != 0 {
		e = bo
		goto al
	}
	goto c
ao:
	bw = *(*int32)(unsafe.Add(a, _consts[6]))
	bx = *(*int32)(unsafe.Add(a, uint32(bw+3836)))
	by = bx + 4
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	aa = b + -8
	*(*int32)(unsafe.Add(a, uint32(bz))) = aa
	bA = b + -4
	ca = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bz | ca&3
	bB = bw + 3824
	cb = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = cb + 1
	*(*int32)(unsafe.Add(a, uint32(aa))) = bx
	*(*int32)(unsafe.Add(a, uint32(by))) = aa
	c = b
	goto a
}
func Fn2974(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bp, d, bq, br, F, bs, bt, u, bu, ad, ae, b, G, H, bv, bw int32
	var af, v, bx, by, bz, I, ag, ah, bA, s, p, ai, J, w, K, aj int32
	var ak, L, al, bB, n, j, x, N, k, bC, bD, bE, bF, q, am, bG int32
	var an, ao, ap, l, aq, ar, t, as, e, f, at, bH, au, bI, av, bJ int32
	var aw, bK, ax, bL, ay, bM, az, bN, aA, bO, aB, O, P, aC, aD, aE int32
	var Q, R, aF, bP, aG, aH, aI, aJ, B, y, C, D, aK, aL, g, h int32
	var aM, bQ, aN, bR, aO, bS, aP, bT, aQ, bU, aR, bV, aS, bW, aT, bX int32
	var aU, aV, S, aW, aX, aY, T, aZ, U, bY, a0, a1, a2, V, bZ, W int32
	var a3, a4, o, c, z, X, Y, a5, b0, a6, a7, b1, Z, a8, a9, ba int32
	var b2, b3, i, b4, b5, bb, bc, b6, bd, be, bf, bg, A, bh, bi, b7 int32
	var bj, aa, bk, bl, b8, ab, bm, b9, ca, cb, ac, E, bn, bo, cc, r int32
	_, _ = bv, bz
	bp = m.G0
	d = bp - 16
	m.G0 = d
	if l2 < 2147483645 {
		goto o
	}
	bq = 0
	br = *(*int32)(unsafe.Add(a, _consts[12]))
	Fn4116(m, br, 16929121)
	a = m.M
	r = bq
b:
	m.G0 = d + 16
	return r
o:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+uint32(_consts[20]))))
	if 16 < uint32(F) {
		goto p
	}
	if int32(1)<<(uint(F)%32)&66820 != 0 {
		goto q
	}
p:
	bs = 0
	bt = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4116(m, bt, 17000182)
	a = m.M
	b = bs
f:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = b
	G = 0
	if b == G {
		r = G
		goto b
	}
	H = *(*int32)(unsafe.Add(a, uint32(b)))
	if H == 1 {
		goto r
	}
	if 1073741823 < H {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = H + -1
s:
	bv = 0
	bw = m.G0
	af = 16
	v = bw - af
	m.G0 = v
	*(*int32)(unsafe.Add(a, uint32(v))) = 16961124
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = 242
	bx = *(*int32)(unsafe.Add(a, _consts[0]))
	by = *(*int32)(unsafe.Add(a, _consts[4]))
	bz = Fn4108(m, bx, by, 16879944, v)
	a = m.M
	m.G0 = v + af
	r = G
	goto b
q:
	u = Fn507(m, l0)
	a = m.M
	if u == 0 {
		b = 0
		goto f
	}
	bu = Fn1681(m, u, F)
	a = m.M
	ad = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ad {
		goto g
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ae
	if ae != 0 {
		goto g
	}
	Fn2144(m, u)
	a = m.M
g:
	b = bu
	goto f
r:
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+uint32(_consts[21]))))
	ag = *(*int32)(unsafe.Add(a, uint32(b+16)))
	if ag&32 == 0 {
		goto t
	}
	if ag&64 != 0 {
		goto u
	}
	ah = 28
v:
	s = b + ah
w:
	p = *(*int32)(unsafe.Add(a, uint32(b+8)))
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	J = base.B2i32(ai == 45)
	w = I | J
	K = p - w
	if l1 == 0 {
		goto x
	}
	n = s
	j = w
	x = p
c:
	if K < l2 {
		goto y
	}
	o = n
	c = x
	z = b
d:
	if l3 != 88 {
		i = z
		goto h
	}
	if c < 1 {
		i = z
		goto h
	}
	if c == 1 {
		a8 = 0
		goto z
	}
	X = 0
A:
	Y = o + X
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	if 23 < uint32((a5+-97)&255) {
		goto B
	}
	b0 = a5 + -32
	*(*uint8)(unsafe.Add(a, uint32(Y))) = uint8(b0)
B:
	a6 = Y + 1
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(a6))))
	if 23 < uint32((a7+-97)&255) {
		goto C
	}
	b1 = a7 + -32
	*(*uint8)(unsafe.Add(a, uint32(a6))) = uint8(b1)
C:
	Z = X + 2
	if c&2147483646 != Z {
		X = Z
		goto A
	}
	if c&1 == 0 {
		goto i
	}
	a8 = Z
z:
	a9 = o + a8
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(a9))))
	if 23 < uint32((ba+-97)&255) {
		goto i
	}
	b2 = ba + -32
	*(*uint8)(unsafe.Add(a, uint32(a9))) = uint8(b2)
i:
	b3 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	i = b3
h:
	b4 = *(*int32)(unsafe.Add(a, uint32(i+4)))
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(b4+87))))
	if b5&16 == 0 {
		goto D
	}
	bb = *(*int32)(unsafe.Add(a, uint32(i+16)))
	if bb&32 == 0 {
		goto E
	}
	if bb&64 != 0 {
		goto F
	}
	bc = 28
G:
	bd = i + bc
H:
	if o == bd {
		goto I
	}
D:
	if c != 1 {
		goto J
	}
	be = int32(*(*int8)(unsafe.Add(a, uint32(o))))
	bf = be & 255
	if be < 0 {
		goto K
	}
	bg = bf*24 + 20302276
L:
	aa = bg
j:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aa
	bk = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bk {
		goto a
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bl
	if bl != 0 {
		goto a
	}
	Fn2144(m, i)
	a = m.M
a:
	cc = *(*int32)(unsafe.Add(a, uint32(d)+12))
	r = cc
	goto b
t:
	bA = *(*int32)(unsafe.Add(a, uint32(b+28)))
	s = bA
	goto w
u:
	ah = 20
	goto v
x:
	switch l3 + -111 {
	case 0, 9:
		goto M
	case 1, 2, 3, 4, 5, 6, 7, 8:
		n = s
		j = w
		x = p
		goto c
	default:
	}
	if l3 != 88 {
		n = s
		j = w
		x = p
		goto c
	}
M:
	aj = -2
	ak = p + aj
	L = s + 2
	al = w + aj
	if ai != 45 {
		n = L
		j = al
		x = ak
		goto c
	}
	bB = 45
	*(*uint8)(unsafe.Add(a, uint32(L))) = uint8(bB)
	n = L
	j = al
	x = ak
	goto c
y:
	N = 0
	k = j + l2
	if -1 < k {
		goto N
	}
	bC = 0
	bD = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4116(m, bD, 16907759)
	a = m.M
	l = bC
e:
	if l != 0 {
		goto O
	}
	aq = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aq {
		r = N
		goto b
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = ar
	if ar != 0 {
		r = N
		goto b
	}
	Fn2144(m, b)
	a = m.M
	r = N
	goto b
O:
	t = l + 16
	if 1 <= j {
		goto P
	}
	B = n
	y = t
k:
	C = l2 - K
	if C < 1 {
		D = y
		goto Q
	}
	if C == 0 {
		goto R
	}
	base.MemoryFill(m, y, int32(48), C)
R:
	D = y + C
Q:
	if K < 1 {
		V = D
		goto l
	}
	aK = p - (J + I)
	aL = aK & 7
	if 4294967288 < uint32(J-p+I) {
		aX = B
		aY = D
		goto S
	}
	g = B
	h = D
	aM = aK & -8
T:
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(bQ)
	aN = 1
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(g+aN))))
	*(*uint8)(unsafe.Add(a, uint32(h+aN))) = uint8(bR)
	aO = 2
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(g+aO))))
	*(*uint8)(unsafe.Add(a, uint32(h+aO))) = uint8(bS)
	aP = 3
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(g+aP))))
	*(*uint8)(unsafe.Add(a, uint32(h+aP))) = uint8(bT)
	aQ = 4
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(g+aQ))))
	*(*uint8)(unsafe.Add(a, uint32(h+aQ))) = uint8(bU)
	aR = 5
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(g+aR))))
	*(*uint8)(unsafe.Add(a, uint32(h+aR))) = uint8(bV)
	aS = 6
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(g+aS))))
	*(*uint8)(unsafe.Add(a, uint32(h+aS))) = uint8(bW)
	aT = 7
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(g+aT))))
	*(*uint8)(unsafe.Add(a, uint32(h+aT))) = uint8(bX)
	aU = 8
	aV = g + aU
	S = h + aU
	aW = aM + -8
	if aW != 0 {
		g = aV
		h = S
		aM = aW
		goto T
	}
	if aL == 0 {
		V = S
		goto l
	}
	aX = aV
	aY = S
S:
	T = aX
	aZ = aL
	U = aY
U:
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	*(*uint8)(unsafe.Add(a, uint32(U))) = uint8(bY)
	a0 = 1
	a1 = U + a0
	a2 = aZ + -1
	if a2 != 0 {
		T = T + a0
		aZ = a2
		U = a1
		goto U
	}
	V = a1
l:
	bZ = 0
	*(*uint8)(unsafe.Add(a, uint32(V))) = uint8(bZ)
	W = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l
	a3 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < a3 {
		o = t
		c = k
		z = l
		goto d
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = a4
	if a4 != 0 {
		o = t
		c = k
		z = l
		goto d
	}
	Fn2144(m, W)
	a = m.M
	o = t
	c = k
	z = l
	goto d
N:
	if k == 0 {
		l = 20268832
		goto e
	}
	if !(uint32(k) < 2147483631) {
		bE = 0
		bF = *(*int32)(unsafe.Add(a, _consts[12]))
		Fn4116(m, bF, 16928966)
		a = m.M
		l = bE
		goto e
	}
	q = Fn2372(m, k+17)
	a = m.M
	if q == 0 {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(q+4))) = 20154224
	am = *(*int32)(unsafe.Add(a, _consts[13]))
	if 1073741823 < am {
		goto W
	}
	*(*int32)(unsafe.Add(a, _consts[13])) = am + 1
W:
	Fn2197(m, q)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(q+8))) = k
	bG = 0
	*(*uint8)(unsafe.Add(a, uint32(q+k+16))) = uint8(bG)
	ao = q
X:
	ap = ao
Y:
	l = ap
	goto e
V:
	an = Fn4137(m)
	a = m.M
	if an != 0 {
		ao = an
		goto X
	}
	ap = 0
	goto Y
P:
	as = j & 7
	if 8 <= uint32(j) {
		goto Z
	}
	aD = n
	aE = t
aa:
	Q = aD
	R = aE
	aF = as
ab:
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	*(*uint8)(unsafe.Add(a, uint32(R))) = uint8(bP)
	aG = 1
	aH = R + aG
	aI = Q + aG
	aJ = aF + -1
	if aJ != 0 {
		Q = aI
		R = aH
		aF = aJ
		goto ab
	}
	B = aI
	y = aH
	goto k
Z:
	e = n
	f = t
	at = j & 2147483640
ac:
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(bH)
	au = 1
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(e+au))))
	*(*uint8)(unsafe.Add(a, uint32(f+au))) = uint8(bI)
	av = 2
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(e+av))))
	*(*uint8)(unsafe.Add(a, uint32(f+av))) = uint8(bJ)
	aw = 3
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(e+aw))))
	*(*uint8)(unsafe.Add(a, uint32(f+aw))) = uint8(bK)
	ax = 4
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(e+ax))))
	*(*uint8)(unsafe.Add(a, uint32(f+ax))) = uint8(bL)
	ay = 5
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(e+ay))))
	*(*uint8)(unsafe.Add(a, uint32(f+ay))) = uint8(bM)
	az = 6
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(e+az))))
	*(*uint8)(unsafe.Add(a, uint32(f+az))) = uint8(bN)
	aA = 7
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(e+aA))))
	*(*uint8)(unsafe.Add(a, uint32(f+aA))) = uint8(bO)
	aB = 8
	O = e + aB
	P = f + aB
	aC = at + -8
	if aC != 0 {
		e = O
		f = P
		at = aC
		goto ac
	}
	if as == 0 {
		B = O
		y = P
		goto k
	}
	aD = O
	aE = P
	goto aa
I:
	b8 = *(*int32)(unsafe.Add(a, uint32(i+8)))
	if c == b8 {
		goto a
	}
	ab = d + 12
	if ab != 0 {
		goto ad
	}
	Fn4147(m, 16960939, 1814)
	a = m.M
	ac = -1
m:
	if -1 < ac {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if E == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 0
	bn = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bn {
		goto a
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bo
	if bo != 0 {
		goto a
	}
	Fn2144(m, E)
	a = m.M
	goto a
E:
	b6 = *(*int32)(unsafe.Add(a, uint32(i+28)))
	bd = b6
	goto H
F:
	bc = 20
	goto G
J:
	A = Fn3042(m, c, 127)
	a = m.M
	if A != 0 {
		goto ae
	}
	aa = 0
	goto j
K:
	bg = bf<<5 + 20301252
	goto L
ae:
	bh = *(*int32)(unsafe.Add(a, uint32(A+16)))
	if bh&32 == 0 {
		goto af
	}
	if bh&64 != 0 {
		goto ag
	}
	bi = 28
ah:
	bj = A + bi
ai:
	if c == 0 {
		goto aj
	}
	base.MemoryCopy(m, bj, o, c)
aj:
	aa = A
	goto j
af:
	b7 = *(*int32)(unsafe.Add(a, uint32(A+28)))
	bj = b7
	goto ai
ag:
	bi = 20
	goto ah
ad:
	bm = *(*int32)(unsafe.Add(a, uint32(ab)))
	if bm == 0 {
		goto n
	}
	if c < 0 {
		goto n
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(bm+4)))
	ca = *(*int32)(unsafe.Add(a, uint32(b9+84)))
	if ca&268435456 != 0 {
		goto ak
	}
n:
	Fn4147(m, 16960939, 1820)
	a = m.M
	ac = -1
	goto m
ak:
	cb = Fn3046(m, ab, c)
	a = m.M
	ac = cb
	goto m
}
func Fn2986(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	a := m.M
	var d, b, y, h, z, A, B, C, al, bo, o, am, D, an, E, ao int32
	var ap, F, aq, G, ar, bp, bq, br, H, i, bs, I, as, at, bt, J int32
	var bu, bv, c, K, bw, au, bx, by, av, aw, bz, ax, ay, az, j, bA int32
	var bB, aA, aB, bC, bD, L, aC, aD, bE, bF, aE, bG, aF, aG, e, bH int32
	var bI, aH, aI, bJ, bK, aJ, bL, bM, aK, bN, bO, N, aL, aM, p, bP int32
	var bQ, aN, f, bR, aO, k, O, P, Q, R, aP, bS, q, aQ, S, aR int32
	var T, aS, aT, U, aU, V, aV, bT, bU, aW, aX, bV, bW, bX, bY, aY int32
	var bZ, b0, W, r, aZ, X, Y, b1, g, b2, b3, b4, Z, s, b5, l int32
	var a0, aa, t, b6, ab, a1, a2, b7, b8, a3, b9, ca, cb, a4, u, a5 int32
	var ac, a6, a7, cc, cd, ce, cf, a8, cg, ch, a9, ci, ba, ad, bb, bc int32
	var cj, ck, bd, cl, cm, be, v, ae, bf, n, af, ag, bg, cn, w, bh int32
	var ah, bi, ai, bj, bk, aj, bl, ak, bm, bn, co, cp, x, cq int32
	_, _, _ = bv, b9, ck
	d = l6
	b = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	y = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	if h == 0 {
		goto j
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)))
	A = l0 + 20
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	C = *(*int32)(unsafe.Add(a, uint32(z+16)))
	if C&32 == 0 {
		goto k
	}
	if C&64 != 0 {
		goto l
	}
	al = 28
m:
	o = z + al
n:
	switch int32(uint32(C)>>2)&7 + -1 {
	default:
	case 1:
		goto o
	case 2:
		goto p
	case 3:
		goto q
	}
	if h == 0 {
		goto c
	}
	base.MemoryFill(m, o+B, d, h)
r:
	bp = *(*int32)(unsafe.Add(a, uint32(A)))
	bq = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(A))) = bp + bq
j:
	br = *(*int32)(unsafe.Add(a, uint32(l1+20)))
	if br != 1 {
		goto s
	}
	H = int32(*(*int8)(unsafe.Add(a, uint32(l1+16))))
	i = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	switch y + -1 {
	case 0:
		goto t
	case 1:
		goto u
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(b+i<<2))) = H
	I = i
f:
	*(*int32)(unsafe.Add(a, uint32(l0+20))) = I + 1
s:
	as = l1 + 4
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	if at == 0 {
		goto v
	}
	bt = *(*int32)(unsafe.Add(a, uint32(l0)))
	J = l0 + 20
	bu = *(*int32)(unsafe.Add(a, uint32(J)))
	bv = Fn3043(m, bt, bu, l4, l5, at, 0)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(as)))
	if l8 == 0 {
		f = c
		goto a
	}
	if c < 1 {
		f = c
		goto a
	}
	switch y + -1 {
	case 0:
		goto w
	case 1:
		goto x
	default:
	}
	aE = c & 3
	bG = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	aF = bG << 2
	if uint32(c) < 4 {
		aL = 0
		goto y
	}
	aG = 0
	e = b + aF
z:
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(bH)+uint32(_consts[22]))))
	*(*int32)(unsafe.Add(a, uint32(e))) = bI
	aH = 4
	aI = e + aH
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(aI))))
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(bJ)+uint32(_consts[22]))))
	*(*int32)(unsafe.Add(a, uint32(aI))) = bK
	aJ = e + 8
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(aJ))))
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(bL)+uint32(_consts[22]))))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = bM
	aK = e + 12
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(aK))))
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(bN)+uint32(_consts[22]))))
	*(*int32)(unsafe.Add(a, uint32(aK))) = bO
	N = aG + aH
	if c&2147483644 != N {
		aG = N
		e = e + 16
		goto z
	}
	if aE == 0 {
		f = c
		goto a
	}
	aL = N
y:
	aM = aE
	p = b + (aL<<2 + aF)
A:
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(bP)+uint32(_consts[22]))))
	*(*int32)(unsafe.Add(a, uint32(p))) = bQ
	aN = aM + -1
	if aN != 0 {
		aM = aN
		p = p + 4
		goto A
	}
	f = c
a:
	bR = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(J))) = bR + f
v:
	aO = l1 + 8
	k = *(*int32)(unsafe.Add(a, uint32(aO)))
	if k == 0 {
		goto B
	}
	O = *(*int32)(unsafe.Add(a, uint32(l0)))
	P = l0 + 20
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	R = *(*int32)(unsafe.Add(a, uint32(O+16)))
	if R&32 == 0 {
		goto C
	}
	if R&64 != 0 {
		goto D
	}
	aP = 28
E:
	q = O + aP
F:
	switch int32(uint32(R)>>2)&7 + -1 {
	default:
	case 1:
		goto G
	case 2:
		goto H
	case 3:
		goto I
	}
	if k == 0 {
		goto d
	}
	base.MemoryFill(m, q+Q, d, k)
J:
	bT = *(*int32)(unsafe.Add(a, uint32(P)))
	bU = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(P))) = bT + bU
B:
	aW = *(*int32)(unsafe.Add(a, uint32(l1+44)))
	if aW == 0 {
		W = l3
		goto K
	}
	aX = -1
	bV = *(*int32)(unsafe.Add(a, uint32(l1+24)))
	bW = *(*int32)(unsafe.Add(a, uint32(l1+48)))
	bX = *(*int32)(unsafe.Add(a, uint32(l7+12)))
	bY = *(*int32)(unsafe.Add(a, uint32(l7+4)))
	aY = 0
	bZ = Fn2992(m, l0, bV, l2, l3, aW, bW, bX, bY, aY, aY)
	a = m.M
	if bZ == aX {
		x = aX
		goto e
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(l1+44)))
	W = b0 + l3
K:
	r = *(*int32)(unsafe.Add(a, uint32(l1+24)))
	if l8 == 0 {
		aa = r
		goto g
	}
	if r < 1 {
		aa = r
		goto g
	}
	aZ = y + -1
	X = 0
	Y = r
L:
	b1 = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	g = X + b1
	switch aZ {
	case 0:
		goto M
	case 1:
		goto N
	default:
	}
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(b+g<<2))))
	Z = b4
h:
	s = int32(*(*int8)(unsafe.Add(a, uint32(Z&255)+uint32(_consts[22]))))
	if s < 0 {
		goto O
	}
	switch aZ {
	case 0:
		goto P
	case 1:
		goto Q
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(b+g<<2))) = s
	l = Y
i:
	a0 = X + 1
	if a0 < l {
		X = a0
		Y = l
		goto L
	}
	aa = l
g:
	t = l0 + 20
	b6 = *(*int32)(unsafe.Add(a, uint32(t)))
	ab = b6 + aa
	*(*int32)(unsafe.Add(a, uint32(t))) = ab
	a1 = l1 + 28
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	if a2 == 0 {
		u = W
		a5 = ab
		goto R
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(l0)))
	b8 = *(*int32)(unsafe.Add(a, uint32(l7)))
	a3 = 0
	b9 = Fn3043(m, b7, ab, b8, a3, a2, a3)
	a = m.M
	ca = *(*int32)(unsafe.Add(a, uint32(t)))
	cb = *(*int32)(unsafe.Add(a, uint32(a1)))
	a4 = ca + cb
	*(*int32)(unsafe.Add(a, uint32(t))) = a4
	u = W + 1
	a5 = a4
R:
	ac = *(*int32)(unsafe.Add(a, uint32(l1+36)))
	if ac == 0 {
		ba = u
		ad = a5
		goto S
	}
	a6 = -1
	a7 = l1 + 40
	cc = *(*int32)(unsafe.Add(a, uint32(a7)))
	cd = *(*int32)(unsafe.Add(a, uint32(l7+12)))
	ce = *(*int32)(unsafe.Add(a, uint32(l7+8)))
	cf = Fn2992(m, l0, cc, l2, u, ac, ac, cd, ce, 0, 1)
	a = m.M
	if cf == a6 {
		x = a6
		goto e
	}
	a8 = l0 + 20
	cg = *(*int32)(unsafe.Add(a, uint32(a8)))
	ch = *(*int32)(unsafe.Add(a, uint32(a7)))
	a9 = cg + ch
	*(*int32)(unsafe.Add(a, uint32(a8))) = a9
	ci = *(*int32)(unsafe.Add(a, uint32(l1+36)))
	ba = ci + u
	ad = a9
S:
	bb = l1 + 32
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	if bc == 0 {
		v = ad
		goto T
	}
	cj = *(*int32)(unsafe.Add(a, uint32(l0)))
	ck = Fn3043(m, cj, ad, l2, ba, bc, 0)
	a = m.M
	bd = l0 + 20
	cl = *(*int32)(unsafe.Add(a, uint32(bd)))
	cm = *(*int32)(unsafe.Add(a, uint32(bb)))
	be = cl + cm
	*(*int32)(unsafe.Add(a, uint32(bd))) = be
	v = be
T:
	ae = 0
	bf = l1 + 12
	n = *(*int32)(unsafe.Add(a, uint32(bf)))
	if n == ae {
		x = ae
		goto e
	}
	af = *(*int32)(unsafe.Add(a, uint32(l0)))
	ag = *(*int32)(unsafe.Add(a, uint32(af+16)))
	if ag&32 == 0 {
		goto U
	}
	if ag&64 != 0 {
		goto V
	}
	bg = 28
W:
	w = af + bg
X:
	switch int32(uint32(ag)>>2)&7 + -1 {
	default:
	case 1:
		goto Y
	case 2:
		goto Z
	case 3:
		goto aa
	}
	if n == 0 {
		goto b
	}
	base.MemoryFill(m, w+v, d, n)
ab:
	bn = l0 + 20
	co = *(*int32)(unsafe.Add(a, uint32(bn)))
	cp = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = co + cp
	x = ae
e:
	return x
k:
	bo = *(*int32)(unsafe.Add(a, uint32(z+28)))
	o = bo
	goto n
l:
	al = 20
	goto m
p:
	base.Wasm_trap_unreachable()
	for {
	}
c:
	goto r
q:
	ap = 2
	F = o + B<<(uint(ap)%32)
	aq = F + h<<(uint(ap)%32)
	if uint32(aq) <= uint32(F) {
		goto c
	}
	G = F
ac:
	*(*int32)(unsafe.Add(a, uint32(G))) = d
	ar = G + 4
	if uint32(ar) < uint32(aq) {
		G = ar
		goto ac
	}
	goto c
o:
	am = 1
	D = o + B<<(uint(am)%32)
	an = D + h<<(uint(am)%32)
	if uint32(an) <= uint32(D) {
		goto c
	}
	E = D
ad:
	*(*uint16)(unsafe.Add(a, uint32(E))) = uint16(d)
	ao = E + 2
	if uint32(ao) < uint32(an) {
		E = ao
		goto ad
	}
	goto c
u:
	*(*uint16)(unsafe.Add(a, uint32(b+i<<1))) = uint16(H)
	I = i
	goto f
t:
	*(*uint8)(unsafe.Add(a, uint32(b+i))) = uint8(H)
	bs = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	I = bs
	goto f
x:
	bz = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	ax = 1
	ay = b + bz<<(uint(ax)%32)
	if c == ax {
		aC = 0
		goto ae
	}
	az = 0
	j = ay
af:
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(bA)+uint32(_consts[22]))))
	*(*uint16)(unsafe.Add(a, uint32(j))) = uint16(bB)
	aA = 2
	aB = j + aA
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(aB))))
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(bC)+uint32(_consts[22]))))
	*(*uint16)(unsafe.Add(a, uint32(aB))) = uint16(bD)
	L = az + aA
	if c&2147483646 != L {
		az = L
		j = j + 4
		goto af
	}
	if c&1 == 0 {
		f = c
		goto a
	}
	aC = L
ae:
	aD = ay + aC<<1
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(aD))))
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(bE)+uint32(_consts[22]))))
	*(*uint16)(unsafe.Add(a, uint32(aD))) = uint16(bF)
	f = c
	goto a
w:
	K = 0
ag:
	bw = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	au = b + (K + bw)
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(au))))
	by = int32(*(*uint8)(unsafe.Add(a, uint32(bx)+uint32(_consts[22]))))
	*(*uint8)(unsafe.Add(a, uint32(au))) = uint8(by)
	av = K + 1
	aw = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if av < aw {
		K = av
		goto ag
	}
	f = aw
	goto a
C:
	bS = *(*int32)(unsafe.Add(a, uint32(O+28)))
	q = bS
	goto F
D:
	aP = 20
	goto E
H:
	base.Wasm_trap_unreachable()
	for {
	}
d:
	goto J
I:
	aT = 2
	U = q + Q<<(uint(aT)%32)
	aU = U + k<<(uint(aT)%32)
	if uint32(aU) <= uint32(U) {
		goto d
	}
	V = U
ah:
	*(*int32)(unsafe.Add(a, uint32(V))) = d
	aV = V + 4
	if uint32(aV) < uint32(aU) {
		V = aV
		goto ah
	}
	goto d
G:
	aQ = 1
	S = q + Q<<(uint(aQ)%32)
	aR = S + k<<(uint(aQ)%32)
	if uint32(aR) <= uint32(S) {
		goto d
	}
	T = S
ai:
	*(*uint16)(unsafe.Add(a, uint32(T))) = uint16(d)
	aS = T + 2
	if uint32(aS) < uint32(aR) {
		T = aS
		goto ai
	}
	goto d
O:
	cq = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4116(m, cq, 16796184)
	a = m.M
	return -1
N:
	b3 = int32(*(*uint16)(unsafe.Add(a, uint32(b+g<<1))))
	Z = b3
	goto h
M:
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(b+g))))
	Z = b2
	goto h
Q:
	*(*uint16)(unsafe.Add(a, uint32(b+g<<1))) = uint16(s)
	l = Y
	goto i
P:
	*(*uint8)(unsafe.Add(a, uint32(b+g))) = uint8(s)
	b5 = *(*int32)(unsafe.Add(a, uint32(l1+24)))
	l = b5
	goto i
U:
	cn = *(*int32)(unsafe.Add(a, uint32(af+28)))
	w = cn
	goto X
V:
	bg = 20
	goto W
Z:
	base.Wasm_trap_unreachable()
	for {
	}
b:
	goto ab
aa:
	bk = 2
	aj = w + v<<(uint(bk)%32)
	bl = aj + n<<(uint(bk)%32)
	if uint32(bl) <= uint32(aj) {
		goto b
	}
	ak = aj
aj:
	*(*int32)(unsafe.Add(a, uint32(ak))) = d
	bm = ak + 4
	if uint32(bm) < uint32(bl) {
		ak = bm
		goto aj
	}
	goto b
Y:
	bh = 1
	ah = w + v<<(uint(bh)%32)
	bi = ah + n<<(uint(bh)%32)
	if uint32(bi) <= uint32(ah) {
		goto b
	}
	ai = ah
ak:
	*(*uint16)(unsafe.Add(a, uint32(ai))) = uint16(d)
	bj = ai + 2
	if uint32(bj) < uint32(bi) {
		ai = bj
		goto ak
	}
	goto b
	goto b
}
func Fn3741(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var az, b, aA, e, aB, A, i, f, B, j, C, D, E, k, F, G int32
	var v, H, I, l, J, K, L, g, N, O, aC, P, Q, R, aD, w int32
	var S, T, U, aE, aF, aG, x, V, W, X, aH, aI, aJ, Y, Z, aa int32
	var ab, aK, aL, aM, aN, n, ac, ad, ae, af, aO, aP, h, o, p, ag int32
	var q, ah, ai, r, aj, ak, al, y, am, an, s, ao, ap, aQ, aq, c int32
	var ar, as, at, aR, aS, aT, aU, au, av, aw, ax, ay, aV, aW, z, aX int32
	var aY, d int32
	var t, u int64
	_, _, _, _ = aI, aL, aS, aW
	az = m.G0
	b = az - 48
	m.G0 = b
	if l5 != 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	t = 0
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = t
	*(*int64)(unsafe.Add(a, uint32(b))) = t
m:
	if l3 < 9 {
		goto n
	}
	X = Fn2362(m, l3<<2)
	a = m.M
	if X != 0 {
		h = X
		goto d
	}
	aH = *(*int32)(unsafe.Add(a, _consts[0]))
	aI = Fn1132(m, aH)
	a = m.M
	if l1&1 != 0 {
		goto b
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(l1)))
	Y = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = Y
	if Y != 0 {
		goto b
	}
o:
	Fn2144(m, l1)
	a = m.M
b:
	Z = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 1073741823 < Z {
		goto e
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(l4))) = aa
	if aa != 0 {
		goto e
	}
	ab = *(*int32)(unsafe.Add(a, _consts[18]))
	if ab == 0 {
		goto p
	}
	aK = *(*int32)(unsafe.Add(a, _consts[19]))
	aL = m.T0[ab].(func(*base.Module, int32, int32, int32) int32)(m, l4, 1, aK)
	a = m.M
p:
	aM = *(*int32)(unsafe.Add(a, uint32(l4+4)))
	aN = *(*int32)(unsafe.Add(a, uint32(aM+24)))
	m.T0[aN].(func(*base.Module, int32))(m, l4)
	a = m.M
e:
	n = 0
	if l5 == n {
		d = n
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l5)))
	if 1073741823 < ac {
		d = n
		goto a
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(l5))) = ad
	if ad != 0 {
		d = n
		goto a
	}
	ae = 0
	af = *(*int32)(unsafe.Add(a, _consts[18]))
	if af != 0 {
		ax = ae
		ay = af
		goto f
	}
	z = ae
g:
	aX = *(*int32)(unsafe.Add(a, uint32(l5+4)))
	aY = *(*int32)(unsafe.Add(a, uint32(aX+24)))
	m.T0[aY].(func(*base.Module, int32))(m, l5)
	a = m.M
	d = z
a:
	m.G0 = b + 48
	return d
f:
	aV = *(*int32)(unsafe.Add(a, _consts[19]))
	aW = m.T0[ay].(func(*base.Module, int32, int32, int32) int32)(m, l5, 1, aV)
	a = m.M
	z = ax
	goto g
c:
	ar = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 1073741823 < ar {
		goto h
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(l4))) = as
	if as != 0 {
		goto h
	}
	at = *(*int32)(unsafe.Add(a, _consts[18]))
	if at == 0 {
		goto q
	}
	aR = *(*int32)(unsafe.Add(a, _consts[19]))
	aS = m.T0[at].(func(*base.Module, int32, int32, int32) int32)(m, l4, 1, aR)
	a = m.M
q:
	aT = *(*int32)(unsafe.Add(a, uint32(l4+4)))
	aU = *(*int32)(unsafe.Add(a, uint32(aT+24)))
	m.T0[aU].(func(*base.Module, int32))(m, l4)
	a = m.M
h:
	if l5 == 0 {
		d = c
		goto a
	}
	au = *(*int32)(unsafe.Add(a, uint32(l5)))
	if 1073741823 < au {
		d = c
		goto a
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(l5))) = av
	if av != 0 {
		d = c
		goto a
	}
	aw = *(*int32)(unsafe.Add(a, _consts[18]))
	if aw == 0 {
		z = c
		goto g
	}
	ax = c
	ay = aw
	goto f
d:
	if l3 == 1 {
		am = 0
		goto r
	}
	o = l4 + 20
	p = h
	ag = 0
s:
	q = *(*int32)(unsafe.Add(a, uint32(o+-4)))
	ah = *(*int32)(unsafe.Add(a, uint32(q)))
	if ah < 1073741824 {
		goto t
	}
	ai = q | 1
u:
	*(*int32)(unsafe.Add(a, uint32(p))) = ai
	r = *(*int32)(unsafe.Add(a, uint32(o)))
	aj = *(*int32)(unsafe.Add(a, uint32(r)))
	if aj < 1073741824 {
		goto v
	}
	ak = r | 1
w:
	*(*int32)(unsafe.Add(a, uint32(p+4))) = ak
	al = 8
	y = ag + 2
	if l3&-2 != y {
		o = o + al
		p = p + al
		ag = y
		goto s
	}
	if l3&1 == 0 {
		goto x
	}
	am = y
r:
	an = am << 2
	s = *(*int32)(unsafe.Add(a, uint32(l4+16+an)))
	ao = *(*int32)(unsafe.Add(a, uint32(s)))
	if ao < 1073741824 {
		goto y
	}
	ap = s | 1
z:
	*(*int32)(unsafe.Add(a, uint32(h+an))) = ap
x:
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+44))
	aq = Fn3727(m, l0, l1, l2, h, l3, aQ, l6)
	a = m.M
	if l3 < 9 {
		c = aq
		goto c
	}
	Fn2365(m, h)
	a = m.M
	c = aq
	goto c
n:
	if 0 < l3 {
		h = b
		goto d
	}
	aO = *(*int32)(unsafe.Add(a, uint32(b)+44))
	aP = Fn3727(m, l0, l1, l2, b, l3, aO, l6)
	a = m.M
	c = aP
	goto c
l:
	aA = *(*int32)(unsafe.Add(a, uint32(l5+8)))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	u = 0
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = u
	*(*int64)(unsafe.Add(a, uint32(b))) = u
	if aA < 1 {
		goto m
	}
	e = Fn852(m, l0, l4+16, l3, l5, b+44)
	a = m.M
	if e != 0 {
		goto A
	}
	if l1&1 != 0 {
		goto b
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = aB + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = A
	if A != 0 {
		goto b
	}
	goto o
A:
	i = *(*int32)(unsafe.Add(a, uint32(l5+8)))
	if l3 < 1 {
		goto i
	}
	if l3 == 1 {
		H = 0
		goto B
	}
	f = e
	B = 0
C:
	j = *(*int32)(unsafe.Add(a, uint32(f)))
	C = *(*int32)(unsafe.Add(a, uint32(j)))
	if C < 1073741824 {
		goto D
	}
	D = j | 1
E:
	*(*int32)(unsafe.Add(a, uint32(f))) = D
	E = f + 4
	k = *(*int32)(unsafe.Add(a, uint32(E)))
	F = *(*int32)(unsafe.Add(a, uint32(k)))
	if F < 1073741824 {
		goto F
	}
	G = k | 1
G:
	*(*int32)(unsafe.Add(a, uint32(E))) = G
	v = B + 2
	if l3&2147483646 != v {
		f = f + 8
		B = v
		goto C
	}
	if l3&1 == 0 {
		goto i
	}
	H = v
B:
	I = e + H<<2
	l = *(*int32)(unsafe.Add(a, uint32(I)))
	J = *(*int32)(unsafe.Add(a, uint32(l)))
	if J < 1073741824 {
		goto H
	}
	K = l | 1
I:
	*(*int32)(unsafe.Add(a, uint32(I))) = K
i:
	if i == 0 {
		goto j
	}
	L = e + l3<<2
	if i == 1 {
		S = 0
		goto J
	}
	g = L
	N = 0
K:
	O = *(*int32)(unsafe.Add(a, uint32(g)))
	aC = *(*int32)(unsafe.Add(a, uint32(O)))
	P = 1073741823
	*(*int32)(unsafe.Add(a, uint32(g))) = base.B2i32(P < aC) | O
	Q = g + 4
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	aD = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = base.B2i32(P < aD) | R
	w = N + 2
	if i&-2 != w {
		g = g + 8
		N = w
		goto K
	}
	if i&1 == 0 {
		goto j
	}
	S = w
J:
	T = L + S<<2
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	aE = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(T))) = base.B2i32(1073741823 < aE) | U
j:
	aF = *(*int32)(unsafe.Add(a, uint32(b)+44))
	aG = Fn3727(m, l0, l1, l2, e, l3, aF, l6)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Fn2365(m, e+-4)
	a = m.M
	V = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < V {
		goto k
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = W
	if W != 0 {
		goto k
	}
	Fn2144(m, x)
	a = m.M
k:
	c = aG
	goto c
D:
	*(*int32)(unsafe.Add(a, uint32(j))) = C + 1
	D = j
	goto E
F:
	*(*int32)(unsafe.Add(a, uint32(k))) = F + 1
	G = k
	goto G
H:
	*(*int32)(unsafe.Add(a, uint32(l))) = J + 1
	K = l
	goto I
t:
	*(*int32)(unsafe.Add(a, uint32(q))) = ah + 1
	ai = q
	goto u
v:
	*(*int32)(unsafe.Add(a, uint32(r))) = aj + 1
	ak = r
	goto w
y:
	*(*int32)(unsafe.Add(a, uint32(s))) = ao + 1
	ap = s
	goto z
}
func Fn3760(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var bA, c, b, ad, n, h, J, ae, bB, af, ag, ah, ai, bC, K, aj int32
	var x, ak, al, o, am, an, L, bD, ao, i, j, k, ap, bE, N, aq int32
	var ar, as, bF, bG, bH, bI, at, au, av, bJ, bK, bL, bM, y, O, bN int32
	var bO, bP, aw, bQ, P, ax, bR, ay, bS, Q, az, z, aA, aB, p, aC int32
	var aD, aE, bT, aF, bU, R, aG, A, aH, aI, q, aJ, aK, aL, aM, aN int32
	var bV, bW, bX, r, l, B, aO, aP, aQ, aR, s, e, S, bY, t, C int32
	var aS, bZ, aT, b0, T, aU, U, aV, aW, D, E, aX, b1, aY, b2, aZ int32
	var b3, a0, b4, a1, a2, a3, a4, b5, b6, b7, b8, a5, a6, b9, V, a7 int32
	var F, a8, a9, u, ba, bb, bc, ca, bd, cb, W, be, G, bf, bg, v int32
	var bh, bi, g, f, X, bj, H, cc, bk, bl, Y, bm, bn, bo, cd, ce int32
	var cf, cg, Z, bp, bq, ch, ci, cj, br, ck, cl, bs, bt, cm, bu, cn int32
	var aa, co, cp, ab, cq, cr, ac, bv, I, bw, bx, w, by, bz, d int32
	_, _, _, _ = bG, bK, b6, ce
	bA = m.G0
	c = bA - 96
	m.G0 = c
	b = Fn571(m, l1)
	a = m.M
	if b == 0 {
		goto z
	}
	ad = 0
	if l2 < 1 {
		i = l4
		j = ad
		goto q
	}
	n = l4
	h = ad
A:
	J = Fn572(m, b)
	a = m.M
	if J != 0 {
		goto B
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l0+88)))
	if ae == 0 {
		goto C
	}
	bB = *(*int32)(unsafe.Add(a, uint32(ae+4)))
	if bB != 0 {
		g = n
		f = h
		goto b
	}
C:
	af = *(*int32)(unsafe.Add(a, _consts[2]))
	if l3 != -1 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l2
	ag = 16
	ah = c + ag
	ai = 0
	bC = m.G0
	K = bC - ag
	m.G0 = K
	aj = l0 + 88
	x = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = ai
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = ah
	if x == ai {
		goto d
	}
	ak = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ak {
		goto d
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = al
	if al != 0 {
		goto d
	}
	Fn2144(m, x)
	a = m.M
d:
	o = Fn3064(m, 17035699, ah)
	a = m.M
	if o == 0 {
		goto e
	}
	Fn4107(m, l0, af, o)
	a = m.M
	am = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < am {
		goto e
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = an
	if an != 0 {
		goto e
	}
	Fn2144(m, o)
	a = m.M
e:
	m.G0 = K + 16
	g = n
	f = h
b:
	if f < 1 {
		goto E
	}
	X = g
	bj = f + 1
F:
	H = *(*int32)(unsafe.Add(a, uint32(X)))
	if H&1 != 0 {
		goto r
	}
	cc = *(*int32)(unsafe.Add(a, uint32(H)))
	bk = cc + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bk
	if bk != 0 {
		goto r
	}
	Fn2144(m, H)
	a = m.M
r:
	bl = bj + -1
	if 1 < bl {
		X = X + 4
		bj = bl
		goto F
	}
E:
	Y = 0
	bm = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < bm {
		d = Y
		goto a
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = bn
	if bn != 0 {
		d = Y
		goto a
	}
	bo = *(*int32)(unsafe.Add(a, _consts[18]))
	if bo == 0 {
		goto G
	}
	cd = *(*int32)(unsafe.Add(a, _consts[19]))
	ce = m.T0[bo].(func(*base.Module, int32, int32, int32) int32)(m, b, 1, cd)
	a = m.M
G:
	cf = *(*int32)(unsafe.Add(a, uint32(b+4)))
	cg = *(*int32)(unsafe.Add(a, uint32(cf+24)))
	m.T0[cg].(func(*base.Module, int32))(m, b)
	a = m.M
	d = Y
a:
	m.G0 = c + 96
	return d
z:
	Z = 0
	bp = *(*int32)(unsafe.Add(a, _consts[23]))
	bq = *(*int32)(unsafe.Add(a, uint32(l0+88)))
	if bq != 0 {
		goto H
	}
	ch = Fn4118(m, 0, bp)
	a = m.M
	br = ch
I:
	if br == 0 {
		d = Z
		goto a
	}
	ck = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	cl = *(*int32)(unsafe.Add(a, uint32(ck+108)))
	if cl != 0 {
		d = Z
		goto a
	}
	bs = 0
	bt = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(bt+87))))
	if cm&32 != 0 {
		aa = bs
		goto s
	}
	bu = *(*int32)(unsafe.Add(a, uint32(bt+52)))
	if bu == 0 {
		aa = bs
		goto s
	}
	cn = *(*int32)(unsafe.Add(a, uint32(bu+12)))
	aa = base.B2i32(cn != 0)
s:
	if aa != 0 {
		d = Z
		goto a
	}
	co = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	cp = *(*int32)(unsafe.Add(a, uint32(co+12)))
	*(*int32)(unsafe.Add(a, uint32(c))) = cp
	ab = 0
	cq = *(*int32)(unsafe.Add(a, _consts[23]))
	cr = m.G0
	ac = cr - 16
	m.G0 = ac
	bv = l0 + 88
	I = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = ab
	*(*int32)(unsafe.Add(a, uint32(ac)+12)) = c
	if I == ab {
		goto f
	}
	bw = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bw {
		goto f
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bx
	if bx != 0 {
		goto f
	}
	Fn2144(m, I)
	a = m.M
f:
	w = Fn3064(m, 16799366, c)
	a = m.M
	if w == 0 {
		goto g
	}
	Fn4107(m, l0, cq, w)
	a = m.M
	by = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < by {
		goto g
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bz
	if bz != 0 {
		goto g
	}
	Fn2144(m, w)
	a = m.M
g:
	m.G0 = ac + 16
	d = ab
	goto a
J:
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = l3 + l2
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = t + l2
	bc = 0
	ca = *(*int32)(unsafe.Add(a, _consts[2]))
	bd = c + 80
	cb = m.G0
	W = cb - 16
	m.G0 = W
	be = l0 + 88
	G = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bc
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = bd
	if G == bc {
		goto h
	}
	bf = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bf {
		goto h
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bg
	if bg != 0 {
		goto h
	}
	Fn2144(m, G)
	a = m.M
h:
	v = Fn3064(m, 17033751, bd)
	a = m.M
	if v == 0 {
		goto i
	}
	Fn4107(m, l0, ca, v)
	a = m.M
	bh = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bh {
		goto i
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bi
	if bi != 0 {
		goto i
	}
	Fn2144(m, v)
	a = m.M
i:
	m.G0 = W + 16
	g = S
	f = j + 1
	goto b
D:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = l3 + l2
	a5 = c + 32
	a6 = 0
	b9 = m.G0
	V = b9 - 16
	m.G0 = V
	a7 = l0 + 88
	F = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a6
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = a5
	if F == a6 {
		goto j
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < a8 {
		goto j
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = a9
	if a9 != 0 {
		goto j
	}
	Fn2144(m, F)
	a = m.M
j:
	u = Fn3064(m, 17035640, a5)
	a = m.M
	if u == 0 {
		goto k
	}
	Fn4107(m, l0, af, u)
	a = m.M
	ba = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ba {
		goto k
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bb
	if bb != 0 {
		goto k
	}
	Fn2144(m, u)
	a = m.M
k:
	m.G0 = V + 16
	g = n
	f = h
	goto b
q:
	if l3 != -1 {
		goto K
	}
	k = Fn572(m, b)
	a = m.M
	if k != 0 {
		goto L
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l0+88)))
	if ap == 0 {
		goto M
	}
	bE = *(*int32)(unsafe.Add(a, uint32(ap+4)))
	if bE != 0 {
		g = i
		f = j
		goto b
	}
M:
	N = 1
	aq = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aq {
		d = N
		goto a
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = ar
	if ar != 0 {
		d = N
		goto a
	}
	as = *(*int32)(unsafe.Add(a, _consts[18]))
	if as == 0 {
		goto N
	}
	bF = *(*int32)(unsafe.Add(a, _consts[19]))
	bG = m.T0[as].(func(*base.Module, int32, int32, int32) int32)(m, b, 1, bF)
	a = m.M
N:
	bH = *(*int32)(unsafe.Add(a, uint32(b+4)))
	bI = *(*int32)(unsafe.Add(a, uint32(bH+24)))
	m.T0[bI].(func(*base.Module, int32))(m, b)
	a = m.M
	d = N
	goto a
O:
	i = L
	j = l2
	goto q
B:
	L = n + -4
	bD = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(L))) = base.B2i32(1073741823 < bD) | J
	ao = h + 1
	if l2 != ao {
		n = L
		h = ao
		goto A
	}
	goto O
K:
	if b != 0 {
		goto P
	}
	aL = 0
	aM = *(*int32)(unsafe.Add(a, _consts[0]))
	aN = *(*int32)(unsafe.Add(a, uint32(aM+88)))
	if aN == aL {
		goto Q
	}
	bV = *(*int32)(unsafe.Add(a, uint32(aN+4)))
	if bV != 0 {
		s = aL
		goto c
	}
Q:
	bW = 0
	bX = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4115(m, aM, bX, 16920368)
	a = m.M
	e = bW
t:
	if e == 0 {
		g = i
		f = j
		goto b
	}
	S = i + -4
	bY = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(S))) = base.B2i32(1073741823 < bY) | e
	t = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if t < l3 {
		goto J
	}
	C = 1
	if l3 < C {
		goto u
	}
	if l3&1 == 0 {
		T = l3
		aU = S
		goto R
	}
	aS = i + -8
	bZ = *(*int32)(unsafe.Add(a, uint32(e+12)))
	aT = *(*int32)(unsafe.Add(a, uint32(bZ+(t-l3)<<2)))
	b0 = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = base.B2i32(1073741823 < b0) | aT
	T = l3 + -1
	aU = aS
R:
	if l3 == 1 {
		goto u
	}
	U = 2
	aV = e + 12
	aW = T + U
	D = t<<(uint(U)%32) - T<<(uint(U)%32)
	E = aU + -8
S:
	aX = 4
	b1 = *(*int32)(unsafe.Add(a, uint32(aV)))
	aY = *(*int32)(unsafe.Add(a, uint32(b1+D)))
	b2 = *(*int32)(unsafe.Add(a, uint32(aY)))
	aZ = 1073741823
	*(*int32)(unsafe.Add(a, uint32(E+aX))) = base.B2i32(aZ < b2) | aY
	b3 = *(*int32)(unsafe.Add(a, uint32(aV)))
	a0 = *(*int32)(unsafe.Add(a, uint32(b3+D+aX)))
	b4 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(E))) = base.B2i32(aZ < b4) | a0
	a1 = aW + -2
	if 2 < a1 {
		aW = a1
		D = D + 8
		E = E + -8
		goto S
	}
u:
	*(*int32)(unsafe.Add(a, uint32(e+8))) = t - l3
	a2 = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < a2 {
		d = C
		goto a
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = a3
	if a3 != 0 {
		d = C
		goto a
	}
	a4 = *(*int32)(unsafe.Add(a, _consts[18]))
	if a4 == 0 {
		goto T
	}
	b5 = *(*int32)(unsafe.Add(a, _consts[19]))
	b6 = m.T0[a4].(func(*base.Module, int32, int32, int32) int32)(m, b, 1, b5)
	a = m.M
T:
	b7 = *(*int32)(unsafe.Add(a, uint32(b+4)))
	b8 = *(*int32)(unsafe.Add(a, uint32(b7+24)))
	m.T0[b8].(func(*base.Module, int32))(m, b)
	a = m.M
	d = C
	goto a
L:
	at = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < at {
		goto v
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = au
	if au != 0 {
		goto v
	}
	av = *(*int32)(unsafe.Add(a, _consts[18]))
	if av == 0 {
		goto U
	}
	bJ = *(*int32)(unsafe.Add(a, _consts[19]))
	bK = m.T0[av].(func(*base.Module, int32, int32, int32) int32)(m, k, 1, bJ)
	a = m.M
U:
	bL = *(*int32)(unsafe.Add(a, uint32(k+4)))
	bM = *(*int32)(unsafe.Add(a, uint32(bL+24)))
	m.T0[bM].(func(*base.Module, int32))(m, k)
	a = m.M
v:
	y = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if y == 20190240 {
		goto w
	}
	if y == 20187664 {
		goto w
	}
	if y != 20216096 {
		goto x
	}
w:
	if y != 20190240 {
		goto V
	}
	if l1 == 0 {
		goto W
	}
	O = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if O == 20193232 {
		goto l
	}
	bN = *(*int32)(unsafe.Add(a, uint32(O+84)))
	if bN&536870912 != 0 {
		goto l
	}
	bO = Fn2627(m, O, 20193232)
	a = m.M
	if bO != 0 {
		goto l
	}
W:
	Fn4147(m, 16960634, 4611)
	a = m.M
	aw = -1
X:
	P = aw
Y:
	if P <= l2 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = P
	ax = 0
	bR = *(*int32)(unsafe.Add(a, _consts[2]))
	ay = c + 48
	bS = m.G0
	Q = bS - 16
	m.G0 = Q
	az = l0 + 88
	z = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(az))) = ax
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = ay
	if z == ax {
		goto m
	}
	aA = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aA {
		goto m
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aB
	if aB != 0 {
		goto m
	}
	Fn2144(m, z)
	a = m.M
m:
	p = Fn3064(m, 17033811, ay)
	a = m.M
	if p == 0 {
		goto n
	}
	Fn4107(m, l0, bR, p)
	a = m.M
	aC = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aC {
		goto n
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aD
	if aD != 0 {
		goto n
	}
	Fn2144(m, p)
	a = m.M
n:
	m.G0 = Q + 16
	g = i
	f = j
	goto b
x:
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = l2
	aE = 0
	bT = *(*int32)(unsafe.Add(a, _consts[2]))
	aF = c + 64
	bU = m.G0
	R = bU - 16
	m.G0 = R
	aG = l0 + 88
	A = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = aE
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = aF
	if A == aE {
		goto o
	}
	aH = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aH {
		goto o
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aI
	if aI != 0 {
		goto o
	}
	Fn2144(m, A)
	a = m.M
o:
	q = Fn3064(m, 17036174, aF)
	a = m.M
	if q == 0 {
		goto p
	}
	Fn4107(m, l0, bT, q)
	a = m.M
	aJ = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aJ {
		goto p
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aK
	if aK != 0 {
		goto p
	}
	Fn2144(m, q)
	a = m.M
p:
	m.G0 = R + 16
	g = i
	f = j
	goto b
V:
	bQ = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	P = bQ
	goto Y
l:
	bP = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	aw = bP
	goto X
c:
	e = s
	goto t
P:
	r = 0
	l = Fn1558(m, r)
	a = m.M
	if l == r {
		s = r
		goto c
	}
	B = Fn1575(m, l, b)
	a = m.M
	if B != 0 {
		goto Z
	}
	aO = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aO {
		s = r
		goto c
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aP
	if aP != 0 {
		s = r
		goto c
	}
	Fn2144(m, l)
	a = m.M
	e = 0
	goto t
Z:
	aQ = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aQ {
		goto y
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aR
	if aR != 0 {
		goto y
	}
	Fn2144(m, B)
	a = m.M
y:
	s = l
	goto c
H:
	ci = *(*int32)(unsafe.Add(a, uint32(bq+4)))
	cj = Fn4118(m, ci, bp)
	a = m.M
	br = cj
	goto I
}
func Fn3812(m *base.Module, l0 int32) int32 {
	a := m.M
	var bG, bH, b, R, E, S, T, av, aw, ax, U, ay, bI, az, V, W int32
	var bJ, bK, bL, aA, aB, aC, F, X, aD, Y, Z, bM, k, f, bN, bO int32
	var bP, bQ, bR, bS, aE, u, aF, aG, aa, aH, aI, aJ, ab, aK, ac, aL int32
	var aM, o, v, bT, G, H, ad, ae, l, w, af, aN, bU, aO, bV, aP int32
	var bW, aQ, bX, aR, bY, aS, bZ, x, b0, b1, p, b2, I, b3, J, b4 int32
	var K, b5, ag, q, aT, aU, aV, aW, ah, aX, aY, aZ, ai, a0, a1, b6 int32
	var y, a2, a3, a4, aj, a5, ak, b7, h, z, a6, b8, b9, ca, i, cb int32
	var a7, a8, cc, cd, g, al, a9, ba, bb, bc, bd, ce, be, L, c, am int32
	var an, ao, n, A, ap, bf, cf, bg, cg, bh, ch, bi, ci, bj, cj, bk int32
	var ck, d, cl, cm, cn, co, bl, cp, r, cq, N, cr, O, cs, P, ct int32
	var aq, s, bm, bn, bo, bp, ar, bq, br, bs, as, bt, bu, cu, B, bv int32
	var bw, cv, cw, cx, cy, cz, cA, C, cB, cC, cD, cE, cF, cG, cH, cI int32
	var bx, cJ, cK, cL, cM, cN, cO, cP, cQ, D, cR, cS, by, cT, cU, cV int32
	var bz, bA, bB, at, cW, e, Q, cX, cY, cZ, t, au, bC, bD, bE, bF int32
	var j int32
	_, _, _, _, _, _, _ = bL, bO, bS, cp, cx, cL, cR
	bG = 0
	bH = m.G0
	b = bH - 304
	m.G0 = b
	R = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	E = *(*int32)(unsafe.Add(a, _consts[24]))
	if R == E {
		goto j
	}
	S = *(*int32)(unsafe.Add(a, uint32(R+172)))
	if S != 0 {
		goto r
	}
	T = R
s:
	if T != E {
		goto t
	}
	W = 1
k:
	if W != 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l0
	bJ = 0
	bK = *(*int32)(unsafe.Add(a, _consts[23]))
	bL = Fn4103(m, bK, 16897213, b+16)
	a = m.M
	j = bJ
a:
	m.G0 = b + 304
	return j
j:
	aA = *(*int32)(unsafe.Add(a, _consts[6]))
	aB = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[25])))
	if aB != 0 {
		F = aB
		goto u
	}
	aC = Fn882(m, 16987653, 1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[25]))) = aC
	F = aC
u:
	if F == 0 {
		j = bG
		goto a
	}
	X = 0
	aD = b + 300
	Y = b + 296
	Z = b + 292
	bM = m.G0
	k = bM - 32
	m.G0 = k
	f = *(*int32)(unsafe.Add(a, uint32(l0+40)))
	if f != 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = 16801820
	bN = *(*int32)(unsafe.Add(a, _consts[23]))
	bO = Fn4103(m, bN, 16797031, k)
	a = m.M
	o = -1
b:
	m.G0 = k + 32
	if o < 0 {
		j = X
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+296))
	bT = *(*int32)(unsafe.Add(a, uint32(b)+292))
	if bT <= v {
		h = 0
		z = v
		goto l
	}
	G = 0
	H = v
	ad = v << 1
	ae = v << 2
w:
	l = *(*int32)(unsafe.Add(a, uint32(b)+300))
	w = *(*int32)(unsafe.Add(a, uint32(l+16)))
	af = w & 32
	switch int32(uint32(w)>>2)&7 + -1 {
	case 0:
		goto x
	case 1:
		goto y
	default:
	}
	if af == 0 {
		goto z
	}
	if w&64 != 0 {
		goto A
	}
	aR = 28
B:
	aS = l + aR
C:
	bZ = *(*int32)(unsafe.Add(a, uint32(aS+ae)))
	x = bZ
m:
	b0 = *(*int32)(unsafe.Add(a, uint32(F)))
	b1 = m.T0[b0].(func(*base.Module, int32, int32, int32, int32) int32)(m, x, b+32, 256, 1)
	a = m.M
	if b1 == 0 {
		goto D
	}
	p = b + 32
	if p&3 == 0 {
		q = p
		goto c
	}
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if b2 != 0 {
		goto E
	}
	a2 = p - p
F:
	aj = a2 + 4
G:
	if aj^2147483647 < G {
		h = G
		z = H
		goto l
	}
	a5 = aj + G
	ak = H + 1
	b7 = *(*int32)(unsafe.Add(a, uint32(b)+292))
	if ak < b7 {
		G = a5
		H = ak
		ad = ad + 2
		ae = ae + 4
		goto w
	}
	h = a5
	z = ak
l:
	if h != 0 {
		goto H
	}
	g = 20275416
g:
	if g != 0 {
		goto I
	}
	al = *(*int32)(unsafe.Add(a, uint32(b)+300))
	a9 = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < a9 {
		j = 0
		goto a
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = ba
	bb = 0
	if ba != 0 {
		j = bb
		goto a
	}
	bE = al
	bF = bb
J:
	Fn2144(m, bE)
	a = m.M
	j = bF
	goto a
h:
	W = V
	goto k
r:
	aw = 0
	ax = *(*int32)(unsafe.Add(a, uint32(S+8)))
	if ax < 1 {
		V = aw
		goto h
	}
	U = S + 16
	ay = ax
K:
	bI = *(*int32)(unsafe.Add(a, uint32(U)))
	if bI == E {
		goto L
	}
	az = ay + -1
	if az == 0 {
		V = aw
		goto h
	}
	U = U + 4
	ay = az
	goto K
M:
	V = base.B2i32(E == 20217688)
	goto h
t:
	av = *(*int32)(unsafe.Add(a, uint32(T+128)))
	if av != 0 {
		T = av
		goto s
	}
	goto M
L:
	W = 1
	goto k
v:
	bP = *(*int32)(unsafe.Add(a, uint32(f+4)))
	bQ = *(*int32)(unsafe.Add(a, uint32(bP+84)))
	if bQ&268435456 == 0 {
		*(*int32)(unsafe.Add(a, uint32(k)+16)) = 16801820
		*(*int32)(unsafe.Add(a, uint32(k)+20)) = 16902900
		bR = *(*int32)(unsafe.Add(a, _consts[23]))
		bS = Fn4103(m, bR, 16859100, k+16)
		a = m.M
		o = -1
		goto b
	}
	aE = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aE {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = aE + 1
N:
	u = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if Y|X == 0 {
		goto n
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l0+44)))
	aG = 0
	if aG < aF {
		goto O
	}
	aa = aG
P:
	if aa < u {
		goto Q
	}
	aH = u - base.B2i32(u != 0)
R:
	if Y == 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = aH
n:
	if Z|X == 0 {
		goto o
	}
	aI = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	aJ = 1
	if aJ < aI {
		goto S
	}
	ab = aJ
T:
	if ab < u {
		goto U
	}
	aK = u
V:
	if Z == 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = aK
o:
	if aD == 0 {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = f
	o = 0
	goto b
O:
	aa = aF
	goto P
Q:
	aH = aa
	goto R
S:
	ab = aI
	goto T
U:
	aK = ab
	goto V
W:
	ac = 0
	aL = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aL {
		o = ac
		goto b
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aM
	if aM != 0 {
		o = ac
		goto b
	}
	Fn2144(m, f)
	a = m.M
	o = ac
	goto b
y:
	if af == 0 {
		goto X
	}
	if w&64 != 0 {
		goto Y
	}
	aP = 28
Z:
	aQ = l + aP
aa:
	bX = int32(*(*uint16)(unsafe.Add(a, uint32(aQ+ad))))
	x = bX
	goto m
x:
	if af == 0 {
		goto ab
	}
	if w&64 != 0 {
		goto ac
	}
	aN = 28
ad:
	aO = l + aN
ae:
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(aO+H))))
	x = bV
	goto m
ab:
	bU = *(*int32)(unsafe.Add(a, uint32(l+28)))
	aO = bU
	goto ae
ac:
	aN = 20
	goto ad
X:
	bW = *(*int32)(unsafe.Add(a, uint32(l+28)))
	aQ = bW
	goto aa
Y:
	aP = 20
	goto Z
z:
	bY = *(*int32)(unsafe.Add(a, uint32(l+28)))
	aS = bY
	goto C
A:
	aR = 20
	goto B
D:
	if 255 < uint32(x) {
		goto af
	}
	a3 = 4
ag:
	if 65535 < uint32(x) {
		goto ah
	}
	a4 = a3
ai:
	aj = a4
	goto G
d:
	a2 = y - p
	goto F
c:
	aT = q + -5
	aU = q + -4
aj:
	aV = 4
	aW = aT + aV
	ah = aU + aV
	aX = *(*int32)(unsafe.Add(a, uint32(ah)))
	aY = -2139062144
	if (16843008-aX|aX)&aY == aY {
		aT = aW
		aU = ah
		goto aj
	}
	aZ = aW
	ai = ah
ak:
	a0 = 1
	a1 = aZ + a0
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(ai))))
	if b6 != 0 {
		aZ = a1
		ai = ai + a0
		goto ak
	}
	y = a1
	goto d
E:
	I = b + 33
	if I&3 == 0 {
		q = I
		goto c
	}
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	if b3 == 0 {
		y = I
		goto d
	}
	J = b + 34
	if J&3 == 0 {
		q = J
		goto c
	}
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	if b4 == 0 {
		y = J
		goto d
	}
	K = b + 35
	if K&3 == 0 {
		q = K
		goto c
	}
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	if b5 == 0 {
		y = K
		goto d
	}
	ag = b + 36
	if ag&3 != 0 {
		y = ag
		goto d
	}
	q = ag
	goto c
af:
	a3 = 6
	goto ag
ah:
	a4 = 10
	goto ai
I:
	bc = *(*int32)(unsafe.Add(a, uint32(g+16)))
	if bc&32 == 0 {
		goto al
	}
	if bc&64 != 0 {
		goto am
	}
	bd = 28
an:
	be = g + bd
ao:
	L = *(*int32)(unsafe.Add(a, uint32(b)+296))
	if z <= L {
		goto ap
	}
	c = be
	am = L
	an = L << 1
	ao = L << 2
aq:
	n = *(*int32)(unsafe.Add(a, uint32(b)+300))
	A = *(*int32)(unsafe.Add(a, uint32(n+16)))
	ap = A & 32
	switch int32(uint32(A)>>2)&7 + -1 {
	case 0:
		goto ar
	case 1:
		goto as
	default:
	}
	if ap == 0 {
		goto at
	}
	if A&64 != 0 {
		goto au
	}
	bj = 28
av:
	bk = n + bj
aw:
	ck = *(*int32)(unsafe.Add(a, uint32(bk+ao)))
	d = ck
p:
	cl = *(*int32)(unsafe.Add(a, uint32(F)))
	cm = m.T0[cl].(func(*base.Module, int32, int32, int32, int32) int32)(m, d, b+32, 256, 1)
	a = m.M
	cn = 92
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(cn)
	if cm == 0 {
		goto ax
	}
	co = 31566
	*(*uint16)(unsafe.Add(a, uint32(c+1))) = uint16(co)
	bl = c + 3
	cp = Fn12680(m, bl, b+32)
	a = m.M
	r = b + 32
	if r&3 == 0 {
		s = r
		goto e
	}
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if cq != 0 {
		goto ay
	}
	bv = r - r
az:
	bw = bl + bv
	cv = 125
	*(*uint8)(unsafe.Add(a, uint32(bw))) = uint8(cv)
	bz = bw + 1
aA:
	bA = am + 1
	if z != bA {
		c = bz
		am = bA
		an = an + 2
		ao = ao + 4
		goto aq
	}
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	bB = 17030149
	at = 0
	cW = m.G0
	e = cW - 16
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e))) = b
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = bB
	Q = Fn4648(m, bB, at)
	a = m.M
	if Q < at {
		t = at
		goto i
	}
	if Q != 0 {
		goto aB
	}
	t = 20198636
i:
	m.G0 = e + 16
	au = *(*int32)(unsafe.Add(a, uint32(b)+300))
	bC = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < bC {
		j = t
		goto a
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = bD
	if bD != 0 {
		j = t
		goto a
	}
	bE = au
	bF = t
	goto J
H:
	a6 = 1
	if !(-1 < h) {
		b8 = 0
		b9 = *(*int32)(unsafe.Add(a, _consts[4]))
		Fn4116(m, b9, 16786371)
		a = m.M
		g = b8
		goto g
	}
	if !(uint32(h) < uint32(int32(base.Ui32(int32(2147483627))>>(uint(base.I32_ctz(a6))%32)))) {
		ca = Fn4137(m)
		a = m.M
		g = ca
		goto g
	}
	i = Fn2372(m, 20+a6*(h+1))
	a = m.M
	if i == 0 {
		cb = Fn4137(m)
		a = m.M
		g = cb
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(i+4))) = 20225472
	a7 = *(*int32)(unsafe.Add(a, _consts[26]))
	if 1073741823 < a7 {
		goto aC
	}
	*(*int32)(unsafe.Add(a, _consts[26])) = a7 + 1
aC:
	Fn2197(m, i)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(i+8))) = h
	a8 = i + 16
	cc = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = cc&-256 | 4 | 64 | 32
	cd = 0
	*(*uint8)(unsafe.Add(a, uint32(i+20+h))) = uint8(cd)
	g = i
	goto g
al:
	ce = *(*int32)(unsafe.Add(a, uint32(g+28)))
	be = ce
	goto ao
am:
	bd = 20
	goto an
as:
	if ap == 0 {
		goto aD
	}
	if A&64 != 0 {
		goto aE
	}
	bh = 28
aF:
	bi = n + bh
aG:
	ci = int32(*(*uint16)(unsafe.Add(a, uint32(bi+an))))
	d = ci
	goto p
ar:
	if ap == 0 {
		goto aH
	}
	if A&64 != 0 {
		goto aI
	}
	bf = 28
aJ:
	bg = n + bf
aK:
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(bg+am))))
	d = cg
	goto p
aH:
	cf = *(*int32)(unsafe.Add(a, uint32(n+28)))
	bg = cf
	goto aK
aI:
	bf = 20
	goto aJ
aD:
	ch = *(*int32)(unsafe.Add(a, uint32(n+28)))
	bi = ch
	goto aG
aE:
	bh = 20
	goto aF
at:
	cj = *(*int32)(unsafe.Add(a, uint32(n+28)))
	bk = cj
	goto aw
au:
	bj = 20
	goto av
ax:
	if uint32(d) < 65536 {
		goto aL
	}
	cw = 85
	*(*uint8)(unsafe.Add(a, uint32(c+1))) = uint8(cw)
	cx = 0
	cy = *(*int32)(unsafe.Add(a, _consts[27]))
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(cy+int32(uint32(d)>>28)))))
	*(*uint8)(unsafe.Add(a, uint32(c+2))) = uint8(cz)
	cA = *(*int32)(unsafe.Add(a, _consts[27]))
	C = 15
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(cA+int32(uint32(d)>>24)&C))))
	*(*uint8)(unsafe.Add(a, uint32(c+3))) = uint8(cB)
	cC = *(*int32)(unsafe.Add(a, _consts[27]))
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(cC+int32(uint32(d)>>20)&C))))
	*(*uint8)(unsafe.Add(a, uint32(c+4))) = uint8(cD)
	cE = *(*int32)(unsafe.Add(a, _consts[27]))
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(cE+int32(uint32(d)>>16)&C))))
	*(*uint8)(unsafe.Add(a, uint32(c+5))) = uint8(cF)
	cG = *(*int32)(unsafe.Add(a, _consts[27]))
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(cG+int32(uint32(d)>>12)&C))))
	*(*uint8)(unsafe.Add(a, uint32(c+6))) = uint8(cH)
	cI = *(*int32)(unsafe.Add(a, _consts[27]))
	bx = 8
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(cI+int32(uint32(d)>>(uint(bx)%32))&C))))
	*(*uint8)(unsafe.Add(a, uint32(c+7))) = uint8(cJ)
	D = c + bx
q:
	cR = 0
	cS = *(*int32)(unsafe.Add(a, _consts[27]))
	by = 15
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(cS+int32(uint32(d)>>4)&by))))
	*(*uint8)(unsafe.Add(a, uint32(D))) = uint8(cT)
	cU = *(*int32)(unsafe.Add(a, _consts[27]))
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(cU+d&by))))
	*(*uint8)(unsafe.Add(a, uint32(D+1))) = uint8(cV)
	bz = D + 2
	goto aA
f:
	bv = B - r
	goto az
e:
	bm = s + -5
	bn = s + -4
aM:
	bo = 4
	bp = bm + bo
	ar = bn + bo
	bq = *(*int32)(unsafe.Add(a, uint32(ar)))
	br = -2139062144
	if (16843008-bq|bq)&br == br {
		bm = bp
		bn = ar
		goto aM
	}
	bs = bp
	as = ar
aN:
	bt = 1
	bu = bs + bt
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(as))))
	if cu != 0 {
		bs = bu
		as = as + bt
		goto aN
	}
	B = bu
	goto f
ay:
	N = b + 33
	if N&3 == 0 {
		s = N
		goto e
	}
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	if cr == 0 {
		B = N
		goto f
	}
	O = b + 34
	if O&3 == 0 {
		s = O
		goto e
	}
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	if cs == 0 {
		B = O
		goto f
	}
	P = b + 35
	if P&3 == 0 {
		s = P
		goto e
	}
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	if ct == 0 {
		B = P
		goto f
	}
	aq = b + 36
	if aq&3 != 0 {
		B = aq
		goto f
	}
	s = aq
	goto e
aL:
	if !(uint32(d) < 256) {
		cK = 117
		*(*uint8)(unsafe.Add(a, uint32(c+1))) = uint8(cK)
		cL = 0
		cM = *(*int32)(unsafe.Add(a, _consts[27]))
		cN = int32(*(*uint8)(unsafe.Add(a, uint32(cM+int32(uint32(d)>>12)))))
		*(*uint8)(unsafe.Add(a, uint32(c+2))) = uint8(cN)
		cO = *(*int32)(unsafe.Add(a, _consts[27]))
		cP = int32(*(*uint8)(unsafe.Add(a, uint32(cO+int32(uint32(d)>>8)&15))))
		*(*uint8)(unsafe.Add(a, uint32(c+3))) = uint8(cP)
		D = c + 4
		goto q
	}
	cQ = 120
	*(*uint8)(unsafe.Add(a, uint32(c+1))) = uint8(cQ)
	D = c + 2
	goto q
aB:
	cX = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = cX
	if Q == 1 {
		cY = Fn4649(m, e+8, e+4)
		a = m.M
		t = cY
		goto i
	}
	cZ = Fn4650(m, e+8, e+4, 0, Q)
	a = m.M
	t = cZ
	goto i
}
func Fn4998(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var a3, a4, d, e, n, V, a5, a6, a7, W, a8, a9, ba, X, bb, Y int32
	var bc, i, Z, bd, aa, be, ab, bf, ac, bg, ad, bh, ae, bi, A, af int32
	var ag, g, ah, B, ai, bj, aj, bk, ak, bl, al, bm, am, bn, an, bo int32
	var C, j, D, ao, bp, ap, bq, aq, br, ar, bs, as, bt, at, bu, E int32
	var F, G, au, av, aw, H, ax, I, ay, az, bv, aA, aB, aC, aD, aE int32
	var J, K, aF, L, o, bw, bx, p, by, aG, N, aH, bz, bA, aI, O int32
	var aJ, bB, aK, P, aL, bC, bD, aM, Q, aN, bE, aO, f, aP, aQ, bF int32
	var bG, R, bH, bI, bJ, q, S, bK, bL, aR, bM, c, aS, bN, r, aT int32
	var aU, s, bO, bP, bQ, b, k, bR, bS, aV, bT, bU, h, T, bV, bW int32
	var U, aW, bX, aX, t, bY, bZ, b0, b1, b2, b3, b4, b5, b6, b7, b8 int32
	var b9, u, aY, ca, cb, l, cc, aZ, a0, v, cd, w, ce, cf, x, a1 int32
	var a2, y, cg, ch int32
	var z int64
	_, _, _ = b1, b4, b8
	if l0 == 0 {
		goto d
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(a3+87))))
	if a4&16 == 0 {
		goto d
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	e = d & 32
	n = int32(uint32(d)>>2) & 7
	switch n + -1 {
	case 0:
		goto t
	case 1:
		goto u
	default:
	}
	if e == 0 {
		goto v
	}
	if d&64 != 0 {
		goto w
	}
	X = 28
x:
	Y = l1 + X
y:
	bc = *(*int32)(unsafe.Add(a, uint32(Y)))
	i = bc
b:
	if i != 95 {
		goto d
	}
	switch n + -1 {
	case 0:
		goto z
	case 1:
		goto A
	default:
	}
	if e == 0 {
		goto B
	}
	if d&64 != 0 {
		goto C
	}
	ad = 28
D:
	ae = l1 + ad
E:
	bi = *(*int32)(unsafe.Add(a, uint32(ae+4)))
	A = bi
j:
	if A == 95 {
		goto F
	}
d:
	af = *(*int32)(unsafe.Add(a, uint32(l1)))
	if af <= 1073741823 {
		goto G
	}
	return l1
F:
	ag = 8
	g = *(*int32)(unsafe.Add(a, uint32(l1+ag)))
	ah = -1
	B = g + ah
	switch n + ah {
	case 0:
		goto H
	case 1:
		goto I
	default:
	}
	if e == 0 {
		goto J
	}
	if d&64 != 0 {
		goto K
	}
	am = 28
L:
	an = l1 + am
M:
	bo = *(*int32)(unsafe.Add(a, uint32(an+B<<2)))
	C = bo
k:
	j = *(*int32)(unsafe.Add(a, uint32(l0+ag)))
	if C != 95 {
		goto N
	}
	D = g + -2
	switch n + -1 {
	case 0:
		goto O
	case 1:
		goto P
	default:
	}
	if e == 0 {
		goto Q
	}
	if d&64 != 0 {
		goto R
	}
	as = 28
S:
	at = l1 + as
T:
	bu = *(*int32)(unsafe.Add(a, uint32(at+D<<2)))
	E = bu
l:
	if E == 95 {
		goto m
	}
N:
	F = 0
	G = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if G < g {
		H = G
		goto n
	}
	if g <= -1 {
		goto U
	}
	H = g
n:
	ax = H - F
	if 1 <= ax {
		goto V
	}
	aE = -1
W:
	if aE != -1 {
		goto m
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	K = J & 32
	if J&64 != 0 {
		goto X
	}
	aF = 28
Y:
	L = l0 + aF
	switch int32(uint32(J)>>2)&7 + -1 {
	case 0:
		goto Z
	case 1:
		goto aa
	default:
	}
	if K == 0 {
		goto ab
	}
	aK = -1
	P = L
ac:
	aL = aK + 1
	bC = *(*int32)(unsafe.Add(a, uint32(P)))
	if bC == 95 {
		aK = aL
		P = P + 4
		goto ac
	}
	f = aL
a:
	if j != f {
		goto ad
	}
	aP = *(*int32)(unsafe.Add(a, uint32(l1)))
	if aP <= 1073741823 {
		goto ae
	}
	return l1
u:
	if e == 0 {
		goto af
	}
	if d&64 != 0 {
		goto ag
	}
	W = 28
ah:
	a8 = int32(*(*uint16)(unsafe.Add(a, uint32(l1+W))))
	i = a8
	goto b
t:
	if e == 0 {
		goto ai
	}
	if d&64 != 0 {
		goto aj
	}
	V = 28
ak:
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(l1+V))))
	i = a5
	goto b
ai:
	a6 = *(*int32)(unsafe.Add(a, uint32(l1+28)))
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(a6))))
	i = a7
	goto b
aj:
	V = 20
	goto ak
af:
	a9 = *(*int32)(unsafe.Add(a, uint32(l1+28)))
	ba = int32(*(*uint16)(unsafe.Add(a, uint32(a9))))
	i = ba
	goto b
ag:
	W = 20
	goto ah
v:
	bb = *(*int32)(unsafe.Add(a, uint32(l1+28)))
	Y = bb
	goto y
w:
	X = 20
	goto x
A:
	if e == 0 {
		goto al
	}
	if d&64 != 0 {
		goto am
	}
	ab = 28
an:
	ac = l1 + ab
ao:
	bg = int32(*(*uint16)(unsafe.Add(a, uint32(ac+2))))
	A = bg
	goto j
z:
	if e == 0 {
		goto ap
	}
	if d&64 != 0 {
		goto aq
	}
	Z = 28
ar:
	aa = l1 + Z
as:
	be = int32(*(*uint8)(unsafe.Add(a, uint32(aa+1))))
	A = be
	goto j
ap:
	bd = *(*int32)(unsafe.Add(a, uint32(l1+28)))
	aa = bd
	goto as
aq:
	Z = 20
	goto ar
al:
	bf = *(*int32)(unsafe.Add(a, uint32(l1+28)))
	ac = bf
	goto ao
am:
	ab = 20
	goto an
B:
	bh = *(*int32)(unsafe.Add(a, uint32(l1+28)))
	ae = bh
	goto E
C:
	ad = 20
	goto D
G:
	*(*int32)(unsafe.Add(a, uint32(l1))) = af + 1
	return l1
I:
	if e == 0 {
		goto at
	}
	if d&64 != 0 {
		goto au
	}
	ak = 28
av:
	al = l1 + ak
aw:
	bm = int32(*(*uint16)(unsafe.Add(a, uint32(al+B<<1))))
	C = bm
	goto k
H:
	if e == 0 {
		goto ax
	}
	if d&64 != 0 {
		goto ay
	}
	ai = 28
az:
	aj = l1 + ai
aA:
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(aj+B))))
	C = bk
	goto k
ax:
	bj = *(*int32)(unsafe.Add(a, uint32(l1+28)))
	aj = bj
	goto aA
ay:
	ai = 20
	goto az
at:
	bl = *(*int32)(unsafe.Add(a, uint32(l1+28)))
	al = bl
	goto aw
au:
	ak = 20
	goto av
J:
	bn = *(*int32)(unsafe.Add(a, uint32(l1+28)))
	an = bn
	goto M
K:
	am = 20
	goto L
m:
	aO = *(*int32)(unsafe.Add(a, uint32(l1)))
	if aO <= 1073741823 {
		goto aB
	}
	return l1
P:
	if e == 0 {
		goto aC
	}
	if d&64 != 0 {
		goto aD
	}
	aq = 28
aE:
	ar = l1 + aq
aF:
	bs = int32(*(*uint16)(unsafe.Add(a, uint32(ar+D<<1))))
	E = bs
	goto l
O:
	if e == 0 {
		goto aG
	}
	if d&64 != 0 {
		goto aH
	}
	ao = 28
aI:
	ap = l1 + ao
aJ:
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(ap+D))))
	E = bq
	goto l
aG:
	bp = *(*int32)(unsafe.Add(a, uint32(l1+28)))
	ap = bp
	goto aJ
aH:
	ao = 20
	goto aI
aC:
	br = *(*int32)(unsafe.Add(a, uint32(l1+28)))
	ar = br
	goto aF
aD:
	aq = 20
	goto aE
Q:
	bt = *(*int32)(unsafe.Add(a, uint32(l1+28)))
	at = bt
	goto T
R:
	as = 20
	goto S
U:
	au = G + g
	av = 0
	if av < au {
		goto aK
	}
	aw = av
aL:
	H = aw
	goto n
aK:
	aw = au
	goto aL
V:
	I = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	ay = int32(uint32(I)>>2) & 7
	if I&32 == 0 {
		goto aM
	}
	if I&64 != 0 {
		goto aN
	}
	az = 28
aO:
	aA = l1 + az
aP:
	aB = -1
	aC = Fn3112(m, aA+ay*F, ay, ax, 46, 1)
	a = m.M
	if aC == aB {
		goto aQ
	}
	aD = aC + F
aR:
	aE = aD
	goto W
aM:
	bv = *(*int32)(unsafe.Add(a, uint32(l1+28)))
	aA = bv
	goto aP
aN:
	az = 20
	goto aO
aQ:
	aD = aB
	goto aR
X:
	aF = 20
	goto Y
aa:
	if K == 0 {
		goto aS
	}
	aG = -1
	N = L
aT:
	aH = aG + 1
	bz = int32(*(*uint16)(unsafe.Add(a, uint32(N))))
	if bz == 95 {
		aG = aH
		N = N + 2
		goto aT
	}
	f = aH
	goto a
Z:
	if K == 0 {
		goto aU
	}
	o = 0
aV:
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(L+o))))
	if bw == 95 {
		o = o + 1
		goto aV
	}
	f = o + 0
	goto a
aU:
	bx = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	p = 0
aW:
	by = int32(*(*uint8)(unsafe.Add(a, uint32(bx+p))))
	if by == 95 {
		p = p + 1
		goto aW
	}
	f = p + 0
	goto a
aS:
	bA = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	aI = -1
	O = bA
aX:
	aJ = aI + 1
	bB = int32(*(*uint16)(unsafe.Add(a, uint32(O))))
	if bB == 95 {
		aI = aJ
		O = O + 2
		goto aX
	}
	f = aJ
	goto a
ab:
	bD = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	aM = -1
	Q = bD
aY:
	aN = aM + 1
	bE = *(*int32)(unsafe.Add(a, uint32(Q)))
	if bE == 95 {
		aM = aN
		Q = Q + 4
		goto aY
	}
	f = aN
	goto a
aB:
	*(*int32)(unsafe.Add(a, uint32(l1))) = aO + 1
	return l1
ad:
	aQ = j - f + g
	if uint32(aQ) < 2147483646 {
		goto aZ
	}
	bF = 0
	bG = *(*int32)(unsafe.Add(a, _consts[12]))
	Fn4116(m, bG, 16953555)
	a = m.M
	return bF
ae:
	*(*int32)(unsafe.Add(a, uint32(l1))) = aP + 1
	return l1
aZ:
	R = aQ + 1
	if -1 < R {
		goto a0
	}
	bH = 0
	bI = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4116(m, bI, 16908126)
	a = m.M
	b = bH
c:
	if b == 0 {
		return 0
	}
	k = 95
	bR = *(*int32)(unsafe.Add(a, uint32(b+12)))
	if uint32(bR) < uint32(k) {
		goto a1
	}
	bS = *(*int32)(unsafe.Add(a, uint32(b+16)))
	aV = *(*int32)(unsafe.Add(a, uint32(b+20)))
	if 0 < bS-aV {
		h = aV
		goto o
	}
a1:
	bT = Fn2996(m, b, 1, k)
	a = m.M
	if 0 <= bT {
		goto a2
	}
	aW = -1
a3:
	if aW < 0 {
		goto e
	}
	bX = m.G0
	aX = 16
	t = bX - aX
	m.G0 = t
	bY = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(bY+87))))
	if bZ&aX != 0 {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = l0
	b0 = *(*int32)(unsafe.Add(a, _consts[23]))
	b1 = Fn4103(m, b0, 16973985, t)
	a = m.M
	u = -1
f:
	m.G0 = t + 16
	if u < 0 {
		goto e
	}
	aY = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if aY != 20225472 {
		goto a5
	}
	ca = Fn3003(m, b, l1)
	a = m.M
	v = ca
g:
	if v < 0 {
		goto e
	}
	cd = Fn3011(m, b)
	a = m.M
	w = *(*int32)(unsafe.Add(a, _consts[6]))
	ce = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[28])))
	if ce != 0 {
		goto a6
	}
	cf = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(b))) = cf
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[28]))) = 1
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[29]))) = b
a7:
	return cd
a0:
	bJ = 0
	q = *(*int32)(unsafe.Add(a, _consts[6]))
	S = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[29])))
	if S == bJ {
		goto a8
	}
	bK = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[29]))) = bK
	bL = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[28]))) = bL + -1
	c = S
a9:
	z = 0
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = z
	aS = 0
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = aS
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = z
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = z
	*(*int64)(unsafe.Add(a, uint32(c))) = z
	*(*int32)(unsafe.Add(a, uint32(c+28))) = 127
	if R == aS {
		goto p
	}
	bN = Fn2996(m, c, R, 127)
	a = m.M
	if -1 < bN {
		goto p
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	if r == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
	aT = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aT {
		goto h
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aU
	if aU != 0 {
		goto h
	}
	Fn2144(m, r)
	a = m.M
h:
	s = *(*int32)(unsafe.Add(a, _consts[6]))
	bO = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[28])))
	if bO != 0 {
		goto ba
	}
	bP = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(c))) = bP
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[28]))) = 1
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[29]))) = c
	b = 0
	goto c
a8:
	aR = Fn2362(m, 36)
	a = m.M
	if aR != 0 {
		c = aR
		goto a9
	}
	bM = Fn4137(m)
	a = m.M
	b = bM
	goto c
p:
	bQ = 1
	*(*uint8)(unsafe.Add(a, uint32(c+32))) = uint8(bQ)
	b = c
	goto c
ba:
	Fn2365(m, c)
	a = m.M
	b = 0
	goto c
e:
	if b == 0 {
		goto q
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)))
	if x == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	a1 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < a1 {
		goto i
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = a2
	if a2 != 0 {
		goto i
	}
	Fn2144(m, x)
	a = m.M
i:
	y = *(*int32)(unsafe.Add(a, _consts[6]))
	cg = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[28])))
	if cg != 0 {
		goto bb
	}
	ch = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ch
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[28]))) = 1
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[29]))) = b
bc:
	return 0
o:
	T = *(*int32)(unsafe.Add(a, uint32(b+4)))
	bV = *(*int32)(unsafe.Add(a, uint32(b+8)))
	switch bV + -1 {
	case 0:
		goto bd
	case 1:
		goto be
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(T+h<<2))) = k
	U = h
r:
	*(*int32)(unsafe.Add(a, uint32(b+20))) = U + 1
	aW = 0
	goto a3
a2:
	bU = *(*int32)(unsafe.Add(a, uint32(b+20)))
	h = bU
	goto o
be:
	*(*uint16)(unsafe.Add(a, uint32(T+h<<1))) = uint16(k)
	U = h
	goto r
bd:
	*(*uint8)(unsafe.Add(a, uint32(T+h))) = uint8(k)
	bW = *(*int32)(unsafe.Add(a, uint32(b+20)))
	U = bW
	goto r
a4:
	if f < 0 {
		goto bf
	}
	if f <= j {
		goto bg
	}
bf:
	b2 = 0
	b3 = *(*int32)(unsafe.Add(a, _consts[2]))
	b4 = Fn4103(m, b3, 16791655, b2)
	a = m.M
	u = -1
	goto f
bg:
	b5 = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if !(j <= b5) {
		b6 = 0
		b7 = *(*int32)(unsafe.Add(a, _consts[2]))
		b8 = Fn4103(m, b7, 16792670, b6)
		a = m.M
		u = -1
		goto f
	}
	b9 = Fn3007(m, b, l0, f, j)
	a = m.M
	u = b9
	goto f
a5:
	if aY == 20189268 {
		cb = Fn1684(m, b, l1, 10, 0)
		a = m.M
		v = cb
		goto g
	}
	l = Fn2152(m, l1)
	a = m.M
	if l == 0 {
		v = -1
		goto g
	}
	cc = Fn3003(m, b, l)
	a = m.M
	aZ = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aZ {
		goto s
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = a0
	if a0 != 0 {
		goto s
	}
	Fn2144(m, l)
	a = m.M
s:
	v = cc
	goto g
a6:
	Fn2365(m, b)
	a = m.M
	goto a7
q:
	goto bc
bb:
	Fn2365(m, b)
	a = m.M
	goto q
}
func Fn5197(m *base.Module, l0 float64, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var aP, b, aQ, aR, aa, w, ab, ac, ad, ae, af, aS, aT, ag, o, aU int32
	var aV, aW, aX, aY, ah, p, aZ, a0, a1, q, f, r, j, e, ai, g int32
	var a2, c, a3, aj, a4, G, a5, h, a6, a7, a8, ak, s, a9, ba, bb int32
	var al, bc, bd, am, H, an, ao, be, ap, aq, I, J, ar, K, bf, bg int32
	var as, i, x, t, L, at, y, au, av, aw, ax, ay, d, N, z, O int32
	var A, P, Q, k, bh, bi, bj, az, u, R, aA, bk, aB, aC, aD, aE int32
	var bl, aF, S, B, bm, aG, bn, aH, aI, bo, bp, T, U, aJ, bq, V int32
	var C, W, X, aK, br, aL, D, bs, bt, aM, bu, aN, Y, bv, l, n int32
	var bw, Z, E, F, bx, aO, by, v int32
	_, _, _, _, _, _, _, _, _, _, _, _, _ = aS, aW, aX, a1, a7, bb, bd, bg, bi, bl, bm, bo, bp
	aP = m.G0
	b = aP - 16
	m.G0 = b
	if 2048 < uint32(l2+-2147482624) {
		goto q
	}
	aQ = 0
	aR = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4116(m, aR, 16905355)
	a = m.M
	v = aQ
c:
	m.G0 = b + 16
	return v
q:
	aa = 3
	w = 17504020
	switch l1 + -69 {
	case 0:
		goto r
	case 1:
		goto s
	case 2:
		goto t
	default:
	case 32:
		ab = w
		goto f
	case 33:
		q = l1
		f = l2
		r = aa
		j = w
		goto b
	case 34:
		ac = w
		goto g
	case 45:
		goto u
	}
	aX = 0
	aY = m.G0
	ah = 16
	p = aY - ah
	m.G0 = p
	*(*int32)(unsafe.Add(a, uint32(p))) = 16961368
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = 1298
	aZ = *(*int32)(unsafe.Add(a, _consts[0]))
	a0 = *(*int32)(unsafe.Add(a, _consts[4]))
	a1 = Fn4108(m, aZ, a0, 16879944, p)
	a = m.M
	m.G0 = p + ah
	v = 0
	goto c
b:
	e = Fn5214(m, l0, r, f, b+8, b+4, b+12)
	a = m.M
	if e == 0 {
		goto v
	}
	ai = l3 & 1
	g = *(*int32)(unsafe.Add(a, uint32(b)+8))
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	c = a2 - e
	if l3&8 == 0 {
		goto d
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if a3 != 1 {
		goto d
	}
	switch c {
	case 0:
		goto h
	case 1:
		goto w
	default:
	}
x:
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	G = a4
y:
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(G&255<<2)+uint32(_consts[30]))))
	if a5&4 != 0 {
		goto i
	}
	if (G|32)&255 != 110 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
z:
	h = Fn2362(m, 5)
	a = m.M
	if h != 0 {
		goto A
	}
	a6 = *(*int32)(unsafe.Add(a, _consts[0]))
	a7 = Fn1132(m, a6)
	a = m.M
	Z = 0
j:
	E = e + -4
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(e))) = F
	*(*int32)(unsafe.Add(a, uint32(e+4))) = int32(1) << (uint(F) % 32)
	if F < 8 {
		goto B
	}
	Fn2365(m, E)
	a = m.M
C:
	v = Z
	goto c
s:
	q = 102
	f = l2
	r = aa
	j = 17504032
	goto b
u:
	if l2 != 0 {
		goto D
	}
	af = 0
	q = 114
	f = af
	r = af
	j = w
	goto b
g:
	ad = 1
	if uint32(ad) < uint32(l2) {
		goto E
	}
	ae = ad
F:
	q = 103
	f = ae
	r = 2
	j = ac
	goto b
t:
	ac = 17504032
	goto g
f:
	q = 101
	f = l2 + 1
	r = 2
	j = ab
	goto b
r:
	ab = 17504032
	goto f
E:
	ae = l2
	goto F
D:
	aS = 0
	aT = m.G0
	ag = 16
	o = aT - ag
	m.G0 = o
	*(*int32)(unsafe.Add(a, uint32(o))) = 16961368
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = 1292
	aU = *(*int32)(unsafe.Add(a, _consts[0]))
	aV = *(*int32)(unsafe.Add(a, _consts[4]))
	aW = Fn4108(m, aU, aV, 16879944, o)
	a = m.M
	m.G0 = o + ag
	v = 0
	goto c
a:
	bw = 0
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(bw)
	Z = n
	goto j
e:
	k = Fn2362(m, N-A+z+1)
	a = m.M
	if k != 0 {
		goto G
	}
	bh = *(*int32)(unsafe.Add(a, _consts[0]))
	bi = Fn1132(m, bh)
	a = m.M
	Z = 0
	goto j
k:
	L = 1
	at = base.B2i32(i < L)
	if i < L {
		goto H
	}
	y = L
I:
	au = y + -1
	if an == 0 {
		goto l
	}
	if x == 0 {
		goto l
	}
	av = 1
	if g < t {
		goto J
	}
	aw = g + av
K:
	d = i
	N = 3
	z = aw
	O = av
	A = y
	P = at
	Q = au
	goto e
m:
	i = g
	x = 1
	t = as
	goto k
v:
	bf = *(*int32)(unsafe.Add(a, _consts[0]))
	bg = Fn1132(m, bf)
	a = m.M
	v = 0
	goto c
i:
	if l4 == 0 {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = 0
L:
	H = l3 & 4
	an = l3 & 2
	switch q&255 + -101 {
	default:
		I = f
	case 1:
		goto M
	case 2:
		goto N
	case 3, 4, 5, 6, 7, 8, 9, 10, 11, 12:
		goto O
	case 13:
		goto P
	}
Q:
	J = 1
	if J < I {
		goto R
	}
	ar = J
S:
	K = 0
	d = J
	N = 8
	z = ar
	O = K
	A = 1
	P = K
	Q = K
	goto e
d:
	if c == 0 {
		goto i
	}
	goto x
h:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
	goto d
w:
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if aj != 48 {
		G = aj
		goto y
	}
	goto h
A:
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if a8 != 1 {
		goto T
	}
	ak = 45
U:
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(ak)
	s = h + 1
V:
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if a9|32 != 105 {
		goto W
	}
	ba = *(*int32)(unsafe.Add(a, uint32(j)))
	bb = Fn12688(m, s, ba, 3)
	a = m.M
	al = s + 3
	if l4 == 0 {
		l = al
		n = h
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = 1
	l = al
	n = h
	goto a
T:
	if ai == 0 {
		s = h
		goto V
	}
	ak = 43
	goto U
W:
	bc = *(*int32)(unsafe.Add(a, uint32(j+4)))
	bd = Fn12688(m, s, bc, 3)
	a = m.M
	am = s + 3
	if l4 == 0 {
		l = am
		n = h
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = 2
	l = am
	n = h
	goto a
n:
	if H != 0 {
		goto X
	}
	aq = c
Y:
	I = aq
	goto Q
P:
	be = base.B2i32(uint32(g+3) < 20)
	if uint32(g+3) < 20 {
		goto Z
	}
	ap = 1
aa:
	i = ap
	x = be
	t = c
	goto k
O:
	base.Wasm_trap_unreachable()
	for {
	}
N:
	if g < -3 {
		goto n
	}
	if f+an<<30>>31 < g {
		goto n
	}
	if H != 0 {
		goto ab
	}
	ao = c
ac:
	as = ao
	goto m
M:
	as = g + f
	goto m
ab:
	ao = f
	goto ac
Z:
	ap = g
	goto aa
X:
	aq = f
	goto Y
R:
	ar = I
	goto S
H:
	y = i
	goto I
l:
	if x != 0 {
		goto ad
	}
	ax = 8
ae:
	if i < t {
		goto af
	}
	ay = i
ag:
	d = i
	N = ax
	z = ay
	O = x
	A = y
	P = at
	Q = au
	goto e
J:
	aw = t
	goto K
ad:
	ax = 3
	goto ae
af:
	ay = t
	goto ag
G:
	bj = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if bj != 1 {
		goto ah
	}
	az = 45
ai:
	*(*uint8)(unsafe.Add(a, uint32(k))) = uint8(az)
	u = k + 1
aj:
	if P == 0 {
		goto ak
	}
	R = d - Q
	if R == 0 {
		goto al
	}
	base.MemoryFill(m, u, int32(48), R)
al:
	aA = u + R
	bk = 46
	*(*uint8)(unsafe.Add(a, uint32(aA))) = uint8(bk)
	aB = aA + 1
	aC = 0
	aD = aC - d
	if aD == aC {
		goto am
	}
	base.MemoryFill(m, aB, int32(48), aD)
am:
	aE = aB - d
	bl = Fn12688(m, aE, e, c)
	a = m.M
	aF = aE + c
	if c < d {
		T = aF
		goto o
	}
	V = c
	C = aF
p:
	W = z - V
	if W == 0 {
		goto an
	}
	base.MemoryFill(m, C, int32(48), W)
an:
	X = C + W
	aK = X + -1
	br = int32(*(*uint8)(unsafe.Add(a, uint32(aK))))
	if br != 46 {
		goto ao
	}
	aL = aK
ap:
	if H != 0 {
		goto aq
	}
	D = aL
ar:
	if O != 0 {
		l = D
		n = k
		goto a
	}
	bs = *(*int32)(unsafe.Add(a, uint32(j+8)))
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(bs))))
	*(*uint8)(unsafe.Add(a, uint32(D))) = uint8(bt)
	*(*int32)(unsafe.Add(a, uint32(b))) = g + -1
	aM = D + 1
	bu = m.G0
	aN = 16
	Y = bu - aN
	m.G0 = Y
	*(*int32)(unsafe.Add(a, uint32(Y)+12)) = b
	bv = Fn12663(m, aM, 16956399, b)
	a = m.M
	m.G0 = Y + aN
	l = aM + bv
	n = k
	goto a
ah:
	if ai == 0 {
		u = k
		goto aj
	}
	az = 43
	goto ai
o:
	U = d - c
	if U == 0 {
		goto as
	}
	base.MemoryFill(m, T, int32(48), U)
as:
	aJ = T + U
	bq = 46
	*(*uint8)(unsafe.Add(a, uint32(aJ))) = uint8(bq)
	V = d
	C = aJ + 1
	goto p
ak:
	S = A ^ 1
	if S == 0 {
		goto at
	}
	base.MemoryFill(m, u, int32(48), S)
at:
	B = u + S
	if !(c < d) {
		bm = Fn12688(m, B, e, d)
		a = m.M
		aG = B + d
		bn = 46
		*(*uint8)(unsafe.Add(a, uint32(aG))) = uint8(bn)
		aH = aG + 1
		aI = c - d
		bo = Fn12688(m, aH, e+d, aI)
		a = m.M
		V = c
		C = aH + aI
		goto p
	}
	bp = Fn12688(m, B, e, c)
	a = m.M
	T = B + c
	goto o
ao:
	aL = X
	goto ap
aq:
	D = X
	goto ar
B:
	bx = *(*int32)(unsafe.Add(a, _consts[6]))
	aO = bx + F<<2
	by = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(E))) = by
	*(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[31]))) = E
	goto C
}
func Fn5898(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ba, d, Y, bb, s, bc, E, bd, Z, aa, F, ab, ac, be, G, bf int32
	var ad, bg, bh, bi, bj, t, ae, bk, bl, bm, f, bn, af, g, bo, ag int32
	var ah, j, bp, ai, bq, aj, br, ak, H, al, bs, u, I, J, am, v int32
	var an, bt, K, b, ao, bu, bv, p, w, ap, bw, bx, by, k, bz, bA int32
	var bB, bC, bD, bE, bF, x, aq, ar, i, as, at, au, av, o, L, aw int32
	var ax, bG, ay, az, bH, bI, q, y, aA, bJ, bK, bL, l, bM, bN, bO int32
	var bP, bQ, bR, bS, z, aB, aC, n, aD, aE, N, aF, aG, h, O, P int32
	var Q, aH, aI, aJ, R, aK, bT, aL, S, T, U, bU, aM, aN, aO, bV int32
	var aP, aQ, aR, aS, bW, e, aT, aU, A, B, V, aV, bX, W, aW, aX int32
	var aY, aZ, a0, a1, X, a2, r, a3, C, a4, a5, D, a6, a7, a8, a9 int32
	var c int32
	_, _, _, _, _ = bj, bl, bE, bR, bV
	ba = m.G0
	d = ba - 48
	m.G0 = d
	Y = 20444432
	bb = m.G0
	s = bb - 16
	m.G0 = s
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(l0+85))))
	if bc&2 == 0 {
		goto i
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0+448)))
	if E == 0 {
		goto t
	}
	bd = *(*int32)(unsafe.Add(a, uint32(E+44)))
	if bd == Y {
		t = E
		goto j
	}
t:
	Z = *(*int32)(unsafe.Add(a, uint32(l0+172)))
	aa = *(*int32)(unsafe.Add(a, uint32(Z+8)))
	if aa < 2 {
		goto i
	}
	F = Z + 20
	ab = aa + -1
u:
	ac = *(*int32)(unsafe.Add(a, uint32(F)))
	be = int32(*(*uint8)(unsafe.Add(a, uint32(ac+85))))
	if be&2 == 0 {
		goto k
	}
	G = *(*int32)(unsafe.Add(a, uint32(ac+448)))
	if G == 0 {
		goto k
	}
	bf = *(*int32)(unsafe.Add(a, uint32(G+44)))
	if bf == Y {
		t = G
		goto j
	}
k:
	ad = ab + -1
	if ad != 0 {
		F = F + 4
		ab = ad
		goto u
	}
i:
	bg = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	*(*int32)(unsafe.Add(a, uint32(s))) = bg
	bh = 0
	bi = *(*int32)(unsafe.Add(a, _consts[23]))
	bj = Fn4103(m, bi, 16923199, s)
	a = m.M
	t = bh
j:
	m.G0 = s + 16
	ae = *(*int32)(unsafe.Add(a, uint32(t+4)))
	if ae == 20198044 {
		goto l
	}
	bk = Fn2627(m, ae, 20198044)
	a = m.M
	if bk != 0 {
		goto l
	}
	bl = Fn4136(m)
	a = m.M
	f = 0
v:
	bn = *(*int32)(unsafe.Add(a, uint32(f)))
	if l0 != bn {
		goto e
	}
	af = *(*int32)(unsafe.Add(a, uint32(f+24)))
	if af == 0 {
		goto e
	}
	g = af
w:
	bo = *(*int32)(unsafe.Add(a, uint32(g+8)))
	ag = Fn2162(m, l1, bo, 2)
	a = m.M
	if ag < 0 {
		goto e
	}
	if ag != 0 {
		goto x
	}
	ah = *(*int32)(unsafe.Add(a, uint32(g)))
	if ah != 0 {
		g = ah
		goto w
	}
e:
	j = 0
	bp = *(*int32)(unsafe.Add(a, _consts[0]))
	ai = *(*int32)(unsafe.Add(a, uint32(bp+88)))
	if ai == j {
		aj = j
		goto y
	}
	bq = *(*int32)(unsafe.Add(a, uint32(ai+4)))
	aj = bq
y:
	if aj != 0 {
		c = j
		goto a
	}
	br = *(*int32)(unsafe.Add(a, uint32(f)))
	if l0 != br {
		goto z
	}
	ak = f + 20
	H = *(*int32)(unsafe.Add(a, uint32(ak)))
	al = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < al {
		b = H
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = al + 1
	bs = *(*int32)(unsafe.Add(a, uint32(ak)))
	K = bs
B:
	if K == 0 {
		c = j
		goto a
	}
	b = K
A:
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = 20198636
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = l1
	ao = d + 32
	bu = 0
	bv = m.G0
	p = bv - 16
	m.G0 = p
	w = *(*int32)(unsafe.Add(a, _consts[0]))
	if b == bu {
		goto C
	}
	k = Fn2166(m, b, 16797906)
	a = m.M
	if k != 0 {
		goto D
	}
	i = 0
c:
	m.G0 = p + 16
	if i != 0 {
		goto E
	}
	as = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < as {
		c = j
		goto a
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = at
	if at != 0 {
		c = j
		goto a
	}
	Fn2144(m, b)
	a = m.M
	c = j
a:
	m.G0 = d + 48
	return c
z:
	bt = Fn2166(m, l0, 16928819)
	a = m.M
	K = bt
	goto B
x:
	u = *(*int32)(unsafe.Add(a, uint32(f+24)))
	if u == g {
		goto F
	}
	I = *(*int32)(unsafe.Add(a, uint32(g)))
	J = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if J == 0 {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = I
G:
	if I == 0 {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(I+4))) = J
H:
	*(*int32)(unsafe.Add(a, uint32(g))) = u
	am = 0
	*(*int32)(unsafe.Add(a, uint32(g+4))) = am
	if u == am {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(u+4))) = g
I:
	*(*int32)(unsafe.Add(a, uint32(f+24))) = g
F:
	v = *(*int32)(unsafe.Add(a, uint32(g+12)))
	an = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < an {
		c = v
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = an + 1
	c = v
	goto a
l:
	bm = *(*int32)(unsafe.Add(a, uint32(t+12)))
	f = bm
	goto v
E:
	if i != 20198636 {
		h = i
		goto m
	}
	au = *(*int32)(unsafe.Add(a, _consts[15]))
	if 1073741823 < au {
		goto n
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, _consts[15])) = av
	if av != 0 {
		goto n
	}
	Fn2144(m, 20198636)
	a = m.M
n:
	o = Fn5904(m, f, l0, l1)
	a = m.M
	if o != 0 {
		goto J
	}
	L = 0
	aw = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aw {
		c = L
		goto a
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = ax
	if ax != 0 {
		c = L
		goto a
	}
	Fn2144(m, b)
	a = m.M
	c = L
	goto a
C:
	ap = *(*int32)(unsafe.Add(a, uint32(w+88)))
	if ap == 0 {
		goto K
	}
	bw = *(*int32)(unsafe.Add(a, uint32(ap+4)))
	if bw != 0 {
		i = 0
		goto c
	}
K:
	bx = 0
	by = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4115(m, w, by, 16920368)
	a = m.M
	i = bx
	goto c
D:
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = ao
	bz = Fn2184(m, k)
	a = m.M
	if bz != 0 {
		goto L
	}
	bA = *(*int32)(unsafe.Add(a, uint32(k+4)))
	bB = *(*int32)(unsafe.Add(a, uint32(bA+12)))
	*(*int32)(unsafe.Add(a, uint32(p))) = bB
	bC = 0
	bD = *(*int32)(unsafe.Add(a, _consts[23]))
	bE = Fn4108(m, w, bD, 16927714, p)
	a = m.M
	x = bC
M:
	aq = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aq {
		i = x
		goto c
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ar
	if ar != 0 {
		i = x
		goto c
	}
	Fn2144(m, k)
	a = m.M
	i = x
	goto c
L:
	bF = Fn868(m, w, k, 16985065, ao)
	a = m.M
	x = bF
	goto M
m:
	O = *(*int32)(unsafe.Add(a, uint32(h+4)))
	if O == l0 {
		goto o
	}
	P = *(*int32)(unsafe.Add(a, uint32(O+172)))
	if P != 0 {
		goto N
	}
	Q = O
O:
	if Q != l0 {
		goto P
	}
	T = 1
p:
	if T != 0 {
		goto o
	}
	U = 0
	bU = *(*int32)(unsafe.Add(a, _consts[17]))
	aM = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	aN = Fn12692(m, aM, 46)
	a = m.M
	if aN != 0 {
		goto Q
	}
	aO = aM
R:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l1
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = aO
	*(*int32)(unsafe.Add(a, uint32(d))) = h
	bV = Fn4103(m, bU, 16979972, d)
	a = m.M
	aP = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aP {
		goto q
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aQ
	if aQ != 0 {
		goto q
	}
	Fn2144(m, h)
	a = m.M
q:
	aR = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aR {
		c = U
		goto a
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = aS
	if aS != 0 {
		c = U
		goto a
	}
	Fn2144(m, b)
	a = m.M
	c = U
	goto a
J:
	bG = 1
	*(*uint8)(unsafe.Add(a, uint32(o+101))) = uint8(bG)
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = o
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = l1
	ay = 16
	az = d + ay
	bH = 0
	bI = m.G0
	q = bI - ay
	m.G0 = q
	y = *(*int32)(unsafe.Add(a, _consts[0]))
	if b == bH {
		goto S
	}
	l = Fn2166(m, b, 16795027)
	a = m.M
	if l != 0 {
		goto T
	}
	n = 0
d:
	m.G0 = q + 16
	aD = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aD {
		goto r
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aE
	if aE != 0 {
		goto r
	}
	Fn2144(m, o)
	a = m.M
r:
	if n != 0 {
		h = n
		goto m
	}
	N = 0
	aF = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aF {
		c = N
		goto a
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = aG
	if aG != 0 {
		c = N
		goto a
	}
	Fn2144(m, b)
	a = m.M
	c = N
	goto a
S:
	aA = *(*int32)(unsafe.Add(a, uint32(y+88)))
	if aA == 0 {
		goto U
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(aA+4)))
	if bJ != 0 {
		n = 0
		goto d
	}
U:
	bK = 0
	bL = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4115(m, y, bL, 16920368)
	a = m.M
	n = bK
	goto d
T:
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = az
	bM = Fn2184(m, l)
	a = m.M
	if bM != 0 {
		goto V
	}
	bN = *(*int32)(unsafe.Add(a, uint32(l+4)))
	bO = *(*int32)(unsafe.Add(a, uint32(bN+12)))
	*(*int32)(unsafe.Add(a, uint32(q))) = bO
	bP = 0
	bQ = *(*int32)(unsafe.Add(a, _consts[23]))
	bR = Fn4108(m, y, bQ, 16927714, q)
	a = m.M
	z = bP
W:
	aB = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aB {
		n = z
		goto d
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aC
	if aC != 0 {
		n = z
		goto d
	}
	Fn2144(m, l)
	a = m.M
	n = z
	goto d
V:
	bS = Fn868(m, y, l, 16984738, az)
	a = m.M
	z = bS
	goto W
o:
	bW = *(*int32)(unsafe.Add(a, uint32(f)))
	if l0 != bW {
		goto b
	}
	e = Fn2362(m, 16)
	a = m.M
	if e == 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(e))) = 0
	aT = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < aT {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = aT + 1
X:
	*(*int32)(unsafe.Add(a, uint32(e+8))) = l1
	aU = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aU {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = aU + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(e+12))) = h
	A = *(*int32)(unsafe.Add(a, uint32(e)))
	B = *(*int32)(unsafe.Add(a, uint32(f+24)))
	if B == e {
		W = A
		goto Z
	}
	V = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if V == 0 {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = A
aa:
	if A == 0 {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(A+4))) = V
ab:
	*(*int32)(unsafe.Add(a, uint32(e))) = B
	aV = 0
	*(*int32)(unsafe.Add(a, uint32(e+4))) = aV
	if B == aV {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(B+4))) = e
ac:
	*(*int32)(unsafe.Add(a, uint32(f+24))) = e
	bX = *(*int32)(unsafe.Add(a, uint32(e)))
	W = bX
Z:
	if W == 0 {
		goto b
	}
	aW = *(*int32)(unsafe.Add(a, uint32(W)))
	if aW == 0 {
		goto b
	}
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	if aX == 0 {
		goto b
	}
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	if aY == 0 {
		goto b
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	if aZ == 0 {
		goto b
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if a0 == 0 {
		goto b
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	if a1 == 0 {
		goto b
	}
	X = *(*int32)(unsafe.Add(a, uint32(a1)))
	if X == 0 {
		goto b
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(X+4)))
	if a2 == 0 {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = 0
ad:
	r = X
ae:
	a3 = *(*int32)(unsafe.Add(a, uint32(r)))
	C = *(*int32)(unsafe.Add(a, uint32(r+8)))
	if C == 0 {
		goto f
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < a4 {
		goto f
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = a5
	if a5 != 0 {
		goto f
	}
	Fn2144(m, C)
	a = m.M
f:
	D = *(*int32)(unsafe.Add(a, uint32(r+12)))
	if D == 0 {
		goto g
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < a6 {
		goto g
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = a7
	if a7 != 0 {
		goto g
	}
	Fn2144(m, D)
	a = m.M
g:
	Fn2365(m, r)
	a = m.M
	if a3 != 0 {
		r = a3
		goto ae
	}
b:
	a8 = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < a8 {
		goto s
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = a9
	if a9 != 0 {
		goto s
	}
	Fn2144(m, b)
	a = m.M
s:
	c = h
	goto a
h:
	T = S
	goto p
N:
	aI = 0
	aJ = *(*int32)(unsafe.Add(a, uint32(P+8)))
	if aJ < 1 {
		S = aI
		goto h
	}
	R = P + 16
	aK = aJ
af:
	bT = *(*int32)(unsafe.Add(a, uint32(R)))
	if bT == l0 {
		goto ag
	}
	aL = aK + -1
	if aL == 0 {
		S = aI
		goto h
	}
	R = R + 4
	aK = aL
	goto af
ah:
	S = base.B2i32(l0 == 20217688)
	goto h
P:
	aH = *(*int32)(unsafe.Add(a, uint32(Q+128)))
	if aH != 0 {
		Q = aH
		goto O
	}
	goto ah
ag:
	T = 1
	goto p
Q:
	aO = aN + 1
	goto R
}
func Fn6141(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aK, bT, b, bU, aL, Q, aM, R, S, p, aN, d, T, U, y, bV int32
	var v, aO, aP, aQ, V, aR, bW, z, bX, bY, bZ, A, aS, b0, aT, b1 int32
	var aU, aV, W, e, aW, aX, b2, aY, X, aZ, a0, b3, a1, Y, a2, a3 int32
	var b4, a4, Z, a5, B, a6, a7, b5, C, b6, b7, b8, D, a8, b9, a9 int32
	var ca, ba, bb, bc, aa, g, bd, cb, E, cc, cd, ce, F, be, cf, bf int32
	var cg, bg, bh, ab, f, bi, bj, bk, ch, ci, ac, bl, ad, bm, bn, bo int32
	var cj, ck, ae, bp, af, bq, cl, G, cm, cn, co, H, br, cp, bs, cq int32
	var bt, bu, ag, w, bv, cr, I, cs, ct, cu, J, bw, cv, bx, cw, by int32
	var bz, ah, K, bA, bB, ai, bC, bD, aj, bE, bF, cx, cy, ak, bG, q int32
	var r, s, t, u, bH, h, i, j, k, l, n, o, L, bI, bJ, bK int32
	var cz, bL, x, al, cA, bM, bN, N, bO, bP, O, bQ, bR, bS, am, an int32
	var ao, ap, aq, ar, as, at, au, cB, cC, av, aw, ax, ay, az, aA, aB int32
	var aC, cD, c, cE, cF, cG int32
	var aD, aE, aF, aG, aH, P, aI, aJ int64
	aK = 0
	bT = m.G0
	b = bT - 224
	m.G0 = b
	if l2 == aK {
		aL = aK
		goto w
	}
	bU = *(*int32)(unsafe.Add(a, uint32(l2+8)))
	aL = bU
w:
	Q = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	aM = 0
	R = *(*int32)(unsafe.Add(a, _consts[32]))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = R
	aD = *(*int64)(unsafe.Add(a, _consts[33]))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aD
	aE = *(*int64)(unsafe.Add(a, _consts[34]))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aE
	aF = *(*int64)(unsafe.Add(a, _consts[35]))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aF
	aG = *(*int64)(unsafe.Add(a, _consts[36]))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aG
	aH = *(*int64)(unsafe.Add(a, _consts[37]))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aH
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aH
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aH
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aM
	*(*int64)(unsafe.Add(a, uint32(b))) = 0
	S = l1 + 16
	if S == aM {
		goto h
	}
	if l2 != 0 {
		goto h
	}
	if uint32(Q) < 2 {
		d = S
		goto x
	}
h:
	p = 0
	aN = Fn4244(m, S, Q, l2, p, 20452608, p, 1, p, p, b+160)
	a = m.M
	if aN == p {
		c = p
		goto a
	}
	d = aN
x:
	T = aL + Q
	if T != 0 {
		goto y
	}
	U = 0
	y = 1
	bV = *(*int32)(unsafe.Add(a, uint32(b)+12))
	am = bV
	an = y
	ao = 64
	aI = 0
	ap = U
	aq = y
	ar = y
	as = U
	at = U
	au = y
i:
	if an == 0 {
		goto z
	}
	if au != 0 {
		av = am
		aw = 0
		ax = ao
		aJ = aI
		ay = ap
		az = aq
		aA = ar
		aB = as
		aC = at
		goto d
	}
z:
	cB = 0
	cC = *(*int32)(unsafe.Add(a, _consts[23]))
	Fn4116(m, cC, 17009833)
	a = m.M
	c = cB
a:
	cE = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if cE == 0 {
		goto A
	}
	Fn515(m, b+112)
	a = m.M
A:
	cF = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if cF == 0 {
		goto B
	}
	Fn515(m, b+64)
	a = m.M
B:
	cG = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if cG == 0 {
		goto C
	}
	Fn515(m, b+16)
	a = m.M
C:
	m.G0 = b + 224
	return c
d:
	cD = Fn6142(m, l0, aw, ax, b+112, b+64, b+16, az, aA, av, aJ, ay, aB, aC)
	a = m.M
	c = cD
	goto a
y:
	v = *(*int32)(unsafe.Add(a, uint32(d)))
	if v == 0 {
		V = T
		goto j
	}
	aO = T + -1
	if aO != 0 {
		V = aO
		goto j
	}
	aP = 0
	aQ = 1
	q = 64
	r = aP
	s = aQ
	t = aQ
	u = aP
b:
	bH = 0
	h = bH
	i = q
	j = r
	k = s
	l = t
	n = u
	o = bH
e:
	P = *(*int64)(unsafe.Add(a, uint32(b)))
	L = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if v == 0 {
		goto k
	}
	if h != 0 {
		goto k
	}
	av = L
	aw = v
	ax = i
	aJ = P
	ay = j
	az = k
	aA = l
	aB = n
	aC = o
	goto d
j:
	aR = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if aR != 0 {
		goto D
	}
	W = V
	e = 64
E:
	aW = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if aW == 0 {
		X = W
		goto F
	}
	aX = 0
	b2 = Fn516(m, aW, b+112, aX)
	a = m.M
	if b2 != 0 {
		c = aX
		goto a
	}
	aY = W + -1
	if aY == 0 {
		B = e
		goto c
	}
	X = aY
F:
	aZ = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if aZ == 0 {
		Y = X
		goto G
	}
	a0 = 0
	b3 = Fn516(m, aZ, b+64, a0)
	a = m.M
	if b3 != 0 {
		c = a0
		goto a
	}
	a1 = X + -1
	if a1 == 0 {
		B = e
		goto c
	}
	Y = a1
G:
	a2 = *(*int32)(unsafe.Add(a, uint32(d+16)))
	if a2 == 0 {
		Z = Y
		goto H
	}
	a3 = 0
	b4 = Fn516(m, a2, b+16, a3)
	a = m.M
	if b4 != 0 {
		c = a3
		goto a
	}
	a4 = Y + -1
	if a4 == 0 {
		B = e
		goto c
	}
	Z = a4
H:
	a5 = *(*int32)(unsafe.Add(a, uint32(d+20)))
	if a5 != 0 {
		goto I
	}
	aa = Z
	g = 1
J:
	bd = *(*int32)(unsafe.Add(a, uint32(d+24)))
	if bd == 0 {
		ab = aa
		f = 1
		goto l
	}
	cb = m.G0
	E = cb - 16
	m.G0 = E
	cc = Fn1653(m, bd, E+12)
	a = m.M
	cd = *(*int32)(unsafe.Add(a, uint32(E)+12))
	if cd == 0 {
		F = cc
		goto K
	}
	ce = *(*int32)(unsafe.Add(a, _consts[12]))
	Fn4116(m, ce, 16791302)
	a = m.M
	F = -1
K:
	m.G0 = E + 16
	if F != -1 {
		goto m
	}
	be = 0
	cf = *(*int32)(unsafe.Add(a, _consts[0]))
	bf = *(*int32)(unsafe.Add(a, uint32(cf+88)))
	if bf == be {
		bg = be
		goto L
	}
	cg = *(*int32)(unsafe.Add(a, uint32(bf+4)))
	bg = cg
L:
	if bg == 0 {
		goto m
	}
	c = 0
	goto a
I:
	b5 = m.G0
	C = b5 - 16
	m.G0 = C
	b6 = Fn1653(m, a5, C+12)
	a = m.M
	b7 = *(*int32)(unsafe.Add(a, uint32(C)+12))
	if b7 == 0 {
		D = b6
		goto M
	}
	b8 = *(*int32)(unsafe.Add(a, _consts[12]))
	Fn4116(m, b8, 16791302)
	a = m.M
	D = -1
M:
	m.G0 = C + 16
	if D != -1 {
		goto n
	}
	a8 = 0
	b9 = *(*int32)(unsafe.Add(a, _consts[0]))
	a9 = *(*int32)(unsafe.Add(a, uint32(b9+88)))
	if a9 == a8 {
		ba = a8
		goto N
	}
	ca = *(*int32)(unsafe.Add(a, uint32(a9+4)))
	ba = ca
N:
	if ba == 0 {
		goto n
	}
	c = 0
	goto a
c:
	a6 = 0
	a7 = 1
	q = B
	r = a6
	s = a7
	t = a7
	u = a6
	goto b
D:
	bW = m.G0
	z = bW - 16
	m.G0 = z
	bX = Fn1653(m, aR, z+12)
	a = m.M
	bY = *(*int32)(unsafe.Add(a, uint32(z)+12))
	if bY == 0 {
		A = bX
		goto O
	}
	bZ = *(*int32)(unsafe.Add(a, _consts[12]))
	Fn4116(m, bZ, 16791302)
	a = m.M
	A = -1
O:
	m.G0 = z + 16
	if A != -1 {
		goto P
	}
	aS = 0
	b0 = *(*int32)(unsafe.Add(a, _consts[0]))
	aT = *(*int32)(unsafe.Add(a, uint32(b0+88)))
	if aT == aS {
		aU = aS
		goto Q
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(aT+4)))
	aU = b1
Q:
	if aU != 0 {
		c = 0
		goto a
	}
P:
	aV = V + -1
	if aV == 0 {
		B = A
		goto c
	}
	W = aV
	e = A
	goto E
n:
	bb = Z + -1
	if bb != 0 {
		aa = bb
		g = D
		goto J
	}
	bc = 0
	q = e
	r = bc
	s = D
	t = 1
	u = bc
	goto b
f:
	bG = 0
	q = e
	r = bG
	s = g
	t = ak
	u = bG
	goto b
l:
	bi = *(*int32)(unsafe.Add(a, uint32(d+28)))
	if bi == 0 {
		ad = ab
		goto o
	}
	bj = 0
	bk = Fn1665(m, bi, b+12, 4, 31)
	a = m.M
	if bk < bj {
		ac = bj
		goto p
	}
	if uint32(bk) < 5 {
		ac = 1
		goto p
	}
	ch = 0
	ci = *(*int32)(unsafe.Add(a, _consts[12]))
	Fn4116(m, ci, 16900755)
	a = m.M
	ac = ch
p:
	if ac != 0 {
		goto R
	}
	c = 0
	goto a
m:
	bh = aa + -1
	if bh == 0 {
		ak = F
		goto f
	}
	ab = bh
	f = F
	goto l
o:
	bm = *(*int32)(unsafe.Add(a, uint32(d+32)))
	if bm == 0 {
		af = ad
		goto q
	}
	bn = 0
	bo = Fn1665(m, bm, b, 8, 31)
	a = m.M
	if bo < bn {
		ae = bn
		goto r
	}
	if uint32(bo) < 9 {
		ae = 1
		goto r
	}
	cj = 0
	ck = *(*int32)(unsafe.Add(a, _consts[12]))
	Fn4116(m, ck, 16900709)
	a = m.M
	ae = cj
r:
	if ae != 0 {
		goto S
	}
	c = 0
	goto a
R:
	bl = ab + -1
	if bl == 0 {
		ak = f
		goto f
	}
	ad = bl
	goto o
q:
	bq = *(*int32)(unsafe.Add(a, uint32(d+36)))
	if bq != 0 {
		goto T
	}
	ag = af
	w = 0
U:
	bv = *(*int32)(unsafe.Add(a, uint32(d+40)))
	if bv == 0 {
		ah = ag
		K = 0
		goto s
	}
	cr = m.G0
	I = cr - 16
	m.G0 = I
	cs = Fn1653(m, bv, I+12)
	a = m.M
	ct = *(*int32)(unsafe.Add(a, uint32(I)+12))
	if ct == 0 {
		J = cs
		goto V
	}
	cu = *(*int32)(unsafe.Add(a, _consts[12]))
	Fn4116(m, cu, 16791302)
	a = m.M
	J = -1
V:
	m.G0 = I + 16
	if J != -1 {
		goto t
	}
	bw = 0
	cv = *(*int32)(unsafe.Add(a, _consts[0]))
	bx = *(*int32)(unsafe.Add(a, uint32(cv+88)))
	if bx == bw {
		by = bw
		goto W
	}
	cw = *(*int32)(unsafe.Add(a, uint32(bx+4)))
	by = cw
W:
	if by == 0 {
		goto t
	}
	c = 0
	goto a
S:
	bp = ad + -1
	if bp == 0 {
		ak = f
		goto f
	}
	af = bp
	goto q
T:
	cl = m.G0
	G = cl - 16
	m.G0 = G
	cm = Fn1653(m, bq, G+12)
	a = m.M
	cn = *(*int32)(unsafe.Add(a, uint32(G)+12))
	if cn == 0 {
		H = cm
		goto X
	}
	co = *(*int32)(unsafe.Add(a, _consts[12]))
	Fn4116(m, co, 16791302)
	a = m.M
	H = -1
X:
	m.G0 = G + 16
	if H != -1 {
		goto Y
	}
	br = 0
	cp = *(*int32)(unsafe.Add(a, _consts[0]))
	bs = *(*int32)(unsafe.Add(a, uint32(cp+88)))
	if bs == br {
		bt = br
		goto Z
	}
	cq = *(*int32)(unsafe.Add(a, uint32(bs+4)))
	bt = cq
Z:
	if bt != 0 {
		c = 0
		goto a
	}
Y:
	bu = af + -1
	if bu != 0 {
		ag = bu
		w = H
		goto U
	}
	q = e
	r = H
	s = g
	t = f
	u = 0
	goto b
s:
	bA = *(*int32)(unsafe.Add(a, uint32(d+44)))
	if bA != 0 {
		goto aa
	}
	bD = ah
	aj = 0
ab:
	bE = *(*int32)(unsafe.Add(a, uint32(d+48)))
	if bE == 0 {
		goto u
	}
	bF = 0
	cx = Fn2163(m, bE)
	a = m.M
	if cx < bF {
		c = bF
		goto a
	}
	if 2 <= uint32(bD) {
		goto u
	}
	h = 0
	i = e
	j = w
	k = g
	l = f
	n = K
	o = aj
	goto e
t:
	bz = ag + -1
	if bz == 0 {
		q = e
		r = w
		s = g
		t = f
		u = J
		goto b
	}
	ah = bz
	K = J
	goto s
aa:
	bB = 0
	ai = Fn2163(m, bA)
	a = m.M
	if ai < bB {
		c = bB
		goto a
	}
	bC = ah + -1
	if bC != 0 {
		bD = bC
		aj = ai
		goto ab
	}
	h = 0
	i = e
	j = w
	k = g
	l = f
	n = K
	o = ai
	goto e
u:
	cy = *(*int32)(unsafe.Add(a, uint32(d+52)))
	h = cy
	i = e
	j = w
	k = g
	l = f
	n = K
	o = aj
	goto e
k:
	bI = 0
	bJ = base.B2i32(h == bI)
	bK = base.B2i32(v == bI)
	if v != 0 {
		am = L
		an = bK
		ao = i
		aI = P
		ap = j
		aq = k
		ar = l
		as = n
		at = o
		au = bJ
		goto i
	}
	if h == 0 {
		am = L
		an = bK
		ao = i
		aI = P
		ap = j
		aq = k
		ar = l
		as = n
		at = o
		au = bJ
		goto i
	}
	cz = 0
	bL = *(*int32)(unsafe.Add(a, _consts[38]))
	x = Fn3052(m, 16955040)
	a = m.M
	if x != 0 {
		goto ac
	}
	bS = -1
ad:
	if bS < 0 {
		c = cz
		goto a
	}
	av = L
	aw = h
	ax = i
	aJ = P
	ay = j
	az = k
	aA = l
	aB = n
	aC = o
	goto d
ac:
	al = 0
	cA = *(*int32)(unsafe.Add(a, _consts[39]))
	if bL != 0 {
		goto ae
	}
	bM = cA
af:
	bN = 0
	N = Fn3416(m, x, bM, 1, bN, bN)
	a = m.M
	if N != 0 {
		goto ag
	}
	O = -1
g:
	bQ = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bQ {
		goto v
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bR
	if bR != 0 {
		goto v
	}
	Fn2144(m, x)
	a = m.M
v:
	bS = O
	goto ad
ag:
	bO = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bO {
		O = al
		goto g
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bP
	if bP != 0 {
		O = al
		goto g
	}
	Fn2144(m, N)
	a = m.M
	O = al
	goto g
ae:
	bM = bL
	goto af
}
func Fn6150(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aK, bT, b, bU, aL, Q, aM, R, S, p, aN, d, T, U, y, bV int32
	var v, aO, aP, aQ, V, aR, bW, z, bX, bY, bZ, A, aS, b0, aT, b1 int32
	var aU, aV, W, e, aW, aX, b2, aY, X, aZ, a0, b3, a1, Y, a2, a3 int32
	var b4, a4, Z, a5, B, a6, a7, b5, C, b6, b7, b8, D, a8, b9, a9 int32
	var ca, ba, bb, bc, aa, g, bd, cb, E, cc, cd, ce, F, be, cf, bf int32
	var cg, bg, bh, ab, f, bi, bj, bk, ch, ci, ac, bl, ad, bm, bn, bo int32
	var cj, ck, ae, bp, af, bq, cl, G, cm, cn, co, H, br, cp, bs, cq int32
	var bt, bu, ag, w, bv, cr, I, cs, ct, cu, J, bw, cv, bx, cw, by int32
	var bz, ah, K, bA, bB, ai, bC, bD, aj, bE, bF, cx, cy, ak, bG, q int32
	var r, s, t, u, bH, h, i, j, k, l, n, o, L, bI, bJ, bK int32
	var cz, bL, x, al, cA, bM, bN, N, bO, bP, O, bQ, bR, bS, am, an int32
	var ao, ap, aq, ar, as, at, au, cB, cC, av, aw, ax, ay, az, aA, aB int32
	var aC, cD, c, cE, cF, cG int32
	var aD, aE, aF, aG, aH, P, aI, aJ int64
	aK = 0
	bT = m.G0
	b = bT - 224
	m.G0 = b
	if l2 == aK {
		aL = aK
		goto w
	}
	bU = *(*int32)(unsafe.Add(a, uint32(l2+8)))
	aL = bU
w:
	Q = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	aM = 0
	R = *(*int32)(unsafe.Add(a, _consts[32]))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = R
	aD = *(*int64)(unsafe.Add(a, _consts[33]))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aD
	aE = *(*int64)(unsafe.Add(a, _consts[34]))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aE
	aF = *(*int64)(unsafe.Add(a, _consts[35]))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aF
	aG = *(*int64)(unsafe.Add(a, _consts[36]))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aG
	aH = *(*int64)(unsafe.Add(a, _consts[37]))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aH
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aH
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aH
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aM
	*(*int64)(unsafe.Add(a, uint32(b))) = 0
	S = l1 + 16
	if S == aM {
		goto h
	}
	if l2 != 0 {
		goto h
	}
	if uint32(Q) < 2 {
		d = S
		goto x
	}
h:
	p = 0
	aN = Fn4244(m, S, Q, l2, p, 20452800, p, 1, p, p, b+160)
	a = m.M
	if aN == p {
		c = p
		goto a
	}
	d = aN
x:
	T = aL + Q
	if T != 0 {
		goto y
	}
	U = 0
	y = 1
	bV = *(*int32)(unsafe.Add(a, uint32(b)+12))
	am = bV
	an = y
	ao = 32
	aI = 0
	ap = U
	aq = y
	ar = y
	as = U
	at = U
	au = y
i:
	if an == 0 {
		goto z
	}
	if au != 0 {
		av = am
		aw = 0
		ax = ao
		aJ = aI
		ay = ap
		az = aq
		aA = ar
		aB = as
		aC = at
		goto d
	}
z:
	cB = 0
	cC = *(*int32)(unsafe.Add(a, _consts[23]))
	Fn4116(m, cC, 17009833)
	a = m.M
	c = cB
a:
	cE = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if cE == 0 {
		goto A
	}
	Fn515(m, b+112)
	a = m.M
A:
	cF = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if cF == 0 {
		goto B
	}
	Fn515(m, b+64)
	a = m.M
B:
	cG = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if cG == 0 {
		goto C
	}
	Fn515(m, b+16)
	a = m.M
C:
	m.G0 = b + 224
	return c
d:
	cD = Fn6142(m, l0, aw, ax, b+112, b+64, b+16, az, aA, av, aJ, ay, aB, aC)
	a = m.M
	c = cD
	goto a
y:
	v = *(*int32)(unsafe.Add(a, uint32(d)))
	if v == 0 {
		V = T
		goto j
	}
	aO = T + -1
	if aO != 0 {
		V = aO
		goto j
	}
	aP = 0
	aQ = 1
	q = 32
	r = aP
	s = aQ
	t = aQ
	u = aP
b:
	bH = 0
	h = bH
	i = q
	j = r
	k = s
	l = t
	n = u
	o = bH
e:
	P = *(*int64)(unsafe.Add(a, uint32(b)))
	L = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if v == 0 {
		goto k
	}
	if h != 0 {
		goto k
	}
	av = L
	aw = v
	ax = i
	aJ = P
	ay = j
	az = k
	aA = l
	aB = n
	aC = o
	goto d
j:
	aR = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if aR != 0 {
		goto D
	}
	W = V
	e = 32
E:
	aW = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if aW == 0 {
		X = W
		goto F
	}
	aX = 0
	b2 = Fn516(m, aW, b+112, aX)
	a = m.M
	if b2 != 0 {
		c = aX
		goto a
	}
	aY = W + -1
	if aY == 0 {
		B = e
		goto c
	}
	X = aY
F:
	aZ = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if aZ == 0 {
		Y = X
		goto G
	}
	a0 = 0
	b3 = Fn516(m, aZ, b+64, a0)
	a = m.M
	if b3 != 0 {
		c = a0
		goto a
	}
	a1 = X + -1
	if a1 == 0 {
		B = e
		goto c
	}
	Y = a1
G:
	a2 = *(*int32)(unsafe.Add(a, uint32(d+16)))
	if a2 == 0 {
		Z = Y
		goto H
	}
	a3 = 0
	b4 = Fn516(m, a2, b+16, a3)
	a = m.M
	if b4 != 0 {
		c = a3
		goto a
	}
	a4 = Y + -1
	if a4 == 0 {
		B = e
		goto c
	}
	Z = a4
H:
	a5 = *(*int32)(unsafe.Add(a, uint32(d+20)))
	if a5 != 0 {
		goto I
	}
	aa = Z
	g = 1
J:
	bd = *(*int32)(unsafe.Add(a, uint32(d+24)))
	if bd == 0 {
		ab = aa
		f = 1
		goto l
	}
	cb = m.G0
	E = cb - 16
	m.G0 = E
	cc = Fn1653(m, bd, E+12)
	a = m.M
	cd = *(*int32)(unsafe.Add(a, uint32(E)+12))
	if cd == 0 {
		F = cc
		goto K
	}
	ce = *(*int32)(unsafe.Add(a, _consts[12]))
	Fn4116(m, ce, 16791302)
	a = m.M
	F = -1
K:
	m.G0 = E + 16
	if F != -1 {
		goto m
	}
	be = 0
	cf = *(*int32)(unsafe.Add(a, _consts[0]))
	bf = *(*int32)(unsafe.Add(a, uint32(cf+88)))
	if bf == be {
		bg = be
		goto L
	}
	cg = *(*int32)(unsafe.Add(a, uint32(bf+4)))
	bg = cg
L:
	if bg == 0 {
		goto m
	}
	c = 0
	goto a
I:
	b5 = m.G0
	C = b5 - 16
	m.G0 = C
	b6 = Fn1653(m, a5, C+12)
	a = m.M
	b7 = *(*int32)(unsafe.Add(a, uint32(C)+12))
	if b7 == 0 {
		D = b6
		goto M
	}
	b8 = *(*int32)(unsafe.Add(a, _consts[12]))
	Fn4116(m, b8, 16791302)
	a = m.M
	D = -1
M:
	m.G0 = C + 16
	if D != -1 {
		goto n
	}
	a8 = 0
	b9 = *(*int32)(unsafe.Add(a, _consts[0]))
	a9 = *(*int32)(unsafe.Add(a, uint32(b9+88)))
	if a9 == a8 {
		ba = a8
		goto N
	}
	ca = *(*int32)(unsafe.Add(a, uint32(a9+4)))
	ba = ca
N:
	if ba == 0 {
		goto n
	}
	c = 0
	goto a
c:
	a6 = 0
	a7 = 1
	q = B
	r = a6
	s = a7
	t = a7
	u = a6
	goto b
D:
	bW = m.G0
	z = bW - 16
	m.G0 = z
	bX = Fn1653(m, aR, z+12)
	a = m.M
	bY = *(*int32)(unsafe.Add(a, uint32(z)+12))
	if bY == 0 {
		A = bX
		goto O
	}
	bZ = *(*int32)(unsafe.Add(a, _consts[12]))
	Fn4116(m, bZ, 16791302)
	a = m.M
	A = -1
O:
	m.G0 = z + 16
	if A != -1 {
		goto P
	}
	aS = 0
	b0 = *(*int32)(unsafe.Add(a, _consts[0]))
	aT = *(*int32)(unsafe.Add(a, uint32(b0+88)))
	if aT == aS {
		aU = aS
		goto Q
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(aT+4)))
	aU = b1
Q:
	if aU != 0 {
		c = 0
		goto a
	}
P:
	aV = V + -1
	if aV == 0 {
		B = A
		goto c
	}
	W = aV
	e = A
	goto E
n:
	bb = Z + -1
	if bb != 0 {
		aa = bb
		g = D
		goto J
	}
	bc = 0
	q = e
	r = bc
	s = D
	t = 1
	u = bc
	goto b
f:
	bG = 0
	q = e
	r = bG
	s = g
	t = ak
	u = bG
	goto b
l:
	bi = *(*int32)(unsafe.Add(a, uint32(d+28)))
	if bi == 0 {
		ad = ab
		goto o
	}
	bj = 0
	bk = Fn1665(m, bi, b+12, 4, 31)
	a = m.M
	if bk < bj {
		ac = bj
		goto p
	}
	if uint32(bk) < 5 {
		ac = 1
		goto p
	}
	ch = 0
	ci = *(*int32)(unsafe.Add(a, _consts[12]))
	Fn4116(m, ci, 16900755)
	a = m.M
	ac = ch
p:
	if ac != 0 {
		goto R
	}
	c = 0
	goto a
m:
	bh = aa + -1
	if bh == 0 {
		ak = F
		goto f
	}
	ab = bh
	f = F
	goto l
o:
	bm = *(*int32)(unsafe.Add(a, uint32(d+32)))
	if bm == 0 {
		af = ad
		goto q
	}
	bn = 0
	bo = Fn1665(m, bm, b, 8, 31)
	a = m.M
	if bo < bn {
		ae = bn
		goto r
	}
	if uint32(bo) < 9 {
		ae = 1
		goto r
	}
	cj = 0
	ck = *(*int32)(unsafe.Add(a, _consts[12]))
	Fn4116(m, ck, 16900709)
	a = m.M
	ae = cj
r:
	if ae != 0 {
		goto S
	}
	c = 0
	goto a
R:
	bl = ab + -1
	if bl == 0 {
		ak = f
		goto f
	}
	ad = bl
	goto o
q:
	bq = *(*int32)(unsafe.Add(a, uint32(d+36)))
	if bq != 0 {
		goto T
	}
	ag = af
	w = 0
U:
	bv = *(*int32)(unsafe.Add(a, uint32(d+40)))
	if bv == 0 {
		ah = ag
		K = 0
		goto s
	}
	cr = m.G0
	I = cr - 16
	m.G0 = I
	cs = Fn1653(m, bv, I+12)
	a = m.M
	ct = *(*int32)(unsafe.Add(a, uint32(I)+12))
	if ct == 0 {
		J = cs
		goto V
	}
	cu = *(*int32)(unsafe.Add(a, _consts[12]))
	Fn4116(m, cu, 16791302)
	a = m.M
	J = -1
V:
	m.G0 = I + 16
	if J != -1 {
		goto t
	}
	bw = 0
	cv = *(*int32)(unsafe.Add(a, _consts[0]))
	bx = *(*int32)(unsafe.Add(a, uint32(cv+88)))
	if bx == bw {
		by = bw
		goto W
	}
	cw = *(*int32)(unsafe.Add(a, uint32(bx+4)))
	by = cw
W:
	if by == 0 {
		goto t
	}
	c = 0
	goto a
S:
	bp = ad + -1
	if bp == 0 {
		ak = f
		goto f
	}
	af = bp
	goto q
T:
	cl = m.G0
	G = cl - 16
	m.G0 = G
	cm = Fn1653(m, bq, G+12)
	a = m.M
	cn = *(*int32)(unsafe.Add(a, uint32(G)+12))
	if cn == 0 {
		H = cm
		goto X
	}
	co = *(*int32)(unsafe.Add(a, _consts[12]))
	Fn4116(m, co, 16791302)
	a = m.M
	H = -1
X:
	m.G0 = G + 16
	if H != -1 {
		goto Y
	}
	br = 0
	cp = *(*int32)(unsafe.Add(a, _consts[0]))
	bs = *(*int32)(unsafe.Add(a, uint32(cp+88)))
	if bs == br {
		bt = br
		goto Z
	}
	cq = *(*int32)(unsafe.Add(a, uint32(bs+4)))
	bt = cq
Z:
	if bt != 0 {
		c = 0
		goto a
	}
Y:
	bu = af + -1
	if bu != 0 {
		ag = bu
		w = H
		goto U
	}
	q = e
	r = H
	s = g
	t = f
	u = 0
	goto b
s:
	bA = *(*int32)(unsafe.Add(a, uint32(d+44)))
	if bA != 0 {
		goto aa
	}
	bD = ah
	aj = 0
ab:
	bE = *(*int32)(unsafe.Add(a, uint32(d+48)))
	if bE == 0 {
		goto u
	}
	bF = 0
	cx = Fn2163(m, bE)
	a = m.M
	if cx < bF {
		c = bF
		goto a
	}
	if 2 <= uint32(bD) {
		goto u
	}
	h = 0
	i = e
	j = w
	k = g
	l = f
	n = K
	o = aj
	goto e
t:
	bz = ag + -1
	if bz == 0 {
		q = e
		r = w
		s = g
		t = f
		u = J
		goto b
	}
	ah = bz
	K = J
	goto s
aa:
	bB = 0
	ai = Fn2163(m, bA)
	a = m.M
	if ai < bB {
		c = bB
		goto a
	}
	bC = ah + -1
	if bC != 0 {
		bD = bC
		aj = ai
		goto ab
	}
	h = 0
	i = e
	j = w
	k = g
	l = f
	n = K
	o = ai
	goto e
u:
	cy = *(*int32)(unsafe.Add(a, uint32(d+52)))
	h = cy
	i = e
	j = w
	k = g
	l = f
	n = K
	o = aj
	goto e
k:
	bI = 0
	bJ = base.B2i32(h == bI)
	bK = base.B2i32(v == bI)
	if v != 0 {
		am = L
		an = bK
		ao = i
		aI = P
		ap = j
		aq = k
		ar = l
		as = n
		at = o
		au = bJ
		goto i
	}
	if h == 0 {
		am = L
		an = bK
		ao = i
		aI = P
		ap = j
		aq = k
		ar = l
		as = n
		at = o
		au = bJ
		goto i
	}
	cz = 0
	bL = *(*int32)(unsafe.Add(a, _consts[38]))
	x = Fn3052(m, 16955040)
	a = m.M
	if x != 0 {
		goto ac
	}
	bS = -1
ad:
	if bS < 0 {
		c = cz
		goto a
	}
	av = L
	aw = h
	ax = i
	aJ = P
	ay = j
	az = k
	aA = l
	aB = n
	aC = o
	goto d
ac:
	al = 0
	cA = *(*int32)(unsafe.Add(a, _consts[39]))
	if bL != 0 {
		goto ae
	}
	bM = cA
af:
	bN = 0
	N = Fn3416(m, x, bM, 1, bN, bN)
	a = m.M
	if N != 0 {
		goto ag
	}
	O = -1
g:
	bQ = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bQ {
		goto v
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bR
	if bR != 0 {
		goto v
	}
	Fn2144(m, x)
	a = m.M
v:
	bS = O
	goto ad
ag:
	bO = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bO {
		O = al
		goto g
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bP
	if bP != 0 {
		O = al
		goto g
	}
	Fn2144(m, N)
	a = m.M
	O = al
	goto g
ae:
	bM = bL
	goto af
}
func Fn7381(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var cn, co, aR, cp, cq, aS, cr, cs, aT, ct, cu, F, an, aU, aV, G int32
	var aW, cv, cw, cx, cy, H, cz, cA, c, ao, d, aX, cB, I, aY, aZ int32
	var J, cC, K, a0, a1, L, cD, N, a2, a3, a4, O, cE, a5, p, k int32
	var l, cF, W, ap, cG, a6, a7, a8, aq, ar, X, z, A, Y, a9, cH int32
	var ba, as, bb, n, cI, cJ, cK, cL, cM, q, bc, cN, bd, P, at, r int32
	var be, cO, cP, cQ, cR, cS, s, bf, cT, bg, Q, au, t, bh, cU, cV int32
	var cW, B, cX, cY, cZ, c0, c1, c2, c3, bi, bj, bk, c4, c5, bl, bm int32
	var c6, bn, av, bo, c7, aw, c8, c9, da, ax, db, dc, bp, bq, br, Z int32
	var aa, dd, de, bs, u, bt, bu, bv, bw, ay, bx, df, by, dg, b, bz int32
	var az, ab, dh, bA, ac, di, dj, dk, dl, dm, v, bB, dn, bC, R, aA int32
	var g, do, dp, bD, dq, bE, aB, dr, ds, aC, ad, bF, bG, bH, bI, bJ int32
	var dt, aD, ae, bK, bL, du, dv, C, bM, bN, aE, aF, dw, bO, dx, aG int32
	var D, S, i, h, bP, T, dy, bQ, o, dz, dA, dB, dC, dD, w, bR int32
	var dE, bS, U, aH, x, af, dF, dG, dH, dI, dJ, y, bT, dK, bU, V int32
	var aI, f, dL, dM, bV, dN, bW, aJ, dO, dP, aK, ag, bX, bY, bZ, b0 int32
	var dQ, dR, aL, j, ah, dS, dT, b1, dU, b2, aM, dV, dW, aN, b3, dX int32
	var ai, dY, dZ, d0, d1, d2, d3, aj, b4, b5, b6, b7, aO, aP, b8, b9 int32
	var d4, ak, d5, d6, d7, d8, d9, ea, ca, e, cb, aQ, al, eb, cc, cd int32
	var ce, E int32
	var cf, ec, cg, ed, ee, ef, eg, eh, ei, ch, ej, ci, cj, ek, am, el int64
	var ck, cl, cm int64
	_, _, _, _, _, _, _ = c1, c4, db, dh, d2, d9, eb
	cn = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	if cn == 0 {
		goto O
	}
	co = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	if co == 0 {
		goto P
	}
	aR = 8
	cp = *(*int32)(unsafe.Add(a, uint32(l0+aR)))
	cq = *(*int32)(unsafe.Add(a, uint32(cp+aR)))
	G = int32(uint32(cq) >> 31)
k:
	aW = 0
	if G < aW {
		E = aW
		goto c
	}
	if G == 0 {
		goto Q
	}
O:
	cv = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if cv == 0 {
		goto u
	}
	cf = *(*int64)(unsafe.Add(a, uint32(l0+72)))
	if cf == -1 {
		goto u
	}
	ec = *(*int64)(unsafe.Add(a, uint32(l0+56)))
	if base.I32_wrap_i64(cf-ec) != 0 {
		goto v
	}
u:
	cw = 0
	cx = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4116(m, cx, 16925849)
	a = m.M
	return cw
c:
	return E
l:
	cz = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	cA = *(*int32)(unsafe.Add(a, uint32(l0+56)))
	c = cz + cA
	if H < l1 {
		goto R
	}
	ao = l1
S:
	if -1 < l1 {
		goto T
	}
	d = H
U:
	aX = 0
	if c&3 == aX {
		goto w
	}
	if d == 0 {
		goto w
	}
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if cB != 10 {
		goto V
	}
	z = c
	A = d
d:
	Y = z
	a9 = A
W:
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	if cH != 10 {
		goto X
	}
	as = Y
Y:
	if as == 0 {
		goto Z
	}
	bb = as - c
	n = bb + 1
	if -1 < n {
		goto aa
	}
	cI = 0
	cJ = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4116(m, cJ, 16907759)
	a = m.M
	r = cI
e:
	if r != 0 {
		goto ab
	}
	return 0
v:
	cg = *(*int64)(unsafe.Add(a, uint32(l0+72)))
	if cg != -1 {
		goto ac
	}
	H = 0
	goto l
Q:
	cy = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if cy != 0 {
		goto v
	}
	H = 0
	goto l
P:
	aS = 0
	cr = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if aS < cr {
		goto ad
	}
	cs = 0
	aT = *(*int32)(unsafe.Add(a, _consts[2]))
	ct = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if ct == cs {
		goto ae
	}
	Fn4116(m, aT, 16954067)
	a = m.M
	return 0
ad:
	cu = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	F = Fn2167(m, cu, 20286236)
	a = m.M
	if F == 0 {
		E = aS
		goto c
	}
	an = Fn2163(m, F)
	a = m.M
	aU = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aU {
		G = an
		goto k
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = aV
	if aV != 0 {
		G = an
		goto k
	}
	Fn2144(m, F)
	a = m.M
	G = an
	goto k
ae:
	Fn4116(m, aT, 16801249)
	a = m.M
	return 0
ac:
	ed = *(*int64)(unsafe.Add(a, uint32(l0+56)))
	H = base.I32_wrap_i64(cg - ed)
	goto l
Z:
	if d != l1 {
		goto af
	}
	if -1 < l1 {
		goto ag
	}
	cO = 0
	cP = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4116(m, cP, 16907759)
	a = m.M
	t = cO
f:
	if t != 0 {
		goto ah
	}
	return 0
R:
	ao = H
	goto S
T:
	d = ao
	goto U
m:
	as = 0
	goto Y
b:
	if p == 0 {
		goto m
	}
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if cF == 10 {
		ar = k
		X = l
		goto x
	}
	if uint32(l) < 4 {
		ar = k
		X = l
		goto x
	}
	W = k
	ap = l
ai:
	cG = *(*int32)(unsafe.Add(a, uint32(W)))
	a6 = cG ^ 168430090
	a7 = -2139062144
	if (16843008-a6|a6)&a7 != a7 {
		z = W
		A = ap
		goto d
	}
	a8 = W + 4
	aq = ap + -4
	if 3 < uint32(aq) {
		W = a8
		ap = aq
		goto ai
	}
	ar = a8
	X = aq
x:
	if X == 0 {
		goto m
	}
	z = ar
	A = X
	goto d
w:
	p = base.B2i32(d != aX)
	k = c
	l = d
	goto b
V:
	I = d + -1
	aY = 0
	aZ = base.B2i32(I != aY)
	J = c + 1
	if J&3 == aY {
		p = aZ
		k = J
		l = I
		goto b
	}
	if I == 0 {
		p = aZ
		k = J
		l = I
		goto b
	}
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	if cC == 10 {
		z = J
		A = I
		goto d
	}
	K = d + -2
	a0 = 0
	a1 = base.B2i32(K != a0)
	L = c + 2
	if L&3 == a0 {
		p = a1
		k = L
		l = K
		goto b
	}
	if K == 0 {
		p = a1
		k = L
		l = K
		goto b
	}
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	if cD == 10 {
		z = L
		A = K
		goto d
	}
	N = d + -3
	a2 = 0
	a3 = base.B2i32(N != a2)
	a4 = 3
	O = c + a4
	if O&a4 == a2 {
		p = a3
		k = O
		l = N
		goto b
	}
	if N == 0 {
		p = a3
		k = O
		l = N
		goto b
	}
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	if cE == 10 {
		z = O
		A = N
		goto d
	}
	a5 = d + -4
	p = base.B2i32(a5 != 0)
	k = c + 4
	l = a5
	goto b
X:
	ba = a9 + -1
	if ba != 0 {
		Y = Y + 1
		a9 = ba
		goto W
	}
	goto m
ab:
	be = l0 + 56
	ee = *(*int64)(unsafe.Add(a, uint32(be)))
	*(*int64)(unsafe.Add(a, uint32(be))) = ee + base.I64_extend_i32_s(n)
	return r
aa:
	if c == 0 {
		goto aj
	}
	if n == 1 {
		cK = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
		r = cK*24 + 20268852
		goto e
	}
aj:
	if n == 0 {
		r = 20268832
		goto e
	}
	if !(uint32(n) < 2147483631) {
		cL = 0
		cM = *(*int32)(unsafe.Add(a, _consts[12]))
		Fn4116(m, cM, 16928966)
		a = m.M
		r = cL
		goto e
	}
	q = Fn2372(m, bb+18)
	a = m.M
	if q == 0 {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(q+4))) = 20154224
	bc = *(*int32)(unsafe.Add(a, _consts[13]))
	if 1073741823 < bc {
		goto al
	}
	*(*int32)(unsafe.Add(a, _consts[13])) = bc + 1
al:
	Fn2197(m, q)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(q+8))) = n
	cN = 0
	*(*uint8)(unsafe.Add(a, uint32(q+n+16))) = uint8(cN)
	P = q
am:
	if c == 0 {
		at = P
		goto n
	}
	if n == 0 {
		at = P
		goto n
	}
	base.MemoryCopy(m, P+16, c, n)
	r = P
	goto e
n:
	r = at
	goto e
ak:
	bd = Fn4137(m)
	a = m.M
	if bd != 0 {
		P = bd
		goto am
	}
	at = 0
	goto n
af:
	cU = *(*int32)(unsafe.Add(a, uint32(l0+96)))
	eg = Fn4870(m, 0)
	a = m.M
	cV = Fn4595(m, cU, eg, 0)
	a = m.M
	if cV != 0 {
		goto an
	}
	cW = m.G0
	B = cW - 32
	m.G0 = B
	cX = *(*int32)(unsafe.Add(a, uint32(l0+100)))
	cY = Fn5115(m)
	a = m.M
	if cX != cY {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = l0
	cZ = 0
	c0 = *(*int32)(unsafe.Add(a, _consts[17]))
	c1 = Fn4103(m, c0, 16983070, B)
	a = m.M
	av = cZ
y:
	m.G0 = B + 32
	if av == 0 {
		E = 0
		goto c
	}
an:
	bo = l0 + 100
	c7 = m.G0
	aw = c7 - 16
	m.G0 = aw
	c8 = *(*int32)(unsafe.Add(a, _consts[40]))
	if c8 != 0 {
		goto z
	}
	*(*int32)(unsafe.Add(a, _consts[40])) = 1
	c9 = int32(*(*uint8)(unsafe.Add(a, _consts[41])))
	if c9 != 0 {
		goto ap
	}
	da = 1
	*(*uint8)(unsafe.Add(a, _consts[41])) = uint8(da)
ap:
	ax = 20244208
	db = Fn12477(m, ax)
	a = m.M
	dc = Fn12478(m, ax, 20130272)
	a = m.M
	if dc != 0 {
		goto z
	}
	*(*int32)(unsafe.Add(a, _consts[42])) = ax
z:
	bp = Fn12488(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aw)+12)) = bp
	m.G0 = aw + 16
	*(*int32)(unsafe.Add(a, uint32(bo))) = bp
	bq = 0
	br = 0
	Z = *(*int32)(unsafe.Add(a, _consts[6]))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[7])))
	if aa == br {
		goto aq
	}
	dd = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[7]))) = dd
	de = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[8]))) = de + -1
	Fn2197(m, aa)
	a = m.M
	u = aa
ar:
	*(*int32)(unsafe.Add(a, uint32(u+12))) = 0
	bt = *(*int32)(unsafe.Add(a, _consts[6]))
	bu = *(*int32)(unsafe.Add(a, uint32(bt+3836)))
	bv = bu + 4
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	ay = u + -8
	*(*int32)(unsafe.Add(a, uint32(bw))) = ay
	bx = u + -4
	df = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = bw | df&3
	*(*int32)(unsafe.Add(a, uint32(u+16))) = bq
	*(*int32)(unsafe.Add(a, uint32(u+8))) = bq
	by = bt + 3824
	dg = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(by))) = dg + 1
	*(*int32)(unsafe.Add(a, uint32(ay))) = bu
	*(*int32)(unsafe.Add(a, uint32(bv))) = ay
	b = u
as:
	if b != 0 {
		goto at
	}
	bz = 0
	*(*int32)(unsafe.Add(a, uint32(bo))) = bz
	az = *(*int32)(unsafe.Add(a, uint32(l0+96)))
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(az))))
	dh = base.B2i32(ab == 1)
	if ab == 1 {
		goto au
	}
	bA = ab
av:
	*(*uint8)(unsafe.Add(a, uint32(az))) = uint8(bA)
	if ab == 1 {
		goto aw
	}
	Fn4611(m, az)
	a = m.M
aw:
	return 0
ah:
	bh = l0 + 56
	ef = *(*int64)(unsafe.Add(a, uint32(bh)))
	*(*int64)(unsafe.Add(a, uint32(bh))) = ef + base.I64_extend_i32_s(l1)
	return t
ag:
	if c == 0 {
		goto ax
	}
	if l1 == 1 {
		cQ = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
		t = cQ*24 + 20268852
		goto f
	}
ax:
	if l1 == 0 {
		t = 20268832
		goto f
	}
	if !(uint32(l1) < 2147483631) {
		cR = 0
		cS = *(*int32)(unsafe.Add(a, _consts[12]))
		Fn4116(m, cS, 16928966)
		a = m.M
		t = cR
		goto f
	}
	s = Fn2372(m, l1+17)
	a = m.M
	if s == 0 {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(s+4))) = 20154224
	bf = *(*int32)(unsafe.Add(a, _consts[13]))
	if 1073741823 < bf {
		goto az
	}
	*(*int32)(unsafe.Add(a, _consts[13])) = bf + 1
az:
	Fn2197(m, s)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(s+8))) = l1
	cT = 0
	*(*uint8)(unsafe.Add(a, uint32(s+l1+16))) = uint8(cT)
	Q = s
aA:
	if c == 0 {
		au = Q
		goto o
	}
	if l1 == 0 {
		au = Q
		goto o
	}
	base.MemoryCopy(m, Q+16, c, l1)
	t = Q
	goto f
o:
	t = au
	goto f
ay:
	bg = Fn4137(m)
	a = m.M
	if bg != 0 {
		Q = bg
		goto aA
	}
	au = 0
	goto o
ao:
	c2 = *(*int32)(unsafe.Add(a, _consts[6]))
	c3 = Fn4735(m, c2)
	a = m.M
	bi = Fn4272(m)
	a = m.M
	bj = *(*int32)(unsafe.Add(a, uint32(l0+96)))
	if c3 == 0 {
		bk = 1
		c4 = Fn5125(m, bj, bk)
		a = m.M
		Fn4273(m, bi)
		a = m.M
		av = bk
		goto y
	}
	c5 = Fn5123(m, bj, 1000000, 0)
	a = m.M
	Fn4273(m, bi)
	a = m.M
	bl = 1
	if c5 == bl {
		av = bl
		goto y
	}
	bm = Fn2154(m, l0)
	a = m.M
	if bm == 0 {
		bn = 16998440
		goto aB
	}
	c6 = Fn3115(m, bm)
	a = m.M
	bn = c6
aB:
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = bn
	Fn4738(m, 16782082, 16846685, B+16)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
at:
	if d < 1 {
		bJ = l1
		goto A
	}
	ac = 0
	if -1 < d {
		goto aC
	}
	di = 0
	dj = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4116(m, dj, 16907759)
	a = m.M
	g = di
g:
	if g == 0 {
		e = ac
		goto a
	}
	if g == 0 {
		goto B
	}
	do = *(*int32)(unsafe.Add(a, uint32(b+4)))
	dp = *(*int32)(unsafe.Add(a, uint32(do+84)))
	if dp&33554432 == 0 {
		goto B
	}
	bD = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bD {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = bD + 1
aD:
	dq = *(*int32)(unsafe.Add(a, uint32(b+16)))
	bE = b + 8
	aB = *(*int32)(unsafe.Add(a, uint32(bE)))
	if dq <= aB {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(bE))) = aB + 1
	dr = *(*int32)(unsafe.Add(a, uint32(b+12)))
	*(*int32)(unsafe.Add(a, uint32(dr+aB<<2))) = g
	aC = 0
C:
	ad = *(*int32)(unsafe.Add(a, uint32(g)))
	if -1 < aC {
		goto aF
	}
	if 1073741823 < ad {
		e = ac
		goto a
	}
	bF = ad + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bF
	if bF != 0 {
		e = ac
		goto a
	}
	Fn2144(m, g)
	a = m.M
	e = ac
a:
	cb = 0
	*(*int32)(unsafe.Add(a, uint32(l0+100))) = cb
	aQ = *(*int32)(unsafe.Add(a, uint32(l0+96)))
	al = int32(*(*uint8)(unsafe.Add(a, uint32(aQ))))
	eb = base.B2i32(al == 1)
	if al == 1 {
		goto aG
	}
	cc = al
aH:
	*(*uint8)(unsafe.Add(a, uint32(aQ))) = uint8(cc)
	if al == 1 {
		goto aI
	}
	Fn4611(m, aQ)
	a = m.M
aI:
	cd = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < cd {
		E = e
		goto c
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = ce
	if ce != 0 {
		E = e
		goto c
	}
	Fn2144(m, b)
	a = m.M
	E = e
	goto c
aJ:
	b = br
	goto as
aq:
	bs = Fn4220(m, 20187664)
	a = m.M
	if bs == 0 {
		goto aJ
	}
	u = bs
	goto ar
au:
	bA = bz
	goto av
A:
	dt = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	if dt == 0 {
		goto j
	}
	aD = 0
	ae = Fn7387(m, l0)
	a = m.M
	if ae == aD {
		C = aD
		goto D
	}
	bK = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < bK {
		goto E
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = bL
	if bL != 0 {
		goto E
	}
	Fn2144(m, ae)
	a = m.M
E:
	du = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if du == 0 {
		goto aK
	}
	ei = *(*int64)(unsafe.Add(a, uint32(l0+72)))
	if ei != -1 {
		goto aL
	}
	ch = 0
	dv = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	if dv == 0 {
		am = ch
		goto p
	}
	ej = *(*int64)(unsafe.Add(a, uint32(l0+88)))
	if ej == -1 {
		am = ch
		goto p
	}
aL:
	ci = 0
	cj = *(*int64)(unsafe.Add(a, uint32(l0+64)))
	if cj < ci {
		am = ci
		goto p
	}
	ek = *(*int64)(unsafe.Add(a, uint32(l0+56)))
	am = ek - cj
p:
	el = Fn7388(m, l0, am, 1)
	a = m.M
	ck = -1
	*(*int64)(unsafe.Add(a, uint32(l0+72))) = ck
	if el == ck {
		C = aD
		goto D
	}
aK:
	C = 20198636
D:
	if C != 0 {
		goto aM
	}
	e = 0
	goto a
aC:
	if c == 0 {
		goto aN
	}
	if d == 1 {
		dk = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
		g = dk*24 + 20268852
		goto g
	}
aN:
	if d == 0 {
		g = 20268832
		goto g
	}
	if !(uint32(d) < 2147483631) {
		dl = 0
		dm = *(*int32)(unsafe.Add(a, _consts[12]))
		Fn4116(m, dm, 16928966)
		a = m.M
		g = dl
		goto g
	}
	v = Fn2372(m, d+17)
	a = m.M
	if v == 0 {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(v+4))) = 20154224
	bB = *(*int32)(unsafe.Add(a, _consts[13]))
	if 1073741823 < bB {
		goto aP
	}
	*(*int32)(unsafe.Add(a, _consts[13])) = bB + 1
aP:
	Fn2197(m, v)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(v+8))) = d
	dn = 0
	*(*uint8)(unsafe.Add(a, uint32(v+d+16))) = uint8(dn)
	R = v
aQ:
	if c == 0 {
		aA = R
		goto q
	}
	if d == 0 {
		aA = R
		goto q
	}
	base.MemoryCopy(m, R+16, c, d)
	g = R
	goto g
q:
	g = aA
	goto g
aO:
	bC = Fn4137(m)
	a = m.M
	if bC != 0 {
		R = bC
		goto aQ
	}
	aA = 0
	goto q
B:
	Fn4147(m, 16960581, 569)
	a = m.M
	aC = -1
	goto C
aE:
	ds = Fn1566(m, b, g)
	a = m.M
	aC = ds
	goto C
aF:
	if 1073741823 < ad {
		goto F
	}
	bG = ad + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bG
	if bG != 0 {
		goto F
	}
	Fn2144(m, g)
	a = m.M
F:
	bH = l0 + 56
	eh = *(*int64)(unsafe.Add(a, uint32(bH)))
	*(*int64)(unsafe.Add(a, uint32(bH))) = eh + base.I64_extend_i32_u(d)
	if -1 < l1 {
		goto aR
	}
	bI = 0
aS:
	bJ = l1 - bI
	goto A
aR:
	bI = ao
	goto aS
j:
	aE = l0 + 72
	*(*int64)(unsafe.Add(a, uint32(aE))) = -1
	aF = l0 + 48
	dw = *(*int32)(unsafe.Add(a, uint32(aF)))
	bO = l0 + 104
	dx = *(*int32)(unsafe.Add(a, uint32(bO)))
	aG = Fn7386(m, l0, dw, dx)
	a = m.M
	if aG < 1 {
		b8 = aG
		goto G
	}
	D = bJ
	S = aG
aT:
	cl = base.I64_extend_i32_u(S)
	*(*int64)(unsafe.Add(a, uint32(l0+64))) = cl
	*(*int64)(unsafe.Add(a, uint32(aE))) = cl
	i = *(*int32)(unsafe.Add(a, uint32(aF)))
	if uint32(D) < uint32(S) {
		goto aU
	}
	h = S
aV:
	bP = i + h
	if uint32(bP) <= uint32(i) {
		goto H
	}
	T = 0
aW:
	dy = int32(*(*uint8)(unsafe.Add(a, uint32(i+T))))
	if dy == 10 {
		goto aX
	}
	bQ = T + 1
	if uint32(bP) <= uint32(i+bQ) {
		goto H
	}
	T = bQ
	goto aW
aM:
	bM = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bM {
		goto j
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bN
	if bN != 0 {
		goto j
	}
	Fn2144(m, C)
	a = m.M
	goto j
G:
	if b8 != -1 {
		goto aY
	}
	e = 0
	goto a
r:
	Fn2144(m, aO)
	a = m.M
	e = aP
	goto a
I:
	*(*int64)(unsafe.Add(a, uint32(l0+56))) = cm
	ah = 0
	if j == ah {
		goto J
	}
	dS = *(*int32)(unsafe.Add(a, uint32(b+4)))
	dT = *(*int32)(unsafe.Add(a, uint32(dS+84)))
	if dT&33554432 == 0 {
		goto J
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < b1 {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = b1 + 1
aZ:
	dU = *(*int32)(unsafe.Add(a, uint32(b+16)))
	b2 = b + 8
	aM = *(*int32)(unsafe.Add(a, uint32(b2)))
	if dU <= aM {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(b2))) = aM + 1
	dV = *(*int32)(unsafe.Add(a, uint32(b+12)))
	*(*int32)(unsafe.Add(a, uint32(dV+aM<<2))) = j
	aN = 0
K:
	if aN < 0 {
		goto a1
	}
	b3 = 20268832
	dX = m.G0
	ai = dX - 16
	m.G0 = ai
	dY = *(*int32)(unsafe.Add(a, _consts[43]))
	dZ = int32(*(*uint8)(unsafe.Add(a, uint32(dY+87))))
	if dZ&8 != 0 {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = b3
	d0 = 0
	d1 = *(*int32)(unsafe.Add(a, _consts[23]))
	d2 = Fn4103(m, d1, 16977008, ai)
	a = m.M
	aj = d0
a3:
	m.G0 = ai + 16
	b4 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < b4 {
		e = aj
		goto a
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = b5
	if b5 == 0 {
		aO = j
		aP = aj
		goto r
	}
	e = aj
	goto a
a4:
	j = x
	cm = base.I64_extend_i32_s(o)
	goto I
H:
	af = 0
	if -1 < h {
		goto a5
	}
	dF = 0
	dG = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4116(m, dG, 16907759)
	a = m.M
	f = dF
h:
	if f == 0 {
		e = af
		goto a
	}
	if uint32(S) < uint32(D) {
		goto a6
	}
	j = f
	cm = base.I64_extend_i32_u(h)
	goto I
aU:
	h = D
	goto aV
aX:
	o = T + 1
	if -1 < o {
		goto a7
	}
	dz = 0
	dA = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4116(m, dA, 16907759)
	a = m.M
	x = dz
i:
	if x != 0 {
		goto a4
	}
	e = 0
	goto a
a7:
	if i == 0 {
		goto a8
	}
	if o == 1 {
		dB = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
		x = dB*24 + 20268852
		goto i
	}
a8:
	if o == 0 {
		x = 20268832
		goto i
	}
	if !(uint32(o) < 2147483631) {
		dC = 0
		dD = *(*int32)(unsafe.Add(a, _consts[12]))
		Fn4116(m, dD, 16928966)
		a = m.M
		x = dC
		goto i
	}
	w = Fn2372(m, T+18)
	a = m.M
	if w == 0 {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(w+4))) = 20154224
	bR = *(*int32)(unsafe.Add(a, _consts[13]))
	if 1073741823 < bR {
		goto ba
	}
	*(*int32)(unsafe.Add(a, _consts[13])) = bR + 1
ba:
	Fn2197(m, w)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(w+8))) = o
	dE = 0
	*(*uint8)(unsafe.Add(a, uint32(w+o+16))) = uint8(dE)
	U = w
bb:
	if i == 0 {
		aH = U
		goto s
	}
	if o == 0 {
		aH = U
		goto s
	}
	base.MemoryCopy(m, U+16, i, o)
	x = U
	goto i
s:
	x = aH
	goto i
a9:
	bS = Fn4137(m)
	a = m.M
	if bS != 0 {
		U = bS
		goto bb
	}
	aH = 0
	goto s
a5:
	if i == 0 {
		goto bc
	}
	if h == 1 {
		dH = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
		f = dH*24 + 20268852
		goto h
	}
bc:
	if h == 0 {
		f = 20268832
		goto h
	}
	if !(uint32(h) < 2147483631) {
		dI = 0
		dJ = *(*int32)(unsafe.Add(a, _consts[12]))
		Fn4116(m, dJ, 16928966)
		a = m.M
		f = dI
		goto h
	}
	y = Fn2372(m, h+17)
	a = m.M
	if y == 0 {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(y+4))) = 20154224
	bT = *(*int32)(unsafe.Add(a, _consts[13]))
	if 1073741823 < bT {
		goto be
	}
	*(*int32)(unsafe.Add(a, _consts[13])) = bT + 1
be:
	Fn2197(m, y)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(y+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(y+8))) = h
	dK = 0
	*(*uint8)(unsafe.Add(a, uint32(y+h+16))) = uint8(dK)
	V = y
bf:
	if i == 0 {
		aI = V
		goto t
	}
	if h == 0 {
		aI = V
		goto t
	}
	base.MemoryCopy(m, V+16, i, h)
	f = V
	goto h
t:
	f = aI
	goto h
bd:
	bU = Fn4137(m)
	a = m.M
	if bU != 0 {
		V = bU
		goto bf
	}
	aI = 0
	goto t
a6:
	if f == 0 {
		goto L
	}
	dL = *(*int32)(unsafe.Add(a, uint32(b+4)))
	dM = *(*int32)(unsafe.Add(a, uint32(dL+84)))
	if dM&33554432 == 0 {
		goto L
	}
	bV = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bV {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = bV + 1
bg:
	dN = *(*int32)(unsafe.Add(a, uint32(b+16)))
	bW = b + 8
	aJ = *(*int32)(unsafe.Add(a, uint32(bW)))
	if dN <= aJ {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(bW))) = aJ + 1
	dO = *(*int32)(unsafe.Add(a, uint32(b+12)))
	*(*int32)(unsafe.Add(a, uint32(dO+aJ<<2))) = f
	aK = 0
M:
	ag = *(*int32)(unsafe.Add(a, uint32(f)))
	if -1 < aK {
		goto bi
	}
	if 1073741823 < ag {
		e = af
		goto a
	}
	bX = ag + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bX
	if bX == 0 {
		aO = f
		aP = af
		goto r
	}
	e = af
	goto a
L:
	Fn4147(m, 16960581, 569)
	a = m.M
	aK = -1
	goto M
bh:
	dP = Fn1566(m, b, f)
	a = m.M
	aK = dP
	goto M
bi:
	if 1073741823 < ag {
		goto N
	}
	bY = ag + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bY
	if bY != 0 {
		goto N
	}
	Fn2144(m, f)
	a = m.M
N:
	*(*int64)(unsafe.Add(a, uint32(aE))) = -1
	bZ = 0
	if D < bZ {
		goto bj
	}
	b0 = h
bk:
	dQ = *(*int32)(unsafe.Add(a, uint32(aF)))
	dR = *(*int32)(unsafe.Add(a, uint32(bO)))
	aL = Fn7386(m, l0, dQ, dR)
	a = m.M
	if 1 <= aL {
		D = D - b0
		S = aL
		goto aT
	}
	b8 = aL
	goto G
bj:
	b0 = bZ
	goto bk
a1:
	b6 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < b6 {
		e = ah
		goto a
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = b7
	if b7 != 0 {
		e = ah
		goto a
	}
	aO = j
	aP = ah
	goto r
J:
	Fn4147(m, 16960581, 569)
	a = m.M
	aN = -1
	goto K
a0:
	dW = Fn1566(m, b, j)
	a = m.M
	aN = dW
	goto K
a2:
	d3 = Fn765(m, b3, b)
	a = m.M
	aj = d3
	goto a3
aY:
	b9 = 20268832
	d4 = m.G0
	ak = d4 - 16
	m.G0 = ak
	d5 = *(*int32)(unsafe.Add(a, _consts[43]))
	d6 = int32(*(*uint8)(unsafe.Add(a, uint32(d5+87))))
	if d6&8 != 0 {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = b9
	d7 = 0
	d8 = *(*int32)(unsafe.Add(a, _consts[23]))
	d9 = Fn4103(m, d8, 16977008, ak)
	a = m.M
	ca = d7
bm:
	m.G0 = ak + 16
	e = ca
	goto a
bl:
	ea = Fn765(m, b9, b)
	a = m.M
	ca = ea
	goto bm
aG:
	cc = cb
	goto aH
}
func Fn7514(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aK, b, h, aL, p, D, E, q, S, F, G, r, k, l, H, T int32
	var aM, aN, aO, aP, U, V, n, e, aQ, aR, aS, aT, d, g, o, W int32
	var X, aU, aV, aW, aX, Y, Z, i, s, aa, ab, t, aY, aZ, ac, ad int32
	var u, ae, af, ag, v, ah, ai, aj, w, ak, al, a0, am, a1, a2, an int32
	var a3, j, a4, ao, a5, ap, x, aq, a6, y, a7, I, a8, ar, as, J int32
	var at, au, a9, K, ba, av, bb, bc, bd, be, L, aw, bf, bg, bh, ax int32
	var ay, bi, bj, az, N, bk, aA, aB, bl, bm, bn, bo, aC, O, z, aD int32
	var bp, aE, aF, bq, P, A, aG, br, aH, bs, B, Q, bt, bu, aI, bv int32
	var f, bw, R, aJ, bx, by, bz, bA, bB, bC, bD, c int32
	var C int64
	_, _, _, _, _, _, _ = aP, aX, be, bn, bz, bB, bD
	aK = m.G0
	b = aK - 64
	m.G0 = b
	h = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if l2 == 0 {
		goto v
	}
	aL = *(*int32)(unsafe.Add(a, uint32(l2+8)))
	D = l1 + 16
	E = aL + h
h:
	q = 0
	S = Fn4244(m, D, h, l2, q, 20489792, q, 2, q, q, b+56)
	a = m.M
	if S != 0 {
		F = S
		G = E
		goto i
	}
	c = -1
a:
	m.G0 = b + 64
	return c
i:
	r = 0
	if G != 0 {
		goto w
	}
	H = 0
j:
	V = 0
	n = H
	e = 17063705
x:
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	switch aQ {
	case 0:
		d = n
		g = e
		o = r
		goto b
	default:
	case 10:
		goto y
	case 13:
		goto z
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b))) = V
	bC = *(*int32)(unsafe.Add(a, _consts[2]))
	bD = Fn4103(m, bC, 16983668, b)
	a = m.M
	c = -1
	goto a
v:
	p = l1 + 16
	if p == 0 {
		D = p
		E = h
		goto h
	}
	if 3 <= uint32(h) {
		D = p
		E = h
		goto h
	}
	F = p
	G = h
	goto i
b:
	W = base.B2i32(d != 0) & base.B2i32(d != 20198636)
	if W != 1 {
		goto k
	}
	X = *(*int32)(unsafe.Add(a, uint32(d+4)))
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(X+87))))
	if aU&16 != 0 {
		goto k
	}
	aV = *(*int32)(unsafe.Add(a, uint32(X+12)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aV
	aW = *(*int32)(unsafe.Add(a, _consts[23]))
	aX = Fn4103(m, aW, 16850538, b+16)
	a = m.M
	c = -1
	goto a
A:
	T = *(*int32)(unsafe.Add(a, uint32(l+4)))
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(T+87))))
	if aM&16 != 0 {
		goto B
	}
	aN = *(*int32)(unsafe.Add(a, uint32(T+12)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aN
	aO = *(*int32)(unsafe.Add(a, _consts[23]))
	aP = Fn4103(m, aO, 16850584, b+48)
	a = m.M
	c = -1
	goto a
w:
	k = *(*int32)(unsafe.Add(a, uint32(F)))
	if G != 1 {
		goto C
	}
	if k != 0 {
		H = k
		goto j
	}
C:
	l = *(*int32)(unsafe.Add(a, uint32(F+4)))
	if l == 20198636 {
		d = k
		g = 0
		o = 1
		goto b
	}
	if l != 0 {
		goto A
	}
	H = k
	goto j
B:
	U = Fn3114(m, l, 0)
	a = m.M
	if U != 0 {
		V = l
		n = k
		e = U
		goto x
	}
	c = -1
	goto a
y:
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(e+1))))
	if aT != 0 {
		goto c
	}
	d = n
	g = e
	o = r
	goto b
z:
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(e+1))))
	switch aR {
	case 0:
		d = n
		g = e
		o = r
		goto b
	default:
		goto c
	case 10:
	}
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(e+2))))
	if aS == 0 {
		d = n
		g = e
		o = r
		goto b
	}
	goto c
k:
	Y = 0
	*(*uint8)(unsafe.Add(a, uint32(l0+32))) = uint8(Y)
	Z = l0 + 28
	i = *(*int32)(unsafe.Add(a, uint32(Z)))
	if i == Y {
		goto l
	}
	s = *(*int32)(unsafe.Add(a, uint32(i)))
	if s == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = 0
	aa = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aa {
		goto d
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ab
	if ab != 0 {
		goto d
	}
	Fn2144(m, s)
	a = m.M
d:
	t = *(*int32)(unsafe.Add(a, _consts[6]))
	aY = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[28])))
	if aY != 0 {
		goto D
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(i))) = aZ
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[28]))) = 1
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[29]))) = i
E:
	ac = 0
	*(*int32)(unsafe.Add(a, uint32(Z))) = ac
	ad = l0 + 40
	u = *(*int32)(unsafe.Add(a, uint32(ad)))
	if u == ac {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = 0
	ae = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ae {
		goto e
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = af
	if af != 0 {
		goto e
	}
	Fn2144(m, u)
	a = m.M
e:
	ag = l0 + 44
	v = *(*int32)(unsafe.Add(a, uint32(ag)))
	if v == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = 0
	ah = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ah {
		goto f
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ai
	if ai != 0 {
		goto f
	}
	Fn2144(m, v)
	a = m.M
f:
	aj = l0 + 36
	w = *(*int32)(unsafe.Add(a, uint32(aj)))
	if w == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = 0
	ak = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ak {
		goto g
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = al
	if al != 0 {
		goto g
	}
	Fn2144(m, w)
	a = m.M
g:
	if o == 0 {
		goto F
	}
	a0 = 257
	*(*uint16)(unsafe.Add(a, uint32(l0+34))) = uint16(a0)
m:
	x = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	aq = 20482280
	a6 = m.G0
	y = a6 - 16
	m.G0 = y
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(x+85))))
	if a7&2 == 0 {
		goto n
	}
	I = *(*int32)(unsafe.Add(a, uint32(x+448)))
	if I == 0 {
		goto G
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(I+44)))
	if a8 == aq {
		L = I
		goto o
	}
G:
	ar = *(*int32)(unsafe.Add(a, uint32(x+172)))
	as = *(*int32)(unsafe.Add(a, uint32(ar+8)))
	if as < 2 {
		goto n
	}
	J = ar + 20
	at = as + -1
H:
	au = *(*int32)(unsafe.Add(a, uint32(J)))
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(au+85))))
	if a9&2 == 0 {
		goto p
	}
	K = *(*int32)(unsafe.Add(a, uint32(au+448)))
	if K == 0 {
		goto p
	}
	ba = *(*int32)(unsafe.Add(a, uint32(K+44)))
	if ba == aq {
		L = K
		goto o
	}
p:
	av = at + -1
	if av != 0 {
		J = J + 4
		at = av
		goto H
	}
n:
	bb = *(*int32)(unsafe.Add(a, uint32(x+12)))
	*(*int32)(unsafe.Add(a, uint32(y))) = bb
	bc = 0
	bd = *(*int32)(unsafe.Add(a, _consts[23]))
	be = Fn4103(m, bd, 16923199, y)
	a = m.M
	L = bc
o:
	m.G0 = y + 16
	aw = *(*int32)(unsafe.Add(a, uint32(L+12)))
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(l0+34))))
	if bf == 0 {
		goto q
	}
	bg = *(*int32)(unsafe.Add(a, uint32(aw+12)))
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(l0+35))))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 20198636
	if bh != 0 {
		goto I
	}
	ax = 20150632
J:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ax
	ay = b + 32
	bi = 0
	bj = m.G0
	az = 16
	N = bj - az
	m.G0 = N
	bk = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = ay
	aA = Fn875(m, bk, bi, bg, ay)
	a = m.M
	m.G0 = N + az
	*(*int32)(unsafe.Add(a, uint32(l0+36))) = aA
	if aA != 0 {
		goto q
	}
	c = -1
	goto a
l:
	goto E
D:
	Fn2365(m, i)
	a = m.M
	goto l
F:
	am = Fn12685(m, g)
	a = m.M
	if -1 < am {
		goto K
	}
	a1 = 0
	a2 = *(*int32)(unsafe.Add(a, _consts[12]))
	Fn4116(m, a2, 16900328)
	a = m.M
	j = a1
L:
	*(*int32)(unsafe.Add(a, uint32(l0+40))) = j
	if j != 0 {
		goto M
	}
	c = -1
	goto a
K:
	an = 0
	a3 = Fn3050(m, g, am, 1, an, an)
	a = m.M
	j = a3
	goto L
M:
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	ao = 0
	*(*uint8)(unsafe.Add(a, uint32(l0+35))) = uint8(ao)
	*(*uint8)(unsafe.Add(a, uint32(l0+34))) = uint8(base.B2i32(a4 == ao))
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if a5 != 13 {
		goto m
	}
	ap = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ap {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = ap + 1
N:
	*(*int32)(unsafe.Add(a, uint32(l0+44))) = j
	goto m
q:
	aB = 0
	*(*int32)(unsafe.Add(a, uint32(l0+16))) = aB
	if W == aB {
		goto r
	}
	bl = *(*int32)(unsafe.Add(a, uint32(d+4)))
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(bl+87))))
	if bm&16 != 0 {
		goto O
	}
	bn = Fn4136(m)
	a = m.M
	aC = -1
P:
	if aC < 1 {
		goto r
	}
	O = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if 3 < uint32(O) {
		z = 2
		goto s
	}
	if 1 < uint32(O) {
		goto Q
	}
	if base.F64_ge(base.F64_mul(base.F64_convert_i32_u(O), float64(1.125)), float64(1)) != 0 {
		z = 4
		goto s
	}
	z = 2
s:
	aD = l0 + 8
	bp = *(*int32)(unsafe.Add(a, uint32(aD)))
	aE = Fn2364(m, bp, z<<2)
	a = m.M
	if aE == 0 {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = aE
	*(*int32)(unsafe.Add(a, uint32(l0+20))) = z
Q:
	aF = 0
	*(*int32)(unsafe.Add(a, uint32(l0+12))) = aF
	*(*int32)(unsafe.Add(a, uint32(l0+24))) = 1
	bq = Fn7515(m, l0, d)
	a = m.M
	if aF <= bq {
		goto t
	}
	c = -1
	goto a
I:
	ax = 20150616
	goto J
S:
	bA = *(*int32)(unsafe.Add(a, _consts[0]))
	bB = Fn1132(m, bA)
	a = m.M
	c = -1
	goto a
R:
	by = *(*int32)(unsafe.Add(a, _consts[0]))
	bz = Fn1132(m, by)
	a = m.M
	c = -1
	goto a
t:
	*(*int32)(unsafe.Add(a, uint32(l0+56))) = aw
	aJ = 0
	*(*int32)(unsafe.Add(a, uint32(l0+12))) = aJ
	bx = 1
	*(*uint16)(unsafe.Add(a, uint32(l0+32))) = uint16(bx)
	c = aJ
	goto a
r:
	P = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if 3 < uint32(P) {
		A = 2
		goto u
	}
	if 1 < uint32(P) {
		goto T
	}
	if base.F64_ge(base.F64_mul(base.F64_convert_i32_u(P), float64(1.125)), float64(1)) != 0 {
		A = 4
		goto u
	}
	A = 2
u:
	aG = l0 + 8
	br = *(*int32)(unsafe.Add(a, uint32(aG)))
	aH = Fn2364(m, br, A<<2)
	a = m.M
	if aH == 0 {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = aH
	*(*int32)(unsafe.Add(a, uint32(l0+20))) = A
T:
	bs = 0
	B = *(*int32)(unsafe.Add(a, _consts[6]))
	Q = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[29])))
	if Q == bs {
		goto U
	}
	bt = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[29]))) = bt
	bu = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[28]))) = bu + -1
	f = Q
V:
	C = 0
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = C
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = 0
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = C
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = C
	*(*int64)(unsafe.Add(a, uint32(f))) = C
	*(*int32)(unsafe.Add(a, uint32(f+28))) = 127
	bw = 1
	*(*uint8)(unsafe.Add(a, uint32(f+32))) = uint8(bw)
	R = f
W:
	*(*int32)(unsafe.Add(a, uint32(l0+28))) = R
	if R != 0 {
		goto X
	}
	c = -1
	goto a
O:
	bo = *(*int32)(unsafe.Add(a, uint32(d+8)))
	aC = bo
	goto P
U:
	aI = Fn2362(m, 36)
	a = m.M
	if aI != 0 {
		f = aI
		goto V
	}
	bv = Fn4137(m)
	a = m.M
	R = bv
	goto W
X:
	*(*int32)(unsafe.Add(a, uint32(l0+24))) = 2
	goto t
}
func Fn7537(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, z, A, B, d, C, D, E, e, F, G, H, f, I, J int32
	var K, g, L, N, O, h, P, Q, R, i, S, T, U, j, V, W int32
	var X, k, Y, Z, aa, l, ab, ac, ad, n, ae, af, ag, o, ah, ai int32
	var aj, p, ak, al, am, q, an, ao, ap, r, aq, ar, as, s, at, au int32
	var av, t, aw, ax, ay, u, az, aA, aB, v, aC, aD, aE, w, aF, aG int32
	var aH, x, aI, aJ, aK, y, aL, aM int32
	b = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if c == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = 0
		z = *(*int32)(unsafe.Add(a, uint32(c)))
		if 1073741823 < z {
		} else {
			A = z + -1
			*(*int32)(unsafe.Add(a, uint32(c))) = A
			if A != 0 {
			} else {
				Fn2144(m, c)
				a = m.M
			}
		}
	}
	B = b + 4
	d = *(*int32)(unsafe.Add(a, uint32(B)))
	if d == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(B))) = 0
		C = *(*int32)(unsafe.Add(a, uint32(d)))
		if 1073741823 < C {
		} else {
			D = C + -1
			*(*int32)(unsafe.Add(a, uint32(d))) = D
			if D != 0 {
			} else {
				Fn2144(m, d)
				a = m.M
			}
		}
	}
	E = b + 8
	e = *(*int32)(unsafe.Add(a, uint32(E)))
	if e == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(E))) = 0
		F = *(*int32)(unsafe.Add(a, uint32(e)))
		if 1073741823 < F {
		} else {
			G = F + -1
			*(*int32)(unsafe.Add(a, uint32(e))) = G
			if G != 0 {
			} else {
				Fn2144(m, e)
				a = m.M
			}
		}
	}
	H = b + 12
	f = *(*int32)(unsafe.Add(a, uint32(H)))
	if f == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(H))) = 0
		I = *(*int32)(unsafe.Add(a, uint32(f)))
		if 1073741823 < I {
		} else {
			J = I + -1
			*(*int32)(unsafe.Add(a, uint32(f))) = J
			if J != 0 {
			} else {
				Fn2144(m, f)
				a = m.M
			}
		}
	}
	K = b + 16
	g = *(*int32)(unsafe.Add(a, uint32(K)))
	if g == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(K))) = 0
		L = *(*int32)(unsafe.Add(a, uint32(g)))
		if 1073741823 < L {
		} else {
			N = L + -1
			*(*int32)(unsafe.Add(a, uint32(g))) = N
			if N != 0 {
			} else {
				Fn2144(m, g)
				a = m.M
			}
		}
	}
	O = b + 20
	h = *(*int32)(unsafe.Add(a, uint32(O)))
	if h == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(O))) = 0
		P = *(*int32)(unsafe.Add(a, uint32(h)))
		if 1073741823 < P {
		} else {
			Q = P + -1
			*(*int32)(unsafe.Add(a, uint32(h))) = Q
			if Q != 0 {
			} else {
				Fn2144(m, h)
				a = m.M
			}
		}
	}
	R = b + 24
	i = *(*int32)(unsafe.Add(a, uint32(R)))
	if i == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(R))) = 0
		S = *(*int32)(unsafe.Add(a, uint32(i)))
		if 1073741823 < S {
		} else {
			T = S + -1
			*(*int32)(unsafe.Add(a, uint32(i))) = T
			if T != 0 {
			} else {
				Fn2144(m, i)
				a = m.M
			}
		}
	}
	U = b + 28
	j = *(*int32)(unsafe.Add(a, uint32(U)))
	if j == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(U))) = 0
		V = *(*int32)(unsafe.Add(a, uint32(j)))
		if 1073741823 < V {
		} else {
			W = V + -1
			*(*int32)(unsafe.Add(a, uint32(j))) = W
			if W != 0 {
			} else {
				Fn2144(m, j)
				a = m.M
			}
		}
	}
	X = b + 32
	k = *(*int32)(unsafe.Add(a, uint32(X)))
	if k == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(X))) = 0
		Y = *(*int32)(unsafe.Add(a, uint32(k)))
		if 1073741823 < Y {
		} else {
			Z = Y + -1
			*(*int32)(unsafe.Add(a, uint32(k))) = Z
			if Z != 0 {
			} else {
				Fn2144(m, k)
				a = m.M
			}
		}
	}
	aa = b + 36
	l = *(*int32)(unsafe.Add(a, uint32(aa)))
	if l == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(aa))) = 0
		ab = *(*int32)(unsafe.Add(a, uint32(l)))
		if 1073741823 < ab {
		} else {
			ac = ab + -1
			*(*int32)(unsafe.Add(a, uint32(l))) = ac
			if ac != 0 {
			} else {
				Fn2144(m, l)
				a = m.M
			}
		}
	}
	ad = b + 40
	n = *(*int32)(unsafe.Add(a, uint32(ad)))
	if n == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(ad))) = 0
		ae = *(*int32)(unsafe.Add(a, uint32(n)))
		if 1073741823 < ae {
		} else {
			af = ae + -1
			*(*int32)(unsafe.Add(a, uint32(n))) = af
			if af != 0 {
			} else {
				Fn2144(m, n)
				a = m.M
			}
		}
	}
	ag = b + 44
	o = *(*int32)(unsafe.Add(a, uint32(ag)))
	if o == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(ag))) = 0
		ah = *(*int32)(unsafe.Add(a, uint32(o)))
		if 1073741823 < ah {
		} else {
			ai = ah + -1
			*(*int32)(unsafe.Add(a, uint32(o))) = ai
			if ai != 0 {
			} else {
				Fn2144(m, o)
				a = m.M
			}
		}
	}
	aj = b + 48
	p = *(*int32)(unsafe.Add(a, uint32(aj)))
	if p == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(aj))) = 0
		ak = *(*int32)(unsafe.Add(a, uint32(p)))
		if 1073741823 < ak {
		} else {
			al = ak + -1
			*(*int32)(unsafe.Add(a, uint32(p))) = al
			if al != 0 {
			} else {
				Fn2144(m, p)
				a = m.M
			}
		}
	}
	am = b + 52
	q = *(*int32)(unsafe.Add(a, uint32(am)))
	if q == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(am))) = 0
		an = *(*int32)(unsafe.Add(a, uint32(q)))
		if 1073741823 < an {
		} else {
			ao = an + -1
			*(*int32)(unsafe.Add(a, uint32(q))) = ao
			if ao != 0 {
			} else {
				Fn2144(m, q)
				a = m.M
			}
		}
	}
	ap = b + 56
	r = *(*int32)(unsafe.Add(a, uint32(ap)))
	if r == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(ap))) = 0
		aq = *(*int32)(unsafe.Add(a, uint32(r)))
		if 1073741823 < aq {
		} else {
			ar = aq + -1
			*(*int32)(unsafe.Add(a, uint32(r))) = ar
			if ar != 0 {
			} else {
				Fn2144(m, r)
				a = m.M
			}
		}
	}
	as = b + 60
	s = *(*int32)(unsafe.Add(a, uint32(as)))
	if s == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(as))) = 0
		at = *(*int32)(unsafe.Add(a, uint32(s)))
		if 1073741823 < at {
		} else {
			au = at + -1
			*(*int32)(unsafe.Add(a, uint32(s))) = au
			if au != 0 {
			} else {
				Fn2144(m, s)
				a = m.M
			}
		}
	}
	av = b + 64
	t = *(*int32)(unsafe.Add(a, uint32(av)))
	if t == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(av))) = 0
		aw = *(*int32)(unsafe.Add(a, uint32(t)))
		if 1073741823 < aw {
		} else {
			ax = aw + -1
			*(*int32)(unsafe.Add(a, uint32(t))) = ax
			if ax != 0 {
			} else {
				Fn2144(m, t)
				a = m.M
			}
		}
	}
	ay = b + 68
	u = *(*int32)(unsafe.Add(a, uint32(ay)))
	if u == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(ay))) = 0
		az = *(*int32)(unsafe.Add(a, uint32(u)))
		if 1073741823 < az {
		} else {
			aA = az + -1
			*(*int32)(unsafe.Add(a, uint32(u))) = aA
			if aA != 0 {
			} else {
				Fn2144(m, u)
				a = m.M
			}
		}
	}
	aB = b + 72
	v = *(*int32)(unsafe.Add(a, uint32(aB)))
	if v == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(aB))) = 0
		aC = *(*int32)(unsafe.Add(a, uint32(v)))
		if 1073741823 < aC {
		} else {
			aD = aC + -1
			*(*int32)(unsafe.Add(a, uint32(v))) = aD
			if aD != 0 {
			} else {
				Fn2144(m, v)
				a = m.M
			}
		}
	}
	aE = b + 76
	w = *(*int32)(unsafe.Add(a, uint32(aE)))
	if w == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(aE))) = 0
		aF = *(*int32)(unsafe.Add(a, uint32(w)))
		if 1073741823 < aF {
		} else {
			aG = aF + -1
			*(*int32)(unsafe.Add(a, uint32(w))) = aG
			if aG != 0 {
			} else {
				Fn2144(m, w)
				a = m.M
			}
		}
	}
	aH = b + 80
	x = *(*int32)(unsafe.Add(a, uint32(aH)))
	if x == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(aH))) = 0
		aI = *(*int32)(unsafe.Add(a, uint32(x)))
		if 1073741823 < aI {
		} else {
			aJ = aI + -1
			*(*int32)(unsafe.Add(a, uint32(x))) = aJ
			if aJ != 0 {
			} else {
				Fn2144(m, x)
				a = m.M
			}
		}
	}
	aK = b + 84
	y = *(*int32)(unsafe.Add(a, uint32(aK)))
	if y == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(aK))) = 0
		aL = *(*int32)(unsafe.Add(a, uint32(y)))
		if 1073741823 < aL {
		} else {
			aM = aL + -1
			*(*int32)(unsafe.Add(a, uint32(y))) = aM
			if aM != 0 {
			} else {
				Fn2144(m, y)
				a = m.M
			}
		}
	}
	return 0
}
func Fn7676(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var db, b, dc, an, G, a4, ao, a5, c, a6, dd, k, de, df, dg, S int32
	var dh, a7, a8, a9, ba, di, ap, aq, bb, dj, T, bc, bd, dk, be, U int32
	var bf, bg, ar, dl, bh, dm, bi, H, bj, as, bk, dn, p, bl, bm, do int32
	var bn, bo, V, bp, bq, dp, dq, at, dr, W, au, av, br, bs, ds, X int32
	var bt, dt, aw, ax, bu, Y, Z, du, dv, bv, q, bw, bx, by, bz, ay int32
	var bA, dw, bB, dx, d, bC, bD, bE, I, az, bF, bG, dy, bH, aA, bI int32
	var dz, bJ, dA, bK, dB, dC, dD, dE, aB, bL, v, g, dF, dG, dH, bM int32
	var aa, l, dI, dJ, dK, dL, dM, r, bN, dN, bO, J, aC, w, ab, dO int32
	var aD, dP, dQ, bP, K, ac, dR, bQ, bR, bS, bT, bU, x, bV, bW, dS int32
	var bX, bY, bZ, dT, b0, dU, ad, y, aE, h, dV, dW, b1, dX, b2, aF int32
	var dY, dZ, aG, b3, b4, aH, aI, b5, b6, d0, aJ, d1, d2, b7, b8, b9 int32
	var aK, ca, s, f, d3, d4, d5, cb, ae, d6, aL, d7, d8, cc, L, af int32
	var d9, cd, ce, cf, cg, ch, z, ci, cj, ea, ck, cl, cm, eb, cn, ec int32
	var ag, A, ah, n, ed, ee, ef, eg, eh, t, co, ei, cp, N, aM, B int32
	var aN, e, ej, ek, cq, el, cr, aO, em, en, aP, cs, ct, eo, cu, cv int32
	var ep, cw, eq, er, cx, es, cy, aQ, et, eu, aR, cz, cA, ev, O, aS int32
	var aT, cB, ew, i, C, ex, ey, ez, cC, ai, o, eA, eB, eC, eD, eE int32
	var u, cD, eF, cE, P, aU, D, aj, eG, aV, eH, eI, cF, Q, ak, eJ int32
	var cG, cH, cI, cJ, cK, E, cL, cM, eK, cN, cO, cP, eL, cQ, eM, al int32
	var F, aW, j, eN, eO, cR, eP, cS, aX, eQ, eR, aY, cT, cU, aZ, cV int32
	var cW, R, cX, eS, am, cY, cZ, c0, c1, c2, eT, a0, c3, c4, a1, c5 int32
	var c6, c7, c8, a2, c9, da, a3 int32
	_, _ = do, dC
	db = m.G0
	b = db - 144
	m.G0 = b
	if l3 == 0 {
		goto Y
	}
	dc = *(*int32)(unsafe.Add(a, uint32(l3+8)))
	an = dc + l2
w:
	G = 0
	a4 = Fn4244(m, l1, l2, G, l3, 20494504, 1, 2, G, G, b+4)
	a = m.M
	if a4 == G {
		a3 = G
		goto x
	}
	ao = a4
	a5 = an
Z:
	c = *(*int32)(unsafe.Add(a, uint32(ao)))
	a6 = 0
	if a5 == 1 {
		H = a6
		goto y
	}
	dd = *(*int32)(unsafe.Add(a, uint32(ao+4)))
	k = Fn507(m, dd)
	a = m.M
	if k == 0 {
		goto aa
	}
	if k != 0 {
		goto ab
	}
	Fn4147(m, 16960771, 714)
	a = m.M
z:
	be = -1
ac:
	U = be
A:
	bf = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bf {
		goto B
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bg
	if bg != 0 {
		goto B
	}
	Fn2144(m, k)
	a = m.M
B:
	if U != -1 {
		H = U
		goto y
	}
aa:
	ar = 0
	dl = *(*int32)(unsafe.Add(a, _consts[0]))
	bh = *(*int32)(unsafe.Add(a, uint32(dl+88)))
	if bh == ar {
		bi = ar
		goto ad
	}
	dm = *(*int32)(unsafe.Add(a, uint32(bh+4)))
	bi = dm
ad:
	if bi != 0 {
		a3 = ar
		goto x
	}
	H = -1
y:
	bj = 12
	as = 0
	bk = 2147483647
	dn = m.G0
	p = dn - 16
	m.G0 = p
	base.MemoryFill(m, b+bj, as, int32(132))
	bl = *(*int32)(unsafe.Add(a, uint32(l0+bj)))
	if bl&1879048192 != 0 {
		goto ae
	}
	bm = Fn2362(m, bl<<3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b+112))) = bm
	if bm != 0 {
		goto af
	}
ae:
	do = Fn4137(m)
	a = m.M
m:
	bs = b + 112
	ds = *(*int32)(unsafe.Add(a, uint32(bs)))
	Fn2365(m, ds)
	a = m.M
	X = 0
	*(*int32)(unsafe.Add(a, uint32(bs))) = X
	bt = b + 32
	dt = *(*int32)(unsafe.Add(a, uint32(bt)))
	if dt == X {
		aw = X
		goto C
	}
	Fn515(m, bt)
	a = m.M
	aw = X
C:
	m.G0 = p + 16
	if aw == 0 {
		da = a6
		goto ag
	}
	ax = 0
	bu = 0
	Y = *(*int32)(unsafe.Add(a, _consts[6]))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[7])))
	if Z == bu {
		goto ah
	}
	du = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[7]))) = du
	dv = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[8]))) = dv + -1
	Fn2197(m, Z)
	a = m.M
	q = Z
ai:
	*(*int32)(unsafe.Add(a, uint32(q+12))) = 0
	bw = *(*int32)(unsafe.Add(a, _consts[6]))
	bx = *(*int32)(unsafe.Add(a, uint32(bw+3836)))
	by = bx + 4
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	ay = q + -8
	*(*int32)(unsafe.Add(a, uint32(bz))) = ay
	bA = q + -4
	dw = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bz | dw&3
	*(*int32)(unsafe.Add(a, uint32(q+16))) = ax
	*(*int32)(unsafe.Add(a, uint32(q+8))) = ax
	bB = bw + 3824
	dx = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = dx + 1
	*(*int32)(unsafe.Add(a, uint32(ay))) = bx
	*(*int32)(unsafe.Add(a, uint32(by))) = ay
	d = q
aj:
	if d == 0 {
		R = ax
		goto i
	}
	bC = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if H < 0 {
		aT = bC
		goto n
	}
	bD = l0 + 12
	bE = c + 4
	I = bC
	az = 0
D:
	bF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bF
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = -1
	bG = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if bG == bF {
		bH = I
		goto ak
	}
	Fn2365(m, bG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	dy = *(*int32)(unsafe.Add(a, uint32(b)+20))
	bH = dy
ak:
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bH
	aA = Fn7670(m, b+12, l0+44)
	a = m.M
	bI = 0
	dz = *(*int32)(unsafe.Add(a, _consts[0]))
	bJ = *(*int32)(unsafe.Add(a, uint32(dz+88)))
	if bJ == bI {
		bK = bI
		goto al
	}
	dA = *(*int32)(unsafe.Add(a, uint32(bJ+4)))
	bK = dA
al:
	if bK != 0 {
		goto a
	}
	if 0 < aA {
		goto am
	}
	if aA == 0 {
		aT = I
		goto n
	}
	switch aA + 10 {
	case 0:
		goto a
	case 1:
		goto an
	default:
	case 7:
		goto ao
	}
	dD = *(*int32)(unsafe.Add(a, _consts[17]))
	Fn4116(m, dD, 16920629)
	a = m.M
a:
	aZ = 0
	cV = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cV {
		R = aZ
		goto i
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cW
	if cW != 0 {
		R = aZ
		goto i
	}
	Fn2144(m, d)
	a = m.M
	R = aZ
i:
	cX = b + 32
	eS = *(*int32)(unsafe.Add(a, uint32(cX)))
	if eS == 0 {
		goto ap
	}
	Fn515(m, cX)
	a = m.M
ap:
	am = *(*int32)(unsafe.Add(a, uint32(b+28)))
	if am == 0 {
		goto o
	}
	cY = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < cY {
		goto o
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = cZ
	if cZ != 0 {
		goto o
	}
	Fn2144(m, am)
	a = m.M
o:
	c0 = b + 116
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	if c1 == 0 {
		goto aq
	}
	Fn2365(m, c1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c0))) = 0
aq:
	*(*int64)(unsafe.Add(a, uint32(b+120))) = 0
	c2 = b + 112
	eT = *(*int32)(unsafe.Add(a, uint32(c2)))
	Fn2365(m, eT)
	a = m.M
	a0 = 0
	*(*int32)(unsafe.Add(a, uint32(c2))) = a0
	c3 = b + 132
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = a0
	if c4 == a0 {
		goto ar
	}
	a1 = c4
as:
	c5 = *(*int32)(unsafe.Add(a, uint32(a1+20)))
	Fn2365(m, a1)
	a = m.M
	if c5 != 0 {
		a1 = c5
		goto as
	}
ar:
	c6 = b + 136
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	c8 = 0
	*(*int32)(unsafe.Add(a, uint32(c6))) = c8
	if c7 == c8 {
		goto at
	}
	a2 = c7
au:
	c9 = *(*int32)(unsafe.Add(a, uint32(a2+20)))
	Fn2365(m, a2)
	a = m.M
	if c9 != 0 {
		a2 = c9
		goto au
	}
at:
	da = R
ag:
	a3 = da
x:
	m.G0 = b + 144
	return a3
Y:
	if l1 == 0 {
		an = l2
		goto w
	}
	if 2 <= uint32(l2+-1) {
		an = l2
		goto w
	}
	ao = l1
	a5 = l2
	goto Z
ab:
	de = *(*int32)(unsafe.Add(a, uint32(k+4)))
	df = int32(*(*uint8)(unsafe.Add(a, uint32(de+87))))
	if df&1 == 0 {
		dg = *(*int32)(unsafe.Add(a, _consts[23]))
		Fn4116(m, dg, 16951298)
		a = m.M
		goto z
	}
	S = *(*int32)(unsafe.Add(a, uint32(k+8)))
	if !(15 < uint32(S)) {
		dh = *(*int32)(unsafe.Add(a, uint32(k+12)))
		U = dh * (1 - S&3)
		goto A
	}
	a7 = 3
	a8 = int32(uint32(S) >> (uint(a7) % 32))
	a9 = S & a7
	ba = a8<<2 + k
	di = *(*int32)(unsafe.Add(a, uint32(ba+8)))
	ap = di
	aq = ba + 4
	bb = a8 + -1
av:
	if 3 < uint32(ap) {
		goto p
	}
	dj = *(*int32)(unsafe.Add(a, uint32(aq)))
	T = dj | ap<<30
	bc = bb + -1
	if 0 < bc {
		ap = T
		aq = aq + -4
		bb = bc
		goto av
	}
	if T < 0 {
		goto aw
	}
	U = T * (1 - a9)
	goto A
p:
	dk = *(*int32)(unsafe.Add(a, _consts[12]))
	Fn4116(m, dk, 16803312)
	a = m.M
	goto z
aw:
	if uint32(a9) < 2 {
		goto p
	}
	bd = -2147483648
	if T == bd {
		be = bd
		goto ac
	}
	goto p
af:
	bn = b + 32
	bo = 0
	*(*int32)(unsafe.Add(a, uint32(bn))) = bo
	*(*int64)(unsafe.Add(a, uint32(b+104))) = -1
	V = Fn7645(m, c, p+12, p+8, p+4, bn)
	a = m.M
	if V == bo {
		goto m
	}
	bp = *(*int32)(unsafe.Add(a, uint32(l0+36)))
	bq = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if bq == 0 {
		goto ax
	}
	if bp == 0 {
		dp = *(*int32)(unsafe.Add(a, _consts[23]))
		Fn4116(m, dp, 16800646)
		a = m.M
		goto m
	}
ay:
	*(*int32)(unsafe.Add(a, uint32(b+84))) = bq
	*(*int64)(unsafe.Add(a, uint32(b+92))) = 0
	at = *(*int32)(unsafe.Add(a, uint32(p)+4))
	*(*int32)(unsafe.Add(a, uint32(b+88))) = at
	*(*int32)(unsafe.Add(a, uint32(b+16))) = V
	dr = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	*(*int32)(unsafe.Add(a, uint32(b+100))) = int32(uint32(dr)>>7) & 1
	W = *(*int32)(unsafe.Add(a, uint32(p)+12))
	if bk < W {
		goto az
	}
	au = W
aA:
	*(*int32)(unsafe.Add(a, uint32(b+24))) = V + at*au
	if as < W {
		goto aB
	}
	av = W
aC:
	*(*int32)(unsafe.Add(a, uint32(b+20))) = V + at*av
	br = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < br {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = br + 1
aD:
	*(*int32)(unsafe.Add(a, uint32(b+80))) = au
	*(*int32)(unsafe.Add(a, uint32(b+76))) = av
	*(*int32)(unsafe.Add(a, uint32(b+28))) = c
	aw = c
	goto C
ax:
	if bp < 1 {
		goto ay
	}
	dq = *(*int32)(unsafe.Add(a, _consts[23]))
	Fn4116(m, dq, 16800697)
	a = m.M
	goto m
az:
	au = bk
	goto aA
aB:
	av = as
	goto aC
aE:
	d = bu
	goto aj
ah:
	bv = Fn4220(m, 20187664)
	a = m.M
	if bv == 0 {
		goto aE
	}
	q = bv
	goto ai
n:
	cB = *(*int32)(unsafe.Add(a, uint32(b)+16))
	ew = *(*int32)(unsafe.Add(a, uint32(b)+88))
	i = base.I32_div_s(aT-cB, ew)
	C = *(*int32)(unsafe.Add(a, uint32(b)+80))
	ex = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if ex == 0 {
		goto aF
	}
	if i != 0 {
		goto q
	}
	ey = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if ey != 20154224 {
		goto q
	}
	ez = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if C != ez {
		goto q
	}
	cC = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cC {
		j = c
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cC + 1
	j = c
E:
	if j == 0 {
		goto F
	}
	eN = *(*int32)(unsafe.Add(a, uint32(d+4)))
	eO = *(*int32)(unsafe.Add(a, uint32(eN+84)))
	if eO&33554432 == 0 {
		goto F
	}
	cR = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cR {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = cR + 1
aG:
	eP = *(*int32)(unsafe.Add(a, uint32(d+16)))
	cS = d + 8
	aX = *(*int32)(unsafe.Add(a, uint32(cS)))
	if eP <= aX {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(cS))) = aX + 1
	eQ = *(*int32)(unsafe.Add(a, uint32(d+12)))
	*(*int32)(unsafe.Add(a, uint32(eQ+aX<<2))) = j
	aY = 0
G:
	cT = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cT {
		goto H
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cU
	if cU != 0 {
		goto H
	}
	Fn2144(m, j)
	a = m.M
H:
	if aY <= -1 {
		goto a
	}
	R = d
	goto i
aI:
	aT = O
	goto n
am:
	dE = *(*int32)(unsafe.Add(a, uint32(b)+20))
	aB = *(*int32)(unsafe.Add(a, uint32(b)+16))
	bL = *(*int32)(unsafe.Add(a, uint32(b)+88))
	v = base.I32_div_s(dE-aB, bL)
	g = base.I32_div_s(I-aB, bL)
	dF = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if dF == 0 {
		goto aJ
	}
	if g != 0 {
		goto r
	}
	dG = *(*int32)(unsafe.Add(a, uint32(bE)))
	if dG != 20154224 {
		goto r
	}
	dH = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if v != dH {
		goto r
	}
	bM = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bM {
		h = c
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bM + 1
	h = c
I:
	if h == 0 {
		goto J
	}
	dV = *(*int32)(unsafe.Add(a, uint32(d+4)))
	dW = *(*int32)(unsafe.Add(a, uint32(dV+84)))
	if dW&33554432 == 0 {
		goto J
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < b1 {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = b1 + 1
aK:
	dX = *(*int32)(unsafe.Add(a, uint32(d+16)))
	b2 = d + 8
	aF = *(*int32)(unsafe.Add(a, uint32(b2)))
	if dX <= aF {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(b2))) = aF + 1
	dY = *(*int32)(unsafe.Add(a, uint32(d+12)))
	*(*int32)(unsafe.Add(a, uint32(dY+aF<<2))) = h
	aG = 0
K:
	b3 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < b3 {
		goto L
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = b4
	if b4 != 0 {
		goto L
	}
	Fn2144(m, h)
	a = m.M
L:
	if aG < 0 {
		goto a
	}
	if c == 20198636 {
		goto aM
	}
	aH = 0
	aI = 4
	b5 = -1
aN:
	b6 = b5 + 1
	d0 = *(*int32)(unsafe.Add(a, uint32(bD)))
	if d0 <= b6 {
		goto M
	}
	aJ = 20198636
	d1 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if d1 <= aH {
		e = aJ
		goto b
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	b7 = d2 + aI
	b8 = *(*int32)(unsafe.Add(a, uint32(b7+-4)))
	if b8 == 0 {
		e = aJ
		goto b
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(b7)))
	if b9 == 0 {
		e = aJ
		goto b
	}
	aK = *(*int32)(unsafe.Add(a, uint32(b)+16))
	ca = *(*int32)(unsafe.Add(a, uint32(b)+88))
	s = base.I32_div_s(b9-aK, ca)
	f = base.I32_div_s(b8-aK, ca)
	if s < f {
		goto aO
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if d3 == 0 {
		goto aP
	}
	if f != 0 {
		goto s
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(bE)))
	if d4 != 20154224 {
		goto s
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if s != d5 {
		goto s
	}
	cb = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cb {
		e = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cb + 1
	e = c
b:
	if e == 0 {
		goto N
	}
	ej = *(*int32)(unsafe.Add(a, uint32(d+4)))
	ek = *(*int32)(unsafe.Add(a, uint32(ej+84)))
	if ek&33554432 == 0 {
		goto N
	}
	cq = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cq {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = cq + 1
aQ:
	el = *(*int32)(unsafe.Add(a, uint32(d+16)))
	cr = d + 8
	aO = *(*int32)(unsafe.Add(a, uint32(cr)))
	if el <= aO {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(cr))) = aO + 1
	em = *(*int32)(unsafe.Add(a, uint32(d+12)))
	*(*int32)(unsafe.Add(a, uint32(em+aO<<2))) = e
	aP = 0
O:
	cs = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cs {
		goto P
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ct
	if ct != 0 {
		goto P
	}
	Fn2144(m, e)
	a = m.M
P:
	if 0 <= aP {
		aH = aH + 2
		aI = aI + 8
		b5 = b6
		goto aN
	}
	goto a
an:
	dC = Fn4137(m)
	a = m.M
	goto a
ao:
	dB = *(*int32)(unsafe.Add(a, _consts[44]))
	Fn4116(m, dB, 16954829)
	a = m.M
	goto a
Q:
	if aE == 0 {
		goto a
	}
	h = aE
	goto I
aJ:
	ab = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if g != 0 {
		goto R
	}
	if v < ab {
		goto R
	}
	dO = Fn3182(m, c)
	a = m.M
	y = dO
c:
	aE = y
	goto Q
r:
	aa = aB + g
	l = v - g
	if -1 < l {
		goto aS
	}
	dI = 0
	dJ = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4116(m, dJ, 16907759)
	a = m.M
	w = dI
d:
	aE = w
	goto Q
aS:
	if aa == 0 {
		goto aT
	}
	if l == 1 {
		dK = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
		w = dK*24 + 20268852
		goto d
	}
aT:
	if l == 0 {
		w = 20268832
		goto d
	}
	if !(uint32(l) < 2147483631) {
		dL = 0
		dM = *(*int32)(unsafe.Add(a, _consts[12]))
		Fn4116(m, dM, 16928966)
		a = m.M
		w = dL
		goto d
	}
	r = Fn2372(m, l+17)
	a = m.M
	if r == 0 {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(r+4))) = 20154224
	bN = *(*int32)(unsafe.Add(a, _consts[13]))
	if 1073741823 < bN {
		goto aV
	}
	*(*int32)(unsafe.Add(a, _consts[13])) = bN + 1
aV:
	Fn2197(m, r)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(r+8))) = l
	dN = 0
	*(*uint8)(unsafe.Add(a, uint32(r+l+16))) = uint8(dN)
	J = r
aW:
	if aa == 0 {
		aC = J
		goto t
	}
	if l == 0 {
		aC = J
		goto t
	}
	base.MemoryCopy(m, J+16, aa, l)
	w = J
	goto d
t:
	w = aC
	goto d
aU:
	bO = Fn4137(m)
	a = m.M
	if bO != 0 {
		J = bO
		goto aW
	}
	aC = 0
	goto t
R:
	if g < 0 {
		goto aX
	}
	if v < ab {
		goto aY
	}
	aD = ab
aZ:
	if -1 < aD {
		goto a0
	}
aX:
	dP = 0
	dQ = *(*int32)(unsafe.Add(a, _consts[45]))
	Fn4116(m, dQ, 16929449)
	a = m.M
	y = dP
	goto c
a0:
	bP = 20275416
	if v < g {
		ad = bP
		goto j
	}
	if ab <= g {
		ad = bP
		goto j
	}
	K = aD - g
	ac = *(*int32)(unsafe.Add(a, uint32(c+16)))
	if ac&64 == 0 {
		goto a1
	}
	if ac&32 == 0 {
		goto a2
	}
	bQ = c + 20
a3:
	bR = bQ + g
	if K != 1 {
		goto a4
	}
	bS = int32(*(*int8)(unsafe.Add(a, uint32(bR))))
	bT = bS & 255
	if bS < 0 {
		goto a5
	}
	bU = bT*24 + 20302276
a6:
	y = bU
	goto c
aY:
	aD = v
	goto aZ
j:
	y = ad
	goto c
a1:
	bY = c + 28
	bZ = int32(uint32(ac)>>2) & 7
	if ac&32 != 0 {
		b0 = bY
		goto a7
	}
	dT = *(*int32)(unsafe.Add(a, uint32(bY)))
	b0 = dT
a7:
	dU = Fn3056(m, bZ, b0+bZ*g, K)
	a = m.M
	ad = dU
	goto j
a2:
	dR = *(*int32)(unsafe.Add(a, uint32(c+28)))
	bQ = dR
	goto a3
a4:
	x = Fn3042(m, K, 127)
	a = m.M
	if x != 0 {
		goto a8
	}
	y = 0
	goto c
a5:
	bU = bT<<5 + 20301252
	goto a6
a8:
	bV = *(*int32)(unsafe.Add(a, uint32(x+16)))
	if bV&32 == 0 {
		goto a9
	}
	if bV&64 != 0 {
		goto ba
	}
	bW = 28
bb:
	bX = x + bW
bc:
	if K == 0 {
		ad = x
		goto j
	}
	base.MemoryCopy(m, bX, bR, K)
	y = x
	goto c
a9:
	dS = *(*int32)(unsafe.Add(a, uint32(x+28)))
	bX = dS
	goto bc
ba:
	bW = 20
	goto bb
J:
	Fn4147(m, 16960581, 569)
	a = m.M
	aG = -1
	goto K
aL:
	dZ = Fn1566(m, d, h)
	a = m.M
	aG = dZ
	goto K
M:
	ev = *(*int32)(unsafe.Add(a, uint32(b)+20))
	O = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = base.B2i32(O == ev)
	aS = az + 1
	if H == 0 {
		I = O
		az = aS
		goto D
	}
	if aS < H {
		I = O
		az = aS
		goto D
	}
	goto aI
aM:
	cu = -1
bd:
	cv = cu + 1
	ep = *(*int32)(unsafe.Add(a, uint32(bD)))
	if ep <= cv {
		goto M
	}
	cw = 20198636
	eq = *(*int32)(unsafe.Add(a, uint32(d+4)))
	er = *(*int32)(unsafe.Add(a, uint32(eq+84)))
	if er&33554432 == 0 {
		goto be
	}
	cx = *(*int32)(unsafe.Add(a, _consts[15]))
	if 1073741823 < cx {
		goto bf
	}
	*(*int32)(unsafe.Add(a, _consts[15])) = cx + 1
bf:
	es = *(*int32)(unsafe.Add(a, uint32(d+16)))
	cy = d + 8
	aQ = *(*int32)(unsafe.Add(a, uint32(cy)))
	if es <= aQ {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(cy))) = aQ + 1
	et = *(*int32)(unsafe.Add(a, uint32(d+12)))
	*(*int32)(unsafe.Add(a, uint32(et+aQ<<2))) = cw
	aR = 0
S:
	cz = *(*int32)(unsafe.Add(a, _consts[15]))
	if 1073741823 < cz {
		goto T
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, _consts[15])) = cA
	if cA != 0 {
		goto T
	}
	Fn2144(m, 20198636)
	a = m.M
T:
	if 0 <= aR {
		cu = cv
		goto bd
	}
	goto a
aO:
	eo = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4116(m, eo, 17015211)
	a = m.M
	goto a
U:
	if aN == 0 {
		goto a
	}
	e = aN
	goto b
s:
	ah = aK + f
	n = s - f
	if -1 < n {
		goto bh
	}
	ed = 0
	ee = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4116(m, ee, 16907759)
	a = m.M
	B = ed
e:
	aN = B
	goto U
aP:
	ae = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if f != 0 {
		goto V
	}
	if s < ae {
		goto V
	}
	d6 = Fn3182(m, c)
	a = m.M
	A = d6
f:
	aN = A
	goto U
V:
	if f < 0 {
		goto bi
	}
	if s < ae {
		goto bj
	}
	aL = ae
bk:
	if -1 < aL {
		goto bl
	}
bi:
	d7 = 0
	d8 = *(*int32)(unsafe.Add(a, _consts[45]))
	Fn4116(m, d8, 16929449)
	a = m.M
	A = d7
	goto f
bl:
	cc = 20275416
	if s < f {
		ag = cc
		goto k
	}
	if ae <= f {
		ag = cc
		goto k
	}
	L = aL - f
	af = *(*int32)(unsafe.Add(a, uint32(c+16)))
	if af&64 == 0 {
		goto bm
	}
	if af&32 == 0 {
		goto bn
	}
	cd = c + 20
bo:
	ce = cd + f
	if L != 1 {
		goto bp
	}
	cf = int32(*(*int8)(unsafe.Add(a, uint32(ce))))
	cg = cf & 255
	if cf < 0 {
		goto bq
	}
	ch = cg*24 + 20302276
br:
	A = ch
	goto f
bj:
	aL = s
	goto bk
k:
	A = ag
	goto f
bm:
	cl = c + 28
	cm = int32(uint32(af)>>2) & 7
	if af&32 != 0 {
		cn = cl
		goto bs
	}
	eb = *(*int32)(unsafe.Add(a, uint32(cl)))
	cn = eb
bs:
	ec = Fn3056(m, cm, cn+cm*f, L)
	a = m.M
	ag = ec
	goto k
bn:
	d9 = *(*int32)(unsafe.Add(a, uint32(c+28)))
	cd = d9
	goto bo
bp:
	z = Fn3042(m, L, 127)
	a = m.M
	if z != 0 {
		goto bt
	}
	A = 0
	goto f
bq:
	ch = cg<<5 + 20301252
	goto br
bt:
	ci = *(*int32)(unsafe.Add(a, uint32(z+16)))
	if ci&32 == 0 {
		goto bu
	}
	if ci&64 != 0 {
		goto bv
	}
	cj = 28
bw:
	ck = z + cj
bx:
	if L == 0 {
		ag = z
		goto k
	}
	base.MemoryCopy(m, ck, ce, L)
	A = z
	goto f
bu:
	ea = *(*int32)(unsafe.Add(a, uint32(z+28)))
	ck = ea
	goto bx
bv:
	cj = 20
	goto bw
bh:
	if ah == 0 {
		goto by
	}
	if n == 1 {
		ef = int32(*(*uint8)(unsafe.Add(a, uint32(ah))))
		B = ef*24 + 20268852
		goto e
	}
by:
	if n == 0 {
		B = 20268832
		goto e
	}
	if !(uint32(n) < 2147483631) {
		eg = 0
		eh = *(*int32)(unsafe.Add(a, _consts[12]))
		Fn4116(m, eh, 16928966)
		a = m.M
		B = eg
		goto e
	}
	t = Fn2372(m, n+17)
	a = m.M
	if t == 0 {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(t+4))) = 20154224
	co = *(*int32)(unsafe.Add(a, _consts[13]))
	if 1073741823 < co {
		goto bA
	}
	*(*int32)(unsafe.Add(a, _consts[13])) = co + 1
bA:
	Fn2197(m, t)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(t+8))) = n
	ei = 0
	*(*uint8)(unsafe.Add(a, uint32(t+n+16))) = uint8(ei)
	N = t
bB:
	if ah == 0 {
		aM = N
		goto u
	}
	if n == 0 {
		aM = N
		goto u
	}
	base.MemoryCopy(m, N+16, ah, n)
	B = N
	goto e
u:
	B = aM
	goto e
bz:
	cp = Fn4137(m)
	a = m.M
	if cp != 0 {
		N = cp
		goto bB
	}
	aM = 0
	goto u
N:
	Fn4147(m, 16960581, 569)
	a = m.M
	aP = -1
	goto O
aR:
	en = Fn1566(m, d, e)
	a = m.M
	aP = en
	goto O
be:
	Fn4147(m, 16960581, 569)
	a = m.M
	aR = -1
	goto S
bg:
	eu = Fn1566(m, d, cw)
	a = m.M
	aR = eu
	goto S
W:
	if aW == 0 {
		goto a
	}
	j = aW
	goto E
aF:
	aj = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if i != 0 {
		goto X
	}
	if C < aj {
		goto X
	}
	eG = Fn3182(m, c)
	a = m.M
	F = eG
g:
	aW = F
	goto W
q:
	ai = cB + i
	o = C - i
	if -1 < o {
		goto bC
	}
	eA = 0
	eB = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4116(m, eB, 16907759)
	a = m.M
	D = eA
h:
	aW = D
	goto W
bC:
	if ai == 0 {
		goto bD
	}
	if o == 1 {
		eC = int32(*(*uint8)(unsafe.Add(a, uint32(ai))))
		D = eC*24 + 20268852
		goto h
	}
bD:
	if o == 0 {
		D = 20268832
		goto h
	}
	if !(uint32(o) < 2147483631) {
		eD = 0
		eE = *(*int32)(unsafe.Add(a, _consts[12]))
		Fn4116(m, eE, 16928966)
		a = m.M
		D = eD
		goto h
	}
	u = Fn2372(m, o+17)
	a = m.M
	if u == 0 {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(u+4))) = 20154224
	cD = *(*int32)(unsafe.Add(a, _consts[13]))
	if 1073741823 < cD {
		goto bF
	}
	*(*int32)(unsafe.Add(a, _consts[13])) = cD + 1
bF:
	Fn2197(m, u)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(u+8))) = o
	eF = 0
	*(*uint8)(unsafe.Add(a, uint32(u+o+16))) = uint8(eF)
	P = u
bG:
	if ai == 0 {
		aU = P
		goto v
	}
	if o == 0 {
		aU = P
		goto v
	}
	base.MemoryCopy(m, P+16, ai, o)
	D = P
	goto h
v:
	D = aU
	goto h
bE:
	cE = Fn4137(m)
	a = m.M
	if cE != 0 {
		P = cE
		goto bG
	}
	aU = 0
	goto v
X:
	if i < 0 {
		goto bH
	}
	if C < aj {
		goto bI
	}
	aV = aj
bJ:
	if -1 < aV {
		goto bK
	}
bH:
	eH = 0
	eI = *(*int32)(unsafe.Add(a, _consts[45]))
	Fn4116(m, eI, 16929449)
	a = m.M
	F = eH
	goto g
bK:
	cF = 20275416
	if C < i {
		al = cF
		goto l
	}
	if aj <= i {
		al = cF
		goto l
	}
	Q = aV - i
	ak = *(*int32)(unsafe.Add(a, uint32(c+16)))
	if ak&64 == 0 {
		goto bL
	}
	if ak&32 == 0 {
		goto bM
	}
	cG = c + 20
bN:
	cH = cG + i
	if Q != 1 {
		goto bO
	}
	cI = int32(*(*int8)(unsafe.Add(a, uint32(cH))))
	cJ = cI & 255
	if cI < 0 {
		goto bP
	}
	cK = cJ*24 + 20302276
bQ:
	F = cK
	goto g
bI:
	aV = C
	goto bJ
l:
	F = al
	goto g
bL:
	cO = c + 28
	cP = int32(uint32(ak)>>2) & 7
	if ak&32 != 0 {
		cQ = cO
		goto bR
	}
	eL = *(*int32)(unsafe.Add(a, uint32(cO)))
	cQ = eL
bR:
	eM = Fn3056(m, cP, cQ+cP*i, Q)
	a = m.M
	al = eM
	goto l
bM:
	eJ = *(*int32)(unsafe.Add(a, uint32(c+28)))
	cG = eJ
	goto bN
bO:
	E = Fn3042(m, Q, 127)
	a = m.M
	if E != 0 {
		goto bS
	}
	F = 0
	goto g
bP:
	cK = cJ<<5 + 20301252
	goto bQ
bS:
	cL = *(*int32)(unsafe.Add(a, uint32(E+16)))
	if cL&32 == 0 {
		goto bT
	}
	if cL&64 != 0 {
		goto bU
	}
	cM = 28
bV:
	cN = E + cM
bW:
	if Q == 0 {
		al = E
		goto l
	}
	base.MemoryCopy(m, cN, cH, Q)
	F = E
	goto g
bT:
	eK = *(*int32)(unsafe.Add(a, uint32(E+28)))
	cN = eK
	goto bW
bU:
	cM = 20
	goto bV
F:
	Fn4147(m, 16960581, 569)
	a = m.M
	aY = -1
	goto G
aH:
	eR = Fn1566(m, d, j)
	a = m.M
	aY = eR
	goto G
}
func Fn8524(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.M
	var as, G, e, f, l, n, x, at, aK, aL, aM, v, h, i, d, j int32
	var o, k, a, R, c, p, r, g, au, aN, av, aO, aw, aP, ax, aQ int32
	var s, ay, y, az, A, aR, aS, aA, S, aB, T, E, F, t, aC, B int32
	var aT, aU, aV, aD, aE, aW, aX, aY, aF, aG, aZ, a0, U, a1, V, W int32
	var aH, P, X, q, Y, u, Z, aI, aa, Q, C, ab, w, aJ, z, a2 int32
	var a3, a4, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am, an, H, I int32
	var J, K, ao, ap, aq, ar, L, N, D, O, a5 int32
	as = 0
	G = l0 + 72
	e = l1
	f = 1
	l = as
	n = as
a:
	x = e + 2
	at = int32(*(*uint8)(unsafe.Add(b, uint32(x))))
	switch at + -216 {
	case 0, 1, 2, 3:
		goto t
	case 4, 5, 6, 7:
		e = x
		goto a
	case 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38:
		goto i
	case 39:
		goto y
	default:
	}
	if at != 0 {
		goto i
	}
	aL = int32(*(*uint8)(unsafe.Add(b, uint32(e+3))))
	aM = int32(*(*uint8)(unsafe.Add(b, uint32(G+aL))))
	switch aM + -3 {
	case 0:
		L = x
		N = f
		D = l
		O = n
	default:
		e = x
		goto a
	case 2:
		goto z
	case 3:
		goto A
	case 4:
		goto t
	case 6, 7:
		goto B
	case 8, 14:
		goto C
	case 9:
		goto D
	case 10:
		goto E
	case 18:
		goto F
	case 19, 21, 26:
		goto i
	}
j:
	if l2 <= D {
		e = L
		f = N
		l = D
		n = O
		goto a
	}
	a5 = 0
	*(*uint8)(unsafe.Add(b, uint32(l3+D<<4+12))) = uint8(a5)
	e = L
	f = N
	l = D
	n = O
	goto a
k:
	e = ao + 3
	f = ap
	l = aq
	n = ar
	goto a
f:
	e = H + 4
	f = I
	l = J
	n = K
	goto a
b:
	i = e
	j = x
	k = f
	R = l
	p = n
	g = v
	h = i
	d = j
	o = k
	a = R
	c = p
	r = g
c:
	switch r {
	case 0:
		goto G
	case 1:
		goto H
	case 2:
		goto I
	case 3:
		goto J
	case 4:
		goto K
	case 5:
		goto L
	case 6:
		goto M
	case 7:
		goto N
	case 8:
		goto O
	default:
	}
	if o == 2 {
		goto d
	}
u:
	return a
P:
	v = 7
	goto b
Q:
	v = 6
	goto b
E:
	v = 5
	goto b
D:
	v = 4
	goto b
C:
	v = 9
	goto b
B:
	v = 8
	goto b
F:
	switch f + -1 {
	case 0:
		goto Q
	case 1:
		goto P
	default:
		e = x
		goto a
	}
v:
	v = 3
	goto b
i:
	if f != 0 {
		e = x
		goto a
	}
	goto v
t:
	if f != 0 {
		H = e
		I = f
		J = l
		K = n
		goto f
	}
	v = 2
	goto b
y:
	aK = int32(*(*uint8)(unsafe.Add(b, uint32(e+3))))
	if 253 < uint32(aK) {
		e = x
		goto a
	}
	if f != 0 {
		e = x
		goto a
	}
	goto v
A:
	if f != 0 {
		ao = e
		ap = f
		aq = l
		ar = n
		goto k
	}
	v = 1
	goto b
z:
	v = 0
	goto b
l:
	i = ak
	j = al
	k = am
	p = an
	g = 0
	h = i
	d = j
	o = k
	c = p
	r = g
	goto c
m:
	i = ag
	j = ah
	k = ai
	p = aj
	g = 4
	h = i
	d = j
	o = k
	c = p
	r = g
	goto c
n:
	i = ac
	j = ad
	k = ae
	p = af
	g = 5
	h = i
	d = j
	o = k
	c = p
	r = g
	goto c
o:
	Z = X
	aa = d
	C = Y
	u = Z
	aI = aa
	Q = C
p:
	switch Q {
	case 0:
		goto R
	case 1:
		goto S
	default:
	}
	if l2 <= a {
		goto T
	}
	a4 = 0
	*(*uint8)(unsafe.Add(b, uint32(l3+a<<4+12))) = uint8(a4)
T:
	C = 0
	Q = C
	goto p
d:
	X = d
	q = c
	Y = 1
	goto o
U:
	i = s
	j = y
	k = A
	g = 8
	h = i
	d = j
	o = k
	r = g
	goto c
g:
	i = d
	j = t
	k = P
	g = 3
	h = i
	d = j
	o = k
	r = g
	goto c
w:
	i = d
	j = t
	k = aH
	g = 2
	h = i
	d = j
	o = k
	r = g
	goto c
V:
	i = d
	j = t
	k = B
	g = 1
	h = i
	d = j
	o = k
	r = g
	goto c
W:
	X = h
	q = c
	Y = 2
	goto o
q:
	R = V
	p = W
	g = 6
	a = R
	c = p
	r = g
	goto c
O:
	switch o + -1 {
	case 0:
		V = a
		W = c
		goto q
	case 1:
		goto W
	default:
		e = d
		f = o
		l = a
		n = c
		goto a
	}
N:
	if l2 <= a {
		goto d
	}
	aD = l3 + a<<4
	aE = aD + 12
	aW = int32(*(*uint8)(unsafe.Add(b, uint32(aE))))
	if aW == 0 {
		goto d
	}
	aX = *(*int32)(unsafe.Add(b, uint32(aD+4)))
	if d == aX {
		goto r
	}
	aY = int32(*(*uint8)(unsafe.Add(b, uint32(h+3))))
	if aY != 32 {
		goto r
	}
	aF = int32(*(*uint8)(unsafe.Add(b, uint32(h+4))))
	switch aF + -220 {
	case 0, 1, 2, 3:
		U = 8
		goto x
	case 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34:
		goto d
	case 35:
		goto X
	default:
	}
	if aF != 0 {
		goto d
	}
	aG = int32(*(*uint8)(unsafe.Add(b, uint32(h+5))))
	if aG == 32 {
		goto r
	}
	aZ = int32(*(*uint8)(unsafe.Add(b, uint32(G+aG))))
	U = aZ
x:
	if U != c {
		goto d
	}
r:
	a1 = 0
	*(*uint8)(unsafe.Add(b, uint32(aE))) = uint8(a1)
	goto d
Y:
	e = y
	f = 0
	l = a
	n = c
	goto a
M:
	F = 0
	t = d + 2
	aC = int32(*(*uint8)(unsafe.Add(b, uint32(t))))
	switch aC + -216 {
	case 0, 1, 2, 3:
		aH = F
		goto w
	case 4, 5, 6, 7:
		e = t
		f = F
		l = a
		n = c
		goto a
	case 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38:
		P = F
		goto g
	case 39:
		goto Z
	default:
	}
	if aC != 0 {
		P = F
		goto g
	}
	B = 0
	aT = int32(*(*uint8)(unsafe.Add(b, uint32(d+3))))
	aU = int32(*(*uint8)(unsafe.Add(b, uint32(G+aT))))
	switch aU + -3 {
	case 0:
		L = t
		N = B
		D = a
		O = c
		goto j
	default:
		e = t
		f = B
		l = a
		n = c
		goto a
	case 2:
		ak = d
		al = t
		am = B
		an = c
		goto l
	case 3:
		goto V
	case 4:
		aH = B
		goto w
	case 8, 14:
		goto u
	case 9:
		ag = d
		ah = t
		ai = B
		aj = c
		goto m
	case 10:
		ac = d
		ad = t
		ae = B
		af = c
		goto n
	case 19, 21, 26:
		P = B
		goto g
	}
aa:
	if l2 <= a {
		goto ab
	}
	*(*int32)(unsafe.Add(b, uint32(l3+a<<4+8))) = d
ab:
	V = a + 1
	W = 13
	goto q
e:
	X = h
	q = E
	Y = 0
	goto o
L:
	if o == 2 {
		goto ac
	}
	aB = 13
	if l2 <= a {
		E = aB
		goto e
	}
	T = 4
	*(*int32)(unsafe.Add(b, uint32(l3+a<<(uint(T)%32)+T))) = h + T
	E = aB
	goto e
K:
	if o == 2 {
		goto ad
	}
	aA = 12
	if l2 <= a {
		E = aA
		goto e
	}
	S = 4
	*(*int32)(unsafe.Add(b, uint32(l3+a<<(uint(S)%32)+S))) = h + S
	E = aA
	goto e
s:
	ay = 1
	y = s + 2
	az = int32(*(*uint8)(unsafe.Add(b, uint32(y))))
	if uint32(az+-216) < 4 {
		H = s
		I = ay
		J = a
		K = c
		goto f
	}
	if az != 0 {
		e = y
		f = ay
		l = a
		n = c
		goto a
	}
	A = 1
	aR = int32(*(*uint8)(unsafe.Add(b, uint32(s+3))))
	aS = int32(*(*uint8)(unsafe.Add(b, uint32(G+aR))))
	switch aS + -3 {
	case 0:
		L = y
		N = A
		D = a
		O = c
		goto j
	default:
		e = y
		f = A
		l = a
		n = c
		goto a
	case 2:
		ak = s
		al = y
		am = A
		an = c
		goto l
	case 3:
		ao = s
		ap = A
		aq = a
		ar = c
		goto k
	case 4:
		H = s
		I = A
		J = a
		K = c
		goto f
	case 6, 7:
		goto U
	case 8, 14:
		goto u
	case 9:
		ag = s
		ah = y
		ai = A
		aj = c
		goto m
	case 10:
		ac = s
		ad = y
		ae = A
		af = c
		goto n
	case 18:
		goto Y
	}
h:
	s = d
	goto s
J:
	if l2 <= a {
		goto h
	}
	ax = l3 + a<<4
	*(*int32)(unsafe.Add(b, uint32(ax))) = d
	aQ = 1
	*(*uint8)(unsafe.Add(b, uint32(ax+12))) = uint8(aQ)
	goto h
I:
	if l2 <= a {
		goto ae
	}
	aw = l3 + a<<4
	*(*int32)(unsafe.Add(b, uint32(aw))) = d
	aP = 1
	*(*uint8)(unsafe.Add(b, uint32(aw+12))) = uint8(aP)
ae:
	s = h + 4
	goto s
H:
	if l2 <= a {
		goto af
	}
	av = l3 + a<<4
	*(*int32)(unsafe.Add(b, uint32(av))) = d
	aO = 1
	*(*uint8)(unsafe.Add(b, uint32(av+12))) = uint8(aO)
af:
	s = h + 3
	goto s
G:
	if o != 0 {
		e = d
		f = o
		l = a
		n = c
		goto a
	}
	if l2 <= a {
		goto h
	}
	au = l3 + a<<4
	*(*int32)(unsafe.Add(b, uint32(au))) = d
	aN = 1
	*(*uint8)(unsafe.Add(b, uint32(au+12))) = uint8(aN)
	goto h
ad:
	if c != 12 {
		E = c
		goto e
	}
	if l2 <= a {
		goto ag
	}
	*(*int32)(unsafe.Add(b, uint32(l3+a<<4+8))) = d
ag:
	V = a + 1
	W = 12
	goto q
ac:
	if c == 13 {
		goto aa
	}
	E = c
	goto e
Z:
	aV = int32(*(*uint8)(unsafe.Add(b, uint32(d+3))))
	if 253 < uint32(aV) {
		e = t
		f = F
		l = a
		n = c
		goto a
	}
	P = F
	goto g
X:
	a0 = int32(*(*uint8)(unsafe.Add(b, uint32(h+5))))
	if uint32(a0) < 254 {
		goto d
	}
	U = 0
	goto x
ah:
	aa = w
	C = 2
	aI = aa
	Q = C
	goto p
ai:
	i = u
	j = w
	k = z
	p = q
	g = 7
	h = i
	d = j
	o = k
	c = p
	r = g
	goto c
aj:
	i = u
	j = w
	k = z
	p = q
	g = 9
	h = i
	d = j
	o = k
	c = p
	r = g
	goto c
S:
	ab = 2
	w = u + ab
	aJ = int32(*(*uint8)(unsafe.Add(b, uint32(w))))
	if uint32(aJ+-216) < 4 {
		H = u
		I = ab
		J = a
		K = q
		goto f
	}
	if aJ != 0 {
		e = w
		f = ab
		l = a
		n = q
		goto a
	}
	z = 2
	a2 = int32(*(*uint8)(unsafe.Add(b, uint32(u+3))))
	a3 = int32(*(*uint8)(unsafe.Add(b, uint32(G+a2))))
	switch a3 + -3 {
	case 0:
		L = w
		N = z
		D = a
		O = q
		goto j
	default:
		e = w
		f = z
		l = a
		n = q
		goto a
	case 2:
		ak = u
		al = w
		am = z
		an = q
		goto l
	case 3:
		ao = u
		ap = z
		aq = a
		ar = q
		goto k
	case 4:
		H = u
		I = z
		J = a
		K = q
		goto f
	case 6, 7:
		goto ah
	case 8, 14:
		goto aj
	case 9:
		ag = u
		ah = w
		ai = z
		aj = q
		goto m
	case 10:
		ac = u
		ad = w
		ae = z
		af = q
		goto n
	case 18:
		goto ai
	}
R:
	Z = aI
	C = 1
	u = Z
	Q = C
	goto p
}
func Fn8697(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var aV, b, Q, q, aW, K, h, L, N, aX, aY, R, aZ, S, T, a0 int32
	var a1, a2, s, a3, U, f, V, d, e, a4, W, t, u, a5, X, Y int32
	var Z, a6, aa, a7, ab, a8, ac, a9, ad, ba, ae, bb, af, ag, v, ah int32
	var ai, aj, ak, al, O, k, w, bc, am, x, bd, i, an, l, be, ao int32
	var ap, bf, aq, bg, y, bh, j, ar, z, A, bi, bj, bk, bl, g, as int32
	var at, au, n, av, aw, ax, B, ay, bm, bn, az, C, aA, r, P, bo int32
	var aB, aC, D, aD, aE, E, aF, aG, aH, bp, bq, aI, F, br, bs, bt int32
	var bu, o, aJ, aK, bv, bw, bx, by, G, aL, bz, aM, c, bA, p, H int32
	var aN, I, aO, aP, aQ, J, aR, bB, bC, aS int32
	var aT, bD, bE, bF, bG, bH, bI, bJ, bK, bL, bM, bN, bO, aU int64
	aV = m.G0
	b = aV - 96
	m.G0 = b
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+12)))
	if Q == 0 {
		goto m
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if q == 0 {
		goto n
	}
	aW = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	K = q * 12
	h = Fn12723(m, K)
	a = m.M
	if h == 0 {
		goto o
	}
	aT = base.I64_extend_i32_u(int32(4631)) << 32
	L = aW
	N = 0
p:
	Fn8795(m, b+48, L)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aT | base.I64_extend_i32_u(b+48)
	Fn8591(m, b+24, 17041292, b+40)
	a = m.M
	aX = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if aX != 0 {
		aY = *(*int32)(unsafe.Add(a, uint32(b)+52))
		Fn12726(m, aY)
		a = m.M
	}
	R = h + N
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = aZ
	bD = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(R))) = bD
	S = N + 12
	if K != S {
		L = L + 36
		N = S
		goto p
	}
	T = b + 48
	Fn8796(m, T, h, q, 19593968, 3)
	a = m.M
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = a0
	bE = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bE
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aT | base.I64_extend_i32_u(b+24)
	Fn8591(m, b+12, 16780446, T)
	a = m.M
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if a1 != 0 {
		a2 = *(*int32)(unsafe.Add(a, uint32(b)+28))
		Fn12726(m, a2)
		a = m.M
	}
	if Q == 1 {
		goto q
	}
	s = Fn12723(m, 12)
	a = m.M
	if s == 0 {
		goto r
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = a3
	bF = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(s))) = bF
	U = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(U)
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 19577732
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = s
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(U)
	*(*int64)(unsafe.Add(a, uint32(l0))) = 1
c:
	J = h
	aR = q
s:
	bB = *(*int32)(unsafe.Add(a, uint32(J)))
	if bB != 0 {
		bC = *(*int32)(unsafe.Add(a, uint32(J+4)))
		Fn12726(m, bC)
		a = m.M
	}
	aS = aR + -1
	if aS != 0 {
		J = J + 12
		aR = aS
		goto s
	}
	Fn12726(m, h)
	a = m.M
d:
	m.G0 = b + 96
	return
h:
	r = Fn3052(m, C)
	a = m.M
	if r != 0 {
		goto t
	}
	aH = -1
u:
	if -1 < aH {
		aU = 0
		goto v
	}
	bp = 0
	bq = *(*int32)(unsafe.Add(a, _consts[0]))
	aI = bq + 88
	F = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = bp
	if F == 0 {
		goto w
	}
	br = *(*int32)(unsafe.Add(a, uint32(F)+4))
	bs = *(*int32)(unsafe.Add(a, _consts[46]))
	if bs == 2 {
		goto x
	}
	bt = 0
	bu = m.G0
	o = bu - 16
	m.G0 = o
	aJ = *(*int32)(unsafe.Add(a, _consts[47]))
	*(*int32)(unsafe.Add(a, _consts[47])) = bt
	aK = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = aK
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = aJ
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = b + 95
	bv = *(*int32)(unsafe.Add(a, _consts[46]))
	if bv != 2 {
		goto y
	}
	Fn4273(m, aK)
	a = m.M
	bw = 0
	*(*int32)(unsafe.Add(a, _consts[47])) = aJ
	bx = int32(*(*uint8)(unsafe.Add(a, _consts[48])))
	if bx == bw {
		goto i
	}
	Fn8563(m)
	a = m.M
i:
	m.G0 = o + 16
x:
	by = *(*int32)(unsafe.Add(a, _consts[49]))
	if br == by {
		goto z
	}
	G = b + 56
	aL = 0
	bz = m.G0
	aM = 48
	c = bz - aM
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = F
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(aL)
	*(*uint8)(unsafe.Add(a, uint32(c)+36)) = uint8(aL)
	bA = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+47)) = uint8(bA)
	Fn11411(m, c+36, c+47)
	a = m.M
	bH = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(G)+24)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(G)+16)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(G)+8)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(G))) = bK
	m.G0 = c + aM
A:
	I = b + 56
	bL = *(*int64)(unsafe.Add(a, uint32(I)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(I)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(I)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(I)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bO
	aU = 1
v:
	*(*int64)(unsafe.Add(a, uint32(l0))) = aU
	aO = 0
	*(*uint8)(unsafe.Add(a, uint32(C))) = uint8(aO)
	if aA != aO {
		Fn12726(m, C)
		a = m.M
	}
	aP = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aP {
		goto c
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aQ
	if aQ != 0 {
		goto c
	}
	Fn2144(m, f)
	a = m.M
	goto c
b:
	as = *(*int32)(unsafe.Add(a, uint32(b)+20))
	at = *(*int32)(unsafe.Add(a, uint32(b)+16))
	au = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if au == -1 {
		C = at
		aA = as
		goto h
	}
	n = Fn12723(m, 16)
	a = m.M
	if n == 0 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = as
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = at
	*(*int32)(unsafe.Add(a, uint32(n))) = au
	av = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(av)
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 19766256
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = n
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(av)
	*(*int64)(unsafe.Add(a, uint32(l0))) = 1
	aw = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aw {
		goto j
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ax
	if ax != 0 {
		goto j
	}
	Fn2144(m, f)
	a = m.M
j:
	B = h
	ay = q
C:
	bm = *(*int32)(unsafe.Add(a, uint32(B)))
	if bm != 0 {
		bn = *(*int32)(unsafe.Add(a, uint32(B+4)))
		Fn12726(m, bn)
		a = m.M
	}
	az = ay + -1
	if az != 0 {
		B = B + 12
		ay = az
		goto C
	}
	Fn12726(m, h)
	a = m.M
	goto d
D:
	g = w + k
	goto b
a:
	x = b + 48
	bd = m.G0
	i = bd - 16
	m.G0 = i
	an = *(*int32)(unsafe.Add(a, uint32(x)))
	l = *(*int32)(unsafe.Add(a, uint32(x)+8))
	if an != l {
		goto E
	}
	be = *(*int32)(unsafe.Add(a, uint32(x)+4))
	ao = 1
	ap = l + ao
	Fn11123(m, i+4, l, be, ap)
	a = m.M
	bf = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if bf == ao {
		goto F
	}
	aq = *(*int32)(unsafe.Add(a, uint32(i)+8))
	bg = 0
	*(*uint8)(unsafe.Add(a, uint32(aq+l))) = uint8(bg)
	z = aq
	A = ap
e:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(b))) = z
	m.G0 = i + 16
	bk = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bl = *(*int32)(unsafe.Add(a, uint32(b)))
	C = bl
	aA = bk
	goto h
f:
	if d == k {
		goto a
	}
	w = 0
G:
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(e+k+w))))
	if bc == 0 {
		goto D
	}
	am = w + 1
	if d-k != am {
		w = am
		goto G
	}
	goto a
k:
	v = af
H:
	ah = 16843008
	ai = e + v
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	ak = *(*int32)(unsafe.Add(a, uint32(ai+4)))
	al = -2139062144
	if (ah-aj|aj)&(ah-ak|ak)&al != al {
		k = v
		goto f
	}
	O = v + 8
	if uint32(O) <= uint32(ag) {
		v = O
		goto H
	}
	k = O
	goto f
I:
	af = 0
	ag = d + -8
	goto k
r:
	Fn11121(m, 12, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto d
o:
	Fn8571(m, 4, K)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto d
q:
	f = *(*int32)(unsafe.Add(a, _consts[50]))
	V = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741824 <= V {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = V + 1
J:
	bG = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bG
	d = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d
	e = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if 7 < uint32(d) {
		goto K
	}
	if d == 0 {
		goto a
	}
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if a4 == 0 {
		g = 0
		goto b
	}
	Z = 1
	if d == Z {
		goto a
	}
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if a6 == 0 {
		g = Z
		goto b
	}
	aa = 2
	if d == aa {
		goto a
	}
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2)))
	if a7 == 0 {
		g = aa
		goto b
	}
	ab = 3
	if d == ab {
		goto a
	}
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+3)))
	if a8 == 0 {
		g = ab
		goto b
	}
	ac = 4
	if d == ac {
		goto a
	}
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if a9 == 0 {
		g = ac
		goto b
	}
	ad = 5
	if d == ad {
		goto a
	}
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(e)+5)))
	if ba == 0 {
		g = ad
		goto b
	}
	ae = 6
	if d == ae {
		goto a
	}
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(e)+6)))
	if bb == 0 {
		g = ae
		goto b
	}
	goto a
K:
	W = (e + 3) & -4
	if W == e {
		goto I
	}
	t = W - e
	u = 0
L:
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(e+u))))
	if a5 == 0 {
		g = u
		goto b
	}
	X = u + 1
	if t != X {
		u = X
		goto L
	}
	Y = d + -8
	if uint32(Y) < uint32(t) {
		k = t
		goto f
	}
	af = t
	ag = Y
	goto k
M:
	Fn8633(m, 1, j)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
F:
	bi = *(*int32)(unsafe.Add(a, uint32(i)+8))
	bj = *(*int32)(unsafe.Add(a, uint32(i)+12))
	Fn8633(m, bi, bj)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
E:
	y = *(*int32)(unsafe.Add(a, uint32(x)+4))
	bh = 0
	*(*uint8)(unsafe.Add(a, uint32(y+l))) = uint8(bh)
	j = l + 1
	if uint32(an) <= uint32(j) {
		z = y
		A = j
		goto e
	}
	if j == 0 {
		Fn12725(m, y)
		a = m.M
		z = 1
		A = j
		goto e
	}
	ar = Fn12728(m, y, j)
	a = m.M
	if ar == 0 {
		goto M
	}
	z = ar
	A = j
	goto e
B:
	Fn11121(m, 16, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
z:
	Fn8570(m, F)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
t:
	P = 0
	bo = *(*int32)(unsafe.Add(a, _consts[39]))
	if f != 0 {
		goto N
	}
	aB = bo
O:
	aC = 0
	D = Fn3416(m, r, aB, 0, aC, aC)
	a = m.M
	if D != 0 {
		goto P
	}
	E = -1
g:
	aF = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aF {
		goto l
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aG
	if aG != 0 {
		goto l
	}
	Fn2144(m, r)
	a = m.M
l:
	aH = E
	goto u
P:
	aD = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aD {
		E = P
		goto g
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = aE
	if aE != 0 {
		E = P
		goto g
	}
	Fn2144(m, D)
	a = m.M
	E = P
	goto g
N:
	aB = f
	goto O
w:
	p = b + 56
	H = Fn12722(m, 8)
	a = m.M
	if H != 0 {
		goto Q
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
y:
	Fn11406(m, o+4)
	a = m.M
	goto i
Q:
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(H))) = 19765396
	aN = 0
	*(*uint8)(unsafe.Add(a, uint32(p)+28)) = uint8(aN)
	*(*int32)(unsafe.Add(a, uint32(p)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = H
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(p))) = uint8(aN)
	goto A
}
func Fn9221(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, e, b, aC, aD, r, aE, s, aF, aG, t, aH, u, v, aI, h int32
	var w, x, y, z, A, B, aJ, C, aK, j, D, aL, E, F, aM, aN int32
	var aO, G, aP, H, aQ, I, aR, J, aS, K, aT, L, aU, N, aV, aW int32
	var O, aX, aY, P, aZ, Q, R, a0, k, S, a1, T, U, V, a2, a3 int32
	var W, a4, a5, X, Y, Z, a6, l, aa, a7, ab, ac, n, ad, ae, a8 int32
	var a9, ba, af, bb, ag, bc, o, ah, bd, ai, aj, ak, be, i, al, am int32
	var an, ao, ap, aq, bf, ar, bg, p, as, bh, at, au, bi, bj, av, aw int32
	var bk, q, ax, bl, ay, az, f, bm, g, aA, aB, c int32
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	e = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	b = l0
f:
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	switch aC {
	default:
	case 1:
		goto g
	case 2:
		goto h
	case 3:
		goto i
	case 4:
		goto j
	case 5, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 29, 30, 31, 32, 34, 42, 44, 46:
		c = 0
		goto a
	case 6, 22, 36:
		f = 4
		goto b
	case 18, 19, 20, 21:
		goto k
	case 23:
		goto l
	case 24:
		goto m
	case 25:
		goto n
	case 26:
		goto o
	case 27:
		goto p
	case 28:
		goto q
	case 33:
		goto r
	case 35:
		goto s
	case 37:
		goto t
	case 38:
		goto u
	case 39:
		goto v
	case 40:
		goto w
	case 41:
		goto x
	case 43:
		goto y
	case 45:
		goto z
	case 47:
		goto A
	case 48:
		goto B
	}
	aD = *(*int32)(unsafe.Add(a, uint32(b)+28))
	r = m.T0[d].(func(*base.Module, int32, int32) int32)(m, aD, e)
	a = m.M
	if r != 0 {
		c = r
		goto a
	}
	aE = *(*int32)(unsafe.Add(a, uint32(b)+32))
	s = Fn9221(m, aE+8, l1)
	a = m.M
	if s != 0 {
		c = s
		goto a
	}
	aF = *(*int32)(unsafe.Add(a, uint32(b)+36))
	g = aF
d:
	aA = 0
	if g == aA {
		c = aA
		goto a
	}
	aB = g
C:
	b = aB + 8
	goto f
a:
	return c
b:
	bm = *(*int32)(unsafe.Add(a, uint32(b+f)))
	aB = bm
	goto C
B:
	bj = *(*int32)(unsafe.Add(a, uint32(b)+28))
	av = m.T0[d].(func(*base.Module, int32, int32) int32)(m, bj, e)
	a = m.M
	if av != 0 {
		c = av
		goto a
	}
	aw = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if aw != 0 {
		goto D
	}
	return 0
c:
	bi = *(*int32)(unsafe.Add(a, uint32(b)+80))
	g = bi
	goto d
A:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ak == 0 {
		goto E
	}
	be = *(*int32)(unsafe.Add(a, uint32(b)+68))
	i = be + 16
	al = ak * 36
F:
	am = *(*int32)(unsafe.Add(a, uint32(i+-4)))
	if am == 0 {
		goto G
	}
	an = Fn9221(m, am+8, l1)
	a = m.M
	if an != 0 {
		c = an
		goto a
	}
G:
	ao = *(*int32)(unsafe.Add(a, uint32(i)))
	if ao == 0 {
		goto H
	}
	ap = m.T0[d].(func(*base.Module, int32, int32) int32)(m, ao, e)
	a = m.M
	if ap != 0 {
		c = ap
		goto a
	}
H:
	aq = al + -36
	if aq != 0 {
		i = i + 36
		al = aq
		goto F
	}
E:
	bf = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if bf == -1 {
		goto c
	}
	ar = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if ar == 0 {
		goto c
	}
	bg = *(*int32)(unsafe.Add(a, uint32(b)+92))
	p = bg + 12
	as = ar * 36
I:
	bh = *(*int32)(unsafe.Add(a, uint32(p)))
	at = Fn9221(m, bh+8, l1)
	a = m.M
	if at != 0 {
		c = at
		goto a
	}
	au = as + -36
	if au != 0 {
		p = p + 36
		as = au
		goto I
	}
	goto c
z:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if ag != 0 {
		goto J
	}
	return 0
y:
	ba = *(*int32)(unsafe.Add(a, uint32(b)+4))
	af = m.T0[d].(func(*base.Module, int32, int32) int32)(m, ba, e)
	a = m.M
	if af != 0 {
		c = af
		goto a
	}
	bb = *(*int32)(unsafe.Add(a, uint32(b)+8))
	g = bb
	goto d
x:
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	g = a9
	goto d
w:
	ad = 0
	ae = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if ae == ad {
		c = ad
		goto a
	}
	a8 = m.T0[d].(func(*base.Module, int32, int32) int32)(m, ae, e)
	a = m.M
	return a8
v:
	V = *(*int32)(unsafe.Add(a, uint32(b)+16))
	a2 = *(*int32)(unsafe.Add(a, uint32(V)))
	if a2 != 2 {
		goto K
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(V)+4))
	W = m.T0[d].(func(*base.Module, int32, int32) int32)(m, a3, e)
	a = m.M
	if W != 0 {
		c = W
		goto a
	}
K:
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	a5 = *(*int32)(unsafe.Add(a, uint32(b+32)))
	X = Fn9222(m, a4, a5, d, e)
	a = m.M
	if X != 0 {
		c = X
		goto a
	}
	Y = b + 4
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	if Z != 0 {
		goto L
	}
	n = 0
e:
	return n
u:
	R = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if R != 0 {
		goto M
	}
	return 0
t:
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Q = Fn9221(m, aZ+8, l1)
	a = m.M
	if Q != 0 {
		c = Q
		goto a
	}
	f = 20
	goto b
s:
	O = 12
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if aX == 0 {
		f = O
		goto b
	}
	aY = *(*int32)(unsafe.Add(a, uint32(b)+8))
	P = m.T0[d].(func(*base.Module, int32, int32) int32)(m, aY, e)
	a = m.M
	if P == 0 {
		f = O
		goto b
	}
	c = P
	goto a
r:
	aV = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aW = m.T0[d].(func(*base.Module, int32, int32) int32)(m, aV, e)
	a = m.M
	return aW
q:
	aU = *(*int32)(unsafe.Add(a, uint32(b)+28))
	N = m.T0[d].(func(*base.Module, int32, int32) int32)(m, aU, e)
	a = m.M
	if N != 0 {
		c = N
		goto a
	}
	f = 32
	goto b
p:
	aT = *(*int32)(unsafe.Add(a, uint32(b)+16))
	L = m.T0[d].(func(*base.Module, int32, int32) int32)(m, aT, e)
	a = m.M
	if L != 0 {
		c = L
		goto a
	}
	f = 20
	goto b
o:
	aS = *(*int32)(unsafe.Add(a, uint32(b)+16))
	K = Fn9221(m, aS+8, l1)
	a = m.M
	if K != 0 {
		c = K
		goto a
	}
	f = 20
	goto b
n:
	aR = *(*int32)(unsafe.Add(a, uint32(b)+16))
	J = Fn9221(m, aR+8, l1)
	a = m.M
	if J != 0 {
		c = J
		goto a
	}
	f = 20
	goto b
m:
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+16))
	I = Fn9221(m, aQ+8, l1)
	a = m.M
	if I != 0 {
		c = I
		goto a
	}
	f = 20
	goto b
l:
	aP = *(*int32)(unsafe.Add(a, uint32(b)+16))
	H = Fn9221(m, aP+8, l1)
	a = m.M
	if H != 0 {
		c = H
		goto a
	}
	f = 20
	goto b
j:
	aO = *(*int32)(unsafe.Add(a, uint32(b)+4))
	G = m.T0[d].(func(*base.Module, int32, int32) int32)(m, aO, e)
	a = m.M
	if G != 0 {
		c = G
		goto a
	}
	f = 8
	goto b
i:
	aM = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aN = m.T0[d].(func(*base.Module, int32, int32) int32)(m, aM, e)
	a = m.M
	return aN
h:
	v = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if v == 0 {
		goto N
	}
	aI = *(*int32)(unsafe.Add(a, uint32(b)+68))
	h = aI + 16
	w = v * 36
O:
	x = *(*int32)(unsafe.Add(a, uint32(h+-4)))
	if x == 0 {
		goto P
	}
	y = Fn9221(m, x+8, l1)
	a = m.M
	if y != 0 {
		c = y
		goto a
	}
P:
	z = *(*int32)(unsafe.Add(a, uint32(h)))
	if z == 0 {
		goto Q
	}
	A = m.T0[d].(func(*base.Module, int32, int32) int32)(m, z, e)
	a = m.M
	if A != 0 {
		c = A
		goto a
	}
Q:
	B = w + -36
	if B != 0 {
		h = h + 36
		w = B
		goto O
	}
N:
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if aJ == -1 {
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if C == 0 {
		goto c
	}
	aK = *(*int32)(unsafe.Add(a, uint32(b)+92))
	j = aK + 12
	D = C * 36
R:
	aL = *(*int32)(unsafe.Add(a, uint32(j)))
	E = Fn9221(m, aL+8, l1)
	a = m.M
	if E != 0 {
		c = E
		goto a
	}
	F = D + -36
	if F == 0 {
		goto c
	}
	j = j + 36
	D = F
	goto R
g:
	aG = *(*int32)(unsafe.Add(a, uint32(b)+28))
	t = Fn9221(m, aG+8, l1)
	a = m.M
	if t != 0 {
		c = t
		goto a
	}
	aH = *(*int32)(unsafe.Add(a, uint32(b)+32))
	u = m.T0[d].(func(*base.Module, int32, int32) int32)(m, aH, e)
	a = m.M
	if u != 0 {
		c = u
		goto a
	}
	f = 36
	goto b
k:
	f = 16
	goto b
M:
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	k = a0
	S = R << 2
S:
	a1 = *(*int32)(unsafe.Add(a, uint32(k)))
	T = Fn9221(m, a1+8, l1)
	a = m.M
	if T != 0 {
		c = T
		goto a
	}
	U = S + -4
	if U != 0 {
		k = k + 4
		S = U
		goto S
	}
	return 0
L:
	a6 = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	l = a6
	aa = Z << 2
T:
	a7 = *(*int32)(unsafe.Add(a, uint32(l)))
	ab = Fn9221(m, a7+8, l1)
	a = m.M
	if ab != 0 {
		goto U
	}
	ac = aa + -4
	if ac != 0 {
		l = l + 4
		aa = ac
		goto T
	}
	n = 0
	goto e
U:
	n = ab
	goto e
J:
	bc = *(*int32)(unsafe.Add(a, uint32(b)+16))
	o = bc
	ah = ag << 2
V:
	bd = *(*int32)(unsafe.Add(a, uint32(o)))
	ai = Fn9221(m, bd+8, l1)
	a = m.M
	if ai != 0 {
		c = ai
		goto a
	}
	aj = ah + -4
	if aj != 0 {
		o = o + 4
		ah = aj
		goto V
	}
	return 0
D:
	bk = *(*int32)(unsafe.Add(a, uint32(b)+8))
	q = bk
	ax = aw << 2
W:
	bl = *(*int32)(unsafe.Add(a, uint32(q)))
	ay = Fn9221(m, bl+8, l1)
	a = m.M
	if ay != 0 {
		c = ay
		goto a
	}
	az = ax + -4
	if az != 0 {
		q = q + 4
		ax = az
		goto W
	}
	return 0
}
func Fn9223(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, g, b, d, h, e, f int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if c == 0 {
		return 0
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	b = g
	d = c << 2
a:
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	e = Fn9221(m, h+8, l1)
	a = m.M
	if e != 0 {
		goto b
	}
	f = d + -4
	if f != 0 {
		b = b + 4
		d = f
		goto a
	}
	return 0
b:
	return e
}
func Fn9993(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var A, b, j, B, k, C, D, E, l, n, o, d, g, h, e, f int32
	var F, p, G, H, I, J, q, r, s, t, K, L, N, O, P, Q int32
	var R, S, T, U, V, W, X, Y, Z, aa, ab, ac, ad, ae, af, ag int32
	var ah, ai, aj, ak, al, am, an, ao, ap, aq, ar, as, at, au, av, aw int32
	var u, v, w, ax, ay, az, i, aA, aB, aC, aD, aE, aF, aG, aH, aI int32
	var aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY int32
	var aZ, a0, a1, c, x, y, a2, a3, a4, a5, z int32
	var a6, a7, a8, a9, ba, bb, bc, bd, be int64
	A = m.G0
	b = A - 80
	m.G0 = b
	j = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	B = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	k = 1
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	E = *(*int32)(unsafe.Add(a, uint32(D)+12))
	l = m.T0[E].(func(*base.Module, int32, int32, int32) int32)(m, C, 20106744, k)
	a = m.M
	if j == 0 {
		y = l
		goto f
	}
	n = l
	o = j << 4
	d = B
	g = 0
g:
	h = 1
	if n&h != 0 {
		c = h
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if F&128 != 0 {
		goto h
	}
	if g&1 != 0 {
		goto i
	}
	u = e
	v = f
j:
	w = 0
	ax = *(*int32)(unsafe.Add(a, uint32(u)+12))
	ay = m.T0[ax].(func(*base.Module, int32, int32, int32) int32)(m, v, 1, w)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = d + 4
	if ay == w {
		goto k
	}
	c = 1
a:
	x = o + -16
	if x != 0 {
		n = c
		o = x
		d = d + 16
		g = h
		goto g
	}
	y = c
f:
	if y != 0 {
		z = k
		goto l
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(l1)))
	a3 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)+12))
	a5 = m.T0[a4].(func(*base.Module, int32, int32, int32) int32)(m, a2, 20106745, 1)
	a = m.M
	z = a5
l:
	m.G0 = b + 80
	return z
m:
	at = *(*int32)(unsafe.Add(a, uint32(b)+28))
	au = *(*int32)(unsafe.Add(a, uint32(b)+32))
	av = *(*int32)(unsafe.Add(a, uint32(au)+12))
	aw = m.T0[av].(func(*base.Module, int32, int32, int32) int32)(m, at, 19630309, 2)
	a = m.M
	c = aw
	goto a
b:
	c = 1
	goto a
c:
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(b)+38)))
	if ag&128 != 0 {
		goto n
	}
	ah = *(*int32)(unsafe.Add(a, uint32(b)+28))
	ai = *(*int32)(unsafe.Add(a, uint32(b)+32))
	aj = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	ak = m.T0[aj].(func(*base.Module, int32, int32, int32) int32)(m, ah, 19774836, 2)
	a = m.M
	if ak != 0 {
		goto b
	}
	al = Fn9994(m, b+44, b+28)
	a = m.M
	if al == 0 {
		goto d
	}
	goto b
o:
	W = *(*int32)(unsafe.Add(a, uint32(b)+28))
	X = *(*int32)(unsafe.Add(a, uint32(b)+32))
	Y = *(*int32)(unsafe.Add(a, uint32(X)+12))
	Z = m.T0[Y].(func(*base.Module, int32, int32, int32) int32)(m, W, 19630312, 2)
	a = m.M
	if Z != 0 {
		goto b
	}
	aa = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+63)) = uint8(aa)
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+28))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+36))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a8
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 19630584
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = b + 63
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = b + 48
	ab = Fn9808(m, d, b+64)
	a = m.M
	if ab != 0 {
		goto b
	}
	ac = *(*int32)(unsafe.Add(a, uint32(b)+64))
	ad = *(*int32)(unsafe.Add(a, uint32(b)+68))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	af = m.T0[ae].(func(*base.Module, int32, int32, int32) int32)(m, ac, 19630309, 2)
	a = m.M
	if af != 0 {
		goto b
	}
	goto c
i:
	S = *(*int32)(unsafe.Add(a, uint32(e)+12))
	T = m.T0[S].(func(*base.Module, int32, int32, int32) int32)(m, f, 19774836, 2)
	a = m.M
	if T != 0 {
		c = 1
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	V = *(*int32)(unsafe.Add(a, uint32(l1)))
	u = U
	v = V
	goto j
h:
	if g&1 != 0 {
		q = e
		r = f
		goto p
	}
	p = 1
	G = *(*int32)(unsafe.Add(a, uint32(e)+12))
	H = m.T0[G].(func(*base.Module, int32, int32, int32) int32)(m, f, 19775650, p)
	a = m.M
	if H != 0 {
		c = p
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	q = I
	r = J
p:
	s = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+27)) = uint8(s)
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 19630584
	a6 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = a6
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = b + 27
	t = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = t
	K = Fn9216(m, t, s, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = d + 4
	if K != 0 {
		goto b
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(b)+38)))
	if L&128 != 0 {
		goto o
	}
	N = *(*int32)(unsafe.Add(a, uint32(b)+28))
	O = *(*int32)(unsafe.Add(a, uint32(b)+32))
	P = *(*int32)(unsafe.Add(a, uint32(O)+12))
	Q = m.T0[P].(func(*base.Module, int32, int32, int32) int32)(m, N, 19630311, 1)
	a = m.M
	if Q != 0 {
		goto b
	}
	R = Fn9808(m, d, b+28)
	a = m.M
	if R == 0 {
		goto c
	}
	goto b
d:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+28))
	aq = *(*int32)(unsafe.Add(a, uint32(b)+32))
	ar = *(*int32)(unsafe.Add(a, uint32(aq)+12))
	as = m.T0[ar].(func(*base.Module, int32, int32, int32) int32)(m, ap, 19775928, 1)
	a = m.M
	if as == 0 {
		goto m
	}
	goto b
n:
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+36))
	ba = *(*int64)(unsafe.Add(a, uint32(b)+28))
	am = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+63)) = uint8(am)
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a9
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 19630584
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = b + 63
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = b + 48
	an = Fn9994(m, b+44, b+64)
	a = m.M
	if an != 0 {
		goto b
	}
	ao = Fn9216(m, b+48, 19630309, 2)
	a = m.M
	if ao != 0 {
		goto b
	}
	goto d
k:
	az = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if az&128 != 0 {
		goto q
	}
	i = 1
	aA = *(*int32)(unsafe.Add(a, uint32(l1)))
	aB = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+12))
	aD = m.T0[aC].(func(*base.Module, int32, int32, int32) int32)(m, aA, 19630311, i)
	a = m.M
	if aD != 0 {
		c = i
		goto a
	}
	aE = Fn9808(m, d, l1)
	a = m.M
	if aE != 0 {
		c = i
		goto a
	}
r:
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if aP&128 != 0 {
		goto s
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(l1)))
	aR = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aS = *(*int32)(unsafe.Add(a, uint32(aR)+12))
	aT = m.T0[aS].(func(*base.Module, int32, int32, int32) int32)(m, aQ, 19774836, 2)
	a = m.M
	if aT == 0 {
		goto t
	}
	c = 1
	goto a
q:
	aF = *(*int32)(unsafe.Add(a, uint32(l1)))
	aG = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(aG)+12))
	aI = m.T0[aH].(func(*base.Module, int32, int32, int32) int32)(m, aF, 19630312, 2)
	a = m.M
	if aI != 0 {
		c = 1
		goto a
	}
	aJ = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(aJ)
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 19630584
	bb = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bc
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = b + 28
	aK = Fn9808(m, d, b+64)
	a = m.M
	if aK != 0 {
		c = 1
		goto a
	}
	aL = *(*int32)(unsafe.Add(a, uint32(b)+64))
	aM = *(*int32)(unsafe.Add(a, uint32(b)+68))
	aN = *(*int32)(unsafe.Add(a, uint32(aM)+12))
	aO = m.T0[aN].(func(*base.Module, int32, int32, int32) int32)(m, aL, 19630309, 2)
	a = m.M
	if aO == 0 {
		goto r
	}
	c = 1
	goto a
u:
	c = 1
	goto a
e:
	aY = *(*int32)(unsafe.Add(a, uint32(l1)))
	aZ = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)+12))
	a1 = m.T0[a0].(func(*base.Module, int32, int32, int32) int32)(m, aY, 19775928, 1)
	a = m.M
	c = a1
	goto a
s:
	bd = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	be = *(*int64)(unsafe.Add(a, uint32(l1)))
	aV = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(aV)
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = be
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bd
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 19630584
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = b + 28
	aW = Fn9994(m, b+48, b+64)
	a = m.M
	if aW != 0 {
		goto u
	}
	aX = Fn9216(m, b+28, 19630309, 2)
	a = m.M
	if aX != 0 {
		c = 1
		goto a
	}
	goto e
t:
	aU = Fn9994(m, b+48, l1)
	a = m.M
	if aU == 0 {
		goto e
	}
	c = 1
	goto a
}
func Fn10034(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var aC, aD, b, aE, aF, I, aG, aH, h, J, K, aI, aJ, aK, aL, L int32
	var f, n, N, O, aM, d, P, o, aN, p, aO, aP, aQ, aR, q, aS int32
	var aT, Q, R, S, aU, v, g, aV, T, aW, e, U, r, aX, s, aY int32
	var aZ, a0, a1, t, a2, a3, V, W, X, a4, a5, u, a6, a7, a8, Y int32
	var a9, ba, i, Z, aa, bb, bc, bd, be, ab, bf, ac, ad, bg, w, bh int32
	var bi, bj, ae, bk, bl, j, af, ag, bm, bn, bo, bp, ah, bq, ai, aj int32
	var ak, x, br, bs, bt, al, bu, bv, k, am, an, bw, bx, by, bz, ao int32
	var bA, bB, bC, bD, bE, bF, bG, ap, y, bH, bI, bJ, aq, bK, bL, l int32
	var ar, as, bM, bN, bO, bP, at, bQ, bR, bS, bT, au, bU, bV, av, aw int32
	var bW, bX, c, ax, bY, bZ, b0, b1, b2, b3, b4, b5, z, A, B, C int32
	var D, E, F, G int32
	var b6, b7, b8, b9, ca, cb, cc, cd, ce, cf, cg, ch, ci, cj, ck, cl int64
	var cm, cn, co, cp, cq, cr, cs, ct, cu, cv, cw, cx, ay, cy, cz, cA int64
	var cB, cC, cD, cE, H, az, aA, aB int64
	_, _, _, _, _ = aC, a6, bh, br, bH
	aC = 0
	aD = m.G0
	b = aD - 208
	m.G0 = b
	b6 = *(*int64)(unsafe.Add(a, _consts[51]))
	*(*int64)(unsafe.Add(a, uint32(b)+164)) = b6
	aE = *(*int32)(unsafe.Add(a, _consts[52]))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = b + 207
	if aE == 2 {
		L = 20506260
		goto m
	}
	aF = 20506256
	I = b + 160
	aG = 0
	aH = m.G0
	h = aH - 32
	m.G0 = h
	J = *(*int32)(unsafe.Add(a, _consts[47]))
	*(*int32)(unsafe.Add(a, _consts[47])) = aG
	K = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = K
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = J
	aI = *(*int32)(unsafe.Add(a, uint32(I)+8))
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = aI
	b7 = *(*int64)(unsafe.Add(a, uint32(I)))
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = b7
	aJ = *(*int32)(unsafe.Add(a, _consts[52]))
	if aJ != 2 {
		goto n
	}
	Fn4273(m, K)
	a = m.M
	aK = 0
	*(*int32)(unsafe.Add(a, _consts[47])) = J
	aL = int32(*(*uint8)(unsafe.Add(a, _consts[48])))
	if aL == aK {
		goto e
	}
	Fn8563(m)
	a = m.M
e:
	m.G0 = h + 32
	L = 20506260
m:
	f = b + 160
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	O = 0
	aM = m.G0
	d = aM - 96
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = O
	P = Fn1799(m, n, N, d+44)
	a = m.M
	if P < O {
		goto o
	}
	if P == 0 {
		goto p
	}
	o = *(*int32)(unsafe.Add(a, uint32(d)+44))
	Fn8690(m, d, o)
	a = m.M
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if aN == 0 {
		goto q
	}
	b8 = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = cb
	Q = 1
r:
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(Q)
	R = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < R {
		goto b
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = S
	if S != 0 {
		goto b
	}
	Fn2144(m, o)
	a = m.M
b:
	m.G0 = d + 96
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(b)+160)))
	if aU != 1 {
		goto s
	}
	cg = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cj
t:
	H = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = H
	az = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+10)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+18)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+26)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+34)) = H
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = H
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = aB
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = aA
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = az
f:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
u:
	m.G0 = b + 208
	return
n:
	Fn8670(m, aF, h+8)
	a = m.M
	goto e
v:
	Fn8570(m, p)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	*(*uint8)(unsafe.Add(a, uint32(f)+1)) = uint8(aT)
	Q = 0
	goto r
p:
	aS = 512
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(aS)
	goto b
o:
	p = Fn4125(m)
	a = m.M
	if p == 0 {
		goto w
	}
	aO = *(*int32)(unsafe.Add(a, uint32(p)+4))
	aP = *(*int32)(unsafe.Add(a, _consts[46]))
	if aP == 2 {
		goto x
	}
	Fn8564(m, d+95)
	a = m.M
x:
	aQ = *(*int32)(unsafe.Add(a, _consts[49]))
	if aO == aQ {
		goto v
	}
	Fn8565(m, d+56, p)
	a = m.M
y:
	aR = 1
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(aR)
	q = d + 56
	cc = *(*int64)(unsafe.Add(a, uint32(q)+24))
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(q)+16))
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(q)+8))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(q)))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = cf
	goto b
w:
	Fn8566(m, d+56)
	a = m.M
	goto y
s:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(b)+161)))
	if l2 == 0 {
		u = v
		goto g
	}
	if v&255 != 2 {
		u = v
		goto g
	}
	g = b + 120
	aV = *(*int32)(unsafe.Add(a, uint32(l2)))
	T = 0
	aW = m.G0
	e = aW - 96
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = T
	U = Fn1799(m, aV, N, e+44)
	a = m.M
	if U < T {
		goto z
	}
	if U == 0 {
		goto A
	}
	r = *(*int32)(unsafe.Add(a, uint32(e)+44))
	Fn8690(m, e, r)
	a = m.M
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if aX == 0 {
		goto B
	}
	ck = *(*int64)(unsafe.Add(a, uint32(e)+32))
	*(*int64)(unsafe.Add(a, uint32(g)+32)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(e)+24))
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = cn
	V = 1
C:
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(V)
	W = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < W {
		goto c
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = X
	if X != 0 {
		goto c
	}
	Fn2144(m, r)
	a = m.M
c:
	m.G0 = e + 96
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+120)))
	if a4 != 0 {
		goto t
	}
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+121)))
	u = a5
g:
	a6 = 0
	cs = *(*int64)(unsafe.Add(a, _consts[53]))
	*(*int64)(unsafe.Add(a, uint32(b)+124)) = cs
	a7 = *(*int32)(unsafe.Add(a, _consts[54]))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = b + 207
	if a7 == 2 {
		ab = 20505156
		goto D
	}
	a8 = 20505152
	Y = b + 120
	a9 = 0
	ba = m.G0
	i = ba - 32
	m.G0 = i
	Z = *(*int32)(unsafe.Add(a, _consts[47]))
	*(*int32)(unsafe.Add(a, _consts[47])) = a9
	aa = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = aa
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = Z
	bb = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = bb
	ct = *(*int64)(unsafe.Add(a, uint32(Y)))
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = ct
	bc = *(*int32)(unsafe.Add(a, _consts[54]))
	if bc != 2 {
		goto E
	}
	Fn4273(m, aa)
	a = m.M
	bd = 0
	*(*int32)(unsafe.Add(a, _consts[47])) = Z
	be = int32(*(*uint8)(unsafe.Add(a, _consts[48])))
	if be == bd {
		goto h
	}
	Fn8563(m)
	a = m.M
h:
	m.G0 = i + 32
	ab = 20505156
D:
	Fn10119(m, b+160, n, ab)
	a = m.M
	bf = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if bf == 1 {
		goto d
	}
	ac = *(*int32)(unsafe.Add(a, uint32(b)+176))
	ad = *(*int32)(unsafe.Add(a, uint32(b)+172))
	bg = *(*int32)(unsafe.Add(a, uint32(b)+168))
	w = *(*int32)(unsafe.Add(a, uint32(b)+164))
	bh = 0
	cu = *(*int64)(unsafe.Add(a, _consts[55]))
	*(*int64)(unsafe.Add(a, uint32(b)+124)) = cu
	bi = *(*int32)(unsafe.Add(a, _consts[56]))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = b + 207
	if bi == 2 {
		ah = 20505204
		goto F
	}
	bj = 20505200
	ae = b + 120
	bk = 0
	bl = m.G0
	j = bl - 32
	m.G0 = j
	af = *(*int32)(unsafe.Add(a, _consts[47]))
	*(*int32)(unsafe.Add(a, _consts[47])) = bk
	ag = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = ag
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = af
	bm = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = bm
	cv = *(*int64)(unsafe.Add(a, uint32(ae)))
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = cv
	bn = *(*int32)(unsafe.Add(a, _consts[56]))
	if bn != 2 {
		goto G
	}
	Fn4273(m, ag)
	a = m.M
	bo = 0
	*(*int32)(unsafe.Add(a, _consts[47])) = af
	bp = int32(*(*uint8)(unsafe.Add(a, _consts[48])))
	if bp == bo {
		goto i
	}
	Fn8563(m)
	a = m.M
i:
	m.G0 = j + 32
	ah = 20505204
F:
	Fn10119(m, b+160, n, ah)
	a = m.M
	bq = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if bq == 1 {
		goto d
	}
	ai = *(*int32)(unsafe.Add(a, uint32(b)+176))
	aj = *(*int32)(unsafe.Add(a, uint32(b)+172))
	ak = *(*int32)(unsafe.Add(a, uint32(b)+168))
	x = *(*int32)(unsafe.Add(a, uint32(b)+164))
	br = 0
	cw = *(*int64)(unsafe.Add(a, _consts[57]))
	*(*int64)(unsafe.Add(a, uint32(b)+124)) = cw
	bs = *(*int32)(unsafe.Add(a, _consts[58]))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = b + 207
	if bs == 2 {
		ao = 20505172
		goto H
	}
	bt = 20505168
	al = b + 120
	bu = 0
	bv = m.G0
	k = bv - 32
	m.G0 = k
	am = *(*int32)(unsafe.Add(a, _consts[47]))
	*(*int32)(unsafe.Add(a, _consts[47])) = bu
	an = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = an
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = am
	bw = *(*int32)(unsafe.Add(a, uint32(al)+8))
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = bw
	cx = *(*int64)(unsafe.Add(a, uint32(al)))
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = cx
	bx = *(*int32)(unsafe.Add(a, _consts[58]))
	if bx != 2 {
		goto I
	}
	Fn4273(m, an)
	a = m.M
	by = 0
	*(*int32)(unsafe.Add(a, _consts[47])) = am
	bz = int32(*(*uint8)(unsafe.Add(a, _consts[48])))
	if bz == by {
		goto j
	}
	Fn8563(m)
	a = m.M
j:
	m.G0 = k + 32
	ao = 20505172
H:
	Fn10119(m, b+160, n, ao)
	a = m.M
	bA = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if bA != 1 {
		goto J
	}
	ay = *(*int64)(unsafe.Add(a, uint32(b)+172))
	bB = *(*int32)(unsafe.Add(a, uint32(b)+196))
	bC = *(*int32)(unsafe.Add(a, uint32(b)+192))
	bD = *(*int32)(unsafe.Add(a, uint32(b)+188))
	bE = *(*int32)(unsafe.Add(a, uint32(b)+184))
	bF = *(*int32)(unsafe.Add(a, uint32(b)+180))
	bG = *(*int32)(unsafe.Add(a, uint32(b)+168))
	z = base.I32_wrap_i64(ay)
	A = bG
	B = bD
	C = base.I32_wrap_i64(int64(uint64(ay) >> 32))
	D = bE
	E = bF
	F = bB
	G = bC
k:
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = F
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = G
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = B
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = D
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = E
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = C
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = z
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = A
	goto f
K:
	Fn8570(m, s)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
B:
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	*(*uint8)(unsafe.Add(a, uint32(g)+1)) = uint8(a3)
	V = 0
	goto C
A:
	a2 = 512
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(a2)
	goto c
z:
	s = Fn4125(m)
	a = m.M
	if s == 0 {
		goto L
	}
	aY = *(*int32)(unsafe.Add(a, uint32(s)+4))
	aZ = *(*int32)(unsafe.Add(a, _consts[46]))
	if aZ == 2 {
		goto M
	}
	Fn8564(m, e+95)
	a = m.M
M:
	a0 = *(*int32)(unsafe.Add(a, _consts[49]))
	if aY == a0 {
		goto K
	}
	Fn8565(m, e+56, s)
	a = m.M
N:
	a1 = 1
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(a1)
	t = e + 56
	co = *(*int64)(unsafe.Add(a, uint32(t)+24))
	*(*int64)(unsafe.Add(a, uint32(g)+32)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(t)+16))
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(t)+8))
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(t)))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = cr
	goto c
L:
	Fn8566(m, e+56)
	a = m.M
	goto N
E:
	Fn8670(m, a8, i+8)
	a = m.M
	goto h
d:
	bY = *(*int32)(unsafe.Add(a, uint32(b)+196))
	bZ = *(*int32)(unsafe.Add(a, uint32(b)+192))
	b0 = *(*int32)(unsafe.Add(a, uint32(b)+188))
	b1 = *(*int32)(unsafe.Add(a, uint32(b)+184))
	b2 = *(*int32)(unsafe.Add(a, uint32(b)+180))
	b3 = *(*int32)(unsafe.Add(a, uint32(b)+176))
	b4 = *(*int32)(unsafe.Add(a, uint32(b)+172))
	b5 = *(*int32)(unsafe.Add(a, uint32(b)+168))
	z = b4
	A = b5
	B = b0
	C = b3
	D = b1
	E = b2
	F = bY
	G = bZ
	goto k
G:
	Fn8670(m, bj, j+8)
	a = m.M
	goto i
I:
	Fn8670(m, bt, k+8)
	a = m.M
	goto j
J:
	cy = *(*int64)(unsafe.Add(a, uint32(b)+172))
	ap = *(*int32)(unsafe.Add(a, uint32(b)+168))
	y = *(*int32)(unsafe.Add(a, uint32(b)+164))
	bH = 0
	cz = *(*int64)(unsafe.Add(a, _consts[59]))
	*(*int64)(unsafe.Add(a, uint32(b)+124)) = cz
	bI = *(*int32)(unsafe.Add(a, _consts[60]))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = b + 207
	if bI == 2 {
		at = 20505188
		goto O
	}
	bJ = 20505184
	aq = b + 120
	bK = 0
	bL = m.G0
	l = bL - 32
	m.G0 = l
	ar = *(*int32)(unsafe.Add(a, _consts[47]))
	*(*int32)(unsafe.Add(a, _consts[47])) = bK
	as = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = as
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = ar
	bM = *(*int32)(unsafe.Add(a, uint32(aq)+8))
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = bM
	cA = *(*int64)(unsafe.Add(a, uint32(aq)))
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = cA
	bN = *(*int32)(unsafe.Add(a, _consts[60]))
	if bN != 2 {
		goto P
	}
	Fn4273(m, as)
	a = m.M
	bO = 0
	*(*int32)(unsafe.Add(a, _consts[47])) = ar
	bP = int32(*(*uint8)(unsafe.Add(a, _consts[48])))
	if bP == bO {
		goto l
	}
	Fn8563(m)
	a = m.M
l:
	m.G0 = l + 32
	at = 20505188
O:
	Fn10119(m, b+160, n, at)
	a = m.M
	bQ = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if bQ == 1 {
		goto d
	}
	bR = *(*int32)(unsafe.Add(a, uint32(b)+176))
	bS = *(*int32)(unsafe.Add(a, uint32(b)+172))
	bT = *(*int32)(unsafe.Add(a, uint32(b)+168))
	au = *(*int32)(unsafe.Add(a, uint32(b)+164))
	Fn10120(m, b+160, l1)
	a = m.M
	bU = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if bU == 1 {
		goto d
	}
	bV = *(*int32)(unsafe.Add(a, uint32(b)+168))
	av = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if w != 2 {
		goto a
	}
	if x != 2 {
		goto a
	}
	if y != 2 {
		goto a
	}
	if au != 2 {
		goto a
	}
	if av != -1 {
		goto a
	}
	aw = -1
Q:
	Fn10121(m, b+80, l1, l2)
	a = m.M
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(b)+80)))
	if bW != 1 {
		goto R
	}
	cB = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cE
	goto f
P:
	Fn8670(m, bJ, l+8)
	a = m.M
	goto l
a:
	if w == -2 {
		z = ac
		A = ad
		B = ai
		C = x
		D = aj
		E = ak
		F = ap
		G = y
		goto k
	}
	aw = w
	goto Q
R:
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(b)+81)))
	c = Fn12723(m, 112)
	a = m.M
	if c == 0 {
		goto S
	}
	*(*uint8)(unsafe.Add(a, uint32(c)+85)) = uint8(bX)
	if u&255 == 2 {
		goto T
	}
	ax = u
U:
	*(*uint8)(unsafe.Add(a, uint32(c)+84)) = uint8(ax)
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = bV
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = av
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = bR
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = bS
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = bT
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = au
	*(*int64)(unsafe.Add(a, uint32(c)+52)) = cy
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = ap
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = y
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = ai
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = aj
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = ak
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = x
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = ac
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = ad
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = bg
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aw
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 46
	*(*int64)(unsafe.Add(a, uint32(c))) = 4294967297
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = c
	goto u
S:
	Fn11121(m, 112, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
T:
	ax = 0
	goto U
}
func Fn10306(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var a3, b, aa, c, r, s, ab, a4, ac, K, a5, a6, a7, k, L, ad int32
	var ae, a8, l, a9, v, N, g, af, ag, O, ah, w, ai, aj, P, Q int32
	var ak, al, am, R, an, ba, ao, S, T, x, ap, bb, bc, U, aq, y int32
	var ar, bd, be, V, as, h, at, bf, d, bg, bh, au, i, z, av, aw int32
	var ax, bi, bj, ay, az, aA, aB, aC, W, aD, bk, aE, aF, A, aG, bl int32
	var bm, X, aH, B, C, D, aI, t, aJ, bn, o, aK, E, bo, bp, bq int32
	var F, aL, aM, aN, br, e, p, aO, bs, bt, bu, bv, aP, bw, q, aQ int32
	var bx, aR, aS, aT, aU, by, Y, bz, n, G, Z, aV, u, bA, j, f int32
	var aW, aX, bB, H, I, J, bC int32
	var bD, bE, bF, bG, bH, bI, bJ, bK, bL, bM, bN, bO, bP, bQ, bR, bS int64
	var bT, bU, bV, bW, bX, bY, bZ, b0, b1, b2, b3, b4, b5, b6, b7, b8 int64
	var aY, aZ, a0, a1, a2, b9, ca, cb int64
	a3 = m.G0
	b = a3 - 144
	m.G0 = b
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	c = *(*int32)(unsafe.Add(a, uint32(l2)))
	r = *(*int32)(unsafe.Add(a, uint32(c)+4))
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < s {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = s + 1
	if s == 1073741823 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = s
	if s != 0 {
		goto g
	}
	Fn2144(m, r)
	a = m.M
g:
	if r != aa {
		goto r
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741824 <= ab {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ab + 1
s:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = c
b:
	m.G0 = b + 144
	return
r:
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+44)))
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+14)))
	if ac == 2 {
		goto t
	}
	K = ac
u:
	if K&1 == 0 {
		goto v
	}
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+13)))
	if a5&255 == 0 {
		goto w
	}
v:
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+38)))
	if 254 <= uint32((a6+-1)&255) {
		goto x
	}
	a7 = 0
	*(*uint8)(unsafe.Add(a, uint32(l3)+38)) = uint8(a7)
x:
	k = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	Fn10425(m, b+104, k, l2)
	a = m.M
	L = *(*int32)(unsafe.Add(a, uint32(b)+112))
	ad = *(*int32)(unsafe.Add(a, uint32(b)+108))
	ae = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if ae == -1 {
		goto y
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+140))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = a8
	bD = *(*int64)(unsafe.Add(a, uint32(b)+132))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+124))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+116))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bF
	H = ad
	I = L
	J = ae
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = I
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = H
	*(*int32)(unsafe.Add(a, uint32(l0))) = J
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = cb
	bC = *(*int32)(unsafe.Add(a, uint32(b)+96))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = bC
	goto b
z:
	bB = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bB
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto b
A:
	Fn11121(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
B:
	Fn8571(m, 1, l)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
y:
	if ad == 0 {
		goto C
	}
	O = *(*int32)(unsafe.Add(a, uint32(L)))
	ah = *(*int32)(unsafe.Add(a, uint32(O)))
	if ah < 1073741824 {
		B = O
		C = L
		D = ah
		goto e
	}
	t = O
f:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = t
	goto b
w:
	l = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if l != 0 {
		goto D
	}
	N = 1
j:
	g = Fn12723(m, 72)
	a = m.M
	if g == 0 {
		goto A
	}
	af = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < af {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = af + 1
E:
	ag = -1
	*(*int32)(unsafe.Add(a, uint32(g)+56)) = ag
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = l
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = N
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = l
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = -2147483564
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(g))) = ag
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = g
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	goto b
t:
	K = a4
	goto u
D:
	a9 = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	v = Fn12723(m, l)
	a = m.M
	if v == 0 {
		goto B
	}
	if l == 0 {
		N = v
		goto j
	}
	base.MemoryCopy(m, v, a9, l)
	N = v
	goto j
c:
	aJ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aJ {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aJ + 1
F:
	bn = m.G0
	o = bn - 48
	m.G0 = o
	aK = Fn862(m, aa, c)
	a = m.M
	if aK == 0 {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aK
	aL = 0
H:
	*(*int32)(unsafe.Add(a, uint32(b))) = aL
	aM = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aM {
		goto k
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aN
	if aN != 0 {
		goto k
	}
	Fn2144(m, c)
	a = m.M
k:
	m.G0 = o + 48
	br = *(*int32)(unsafe.Add(a, uint32(b)))
	if br != 1 {
		goto z
	}
	e = b + 8
	p = *(*int32)(unsafe.Add(a, _consts[2]))
	aO = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aO {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = aO + 1
I:
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(e)+28)))
	if bs == 3 {
		goto J
	}
	bt = Fn8991(m, e)
	a = m.M
	aP = bt
K:
	bw = *(*int32)(unsafe.Add(a, uint32(aP)))
	q = *(*int32)(unsafe.Add(a, uint32(bw)+4))
	aQ = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aQ {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = aQ + 1
L:
	bx = Fn4118(m, q, p)
	a = m.M
	aR = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aR {
		goto l
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aS
	if aS != 0 {
		goto l
	}
	Fn2144(m, q)
	a = m.M
l:
	aT = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aT {
		goto m
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aU
	if aU != 0 {
		goto m
	}
	Fn2144(m, p)
	a = m.M
m:
	if bx != 0 {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	bW = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(b)+108)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+116)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+124)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(e)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+132)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = b3
	by = *(*int32)(unsafe.Add(a, uint32(b)+136))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = by
	goto b
e:
	*(*int32)(unsafe.Add(a, uint32(B))) = D + 1
	aI = *(*int32)(unsafe.Add(a, uint32(C)))
	if aI == 0 {
		goto c
	}
	t = aI
	goto f
C:
	if K&1 != 0 {
		goto c
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(w)+84))
	if ai&268435456 != 0 {
		goto N
	}
	if ai&16777216 != 0 {
		goto O
	}
	if w == 20182860 {
		goto P
	}
	aj = 20182860
	P = *(*int32)(unsafe.Add(a, uint32(w+172)))
	if P != 0 {
		goto Q
	}
	Q = w
R:
	if Q != aj {
		goto S
	}
	T = 1
n:
	if T == 0 {
		goto c
	}
P:
	Fn10426(m, b+104, k, l2, 0)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(b)+108))
	ap = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if ap == -1 {
		goto T
	}
	bG = *(*int64)(unsafe.Add(a, uint32(b)+116))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+124))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+132))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bI
	bb = *(*int32)(unsafe.Add(a, uint32(b)+140))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bb
	bc = *(*int32)(unsafe.Add(a, uint32(b)+112))
	H = x
	I = bc
	J = ap
	goto h
N:
	h = b + 104
	at = 0
	bf = m.G0
	d = bf - 80
	m.G0 = d
	bg = *(*int32)(unsafe.Add(a, uint32(k)+64))
	if bg == at {
		goto a
	}
	Fn10343(m, d, l2, at, 0)
	a = m.M
	bh = *(*int32)(unsafe.Add(a, uint32(d)))
	if bh != -1 {
		goto U
	}
	au = k + 64
	i = *(*int32)(unsafe.Add(a, uint32(d)+8))
	z = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if z != -2 {
		goto V
	}
	Fn9641(m, d+40, i)
	a = m.M
	av = *(*int32)(unsafe.Add(a, uint32(d)+48))
	aw = *(*int32)(unsafe.Add(a, uint32(d)+44))
	ax = *(*int32)(unsafe.Add(a, uint32(d)+40))
	if ax == -1 {
		goto W
	}
	bM = *(*int64)(unsafe.Add(a, uint32(d)+56))
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(d)+64))
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(d)+72))
	*(*int64)(unsafe.Add(a, uint32(h)+32)) = bO
	bi = *(*int32)(unsafe.Add(a, uint32(d)+52))
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = bi
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = av
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = aw
	*(*int32)(unsafe.Add(a, uint32(h))) = ax
X:
	aE = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aE {
		goto d
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aF
	if aF != 0 {
		goto d
	}
	Fn2144(m, i)
	a = m.M
d:
	m.G0 = d + 80
	A = *(*int32)(unsafe.Add(a, uint32(b)+108))
	aG = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aG == -1 {
		goto Y
	}
	bP = *(*int64)(unsafe.Add(a, uint32(b)+116))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+124))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b)+132))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bR
	bl = *(*int32)(unsafe.Add(a, uint32(b)+140))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bl
	bm = *(*int32)(unsafe.Add(a, uint32(b)+112))
	H = A
	I = bm
	J = aG
	goto h
O:
	Fn10426(m, b+104, k, l2, 0)
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(b)+108))
	ar = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if ar == -1 {
		goto Z
	}
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+116))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+124))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+132))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bL
	bd = *(*int32)(unsafe.Add(a, uint32(b)+140))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bd
	be = *(*int32)(unsafe.Add(a, uint32(b)+112))
	H = y
	I = be
	J = ar
	goto h
i:
	T = S
	goto n
Q:
	al = 0
	am = *(*int32)(unsafe.Add(a, uint32(P+8)))
	if am < 1 {
		S = al
		goto i
	}
	R = P + 16
	an = am
aa:
	ba = *(*int32)(unsafe.Add(a, uint32(R)))
	if ba == aj {
		goto ab
	}
	ao = an + -1
	if ao == 0 {
		S = al
		goto i
	}
	R = R + 4
	an = ao
	goto aa
ac:
	S = 0
	goto i
S:
	ak = *(*int32)(unsafe.Add(a, uint32(Q+128)))
	if ak != 0 {
		Q = ak
		goto R
	}
	goto ac
ab:
	T = 1
	goto n
T:
	if x == 0 {
		goto c
	}
	U = *(*int32)(unsafe.Add(a, uint32(x)))
	aq = *(*int32)(unsafe.Add(a, uint32(U)))
	if aq < 1073741824 {
		B = U
		C = x
		D = aq
		goto e
	}
	t = U
	goto f
Z:
	if y == 0 {
		goto c
	}
	V = *(*int32)(unsafe.Add(a, uint32(y)))
	as = *(*int32)(unsafe.Add(a, uint32(V)))
	if as < 1073741824 {
		B = V
		C = y
		D = as
		goto e
	}
	t = V
	goto f
o:
	W = *(*int32)(unsafe.Add(a, uint32(aC)))
	aD = *(*int32)(unsafe.Add(a, uint32(k)+120))
	if uint32(W) < uint32(aD) {
		goto ad
	}
	Fn8611(m, W, aD, 19575956)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	*(*int64)(unsafe.Add(a, uint32(h))) = 4294967295
	goto d
U:
	Fn9637(m, d)
	a = m.M
	goto a
W:
	az = Fn10597(m, au, aw, av)
	a = m.M
	if az != 0 {
		aC = az
		goto o
	}
	aA = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aA {
		goto a
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aB
	if aB != 0 {
		goto a
	}
	Fn2144(m, i)
	a = m.M
	goto a
V:
	bj = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ay = Fn10597(m, au, i, bj)
	a = m.M
	if ay != 0 {
		aC = ay
		goto o
	}
	if z < 1 {
		goto a
	}
	Fn12725(m, i)
	a = m.M
	goto a
ad:
	*(*int32)(unsafe.Add(a, uint32(h))) = -1
	bk = *(*int32)(unsafe.Add(a, uint32(k)+116))
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = bk + W<<2
	if z == -2 {
		goto X
	}
	if z < 1 {
		goto d
	}
	Fn12725(m, i)
	a = m.M
	goto d
Y:
	if A == 0 {
		goto c
	}
	X = *(*int32)(unsafe.Add(a, uint32(A)))
	aH = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741824 <= aH {
		t = X
		goto f
	}
	B = X
	C = A
	D = aH
	goto e
G:
	E = Fn4125(m)
	a = m.M
	if E == 0 {
		goto ae
	}
	bo = *(*int32)(unsafe.Add(a, uint32(E)+4))
	bp = *(*int32)(unsafe.Add(a, _consts[46]))
	if bp == 2 {
		goto af
	}
	Fn8564(m, o+47)
	a = m.M
af:
	bq = *(*int32)(unsafe.Add(a, _consts[49]))
	if bo == bq {
		goto ag
	}
	Fn8565(m, o+8, E)
	a = m.M
ah:
	F = o + 8
	bS = *(*int64)(unsafe.Add(a, uint32(F)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(F)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(F)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(F)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bV
	aL = 1
	goto H
ag:
	Fn8570(m, E)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ae:
	Fn8566(m, o+8)
	a = m.M
	goto ah
M:
	b4 = *(*int64)(unsafe.Add(a, uint32(e)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = b7
	Y = b + 104 | 4
	bz = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	n = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if n != 0 {
		goto ai
	}
	Z = 1
p:
	*(*int32)(unsafe.Add(a, uint32(Y)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(Y)+4)) = Z
	*(*int32)(unsafe.Add(a, uint32(Y))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = -2147483613
	aV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aV
	u = b + 104
	bA = m.G0
	j = bA - 48
	m.G0 = j
	f = Fn12722(m, 72)
	a = m.M
	if f == aV {
		goto aj
	}
	aW = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aW {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aW + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = c
	aX = -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aX
	b8 = *(*int64)(unsafe.Add(a, uint32(j)))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = b8
	aY = *(*int64)(unsafe.Add(a, uint32(u)))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(u)+8))
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(u)+16))
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(u)+24))
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(u)+32))
	*(*int64)(unsafe.Add(a, uint32(f)+48)) = a2
	*(*int64)(unsafe.Add(a, uint32(j)+40)) = a2
	*(*int64)(unsafe.Add(a, uint32(j)+32)) = a1
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = a0
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = aZ
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = aY
	*(*int32)(unsafe.Add(a, uint32(f)+56)) = aX
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = f
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	m.G0 = j + 48
	Fn9035(m, b+40)
	a = m.M
	goto b
q:
	Fn8672(m, 19779544, 40, 19764356)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
J:
	bu = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if bu != 1 {
		goto q
	}
	bv = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if bv != 0 {
		goto q
	}
	aP = b + 32
	goto K
al:
	Fn8633(m, 1, n)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ai:
	G = Fn12722(m, n)
	a = m.M
	if G == 0 {
		goto al
	}
	if n == 0 {
		Z = G
		goto p
	}
	base.MemoryCopy(m, G, bz, n)
	Z = G
	goto p
aj:
	Fn8571(m, 8, 72)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn10322(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var aJ, aK, b, L, aL, aM, N, v, aN, aO, aP, aQ, i, O, P, aR int32
	var aS, aT, aU, w, Q, aV, R, c, aW, j, x, S, y, f, T, U int32
	var aX, F, V, W, aY, aZ, X, z, a0, a1, a2, a3, k, Y, Z, a4 int32
	var a5, a6, a7, A, aa, a8, ab, d, a9, l, B, ac, ba, g, q, r int32
	var bb, h, bc, s, ad, t, bd, ae, G, C, af, ag, ah, ai, aj, ak int32
	var n, al, be, D, am, an, ao, bf, bg, bh, H, I, J, ap, aq, ar int32
	var as, at, bi, bj, bk, au, o, bl, bm, av, bn, bo, aw, K, u, E int32
	var bp, bq, ax, ay, br, bs, az, aA, aB, aC, bt, bu, e, bv, bw, p int32
	var bx, by, bz, bA, bB, bC, bD, bE, bF, aD, aE, aF, aG, aH, bG, bH int64
	var bI, bJ, bK, bL, bM, bN, bO, aI, bP, bQ, bR, bS, bT, bU, bV, bW int64
	var bX, bY, bZ, b0, b1, b2, b3, b4, b5 int64
	aJ = 0
	aK = m.G0
	b = aK - 592
	m.G0 = b
	*(*uint8)(unsafe.Add(a, uint32(l3)+37)) = uint8(aJ)
	L = Fn571(m, l2)
	a = m.M
	if L != 0 {
		goto g
	}
	aL = 0
	aM = *(*int32)(unsafe.Add(a, _consts[0]))
	N = aM + 88
	v = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(N))) = aL
	if v == 0 {
		goto h
	}
	aN = *(*int32)(unsafe.Add(a, uint32(v)+4))
	aO = *(*int32)(unsafe.Add(a, _consts[46]))
	if aO == 2 {
		goto i
	}
	aP = 0
	aQ = m.G0
	i = aQ - 16
	m.G0 = i
	O = *(*int32)(unsafe.Add(a, _consts[47]))
	*(*int32)(unsafe.Add(a, _consts[47])) = aP
	P = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = P
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = O
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = b + 591
	aR = *(*int32)(unsafe.Add(a, _consts[46]))
	if aR != 2 {
		goto j
	}
	Fn4273(m, P)
	a = m.M
	aS = 0
	*(*int32)(unsafe.Add(a, _consts[47])) = O
	aT = int32(*(*uint8)(unsafe.Add(a, _consts[48])))
	if aT == aS {
		goto b
	}
	Fn8563(m)
	a = m.M
b:
	m.G0 = i + 16
i:
	aU = *(*int32)(unsafe.Add(a, _consts[49]))
	if aN == aU {
		goto k
	}
	w = b + 280
	Q = 0
	aV = m.G0
	R = 48
	c = aV - R
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = v
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(Q)
	*(*uint8)(unsafe.Add(a, uint32(c)+36)) = uint8(Q)
	aW = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+47)) = uint8(aW)
	Fn11411(m, c+36, c+47)
	a = m.M
	bx = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(w)+24)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(w)+16)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(w))) = bA
	m.G0 = c + R
l:
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = 1
	y = b + 280
	bB = *(*int64)(unsafe.Add(a, uint32(y)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(y)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(y)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(y)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bE
	Fn8816(m, b+504)
	a = m.M
	f = Fn12723(m, 72)
	a = m.M
	if f == 0 {
		goto m
	}
	T = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < T {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = T + 1
n:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = l2
	U = -1
	*(*int32)(unsafe.Add(a, uint32(f))) = U
	bF = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = bF
	aX = 0
	aD = *(*int64)(unsafe.Add(a, _consts[62]))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = aD
	aE = *(*int64)(unsafe.Add(a, _consts[63]))
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = aE
	aF = *(*int64)(unsafe.Add(a, _consts[64]))
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = aF
	aG = *(*int64)(unsafe.Add(a, _consts[65]))
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = aG
	aH = *(*int64)(unsafe.Add(a, _consts[66]))
	*(*int64)(unsafe.Add(a, uint32(f)+48)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aD
	*(*int32)(unsafe.Add(a, uint32(f)+56)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = f
	F = 1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = F
	bG = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = bG
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = F
	*(*int32)(unsafe.Add(a, uint32(l0))) = aX
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = F
c:
	m.G0 = b + 592
	return
o:
	base.Wasm_trap_unreachable()
	for {
	}
p:
	bw = m.G0
	p = bw - 16
	m.G0 = p
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = 17
	*(*int32)(unsafe.Add(a, uint32(p))) = 19579904
	Fn11408(m, b+512)
	a = m.M
	Fn4155(m, 0)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(p)
	Fn8594(m, 16963262, p+8, 19765732)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	Fn8570(m, z)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	Fn11121(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	Fn8570(m, v)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = L
	Fn8816(m, b+504)
	a = m.M
	V = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < V {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = V + 1
r:
	W = Fn571(m, l2)
	a = m.M
	if W != 0 {
		goto s
	}
	aY = 0
	aZ = *(*int32)(unsafe.Add(a, _consts[0]))
	X = aZ + 88
	z = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(X))) = aY
	if z == 0 {
		goto t
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(z)+4))
	a1 = *(*int32)(unsafe.Add(a, _consts[46]))
	if a1 == 2 {
		goto u
	}
	a2 = 0
	a3 = m.G0
	k = a3 - 16
	m.G0 = k
	Y = *(*int32)(unsafe.Add(a, _consts[47]))
	*(*int32)(unsafe.Add(a, _consts[47])) = a2
	Z = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = Z
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = Y
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = b + 591
	a4 = *(*int32)(unsafe.Add(a, _consts[46]))
	if a4 != 2 {
		goto v
	}
	Fn4273(m, Z)
	a = m.M
	a5 = 0
	*(*int32)(unsafe.Add(a, _consts[47])) = Y
	a6 = int32(*(*uint8)(unsafe.Add(a, _consts[48])))
	if a6 == a5 {
		goto d
	}
	Fn8563(m)
	a = m.M
d:
	m.G0 = k + 16
u:
	a7 = *(*int32)(unsafe.Add(a, _consts[49]))
	if a0 == a7 {
		goto q
	}
	A = b + 552
	aa = 0
	a8 = m.G0
	ab = 48
	d = a8 - ab
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = z
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(aa)
	*(*uint8)(unsafe.Add(a, uint32(d)+36)) = uint8(aa)
	a9 = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+47)) = uint8(a9)
	Fn11411(m, d+36, d+47)
	a = m.M
	bH = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(A)+24)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(A)+16)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(A)+8)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(A))) = bK
	m.G0 = d + ab
w:
	bL = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bO
	ba = m.G0
	g = ba - 32
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = 43
	*(*int32)(unsafe.Add(a, uint32(g))) = 20105300
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = 19575860
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = b + 272
	aI = 32
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = base.I64_extend_i32_u(int32(4626))<<(uint(aI)%64) | base.I64_extend_i32_u(g+8)
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = base.I64_extend_i32_u(int32(4606))<<(uint(aI)%64) | base.I64_extend_i32_u(g)
	Fn8594(m, 16780435, g+16, 19615904)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	j = b + 280
	x = Fn12722(m, 8)
	a = m.M
	if x != 0 {
		goto x
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	Fn11406(m, i+4)
	a = m.M
	goto b
x:
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(x))) = 19765396
	S = 0
	*(*uint8)(unsafe.Add(a, uint32(j)+28)) = uint8(S)
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = x
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(S)
	goto l
s:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = W
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l2
	q = b + 24
	r = b + 12
	bb = m.G0
	h = bb - 48
	m.G0 = h
	bc = *(*int32)(unsafe.Add(a, uint32(r)))
	if bc != 0 {
		goto y
	}
	s = *(*int32)(unsafe.Add(a, uint32(r)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(r)+8))
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = ad
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = s
	t = *(*int32)(unsafe.Add(a, uint32(s)+16))
	if t != 0 {
		goto z
	}
	ak = 8
A:
	n = Fn12722(m, 20)
	a = m.M
	if n == 0 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = t
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = ak
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = t
	*(*int64)(unsafe.Add(a, uint32(n))) = 4294967297
	al = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(s))) = al + -1
	if al != 1 {
		goto C
	}
	Fn9647(m, h+8)
	a = m.M
C:
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = ad
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(q))) = 0
D:
	m.G0 = h + 48
	D = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	if D == 0 {
		goto E
	}
	am = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(D))) = am + 1
	if am < 0 {
		goto o
	}
	an = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+32)))
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+33)))
	Fn10418(m, b+40, 19579904, 17, D, l3, an, ao)
	a = m.M
	bf = *(*int32)(unsafe.Add(a, uint32(b)+40))
	H = bf
	I = an
	J = ao
F:
	ap = *(*int32)(unsafe.Add(a, uint32(l1)))
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	as = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = as
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = ap
	at = b + 40 | 4
	base.MemoryCopy(m, b+292, at, int32(196))
	*(*uint8)(unsafe.Add(a, uint32(b)+501)) = uint8(J)
	*(*uint8)(unsafe.Add(a, uint32(b)+500)) = uint8(I)
	bi = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = bi
	bS = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bS
	bj = int32(*(*uint8)(unsafe.Add(a, _consts[61])))
	if bj == 3 {
		av = 20513440
		goto G
	}
	bk = m.G0
	au = 16
	o = bk - au
	m.G0 = o
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = 19604416
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = 19619716
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = 0
	Fn8573(m, b+504, 20513400, 4898, 19579904, 17, o+4)
	a = m.M
	m.G0 = o + au
	bl = *(*int32)(unsafe.Add(a, uint32(b)+504))
	if bl != 0 {
		goto p
	}
	bm = *(*int32)(unsafe.Add(a, uint32(b)+508))
	av = bm
G:
	bn = *(*int32)(unsafe.Add(a, uint32(av)))
	Fn8599(m, b+504, 20217688, bn)
	a = m.M
	bo = *(*int32)(unsafe.Add(a, uint32(b)+504))
	if bo == 0 {
		goto H
	}
	bT = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bW
	aw = b + 272
	K = b + 492
	u = *(*int32)(unsafe.Add(a, uint32(aw)+216))
	if u == 0 {
		goto I
	}
	E = *(*int32)(unsafe.Add(a, uint32(K)))
	bp = 0
	bq = *(*int32)(unsafe.Add(a, _consts[47]))
	if bp < bq {
		goto J
	}
	Fn8601(m, u)
	a = m.M
e:
	br = 0
	bs = *(*int32)(unsafe.Add(a, _consts[47]))
	if br < bs {
		goto f
	}
	Fn8601(m, E)
	a = m.M
a:
	bt = *(*int32)(unsafe.Add(a, uint32(aw)+16))
	if bt == 2 {
		goto K
	}
	Fn10420(m, b+288)
	a = m.M
K:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	bX = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+276)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+284)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+292)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+300)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = b4
	bu = *(*int32)(unsafe.Add(a, uint32(b)+304))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = bu
	goto c
t:
	l = b + 552
	B = Fn12722(m, 8)
	a = m.M
	if B != 0 {
		goto L
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
v:
	Fn11406(m, k+4)
	a = m.M
	goto d
L:
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(B))) = 19765396
	ac = 0
	*(*uint8)(unsafe.Add(a, uint32(l)+28)) = uint8(ac)
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = B
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(ac)
	goto w
B:
	Fn8571(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
M:
	Fn8633(m, 8, ae)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
y:
	be = *(*int32)(unsafe.Add(a, uint32(r)+8))
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = be
	bR = *(*int64)(unsafe.Add(a, uint32(r)))
	*(*int64)(unsafe.Add(a, uint32(q))) = bR
	goto D
z:
	bd = *(*int32)(unsafe.Add(a, uint32(s)+12))
	ae = t << 4
	G = Fn12722(m, ae)
	a = m.M
	if G == 0 {
		goto M
	}
	C = 0
	af = t
N:
	ag = h + 32
	Fn10559(m, ag, bd+C)
	a = m.M
	ah = 16
	Fn10560(m, h+ah, ag)
	a = m.M
	ai = G + C
	bP = *(*int64)(unsafe.Add(a, uint32(h)+24))
	*(*int64)(unsafe.Add(a, uint32(ai)+8)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(h)+16))
	*(*int64)(unsafe.Add(a, uint32(ai))) = bQ
	aj = af + -1
	if aj != 0 {
		C = C + ah
		af = aj
		goto N
	}
	ak = G
	goto A
E:
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+33)))
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+32)))
	H = 2
	I = bh
	J = bg
	goto F
H:
	e = *(*int32)(unsafe.Add(a, uint32(b)+508))
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = H
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = as
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = ar
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = aq
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = ap
	base.MemoryCopy(m, e+28, at, int32(196))
	*(*int32)(unsafe.Add(a, uint32(e)+240)) = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+237)) = uint8(J)
	*(*uint8)(unsafe.Add(a, uint32(e)+236)) = uint8(I)
	bv = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(e)+232)) = bv
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(e)+224)) = b5
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = e
	goto c
I:
	aB = *(*int32)(unsafe.Add(a, uint32(K)))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aC + -1
	if aC != 1 {
		goto a
	}
	Fn9647(m, K)
	a = m.M
	goto a
f:
	az = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < az {
		goto a
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = aA
	if aA != 0 {
		goto a
	}
	Fn2144(m, E)
	a = m.M
	goto a
J:
	ax = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ax {
		goto f
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ay
	if ay != 0 {
		goto e
	}
	Fn2144(m, u)
	a = m.M
	goto e
}
func Fn10403(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32, l11 int32, l12 int32) {
	a := m.M
	var aM, b, aN, aO, aP, o, n, s, t, E, p, Z, aQ, u, g, aR int32
	var aa, aS, c, ab, v, aT, aU, aV, aW, w, aX, aY, aZ, f, h, ac int32
	var a0, a1, q, a2, F, ad, G, a3, a4, i, H, ae, a5, af, I, ag int32
	var a6, a7, a8, a9, ba, ah, x, bb, J, bc, bd, j, K, ai, be, aj int32
	var L, bf, bg, bh, bi, bj, e, ak, y, bk, N, bl, al, am, bm, z int32
	var bn, bo, bp, d, an, ao, bq, br, ap, r, bs, A, bt, k, O, aq int32
	var P, ar, bu, as, Q, R, bv, bw, bx, by, bz, S, at, bA, T, U int32
	var au, av, aw, V, bB, l, W, ax, bC, ay, X, bD, bE, bF, bG, bH int32
	var az, B, aA, C, aB, aC, aD, aE, aF, aG, aH, aI, Y, bI, D, aJ int32
	var bJ, bK, bL, bM, bN, bO, bP, bQ, bR, bS, bT, bU, aK, bV, bW, bX int64
	var bY, bZ, b0, b1, b2, b3, b4, b5, b6, b7, b8, b9, ca, cb, cc, cd int64
	var ce, cf, cg, ch, ci, cj, aL int64
	_ = bb
	aM = m.G0
	b = aM - 192
	m.G0 = b
	if l8 == 0 {
		goto e
	}
	aN = *(*int32)(unsafe.Add(a, uint32(l9)))
	aO = *(*int32)(unsafe.Add(a, uint32(l9)+12))
	aP = *(*int32)(unsafe.Add(a, uint32(l9)+16))
	o = b + 128
	n = *(*int32)(unsafe.Add(a, uint32(l3)))
	s = b + 176
	t = l7
	E = aO
	p = aP
q:
	Z = p + 1
	*(*int32)(unsafe.Add(a, uint32(l9)+16)) = Z
	aQ = *(*int32)(unsafe.Add(a, uint32(aN)))
	if aQ != -1 {
		q = E
		goto f
	}
	u = E + 1
	*(*int32)(unsafe.Add(a, uint32(l9)+12)) = u
	g = b + 120
	aR = *(*int32)(unsafe.Add(a, uint32(l9)+4))
	aa = 0
	aS = m.G0
	c = aS - 96
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aa
	ab = Fn597(m, aR, c+8)
	a = m.M
	if ab < aa {
		goto r
	}
	if ab != 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = 2
g:
	m.G0 = c + 96
	aY = *(*int32)(unsafe.Add(a, uint32(b)+120))
	switch aY {
	case 0:
		goto t
	default:
	case 2:
		q = u
		goto f
	}
	bR = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bU
	aZ = m.G0
	f = aZ - 32
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 34
	*(*int32)(unsafe.Add(a, uint32(f))) = 19765996
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 19763416
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = b + 48
	aK = 32
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = base.I64_extend_i32_u(int32(4626))<<(uint(aK)%64) | base.I64_extend_i32_u(f+8)
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = base.I64_extend_i32_u(int32(4606))<<(uint(aK)%64) | base.I64_extend_i32_u(f)
	Fn8594(m, 16780435, f+16, 19766032)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = b + 192
	return
e:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto a
b:
	aJ = t + 4
	if aJ != l7+l8<<2 {
		t = aJ
		E = D
		p = Z
		goto q
	}
	goto e
c:
	bI = *(*int32)(unsafe.Add(a, uint32(l6)+8))
	if bI == 0 {
		D = Y
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto a
h:
	aH = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aH {
		goto a
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aI
	if aI != 0 {
		goto a
	}
	Fn2144(m, h)
	a = m.M
	goto a
d:
	aF = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aF {
		goto i
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aG
	if aG != 0 {
		goto i
	}
	Fn2144(m, h)
	a = m.M
i:
	if l12 != 0 {
		Y = u
		goto c
	}
	D = u
	goto b
u:
	Fn9637(m, b+8)
	a = m.M
	goto d
v:
	Fn8571(m, 8, 48)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
w:
	Fn8571(m, 8, 48)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
x:
	br = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ap = *(*int32)(unsafe.Add(a, uint32(b)+16))
	r = *(*int32)(unsafe.Add(a, uint32(b)+20))
	bs = *(*int32)(unsafe.Add(a, uint32(l6)))
	A = *(*int32)(unsafe.Add(a, uint32(l6)+8))
	if uint32(r) <= uint32(bs-A) {
		goto y
	}
	bt = m.G0
	k = bt - 16
	m.G0 = k
	O = r + A
	if uint32(r) <= uint32(O) {
		goto z
	}
	aq = 0
	Fn8633(m, aq, aq)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
A:
	cf = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cj
	goto h
B:
	y = b + 120
	bk = *(*int32)(unsafe.Add(a, uint32(b)+12))
	N = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	bl = *(*int32)(unsafe.Add(a, uint32(l5)))
	if N != bl {
		goto C
	}
	Fn8791(m, l5)
	a = m.M
C:
	al = 1
	am = N + al
	*(*int32)(unsafe.Add(a, uint32(l5)+8)) = am
	bm = *(*int32)(unsafe.Add(a, uint32(l5)+4))
	*(*int32)(unsafe.Add(a, uint32(bm+N<<2))) = bk
	if l1 != al {
		goto D
	}
	if uint32(l2) < uint32(am) {
		goto E
	}
D:
	*(*int32)(unsafe.Add(a, uint32(y))) = -1
F:
	bq = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if bq == -1 {
		goto d
	}
	ca = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ce
	goto h
f:
	a2 = *(*int32)(unsafe.Add(a, uint32(t)))
	Fn10591(m, b+120, a2+8, 1, p, l4)
	a = m.M
	F = *(*int32)(unsafe.Add(a, uint32(b)+124))
	ad = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if ad == -1 {
		goto G
	}
	bV = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bY
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = F
	*(*int32)(unsafe.Add(a, uint32(l0))) = ad
	goto a
j:
	*(*int32)(unsafe.Add(a, uint32(g))) = 1
	w = c + 56
	bJ = *(*int64)(unsafe.Add(a, uint32(w)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(c)+12))
	*(*int64)(unsafe.Add(a, uint32(g)+4)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(w)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(c)+20))
	*(*int64)(unsafe.Add(a, uint32(g)+12)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(w)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(c)+28))
	*(*int64)(unsafe.Add(a, uint32(g)+20)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(w)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(c)+36))
	*(*int64)(unsafe.Add(a, uint32(g)+28)) = bQ
	aX = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int32)(unsafe.Add(a, uint32(g)+36)) = aX
	goto g
H:
	Fn8566(m, c+56)
	a = m.M
	goto j
I:
	Fn8565(m, c+56, v)
	a = m.M
	goto j
s:
	aW = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = aW
	*(*int32)(unsafe.Add(a, uint32(g))) = 0
	goto g
r:
	v = Fn4125(m)
	a = m.M
	if v == 0 {
		goto H
	}
	aT = *(*int32)(unsafe.Add(a, uint32(v)+4))
	aU = *(*int32)(unsafe.Add(a, _consts[46]))
	if aU == 2 {
		goto J
	}
	Fn8564(m, c+95)
	a = m.M
J:
	aV = *(*int32)(unsafe.Add(a, _consts[49]))
	if aT != aV {
		goto I
	}
	Fn8570(m, v)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
t:
	h = *(*int32)(unsafe.Add(a, uint32(b)+124))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	ac = 8
	a0 = *(*int32)(unsafe.Add(a, uint32(t)))
	Fn10267(m, b+ac, a0+ac, b+4, l4)
	a = m.M
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	switch a1 + 1 {
	case 0:
		goto B
	case 1:
		goto x
	default:
		goto A
	case 3:
		goto u
	}
G:
	if F == 0 {
		goto K
	}
	G = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	a3 = *(*int32)(unsafe.Add(a, uint32(l5)))
	if G != a3 {
		goto k
	}
	a4 = m.G0
	i = a4 - 16
	m.G0 = i
	H = 4
	ae = *(*int32)(unsafe.Add(a, uint32(l5)))
	a5 = *(*int32)(unsafe.Add(a, uint32(l5)+4))
	af = ae << 1
	if uint32(H) < uint32(af) {
		goto L
	}
	I = H
M:
	ag = 4
	Fn11412(m, i+H, ae, a5, I, ag, ag)
	a = m.M
	a6 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if a6 != 1 {
		goto N
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(i)+8))
	a8 = *(*int32)(unsafe.Add(a, uint32(i)+12))
	Fn8633(m, a7, a8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
K:
	ah = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ah {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = ah + 1
O:
	x = Fn12723(m, 48)
	a = m.M
	if x == 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = 2
	*(*int64)(unsafe.Add(a, uint32(x)+8)) = base.I64_extend_i32_u(p)
	bb = 0
	bZ = *(*int64)(unsafe.Add(a, _consts[67]))
	*(*int64)(unsafe.Add(a, uint32(o))) = bZ
	b0 = *(*int64)(unsafe.Add(a, _consts[68]))
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = b0
	b1 = *(*int64)(unsafe.Add(a, _consts[69]))
	*(*int64)(unsafe.Add(a, uint32(o)+16)) = b1
	b2 = *(*int64)(unsafe.Add(a, _consts[70]))
	*(*int64)(unsafe.Add(a, uint32(o)+24)) = b2
	b3 = *(*int64)(unsafe.Add(a, _consts[71]))
	*(*int64)(unsafe.Add(a, uint32(o)+32)) = b3
	J = *(*int32)(unsafe.Add(a, uint32(l6)+8))
	bc = *(*int32)(unsafe.Add(a, uint32(l6)))
	if J != bc {
		goto l
	}
	bd = m.G0
	j = bd - 16
	m.G0 = j
	K = 4
	ai = *(*int32)(unsafe.Add(a, uint32(l6)))
	be = *(*int32)(unsafe.Add(a, uint32(l6)+4))
	aj = ai << 1
	if uint32(K) < uint32(aj) {
		goto P
	}
	L = K
Q:
	Fn8635(m, j+K, ai, be, L, 8, 72)
	a = m.M
	bf = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if bf != 1 {
		goto R
	}
	bg = *(*int32)(unsafe.Add(a, uint32(j)+8))
	bh = *(*int32)(unsafe.Add(a, uint32(j)+12))
	Fn8633(m, bg, bh)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	*(*int32)(unsafe.Add(a, uint32(l5)+8)) = G + 1
	ba = *(*int32)(unsafe.Add(a, uint32(l5)+4))
	*(*int32)(unsafe.Add(a, uint32(ba+G<<2))) = F
	if l12 == 0 {
		D = q
		goto b
	}
	Y = q
	goto c
L:
	I = af
	goto M
N:
	a9 = *(*int32)(unsafe.Add(a, uint32(i)+8))
	*(*int32)(unsafe.Add(a, uint32(l5))) = I
	*(*int32)(unsafe.Add(a, uint32(l5)+4)) = a9
	m.G0 = i + 16
	goto k
l:
	bj = *(*int32)(unsafe.Add(a, uint32(l6)+4))
	e = bj + J*72
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(e))) = -1
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(e)+48)) = b9
	ak = 1
	*(*int32)(unsafe.Add(a, uint32(e)+64)) = ak
	*(*int32)(unsafe.Add(a, uint32(e)+60)) = x
	*(*int32)(unsafe.Add(a, uint32(e)+56)) = 3
	*(*int32)(unsafe.Add(a, uint32(l6)+8)) = J + ak
	if l12 != 0 {
		Y = q
		goto c
	}
	D = q
	goto b
P:
	L = aj
	goto Q
R:
	bi = *(*int32)(unsafe.Add(a, uint32(j)+8))
	*(*int32)(unsafe.Add(a, uint32(l6))) = L
	*(*int32)(unsafe.Add(a, uint32(l6)+4)) = bi
	m.G0 = j + 16
	goto l
E:
	z = Fn12722(m, 5)
	a = m.M
	if z == 0 {
		goto S
	}
	bn = 0
	bo = int32(*(*uint8)(unsafe.Add(a, _consts[72])))
	*(*uint8)(unsafe.Add(a, uint32(z)+4)) = uint8(bo)
	bp = *(*int32)(unsafe.Add(a, _consts[73]))
	*(*int32)(unsafe.Add(a, uint32(z))) = bp
	d = Fn12722(m, 72)
	a = m.M
	if d == bn {
		goto T
	}
	an = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < an {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = an + 1
U:
	ao = -1
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = ao
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = l2
	*(*int64)(unsafe.Add(a, uint32(d)+36)) = 5
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = z
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = 5
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = l11
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = l10
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = -2147483622
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(d))) = ao
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(y))) = 4294967296
	goto F
T:
	Fn8571(m, 8, 72)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
S:
	Fn8633(m, 1, 5)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	if br != 0 {
		Fn12726(m, ap)
		a = m.M
	}
	*(*int32)(unsafe.Add(a, uint32(l6)+8)) = aE
	goto d
n:
	at = 72
	bA = *(*int32)(unsafe.Add(a, uint32(l6)+4))
	aL = base.I64_extend_i32_u(p)
	T = bA + S*at
	U = ap
	au = S
	av = r * at
V:
	base.MemoryCopy(m, b+120, U, int32(72))
	aw = *(*int32)(unsafe.Add(a, uint32(b)+176))
	if aw == -1 {
		goto W
	}
	V = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if V != aw {
		goto o
	}
	bB = m.G0
	l = bB - 16
	m.G0 = l
	W = 4
	ax = *(*int32)(unsafe.Add(a, uint32(s)))
	bC = *(*int32)(unsafe.Add(a, uint32(s)+4))
	ay = ax << 1
	if uint32(W) < uint32(ay) {
		goto X
	}
	X = W
Y:
	Fn8635(m, l+W, ax, bC, X, 8, 16)
	a = m.M
	bD = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if bD != 1 {
		goto Z
	}
	bE = *(*int32)(unsafe.Add(a, uint32(l)+8))
	bF = *(*int32)(unsafe.Add(a, uint32(l)+12))
	Fn8633(m, bE, bF)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
y:
	if r == 0 {
		aE = A
		goto m
	}
	S = A
	goto n
aa:
	bz = *(*int32)(unsafe.Add(a, uint32(l6)+8))
	S = bz
	goto n
z:
	P = 4
	ar = *(*int32)(unsafe.Add(a, uint32(l6)))
	bu = *(*int32)(unsafe.Add(a, uint32(l6)+4))
	as = ar << 1
	if uint32(O) < uint32(as) {
		goto ab
	}
	Q = O
ac:
	if uint32(Q) < uint32(P) {
		goto ad
	}
	R = Q
ae:
	Fn8635(m, k+P, ar, bu, R, 8, 72)
	a = m.M
	bv = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if bv != 1 {
		goto af
	}
	bw = *(*int32)(unsafe.Add(a, uint32(k)+8))
	bx = *(*int32)(unsafe.Add(a, uint32(k)+12))
	Fn8633(m, bw, bx)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	Q = as
	goto ac
ad:
	R = P
	goto ae
af:
	by = *(*int32)(unsafe.Add(a, uint32(k)+8))
	*(*int32)(unsafe.Add(a, uint32(l6))) = R
	*(*int32)(unsafe.Add(a, uint32(l6)+4)) = by
	m.G0 = k + 16
	goto aa
ag:
	aE = aC
	goto m
p:
	C = 72
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = aA
	aB = b + 48
	base.MemoryCopy(m, aB, b+120, C)
	base.MemoryCopy(m, T, aB, C)
	aC = au + 1
	aD = av + -72
	if aD != 0 {
		T = T + C
		U = U + C
		au = aC
		av = aD
		goto V
	}
	goto ag
W:
	B = Fn12723(m, 48)
	a = m.M
	if B == 0 {
		goto v
	}
	*(*int64)(unsafe.Add(a, uint32(B)+8)) = aL
	*(*int32)(unsafe.Add(a, uint32(B))) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = 3
	aA = 1
	goto p
o:
	bH = *(*int32)(unsafe.Add(a, uint32(b)+180))
	az = bH + V<<4
	*(*int64)(unsafe.Add(a, uint32(az)+8)) = aL
	*(*int32)(unsafe.Add(a, uint32(az))) = 2
	aA = V + 1
	goto p
X:
	X = ay
	goto Y
Z:
	bG = *(*int32)(unsafe.Add(a, uint32(l)+8))
	*(*int32)(unsafe.Add(a, uint32(s))) = X
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = bG
	m.G0 = l + 16
	goto o
}
func Fn10404(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32, l11 int32, l12 int32) {
	a := m.M
	var aM, b, aN, aO, aP, o, n, s, t, E, p, Z, aQ, u, g, aR int32
	var aa, aS, c, ab, v, aT, aU, aV, aW, w, aX, aY, aZ, f, h, ac int32
	var a0, a1, q, a2, F, ad, G, a3, a4, i, H, ae, a5, af, I, ag int32
	var a6, a7, a8, a9, ba, ah, x, bb, J, bc, bd, j, K, ai, be, aj int32
	var L, bf, bg, bh, bi, bj, e, ak, y, bk, N, bl, al, am, bm, z int32
	var bn, bo, bp, d, an, ao, bq, br, ap, r, bs, A, bt, k, O, aq int32
	var P, ar, bu, as, Q, R, bv, bw, bx, by, bz, S, at, bA, T, U int32
	var au, av, aw, V, bB, l, W, ax, bC, ay, X, bD, bE, bF, bG, bH int32
	var az, B, aA, C, aB, aC, aD, aE, aF, aG, aH, aI, Y, bI, D, aJ int32
	var bJ, bK, bL, bM, bN, bO, bP, bQ, bR, bS, bT, bU, aK, bV, bW, bX int64
	var bY, bZ, b0, b1, b2, b3, b4, b5, b6, b7, b8, b9, ca, cb, cc, cd int64
	var ce, cf, cg, ch, ci, cj, aL int64
	_ = bb
	aM = m.G0
	b = aM - 192
	m.G0 = b
	if l8 == 0 {
		goto e
	}
	aN = *(*int32)(unsafe.Add(a, uint32(l9)))
	aO = *(*int32)(unsafe.Add(a, uint32(l9)+12))
	aP = *(*int32)(unsafe.Add(a, uint32(l9)+16))
	o = b + 128
	n = *(*int32)(unsafe.Add(a, uint32(l3)))
	s = b + 176
	t = l7
	E = aO
	p = aP
q:
	Z = p + 1
	*(*int32)(unsafe.Add(a, uint32(l9)+16)) = Z
	aQ = *(*int32)(unsafe.Add(a, uint32(aN)))
	if aQ != -1 {
		q = E
		goto f
	}
	u = E + 1
	*(*int32)(unsafe.Add(a, uint32(l9)+12)) = u
	g = b + 120
	aR = *(*int32)(unsafe.Add(a, uint32(l9)+4))
	aa = 0
	aS = m.G0
	c = aS - 96
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aa
	ab = Fn597(m, aR, c+8)
	a = m.M
	if ab < aa {
		goto r
	}
	if ab != 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = 2
g:
	m.G0 = c + 96
	aY = *(*int32)(unsafe.Add(a, uint32(b)+120))
	switch aY {
	case 0:
		goto t
	default:
	case 2:
		q = u
		goto f
	}
	bR = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bU
	aZ = m.G0
	f = aZ - 32
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 40
	*(*int32)(unsafe.Add(a, uint32(f))) = 19766048
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 19763416
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = b + 48
	aK = 32
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = base.I64_extend_i32_u(int32(4626))<<(uint(aK)%64) | base.I64_extend_i32_u(f+8)
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = base.I64_extend_i32_u(int32(4606))<<(uint(aK)%64) | base.I64_extend_i32_u(f)
	Fn8594(m, 16780435, f+16, 19766088)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = b + 192
	return
e:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto a
b:
	aJ = t + 4
	if aJ != l7+l8<<2 {
		t = aJ
		E = D
		p = Z
		goto q
	}
	goto e
c:
	bI = *(*int32)(unsafe.Add(a, uint32(l6)+8))
	if bI == 0 {
		D = Y
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto a
h:
	aH = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aH {
		goto a
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aI
	if aI != 0 {
		goto a
	}
	Fn2144(m, h)
	a = m.M
	goto a
d:
	aF = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aF {
		goto i
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aG
	if aG != 0 {
		goto i
	}
	Fn2144(m, h)
	a = m.M
i:
	if l12 != 0 {
		Y = u
		goto c
	}
	D = u
	goto b
u:
	Fn9637(m, b+8)
	a = m.M
	goto d
v:
	Fn8571(m, 8, 48)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
w:
	Fn8571(m, 8, 48)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
x:
	br = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ap = *(*int32)(unsafe.Add(a, uint32(b)+16))
	r = *(*int32)(unsafe.Add(a, uint32(b)+20))
	bs = *(*int32)(unsafe.Add(a, uint32(l6)))
	A = *(*int32)(unsafe.Add(a, uint32(l6)+8))
	if uint32(r) <= uint32(bs-A) {
		goto y
	}
	bt = m.G0
	k = bt - 16
	m.G0 = k
	O = r + A
	if uint32(r) <= uint32(O) {
		goto z
	}
	aq = 0
	Fn8633(m, aq, aq)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
A:
	cf = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cj
	goto h
B:
	y = b + 120
	bk = *(*int32)(unsafe.Add(a, uint32(b)+12))
	N = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	bl = *(*int32)(unsafe.Add(a, uint32(l5)))
	if N != bl {
		goto C
	}
	Fn8791(m, l5)
	a = m.M
C:
	al = 1
	am = N + al
	*(*int32)(unsafe.Add(a, uint32(l5)+8)) = am
	bm = *(*int32)(unsafe.Add(a, uint32(l5)+4))
	*(*int32)(unsafe.Add(a, uint32(bm+N<<2))) = bk
	if l1 != al {
		goto D
	}
	if uint32(l2) < uint32(am) {
		goto E
	}
D:
	*(*int32)(unsafe.Add(a, uint32(y))) = -1
F:
	bq = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if bq == -1 {
		goto d
	}
	ca = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ce
	goto h
f:
	a2 = *(*int32)(unsafe.Add(a, uint32(t)))
	Fn10591(m, b+120, a2+8, 1, p, l4)
	a = m.M
	F = *(*int32)(unsafe.Add(a, uint32(b)+124))
	ad = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if ad == -1 {
		goto G
	}
	bV = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bY
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = F
	*(*int32)(unsafe.Add(a, uint32(l0))) = ad
	goto a
j:
	*(*int32)(unsafe.Add(a, uint32(g))) = 1
	w = c + 56
	bJ = *(*int64)(unsafe.Add(a, uint32(w)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(c)+12))
	*(*int64)(unsafe.Add(a, uint32(g)+4)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(w)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(c)+20))
	*(*int64)(unsafe.Add(a, uint32(g)+12)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(w)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(c)+28))
	*(*int64)(unsafe.Add(a, uint32(g)+20)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(w)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(c)+36))
	*(*int64)(unsafe.Add(a, uint32(g)+28)) = bQ
	aX = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int32)(unsafe.Add(a, uint32(g)+36)) = aX
	goto g
H:
	Fn8566(m, c+56)
	a = m.M
	goto j
I:
	Fn8565(m, c+56, v)
	a = m.M
	goto j
s:
	aW = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = aW
	*(*int32)(unsafe.Add(a, uint32(g))) = 0
	goto g
r:
	v = Fn4125(m)
	a = m.M
	if v == 0 {
		goto H
	}
	aT = *(*int32)(unsafe.Add(a, uint32(v)+4))
	aU = *(*int32)(unsafe.Add(a, _consts[46]))
	if aU == 2 {
		goto J
	}
	Fn8564(m, c+95)
	a = m.M
J:
	aV = *(*int32)(unsafe.Add(a, _consts[49]))
	if aT != aV {
		goto I
	}
	Fn8570(m, v)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
t:
	h = *(*int32)(unsafe.Add(a, uint32(b)+124))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	ac = 8
	a0 = *(*int32)(unsafe.Add(a, uint32(t)))
	Fn10267(m, b+ac, a0+ac, b+4, l4)
	a = m.M
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	switch a1 + 1 {
	case 0:
		goto B
	case 1:
		goto x
	default:
		goto A
	case 3:
		goto u
	}
G:
	if F == 0 {
		goto K
	}
	G = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	a3 = *(*int32)(unsafe.Add(a, uint32(l5)))
	if G != a3 {
		goto k
	}
	a4 = m.G0
	i = a4 - 16
	m.G0 = i
	H = 4
	ae = *(*int32)(unsafe.Add(a, uint32(l5)))
	a5 = *(*int32)(unsafe.Add(a, uint32(l5)+4))
	af = ae << 1
	if uint32(H) < uint32(af) {
		goto L
	}
	I = H
M:
	ag = 4
	Fn11412(m, i+H, ae, a5, I, ag, ag)
	a = m.M
	a6 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if a6 != 1 {
		goto N
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(i)+8))
	a8 = *(*int32)(unsafe.Add(a, uint32(i)+12))
	Fn8633(m, a7, a8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
K:
	ah = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ah {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = ah + 1
O:
	x = Fn12723(m, 48)
	a = m.M
	if x == 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = 2
	*(*int64)(unsafe.Add(a, uint32(x)+8)) = base.I64_extend_i32_u(p)
	bb = 0
	bZ = *(*int64)(unsafe.Add(a, _consts[67]))
	*(*int64)(unsafe.Add(a, uint32(o))) = bZ
	b0 = *(*int64)(unsafe.Add(a, _consts[68]))
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = b0
	b1 = *(*int64)(unsafe.Add(a, _consts[69]))
	*(*int64)(unsafe.Add(a, uint32(o)+16)) = b1
	b2 = *(*int64)(unsafe.Add(a, _consts[70]))
	*(*int64)(unsafe.Add(a, uint32(o)+24)) = b2
	b3 = *(*int64)(unsafe.Add(a, _consts[71]))
	*(*int64)(unsafe.Add(a, uint32(o)+32)) = b3
	J = *(*int32)(unsafe.Add(a, uint32(l6)+8))
	bc = *(*int32)(unsafe.Add(a, uint32(l6)))
	if J != bc {
		goto l
	}
	bd = m.G0
	j = bd - 16
	m.G0 = j
	K = 4
	ai = *(*int32)(unsafe.Add(a, uint32(l6)))
	be = *(*int32)(unsafe.Add(a, uint32(l6)+4))
	aj = ai << 1
	if uint32(K) < uint32(aj) {
		goto P
	}
	L = K
Q:
	Fn8635(m, j+K, ai, be, L, 8, 72)
	a = m.M
	bf = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if bf != 1 {
		goto R
	}
	bg = *(*int32)(unsafe.Add(a, uint32(j)+8))
	bh = *(*int32)(unsafe.Add(a, uint32(j)+12))
	Fn8633(m, bg, bh)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	*(*int32)(unsafe.Add(a, uint32(l5)+8)) = G + 1
	ba = *(*int32)(unsafe.Add(a, uint32(l5)+4))
	*(*int32)(unsafe.Add(a, uint32(ba+G<<2))) = F
	if l12 == 0 {
		D = q
		goto b
	}
	Y = q
	goto c
L:
	I = af
	goto M
N:
	a9 = *(*int32)(unsafe.Add(a, uint32(i)+8))
	*(*int32)(unsafe.Add(a, uint32(l5))) = I
	*(*int32)(unsafe.Add(a, uint32(l5)+4)) = a9
	m.G0 = i + 16
	goto k
l:
	bj = *(*int32)(unsafe.Add(a, uint32(l6)+4))
	e = bj + J*72
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(e))) = -1
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(e)+48)) = b9
	ak = 1
	*(*int32)(unsafe.Add(a, uint32(e)+64)) = ak
	*(*int32)(unsafe.Add(a, uint32(e)+60)) = x
	*(*int32)(unsafe.Add(a, uint32(e)+56)) = 3
	*(*int32)(unsafe.Add(a, uint32(l6)+8)) = J + ak
	if l12 != 0 {
		Y = q
		goto c
	}
	D = q
	goto b
P:
	L = aj
	goto Q
R:
	bi = *(*int32)(unsafe.Add(a, uint32(j)+8))
	*(*int32)(unsafe.Add(a, uint32(l6))) = L
	*(*int32)(unsafe.Add(a, uint32(l6)+4)) = bi
	m.G0 = j + 16
	goto l
E:
	z = Fn12722(m, 5)
	a = m.M
	if z == 0 {
		goto S
	}
	bn = 0
	bo = int32(*(*uint8)(unsafe.Add(a, _consts[72])))
	*(*uint8)(unsafe.Add(a, uint32(z)+4)) = uint8(bo)
	bp = *(*int32)(unsafe.Add(a, _consts[73]))
	*(*int32)(unsafe.Add(a, uint32(z))) = bp
	d = Fn12722(m, 72)
	a = m.M
	if d == bn {
		goto T
	}
	an = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < an {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = an + 1
U:
	ao = -1
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = ao
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = l2
	*(*int64)(unsafe.Add(a, uint32(d)+36)) = 5
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = z
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = 5
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = l11
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = l10
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = -2147483622
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(d))) = ao
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(y))) = 4294967296
	goto F
T:
	Fn8571(m, 8, 72)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
S:
	Fn8633(m, 1, 5)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	if br != 0 {
		Fn12726(m, ap)
		a = m.M
	}
	*(*int32)(unsafe.Add(a, uint32(l6)+8)) = aE
	goto d
n:
	at = 72
	bA = *(*int32)(unsafe.Add(a, uint32(l6)+4))
	aL = base.I64_extend_i32_u(p)
	T = bA + S*at
	U = ap
	au = S
	av = r * at
V:
	base.MemoryCopy(m, b+120, U, int32(72))
	aw = *(*int32)(unsafe.Add(a, uint32(b)+176))
	if aw == -1 {
		goto W
	}
	V = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if V != aw {
		goto o
	}
	bB = m.G0
	l = bB - 16
	m.G0 = l
	W = 4
	ax = *(*int32)(unsafe.Add(a, uint32(s)))
	bC = *(*int32)(unsafe.Add(a, uint32(s)+4))
	ay = ax << 1
	if uint32(W) < uint32(ay) {
		goto X
	}
	X = W
Y:
	Fn8635(m, l+W, ax, bC, X, 8, 16)
	a = m.M
	bD = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if bD != 1 {
		goto Z
	}
	bE = *(*int32)(unsafe.Add(a, uint32(l)+8))
	bF = *(*int32)(unsafe.Add(a, uint32(l)+12))
	Fn8633(m, bE, bF)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
y:
	if r == 0 {
		aE = A
		goto m
	}
	S = A
	goto n
aa:
	bz = *(*int32)(unsafe.Add(a, uint32(l6)+8))
	S = bz
	goto n
z:
	P = 4
	ar = *(*int32)(unsafe.Add(a, uint32(l6)))
	bu = *(*int32)(unsafe.Add(a, uint32(l6)+4))
	as = ar << 1
	if uint32(O) < uint32(as) {
		goto ab
	}
	Q = O
ac:
	if uint32(Q) < uint32(P) {
		goto ad
	}
	R = Q
ae:
	Fn8635(m, k+P, ar, bu, R, 8, 72)
	a = m.M
	bv = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if bv != 1 {
		goto af
	}
	bw = *(*int32)(unsafe.Add(a, uint32(k)+8))
	bx = *(*int32)(unsafe.Add(a, uint32(k)+12))
	Fn8633(m, bw, bx)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	Q = as
	goto ac
ad:
	R = P
	goto ae
af:
	by = *(*int32)(unsafe.Add(a, uint32(k)+8))
	*(*int32)(unsafe.Add(a, uint32(l6))) = R
	*(*int32)(unsafe.Add(a, uint32(l6)+4)) = by
	m.G0 = k + 16
	goto aa
ag:
	aE = aC
	goto m
p:
	C = 72
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = aA
	aB = b + 48
	base.MemoryCopy(m, aB, b+120, C)
	base.MemoryCopy(m, T, aB, C)
	aC = au + 1
	aD = av + -72
	if aD != 0 {
		T = T + C
		U = U + C
		au = aC
		av = aD
		goto V
	}
	goto ag
W:
	B = Fn12723(m, 48)
	a = m.M
	if B == 0 {
		goto v
	}
	*(*int64)(unsafe.Add(a, uint32(B)+8)) = aL
	*(*int32)(unsafe.Add(a, uint32(B))) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = 3
	aA = 1
	goto p
o:
	bH = *(*int32)(unsafe.Add(a, uint32(b)+180))
	az = bH + V<<4
	*(*int64)(unsafe.Add(a, uint32(az)+8)) = aL
	*(*int32)(unsafe.Add(a, uint32(az))) = 2
	aA = V + 1
	goto p
X:
	X = ay
	goto Y
Z:
	bG = *(*int32)(unsafe.Add(a, uint32(l)+8))
	*(*int32)(unsafe.Add(a, uint32(s))) = X
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = bG
	m.G0 = l + 16
	goto o
}
func Fn10405(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32, l11 int32, l12 int32) {
	a := m.M
	var aO, b, Y, Z, aP, aQ, aR, aS, l, k, q, r, f, B, n, aa int32
	var aT, s, ab, ac, aU, e, ad, ae, C, af, aV, aW, o, aX, D, ag int32
	var E, aY, aZ, g, F, ah, a0, ai, G, aj, a1, a2, a3, a4, a5, ak int32
	var t, a6, H, a7, a8, h, I, al, a9, am, J, ba, bb, bc, bd, be int32
	var d, an, u, bf, K, bg, ao, ap, bh, v, bi, bj, bk, c, aq, ar int32
	var bl, bm, as, p, bn, w, bo, i, L, at, N, au, bp, av, O, P int32
	var bq, br, bs, bt, bu, Q, aw, bv, R, S, ax, ay, az, T, bw, j int32
	var U, aA, bx, aB, V, by, bz, bA, bB, bC, aC, x, aD, y, aE, aF int32
	var aG, aH, aI, aJ, aK, aL, W, X, bD, z, A, aM int32
	var bE, bF, bG, bH, bI, bJ, bK, bL, bM, bN, bO, bP, bQ, bR, bS, bT int64
	var bU, bV, bW, bX, bY, bZ, b0, b1, b2, aN int64
	_ = a6
	aO = m.G0
	b = aO - 192
	m.G0 = b
	if l8 == 0 {
		goto e
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l9)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(l9)+12))
	aP = *(*int32)(unsafe.Add(a, uint32(l9)))
	aQ = *(*int32)(unsafe.Add(a, uint32(l9)+8))
	aR = *(*int32)(unsafe.Add(a, uint32(l9)+20))
	aS = *(*int32)(unsafe.Add(a, uint32(l9)+24))
	l = b + 128
	k = *(*int32)(unsafe.Add(a, uint32(l3)))
	q = b + 176
	r = l7
	f = aQ
	B = aR
	n = aS
n:
	aa = n + 1
	*(*int32)(unsafe.Add(a, uint32(l9)+24)) = aa
	aT = *(*int32)(unsafe.Add(a, uint32(aP)))
	if aT != -1 {
		o = B
		goto f
	}
	s = B + 1
	*(*int32)(unsafe.Add(a, uint32(l9)+20)) = s
	ab = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	if uint32(Z) < uint32(ab) {
		goto o
	}
	ac = ab
p:
	if uint32(ac) <= uint32(f) {
		o = s
		goto f
	}
	aU = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	e = *(*int32)(unsafe.Add(a, uint32(aU+f<<2)))
	ad = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ad {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = ad + 1
q:
	ae = 1
	C = f + ae
	*(*int32)(unsafe.Add(a, uint32(l9)+8)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = e
	af = 8
	aV = *(*int32)(unsafe.Add(a, uint32(r)))
	Fn10267(m, b+af, aV+af, b+4, l4)
	a = m.M
	aW = *(*int32)(unsafe.Add(a, uint32(b)+8))
	switch aW + ae {
	case 0:
		goto r
	case 1:
		goto s
	default:
	case 3:
		goto t
	}
	bY = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0))) = b2
u:
	aK = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aK {
		goto a
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aL
	if aL != 0 {
		goto a
	}
	Fn2144(m, e)
	a = m.M
a:
	m.G0 = b + 192
	return
e:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto a
b:
	aM = r + 4
	if aM != l7+l8<<2 {
		r = aM
		f = z
		B = A
		n = aa
		goto n
	}
	goto e
c:
	bD = *(*int32)(unsafe.Add(a, uint32(l6)+8))
	if bD == 0 {
		z = W
		A = X
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto a
d:
	aI = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aI {
		goto g
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aJ
	if aJ != 0 {
		goto g
	}
	Fn2144(m, e)
	a = m.M
g:
	if l12 != 0 {
		W = C
		X = s
		goto c
	}
	z = C
	A = s
	goto b
t:
	Fn9637(m, b+8)
	a = m.M
	goto d
v:
	Fn8571(m, 8, 48)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
w:
	Fn8571(m, 8, 48)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
s:
	bm = *(*int32)(unsafe.Add(a, uint32(b)+12))
	as = *(*int32)(unsafe.Add(a, uint32(b)+16))
	p = *(*int32)(unsafe.Add(a, uint32(b)+20))
	bn = *(*int32)(unsafe.Add(a, uint32(l6)))
	w = *(*int32)(unsafe.Add(a, uint32(l6)+8))
	if uint32(p) <= uint32(bn-w) {
		goto x
	}
	bo = m.G0
	i = bo - 16
	m.G0 = i
	L = p + w
	if uint32(p) <= uint32(L) {
		goto y
	}
	at = 0
	Fn8633(m, at, at)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
r:
	u = b + 120
	bf = *(*int32)(unsafe.Add(a, uint32(b)+12))
	K = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	bg = *(*int32)(unsafe.Add(a, uint32(l5)))
	if K != bg {
		goto z
	}
	Fn8791(m, l5)
	a = m.M
z:
	ao = 1
	ap = K + ao
	*(*int32)(unsafe.Add(a, uint32(l5)+8)) = ap
	bh = *(*int32)(unsafe.Add(a, uint32(l5)+4))
	*(*int32)(unsafe.Add(a, uint32(bh+K<<2))) = bf
	if l1 != ao {
		goto A
	}
	if uint32(l2) < uint32(ap) {
		goto B
	}
A:
	*(*int32)(unsafe.Add(a, uint32(u))) = -1
C:
	bl = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if bl == -1 {
		goto d
	}
	bT = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bX
	goto u
f:
	aX = *(*int32)(unsafe.Add(a, uint32(r)))
	Fn10591(m, b+120, aX+8, 1, n, l4)
	a = m.M
	D = *(*int32)(unsafe.Add(a, uint32(b)+124))
	ag = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if ag == -1 {
		goto D
	}
	bE = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bH
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(l0))) = ag
	goto a
o:
	ac = Z
	goto p
D:
	if D == 0 {
		goto E
	}
	E = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	aY = *(*int32)(unsafe.Add(a, uint32(l5)))
	if E != aY {
		goto h
	}
	aZ = m.G0
	g = aZ - 16
	m.G0 = g
	F = 4
	ah = *(*int32)(unsafe.Add(a, uint32(l5)))
	a0 = *(*int32)(unsafe.Add(a, uint32(l5)+4))
	ai = ah << 1
	if uint32(F) < uint32(ai) {
		goto F
	}
	G = F
G:
	aj = 4
	Fn11412(m, g+F, ah, a0, G, aj, aj)
	a = m.M
	a1 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if a1 != 1 {
		goto H
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	a3 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	Fn8633(m, a2, a3)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
E:
	ak = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ak {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = ak + 1
I:
	t = Fn12723(m, 48)
	a = m.M
	if t == 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = 2
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = base.I64_extend_i32_u(n)
	a6 = 0
	bI = *(*int64)(unsafe.Add(a, _consts[67]))
	*(*int64)(unsafe.Add(a, uint32(l))) = bI
	bJ = *(*int64)(unsafe.Add(a, _consts[68]))
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = bJ
	bK = *(*int64)(unsafe.Add(a, _consts[69]))
	*(*int64)(unsafe.Add(a, uint32(l)+16)) = bK
	bL = *(*int64)(unsafe.Add(a, _consts[70]))
	*(*int64)(unsafe.Add(a, uint32(l)+24)) = bL
	bM = *(*int64)(unsafe.Add(a, _consts[71]))
	*(*int64)(unsafe.Add(a, uint32(l)+32)) = bM
	H = *(*int32)(unsafe.Add(a, uint32(l6)+8))
	a7 = *(*int32)(unsafe.Add(a, uint32(l6)))
	if H != a7 {
		goto i
	}
	a8 = m.G0
	h = a8 - 16
	m.G0 = h
	I = 4
	al = *(*int32)(unsafe.Add(a, uint32(l6)))
	a9 = *(*int32)(unsafe.Add(a, uint32(l6)+4))
	am = al << 1
	if uint32(I) < uint32(am) {
		goto J
	}
	J = I
K:
	Fn8635(m, h+I, al, a9, J, 8, 72)
	a = m.M
	ba = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if ba != 1 {
		goto L
	}
	bb = *(*int32)(unsafe.Add(a, uint32(h)+8))
	bc = *(*int32)(unsafe.Add(a, uint32(h)+12))
	Fn8633(m, bb, bc)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	*(*int32)(unsafe.Add(a, uint32(l5)+8)) = E + 1
	a5 = *(*int32)(unsafe.Add(a, uint32(l5)+4))
	*(*int32)(unsafe.Add(a, uint32(a5+E<<2))) = D
	if l12 == 0 {
		z = f
		A = o
		goto b
	}
	W = f
	X = o
	goto c
F:
	G = ai
	goto G
H:
	a4 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(l5))) = G
	*(*int32)(unsafe.Add(a, uint32(l5)+4)) = a4
	m.G0 = g + 16
	goto h
i:
	be = *(*int32)(unsafe.Add(a, uint32(l6)+4))
	d = be + H*72
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(d))) = -1
	bN = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = bS
	an = 1
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = an
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = t
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = 3
	*(*int32)(unsafe.Add(a, uint32(l6)+8)) = H + an
	if l12 != 0 {
		W = f
		X = o
		goto c
	}
	z = f
	A = o
	goto b
J:
	J = am
	goto K
L:
	bd = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(l6))) = J
	*(*int32)(unsafe.Add(a, uint32(l6)+4)) = bd
	m.G0 = h + 16
	goto i
B:
	v = Fn12722(m, 5)
	a = m.M
	if v == 0 {
		goto M
	}
	bi = 0
	bj = int32(*(*uint8)(unsafe.Add(a, _consts[72])))
	*(*uint8)(unsafe.Add(a, uint32(v)+4)) = uint8(bj)
	bk = *(*int32)(unsafe.Add(a, _consts[73]))
	*(*int32)(unsafe.Add(a, uint32(v))) = bk
	c = Fn12722(m, 72)
	a = m.M
	if c == bi {
		goto N
	}
	aq = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aq {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = aq + 1
O:
	ar = -1
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = ar
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = l2
	*(*int64)(unsafe.Add(a, uint32(c)+36)) = 5
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = v
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 5
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = l11
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = l10
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = -2147483622
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(c))) = ar
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(u))) = 4294967296
	goto C
N:
	Fn8571(m, 8, 72)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
M:
	Fn8633(m, 1, 5)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	if bm != 0 {
		Fn12726(m, as)
		a = m.M
	}
	*(*int32)(unsafe.Add(a, uint32(l6)+8)) = aH
	goto d
k:
	aw = 72
	bv = *(*int32)(unsafe.Add(a, uint32(l6)+4))
	aN = base.I64_extend_i32_u(n)
	R = bv + Q*aw
	S = as
	ax = Q
	ay = p * aw
P:
	base.MemoryCopy(m, b+120, S, int32(72))
	az = *(*int32)(unsafe.Add(a, uint32(b)+176))
	if az == -1 {
		goto Q
	}
	T = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if T != az {
		goto l
	}
	bw = m.G0
	j = bw - 16
	m.G0 = j
	U = 4
	aA = *(*int32)(unsafe.Add(a, uint32(q)))
	bx = *(*int32)(unsafe.Add(a, uint32(q)+4))
	aB = aA << 1
	if uint32(U) < uint32(aB) {
		goto R
	}
	V = U
S:
	Fn8635(m, j+U, aA, bx, V, 8, 16)
	a = m.M
	by = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if by != 1 {
		goto T
	}
	bz = *(*int32)(unsafe.Add(a, uint32(j)+8))
	bA = *(*int32)(unsafe.Add(a, uint32(j)+12))
	Fn8633(m, bz, bA)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
x:
	if p == 0 {
		aH = w
		goto j
	}
	Q = w
	goto k
U:
	bu = *(*int32)(unsafe.Add(a, uint32(l6)+8))
	Q = bu
	goto k
y:
	N = 4
	au = *(*int32)(unsafe.Add(a, uint32(l6)))
	bp = *(*int32)(unsafe.Add(a, uint32(l6)+4))
	av = au << 1
	if uint32(L) < uint32(av) {
		goto V
	}
	O = L
W:
	if uint32(O) < uint32(N) {
		goto X
	}
	P = O
Y:
	Fn8635(m, i+N, au, bp, P, 8, 72)
	a = m.M
	bq = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if bq != 1 {
		goto Z
	}
	br = *(*int32)(unsafe.Add(a, uint32(i)+8))
	bs = *(*int32)(unsafe.Add(a, uint32(i)+12))
	Fn8633(m, br, bs)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
V:
	O = av
	goto W
X:
	P = N
	goto Y
Z:
	bt = *(*int32)(unsafe.Add(a, uint32(i)+8))
	*(*int32)(unsafe.Add(a, uint32(l6))) = P
	*(*int32)(unsafe.Add(a, uint32(l6)+4)) = bt
	m.G0 = i + 16
	goto U
aa:
	aH = aF
	goto j
m:
	y = 72
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = aD
	aE = b + 48
	base.MemoryCopy(m, aE, b+120, y)
	base.MemoryCopy(m, R, aE, y)
	aF = ax + 1
	aG = ay + -72
	if aG != 0 {
		R = R + y
		S = S + y
		ax = aF
		ay = aG
		goto P
	}
	goto aa
Q:
	x = Fn12723(m, 48)
	a = m.M
	if x == 0 {
		goto v
	}
	*(*int64)(unsafe.Add(a, uint32(x)+8)) = aN
	*(*int32)(unsafe.Add(a, uint32(x))) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = 3
	aD = 1
	goto m
l:
	bC = *(*int32)(unsafe.Add(a, uint32(b)+180))
	aC = bC + T<<4
	*(*int64)(unsafe.Add(a, uint32(aC)+8)) = aN
	*(*int32)(unsafe.Add(a, uint32(aC))) = 2
	aD = T + 1
	goto m
R:
	V = aB
	goto S
T:
	bB = *(*int32)(unsafe.Add(a, uint32(j)+8))
	*(*int32)(unsafe.Add(a, uint32(q))) = V
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = bB
	m.G0 = j + 16
	goto l
}
func Fn10484(m *base.Module, l0 int32) int32 {
	a := m.M
	var aK, b, F, aL, K, aM, aN, aO, aP, u, G, L, aQ, N, O, P int32
	var Q, R, S, aR, H, I, T, U, V, aS, W, q, f, aT, aU, X int32
	var v, aV, aW, aX, aY, h, Y, Z, aZ, a0, a1, a2, w, aa, a3, ab int32
	var c, a4, i, x, ac, ad, ae, af, r, j, a5, a6, ag, y, a7, a8 int32
	var a9, ba, k, ah, ai, bb, bc, bd, be, z, aj, bf, ak, d, bg, l int32
	var A, al, am, an, ao, ap, aq, s, B, bh, bi, ar, C, bj, bk, bl int32
	var bm, n, as, at, bn, bo, bp, bq, D, au, br, av, e, bs, o, E int32
	var aw, ax, ay, az, aA, aB, aC, g, bt, p, J, aD, bu, bv, bw, aE int32
	var aF, aG, bx, t, by, bz, aH, aI, bA, aJ int32
	var bB, bC, bD, bE, bF, bG, bH, bI, bJ, bK, bL, bM, bN, bO, bP, bQ int64
	var bR, bS, bT, bU, bV, bW, bX, bY, bZ, b0, b1, b2, b3, b4, b5, b6 int64
	var b7, b8, b9, ca, cb, cc, cd, ce, cf int64
	_ = aQ
	aK = m.G0
	b = aK - 176
	m.G0 = b
	F = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(F))) = 0
	aL = *(*int32)(unsafe.Add(a, uint32(F)+4))
	K = *(*int32)(unsafe.Add(a, uint32(F)+8))
	if K != 0 {
		goto q
	}
	Fn4734(m, 16956018, 17037819)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
r:
	aM = 0
	*(*int32)(unsafe.Add(a, _consts[47])) = aL
	aN = int32(*(*uint8)(unsafe.Add(a, _consts[48])))
	if aN == aM {
		goto s
	}
	aO = 0
	aP = m.G0
	u = aP - 16
	m.G0 = u
	G = int32(*(*uint8)(unsafe.Add(a, _consts[48])))
	if G == 1 {
		goto t
	}
	L = G
u:
	*(*uint8)(unsafe.Add(a, _consts[48])) = uint8(L)
	if G != 1 {
		goto d
	}
	aQ = 0
	N = int32(*(*uint8)(unsafe.Add(a, _consts[74])))
	O = 1
	*(*uint8)(unsafe.Add(a, _consts[74])) = uint8(O)
	*(*uint8)(unsafe.Add(a, uint32(u)+15)) = uint8(N)
	if N == O {
		goto v
	}
	P = 0
	Q = *(*int32)(unsafe.Add(a, _consts[75]))
	if Q == P {
		goto w
	}
	R = 0
	S = *(*int32)(unsafe.Add(a, _consts[76]))
	aR = *(*int32)(unsafe.Add(a, _consts[77]))
	*(*int64)(unsafe.Add(a, _consts[77])) = 17179869184
	*(*int32)(unsafe.Add(a, _consts[75])) = R
	*(*uint8)(unsafe.Add(a, _consts[74])) = uint8(R)
	H = P
x:
	I = *(*int32)(unsafe.Add(a, uint32(S+H)))
	T = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < T {
		goto e
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = U
	if U != 0 {
		goto e
	}
	Fn2144(m, I)
	a = m.M
e:
	V = H + 4
	if Q<<2 != V {
		H = V
		goto x
	}
	if aR == 0 {
		goto d
	}
	Fn12725(m, S)
	a = m.M
d:
	m.G0 = u + 16
s:
	W = 0
	q = Fn3050(m, 19581915, 4, 1, W, W)
	a = m.M
	if q == 0 {
		goto y
	}
	f = Fn4396(m, q)
	a = m.M
	if f != 0 {
		goto f
	}
	aT = 0
	aU = *(*int32)(unsafe.Add(a, _consts[0]))
	X = aU + 88
	v = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(X))) = aT
	if v == 0 {
		goto z
	}
	aV = *(*int32)(unsafe.Add(a, uint32(v)+4))
	aW = *(*int32)(unsafe.Add(a, _consts[46]))
	if aW == 2 {
		goto A
	}
	aX = 0
	aY = m.G0
	h = aY - 16
	m.G0 = h
	Y = *(*int32)(unsafe.Add(a, _consts[47]))
	*(*int32)(unsafe.Add(a, _consts[47])) = aX
	Z = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = Z
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = Y
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = b + 175
	aZ = *(*int32)(unsafe.Add(a, _consts[46]))
	if aZ != 2 {
		goto B
	}
	Fn4273(m, Z)
	a = m.M
	a0 = 0
	*(*int32)(unsafe.Add(a, _consts[47])) = Y
	a1 = int32(*(*uint8)(unsafe.Add(a, _consts[48])))
	if a1 == a0 {
		goto g
	}
	Fn8563(m)
	a = m.M
g:
	m.G0 = h + 16
A:
	a2 = *(*int32)(unsafe.Add(a, _consts[49]))
	if aV == a2 {
		goto C
	}
	w = b + 136
	aa = 0
	a3 = m.G0
	ab = 48
	c = a3 - ab
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = v
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(aa)
	*(*uint8)(unsafe.Add(a, uint32(c)+36)) = uint8(aa)
	a4 = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+47)) = uint8(a4)
	Fn11411(m, c+36, c+47)
	a = m.M
	bB = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(w)+24)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(w)+16)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(w))) = bE
	m.G0 = c + ab
	bF = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bI
f:
	ad = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ad {
		goto h
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ae
	if ae != 0 {
		goto h
	}
	Fn2144(m, q)
	a = m.M
h:
	if f != 0 {
		goto D
	}
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b))) = bM
b:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	cb = *(*int64)(unsafe.Add(a, uint32(g)))
	if cb == 0 {
		goto a
	}
	bt = *(*int32)(unsafe.Add(a, uint32(g)+24))
	if bt == 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(g)+32))
	J = *(*int32)(unsafe.Add(a, uint32(g)+28))
	if J == 0 {
		goto E
	}
	aD = *(*int32)(unsafe.Add(a, uint32(p)))
	if aD == 0 {
		goto F
	}
	m.T0[aD].(func(*base.Module, int32))(m, J)
	a = m.M
F:
	bu = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if bu != 0 {
		Fn12726(m, J)
		a = m.M
	}
a:
	*(*int64)(unsafe.Add(a, uint32(g))) = 1
	cc = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(g)+32)) = cf
	aJ = 0
G:
	m.G0 = b + 176
	return aJ
q:
	Fn4781(m, K)
	a = m.M
	goto r
t:
	L = aO
	goto u
w:
	aS = 0
	*(*uint8)(unsafe.Add(a, _consts[74])) = uint8(aS)
	goto d
v:
	Fn10203(m, u+15, 17063712, 20103702, 20103736)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
C:
	Fn8570(m, v)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
z:
	i = b + 32
	x = Fn12722(m, 8)
	a = m.M
	if x != 0 {
		goto H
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
B:
	Fn11406(m, h+4)
	a = m.M
	goto g
H:
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(x))) = 19765396
	ac = 0
	*(*uint8)(unsafe.Add(a, uint32(i)+28)) = uint8(ac)
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = x
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(ac)
	goto f
I:
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bx = *(*int32)(unsafe.Add(a, uint32(aG)))
	t = *(*int32)(unsafe.Add(a, uint32(bx)))
	if t == 0 {
		goto c
	}
	by = 0
	bz = *(*int32)(unsafe.Add(a, _consts[47]))
	if by < bz {
		goto J
	}
	Fn8601(m, t)
	a = m.M
c:
	bA = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = B
	aJ = 1
	goto G
D:
	af = 0
	r = Fn3050(m, 19581919, 8, 1, af, af)
	a = m.M
	if r == 0 {
		goto K
	}
	j = Fn2167(m, f, r)
	a = m.M
	if j != 0 {
		goto i
	}
	a5 = 0
	a6 = *(*int32)(unsafe.Add(a, _consts[0]))
	ag = a6 + 88
	y = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = a5
	if y == 0 {
		goto L
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(y)+4))
	a8 = *(*int32)(unsafe.Add(a, _consts[46]))
	if a8 == 2 {
		goto M
	}
	a9 = 0
	ba = m.G0
	k = ba - 16
	m.G0 = k
	ah = *(*int32)(unsafe.Add(a, _consts[47]))
	*(*int32)(unsafe.Add(a, _consts[47])) = a9
	ai = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = ai
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = ah
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = b + 175
	bb = *(*int32)(unsafe.Add(a, _consts[46]))
	if bb != 2 {
		goto N
	}
	Fn4273(m, ai)
	a = m.M
	bc = 0
	*(*int32)(unsafe.Add(a, _consts[47])) = ah
	bd = int32(*(*uint8)(unsafe.Add(a, _consts[48])))
	if bd == bc {
		goto j
	}
	Fn8563(m)
	a = m.M
j:
	m.G0 = k + 16
M:
	be = *(*int32)(unsafe.Add(a, _consts[49]))
	if a7 == be {
		goto O
	}
	z = b + 136
	aj = 0
	bf = m.G0
	ak = 48
	d = bf - ak
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = y
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(aj)
	*(*uint8)(unsafe.Add(a, uint32(d)+36)) = uint8(aj)
	bg = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+47)) = uint8(bg)
	Fn11411(m, d+36, d+47)
	a = m.M
	bN = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(z)+24)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(z)+16)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(z)+8)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(z))) = bQ
	m.G0 = d + ak
	bR = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bU
i:
	am = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < am {
		goto k
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = an
	if an != 0 {
		goto k
	}
	Fn2144(m, r)
	a = m.M
k:
	if j != 0 {
		goto P
	}
	bV = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b))) = bY
	ao = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ao {
		goto b
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ap
	if ap != 0 {
		goto b
	}
	Fn2144(m, f)
	a = m.M
	goto b
O:
	Fn8570(m, y)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
L:
	l = b + 64
	A = Fn12722(m, 8)
	a = m.M
	if A != 0 {
		goto Q
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
K:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
N:
	Fn11406(m, k+4)
	a = m.M
	goto j
Q:
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(A))) = 19765396
	al = 0
	*(*uint8)(unsafe.Add(a, uint32(l)+28)) = uint8(al)
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = A
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(al)
	goto i
P:
	aq = 0
	s = Fn3050(m, 19944189, 7, 1, aq, aq)
	a = m.M
	if s == 0 {
		goto R
	}
	B = Fn504(m, j, s)
	a = m.M
	if B != 0 {
		goto l
	}
	bh = 0
	bi = *(*int32)(unsafe.Add(a, _consts[0]))
	ar = bi + 88
	C = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = bh
	if C == 0 {
		goto S
	}
	bj = *(*int32)(unsafe.Add(a, uint32(C)+4))
	bk = *(*int32)(unsafe.Add(a, _consts[46]))
	if bk == 2 {
		goto T
	}
	bl = 0
	bm = m.G0
	n = bm - 16
	m.G0 = n
	as = *(*int32)(unsafe.Add(a, _consts[47]))
	*(*int32)(unsafe.Add(a, _consts[47])) = bl
	at = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = at
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = as
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = b + 175
	bn = *(*int32)(unsafe.Add(a, _consts[46]))
	if bn != 2 {
		goto U
	}
	Fn4273(m, at)
	a = m.M
	bo = 0
	*(*int32)(unsafe.Add(a, _consts[47])) = as
	bp = int32(*(*uint8)(unsafe.Add(a, _consts[48])))
	if bp == bo {
		goto m
	}
	Fn8563(m)
	a = m.M
m:
	m.G0 = n + 16
T:
	bq = *(*int32)(unsafe.Add(a, _consts[49]))
	if bj == bq {
		goto V
	}
	D = b + 136
	au = 0
	br = m.G0
	av = 48
	e = br - av
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = C
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+8)) = uint8(au)
	*(*uint8)(unsafe.Add(a, uint32(e)+36)) = uint8(au)
	bs = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+47)) = uint8(bs)
	Fn11411(m, e+36, e+47)
	a = m.M
	bZ = *(*int64)(unsafe.Add(a, uint32(e)+32))
	*(*int64)(unsafe.Add(a, uint32(D)+24)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(e)+24))
	*(*int64)(unsafe.Add(a, uint32(D)+16)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(D)+8)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(D))) = b2
	m.G0 = e + av
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = b6
l:
	ax = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ax {
		goto n
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ay
	if ay != 0 {
		goto n
	}
	Fn2144(m, s)
	a = m.M
n:
	if B != 0 {
		goto W
	}
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b))) = ca
W:
	az = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < az {
		goto o
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aA
	if aA != 0 {
		goto o
	}
	Fn2144(m, j)
	a = m.M
o:
	aB = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aB {
		goto p
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aC
	if aC != 0 {
		goto p
	}
	Fn2144(m, f)
	a = m.M
p:
	if B != 0 {
		goto I
	}
	goto b
V:
	Fn8570(m, C)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
S:
	o = b + 96
	E = Fn12722(m, 8)
	a = m.M
	if E != 0 {
		goto X
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
R:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
U:
	Fn11406(m, n+4)
	a = m.M
	goto m
X:
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(E))) = 19765396
	aw = 0
	*(*uint8)(unsafe.Add(a, uint32(o)+28)) = uint8(aw)
	*(*int32)(unsafe.Add(a, uint32(o)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = E
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(o))) = uint8(aw)
	goto l
E:
	bv = 0
	bw = *(*int32)(unsafe.Add(a, _consts[47]))
	if !(bv < bw) {
		Fn8601(m, p)
		a = m.M
		goto a
	}
	aE = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aE {
		goto a
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aF
	if aF != 0 {
		goto a
	}
	Fn2144(m, p)
	a = m.M
	goto a
J:
	aH = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aH {
		goto c
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aI
	if aI != 0 {
		goto c
	}
	Fn2144(m, t)
	a = m.M
	goto c
}
func Fn10550(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var at, bO, b, au, av, U, aw, s, bP, ax, V, t, W, ay, i, az int32
	var bQ, X, Y, Z, J, aA, aB, k, aC, u, v, bR, f, bS, w, aD int32
	var x, bT, aE, aa, K, aF, aG, aH, aI, aJ, aK, l, aL, bU, ab, aM int32
	var d, aN, aO, bV, bW, L, bX, N, O, ac, aP, j, aQ, bY, ad, ae int32
	var af, ag, aR, ah, aS, aT, bZ, ai, aU, b0, b1, c, b2, aV, aW, aX int32
	var aY, aj, aZ, a0, a1, P, a2, a3, y, a4, a5, z, ak, al, b3, b4 int32
	var b5, b6, a6, b7, am, a7, a8, b8, a9, ba, bb, n, bc, bd, A, B int32
	var b9, g, ca, C, be, D, cb, bf, an, Q, bg, bh, bi, bj, bk, bl int32
	var o, bm, cc, cd, E, F, ce, h, cf, G, bn, H, cg, bo, ao, R int32
	var bp, bq, br, bs, bt, bu, p, bv, ch, S, ci, cj, bw, bx, by, ck int32
	var ap, aq, ar, bz, bA, bB, bC, bD, cl, cm, cn, bE, q, co, cp, bF int32
	var cq, cr, bG, as, I, T, cs, ct, bH, bI, cu, cv, bJ, bK, bL, bM int32
	var cw, cx, e, cy, cz, r int32
	var cA, cB, cC, cD, cE, cF, cG, cH, cI, bN, cJ, cK, cL, cM, cN, cO int64
	var cP, cQ, cR, cS, cT, cU, cV, cW, cX, cY, cZ, c0, c1, c2, c3, c4 int64
	var c5, c6, c7 int64
	var c8 float64
	at = 0
	bO = m.G0
	b = bO - 544
	m.G0 = b
	*(*uint8)(unsafe.Add(a, uint32(l3)+37)) = uint8(at)
	au = *(*int32)(unsafe.Add(a, uint32(l2)))
	if au < at {
		goto m
	}
	av = 3
n:
	switch av + -5 {
	case 0:
		goto o
	case 1:
		goto p
	case 2:
		goto q
	default:
	}
	U = Fn12723(m, 72)
	a = m.M
	if U != 0 {
		goto r
	}
	Fn11121(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	base.Wasm_trap_unreachable()
	for {
	}
s:
	cz = m.G0
	r = cz - 16
	m.G0 = r
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = 17
	*(*int32)(unsafe.Add(a, uint32(r))) = 19579904
	Fn11408(m, b+512)
	a = m.M
	Fn4155(m, 0)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(r)
	Fn8594(m, 16963262, r+8, 19765732)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	m.G0 = b + 544
	return
d:
	cd = *(*int32)(unsafe.Add(a, uint32(b)+516))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = cd
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+508))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cQ
	E = b + 24
	F = b + 8
	ce = m.G0
	h = ce - 48
	m.G0 = h
	cf = *(*int32)(unsafe.Add(a, uint32(F)))
	if cf != 0 {
		goto t
	}
	G = *(*int32)(unsafe.Add(a, uint32(F)+4))
	bn = *(*int32)(unsafe.Add(a, uint32(F)+8))
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = bn
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = G
	H = *(*int32)(unsafe.Add(a, uint32(G)+16))
	if H != 0 {
		goto u
	}
	bu = 8
v:
	p = Fn12722(m, 20)
	a = m.M
	if p == 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = H
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = bu
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = H
	*(*int64)(unsafe.Add(a, uint32(p))) = 4294967297
	bv = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(G))) = bv + -1
	if bv != 1 {
		goto x
	}
	Fn9647(m, h+8)
	a = m.M
x:
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = bn
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(E))) = 0
y:
	m.G0 = h + 48
	S = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	if S != 0 {
		goto z
	}
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+33)))
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+32)))
	ap = ci
	aq = 2
	ar = cj
A:
	bz = *(*int32)(unsafe.Add(a, uint32(l1)))
	bA = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bB = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bC = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = bC
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = bB
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = bA
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = bz
	bD = b + 40 | 4
	base.MemoryCopy(m, b+292, bD, int32(196))
	*(*uint8)(unsafe.Add(a, uint32(b)+501)) = uint8(ap)
	*(*uint8)(unsafe.Add(a, uint32(b)+500)) = uint8(ar)
	cl = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = cl
	cU = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = cU
	cm = int32(*(*uint8)(unsafe.Add(a, _consts[61])))
	if cm == 3 {
		bF = 20513440
		goto B
	}
	cn = m.G0
	bE = 16
	q = cn - bE
	m.G0 = q
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = 19604416
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = 19619716
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = 0
	Fn8573(m, b+504, 20513400, 4898, 19579904, 17, q+4)
	a = m.M
	m.G0 = q + bE
	co = *(*int32)(unsafe.Add(a, uint32(b)+504))
	if co != 0 {
		goto s
	}
	cp = *(*int32)(unsafe.Add(a, uint32(b)+508))
	bF = cp
B:
	cq = *(*int32)(unsafe.Add(a, uint32(bF)))
	Fn8599(m, b+504, 20217688, cq)
	a = m.M
	cr = *(*int32)(unsafe.Add(a, uint32(b)+504))
	if cr == 0 {
		goto C
	}
	cV = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = cY
	bG = b + 272
	as = b + 492
	I = *(*int32)(unsafe.Add(a, uint32(bG)+216))
	if I == 0 {
		goto D
	}
	T = *(*int32)(unsafe.Add(a, uint32(as)))
	cs = 0
	ct = *(*int32)(unsafe.Add(a, _consts[47]))
	if cs < ct {
		goto E
	}
	Fn8601(m, I)
	a = m.M
f:
	cu = 0
	cv = *(*int32)(unsafe.Add(a, _consts[47]))
	if cu < cv {
		goto g
	}
	Fn8601(m, T)
	a = m.M
b:
	cw = *(*int32)(unsafe.Add(a, uint32(bG)+16))
	if cw == 2 {
		goto F
	}
	Fn10420(m, b+288)
	a = m.M
F:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+276)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+284)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+292)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+300)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = c6
	cx = *(*int32)(unsafe.Add(a, uint32(b)+304))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = cx
	goto c
G:
	bd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = bd
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = bd
	A = b + 504 | 4
	B = b + 272
	b9 = m.G0
	g = b9 - 48
	m.G0 = g
	ca = *(*int32)(unsafe.Add(a, uint32(B)))
	if ca != 0 {
		goto H
	}
	C = *(*int32)(unsafe.Add(a, uint32(B)+4))
	be = *(*int32)(unsafe.Add(a, uint32(B)+8))
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = be
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = C
	D = *(*int32)(unsafe.Add(a, uint32(C)+16))
	if D != 0 {
		goto I
	}
	bl = 8
J:
	o = Fn12722(m, 20)
	a = m.M
	if o == 0 {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = D
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = bl
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = D
	*(*int64)(unsafe.Add(a, uint32(o))) = 4294967297
	bm = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(C))) = bm + -1
	if bm != 1 {
		goto L
	}
	Fn9647(m, g+8)
	a = m.M
L:
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = be
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(A))) = 0
M:
	m.G0 = g + 48
	goto d
N:
	Fn11121(m, 20, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
O:
	Fn8571(m, 1, i)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
P:
	Fn8571(m, 8, ax)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	aU = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	b0 = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	b1 = m.G0
	c = b1 - 64
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aU
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aU + b0
	Fn10622(m, c+24, c+4)
	a = m.M
	b2 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if b2 != -1 {
		goto Q
	}
	aV = 0
	a9 = aV
	ba = 8
	bb = aV
R:
	n = Fn12722(m, 20)
	a = m.M
	if n == 0 {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = a9
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = ba
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = bb
	*(*int64)(unsafe.Add(a, uint32(n))) = 4294967297
	m.G0 = c + 64
	bc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+516)) = bc
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = bc
	goto d
r:
	d = b + 240
	aN = *(*int32)(unsafe.Add(a, uint32(l2)))
	if aN < 0 {
		goto T
	}
	aO = 3
U:
	switch aO {
	default:
	case 1:
		goto V
	case 2:
		goto W
	case 3:
		goto X
	case 4:
		goto Y
	case 5:
		goto Z
	case 6:
		goto aa
	case 7:
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = -2147483648
a:
	aT = b + 272
	Fn10560(m, aT, b+240)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = -1
	bZ = 0
	cE = *(*int64)(unsafe.Add(a, _consts[62]))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = cE
	cF = *(*int64)(unsafe.Add(a, _consts[63]))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = cF
	cG = *(*int64)(unsafe.Add(a, _consts[64]))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = cG
	cH = *(*int64)(unsafe.Add(a, _consts[65]))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = cH
	cI = *(*int64)(unsafe.Add(a, _consts[66]))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = cI
	base.MemoryCopy(m, U, aT, int32(72))
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = U
	ai = 1
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ai
	bN = *(*int64)(unsafe.Add(a, uint32(b)+508))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bN
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = ai
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = bN
	*(*int32)(unsafe.Add(a, uint32(l0))) = bZ
	goto c
p:
	ab = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	aM = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = aM + 1
	if 0 <= aM {
		goto G
	}
	goto e
q:
	aw = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	s = *(*int32)(unsafe.Add(a, uint32(aw)+16))
	if s != 0 {
		goto ac
	}
	aB = 8
ad:
	k = Fn12723(m, 20)
	a = m.M
	if k == 0 {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = s
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = aB
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = s
	*(*int64)(unsafe.Add(a, uint32(k))) = 4294967297
	aC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = aC
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = aC
	u = b + 504 | 4
	v = b + 272
	bR = m.G0
	f = bR - 48
	m.G0 = f
	bS = *(*int32)(unsafe.Add(a, uint32(v)))
	if bS != 0 {
		goto ae
	}
	w = *(*int32)(unsafe.Add(a, uint32(v)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(v)+8))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = aD
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = w
	x = *(*int32)(unsafe.Add(a, uint32(w)+16))
	if x != 0 {
		goto af
	}
	aK = 8
ag:
	l = Fn12722(m, 20)
	a = m.M
	if l == 0 {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = x
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = aK
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = x
	*(*int64)(unsafe.Add(a, uint32(l))) = 4294967297
	aL = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(w))) = aL + -1
	if aL != 1 {
		goto ai
	}
	Fn9647(m, f+8)
	a = m.M
ai:
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = aD
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(u))) = 0
aj:
	m.G0 = f + 48
	goto d
m:
	av = au ^ -2147483648
	goto n
ac:
	bP = *(*int32)(unsafe.Add(a, uint32(aw)+12))
	ax = s << 4
	V = Fn12723(m, ax)
	a = m.M
	if V == 0 {
		goto P
	}
	t = bP
	W = 0
	ay = s
ak:
	i = *(*int32)(unsafe.Add(a, uint32(t+8)))
	az = *(*int32)(unsafe.Add(a, uint32(t+4)))
	bQ = *(*int32)(unsafe.Add(a, uint32(t)))
	if bQ != -1 {
		goto al
	}
	Y = az
	Z = -1
h:
	J = V + W
	*(*int32)(unsafe.Add(a, uint32(J))) = -2147483643
	*(*int32)(unsafe.Add(a, uint32(J+12))) = i
	*(*int32)(unsafe.Add(a, uint32(J+8))) = Y
	*(*int32)(unsafe.Add(a, uint32(J+4))) = Z
	aA = ay + -1
	if aA != 0 {
		t = t + 32
		W = W + 16
		ay = aA
		goto ak
	}
	aB = V
	goto ad
al:
	if i == 0 {
		Y = 1
		Z = 0
		goto h
	}
	X = Fn12723(m, i)
	a = m.M
	if X == 0 {
		goto O
	}
	if i == 0 {
		goto am
	}
	base.MemoryCopy(m, X, az, i)
am:
	Y = X
	Z = i
	goto h
ah:
	Fn8571(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
an:
	Fn8633(m, 8, aE)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ae:
	bU = *(*int32)(unsafe.Add(a, uint32(v)+8))
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = bU
	cC = *(*int64)(unsafe.Add(a, uint32(v)))
	*(*int64)(unsafe.Add(a, uint32(u))) = cC
	goto aj
af:
	bT = *(*int32)(unsafe.Add(a, uint32(w)+12))
	aE = x << 4
	aa = Fn12722(m, aE)
	a = m.M
	if aa == 0 {
		goto an
	}
	K = 0
	aF = x
ao:
	aG = f + 32
	Fn10559(m, aG, bT+K)
	a = m.M
	aH = 16
	Fn10560(m, f+aH, aG)
	a = m.M
	aI = aa + K
	cA = *(*int64)(unsafe.Add(a, uint32(f)+24))
	*(*int64)(unsafe.Add(a, uint32(aI)+8)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(f)+16))
	*(*int64)(unsafe.Add(a, uint32(aI))) = cB
	aJ = aF + -1
	if aJ != 0 {
		K = K + aH
		aF = aJ
		goto ao
	}
	aK = aa
	goto ag
ap:
	*(*int32)(unsafe.Add(a, uint32(d))) = -2147483642
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = ag
	goto a
i:
	base.Wasm_trap_unreachable()
	for {
	}
aq:
	Fn8633(m, 1, j)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ar:
	Fn8633(m, 4, N)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	ah = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	aS = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = aS + 1
	if aS < 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = -2147483641
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = ah
	goto a
aa:
	ag = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	aR = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = aR + 1
	if 0 <= aR {
		goto ap
	}
	goto i
Z:
	aP = -1
	j = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	aQ = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	bY = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if bY != aP {
		goto as
	}
	ae = aQ
	af = aP
j:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = ae
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = af
	*(*int32)(unsafe.Add(a, uint32(d))) = -2147483643
	goto a
Y:
	*(*int32)(unsafe.Add(a, uint32(d))) = -2147483644
	c8 = *(*float64)(unsafe.Add(a, uint32(l2)+8))
	*(*float64)(unsafe.Add(a, uint32(d)+8)) = c8
	goto a
X:
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+12)))
	L = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if L != 0 {
		goto at
	}
	ac = 4
k:
	*(*uint8)(unsafe.Add(a, uint32(d)+12)) = uint8(bW)
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = L
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = ac
	*(*int32)(unsafe.Add(a, uint32(d))) = L
	goto a
W:
	*(*int32)(unsafe.Add(a, uint32(d))) = -2147483646
	cD = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = cD
	goto a
V:
	*(*int32)(unsafe.Add(a, uint32(d))) = -2147483647
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+4)))
	*(*uint8)(unsafe.Add(a, uint32(d)+4)) = uint8(bV)
	goto a
T:
	aO = aN ^ -2147483648
	goto U
at:
	bX = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	N = L << 2
	O = Fn12722(m, N)
	a = m.M
	if O == 0 {
		goto ar
	}
	if N == 0 {
		ac = O
		goto k
	}
	base.MemoryCopy(m, O, bX, N)
	ac = O
	goto k
as:
	if j == 0 {
		ae = 1
		af = 0
		goto j
	}
	ad = Fn12722(m, j)
	a = m.M
	if ad == 0 {
		goto aq
	}
	if j == 0 {
		goto au
	}
	base.MemoryCopy(m, ad, aQ, j)
au:
	ae = ad
	af = j
	goto j
S:
	Fn8571(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
av:
	Fn8633(m, 8, P)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	Fn8632(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	aW = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aX = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aY = aW - aX
	aj = int32(uint32(aY)>>2) + base.B2i32(aY&3 != 0)
	if 268435454 < uint32(aj) {
		goto l
	}
	aZ = 3
	if uint32(aZ) < uint32(aj) {
		goto aw
	}
	a0 = aZ
ax:
	a1 = a0 + 1
	P = a1 << 4
	if 2147483641 <= uint32(P) {
		goto l
	}
	a2 = 0
	if P == a2 {
		y = 8
		a4 = a2
		goto ay
	}
	a3 = Fn12722(m, P)
	a = m.M
	if a3 == 0 {
		goto av
	}
	y = a3
	a4 = a1
ay:
	cJ = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(y)+8)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(y))) = cK
	a5 = 1
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = a5
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = y
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = a4
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = aW
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = aX
	z = a5
	ak = 16
	al = y
az:
	Fn10622(m, c+48, c+40)
	a = m.M
	b3 = *(*int32)(unsafe.Add(a, uint32(c)+48))
	if b3 == -1 {
		goto aA
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if z != b4 {
		am = al
		goto aB
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(c)+44))
	b6 = *(*int32)(unsafe.Add(a, uint32(c)+40))
	a6 = b5 - b6
	Fn8631(m, c+12, z, int32(uint32(a6)>>2)+base.B2i32(a6&3 != 0)+1, 8, 16)
	a = m.M
	b7 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	am = b7
aB:
	a7 = am + ak
	cL = *(*int64)(unsafe.Add(a, uint32(c)+56))
	*(*int64)(unsafe.Add(a, uint32(a7)+8)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(c)+48))
	*(*int64)(unsafe.Add(a, uint32(a7))) = cM
	a8 = z + 1
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = a8
	z = a8
	ak = ak + 16
	al = am
	goto az
aw:
	a0 = aj
	goto ax
aA:
	b8 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	a9 = z
	ba = al
	bb = b8
	goto R
K:
	Fn8571(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aC:
	Fn8633(m, 8, bf)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
H:
	cc = *(*int32)(unsafe.Add(a, uint32(B)+8))
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = cc
	cP = *(*int64)(unsafe.Add(a, uint32(B)))
	*(*int64)(unsafe.Add(a, uint32(A))) = cP
	goto M
I:
	cb = *(*int32)(unsafe.Add(a, uint32(C)+12))
	bf = D << 4
	an = Fn12722(m, bf)
	a = m.M
	if an == 0 {
		goto aC
	}
	Q = 0
	bg = D
aD:
	bh = g + 32
	Fn10559(m, bh, cb+Q)
	a = m.M
	bi = 16
	Fn10560(m, g+bi, bh)
	a = m.M
	bj = an + Q
	cN = *(*int64)(unsafe.Add(a, uint32(g)+24))
	*(*int64)(unsafe.Add(a, uint32(bj)+8)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(g)+16))
	*(*int64)(unsafe.Add(a, uint32(bj))) = cO
	bk = bg + -1
	if bk != 0 {
		Q = Q + bi
		bg = bk
		goto aD
	}
	bl = an
	goto J
w:
	Fn8571(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aE:
	Fn8633(m, 8, bo)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
t:
	ch = *(*int32)(unsafe.Add(a, uint32(F)+8))
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = ch
	cT = *(*int64)(unsafe.Add(a, uint32(F)))
	*(*int64)(unsafe.Add(a, uint32(E))) = cT
	goto y
u:
	cg = *(*int32)(unsafe.Add(a, uint32(G)+12))
	bo = H << 4
	ao = Fn12722(m, bo)
	a = m.M
	if ao == 0 {
		goto aE
	}
	R = 0
	bp = H
aF:
	bq = h + 32
	Fn10559(m, bq, cg+R)
	a = m.M
	br = 16
	Fn10560(m, h+br, bq)
	a = m.M
	bs = ao + R
	cR = *(*int64)(unsafe.Add(a, uint32(h)+24))
	*(*int64)(unsafe.Add(a, uint32(bs)+8)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(h)+16))
	*(*int64)(unsafe.Add(a, uint32(bs))) = cS
	bt = bp + -1
	if bt != 0 {
		R = R + br
		bp = bt
		goto aF
	}
	bu = ao
	goto v
z:
	bw = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(S))) = bw + 1
	if bw < 0 {
		goto e
	}
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+32)))
	by = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+33)))
	Fn10418(m, b+40, 19579904, 17, S, l3, bx, by)
	a = m.M
	ck = *(*int32)(unsafe.Add(a, uint32(b)+40))
	ap = by
	aq = ck
	ar = bx
	goto A
C:
	e = *(*int32)(unsafe.Add(a, uint32(b)+508))
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = aq
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = bC
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = bB
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = bA
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = bz
	base.MemoryCopy(m, e+28, bD, int32(196))
	*(*int32)(unsafe.Add(a, uint32(e)+240)) = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+237)) = uint8(ap)
	*(*uint8)(unsafe.Add(a, uint32(e)+236)) = uint8(ar)
	cy = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(e)+232)) = cy
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(e)+224)) = c7
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = e
	goto c
D:
	bL = *(*int32)(unsafe.Add(a, uint32(as)))
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bM + -1
	if bM != 1 {
		goto b
	}
	Fn9647(m, as)
	a = m.M
	goto b
g:
	bJ = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bJ {
		goto b
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = bK
	if bK != 0 {
		goto b
	}
	Fn2144(m, T)
	a = m.M
	goto b
E:
	bH = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bH {
		goto g
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bI
	if bI != 0 {
		goto f
	}
	Fn2144(m, I)
	a = m.M
	goto f
}
func Fn10581(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var n, aj, ak, al, am, an, ao, ap, aq, ar, as, at, au, av, aw, ax int64
	var ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, h, e, K int64
	var aL, aM, aN, aO, aP, aQ int64
	var aR, b, L, N, aS, aT, o, aU, p, q, y, aV, aW, aX, aY, O int32
	var P, aZ, a0, a1, a2, z, Q, a3, R, S, a4, a5, r, A, a6, T int32
	var s, a7, B, a8, U, t, a9, C, V, ba, bb, W, u, X, Y, Z int32
	var bc, bd, be, bf, i, j, k, f, l, g, aa, ab, bg, D, c, ac int32
	var ad, bh, bi, v, bj, w, x, E, ae, d, af, bk, F, G, H, I int32
	var ag, J, ah, ai, bl int32
	var bm, bn float64
	_, _ = a9, bl
	n = 0
	aR = m.G0
	b = aR - 112
	m.G0 = b
	L = *(*int32)(unsafe.Add(a, uint32(l1)))
	if L < 0 {
		goto n
	}
	N = 3
o:
	switch N + -1 {
	case 0:
		goto p
	case 1:
		goto q
	case 2:
		goto r
	case 3:
		goto s
	case 4:
		goto t
	default:
	}
e:
	D = Fn12723(m, 72)
	a = m.M
	if D == 0 {
		goto u
	}
	c = b + 16
	ac = *(*int32)(unsafe.Add(a, uint32(l1)))
	if ac < 0 {
		goto v
	}
	ad = 3
w:
	switch ad {
	default:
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
	case 6:
		goto C
	case 7:
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = -2147483648
a:
	ai = b + 40
	Fn10560(m, ai, b+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = -1
	bl = 0
	aM = *(*int64)(unsafe.Add(a, _consts[78]))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aM
	aN = *(*int64)(unsafe.Add(a, _consts[79]))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aN
	aO = *(*int64)(unsafe.Add(a, _consts[80]))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aO
	aP = *(*int64)(unsafe.Add(a, _consts[81]))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aP
	aQ = *(*int64)(unsafe.Add(a, _consts[82]))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aQ
	base.MemoryCopy(m, D, ai, int32(72))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = D
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
b:
	m.G0 = b + 112
	return
u:
	Fn11121(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
E:
	bg = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+24)) = uint8(bg)
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = e
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto b
g:
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = K
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = aa
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = ab
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	goto b
c:
	if l == -1 {
		goto E
	}
	aa = f
	ab = g
	K = e
	goto g
d:
	if R < 1 {
		f = i
		l = j
		g = k
		e = h
		goto c
	}
	Fn12726(m, S)
	a = m.M
	f = i
	l = j
	g = k
	e = h
	goto c
f:
	i = Z
	j = X
	k = r
	h = n
	goto d
h:
	bf = *(*int32)(unsafe.Add(a, uint32(b)+28))
	Fn12726(m, bf)
	a = m.M
	goto f
F:
	Fn11121(m, 72, 8)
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
H:
	Fn8571(m, 4, p)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
t:
	if l2 != 0 {
		goto e
	}
	O = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	P = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	Fn10195(m, b+16, O, P)
	a = m.M
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if aZ != 1 {
		goto I
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	switch a2 + -1 {
	case 0, 1:
		goto J
	default:
	case 13:
		goto K
	}
i:
	Fn10196(m, b+4, O, P)
	a = m.M
	R = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if R == -2 {
		goto L
	}
	S = *(*int32)(unsafe.Add(a, uint32(b)+8))
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn10195(m, b+16, S, a4)
	a = m.M
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if a5 == 0 {
		goto M
	}
	r = Fn12723(m, 72)
	a = m.M
	if r != 0 {
		goto N
	}
	Fn11121(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
s:
	if l2 != 0 {
		goto e
	}
	bm = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	Fn10582(m, b+40, l1, bm)
	a = m.M
	aX = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if aX == -1 {
		goto O
	}
	al = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ap
	goto b
P:
	aW = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+24)) = uint8(aW)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = -2147483648
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	ak = int64(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = ak
	goto b
r:
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+12)))
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if o != 0 {
		goto Q
	}
	y = 4
j:
	aV = 2
	*(*uint8)(unsafe.Add(a, uint32(l0)+24)) = uint8(aV)
	*(*uint8)(unsafe.Add(a, uint32(l0)+20)) = uint8(aT)
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = o
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = y
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto b
q:
	aS = 2
	*(*uint8)(unsafe.Add(a, uint32(l0)+24)) = uint8(aS)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = -2147483648
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	aj = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = aj
	goto b
p:
	if l2 == 0 {
		goto P
	}
	goto e
n:
	N = L ^ -2147483648
	goto o
Q:
	aU = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	p = o << 2
	q = Fn12723(m, p)
	a = m.M
	if q == 0 {
		goto H
	}
	if p == 0 {
		y = q
		goto j
	}
	base.MemoryCopy(m, q, aU, p)
	y = q
	goto j
O:
	aq = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ar
	aY = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+24)) = uint8(aY)
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto b
N:
	bb = m.G0
	W = 16
	u = bb - W
	m.G0 = u
	Fn10559(m, u, l1)
	a = m.M
	Fn10560(m, b+40, u)
	a = m.M
	m.G0 = u + W
	X = 0
	aG = *(*int64)(unsafe.Add(a, _consts[83]))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aG
	aH = *(*int64)(unsafe.Add(a, _consts[84]))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aH
	aI = *(*int64)(unsafe.Add(a, _consts[85]))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aI
	aJ = *(*int64)(unsafe.Add(a, _consts[86]))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aJ
	aK = *(*int64)(unsafe.Add(a, _consts[87]))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aK
	Y = -1
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = Y
	base.MemoryCopy(m, r, b+40, int32(72))
	Z = 1
	bc = *(*int32)(unsafe.Add(a, uint32(b)+20))
	switch bc + Y {
	case 0:
		goto R
	case 1:
		goto S
	default:
		i = Z
		j = X
		k = r
		h = n
		goto d
	}
M:
	C = -1
	V = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if V == C {
		goto T
	}
	aE = *(*int64)(unsafe.Add(a, uint32(b)+32))
	ba = *(*int32)(unsafe.Add(a, uint32(b)+28))
	i = ba
	j = C
	k = V
	h = aE
	goto d
L:
	B = Fn12723(m, 72)
	a = m.M
	if B == 0 {
		goto F
	}
	a8 = m.G0
	U = 16
	t = a8 - U
	m.G0 = t
	Fn10559(m, t, l1)
	a = m.M
	Fn10560(m, b+40, t)
	a = m.M
	m.G0 = t + U
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = -1
	a9 = 0
	az = *(*int64)(unsafe.Add(a, _consts[83]))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = az
	aA = *(*int64)(unsafe.Add(a, _consts[84]))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aA
	aB = *(*int64)(unsafe.Add(a, _consts[85]))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aB
	aC = *(*int64)(unsafe.Add(a, _consts[86]))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aC
	aD = *(*int64)(unsafe.Add(a, _consts[87]))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aD
	base.MemoryCopy(m, B, b+40, int32(72))
	aa = 1
	ab = B
	K = n
	goto g
K:
	A = Fn12723(m, 72)
	a = m.M
	if A == 0 {
		goto G
	}
	a6 = m.G0
	T = 16
	s = a6 - T
	m.G0 = s
	Fn10559(m, s, l1)
	a = m.M
	Fn10560(m, b+40, s)
	a = m.M
	m.G0 = s + T
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = -1
	a7 = 0
	au = *(*int64)(unsafe.Add(a, _consts[88]))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = au
	av = *(*int64)(unsafe.Add(a, _consts[89]))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = av
	aw = *(*int64)(unsafe.Add(a, _consts[90]))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aw
	ax = *(*int64)(unsafe.Add(a, _consts[91]))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ax
	ay = *(*int64)(unsafe.Add(a, _consts[92]))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ay
	base.MemoryCopy(m, A, b+40, int32(72))
	f = 1
	l = a7
	g = A
	e = n
	goto c
J:
	if a1 == 0 {
		goto i
	}
	Fn12726(m, a0)
	a = m.M
	goto i
I:
	z = -1
	Q = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if Q != z {
		as = *(*int64)(unsafe.Add(a, uint32(b)+32))
		a3 = *(*int32)(unsafe.Add(a, uint32(b)+28))
		f = a3
		l = z
		g = Q
		e = as
		goto c
	}
	at = *(*int64)(unsafe.Add(a, uint32(b)+32))
	f = l1
	l = z
	g = -2147483648
	e = at
	goto c
T:
	aF = *(*int64)(unsafe.Add(a, uint32(b)+32))
	i = l1
	j = C
	k = -2147483648
	h = aF
	goto d
S:
	be = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if be != 0 {
		goto h
	}
	goto f
R:
	bd = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if bd == 0 {
		goto f
	}
	goto h
U:
	*(*int32)(unsafe.Add(a, uint32(c))) = -2147483642
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = I
	goto a
k:
	base.Wasm_trap_unreachable()
	for {
	}
V:
	Fn8633(m, 1, d)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
W:
	Fn8633(m, 4, w)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
D:
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(J))) = ah + 1
	if ah < 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = -2147483641
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = J
	goto a
C:
	I = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(I))) = ag + 1
	if 0 <= ag {
		goto U
	}
	goto k
B:
	ae = -1
	d = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	af = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bk = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if bk != ae {
		goto X
	}
	G = af
	H = ae
l:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = G
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = H
	*(*int32)(unsafe.Add(a, uint32(c))) = -2147483643
	goto a
A:
	*(*int32)(unsafe.Add(a, uint32(c))) = -2147483644
	bn = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = bn
	goto a
z:
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+12)))
	v = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if v != 0 {
		goto Y
	}
	E = 4
m:
	*(*uint8)(unsafe.Add(a, uint32(c)+12)) = uint8(bi)
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(c))) = v
	goto a
y:
	*(*int32)(unsafe.Add(a, uint32(c))) = -2147483646
	aL = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = aL
	goto a
x:
	*(*int32)(unsafe.Add(a, uint32(c))) = -2147483647
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	*(*uint8)(unsafe.Add(a, uint32(c)+4)) = uint8(bh)
	goto a
v:
	ad = ac ^ -2147483648
	goto w
Y:
	bj = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	w = v << 2
	x = Fn12722(m, w)
	a = m.M
	if x == 0 {
		goto W
	}
	if w == 0 {
		E = x
		goto m
	}
	base.MemoryCopy(m, x, bj, w)
	E = x
	goto m
X:
	if d == 0 {
		G = 1
		H = 0
		goto l
	}
	F = Fn12722(m, d)
	a = m.M
	if F == 0 {
		goto V
	}
	if d == 0 {
		goto Z
	}
	base.MemoryCopy(m, F, af, d)
Z:
	G = F
	H = d
	goto l
}
func Fn10626(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var cp, f, r, x, e, j, aj, ak, J, al, k, cq, s, cr, cs, am int32
	var an, ao, p, ap, y, aq, l, ct, cu, cv, K, ar, as, at, au, q int32
	var g, cw, t, av, L, N, aw, ax, ay, az, O, P, aA, aB, aC, cx int32
	var aD, cy, cz, aE, b, aF, cA, aG, Q, aH, R, S, aI, aJ, cB, z int32
	var aK, T, aL, cC, aM, U, aN, d, aO, V, W, aP, X, aQ, aR, aS int32
	var aT, aU, h, Y, cD, aV, Z, aW, cE, aX, cF, cG, aY, c, aZ, cH int32
	var aa, u, a0, ab, ac, a1, a2, cI, v, a3, cJ, a4, ad, a5, cK, cL int32
	var cM, a6, a7, a8, w, cN, i, cO int32
	var cP, cQ, a9, cR, ae, af, ag, cS, ba, bb, A, bc, cT, bd, cU, cV int64
	var cW, cX, be, bf, B, bg, bh, C, bi, n, bj, bk, D, bl, bm, bn int64
	var bo, E, bp, bq, br, bs, bt, bu, bv, bw, bx, by, bz, bA, bB, bC int64
	var bD, bE, bF, bG, cY, bH, cZ, bI, bJ, c0, bK, bL, bM, bN, bO, bP int64
	var bQ, c1, ah, ai, bR, c2, bS, c3, c4, c5, c6, bT, bU, F, bV, bW int64
	var G, bX, o, bY, bZ, H, b0, b1, b2, b3, I, b4, b5, b6, b7, b8 int64
	var b9, ca, cb, cc, cd, ce, cf, cg, ch, ci, cj, ck, cl, c7, cm, c8 int64
	var cn, co, c9 int64
	_ = cr
	cp = m.G0
	f = cp - 16
	m.G0 = f
	r = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	x = r + 1
	if x == 0 {
		goto e
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	j = e + 1
	aj = int32(uint32(j) >> 3)
	ak = aj * 7
	if uint32(e) < 8 {
		goto f
	}
	J = ak
g:
	if uint32(x) <= uint32(int32(uint32(J)>>1)) {
		goto h
	}
	al = J + 1
	if uint32(al) < uint32(x) {
		goto i
	}
	k = al
j:
	cq = m.G0
	s = cq - 16
	m.G0 = s
	if k != 0 {
		goto k
	}
	cr = 0
	cP = *(*int64)(unsafe.Add(a, _consts[93]))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = cP
	cQ = *(*int64)(unsafe.Add(a, _consts[94]))
	*(*int64)(unsafe.Add(a, uint32(f))) = cQ
l:
	m.G0 = s + 16
	q = *(*int32)(unsafe.Add(a, uint32(f)+4))
	g = *(*int32)(unsafe.Add(a, uint32(f)))
	if g == 0 {
		w = q
		goto a
	}
	cw = *(*int32)(unsafe.Add(a, uint32(f)+8))
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	if r == 0 {
		goto m
	}
	cR = *(*int64)(unsafe.Add(a, uint32(t)))
	ae = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	af = *(*int64)(unsafe.Add(a, uint32(l1)))
	av = r
	L = 0
	N = t
	ag = (cR ^ -1) & -9187201950435737472
n:
	if ag != 0 {
		P = L
		aA = N
		A = ag
		goto o
	}
	aw = L
	ax = N
p:
	ay = 8
	az = aw + ay
	O = ax + ay
	cS = *(*int64)(unsafe.Add(a, uint32(O)))
	ba = -9187201950435737472
	bb = cS & ba
	if bb == ba {
		aw = az
		ax = O
		goto p
	}
	P = az
	aA = O
	A = bb ^ -9187201950435737472
o:
	aB = int32(uint32(base.I32_wrap_i64(base.I64_ctz(A)))>>3) + P
	aC = *(*int32)(unsafe.Add(a, uint32(t-aB<<2+-4)))
	cx = *(*int32)(unsafe.Add(a, uint32(aC+4)))
	aD = 8
	cy = *(*int32)(unsafe.Add(a, uint32(aC+aD)))
	bc = 0
	cz = m.G0
	aE = 80
	b = cz - aE
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ae ^ 8387220255154660723
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ae ^ 7237128888997146477
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = af ^ 7816392313619706465
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = af ^ 8317987319222330741
	aF = b + aD
	Fn9718(m, aF, cx, cy)
	a = m.M
	cA = 255
	*(*uint8)(unsafe.Add(a, uint32(b)+79)) = uint8(cA)
	Fn9718(m, aF, b+79, 1)
	a = m.M
	cT = *(*int64)(unsafe.Add(a, uint32(b)+8))
	bd = *(*int64)(unsafe.Add(a, uint32(b)+24))
	cU = int64(*(*uint32)(unsafe.Add(a, uint32(b)+64)))
	cV = *(*int64)(unsafe.Add(a, uint32(b)+56))
	cW = *(*int64)(unsafe.Add(a, uint32(b)+32))
	cX = *(*int64)(unsafe.Add(a, uint32(b)+16))
	m.G0 = b + aE
	be = cV | cU<<56
	bf = cW ^ be
	B = 16
	bg = bf + cX
	bh = base.I64_rotl(bf, B) ^ bg
	C = 21
	bi = bd + cT
	n = 32
	bj = bh + base.I64_rotl(bi, n)
	bk = base.I64_rotl(bh, C) ^ bj
	D = 13
	bl = base.I64_rotl(bd, D) ^ bi
	bm = bg + bl
	bn = bk + (base.I64_rotl(bm, n) ^ 255)
	bo = base.I64_rotl(bk, B) ^ bn
	E = 17
	bp = bm ^ base.I64_rotl(bl, E)
	bq = bj ^ be + bp
	br = bo + base.I64_rotl(bq, n)
	bs = base.I64_rotl(bo, C) ^ br
	bt = bq ^ base.I64_rotl(bp, D)
	bu = bt + bn
	bv = bs + base.I64_rotl(bu, n)
	bw = base.I64_rotl(bs, B) ^ bv
	bx = bu ^ base.I64_rotl(bt, E)
	by = bx + br
	bz = bw + base.I64_rotl(by, n)
	bA = base.I64_rotl(bw, C) ^ bz
	bB = base.I64_rotl(bx, D) ^ by
	bC = bB + bv
	bD = bA + base.I64_rotl(bC, n)
	bE = base.I64_rotl(bB, E) ^ bC
	bF = base.I64_rotl(bE, D) ^ (bE + bz)
	bG = bF + bD
	aG = base.I32_wrap_i64(base.I64_rotl(base.I64_rotl(bA, B)^bD, C) ^ base.I64_rotl(bF, E) ^ base.I64_rotl(bG, n) ^ bG)
	Q = q & aG
	cY = *(*int64)(unsafe.Add(a, uint32(g+Q)))
	bH = cY & -9187201950435737472
	if bH != 0 {
		aI = Q
		bJ = bH
		goto q
	}
	aH = Q
	R = 8
r:
	S = (aH + R) & q
	cZ = *(*int64)(unsafe.Add(a, uint32(g+S)))
	bI = cZ & -9187201950435737472
	if bI == 0 {
		aH = S
		R = R + 8
		goto r
	}
	aI = S
	bJ = bI
q:
	aJ = (int32(uint32(base.I32_wrap_i64(base.I64_ctz(bJ)))>>3) + aI) & q
	cB = int32(*(*int8)(unsafe.Add(a, uint32(g+aJ))))
	if cB < 0 {
		z = aJ
		goto s
	}
	c0 = *(*int64)(unsafe.Add(a, uint32(g)))
	z = int32(uint32(base.I32_wrap_i64(base.I64_ctz(c0&-9187201950435737472))) >> 3)
s:
	aK = int32(uint32(aG) >> 25)
	*(*uint8)(unsafe.Add(a, uint32(g+z))) = uint8(aK)
	*(*uint8)(unsafe.Add(a, uint32(g+(z+-8)&q+8))) = uint8(aK)
	T = -1
	aL = 2
	cC = *(*int32)(unsafe.Add(a, uint32(t+(aB^T)<<(uint(aL)%32))))
	*(*int32)(unsafe.Add(a, uint32(g+(z^T)<<(uint(aL)%32)))) = cC
	aM = av + T
	if aM != 0 {
		av = aM
		L = P
		N = aA
		ag = (A + -1) & A
		goto n
	}
m:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(l0))) = g
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = cw - r
	U = -1
	if e == 0 {
		w = U
		goto a
	}
	aN = (e<<2 + 11) & -8
	if e+aN == -9 {
		w = U
		goto a
	}
	Fn12726(m, t-aN)
	a = m.M
	w = U
a:
	m.G0 = f + 16
	return w
e:
	cN = m.G0
	i = cN - 32
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = 57
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = 19643026
	cO = 1
	*(*uint16)(unsafe.Add(a, uint32(i)+28)) = uint16(cO)
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = 19643056
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = i + 12
	Fn11145(m, i+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	if j != 0 {
		goto t
	}
	a8 = 0
u:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = a8 - r
	w = -1
	goto a
f:
	J = e
	goto g
i:
	k = x
	goto j
k:
	if uint32(k) < 15 {
		goto v
	}
	if 536870911 < uint32(k) {
		goto w
	}
	cs = base.I32_div_u_s(k<<3, int32(7))
	p = int32(1) << (uint(32-base.I32_clz(cs+-1)) % 32)
x:
	a9 = base.I64_extend_i32_u(int32(4)) * base.I64_extend_i32_u(p)
	if base.I32_wrap_i64(int64(uint64(a9)>>32)) != 0 {
		goto b
	}
	ap = base.I32_wrap_i64(a9)
	if 4294967288 < uint32(ap) {
		goto b
	}
	y = p + 8
	aq = (ap + 7) & -8
	l = y + aq
	if uint32(l) < uint32(y) {
		goto b
	}
	if 2147483640 < uint32(l) {
		goto b
	}
	if l != 0 {
		goto y
	}
	ar = 8
z:
	as = ar + aq
	if y == 0 {
		goto A
	}
	base.MemoryFill(m, as, int32(255), y)
A:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 0
	at = p + -1
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = at
	*(*int32)(unsafe.Add(a, uint32(f))) = as
	if uint32(p) < 9 {
		goto B
	}
	au = int32(uint32(p)>>3) * 7
C:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = au
	goto l
b:
	Fn8594(m, 19643026, 57, 19643056)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
w:
	Fn8594(m, 19643026, 57, 19643056)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
v:
	am = 4
	an = 8
	if uint32(k) < uint32(am) {
		goto D
	}
	ao = k&an + an
E:
	p = ao
	goto x
D:
	ao = am
	goto E
y:
	if 7 < uint32(l) {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = 0
	ct = Fn12730(m, s+12, 8, l)
	a = m.M
	if ct != 0 {
		goto G
	}
	cu = *(*int32)(unsafe.Add(a, uint32(s)+12))
	K = cu
H:
	if K != 0 {
		ar = K
		goto z
	}
G:
	Fn8571(m, 8, l)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
F:
	cv = Fn12722(m, l)
	a = m.M
	K = cv
	goto H
B:
	au = at
	goto C
t:
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	aO = 0
	V = aj + base.B2i32(j&7 != aO)
	if V == 1 {
		aT = aO
		goto I
	}
	W = 0
	aP = V & 1073741822
J:
	X = d + W
	bK = *(*int64)(unsafe.Add(a, uint32(X)))
	bL = -1
	bM = 7
	bN = 72340172838076673
	bO = 9187201950435737471
	*(*int64)(unsafe.Add(a, uint32(X))) = int64(uint64(bK^bL)>>(uint(bM)%64))&bN + (bK | bO)
	aQ = X + 8
	bP = *(*int64)(unsafe.Add(a, uint32(aQ)))
	*(*int64)(unsafe.Add(a, uint32(aQ))) = int64(uint64(bP^bL)>>(uint(bM)%64))&bN + (bP | bO)
	aR = W + 16
	aS = aP + -2
	if aS != 0 {
		W = aR
		aP = aS
		goto J
	}
	if V&1 == 0 {
		goto K
	}
	aT = aR
I:
	aU = d + aT
	bQ = *(*int64)(unsafe.Add(a, uint32(aU)))
	*(*int64)(unsafe.Add(a, uint32(aU))) = int64(uint64(bQ^-1)>>7)&72340172838076673 + (bQ | 9187201950435737471)
K:
	if uint32(j) < 8 {
		goto L
	}
	c1 = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(d+j))) = c1
c:
	ah = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	ai = *(*int64)(unsafe.Add(a, uint32(l1)))
	h = 0
M:
	Y = d + h
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	if cD != 128 {
		goto d
	}
	aV = 2
	Z = d + (h^-1)<<(uint(aV)%32)
N:
	aW = *(*int32)(unsafe.Add(a, uint32(d-h<<(uint(aV)%32)+-4)))
	cE = *(*int32)(unsafe.Add(a, uint32(aW+4)))
	aX = 8
	cF = *(*int32)(unsafe.Add(a, uint32(aW+aX)))
	bR = 0
	cG = m.G0
	aY = 80
	c = cG - aY
	m.G0 = c
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = bR
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = bR
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = ah
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = ah ^ 8387220255154660723
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = ah ^ 7237128888997146477
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = ai
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = ai ^ 7816392313619706465
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = ai ^ 8317987319222330741
	aZ = c + aX
	Fn9718(m, aZ, cE, cF)
	a = m.M
	cH = 255
	*(*uint8)(unsafe.Add(a, uint32(c)+79)) = uint8(cH)
	Fn9718(m, aZ, c+79, 1)
	a = m.M
	c2 = *(*int64)(unsafe.Add(a, uint32(c)+8))
	bS = *(*int64)(unsafe.Add(a, uint32(c)+24))
	c3 = int64(*(*uint32)(unsafe.Add(a, uint32(c)+64)))
	c4 = *(*int64)(unsafe.Add(a, uint32(c)+56))
	c5 = *(*int64)(unsafe.Add(a, uint32(c)+32))
	c6 = *(*int64)(unsafe.Add(a, uint32(c)+16))
	m.G0 = c + aY
	bT = c4 | c3<<56
	bU = c5 ^ bT
	F = 16
	bV = bU + c6
	bW = base.I64_rotl(bU, F) ^ bV
	G = 21
	bX = bS + c2
	o = 32
	bY = bW + base.I64_rotl(bX, o)
	bZ = base.I64_rotl(bW, G) ^ bY
	H = 13
	b0 = base.I64_rotl(bS, H) ^ bX
	b1 = bV + b0
	b2 = bZ + (base.I64_rotl(b1, o) ^ 255)
	b3 = base.I64_rotl(bZ, F) ^ b2
	I = 17
	b4 = b1 ^ base.I64_rotl(b0, I)
	b5 = bY ^ bT + b4
	b6 = b3 + base.I64_rotl(b5, o)
	b7 = base.I64_rotl(b3, G) ^ b6
	b8 = b5 ^ base.I64_rotl(b4, H)
	b9 = b8 + b2
	ca = b7 + base.I64_rotl(b9, o)
	cb = base.I64_rotl(b7, F) ^ ca
	cc = b9 ^ base.I64_rotl(b8, I)
	cd = cc + b6
	ce = cb + base.I64_rotl(cd, o)
	cf = base.I64_rotl(cb, G) ^ ce
	cg = base.I64_rotl(cc, H) ^ cd
	ch = cg + ca
	ci = cf + base.I64_rotl(ch, o)
	cj = base.I64_rotl(cg, I) ^ ch
	ck = base.I64_rotl(cj, H) ^ (cj + ce)
	cl = ck + ci
	aa = base.I32_wrap_i64(base.I64_rotl(base.I64_rotl(cf, F)^ci, G) ^ base.I64_rotl(ck, I) ^ base.I64_rotl(cl, o) ^ cl)
	u = e & aa
	c7 = *(*int64)(unsafe.Add(a, uint32(d+u)))
	cm = c7 & -9187201950435737472
	if cm != 0 {
		a1 = u
		co = cm
		goto O
	}
	a0 = u
	ab = 8
P:
	ac = (a0 + ab) & e
	c8 = *(*int64)(unsafe.Add(a, uint32(d+ac)))
	cn = c8 & -9187201950435737472
	if cn == 0 {
		a0 = ac
		ab = ab + 8
		goto P
	}
	a1 = ac
	co = cn
O:
	a2 = (int32(uint32(base.I32_wrap_i64(base.I64_ctz(co)))>>3) + a1) & e
	cI = int32(*(*int8)(unsafe.Add(a, uint32(d+a2))))
	if cI < 0 {
		v = a2
		goto Q
	}
	c9 = *(*int64)(unsafe.Add(a, uint32(d)))
	v = int32(uint32(base.I32_wrap_i64(base.I64_ctz(c9&-9187201950435737472))) >> 3)
Q:
	if uint32((v-u^(h-u))&e) < 8 {
		goto R
	}
	a3 = d + v
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(a3))))
	a4 = int32(uint32(aa) >> 25)
	*(*uint8)(unsafe.Add(a, uint32(a3))) = uint8(a4)
	*(*uint8)(unsafe.Add(a, uint32(d+(v+-8)&e+8))) = uint8(a4)
	ad = d + (v^-1)<<2
	if cJ != 255 {
		goto S
	}
	a5 = 255
	*(*uint8)(unsafe.Add(a, uint32(Y))) = uint8(a5)
	*(*uint8)(unsafe.Add(a, uint32(d+e&(h+-8)+8))) = uint8(a5)
	cK = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = cK
d:
	if h != e {
		h = h + 1
		goto M
	}
	if uint32(e) < 8 {
		goto T
	}
	a7 = ak
U:
	a8 = a7
	goto u
L:
	if j == 0 {
		goto c
	}
	base.MemoryCopy(m, d+8, d, j)
	goto c
R:
	a6 = int32(uint32(aa) >> 25)
	*(*uint8)(unsafe.Add(a, uint32(Y))) = uint8(a6)
	*(*uint8)(unsafe.Add(a, uint32(d+e&(h+-8)+8))) = uint8(a6)
	goto d
S:
	cL = *(*int32)(unsafe.Add(a, uint32(Z)))
	cM = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = cM
	*(*int32)(unsafe.Add(a, uint32(ad))) = cL
	goto N
T:
	a7 = e
	goto U
}
func Fn10684(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var az, b, C, L, aA, aB, aC, aD, N, h, aE, aF, O, aG, aH, e int32
	var aI, aJ, P, Q, l, aK, aL, R, S, n, aM, aN, T, U, o, aO int32
	var aP, V, W, p, aQ, aR, X, Y, aS, D, Z, aT, aU, s, aa, aV int32
	var t, ab, aW, aX, ac, aY, aZ, a0, g, a1, ad, E, a2, a3, ae, u int32
	var a4, a5, a6, a7, i, af, ag, a8, a9, ba, bb, v, ah, bc, ai, c int32
	var bd, w, be, bf, aj, F, ak, x, G, al, H, I, am, bg, j, k int32
	var y, an, bh, J, z, ao, bi, bj, bk, ap, bl, bm, bn, q, bo, bp int32
	var aq, ar, A, bq, d, br, r, B, as, at, bs, bt, au, av, K, aw int32
	var ax, bu, f int32
	var bv, bw, bx, by, bz, bA, bB, bC, bD, bE, bF, bG, bH, bI, bJ, bK int64
	var bL, bM, bN, bO, bP, bQ, bR, bS, bT, ay int64
	az = m.G0
	b = az - 336
	m.G0 = b
	C = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	L = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(C))) = L + 1
	if L < 0 {
		goto t
	}
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+29)))
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+30)))
	Fn10418(m, b+8, 19579860, 17, C, l4, aA, aB)
	a = m.M
	aC = int32(*(*uint8)(unsafe.Add(a, _consts[95])))
	if aC == 3 {
		O = 20514816
		goto u
	}
	aD = m.G0
	N = 16
	h = aD - N
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 19605888
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = 19619716
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = 0
	Fn8573(m, b+216, 20514776, 4897, 19579860, 17, h+4)
	a = m.M
	m.G0 = h + N
	aE = *(*int32)(unsafe.Add(a, uint32(b)+216))
	if aE != 0 {
		goto v
	}
	aF = *(*int32)(unsafe.Add(a, uint32(b)+220))
	O = aF
u:
	aG = *(*int32)(unsafe.Add(a, uint32(O)))
	Fn8599(m, b+216, 20217688, aG)
	a = m.M
	aH = *(*int32)(unsafe.Add(a, uint32(b)+216))
	if aH == 0 {
		goto w
	}
	bv = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = by
	e = b + 8
	aI = *(*int32)(unsafe.Add(a, uint32(e)+152))
	if aI == 0 {
		goto x
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(e)+156))
	Fn12725(m, aJ)
	a = m.M
x:
	P = *(*int32)(unsafe.Add(a, uint32(e)+164))
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(P))) = Q + -1
	if Q != 1 {
		goto y
	}
	Fn9750(m, b+172)
	a = m.M
y:
	l = *(*int32)(unsafe.Add(a, uint32(e)+168))
	if l == 0 {
		goto a
	}
	aK = 0
	aL = *(*int32)(unsafe.Add(a, _consts[47]))
	if aK < aL {
		goto z
	}
	Fn8601(m, l)
	a = m.M
a:
	n = *(*int32)(unsafe.Add(a, uint32(e)+172))
	if n == 0 {
		goto b
	}
	aM = 0
	aN = *(*int32)(unsafe.Add(a, _consts[47]))
	if aM < aN {
		goto A
	}
	Fn8601(m, n)
	a = m.M
b:
	o = *(*int32)(unsafe.Add(a, uint32(e)+176))
	if o == 0 {
		goto c
	}
	aO = 0
	aP = *(*int32)(unsafe.Add(a, _consts[47]))
	if aO < aP {
		goto B
	}
	Fn8601(m, o)
	a = m.M
c:
	p = *(*int32)(unsafe.Add(a, uint32(e)+180))
	if p == 0 {
		goto d
	}
	aQ = 0
	aR = *(*int32)(unsafe.Add(a, _consts[47]))
	if aQ < aR {
		goto C
	}
	Fn8601(m, p)
	a = m.M
d:
	aS = *(*int32)(unsafe.Add(a, uint32(e)))
	if aS == 0 {
		goto e
	}
	D = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if D == 0 {
		goto e
	}
	Z = D << 3
	if Z+D == -17 {
		goto e
	}
	aT = *(*int32)(unsafe.Add(a, uint32(e)+8))
	Fn12725(m, aT-Z+-8)
	a = m.M
e:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	bz = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+220)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+228)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+236)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+244)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = bG
	aU = *(*int32)(unsafe.Add(a, uint32(b)+248))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = aU
f:
	m.G0 = b + 336
	return
D:
	bu = m.G0
	f = bu - 32
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 24
	*(*int32)(unsafe.Add(a, uint32(f))) = 19766285
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 19589496
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = b + 335
	ay = 32
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = base.I64_extend_i32_u(int32(4626))<<(uint(ay)%64) | base.I64_extend_i32_u(f+8)
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = base.I64_extend_i32_u(int32(4606))<<(uint(ay)%64) | base.I64_extend_i32_u(f)
	Fn8594(m, 16780435, f+16, 19580716)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	d = *(*int32)(unsafe.Add(a, uint32(b)+212))
	br = *(*int32)(unsafe.Add(a, uint32(d)+208))
	r = br
E:
	if r == -1 {
		goto D
	}
	B = *(*int32)(unsafe.Add(a, uint32(d)+208))
	if B == r {
		goto F
	}
	as = B
G:
	*(*int32)(unsafe.Add(a, uint32(d)+208)) = as
	if B != r {
		r = B
		goto E
	}
	at = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < at {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = at + 1
H:
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(d)+201)))
	*(*uint8)(unsafe.Add(a, uint32(l4)+38)) = uint8(bs)
	bT = *(*int64)(unsafe.Add(a, uint32(d)+152))
	*(*int64)(unsafe.Add(a, uint32(l4))) = bT
	bt = *(*int32)(unsafe.Add(a, uint32(d)+208))
	*(*int32)(unsafe.Add(a, uint32(d)+208)) = bt + -1
	au = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < au {
		goto m
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = av
	if av != 0 {
		goto m
	}
	Fn2144(m, d)
	a = m.M
m:
	K = *(*int32)(unsafe.Add(a, uint32(b)+212))
	aw = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < aw {
		goto f
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = ax
	if ax != 0 {
		goto f
	}
	Fn2144(m, K)
	a = m.M
	goto f
n:
	bq = *(*int32)(unsafe.Add(a, uint32(b)+220))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bq
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto l
I:
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = E
	goto n
o:
	bP = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bS
	Fn10727(m, l0, b+256, l2, l3)
	a = m.M
	goto l
g:
	aq = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aq {
		goto p
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ar
	if ar != 0 {
		goto p
	}
	Fn2144(m, g)
	a = m.M
p:
	if E != 0 {
		goto I
	}
	A = b + 296
	bL = *(*int64)(unsafe.Add(a, uint32(A)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(A)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(A)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(A)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bO
	goto o
h:
	z = *(*int32)(unsafe.Add(a, uint32(l4)+28))
	if z == 0 {
		goto q
	}
	ao = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ao {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = ao + 1
q:
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+13)))
	if -1 < l3 {
		goto J
	}
	bj = 0
	bk = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4116(m, bk, 16907809)
	a = m.M
	q = bj
i:
	if q == 0 {
		goto K
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+280)) = uint8(bi)
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = b + 212
	bo = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	Fn10594(m, b+216, bo, b+256)
	a = m.M
	bp = *(*int32)(unsafe.Add(a, uint32(b)+216))
	if bp == 0 {
		goto n
	}
	goto o
L:
	Fn8570(m, u)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
M:
	*(*int32)(unsafe.Add(a, uint32(I))) = am + 1
	bh = *(*int32)(unsafe.Add(a, uint32(H)))
	J = bh
	goto h
N:
	Fn8594(m, 19765812, 145, 19581392)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
O:
	k = b + 296
	y = Fn12722(m, 8)
	a = m.M
	if y != 0 {
		goto P
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
t:
	base.Wasm_trap_unreachable()
	for {
	}
v:
	bg = m.G0
	j = bg - 16
	m.G0 = j
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = 17
	*(*int32)(unsafe.Add(a, uint32(j))) = 19579860
	Fn11408(m, b+224)
	a = m.M
	Fn4155(m, 0)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(j)
	Fn8594(m, 16963262, j+8, 19765732)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
w:
	s = *(*int32)(unsafe.Add(a, uint32(b)+220))
	aa = 8
	base.MemoryCopy(m, s+aa, b+aa, int32(200))
	*(*int32)(unsafe.Add(a, uint32(s)+208)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = s
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+28)))
	if aV != 1 {
		goto R
	}
	t = *(*int32)(unsafe.Add(a, uint32(l4)+24))
	if t == 0 {
		goto S
	}
	ab = *(*int32)(unsafe.Add(a, uint32(t)))
	if ab < 1073741824 {
		F = t
		ak = ab
		goto r
	}
	x = t
j:
	G = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	al = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < al {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = al + 1
T:
	H = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if H != 0 {
		goto U
	}
	J = 0
	goto h
z:
	R = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < R {
		goto a
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = S
	if S != 0 {
		goto a
	}
	Fn2144(m, l)
	a = m.M
	goto a
A:
	T = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < T {
		goto b
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = U
	if U != 0 {
		goto b
	}
	Fn2144(m, n)
	a = m.M
	goto b
B:
	V = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < V {
		goto c
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = W
	if W != 0 {
		goto c
	}
	Fn2144(m, o)
	a = m.M
	goto c
C:
	X = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < X {
		goto d
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = Y
	if Y != 0 {
		goto d
	}
	Fn2144(m, p)
	a = m.M
	goto d
r:
	*(*int32)(unsafe.Add(a, uint32(F))) = ak + 1
	x = F
	goto j
S:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if w != 0 {
		goto V
	}
	x = 0
	goto j
R:
	if -1 < l3 {
		goto W
	}
	aW = 0
	aX = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4116(m, aX, 16907809)
	a = m.M
	g = aW
k:
	if g == 0 {
		goto Q
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = g
	ad = 0
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = ad
	E = Fn859(m, a1, b+220, -2147483646, ad)
	a = m.M
	if E != 0 {
		goto g
	}
	a2 = 0
	a3 = *(*int32)(unsafe.Add(a, _consts[0]))
	ae = a3 + 88
	u = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = a2
	if u == 0 {
		goto O
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(u)+4))
	a5 = *(*int32)(unsafe.Add(a, _consts[46]))
	if a5 == 2 {
		goto X
	}
	a6 = 0
	a7 = m.G0
	i = a7 - 16
	m.G0 = i
	af = *(*int32)(unsafe.Add(a, _consts[47]))
	*(*int32)(unsafe.Add(a, _consts[47])) = a6
	ag = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = ag
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = af
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = b + 335
	a8 = *(*int32)(unsafe.Add(a, _consts[46]))
	if a8 != 2 {
		goto Y
	}
	Fn4273(m, ag)
	a = m.M
	a9 = 0
	*(*int32)(unsafe.Add(a, _consts[47])) = af
	ba = int32(*(*uint8)(unsafe.Add(a, _consts[48])))
	if ba == a9 {
		goto s
	}
	Fn8563(m)
	a = m.M
s:
	m.G0 = i + 16
X:
	bb = *(*int32)(unsafe.Add(a, _consts[49]))
	if a4 == bb {
		goto L
	}
	v = b + 296
	ah = 0
	bc = m.G0
	ai = 48
	c = bc - ai
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = u
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(ah)
	*(*uint8)(unsafe.Add(a, uint32(c)+36)) = uint8(ah)
	bd = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+47)) = uint8(bd)
	Fn11411(m, c+36, c+47)
	a = m.M
	bH = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(v)+24)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(v)+16)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(v)+8)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(v))) = bK
	m.G0 = c + ai
	goto g
W:
	if l2 != 0 {
		ac = 0
		aY = Fn3050(m, l2, l3, 1, ac, ac)
		a = m.M
		g = aY
		goto k
	}
	if l3 == 0 {
		g = 20275416
		goto k
	}
	aZ = 0
	a0 = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4116(m, a0, 16907861)
	a = m.M
	g = aZ
	goto k
Y:
	Fn11406(m, i+4)
	a = m.M
	goto s
V:
	be = 0
	bf = *(*int32)(unsafe.Add(a, _consts[47]))
	if bf <= be {
		goto N
	}
	aj = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aj {
		x = w
		goto j
	}
	F = w
	ak = aj
	goto r
U:
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	am = *(*int32)(unsafe.Add(a, uint32(I)))
	if am < 1073741824 {
		goto M
	}
	J = I
	goto h
P:
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(y))) = 19765396
	an = 0
	*(*uint8)(unsafe.Add(a, uint32(k)+28)) = uint8(an)
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = y
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(k))) = uint8(an)
	goto g
K:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
J:
	if l2 != 0 {
		ap = 0
		bl = Fn3050(m, l2, l3, 1, ap, ap)
		a = m.M
		q = bl
		goto i
	}
	if l3 == 0 {
		q = 20275416
		goto i
	}
	bm = 0
	bn = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4116(m, bn, 16907861)
	a = m.M
	q = bm
	goto i
F:
	as = r + 1
	goto G
}
func Fn10863(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var ax, b, A, J, ay, az, aA, aB, K, g, aC, aD, L, aE, aF, e int32
	var aG, aH, N, O, k, aI, aJ, P, Q, l, aK, aL, R, S, n, aM int32
	var aN, T, U, o, aO, aP, V, W, aQ, B, X, aR, aS, q, Y, aT int32
	var Z, aU, aa, C, aV, aW, ab, r, aX, aY, aZ, a0, h, ac, ad, a1 int32
	var a2, a3, a4, s, ae, a5, af, c, a6, t, ag, u, a7, a8, ah, D int32
	var ai, v, E, aj, F, G, ak, a9, i, j, w, al, ba, H, x, am int32
	var bb, an, bc, bd, ao, ap, y, be, d, bf, p, z, aq, ar, bg, bh int32
	var as, at, I, au, av, bi, f int32
	var bj, bk, bl, bm, bn, bo, bp, bq, br, bs, bt, bu, bv, bw, bx, by int64
	var bz, bA, bB, bC, bD, bE, bF, bG, bH, aw int64
	ax = m.G0
	b = ax - 336
	m.G0 = b
	A = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	J = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(A))) = J + 1
	if J < 0 {
		goto r
	}
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+29)))
	az = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+30)))
	Fn10418(m, b+8, 19579860, 17, A, l3, ay, az)
	a = m.M
	aA = int32(*(*uint8)(unsafe.Add(a, _consts[95])))
	if aA == 3 {
		L = 20514816
		goto s
	}
	aB = m.G0
	K = 16
	g = aB - K
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 19605888
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = 19619716
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = 0
	Fn8573(m, b+216, 20514776, 4897, 19579860, 17, g+4)
	a = m.M
	m.G0 = g + K
	aC = *(*int32)(unsafe.Add(a, uint32(b)+216))
	if aC != 0 {
		goto t
	}
	aD = *(*int32)(unsafe.Add(a, uint32(b)+220))
	L = aD
s:
	aE = *(*int32)(unsafe.Add(a, uint32(L)))
	Fn8599(m, b+216, 20217688, aE)
	a = m.M
	aF = *(*int32)(unsafe.Add(a, uint32(b)+216))
	if aF == 0 {
		goto u
	}
	bj = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bm
	e = b + 8
	aG = *(*int32)(unsafe.Add(a, uint32(e)+152))
	if aG == 0 {
		goto v
	}
	aH = *(*int32)(unsafe.Add(a, uint32(e)+156))
	Fn12725(m, aH)
	a = m.M
v:
	N = *(*int32)(unsafe.Add(a, uint32(e)+164))
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(N))) = O + -1
	if O != 1 {
		goto w
	}
	Fn9750(m, b+172)
	a = m.M
w:
	k = *(*int32)(unsafe.Add(a, uint32(e)+168))
	if k == 0 {
		goto a
	}
	aI = 0
	aJ = *(*int32)(unsafe.Add(a, _consts[47]))
	if aI < aJ {
		goto x
	}
	Fn8601(m, k)
	a = m.M
a:
	l = *(*int32)(unsafe.Add(a, uint32(e)+172))
	if l == 0 {
		goto b
	}
	aK = 0
	aL = *(*int32)(unsafe.Add(a, _consts[47]))
	if aK < aL {
		goto y
	}
	Fn8601(m, l)
	a = m.M
b:
	n = *(*int32)(unsafe.Add(a, uint32(e)+176))
	if n == 0 {
		goto c
	}
	aM = 0
	aN = *(*int32)(unsafe.Add(a, _consts[47]))
	if aM < aN {
		goto z
	}
	Fn8601(m, n)
	a = m.M
c:
	o = *(*int32)(unsafe.Add(a, uint32(e)+180))
	if o == 0 {
		goto d
	}
	aO = 0
	aP = *(*int32)(unsafe.Add(a, _consts[47]))
	if aO < aP {
		goto A
	}
	Fn8601(m, o)
	a = m.M
d:
	aQ = *(*int32)(unsafe.Add(a, uint32(e)))
	if aQ == 0 {
		goto e
	}
	B = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if B == 0 {
		goto e
	}
	X = B << 3
	if X+B == -17 {
		goto e
	}
	aR = *(*int32)(unsafe.Add(a, uint32(e)+8))
	Fn12725(m, aR-X+-8)
	a = m.M
e:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	bn = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+220)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+228)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+236)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+244)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = bu
	aS = *(*int32)(unsafe.Add(a, uint32(b)+248))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = aS
f:
	m.G0 = b + 336
	return
B:
	bi = m.G0
	f = bi - 32
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 24
	*(*int32)(unsafe.Add(a, uint32(f))) = 19766285
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 19589496
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = b + 335
	aw = 32
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = base.I64_extend_i32_u(int32(4626))<<(uint(aw)%64) | base.I64_extend_i32_u(f+8)
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = base.I64_extend_i32_u(int32(4606))<<(uint(aw)%64) | base.I64_extend_i32_u(f)
	Fn8594(m, 16780435, f+16, 19580716)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	d = *(*int32)(unsafe.Add(a, uint32(b)+212))
	bf = *(*int32)(unsafe.Add(a, uint32(d)+208))
	p = bf
C:
	if p == -1 {
		goto B
	}
	z = *(*int32)(unsafe.Add(a, uint32(d)+208))
	if z == p {
		goto D
	}
	aq = z
E:
	*(*int32)(unsafe.Add(a, uint32(d)+208)) = aq
	if z != p {
		p = z
		goto C
	}
	ar = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ar {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ar + 1
F:
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(d)+201)))
	*(*uint8)(unsafe.Add(a, uint32(l3)+38)) = uint8(bg)
	bH = *(*int64)(unsafe.Add(a, uint32(d)+152))
	*(*int64)(unsafe.Add(a, uint32(l3))) = bH
	bh = *(*int32)(unsafe.Add(a, uint32(d)+208))
	*(*int32)(unsafe.Add(a, uint32(d)+208)) = bh + -1
	as = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < as {
		goto k
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = at
	if at != 0 {
		goto k
	}
	Fn2144(m, d)
	a = m.M
k:
	I = *(*int32)(unsafe.Add(a, uint32(b)+212))
	au = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < au {
		goto f
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = av
	if av != 0 {
		goto f
	}
	Fn2144(m, I)
	a = m.M
	goto f
l:
	be = *(*int32)(unsafe.Add(a, uint32(b)+220))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = be
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto j
G:
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = C
	goto l
m:
	bD = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bG
	Fn10417(m, l0, b+256, l2)
	a = m.M
	goto j
g:
	ao = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < ao {
		goto n
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(l2))) = ap
	if ap != 0 {
		goto n
	}
	Fn2144(m, l2)
	a = m.M
n:
	if C != 0 {
		goto G
	}
	y = b + 296
	bz = *(*int64)(unsafe.Add(a, uint32(y)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(y)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(y)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(y)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bC
	goto m
h:
	x = *(*int32)(unsafe.Add(a, uint32(l3)+28))
	if x == 0 {
		goto o
	}
	am = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < am {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = am + 1
o:
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+13)))
	an = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < an {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = an + 1
H:
	*(*uint8)(unsafe.Add(a, uint32(b)+280)) = uint8(bb)
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = b + 212
	bc = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	Fn10594(m, b+216, bc, b+256)
	a = m.M
	bd = *(*int32)(unsafe.Add(a, uint32(b)+216))
	if bd == 0 {
		goto l
	}
	goto m
I:
	Fn8570(m, r)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
J:
	*(*int32)(unsafe.Add(a, uint32(G))) = ak + 1
	ba = *(*int32)(unsafe.Add(a, uint32(F)))
	H = ba
	goto h
K:
	Fn8594(m, 19765812, 145, 19581392)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
L:
	j = b + 296
	w = Fn12722(m, 8)
	a = m.M
	if w != 0 {
		goto M
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
r:
	base.Wasm_trap_unreachable()
	for {
	}
t:
	a9 = m.G0
	i = a9 - 16
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = 17
	*(*int32)(unsafe.Add(a, uint32(i))) = 19579860
	Fn11408(m, b+224)
	a = m.M
	Fn4155(m, 0)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(i)
	Fn8594(m, 16963262, i+8, 19765732)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
u:
	q = *(*int32)(unsafe.Add(a, uint32(b)+220))
	Y = 8
	base.MemoryCopy(m, q+Y, b+Y, int32(200))
	*(*int32)(unsafe.Add(a, uint32(q)+208)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = q
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+28)))
	if aT != 0 {
		goto N
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < Z {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = Z + 1
O:
	aU = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = l2
	aa = 0
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = aa
	C = Fn859(m, aU, b+220, -2147483646, aa)
	a = m.M
	if C != 0 {
		goto g
	}
	aV = 0
	aW = *(*int32)(unsafe.Add(a, _consts[0]))
	ab = aW + 88
	r = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = aV
	if r == 0 {
		goto L
	}
	aX = *(*int32)(unsafe.Add(a, uint32(r)+4))
	aY = *(*int32)(unsafe.Add(a, _consts[46]))
	if aY == 2 {
		goto P
	}
	aZ = 0
	a0 = m.G0
	h = a0 - 16
	m.G0 = h
	ac = *(*int32)(unsafe.Add(a, _consts[47]))
	*(*int32)(unsafe.Add(a, _consts[47])) = aZ
	ad = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = ad
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = ac
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = b + 335
	a1 = *(*int32)(unsafe.Add(a, _consts[46]))
	if a1 != 2 {
		goto Q
	}
	Fn4273(m, ad)
	a = m.M
	a2 = 0
	*(*int32)(unsafe.Add(a, _consts[47])) = ac
	a3 = int32(*(*uint8)(unsafe.Add(a, _consts[48])))
	if a3 == a2 {
		goto p
	}
	Fn8563(m)
	a = m.M
p:
	m.G0 = h + 16
P:
	a4 = *(*int32)(unsafe.Add(a, _consts[49]))
	if aX == a4 {
		goto I
	}
	s = b + 296
	ae = 0
	a5 = m.G0
	af = 48
	c = a5 - af
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = r
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(ae)
	*(*uint8)(unsafe.Add(a, uint32(c)+36)) = uint8(ae)
	a6 = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+47)) = uint8(a6)
	Fn11411(m, c+36, c+47)
	a = m.M
	bv = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(s)+24)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(s)+16)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(s))) = by
	m.G0 = c + af
	goto g
x:
	P = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < P {
		goto a
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = Q
	if Q != 0 {
		goto a
	}
	Fn2144(m, k)
	a = m.M
	goto a
y:
	R = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < R {
		goto b
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = S
	if S != 0 {
		goto b
	}
	Fn2144(m, l)
	a = m.M
	goto b
z:
	T = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < T {
		goto c
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = U
	if U != 0 {
		goto c
	}
	Fn2144(m, n)
	a = m.M
	goto c
A:
	V = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < V {
		goto d
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = W
	if W != 0 {
		goto d
	}
	Fn2144(m, o)
	a = m.M
	goto d
N:
	t = *(*int32)(unsafe.Add(a, uint32(l3)+24))
	if t == 0 {
		goto R
	}
	ag = *(*int32)(unsafe.Add(a, uint32(t)))
	if ag < 1073741824 {
		D = t
		ai = ag
		goto q
	}
	v = t
i:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	aj = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aj {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = aj + 1
S:
	F = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if F != 0 {
		goto T
	}
	H = 0
	goto h
Q:
	Fn11406(m, h+4)
	a = m.M
	goto p
q:
	*(*int32)(unsafe.Add(a, uint32(D))) = ai + 1
	v = D
	goto i
R:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if u == 0 {
		v = 0
		goto i
	}
	a7 = 0
	a8 = *(*int32)(unsafe.Add(a, _consts[47]))
	if a8 <= a7 {
		goto K
	}
	ah = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ah {
		v = u
		goto i
	}
	D = u
	ai = ah
	goto q
T:
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	ak = *(*int32)(unsafe.Add(a, uint32(G)))
	if ak < 1073741824 {
		goto J
	}
	H = G
	goto h
M:
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(w))) = 19765396
	al = 0
	*(*uint8)(unsafe.Add(a, uint32(j)+28)) = uint8(al)
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = w
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(al)
	goto g
D:
	aq = p + 1
	goto E
}
func Fn10904(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var ag, b, d, x, y, ah, q, r, z, ai, aj, ak, al, am, s, A int32
	var an, B, C, ao, ap, c, D, t, E, F, aq, e, G, H, ar, f int32
	var I, J, as, u, K, at, au, av, aw, j, k, l, g, h, n, L int32
	var N, ax int32
	var ay, O, P, Q, R, S, az, aA, aB, aC, aD, aE, p, T, U, V int64
	var W, aF, v, X, Y, Z, aa, aG, w, ab, ac, ad, ae, aH, aI, o int64
	var i, af int64
	_, _ = ah, as
	ag = m.G0
	b = ag - 96
	m.G0 = b
	if l1 != 1 {
		goto h
	}
	d = Fn12723(m, 72)
	a = m.M
	if d == 0 {
		goto i
	}
	x = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < x {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = x + 1
j:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = l2
	y = -1
	*(*int32)(unsafe.Add(a, uint32(d))) = y
	ay = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = ay
	ah = 0
	O = *(*int64)(unsafe.Add(a, _consts[78]))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = O
	P = *(*int64)(unsafe.Add(a, _consts[79]))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = P
	Q = *(*int64)(unsafe.Add(a, _consts[80]))
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = Q
	R = *(*int64)(unsafe.Add(a, _consts[81]))
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = R
	S = *(*int64)(unsafe.Add(a, _consts[82]))
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = O
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = y
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
c:
	m.G0 = b + 96
	return
k:
	ax = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+24)) = uint8(ax)
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = i
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto c
e:
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = af
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = N
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = L
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	goto c
a:
	if n == -1 {
		goto k
	}
	L = g
	N = h
	af = i
	goto e
b:
	if B < 1 {
		g = j
		h = k
		n = l
		i = o
		goto a
	}
	Fn12726(m, C)
	a = m.M
	g = j
	h = k
	n = l
	i = o
	goto a
d:
	j = c
	k = F
	l = E
	o = p
	goto b
f:
	aw = *(*int32)(unsafe.Add(a, uint32(b)+36))
	Fn12726(m, aw)
	a = m.M
	goto d
l:
	Fn11121(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	Fn11121(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	Fn11121(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	Fn11121(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	Fn9641(m, b+48, l2)
	a = m.M
	q = *(*int32)(unsafe.Add(a, uint32(b)+56))
	r = *(*int32)(unsafe.Add(a, uint32(b)+52))
	z = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if z != -1 {
		ai = *(*int32)(unsafe.Add(a, uint32(b)+84))
		*(*int32)(unsafe.Add(a, uint32(l0)+36)) = ai
		az = *(*int64)(unsafe.Add(a, uint32(b)+76))
		*(*int64)(unsafe.Add(a, uint32(l0)+28)) = az
		aA = *(*int64)(unsafe.Add(a, uint32(b)+68))
		*(*int64)(unsafe.Add(a, uint32(l0)+20)) = aA
		aB = *(*int64)(unsafe.Add(a, uint32(b)+60))
		*(*int64)(unsafe.Add(a, uint32(l0)+12)) = aB
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = q
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = r
		*(*int32)(unsafe.Add(a, uint32(l0))) = z
		goto c
	}
	Fn10195(m, b+24, r, q)
	a = m.M
	aj = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if aj != 1 {
		goto o
	}
	ak = *(*int32)(unsafe.Add(a, uint32(b)+36))
	al = *(*int32)(unsafe.Add(a, uint32(b)+32))
	am = *(*int32)(unsafe.Add(a, uint32(b)+28))
	switch am + -1 {
	case 0, 1:
		goto p
	default:
	case 13:
		goto q
	}
g:
	Fn10196(m, b+12, r, q)
	a = m.M
	B = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if B == -2 {
		goto r
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)+16))
	ao = *(*int32)(unsafe.Add(a, uint32(b)+20))
	Fn10195(m, b+24, C, ao)
	a = m.M
	ap = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if ap == 0 {
		goto s
	}
	c = Fn12723(m, 72)
	a = m.M
	if c == 0 {
		goto l
	}
	D = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < D {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = D + 1
t:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l2
	t = -1
	*(*int32)(unsafe.Add(a, uint32(c))) = t
	aE = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = aE
	E = 0
	p = *(*int64)(unsafe.Add(a, _consts[87]))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = p
	T = *(*int64)(unsafe.Add(a, _consts[86]))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = T
	U = *(*int64)(unsafe.Add(a, _consts[85]))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = U
	V = *(*int64)(unsafe.Add(a, _consts[84]))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = V
	W = *(*int64)(unsafe.Add(a, _consts[83]))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = p
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = t
	F = 1
	aq = *(*int32)(unsafe.Add(a, uint32(b)+28))
	switch aq + t {
	case 0:
		goto u
	case 1:
	default:
		j = c
		k = F
		l = E
		o = p
		goto b
	}
	av = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if av != 0 {
		goto f
	}
	goto d
u:
	au = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if au == 0 {
		goto d
	}
	goto f
s:
	u = -1
	K = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if K == u {
		goto v
	}
	aH = *(*int64)(unsafe.Add(a, uint32(b)+40))
	at = *(*int32)(unsafe.Add(a, uint32(b)+36))
	j = K
	k = at
	l = u
	o = aH
	goto b
r:
	f = Fn12723(m, 72)
	a = m.M
	if f == 0 {
		goto m
	}
	I = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < I {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = I + 1
w:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = l2
	J = -1
	*(*int32)(unsafe.Add(a, uint32(f))) = J
	aG = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = aG
	as = 0
	w = *(*int64)(unsafe.Add(a, _consts[87]))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = w
	ab = *(*int64)(unsafe.Add(a, _consts[86]))
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = ab
	ac = *(*int64)(unsafe.Add(a, _consts[85]))
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = ac
	ad = *(*int64)(unsafe.Add(a, _consts[84]))
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = ad
	ae = *(*int64)(unsafe.Add(a, _consts[83]))
	*(*int64)(unsafe.Add(a, uint32(f)+48)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = w
	*(*int32)(unsafe.Add(a, uint32(f)+56)) = J
	L = f
	N = 1
	af = w
	goto e
q:
	e = Fn12723(m, 72)
	a = m.M
	if e == 0 {
		goto n
	}
	G = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < G {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = G + 1
x:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = l2
	H = -1
	*(*int32)(unsafe.Add(a, uint32(e))) = H
	aF = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = aF
	ar = 0
	v = *(*int64)(unsafe.Add(a, _consts[92]))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = v
	X = *(*int64)(unsafe.Add(a, _consts[91]))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = X
	Y = *(*int64)(unsafe.Add(a, _consts[90]))
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = Y
	Z = *(*int64)(unsafe.Add(a, _consts[89]))
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = Z
	aa = *(*int64)(unsafe.Add(a, _consts[88]))
	*(*int64)(unsafe.Add(a, uint32(e)+48)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = v
	*(*int32)(unsafe.Add(a, uint32(e)+56)) = H
	g = e
	h = 1
	n = ar
	i = v
	goto a
p:
	if al == 0 {
		goto g
	}
	Fn12726(m, ak)
	a = m.M
	goto g
o:
	s = -1
	A = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if A != s {
		aC = *(*int64)(unsafe.Add(a, uint32(b)+40))
		an = *(*int32)(unsafe.Add(a, uint32(b)+36))
		g = A
		h = an
		n = s
		i = aC
		goto a
	}
	aD = *(*int64)(unsafe.Add(a, uint32(b)+40))
	g = -2147483648
	h = l2
	n = s
	i = aD
	goto a
v:
	aI = *(*int64)(unsafe.Add(a, uint32(b)+40))
	j = -2147483648
	k = l2
	l = u
	o = aI
	goto b
}
func Fn10905(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var ao, b, d, h, i, ap, j, c, k, aq, g, l, n, o, p, q int32
	var r, s, t, u, v, w, x, y, z, A, B, C, D, E, F, G int32
	var H, I, J, K, L, N, O, P, Q, R, S, T, U, V, W, X int32
	var Y, Z, aa, ab, f, ar, e, ac, ad, as int32
	var at, ae, af, ag, ah, ai, au, av, aw, ax, aj, ak, al, am, an int64
	_, _ = ap, as
	ao = m.G0
	b = ao - 48
	m.G0 = b
	if l1 != 1 {
		goto d
	}
	d = Fn12723(m, 72)
	a = m.M
	if d == 0 {
		goto e
	}
	h = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < h {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = h + 1
f:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = l2
	i = -1
	*(*int32)(unsafe.Add(a, uint32(d))) = i
	at = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = at
	ap = 0
	ae = *(*int64)(unsafe.Add(a, _consts[96]))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = ae
	af = *(*int64)(unsafe.Add(a, _consts[97]))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = af
	ag = *(*int64)(unsafe.Add(a, _consts[98]))
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = ag
	ah = *(*int64)(unsafe.Add(a, _consts[99]))
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = ah
	ai = *(*int64)(unsafe.Add(a, _consts[100]))
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ae
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = i
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
c:
	m.G0 = b + 48
	return
g:
	Fn11121(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	e = Fn12723(m, 72)
	a = m.M
	if e == 0 {
		goto g
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < ac {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = ac + 1
h:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = l2
	ad = -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ad
	ax = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = ax
	as = 0
	aj = *(*int64)(unsafe.Add(a, _consts[101]))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = aj
	ak = *(*int64)(unsafe.Add(a, _consts[102]))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = ak
	al = *(*int64)(unsafe.Add(a, _consts[103]))
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = al
	am = *(*int64)(unsafe.Add(a, _consts[104]))
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = am
	an = *(*int64)(unsafe.Add(a, _consts[105]))
	*(*int64)(unsafe.Add(a, uint32(e)+48)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aj
	*(*int32)(unsafe.Add(a, uint32(e)+56)) = ad
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	goto c
e:
	Fn11121(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	Fn9641(m, b, l2)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(b)+8))
	c = *(*int32)(unsafe.Add(a, uint32(b)+4))
	k = *(*int32)(unsafe.Add(a, uint32(b)))
	if k != -1 {
		aq = *(*int32)(unsafe.Add(a, uint32(b)+36))
		*(*int32)(unsafe.Add(a, uint32(l0)+36)) = aq
		au = *(*int64)(unsafe.Add(a, uint32(b)+28))
		*(*int64)(unsafe.Add(a, uint32(l0)+28)) = au
		av = *(*int64)(unsafe.Add(a, uint32(b)+20))
		*(*int64)(unsafe.Add(a, uint32(l0)+20)) = av
		aw = *(*int64)(unsafe.Add(a, uint32(b)+12))
		*(*int64)(unsafe.Add(a, uint32(l0)+12)) = aw
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = j
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = c
		*(*int32)(unsafe.Add(a, uint32(l0))) = k
		goto c
	}
	switch j + -1 {
	case 0:
		goto i
	case 1:
		goto j
	case 2:
		goto k
	case 3:
		goto l
	case 4:
		goto m
	default:
		goto a
	}
b:
	ar = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+5)) = uint8(ar)
	*(*uint8)(unsafe.Add(a, uint32(l0)+4)) = uint8(f)
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto c
n:
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if uint32((aa+-65)&255) < 26 {
		goto o
	}
	ab = 0
p:
	if (ab|aa)&255 != 111 {
		goto a
	}
	f = p
	goto b
l:
	S = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if uint32((S+-65)&255) < 26 {
		goto q
	}
	T = 0
r:
	if (T|S)&255 != 116 {
		goto a
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if uint32((U+-65)&255) < 26 {
		goto s
	}
	V = 0
t:
	if (V|U)&255 != 114 {
		goto a
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	if uint32((W+-65)&255) < 26 {
		goto u
	}
	X = 0
v:
	if (X|W)&255 != 117 {
		goto a
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	if uint32((Y+-65)&255) < 26 {
		goto w
	}
	Z = 0
x:
	if (Z|Y)&255 != 101 {
		goto a
	}
	f = 1
	goto b
y:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if uint32((O+-65)&255) < 26 {
		goto z
	}
	P = 0
A:
	if (P|O)&255 != 101 {
		goto a
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	if uint32((Q+-65)&255) < 26 {
		goto B
	}
	R = 0
C:
	if (R|Q)&255 != 115 {
		goto a
	}
	f = 1
	goto b
D:
	L = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if uint32((L+-65)&255) < 26 {
		goto E
	}
	N = 0
F:
	if (N|L)&255 != 110 {
		goto a
	}
	f = 1
	goto b
G:
	K = 1
	if g == 49 {
		f = K
		goto b
	}
	switch o + -116 {
	case 0, 5:
		f = K
		goto b
	default:
		goto a
	}
m:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if uint32((z+-65)&255) < 26 {
		goto H
	}
	A = 0
I:
	if (A|z)&255 != 102 {
		goto a
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if uint32((B+-65)&255) < 26 {
		goto J
	}
	C = 0
K:
	if (C|B)&255 != 97 {
		goto a
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	if uint32((D+-65)&255) < 26 {
		goto L
	}
	E = 0
M:
	if (E|D)&255 != 108 {
		goto a
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	if uint32((F+-65)&255) < 26 {
		goto N
	}
	G = 0
O:
	if (G|F)&255 != 115 {
		goto a
	}
	H = 0
	I = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if uint32((I+-65)&255) < 26 {
		goto P
	}
	J = H
Q:
	if (J|I)&255 != 101 {
		goto a
	}
	f = H
	goto b
k:
	s = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if uint32((s+-65)&255) < 26 {
		goto R
	}
	t = 0
S:
	switch (t|s)&255 + -111 {
	case 0:
		goto T
	default:
		goto a
	case 10:
		goto y
	}
j:
	p = 0
	q = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if uint32((q+-65)&255) < 26 {
		goto U
	}
	r = p
V:
	switch (r|q)&255 + -110 {
	case 0:
		goto n
	case 1:
		goto D
	default:
		goto a
	}
i:
	g = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if g == 48 {
		f = 0
		goto b
	}
	l = 0
	if uint32((g+-65)&255) < 26 {
		goto W
	}
	n = l
X:
	o = n | g
	switch o + -102 {
	case 0, 8:
		f = l
		goto b
	default:
		goto G
	}
W:
	n = 32
	goto X
U:
	r = 32
	goto V
T:
	u = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if uint32((u+-65)&255) < 26 {
		goto Y
	}
	v = 0
Z:
	if (v|u)&255 != 102 {
		goto a
	}
	w = 0
	x = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	if uint32((x+-65)&255) < 26 {
		goto aa
	}
	y = w
ab:
	if (y|x)&255 == 102 {
		f = w
		goto b
	}
	goto a
R:
	t = 32
	goto S
Y:
	v = 32
	goto Z
aa:
	y = 32
	goto ab
H:
	A = 32
	goto I
J:
	C = 32
	goto K
L:
	E = 32
	goto M
N:
	G = 32
	goto O
P:
	J = 32
	goto Q
E:
	N = 32
	goto F
z:
	P = 32
	goto A
B:
	R = 32
	goto C
q:
	T = 32
	goto r
s:
	V = 32
	goto t
u:
	X = 32
	goto v
w:
	Z = 32
	goto x
o:
	ab = 32
	goto p
}
func Fn11422(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ax, b, f, K, ay, az, l, p, aA, aB, n, aC, L, N, aD, v int32
	var q, aE, aF, aG, g, o, O, w, aH, r, P, Q, R, S, aI, T int32
	var h, aJ, aK, U, s, aL, aM, aN, aO, i, V, W, aP, aQ, aR, aS int32
	var t, X, aT, Y, c, aU, j, u, Z, aV, k, x, aa, aW, aX, aY int32
	var ab, ac, aZ, ad, a0, y, ae, af, ag, a1, a2, a3, a4, ah, a5, e int32
	var z, A, ai, B, C, a6, D, aj, ak, a7, E, al, F, am, a8, a9 int32
	var G, an, ao, ap, H, aq, ar, I, as, at, J, au, av, ba, bb, bc int32
	var bd, d int32
	var be, bf, bg, bh, bi, bj, bk, bl, aw int64
	ax = m.G0
	b = ax - 96
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	K = *(*int32)(unsafe.Add(a, uint32(f)))
	ay = *(*int32)(unsafe.Add(a, uint32(K)+4))
	az = *(*int32)(unsafe.Add(a, uint32(ay)+84))
	if az < 0 {
		goto o
	}
	l = *(*int32)(unsafe.Add(a, _consts[106]))
	if 1073741823 < l {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[106])) = l + 1
	if l == 1073741823 {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[106])) = l
	if l != 0 {
		goto c
	}
	Fn2144(m, 20217284)
	a = m.M
c:
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	aA = *(*int32)(unsafe.Add(a, uint32(p)+4))
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(aA)+87)))
	if aB&4 != 0 {
		goto p
	}
	n = *(*int32)(unsafe.Add(a, _consts[107]))
	if 1073741824 <= n {
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[107])) = n + 1
	if n == 1073741823 {
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[107])) = n
	if n != 0 {
		goto d
	}
	Fn2144(m, 20216096)
	a = m.M
d:
	aC = *(*int32)(unsafe.Add(a, uint32(f)))
	L = Fn2152(m, aC)
	a = m.M
	if L != 0 {
		goto q
	}
	N = b + 56
	aD = m.G0
	v = aD - 16
	m.G0 = v
	q = Fn4125(m)
	a = m.M
	if q == 0 {
		goto r
	}
	aE = *(*int32)(unsafe.Add(a, uint32(q)+4))
	aF = *(*int32)(unsafe.Add(a, _consts[46]))
	if aF == 2 {
		goto s
	}
	Fn8564(m, v+15)
	a = m.M
s:
	aG = *(*int32)(unsafe.Add(a, _consts[49]))
	if aE == aG {
		goto t
	}
	Fn8565(m, N, q)
	a = m.M
u:
	m.G0 = v + 16
	be = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bh
	ag = 1
v:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ag
	a1 = *(*int32)(unsafe.Add(a, uint32(f)))
	a2 = *(*int32)(unsafe.Add(a, uint32(l1)))
	a3 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a4 = Fn8801(m, a1, b+8, a2, a3)
	a = m.M
	d = a4
a:
	m.G0 = b + 96
	return d
e:
	ba = *(*int32)(unsafe.Add(a, uint32(l1)))
	bb = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bc = *(*int32)(unsafe.Add(a, uint32(bb)+12))
	bd = m.T0[bc].(func(*base.Module, int32, int32, int32) int32)(m, ba, 20102543, 4)
	a = m.M
	d = bd
	goto a
f:
	I = *(*int32)(unsafe.Add(a, uint32(b)+4))
	as = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < as {
		goto i
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = at
	if at != 0 {
		goto i
	}
	Fn2144(m, I)
	a = m.M
i:
	J = 1
	au = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < au {
		d = J
		goto a
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = av
	if av != 0 {
		d = J
		goto a
	}
	Fn2144(m, e)
	a = m.M
	d = J
	goto a
g:
	H = 0
	aq = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aq {
		d = H
		goto a
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ar
	if ar != 0 {
		d = H
		goto a
	}
	Fn2144(m, e)
	a = m.M
	d = H
	goto a
w:
	Fn8570(m, s)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	ah = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ah {
		e = p
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = ah + 1
	a5 = *(*int32)(unsafe.Add(a, uint32(f)))
	e = a5
x:
	z = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if z == 0 {
		goto g
	}
	aw = base.I64_extend_i32_u(int32(4671))<<32 | base.I64_extend_i32_u(b+8)
	A = *(*int32)(unsafe.Add(a, uint32(e)+16))
	ai = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ai {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = ai + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = A
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 4
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aw
	a6 = Fn8682(m, B, C, 16780778, b+48)
	a = m.M
	if a6 != 0 {
		goto f
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aj {
		goto j
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = ak
	if ak != 0 {
		goto j
	}
	Fn2144(m, D)
	a = m.M
j:
	if z == 1 {
		goto g
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(C)+12))
	E = e + 20
	al = z + -1
z:
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	am = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < am {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = am + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = F
	a8 = m.T0[a7].(func(*base.Module, int32, int32, int32) int32)(m, B, 19765536, 3)
	a = m.M
	if a8 != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 4
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aw
	a9 = Fn8682(m, B, C, 16780778, b+48)
	a = m.M
	if a9 != 0 {
		goto f
	}
	G = *(*int32)(unsafe.Add(a, uint32(b)+4))
	an = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < an {
		goto k
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = ao
	if ao != 0 {
		goto k
	}
	Fn2144(m, G)
	a = m.M
k:
	ap = al + -1
	if ap != 0 {
		E = E + 4
		al = ap
		goto z
	}
	goto g
q:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = L
	ag = 0
	goto v
o:
	g = *(*int32)(unsafe.Add(a, _consts[108]))
	o = *(*int32)(unsafe.Add(a, uint32(g)))
	if o < 1073741824 {
		goto B
	}
	if K != g {
		goto h
	}
	goto e
t:
	Fn8570(m, q)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
r:
	Fn8566(m, N)
	a = m.M
	goto u
h:
	w = *(*int32)(unsafe.Add(a, uint32(f)))
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(w+85))))
	if aH&2 == 0 {
		goto C
	}
	r = *(*int32)(unsafe.Add(a, uint32(w+440)))
	P = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < P {
		T = r
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = P + 1
	h = r
D:
	if h != 0 {
		goto E
	}
	aJ = 0
	aK = *(*int32)(unsafe.Add(a, _consts[0]))
	U = aK + 88
	s = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(U))) = aJ
	if s == 0 {
		goto F
	}
	aL = *(*int32)(unsafe.Add(a, uint32(s)+4))
	aM = *(*int32)(unsafe.Add(a, _consts[46]))
	if aM == 2 {
		goto G
	}
	aN = 0
	aO = m.G0
	i = aO - 16
	m.G0 = i
	V = *(*int32)(unsafe.Add(a, _consts[47]))
	*(*int32)(unsafe.Add(a, _consts[47])) = aN
	W = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = W
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = V
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = b + 95
	aP = *(*int32)(unsafe.Add(a, _consts[46]))
	if aP != 2 {
		goto H
	}
	Fn4273(m, W)
	a = m.M
	aQ = 0
	*(*int32)(unsafe.Add(a, _consts[47])) = V
	aR = int32(*(*uint8)(unsafe.Add(a, _consts[48])))
	if aR == aQ {
		goto m
	}
	Fn8563(m)
	a = m.M
m:
	m.G0 = i + 16
G:
	aS = *(*int32)(unsafe.Add(a, _consts[49]))
	if aL == aS {
		goto w
	}
	t = b + 56
	X = 0
	aT = m.G0
	Y = 48
	c = aT - Y
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = s
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(X)
	*(*uint8)(unsafe.Add(a, uint32(c)+36)) = uint8(X)
	aU = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+47)) = uint8(aU)
	Fn11411(m, c+36, c+47)
	a = m.M
	bi = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(t)+24)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(t)+16)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(t))) = bl
	m.G0 = c + Y
I:
	aV = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aV == 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)+80))
	x = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if x == 0 {
		goto J
	}
	aa = *(*int32)(unsafe.Add(a, uint32(k)))
	if aa == 0 {
		goto K
	}
	m.T0[aa].(func(*base.Module, int32))(m, x)
	a = m.M
K:
	aW = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if aW == 0 {
		goto b
	}
	Fn12726(m, x)
	a = m.M
	d = 1
	goto a
B:
	*(*int32)(unsafe.Add(a, uint32(g))) = o + 1
	O = *(*int32)(unsafe.Add(a, uint32(f)))
	if o == 1073741823 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = o
	if o != 0 {
		goto n
	}
	Fn2144(m, g)
	a = m.M
	if O == g {
		goto e
	}
	goto h
n:
	if O == g {
		goto e
	}
	goto h
E:
	Fn8802(m, b+8, h)
	a = m.M
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ad = *(*int32)(unsafe.Add(a, uint32(b)+12))
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	y = Fn8815(m, l1, ad, a0)
	a = m.M
	if !(aZ < 1) {
		Fn12726(m, ad)
		a = m.M
	}
	ae = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ae {
		d = y
		goto a
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = af
	if af != 0 {
		d = y
		goto a
	}
	Fn2144(m, h)
	a = m.M
	d = y
	goto a
l:
	h = T
	goto D
C:
	Q = *(*int32)(unsafe.Add(a, uint32(w+12)))
	R = Fn12692(m, Q, 46)
	a = m.M
	if R != 0 {
		goto L
	}
	S = Q
M:
	aI = Fn3052(m, S)
	a = m.M
	T = aI
	goto l
L:
	S = R + 1
	goto M
F:
	j = b + 56
	u = Fn12722(m, 8)
	a = m.M
	if u != 0 {
		goto N
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
H:
	Fn11406(m, i+4)
	a = m.M
	goto m
N:
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(u))) = 19765396
	Z = 0
	*(*uint8)(unsafe.Add(a, uint32(j)+28)) = uint8(Z)
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = u
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(Z)
	goto I
b:
	d = 1
	goto a
J:
	aX = 0
	aY = *(*int32)(unsafe.Add(a, _consts[47]))
	if !(aX < aY) {
		Fn8601(m, k)
		a = m.M
		d = 1
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ab {
		goto b
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ac
	if ac != 0 {
		goto b
	}
	Fn2144(m, k)
	a = m.M
	goto b
}
func Fn11641(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var aL, b, e, ai, k, aj, P, c, aM, g, v, ak, Q, h, z, A int32
	var B, al, aN, aO, R, aP, S, am, an, aQ, C, T, ao, aR, U, aS int32
	var V, aT, W, w, D, aU, ap, x, aV, i, y, aW, aX, l, aq, X int32
	var ar, as, E, p, at, aY, F, G, Y, H, I, q, r, aZ, s, j int32
	var au, a0, a1, a2, a3, a4, J, f, a5, av, a6, a7, aw, ax, a8, ay int32
	var a9, Z, ba, bb, n, az, aa, bc, bd, be, bf, bg, bh, bi, t, bj int32
	var aA, ab, K, aB, L, bk, aC, aD, u, bl, aE, ac, N, aF, O, bm int32
	var aG, aH int32
	var ad, aI, o, d, ae, af, aJ, ag, bn, bo, bp, ah, aK, bq, br, bs int64
	var bt, bu, bv, bw, bx, by, bz, bA int64
	aL = m.G0
	b = aL - 48
	m.G0 = b
	e = l1
n:
	ai = *(*int32)(unsafe.Add(a, uint32(e)))
	if ai == 5 {
		goto o
	}
	switch ai {
	default:
	case 1:
		goto p
	case 2:
		goto q
	case 3:
		goto r
	case 4:
		goto s
	case 5:
		goto t
	case 6:
		goto u
	case 7:
		goto v
	}
	k = Fn12723(m, 52)
	a = m.M
	if k == 0 {
		goto w
	}
	ad = 0
	*(*int64)(unsafe.Add(a, uint32(k)+20)) = ad
	aj = 1
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = aj
	aI = 1
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = aI
	*(*int64)(unsafe.Add(a, uint32(k))) = aI
	*(*int64)(unsafe.Add(a, uint32(k)+28)) = ad
	*(*int64)(unsafe.Add(a, uint32(k)+36)) = ad
	P = 0
	*(*int32)(unsafe.Add(a, uint32(k)+44)) = P
	*(*uint8)(unsafe.Add(a, uint32(k)+50)) = uint8(P)
	*(*uint16)(unsafe.Add(a, uint32(k)+48)) = uint16(aj)
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = k
	*(*int32)(unsafe.Add(a, uint32(l0))) = P
b:
	m.G0 = b + 48
	return
x:
	Fn8571(m, 4, aE)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
y:
	Fn8571(m, 4, aA)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	Fn8594(m, 19759052, 35, 19624024)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
z:
	Fn11121(m, 28, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
A:
	Fn11121(m, 52, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
B:
	Fn8571(m, 4, H)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
C:
	Fn8571(m, 1, F)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
D:
	Fn11121(m, 52, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
E:
	Fn11121(m, 52, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
F:
	Fn8571(m, 1, c)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
w:
	Fn11121(m, 52, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
v:
	u = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if 76695845 <= uint32(u) {
		goto i
	}
	if u != 0 {
		goto G
	}
	aH = 4
H:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aH
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = u
	Fn11681(m, l0, b+20)
	a = m.M
	goto b
u:
	t = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if 76695845 <= uint32(t) {
		goto i
	}
	if t != 0 {
		goto I
	}
	aD = 4
J:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aD
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = t
	Fn11642(m, l0, b+20)
	a = m.M
	goto b
o:
	bi = *(*int32)(unsafe.Add(a, uint32(e)+4))
	e = bi
	goto n
s:
	a1 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	Fn11641(m, b+20, a1)
	a = m.M
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+20)))
	a3 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	a4 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	J = *(*int32)(unsafe.Add(a, uint32(e)+16))
	f = Fn12723(m, 28)
	a = m.M
	if f == 0 {
		goto z
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = a5
	bn = *(*int64)(unsafe.Add(a, uint32(b)+36))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+28))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(f))) = bp
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = J
	*(*uint8)(unsafe.Add(a, uint32(b)+16)) = uint8(a2)
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = a3
	*(*int32)(unsafe.Add(a, uint32(b))) = a4
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = f
	av = *(*int32)(unsafe.Add(a, uint32(f)+24))
	a6 = *(*int32)(unsafe.Add(a, uint32(av)+8))
	if a6 != 1 {
		Z = J
		goto j
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(av)+12))
	if a7 != 0 {
		Z = J
		goto j
	}
	aw = 0
	ax = base.B2i32(J != aw)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ax
	a8 = *(*int32)(unsafe.Add(a, uint32(b)))
	ay = 1
	*(*int32)(unsafe.Add(a, uint32(b))) = ay
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = a8 ^ ay | base.B2i32(a9 != aw)
	Z = ax
j:
	switch Z {
	case 0:
		goto K
	case 1:
		goto L
	default:
	}
d:
	bf = Fn11880(m, b)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = bf
	*(*int32)(unsafe.Add(a, uint32(l0))) = 4
	bg = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = bg
	bq = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = br
k:
	goto b
r:
	s = *(*int32)(unsafe.Add(a, uint32(e)+4))
	j = Fn12723(m, 52)
	a = m.M
	if j == 0 {
		goto A
	}
	au = 0
	*(*uint8)(unsafe.Add(a, uint32(j)+50)) = uint8(au)
	a0 = 1
	*(*uint16)(unsafe.Add(a, uint32(j)+48)) = uint16(a0)
	*(*int32)(unsafe.Add(a, uint32(j)+44)) = au
	*(*int32)(unsafe.Add(a, uint32(j)+40)) = s
	*(*int32)(unsafe.Add(a, uint32(j)+36)) = s
	*(*int32)(unsafe.Add(a, uint32(j)+32)) = s
	*(*int32)(unsafe.Add(a, uint32(j)+28)) = s
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = s
	ag = 1
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = ag
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = ag
	*(*int64)(unsafe.Add(a, uint32(j))) = ag
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = j
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(l0))) = 3
	goto b
q:
	E = 1
	p = *(*int32)(unsafe.Add(a, uint32(e)+16))
	at = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aY = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if aY != E {
		goto M
	}
	if p != 0 {
		goto N
	}
	q = E
	r = 1
c:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = q
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(e)+20)))
	*(*uint8)(unsafe.Add(a, uint32(b)+36)) = uint8(aZ)
	Fn11671(m, l0, b+20)
	a = m.M
	goto b
p:
	c = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if c == 0 {
		goto O
	}
	aM = *(*int32)(unsafe.Add(a, uint32(e)+4))
	g = Fn12723(m, c)
	a = m.M
	if g == 0 {
		goto F
	}
	if c == 0 {
		goto P
	}
	base.MemoryCopy(m, g, aM, c)
P:
	v = b + 20
	if c == 0 {
		goto l
	}
	ak = c + -7
	if uint32(c) < uint32(ak) {
		goto Q
	}
	Q = ak
R:
	h = 0
S:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(g+h))))
	A = base.I32_extend8_s(z)
	if A < 0 {
		goto T
	}
	if ((g+3)&-4-g-h)&3 != 0 {
		goto U
	}
	if uint32(Q) <= uint32(h) {
		w = h
		goto m
	}
	B = h
V:
	al = g + B
	aN = *(*int32)(unsafe.Add(a, uint32(al+4)))
	aO = *(*int32)(unsafe.Add(a, uint32(al)))
	if (aN|aO)&-2139062144 != 0 {
		w = B
		goto m
	}
	R = B + 8
	if uint32(R) < uint32(Q) {
		B = R
		goto V
	}
	w = R
m:
	if uint32(c) <= uint32(w) {
		x = w
		goto e
	}
	D = w
W:
	aU = int32(*(*int8)(unsafe.Add(a, uint32(g+D))))
	if aU < 0 {
		x = D
		goto e
	}
	ap = D + 1
	if c != ap {
		D = ap
		goto W
	}
l:
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(v))) = 0
X:
	aV = *(*int32)(unsafe.Add(a, uint32(b)+20))
	i = Fn12723(m, 52)
	a = m.M
	if i == 0 {
		goto E
	}
	ae = 0
	*(*int64)(unsafe.Add(a, uint32(i)+20)) = ae
	y = 1
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = y
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = y
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(i))) = y
	*(*int64)(unsafe.Add(a, uint32(i)+28)) = ae
	*(*int64)(unsafe.Add(a, uint32(i)+36)) = ae
	*(*int32)(unsafe.Add(a, uint32(i)+44)) = 0
	aW = 257
	*(*uint16)(unsafe.Add(a, uint32(i)+49)) = uint16(aW)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = g
	aX = aV ^ y
	*(*uint8)(unsafe.Add(a, uint32(i)+48)) = uint8(aX)
	ar = i
	as = y
Y:
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = ar
	*(*int32)(unsafe.Add(a, uint32(l0))) = as
	goto b
t:
	base.Wasm_trap_unreachable()
	for {
	}
O:
	l = Fn12723(m, 52)
	a = m.M
	if l == 0 {
		goto D
	}
	af = 0
	*(*int64)(unsafe.Add(a, uint32(l)+20)) = af
	aq = 1
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = aq
	aJ = 1
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = aJ
	*(*int64)(unsafe.Add(a, uint32(l))) = aJ
	*(*int64)(unsafe.Add(a, uint32(l)+28)) = af
	*(*int64)(unsafe.Add(a, uint32(l)+36)) = af
	X = 0
	*(*int32)(unsafe.Add(a, uint32(l)+44)) = X
	*(*uint8)(unsafe.Add(a, uint32(l)+50)) = uint8(X)
	*(*uint16)(unsafe.Add(a, uint32(l)+48)) = uint16(aq)
	ar = l
	as = X
	goto Y
Q:
	Q = 0
	goto R
e:
	if uint32(x) < uint32(c) {
		h = x
		goto S
	}
	goto l
U:
	x = h + 1
	goto e
T:
	o = 1103806595072
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(z)+uint32(_consts[109]))))
	switch aP + -2 {
	case 0:
		goto Z
	case 1:
		goto aa
	case 2:
		goto ab
	default:
		d = o
	}
a:
	*(*int64)(unsafe.Add(a, uint32(v)+4)) = d | base.I64_extend_i32_u(h)
	*(*int32)(unsafe.Add(a, uint32(v))) = 1
	goto X
g:
	x = W + 1
	goto e
f:
	V = h + 2
	if uint32(c) <= uint32(V) {
		d = 0
		goto a
	}
	aT = int32(*(*int8)(unsafe.Add(a, uint32(g+V))))
	if aT <= -65 {
		W = V
		goto g
	}
	d = 2203318222848
	goto a
ac:
	T = int32(*(*int8)(unsafe.Add(a, uint32(g+an))))
	switch z + -240 {
	case 0:
		goto ad
	default:
	case 4:
		goto ae
	}
	if 2 < uint32((A+15)&255) {
		d = o
		goto a
	}
	if T < -64 {
		goto h
	}
	d = o
	goto a
af:
	C = int32(*(*int8)(unsafe.Add(a, uint32(g+am))))
	switch z + -224 {
	case 0:
		goto ag
	default:
	case 13:
		goto ah
	}
	if uint32((A+31)&255) < 12 {
		goto ai
	}
	if A&-2 != -18 {
		d = o
		goto a
	}
	if C < -64 {
		goto f
	}
	d = o
	goto a
aj:
	aQ = int32(*(*int8)(unsafe.Add(a, uint32(g+S))))
	if -65 < aQ {
		d = o
		goto a
	}
	W = S
	goto g
ab:
	an = h + 1
	if uint32(an) < uint32(c) {
		goto ac
	}
	d = 0
	goto a
aa:
	am = h + 1
	if uint32(am) < uint32(c) {
		goto af
	}
	d = 0
	goto a
Z:
	S = h + 1
	if uint32(S) < uint32(c) {
		goto aj
	}
	d = 0
	goto a
ah:
	if -97 < C {
		d = o
		goto a
	}
	goto f
ag:
	if C&-32 == -96 {
		goto f
	}
	d = o
	goto a
ai:
	if C < -64 {
		goto f
	}
	d = o
	goto a
h:
	ao = h + 2
	if uint32(ao) < uint32(c) {
		goto ak
	}
	d = 0
	goto a
ae:
	if -113 < T {
		d = o
		goto a
	}
	goto h
ad:
	if uint32((T+112)&255) < 48 {
		goto h
	}
	d = o
	goto a
ak:
	aR = int32(*(*int8)(unsafe.Add(a, uint32(g+ao))))
	if !(aR <= -65) {
		d = 2203318222848
		goto a
	}
	U = h + 3
	if uint32(c) <= uint32(U) {
		d = 0
		goto a
	}
	aS = int32(*(*int8)(unsafe.Add(a, uint32(g+U))))
	if aS < -64 {
		W = U
		goto g
	}
	d = 3302829850624
	goto a
M:
	Y = 0
	if p != 0 {
		goto al
	}
	q = Y
	r = 4
	goto c
N:
	F = p << 1
	G = Fn12723(m, F)
	a = m.M
	if G == 0 {
		goto C
	}
	if F == 0 {
		q = E
		r = G
		goto c
	}
	base.MemoryCopy(m, G, at, F)
	q = E
	r = G
	goto c
al:
	H = p << 3
	I = Fn12723(m, H)
	a = m.M
	if I == 0 {
		goto B
	}
	if H == 0 {
		q = Y
		r = I
		goto c
	}
	base.MemoryCopy(m, I, at, H)
	q = Y
	r = I
	goto c
am:
	bh = *(*int32)(unsafe.Add(a, uint32(f)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = bh
	bs = *(*int64)(unsafe.Add(a, uint32(f)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bu
	Fn12725(m, f)
	a = m.M
	goto k
an:
	Fn8571(m, 4, 52)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
L:
	bd = *(*int32)(unsafe.Add(a, uint32(b)))
	if bd != 1 {
		goto d
	}
	be = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if be == 1 {
		goto am
	}
	goto d
K:
	ba = *(*int32)(unsafe.Add(a, uint32(b)))
	if ba != 1 {
		goto d
	}
	bb = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if bb != 0 {
		goto d
	}
	n = Fn12722(m, 52)
	a = m.M
	if n == 0 {
		goto an
	}
	ah = 0
	*(*int64)(unsafe.Add(a, uint32(n)+20)) = ah
	az = 1
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = az
	aK = 1
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = aK
	*(*int64)(unsafe.Add(a, uint32(n))) = aK
	*(*int64)(unsafe.Add(a, uint32(n)+28)) = ah
	*(*int64)(unsafe.Add(a, uint32(n)+36)) = ah
	aa = 0
	*(*int32)(unsafe.Add(a, uint32(n)+44)) = aa
	*(*uint8)(unsafe.Add(a, uint32(n)+50)) = uint8(aa)
	*(*uint16)(unsafe.Add(a, uint32(n)+48)) = uint16(az)
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = n
	*(*int32)(unsafe.Add(a, uint32(l0))) = aa
	Fn11599(m, f)
	a = m.M
	Fn11600(m, f)
	a = m.M
	bc = *(*int32)(unsafe.Add(a, uint32(f)+24))
	Fn12725(m, bc)
	a = m.M
	Fn12725(m, f)
	a = m.M
	goto k
I:
	bj = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aA = t * 28
	ab = Fn12723(m, aA)
	a = m.M
	if ab == 0 {
		goto y
	}
	K = 0
	aB = t
ao:
	Fn11641(m, b+20, bj+K)
	a = m.M
	L = ab + K
	bk = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(L)+24)) = bk
	bv = *(*int64)(unsafe.Add(a, uint32(b)+36))
	*(*int64)(unsafe.Add(a, uint32(L)+16)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+28))
	*(*int64)(unsafe.Add(a, uint32(L)+8)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(L))) = bx
	aC = aB + -1
	if aC != 0 {
		K = K + 28
		aB = aC
		goto ao
	}
	aD = ab
	goto J
G:
	bl = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aE = u * 28
	ac = Fn12723(m, aE)
	a = m.M
	if ac == 0 {
		goto x
	}
	N = 0
	aF = u
ap:
	Fn11641(m, b+20, bl+N)
	a = m.M
	O = ac + N
	bm = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(O)+24)) = bm
	by = *(*int64)(unsafe.Add(a, uint32(b)+36))
	*(*int64)(unsafe.Add(a, uint32(O)+16)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+28))
	*(*int64)(unsafe.Add(a, uint32(O)+8)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(O))) = bA
	aG = aF + -1
	if aG != 0 {
		N = N + 28
		aF = aG
		goto ap
	}
	aH = ac
	goto H
}
func Fn11709(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var T, b, U, V, W, x, y, X, Y, z, A, s, B, C, Z, o int32
	var aa, ab, e, ac, ad, ae, D, af, E, ag, F, p, c, d, k, G int32
	var ah, ai, t, u, H, I, J, aj, K, L, v, l, ak, q, al, N int32
	var am, r, an, O, ao, P, Q, ap, aq, ar, f, as, at, au, g, av int32
	var aw, h, ax, n, w, ay, i, az, aA, j, aB int32
	var aC, aD, aE, aF, aG, aH, R, S int64
	T = m.G0
	b = T - 96
	m.G0 = b
	U = *(*int32)(unsafe.Add(a, uint32(l2)))
	if U == 0 {
		goto g
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1708)))
	if V == 1 {
		goto h
	}
	aC = *(*int64)(unsafe.Add(a, uint32(l0)))
	aD = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	if aC^2|aD == 0 {
		goto i
	}
	W = *(*int32)(unsafe.Add(a, uint32(l1)+584))
	if W == 2 {
		goto j
	}
	x = l1 + 216
	y = *(*int32)(unsafe.Add(a, uint32(l0)+640))
	X = int32(*(*uint8)(unsafe.Add(a, uint32(y)+354)))
	if X != 1 {
		z = 0
		goto k
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(y)+355)))
	z = Y
k:
	Fn11534(m, b+40, l0, x, l2)
	a = m.M
	A = *(*int32)(unsafe.Add(a, uint32(b)+44))
	s = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if s == 2 {
		o = A
		goto l
	}
	if s&z&1 == 0 {
		D = s
		goto e
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)+48))
	Fn11533(m, b+12, l2, A, B, B, l0, x)
	a = m.M
	C = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if C != 2 {
		D = C
		goto e
	}
	Z = *(*int32)(unsafe.Add(a, uint32(b)+16))
	o = Z
l:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = o
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if uint32(aa) < 2 {
		goto m
	}
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = base.I64_extend_i32_u(int32(4967))<<32 | base.I64_extend_i32_u(b+80)
	ab = m.G0
	e = ab - 32
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = b + 40
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 16779917
	ac = 1
	*(*uint16)(unsafe.Add(a, uint32(e)+28)) = uint16(ac)
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 19777360
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = e + 12
	Fn11145(m, e+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	S = 32
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = base.I64_extend_i32_u(int32(4630))<<(uint(S)%64) | base.I64_extend_i32_u(b+68)
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = base.I64_extend_i32_u(int32(4956))<<(uint(S)%64) | base.I64_extend_i32_u(b+80)
	aA = m.G0
	j = aA - 32
	m.G0 = j
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = b + 40
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = 16778523
	aB = 1
	*(*uint16)(unsafe.Add(a, uint32(j)+28)) = uint16(aB)
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = 19766456
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = j + 12
	Fn11145(m, j+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	w = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = d
	if uint32(c) < uint32(w) {
		goto b
	}
	if uint32(w+1) < uint32(d) {
		goto b
	}
	ay = m.G0
	i = ay - 32
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = 143
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = 19772560
	az = 1
	*(*uint16)(unsafe.Add(a, uint32(i)+28)) = uint16(az)
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = 19772680
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = i + 12
	Fn11145(m, i+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = b + 96
	return n
o:
	Fn8672(m, 19631636, 43, 19772648)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	aw = m.G0
	h = aw - 32
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = 143
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = 19772560
	ax = 1
	*(*uint16)(unsafe.Add(a, uint32(h)+28)) = uint16(ax)
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = 19772632
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = h + 12
	Fn11145(m, h+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	Fn8594(m, 19779544, 81, 19772664)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = c
	R = 32
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = base.I64_extend_i32_u(int32(4630))<<(uint(R)%64) | base.I64_extend_i32_u(b+76)
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = base.I64_extend_i32_u(int32(4956))<<(uint(R)%64) | base.I64_extend_i32_u(b+68)
	au = m.G0
	g = au - 32
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = b + 80
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = 16778523
	av = 1
	*(*uint16)(unsafe.Add(a, uint32(g)+28)) = uint16(av)
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = 19766456
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = g + 12
	Fn11145(m, g+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
r:
	Fn8672(m, 19631636, 43, 19772696)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	Fn8672(m, 19631636, 43, 19772744)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	Fn8594(m, 19779544, 81, 19771996)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	af = *(*int32)(unsafe.Add(a, uint32(l0)+2368))
	E = *(*int32)(unsafe.Add(a, uint32(l0)+2372))
	ag = *(*int32)(unsafe.Add(a, uint32(E)+8))
	F = af + (ag+-1)&-8 + 8
	p = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	c = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	d = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	k = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	G = *(*int32)(unsafe.Add(a, uint32(E)+20))
	m.T0[G].(func(*base.Module, int32, int32, int32, int32, int32, int32))(m, b+40, F, p, c, d, k)
	a = m.M
	ah = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if ah != 1 {
		goto c
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2388)))
	if ai&1 == 0 {
		goto s
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = d
	if uint32(c) < uint32(t) {
		goto b
	}
	if uint32(t+1) < uint32(d) {
		goto b
	}
	Fn8594(m, 19779544, 81, 19772712)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	n = base.B2i32(D == 1)
	goto a
m:
	Fn12726(m, o)
	a = m.M
	ae = Fn11710(m, l0, l1, l2)
	a = m.M
	n = ae
	goto a
i:
	ad = Fn11710(m, l0, l1, l2)
	a = m.M
	n = ad
	goto a
d:
	at = Fn11710(m, l0, l1, l2)
	a = m.M
	n = at
	goto a
t:
	n = 1
	goto a
u:
	Fn8672(m, 19631636, 43, 19772544)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
v:
	n = 0
	goto a
w:
	Fn8672(m, 19631636, 43, 19772528)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
x:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if uint32(r) <= uint32(aq) {
		goto t
	}
	ar = m.G0
	f = ar - 32
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = 37
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 19767312
	as = 1
	*(*uint16)(unsafe.Add(a, uint32(f)+28)) = uint16(as)
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = 19767332
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = f + 12
	Fn11145(m, f+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	n = 0
	goto a
s:
	u = l0 + 1712
	aE = *(*int64)(unsafe.Add(a, uint32(u)))
	aF = *(*int64)(unsafe.Add(a, uint32(u)+8))
	if aE^2|aF == 0 {
		goto n
	}
	H = 1
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+24)))
	J = 0
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1708)))
	aG = *(*int64)(unsafe.Add(a, uint32(l0)))
	aH = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	K = J
	L = d
	v = J
y:
	l = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if uint32(l) < uint32(v) {
		goto d
	}
	ak = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = l
	if uint32(c) < uint32(l) {
		goto b
	}
	q = l + 1
	if uint32(q) < uint32(d) {
		goto b
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+36)) = uint8(I)
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 1
	al = *(*int32)(unsafe.Add(a, uint32(l1)+200))
	if al == 2 {
		goto r
	}
	Fn11702(m, b+40, u, l1+24, b+12, K)
	a = m.M
	N = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if N == 2 {
		goto d
	}
	if N != 1 {
		P = L
		Q = v
		goto z
	}
	am = *(*int32)(unsafe.Add(a, uint32(b)+44))
	r = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = k
	if uint32(c) < uint32(k) {
		goto f
	}
	if uint32(k+H) < uint32(r) {
		goto f
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+64)) = uint8(I)
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = am
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	if aj&H != 0 {
		goto q
	}
	if aG^2|aH == 0 {
		goto p
	}
	an = *(*int32)(unsafe.Add(a, uint32(l1)+584))
	if an == 2 {
		goto o
	}
	Fn11703(m, b+80, l0, l1+216, b+40)
	a = m.M
	O = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if O == 2 {
		goto d
	}
	if O != 1 {
		goto x
	}
	if l == -1 {
		goto w
	}
	ao = *(*int32)(unsafe.Add(a, uint32(b)+84))
	P = q
	Q = ao
z:
	if uint32(k) <= uint32(P) {
		goto v
	}
	if l == -1 {
		goto u
	}
	m.T0[G].(func(*base.Module, int32, int32, int32, int32, int32, int32))(m, b+40, F, p, c, q, k)
	a = m.M
	ap = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if ap != 0 {
		K = ak
		L = q
		v = Q
		goto y
	}
	goto c
	goto c
}
func Fn11796(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var z, b, c, l, A, n, B, p, C, o, D, E, F, G, H, I int32
	var J, K, L, e, h, q, r, N, O, i, s, P, Q, f, j, t int32
	var u, R, S, T, U, V, d, v, W, X, w, x, y, g, Y, Z int32
	var aa, ab, ac, ad, ae, af, ag, k int32
	var ah, ai int64
	z = m.G0
	b = z - 192
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c + 96
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	n = *(*int32)(unsafe.Add(a, uint32(A)+12))
	B = m.T0[n].(func(*base.Module, int32, int32, int32) int32)(m, l, 19778132, 10)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l1
	if B != 0 {
		d = 1
	} else {
		p = c + 8
		C = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
		if C&128 != 0 {
			O = m.T0[n].(func(*base.Module, int32, int32, int32) int32)(m, l, 19630306, 3)
			a = m.M
			if O != 0 {
				d = 1
			} else {
				ah = *(*int64)(unsafe.Add(a, uint32(l1)))
				i = 1
				*(*uint8)(unsafe.Add(a, uint32(b)+35)) = uint8(i)
				*(*int64)(unsafe.Add(a, uint32(b)+20)) = ah
				*(*int32)(unsafe.Add(a, uint32(b)+40)) = 19630584
				ai = *(*int64)(unsafe.Add(a, uint32(l1)+8))
				*(*int64)(unsafe.Add(a, uint32(b)+44)) = ai
				*(*int32)(unsafe.Add(a, uint32(b)+28)) = b + 35
				s = b + 20
				*(*int32)(unsafe.Add(a, uint32(b)+36)) = s
				P = Fn9216(m, s, 19776964, 6)
				a = m.M
				if P != 0 {
					d = i
				} else {
					Q = Fn9216(m, b+20, 19776222, 2)
					a = m.M
					if Q != 0 {
						d = i
					} else {
						*(*int32)(unsafe.Add(a, uint32(b)+188)) = 19776520
						*(*int32)(unsafe.Add(a, uint32(b)+180)) = 19778292
						f = 19777604
						*(*int32)(unsafe.Add(a, uint32(b)+172)) = f
						*(*int32)(unsafe.Add(a, uint32(b)+164)) = f
						*(*int32)(unsafe.Add(a, uint32(b)+156)) = f
						j = 19777636
						*(*int32)(unsafe.Add(a, uint32(b)+148)) = j
						*(*int32)(unsafe.Add(a, uint32(b)+140)) = j
						*(*int32)(unsafe.Add(a, uint32(b)+132)) = f
						*(*int32)(unsafe.Add(a, uint32(b)+124)) = f
						*(*int32)(unsafe.Add(a, uint32(b)+116)) = 19775300
						*(*int32)(unsafe.Add(a, uint32(b)+112)) = p
						*(*int32)(unsafe.Add(a, uint32(b)+108)) = j
						*(*int32)(unsafe.Add(a, uint32(b)+100)) = j
						*(*int32)(unsafe.Add(a, uint32(b)+92)) = 19778276
						*(*int32)(unsafe.Add(a, uint32(b)+84)) = 19776504
						*(*int32)(unsafe.Add(a, uint32(b)+76)) = f
						*(*int32)(unsafe.Add(a, uint32(b)+68)) = f
						*(*int32)(unsafe.Add(a, uint32(b)+60)) = 19777080
						*(*int32)(unsafe.Add(a, uint32(b)+176)) = c + 72
						*(*int32)(unsafe.Add(a, uint32(b)+168)) = c + 81
						*(*int32)(unsafe.Add(a, uint32(b)+160)) = c + 80
						*(*int32)(unsafe.Add(a, uint32(b)+152)) = c + 79
						*(*int32)(unsafe.Add(a, uint32(b)+144)) = c + 48
						*(*int32)(unsafe.Add(a, uint32(b)+136)) = c + 40
						*(*int32)(unsafe.Add(a, uint32(b)+128)) = c + 78
						*(*int32)(unsafe.Add(a, uint32(b)+120)) = c + 77
						*(*int32)(unsafe.Add(a, uint32(b)+104)) = c + 32
						*(*int32)(unsafe.Add(a, uint32(b)+96)) = c + 24
						*(*int32)(unsafe.Add(a, uint32(b)+88)) = c + 82
						t = 56
						*(*int32)(unsafe.Add(a, uint32(b)+80)) = c + t
						*(*int32)(unsafe.Add(a, uint32(b)+72)) = c + 76
						*(*int32)(unsafe.Add(a, uint32(b)+64)) = c + 75
						*(*int32)(unsafe.Add(a, uint32(b)+56)) = c + 74
						*(*int32)(unsafe.Add(a, uint32(b)+52)) = c + 16
						*(*int32)(unsafe.Add(a, uint32(b)+184)) = b + 52
						u = 17
						R = Fn9323(m, b+36, 19776536, 6, 19778452, u, b+t, u)
						a = m.M
						if R != 0 {
							d = i
						} else {
							S = *(*int32)(unsafe.Add(a, uint32(b)+36))
							T = *(*int32)(unsafe.Add(a, uint32(b)+40))
							U = *(*int32)(unsafe.Add(a, uint32(T)+12))
							V = m.T0[U].(func(*base.Module, int32, int32, int32) int32)(m, S, 19630309, 2)
							a = m.M
							d = V
						}
					}
				}
			}
		} else {
			o = 1
			D = m.T0[n].(func(*base.Module, int32, int32, int32) int32)(m, l, 19630303, 3)
			a = m.M
			if D != 0 {
				d = o
			} else {
				E = *(*int32)(unsafe.Add(a, uint32(l1)))
				F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
				G = *(*int32)(unsafe.Add(a, uint32(F)+12))
				H = m.T0[G].(func(*base.Module, int32, int32, int32) int32)(m, E, 19776964, 6)
				a = m.M
				if H != 0 {
					d = o
				} else {
					I = *(*int32)(unsafe.Add(a, uint32(l1)))
					J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
					K = *(*int32)(unsafe.Add(a, uint32(J)+12))
					L = m.T0[K].(func(*base.Module, int32, int32, int32) int32)(m, I, 19776222, 2)
					a = m.M
					if L != 0 {
						d = o
					} else {
						*(*int32)(unsafe.Add(a, uint32(b)+188)) = 19776520
						*(*int32)(unsafe.Add(a, uint32(b)+180)) = 19778292
						e = 19777604
						*(*int32)(unsafe.Add(a, uint32(b)+172)) = e
						*(*int32)(unsafe.Add(a, uint32(b)+164)) = e
						*(*int32)(unsafe.Add(a, uint32(b)+156)) = e
						h = 19777636
						*(*int32)(unsafe.Add(a, uint32(b)+148)) = h
						*(*int32)(unsafe.Add(a, uint32(b)+140)) = h
						*(*int32)(unsafe.Add(a, uint32(b)+132)) = e
						*(*int32)(unsafe.Add(a, uint32(b)+124)) = e
						*(*int32)(unsafe.Add(a, uint32(b)+116)) = 19775300
						*(*int32)(unsafe.Add(a, uint32(b)+112)) = p
						*(*int32)(unsafe.Add(a, uint32(b)+108)) = h
						*(*int32)(unsafe.Add(a, uint32(b)+100)) = h
						*(*int32)(unsafe.Add(a, uint32(b)+92)) = 19778276
						*(*int32)(unsafe.Add(a, uint32(b)+84)) = 19776504
						*(*int32)(unsafe.Add(a, uint32(b)+76)) = e
						*(*int32)(unsafe.Add(a, uint32(b)+68)) = e
						*(*int32)(unsafe.Add(a, uint32(b)+60)) = 19777080
						*(*int32)(unsafe.Add(a, uint32(b)+176)) = c + 72
						*(*int32)(unsafe.Add(a, uint32(b)+168)) = c + 81
						*(*int32)(unsafe.Add(a, uint32(b)+160)) = c + 80
						*(*int32)(unsafe.Add(a, uint32(b)+152)) = c + 79
						*(*int32)(unsafe.Add(a, uint32(b)+144)) = c + 48
						*(*int32)(unsafe.Add(a, uint32(b)+136)) = c + 40
						*(*int32)(unsafe.Add(a, uint32(b)+128)) = c + 78
						*(*int32)(unsafe.Add(a, uint32(b)+120)) = c + 77
						*(*int32)(unsafe.Add(a, uint32(b)+104)) = c + 32
						*(*int32)(unsafe.Add(a, uint32(b)+96)) = c + 24
						*(*int32)(unsafe.Add(a, uint32(b)+88)) = c + 82
						q = 56
						*(*int32)(unsafe.Add(a, uint32(b)+80)) = c + q
						*(*int32)(unsafe.Add(a, uint32(b)+72)) = c + 76
						*(*int32)(unsafe.Add(a, uint32(b)+64)) = c + 75
						*(*int32)(unsafe.Add(a, uint32(b)+56)) = c + 74
						*(*int32)(unsafe.Add(a, uint32(b)+36)) = c + 16
						*(*int32)(unsafe.Add(a, uint32(b)+184)) = b + 36
						r = 17
						N = Fn9323(m, l1, 19776536, 6, 19778452, r, b+q, r)
						a = m.M
						d = N
					}
				}
			}
		}
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+16)) = uint8(d)
	v = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+17)) = uint8(v)
	W = Fn8678(m, b+12, 19778142, 5, c+84, 4988)
	a = m.M
	X = Fn8678(m, W, 19778147, 11, b+8, 4989)
	a = m.M
	w = int32(*(*uint8)(unsafe.Add(a, uint32(b)+17)))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	y = w | x
	if w != v {
		k = y
	} else {
		if x&1 != 0 {
			k = y
		} else {
			g = *(*int32)(unsafe.Add(a, uint32(X)))
			Y = int32(*(*uint8)(unsafe.Add(a, uint32(g)+10)))
			if Y&128 != 0 {
				ad = *(*int32)(unsafe.Add(a, uint32(g)))
				ae = *(*int32)(unsafe.Add(a, uint32(g)+4))
				af = *(*int32)(unsafe.Add(a, uint32(ae)+12))
				ag = m.T0[af].(func(*base.Module, int32, int32, int32) int32)(m, ad, 19774971, 1)
				a = m.M
				k = ag
			} else {
				Z = *(*int32)(unsafe.Add(a, uint32(g)))
				aa = *(*int32)(unsafe.Add(a, uint32(g)+4))
				ab = *(*int32)(unsafe.Add(a, uint32(aa)+12))
				ac = m.T0[ab].(func(*base.Module, int32, int32, int32) int32)(m, Z, 19630533, 2)
				a = m.M
				k = ac
			}
		}
	}
	m.G0 = b + 192
	return k & 1
}
