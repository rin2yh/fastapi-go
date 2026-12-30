//go:build !arm64 && !amd64

package p48

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/guest/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p47"
	"unsafe"
)

func Fn2279(m *base.Module, l0 int32) {
	a := m.M
	var H, a7, I, a8, a9, J, ba, c, d, K, L, bb, N, bc, bd, O int64
	var be, e, f, P, Q, bf, R, bg, bh, S, bi, g, h, T, U, bj int64
	var V, bk, W, bl, X, bm, bn, Y, bo, i, j, Z, aa, bp, ab, bq int64
	var br, ac, bs, k, l, ad, ae, bt, af, bu, bv, ag, bw, n, o, ah int64
	var ai, bx, aj, by, bz, ak, bA, p, q, al, am, bB, an, bC, bD, ao int64
	var bE, r, s, ap, aq, bF, ar, bG, bH, as, bI, t, u, at, au, bJ int64
	var av, bK, aw, bL, ax, bM, ay, bN, az, bO, aA, bP, aB, bQ, aC, bR int64
	var aD, bS, aE, bT, aF, bU, aG, bV, aH, bW, aI, bX, aJ, bY, bZ, aK int64
	var b0, v, w, aL, aM, b1, aN, b2, b3, aO, b4, x, y, aP, aQ, b5 int64
	var aR, b6, b7, aS, b8, z, A, aT, aU, b9, aV, ca, cb, aW, cc, B int64
	var C, aX, aY, cd, aZ, ce, a0, cf, a1, cg, a2, ch, a3, ci, cj, a4 int64
	var ck, D, E, a5 int64
	var cl, cm, cn, co, cp, cq, cr, cs, ct, cu, cv, cw, cx, cy, cz, cA int32
	var cB, cC, cD, cE, cF, cG, cH, cI, cJ, cK, cL, cM, cN, cO, cP, cQ int32
	var cR, cS, cT, cU, cV, cW, cX, cY, cZ, c0, c1, c2, c3, c4, c5, c6 int32
	var c7, c8, c9, da, db, dc, dd, de, df, dg, dh, F, b, G, a6 int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = cl, cm, cn, co, cp, cq, cr, cs, ct, cu, cv, cw, cx, cy, cz, cA
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = cB, cC, cD, cE, cF, cG, cH, cI, cJ, cK, cL, cM, cN, cO, cP, cQ
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = cR, cS, cT, cU, cV, cW, cX, cY, cZ, c0, c1, c2, c3, c4, c5, c6
	_, _, _, _, _, _, _, _, _, _, _ = c7, c8, c9, da, db, dc, dd, de, df, dg, dh
	if l0 == 20199488 {
		goto a
	}
	H = *(*int64)(unsafe.Add(a, uint32(l0+8)))
	if H == 0 {
		goto b
	}
	cl = 0
	a7 = *(*int64)(unsafe.Add(a, _consts[0]))
	*(*int64)(unsafe.Add(a, _consts[0])) = a7 + H
b:
	cm = 0
	I = *(*int64)(unsafe.Add(a, _consts[1]))
	a8 = *(*int64)(unsafe.Add(a, uint32(l0+24)))
	*(*int64)(unsafe.Add(a, _consts[1])) = I + a8
	a9 = *(*int64)(unsafe.Add(a, uint32(l0+16)))
	J = I + a9
	ba = *(*int64)(unsafe.Add(a, _consts[2]))
	c = ba
c:
	if J <= c {
		goto d
	}
	cn = 0
	d = *(*int64)(unsafe.Add(a, _consts[2]))
	if d == c {
		goto e
	}
	K = d
f:
	*(*int64)(unsafe.Add(a, _consts[2])) = K
	if d != c {
		c = d
		goto c
	}
d:
	L = *(*int64)(unsafe.Add(a, uint32(l0+32)))
	if L == 0 {
		goto g
	}
	co = 0
	bb = *(*int64)(unsafe.Add(a, _consts[3]))
	*(*int64)(unsafe.Add(a, _consts[3])) = bb + L
g:
	cp = 0
	N = *(*int64)(unsafe.Add(a, _consts[4]))
	bc = *(*int64)(unsafe.Add(a, uint32(l0+48)))
	*(*int64)(unsafe.Add(a, _consts[4])) = N + bc
	bd = *(*int64)(unsafe.Add(a, uint32(l0+40)))
	O = N + bd
	be = *(*int64)(unsafe.Add(a, _consts[5]))
	e = be
h:
	if O <= e {
		goto i
	}
	cq = 0
	f = *(*int64)(unsafe.Add(a, _consts[5]))
	if f == e {
		goto j
	}
	P = f
k:
	*(*int64)(unsafe.Add(a, _consts[5])) = P
	if f != e {
		e = f
		goto h
	}
i:
	Q = *(*int64)(unsafe.Add(a, uint32(l0+56)))
	if Q == 0 {
		goto l
	}
	cr = 0
	bf = *(*int64)(unsafe.Add(a, _consts[6]))
	*(*int64)(unsafe.Add(a, _consts[6])) = bf + Q
l:
	cs = 0
	R = *(*int64)(unsafe.Add(a, _consts[7]))
	bg = *(*int64)(unsafe.Add(a, uint32(l0+72)))
	*(*int64)(unsafe.Add(a, _consts[7])) = R + bg
	bh = *(*int64)(unsafe.Add(a, uint32(l0+64)))
	S = R + bh
	bi = *(*int64)(unsafe.Add(a, _consts[8]))
	g = bi
m:
	if S <= g {
		goto n
	}
	ct = 0
	h = *(*int64)(unsafe.Add(a, _consts[8]))
	if h == g {
		goto o
	}
	T = h
p:
	*(*int64)(unsafe.Add(a, _consts[8])) = T
	if h != g {
		g = h
		goto m
	}
n:
	U = *(*int64)(unsafe.Add(a, uint32(l0+80)))
	if U == 0 {
		goto q
	}
	cu = 0
	bj = *(*int64)(unsafe.Add(a, _consts[9]))
	*(*int64)(unsafe.Add(a, _consts[9])) = bj + U
q:
	V = *(*int64)(unsafe.Add(a, uint32(l0+88)))
	if V == 0 {
		goto r
	}
	cv = 0
	bk = *(*int64)(unsafe.Add(a, _consts[10]))
	*(*int64)(unsafe.Add(a, _consts[10])) = bk + V
r:
	W = *(*int64)(unsafe.Add(a, uint32(l0+96)))
	if W == 0 {
		goto s
	}
	cw = 0
	bl = *(*int64)(unsafe.Add(a, _consts[11]))
	*(*int64)(unsafe.Add(a, _consts[11])) = bl + W
s:
	cx = 0
	X = *(*int64)(unsafe.Add(a, _consts[12]))
	bm = *(*int64)(unsafe.Add(a, uint32(l0+112)))
	*(*int64)(unsafe.Add(a, _consts[12])) = X + bm
	bn = *(*int64)(unsafe.Add(a, uint32(l0+104)))
	Y = X + bn
	bo = *(*int64)(unsafe.Add(a, _consts[13]))
	i = bo
t:
	if Y <= i {
		goto u
	}
	cy = 0
	j = *(*int64)(unsafe.Add(a, _consts[13]))
	if j == i {
		goto v
	}
	Z = j
w:
	*(*int64)(unsafe.Add(a, _consts[13])) = Z
	if j != i {
		i = j
		goto t
	}
u:
	aa = *(*int64)(unsafe.Add(a, uint32(l0+120)))
	if aa == 0 {
		goto x
	}
	cz = 0
	bp = *(*int64)(unsafe.Add(a, _consts[14]))
	*(*int64)(unsafe.Add(a, _consts[14])) = bp + aa
x:
	cA = 0
	ab = *(*int64)(unsafe.Add(a, _consts[15]))
	bq = *(*int64)(unsafe.Add(a, uint32(l0+136)))
	*(*int64)(unsafe.Add(a, _consts[15])) = ab + bq
	br = *(*int64)(unsafe.Add(a, uint32(l0+128)))
	ac = ab + br
	bs = *(*int64)(unsafe.Add(a, _consts[16]))
	k = bs
y:
	if ac <= k {
		goto z
	}
	cB = 0
	l = *(*int64)(unsafe.Add(a, _consts[16]))
	if l == k {
		goto A
	}
	ad = l
B:
	*(*int64)(unsafe.Add(a, _consts[16])) = ad
	if l != k {
		k = l
		goto y
	}
z:
	ae = *(*int64)(unsafe.Add(a, uint32(l0+144)))
	if ae == 0 {
		goto C
	}
	cC = 0
	bt = *(*int64)(unsafe.Add(a, _consts[17]))
	*(*int64)(unsafe.Add(a, _consts[17])) = bt + ae
C:
	cD = 0
	af = *(*int64)(unsafe.Add(a, _consts[18]))
	bu = *(*int64)(unsafe.Add(a, uint32(l0+160)))
	*(*int64)(unsafe.Add(a, _consts[18])) = af + bu
	bv = *(*int64)(unsafe.Add(a, uint32(l0+152)))
	ag = af + bv
	bw = *(*int64)(unsafe.Add(a, _consts[19]))
	n = bw
D:
	if ag <= n {
		goto E
	}
	cE = 0
	o = *(*int64)(unsafe.Add(a, _consts[19]))
	if o == n {
		goto F
	}
	ah = o
G:
	*(*int64)(unsafe.Add(a, _consts[19])) = ah
	if o != n {
		n = o
		goto D
	}
E:
	ai = *(*int64)(unsafe.Add(a, uint32(l0+168)))
	if ai == 0 {
		goto H
	}
	cF = 0
	bx = *(*int64)(unsafe.Add(a, _consts[20]))
	*(*int64)(unsafe.Add(a, _consts[20])) = bx + ai
H:
	cG = 0
	aj = *(*int64)(unsafe.Add(a, _consts[21]))
	by = *(*int64)(unsafe.Add(a, uint32(l0+184)))
	*(*int64)(unsafe.Add(a, _consts[21])) = aj + by
	bz = *(*int64)(unsafe.Add(a, uint32(l0+176)))
	ak = aj + bz
	bA = *(*int64)(unsafe.Add(a, _consts[22]))
	p = bA
I:
	if ak <= p {
		goto J
	}
	cH = 0
	q = *(*int64)(unsafe.Add(a, _consts[22]))
	if q == p {
		goto K
	}
	al = q
L:
	*(*int64)(unsafe.Add(a, _consts[22])) = al
	if q != p {
		p = q
		goto I
	}
J:
	am = *(*int64)(unsafe.Add(a, uint32(l0+192)))
	if am == 0 {
		goto M
	}
	cI = 0
	bB = *(*int64)(unsafe.Add(a, _consts[23]))
	*(*int64)(unsafe.Add(a, _consts[23])) = bB + am
M:
	cJ = 0
	an = *(*int64)(unsafe.Add(a, _consts[24]))
	bC = *(*int64)(unsafe.Add(a, uint32(l0+208)))
	*(*int64)(unsafe.Add(a, _consts[24])) = an + bC
	bD = *(*int64)(unsafe.Add(a, uint32(l0+200)))
	ao = an + bD
	bE = *(*int64)(unsafe.Add(a, _consts[25]))
	r = bE
N:
	if ao <= r {
		goto O
	}
	cK = 0
	s = *(*int64)(unsafe.Add(a, _consts[25]))
	if s == r {
		goto P
	}
	ap = s
Q:
	*(*int64)(unsafe.Add(a, _consts[25])) = ap
	if s != r {
		r = s
		goto N
	}
O:
	aq = *(*int64)(unsafe.Add(a, uint32(l0+216)))
	if aq == 0 {
		goto R
	}
	cL = 0
	bF = *(*int64)(unsafe.Add(a, _consts[26]))
	*(*int64)(unsafe.Add(a, _consts[26])) = bF + aq
R:
	cM = 0
	ar = *(*int64)(unsafe.Add(a, _consts[27]))
	bG = *(*int64)(unsafe.Add(a, uint32(l0+232)))
	*(*int64)(unsafe.Add(a, _consts[27])) = ar + bG
	bH = *(*int64)(unsafe.Add(a, uint32(l0+224)))
	as = ar + bH
	bI = *(*int64)(unsafe.Add(a, _consts[28]))
	t = bI
S:
	if as <= t {
		goto T
	}
	cN = 0
	u = *(*int64)(unsafe.Add(a, _consts[28]))
	if u == t {
		goto U
	}
	at = u
V:
	*(*int64)(unsafe.Add(a, _consts[28])) = at
	if u != t {
		t = u
		goto S
	}
T:
	au = *(*int64)(unsafe.Add(a, uint32(l0+240)))
	if au == 0 {
		goto W
	}
	cO = 0
	bJ = *(*int64)(unsafe.Add(a, _consts[29]))
	*(*int64)(unsafe.Add(a, _consts[29])) = bJ + au
W:
	av = *(*int64)(unsafe.Add(a, uint32(l0+248)))
	if av == 0 {
		goto X
	}
	cP = 0
	bK = *(*int64)(unsafe.Add(a, _consts[30]))
	*(*int64)(unsafe.Add(a, _consts[30])) = bK + av
X:
	aw = *(*int64)(unsafe.Add(a, uint32(l0+256)))
	if aw == 0 {
		goto Y
	}
	cQ = 0
	bL = *(*int64)(unsafe.Add(a, _consts[31]))
	*(*int64)(unsafe.Add(a, _consts[31])) = bL + aw
Y:
	ax = *(*int64)(unsafe.Add(a, uint32(l0+264)))
	if ax == 0 {
		goto Z
	}
	cR = 0
	bM = *(*int64)(unsafe.Add(a, _consts[32]))
	*(*int64)(unsafe.Add(a, _consts[32])) = bM + ax
Z:
	ay = *(*int64)(unsafe.Add(a, uint32(l0+272)))
	if ay == 0 {
		goto aa
	}
	cS = 0
	bN = *(*int64)(unsafe.Add(a, _consts[33]))
	*(*int64)(unsafe.Add(a, _consts[33])) = bN + ay
aa:
	az = *(*int64)(unsafe.Add(a, uint32(l0+280)))
	if az == 0 {
		goto ab
	}
	cT = 0
	bO = *(*int64)(unsafe.Add(a, _consts[34]))
	*(*int64)(unsafe.Add(a, _consts[34])) = bO + az
ab:
	aA = *(*int64)(unsafe.Add(a, uint32(l0+288)))
	if aA == 0 {
		goto ac
	}
	cU = 0
	bP = *(*int64)(unsafe.Add(a, _consts[35]))
	*(*int64)(unsafe.Add(a, _consts[35])) = bP + aA
ac:
	aB = *(*int64)(unsafe.Add(a, uint32(l0+296)))
	if aB == 0 {
		goto ad
	}
	cV = 0
	bQ = *(*int64)(unsafe.Add(a, _consts[36]))
	*(*int64)(unsafe.Add(a, _consts[36])) = bQ + aB
ad:
	aC = *(*int64)(unsafe.Add(a, uint32(l0+304)))
	if aC == 0 {
		goto ae
	}
	cW = 0
	bR = *(*int64)(unsafe.Add(a, _consts[37]))
	*(*int64)(unsafe.Add(a, _consts[37])) = bR + aC
ae:
	aD = *(*int64)(unsafe.Add(a, uint32(l0+312)))
	if aD == 0 {
		goto af
	}
	cX = 0
	bS = *(*int64)(unsafe.Add(a, _consts[38]))
	*(*int64)(unsafe.Add(a, _consts[38])) = bS + aD
af:
	aE = *(*int64)(unsafe.Add(a, uint32(l0+320)))
	if aE == 0 {
		goto ag
	}
	cY = 0
	bT = *(*int64)(unsafe.Add(a, _consts[39]))
	*(*int64)(unsafe.Add(a, _consts[39])) = bT + aE
ag:
	aF = *(*int64)(unsafe.Add(a, uint32(l0+328)))
	if aF == 0 {
		goto ah
	}
	cZ = 0
	bU = *(*int64)(unsafe.Add(a, _consts[40]))
	*(*int64)(unsafe.Add(a, _consts[40])) = bU + aF
ah:
	aG = *(*int64)(unsafe.Add(a, uint32(l0+336)))
	if aG == 0 {
		goto ai
	}
	c0 = 0
	bV = *(*int64)(unsafe.Add(a, _consts[41]))
	*(*int64)(unsafe.Add(a, _consts[41])) = bV + aG
ai:
	aH = *(*int64)(unsafe.Add(a, uint32(l0+344)))
	if aH == 0 {
		goto aj
	}
	c1 = 0
	bW = *(*int64)(unsafe.Add(a, _consts[42]))
	*(*int64)(unsafe.Add(a, _consts[42])) = bW + aH
aj:
	aI = *(*int64)(unsafe.Add(a, uint32(l0+352)))
	if aI == 0 {
		goto ak
	}
	c2 = 0
	bX = *(*int64)(unsafe.Add(a, _consts[43]))
	*(*int64)(unsafe.Add(a, _consts[43])) = bX + aI
ak:
	c3 = 0
	aJ = *(*int64)(unsafe.Add(a, _consts[44]))
	bY = *(*int64)(unsafe.Add(a, uint32(l0+368)))
	*(*int64)(unsafe.Add(a, _consts[44])) = aJ + bY
	bZ = *(*int64)(unsafe.Add(a, uint32(l0+360)))
	aK = aJ + bZ
	b0 = *(*int64)(unsafe.Add(a, _consts[45]))
	v = b0
al:
	if aK <= v {
		goto am
	}
	c4 = 0
	w = *(*int64)(unsafe.Add(a, _consts[45]))
	if w == v {
		goto an
	}
	aL = w
ao:
	*(*int64)(unsafe.Add(a, _consts[45])) = aL
	if w != v {
		v = w
		goto al
	}
am:
	aM = *(*int64)(unsafe.Add(a, uint32(l0+376)))
	if aM == 0 {
		goto ap
	}
	c5 = 0
	b1 = *(*int64)(unsafe.Add(a, _consts[46]))
	*(*int64)(unsafe.Add(a, _consts[46])) = b1 + aM
ap:
	c6 = 0
	aN = *(*int64)(unsafe.Add(a, _consts[47]))
	b2 = *(*int64)(unsafe.Add(a, uint32(l0+392)))
	*(*int64)(unsafe.Add(a, _consts[47])) = aN + b2
	b3 = *(*int64)(unsafe.Add(a, uint32(l0+384)))
	aO = aN + b3
	b4 = *(*int64)(unsafe.Add(a, _consts[48]))
	x = b4
aq:
	if aO <= x {
		goto ar
	}
	c7 = 0
	y = *(*int64)(unsafe.Add(a, _consts[48]))
	if y == x {
		goto as
	}
	aP = y
at:
	*(*int64)(unsafe.Add(a, _consts[48])) = aP
	if y != x {
		x = y
		goto aq
	}
ar:
	aQ = *(*int64)(unsafe.Add(a, uint32(l0+400)))
	if aQ == 0 {
		goto au
	}
	c8 = 0
	b5 = *(*int64)(unsafe.Add(a, _consts[49]))
	*(*int64)(unsafe.Add(a, _consts[49])) = b5 + aQ
au:
	c9 = 0
	aR = *(*int64)(unsafe.Add(a, _consts[50]))
	b6 = *(*int64)(unsafe.Add(a, uint32(l0+416)))
	*(*int64)(unsafe.Add(a, _consts[50])) = aR + b6
	b7 = *(*int64)(unsafe.Add(a, uint32(l0+408)))
	aS = aR + b7
	b8 = *(*int64)(unsafe.Add(a, _consts[51]))
	z = b8
av:
	if aS <= z {
		goto aw
	}
	da = 0
	A = *(*int64)(unsafe.Add(a, _consts[51]))
	if A == z {
		goto ax
	}
	aT = A
ay:
	*(*int64)(unsafe.Add(a, _consts[51])) = aT
	if A != z {
		z = A
		goto av
	}
aw:
	aU = *(*int64)(unsafe.Add(a, uint32(l0+424)))
	if aU == 0 {
		goto az
	}
	db = 0
	b9 = *(*int64)(unsafe.Add(a, _consts[52]))
	*(*int64)(unsafe.Add(a, _consts[52])) = b9 + aU
az:
	dc = 0
	aV = *(*int64)(unsafe.Add(a, _consts[53]))
	ca = *(*int64)(unsafe.Add(a, uint32(l0+440)))
	*(*int64)(unsafe.Add(a, _consts[53])) = aV + ca
	cb = *(*int64)(unsafe.Add(a, uint32(l0+432)))
	aW = aV + cb
	cc = *(*int64)(unsafe.Add(a, _consts[54]))
	B = cc
aA:
	if aW <= B {
		goto aB
	}
	dd = 0
	C = *(*int64)(unsafe.Add(a, _consts[54]))
	if C == B {
		goto aC
	}
	aX = C
aD:
	*(*int64)(unsafe.Add(a, _consts[54])) = aX
	if C != B {
		B = C
		goto aA
	}
aB:
	aY = *(*int64)(unsafe.Add(a, uint32(l0+448)))
	if aY == 0 {
		goto aE
	}
	de = 0
	cd = *(*int64)(unsafe.Add(a, _consts[55]))
	*(*int64)(unsafe.Add(a, _consts[55])) = cd + aY
aE:
	aZ = *(*int64)(unsafe.Add(a, uint32(l0+456)))
	if aZ == 0 {
		goto aF
	}
	df = 0
	ce = *(*int64)(unsafe.Add(a, _consts[56]))
	*(*int64)(unsafe.Add(a, _consts[56])) = ce + aZ
aF:
	a0 = *(*int64)(unsafe.Add(a, uint32(l0+464)))
	if a0 == 0 {
		goto aG
	}
	dg = 0
	cf = *(*int64)(unsafe.Add(a, _consts[57]))
	*(*int64)(unsafe.Add(a, _consts[57])) = cf + a0
aG:
	a1 = *(*int64)(unsafe.Add(a, uint32(l0+472)))
	if a1 == 0 {
		goto aH
	}
	dh = 0
	cg = *(*int64)(unsafe.Add(a, _consts[58]))
	*(*int64)(unsafe.Add(a, _consts[58])) = cg + a1
aH:
	F = 0
aI:
	b = F * 24
	G = l0 + 2384 + b
	a2 = *(*int64)(unsafe.Add(a, uint32(G)))
	if a2 == 0 {
		goto aJ
	}
	ch = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = ch + a2
aJ:
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	ci = *(*int64)(unsafe.Add(a, uint32(G+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = a3 + ci
	cj = *(*int64)(unsafe.Add(a, uint32(G+8)))
	a4 = a3 + cj
	ck = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	D = ck
aK:
	if a4 <= D {
		goto aL
	}
	E = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	if E == D {
		goto aM
	}
	a5 = E
aN:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = a5
	if E != D {
		D = E
		goto aK
	}
aL:
	a6 = F + 1
	if a6 != 74 {
		F = a6
		goto aI
	}
	base.MemoryFill(m, l0, int32(0), int32(4160))
a:
	return
e:
	K = J
	goto f
j:
	P = O
	goto k
o:
	T = S
	goto p
v:
	Z = Y
	goto w
A:
	ad = ac
	goto B
F:
	ah = ag
	goto G
K:
	al = ak
	goto L
P:
	ap = ao
	goto Q
U:
	at = as
	goto V
an:
	aL = aK
	goto ao
as:
	aP = aO
	goto at
ax:
	aT = aS
	goto ay
aC:
	aX = aW
	goto aD
aM:
	a5 = a4
	goto aN
}
func Fn2291(m *base.Module) int64 {
	a := m.M
	var H, b, I, f, J, i, j, k, K, L, N, O, l, c, P, Q int32
	var R, S, g, T, n, o, p, U, V, W, X, q, d, Y, Z, aa int32
	var ab, h, ac, r, s, t, ad, ae, af, ag, u, e, ah, ai, aj int32
	var ak, v, w, x, al, am, an, ao, ap, y, z, A, B, aq, ar, as int64
	var at, au, C, D, E, F, av, aw, ax, ay, az, G int64
	_, _, _, _, _, _ = N, P, W, Y, af, ah
	H = m.G0
	b = H - 16
	m.G0 = b
	ak = *(*int64)(unsafe.Add(a, _consts[62]))
	if ak != 0 {
	} else {
		I = m.G0
		f = I - 16
		m.G0 = f
		J = *(*int32)(unsafe.Add(a, _consts[63]))
		i = Fn12342(m, J, 1, f+8)
		a = m.M
		if i == 0 {
			j = 0
			*(*int32)(unsafe.Add(a, uint32(b)+12)) = j
			v = *(*int64)(unsafe.Add(a, uint32(f)+8))
			w = 1000000000
			x = base.I64_div_u_s(v, w)
			*(*int64)(unsafe.Add(a, uint32(b))) = x
			al = v - x*w
			*(*uint32)(unsafe.Add(a, uint32(b)+8)) = uint32(al)
			k = j
		} else {
			*(*int32)(unsafe.Add(a, _consts[64])) = i
			k = -1
		}
		m.G0 = f + 16
		if k != 0 {
			N = 0
			O = m.G0
			l = 16
			c = O - l
			m.G0 = c
			P = Fn12324(m, 20130272, c)
			a = m.M
			an = *(*int64)(unsafe.Add(a, _consts[65]))
			ao = *(*int64)(unsafe.Add(a, uint32(c)))
			Q = *(*int32)(unsafe.Add(a, _consts[66]))
			R = *(*int32)(unsafe.Add(a, uint32(c)+8))
			m.G0 = c + l
			ap = base.I64_div_s(base.I64_trunc_sat_f64_s(base.F64_add(base.F64_sub(base.F64_mul(base.F64_convert_i64_s(ao-an), float64(1e+09)), base.F64_convert_i32_s(Q)), base.F64_convert_i32_s(R))), int64(1000000))
			y = ap
		} else {
			am = *(*int64)(unsafe.Add(a, uint32(b)))
			K = *(*int32)(unsafe.Add(a, uint32(b)+8))
			L = base.I32_div_s(K, int32(1000000))
			y = am*1000 + base.I64_extend_i32_s(L)
		}
		S = m.G0
		g = S - 16
		m.G0 = g
		T = *(*int32)(unsafe.Add(a, _consts[63]))
		n = Fn12342(m, T, 1, g+8)
		a = m.M
		if n == 0 {
			o = 0
			*(*int32)(unsafe.Add(a, uint32(b)+12)) = o
			z = *(*int64)(unsafe.Add(a, uint32(g)+8))
			A = 1000000000
			B = base.I64_div_u_s(z, A)
			*(*int64)(unsafe.Add(a, uint32(b))) = B
			aq = z - B*A
			*(*uint32)(unsafe.Add(a, uint32(b)+8)) = uint32(aq)
			p = o
		} else {
			*(*int32)(unsafe.Add(a, _consts[64])) = n
			p = -1
		}
		m.G0 = g + 16
		if p != 0 {
			W = 0
			X = m.G0
			q = 16
			d = X - q
			m.G0 = d
			Y = Fn12324(m, 20130272, d)
			a = m.M
			as = *(*int64)(unsafe.Add(a, _consts[65]))
			at = *(*int64)(unsafe.Add(a, uint32(d)))
			Z = *(*int32)(unsafe.Add(a, _consts[66]))
			aa = *(*int32)(unsafe.Add(a, uint32(d)+8))
			m.G0 = d + q
			au = base.I64_div_s(base.I64_trunc_sat_f64_s(base.F64_add(base.F64_sub(base.F64_mul(base.F64_convert_i64_s(at-as), float64(1e+09)), base.F64_convert_i32_s(Z)), base.F64_convert_i32_s(aa))), int64(1000000))
			C = au
		} else {
			ar = *(*int64)(unsafe.Add(a, uint32(b)))
			U = *(*int32)(unsafe.Add(a, uint32(b)+8))
			V = base.I32_div_s(U, int32(1000000))
			C = ar*1000 + base.I64_extend_i32_s(V)
		}
		*(*int64)(unsafe.Add(a, _consts[62])) = C - y
	}
	ab = m.G0
	h = ab - 16
	m.G0 = h
	ac = *(*int32)(unsafe.Add(a, _consts[63]))
	r = Fn12342(m, ac, 1, h+8)
	a = m.M
	if r == 0 {
		s = 0
		*(*int32)(unsafe.Add(a, uint32(b)+12)) = s
		D = *(*int64)(unsafe.Add(a, uint32(h)+8))
		E = 1000000000
		F = base.I64_div_u_s(D, E)
		*(*int64)(unsafe.Add(a, uint32(b))) = F
		av = D - F*E
		*(*uint32)(unsafe.Add(a, uint32(b)+8)) = uint32(av)
		t = s
	} else {
		*(*int32)(unsafe.Add(a, _consts[64])) = r
		t = -1
	}
	m.G0 = h + 16
	if t != 0 {
		af = 0
		ag = m.G0
		u = 16
		e = ag - u
		m.G0 = e
		ah = Fn12324(m, 20130272, e)
		a = m.M
		ax = *(*int64)(unsafe.Add(a, _consts[65]))
		ay = *(*int64)(unsafe.Add(a, uint32(e)))
		ai = *(*int32)(unsafe.Add(a, _consts[66]))
		aj = *(*int32)(unsafe.Add(a, uint32(e)+8))
		m.G0 = e + u
		az = base.I64_div_s(base.I64_trunc_sat_f64_s(base.F64_add(base.F64_sub(base.F64_mul(base.F64_convert_i64_s(ay-ax), float64(1e+09)), base.F64_convert_i32_s(ai)), base.F64_convert_i32_s(aj))), int64(1000000))
		G = az
	} else {
		aw = *(*int64)(unsafe.Add(a, uint32(b)))
		ad = *(*int32)(unsafe.Add(a, uint32(b)+8))
		ae = base.I32_div_s(ad, int32(1000000))
		G = aw*1000 + base.I64_extend_i32_s(ae)
	}
	m.G0 = b + 16
	return G
}
func Fn3142(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cC, b, aK, aL, aM, af, v, aN, w, aO, cD, ag, cE, h, aP, ah int32
	var aQ, aR, aS, ai, x, D, E, F, o, cF, cG, cH, d, cI, aT, aU int32
	var cJ, cK, aj, cL, cM, cN, cO, e, aV, aW, cP, aX, y, cQ, cR, cS int32
	var cT, cU, ak, al, aY, cV, i, am, G, an, g, p, cW, cX, cY, z int32
	var cZ, ao, c0, c1, aZ, a0, a1, a2, c2, A, ap, aq, c3, a3, a4, a5 int32
	var H, c4, c5, I, J, ar, c6, a6, c7, c8, c9, da, a7, q, db, dc int32
	var a8, dd, de, r, as, df, dg, at, a9, ba, au, av, K, bb, bc, L int32
	var bd, be, aw, ax, N, bf, dh, s, bg, bh, di, bi, dj, dk, O, bj int32
	var bk, c, bl, dl, dm, bm, dn, bn, do, bo, dp, bp, P, bq, br, bs int32
	var dq, bt, dr, Q, j, ds, dt, du, dv, dw, dx, bu, dy, dz, t, ay int32
	var dA, dB, B, az, bv, dC, dD, dE, bw, dF, dG, dH, bx, dI, by, dJ int32
	var R, k, dK, dL, bz, dM, dN, u, aA, dO, dP, dQ, C, dR, S, l int32
	var bA, bB, bC, bD, bE, aB, dS, dT, bF, dU, dV, dW, bG, bH, bI, bJ int32
	var bK, bL, bM, bN, bO, bP, dX, bQ, bR, dY, dZ, bS, bT, bU, d0, bV int32
	var d1, d2, bW, bX, d3, bY, d4, bZ, aC, T, b0, b1, b2, b3, U, b4 int32
	var b5, d5, b6, d6, d7, d8, aD, aE, V, b7, b8, W, b9, ca, X, cb int32
	var cc, Y, cd, ce, Z, cf, cg, d9, ea, ch, aF, ci, eb, cj, ck, ec int32
	var ed, ee, ef, cl, eg, cm, aG, eh, ei, cn, ej, aH, ek, aa, co, cp int32
	var ab, cq, cr, aI, f, aJ, cs, ct, el, cu, em, en, cv, cw, cx, cy int32
	var eo, ac, cz, ad, cA, cB, n int32
	var ae int64
	_ = dv
	cC = m.G0
	b = cC - 80
	m.G0 = b
	if l2 != 0 {
		goto K
	}
	switch l1 {
	case 0:
		n = 20275416
		goto e
	case 1:
		goto L
	default:
	}
	af = l0 + l1
	v = l0
M:
	aN = 127
	if uint32(af) <= uint32(v) {
		h = aN
		goto w
	}
	if v&3 == 0 {
		goto N
	}
	ag = v
O:
	cE = int32(*(*int8)(unsafe.Add(a, uint32(ag))))
	if -1 < cE {
		v = ag + 1
		goto M
	}
P:
	h = 255
w:
	if l1 != 0 {
		goto Q
	}
	e = 20275416
c:
	if e == 0 {
		goto x
	}
	aV = *(*int32)(unsafe.Add(a, uint32(e+16)))
	if aV&32 == 0 {
		goto R
	}
	if aV&64 != 0 {
		goto S
	}
	aW = 28
T:
	aX = e + aW
U:
	if l1 == 0 {
		n = e
		goto e
	}
	base.MemoryCopy(m, aX, l0, l1)
	n = e
e:
	m.G0 = b + 80
	return n
x:
	n = 0
	goto e
K:
	if l1 != 0 {
		goto V
	}
	n = 20275416
	goto e
L:
	aK = int32(*(*int8)(unsafe.Add(a, uint32(l0))))
	aL = aK & 255
	if aK < 0 {
		goto W
	}
	aM = aL*24 + 20302276
X:
	n = aM
	goto e
W:
	aM = aL<<5 + 20301252
	goto X
N:
	w = v
Y:
	aO = w + 4
	if uint32(af) < uint32(aO) {
		goto Z
	}
	cD = *(*int32)(unsafe.Add(a, uint32(w)))
	if cD&-2139062144 == 0 {
		w = aO
		goto Y
	}
	goto P
Z:
	if w == af {
		h = aN
		goto w
	}
	ag = w
	goto O
Q:
	if 128 <= uint32(h) {
		goto aa
	}
	aP = 1
	x = 20
	D = aP
	E = 0
	F = 64
	o = aP
j:
	if -1 < l1 {
		goto ab
	}
	cF = 0
	cG = *(*int32)(unsafe.Add(a, _consts[67]))
	Fn4116(m, cG, 16786371)
	a = m.M
	e = cF
	goto c
ac:
	cN = 0
	cO = *(*int32)(unsafe.Add(a, _consts[67]))
	Fn4116(m, cO, 16786321)
	a = m.M
	e = cN
	goto c
aa:
	ah = 28
	if !(256 <= uint32(h)) {
		aQ = 1
		aR = 0
		x = ah
		D = aQ
		E = aR
		F = aR
		o = aQ
		goto j
	}
	if !(65536 <= uint32(h)) {
		aS = 0
		x = ah
		D = aS
		E = 1
		F = aS
		o = 2
		goto j
	}
	if 1114112 <= uint32(h) {
		goto ac
	}
	ai = 0
	x = ah
	D = ai
	E = ai
	F = ai
	o = 4
	goto j
ab:
	if !(uint32(l1) < uint32(int32(uint32(x^2147483647)>>(uint(base.I32_ctz(o))%32)))) {
		cH = Fn4137(m)
		a = m.M
		e = cH
		goto c
	}
	d = Fn2372(m, x+o*(l1+1))
	a = m.M
	if d == 0 {
		cI = Fn4137(m)
		a = m.M
		e = cI
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(d+4))) = 20225472
	aT = *(*int32)(unsafe.Add(a, _consts[68]))
	if 1073741823 < aT {
		goto ad
	}
	*(*int32)(unsafe.Add(a, _consts[68])) = aT + 1
ad:
	Fn2197(m, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(d+8))) = l1
	aU = d + 16
	cJ = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = cJ&-256 | o<<2 | F | 32
	if !(127 < uint32(h)) {
		cK = 0
		*(*uint8)(unsafe.Add(a, uint32(d+20+l1))) = uint8(cK)
		e = d
		goto c
	}
	aj = d + 28
	if D != 0 {
		cL = 0
		*(*uint8)(unsafe.Add(a, uint32(aj+l1))) = uint8(cL)
		*(*int64)(unsafe.Add(a, uint32(d+20))) = 0
		e = d
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(d+20))) = 0
	if E != 0 {
		cM = 0
		*(*uint16)(unsafe.Add(a, uint32(aj+l1<<1))) = uint16(cM)
		e = d
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(aj+l1<<2))) = 0
	e = d
	goto c
R:
	cP = *(*int32)(unsafe.Add(a, uint32(e+28)))
	aX = cP
	goto U
S:
	aW = 20
	goto T
V:
	y = b + 12
	ae = 0
	*(*int64)(unsafe.Add(a, uint32(y)+24)) = ae
	*(*int32)(unsafe.Add(a, uint32(y)+32)) = 0
	*(*int64)(unsafe.Add(a, uint32(y)+16)) = ae
	*(*int64)(unsafe.Add(a, uint32(y)+8)) = ae
	*(*int64)(unsafe.Add(a, uint32(y))) = ae
	*(*int32)(unsafe.Add(a, uint32(b+40))) = 127
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l1
	cQ = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if uint32(cQ) < 127 {
		goto ae
	}
	cR = *(*int32)(unsafe.Add(a, uint32(b)+28))
	cS = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if l1 <= cR-cS {
		goto af
	}
ae:
	cT = Fn2996(m, b+12, l1, 127)
	a = m.M
	if cT == -1 {
		goto a
	}
af:
	cU = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	if cU != 20225472 {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = l0
	ak = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ak
	al = *(*int32)(unsafe.Add(a, uint32(l2+16)))
	if al&32 == ak {
		goto ah
	}
	if al&64 != 0 {
		goto ai
	}
	aY = 28
aj:
	i = l2 + aY
ak:
	am = *(*int32)(unsafe.Add(a, uint32(l2+8)))
	G = l0 + l1
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = G
	an = int32(uint32(al)>>2) & 7
	if an != 1 {
		goto al
	}
	if 255 < am {
		goto am
	}
al:
	if uint32(G) <= uint32(l0) {
		goto g
	}
	g = l0
	p = G
an:
	if base.B2i32(an == 2)&base.B2i32(255 < am) == 0 {
		goto ao
	}
	cW = *(*int32)(unsafe.Add(a, uint32(b)+20))
	switch cW + -1 {
	case 0:
		goto ap
	case 1:
		goto aq
	default:
	}
ao:
	H = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if am <= H {
		ar = g
		goto k
	}
	switch an + -1 {
	case 0:
		goto ar
	case 1:
		goto as
	default:
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(i+H<<2)))
	I = g
	J = c5
y:
	if J == 65534 {
		ar = I
		goto k
	}
	a7 = I
	q = J
at:
	db = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if uint32(db) < uint32(q) {
		goto au
	}
	dc = *(*int32)(unsafe.Add(a, uint32(b)+28))
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if 0 < dc-a8 {
		r = a8
		goto av
	}
au:
	dd = Fn2996(m, b+12, 1, q)
	a = m.M
	if dd < 0 {
		goto l
	}
	de = *(*int32)(unsafe.Add(a, uint32(b)+32))
	r = de
av:
	as = *(*int32)(unsafe.Add(a, uint32(b)+16))
	df = *(*int32)(unsafe.Add(a, uint32(b)+20))
	switch df + -1 {
	case 0:
		goto aw
	case 1:
		goto ax
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(as+r<<2))) = q
	at = r
z:
	a9 = 1
	ba = a7 + a9
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ba
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = at + a9
	au = ba
	av = p
ay:
	if uint32(au) < uint32(av) {
		g = au
		p = av
		goto an
	}
g:
	K = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if K == 0 {
		goto m
	}
	bb = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bb {
		goto m
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bc
	if bc != 0 {
		goto m
	}
	Fn2144(m, K)
	a = m.M
m:
	L = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if L == 0 {
		goto b
	}
	bd = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bd {
		goto b
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = be
	if be != 0 {
		goto b
	}
	Fn2144(m, L)
	a = m.M
b:
	aI = b + 12
	f = *(*int32)(unsafe.Add(a, uint32(aI)))
	aJ = *(*int32)(unsafe.Add(a, uint32(b+32)))
	if aJ != 0 {
		goto az
	}
	if f == 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = 0
	cs = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cs {
		goto n
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ct
	if ct != 0 {
		goto n
	}
	Fn2144(m, f)
	a = m.M
n:
	el = Fn3036(m)
	a = m.M
	ac = el
o:
	n = ac
	goto e
a:
	cz = b + 12
	ad = *(*int32)(unsafe.Add(a, uint32(cz)))
	if ad == 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(cz))) = 0
	cA = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cA {
		goto p
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = cB
	if cB != 0 {
		goto p
	}
	Fn2144(m, ad)
	a = m.M
p:
	goto x
l:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if aa == 0 {
		goto q
	}
	co = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < co {
		goto q
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = cp
	if cp != 0 {
		goto q
	}
	Fn2144(m, aa)
	a = m.M
q:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if ab == 0 {
		goto a
	}
	cq = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cq {
		goto a
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = cr
	if cr != 0 {
		goto a
	}
	Fn2144(m, ab)
	a = m.M
	goto a
am:
	if uint32(G) <= uint32(l0) {
		goto b
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	ea = *(*int32)(unsafe.Add(a, uint32(b)+24))
	ch = l0
	aF = ea
	ci = d9
aA:
	eb = int32(*(*uint8)(unsafe.Add(a, uint32(ch))))
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(i+eb))))
	if uint32(cj) <= uint32(aF) {
		cm = aF
		aG = ci
		goto aB
	}
	ck = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if uint32(ck) < 255 {
		goto aC
	}
	ec = *(*int32)(unsafe.Add(a, uint32(b)+28))
	ed = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if 0 < ec-ed {
		cl = ck
		goto aD
	}
aC:
	ee = Fn2996(m, b+12, 1, 255)
	a = m.M
	if ee == -1 {
		goto l
	}
	ef = *(*int32)(unsafe.Add(a, uint32(b)+24))
	cl = ef
aD:
	eg = *(*int32)(unsafe.Add(a, uint32(b)+16))
	cm = cl
	aG = eg
aB:
	eh = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*uint8)(unsafe.Add(a, uint32(aG+eh))) = uint8(cj)
	ei = *(*int32)(unsafe.Add(a, uint32(b)+32))
	cn = 1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ei + cn
	ej = *(*int32)(unsafe.Add(a, uint32(b)+76))
	aH = ej + cn
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aH
	ek = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if uint32(aH) < uint32(ek) {
		ch = aH
		aF = cm
		ci = aG
		goto aA
	}
	goto b
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = l0
	aw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aw
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aw
	ax = l0 + l1
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aw
	if uint32(ax) <= uint32(l0) {
		goto i
	}
	N = l0
	bf = ax
aE:
	dh = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	s = Fn1648(m, dh)
	a = m.M
	if s == 0 {
		goto d
	}
	bg = b + 48
	bh = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	if bh == 20190240 {
		goto aF
	}
	if bh != 20193232 {
		goto aG
	}
aF:
	di = Fn1799(m, l2, s, bg)
	a = m.M
	O = di
r:
	bj = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bj {
		goto A
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bk
	if bk != 0 {
		goto A
	}
	Fn2144(m, s)
	a = m.M
A:
	if O == 0 {
		goto f
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if c != 0 {
		goto aH
	}
	bl = 0
	dl = *(*int32)(unsafe.Add(a, _consts[69]))
	dm = *(*int32)(unsafe.Add(a, _consts[70]))
	bm = *(*int32)(unsafe.Add(a, uint32(dm+88)))
	if bm == bl {
		bn = bl
		goto aI
	}
	dn = *(*int32)(unsafe.Add(a, uint32(bm+4)))
	bn = dn
aI:
	do = Fn4118(m, bn, dl)
	a = m.M
	if do == 0 {
		goto d
	}
	bo = 0
	dp = *(*int32)(unsafe.Add(a, _consts[70]))
	bp = dp + 88
	P = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = bo
	if P == bo {
		goto f
	}
	bq = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bq {
		goto f
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = br
	if br != 0 {
		goto f
	}
	Fn2144(m, P)
	a = m.M
f:
	b3 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if b3 == 0 {
		goto s
	}
	U = b3
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	b4 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < b4 {
		goto s
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = b5
	if b5 != 0 {
		goto s
	}
	Fn2144(m, U)
	a = m.M
s:
	d5 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	b6 = N - d5
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = b6
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = b6 + 1
	d6 = Fn3087(m, l3, b+56, 16874814, 16998410, b+72, b+68, b+64, b+60, b+52, b+76, b+12)
	a = m.M
	if d6 != 0 {
		goto d
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	d8 = *(*int32)(unsafe.Add(a, uint32(b)+76))
	aD = d8
	aE = d7
aK:
	if uint32(aD) < uint32(aE) {
		N = aD
		bf = aE
		goto aE
	}
	V = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if V == 0 {
		goto i
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < b7 {
		goto i
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = b8
	if b8 != 0 {
		goto i
	}
	Fn2144(m, V)
	a = m.M
i:
	W = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if W == 0 {
		goto b
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < b9 {
		goto b
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = ca
	if ca != 0 {
		goto b
	}
	Fn2144(m, W)
	a = m.M
	goto b
ah:
	cV = *(*int32)(unsafe.Add(a, uint32(l2+28)))
	i = cV
	goto ak
ai:
	aY = 20
	goto aj
ar:
	da = int32(*(*uint8)(unsafe.Add(a, uint32(i+H))))
	a7 = g
	q = da
	goto at
k:
	c6 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	a6 = ar - c6
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a6
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = a6 + 1
	c7 = Fn3087(m, l3, b+56, 16874814, 16998410, b+72, b+68, b+64, b+60, b+52, b+76, b+12)
	a = m.M
	if c7 != 0 {
		goto l
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	c9 = *(*int32)(unsafe.Add(a, uint32(b)+76))
	au = c9
	av = c8
	goto ay
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = A
	ar = A
	goto k
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = z
	I = z
	J = ao
	goto y
aq:
	if uint32(p) <= uint32(g) {
		goto g
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+32))
	a2 = 1
	c2 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	A = g
	ap = c2 + a1<<(uint(a2)%32)
	aq = a1 + a2
aN:
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	a3 = int32(*(*uint16)(unsafe.Add(a, uint32(i+c3<<1))))
	if a3 == 65534 {
		goto aL
	}
	*(*uint16)(unsafe.Add(a, uint32(ap))) = uint16(a3)
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aq
	a4 = 1
	a5 = A + a4
	if a5 != p {
		A = a5
		ap = ap + 2
		aq = aq + a4
		goto aN
	}
	goto g
ap:
	if uint32(p) <= uint32(g) {
		goto g
	}
	cX = *(*int32)(unsafe.Add(a, uint32(b)+24))
	cY = *(*int32)(unsafe.Add(a, uint32(b)+16))
	z = g
aO:
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	ao = int32(*(*uint16)(unsafe.Add(a, uint32(i+cZ<<1))))
	if uint32(cX) < uint32(ao) {
		goto aM
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*uint8)(unsafe.Add(a, uint32(cY+c0))) = uint8(ao)
	c1 = *(*int32)(unsafe.Add(a, uint32(b)+32))
	aZ = 1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = c1 + aZ
	a0 = z + aZ
	if a0 != p {
		z = a0
		goto aO
	}
	goto g
as:
	c4 = int32(*(*uint16)(unsafe.Add(a, uint32(i+H<<1))))
	I = g
	J = c4
	goto y
ax:
	*(*uint16)(unsafe.Add(a, uint32(as+r<<1))) = uint16(q)
	at = r
	goto z
aw:
	*(*uint8)(unsafe.Add(a, uint32(as+r))) = uint8(q)
	dg = *(*int32)(unsafe.Add(a, uint32(b)+32))
	at = dg
	goto z
d:
	X = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if X == 0 {
		goto t
	}
	cb = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cb {
		goto t
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = cc
	if cc != 0 {
		goto t
	}
	Fn2144(m, X)
	a = m.M
t:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if Y == 0 {
		goto u
	}
	cd = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cd {
		goto u
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = ce
	if ce != 0 {
		goto u
	}
	Fn2144(m, Y)
	a = m.M
u:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if Z == 0 {
		goto a
	}
	cf = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cf {
		goto a
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = cg
	if cg != 0 {
		goto a
	}
	Fn2144(m, Z)
	a = m.M
	goto a
aG:
	bi = Fn504(m, l2, s)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi
	if bi != 0 {
		O = 1
		goto r
	}
	dj = *(*int32)(unsafe.Add(a, _consts[71]))
	dk = Fn4122(m, dj)
	a = m.M
	if dk == 0 {
		O = -1
		goto r
	}
	Fn4127(m)
	a = m.M
	O = 0
	goto r
aH:
	bs = 20198636
	if c == bs {
		U = bs
		goto aJ
	}
	dq = *(*int32)(unsafe.Add(a, uint32(c+4)))
	bt = *(*int32)(unsafe.Add(a, uint32(dq+84)))
	if bt&16777216 == 0 {
		goto aP
	}
	dr = m.G0
	Q = dr - 16
	m.G0 = Q
	j = Fn1653(m, c, Q+12)
	a = m.M
	ds = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	if ds == 0 {
		goto aQ
	}
	dt = *(*int32)(unsafe.Add(a, _consts[72]))
	Fn4116(m, dt, 16900847)
	a = m.M
aQ:
	m.G0 = Q + 16
	if j == 65534 {
		goto f
	}
	if uint32(j) < 1114112 {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 1114112
	du = *(*int32)(unsafe.Add(a, _consts[73]))
	dv = Fn4103(m, du, 17023541, b)
	a = m.M
	goto d
B:
	T = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if T == 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	b0 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < b0 {
		goto v
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = b1
	if b1 != 0 {
		goto v
	}
	Fn2144(m, T)
	a = m.M
v:
	b2 = N + 1
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = b2
	aD = b2
	aE = bf
	goto aK
aS:
	dR = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+44)) = uint8(dR)
	S = b + 12
	l = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if l != 0 {
		goto aT
	}
	aC = 0
C:
	if aC == -1 {
		goto d
	}
	goto B
h:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = C + 1
	goto B
D:
	dQ = *(*int32)(unsafe.Add(a, uint32(b)+32))
	C = dQ
	goto h
aU:
	*(*uint8)(unsafe.Add(a, uint32(ay+t))) = uint8(j)
	goto D
aP:
	if bt&268435456 == 0 {
		goto aV
	}
	dB = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if dB != 1 {
		goto aS
	}
	B = *(*int32)(unsafe.Add(a, uint32(c+16)))
	az = B & 32
	switch int32(uint32(B)>>2)&7 + -1 {
	case 0:
		goto aW
	case 1:
		goto aX
	default:
	}
	if az == 0 {
		goto aY
	}
	if B&64 != 0 {
		goto aZ
	}
	bx = 28
a0:
	by = c + bx
a1:
	dJ = *(*int32)(unsafe.Add(a, uint32(by)))
	R = dJ
E:
	if R == 65534 {
		goto f
	}
	k = R
F:
	dK = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if uint32(dK) < uint32(k) {
		goto a2
	}
	dL = *(*int32)(unsafe.Add(a, uint32(b)+28))
	bz = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if 0 < dL-bz {
		u = bz
		goto a3
	}
a2:
	dM = Fn2996(m, b+12, 1, k)
	a = m.M
	if dM < 0 {
		goto d
	}
	dN = *(*int32)(unsafe.Add(a, uint32(b)+32))
	u = dN
a3:
	aA = *(*int32)(unsafe.Add(a, uint32(b)+16))
	dO = *(*int32)(unsafe.Add(a, uint32(b)+20))
	switch dO + -1 {
	case 0:
		goto a4
	case 1:
		goto a5
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(aA+u<<2))) = k
	C = u
	goto h
aR:
	dw = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if uint32(dw) < uint32(j) {
		goto a6
	}
	dx = *(*int32)(unsafe.Add(a, uint32(b)+28))
	bu = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if 0 < dx-bu {
		t = bu
		goto a7
	}
a6:
	dy = Fn2996(m, b+12, 1, j)
	a = m.M
	if dy < 0 {
		goto d
	}
	dz = *(*int32)(unsafe.Add(a, uint32(b)+32))
	t = dz
a7:
	ay = *(*int32)(unsafe.Add(a, uint32(b)+16))
	dA = *(*int32)(unsafe.Add(a, uint32(b)+20))
	switch dA + -1 {
	case 0:
		goto aU
	case 1:
		goto a8
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(ay+t<<2))) = j
	C = t
	goto h
a8:
	*(*uint16)(unsafe.Add(a, uint32(ay+t<<1))) = uint16(j)
	C = t
	goto h
aV:
	dP = *(*int32)(unsafe.Add(a, _consts[73]))
	Fn4116(m, dP, 16859560)
	a = m.M
	goto d
aX:
	if az == 0 {
		goto a9
	}
	if B&64 != 0 {
		goto ba
	}
	bw = 28
bb:
	dF = int32(*(*uint16)(unsafe.Add(a, uint32(c+bw))))
	R = dF
	goto E
aW:
	if az == 0 {
		goto bc
	}
	if B&64 != 0 {
		goto bd
	}
	bv = 28
be:
	dC = int32(*(*uint8)(unsafe.Add(a, uint32(c+bv))))
	k = dC
	goto F
bc:
	dD = *(*int32)(unsafe.Add(a, uint32(c+28)))
	dE = int32(*(*uint8)(unsafe.Add(a, uint32(dD))))
	k = dE
	goto F
bd:
	bv = 20
	goto be
a9:
	dG = *(*int32)(unsafe.Add(a, uint32(c+28)))
	dH = int32(*(*uint16)(unsafe.Add(a, uint32(dG))))
	R = dH
	goto E
ba:
	bw = 20
	goto bb
aY:
	dI = *(*int32)(unsafe.Add(a, uint32(c+28)))
	by = dI
	goto a1
aZ:
	bx = 20
	goto a0
a5:
	*(*uint16)(unsafe.Add(a, uint32(aA+u<<1))) = uint16(k)
	C = u
	goto h
a4:
	*(*uint8)(unsafe.Add(a, uint32(aA+u))) = uint8(k)
	goto D
aT:
	bA = *(*int32)(unsafe.Add(a, uint32(c+16)))
	if bA&64 != 0 {
		aB = 127
		goto bf
	}
	bB = 2
	bC = int32(uint32(bA)>>(uint(bB)%32)) & 7
	if bC == bB {
		goto bg
	}
	bD = 1114111
bh:
	if bC == 1 {
		goto bi
	}
	bE = bD
bj:
	aB = bE
bf:
	dS = *(*int32)(unsafe.Add(a, uint32(b+24)))
	if uint32(dS) < uint32(aB) {
		goto bk
	}
	dT = *(*int32)(unsafe.Add(a, uint32(b+28)))
	bF = *(*int32)(unsafe.Add(a, uint32(b+32)))
	if l <= dT-bF {
		bW = bF
		goto G
	}
bk:
	dU = *(*int32)(unsafe.Add(a, uint32(S)))
	if dU != 0 {
		goto H
	}
	dV = int32(*(*uint8)(unsafe.Add(a, uint32(b+44))))
	if dV != 0 {
		goto H
	}
	dW = 1
	*(*uint8)(unsafe.Add(a, uint32(b+45))) = uint8(dW)
	bG = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bG {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bG + 1
bl:
	*(*int32)(unsafe.Add(a, uint32(S))) = c
	bH = c + 16
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	if bI&64 != 0 {
		bN = 127
		goto bm
	}
	bJ = 2
	bK = int32(uint32(bI)>>(uint(bJ)%32)) & 7
	if bK == bJ {
		goto bn
	}
	bL = 1114111
bo:
	if bK == 1 {
		goto bp
	}
	bM = bL
bq:
	bN = bM
bm:
	*(*int32)(unsafe.Add(a, uint32(b+24))) = bN
	bO = *(*int32)(unsafe.Add(a, uint32(bH)))
	if bO&32 == 0 {
		goto br
	}
	if bO&64 != 0 {
		goto bs
	}
	bP = 28
bt:
	bQ = c + bP
bu:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = bQ
	bR = 0
	dY = int32(*(*uint8)(unsafe.Add(a, uint32(b+45))))
	if dY != 0 {
		bS = bR
		bT = bR
		goto bv
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(c+16)))
	bS = int32(uint32(dZ)>>2) & 7
	bT = l
bv:
	*(*int32)(unsafe.Add(a, uint32(b+28))) = bT
	*(*int32)(unsafe.Add(a, uint32(b+20))) = bS
	bU = b + 32
	d0 = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = d0 + l
	aC = 0
	goto C
bg:
	bD = 65535
	goto bh
bi:
	bE = 255
	goto bj
I:
	aC = bZ
	goto C
G:
	bX = 0
	d3 = *(*int32)(unsafe.Add(a, uint32(S)))
	Fn3044(m, d3, bW, c, bX, l)
	a = m.M
	bY = b + 32
	d4 = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = d4 + l
	bZ = bX
	goto I
H:
	bV = -1
	d1 = Fn2996(m, S, l, aB)
	a = m.M
	if d1 == bV {
		bZ = bV
		goto I
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(b+32)))
	bW = d2
	goto G
bn:
	bL = 65535
	goto bo
bp:
	bM = 255
	goto bq
br:
	dX = *(*int32)(unsafe.Add(a, uint32(c+28)))
	bQ = dX
	goto bu
bs:
	bP = 20
	goto bt
az:
	cu = 0
	*(*int32)(unsafe.Add(a, uint32(aI))) = cu
	em = int32(*(*uint8)(unsafe.Add(a, uint32(b+45))))
	if em != cu {
		ac = f
		goto o
	}
	en = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if en != aJ {
		goto bw
	}
	cy = f
bx:
	eo = Fn3040(m, cy)
	a = m.M
	ac = eo
	goto o
bw:
	cv = Fn3041(m, f, aJ)
	a = m.M
	if cv != 0 {
		cy = cv
		goto bx
	}
	cw = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cw {
		goto J
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cx
	if cx != 0 {
		goto J
	}
	Fn2144(m, f)
	a = m.M
J:
	ac = 0
	goto o
}
func Fn3148(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ff, b, fg, fh, fi, S, bL, bM, aU, bN, fj, B, z, fk, aq, aV int32
	var bO, fl, bP, bQ, bR, bS, bT, bU, bV, H, bW, bX, fm, bY, aW, bZ int32
	var fn, b0, b1, fo, fp, fq, fr, I, T, fs, ft, fu, fv, b2, ar, b3 int32
	var b4, aX, aY, as, aZ, a0, a1, at, b5, au, av, a2, b6, b7, fw, U int32
	var b8, aw, a3, b9, fx, a4, V, ca, J, ax, a5, cb, cc, W, fy, w int32
	var ay, X, fz, cd, ce, cf, Y, fA, fB, fC, cg, fD, ch, ci, fE, fF int32
	var a6, cj, a7, ck, fG, fH, a8, cl, a9, cm, n, l, fI, cn, co, ba int32
	var bb, fJ, Z, bc, cp, fK, fL, fM, cq, fN, fO, fP, cr, fQ, cs, fR int32
	var K, az, aa, ab, ct, cu, cv, aA, cw, cx, aB, bd, cy, cz, be, bf int32
	var bg, cA, fS, cB, cC, bh, bi, cD, cE, fT, cF, cG, cH, fU, cI, bj int32
	var cJ, cK, c, q, i, fV, fW, fX, A, ac, fY, x, aC, ad, fZ, cL int32
	var cM, cN, ae, f0, f1, f2, cO, f3, cP, cQ, f4, f5, bk, cR, bl, cS int32
	var f6, f7, bm, cT, bn, cU, o, d, f8, f9, cV, ga, gb, L, bo, gc int32
	var gd, bp, cW, cX, cY, bq, cZ, af, br, bs, ge, gf, gg, bt, ag, gh int32
	var y, aD, ah, gi, c0, c1, c2, ai, gj, gk, gl, c3, gm, c4, c5, gn int32
	var gp, bu, c6, bv, c7, gq, gr, bw, c8, bx, c9, p, aj, da, db, dc int32
	var N, gs, gt, O, gu, gv, by, gw, dd, gx, gy, gz, aE, h, gA, gB int32
	var ak, de, df, gC, gD, gE, dg, gF, gG, al, dh, di, gH, gI, gJ, dj int32
	var gK, am, dk, dl, gL, gM, gN, dm, dn, aF, an, do, dp, P, dq, dr int32
	var ds, gO, dt, C, gP, du, j, g, dv, gQ, gR, gS, dw, dx, dy, gT int32
	var aG, dz, gU, gV, gW, gX, gY, gZ, dA, dB, dC, dD, bz, bA, Q, dE int32
	var g0, g1, dF, dG, aH, aI, dH, dI, dJ, dK, k, aJ, D, dL, dM, dN int32
	var dO, dP, bB, g2, g3, dQ, g4, g5, g6, dR, dS, dT, dU, dV, dW, dX int32
	var dY, dZ, d0, g7, d1, d2, g8, g9, d3, d4, d5, ha, d6, hb, hc, d7 int32
	var d8, hd, d9, he, ea, bC, aK, eb, ec, aL, ed, ee, ef, hf, eg, ao int32
	var hg, hh, eh, hi, hj, R, bD, hk, ei, ej, hl, bE, ek, el, em, en int32
	var aM, E, eo, ep, eq, er, es, bF, hm, hn, et, ho, hp, hq, eu, ev int32
	var ew, ex, ey, ez, eA, eB, eC, eD, hr, eE, eF, hs, ht, eG, eH, eI int32
	var hu, eJ, hv, hw, eK, eL, hx, eM, hy, eN, bG, aN, eO, eP, t, F int32
	var u, eQ, eR, eS, eT, bH, r, bI, eU, eV, hz, eW, hA, hB, eX, eY int32
	var eZ, e0, hC, aO, bJ, s, bK, e1, e2, hD, e3, hE, hF, e4, e5, e6 int32
	var e7, hG, aP, e, f, e8, aQ, e9, fa, aR, aS, fb, fc, G, ap, fd int32
	var fe, v int32
	var aT int64
	_, _, _, _, _, _, _, _, _ = fr, fF, f5, gp, gz, gE, gJ, gN, g1
	ff = m.G0
	b = ff - 208
	m.G0 = b
	if l1 != 0 {
		goto al
	}
	fg = 0
	fh = *(*int32)(unsafe.Add(a, _consts[73]))
	fi = *(*int32)(unsafe.Add(a, _consts[70]))
	S = Fn3052(m, 16885718)
	a = m.M
	if S == fg {
		goto o
	}
	Fn4107(m, fi, fh, S)
	a = m.M
	bL = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bL {
		goto o
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bM
	if bM != 0 {
		goto o
	}
	Fn2144(m, S)
	a = m.M
o:
	v = 0
e:
	m.G0 = b + 208
	return v
al:
	aU = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if aU&32 == 0 {
		goto am
	}
	if aU&64 != 0 {
		goto an
	}
	bN = 28
ao:
	B = l0 + bN
ap:
	z = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if z != 0 {
		goto aq
	}
	fk = m.G0
	aq = fk - 16
	m.G0 = aq
	aV = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if aV != 20225472 {
		goto ar
	}
	bO = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < bO {
		I = l0
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = bO + 1
	I = l0
f:
	m.G0 = aq + 16
	v = I
	goto e
am:
	fj = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	B = fj
	goto ap
an:
	bN = 20
	goto ao
aq:
	T = b + 28
	aT = 0
	*(*int64)(unsafe.Add(a, uint32(T)+24)) = aT
	*(*int32)(unsafe.Add(a, uint32(T)+32)) = 0
	*(*int64)(unsafe.Add(a, uint32(T)+16)) = aT
	*(*int64)(unsafe.Add(a, uint32(T)+8)) = aT
	*(*int64)(unsafe.Add(a, uint32(T))) = aT
	*(*int32)(unsafe.Add(a, uint32(b+56))) = 127
	fs = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if uint32(fs) < 127 {
		goto as
	}
	ft = *(*int32)(unsafe.Add(a, uint32(b)+44))
	fu = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if z <= ft-fu {
		goto D
	}
as:
	fv = Fn2996(m, b+28, z, 127)
	a = m.M
	if fv != -1 {
		goto D
	}
	b2 = b + 28
	ar = *(*int32)(unsafe.Add(a, uint32(b2)))
	if ar == 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(b2))) = 0
	b3 = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < b3 {
		goto p
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = b4
	if b4 != 0 {
		goto p
	}
	Fn2144(m, ar)
	a = m.M
p:
	v = 0
	goto e
ar:
	fl = int32(*(*uint8)(unsafe.Add(a, uint32(aV+87))))
	if fl&16 == 0 {
		goto at
	}
	bP = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	bQ = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if bQ&64 != 0 {
		bV = 127
		goto au
	}
	bR = 2
	bS = int32(uint32(bQ)>>(uint(bR)%32)) & 7
	if bS == bR {
		goto av
	}
	bT = 1114111
aw:
	if bS == 1 {
		goto ax
	}
	bU = bT
ay:
	bV = bU
au:
	H = Fn3042(m, bP, bV)
	a = m.M
	if H != 0 {
		goto az
	}
	I = 0
	goto f
at:
	fo = *(*int32)(unsafe.Add(a, uint32(aV+12)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = fo
	fp = 0
	fq = *(*int32)(unsafe.Add(a, _consts[73]))
	fr = Fn4103(m, fq, 16783295, aq)
	a = m.M
	I = fp
	goto f
av:
	bT = 65535
	goto aw
ax:
	bU = 255
	goto ay
az:
	bW = *(*int32)(unsafe.Add(a, uint32(H+16)))
	if bW&32 == 0 {
		goto aA
	}
	if bW&64 != 0 {
		goto aB
	}
	bX = 28
aC:
	bY = H + bX
aD:
	aW = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if aW&32 == 0 {
		goto aE
	}
	if aW&64 != 0 {
		goto aF
	}
	bZ = 28
aG:
	b0 = l0 + bZ
aH:
	b1 = int32(uint32(aW)>>2) & 7 * bP
	if b1 != 0 {
		goto aI
	}
	I = H
	goto f
aA:
	fm = *(*int32)(unsafe.Add(a, uint32(H+28)))
	bY = fm
	goto aD
aB:
	bX = 20
	goto aC
aE:
	fn = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	b0 = fn
	goto aH
aF:
	bZ = 20
	goto aG
aI:
	base.MemoryCopy(m, bY, b0, b1)
	I = H
	goto f
D:
	aX = 0
	if l2 == aX {
		a2 = aX
		goto aJ
	}
	aY = int32(*(*uint8)(unsafe.Add(a, _consts[74])))
	as = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	if as == 0 {
		au = aY
		av = as
		goto q
	}
	if as != aY&255 {
		au = aY
		av = as
		goto q
	}
	aZ = l2 + 1
	a0 = 16916141
aK:
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(a0))))
	at = int32(*(*uint8)(unsafe.Add(a, uint32(aZ))))
	if at == 0 {
		au = a1
		av = at
		goto q
	}
	b5 = 1
	if at == a1&255 {
		aZ = aZ + b5
		a0 = a0 + b5
		goto aK
	}
	au = a1
	av = at
q:
	a2 = base.B2i32(av-au&255 == 0)
aJ:
	b6 = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if b6&64 == 0 {
		bj = aX
		goto aL
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	base.MemoryFill(m, b+64, int32(255), int32(128))
	if b6&32 == 0 {
		goto aM
	}
	U = l0 + 20
aN:
	b8 = U + b7
	aw = *(*int32)(unsafe.Add(a, uint32(b)+28))
	a3 = *(*int32)(unsafe.Add(a, uint32(aw+16)))
	if a3&32 == 0 {
		goto aO
	}
	if a3&64 != 0 {
		goto aP
	}
	b9 = 28
aQ:
	a4 = aw + b9
aR:
	if uint32(b8) <= uint32(U) {
		cB = U
		cC = 1
		bh = aw
		bi = a3
		cD = a4
		goto aS
	}
	V = U
	ca = b7
	J = a4
aT:
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	a5 = b + 64 + ax
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(a5))))
	if cb != 255 {
		aB = cb
		goto r
	}
	cc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = cc
	W = b + 204
	fy = m.G0
	w = fy - 16
	m.G0 = w
	ay = -1
	X = Fn1648(m, ax)
	a = m.M
	if X == cc {
		n = ay
		goto b
	}
	fz = Fn508(m, l1, X, w+12)
	a = m.M
	cd = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cd {
		goto E
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = ce
	if ce != 0 {
		goto E
	}
	Fn2144(m, X)
	a = m.M
E:
	if fz != 0 {
		goto aU
	}
	cf = 0
	*(*int32)(unsafe.Add(a, uint32(W))) = cf
	n = cf
b:
	m.G0 = w + 16
	if n != 0 {
		goto aV
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)+204))
	if l != 20198636 {
		goto aW
	}
	az = 254
F:
	*(*uint8)(unsafe.Add(a, uint32(a5))) = uint8(az)
	aa = az
	ab = 0
i:
	ct = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ct {
		goto G
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cu
	if cu != 0 {
		goto G
	}
	Fn2144(m, l)
	a = m.M
G:
	if ab == 0 {
		aB = aa
		goto r
	}
	be = V
	bf = 0
	bg = J
H:
	cA = *(*int32)(unsafe.Add(a, uint32(b)+28))
	fS = *(*int32)(unsafe.Add(a, uint32(cA+16)))
	cB = be
	cC = bf
	bh = cA
	bi = fS
	cD = bg
aS:
	if bi&32 == 0 {
		goto aX
	}
	if bi&64 != 0 {
		goto aY
	}
	cE = 28
aZ:
	cF = bh + cE
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cD - cF
	cG = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if cG&32 == 0 {
		goto a1
	}
	if cG&64 != 0 {
		goto a2
	}
	cH = 28
a3:
	cI = l0 + cH
a4:
	if cC != 0 {
		goto a5
	}
	bj = cB - cI
aL:
	if z <= bj {
		goto j
	}
	cJ = int32(uint32(aU)>>2)&7 + -1
	cK = 0
	c = cK
	q = bj
	i = cK
a6:
	switch cJ {
	case 0:
		goto a7
	case 1:
		goto a8
	default:
	}
	fX = *(*int32)(unsafe.Add(a, uint32(B+q<<2)))
	A = fX
I:
	ac = b + 64
	fY = m.G0
	x = fY - 16
	m.G0 = x
	aC = -1
	ad = Fn1648(m, A)
	a = m.M
	if ad == 0 {
		o = aC
		goto c
	}
	fZ = Fn508(m, l1, ad, x+12)
	a = m.M
	cL = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cL {
		goto J
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = cM
	if cM != 0 {
		goto J
	}
	Fn2144(m, ad)
	a = m.M
J:
	if fZ != 0 {
		goto a9
	}
	cN = 0
	*(*int32)(unsafe.Add(a, uint32(ac))) = cN
	o = cN
c:
	m.G0 = x + 16
	if o != 0 {
		e = c
		f = i
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if d != 0 {
		goto ba
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if uint32(f8) < uint32(A) {
		goto bb
	}
	f9 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	cV = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if 0 < f9-cV {
		L = cV
		goto bc
	}
bb:
	ga = Fn2996(m, b+28, 1, A)
	a = m.M
	if ga < 0 {
		e = c
		f = i
		goto a
	}
	gb = *(*int32)(unsafe.Add(a, uint32(b)+48))
	L = gb
bc:
	bo = *(*int32)(unsafe.Add(a, uint32(b)+32))
	gc = *(*int32)(unsafe.Add(a, uint32(b)+36))
	switch gc + -1 {
	case 0:
		goto bd
	case 1:
		goto be
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(bo+L<<2))) = A
	bp = L
K:
	cW = 1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bp + cW
	t = c
	F = q + cW
	u = i
g:
	if F < z {
		c = t
		q = F
		i = u
		goto a6
	}
	if t == 0 {
		goto s
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < eQ {
		goto s
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = eR
	if eR != 0 {
		goto s
	}
	Fn2144(m, t)
	a = m.M
s:
	if u == 0 {
		goto j
	}
	eS = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < eS {
		goto j
	}
	eT = eS + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = eT
	if eT != 0 {
		goto j
	}
	Fn2144(m, u)
	a = m.M
j:
	bH = b + 28
	r = *(*int32)(unsafe.Add(a, uint32(bH)))
	bI = *(*int32)(unsafe.Add(a, uint32(b+48)))
	if bI != 0 {
		goto bf
	}
	if r == 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(bH))) = 0
	eU = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < eU {
		goto t
	}
	eV = eU + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = eV
	if eV != 0 {
		goto t
	}
	Fn2144(m, r)
	a = m.M
t:
	hz = Fn3036(m)
	a = m.M
	aO = hz
u:
	v = aO
	goto e
k:
	ap = 0
	if G == ap {
		v = ap
		goto e
	}
	fd = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < fd {
		v = ap
		goto e
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = fe
	if fe != 0 {
		v = ap
		goto e
	}
	Fn2144(m, G)
	a = m.M
	v = ap
	goto e
L:
	fb = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < fb {
		G = aS
		goto k
	}
	fc = fb + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = fc
	if fc != 0 {
		G = aS
		goto k
	}
	Fn2144(m, aR)
	a = m.M
	G = aS
	goto k
a:
	e8 = b + 28
	aQ = *(*int32)(unsafe.Add(a, uint32(e8)))
	if aQ == 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(e8))) = 0
	e9 = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < e9 {
		goto v
	}
	fa = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = fa
	if fa != 0 {
		goto v
	}
	Fn2144(m, aQ)
	a = m.M
v:
	if e == 0 {
		G = f
		goto k
	}
	aR = e
	aS = f
	goto L
w:
	Fn2144(m, d)
	a = m.M
	e = c
	f = i
	goto a
a5:
	bJ = b + 28
	s = *(*int32)(unsafe.Add(a, uint32(bJ)))
	bK = *(*int32)(unsafe.Add(a, uint32(b+48)))
	if bK != 0 {
		goto bg
	}
	if s == 0 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(bJ))) = 0
	e1 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < e1 {
		goto x
	}
	e2 = e1 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = e2
	if e2 != 0 {
		goto x
	}
	Fn2144(m, s)
	a = m.M
x:
	hD = Fn3036(m)
	a = m.M
	aP = hD
y:
	v = aP
	goto e
aM:
	fw = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	U = fw
	goto aN
aO:
	fx = *(*int32)(unsafe.Add(a, uint32(aw+28)))
	a4 = fx
	goto aR
aP:
	b9 = 20
	goto aQ
bh:
	be = b8
	bf = cy
	bg = bd
	goto H
r:
	if aB&255 != 254 {
		goto bi
	}
	if a2 != 0 {
		bd = J
		goto M
	}
	be = V
	bf = 0
	bg = J
	goto H
aV:
	cv = b + 28
	aA = *(*int32)(unsafe.Add(a, uint32(cv)))
	if aA == 0 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(cv))) = 0
	cw = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < cw {
		goto z
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = cx
	if cx != 0 {
		goto z
	}
	Fn2144(m, aA)
	a = m.M
z:
	v = 0
	goto e
aU:
	Y = *(*int32)(unsafe.Add(a, uint32(w)+12))
	if Y != 0 {
		goto bj
	}
	fA = 0
	fB = *(*int32)(unsafe.Add(a, _consts[69]))
	fC = Fn4122(m, fB)
	a = m.M
	if fC == fA {
		n = ay
		goto b
	}
	Fn4127(m)
	a = m.M
	cg = 0
	*(*int32)(unsafe.Add(a, uint32(W))) = cg
	n = cg
	goto b
bj:
	if Y == 20198636 {
		*(*int32)(unsafe.Add(a, uint32(W))) = 20198636
		n = 0
		goto b
	}
	fD = *(*int32)(unsafe.Add(a, uint32(Y+4)))
	ch = *(*int32)(unsafe.Add(a, uint32(fD+84)))
	if ch&16777216 == 0 {
		goto bk
	}
	ci = Fn1654(m, Y)
	a = m.M
	if uint32(ci) < 1114112 {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = 1114112
	fE = *(*int32)(unsafe.Add(a, _consts[75]))
	fF = Fn4103(m, fE, 17023541, w)
	a = m.M
	a6 = *(*int32)(unsafe.Add(a, uint32(w)+12))
	cj = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < cj {
		n = ay
		goto b
	}
	a7 = -1
	ck = cj + a7
	*(*int32)(unsafe.Add(a, uint32(a6))) = ck
	if ck != 0 {
		n = a7
		goto b
	}
	Fn2144(m, a6)
	a = m.M
	n = a7
	goto b
bk:
	if ch&268435456 == 0 {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = Y
	n = 0
	goto b
bl:
	fG = *(*int32)(unsafe.Add(a, uint32(w)+12))
	*(*int32)(unsafe.Add(a, uint32(W))) = fG
	*(*int32)(unsafe.Add(a, uint32(b+200))) = ci
	n = 0
	goto b
bm:
	fH = *(*int32)(unsafe.Add(a, _consts[73]))
	Fn4116(m, fH, 16859560)
	a = m.M
	a8 = *(*int32)(unsafe.Add(a, uint32(w)+12))
	cl = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < cl {
		n = ay
		goto b
	}
	a9 = -1
	cm = cl + a9
	*(*int32)(unsafe.Add(a, uint32(a8))) = cm
	if cm != 0 {
		n = a9
		goto b
	}
	Fn2144(m, a8)
	a = m.M
	n = a9
	goto b
aW:
	if l == 0 {
		*(*uint8)(unsafe.Add(a, uint32(a5))) = uint8(ax)
		aB = ax
		goto r
	}
	fI = *(*int32)(unsafe.Add(a, uint32(l+4)))
	cn = *(*int32)(unsafe.Add(a, uint32(fI+84)))
	if cn&16777216 == 0 {
		goto bn
	}
	co = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if uint32(co) <= 127 {
		az = co
		goto F
	}
	aa = 255
	ab = 1
	goto i
bn:
	ba = 255
	if cn&268435456 == 0 {
		aa = ba
		ab = 1
		goto i
	}
	bb = 1
	fJ = *(*int32)(unsafe.Add(a, uint32(l+8)))
	if fJ != bb {
		aa = ba
		ab = bb
		goto i
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l+16)))
	bc = Z & 32
	switch int32(uint32(Z)>>2)&7 + -1 {
	case 0:
		goto bo
	case 1:
		goto bp
	default:
	}
	if bc == 0 {
		goto bq
	}
	if Z&64 != 0 {
		goto br
	}
	cr = 28
bs:
	cs = l + cr
bt:
	fR = *(*int32)(unsafe.Add(a, uint32(cs)))
	K = fR
l:
	if 127 < uint32(K) {
		aa = ba
		ab = bb
		goto i
	}
	az = K
	goto F
bp:
	if bc == 0 {
		goto bu
	}
	if Z&64 != 0 {
		goto bv
	}
	cq = 28
bw:
	fN = int32(*(*uint16)(unsafe.Add(a, uint32(l+cq))))
	K = fN
	goto l
bo:
	if bc == 0 {
		goto bx
	}
	if Z&64 != 0 {
		goto by
	}
	cp = 28
bz:
	fK = int32(*(*uint8)(unsafe.Add(a, uint32(l+cp))))
	K = fK
	goto l
bx:
	fL = *(*int32)(unsafe.Add(a, uint32(l+28)))
	fM = int32(*(*uint8)(unsafe.Add(a, uint32(fL))))
	K = fM
	goto l
by:
	cp = 20
	goto bz
bu:
	fO = *(*int32)(unsafe.Add(a, uint32(l+28)))
	fP = int32(*(*uint16)(unsafe.Add(a, uint32(fO))))
	K = fP
	goto l
bv:
	cq = 20
	goto bw
bq:
	fQ = *(*int32)(unsafe.Add(a, uint32(l+28)))
	cs = fQ
	goto bt
br:
	cr = 20
	goto bs
M:
	cy = 1
	cz = ca + -1
	if cz != 0 {
		V = V + cy
		ca = cz
		J = bd
		goto aT
	}
	goto bh
bi:
	*(*uint8)(unsafe.Add(a, uint32(J))) = uint8(aB)
	bd = J + 1
	goto M
aX:
	fT = *(*int32)(unsafe.Add(a, uint32(bh+28)))
	cF = fT
	goto a0
aY:
	cE = 20
	goto aZ
a1:
	fU = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	cI = fU
	goto a4
a2:
	cH = 20
	goto a3
a8:
	fW = int32(*(*uint16)(unsafe.Add(a, uint32(B+q<<1))))
	A = fW
	goto I
a7:
	fV = int32(*(*uint8)(unsafe.Add(a, uint32(B+q))))
	A = fV
	goto I
a9:
	ae = *(*int32)(unsafe.Add(a, uint32(x)+12))
	if ae != 0 {
		goto bA
	}
	f0 = 0
	f1 = *(*int32)(unsafe.Add(a, _consts[69]))
	f2 = Fn4122(m, f1)
	a = m.M
	if f2 == f0 {
		o = aC
		goto c
	}
	Fn4127(m)
	a = m.M
	cO = 0
	*(*int32)(unsafe.Add(a, uint32(ac))) = cO
	o = cO
	goto c
bA:
	if ae == 20198636 {
		*(*int32)(unsafe.Add(a, uint32(ac))) = 20198636
		o = 0
		goto c
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(ae+4)))
	cP = *(*int32)(unsafe.Add(a, uint32(f3+84)))
	if cP&16777216 == 0 {
		goto bB
	}
	cQ = Fn1654(m, ae)
	a = m.M
	if uint32(cQ) < 1114112 {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = 1114112
	f4 = *(*int32)(unsafe.Add(a, _consts[75]))
	f5 = Fn4103(m, f4, 17023541, x)
	a = m.M
	bk = *(*int32)(unsafe.Add(a, uint32(x)+12))
	cR = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < cR {
		o = aC
		goto c
	}
	bl = -1
	cS = cR + bl
	*(*int32)(unsafe.Add(a, uint32(bk))) = cS
	if cS != 0 {
		o = bl
		goto c
	}
	Fn2144(m, bk)
	a = m.M
	o = bl
	goto c
bB:
	if cP&268435456 == 0 {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = ae
	o = 0
	goto c
bC:
	f6 = *(*int32)(unsafe.Add(a, uint32(x)+12))
	*(*int32)(unsafe.Add(a, uint32(ac))) = f6
	*(*int32)(unsafe.Add(a, uint32(b+204))) = cQ
	o = 0
	goto c
bD:
	f7 = *(*int32)(unsafe.Add(a, _consts[73]))
	Fn4116(m, f7, 16859560)
	a = m.M
	bm = *(*int32)(unsafe.Add(a, uint32(x)+12))
	cT = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < cT {
		o = aC
		goto c
	}
	bn = -1
	cU = cT + bn
	*(*int32)(unsafe.Add(a, uint32(bm))) = cU
	if cU != 0 {
		o = bn
		goto c
	}
	Fn2144(m, bm)
	a = m.M
	o = bn
	goto c
ba:
	if d != 20198636 {
		goto bE
	}
	cX = *(*int32)(unsafe.Add(a, _consts[76]))
	if 1073741823 < cX {
		goto N
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, _consts[76])) = cY
	if cY != 0 {
		goto N
	}
	Fn2144(m, 20198636)
	a = m.M
N:
	bq = q + 1
	if z <= bq {
		N = bq
		goto A
	}
	cZ = 2
	af = bq
	br = B + 4 + q<<(uint(cZ)%32)
	bs = q<<1 + cZ
bF:
	switch cJ {
	case 0:
		goto bG
	case 1:
		goto bH
	default:
	}
	gg = *(*int32)(unsafe.Add(a, uint32(br)))
	bt = gg
O:
	ag = b + 64
	gh = m.G0
	y = gh - 16
	m.G0 = y
	aD = -1
	ah = Fn1648(m, bt)
	a = m.M
	if ah == 0 {
		p = aD
		goto d
	}
	gi = Fn508(m, l1, ah, y+12)
	a = m.M
	c0 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < c0 {
		goto P
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = c1
	if c1 != 0 {
		goto P
	}
	Fn2144(m, ah)
	a = m.M
P:
	if gi != 0 {
		goto bI
	}
	c2 = 0
	*(*int32)(unsafe.Add(a, uint32(ag))) = c2
	p = c2
d:
	m.G0 = y + 16
	if p != 0 {
		e = c
		f = i
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if aj == 0 {
		N = af
		goto A
	}
	da = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < da {
		goto Q
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = db
	if db != 0 {
		goto Q
	}
	Fn2144(m, aj)
	a = m.M
Q:
	if aj != 20198636 {
		N = af
		goto A
	}
	dc = af + 1
	if z != dc {
		af = dc
		br = br + 4
		bs = bs + 2
		goto bF
	}
	N = z
A:
	if a2 == 0 {
		goto bJ
	}
	t = c
	F = N
	u = i
	goto g
be:
	*(*uint16)(unsafe.Add(a, uint32(bo+L<<1))) = uint16(A)
	bp = L
	goto K
bd:
	*(*uint8)(unsafe.Add(a, uint32(bo+L))) = uint8(A)
	gd = *(*int32)(unsafe.Add(a, uint32(b)+48))
	bp = gd
	goto K
bE:
	hf = *(*int32)(unsafe.Add(a, uint32(d+4)))
	eg = *(*int32)(unsafe.Add(a, uint32(hf+84)))
	if eg&16777216 == 0 {
		goto bK
	}
	ao = *(*int32)(unsafe.Add(a, uint32(b)+204))
	hg = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if uint32(hg) < uint32(ao) {
		goto bL
	}
	hh = *(*int32)(unsafe.Add(a, uint32(b)+44))
	eh = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if 0 < hh-eh {
		R = eh
		goto bM
	}
bL:
	hi = Fn2996(m, b+28, 1, ao)
	a = m.M
	if hi < 0 {
		goto bN
	}
	hj = *(*int32)(unsafe.Add(a, uint32(b)+48))
	R = hj
bM:
	bD = *(*int32)(unsafe.Add(a, uint32(b)+32))
	hk = *(*int32)(unsafe.Add(a, uint32(b)+36))
	switch hk + -1 {
	case 0:
		goto bO
	case 1:
		goto bP
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(bD+R<<2))) = ao
	bE = R
R:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bE + 1
	ek = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ek {
		goto m
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = el
	if el == 0 {
		goto S
	}
m:
	t = c
	F = q + 1
	u = i
	goto g
bH:
	gf = int32(*(*uint16)(unsafe.Add(a, uint32(B+bs))))
	bt = gf
	goto O
bG:
	ge = int32(*(*uint8)(unsafe.Add(a, uint32(B+af))))
	bt = ge
	goto O
bI:
	ai = *(*int32)(unsafe.Add(a, uint32(y)+12))
	if ai != 0 {
		goto bQ
	}
	gj = 0
	gk = *(*int32)(unsafe.Add(a, _consts[69]))
	gl = Fn4122(m, gk)
	a = m.M
	if gl == gj {
		p = aD
		goto d
	}
	Fn4127(m)
	a = m.M
	c3 = 0
	*(*int32)(unsafe.Add(a, uint32(ag))) = c3
	p = c3
	goto d
bQ:
	if ai == 20198636 {
		*(*int32)(unsafe.Add(a, uint32(ag))) = 20198636
		p = 0
		goto d
	}
	gm = *(*int32)(unsafe.Add(a, uint32(ai+4)))
	c4 = *(*int32)(unsafe.Add(a, uint32(gm+84)))
	if c4&16777216 == 0 {
		goto bR
	}
	c5 = Fn1654(m, ai)
	a = m.M
	if uint32(c5) < 1114112 {
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = 1114112
	gn = *(*int32)(unsafe.Add(a, _consts[75]))
	gp = Fn4103(m, gn, 17023541, y)
	a = m.M
	bu = *(*int32)(unsafe.Add(a, uint32(y)+12))
	c6 = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < c6 {
		p = aD
		goto d
	}
	bv = -1
	c7 = c6 + bv
	*(*int32)(unsafe.Add(a, uint32(bu))) = c7
	if c7 != 0 {
		p = bv
		goto d
	}
	Fn2144(m, bu)
	a = m.M
	p = bv
	goto d
bR:
	if c4&268435456 == 0 {
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = ai
	p = 0
	goto d
bS:
	gq = *(*int32)(unsafe.Add(a, uint32(y)+12))
	*(*int32)(unsafe.Add(a, uint32(ag))) = gq
	*(*int32)(unsafe.Add(a, uint32(b+204))) = c5
	p = 0
	goto d
bT:
	gr = *(*int32)(unsafe.Add(a, _consts[73]))
	Fn4116(m, gr, 16859560)
	a = m.M
	bw = *(*int32)(unsafe.Add(a, uint32(y)+12))
	c8 = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < c8 {
		p = aD
		goto d
	}
	bx = -1
	c9 = c8 + bx
	*(*int32)(unsafe.Add(a, uint32(bw))) = c9
	if c9 != 0 {
		p = bx
		goto d
	}
	Fn2144(m, bw)
	a = m.M
	p = bx
	goto d
bJ:
	if i != 0 {
		h = i
		goto T
	}
	gs = 0
	gt = m.G0
	O = gt - 16
	m.G0 = O
	gu = *(*int32)(unsafe.Add(a, _consts[77]))
	gv = *(*int32)(unsafe.Add(a, uint32(gu)+uint32(_consts[78])))
	if l2 != 0 {
		goto bU
	}
	by = 16798100
bV:
	gw = Fn1869(m, gv, by, O+12)
	a = m.M
	if gw < 0 {
		aE = gs
		goto U
	}
	dd = *(*int32)(unsafe.Add(a, uint32(O)+12))
	if dd != 0 {
		aE = dd
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = by
	gx = 0
	gy = *(*int32)(unsafe.Add(a, _consts[69]))
	gz = Fn4103(m, gy, 17043047, O)
	a = m.M
	aE = gx
U:
	m.G0 = O + 16
	if aE != 0 {
		h = aE
		goto T
	}
	e = c
	f = 0
	goto a
T:
	if c == 0 {
		goto bW
	}
	gA = 0
	gB = m.G0
	ak = gB - 16
	m.G0 = ak
	de = *(*int32)(unsafe.Add(a, uint32(c+4)))
	df = *(*int32)(unsafe.Add(a, _consts[79]))
	if de == df {
		goto V
	}
	gC = Fn2627(m, de, df)
	a = m.M
	if gC != 0 {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = 16863588
	*(*int32)(unsafe.Add(a, uint32(ak)+4)) = c
	gD = *(*int32)(unsafe.Add(a, _consts[73]))
	gE = Fn4103(m, gD, 16976946, ak)
	a = m.M
	dg = -1
bX:
	m.G0 = ak + 16
	if dg != 0 {
		goto W
	}
	gF = 0
	gG = m.G0
	al = gG - 16
	m.G0 = al
	dh = *(*int32)(unsafe.Add(a, uint32(c+4)))
	di = *(*int32)(unsafe.Add(a, _consts[79]))
	if dh == di {
		goto X
	}
	gH = Fn2627(m, dh, di)
	a = m.M
	if gH != 0 {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = 16863588
	*(*int32)(unsafe.Add(a, uint32(al)+4)) = c
	gI = *(*int32)(unsafe.Add(a, _consts[73]))
	gJ = Fn4103(m, gI, 16976946, al)
	a = m.M
	dj = -1
bY:
	m.G0 = al + 16
	if dj != 0 {
		goto W
	}
	gK = m.G0
	am = gK - 16
	m.G0 = am
	dk = *(*int32)(unsafe.Add(a, uint32(c+4)))
	dl = *(*int32)(unsafe.Add(a, _consts[79]))
	if dk == dl {
		goto Y
	}
	gL = Fn2627(m, dk, dl)
	a = m.M
	if gL != 0 {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = 16863588
	*(*int32)(unsafe.Add(a, uint32(am)+4)) = c
	gM = *(*int32)(unsafe.Add(a, _consts[73]))
	gN = Fn4103(m, gM, 16976946, am)
	a = m.M
	P = -1
h:
	m.G0 = am + 16
	if P == 0 {
		j = c
		goto Z
	}
W:
	dq = *(*int32)(unsafe.Add(a, uint32(c)))
	if dq <= 1073741823 {
		goto bZ
	}
	e = 0
	f = h
	goto a
bU:
	by = l2
	goto bV
b0:
	dH = *(*int32)(unsafe.Add(a, uint32(b)+204))
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	if 1073741823 < dI {
		goto b1
	}
	*(*int32)(unsafe.Add(a, uint32(dH))) = dI + 1
b1:
	dJ = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dJ {
		goto aa
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dK
	if dK != 0 {
		goto aa
	}
	Fn2144(m, g)
	a = m.M
aa:
	k = *(*int32)(unsafe.Add(a, uint32(b)+204))
	if k == 0 {
		goto B
	}
	aJ = b + 28
	D = *(*int32)(unsafe.Add(a, uint32(k+8)))
	if D != 0 {
		goto b2
	}
	bC = 0
ab:
	aK = *(*int32)(unsafe.Add(a, uint32(k)))
	if -1 < bC {
		goto b3
	}
	if 1073741823 < aK {
		goto B
	}
	eb = aK + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = eb
	if eb != 0 {
		goto B
	}
	Fn2144(m, k)
	a = m.M
B:
	ec = b + 28
	aL = *(*int32)(unsafe.Add(a, uint32(ec)))
	if aL == 0 {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(ec))) = 0
	ed = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < ed {
		goto C
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = ee
	if ee != 0 {
		goto C
	}
	Fn2144(m, aL)
	a = m.M
C:
	aR = j
	aS = h
	goto L
n:
	Fn2144(m, aI)
	a = m.M
	e = aH
	f = h
	goto a
Z:
	g = Fn862(m, h, j)
	a = m.M
	if g == 0 {
		e = j
		f = h
		goto a
	}
	dv = 4
	gQ = *(*int32)(unsafe.Add(a, uint32(g+dv)))
	gR = int32(*(*uint8)(unsafe.Add(a, uint32(gQ+87))))
	if gR&dv != 0 {
		goto b4
	}
	gS = *(*int32)(unsafe.Add(a, _consts[73]))
	Fn4116(m, gS, 16924798)
	a = m.M
	dw = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dw {
		e = j
		f = h
		goto a
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dx
	if dx != 0 {
		e = j
		f = h
		goto a
	}
	aH = j
	aI = g
	goto n
bW:
	gO = m.G0
	dt = 16
	C = gO - dt
	m.G0 = C
	*(*int32)(unsafe.Add(a, uint32(C))) = l0
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = N
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = 16998410
	gP = *(*int32)(unsafe.Add(a, _consts[80]))
	du = Fn867(m, gP, 16835664, C)
	a = m.M
	m.G0 = C + dt
	if du != 0 {
		j = du
		goto Z
	}
	e = 0
	f = h
	goto a
V:
	*(*int32)(unsafe.Add(a, uint32(c+44))) = q
	dg = gA
	goto bX
X:
	*(*int32)(unsafe.Add(a, uint32(c+48))) = N
	dj = gF
	goto bY
Y:
	dm = Fn3052(m, 16998410)
	a = m.M
	if dm == 0 {
		P = -1
		goto h
	}
	dn = c + 52
	aF = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(dn))) = dm
	an = 0
	if aF == an {
		P = an
		goto h
	}
	do = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < do {
		P = an
		goto h
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = dp
	if dp != 0 {
		P = an
		goto h
	}
	Fn2144(m, aF)
	a = m.M
	P = an
	goto h
bZ:
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dr
	ds = 0
	if dr == ds {
		aH = ds
		aI = c
		goto n
	}
	e = 0
	f = h
	goto a
b4:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = b + 64
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b + 204
	dy = 16
	gT = m.G0
	aG = gT - dy
	m.G0 = aG
	*(*int32)(unsafe.Add(a, uint32(aG)+12)) = b + dy
	dz = 4
	gU = *(*int32)(unsafe.Add(a, uint32(g+dz)))
	gV = int32(*(*uint8)(unsafe.Add(a, uint32(gU+87))))
	if gV&dz != 0 {
		goto b5
	}
	gW = 0
	gX = *(*int32)(unsafe.Add(a, _consts[67]))
	Fn4116(m, gX, 16924329)
	a = m.M
	dA = gW
b6:
	m.G0 = aG + 16
	if dA != 0 {
		goto b7
	}
	dB = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dB {
		e = j
		f = h
		goto a
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dC
	if dC != 0 {
		e = j
		f = h
		goto a
	}
	aH = j
	aI = g
	goto n
b7:
	dD = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	bz = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if -1 < bz {
		Q = bz
		goto b8
	}
	bA = dD + bz
	if bA < 0 {
		dE = bA
		goto b9
	}
	Q = bA
b8:
	if Q <= dD {
		goto b0
	}
	dE = Q
b9:
	*(*int32)(unsafe.Add(a, uint32(b))) = dE
	g0 = *(*int32)(unsafe.Add(a, _consts[81]))
	g1 = Fn4103(m, g0, 16845950, b)
	a = m.M
	dF = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dF {
		e = j
		f = h
		goto a
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dG
	if dG != 0 {
		e = j
		f = h
		goto a
	}
	aH = j
	aI = g
	goto n
b5:
	gY = *(*int32)(unsafe.Add(a, uint32(g+8)))
	gZ = Fn4230(m, g, g+16, gY, 16924795, aG+12, 0)
	a = m.M
	dA = gZ
	goto b6
b3:
	if 1073741823 < aK {
		t = j
		F = Q
		u = h
		goto g
	}
	ef = aK + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ef
	if ef != 0 {
		t = j
		F = Q
		u = h
		goto g
	}
	Fn2144(m, k)
	a = m.M
	t = j
	F = Q
	u = h
	goto g
b2:
	dL = *(*int32)(unsafe.Add(a, uint32(k+16)))
	if dL&64 != 0 {
		bB = 127
		goto ca
	}
	dM = 2
	dN = int32(uint32(dL)>>(uint(dM)%32)) & 7
	if dN == dM {
		goto cb
	}
	dO = 1114111
cc:
	if dN == 1 {
		goto cd
	}
	dP = dO
ce:
	bB = dP
ca:
	g2 = *(*int32)(unsafe.Add(a, uint32(b+40)))
	if uint32(g2) < uint32(bB) {
		goto cf
	}
	g3 = *(*int32)(unsafe.Add(a, uint32(b+44)))
	dQ = *(*int32)(unsafe.Add(a, uint32(b+48)))
	if D <= g3-dQ {
		d7 = dQ
		goto ac
	}
cf:
	g4 = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if g4 != 0 {
		goto ad
	}
	g5 = int32(*(*uint8)(unsafe.Add(a, uint32(b+60))))
	if g5 != 0 {
		goto ad
	}
	g6 = 1
	*(*uint8)(unsafe.Add(a, uint32(b+61))) = uint8(g6)
	dR = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < dR {
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = dR + 1
cg:
	*(*int32)(unsafe.Add(a, uint32(aJ))) = k
	dS = k + 16
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	if dT&64 != 0 {
		dY = 127
		goto ch
	}
	dU = 2
	dV = int32(uint32(dT)>>(uint(dU)%32)) & 7
	if dV == dU {
		goto ci
	}
	dW = 1114111
cj:
	if dV == 1 {
		goto ck
	}
	dX = dW
cl:
	dY = dX
ch:
	*(*int32)(unsafe.Add(a, uint32(b+40))) = dY
	dZ = *(*int32)(unsafe.Add(a, uint32(dS)))
	if dZ&32 == 0 {
		goto cm
	}
	if dZ&64 != 0 {
		goto cn
	}
	d0 = 28
co:
	d1 = k + d0
cp:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = d1
	d2 = 0
	g8 = int32(*(*uint8)(unsafe.Add(a, uint32(b+61))))
	if g8 != 0 {
		d3 = d2
		d4 = d2
		goto cq
	}
	g9 = *(*int32)(unsafe.Add(a, uint32(k+16)))
	d3 = int32(uint32(g9)>>2) & 7
	d4 = D
cq:
	*(*int32)(unsafe.Add(a, uint32(b+44))) = d4
	*(*int32)(unsafe.Add(a, uint32(b+36))) = d3
	d5 = b + 48
	ha = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(d5))) = ha + D
	bC = 0
	goto ab
cb:
	dO = 65535
	goto cc
cd:
	dP = 255
	goto ce
ae:
	bC = ea
	goto ab
ac:
	d8 = 0
	hd = *(*int32)(unsafe.Add(a, uint32(aJ)))
	Fn3044(m, hd, d7, k, d8, D)
	a = m.M
	d9 = b + 48
	he = *(*int32)(unsafe.Add(a, uint32(d9)))
	*(*int32)(unsafe.Add(a, uint32(d9))) = he + D
	ea = d8
	goto ae
ad:
	d6 = -1
	hb = Fn2996(m, aJ, D, bB)
	a = m.M
	if hb == d6 {
		ea = d6
		goto ae
	}
	hc = *(*int32)(unsafe.Add(a, uint32(b+48)))
	d7 = hc
	goto ac
ci:
	dW = 65535
	goto cj
ck:
	dX = 255
	goto cl
cm:
	g7 = *(*int32)(unsafe.Add(a, uint32(k+28)))
	d1 = g7
	goto cp
cn:
	d0 = 20
	goto co
S:
	Fn2144(m, d)
	a = m.M
	goto m
bK:
	if eg&268435456 != 0 {
		goto cr
	}
	em = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < em {
		e = c
		f = i
		goto a
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = en
	if en == 0 {
		goto w
	}
	e = c
	f = i
	goto a
bO:
	*(*uint8)(unsafe.Add(a, uint32(bD+R))) = uint8(ao)
	hl = *(*int32)(unsafe.Add(a, uint32(b)+48))
	bE = hl
	goto R
bN:
	ei = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ei {
		e = c
		f = i
		goto a
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ej
	if ej != 0 {
		e = c
		f = i
		goto a
	}
	goto w
bP:
	*(*uint16)(unsafe.Add(a, uint32(bD+R<<1))) = uint16(ao)
	bE = R
	goto R
cr:
	aM = b + 28
	E = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if E != 0 {
		goto cs
	}
	bG = 0
af:
	aN = *(*int32)(unsafe.Add(a, uint32(d)))
	if -1 < bG {
		goto ct
	}
	if 1073741823 < aN {
		e = c
		f = i
		goto a
	}
	eO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = eO
	if eO == 0 {
		goto w
	}
	e = c
	f = i
	goto a
cs:
	eo = *(*int32)(unsafe.Add(a, uint32(d+16)))
	if eo&64 != 0 {
		bF = 127
		goto cu
	}
	ep = 2
	eq = int32(uint32(eo)>>(uint(ep)%32)) & 7
	if eq == ep {
		goto cv
	}
	er = 1114111
cw:
	if eq == 1 {
		goto cx
	}
	es = er
cy:
	bF = es
cu:
	hm = *(*int32)(unsafe.Add(a, uint32(b+40)))
	if uint32(hm) < uint32(bF) {
		goto cz
	}
	hn = *(*int32)(unsafe.Add(a, uint32(b+44)))
	et = *(*int32)(unsafe.Add(a, uint32(b+48)))
	if E <= hn-et {
		eK = et
		goto ag
	}
cz:
	ho = *(*int32)(unsafe.Add(a, uint32(aM)))
	if ho != 0 {
		goto ah
	}
	hp = int32(*(*uint8)(unsafe.Add(a, uint32(b+60))))
	if hp != 0 {
		goto ah
	}
	hq = 1
	*(*uint8)(unsafe.Add(a, uint32(b+61))) = uint8(hq)
	eu = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < eu {
		goto cA
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = eu + 1
cA:
	*(*int32)(unsafe.Add(a, uint32(aM))) = d
	ev = d + 16
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	if ew&64 != 0 {
		eB = 127
		goto cB
	}
	ex = 2
	ey = int32(uint32(ew)>>(uint(ex)%32)) & 7
	if ey == ex {
		goto cC
	}
	ez = 1114111
cD:
	if ey == 1 {
		goto cE
	}
	eA = ez
cF:
	eB = eA
cB:
	*(*int32)(unsafe.Add(a, uint32(b+40))) = eB
	eC = *(*int32)(unsafe.Add(a, uint32(ev)))
	if eC&32 == 0 {
		goto cG
	}
	if eC&64 != 0 {
		goto cH
	}
	eD = 28
cI:
	eE = d + eD
cJ:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = eE
	eF = 0
	hs = int32(*(*uint8)(unsafe.Add(a, uint32(b+61))))
	if hs != 0 {
		eG = eF
		eH = eF
		goto cK
	}
	ht = *(*int32)(unsafe.Add(a, uint32(d+16)))
	eG = int32(uint32(ht)>>2) & 7
	eH = E
cK:
	*(*int32)(unsafe.Add(a, uint32(b+44))) = eH
	*(*int32)(unsafe.Add(a, uint32(b+36))) = eG
	eI = b + 48
	hu = *(*int32)(unsafe.Add(a, uint32(eI)))
	*(*int32)(unsafe.Add(a, uint32(eI))) = hu + E
	bG = 0
	goto af
cv:
	er = 65535
	goto cw
cx:
	es = 255
	goto cy
ai:
	bG = eN
	goto af
ag:
	eL = 0
	hx = *(*int32)(unsafe.Add(a, uint32(aM)))
	Fn3044(m, hx, eK, d, eL, E)
	a = m.M
	eM = b + 48
	hy = *(*int32)(unsafe.Add(a, uint32(eM)))
	*(*int32)(unsafe.Add(a, uint32(eM))) = hy + E
	eN = eL
	goto ai
ah:
	eJ = -1
	hv = Fn2996(m, aM, E, bF)
	a = m.M
	if hv == eJ {
		eN = eJ
		goto ai
	}
	hw = *(*int32)(unsafe.Add(a, uint32(b+48)))
	eK = hw
	goto ag
cC:
	ez = 65535
	goto cD
cE:
	eA = 255
	goto cF
cG:
	hr = *(*int32)(unsafe.Add(a, uint32(d+28)))
	eE = hr
	goto cJ
cH:
	eD = 20
	goto cI
ct:
	if 1073741823 < aN {
		goto m
	}
	eP = aN + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = eP
	if eP != 0 {
		goto m
	}
	goto S
bf:
	eW = 0
	*(*int32)(unsafe.Add(a, uint32(bH))) = eW
	hA = int32(*(*uint8)(unsafe.Add(a, uint32(b+61))))
	if hA != eW {
		aO = r
		goto u
	}
	hB = *(*int32)(unsafe.Add(a, uint32(r+8)))
	if hB != bI {
		goto cL
	}
	e0 = r
cM:
	hC = Fn3040(m, e0)
	a = m.M
	aO = hC
	goto u
cL:
	eX = Fn3041(m, r, bI)
	a = m.M
	if eX != 0 {
		e0 = eX
		goto cM
	}
	eY = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < eY {
		goto aj
	}
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = eZ
	if eZ != 0 {
		goto aj
	}
	Fn2144(m, r)
	a = m.M
aj:
	aO = 0
	goto u
bg:
	e3 = 0
	*(*int32)(unsafe.Add(a, uint32(bJ))) = e3
	hE = int32(*(*uint8)(unsafe.Add(a, uint32(b+61))))
	if hE != e3 {
		aP = s
		goto y
	}
	hF = *(*int32)(unsafe.Add(a, uint32(s+8)))
	if hF != bK {
		goto cN
	}
	e7 = s
cO:
	hG = Fn3040(m, e7)
	a = m.M
	aP = hG
	goto y
cN:
	e4 = Fn3041(m, s, bK)
	a = m.M
	if e4 != 0 {
		e7 = e4
		goto cO
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < e5 {
		goto ak
	}
	e6 = e5 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = e6
	if e6 != 0 {
		goto ak
	}
	Fn2144(m, s)
	a = m.M
ak:
	aP = 0
	goto y
}
func Fn5499(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, cG, b, cH, D, aV, cI, cJ, cK, cL, cM, cN, aW, aX, cO, E int32
	var cP, af, cQ, aY, aZ, ag, a0, a1, cR, ah, cS, a2, cT, cU, cV, cW int32
	var r, a3, cX, cY, cZ, s, c0, c1, c2, i, c3, c4, a4, ai, aj, c5 int32
	var l, ak, c6, c7, c8, a5, a6, o, c9, a7, a8, da, a9, db, ba, bb int32
	var dc, bc, bd, be, dd, t, bf, bg, bh, F, G, al, de, am, bi, df int32
	var an, ao, H, ap, aq, bj, bk, bl, ar, bm, dg, bn, as, at, bo, dh int32
	var di, dj, dk, dl, dm, dn, do, dp, bp, dq, c, I, J, bq, br, K int32
	var bs, au, bt, av, bu, aw, bv, ax, bw, ay, bx, az, by, aA, bz, aB int32
	var bA, bB, dr, ds, dt, du, dv, dw, dx, dy, dz, dA, dB, dC, dD, dE int32
	var dF, dG, dH, dI, dJ, dK, dL, dM, dN, f, dO, dP, dQ, dR, dS, dT int32
	var dU, dV, L, dW, dX, u, aC, bC, dY, dZ, d0, bD, d1, d2, d3, bE int32
	var d4, bF, d5, p, bG, bH, bI, bJ, aD, g, d6, j, d7, d8, d9, ea int32
	var bK, aE, eb, ec, v, aF, bL, ed, ee, ef, bM, eg, eh, ei, bN, ej int32
	var bO, ek, w, N, q, el, x, bP, em, en, eo, ep, O, bQ, bR, bS int32
	var aG, bT, y, h, eq, k, er, es, et, eu, bU, aH, ev, ew, z, aI int32
	var bV, ex, ey, ez, bW, eA, eB, eC, bX, eD, bY, eE, A, P, aJ, Q int32
	var eF, B, bZ, eG, eH, eI, b0, b1, eJ, R, aK, b2, b3, b4, b5, b6 int32
	var b7, b8, eK, eL, eM, eN, eO, eP, eQ, b9, aL, eR, S, aM, ca, eS int32
	var eT, cb, eU, eV, cc, aN, cd, eW, eX, T, ce, aO, cf, eY, eZ, aP int32
	var e0, e1, cg, aQ, e2, e3, U, ch, aR, ci, e4, e5, aS, e6, e7, cj int32
	var aT, C, e8, e9, fa, ck, fb, fc, fd, fe, cl, cm, ff, aU, V, cn int32
	var n, W, co, cp, X, cq, cr, Y, cs, ct, Z, cu, cv, aa, cw, cx int32
	var ab, cy, cz, ac, cA, cB, ad, cC, cD, ae, cE, cF, e int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = cW, cY, c2, dc, dR, dU, dX, ea, ec, ep, eu, ew, eI, eM, eV, e1
	_, _, _, _, _ = e7, e8, fa, fc, fe
	d = 0
	cG = m.G0
	b = cG - 176
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = d
	*(*int32)(unsafe.Add(a, uint32(b+112))) = b + 152
	*(*int32)(unsafe.Add(a, uint32(b+116))) = b + 148
	*(*int32)(unsafe.Add(a, uint32(b+120))) = b + 144
	*(*int32)(unsafe.Add(a, uint32(b+124))) = b + 140
	*(*int32)(unsafe.Add(a, uint32(b+128))) = b + 136
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = b + 168
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = b + 164
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = b + 160
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = b + 156
	cH = m.G0
	D = cH - 16
	m.G0 = D
	if l1 == d {
		goto h
	}
	aV = 4
	cI = *(*int32)(unsafe.Add(a, uint32(l1+aV)))
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(cI+87))))
	if cJ&aV == 0 {
		goto h
	}
	if l2 == 0 {
		goto X
	}
	cK = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	cL = *(*int32)(unsafe.Add(a, uint32(cK+84)))
	if cL&536870912 == 0 {
		goto h
	}
X:
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = b + 96
	cM = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	cN = Fn4235(m, l1+16, cM, l2, 0, 16984712, 20437328, D+12)
	a = m.M
	aW = cN
Y:
	m.G0 = D + 16
	if aW == 0 {
		e = d
		goto b
	}
	aX = 20437008
	cO = m.G0
	E = cO - 16
	m.G0 = E
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(l0+85))))
	if cP&2 == 0 {
		goto z
	}
	af = *(*int32)(unsafe.Add(a, uint32(l0+448)))
	if af == 0 {
		goto Z
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(af+44)))
	if cQ == aX {
		r = af
		goto A
	}
Z:
	aY = *(*int32)(unsafe.Add(a, uint32(l0+172)))
	aZ = *(*int32)(unsafe.Add(a, uint32(aY+8)))
	if aZ < 2 {
		goto z
	}
	ag = aY + 20
	a0 = aZ + -1
aa:
	a1 = *(*int32)(unsafe.Add(a, uint32(ag)))
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(a1+85))))
	if cR&2 == 0 {
		goto B
	}
	ah = *(*int32)(unsafe.Add(a, uint32(a1+448)))
	if ah == 0 {
		goto B
	}
	cS = *(*int32)(unsafe.Add(a, uint32(ah+44)))
	if cS == aX {
		r = ah
		goto A
	}
B:
	a2 = a0 + -1
	if a2 != 0 {
		ag = ag + 4
		a0 = a2
		goto aa
	}
z:
	cT = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	*(*int32)(unsafe.Add(a, uint32(E))) = cT
	cU = 0
	cV = *(*int32)(unsafe.Add(a, _consts[73]))
	cW = Fn4103(m, cV, 16923199, E)
	a = m.M
	r = cU
A:
	m.G0 = E + 16
	if r == 0 {
		e = d
		goto b
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(r+4)))
	if a3 == 20198044 {
		goto C
	}
	cX = Fn2627(m, a3, 20198044)
	a = m.M
	if cX != 0 {
		goto C
	}
	cY = Fn4136(m)
	a = m.M
	s = 0
ab:
	if s != 0 {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 16786151
	c0 = 0
	c1 = *(*int32)(unsafe.Add(a, _consts[67]))
	c2 = Fn4103(m, c1, 16944314, b)
	a = m.M
	e = c0
b:
	m.G0 = b + 176
	return e
h:
	Fn4147(m, 16961155, 1435)
	a = m.M
	aW = 0
	goto Y
ac:
	i = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if i == 0 {
		goto c
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(i+4)))
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(c3+87))))
	if c4&16 == 0 {
		goto ad
	}
	a4 = 4
	ai = *(*int32)(unsafe.Add(a, uint32(s+a4)))
	aj = b + 172
	c5 = m.G0
	l = c5 - 16
	m.G0 = l
	ak = *(*int32)(unsafe.Add(a, uint32(ai+a4)))
	if ak == 20193232 {
		goto i
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(ak+84)))
	if c6&536870912 != 0 {
		goto i
	}
	c7 = Fn2627(m, ak, 20193232)
	a = m.M
	if c7 != 0 {
		goto i
	}
	Fn4147(m, 16960634, 2568)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aj))) = 0
	al = -1
D:
	m.G0 = l + 16
	if al != 0 {
		goto ae
	}
	de = *(*int32)(unsafe.Add(a, uint32(s)))
	Fn4116(m, de, 16798815)
	a = m.M
ae:
	am = *(*int32)(unsafe.Add(a, uint32(b)+172))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = am
	if am != 0 {
		an = am
		goto j
	}
	e = d
	goto b
C:
	cZ = *(*int32)(unsafe.Add(a, uint32(r+12)))
	s = cZ
	goto ab
c:
	bp = 0
	dq = *(*int32)(unsafe.Add(a, uint32(l0+152)))
	c = m.T0[dq].(func(*base.Module, int32, int32) int32)(m, l0, bp)
	a = m.M
	if c != 0 {
		goto af
	}
	I = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if I == 0 {
		e = bp
		goto b
	}
	J = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = J
	bq = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bq {
		e = J
		goto b
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = br
	if br != 0 {
		e = J
		goto b
	}
	Fn2144(m, I)
	a = m.M
	e = J
	goto b
j:
	ao = *(*int32)(unsafe.Add(a, uint32(an+4)))
	H = *(*int32)(unsafe.Add(a, uint32(s+8)))
	if ao != H {
		goto ag
	}
	bo = 1
ah:
	if bo == 0 {
		goto c
	}
	dh = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if dh != 0 {
		goto c
	}
	di = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if di != 0 {
		goto c
	}
	dj = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if dj != 0 {
		goto c
	}
	dk = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if dk != 0 {
		goto c
	}
	dl = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if dl != 0 {
		goto c
	}
	dm = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if dm != 0 {
		goto c
	}
	dn = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if dn != 0 {
		goto c
	}
	do = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if do != 0 {
		goto c
	}
	dp = *(*int32)(unsafe.Add(a, uint32(b)+168))
	e = dp
	goto b
ad:
	bi = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bi {
		an = i
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = bi + 1
	df = *(*int32)(unsafe.Add(a, uint32(b)+168))
	an = df
	goto j
i:
	c8 = *(*int32)(unsafe.Add(a, uint32(i+4)))
	if c8 != 20225472 {
		goto ai
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(i+12)))
	if a5 != -1 {
		be = a5
		goto E
	}
ai:
	a6 = Fn2165(m, i)
	a = m.M
	if a6 != -1 {
		be = a6
		goto E
	}
	o = Fn4125(m)
	a = m.M
	c9 = *(*int32)(unsafe.Add(a, uint32(o+4)))
	a7 = *(*int32)(unsafe.Add(a, _consts[73]))
	if c9 == a7 {
		goto aj
	}
	Fn4105(m, o)
	a = m.M
k:
	*(*int32)(unsafe.Add(a, uint32(aj))) = 0
	al = -1
	goto D
E:
	dd = Fn1781(m, ai, i, be, l+12)
	a = m.M
	if dd != -3 {
		goto ak
	}
	F = 0
	G = -1
l:
	*(*int32)(unsafe.Add(a, uint32(aj))) = F
	al = G
	goto D
aj:
	a8 = *(*int32)(unsafe.Add(a, uint32(ai+4)))
	if a8 != 20193232 {
		goto al
	}
	ba = 17036955
	bb = a7
am:
	*(*int32)(unsafe.Add(a, uint32(l))) = i
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = o
	dc = Fn4103(m, bb, ba, l)
	a = m.M
	bc = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bc {
		goto k
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bd
	if bd != 0 {
		goto k
	}
	Fn2144(m, o)
	a = m.M
	goto k
al:
	da = Fn2627(m, a8, 20193232)
	a = m.M
	if da != 0 {
		goto an
	}
	a9 = 17036996
ao:
	db = *(*int32)(unsafe.Add(a, _consts[73]))
	ba = a9
	bb = db
	goto am
an:
	a9 = 17036955
	goto ao
ak:
	t = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if t == 0 {
		bf = 0
		F = bf
		G = bf
		goto l
	}
	bg = 1
	bh = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bh {
		F = t
		G = bg
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = bh + 1
	F = t
	G = bg
	goto l
ag:
	ap = *(*int32)(unsafe.Add(a, uint32(ao+172)))
	if ap != 0 {
		goto ap
	}
	aq = ao
aq:
	if aq != H {
		goto ar
	}
	at = 1
F:
	bo = base.B2i32(at != 0)
	goto ah
m:
	at = as
	goto F
ap:
	bk = 0
	bl = *(*int32)(unsafe.Add(a, uint32(ap+8)))
	if bl < 1 {
		as = bk
		goto m
	}
	ar = ap + 16
	bm = bl
as:
	dg = *(*int32)(unsafe.Add(a, uint32(ar)))
	if dg == H {
		goto at
	}
	bn = bm + -1
	if bn == 0 {
		as = bk
		goto m
	}
	ar = ar + 4
	bm = bn
	goto as
au:
	as = base.B2i32(H == 20217688)
	goto m
ar:
	bj = *(*int32)(unsafe.Add(a, uint32(aq+128)))
	if bj != 0 {
		aq = bj
		goto aq
	}
	goto au
at:
	at = 1
	goto F
af:
	K = c + 28
	bs = 0
	*(*int32)(unsafe.Add(a, uint32(K))) = bs
	au = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if au == bs {
		goto G
	}
	bt = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < bt {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = bt + 1
G:
	av = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if av == 0 {
		goto H
	}
	bu = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < bu {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = bu + 1
H:
	aw = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if aw == 0 {
		goto I
	}
	bv = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < bv {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = bv + 1
I:
	ax = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if ax == 0 {
		goto J
	}
	bw = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < bw {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = bw + 1
J:
	ay = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if ay == 0 {
		goto K
	}
	bx = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < bx {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = bx + 1
K:
	az = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if az == 0 {
		goto L
	}
	by = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < by {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = by + 1
L:
	aA = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if aA == 0 {
		goto M
	}
	bz = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < bz {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = bz + 1
M:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if aB == 0 {
		goto N
	}
	bA = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < bA {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = bA + 1
N:
	bB = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if bB == 0 {
		goto O
	}
	dr = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if dr != 0 {
		goto av
	}
	ds = Fn2169(m, bB, 16865606, b+164)
	a = m.M
	if ds < 0 {
		goto a
	}
av:
	dt = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if dt != 0 {
		goto aw
	}
	du = *(*int32)(unsafe.Add(a, uint32(b)+168))
	dv = Fn2169(m, du, 16913575, b+160)
	a = m.M
	if dv < 0 {
		goto a
	}
aw:
	dw = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if dw != 0 {
		goto ax
	}
	dx = *(*int32)(unsafe.Add(a, uint32(b)+168))
	dy = Fn2169(m, dx, 16872577, b+156)
	a = m.M
	if dy < 0 {
		goto a
	}
ax:
	dz = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if dz != 0 {
		goto ay
	}
	dA = *(*int32)(unsafe.Add(a, uint32(b)+168))
	dB = Fn2169(m, dA, 16862131, b+152)
	a = m.M
	if dB < 0 {
		goto a
	}
ay:
	dC = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if dC != 0 {
		goto az
	}
	dD = *(*int32)(unsafe.Add(a, uint32(b)+168))
	dE = Fn2169(m, dD, 16872567, b+148)
	a = m.M
	if dE < 0 {
		goto a
	}
az:
	dF = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if dF != 0 {
		goto aA
	}
	dG = *(*int32)(unsafe.Add(a, uint32(b)+168))
	dH = Fn2169(m, dG, 16901241, b+144)
	a = m.M
	if dH < 0 {
		goto a
	}
aA:
	dI = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if dI != 0 {
		goto aB
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(b)+168))
	dK = Fn2169(m, dJ, 16936697, b+140)
	a = m.M
	if dK < 0 {
		goto a
	}
aB:
	dL = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if dL != 0 {
		goto O
	}
	dM = *(*int32)(unsafe.Add(a, uint32(b)+168))
	dN = Fn2169(m, dM, 16798100, b+136)
	a = m.M
	if dN < 0 {
		goto a
	}
O:
	f = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if f != 0 {
		goto aC
	}
	p = 44
d:
	*(*int32)(unsafe.Add(a, uint32(c+16))) = p
	bG = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if bG != 0 {
		goto aD
	}
	bI = 1
aE:
	*(*uint8)(unsafe.Add(a, uint32(c+8))) = uint8(bI)
	bJ = 16872577
	aD = c + 24
	g = *(*int32)(unsafe.Add(a, uint32(b)+156))
	d6 = m.G0
	j = d6 - 32
	m.G0 = j
	if g != 0 {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = -1
P:
	N = 0
n:
	m.G0 = j + 32
	if N != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+152))
	el = m.G0
	x = el - 16
	m.G0 = x
	if q != 0 {
		goto aG
	}
	bP = Fn3082(m, 17059326, 2, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(K))) = bP
	if bP != 0 {
		goto e
	}
	aG = -1
Q:
	m.G0 = x + 16
	if aG != 0 {
		goto a
	}
	bT = 16872567
	y = c + 20
	h = *(*int32)(unsafe.Add(a, uint32(b)+148))
	eq = m.G0
	k = eq - 32
	m.G0 = k
	if h != 0 {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = 34
R:
	P = 0
o:
	m.G0 = k + 32
	if P != 0 {
		goto a
	}
	aJ = c + 12
	Q = *(*int32)(unsafe.Add(a, uint32(b)+144))
	eF = m.G0
	B = eF - 16
	m.G0 = B
	if Q != 0 {
		goto aI
	}
	bZ = 0
	*(*int32)(unsafe.Add(a, uint32(aJ))) = bZ
	R = bZ
p:
	m.G0 = B + 16
	if R != 0 {
		goto a
	}
	aK = 0
	b2 = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if b2 == aK {
		b4 = aK
		goto aJ
	}
	b3 = Fn2163(m, b2)
	a = m.M
	if b3 < 0 {
		goto a
	}
	b4 = b3
aJ:
	*(*uint8)(unsafe.Add(a, uint32(c+9))) = uint8(b4)
	b5 = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if b5 == 0 {
		b7 = aK
		goto aK
	}
	b6 = Fn2163(m, b5)
	a = m.M
	if b6 < 0 {
		goto a
	}
	b7 = b6
aK:
	*(*uint8)(unsafe.Add(a, uint32(c+10))) = uint8(b7)
	b8 = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if uint32(b8) < 6 {
		goto aL
	}
	eK = 0
	eL = *(*int32)(unsafe.Add(a, _consts[73]))
	eM = Fn4103(m, eL, 16912126, eK)
	a = m.M
a:
	ff = *(*int32)(unsafe.Add(a, uint32(c)))
	aU = ff
	V = 0
aM:
	if 1073741823 < aU {
		n = V
		goto q
	}
	cn = aU + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cn
	if cn != 0 {
		n = V
		goto q
	}
	Fn2144(m, c)
	a = m.M
	n = V
q:
	W = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if W == 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 0
	co = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < co {
		goto r
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = cp
	if cp != 0 {
		goto r
	}
	Fn2144(m, W)
	a = m.M
r:
	X = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if X == 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = 0
	cq = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cq {
		goto s
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = cr
	if cr != 0 {
		goto s
	}
	Fn2144(m, X)
	a = m.M
s:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if Y == 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = 0
	cs = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cs {
		goto t
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = ct
	if ct != 0 {
		goto t
	}
	Fn2144(m, Y)
	a = m.M
t:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if Z == 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	cu = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cu {
		goto u
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = cv
	if cv != 0 {
		goto u
	}
	Fn2144(m, Z)
	a = m.M
u:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if aa == 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
	cw = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cw {
		goto v
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = cx
	if cx != 0 {
		goto v
	}
	Fn2144(m, aa)
	a = m.M
v:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if ab == 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = 0
	cy = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cy {
		goto w
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = cz
	if cz != 0 {
		goto w
	}
	Fn2144(m, ab)
	a = m.M
w:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if ac == 0 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = 0
	cA = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cA {
		goto x
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = cB
	if cB != 0 {
		goto x
	}
	Fn2144(m, ac)
	a = m.M
x:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if ad == 0 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	cC = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cC {
		goto y
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = cD
	if cD != 0 {
		goto y
	}
	Fn2144(m, ad)
	a = m.M
y:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if ae == 0 {
		e = n
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 0
	cE = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cE {
		e = n
		goto b
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = cF
	if cF != 0 {
		e = n
		goto b
	}
	Fn2144(m, ae)
	a = m.M
	e = n
	goto b
aC:
	dO = *(*int32)(unsafe.Add(a, uint32(f+4)))
	dP = int32(*(*uint8)(unsafe.Add(a, uint32(dO+87))))
	if dP&16 == 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+64)) = 16865606
		*(*int32)(unsafe.Add(a, uint32(b)+68)) = f
		dQ = *(*int32)(unsafe.Add(a, _consts[73]))
		dR = Fn4103(m, dQ, 16974830, b+64)
		a = m.M
		goto a
	}
	dS = *(*int32)(unsafe.Add(a, uint32(f+4)))
	dT = int32(*(*uint8)(unsafe.Add(a, uint32(dS+87))))
	if dT&16 != 0 {
		goto aN
	}
	dU = Fn4136(m)
	a = m.M
	L = -1
aO:
	if L < 0 {
		goto a
	}
	if L == 1 {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 16865606
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = L
	dW = *(*int32)(unsafe.Add(a, _consts[73]))
	dX = Fn4103(m, dW, 16942086, b+80)
	a = m.M
	goto a
aN:
	dV = *(*int32)(unsafe.Add(a, uint32(f+8)))
	L = dV
	goto aO
aP:
	u = *(*int32)(unsafe.Add(a, uint32(f+16)))
	aC = u & 32
	switch int32(uint32(u)>>2)&7 + -1 {
	case 0:
		goto aQ
	case 1:
		goto aR
	default:
	}
	if aC == 0 {
		goto aS
	}
	if u&64 != 0 {
		goto aT
	}
	bE = 28
aU:
	bF = f + bE
aV:
	d5 = *(*int32)(unsafe.Add(a, uint32(bF)))
	p = d5
	goto d
aR:
	if aC == 0 {
		goto aW
	}
	if u&64 != 0 {
		goto aX
	}
	bD = 28
aY:
	d1 = int32(*(*uint16)(unsafe.Add(a, uint32(f+bD))))
	p = d1
	goto d
aQ:
	if aC == 0 {
		goto aZ
	}
	if u&64 != 0 {
		goto a0
	}
	bC = 28
a1:
	dY = int32(*(*uint8)(unsafe.Add(a, uint32(f+bC))))
	p = dY
	goto d
aZ:
	dZ = *(*int32)(unsafe.Add(a, uint32(f+28)))
	d0 = int32(*(*uint8)(unsafe.Add(a, uint32(dZ))))
	p = d0
	goto d
a0:
	bC = 20
	goto a1
aW:
	d2 = *(*int32)(unsafe.Add(a, uint32(f+28)))
	d3 = int32(*(*uint16)(unsafe.Add(a, uint32(d2))))
	p = d3
	goto d
aX:
	bD = 20
	goto aY
aS:
	d4 = *(*int32)(unsafe.Add(a, uint32(f+28)))
	bF = d4
	goto aV
aT:
	bE = 20
	goto aU
aD:
	bH = Fn2163(m, bG)
	a = m.M
	if bH < 0 {
		goto a
	}
	bI = bH
	goto aE
aF:
	if g == 20198636 {
		*(*int32)(unsafe.Add(a, uint32(aD))) = -1
		goto P
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(g+4)))
	d8 = int32(*(*uint8)(unsafe.Add(a, uint32(d7+87))))
	if d8&16 == 0 {
		*(*int32)(unsafe.Add(a, uint32(j))) = bJ
		*(*int32)(unsafe.Add(a, uint32(j)+4)) = g
		d9 = *(*int32)(unsafe.Add(a, _consts[73]))
		ea = Fn4103(m, d9, 16975900, j)
		a = m.M
		N = -1
		goto n
	}
	bK = -1
	aE = Fn3117(m, g)
	a = m.M
	if aE < 0 {
		N = bK
		goto n
	}
	if aE != 1 {
		*(*int32)(unsafe.Add(a, uint32(j)+16)) = bJ
		*(*int32)(unsafe.Add(a, uint32(j)+20)) = aE
		eb = *(*int32)(unsafe.Add(a, _consts[73]))
		ec = Fn4103(m, eb, 16942147, j+16)
		a = m.M
		N = bK
		goto n
	}
	v = *(*int32)(unsafe.Add(a, uint32(g+16)))
	aF = v & 32
	switch int32(uint32(v)>>2)&7 + -1 {
	case 0:
		goto a2
	case 1:
		goto a3
	default:
	}
	if aF == 0 {
		goto a4
	}
	if v&64 != 0 {
		goto a5
	}
	bN = 28
a6:
	bO = g + bN
a7:
	ek = *(*int32)(unsafe.Add(a, uint32(bO)))
	w = ek
f:
	*(*int32)(unsafe.Add(a, uint32(aD))) = w
	goto P
a3:
	if aF == 0 {
		goto a8
	}
	if v&64 != 0 {
		goto a9
	}
	bM = 28
ba:
	eg = int32(*(*uint16)(unsafe.Add(a, uint32(g+bM))))
	w = eg
	goto f
a2:
	if aF == 0 {
		goto bb
	}
	if v&64 != 0 {
		goto bc
	}
	bL = 28
bd:
	ed = int32(*(*uint8)(unsafe.Add(a, uint32(g+bL))))
	w = ed
	goto f
bb:
	ee = *(*int32)(unsafe.Add(a, uint32(g+28)))
	ef = int32(*(*uint8)(unsafe.Add(a, uint32(ee))))
	w = ef
	goto f
bc:
	bL = 20
	goto bd
a8:
	eh = *(*int32)(unsafe.Add(a, uint32(g+28)))
	ei = int32(*(*uint16)(unsafe.Add(a, uint32(eh))))
	w = ei
	goto f
a9:
	bM = 20
	goto ba
a4:
	ej = *(*int32)(unsafe.Add(a, uint32(g+28)))
	bO = ej
	goto a7
a5:
	bN = 20
	goto a6
e:
	aG = 0
	goto Q
aG:
	em = *(*int32)(unsafe.Add(a, uint32(q+4)))
	en = int32(*(*uint8)(unsafe.Add(a, uint32(em+87))))
	if en&16 == 0 {
		*(*int32)(unsafe.Add(a, uint32(x))) = 16862131
		*(*int32)(unsafe.Add(a, uint32(x)+4)) = q
		eo = *(*int32)(unsafe.Add(a, _consts[73]))
		ep = Fn4103(m, eo, 16975435, x)
		a = m.M
		aG = -1
		goto Q
	}
	O = *(*int32)(unsafe.Add(a, uint32(K)))
	bQ = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bQ {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = bQ + 1
be:
	*(*int32)(unsafe.Add(a, uint32(K))) = q
	if O == 0 {
		goto e
	}
	bR = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bR {
		goto e
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bS
	if bS != 0 {
		goto e
	}
	Fn2144(m, O)
	a = m.M
	goto e
aH:
	if h == 20198636 {
		*(*int32)(unsafe.Add(a, uint32(y))) = -1
		goto R
	}
	er = *(*int32)(unsafe.Add(a, uint32(h+4)))
	es = int32(*(*uint8)(unsafe.Add(a, uint32(er+87))))
	if es&16 == 0 {
		*(*int32)(unsafe.Add(a, uint32(k))) = bT
		*(*int32)(unsafe.Add(a, uint32(k)+4)) = h
		et = *(*int32)(unsafe.Add(a, _consts[73]))
		eu = Fn4103(m, et, 16975900, k)
		a = m.M
		P = -1
		goto o
	}
	bU = -1
	aH = Fn3117(m, h)
	a = m.M
	if aH < 0 {
		P = bU
		goto o
	}
	if aH != 1 {
		*(*int32)(unsafe.Add(a, uint32(k)+16)) = bT
		*(*int32)(unsafe.Add(a, uint32(k)+20)) = aH
		ev = *(*int32)(unsafe.Add(a, _consts[73]))
		ew = Fn4103(m, ev, 16942147, k+16)
		a = m.M
		P = bU
		goto o
	}
	z = *(*int32)(unsafe.Add(a, uint32(h+16)))
	aI = z & 32
	switch int32(uint32(z)>>2)&7 + -1 {
	case 0:
		goto bf
	case 1:
		goto bg
	default:
	}
	if aI == 0 {
		goto bh
	}
	if z&64 != 0 {
		goto bi
	}
	bX = 28
bj:
	bY = h + bX
bk:
	eE = *(*int32)(unsafe.Add(a, uint32(bY)))
	A = eE
g:
	*(*int32)(unsafe.Add(a, uint32(y))) = A
	goto R
bg:
	if aI == 0 {
		goto bl
	}
	if z&64 != 0 {
		goto bm
	}
	bW = 28
bn:
	eA = int32(*(*uint16)(unsafe.Add(a, uint32(h+bW))))
	A = eA
	goto g
bf:
	if aI == 0 {
		goto bo
	}
	if z&64 != 0 {
		goto bp
	}
	bV = 28
bq:
	ex = int32(*(*uint8)(unsafe.Add(a, uint32(h+bV))))
	A = ex
	goto g
bo:
	ey = *(*int32)(unsafe.Add(a, uint32(h+28)))
	ez = int32(*(*uint8)(unsafe.Add(a, uint32(ey))))
	A = ez
	goto g
bp:
	bV = 20
	goto bq
bl:
	eB = *(*int32)(unsafe.Add(a, uint32(h+28)))
	eC = int32(*(*uint16)(unsafe.Add(a, uint32(eB))))
	A = eC
	goto g
bm:
	bW = 20
	goto bn
bh:
	eD = *(*int32)(unsafe.Add(a, uint32(h+28)))
	bY = eD
	goto bk
bi:
	bX = 20
	goto bj
aI:
	eG = *(*int32)(unsafe.Add(a, uint32(Q+4)))
	if eG != 20189268 {
		*(*int32)(unsafe.Add(a, uint32(B))) = 16901241
		*(*int32)(unsafe.Add(a, uint32(B)+4)) = Q
		eH = *(*int32)(unsafe.Add(a, _consts[73]))
		eI = Fn4103(m, eH, 16975028, B)
		a = m.M
		R = -1
		goto p
	}
	b0 = -1
	b1 = Fn1655(m, Q)
	a = m.M
	if b1 != b0 {
		goto br
	}
	eJ = Fn4117(m)
	a = m.M
	if eJ != 0 {
		R = b0
		goto p
	}
br:
	*(*int32)(unsafe.Add(a, uint32(aJ))) = b1
	R = 0
	goto p
aL:
	eN = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if eN != 20198636 {
		goto S
	}
	eO = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if eO != 0 {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = 3
T:
	b9 = 16
	aL = *(*int32)(unsafe.Add(a, uint32(c+b9)))
	eR = m.G0
	S = eR - b9
	m.G0 = S
	switch aL + -10 {
	case 0, 3:
		cb = 16911552
		goto bs
	default:
	}
	if aL == 32 {
	}
	aM = 0
	ca = *(*int32)(unsafe.Add(a, uint32(c+28)))
	eS = *(*int32)(unsafe.Add(a, uint32(ca+8)))
	eT = Fn3159(m, ca, aL, aM, eS, 1)
	a = m.M
	if eT < aM {
		cc = aM
		goto bt
	}
	cb = 16911565
bs:
	*(*int32)(unsafe.Add(a, uint32(S))) = 16865606
	eU = *(*int32)(unsafe.Add(a, _consts[75]))
	eV = Fn4103(m, eU, cb, S)
	a = m.M
	cc = -1
bt:
	m.G0 = S + 16
	if cc != 0 {
		goto a
	}
	aN = *(*int32)(unsafe.Add(a, uint32(c+24)))
	cd = c + 9
	eW = int32(*(*uint8)(unsafe.Add(a, uint32(cd))))
	eX = m.G0
	T = eX - 16
	m.G0 = T
	ce = 16911552
	switch aN + -10 {
	case 0, 3:
		aP = ce
		goto U
	default:
	}
	if aN != 32 {
		goto bu
	}
	if base.B2i32(eW == 0) == 0 {
		aP = ce
		goto U
	}
bu:
	aO = 0
	cf = *(*int32)(unsafe.Add(a, uint32(c+28)))
	eY = *(*int32)(unsafe.Add(a, uint32(cf+8)))
	eZ = Fn3159(m, cf, aN, aO, eY, 1)
	a = m.M
	if eZ < aO {
		cg = aO
		goto bv
	}
	aP = 16911565
U:
	*(*int32)(unsafe.Add(a, uint32(T))) = 16872577
	e0 = *(*int32)(unsafe.Add(a, _consts[75]))
	e1 = Fn4103(m, e0, aP, T)
	a = m.M
	cg = -1
bv:
	m.G0 = T + 16
	if cg != 0 {
		goto a
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(c+20)))
	e2 = int32(*(*uint8)(unsafe.Add(a, uint32(cd))))
	e3 = m.G0
	U = e3 - 16
	m.G0 = U
	ch = 16911552
	switch aQ + -10 {
	case 0, 3:
		aS = ch
		goto V
	default:
	}
	if aQ != 32 {
		goto bw
	}
	if base.B2i32(e2 == 0) == 0 {
		aS = ch
		goto V
	}
bw:
	aR = 0
	ci = *(*int32)(unsafe.Add(a, uint32(c+28)))
	e4 = *(*int32)(unsafe.Add(a, uint32(ci+8)))
	e5 = Fn3159(m, ci, aQ, aR, e4, 1)
	a = m.M
	if e5 < aR {
		cj = aR
		goto bx
	}
	aS = 16911565
V:
	*(*int32)(unsafe.Add(a, uint32(U))) = 16872567
	e6 = *(*int32)(unsafe.Add(a, _consts[75]))
	e7 = Fn4103(m, e6, aS, U)
	a = m.M
	cj = -1
bx:
	m.G0 = U + 16
	if cj != 0 {
		goto a
	}
	aT = *(*int32)(unsafe.Add(a, uint32(c+24)))
	C = *(*int32)(unsafe.Add(a, uint32(c+16)))
	e8 = base.B2i32(C == -1)
	if C == -1 {
		goto W
	}
	if C != aT {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 16865606
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 16872577
	e9 = *(*int32)(unsafe.Add(a, _consts[75]))
	fa = Fn4103(m, e9, 16911533, b+16)
	a = m.M
	goto a
S:
	if b8 == 3 {
		goto T
	}
	eP = *(*int32)(unsafe.Add(a, uint32(y)))
	if eP != -1 {
		goto T
	}
	eQ = *(*int32)(unsafe.Add(a, _consts[73]))
	Fn4116(m, eQ, 16953772)
	a = m.M
	goto a
W:
	ck = *(*int32)(unsafe.Add(a, uint32(y)))
	if C == -1 {
		goto by
	}
	if C == ck {
		*(*int32)(unsafe.Add(a, uint32(b)+32)) = 16865606
		*(*int32)(unsafe.Add(a, uint32(b)+36)) = 16872567
		fb = *(*int32)(unsafe.Add(a, _consts[75]))
		fc = Fn4103(m, fb, 16911533, b+32)
		a = m.M
		goto a
	}
by:
	if aT == -1 {
		goto bz
	}
	if aT == ck {
		*(*int32)(unsafe.Add(a, uint32(b)+48)) = 16872577
		*(*int32)(unsafe.Add(a, uint32(b)+52)) = 16872567
		fd = *(*int32)(unsafe.Add(a, _consts[75]))
		fe = Fn4103(m, fd, 16911533, b+48)
		a = m.M
		goto a
	}
bz:
	cl = *(*int32)(unsafe.Add(a, uint32(c)))
	if !(cl <= 1073741823) {
		n = c
		goto q
	}
	cm = cl + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = cm
	aU = cm
	V = c
	goto aM
}
func Fn7265(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var eq, b, er, bT, af, bU, p, r, bV, av, a3, bW, bX, ag, es, et int32
	var eu, t, ev, ew, ex, bY, ey, h, ez, aw, eA, ax, eB, bZ, ay, eC int32
	var a4, J, b0, b1, b2, b3, a5, b4, b5, b6, a6, b7, b8, eD, ah, b9 int32
	var eE, eF, ca, a7, u, cb, eG, az, eH, eI, eJ, aA, a8, eK, cc, eL int32
	var cd, ce, a9, ba, cf, bb, K, L, cg, eM, eN, j, eO, aB, eP, aC int32
	var eQ, ch, aD, eR, bc, N, ci, cj, ck, cl, bd, cm, cn, co, be, cp int32
	var cq, eS, ai, cr, eT, eU, eV, v, eW, eX, eY, cs, eZ, bf, ct, bg int32
	var aj, O, cu, e0, e1, k, e2, aE, e3, aF, e4, cv, aG, e5, bh, P int32
	var cw, cx, cy, cz, bi, cA, cB, cC, bj, cD, cE, e6, ak, cF, e7, e8 int32
	var e9, w, fa, fb, fc, cG, fd, bk, cH, bl, aH, Q, fe, ff, l, fg int32
	var aI, fh, aJ, fi, cI, aK, fj, bm, R, cJ, cK, cL, cM, bn, cN, cO int32
	var cP, bo, cQ, cR, fk, al, cS, fl, fm, fn, x, fo, fp, fq, cT, fr int32
	var bp, cU, cV, bq, cW, cX, br, cY, fs, S, T, y, o, d, z, A int32
	var bs, bt, aL, aM, ft, fu, fv, fw, B, cZ, aN, fx, fy, g, fz, aO int32
	var fA, aP, fB, c0, aQ, fC, bu, U, c1, c2, c3, c4, bv, c5, c6, c7 int32
	var bw, c8, c9, fD, am, bx, s, by, da, C, D, E, F, G, H, db int32
	var bz, V, W, X, Y, Z, aa, an, ab, ao, ap, bA, bB, bC, dc, dd int32
	var fE, de, df, fF, fG, fH, aR, fI, aS, bD, bE, fJ, aT, dg, dh, di int32
	var fK, bF, fL, fM, fN, ac, dj, bG, ad, aU, bH, bI, aV, aW, fO, dk int32
	var fP, fQ, dl, fR, dm, aq, bJ, fS, dn, do, aX, dp, dq, aY, dr, ds int32
	var dt, bK, fT, du, dv, fU, dw, bL, fV, e, dx, dy, dz, fW, fX, dA int32
	var fY, f, dB, ar, dC, dD, dE, dF, dG, as, fZ, aZ, bM, f0, f1, dH int32
	var dI, dJ, f2, dK, f3, dL, dM, bN, dN, dO, f4, dP, dQ, f5, f6, n int32
	var dR, dS, dT, dU, dV, dW, dX, dY, f7, dZ, f8, d0, bO, f9, q, d1 int32
	var d2, d3, d4, ga, d5, gb, d6, bP, gc, ae, d7, d8, gd, d9, ea, ge int32
	var gf, i, gg, gh, eb, a0, ec, a1, bQ, ed, I, gi, bR, ee, a2, ef int32
	var eg, eh, ei, ej, ek, el, em, bS, en, eo, ep, at, au, c int32
	_, _, _, _, _, _, _ = ey, eZ, fd, fr, fG, f6, gf
	eq = m.G0
	b = eq - 160
	m.G0 = b
	if l3 != 0 {
		goto N
	}
	bT = 0
O:
	if l3 != 0 {
		goto w
	}
	if l1 == 0 {
		goto w
	}
	if uint32(l2+-1) < 8 {
		p = l1
		goto P
	}
w:
	af = 0
	bU = Fn4244(m, l1, l2, af, l3, 20482388, 1, 8, af, af, b+112)
	a = m.M
	if bU == af {
		c = af
		goto a
	}
	p = bU
P:
	r = *(*int32)(unsafe.Add(a, uint32(p)))
	bV = 20198636
	av = 1
	a3 = -1
	bW = bT + l2
	bX = bW + a3
	if bX != 0 {
		goto Q
	}
	a9 = a3
	ba = 16873088
x:
	cf = 0
	S = bV
	T = av
	y = 0
	o = a9
	d = ba
	z = cf
	A = cf
f:
	bs = 0
	if r == bs {
		B = bs
		goto e
	}
	bt = *(*int32)(unsafe.Add(a, uint32(r+4)))
	aL = *(*int32)(unsafe.Add(a, uint32(bt+48)))
	if aL == 0 {
		B = bs
		goto e
	}
	aM = 1
	ft = *(*int32)(unsafe.Add(a, uint32(aL+132)))
	if ft != 0 {
		B = aM
		goto e
	}
	fu = *(*int32)(unsafe.Add(a, uint32(aL+64)))
	if fu != 0 {
		B = aM
		goto e
	}
	if bt == 20158236 {
		B = aM
		goto e
	}
	fv = *(*int32)(unsafe.Add(a, uint32(aL+72)))
	if fv != 0 {
		B = aM
		goto e
	}
	fw = Fn2627(m, bt, 20158236)
	a = m.M
	B = base.B2i32(fw != 0)
e:
	if B == 0 {
		goto R
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cZ {
		g = r
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = cZ + 1
	g = r
y:
	if d&3 == 0 {
		U = d
		goto g
	}
	fz = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if fz != 0 {
		goto S
	}
	bx = d - d
T:
	if bx == 0 {
		goto U
	}
	s = 0
	by = s
	da = s
	C = s
	D = s
	E = s
	F = s
	G = s
	H = s
V:
	db = d + by
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(db))))
	switch bz + -97 {
	case 0:
		goto W
	case 1:
		goto X
	case 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 18, 20, 21:
		goto s
	case 17:
		goto Y
	case 19:
		goto Z
	case 22:
		goto aa
	case 23:
		an = 1
		ab = C
		ao = D
		ap = E
		bA = F
		bB = G
		bC = H
		goto ab
	default:
	}
	if bz != 43 {
		goto s
	}
	V = C
	W = D
	X = E
	Y = 1
	Z = G
	aa = H
h:
	an = da
	ab = V
	ao = W
	ap = X
	bA = Y
	bB = Z
	bC = aa
ab:
	dc = base.I32_extend8_s(bz)
	dd = Fn12678(m, db+1, dc)
	a = m.M
	fE = int32(*(*uint8)(unsafe.Add(a, uint32(dd))))
	if fE == dc&255 {
		goto ac
	}
	de = 0
ad:
	if de != 0 {
		goto s
	}
	df = by + 1
	if bx == df {
		goto ae
	}
	by = df
	da = an
	C = ab
	D = ao
	E = ap
	F = bA
	G = bB
	H = bC
	goto V
N:
	er = *(*int32)(unsafe.Add(a, uint32(l3+8)))
	bT = er
	goto O
a:
	m.G0 = b + 160
	return c
z:
	L = *(*int32)(unsafe.Add(a, uint32(p+12)))
	if L != 0 {
		goto af
	}
	bg = bb
	aj = 0
ag:
	O = *(*int32)(unsafe.Add(a, uint32(p+16)))
	if O == 0 {
		bl = bg
		aH = 0
		goto A
	}
	cu = 0
	if O == 20198636 {
		bk = cu
		goto B
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(O+4)))
	e1 = int32(*(*uint8)(unsafe.Add(a, uint32(e0+87))))
	if e1&16 == 0 {
		goto ah
	}
	k = Fn3114(m, O, b+148)
	a = m.M
	if k == 0 {
		goto ai
	}
	if k&3 == 0 {
		P = k
		goto i
	}
	e2 = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if e2 != 0 {
		goto aj
	}
	cF = k - k
ak:
	e7 = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if cF == e7 {
		bk = k
		goto B
	}
	e8 = *(*int32)(unsafe.Add(a, _consts[75]))
	Fn4116(m, e8, 16867040)
	a = m.M
ai:
	c = 0
	goto a
Q:
	ag = *(*int32)(unsafe.Add(a, uint32(p+4)))
	if ag != 0 {
		goto al
	}
	a7 = bX
	u = 16873088
am:
	cb = *(*int32)(unsafe.Add(a, uint32(p+8)))
	if cb != 0 {
		goto an
	}
	bb = a7
	K = -1
	goto z
al:
	es = *(*int32)(unsafe.Add(a, uint32(ag+4)))
	et = int32(*(*uint8)(unsafe.Add(a, uint32(es+87))))
	if et&16 != 0 {
		goto ao
	}
	eu = m.G0
	t = eu - 16
	m.G0 = t
	ev = *(*int32)(unsafe.Add(a, _consts[73]))
	if ag != 20198636 {
		goto ap
	}
	bY = 16920033
aq:
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = bY
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = 16859831
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = 17048612
	*(*int32)(unsafe.Add(a, uint32(t))) = 16889973
	ey = Fn4103(m, ev, 16847981, t)
	a = m.M
	m.G0 = t + 16
	c = 0
	goto a
ao:
	h = Fn3114(m, ag, b+148)
	a = m.M
	if h == 0 {
		goto ar
	}
	if h&3 == 0 {
		J = h
		goto j
	}
	ez = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if ez != 0 {
		goto as
	}
	b9 = h - h
at:
	eE = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if b9 == eE {
		goto au
	}
	eF = *(*int32)(unsafe.Add(a, _consts[75]))
	Fn4116(m, eF, 16867040)
	a = m.M
ar:
	c = 0
	goto a
ap:
	ew = *(*int32)(unsafe.Add(a, uint32(ag+4)))
	ex = *(*int32)(unsafe.Add(a, uint32(ew+12)))
	bY = ex
	goto aq
au:
	ca = bW + -2
	if ca == 0 {
		a9 = a3
		ba = h
		goto x
	}
	a7 = ca
	u = h
	goto am
k:
	b9 = ah - h
	goto at
j:
	b0 = J + -5
	b1 = J + -4
av:
	b2 = 4
	b3 = b0 + b2
	a5 = b1 + b2
	b4 = *(*int32)(unsafe.Add(a, uint32(a5)))
	b5 = -2139062144
	if (16843008-b4|b4)&b5 == b5 {
		b0 = b3
		b1 = a5
		goto av
	}
	b6 = b3
	a6 = a5
aw:
	b7 = 1
	b8 = b6 + b7
	eD = int32(*(*uint8)(unsafe.Add(a, uint32(a6))))
	if eD != 0 {
		b6 = b8
		a6 = a6 + b7
		goto aw
	}
	ah = b8
	goto k
as:
	aw = h + 1
	if aw&3 == 0 {
		J = aw
		goto j
	}
	eA = int32(*(*uint8)(unsafe.Add(a, uint32(aw))))
	if eA == 0 {
		ah = aw
		goto k
	}
	ax = h + 2
	if ax&3 == 0 {
		J = ax
		goto j
	}
	eB = int32(*(*uint8)(unsafe.Add(a, uint32(ax))))
	if eB == 0 {
		ah = ax
		goto k
	}
	bZ = 3
	ay = h + bZ
	if ay&bZ == 0 {
		J = ay
		goto j
	}
	eC = int32(*(*uint8)(unsafe.Add(a, uint32(ay))))
	if eC == 0 {
		ah = ay
		goto k
	}
	a4 = h + 4
	if a4&3 != 0 {
		ah = a4
		goto k
	}
	J = a4
	goto j
an:
	eG = m.G0
	az = eG - 16
	m.G0 = az
	eH = Fn1653(m, cb, az+12)
	a = m.M
	eI = *(*int32)(unsafe.Add(a, uint32(az)+12))
	if eI == 0 {
		aA = eH
		goto ax
	}
	eJ = *(*int32)(unsafe.Add(a, _consts[72]))
	Fn4116(m, eJ, 16791302)
	a = m.M
	aA = -1
ax:
	m.G0 = az + 16
	if aA != -1 {
		goto ay
	}
	a8 = 0
	eK = *(*int32)(unsafe.Add(a, _consts[70]))
	cc = *(*int32)(unsafe.Add(a, uint32(eK+88)))
	if cc == a8 {
		cd = a8
		goto az
	}
	eL = *(*int32)(unsafe.Add(a, uint32(cc+4)))
	cd = eL
az:
	if cd != 0 {
		c = a8
		goto a
	}
ay:
	ce = a7 + -1
	if ce != 0 {
		bb = ce
		K = aA
		goto z
	}
	a9 = aA
	ba = u
	goto x
af:
	cg = 0
	if L == 20198636 {
		bf = cg
		goto C
	}
	eM = *(*int32)(unsafe.Add(a, uint32(L+4)))
	eN = int32(*(*uint8)(unsafe.Add(a, uint32(eM+87))))
	if eN&16 == 0 {
		goto aA
	}
	j = Fn3114(m, L, b+148)
	a = m.M
	if j == 0 {
		goto aB
	}
	if j&3 == 0 {
		N = j
		goto l
	}
	eO = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if eO != 0 {
		goto aC
	}
	cr = j - j
aD:
	eT = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if cr == eT {
		bf = j
		goto C
	}
	eU = *(*int32)(unsafe.Add(a, _consts[75]))
	Fn4116(m, eU, 16867040)
	a = m.M
aB:
	c = 0
	goto a
C:
	ct = bb + -1
	if ct != 0 {
		bg = ct
		aj = bf
		goto ag
	}
	S = 20198636
	T = av
	y = bf
	o = K
	d = u
	z = 0
	A = cg
	goto f
aA:
	eV = m.G0
	v = eV - 16
	m.G0 = v
	eW = *(*int32)(unsafe.Add(a, _consts[73]))
	if L != 20198636 {
		goto aE
	}
	cs = 16920033
aF:
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = cs
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = 16919277
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = 17048049
	*(*int32)(unsafe.Add(a, uint32(v))) = 16889973
	eZ = Fn4103(m, eW, 16847981, v)
	a = m.M
	m.G0 = v + 16
	c = 0
	goto a
m:
	cr = ai - j
	goto aD
l:
	ci = N + -5
	cj = N + -4
aG:
	ck = 4
	cl = ci + ck
	bd = cj + ck
	cm = *(*int32)(unsafe.Add(a, uint32(bd)))
	cn = -2139062144
	if (16843008-cm|cm)&cn == cn {
		ci = cl
		cj = bd
		goto aG
	}
	co = cl
	be = bd
aH:
	cp = 1
	cq = co + cp
	eS = int32(*(*uint8)(unsafe.Add(a, uint32(be))))
	if eS != 0 {
		co = cq
		be = be + cp
		goto aH
	}
	ai = cq
	goto m
aC:
	aB = j + 1
	if aB&3 == 0 {
		N = aB
		goto l
	}
	eP = int32(*(*uint8)(unsafe.Add(a, uint32(aB))))
	if eP == 0 {
		ai = aB
		goto m
	}
	aC = j + 2
	if aC&3 == 0 {
		N = aC
		goto l
	}
	eQ = int32(*(*uint8)(unsafe.Add(a, uint32(aC))))
	if eQ == 0 {
		ai = aC
		goto m
	}
	ch = 3
	aD = j + ch
	if aD&ch == 0 {
		N = aD
		goto l
	}
	eR = int32(*(*uint8)(unsafe.Add(a, uint32(aD))))
	if eR == 0 {
		ai = aD
		goto m
	}
	bc = j + 4
	if bc&3 != 0 {
		ai = bc
		goto m
	}
	N = bc
	goto l
aE:
	eX = *(*int32)(unsafe.Add(a, uint32(L+4)))
	eY = *(*int32)(unsafe.Add(a, uint32(eX+12)))
	cs = eY
	goto aF
A:
	Q = *(*int32)(unsafe.Add(a, uint32(p+20)))
	if Q != 0 {
		goto aI
	}
	cV = bl
	bq = 0
aJ:
	cW = *(*int32)(unsafe.Add(a, uint32(p+24)))
	if cW != 0 {
		goto aK
	}
	cY = 1
aL:
	fs = *(*int32)(unsafe.Add(a, uint32(p+28)))
	S = fs
	T = cY
	y = aj
	o = K
	d = u
	z = aH
	A = bq
	goto f
B:
	cH = bg + -1
	if cH != 0 {
		bl = cH
		aH = bk
		goto A
	}
	S = 20198636
	T = av
	y = aj
	o = K
	d = u
	z = bk
	A = cu
	goto f
ah:
	e9 = m.G0
	w = e9 - 16
	m.G0 = w
	fa = *(*int32)(unsafe.Add(a, _consts[73]))
	if O != 20198636 {
		goto aM
	}
	cG = 16920033
aN:
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = cG
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = 16919277
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = 17042723
	*(*int32)(unsafe.Add(a, uint32(w))) = 16889973
	fd = Fn4103(m, fa, 16847981, w)
	a = m.M
	m.G0 = w + 16
	c = 0
	goto a
n:
	cF = ak - k
	goto ak
i:
	cw = P + -5
	cx = P + -4
aO:
	cy = 4
	cz = cw + cy
	bi = cx + cy
	cA = *(*int32)(unsafe.Add(a, uint32(bi)))
	cB = -2139062144
	if (16843008-cA|cA)&cB == cB {
		cw = cz
		cx = bi
		goto aO
	}
	cC = cz
	bj = bi
aP:
	cD = 1
	cE = cC + cD
	e6 = int32(*(*uint8)(unsafe.Add(a, uint32(bj))))
	if e6 != 0 {
		cC = cE
		bj = bj + cD
		goto aP
	}
	ak = cE
	goto n
aj:
	aE = k + 1
	if aE&3 == 0 {
		P = aE
		goto i
	}
	e3 = int32(*(*uint8)(unsafe.Add(a, uint32(aE))))
	if e3 == 0 {
		ak = aE
		goto n
	}
	aF = k + 2
	if aF&3 == 0 {
		P = aF
		goto i
	}
	e4 = int32(*(*uint8)(unsafe.Add(a, uint32(aF))))
	if e4 == 0 {
		ak = aF
		goto n
	}
	cv = 3
	aG = k + cv
	if aG&cv == 0 {
		P = aG
		goto i
	}
	e5 = int32(*(*uint8)(unsafe.Add(a, uint32(aG))))
	if e5 == 0 {
		ak = aG
		goto n
	}
	bh = k + 4
	if bh&3 != 0 {
		ak = bh
		goto n
	}
	P = bh
	goto i
aM:
	fb = *(*int32)(unsafe.Add(a, uint32(O+4)))
	fc = *(*int32)(unsafe.Add(a, uint32(fb+12)))
	cG = fc
	goto aN
aI:
	if Q != 20198636 {
		goto aQ
	}
	bp = 0
aR:
	cU = bl + -1
	if cU != 0 {
		cV = cU
		bq = bp
		goto aJ
	}
	S = 20198636
	T = av
	y = aj
	o = K
	d = u
	z = aH
	A = bp
	goto f
aQ:
	fe = *(*int32)(unsafe.Add(a, uint32(Q+4)))
	ff = int32(*(*uint8)(unsafe.Add(a, uint32(fe+87))))
	if ff&16 == 0 {
		goto aS
	}
	l = Fn3114(m, Q, b+148)
	a = m.M
	if l == 0 {
		goto aT
	}
	if l&3 == 0 {
		R = l
		goto o
	}
	fg = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if fg != 0 {
		goto aU
	}
	cS = l - l
aV:
	fl = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if cS == fl {
		bp = l
		goto aR
	}
	fm = *(*int32)(unsafe.Add(a, _consts[75]))
	Fn4116(m, fm, 16867040)
	a = m.M
aT:
	c = 0
	goto a
aS:
	fn = m.G0
	x = fn - 16
	m.G0 = x
	fo = *(*int32)(unsafe.Add(a, _consts[73]))
	if Q != 20198636 {
		goto aW
	}
	cT = 16920033
aX:
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = cT
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = 16919277
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = 17048250
	*(*int32)(unsafe.Add(a, uint32(x))) = 16889973
	fr = Fn4103(m, fo, 16847981, x)
	a = m.M
	m.G0 = x + 16
	c = 0
	goto a
p:
	cS = al - l
	goto aV
o:
	cJ = R + -5
	cK = R + -4
aY:
	cL = 4
	cM = cJ + cL
	bn = cK + cL
	cN = *(*int32)(unsafe.Add(a, uint32(bn)))
	cO = -2139062144
	if (16843008-cN|cN)&cO == cO {
		cJ = cM
		cK = bn
		goto aY
	}
	cP = cM
	bo = bn
aZ:
	cQ = 1
	cR = cP + cQ
	fk = int32(*(*uint8)(unsafe.Add(a, uint32(bo))))
	if fk != 0 {
		cP = cR
		bo = bo + cQ
		goto aZ
	}
	al = cR
	goto p
aU:
	aI = l + 1
	if aI&3 == 0 {
		R = aI
		goto o
	}
	fh = int32(*(*uint8)(unsafe.Add(a, uint32(aI))))
	if fh == 0 {
		al = aI
		goto p
	}
	aJ = l + 2
	if aJ&3 == 0 {
		R = aJ
		goto o
	}
	fi = int32(*(*uint8)(unsafe.Add(a, uint32(aJ))))
	if fi == 0 {
		al = aJ
		goto p
	}
	cI = 3
	aK = l + cI
	if aK&cI == 0 {
		R = aK
		goto o
	}
	fj = int32(*(*uint8)(unsafe.Add(a, uint32(aK))))
	if fj == 0 {
		al = aK
		goto p
	}
	bm = l + 4
	if bm&3 != 0 {
		al = bm
		goto p
	}
	R = bm
	goto o
aW:
	fp = *(*int32)(unsafe.Add(a, uint32(Q+4)))
	fq = *(*int32)(unsafe.Add(a, uint32(fp+12)))
	cT = fq
	goto aX
aK:
	cX = 0
	br = Fn2163(m, cW)
	a = m.M
	if br < cX {
		c = cX
		goto a
	}
	if cV == 1 {
		S = bV
		T = br
		y = aj
		o = K
		d = u
		z = aH
		A = bq
		goto f
	}
	cY = br
	goto aL
q:
	Fn2144(m, au)
	a = m.M
	c = at
	goto a
b:
	gg = 0
	gh = *(*int32)(unsafe.Add(a, _consts[70]))
	eb = gh + 88
	a0 = *(*int32)(unsafe.Add(a, uint32(eb)))
	*(*int32)(unsafe.Add(a, uint32(eb))) = gg
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = i
	ec = 0
	a1 = Fn873(m, 20286208, b+156, -2147483647, ec)
	a = m.M
	if a0 == ec {
		goto d
	}
	bQ = *(*int32)(unsafe.Add(a, _consts[70]))
	ed = bQ + 88
	I = *(*int32)(unsafe.Add(a, uint32(ed)))
	if I != 0 {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(ed))) = a0
D:
	if a1 == 0 {
		goto t
	}
	ej = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < ej {
		goto t
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = ek
	if ek != 0 {
		goto t
	}
	Fn2144(m, a1)
	a = m.M
t:
	el = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < el {
		goto E
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = em
	if em != 0 {
		goto E
	}
	Fn2144(m, i)
	a = m.M
E:
	bS = 0
	if f == bS {
		c = bS
		goto a
	}
	en = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < en {
		c = bS
		goto a
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = eo
	ep = 0
	if eo != 0 {
		c = ep
		goto a
	}
	at = ep
	au = f
	goto q
F:
	if bG == 0 {
		dY = 28
		goto a1
	}
	dW = aV | aW | aU
	if base.B2i32(dW == 0)&bH == 1 {
		goto a2
	}
	if dW != 0 {
		goto a3
	}
	dX = 32
a4:
	dY = dX
a1:
	f7 = *(*int32)(unsafe.Add(a, uint32(bK+dY)))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dV
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	dZ = b + 64
	f8 = m.G0
	d0 = 16
	bO = f8 - d0
	m.G0 = bO
	*(*int32)(unsafe.Add(a, uint32(bO)+12)) = dZ
	f9 = *(*int32)(unsafe.Add(a, _consts[70]))
	q = Fn868(m, f9, f7, 16898118, dZ)
	a = m.M
	m.G0 = bO + d0
	if q == 0 {
		i = e
		goto b
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < d1 {
		goto G
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = d2
	if d2 != 0 {
		goto G
	}
	Fn2144(m, e)
	a = m.M
G:
	if ad == 0 {
		goto a5
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(f)))
	if d3 <= 1073741823 {
		goto a6
	}
	c = q
	goto a
c:
	dR = *(*int32)(unsafe.Add(a, uint32(n)))
	if dR <= 1073741823 {
		goto a7
	}
	c = 0
	goto a
a8:
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	f5 = *(*int32)(unsafe.Add(a, _consts[73]))
	f6 = Fn4103(m, f5, 16983723, b)
	a = m.M
	n = aN
	goto c
R:
	aN = Fn6806(m, r)
	a = m.M
	if aN == 0 {
		c = 0
		goto a
	}
	fx = *(*int32)(unsafe.Add(a, uint32(aN+4)))
	fy = int32(*(*uint8)(unsafe.Add(a, uint32(fx+87))))
	if fy&24 == 0 {
		goto a8
	}
	g = aN
	goto y
u:
	if aV+aW+bI+aU < 2 {
		goto a9
	}
	fO = *(*int32)(unsafe.Add(a, _consts[75]))
	Fn4116(m, fO, 16933849)
	a = m.M
	n = g
	goto c
U:
	ac = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+148)) = uint8(ac)
	dj = 1
	bG = dj
	ad = ac
	aU = ac
	bH = dj
	bI = ac
	aV = ac
	aW = ac
	goto u
r:
	bx = am - d
	goto T
g:
	c1 = U + -5
	c2 = U + -4
ba:
	c3 = 4
	c4 = c1 + c3
	bv = c2 + c3
	c5 = *(*int32)(unsafe.Add(a, uint32(bv)))
	c6 = -2139062144
	if (16843008-c5|c5)&c6 == c6 {
		c1 = c4
		c2 = bv
		goto ba
	}
	c7 = c4
	bw = bv
bb:
	c8 = 1
	c9 = c7 + c8
	fD = int32(*(*uint8)(unsafe.Add(a, uint32(bw))))
	if fD != 0 {
		c7 = c9
		bw = bw + c8
		goto bb
	}
	am = c9
	goto r
S:
	aO = d + 1
	if aO&3 == 0 {
		U = aO
		goto g
	}
	fA = int32(*(*uint8)(unsafe.Add(a, uint32(aO))))
	if fA == 0 {
		am = aO
		goto r
	}
	aP = d + 2
	if aP&3 == 0 {
		U = aP
		goto g
	}
	fB = int32(*(*uint8)(unsafe.Add(a, uint32(aP))))
	if fB == 0 {
		am = aP
		goto r
	}
	c0 = 3
	aQ = d + c0
	if aQ&c0 == 0 {
		U = aQ
		goto g
	}
	fC = int32(*(*uint8)(unsafe.Add(a, uint32(aQ))))
	if fC == 0 {
		am = aQ
		goto r
	}
	bu = d + 4
	if bu&3 != 0 {
		am = bu
		goto r
	}
	U = bu
	goto g
ae:
	if an != 0 {
		goto bc
	}
	aR = b + 148
bd:
	if ab == 0 {
		aS = aR
		goto be
	}
	fI = 114
	*(*uint8)(unsafe.Add(a, uint32(aR))) = uint8(fI)
	aS = aR + 1
be:
	bD = 0
	bE = base.B2i32(bC != bD)
	if ao == bD {
		aT = aS
		goto bf
	}
	fJ = 119
	*(*uint8)(unsafe.Add(a, uint32(aS))) = uint8(fJ)
	aT = aS + 1
bf:
	dg = base.B2i32(bB != bD) & bE
	dh = 0
	di = base.B2i32(ab == dh)
	if ap == dh {
		bF = aT
		goto bg
	}
	fK = 97
	*(*uint8)(unsafe.Add(a, uint32(aT))) = uint8(fK)
	bF = aT + 1
bg:
	if bA == 0 {
		goto bh
	}
	fL = 43
	*(*uint16)(unsafe.Add(a, uint32(bF))) = uint16(fL)
	if dg != 0 {
		goto H
	}
	bG = 0
	ad = bE
	aU = an
	bH = di
	bI = ab
	aV = ao
	aW = ap
	goto u
s:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = d
	fF = *(*int32)(unsafe.Add(a, _consts[75]))
	fG = Fn4103(m, fF, 17047437, b+96)
	a = m.M
	n = g
	goto c
X:
	V = C
	W = D
	X = E
	Y = F
	Z = G
	aa = 1
	goto h
Z:
	V = C
	W = D
	X = E
	Y = F
	Z = 1
	aa = H
	goto h
W:
	V = C
	W = D
	X = 1
	Y = F
	Z = G
	aa = H
	goto h
aa:
	V = C
	W = 1
	X = E
	Y = F
	Z = G
	aa = H
	goto h
Y:
	V = 1
	W = D
	X = E
	Y = F
	Z = G
	aa = H
	goto h
ac:
	de = dd
	goto ad
bc:
	fH = 120
	*(*uint8)(unsafe.Add(a, uint32(b)+148)) = uint8(fH)
	aR = b + 149
	goto bd
H:
	fN = *(*int32)(unsafe.Add(a, _consts[75]))
	Fn4116(m, fN, 16934949)
	a = m.M
	n = g
	goto c
bh:
	fM = 0
	*(*uint8)(unsafe.Add(a, uint32(bF))) = uint8(fM)
	if dg != 0 {
		goto H
	}
	bG = 1
	ad = bE
	aU = an
	bH = di
	bI = ab
	aV = ao
	aW = ap
	goto u
a9:
	dk = ad ^ 1
	if base.B2i32(y == 0)|dk == 0 {
		fP = *(*int32)(unsafe.Add(a, _consts[75]))
		Fn4116(m, fP, 16792006)
		a = m.M
		n = g
		goto c
	}
	if base.B2i32(z == 0)|dk == 0 {
		fQ = *(*int32)(unsafe.Add(a, _consts[75]))
		Fn4116(m, fQ, 16791730)
		a = m.M
		n = g
		goto c
	}
	dl = ad ^ 1
	if base.B2i32(A == 0)|dl == 0 {
		fR = *(*int32)(unsafe.Add(a, _consts[75]))
		Fn4116(m, fR, 16792209)
		a = m.M
		n = g
		goto c
	}
	if base.B2i32(o != 1)|dl != 0 {
		goto bi
	}
	dm = *(*int32)(unsafe.Add(a, _consts[82]))
	aq = Fn3052(m, 16950619)
	a = m.M
	if aq != 0 {
		goto bj
	}
	dt = -1
bk:
	if dt < 0 {
		n = g
		goto c
	}
bi:
	bK = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	fT = *(*int32)(unsafe.Add(a, uint32(bK+48)))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = S
	if T != 0 {
		goto bl
	}
	du = 20150632
bm:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = du
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = b + 148
	dv = b + 80
	fU = m.G0
	dw = 16
	bL = fU - dw
	m.G0 = bL
	*(*int32)(unsafe.Add(a, uint32(bL)+12)) = dv
	fV = *(*int32)(unsafe.Add(a, _consts[70]))
	e = Fn868(m, fV, fT, 16984682, dv)
	a = m.M
	m.G0 = bL + dw
	if e == 0 {
		n = g
		goto c
	}
	dx = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dx {
		goto I
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dy
	if dy != 0 {
		goto I
	}
	Fn2144(m, g)
	a = m.M
I:
	dz = Fn12685(m, d)
	a = m.M
	if -1 < dz {
		goto bn
	}
	fW = 0
	fX = *(*int32)(unsafe.Add(a, _consts[72]))
	Fn4116(m, fX, 16900328)
	a = m.M
	f = fW
bo:
	if f == 0 {
		i = e
		goto b
	}
	if -1 < o {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = e
	dB = 0
	ar = Fn873(m, 20283116, b+156, -2147483647, dB)
	a = m.M
	if ar == dB {
		i = e
		goto b
	}
	dC = Fn2163(m, ar)
	a = m.M
	dD = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < dD {
		goto J
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = dE
	if dE != 0 {
		goto J
	}
	Fn2144(m, ar)
	a = m.M
J:
	if dC < 0 {
		i = e
		goto b
	}
	if dC != 0 {
		goto bq
	}
	dF = 20150632
br:
	dG = dF
bs:
	as = Fn2167(m, e, 20282444)
	a = m.M
	if as == 0 {
		i = e
		goto b
	}
	fZ = m.G0
	aZ = fZ - 16
	m.G0 = aZ
	bM = Fn1653(m, as, aZ+12)
	a = m.M
	f0 = *(*int32)(unsafe.Add(a, uint32(aZ)+12))
	if f0 == 0 {
		goto bt
	}
	f1 = *(*int32)(unsafe.Add(a, _consts[72]))
	Fn4116(m, f1, 16900847)
	a = m.M
bt:
	m.G0 = aZ + 16
	dH = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < dH {
		goto K
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = dI
	if dI != 0 {
		goto K
	}
	Fn2144(m, as)
	a = m.M
K:
	if bM != -1 {
		goto bu
	}
	dJ = 0
	f2 = *(*int32)(unsafe.Add(a, _consts[70]))
	dK = *(*int32)(unsafe.Add(a, uint32(f2+88)))
	if dK == dJ {
		dL = dJ
		goto bv
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(dK+4)))
	dL = f3
bv:
	if dL != 0 {
		i = e
		goto b
	}
bu:
	dM = 131072
	if dM < bM {
		goto bw
	}
	bN = dM
bx:
	dN = 8388608
	if bN < dN {
		goto by
	}
	dO = dN
bz:
	dU = dG
	dV = dO
	goto F
bj:
	bJ = 0
	fS = *(*int32)(unsafe.Add(a, _consts[82]))
	if dm != 0 {
		goto bA
	}
	dn = fS
bB:
	do = 0
	aX = Fn3416(m, aq, dn, 1, do, do)
	a = m.M
	if aX != 0 {
		goto bC
	}
	aY = -1
v:
	dr = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < dr {
		goto L
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = ds
	if ds != 0 {
		goto L
	}
	Fn2144(m, aq)
	a = m.M
L:
	dt = aY
	goto bk
bC:
	dp = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < dp {
		aY = bJ
		goto v
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = dq
	if dq != 0 {
		aY = bJ
		goto v
	}
	Fn2144(m, aX)
	a = m.M
	aY = bJ
	goto v
bA:
	dn = dm
	goto bB
bl:
	du = 20150616
	goto bm
bn:
	dA = 0
	fY = Fn3050(m, d, dz, 1, dA, dA)
	a = m.M
	f = fY
	goto bo
bD:
	if o != 0 {
		dU = 20150632
		dV = o
		goto F
	}
	if ad != 0 {
		goto bE
	}
	f4 = *(*int32)(unsafe.Add(a, _consts[75]))
	Fn4116(m, f4, 16984985)
	a = m.M
	i = e
	goto b
bp:
	if o != 1 {
		goto bD
	}
	dG = 20150616
	goto bs
bq:
	dF = 20150616
	goto br
bw:
	bN = bM
	goto bx
by:
	dO = bN
	goto bz
bE:
	dP = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dP {
		c = e
		goto a
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = dQ
	if dQ == 0 {
		at = e
		au = f
		goto q
	}
	c = e
	goto a
a7:
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = dS
	dT = 0
	if dS != 0 {
		c = dT
		goto a
	}
	at = dT
	au = n
	goto q
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	ge = *(*int32)(unsafe.Add(a, _consts[75]))
	gf = Fn4103(m, ge, 17047418, b+16)
	a = m.M
	i = e
	goto b
a3:
	dX = 36
	goto a4
a5:
	ga = *(*int32)(unsafe.Add(a, uint32(bK+60)))
	*(*int32)(unsafe.Add(a, uint32(b+48))) = dU
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q
	d5 = b + 32
	gb = m.G0
	d6 = 16
	bP = gb - d6
	m.G0 = bP
	*(*int32)(unsafe.Add(a, uint32(bP)+12)) = d5
	gc = *(*int32)(unsafe.Add(a, _consts[70]))
	ae = Fn868(m, gc, ga, 16984592, d5)
	a = m.M
	m.G0 = bP + d6
	if ae != 0 {
		goto bF
	}
	i = q
	goto b
a6:
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = d4
	if d4 == 0 {
		at = q
		au = f
		goto q
	}
	c = q
	goto a
bF:
	d7 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < d7 {
		goto M
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = d8
	if d8 != 0 {
		goto M
	}
	Fn2144(m, q)
	a = m.M
M:
	gd = Fn2171(m, ae, 20294540, f)
	a = m.M
	if gd < 0 {
		i = ae
		goto b
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < d9 {
		c = ae
		goto a
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ea
	if ea == 0 {
		at = ae
		au = f
		goto q
	}
	c = ae
	goto a
d:
	goto D
a0:
	gi = *(*int32)(unsafe.Add(a, uint32(I+4)))
	if gi == 0 {
		goto bG
	}
	bR = bQ + 88
	ee = 0
	*(*int32)(unsafe.Add(a, uint32(bR))) = ee
	Fn1104(m, I, a0)
	a = m.M
	a2 = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = I
	if a2 == ee {
		goto d
	}
	ef = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < ef {
		goto d
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = eg
	if eg != 0 {
		goto d
	}
	Fn2144(m, a2)
	a = m.M
	goto D
bG:
	*(*int32)(unsafe.Add(a, uint32(bQ+88))) = a0
	eh = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < eh {
		goto d
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = ei
	if ei != 0 {
		goto d
	}
	Fn2144(m, I)
	a = m.M
	goto d
}
func Fn7493(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var au, da, b, db, dc, dd, de, df, dg, dh, di, aS, dj, l, dk, dl int32
	var aT, B, aU, aV, aW, aX, aY, aZ, a0, dm, dn, do, C, a1, dp, a2 int32
	var av, a3, a4, dq, dr, a5, a6, a7, ds, dt, du, dv, dw, dx, a8, dy int32
	var k, dz, S, T, a9, ba, U, dA, V, n, aw, bb, dB, bc, ax, bd int32
	var be, f, dC, dD, dE, D, dF, dG, bf, bg, o, bh, dH, bi, ay, dI int32
	var bj, bk, bl, bm, bn, bo, dJ, bp, dK, bq, W, dL, X, br, dM, dN int32
	var dO, dP, dQ, dR, bs, az, bt, dS, E, F, bu, bv, dT, bw, p, dU int32
	var dV, dW, dX, aA, x, bx, dY, by, Y, aB, bz, dZ, q, bA, d0, d1 int32
	var G, aC, bB, bC, Z, bD, bE, d2, d3, H, aa, bF, d4, d5, d6, r int32
	var d7, d8, d9, ea, eb, ec, ed, ab, bG, bH, g, ee, ac, bI, ef, eg int32
	var eh, ei, bJ, aD, bK, I, bL, bM, bN, ej, bO, d, bP, ek, el, em int32
	var bQ, bR, en, ad, bS, eo, ep, eq, er, es, et, bT, bU, bV, bW, bX int32
	var eu, ev, ew, ex, bY, bZ, b0, b1, b2, ey, b3, b4, b5, b6, ez, s int32
	var b7, eA, eB, J, aE, b8, b9, ae, aF, K, ca, cb, cc, aG, eC, aH int32
	var cd, L, af, ce, cf, cg, eD, eE, N, ag, ch, eF, eG, eH, t, eI int32
	var eJ, eK, eL, eM, eN, eO, ah, ci, cj, h, eP, ai, ck, eQ, eR, eS int32
	var eT, cl, aI, cm, O, eU, cn, co, eV, eW, cp, e, cq, eX, eY, eZ int32
	var cr, cs, e0, aj, ct, e1, e2, e3, e4, e5, e6, cu, cv, cw, cx, cy int32
	var e7, e8, e9, fa, cz, cA, fb, cB, cC, ak, cD, fc, y, z, aJ, P int32
	var aK, aL, cE, cF, cG, fd, fe, Q, al, cH, ff, fg, fh, u, fi, fj int32
	var fk, fl, fm, fn, fo, am, cI, cJ, i, fp, an, cK, fq, fr, fs, ft int32
	var cL, aM, cM, R, fu, cN, cO, fv, fw, aN, ao, cP, cQ, fx, ap, cR int32
	var cS, cT, cU, fy, cV, v, fz, fA, fB, j, aq, cW, cX, fC, fD, cY int32
	var ar, fE, A, as, aO, cZ, w, fF, aP, c0, at, c1, c2, c3, c4, c5 int32
	var c6, c7, c8, c int32
	var aQ, fG, c9, aR, fH, fI, fJ, fK, fL, fM, fN, fO, fP, fQ, fR int64
	var fS float64
	_, _, _, _, _, _, _, _ = ec, ei, ex, eN, eT, fa, fn, ft
	au = 0
	aQ = 0
	da = m.G0
	b = da - 176
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aQ
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = au
	db = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if au < db {
		goto S
	}
	dc = *(*int32)(unsafe.Add(a, _consts[75]))
	Fn4116(m, dc, 16801249)
	a = m.M
	c = au
b:
	m.G0 = b + 176
	return c
S:
	dd = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if dd != 0 {
		de = 0
		df = *(*int32)(unsafe.Add(a, _consts[75]))
		Fn4116(m, df, 16954031)
		a = m.M
		c = de
		goto b
	}
	dg = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	dh = *(*int32)(unsafe.Add(a, uint32(l0+108)))
	di = *(*int32)(unsafe.Add(a, uint32(dh+60)))
	if dg != di {
		goto T
	}
	aS = *(*int32)(unsafe.Add(a, uint32(l0+96)))
	if aS == 0 {
		goto U
	}
	dj = *(*int32)(unsafe.Add(a, uint32(aS+8)))
	a0 = int32(uint32(dj) >> 31)
V:
	if !(a0 < 1) {
		dm = 0
		dn = *(*int32)(unsafe.Add(a, _consts[75]))
		Fn4116(m, dn, 17015398)
		a = m.M
		c = dm
		goto b
	}
W:
	ds = int32(*(*uint8)(unsafe.Add(a, uint32(l0+53))))
	if ds != 0 {
		goto X
	}
	dt = *(*int32)(unsafe.Add(a, uint32(l0+108)))
	du = *(*int32)(unsafe.Add(a, uint32(dt+4)))
	Fn4116(m, du, 16928048)
	a = m.M
	j = 0
c:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if aq == 0 {
		goto l
	}
	cW = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < cW {
		goto l
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = cX
	if cX != 0 {
		goto l
	}
	Fn2144(m, aq)
	a = m.M
l:
	if j != 0 {
		goto Y
	}
	c = 0
	goto b
T:
	do = m.G0
	C = do - 16
	m.G0 = C
	a1 = Fn2158(m, l0, 20286236, C+12)
	a = m.M
	if a1 < 1 {
		a5 = a1
		goto s
	}
	dp = *(*int32)(unsafe.Add(a, uint32(C)+12))
	a2 = Fn2163(m, dp)
	a = m.M
	av = *(*int32)(unsafe.Add(a, uint32(C)+12))
	a3 = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < a3 {
		goto t
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = a4
	if a4 != 0 {
		goto t
	}
	Fn2144(m, av)
	a = m.M
t:
	if a2 < 1 {
		a5 = a2
		goto s
	}
	dq = 0
	dr = *(*int32)(unsafe.Add(a, _consts[75]))
	Fn4116(m, dr, 17015398)
	a = m.M
	a7 = dq
Z:
	m.G0 = C + 16
	if a7 != 0 {
		goto W
	}
	c = 0
	goto b
U:
	l = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if l == 0 {
		dk = 0
		dl = *(*int32)(unsafe.Add(a, _consts[75]))
		Fn4116(m, dl, 16954031)
		a = m.M
		c = dk
		goto b
	}
	aT = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aT {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = aT + 1
aa:
	B = Fn2167(m, l, 20286236)
	a = m.M
	aU = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aU {
		goto u
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aV
	if aV != 0 {
		goto u
	}
	Fn2144(m, l)
	a = m.M
u:
	if B == 0 {
		c = 0
		goto b
	}
	aW = Fn2163(m, B)
	a = m.M
	aX = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aX {
		goto v
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aY
	if aY != 0 {
		goto v
	}
	Fn2144(m, B)
	a = m.M
v:
	aZ = 0
	if aW < aZ {
		c = aZ
		goto b
	}
	a0 = aW
	goto V
s:
	if a5 != 0 {
		goto ab
	}
	a6 = 20198636
ac:
	a7 = a6
	goto Z
ab:
	a6 = 0
	goto ac
X:
	dv = int32(*(*uint8)(unsafe.Add(a, uint32(l0+55))))
	if dv == 0 {
		dw = 0
		dx = *(*int32)(unsafe.Add(a, _consts[83]))
		Fn4116(m, dx, 16893267)
		a = m.M
		j = dw
		goto c
	}
	a8 = 0
	dy = Fn7466(m, l0)
	a = m.M
	if dy < a8 {
		c = a8
		goto b
	}
	k = 0
	dz = m.G0
	S = dz - 16
	m.G0 = S
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = l0
	T = Fn873(m, 20290124, S+12, -2147483647, k)
	a = m.M
	if T != 0 {
		goto ad
	}
	U = -1
m:
	m.G0 = S + 16
	if U < 0 {
		j = k
		goto c
	}
	dA = m.G0
	V = dA - 16
	m.G0 = V
	n = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if n != 0 {
		goto ae
	}
	aw = 0
	bb = *(*int32)(unsafe.Add(a, _consts[75]))
	dB = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if aw < dB {
		goto af
	}
	Fn4116(m, bb, 16801249)
	a = m.M
	f = aw
h:
	m.G0 = V + 16
	if f == 0 {
		j = k
		goto c
	}
	dC = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	if dC == 0 {
		c = f
		goto b
	}
	dD = *(*int32)(unsafe.Add(a, uint32(l0+84)))
	if dD == 0 {
		c = f
		goto b
	}
	dE = m.G0
	D = dE - 16
	m.G0 = D
	if f != 0 {
		goto ag
	}
	Fn4147(m, 16960771, 1591)
	a = m.M
	aR = -1
w:
	m.G0 = D + 16
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aR
	bm = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bm {
		goto x
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bn
	if bn != 0 {
		goto x
	}
	Fn2144(m, f)
	a = m.M
x:
	bo = 0
	dJ = *(*int32)(unsafe.Add(a, _consts[70]))
	bp = *(*int32)(unsafe.Add(a, uint32(dJ+88)))
	if bp == bo {
		bq = bo
		goto ah
	}
	dK = *(*int32)(unsafe.Add(a, uint32(bp+4)))
	bq = dK
ah:
	if bq != 0 {
		j = k
		goto c
	}
	W = *(*int32)(unsafe.Add(a, uint32(l0+84)))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = b + 152
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = b + 140
	dL = m.G0
	X = dL - 16
	m.G0 = X
	*(*int32)(unsafe.Add(a, uint32(X)+12)) = b + 112
	br = 4
	dM = *(*int32)(unsafe.Add(a, uint32(W+br)))
	dN = int32(*(*uint8)(unsafe.Add(a, uint32(dM+87))))
	if dN&br != 0 {
		goto ai
	}
	dO = 0
	dP = *(*int32)(unsafe.Add(a, _consts[67]))
	Fn4116(m, dP, 16924329)
	a = m.M
	bs = dO
aj:
	m.G0 = X + 16
	if bs == 0 {
		j = k
		goto c
	}
	az = *(*int32)(unsafe.Add(a, uint32(b)+140))
	bt = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < bt {
		E = az
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = bt + 1
	dS = *(*int32)(unsafe.Add(a, uint32(b)+140))
	E = dS
ak:
	fH = *(*int64)(unsafe.Add(a, uint32(b)+144))
	fI = int64(*(*int32)(unsafe.Add(a, uint32(E+8))))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = fH - fI
	F = *(*int32)(unsafe.Add(a, uint32(l0+72)))
	if F != 0 {
		goto al
	}
	bu = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bu {
		goto y
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bv
	if bv != 0 {
		goto y
	}
	Fn2144(m, E)
	a = m.M
y:
	dT = m.G0
	bw = 32
	p = dT - bw
	m.G0 = p
	fJ = *(*int64)(unsafe.Add(a, uint32(b+144)))
	*(*int64)(unsafe.Add(a, uint32(p))) = fJ
	dU = *(*int32)(unsafe.Add(a, uint32(b+152)))
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = dU
	fK = *(*int64)(unsafe.Add(a, uint32(b+156)))
	*(*int64)(unsafe.Add(a, uint32(p)+12)) = fK
	dV = int32(*(*uint8)(unsafe.Add(a, uint32(b+164))))
	*(*uint8)(unsafe.Add(a, uint32(p)+20)) = uint8(dV)
	dW = Fn1661(m, p, 21, 1, 0)
	a = m.M
	m.G0 = p + bw
	c = dW
	goto b
ad:
	a9 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < a9 {
		U = k
		goto m
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = ba
	if ba != 0 {
		U = k
		goto m
	}
	Fn2144(m, T)
	a = m.M
	U = k
	goto m
ae:
	bc = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bc {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = bc + 1
am:
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = n
	ax = Fn873(m, 20300532, V+12, -2147483647, 0)
	a = m.M
	bd = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bd {
		f = ax
		goto h
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = be
	if be != 0 {
		f = ax
		goto h
	}
	Fn2144(m, n)
	a = m.M
	f = ax
	goto h
af:
	Fn4116(m, bb, 16954031)
	a = m.M
	f = aw
	goto h
ag:
	dF = *(*int32)(unsafe.Add(a, uint32(f+4)))
	dG = *(*int32)(unsafe.Add(a, uint32(dF+84)))
	bf = dG & 16777216
	if bf != 0 {
		o = f
		goto z
	}
	bg = Fn507(m, f)
	a = m.M
	if bg != 0 {
		o = bg
		goto z
	}
	aR = -1
	goto w
z:
	bh = *(*int32)(unsafe.Add(a, uint32(o+8)))
	if 15 < uint32(bh) {
		goto an
	}
	dH = *(*int32)(unsafe.Add(a, uint32(o+12)))
	*(*int64)(unsafe.Add(a, uint32(D)+8)) = base.I64_extend_i32_s(dH * (1 - bh&3))
	bj = 0
ao:
	if bf != 0 {
		goto n
	}
	bk = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bk {
		goto n
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bl
	if bl != 0 {
		goto n
	}
	Fn2144(m, o)
	a = m.M
n:
	fG = *(*int64)(unsafe.Add(a, uint32(D)+8))
	if bj != 0 {
		goto ap
	}
	c9 = fG
aq:
	aR = c9
	goto w
an:
	bi = 8
	ay = 1
	dI = Fn1664(m, o, D+bi, bi, ay, ay, ay)
	a = m.M
	bj = int32(uint32(dI) >> 31)
	goto ao
ap:
	c9 = -1
	goto aq
ai:
	dQ = *(*int32)(unsafe.Add(a, uint32(W+8)))
	dR = Fn4230(m, W, W+16, dQ, 16984615, X+12, 0)
	a = m.M
	bs = dR
	goto aj
al:
	dX = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = dX
	aA = 0
	x = Fn873(m, 20290864, b+168, -2147483647, aA)
	a = m.M
	if x == aA {
		j = aA
		goto c
	}
	fS = *(*float64)(unsafe.Add(a, uint32(l0+88)))
	bx = base.I32_trunc_sat_f64_s(base.F64_mul(fS, base.F64_convert_i32_s(F)))
	if bx < 1 {
		goto A
	}
	dY = *(*int32)(unsafe.Add(a, uint32(b)+140))
	by = l0 + 32
	Y = bx
	aB = 1
ar:
	fL = *(*int64)(unsafe.Add(a, uint32(b)+144))
	bz = *(*int32)(unsafe.Add(a, uint32(b)+152))
	dZ = m.G0
	q = dZ - 16
	m.G0 = q
	bA = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	if fL != 0 {
		goto B
	}
	if bz != 0 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = bA
	d0 = Fn873(m, 20298060, q+12, -2147483647, 0)
	a = m.M
	G = d0
as:
	if G != 0 {
		goto at
	}
	Z = -1
o:
	m.G0 = q + 16
	if Z < 0 {
		goto a
	}
	bD = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = dY + 16
	bE = b + 96
	d2 = 0
	d3 = m.G0
	H = d3 - 16
	m.G0 = H
	aa = *(*int32)(unsafe.Add(a, _consts[70]))
	if bD == d2 {
		goto au
	}
	r = Fn2167(m, bD, 20287728)
	a = m.M
	if r != 0 {
		goto av
	}
	g = 0
e:
	m.G0 = H + 16
	ee = m.G0
	ac = ee - 16
	m.G0 = ac
	if g == 0 {
		I = -1
		goto i
	}
	bI = *(*int32)(unsafe.Add(a, uint32(g+4)))
	ef = int32(*(*uint8)(unsafe.Add(a, uint32(bI+87))))
	if ef&16 != 0 {
		I = 0
		goto i
	}
	eg = *(*int32)(unsafe.Add(a, uint32(bI+12)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = eg
	eh = *(*int32)(unsafe.Add(a, _consts[73]))
	ei = Fn4103(m, eh, 17043143, ac)
	a = m.M
	bJ = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bJ {
		I = -1
		goto i
	}
	aD = -1
	bK = bJ + aD
	*(*int32)(unsafe.Add(a, uint32(g))) = bK
	if bK != 0 {
		I = aD
		goto i
	}
	Fn2144(m, g)
	a = m.M
	I = aD
i:
	m.G0 = ac + 16
	if I < 0 {
		goto a
	}
	bL = *(*int32)(unsafe.Add(a, uint32(g+8)))
	bM = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bM {
		goto C
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bN
	if bN != 0 {
		goto C
	}
	Fn2144(m, g)
	a = m.M
C:
	if F < bL {
		goto aw
	}
	ej = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = ej
	bO = 0
	d = Fn873(m, 20290864, b+168, -2147483647, bO)
	a = m.M
	if d == bO {
		goto a
	}
	bP = 4
	ek = *(*int32)(unsafe.Add(a, uint32(d+bP)))
	el = int32(*(*uint8)(unsafe.Add(a, uint32(ek+87))))
	if el&bP != 0 {
		goto ax
	}
	em = *(*int32)(unsafe.Add(a, _consts[73]))
	Fn4116(m, em, 16914277)
	a = m.M
	bQ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bQ {
		goto a
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bR
	if bR != 0 {
		goto a
	}
D:
	Fn2144(m, d)
	a = m.M
a:
	j = x
	goto c
E:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = K
	fN = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = fN + base.I64_extend_i32_u(aF)
	ca = 0
	if K == ca {
		aN = ca
		goto p
	}
	cb = *(*int32)(unsafe.Add(a, uint32(b)+140))
	cc = cb + 16
	aG = cc + aF
	eC = *(*int32)(unsafe.Add(a, uint32(cb+8)))
	aH = cc + eC
	if uint32(aG) < uint32(aH) {
		goto ay
	}
	P = K
	aK = aG
	aL = 0
F:
	if aK != aH {
		aN = P
		goto p
	}
	cE = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 20150616
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 17063712
	cF = 16
	cG = b + cF
	fd = 0
	fe = m.G0
	Q = fe - cF
	m.G0 = Q
	al = *(*int32)(unsafe.Add(a, _consts[70]))
	if cE == fd {
		goto az
	}
	u = Fn2167(m, cE, 20287728)
	a = m.M
	if u != 0 {
		goto aA
	}
	i = 0
f:
	m.G0 = Q + 16
	fp = m.G0
	an = fp - 16
	m.G0 = an
	if i == 0 {
		R = -1
		goto j
	}
	cK = *(*int32)(unsafe.Add(a, uint32(i+4)))
	fq = int32(*(*uint8)(unsafe.Add(a, uint32(cK+87))))
	if fq&16 != 0 {
		R = 0
		goto j
	}
	fr = *(*int32)(unsafe.Add(a, uint32(cK+12)))
	*(*int32)(unsafe.Add(a, uint32(an))) = fr
	fs = *(*int32)(unsafe.Add(a, _consts[73]))
	ft = Fn4103(m, fs, 17043143, an)
	a = m.M
	cL = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cL {
		R = -1
		goto j
	}
	aM = -1
	cM = cL + aM
	*(*int32)(unsafe.Add(a, uint32(i))) = cM
	if cM != 0 {
		R = aM
		goto j
	}
	Fn2144(m, i)
	a = m.M
	R = aM
j:
	m.G0 = an + 16
	if R < 0 {
		goto a
	}
	fu = *(*int32)(unsafe.Add(a, uint32(i+8)))
	cN = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cN {
		goto G
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cO
	if cO != 0 {
		goto G
	}
	Fn2144(m, i)
	a = m.M
G:
	fv = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+164)) = uint8(fv)
	if P <= fu+aL {
		aN = P
		goto p
	}
	fw = *(*int32)(unsafe.Add(a, _consts[83]))
	Fn4116(m, fw, 16879384)
	a = m.M
	goto a
A:
	fM = *(*int64)(unsafe.Add(a, uint32(b)+144))
	b6 = *(*int32)(unsafe.Add(a, uint32(b)+152))
	ez = m.G0
	s = ez - 16
	m.G0 = s
	b7 = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	if fM != 0 {
		goto H
	}
	if b6 != 0 {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = b7
	eA = Fn873(m, 20298060, s+12, -2147483647, 0)
	a = m.M
	J = eA
aB:
	if J != 0 {
		goto aC
	}
	ae = -1
q:
	m.G0 = s + 16
	if ae < 0 {
		goto a
	}
	aF = 0
	K = F
	goto E
B:
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = bz
	*(*int32)(unsafe.Add(a, uint32(q))) = 17063712
	d1 = Fn870(m, bA, 20298988, 17038937, q)
	a = m.M
	G = d1
	goto as
at:
	aC = 0
	bB = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bB {
		Z = aC
		goto o
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bC
	if bC != 0 {
		Z = aC
		goto o
	}
	Fn2144(m, G)
	a = m.M
	Z = aC
	goto o
au:
	bF = *(*int32)(unsafe.Add(a, uint32(aa+88)))
	if bF == 0 {
		goto aD
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(bF+4)))
	if d4 != 0 {
		g = 0
		goto e
	}
aD:
	d5 = 0
	d6 = *(*int32)(unsafe.Add(a, _consts[67]))
	Fn4115(m, aa, d6, 16920368)
	a = m.M
	g = d5
	goto e
av:
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = bE
	d7 = Fn2184(m, r)
	a = m.M
	if d7 != 0 {
		goto aE
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(r+4)))
	d9 = *(*int32)(unsafe.Add(a, uint32(d8+12)))
	*(*int32)(unsafe.Add(a, uint32(H))) = d9
	ea = 0
	eb = *(*int32)(unsafe.Add(a, _consts[73]))
	ec = Fn4108(m, aa, eb, 16927714, H)
	a = m.M
	ab = ea
aF:
	bG = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bG {
		g = ab
		goto e
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bH
	if bH != 0 {
		g = ab
		goto e
	}
	Fn2144(m, r)
	a = m.M
	g = ab
	goto e
aE:
	ed = Fn868(m, aa, r, 17051485, bE)
	a = m.M
	ab = ed
	goto aF
I:
	b5 = Y - b4
	if 0 < b5 {
		Y = b5
		aB = b3
		goto ar
	}
	goto A
aw:
	b3 = aB << 1
	b4 = aB
	goto I
aG:
	b0 = *(*int32)(unsafe.Add(a, uint32(bW+8)))
	b1 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < b1 {
		goto J
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = b2
	if b2 != 0 {
		goto J
	}
	Fn2144(m, d)
	a = m.M
J:
	if b0 != 0 {
		b3 = 1
		b4 = b0
		goto I
	}
	ey = *(*int32)(unsafe.Add(a, uint32(b)+136))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = ey
	aF = Y
	K = F - bL
	goto E
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = b + 136
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = b + 132
	en = m.G0
	ad = en - 16
	m.G0 = ad
	*(*int32)(unsafe.Add(a, uint32(ad)+12)) = b + 80
	bS = 4
	eo = *(*int32)(unsafe.Add(a, uint32(d+bS)))
	ep = int32(*(*uint8)(unsafe.Add(a, uint32(eo+87))))
	if ep&bS != 0 {
		goto aH
	}
	eq = 0
	er = *(*int32)(unsafe.Add(a, _consts[67]))
	Fn4116(m, er, 16924329)
	a = m.M
	bT = eq
aI:
	m.G0 = ad + 16
	if bT != 0 {
		goto aJ
	}
	bU = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bU {
		goto a
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bV
	if bV == 0 {
		goto D
	}
	goto a
aJ:
	bW = *(*int32)(unsafe.Add(a, uint32(b)+132))
	bX = *(*int32)(unsafe.Add(a, uint32(bW+4)))
	eu = int32(*(*uint8)(unsafe.Add(a, uint32(bX+87))))
	if eu&8 != 0 {
		goto aG
	}
	ev = *(*int32)(unsafe.Add(a, uint32(bX+12)))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ev
	ew = *(*int32)(unsafe.Add(a, _consts[73]))
	ex = Fn4103(m, ew, 17043382, b+64)
	a = m.M
	bY = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bY {
		goto a
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bZ
	if bZ != 0 {
		goto a
	}
	goto D
aH:
	es = *(*int32)(unsafe.Add(a, uint32(d+8)))
	et = Fn4230(m, d, d+16, es, 16914224, ad+12, 0)
	a = m.M
	bT = et
	goto aI
H:
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = b6
	*(*int32)(unsafe.Add(a, uint32(s))) = 17063712
	eB = Fn870(m, b7, 20298988, 17038937, s)
	a = m.M
	J = eB
	goto aB
aC:
	aE = 0
	b8 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < b8 {
		ae = aE
		goto q
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = b9
	if b9 != 0 {
		ae = aE
		goto q
	}
	Fn2144(m, J)
	a = m.M
	ae = aE
	goto q
p:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if ao == 0 {
		goto r
	}
	cP = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < cP {
		goto r
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = cQ
	if cQ != 0 {
		goto r
	}
	Fn2144(m, ao)
	a = m.M
r:
	fx = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = fx
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = x
	ap = Fn873(m, 20298988, b+168, -2147483646, 0)
	a = m.M
	cR = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cR {
		goto K
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cS
	if cS != 0 {
		goto K
	}
	Fn2144(m, x)
	a = m.M
K:
	if ap != 0 {
		goto aK
	}
	c = 0
	goto b
ay:
	cd = l0 + 32
	L = K
	af = aG
	ce = 0
aL:
	cf = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = af
	cg = b + 48
	eD = 0
	eE = m.G0
	N = eE - 16
	m.G0 = N
	ag = *(*int32)(unsafe.Add(a, _consts[70]))
	if cf == eD {
		goto aM
	}
	t = Fn2167(m, cf, 20287728)
	a = m.M
	if t != 0 {
		goto aN
	}
	h = 0
g:
	m.G0 = N + 16
	eP = m.G0
	ai = eP - 16
	m.G0 = ai
	if h == 0 {
		O = -1
		goto k
	}
	ck = *(*int32)(unsafe.Add(a, uint32(h+4)))
	eQ = int32(*(*uint8)(unsafe.Add(a, uint32(ck+87))))
	if eQ&16 != 0 {
		O = 0
		goto k
	}
	eR = *(*int32)(unsafe.Add(a, uint32(ck+12)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = eR
	eS = *(*int32)(unsafe.Add(a, _consts[73]))
	eT = Fn4103(m, eS, 17043143, ai)
	a = m.M
	cl = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cl {
		O = -1
		goto k
	}
	aI = -1
	cm = cl + aI
	*(*int32)(unsafe.Add(a, uint32(h))) = cm
	if cm != 0 {
		O = aI
		goto k
	}
	Fn2144(m, h)
	a = m.M
	O = aI
k:
	m.G0 = ai + 16
	if O < 0 {
		goto a
	}
	eU = *(*int32)(unsafe.Add(a, uint32(h+8)))
	cn = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cn {
		goto L
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = co
	if co != 0 {
		goto L
	}
	Fn2144(m, h)
	a = m.M
L:
	eV = *(*int32)(unsafe.Add(a, uint32(b)+156))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = eV + 1
	eW = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = eW
	cp = 0
	e = Fn873(m, 20290864, b+168, -2147483647, cp)
	a = m.M
	if e == cp {
		goto a
	}
	cq = 4
	eX = *(*int32)(unsafe.Add(a, uint32(e+cq)))
	eY = int32(*(*uint8)(unsafe.Add(a, uint32(eX+87))))
	if eY&cq != 0 {
		goto aO
	}
	eZ = *(*int32)(unsafe.Add(a, _consts[73]))
	Fn4116(m, eZ, 16914277)
	a = m.M
	cr = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cr {
		goto a
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cs
	if cs != 0 {
		goto a
	}
M:
	Fn2144(m, e)
	a = m.M
	goto a
aP:
	P = y
	aK = aJ
	aL = z
	goto F
aM:
	ch = *(*int32)(unsafe.Add(a, uint32(ag+88)))
	if ch == 0 {
		goto aQ
	}
	eF = *(*int32)(unsafe.Add(a, uint32(ch+4)))
	if eF != 0 {
		h = 0
		goto g
	}
aQ:
	eG = 0
	eH = *(*int32)(unsafe.Add(a, _consts[67]))
	Fn4115(m, ag, eH, 16920368)
	a = m.M
	h = eG
	goto g
aN:
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = cg
	eI = Fn2184(m, t)
	a = m.M
	if eI != 0 {
		goto aR
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(t+4)))
	eK = *(*int32)(unsafe.Add(a, uint32(eJ+12)))
	*(*int32)(unsafe.Add(a, uint32(N))) = eK
	eL = 0
	eM = *(*int32)(unsafe.Add(a, _consts[73]))
	eN = Fn4108(m, ag, eM, 16927714, N)
	a = m.M
	ah = eL
aS:
	ci = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ci {
		h = ah
		goto g
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cj
	if cj != 0 {
		h = ah
		goto g
	}
	Fn2144(m, t)
	a = m.M
	h = ah
	goto g
aR:
	eO = Fn868(m, ag, t, 17051485, cg)
	a = m.M
	ah = eO
	goto aS
aT:
	fb = *(*int32)(unsafe.Add(a, uint32(cx+8)))
	cB = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cB {
		goto N
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cC
	if cC != 0 {
		goto N
	}
	Fn2144(m, e)
	a = m.M
N:
	ak = eU + ce
	if fb == 0 {
		goto aU
	}
	y = L
	z = ak
O:
	if y <= z {
		P = y
		aK = af
		aL = z
		goto F
	}
	aJ = af + 1
	if uint32(aJ) < uint32(aH) {
		L = y
		af = aJ
		ce = z
		goto aL
	}
	goto aP
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = b + 136
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + 132
	e0 = m.G0
	aj = e0 - 16
	m.G0 = aj
	*(*int32)(unsafe.Add(a, uint32(aj)+12)) = b + 32
	ct = 4
	e1 = *(*int32)(unsafe.Add(a, uint32(e+ct)))
	e2 = int32(*(*uint8)(unsafe.Add(a, uint32(e1+87))))
	if e2&ct != 0 {
		goto aV
	}
	e3 = 0
	e4 = *(*int32)(unsafe.Add(a, _consts[67]))
	Fn4116(m, e4, 16924329)
	a = m.M
	cu = e3
aW:
	m.G0 = aj + 16
	if cu != 0 {
		goto aX
	}
	cv = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cv {
		goto a
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cw
	if cw != 0 {
		goto a
	}
	goto M
aX:
	cx = *(*int32)(unsafe.Add(a, uint32(b)+132))
	cy = *(*int32)(unsafe.Add(a, uint32(cx+4)))
	e7 = int32(*(*uint8)(unsafe.Add(a, uint32(cy+87))))
	if e7&8 != 0 {
		goto aT
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(cy+12)))
	*(*int32)(unsafe.Add(a, uint32(b))) = e8
	e9 = *(*int32)(unsafe.Add(a, _consts[73]))
	fa = Fn4103(m, e9, 17043382, b)
	a = m.M
	cz = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cz {
		goto a
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cA
	if cA != 0 {
		goto a
	}
	goto M
aV:
	e5 = *(*int32)(unsafe.Add(a, uint32(e+8)))
	e6 = Fn4230(m, e, e+16, e5, 16914224, aj+12, 0)
	a = m.M
	cu = e6
	goto aW
aU:
	if !(ak <= L) {
		y = L
		z = ak
		goto O
	}
	fO = int64(*(*int32)(unsafe.Add(a, uint32(b)+156)))
	cD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = cD
	fc = *(*int32)(unsafe.Add(a, uint32(b)+136))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = fc
	fP = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = fO + fP
	y = L - ak
	z = cD
	goto O
az:
	cH = *(*int32)(unsafe.Add(a, uint32(al+88)))
	if cH == 0 {
		goto aY
	}
	ff = *(*int32)(unsafe.Add(a, uint32(cH+4)))
	if ff != 0 {
		i = 0
		goto f
	}
aY:
	fg = 0
	fh = *(*int32)(unsafe.Add(a, _consts[67]))
	Fn4115(m, al, fh, 16920368)
	a = m.M
	i = fg
	goto f
aA:
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = cG
	fi = Fn2184(m, u)
	a = m.M
	if fi != 0 {
		goto aZ
	}
	fj = *(*int32)(unsafe.Add(a, uint32(u+4)))
	fk = *(*int32)(unsafe.Add(a, uint32(fj+12)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = fk
	fl = 0
	fm = *(*int32)(unsafe.Add(a, _consts[73]))
	fn = Fn4108(m, al, fm, 16927714, Q)
	a = m.M
	am = fl
a0:
	cI = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cI {
		i = am
		goto f
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cJ
	if cJ != 0 {
		i = am
		goto f
	}
	Fn2144(m, u)
	a = m.M
	i = am
	goto f
aZ:
	fo = Fn868(m, al, u, 16984589, cG)
	a = m.M
	am = fo
	goto a0
aK:
	cT = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < cT {
		goto P
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = cU
	if cU != 0 {
		goto P
	}
	Fn2144(m, ap)
	a = m.M
P:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = aN
	fy = m.G0
	cV = 32
	v = fy - cV
	m.G0 = v
	fQ = *(*int64)(unsafe.Add(a, uint32(b+144)))
	*(*int64)(unsafe.Add(a, uint32(v))) = fQ
	fz = *(*int32)(unsafe.Add(a, uint32(b+152)))
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = fz
	fR = *(*int64)(unsafe.Add(a, uint32(b+156)))
	*(*int64)(unsafe.Add(a, uint32(v)+12)) = fR
	fA = int32(*(*uint8)(unsafe.Add(a, uint32(b+164))))
	*(*uint8)(unsafe.Add(a, uint32(v)+20)) = uint8(fA)
	fB = Fn1661(m, v, 21, 1, 0)
	a = m.M
	m.G0 = v + cV
	c = fB
	goto b
Y:
	fC = 0
	fD = *(*int32)(unsafe.Add(a, _consts[70]))
	cY = fD + 88
	ar = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = fC
	fE = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = fE
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = j
	A = 0
	as = Fn873(m, 20298988, b+168, -2147483646, A)
	a = m.M
	if ar == A {
		goto d
	}
	aO = *(*int32)(unsafe.Add(a, _consts[70]))
	cZ = aO + 88
	w = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if w != 0 {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(cZ))) = ar
Q:
	c5 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < c5 {
		goto R
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = c6
	if c6 != 0 {
		goto R
	}
	Fn2144(m, j)
	a = m.M
R:
	if as == 0 {
		c = A
		goto b
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < c7 {
		c = A
		goto b
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = c8
	if c8 != 0 {
		c = A
		goto b
	}
	Fn2144(m, as)
	a = m.M
	c = A
	goto b
d:
	goto Q
a1:
	fF = *(*int32)(unsafe.Add(a, uint32(w+4)))
	if fF == 0 {
		goto a2
	}
	aP = aO + 88
	c0 = 0
	*(*int32)(unsafe.Add(a, uint32(aP))) = c0
	Fn1104(m, w, ar)
	a = m.M
	at = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = w
	if at == c0 {
		goto d
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < c1 {
		goto d
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = c2
	if c2 != 0 {
		goto d
	}
	Fn2144(m, at)
	a = m.M
	goto Q
a2:
	*(*int32)(unsafe.Add(a, uint32(aO+88))) = ar
	c3 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < c3 {
		goto d
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = c4
	if c4 != 0 {
		goto d
	}
	Fn2144(m, w)
	a = m.M
	goto d
}
func Fn8245(m *base.Module, l0 int32) {
	a := m.M
	var cv, ao, ap, O, aq, cw, ar, cx, cy, as, at, P, au, N, cz, av int32
	var u, aw, ax, cA, ay, cB, az, Q, cC, cD, cE, aA, c, cF, cG, cH int32
	var cI, v, aB, aC, cJ, aD, cK, aE, R, cL, cM, cN, aF, d, cO, cP int32
	var cQ, aG, S, aH, w, aI, aJ, cR, aK, cS, aL, T, cT, cU, cV, aM int32
	var e, cW, cX, cY, aN, U, aO, x, aP, aQ, cZ, aR, c0, aS, V, c1 int32
	var c2, c3, aT, f, c4, c5, c6, aU, W, aV, y, aW, aX, c7, aY, c8 int32
	var aZ, X, c9, da, db, a0, g, dc, dd, de, a1, a2, Y, a3, z, a4 int32
	var a5, df, a6, dg, a7, Z, dh, di, dj, a8, h, dk, dl, dm, a9, dn int32
	var do, ba, A, bb, bc, dp, bd, dq, be, aa, dr, ds, dt, bf, i, du int32
	var dv, dw, dx, b, bg, ab, dy, bh, dz, L, ac, ad, bi, B, bj, bk int32
	var dA, bl, dB, bm, ae, dC, dD, dE, bn, j, dF, dG, dH, bo, C, bp int32
	var bq, dI, br, dJ, bs, af, dK, dL, dM, bt, k, dN, dO, dP, bu, D int32
	var bv, bw, dQ, bx, dR, by, ag, dS, dT, dU, bz, l, dV, dW, dX, E int32
	var bA, bB, dY, bC, dZ, bD, ah, d0, d1, d2, bE, n, d3, d4, d5, bF int32
	var F, bG, bH, d6, bI, d7, bJ, ai, d8, d9, ea, bK, o, eb, ec, ed int32
	var bL, G, bM, bN, ee, bO, ef, bP, aj, eg, eh, ei, bQ, p, ej, ek int32
	var el, em, en, bR, H, bS, bT, eo, bU, ep, bV, ak, eq, er, es, bW int32
	var q, et, eu, ev, bX, I, bY, bZ, ew, b0, ex, b1, al, ey, ez, eA int32
	var b2, r, eB, eC, eD, b3, J, b4, b5, eE, b6, eF, b7, am, eG, eH int32
	var eI, b8, s, eJ, eK, eL, K, b9, ca, eM, cb, eN, cc, an, eO, eP int32
	var eQ, cd, t, eR, eS, eT int32
	var ce, cf, cg, ch, ci, cj, ck, cl, cm, cn, co, cp, cq, cr, cs, ct int64
	var cu int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = cG, cP, cX, c5, dd, dl, dv, dG, dO, dW, d4, ec, ek, eu, eC, eK
	_ = eS
	if l0 == 0 {
		goto a
	}
	cv = *(*int32)(unsafe.Add(a, uint32(l0+636)))
	if cv != 0 {
		goto a
	}
	ao = l0 + 272
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	if ap == 0 {
		goto e
	}
	O = l0 + 636
	*(*int32)(unsafe.Add(a, uint32(O))) = 1
	aq = l0 + 260
	cw = *(*int32)(unsafe.Add(a, uint32(aq)))
	m.T0[ap].(func(*base.Module, int32))(m, cw)
	a = m.M
	ar = 0
	*(*int32)(unsafe.Add(a, uint32(ao))) = ar
	*(*int32)(unsafe.Add(a, uint32(aq))) = ar
	cx = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(O))) = cx + -1
e:
	cy = *(*int32)(unsafe.Add(a, uint32(l0+392)))
	as = l0 + 396
	at = l0 + 20
	P = cy
f:
	if P != 0 {
		N = P
		goto g
	}
	au = *(*int32)(unsafe.Add(a, uint32(as)))
	if au == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = 0
	N = au
g:
	cz = *(*int32)(unsafe.Add(a, uint32(N)))
	av = *(*int32)(unsafe.Add(a, uint32(N+36)))
	if av == 0 {
		goto i
	}
	u = l0
j:
	aw = *(*int32)(unsafe.Add(a, uint32(u+516)))
	if aw != 0 {
		u = aw
		goto j
	}
	ax = u + 592
	cA = *(*int32)(unsafe.Add(a, uint32(ax)))
	ay = av + -8
	cB = *(*int32)(unsafe.Add(a, uint32(ay)))
	az = cB + 8
	Q = cA - az
	*(*int32)(unsafe.Add(a, uint32(ax))) = Q
	cC = *(*int32)(unsafe.Add(a, uint32(u+600)))
	if !(uint32(cC) < 2) {
		cD = *(*int32)(unsafe.Add(a, uint32(u+596)))
		cE = m.G0
		aA = 48
		c = cE - aA
		m.G0 = c
		ce = *(*int64)(unsafe.Add(a, uint32(u+560)))
		*(*int32)(unsafe.Add(a, uint32(c+40))) = 1885
		*(*int32)(unsafe.Add(a, uint32(c+28))) = cD
		*(*int32)(unsafe.Add(a, uint32(c+24))) = Q
		*(*int32)(unsafe.Add(a, uint32(c+20))) = az
		*(*int32)(unsafe.Add(a, uint32(c+16))) = 45
		*(*float64)(unsafe.Add(a, uint32(c+32))) = base.F64_promote_f32(base.F32_div(base.F32_convert_i32_u(Q), base.F32_convert_i64_u(ce)))
		*(*int64)(unsafe.Add(a, uint32(c)+8)) = ce
		*(*int32)(unsafe.Add(a, uint32(c))) = u
		cF = *(*int32)(unsafe.Add(a, _consts[84]))
		cG = Fn12634(m, cF, 17058643, c)
		a = m.M
		m.G0 = c + aA
	}
	cH = *(*int32)(unsafe.Add(a, uint32(at)))
	m.T0[cH].(func(*base.Module, int32))(m, ay)
	a = m.M
i:
	cI = *(*int32)(unsafe.Add(a, uint32(N+44)))
	Fn8258(m, cI, l0)
	a = m.M
	v = l0
k:
	aB = *(*int32)(unsafe.Add(a, uint32(v+516)))
	if aB != 0 {
		v = aB
		goto k
	}
	aC = v + 592
	cJ = *(*int32)(unsafe.Add(a, uint32(aC)))
	aD = N + -8
	cK = *(*int32)(unsafe.Add(a, uint32(aD)))
	aE = cK + 8
	R = cJ - aE
	*(*int32)(unsafe.Add(a, uint32(aC))) = R
	cL = *(*int32)(unsafe.Add(a, uint32(v+600)))
	if !(uint32(cL) < 2) {
		cM = *(*int32)(unsafe.Add(a, uint32(v+596)))
		cN = m.G0
		aF = 48
		d = cN - aF
		m.G0 = d
		cf = *(*int64)(unsafe.Add(a, uint32(v+560)))
		*(*int32)(unsafe.Add(a, uint32(d+40))) = 1887
		*(*int32)(unsafe.Add(a, uint32(d+28))) = cM
		*(*int32)(unsafe.Add(a, uint32(d+24))) = R
		*(*int32)(unsafe.Add(a, uint32(d+20))) = aE
		*(*int32)(unsafe.Add(a, uint32(d+16))) = 45
		*(*float64)(unsafe.Add(a, uint32(d+32))) = base.F64_promote_f32(base.F32_div(base.F32_convert_i32_u(R), base.F32_convert_i64_u(cf)))
		*(*int64)(unsafe.Add(a, uint32(d)+8)) = cf
		*(*int32)(unsafe.Add(a, uint32(d))) = v
		cO = *(*int32)(unsafe.Add(a, _consts[84]))
		cP = Fn12634(m, cO, 17058643, d)
		a = m.M
		m.G0 = d + aF
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(at)))
	m.T0[cQ].(func(*base.Module, int32))(m, aD)
	a = m.M
	P = cz
	goto f
a:
	return
h:
	aG = *(*int32)(unsafe.Add(a, uint32(l0+320)))
	if aG == 0 {
		goto l
	}
	S = aG
m:
	aH = *(*int32)(unsafe.Add(a, uint32(S+8)))
	w = l0
n:
	aI = *(*int32)(unsafe.Add(a, uint32(w+516)))
	if aI != 0 {
		w = aI
		goto n
	}
	aJ = w + 592
	cR = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aK = S + -8
	cS = *(*int32)(unsafe.Add(a, uint32(aK)))
	aL = cS + 8
	T = cR - aL
	*(*int32)(unsafe.Add(a, uint32(aJ))) = T
	cT = *(*int32)(unsafe.Add(a, uint32(w+600)))
	if !(uint32(cT) < 2) {
		cU = *(*int32)(unsafe.Add(a, uint32(w+596)))
		cV = m.G0
		aM = 48
		e = cV - aM
		m.G0 = e
		cg = *(*int64)(unsafe.Add(a, uint32(w+560)))
		*(*int32)(unsafe.Add(a, uint32(e+40))) = 1894
		*(*int32)(unsafe.Add(a, uint32(e+28))) = cU
		*(*int32)(unsafe.Add(a, uint32(e+24))) = T
		*(*int32)(unsafe.Add(a, uint32(e+20))) = aL
		*(*int32)(unsafe.Add(a, uint32(e+16))) = 45
		*(*float64)(unsafe.Add(a, uint32(e+32))) = base.F64_promote_f32(base.F32_div(base.F32_convert_i32_u(T), base.F32_convert_i64_u(cg)))
		*(*int64)(unsafe.Add(a, uint32(e)+8)) = cg
		*(*int32)(unsafe.Add(a, uint32(e))) = w
		cW = *(*int32)(unsafe.Add(a, _consts[84]))
		cX = Fn12634(m, cW, 17058643, e)
		a = m.M
		m.G0 = e + aM
	}
	cY = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	m.T0[cY].(func(*base.Module, int32))(m, aK)
	a = m.M
	if aH != 0 {
		S = aH
		goto m
	}
l:
	aN = *(*int32)(unsafe.Add(a, uint32(l0+324)))
	if aN == 0 {
		goto o
	}
	U = aN
p:
	aO = *(*int32)(unsafe.Add(a, uint32(U+8)))
	x = l0
q:
	aP = *(*int32)(unsafe.Add(a, uint32(x+516)))
	if aP != 0 {
		x = aP
		goto q
	}
	aQ = x + 592
	cZ = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aR = U + -8
	c0 = *(*int32)(unsafe.Add(a, uint32(aR)))
	aS = c0 + 8
	V = cZ - aS
	*(*int32)(unsafe.Add(a, uint32(aQ))) = V
	c1 = *(*int32)(unsafe.Add(a, uint32(x+600)))
	if !(uint32(c1) < 2) {
		c2 = *(*int32)(unsafe.Add(a, uint32(x+596)))
		c3 = m.G0
		aT = 48
		f = c3 - aT
		m.G0 = f
		ch = *(*int64)(unsafe.Add(a, uint32(x+560)))
		*(*int32)(unsafe.Add(a, uint32(f+40))) = 1901
		*(*int32)(unsafe.Add(a, uint32(f+28))) = c2
		*(*int32)(unsafe.Add(a, uint32(f+24))) = V
		*(*int32)(unsafe.Add(a, uint32(f+20))) = aS
		*(*int32)(unsafe.Add(a, uint32(f+16))) = 45
		*(*float64)(unsafe.Add(a, uint32(f+32))) = base.F64_promote_f32(base.F32_div(base.F32_convert_i32_u(V), base.F32_convert_i64_u(ch)))
		*(*int64)(unsafe.Add(a, uint32(f)+8)) = ch
		*(*int32)(unsafe.Add(a, uint32(f))) = x
		c4 = *(*int32)(unsafe.Add(a, _consts[84]))
		c5 = Fn12634(m, c4, 17058643, f)
		a = m.M
		m.G0 = f + aT
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	m.T0[c6].(func(*base.Module, int32))(m, aR)
	a = m.M
	if aO != 0 {
		U = aO
		goto p
	}
o:
	aU = *(*int32)(unsafe.Add(a, uint32(l0+328)))
	if aU == 0 {
		goto r
	}
	W = aU
s:
	aV = *(*int32)(unsafe.Add(a, uint32(W+8)))
	y = l0
t:
	aW = *(*int32)(unsafe.Add(a, uint32(y+516)))
	if aW != 0 {
		y = aW
		goto t
	}
	aX = y + 592
	c7 = *(*int32)(unsafe.Add(a, uint32(aX)))
	aY = W + -8
	c8 = *(*int32)(unsafe.Add(a, uint32(aY)))
	aZ = c8 + 8
	X = c7 - aZ
	*(*int32)(unsafe.Add(a, uint32(aX))) = X
	c9 = *(*int32)(unsafe.Add(a, uint32(y+600)))
	if !(uint32(c9) < 2) {
		da = *(*int32)(unsafe.Add(a, uint32(y+596)))
		db = m.G0
		a0 = 48
		g = db - a0
		m.G0 = g
		ci = *(*int64)(unsafe.Add(a, uint32(y+560)))
		*(*int32)(unsafe.Add(a, uint32(g+40))) = 1908
		*(*int32)(unsafe.Add(a, uint32(g+28))) = da
		*(*int32)(unsafe.Add(a, uint32(g+24))) = X
		*(*int32)(unsafe.Add(a, uint32(g+20))) = aZ
		*(*int32)(unsafe.Add(a, uint32(g+16))) = 45
		*(*float64)(unsafe.Add(a, uint32(g+32))) = base.F64_promote_f32(base.F32_div(base.F32_convert_i32_u(X), base.F32_convert_i64_u(ci)))
		*(*int64)(unsafe.Add(a, uint32(g)+8)) = ci
		*(*int32)(unsafe.Add(a, uint32(g))) = y
		dc = *(*int32)(unsafe.Add(a, _consts[84]))
		dd = Fn12634(m, dc, 17058643, g)
		a = m.M
		m.G0 = g + a0
	}
	de = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	m.T0[de].(func(*base.Module, int32))(m, aY)
	a = m.M
	if aV != 0 {
		W = aV
		goto s
	}
r:
	a1 = l0 + 332
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	if a2 == 0 {
		goto u
	}
	Y = a2
v:
	a3 = *(*int32)(unsafe.Add(a, uint32(Y+8)))
	z = l0
w:
	a4 = *(*int32)(unsafe.Add(a, uint32(z+516)))
	if a4 != 0 {
		z = a4
		goto w
	}
	a5 = z + 592
	df = *(*int32)(unsafe.Add(a, uint32(a5)))
	a6 = Y + -8
	dg = *(*int32)(unsafe.Add(a, uint32(a6)))
	a7 = dg + 8
	Z = df - a7
	*(*int32)(unsafe.Add(a, uint32(a5))) = Z
	dh = *(*int32)(unsafe.Add(a, uint32(z+600)))
	if !(uint32(dh) < 2) {
		di = *(*int32)(unsafe.Add(a, uint32(z+596)))
		dj = m.G0
		a8 = 48
		h = dj - a8
		m.G0 = h
		cj = *(*int64)(unsafe.Add(a, uint32(z+560)))
		*(*int32)(unsafe.Add(a, uint32(h+40))) = 1915
		*(*int32)(unsafe.Add(a, uint32(h+28))) = di
		*(*int32)(unsafe.Add(a, uint32(h+24))) = Z
		*(*int32)(unsafe.Add(a, uint32(h+20))) = a7
		*(*int32)(unsafe.Add(a, uint32(h+16))) = 45
		*(*float64)(unsafe.Add(a, uint32(h+32))) = base.F64_promote_f32(base.F32_div(base.F32_convert_i32_u(Z), base.F32_convert_i64_u(cj)))
		*(*int64)(unsafe.Add(a, uint32(h)+8)) = cj
		*(*int32)(unsafe.Add(a, uint32(h))) = z
		dk = *(*int32)(unsafe.Add(a, _consts[84]))
		dl = Fn12634(m, dk, 17058643, h)
		a = m.M
		m.G0 = h + a8
	}
	dm = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	m.T0[dm].(func(*base.Module, int32))(m, a6)
	a = m.M
	if a3 != 0 {
		Y = a3
		goto v
	}
u:
	a9 = 0
	*(*int32)(unsafe.Add(a, uint32(a1))) = a9
	dn = *(*int32)(unsafe.Add(a, uint32(l0+404)))
	Fn8258(m, dn, l0)
	a = m.M
	do = *(*int32)(unsafe.Add(a, uint32(l0+400)))
	Fn8258(m, do, l0)
	a = m.M
	Fn8259(m, l0+456)
	a = m.M
	Fn8259(m, l0+480)
	a = m.M
	ba = *(*int32)(unsafe.Add(a, uint32(l0+248)))
	if ba == a9 {
		goto x
	}
	A = l0
y:
	bb = *(*int32)(unsafe.Add(a, uint32(A+516)))
	if bb != 0 {
		A = bb
		goto y
	}
	bc = A + 592
	dp = *(*int32)(unsafe.Add(a, uint32(bc)))
	bd = ba + -8
	dq = *(*int32)(unsafe.Add(a, uint32(bd)))
	be = dq + 8
	aa = dp - be
	*(*int32)(unsafe.Add(a, uint32(bc))) = aa
	dr = *(*int32)(unsafe.Add(a, uint32(A+600)))
	if !(uint32(dr) < 2) {
		ds = *(*int32)(unsafe.Add(a, uint32(A+596)))
		dt = m.G0
		bf = 48
		i = dt - bf
		m.G0 = i
		ck = *(*int64)(unsafe.Add(a, uint32(A+560)))
		*(*int32)(unsafe.Add(a, uint32(i+40))) = 1922
		*(*int32)(unsafe.Add(a, uint32(i+28))) = ds
		*(*int32)(unsafe.Add(a, uint32(i+24))) = aa
		*(*int32)(unsafe.Add(a, uint32(i+20))) = be
		*(*int32)(unsafe.Add(a, uint32(i+16))) = 45
		*(*float64)(unsafe.Add(a, uint32(i+32))) = base.F64_promote_f32(base.F32_div(base.F32_convert_i32_u(aa), base.F32_convert_i64_u(ck)))
		*(*int64)(unsafe.Add(a, uint32(i)+8)) = ck
		*(*int32)(unsafe.Add(a, uint32(i))) = A
		du = *(*int32)(unsafe.Add(a, _consts[84]))
		dv = Fn12634(m, du, 17058643, i)
		a = m.M
		m.G0 = i + bf
	}
	dw = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	m.T0[dw].(func(*base.Module, int32))(m, bd)
	a = m.M
x:
	dx = int32(*(*uint8)(unsafe.Add(a, uint32(l0+528))))
	if dx != 0 {
		goto b
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0+384)))
	if b == 0 {
		goto b
	}
	bg = b + 20
	ab = *(*int32)(unsafe.Add(a, uint32(bg)))
	if ab != 0 {
		goto z
	}
	bh = 0
A:
	dz = *(*int32)(unsafe.Add(a, uint32(l0+516)))
	L = ab
c:
	if L == bh {
		goto B
	}
	ac = *(*int32)(unsafe.Add(a, uint32(L)))
	ad = L + 4
	if ac == 0 {
		L = ad
		goto c
	}
	Fn8246(m, ac+24)
	a = m.M
	bi = *(*int32)(unsafe.Add(a, uint32(ac+20)))
	if bi == 0 {
		L = ad
		goto c
	}
	B = l0
C:
	bj = *(*int32)(unsafe.Add(a, uint32(B+516)))
	if bj != 0 {
		B = bj
		goto C
	}
	bk = B + 592
	dA = *(*int32)(unsafe.Add(a, uint32(bk)))
	bl = bi + -8
	dB = *(*int32)(unsafe.Add(a, uint32(bl)))
	bm = dB + 8
	ae = dA - bm
	*(*int32)(unsafe.Add(a, uint32(bk))) = ae
	dC = *(*int32)(unsafe.Add(a, uint32(B+600)))
	if !(uint32(dC) < 2) {
		dD = *(*int32)(unsafe.Add(a, uint32(B+596)))
		dE = m.G0
		bn = 48
		j = dE - bn
		m.G0 = j
		cl = *(*int64)(unsafe.Add(a, uint32(B+560)))
		*(*int32)(unsafe.Add(a, uint32(j+40))) = 7947
		*(*int32)(unsafe.Add(a, uint32(j+28))) = dD
		*(*int32)(unsafe.Add(a, uint32(j+24))) = ae
		*(*int32)(unsafe.Add(a, uint32(j+20))) = bm
		*(*int32)(unsafe.Add(a, uint32(j+16))) = 45
		*(*float64)(unsafe.Add(a, uint32(j+32))) = base.F64_promote_f32(base.F32_div(base.F32_convert_i32_u(ae), base.F32_convert_i64_u(cl)))
		*(*int64)(unsafe.Add(a, uint32(j)+8)) = cl
		*(*int32)(unsafe.Add(a, uint32(j))) = B
		dF = *(*int32)(unsafe.Add(a, _consts[84]))
		dG = Fn12634(m, dF, 17058643, j)
		a = m.M
		m.G0 = j + bn
	}
	dH = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	m.T0[dH].(func(*base.Module, int32))(m, bl)
	a = m.M
	L = ad
	goto c
b:
	bF = *(*int32)(unsafe.Add(a, uint32(l0+420)))
	if bF == 0 {
		goto D
	}
	F = l0
E:
	bG = *(*int32)(unsafe.Add(a, uint32(F+516)))
	if bG != 0 {
		F = bG
		goto E
	}
	bH = F + 592
	d6 = *(*int32)(unsafe.Add(a, uint32(bH)))
	bI = bF + -8
	d7 = *(*int32)(unsafe.Add(a, uint32(bI)))
	bJ = d7 + 8
	ai = d6 - bJ
	*(*int32)(unsafe.Add(a, uint32(bH))) = ai
	d8 = *(*int32)(unsafe.Add(a, uint32(F+600)))
	if !(uint32(d8) < 2) {
		d9 = *(*int32)(unsafe.Add(a, uint32(F+596)))
		ea = m.G0
		bK = 48
		o = ea - bK
		m.G0 = o
		cp = *(*int64)(unsafe.Add(a, uint32(F+560)))
		*(*int32)(unsafe.Add(a, uint32(o+40))) = 1932
		*(*int32)(unsafe.Add(a, uint32(o+28))) = d9
		*(*int32)(unsafe.Add(a, uint32(o+24))) = ai
		*(*int32)(unsafe.Add(a, uint32(o+20))) = bJ
		*(*int32)(unsafe.Add(a, uint32(o+16))) = 45
		*(*float64)(unsafe.Add(a, uint32(o+32))) = base.F64_promote_f32(base.F32_div(base.F32_convert_i32_u(ai), base.F32_convert_i64_u(cp)))
		*(*int64)(unsafe.Add(a, uint32(o)+8)) = cp
		*(*int32)(unsafe.Add(a, uint32(o))) = F
		eb = *(*int32)(unsafe.Add(a, _consts[84]))
		ec = Fn12634(m, eb, 17058643, o)
		a = m.M
		m.G0 = o + bK
	}
	ed = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	m.T0[ed].(func(*base.Module, int32))(m, bI)
	a = m.M
D:
	bL = *(*int32)(unsafe.Add(a, uint32(l0+504)))
	if bL == 0 {
		goto F
	}
	G = l0
G:
	bM = *(*int32)(unsafe.Add(a, uint32(G+516)))
	if bM != 0 {
		G = bM
		goto G
	}
	bN = G + 592
	ee = *(*int32)(unsafe.Add(a, uint32(bN)))
	bO = bL + -8
	ef = *(*int32)(unsafe.Add(a, uint32(bO)))
	bP = ef + 8
	aj = ee - bP
	*(*int32)(unsafe.Add(a, uint32(bN))) = aj
	eg = *(*int32)(unsafe.Add(a, uint32(G+600)))
	if !(uint32(eg) < 2) {
		eh = *(*int32)(unsafe.Add(a, uint32(G+596)))
		ei = m.G0
		bQ = 48
		p = ei - bQ
		m.G0 = p
		cq = *(*int64)(unsafe.Add(a, uint32(G+560)))
		*(*int32)(unsafe.Add(a, uint32(p+40))) = 1933
		*(*int32)(unsafe.Add(a, uint32(p+28))) = eh
		*(*int32)(unsafe.Add(a, uint32(p+24))) = aj
		*(*int32)(unsafe.Add(a, uint32(p+20))) = bP
		*(*int32)(unsafe.Add(a, uint32(p+16))) = 45
		*(*float64)(unsafe.Add(a, uint32(p+32))) = base.F64_promote_f32(base.F32_div(base.F32_convert_i32_u(aj), base.F32_convert_i64_u(cq)))
		*(*int64)(unsafe.Add(a, uint32(p)+8)) = cq
		*(*int32)(unsafe.Add(a, uint32(p))) = G
		ej = *(*int32)(unsafe.Add(a, _consts[84]))
		ek = Fn12634(m, ej, 17058643, p)
		a = m.M
		m.G0 = p + bQ
	}
	el = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	m.T0[el].(func(*base.Module, int32))(m, bO)
	a = m.M
F:
	em = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	en = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	m.T0[en].(func(*base.Module, int32))(m, em)
	a = m.M
	bR = *(*int32)(unsafe.Add(a, uint32(l0+64)))
	if bR == 0 {
		goto H
	}
	H = l0
I:
	bS = *(*int32)(unsafe.Add(a, uint32(H+516)))
	if bS != 0 {
		H = bS
		goto I
	}
	bT = H + 592
	eo = *(*int32)(unsafe.Add(a, uint32(bT)))
	bU = bR + -8
	ep = *(*int32)(unsafe.Add(a, uint32(bU)))
	bV = ep + 8
	ak = eo - bV
	*(*int32)(unsafe.Add(a, uint32(bT))) = ak
	eq = *(*int32)(unsafe.Add(a, uint32(H+600)))
	if !(uint32(eq) < 2) {
		er = *(*int32)(unsafe.Add(a, uint32(H+596)))
		es = m.G0
		bW = 48
		q = es - bW
		m.G0 = q
		cr = *(*int64)(unsafe.Add(a, uint32(H+560)))
		*(*int32)(unsafe.Add(a, uint32(q+40))) = 1938
		*(*int32)(unsafe.Add(a, uint32(q+28))) = er
		*(*int32)(unsafe.Add(a, uint32(q+24))) = ak
		*(*int32)(unsafe.Add(a, uint32(q+20))) = bV
		*(*int32)(unsafe.Add(a, uint32(q+16))) = 45
		*(*float64)(unsafe.Add(a, uint32(q+32))) = base.F64_promote_f32(base.F32_div(base.F32_convert_i32_u(ak), base.F32_convert_i64_u(cr)))
		*(*int64)(unsafe.Add(a, uint32(q)+8)) = cr
		*(*int32)(unsafe.Add(a, uint32(q))) = H
		et = *(*int32)(unsafe.Add(a, _consts[84]))
		eu = Fn12634(m, et, 17058643, q)
		a = m.M
		m.G0 = q + bW
	}
	ev = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	m.T0[ev].(func(*base.Module, int32))(m, bU)
	a = m.M
H:
	bX = *(*int32)(unsafe.Add(a, uint32(l0+424)))
	if bX == 0 {
		goto J
	}
	I = l0
K:
	bY = *(*int32)(unsafe.Add(a, uint32(I+516)))
	if bY != 0 {
		I = bY
		goto K
	}
	bZ = I + 592
	ew = *(*int32)(unsafe.Add(a, uint32(bZ)))
	b0 = bX + -8
	ex = *(*int32)(unsafe.Add(a, uint32(b0)))
	b1 = ex + 8
	al = ew - b1
	*(*int32)(unsafe.Add(a, uint32(bZ))) = al
	ey = *(*int32)(unsafe.Add(a, uint32(I+600)))
	if !(uint32(ey) < 2) {
		ez = *(*int32)(unsafe.Add(a, uint32(I+596)))
		eA = m.G0
		b2 = 48
		r = eA - b2
		m.G0 = r
		cs = *(*int64)(unsafe.Add(a, uint32(I+560)))
		*(*int32)(unsafe.Add(a, uint32(r+40))) = 1939
		*(*int32)(unsafe.Add(a, uint32(r+28))) = ez
		*(*int32)(unsafe.Add(a, uint32(r+24))) = al
		*(*int32)(unsafe.Add(a, uint32(r+20))) = b1
		*(*int32)(unsafe.Add(a, uint32(r+16))) = 45
		*(*float64)(unsafe.Add(a, uint32(r+32))) = base.F64_promote_f32(base.F32_div(base.F32_convert_i32_u(al), base.F32_convert_i64_u(cs)))
		*(*int64)(unsafe.Add(a, uint32(r)+8)) = cs
		*(*int32)(unsafe.Add(a, uint32(r))) = I
		eB = *(*int32)(unsafe.Add(a, _consts[84]))
		eC = Fn12634(m, eB, 17058643, r)
		a = m.M
		m.G0 = r + b2
	}
	eD = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	m.T0[eD].(func(*base.Module, int32))(m, b0)
	a = m.M
J:
	b3 = *(*int32)(unsafe.Add(a, uint32(l0+256)))
	if b3 == 0 {
		goto L
	}
	J = l0
M:
	b4 = *(*int32)(unsafe.Add(a, uint32(J+516)))
	if b4 != 0 {
		J = b4
		goto M
	}
	b5 = J + 592
	eE = *(*int32)(unsafe.Add(a, uint32(b5)))
	b6 = b3 + -8
	eF = *(*int32)(unsafe.Add(a, uint32(b6)))
	b7 = eF + 8
	am = eE - b7
	*(*int32)(unsafe.Add(a, uint32(b5))) = am
	eG = *(*int32)(unsafe.Add(a, uint32(J+600)))
	if !(uint32(eG) < 2) {
		eH = *(*int32)(unsafe.Add(a, uint32(J+596)))
		eI = m.G0
		b8 = 48
		s = eI - b8
		m.G0 = s
		ct = *(*int64)(unsafe.Add(a, uint32(J+560)))
		*(*int32)(unsafe.Add(a, uint32(s+40))) = 1940
		*(*int32)(unsafe.Add(a, uint32(s+28))) = eH
		*(*int32)(unsafe.Add(a, uint32(s+24))) = am
		*(*int32)(unsafe.Add(a, uint32(s+20))) = b7
		*(*int32)(unsafe.Add(a, uint32(s+16))) = 45
		*(*float64)(unsafe.Add(a, uint32(s+32))) = base.F64_promote_f32(base.F32_div(base.F32_convert_i32_u(am), base.F32_convert_i64_u(ct)))
		*(*int64)(unsafe.Add(a, uint32(s)+8)) = ct
		*(*int32)(unsafe.Add(a, uint32(s))) = J
		eJ = *(*int32)(unsafe.Add(a, _consts[84]))
		eK = Fn12634(m, eJ, 17058643, s)
		a = m.M
		m.G0 = s + b8
	}
	eL = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	m.T0[eL].(func(*base.Module, int32))(m, b6)
	a = m.M
L:
	K = l0
N:
	b9 = *(*int32)(unsafe.Add(a, uint32(K+516)))
	if b9 != 0 {
		K = b9
		goto N
	}
	ca = K + 592
	eM = *(*int32)(unsafe.Add(a, uint32(ca)))
	cb = l0 + -8
	eN = *(*int32)(unsafe.Add(a, uint32(cb)))
	cc = eN + 8
	an = eM - cc
	*(*int32)(unsafe.Add(a, uint32(ca))) = an
	eO = *(*int32)(unsafe.Add(a, uint32(K+600)))
	if !(uint32(eO) < 2) {
		eP = *(*int32)(unsafe.Add(a, uint32(K+596)))
		eQ = m.G0
		cd = 48
		t = eQ - cd
		m.G0 = t
		cu = *(*int64)(unsafe.Add(a, uint32(K+560)))
		*(*int32)(unsafe.Add(a, uint32(t+40))) = 1941
		*(*int32)(unsafe.Add(a, uint32(t+28))) = eP
		*(*int32)(unsafe.Add(a, uint32(t+24))) = an
		*(*int32)(unsafe.Add(a, uint32(t+20))) = cc
		*(*int32)(unsafe.Add(a, uint32(t+16))) = 45
		*(*float64)(unsafe.Add(a, uint32(t+32))) = base.F64_promote_f32(base.F32_div(base.F32_convert_i32_u(an), base.F32_convert_i64_u(cu)))
		*(*int64)(unsafe.Add(a, uint32(t)+8)) = cu
		*(*int32)(unsafe.Add(a, uint32(t))) = K
		eR = *(*int32)(unsafe.Add(a, _consts[84]))
		eS = Fn12634(m, eR, 17058643, t)
		a = m.M
		m.G0 = t + cd
	}
	eT = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	m.T0[eT].(func(*base.Module, int32))(m, cb)
	a = m.M
	goto a
z:
	dy = *(*int32)(unsafe.Add(a, uint32(b+28)))
	bh = ab + dy<<2
	goto A
B:
	Fn8246(m, b)
	a = m.M
	Fn8246(m, b+132)
	a = m.M
	Fn8246(m, bg)
	a = m.M
	Fn8246(m, b+40)
	a = m.M
	Fn8246(m, b+60)
	a = m.M
	Fn8259(m, b+80)
	a = m.M
	Fn8259(m, b+104)
	a = m.M
	if dz != 0 {
		goto d
	}
	bo = *(*int32)(unsafe.Add(a, uint32(b+184)))
	if bo == 0 {
		goto O
	}
	C = l0
P:
	bp = *(*int32)(unsafe.Add(a, uint32(C+516)))
	if bp != 0 {
		C = bp
		goto P
	}
	bq = C + 592
	dI = *(*int32)(unsafe.Add(a, uint32(bq)))
	br = bo + -8
	dJ = *(*int32)(unsafe.Add(a, uint32(br)))
	bs = dJ + 8
	af = dI - bs
	*(*int32)(unsafe.Add(a, uint32(bq))) = af
	dK = *(*int32)(unsafe.Add(a, uint32(C+600)))
	if !(uint32(dK) < 2) {
		dL = *(*int32)(unsafe.Add(a, uint32(C+596)))
		dM = m.G0
		bt = 48
		k = dM - bt
		m.G0 = k
		cm = *(*int64)(unsafe.Add(a, uint32(C+560)))
		*(*int32)(unsafe.Add(a, uint32(k+40))) = 7959
		*(*int32)(unsafe.Add(a, uint32(k+28))) = dL
		*(*int32)(unsafe.Add(a, uint32(k+24))) = af
		*(*int32)(unsafe.Add(a, uint32(k+20))) = bs
		*(*int32)(unsafe.Add(a, uint32(k+16))) = 45
		*(*float64)(unsafe.Add(a, uint32(k+32))) = base.F64_promote_f32(base.F32_div(base.F32_convert_i32_u(af), base.F32_convert_i64_u(cm)))
		*(*int64)(unsafe.Add(a, uint32(k)+8)) = cm
		*(*int32)(unsafe.Add(a, uint32(k))) = C
		dN = *(*int32)(unsafe.Add(a, _consts[84]))
		dO = Fn12634(m, dN, 17058643, k)
		a = m.M
		m.G0 = k + bt
	}
	dP = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	m.T0[dP].(func(*base.Module, int32))(m, br)
	a = m.M
O:
	bu = *(*int32)(unsafe.Add(a, uint32(b+164)))
	if bu == 0 {
		goto d
	}
	D = l0
Q:
	bv = *(*int32)(unsafe.Add(a, uint32(D+516)))
	if bv != 0 {
		D = bv
		goto Q
	}
	bw = D + 592
	dQ = *(*int32)(unsafe.Add(a, uint32(bw)))
	bx = bu + -8
	dR = *(*int32)(unsafe.Add(a, uint32(bx)))
	by = dR + 8
	ag = dQ - by
	*(*int32)(unsafe.Add(a, uint32(bw))) = ag
	dS = *(*int32)(unsafe.Add(a, uint32(D+600)))
	if !(uint32(dS) < 2) {
		dT = *(*int32)(unsafe.Add(a, uint32(D+596)))
		dU = m.G0
		bz = 48
		l = dU - bz
		m.G0 = l
		cn = *(*int64)(unsafe.Add(a, uint32(D+560)))
		*(*int32)(unsafe.Add(a, uint32(l+40))) = 7960
		*(*int32)(unsafe.Add(a, uint32(l+28))) = dT
		*(*int32)(unsafe.Add(a, uint32(l+24))) = ag
		*(*int32)(unsafe.Add(a, uint32(l+20))) = by
		*(*int32)(unsafe.Add(a, uint32(l+16))) = 45
		*(*float64)(unsafe.Add(a, uint32(l+32))) = base.F64_promote_f32(base.F32_div(base.F32_convert_i32_u(ag), base.F32_convert_i64_u(cn)))
		*(*int64)(unsafe.Add(a, uint32(l)+8)) = cn
		*(*int32)(unsafe.Add(a, uint32(l))) = D
		dV = *(*int32)(unsafe.Add(a, _consts[84]))
		dW = Fn12634(m, dV, 17058643, l)
		a = m.M
		m.G0 = l + bz
	}
	dX = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	m.T0[dX].(func(*base.Module, int32))(m, bx)
	a = m.M
d:
	E = l0
R:
	bA = *(*int32)(unsafe.Add(a, uint32(E+516)))
	if bA != 0 {
		E = bA
		goto R
	}
	bB = E + 592
	dY = *(*int32)(unsafe.Add(a, uint32(bB)))
	bC = b + -8
	dZ = *(*int32)(unsafe.Add(a, uint32(bC)))
	bD = dZ + 8
	ah = dY - bD
	*(*int32)(unsafe.Add(a, uint32(bB))) = ah
	d0 = *(*int32)(unsafe.Add(a, uint32(E+600)))
	if !(uint32(d0) < 2) {
		d1 = *(*int32)(unsafe.Add(a, uint32(E+596)))
		d2 = m.G0
		bE = 48
		n = d2 - bE
		m.G0 = n
		co = *(*int64)(unsafe.Add(a, uint32(E+560)))
		*(*int32)(unsafe.Add(a, uint32(n+40))) = 7962
		*(*int32)(unsafe.Add(a, uint32(n+28))) = d1
		*(*int32)(unsafe.Add(a, uint32(n+24))) = ah
		*(*int32)(unsafe.Add(a, uint32(n+20))) = bD
		*(*int32)(unsafe.Add(a, uint32(n+16))) = 45
		*(*float64)(unsafe.Add(a, uint32(n+32))) = base.F64_promote_f32(base.F32_div(base.F32_convert_i32_u(ah), base.F32_convert_i64_u(co)))
		*(*int64)(unsafe.Add(a, uint32(n)+8)) = co
		*(*int32)(unsafe.Add(a, uint32(n))) = E
		d3 = *(*int32)(unsafe.Add(a, _consts[84]))
		d4 = Fn12634(m, d3, 17058643, n)
		a = m.M
		m.G0 = n + bE
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	m.T0[d5].(func(*base.Module, int32))(m, bC)
	a = m.M
	goto b
}
func Fn8449(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var k, aM, aN, O, B, l, C, aO, aP, aQ, aR, aS, aT, aU, aV, aW int32
	var aX, aY, aZ, a0, a1, P, a2, a3, a4, Q, y, a5, X, a6, Y, a7 int32
	var Z, a8, aa, a9, ab, R, ba, ac, ad, u, v, ae, bb, af, e, D int32
	var s, bc, bd, be, bf, bg, bh, bi, bj, bk, bl, bm, bn, bo, bp, E int32
	var ag, ah, t, d, F, bq, br, bs, bt, bu, bv, bw, bx, by, bz, bA int32
	var bB, bC, bD, ai, aj, ak, z, al, bE, bF, am, an, G, ao, ap, bG int32
	var bH, bI, bJ, bK, bL, aq, ar, H, bM, S, bN, o, as, w, i, bO int32
	var bP, bQ, bR, bS, bT, bU, bV, T, bW, bX, p, at, au, av, U, bY int32
	var bZ, aw, b0, f, g, I, ax, ay, az, aA, aB, b, x, J, b1, b2 int32
	var b3, b4, b5, b6, b7, b8, b9, ca, cb, cc, cd, ce, aC, n, K, L int32
	var cf, cg, ch, ci, cj, ck, cl, cm, cn, co, cp, cq, cr, cs, aD, aE int32
	var aF, c, A, ct, cu, cv, cw, cx, cy, cz, cA, cB, cC, cD, cE, cF int32
	var cG, aG, aH, N, cH, aI, V, aJ, W, cI, h, q, r, aK, aL, j int32
	_ = ba
	if !(uint32(l1) < uint32(l2)) {
		return -4
	}
	k = l0 + 72
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(k+aM))))
	switch aN {
	case 0, 1, 8:
		goto k
	case 2:
		goto r
	case 3:
		goto s
	case 4:
		goto t
	case 5:
		goto u
	case 6:
		goto v
	case 7:
		goto w
	case 9:
		goto x
	case 10:
		goto y
	default:
	}
	o = l1 + 1
h:
	as = l2 - o
	if 1 <= as {
		goto z
	}
	au = o
A:
	*(*int32)(unsafe.Add(a, uint32(l3))) = au
B:
	j = 6
c:
	return j
l:
	ax = l + I
	ay = l2 - ax
	if ay < 1 {
		j = B
		goto c
	}
	az = l0 + 352
	aA = l0 + 356
	aB = l0 + 360
	b = ax
	x = 0
	J = ay
C:
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(k+b1))))
	switch b2 + -5 {
	case 0:
		goto D
	case 1:
		goto E
	case 2:
		goto F
	default:
		h = b
	case 4, 5, 16:
		goto G
	case 6:
		aI = b
		goto p
	case 12:
		V = b
		goto q
	case 17, 19, 20, 21, 22:
		q = x
		r = 1
		goto e
	case 18:
		goto H
	}
b:
	*(*int32)(unsafe.Add(a, uint32(l3))) = h
	return 0
a:
	*(*int32)(unsafe.Add(a, uint32(l3))) = f
	return g
f:
	*(*int32)(unsafe.Add(a, uint32(l3))) = l
	return 0
s:
	b0 = Fn8452(m, l0, l1+1, l2, l3)
	a = m.M
	return b0
x:
	av = 1
	U = l1 + av
	if av <= l2-U {
		goto I
	}
	return -3
y:
	*(*int32)(unsafe.Add(a, uint32(l3))) = l1 + 1
	return 7
t:
	aq = -5
	ar = 1
	H = l1 + ar
	if l2-H < ar {
		j = aq
		goto c
	}
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	if bM != 93 {
		o = H
		goto h
	}
	S = l1 + 2
	if l2-S < 1 {
		j = aq
		goto c
	}
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	if bN != 62 {
		o = H
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = S
	return 0
J:
	o = l1 + 2
	goto h
k:
	*(*int32)(unsafe.Add(a, uint32(l3))) = l1
	return 0
u:
	if 2 <= l2-l1 {
		goto K
	}
	return -2
v:
	if 3 <= l2-l1 {
		goto L
	}
	return -2
w:
	if 4 <= l2-l1 {
		goto M
	}
	return -2
r:
	O = 1
	B = -1
	l = l1 + O
	C = l2 - l
	if !(O <= C) {
		return -1
	}
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(k+aO))))
	switch aP + -5 {
	case 0:
		goto N
	case 1:
		goto O
	case 2:
		goto P
	default:
		goto f
	case 10:
		goto Q
	case 11:
		goto R
	case 12:
	case 17, 19:
		I = O
		goto l
	}
	af = 1
	e = l1 + 2
	D = l2 - e
	if af <= D {
		goto S
	}
	return -1
Q:
	bb = Fn8446(m, l0, l1+2, l2, l3)
	a = m.M
	return bb
R:
	P = l1 + 2
	if l2-P < 1 {
		j = -1
		goto c
	}
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(k+a2))))
	switch a3 + -20 {
	case 0:
		goto T
	default:
	case 7:
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = P
	return 0
P:
	if 4 <= uint32(C) {
		goto V
	}
	return -2
O:
	if 3 <= uint32(C) {
		goto W
	}
	return -2
N:
	if C == 1 {
		return -2
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(l0+352)))
	aR = m.T0[aQ].(func(*base.Module, int32, int32) int32)(m, l0, l)
	a = m.M
	if aR != 0 {
		goto f
	}
	aS = *(*int32)(unsafe.Add(a, uint32(l0+340)))
	aT = m.T0[aS].(func(*base.Module, int32, int32) int32)(m, l0, l)
	a = m.M
	if aT == 0 {
		goto f
	}
	I = 2
	goto l
W:
	aU = *(*int32)(unsafe.Add(a, uint32(l0+356)))
	aV = m.T0[aU].(func(*base.Module, int32, int32) int32)(m, l0, l)
	a = m.M
	if aV != 0 {
		goto f
	}
	aW = *(*int32)(unsafe.Add(a, uint32(l0+344)))
	aX = m.T0[aW].(func(*base.Module, int32, int32) int32)(m, l0, l)
	a = m.M
	if aX == 0 {
		goto f
	}
	I = 3
	goto l
V:
	aY = *(*int32)(unsafe.Add(a, uint32(l0+360)))
	aZ = m.T0[aY].(func(*base.Module, int32, int32) int32)(m, l0, l)
	a = m.M
	if aZ != 0 {
		goto f
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(l0+348)))
	a1 = m.T0[a0].(func(*base.Module, int32, int32) int32)(m, l0, l)
	a = m.M
	if a1 == 0 {
		goto f
	}
	I = 4
	goto l
T:
	Q = l1 + 3
	if l2-Q < 6 {
		ae = -1
		goto X
	}
	y = 0
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	if a5 == 67 {
		goto Y
	}
	u = Q
	v = y
i:
	*(*int32)(unsafe.Add(a, uint32(l3))) = u
	ae = v
X:
	return ae
U:
	a4 = Fn8450(m, l0, l1+3, l2, l3)
	a = m.M
	return a4
Y:
	X = l1 + 4
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	if a6 != 68 {
		u = X
		v = y
		goto i
	}
	Y = l1 + 5
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	if a7 != 65 {
		u = Y
		v = y
		goto i
	}
	Z = l1 + 6
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	if a8 != 84 {
		u = Z
		v = y
		goto i
	}
	aa = l1 + 7
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	if a9 != 65 {
		u = aa
		v = y
		goto i
	}
	ab = l1 + 8
	R = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	ba = base.B2i32(R == 91)
	if R == 91 {
		goto Z
	}
	ac = ab
aa:
	if R == 91 {
		goto ab
	}
	ad = 0
ac:
	u = ac
	v = ad
	goto i
Z:
	ac = l1 + 9
	goto aa
ab:
	ad = 8
	goto ac
S:
	s = 0
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(k+bc))))
	switch bd + -5 {
	case 0:
		goto ad
	case 1:
		goto ae
	case 2:
		goto af
	default:
		f = e
		g = s
		goto a
	case 17, 19:
		E = af
	}
o:
	ag = e + E
	ah = l2 - ag
	if 1 <= ah {
		goto ag
	}
	return -1
af:
	if 4 <= uint32(D) {
		goto ah
	}
	return -2
ae:
	if 3 <= uint32(D) {
		goto ai
	}
	return -2
ad:
	if D == 1 {
		return -2
	}
	be = *(*int32)(unsafe.Add(a, uint32(l0+352)))
	bf = m.T0[be].(func(*base.Module, int32, int32) int32)(m, l0, e)
	a = m.M
	if bf != 0 {
		f = e
		g = s
		goto a
	}
	bg = *(*int32)(unsafe.Add(a, uint32(l0+340)))
	bh = m.T0[bg].(func(*base.Module, int32, int32) int32)(m, l0, e)
	a = m.M
	if bh == 0 {
		f = e
		g = s
		goto a
	}
	E = 2
	goto o
ai:
	bi = *(*int32)(unsafe.Add(a, uint32(l0+356)))
	bj = m.T0[bi].(func(*base.Module, int32, int32) int32)(m, l0, e)
	a = m.M
	if bj != 0 {
		f = e
		g = s
		goto a
	}
	bk = *(*int32)(unsafe.Add(a, uint32(l0+344)))
	bl = m.T0[bk].(func(*base.Module, int32, int32) int32)(m, l0, e)
	a = m.M
	if bl == 0 {
		f = e
		g = s
		goto a
	}
	E = 3
	goto o
ah:
	bm = *(*int32)(unsafe.Add(a, uint32(l0+360)))
	bn = m.T0[bm].(func(*base.Module, int32, int32) int32)(m, l0, e)
	a = m.M
	if bn != 0 {
		f = e
		g = s
		goto a
	}
	bo = *(*int32)(unsafe.Add(a, uint32(l0+348)))
	bp = m.T0[bo].(func(*base.Module, int32, int32) int32)(m, l0, e)
	a = m.M
	if bp == 0 {
		f = e
		g = s
		goto a
	}
	E = 4
	goto o
ag:
	t = 0
	d = ag
	F = ah
aj:
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	br = int32(*(*uint8)(unsafe.Add(a, uint32(k+bq))))
	switch br + -5 {
	case 0:
		goto ak
	case 1:
		goto al
	case 2:
		goto am
	default:
		f = d
		g = t
		goto a
	case 4, 5, 16:
		goto an
	case 6:
		goto ao
	case 17, 18, 19, 20, 21, 22:
		G = 1
		goto m
	}
ap:
	return -1
m:
	ao = d + G
	ap = l2 - ao
	if 0 < ap {
		d = ao
		F = ap
		goto aj
	}
	goto ap
aq:
	f = z
	g = 0
	goto a
ao:
	*(*int32)(unsafe.Add(a, uint32(l3))) = d + 1
	return 5
an:
	ai = 1
	aj = d + ai
	ak = l2 - aj
	if ak < ai {
		j = -1
		goto c
	}
	z = aj
	al = ak
ar:
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(k+bE))))
	switch bF + -9 {
	case 0, 1, 12:
		goto as
	case 2:
		goto at
	default:
		goto aq
	}
am:
	if 4 <= uint32(F) {
		goto au
	}
	return -2
al:
	if 3 <= uint32(F) {
		goto av
	}
	return -2
ak:
	if F == 1 {
		return -2
	}
	bs = *(*int32)(unsafe.Add(a, uint32(l0+352)))
	bt = m.T0[bs].(func(*base.Module, int32, int32) int32)(m, l0, d)
	a = m.M
	if bt != 0 {
		f = d
		g = t
		goto a
	}
	bu = *(*int32)(unsafe.Add(a, uint32(l0+328)))
	bv = m.T0[bu].(func(*base.Module, int32, int32) int32)(m, l0, d)
	a = m.M
	if bv == 0 {
		f = d
		g = t
		goto a
	}
	G = 2
	goto m
av:
	bw = *(*int32)(unsafe.Add(a, uint32(l0+356)))
	bx = m.T0[bw].(func(*base.Module, int32, int32) int32)(m, l0, d)
	a = m.M
	if bx != 0 {
		f = d
		g = t
		goto a
	}
	by = *(*int32)(unsafe.Add(a, uint32(l0+332)))
	bz = m.T0[by].(func(*base.Module, int32, int32) int32)(m, l0, d)
	a = m.M
	if bz == 0 {
		f = d
		g = t
		goto a
	}
	G = 3
	goto m
au:
	bA = *(*int32)(unsafe.Add(a, uint32(l0+360)))
	bB = m.T0[bA].(func(*base.Module, int32, int32) int32)(m, l0, d)
	a = m.M
	if bB != 0 {
		f = d
		g = t
		goto a
	}
	bC = *(*int32)(unsafe.Add(a, uint32(l0+336)))
	bD = m.T0[bC].(func(*base.Module, int32, int32) int32)(m, l0, d)
	a = m.M
	if bD == 0 {
		f = d
		g = t
		goto a
	}
	G = 4
	goto m
as:
	am = -1
	an = al + am
	if 0 < an {
		z = z + 1
		al = an
		goto ar
	}
	j = am
	goto c
at:
	*(*int32)(unsafe.Add(a, uint32(l3))) = z + 1
	return 5
M:
	bG = *(*int32)(unsafe.Add(a, uint32(l0+360)))
	bH = m.T0[bG].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	if bH != 0 {
		goto k
	}
	o = l1 + 4
	goto h
L:
	bI = *(*int32)(unsafe.Add(a, uint32(l0+356)))
	bJ = m.T0[bI].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	if bJ != 0 {
		goto k
	}
	o = l1 + 3
	goto h
K:
	bK = *(*int32)(unsafe.Add(a, uint32(l0+352)))
	bL = m.T0[bK].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	if bL == 0 {
		goto J
	}
	goto k
d:
	*(*int32)(unsafe.Add(a, uint32(l3))) = i
	goto B
z:
	w = as
	i = o
aw:
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(k+bO))))
	switch bP {
	case 0, 1, 2, 3, 8, 9, 10:
		goto d
	case 4:
		goto ax
	case 5:
		goto ay
	case 6:
		goto az
	case 7:
		goto aA
	default:
	}
	p = i + 1
j:
	at = l2 - p
	if 0 < at {
		w = at
		i = p
		goto aw
	}
	au = p
	goto A
ax:
	if w == 1 {
		goto d
	}
	T = i + 1
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	if bW != 93 {
		p = T
		goto j
	}
	if uint32(w) < 3 {
		goto d
	}
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(i+2))))
	if bX != 62 {
		p = T
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = i + 2
	return 0
aA:
	if uint32(w) < 4 {
		goto d
	}
	bU = *(*int32)(unsafe.Add(a, uint32(l0+360)))
	bV = m.T0[bU].(func(*base.Module, int32, int32) int32)(m, l0, i)
	a = m.M
	if bV != 0 {
		goto d
	}
	p = i + 4
	goto j
az:
	if uint32(w) < 3 {
		goto d
	}
	bS = *(*int32)(unsafe.Add(a, uint32(l0+356)))
	bT = m.T0[bS].(func(*base.Module, int32, int32) int32)(m, l0, i)
	a = m.M
	if bT != 0 {
		goto d
	}
	p = i + 3
	goto j
ay:
	if w == 1 {
		goto d
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(l0+352)))
	bR = m.T0[bQ].(func(*base.Module, int32, int32) int32)(m, l0, i)
	a = m.M
	if bR != 0 {
		goto d
	}
	p = i + 2
	goto j
I:
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(k+bY))))
	if bZ == 10 {
		goto aB
	}
	aw = U
aC:
	*(*int32)(unsafe.Add(a, uint32(l3))) = aw
	return 7
aB:
	aw = l1 + 2
	goto aC
aD:
	j = B
	goto c
e:
	aK = b + r
	aL = l2 - aK
	if 0 < aL {
		b = aK
		x = q
		J = aL
		goto C
	}
	goto aD
q:
	aJ = 1
	W = V + aJ
	if l2-W < aJ {
		j = -1
		goto c
	}
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	if cI == 62 {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = W
	return 0
p:
	*(*int32)(unsafe.Add(a, uint32(l3))) = aI + 1
	return 2
G:
	aD = 1
	aE = b + aD
	aF = l2 - aE
	if aF < aD {
		j = B
		goto c
	}
	c = aE
	A = aF
aF:
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(k+ct))))
	switch cu + -5 {
	case 0:
		goto aG
	case 1:
		goto aH
	case 2:
		goto aI
	default:
		h = c
		goto b
	case 4, 5, 16:
		goto aJ
	case 6:
		aI = c
		goto p
	case 12:
		V = c
		goto q
	case 17, 19:
		goto aK
	}
H:
	if x != 0 {
		h = b
		goto b
	}
	aC = 1
	n = b + aC
	K = l2 - n
	if K < aC {
		j = B
		goto c
	}
	L = 1
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(k+cf))))
	switch cg + -5 {
	case 0:
		goto aL
	case 1:
		goto aM
	case 2:
		goto aN
	default:
	case 17, 19:
		q = L
		r = 2
		goto e
	}
g:
	*(*int32)(unsafe.Add(a, uint32(l3))) = n
	return 0
F:
	if 4 <= uint32(J) {
		goto aO
	}
	return -2
E:
	if 3 <= uint32(J) {
		goto aP
	}
	return -2
D:
	if J == 1 {
		return -2
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(az)))
	b4 = m.T0[b3].(func(*base.Module, int32, int32) int32)(m, l0, b)
	a = m.M
	if b4 != 0 {
		h = b
		goto b
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(l0+328)))
	b6 = m.T0[b5].(func(*base.Module, int32, int32) int32)(m, l0, b)
	a = m.M
	if b6 == 0 {
		h = b
		goto b
	}
	q = x
	r = 2
	goto e
aP:
	b7 = *(*int32)(unsafe.Add(a, uint32(aA)))
	b8 = m.T0[b7].(func(*base.Module, int32, int32) int32)(m, l0, b)
	a = m.M
	if b8 != 0 {
		h = b
		goto b
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(l0+332)))
	ca = m.T0[b9].(func(*base.Module, int32, int32) int32)(m, l0, b)
	a = m.M
	if ca == 0 {
		h = b
		goto b
	}
	q = x
	r = 3
	goto e
aO:
	cb = *(*int32)(unsafe.Add(a, uint32(aB)))
	cc = m.T0[cb].(func(*base.Module, int32, int32) int32)(m, l0, b)
	a = m.M
	if cc != 0 {
		h = b
		goto b
	}
	cd = *(*int32)(unsafe.Add(a, uint32(l0+336)))
	ce = m.T0[cd].(func(*base.Module, int32, int32) int32)(m, l0, b)
	a = m.M
	if ce == 0 {
		h = b
		goto b
	}
	q = x
	r = 4
	goto e
aN:
	if 4 <= uint32(K) {
		goto aQ
	}
	return -2
aM:
	if 3 <= uint32(K) {
		goto aR
	}
	return -2
aL:
	if K == 1 {
		return -2
	}
	ch = *(*int32)(unsafe.Add(a, uint32(az)))
	ci = m.T0[ch].(func(*base.Module, int32, int32) int32)(m, l0, n)
	a = m.M
	if ci != 0 {
		goto g
	}
	cj = *(*int32)(unsafe.Add(a, uint32(l0+340)))
	ck = m.T0[cj].(func(*base.Module, int32, int32) int32)(m, l0, n)
	a = m.M
	if ck == 0 {
		goto g
	}
	q = L
	r = 3
	goto e
aR:
	cl = *(*int32)(unsafe.Add(a, uint32(aA)))
	cm = m.T0[cl].(func(*base.Module, int32, int32) int32)(m, l0, n)
	a = m.M
	if cm != 0 {
		goto g
	}
	cn = *(*int32)(unsafe.Add(a, uint32(l0+344)))
	co = m.T0[cn].(func(*base.Module, int32, int32) int32)(m, l0, n)
	a = m.M
	if co == 0 {
		goto g
	}
	q = L
	r = 4
	goto e
aQ:
	cp = *(*int32)(unsafe.Add(a, uint32(aB)))
	cq = m.T0[cp].(func(*base.Module, int32, int32) int32)(m, l0, n)
	a = m.M
	if cq != 0 {
		goto g
	}
	cr = *(*int32)(unsafe.Add(a, uint32(l0+348)))
	cs = m.T0[cr].(func(*base.Module, int32, int32) int32)(m, l0, n)
	a = m.M
	if cs == 0 {
		goto g
	}
	q = L
	r = 5
	goto e
n:
	cH = Fn8453(m, l0, c+N+-1, l2, l3)
	a = m.M
	return cH
aK:
	N = 2
	goto n
aJ:
	aG = -1
	aH = A + aG
	if 0 < aH {
		c = c + 1
		A = aH
		goto aF
	}
	j = aG
	goto c
aI:
	if 4 <= uint32(A) {
		goto aS
	}
	return -2
aH:
	if 3 <= uint32(A) {
		goto aT
	}
	return -2
aG:
	if A == 1 {
		return -2
	}
	cv = *(*int32)(unsafe.Add(a, uint32(l0+352)))
	cw = m.T0[cv].(func(*base.Module, int32, int32) int32)(m, l0, c)
	a = m.M
	if cw != 0 {
		h = c
		goto b
	}
	cx = *(*int32)(unsafe.Add(a, uint32(l0+340)))
	cy = m.T0[cx].(func(*base.Module, int32, int32) int32)(m, l0, c)
	a = m.M
	if cy == 0 {
		h = c
		goto b
	}
	N = 3
	goto n
aT:
	cz = *(*int32)(unsafe.Add(a, uint32(l0+356)))
	cA = m.T0[cz].(func(*base.Module, int32, int32) int32)(m, l0, c)
	a = m.M
	if cA != 0 {
		h = c
		goto b
	}
	cB = *(*int32)(unsafe.Add(a, uint32(l0+344)))
	cC = m.T0[cB].(func(*base.Module, int32, int32) int32)(m, l0, c)
	a = m.M
	if cC == 0 {
		h = c
		goto b
	}
	N = 4
	goto n
aS:
	cD = *(*int32)(unsafe.Add(a, uint32(l0+360)))
	cE = m.T0[cD].(func(*base.Module, int32, int32) int32)(m, l0, c)
	a = m.M
	if cE != 0 {
		h = c
		goto b
	}
	cF = *(*int32)(unsafe.Add(a, uint32(l0+348)))
	cG = m.T0[cF].(func(*base.Module, int32, int32) int32)(m, l0, c)
	a = m.M
	if cG == 0 {
		h = c
		goto b
	}
	N = 5
	goto n
aE:
	*(*int32)(unsafe.Add(a, uint32(l3))) = V + 2
	return 4
}
func Fn8764(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var bF, bG, b, bH, bI, ab, bJ, bK, r, ac, ad, bL, bM, bN, bO, ae int32
	var bP, bQ, d, bR, bS, af, z, bT, bU, bV, bW, u, ag, ah, bX, bY int32
	var bZ, b0, A, ai, b1, aj, e, b2, ak, v, B, al, C, b3, b4, am int32
	var an, D, ao, ap, aq, b5, k, b6, ar, b7, b8, h, as, at, b9, au int32
	var ca, av, cb, aw, cc, ax, cd, ce, T, ay, U, cf, E, F, cg, ch int32
	var az, n, aA, aB, aC, aD, aE, V, aF, ci, aG, cj, s, ck, cl, cm int32
	var cn, G, co, cp, cq, cr, o, H, f, I, J, aH, W, aI, cs, X int32
	var ct, cu, c, aJ, i, aK, cv, cw, cx, aL, cy, cz, t, aM, aN, cA int32
	var cB, cC, cD, aO, cE, j, cF, cG, aP, K, cH, cI, cJ, cK, w, aQ int32
	var aR, cL, cM, cN, cO, L, aS, cP, aT, g, cQ, x, N, aU, cR, aV int32
	var aW, aX, aY, aZ, a0, cS, a1, cT, cU, cV, a2, a3, O, a4, cW, l int32
	var cX, Y, P, cY, cZ, c0, y, Q, a5, a6, a7, a8, a9, ba, bb, c1 int32
	var c2, c3, bc, bd, be, bf, c4, Z, bg, bh, c5, c6, c7, c8, bi, bj int32
	var bk, bl, bm, R, S, bn, bo, bp, bq, br, bs, bt, bu, c9, da, db int32
	var bv, dc, dd, p, de, aa, bw, bx, by, bz, bA, bB, df, q, dg, bC int32
	var bD int32
	var dh, di, dj, dk, dl, dm, dn, do, dp, dq, dr, ds, dt, du, dv, dw int64
	var dx, dy, dz, dA, dB, dC, dD, dE, dF, dG, bE, dH, dI, dJ, dK, dL int64
	var dM, dN, dO, dP, dQ, dR, dS, dT, dU, dV, dW, dX, dY, dZ, d0, d1 int64
	var d2, d3, d4, d5, d6, d7, d8, d9, ea int64
	_, _, _ = bF, cp, cv
	bF = 0
	bG = m.G0
	b = bG - 272
	m.G0 = b
	dh = *(*int64)(unsafe.Add(a, _consts[85]))
	*(*int64)(unsafe.Add(a, uint32(b)+228)) = dh
	bH = *(*int32)(unsafe.Add(a, _consts[86]))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = b + 271
	if bH == 2 {
		ae = 20507380
		goto E
	}
	bI = 20507376
	ab = b + 224
	bJ = 0
	bK = m.G0
	r = bK - 32
	m.G0 = r
	ac = *(*int32)(unsafe.Add(a, _consts[87]))
	*(*int32)(unsafe.Add(a, _consts[87])) = bJ
	ad = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+24)) = ad
	*(*int32)(unsafe.Add(a, uint32(r)+20)) = ac
	bL = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = bL
	di = *(*int64)(unsafe.Add(a, uint32(ab)))
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = di
	bM = *(*int32)(unsafe.Add(a, _consts[86]))
	if bM != 2 {
		goto F
	}
	Fn4273(m, ad)
	a = m.M
	bN = 0
	*(*int32)(unsafe.Add(a, _consts[87])) = ac
	bO = int32(*(*uint8)(unsafe.Add(a, _consts[88])))
	if bO == bN {
		goto j
	}
	Fn8563(m)
	a = m.M
j:
	m.G0 = r + 32
	ae = 20507380
E:
	bP = *(*int32)(unsafe.Add(a, uint32(l1)))
	bQ = *(*int32)(unsafe.Add(a, uint32(ae)))
	d = Fn2167(m, bP, bQ)
	a = m.M
	if d != 0 {
		goto G
	}
	bR = 0
	bS = *(*int32)(unsafe.Add(a, _consts[70]))
	af = bS + 88
	z = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(af))) = bR
	if z == 0 {
		goto H
	}
	bT = *(*int32)(unsafe.Add(a, uint32(z)+4))
	bU = *(*int32)(unsafe.Add(a, _consts[89]))
	if bU == 2 {
		goto I
	}
	bV = 0
	bW = m.G0
	u = bW - 16
	m.G0 = u
	ag = *(*int32)(unsafe.Add(a, _consts[87]))
	*(*int32)(unsafe.Add(a, _consts[87])) = bV
	ah = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = ah
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = ag
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = b + 271
	bX = *(*int32)(unsafe.Add(a, _consts[89]))
	if bX != 2 {
		goto J
	}
	Fn4273(m, ah)
	a = m.M
	bY = 0
	*(*int32)(unsafe.Add(a, _consts[87])) = ag
	bZ = int32(*(*uint8)(unsafe.Add(a, _consts[88])))
	if bZ == bY {
		goto k
	}
	Fn8563(m)
	a = m.M
k:
	m.G0 = u + 16
I:
	b0 = *(*int32)(unsafe.Add(a, _consts[90]))
	if bT == b0 {
		goto K
	}
	A = b + 8
	ai = 0
	b1 = m.G0
	aj = 48
	e = b1 - aj
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = z
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+8)) = uint8(ai)
	*(*uint8)(unsafe.Add(a, uint32(e)+36)) = uint8(ai)
	b2 = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+47)) = uint8(b2)
	Fn11411(m, e+36, e+47)
	a = m.M
	dj = *(*int64)(unsafe.Add(a, uint32(e)+32))
	*(*int64)(unsafe.Add(a, uint32(A)+24)) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(e)+24))
	*(*int64)(unsafe.Add(a, uint32(A)+16)) = dk
	dl = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(A)+8)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(A))) = dm
	m.G0 = e + aj
L:
	C = b + 8
	dn = *(*int64)(unsafe.Add(a, uint32(C)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = dn
	do = *(*int64)(unsafe.Add(a, uint32(C)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = do
	dp = *(*int64)(unsafe.Add(a, uint32(C)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = dp
	dq = *(*int64)(unsafe.Add(a, uint32(C)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dq
e:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
a:
	m.G0 = b + 272
	return
F:
	Fn8670(m, bI, r+8)
	a = m.M
	goto j
l:
	Fn2144(m, d)
	a = m.M
	goto a
M:
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = d7
	d8 = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = d8
	d9 = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = d9
	ea = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ea
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	bC = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bC {
		goto a
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bD
	if bD != 0 {
		goto a
	}
	goto l
f:
	df = m.G0
	q = df - 32
	m.G0 = q
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = 81
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = 19590536
	dg = 1
	*(*uint16)(unsafe.Add(a, uint32(q)+28)) = uint16(dg)
	*(*int32)(unsafe.Add(a, uint32(q)+24)) = 19590576
	*(*int32)(unsafe.Add(a, uint32(q)+20)) = q + 12
	Fn11145(m, q+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bA = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bA {
		goto a
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bB
	if bB != 0 {
		goto a
	}
	goto l
d:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+44))
	bw = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < bw {
		goto m
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = bx
	if bx != 0 {
		goto m
	}
	Fn2144(m, aa)
	a = m.M
m:
	by = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < by {
		goto c
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bz
	if bz != 0 {
		goto c
	}
	Fn2144(m, s)
	a = m.M
	goto c
N:
	Fn8570(m, K)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
O:
	dd = m.G0
	p = dd - 32
	m.G0 = p
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = 81
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = 19590479
	de = 1
	*(*uint16)(unsafe.Add(a, uint32(p)+28)) = uint16(de)
	*(*int32)(unsafe.Add(a, uint32(p)+24)) = 19590520
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = p + 12
	Fn11145(m, p+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
P:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	Fn11121(m, 8, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
K:
	Fn8570(m, z)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
R:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = 6
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = 19598768
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 11
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 19598757
	b5 = *(*int32)(unsafe.Add(a, _consts[91]))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = b + 192
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = b + 44
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = b + 271
	if b5 != 2 {
		goto S
	}
	T = 20539524
T:
	ay = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ay {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ay + 1
U:
	U = *(*int32)(unsafe.Add(a, uint32(d)+8))
	cf = 0
	E = *(*int32)(unsafe.Add(a, _consts[77]))
	F = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[92])))
	if F == cf {
		goto V
	}
	cg = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[92]))) = cg
	ch = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[93]))) = ch + -1
	Fn2197(m, F)
	a = m.M
	n = F
W:
	aA = 0
	aB = *(*int32)(unsafe.Add(a, _consts[77]))
	aC = *(*int32)(unsafe.Add(a, uint32(aB+3836)))
	aD = aC + 4
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	V = n + -8
	*(*int32)(unsafe.Add(a, uint32(aE))) = V
	aF = n + -4
	ci = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aE | ci&3
	*(*int32)(unsafe.Add(a, uint32(n+28))) = aA
	*(*int32)(unsafe.Add(a, uint32(n+24))) = 20193444
	*(*int64)(unsafe.Add(a, uint32(n+16))) = 0
	*(*int32)(unsafe.Add(a, uint32(n+8))) = aA
	aG = aB + 3824
	cj = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = cj + 1
	*(*int32)(unsafe.Add(a, uint32(V))) = aC
	*(*int32)(unsafe.Add(a, uint32(aD))) = V
	s = n
X:
	if s == 0 {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = s
	ck = int32(*(*uint8)(unsafe.Add(a, _consts[94])))
	if ck == 3 {
		goto n
	}
	cl = int32(*(*uint8)(unsafe.Add(a, _consts[94])))
	switch cl {
	default:
	case 2:
		goto Y
	case 3:
		goto n
	}
	cm = 0
	cn = 2
	*(*uint8)(unsafe.Add(a, _consts[94])) = uint8(cn)
	G = Fn12722(m, 112)
	a = m.M
	if G == cm {
		goto Z
	}
	co = 32
	*(*uint8)(unsafe.Add(a, uint32(G)+8)) = uint8(co)
	*(*int64)(unsafe.Add(a, uint32(G))) = 4294967297
	cp = 0
	cq = 3
	*(*uint8)(unsafe.Add(a, _consts[94])) = uint8(cq)
	*(*int32)(unsafe.Add(a, _consts[95])) = G
n:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = d
	cr = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if U != cr {
		goto f
	}
	o = b + 84
	H = b + 160
	f = b + 120
	I = b + 232
	J = b + 124
	aH = l1
	W = d
	aI = T
o:
	cs = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if cs == -1 {
		goto O
	}
	X = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = X
	ct = Fn1785(m, W, b+48, b+112, b+224, X)
	a = m.M
	if ct == 0 {
		goto aa
	}
	cu = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cu + -1
	c = *(*int32)(unsafe.Add(a, uint32(b)+112))
	aJ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aJ {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aJ + 1
ab:
	i = *(*int32)(unsafe.Add(a, uint32(b)+224))
	aK = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aK {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = aK + 1
ac:
	cv = 0
	dx = *(*int64)(unsafe.Add(a, _consts[96]))
	*(*int64)(unsafe.Add(a, uint32(b)+228)) = dx
	cw = *(*int32)(unsafe.Add(a, _consts[97]))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = b + 271
	if cw == 2 {
		aO = 20504028
		goto ad
	}
	cx = 20504024
	aL = b + 224
	cy = 0
	cz = m.G0
	t = cz - 32
	m.G0 = t
	aM = *(*int32)(unsafe.Add(a, _consts[87]))
	*(*int32)(unsafe.Add(a, _consts[87])) = cy
	aN = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+24)) = aN
	*(*int32)(unsafe.Add(a, uint32(t)+20)) = aM
	cA = *(*int32)(unsafe.Add(a, uint32(aL)+8))
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = cA
	dy = *(*int64)(unsafe.Add(a, uint32(aL)))
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = dy
	cB = *(*int32)(unsafe.Add(a, _consts[97]))
	if cB != 2 {
		goto ae
	}
	Fn4273(m, aN)
	a = m.M
	cC = 0
	*(*int32)(unsafe.Add(a, _consts[87])) = aM
	cD = int32(*(*uint8)(unsafe.Add(a, _consts[88])))
	if cD == cC {
		goto p
	}
	Fn8563(m)
	a = m.M
p:
	m.G0 = t + 32
	aO = 20504028
ad:
	cE = *(*int32)(unsafe.Add(a, uint32(aO)))
	j = Fn2167(m, i, cE)
	a = m.M
	if j != 0 {
		goto af
	}
	cF = 0
	cG = *(*int32)(unsafe.Add(a, _consts[70]))
	aP = cG + 88
	K = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = cF
	if K == 0 {
		goto ag
	}
	cH = *(*int32)(unsafe.Add(a, uint32(K)+4))
	cI = *(*int32)(unsafe.Add(a, _consts[89]))
	if cI == 2 {
		goto ah
	}
	cJ = 0
	cK = m.G0
	w = cK - 16
	m.G0 = w
	aQ = *(*int32)(unsafe.Add(a, _consts[87]))
	*(*int32)(unsafe.Add(a, _consts[87])) = cJ
	aR = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = aR
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = aQ
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = b + 271
	cL = *(*int32)(unsafe.Add(a, _consts[89]))
	if cL != 2 {
		goto ai
	}
	Fn4273(m, aR)
	a = m.M
	cM = 0
	*(*int32)(unsafe.Add(a, _consts[87])) = aQ
	cN = int32(*(*uint8)(unsafe.Add(a, _consts[88])))
	if cN == cM {
		goto q
	}
	Fn8563(m)
	a = m.M
q:
	m.G0 = w + 16
ah:
	cO = *(*int32)(unsafe.Add(a, _consts[90]))
	if cH == cO {
		goto N
	}
	L = b + 160
	aS = 0
	cP = m.G0
	aT = 48
	g = cP - aT
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = K
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(g)+8)) = uint8(aS)
	*(*uint8)(unsafe.Add(a, uint32(g)+36)) = uint8(aS)
	cQ = 1
	*(*uint8)(unsafe.Add(a, uint32(g)+47)) = uint8(cQ)
	Fn11411(m, g+36, g+47)
	a = m.M
	dz = *(*int64)(unsafe.Add(a, uint32(g)+32))
	*(*int64)(unsafe.Add(a, uint32(L)+24)) = dz
	dA = *(*int64)(unsafe.Add(a, uint32(g)+24))
	*(*int64)(unsafe.Add(a, uint32(L)+16)) = dA
	dB = *(*int64)(unsafe.Add(a, uint32(g)+16))
	*(*int64)(unsafe.Add(a, uint32(L)+8)) = dB
	dC = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(L))) = dC
	m.G0 = g + aT
aj:
	dD = *(*int64)(unsafe.Add(a, uint32(H)+24))
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = dD
	dE = *(*int64)(unsafe.Add(a, uint32(H)+16))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = dE
	dF = *(*int64)(unsafe.Add(a, uint32(H)+8))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = dF
	dG = *(*int64)(unsafe.Add(a, uint32(H)))
	*(*int64)(unsafe.Add(a, uint32(f))) = dG
g:
	a8 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < a8 {
		goto r
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = a9
	if a9 != 0 {
		goto r
	}
	Fn2144(m, i)
	a = m.M
r:
	ba = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ba {
		goto s
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bb
	if bb != 0 {
		goto s
	}
	Fn2144(m, c)
	a = m.M
s:
	dQ = *(*int64)(unsafe.Add(a, uint32(J)))
	*(*int64)(unsafe.Add(a, uint32(o))) = dQ
	dR = *(*int64)(unsafe.Add(a, uint32(J)+8))
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = dR
	dS = *(*int64)(unsafe.Add(a, uint32(J)+16))
	*(*int64)(unsafe.Add(a, uint32(o)+16)) = dS
	c1 = *(*int32)(unsafe.Add(a, uint32(J)+24))
	*(*int32)(unsafe.Add(a, uint32(o)+24)) = c1
	c2 = *(*int32)(unsafe.Add(a, uint32(b)+120))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = c2
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	c3 = *(*int32)(unsafe.Add(a, uint32(o)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = c3
	dT = *(*int64)(unsafe.Add(a, uint32(o)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = dT
	dU = *(*int64)(unsafe.Add(a, uint32(o)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = dU
	dV = *(*int64)(unsafe.Add(a, uint32(o)))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = dV
	goto d
G:
	b3 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(b3)+87)))
	if b4&32 != 0 {
		goto R
	}
	am = *(*int32)(unsafe.Add(a, _consts[98]))
	if 1073741824 <= am {
		goto ak
	}
	*(*int32)(unsafe.Add(a, _consts[98])) = am + 1
ak:
	an = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < an {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = an + 1
al:
	D = Fn12723(m, 8)
	a = m.M
	if D == 0 {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = 20190240
	*(*int32)(unsafe.Add(a, uint32(D))) = d
	ao = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(ao)
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 19765972
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = D
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(ao)
	ap = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ap {
		goto e
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aq
	if aq != 0 {
		goto e
	}
	Fn2144(m, d)
	a = m.M
	goto e
H:
	ak = 8
	v = b + ak
	B = Fn12722(m, ak)
	a = m.M
	if B != 0 {
		goto am
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
J:
	Fn11406(m, u+4)
	a = m.M
	goto k
am:
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(B))) = 19765396
	al = 0
	*(*uint8)(unsafe.Add(a, uint32(v)+28)) = uint8(al)
	*(*int32)(unsafe.Add(a, uint32(v)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(v)+20)) = B
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(v)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(v))) = uint8(al)
	goto L
S:
	k = b + 224
	b6 = 20539520
	ar = b + 112
	b7 = 0
	b8 = m.G0
	h = b8 - 64
	m.G0 = h
	as = *(*int32)(unsafe.Add(a, _consts[87]))
	*(*int32)(unsafe.Add(a, _consts[87])) = b7
	at = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = at
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = as
	dr = *(*int64)(unsafe.Add(a, uint32(ar)))
	*(*int64)(unsafe.Add(a, uint32(h))) = dr
	b9 = *(*int32)(unsafe.Add(a, uint32(ar)+8))
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = b9
	au = 20539524
	ca = *(*int32)(unsafe.Add(a, _consts[91]))
	if ca != 2 {
		goto an
	}
	av = 0
	*(*int32)(unsafe.Add(a, uint32(k))) = av
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = au
	Fn4273(m, at)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[87])) = as
	cb = int32(*(*uint8)(unsafe.Add(a, _consts[88])))
	if cb == av {
		goto h
	}
	Fn8563(m)
	a = m.M
h:
	m.G0 = h + 64
	cd = *(*int32)(unsafe.Add(a, uint32(b)+224))
	if cd != 0 {
		goto M
	}
	ce = *(*int32)(unsafe.Add(a, uint32(b)+228))
	T = ce
	goto T
an:
	Fn8982(m, h+24, b6, h)
	a = m.M
	ds = *(*int64)(unsafe.Add(a, uint32(h)+24))
	if ds == 1 {
		dt = *(*int64)(unsafe.Add(a, uint32(h)+56))
		*(*int64)(unsafe.Add(a, uint32(k)+32)) = dt
		du = *(*int64)(unsafe.Add(a, uint32(h)+48))
		*(*int64)(unsafe.Add(a, uint32(k)+24)) = du
		dv = *(*int64)(unsafe.Add(a, uint32(h)+40))
		*(*int64)(unsafe.Add(a, uint32(k)+16)) = dv
		dw = *(*int64)(unsafe.Add(a, uint32(h)+32))
		*(*int64)(unsafe.Add(a, uint32(k)+8)) = dw
		*(*int32)(unsafe.Add(a, uint32(k))) = 1
		goto h
	}
	aw = 0
	*(*int32)(unsafe.Add(a, uint32(k))) = aw
	cc = *(*int32)(unsafe.Add(a, _consts[99]))
	if cc != 0 {
		goto ao
	}
	ax = aw
ap:
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = ax
	goto h
ao:
	ax = au
	goto ap
V:
	az = Fn4220(m, 20190240)
	a = m.M
	if az != 0 {
		n = az
		goto W
	}
	Fn1777(m, 20193444)
	a = m.M
	s = 0
	goto X
Y:
	Fn8594(m, 19763090, 113, 19764604)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	Fn8571(m, 8, 112)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	br = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < br {
		goto t
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bs
	if bs != 0 {
		goto t
	}
	Fn2144(m, l)
	a = m.M
t:
	bt = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bt {
		goto u
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bu
	if bu != 0 {
		goto u
	}
	Fn2144(m, c)
	a = m.M
u:
	c9 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	da = *(*int32)(unsafe.Add(a, uint32(b)+60))
	db = *(*int32)(unsafe.Add(a, uint32(b)+52))
	bv = *(*int32)(unsafe.Add(a, uint32(b)+44))
	dc = *(*int32)(unsafe.Add(a, uint32(bv)+8))
	if db == dc {
		aH = c9
		W = bv
		aI = da
		goto o
	}
	goto f
aq:
	R = *(*int32)(unsafe.Add(a, uint32(l2)+164))
	S = *(*int32)(unsafe.Add(a, uint32(l2)+160))
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l2)+160)) = d6
	if S == 0 {
		goto i
	}
	bn = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bn {
		goto i
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bo
	if bo != 0 {
		goto i
	}
	Fn2144(m, S)
	a = m.M
i:
	if R == 0 {
		goto b
	}
	bp = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bp {
		goto b
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bq
	if bq != 0 {
		goto b
	}
	Fn2144(m, R)
	a = m.M
	goto b
v:
	bj = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bj {
		goto w
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bk
	if bk != 0 {
		goto w
	}
	Fn2144(m, l)
	a = m.M
w:
	bl = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bl {
		goto d
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bm
	if bm != 0 {
		goto d
	}
	Fn2144(m, c)
	a = m.M
	goto d
ar:
	c5 = *(*int32)(unsafe.Add(a, uint32(b)+228))
	if c5 != 1 {
		goto b
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(b)+232))
	d0 = *(*int64)(unsafe.Add(a, uint32(l2)+160))
	c7 = *(*int32)(unsafe.Add(a, uint32(b)+236))
	*(*int32)(unsafe.Add(a, uint32(l2)+164)) = c7
	*(*int32)(unsafe.Add(a, uint32(l2)+160)) = c6
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 4642
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = l2
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = d0
	c8 = *(*int32)(unsafe.Add(a, _consts[95]))
	bi = c8 + 8
	Fn8832(m, b+224, b+40, b+68, bi, b+192, bi, l2)
	a = m.M
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+224))
	if d1 != 1 {
		goto aq
	}
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = d2
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = d3
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = d4
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = d5
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	Fn8743(m, b+112)
	a = m.M
	goto v
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 2
	Fn8831(m, b+72)
	a = m.M
	Z = *(*int32)(unsafe.Add(a, uint32(b)+44))
	bg = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < bg {
		goto x
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = bh
	if bh != 0 {
		goto x
	}
	Fn2144(m, Z)
	a = m.M
x:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = s
	goto c
ae:
	Fn8670(m, cx, t+8)
	a = m.M
	goto p
as:
	bc = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bc {
		goto y
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bd
	if bd != 0 {
		goto y
	}
	Fn2144(m, j)
	a = m.M
y:
	be = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < be {
		goto z
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bf
	if bf != 0 {
		goto z
	}
	Fn2144(m, i)
	a = m.M
z:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = l
	Fn8830(m, b+224, b+68, l2)
	a = m.M
	c4 = *(*int32)(unsafe.Add(a, uint32(b)+224))
	if c4 != 1 {
		goto ar
	}
	dW = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = dW
	dX = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = dX
	dY = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = dY
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dZ
	goto v
af:
	cR = *(*int32)(unsafe.Add(a, uint32(aI)))
	if j == cR {
		goto at
	}
	aV = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aV {
		goto A
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aW
	if aW != 0 {
		goto A
	}
	Fn2144(m, j)
	a = m.M
A:
	aX = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aX {
		goto B
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aY
	if aY != 0 {
		goto B
	}
	Fn2144(m, i)
	a = m.M
B:
	aZ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aZ {
		goto C
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a0
	if a0 != 0 {
		goto C
	}
	Fn2144(m, c)
	a = m.M
C:
	cS = *(*int32)(unsafe.Add(a, uint32(b)+52))
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	cT = *(*int32)(unsafe.Add(a, uint32(a1)+8))
	if cS == cT {
		W = a1
		goto o
	}
	goto f
ag:
	x = b + 160
	N = Fn12722(m, 8)
	a = m.M
	if N != 0 {
		goto au
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ai:
	Fn11406(m, w+4)
	a = m.M
	goto q
au:
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(N))) = 19765396
	aU = 0
	*(*uint8)(unsafe.Add(a, uint32(x)+28)) = uint8(aU)
	*(*int32)(unsafe.Add(a, uint32(x)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(x)+20)) = N
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(x)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(x))) = uint8(aU)
	goto aj
at:
	cU = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(cU)+87)))
	if cV&16 != 0 {
		goto av
	}
	a2 = *(*int32)(unsafe.Add(a, _consts[68]))
	if 1073741823 < a2 {
		goto aw
	}
	*(*int32)(unsafe.Add(a, _consts[68])) = a2 + 1
aw:
	a3 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a3 {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = a3 + 1
ax:
	O = Fn12722(m, 8)
	a = m.M
	if O != 0 {
		goto ay
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
D:
	a6 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < a6 {
		goto g
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = a7
	if a7 != 0 {
		goto g
	}
	Fn2144(m, j)
	a = m.M
	goto g
av:
	cW = *(*int32)(unsafe.Add(a, uint32(aH)))
	l = Fn2167(m, cW, c)
	a = m.M
	if l != 0 {
		goto as
	}
	cX = m.G0
	Y = cX - 16
	m.G0 = Y
	P = Fn4125(m)
	a = m.M
	if P == 0 {
		bE = 0
		goto az
	}
	cY = *(*int32)(unsafe.Add(a, uint32(P)+4))
	cZ = *(*int32)(unsafe.Add(a, _consts[89]))
	if cZ == 2 {
		goto aA
	}
	Fn8564(m, Y+15)
	a = m.M
aA:
	c0 = *(*int32)(unsafe.Add(a, _consts[90]))
	if cY == c0 {
		goto aB
	}
	Fn8565(m, b+232, P)
	a = m.M
	bE = 1
az:
	*(*int64)(unsafe.Add(a, uint32(b+224))) = bE
	m.G0 = Y + 16
	dH = *(*int64)(unsafe.Add(a, uint32(b)+224))
	if dH != 1 {
		goto aC
	}
	dI = *(*int64)(unsafe.Add(a, uint32(I)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = dI
	dJ = *(*int64)(unsafe.Add(a, uint32(I)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = dJ
	dK = *(*int64)(unsafe.Add(a, uint32(I)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = dK
	dL = *(*int64)(unsafe.Add(a, uint32(I)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = dL
aD:
	dM = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = dM
	dN = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = dN
	dO = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = dO
	dP = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(f))) = dP
	goto D
ay:
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = 20225472
	*(*int32)(unsafe.Add(a, uint32(O))) = c
	a4 = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+28)) = uint8(a4)
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = 19765972
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = O
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(a4)
	goto D
aB:
	Fn8570(m, P)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aC:
	y = b + 192
	Q = Fn12722(m, 8)
	a = m.M
	if Q != 0 {
		goto aE
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aF:
	goto aD
aE:
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(Q))) = 19765396
	a5 = 0
	*(*uint8)(unsafe.Add(a, uint32(y)+28)) = uint8(a5)
	*(*int32)(unsafe.Add(a, uint32(y)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(y)+20)) = Q
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(y)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(y))) = uint8(a5)
	goto aF
}
func Fn8907(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var bY, b, az, l, bZ, F, aA, b0, b1, n, U, b2, o, b3, f, b4 int32
	var b5, b6, aB, b7, b8, aC, aD, aE, al, aF, b9, V, aG, am, ca, cb int32
	var aH, W, cc, cd, ce, cf, u, aI, aJ, cg, ch, ci, cj, X, aK, ck int32
	var aL, c, cl, cm, cn, Y, co, p, cp, g, cq, cr, cs, aM, ct, cu int32
	var aN, aO, aP, an, aQ, d, cv, G, cw, cx, aR, aS, H, cy, cz, aT int32
	var aU, I, cA, cB, aV, aW, cC, cD, cE, cF, q, cG, cH, aX, v, cI int32
	var cJ, aY, cK, cL, J, cM, cN, aZ, a0, K, cO, cP, a1, a2, L, cQ int32
	var cR, a3, a4, cS, cT, cU, cV, a5, a6, j, ao, w, cW, ap, cX, aq int32
	var Z, cY, cZ, c0, c1, a7, ar, c2, c3, aa, a8, ab, c4, r, c5, h int32
	var c6, c7, c8, a9, c9, da, ba, bb, bc, as, bd, db, ac, be, at, dc int32
	var au, ad, dd, de, df, dg, dh, ae, di, dj, s, dk, i, dl, dm, dn int32
	var bf, do, dp, bg, bh, bi, av, bj, e, dq, N, dr, ds, bk, bl, O int32
	var dt, du, bm, bn, P, dv, dw, bo, bp, dx, dy, dz, dA, t, dB, dC int32
	var bq, x, dD, dE, br, dF, dG, Q, dH, dI, bs, bt, R, dJ, dK, bu int32
	var bv, S, dL, dM, bw, bx, dN, dO, dP, dQ, by, bz, k, aw, y, dR int32
	var ax, dS, ay, af, dT, dU, dV, dW, z, ag, bA, dX, A, B, ah, bB int32
	var C, ai, bC, dY, D, E, aj, bD, bE, bF, bG, bH, bI, bJ, bK, bL int32
	var T, bM, bN, bO, bP, bQ, bR, bS, ak, dZ, bT, bU int32
	var d0, d1, d2, d3, d4, d5, d6, d7, d8, d9, ea, eb, ec, ed, ee, ef int64
	var eg, eh, ei, ej, ek, el, em, en, eo, ep, eq, er, es, et, eu, ev int64
	var ew, ex, bV, ey, ez, eA, eB, eC, eD, eE, eF, eG, eH, eI, eJ, eK int64
	var eL, eM, eN, eO, eP, eQ, eR, bW, eS, eT, eU, eV, eW, eX, eY, eZ int64
	var e0, e1, e2, e3, e4, e5, e6, e7, e8, e9, fa, fb, fc, fd, fe, ff int64
	var fg, fh, bX, fi, fj, fk, fl, fm, fn, fo, fp, fq, fr, fs, ft, fu int64
	var fv, fw, fx, fy, fz, fA, fB int64
	bY = m.G0
	b = bY - 752
	m.G0 = b
	az = *(*int32)(unsafe.Add(a, uint32(l3)+168))
	l = *(*int32)(unsafe.Add(a, uint32(l2)))
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+38)))
	switch bZ {
	default:
	case 1:
		goto G
	case 2:
		goto H
	case 3:
		goto I
	}
r:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	aA = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(F))) = aA + 1
	if aA <= -1 {
		goto J
	}
	Fn8861(m, b+8, l3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = F
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+36)))
	if b0 != 0 {
		goto K
	}
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+37)))
	if b1 != 0 {
		goto L
	}
	n = b + 616
	U = b + 240
	base.MemoryCopy(m, U, b+8, int32(224))
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = l2
	b2 = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	o = b + 704
	b3 = m.G0
	f = b3 - 48
	m.G0 = f
	b4 = int32(*(*uint8)(unsafe.Add(a, _consts[100])))
	if b4 == 3 {
		aB = 20514656
		goto M
	}
	Fn9555(m, f+8)
	a = m.M
	b5 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if b5 != 0 {
		goto N
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aB = b6
M:
	b7 = *(*int32)(unsafe.Add(a, uint32(aB)))
	Fn8599(m, f+8, 20217688, b7)
	a = m.M
	b8 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if b8 != 1 {
		goto O
	}
	d0 = *(*int64)(unsafe.Add(a, uint32(f)+40))
	*(*int64)(unsafe.Add(a, uint32(o)+32)) = d0
	d1 = *(*int64)(unsafe.Add(a, uint32(f)+32))
	*(*int64)(unsafe.Add(a, uint32(o)+24)) = d1
	d2 = *(*int64)(unsafe.Add(a, uint32(f)+24))
	*(*int64)(unsafe.Add(a, uint32(o)+16)) = d2
	d3 = *(*int64)(unsafe.Add(a, uint32(f)+16))
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = d3
	aC = 1
	*(*int32)(unsafe.Add(a, uint32(o))) = aC
	aD = *(*int32)(unsafe.Add(a, uint32(U)+216))
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = aE + -1
	if aE != aC {
		goto P
	}
	Fn8865(m, b+456)
	a = m.M
P:
	Fn8866(m, U)
	a = m.M
Q:
	m.G0 = f + 48
	b9 = *(*int32)(unsafe.Add(a, uint32(b)+704))
	if b9 != 1 {
		goto R
	}
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(n)+24)) = d4
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(n)+16)) = d5
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = d6
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(n))) = d7
S:
	fy = *(*int64)(unsafe.Add(a, uint32(n)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = fy
	fz = *(*int64)(unsafe.Add(a, uint32(n)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = fz
	fA = *(*int64)(unsafe.Add(a, uint32(n)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = fA
	fB = *(*int64)(unsafe.Add(a, uint32(n)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = fB
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
a:
	m.G0 = b + 752
	return
d:
	bT = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741824 <= bT {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = bT + 1
T:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l
	bU = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+4)) = uint8(bU)
	*(*int32)(unsafe.Add(a, uint32(l0))) = bU
	goto a
H:
	if az != -2147483647 {
		goto d
	}
	goto r
G:
	if l != 20198636 {
		goto r
	}
	goto d
I:
	if az != -2147483647 {
		goto d
	}
	if l == 20198636 {
		goto d
	}
	goto r
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = ak
	dZ = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+4)) = uint8(dZ)
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	goto a
s:
	bR = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bR {
		goto y
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = bS
	if bS != 0 {
		goto y
	}
	Fn2144(m, V)
	a = m.M
y:
	if am != 0 {
		ak = am
		goto e
	}
	goto S
b:
	fu = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = fu
	fv = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = fv
	fw = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = fw
	fx = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = fx
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto a
t:
	bN = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bN {
		goto z
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bO
	if bO != 0 {
		goto z
	}
	Fn2144(m, q)
	a = m.M
z:
	bP = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bP {
		goto A
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bQ
	if bQ != 0 {
		goto A
	}
	Fn2144(m, j)
	a = m.M
A:
	if ap != 0 {
		ak = ap
		goto e
	}
	goto b
u:
	bK = 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = bK
	bL = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(F))) = bL + -1
	if bL != bK {
		goto v
	}
	T = *(*int32)(unsafe.Add(a, uint32(b+224)))
	Fn8868(m, T+8)
	a = m.M
	if T == -1 {
		goto v
	}
	bM = *(*int32)(unsafe.Add(a, uint32(T)+4))
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = bM + -1
	if bM != 1 {
		goto v
	}
	Fn12725(m, T)
	a = m.M
v:
	Fn8866(m, b+8)
	a = m.M
	goto a
B:
	fq = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = fq
	fr = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = fr
	fs = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = fs
	ft = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ft
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto a
w:
	bI = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < bI {
		goto C
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = bJ
	if bJ != 0 {
		goto C
	}
	Fn2144(m, ac)
	a = m.M
C:
	if at != 0 {
		ak = at
		goto e
	}
	goto B
c:
	fm = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = fm
	fn = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = fn
	fo = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = fo
	fp = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = fp
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto a
x:
	bE = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bE {
		goto D
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bF
	if bF != 0 {
		goto D
	}
	Fn2144(m, t)
	a = m.M
D:
	bG = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bG {
		goto E
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bH
	if bH != 0 {
		goto E
	}
	Fn2144(m, k)
	a = m.M
E:
	if ax != 0 {
		ak = ax
		goto e
	}
	goto c
U:
	Fn8570(m, W)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
V:
	E = b + 672
	aj = Fn12722(m, 8)
	a = m.M
	if aj != 0 {
		goto W
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
X:
	dY = m.G0
	D = dY - 16
	m.G0 = D
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = 17
	*(*int32)(unsafe.Add(a, uint32(D))) = 19580082
	Fn11408(m, b+712)
	a = m.M
	Fn4155(m, 0)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(D)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(D)
	Fn8594(m, 16963262, D+8, 19765732)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	C = b + 672
	ai = Fn12722(m, 8)
	a = m.M
	if ai != 0 {
		goto Z
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	Fn11121(m, 8, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	B = b + 672
	ah = Fn12722(m, 8)
	a = m.M
	if ah != 0 {
		goto ac
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ad:
	dX = m.G0
	A = dX - 16
	m.G0 = A
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = 17
	*(*int32)(unsafe.Add(a, uint32(A))) = 19580082
	Fn11408(m, b+712)
	a = m.M
	Fn4155(m, 0)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(A)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(A)
	Fn8594(m, 16963262, A+8, 19765732)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ae:
	z = b + 616
	ag = Fn12722(m, 8)
	a = m.M
	if ag != 0 {
		goto af
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
J:
	base.Wasm_trap_unreachable()
	for {
	}
K:
	a7 = *(*int32)(unsafe.Add(a, uint32(l3)+208))
	if a7 == 0 {
		goto ag
	}
	ar = l3 + 208
	c2 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+37)))
	if c2 == 0 {
		goto ah
	}
	Fn9124(m, b+512, l3, 1)
	a = m.M
	c3 = *(*int32)(unsafe.Add(a, uint32(b)+512))
	if c3 == 0 {
		goto ai
	}
	eG = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = eG
	eH = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = eH
	eI = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = eI
	eJ = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = eJ
	goto u
L:
	Fn9124(m, b+560, l3, 0)
	a = m.M
	cm = *(*int32)(unsafe.Add(a, uint32(b)+560))
	if cm != 0 {
		goto aj
	}
	cn = *(*int32)(unsafe.Add(a, uint32(b)+604))
	*(*int32)(unsafe.Add(a, uint32(b)+500)) = cn
	ec = *(*int64)(unsafe.Add(a, uint32(b)+596))
	*(*int64)(unsafe.Add(a, uint32(b)+492)) = ec
	ed = *(*int64)(unsafe.Add(a, uint32(b)+588))
	*(*int64)(unsafe.Add(a, uint32(b)+484)) = ed
	ee = *(*int64)(unsafe.Add(a, uint32(b)+580))
	*(*int64)(unsafe.Add(a, uint32(b)+476)) = ee
	ef = *(*int64)(unsafe.Add(a, uint32(b)+572))
	*(*int64)(unsafe.Add(a, uint32(b)+468)) = ef
	eg = *(*int64)(unsafe.Add(a, uint32(b)+564))
	*(*int64)(unsafe.Add(a, uint32(b)+460)) = eg
	Y = b + 232
	base.MemoryCopy(m, Y, b+8, int32(224))
	*(*int32)(unsafe.Add(a, uint32(b)+456)) = l2
	co = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	p = b + 704
	cp = m.G0
	g = cp - 48
	m.G0 = g
	cq = int32(*(*uint8)(unsafe.Add(a, _consts[100])))
	if cq == 3 {
		aM = 20514656
		goto ak
	}
	Fn9555(m, g+8)
	a = m.M
	cr = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if cr != 0 {
		goto al
	}
	cs = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aM = cs
ak:
	ct = *(*int32)(unsafe.Add(a, uint32(aM)))
	Fn8599(m, g+8, 20217688, ct)
	a = m.M
	cu = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if cu != 1 {
		goto am
	}
	eh = *(*int64)(unsafe.Add(a, uint32(g)+40))
	*(*int64)(unsafe.Add(a, uint32(p)+32)) = eh
	ei = *(*int64)(unsafe.Add(a, uint32(g)+32))
	*(*int64)(unsafe.Add(a, uint32(p)+24)) = ei
	ej = *(*int64)(unsafe.Add(a, uint32(g)+24))
	*(*int64)(unsafe.Add(a, uint32(p)+16)) = ej
	ek = *(*int64)(unsafe.Add(a, uint32(g)+16))
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = ek
	aN = 1
	*(*int32)(unsafe.Add(a, uint32(p))) = aN
	aO = *(*int32)(unsafe.Add(a, uint32(Y)+216))
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aP + -1
	if aP != aN {
		goto an
	}
	Fn8865(m, b+448)
	a = m.M
an:
	Fn8866(m, Y)
	a = m.M
ao:
	m.G0 = g + 48
	d = b + 460
	cv = *(*int32)(unsafe.Add(a, uint32(b)+704))
	if cv != 1 {
		goto ap
	}
	el = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = el
	em = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = em
	en = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = en
	eo = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = eo
	G = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if G == 0 {
		goto f
	}
	cw = 0
	cx = *(*int32)(unsafe.Add(a, _consts[87]))
	if cw < cx {
		goto aq
	}
	Fn8601(m, G)
	a = m.M
f:
	H = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if H == 0 {
		goto g
	}
	cy = 0
	cz = *(*int32)(unsafe.Add(a, _consts[87]))
	if cy < cz {
		goto ar
	}
	Fn8601(m, H)
	a = m.M
g:
	I = *(*int32)(unsafe.Add(a, uint32(d)+32))
	if I == 0 {
		goto h
	}
	cA = 0
	cB = *(*int32)(unsafe.Add(a, _consts[87]))
	if cA < cB {
		goto as
	}
	Fn8601(m, I)
	a = m.M
h:
	cC = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if cC < 1 {
		goto at
	}
	cD = *(*int32)(unsafe.Add(a, uint32(d)+16))
	Fn12725(m, cD)
	a = m.M
at:
	cE = *(*int32)(unsafe.Add(a, uint32(d)))
	if cE < 1 {
		goto au
	}
	cF = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Fn12725(m, cF)
	a = m.M
au:
	goto b
N:
	Fn8602(m, f+16, 19580099, 21)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
O:
	al = *(*int32)(unsafe.Add(a, uint32(f)+12))
	base.MemoryCopy(m, al+8, U, int32(224))
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = al
	aF = 0
	*(*int32)(unsafe.Add(a, uint32(al)+232)) = aF
	*(*int32)(unsafe.Add(a, uint32(o))) = aF
	goto Q
R:
	V = *(*int32)(unsafe.Add(a, uint32(b)+708))
	*(*int32)(unsafe.Add(a, uint32(b)+712)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+708)) = l
	aG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+704)) = aG
	am = Fn859(m, b2, b+708, -2147483646, aG)
	a = m.M
	if am != 0 {
		goto s
	}
	ca = 0
	cb = *(*int32)(unsafe.Add(a, _consts[70]))
	aH = cb + 88
	W = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = ca
	if W == 0 {
		goto ae
	}
	cc = *(*int32)(unsafe.Add(a, uint32(W)+4))
	cd = *(*int32)(unsafe.Add(a, _consts[89]))
	if cd == 2 {
		goto av
	}
	ce = 0
	cf = m.G0
	u = cf - 16
	m.G0 = u
	aI = *(*int32)(unsafe.Add(a, _consts[87]))
	*(*int32)(unsafe.Add(a, _consts[87])) = ce
	aJ = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = aJ
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = aI
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = b + 751
	cg = *(*int32)(unsafe.Add(a, _consts[89]))
	if cg != 2 {
		goto aw
	}
	Fn4273(m, aJ)
	a = m.M
	ch = 0
	*(*int32)(unsafe.Add(a, _consts[87])) = aI
	ci = int32(*(*uint8)(unsafe.Add(a, _consts[88])))
	if ci == ch {
		goto F
	}
	Fn8563(m)
	a = m.M
F:
	m.G0 = u + 16
av:
	cj = *(*int32)(unsafe.Add(a, _consts[90]))
	if cc == cj {
		goto U
	}
	X = b + 616
	aK = 0
	ck = m.G0
	aL = 48
	c = ck - aL
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = W
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(aK)
	*(*uint8)(unsafe.Add(a, uint32(c)+36)) = uint8(aK)
	cl = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+47)) = uint8(cl)
	Fn11411(m, c+36, c+47)
	a = m.M
	d8 = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(X)+24)) = d8
	d9 = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(X)+16)) = d9
	ea = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(X)+8)) = ea
	eb = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(X))) = eb
	m.G0 = c + aL
	goto s
aw:
	Fn11406(m, u+4)
	a = m.M
	goto F
aj:
	eC = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = eC
	eD = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = eD
	eE = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = eE
	eF = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = eF
	goto u
al:
	Fn8602(m, g+16, 19580099, 21)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
am:
	an = *(*int32)(unsafe.Add(a, uint32(g)+12))
	base.MemoryCopy(m, an+8, Y, int32(224))
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = an
	aQ = 0
	*(*int32)(unsafe.Add(a, uint32(an)+232)) = aQ
	*(*int32)(unsafe.Add(a, uint32(p))) = aQ
	goto ao
ap:
	q = *(*int32)(unsafe.Add(a, uint32(b)+708))
	cG = int32(*(*uint8)(unsafe.Add(a, _consts[101])))
	if cG == 3 {
		aY = 20514976
		goto ax
	}
	cH = m.G0
	aX = 16
	v = cH - aX
	m.G0 = v
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = 19601908
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = 19606600
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = 0
	Fn8573(m, b+704, 20514936, 4663, 19580082, 17, v+4)
	a = m.M
	m.G0 = v + aX
	cI = *(*int32)(unsafe.Add(a, uint32(b)+704))
	if cI != 0 {
		goto ad
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(b)+708))
	aY = cJ
ax:
	cK = *(*int32)(unsafe.Add(a, uint32(aY)))
	Fn8599(m, b+704, 20217688, cK)
	a = m.M
	cL = *(*int32)(unsafe.Add(a, uint32(b)+704))
	if cL != 1 {
		goto ay
	}
	ep = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = ep
	eq = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = eq
	er = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = er
	es = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = es
	J = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if J == 0 {
		goto i
	}
	cM = 0
	cN = *(*int32)(unsafe.Add(a, _consts[87]))
	if cM < cN {
		goto az
	}
	Fn8601(m, J)
	a = m.M
i:
	K = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if K == 0 {
		goto j
	}
	cO = 0
	cP = *(*int32)(unsafe.Add(a, _consts[87]))
	if cO < cP {
		goto aA
	}
	Fn8601(m, K)
	a = m.M
j:
	L = *(*int32)(unsafe.Add(a, uint32(d)+32))
	if L == 0 {
		goto k
	}
	cQ = 0
	cR = *(*int32)(unsafe.Add(a, _consts[87]))
	if cQ < cR {
		goto aB
	}
	Fn8601(m, L)
	a = m.M
k:
	cS = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if cS < 1 {
		goto aC
	}
	cT = *(*int32)(unsafe.Add(a, uint32(d)+16))
	Fn12725(m, cT)
	a = m.M
aC:
	cU = *(*int32)(unsafe.Add(a, uint32(d)))
	if cU < 1 {
		goto aD
	}
	cV = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Fn12725(m, cV)
	a = m.M
aD:
	a5 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < a5 {
		goto b
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = a6
	if a6 != 0 {
		goto b
	}
	Fn2144(m, q)
	a = m.M
	goto b
aq:
	aR = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aR {
		goto f
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = aS
	if aS != 0 {
		goto f
	}
	Fn2144(m, G)
	a = m.M
	goto f
ar:
	aT = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aT {
		goto g
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = aU
	if aU != 0 {
		goto g
	}
	Fn2144(m, H)
	a = m.M
	goto g
as:
	aV = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aV {
		goto h
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = aW
	if aW != 0 {
		goto h
	}
	Fn2144(m, I)
	a = m.M
	goto h
ay:
	j = *(*int32)(unsafe.Add(a, uint32(b)+708))
	ao = 0
	*(*int32)(unsafe.Add(a, uint32(j)+52)) = ao
	w = b + 560 | 4
	cW = *(*int32)(unsafe.Add(a, uint32(w)+40))
	*(*int32)(unsafe.Add(a, uint32(j)+48)) = cW
	et = *(*int64)(unsafe.Add(a, uint32(w)+32))
	*(*int64)(unsafe.Add(a, uint32(j)+40)) = et
	eu = *(*int64)(unsafe.Add(a, uint32(w)+24))
	*(*int64)(unsafe.Add(a, uint32(j)+32)) = eu
	ev = *(*int64)(unsafe.Add(a, uint32(w)+16))
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = ev
	ew = *(*int64)(unsafe.Add(a, uint32(w)+8))
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = ew
	ex = *(*int64)(unsafe.Add(a, uint32(w)))
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = ex
	*(*int32)(unsafe.Add(a, uint32(b)+664)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+660)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+652)) = ao
	ap = Fn859(m, co, b+656, -2147483645, ao)
	a = m.M
	if ap != 0 {
		goto t
	}
	cX = m.G0
	aq = cX - 16
	m.G0 = aq
	Z = Fn4125(m)
	a = m.M
	if Z == 0 {
		bV = 0
		goto aE
	}
	cY = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	cZ = *(*int32)(unsafe.Add(a, _consts[89]))
	if cZ == 2 {
		goto aF
	}
	Fn8564(m, aq+15)
	a = m.M
aF:
	c0 = *(*int32)(unsafe.Add(a, _consts[90]))
	if cY == c0 {
		goto aG
	}
	Fn8565(m, b+712, Z)
	a = m.M
	bV = 1
aE:
	*(*int64)(unsafe.Add(a, uint32(b+704))) = bV
	m.G0 = aq + 16
	c1 = *(*int32)(unsafe.Add(a, uint32(b)+704))
	if c1 == 0 {
		goto ab
	}
	ey = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = ey
	ez = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = ez
	eA = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = eA
	eB = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = eB
	goto t
az:
	aZ = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < aZ {
		goto i
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = a0
	if a0 != 0 {
		goto i
	}
	Fn2144(m, J)
	a = m.M
	goto i
aA:
	a1 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < a1 {
		goto j
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = a2
	if a2 != 0 {
		goto j
	}
	Fn2144(m, K)
	a = m.M
	goto j
aB:
	a3 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < a3 {
		goto k
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = a4
	if a4 != 0 {
		goto k
	}
	Fn2144(m, L)
	a = m.M
	goto k
aG:
	Fn8570(m, Z)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ai:
	dh = *(*int32)(unsafe.Add(a, uint32(b)+556))
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = dh
	eW = *(*int64)(unsafe.Add(a, uint32(b)+548))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = eW
	eX = *(*int64)(unsafe.Add(a, uint32(b)+540))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = eX
	eY = *(*int64)(unsafe.Add(a, uint32(b)+532))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = eY
	eZ = *(*int64)(unsafe.Add(a, uint32(b)+524))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = eZ
	e0 = *(*int64)(unsafe.Add(a, uint32(b)+516))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = e0
	ae = b + 232
	base.MemoryCopy(m, ae, b+8, int32(224))
	*(*int32)(unsafe.Add(a, uint32(b)+460)) = l2
	di = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+456)) = ar
	dj = *(*int32)(unsafe.Add(a, uint32(ar)))
	s = b + 704
	dk = m.G0
	i = dk - 48
	m.G0 = i
	dl = int32(*(*uint8)(unsafe.Add(a, _consts[100])))
	if dl == 3 {
		bf = 20514656
		goto aH
	}
	Fn9555(m, i+8)
	a = m.M
	dm = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if dm != 0 {
		goto aI
	}
	dn = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bf = dn
aH:
	do = *(*int32)(unsafe.Add(a, uint32(bf)))
	Fn8599(m, i+8, 20217688, do)
	a = m.M
	dp = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if dp != 1 {
		goto aJ
	}
	e1 = *(*int64)(unsafe.Add(a, uint32(i)+40))
	*(*int64)(unsafe.Add(a, uint32(s)+32)) = e1
	e2 = *(*int64)(unsafe.Add(a, uint32(i)+32))
	*(*int64)(unsafe.Add(a, uint32(s)+24)) = e2
	e3 = *(*int64)(unsafe.Add(a, uint32(i)+24))
	*(*int64)(unsafe.Add(a, uint32(s)+16)) = e3
	e4 = *(*int64)(unsafe.Add(a, uint32(i)+16))
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = e4
	bg = 1
	*(*int32)(unsafe.Add(a, uint32(s))) = bg
	bh = *(*int32)(unsafe.Add(a, uint32(ae)+216))
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bi + -1
	if bi != bg {
		goto aK
	}
	Fn8865(m, b+448)
	a = m.M
aK:
	Fn8866(m, ae)
	a = m.M
aL:
	m.G0 = i + 48
	e = b + 464
	dq = *(*int32)(unsafe.Add(a, uint32(b)+704))
	if dq != 1 {
		goto aM
	}
	e5 = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = e5
	e6 = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = e6
	e7 = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = e7
	e8 = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = e8
	N = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if N == 0 {
		goto l
	}
	dr = 0
	ds = *(*int32)(unsafe.Add(a, _consts[87]))
	if dr < ds {
		goto aN
	}
	Fn8601(m, N)
	a = m.M
l:
	O = *(*int32)(unsafe.Add(a, uint32(e)+28))
	if O == 0 {
		goto m
	}
	dt = 0
	du = *(*int32)(unsafe.Add(a, _consts[87]))
	if dt < du {
		goto aO
	}
	Fn8601(m, O)
	a = m.M
m:
	P = *(*int32)(unsafe.Add(a, uint32(e)+32))
	if P == 0 {
		goto n
	}
	dv = 0
	dw = *(*int32)(unsafe.Add(a, _consts[87]))
	if dv < dw {
		goto aP
	}
	Fn8601(m, P)
	a = m.M
n:
	dx = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if dx < 1 {
		goto aQ
	}
	dy = *(*int32)(unsafe.Add(a, uint32(e)+16))
	Fn12725(m, dy)
	a = m.M
aQ:
	dz = *(*int32)(unsafe.Add(a, uint32(e)))
	if dz < 1 {
		goto aR
	}
	dA = *(*int32)(unsafe.Add(a, uint32(e)+4))
	Fn12725(m, dA)
	a = m.M
aR:
	goto c
ah:
	ab = b + 240
	base.MemoryCopy(m, ab, b+8, int32(224))
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = ar
	c4 = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	r = b + 704
	c5 = m.G0
	h = c5 - 48
	m.G0 = h
	c6 = int32(*(*uint8)(unsafe.Add(a, _consts[100])))
	if c6 == 3 {
		a9 = 20514656
		goto aS
	}
	Fn9555(m, h+8)
	a = m.M
	c7 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if c7 != 0 {
		goto aT
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	a9 = c8
aS:
	c9 = *(*int32)(unsafe.Add(a, uint32(a9)))
	Fn8599(m, h+8, 20217688, c9)
	a = m.M
	da = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if da != 1 {
		goto aU
	}
	eK = *(*int64)(unsafe.Add(a, uint32(h)+40))
	*(*int64)(unsafe.Add(a, uint32(r)+32)) = eK
	eL = *(*int64)(unsafe.Add(a, uint32(h)+32))
	*(*int64)(unsafe.Add(a, uint32(r)+24)) = eL
	eM = *(*int64)(unsafe.Add(a, uint32(h)+24))
	*(*int64)(unsafe.Add(a, uint32(r)+16)) = eM
	eN = *(*int64)(unsafe.Add(a, uint32(h)+16))
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = eN
	ba = 1
	*(*int32)(unsafe.Add(a, uint32(r))) = ba
	bb = *(*int32)(unsafe.Add(a, uint32(ab)+216))
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bc + -1
	if bc != ba {
		goto aV
	}
	Fn8865(m, b+456)
	a = m.M
aV:
	Fn8866(m, ab)
	a = m.M
aW:
	m.G0 = h + 48
	db = *(*int32)(unsafe.Add(a, uint32(b)+704))
	if db != 1 {
		goto aX
	}
	eO = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = eO
	eP = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = eP
	eQ = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = eQ
	eR = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = eR
	goto B
ag:
	aa = Fn12723(m, 8)
	a = m.M
	if aa == 0 {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(aa)+4)) = 102
	*(*int32)(unsafe.Add(a, uint32(aa))) = 19591264
	a8 = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(a8)
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 19591068
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = aa
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(a8)
	goto u
aT:
	Fn8602(m, h+16, 19580099, 21)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aU:
	as = *(*int32)(unsafe.Add(a, uint32(h)+12))
	base.MemoryCopy(m, as+8, ab, int32(224))
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = as
	bd = 0
	*(*int32)(unsafe.Add(a, uint32(as)+232)) = bd
	*(*int32)(unsafe.Add(a, uint32(r))) = bd
	goto aW
aX:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+708))
	*(*int32)(unsafe.Add(a, uint32(b)+664)) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+660)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = a7
	be = 0
	*(*int32)(unsafe.Add(a, uint32(b)+652)) = be
	at = Fn859(m, c4, b+656, -2147483645, be)
	a = m.M
	if at != 0 {
		goto w
	}
	dc = m.G0
	au = dc - 16
	m.G0 = au
	ad = Fn4125(m)
	a = m.M
	if ad == 0 {
		bW = 0
		goto aY
	}
	dd = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	de = *(*int32)(unsafe.Add(a, _consts[89]))
	if de == 2 {
		goto aZ
	}
	Fn8564(m, au+15)
	a = m.M
aZ:
	df = *(*int32)(unsafe.Add(a, _consts[90]))
	if dd == df {
		goto a0
	}
	Fn8565(m, b+712, ad)
	a = m.M
	bW = 1
aY:
	*(*int64)(unsafe.Add(a, uint32(b+704))) = bW
	m.G0 = au + 16
	dg = *(*int32)(unsafe.Add(a, uint32(b)+704))
	if dg == 0 {
		goto Y
	}
	eS = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = eS
	eT = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = eT
	eU = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = eU
	eV = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = eV
	goto w
a0:
	Fn8570(m, ad)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aI:
	Fn8602(m, i+16, 19580099, 21)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aJ:
	av = *(*int32)(unsafe.Add(a, uint32(i)+12))
	base.MemoryCopy(m, av+8, ae, int32(224))
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = av
	bj = 0
	*(*int32)(unsafe.Add(a, uint32(av)+232)) = bj
	*(*int32)(unsafe.Add(a, uint32(s))) = bj
	goto aL
aM:
	t = *(*int32)(unsafe.Add(a, uint32(b)+708))
	dB = int32(*(*uint8)(unsafe.Add(a, _consts[101])))
	if dB == 3 {
		br = 20514976
		goto a1
	}
	dC = m.G0
	bq = 16
	x = dC - bq
	m.G0 = x
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = 19601908
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = 19606600
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = 0
	Fn8573(m, b+704, 20514936, 4663, 19580082, 17, x+4)
	a = m.M
	m.G0 = x + bq
	dD = *(*int32)(unsafe.Add(a, uint32(b)+704))
	if dD != 0 {
		goto X
	}
	dE = *(*int32)(unsafe.Add(a, uint32(b)+708))
	br = dE
a1:
	dF = *(*int32)(unsafe.Add(a, uint32(br)))
	Fn8599(m, b+704, 20217688, dF)
	a = m.M
	dG = *(*int32)(unsafe.Add(a, uint32(b)+704))
	if dG != 1 {
		goto a2
	}
	e9 = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = e9
	fa = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = fa
	fb = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = fb
	fc = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = fc
	Q = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if Q == 0 {
		goto o
	}
	dH = 0
	dI = *(*int32)(unsafe.Add(a, _consts[87]))
	if dH < dI {
		goto a3
	}
	Fn8601(m, Q)
	a = m.M
o:
	R = *(*int32)(unsafe.Add(a, uint32(e)+28))
	if R == 0 {
		goto p
	}
	dJ = 0
	dK = *(*int32)(unsafe.Add(a, _consts[87]))
	if dJ < dK {
		goto a4
	}
	Fn8601(m, R)
	a = m.M
p:
	S = *(*int32)(unsafe.Add(a, uint32(e)+32))
	if S == 0 {
		goto q
	}
	dL = 0
	dM = *(*int32)(unsafe.Add(a, _consts[87]))
	if dL < dM {
		goto a5
	}
	Fn8601(m, S)
	a = m.M
q:
	dN = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if dN < 1 {
		goto a6
	}
	dO = *(*int32)(unsafe.Add(a, uint32(e)+16))
	Fn12725(m, dO)
	a = m.M
a6:
	dP = *(*int32)(unsafe.Add(a, uint32(e)))
	if dP < 1 {
		goto a7
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(e)+4))
	Fn12725(m, dQ)
	a = m.M
a7:
	by = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < by {
		goto c
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bz
	if bz != 0 {
		goto c
	}
	Fn2144(m, t)
	a = m.M
	goto c
aN:
	bk = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bk {
		goto l
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bl
	if bl != 0 {
		goto l
	}
	Fn2144(m, N)
	a = m.M
	goto l
aO:
	bm = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bm {
		goto m
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bn
	if bn != 0 {
		goto m
	}
	Fn2144(m, O)
	a = m.M
	goto m
aP:
	bo = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bo {
		goto n
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bp
	if bp != 0 {
		goto n
	}
	Fn2144(m, P)
	a = m.M
	goto n
a2:
	k = *(*int32)(unsafe.Add(a, uint32(b)+708))
	aw = 0
	*(*int32)(unsafe.Add(a, uint32(k)+52)) = aw
	y = b + 512 | 4
	dR = *(*int32)(unsafe.Add(a, uint32(y)+40))
	*(*int32)(unsafe.Add(a, uint32(k)+48)) = dR
	fd = *(*int64)(unsafe.Add(a, uint32(y)+32))
	*(*int64)(unsafe.Add(a, uint32(k)+40)) = fd
	fe = *(*int64)(unsafe.Add(a, uint32(y)+24))
	*(*int64)(unsafe.Add(a, uint32(k)+32)) = fe
	ff = *(*int64)(unsafe.Add(a, uint32(y)+16))
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = ff
	fg = *(*int64)(unsafe.Add(a, uint32(y)+8))
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = fg
	fh = *(*int64)(unsafe.Add(a, uint32(y)))
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = fh
	*(*int32)(unsafe.Add(a, uint32(b)+668)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+664)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+660)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = dj
	*(*int32)(unsafe.Add(a, uint32(b)+652)) = aw
	ax = Fn859(m, di, b+656, -2147483644, aw)
	a = m.M
	if ax != 0 {
		goto x
	}
	dS = m.G0
	ay = dS - 16
	m.G0 = ay
	af = Fn4125(m)
	a = m.M
	if af == 0 {
		bX = 0
		goto a8
	}
	dT = *(*int32)(unsafe.Add(a, uint32(af)+4))
	dU = *(*int32)(unsafe.Add(a, _consts[89]))
	if dU == 2 {
		goto a9
	}
	Fn8564(m, ay+15)
	a = m.M
a9:
	dV = *(*int32)(unsafe.Add(a, _consts[90]))
	if dT == dV {
		goto ba
	}
	Fn8565(m, b+712, af)
	a = m.M
	bX = 1
a8:
	*(*int64)(unsafe.Add(a, uint32(b+704))) = bX
	m.G0 = ay + 16
	dW = *(*int32)(unsafe.Add(a, uint32(b)+704))
	if dW == 0 {
		goto V
	}
	fi = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = fi
	fj = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = fj
	fk = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = fk
	fl = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = fl
	goto x
a3:
	bs = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bs {
		goto o
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bt
	if bt != 0 {
		goto o
	}
	Fn2144(m, Q)
	a = m.M
	goto o
a4:
	bu = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bu {
		goto p
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bv
	if bv != 0 {
		goto p
	}
	Fn2144(m, R)
	a = m.M
	goto p
a5:
	bw = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bw {
		goto q
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bx
	if bx != 0 {
		goto q
	}
	Fn2144(m, S)
	a = m.M
	goto q
ba:
	Fn8570(m, af)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bb:
	goto s
af:
	*(*int32)(unsafe.Add(a, uint32(ag)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(ag))) = 19765396
	bA = 0
	*(*uint8)(unsafe.Add(a, uint32(z)+28)) = uint8(bA)
	*(*int32)(unsafe.Add(a, uint32(z)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(z)+20)) = ag
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(z)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(z))) = uint8(bA)
	goto bb
ac:
	*(*int32)(unsafe.Add(a, uint32(ah)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(ah))) = 19765396
	bB = 0
	*(*uint8)(unsafe.Add(a, uint32(B)+28)) = uint8(bB)
	*(*int32)(unsafe.Add(a, uint32(B)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(B)+20)) = ah
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(B)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(B))) = uint8(bB)
	goto t
Z:
	*(*int32)(unsafe.Add(a, uint32(ai)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(ai))) = 19765396
	bC = 0
	*(*uint8)(unsafe.Add(a, uint32(C)+28)) = uint8(bC)
	*(*int32)(unsafe.Add(a, uint32(C)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(C)+20)) = ai
	*(*int32)(unsafe.Add(a, uint32(C)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(C)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(C))) = uint8(bC)
	goto w
W:
	*(*int32)(unsafe.Add(a, uint32(aj)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(aj))) = 19765396
	bD = 0
	*(*uint8)(unsafe.Add(a, uint32(E)+28)) = uint8(bD)
	*(*int32)(unsafe.Add(a, uint32(E)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(E)+20)) = aj
	*(*int32)(unsafe.Add(a, uint32(E)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(E)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(E))) = uint8(bD)
	goto x
}
func Fn9459(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var A, cQ, b, cR, cS, aS, cT, cU, n, aT, aU, cV, cW, cX, cY, an int32
	var g, aV, aW, cZ, e, c0, aX, I, c1, c2, c3, J, s, B, c4, f int32
	var c5, c6, aY, c7, aZ, a0, a1, a2, ao, ap, aq, a3, ar, C, c8, as int32
	var a4, a5, K, L, N, O, P, Q, R, S, a6, a7, c9, da, db, a8 int32
	var dc, dd, o, a9, ba, de, df, dg, dh, bb, di, bc, t, u, dj, D int32
	var dk, dl, bd, be, bf, v, bg, T, bh, w, dm, dn, do, at, bi, bj int32
	var bk, U, V, bl, dp, W, bm, au, av, dq, aw, bn, h, bo, dr, ax int32
	var ds, dt, i, bp, c, bq, br, du, dv, bs, bt, X, bu, bv, ay, bw int32
	var bx, Y, dw, dx, by, bz, bA, bB, dy, bC, bD, bE, dz, bF, x, dA int32
	var dB, Z, dC, bG, bH, bI, bJ, dD, dE, aa, dF, p, az, bK, dG, bL int32
	var aA, bM, dH, dI, dJ, dK, dL, aB, E, F, dM, dN, bN, ab, dO, dP int32
	var dQ, dR, y, bO, bP, dS, dT, dU, dV, ac, bQ, dW, bR, d, dX, z int32
	var ad, bS, bT, bU, bV, bW, q, aC, bX, bY, bZ, ae, b0, b1, b2, G int32
	var b3, b4, dY, j, af, aD, b5, aE, aF, b6, b7, b8, b9, dZ, ag, aG int32
	var ca, cb, d0, r, ah, aH, cc, aI, aJ, cd, ce, d1, ai, cf, d2, cg int32
	var d3, ch, ci, cj, ck, cl, aK, d4, cm, cn, d5, co, d6, d7, k, d8 int32
	var d9, l, ea, aL, cp, aj, cq, aM, cr, aN, cs, aO, ct, cu, aP, cv int32
	var ak, eb, ec, cw, cx, cy, H, ed, cz, cA, cB, aQ, cC, cD, al, ee int32
	var ef, cE, cF int32
	var eg, eh, ei, ej, ek, el, em, en, eo, ep, eq, er, es, et, eu, ev int64
	var ew, ex, ey, ez, eA, eB, cG, eC, eD, eE, eF, eG, eH, eI, eJ, eK int64
	var eL, eM, eN, eO, eP, eQ, eR, eS, eT, eU, cH, eV, cI, cJ, eW, cK int64
	var eX, cL, eY, cM, cN, eZ, e0, aR, e1, cO, cP, am int64
	_, _, _ = c9, dk, d0
	A = 0
	cQ = m.G0
	b = cQ - 240
	m.G0 = b
	eg = *(*int64)(unsafe.Add(a, _consts[102]))
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = eg
	cR = *(*int32)(unsafe.Add(a, _consts[103]))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b + 239
	if cR == 2 {
		an = 20512444
		goto x
	}
	cS = 20512440
	aS = b + 16
	cT = 0
	cU = m.G0
	n = cU - 32
	m.G0 = n
	aT = *(*int32)(unsafe.Add(a, _consts[87]))
	*(*int32)(unsafe.Add(a, _consts[87])) = cT
	aU = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+24)) = aU
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = aT
	cV = *(*int32)(unsafe.Add(a, uint32(aS)+8))
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = cV
	eh = *(*int64)(unsafe.Add(a, uint32(aS)))
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = eh
	cW = *(*int32)(unsafe.Add(a, _consts[103]))
	if cW != 2 {
		goto y
	}
	Fn4273(m, aU)
	a = m.M
	cX = 0
	*(*int32)(unsafe.Add(a, _consts[87])) = aT
	cY = int32(*(*uint8)(unsafe.Add(a, _consts[88])))
	if cY == cX {
		goto k
	}
	Fn8563(m)
	a = m.M
k:
	m.G0 = n + 32
	an = 20512444
x:
	g = b + 48
	aV = *(*int32)(unsafe.Add(a, uint32(l1)))
	aW = 0
	cZ = m.G0
	e = cZ - 64
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = an
	c0 = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = aW
	aX = Fn1799(m, aV, c0, e+8)
	a = m.M
	if aX < aW {
		goto z
	}
	if aX != 0 {
		goto A
	}
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = base.I64_extend_i32_u(int32(4722))<<32 | base.I64_extend_i32_u(e+4)
	Fn9433(m, b+56, 16780778, e+8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g))) = 1
a:
	m.G0 = e + 64
	c4 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if c4 != 1 {
		goto B
	}
	em = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = em
	en = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = en
	eo = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = eo
	ep = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ep
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
b:
	m.G0 = b + 240
	return
y:
	Fn8670(m, cS, n+8)
	a = m.M
	goto k
C:
	Fn8570(m, I)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
A:
	s = *(*int32)(unsafe.Add(a, uint32(e)+8))
	B = *(*int32)(unsafe.Add(a, uint32(s)))
	if B < 1073741824 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = 0
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = s
	goto a
z:
	I = Fn4125(m)
	a = m.M
	if I == 0 {
		goto E
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(I)+4))
	c2 = *(*int32)(unsafe.Add(a, _consts[89]))
	if c2 == 2 {
		goto F
	}
	Fn8564(m, e+63)
	a = m.M
F:
	c3 = *(*int32)(unsafe.Add(a, _consts[90]))
	if c1 == c3 {
		goto C
	}
	Fn8565(m, e+24, I)
	a = m.M
G:
	*(*int32)(unsafe.Add(a, uint32(g))) = 1
	J = e + 24
	ei = *(*int64)(unsafe.Add(a, uint32(J)+24))
	*(*int64)(unsafe.Add(a, uint32(g)+32)) = ei
	ej = *(*int64)(unsafe.Add(a, uint32(J)+16))
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = ej
	ek = *(*int64)(unsafe.Add(a, uint32(J)+8))
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = ek
	el = *(*int64)(unsafe.Add(a, uint32(J)))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = el
	goto a
E:
	Fn8566(m, e+24)
	a = m.M
	goto G
D:
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(g))) = 0
	*(*int32)(unsafe.Add(a, uint32(s))) = B + 1
	if B == 1073741823 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = B
	if B != 0 {
		goto a
	}
	Fn2144(m, s)
	a = m.M
	goto a
B:
	f = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if f != 0 {
		goto H
	}
	aY = 0
I:
	if aY != 0 {
		goto J
	}
	Fn9491(m, b+48, f)
	a = m.M
	c7 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if c7 != 0 {
		goto K
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+76))
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	a2 = 1
	ao = *(*int32)(unsafe.Add(a, uint32(b)+64))
	ap = *(*int32)(unsafe.Add(a, uint32(b)+60))
	aq = *(*int32)(unsafe.Add(a, uint32(b)+56))
	a3 = 2
	ar = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if uint32(ar) < uint32(a3) {
		goto L
	}
	C = ar + -2
M:
	switch C {
	default:
		K = C
		L = 4
		N = a2
		O = ao
		P = ap
		Q = aq
		R = C
		S = C
	case 1:
		goto N
	case 2:
		goto O
	}
f:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = S
	a6 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < a6 {
		goto l
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = a7
	if a7 != 0 {
		goto l
	}
	Fn2144(m, f)
	a = m.M
l:
	c9 = 0
	eu = *(*int64)(unsafe.Add(a, _consts[104]))
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = eu
	da = *(*int32)(unsafe.Add(a, _consts[105]))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b + 239
	if da == 2 {
		bb = 20512460
		goto P
	}
	db = 20512456
	a8 = b + 16
	dc = 0
	dd = m.G0
	o = dd - 32
	m.G0 = o
	a9 = *(*int32)(unsafe.Add(a, _consts[87]))
	*(*int32)(unsafe.Add(a, _consts[87])) = dc
	ba = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+24)) = ba
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = a9
	de = *(*int32)(unsafe.Add(a, uint32(a8)+8))
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = de
	ev = *(*int64)(unsafe.Add(a, uint32(a8)))
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = ev
	df = *(*int32)(unsafe.Add(a, _consts[105]))
	if df != 2 {
		goto Q
	}
	Fn4273(m, ba)
	a = m.M
	dg = 0
	*(*int32)(unsafe.Add(a, _consts[87])) = a9
	dh = int32(*(*uint8)(unsafe.Add(a, _consts[88])))
	if dh == dg {
		goto m
	}
	Fn8563(m)
	a = m.M
m:
	m.G0 = o + 32
	bb = 20512460
P:
	Fn9425(m, b+48, aV, bb)
	a = m.M
	di = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if di != 1 {
		goto R
	}
	ew = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = ew
	ex = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = ex
	ey = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = ey
	ez = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ez
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
S:
	H = b + 156
	ed = *(*int32)(unsafe.Add(a, uint32(H)))
	if ed == 2 {
		goto T
	}
	cz = *(*int32)(unsafe.Add(a, uint32(H)+28))
	if 1 < uint32(cz) {
		goto U
	}
	if cz == 0 {
		goto d
	}
	Fn8886(m, b+160)
	a = m.M
g:
	goto b
N:
	K = ao
	L = ap
	N = a2
	O = aZ
	P = a0
	Q = a1
	R = aq
	S = 0
	goto f
K:
	eq = *(*int64)(unsafe.Add(a, uint32(b)+56))
	er = *(*int64)(unsafe.Add(a, uint32(b)+64))
	es = *(*int64)(unsafe.Add(a, uint32(b)+72))
	et = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = et
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = es
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = er
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = eq
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	a4 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < a4 {
		goto b
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = a5
	if a5 != 0 {
		goto b
	}
	Fn2144(m, f)
	a = m.M
	goto b
J:
	as = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741824 <= as {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = as + 1
V:
	K = as
	L = A
	N = A
	O = A
	P = A
	Q = A
	R = f
	S = 2
	goto f
H:
	c5 = *(*int32)(unsafe.Add(a, uint32(f+4)))
	c6 = *(*int32)(unsafe.Add(a, uint32(c5+64)))
	aY = base.B2i32(c6 != 0)
	goto I
L:
	C = a3
	goto M
O:
	c8 = *(*int32)(unsafe.Add(a, uint32(b)+80))
	K = ao
	L = ap
	N = c8
	O = aZ
	P = a0
	Q = a1
	R = aq
	S = ar
	goto f
Q:
	Fn8670(m, db, o+8)
	a = m.M
	goto m
R:
	bc = 16
	t = *(*int32)(unsafe.Add(a, uint32(b)+52))
	u = *(*int32)(unsafe.Add(a, uint32(t)+8))
	dj = m.G0
	D = dj - bc
	m.G0 = D
	if u != 0 {
		goto W
	}
	dk = 0
	eA = *(*int64)(unsafe.Add(a, _consts[106]))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = eA
	eB = *(*int64)(unsafe.Add(a, _consts[107]))
	*(*int64)(unsafe.Add(a, uint32(b))) = eB
X:
	m.G0 = D + 16
	U = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if 1073741823 < uint32(U) {
		goto n
	}
	V = U << 2
	if 2147483645 <= uint32(V) {
		goto n
	}
	if V != 0 {
		goto Y
	}
	W = U
	bm = 0
	au = 4
Z:
	av = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = av
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = au
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bm
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = av
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = W
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = W
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = av
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = t
	dq = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if W != dq {
		goto o
	}
	aw = b + 208
	bn = t
	h = 0
	bo = au
aa:
	dr = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if dr == -1 {
		goto ab
	}
	ax = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ax
	ds = Fn1785(m, bn, b+20, b+188, b+48, ax)
	a = m.M
	if ds == 0 {
		goto ac
	}
	dt = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = dt + -1
	i = *(*int32)(unsafe.Add(a, uint32(b)+188))
	bp = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bp {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = bp + 1
ad:
	c = *(*int32)(unsafe.Add(a, uint32(b)+48))
	bq = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bq {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bq + 1
ae:
	br = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = br + 1
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = c
	du = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dv = int32(*(*uint8)(unsafe.Add(a, uint32(du)+87)))
	if dv&32 != 0 {
		goto af
	}
	bs = *(*int32)(unsafe.Add(a, _consts[98]))
	if 1073741823 < bs {
		goto ag
	}
	*(*int32)(unsafe.Add(a, _consts[98])) = bs + 1
ag:
	bt = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bt {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bt + 1
ah:
	X = Fn12723(m, 8)
	a = m.M
	if X == 0 {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = 20190240
	*(*int32)(unsafe.Add(a, uint32(X))) = c
	bu = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(bu)
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 19765972
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = X
	bv = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = bv
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(bu)
	*(*int32)(unsafe.Add(a, uint32(l0))) = bv
aj:
	bG = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bG {
		goto p
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bH
	if bH != 0 {
		goto p
	}
	Fn2144(m, c)
	a = m.M
p:
	bI = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bI {
		q = h
		goto c
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bJ
	if bJ != 0 {
		q = h
		goto c
	}
	Fn2144(m, i)
	a = m.M
	q = h
c:
	aC = *(*int32)(unsafe.Add(a, uint32(b)+16))
	bX = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < bX {
		goto q
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = bY
	if bY != 0 {
		goto q
	}
	Fn2144(m, aC)
	a = m.M
q:
	bZ = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if q == 0 {
		goto ak
	}
	ae = bZ
	b0 = q
al:
	b1 = *(*int32)(unsafe.Add(a, uint32(ae)))
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = b2 + -1
	if b2 != 1 {
		goto h
	}
	G = *(*int32)(unsafe.Add(a, uint32(ae)))
	Fn8868(m, G+8)
	a = m.M
	if G == -1 {
		goto h
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(G)+4))
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = b3 + -1
	if b3 != 1 {
		goto h
	}
	Fn12725(m, G)
	a = m.M
h:
	b4 = b0 + -1
	if b4 != 0 {
		ae = ae + 4
		b0 = b4
		goto al
	}
ak:
	dY = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if dY != 0 {
		Fn12726(m, bZ)
		a = m.M
	}
r:
	cp = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if cp == 0 {
		goto am
	}
	aj = *(*int32)(unsafe.Add(a, uint32(b)))
	cq = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if cq == 0 {
		goto an
	}
	e0 = *(*int64)(unsafe.Add(a, uint32(aj)))
	aM = aj
	cr = cq
	aN = aj + 8
	aR = (e0 ^ -1) & -9187201950435737472
ao:
	if aR != 0 {
		aP = aM
		cv = aN
		am = aR
		goto ap
	}
	cs = aM
	aO = aN
aq:
	ct = aO + 8
	cu = cs + -128
	e1 = *(*int64)(unsafe.Add(a, uint32(aO)))
	cO = -9187201950435737472
	cP = e1 & cO
	if cP == cO {
		cs = cu
		aO = ct
		goto aq
	}
	aP = cu
	cv = ct
	am = cP ^ -9187201950435737472
ap:
	ak = *(*int32)(unsafe.Add(a, uint32(aP-base.I32_wrap_i64(base.I64_ctz(am))<<1&240+-4)))
	eb = 0
	ec = *(*int32)(unsafe.Add(a, _consts[87]))
	if eb < ec {
		goto ar
	}
	Fn8601(m, ak)
	a = m.M
i:
	cy = cr + -1
	if cy != 0 {
		aM = aP
		cr = cy
		aN = cv
		aR = (am + -1) & am
		goto ao
	}
an:
	Fn12725(m, aj-cp<<4+-16)
	a = m.M
am:
	goto S
W:
	if uint32(u) < 15 {
		goto as
	}
	if 536870911 < uint32(u) {
		goto at
	}
	dl = base.I32_div_u_s(u<<3, int32(7))
	v = int32(1) << (uint(32-base.I32_clz(dl+-1)) % 32)
au:
	cG = base.I64_extend_i32_u(bc) * base.I64_extend_i32_u(v)
	if base.I32_wrap_i64(int64(uint64(cG)>>32)) != 0 {
		goto e
	}
	bg = base.I32_wrap_i64(cG)
	if 4294967288 < uint32(bg) {
		goto e
	}
	T = v + 8
	bh = (bg + 7) & -8
	w = T + bh
	if uint32(w) < uint32(T) {
		goto e
	}
	if 2147483640 < uint32(w) {
		goto e
	}
	if 7 < uint32(w) {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = 0
	dm = Fn12730(m, D+12, 8, w)
	a = m.M
	if dm != 0 {
		goto aw
	}
	dn = *(*int32)(unsafe.Add(a, uint32(D)+12))
	at = dn
ax:
	if at != 0 {
		goto ay
	}
aw:
	Fn8571(m, 8, w)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ay:
	bi = at + bh
	if T == 0 {
		goto az
	}
	base.MemoryFill(m, bi, int32(255), T)
az:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	bj = v + -1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bj
	*(*int32)(unsafe.Add(a, uint32(b))) = bi
	if uint32(v) < 9 {
		goto aA
	}
	bk = int32(uint32(v)>>3) * 7
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bk
	goto X
at:
	Fn8594(m, 19643026, 57, 19643056)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
as:
	bd = 4
	be = 8
	if uint32(u) < uint32(bd) {
		goto aC
	}
	bf = u&be + be
aD:
	v = bf
	goto au
aC:
	bf = bd
	goto aD
e:
	Fn8594(m, 19643026, 57, 19643056)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
av:
	do = Fn12722(m, w)
	a = m.M
	at = do
	goto ax
aA:
	bk = bj
	goto aB
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aL
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	goto r
aE:
	Fn8570(m, ab)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ai:
	Fn11121(m, 8, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aF:
	Fn11121(m, 8, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	d9 = m.G0
	l = d9 - 32
	m.G0 = l
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = 81
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = 19590479
	ea = 1
	*(*uint16)(unsafe.Add(a, uint32(l)+28)) = uint16(ea)
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = 19590520
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = l + 12
	Fn11145(m, l+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aG:
	Fn8571(m, 4, V)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	Fn8594(m, 19759052, 35, 19624024)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	bl = Fn12723(m, V)
	a = m.M
	if bl == 0 {
		goto aG
	}
	dp = *(*int32)(unsafe.Add(a, uint32(t)+8))
	W = dp
	bm = U
	au = bl
	goto Z
o:
	d7 = m.G0
	k = d7 - 32
	m.G0 = k
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = 81
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = 19590536
	d8 = 1
	*(*uint16)(unsafe.Add(a, uint32(k)+28)) = uint16(d8)
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = 19590576
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = k + 12
	Fn11145(m, k+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aH:
	goto o
aI:
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	af = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aD = af & F
	eU = *(*int64)(unsafe.Add(a, uint32(j+aD)))
	cH = eU & -9187201950435737472
	if cH != 0 {
		b6 = aD
		cJ = cH
		goto aJ
	}
	b5 = aD
	aE = 8
aK:
	aF = (b5 + aE) & af
	eV = *(*int64)(unsafe.Add(a, uint32(j+aF)))
	cI = eV & -9187201950435737472
	if cI == 0 {
		b5 = aF
		aE = aE + 8
		goto aK
	}
	b6 = aF
	cJ = cI
aJ:
	b7 = (int32(uint32(base.I32_wrap_i64(base.I64_ctz(cJ)))>>3) + b6) & af
	b8 = int32(*(*int8)(unsafe.Add(a, uint32(j+b7))))
	if b8 < 0 {
		ag = b7
		aG = b8
		goto aL
	}
	eW = *(*int64)(unsafe.Add(a, uint32(j)))
	b9 = int32(uint32(base.I32_wrap_i64(base.I64_ctz(eW&-9187201950435737472))) >> 3)
	dZ = int32(*(*uint8)(unsafe.Add(a, uint32(j+b9))))
	ag = b9
	aG = dZ
aL:
	cK = base.I64_extend_i32_u(F)
	ca = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if ca != 0 {
		goto aM
	}
	if aG&1 != 0 {
		goto aN
	}
aM:
	cb = int32(uint32(F) >> 25)
	*(*uint8)(unsafe.Add(a, uint32(j+ag))) = uint8(cb)
	ch = j
	ci = cb
	cj = ag
	ck = j + (ag+-8)&af
	cl = ca - aG&1
aO:
	*(*uint8)(unsafe.Add(a, uint32(ck+8))) = uint8(ci)
	aK = ch - cj<<4
	*(*int32)(unsafe.Add(a, uint32(aK+-4))) = i
	*(*int32)(unsafe.Add(a, uint32(aK+-8))) = br
	*(*int64)(unsafe.Add(a, uint32(aK+-16))) = cK
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cl
	d4 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d4 + 1
	cm = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cm {
		goto s
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cn
	if cn != 0 {
		goto s
	}
	Fn2144(m, c)
	a = m.M
s:
	d5 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	co = *(*int32)(unsafe.Add(a, uint32(b)+16))
	d6 = *(*int32)(unsafe.Add(a, uint32(co)+8))
	if d5 == d6 {
		bn = co
		h = E
		bo = aB
		goto aa
	}
	goto aH
aP:
	dD = *(*int32)(unsafe.Add(a, uint32(b)+52))
	dE = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if h != dE {
		aB = bo
		goto t
	}
	aa = b + 36
	dF = m.G0
	p = dF - 16
	m.G0 = p
	az = 4
	bK = *(*int32)(unsafe.Add(a, uint32(aa)))
	dG = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	bL = bK << 1
	if uint32(az) < uint32(bL) {
		goto aQ
	}
	aA = az
aR:
	bM = 4
	Fn8635(m, p+az, bK, dG, aA, bM, bM)
	a = m.M
	dH = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if dH != 1 {
		goto aS
	}
	dI = *(*int32)(unsafe.Add(a, uint32(p)+8))
	dJ = *(*int32)(unsafe.Add(a, uint32(p)+12))
	Fn8633(m, dI, dJ)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
af:
	Fn9226(m, b+48, b+188, l2, l3)
	a = m.M
	dC = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if dC != 1 {
		goto aP
	}
	eI = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = eI
	eJ = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = eJ
	eK = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = eK
	eL = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = eL
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto aj
ac:
	ay = *(*int32)(unsafe.Add(a, uint32(b)+16))
	bw = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < bw {
		goto u
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = bx
	if bx != 0 {
		goto u
	}
	Fn2144(m, ay)
	a = m.M
u:
	switch h {
	case 0:
		goto aT
	case 1:
		goto aU
	default:
	}
	bC = *(*int32)(unsafe.Add(a, uint32(b)+40))
	bD = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if bD == -1 {
		aL = bC
		goto j
	}
	bE = 32
	dz = m.G0
	bF = dz - 16
	m.G0 = bF
	x = Fn12722(m, bE)
	a = m.M
	if x != 0 {
		goto aV
	}
	Fn8571(m, 4, bE)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aU:
	bA = *(*int32)(unsafe.Add(a, uint32(b)+40))
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	dy = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if dy == 0 {
		aL = bB
		goto j
	}
	Fn12726(m, bA)
	a = m.M
	aL = bB
	goto j
aT:
	Y = Fn12723(m, 8)
	a = m.M
	if Y == 0 {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(Y)+4)) = 34
	*(*int32)(unsafe.Add(a, uint32(Y))) = 19591132
	dw = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if dw != 0 {
		dx = *(*int32)(unsafe.Add(a, uint32(b)+40))
		Fn12726(m, dx)
		a = m.M
	}
	by = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(by)
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 19578008
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = Y
	bz = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = bz
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = by
	*(*int32)(unsafe.Add(a, uint32(l0))) = bz
	goto r
aW:
	eC = *(*int64)(unsafe.Add(a, uint32(b)+180))
	*(*int64)(unsafe.Add(a, uint32(x)+24)) = eC
	eD = *(*int64)(unsafe.Add(a, uint32(b)+172))
	*(*int64)(unsafe.Add(a, uint32(x)+16)) = eD
	eE = *(*int64)(unsafe.Add(a, uint32(b)+164))
	*(*int64)(unsafe.Add(a, uint32(x)+8)) = eE
	eF = *(*int64)(unsafe.Add(a, uint32(b)+156))
	*(*int64)(unsafe.Add(a, uint32(x))) = eF
	dA = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+96)) = uint8(dA)
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bC
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bD
	dB = 39
	*(*uint8)(unsafe.Add(a, uint32(b)+48)) = uint8(dB)
	eG = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(b)+68)) = eG
	eH = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+76)) = eH
	Z = Fn12722(m, 112)
	a = m.M
	if Z != 0 {
		goto aX
	}
	Fn8571(m, 8, 112)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aV:
	m.G0 = bF + 16
	goto aW
aY:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = Z
	goto b
aX:
	*(*int64)(unsafe.Add(a, uint32(Z))) = 4294967297
	base.MemoryCopy(m, Z+8, b+48, int32(104))
	goto aY
t:
	*(*int32)(unsafe.Add(a, uint32(aB+h<<2))) = dD
	E = h + 1
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = E
	F = Fn2165(m, i)
	a = m.M
	if F != -1 {
		goto aI
	}
	dM = 0
	dN = *(*int32)(unsafe.Add(a, _consts[70]))
	bN = dN + 88
	ab = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = dM
	if ab == 0 {
		goto aZ
	}
	dO = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	dP = *(*int32)(unsafe.Add(a, _consts[89]))
	if dP == 2 {
		goto a0
	}
	dQ = 0
	dR = m.G0
	y = dR - 16
	m.G0 = y
	bO = *(*int32)(unsafe.Add(a, _consts[87]))
	*(*int32)(unsafe.Add(a, _consts[87])) = dQ
	bP = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = bP
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = bO
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = b + 239
	dS = *(*int32)(unsafe.Add(a, _consts[89]))
	if dS != 2 {
		goto a1
	}
	Fn4273(m, bP)
	a = m.M
	dT = 0
	*(*int32)(unsafe.Add(a, _consts[87])) = bO
	dU = int32(*(*uint8)(unsafe.Add(a, _consts[88])))
	if dU == dT {
		goto v
	}
	Fn8563(m)
	a = m.M
v:
	m.G0 = y + 16
a0:
	dV = *(*int32)(unsafe.Add(a, _consts[90]))
	if dO == dV {
		goto aE
	}
	ac = b + 200
	bQ = 0
	dW = m.G0
	bR = 48
	d = dW - bR
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = ab
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(bQ)
	*(*uint8)(unsafe.Add(a, uint32(d)+36)) = uint8(bQ)
	dX = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+47)) = uint8(dX)
	Fn11411(m, d+36, d+47)
	a = m.M
	eM = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(ac)+24)) = eM
	eN = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(ac)+16)) = eN
	eO = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(ac)+8)) = eO
	eP = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(ac))) = eP
	m.G0 = d + bR
a2:
	eQ = *(*int64)(unsafe.Add(a, uint32(b)+200))
	bT = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bT {
		goto w
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bU
	if bU != 0 {
		goto w
	}
	Fn2144(m, i)
	a = m.M
w:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = eQ
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	eR = *(*int64)(unsafe.Add(a, uint32(aw)))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = eR
	eS = *(*int64)(unsafe.Add(a, uint32(aw)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = eS
	eT = *(*int64)(unsafe.Add(a, uint32(aw)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = eT
	bV = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bV {
		q = E
		goto c
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bW
	if bW != 0 {
		q = E
		goto c
	}
	Fn2144(m, c)
	a = m.M
	q = E
	goto c
a3:
	dL = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aB = dL
	goto t
aQ:
	aA = bL
	goto aR
aS:
	dK = *(*int32)(unsafe.Add(a, uint32(p)+8))
	*(*int32)(unsafe.Add(a, uint32(aa))) = aA
	*(*int32)(unsafe.Add(a, uint32(aa)+4)) = dK
	m.G0 = p + 16
	goto a3
aZ:
	z = b + 200
	ad = Fn12722(m, 8)
	a = m.M
	if ad != 0 {
		goto a4
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a1:
	Fn11406(m, y+4)
	a = m.M
	goto v
a4:
	*(*int32)(unsafe.Add(a, uint32(ad)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(ad))) = 19765396
	bS = 0
	*(*uint8)(unsafe.Add(a, uint32(z)+28)) = uint8(bS)
	*(*int32)(unsafe.Add(a, uint32(z)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(z)+20)) = ad
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(z)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(z))) = uint8(bS)
	goto a2
aN:
	d0 = Fn9493(m, b)
	a = m.M
	r = *(*int32)(unsafe.Add(a, uint32(b)))
	ah = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aH = ah & base.I32_wrap_i64(cK)
	eX = *(*int64)(unsafe.Add(a, uint32(r+aH)))
	cL = eX & -9187201950435737472
	if cL != 0 {
		cN = cL
		cd = aH
		goto a5
	}
	cc = aH
	aI = 8
a6:
	aJ = (cc + aI) & ah
	eY = *(*int64)(unsafe.Add(a, uint32(r+aJ)))
	cM = eY & -9187201950435737472
	if cM == 0 {
		cc = aJ
		aI = aI + 8
		goto a6
	}
	cN = cM
	cd = aJ
a5:
	ce = (int32(uint32(base.I32_wrap_i64(base.I64_ctz(cN)))>>3) + cd) & ah
	d1 = int32(*(*int8)(unsafe.Add(a, uint32(r+ce))))
	if d1 < 0 {
		ai = ce
		goto a7
	}
	eZ = *(*int64)(unsafe.Add(a, uint32(r)))
	ai = int32(uint32(base.I32_wrap_i64(base.I64_ctz(eZ&-9187201950435737472))) >> 3)
a7:
	cf = r + ai
	d2 = int32(*(*uint8)(unsafe.Add(a, uint32(cf))))
	cg = int32(uint32(F) >> 25)
	*(*uint8)(unsafe.Add(a, uint32(cf))) = uint8(cg)
	d3 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ch = r
	ci = cg
	cj = ai
	ck = r + ah&(ai+-8)
	cl = d3 - d2&1
	goto aO
ar:
	cw = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < cw {
		goto i
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = cx
	if cx != 0 {
		goto i
	}
	Fn2144(m, ak)
	a = m.M
	goto i
d:
	goto g
T:
	al = *(*int32)(unsafe.Add(a, uint32(H)+4))
	ee = 0
	ef = *(*int32)(unsafe.Add(a, _consts[87]))
	if ee < ef {
		goto a8
	}
	Fn8601(m, al)
	a = m.M
	goto g
U:
	cA = *(*int32)(unsafe.Add(a, uint32(H)+8))
	cB = *(*int32)(unsafe.Add(a, uint32(H)+4))
	if cB == 0 {
		goto a9
	}
	aQ = cA
	cC = cB
ba:
	Fn8886(m, aQ)
	a = m.M
	cD = cC + -1
	if cD != 0 {
		aQ = aQ + 24
		cC = cD
		goto ba
	}
a9:
	Fn12725(m, cA)
	a = m.M
	goto g
a8:
	cE = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < cE {
		goto d
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = cF
	if cF != 0 {
		goto d
	}
	Fn2144(m, al)
	a = m.M
	goto d
}
func Fn9808(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var an, a, d, e, j, k, l, ao, ap, n, aq, o, ar, p, as, at int32
	var q, au, r, av, s, aw, t, ax, u, ay, v, az, w, aA, x, aB int32
	var y, aC, z, aD, aE, A, aF, B, aG, C, aH, D, aI, E, aJ, F int32
	var aK, G, aL, H, aM, I, aN, aO, J, aP, K, aQ, L, aR, f, aS int32
	var g, aT, N, aU, O, aV, aW, P, aX, Q, aY, R, aZ, S, a0, a1 int32
	var T, a2, U, a3, V, a4, W, a5, a6, X, a7, Y, a8, Z, a9, aa int32
	var ba, bb, ab, bc, ac, bd, ad, be, ae, bf, af, bg, ag, bh, bi, ah int32
	var bj, ai, bk, h, bl, aj, bm, ak, bn, i, bo, al, bp, am, bq, c int32
	an = m.G0
	a = an - 16
	m.G0 = a
	d = *(*int32)(unsafe.Add(b, uint32(l0)))
	e = d + 8
	j = *(*int32)(unsafe.Add(b, uint32(d)+8))
	if 2 < j {
		k = j + -3
	} else {
		k = 44
	}
	switch k {
	default:
		l = 12
		*(*int32)(unsafe.Add(b, uint32(a)+12)) = d + l
		ao = Fn9327(m, l1, 19618810, 9, a+l, 4768)
		b = m.M
		c = ao
	case 1:
		*(*int32)(unsafe.Add(b, uint32(a)+12)) = d + 16
		ap = Fn9327(m, l1, 19618755, 5, a+12, 4769)
		b = m.M
		c = ap
	case 2:
		n = 12
		*(*int32)(unsafe.Add(b, uint32(a)+12)) = d + n
		aq = Fn9327(m, l1, 19618760, 11, a+n, 4770)
		b = m.M
		c = aq
	case 3:
		o = 12
		*(*int32)(unsafe.Add(b, uint32(a)+12)) = d + o
		ar = Fn9327(m, l1, 19618659, 8, a+o, 4771)
		b = m.M
		c = ar
	case 4:
		p = 12
		*(*int32)(unsafe.Add(b, uint32(a)+12)) = d + p
		as = Fn9327(m, l1, 19582221, 5, a+p, 4772)
		b = m.M
		c = as
	case 5:
		*(*int32)(unsafe.Add(b, uint32(a)+12)) = d + 16
		at = Fn9327(m, l1, 19619808, 11, a+12, 4773)
		b = m.M
		c = at
	case 6:
		q = 12
		*(*int32)(unsafe.Add(b, uint32(a)+12)) = d + q
		au = Fn9327(m, l1, 19619819, 13, a+q, 4774)
		b = m.M
		c = au
	case 7:
		r = 12
		*(*int32)(unsafe.Add(b, uint32(a)+12)) = d + r
		av = Fn9327(m, l1, 19618723, 9, a+r, 4775)
		b = m.M
		c = av
	case 8:
		s = 12
		*(*int32)(unsafe.Add(b, uint32(a)+12)) = d + s
		aw = Fn9327(m, l1, 19580560, 10, a+s, 4776)
		b = m.M
		c = aw
	case 9:
		t = 12
		*(*int32)(unsafe.Add(b, uint32(a)+12)) = d + t
		ax = Fn9327(m, l1, 19618675, 3, a+t, 4777)
		b = m.M
		c = ax
	case 10:
		u = 12
		*(*int32)(unsafe.Add(b, uint32(a)+12)) = d + u
		ay = Fn9327(m, l1, 19619832, 14, a+u, 4778)
		b = m.M
		c = ay
	case 11:
		v = 12
		*(*int32)(unsafe.Add(b, uint32(a)+12)) = d + v
		az = Fn9327(m, l1, 19618667, 3, a+v, 4779)
		b = m.M
		c = az
	case 12:
		w = 12
		*(*int32)(unsafe.Add(b, uint32(a)+12)) = d + w
		aA = Fn9327(m, l1, 19619846, 14, a+w, 4780)
		b = m.M
		c = aA
	case 13:
		x = 12
		*(*int32)(unsafe.Add(b, uint32(a)+12)) = d + x
		aB = Fn9327(m, l1, 19607583, 4, a+x, 4781)
		b = m.M
		c = aB
	case 14:
		y = 12
		*(*int32)(unsafe.Add(b, uint32(a)+12)) = d + y
		aC = Fn9327(m, l1, 19618670, 5, a+y, 4782)
		b = m.M
		c = aC
	case 15:
		z = 16
		*(*int32)(unsafe.Add(b, uint32(a)+12)) = d + z
		aD = Fn9327(m, l1, 19619860, z, a+12, 4783)
		b = m.M
		c = aD
	case 16:
		*(*int32)(unsafe.Add(b, uint32(a)+12)) = d + 16
		aE = Fn9327(m, l1, 19760459, 7, a+12, 4784)
		b = m.M
		c = aE
	case 17:
		A = 12
		*(*int32)(unsafe.Add(b, uint32(a)+12)) = d + A
		aF = Fn9327(m, l1, 19582843, 8, a+A, 4785)
		b = m.M
		c = aF
	case 18:
		B = 12
		*(*int32)(unsafe.Add(b, uint32(a)+12)) = d + B
		aG = Fn9327(m, l1, 19580944, 4, a+B, 4786)
		b = m.M
		c = aG
	case 19:
		C = 12
		*(*int32)(unsafe.Add(b, uint32(a)+12)) = d + C
		aH = Fn9327(m, l1, 19581008, 5, a+C, 4787)
		b = m.M
		c = aH
	case 20:
		D = 12
		*(*int32)(unsafe.Add(b, uint32(a)+12)) = d + D
		aI = Fn9327(m, l1, 19580358, 3, a+D, 4788)
		b = m.M
		c = aI
	case 21:
		E = 12
		*(*int32)(unsafe.Add(b, uint32(a)+12)) = d + E
		aJ = Fn9327(m, l1, 19577863, 5, a+E, 4789)
		b = m.M
		c = aJ
	case 22:
		F = 12
		*(*int32)(unsafe.Add(b, uint32(a)+12)) = d + F
		aK = Fn9327(m, l1, 19618709, 4, a+F, 4790)
		b = m.M
		c = aK
	case 23:
		G = 12
		*(*int32)(unsafe.Add(b, uint32(a)+12)) = d + G
		aL = Fn9327(m, l1, 19618713, 10, a+G, 4791)
		b = m.M
		c = aL
	case 24:
		H = 12
		*(*int32)(unsafe.Add(b, uint32(a)+12)) = d + H
		aM = Fn9327(m, l1, 19580347, 11, a+H, 4792)
		b = m.M
		c = aM
	case 25:
		I = 12
		*(*int32)(unsafe.Add(b, uint32(a)+12)) = d + I
		aN = Fn9327(m, l1, 19580388, 7, a+I, 4793)
		b = m.M
		c = aN
	case 26:
		*(*int32)(unsafe.Add(b, uint32(a)+12)) = e
		aO = Fn9327(m, l1, 20102543, 4, a+12, 4794)
		b = m.M
		c = aO
	case 27:
		J = 12
		*(*int32)(unsafe.Add(b, uint32(a)+12)) = d + J
		aP = Fn9327(m, l1, 19619876, 14, a+J, 4795)
		b = m.M
		c = aP
	case 28:
		K = 12
		*(*int32)(unsafe.Add(b, uint32(a)+12)) = d + K
		aQ = Fn9327(m, l1, 19619890, 13, a+K, 4796)
		b = m.M
		c = aQ
	case 29:
		L = 12
		*(*int32)(unsafe.Add(b, uint32(a)+12)) = d + L
		aR = Fn9327(m, l1, 19619903, 13, a+L, 4797)
		b = m.M
		c = aR
	case 30:
		f = 12
		*(*int32)(unsafe.Add(b, uint32(a)+12)) = d + f
		aS = Fn9327(m, l1, 19618633, f, a+f, 4798)
		b = m.M
		c = aS
	case 31:
		g = 12
		*(*int32)(unsafe.Add(b, uint32(a)+12)) = d + g
		aT = Fn9327(m, l1, 19619916, g, a+g, 4799)
		b = m.M
		c = aT
	case 32:
		N = 12
		*(*int32)(unsafe.Add(b, uint32(a)+12)) = d + N
		aU = Fn9327(m, l1, 20089937, 7, a+N, 4800)
		b = m.M
		c = aU
	case 33:
		O = 12
		*(*int32)(unsafe.Add(b, uint32(a)+12)) = d + O
		aV = Fn9327(m, l1, 19618771, 15, a+O, 4801)
		b = m.M
		c = aV
	case 34:
		*(*int32)(unsafe.Add(b, uint32(a)+12)) = e
		aW = Fn9327(m, l1, 19618786, 8, a+12, 4802)
		b = m.M
		c = aW
	case 35:
		P = 12
		*(*int32)(unsafe.Add(b, uint32(a)+12)) = d + P
		aX = Fn9327(m, l1, 19619928, 7, a+P, 4803)
		b = m.M
		c = aX
	case 36:
		Q = 12
		*(*int32)(unsafe.Add(b, uint32(a)+12)) = d + Q
		aY = Fn9327(m, l1, 19619935, 7, a+Q, 4804)
		b = m.M
		c = aY
	case 37:
		R = 12
		*(*int32)(unsafe.Add(b, uint32(a)+12)) = d + R
		aZ = Fn9327(m, l1, 19619942, 9, a+R, 4805)
		b = m.M
		c = aZ
	case 38:
		S = 12
		*(*int32)(unsafe.Add(b, uint32(a)+12)) = d + S
		a0 = Fn9327(m, l1, 19619951, 9, a+S, 4806)
		b = m.M
		c = a0
	case 39:
		*(*int32)(unsafe.Add(b, uint32(a)+12)) = e
		a1 = Fn9327(m, l1, 19830901, 3, a+12, 4807)
		b = m.M
		c = a1
	case 40:
		T = 12
		*(*int32)(unsafe.Add(b, uint32(a)+12)) = d + T
		a2 = Fn9327(m, l1, 19618678, 5, a+T, 4808)
		b = m.M
		c = a2
	case 41:
		U = 12
		*(*int32)(unsafe.Add(b, uint32(a)+12)) = d + U
		a3 = Fn9327(m, l1, 19619960, 16, a+U, 4809)
		b = m.M
		c = a3
	case 42:
		V = 12
		*(*int32)(unsafe.Add(b, uint32(a)+12)) = d + V
		a4 = Fn9327(m, l1, 19612362, 4, a+V, 4810)
		b = m.M
		c = a4
	case 43:
		W = 12
		*(*int32)(unsafe.Add(b, uint32(a)+12)) = d + W
		a5 = Fn9327(m, l1, 19613804, 4, a+W, 4811)
		b = m.M
		c = a5
	case 44:
		*(*int32)(unsafe.Add(b, uint32(a)+12)) = e
		a6 = Fn9327(m, l1, 19618683, 8, a+12, 4812)
		b = m.M
		c = a6
	case 45:
		X = 12
		*(*int32)(unsafe.Add(b, uint32(a)+12)) = d + X
		a7 = Fn9327(m, l1, 19618700, 9, a+X, 4813)
		b = m.M
		c = a7
	case 46:
		Y = 12
		*(*int32)(unsafe.Add(b, uint32(a)+12)) = d + Y
		a8 = Fn9327(m, l1, 19619976, 9, a+Y, 4814)
		b = m.M
		c = a8
	case 47:
		Z = 12
		*(*int32)(unsafe.Add(b, uint32(a)+12)) = d + Z
		a9 = Fn9327(m, l1, 19619985, 10, a+Z, 4815)
		b = m.M
		c = a9
	case 48:
		aa = 12
		*(*int32)(unsafe.Add(b, uint32(a)+12)) = d + aa
		ba = Fn9327(m, l1, 19619995, 10, a+aa, 4816)
		b = m.M
		c = ba
	case 49:
		*(*int32)(unsafe.Add(b, uint32(a)+12)) = e
		bb = Fn9327(m, l1, 19620005, 8, a+12, 4817)
		b = m.M
		c = bb
	case 50:
		ab = 12
		*(*int32)(unsafe.Add(b, uint32(a)+12)) = d + ab
		bc = Fn9327(m, l1, 19620013, 9, a+ab, 4818)
		b = m.M
		c = bc
	case 51:
		ac = 12
		*(*int32)(unsafe.Add(b, uint32(a)+12)) = d + ac
		bd = Fn9327(m, l1, 19620022, 11, a+ac, 4819)
		b = m.M
		c = bd
	case 52:
		ad = 12
		*(*int32)(unsafe.Add(b, uint32(a)+12)) = d + ad
		be = Fn9327(m, l1, 19618744, 11, a+ad, 4820)
		b = m.M
		c = be
	case 53:
		ae = 12
		*(*int32)(unsafe.Add(b, uint32(a)+12)) = d + ae
		bf = Fn9327(m, l1, 19620033, 5, a+ae, 4821)
		b = m.M
		c = bf
	case 54:
		af = 12
		*(*int32)(unsafe.Add(b, uint32(a)+12)) = d + af
		bg = Fn9327(m, l1, 19620038, 11, a+af, 4822)
		b = m.M
		c = bg
	case 55:
		ag = 12
		*(*int32)(unsafe.Add(b, uint32(a)+12)) = d + ag
		bh = Fn9327(m, l1, 19594188, 9, a+ag, 4823)
		b = m.M
		c = bh
	case 56:
		*(*int32)(unsafe.Add(b, uint32(a)+12)) = d + 16
		bi = Fn9327(m, l1, 19591920, 11, a+12, 4824)
		b = m.M
		c = bi
	case 57:
		ah = 12
		*(*int32)(unsafe.Add(b, uint32(a)+12)) = d + ah
		bj = Fn9327(m, l1, 19614784, 4, a+ah, 4825)
		b = m.M
		c = bj
	case 58:
		ai = 12
		*(*int32)(unsafe.Add(b, uint32(a)+12)) = d + ai
		bk = Fn9327(m, l1, 19579843, 3, a+ai, 4826)
		b = m.M
		c = bk
	case 59:
		h = 12
		*(*int32)(unsafe.Add(b, uint32(a)+12)) = d + h
		bl = Fn9327(m, l1, 19579831, h, a+h, 4827)
		b = m.M
		c = bl
	case 60:
		aj = 12
		*(*int32)(unsafe.Add(b, uint32(a)+12)) = d + aj
		bm = Fn9327(m, l1, 19618732, 4, a+aj, 4828)
		b = m.M
		c = bm
	case 61:
		ak = 12
		*(*int32)(unsafe.Add(b, uint32(a)+12)) = d + ak
		bn = Fn9327(m, l1, 19620049, 13, a+ak, 4829)
		b = m.M
		c = bn
	case 62:
		i = 12
		*(*int32)(unsafe.Add(b, uint32(a)+12)) = d + i
		bo = Fn9327(m, l1, 19610869, i, a+i, 4830)
		b = m.M
		c = bo
	case 63:
		al = 12
		*(*int32)(unsafe.Add(b, uint32(a)+12)) = d + al
		bp = Fn9327(m, l1, 19618803, 7, a+al, 4831)
		b = m.M
		c = bp
	case 64:
		am = 12
		*(*int32)(unsafe.Add(b, uint32(a)+12)) = d + am
		bq = Fn9327(m, l1, 19618651, 8, a+am, 4832)
		b = m.M
		c = bq
	}
	m.G0 = a + 16
	return c
}
func Fn10002(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var cR, cS, b, cT, cU, aK, cV, cW, w, aL, aM, cX, cY, cZ, c0, aN int32
	var r, c1, c2, c3, c4, c5, c6, aO, c7, c8, x, aP, aQ, c9, da, db int32
	var dc, aR, dd, D, de, df, dg, aS, dh, di, y, aT, aU, dj, dk, dl int32
	var dm, aV, dn, do, s, dp, dq, dr, aW, ds, dt, z, aX, aY, du, dv int32
	var dw, dx, ay, p, aZ, dy, j, dz, a0, Z, dA, dB, dC, aa, E, N int32
	var dD, g, dE, a1, dF, a2, a3, a4, a5, h, dG, dH, dI, a6, dJ, dK int32
	var A, a7, a8, dL, dM, dN, dO, a9, dP, k, ba, dQ, az, ab, dR, dS int32
	var dT, F, ac, bb, i, dU, v, dV, dW, bc, bd, ad, be, bf, bg, aA int32
	var B, ae, aB, aC, dX, bh, bi, bj, O, bk, bl, bm, dY, aD, aE, bn int32
	var bo, bp, t, dZ, aF, d0, d1, G, d2, d3, bq, br, d4, u, d5, bs int32
	var d6, d7, c, aG, aH, d8, P, bt, d9, bu, bv, ea, eb, af, ec, bw int32
	var bx, q, aI, ag, ed, C, ee, ef, eg, eh, ei, ej, ek, el, em, by int32
	var bz, bA, Q, bB, bC, bD, bE, bF, bG, bH, en, eo, ep, H, eq, er int32
	var bI, es, et, R, eu, ev, bJ, bK, ew, ah, ex, bL, bM, bN, bO, l int32
	var ey, ez, I, eA, eB, bP, eC, bQ, eD, d, bR, ai, eE, aj, eF, eG int32
	var eH, eI, ak, eJ, eK, bS, bT, bU, eL, S, eM, eN, bV, bW, T, eO int32
	var eP, bX, bY, eQ, al, eR, bZ, b0, b1, b2, n, eS, eT, J, eU, eV int32
	var b3, eW, b4, eX, e, b5, am, eY, an, eZ, e0, e1, e2, ao, e3, e4 int32
	var b6, b7, b8, e5, U, e6, e7, b9, ca, V, e8, e9, cb, cc, fa, ap int32
	var fb, cd, ce, cf, cg, o, fc, fd, K, fe, ff, ch, fg, ci, fh, f int32
	var cj, aq, fi, ar, fj, fk, fl, fm, as, fn, fo, ck, cl, cm, fp, W int32
	var fq, fr, cn, co, X, fs, ft, cp, cq, fu, at, fv, cr, cs, ct, Y int32
	var cu, au, cv, fw, fx, fy, L, cw, cx, fz, fA, fB, cy, cz, cA, aJ int32
	var cB, fC, cC, av, cD, cE, cF, cG, cH, aw, cI, cJ, cK, cL, cM, cN int32
	var ax, cO, cP int32
	var fD, fE, fF, fG, fH, fI, fJ, fK, fL, fM, fN, fO, fP, fQ, fR, fS int64
	var fT, fU, fV, fW, fX, fY, fZ, f0, f1, f2, f3, f4, f5, f6, f7, f8 int64
	var f9, ga, cQ, gb, gc, gd, ge, gf, gg, gh, gi, gj, gk, gl, gm, gn int64
	var gp, gq, gr, gs, gt, gu, gv, gw, gx, gy, gz, gA, gB, gC, gD, gE int64
	var gF, gG, gH, gI, gJ, gK, gL, gM, gN, gO, gP, gQ, gR, gS, gT, gU int64
	var gV, gW, gX, gY, gZ, g0, g1, g2, g3, g4, g5, g6, g7, g8, g9, ha int64
	var hb, hc, hd, he, hf, hg, hh, hi, hj, hk, hl, hm, hn, ho, hp, hq int64
	var hr, hs, ht int64
	_, _, _, _, _, _, _, _, _ = c4, de, dp, dG, d0, eo, ey, eS, fc
	cR = 0
	cS = m.G0
	b = cS - 416
	m.G0 = b
	fD = *(*int64)(unsafe.Add(a, _consts[108]))
	*(*int64)(unsafe.Add(a, uint32(b)+140)) = fD
	cT = *(*int32)(unsafe.Add(a, _consts[109]))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = b + 415
	if cT == 2 {
		aN = 20513636
		goto U
	}
	cU = 20513632
	aK = b + 136
	cV = 0
	cW = m.G0
	w = cW - 32
	m.G0 = w
	aL = *(*int32)(unsafe.Add(a, _consts[87]))
	*(*int32)(unsafe.Add(a, _consts[87])) = cV
	aM = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w)+24)) = aM
	*(*int32)(unsafe.Add(a, uint32(w)+20)) = aL
	cX = *(*int32)(unsafe.Add(a, uint32(aK)+8))
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = cX
	fE = *(*int64)(unsafe.Add(a, uint32(aK)))
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = fE
	cY = *(*int32)(unsafe.Add(a, _consts[109]))
	if cY != 2 {
		goto V
	}
	Fn4273(m, aM)
	a = m.M
	cZ = 0
	*(*int32)(unsafe.Add(a, _consts[87])) = aL
	c0 = int32(*(*uint8)(unsafe.Add(a, _consts[88])))
	if c0 == cZ {
		goto D
	}
	Fn8563(m)
	a = m.M
D:
	m.G0 = w + 32
	aN = 20513636
U:
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	c1 = *(*int32)(unsafe.Add(a, uint32(aN)))
	Fn9338(m, b+16, r, c1)
	a = m.M
	c2 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if c2 != 1 {
		goto W
	}
	fF = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = fF
	fG = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = fG
	fH = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = fH
	fI = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = fI
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
d:
	m.G0 = b + 416
	return
V:
	Fn8670(m, cU, w+8)
	a = m.M
	goto D
W:
	c3 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = c3
	c4 = 0
	fJ = *(*int64)(unsafe.Add(a, _consts[110]))
	*(*int64)(unsafe.Add(a, uint32(b)+140)) = fJ
	c5 = *(*int32)(unsafe.Add(a, _consts[111]))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = b + 415
	if c5 == 2 {
		aR = 20513780
		goto X
	}
	c6 = 20513776
	aO = b + 136
	c7 = 0
	c8 = m.G0
	x = c8 - 32
	m.G0 = x
	aP = *(*int32)(unsafe.Add(a, _consts[87]))
	*(*int32)(unsafe.Add(a, _consts[87])) = c7
	aQ = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(x)+24)) = aQ
	*(*int32)(unsafe.Add(a, uint32(x)+20)) = aP
	c9 = *(*int32)(unsafe.Add(a, uint32(aO)+8))
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = c9
	fK = *(*int64)(unsafe.Add(a, uint32(aO)))
	*(*int64)(unsafe.Add(a, uint32(x)+8)) = fK
	da = *(*int32)(unsafe.Add(a, _consts[111]))
	if da != 2 {
		goto Y
	}
	Fn4273(m, aQ)
	a = m.M
	db = 0
	*(*int32)(unsafe.Add(a, _consts[87])) = aP
	dc = int32(*(*uint8)(unsafe.Add(a, _consts[88])))
	if dc == db {
		goto E
	}
	Fn8563(m)
	a = m.M
E:
	m.G0 = x + 32
	aR = 20513780
X:
	Fn9345(m, b+16, r, aR)
	a = m.M
	dd = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if dd != 1 {
		goto Z
	}
	fL = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = fL
	fM = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = fM
	fN = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = fN
	fO = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = fO
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
b:
	ax = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if ax == 0 {
		goto d
	}
	cO = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < cO {
		goto d
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = cP
	if cP != 0 {
		goto d
	}
	Fn2144(m, ax)
	a = m.M
	goto d
Y:
	Fn8670(m, c6, x+8)
	a = m.M
	goto E
Z:
	D = *(*int32)(unsafe.Add(a, uint32(b)+20))
	de = 0
	fP = *(*int64)(unsafe.Add(a, _consts[112]))
	*(*int64)(unsafe.Add(a, uint32(b)+140)) = fP
	df = *(*int32)(unsafe.Add(a, _consts[113]))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = b + 415
	if df == 2 {
		aV = 20513652
		goto aa
	}
	dg = 20513648
	aS = b + 136
	dh = 0
	di = m.G0
	y = di - 32
	m.G0 = y
	aT = *(*int32)(unsafe.Add(a, _consts[87]))
	*(*int32)(unsafe.Add(a, _consts[87])) = dh
	aU = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(y)+24)) = aU
	*(*int32)(unsafe.Add(a, uint32(y)+20)) = aT
	dj = *(*int32)(unsafe.Add(a, uint32(aS)+8))
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = dj
	fQ = *(*int64)(unsafe.Add(a, uint32(aS)))
	*(*int64)(unsafe.Add(a, uint32(y)+8)) = fQ
	dk = *(*int32)(unsafe.Add(a, _consts[113]))
	if dk != 2 {
		goto ab
	}
	Fn4273(m, aU)
	a = m.M
	dl = 0
	*(*int32)(unsafe.Add(a, _consts[87])) = aT
	dm = int32(*(*uint8)(unsafe.Add(a, _consts[88])))
	if dm == dl {
		goto F
	}
	Fn8563(m)
	a = m.M
F:
	m.G0 = y + 32
	aV = 20513652
aa:
	dn = *(*int32)(unsafe.Add(a, uint32(aV)))
	Fn10080(m, b+16, r, dn)
	a = m.M
	do = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if do != 1 {
		goto ac
	}
	fR = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = fR
	fS = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = fS
	fT = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = fT
	fU = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = fU
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
a:
	bG = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bG {
		goto b
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bH
	if bH != 0 {
		goto b
	}
	Fn2144(m, D)
	a = m.M
	goto b
ab:
	Fn8670(m, dg, y+8)
	a = m.M
	goto F
ad:
	en = int32(*(*uint8)(unsafe.Add(a, uint32(b)+217)))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = s
	eo = 20513704
	ep = m.G0
	H = ep - 16
	m.G0 = H
	gM = *(*int64)(unsafe.Add(a, _consts[120]))
	*(*int64)(unsafe.Add(a, uint32(H)+4)) = gM
	eq = *(*int32)(unsafe.Add(a, _consts[121]))
	*(*int32)(unsafe.Add(a, uint32(H))) = H + 15
	if eq != 2 {
		goto ae
	}
	bI = 20513716
af:
	m.G0 = H + 16
	es = *(*int32)(unsafe.Add(a, uint32(bI)))
	Fn10083(m, b+136, r, es)
	a = m.M
	et = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if et != 1 {
		goto ag
	}
	gN = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = gN
	gO = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = gO
	gP = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = gP
	gQ = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = gQ
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	R = *(*int32)(unsafe.Add(a, uint32(b+128)))
	if R == 0 {
		goto f
	}
	eu = 0
	ev = *(*int32)(unsafe.Add(a, _consts[87]))
	if eu < ev {
		goto ah
	}
	Fn8601(m, R)
	a = m.M
ai:
	ew = 0
	ah = *(*int32)(unsafe.Add(a, uint32(b+124)))
	ex = *(*int32)(unsafe.Add(a, _consts[87]))
	if ew < ex {
		goto aj
	}
	Fn8601(m, ah)
	a = m.M
ak:
	bN = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = bN + -1
	if bN != 1 {
		goto c
	}
r:
	Y = *(*int32)(unsafe.Add(a, uint32(b+120)))
	Fn9752(m, Y+8)
	a = m.M
	if Y == -1 {
		goto c
	}
	cu = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	*(*int32)(unsafe.Add(a, uint32(Y)+4)) = cu + -1
	if cu != 1 {
		goto c
	}
	Fn12725(m, Y)
	a = m.M
c:
	if c == 0 {
		goto s
	}
	cK = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cK {
		goto s
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cL
	if cL != 0 {
		goto s
	}
	Fn2144(m, c)
	a = m.M
s:
	if aE != 0 {
		Fn12726(m, aD)
		a = m.M
	}
	cM = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cM {
		goto b
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cN
	if cN != 0 {
		goto b
	}
	Fn2144(m, g)
	a = m.M
	goto b
ac:
	s = *(*int32)(unsafe.Add(a, uint32(b)+20))
	dp = 0
	fV = *(*int64)(unsafe.Add(a, _consts[114]))
	*(*int64)(unsafe.Add(a, uint32(b)+140)) = fV
	dq = *(*int32)(unsafe.Add(a, _consts[115]))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = b + 415
	if dq == 2 {
		ay = 20513668
		goto al
	}
	dr = 20513664
	aW = b + 136
	ds = 0
	dt = m.G0
	z = dt - 32
	m.G0 = z
	aX = *(*int32)(unsafe.Add(a, _consts[87]))
	*(*int32)(unsafe.Add(a, _consts[87])) = ds
	aY = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(z)+24)) = aY
	*(*int32)(unsafe.Add(a, uint32(z)+20)) = aX
	du = *(*int32)(unsafe.Add(a, uint32(aW)+8))
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = du
	fW = *(*int64)(unsafe.Add(a, uint32(aW)))
	*(*int64)(unsafe.Add(a, uint32(z)+8)) = fW
	dv = *(*int32)(unsafe.Add(a, _consts[115]))
	if dv != 2 {
		goto am
	}
	Fn4273(m, aY)
	a = m.M
	dw = 0
	*(*int32)(unsafe.Add(a, _consts[87])) = aX
	dx = int32(*(*uint8)(unsafe.Add(a, _consts[88])))
	if dx == dw {
		goto G
	}
	Fn8563(m)
	a = m.M
G:
	m.G0 = z + 32
	ay = 20513668
al:
	p = b + 16
	aZ = 0
	dy = m.G0
	j = dy - 64
	m.G0 = j
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = ay
	dz = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = aZ
	a0 = Fn1799(m, r, dz, j+8)
	a = m.M
	if a0 < aZ {
		goto an
	}
	if a0 != 0 {
		goto ao
	}
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = base.I64_extend_i32_u(int32(4722))<<32 | base.I64_extend_i32_u(j+4)
	Fn9433(m, b+24, 16780778, j+8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p))) = 1
e:
	m.G0 = j + 64
	dD = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if dD != 1 {
		goto ap
	}
	f1 = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = f1
	f2 = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = f2
	f3 = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = f3
	f4 = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = f4
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
t:
	if s == 0 {
		goto a
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < a4 {
		goto a
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = a5
	if a5 == 0 {
		goto H
	}
	goto a
am:
	Fn8670(m, dr, z+8)
	a = m.M
	goto G
aq:
	Fn8570(m, Z)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ao:
	E = *(*int32)(unsafe.Add(a, uint32(j)+8))
	N = *(*int32)(unsafe.Add(a, uint32(E)))
	if N < 1073741824 {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = 0
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = E
	goto e
an:
	Z = Fn4125(m)
	a = m.M
	if Z == 0 {
		goto as
	}
	dA = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	dB = *(*int32)(unsafe.Add(a, _consts[89]))
	if dB == 2 {
		goto at
	}
	Fn8564(m, j+63)
	a = m.M
at:
	dC = *(*int32)(unsafe.Add(a, _consts[90]))
	if dA == dC {
		goto aq
	}
	Fn8565(m, j+24, Z)
	a = m.M
au:
	*(*int32)(unsafe.Add(a, uint32(p))) = 1
	aa = j + 24
	fX = *(*int64)(unsafe.Add(a, uint32(aa)+24))
	*(*int64)(unsafe.Add(a, uint32(p)+32)) = fX
	fY = *(*int64)(unsafe.Add(a, uint32(aa)+16))
	*(*int64)(unsafe.Add(a, uint32(p)+24)) = fY
	fZ = *(*int64)(unsafe.Add(a, uint32(aa)+8))
	*(*int64)(unsafe.Add(a, uint32(p)+16)) = fZ
	f0 = *(*int64)(unsafe.Add(a, uint32(aa)))
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = f0
	goto e
as:
	Fn8566(m, j+24)
	a = m.M
	goto au
ar:
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(p))) = 0
	*(*int32)(unsafe.Add(a, uint32(E))) = N + 1
	if N == 1073741823 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = N
	if N != 0 {
		goto e
	}
	Fn2144(m, E)
	a = m.M
	goto e
H:
	Fn2144(m, s)
	a = m.M
	goto a
av:
	h = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	dG = 0
	f9 = *(*int64)(unsafe.Add(a, _consts[116]))
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = f9
	dH = *(*int32)(unsafe.Add(a, _consts[117]))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b + 415
	if dH == 2 {
		a9 = 20513684
		goto aw
	}
	dI = 20513680
	a6 = b + 16
	dJ = 0
	dK = m.G0
	A = dK - 32
	m.G0 = A
	a7 = *(*int32)(unsafe.Add(a, _consts[87]))
	*(*int32)(unsafe.Add(a, _consts[87])) = dJ
	a8 = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(A)+24)) = a8
	*(*int32)(unsafe.Add(a, uint32(A)+20)) = a7
	dL = *(*int32)(unsafe.Add(a, uint32(a6)+8))
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = dL
	ga = *(*int64)(unsafe.Add(a, uint32(a6)))
	*(*int64)(unsafe.Add(a, uint32(A)+8)) = ga
	dM = *(*int32)(unsafe.Add(a, _consts[117]))
	if dM != 2 {
		goto ax
	}
	Fn4273(m, a8)
	a = m.M
	dN = 0
	*(*int32)(unsafe.Add(a, _consts[87])) = a7
	dO = int32(*(*uint8)(unsafe.Add(a, _consts[88])))
	if dO == dN {
		goto I
	}
	Fn8563(m)
	a = m.M
I:
	m.G0 = A + 32
	a9 = 20513684
aw:
	dP = *(*int32)(unsafe.Add(a, uint32(a9)))
	k = Fn2167(m, D, dP)
	a = m.M
	if k != 0 {
		goto ay
	}
	ba = 16
	dQ = m.G0
	az = dQ - ba
	m.G0 = az
	ab = Fn4125(m)
	a = m.M
	if ab == 0 {
		cQ = 0
		goto az
	}
	dR = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	dS = *(*int32)(unsafe.Add(a, _consts[89]))
	if dS == 2 {
		goto aA
	}
	Fn8564(m, az+15)
	a = m.M
aA:
	dT = *(*int32)(unsafe.Add(a, _consts[90]))
	if dR == dT {
		goto aB
	}
	Fn8565(m, b+24, ab)
	a = m.M
	cQ = 1
az:
	*(*int64)(unsafe.Add(a, uint32(b+ba))) = cQ
	m.G0 = az + 16
	gb = *(*int64)(unsafe.Add(a, uint32(b)+16))
	if gb != 1 {
		goto aC
	}
	gc = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = gc
	gd = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = gd
	ge = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = ge
	gf = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = gf
aD:
	gg = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = gg
	gh = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = gh
	gi = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = gi
	gj = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = gj
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
u:
	bj = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = bj + -1
	if bj != 1 {
		goto v
	}
	O = *(*int32)(unsafe.Add(a, uint32(b+12)))
	Fn9752(m, O+8)
	a = m.M
	if O == -1 {
		goto v
	}
	bk = *(*int32)(unsafe.Add(a, uint32(O)+4))
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = bk + -1
	if bk != 1 {
		goto v
	}
	Fn12725(m, O)
	a = m.M
v:
	bl = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bl {
		goto g
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bm
	if bm == 0 {
		goto J
	}
g:
	if s == 0 {
		goto a
	}
	bE = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bE {
		goto a
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bF
	if bF != 0 {
		goto a
	}
	goto H
ap:
	g = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g
	dE = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if dE != 0 {
		goto aE
	}
	a1 = 0
aF:
	Fn9804(m, b+16, b+8, a1, l2)
	a = m.M
	dF = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if dF != 1 {
		goto av
	}
	f5 = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = f5
	f6 = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = f6
	f7 = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = f7
	f8 = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = f8
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	a2 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a2 {
		goto t
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a3
	if a3 != 0 {
		goto t
	}
	Fn2144(m, g)
	a = m.M
	goto t
aE:
	a1 = b + 4
	goto aF
ax:
	Fn8670(m, dI, A+8)
	a = m.M
	goto I
J:
	Fn2144(m, g)
	a = m.M
	goto g
aG:
	dY = *(*int32)(unsafe.Add(a, uint32(b)+148))
	aD = *(*int32)(unsafe.Add(a, uint32(b)+144))
	aE = *(*int32)(unsafe.Add(a, uint32(b)+140))
	bn = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bn {
		goto K
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bo
	if bo != 0 {
		goto K
	}
	Fn2144(m, k)
	a = m.M
K:
	bp = 0
	t = b + 136
	dZ = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if dZ != 0 {
		goto aH
	}
	aF = bp
aI:
	d0 = 20513688
	d1 = m.G0
	G = d1 - 16
	m.G0 = G
	gt = *(*int64)(unsafe.Add(a, _consts[118]))
	*(*int64)(unsafe.Add(a, uint32(G)+4)) = gt
	d2 = *(*int32)(unsafe.Add(a, _consts[119]))
	*(*int32)(unsafe.Add(a, uint32(G))) = G + 15
	if d2 != 2 {
		goto aJ
	}
	bq = 20513700
aK:
	m.G0 = G + 16
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	d4 = m.G0
	u = d4 - 48
	m.G0 = u
	Fn9339(m, u+8, r, br)
	a = m.M
	d5 = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if d5 != 1 {
		goto aL
	}
	gu = *(*int64)(unsafe.Add(a, uint32(u)+40))
	*(*int64)(unsafe.Add(a, uint32(t)+32)) = gu
	gv = *(*int64)(unsafe.Add(a, uint32(u)+32))
	*(*int64)(unsafe.Add(a, uint32(t)+24)) = gv
	gw = *(*int64)(unsafe.Add(a, uint32(u)+24))
	*(*int64)(unsafe.Add(a, uint32(t)+16)) = gw
	gx = *(*int64)(unsafe.Add(a, uint32(u)+16))
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = gx
	*(*int32)(unsafe.Add(a, uint32(t))) = 1
w:
	m.G0 = u + 48
	d7 = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if d7 != 1 {
		goto aM
	}
	gy = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = gy
	gz = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = gz
	gA = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = gA
	gB = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = gB
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
h:
	if aE != 0 {
		Fn12726(m, aD)
		a = m.M
	}
	bA = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = bA + -1
	if bA != 1 {
		goto x
	}
	Q = *(*int32)(unsafe.Add(a, uint32(b+12)))
	Fn9752(m, Q+8)
	a = m.M
	if Q == -1 {
		goto x
	}
	bB = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = bB + -1
	if bB != 1 {
		goto x
	}
	Fn12725(m, Q)
	a = m.M
x:
	bC = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bC {
		goto g
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bD
	if bD != 0 {
		goto g
	}
	goto J
ay:
	i = b + 136
	dU = m.G0
	v = dU - 48
	m.G0 = v
	dV = *(*int32)(unsafe.Add(a, uint32(k)+4))
	dW = int32(*(*uint8)(unsafe.Add(a, uint32(dV)+87)))
	if dW&16 != 0 {
		goto aN
	}
	bc = *(*int32)(unsafe.Add(a, _consts[68]))
	if 1073741823 < bc {
		goto aO
	}
	*(*int32)(unsafe.Add(a, _consts[68])) = bc + 1
aO:
	bd = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bd {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = bd + 1
aP:
	ad = Fn12722(m, 8)
	a = m.M
	if ad == 0 {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(ad)+4)) = 20225472
	*(*int32)(unsafe.Add(a, uint32(ad))) = k
	be = 0
	*(*uint8)(unsafe.Add(a, uint32(i)+36)) = uint8(be)
	*(*int32)(unsafe.Add(a, uint32(i)+32)) = 19765972
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = ad
	bf = 1
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = bf
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(i)+8)) = uint8(be)
	aC = bf
L:
	*(*int32)(unsafe.Add(a, uint32(i))) = aC
	m.G0 = v + 48
	dX = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if dX != 1 {
		goto aG
	}
	gp = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = gp
	gq = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = gq
	gr = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = gr
	gs = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = gs
	bh = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bh {
		goto u
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bi
	if bi != 0 {
		goto u
	}
	Fn2144(m, k)
	a = m.M
	goto u
aB:
	Fn8570(m, ab)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aC:
	F = b + 376
	ac = Fn12722(m, 8)
	a = m.M
	if ac != 0 {
		goto aR
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aS:
	goto aD
aR:
	*(*int32)(unsafe.Add(a, uint32(ac)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(ac))) = 19765396
	bb = 0
	*(*uint8)(unsafe.Add(a, uint32(F)+28)) = uint8(bb)
	*(*int32)(unsafe.Add(a, uint32(F)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(F)+20)) = ac
	*(*int32)(unsafe.Add(a, uint32(F)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(F)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(F))) = uint8(bb)
	goto aS
aT:
	Fn8633(m, 1, B)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aQ:
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aN:
	*(*int32)(unsafe.Add(a, uint32(v)+44)) = 0
	bg = Fn3114(m, k, v+44)
	a = m.M
	if bg == 0 {
		Fn8616(m, v+8)
		a = m.M
		gk = *(*int64)(unsafe.Add(a, uint32(v)+8))
		*(*int64)(unsafe.Add(a, uint32(i)+8)) = gk
		aA = v + 16
		gl = *(*int64)(unsafe.Add(a, uint32(aA)))
		*(*int64)(unsafe.Add(a, uint32(i)+16)) = gl
		gm = *(*int64)(unsafe.Add(a, uint32(aA)+8))
		*(*int64)(unsafe.Add(a, uint32(i)+24)) = gm
		gn = *(*int64)(unsafe.Add(a, uint32(aA)+16))
		*(*int64)(unsafe.Add(a, uint32(i)+32)) = gn
		aC = 1
		goto L
	}
	B = *(*int32)(unsafe.Add(a, uint32(v)+44))
	if B != 0 {
		goto aU
	}
	aB = 1
M:
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = B
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = aB
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = B
	aC = 0
	goto L
aU:
	ae = Fn12722(m, B)
	a = m.M
	if ae == 0 {
		goto aT
	}
	if B == 0 {
		aB = ae
		goto M
	}
	base.MemoryCopy(m, ae, bg, B)
	aB = ae
	goto M
aH:
	aF = b + 4
	goto aI
aJ:
	d3 = Fn8648(m, 20513696, G)
	a = m.M
	bq = d3
	goto aK
aL:
	bs = *(*int32)(unsafe.Add(a, uint32(u)+12))
	if bs != 0 {
		*(*int32)(unsafe.Add(a, uint32(t))) = 0
		*(*int32)(unsafe.Add(a, uint32(t)+4)) = bs
		goto w
	}
	if aF != 0 {
		d6 = *(*int32)(unsafe.Add(a, uint32(aF)))
		Fn9339(m, t, d6, br)
		a = m.M
		goto w
	}
	*(*int64)(unsafe.Add(a, uint32(t))) = 0
	goto w
aM:
	c = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if c != 0 {
		goto aV
	}
	q = bp
	aI = cR
aW:
	ag = b + 216
	ed = m.G0
	C = ed - 16
	m.G0 = C
	if q == 0 {
		goto N
	}
	switch aI + -5 {
	case 0:
		goto aX
	case 1:
		goto aY
	default:
	case 13:
		goto aZ
	}
y:
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = aI
	*(*int32)(unsafe.Add(a, uint32(C))) = q
	*(*int64)(unsafe.Add(a, uint32(C)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(C)
	Fn9351(m, b+224, 16779815, C+8)
	a = m.M
	ek = 1
	*(*uint8)(unsafe.Add(a, uint32(ag))) = uint8(ek)
z:
	m.G0 = C + 16
	em = int32(*(*uint8)(unsafe.Add(a, uint32(b)+216)))
	if em == 0 {
		goto ad
	}
	gI = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = gI
	gJ = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = gJ
	gK = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = gK
	gL = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = gL
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	if c == 0 {
		goto A
	}
	by = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < by {
		goto A
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bz
	if bz != 0 {
		goto A
	}
	Fn2144(m, c)
	a = m.M
A:
	goto h
aV:
	aG = b + 176
	aH = 0
	d8 = m.G0
	P = d8 - 16
	m.G0 = P
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = aH
	bt = Fn3114(m, c, P+12)
	a = m.M
	if bt == aH {
		goto a0
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(P)+12))
	*(*int32)(unsafe.Add(a, uint32(aG)+8)) = d9
	*(*int32)(unsafe.Add(a, uint32(aG)+4)) = bt
	bu = aH
a1:
	*(*int32)(unsafe.Add(a, uint32(aG))) = bu
	m.G0 = P + 16
	bv = *(*int32)(unsafe.Add(a, uint32(b)+184))
	ea = *(*int32)(unsafe.Add(a, uint32(b)+176))
	if ea&1 != 0 {
		goto a2
	}
	eb = *(*int32)(unsafe.Add(a, uint32(b)+180))
	q = eb
	aI = bv
	goto aW
a0:
	Fn8616(m, b+184)
	a = m.M
	bu = 1
	goto a1
a2:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = bv
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	af = b + 188
	ec = *(*int32)(unsafe.Add(a, uint32(af)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = ec
	gC = *(*int64)(unsafe.Add(a, uint32(af)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = gC
	gD = *(*int64)(unsafe.Add(a, uint32(af)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = gD
	gE = *(*int64)(unsafe.Add(a, uint32(af)))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = gE
	bw = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bw {
		goto h
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bx
	if bx != 0 {
		goto h
	}
	Fn2144(m, c)
	a = m.M
	goto h
a3:
	el = 512
	*(*uint16)(unsafe.Add(a, uint32(ag))) = uint16(el)
	goto z
aZ:
	gF = *(*int64)(unsafe.Add(a, uint32(q)))
	gG = *(*int64)(unsafe.Add(a, uint32(q+8)))
	gH = int64(*(*uint16)(unsafe.Add(a, uint32(q+16))))
	if gF^8319100054835197299|(gG^7164771209973754157)|(gH^29541) == 0 {
		goto a3
	}
	goto y
N:
	ej = 256
	*(*uint16)(unsafe.Add(a, uint32(ag))) = uint16(ej)
	goto z
aX:
	eh = *(*int32)(unsafe.Add(a, uint32(q)))
	ei = int32(*(*uint8)(unsafe.Add(a, uint32(q+4))))
	if eh^1702258030|(ei^114) != 0 {
		goto y
	}
	goto N
aY:
	ee = *(*int32)(unsafe.Add(a, uint32(q)))
	ef = int32(*(*uint16)(unsafe.Add(a, uint32(q+4))))
	if ee^1635216481|(ef^29561) != 0 {
		goto y
	}
	eg = 0
	*(*uint16)(unsafe.Add(a, uint32(ag))) = uint16(eg)
	goto z
ae:
	er = Fn8648(m, 20513712, H)
	a = m.M
	bI = er
	goto af
a4:
	au = 2
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(b)+337)))
	fw = *(*int32)(unsafe.Add(a, _consts[122]))
	if fw == au {
		goto a5
	}
	fx = 0
	fy = m.G0
	L = fy - 16
	m.G0 = L
	cw = *(*int32)(unsafe.Add(a, _consts[87]))
	*(*int32)(unsafe.Add(a, _consts[87])) = fx
	cx = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = cx
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = cw
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = b + 415
	fz = *(*int32)(unsafe.Add(a, _consts[122]))
	if fz != 2 {
		goto a6
	}
	Fn4273(m, cx)
	a = m.M
	fA = 0
	*(*int32)(unsafe.Add(a, _consts[87])) = cw
	fB = int32(*(*uint8)(unsafe.Add(a, _consts[88])))
	if fB == fA {
		goto O
	}
	Fn8563(m)
	a = m.M
O:
	m.G0 = L + 16
a5:
	if b2 == au {
		goto a7
	}
	cy = b2
a8:
	if cg == au {
		goto a9
	}
	cz = cg
ba:
	if cv == au {
		goto bb
	}
	cA = cv
bc:
	aJ = *(*int32)(unsafe.Add(a, _consts[123]))
	cB = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < cB {
		cC = aJ
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = cB + 1
	fC = *(*int32)(unsafe.Add(a, _consts[123]))
	cC = fC
bd:
	*(*uint8)(unsafe.Add(a, uint32(b)+55)) = uint8(en)
	*(*uint8)(unsafe.Add(a, uint32(b)+54)) = uint8(cA)
	*(*uint8)(unsafe.Add(a, uint32(b)+53)) = uint8(cz)
	*(*uint8)(unsafe.Add(a, uint32(b)+52)) = uint8(cy)
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bO
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = cC
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = dY
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aD
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aE
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 7
	av = Fn12722(m, 112)
	a = m.M
	if av != 0 {
		goto be
	}
	Fn8571(m, 8, 112)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ag:
	bO = *(*int32)(unsafe.Add(a, uint32(b)+140))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bO
	l = b + 256
	ey = 20513720
	ez = m.G0
	I = ez - 16
	m.G0 = I
	gR = *(*int64)(unsafe.Add(a, _consts[124]))
	*(*int64)(unsafe.Add(a, uint32(I)+4)) = gR
	eA = *(*int32)(unsafe.Add(a, _consts[125]))
	*(*int32)(unsafe.Add(a, uint32(I))) = I + 15
	if eA != 2 {
		goto bf
	}
	bP = 20513732
bg:
	m.G0 = I + 16
	eC = *(*int32)(unsafe.Add(a, uint32(bP)))
	bQ = 0
	eD = m.G0
	d = eD - 96
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = bQ
	bR = Fn1799(m, r, eC, d+44)
	a = m.M
	if bR < bQ {
		goto bh
	}
	if bR == 0 {
		goto bi
	}
	ai = *(*int32)(unsafe.Add(a, uint32(d)+44))
	Fn8690(m, d, ai)
	a = m.M
	eE = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if eE == 0 {
		goto bj
	}
	gS = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(l)+32)) = gS
	gT = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(l)+24)) = gT
	gU = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(l)+16)) = gU
	gV = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = gV
	bS = 1
bk:
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(bS)
	bT = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < bT {
		goto i
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = bU
	if bU != 0 {
		goto i
	}
	Fn2144(m, ai)
	a = m.M
i:
	m.G0 = d + 96
	eL = int32(*(*uint8)(unsafe.Add(a, uint32(b)+256)))
	if eL != 1 {
		goto bl
	}
	g0 = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = g0
	g1 = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = g1
	g2 = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = g2
	g3 = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = g3
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	S = *(*int32)(unsafe.Add(a, uint32(b+132)))
	if S == 0 {
		goto j
	}
	eM = 0
	eN = *(*int32)(unsafe.Add(a, _consts[87]))
	if eM < eN {
		goto bm
	}
	Fn8601(m, S)
	a = m.M
bn:
	T = *(*int32)(unsafe.Add(a, uint32(b+128)))
	if T == 0 {
		goto k
	}
	eO = 0
	eP = *(*int32)(unsafe.Add(a, _consts[87]))
	if eO < eP {
		goto bo
	}
	Fn8601(m, T)
	a = m.M
bp:
	eQ = 0
	al = *(*int32)(unsafe.Add(a, uint32(b+124)))
	eR = *(*int32)(unsafe.Add(a, _consts[87]))
	if eQ < eR {
		goto bq
	}
	Fn8601(m, al)
	a = m.M
br:
	b1 = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = b1 + -1
	if b1 != 1 {
		goto c
	}
	goto r
f:
	goto ai
ah:
	bJ = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bJ {
		goto f
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bK
	if bK != 0 {
		goto f
	}
	Fn2144(m, R)
	a = m.M
	goto f
aj:
	bL = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < bL {
		goto P
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = bM
	if bM != 0 {
		goto P
	}
	Fn2144(m, ah)
	a = m.M
P:
	goto ak
bf:
	eB = Fn8648(m, 20513728, I)
	a = m.M
	bP = eB
	goto bg
bs:
	Fn8570(m, aj)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bj:
	eK = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	*(*uint8)(unsafe.Add(a, uint32(l)+1)) = uint8(eK)
	bS = 0
	goto bk
bi:
	eJ = 512
	*(*uint16)(unsafe.Add(a, uint32(l))) = uint16(eJ)
	goto i
bh:
	aj = Fn4125(m)
	a = m.M
	if aj == 0 {
		goto bt
	}
	eF = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	eG = *(*int32)(unsafe.Add(a, _consts[89]))
	if eG == 2 {
		goto bu
	}
	Fn8564(m, d+95)
	a = m.M
bu:
	eH = *(*int32)(unsafe.Add(a, _consts[90]))
	if eF == eH {
		goto bs
	}
	Fn8565(m, d+56, aj)
	a = m.M
bv:
	eI = 1
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(eI)
	ak = d + 56
	gW = *(*int64)(unsafe.Add(a, uint32(ak)+24))
	*(*int64)(unsafe.Add(a, uint32(l)+32)) = gW
	gX = *(*int64)(unsafe.Add(a, uint32(ak)+16))
	*(*int64)(unsafe.Add(a, uint32(l)+24)) = gX
	gY = *(*int64)(unsafe.Add(a, uint32(ak)+8))
	*(*int64)(unsafe.Add(a, uint32(l)+16)) = gY
	gZ = *(*int64)(unsafe.Add(a, uint32(ak)))
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = gZ
	goto i
bt:
	Fn8566(m, d+56)
	a = m.M
	goto bv
bl:
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+257)))
	n = b + 296
	eS = 20513736
	eT = m.G0
	J = eT - 16
	m.G0 = J
	g4 = *(*int64)(unsafe.Add(a, _consts[126]))
	*(*int64)(unsafe.Add(a, uint32(J)+4)) = g4
	eU = *(*int32)(unsafe.Add(a, _consts[127]))
	*(*int32)(unsafe.Add(a, uint32(J))) = J + 15
	if eU != 2 {
		goto bw
	}
	b3 = 20513748
bx:
	m.G0 = J + 16
	eW = *(*int32)(unsafe.Add(a, uint32(b3)))
	b4 = 0
	eX = m.G0
	e = eX - 96
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = b4
	b5 = Fn1799(m, r, eW, e+44)
	a = m.M
	if b5 < b4 {
		goto by
	}
	if b5 == 0 {
		goto bz
	}
	am = *(*int32)(unsafe.Add(a, uint32(e)+44))
	Fn8690(m, e, am)
	a = m.M
	eY = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if eY == 0 {
		goto bA
	}
	g5 = *(*int64)(unsafe.Add(a, uint32(e)+32))
	*(*int64)(unsafe.Add(a, uint32(n)+32)) = g5
	g6 = *(*int64)(unsafe.Add(a, uint32(e)+24))
	*(*int64)(unsafe.Add(a, uint32(n)+24)) = g6
	g7 = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(n)+16)) = g7
	g8 = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = g8
	b6 = 1
bB:
	*(*uint8)(unsafe.Add(a, uint32(n))) = uint8(b6)
	b7 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < b7 {
		goto l
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = b8
	if b8 != 0 {
		goto l
	}
	Fn2144(m, am)
	a = m.M
l:
	m.G0 = e + 96
	e5 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+296)))
	if e5 != 1 {
		goto bC
	}
	hd = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = hd
	he = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = he
	hf = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = hf
	hg = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = hg
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	U = *(*int32)(unsafe.Add(a, uint32(b+132)))
	if U == 0 {
		goto m
	}
	e6 = 0
	e7 = *(*int32)(unsafe.Add(a, _consts[87]))
	if e6 < e7 {
		goto bD
	}
	Fn8601(m, U)
	a = m.M
bE:
	V = *(*int32)(unsafe.Add(a, uint32(b+128)))
	if V == 0 {
		goto n
	}
	e8 = 0
	e9 = *(*int32)(unsafe.Add(a, _consts[87]))
	if e8 < e9 {
		goto bF
	}
	Fn8601(m, V)
	a = m.M
bG:
	fa = 0
	ap = *(*int32)(unsafe.Add(a, uint32(b+124)))
	fb = *(*int32)(unsafe.Add(a, _consts[87]))
	if fa < fb {
		goto bH
	}
	Fn8601(m, ap)
	a = m.M
bI:
	cf = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = cf + -1
	if cf == 1 {
		goto r
	}
	goto c
j:
	goto bn
bm:
	bV = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bV {
		goto j
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bW
	if bW != 0 {
		goto j
	}
	Fn2144(m, S)
	a = m.M
	goto j
k:
	goto bp
bo:
	bX = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bX {
		goto k
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = bY
	if bY != 0 {
		goto k
	}
	Fn2144(m, T)
	a = m.M
	goto k
bq:
	bZ = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < bZ {
		goto Q
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = b0
	if b0 != 0 {
		goto Q
	}
	Fn2144(m, al)
	a = m.M
Q:
	goto br
bw:
	eV = Fn8648(m, 20513744, J)
	a = m.M
	b3 = eV
	goto bx
bJ:
	Fn8570(m, an)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bA:
	e4 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	*(*uint8)(unsafe.Add(a, uint32(n)+1)) = uint8(e4)
	b6 = 0
	goto bB
bz:
	e3 = 512
	*(*uint16)(unsafe.Add(a, uint32(n))) = uint16(e3)
	goto l
by:
	an = Fn4125(m)
	a = m.M
	if an == 0 {
		goto bK
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(an)+4))
	e0 = *(*int32)(unsafe.Add(a, _consts[89]))
	if e0 == 2 {
		goto bL
	}
	Fn8564(m, e+95)
	a = m.M
bL:
	e1 = *(*int32)(unsafe.Add(a, _consts[90]))
	if eZ == e1 {
		goto bJ
	}
	Fn8565(m, e+56, an)
	a = m.M
bM:
	e2 = 1
	*(*uint8)(unsafe.Add(a, uint32(n))) = uint8(e2)
	ao = e + 56
	g9 = *(*int64)(unsafe.Add(a, uint32(ao)+24))
	*(*int64)(unsafe.Add(a, uint32(n)+32)) = g9
	ha = *(*int64)(unsafe.Add(a, uint32(ao)+16))
	*(*int64)(unsafe.Add(a, uint32(n)+24)) = ha
	hb = *(*int64)(unsafe.Add(a, uint32(ao)+8))
	*(*int64)(unsafe.Add(a, uint32(n)+16)) = hb
	hc = *(*int64)(unsafe.Add(a, uint32(ao)))
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = hc
	goto l
bK:
	Fn8566(m, e+56)
	a = m.M
	goto bM
bC:
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(b)+297)))
	o = b + 336
	fc = 20513752
	fd = m.G0
	K = fd - 16
	m.G0 = K
	hh = *(*int64)(unsafe.Add(a, _consts[128]))
	*(*int64)(unsafe.Add(a, uint32(K)+4)) = hh
	fe = *(*int32)(unsafe.Add(a, _consts[129]))
	*(*int32)(unsafe.Add(a, uint32(K))) = K + 15
	if fe != 2 {
		goto bN
	}
	ch = 20513764
bO:
	m.G0 = K + 16
	fg = *(*int32)(unsafe.Add(a, uint32(ch)))
	ci = 0
	fh = m.G0
	f = fh - 96
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+44)) = ci
	cj = Fn1799(m, r, fg, f+44)
	a = m.M
	if cj < ci {
		goto bP
	}
	if cj == 0 {
		goto bQ
	}
	aq = *(*int32)(unsafe.Add(a, uint32(f)+44))
	Fn8690(m, f, aq)
	a = m.M
	fi = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if fi == 0 {
		goto bR
	}
	hi = *(*int64)(unsafe.Add(a, uint32(f)+32))
	*(*int64)(unsafe.Add(a, uint32(o)+32)) = hi
	hj = *(*int64)(unsafe.Add(a, uint32(f)+24))
	*(*int64)(unsafe.Add(a, uint32(o)+24)) = hj
	hk = *(*int64)(unsafe.Add(a, uint32(f)+16))
	*(*int64)(unsafe.Add(a, uint32(o)+16)) = hk
	hl = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = hl
	ck = 1
bS:
	*(*uint8)(unsafe.Add(a, uint32(o))) = uint8(ck)
	cl = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < cl {
		goto o
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = cm
	if cm != 0 {
		goto o
	}
	Fn2144(m, aq)
	a = m.M
o:
	m.G0 = f + 96
	fp = int32(*(*uint8)(unsafe.Add(a, uint32(b)+336)))
	if fp != 1 {
		goto a4
	}
	hq = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = hq
	hr = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = hr
	hs = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = hs
	ht = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ht
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	W = *(*int32)(unsafe.Add(a, uint32(b+132)))
	if W == 0 {
		goto p
	}
	fq = 0
	fr = *(*int32)(unsafe.Add(a, _consts[87]))
	if fq < fr {
		goto bT
	}
	Fn8601(m, W)
	a = m.M
bU:
	X = *(*int32)(unsafe.Add(a, uint32(b+128)))
	if X == 0 {
		goto q
	}
	fs = 0
	ft = *(*int32)(unsafe.Add(a, _consts[87]))
	if fs < ft {
		goto bV
	}
	Fn8601(m, X)
	a = m.M
bW:
	fu = 0
	at = *(*int32)(unsafe.Add(a, uint32(b+124)))
	fv = *(*int32)(unsafe.Add(a, _consts[87]))
	if fu < fv {
		goto bX
	}
	Fn8601(m, at)
	a = m.M
bY:
	ct = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = ct + -1
	if ct != 1 {
		goto c
	}
	goto r
m:
	goto bE
bD:
	b9 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < b9 {
		goto m
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = ca
	if ca != 0 {
		goto m
	}
	Fn2144(m, U)
	a = m.M
	goto m
n:
	goto bG
bF:
	cb = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < cb {
		goto n
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = cc
	if cc != 0 {
		goto n
	}
	Fn2144(m, V)
	a = m.M
	goto n
bH:
	cd = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < cd {
		goto R
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = ce
	if ce != 0 {
		goto R
	}
	Fn2144(m, ap)
	a = m.M
R:
	goto bI
bN:
	ff = Fn8648(m, 20513760, K)
	a = m.M
	ch = ff
	goto bO
bZ:
	Fn8570(m, ar)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bR:
	fo = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	*(*uint8)(unsafe.Add(a, uint32(o)+1)) = uint8(fo)
	ck = 0
	goto bS
bQ:
	fn = 512
	*(*uint16)(unsafe.Add(a, uint32(o))) = uint16(fn)
	goto o
bP:
	ar = Fn4125(m)
	a = m.M
	if ar == 0 {
		goto b0
	}
	fj = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	fk = *(*int32)(unsafe.Add(a, _consts[89]))
	if fk == 2 {
		goto b1
	}
	Fn8564(m, f+95)
	a = m.M
b1:
	fl = *(*int32)(unsafe.Add(a, _consts[90]))
	if fj == fl {
		goto bZ
	}
	Fn8565(m, f+56, ar)
	a = m.M
b2:
	fm = 1
	*(*uint8)(unsafe.Add(a, uint32(o))) = uint8(fm)
	as = f + 56
	hm = *(*int64)(unsafe.Add(a, uint32(as)+24))
	*(*int64)(unsafe.Add(a, uint32(o)+32)) = hm
	hn = *(*int64)(unsafe.Add(a, uint32(as)+16))
	*(*int64)(unsafe.Add(a, uint32(o)+24)) = hn
	ho = *(*int64)(unsafe.Add(a, uint32(as)+8))
	*(*int64)(unsafe.Add(a, uint32(o)+16)) = ho
	hp = *(*int64)(unsafe.Add(a, uint32(as)))
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = hp
	goto o
b0:
	Fn8566(m, f+56)
	a = m.M
	goto b2
p:
	goto bU
bT:
	cn = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cn {
		goto p
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = co
	if co != 0 {
		goto p
	}
	Fn2144(m, W)
	a = m.M
	goto p
q:
	goto bW
bV:
	cp = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cp {
		goto q
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = cq
	if cq != 0 {
		goto q
	}
	Fn2144(m, X)
	a = m.M
	goto q
bX:
	cr = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < cr {
		goto S
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = cs
	if cs != 0 {
		goto S
	}
	Fn2144(m, at)
	a = m.M
S:
	goto bY
a6:
	Fn8595(m, L+4)
	a = m.M
	goto O
a7:
	cy = 0
	goto a8
a9:
	cz = 0
	goto ba
bb:
	cA = 0
	goto bc
b3:
	cD = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = cD
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = av
	if c == cD {
		goto B
	}
	cE = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cE {
		goto B
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cF
	if cF != 0 {
		goto B
	}
	Fn2144(m, c)
	a = m.M
B:
	cG = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cG {
		goto T
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cH
	if cH != 0 {
		goto T
	}
	Fn2144(m, g)
	a = m.M
T:
	aw = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if aw == 0 {
		goto C
	}
	cI = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < cI {
		goto C
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = cJ
	if cJ != 0 {
		goto C
	}
	Fn2144(m, aw)
	a = m.M
C:
	goto d
be:
	*(*int64)(unsafe.Add(a, uint32(av))) = 4294967297
	base.MemoryCopy(m, av+8, b+16, int32(104))
	goto b3
}
func Fn10190(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var bg, b, c, u, bh, bi, F, v, O, bj, bk, p, bl, bm, P, Q int32
	var j, R, bn, S, G, bo, T, U, V, bp, bq, W, w, br, bs, bt int32
	var bu, n, X, Y, bv, bw, bx, by, x, Z, bz, aa, d, bA, bB, o int32
	var H, ab, bC, bD, bE, bF, bG, bH, ac, ad, ae, af, bI, bJ, e, ag int32
	var I, bK, bL, f, ah, ai, bM, g, aj, ak, bN, bO, al, am, bP, bQ int32
	var bR, bS, y, an, ao, J, bT, K, ap, aq, bU, z, ar, as, L, bV int32
	var N, at, au, k, bW, A, bX, q, B, bY, bZ, b0, r, av, b1, b2 int32
	var aw, l, b3, C, b4, s, D, b5, b6, b7, t, b8, b9, ca, ax, ay int32
	var cb, cc, cd, h, az, aA, ce, aB, aC, aD, cf, cg, ch, ci, i, aE int32
	var aF, cj int32
	var ck, cl, cm, cn, co, cp, cq, cr, cs, aG, E, ct, cu, cv, cw, cx int64
	var cy, cz, aH, aI, aJ, aK, aL, cA, aM, aN, aO, aP, aQ, cB, aR, aS int64
	var aT, aU, aV, cC, cD, cE, cF, cG, cH, cI, cJ, aW, cK, aX, aY, aZ int64
	var a0, cL, cM, cN, cO, cP, cQ, cR, cS, a1, cT, cU, a2, a3, a4, a5 int64
	var a6, cV, cW, cX, cY, a7, cZ, c0, c1, c2, c3, c4, c5, c6, c7, c8 int64
	var c9, a8, a9, ba, bb, bc int64
	var bd, da, be, db, bf, dc float64
	_, _, _, _, _, _ = bi, bK, bM, bN, ce, cj
	bg = m.G0
	b = bg - 160
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	u = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if u == 20189268 {
		goto t
	}
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(u)+87)))
	if bh&1 != 0 {
		goto u
	}
	if l2 != 0 {
		goto j
	}
	bi = 0
	ck = *(*int64)(unsafe.Add(a, _consts[130]))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ck
	cl = *(*int64)(unsafe.Add(a, _consts[131]))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cl
	cm = *(*int64)(unsafe.Add(a, _consts[132]))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cm
	cn = *(*int64)(unsafe.Add(a, _consts[133]))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cn
	co = *(*int64)(unsafe.Add(a, _consts[134]))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = co
	Fn10174(m, b+64, c, b+104)
	a = m.M
	F = *(*int32)(unsafe.Add(a, uint32(b)+72))
	v = *(*int32)(unsafe.Add(a, uint32(b)+68))
	O = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if O == -1 {
		goto v
	}
	bj = *(*int32)(unsafe.Add(a, uint32(b)+100))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = bj
	cp = *(*int64)(unsafe.Add(a, uint32(b)+92))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(b)+84))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(b)+76))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = cr
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = F
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(l0))) = O
b:
	m.G0 = b + 160
	return
w:
	Fn11121(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	i = Fn12723(m, 72)
	a = m.M
	if i == 0 {
		goto w
	}
	aE = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aE {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aE + 1
x:
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = c
	aF = -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aF
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = c9
	cj = 0
	a8 = *(*int64)(unsafe.Add(a, _consts[135]))
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = a8
	a9 = *(*int64)(unsafe.Add(a, _consts[136]))
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = a9
	ba = *(*int64)(unsafe.Add(a, _consts[137]))
	*(*int64)(unsafe.Add(a, uint32(i)+32)) = ba
	bb = *(*int64)(unsafe.Add(a, _consts[138]))
	*(*int64)(unsafe.Add(a, uint32(i)+40)) = bb
	bc = *(*int64)(unsafe.Add(a, _consts[139]))
	*(*int64)(unsafe.Add(a, uint32(i)+48)) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = a8
	*(*int32)(unsafe.Add(a, uint32(i)+56)) = aF
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = i
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	goto b
k:
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c8
	ci = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+24)) = uint8(ci)
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto b
a:
	ch = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if ch == -1 {
		goto k
	}
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0))) = c6
	goto b
d:
	if ae < 1 {
		goto a
	}
	Fn12726(m, af)
	a = m.M
	goto a
l:
	cg = *(*int32)(unsafe.Add(a, uint32(b)+76))
	Fn12726(m, cg)
	a = m.M
	goto d
y:
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = c1
	*(*float64)(unsafe.Add(a, uint32(l0)+8)) = bf
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto b
z:
	Fn11121(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
A:
	Fn8570(m, w)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
B:
	dc = *(*float64)(unsafe.Add(a, uint32(b)+112))
	Fn10175(m, b+8, c, dc)
	a = m.M
	Fn9009(m, b+104)
	a = m.M
	goto a
C:
	Fn11121(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
D:
	Fn11121(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
E:
	Fn11121(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
t:
	aD = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741824 <= aD {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aD + 1
F:
	cf = 2
	*(*uint8)(unsafe.Add(a, uint32(l0)+24)) = uint8(cf)
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = -2147483645
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto b
m:
	*(*uint8)(unsafe.Add(a, uint32(l0)+24)) = uint8(base.B2i32(u != 20150792))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = a7
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = aC
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aB
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto b
n:
	aB = -2147483648
	aC = c
	a7 = E
	goto m
G:
	cV = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(b)+72))
	cY = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = cY
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cX
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto b
H:
	h = Fn12723(m, 72)
	a = m.M
	if h == 0 {
		goto z
	}
	az = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < az {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = az + 1
I:
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = c
	aA = -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aA
	cU = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = cU
	ce = 0
	a2 = *(*int64)(unsafe.Add(a, _consts[135]))
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = a2
	a3 = *(*int64)(unsafe.Add(a, _consts[136]))
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = a3
	a4 = *(*int64)(unsafe.Add(a, _consts[137]))
	*(*int64)(unsafe.Add(a, uint32(h)+32)) = a4
	a5 = *(*int64)(unsafe.Add(a, _consts[138]))
	*(*int64)(unsafe.Add(a, uint32(h)+40)) = a5
	a6 = *(*int64)(unsafe.Add(a, _consts[139]))
	*(*int64)(unsafe.Add(a, uint32(h)+48)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = a2
	*(*int32)(unsafe.Add(a, uint32(h)+56)) = aA
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = h
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	goto b
c:
	Fn8823(m, b+64, c)
	a = m.M
	cb = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if cb != 0 {
		goto G
	}
	cT = *(*int64)(unsafe.Add(a, uint32(b)+76))
	cc = *(*int32)(unsafe.Add(a, uint32(b)+72))
	cd = *(*int32)(unsafe.Add(a, uint32(b)+68))
	aB = cd
	aC = cc
	a7 = cT
	goto m
J:
	b9 = 0
	ca = *(*int32)(unsafe.Add(a, _consts[87]))
	if b9 < ca {
		goto K
	}
	Fn8601(m, o)
	a = m.M
	goto c
v:
	if v == 0 {
		goto L
	}
	Fn10195(m, b+64, v, F)
	a = m.M
	bD = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if bD != 1 {
		goto M
	}
	bE = *(*int32)(unsafe.Add(a, uint32(b)+76))
	bF = *(*int32)(unsafe.Add(a, uint32(b)+72))
	bG = *(*int32)(unsafe.Add(a, uint32(b)+68))
	switch bG + -1 {
	case 0, 1:
		goto N
	default:
	case 13:
		goto O
	}
o:
	Fn10196(m, b+52, v, F)
	a = m.M
	ae = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if ae == -2 {
		goto P
	}
	af = *(*int32)(unsafe.Add(a, uint32(b)+56))
	bI = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn10195(m, b+64, af, bI)
	a = m.M
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if bJ == 0 {
		goto Q
	}
	e = Fn12723(m, 72)
	a = m.M
	if e == 0 {
		goto C
	}
	ag = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ag {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ag + 1
R:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = c
	I = -1
	*(*int32)(unsafe.Add(a, uint32(e))) = I
	cz = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = cz
	bK = 0
	aH = *(*int64)(unsafe.Add(a, _consts[134]))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = aH
	aI = *(*int64)(unsafe.Add(a, _consts[133]))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = aI
	aJ = *(*int64)(unsafe.Add(a, _consts[132]))
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = aJ
	aK = *(*int64)(unsafe.Add(a, _consts[131]))
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = aK
	aL = *(*int64)(unsafe.Add(a, _consts[130]))
	*(*int64)(unsafe.Add(a, uint32(e)+48)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aH
	*(*int32)(unsafe.Add(a, uint32(e)+56)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = e
	bL = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	switch bL + I {
	case 0:
		goto S
	case 1:
		goto T
	default:
		goto d
	}
u:
	if l2 == 0 {
		goto U
	}
	if u == 20150792 {
		goto H
	}
U:
	bk = m.G0
	p = bk - 16
	m.G0 = p
	if c != 0 {
		goto V
	}
	Fn4147(m, 16960771, 1591)
	a = m.M
	E = -1
p:
	m.G0 = p + 16
	if E != -1 {
		goto n
	}
	bp = 0
	bq = *(*int32)(unsafe.Add(a, _consts[70]))
	W = bq + 88
	w = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(W))) = bp
	if w == 0 {
		goto n
	}
	br = *(*int32)(unsafe.Add(a, uint32(w)+4))
	bs = *(*int32)(unsafe.Add(a, _consts[89]))
	if bs == 2 {
		goto W
	}
	bt = 0
	bu = m.G0
	n = bu - 16
	m.G0 = n
	X = *(*int32)(unsafe.Add(a, _consts[87]))
	*(*int32)(unsafe.Add(a, _consts[87])) = bt
	Y = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = Y
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = X
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = b + 159
	bv = *(*int32)(unsafe.Add(a, _consts[89]))
	if bv != 2 {
		goto X
	}
	Fn4273(m, Y)
	a = m.M
	bw = 0
	*(*int32)(unsafe.Add(a, _consts[87])) = X
	bx = int32(*(*uint8)(unsafe.Add(a, _consts[88])))
	if bx == bw {
		goto q
	}
	Fn8563(m)
	a = m.M
q:
	m.G0 = n + 16
W:
	by = *(*int32)(unsafe.Add(a, _consts[90]))
	if br == by {
		goto A
	}
	x = b + 112
	Z = 0
	bz = m.G0
	aa = 48
	d = bz - aa
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = w
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(Z)
	*(*uint8)(unsafe.Add(a, uint32(d)+36)) = uint8(Z)
	bA = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+47)) = uint8(bA)
	Fn11411(m, d+36, d+47)
	a = m.M
	ct = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(x)+24)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(x)+16)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(x)+8)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(x))) = cw
	m.G0 = d + aa
	bB = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if bB == 0 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+136))
	H = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if H == 0 {
		goto J
	}
	ab = *(*int32)(unsafe.Add(a, uint32(o)))
	if ab == 0 {
		goto Y
	}
	m.T0[ab].(func(*base.Module, int32))(m, H)
	a = m.M
Y:
	bC = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if bC == 0 {
		goto c
	}
	Fn12726(m, H)
	a = m.M
	goto c
V:
	bl = *(*int32)(unsafe.Add(a, uint32(c+4)))
	bm = *(*int32)(unsafe.Add(a, uint32(bl+84)))
	P = bm & 16777216
	if P != 0 {
		j = c
		goto r
	}
	Q = Fn507(m, c)
	a = m.M
	if Q != 0 {
		j = Q
		goto r
	}
	E = -1
	goto p
r:
	R = *(*int32)(unsafe.Add(a, uint32(j+8)))
	if 15 < uint32(R) {
		goto Z
	}
	bn = *(*int32)(unsafe.Add(a, uint32(j+12)))
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = base.I64_extend_i32_s(bn * (1 - R&3))
	T = 0
aa:
	if P != 0 {
		goto e
	}
	U = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < U {
		goto e
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = V
	if V != 0 {
		goto e
	}
	Fn2144(m, j)
	a = m.M
e:
	cs = *(*int64)(unsafe.Add(a, uint32(p)+8))
	if T != 0 {
		goto ab
	}
	aG = cs
ac:
	E = aG
	goto p
Z:
	S = 8
	G = 1
	bo = Fn1664(m, j, p+S, S, G, G, G)
	a = m.M
	T = int32(uint32(bo) >> 31)
	goto aa
ab:
	aG = -1
	goto ac
X:
	Fn11406(m, n+4)
	a = m.M
	goto q
L:
	bR = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if bR == 20182860 {
		goto ad
	}
	Fn10185(m, b+104, l1, 1)
	a = m.M
	bS = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if bS != -1 {
		goto ae
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+108))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = y
	Fn10197(m, b+8, l1, b+64)
	a = m.M
	an = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < an {
		goto a
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = ao
	if ao != 0 {
		goto a
	}
	Fn2144(m, y)
	a = m.M
	goto a
s:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = -1
	goto a
af:
	cF = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cF
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = -2147483648
	goto s
T:
	bQ = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if bQ != 0 {
		goto l
	}
	goto d
S:
	bP = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if bP == 0 {
		goto d
	}
	goto l
Q:
	bO = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if bO == -1 {
		goto ag
	}
	al = b + 16
	am = b + 72
	cC = *(*int64)(unsafe.Add(a, uint32(am)+8))
	*(*int64)(unsafe.Add(a, uint32(al)+8)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(am)))
	*(*int64)(unsafe.Add(a, uint32(al))) = cD
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = -1
	goto d
P:
	g = Fn12723(m, 72)
	a = m.M
	if g == 0 {
		goto D
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aj {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aj + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = c
	ak = -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ak
	cB = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = cB
	bN = 0
	aR = *(*int64)(unsafe.Add(a, _consts[134]))
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = aR
	aS = *(*int64)(unsafe.Add(a, _consts[133]))
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = aS
	aT = *(*int64)(unsafe.Add(a, _consts[132]))
	*(*int64)(unsafe.Add(a, uint32(g)+32)) = aT
	aU = *(*int64)(unsafe.Add(a, _consts[131]))
	*(*int64)(unsafe.Add(a, uint32(g)+40)) = aU
	aV = *(*int64)(unsafe.Add(a, _consts[130]))
	*(*int64)(unsafe.Add(a, uint32(g)+48)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aR
	*(*int32)(unsafe.Add(a, uint32(g)+56)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = g
	goto a
O:
	f = Fn12723(m, 72)
	a = m.M
	if f == 0 {
		goto E
	}
	ah = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ah {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ah + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = c
	ai = -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ai
	cA = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = cA
	bM = 0
	aM = *(*int64)(unsafe.Add(a, _consts[140]))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = aM
	aN = *(*int64)(unsafe.Add(a, _consts[141]))
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = aN
	aO = *(*int64)(unsafe.Add(a, _consts[142]))
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = aO
	aP = *(*int64)(unsafe.Add(a, _consts[143]))
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = aP
	aQ = *(*int64)(unsafe.Add(a, _consts[144]))
	*(*int64)(unsafe.Add(a, uint32(f)+48)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aM
	*(*int32)(unsafe.Add(a, uint32(f)+56)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = f
	goto a
N:
	if bF == 0 {
		goto o
	}
	Fn12726(m, bE)
	a = m.M
	goto o
M:
	bH = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if bH == -1 {
		goto af
	}
	ac = b + 16
	ad = b + 72
	cx = *(*int64)(unsafe.Add(a, uint32(ad)+8))
	*(*int64)(unsafe.Add(a, uint32(ac)+8)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(ad)))
	*(*int64)(unsafe.Add(a, uint32(ac))) = cy
	goto s
ag:
	cE = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cE
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = -2147483648
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = -1
	goto d
ad:
	l = b + 104
	b3 = m.G0
	C = b3 - 48
	m.G0 = C
	b4 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if b4 == 20182860 {
		goto aj
	}
	s = *(*int32)(unsafe.Add(a, _consts[145]))
	if 1073741823 < s {
		goto f
	}
	*(*int32)(unsafe.Add(a, _consts[145])) = s + 1
	if s == 1073741823 {
		goto f
	}
	*(*int32)(unsafe.Add(a, _consts[145])) = s
	if s != 0 {
		goto f
	}
	Fn2144(m, 20182860)
	a = m.M
f:
	be = Fn1341(m, c)
	a = m.M
	if base.F64_eq(be, float64(-1)) != 0 {
		goto ak
	}
al:
	*(*float64)(unsafe.Add(a, uint32(l)+8)) = be
am:
	a1 = 0
an:
	*(*int64)(unsafe.Add(a, uint32(l))) = a1
	m.G0 = C + 48
	bf = *(*float64)(unsafe.Add(a, uint32(b)+112))
	b8 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if b8 != 0 {
		goto y
	}
	Fn10175(m, b+8, c, bf)
	a = m.M
	goto a
ae:
	J = b + 104
	bT = *(*int32)(unsafe.Add(a, uint32(J)))
	if bT != -1 {
		goto ao
	}
	K = *(*int32)(unsafe.Add(a, uint32(J)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ap {
		goto g
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = aq
	if aq != 0 {
		goto g
	}
	Fn2144(m, K)
	a = m.M
ap:
	Fn10182(m, b+104, l1, 1)
	a = m.M
	bU = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if bU != -1 {
		goto aq
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)+108))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = z
	Fn10198(m, b+8, l1, b+64)
	a = m.M
	ar = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ar {
		goto a
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = as
	if as != 0 {
		goto a
	}
	Fn2144(m, z)
	a = m.M
	goto a
g:
	goto ap
ao:
	Fn9637(m, J)
	a = m.M
	goto g
aq:
	L = b + 104
	bV = *(*int32)(unsafe.Add(a, uint32(L)))
	if bV != -1 {
		goto ar
	}
	N = *(*int32)(unsafe.Add(a, uint32(L)+4))
	at = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < at {
		goto h
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = au
	if au != 0 {
		goto h
	}
	Fn2144(m, N)
	a = m.M
as:
	k = b + 104
	bW = m.G0
	A = bW - 48
	m.G0 = A
	bX = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if bX == 20182860 {
		goto at
	}
	q = *(*int32)(unsafe.Add(a, _consts[145]))
	if 1073741823 < q {
		goto i
	}
	*(*int32)(unsafe.Add(a, _consts[145])) = q + 1
	if q == 1073741823 {
		goto i
	}
	*(*int32)(unsafe.Add(a, _consts[145])) = q
	if q != 0 {
		goto i
	}
	Fn2144(m, 20182860)
	a = m.M
i:
	bd = Fn1341(m, c)
	a = m.M
	if base.F64_eq(bd, float64(-1)) != 0 {
		goto au
	}
av:
	*(*float64)(unsafe.Add(a, uint32(k)+8)) = bd
aw:
	aW = 0
ax:
	*(*int64)(unsafe.Add(a, uint32(k))) = aW
	m.G0 = A + 48
	cK = *(*int64)(unsafe.Add(a, uint32(b)+104))
	if cK != 1 {
		goto B
	}
	av = b + 104
	Fn9009(m, av)
	a = m.M
	Fn10199(m, av, l1)
	a = m.M
	b1 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if b1 == 0 {
		goto ay
	}
	aX = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a0
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+108)) = a0
	cL = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = cL
	*(*int64)(unsafe.Add(a, uint32(b)+116)) = aZ
	cM = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = cM
	*(*int64)(unsafe.Add(a, uint32(b)+124)) = aY
	cN = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = cN
	*(*int64)(unsafe.Add(a, uint32(b)+132)) = aX
	cO = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = cO
	b2 = *(*int32)(unsafe.Add(a, uint32(b)+136))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = b2
	goto b
h:
	goto as
ar:
	Fn9637(m, L)
	a = m.M
	goto h
au:
	B = Fn4125(m)
	a = m.M
	if B == 0 {
		goto av
	}
	bY = *(*int32)(unsafe.Add(a, uint32(B)+4))
	bZ = *(*int32)(unsafe.Add(a, _consts[89]))
	if bZ == 2 {
		goto az
	}
	Fn8564(m, A+47)
	a = m.M
az:
	b0 = *(*int32)(unsafe.Add(a, _consts[90]))
	if bY != b0 {
		goto aA
	}
	Fn8570(m, B)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
at:
	da = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(k)+8)) = da
	goto aw
aA:
	r = A + 8
	Fn8565(m, r, B)
	a = m.M
	cG = *(*int64)(unsafe.Add(a, uint32(r)+24))
	*(*int64)(unsafe.Add(a, uint32(k)+32)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(r)+16))
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(r)+8))
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(r)))
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = cJ
	aW = 1
	goto ax
ay:
	aw = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aw == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aw
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = -2147483645
	goto k
ak:
	D = Fn4125(m)
	a = m.M
	if D == 0 {
		goto al
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(D)+4))
	b6 = *(*int32)(unsafe.Add(a, _consts[89]))
	if b6 == 2 {
		goto aB
	}
	Fn8564(m, C+47)
	a = m.M
aB:
	b7 = *(*int32)(unsafe.Add(a, _consts[90]))
	if b5 != b7 {
		goto aC
	}
	Fn8570(m, D)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aj:
	db = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(l)+8)) = db
	goto am
aC:
	t = C + 8
	Fn8565(m, t, D)
	a = m.M
	cP = *(*int64)(unsafe.Add(a, uint32(t)+24))
	*(*int64)(unsafe.Add(a, uint32(l)+32)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(t)+16))
	*(*int64)(unsafe.Add(a, uint32(l)+24)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(t)+8))
	*(*int64)(unsafe.Add(a, uint32(l)+16)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(t)))
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = cS
	a1 = 1
	goto an
K:
	ax = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ax {
		goto c
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ay
	if ay != 0 {
		goto c
	}
	Fn2144(m, o)
	a = m.M
	goto c
}
func Fn10223(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var bE, f, L, U, e, I, ar, as, Y, at, J, bF, P, bG, bH, au int32
	var av, aw, N, ax, V, ay, K, bI, bJ, bK, Z, az, aA, aB, aC, O int32
	var i, bL, Q, aa, aD, ab, aE, aF, aG, aH, ac, ad, aI, aJ, aK, ae int32
	var aL, af, ag, aM, aN, bM, W, aO, ah, aP, aQ, ai, aR, d, aS, aj int32
	var ak, aT, al, aU, aV, aW, aX, aY, j, am, bN, aZ, b, an, R, a0 int32
	var ao, ap, a1, a2, bO, S, a3, bP, a4, c, a5, bQ, bR, bS, bT, bU int32
	var bV, bW, bX, bY, bZ, b0, b1, b2, b3, b4, b5, b6, b7, b8, b9, ca int32
	var cb, cc, cd, ce, cf, cg, ch, ci, cj, ck, cl, cm, cn, co, cp, cq int32
	var cr, cs, ct, cu, cv, cw, cx, cy, cz, cA, cB, cC, cD, cE, cF, cG int32
	var cH, a6, a7, a8, T, cI, p, cJ int32
	var cK, cL, a9, k, ba, bb, bc, bd, be, bf, bg, bh, cM, cN, aq, cO int64
	var bi, bj, X, cP, l, q, r, s, t, u, v, w, x, g, y, cQ int64
	var bk, cR, bl, bm, cS, bn, bo, bp, bq, br, bs, bt, cT, n, bu, bv int64
	var bw, bx, by, bz, bA, cU, cV, o, z, A, B, C, D, E, F, G int64
	var h, H, cW, bB, cX, bC, bD, cY, cZ, c0, c1, c2, c3 int64
	_ = bG
	bE = m.G0
	f = bE - 16
	m.G0 = f
	L = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	U = L + l1
	if uint32(U) < uint32(L) {
		goto e
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	I = e + 1
	ar = int32(uint32(I) >> 3)
	as = ar * 7
	if uint32(e) < 8 {
		goto f
	}
	Y = as
g:
	if uint32(U) <= uint32(int32(uint32(Y)>>1)) {
		goto h
	}
	at = Y + 1
	if uint32(at) < uint32(U) {
		goto i
	}
	J = at
j:
	bF = m.G0
	P = bF - 16
	m.G0 = P
	if J != 0 {
		goto k
	}
	bG = 0
	cK = *(*int64)(unsafe.Add(a, _consts[106]))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = cK
	cL = *(*int64)(unsafe.Add(a, _consts[107]))
	*(*int64)(unsafe.Add(a, uint32(f))) = cL
l:
	m.G0 = P + 16
	O = *(*int32)(unsafe.Add(a, uint32(f)+4))
	i = *(*int32)(unsafe.Add(a, uint32(f)))
	if i == 0 {
		T = O
		goto a
	}
	bL = *(*int32)(unsafe.Add(a, uint32(f)+8))
	Q = *(*int32)(unsafe.Add(a, uint32(l0)))
	if L == 0 {
		goto m
	}
	k = *(*int64)(unsafe.Add(a, uint32(l2)))
	ba = 56
	bb = 65280
	bc = 40
	bd = 16711680
	be = 24
	bf = 4278190080
	bg = 8
	bh = -1
	cM = *(*int64)(unsafe.Add(a, uint32(Q)))
	cN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	aa = 0
	aD = L
	ab = Q
	aq = (cM ^ bh) & -9187201950435737472
n:
	if aq != 0 {
		ad = aa
		aI = ab
		X = aq
		goto o
	}
	aE = aa
	aF = ab
p:
	aG = 8
	aH = aE + aG
	ac = aF + aG
	cO = *(*int64)(unsafe.Add(a, uint32(ac)))
	bi = -9187201950435737472
	bj = cO & bi
	if bj == bi {
		aE = aH
		aF = ac
		goto p
	}
	ad = aH
	aI = ac
	X = bj ^ -9187201950435737472
o:
	aJ = int32(uint32(base.I32_wrap_i64(base.I64_ctz(X)))>>3) + ad
	cP = *(*int64)(unsafe.Add(a, uint32(Q-aJ<<7+-128)))
	l = cN ^ cP
	q = 56
	r = 65280
	s = 40
	t = 16711680
	u = 24
	v = 4278190080
	w = 8
	x = (l<<(uint(q)%64) | l&r<<(uint(s)%64) | (l&t<<(uint(u)%64) | l&v<<(uint(w)%64)) | (int64(uint64(l)>>(uint(w)%64))&v | int64(uint64(l)>>(uint(u)%64))&t | (int64(uint64(l)>>(uint(s)%64))&r | int64(uint64(l)>>(uint(q)%64))))) * -6364136223846793006
	g = x<<(uint(q)%64) | x&r<<(uint(s)%64) | (x&t<<(uint(u)%64) | x&v<<(uint(w)%64)) | (int64(uint64(x)>>(uint(w)%64))&v | int64(uint64(x)>>(uint(u)%64))&t | (int64(uint64(x)>>(uint(s)%64))&r | int64(uint64(x)>>(uint(q)%64)))) ^ l*3278503208170049880
	y = (g<<(uint(q)%64) | g&r<<(uint(s)%64) | (g&t<<(uint(u)%64) | g&v<<(uint(w)%64)) | (int64(uint64(g)>>(uint(w)%64))&v | int64(uint64(g)>>(uint(u)%64))&t | (int64(uint64(g)>>(uint(s)%64))&r | int64(uint64(g)>>(uint(q)%64))))) * (k ^ bh)
	aK = base.I32_wrap_i64(base.I64_rotl(y<<(uint(q)%64)|y&r<<(uint(s)%64)|(y&t<<(uint(u)%64)|y&v<<(uint(w)%64))|(int64(uint64(y)>>(uint(w)%64))&v|int64(uint64(y)>>(uint(u)%64))&t|(int64(uint64(y)>>(uint(s)%64))&r|int64(uint64(y)>>(uint(q)%64))))^g*(k<<(uint(ba)%64)|k&bb<<(uint(bc)%64)|(k&bd<<(uint(be)%64)|k&bf<<(uint(bg)%64))|(int64(uint64(k)>>(uint(bg)%64))&bf|int64(uint64(k)>>(uint(be)%64))&bd|(int64(uint64(k)>>(uint(bc)%64))&bb|int64(uint64(k)>>(uint(ba)%64))))), g))
	ae = O & aK
	cQ = *(*int64)(unsafe.Add(a, uint32(i+ae)))
	bk = cQ & -9187201950435737472
	if bk != 0 {
		bm = bk
		aM = ae
		goto q
	}
	aL = ae
	af = 8
r:
	ag = (aL + af) & O
	cR = *(*int64)(unsafe.Add(a, uint32(i+ag)))
	bl = cR & -9187201950435737472
	if bl == 0 {
		aL = ag
		af = af + 8
		goto r
	}
	bm = bl
	aM = ag
q:
	aN = (int32(uint32(base.I32_wrap_i64(base.I64_ctz(bm)))>>3) + aM) & O
	bM = int32(*(*int8)(unsafe.Add(a, uint32(i+aN))))
	if bM < 0 {
		W = aN
		goto s
	}
	cS = *(*int64)(unsafe.Add(a, uint32(i)))
	W = int32(uint32(base.I32_wrap_i64(base.I64_ctz(cS&-9187201950435737472))) >> 3)
s:
	aO = int32(uint32(aK) >> 25)
	*(*uint8)(unsafe.Add(a, uint32(i+W))) = uint8(aO)
	*(*uint8)(unsafe.Add(a, uint32(i+(W+-8)&O+8))) = uint8(aO)
	ah = -1
	aP = 7
	base.MemoryCopy(m, i+(W^ah)<<(uint(aP)%32), Q+(aJ^ah)<<(uint(aP)%32), int32(128))
	aQ = aD + ah
	if aQ != 0 {
		aa = ad
		aD = aQ
		ab = aI
		aq = (X + -1) & X
		goto n
	}
m:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = O
	*(*int32)(unsafe.Add(a, uint32(l0))) = i
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = bL - L
	ai = -1
	if e == 0 {
		T = ai
		goto a
	}
	aR = (e<<7 + 135) & -128
	if e+aR == -9 {
		T = ai
		goto a
	}
	Fn12726(m, Q-aR)
	a = m.M
	T = ai
a:
	m.G0 = f + 16
	return T
e:
	cI = m.G0
	p = cI - 32
	m.G0 = p
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = 57
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = 19643026
	cJ = 1
	*(*uint16)(unsafe.Add(a, uint32(p)+28)) = uint16(cJ)
	*(*int32)(unsafe.Add(a, uint32(p)+24)) = 19643056
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = p + 12
	Fn11145(m, p+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	if I != 0 {
		goto t
	}
	a8 = 0
u:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = a8 - L
	T = -1
	goto a
f:
	Y = e
	goto g
i:
	J = U
	goto j
k:
	if uint32(J) < 15 {
		goto v
	}
	if 536870911 < uint32(J) {
		goto w
	}
	bH = base.I32_div_u_s(J<<3, int32(7))
	N = int32(1) << (uint(32-base.I32_clz(bH+-1)) % 32)
x:
	a9 = base.I64_extend_i32_u(int32(128)) * base.I64_extend_i32_u(N)
	if base.I32_wrap_i64(int64(uint64(a9)>>32)) != 0 {
		goto b
	}
	ax = base.I32_wrap_i64(a9)
	if 4294967288 < uint32(ax) {
		goto b
	}
	V = N + 8
	ay = (ax + 7) & -8
	K = V + ay
	if uint32(K) < uint32(V) {
		goto b
	}
	if 2147483640 < uint32(K) {
		goto b
	}
	if K != 0 {
		goto y
	}
	az = 8
z:
	aA = az + ay
	if V == 0 {
		goto A
	}
	base.MemoryFill(m, aA, int32(255), V)
A:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 0
	aB = N + -1
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = aB
	*(*int32)(unsafe.Add(a, uint32(f))) = aA
	if uint32(N) < 9 {
		goto B
	}
	aC = int32(uint32(N)>>3) * 7
C:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = aC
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
	au = 4
	av = 8
	if uint32(J) < uint32(au) {
		goto D
	}
	aw = J&av + av
E:
	N = aw
	goto x
D:
	aw = au
	goto E
y:
	if 7 < uint32(K) {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = 0
	bI = Fn12730(m, P+12, 8, K)
	a = m.M
	if bI != 0 {
		goto G
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(P)+12))
	Z = bJ
H:
	if Z != 0 {
		az = Z
		goto z
	}
G:
	Fn8571(m, 8, K)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
F:
	bK = Fn12722(m, K)
	a = m.M
	Z = bK
	goto H
B:
	aC = aB
	goto C
t:
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	aS = 0
	aj = ar + base.B2i32(I&7 != aS)
	if aj == 1 {
		aX = aS
		goto I
	}
	ak = 0
	aT = aj & 1073741822
J:
	al = d + ak
	bn = *(*int64)(unsafe.Add(a, uint32(al)))
	bo = -1
	bp = 7
	bq = 72340172838076673
	br = 9187201950435737471
	*(*int64)(unsafe.Add(a, uint32(al))) = int64(uint64(bn^bo)>>(uint(bp)%64))&bq + (bn | br)
	aU = al + 8
	bs = *(*int64)(unsafe.Add(a, uint32(aU)))
	*(*int64)(unsafe.Add(a, uint32(aU))) = int64(uint64(bs^bo)>>(uint(bp)%64))&bq + (bs | br)
	aV = ak + 16
	aW = aT + -2
	if aW != 0 {
		ak = aV
		aT = aW
		goto J
	}
	if aj&1 == 0 {
		goto K
	}
	aX = aV
I:
	aY = d + aX
	bt = *(*int64)(unsafe.Add(a, uint32(aY)))
	*(*int64)(unsafe.Add(a, uint32(aY))) = int64(uint64(bt^-1)>>7)&72340172838076673 + (bt | 9187201950435737471)
K:
	if uint32(I) < 8 {
		goto L
	}
	cT = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(d+I))) = cT
c:
	n = *(*int64)(unsafe.Add(a, uint32(l2)))
	bu = 56
	bv = 65280
	bw = 40
	bx = 16711680
	by = 24
	bz = 4278190080
	bA = 8
	cU = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	j = 0
M:
	am = d + j
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(am))))
	if bN != 128 {
		goto d
	}
	aZ = 7
	b = d + (j^-1)<<(uint(aZ)%32)
N:
	cV = *(*int64)(unsafe.Add(a, uint32(d-j<<(uint(aZ)%32)+-128)))
	o = cU ^ cV
	z = 56
	A = 65280
	B = 40
	C = 16711680
	D = 24
	E = 4278190080
	F = 8
	G = (o<<(uint(z)%64) | o&A<<(uint(B)%64) | (o&C<<(uint(D)%64) | o&E<<(uint(F)%64)) | (int64(uint64(o)>>(uint(F)%64))&E | int64(uint64(o)>>(uint(D)%64))&C | (int64(uint64(o)>>(uint(B)%64))&A | int64(uint64(o)>>(uint(z)%64))))) * -6364136223846793006
	h = G<<(uint(z)%64) | G&A<<(uint(B)%64) | (G&C<<(uint(D)%64) | G&E<<(uint(F)%64)) | (int64(uint64(G)>>(uint(F)%64))&E | int64(uint64(G)>>(uint(D)%64))&C | (int64(uint64(G)>>(uint(B)%64))&A | int64(uint64(G)>>(uint(z)%64)))) ^ o*3278503208170049880
	H = (h<<(uint(z)%64) | h&A<<(uint(B)%64) | (h&C<<(uint(D)%64) | h&E<<(uint(F)%64)) | (int64(uint64(h)>>(uint(F)%64))&E | int64(uint64(h)>>(uint(D)%64))&C | (int64(uint64(h)>>(uint(B)%64))&A | int64(uint64(h)>>(uint(z)%64))))) * (n ^ -1)
	an = base.I32_wrap_i64(base.I64_rotl(H<<(uint(z)%64)|H&A<<(uint(B)%64)|(H&C<<(uint(D)%64)|H&E<<(uint(F)%64))|(int64(uint64(H)>>(uint(F)%64))&E|int64(uint64(H)>>(uint(D)%64))&C|(int64(uint64(H)>>(uint(B)%64))&A|int64(uint64(H)>>(uint(z)%64))))^h*(n<<(uint(bu)%64)|n&bv<<(uint(bw)%64)|(n&bx<<(uint(by)%64)|n&bz<<(uint(bA)%64))|(int64(uint64(n)>>(uint(bA)%64))&bz|int64(uint64(n)>>(uint(by)%64))&bx|(int64(uint64(n)>>(uint(bw)%64))&bv|int64(uint64(n)>>(uint(bu)%64))))), h))
	R = e & an
	cW = *(*int64)(unsafe.Add(a, uint32(d+R)))
	bB = cW & -9187201950435737472
	if bB != 0 {
		a1 = R
		bD = bB
		goto O
	}
	a0 = R
	ao = 8
P:
	ap = (a0 + ao) & e
	cX = *(*int64)(unsafe.Add(a, uint32(d+ap)))
	bC = cX & -9187201950435737472
	if bC == 0 {
		a0 = ap
		ao = ao + 8
		goto P
	}
	a1 = ap
	bD = bC
O:
	a2 = (int32(uint32(base.I32_wrap_i64(base.I64_ctz(bD)))>>3) + a1) & e
	bO = int32(*(*int8)(unsafe.Add(a, uint32(d+a2))))
	if bO < 0 {
		S = a2
		goto Q
	}
	cY = *(*int64)(unsafe.Add(a, uint32(d)))
	S = int32(uint32(base.I32_wrap_i64(base.I64_ctz(cY&-9187201950435737472))) >> 3)
Q:
	if uint32((S-R^(j-R))&e) < 8 {
		goto R
	}
	a3 = d + S
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(a3))))
	a4 = int32(uint32(an) >> 25)
	*(*uint8)(unsafe.Add(a, uint32(a3))) = uint8(a4)
	*(*uint8)(unsafe.Add(a, uint32(d+(S+-8)&e+8))) = uint8(a4)
	c = d + (S^-1)<<7
	if bP != 255 {
		goto S
	}
	a5 = 255
	*(*uint8)(unsafe.Add(a, uint32(am))) = uint8(a5)
	*(*uint8)(unsafe.Add(a, uint32(d+e&(j+-8)+8))) = uint8(a5)
	base.MemoryCopy(m, c, b, int32(128))
d:
	if j != e {
		j = j + 1
		goto M
	}
	if uint32(e) < 8 {
		goto T
	}
	a7 = as
U:
	a8 = a7
	goto u
L:
	if I == 0 {
		goto c
	}
	base.MemoryCopy(m, d+8, d, I)
	goto c
R:
	a6 = int32(uint32(an) >> 25)
	*(*uint8)(unsafe.Add(a, uint32(am))) = uint8(a6)
	*(*uint8)(unsafe.Add(a, uint32(d+e&(j+-8)+8))) = uint8(a6)
	goto d
S:
	bQ = *(*int32)(unsafe.Add(a, uint32(b)+20))
	bR = *(*int32)(unsafe.Add(a, uint32(b)+16))
	cZ = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(b)))
	c1 = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(b))) = c1
	*(*int64)(unsafe.Add(a, uint32(c))) = c0
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+8))
	c3 = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = c3
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = c2
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = bR
	bS = *(*int32)(unsafe.Add(a, uint32(b)+24))
	bT = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bT
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = bQ
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = bS
	bU = *(*int32)(unsafe.Add(a, uint32(b)+28))
	bV = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bV
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = bU
	bW = *(*int32)(unsafe.Add(a, uint32(b)+32))
	bX = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bX
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = bW
	bY = *(*int32)(unsafe.Add(a, uint32(b)+36))
	bZ = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bZ
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = bY
	b0 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	b1 = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = b1
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = b0
	b2 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	b3 = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = b3
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = b2
	b4 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	b5 = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = b5
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = b4
	b6 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	b7 = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = b7
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = b6
	b8 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	b9 = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = b9
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = b8
	ca = *(*int32)(unsafe.Add(a, uint32(b)+60))
	cb = *(*int32)(unsafe.Add(a, uint32(c)+60))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cb
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = ca
	cc = *(*int32)(unsafe.Add(a, uint32(b)+64))
	cd = *(*int32)(unsafe.Add(a, uint32(c)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cd
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = cc
	ce = *(*int32)(unsafe.Add(a, uint32(b)+68))
	cf = *(*int32)(unsafe.Add(a, uint32(c)+68))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cf
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = ce
	cg = *(*int32)(unsafe.Add(a, uint32(b)+72))
	ch = *(*int32)(unsafe.Add(a, uint32(c)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ch
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = cg
	ci = *(*int32)(unsafe.Add(a, uint32(b)+76))
	cj = *(*int32)(unsafe.Add(a, uint32(c)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cj
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = ci
	ck = *(*int32)(unsafe.Add(a, uint32(b)+80))
	cl = *(*int32)(unsafe.Add(a, uint32(c)+80))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cl
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = ck
	cm = *(*int32)(unsafe.Add(a, uint32(b)+84))
	cn = *(*int32)(unsafe.Add(a, uint32(c)+84))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cn
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = cm
	co = *(*int32)(unsafe.Add(a, uint32(b)+88))
	cp = *(*int32)(unsafe.Add(a, uint32(c)+88))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cp
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = co
	cq = *(*int32)(unsafe.Add(a, uint32(b)+92))
	cr = *(*int32)(unsafe.Add(a, uint32(c)+92))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cr
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = cq
	cs = *(*int32)(unsafe.Add(a, uint32(b)+96))
	ct = *(*int32)(unsafe.Add(a, uint32(c)+96))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ct
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = cs
	cu = *(*int32)(unsafe.Add(a, uint32(b)+100))
	cv = *(*int32)(unsafe.Add(a, uint32(c)+100))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cv
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = cu
	cw = *(*int32)(unsafe.Add(a, uint32(b)+104))
	cx = *(*int32)(unsafe.Add(a, uint32(c)+104))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cx
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = cw
	cy = *(*int32)(unsafe.Add(a, uint32(b)+108))
	cz = *(*int32)(unsafe.Add(a, uint32(c)+108))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cz
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = cy
	cA = *(*int32)(unsafe.Add(a, uint32(b)+112))
	cB = *(*int32)(unsafe.Add(a, uint32(c)+112))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = cB
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = cA
	cC = *(*int32)(unsafe.Add(a, uint32(b)+116))
	cD = *(*int32)(unsafe.Add(a, uint32(c)+116))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cD
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = cC
	cE = *(*int32)(unsafe.Add(a, uint32(b)+120))
	cF = *(*int32)(unsafe.Add(a, uint32(c)+120))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cF
	*(*int32)(unsafe.Add(a, uint32(c)+120)) = cE
	cG = *(*int32)(unsafe.Add(a, uint32(b)+124))
	cH = *(*int32)(unsafe.Add(a, uint32(c)+124))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cH
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = cG
	goto N
T:
	a7 = e
	goto U
}
func Fn10239(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var bE, f, O, U, e, I, ar, as, Y, at, J, bF, P, bG, bH, au int32
	var av, aw, L, ax, V, ay, K, bI, bJ, bK, Z, az, aA, aB, aC, N int32
	var i, bL, Q, aD, aa, ab, aE, aF, aG, aH, ac, ad, aI, aJ, aK, ae int32
	var aL, af, ag, aM, aN, bM, W, aO, ah, aP, aQ, ai, aR, d, aS, aj int32
	var ak, aT, al, aU, aV, aW, aX, aY, j, am, bN, aZ, b, an, R, a0 int32
	var ao, ap, a1, a2, bO, S, a3, bP, a4, c, a5, bQ, bR, bS, bT, bU int32
	var bV, bW, bX, bY, bZ, b0, b1, b2, b3, b4, b5, b6, b7, b8, b9, ca int32
	var cb, cc, cd, ce, cf, cg, ch, ci, cj, ck, cl, cm, cn, co, cp, cq int32
	var cr, cs, ct, cu, cv, cw, cx, cy, cz, cA, cB, cC, cD, cE, cF, cG int32
	var cH, a6, a7, a8, T, cI, p, cJ int32
	var cK, cL, a9, k, ba, bb, bc, bd, be, bf, bg, bh, cM, cN, aq, cO int64
	var bi, bj, X, cP, l, q, r, s, t, u, v, w, x, g, y, cQ int64
	var bk, cR, bl, bm, cS, bn, bo, bp, bq, br, bs, bt, cT, n, bu, bv int64
	var bw, bx, by, bz, bA, cU, cV, o, z, A, B, C, D, E, F, G int64
	var h, H, cW, bB, cX, bC, bD, cY, cZ, c0, c1, c2, c3 int64
	_ = bG
	bE = m.G0
	f = bE - 16
	m.G0 = f
	O = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	U = O + 1
	if U == 0 {
		goto e
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	I = e + 1
	ar = int32(uint32(I) >> 3)
	as = ar * 7
	if uint32(e) < 8 {
		goto f
	}
	Y = as
g:
	if uint32(U) <= uint32(int32(uint32(Y)>>1)) {
		goto h
	}
	at = Y + 1
	if uint32(at) < uint32(U) {
		goto i
	}
	J = at
j:
	bF = m.G0
	P = bF - 16
	m.G0 = P
	if J != 0 {
		goto k
	}
	bG = 0
	cK = *(*int64)(unsafe.Add(a, _consts[106]))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = cK
	cL = *(*int64)(unsafe.Add(a, _consts[107]))
	*(*int64)(unsafe.Add(a, uint32(f))) = cL
l:
	m.G0 = P + 16
	N = *(*int32)(unsafe.Add(a, uint32(f)+4))
	i = *(*int32)(unsafe.Add(a, uint32(f)))
	if i == 0 {
		T = N
		goto a
	}
	bL = *(*int32)(unsafe.Add(a, uint32(f)+8))
	Q = *(*int32)(unsafe.Add(a, uint32(l0)))
	if O == 0 {
		goto m
	}
	k = *(*int64)(unsafe.Add(a, uint32(l1)))
	ba = 56
	bb = 65280
	bc = 40
	bd = 16711680
	be = 24
	bf = 4278190080
	bg = 8
	bh = -1
	cM = *(*int64)(unsafe.Add(a, uint32(Q)))
	cN = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	aD = O
	aa = 0
	ab = Q
	aq = (cM ^ bh) & -9187201950435737472
n:
	if aq != 0 {
		ad = aa
		aI = ab
		X = aq
		goto o
	}
	aE = aa
	aF = ab
p:
	aG = 8
	aH = aE + aG
	ac = aF + aG
	cO = *(*int64)(unsafe.Add(a, uint32(ac)))
	bi = -9187201950435737472
	bj = cO & bi
	if bj == bi {
		aE = aH
		aF = ac
		goto p
	}
	ad = aH
	aI = ac
	X = bj ^ -9187201950435737472
o:
	aJ = int32(uint32(base.I32_wrap_i64(base.I64_ctz(X)))>>3) + ad
	cP = *(*int64)(unsafe.Add(a, uint32(Q-aJ<<7+-128)))
	l = cN ^ cP
	q = 56
	r = 65280
	s = 40
	t = 16711680
	u = 24
	v = 4278190080
	w = 8
	x = (l<<(uint(q)%64) | l&r<<(uint(s)%64) | (l&t<<(uint(u)%64) | l&v<<(uint(w)%64)) | (int64(uint64(l)>>(uint(w)%64))&v | int64(uint64(l)>>(uint(u)%64))&t | (int64(uint64(l)>>(uint(s)%64))&r | int64(uint64(l)>>(uint(q)%64))))) * -6364136223846793006
	g = x<<(uint(q)%64) | x&r<<(uint(s)%64) | (x&t<<(uint(u)%64) | x&v<<(uint(w)%64)) | (int64(uint64(x)>>(uint(w)%64))&v | int64(uint64(x)>>(uint(u)%64))&t | (int64(uint64(x)>>(uint(s)%64))&r | int64(uint64(x)>>(uint(q)%64)))) ^ l*3278503208170049880
	y = (g<<(uint(q)%64) | g&r<<(uint(s)%64) | (g&t<<(uint(u)%64) | g&v<<(uint(w)%64)) | (int64(uint64(g)>>(uint(w)%64))&v | int64(uint64(g)>>(uint(u)%64))&t | (int64(uint64(g)>>(uint(s)%64))&r | int64(uint64(g)>>(uint(q)%64))))) * (k ^ bh)
	aK = base.I32_wrap_i64(base.I64_rotl(y<<(uint(q)%64)|y&r<<(uint(s)%64)|(y&t<<(uint(u)%64)|y&v<<(uint(w)%64))|(int64(uint64(y)>>(uint(w)%64))&v|int64(uint64(y)>>(uint(u)%64))&t|(int64(uint64(y)>>(uint(s)%64))&r|int64(uint64(y)>>(uint(q)%64))))^g*(k<<(uint(ba)%64)|k&bb<<(uint(bc)%64)|(k&bd<<(uint(be)%64)|k&bf<<(uint(bg)%64))|(int64(uint64(k)>>(uint(bg)%64))&bf|int64(uint64(k)>>(uint(be)%64))&bd|(int64(uint64(k)>>(uint(bc)%64))&bb|int64(uint64(k)>>(uint(ba)%64))))), g))
	ae = N & aK
	cQ = *(*int64)(unsafe.Add(a, uint32(i+ae)))
	bk = cQ & -9187201950435737472
	if bk != 0 {
		bm = bk
		aM = ae
		goto q
	}
	aL = ae
	af = 8
r:
	ag = (aL + af) & N
	cR = *(*int64)(unsafe.Add(a, uint32(i+ag)))
	bl = cR & -9187201950435737472
	if bl == 0 {
		aL = ag
		af = af + 8
		goto r
	}
	bm = bl
	aM = ag
q:
	aN = (int32(uint32(base.I32_wrap_i64(base.I64_ctz(bm)))>>3) + aM) & N
	bM = int32(*(*int8)(unsafe.Add(a, uint32(i+aN))))
	if bM < 0 {
		W = aN
		goto s
	}
	cS = *(*int64)(unsafe.Add(a, uint32(i)))
	W = int32(uint32(base.I32_wrap_i64(base.I64_ctz(cS&-9187201950435737472))) >> 3)
s:
	aO = int32(uint32(aK) >> 25)
	*(*uint8)(unsafe.Add(a, uint32(i+W))) = uint8(aO)
	*(*uint8)(unsafe.Add(a, uint32(i+(W+-8)&N+8))) = uint8(aO)
	ah = -1
	aP = 7
	base.MemoryCopy(m, i+(W^ah)<<(uint(aP)%32), Q+(aJ^ah)<<(uint(aP)%32), int32(128))
	aQ = aD + ah
	if aQ != 0 {
		aD = aQ
		aa = ad
		ab = aI
		aq = (X + -1) & X
		goto n
	}
m:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(l0))) = i
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = bL - O
	ai = -1
	if e == 0 {
		T = ai
		goto a
	}
	aR = (e<<7 + 135) & -128
	if e+aR == -9 {
		T = ai
		goto a
	}
	Fn12726(m, Q-aR)
	a = m.M
	T = ai
a:
	m.G0 = f + 16
	return T
e:
	cI = m.G0
	p = cI - 32
	m.G0 = p
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = 57
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = 19643026
	cJ = 1
	*(*uint16)(unsafe.Add(a, uint32(p)+28)) = uint16(cJ)
	*(*int32)(unsafe.Add(a, uint32(p)+24)) = 19643056
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = p + 12
	Fn11145(m, p+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	if I != 0 {
		goto t
	}
	a8 = 0
u:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = a8 - O
	T = -1
	goto a
f:
	Y = e
	goto g
i:
	J = U
	goto j
k:
	if uint32(J) < 15 {
		goto v
	}
	if 536870911 < uint32(J) {
		goto w
	}
	bH = base.I32_div_u_s(J<<3, int32(7))
	L = int32(1) << (uint(32-base.I32_clz(bH+-1)) % 32)
x:
	a9 = base.I64_extend_i32_u(int32(128)) * base.I64_extend_i32_u(L)
	if base.I32_wrap_i64(int64(uint64(a9)>>32)) != 0 {
		goto b
	}
	ax = base.I32_wrap_i64(a9)
	if 4294967288 < uint32(ax) {
		goto b
	}
	V = L + 8
	ay = (ax + 7) & -8
	K = V + ay
	if uint32(K) < uint32(V) {
		goto b
	}
	if 2147483640 < uint32(K) {
		goto b
	}
	if K != 0 {
		goto y
	}
	az = 8
z:
	aA = az + ay
	if V == 0 {
		goto A
	}
	base.MemoryFill(m, aA, int32(255), V)
A:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 0
	aB = L + -1
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = aB
	*(*int32)(unsafe.Add(a, uint32(f))) = aA
	if uint32(L) < 9 {
		goto B
	}
	aC = int32(uint32(L)>>3) * 7
C:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = aC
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
	au = 4
	av = 8
	if uint32(J) < uint32(au) {
		goto D
	}
	aw = J&av + av
E:
	L = aw
	goto x
D:
	aw = au
	goto E
y:
	if 7 < uint32(K) {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = 0
	bI = Fn12730(m, P+12, 8, K)
	a = m.M
	if bI != 0 {
		goto G
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(P)+12))
	Z = bJ
H:
	if Z != 0 {
		az = Z
		goto z
	}
G:
	Fn8571(m, 8, K)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
F:
	bK = Fn12722(m, K)
	a = m.M
	Z = bK
	goto H
B:
	aC = aB
	goto C
t:
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	aS = 0
	aj = ar + base.B2i32(I&7 != aS)
	if aj == 1 {
		aX = aS
		goto I
	}
	ak = 0
	aT = aj & 1073741822
J:
	al = d + ak
	bn = *(*int64)(unsafe.Add(a, uint32(al)))
	bo = -1
	bp = 7
	bq = 72340172838076673
	br = 9187201950435737471
	*(*int64)(unsafe.Add(a, uint32(al))) = int64(uint64(bn^bo)>>(uint(bp)%64))&bq + (bn | br)
	aU = al + 8
	bs = *(*int64)(unsafe.Add(a, uint32(aU)))
	*(*int64)(unsafe.Add(a, uint32(aU))) = int64(uint64(bs^bo)>>(uint(bp)%64))&bq + (bs | br)
	aV = ak + 16
	aW = aT + -2
	if aW != 0 {
		ak = aV
		aT = aW
		goto J
	}
	if aj&1 == 0 {
		goto K
	}
	aX = aV
I:
	aY = d + aX
	bt = *(*int64)(unsafe.Add(a, uint32(aY)))
	*(*int64)(unsafe.Add(a, uint32(aY))) = int64(uint64(bt^-1)>>7)&72340172838076673 + (bt | 9187201950435737471)
K:
	if uint32(I) < 8 {
		goto L
	}
	cT = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(d+I))) = cT
c:
	n = *(*int64)(unsafe.Add(a, uint32(l1)))
	bu = 56
	bv = 65280
	bw = 40
	bx = 16711680
	by = 24
	bz = 4278190080
	bA = 8
	cU = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	j = 0
M:
	am = d + j
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(am))))
	if bN != 128 {
		goto d
	}
	aZ = 7
	b = d + (j^-1)<<(uint(aZ)%32)
N:
	cV = *(*int64)(unsafe.Add(a, uint32(d-j<<(uint(aZ)%32)+-128)))
	o = cU ^ cV
	z = 56
	A = 65280
	B = 40
	C = 16711680
	D = 24
	E = 4278190080
	F = 8
	G = (o<<(uint(z)%64) | o&A<<(uint(B)%64) | (o&C<<(uint(D)%64) | o&E<<(uint(F)%64)) | (int64(uint64(o)>>(uint(F)%64))&E | int64(uint64(o)>>(uint(D)%64))&C | (int64(uint64(o)>>(uint(B)%64))&A | int64(uint64(o)>>(uint(z)%64))))) * -6364136223846793006
	h = G<<(uint(z)%64) | G&A<<(uint(B)%64) | (G&C<<(uint(D)%64) | G&E<<(uint(F)%64)) | (int64(uint64(G)>>(uint(F)%64))&E | int64(uint64(G)>>(uint(D)%64))&C | (int64(uint64(G)>>(uint(B)%64))&A | int64(uint64(G)>>(uint(z)%64)))) ^ o*3278503208170049880
	H = (h<<(uint(z)%64) | h&A<<(uint(B)%64) | (h&C<<(uint(D)%64) | h&E<<(uint(F)%64)) | (int64(uint64(h)>>(uint(F)%64))&E | int64(uint64(h)>>(uint(D)%64))&C | (int64(uint64(h)>>(uint(B)%64))&A | int64(uint64(h)>>(uint(z)%64))))) * (n ^ -1)
	an = base.I32_wrap_i64(base.I64_rotl(H<<(uint(z)%64)|H&A<<(uint(B)%64)|(H&C<<(uint(D)%64)|H&E<<(uint(F)%64))|(int64(uint64(H)>>(uint(F)%64))&E|int64(uint64(H)>>(uint(D)%64))&C|(int64(uint64(H)>>(uint(B)%64))&A|int64(uint64(H)>>(uint(z)%64))))^h*(n<<(uint(bu)%64)|n&bv<<(uint(bw)%64)|(n&bx<<(uint(by)%64)|n&bz<<(uint(bA)%64))|(int64(uint64(n)>>(uint(bA)%64))&bz|int64(uint64(n)>>(uint(by)%64))&bx|(int64(uint64(n)>>(uint(bw)%64))&bv|int64(uint64(n)>>(uint(bu)%64))))), h))
	R = e & an
	cW = *(*int64)(unsafe.Add(a, uint32(d+R)))
	bB = cW & -9187201950435737472
	if bB != 0 {
		a1 = R
		bD = bB
		goto O
	}
	a0 = R
	ao = 8
P:
	ap = (a0 + ao) & e
	cX = *(*int64)(unsafe.Add(a, uint32(d+ap)))
	bC = cX & -9187201950435737472
	if bC == 0 {
		a0 = ap
		ao = ao + 8
		goto P
	}
	a1 = ap
	bD = bC
O:
	a2 = (int32(uint32(base.I32_wrap_i64(base.I64_ctz(bD)))>>3) + a1) & e
	bO = int32(*(*int8)(unsafe.Add(a, uint32(d+a2))))
	if bO < 0 {
		S = a2
		goto Q
	}
	cY = *(*int64)(unsafe.Add(a, uint32(d)))
	S = int32(uint32(base.I32_wrap_i64(base.I64_ctz(cY&-9187201950435737472))) >> 3)
Q:
	if uint32((S-R^(j-R))&e) < 8 {
		goto R
	}
	a3 = d + S
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(a3))))
	a4 = int32(uint32(an) >> 25)
	*(*uint8)(unsafe.Add(a, uint32(a3))) = uint8(a4)
	*(*uint8)(unsafe.Add(a, uint32(d+(S+-8)&e+8))) = uint8(a4)
	c = d + (S^-1)<<7
	if bP != 255 {
		goto S
	}
	a5 = 255
	*(*uint8)(unsafe.Add(a, uint32(am))) = uint8(a5)
	*(*uint8)(unsafe.Add(a, uint32(d+e&(j+-8)+8))) = uint8(a5)
	base.MemoryCopy(m, c, b, int32(128))
d:
	if j != e {
		j = j + 1
		goto M
	}
	if uint32(e) < 8 {
		goto T
	}
	a7 = as
U:
	a8 = a7
	goto u
L:
	if I == 0 {
		goto c
	}
	base.MemoryCopy(m, d+8, d, I)
	goto c
R:
	a6 = int32(uint32(an) >> 25)
	*(*uint8)(unsafe.Add(a, uint32(am))) = uint8(a6)
	*(*uint8)(unsafe.Add(a, uint32(d+e&(j+-8)+8))) = uint8(a6)
	goto d
S:
	bQ = *(*int32)(unsafe.Add(a, uint32(b)+20))
	bR = *(*int32)(unsafe.Add(a, uint32(b)+16))
	cZ = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(b)))
	c1 = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(b))) = c1
	*(*int64)(unsafe.Add(a, uint32(c))) = c0
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+8))
	c3 = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = c3
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = c2
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = bR
	bS = *(*int32)(unsafe.Add(a, uint32(b)+24))
	bT = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bT
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = bQ
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = bS
	bU = *(*int32)(unsafe.Add(a, uint32(b)+28))
	bV = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bV
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = bU
	bW = *(*int32)(unsafe.Add(a, uint32(b)+32))
	bX = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bX
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = bW
	bY = *(*int32)(unsafe.Add(a, uint32(b)+36))
	bZ = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bZ
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = bY
	b0 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	b1 = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = b1
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = b0
	b2 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	b3 = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = b3
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = b2
	b4 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	b5 = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = b5
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = b4
	b6 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	b7 = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = b7
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = b6
	b8 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	b9 = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = b9
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = b8
	ca = *(*int32)(unsafe.Add(a, uint32(b)+60))
	cb = *(*int32)(unsafe.Add(a, uint32(c)+60))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cb
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = ca
	cc = *(*int32)(unsafe.Add(a, uint32(b)+64))
	cd = *(*int32)(unsafe.Add(a, uint32(c)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cd
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = cc
	ce = *(*int32)(unsafe.Add(a, uint32(b)+68))
	cf = *(*int32)(unsafe.Add(a, uint32(c)+68))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cf
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = ce
	cg = *(*int32)(unsafe.Add(a, uint32(b)+72))
	ch = *(*int32)(unsafe.Add(a, uint32(c)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ch
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = cg
	ci = *(*int32)(unsafe.Add(a, uint32(b)+76))
	cj = *(*int32)(unsafe.Add(a, uint32(c)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cj
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = ci
	ck = *(*int32)(unsafe.Add(a, uint32(b)+80))
	cl = *(*int32)(unsafe.Add(a, uint32(c)+80))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cl
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = ck
	cm = *(*int32)(unsafe.Add(a, uint32(b)+84))
	cn = *(*int32)(unsafe.Add(a, uint32(c)+84))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cn
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = cm
	co = *(*int32)(unsafe.Add(a, uint32(b)+88))
	cp = *(*int32)(unsafe.Add(a, uint32(c)+88))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cp
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = co
	cq = *(*int32)(unsafe.Add(a, uint32(b)+92))
	cr = *(*int32)(unsafe.Add(a, uint32(c)+92))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cr
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = cq
	cs = *(*int32)(unsafe.Add(a, uint32(b)+96))
	ct = *(*int32)(unsafe.Add(a, uint32(c)+96))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ct
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = cs
	cu = *(*int32)(unsafe.Add(a, uint32(b)+100))
	cv = *(*int32)(unsafe.Add(a, uint32(c)+100))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cv
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = cu
	cw = *(*int32)(unsafe.Add(a, uint32(b)+104))
	cx = *(*int32)(unsafe.Add(a, uint32(c)+104))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cx
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = cw
	cy = *(*int32)(unsafe.Add(a, uint32(b)+108))
	cz = *(*int32)(unsafe.Add(a, uint32(c)+108))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cz
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = cy
	cA = *(*int32)(unsafe.Add(a, uint32(b)+112))
	cB = *(*int32)(unsafe.Add(a, uint32(c)+112))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = cB
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = cA
	cC = *(*int32)(unsafe.Add(a, uint32(b)+116))
	cD = *(*int32)(unsafe.Add(a, uint32(c)+116))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cD
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = cC
	cE = *(*int32)(unsafe.Add(a, uint32(b)+120))
	cF = *(*int32)(unsafe.Add(a, uint32(c)+120))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cF
	*(*int32)(unsafe.Add(a, uint32(c)+120)) = cE
	cG = *(*int32)(unsafe.Add(a, uint32(b)+124))
	cH = *(*int32)(unsafe.Add(a, uint32(c)+124))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cH
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = cG
	goto N
T:
	a7 = e
	goto U
}
func Fn10329(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var cT, b, ar, aW, as, at, aX, aY, aZ, au, a0, cU, a1, av, aw, P int32
	var a2, cV, X, a3, a4, a5, a6, cW, a7, l, cX, cY, a8, Y, cZ, c0 int32
	var c1, c2, D, a9, ba, c3, c4, c5, c6, Z, bb, c7, bc, e, c8, bd int32
	var be, bf, c9, da, Q, db, dc, dd, E, bg, bh, de, df, dg, dh, h int32
	var di, dj, bi, aa, dk, dl, dm, dn, F, bj, bk, do, dp, dq, dr, ab int32
	var bl, ds, bm, f, dt, G, ac, bn, i, bo, du, n, dv, o, dw, bp int32
	var dx, dy, dz, bq, br, dA, dB, ax, dC, ay, bs, R, bt, bu, dD, dE int32
	var dF, dG, dH, dI, dJ, dK, dL, bv, dM, q, bw, az, dN, bx, aA, aB int32
	var dO, ad, dP, by, dQ, S, bz, bA, T, ae, bB, bC, bD, aC, bE, dR int32
	var dS, bF, bG, dT, U, dU, dV, dW, dX, dY, r, af, bH, bI, bJ, bK int32
	var dZ, d0, d, bL, bM, ag, A, d1, H, aD, bN, d2, V, d3, bO, bP int32
	var s, t, u, aE, bQ, aF, aG, bR, bS, bT, aH, bU, d4, bV, aI, aJ int32
	var bW, bX, d5, c, d6, d7, ah, d8, bY, bZ, b0, b1, b2, b3, W, d9 int32
	var ea, I, ai, b4, aj, eb, v, ec, ed, b5, b6, ak, b7, b8, b9, aK int32
	var B, al, aL, aM, ca, cb, ee, J, aN, ef, w, p, eg, eh, ei, cc int32
	var ej, ek, el, cd, ce, em, en, eo, x, y, z, j, cf, cg, ep, ch int32
	var ci, eq, er, es, K, cj, ck, et, eu, ev, ew, C, ex, ey, cl, am int32
	var ez, eA, eB, eC, L, cm, cn, eD, eE, eF, eG, aO, an, co, eH, g int32
	var eI, aP, cp, aQ, aR, cq, cr, cs, aS, ct, eJ, cu, aT, aU, cv, cw int32
	var cx, cy, cz, N, ao, cA, ap, k, cB, cC, eK, aq, O, cD, cE, cF int32
	var eL, cG, cH int32
	var eM, eN, eO, eP, eQ, eR, eS, eT, eU, eV, eW, eX, eY, eZ, e0, e1 int64
	var aV, cI, e2, e3, e4, e5, cJ, cK, cL, cM, cN, e6, e7, e8, e9, fa int64
	var fb, fc, fd, fe, ff, fg, fh, fi, fj, fk, fl, fm, fn, fo, fp, fq int64
	var fr, cO, cP, cQ, cR, cS int64
	_, _ = eg, eK
	cT = m.G0
	b = cT - 224
	m.G0 = b
	ar = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if ar == 20158236 {
		goto p
	}
	aW = 20158236
	as = *(*int32)(unsafe.Add(a, uint32(ar+172)))
	if as != 0 {
		goto P
	}
	at = ar
Q:
	if at != aW {
		goto R
	}
	aw = 1
q:
	if aw != 0 {
		goto p
	}
	P = *(*int32)(unsafe.Add(a, _consts[146]))
	if 1073741823 < P {
		goto g
	}
	*(*int32)(unsafe.Add(a, _consts[146])) = P + 1
	if P == 1073741823 {
		goto g
	}
	*(*int32)(unsafe.Add(a, _consts[146])) = P
	if P != 0 {
		goto g
	}
	Fn2144(m, 20158236)
	a = m.M
g:
	if l1&1 == 0 {
		goto S
	}
	a2 = *(*int32)(unsafe.Add(a, _consts[146]))
	if 1073741824 <= a2 {
		goto T
	}
	*(*int32)(unsafe.Add(a, _consts[146])) = a2 + 1
T:
	cV = int32(*(*uint8)(unsafe.Add(a, _consts[147])))
	if cV&2 == 0 {
		goto U
	}
	X = *(*int32)(unsafe.Add(a, _consts[148]))
	a3 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < a3 {
		a7 = X
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = a3 + 1
	l = X
V:
	if l != 0 {
		goto W
	}
	cX = 0
	cY = *(*int32)(unsafe.Add(a, _consts[70]))
	a8 = cY + 88
	Y = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = cX
	if Y == 0 {
		goto X
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	c0 = *(*int32)(unsafe.Add(a, _consts[89]))
	if c0 == 2 {
		goto Y
	}
	c1 = 0
	c2 = m.G0
	D = c2 - 16
	m.G0 = D
	a9 = *(*int32)(unsafe.Add(a, _consts[87]))
	*(*int32)(unsafe.Add(a, _consts[87])) = c1
	ba = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = ba
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = a9
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = b + 223
	c3 = *(*int32)(unsafe.Add(a, _consts[89]))
	if c3 != 2 {
		goto Z
	}
	Fn4273(m, ba)
	a = m.M
	c4 = 0
	*(*int32)(unsafe.Add(a, _consts[87])) = a9
	c5 = int32(*(*uint8)(unsafe.Add(a, _consts[88])))
	if c5 == c4 {
		goto s
	}
	Fn8563(m)
	a = m.M
s:
	m.G0 = D + 16
Y:
	c6 = *(*int32)(unsafe.Add(a, _consts[90]))
	if cZ == c6 {
		goto aa
	}
	Z = b + 176
	bb = 0
	c7 = m.G0
	bc = 48
	e = c7 - bc
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = Y
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+8)) = uint8(bb)
	*(*uint8)(unsafe.Add(a, uint32(e)+36)) = uint8(bb)
	c8 = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+47)) = uint8(c8)
	Fn11411(m, e+36, e+47)
	a = m.M
	eM = *(*int64)(unsafe.Add(a, uint32(e)+32))
	*(*int64)(unsafe.Add(a, uint32(Z)+24)) = eM
	eN = *(*int64)(unsafe.Add(a, uint32(e)+24))
	*(*int64)(unsafe.Add(a, uint32(Z)+16)) = eN
	eO = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(Z)+8)) = eO
	eP = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(Z))) = eP
	m.G0 = e + bc
ab:
	aj = b + 176
	fb = *(*int64)(unsafe.Add(a, uint32(aj)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = fb
	fc = *(*int64)(unsafe.Add(a, uint32(aj)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = fc
	fd = *(*int64)(unsafe.Add(a, uint32(aj)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = fd
	fe = *(*int64)(unsafe.Add(a, uint32(aj)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = fe
ac:
	J = *(*int32)(unsafe.Add(a, uint32(b)+32))
	aN = *(*int32)(unsafe.Add(a, uint32(b)+28))
	ef = *(*int32)(unsafe.Add(a, uint32(b)+24))
	w = 7
	p = Fn12723(m, w)
	a = m.M
	if p == 0 {
		goto ad
	}
	eg = 0
	eh = *(*int32)(unsafe.Add(a, _consts[149]))
	*(*int32)(unsafe.Add(a, uint32(p)+3)) = eh
	ei = *(*int32)(unsafe.Add(a, _consts[150]))
	*(*int32)(unsafe.Add(a, uint32(p))) = ei
	if ef != 0 {
		goto ae
	}
	x = w
	y = p
	z = 7
b:
	j = Fn12723(m, 72)
	a = m.M
	if j == 0 {
		goto af
	}
	cf = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < cf {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = cf + 1
ag:
	cg = -1
	*(*int32)(unsafe.Add(a, uint32(j)+56)) = cg
	ep = 0
	*(*int32)(unsafe.Add(a, uint32(j)+32)) = ep
	*(*int32)(unsafe.Add(a, uint32(j)+28)) = z
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = y
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = x
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = -2147483564
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(j))) = cg
	ch = *(*int32)(unsafe.Add(a, _consts[146]))
	if 1073741823 < ch {
		aq = j
		goto h
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, _consts[146])) = ci
	if ci != 0 {
		aq = j
		goto h
	}
	Fn2144(m, 20158236)
	a = m.M
	aq = j
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aq
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
ah:
	m.G0 = b + 224
	return
t:
	eL = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+38)))
	switch eL {
	default:
	case 1:
		goto ai
	case 2:
		cH = cD
		goto u
	}
v:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = cE
	goto ah
d:
	cD = 0
	cE = O
	cF = 1
	goto t
aj:
	Fn11121(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ak:
	Fn8570(m, am)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	eq = *(*int32)(unsafe.Add(a, _consts[151]))
	if eq == 2 {
		goto al
	}
	er = 0
	es = m.G0
	K = es - 16
	m.G0 = K
	cj = *(*int32)(unsafe.Add(a, _consts[87]))
	*(*int32)(unsafe.Add(a, _consts[87])) = er
	ck = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = ck
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = cj
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = b + 223
	et = *(*int32)(unsafe.Add(a, _consts[151]))
	if et != 2 {
		goto am
	}
	Fn4273(m, ck)
	a = m.M
	eu = 0
	*(*int32)(unsafe.Add(a, _consts[87])) = cj
	ev = int32(*(*uint8)(unsafe.Add(a, _consts[88])))
	if ev == eu {
		goto w
	}
	Fn8563(m)
	a = m.M
w:
	m.G0 = K + 16
al:
	ew = *(*int32)(unsafe.Add(a, _consts[152]))
	C = Fn862(m, ew, l2)
	a = m.M
	if C != 0 {
		goto an
	}
	ex = 0
	ey = *(*int32)(unsafe.Add(a, _consts[70]))
	cl = ey + 88
	am = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = ex
	if am == 0 {
		goto ao
	}
	ez = *(*int32)(unsafe.Add(a, uint32(am)+4))
	eA = *(*int32)(unsafe.Add(a, _consts[89]))
	if eA == 2 {
		goto ap
	}
	eB = 0
	eC = m.G0
	L = eC - 16
	m.G0 = L
	cm = *(*int32)(unsafe.Add(a, _consts[87]))
	*(*int32)(unsafe.Add(a, _consts[87])) = eB
	cn = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = cn
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = cm
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = b + 223
	eD = *(*int32)(unsafe.Add(a, _consts[89]))
	if eD != 2 {
		goto aq
	}
	Fn4273(m, cn)
	a = m.M
	eE = 0
	*(*int32)(unsafe.Add(a, _consts[87])) = cm
	eF = int32(*(*uint8)(unsafe.Add(a, _consts[88])))
	if eF == eE {
		goto x
	}
	Fn8563(m)
	a = m.M
x:
	m.G0 = L + 16
ap:
	eG = *(*int32)(unsafe.Add(a, _consts[90]))
	if ez == eG {
		goto ak
	}
	aO = 48
	an = b + aO
	co = 0
	eH = m.G0
	g = eH - aO
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = am
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(g)+8)) = uint8(co)
	*(*uint8)(unsafe.Add(a, uint32(g)+36)) = uint8(co)
	eI = 1
	*(*uint8)(unsafe.Add(a, uint32(g)+47)) = uint8(eI)
	Fn11411(m, g+36, g+47)
	a = m.M
	fj = *(*int64)(unsafe.Add(a, uint32(g)+32))
	*(*int64)(unsafe.Add(a, uint32(an)+24)) = fj
	fk = *(*int64)(unsafe.Add(a, uint32(g)+24))
	*(*int64)(unsafe.Add(a, uint32(an)+16)) = fk
	fl = *(*int64)(unsafe.Add(a, uint32(g)+16))
	*(*int64)(unsafe.Add(a, uint32(an)+8)) = fl
	fm = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(an))) = fm
	m.G0 = g + aO
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 1
	ap = b + 48
	fn = *(*int64)(unsafe.Add(a, uint32(ap)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = fn
	fo = *(*int64)(unsafe.Add(a, uint32(ap)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = fo
	fp = *(*int64)(unsafe.Add(a, uint32(ap)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = fp
	fq = *(*int64)(unsafe.Add(a, uint32(ap)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = fq
	Fn8816(m, b+168)
	a = m.M
i:
	k = Fn12723(m, 72)
	a = m.M
	if k == 0 {
		goto aj
	}
	cB = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < cB {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = cB + 1
as:
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = l2
	cC = -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cC
	fr = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = fr
	eK = 0
	cO = *(*int64)(unsafe.Add(a, _consts[153]))
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = cO
	cP = *(*int64)(unsafe.Add(a, _consts[154]))
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = cP
	cQ = *(*int64)(unsafe.Add(a, _consts[155]))
	*(*int64)(unsafe.Add(a, uint32(k)+32)) = cQ
	cR = *(*int64)(unsafe.Add(a, _consts[156]))
	*(*int64)(unsafe.Add(a, uint32(k)+40)) = cR
	cS = *(*int64)(unsafe.Add(a, _consts[157]))
	*(*int64)(unsafe.Add(a, uint32(k)+48)) = cS
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = cS
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = cR
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = cQ
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = cP
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = cO
	*(*int32)(unsafe.Add(a, uint32(k)+56)) = cC
	aq = k
	goto h
af:
	Fn11121(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ad:
	Fn8571(m, 1, 7)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	Fn8570(m, Y)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
at:
	Fn11121(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
y:
	Fn8594(m, 19779544, 81, 19764356)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
au:
	Fn8570(m, aa)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
av:
	em = *(*int32)(unsafe.Add(a, uint32(b)+12))
	en = *(*int32)(unsafe.Add(a, uint32(b)+8))
	eo = *(*int32)(unsafe.Add(a, uint32(b)+4))
	x = eo
	y = en
	z = em
	goto b
W:
	eb = m.G0
	v = eb - 48
	m.G0 = v
	ec = *(*int32)(unsafe.Add(a, uint32(l)+4))
	ed = int32(*(*uint8)(unsafe.Add(a, uint32(ec)+87)))
	if ed&16 != 0 {
		goto aw
	}
	b5 = *(*int32)(unsafe.Add(a, _consts[68]))
	if 1073741823 < b5 {
		goto ax
	}
	*(*int32)(unsafe.Add(a, _consts[68])) = b5 + 1
ax:
	b6 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < b6 {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = b6 + 1
ay:
	ak = Fn12722(m, 8)
	a = m.M
	if ak == 0 {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(ak)+4)) = 20225472
	*(*int32)(unsafe.Add(a, uint32(ak))) = l
	b7 = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+36)) = uint8(b7)
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 19765972
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ak
	b8 = 1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b8
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(b7)
	aM = b8
z:
	*(*int32)(unsafe.Add(a, uint32(b))) = aM
	m.G0 = v + 48
	ca = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ca {
		goto A
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cb
	if cb != 0 {
		goto A
	}
	Fn2144(m, l)
	a = m.M
A:
	ee = *(*int32)(unsafe.Add(a, uint32(b)))
	if ee != 1 {
		goto av
	}
	goto ac
X:
	I = b + 176
	ai = Fn12722(m, 8)
	a = m.M
	if ai != 0 {
		goto aA
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
S:
	c9 = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	da = int32(*(*uint8)(unsafe.Add(a, uint32(c9)+87)))
	if da&16 != 0 {
		goto aB
	}
	Q = *(*int32)(unsafe.Add(a, _consts[68]))
	if 1073741824 <= Q {
		goto e
	}
	*(*int32)(unsafe.Add(a, _consts[68])) = Q + 1
	if Q == 1073741823 {
		goto e
	}
	*(*int32)(unsafe.Add(a, _consts[68])) = Q
	if Q != 0 {
		goto e
	}
	Fn2144(m, 20225472)
	a = m.M
	goto e
p:
	bd = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < bd {
		bf = 1
		goto aC
	}
	be = 1
	*(*int32)(unsafe.Add(a, uint32(l2))) = bd + be
	bf = be
aC:
	cD = bf
	cE = l2
	cF = 0
	goto t
j:
	aw = av
	goto q
P:
	aY = 0
	aZ = *(*int32)(unsafe.Add(a, uint32(as+8)))
	if aZ < 1 {
		av = aY
		goto j
	}
	au = as + 16
	a0 = aZ
aD:
	cU = *(*int32)(unsafe.Add(a, uint32(au)))
	if cU == aW {
		goto aE
	}
	a1 = a0 + -1
	if a1 == 0 {
		av = aY
		goto j
	}
	au = au + 4
	a0 = a1
	goto aD
aF:
	av = 0
	goto j
R:
	aX = *(*int32)(unsafe.Add(a, uint32(at+128)))
	if aX != 0 {
		at = aX
		goto Q
	}
	goto aF
aE:
	aw = 1
	goto q
r:
	l = a7
	goto V
U:
	a4 = *(*int32)(unsafe.Add(a, _consts[158]))
	a5 = Fn12692(m, a4, 46)
	a = m.M
	if a5 != 0 {
		goto aG
	}
	a6 = a4
aH:
	cW = Fn3052(m, a6)
	a = m.M
	a7 = cW
	goto r
aG:
	a6 = a5 + 1
	goto aH
Z:
	Fn11406(m, D+4)
	a = m.M
	goto s
aB:
	db = *(*int32)(unsafe.Add(a, _consts[151]))
	if db == 2 {
		goto aI
	}
	dc = 0
	dd = m.G0
	E = dd - 16
	m.G0 = E
	bg = *(*int32)(unsafe.Add(a, _consts[87]))
	*(*int32)(unsafe.Add(a, _consts[87])) = dc
	bh = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = bh
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = bg
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = b + 223
	de = *(*int32)(unsafe.Add(a, _consts[151]))
	if de != 2 {
		goto aJ
	}
	Fn4273(m, bh)
	a = m.M
	df = 0
	*(*int32)(unsafe.Add(a, _consts[87])) = bg
	dg = int32(*(*uint8)(unsafe.Add(a, _consts[88])))
	if dg == df {
		goto B
	}
	Fn8563(m)
	a = m.M
B:
	m.G0 = E + 16
aI:
	dh = *(*int32)(unsafe.Add(a, _consts[152]))
	h = Fn862(m, dh, l2)
	a = m.M
	if h != 0 {
		goto aK
	}
	di = 0
	dj = *(*int32)(unsafe.Add(a, _consts[70]))
	bi = dj + 88
	aa = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = di
	if aa == 0 {
		goto aL
	}
	dk = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	dl = *(*int32)(unsafe.Add(a, _consts[89]))
	if dl == 2 {
		goto aM
	}
	dm = 0
	dn = m.G0
	F = dn - 16
	m.G0 = F
	bj = *(*int32)(unsafe.Add(a, _consts[87]))
	*(*int32)(unsafe.Add(a, _consts[87])) = dm
	bk = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = bk
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = bj
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = b + 223
	do = *(*int32)(unsafe.Add(a, _consts[89]))
	if do != 2 {
		goto aN
	}
	Fn4273(m, bk)
	a = m.M
	dp = 0
	*(*int32)(unsafe.Add(a, _consts[87])) = bj
	dq = int32(*(*uint8)(unsafe.Add(a, _consts[88])))
	if dq == dp {
		goto C
	}
	Fn8563(m)
	a = m.M
C:
	m.G0 = F + 16
aM:
	dr = *(*int32)(unsafe.Add(a, _consts[90]))
	if dk == dr {
		goto au
	}
	ab = b + 176
	bl = 0
	ds = m.G0
	bm = 48
	f = ds - bm
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = aa
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+8)) = uint8(bl)
	*(*uint8)(unsafe.Add(a, uint32(f)+36)) = uint8(bl)
	dt = 1
	*(*uint8)(unsafe.Add(a, uint32(f)+47)) = uint8(dt)
	Fn11411(m, f+36, f+47)
	a = m.M
	eQ = *(*int64)(unsafe.Add(a, uint32(f)+32))
	*(*int64)(unsafe.Add(a, uint32(ab)+24)) = eQ
	eR = *(*int64)(unsafe.Add(a, uint32(f)+24))
	*(*int64)(unsafe.Add(a, uint32(ab)+16)) = eR
	eS = *(*int64)(unsafe.Add(a, uint32(f)+16))
	*(*int64)(unsafe.Add(a, uint32(ab)+8)) = eS
	eT = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(ab))) = eT
	m.G0 = f + bm
	eU = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = eU
	eV = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = eV
	eW = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = eW
	eX = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = eX
aO:
	eY = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = eY
	eZ = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = eZ
	e0 = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = e0
	e1 = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = e1
	i = *(*int32)(unsafe.Add(a, _consts[75]))
	bo = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bo {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = bo + 1
aP:
	du = int32(*(*uint8)(unsafe.Add(a, uint32(b)+108)))
	if du == 3 {
		goto aQ
	}
	n = b + 80
	dv = m.G0
	o = dv - 16
	m.G0 = o
	dw = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	bp = 1
	*(*uint8)(unsafe.Add(a, uint32(n))) = uint8(bp)
	if dw != bp {
		goto D
	}
	dx = 0
	dy = *(*int32)(unsafe.Add(a, _consts[87]))
	*(*int32)(unsafe.Add(a, _consts[87])) = dx
	dz = Fn4272(m)
	a = m.M
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	br = 1
	*(*uint8)(unsafe.Add(a, uint32(n))) = uint8(br)
	*(*uint8)(unsafe.Add(a, uint32(o)+8)) = uint8(bq)
	if bq == br {
		goto aR
	}
	Fn4273(m, dz)
	a = m.M
	dA = 0
	*(*int32)(unsafe.Add(a, _consts[87])) = dy
	dB = int32(*(*uint8)(unsafe.Add(a, _consts[88])))
	if dB == dA {
		goto D
	}
	Fn8563(m)
	a = m.M
D:
	aV = *(*int64)(unsafe.Add(a, uint32(n)+8))
	if aV == 0 {
		goto aS
	}
	*(*int64)(unsafe.Add(a, uint32(o))) = aV
	ax = *(*int32)(unsafe.Add(a, _consts[159]))
	if 2 < uint32(ax) {
		goto aT
	}
	dC = Fn11390(m, ax)
	a = m.M
	R = dC
aU:
	bt = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(R))) = bt + -1
	cI = *(*int64)(unsafe.Add(a, uint32(R)+8))
	if bt != 1 {
		goto aV
	}
	Fn11391(m, R)
	a = m.M
aV:
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = cI
	if aV == cI {
		goto aW
	}
aS:
	bu = 0
	*(*uint8)(unsafe.Add(a, uint32(n))) = uint8(bu)
	dD = *(*int32)(unsafe.Add(a, _consts[87]))
	*(*int32)(unsafe.Add(a, _consts[87])) = bu
	dE = Fn4272(m)
	a = m.M
	dF = int32(*(*uint8)(unsafe.Add(a, uint32(n)+28)))
	if dF == 3 {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = n
	Fn11404(m, b+108, o+8)
	a = m.M
aX:
	Fn4273(m, dE)
	a = m.M
	dG = 0
	*(*int32)(unsafe.Add(a, _consts[87])) = dD
	dH = int32(*(*uint8)(unsafe.Add(a, _consts[88])))
	if dH == dG {
		goto aY
	}
	Fn8563(m)
	a = m.M
aY:
	dI = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if dI != 1 {
		goto E
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(n)+20))
	if dJ != 0 {
		goto E
	}
	m.G0 = o + 16
	bv = b + 104
aZ:
	dM = *(*int32)(unsafe.Add(a, uint32(bv)))
	q = *(*int32)(unsafe.Add(a, uint32(dM)+4))
	bw = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bw {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = bw + 1
a0:
	az = 0
	if q == az {
		r = az
		goto a
	}
	if i == 0 {
		r = az
		goto a
	}
	dN = *(*int32)(unsafe.Add(a, uint32(i+4)))
	bx = *(*int32)(unsafe.Add(a, uint32(dN+84)))
	if bx&67108864 == 0 {
		goto a1
	}
	aA = 0
	aB = *(*int32)(unsafe.Add(a, _consts[70]))
	dO = Fn3721(m, aB, 2)
	a = m.M
	if dO == aA {
		goto a2
	}
	ad = aB + 88
	dP = *(*int32)(unsafe.Add(a, uint32(ad)))
	by = 0
	*(*int32)(unsafe.Add(a, uint32(ad))) = by
	dQ = *(*int32)(unsafe.Add(a, _consts[160]))
	S = Fn3052(m, 16924155)
	a = m.M
	if S == by {
		goto k
	}
	Fn4107(m, aB, dQ, S)
	a = m.M
	bz = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bz {
		goto k
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bA
	if bA != 0 {
		goto k
	}
	Fn2144(m, S)
	a = m.M
k:
	T = 0
	Fn4119(m, 16924106, T)
	a = m.M
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = dP
	if ae == T {
		r = T
		goto a
	}
	bB = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < bB {
		r = T
		goto a
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = bC
	if bC != 0 {
		r = T
		goto a
	}
	Fn2144(m, ae)
	a = m.M
	af = 0
l:
	bH = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bH {
		goto F
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bI
	if bI != 0 {
		goto F
	}
	Fn2144(m, q)
	a = m.M
F:
	bJ = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bJ {
		goto G
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bK
	if bK != 0 {
		goto G
	}
	Fn2144(m, i)
	a = m.M
G:
	if af != 0 {
		goto a3
	}
	e2 = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = e2
	e3 = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = e3
	e4 = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = e4
	dZ = *(*int32)(unsafe.Add(a, uint32(b)+84))
	d0 = *(*int32)(unsafe.Add(a, uint32(b)+80))
	s = 1
	t = d0
	u = dZ
c:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	e6 = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = e6
	e7 = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = e7
	e8 = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = e8
m:
	d9 = *(*int32)(unsafe.Add(a, uint32(b)))
	if d9 != -1 {
		goto a4
	}
	ea = *(*int32)(unsafe.Add(a, uint32(b)+4))
	O = ea
	goto d
aJ:
	Fn10478(m, E+4)
	a = m.M
	goto B
aK:
	aE = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if aE == 20158236 {
		goto H
	}
	bQ = 20158236
	aF = *(*int32)(unsafe.Add(a, uint32(aE+172)))
	if aF != 0 {
		goto a5
	}
	aG = aE
a6:
	if aG != bQ {
		goto a7
	}
	aJ = 1
I:
	if aJ != 0 {
		goto H
	}
	bW = *(*int32)(unsafe.Add(a, _consts[146]))
	if 1073741823 < bW {
		goto a8
	}
	*(*int32)(unsafe.Add(a, _consts[146])) = bW + 1
a8:
	bX = 20158236
	d5 = m.G0
	c = d5 - 64
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bX
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 19618064
	*(*int64)(unsafe.Add(a, uint32(c)+52)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = c + 32
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = c + 12
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = c + 8
	d6 = Fn9156(m, c+16, c+44)
	a = m.M
	if d6 != 0 {
		goto a9
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = d7
	e9 = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = e9
	ah = Fn12722(m, 12)
	a = m.M
	if ah == 0 {
		goto ba
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(ah)+8)) = d8
	fa = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(ah))) = fa
	bY = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+36)) = uint8(bY)
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 19577000
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ah
	bZ = 1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bZ
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(bY)
	*(*int32)(unsafe.Add(a, uint32(b))) = bZ
	b0 = *(*int32)(unsafe.Add(a, _consts[146]))
	if 1073741823 < b0 {
		goto J
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, _consts[146])) = b1
	if b1 != 0 {
		goto J
	}
	Fn2144(m, bX)
	a = m.M
J:
	m.G0 = c + 64
	b2 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < b2 {
		goto m
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = b3
	if b3 == 0 {
		goto K
	}
	goto m
aL:
	G = b + 136
	ac = Fn12722(m, 8)
	a = m.M
	if ac != 0 {
		goto bb
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aN:
	Fn11406(m, F+4)
	a = m.M
	goto C
bb:
	*(*int32)(unsafe.Add(a, uint32(ac)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(ac))) = 19765396
	bn = 0
	*(*uint8)(unsafe.Add(a, uint32(G)+28)) = uint8(bn)
	*(*int32)(unsafe.Add(a, uint32(G)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(G)+20)) = ac
	*(*int32)(unsafe.Add(a, uint32(G)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(G)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(G))) = uint8(bn)
	goto aO
aQ:
	dK = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if dK != 1 {
		goto y
	}
	dL = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if dL != 0 {
		goto y
	}
	bv = b + 104
	goto aZ
E:
	Fn8672(m, 19779544, 40, 19764436)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aW:
	Fn11405(m, o, o+8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
L:
	base.Wasm_trap_unreachable()
	for {
	}
aR:
	Fn10203(m, o+8, 17063712, 20103702, 20103736)
	a = m.M
	goto L
aT:
	ay = ax + -8
	bs = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = bs + 1
	if bs <= -1 {
		goto L
	}
	R = ay
	goto aU
a:
	af = r
	goto l
a1:
	bG = *(*int32)(unsafe.Add(a, uint32(q+4)))
	dT = int32(*(*uint8)(unsafe.Add(a, uint32(bG+87))))
	if dT&64 != 0 {
		goto bc
	}
	U = q
bd:
	dU = *(*int32)(unsafe.Add(a, uint32(U+4)))
	dV = *(*int32)(unsafe.Add(a, uint32(dU+84)))
	if -1 < dV {
		goto f
	}
	if -1 < bx {
		goto f
	}
	dW = *(*int32)(unsafe.Add(a, uint32(U+84)))
	if dW&1073741824 == 0 {
		goto f
	}
	dX = int32(*(*uint8)(unsafe.Add(a, uint32(i+87))))
	if dX&64 == 0 {
		goto f
	}
	dY = Fn2627(m, U, i)
	a = m.M
	af = dY
	goto l
a2:
	bD = *(*int32)(unsafe.Add(a, uint32(i+8)))
	if bD < 1 {
		r = aA
		goto a
	}
	aC = i + 16
	bE = bD
be:
	dR = *(*int32)(unsafe.Add(a, uint32(aC)))
	dS = Fn4118(m, q, dR)
	a = m.M
	if dS != 0 {
		goto bf
	}
	bF = bE + -1
	if bF == 0 {
		r = aA
		goto a
	}
	aC = aC + 4
	bE = bF
	goto be
bf:
	af = 1
	goto l
f:
	r = base.B2i32(U == i)
	goto a
bc:
	U = bG
	goto bd
a3:
	d = Fn12723(m, 72)
	a = m.M
	if d == 0 {
		goto at
	}
	bL = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < bL {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = bL + 1
bg:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = l2
	bM = -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bM
	e5 = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = e5
	ag = 0
	cJ = *(*int64)(unsafe.Add(a, _consts[161]))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = cJ
	cK = *(*int64)(unsafe.Add(a, _consts[162]))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = cK
	cL = *(*int64)(unsafe.Add(a, _consts[163]))
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = cL
	cM = *(*int64)(unsafe.Add(a, _consts[164]))
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = cM
	cN = *(*int64)(unsafe.Add(a, _consts[165]))
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = cN
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = cN
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = cM
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = cL
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = cK
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = cJ
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = bM
	A = 1
	d1 = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if d1 == ag {
		s = ag
		t = d
		u = A
		goto c
	}
	H = *(*int32)(unsafe.Add(a, uint32(b)+104))
	aD = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if aD == 0 {
		goto bh
	}
	bN = *(*int32)(unsafe.Add(a, uint32(H)))
	if bN == 0 {
		goto bi
	}
	m.T0[bN].(func(*base.Module, int32))(m, aD)
	a = m.M
bi:
	d2 = *(*int32)(unsafe.Add(a, uint32(H)+4))
	if d2 == 0 {
		s = ag
		t = d
		u = A
		goto c
	}
	Fn12726(m, aD)
	a = m.M
	s = ag
	t = d
	u = A
	goto c
bh:
	V = 0
	d3 = *(*int32)(unsafe.Add(a, _consts[87]))
	if !(V < d3) {
		Fn8601(m, H)
		a = m.M
		s = V
		t = d
		u = A
		goto c
	}
	bO = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bO {
		s = V
		t = d
		u = A
		goto c
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bP
	if bP != 0 {
		s = V
		t = d
		u = A
		goto c
	}
	Fn2144(m, H)
	a = m.M
	s = V
	t = d
	u = A
	goto c
K:
	Fn2144(m, h)
	a = m.M
	goto m
H:
	W = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < W {
		O = h
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = W + 1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(b))) = -1
	if W == 1073741823 {
		O = h
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = W
	if W != 0 {
		O = h
		goto d
	}
	goto K
n:
	aJ = aI
	goto I
a5:
	bS = 0
	bT = *(*int32)(unsafe.Add(a, uint32(aF+8)))
	if bT < 1 {
		aI = bS
		goto n
	}
	aH = aF + 16
	bU = bT
bj:
	d4 = *(*int32)(unsafe.Add(a, uint32(aH)))
	if d4 == bQ {
		goto bk
	}
	bV = bU + -1
	if bV == 0 {
		aI = bS
		goto n
	}
	aH = aH + 4
	bU = bV
	goto bj
bl:
	aI = 0
	goto n
a7:
	bR = *(*int32)(unsafe.Add(a, uint32(aG+128)))
	if bR != 0 {
		aG = bR
		goto a6
	}
	goto bl
bk:
	aJ = 1
	goto I
ba:
	Fn8571(m, 4, 12)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a9:
	Fn8600(m, 20089860, 55, c+63, 19589428, 20089916)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a4:
	Fn9637(m, b)
	a = m.M
	goto e
aA:
	*(*int32)(unsafe.Add(a, uint32(ai)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(ai))) = 19765396
	b4 = 0
	*(*uint8)(unsafe.Add(a, uint32(I)+28)) = uint8(b4)
	*(*int32)(unsafe.Add(a, uint32(I)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(I)+20)) = ai
	*(*int32)(unsafe.Add(a, uint32(I)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(I)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(I))) = uint8(b4)
	goto ab
bm:
	Fn8633(m, 1, B)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
az:
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aw:
	*(*int32)(unsafe.Add(a, uint32(v)+44)) = 0
	b9 = Fn3114(m, l, v+44)
	a = m.M
	if b9 == 0 {
		Fn8616(m, v+8)
		a = m.M
		ff = *(*int64)(unsafe.Add(a, uint32(v)+8))
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = ff
		aK = v + 16
		fg = *(*int64)(unsafe.Add(a, uint32(aK)))
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = fg
		fh = *(*int64)(unsafe.Add(a, uint32(aK)+8))
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = fh
		fi = *(*int64)(unsafe.Add(a, uint32(aK)+16))
		*(*int64)(unsafe.Add(a, uint32(b)+32)) = fi
		aM = 1
		goto z
	}
	B = *(*int32)(unsafe.Add(a, uint32(v)+44))
	if B != 0 {
		goto bn
	}
	aL = 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aL
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = B
	aM = 0
	goto z
bn:
	al = Fn12722(m, B)
	a = m.M
	if al == 0 {
		goto bm
	}
	if B == 0 {
		aL = al
		goto M
	}
	base.MemoryCopy(m, al, b9, B)
	aL = al
	goto M
ae:
	if aN == 0 {
		goto bo
	}
	cc = *(*int32)(unsafe.Add(a, uint32(J)))
	if cc == 0 {
		goto bp
	}
	m.T0[cc].(func(*base.Module, int32))(m, aN)
	a = m.M
bp:
	ej = *(*int32)(unsafe.Add(a, uint32(J)+4))
	if ej != 0 {
		goto bq
	}
	x = w
	y = p
	z = 7
	goto b
bo:
	ek = 0
	el = *(*int32)(unsafe.Add(a, _consts[87]))
	if ek < el {
		goto br
	}
	Fn8601(m, J)
	a = m.M
	x = w
	y = p
	z = 7
	goto b
bq:
	Fn12726(m, aN)
	a = m.M
	x = w
	y = p
	z = 7
	goto b
br:
	cd = *(*int32)(unsafe.Add(a, uint32(J)))
	if !(cd <= 1073741823) {
		x = w
		y = p
		z = 7
		goto b
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = ce
	if ce != 0 {
		x = w
		y = p
		z = 7
		goto b
	}
	Fn2144(m, J)
	a = m.M
	x = w
	y = p
	z = 7
	goto b
am:
	Fn10478(m, K+4)
	a = m.M
	goto w
ao:
	N = b + 48
	ao = Fn12722(m, 8)
	a = m.M
	if ao != 0 {
		goto bs
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
an:
	aP = *(*int32)(unsafe.Add(a, uint32(C)+4))
	if aP == 20158236 {
		O = C
		goto d
	}
	cp = 20158236
	aQ = *(*int32)(unsafe.Add(a, uint32(aP+172)))
	if aQ != 0 {
		goto bt
	}
	aR = aP
bu:
	if aR != cp {
		goto bv
	}
	aU = 1
N:
	if aU != 0 {
		O = C
		goto d
	}
	cv = *(*int32)(unsafe.Add(a, _consts[146]))
	if 1073741823 < cv {
		goto bw
	}
	*(*int32)(unsafe.Add(a, _consts[146])) = cv + 1
bw:
	cw = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < cw {
		goto O
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = cx
	if cx != 0 {
		goto O
	}
	Fn2144(m, C)
	a = m.M
O:
	cy = *(*int32)(unsafe.Add(a, _consts[146]))
	if 1073741823 < cy {
		goto i
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, _consts[146])) = cz
	if cz != 0 {
		goto i
	}
	Fn2144(m, 20158236)
	a = m.M
	goto i
aq:
	Fn11406(m, L+4)
	a = m.M
	goto x
o:
	aU = aT
	goto N
bt:
	cr = 0
	cs = *(*int32)(unsafe.Add(a, uint32(aQ+8)))
	if cs < 1 {
		aT = cr
		goto o
	}
	aS = aQ + 16
	ct = cs
bx:
	eJ = *(*int32)(unsafe.Add(a, uint32(aS)))
	if eJ == cp {
		goto by
	}
	cu = ct + -1
	if cu == 0 {
		aT = cr
		goto o
	}
	aS = aS + 4
	ct = cu
	goto bx
bz:
	aT = 0
	goto o
bv:
	cq = *(*int32)(unsafe.Add(a, uint32(aR+128)))
	if cq != 0 {
		aR = cq
		goto bu
	}
	goto bz
by:
	aU = 1
	goto N
bs:
	*(*int32)(unsafe.Add(a, uint32(ao)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(ao))) = 19765396
	cA = 0
	*(*uint8)(unsafe.Add(a, uint32(N)+28)) = uint8(cA)
	*(*int32)(unsafe.Add(a, uint32(N)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(N)+20)) = ao
	*(*int32)(unsafe.Add(a, uint32(N)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(N)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(N))) = uint8(cA)
	goto ar
u:
	*(*uint8)(unsafe.Add(a, uint32(l3)+38)) = uint8(cH)
	goto v
ai:
	cG = 0
	if cF == cG {
		goto v
	}
	cH = cG
	goto u
}
func Fn10343(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var b8, b, c, O, G, b9, P, ca, H, Q, cb, I, cc, v, az, af int32
	var ag, aA, aB, aC, ah, aD, cd, aE, ai, aj, J, aF, ce, aG, aH, aI int32
	var cf, cg, aJ, K, i, g, aK, ak, e, R, S, T, aL, ch, ci, al int32
	var cj, am, aM, aN, ck, U, an, aO, cl, ao, cm, ap, cn, aq, L, V int32
	var co, aP, N, cp, j, aQ, aR, cq, cr, cs, ct, aS, cu, cv, r, aT int32
	var aU, cw, cx, cy, cz, aV, cA, cB, cC, aW, cD, cE, s, aX, aY, cF int32
	var cG, cH, cI, aZ, cJ, cK, cL, o, cM, cN, a0, W, cO, cP, cQ, cR int32
	var w, a1, a2, cS, cT, cU, cV, X, a3, cW, a4, f, cX, x, Y, a5 int32
	var Z, cY, cZ, a6, y, a7, aa, a8, a9, ba, k, bb, bc, c0, c1, c2 int32
	var c3, bd, c4, p, c5, be, c6, c7, h, bf, bg, c8, bh, c9, bi, da int32
	var bj, db, bk, dc, dd, bl, ab, de, bm, ar, as, bn, bo, bp, at, bq int32
	var df, br, au, av, z, dg, dh, A, bs, ac, di, dj, dk, ad, bt, dl int32
	var dm, B, dn, do, t, bu, bv, dp, dq, dr, ds, bw, dt, du, q, C int32
	var dv, u, bx, by, dw, dx, bz, bA, aw, ax, ay, ae, D, E, F, dy int32
	var l, bB, bC, dz int32
	var dA, dB, dC, n, d, dD, bD, bE, bF, bG, bH, dE, dF, dG, dH, dI int64
	var dJ, dK, dL, dM, dN, dO, dP, dQ, bI, bJ, bK, bL, bM, dR, dS, dT int64
	var dU, dV, dW, dX, dY, dZ, d0, d1, d2, d3, d4, bN, bO, bP, bQ, d5 int64
	var d6, d7, d8, bR, bS, bT, bU, d9, ea, eb, ec, bV, bW, bX, bY, ed int64
	var ee, ef, eg, eh, ei, ej, ek, bZ, b0, b1, b2, el, em, en, eo, ep int64
	var b3, b4, b5, b6, b7 int64
	_, _, _, _, _ = cq, cr, cA, c0, dz
	b8 = m.G0
	b = b8 - 160
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if O == 20225472 {
		goto B
	}
	G = *(*int32)(unsafe.Add(a, _consts[68]))
	if 1073741823 < G {
		P = O
		goto f
	}
	*(*int32)(unsafe.Add(a, _consts[68])) = G + 1
	if G == 1073741823 {
		P = O
		goto f
	}
	*(*int32)(unsafe.Add(a, _consts[68])) = G
	if G != 0 {
		P = O
		goto f
	}
	Fn2144(m, 20225472)
	a = m.M
	b9 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	P = b9
f:
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(P)+87)))
	if ca&16 != 0 {
		goto C
	}
	H = *(*int32)(unsafe.Add(a, _consts[68]))
	if 1073741824 <= H {
		goto g
	}
	*(*int32)(unsafe.Add(a, _consts[68])) = H + 1
	if H == 1073741823 {
		goto g
	}
	*(*int32)(unsafe.Add(a, _consts[68])) = H
	if H != 0 {
		goto g
	}
	Fn2144(m, 20225472)
	a = m.M
g:
	if l2 != 0 {
		goto q
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+87)))
	if cb&8 != 0 {
		goto D
	}
	I = *(*int32)(unsafe.Add(a, _consts[166]))
	if 1073741824 <= I {
		v = Q
		goto h
	}
	*(*int32)(unsafe.Add(a, _consts[166])) = I + 1
	if I == 1073741823 {
		v = Q
		goto h
	}
	*(*int32)(unsafe.Add(a, _consts[166])) = I
	if I != 0 {
		v = Q
		goto h
	}
	Fn2144(m, 20154224)
	a = m.M
	cc = *(*int32)(unsafe.Add(a, uint32(c)+4))
	v = cc
h:
	if v == 20152128 {
		goto r
	}
	az = 20152128
	af = *(*int32)(unsafe.Add(a, uint32(v+172)))
	if af != 0 {
		goto E
	}
	ag = v
F:
	if ag != az {
		goto G
	}
	aj = 1
s:
	if aj != 0 {
		goto r
	}
	J = *(*int32)(unsafe.Add(a, _consts[167]))
	if 1073741824 <= J {
		goto i
	}
	*(*int32)(unsafe.Add(a, _consts[167])) = J + 1
	if J == 1073741823 {
		goto i
	}
	*(*int32)(unsafe.Add(a, _consts[167])) = J
	if J != 0 {
		goto i
	}
	Fn2144(m, 20152128)
	a = m.M
i:
	if l3 != 0 {
		goto H
	}
j:
	Fn10199(m, b+88, l1)
	a = m.M
	dt = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if dt == 0 {
		goto I
	}
	bV = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bY
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+92)) = bY
	ed = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = ed
	*(*int64)(unsafe.Add(a, uint32(b)+100)) = bX
	ee = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = ee
	*(*int64)(unsafe.Add(a, uint32(b)+108)) = bW
	ef = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = ef
	*(*int64)(unsafe.Add(a, uint32(b)+116)) = bV
	eg = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = eg
	du = *(*int32)(unsafe.Add(a, uint32(b)+120))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = du
b:
	m.G0 = b + 160
	return
q:
	l = Fn12723(m, 72)
	a = m.M
	if l == 0 {
		goto J
	}
	bB = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bB {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bB + 1
K:
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = c
	bC = -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bC
	ep = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = ep
	dz = 0
	b3 = *(*int64)(unsafe.Add(a, _consts[168]))
	*(*int64)(unsafe.Add(a, uint32(l)+16)) = b3
	b4 = *(*int64)(unsafe.Add(a, _consts[169]))
	*(*int64)(unsafe.Add(a, uint32(l)+24)) = b4
	b5 = *(*int64)(unsafe.Add(a, _consts[170]))
	*(*int64)(unsafe.Add(a, uint32(l)+32)) = b5
	b6 = *(*int64)(unsafe.Add(a, _consts[171]))
	*(*int64)(unsafe.Add(a, uint32(l)+40)) = b6
	b7 = *(*int64)(unsafe.Add(a, _consts[172]))
	*(*int64)(unsafe.Add(a, uint32(l)+48)) = b7
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = b7
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = b6
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = b5
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = b4
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = b3
	*(*int32)(unsafe.Add(a, uint32(l)+56)) = bC
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	goto b
c:
	dy = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+16)) = uint8(dy)
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = E
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = F
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto b
t:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = bw
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	goto b
L:
	Fn8711(m, b+88)
	a = m.M
	goto j
M:
	bR = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bU
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+92)) = bU
	d9 = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = d9
	*(*int64)(unsafe.Add(a, uint32(b)+100)) = bT
	ea = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = ea
	*(*int64)(unsafe.Add(a, uint32(b)+108)) = bS
	eb = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = eb
	*(*int64)(unsafe.Add(a, uint32(b)+116)) = bR
	ec = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = ec
	ds = *(*int32)(unsafe.Add(a, uint32(b)+120))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = ds
	goto b
N:
	D = o
	E = 1
	F = -2
	goto c
O:
	Fn11121(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
P:
	Fn8570(m, W)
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
H:
	c3 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if c3 == 20150792 {
		goto j
	}
	bd = 7
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bd
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = 19760459
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bd
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 19760452
	c4 = *(*int32)(unsafe.Add(a, _consts[173]))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b + 148
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b + 140
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 159
	if c4 != 2 {
		goto R
	}
	bl = 20539212
S:
	ab = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if ab == 20182860 {
		goto k
	}
	de = *(*int32)(unsafe.Add(a, uint32(ab)+84))
	if de&16777216 != 0 {
		goto k
	}
	bm = 20182860
	ar = *(*int32)(unsafe.Add(a, uint32(ab+172)))
	if ar != 0 {
		goto T
	}
	as = ab
U:
	if as != bm {
		goto V
	}
	av = 1
u:
	if av != 0 {
		goto k
	}
	z = b + 88
	dg = *(*int32)(unsafe.Add(a, uint32(bl)))
	dh = m.G0
	A = dh - 48
	m.G0 = A
	bs = Fn585(m, c, dg)
	a = m.M
	if -1 < bs {
		goto W
	}
	ac = Fn4125(m)
	a = m.M
	if ac == 0 {
		goto X
	}
	di = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	dj = *(*int32)(unsafe.Add(a, _consts[89]))
	if dj == 2 {
		goto Y
	}
	Fn8564(m, A+47)
	a = m.M
Y:
	dk = *(*int32)(unsafe.Add(a, _consts[90]))
	if di == dk {
		goto Z
	}
	Fn8565(m, A+8, ac)
	a = m.M
aa:
	ad = A + 8
	dX = *(*int64)(unsafe.Add(a, uint32(ad)+24))
	*(*int64)(unsafe.Add(a, uint32(z)+32)) = dX
	dY = *(*int64)(unsafe.Add(a, uint32(ad)+16))
	*(*int64)(unsafe.Add(a, uint32(z)+24)) = dY
	dZ = *(*int64)(unsafe.Add(a, uint32(ad)+8))
	*(*int64)(unsafe.Add(a, uint32(z)+16)) = dZ
	d0 = *(*int64)(unsafe.Add(a, uint32(ad)))
	*(*int64)(unsafe.Add(a, uint32(z)+8)) = d0
	bt = 1
ab:
	*(*uint8)(unsafe.Add(a, uint32(z))) = uint8(bt)
	m.G0 = A + 48
	dl = int32(*(*uint8)(unsafe.Add(a, uint32(b)+88)))
	if dl != 0 {
		goto L
	}
	dm = int32(*(*uint8)(unsafe.Add(a, uint32(b)+89)))
	if dm != 1 {
		goto j
	}
k:
	B = b + 88
	dn = *(*int32)(unsafe.Add(a, uint32(l1)))
	do = m.G0
	t = do - 48
	m.G0 = t
	bu = Fn2152(m, dn)
	a = m.M
	if bu != 0 {
		goto ac
	}
	Fn8616(m, t+16)
	a = m.M
	d1 = *(*int64)(unsafe.Add(a, uint32(t)+40))
	*(*int64)(unsafe.Add(a, uint32(B)+32)) = d1
	d2 = *(*int64)(unsafe.Add(a, uint32(t)+32))
	*(*int64)(unsafe.Add(a, uint32(B)+24)) = d2
	d3 = *(*int64)(unsafe.Add(a, uint32(t)+24))
	*(*int64)(unsafe.Add(a, uint32(B)+16)) = d3
	d4 = *(*int64)(unsafe.Add(a, uint32(t)+16))
	*(*int64)(unsafe.Add(a, uint32(B)+8)) = d4
	bv = 1
ad:
	*(*int32)(unsafe.Add(a, uint32(B))) = bv
	m.G0 = t + 48
	dp = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if dp == 0 {
		goto ae
	}
	bN = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bQ
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+92)) = bQ
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = d5
	*(*int64)(unsafe.Add(a, uint32(b)+100)) = bP
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = d6
	*(*int64)(unsafe.Add(a, uint32(b)+108)) = bO
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = d7
	*(*int64)(unsafe.Add(a, uint32(b)+116)) = bN
	d8 = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = d8
	dq = *(*int32)(unsafe.Add(a, uint32(b)+120))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = dq
	goto b
af:
	c1 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	c2 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	D = c2
	E = c1
	F = -1
	goto c
r:
	cr = 0
	dE = *(*int64)(unsafe.Add(a, _consts[174]))
	*(*int64)(unsafe.Add(a, uint32(b)+92)) = dE
	cs = *(*int32)(unsafe.Add(a, _consts[175]))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = b + 159
	if cs == 2 {
		aV = 20507636
		goto ag
	}
	ct = 20507632
	aS = b + 88
	cu = 0
	cv = m.G0
	r = cv - 32
	m.G0 = r
	aT = *(*int32)(unsafe.Add(a, _consts[87]))
	*(*int32)(unsafe.Add(a, _consts[87])) = cu
	aU = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+24)) = aU
	*(*int32)(unsafe.Add(a, uint32(r)+20)) = aT
	cw = *(*int32)(unsafe.Add(a, uint32(aS)+8))
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = cw
	dF = *(*int64)(unsafe.Add(a, uint32(aS)))
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = dF
	cx = *(*int32)(unsafe.Add(a, _consts[175]))
	if cx != 2 {
		goto ah
	}
	Fn4273(m, aU)
	a = m.M
	cy = 0
	*(*int32)(unsafe.Add(a, _consts[87])) = aT
	cz = int32(*(*uint8)(unsafe.Add(a, _consts[88])))
	if cz == cy {
		goto v
	}
	Fn8563(m)
	a = m.M
v:
	m.G0 = r + 32
	aV = 20507636
ag:
	cA = 0
	dG = *(*int64)(unsafe.Add(a, _consts[176]))
	*(*int64)(unsafe.Add(a, uint32(b)+92)) = dG
	cB = *(*int32)(unsafe.Add(a, _consts[177]))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = b + 159
	if cB == 2 {
		aZ = 20507652
		goto ai
	}
	cC = 20507648
	aW = b + 88
	cD = 0
	cE = m.G0
	s = cE - 32
	m.G0 = s
	aX = *(*int32)(unsafe.Add(a, _consts[87]))
	*(*int32)(unsafe.Add(a, _consts[87])) = cD
	aY = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+24)) = aY
	*(*int32)(unsafe.Add(a, uint32(s)+20)) = aX
	cF = *(*int32)(unsafe.Add(a, uint32(aW)+8))
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = cF
	dH = *(*int64)(unsafe.Add(a, uint32(aW)))
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = dH
	cG = *(*int32)(unsafe.Add(a, _consts[177]))
	if cG != 2 {
		goto aj
	}
	Fn4273(m, aY)
	a = m.M
	cH = 0
	*(*int32)(unsafe.Add(a, _consts[87])) = aX
	cI = int32(*(*uint8)(unsafe.Add(a, _consts[88])))
	if cI == cH {
		goto w
	}
	Fn8563(m)
	a = m.M
w:
	m.G0 = s + 32
	aZ = 20507652
ai:
	cJ = *(*int32)(unsafe.Add(a, uint32(aV)))
	cK = *(*int32)(unsafe.Add(a, uint32(l1)))
	cL = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cL
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cK
	o = Fn873(m, cJ, b+88, -2147483646, 0)
	a = m.M
	if o != 0 {
		goto ak
	}
	cM = 0
	cN = *(*int32)(unsafe.Add(a, _consts[70]))
	a0 = cN + 88
	W = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = cM
	if W == 0 {
		goto al
	}
	cO = *(*int32)(unsafe.Add(a, uint32(W)+4))
	cP = *(*int32)(unsafe.Add(a, _consts[89]))
	if cP == 2 {
		goto am
	}
	cQ = 0
	cR = m.G0
	w = cR - 16
	m.G0 = w
	a1 = *(*int32)(unsafe.Add(a, _consts[87]))
	*(*int32)(unsafe.Add(a, _consts[87])) = cQ
	a2 = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = a2
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = a1
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = b + 159
	cS = *(*int32)(unsafe.Add(a, _consts[89]))
	if cS != 2 {
		goto an
	}
	Fn4273(m, a2)
	a = m.M
	cT = 0
	*(*int32)(unsafe.Add(a, _consts[87])) = a1
	cU = int32(*(*uint8)(unsafe.Add(a, _consts[88])))
	if cU == cT {
		goto x
	}
	Fn8563(m)
	a = m.M
x:
	m.G0 = w + 16
am:
	cV = *(*int32)(unsafe.Add(a, _consts[90]))
	if cO == cV {
		goto P
	}
	X = b + 56
	a3 = 0
	cW = m.G0
	a4 = 48
	f = cW - a4
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = W
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+8)) = uint8(a3)
	*(*uint8)(unsafe.Add(a, uint32(f)+36)) = uint8(a3)
	cX = 1
	*(*uint8)(unsafe.Add(a, uint32(f)+47)) = uint8(cX)
	Fn11411(m, f+36, f+47)
	a = m.M
	dI = *(*int64)(unsafe.Add(a, uint32(f)+32))
	*(*int64)(unsafe.Add(a, uint32(X)+24)) = dI
	dJ = *(*int64)(unsafe.Add(a, uint32(f)+24))
	*(*int64)(unsafe.Add(a, uint32(X)+16)) = dJ
	dK = *(*int64)(unsafe.Add(a, uint32(f)+16))
	*(*int64)(unsafe.Add(a, uint32(X)+8)) = dK
	dL = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(X))) = dL
	m.G0 = f + a4
ao:
	Z = b + 56
	dM = *(*int64)(unsafe.Add(a, uint32(Z)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = dM
	dN = *(*int64)(unsafe.Add(a, uint32(Z)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = dN
	dO = *(*int64)(unsafe.Add(a, uint32(Z)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = dO
	dP = *(*int64)(unsafe.Add(a, uint32(Z)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = dP
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	k = Fn12723(m, 72)
	a = m.M
	if k == 0 {
		goto O
	}
	bb = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bb {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bb + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = c
	bc = -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bc
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = dQ
	c0 = 0
	bI = *(*int64)(unsafe.Add(a, _consts[178]))
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = bI
	bJ = *(*int64)(unsafe.Add(a, _consts[179]))
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = bJ
	bK = *(*int64)(unsafe.Add(a, _consts[180]))
	*(*int64)(unsafe.Add(a, uint32(k)+32)) = bK
	bL = *(*int64)(unsafe.Add(a, _consts[181]))
	*(*int64)(unsafe.Add(a, uint32(k)+40)) = bL
	bM = *(*int64)(unsafe.Add(a, _consts[182]))
	*(*int64)(unsafe.Add(a, uint32(k)+48)) = bM
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bM
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bL
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bK
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bJ
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bI
	*(*int32)(unsafe.Add(a, uint32(k)+56)) = bc
	Fn8816(m, b+8)
	a = m.M
	bw = k
	goto t
D:
	K = b + 8
	i = c + 16
	g = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if g == 0 {
		goto y
	}
	aK = g + -7
	if uint32(g) < uint32(aK) {
		goto ar
	}
	ak = aK
as:
	e = 0
at:
	R = int32(*(*uint8)(unsafe.Add(a, uint32(i+e))))
	S = base.I32_extend8_s(R)
	if S < 0 {
		goto au
	}
	if ((c+19)&-4-i-e)&3 != 0 {
		goto av
	}
	if uint32(ak) <= uint32(e) {
		L = e
		goto z
	}
	T = e
aw:
	aL = i + T
	ch = *(*int32)(unsafe.Add(a, uint32(aL+4)))
	ci = *(*int32)(unsafe.Add(a, uint32(aL)))
	if (ch|ci)&-2139062144 != 0 {
		L = T
		goto z
	}
	al = T + 8
	if uint32(al) < uint32(ak) {
		T = al
		goto aw
	}
	L = al
z:
	if uint32(g) <= uint32(L) {
		N = L
		goto d
	}
	V = L
ax:
	co = int32(*(*int8)(unsafe.Add(a, uint32(i+V))))
	if co < 0 {
		N = V
		goto d
	}
	aP = V + 1
	if g != aP {
		V = aP
		goto ax
	}
y:
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(K))) = 0
ay:
	cp = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if cp != 1 {
		goto af
	}
	j = Fn12723(m, 72)
	a = m.M
	if j == 0 {
		goto Q
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aQ {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aQ + 1
az:
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = c
	aR = -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aR
	dD = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = dD
	cq = 0
	bD = *(*int64)(unsafe.Add(a, _consts[178]))
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = bD
	bE = *(*int64)(unsafe.Add(a, _consts[179]))
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = bE
	bF = *(*int64)(unsafe.Add(a, _consts[180]))
	*(*int64)(unsafe.Add(a, uint32(j)+32)) = bF
	bG = *(*int64)(unsafe.Add(a, _consts[181]))
	*(*int64)(unsafe.Add(a, uint32(j)+40)) = bG
	bH = *(*int64)(unsafe.Add(a, _consts[182]))
	*(*int64)(unsafe.Add(a, uint32(j)+48)) = bH
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bH
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bG
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bF
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bE
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bD
	*(*int32)(unsafe.Add(a, uint32(j)+56)) = aR
	bw = j
	goto t
C:
	Fn9641(m, b+88, c)
	a = m.M
	aG = *(*int32)(unsafe.Add(a, uint32(b)+96))
	aH = *(*int32)(unsafe.Add(a, uint32(b)+92))
	aI = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if aI == -1 {
		goto aA
	}
	cf = *(*int32)(unsafe.Add(a, uint32(b)+124))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = cf
	dA = *(*int64)(unsafe.Add(a, uint32(b)+116))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = dA
	dB = *(*int64)(unsafe.Add(a, uint32(b)+108))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = dB
	dC = *(*int64)(unsafe.Add(a, uint32(b)+100))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = dC
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aG
	aJ = aH
aB:
	*(*int32)(unsafe.Add(a, uint32(l0))) = aI
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aJ
	goto b
B:
	aF = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aF {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aF + 1
aC:
	ce = 2
	*(*uint8)(unsafe.Add(a, uint32(l0)+16)) = uint8(ce)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(l0))) = -4294967297
	goto b
l:
	aj = ai
	goto s
E:
	aB = 0
	aC = *(*int32)(unsafe.Add(a, uint32(af+8)))
	if aC < 1 {
		ai = aB
		goto l
	}
	ah = af + 16
	aD = aC
aD:
	cd = *(*int32)(unsafe.Add(a, uint32(ah)))
	if cd == az {
		goto aE
	}
	aE = aD + -1
	if aE == 0 {
		ai = aB
		goto l
	}
	ah = ah + 4
	aD = aE
	goto aD
aF:
	ai = 0
	goto l
G:
	aA = *(*int32)(unsafe.Add(a, uint32(ag+128)))
	if aA != 0 {
		ag = aA
		goto F
	}
	goto aF
aE:
	aj = 1
	goto s
aA:
	cg = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+16)) = uint8(cg)
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = aG
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aH
	aJ = -1
	goto aB
ar:
	ak = 0
	goto as
d:
	if uint32(N) < uint32(g) {
		e = N
		goto at
	}
	goto y
av:
	N = e + 1
	goto d
au:
	n = 1103806595072
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(R)+uint32(_consts[183]))))
	switch cj + -2 {
	case 0:
		goto aG
	case 1:
		goto aH
	case 2:
		goto aI
	default:
		d = n
	}
a:
	*(*int64)(unsafe.Add(a, uint32(K)+4)) = d | base.I64_extend_i32_u(e)
	*(*int32)(unsafe.Add(a, uint32(K))) = 1
	goto ay
m:
	N = aq + 1
	goto d
e:
	ap = e + 2
	if uint32(g) <= uint32(ap) {
		d = 0
		goto a
	}
	cn = int32(*(*int8)(unsafe.Add(a, uint32(i+ap))))
	if cn <= -65 {
		aq = ap
		goto m
	}
	d = 2203318222848
	goto a
aJ:
	an = int32(*(*int8)(unsafe.Add(a, uint32(i+aN))))
	switch R + -240 {
	case 0:
		goto aK
	default:
	case 4:
		goto aL
	}
	if 2 < uint32((S+15)&255) {
		d = n
		goto a
	}
	if an < -64 {
		goto n
	}
	d = n
	goto a
aM:
	U = int32(*(*int8)(unsafe.Add(a, uint32(i+aM))))
	switch R + -224 {
	case 0:
		goto aN
	default:
	case 13:
		goto aO
	}
	if uint32((S+31)&255) < 12 {
		goto aP
	}
	if S&-2 != -18 {
		d = n
		goto a
	}
	if U < -64 {
		goto e
	}
	d = n
	goto a
aQ:
	ck = int32(*(*int8)(unsafe.Add(a, uint32(i+am))))
	if -65 < ck {
		d = n
		goto a
	}
	aq = am
	goto m
aI:
	aN = e + 1
	if uint32(aN) < uint32(g) {
		goto aJ
	}
	d = 0
	goto a
aH:
	aM = e + 1
	if uint32(aM) < uint32(g) {
		goto aM
	}
	d = 0
	goto a
aG:
	am = e + 1
	if uint32(am) < uint32(g) {
		goto aQ
	}
	d = 0
	goto a
aO:
	if -97 < U {
		d = n
		goto a
	}
	goto e
aN:
	if U&-32 == -96 {
		goto e
	}
	d = n
	goto a
aP:
	if U < -64 {
		goto e
	}
	d = n
	goto a
n:
	aO = e + 2
	if uint32(aO) < uint32(g) {
		goto aR
	}
	d = 0
	goto a
aL:
	if -113 < an {
		d = n
		goto a
	}
	goto n
aK:
	if uint32((an+112)&255) < 48 {
		goto n
	}
	d = n
	goto a
aR:
	cl = int32(*(*int8)(unsafe.Add(a, uint32(i+aO))))
	if !(cl <= -65) {
		d = 2203318222848
		goto a
	}
	ao = e + 3
	if uint32(g) <= uint32(ao) {
		d = 0
		goto a
	}
	cm = int32(*(*int8)(unsafe.Add(a, uint32(i+ao))))
	if cm < -64 {
		aq = ao
		goto m
	}
	d = 3302829850624
	goto a
ah:
	Fn8670(m, ct, r+8)
	a = m.M
	goto v
aj:
	Fn8670(m, cC, s+8)
	a = m.M
	goto w
ak:
	cY = *(*int32)(unsafe.Add(a, uint32(o)+4))
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(cY)+87)))
	if cZ&16 != 0 {
		goto N
	}
	a6 = *(*int32)(unsafe.Add(a, _consts[68]))
	if 1073741823 < a6 {
		goto aS
	}
	*(*int32)(unsafe.Add(a, _consts[68])) = a6 + 1
aS:
	y = b + 16
	a7 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < a7 {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = a7 + 1
aT:
	aa = Fn12722(m, 8)
	a = m.M
	if aa == 0 {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(aa)+4)) = 20225472
	*(*int32)(unsafe.Add(a, uint32(aa))) = o
	a8 = 0
	*(*uint8)(unsafe.Add(a, uint32(y)+28)) = uint8(a8)
	*(*int32)(unsafe.Add(a, uint32(y)+24)) = 19765972
	*(*int32)(unsafe.Add(a, uint32(y)+20)) = aa
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(y)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(y))) = uint8(a8)
	a9 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < a9 {
		goto A
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ba
	if ba != 0 {
		goto A
	}
	Fn2144(m, o)
	a = m.M
A:
	goto ap
al:
	x = b + 56
	Y = Fn12722(m, 8)
	a = m.M
	if Y != 0 {
		goto aV
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
an:
	Fn11406(m, w+4)
	a = m.M
	goto x
aV:
	*(*int32)(unsafe.Add(a, uint32(Y)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(Y))) = 19765396
	a5 = 0
	*(*uint8)(unsafe.Add(a, uint32(x)+28)) = uint8(a5)
	*(*int32)(unsafe.Add(a, uint32(x)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(x)+20)) = Y
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(x)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(x))) = uint8(a5)
	goto ao
aU:
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
R:
	p = b + 88
	c5 = 20539208
	be = b + 8
	c6 = 0
	c7 = m.G0
	h = c7 - 64
	m.G0 = h
	bf = *(*int32)(unsafe.Add(a, _consts[87]))
	*(*int32)(unsafe.Add(a, _consts[87])) = c6
	bg = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = bg
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = bf
	dR = *(*int64)(unsafe.Add(a, uint32(be)))
	*(*int64)(unsafe.Add(a, uint32(h))) = dR
	c8 = *(*int32)(unsafe.Add(a, uint32(be)+8))
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = c8
	bh = 20539212
	c9 = *(*int32)(unsafe.Add(a, _consts[173]))
	if c9 != 2 {
		goto aW
	}
	bi = 0
	*(*int32)(unsafe.Add(a, uint32(p))) = bi
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = bh
	Fn4273(m, bg)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[87])) = bf
	da = int32(*(*uint8)(unsafe.Add(a, _consts[88])))
	if da == bi {
		goto o
	}
	Fn8563(m)
	a = m.M
o:
	m.G0 = h + 64
	dc = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if dc != 0 {
		goto M
	}
	dd = *(*int32)(unsafe.Add(a, uint32(b)+92))
	bl = dd
	goto S
aW:
	Fn9145(m, h+24, c5, h)
	a = m.M
	dS = *(*int64)(unsafe.Add(a, uint32(h)+24))
	if dS == 1 {
		dT = *(*int64)(unsafe.Add(a, uint32(h)+56))
		*(*int64)(unsafe.Add(a, uint32(p)+32)) = dT
		dU = *(*int64)(unsafe.Add(a, uint32(h)+48))
		*(*int64)(unsafe.Add(a, uint32(p)+24)) = dU
		dV = *(*int64)(unsafe.Add(a, uint32(h)+40))
		*(*int64)(unsafe.Add(a, uint32(p)+16)) = dV
		dW = *(*int64)(unsafe.Add(a, uint32(h)+32))
		*(*int64)(unsafe.Add(a, uint32(p)+8)) = dW
		*(*int32)(unsafe.Add(a, uint32(p))) = 1
		goto o
	}
	bj = 0
	*(*int32)(unsafe.Add(a, uint32(p))) = bj
	db = *(*int32)(unsafe.Add(a, _consts[184]))
	if db != 0 {
		goto aX
	}
	bk = bj
aY:
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = bk
	goto o
aX:
	bk = bh
	goto aY
p:
	av = au
	goto u
T:
	bo = 0
	bp = *(*int32)(unsafe.Add(a, uint32(ar+8)))
	if bp < 1 {
		au = bo
		goto p
	}
	at = ar + 16
	bq = bp
aZ:
	df = *(*int32)(unsafe.Add(a, uint32(at)))
	if df == bm {
		goto a0
	}
	br = bq + -1
	if br == 0 {
		au = bo
		goto p
	}
	at = at + 4
	bq = br
	goto aZ
a1:
	au = 0
	goto p
V:
	bn = *(*int32)(unsafe.Add(a, uint32(as+128)))
	if bn != 0 {
		as = bn
		goto U
	}
	goto a1
a0:
	av = 1
	goto u
Z:
	Fn8570(m, ac)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
W:
	*(*uint8)(unsafe.Add(a, uint32(z)+1)) = uint8(base.B2i32(bs == 1))
	bt = 0
	goto ab
X:
	Fn8566(m, A+8)
	a = m.M
	goto aa
ac:
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = bu
	bv = 0
	goto ad
ae:
	dr = *(*int32)(unsafe.Add(a, uint32(b)+92))
	D = dr
	E = c
	F = -2
	goto c
I:
	q = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if q == 0 {
		goto q
	}
	C = b + 88
	dv = m.G0
	u = dv - 48
	m.G0 = u
	bx = Fn2152(m, q)
	a = m.M
	if bx != 0 {
		goto a2
	}
	Fn8616(m, u+16)
	a = m.M
	eh = *(*int64)(unsafe.Add(a, uint32(u)+40))
	*(*int64)(unsafe.Add(a, uint32(C)+32)) = eh
	ei = *(*int64)(unsafe.Add(a, uint32(u)+32))
	*(*int64)(unsafe.Add(a, uint32(C)+24)) = ei
	ej = *(*int64)(unsafe.Add(a, uint32(u)+24))
	*(*int64)(unsafe.Add(a, uint32(C)+16)) = ej
	ek = *(*int64)(unsafe.Add(a, uint32(u)+16))
	*(*int64)(unsafe.Add(a, uint32(C)+8)) = ek
	by = 1
a3:
	*(*int32)(unsafe.Add(a, uint32(C))) = by
	m.G0 = u + 48
	dw = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if dw != 1 {
		goto a4
	}
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = b2
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+92)) = b2
	el = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = el
	*(*int64)(unsafe.Add(a, uint32(b)+100)) = b1
	em = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = em
	*(*int64)(unsafe.Add(a, uint32(b)+108)) = b0
	en = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = en
	*(*int64)(unsafe.Add(a, uint32(b)+116)) = bZ
	eo = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = eo
	dx = *(*int32)(unsafe.Add(a, uint32(b)+120))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = dx
	bz = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bz {
		goto b
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bA
	if bA != 0 {
		goto b
	}
	Fn2144(m, q)
	a = m.M
	goto b
a2:
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = bx
	by = 0
	goto a3
a4:
	aw = *(*int32)(unsafe.Add(a, uint32(b)+92))
	ax = -2
	ay = *(*int32)(unsafe.Add(a, uint32(q)))
	if !(ay <= 1073741823) {
		D = aw
		E = ay
		F = ax
		goto c
	}
	ae = ay + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ae
	if ae != 0 {
		D = aw
		E = ae
		F = ax
		goto c
	}
	Fn2144(m, q)
	a = m.M
	D = aw
	E = ae
	F = ax
	goto c
J:
	Fn11121(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn10474(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var cg, b, at, au, ch, av, ci, aw, ax, cj, ay, ck, az, aA, cl, aB int32
	var cm, aC, aD, cn, aE, co, aF, aG, cp, aH, cq, aI, aJ, cr, aK, cs int32
	var aL, aM, ct, aN, cu, aO, aP, cv, aQ, cw, aR, aS, cx, aT, cy, aU int32
	var aV, cz, aW, cA, aX, aY, cB, aZ, cC, a0, a1, cD, a2, cE, a3, a4 int32
	var cF, a5, cG, a6, a7, cH, a8, cI, a9, ba, cJ, bb, cK, bc, bd, S int32
	var cL, be, cM, bf, bg, cN, cO, cP, cQ, cR, cS, cT, cU, cV, cW, cX int32
	var T, cY, cZ, c0, c1, c2, c3, c4, c5, c6, c7, c8, c9, da, db, dc int32
	var dd, h, de, df, dg, dh, U, V, k, bh, bi, bj, di, bk, dj, bl int32
	var dk, bm, dl, bn, bo, bp, bq, br, dm, dn, do, dp, bs, H, dq, dr int32
	var ds, dt, du, dv, dw, dx, dy, bt, bu, bv, bw, bx, by, bz, bA, bB int32
	var bC, bD, bE, bF, W, dz, n, dA, o, dB, p, dC, q, bG, bH, bI int32
	var bJ, bK, c, X, w, Y, Z, aa, ab, d, bL, r, x, bM, ac, f int32
	var I, J, K, bN, dD, dE, ad, dF, ae, bO, bP, dG, L, af, bQ, dH int32
	var ag, dI, ah, dJ, ai, y, N, dK, bR, z, bS, dL, dM, bT, dN, dO int32
	var dP, dQ, dR, dS, dT, dU, dV, dW, l, O, g, aj, s, A, dX, dY int32
	var bU, j, ak, B, al, t, am, C, an, D, dZ, bV, ao, d0, bW, d1 int32
	var u, v, bX, P, bY, bZ, Q, E, b0, b1, b2, b3, b4, R, F, b5 int32
	var ap, aq, ar, as, b6, b7, b8, b9, G int32
	var ca, cb, cc, cd, ce, i, e, cf int64
	cg = m.G0
	b = cg - 32
	m.G0 = b
	switch l2 + -32 {
	case 0:
		goto D
	default:
	case 4:
		h = l1
		goto j
	case 6:
		goto E
	case 13:
		goto F
	}
d:
	c = l1
	X = l2
	w = 0
	Y = int32(uint32(l2) >> 8)
	Z = int32(uint32(l2) >> 16)
	aa = int32(uint32(l2) >> 24)
q:
	ab = 255
	d = aa<<24 | Z&ab<<16 | Y&ab<<8 | X&ab
	bL = -46
	if uint32(bL) < uint32(d+bL) {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 5
	G = 1
f:
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(G)
	m.G0 = b + 32
	return
r:
	bK = 0
	c = bG
	X = bH
	w = bI
	Y = bJ
	Z = bK
	aa = bK
	goto q
b:
	bG = l1
	bH = at
	bI = au
	bJ = 0
	goto r
e:
	bG = h
	bH = 36
	bI = 2
	bJ = 0
	goto r
H:
	dC = m.G0
	q = dC - 32
	m.G0 = q
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = 36
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = bj
	ce = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(q)+24)) = ce | base.I64_extend_i32_u(q+8)
	*(*int64)(unsafe.Add(a, uint32(q)+16)) = ce | base.I64_extend_i32_u(q+12)
	Fn8594(m, 16778292, q+16, 20108068)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
I:
	dB = m.G0
	p = dB - 32
	m.G0 = p
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = 36
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = bi
	cd = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(p)+24)) = cd | base.I64_extend_i32_u(p+8)
	*(*int64)(unsafe.Add(a, uint32(p)+16)) = cd | base.I64_extend_i32_u(p+12)
	Fn8594(m, 16778292, p+16, 20108052)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
J:
	dA = m.G0
	o = dA - 32
	m.G0 = o
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = 36
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = bh
	cc = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(o)+24)) = cc | base.I64_extend_i32_u(o+8)
	*(*int64)(unsafe.Add(a, uint32(o)+16)) = cc | base.I64_extend_i32_u(o+12)
	Fn8594(m, 16778292, o+16, 20108036)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
K:
	dz = m.G0
	n = dz - 32
	m.G0 = n
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = 36
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = k
	cb = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(n)+24)) = cb | base.I64_extend_i32_u(n+8)
	*(*int64)(unsafe.Add(a, uint32(n)+16)) = cb | base.I64_extend_i32_u(n+12)
	Fn8594(m, 16778292, n+16, 20108020)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
s:
	*(*uint8)(unsafe.Add(a, uint32(l0)+16)) = uint8(bB)
	*(*uint8)(unsafe.Add(a, uint32(l0)+15)) = uint8(bC)
	*(*uint8)(unsafe.Add(a, uint32(l0)+14)) = uint8(bz)
	*(*uint8)(unsafe.Add(a, uint32(l0)+13)) = uint8(by)
	*(*uint8)(unsafe.Add(a, uint32(l0)+12)) = uint8(bx)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bA
	*(*uint8)(unsafe.Add(a, uint32(l0)+3)) = uint8(bE)
	*(*uint8)(unsafe.Add(a, uint32(l0)+2)) = uint8(bD)
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(bt)
	W = 255
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = bw<<24 | bv&W<<16 | bF&W<<8 | bu&W
	G = 0
	goto f
j:
	de = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if de != 45 {
		goto e
	}
	df = int32(*(*uint8)(unsafe.Add(a, uint32(h)+13)))
	if df&255 != 45 {
		goto e
	}
	dg = int32(*(*uint8)(unsafe.Add(a, uint32(h)+18)))
	if dg&255 != 45 {
		goto e
	}
	dh = int32(*(*uint8)(unsafe.Add(a, uint32(h)+23)))
	if dh&255 != 45 {
		goto e
	}
	ca = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ca
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 2313750778680509440
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ca
	U = b + 8
	V = 0
L:
	k = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	if 36 <= uint32(k) {
		goto K
	}
	bh = (k + 1) & 255
	if k == 35 {
		goto J
	}
	bi = (k + 2) & 255
	if 34 <= uint32(k) {
		goto I
	}
	bj = (k + 3) & 255
	if k == 33 {
		goto H
	}
	di = int32(*(*uint8)(unsafe.Add(a, uint32(h+bh))))
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(di)+uint32(_consts[185]))))
	dj = int32(*(*uint8)(unsafe.Add(a, uint32(h+k))))
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(dj)+uint32(_consts[185]))))
	dk = int32(*(*uint8)(unsafe.Add(a, uint32(h+bi))))
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(dk)+uint32(_consts[185]))))
	dl = int32(*(*uint8)(unsafe.Add(a, uint32(h+bj))))
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(dl)+uint32(_consts[185]))))
	bo = 255
	if (bk|bl|bm|bn)&bo == bo {
		goto e
	}
	bp = 16
	bq = b + bp + V
	br = 1
	dm = int32(*(*uint8)(unsafe.Add(a, uint32(bm)+uint32(_consts[186]))))
	dn = dm | bn
	*(*uint8)(unsafe.Add(a, uint32(bq+br))) = uint8(dn)
	do = int32(*(*uint8)(unsafe.Add(a, uint32(bl)+uint32(_consts[186]))))
	dp = do | bk
	*(*uint8)(unsafe.Add(a, uint32(bq))) = uint8(dp)
	bs = V + 2
	if bs != bp {
		U = U + br
		V = bs
		goto L
	}
	H = *(*int32)(unsafe.Add(a, uint32(b)+23))
	dq = int32(*(*uint8)(unsafe.Add(a, uint32(b)+31)))
	dr = int32(*(*uint8)(unsafe.Add(a, uint32(b)+30)))
	ds = int32(*(*uint8)(unsafe.Add(a, uint32(b)+29)))
	dt = int32(*(*uint8)(unsafe.Add(a, uint32(b)+28)))
	du = int32(*(*uint8)(unsafe.Add(a, uint32(b)+27)))
	dv = *(*int32)(unsafe.Add(a, uint32(b)+19))
	dw = int32(*(*uint8)(unsafe.Add(a, uint32(b)+18)))
	dx = int32(*(*uint8)(unsafe.Add(a, uint32(b)+17)))
	dy = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	bt = dy
	bu = H
	bv = int32(uint32(H) >> 16)
	bw = int32(uint32(H) >> 24)
	bx = du
	by = dt
	bz = ds
	bA = dv
	bB = dq
	bC = dr
	bD = dx
	bE = dw
	bF = int32(uint32(H) >> 8)
	goto s
F:
	c5 = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if c5 != 117 {
		goto d
	}
	c6 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	if c6 != 114 {
		goto d
	}
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
	if c7 != 110 {
		goto d
	}
	c8 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+3)))
	if c8 != 58 {
		goto d
	}
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	if c9 != 117 {
		goto d
	}
	da = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+5)))
	if da != 117 {
		goto d
	}
	db = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+6)))
	if db != 105 {
		goto d
	}
	dc = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+7)))
	if dc != 100 {
		goto d
	}
	dd = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if dd != 58 {
		goto d
	}
	h = l1 + 9
	goto j
E:
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if c3 != 123 {
		goto d
	}
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+37)))
	if c4 != 125 {
		goto d
	}
	h = l1 + 1
	goto j
D:
	at = 32
	au = 0
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	av = int32(*(*uint8)(unsafe.Add(a, uint32(ch)+uint32(_consts[185]))))
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(ci)+uint32(_consts[185]))))
	ax = 255
	if (av|aw)&ax == ax {
		goto b
	}
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+3)))
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(cj)+uint32(_consts[185]))))
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
	az = int32(*(*uint8)(unsafe.Add(a, uint32(ck)+uint32(_consts[185]))))
	aA = 255
	if (ay|az)&aA == aA {
		goto b
	}
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+5)))
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(cl)+uint32(_consts[185]))))
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(cm)+uint32(_consts[185]))))
	aD = 255
	if (aB|aC)&aD == aD {
		goto b
	}
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+7)))
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(cn)+uint32(_consts[185]))))
	co = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+6)))
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(co)+uint32(_consts[185]))))
	aG = 255
	if (aE|aF)&aG == aG {
		goto b
	}
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+9)))
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(cp)+uint32(_consts[185]))))
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(cq)+uint32(_consts[185]))))
	aJ = 255
	if (aH|aI)&aJ == aJ {
		goto b
	}
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+11)))
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(cr)+uint32(_consts[185]))))
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(cs)+uint32(_consts[185]))))
	aM = 255
	if (aK|aL)&aM == aM {
		goto b
	}
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+13)))
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(ct)+uint32(_consts[185]))))
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+12)))
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(cu)+uint32(_consts[185]))))
	aP = 255
	if (aN|aO)&aP == aP {
		goto b
	}
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+15)))
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(cv)+uint32(_consts[185]))))
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+14)))
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(cw)+uint32(_consts[185]))))
	aS = 255
	if (aQ|aR)&aS == aS {
		goto b
	}
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+17)))
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(cx)+uint32(_consts[185]))))
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(cy)+uint32(_consts[185]))))
	aV = 255
	if (aT|aU)&aV == aV {
		goto b
	}
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+19)))
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(cz)+uint32(_consts[185]))))
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+18)))
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(cA)+uint32(_consts[185]))))
	aY = 255
	if (aW|aX)&aY == aY {
		goto b
	}
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+21)))
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(cB)+uint32(_consts[185]))))
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+20)))
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(cC)+uint32(_consts[185]))))
	a1 = 255
	if (aZ|a0)&a1 == a1 {
		goto b
	}
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+23)))
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(cD)+uint32(_consts[185]))))
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+22)))
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(cE)+uint32(_consts[185]))))
	a4 = 255
	if (a2|a3)&a4 == a4 {
		goto b
	}
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(cF)+uint32(_consts[185]))))
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+24)))
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(cG)+uint32(_consts[185]))))
	a7 = 255
	if (a5|a6)&a7 == a7 {
		goto b
	}
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(cH)+uint32(_consts[185]))))
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+26)))
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(cI)+uint32(_consts[185]))))
	ba = 255
	if (a8|a9)&ba == ba {
		goto b
	}
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+29)))
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(cJ)+uint32(_consts[185]))))
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+28)))
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(cK)+uint32(_consts[185]))))
	bd = 255
	if (bb|bc)&bd == bd {
		goto b
	}
	S = 0
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+31)))
	be = int32(*(*uint8)(unsafe.Add(a, uint32(cL)+uint32(_consts[185]))))
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+30)))
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(cM)+uint32(_consts[185]))))
	bg = 255
	if (be|bf)&bg == bg {
		c = l1
		X = at
		w = au
		Y = S
		Z = S
		aa = S
		goto q
	}
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(aw)+uint32(_consts[186]))))
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(az)+uint32(_consts[186]))))
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(aC)+uint32(_consts[186]))))
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(aR)+uint32(_consts[186]))))
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(aU)+uint32(_consts[186]))))
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(aX)+uint32(_consts[186]))))
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(a0)+uint32(_consts[186]))))
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(a3)+uint32(_consts[186]))))
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(a6)+uint32(_consts[186]))))
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(a9)+uint32(_consts[186]))))
	cX = int32(*(*uint8)(unsafe.Add(a, uint32(aI)+uint32(_consts[186]))))
	T = 255
	cY = int32(*(*uint8)(unsafe.Add(a, uint32(aF)+uint32(_consts[186]))))
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(aL)+uint32(_consts[186]))))
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(aO)+uint32(_consts[186]))))
	c1 = int32(*(*uint8)(unsafe.Add(a, uint32(bf)+uint32(_consts[186]))))
	c2 = int32(*(*uint8)(unsafe.Add(a, uint32(bc)+uint32(_consts[186]))))
	bt = cN | av
	bu = cQ | aQ
	bv = cS | aW
	bw = cT | aZ
	bx = cU | a2
	by = cV | a5
	bz = cW | a8
	bA = (cX|aH)&T<<8 | (cY|aE)&T | (cZ|aK)&T<<16 | (c0|aN)<<24
	bB = c1 | be
	bC = c2 | bb
	bD = cO | ay
	bE = cP | aB
	bF = cR | aT
	goto s
G:
	r = l0 + 4
	x = b + 16
	if d == 0 {
		goto t
	}
	bM = d + -7
	if uint32(d) < uint32(bM) {
		goto M
	}
	ac = bM
N:
	f = 0
O:
	I = int32(*(*uint8)(unsafe.Add(a, uint32(c+f))))
	J = base.I32_extend8_s(I)
	if J < 0 {
		goto P
	}
	if ((c+3)&-4-c-f)&3 != 0 {
		goto Q
	}
	if uint32(ac) <= uint32(f) {
		y = f
		goto u
	}
	K = f
R:
	bN = c + K
	dD = *(*int32)(unsafe.Add(a, uint32(bN+4)))
	dE = *(*int32)(unsafe.Add(a, uint32(bN)))
	if (dD|dE)&-2139062144 != 0 {
		y = K
		goto u
	}
	ad = K + 8
	if uint32(ad) < uint32(ac) {
		K = ad
		goto R
	}
	y = ad
u:
	if uint32(d) <= uint32(y) {
		z = y
		goto g
	}
	N = y
S:
	dK = int32(*(*int8)(unsafe.Add(a, uint32(c+N))))
	if dK < 0 {
		z = N
		goto g
	}
	bR = N + 1
	if d != bR {
		N = bR
		goto S
	}
t:
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(x))) = 0
T:
	bS = 1
	dL = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if dL != bS {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = 4
	G = bS
	goto f
M:
	ac = 0
	goto N
g:
	if uint32(z) < uint32(d) {
		f = z
		goto O
	}
	goto t
Q:
	z = f + 1
	goto g
P:
	i = 1103806595072
	dF = int32(*(*uint8)(unsafe.Add(a, uint32(I)+uint32(_consts[183]))))
	switch dF + -2 {
	case 0:
		goto V
	case 1:
		goto W
	case 2:
		goto X
	default:
		e = i
	}
a:
	*(*int64)(unsafe.Add(a, uint32(x)+4)) = e | base.I64_extend_i32_u(f)
	*(*int32)(unsafe.Add(a, uint32(x))) = 1
	goto T
k:
	z = ai + 1
	goto g
h:
	ah = f + 2
	if uint32(d) <= uint32(ah) {
		e = 0
		goto a
	}
	dJ = int32(*(*int8)(unsafe.Add(a, uint32(c+ah))))
	if dJ <= -65 {
		ai = ah
		goto k
	}
	e = 2203318222848
	goto a
Y:
	af = int32(*(*int8)(unsafe.Add(a, uint32(c+bP))))
	switch I + -240 {
	case 0:
		goto Z
	default:
	case 4:
		goto aa
	}
	if 2 < uint32((J+15)&255) {
		e = i
		goto a
	}
	if af < -64 {
		goto l
	}
	e = i
	goto a
ab:
	L = int32(*(*int8)(unsafe.Add(a, uint32(c+bO))))
	switch I + -224 {
	case 0:
		goto ac
	default:
	case 13:
		goto ad
	}
	if uint32((J+31)&255) < 12 {
		goto ae
	}
	if J&-2 != -18 {
		e = i
		goto a
	}
	if L < -64 {
		goto h
	}
	e = i
	goto a
af:
	dG = int32(*(*int8)(unsafe.Add(a, uint32(c+ae))))
	if -65 < dG {
		e = i
		goto a
	}
	ai = ae
	goto k
X:
	bP = f + 1
	if uint32(bP) < uint32(d) {
		goto Y
	}
	e = 0
	goto a
W:
	bO = f + 1
	if uint32(bO) < uint32(d) {
		goto ab
	}
	e = 0
	goto a
V:
	ae = f + 1
	if uint32(ae) < uint32(d) {
		goto af
	}
	e = 0
	goto a
ad:
	if -97 < L {
		e = i
		goto a
	}
	goto h
ac:
	if L&-32 == -96 {
		goto h
	}
	e = i
	goto a
ae:
	if L < -64 {
		goto h
	}
	e = i
	goto a
l:
	bQ = f + 2
	if uint32(bQ) < uint32(d) {
		goto ag
	}
	e = 0
	goto a
aa:
	if -113 < af {
		e = i
		goto a
	}
	goto l
Z:
	if uint32((af+112)&255) < 48 {
		goto l
	}
	e = i
	goto a
ag:
	dH = int32(*(*int8)(unsafe.Add(a, uint32(c+bQ))))
	if !(dH <= -65) {
		e = 2203318222848
		goto a
	}
	ag = f + 3
	if uint32(d) <= uint32(ag) {
		e = 0
		goto a
	}
	dI = int32(*(*int8)(unsafe.Add(a, uint32(c+ag))))
	if dI < -64 {
		ai = ag
		goto k
	}
	e = 3302829850624
	goto a
U:
	if uint32(d) < 2 {
		goto c
	}
	dM = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if dM != 123 {
		goto m
	}
	bT = d + -1
	dN = int32(*(*uint8)(unsafe.Add(a, uint32(c+bT))))
	if dN != 125 {
		goto m
	}
	if w != 0 {
		goto m
	}
	l = bT
	O = 3
	g = 1
	aj = 0
v:
	s = *(*int32)(unsafe.Add(a, uint32(b)+24))
	A = *(*int32)(unsafe.Add(a, uint32(b)+20))
	cf = 0
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cf
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cf
	if uint32(l) < uint32(g) {
		goto i
	}
	if uint32(s) < uint32(l) {
		goto i
	}
	if g == s {
		goto w
	}
	if aj != 0 {
		goto ah
	}
	dX = int32(*(*int8)(unsafe.Add(a, uint32(A+g))))
	if dX <= -65 {
		goto i
	}
ah:
	if l == s {
		goto w
	}
	dY = int32(*(*int8)(unsafe.Add(a, uint32(A+l))))
	if dY <= -65 {
		goto i
	}
w:
	if g == l {
		goto ai
	}
	bU = 0
	ak = A + g
	al = O
	am = bU
	an = bU
	j = ak
	B = al
	t = am
	C = an
aj:
	D = int32(*(*int8)(unsafe.Add(a, uint32(j))))
	if D <= -1 {
		goto ak
	}
	u = j + 1
	v = D & 255
n:
	if uint32((v+-65)&255) < 26 {
		goto al
	}
	bX = 0
am:
	P = bX | v
	if uint32((P+-48)&255) < 10 {
		Q = B
		E = t
		goto o
	}
	if uint32((P+-97)&255) < 6 {
		Q = B
		E = t
		goto o
	}
	bY = B & 255
	if bY != 1 {
		goto an
	}
	if P&255 != 45 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = 0
	ap = C + g
	aq = 4
	ar = 45
	as = 8
y:
	*(*int32)(unsafe.Add(a, uint32(r+aq))) = ap
	*(*int32)(unsafe.Add(a, uint32(r+as))) = ar
	G = 1
	goto f
c:
	l = d
	O = w
	g = 0
	aj = 1
	goto v
m:
	if uint32(d) < 9 {
		goto c
	}
	dO = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if dO != 117 {
		goto c
	}
	dP = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if dP != 114 {
		goto c
	}
	dQ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	if dQ != 110 {
		goto c
	}
	dR = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	if dR != 58 {
		goto c
	}
	dS = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if dS != 117 {
		goto c
	}
	dT = int32(*(*uint8)(unsafe.Add(a, uint32(c)+5)))
	if dT != 117 {
		goto c
	}
	dU = int32(*(*uint8)(unsafe.Add(a, uint32(c)+6)))
	if dU != 105 {
		goto c
	}
	dV = int32(*(*uint8)(unsafe.Add(a, uint32(c)+7)))
	if dV != 100 {
		goto c
	}
	dW = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if dW != 58 {
		goto c
	}
	if uint32(w+-1) <= 2 {
		goto c
	}
	l = d
	O = 4
	g = 9
	aj = 0
	goto v
z:
	*(*int32)(unsafe.Add(a, uint32(r+b8))) = b9
	G = 1
	goto f
A:
	b8 = 4
	b9 = b7
	goto z
B:
	*(*int32)(unsafe.Add(a, uint32(r))) = 2
	b7 = b6 + 1
	goto A
C:
	*(*int32)(unsafe.Add(a, uint32(r))) = 5
	b7 = s
	goto A
ai:
	if 1 < uint32(O) {
		b6 = 0
		goto B
	}
	goto C
ao:
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = 17179869187
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = s + -24
	b8 = 12
	b9 = g + 25
	goto z
i:
	Fn11158(m, A, s, g, l, 20107456)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ap:
	if uint32(Q&255) < 2 {
		goto C
	}
	if E != 4 {
		b6 = E
		goto B
	}
	b0 = 8
	b1 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if b1 == b0 {
		goto aq
	}
	R = b1
	F = 0
p:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = F
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 3
	b5 = *(*int32)(unsafe.Add(a, uint32(F<<2)+uint32(_consts[187])))
	ap = R - b5
	aq = b0
	ar = g + b5 + 1
	as = 12
	goto y
ak:
	dZ = int32(*(*uint8)(unsafe.Add(a, uint32(j)+1)))
	bV = dZ & 63
	ao = D & 31
	if !(4294967263 < uint32(D)) {
		u = j + 2
		v = ao<<6 | bV
		goto n
	}
	d0 = int32(*(*uint8)(unsafe.Add(a, uint32(j)+2)))
	bW = bV<<6 | d0&63
	if !(4294967280 <= uint32(D)) {
		u = j + 3
		v = bW | ao<<12
		goto n
	}
	d1 = int32(*(*uint8)(unsafe.Add(a, uint32(j)+3)))
	u = j + 4
	v = bW<<6 | d1&63 | ao<<18&1835008
	goto n
o:
	if u != A+l {
		ak = u
		al = Q
		am = E
		an = C - j + u
		j = ak
		B = al
		t = am
		C = an
		goto aj
	}
	goto ap
al:
	bX = 32
	goto am
ar:
	if 4 <= uint32(t) {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(b+16+t<<2))) = C
as:
	if bY != 0 {
		goto at
	}
	bZ = 2
au:
	Q = bZ
	E = t + 1
	goto o
x:
	*(*int32)(unsafe.Add(a, uint32(r))) = 0
	ap = C + g
	aq = 4
	ar = v
	as = 8
	goto y
an:
	if P&255 == 45 {
		goto ar
	}
	goto x
at:
	bZ = B
	goto au
aq:
	b2 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if b2 != 13 {
		R = b2
		F = 1
		goto p
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if b3 != 18 {
		R = b3
		F = 2
		goto p
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if b4 == 23 {
		goto ao
	}
	R = b4
	F = 3
	goto p
}
func Fn10555(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var dD, b, bU, dE, y, dF, bV, dG, dH, r, bW, bX, dI, bY, dJ, bZ int32
	var dK, b0, dL, b1, dM, dN, aS, b2, dO, b3, b4, dP, dQ, aT, dR, dS int32
	var aU, dT, aV, dU, al, b5, b6, b7, b8, dV, b9, u, dW, dX, ca, am int32
	var dY, dZ, d0, d1, X, cb, cc, d2, d3, d4, d5, an, cd, d6, ce, o int32
	var d7, d8, d9, ea, eb, ec, aW, ed, ee, ef, eg, eh, ei, e, cf, cg int32
	var ej, ek, ao, el, ap, aq, aX, ch, J, ci, em, aY, aZ, a0, a1, cj int32
	var a2, ck, cl, en, cm, v, eo, c, ep, eq, er, es, et, eu, a3, cn int32
	var co, ev, a4, cp, cq, ew, a5, f, cr, cs, ex, ey, ar, ez, as, at int32
	var a6, ct, K, cu, eA, a7, a8, a9, ba, cv, bb, cw, cx, eB, eC, eD int32
	var s, ah, eE, eF, l, n, ai, cy, bc, p, au, av, aw, cz, eG, eH int32
	var bd, eI, be, cA, cB, eJ, ax, bf, cC, eK, bg, eL, bh, eM, bi, aj int32
	var ay, eN, cD, ak, eO, eP, eQ, eR, eS, eT, eU, eV, eW, eX, g, cE int32
	var cF, eY, eZ, az, e0, aA, aB, bj, cG, L, cH, e1, bk, bl, bm, bn int32
	var cI, bo, cJ, cK, cL, e2, Y, aC, cM, aD, q, e3, A, e4, e5, cN int32
	var cO, aE, cP, cQ, cR, bp, N, aF, bq, br, cS, cT, e6, Z, bs, e7 int32
	var B, z, cU, e8, e9, fa, cV, cW, fb, fc, fd, C, D, E, bt, h int32
	var cX, cY, fe, ff, aG, fg, aH, aI, bu, cZ, O, c0, fh, bv, bw, bx int32
	var by, c1, bz, c2, c3, fi, w, c4, fj, fk, c5, fl, fm, fn, fo, aa int32
	var ab, ac, ad, ae, af, c6, c7, c8, fp, fq, fr, P, i, c9, da, fs int32
	var ft, aJ, fu, aK, aL, bA, db, Q, dc, fv, bB, bC, bD, bE, dd, bF int32
	var de, df, ag, fw, dg, dh, fx, x, F, G, R, S, T, U, bG, j int32
	var di, dj, fy, fz, aM, fA, aN, aO, bH, dk, V, dl, fB, bI, bJ, bK int32
	var bL, dm, bM, dn, do, H, I, dp, fC, fD, bN, k, dq, dr, fE, fF int32
	var aP, fG, aQ, aR, bO, ds, W, dt, fH, bP, bQ, bR, bS, du, bT, dv int32
	var dw int32
	var fI, fJ, fK, fL, fM, fN, dx, dy, dz, dA, fO, fP, fQ, fR, fS, fT int64
	var fU, fV, fW, fX, fY, fZ, f0, f1, f2, f3, f4, f5, f6, f7, f8, f9 int64
	var ga, gb, gc, gd, ge, gf, gg, gh, gi, gj, gk, gl, gm, gn, t, d int64
	var gp, gq, gr, gs, gt, gu, gv, gw, gx, gy, gz, dB, gA, gB, gC, dC int64
	var gD, gE, gF, gG int64
	var gH, gI, gJ, gK, gL, gM, gN float64
	_, _ = ev, eB
	dD = m.G0
	b = dD - 304
	m.G0 = b
	bU = 4
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bU
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 19580540
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = bU
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = 19581915
	dE = *(*int32)(unsafe.Add(a, _consts[188]))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = b + 48
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = b + 280
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = b + 303
	if dE != 2 {
		goto aa
	}
	aS = 20539196
ab:
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+13)))
	dO = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+14)))
	if b3 == 2 {
		goto ac
	}
	b4 = b3
ad:
	if b4&1 == 0 {
		goto ae
	}
	if b2&255 == 0 {
		goto af
	}
ae:
	if b2&255 != 0 {
		goto r
	}
	dP = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+38)))
	if 254 <= uint32((dP+-1)&255) {
		goto r
	}
	dQ = 0
	*(*uint8)(unsafe.Add(a, uint32(l3)+38)) = uint8(dQ)
r:
	aT = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	dR = *(*int32)(unsafe.Add(a, uint32(l1)))
	dS = *(*int32)(unsafe.Add(a, uint32(l2)))
	if dS == -2147483643 {
		goto ag
	}
	aU = Fn12723(m, 72)
	a = m.M
	if aU != 0 {
		goto ah
	}
	Fn11121(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	m.G0 = b + 304
	return
ai:
	Fn11121(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aj:
	Fn11121(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ak:
	bN = Fn12723(m, 72)
	a = m.M
	if bN == 0 {
		goto ai
	}
	k = b + 128
	dq = *(*int32)(unsafe.Add(a, uint32(l2)))
	if dq < 0 {
		goto al
	}
	dr = 3
am:
	switch dr {
	default:
	case 1:
		goto an
	case 2:
		goto ao
	case 3:
		goto ap
	case 4:
		goto aq
	case 5:
		goto ar
	case 6:
		goto as
	case 7:
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = -2147483648
d:
	dw = b + 168
	Fn10560(m, dw, b+128)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = -1
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = 2147483751
	base.MemoryCopy(m, bN, dw, int32(72))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = bN
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	goto l
s:
	Fn10476(m, l0, aS, b+8)
	a = m.M
	goto l
au:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = R
	*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(S)
	*(*uint8)(unsafe.Add(a, uint32(b)+14)) = uint8(F)
	*(*uint16)(unsafe.Add(a, uint32(b)+12)) = uint16(T)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = G
	if G&192 != 128 {
		goto ak
	}
	goto s
b:
	dp = 0
	*(*uint16)(unsafe.Add(a, uint32(l0)+13)) = uint16(dp)
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = H
	fC = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+12)) = uint8(fC)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = I
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	gE = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = gE
	gF = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = gF
	fD = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = fD
	*(*uint8)(unsafe.Add(a, uint32(l0+15))) = uint8(dp)
	goto l
k:
	if dR&1 != 0 {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = G
	*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(S)
	*(*uint8)(unsafe.Add(a, uint32(b)+14)) = uint8(F)
	*(*uint16)(unsafe.Add(a, uint32(b)+12)) = uint16(T)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = U
	goto s
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = n
	c8 = 1
	*(*int32)(unsafe.Add(a, uint32(b)+115)) = c8
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = c8
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = n
	fp = int32(*(*uint8)(unsafe.Add(a, uint32(b)+92)))
	*(*uint8)(unsafe.Add(a, uint32(b)+288)) = uint8(fp)
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = 4294967296
	fq = Fn10475(m, b+280, b+168)
	a = m.M
	if fq != 0 {
		goto ax
	}
	fr = *(*int32)(unsafe.Add(a, uint32(b)+176))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = fr
	gA = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = gA
	P = Fn12723(m, 72)
	a = m.M
	if P == 0 {
		goto ay
	}
	i = b + 48
	c9 = *(*int32)(unsafe.Add(a, uint32(l2)))
	if c9 < 0 {
		goto az
	}
	da = 3
aA:
	switch da {
	default:
	case 1:
		goto aB
	case 2:
		goto aC
	case 3:
		goto aD
	case 4:
		goto aE
	case 5:
		goto aF
	case 6:
		goto aG
	case 7:
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = -2147483648
e:
	df = b + 168
	Fn10560(m, df, b+48)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = -2147483546
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = -1
	ag = 0
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = ag
	gC = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+188)) = gC
	fw = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = fw
	base.MemoryCopy(m, P, df, int32(72))
	if ah == -2 {
		goto aI
	}
	if 4294967293 < uint32(ah+-1) {
		H = ag
		I = P
		goto b
	}
	Fn12726(m, s)
	a = m.M
	H = ag
	I = P
	goto b
t:
	if ah == -2 {
		goto aJ
	}
	if 4294967293 < uint32(ah+-1) {
		F = aa
		G = ab
		R = ac
		S = ad
		T = ae
		U = af
		goto k
	}
	Fn12726(m, s)
	a = m.M
	F = aa
	G = ab
	R = ac
	S = ad
	T = ae
	U = af
	goto k
u:
	if n != 16 {
		goto aw
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(l)+7))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = c4
	fj = int32(*(*uint8)(unsafe.Add(a, uint32(l)+11)))
	*(*uint8)(unsafe.Add(a, uint32(b)+92)) = uint8(fj)
	fk = *(*int32)(unsafe.Add(a, uint32(l)+3))
	*(*int32)(unsafe.Add(a, uint32(b)+115)) = fk
	c5 = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = c5
	fl = *(*int32)(unsafe.Add(a, uint32(l)+12))
	fm = *(*int32)(unsafe.Add(a, uint32(b)+89))
	fn = int32(*(*uint16)(unsafe.Add(a, uint32(b)+116)))
	fo = int32(*(*uint8)(unsafe.Add(a, uint32(b)+118)))
	aa = fo
	ab = fm
	ac = fl
	ad = c4
	ae = fn
	af = c5
	goto t
aK:
	Fn11121(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aL:
	Fn8571(m, 1, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aM:
	Fn11121(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aN:
	fi = m.G0
	w = fi - 32
	m.G0 = w
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(w))) = 20089860
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = 19589428
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = b + 303
	dB = 32
	*(*int64)(unsafe.Add(a, uint32(w)+24)) = base.I64_extend_i32_u(int32(4626))<<(uint(dB)%64) | base.I64_extend_i32_u(w+8)
	*(*int64)(unsafe.Add(a, uint32(w)+16)) = base.I64_extend_i32_u(int32(4606))<<(uint(dB)%64) | base.I64_extend_i32_u(w)
	Fn8594(m, 16780435, w+16, 20089916)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aO:
	Fn8570(m, am)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bt = Fn12723(m, 72)
	a = m.M
	if bt == 0 {
		goto aK
	}
	h = b + 128
	cX = *(*int32)(unsafe.Add(a, uint32(l2)))
	if cX < 0 {
		goto aP
	}
	cY = 3
aQ:
	switch cY {
	default:
	case 1:
		goto aR
	case 2:
		goto aS
	case 3:
		goto aT
	case 4:
		goto aU
	case 5:
		goto aV
	case 6:
		goto aW
	case 7:
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = -2147483648
f:
	c3 = b + 168
	Fn10560(m, c3, b+128)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = -1
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = -2147483564
	base.MemoryCopy(m, bt, c3, int32(72))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = bt
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	goto l
aY:
	fb = *(*int32)(unsafe.Add(a, uint32(b)+180))
	fc = *(*int32)(unsafe.Add(a, uint32(b)+176))
	fd = *(*int32)(unsafe.Add(a, uint32(b)+172))
	C = fc
	D = fd
	E = fb
	goto c
v:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+200))
	bs = *(*int32)(unsafe.Add(a, uint32(b)+196))
	e7 = *(*int32)(unsafe.Add(a, uint32(b)+192))
	B = 4
	z = Fn12723(m, B)
	a = m.M
	if z == 0 {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = 1145656661
	if e7 != 0 {
		goto aZ
	}
	C = z
	D = B
	E = 4
	goto c
a0:
	q = b + 168
	e3 = m.G0
	A = e3 - 48
	m.G0 = A
	e4 = *(*int32)(unsafe.Add(a, uint32(u)+4))
	e5 = int32(*(*uint8)(unsafe.Add(a, uint32(e4)+87)))
	if e5&16 != 0 {
		goto a1
	}
	cN = *(*int32)(unsafe.Add(a, _consts[68]))
	if 1073741823 < cN {
		goto a2
	}
	*(*int32)(unsafe.Add(a, _consts[68])) = cN + 1
a2:
	cO = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cO {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = cO + 1
a3:
	aE = Fn12722(m, 8)
	a = m.M
	if aE == 0 {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(aE)+4)) = 20225472
	*(*int32)(unsafe.Add(a, uint32(aE))) = u
	cP = 0
	*(*uint8)(unsafe.Add(a, uint32(q)+36)) = uint8(cP)
	*(*int32)(unsafe.Add(a, uint32(q)+32)) = 19765972
	*(*int32)(unsafe.Add(a, uint32(q)+28)) = aE
	cQ = 1
	*(*int32)(unsafe.Add(a, uint32(q)+24)) = cQ
	*(*int64)(unsafe.Add(a, uint32(q)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(q)+8)) = uint8(cP)
	br = cQ
w:
	*(*int32)(unsafe.Add(a, uint32(q))) = br
	m.G0 = A + 48
	cS = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cS {
		goto x
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cT
	if cT != 0 {
		goto x
	}
	Fn2144(m, u)
	a = m.M
x:
	e6 = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if e6 != 1 {
		goto aY
	}
	goto v
y:
	aD = b + 248
	gr = *(*int64)(unsafe.Add(a, uint32(aD)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = gr
	gs = *(*int64)(unsafe.Add(a, uint32(aD)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = gs
	gt = *(*int64)(unsafe.Add(a, uint32(aD)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = gt
	gu = *(*int64)(unsafe.Add(a, uint32(aD)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = gu
	goto v
a5:
	Y = b + 248
	aC = Fn12722(m, 8)
	a = m.M
	if aC != 0 {
		goto a6
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a7:
	g = b + 280
	cE = *(*int32)(unsafe.Add(a, uint32(l2)))
	if cE < 0 {
		goto a8
	}
	cF = 3
a9:
	switch cF {
	default:
	case 1:
		goto ba
	case 2:
		goto bb
	case 3:
		goto bc
	case 4:
		goto bd
	case 5:
		goto be
	case 6:
		goto bf
	case 7:
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = -2147483648
g:
	cK = b + 168
	Fn10560(m, cK, b+280)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = -2147483546
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = -1
	cL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = cL
	gq = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+188)) = gq
	e2 = *(*int32)(unsafe.Add(a, uint32(b)+120))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = e2
	base.MemoryCopy(m, aW, cK, int32(72))
	H = cL
	I = aW
	goto b
ah:
	e = b + 280
	cf = *(*int32)(unsafe.Add(a, uint32(l2)))
	if cf < 0 {
		goto bh
	}
	cg = 3
bi:
	switch cg {
	default:
	case 1:
		goto bj
	case 2:
		goto bk
	case 3:
		goto bl
	case 4:
		goto bm
	case 5:
		goto bn
	case 6:
		goto bo
	case 7:
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = -2147483648
h:
	cl = b + 168
	Fn10560(m, cl, b+280)
	a = m.M
	en = 0
	f0 = *(*int64)(unsafe.Add(a, _consts[168]))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = f0
	f1 = *(*int64)(unsafe.Add(a, _consts[169]))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = f1
	f2 = *(*int64)(unsafe.Add(a, _consts[170]))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = f2
	f3 = *(*int64)(unsafe.Add(a, _consts[171]))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = f3
	f4 = *(*int64)(unsafe.Add(a, _consts[172]))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = f4
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = -1
	base.MemoryCopy(m, aU, cl, int32(72))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = 4294967296
	Fn9637(m, b+48)
	a = m.M
	cm = 128
	v = b + cm
	eo = m.G0
	c = eo - cm
	m.G0 = c
	ep = *(*int32)(unsafe.Add(a, uint32(l2)))
	if ep != -2147483643 {
		goto bq
	}
	eq = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	er = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	Fn9642(m, c, en, eq, er)
	a = m.M
	es = *(*int32)(unsafe.Add(a, uint32(c)))
	if es != -1 {
		goto br
	}
	et = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = et
	f5 = *(*int64)(unsafe.Add(a, uint32(c)+4))
	*(*int64)(unsafe.Add(a, uint32(v)+4)) = f5
	eu = 1
	*(*uint8)(unsafe.Add(a, uint32(v)+16)) = uint8(eu)
	*(*int32)(unsafe.Add(a, uint32(v))) = -1
z:
	m.G0 = c + 128
	ew = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if ew == -1 {
		goto bs
	}
	a5 = Fn12723(m, 72)
	a = m.M
	if a5 == 0 {
		goto aM
	}
	f = b + 48
	cr = *(*int32)(unsafe.Add(a, uint32(l2)))
	if cr < 0 {
		goto bt
	}
	cs = 3
bu:
	switch cs {
	default:
	case 1:
		goto bv
	case 2:
		goto bw
	case 3:
		goto bx
	case 4:
		goto by
	case 5:
		goto bz
	case 6:
		goto bA
	case 7:
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = -2147483648
i:
	cx = b + 168
	Fn10560(m, cx, b+48)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = -1
	eB = 0
	gh = *(*int64)(unsafe.Add(a, _consts[189]))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = gh
	gi = *(*int64)(unsafe.Add(a, _consts[190]))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = gi
	gj = *(*int64)(unsafe.Add(a, _consts[191]))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = gj
	gk = *(*int64)(unsafe.Add(a, _consts[192]))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = gk
	gl = *(*int64)(unsafe.Add(a, _consts[193]))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = gl
	base.MemoryCopy(m, a5, cx, int32(72))
	Fn9637(m, b+128)
	a = m.M
	gm = *(*int64)(unsafe.Add(a, uint32(b)+148))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = gm
	gn = *(*int64)(unsafe.Add(a, uint32(b)+156))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = gn
	eC = *(*int32)(unsafe.Add(a, uint32(b)+164))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = eC
	eD = *(*int32)(unsafe.Add(a, uint32(b)+144))
	H = eD
	I = a5
	goto b
ag:
	d8 = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	d9 = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	Fn10474(m, b+48, d8, d9)
	a = m.M
	ea = int32(*(*uint8)(unsafe.Add(a, uint32(b)+48)))
	if ea != 1 {
		goto bC
	}
	fW = *(*int64)(unsafe.Add(a, uint32(b)+60))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = fW
	fX = *(*int64)(unsafe.Add(a, uint32(b)+52))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = fX
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = 4294967296
	eb = Fn10475(m, b+96, b+168)
	a = m.M
	if eb != 0 {
		goto aN
	}
	ec = *(*int32)(unsafe.Add(a, uint32(b)+176))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ec
	fY = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = fY
	aW = Fn12723(m, 72)
	a = m.M
	if aW != 0 {
		goto a7
	}
	Fn11121(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
af:
	aV = *(*int32)(unsafe.Add(a, uint32(aS)))
	dU = int32(*(*uint8)(unsafe.Add(a, uint32(aV+85))))
	if dU&2 == 0 {
		goto bD
	}
	al = *(*int32)(unsafe.Add(a, uint32(aV+440)))
	b5 = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < b5 {
		b9 = al
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = b5 + 1
	u = al
bE:
	if u != 0 {
		goto a0
	}
	dW = 0
	dX = *(*int32)(unsafe.Add(a, _consts[70]))
	ca = dX + 88
	am = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = dW
	if am == 0 {
		goto a5
	}
	dY = *(*int32)(unsafe.Add(a, uint32(am)+4))
	dZ = *(*int32)(unsafe.Add(a, _consts[89]))
	if dZ == 2 {
		goto bF
	}
	d0 = 0
	d1 = m.G0
	X = d1 - 16
	m.G0 = X
	cb = *(*int32)(unsafe.Add(a, _consts[87]))
	*(*int32)(unsafe.Add(a, _consts[87])) = d0
	cc = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(X)+12)) = cc
	*(*int32)(unsafe.Add(a, uint32(X)+8)) = cb
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = b + 303
	d2 = *(*int32)(unsafe.Add(a, _consts[89]))
	if d2 != 2 {
		goto bG
	}
	Fn4273(m, cc)
	a = m.M
	d3 = 0
	*(*int32)(unsafe.Add(a, _consts[87])) = cb
	d4 = int32(*(*uint8)(unsafe.Add(a, _consts[88])))
	if d4 == d3 {
		goto B
	}
	Fn8563(m)
	a = m.M
B:
	m.G0 = X + 16
bF:
	d5 = *(*int32)(unsafe.Add(a, _consts[90]))
	if dY == d5 {
		goto aO
	}
	an = b + 248
	cd = 0
	d6 = m.G0
	ce = 48
	o = d6 - ce
	m.G0 = o
	*(*int32)(unsafe.Add(a, uint32(o)+32)) = am
	*(*int64)(unsafe.Add(a, uint32(o)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(o)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(o)+8)) = uint8(cd)
	*(*uint8)(unsafe.Add(a, uint32(o)+36)) = uint8(cd)
	d7 = 1
	*(*uint8)(unsafe.Add(a, uint32(o)+47)) = uint8(d7)
	Fn11411(m, o+36, o+47)
	a = m.M
	fS = *(*int64)(unsafe.Add(a, uint32(o)+32))
	*(*int64)(unsafe.Add(a, uint32(an)+24)) = fS
	fT = *(*int64)(unsafe.Add(a, uint32(o)+24))
	*(*int64)(unsafe.Add(a, uint32(an)+16)) = fT
	fU = *(*int64)(unsafe.Add(a, uint32(o)+16))
	*(*int64)(unsafe.Add(a, uint32(an)+8)) = fU
	fV = *(*int64)(unsafe.Add(a, uint32(o)+8))
	*(*int64)(unsafe.Add(a, uint32(an))) = fV
	m.G0 = o + ce
	goto y
bH:
	dx = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = dx
	dy = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = dy
	dz = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = dz
	dA = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = dA
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+172)) = dA
	fO = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = fO
	*(*int64)(unsafe.Add(a, uint32(b)+180)) = dz
	fP = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = fP
	*(*int64)(unsafe.Add(a, uint32(b)+188)) = dy
	fQ = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = fQ
	*(*int64)(unsafe.Add(a, uint32(b)+196)) = dx
	fR = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = fR
	dT = *(*int32)(unsafe.Add(a, uint32(b)+200))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = dT
	goto l
aa:
	y = b + 168
	dF = 20539192
	bV = b + 128
	dG = 0
	dH = m.G0
	r = dH - 64
	m.G0 = r
	bW = *(*int32)(unsafe.Add(a, _consts[87]))
	*(*int32)(unsafe.Add(a, _consts[87])) = dG
	bX = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = bX
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = bW
	fI = *(*int64)(unsafe.Add(a, uint32(bV)))
	*(*int64)(unsafe.Add(a, uint32(r))) = fI
	dI = *(*int32)(unsafe.Add(a, uint32(bV)+8))
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = dI
	bY = 20539196
	dJ = *(*int32)(unsafe.Add(a, _consts[188]))
	if dJ != 2 {
		goto bI
	}
	bZ = 0
	*(*int32)(unsafe.Add(a, uint32(y))) = bZ
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = bY
	Fn4273(m, bX)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[87])) = bW
	dK = int32(*(*uint8)(unsafe.Add(a, _consts[88])))
	if dK == bZ {
		goto o
	}
	Fn8563(m)
	a = m.M
o:
	m.G0 = r + 64
	dM = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if dM != 0 {
		goto bH
	}
	dN = *(*int32)(unsafe.Add(a, uint32(b)+172))
	aS = dN
	goto ab
bI:
	Fn9145(m, r+24, dF, r)
	a = m.M
	fJ = *(*int64)(unsafe.Add(a, uint32(r)+24))
	if fJ == 1 {
		fK = *(*int64)(unsafe.Add(a, uint32(r)+56))
		*(*int64)(unsafe.Add(a, uint32(y)+32)) = fK
		fL = *(*int64)(unsafe.Add(a, uint32(r)+48))
		*(*int64)(unsafe.Add(a, uint32(y)+24)) = fL
		fM = *(*int64)(unsafe.Add(a, uint32(r)+40))
		*(*int64)(unsafe.Add(a, uint32(y)+16)) = fM
		fN = *(*int64)(unsafe.Add(a, uint32(r)+32))
		*(*int64)(unsafe.Add(a, uint32(y)+8)) = fN
		*(*int32)(unsafe.Add(a, uint32(y))) = 1
		goto o
	}
	b0 = 0
	*(*int32)(unsafe.Add(a, uint32(y))) = b0
	dL = *(*int32)(unsafe.Add(a, _consts[194]))
	if dL != 0 {
		goto bJ
	}
	b1 = b0
bK:
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = b1
	goto o
bJ:
	b1 = bY
	goto bK
ac:
	b4 = dO
	goto ad
A:
	u = b9
	goto bE
bD:
	b6 = *(*int32)(unsafe.Add(a, uint32(aV+12)))
	b7 = Fn12692(m, b6, 46)
	a = m.M
	if b7 != 0 {
		goto bL
	}
	b8 = b6
bM:
	dV = Fn3052(m, b8)
	a = m.M
	b9 = dV
	goto A
bL:
	b8 = b7 + 1
	goto bM
bG:
	Fn11406(m, X+4)
	a = m.M
	goto B
bC:
	ed = *(*int32)(unsafe.Add(a, uint32(b)+61))
	ee = *(*int32)(unsafe.Add(a, uint32(b)+57))
	ef = int32(*(*uint8)(unsafe.Add(a, uint32(b)+56)))
	eg = int32(*(*uint8)(unsafe.Add(a, uint32(b)+55)))
	eh = int32(*(*uint16)(unsafe.Add(a, uint32(b)+53)))
	ei = *(*int32)(unsafe.Add(a, uint32(b)+49))
	F = eg
	G = ee
	R = ed
	S = ef
	T = eh
	U = ei
	goto k
bN:
	*(*int32)(unsafe.Add(a, uint32(e))) = -2147483642
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = a1
	goto h
C:
	base.Wasm_trap_unreachable()
	for {
	}
bO:
	Fn8633(m, 1, J)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bP:
	Fn8633(m, 4, ap)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bp:
	a2 = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	ck = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = ck + 1
	if ck < 0 {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = -2147483641
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = a2
	goto h
bo:
	a1 = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	cj = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = cj + 1
	if 0 <= cj {
		goto bN
	}
	goto C
bn:
	ch = -1
	J = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	ci = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	em = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if em != ch {
		goto bQ
	}
	aZ = ci
	a0 = ch
D:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = J
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = aZ
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = a0
	*(*int32)(unsafe.Add(a, uint32(e))) = -2147483643
	goto h
bm:
	*(*int32)(unsafe.Add(a, uint32(e))) = -2147483644
	gH = *(*float64)(unsafe.Add(a, uint32(l2)+8))
	*(*float64)(unsafe.Add(a, uint32(e)+8)) = gH
	goto h
bl:
	ek = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+12)))
	ao = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if ao != 0 {
		goto bR
	}
	aX = 4
E:
	*(*uint8)(unsafe.Add(a, uint32(e)+12)) = uint8(ek)
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = ao
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = aX
	*(*int32)(unsafe.Add(a, uint32(e))) = ao
	goto h
bk:
	*(*int32)(unsafe.Add(a, uint32(e))) = -2147483646
	fZ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = fZ
	goto h
bj:
	*(*int32)(unsafe.Add(a, uint32(e))) = -2147483647
	ej = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+4)))
	*(*uint8)(unsafe.Add(a, uint32(e)+4)) = uint8(ej)
	goto h
bh:
	cg = cf ^ -2147483648
	goto bi
bR:
	el = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	ap = ao << 2
	aq = Fn12722(m, ap)
	a = m.M
	if aq == 0 {
		goto bP
	}
	if ap == 0 {
		aX = aq
		goto E
	}
	base.MemoryCopy(m, aq, el, ap)
	aX = aq
	goto E
bQ:
	if J == 0 {
		aZ = 1
		a0 = 0
		goto D
	}
	aY = Fn12722(m, J)
	a = m.M
	if aY == 0 {
		goto bO
	}
	if J == 0 {
		goto bS
	}
	base.MemoryCopy(m, aY, ci, J)
bS:
	aZ = aY
	a0 = J
	goto D
bT:
	Fn8571(m, 8, 72)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bU:
	Fn8571(m, 8, 72)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
br:
	a4 = Fn12722(m, 72)
	a = m.M
	if a4 == 0 {
		goto bT
	}
	cp = c + 112
	Fn10559(m, cp, l2)
	a = m.M
	cq = c + 40
	Fn10560(m, cq, cp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = -1
	gb = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = gb
	gc = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = gc
	gd = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = gd
	ge = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+80)) = ge
	gf = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+88)) = gf
	base.MemoryCopy(m, a4, cq, int32(72))
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = a4
	*(*int64)(unsafe.Add(a, uint32(v))) = 4294967296
	goto z
bq:
	a3 = Fn12722(m, 72)
	a = m.M
	if a3 == 0 {
		goto bU
	}
	cn = c + 112
	Fn10559(m, cn, l2)
	a = m.M
	co = c + 40
	Fn10560(m, co, cn)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = -1
	ev = 0
	f6 = *(*int64)(unsafe.Add(a, _consts[195]))
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = f6
	f7 = *(*int64)(unsafe.Add(a, _consts[196]))
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = f7
	f8 = *(*int64)(unsafe.Add(a, _consts[197]))
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = f8
	f9 = *(*int64)(unsafe.Add(a, _consts[198]))
	*(*int64)(unsafe.Add(a, uint32(c)+80)) = f9
	ga = *(*int64)(unsafe.Add(a, _consts[199]))
	*(*int64)(unsafe.Add(a, uint32(c)+88)) = ga
	base.MemoryCopy(m, a3, co, int32(72))
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = a3
	*(*int64)(unsafe.Add(a, uint32(v))) = 4294967296
	goto z
bs:
	s = *(*int32)(unsafe.Add(a, uint32(b)+136))
	ah = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if ah == -2 {
		goto bV
	}
	eE = *(*int32)(unsafe.Add(a, uint32(b)+140))
	l = s
	n = eE
bW:
	ai = b + 48
	if n == 0 {
		goto F
	}
	cy = n + -7
	if uint32(n) < uint32(cy) {
		goto bX
	}
	bc = cy
bY:
	p = 0
bZ:
	au = int32(*(*uint8)(unsafe.Add(a, uint32(l+p))))
	av = base.I32_extend8_s(au)
	if av < 0 {
		goto b0
	}
	if ((l+3)&-4-l-p)&3 != 0 {
		goto b1
	}
	if uint32(bc) <= uint32(p) {
		aj = p
		goto G
	}
	aw = p
b2:
	cz = l + aw
	eG = *(*int32)(unsafe.Add(a, uint32(cz+4)))
	eH = *(*int32)(unsafe.Add(a, uint32(cz)))
	if (eG|eH)&-2139062144 != 0 {
		aj = aw
		goto G
	}
	bd = aw + 8
	if uint32(bd) < uint32(bc) {
		aw = bd
		goto b2
	}
	aj = bd
G:
	if uint32(n) <= uint32(aj) {
		ak = aj
		goto m
	}
	ay = aj
b3:
	eN = int32(*(*int8)(unsafe.Add(a, uint32(l+ay))))
	if eN < 0 {
		ak = ay
		goto m
	}
	cD = ay + 1
	if n != cD {
		ay = cD
		goto b3
	}
F:
	*(*int32)(unsafe.Add(a, uint32(ai)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(ai)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(ai))) = 0
b4:
	eO = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if eO == 1 {
		goto u
	}
	eP = *(*int32)(unsafe.Add(a, uint32(b)+52))
	eQ = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn10474(m, b+168, eP, eQ)
	a = m.M
	eR = int32(*(*uint8)(unsafe.Add(a, uint32(b)+168)))
	if eR == 1 {
		goto u
	}
	eS = *(*int32)(unsafe.Add(a, uint32(b)+181))
	eT = *(*int32)(unsafe.Add(a, uint32(b)+177))
	eU = int32(*(*uint8)(unsafe.Add(a, uint32(b)+176)))
	eV = int32(*(*uint8)(unsafe.Add(a, uint32(b)+175)))
	eW = int32(*(*uint16)(unsafe.Add(a, uint32(b)+173)))
	eX = *(*int32)(unsafe.Add(a, uint32(b)+169))
	aa = eV
	ab = eT
	ac = eS
	ad = eU
	ae = eW
	af = eX
	goto t
b5:
	*(*int32)(unsafe.Add(a, uint32(f))) = -2147483642
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = ba
	goto i
H:
	base.Wasm_trap_unreachable()
	for {
	}
b6:
	Fn8633(m, 1, K)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b7:
	Fn8633(m, 4, as)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bB:
	bb = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	cw = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = cw + 1
	if cw < 0 {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = -2147483641
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = bb
	goto i
bA:
	ba = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	cv = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = cv + 1
	if 0 <= cv {
		goto b5
	}
	goto H
bz:
	ct = -1
	K = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	cu = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	eA = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if eA != ct {
		goto b8
	}
	a8 = cu
	a9 = ct
I:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = K
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = a8
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = a9
	*(*int32)(unsafe.Add(a, uint32(f))) = -2147483643
	goto i
by:
	*(*int32)(unsafe.Add(a, uint32(f))) = -2147483644
	gI = *(*float64)(unsafe.Add(a, uint32(l2)+8))
	*(*float64)(unsafe.Add(a, uint32(f)+8)) = gI
	goto i
bx:
	ey = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+12)))
	ar = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if ar != 0 {
		goto b9
	}
	a6 = 4
J:
	*(*uint8)(unsafe.Add(a, uint32(f)+12)) = uint8(ey)
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = ar
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = a6
	*(*int32)(unsafe.Add(a, uint32(f))) = ar
	goto i
bw:
	*(*int32)(unsafe.Add(a, uint32(f))) = -2147483646
	gg = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = gg
	goto i
bv:
	*(*int32)(unsafe.Add(a, uint32(f))) = -2147483647
	ex = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+4)))
	*(*uint8)(unsafe.Add(a, uint32(f)+4)) = uint8(ex)
	goto i
bt:
	cs = cr ^ -2147483648
	goto bu
b9:
	ez = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	as = ar << 2
	at = Fn12722(m, as)
	a = m.M
	if at == 0 {
		goto b7
	}
	if as == 0 {
		a6 = at
		goto J
	}
	base.MemoryCopy(m, at, ez, as)
	a6 = at
	goto J
b8:
	if K == 0 {
		a8 = 1
		a9 = 0
		goto I
	}
	a7 = Fn12722(m, K)
	a = m.M
	if a7 == 0 {
		goto b6
	}
	if K == 0 {
		goto ca
	}
	base.MemoryCopy(m, a7, cu, K)
ca:
	a8 = a7
	a9 = K
	goto I
bV:
	eF = *(*int32)(unsafe.Add(a, uint32(s)+8))
	l = s + 16
	n = eF
	goto bW
bX:
	bc = 0
	goto bY
m:
	if uint32(ak) < uint32(n) {
		p = ak
		goto bZ
	}
	goto F
b1:
	ak = p + 1
	goto m
b0:
	t = 1103806595072
	eI = int32(*(*uint8)(unsafe.Add(a, uint32(au)+uint32(_consts[183]))))
	switch eI + -2 {
	case 0:
		goto cb
	case 1:
		goto cc
	case 2:
		goto cd
	default:
		d = t
	}
a:
	*(*int64)(unsafe.Add(a, uint32(ai)+4)) = d | base.I64_extend_i32_u(p)
	*(*int32)(unsafe.Add(a, uint32(ai))) = 1
	goto b4
p:
	ak = bi + 1
	goto m
n:
	bh = p + 2
	if uint32(n) <= uint32(bh) {
		d = 0
		goto a
	}
	eM = int32(*(*int8)(unsafe.Add(a, uint32(l+bh))))
	if eM <= -65 {
		bi = bh
		goto p
	}
	d = 2203318222848
	goto a
ce:
	bf = int32(*(*int8)(unsafe.Add(a, uint32(l+cB))))
	switch au + -240 {
	case 0:
		goto cf
	default:
	case 4:
		goto cg
	}
	if 2 < uint32((av+15)&255) {
		d = t
		goto a
	}
	if bf < -64 {
		goto q
	}
	d = t
	goto a
ch:
	ax = int32(*(*int8)(unsafe.Add(a, uint32(l+cA))))
	switch au + -224 {
	case 0:
		goto ci
	default:
	case 13:
		goto cj
	}
	if uint32((av+31)&255) < 12 {
		goto ck
	}
	if av&-2 != -18 {
		d = t
		goto a
	}
	if ax < -64 {
		goto n
	}
	d = t
	goto a
cl:
	eJ = int32(*(*int8)(unsafe.Add(a, uint32(l+be))))
	if -65 < eJ {
		d = t
		goto a
	}
	bi = be
	goto p
cd:
	cB = p + 1
	if uint32(cB) < uint32(n) {
		goto ce
	}
	d = 0
	goto a
cc:
	cA = p + 1
	if uint32(cA) < uint32(n) {
		goto ch
	}
	d = 0
	goto a
cb:
	be = p + 1
	if uint32(be) < uint32(n) {
		goto cl
	}
	d = 0
	goto a
cj:
	if -97 < ax {
		d = t
		goto a
	}
	goto n
ci:
	if ax&-32 == -96 {
		goto n
	}
	d = t
	goto a
ck:
	if ax < -64 {
		goto n
	}
	d = t
	goto a
q:
	cC = p + 2
	if uint32(cC) < uint32(n) {
		goto cm
	}
	d = 0
	goto a
cg:
	if -113 < bf {
		d = t
		goto a
	}
	goto q
cf:
	if uint32((bf+112)&255) < 48 {
		goto q
	}
	d = t
	goto a
cm:
	eK = int32(*(*int8)(unsafe.Add(a, uint32(l+cC))))
	if !(eK <= -65) {
		d = 2203318222848
		goto a
	}
	bg = p + 3
	if uint32(n) <= uint32(bg) {
		d = 0
		goto a
	}
	eL = int32(*(*int8)(unsafe.Add(a, uint32(l+bg))))
	if eL < -64 {
		bi = bg
		goto p
	}
	d = 3302829850624
	goto a
cn:
	*(*int32)(unsafe.Add(a, uint32(g))) = -2147483642
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = bn
	goto g
K:
	base.Wasm_trap_unreachable()
	for {
	}
co:
	Fn8633(m, 1, L)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cp:
	Fn8633(m, 4, aA)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bg:
	bo = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	cJ = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = cJ + 1
	if cJ < 0 {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = -2147483641
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = bo
	goto g
bf:
	bn = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	cI = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = cI + 1
	if 0 <= cI {
		goto cn
	}
	goto K
be:
	cG = -1
	L = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	cH = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	e1 = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if e1 != cG {
		goto cq
	}
	bl = cH
	bm = cG
L:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = L
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = bl
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = bm
	*(*int32)(unsafe.Add(a, uint32(g))) = -2147483643
	goto g
bd:
	*(*int32)(unsafe.Add(a, uint32(g))) = -2147483644
	gJ = *(*float64)(unsafe.Add(a, uint32(l2)+8))
	*(*float64)(unsafe.Add(a, uint32(g)+8)) = gJ
	goto g
bc:
	eZ = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+12)))
	az = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if az != 0 {
		goto cr
	}
	bj = 4
M:
	*(*uint8)(unsafe.Add(a, uint32(g)+12)) = uint8(eZ)
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = az
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = bj
	*(*int32)(unsafe.Add(a, uint32(g))) = az
	goto g
bb:
	*(*int32)(unsafe.Add(a, uint32(g))) = -2147483646
	gp = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = gp
	goto g
ba:
	*(*int32)(unsafe.Add(a, uint32(g))) = -2147483647
	eY = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+4)))
	*(*uint8)(unsafe.Add(a, uint32(g)+4)) = uint8(eY)
	goto g
a8:
	cF = cE ^ -2147483648
	goto a9
cr:
	e0 = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	aA = az << 2
	aB = Fn12722(m, aA)
	a = m.M
	if aB == 0 {
		goto cp
	}
	if aA == 0 {
		bj = aB
		goto M
	}
	base.MemoryCopy(m, aB, e0, aA)
	bj = aB
	goto M
cq:
	if L == 0 {
		bl = 1
		bm = 0
		goto L
	}
	bk = Fn12722(m, L)
	a = m.M
	if bk == 0 {
		goto co
	}
	if L == 0 {
		goto cs
	}
	base.MemoryCopy(m, bk, cH, L)
cs:
	bl = bk
	bm = L
	goto L
a6:
	*(*int32)(unsafe.Add(a, uint32(aC)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(aC))) = 19765396
	cM = 0
	*(*uint8)(unsafe.Add(a, uint32(Y)+28)) = uint8(cM)
	*(*int32)(unsafe.Add(a, uint32(Y)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(Y)+20)) = aC
	*(*int32)(unsafe.Add(a, uint32(Y)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(Y)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(Y))) = uint8(cM)
	goto y
ct:
	Fn8633(m, 1, N)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a4:
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a1:
	*(*int32)(unsafe.Add(a, uint32(A)+44)) = 0
	cR = Fn3114(m, u, A+44)
	a = m.M
	if cR == 0 {
		Fn8616(m, A+8)
		a = m.M
		gv = *(*int64)(unsafe.Add(a, uint32(A)+8))
		*(*int64)(unsafe.Add(a, uint32(q)+8)) = gv
		bp = A + 16
		gw = *(*int64)(unsafe.Add(a, uint32(bp)))
		*(*int64)(unsafe.Add(a, uint32(q)+16)) = gw
		gx = *(*int64)(unsafe.Add(a, uint32(bp)+8))
		*(*int64)(unsafe.Add(a, uint32(q)+24)) = gx
		gy = *(*int64)(unsafe.Add(a, uint32(bp)+16))
		*(*int64)(unsafe.Add(a, uint32(q)+32)) = gy
		br = 1
		goto w
	}
	N = *(*int32)(unsafe.Add(a, uint32(A)+44))
	if N != 0 {
		goto cu
	}
	bq = 1
N:
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = N
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = bq
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = N
	br = 0
	goto w
cu:
	aF = Fn12722(m, N)
	a = m.M
	if aF == 0 {
		goto ct
	}
	if N == 0 {
		bq = aF
		goto N
	}
	base.MemoryCopy(m, aF, cR, N)
	bq = aF
	goto N
aZ:
	if bs == 0 {
		goto cv
	}
	cU = *(*int32)(unsafe.Add(a, uint32(Z)))
	if cU == 0 {
		goto cw
	}
	m.T0[cU].(func(*base.Module, int32))(m, bs)
	a = m.M
cw:
	e8 = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	if e8 != 0 {
		goto cx
	}
	C = z
	D = B
	E = 4
	goto c
cv:
	e9 = 0
	fa = *(*int32)(unsafe.Add(a, _consts[87]))
	if e9 < fa {
		goto cy
	}
	Fn8601(m, Z)
	a = m.M
	C = z
	D = B
	E = 4
	goto c
cx:
	Fn12726(m, bs)
	a = m.M
	C = z
	D = B
	E = 4
	goto c
cy:
	cV = *(*int32)(unsafe.Add(a, uint32(Z)))
	if !(cV <= 1073741823) {
		C = z
		D = B
		E = 4
		goto c
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = cW
	if cW != 0 {
		C = z
		D = B
		E = 4
		goto c
	}
	Fn2144(m, Z)
	a = m.M
	C = z
	D = B
	E = 4
	goto c
cz:
	*(*int32)(unsafe.Add(a, uint32(h))) = -2147483642
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = by
	goto f
O:
	base.Wasm_trap_unreachable()
	for {
	}
cA:
	Fn8633(m, 1, O)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cB:
	Fn8633(m, 4, aH)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aX:
	bz = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	c2 = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = c2 + 1
	if c2 < 0 {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = -2147483641
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = bz
	goto f
aW:
	by = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	c1 = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(by))) = c1 + 1
	if 0 <= c1 {
		goto cz
	}
	goto O
aV:
	cZ = -1
	O = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	c0 = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	fh = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if fh != cZ {
		goto cC
	}
	bw = c0
	bx = cZ
P:
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = O
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = bw
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = bx
	*(*int32)(unsafe.Add(a, uint32(h))) = -2147483643
	goto f
aU:
	*(*int32)(unsafe.Add(a, uint32(h))) = -2147483644
	gK = *(*float64)(unsafe.Add(a, uint32(l2)+8))
	*(*float64)(unsafe.Add(a, uint32(h)+8)) = gK
	goto f
aT:
	ff = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+12)))
	aG = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aG != 0 {
		goto cD
	}
	bu = 4
Q:
	*(*uint8)(unsafe.Add(a, uint32(h)+12)) = uint8(ff)
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = aG
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = bu
	*(*int32)(unsafe.Add(a, uint32(h))) = aG
	goto f
aS:
	*(*int32)(unsafe.Add(a, uint32(h))) = -2147483646
	gz = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = gz
	goto f
aR:
	*(*int32)(unsafe.Add(a, uint32(h))) = -2147483647
	fe = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+4)))
	*(*uint8)(unsafe.Add(a, uint32(h)+4)) = uint8(fe)
	goto f
aP:
	cY = cX ^ -2147483648
	goto aQ
cD:
	fg = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	aH = aG << 2
	aI = Fn12722(m, aH)
	a = m.M
	if aI == 0 {
		goto cB
	}
	if aH == 0 {
		bu = aI
		goto Q
	}
	base.MemoryCopy(m, aI, fg, aH)
	bu = aI
	goto Q
cC:
	if O == 0 {
		bw = 1
		bx = 0
		goto P
	}
	bv = Fn12722(m, O)
	a = m.M
	if bv == 0 {
		goto cA
	}
	if O == 0 {
		goto cE
	}
	base.MemoryCopy(m, bv, c0, O)
cE:
	bw = bv
	bx = O
	goto P
aJ:
	c6 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < c6 {
		F = aa
		G = ab
		R = ac
		S = ad
		T = ae
		U = af
		goto k
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = c7
	if c7 != 0 {
		F = aa
		G = ab
		R = ac
		S = ad
		T = ae
		U = af
		goto k
	}
	Fn2144(m, s)
	a = m.M
	F = aa
	G = ab
	R = ac
	S = ad
	T = ae
	U = af
	goto k
ay:
	Fn11121(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ax:
	fx = m.G0
	x = fx - 32
	m.G0 = x
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(x))) = 20089860
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = 19589428
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = b + 303
	dC = 32
	*(*int64)(unsafe.Add(a, uint32(x)+24)) = base.I64_extend_i32_u(int32(4626))<<(uint(dC)%64) | base.I64_extend_i32_u(x+8)
	*(*int64)(unsafe.Add(a, uint32(x)+16)) = base.I64_extend_i32_u(int32(4606))<<(uint(dC)%64) | base.I64_extend_i32_u(x)
	Fn8594(m, 16780435, x+16, 20089916)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cF:
	*(*int32)(unsafe.Add(a, uint32(i))) = -2147483642
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = bE
	goto e
R:
	base.Wasm_trap_unreachable()
	for {
	}
cG:
	Fn8633(m, 1, Q)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cH:
	Fn8633(m, 4, aK)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aH:
	bF = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	de = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = de + 1
	if de < 0 {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = -2147483641
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = bF
	goto e
aG:
	bE = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	dd = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = dd + 1
	if 0 <= dd {
		goto cF
	}
	goto R
aF:
	db = -1
	Q = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	dc = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	fv = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if fv != db {
		goto cI
	}
	bC = dc
	bD = db
S:
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = Q
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = bC
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = bD
	*(*int32)(unsafe.Add(a, uint32(i))) = -2147483643
	goto e
aE:
	*(*int32)(unsafe.Add(a, uint32(i))) = -2147483644
	gL = *(*float64)(unsafe.Add(a, uint32(l2)+8))
	*(*float64)(unsafe.Add(a, uint32(i)+8)) = gL
	goto e
aD:
	ft = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+12)))
	aJ = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aJ != 0 {
		goto cJ
	}
	bA = 4
T:
	*(*uint8)(unsafe.Add(a, uint32(i)+12)) = uint8(ft)
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = aJ
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = bA
	*(*int32)(unsafe.Add(a, uint32(i))) = aJ
	goto e
aC:
	*(*int32)(unsafe.Add(a, uint32(i))) = -2147483646
	gB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = gB
	goto e
aB:
	*(*int32)(unsafe.Add(a, uint32(i))) = -2147483647
	fs = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+4)))
	*(*uint8)(unsafe.Add(a, uint32(i)+4)) = uint8(fs)
	goto e
az:
	da = c9 ^ -2147483648
	goto aA
cJ:
	fu = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	aK = aJ << 2
	aL = Fn12722(m, aK)
	a = m.M
	if aL == 0 {
		goto cH
	}
	if aK == 0 {
		bA = aL
		goto T
	}
	base.MemoryCopy(m, aL, fu, aK)
	bA = aL
	goto T
cI:
	if Q == 0 {
		bC = 1
		bD = 0
		goto S
	}
	bB = Fn12722(m, Q)
	a = m.M
	if bB == 0 {
		goto cG
	}
	if Q == 0 {
		goto cK
	}
	base.MemoryCopy(m, bB, dc, Q)
cK:
	bC = bB
	bD = Q
	goto S
aI:
	dg = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < dg {
		H = ag
		I = P
		goto b
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = dh
	if dh != 0 {
		H = ag
		I = P
		goto b
	}
	Fn2144(m, s)
	a = m.M
	H = ag
	I = P
	goto b
av:
	if aT == int32(uint32(F&240)>>4) {
		goto au
	}
	bG = Fn12723(m, 72)
	a = m.M
	if bG == 0 {
		goto aj
	}
	j = b + 48
	di = *(*int32)(unsafe.Add(a, uint32(l2)))
	if di < 0 {
		goto cL
	}
	dj = 3
cM:
	switch dj {
	default:
	case 1:
		goto cN
	case 2:
		goto cO
	case 3:
		goto cP
	case 4:
		goto cQ
	case 5:
		goto cR
	case 6:
		goto cS
	case 7:
		goto cT
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = -2147483648
j:
	do = b + 168
	Fn10560(m, do, b+48)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = -1
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = 2147483751
	base.MemoryCopy(m, bG, do, int32(72))
	H = 0
	I = bG
	goto b
cU:
	*(*int32)(unsafe.Add(a, uint32(j))) = -2147483642
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = bL
	goto j
U:
	base.Wasm_trap_unreachable()
	for {
	}
cV:
	Fn8633(m, 1, V)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cW:
	Fn8633(m, 4, aN)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cT:
	bM = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	dn = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = dn + 1
	if dn < 0 {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = -2147483641
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = bM
	goto j
cS:
	bL = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	dm = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = dm + 1
	if 0 <= dm {
		goto cU
	}
	goto U
cR:
	dk = -1
	V = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	dl = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	fB = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if fB != dk {
		goto cX
	}
	bJ = dl
	bK = dk
V:
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = V
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = bJ
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = bK
	*(*int32)(unsafe.Add(a, uint32(j))) = -2147483643
	goto j
cQ:
	*(*int32)(unsafe.Add(a, uint32(j))) = -2147483644
	gM = *(*float64)(unsafe.Add(a, uint32(l2)+8))
	*(*float64)(unsafe.Add(a, uint32(j)+8)) = gM
	goto j
cP:
	fz = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+12)))
	aM = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aM != 0 {
		goto cY
	}
	bH = 4
W:
	*(*uint8)(unsafe.Add(a, uint32(j)+12)) = uint8(fz)
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = aM
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = bH
	*(*int32)(unsafe.Add(a, uint32(j))) = aM
	goto j
cO:
	*(*int32)(unsafe.Add(a, uint32(j))) = -2147483646
	gD = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = gD
	goto j
cN:
	*(*int32)(unsafe.Add(a, uint32(j))) = -2147483647
	fy = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+4)))
	*(*uint8)(unsafe.Add(a, uint32(j)+4)) = uint8(fy)
	goto j
cL:
	dj = di ^ -2147483648
	goto cM
cY:
	fA = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	aN = aM << 2
	aO = Fn12722(m, aN)
	a = m.M
	if aO == 0 {
		goto cW
	}
	if aN == 0 {
		bH = aO
		goto W
	}
	base.MemoryCopy(m, aO, fA, aN)
	bH = aO
	goto W
cX:
	if V == 0 {
		bJ = 1
		bK = 0
		goto V
	}
	bI = Fn12722(m, V)
	a = m.M
	if bI == 0 {
		goto cV
	}
	if V == 0 {
		goto cZ
	}
	base.MemoryCopy(m, bI, dl, V)
cZ:
	bJ = bI
	bK = V
	goto V
c0:
	*(*int32)(unsafe.Add(a, uint32(k))) = -2147483642
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = bS
	goto d
X:
	base.Wasm_trap_unreachable()
	for {
	}
c1:
	Fn8633(m, 1, W)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c2:
	Fn8633(m, 4, aQ)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
at:
	bT = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	dv = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = dv + 1
	if dv < 0 {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = -2147483641
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = bT
	goto d
as:
	bS = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	du = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = du + 1
	if 0 <= du {
		goto c0
	}
	goto X
ar:
	ds = -1
	W = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	dt = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	fH = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if fH != ds {
		goto c3
	}
	bQ = dt
	bR = ds
Y:
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = W
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = bQ
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = bR
	*(*int32)(unsafe.Add(a, uint32(k))) = -2147483643
	goto d
aq:
	*(*int32)(unsafe.Add(a, uint32(k))) = -2147483644
	gN = *(*float64)(unsafe.Add(a, uint32(l2)+8))
	*(*float64)(unsafe.Add(a, uint32(k)+8)) = gN
	goto d
ap:
	fF = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+12)))
	aP = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aP != 0 {
		goto c4
	}
	bO = 4
Z:
	*(*uint8)(unsafe.Add(a, uint32(k)+12)) = uint8(fF)
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = aP
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = bO
	*(*int32)(unsafe.Add(a, uint32(k))) = aP
	goto d
ao:
	*(*int32)(unsafe.Add(a, uint32(k))) = -2147483646
	gG = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = gG
	goto d
an:
	*(*int32)(unsafe.Add(a, uint32(k))) = -2147483647
	fE = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+4)))
	*(*uint8)(unsafe.Add(a, uint32(k)+4)) = uint8(fE)
	goto d
al:
	dr = dq ^ -2147483648
	goto am
c4:
	fG = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	aQ = aP << 2
	aR = Fn12722(m, aQ)
	a = m.M
	if aR == 0 {
		goto c2
	}
	if aQ == 0 {
		bO = aR
		goto Z
	}
	base.MemoryCopy(m, aR, fG, aQ)
	bO = aR
	goto Z
c3:
	if W == 0 {
		bQ = 1
		bR = 0
		goto Y
	}
	bP = Fn12722(m, W)
	a = m.M
	if bP == 0 {
		goto c1
	}
	if W == 0 {
		goto c5
	}
	base.MemoryCopy(m, bP, dt, W)
c5:
	bQ = bP
	bR = W
	goto Y
}
func Fn10760(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var cH, b, aR, aS, aT, aU, aV, cI, cJ, aW, k, c, I, cK, i, cL int32
	var cM, w, aX, J, ap, x, aq, cN, aY, K, cO, p, ar, aZ, cP, a0 int32
	var as, cQ, cR, cS, cT, cU, a1, at, a2, cV, a3, y, cW, cX, cY, a4 int32
	var cZ, c0, c1, G, a5, c2, a6, c3, a7, c4, a8, c5, a9, c6, ba, c7 int32
	var bb, c8, bc, c9, bd, au, j, da, be, z, h, db, bf, dc, L, bg int32
	var bh, bi, bj, dd, bk, av, de, df, bl, N, dg, dh, di, dj, A, bm int32
	var bn, dk, dl, dm, dn, O, bo, do, bp, e, dp, B, P, bq, Q, dq int32
	var br, bs, R, bt, aw, bu, q, S, ax, ay, bv, bw, bx, by, bz, dr int32
	var bA, T, bB, bC, ds, dt, du, bD, bE, bF, U, dv, bG, bH, bI, V int32
	var f, bJ, bK, dw, n, W, X, bL, az, dx, Y, C, aA, dy, dz, r int32
	var aB, bM, dA, bN, aC, dB, dC, dD, dE, aD, dF, bO, aE, Z, bP, aF int32
	var dG, s, bQ, bR, dH, dI, aa, dJ, dK, bS, bT, bU, dL, dM, d, bV int32
	var dN, bW, ab, dO, bX, bY, bZ, ac, g, b0, b1, dP, o, ad, ae, b2 int32
	var aG, dQ, af, D, aH, dR, dS, t, aI, b3, dT, b4, aJ, dU, dV, dW int32
	var dX, aK, dY, b5, aL, ag, b6, aM, dZ, u, b7, b8, d0, d1, ah, d2 int32
	var d3, b9, ca, cb, d4, d5, d6, cc, cd, H, d7, d8, ce, cf, v, cg int32
	var aN, d9, ea, eb, ch, ci, ec, ai, ed, aO, aj, ee, ef, eg, E, ak int32
	var cj, ck, cl, eh, ei, al, ej, cm, cn, l, co, ek, el, cp, em, en int32
	var eo, ep, eq, cq, cr, cs, ct, aP, cu, er, cv, es, et, am, eu, aQ int32
	var an, ev, ew, ex, F, ao, cw, cx, cy, ey, ez, eA, eB, cz, cA int32
	var eC, eD, eE, eF, eG, eH, eI, eJ, eK, eL, eM, eN, eO, eP, eQ, eR int64
	var eS, eT, eU, eV, eW, eX, eY, eZ, e0, e1, e2, e3, e4, e5, e6, e7 int64
	var e8, e9, fa, fb, fc, fd, fe, ff, fg, fh, fi, fj, fk, fl, fm, fn int64
	var fo, cB, fp, fq, fr, fs, ft, fu, fv, fw, fx, fy, fz, fA, fB, cC int64
	var fC, fD, fE, fF, fG, fH, fI, fJ, fK, fL, fM, fN, fO, cD, cE, cF int64
	var cG, fP, fQ, fR, fS int64
	_ = cL
	cH = m.G0
	b = cH - 336
	m.G0 = b
	aR = *(*int32)(unsafe.Add(a, uint32(l2)))
	if aR != -2 {
		goto I
	}
	aS = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	Fn9641(m, b+136, aS)
	a = m.M
	aT = *(*int32)(unsafe.Add(a, uint32(b)+144))
	aU = *(*int32)(unsafe.Add(a, uint32(b)+140))
	aV = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if aV == -1 {
		k = aS
		c = aT
		I = aU
		goto k
	}
	eC = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = eC
	eD = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = eD
	eE = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = eE
	cI = *(*int32)(unsafe.Add(a, uint32(b)+148))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = cI
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aT
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aU
	*(*int32)(unsafe.Add(a, uint32(l0))) = aV
a:
	m.G0 = b + 336
	return
k:
	cK = *(*int32)(unsafe.Add(a, uint32(l1)))
	switch cK {
	default:
	case 1:
		goto J
	case 2:
		goto K
	}
	i = b + 136
	cL = 19576960
	cM = m.G0
	w = cM - 32
	m.G0 = w
	aX = w + 16
	Fn10559(m, aX, l5)
	a = m.M
	Fn10560(m, w, aX)
	a = m.M
	if c != 0 {
		goto L
	}
	ap = 1
l:
	x = Fn12722(m, 48)
	a = m.M
	if x == 0 {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = ap
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(x))) = 0
	*(*int32)(unsafe.Add(a, uint32(i)+64)) = 1
	*(*int32)(unsafe.Add(a, uint32(i)+60)) = x
	*(*int32)(unsafe.Add(a, uint32(i)+56)) = 3
	eF = *(*int64)(unsafe.Add(a, uint32(w)))
	*(*int64)(unsafe.Add(a, uint32(i))) = eF
	eG = *(*int64)(unsafe.Add(a, uint32(w)+8))
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = eG
	eH = *(*int64)(unsafe.Add(a, _consts[200]))
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = eH
	eI = *(*int64)(unsafe.Add(a, _consts[201]))
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = eI
	eJ = *(*int64)(unsafe.Add(a, _consts[202]))
	*(*int64)(unsafe.Add(a, uint32(i)+32)) = eJ
	eK = *(*int64)(unsafe.Add(a, _consts[203]))
	*(*int64)(unsafe.Add(a, uint32(i)+40)) = eK
	eL = *(*int64)(unsafe.Add(a, _consts[204]))
	*(*int64)(unsafe.Add(a, uint32(i)+48)) = eL
	m.G0 = w + 32
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	cN = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if aq != cN {
		goto m
	}
	aY = 16
	K = l1 + aY
	cO = m.G0
	p = cO - aY
	m.G0 = p
	ar = 4
	aZ = *(*int32)(unsafe.Add(a, uint32(K)))
	cP = *(*int32)(unsafe.Add(a, uint32(K)+4))
	a0 = aZ << 1
	if uint32(ar) < uint32(a0) {
		goto N
	}
	as = ar
O:
	Fn8635(m, p+ar, aZ, cP, as, 8, 72)
	a = m.M
	cQ = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if cQ != 1 {
		goto P
	}
	cR = *(*int32)(unsafe.Add(a, uint32(p)+8))
	cS = *(*int32)(unsafe.Add(a, uint32(p)+12))
	Fn8633(m, cR, cS)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
I:
	cJ = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	aW = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	k = aW
	c = cJ
	I = aW
	goto k
K:
	at = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	a2 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if a2 == 0 {
		goto Q
	}
	Fn10592(m, b+8, a2, l3, l4, at)
	a = m.M
	cV = *(*int32)(unsafe.Add(a, uint32(b)+8))
	switch cV + 1 {
	case 0:
		goto R
	case 1:
		goto S
	default:
	}
	e7 = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = e7
	e8 = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = e8
	e9 = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = e9
	fa = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = fa
	fb = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0))) = fb
	goto a
J:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto a
M:
	Fn8633(m, 8, 48)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
T:
	Fn8633(m, 1, c)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
L:
	J = Fn12722(m, c)
	a = m.M
	if J == 0 {
		goto T
	}
	if c == 0 {
		ap = J
		goto l
	}
	base.MemoryCopy(m, J, I, c)
	ap = J
	goto l
m:
	cU = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	a1 = 72
	base.MemoryCopy(m, cU+aq*a1, b+136, a1)
	*(*int32)(unsafe.Add(a, uint32(l1)+24)) = aq + 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto a
N:
	as = a0
	goto O
P:
	cT = *(*int32)(unsafe.Add(a, uint32(p)+8))
	*(*int32)(unsafe.Add(a, uint32(K))) = as
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = cT
	m.G0 = p + 16
	goto m
c:
	bV = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if bV == 0 {
		goto U
	}
	Fn10249(m, b+8, bV, l5, at)
	a = m.M
	dN = *(*int32)(unsafe.Add(a, uint32(b)+8))
	switch dN + 1 {
	case 0:
		goto V
	case 1:
		goto W
	default:
	}
	fk = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = fk
	fl = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = fl
	fm = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = fm
	fn = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = fn
	fo = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0))) = fo
	if d == 0 {
		goto a
	}
n:
	eA = 0
	eB = *(*int32)(unsafe.Add(a, _consts[87]))
	if eA < eB {
		goto X
	}
	Fn8601(m, d)
	a = m.M
	goto a
f:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aE
	Z = b + 48
	bP = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	aF = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	dG = base.I32_div_u_s(bP-aF, int32(72))
	if bP == aF {
		goto Y
	}
	s = aF
	bQ = dG
Z:
	Fn9357(m, s+16)
	a = m.M
	bR = s + 56
	dH = *(*int32)(unsafe.Add(a, uint32(bR)))
	if dH == -1 {
		goto aa
	}
	Fn9358(m, bR)
	a = m.M
aa:
	dI = *(*int32)(unsafe.Add(a, uint32(s)))
	if dI != -1 {
		goto ab
	}
	aa = *(*int32)(unsafe.Add(a, uint32(s+4)))
	dJ = 0
	dK = *(*int32)(unsafe.Add(a, _consts[87]))
	if dJ < dK {
		goto ac
	}
	Fn8601(m, aa)
	a = m.M
d:
	bU = bQ + -1
	if bU != 0 {
		s = s + 72
		bQ = bU
		goto Z
	}
Y:
	dL = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	if dL == 0 {
		goto ad
	}
	dM = *(*int32)(unsafe.Add(a, uint32(Z)))
	Fn12725(m, dM)
	a = m.M
ad:
	d = 0
	goto c
ae:
	aE = f + 72
	goto f
af:
	Fn8570(m, N)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
S:
	bF = *(*int32)(unsafe.Add(a, uint32(b)+20))
	U = *(*int32)(unsafe.Add(a, uint32(b)+16))
	dv = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = dv
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = U
	bG = bF * 72
	bH = U + bG
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bH
	if bF == 0 {
		aE = U
		goto f
	}
	bI = b + 124
	V = l1 + 16
	f = U
	bJ = bG
ag:
	bK = *(*int32)(unsafe.Add(a, uint32(f+56)))
	if bK == -2 {
		goto ae
	}
	eZ = *(*int64)(unsafe.Add(a, uint32(f+60)))
	*(*int64)(unsafe.Add(a, uint32(bI))) = eZ
	dw = *(*int32)(unsafe.Add(a, uint32(f+68)))
	*(*int32)(unsafe.Add(a, uint32(bI)+8)) = dw
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bK
	e0 = *(*int64)(unsafe.Add(a, uint32(f)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = e0
	e1 = *(*int64)(unsafe.Add(a, uint32(f)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = e1
	e2 = *(*int64)(unsafe.Add(a, uint32(f)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = e2
	e3 = *(*int64)(unsafe.Add(a, uint32(f)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = e3
	e4 = *(*int64)(unsafe.Add(a, uint32(f)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = e4
	e5 = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = e5
	e6 = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = e6
	n = b + 64
	if c != 0 {
		goto ah
	}
	X = 1
o:
	bL = *(*int32)(unsafe.Add(a, uint32(n)+56))
	if bL == -1 {
		goto ai
	}
	az = *(*int32)(unsafe.Add(a, uint32(n)+64))
	if az != bL {
		goto aj
	}
	Fn10260(m, b+120)
	a = m.M
aj:
	*(*int32)(unsafe.Add(a, uint32(n)+64)) = az + 1
	dx = *(*int32)(unsafe.Add(a, uint32(n)+60))
	Y = dx + az<<4
	*(*int32)(unsafe.Add(a, uint32(Y)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(Y)+8)) = X
	*(*int32)(unsafe.Add(a, uint32(Y)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(Y))) = 0
ak:
	base.MemoryCopy(m, b+136, n, int32(72))
	aA = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	dy = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if aA != dy {
		goto p
	}
	dz = m.G0
	r = dz - 16
	m.G0 = r
	aB = 4
	bM = *(*int32)(unsafe.Add(a, uint32(V)))
	dA = *(*int32)(unsafe.Add(a, uint32(V)+4))
	bN = bM << 1
	if uint32(aB) < uint32(bN) {
		goto al
	}
	aC = aB
am:
	Fn8635(m, r+aB, bM, dA, aC, 8, 72)
	a = m.M
	dB = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if dB != 1 {
		goto an
	}
	dC = *(*int32)(unsafe.Add(a, uint32(r)+8))
	dD = *(*int32)(unsafe.Add(a, uint32(r)+12))
	Fn8633(m, dC, dD)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
R:
	z = *(*int32)(unsafe.Add(a, uint32(b)+12))
	h = *(*int32)(unsafe.Add(a, uint32(z)+4))
	db = int32(*(*uint8)(unsafe.Add(a, uint32(h)+87)))
	if db&16 != 0 {
		d = z
		goto c
	}
	bf = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bf {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = bf + 1
ao:
	dc = int32(*(*uint8)(unsafe.Add(a, uint32(h+85))))
	if dc&2 == 0 {
		goto ap
	}
	L = *(*int32)(unsafe.Add(a, uint32(h+440)))
	bg = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bg {
		bk = L
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = bg + 1
	av = L
aq:
	if av != 0 {
		goto ar
	}
	de = 0
	df = *(*int32)(unsafe.Add(a, _consts[70]))
	bl = df + 88
	N = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = de
	if N == 0 {
		goto as
	}
	dg = *(*int32)(unsafe.Add(a, uint32(N)+4))
	dh = *(*int32)(unsafe.Add(a, _consts[89]))
	if dh == 2 {
		goto at
	}
	di = 0
	dj = m.G0
	A = dj - 16
	m.G0 = A
	bm = *(*int32)(unsafe.Add(a, _consts[87]))
	*(*int32)(unsafe.Add(a, _consts[87])) = di
	bn = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = bn
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = bm
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = b + 335
	dk = *(*int32)(unsafe.Add(a, _consts[89]))
	if dk != 2 {
		goto au
	}
	Fn4273(m, bn)
	a = m.M
	dl = 0
	*(*int32)(unsafe.Add(a, _consts[87])) = bm
	dm = int32(*(*uint8)(unsafe.Add(a, _consts[88])))
	if dm == dl {
		goto r
	}
	Fn8563(m)
	a = m.M
r:
	m.G0 = A + 16
at:
	dn = *(*int32)(unsafe.Add(a, _consts[90]))
	if dg == dn {
		goto af
	}
	O = b + 296
	bo = 0
	do = m.G0
	bp = 48
	e = do - bp
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = N
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+8)) = uint8(bo)
	*(*uint8)(unsafe.Add(a, uint32(e)+36)) = uint8(bo)
	dp = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+47)) = uint8(dp)
	Fn11411(m, e+36, e+47)
	a = m.M
	eM = *(*int64)(unsafe.Add(a, uint32(e)+32))
	*(*int64)(unsafe.Add(a, uint32(O)+24)) = eM
	eN = *(*int64)(unsafe.Add(a, uint32(e)+24))
	*(*int64)(unsafe.Add(a, uint32(O)+16)) = eN
	eO = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(O)+8)) = eO
	eP = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(O))) = eP
	m.G0 = e + bp
av:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	Q = b + 296
	eQ = *(*int64)(unsafe.Add(a, uint32(Q)))
	*(*int64)(unsafe.Add(a, uint32(b)+140)) = eQ
	eR = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = eR
	eS = *(*int64)(unsafe.Add(a, uint32(Q)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+148)) = eS
	eT = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = eT
	eU = *(*int64)(unsafe.Add(a, uint32(Q)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+156)) = eU
	eV = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = eV
	eW = *(*int64)(unsafe.Add(a, uint32(Q)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+164)) = eW
	eX = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = eX
	dq = *(*int32)(unsafe.Add(a, uint32(b)+168))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = dq
	br = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < br {
		goto g
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bs
	if bs != 0 {
		goto g
	}
	Fn2144(m, h)
	a = m.M
g:
	dt = 0
	du = *(*int32)(unsafe.Add(a, _consts[87]))
	if dt < du {
		goto aw
	}
	Fn8601(m, z)
	a = m.M
	goto a
Q:
	if aR != -2 {
		goto ax
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741824 <= a3 {
		d = k
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = a3 + 1
	d = k
	goto c
ax:
	y = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(at+16))))
	if cW&255 == 0 {
		goto ay
	}
	if -1 < y {
		goto az
	}
	cX = 0
	cY = *(*int32)(unsafe.Add(a, _consts[67]))
	Fn4116(m, cY, 16907809)
	a = m.M
	G = cX
h:
	if G != 0 {
		d = G
		goto c
	}
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ay:
	if uint32(y+-2) < 62 {
		goto aA
	}
	a5 = Fn3049(m, k, y)
	a = m.M
	if a5 != 0 {
		be = a5
		goto s
	}
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
az:
	if k != 0 {
		a4 = 0
		cZ = Fn3050(m, k, y, 1, a4, a4)
		a = m.M
		G = cZ
		goto h
	}
	if y == 0 {
		G = 20275416
		goto h
	}
	c0 = 0
	c1 = *(*int32)(unsafe.Add(a, _consts[67]))
	Fn4116(m, c1, 16907861)
	a = m.M
	G = c0
	goto h
aB:
	d = be
	goto c
aC:
	Fn8571(m, 8, 40)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
s:
	goto aB
aA:
	c2 = 0
	a6 = *(*int32)(unsafe.Add(a, _consts[205]))
	*(*int32)(unsafe.Add(a, _consts[205])) = c2
	if a6 != 0 {
		j = a6
		goto b
	}
	c3 = 0
	a7 = *(*int32)(unsafe.Add(a, _consts[206]))
	*(*int32)(unsafe.Add(a, _consts[206])) = c3
	if a7 != 0 {
		j = a7
		goto b
	}
	c4 = 0
	a8 = *(*int32)(unsafe.Add(a, _consts[207]))
	*(*int32)(unsafe.Add(a, _consts[207])) = c4
	if a8 != 0 {
		j = a8
		goto b
	}
	c5 = 0
	a9 = *(*int32)(unsafe.Add(a, _consts[208]))
	*(*int32)(unsafe.Add(a, _consts[208])) = c5
	if a9 != 0 {
		j = a9
		goto b
	}
	c6 = 0
	ba = *(*int32)(unsafe.Add(a, _consts[209]))
	*(*int32)(unsafe.Add(a, _consts[209])) = c6
	if ba != 0 {
		j = ba
		goto b
	}
	c7 = 0
	bb = *(*int32)(unsafe.Add(a, _consts[210]))
	*(*int32)(unsafe.Add(a, _consts[210])) = c7
	if bb != 0 {
		j = bb
		goto b
	}
	c8 = 0
	bc = *(*int32)(unsafe.Add(a, _consts[211]))
	*(*int32)(unsafe.Add(a, _consts[211])) = c8
	if bc != 0 {
		j = bc
		goto b
	}
	c9 = 0
	bd = *(*int32)(unsafe.Add(a, _consts[212]))
	*(*int32)(unsafe.Add(a, _consts[212])) = c9
	if bd != 0 {
		j = bd
		goto b
	}
	au = Fn12722(m, 40)
	a = m.M
	if au == 0 {
		goto aC
	}
	Fn11346(m, au)
	a = m.M
	j = au
b:
	da = Fn11347(m, j, k, y, 0)
	a = m.M
	Fn11297(m, j)
	a = m.M
	be = da
	goto s
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = base.I64_extend_i32_u(int32(4643))<<32 | base.I64_extend_i32_u(b+64)
	R = b + 212
	bt = 16963224
	aw = b + 136
	bu = 1
	if aw&bu == 0 {
		goto aD
	}
	q = int32(uint32(aw) >> 1)
	if q == 0 {
		ax = bu
		goto t
	}
	S = Fn12722(m, q)
	a = m.M
	if S == 0 {
		goto aE
	}
	if q == 0 {
		ax = S
		goto t
	}
	base.MemoryCopy(m, S, bt, q)
	ax = S
t:
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = ax
	*(*int32)(unsafe.Add(a, uint32(R))) = q
aF:
	ay = *(*int32)(unsafe.Add(a, uint32(b)+64))
	bv = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < bv {
		goto u
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = bw
	if bw != 0 {
		goto u
	}
	Fn2144(m, ay)
	a = m.M
u:
	bx = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bx {
		goto v
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = by
	if by != 0 {
		goto v
	}
	Fn2144(m, h)
	a = m.M
v:
	bz = 12
	dr = m.G0
	bA = dr - 16
	m.G0 = bA
	T = Fn12722(m, bz)
	a = m.M
	if T != 0 {
		goto aG
	}
	Fn8571(m, 4, bz)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	av = bk
	goto aq
ap:
	bh = *(*int32)(unsafe.Add(a, uint32(h+12)))
	bi = Fn12692(m, bh, 46)
	a = m.M
	if bi != 0 {
		goto aH
	}
	bj = bh
aI:
	dd = Fn3052(m, bj)
	a = m.M
	bk = dd
	goto q
aH:
	bj = bi + 1
	goto aI
as:
	B = b + 296
	P = Fn12722(m, 8)
	a = m.M
	if P != 0 {
		goto aJ
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
au:
	Fn11406(m, A+4)
	a = m.M
	goto r
aJ:
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(P))) = 19765396
	bq = 0
	*(*uint8)(unsafe.Add(a, uint32(B)+28)) = uint8(bq)
	*(*int32)(unsafe.Add(a, uint32(B)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(B)+20)) = P
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(B)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(B))) = uint8(bq)
	goto av
aE:
	Fn8633(m, 1, q)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aD:
	Fn8591(m, R, bt, aw)
	a = m.M
	goto aF
aK:
	bB = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(bB)
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 19577000
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = T
	bC = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = bC
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(bB)
	*(*int32)(unsafe.Add(a, uint32(l0))) = bC
	ds = *(*int32)(unsafe.Add(a, uint32(b)+220))
	*(*int32)(unsafe.Add(a, uint32(T)+8)) = ds
	eY = *(*int64)(unsafe.Add(a, uint32(b)+212))
	*(*int64)(unsafe.Add(a, uint32(T))) = eY
	goto g
aG:
	m.G0 = bA + 16
	goto aK
aw:
	bD = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bD {
		goto a
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bE
	if bE != 0 {
		goto a
	}
	Fn2144(m, z)
	a = m.M
	goto a
aL:
	aE = bH
	goto f
aM:
	Fn8633(m, 8, 48)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aN:
	Fn8633(m, 1, c)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ah:
	W = Fn12722(m, c)
	a = m.M
	if W == 0 {
		goto aN
	}
	if c == 0 {
		X = W
		goto o
	}
	base.MemoryCopy(m, W, I, c)
	X = W
	goto o
ai:
	C = Fn12722(m, 48)
	a = m.M
	if C == 0 {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = X
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(C))) = 0
	*(*int32)(unsafe.Add(a, uint32(n)+64)) = 1
	*(*int32)(unsafe.Add(a, uint32(n)+60)) = C
	*(*int32)(unsafe.Add(a, uint32(n)+56)) = 3
	goto ak
p:
	aD = 72
	dF = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	base.MemoryCopy(m, dF+aA*aD, b+136, aD)
	*(*int32)(unsafe.Add(a, uint32(l1)+24)) = aA + 1
	bO = bJ + -72
	if bO != 0 {
		f = f + aD
		bJ = bO
		goto ag
	}
	goto aL
al:
	aC = bN
	goto am
an:
	dE = *(*int32)(unsafe.Add(a, uint32(r)+8))
	*(*int32)(unsafe.Add(a, uint32(V))) = aC
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = dE
	m.G0 = r + 16
	goto p
ab:
	Fn9645(m, s)
	a = m.M
	goto d
ac:
	bS = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < bS {
		goto d
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = bT
	if bT != 0 {
		goto d
	}
	Fn2144(m, aa)
	a = m.M
	goto d
aO:
	cD = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cG
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+140)) = cG
	fP = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = fP
	*(*int64)(unsafe.Add(a, uint32(b)+148)) = cF
	fQ = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = fQ
	*(*int64)(unsafe.Add(a, uint32(b)+156)) = cE
	fR = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = fR
	*(*int64)(unsafe.Add(a, uint32(b)+164)) = cD
	fS = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = fS
	ez = *(*int32)(unsafe.Add(a, uint32(b)+168))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = ez
	if d == 0 {
		goto a
	}
	goto n
w:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	cg = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aN = *(*int32)(unsafe.Add(a, uint32(cg+4)))
	d9 = int32(*(*uint8)(unsafe.Add(a, uint32(aN+87))))
	if d9&32 != 0 {
		goto aP
	}
	if aN == 20193232 {
		goto aQ
	}
	ea = Fn2627(m, aN, 20193232)
	a = m.M
	if ea == 0 {
		goto aR
	}
aQ:
	eb = *(*int32)(unsafe.Add(a, _consts[73]))
	Fn4116(m, eb, 16792923)
	a = m.M
	ai = -1
x:
	if -1 < ai {
		goto y
	}
	ed = m.G0
	aO = ed - 16
	m.G0 = aO
	aj = Fn4125(m)
	a = m.M
	if aj == 0 {
		cB = 0
		goto aS
	}
	ee = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	ef = *(*int32)(unsafe.Add(a, _consts[89]))
	if ef == 2 {
		goto aT
	}
	Fn8564(m, aO+15)
	a = m.M
aT:
	eg = *(*int32)(unsafe.Add(a, _consts[90]))
	if ee == eg {
		goto aU
	}
	Fn8565(m, b+144, aj)
	a = m.M
	cB = 1
aS:
	*(*int64)(unsafe.Add(a, uint32(b+136))) = cB
	m.G0 = aO + 16
	fp = *(*int64)(unsafe.Add(a, uint32(b)+136))
	if fp != 1 {
		goto aV
	}
	fq = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = fq
	fr = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = fr
	fs = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = fs
	ft = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ft
y:
	ck = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ck {
		goto z
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cl
	if cl != 0 {
		goto z
	}
	Fn2144(m, v)
	a = m.M
z:
	if 0 <= ai {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	fu = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+140)) = fu
	fv = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = fv
	fw = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+148)) = fw
	fx = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = fx
	fy = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+156)) = fy
	fz = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = fz
	fA = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+164)) = fA
	fB = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = fB
	eh = *(*int32)(unsafe.Add(a, uint32(b)+168))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = eh
	ei = 0
	al = *(*int32)(unsafe.Add(a, uint32(b+64)))
	ej = *(*int32)(unsafe.Add(a, _consts[87]))
	if ei < ej {
		goto aX
	}
	Fn8601(m, al)
	a = m.M
aY:
	goto a
A:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	d7 = 0
	d8 = *(*int32)(unsafe.Add(a, _consts[87]))
	if d7 < d8 {
		goto aZ
	}
	Fn8601(m, H)
	a = m.M
	goto a
V:
	cd = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if d != 0 {
		v = cd
		goto w
	}
	H = cd
	goto A
U:
	Fn10563(m, b+136, l5)
	a = m.M
	d6 = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if d6 != 0 {
		goto aO
	}
	cc = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if d == 0 {
		H = cc
		goto A
	}
	v = cc
	goto w
W:
	bW = *(*int32)(unsafe.Add(a, uint32(b)+20))
	ab = *(*int32)(unsafe.Add(a, uint32(b)+16))
	dO = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = dO
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ab
	bX = bW * 72
	bY = ab + bX
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bY
	if bW == 0 {
		aL = ab
		goto i
	}
	bZ = b + 124
	ac = l1 + 16
	g = ab
	b0 = bX
a0:
	b1 = *(*int32)(unsafe.Add(a, uint32(g+56)))
	if b1 == -2 {
		goto a1
	}
	fc = *(*int64)(unsafe.Add(a, uint32(g+60)))
	*(*int64)(unsafe.Add(a, uint32(bZ))) = fc
	dP = *(*int32)(unsafe.Add(a, uint32(g+68)))
	*(*int32)(unsafe.Add(a, uint32(bZ)+8)) = dP
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = b1
	fd = *(*int64)(unsafe.Add(a, uint32(g)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = fd
	fe = *(*int64)(unsafe.Add(a, uint32(g)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = fe
	ff = *(*int64)(unsafe.Add(a, uint32(g)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ff
	fg = *(*int64)(unsafe.Add(a, uint32(g)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = fg
	fh = *(*int64)(unsafe.Add(a, uint32(g)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = fh
	fi = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = fi
	fj = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = fj
	o = b + 64
	if c != 0 {
		goto a2
	}
	ae = 1
B:
	b2 = *(*int32)(unsafe.Add(a, uint32(o)+56))
	if b2 == -1 {
		goto a3
	}
	aG = *(*int32)(unsafe.Add(a, uint32(o)+64))
	if aG != b2 {
		goto a4
	}
	Fn10260(m, b+120)
	a = m.M
a4:
	*(*int32)(unsafe.Add(a, uint32(o)+64)) = aG + 1
	dQ = *(*int32)(unsafe.Add(a, uint32(o)+60))
	af = dQ + aG<<4
	*(*int32)(unsafe.Add(a, uint32(af)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(af)+8)) = ae
	*(*int32)(unsafe.Add(a, uint32(af)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(af))) = 0
a5:
	base.MemoryCopy(m, b+136, o, int32(72))
	aH = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	dR = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if aH != dR {
		goto C
	}
	dS = m.G0
	t = dS - 16
	m.G0 = t
	aI = 4
	b3 = *(*int32)(unsafe.Add(a, uint32(ac)))
	dT = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	b4 = b3 << 1
	if uint32(aI) < uint32(b4) {
		goto a6
	}
	aJ = aI
a7:
	Fn8635(m, t+aI, b3, dT, aJ, 8, 72)
	a = m.M
	dU = *(*int32)(unsafe.Add(a, uint32(t)+4))
	if dU != 1 {
		goto a8
	}
	dV = *(*int32)(unsafe.Add(a, uint32(t)+8))
	dW = *(*int32)(unsafe.Add(a, uint32(t)+12))
	Fn8633(m, dV, dW)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aL
	ag = b + 48
	b6 = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	aM = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	dZ = base.I32_div_u_s(b6-aM, int32(72))
	if b6 == aM {
		goto a9
	}
	u = aM
	b7 = dZ
ba:
	Fn9357(m, u+16)
	a = m.M
	b8 = u + 56
	d0 = *(*int32)(unsafe.Add(a, uint32(b8)))
	if d0 == -1 {
		goto bb
	}
	Fn9358(m, b8)
	a = m.M
bb:
	d1 = *(*int32)(unsafe.Add(a, uint32(u)))
	if d1 != -1 {
		goto bc
	}
	ah = *(*int32)(unsafe.Add(a, uint32(u+4)))
	d2 = 0
	d3 = *(*int32)(unsafe.Add(a, _consts[87]))
	if d2 < d3 {
		goto bd
	}
	Fn8601(m, ah)
	a = m.M
e:
	cb = b7 + -1
	if cb != 0 {
		u = u + 72
		b7 = cb
		goto ba
	}
a9:
	d4 = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	if d4 == 0 {
		goto be
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(ag)))
	Fn12725(m, d5)
	a = m.M
be:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	if d == 0 {
		goto a
	}
	goto n
a1:
	aL = g + 72
	goto i
bf:
	aL = bY
	goto i
bg:
	Fn8633(m, 8, 48)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bh:
	Fn8633(m, 1, c)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a2:
	ad = Fn12722(m, c)
	a = m.M
	if ad == 0 {
		goto bh
	}
	if c == 0 {
		ae = ad
		goto B
	}
	base.MemoryCopy(m, ad, I, c)
	ae = ad
	goto B
a3:
	D = Fn12722(m, 48)
	a = m.M
	if D == 0 {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = ae
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(D))) = 0
	*(*int32)(unsafe.Add(a, uint32(o)+64)) = 1
	*(*int32)(unsafe.Add(a, uint32(o)+60)) = D
	*(*int32)(unsafe.Add(a, uint32(o)+56)) = 3
	goto a5
C:
	aK = 72
	dY = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	base.MemoryCopy(m, dY+aH*aK, b+136, aK)
	*(*int32)(unsafe.Add(a, uint32(l1)+24)) = aH + 1
	b5 = b0 + -72
	if b5 != 0 {
		g = g + aK
		b0 = b5
		goto a0
	}
	goto bf
a6:
	aJ = b4
	goto a7
a8:
	dX = *(*int32)(unsafe.Add(a, uint32(t)+8))
	*(*int32)(unsafe.Add(a, uint32(ac))) = aJ
	*(*int32)(unsafe.Add(a, uint32(ac)+4)) = dX
	m.G0 = t + 16
	goto C
bc:
	Fn9645(m, u)
	a = m.M
	goto e
bd:
	b9 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < b9 {
		goto e
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = ca
	if ca != 0 {
		goto e
	}
	Fn2144(m, ah)
	a = m.M
	goto e
aZ:
	ce = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ce {
		goto a
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = cf
	if cf != 0 {
		goto a
	}
	Fn2144(m, H)
	a = m.M
	goto a
aP:
	ch = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ch {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ch + 1
bi:
	ci = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ci {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = ci + 1
bj:
	ec = Fn1792(m, cg, d, v)
	a = m.M
	ai = ec
	goto x
aR:
	Fn4147(m, 16960634, 2799)
	a = m.M
	ai = -1
	goto x
aU:
	Fn8570(m, aj)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aV:
	E = b + 224
	ak = Fn12722(m, 8)
	a = m.M
	if ak != 0 {
		goto bk
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bl:
	goto y
bk:
	*(*int32)(unsafe.Add(a, uint32(ak)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(ak))) = 19765396
	cj = 0
	*(*uint8)(unsafe.Add(a, uint32(E)+28)) = uint8(cj)
	*(*int32)(unsafe.Add(a, uint32(E)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(E)+20)) = ak
	*(*int32)(unsafe.Add(a, uint32(E)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(E)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(E))) = uint8(cj)
	goto bl
aW:
	l = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	co = *(*int32)(unsafe.Add(a, uint32(l+4)))
	if co == 20213584 {
		goto bm
	}
	ek = Fn2627(m, co, 20213584)
	a = m.M
	if ek == 0 {
		goto bn
	}
bm:
	el = Fn2470(m, l, d)
	a = m.M
	am = el
D:
	if -1 < am {
		goto E
	}
	eu = m.G0
	aQ = eu - 16
	m.G0 = aQ
	an = Fn4125(m)
	a = m.M
	if an == 0 {
		cC = 0
		goto bo
	}
	ev = *(*int32)(unsafe.Add(a, uint32(an)+4))
	ew = *(*int32)(unsafe.Add(a, _consts[89]))
	if ew == 2 {
		goto bp
	}
	Fn8564(m, aQ+15)
	a = m.M
bp:
	ex = *(*int32)(unsafe.Add(a, _consts[90]))
	if ev == ex {
		goto bq
	}
	Fn8565(m, b+144, an)
	a = m.M
	cC = 1
bo:
	*(*int64)(unsafe.Add(a, uint32(b+136))) = cC
	m.G0 = aQ + 16
	fC = *(*int64)(unsafe.Add(a, uint32(b)+136))
	if fC != 1 {
		goto br
	}
	fD = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = fD
	fE = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = fE
	fF = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = fF
	fG = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = fG
E:
	cx = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cx {
		goto F
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cy
	if cy != 0 {
		goto F
	}
	Fn2144(m, d)
	a = m.M
F:
	if -1 < am {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	fH = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+140)) = fH
	fI = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = fI
	fJ = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+148)) = fJ
	fK = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = fK
	fL = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+156)) = fL
	fM = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = fM
	fN = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+164)) = fN
	fO = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = fO
	ey = *(*int32)(unsafe.Add(a, uint32(b)+168))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = ey
	goto a
aX:
	cm = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < cm {
		goto G
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = cn
	if cn != 0 {
		goto G
	}
	Fn2144(m, al)
	a = m.M
G:
	goto aY
bn:
	cp = *(*int32)(unsafe.Add(a, uint32(l+4)))
	if cp == 20214160 {
		goto bt
	}
	em = Fn2627(m, cp, 20214160)
	a = m.M
	if em == 0 {
		goto H
	}
bt:
	en = *(*int32)(unsafe.Add(a, uint32(l)))
	if en != 1 {
		goto H
	}
	eo = *(*int32)(unsafe.Add(a, uint32(l+4)))
	if eo != 20214160 {
		goto j
	}
	ep = Fn4225(m, l)
	a = m.M
	if ep != 0 {
		goto j
	}
	eq = Fn4225(m, d)
	a = m.M
	if eq == 0 {
		goto j
	}
	cq = *(*int32)(unsafe.Add(a, _consts[77]))
	cr = *(*int32)(unsafe.Add(a, uint32(cq+3836)))
	cs = cr + 4
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	aP = l + -8
	*(*int32)(unsafe.Add(a, uint32(ct))) = aP
	cu = l + -4
	er = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = ct | er&3
	cv = cq + 3824
	es = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = es + 1
	*(*int32)(unsafe.Add(a, uint32(aP))) = cr
	*(*int32)(unsafe.Add(a, uint32(cs))) = aP
j:
	et = Fn2470(m, l, d)
	a = m.M
	am = et
	goto D
H:
	Fn4147(m, 16960608, 3121)
	a = m.M
	am = -1
	goto D
bq:
	Fn8570(m, an)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
br:
	F = b + 256
	ao = Fn12722(m, 8)
	a = m.M
	if ao != 0 {
		goto bu
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bv:
	goto E
bu:
	*(*int32)(unsafe.Add(a, uint32(ao)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(ao))) = 19765396
	cw = 0
	*(*uint8)(unsafe.Add(a, uint32(F)+28)) = uint8(cw)
	*(*int32)(unsafe.Add(a, uint32(F)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(F)+20)) = ao
	*(*int32)(unsafe.Add(a, uint32(F)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(F)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(F))) = uint8(cw)
	goto bv
bs:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto a
X:
	cz = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cz {
		goto a
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cA
	if cA != 0 {
		goto a
	}
	Fn2144(m, d)
	a = m.M
	goto a
}
func Fn11610(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var by, b, F, G, bz, ah, bA, bB, ai, aj, bC, bD, bE, bF, bG, H int32
	var ak, bH, al, bI, bJ, bK, bL, bM, bN, bO, bP, bQ, h, am, bR, k int32
	var l, n, bS, o, an, I, ao, J, j, K, ap, aq, L, ar, N, as int32
	var O, at, p, P, Q, R, S, T, au, U, av, V, aw, ax, bT, bU int32
	var ay, q, bV, r, az, bW, bX, s, aA, bY, bZ, aB, f, d, b0, aC int32
	var W, b1, b2, X, Y, b3, b4, Z, b5, aD, aE, aa, b6, b7, t, aF int32
	var b8, b9, aG, u, ca, v, aH, w, aI, cb, cc, aJ, cd, ce, cf, cg int32
	var ch, aK, e, ci, cj, ck, cl, cm, cn, co, cp, cq, cr, x, aL, cs int32
	var ct, i, ab, aM, ac, aN, aO, aP, y, aQ, cu, cv, aR, cw, z, aS int32
	var cx, aT, aU, A, aV, cy, cz, aW, cA, cB, cC, cD, aX, B, aY, ad int32
	var aZ, cE, cF, cG, cH, a0, a1, cI, cJ, a2, a3, cK, ae, cL, cM, cN int32
	var cO, cP, cQ, cR, c, a4, a5, cS, g, cT, C, a6, a7, cU, cV, cW int32
	var cX, cY, cZ, c0, c1, c2, c3, D, a8, c4, a9, ba, bb, bc, bd, be int32
	var c5, c6, c7, c8, c9, da, db, dc, dd, de, df, dg, dh, di, dj, dk int32
	var E, bf, dl, bg, bh, bi, af, bj, bk, bl, bm, bn, bo, bp, bq int32
	var br, bs, bt, bu, bv, bw, bx, dm, dn, do, dp, dq, dr, ds, dt, du int64
	var dv, dw, dx, dy, dz, dA, dB, dC, dD, ag, dE, dF, dG int64
	_ = cK
	by = m.G0
	b = by - 1840
	m.G0 = b
	if l2 != 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
a:
	m.G0 = b + 1840
	return
q:
	F = l2 << 4
	G = l1
r:
	if F == 0 {
		goto s
	}
	bz = *(*int32)(unsafe.Add(a, uint32(G+8)))
	if bz != 0 {
		F = F + -16
		G = G + 16
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto a
s:
	if l2 != 1 {
		goto t
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if ah != 1 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = -2147483648
	bA = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(bA))))
	*(*uint8)(unsafe.Add(a, uint32(l0)+4)) = uint8(bB)
	goto a
b:
	aY = 0
	base.MemoryFill(m, b+800, aY, int32(256))
	ad = aY
v:
	aZ = l1 + ad
	cE = *(*int32)(unsafe.Add(a, uint32(aZ+8)))
	if cE != 1 {
		goto f
	}
	cF = *(*int32)(unsafe.Add(a, uint32(aZ+4)))
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(cF))))
	cH = 1
	*(*uint8)(unsafe.Add(a, uint32(b+800+cG))) = uint8(cH)
	a0 = ad + 16
	if ay != a0 {
		ad = a0
		goto v
	}
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+800)))
	base.MemoryCopy(m, b+440, b+801, int32(255))
	if a1 == 2 {
		goto f
	}
	base.MemoryCopy(m, l0+5, b+440, int32(255))
	*(*uint8)(unsafe.Add(a, uint32(l0)+4)) = uint8(a1)
	*(*int32)(unsafe.Add(a, uint32(l0))) = -2147483643
	goto a
w:
	Fn11121(m, h, 1)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	bT = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+480)) = uint16(bT)
	*(*int32)(unsafe.Add(a, uint32(b)+476)) = 33685760
	bU = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+472)) = uint8(bU)
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = 4294967295
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = 4
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = 17179869184
	ay = l2 << 4
	q = l1
x:
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(b)+481)))
	if bV != 0 {
		goto h
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+448))
	if uint32(r) < 128 {
		goto y
	}
	az = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+472)) = uint8(az)
	bW = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+481)) = uint8(bW)
	*(*int32)(unsafe.Add(a, uint32(b)+448)) = az
	bX = *(*int32)(unsafe.Add(a, uint32(b)+444))
	s = bX
	aA = r
z:
	bY = *(*int32)(unsafe.Add(a, uint32(s)))
	if bY != 0 {
		bZ = *(*int32)(unsafe.Add(a, uint32(s+4)))
		Fn12726(m, bZ)
		a = m.M
	}
	aB = aA + -1
	if aB != 0 {
		s = s + 12
		aA = aB
		goto z
	}
i:
	*(*int64)(unsafe.Add(a, uint32(b)+460)) = -4294967296
h:
	u = q + 16
	if u != l1+ay {
		q = u
		goto x
	}
	Fn11040(m, b+800, b+440)
	a = m.M
	ca = *(*int32)(unsafe.Add(a, uint32(b)+800))
	if ca == -1 {
		goto A
	}
	dt = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = dt
	du = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = du
	dv = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = dv
	dw = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = dw
	dx = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = dx
	dy = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = dy
	v = *(*int32)(unsafe.Add(a, uint32(b)+444))
	aH = *(*int32)(unsafe.Add(a, uint32(b)+448))
	if aH == 0 {
		goto B
	}
	w = v
	aI = aH
C:
	cb = *(*int32)(unsafe.Add(a, uint32(w)))
	if cb != 0 {
		cc = *(*int32)(unsafe.Add(a, uint32(w+4)))
		Fn12726(m, cc)
		a = m.M
	}
	aJ = aI + -1
	if aJ != 0 {
		w = w + 12
		aI = aJ
		goto C
	}
B:
	cd = *(*int32)(unsafe.Add(a, uint32(b)+440))
	if cd != 0 {
		Fn12726(m, v)
		a = m.M
	}
	ce = *(*int32)(unsafe.Add(a, uint32(b)+452))
	if ce != 0 {
		cf = *(*int32)(unsafe.Add(a, uint32(b)+456))
		Fn12726(m, cf)
		a = m.M
	}
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = 4294967299
	cg = 258
	*(*uint16)(unsafe.Add(a, uint32(b)+408)) = uint16(cg)
	Fn11664(m, b+800, b+400, l1, l2)
	a = m.M
	ch = *(*int32)(unsafe.Add(a, uint32(b)+800))
	if ch == 1 {
		goto D
	}
	aK = b + 440
	e = b + 800 | 4
	base.MemoryCopy(m, aK, e, int32(356))
	Fn11086(m, b+1488, 2, aK)
	a = m.M
	ci = *(*int32)(unsafe.Add(a, uint32(e)))
	if ci == 0 {
		goto E
	}
	cj = *(*int32)(unsafe.Add(a, uint32(e)+4))
	Fn12725(m, cj)
	a = m.M
E:
	ck = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if ck == 0 {
		goto F
	}
	cl = *(*int32)(unsafe.Add(a, uint32(e)+16))
	Fn12725(m, cl)
	a = m.M
F:
	cm = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if cm == 0 {
		goto G
	}
	cn = *(*int32)(unsafe.Add(a, uint32(e)+28))
	Fn12725(m, cn)
	a = m.M
G:
	co = *(*int32)(unsafe.Add(a, uint32(e)+36))
	if co == 0 {
		goto H
	}
	cp = *(*int32)(unsafe.Add(a, uint32(e)+40))
	Fn12725(m, cp)
	a = m.M
H:
	cq = *(*int32)(unsafe.Add(a, uint32(e)+48))
	if cq == 0 {
		goto I
	}
	cr = *(*int32)(unsafe.Add(a, uint32(e)+52))
	Fn12725(m, cr)
	a = m.M
I:
	x = *(*int32)(unsafe.Add(a, uint32(e)+60))
	if x == 0 {
		goto j
	}
	aL = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(x))) = aL + -1
	if aL != 1 {
		goto j
	}
	cs = *(*int32)(unsafe.Add(a, uint32(e)+64))
	Fn11041(m, x, cs)
	a = m.M
j:
	ct = *(*int32)(unsafe.Add(a, uint32(b)+1488))
	if ct == 0 {
		goto J
	}
D:
	i = b + 1160
	ab = *(*int32)(unsafe.Add(a, uint32(i)+24))
	aM = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = aM + -1
	if aM != 1 {
		goto K
	}
	Fn11045(m, ab)
	a = m.M
K:
	ac = *(*int32)(unsafe.Add(a, uint32(i)+12))
	aN = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = aN + -1
	if aN != 1 {
		goto L
	}
	Fn11045(m, ac)
	a = m.M
L:
	aO = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aP = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if aP == 0 {
		goto M
	}
	y = aO
	aQ = aP
N:
	cu = *(*int32)(unsafe.Add(a, uint32(y)))
	if cu == 0 {
		goto O
	}
	cv = *(*int32)(unsafe.Add(a, uint32(y+4)))
	Fn12725(m, cv)
	a = m.M
O:
	aR = aQ + -1
	if aR != 0 {
		y = y + 12
		aQ = aR
		goto N
	}
M:
	cw = *(*int32)(unsafe.Add(a, uint32(i)))
	if cw == 0 {
		goto P
	}
	Fn12725(m, aO)
	a = m.M
P:
	z = *(*int32)(unsafe.Add(a, uint32(i)+28))
	if z == 0 {
		goto k
	}
	aS = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(z))) = aS + -1
	if aS != 1 {
		goto k
	}
	cx = *(*int32)(unsafe.Add(a, uint32(i)+32))
	Fn9793(m, z, cx)
	a = m.M
k:
	B = v
	goto b
d:
	T = S<<4 + l1 + 24
	au = Q
	U = R
Q:
	av = *(*int32)(unsafe.Add(a, uint32(T)))
	if uint32(U) < uint32(av) {
		goto R
	}
	V = av
S:
	aw = au + -1
	if aw != 0 {
		T = T + 16
		au = aw
		U = V
		goto Q
	}
	ax = V
	goto g
l:
	an = 268435455
	I = l2 + an
	ao = 3
	J = I & ao
	if uint32(ao) <= uint32(I&an+-1) {
		goto T
	}
	Q = J
	R = H
	S = 0
	goto d
c:
	Q = (l2 + -1) & 3
	R = o
	S = 0
	goto d
u:
	bQ = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	Fn11663(m, b+800, bQ, ah)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(b)+864))
	am = *(*int32)(unsafe.Add(a, uint32(b)+860))
	bR = *(*int32)(unsafe.Add(a, uint32(b)+856))
	if bR&1 == 0 {
		goto U
	}
	l = h
	n = am
e:
	br = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bx
	*(*int32)(unsafe.Add(a, uint32(l0))) = -2147483645
	*(*int64)(unsafe.Add(a, uint32(b)+804)) = bx
	dm = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = dm
	*(*int64)(unsafe.Add(a, uint32(b)+812)) = bw
	dn = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = dn
	*(*int64)(unsafe.Add(a, uint32(b)+820)) = bv
	do = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = do
	*(*int64)(unsafe.Add(a, uint32(b)+828)) = bu
	dp = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = dp
	*(*int64)(unsafe.Add(a, uint32(b)+836)) = bt
	dq = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(l0)+36)) = dq
	*(*int64)(unsafe.Add(a, uint32(b)+844)) = bs
	dr = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(l0)+44)) = dr
	*(*int64)(unsafe.Add(a, uint32(b)+852)) = br
	ds = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(l0)+52)) = ds
	bS = *(*int32)(unsafe.Add(a, uint32(b)+856))
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = bS
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = l
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = n
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = 1
	goto a
t:
	if l2 != 2 {
		goto V
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if ai != 1 {
		o = ai
		goto c
	}
	aj = 1
	bC = *(*int32)(unsafe.Add(a, uint32(l1+24)))
	if bC != aj {
		o = aj
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = -2147483647
	bD = *(*int32)(unsafe.Add(a, uint32(l1+20)))
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(bD))))
	*(*uint8)(unsafe.Add(a, uint32(l0)+5)) = uint8(bE)
	bF = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(bF))))
	*(*uint8)(unsafe.Add(a, uint32(l0)+4)) = uint8(bG)
	goto a
V:
	H = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if l2 != 3 {
		goto l
	}
	ak = 1
	if H != ak {
		goto l
	}
	bH = *(*int32)(unsafe.Add(a, uint32(l1+24)))
	if bH != 1 {
		o = ak
		goto c
	}
	al = 1
	bI = *(*int32)(unsafe.Add(a, uint32(l1+40)))
	if bI != al {
		o = al
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = -2147483646
	bJ = *(*int32)(unsafe.Add(a, uint32(l1+36)))
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(bJ))))
	*(*uint8)(unsafe.Add(a, uint32(l0+6))) = uint8(bK)
	bL = *(*int32)(unsafe.Add(a, uint32(l1+20)))
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(bL))))
	bN = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(bN))))
	bP = bM<<8 | bO
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(bP)
	goto a
U:
	if h == 0 {
		l = 0
		n = 1
		goto e
	}
	k = Fn12723(m, h)
	a = m.M
	if k == 0 {
		goto w
	}
	if h == 0 {
		l = h
		n = k
		goto e
	}
	base.MemoryCopy(m, k, am, h)
	l = h
	n = k
	goto e
T:
	j = l1 + 72
	K = H
	ap = 0
W:
	aq = *(*int32)(unsafe.Add(a, uint32(j+-48)))
	if uint32(K) < uint32(aq) {
		goto X
	}
	L = aq
Y:
	ar = *(*int32)(unsafe.Add(a, uint32(j+-32)))
	if uint32(L) < uint32(ar) {
		goto Z
	}
	N = ar
aa:
	as = *(*int32)(unsafe.Add(a, uint32(j+-16)))
	if uint32(N) < uint32(as) {
		goto ab
	}
	O = as
ac:
	at = *(*int32)(unsafe.Add(a, uint32(j)))
	if uint32(O) < uint32(at) {
		goto ad
	}
	p = at
ae:
	P = ap + 4
	if I&268435452 != P {
		j = j + 64
		K = p
		ap = P
		goto W
	}
	if J == 0 {
		ax = p
		goto g
	}
	Q = J
	R = p
	S = P
	goto d
X:
	L = K
	goto Y
Z:
	N = L
	goto aa
ab:
	O = N
	goto ac
ad:
	p = O
	goto ae
R:
	V = U
	goto S
y:
	f = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if f == 0 {
		goto af
	}
	d = b + 440
	b0 = *(*int32)(unsafe.Add(a, uint32(q)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 65536 <= uint32(aC) {
		goto ag
	}
	W = *(*int32)(unsafe.Add(a, uint32(d)+20))
	b1 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if W != b1 {
		goto ah
	}
	Fn11028(m, b+452)
	a = m.M
ah:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = W + 1
	b2 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(b2+W<<2))) = aC
	X = Fn12722(m, f)
	a = m.M
	if X == 0 {
		goto ai
	}
	if f == 0 {
		goto aj
	}
	base.MemoryCopy(m, X, b0, f)
aj:
	Y = *(*int32)(unsafe.Add(a, uint32(d)+8))
	b3 = *(*int32)(unsafe.Add(a, uint32(d)))
	if Y != b3 {
		goto ak
	}
	Fn11029(m, d)
	a = m.M
ak:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = Y + 1
	b4 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Z = b4 + Y*12
	*(*int32)(unsafe.Add(a, uint32(Z)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(Z)+4)) = X
	*(*int32)(unsafe.Add(a, uint32(Z))) = f
	b5 = *(*int32)(unsafe.Add(a, uint32(d)+28))
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = b5 + f
	aD = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if uint32(aD) < uint32(f) {
		goto al
	}
	aE = f
am:
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = aE
	goto h
af:
	aa = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+472)) = uint8(aa)
	b6 = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+481)) = uint8(b6)
	*(*int32)(unsafe.Add(a, uint32(b)+448)) = aa
	if r == aa {
		goto i
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(b)+444))
	t = b7
	aF = r
an:
	b8 = *(*int32)(unsafe.Add(a, uint32(t)))
	if b8 != 0 {
		b9 = *(*int32)(unsafe.Add(a, uint32(t+4)))
		Fn12726(m, b9)
		a = m.M
	}
	aG = aF + -1
	if aG != 0 {
		t = t + 12
		aF = aG
		goto an
	}
	goto i
ai:
	Fn8633(m, 1, f)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ag:
	Fn8672(m, 19620972, 55, 19621028)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
al:
	aE = aD
	goto am
J:
	base.MemoryCopy(m, b+52, b+1488|4, int32(348))
	dz = *(*int64)(unsafe.Add(a, uint32(b)+1164))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = dz
	dA = *(*int64)(unsafe.Add(a, uint32(b)+1172))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = dA
	dB = *(*int64)(unsafe.Add(a, uint32(b)+1180))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = dB
	dC = *(*int64)(unsafe.Add(a, uint32(b)+1188))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = dC
	dD = *(*int64)(unsafe.Add(a, uint32(b)+1196))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = dD
	cD = *(*int32)(unsafe.Add(a, uint32(b)+1204))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cD
	aX = *(*int32)(unsafe.Add(a, uint32(b)+1160))
	if aX == -1 {
		B = v
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = aX
	base.MemoryCopy(m, l0+4, b+8, int32(392))
	*(*int32)(unsafe.Add(a, uint32(l0)+396)) = ax
	goto a
A:
	aT = *(*int32)(unsafe.Add(a, uint32(b)+444))
	aU = *(*int32)(unsafe.Add(a, uint32(b)+448))
	if aU == 0 {
		goto ao
	}
	A = aT
	aV = aU
ap:
	cy = *(*int32)(unsafe.Add(a, uint32(A)))
	if cy != 0 {
		cz = *(*int32)(unsafe.Add(a, uint32(A+4)))
		Fn12726(m, cz)
		a = m.M
	}
	aW = aV + -1
	if aW != 0 {
		A = A + 12
		aV = aW
		goto ap
	}
ao:
	cA = *(*int32)(unsafe.Add(a, uint32(b)+440))
	if cA != 0 {
		Fn12726(m, aT)
		a = m.M
	}
	cB = *(*int32)(unsafe.Add(a, uint32(b)+452))
	if cB == 0 {
		B = u
		goto b
	}
	cC = *(*int32)(unsafe.Add(a, uint32(b)+456))
	Fn12726(m, cC)
	a = m.M
	B = u
	goto b
f:
	ag = 4294967299
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+404)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+428)) = ag
	cI = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+437)) = uint8(cI)
	cJ = 256
	*(*uint16)(unsafe.Add(a, uint32(b)+424)) = uint16(cJ)
	a2 = 2
	*(*int32)(unsafe.Add(a, uint32(b)+400)) = a2
	a3 = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+412)) = uint8(a3)
	cK = base.B2i32(uint32(l2) < 501)
	if uint32(l2) < 501 {
		goto aq
	}
	ae = a3
ar:
	*(*uint8)(unsafe.Add(a, uint32(b)+436)) = uint8(ae)
	Fn11664(m, b+800, b+428, l1, l2)
	a = m.M
	cL = *(*int32)(unsafe.Add(a, uint32(b)+800))
	if cL != 1 {
		goto as
	}
	cM = int32(*(*uint16)(unsafe.Add(a, uint32(b)+822)))
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(b)+821)))
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(b)+820)))
	cP = *(*int32)(unsafe.Add(a, uint32(b)+816))
	cQ = *(*int32)(unsafe.Add(a, uint32(b)+812))
	cR = *(*int32)(unsafe.Add(a, uint32(b)+808))
	bg = cP
	bh = cQ
	bi = cO
	af = cN
	bj = cR
	bk = cM
at:
	if bj != -1 {
		goto au
	}
	bl = 255
	if af&bl != bl {
		bm = bg
		bn = bh
		bo = bi
		bp = af
		bq = bk
		goto m
	}
au:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto a
aq:
	ae = a2
	goto ar
m:
	*(*uint16)(unsafe.Add(a, uint32(l0)+14)) = uint16(bq)
	*(*uint8)(unsafe.Add(a, uint32(l0)+13)) = uint8(bp)
	*(*uint8)(unsafe.Add(a, uint32(l0)+12)) = uint8(bo)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = bm
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bn
	*(*int32)(unsafe.Add(a, uint32(l0))) = -2147483642
	goto a
as:
	c = b + 800 | 4
	base.MemoryCopy(m, b+440, c, int32(356))
	if uint32(l2) < 501 {
		goto av
	}
	Fn11092(m, b+1160, c)
	a = m.M
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+1160))
	if a4 != -1 {
		goto aw
	}
	a9 = b + 1180
	ba = b + 1182
	bb = b + 1181
	bc = b + 1176
	bd = b + 1172
	be = b + 1168
ax:
	c5 = int32(*(*uint16)(unsafe.Add(a, uint32(ba))))
	c6 = int32(*(*uint8)(unsafe.Add(a, uint32(bb))))
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(a9))))
	c8 = *(*int32)(unsafe.Add(a, uint32(bc)))
	c9 = *(*int32)(unsafe.Add(a, uint32(bd)))
	da = *(*int32)(unsafe.Add(a, uint32(be)))
	db = *(*int32)(unsafe.Add(a, uint32(c)))
	if db == 0 {
		goto ay
	}
	dc = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Fn12725(m, dc)
	a = m.M
ay:
	dd = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if dd == 0 {
		goto az
	}
	de = *(*int32)(unsafe.Add(a, uint32(c)+16))
	Fn12725(m, de)
	a = m.M
az:
	df = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if df == 0 {
		goto aA
	}
	dg = *(*int32)(unsafe.Add(a, uint32(c)+28))
	Fn12725(m, dg)
	a = m.M
aA:
	dh = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if dh == 0 {
		goto aB
	}
	di = *(*int32)(unsafe.Add(a, uint32(c)+40))
	Fn12725(m, di)
	a = m.M
aB:
	dj = *(*int32)(unsafe.Add(a, uint32(c)+48))
	if dj == 0 {
		goto aC
	}
	dk = *(*int32)(unsafe.Add(a, uint32(c)+52))
	Fn12725(m, dk)
	a = m.M
aC:
	E = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if E == 0 {
		goto n
	}
	bf = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(E))) = bf + -1
	if bf != 1 {
		goto n
	}
	dl = *(*int32)(unsafe.Add(a, uint32(c)+64))
	Fn11041(m, E, dl)
	a = m.M
n:
	bg = c8
	bh = c9
	bi = c7
	af = c6
	bj = da
	bk = c5
	goto at
o:
	cU = *(*int32)(unsafe.Add(a, uint32(c)))
	if cU == 0 {
		goto aD
	}
	cV = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Fn12725(m, cV)
	a = m.M
aD:
	cW = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if cW == 0 {
		goto aE
	}
	cX = *(*int32)(unsafe.Add(a, uint32(c)+16))
	Fn12725(m, cX)
	a = m.M
aE:
	cY = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if cY == 0 {
		goto aF
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(c)+28))
	Fn12725(m, cZ)
	a = m.M
aF:
	c0 = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if c0 == 0 {
		goto aG
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(c)+40))
	Fn12725(m, c1)
	a = m.M
aG:
	c2 = *(*int32)(unsafe.Add(a, uint32(c)+48))
	if c2 == 0 {
		goto aH
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(c)+52))
	Fn12725(m, c3)
	a = m.M
aH:
	D = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if D == 0 {
		goto p
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(D))) = a8 + -1
	if a8 != 1 {
		goto p
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(c)+64))
	Fn11041(m, D, c4)
	a = m.M
p:
	bm = a6
	bn = a7
	bo = ae
	bp = 0
	bq = B
	goto m
aI:
	Fn11121(m, 356, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aJ:
	Fn11121(m, 336, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aK:
	C = Fn12723(m, 356)
	a = m.M
	if C == 0 {
		goto aI
	}
	*(*int64)(unsafe.Add(a, uint32(C))) = 4294967297
	base.MemoryCopy(m, C+8, b+1488|4, int32(348))
	a6 = 19766800
	a7 = C
	goto o
aw:
	g = Fn12723(m, 336)
	a = m.M
	if g == 0 {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = a4
	*(*int64)(unsafe.Add(a, uint32(g))) = 4294967297
	dE = *(*int64)(unsafe.Add(a, uint32(b)+1164))
	*(*int64)(unsafe.Add(a, uint32(g)+12)) = dE
	dF = *(*int64)(unsafe.Add(a, uint32(b)+1172))
	*(*int64)(unsafe.Add(a, uint32(g)+20)) = dF
	dG = *(*int64)(unsafe.Add(a, uint32(b)+1180))
	*(*int64)(unsafe.Add(a, uint32(g)+28)) = dG
	cT = *(*int32)(unsafe.Add(a, uint32(b)+1188))
	*(*int32)(unsafe.Add(a, uint32(g)+36)) = cT
	base.MemoryCopy(m, g+40, b+1192, int32(296))
	a6 = 19766696
	a7 = g
	goto o
av:
	a5 = 0
	Fn11086(m, b+1488, a5, b+440)
	a = m.M
	cS = *(*int32)(unsafe.Add(a, uint32(b)+1488))
	if cS == a5 {
		goto aK
	}
	a9 = b + 1508
	ba = b + 1510
	bb = b + 1509
	bc = b + 1504
	bd = b + 1500
	be = b + 1496
	goto ax
}
