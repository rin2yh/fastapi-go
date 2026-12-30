//go:build !arm64 && !amd64

package p89

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/guest/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p88"
	"math"
	"unsafe"
)

func Fn163(m *base.Module, l0 int32) int32 {
	a := m.M
	var G, H, g, i, I, J, al, K, L, N, O, am, r, an, ao, s int32
	var ap, aq, ar, P, as, at, au, t, av, Q, aw, R, u, j, v, S int32
	var w, x, y, z, k, T, l, U, V, W, X, A, ax, ay, az, B int32
	var aA, Y, aB, Z, C, h, aa, b, aC, aD, D, aE, E, e, aF, c int32
	var ab, ac, ad, d, n, o, aG, p, aH, aI, aJ, aK, ae, aL, aM, af int32
	var aN, F, ag, q, ah, ai, aO, aP, aj, aQ, aR, aS, aT, f, ak, aU int32
	_, _, _, _, _, _ = aq, aD, aE, aF, aR, aT
	G = l0 + 88
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(G))) = H + 1
	if H == 4000 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	if g != 0 {
		goto f
	}
	Fn4734(m, 16797950, 17037819)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	r = 0
	an = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if an != 0 {
		f = r
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	s = Fn2362(m, 4)
	a = m.M
	if s != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	ap = *(*int32)(unsafe.Add(a, _consts[0]))
	aq = Fn1132(m, ap)
	a = m.M
	f = r
a:
	ak = l0 + 88
	aU = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = aU + -1
	return f
c:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	am = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4116(m, am, 16915269)
	a = m.M
	goto d
f:
	i = m.G0
	I = *(*int32)(unsafe.Add(a, uint32(g+788)))
	J = 8192
	if uint32(I+J) < uint32(i) {
		O = 0
		goto h
	}
	al = *(*int32)(unsafe.Add(a, uint32(g+792)))
	if al != 0 {
		L = 1
		N = I
		goto i
	}
	Fn3722(m, g)
	a = m.M
	K = *(*int32)(unsafe.Add(a, uint32(g+788)))
	L = base.B2i32(uint32(i) <= uint32(K+J))
	N = K
i:
	O = L & base.B2i32(uint32(N+-16384) <= uint32(i))
h:
	m.G0 = i
	if O == 0 {
		goto d
	}
	goto c
g:
	ar = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if ar != 0 {
		f = r
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	as = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if P != as {
		t = P
		goto j
	}
	at = Fn64(m, l0)
	a = m.M
	if at < 0 {
		goto k
	}
	au = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	t = au
j:
	av = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	Q = *(*int32)(unsafe.Add(a, uint32(av+t<<2)))
	aw = *(*int32)(unsafe.Add(a, uint32(Q)))
	if aw != 4 {
		R = 0
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = t + 1
	R = Q
l:
	u = R
m:
	if u != 0 {
		goto n
	}
	h = s
	aa = ao
	b = 0
o:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = aa
	aC = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if uint32(b) < 1073741825 {
		goto p
	}
	aD = Fn4137(m)
	a = m.M
	c = 0
b:
	if c == 0 {
		goto q
	}
	if b < 1 {
		goto e
	}
	ab = b & 3
	if uint32(b) < 4 {
		ag = 0
		goto r
	}
	ac = 0
	ad = ac
	d = ac
s:
	n = 4
	o = c + n
	aG = *(*int32)(unsafe.Add(a, uint32(o)))
	p = h + d
	aH = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(aG+d))) = aH
	aI = *(*int32)(unsafe.Add(a, uint32(o)))
	aJ = *(*int32)(unsafe.Add(a, uint32(p+n)))
	*(*int32)(unsafe.Add(a, uint32(aI+d+n))) = aJ
	aK = *(*int32)(unsafe.Add(a, uint32(o)))
	ae = 8
	aL = *(*int32)(unsafe.Add(a, uint32(p+ae)))
	*(*int32)(unsafe.Add(a, uint32(aK+d+ae))) = aL
	aM = *(*int32)(unsafe.Add(a, uint32(o)))
	af = 12
	aN = *(*int32)(unsafe.Add(a, uint32(p+af)))
	*(*int32)(unsafe.Add(a, uint32(aM+d+af))) = aN
	F = ad + n
	if b&2147483644 != F {
		ad = F
		d = d + 16
		goto s
	}
	if ab == 0 {
		goto e
	}
	ag = F
r:
	q = ag << 2
	ah = ab
t:
	ai = 4
	aO = *(*int32)(unsafe.Add(a, uint32(c+ai)))
	aP = *(*int32)(unsafe.Add(a, uint32(h+q)))
	*(*int32)(unsafe.Add(a, uint32(aO+q))) = aP
	aj = ah + -1
	if aj != 0 {
		q = q + ai
		ah = aj
		goto t
	}
e:
	Fn2365(m, h)
	a = m.M
	f = c
	goto a
q:
	Fn2365(m, h)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	aS = *(*int32)(unsafe.Add(a, _consts[0]))
	aT = Fn1132(m, aS)
	a = m.M
	f = c
	goto a
u:
	Fn2365(m, k)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	aQ = *(*int32)(unsafe.Add(a, _consts[0]))
	aR = Fn1132(m, aQ)
	a = m.M
	f = 0
	goto a
n:
	j = 0
	v = j
	S = u
	w = j
	x = j
	y = j
	z = 1
	k = s
v:
	if w == z {
		goto w
	}
	l = k
	U = z
x:
	*(*int32)(unsafe.Add(a, uint32(l+v))) = S
	V = 4
	W = 8
	X = w + 1
	A = *(*int32)(unsafe.Add(a, uint32(l0+W)))
	ax = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if A != ax {
		B = A
		goto y
	}
	ay = Fn64(m, l0)
	a = m.M
	if ay < 0 {
		goto z
	}
	az = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	B = az
y:
	aA = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	Y = *(*int32)(unsafe.Add(a, uint32(aA+B<<2)))
	aB = *(*int32)(unsafe.Add(a, uint32(Y)))
	if aB != V {
		Z = 0
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = B + 1
	Z = Y
A:
	C = Z
B:
	if C != 0 {
		v = v + V
		S = C
		w = X
		x = x + 2
		y = y + W
		z = U
		k = l
		goto v
	}
	h = l
	aa = A
	b = X
	goto o
k:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	u = 0
	goto m
w:
	T = Fn2364(m, k, y)
	a = m.M
	if T == 0 {
		goto u
	}
	l = T
	U = x
	goto x
z:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	C = 0
	goto B
p:
	if b != 0 {
		goto C
	}
	D = 0
D:
	if !(uint32(D) < 4294967284) {
		aE = Fn4137(m)
		a = m.M
		c = 0
		goto b
	}
	E = D + 12
	e = Fn4698(m, aC, E)
	a = m.M
	if e != 0 {
		goto E
	}
	aF = Fn4137(m)
	a = m.M
	c = 0
	goto b
C:
	D = b<<2 + -4
	goto D
E:
	if E == 0 {
		goto F
	}
	base.MemoryFill(m, e, int32(0), E)
F:
	*(*int32)(unsafe.Add(a, uint32(e+4))) = e + 8
	*(*int32)(unsafe.Add(a, uint32(e))) = b
	c = e
	goto b
}
func Fn251(m *base.Module, l0 int32) int32 {
	a := m.M
	var D, E, f, i, F, G, aH, H, I, J, K, aI, aJ, aK, L, N int32
	var o, g, j, O, P, aL, Q, R, S, T, aM, aN, p, aO, aP, aQ int32
	var aR, U, aS, V, aT, W, aU, aV, aW, q, aX, X, aY, Y, Z, aa int32
	var ab, aZ, a0, k, a1, l, a2, a3, a4, a5, ac, ad, a6, a7, a8, ae int32
	var r, af, a9, ba, bb, s, bc, bd, be, ag, b, ah, bf, ai, aj, bg int32
	var bh, bi, t, bj, ak, bk, al, am, an, u, bl, v, ao, w, ap, aq int32
	var h, ar, bm, bn, bo, bp, bq, c, e, br, as, bs, bt, bu, at, bv int32
	var au, av, bw, aw, bx, ax, by, ay, az, bz, aA, aB, bA, aC, aD, bB int32
	var bC, x, bD, y, bE, bF, bG, bH, aE, bI, bJ, bK, bL, bM, bN, z int32
	var aF, bO, bP, bQ, A, bR, bS, d, aG, bT, n, bU, B, C int32
	D = l0 + 88
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(D))) = E + 1
	if E == 4000 {
		goto g
	}
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	if f != 0 {
		goto v
	}
	Fn4734(m, 16797950, 17037819)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	aJ = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aJ == 0 {
		goto w
	}
	aK = *(*int32)(unsafe.Add(a, uint32(l0+88)))
	ay = aK
x:
	B = 0
	C = ay
i:
	*(*int32)(unsafe.Add(a, uint32(l0+88))) = C + -1
	return B
g:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	aI = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4116(m, aI, 16915269)
	a = m.M
	goto h
v:
	i = m.G0
	F = *(*int32)(unsafe.Add(a, uint32(f+788)))
	G = 8192
	if uint32(F+G) < uint32(i) {
		K = 0
		goto y
	}
	aH = *(*int32)(unsafe.Add(a, uint32(f+792)))
	if aH != 0 {
		I = 1
		J = F
		goto z
	}
	Fn3722(m, f)
	a = m.M
	H = *(*int32)(unsafe.Add(a, uint32(f+788)))
	I = base.B2i32(uint32(i) <= uint32(H+G))
	J = H
z:
	K = I & base.B2i32(uint32(J+-16384) <= uint32(i))
y:
	m.G0 = i
	if K == 0 {
		goto h
	}
	goto g
d:
	bU = *(*int32)(unsafe.Add(a, uint32(l0+88)))
	B = n
	C = bU
	goto i
j:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = o
	bA = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bA != 0 {
		B = 0
		C = aB
		goto i
	}
	aC = l0 + 88
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = aD + 1
	if aD == 4000 {
		goto A
	}
	bB = Fn4805(m)
	a = m.M
	bC = Fn3721(m, bB, 1)
	a = m.M
	if bC == 0 {
		goto B
	}
A:
	Fn95(m, l0)
	a = m.M
B:
	x = 0
	bD = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bD != 0 {
		d = x
		goto c
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	bE = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if y != bE {
		goto k
	}
	bF = Fn64(m, l0)
	a = m.M
	if -1 < bF {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
l:
	d = 0
c:
	aG = l0 + 88
	bT = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = bT + -1
	if d != 0 {
		n = d
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = o
	n = 0
	goto d
D:
	az = l0 + 88
	bz = *(*int32)(unsafe.Add(a, uint32(az)))
	aA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = aA
	if e != 0 {
		n = e
		goto d
	}
	aB = aA
	goto j
w:
	L = l0 + 88
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(L))) = N + 1
	o = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if N == 4000 {
		goto m
	}
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	if g != 0 {
		goto E
	}
	Fn4734(m, 16797950, 17037819)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	aN = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aN != 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	aO = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if p != aO {
		goto F
	}
	aP = Fn64(m, l0)
	a = m.M
	if aP < 0 {
		goto o
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aQ != 0 {
		goto b
	}
F:
	aR = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	U = *(*int32)(unsafe.Add(a, uint32(aR+p<<2)))
	aS = *(*int32)(unsafe.Add(a, uint32(U+16)))
	V = 12
	aT = *(*int32)(unsafe.Add(a, uint32(U+V)))
	W = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	aU = *(*int32)(unsafe.Add(a, uint32(l0+V)))
	if W != aU {
		q = W
		goto G
	}
	aV = Fn64(m, l0)
	a = m.M
	if aV < 0 {
		goto H
	}
	aW = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	q = aW
G:
	aX = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	X = *(*int32)(unsafe.Add(a, uint32(aX+q<<2)))
	aY = *(*int32)(unsafe.Add(a, uint32(X)))
	if aY != 9 {
		Y = 0
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = q + 1
	Y = X
I:
	Z = Y
J:
	if Z == 0 {
		goto e
	}
	aa = l0 + 88
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = ab + 1
	if ab == 4000 {
		goto K
	}
	aZ = Fn4805(m)
	a = m.M
	a0 = Fn3721(m, aZ, 1)
	a = m.M
	if a0 == 0 {
		goto L
	}
K:
	Fn95(m, l0)
	a = m.M
L:
	k = 0
	a1 = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if a1 != 0 {
		b = k
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	a2 = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if l != a2 {
		goto p
	}
	a3 = Fn64(m, l0)
	a = m.M
	if -1 < a3 {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
q:
	b = 0
a:
	ah = l0 + 88
	bf = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = bf + -1
	if b == 0 {
		goto e
	}
	ai = Fn242(m, l0)
	a = m.M
	if ai == 0 {
		goto e
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	bg = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if aj != bg {
		t = aj
		goto N
	}
	bh = Fn64(m, l0)
	a = m.M
	if bh < 0 {
		goto O
	}
	bi = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	t = bi
N:
	bj = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	ak = *(*int32)(unsafe.Add(a, uint32(bj+t<<2)))
	bk = *(*int32)(unsafe.Add(a, uint32(ak)))
	if bk != 10 {
		al = 0
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = t + 1
	al = ak
P:
	am = al
Q:
	if am == 0 {
		goto e
	}
	an = 0
	u = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if u+-1 < an {
		h = an
		goto r
	}
	bl = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	v = u<<2 + bl + -4
	ao = u
R:
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	ap = *(*int32)(unsafe.Add(a, uint32(w)))
	if uint32(ap+-4) < 3 {
		goto S
	}
	if ap != 0 {
		h = w
		goto r
	}
S:
	aq = ao + -1
	if 0 < aq {
		v = v + -4
		ao = aq
		goto R
	}
	h = w
r:
	if h == 0 {
		goto b
	}
	ar = 20
	bm = *(*int32)(unsafe.Add(a, uint32(h+ar)))
	bn = *(*int32)(unsafe.Add(a, uint32(h+24)))
	bo = *(*int32)(unsafe.Add(a, uint32(l0+ar)))
	if b != 0 {
		goto T
	}
	bp = 0
	bq = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4116(m, bq, 16874158)
	a = m.M
	e = bp
s:
	if e == 0 {
		goto t
	}
	br = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if br != 0 {
		goto t
	}
	as = l0 + 88
	bs = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(as))) = bs + -1
	n = e
	goto d
m:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	aM = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4116(m, aM, 16915269)
	a = m.M
	goto n
E:
	j = m.G0
	O = *(*int32)(unsafe.Add(a, uint32(g+788)))
	P = 8192
	if uint32(O+P) < uint32(j) {
		T = 0
		goto U
	}
	aL = *(*int32)(unsafe.Add(a, uint32(g+792)))
	if aL != 0 {
		R = 1
		S = O
		goto V
	}
	Fn3722(m, g)
	a = m.M
	Q = *(*int32)(unsafe.Add(a, uint32(g+788)))
	R = base.B2i32(uint32(j) <= uint32(Q+P))
	S = Q
V:
	T = R & base.B2i32(uint32(S+-16384) <= uint32(j))
U:
	m.G0 = j
	if T == 0 {
		goto n
	}
	goto m
o:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = o
	by = *(*int32)(unsafe.Add(a, uint32(l0+88)))
	ay = by + -1
	goto x
t:
	av = 0
	bw = *(*int32)(unsafe.Add(a, _consts[0]))
	aw = *(*int32)(unsafe.Add(a, uint32(bw+88)))
	if aw == av {
		ax = av
		goto W
	}
	bx = *(*int32)(unsafe.Add(a, uint32(aw+4)))
	ax = bx
W:
	if ax == 0 {
		goto D
	}
	goto o
b:
	at = l0 + 88
	bv = *(*int32)(unsafe.Add(a, uint32(at)))
	au = bv + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = au
	aB = au
	goto j
e:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = p
	bt = *(*int32)(unsafe.Add(a, uint32(l0+92)))
	if bt == 0 {
		goto b
	}
	bu = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bu != 0 {
		goto b
	}
	Fn243(m, l0)
	a = m.M
	goto b
H:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	Z = 0
	goto J
p:
	a5 = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	ac = *(*int32)(unsafe.Add(a, uint32(a5+l<<2)))
	ad = 16
	a6 = *(*int32)(unsafe.Add(a, uint32(ac+ad)))
	a7 = *(*int32)(unsafe.Add(a, uint32(ac+12)))
	a8 = Fn70(m, l0, ad)
	a = m.M
	if a8 == 0 {
		goto u
	}
	ae = Fn210(m, l0)
	a = m.M
	if ae == 0 {
		goto u
	}
	r = Fn76(m, l0)
	a = m.M
	if r == 0 {
		b = k
		goto a
	}
	af = 20
	a9 = *(*int32)(unsafe.Add(a, uint32(r+af)))
	ba = *(*int32)(unsafe.Add(a, uint32(r+24)))
	bb = *(*int32)(unsafe.Add(a, uint32(l0+af)))
	s = Fn3509(m, ae, 1, a7, a6, a9, ba, bb)
	a = m.M
	if s == 0 {
		goto X
	}
	bc = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bc == 0 {
		b = s
		goto a
	}
X:
	bd = Fn4117(m)
	a = m.M
	if bd == 0 {
		b = s
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	goto q
M:
	a4 = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if a4 != 0 {
		b = k
		goto a
	}
	goto p
u:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = l
	be = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if be != 0 {
		b = k
		goto a
	}
	ag = Fn171(m, l0)
	a = m.M
	if ag != 0 {
		b = ag
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = l
	goto q
O:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	am = 0
	goto Q
T:
	c = Fn4698(m, bo, 36)
	a = m.M
	if c == 0 {
		e = 0
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 9
	*(*int32)(unsafe.Add(a, uint32(c+32))) = bn
	*(*int32)(unsafe.Add(a, uint32(c+28))) = bm
	*(*int32)(unsafe.Add(a, uint32(c+24))) = aS
	*(*int32)(unsafe.Add(a, uint32(c+20))) = aT
	*(*int32)(unsafe.Add(a, uint32(c+8))) = ai
	*(*int32)(unsafe.Add(a, uint32(c+4))) = b
	e = c
	goto s
k:
	bH = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	aE = *(*int32)(unsafe.Add(a, uint32(bH+y<<2)))
	bI = *(*int32)(unsafe.Add(a, uint32(aE+16)))
	bJ = *(*int32)(unsafe.Add(a, uint32(aE+12)))
	bK = Fn70(m, l0, 9)
	a = m.M
	if bK == 0 {
		goto f
	}
	bL = Fn307(m, l0)
	a = m.M
	bM = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bM != 0 {
		goto f
	}
	bN = Fn70(m, l0, 10)
	a = m.M
	if bN == 0 {
		goto f
	}
	z = Fn76(m, l0)
	a = m.M
	if z == 0 {
		d = x
		goto c
	}
	aF = 20
	bO = *(*int32)(unsafe.Add(a, uint32(z+aF)))
	bP = *(*int32)(unsafe.Add(a, uint32(z+24)))
	bQ = *(*int32)(unsafe.Add(a, uint32(l0+aF)))
	A = Fn3511(m, bL, 1, bJ, bI, bO, bP, bQ)
	a = m.M
	if A == 0 {
		goto Y
	}
	bR = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bR == 0 {
		d = A
		goto c
	}
Y:
	bS = Fn4117(m)
	a = m.M
	if bS == 0 {
		d = A
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	goto l
C:
	bG = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bG != 0 {
		d = x
		goto c
	}
	goto k
f:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = y
	goto l
}
func Fn332(m *base.Module, l0 int32) int32 {
	a := m.M
	var L, N, i, k, O, P, aB, Q, R, S, T, aC, v, aD, aE, w int32
	var aF, aG, aH, U, V, aI, aJ, l, aK, W, x, X, aL, aM, aN, Y int32
	var y, aO, aP, aQ, Z, aR, aS, aT, aa, z, aU, aV, b, ab, aW, n int32
	var A, ac, B, C, D, E, o, ad, p, ae, af, ag, ah, aX, ai, aj int32
	var aY, aZ, q, a0, ak, F, al, a1, a2, a3, am, G, a4, a5, a6, an int32
	var a7, a8, a9, ao, H, ba, bb, c, ap, bc, j, aq, d, bd, be, I int32
	var bf, J, g, bg, e, ar, as, at, f, r, s, bh, t, bi, bj, bk int32
	var bl, au, bm, bn, av, bo, K, aw, u, ax, ay, bp, bq, az, br, bs int32
	var bt, bu, h, aA, bv int32
	_, _, _, _, _, _ = aG, be, bf, bg, bs, bu
	L = l0 + 88
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(L))) = N + 1
	if N == 4000 {
		goto g
	}
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	if i != 0 {
		goto l
	}
	Fn4734(m, 16797950, 17037819)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	v = 0
	aD = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aD != 0 {
		h = v
		goto c
	}
	aE = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	w = Fn2362(m, 4)
	a = m.M
	if w != 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	aF = *(*int32)(unsafe.Add(a, _consts[0]))
	aG = Fn1132(m, aF)
	a = m.M
	h = v
c:
	aA = l0 + 88
	bv = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = bv + -1
	return h
g:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	aC = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4116(m, aC, 16915269)
	a = m.M
	goto h
l:
	k = m.G0
	O = *(*int32)(unsafe.Add(a, uint32(i+788)))
	P = 8192
	if uint32(O+P) < uint32(k) {
		T = 0
		goto n
	}
	aB = *(*int32)(unsafe.Add(a, uint32(i+792)))
	if aB != 0 {
		R = 1
		S = O
		goto o
	}
	Fn3722(m, i)
	a = m.M
	Q = *(*int32)(unsafe.Add(a, uint32(i+788)))
	R = base.B2i32(uint32(k) <= uint32(Q+P))
	S = Q
o:
	T = R & base.B2i32(uint32(S+-16384) <= uint32(k))
n:
	m.G0 = k
	if T == 0 {
		goto h
	}
	goto g
m:
	aH = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aH != 0 {
		h = v
		goto c
	}
	U = l0 + 88
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(U))) = V + 1
	if V == 4000 {
		goto p
	}
	aI = Fn4805(m)
	a = m.M
	aJ = Fn3721(m, aI, 1)
	a = m.M
	if aJ == 0 {
		goto q
	}
p:
	Fn95(m, l0)
	a = m.M
q:
	l = 0
	aK = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aK != 0 {
		b = l
		goto a
	}
	W = l0 + 8
	x = *(*int32)(unsafe.Add(a, uint32(W)))
	X = Fn372(m, l0)
	a = m.M
	if X == 0 {
		goto i
	}
	aL = Fn374(m, l0)
	a = m.M
	aM = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aM == 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = x
	b = l
a:
	ab = l0 + 88
	aW = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = aW + -1
	if b != 0 {
		goto s
	}
	j = w
	aq = aE
	d = 0
t:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = aq
	bd = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if uint32(d) < 1073741825 {
		goto u
	}
	be = Fn4137(m)
	a = m.M
	e = 0
d:
	if e == 0 {
		goto v
	}
	if d < 1 {
		goto j
	}
	ar = d & 3
	if uint32(d) < 4 {
		aw = 0
		goto w
	}
	as = 0
	at = as
	f = as
x:
	r = 4
	s = e + r
	bh = *(*int32)(unsafe.Add(a, uint32(s)))
	t = j + f
	bi = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(bh+f))) = bi
	bj = *(*int32)(unsafe.Add(a, uint32(s)))
	bk = *(*int32)(unsafe.Add(a, uint32(t+r)))
	*(*int32)(unsafe.Add(a, uint32(bj+f+r))) = bk
	bl = *(*int32)(unsafe.Add(a, uint32(s)))
	au = 8
	bm = *(*int32)(unsafe.Add(a, uint32(t+au)))
	*(*int32)(unsafe.Add(a, uint32(bl+f+au))) = bm
	bn = *(*int32)(unsafe.Add(a, uint32(s)))
	av = 12
	bo = *(*int32)(unsafe.Add(a, uint32(t+av)))
	*(*int32)(unsafe.Add(a, uint32(bn+f+av))) = bo
	K = at + r
	if d&2147483644 != K {
		at = K
		f = f + 16
		goto x
	}
	if ar == 0 {
		goto j
	}
	aw = K
w:
	u = aw << 2
	ax = ar
y:
	ay = 4
	bp = *(*int32)(unsafe.Add(a, uint32(e+ay)))
	bq = *(*int32)(unsafe.Add(a, uint32(j+u)))
	*(*int32)(unsafe.Add(a, uint32(bp+u))) = bq
	az = ax + -1
	if az != 0 {
		u = u + ay
		ax = az
		goto y
	}
j:
	Fn2365(m, j)
	a = m.M
	h = e
	goto c
v:
	Fn2365(m, j)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	bt = *(*int32)(unsafe.Add(a, _consts[0]))
	bu = Fn1132(m, bt)
	a = m.M
	h = e
	goto c
z:
	Fn2365(m, o)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	br = *(*int32)(unsafe.Add(a, _consts[0]))
	bs = Fn1132(m, br)
	a = m.M
	h = 0
	goto c
s:
	n = 0
	A = n
	ac = b
	B = n
	C = n
	D = n
	E = 1
	o = w
A:
	if B == E {
		goto B
	}
	p = o
	ae = E
C:
	*(*int32)(unsafe.Add(a, uint32(p+A))) = ac
	af = 8
	ag = 1
	ah = B + ag
	aX = *(*int32)(unsafe.Add(a, uint32(l0+af)))
	ai = l0 + 88
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = aj + ag
	if aj == 4000 {
		goto D
	}
	aY = Fn4805(m)
	a = m.M
	aZ = Fn3721(m, aY, 1)
	a = m.M
	if aZ == 0 {
		goto E
	}
D:
	Fn95(m, l0)
	a = m.M
E:
	q = 0
	a0 = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if a0 != 0 {
		c = q
		goto b
	}
	ak = l0 + 8
	F = *(*int32)(unsafe.Add(a, uint32(ak)))
	al = Fn372(m, l0)
	a = m.M
	if al == 0 {
		goto k
	}
	a1 = Fn374(m, l0)
	a = m.M
	a2 = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if a2 == 0 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = F
	c = q
b:
	ap = l0 + 88
	bc = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = bc + -1
	if c != 0 {
		A = A + 4
		ac = c
		B = ah
		C = C + 2
		D = D + af
		E = ae
		o = p
		goto A
	}
	j = p
	aq = aX
	d = ah
	goto t
i:
	*(*int32)(unsafe.Add(a, uint32(W))) = x
	aQ = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aQ != 0 {
		b = l
		goto a
	}
	Z = Fn372(m, l0)
	a = m.M
	if Z == 0 {
		goto e
	}
	aR = Fn374(m, l0)
	a = m.M
	aS = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aS != 0 {
		goto e
	}
	aT = Fn68(m, 1, 6, l0, 11)
	a = m.M
	if aT == 0 {
		goto e
	}
	aa = 0
	z = Fn117(m, l0, Z, aR, aa)
	a = m.M
	if z == aa {
		goto G
	}
	aU = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aU == 0 {
		b = z
		goto a
	}
G:
	aV = Fn4117(m)
	a = m.M
	if aV == 0 {
		b = z
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	b = 0
	goto a
r:
	aN = Fn70(m, l0, 12)
	a = m.M
	if aN == 0 {
		goto i
	}
	Y = 0
	y = Fn117(m, l0, X, aL, Y)
	a = m.M
	if y == Y {
		goto H
	}
	aO = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aO == 0 {
		b = y
		goto a
	}
H:
	aP = Fn4117(m)
	a = m.M
	if aP == 0 {
		b = y
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	b = 0
	goto a
e:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = x
	b = l
	goto a
B:
	ad = Fn2364(m, o, D)
	a = m.M
	if ad == 0 {
		goto z
	}
	p = ad
	ae = C
	goto C
k:
	*(*int32)(unsafe.Add(a, uint32(ak))) = F
	a6 = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if a6 != 0 {
		c = q
		goto b
	}
	an = Fn372(m, l0)
	a = m.M
	if an == 0 {
		goto f
	}
	a7 = Fn374(m, l0)
	a = m.M
	a8 = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if a8 != 0 {
		goto f
	}
	a9 = Fn68(m, 1, 6, l0, 11)
	a = m.M
	if a9 == 0 {
		goto f
	}
	ao = 0
	H = Fn117(m, l0, an, a7, ao)
	a = m.M
	if H == ao {
		goto I
	}
	ba = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if ba == 0 {
		c = H
		goto b
	}
I:
	bb = Fn4117(m)
	a = m.M
	if bb == 0 {
		c = H
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	c = 0
	goto b
F:
	a3 = Fn70(m, l0, 12)
	a = m.M
	if a3 == 0 {
		goto k
	}
	am = 0
	G = Fn117(m, l0, al, a1, am)
	a = m.M
	if G == am {
		goto J
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if a4 == 0 {
		c = G
		goto b
	}
J:
	a5 = Fn4117(m)
	a = m.M
	if a5 == 0 {
		c = G
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	c = 0
	goto b
f:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = F
	c = q
	goto b
u:
	if d != 0 {
		goto K
	}
	I = 0
L:
	if !(uint32(I) < 4294967284) {
		bf = Fn4137(m)
		a = m.M
		e = 0
		goto d
	}
	J = I + 12
	g = Fn4698(m, bd, J)
	a = m.M
	if g != 0 {
		goto M
	}
	bg = Fn4137(m)
	a = m.M
	e = 0
	goto d
K:
	I = d<<2 + -4
	goto L
M:
	if J == 0 {
		goto N
	}
	base.MemoryFill(m, g, int32(0), J)
N:
	*(*int32)(unsafe.Add(a, uint32(g+4))) = g + 8
	*(*int32)(unsafe.Add(a, uint32(g))) = d
	e = g
	goto d
}
func Fn334(m *base.Module, l0 int32) int32 {
	a := m.M
	var H, I, i, k, J, K, ar, L, N, O, P, as, t, at, au, u int32
	var av, aw, ax, Q, R, ay, az, aA, S, T, v, aB, aC, aD, aE, w int32
	var aF, aG, aH, e, U, aI, l, x, V, y, z, A, B, n, W, o int32
	var X, Y, Z, aa, aJ, ab, ac, aK, aL, aM, ad, ae, C, aN, aO, aP int32
	var aQ, D, aR, aS, aT, f, af, aU, j, ag, b, aV, aW, E, aX, F int32
	var g, aY, c, ah, ai, aj, d, p, q, aZ, r, a0, a1, a2, a3, ak int32
	var a4, a5, al, a6, G, am, s, an, ao, a7, a8, ap, a9, ba, bb, bc int32
	var h, aq, bd int32
	_, _, _, _, _, _ = aw, aW, aX, aY, ba, bc
	H = l0 + 88
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(H))) = I + 1
	if I == 4000 {
		goto g
	}
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	if i != 0 {
		goto n
	}
	Fn4734(m, 16797950, 17037819)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	t = 0
	at = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if at != 0 {
		h = t
		goto a
	}
	au = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	u = Fn2362(m, 4)
	a = m.M
	if u != 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	av = *(*int32)(unsafe.Add(a, _consts[0]))
	aw = Fn1132(m, av)
	a = m.M
	h = t
a:
	aq = l0 + 88
	bd = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = bd + -1
	return h
g:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	as = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4116(m, as, 16915269)
	a = m.M
	goto h
n:
	k = m.G0
	J = *(*int32)(unsafe.Add(a, uint32(i+788)))
	K = 8192
	if uint32(J+K) < uint32(k) {
		P = 0
		goto p
	}
	ar = *(*int32)(unsafe.Add(a, uint32(i+792)))
	if ar != 0 {
		N = 1
		O = J
		goto q
	}
	Fn3722(m, i)
	a = m.M
	L = *(*int32)(unsafe.Add(a, uint32(i+788)))
	N = base.B2i32(uint32(k) <= uint32(L+K))
	O = L
q:
	P = N & base.B2i32(uint32(O+-16384) <= uint32(k))
p:
	m.G0 = k
	if P == 0 {
		goto h
	}
	goto g
o:
	ax = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if ax != 0 {
		h = t
		goto a
	}
	Q = l0 + 88
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = R + 1
	if R == 4000 {
		goto r
	}
	ay = Fn4805(m)
	a = m.M
	az = Fn3721(m, ay, 1)
	a = m.M
	if az == 0 {
		goto s
	}
r:
	Fn95(m, l0)
	a = m.M
s:
	aA = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aA != 0 {
		goto b
	}
	S = l0 + 8
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	v = Fn372(m, l0)
	a = m.M
	if v == 0 {
		goto i
	}
	aB = Fn70(m, l0, 12)
	a = m.M
	if aB == 0 {
		goto i
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aC == 0 {
		e = v
		goto c
	}
	aD = Fn4117(m)
	a = m.M
	if aD == 0 {
		e = v
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
b:
	e = 0
c:
	U = l0 + 88
	aI = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(U))) = aI + -1
	if e != 0 {
		goto t
	}
	j = u
	ag = au
	b = 0
u:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = ag
	aV = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if uint32(b) < 1073741825 {
		goto v
	}
	aW = Fn4137(m)
	a = m.M
	c = 0
f:
	if c == 0 {
		goto w
	}
	if b < 1 {
		goto j
	}
	ah = b & 3
	if uint32(b) < 4 {
		am = 0
		goto x
	}
	ai = 0
	aj = ai
	d = ai
y:
	p = 4
	q = c + p
	aZ = *(*int32)(unsafe.Add(a, uint32(q)))
	r = j + d
	a0 = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(aZ+d))) = a0
	a1 = *(*int32)(unsafe.Add(a, uint32(q)))
	a2 = *(*int32)(unsafe.Add(a, uint32(r+p)))
	*(*int32)(unsafe.Add(a, uint32(a1+d+p))) = a2
	a3 = *(*int32)(unsafe.Add(a, uint32(q)))
	ak = 8
	a4 = *(*int32)(unsafe.Add(a, uint32(r+ak)))
	*(*int32)(unsafe.Add(a, uint32(a3+d+ak))) = a4
	a5 = *(*int32)(unsafe.Add(a, uint32(q)))
	al = 12
	a6 = *(*int32)(unsafe.Add(a, uint32(r+al)))
	*(*int32)(unsafe.Add(a, uint32(a5+d+al))) = a6
	G = aj + p
	if b&2147483644 != G {
		aj = G
		d = d + 16
		goto y
	}
	if ah == 0 {
		goto j
	}
	am = G
x:
	s = am << 2
	an = ah
z:
	ao = 4
	a7 = *(*int32)(unsafe.Add(a, uint32(c+ao)))
	a8 = *(*int32)(unsafe.Add(a, uint32(j+s)))
	*(*int32)(unsafe.Add(a, uint32(a7+s))) = a8
	ap = an + -1
	if ap != 0 {
		s = s + ao
		an = ap
		goto z
	}
j:
	Fn2365(m, j)
	a = m.M
	h = c
	goto a
w:
	Fn2365(m, j)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	bb = *(*int32)(unsafe.Add(a, _consts[0]))
	bc = Fn1132(m, bb)
	a = m.M
	h = c
	goto a
A:
	Fn2365(m, n)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	a9 = *(*int32)(unsafe.Add(a, _consts[0]))
	ba = Fn1132(m, a9)
	a = m.M
	h = 0
	goto a
t:
	l = 0
	x = l
	V = e
	y = l
	z = l
	A = l
	B = 1
	n = u
B:
	if y == B {
		goto C
	}
	o = n
	X = B
D:
	*(*int32)(unsafe.Add(a, uint32(o+x))) = V
	Y = 8
	Z = 1
	aa = y + Z
	aJ = *(*int32)(unsafe.Add(a, uint32(l0+Y)))
	ab = l0 + 88
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = ac + Z
	if ac == 4000 {
		goto E
	}
	aK = Fn4805(m)
	a = m.M
	aL = Fn3721(m, aK, 1)
	a = m.M
	if aL == 0 {
		goto F
	}
E:
	Fn95(m, l0)
	a = m.M
F:
	aM = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aM != 0 {
		goto d
	}
	ad = l0 + 8
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	C = Fn372(m, l0)
	a = m.M
	if C == 0 {
		goto k
	}
	aN = Fn70(m, l0, 12)
	a = m.M
	if aN == 0 {
		goto k
	}
	aO = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aO == 0 {
		f = C
		goto e
	}
	aP = Fn4117(m)
	a = m.M
	if aP == 0 {
		f = C
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
d:
	f = 0
e:
	af = l0 + 88
	aU = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(af))) = aU + -1
	if f != 0 {
		x = x + 4
		V = f
		y = aa
		z = z + 2
		A = A + Y
		B = X
		n = o
		goto B
	}
	j = o
	ag = aJ
	b = aa
	goto u
i:
	*(*int32)(unsafe.Add(a, uint32(S))) = T
	aE = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aE != 0 {
		goto b
	}
	w = Fn372(m, l0)
	a = m.M
	if w == 0 {
		goto l
	}
	aF = Fn68(m, 1, 6, l0, 11)
	a = m.M
	if aF == 0 {
		goto l
	}
	aG = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aG == 0 {
		e = w
		goto c
	}
	aH = Fn4117(m)
	a = m.M
	if aH == 0 {
		e = w
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	goto b
l:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = T
	goto b
C:
	W = Fn2364(m, n, A)
	a = m.M
	if W == 0 {
		goto A
	}
	o = W
	X = z
	goto D
k:
	*(*int32)(unsafe.Add(a, uint32(ad))) = ae
	aQ = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aQ != 0 {
		goto d
	}
	D = Fn372(m, l0)
	a = m.M
	if D == 0 {
		goto m
	}
	aR = Fn68(m, 1, 6, l0, 11)
	a = m.M
	if aR == 0 {
		goto m
	}
	aS = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aS == 0 {
		f = D
		goto e
	}
	aT = Fn4117(m)
	a = m.M
	if aT == 0 {
		f = D
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	goto d
m:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = ae
	goto d
v:
	if b != 0 {
		goto G
	}
	E = 0
H:
	if !(uint32(E) < 4294967284) {
		aX = Fn4137(m)
		a = m.M
		c = 0
		goto f
	}
	F = E + 12
	g = Fn4698(m, aV, F)
	a = m.M
	if g != 0 {
		goto I
	}
	aY = Fn4137(m)
	a = m.M
	c = 0
	goto f
G:
	E = b<<2 + -4
	goto H
I:
	if F == 0 {
		goto J
	}
	base.MemoryFill(m, g, int32(0), F)
J:
	*(*int32)(unsafe.Add(a, uint32(g+4))) = g + 8
	*(*int32)(unsafe.Add(a, uint32(g))) = b
	c = g
	goto f
}
func Fn340(m *base.Module, l0 int32) int32 {
	a := m.M
	var J, K, i, k, L, N, aF, O, P, Q, R, aG, t, aH, aI, u int32
	var aJ, aK, aL, S, T, aM, aN, v, aO, U, V, W, X, aP, Y, w int32
	var aQ, aR, aS, Z, aa, aT, ab, x, aU, aV, b, ac, aW, l, y, ad int32
	var z, A, B, C, n, ae, o, af, ag, ah, ai, aX, aj, ak, aY, aZ int32
	var D, a0, al, am, an, ao, a1, ap, E, a2, a3, a4, aq, ar, a5, as int32
	var F, a6, a7, c, at, a8, j, au, d, a9, ba, G, bb, H, g, bc int32
	var e, av, aw, ax, f, p, q, bd, r, be, bf, bg, bh, ay, bi, bj int32
	var az, bk, I, aA, s, aB, aC, bl, bm, aD, bn, bo, bp, bq, h, aE int32
	var br int32
	_, _, _, _, _, _ = aK, ba, bb, bc, bo, bq
	J = l0 + 88
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(J))) = K + 1
	if K == 4000 {
		goto i
	}
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	if i != 0 {
		goto l
	}
	Fn4734(m, 16797950, 17037819)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	t = 0
	aH = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aH != 0 {
		h = t
		goto c
	}
	aI = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	u = Fn2362(m, 4)
	a = m.M
	if u != 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	aJ = *(*int32)(unsafe.Add(a, _consts[0]))
	aK = Fn1132(m, aJ)
	a = m.M
	h = t
c:
	aE = l0 + 88
	br = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = br + -1
	return h
i:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	aG = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4116(m, aG, 16915269)
	a = m.M
	goto j
l:
	k = m.G0
	L = *(*int32)(unsafe.Add(a, uint32(i+788)))
	N = 8192
	if uint32(L+N) < uint32(k) {
		R = 0
		goto n
	}
	aF = *(*int32)(unsafe.Add(a, uint32(i+792)))
	if aF != 0 {
		P = 1
		Q = L
		goto o
	}
	Fn3722(m, i)
	a = m.M
	O = *(*int32)(unsafe.Add(a, uint32(i+788)))
	P = base.B2i32(uint32(k) <= uint32(O+N))
	Q = O
o:
	R = P & base.B2i32(uint32(Q+-16384) <= uint32(k))
n:
	m.G0 = k
	if R == 0 {
		goto j
	}
	goto i
m:
	aL = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aL != 0 {
		h = t
		goto c
	}
	S = l0 + 88
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(S))) = T + 1
	if T == 4000 {
		goto p
	}
	aM = Fn4805(m)
	a = m.M
	aN = Fn3721(m, aM, 1)
	a = m.M
	if aN == 0 {
		goto q
	}
p:
	Fn95(m, l0)
	a = m.M
q:
	v = 0
	aO = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aO != 0 {
		b = v
		goto a
	}
	U = l0 + 8
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	W = Fn372(m, l0)
	a = m.M
	if W == 0 {
		goto d
	}
	X = Fn374(m, l0)
	a = m.M
	if X == 0 {
		goto d
	}
	aP = Fn70(m, l0, 12)
	a = m.M
	if aP == 0 {
		goto d
	}
	Y = 0
	w = Fn117(m, l0, W, X, Y)
	a = m.M
	if w == Y {
		goto r
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aQ == 0 {
		b = w
		goto a
	}
r:
	aR = Fn4117(m)
	a = m.M
	if aR == 0 {
		b = w
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	b = 0
a:
	ac = l0 + 88
	aW = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = aW + -1
	if b != 0 {
		goto s
	}
	j = u
	au = aI
	d = 0
t:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = au
	a9 = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if uint32(d) < 1073741825 {
		goto u
	}
	ba = Fn4137(m)
	a = m.M
	e = 0
e:
	if e == 0 {
		goto v
	}
	if d < 1 {
		goto k
	}
	av = d & 3
	if uint32(d) < 4 {
		aA = 0
		goto w
	}
	aw = 0
	ax = aw
	f = aw
x:
	p = 4
	q = e + p
	bd = *(*int32)(unsafe.Add(a, uint32(q)))
	r = j + f
	be = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(bd+f))) = be
	bf = *(*int32)(unsafe.Add(a, uint32(q)))
	bg = *(*int32)(unsafe.Add(a, uint32(r+p)))
	*(*int32)(unsafe.Add(a, uint32(bf+f+p))) = bg
	bh = *(*int32)(unsafe.Add(a, uint32(q)))
	ay = 8
	bi = *(*int32)(unsafe.Add(a, uint32(r+ay)))
	*(*int32)(unsafe.Add(a, uint32(bh+f+ay))) = bi
	bj = *(*int32)(unsafe.Add(a, uint32(q)))
	az = 12
	bk = *(*int32)(unsafe.Add(a, uint32(r+az)))
	*(*int32)(unsafe.Add(a, uint32(bj+f+az))) = bk
	I = ax + p
	if d&2147483644 != I {
		ax = I
		f = f + 16
		goto x
	}
	if av == 0 {
		goto k
	}
	aA = I
w:
	s = aA << 2
	aB = av
y:
	aC = 4
	bl = *(*int32)(unsafe.Add(a, uint32(e+aC)))
	bm = *(*int32)(unsafe.Add(a, uint32(j+s)))
	*(*int32)(unsafe.Add(a, uint32(bl+s))) = bm
	aD = aB + -1
	if aD != 0 {
		s = s + aC
		aB = aD
		goto y
	}
k:
	Fn2365(m, j)
	a = m.M
	h = e
	goto c
v:
	Fn2365(m, j)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	bp = *(*int32)(unsafe.Add(a, _consts[0]))
	bq = Fn1132(m, bp)
	a = m.M
	h = e
	goto c
z:
	Fn2365(m, n)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	bn = *(*int32)(unsafe.Add(a, _consts[0]))
	bo = Fn1132(m, bn)
	a = m.M
	h = 0
	goto c
s:
	l = 0
	y = l
	ad = b
	z = l
	A = l
	B = l
	C = 1
	n = u
A:
	if z == C {
		goto B
	}
	o = n
	af = C
C:
	*(*int32)(unsafe.Add(a, uint32(o+y))) = ad
	ag = 8
	ah = 1
	ai = z + ah
	aX = *(*int32)(unsafe.Add(a, uint32(l0+ag)))
	aj = l0 + 88
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = ak + ah
	if ak == 4000 {
		goto D
	}
	aY = Fn4805(m)
	a = m.M
	aZ = Fn3721(m, aY, 1)
	a = m.M
	if aZ == 0 {
		goto E
	}
D:
	Fn95(m, l0)
	a = m.M
E:
	D = 0
	a0 = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if a0 != 0 {
		c = D
		goto b
	}
	al = l0 + 8
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	an = Fn372(m, l0)
	a = m.M
	if an == 0 {
		goto f
	}
	ao = Fn374(m, l0)
	a = m.M
	if ao == 0 {
		goto f
	}
	a1 = Fn70(m, l0, 12)
	a = m.M
	if a1 == 0 {
		goto f
	}
	ap = 0
	E = Fn117(m, l0, an, ao, ap)
	a = m.M
	if E == ap {
		goto F
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if a2 == 0 {
		c = E
		goto b
	}
F:
	a3 = Fn4117(m)
	a = m.M
	if a3 == 0 {
		c = E
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	c = 0
b:
	at = l0 + 88
	a8 = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(at))) = a8 + -1
	if c != 0 {
		y = y + 4
		ad = c
		z = ai
		A = A + 2
		B = B + ag
		C = af
		n = o
		goto A
	}
	j = o
	au = aX
	d = ai
	goto t
d:
	*(*int32)(unsafe.Add(a, uint32(U))) = V
	aS = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aS != 0 {
		b = v
		goto a
	}
	Z = Fn372(m, l0)
	a = m.M
	if Z == 0 {
		goto g
	}
	aa = Fn374(m, l0)
	a = m.M
	if aa == 0 {
		goto g
	}
	aT = Fn68(m, 1, 6, l0, 11)
	a = m.M
	if aT == 0 {
		goto g
	}
	ab = 0
	x = Fn117(m, l0, Z, aa, ab)
	a = m.M
	if x == ab {
		goto G
	}
	aU = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aU == 0 {
		b = x
		goto a
	}
G:
	aV = Fn4117(m)
	a = m.M
	if aV == 0 {
		b = x
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	b = 0
	goto a
g:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = V
	b = v
	goto a
B:
	ae = Fn2364(m, n, B)
	a = m.M
	if ae == 0 {
		goto z
	}
	o = ae
	af = A
	goto C
f:
	*(*int32)(unsafe.Add(a, uint32(al))) = am
	a4 = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if a4 != 0 {
		c = D
		goto b
	}
	aq = Fn372(m, l0)
	a = m.M
	if aq == 0 {
		goto h
	}
	ar = Fn374(m, l0)
	a = m.M
	if ar == 0 {
		goto h
	}
	a5 = Fn68(m, 1, 6, l0, 11)
	a = m.M
	if a5 == 0 {
		goto h
	}
	as = 0
	F = Fn117(m, l0, aq, ar, as)
	a = m.M
	if F == as {
		goto H
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if a6 == 0 {
		c = F
		goto b
	}
H:
	a7 = Fn4117(m)
	a = m.M
	if a7 == 0 {
		c = F
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	c = 0
	goto b
h:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = am
	c = D
	goto b
u:
	if d != 0 {
		goto I
	}
	G = 0
J:
	if !(uint32(G) < 4294967284) {
		bb = Fn4137(m)
		a = m.M
		e = 0
		goto e
	}
	H = G + 12
	g = Fn4698(m, a9, H)
	a = m.M
	if g != 0 {
		goto K
	}
	bc = Fn4137(m)
	a = m.M
	e = 0
	goto e
I:
	G = d<<2 + -4
	goto J
K:
	if H == 0 {
		goto L
	}
	base.MemoryFill(m, g, int32(0), H)
L:
	*(*int32)(unsafe.Add(a, uint32(g+4))) = g + 8
	*(*int32)(unsafe.Add(a, uint32(g))) = d
	e = g
	goto e
}
func Fn355(m *base.Module, l0 int32) int32 {
	a := m.M
	var F, G, g, k, H, I, an, J, K, L, N, ao, t, ap, aq, u int32
	var ar, as, at, O, P, au, av, aw, Q, ax, v, ay, az, aA, h, R int32
	var aB, l, w, S, x, y, z, A, n, T, o, U, V, W, X, aC int32
	var Y, Z, aD, aE, aF, aa, aG, B, aH, aI, aJ, i, ab, aK, j, ac int32
	var b, aL, aM, C, aN, D, e, aO, c, ad, ae, af, d, p, q, aP int32
	var r, aQ, aR, aS, aT, ag, aU, aV, ah, aW, E, ai, s, aj, ak, aX int32
	var aY, al, aZ, a0, a1, a2, f, am, a3 int32
	_, _, _, _, _, _ = as, aM, aN, aO, a0, a2
	F = l0 + 88
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(F))) = G + 1
	if G == 4000 {
		goto e
	}
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	if g != 0 {
		goto j
	}
	Fn4734(m, 16797950, 17037819)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	t = 0
	ap = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if ap != 0 {
		f = t
		goto a
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	u = Fn2362(m, 4)
	a = m.M
	if u != 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	ar = *(*int32)(unsafe.Add(a, _consts[0]))
	as = Fn1132(m, ar)
	a = m.M
	f = t
a:
	am = l0 + 88
	a3 = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(am))) = a3 + -1
	return f
e:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	ao = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4116(m, ao, 16915269)
	a = m.M
	goto f
j:
	k = m.G0
	H = *(*int32)(unsafe.Add(a, uint32(g+788)))
	I = 8192
	if uint32(H+I) < uint32(k) {
		N = 0
		goto l
	}
	an = *(*int32)(unsafe.Add(a, uint32(g+792)))
	if an != 0 {
		K = 1
		L = H
		goto m
	}
	Fn3722(m, g)
	a = m.M
	J = *(*int32)(unsafe.Add(a, uint32(g+788)))
	K = base.B2i32(uint32(k) <= uint32(J+I))
	L = J
m:
	N = K & base.B2i32(uint32(L+-16384) <= uint32(k))
l:
	m.G0 = k
	if N == 0 {
		goto f
	}
	goto e
k:
	at = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if at != 0 {
		f = t
		goto a
	}
	O = l0 + 88
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(O))) = P + 1
	if P == 4000 {
		goto n
	}
	au = Fn4805(m)
	a = m.M
	av = Fn3721(m, au, 1)
	a = m.M
	if av == 0 {
		goto o
	}
n:
	Fn95(m, l0)
	a = m.M
o:
	aw = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aw != 0 {
		h = 0
		goto b
	}
	Q = l0 + 8
	ax = *(*int32)(unsafe.Add(a, uint32(Q)))
	v = Fn191(m, l0)
	a = m.M
	if v == 0 {
		goto g
	}
	ay = Fn70(m, l0, 22)
	a = m.M
	if ay == 0 {
		goto g
	}
	az = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if az == 0 {
		h = v
		goto b
	}
	aA = Fn4117(m)
	a = m.M
	if aA == 0 {
		h = v
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
p:
	h = 0
b:
	R = l0 + 88
	aB = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(R))) = aB + -1
	if h != 0 {
		goto q
	}
	j = u
	ac = aq
	b = 0
r:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = ac
	aL = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if uint32(b) < 1073741825 {
		goto s
	}
	aM = Fn4137(m)
	a = m.M
	c = 0
c:
	if c == 0 {
		goto t
	}
	if b < 1 {
		goto h
	}
	ad = b & 3
	if uint32(b) < 4 {
		ai = 0
		goto u
	}
	ae = 0
	af = ae
	d = ae
v:
	p = 4
	q = c + p
	aP = *(*int32)(unsafe.Add(a, uint32(q)))
	r = j + d
	aQ = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(aP+d))) = aQ
	aR = *(*int32)(unsafe.Add(a, uint32(q)))
	aS = *(*int32)(unsafe.Add(a, uint32(r+p)))
	*(*int32)(unsafe.Add(a, uint32(aR+d+p))) = aS
	aT = *(*int32)(unsafe.Add(a, uint32(q)))
	ag = 8
	aU = *(*int32)(unsafe.Add(a, uint32(r+ag)))
	*(*int32)(unsafe.Add(a, uint32(aT+d+ag))) = aU
	aV = *(*int32)(unsafe.Add(a, uint32(q)))
	ah = 12
	aW = *(*int32)(unsafe.Add(a, uint32(r+ah)))
	*(*int32)(unsafe.Add(a, uint32(aV+d+ah))) = aW
	E = af + p
	if b&2147483644 != E {
		af = E
		d = d + 16
		goto v
	}
	if ad == 0 {
		goto h
	}
	ai = E
u:
	s = ai << 2
	aj = ad
w:
	ak = 4
	aX = *(*int32)(unsafe.Add(a, uint32(c+ak)))
	aY = *(*int32)(unsafe.Add(a, uint32(j+s)))
	*(*int32)(unsafe.Add(a, uint32(aX+s))) = aY
	al = aj + -1
	if al != 0 {
		s = s + ak
		aj = al
		goto w
	}
h:
	Fn2365(m, j)
	a = m.M
	f = c
	goto a
t:
	Fn2365(m, j)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	a1 = *(*int32)(unsafe.Add(a, _consts[0]))
	a2 = Fn1132(m, a1)
	a = m.M
	f = c
	goto a
x:
	Fn2365(m, n)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	aZ = *(*int32)(unsafe.Add(a, _consts[0]))
	a0 = Fn1132(m, aZ)
	a = m.M
	f = 0
	goto a
q:
	l = 0
	w = l
	S = h
	x = l
	y = l
	z = l
	A = 1
	n = u
y:
	if x == A {
		goto z
	}
	o = n
	U = A
A:
	*(*int32)(unsafe.Add(a, uint32(o+w))) = S
	V = 8
	W = 1
	X = x + W
	aC = *(*int32)(unsafe.Add(a, uint32(l0+V)))
	Y = l0 + 88
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = Z + W
	if Z == 4000 {
		goto B
	}
	aD = Fn4805(m)
	a = m.M
	aE = Fn3721(m, aD, 1)
	a = m.M
	if aE == 0 {
		goto C
	}
B:
	Fn95(m, l0)
	a = m.M
C:
	aF = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aF != 0 {
		i = 0
		goto d
	}
	aa = l0 + 8
	aG = *(*int32)(unsafe.Add(a, uint32(aa)))
	B = Fn191(m, l0)
	a = m.M
	if B == 0 {
		goto i
	}
	aH = Fn70(m, l0, 22)
	a = m.M
	if aH == 0 {
		goto i
	}
	aI = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aI == 0 {
		i = B
		goto d
	}
	aJ = Fn4117(m)
	a = m.M
	if aJ == 0 {
		i = B
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
D:
	i = 0
d:
	ab = l0 + 88
	aK = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = aK + -1
	if i != 0 {
		w = w + 4
		S = i
		x = X
		y = y + 2
		z = z + V
		A = U
		n = o
		goto y
	}
	j = o
	ac = aC
	b = X
	goto r
g:
	*(*int32)(unsafe.Add(a, uint32(Q))) = ax
	goto p
z:
	T = Fn2364(m, n, z)
	a = m.M
	if T == 0 {
		goto x
	}
	o = T
	U = y
	goto A
i:
	*(*int32)(unsafe.Add(a, uint32(aa))) = aG
	goto D
s:
	if b != 0 {
		goto E
	}
	C = 0
F:
	if !(uint32(C) < 4294967284) {
		aN = Fn4137(m)
		a = m.M
		c = 0
		goto c
	}
	D = C + 12
	e = Fn4698(m, aL, D)
	a = m.M
	if e != 0 {
		goto G
	}
	aO = Fn4137(m)
	a = m.M
	c = 0
	goto c
E:
	C = b<<2 + -4
	goto F
G:
	if D == 0 {
		goto H
	}
	base.MemoryFill(m, e, int32(0), D)
H:
	*(*int32)(unsafe.Add(a, uint32(e+4))) = e + 8
	*(*int32)(unsafe.Add(a, uint32(e))) = b
	c = e
	goto c
}
func Fn360(m *base.Module, l0 int32) int32 {
	a := m.M
	var D, E, g, i, F, G, ar, H, I, J, K, as, t, at, au, u int32
	var av, aw, ax, L, N, ay, az, aA, O, P, Q, aB, R, j, S, aC int32
	var k, v, T, w, x, y, z, l, U, n, V, W, X, Y, aD, Z int32
	var aa, aE, aF, aG, ab, ac, ad, aH, ae, o, af, aI, h, ag, b, aJ int32
	var aK, A, aL, B, e, aM, c, ah, ai, aj, d, p, q, aN, r, aO int32
	var aP, aQ, aR, ak, aS, aT, al, aU, C, am, s, an, ao, aV, aW, ap int32
	var aX, aY, aZ, a0, f, aq, a1 int32
	_, _, _, _, _, _ = aw, aK, aL, aM, aY, a0
	D = l0 + 88
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(D))) = E + 1
	if E == 4000 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	if g != 0 {
		goto j
	}
	Fn4734(m, 16797950, 17037819)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	t = 0
	at = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if at != 0 {
		f = t
		goto a
	}
	au = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	u = Fn2362(m, 4)
	a = m.M
	if u != 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	av = *(*int32)(unsafe.Add(a, _consts[0]))
	aw = Fn1132(m, av)
	a = m.M
	f = t
a:
	aq = l0 + 88
	a1 = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = a1 + -1
	return f
c:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	as = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4116(m, as, 16915269)
	a = m.M
	goto d
j:
	i = m.G0
	F = *(*int32)(unsafe.Add(a, uint32(g+788)))
	G = 8192
	if uint32(F+G) < uint32(i) {
		K = 0
		goto l
	}
	ar = *(*int32)(unsafe.Add(a, uint32(g+792)))
	if ar != 0 {
		I = 1
		J = F
		goto m
	}
	Fn3722(m, g)
	a = m.M
	H = *(*int32)(unsafe.Add(a, uint32(g+788)))
	I = base.B2i32(uint32(i) <= uint32(H+G))
	J = H
m:
	K = I & base.B2i32(uint32(J+-16384) <= uint32(i))
l:
	m.G0 = i
	if K == 0 {
		goto d
	}
	goto c
k:
	ax = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if ax != 0 {
		f = t
		goto a
	}
	L = l0 + 88
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(L))) = N + 1
	if N == 4000 {
		goto n
	}
	ay = Fn4805(m)
	a = m.M
	az = Fn3721(m, ay, 1)
	a = m.M
	if az == 0 {
		goto o
	}
n:
	Fn95(m, l0)
	a = m.M
o:
	aA = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aA != 0 {
		goto e
	}
	O = l0 + 8
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	Q = Fn70(m, l0, 23)
	a = m.M
	if Q != 0 {
		j = Q
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = P
	aB = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aB != 0 {
		goto e
	}
	R = Fn70(m, l0, 52)
	a = m.M
	if R != 0 {
		j = R
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = P
e:
	j = 0
f:
	S = l0 + 88
	aC = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(S))) = aC + -1
	if j != 0 {
		goto p
	}
	h = u
	ag = au
	b = 0
q:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = ag
	aJ = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if uint32(b) < 1073741825 {
		goto r
	}
	aK = Fn4137(m)
	a = m.M
	c = 0
b:
	if c == 0 {
		goto s
	}
	if b < 1 {
		goto g
	}
	ah = b & 3
	if uint32(b) < 4 {
		am = 0
		goto t
	}
	ai = 0
	aj = ai
	d = ai
u:
	p = 4
	q = c + p
	aN = *(*int32)(unsafe.Add(a, uint32(q)))
	r = h + d
	aO = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(aN+d))) = aO
	aP = *(*int32)(unsafe.Add(a, uint32(q)))
	aQ = *(*int32)(unsafe.Add(a, uint32(r+p)))
	*(*int32)(unsafe.Add(a, uint32(aP+d+p))) = aQ
	aR = *(*int32)(unsafe.Add(a, uint32(q)))
	ak = 8
	aS = *(*int32)(unsafe.Add(a, uint32(r+ak)))
	*(*int32)(unsafe.Add(a, uint32(aR+d+ak))) = aS
	aT = *(*int32)(unsafe.Add(a, uint32(q)))
	al = 12
	aU = *(*int32)(unsafe.Add(a, uint32(r+al)))
	*(*int32)(unsafe.Add(a, uint32(aT+d+al))) = aU
	C = aj + p
	if b&2147483644 != C {
		aj = C
		d = d + 16
		goto u
	}
	if ah == 0 {
		goto g
	}
	am = C
t:
	s = am << 2
	an = ah
v:
	ao = 4
	aV = *(*int32)(unsafe.Add(a, uint32(c+ao)))
	aW = *(*int32)(unsafe.Add(a, uint32(h+s)))
	*(*int32)(unsafe.Add(a, uint32(aV+s))) = aW
	ap = an + -1
	if ap != 0 {
		s = s + ao
		an = ap
		goto v
	}
g:
	Fn2365(m, h)
	a = m.M
	f = c
	goto a
s:
	Fn2365(m, h)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	aZ = *(*int32)(unsafe.Add(a, _consts[0]))
	a0 = Fn1132(m, aZ)
	a = m.M
	f = c
	goto a
w:
	Fn2365(m, l)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	aX = *(*int32)(unsafe.Add(a, _consts[0]))
	aY = Fn1132(m, aX)
	a = m.M
	f = 0
	goto a
p:
	k = 0
	v = k
	T = j
	w = k
	x = k
	y = k
	z = 1
	l = u
x:
	if w == z {
		goto y
	}
	n = l
	V = z
z:
	*(*int32)(unsafe.Add(a, uint32(n+v))) = T
	W = 8
	X = 1
	Y = w + X
	aD = *(*int32)(unsafe.Add(a, uint32(l0+W)))
	Z = l0 + 88
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = aa + X
	if aa == 4000 {
		goto A
	}
	aE = Fn4805(m)
	a = m.M
	aF = Fn3721(m, aE, 1)
	a = m.M
	if aF == 0 {
		goto B
	}
A:
	Fn95(m, l0)
	a = m.M
B:
	aG = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aG != 0 {
		goto h
	}
	ab = l0 + 8
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	ad = Fn70(m, l0, 23)
	a = m.M
	if ad != 0 {
		o = ad
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = ac
	aH = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aH != 0 {
		goto h
	}
	ae = Fn70(m, l0, 52)
	a = m.M
	if ae != 0 {
		o = ae
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = ac
h:
	o = 0
i:
	af = l0 + 88
	aI = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(af))) = aI + -1
	if o != 0 {
		v = v + 4
		T = o
		w = Y
		x = x + 2
		y = y + W
		z = V
		l = n
		goto x
	}
	h = n
	ag = aD
	b = Y
	goto q
y:
	U = Fn2364(m, l, y)
	a = m.M
	if U == 0 {
		goto w
	}
	n = U
	V = x
	goto z
r:
	if b != 0 {
		goto C
	}
	A = 0
D:
	if !(uint32(A) < 4294967284) {
		aL = Fn4137(m)
		a = m.M
		c = 0
		goto b
	}
	B = A + 12
	e = Fn4698(m, aJ, B)
	a = m.M
	if e != 0 {
		goto E
	}
	aM = Fn4137(m)
	a = m.M
	c = 0
	goto b
C:
	A = b<<2 + -4
	goto D
E:
	if B == 0 {
		goto F
	}
	base.MemoryFill(m, e, int32(0), B)
F:
	*(*int32)(unsafe.Add(a, uint32(e+4))) = e + 8
	*(*int32)(unsafe.Add(a, uint32(e))) = b
	c = e
	goto b
}
func Fn380(m *base.Module, l0 int32) int32 {
	a := m.M
	var J, K, i, k, L, N, az, O, P, Q, R, aA, t, aB, aC, u int32
	var aD, aE, aF, S, T, aG, aH, U, aI, V, v, W, aJ, aK, aL, aM int32
	var aN, w, aO, aP, aQ, X, aR, Y, aS, aT, aU, aV, x, aW, aX, c int32
	var Z, aY, l, y, aa, z, A, B, C, n, ab, o, ac, ad, ae, af int32
	var aZ, ag, ah, a0, a1, ai, a2, aj, D, ak, a3, a4, a5, a6, a7, E int32
	var a8, a9, ba, al, bb, am, bc, bd, be, bf, F, bg, bh, d, an, bi int32
	var j, ao, b, bj, bk, G, bl, H, g, bm, e, ap, aq, ar, f, p int32
	var q, bn, r, bo, bp, bq, br, as, bs, bt, at, bu, I, au, s, av int32
	var aw, bv, bw, ax, bx, by, bz, bA, h, ay, bB int32
	_, _, _, _, _, _ = aE, bk, bl, bm, by, bA
	J = l0 + 88
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(J))) = K + 1
	if K == 4000 {
		goto i
	}
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	if i != 0 {
		goto p
	}
	Fn4734(m, 16797950, 17037819)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	t = 0
	aB = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aB != 0 {
		h = t
		goto c
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	u = Fn2362(m, 4)
	a = m.M
	if u != 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	aD = *(*int32)(unsafe.Add(a, _consts[0]))
	aE = Fn1132(m, aD)
	a = m.M
	h = t
c:
	ay = l0 + 88
	bB = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = bB + -1
	return h
i:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	aA = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4116(m, aA, 16915269)
	a = m.M
	goto j
p:
	k = m.G0
	L = *(*int32)(unsafe.Add(a, uint32(i+788)))
	N = 8192
	if uint32(L+N) < uint32(k) {
		R = 0
		goto r
	}
	az = *(*int32)(unsafe.Add(a, uint32(i+792)))
	if az != 0 {
		P = 1
		Q = L
		goto s
	}
	Fn3722(m, i)
	a = m.M
	O = *(*int32)(unsafe.Add(a, uint32(i+788)))
	P = base.B2i32(uint32(k) <= uint32(O+N))
	Q = O
s:
	R = P & base.B2i32(uint32(Q+-16384) <= uint32(k))
r:
	m.G0 = k
	if R == 0 {
		goto j
	}
	goto i
q:
	aF = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aF != 0 {
		h = t
		goto c
	}
	S = l0 + 88
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(S))) = T + 1
	if T == 4000 {
		goto t
	}
	aG = Fn4805(m)
	a = m.M
	aH = Fn3721(m, aG, 1)
	a = m.M
	if aH == 0 {
		goto u
	}
t:
	Fn95(m, l0)
	a = m.M
u:
	U = 0
	aI = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aI != 0 {
		c = U
		goto a
	}
	V = l0 + 8
	v = *(*int32)(unsafe.Add(a, uint32(V)))
	W = Fn395(m, l0)
	a = m.M
	if W == 0 {
		goto k
	}
	aJ = Fn374(m, l0)
	a = m.M
	aK = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aK != 0 {
		goto l
	}
	aL = Fn70(m, l0, 12)
	a = m.M
	if aL == 0 {
		goto k
	}
	aM = Fn70(m, l0, 57)
	a = m.M
	aN = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aN != 0 {
		goto l
	}
	w = Fn117(m, l0, W, aJ, aM)
	a = m.M
	if w == 0 {
		goto v
	}
	aO = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aO == 0 {
		c = w
		goto a
	}
v:
	aP = Fn4117(m)
	a = m.M
	if aP == 0 {
		c = w
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
f:
	c = 0
a:
	Z = l0 + 88
	aY = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = aY + -1
	if c != 0 {
		goto w
	}
	j = u
	ao = aC
	b = 0
x:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = ao
	bj = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if uint32(b) < 1073741825 {
		goto y
	}
	bk = Fn4137(m)
	a = m.M
	e = 0
g:
	if e == 0 {
		goto z
	}
	if b < 1 {
		goto m
	}
	ap = b & 3
	if uint32(b) < 4 {
		au = 0
		goto A
	}
	aq = 0
	ar = aq
	f = aq
B:
	p = 4
	q = e + p
	bn = *(*int32)(unsafe.Add(a, uint32(q)))
	r = j + f
	bo = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(bn+f))) = bo
	bp = *(*int32)(unsafe.Add(a, uint32(q)))
	bq = *(*int32)(unsafe.Add(a, uint32(r+p)))
	*(*int32)(unsafe.Add(a, uint32(bp+f+p))) = bq
	br = *(*int32)(unsafe.Add(a, uint32(q)))
	as = 8
	bs = *(*int32)(unsafe.Add(a, uint32(r+as)))
	*(*int32)(unsafe.Add(a, uint32(br+f+as))) = bs
	bt = *(*int32)(unsafe.Add(a, uint32(q)))
	at = 12
	bu = *(*int32)(unsafe.Add(a, uint32(r+at)))
	*(*int32)(unsafe.Add(a, uint32(bt+f+at))) = bu
	I = ar + p
	if b&2147483644 != I {
		ar = I
		f = f + 16
		goto B
	}
	if ap == 0 {
		goto m
	}
	au = I
A:
	s = au << 2
	av = ap
C:
	aw = 4
	bv = *(*int32)(unsafe.Add(a, uint32(e+aw)))
	bw = *(*int32)(unsafe.Add(a, uint32(j+s)))
	*(*int32)(unsafe.Add(a, uint32(bv+s))) = bw
	ax = av + -1
	if ax != 0 {
		s = s + aw
		av = ax
		goto C
	}
m:
	Fn2365(m, j)
	a = m.M
	h = e
	goto c
z:
	Fn2365(m, j)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	bz = *(*int32)(unsafe.Add(a, _consts[0]))
	bA = Fn1132(m, bz)
	a = m.M
	h = e
	goto c
D:
	Fn2365(m, n)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	bx = *(*int32)(unsafe.Add(a, _consts[0]))
	by = Fn1132(m, bx)
	a = m.M
	h = 0
	goto c
w:
	l = 0
	y = l
	aa = c
	z = l
	A = l
	B = l
	C = 1
	n = u
E:
	if z == C {
		goto F
	}
	o = n
	ac = C
G:
	*(*int32)(unsafe.Add(a, uint32(o+y))) = aa
	ad = 8
	ae = 1
	af = z + ae
	aZ = *(*int32)(unsafe.Add(a, uint32(l0+ad)))
	ag = l0 + 88
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = ah + ae
	if ah == 4000 {
		goto H
	}
	a0 = Fn4805(m)
	a = m.M
	a1 = Fn3721(m, a0, 1)
	a = m.M
	if a1 == 0 {
		goto I
	}
H:
	Fn95(m, l0)
	a = m.M
I:
	ai = 0
	a2 = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if a2 != 0 {
		d = ai
		goto b
	}
	aj = l0 + 8
	D = *(*int32)(unsafe.Add(a, uint32(aj)))
	ak = Fn395(m, l0)
	a = m.M
	if ak == 0 {
		goto n
	}
	a3 = Fn374(m, l0)
	a = m.M
	a4 = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if a4 != 0 {
		goto o
	}
	a5 = Fn70(m, l0, 12)
	a = m.M
	if a5 == 0 {
		goto n
	}
	a6 = Fn70(m, l0, 57)
	a = m.M
	a7 = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if a7 != 0 {
		goto o
	}
	E = Fn117(m, l0, ak, a3, a6)
	a = m.M
	if E == 0 {
		goto J
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if a8 == 0 {
		d = E
		goto b
	}
J:
	a9 = Fn4117(m)
	a = m.M
	if a9 == 0 {
		d = E
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
h:
	d = 0
b:
	an = l0 + 88
	bi = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(an))) = bi + -1
	if d != 0 {
		y = y + 4
		aa = d
		z = af
		A = A + 2
		B = B + ad
		C = ac
		n = o
		goto E
	}
	j = o
	ao = aZ
	b = af
	goto x
k:
	*(*int32)(unsafe.Add(a, uint32(V))) = v
	aQ = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aQ != 0 {
		c = U
		goto a
	}
	X = Fn395(m, l0)
	a = m.M
	if X == 0 {
		goto d
	}
	aR = Fn374(m, l0)
	a = m.M
	Y = l0 + 60
	aS = *(*int32)(unsafe.Add(a, uint32(Y)))
	if aS != 0 {
		goto d
	}
	aT = Fn70(m, l0, 57)
	a = m.M
	aU = *(*int32)(unsafe.Add(a, uint32(Y)))
	if aU != 0 {
		goto d
	}
	aV = Fn68(m, 1, 6, l0, 8)
	a = m.M
	if aV == 0 {
		goto d
	}
	x = Fn117(m, l0, X, aR, aT)
	a = m.M
	if x == 0 {
		goto K
	}
	aW = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aW == 0 {
		c = x
		goto a
	}
K:
	aX = Fn4117(m)
	a = m.M
	if aX == 0 {
		c = x
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	goto f
l:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = v
	goto f
d:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = v
	goto f
F:
	ab = Fn2364(m, n, B)
	a = m.M
	if ab == 0 {
		goto D
	}
	o = ab
	ac = A
	goto G
n:
	*(*int32)(unsafe.Add(a, uint32(aj))) = D
	ba = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if ba != 0 {
		d = ai
		goto b
	}
	al = Fn395(m, l0)
	a = m.M
	if al == 0 {
		goto e
	}
	bb = Fn374(m, l0)
	a = m.M
	am = l0 + 60
	bc = *(*int32)(unsafe.Add(a, uint32(am)))
	if bc != 0 {
		goto e
	}
	bd = Fn70(m, l0, 57)
	a = m.M
	be = *(*int32)(unsafe.Add(a, uint32(am)))
	if be != 0 {
		goto e
	}
	bf = Fn68(m, 1, 6, l0, 8)
	a = m.M
	if bf == 0 {
		goto e
	}
	F = Fn117(m, l0, al, bb, bd)
	a = m.M
	if F == 0 {
		goto L
	}
	bg = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bg == 0 {
		d = F
		goto b
	}
L:
	bh = Fn4117(m)
	a = m.M
	if bh == 0 {
		d = F
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	goto h
o:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = D
	goto h
e:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = D
	goto h
y:
	if b != 0 {
		goto M
	}
	G = 0
N:
	if !(uint32(G) < 4294967284) {
		bl = Fn4137(m)
		a = m.M
		e = 0
		goto g
	}
	H = G + 12
	g = Fn4698(m, bj, H)
	a = m.M
	if g != 0 {
		goto O
	}
	bm = Fn4137(m)
	a = m.M
	e = 0
	goto g
M:
	G = b<<2 + -4
	goto N
O:
	if H == 0 {
		goto P
	}
	base.MemoryFill(m, g, int32(0), H)
P:
	*(*int32)(unsafe.Add(a, uint32(g+4))) = g + 8
	*(*int32)(unsafe.Add(a, uint32(g))) = b
	e = g
	goto g
}
func Fn382(m *base.Module, l0 int32) int32 {
	a := m.M
	var J, K, i, k, L, N, ax, O, P, Q, R, ay, t, az, aA, u int32
	var aB, aC, aD, S, T, aE, aF, U, aG, V, v, W, aH, aI, aJ, w int32
	var aK, aL, aM, X, aN, aO, aP, x, aQ, aR, c, Y, aS, l, y, Z int32
	var z, A, B, C, n, aa, o, ab, ac, ad, ae, aT, af, ag, aU, aV int32
	var ah, aW, ai, D, aj, aX, aY, aZ, E, a0, a1, a2, ak, a3, a4, a5 int32
	var F, a6, a7, d, al, a8, j, am, b, a9, ba, G, bb, H, g, bc int32
	var e, an, ao, ap, f, p, q, bd, r, be, bf, bg, bh, aq, bi, bj int32
	var ar, bk, I, as, s, at, au, bl, bm, av, bn, bo, bp, bq, h, aw int32
	var br int32
	_, _, _, _, _, _ = aC, ba, bb, bc, bo, bq
	J = l0 + 88
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(J))) = K + 1
	if K == 4000 {
		goto i
	}
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	if i != 0 {
		goto n
	}
	Fn4734(m, 16797950, 17037819)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	t = 0
	az = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if az != 0 {
		h = t
		goto c
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	u = Fn2362(m, 4)
	a = m.M
	if u != 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	aB = *(*int32)(unsafe.Add(a, _consts[0]))
	aC = Fn1132(m, aB)
	a = m.M
	h = t
c:
	aw = l0 + 88
	br = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = br + -1
	return h
i:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	ay = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4116(m, ay, 16915269)
	a = m.M
	goto j
n:
	k = m.G0
	L = *(*int32)(unsafe.Add(a, uint32(i+788)))
	N = 8192
	if uint32(L+N) < uint32(k) {
		R = 0
		goto p
	}
	ax = *(*int32)(unsafe.Add(a, uint32(i+792)))
	if ax != 0 {
		P = 1
		Q = L
		goto q
	}
	Fn3722(m, i)
	a = m.M
	O = *(*int32)(unsafe.Add(a, uint32(i+788)))
	P = base.B2i32(uint32(k) <= uint32(O+N))
	Q = O
q:
	R = P & base.B2i32(uint32(Q+-16384) <= uint32(k))
p:
	m.G0 = k
	if R == 0 {
		goto j
	}
	goto i
o:
	aD = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aD != 0 {
		h = t
		goto c
	}
	S = l0 + 88
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(S))) = T + 1
	if T == 4000 {
		goto r
	}
	aE = Fn4805(m)
	a = m.M
	aF = Fn3721(m, aE, 1)
	a = m.M
	if aF == 0 {
		goto s
	}
r:
	Fn95(m, l0)
	a = m.M
s:
	U = 0
	aG = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aG != 0 {
		c = U
		goto a
	}
	V = l0 + 8
	v = *(*int32)(unsafe.Add(a, uint32(V)))
	W = Fn395(m, l0)
	a = m.M
	if W == 0 {
		goto k
	}
	aH = Fn70(m, l0, 12)
	a = m.M
	if aH == 0 {
		goto k
	}
	aI = Fn70(m, l0, 57)
	a = m.M
	aJ = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aJ == 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = v
d:
	c = 0
a:
	Y = l0 + 88
	aS = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = aS + -1
	if c != 0 {
		goto u
	}
	j = u
	am = aA
	b = 0
v:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = am
	a9 = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if uint32(b) < 1073741825 {
		goto w
	}
	ba = Fn4137(m)
	a = m.M
	e = 0
e:
	if e == 0 {
		goto x
	}
	if b < 1 {
		goto l
	}
	an = b & 3
	if uint32(b) < 4 {
		as = 0
		goto y
	}
	ao = 0
	ap = ao
	f = ao
z:
	p = 4
	q = e + p
	bd = *(*int32)(unsafe.Add(a, uint32(q)))
	r = j + f
	be = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(bd+f))) = be
	bf = *(*int32)(unsafe.Add(a, uint32(q)))
	bg = *(*int32)(unsafe.Add(a, uint32(r+p)))
	*(*int32)(unsafe.Add(a, uint32(bf+f+p))) = bg
	bh = *(*int32)(unsafe.Add(a, uint32(q)))
	aq = 8
	bi = *(*int32)(unsafe.Add(a, uint32(r+aq)))
	*(*int32)(unsafe.Add(a, uint32(bh+f+aq))) = bi
	bj = *(*int32)(unsafe.Add(a, uint32(q)))
	ar = 12
	bk = *(*int32)(unsafe.Add(a, uint32(r+ar)))
	*(*int32)(unsafe.Add(a, uint32(bj+f+ar))) = bk
	I = ap + p
	if b&2147483644 != I {
		ap = I
		f = f + 16
		goto z
	}
	if an == 0 {
		goto l
	}
	as = I
y:
	s = as << 2
	at = an
A:
	au = 4
	bl = *(*int32)(unsafe.Add(a, uint32(e+au)))
	bm = *(*int32)(unsafe.Add(a, uint32(j+s)))
	*(*int32)(unsafe.Add(a, uint32(bl+s))) = bm
	av = at + -1
	if av != 0 {
		s = s + au
		at = av
		goto A
	}
l:
	Fn2365(m, j)
	a = m.M
	h = e
	goto c
x:
	Fn2365(m, j)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	bp = *(*int32)(unsafe.Add(a, _consts[0]))
	bq = Fn1132(m, bp)
	a = m.M
	h = e
	goto c
B:
	Fn2365(m, n)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	bn = *(*int32)(unsafe.Add(a, _consts[0]))
	bo = Fn1132(m, bn)
	a = m.M
	h = 0
	goto c
u:
	l = 0
	y = l
	Z = c
	z = l
	A = l
	B = l
	C = 1
	n = u
C:
	if z == C {
		goto D
	}
	o = n
	ab = C
E:
	*(*int32)(unsafe.Add(a, uint32(o+y))) = Z
	ac = 8
	ad = 1
	ae = z + ad
	aT = *(*int32)(unsafe.Add(a, uint32(l0+ac)))
	af = l0 + 88
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(af))) = ag + ad
	if ag == 4000 {
		goto F
	}
	aU = Fn4805(m)
	a = m.M
	aV = Fn3721(m, aU, 1)
	a = m.M
	if aV == 0 {
		goto G
	}
F:
	Fn95(m, l0)
	a = m.M
G:
	ah = 0
	aW = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aW != 0 {
		d = ah
		goto b
	}
	ai = l0 + 8
	D = *(*int32)(unsafe.Add(a, uint32(ai)))
	aj = Fn395(m, l0)
	a = m.M
	if aj == 0 {
		goto m
	}
	aX = Fn70(m, l0, 12)
	a = m.M
	if aX == 0 {
		goto m
	}
	aY = Fn70(m, l0, 57)
	a = m.M
	aZ = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aZ == 0 {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = D
f:
	d = 0
b:
	al = l0 + 88
	a8 = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(al))) = a8 + -1
	if d != 0 {
		y = y + 4
		Z = d
		z = ae
		A = A + 2
		B = B + ac
		C = ab
		n = o
		goto C
	}
	j = o
	am = aT
	b = ae
	goto v
k:
	*(*int32)(unsafe.Add(a, uint32(V))) = v
	aM = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aM != 0 {
		c = U
		goto a
	}
	X = Fn395(m, l0)
	a = m.M
	if X == 0 {
		goto g
	}
	aN = Fn70(m, l0, 57)
	a = m.M
	aO = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aO != 0 {
		goto g
	}
	aP = Fn68(m, 1, 6, l0, 8)
	a = m.M
	if aP == 0 {
		goto g
	}
	x = Fn118(m, l0, X, aN)
	a = m.M
	if x == 0 {
		goto I
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aQ == 0 {
		c = x
		goto a
	}
I:
	aR = Fn4117(m)
	a = m.M
	if aR == 0 {
		c = x
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	goto d
t:
	w = Fn118(m, l0, W, aI)
	a = m.M
	if w == 0 {
		goto J
	}
	aK = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aK == 0 {
		c = w
		goto a
	}
J:
	aL = Fn4117(m)
	a = m.M
	if aL == 0 {
		c = w
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	goto d
g:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = v
	goto d
D:
	aa = Fn2364(m, n, B)
	a = m.M
	if aa == 0 {
		goto B
	}
	o = aa
	ab = A
	goto E
m:
	*(*int32)(unsafe.Add(a, uint32(ai))) = D
	a2 = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if a2 != 0 {
		d = ah
		goto b
	}
	ak = Fn395(m, l0)
	a = m.M
	if ak == 0 {
		goto h
	}
	a3 = Fn70(m, l0, 57)
	a = m.M
	a4 = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if a4 != 0 {
		goto h
	}
	a5 = Fn68(m, 1, 6, l0, 8)
	a = m.M
	if a5 == 0 {
		goto h
	}
	F = Fn118(m, l0, ak, a3)
	a = m.M
	if F == 0 {
		goto K
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if a6 == 0 {
		d = F
		goto b
	}
K:
	a7 = Fn4117(m)
	a = m.M
	if a7 == 0 {
		d = F
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	goto f
H:
	E = Fn118(m, l0, aj, aY)
	a = m.M
	if E == 0 {
		goto L
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if a0 == 0 {
		d = E
		goto b
	}
L:
	a1 = Fn4117(m)
	a = m.M
	if a1 == 0 {
		d = E
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	goto f
h:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = D
	goto f
w:
	if b != 0 {
		goto M
	}
	G = 0
N:
	if !(uint32(G) < 4294967284) {
		bb = Fn4137(m)
		a = m.M
		e = 0
		goto e
	}
	H = G + 12
	g = Fn4698(m, a9, H)
	a = m.M
	if g != 0 {
		goto O
	}
	bc = Fn4137(m)
	a = m.M
	e = 0
	goto e
M:
	G = b<<2 + -4
	goto N
O:
	if H == 0 {
		goto P
	}
	base.MemoryFill(m, g, int32(0), H)
P:
	*(*int32)(unsafe.Add(a, uint32(g+4))) = g + 8
	*(*int32)(unsafe.Add(a, uint32(g))) = b
	e = g
	goto e
}
func Fn388(m *base.Module, l0 int32) int32 {
	a := m.M
	var J, K, i, k, L, N, aB, O, P, Q, R, aC, t, aD, aE, u int32
	var aF, aG, aH, S, T, aI, aJ, U, aK, V, v, W, X, aL, aM, aN int32
	var w, aO, aP, aQ, Y, Z, aR, aS, aT, x, aU, aV, c, aa, aW, l int32
	var y, ab, z, A, B, C, n, ac, o, ad, ae, af, ag, aX, ah, ai int32
	var aY, aZ, aj, a0, ak, D, al, am, a1, a2, a3, E, a4, a5, a6, an int32
	var ao, a7, a8, a9, F, ba, bb, d, ap, bc, j, aq, b, bd, be, G int32
	var bf, H, g, bg, e, ar, as, at, f, p, q, bh, r, bi, bj, bk int32
	var bl, au, bm, bn, av, bo, I, aw, s, ax, ay, bp, bq, az, br, bs int32
	var bt, bu, h, aA, bv int32
	_, _, _, _, _, _ = aG, be, bf, bg, bs, bu
	J = l0 + 88
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(J))) = K + 1
	if K == 4000 {
		goto k
	}
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	if i != 0 {
		goto n
	}
	Fn4734(m, 16797950, 17037819)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	t = 0
	aD = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aD != 0 {
		h = t
		goto c
	}
	aE = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	u = Fn2362(m, 4)
	a = m.M
	if u != 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	aF = *(*int32)(unsafe.Add(a, _consts[0]))
	aG = Fn1132(m, aF)
	a = m.M
	h = t
c:
	aA = l0 + 88
	bv = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = bv + -1
	return h
k:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	aC = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4116(m, aC, 16915269)
	a = m.M
	goto l
n:
	k = m.G0
	L = *(*int32)(unsafe.Add(a, uint32(i+788)))
	N = 8192
	if uint32(L+N) < uint32(k) {
		R = 0
		goto p
	}
	aB = *(*int32)(unsafe.Add(a, uint32(i+792)))
	if aB != 0 {
		P = 1
		Q = L
		goto q
	}
	Fn3722(m, i)
	a = m.M
	O = *(*int32)(unsafe.Add(a, uint32(i+788)))
	P = base.B2i32(uint32(k) <= uint32(O+N))
	Q = O
q:
	R = P & base.B2i32(uint32(Q+-16384) <= uint32(k))
p:
	m.G0 = k
	if R == 0 {
		goto l
	}
	goto k
o:
	aH = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aH != 0 {
		h = t
		goto c
	}
	S = l0 + 88
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(S))) = T + 1
	if T == 4000 {
		goto r
	}
	aI = Fn4805(m)
	a = m.M
	aJ = Fn3721(m, aI, 1)
	a = m.M
	if aJ == 0 {
		goto s
	}
r:
	Fn95(m, l0)
	a = m.M
s:
	U = 0
	aK = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aK != 0 {
		c = U
		goto a
	}
	V = l0 + 8
	v = *(*int32)(unsafe.Add(a, uint32(V)))
	W = Fn395(m, l0)
	a = m.M
	if W == 0 {
		goto f
	}
	X = Fn374(m, l0)
	a = m.M
	if X == 0 {
		goto f
	}
	aL = Fn70(m, l0, 12)
	a = m.M
	if aL == 0 {
		goto f
	}
	aM = Fn70(m, l0, 57)
	a = m.M
	aN = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aN == 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = v
g:
	c = 0
a:
	aa = l0 + 88
	aW = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = aW + -1
	if c != 0 {
		goto u
	}
	j = u
	aq = aE
	b = 0
v:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = aq
	bd = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if uint32(b) < 1073741825 {
		goto w
	}
	be = Fn4137(m)
	a = m.M
	e = 0
h:
	if e == 0 {
		goto x
	}
	if b < 1 {
		goto m
	}
	ar = b & 3
	if uint32(b) < 4 {
		aw = 0
		goto y
	}
	as = 0
	at = as
	f = as
z:
	p = 4
	q = e + p
	bh = *(*int32)(unsafe.Add(a, uint32(q)))
	r = j + f
	bi = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(bh+f))) = bi
	bj = *(*int32)(unsafe.Add(a, uint32(q)))
	bk = *(*int32)(unsafe.Add(a, uint32(r+p)))
	*(*int32)(unsafe.Add(a, uint32(bj+f+p))) = bk
	bl = *(*int32)(unsafe.Add(a, uint32(q)))
	au = 8
	bm = *(*int32)(unsafe.Add(a, uint32(r+au)))
	*(*int32)(unsafe.Add(a, uint32(bl+f+au))) = bm
	bn = *(*int32)(unsafe.Add(a, uint32(q)))
	av = 12
	bo = *(*int32)(unsafe.Add(a, uint32(r+av)))
	*(*int32)(unsafe.Add(a, uint32(bn+f+av))) = bo
	I = at + p
	if b&2147483644 != I {
		at = I
		f = f + 16
		goto z
	}
	if ar == 0 {
		goto m
	}
	aw = I
y:
	s = aw << 2
	ax = ar
A:
	ay = 4
	bp = *(*int32)(unsafe.Add(a, uint32(e+ay)))
	bq = *(*int32)(unsafe.Add(a, uint32(j+s)))
	*(*int32)(unsafe.Add(a, uint32(bp+s))) = bq
	az = ax + -1
	if az != 0 {
		s = s + ay
		ax = az
		goto A
	}
m:
	Fn2365(m, j)
	a = m.M
	h = e
	goto c
x:
	Fn2365(m, j)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	bt = *(*int32)(unsafe.Add(a, _consts[0]))
	bu = Fn1132(m, bt)
	a = m.M
	h = e
	goto c
B:
	Fn2365(m, n)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	br = *(*int32)(unsafe.Add(a, _consts[0]))
	bs = Fn1132(m, br)
	a = m.M
	h = 0
	goto c
u:
	l = 0
	y = l
	ab = c
	z = l
	A = l
	B = l
	C = 1
	n = u
C:
	if z == C {
		goto D
	}
	o = n
	ad = C
E:
	*(*int32)(unsafe.Add(a, uint32(o+y))) = ab
	ae = 8
	af = 1
	ag = z + af
	aX = *(*int32)(unsafe.Add(a, uint32(l0+ae)))
	ah = l0 + 88
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = ai + af
	if ai == 4000 {
		goto F
	}
	aY = Fn4805(m)
	a = m.M
	aZ = Fn3721(m, aY, 1)
	a = m.M
	if aZ == 0 {
		goto G
	}
F:
	Fn95(m, l0)
	a = m.M
G:
	aj = 0
	a0 = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if a0 != 0 {
		d = aj
		goto b
	}
	ak = l0 + 8
	D = *(*int32)(unsafe.Add(a, uint32(ak)))
	al = Fn395(m, l0)
	a = m.M
	if al == 0 {
		goto i
	}
	am = Fn374(m, l0)
	a = m.M
	if am == 0 {
		goto i
	}
	a1 = Fn70(m, l0, 12)
	a = m.M
	if a1 == 0 {
		goto i
	}
	a2 = Fn70(m, l0, 57)
	a = m.M
	a3 = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if a3 == 0 {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = D
j:
	d = 0
b:
	ap = l0 + 88
	bc = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = bc + -1
	if d != 0 {
		y = y + 4
		ab = d
		z = ag
		A = A + 2
		B = B + ae
		C = ad
		n = o
		goto C
	}
	j = o
	aq = aX
	b = ag
	goto v
f:
	*(*int32)(unsafe.Add(a, uint32(V))) = v
	aQ = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aQ != 0 {
		c = U
		goto a
	}
	Y = Fn395(m, l0)
	a = m.M
	if Y == 0 {
		goto d
	}
	Z = Fn374(m, l0)
	a = m.M
	if Z == 0 {
		goto d
	}
	aR = Fn70(m, l0, 57)
	a = m.M
	aS = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aS != 0 {
		goto d
	}
	aT = Fn68(m, 1, 6, l0, 8)
	a = m.M
	if aT == 0 {
		goto d
	}
	x = Fn117(m, l0, Y, Z, aR)
	a = m.M
	if x == 0 {
		goto I
	}
	aU = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aU == 0 {
		c = x
		goto a
	}
I:
	aV = Fn4117(m)
	a = m.M
	if aV == 0 {
		c = x
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	goto g
t:
	w = Fn117(m, l0, W, X, aM)
	a = m.M
	if w == 0 {
		goto J
	}
	aO = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aO == 0 {
		c = w
		goto a
	}
J:
	aP = Fn4117(m)
	a = m.M
	if aP == 0 {
		c = w
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	goto g
d:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = v
	goto g
D:
	ac = Fn2364(m, n, B)
	a = m.M
	if ac == 0 {
		goto B
	}
	o = ac
	ad = A
	goto E
i:
	*(*int32)(unsafe.Add(a, uint32(ak))) = D
	a6 = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if a6 != 0 {
		d = aj
		goto b
	}
	an = Fn395(m, l0)
	a = m.M
	if an == 0 {
		goto e
	}
	ao = Fn374(m, l0)
	a = m.M
	if ao == 0 {
		goto e
	}
	a7 = Fn70(m, l0, 57)
	a = m.M
	a8 = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if a8 != 0 {
		goto e
	}
	a9 = Fn68(m, 1, 6, l0, 8)
	a = m.M
	if a9 == 0 {
		goto e
	}
	F = Fn117(m, l0, an, ao, a7)
	a = m.M
	if F == 0 {
		goto K
	}
	ba = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if ba == 0 {
		d = F
		goto b
	}
K:
	bb = Fn4117(m)
	a = m.M
	if bb == 0 {
		d = F
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	goto j
H:
	E = Fn117(m, l0, al, am, a2)
	a = m.M
	if E == 0 {
		goto L
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if a4 == 0 {
		d = E
		goto b
	}
L:
	a5 = Fn4117(m)
	a = m.M
	if a5 == 0 {
		d = E
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	goto j
e:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = D
	goto j
w:
	if b != 0 {
		goto M
	}
	G = 0
N:
	if !(uint32(G) < 4294967284) {
		bf = Fn4137(m)
		a = m.M
		e = 0
		goto h
	}
	H = G + 12
	g = Fn4698(m, bd, H)
	a = m.M
	if g != 0 {
		goto O
	}
	bg = Fn4137(m)
	a = m.M
	e = 0
	goto h
M:
	G = b<<2 + -4
	goto N
O:
	if H == 0 {
		goto P
	}
	base.MemoryFill(m, g, int32(0), H)
P:
	*(*int32)(unsafe.Add(a, uint32(g+4))) = g + 8
	*(*int32)(unsafe.Add(a, uint32(g))) = b
	e = g
	goto h
}
func Fn490(m *base.Module, l0 int32) {
	a := m.M
	var D, ax, b, ay, az, E, aA, F, aB, G, aC, aD, H, aE, I, aF int32
	var J, aG, aH, K, aI, L, aJ, N, aK, aL, O, aM, P, aN, Q, R int32
	var aO, aP, S, n, T, w, U, aQ, o, x, h, aR, V, y, z, aS int32
	var p, aT, W, aU, j, X, Y, k, q, Z, aa, ab, A, ac, aV, aW int32
	var ad, ae, aX, l, aY, aZ, a0, a1, a2, e, r, af, ag, a3, a4, a5 int32
	var a6, a7, i, ah, ai, B, a8, c, s, a9, ba, bb, d, aj, ak, C int32
	var al, am, bc, bd, be, f, g, t, an, ao, u, ap, aq, v, ar, as int32
	var at, au, av, aw int32
	_ = bc
	D = 0
	ax = m.G0
	b = ax - 32
	m.G0 = b
	ay = *(*int32)(unsafe.Add(a, _consts[3]))
	az = *(*int32)(unsafe.Add(a, _consts[0]))
	E = *(*int32)(unsafe.Add(a, uint32(az+88)))
	if E == D {
		F = D
		goto n
	}
	aA = *(*int32)(unsafe.Add(a, uint32(E+4)))
	F = aA
n:
	aB = Fn4118(m, F, ay)
	a = m.M
	if aB != 0 {
		goto e
	}
	G = 0
	aC = *(*int32)(unsafe.Add(a, _consts[4]))
	aD = *(*int32)(unsafe.Add(a, _consts[0]))
	H = *(*int32)(unsafe.Add(a, uint32(aD+88)))
	if H == G {
		I = G
		goto o
	}
	aE = *(*int32)(unsafe.Add(a, uint32(H+4)))
	I = aE
o:
	aF = Fn4118(m, I, aC)
	a = m.M
	if aF != 0 {
		goto e
	}
	J = 0
	aG = *(*int32)(unsafe.Add(a, _consts[2]))
	aH = *(*int32)(unsafe.Add(a, _consts[0]))
	K = *(*int32)(unsafe.Add(a, uint32(aH+88)))
	if K == J {
		L = J
		goto p
	}
	aI = *(*int32)(unsafe.Add(a, uint32(K+4)))
	L = aI
p:
	aJ = Fn4118(m, L, aG)
	a = m.M
	if aJ != 0 {
		goto e
	}
	N = 0
	aK = *(*int32)(unsafe.Add(a, _consts[5]))
	aL = *(*int32)(unsafe.Add(a, _consts[0]))
	O = *(*int32)(unsafe.Add(a, uint32(aL+88)))
	if O == N {
		P = N
		goto q
	}
	aM = *(*int32)(unsafe.Add(a, uint32(O+4)))
	P = aM
q:
	aN = Fn4118(m, P, aK)
	a = m.M
	if aN == 0 {
		goto b
	}
e:
	Q = b + 28
	R = b + 20
	aO = 0
	aP = *(*int32)(unsafe.Add(a, _consts[0]))
	S = aP + 88
	n = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(S))) = aO
	*(*int32)(unsafe.Add(a, uint32(b+24))) = n
	if n != 0 {
		goto r
	}
	T = 0
	*(*int32)(unsafe.Add(a, uint32(Q))) = T
	*(*int32)(unsafe.Add(a, uint32(R))) = T
s:
	o = *(*int32)(unsafe.Add(a, uint32(b)+24))
	x = 0
	h = *(*int32)(unsafe.Add(a, _consts[4]))
	if o == x {
		e = x
		goto a
	}
	if h == 0 {
		e = x
		goto a
	}
	aR = *(*int32)(unsafe.Add(a, uint32(h+4)))
	V = *(*int32)(unsafe.Add(a, uint32(aR+84)))
	if V&67108864 == 0 {
		goto t
	}
	y = 0
	z = *(*int32)(unsafe.Add(a, _consts[0]))
	aS = Fn3721(m, z, 2)
	a = m.M
	if aS == y {
		goto u
	}
	p = z + 88
	aT = *(*int32)(unsafe.Add(a, uint32(p)))
	W = 0
	*(*int32)(unsafe.Add(a, uint32(p))) = W
	aU = *(*int32)(unsafe.Add(a, _consts[6]))
	j = Fn3052(m, 16924155)
	a = m.M
	if j == W {
		goto f
	}
	Fn4107(m, z, aU, j)
	a = m.M
	X = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < X {
		goto f
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = Y
	if Y != 0 {
		goto f
	}
	Fn2144(m, j)
	a = m.M
f:
	k = 0
	Fn4119(m, 16924106, k)
	a = m.M
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(p))) = aT
	if q == k {
		e = k
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < Z {
		e = k
		goto a
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aa
	if aa != 0 {
		e = k
		goto a
	}
	Fn2144(m, q)
	a = m.M
	r = 0
g:
	af = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if r == 0 {
		goto v
	}
	ag = 0
	a3 = Fn2171(m, af, 20289824, l0)
	a = m.M
	if a3 != 0 {
		f = ag
		g = ag
		goto c
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	a7 = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4101(m, a7, a4, a5, a6)
	a = m.M
b:
	m.G0 = b + 32
	return
r:
	w = *(*int32)(unsafe.Add(a, uint32(n+4)))
	U = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < U {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = U + 1
w:
	*(*int32)(unsafe.Add(a, uint32(Q))) = w
	aQ = Fn1098(m, n)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(R))) = aQ
	goto s
a:
	r = e
	goto g
t:
	ae = *(*int32)(unsafe.Add(a, uint32(o+4)))
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(ae+87))))
	if aX&64 != 0 {
		goto x
	}
	l = o
y:
	aY = *(*int32)(unsafe.Add(a, uint32(l+4)))
	aZ = *(*int32)(unsafe.Add(a, uint32(aY+84)))
	if -1 < aZ {
		goto d
	}
	if -1 < V {
		goto d
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(l+84)))
	if a0&1073741824 == 0 {
		goto d
	}
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(h+87))))
	if a1&64 == 0 {
		goto d
	}
	a2 = Fn2627(m, l, h)
	a = m.M
	r = a2
	goto g
u:
	ab = *(*int32)(unsafe.Add(a, uint32(h+8)))
	if ab < 1 {
		e = y
		goto a
	}
	A = h + 16
	ac = ab
z:
	aV = *(*int32)(unsafe.Add(a, uint32(A)))
	aW = Fn4118(m, o, aV)
	a = m.M
	if aW != 0 {
		goto A
	}
	ad = ac + -1
	if ad == 0 {
		e = y
		goto a
	}
	A = A + 4
	ac = ad
	goto z
A:
	r = 1
	goto g
d:
	e = base.B2i32(l == h)
	goto a
x:
	l = ae
	goto y
c:
	t = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if t == 0 {
		goto h
	}
	an = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < an {
		goto h
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ao
	if ao != 0 {
		goto h
	}
	Fn2144(m, t)
	a = m.M
h:
	u = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if u == 0 {
		goto i
	}
	ap = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ap {
		goto i
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aq
	if aq != 0 {
		goto i
	}
	Fn2144(m, u)
	a = m.M
i:
	v = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if v == 0 {
		goto j
	}
	ar = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ar {
		goto j
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = as
	if as != 0 {
		goto j
	}
	Fn2144(m, v)
	a = m.M
j:
	if g == 0 {
		goto k
	}
	at = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < at {
		goto k
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = au
	if au != 0 {
		goto k
	}
	Fn2144(m, g)
	a = m.M
k:
	if f == 0 {
		goto b
	}
	av = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < av {
		goto b
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aw
	if aw != 0 {
		goto b
	}
	Fn2144(m, f)
	a = m.M
	goto b
v:
	i = Fn2152(m, af)
	a = m.M
	if i == 0 {
		ah = 0
		f = ah
		g = ah
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 20198636
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = -4294967296
	*(*int32)(unsafe.Add(a, uint32(b))) = l0
	ai = 17037589
	B = 0
	a8 = m.G0
	c = a8 - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c))) = b
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ai
	s = Fn4648(m, ai, B)
	a = m.M
	if s < B {
		d = B
		goto l
	}
	if s != 0 {
		goto B
	}
	d = 20198636
l:
	m.G0 = c + 16
	if d == 0 {
		f = 0
		g = i
		goto c
	}
	aj = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aj {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = aj + 1
C:
	ak = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ak {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ak + 1
D:
	C = Fn2574(m, i, d)
	a = m.M
	al = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < al {
		goto m
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = am
	if am != 0 {
		goto m
	}
	Fn2144(m, d)
	a = m.M
m:
	if C != 0 {
		goto E
	}
	f = 0
	g = i
	goto c
B:
	a9 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = a9
	if s == 1 {
		ba = Fn4649(m, c+8, c+4)
		a = m.M
		d = ba
		goto l
	}
	bb = Fn4650(m, c+8, c+4, 0, s)
	a = m.M
	d = bb
	goto l
E:
	bc = 0
	bd = *(*int32)(unsafe.Add(a, _consts[4]))
	be = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4107(m, be, bd, C)
	a = m.M
	f = C
	g = i
	goto c
}
func Fn922(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, F, d, G, l, H, e, g, b, h, n, I, o, p, q, i int32
	var r, J, s, t, K, c, L, u, v, N, j, w, x, y, z, A int32
	var B, C, O, P, D, E, f int32
	k = 0
	F = m.G0
	d = F - 16
	m.G0 = d
	G = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	l = G + -1
	if l < k {
		f = k
		goto c
	}
	H = *(*int32)(unsafe.Add(a, _consts[7]))
	e = l
h:
	g = l0 + 16 + e<<2
	b = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = b
	h = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if h != 20225472 {
		goto i
	}
	n = *(*int32)(unsafe.Add(a, uint32(b+16)))
	if n&64 == 0 {
		goto a
	}
	if n&32 == 0 {
		goto j
	}
	o = b + 20
k:
	p = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if p == 0 {
		goto e
	}
	q = p
	i = o
l:
	r = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if r == 95 {
		goto m
	}
	J = *(*int32)(unsafe.Add(a, uint32(r<<2)+uint32(_consts[8])))
	if J&7 == 0 {
		goto a
	}
m:
	s = q + -1
	if s == 0 {
		goto e
	}
	q = s
	i = i + 1
	goto l
c:
	m.G0 = d + 16
	return f
n:
	f = E
	goto c
a:
	E = 0
	if E < e {
		e = e + -1
		goto h
	}
	goto n
e:
	C = d + 12
	O = *(*int32)(unsafe.Add(a, uint32(C)))
	P = Fn3053(m, H, O, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(C))) = P
	D = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if b == D {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = D
	if l1 == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 1
	goto a
i:
	if h != 20216096 {
		goto o
	}
	t = 0
	K = Fn922(m, b, t)
	a = m.M
	if t <= K {
		goto a
	}
b:
	f = -1
	goto c
j:
	I = *(*int32)(unsafe.Add(a, uint32(b+28)))
	o = I
	goto k
o:
	if h != 20214160 {
		goto a
	}
	c = Fn570(m, b)
	a = m.M
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	L = Fn922(m, c, d+8)
	a = m.M
	if -1 < L {
		goto p
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < u {
		goto b
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = v
	if v != 0 {
		goto b
	}
f:
	Fn2144(m, c)
	a = m.M
	f = -1
	goto c
d:
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < A {
		goto a
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = B
	if B != 0 {
		goto a
	}
	Fn2144(m, c)
	a = m.M
	goto a
q:
	*(*int32)(unsafe.Add(a, uint32(g))) = j
	y = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < y {
		goto g
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = z
	if z != 0 {
		goto g
	}
	Fn2144(m, b)
	a = m.M
g:
	if l1 == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 1
	goto d
p:
	N = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if N == 0 {
		goto d
	}
	j = Fn2461(m, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = j
	if j != 0 {
		goto q
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < w {
		goto b
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = x
	if x != 0 {
		goto b
	}
	goto f
	goto f
}
func Fn1254(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, h, y, i, j, k, z, l, n, o, A, B, C, c, d, p int32
	var q, r, f, D, s, E, F, G, t, H, I, e, J, K, L, u int32
	var v, w, b, x int32
	g = 0
	*(*int32)(unsafe.Add(a, uint32(l2))) = g
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l0+35))))
	if l1 == g {
		goto b
	}
	if l1 == 20198636 {
		goto b
	}
	if h != 0 {
		goto b
	}
	y = *(*int32)(unsafe.Add(a, _consts[12]))
	i = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if i == 20180992 {
		goto c
	}
	j = 16861836
d:
	if i == 20180164 {
		goto e
	}
	k = j
f:
	Fn4116(m, y, k)
	a = m.M
	return -1
b:
	switch h + -4 {
	case 0:
		goto g
	case 1:
		goto h
	default:
	}
	C = 4
	*(*uint8)(unsafe.Add(a, uint32(l0+35))) = uint8(C)
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	if l1 != 0 {
		goto i
	}
	d = 20198636
j:
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	if p < 1073741824 {
		goto k
	}
	q = d | 1
l:
	r = l0 + 36
	f = l0 + 68
	D = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(D))) = q
	s = c + 92
	E = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(s))) = l0 + 20
	*(*int32)(unsafe.Add(a, uint32(l0+24))) = E
	F = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = F + 4
	G = *(*int32)(unsafe.Add(a, uint32(c+8)))
	t = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[10])))
	if t != 0 {
		goto m
	}
	H = Fn3728(m, c, r, 0)
	a = m.M
	e = H
n:
	J = *(*int32)(unsafe.Add(a, uint32(c+812)))
	if J != 1 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = e
	return 1
c:
	j = 16861996
	goto d
e:
	k = 16920275
	goto f
h:
	A = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if A != 20180164 {
		goto p
	}
	B = *(*int32)(unsafe.Add(a, _consts[9]))
	Fn4116(m, B, 16920329)
	a = m.M
	return -1
g:
	z = *(*int32)(unsafe.Add(a, _consts[2]))
	l = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if l == 20180992 {
		goto q
	}
	n = 16901008
r:
	if l == 20180164 {
		goto s
	}
	o = n
t:
	Fn4116(m, z, o)
	a = m.M
	return -1
q:
	n = 16901002
	goto r
s:
	o = 16901081
	goto t
p:
	if l1 == 0 {
		return -1
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 20198636
	return 0
k:
	*(*int32)(unsafe.Add(a, uint32(d))) = p + 1
	q = d
	goto l
i:
	d = l1
	goto j
m:
	I = m.T0[t].(func(*base.Module, int32, int32, int32) int32)(m, c, r, 0)
	a = m.M
	e = I
	goto n
o:
	if e != 20198636 {
		b = e
		goto a
	}
	if l1 == 0 {
		goto u
	}
	b = 20198636
a:
	*(*int32)(unsafe.Add(a, uint32(l2))) = b
	if b != 0 {
		goto v
	}
	x = -1
w:
	return x
u:
	K = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if K == 20180992 {
		b = 20198636
		goto a
	}
	L = 0
	u = *(*int32)(unsafe.Add(a, _consts[11]))
	if 1073741823 < u {
		b = L
		goto a
	}
	v = 0
	w = u + -1
	*(*int32)(unsafe.Add(a, _consts[11])) = w
	if w != 0 {
		b = v
		goto a
	}
	Fn2144(m, 20198636)
	a = m.M
	b = v
	goto a
v:
	x = 0
	goto w
}
func Fn1317(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var W, X, Y, Z, n, o, aa, p, ab, q, r, ac, ad, s, c, g int32
	var ae, t, u, d, v, w, e, x, y, z, af, h, ag, ah, ai, i int32
	var j, aj, b, ak, A, B, al, am, an, ao, ap, aq, ar, as, at, C int32
	var D, au, av, k, E, F, G, l, aw, H, ax, ay, az, I, J, aA int32
	var aB, aC, aD, K, aE, aF, L, aG, N, aH, O, aI, aJ, P, aK, Q int32
	var aL, R, aM, S, f, T, U, aN, aO, aP, V int32
	W = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	switch W {
	case 0:
		goto k
	default:
	case 2:
		goto l
	}
	X = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	r = X
m:
	if uint32(l2+-1) < 3 {
		goto d
	}
	ac = Fn4245(m, 16785927, l2, 1, 3)
	a = m.M
	if ac != 0 {
		goto d
	}
	b = 0
e:
	ak = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if ak == 0 {
		goto n
	}
	A = l0 + 8
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	if b != 0 {
		goto o
	}
	al = Fn4117(m)
	a = m.M
	if al != 0 {
		goto p
	}
	am = *(*int32)(unsafe.Add(a, _consts[15]))
	Fn4114(m, am)
	a = m.M
p:
	an = *(*int32)(unsafe.Add(a, _consts[15]))
	ao = Fn4122(m, an)
	a = m.M
	if ao != 0 {
		goto q
	}
	ap = 0
	aq = *(*int32)(unsafe.Add(a, _consts[16]))
	ar = Fn4122(m, aq)
	a = m.M
	if ar == ap {
		goto a
	}
q:
	as = 1
	*(*uint8)(unsafe.Add(a, uint32(B+33))) = uint8(as)
a:
	G = 0
	*(*uint8)(unsafe.Add(a, uint32(B+34))) = uint8(G)
	l = G
r:
	if l != 0 {
		V = l
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0+24))) = 2
	aw = *(*int32)(unsafe.Add(a, uint32(A)))
	H = 0
	*(*uint8)(unsafe.Add(a, uint32(aw+34))) = uint8(H)
	return H
k:
	n = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	o = n + 34
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if aa == 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(l0+24))) = 2
	p = *(*int32)(unsafe.Add(a, _consts[9]))
	ab = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if ab != 0 {
		goto t
	}
	Fn4116(m, p, 16903883)
	a = m.M
	return 0
l:
	Y = 0
	Z = *(*int32)(unsafe.Add(a, _consts[9]))
	Fn4116(m, Z, 17039090)
	a = m.M
	return Y
s:
	q = 1
	*(*uint8)(unsafe.Add(a, uint32(o))) = uint8(q)
	*(*int32)(unsafe.Add(a, uint32(l0+24))) = q
	r = n
	goto m
t:
	Fn4116(m, p, 16903780)
	a = m.M
	return 0
d:
	if l2 < 2 {
		goto u
	}
	ad = 0
	s = *(*int32)(unsafe.Add(a, _consts[13]))
	c = Fn3052(m, 17018265)
	a = m.M
	if c != 0 {
		goto v
	}
	z = -1
w:
	if z < 0 {
		b = ad
		goto e
	}
u:
	af = *(*int32)(unsafe.Add(a, uint32(l1)))
	h = 0
	switch l2 + -2 {
	case 0:
		goto x
	case 1:
		goto y
	default:
		i = h
		j = h
	}
g:
	aj = Fn1285(m, r, 1, af, i, j)
	a = m.M
	b = aj
	goto e
v:
	g = 0
	ae = *(*int32)(unsafe.Add(a, _consts[14]))
	if s != 0 {
		goto z
	}
	t = ae
A:
	u = 0
	d = Fn3416(m, c, t, 1, u, u)
	a = m.M
	if d != 0 {
		goto B
	}
	e = -1
b:
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < x {
		goto h
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = y
	if y != 0 {
		goto h
	}
	Fn2144(m, c)
	a = m.M
h:
	z = e
	goto w
B:
	v = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < v {
		e = g
		goto b
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = w
	if w != 0 {
		e = g
		goto b
	}
	Fn2144(m, d)
	a = m.M
	e = g
	goto b
z:
	t = s
	goto A
x:
	ai = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	i = ai
	j = h
	goto g
y:
	ag = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	ah = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	i = ah
	j = ag
	goto g
f:
	return V
n:
	if b == 0 {
		goto C
	}
	ax = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if ax != 20181508 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l0+24))) = 2
	ay = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	az = 0
	*(*uint8)(unsafe.Add(a, uint32(ay+34))) = uint8(az)
	I = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < I {
		goto j
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = J
	if J != 0 {
		goto j
	}
	Fn2144(m, b)
	a = m.M
j:
	aA = 0
	aB = *(*int32)(unsafe.Add(a, _consts[9]))
	Fn4116(m, aB, 16795364)
	a = m.M
	return aA
o:
	at = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if at != 20181508 {
		l = b
		goto r
	}
	C = *(*int32)(unsafe.Add(a, _consts[17]))
	D = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if D != 0 {
		goto D
	}
	au = Fn849(m, C)
	a = m.M
	k = au
E:
	if k == 0 {
		goto F
	}
	Fn4105(m, k)
	a = m.M
F:
	E = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < E {
		goto a
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = F
	if F != 0 {
		goto a
	}
	Fn2144(m, b)
	a = m.M
	goto a
D:
	av = Fn862(m, C, D)
	a = m.M
	k = av
	goto E
i:
	K = 0
	aE = *(*int32)(unsafe.Add(a, _consts[15]))
	aF = *(*int32)(unsafe.Add(a, _consts[0]))
	L = *(*int32)(unsafe.Add(a, uint32(aF+88)))
	if L == K {
		N = K
		goto G
	}
	aG = *(*int32)(unsafe.Add(a, uint32(L+4)))
	N = aG
G:
	aH = Fn4118(m, N, aE)
	a = m.M
	if aH != 0 {
		goto H
	}
	O = 0
	aI = *(*int32)(unsafe.Add(a, _consts[16]))
	aJ = *(*int32)(unsafe.Add(a, _consts[0]))
	P = *(*int32)(unsafe.Add(a, uint32(aJ+88)))
	if P == O {
		Q = O
		goto I
	}
	aK = *(*int32)(unsafe.Add(a, uint32(P+4)))
	Q = aK
I:
	aL = Fn4118(m, Q, aI)
	a = m.M
	if aL == 0 {
		goto J
	}
H:
	R = 0
	aM = *(*int32)(unsafe.Add(a, _consts[0]))
	S = aM + 88
	f = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(S))) = R
	if f == R {
		goto c
	}
	T = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < T {
		goto c
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = U
	if U != 0 {
		goto c
	}
	Fn2144(m, f)
	a = m.M
c:
	aN = 0
	aO = *(*int32)(unsafe.Add(a, _consts[17]))
	aP = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4107(m, aP, aO, aN)
	a = m.M
J:
	V = b
	goto f
C:
	*(*int32)(unsafe.Add(a, uint32(l0+24))) = 2
	aC = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	aD = 0
	*(*uint8)(unsafe.Add(a, uint32(aC+34))) = uint8(aD)
	goto i
}
func Fn1362(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var s, V, t, u, W, X, Y, v, Z, aW, aa, w, x, aX, aY, aZ int32
	var j, a0, a1, a2, ab, a3, a4, ac, a5, ad, a6, ae, af, y, ag, z int32
	var A, ah, ai, aj, B, ak, a7, al, C, D, a8, a9, ba, k, bb, bc int32
	var bd, am, be, bf, an, bg, ao, bh, ap, aq, bi, bj, ar, E, as, at int32
	var au, av, F, l, aw, ax, ay, G, n, az, aA, H, aB, aC, o, bk int32
	var p, I, bl, bm, q, bn, bo, aD, h, J int32
	var bp, bq, br, e, b, bs, bt, bu, f, K, c, aE, aF, d, aG, aH float64
	var aI float64
	var aJ, aK, i, L, g, aL, aM, aN, aO, N, aP, aQ, aR, O, P, Q int64
	var aS, aT, R, S, r, T, aU, U, aV int64
	s = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if s == 20182860 {
		goto p
	}
	V = 20182860
	t = *(*int32)(unsafe.Add(a, uint32(s+172)))
	if t != 0 {
		goto q
	}
	u = s
r:
	if u != V {
		goto s
	}
	x = 1
g:
	if x == 0 {
		goto t
	}
p:
	bp = *(*float64)(unsafe.Add(a, uint32(l0+8)))
	b = bp
h:
	y = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if y == 20182860 {
		goto u
	}
	ag = 20182860
	z = *(*int32)(unsafe.Add(a, uint32(y+172)))
	if z != 0 {
		goto v
	}
	A = y
w:
	if A != ag {
		goto x
	}
	D = 1
i:
	if D == 0 {
		goto y
	}
u:
	bs = *(*float64)(unsafe.Add(a, uint32(l1+8)))
	K = bs
z:
	if base.F64_ne(K, float64(0)) != 0 {
		c = K
		goto j
	}
	bi = 0
	bj = *(*int32)(unsafe.Add(a, _consts[18]))
	Fn4116(m, bj, 16875756)
	a = m.M
	return bi
d:
	return J
t:
	aX = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(aX+87))))
	if aY&1 == 0 {
		goto A
	}
	aZ = m.G0
	j = aZ - 16
	m.G0 = j
	if l0 != 0 {
		goto B
	}
	Fn4147(m, 16960771, 3573)
	a = m.M
	e = float64(-1)
a:
	m.G0 = j + 16
	if base.F64_ne(e, float64(-1)) != 0 {
		b = e
		goto h
	}
	ac = 0
	a5 = *(*int32)(unsafe.Add(a, _consts[0]))
	ad = *(*int32)(unsafe.Add(a, uint32(a5+88)))
	if ad == ac {
		ae = ac
		goto C
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(ad+4)))
	ae = a6
C:
	if ae == 0 {
		b = float64(-1)
		goto h
	}
	return 0
e:
	x = w
	goto g
q:
	X = 0
	Y = *(*int32)(unsafe.Add(a, uint32(t+8)))
	if Y < 1 {
		w = X
		goto e
	}
	v = t + 16
	Z = Y
D:
	aW = *(*int32)(unsafe.Add(a, uint32(v)))
	if aW == V {
		goto E
	}
	aa = Z + -1
	if aa == 0 {
		w = X
		goto e
	}
	v = v + 4
	Z = aa
	goto D
F:
	w = 0
	goto e
s:
	W = *(*int32)(unsafe.Add(a, uint32(u+128)))
	if W != 0 {
		u = W
		goto r
	}
	goto F
E:
	x = 1
	goto g
A:
	af = *(*int32)(unsafe.Add(a, _consts[19]))
	if 1073741823 < af {
		J = 20199428
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[19])) = af + 1
	return 20199428
B:
	a0 = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(a0+87))))
	if a1&1 == 0 {
		a2 = *(*int32)(unsafe.Add(a, _consts[12]))
		Fn4116(m, a2, 16951298)
		a = m.M
		e = float64(-1)
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if !(15 < uint32(ab)) {
		a3 = *(*int32)(unsafe.Add(a, uint32(l0+12)))
		e = base.F64_convert_i32_s(a3 * (1 - ab&3))
		goto a
	}
	bq = Fn1695(m, l0, j+8)
	a = m.M
	aJ = *(*int64)(unsafe.Add(a, uint32(j)+8))
	if !(aJ < 1025) {
		a4 = *(*int32)(unsafe.Add(a, _consts[20]))
		Fn4116(m, a4, 16802109)
		a = m.M
		e = float64(-1)
		goto a
	}
	br = Fn12583(m, bq, base.I32_wrap_i64(aJ))
	a = m.M
	e = br
	goto a
j:
	i = base.I64_reinterpret_f64(c)
	L = i << 1
	if L == 0 {
		goto k
	}
	if base.F64_ne(c, c) != 0 {
		goto k
	}
	g = base.I64_reinterpret_f64(b)
	ar = 2047
	E = base.I32_wrap_i64(int64(uint64(g)>>52)) & ar
	if E != ar {
		goto G
	}
k:
	aE = base.F64_mul(b, c)
	d = base.F64_div(aE, aE)
b:
	if base.F64_eq(d, float64(0)) != 0 {
		goto H
	}
	aG = float64(0)
	if base.F64_lt(d, aG)^base.F64_lt(c, aG) != 0 {
		goto I
	}
	aH = d
J:
	aI = aH
K:
	bk = 0
	p = *(*int32)(unsafe.Add(a, _consts[7]))
	I = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[21])))
	if I == bk {
		goto L
	}
	bl = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[21]))) = bl
	bm = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[22]))) = bm + -1
	h = I
l:
	Fn2197(m, h)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(h+8))) = aI
	J = h
	goto d
y:
	a8 = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(a8+87))))
	if a9&1 == 0 {
		goto M
	}
	ba = m.G0
	k = ba - 16
	m.G0 = k
	if l1 != 0 {
		goto N
	}
	Fn4147(m, 16960771, 3573)
	a = m.M
	f = float64(-1)
c:
	m.G0 = k + 16
	if base.F64_ne(f, float64(-1)) != 0 {
		K = f
		goto z
	}
	an = 0
	bg = *(*int32)(unsafe.Add(a, _consts[0]))
	ao = *(*int32)(unsafe.Add(a, uint32(bg+88)))
	if ao == an {
		ap = an
		goto O
	}
	bh = *(*int32)(unsafe.Add(a, uint32(ao+4)))
	ap = bh
O:
	if ap == 0 {
		c = float64(-1)
		goto j
	}
	return 0
f:
	D = C
	goto i
v:
	ai = 0
	aj = *(*int32)(unsafe.Add(a, uint32(z+8)))
	if aj < 1 {
		C = ai
		goto f
	}
	B = z + 16
	ak = aj
P:
	a7 = *(*int32)(unsafe.Add(a, uint32(B)))
	if a7 == ag {
		goto Q
	}
	al = ak + -1
	if al == 0 {
		C = ai
		goto f
	}
	B = B + 4
	ak = al
	goto P
R:
	C = 0
	goto f
x:
	ah = *(*int32)(unsafe.Add(a, uint32(A+128)))
	if ah != 0 {
		A = ah
		goto w
	}
	goto R
Q:
	D = 1
	goto i
M:
	aq = *(*int32)(unsafe.Add(a, _consts[19]))
	if 1073741823 < aq {
		J = 20199428
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[19])) = aq + 1
	return 20199428
N:
	bb = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(bb+87))))
	if bc&1 == 0 {
		bd = *(*int32)(unsafe.Add(a, _consts[12]))
		Fn4116(m, bd, 16951298)
		a = m.M
		f = float64(-1)
		goto c
	}
	am = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if !(15 < uint32(am)) {
		be = *(*int32)(unsafe.Add(a, uint32(l1+12)))
		f = base.F64_convert_i32_s(be * (1 - am&3))
		goto c
	}
	bt = Fn1695(m, l1, k+8)
	a = m.M
	aK = *(*int64)(unsafe.Add(a, uint32(k)+8))
	if !(aK < 1025) {
		bf = *(*int32)(unsafe.Add(a, _consts[20]))
		Fn4116(m, bf, 16802109)
		a = m.M
		f = float64(-1)
		goto c
	}
	bu = Fn12583(m, bt, base.I32_wrap_i64(aK))
	a = m.M
	f = bu
	goto c
H:
	aI = base.F64_copysign(float64(0), c)
	goto K
G:
	aL = g << 1
	if uint64(L) < uint64(aL) {
		goto S
	}
	if aL == L {
		goto T
	}
	aF = b
U:
	d = aF
	goto b
S:
	as = base.I32_wrap_i64(int64(uint64(i)>>52)) & 2047
	if E != 0 {
		goto V
	}
	at = 0
	aM = g << 12
	if aM < 0 {
		F = at
		goto W
	}
	aN = aM
	au = at
X:
	av = au + -1
	aO = aN << 1
	if -1 < aO {
		aN = aO
		au = av
		goto X
	}
	F = av
W:
	N = g << (uint(base.I64_extend_i32_u(1-F)) % 64)
	l = F
Y:
	if as != 0 {
		goto Z
	}
	aw = 0
	aP = i << 12
	if aP < 0 {
		G = aw
		goto aa
	}
	aQ = aP
	ax = aw
ab:
	ay = ax + -1
	aR = aQ << 1
	if -1 < aR {
		aQ = aR
		ax = ay
		goto ab
	}
	G = ay
aa:
	O = i << (uint(base.I64_extend_i32_u(1-G)) % 64)
	n = G
ac:
	if l <= n {
		R = N
		H = l
		goto m
	}
	P = N
	az = l
ad:
	Q = P - O
	if Q < 0 {
		aS = P
		goto n
	}
	if Q != 0 {
		aS = Q
		goto n
	}
	d = base.F64_mul(b, float64(0))
	goto b
T:
	aF = base.F64_mul(b, float64(0))
	goto U
V:
	N = g&4503599627370495 | 4503599627370496
	l = E
	goto Y
Z:
	O = i&4503599627370495 | 4503599627370496
	n = as
	goto ac
m:
	S = R - O
	if S < 0 {
		r = R
		goto o
	}
	if S != 0 {
		r = S
		goto o
	}
	d = base.F64_mul(b, float64(0))
	goto b
ae:
	R = aT
	H = n
	goto m
n:
	aT = aS << 1
	aA = az + -1
	if n < aA {
		P = aT
		az = aA
		goto ad
	}
	goto ae
o:
	if 4503599627370495 < uint64(r) {
		U = r
		o = H
		goto af
	}
	T = r
	aB = H
ag:
	aC = aB + -1
	aU = T << 1
	if uint64(T) < 2251799813685248 {
		T = aU
		aB = aC
		goto ag
	}
	U = aU
	o = aC
af:
	if o < 1 {
		goto ah
	}
	aV = U + -4503599627370496 | base.I64_extend_i32_u(o)<<52
ai:
	d = base.F64_reinterpret_i64(aV | g&int64(-9223372036854775807-1))
	goto b
ah:
	aV = int64(uint64(U) >> (uint(base.I64_extend_i32_u(1-o)) % 64))
	goto ai
I:
	aH = base.F64_add(c, d)
	goto J
L:
	q = Fn2372(m, 16)
	a = m.M
	if q == 0 {
		bn = *(*int32)(unsafe.Add(a, _consts[0]))
		bo = Fn1132(m, bn)
		a = m.M
		return bo
	}
	*(*int32)(unsafe.Add(a, uint32(q+4))) = 20182860
	aD = *(*int32)(unsafe.Add(a, _consts[23]))
	if 1073741823 < aD {
		h = q
		goto l
	}
	*(*int32)(unsafe.Add(a, _consts[23])) = aD + 1
	h = q
	goto l
}
func Fn1363(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var a2, g, v, ab, w, x, ac, ad, ae, y, af, a3, ag, z, A, a4 int32
	var a5, a6, n, a7, a8, a9, ah, ba, bb, ai, bc, aj, bd, ak, al, am int32
	var B, an, C, D, ao, ap, aq, E, ar, be, as, F, G, bf, bg, bh int32
	var o, bi, bj, bk, at, bl, bm, au, bn, av, bo, aw, ax, ay, bp, bq int32
	var az, H, aA, aB, aC, aD, I, p, aE, aF, aG, J, q, aH, aI, K int32
	var aJ, aK, r, aL, L, br, b, s, bs, bt, bu, t, f int32
	var bv, bw, bx, h, c, by, bz, bA, i, N, d, aM, aN, e, O, aO float64
	var P, k, Q, R float64
	var aP, aQ, l, S, j, aR, aS, aT, aU, T, aV, aW, aX, U, V, W int64
	var aY, aZ, X, Y, u, Z, a0, aa, a1 int64
	a2 = m.G0
	g = a2 - 16
	m.G0 = g
	v = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if v == 20182860 {
		goto r
	}
	ab = 20182860
	w = *(*int32)(unsafe.Add(a, uint32(v+172)))
	if w != 0 {
		goto s
	}
	x = v
t:
	if x != ab {
		goto u
	}
	A = 1
h:
	if A == 0 {
		goto v
	}
r:
	bv = *(*float64)(unsafe.Add(a, uint32(l0+8)))
	c = bv
i:
	B = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if B == 20182860 {
		goto w
	}
	an = 20182860
	C = *(*int32)(unsafe.Add(a, uint32(B+172)))
	if C != 0 {
		goto x
	}
	D = B
y:
	if D != an {
		goto z
	}
	G = 1
j:
	if G == 0 {
		goto A
	}
w:
	by = *(*float64)(unsafe.Add(a, uint32(l1+8)))
	N = by
B:
	if base.F64_ne(N, float64(0)) != 0 {
		d = N
		goto k
	}
	bp = 0
	bq = *(*int32)(unsafe.Add(a, _consts[18]))
	Fn4116(m, bq, 16875756)
	a = m.M
	f = bp
a:
	m.G0 = g + 16
	return f
v:
	a4 = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(a4+87))))
	if a5&1 == 0 {
		goto C
	}
	a6 = m.G0
	n = a6 - 16
	m.G0 = n
	if l0 != 0 {
		goto D
	}
	Fn4147(m, 16960771, 3573)
	a = m.M
	h = float64(-1)
b:
	m.G0 = n + 16
	if base.F64_ne(h, float64(-1)) != 0 {
		c = h
		goto i
	}
	ai = 0
	bc = *(*int32)(unsafe.Add(a, _consts[0]))
	aj = *(*int32)(unsafe.Add(a, uint32(bc+88)))
	if aj == ai {
		ak = ai
		goto E
	}
	bd = *(*int32)(unsafe.Add(a, uint32(aj+4)))
	ak = bd
E:
	if ak == 0 {
		c = float64(-1)
		goto i
	}
	f = 0
	goto a
e:
	A = z
	goto h
s:
	ad = 0
	ae = *(*int32)(unsafe.Add(a, uint32(w+8)))
	if ae < 1 {
		z = ad
		goto e
	}
	y = w + 16
	af = ae
F:
	a3 = *(*int32)(unsafe.Add(a, uint32(y)))
	if a3 == ab {
		goto G
	}
	ag = af + -1
	if ag == 0 {
		z = ad
		goto e
	}
	y = y + 4
	af = ag
	goto F
H:
	z = 0
	goto e
u:
	ac = *(*int32)(unsafe.Add(a, uint32(x+128)))
	if ac != 0 {
		x = ac
		goto t
	}
	goto H
G:
	A = 1
	goto h
C:
	al = 20199428
	am = *(*int32)(unsafe.Add(a, _consts[19]))
	if 1073741823 < am {
		f = al
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[19])) = am + 1
	f = al
	goto a
D:
	a7 = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(a7+87))))
	if a8&1 == 0 {
		a9 = *(*int32)(unsafe.Add(a, _consts[12]))
		Fn4116(m, a9, 16951298)
		a = m.M
		h = float64(-1)
		goto b
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if !(15 < uint32(ah)) {
		ba = *(*int32)(unsafe.Add(a, uint32(l0+12)))
		h = base.F64_convert_i32_s(ba * (1 - ah&3))
		goto b
	}
	bw = Fn1695(m, l0, n+8)
	a = m.M
	aP = *(*int64)(unsafe.Add(a, uint32(n)+8))
	if !(aP < 1025) {
		bb = *(*int32)(unsafe.Add(a, _consts[20]))
		Fn4116(m, bb, 16802109)
		a = m.M
		h = float64(-1)
		goto b
	}
	bx = Fn12583(m, bw, base.I32_wrap_i64(aP))
	a = m.M
	h = bx
	goto b
k:
	l = base.I64_reinterpret_f64(d)
	S = l << 1
	if S == 0 {
		goto l
	}
	if base.F64_ne(d, d) != 0 {
		goto l
	}
	j = base.I64_reinterpret_f64(c)
	az = 2047
	H = base.I32_wrap_i64(int64(uint64(j)>>52)) & az
	if H != az {
		goto I
	}
l:
	aM = base.F64_mul(c, d)
	e = base.F64_div(aM, aM)
c:
	O = base.F64_div(base.F64_sub(c, e), d)
	if base.F64_eq(e, float64(0)) != 0 {
		goto J
	}
	aO = float64(0)
	if base.F64_lt(e, aO) == base.F64_lt(d, aO) {
		P = e
		k = O
		goto m
	}
	P = base.F64_add(d, e)
	k = base.F64_add(O, float64(-1))
m:
	if base.F64_eq(k, float64(0)) != 0 {
		goto K
	}
	Q = base.F64_floor(k)
	if base.F64_gt(base.F64_sub(k, Q), float64(0.5)) == 0 {
		R = Q
		goto n
	}
	R = base.F64_add(Q, float64(1))
n:
	*(*float64)(unsafe.Add(a, uint32(g)+8)) = P
	*(*float64)(unsafe.Add(a, uint32(g))) = R
	aL = 17035134
	L = 0
	br = m.G0
	b = br - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aL
	s = Fn4648(m, aL, L)
	a = m.M
	if s < L {
		t = L
		goto f
	}
	if s != 0 {
		goto L
	}
	t = 20198636
f:
	m.G0 = b + 16
	f = t
	goto a
A:
	bf = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(bf+87))))
	if bg&1 == 0 {
		goto M
	}
	bh = m.G0
	o = bh - 16
	m.G0 = o
	if l1 != 0 {
		goto N
	}
	Fn4147(m, 16960771, 3573)
	a = m.M
	i = float64(-1)
d:
	m.G0 = o + 16
	if base.F64_ne(i, float64(-1)) != 0 {
		N = i
		goto B
	}
	au = 0
	bn = *(*int32)(unsafe.Add(a, _consts[0]))
	av = *(*int32)(unsafe.Add(a, uint32(bn+88)))
	if av == au {
		aw = au
		goto O
	}
	bo = *(*int32)(unsafe.Add(a, uint32(av+4)))
	aw = bo
O:
	if aw == 0 {
		d = float64(-1)
		goto k
	}
	f = 0
	goto a
g:
	G = F
	goto j
x:
	ap = 0
	aq = *(*int32)(unsafe.Add(a, uint32(C+8)))
	if aq < 1 {
		F = ap
		goto g
	}
	E = C + 16
	ar = aq
P:
	be = *(*int32)(unsafe.Add(a, uint32(E)))
	if be == an {
		goto Q
	}
	as = ar + -1
	if as == 0 {
		F = ap
		goto g
	}
	E = E + 4
	ar = as
	goto P
R:
	F = 0
	goto g
z:
	ao = *(*int32)(unsafe.Add(a, uint32(D+128)))
	if ao != 0 {
		D = ao
		goto y
	}
	goto R
Q:
	G = 1
	goto j
M:
	ax = 20199428
	ay = *(*int32)(unsafe.Add(a, _consts[19]))
	if 1073741823 < ay {
		f = ax
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[19])) = ay + 1
	f = ax
	goto a
N:
	bi = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(bi+87))))
	if bj&1 == 0 {
		bk = *(*int32)(unsafe.Add(a, _consts[12]))
		Fn4116(m, bk, 16951298)
		a = m.M
		i = float64(-1)
		goto d
	}
	at = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if !(15 < uint32(at)) {
		bl = *(*int32)(unsafe.Add(a, uint32(l1+12)))
		i = base.F64_convert_i32_s(bl * (1 - at&3))
		goto d
	}
	bz = Fn1695(m, l1, o+8)
	a = m.M
	aQ = *(*int64)(unsafe.Add(a, uint32(o)+8))
	if !(aQ < 1025) {
		bm = *(*int32)(unsafe.Add(a, _consts[20]))
		Fn4116(m, bm, 16802109)
		a = m.M
		i = float64(-1)
		goto d
	}
	bA = Fn12583(m, bz, base.I32_wrap_i64(aQ))
	a = m.M
	i = bA
	goto d
I:
	aR = j << 1
	if uint64(S) < uint64(aR) {
		goto S
	}
	if aR == S {
		goto T
	}
	aN = c
U:
	e = aN
	goto c
S:
	aA = base.I32_wrap_i64(int64(uint64(l)>>52)) & 2047
	if H != 0 {
		goto V
	}
	aB = 0
	aS = j << 12
	if aS < 0 {
		I = aB
		goto W
	}
	aT = aS
	aC = aB
X:
	aD = aC + -1
	aU = aT << 1
	if -1 < aU {
		aT = aU
		aC = aD
		goto X
	}
	I = aD
W:
	T = j << (uint(base.I64_extend_i32_u(1-I)) % 64)
	p = I
Y:
	if aA != 0 {
		goto Z
	}
	aE = 0
	aV = l << 12
	if aV < 0 {
		J = aE
		goto aa
	}
	aW = aV
	aF = aE
ab:
	aG = aF + -1
	aX = aW << 1
	if -1 < aX {
		aW = aX
		aF = aG
		goto ab
	}
	J = aG
aa:
	U = l << (uint(base.I64_extend_i32_u(1-J)) % 64)
	q = J
ac:
	if p <= q {
		X = T
		K = p
		goto o
	}
	V = T
	aH = p
ad:
	W = V - U
	if W < 0 {
		aY = V
		goto p
	}
	if W != 0 {
		aY = W
		goto p
	}
	e = base.F64_mul(c, float64(0))
	goto c
T:
	aN = base.F64_mul(c, float64(0))
	goto U
V:
	T = j&4503599627370495 | 4503599627370496
	p = H
	goto Y
Z:
	U = l&4503599627370495 | 4503599627370496
	q = aA
	goto ac
o:
	Y = X - U
	if Y < 0 {
		u = X
		goto q
	}
	if Y != 0 {
		u = Y
		goto q
	}
	e = base.F64_mul(c, float64(0))
	goto c
ae:
	X = aZ
	K = q
	goto o
p:
	aZ = aY << 1
	aI = aH + -1
	if q < aI {
		V = aZ
		aH = aI
		goto ad
	}
	goto ae
q:
	if 4503599627370495 < uint64(u) {
		aa = u
		r = K
		goto af
	}
	Z = u
	aJ = K
ag:
	aK = aJ + -1
	a0 = Z << 1
	if uint64(Z) < 2251799813685248 {
		Z = a0
		aJ = aK
		goto ag
	}
	aa = a0
	r = aK
af:
	if r < 1 {
		goto ah
	}
	a1 = aa + -4503599627370496 | base.I64_extend_i32_u(r)<<52
ai:
	e = base.F64_reinterpret_i64(a1 | j&int64(-9223372036854775807-1))
	goto c
ah:
	a1 = int64(uint64(aa) >> (uint(base.I64_extend_i32_u(1-r)) % 64))
	goto ai
J:
	P = base.F64_copysign(float64(0), d)
	k = O
	goto m
K:
	R = base.F64_copysign(float64(0), base.F64_div(c, d))
	goto n
L:
	bs = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bs
	if s == 1 {
		bt = Fn4649(m, b+8, b+4)
		a = m.M
		t = bt
		goto f
	}
	bu = Fn4650(m, b+8, b+4, 0, s)
	a = m.M
	t = bu
	goto f
}
func Fn1542(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, aG, b, aH, c, F, G, H, aI, I, aJ, aK, l, J, t, K int32
	var u, v, L, N, O, w, P, aL, Q, x, y, aM, z, R, A, aN int32
	var S, aO, g, T, aP, B, C, U, V, h, aQ, aR, W, X, Y, aS int32
	var Z, aT, aU, n, aa, aV, aW, d, D, aX, aY, aZ, ab, ac, e, a0 int32
	var ad, ae, a1, af, a2, ag, ah, a3, ai, aj, ak, a4, i, al, am, an int32
	var o, p, E, j, a5, ao, ap, a6, k, aq, ar, q, as, at, r, au int32
	var av, aw, ax, ay, a7, a8, az, a9, aA, ba, aB, bb, aC, s, aD, aE int32
	var bc, aF int32
	_ = a3
	f = 0
	aG = m.G0
	b = aG - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	aH = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	c = *(*int32)(unsafe.Add(a, uint32(aH+3848)))
	if c == 0 {
		aF = f
		goto q
	}
	F = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < F {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = F + 1
r:
	G = b + 12
	H = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if H == 20190240 {
		goto s
	}
	if H != 20193232 {
		goto t
	}
s:
	aI = Fn1799(m, c, l1, G)
	a = m.M
	l = aI
d:
	if l < 1 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(b)+12))
	t = *(*int32)(unsafe.Add(a, uint32(J+4)))
	if t == 20198044 {
		z = J
		goto u
	}
	K = 20198044
	u = *(*int32)(unsafe.Add(a, uint32(t+172)))
	if u != 0 {
		goto v
	}
	v = t
w:
	if v != K {
		goto x
	}
	y = 1
m:
	if y == 0 {
		goto a
	}
	aM = *(*int32)(unsafe.Add(a, uint32(b)+12))
	z = aM
u:
	R = 8
	A = *(*int32)(unsafe.Add(a, uint32(z+R)))
	aN = Fn2158(m, z, 20281556, b+R)
	a = m.M
	if aN < 0 {
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aO = m.G0
	g = aO - 16
	m.G0 = g
	if S != 0 {
		goto y
	}
	h = 0
b:
	m.G0 = g + 16
	if h != 0 {
		goto a
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	aR = *(*int32)(unsafe.Add(a, uint32(aQ+3848)))
	if c != aR {
		goto a
	}
	W = 4
	X = b + W
	Y = *(*int32)(unsafe.Add(a, uint32(c+W)))
	if Y == 20190240 {
		goto z
	}
	if Y != 20193232 {
		goto A
	}
z:
	aS = Fn1799(m, c, l1, X)
	a = m.M
	n = aS
e:
	if n < 1 {
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aV = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if aa != aV {
		k = aa
		goto B
	}
	aW = m.G0
	d = aW - 16
	m.G0 = d
	D = *(*int32)(unsafe.Add(a, uint32(A+4)))
	if D == 20193232 {
		goto f
	}
	aX = *(*int32)(unsafe.Add(a, uint32(D+84)))
	if aX&536870912 != 0 {
		goto f
	}
	aY = Fn2627(m, D, 20193232)
	a = m.M
	if aY != 0 {
		goto f
	}
	Fn4147(m, 16960634, 2568)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	E = -1
n:
	m.G0 = d + 16
	if E < 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	if j == 0 {
		goto a
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(j+4)))
	if a5 != 20187136 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	ao = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ao {
		goto a
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ap
	if ap != 0 {
		goto a
	}
	Fn2144(m, j)
	a = m.M
a:
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	k = a6
B:
	if k == 0 {
		goto g
	}
	aq = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aq {
		goto g
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ar
	if ar != 0 {
		goto g
	}
	Fn2144(m, k)
	a = m.M
g:
	q = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if q == 0 {
		goto h
	}
	as = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < as {
		goto h
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = at
	if at != 0 {
		goto h
	}
	Fn2144(m, q)
	a = m.M
h:
	r = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if r == 0 {
		goto i
	}
	au = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < au {
		goto i
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = av
	if av != 0 {
		goto i
	}
	Fn2144(m, r)
	a = m.M
i:
	aw = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aw {
		goto o
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ax
	if ax != 0 {
		goto o
	}
	Fn2144(m, c)
	a = m.M
o:
	ay = 0
	a7 = *(*int32)(unsafe.Add(a, _consts[24]))
	a8 = *(*int32)(unsafe.Add(a, _consts[0]))
	az = *(*int32)(unsafe.Add(a, uint32(a8+88)))
	if az == ay {
		aA = ay
		goto C
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(az+4)))
	aA = a9
C:
	ba = Fn4118(m, aA, a7)
	a = m.M
	if ba == 0 {
		goto c
	}
	aB = 0
	bb = *(*int32)(unsafe.Add(a, _consts[0]))
	aC = bb + 88
	s = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = aB
	if s == aB {
		goto c
	}
	aD = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aD {
		goto c
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aE
	if aE != 0 {
		goto c
	}
	Fn2144(m, s)
	a = m.M
c:
	bc = *(*int32)(unsafe.Add(a, uint32(b)))
	aF = bc
q:
	m.G0 = b + 16
	return aF
t:
	I = Fn504(m, c, l1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(G))) = I
	if I != 0 {
		l = 1
		goto d
	}
	aJ = *(*int32)(unsafe.Add(a, _consts[25]))
	aK = Fn4122(m, aJ)
	a = m.M
	if aK == 0 {
		l = -1
		goto d
	}
	Fn4127(m)
	a = m.M
	l = 0
	goto d
j:
	y = x
	goto m
v:
	N = 0
	O = *(*int32)(unsafe.Add(a, uint32(u+8)))
	if O < 1 {
		x = N
		goto j
	}
	w = u + 16
	P = O
D:
	aL = *(*int32)(unsafe.Add(a, uint32(w)))
	if aL == K {
		goto E
	}
	Q = P + -1
	if Q == 0 {
		x = N
		goto j
	}
	w = w + 4
	P = Q
	goto D
F:
	x = 0
	goto j
x:
	L = *(*int32)(unsafe.Add(a, uint32(v+128)))
	if L != 0 {
		v = L
		goto w
	}
	goto F
E:
	y = 1
	goto m
y:
	T = Fn2158(m, S, 20282980, g+12)
	a = m.M
	if T < 1 {
		h = T
		goto b
	}
	aP = *(*int32)(unsafe.Add(a, uint32(g)+12))
	B = Fn2163(m, aP)
	a = m.M
	C = *(*int32)(unsafe.Add(a, uint32(g)+12))
	U = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < U {
		h = B
		goto b
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = V
	if V != 0 {
		h = B
		goto b
	}
	Fn2144(m, C)
	a = m.M
	h = B
	goto b
A:
	Z = Fn504(m, c, l1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(X))) = Z
	if Z != 0 {
		n = 1
		goto e
	}
	aT = *(*int32)(unsafe.Add(a, _consts[25]))
	aU = Fn4122(m, aT)
	a = m.M
	if aU == 0 {
		n = -1
		goto e
	}
	Fn4127(m)
	a = m.M
	n = 0
	goto e
f:
	aZ = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	if aZ != 20225472 {
		goto G
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l2+12)))
	if ab != -1 {
		ak = ab
		goto p
	}
G:
	ac = Fn2165(m, l2)
	a = m.M
	if ac != -1 {
		ak = ac
		goto p
	}
	e = Fn4125(m)
	a = m.M
	a0 = *(*int32)(unsafe.Add(a, uint32(e+4)))
	ad = *(*int32)(unsafe.Add(a, _consts[12]))
	if a0 == ad {
		goto H
	}
	Fn4105(m, e)
	a = m.M
k:
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	E = -1
	goto n
p:
	a4 = Fn1781(m, A, l2, ak, d+12)
	a = m.M
	if a4 != -3 {
		goto I
	}
	o = 0
	p = -1
l:
	*(*int32)(unsafe.Add(a, uint32(b))) = o
	E = p
	goto n
H:
	ae = *(*int32)(unsafe.Add(a, uint32(A+4)))
	if ae != 20193232 {
		goto J
	}
	ag = 17036955
	ah = ad
K:
	*(*int32)(unsafe.Add(a, uint32(d))) = l2
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = e
	a3 = Fn4103(m, ah, ag, d)
	a = m.M
	ai = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ai {
		goto k
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aj
	if aj != 0 {
		goto k
	}
	Fn2144(m, e)
	a = m.M
	goto k
J:
	a1 = Fn2627(m, ae, 20193232)
	a = m.M
	if a1 != 0 {
		goto L
	}
	af = 17036996
M:
	a2 = *(*int32)(unsafe.Add(a, _consts[12]))
	ag = af
	ah = a2
	goto K
L:
	af = 17036955
	goto M
I:
	i = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if i == 0 {
		al = 0
		o = al
		p = al
		goto l
	}
	am = 1
	an = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < an {
		o = i
		p = am
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = an + 1
	o = i
	p = am
	goto l
}
func Fn1572(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ar, h, z, as, at, au, av, aw, A, ax, ay, f, B, i, j, az int32
	var aA, C, D, o, E, F, aB, aC, G, H, c, I, aD, d, aE, J int32
	var K, L, N, p, O, aF, P, aG, Q, k, l, aH, aI, R, b, aJ int32
	var S, T, U, V, q, W, aK, X, aL, Y, Z, aa, aM, ab, e, ac int32
	var ad, r, aN, s, t, ae, af, u, ag, aO, n, ah, ai, aP, aj, ak int32
	var al, aQ, v, w, am, an, x, ao, aR, y, ap, aq, g int32
	_ = aw
	ar = m.G0
	h = ar - 16
	m.G0 = h
	z = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	as = int32(*(*uint8)(unsafe.Add(a, uint32(z+87))))
	if as&2 != 0 {
		goto e
	}
	at = *(*int32)(unsafe.Add(a, uint32(z+12)))
	*(*int32)(unsafe.Add(a, uint32(h))) = at
	au = 0
	av = *(*int32)(unsafe.Add(a, _consts[12]))
	aw = Fn4103(m, av, 16788123, h)
	a = m.M
	g = au
a:
	m.G0 = h + 16
	return g
e:
	A = 8
	ax = *(*int32)(unsafe.Add(a, uint32(l1+A)))
	ay = *(*int32)(unsafe.Add(a, uint32(l0+A)))
	f = ax + ay
	if f != 0 {
		goto f
	}
	B = 0
	i = *(*int32)(unsafe.Add(a, _consts[7]))
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[26])))
	if j == B {
		goto g
	}
	az = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[26]))) = az
	aA = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[27]))) = aA + -1
	Fn2197(m, j)
	a = m.M
	d = j
h:
	aE = 0
	J = *(*int32)(unsafe.Add(a, _consts[7]))
	K = *(*int32)(unsafe.Add(a, uint32(J+3836)))
	L = K + 4
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	p = d + -8
	*(*int32)(unsafe.Add(a, uint32(N))) = p
	O = d + -4
	aF = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(O))) = N | aF&3
	*(*int32)(unsafe.Add(a, uint32(d+16))) = aE
	*(*int64)(unsafe.Add(a, uint32(d+8))) = 0
	P = J + 3824
	aG = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(P))) = aG + 1
	*(*int32)(unsafe.Add(a, uint32(p))) = K
	*(*int32)(unsafe.Add(a, uint32(L))) = p
	g = d
	goto a
f:
	Q = 0
	k = *(*int32)(unsafe.Add(a, _consts[7]))
	l = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[26])))
	if l == Q {
		goto i
	}
	aH = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[26]))) = aH
	aI = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[27]))) = aI + -1
	Fn2197(m, l)
	a = m.M
	b = l
j:
	aJ = 0
	S = *(*int32)(unsafe.Add(a, _consts[7]))
	T = *(*int32)(unsafe.Add(a, uint32(S+3836)))
	U = T + 4
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	q = b + -8
	*(*int32)(unsafe.Add(a, uint32(V))) = q
	W = b + -4
	aK = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(W))) = V | aK&3
	*(*int32)(unsafe.Add(a, uint32(b+16))) = aJ
	*(*int64)(unsafe.Add(a, uint32(b+8))) = 0
	X = S + 3824
	aL = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(X))) = aL + 1
	*(*int32)(unsafe.Add(a, uint32(q))) = T
	*(*int32)(unsafe.Add(a, uint32(U))) = q
	if 536870911 < uint32(f) {
		goto k
	}
	Y = Fn2362(m, f<<2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b+12))) = Y
	if Y != 0 {
		goto l
	}
k:
	Z = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < Z {
		goto b
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = aa
	if aa != 0 {
		goto b
	}
	Fn2144(m, b)
	a = m.M
b:
	aM = Fn4137(m)
	a = m.M
	e = aM
m:
	if e != 0 {
		goto n
	}
	g = 0
	goto a
g:
	C = 20187664
	D = 0
	o = *(*int32)(unsafe.Add(a, _consts[28]))
	E = *(*int32)(unsafe.Add(a, _consts[29]))
	if o&4 == D {
		H = E
		goto o
	}
	F = *(*int32)(unsafe.Add(a, _consts[30]))
	aB = *(*int32)(unsafe.Add(a, uint32(F+16)))
	aC = *(*int32)(unsafe.Add(a, uint32(F+12)))
	G = aB + aC
	H = E + G<<2 + (G+3)&-4 + 4
o:
	c = Fn4221(m, H, (int32(uint32(o)>>14)&1+base.B2i32(o&24 != D))<<3)
	a = m.M
	if c == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c+4))) = C
	I = *(*int32)(unsafe.Add(a, _consts[31]))
	if 1073741823 < I {
		goto p
	}
	*(*int32)(unsafe.Add(a, _consts[31])) = I + 1
p:
	Fn2197(m, c)
	a = m.M
	aD = int32(*(*uint8)(unsafe.Add(a, _consts[28])))
	if aD&4 == 0 {
		goto c
	}
	Fn1893(m, c, C)
	a = m.M
c:
	if c == 0 {
		g = B
		goto a
	}
	d = c
	goto h
n:
	ac = *(*int32)(unsafe.Add(a, uint32(e+12)))
	ad = l0 + 8
	r = *(*int32)(unsafe.Add(a, uint32(ad)))
	if r < 1 {
		aj = ac
		ak = r
		goto q
	}
	aN = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	s = aN
	t = ac
	ae = 0
	af = r
r:
	u = *(*int32)(unsafe.Add(a, uint32(s)))
	ag = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ag {
		n = af
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = ag + 1
	aO = *(*int32)(unsafe.Add(a, uint32(ad)))
	n = aO
s:
	*(*int32)(unsafe.Add(a, uint32(t))) = u
	ah = 4
	ai = ae + 1
	if ai < n {
		s = s + ah
		t = t + ah
		ae = ai
		af = n
		goto r
	}
	aP = *(*int32)(unsafe.Add(a, uint32(e+12)))
	aj = aP
	ak = n
q:
	al = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if al < 1 {
		goto t
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	v = aQ
	w = aj + ak<<2
	am = 0
	an = al
u:
	x = *(*int32)(unsafe.Add(a, uint32(v)))
	ao = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ao {
		y = an
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = ao + 1
	aR = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	y = aR
v:
	*(*int32)(unsafe.Add(a, uint32(w))) = x
	ap = 4
	aq = am + 1
	if aq < y {
		v = v + ap
		w = w + ap
		am = aq
		an = y
		goto u
	}
t:
	*(*int32)(unsafe.Add(a, uint32(e+8))) = f
	g = e
	goto a
d:
	e = ab
	goto m
i:
	R = Fn4220(m, 20187664)
	a = m.M
	if R == 0 {
		ab = Q
		goto d
	}
	b = R
	goto j
l:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = f
	ab = b
	goto d
}
func Fn1819(m *base.Module, l0 int32) {
	a := m.M
	var am, d, an, ao, b, c, x, y, ap, e, z, A, f, B, C, D int32
	var E, F, G, t, H, I, g, u, J, aq, K, L, ar, v, N, h int32
	var O, P, Q, R, i, S, j, T, U, V, W, w, as, X, k, at int32
	var l, Y, n, Z, aa, o, ab, ac, ad, p, ae, q, af, ag, r, ah int32
	var ai, aj, au, av, s, ak, aw, ax int32
	var ay, al, az int64
	am = m.G0
	d = am - 128
	m.G0 = d
	an = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(an+87))))
	if ao&32 == 0 {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	if b == 20193444 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l0+16))))
	if x == 0 {
		goto k
	}
	y = 0
	Fn1789(m, x, 4, l0, y, y)
	a = m.M
k:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = 0
	if c != 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l0+24))) = 20193444
m:
	w = *(*int32)(unsafe.Add(a, uint32(b)))
	if w < 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = w + -1
	if w != 1 {
		goto b
	}
	as = int32(*(*uint8)(unsafe.Add(a, uint32(b+5))))
	X = int32(1) << (uint(as) % 32)
	k = *(*int32)(unsafe.Add(a, uint32(b+16)))
	at = int32(*(*uint8)(unsafe.Add(a, uint32(b+6))))
	if at == 0 {
		goto n
	}
	if k < 1 {
		goto c
	}
	l = int32(int64(X)+int64(b)) + 24
	Y = k
o:
	n = *(*int32)(unsafe.Add(a, uint32(l+-4)))
	if n == 0 {
		goto d
	}
	Z = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < Z {
		goto d
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aa
	if aa != 0 {
		goto d
	}
	Fn2144(m, n)
	a = m.M
d:
	o = *(*int32)(unsafe.Add(a, uint32(l)))
	if o == 0 {
		goto e
	}
	ab = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ab {
		goto e
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ac
	if ac != 0 {
		goto e
	}
	Fn2144(m, o)
	a = m.M
e:
	ad = Y + -1
	if ad != 0 {
		l = l + 8
		Y = ad
		goto o
	}
c:
	au = int32(*(*uint8)(unsafe.Add(a, uint32(b+4))))
	if au != 3 {
		goto f
	}
	av = int32(*(*uint8)(unsafe.Add(a, uint32(b+6))))
	if av != 1 {
		goto f
	}
	s = *(*int32)(unsafe.Add(a, _consts[7]))
	ak = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[32])))
	if 79 < uint32(ak) {
		goto f
	}
	aw = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aw
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[32]))) = ak + 1
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[33]))) = b
a:
	m.G0 = d + 128
	return
p:
	ax = 0
	*(*uint8)(unsafe.Add(a, uint32(c+1))) = uint8(ax)
	goto a
l:
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(c+2))))
	if ap == 0 {
		goto q
	}
	e = *(*int32)(unsafe.Add(a, uint32(b+16)))
	if e < 1 {
		goto p
	}
	z = e & 3
	if uint32(e) < 4 {
		H = 0
		goto r
	}
	A = 0
	f = A
	B = A
s:
	C = c + f
	D = 4
	E = C + D
	ay = *(*int64)(unsafe.Add(a, uint32(E)))
	al = 0
	*(*int64)(unsafe.Add(a, uint32(E))) = al
	F = d + f
	*(*int64)(unsafe.Add(a, uint32(F))) = ay
	G = C + 12
	az = *(*int64)(unsafe.Add(a, uint32(G)))
	*(*int64)(unsafe.Add(a, uint32(G))) = al
	*(*int64)(unsafe.Add(a, uint32(F+8))) = az
	t = B + D
	if e&2147483644 != t {
		f = f + 16
		B = t
		goto s
	}
	if z == 0 {
		goto t
	}
	H = t
r:
	I = H << 2
	g = I + c + 4
	u = d + I
	J = z
u:
	aq = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(u))) = aq
	*(*int32)(unsafe.Add(a, uint32(g))) = 0
	K = 4
	L = J + -1
	if L != 0 {
		g = g + K
		u = u + K
		J = L
		goto u
	}
t:
	ar = 0
	*(*uint8)(unsafe.Add(a, uint32(c+1))) = uint8(ar)
	v = d
	N = e
v:
	h = *(*int32)(unsafe.Add(a, uint32(v)))
	if h == 0 {
		goto g
	}
	O = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < O {
		goto g
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = P
	if P != 0 {
		goto g
	}
	Fn2144(m, h)
	a = m.M
g:
	Q = N + -1
	if Q != 0 {
		v = v + 4
		N = Q
		goto v
	}
	goto a
q:
	*(*int32)(unsafe.Add(a, uint32(l0+24))) = 20193444
	*(*int32)(unsafe.Add(a, uint32(l0+28))) = 0
	R = *(*int32)(unsafe.Add(a, uint32(b+16)))
	if R < 1 {
		goto w
	}
	i = c + 4
	S = R
x:
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	T = 0
	*(*int32)(unsafe.Add(a, uint32(i))) = T
	if j == T {
		goto h
	}
	U = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < U {
		goto h
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = V
	if V != 0 {
		goto h
	}
	Fn2144(m, j)
	a = m.M
h:
	W = S + -1
	if W != 0 {
		i = i + 4
		S = W
		goto x
	}
w:
	Fn2365(m, c)
	a = m.M
	goto m
b:
	goto a
n:
	if k < 1 {
		goto c
	}
	p = int32(int64(X)+int64(b)) + 28
	ae = k
y:
	q = *(*int32)(unsafe.Add(a, uint32(p+-4)))
	if q == 0 {
		goto i
	}
	af = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < af {
		goto i
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ag
	if ag != 0 {
		goto i
	}
	Fn2144(m, q)
	a = m.M
i:
	r = *(*int32)(unsafe.Add(a, uint32(p)))
	if r == 0 {
		goto j
	}
	ah = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ah {
		goto j
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ai
	if ai != 0 {
		goto j
	}
	Fn2144(m, r)
	a = m.M
j:
	aj = ae + -1
	if aj != 0 {
		p = p + 12
		ae = aj
		goto y
	}
	goto c
f:
	Fn2365(m, b)
	a = m.M
	goto b
}
func Fn2025(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32) {
	a := m.M
	var N, q, r, g, c, d, s, t, O, h, u, P, i, Q, R, v int32
	var S, w, j, e, x, y, T, z, U, A, B, k, l, C, V, D int32
	var E, F, G, f, n, H, W, I, X, J, Y, b, o, K, p, Z int32
	var L, aa int32
	if l1 == 1 {
		goto d
	}
	N = *(*int32)(unsafe.Add(a, uint32(l0)))
	if N < 1 {
		goto a
	}
	if l8 != 0 {
		goto e
	}
	q = 0
f:
	if l5 != 0 {
		goto g
	}
	r = 0
h:
	g = 4
	c = l3
	d = l6
	s = 0
i:
	if l5 == 0 {
		h = c
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(l5)))
	if t < 0 {
		h = c
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(c)))
	h = O + t
b:
	if l8 == 0 {
		i = d
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(l8)))
	if u < 0 {
		i = d
		goto c
	}
	P = *(*int32)(unsafe.Add(a, uint32(d)))
	i = P + u
c:
	Fn2025(m, l0+g, l1+-1, l2, h, l4+g, r, i, l7+g, q, l9)
	a = m.M
	Q = *(*int32)(unsafe.Add(a, uint32(l7)))
	R = *(*int32)(unsafe.Add(a, uint32(l4)))
	v = s + 1
	S = *(*int32)(unsafe.Add(a, uint32(l0)))
	if v < S {
		c = c + R
		d = d + Q
		s = v
		goto i
	}
a:
	return
d:
	w = *(*int32)(unsafe.Add(a, uint32(l0)))
	if l9 == 0 {
		goto j
	}
	if w < 1 {
		goto a
	}
	if l8 == 0 {
		goto k
	}
	j = l9
	e = l6
	x = 0
l:
	y = *(*int32)(unsafe.Add(a, uint32(l8)))
	if y < 0 {
		z = e
		goto m
	}
	T = *(*int32)(unsafe.Add(a, uint32(e)))
	z = T + y
m:
	if l2 == 0 {
		goto n
	}
	base.MemoryCopy(m, j, z, l2)
n:
	U = *(*int32)(unsafe.Add(a, uint32(l7)))
	A = x + 1
	B = *(*int32)(unsafe.Add(a, uint32(l0)))
	if A < B {
		j = j + l2
		e = e + U
		x = A
		goto l
	}
	F = B
o:
	if F < 1 {
		goto a
	}
	if l5 == 0 {
		goto p
	}
	G = 0
	f = l3
	n = l9
q:
	H = *(*int32)(unsafe.Add(a, uint32(l5)))
	if H < 0 {
		I = f
		goto r
	}
	W = *(*int32)(unsafe.Add(a, uint32(f)))
	I = W + H
r:
	if l2 == 0 {
		goto s
	}
	base.MemoryCopy(m, I, n, l2)
s:
	X = *(*int32)(unsafe.Add(a, uint32(l4)))
	J = G + 1
	Y = *(*int32)(unsafe.Add(a, uint32(l0)))
	if J < Y {
		G = J
		f = f + X
		n = n + l2
		goto q
	}
	goto a
e:
	q = l8 + 4
	goto f
g:
	r = l5 + 4
	goto h
p:
	o = l3
	K = 0
	p = l9
t:
	if l2 == 0 {
		goto u
	}
	base.MemoryCopy(m, o, p, l2)
u:
	Z = *(*int32)(unsafe.Add(a, uint32(l4)))
	L = K + 1
	aa = *(*int32)(unsafe.Add(a, uint32(l0)))
	if L < aa {
		o = o + Z
		K = L
		p = p + l2
		goto t
	}
	goto a
j:
	b = w * l2
	if uint32(l3+b) < uint32(l6) {
		goto v
	}
	if uint32(l3) <= uint32(l6+b) {
		goto w
	}
v:
	if b == 0 {
		goto a
	}
	base.MemoryCopy(m, l3, l6, b)
	return
k:
	k = l9
	l = l6
	C = 0
x:
	if l2 == 0 {
		goto y
	}
	base.MemoryCopy(m, k, l, l2)
y:
	V = *(*int32)(unsafe.Add(a, uint32(l7)))
	D = C + 1
	E = *(*int32)(unsafe.Add(a, uint32(l0)))
	if D < E {
		k = k + l2
		l = l + V
		C = D
		goto x
	}
	F = E
	goto o
w:
	if b == 0 {
		goto a
	}
	base.MemoryCopy(m, l3, l6, b)
	return
}
func Fn2305(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var aD, b, aE, j, d, aF, c, aG, aH, y, z, A, aI, B, J, f int32
	var K, k, L, q, N, g, r, O, P, Q, s, R, S, C, l, T int32
	var U, D, V, W, n, o, p, aJ, t, e, aK, aL, aM, X, aN, i int32
	var aO, aP, aQ, aR, aS, aT, aU, aV, aW, Y, Z, E, aa, ab, aX, ac int32
	var F, ad, ae, aY, h, af, aZ, ag, ah, ai, aj, ak, al, G, am, an int32
	var ao, a0, a1, a2, a3, a4, a5, a6, ap, aq, ar, as, u, H, at, a7 int32
	var v, au, a8, av, a9, aw, ba int32
	var ax, ay, az, aA, bb, bc, bd, be, bf, aB, I, bg, w, x, aC, bh int64
	_, _, _, _ = aS, a0, a1, a2
	aD = m.G0
	b = aD - 32
	m.G0 = b
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(l0+21))))
	if aE != 1 {
		goto c
	}
	j = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	d = b + 8
	aF = m.G0
	c = aF - 32
	m.G0 = c
	ax = 0
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = ax
	*(*int64)(unsafe.Add(a, uint32(d))) = ax
	if uint32(l2+-4194305) < 4290772992 {
		goto a
	}
	aG = *(*int32)(unsafe.Add(a, uint32(l0+112)))
	if aG == 1 {
		goto a
	}
	aH = *(*int32)(unsafe.Add(a, uint32(l0+104)))
	y = aH << 15
	if uint32(l0+y) <= uint32(l1) {
		goto a
	}
	z = l1 - l0
	A = (z + 32767) & -32768
	aI = *(*int32)(unsafe.Add(a, uint32(l0+108)))
	B = aI << 15
	if uint32(B) < uint32(A) {
		goto h
	}
	J = B
i:
	if uint32(z) < uint32(B) {
		goto j
	}
	f = J
k:
	*(*int32)(unsafe.Add(a, uint32(b+28))) = l0 + f
	K = (z + l2) & -32768
	if uint32(K) < uint32(y) {
		goto l
	}
	k = y
m:
	L = k - f
	if uint32(k) < uint32(L) {
		goto n
	}
	q = L
o:
	*(*int32)(unsafe.Add(a, uint32(b+24))) = q
	if uint32(k) <= uint32(f) {
		goto a
	}
	N = 15
	g = int32(uint32(q) >> (uint(N) % 32))
	r = int32(uint32(f) >> (uint(N) % 32))
	if uint32(g+r) < 129 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(c+24))) = q
	*(*int32)(unsafe.Add(a, uint32(c+20))) = l2
	*(*int32)(unsafe.Add(a, uint32(c+16))) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(c))) = r
	Fn2254(m, 17053646, c)
	a = m.M
p:
	if g == 0 {
		goto q
	}
	if g != 128 {
		goto r
	}
	ay = -1
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = ay
	*(*int64)(unsafe.Add(a, uint32(d))) = ay
a:
	m.G0 = c + 32
	n = *(*int32)(unsafe.Add(a, uint32(b)+16))
	o = *(*int32)(unsafe.Add(a, uint32(b)+12))
	p = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if p != 0 {
		t = j
		goto d
	}
	if o != 0 {
		t = j
		goto d
	}
	if n != 0 {
		t = j
		goto d
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+20))
	t = base.B2i32(aJ == 0)
d:
	if t != 0 {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if e == 0 {
		goto c
	}
	aK = *(*int32)(unsafe.Add(a, uint32(l0+56)))
	if aK&p != 0 {
		goto e
	}
	aL = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if o&aL != 0 {
		goto e
	}
	aM = *(*int32)(unsafe.Add(a, uint32(l0+64)))
	if n&aM != 0 {
		goto e
	}
	X = *(*int32)(unsafe.Add(a, uint32(b)+20))
	aN = *(*int32)(unsafe.Add(a, uint32(l0+68)))
	if X&aN == 0 {
		H = X
		goto f
	}
e:
	i = *(*int32)(unsafe.Add(a, uint32(b)+28))
	aO = 0
	aP = *(*int32)(unsafe.Add(a, _consts[34]))
	if aP != 0 {
		goto s
	}
	Fn2216(m, 20205644)
	a = m.M
s:
	aQ = 0
	aR = *(*int32)(unsafe.Add(a, _consts[35]))
	if aR < aQ {
		h = aO
		goto b
	}
	aS = 0
	bb = *(*int64)(unsafe.Add(a, _consts[36]))
	*(*int64)(unsafe.Add(a, _consts[36])) = bb + 1
	bc = *(*int64)(unsafe.Add(a, _consts[37]))
	*(*int64)(unsafe.Add(a, _consts[37])) = bc + base.I64_extend_i32_u(e)
	aT = *(*int32)(unsafe.Add(a, _consts[38]))
	if aT != 0 {
		goto t
	}
	Fn2216(m, 20205444)
	a = m.M
t:
	aU = 0
	aV = *(*int32)(unsafe.Add(a, _consts[39]))
	if aV == aU {
		goto g
	}
	aW = Fn2247(m)
	a = m.M
	if aW != 0 {
		goto g
	}
	Y = 1
	if i == 0 {
		h = Y
		goto b
	}
	if e == 0 {
		h = Y
		goto b
	}
	Z = int32(*(*uint8)(unsafe.Add(a, _consts[40])))
	if Z != 0 {
		goto u
	}
	E = -4096
v:
	if Z != 0 {
		goto w
	}
	aa = 4096
x:
	af = base.B2i32(E&(i+e)-(i+aa+-1)&E < 1)
y:
	if af != 0 {
		goto z
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+20))
	H = aZ
f:
	at = l0 + 40
	a7 = *(*int32)(unsafe.Add(a, uint32(at)))
	v = -1
	*(*int32)(unsafe.Add(a, uint32(at))) = a7 & (p ^ v)
	au = l0 + 44
	a8 = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(au))) = a8 & (o ^ v)
	av = l0 + 48
	a9 = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(av))) = a9 & (n ^ v)
	aw = l0 + 52
	ba = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = ba & (H ^ v)
c:
	m.G0 = b + 32
	return
h:
	J = A
	goto i
j:
	f = A
	goto k
l:
	k = K
	goto m
n:
	q = 0
	goto o
r:
	aA = 0
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = aA
	*(*int64)(unsafe.Add(a, uint32(d))) = aA
	O = d + int32(uint32(f)>>20)<<2
	P = -1
	Q = 32 - r&31
	if uint32(g) < uint32(Q) {
		goto A
	}
	s = Q
B:
	if 31 < uint32(s) {
		goto C
	}
	R = int32(int64(P<<(uint(s)%32))^int64(int32(-1))) << (uint(r) % 32)
D:
	*(*int32)(unsafe.Add(a, uint32(O))) = R
	S = g - s
	if S == 0 {
		goto a
	}
	C = O + 4
	l = S
E:
	T = -1
	U = 32
	if uint32(l) < uint32(U) {
		goto F
	}
	D = U
G:
	if 31 < uint32(l) {
		goto H
	}
	V = int32(int64(T<<(uint(D)%32)) ^ int64(int32(-1)))
I:
	*(*int32)(unsafe.Add(a, uint32(C))) = V
	W = l - D
	if W != 0 {
		C = C + 4
		l = W
		goto E
	}
	goto a
q:
	az = 0
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = az
	*(*int64)(unsafe.Add(a, uint32(d))) = az
	goto a
A:
	s = g
	goto B
C:
	R = P
	goto D
F:
	D = l
	goto G
H:
	V = T
	goto I
z:
	ag = l0 + 60
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	ai = l0 + 56
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	ak = l0 + 64
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	G = *(*int32)(unsafe.Add(a, uint32(b)+20))
	am = l0 + 68
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	ao = (base.I32_popcnt(o&ah) + base.I32_popcnt(aj&p) + base.I32_popcnt(n&al) + base.I32_popcnt(G&an)) << 15
	if e == ao {
		ap = ah
		aq = aj
		ar = al
		as = an
		goto J
	}
	a0 = 0
	bf = *(*int64)(unsafe.Add(a, _consts[41]))
	aB = base.I64_extend_i32_u(e - ao)
	I = bf + aB
	*(*int64)(unsafe.Add(a, _consts[41])) = I
	bg = *(*int64)(unsafe.Add(a, _consts[42]))
	w = bg
K:
	if I <= w {
		goto L
	}
	a1 = 0
	x = *(*int64)(unsafe.Add(a, _consts[42]))
	if x == w {
		goto M
	}
	aC = x
N:
	*(*int64)(unsafe.Add(a, _consts[42])) = aC
	if x != w {
		w = x
		goto K
	}
L:
	a2 = 0
	bh = *(*int64)(unsafe.Add(a, _consts[43]))
	*(*int64)(unsafe.Add(a, _consts[43])) = bh + aB
	a3 = *(*int32)(unsafe.Add(a, uint32(l0+68)))
	a4 = *(*int32)(unsafe.Add(a, uint32(l0+64)))
	a5 = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	a6 = *(*int32)(unsafe.Add(a, uint32(l0+56)))
	ap = a5
	aq = a6
	ar = a4
	as = a3
J:
	u = -1
	*(*int32)(unsafe.Add(a, uint32(am))) = as & (G ^ u)
	*(*int32)(unsafe.Add(a, uint32(ak))) = ar & (n ^ u)
	*(*int32)(unsafe.Add(a, uint32(ag))) = ap & (o ^ u)
	*(*int32)(unsafe.Add(a, uint32(ai))) = aq & (p ^ u)
	H = G
	goto f
b:
	af = h
	goto y
g:
	ab = 0
	if i == 0 {
		h = ab
		goto b
	}
	if e == 0 {
		h = ab
		goto b
	}
	aX = 0
	ac = int32(*(*uint8)(unsafe.Add(a, _consts[40])))
	if ac != 0 {
		goto O
	}
	F = -4096
P:
	if ac != 0 {
		goto Q
	}
	ad = 4096
R:
	ae = F&(i+e) - (i+ad+-1)&F
	if ae < 1 {
		h = aX
		goto b
	}
	aY = 0
	bd = *(*int64)(unsafe.Add(a, _consts[44]))
	*(*int64)(unsafe.Add(a, _consts[44])) = bd + base.I64_extend_i32_u(ae)
	be = *(*int64)(unsafe.Add(a, _consts[45]))
	*(*int64)(unsafe.Add(a, _consts[45])) = be + 1
	h = aY
	goto b
u:
	E = -65536
	goto v
w:
	aa = 65536
	goto x
O:
	F = -65536
	goto P
Q:
	ad = 65536
	goto R
M:
	aC = I
	goto N
}
func Fn2306(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, K, o, v, i, w, b, x, L, N, g, y, z, A, B, p int32
	var q, j, r, O, C, P, Q, d, D, c, e, R, S, E, F, k int32
	var G, H, I, s, t, l, u, T, J, U, V, n, f, W int32
	h = (l0 + -1) & -4194304
	K = *(*int32)(unsafe.Add(a, uint32(h)+112))
	if K != 1 {
		if l0 != 0 {
			o = h
		} else {
			o = 0
		}
		v = *(*int32)(unsafe.Add(a, uint32(o+120)))
		i = *(*int32)(unsafe.Add(a, uint32(l0)))
		w = 60
		b = l0 + i*w
		x = o + 124
		L = *(*int32)(unsafe.Add(a, uint32(h+116)))
		if uint32(x+L*w) <= uint32(b) {
			d = i
		} else {
			N = *(*int32)(unsafe.Add(a, uint32(b+32)))
			if N != 0 {
				d = i
			} else {
				g = *(*int32)(unsafe.Add(a, uint32(b)))
				y = g + i
				if v == 0 {
					d = y
				} else {
					if uint32(g) < 2 {
						p = g
					} else {
						z = g + -1
						A = base.I32_clz(z)
						B = A ^ 31
						if uint32(B) < 3 {
							p = g
						} else {
							p = int32(uint32(z)>>(uint(29-A)%32)) | -4 + B<<2
						}
					}
					q = l1 + p*12
					j = *(*int32)(unsafe.Add(a, uint32(b+48)))
					r = *(*int32)(unsafe.Add(a, uint32(b+52)))
					if r == 0 {
					} else {
						*(*int32)(unsafe.Add(a, uint32(r+48))) = j
					}
					O = *(*int32)(unsafe.Add(a, uint32(q)))
					if b != O {
					} else {
						*(*int32)(unsafe.Add(a, uint32(q))) = j
					}
					if j == 0 {
					} else {
						*(*int32)(unsafe.Add(a, uint32(j+52))) = r
					}
					C = q + 4
					P = *(*int32)(unsafe.Add(a, uint32(C)))
					if b != P {
					} else {
						Q = *(*int32)(unsafe.Add(a, uint32(b+52)))
						*(*int32)(unsafe.Add(a, uint32(C))) = Q
					}
					*(*int64)(unsafe.Add(a, uint32(b+48))) = 0
					*(*int32)(unsafe.Add(a, uint32(b+32))) = 1
					d = y
				}
			}
		}
		if uint32(x) < uint32(l0) {
			D = *(*int32)(unsafe.Add(a, uint32(l0+-56)))
			c = l0 - D
			e = c + -60
			R = *(*int32)(unsafe.Add(a, uint32(c+-28)))
			if R == 0 {
				*(*int32)(unsafe.Add(a, uint32(l0+4))) = D + 60
				S = *(*int32)(unsafe.Add(a, uint32(e)))
				E = 0
				*(*int32)(unsafe.Add(a, uint32(l0))) = E
				F = S + d
				if v == E {
					n = F
					f = e
				} else {
					k = *(*int32)(unsafe.Add(a, uint32(e)))
					if uint32(k) < 2 {
						s = k
					} else {
						G = k + -1
						H = base.I32_clz(G)
						I = H ^ 31
						if uint32(I) < 3 {
							s = k
						} else {
							s = int32(uint32(G)>>(uint(29-H)%32)) | -4 + I<<2
						}
					}
					t = l1 + s*12
					l = *(*int32)(unsafe.Add(a, uint32(c+-12)))
					u = *(*int32)(unsafe.Add(a, uint32(c+-8)))
					if u == 0 {
					} else {
						*(*int32)(unsafe.Add(a, uint32(u+48))) = l
					}
					T = *(*int32)(unsafe.Add(a, uint32(t)))
					if e != T {
					} else {
						*(*int32)(unsafe.Add(a, uint32(t))) = l
					}
					if l == 0 {
					} else {
						*(*int32)(unsafe.Add(a, uint32(l+52))) = u
					}
					J = t + 4
					U = *(*int32)(unsafe.Add(a, uint32(J)))
					if e != U {
					} else {
						V = *(*int32)(unsafe.Add(a, uint32(c+-8)))
						*(*int32)(unsafe.Add(a, uint32(J))) = V
					}
					*(*int64)(unsafe.Add(a, uint32(c+-12))) = 0
					*(*int32)(unsafe.Add(a, uint32(c+-28))) = 1
					n = F
					f = e
				}
			} else {
				n = d
				f = l0
			}
		} else {
			n = d
			f = l0
		}
		W = base.I32_div_s(f-(f+-1)&-4194304+-124, int32(60))
		Fn2386(m, h, W, n, 1, l1)
		a = m.M
		return f
	}
	*(*int32)(unsafe.Add(a, uint32(l0+32))) = 0
	return l0
}
func Fn2403(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var n, Q, o, R, q, S, f, T, U, r, s, b, V, g, W, X int32
	var t, u, d, v, w, h, Y, Z, x, y, e, aa, ab, z, A, B int32
	var C, D, E, F, ac, i, ad, ae, G, H, p, j, k, l, I, J int32
	var K, L, N, O, P, af, ag, ah, ai, aj, c int32
	_ = aj
	n = 0
	Q = m.G0
	o = Q - 16
	m.G0 = o
	switch l2 {
	case 0:
		goto q
	case 1:
		goto r
	case 2:
		q = n
		goto e
	case 3:
		goto s
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = l2
	ah = 0
	ai = *(*int32)(unsafe.Add(a, _consts[12]))
	aj = Fn4103(m, ai, 16937544, o)
	a = m.M
	c = ah
a:
	m.G0 = o + 16
	return c
q:
	af = 0
	ag = *(*int32)(unsafe.Add(a, _consts[12]))
	Fn4116(m, ag, 17003001)
	a = m.M
	c = af
	goto a
b:
	c = 0
	goto a
d:
	I = Fn2416(m, l0, k, j, l)
	a = m.M
	if I != 0 {
		c = I
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < J {
		goto f
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = K
	if K != 0 {
		goto f
	}
	Fn2144(m, k)
	a = m.M
f:
	L = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < L {
		goto g
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = N
	if N != 0 {
		goto g
	}
	Fn2144(m, j)
	a = m.M
g:
	O = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < O {
		goto b
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = P
	if P != 0 {
		goto b
	}
	Fn2144(m, l)
	a = m.M
	goto b
r:
	ac = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = Fn507(m, ac)
	a = m.M
	if i != 0 {
		goto t
	}
	p = 0
h:
	if p == 0 {
		goto b
	}
	j = p
	k = 20252432
	l = 20252448
	goto d
e:
	S = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = Fn507(m, S)
	a = m.M
	if f != 0 {
		goto u
	}
	b = 0
i:
	if b == 0 {
		goto b
	}
	V = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	g = Fn507(m, V)
	a = m.M
	if g != 0 {
		goto v
	}
	d = 0
j:
	if d != 0 {
		goto w
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < v {
		c = n
		goto a
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = w
	if w != 0 {
		c = n
		goto a
	}
	Fn2144(m, b)
	a = m.M
	c = 0
	goto a
s:
	R = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	q = R
	goto e
u:
	T = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if T == 20189268 {
		b = f
		goto i
	}
	U = Fn1647(m, f)
	a = m.M
	r = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < r {
		goto k
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = s
	if s != 0 {
		goto k
	}
	Fn2144(m, f)
	a = m.M
k:
	b = U
	goto i
w:
	if q == 0 {
		goto x
	}
	h = Fn507(m, q)
	a = m.M
	if h != 0 {
		goto y
	}
	e = 0
l:
	if e == 0 {
		goto c
	}
	aa = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if aa&3 != 1 {
		j = d
		k = b
		l = e
		goto d
	}
	ab = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4116(m, ab, 16875870)
	a = m.M
	z = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < z {
		goto c
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = A
	if A != 0 {
		goto c
	}
	Fn2144(m, e)
	a = m.M
c:
	C = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < C {
		goto m
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = D
	if D != 0 {
		goto m
	}
	Fn2144(m, b)
	a = m.M
m:
	E = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < E {
		c = n
		goto a
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = F
	if F != 0 {
		c = n
		goto a
	}
	Fn2144(m, d)
	a = m.M
	c = 0
	goto a
v:
	W = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if W == 20189268 {
		d = g
		goto j
	}
	X = Fn1647(m, g)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < t {
		goto n
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = u
	if u != 0 {
		goto n
	}
	Fn2144(m, g)
	a = m.M
n:
	d = X
	goto j
x:
	B = Fn1648(m, 1)
	a = m.M
	if B != 0 {
		j = d
		k = b
		l = B
		goto d
	}
	goto c
y:
	Y = *(*int32)(unsafe.Add(a, uint32(h+4)))
	if Y == 20189268 {
		e = h
		goto l
	}
	Z = Fn1647(m, h)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < x {
		goto o
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = y
	if y != 0 {
		goto o
	}
	Fn2144(m, h)
	a = m.M
o:
	e = Z
	goto l
t:
	ad = *(*int32)(unsafe.Add(a, uint32(i+4)))
	if ad == 20189268 {
		p = i
		goto h
	}
	ae = Fn1647(m, i)
	a = m.M
	G = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < G {
		goto p
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = H
	if H != 0 {
		goto p
	}
	Fn2144(m, i)
	a = m.M
p:
	p = ae
	goto h
}
func Fn2492(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var r, ad, d, s, t, u, v, w, x, y, ae, z, af, A, B, ag int32
	var C, ah, D, E, ai, F, aj, G, b, c, e, f, H, I, g, h int32
	var J, K, L, i, N, ak, O, j, k, P, Q, l, n, R, S, T int32
	var o, U, al, V, p, q, W, X, am, Y, an, Z, aa, ab int32
	var ao, ap, aq, ar, as, at, au, av, aw, ax, ay, az, aA, aB, ac, aC int64
	var aD, aE, aF, aG, aH, aI, aJ int64
	r = 0
	ad = m.G0
	d = ad - 64
	m.G0 = d
	s = 20
	t = l1 + s
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	v = l0 + s
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(v))) = r
	x = 8
	y = l0 + x
	ae = *(*int32)(unsafe.Add(a, uint32(y)))
	z = l1 + x
	af = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(y))) = af
	A = 12
	B = l0 + A
	ag = *(*int32)(unsafe.Add(a, uint32(B)))
	C = l1 + A
	ah = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(B))) = ah
	D = 16
	E = l0 + D
	ai = *(*int32)(unsafe.Add(a, uint32(E)))
	F = l1 + D
	aj = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(E))) = aj
	*(*int32)(unsafe.Add(a, uint32(t))) = r
	*(*int32)(unsafe.Add(a, uint32(z))) = ae
	*(*int32)(unsafe.Add(a, uint32(C))) = ag
	*(*int32)(unsafe.Add(a, uint32(F))) = ai
	G = 32
	b = l1 + G
	c = l0 + G
	if w == c {
		goto f
	}
	e = w
g:
	if u == b {
		goto h
	}
	f = u
i:
	if f == c {
		goto j
	}
	if e != b {
		goto k
	}
j:
	ao = *(*int64)(unsafe.Add(a, uint32(c)+56))
	ap = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(c)+48))
	ar = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(c)+40))
	at = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = at
	au = *(*int64)(unsafe.Add(a, uint32(c)+32))
	av = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(c)+24))
	ax = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(c)+16))
	az = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(c)+8))
	aB = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = aB
	ac = *(*int64)(unsafe.Add(a, uint32(c)))
	aC = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(c))) = aC
	*(*int64)(unsafe.Add(a, uint32(d)+56)) = ao
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = aq
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = as
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = au
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = aw
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = ay
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = aA
	*(*int64)(unsafe.Add(a, uint32(d))) = ac
	*(*int64)(unsafe.Add(a, uint32(b))) = ac
	aD = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(d)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(d)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(d)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aJ
k:
	H = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	I = 20214160
	g = *(*int32)(unsafe.Add(a, uint32(H+172)))
	if g != 0 {
		goto l
	}
	h = H
m:
	if h != I {
		goto n
	}
	k = 1
c:
	if k == 0 {
		goto d
	}
	P = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	Q = 20214160
	l = *(*int32)(unsafe.Add(a, uint32(P+172)))
	if l != 0 {
		goto o
	}
	n = P
p:
	if n != Q {
		goto q
	}
	q = 1
e:
	if q == 0 {
		goto d
	}
	W = 24
	X = l0 + W
	am = *(*int32)(unsafe.Add(a, uint32(X)))
	Y = l1 + W
	an = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(X))) = an
	*(*int32)(unsafe.Add(a, uint32(Y))) = am
r:
	ab = 20
	*(*int32)(unsafe.Add(a, uint32(l0+ab))) = f
	*(*int32)(unsafe.Add(a, uint32(l1+ab))) = e
	m.G0 = d + 64
	return
f:
	e = b
	goto g
h:
	f = c
	goto i
d:
	Z = 24
	aa = -1
	*(*int32)(unsafe.Add(a, uint32(l0+Z))) = aa
	*(*int32)(unsafe.Add(a, uint32(l1+Z))) = aa
	goto r
a:
	k = j
	goto c
l:
	K = 0
	L = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if L < 1 {
		j = K
		goto a
	}
	i = g + 16
	N = L
s:
	ak = *(*int32)(unsafe.Add(a, uint32(i)))
	if ak == I {
		goto t
	}
	O = N + -1
	if O == 0 {
		j = K
		goto a
	}
	i = i + 4
	N = O
	goto s
u:
	j = 0
	goto a
n:
	J = *(*int32)(unsafe.Add(a, uint32(h+128)))
	if J != 0 {
		h = J
		goto m
	}
	goto u
t:
	k = 1
	goto c
b:
	q = p
	goto e
o:
	S = 0
	T = *(*int32)(unsafe.Add(a, uint32(l+8)))
	if T < 1 {
		p = S
		goto b
	}
	o = l + 16
	U = T
v:
	al = *(*int32)(unsafe.Add(a, uint32(o)))
	if al == Q {
		goto w
	}
	V = U + -1
	if V == 0 {
		p = S
		goto b
	}
	o = o + 4
	U = V
	goto v
x:
	p = 0
	goto b
q:
	R = *(*int32)(unsafe.Add(a, uint32(n+128)))
	if R != 0 {
		n = R
		goto p
	}
	goto x
w:
	q = 1
	goto e
}
func Fn2770(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var aD, c, F, aE, aF, aG, aH, aI, aJ, G, q, H, I, aK, J, K int32
	var b, L, r, s, aL, e, t, aM, aN, aO, N, O, g, aP, P, Q int32
	var aQ, R, aR, S, T, aS, U, V, W, aT, j, X, Y, Z, l, n int32
	var u, v, aa, ab, ac, w, x, aU, f, y, aV, aW, aX, ad, ae, h int32
	var aY, af, ag, aZ, ah, a0, ai, aj, a1, ak, al, am, a2, k, an, ao int32
	var ap, o, p, z, A, aq, ar, as, i, a3, at, a4, au, av, aw, a5 int32
	var B, a6, a7, a8, ax, ay, a9, C, D, az, aA, E, aB, aC, ba, d int32
	_, _, _ = aH, aS, a1
	aD = m.G0
	c = aD - 16
	m.G0 = c
	F = *(*int32)(unsafe.Add(a, uint32(l0+84)))
	if F&512 != 0 {
		goto r
	}
	aE = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	*(*int32)(unsafe.Add(a, uint32(c))) = aE
	aF = 0
	aG = *(*int32)(unsafe.Add(a, _consts[49]))
	aH = Fn4103(m, aG, 17049243, c)
	a = m.M
	d = aF
a:
	m.G0 = c + 16
	return d
r:
	if F&2 == 0 {
		goto s
	}
	aI = *(*int32)(unsafe.Add(a, _consts[7]))
	aJ = *(*int32)(unsafe.Add(a, uint32(l0+180)))
	G = aJ + -1
	q = aI + G*28
	H = q + 91548
	if 10 < uint32(G) {
		goto t
	}
	I = q + 97240
u:
	aK = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[46])))
	if aK == l0 {
		goto v
	}
	J = I
w:
	K = J + 16
x:
	b = *(*int32)(unsafe.Add(a, uint32(K)))
	if b == 0 {
		goto j
	}
	L = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < L {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = L + 1
j:
	r = 20276912
	s = c + 12
	aL = m.G0
	e = aL - 16
	m.G0 = e
	t = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if t == 20193232 {
		goto c
	}
	aM = *(*int32)(unsafe.Add(a, uint32(t+84)))
	if aM&536870912 != 0 {
		goto c
	}
	aN = Fn2627(m, t, 20193232)
	a = m.M
	if aN != 0 {
		goto c
	}
	Fn4147(m, 16960634, 2568)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s))) = 0
	u = -1
k:
	m.G0 = e + 16
	if -1 < u {
		goto y
	}
	v = 0
	aa = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aa {
		d = v
		goto a
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = ab
	if ab == 0 {
		E = v
		goto d
	}
	d = v
	goto a
s:
	K = l0 + 132
	goto x
t:
	I = H
	goto u
v:
	J = H
	goto w
b:
	aB = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aB {
		goto l
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = aC
	if aC != 0 {
		goto l
	}
	Fn2144(m, b)
	a = m.M
l:
	ba = *(*int32)(unsafe.Add(a, uint32(c)+12))
	d = ba
	goto a
d:
	Fn2144(m, b)
	a = m.M
	d = E
	goto a
y:
	ac = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if ac != 0 {
		i = ac
		goto m
	}
	w = 20276948
	x = c + 12
	aU = m.G0
	f = aU - 16
	m.G0 = f
	y = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if y == 20193232 {
		goto e
	}
	aV = *(*int32)(unsafe.Add(a, uint32(y+84)))
	if aV&536870912 != 0 {
		goto e
	}
	aW = Fn2627(m, y, 20193232)
	a = m.M
	if aW != 0 {
		goto e
	}
	Fn4147(m, 16960634, 2568)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(x))) = 0
	z = -1
n:
	m.G0 = f + 16
	if -1 < z {
		goto z
	}
	A = 0
	aq = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aq {
		d = A
		goto a
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = ar
	if ar == 0 {
		E = A
		goto d
	}
	d = A
	goto a
c:
	aO = *(*int32)(unsafe.Add(a, _consts[47]))
	if aO != 20225472 {
		goto A
	}
	N = *(*int32)(unsafe.Add(a, _consts[48]))
	if N != -1 {
		W = N
		goto o
	}
A:
	O = Fn2165(m, r)
	a = m.M
	if O != -1 {
		W = O
		goto o
	}
	g = Fn4125(m)
	a = m.M
	aP = *(*int32)(unsafe.Add(a, uint32(g+4)))
	P = *(*int32)(unsafe.Add(a, _consts[12]))
	if aP == P {
		goto B
	}
	Fn4105(m, g)
	a = m.M
f:
	*(*int32)(unsafe.Add(a, uint32(s))) = 0
	u = -1
	goto k
o:
	aT = Fn1781(m, b, r, W, e+12)
	a = m.M
	if aT != -3 {
		goto C
	}
	l = 0
	n = -1
g:
	*(*int32)(unsafe.Add(a, uint32(s))) = l
	u = n
	goto k
B:
	Q = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if Q != 20193232 {
		goto D
	}
	S = 17036955
	T = P
E:
	*(*int32)(unsafe.Add(a, uint32(e))) = r
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = g
	aS = Fn4103(m, T, S, e)
	a = m.M
	U = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < U {
		goto f
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = V
	if V != 0 {
		goto f
	}
	Fn2144(m, g)
	a = m.M
	goto f
D:
	aQ = Fn2627(m, Q, 20193232)
	a = m.M
	if aQ != 0 {
		goto F
	}
	R = 17036996
G:
	aR = *(*int32)(unsafe.Add(a, _consts[12]))
	S = R
	T = aR
	goto E
F:
	R = 17036955
	goto G
C:
	j = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if j == 0 {
		X = 0
		l = X
		n = X
		goto g
	}
	Y = 1
	Z = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < Z {
		l = j
		n = Y
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = Z + 1
	l = j
	n = Y
	goto g
H:
	aw = 20198636
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aw
	a5 = 20276948
	B = *(*int32)(unsafe.Add(a, uint32(b+4)))
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(B+87))))
	if a6&32 != 0 {
		goto I
	}
	if B == 20193232 {
		goto J
	}
	a7 = Fn2627(m, B, 20193232)
	a = m.M
	if a7 == 0 {
		goto K
	}
J:
	a8 = *(*int32)(unsafe.Add(a, _consts[12]))
	Fn4116(m, a8, 16792923)
	a = m.M
	C = -1
p:
	if -1 < C {
		goto b
	}
	D = 0
	az = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < az {
		d = D
		goto a
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = aA
	if aA != 0 {
		d = D
		goto a
	}
	E = D
	goto d
m:
	a3 = *(*int32)(unsafe.Add(a, uint32(i+4)))
	at = *(*int32)(unsafe.Add(a, uint32(a3+136)))
	if at == 0 {
		goto b
	}
	a4 = m.T0[at].(func(*base.Module, int32, int32, int32) int32)(m, i, 0, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = a4
	au = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < au {
		goto b
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = av
	if av != 0 {
		goto b
	}
	Fn2144(m, i)
	a = m.M
	goto b
z:
	as = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if as == 0 {
		goto H
	}
	i = as
	goto m
e:
	aX = *(*int32)(unsafe.Add(a, _consts[50]))
	if aX != 20225472 {
		goto L
	}
	ad = *(*int32)(unsafe.Add(a, _consts[51]))
	if ad != -1 {
		am = ad
		goto q
	}
L:
	ae = Fn2165(m, w)
	a = m.M
	if ae != -1 {
		am = ae
		goto q
	}
	h = Fn4125(m)
	a = m.M
	aY = *(*int32)(unsafe.Add(a, uint32(h+4)))
	af = *(*int32)(unsafe.Add(a, _consts[12]))
	if aY == af {
		goto M
	}
	Fn4105(m, h)
	a = m.M
h:
	*(*int32)(unsafe.Add(a, uint32(x))) = 0
	z = -1
	goto n
q:
	a2 = Fn1781(m, b, w, am, f+12)
	a = m.M
	if a2 != -3 {
		goto N
	}
	o = 0
	p = -1
i:
	*(*int32)(unsafe.Add(a, uint32(x))) = o
	z = p
	goto n
M:
	ag = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if ag != 20193232 {
		goto O
	}
	ai = 17036955
	aj = af
P:
	*(*int32)(unsafe.Add(a, uint32(f))) = w
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = h
	a1 = Fn4103(m, aj, ai, f)
	a = m.M
	ak = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ak {
		goto h
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = al
	if al != 0 {
		goto h
	}
	Fn2144(m, h)
	a = m.M
	goto h
O:
	aZ = Fn2627(m, ag, 20193232)
	a = m.M
	if aZ != 0 {
		goto Q
	}
	ah = 17036996
R:
	a0 = *(*int32)(unsafe.Add(a, _consts[12]))
	ai = ah
	aj = a0
	goto P
Q:
	ah = 17036955
	goto R
N:
	k = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if k == 0 {
		an = 0
		o = an
		p = an
		goto i
	}
	ao = 1
	ap = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ap {
		o = k
		p = ao
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = ap + 1
	o = k
	p = ao
	goto i
I:
	ax = *(*int32)(unsafe.Add(a, _consts[52]))
	if 1073741823 < ax {
		goto S
	}
	*(*int32)(unsafe.Add(a, _consts[52])) = ax + 1
S:
	ay = *(*int32)(unsafe.Add(a, _consts[11]))
	if 1073741823 < ay {
		goto T
	}
	*(*int32)(unsafe.Add(a, _consts[11])) = ay + 1
T:
	a9 = Fn1792(m, b, a5, aw)
	a = m.M
	C = a9
	goto p
K:
	Fn4147(m, 16960634, 2799)
	a = m.M
	C = -1
	goto p
}
func Fn2826(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ad, b, y, h, i, z, A, ae, f, l, B, af, C, n, o, D int32
	var E, F, p, G, ag, H, q, I, ah, c, ai, aj, J, ak, al, r int32
	var K, s, L, k, N, O, P, Q, t, u, R, S, v, T, U, w int32
	var x, d, V, am, W, X, Y, e, Z, aa, an, ao, ab, ac, j, ap int32
	var g int32
	ad = m.G0
	b = ad - 16
	m.G0 = b
	y = 4
	h = *(*int32)(unsafe.Add(a, uint32(l0+y)))
	i = *(*int32)(unsafe.Add(a, uint32(l1+y)))
	if h == i {
		f = 0
		goto g
	}
	z = 0
	A = *(*int32)(unsafe.Add(a, uint32(i+48)))
	if A == z {
		f = z
		goto g
	}
	ae = *(*int32)(unsafe.Add(a, uint32(A)))
	f = base.B2i32(ae == 1182)
g:
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	B = *(*int32)(unsafe.Add(a, uint32(h+48)))
	if B != 0 {
		goto i
	}
	j = f
d:
	if j != 0 {
		goto j
	}
	g = 20199428
c:
	m.G0 = b + 16
	return g
i:
	af = *(*int32)(unsafe.Add(a, uint32(B)))
	if af != 1182 {
		j = f
		goto d
	}
	C = 0
	if f == C {
		e = C
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(i+172)))
	if n != 0 {
		goto k
	}
	o = i
l:
	if o == h {
		goto e
	}
	D = *(*int32)(unsafe.Add(a, uint32(o+128)))
	if D != 0 {
		o = D
		goto l
	}
	if h == 20217688 {
		goto e
	}
	e = f
b:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l0
	Z = Fn2828(m, l, 20276700, b+8, 2)
	a = m.M
	if Z != 20199428 {
		g = Z
		goto c
	}
	aa = 4
	an = *(*int32)(unsafe.Add(a, uint32(l1+aa)))
	ao = *(*int32)(unsafe.Add(a, uint32(l0+aa)))
	if an == ao {
		g = 20199428
		goto c
	}
	ab = *(*int32)(unsafe.Add(a, _consts[19]))
	if 1073741823 < ab {
		j = e
		goto d
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, _consts[19])) = ac
	if ac != 0 {
		j = e
		goto d
	}
	Fn2144(m, 20199428)
	a = m.M
	j = e
	goto d
e:
	q = 0
	I = 20280600
	ah = m.G0
	c = ah - 16
	m.G0 = c
	ai = Fn2158(m, i, I, c+8)
	a = m.M
	if q <= ai {
		goto m
	}
	d = -1
a:
	m.G0 = c + 16
	if d < 0 {
		g = q
		goto c
	}
	if d == 0 {
		e = f
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
	V = Fn2828(m, l, 20280600, b+8, 2)
	a = m.M
	if V != 20199428 {
		g = V
		goto c
	}
	am = 0
	W = *(*int32)(unsafe.Add(a, _consts[19]))
	if 1073741823 < W {
		e = am
		goto b
	}
	X = 0
	Y = W + -1
	*(*int32)(unsafe.Add(a, _consts[19])) = Y
	if Y != 0 {
		e = X
		goto b
	}
	Fn2144(m, 20199428)
	a = m.M
	e = X
	goto b
k:
	E = 1
	F = *(*int32)(unsafe.Add(a, uint32(n+8)))
	if F < E {
		e = E
		goto b
	}
	p = n + 16
	G = F
n:
	ag = *(*int32)(unsafe.Add(a, uint32(p)))
	if ag == h {
		goto e
	}
	H = G + -1
	if H != 0 {
		p = p + 4
		G = H
		goto n
	}
	e = f
	goto b
m:
	aj = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aj == 0 {
		d = q
		goto a
	}
	J = -1
	ak = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	al = Fn2158(m, ak, I, c+12)
	a = m.M
	if J < al {
		goto o
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)+8))
	K = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < K {
		d = J
		goto a
	}
	s = -1
	L = K + s
	*(*int32)(unsafe.Add(a, uint32(r))) = L
	if L == 0 {
		w = r
		x = s
		goto f
	}
	d = s
	goto a
f:
	Fn2144(m, w)
	a = m.M
	d = x
	goto a
o:
	k = *(*int32)(unsafe.Add(a, uint32(c)+8))
	N = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if N != 0 {
		goto p
	}
	O = *(*int32)(unsafe.Add(a, uint32(k)))
	if O <= 1073741823 {
		goto q
	}
	d = 1
	goto a
p:
	t = Fn2162(m, N, k, 3)
	a = m.M
	u = *(*int32)(unsafe.Add(a, uint32(c)+12))
	R = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < R {
		goto h
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = S
	if S != 0 {
		goto h
	}
	Fn2144(m, u)
	a = m.M
h:
	v = *(*int32)(unsafe.Add(a, uint32(c)+8))
	T = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < T {
		d = t
		goto a
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = U
	if U != 0 {
		d = t
		goto a
	}
	w = v
	x = t
	goto f
q:
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = P
	Q = 1
	if P == 0 {
		w = k
		x = Q
		goto f
	}
	d = Q
	goto a
j:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
	ap = Fn2828(m, l, 20280600, b+8, 2)
	a = m.M
	g = ap
	goto c
}
func Fn2831(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ad, b, y, h, i, z, A, ae, f, l, B, af, C, n, o, D int32
	var E, F, p, G, ag, H, q, I, ah, c, ai, aj, J, ak, al, r int32
	var K, s, L, k, N, O, P, Q, t, u, R, S, v, T, U, w int32
	var x, d, V, am, W, X, Y, e, Z, aa, an, ao, ab, ac, j, ap int32
	var g int32
	ad = m.G0
	b = ad - 16
	m.G0 = b
	y = 4
	h = *(*int32)(unsafe.Add(a, uint32(l0+y)))
	i = *(*int32)(unsafe.Add(a, uint32(l1+y)))
	if h == i {
		f = 0
		goto g
	}
	z = 0
	A = *(*int32)(unsafe.Add(a, uint32(i+48)))
	if A == z {
		f = z
		goto g
	}
	ae = *(*int32)(unsafe.Add(a, uint32(A+4)))
	f = base.B2i32(ae == 1183)
g:
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	B = *(*int32)(unsafe.Add(a, uint32(h+48)))
	if B != 0 {
		goto i
	}
	j = f
d:
	if j != 0 {
		goto j
	}
	g = 20199428
c:
	m.G0 = b + 16
	return g
i:
	af = *(*int32)(unsafe.Add(a, uint32(B+4)))
	if af != 1183 {
		j = f
		goto d
	}
	C = 0
	if f == C {
		e = C
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(i+172)))
	if n != 0 {
		goto k
	}
	o = i
l:
	if o == h {
		goto e
	}
	D = *(*int32)(unsafe.Add(a, uint32(o+128)))
	if D != 0 {
		o = D
		goto l
	}
	if h == 20217688 {
		goto e
	}
	e = f
b:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l0
	Z = Fn2828(m, l, 20281660, b+8, 2)
	a = m.M
	if Z != 20199428 {
		g = Z
		goto c
	}
	aa = 4
	an = *(*int32)(unsafe.Add(a, uint32(l1+aa)))
	ao = *(*int32)(unsafe.Add(a, uint32(l0+aa)))
	if an == ao {
		g = 20199428
		goto c
	}
	ab = *(*int32)(unsafe.Add(a, _consts[19]))
	if 1073741823 < ab {
		j = e
		goto d
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, _consts[19])) = ac
	if ac != 0 {
		j = e
		goto d
	}
	Fn2144(m, 20199428)
	a = m.M
	j = e
	goto d
e:
	q = 0
	I = 20281192
	ah = m.G0
	c = ah - 16
	m.G0 = c
	ai = Fn2158(m, i, I, c+8)
	a = m.M
	if q <= ai {
		goto m
	}
	d = -1
a:
	m.G0 = c + 16
	if d < 0 {
		g = q
		goto c
	}
	if d == 0 {
		e = f
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
	V = Fn2828(m, l, 20281192, b+8, 2)
	a = m.M
	if V != 20199428 {
		g = V
		goto c
	}
	am = 0
	W = *(*int32)(unsafe.Add(a, _consts[19]))
	if 1073741823 < W {
		e = am
		goto b
	}
	X = 0
	Y = W + -1
	*(*int32)(unsafe.Add(a, _consts[19])) = Y
	if Y != 0 {
		e = X
		goto b
	}
	Fn2144(m, 20199428)
	a = m.M
	e = X
	goto b
k:
	E = 1
	F = *(*int32)(unsafe.Add(a, uint32(n+8)))
	if F < E {
		e = E
		goto b
	}
	p = n + 16
	G = F
n:
	ag = *(*int32)(unsafe.Add(a, uint32(p)))
	if ag == h {
		goto e
	}
	H = G + -1
	if H != 0 {
		p = p + 4
		G = H
		goto n
	}
	e = f
	goto b
m:
	aj = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aj == 0 {
		d = q
		goto a
	}
	J = -1
	ak = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	al = Fn2158(m, ak, I, c+12)
	a = m.M
	if J < al {
		goto o
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)+8))
	K = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < K {
		d = J
		goto a
	}
	s = -1
	L = K + s
	*(*int32)(unsafe.Add(a, uint32(r))) = L
	if L == 0 {
		w = r
		x = s
		goto f
	}
	d = s
	goto a
f:
	Fn2144(m, w)
	a = m.M
	d = x
	goto a
o:
	k = *(*int32)(unsafe.Add(a, uint32(c)+8))
	N = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if N != 0 {
		goto p
	}
	O = *(*int32)(unsafe.Add(a, uint32(k)))
	if O <= 1073741823 {
		goto q
	}
	d = 1
	goto a
p:
	t = Fn2162(m, N, k, 3)
	a = m.M
	u = *(*int32)(unsafe.Add(a, uint32(c)+12))
	R = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < R {
		goto h
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = S
	if S != 0 {
		goto h
	}
	Fn2144(m, u)
	a = m.M
h:
	v = *(*int32)(unsafe.Add(a, uint32(c)+8))
	T = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < T {
		d = t
		goto a
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = U
	if U != 0 {
		d = t
		goto a
	}
	w = v
	x = t
	goto f
q:
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = P
	Q = 1
	if P == 0 {
		w = k
		x = Q
		goto f
	}
	d = Q
	goto a
j:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
	ap = Fn2828(m, l, 20281192, b+8, 2)
	a = m.M
	g = ap
	goto c
}
func Fn2832(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ad, b, y, h, i, z, A, ae, f, l, B, af, C, n, o, D int32
	var E, F, p, G, ag, H, q, I, ah, c, ai, aj, J, ak, al, r int32
	var K, s, L, k, N, O, P, Q, t, u, R, S, v, T, U, w int32
	var x, d, V, am, W, X, Y, e, Z, aa, an, ao, ab, ac, j, ap int32
	var g int32
	ad = m.G0
	b = ad - 16
	m.G0 = b
	y = 4
	h = *(*int32)(unsafe.Add(a, uint32(l0+y)))
	i = *(*int32)(unsafe.Add(a, uint32(l1+y)))
	if h == i {
		f = 0
		goto g
	}
	z = 0
	A = *(*int32)(unsafe.Add(a, uint32(i+48)))
	if A == z {
		f = z
		goto g
	}
	ae = *(*int32)(unsafe.Add(a, uint32(A+8)))
	f = base.B2i32(ae == 1184)
g:
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	B = *(*int32)(unsafe.Add(a, uint32(h+48)))
	if B != 0 {
		goto i
	}
	j = f
d:
	if j != 0 {
		goto j
	}
	g = 20199428
c:
	m.G0 = b + 16
	return g
i:
	af = *(*int32)(unsafe.Add(a, uint32(B+8)))
	if af != 1184 {
		j = f
		goto d
	}
	C = 0
	if f == C {
		e = C
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(i+172)))
	if n != 0 {
		goto k
	}
	o = i
l:
	if o == h {
		goto e
	}
	D = *(*int32)(unsafe.Add(a, uint32(o+128)))
	if D != 0 {
		o = D
		goto l
	}
	if h == 20217688 {
		goto e
	}
	e = f
b:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l0
	Z = Fn2828(m, l, 20280004, b+8, 2)
	a = m.M
	if Z != 20199428 {
		g = Z
		goto c
	}
	aa = 4
	an = *(*int32)(unsafe.Add(a, uint32(l1+aa)))
	ao = *(*int32)(unsafe.Add(a, uint32(l0+aa)))
	if an == ao {
		g = 20199428
		goto c
	}
	ab = *(*int32)(unsafe.Add(a, _consts[19]))
	if 1073741823 < ab {
		j = e
		goto d
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, _consts[19])) = ac
	if ac != 0 {
		j = e
		goto d
	}
	Fn2144(m, 20199428)
	a = m.M
	j = e
	goto d
e:
	q = 0
	I = 20281004
	ah = m.G0
	c = ah - 16
	m.G0 = c
	ai = Fn2158(m, i, I, c+8)
	a = m.M
	if q <= ai {
		goto m
	}
	d = -1
a:
	m.G0 = c + 16
	if d < 0 {
		g = q
		goto c
	}
	if d == 0 {
		e = f
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
	V = Fn2828(m, l, 20281004, b+8, 2)
	a = m.M
	if V != 20199428 {
		g = V
		goto c
	}
	am = 0
	W = *(*int32)(unsafe.Add(a, _consts[19]))
	if 1073741823 < W {
		e = am
		goto b
	}
	X = 0
	Y = W + -1
	*(*int32)(unsafe.Add(a, _consts[19])) = Y
	if Y != 0 {
		e = X
		goto b
	}
	Fn2144(m, 20199428)
	a = m.M
	e = X
	goto b
k:
	E = 1
	F = *(*int32)(unsafe.Add(a, uint32(n+8)))
	if F < E {
		e = E
		goto b
	}
	p = n + 16
	G = F
n:
	ag = *(*int32)(unsafe.Add(a, uint32(p)))
	if ag == h {
		goto e
	}
	H = G + -1
	if H != 0 {
		p = p + 4
		G = H
		goto n
	}
	e = f
	goto b
m:
	aj = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aj == 0 {
		d = q
		goto a
	}
	J = -1
	ak = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	al = Fn2158(m, ak, I, c+12)
	a = m.M
	if J < al {
		goto o
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)+8))
	K = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < K {
		d = J
		goto a
	}
	s = -1
	L = K + s
	*(*int32)(unsafe.Add(a, uint32(r))) = L
	if L == 0 {
		w = r
		x = s
		goto f
	}
	d = s
	goto a
f:
	Fn2144(m, w)
	a = m.M
	d = x
	goto a
o:
	k = *(*int32)(unsafe.Add(a, uint32(c)+8))
	N = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if N != 0 {
		goto p
	}
	O = *(*int32)(unsafe.Add(a, uint32(k)))
	if O <= 1073741823 {
		goto q
	}
	d = 1
	goto a
p:
	t = Fn2162(m, N, k, 3)
	a = m.M
	u = *(*int32)(unsafe.Add(a, uint32(c)+12))
	R = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < R {
		goto h
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = S
	if S != 0 {
		goto h
	}
	Fn2144(m, u)
	a = m.M
h:
	v = *(*int32)(unsafe.Add(a, uint32(c)+8))
	T = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < T {
		d = t
		goto a
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = U
	if U != 0 {
		d = t
		goto a
	}
	w = v
	x = t
	goto f
q:
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = P
	Q = 1
	if P == 0 {
		w = k
		x = Q
		goto f
	}
	d = Q
	goto a
j:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
	ap = Fn2828(m, l, 20281004, b+8, 2)
	a = m.M
	g = ap
	goto c
}
func Fn2833(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ad, b, y, h, i, z, A, ae, f, l, B, af, C, n, o, D int32
	var E, F, p, G, ag, H, q, I, ah, c, ai, aj, J, ak, al, r int32
	var K, s, L, k, N, O, P, Q, t, u, R, S, v, T, U, w int32
	var x, d, V, am, W, X, Y, e, Z, aa, an, ao, ab, ac, j, ap int32
	var g int32
	ad = m.G0
	b = ad - 16
	m.G0 = b
	y = 4
	h = *(*int32)(unsafe.Add(a, uint32(l0+y)))
	i = *(*int32)(unsafe.Add(a, uint32(l1+y)))
	if h == i {
		f = 0
		goto g
	}
	z = 0
	A = *(*int32)(unsafe.Add(a, uint32(i+48)))
	if A == z {
		f = z
		goto g
	}
	ae = *(*int32)(unsafe.Add(a, uint32(A+12)))
	f = base.B2i32(ae == 1185)
g:
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	B = *(*int32)(unsafe.Add(a, uint32(h+48)))
	if B != 0 {
		goto i
	}
	j = f
d:
	if j != 0 {
		goto j
	}
	g = 20199428
c:
	m.G0 = b + 16
	return g
i:
	af = *(*int32)(unsafe.Add(a, uint32(B+12)))
	if af != 1185 {
		j = f
		goto d
	}
	C = 0
	if f == C {
		e = C
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(i+172)))
	if n != 0 {
		goto k
	}
	o = i
l:
	if o == h {
		goto e
	}
	D = *(*int32)(unsafe.Add(a, uint32(o+128)))
	if D != 0 {
		o = D
		goto l
	}
	if h == 20217688 {
		goto e
	}
	e = f
b:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l0
	Z = Fn2828(m, l, 20279908, b+8, 2)
	a = m.M
	if Z != 20199428 {
		g = Z
		goto c
	}
	aa = 4
	an = *(*int32)(unsafe.Add(a, uint32(l1+aa)))
	ao = *(*int32)(unsafe.Add(a, uint32(l0+aa)))
	if an == ao {
		g = 20199428
		goto c
	}
	ab = *(*int32)(unsafe.Add(a, _consts[19]))
	if 1073741823 < ab {
		j = e
		goto d
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, _consts[19])) = ac
	if ac != 0 {
		j = e
		goto d
	}
	Fn2144(m, 20199428)
	a = m.M
	j = e
	goto d
e:
	q = 0
	I = 20280972
	ah = m.G0
	c = ah - 16
	m.G0 = c
	ai = Fn2158(m, i, I, c+8)
	a = m.M
	if q <= ai {
		goto m
	}
	d = -1
a:
	m.G0 = c + 16
	if d < 0 {
		g = q
		goto c
	}
	if d == 0 {
		e = f
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
	V = Fn2828(m, l, 20280972, b+8, 2)
	a = m.M
	if V != 20199428 {
		g = V
		goto c
	}
	am = 0
	W = *(*int32)(unsafe.Add(a, _consts[19]))
	if 1073741823 < W {
		e = am
		goto b
	}
	X = 0
	Y = W + -1
	*(*int32)(unsafe.Add(a, _consts[19])) = Y
	if Y != 0 {
		e = X
		goto b
	}
	Fn2144(m, 20199428)
	a = m.M
	e = X
	goto b
k:
	E = 1
	F = *(*int32)(unsafe.Add(a, uint32(n+8)))
	if F < E {
		e = E
		goto b
	}
	p = n + 16
	G = F
n:
	ag = *(*int32)(unsafe.Add(a, uint32(p)))
	if ag == h {
		goto e
	}
	H = G + -1
	if H != 0 {
		p = p + 4
		G = H
		goto n
	}
	e = f
	goto b
m:
	aj = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aj == 0 {
		d = q
		goto a
	}
	J = -1
	ak = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	al = Fn2158(m, ak, I, c+12)
	a = m.M
	if J < al {
		goto o
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)+8))
	K = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < K {
		d = J
		goto a
	}
	s = -1
	L = K + s
	*(*int32)(unsafe.Add(a, uint32(r))) = L
	if L == 0 {
		w = r
		x = s
		goto f
	}
	d = s
	goto a
f:
	Fn2144(m, w)
	a = m.M
	d = x
	goto a
o:
	k = *(*int32)(unsafe.Add(a, uint32(c)+8))
	N = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if N != 0 {
		goto p
	}
	O = *(*int32)(unsafe.Add(a, uint32(k)))
	if O <= 1073741823 {
		goto q
	}
	d = 1
	goto a
p:
	t = Fn2162(m, N, k, 3)
	a = m.M
	u = *(*int32)(unsafe.Add(a, uint32(c)+12))
	R = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < R {
		goto h
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = S
	if S != 0 {
		goto h
	}
	Fn2144(m, u)
	a = m.M
h:
	v = *(*int32)(unsafe.Add(a, uint32(c)+8))
	T = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < T {
		d = t
		goto a
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = U
	if U != 0 {
		d = t
		goto a
	}
	w = v
	x = t
	goto f
q:
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = P
	Q = 1
	if P == 0 {
		w = k
		x = Q
		goto f
	}
	d = Q
	goto a
j:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
	ap = Fn2828(m, l, 20280972, b+8, 2)
	a = m.M
	g = ap
	goto c
}
func Fn2834(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ad, b, y, h, i, z, A, ae, f, l, B, af, C, n, o, D int32
	var E, F, p, G, ag, H, q, I, ah, c, ai, aj, J, ak, al, r int32
	var K, s, L, k, N, O, P, Q, t, u, R, S, v, T, U, w int32
	var x, d, V, am, W, X, Y, e, Z, aa, an, ao, ab, ac, j, ap int32
	var g int32
	ad = m.G0
	b = ad - 16
	m.G0 = b
	y = 4
	h = *(*int32)(unsafe.Add(a, uint32(l0+y)))
	i = *(*int32)(unsafe.Add(a, uint32(l1+y)))
	if h == i {
		f = 0
		goto g
	}
	z = 0
	A = *(*int32)(unsafe.Add(a, uint32(i+48)))
	if A == z {
		f = z
		goto g
	}
	ae = *(*int32)(unsafe.Add(a, uint32(A+16)))
	f = base.B2i32(ae == 1186)
g:
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	B = *(*int32)(unsafe.Add(a, uint32(h+48)))
	if B != 0 {
		goto i
	}
	j = f
d:
	if j != 0 {
		goto j
	}
	g = 20199428
c:
	m.G0 = b + 16
	return g
i:
	af = *(*int32)(unsafe.Add(a, uint32(B+16)))
	if af != 1186 {
		j = f
		goto d
	}
	C = 0
	if f == C {
		e = C
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(i+172)))
	if n != 0 {
		goto k
	}
	o = i
l:
	if o == h {
		goto e
	}
	D = *(*int32)(unsafe.Add(a, uint32(o+128)))
	if D != 0 {
		o = D
		goto l
	}
	if h == 20217688 {
		goto e
	}
	e = f
b:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l0
	Z = Fn2828(m, l, 20278000, b+8, 2)
	a = m.M
	if Z != 20199428 {
		g = Z
		goto c
	}
	aa = 4
	an = *(*int32)(unsafe.Add(a, uint32(l1+aa)))
	ao = *(*int32)(unsafe.Add(a, uint32(l0+aa)))
	if an == ao {
		g = 20199428
		goto c
	}
	ab = *(*int32)(unsafe.Add(a, _consts[19]))
	if 1073741823 < ab {
		j = e
		goto d
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, _consts[19])) = ac
	if ac != 0 {
		j = e
		goto d
	}
	Fn2144(m, 20199428)
	a = m.M
	j = e
	goto d
e:
	q = 0
	I = 20280664
	ah = m.G0
	c = ah - 16
	m.G0 = c
	ai = Fn2158(m, i, I, c+8)
	a = m.M
	if q <= ai {
		goto m
	}
	d = -1
a:
	m.G0 = c + 16
	if d < 0 {
		g = q
		goto c
	}
	if d == 0 {
		e = f
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
	V = Fn2828(m, l, 20280664, b+8, 2)
	a = m.M
	if V != 20199428 {
		g = V
		goto c
	}
	am = 0
	W = *(*int32)(unsafe.Add(a, _consts[19]))
	if 1073741823 < W {
		e = am
		goto b
	}
	X = 0
	Y = W + -1
	*(*int32)(unsafe.Add(a, _consts[19])) = Y
	if Y != 0 {
		e = X
		goto b
	}
	Fn2144(m, 20199428)
	a = m.M
	e = X
	goto b
k:
	E = 1
	F = *(*int32)(unsafe.Add(a, uint32(n+8)))
	if F < E {
		e = E
		goto b
	}
	p = n + 16
	G = F
n:
	ag = *(*int32)(unsafe.Add(a, uint32(p)))
	if ag == h {
		goto e
	}
	H = G + -1
	if H != 0 {
		p = p + 4
		G = H
		goto n
	}
	e = f
	goto b
m:
	aj = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aj == 0 {
		d = q
		goto a
	}
	J = -1
	ak = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	al = Fn2158(m, ak, I, c+12)
	a = m.M
	if J < al {
		goto o
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)+8))
	K = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < K {
		d = J
		goto a
	}
	s = -1
	L = K + s
	*(*int32)(unsafe.Add(a, uint32(r))) = L
	if L == 0 {
		w = r
		x = s
		goto f
	}
	d = s
	goto a
f:
	Fn2144(m, w)
	a = m.M
	d = x
	goto a
o:
	k = *(*int32)(unsafe.Add(a, uint32(c)+8))
	N = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if N != 0 {
		goto p
	}
	O = *(*int32)(unsafe.Add(a, uint32(k)))
	if O <= 1073741823 {
		goto q
	}
	d = 1
	goto a
p:
	t = Fn2162(m, N, k, 3)
	a = m.M
	u = *(*int32)(unsafe.Add(a, uint32(c)+12))
	R = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < R {
		goto h
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = S
	if S != 0 {
		goto h
	}
	Fn2144(m, u)
	a = m.M
h:
	v = *(*int32)(unsafe.Add(a, uint32(c)+8))
	T = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < T {
		d = t
		goto a
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = U
	if U != 0 {
		d = t
		goto a
	}
	w = v
	x = t
	goto f
q:
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = P
	Q = 1
	if P == 0 {
		w = k
		x = Q
		goto f
	}
	d = Q
	goto a
j:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
	ap = Fn2828(m, l, 20280664, b+8, 2)
	a = m.M
	g = ap
	goto c
}
func Fn2844(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ad, b, y, h, i, z, A, ae, f, l, B, af, C, n, o, D int32
	var E, F, p, G, ag, H, q, I, ah, c, ai, aj, J, ak, al, r int32
	var K, s, L, k, N, O, P, Q, t, u, R, S, v, T, U, w int32
	var x, d, V, am, W, X, Y, e, Z, aa, an, ao, ab, ac, j, ap int32
	var g int32
	ad = m.G0
	b = ad - 16
	m.G0 = b
	y = 4
	h = *(*int32)(unsafe.Add(a, uint32(l0+y)))
	i = *(*int32)(unsafe.Add(a, uint32(l1+y)))
	if h == i {
		f = 0
		goto g
	}
	z = 0
	A = *(*int32)(unsafe.Add(a, uint32(i+48)))
	if A == z {
		f = z
		goto g
	}
	ae = *(*int32)(unsafe.Add(a, uint32(A+44)))
	f = base.B2i32(ae == 1188)
g:
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	B = *(*int32)(unsafe.Add(a, uint32(h+48)))
	if B != 0 {
		goto i
	}
	j = f
d:
	if j != 0 {
		goto j
	}
	g = 20199428
c:
	m.G0 = b + 16
	return g
i:
	af = *(*int32)(unsafe.Add(a, uint32(B+44)))
	if af != 1188 {
		j = f
		goto d
	}
	C = 0
	if f == C {
		e = C
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(i+172)))
	if n != 0 {
		goto k
	}
	o = i
l:
	if o == h {
		goto e
	}
	D = *(*int32)(unsafe.Add(a, uint32(o+128)))
	if D != 0 {
		o = D
		goto l
	}
	if h == 20217688 {
		goto e
	}
	e = f
b:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l0
	Z = Fn2828(m, l, 20279716, b+8, 2)
	a = m.M
	if Z != 20199428 {
		g = Z
		goto c
	}
	aa = 4
	an = *(*int32)(unsafe.Add(a, uint32(l1+aa)))
	ao = *(*int32)(unsafe.Add(a, uint32(l0+aa)))
	if an == ao {
		g = 20199428
		goto c
	}
	ab = *(*int32)(unsafe.Add(a, _consts[19]))
	if 1073741823 < ab {
		j = e
		goto d
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, _consts[19])) = ac
	if ac != 0 {
		j = e
		goto d
	}
	Fn2144(m, 20199428)
	a = m.M
	j = e
	goto d
e:
	q = 0
	I = 20280908
	ah = m.G0
	c = ah - 16
	m.G0 = c
	ai = Fn2158(m, i, I, c+8)
	a = m.M
	if q <= ai {
		goto m
	}
	d = -1
a:
	m.G0 = c + 16
	if d < 0 {
		g = q
		goto c
	}
	if d == 0 {
		e = f
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
	V = Fn2828(m, l, 20280908, b+8, 2)
	a = m.M
	if V != 20199428 {
		g = V
		goto c
	}
	am = 0
	W = *(*int32)(unsafe.Add(a, _consts[19]))
	if 1073741823 < W {
		e = am
		goto b
	}
	X = 0
	Y = W + -1
	*(*int32)(unsafe.Add(a, _consts[19])) = Y
	if Y != 0 {
		e = X
		goto b
	}
	Fn2144(m, 20199428)
	a = m.M
	e = X
	goto b
k:
	E = 1
	F = *(*int32)(unsafe.Add(a, uint32(n+8)))
	if F < E {
		e = E
		goto b
	}
	p = n + 16
	G = F
n:
	ag = *(*int32)(unsafe.Add(a, uint32(p)))
	if ag == h {
		goto e
	}
	H = G + -1
	if H != 0 {
		p = p + 4
		G = H
		goto n
	}
	e = f
	goto b
m:
	aj = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aj == 0 {
		d = q
		goto a
	}
	J = -1
	ak = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	al = Fn2158(m, ak, I, c+12)
	a = m.M
	if J < al {
		goto o
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)+8))
	K = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < K {
		d = J
		goto a
	}
	s = -1
	L = K + s
	*(*int32)(unsafe.Add(a, uint32(r))) = L
	if L == 0 {
		w = r
		x = s
		goto f
	}
	d = s
	goto a
f:
	Fn2144(m, w)
	a = m.M
	d = x
	goto a
o:
	k = *(*int32)(unsafe.Add(a, uint32(c)+8))
	N = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if N != 0 {
		goto p
	}
	O = *(*int32)(unsafe.Add(a, uint32(k)))
	if O <= 1073741823 {
		goto q
	}
	d = 1
	goto a
p:
	t = Fn2162(m, N, k, 3)
	a = m.M
	u = *(*int32)(unsafe.Add(a, uint32(c)+12))
	R = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < R {
		goto h
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = S
	if S != 0 {
		goto h
	}
	Fn2144(m, u)
	a = m.M
h:
	v = *(*int32)(unsafe.Add(a, uint32(c)+8))
	T = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < T {
		d = t
		goto a
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = U
	if U != 0 {
		d = t
		goto a
	}
	w = v
	x = t
	goto f
q:
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = P
	Q = 1
	if P == 0 {
		w = k
		x = Q
		goto f
	}
	d = Q
	goto a
j:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
	ap = Fn2828(m, l, 20280908, b+8, 2)
	a = m.M
	g = ap
	goto c
}
func Fn2845(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ad, b, y, h, i, z, A, ae, f, l, B, af, C, n, o, D int32
	var E, F, p, G, ag, H, q, I, ah, c, ai, aj, J, ak, al, r int32
	var K, s, L, k, N, O, P, Q, t, u, R, S, v, T, U, w int32
	var x, d, V, am, W, X, Y, e, Z, aa, an, ao, ab, ac, j, ap int32
	var g int32
	ad = m.G0
	b = ad - 16
	m.G0 = b
	y = 4
	h = *(*int32)(unsafe.Add(a, uint32(l0+y)))
	i = *(*int32)(unsafe.Add(a, uint32(l1+y)))
	if h == i {
		f = 0
		goto g
	}
	z = 0
	A = *(*int32)(unsafe.Add(a, uint32(i+48)))
	if A == z {
		f = z
		goto g
	}
	ae = *(*int32)(unsafe.Add(a, uint32(A+48)))
	f = base.B2i32(ae == 1189)
g:
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	B = *(*int32)(unsafe.Add(a, uint32(h+48)))
	if B != 0 {
		goto i
	}
	j = f
d:
	if j != 0 {
		goto j
	}
	g = 20199428
c:
	m.G0 = b + 16
	return g
i:
	af = *(*int32)(unsafe.Add(a, uint32(B+48)))
	if af != 1189 {
		j = f
		goto d
	}
	C = 0
	if f == C {
		e = C
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(i+172)))
	if n != 0 {
		goto k
	}
	o = i
l:
	if o == h {
		goto e
	}
	D = *(*int32)(unsafe.Add(a, uint32(o+128)))
	if D != 0 {
		o = D
		goto l
	}
	if h == 20217688 {
		goto e
	}
	e = f
b:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l0
	Z = Fn2828(m, l, 20281160, b+8, 2)
	a = m.M
	if Z != 20199428 {
		g = Z
		goto c
	}
	aa = 4
	an = *(*int32)(unsafe.Add(a, uint32(l1+aa)))
	ao = *(*int32)(unsafe.Add(a, uint32(l0+aa)))
	if an == ao {
		g = 20199428
		goto c
	}
	ab = *(*int32)(unsafe.Add(a, _consts[19]))
	if 1073741823 < ab {
		j = e
		goto d
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, _consts[19])) = ac
	if ac != 0 {
		j = e
		goto d
	}
	Fn2144(m, 20199428)
	a = m.M
	j = e
	goto d
e:
	q = 0
	I = 20281128
	ah = m.G0
	c = ah - 16
	m.G0 = c
	ai = Fn2158(m, i, I, c+8)
	a = m.M
	if q <= ai {
		goto m
	}
	d = -1
a:
	m.G0 = c + 16
	if d < 0 {
		g = q
		goto c
	}
	if d == 0 {
		e = f
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
	V = Fn2828(m, l, 20281128, b+8, 2)
	a = m.M
	if V != 20199428 {
		g = V
		goto c
	}
	am = 0
	W = *(*int32)(unsafe.Add(a, _consts[19]))
	if 1073741823 < W {
		e = am
		goto b
	}
	X = 0
	Y = W + -1
	*(*int32)(unsafe.Add(a, _consts[19])) = Y
	if Y != 0 {
		e = X
		goto b
	}
	Fn2144(m, 20199428)
	a = m.M
	e = X
	goto b
k:
	E = 1
	F = *(*int32)(unsafe.Add(a, uint32(n+8)))
	if F < E {
		e = E
		goto b
	}
	p = n + 16
	G = F
n:
	ag = *(*int32)(unsafe.Add(a, uint32(p)))
	if ag == h {
		goto e
	}
	H = G + -1
	if H != 0 {
		p = p + 4
		G = H
		goto n
	}
	e = f
	goto b
m:
	aj = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aj == 0 {
		d = q
		goto a
	}
	J = -1
	ak = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	al = Fn2158(m, ak, I, c+12)
	a = m.M
	if J < al {
		goto o
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)+8))
	K = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < K {
		d = J
		goto a
	}
	s = -1
	L = K + s
	*(*int32)(unsafe.Add(a, uint32(r))) = L
	if L == 0 {
		w = r
		x = s
		goto f
	}
	d = s
	goto a
f:
	Fn2144(m, w)
	a = m.M
	d = x
	goto a
o:
	k = *(*int32)(unsafe.Add(a, uint32(c)+8))
	N = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if N != 0 {
		goto p
	}
	O = *(*int32)(unsafe.Add(a, uint32(k)))
	if O <= 1073741823 {
		goto q
	}
	d = 1
	goto a
p:
	t = Fn2162(m, N, k, 3)
	a = m.M
	u = *(*int32)(unsafe.Add(a, uint32(c)+12))
	R = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < R {
		goto h
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = S
	if S != 0 {
		goto h
	}
	Fn2144(m, u)
	a = m.M
h:
	v = *(*int32)(unsafe.Add(a, uint32(c)+8))
	T = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < T {
		d = t
		goto a
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = U
	if U != 0 {
		d = t
		goto a
	}
	w = v
	x = t
	goto f
q:
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = P
	Q = 1
	if P == 0 {
		w = k
		x = Q
		goto f
	}
	d = Q
	goto a
j:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
	ap = Fn2828(m, l, 20281128, b+8, 2)
	a = m.M
	g = ap
	goto c
}
func Fn2846(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ad, b, y, h, i, z, A, ae, f, l, B, af, C, n, o, D int32
	var E, F, p, G, ag, H, q, I, ah, c, ai, aj, J, ak, al, r int32
	var K, s, L, k, N, O, P, Q, t, u, R, S, v, T, U, w int32
	var x, d, V, am, W, X, Y, e, Z, aa, an, ao, ab, ac, j, ap int32
	var g int32
	ad = m.G0
	b = ad - 16
	m.G0 = b
	y = 4
	h = *(*int32)(unsafe.Add(a, uint32(l0+y)))
	i = *(*int32)(unsafe.Add(a, uint32(l1+y)))
	if h == i {
		f = 0
		goto g
	}
	z = 0
	A = *(*int32)(unsafe.Add(a, uint32(i+48)))
	if A == z {
		f = z
		goto g
	}
	ae = *(*int32)(unsafe.Add(a, uint32(A+52)))
	f = base.B2i32(ae == 1190)
g:
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	B = *(*int32)(unsafe.Add(a, uint32(h+48)))
	if B != 0 {
		goto i
	}
	j = f
d:
	if j != 0 {
		goto j
	}
	g = 20199428
c:
	m.G0 = b + 16
	return g
i:
	af = *(*int32)(unsafe.Add(a, uint32(B+52)))
	if af != 1190 {
		j = f
		goto d
	}
	C = 0
	if f == C {
		e = C
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(i+172)))
	if n != 0 {
		goto k
	}
	o = i
l:
	if o == h {
		goto e
	}
	D = *(*int32)(unsafe.Add(a, uint32(o+128)))
	if D != 0 {
		o = D
		goto l
	}
	if h == 20217688 {
		goto e
	}
	e = f
b:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l0
	Z = Fn2828(m, l, 20276852, b+8, 2)
	a = m.M
	if Z != 20199428 {
		g = Z
		goto c
	}
	aa = 4
	an = *(*int32)(unsafe.Add(a, uint32(l1+aa)))
	ao = *(*int32)(unsafe.Add(a, uint32(l0+aa)))
	if an == ao {
		g = 20199428
		goto c
	}
	ab = *(*int32)(unsafe.Add(a, _consts[19]))
	if 1073741823 < ab {
		j = e
		goto d
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, _consts[19])) = ac
	if ac != 0 {
		j = e
		goto d
	}
	Fn2144(m, 20199428)
	a = m.M
	j = e
	goto d
e:
	q = 0
	I = 20280632
	ah = m.G0
	c = ah - 16
	m.G0 = c
	ai = Fn2158(m, i, I, c+8)
	a = m.M
	if q <= ai {
		goto m
	}
	d = -1
a:
	m.G0 = c + 16
	if d < 0 {
		g = q
		goto c
	}
	if d == 0 {
		e = f
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
	V = Fn2828(m, l, 20280632, b+8, 2)
	a = m.M
	if V != 20199428 {
		g = V
		goto c
	}
	am = 0
	W = *(*int32)(unsafe.Add(a, _consts[19]))
	if 1073741823 < W {
		e = am
		goto b
	}
	X = 0
	Y = W + -1
	*(*int32)(unsafe.Add(a, _consts[19])) = Y
	if Y != 0 {
		e = X
		goto b
	}
	Fn2144(m, 20199428)
	a = m.M
	e = X
	goto b
k:
	E = 1
	F = *(*int32)(unsafe.Add(a, uint32(n+8)))
	if F < E {
		e = E
		goto b
	}
	p = n + 16
	G = F
n:
	ag = *(*int32)(unsafe.Add(a, uint32(p)))
	if ag == h {
		goto e
	}
	H = G + -1
	if H != 0 {
		p = p + 4
		G = H
		goto n
	}
	e = f
	goto b
m:
	aj = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aj == 0 {
		d = q
		goto a
	}
	J = -1
	ak = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	al = Fn2158(m, ak, I, c+12)
	a = m.M
	if J < al {
		goto o
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)+8))
	K = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < K {
		d = J
		goto a
	}
	s = -1
	L = K + s
	*(*int32)(unsafe.Add(a, uint32(r))) = L
	if L == 0 {
		w = r
		x = s
		goto f
	}
	d = s
	goto a
f:
	Fn2144(m, w)
	a = m.M
	d = x
	goto a
o:
	k = *(*int32)(unsafe.Add(a, uint32(c)+8))
	N = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if N != 0 {
		goto p
	}
	O = *(*int32)(unsafe.Add(a, uint32(k)))
	if O <= 1073741823 {
		goto q
	}
	d = 1
	goto a
p:
	t = Fn2162(m, N, k, 3)
	a = m.M
	u = *(*int32)(unsafe.Add(a, uint32(c)+12))
	R = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < R {
		goto h
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = S
	if S != 0 {
		goto h
	}
	Fn2144(m, u)
	a = m.M
h:
	v = *(*int32)(unsafe.Add(a, uint32(c)+8))
	T = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < T {
		d = t
		goto a
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = U
	if U != 0 {
		d = t
		goto a
	}
	w = v
	x = t
	goto f
q:
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = P
	Q = 1
	if P == 0 {
		w = k
		x = Q
		goto f
	}
	d = Q
	goto a
j:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
	ap = Fn2828(m, l, 20280632, b+8, 2)
	a = m.M
	g = ap
	goto c
}
func Fn2847(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ad, b, y, h, i, z, A, ae, f, l, B, af, C, n, o, D int32
	var E, F, p, G, ag, H, q, I, ah, c, ai, aj, J, ak, al, r int32
	var K, s, L, k, N, O, P, Q, t, u, R, S, v, T, U, w int32
	var x, d, V, am, W, X, Y, e, Z, aa, an, ao, ab, ac, j, ap int32
	var g int32
	ad = m.G0
	b = ad - 16
	m.G0 = b
	y = 4
	h = *(*int32)(unsafe.Add(a, uint32(l0+y)))
	i = *(*int32)(unsafe.Add(a, uint32(l1+y)))
	if h == i {
		f = 0
		goto g
	}
	z = 0
	A = *(*int32)(unsafe.Add(a, uint32(i+48)))
	if A == z {
		f = z
		goto g
	}
	ae = *(*int32)(unsafe.Add(a, uint32(A+56)))
	f = base.B2i32(ae == 1191)
g:
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	B = *(*int32)(unsafe.Add(a, uint32(h+48)))
	if B != 0 {
		goto i
	}
	j = f
d:
	if j != 0 {
		goto j
	}
	g = 20199428
c:
	m.G0 = b + 16
	return g
i:
	af = *(*int32)(unsafe.Add(a, uint32(B+56)))
	if af != 1191 {
		j = f
		goto d
	}
	C = 0
	if f == C {
		e = C
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(i+172)))
	if n != 0 {
		goto k
	}
	o = i
l:
	if o == h {
		goto e
	}
	D = *(*int32)(unsafe.Add(a, uint32(o+128)))
	if D != 0 {
		o = D
		goto l
	}
	if h == 20217688 {
		goto e
	}
	e = f
b:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l0
	Z = Fn2828(m, l, 20282176, b+8, 2)
	a = m.M
	if Z != 20199428 {
		g = Z
		goto c
	}
	aa = 4
	an = *(*int32)(unsafe.Add(a, uint32(l1+aa)))
	ao = *(*int32)(unsafe.Add(a, uint32(l0+aa)))
	if an == ao {
		g = 20199428
		goto c
	}
	ab = *(*int32)(unsafe.Add(a, _consts[19]))
	if 1073741823 < ab {
		j = e
		goto d
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, _consts[19])) = ac
	if ac != 0 {
		j = e
		goto d
	}
	Fn2144(m, 20199428)
	a = m.M
	j = e
	goto d
e:
	q = 0
	I = 20281260
	ah = m.G0
	c = ah - 16
	m.G0 = c
	ai = Fn2158(m, i, I, c+8)
	a = m.M
	if q <= ai {
		goto m
	}
	d = -1
a:
	m.G0 = c + 16
	if d < 0 {
		g = q
		goto c
	}
	if d == 0 {
		e = f
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
	V = Fn2828(m, l, 20281260, b+8, 2)
	a = m.M
	if V != 20199428 {
		g = V
		goto c
	}
	am = 0
	W = *(*int32)(unsafe.Add(a, _consts[19]))
	if 1073741823 < W {
		e = am
		goto b
	}
	X = 0
	Y = W + -1
	*(*int32)(unsafe.Add(a, _consts[19])) = Y
	if Y != 0 {
		e = X
		goto b
	}
	Fn2144(m, 20199428)
	a = m.M
	e = X
	goto b
k:
	E = 1
	F = *(*int32)(unsafe.Add(a, uint32(n+8)))
	if F < E {
		e = E
		goto b
	}
	p = n + 16
	G = F
n:
	ag = *(*int32)(unsafe.Add(a, uint32(p)))
	if ag == h {
		goto e
	}
	H = G + -1
	if H != 0 {
		p = p + 4
		G = H
		goto n
	}
	e = f
	goto b
m:
	aj = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aj == 0 {
		d = q
		goto a
	}
	J = -1
	ak = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	al = Fn2158(m, ak, I, c+12)
	a = m.M
	if J < al {
		goto o
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)+8))
	K = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < K {
		d = J
		goto a
	}
	s = -1
	L = K + s
	*(*int32)(unsafe.Add(a, uint32(r))) = L
	if L == 0 {
		w = r
		x = s
		goto f
	}
	d = s
	goto a
f:
	Fn2144(m, w)
	a = m.M
	d = x
	goto a
o:
	k = *(*int32)(unsafe.Add(a, uint32(c)+8))
	N = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if N != 0 {
		goto p
	}
	O = *(*int32)(unsafe.Add(a, uint32(k)))
	if O <= 1073741823 {
		goto q
	}
	d = 1
	goto a
p:
	t = Fn2162(m, N, k, 3)
	a = m.M
	u = *(*int32)(unsafe.Add(a, uint32(c)+12))
	R = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < R {
		goto h
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = S
	if S != 0 {
		goto h
	}
	Fn2144(m, u)
	a = m.M
h:
	v = *(*int32)(unsafe.Add(a, uint32(c)+8))
	T = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < T {
		d = t
		goto a
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = U
	if U != 0 {
		d = t
		goto a
	}
	w = v
	x = t
	goto f
q:
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = P
	Q = 1
	if P == 0 {
		w = k
		x = Q
		goto f
	}
	d = Q
	goto a
j:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
	ap = Fn2828(m, l, 20281260, b+8, 2)
	a = m.M
	g = ap
	goto c
}
func Fn2848(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ad, b, y, h, i, z, A, ae, f, l, B, af, C, n, o, D int32
	var E, F, p, G, ag, H, q, I, ah, c, ai, aj, J, ak, al, r int32
	var K, s, L, k, N, O, P, Q, t, u, R, S, v, T, U, w int32
	var x, d, V, am, W, X, Y, e, Z, aa, an, ao, ab, ac, j, ap int32
	var g int32
	ad = m.G0
	b = ad - 16
	m.G0 = b
	y = 4
	h = *(*int32)(unsafe.Add(a, uint32(l0+y)))
	i = *(*int32)(unsafe.Add(a, uint32(l1+y)))
	if h == i {
		f = 0
		goto g
	}
	z = 0
	A = *(*int32)(unsafe.Add(a, uint32(i+48)))
	if A == z {
		f = z
		goto g
	}
	ae = *(*int32)(unsafe.Add(a, uint32(A+60)))
	f = base.B2i32(ae == 1192)
g:
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	B = *(*int32)(unsafe.Add(a, uint32(h+48)))
	if B != 0 {
		goto i
	}
	j = f
d:
	if j != 0 {
		goto j
	}
	g = 20199428
c:
	m.G0 = b + 16
	return g
i:
	af = *(*int32)(unsafe.Add(a, uint32(B+60)))
	if af != 1192 {
		j = f
		goto d
	}
	C = 0
	if f == C {
		e = C
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(i+172)))
	if n != 0 {
		goto k
	}
	o = i
l:
	if o == h {
		goto e
	}
	D = *(*int32)(unsafe.Add(a, uint32(o+128)))
	if D != 0 {
		o = D
		goto l
	}
	if h == 20217688 {
		goto e
	}
	e = f
b:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l0
	Z = Fn2828(m, l, 20280280, b+8, 2)
	a = m.M
	if Z != 20199428 {
		g = Z
		goto c
	}
	aa = 4
	an = *(*int32)(unsafe.Add(a, uint32(l1+aa)))
	ao = *(*int32)(unsafe.Add(a, uint32(l0+aa)))
	if an == ao {
		g = 20199428
		goto c
	}
	ab = *(*int32)(unsafe.Add(a, _consts[19]))
	if 1073741823 < ab {
		j = e
		goto d
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, _consts[19])) = ac
	if ac != 0 {
		j = e
		goto d
	}
	Fn2144(m, 20199428)
	a = m.M
	j = e
	goto d
e:
	q = 0
	I = 20281036
	ah = m.G0
	c = ah - 16
	m.G0 = c
	ai = Fn2158(m, i, I, c+8)
	a = m.M
	if q <= ai {
		goto m
	}
	d = -1
a:
	m.G0 = c + 16
	if d < 0 {
		g = q
		goto c
	}
	if d == 0 {
		e = f
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
	V = Fn2828(m, l, 20281036, b+8, 2)
	a = m.M
	if V != 20199428 {
		g = V
		goto c
	}
	am = 0
	W = *(*int32)(unsafe.Add(a, _consts[19]))
	if 1073741823 < W {
		e = am
		goto b
	}
	X = 0
	Y = W + -1
	*(*int32)(unsafe.Add(a, _consts[19])) = Y
	if Y != 0 {
		e = X
		goto b
	}
	Fn2144(m, 20199428)
	a = m.M
	e = X
	goto b
k:
	E = 1
	F = *(*int32)(unsafe.Add(a, uint32(n+8)))
	if F < E {
		e = E
		goto b
	}
	p = n + 16
	G = F
n:
	ag = *(*int32)(unsafe.Add(a, uint32(p)))
	if ag == h {
		goto e
	}
	H = G + -1
	if H != 0 {
		p = p + 4
		G = H
		goto n
	}
	e = f
	goto b
m:
	aj = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aj == 0 {
		d = q
		goto a
	}
	J = -1
	ak = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	al = Fn2158(m, ak, I, c+12)
	a = m.M
	if J < al {
		goto o
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)+8))
	K = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < K {
		d = J
		goto a
	}
	s = -1
	L = K + s
	*(*int32)(unsafe.Add(a, uint32(r))) = L
	if L == 0 {
		w = r
		x = s
		goto f
	}
	d = s
	goto a
f:
	Fn2144(m, w)
	a = m.M
	d = x
	goto a
o:
	k = *(*int32)(unsafe.Add(a, uint32(c)+8))
	N = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if N != 0 {
		goto p
	}
	O = *(*int32)(unsafe.Add(a, uint32(k)))
	if O <= 1073741823 {
		goto q
	}
	d = 1
	goto a
p:
	t = Fn2162(m, N, k, 3)
	a = m.M
	u = *(*int32)(unsafe.Add(a, uint32(c)+12))
	R = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < R {
		goto h
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = S
	if S != 0 {
		goto h
	}
	Fn2144(m, u)
	a = m.M
h:
	v = *(*int32)(unsafe.Add(a, uint32(c)+8))
	T = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < T {
		d = t
		goto a
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = U
	if U != 0 {
		d = t
		goto a
	}
	w = v
	x = t
	goto f
q:
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = P
	Q = 1
	if P == 0 {
		w = k
		x = Q
		goto f
	}
	d = Q
	goto a
j:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
	ap = Fn2828(m, l, 20281036, b+8, 2)
	a = m.M
	g = ap
	goto c
}
func Fn2861(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ad, b, y, h, i, z, A, ae, f, l, B, af, C, n, o, D int32
	var E, F, p, G, ag, H, q, I, ah, c, ai, aj, J, ak, al, r int32
	var K, s, L, k, N, O, P, Q, t, u, R, S, v, T, U, w int32
	var x, d, V, am, W, X, Y, e, Z, aa, an, ao, ab, ac, j, ap int32
	var g int32
	ad = m.G0
	b = ad - 16
	m.G0 = b
	y = 4
	h = *(*int32)(unsafe.Add(a, uint32(l0+y)))
	i = *(*int32)(unsafe.Add(a, uint32(l1+y)))
	if h == i {
		f = 0
		goto g
	}
	z = 0
	A = *(*int32)(unsafe.Add(a, uint32(i+48)))
	if A == z {
		f = z
		goto g
	}
	ae = *(*int32)(unsafe.Add(a, uint32(A+116)))
	f = base.B2i32(ae == 1193)
g:
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	B = *(*int32)(unsafe.Add(a, uint32(h+48)))
	if B != 0 {
		goto i
	}
	j = f
d:
	if j != 0 {
		goto j
	}
	g = 20199428
c:
	m.G0 = b + 16
	return g
i:
	af = *(*int32)(unsafe.Add(a, uint32(B+116)))
	if af != 1193 {
		j = f
		goto d
	}
	C = 0
	if f == C {
		e = C
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(i+172)))
	if n != 0 {
		goto k
	}
	o = i
l:
	if o == h {
		goto e
	}
	D = *(*int32)(unsafe.Add(a, uint32(o+128)))
	if D != 0 {
		o = D
		goto l
	}
	if h == 20217688 {
		goto e
	}
	e = f
b:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l0
	Z = Fn2828(m, l, 20278284, b+8, 2)
	a = m.M
	if Z != 20199428 {
		g = Z
		goto c
	}
	aa = 4
	an = *(*int32)(unsafe.Add(a, uint32(l1+aa)))
	ao = *(*int32)(unsafe.Add(a, uint32(l0+aa)))
	if an == ao {
		g = 20199428
		goto c
	}
	ab = *(*int32)(unsafe.Add(a, _consts[19]))
	if 1073741823 < ab {
		j = e
		goto d
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, _consts[19])) = ac
	if ac != 0 {
		j = e
		goto d
	}
	Fn2144(m, 20199428)
	a = m.M
	j = e
	goto d
e:
	q = 0
	I = 20280872
	ah = m.G0
	c = ah - 16
	m.G0 = c
	ai = Fn2158(m, i, I, c+8)
	a = m.M
	if q <= ai {
		goto m
	}
	d = -1
a:
	m.G0 = c + 16
	if d < 0 {
		g = q
		goto c
	}
	if d == 0 {
		e = f
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
	V = Fn2828(m, l, 20280872, b+8, 2)
	a = m.M
	if V != 20199428 {
		g = V
		goto c
	}
	am = 0
	W = *(*int32)(unsafe.Add(a, _consts[19]))
	if 1073741823 < W {
		e = am
		goto b
	}
	X = 0
	Y = W + -1
	*(*int32)(unsafe.Add(a, _consts[19])) = Y
	if Y != 0 {
		e = X
		goto b
	}
	Fn2144(m, 20199428)
	a = m.M
	e = X
	goto b
k:
	E = 1
	F = *(*int32)(unsafe.Add(a, uint32(n+8)))
	if F < E {
		e = E
		goto b
	}
	p = n + 16
	G = F
n:
	ag = *(*int32)(unsafe.Add(a, uint32(p)))
	if ag == h {
		goto e
	}
	H = G + -1
	if H != 0 {
		p = p + 4
		G = H
		goto n
	}
	e = f
	goto b
m:
	aj = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aj == 0 {
		d = q
		goto a
	}
	J = -1
	ak = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	al = Fn2158(m, ak, I, c+12)
	a = m.M
	if J < al {
		goto o
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)+8))
	K = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < K {
		d = J
		goto a
	}
	s = -1
	L = K + s
	*(*int32)(unsafe.Add(a, uint32(r))) = L
	if L == 0 {
		w = r
		x = s
		goto f
	}
	d = s
	goto a
f:
	Fn2144(m, w)
	a = m.M
	d = x
	goto a
o:
	k = *(*int32)(unsafe.Add(a, uint32(c)+8))
	N = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if N != 0 {
		goto p
	}
	O = *(*int32)(unsafe.Add(a, uint32(k)))
	if O <= 1073741823 {
		goto q
	}
	d = 1
	goto a
p:
	t = Fn2162(m, N, k, 3)
	a = m.M
	u = *(*int32)(unsafe.Add(a, uint32(c)+12))
	R = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < R {
		goto h
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = S
	if S != 0 {
		goto h
	}
	Fn2144(m, u)
	a = m.M
h:
	v = *(*int32)(unsafe.Add(a, uint32(c)+8))
	T = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < T {
		d = t
		goto a
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = U
	if U != 0 {
		d = t
		goto a
	}
	w = v
	x = t
	goto f
q:
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = P
	Q = 1
	if P == 0 {
		w = k
		x = Q
		goto f
	}
	d = Q
	goto a
j:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
	ap = Fn2828(m, l, 20280872, b+8, 2)
	a = m.M
	g = ap
	goto c
}
func Fn2862(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ad, b, y, h, i, z, A, ae, f, l, B, af, C, n, o, D int32
	var E, F, p, G, ag, H, q, I, ah, c, ai, aj, J, ak, al, r int32
	var K, s, L, k, N, O, P, Q, t, u, R, S, v, T, U, w int32
	var x, d, V, am, W, X, Y, e, Z, aa, an, ao, ab, ac, j, ap int32
	var g int32
	ad = m.G0
	b = ad - 16
	m.G0 = b
	y = 4
	h = *(*int32)(unsafe.Add(a, uint32(l0+y)))
	i = *(*int32)(unsafe.Add(a, uint32(l1+y)))
	if h == i {
		f = 0
		goto g
	}
	z = 0
	A = *(*int32)(unsafe.Add(a, uint32(i+48)))
	if A == z {
		f = z
		goto g
	}
	ae = *(*int32)(unsafe.Add(a, uint32(A+120)))
	f = base.B2i32(ae == 1194)
g:
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	B = *(*int32)(unsafe.Add(a, uint32(h+48)))
	if B != 0 {
		goto i
	}
	j = f
d:
	if j != 0 {
		goto j
	}
	g = 20199428
c:
	m.G0 = b + 16
	return g
i:
	af = *(*int32)(unsafe.Add(a, uint32(B+120)))
	if af != 1194 {
		j = f
		goto d
	}
	C = 0
	if f == C {
		e = C
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(i+172)))
	if n != 0 {
		goto k
	}
	o = i
l:
	if o == h {
		goto e
	}
	D = *(*int32)(unsafe.Add(a, uint32(o+128)))
	if D != 0 {
		o = D
		goto l
	}
	if h == 20217688 {
		goto e
	}
	e = f
b:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l0
	Z = Fn2828(m, l, 20281768, b+8, 2)
	a = m.M
	if Z != 20199428 {
		g = Z
		goto c
	}
	aa = 4
	an = *(*int32)(unsafe.Add(a, uint32(l1+aa)))
	ao = *(*int32)(unsafe.Add(a, uint32(l0+aa)))
	if an == ao {
		g = 20199428
		goto c
	}
	ab = *(*int32)(unsafe.Add(a, _consts[19]))
	if 1073741823 < ab {
		j = e
		goto d
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, _consts[19])) = ac
	if ac != 0 {
		j = e
		goto d
	}
	Fn2144(m, 20199428)
	a = m.M
	j = e
	goto d
e:
	q = 0
	I = 20281224
	ah = m.G0
	c = ah - 16
	m.G0 = c
	ai = Fn2158(m, i, I, c+8)
	a = m.M
	if q <= ai {
		goto m
	}
	d = -1
a:
	m.G0 = c + 16
	if d < 0 {
		g = q
		goto c
	}
	if d == 0 {
		e = f
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
	V = Fn2828(m, l, 20281224, b+8, 2)
	a = m.M
	if V != 20199428 {
		g = V
		goto c
	}
	am = 0
	W = *(*int32)(unsafe.Add(a, _consts[19]))
	if 1073741823 < W {
		e = am
		goto b
	}
	X = 0
	Y = W + -1
	*(*int32)(unsafe.Add(a, _consts[19])) = Y
	if Y != 0 {
		e = X
		goto b
	}
	Fn2144(m, 20199428)
	a = m.M
	e = X
	goto b
k:
	E = 1
	F = *(*int32)(unsafe.Add(a, uint32(n+8)))
	if F < E {
		e = E
		goto b
	}
	p = n + 16
	G = F
n:
	ag = *(*int32)(unsafe.Add(a, uint32(p)))
	if ag == h {
		goto e
	}
	H = G + -1
	if H != 0 {
		p = p + 4
		G = H
		goto n
	}
	e = f
	goto b
m:
	aj = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aj == 0 {
		d = q
		goto a
	}
	J = -1
	ak = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	al = Fn2158(m, ak, I, c+12)
	a = m.M
	if J < al {
		goto o
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)+8))
	K = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < K {
		d = J
		goto a
	}
	s = -1
	L = K + s
	*(*int32)(unsafe.Add(a, uint32(r))) = L
	if L == 0 {
		w = r
		x = s
		goto f
	}
	d = s
	goto a
f:
	Fn2144(m, w)
	a = m.M
	d = x
	goto a
o:
	k = *(*int32)(unsafe.Add(a, uint32(c)+8))
	N = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if N != 0 {
		goto p
	}
	O = *(*int32)(unsafe.Add(a, uint32(k)))
	if O <= 1073741823 {
		goto q
	}
	d = 1
	goto a
p:
	t = Fn2162(m, N, k, 3)
	a = m.M
	u = *(*int32)(unsafe.Add(a, uint32(c)+12))
	R = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < R {
		goto h
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = S
	if S != 0 {
		goto h
	}
	Fn2144(m, u)
	a = m.M
h:
	v = *(*int32)(unsafe.Add(a, uint32(c)+8))
	T = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < T {
		d = t
		goto a
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = U
	if U != 0 {
		d = t
		goto a
	}
	w = v
	x = t
	goto f
q:
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = P
	Q = 1
	if P == 0 {
		w = k
		x = Q
		goto f
	}
	d = Q
	goto a
j:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
	ap = Fn2828(m, l, 20281224, b+8, 2)
	a = m.M
	g = ap
	goto c
}
func Fn2866(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ad, b, y, h, i, z, A, ae, f, l, B, af, C, n, o, D int32
	var E, F, p, G, ag, H, q, I, ah, c, ai, aj, J, ak, al, r int32
	var K, s, L, k, N, O, P, Q, t, u, R, S, v, T, U, w int32
	var x, d, V, am, W, X, Y, e, Z, aa, an, ao, ab, ac, j, ap int32
	var g int32
	ad = m.G0
	b = ad - 16
	m.G0 = b
	y = 4
	h = *(*int32)(unsafe.Add(a, uint32(l0+y)))
	i = *(*int32)(unsafe.Add(a, uint32(l1+y)))
	if h == i {
		f = 0
		goto g
	}
	z = 0
	A = *(*int32)(unsafe.Add(a, uint32(i+48)))
	if A == z {
		f = z
		goto g
	}
	ae = *(*int32)(unsafe.Add(a, uint32(A+136)))
	f = base.B2i32(ae == 1195)
g:
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	B = *(*int32)(unsafe.Add(a, uint32(h+48)))
	if B != 0 {
		goto i
	}
	j = f
d:
	if j != 0 {
		goto j
	}
	g = 20199428
c:
	m.G0 = b + 16
	return g
i:
	af = *(*int32)(unsafe.Add(a, uint32(B+136)))
	if af != 1195 {
		j = f
		goto d
	}
	C = 0
	if f == C {
		e = C
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(i+172)))
	if n != 0 {
		goto k
	}
	o = i
l:
	if o == h {
		goto e
	}
	D = *(*int32)(unsafe.Add(a, uint32(o+128)))
	if D != 0 {
		o = D
		goto l
	}
	if h == 20217688 {
		goto e
	}
	e = f
b:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l0
	Z = Fn2828(m, l, 20279844, b+8, 2)
	a = m.M
	if Z != 20199428 {
		g = Z
		goto c
	}
	aa = 4
	an = *(*int32)(unsafe.Add(a, uint32(l1+aa)))
	ao = *(*int32)(unsafe.Add(a, uint32(l0+aa)))
	if an == ao {
		g = 20199428
		goto c
	}
	ab = *(*int32)(unsafe.Add(a, _consts[19]))
	if 1073741823 < ab {
		j = e
		goto d
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, _consts[19])) = ac
	if ac != 0 {
		j = e
		goto d
	}
	Fn2144(m, 20199428)
	a = m.M
	j = e
	goto d
e:
	q = 0
	I = 20280940
	ah = m.G0
	c = ah - 16
	m.G0 = c
	ai = Fn2158(m, i, I, c+8)
	a = m.M
	if q <= ai {
		goto m
	}
	d = -1
a:
	m.G0 = c + 16
	if d < 0 {
		g = q
		goto c
	}
	if d == 0 {
		e = f
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
	V = Fn2828(m, l, 20280940, b+8, 2)
	a = m.M
	if V != 20199428 {
		g = V
		goto c
	}
	am = 0
	W = *(*int32)(unsafe.Add(a, _consts[19]))
	if 1073741823 < W {
		e = am
		goto b
	}
	X = 0
	Y = W + -1
	*(*int32)(unsafe.Add(a, _consts[19])) = Y
	if Y != 0 {
		e = X
		goto b
	}
	Fn2144(m, 20199428)
	a = m.M
	e = X
	goto b
k:
	E = 1
	F = *(*int32)(unsafe.Add(a, uint32(n+8)))
	if F < E {
		e = E
		goto b
	}
	p = n + 16
	G = F
n:
	ag = *(*int32)(unsafe.Add(a, uint32(p)))
	if ag == h {
		goto e
	}
	H = G + -1
	if H != 0 {
		p = p + 4
		G = H
		goto n
	}
	e = f
	goto b
m:
	aj = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aj == 0 {
		d = q
		goto a
	}
	J = -1
	ak = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	al = Fn2158(m, ak, I, c+12)
	a = m.M
	if J < al {
		goto o
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)+8))
	K = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < K {
		d = J
		goto a
	}
	s = -1
	L = K + s
	*(*int32)(unsafe.Add(a, uint32(r))) = L
	if L == 0 {
		w = r
		x = s
		goto f
	}
	d = s
	goto a
f:
	Fn2144(m, w)
	a = m.M
	d = x
	goto a
o:
	k = *(*int32)(unsafe.Add(a, uint32(c)+8))
	N = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if N != 0 {
		goto p
	}
	O = *(*int32)(unsafe.Add(a, uint32(k)))
	if O <= 1073741823 {
		goto q
	}
	d = 1
	goto a
p:
	t = Fn2162(m, N, k, 3)
	a = m.M
	u = *(*int32)(unsafe.Add(a, uint32(c)+12))
	R = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < R {
		goto h
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = S
	if S != 0 {
		goto h
	}
	Fn2144(m, u)
	a = m.M
h:
	v = *(*int32)(unsafe.Add(a, uint32(c)+8))
	T = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < T {
		d = t
		goto a
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = U
	if U != 0 {
		d = t
		goto a
	}
	w = v
	x = t
	goto f
q:
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = P
	Q = 1
	if P == 0 {
		w = k
		x = Q
		goto f
	}
	d = Q
	goto a
j:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
	ap = Fn2828(m, l, 20280940, b+8, 2)
	a = m.M
	g = ap
	goto c
}
func Fn2992(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32) int32 {
	c := m.M
	var ao, b, L, N, e, ap, O, P, Q, f, t, o, R, u, S, v int32
	var g, T, p, U, V, w, W, X, Y, Z, h, a, x, y, i, j int32
	var z, aa, ab, q, A, B, ac, C, ad, k, ae, r, af, ag, D, E int32
	var F, G, s, d, l, n, ah, H, I, ai, aj, ak, al, J, am, an int32
	var K int32
	ao = m.G0
	b = ao - 16
	m.G0 = b
	if l9 != 0 {
		goto e
	}
	L = l4
f:
	*(*int32)(unsafe.Add(c, uint32(b)+8)) = L + l3
	N = 0
	e = *(*int32)(unsafe.Add(c, uint32(l7+8)))
	if l0 == N {
		goto g
	}
	ap = *(*int32)(unsafe.Add(c, uint32(l0+20)))
	if l9 != 0 {
		goto h
	}
	O = l1
i:
	Q = ap + O
j:
	if N < l5 {
		goto k
	}
	f = 0
l:
	*(*int32)(unsafe.Add(c, uint32(b)+12)) = Q
	t = int32(*(*int8)(unsafe.Add(c, uint32(l6))))
	o = t & 255
	if o == 0 {
		goto b
	}
	if o == 127 {
		goto b
	}
	R = 1
	if R <= t {
		goto m
	}
	s = 0
	d = l4
	l = f
	n = R
a:
	ah = 0
	if ah < d {
		goto n
	}
	H = ah
o:
	if l < d {
		goto p
	}
	I = l
q:
	ai = 1
	if ai < I {
		goto r
	}
	aj = ai
s:
	ak = aj - d
	al = 0
	if al < ak {
		goto t
	}
	J = al
u:
	if n != 0 {
		goto v
	}
	am = l7
w:
	Fn2993(m, l0, b+12, l2, b+8, H, J, am, e, l8, l9)
	c = m.M
	if n != 0 {
		goto x
	}
	an = e
y:
	K = an + s + J + H
c:
	m.G0 = b + 16
	return K
e:
	L = 0
	goto f
g:
	*(*int32)(unsafe.Add(c, uint32(l8))) = 127
	if l9 != 0 {
		goto z
	}
	P = l1
A:
	Q = P
	goto j
h:
	O = 0
	goto i
z:
	P = 0
	goto A
k:
	f = l5
	goto l
b:
	s = 0
	d = l4
	l = f
	n = 1
	goto a
m:
	if f < l4 {
		goto B
	}
	u = f
C:
	S = 1
	if uint32(S) < uint32(u) {
		goto D
	}
	v = S
E:
	if uint32(v) < uint32(o) {
		goto F
	}
	g = o
G:
	if uint32(l4) < uint32(g) {
		goto H
	}
	T = g
I:
	if l4 < 0 {
		goto J
	}
	p = T
K:
	U = g - l4
	V = 0
	if V < U {
		goto L
	}
	w = V
M:
	W = 0
	Fn2993(m, l0, b+12, l2, b+8, p, w, W, e, l8, l9)
	c = m.M
	X = w + p
	Y = f - g
	Z = l4 - p
	if W < Z {
		goto N
	}
	if Y < 1 {
		K = X
		goto c
	}
N:
	h = X
	a = Z
	x = Y
	y = t
	i = 1
d:
	j = x - e
	z = int32(*(*uint8)(unsafe.Add(c, uint32(l6+i))))
	if z == 0 {
		q = y
		A = i
		goto O
	}
	aa = 0
	if z == 127 {
		s = h
		d = a
		l = j
		n = aa
		goto a
	}
	ab = base.I32_extend8_s(z)
	if ab < 1 {
		s = h
		d = a
		l = j
		n = aa
		goto a
	}
	q = ab
	A = i + 1
O:
	if j < a {
		goto P
	}
	B = j
Q:
	ac = 1
	if ac < B {
		goto R
	}
	C = ac
S:
	ad = q & 255
	if C < ad {
		goto T
	}
	k = ad
U:
	if a < k {
		goto V
	}
	ae = k
W:
	if a < 0 {
		goto X
	}
	r = ae
Y:
	af = k - a
	ag = 0
	if ag < af {
		goto Z
	}
	D = ag
aa:
	Fn2993(m, l0, b+12, l2, b+8, r, D, l7, e, l8, l9)
	c = m.M
	E = e + h + D + r
	F = j - k
	G = a - r
	if 0 < G {
		h = E
		a = G
		x = F
		y = q
		i = A
		goto d
	}
	if 1 <= F {
		h = E
		a = G
		x = F
		y = q
		i = A
		goto d
	}
	K = E
	goto c
B:
	u = l4
	goto C
D:
	v = u
	goto E
F:
	g = v
	goto G
H:
	T = l4
	goto I
J:
	p = 0
	goto K
L:
	w = U
	goto M
P:
	B = a
	goto Q
R:
	C = B
	goto S
T:
	k = C
	goto U
V:
	ae = a
	goto W
X:
	r = 0
	goto Y
Z:
	D = af
	goto aa
n:
	H = d
	goto o
p:
	I = d
	goto q
r:
	aj = I
	goto s
t:
	J = ak
	goto u
v:
	am = 0
	goto w
x:
	an = 0
	goto y
}
func Fn3032(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var D, E, l, n, F, g, b, o, d, G, H, I, J, K, L, N int32
	var O, P, p, q, h, Q, e, r, s, t, f, u, v, w, x, i int32
	var y, z, j, k, A, R, B, C, c int32
	var S, T int64
	if 1114111 < uint32(l0) {
		l = 0
		goto c
	}
	D = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l0)>>6)&67108862)+uint32(_consts[53]))))
	E = int32(*(*uint16)(unsafe.Add(a, uint32(D<<8|l0&127<<1)+uint32(_consts[54]))))
	l = E
c:
	n = l << 4
	F = int32(*(*uint8)(unsafe.Add(a, uint32(n)+uint32(_consts[55]))))
	if F&64 == 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[56])))
	b = int32(uint32(g)>>20) & 7
	if b == 0 {
		goto b
	}
	o = 2
	d = g&65535<<(uint(o)%32) + g>>24<<(uint(o)%32)
	G = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(l1))) = G
	if b == 1 {
		c = b
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(l1+4))) = H
	if b == 2 {
		c = b
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(l1+8))) = I
	if b == 3 {
		c = b
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(l1+12))) = J
	if b == 4 {
		c = b
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(l1+16))) = K
	if b == 5 {
		c = b
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[62])))
	*(*int32)(unsafe.Add(a, uint32(l1+20))) = L
	if b == 6 {
		c = b
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(l1+24))) = N
	return b
d:
	*(*int32)(unsafe.Add(a, uint32(l1))) = h + l0
	return 1
a:
	return c
b:
	if 1114111 < uint32(l0) {
		p = 0
		goto e
	}
	O = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l0)>>6)&67108862)+uint32(_consts[53]))))
	P = int32(*(*uint16)(unsafe.Add(a, uint32(O<<8|l0&127<<1)+uint32(_consts[54]))))
	p = P
e:
	q = p << 4
	h = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[56])))
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(q)+uint32(_consts[55]))))
	if Q&64 == 0 {
		goto d
	}
	e = h >> 24
	if e < 1 {
		c = e
		goto a
	}
	r = e & 3
	s = h & 65535 << 2
	if uint32(e) < 4 {
		y = 0
		goto f
	}
	t = 0
	f = t
	u = t
g:
	v = l1 + f
	w = s + 17144256 + f
	S = *(*int64)(unsafe.Add(a, uint32(w)))
	*(*int64)(unsafe.Add(a, uint32(v))) = S
	x = 8
	T = *(*int64)(unsafe.Add(a, uint32(w+x)))
	*(*int64)(unsafe.Add(a, uint32(v+x))) = T
	i = u + 4
	if e&2147483644 != i {
		f = f + 16
		u = i
		goto g
	}
	if r == 0 {
		c = e
		goto a
	}
	y = i
f:
	z = y << 2
	j = z + s + 17144256
	k = l1 + z
	A = r
h:
	R = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(k))) = R
	B = 4
	C = A + -1
	if C != 0 {
		j = j + B
		k = k + B
		A = C
		goto h
	}
	c = e
	goto a
}
func Fn3046(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var Q, b, cC, aE, aF, cD, cE, cF, W, aG, aH, aI, aJ, aK, r, aL int32
	var X, aM, aN, aO, Y, I, R, S, T, s, cG, cH, cI, e, cJ, aP int32
	var aQ, cK, cL, Z, cM, cN, cO, cP, c, j, aR, d, k, o, aS, cQ int32
	var aT, aU, l, n, t, p, aV, cR, aW, aX, aY, cS, aZ, cT, a0, a1 int32
	var a2, cU, aa, a3, J, a4, a5, u, v, cV, a6, cW, a7, cX, cY, a8 int32
	var ab, ac, w, a9, ba, ad, ae, bb, cZ, bc, bd, be, bf, bg, f, g int32
	var c0, bh, c1, bi, c2, bj, c3, bk, c4, c5, c6, c7, bl, bm, c8, bn int32
	var bo, bp, c9, af, bq, K, br, bs, x, y, da, bt, db, dc, dd, bu int32
	var ag, ah, z, bv, bw, ai, aj, bx, de, by, bz, bA, bB, bC, h, i int32
	var df, bD, dg, bE, dh, di, dj, dk, dl, dm, bF, bG, dn, bH, bI, bJ int32
	var do, bK, bL, bM, L, bN, bO, A, B, dp, bP, dq, bQ, dr, ds, bR int32
	var ak, bS, al, am, an, dt, bT, bU, du, bV, bW, dv, bX, bY, bZ, N int32
	var b0, b1, C, D, dw, b2, dx, b3, dy, dz, b4, ao, b5, ap, aq, ar int32
	var dA, b6, b7, dB, b8, b9, dC, ca, cb, cc, O, cd, ce, E, F, dD int32
	var cf, dE, dF, dG, cg, as, ch, at, au, av, dH, ci, cj, dI, ck, cl int32
	var cm, dJ, cn, co, cp, P, cq, cr, G, H, dK, cs, dL, ct, dM, dN int32
	var cu, aw, cv, ax, ay, az, dO, cw, aA, cx, cy, cz, cA, dP, cB, aB int32
	var aC, aD, U, V, dQ, dR, dS, dT, dU, q int32
	_, _ = cS, dU
	Q = 0
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	cC = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if cC == l1 {
		q = Q
		goto c
	}
	if l1 != 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 20275416
	aE = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aE {
		q = Q
		goto c
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = aF
	if aF != 0 {
		q = Q
		goto c
	}
	Fn2144(m, b)
	a = m.M
	return 0
c:
	return q
o:
	cD = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if cD != 20225472 {
		goto d
	}
	cE = *(*int32)(unsafe.Add(a, uint32(b)))
	if cE != 1 {
		goto d
	}
	cF = *(*int32)(unsafe.Add(a, uint32(b+12)))
	if cF != -1 {
		goto d
	}
	W = *(*int32)(unsafe.Add(a, uint32(b+16)))
	if W&3 == 0 {
		goto p
	}
d:
	aG = *(*int32)(unsafe.Add(a, uint32(b+16)))
	if aG&64 != 0 {
		r = 127
		goto q
	}
	aH = 2
	aI = int32(uint32(aG)>>(uint(aH)%32)) & 7
	if aI == aH {
		goto r
	}
	aJ = 1114111
s:
	if aI == 1 {
		goto t
	}
	aK = aJ
u:
	r = aK
q:
	if l1 != 0 {
		goto v
	}
	c = 20275416
b:
	if c == 0 {
		goto e
	}
	j = 0
	aR = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if l1 < aR {
		goto w
	}
	d = aR
x:
	if d == 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(b+16)))
	o = k & 32
	if o == 0 {
		goto y
	}
	if k&64 != 0 {
		goto z
	}
	aS = 28
A:
	aT = b + aS
B:
	aU = 7
	l = int32(uint32(k)>>2) & aU
	n = *(*int32)(unsafe.Add(a, uint32(c+16)))
	t = int32(uint32(n)>>2) & aU
	p = n & 32
	if p == 0 {
		goto C
	}
	if n&64 != 0 {
		goto D
	}
	aV = 28
E:
	aW = c + aV
F:
	if l != t {
		goto G
	}
	aX = l * d
	if aX == 0 {
		goto h
	}
	aY = l * j
	base.MemoryCopy(m, aW+aY, aT+aY, aX)
h:
	aA = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = c
	cx = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < cx {
		q = j
		goto c
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = cy
	if cy != 0 {
		q = j
		goto c
	}
	Fn2144(m, aA)
	a = m.M
	return 0
e:
	q = -1
	goto c
p:
	if W&32 == 0 {
		goto H
	}
	cz = Fn3041(m, b, l1)
	a = m.M
	if cz == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = cz
	return 0
r:
	aJ = 65535
	goto s
t:
	aK = 255
	goto u
v:
	if 128 <= uint32(r) {
		goto I
	}
	aL = 1
	I = 20
	R = aL
	S = 0
	T = 64
	s = aL
f:
	if -1 < l1 {
		goto J
	}
	cG = 0
	cH = *(*int32)(unsafe.Add(a, _consts[64]))
	Fn4116(m, cH, 16786371)
	a = m.M
	c = cG
	goto b
K:
	cO = 0
	cP = *(*int32)(unsafe.Add(a, _consts[64]))
	Fn4116(m, cP, 16786321)
	a = m.M
	c = cO
	goto b
I:
	X = 28
	if !(256 <= uint32(r)) {
		aM = 1
		aN = 0
		I = X
		R = aM
		S = aN
		T = aN
		s = aM
		goto f
	}
	if !(65536 <= uint32(r)) {
		aO = 0
		I = X
		R = aO
		S = 1
		T = aO
		s = 2
		goto f
	}
	if 1114112 <= uint32(r) {
		goto K
	}
	Y = 0
	I = X
	R = Y
	S = Y
	T = Y
	s = 4
	goto f
J:
	if !(uint32(l1) < uint32(int32(uint32(I^2147483647)>>(uint(base.I32_ctz(s))%32)))) {
		cI = Fn4137(m)
		a = m.M
		c = cI
		goto b
	}
	e = Fn2372(m, I+s*(l1+1))
	a = m.M
	if e == 0 {
		cJ = Fn4137(m)
		a = m.M
		c = cJ
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e+4))) = 20225472
	aP = *(*int32)(unsafe.Add(a, _consts[65]))
	if 1073741823 < aP {
		goto L
	}
	*(*int32)(unsafe.Add(a, _consts[65])) = aP + 1
L:
	Fn2197(m, e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(e+8))) = l1
	aQ = e + 16
	cK = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = cK&-256 | s<<2 | T | 32
	if !(127 < uint32(r)) {
		cL = 0
		*(*uint8)(unsafe.Add(a, uint32(e+20+l1))) = uint8(cL)
		c = e
		goto b
	}
	Z = e + 28
	if R != 0 {
		cM = 0
		*(*uint8)(unsafe.Add(a, uint32(Z+l1))) = uint8(cM)
		*(*int64)(unsafe.Add(a, uint32(e+20))) = 0
		c = e
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(e+20))) = 0
	if S != 0 {
		cN = 0
		*(*uint16)(unsafe.Add(a, uint32(Z+l1<<1))) = uint16(cN)
		c = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(Z+l1<<2))) = 0
	c = e
	goto b
w:
	d = l1
	goto x
a:
	goto h
y:
	cQ = *(*int32)(unsafe.Add(a, uint32(b+28)))
	aT = cQ
	goto B
z:
	aS = 20
	goto A
C:
	cR = *(*int32)(unsafe.Add(a, uint32(c+28)))
	aW = cR
	goto F
D:
	aV = 20
	goto E
G:
	cS = base.B2i32(l != 1)
	if l != 1 {
		goto i
	}
	if t != 2 {
		goto i
	}
	if p == 0 {
		goto M
	}
	if n&64 != 0 {
		goto N
	}
	aZ = 28
O:
	a0 = c + aZ
P:
	a1 = 0
	if o == a1 {
		goto Q
	}
	if k&64 != 0 {
		goto R
	}
	a2 = 28
S:
	aa = b + a2
T:
	a3 = a0 + a1
	J = aa + j
	a4 = J + d
	a5 = J + d&-4
	if uint32(a5) <= uint32(J) {
		ac = a3
		w = J
		goto U
	}
	u = a3
	v = J
V:
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	*(*uint16)(unsafe.Add(a, uint32(u))) = uint16(cV)
	a6 = 2
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(v+1))))
	*(*uint16)(unsafe.Add(a, uint32(u+a6))) = uint16(cW)
	a7 = 4
	cX = int32(*(*uint8)(unsafe.Add(a, uint32(v+a6))))
	*(*uint16)(unsafe.Add(a, uint32(u+a7))) = uint16(cX)
	cY = int32(*(*uint8)(unsafe.Add(a, uint32(v+3))))
	*(*uint16)(unsafe.Add(a, uint32(u+6))) = uint16(cY)
	a8 = u + 8
	ab = v + a7
	if uint32(ab) < uint32(a5) {
		u = a8
		v = ab
		goto V
	}
	ac = a8
	w = ab
U:
	if uint32(a4) <= uint32(w) {
		goto a
	}
	a9 = d + j + aa
	ba = (a9 - w) & 7
	if ba != 0 {
		goto W
	}
	bf = w
	bg = ac
X:
	if 4294967288 < uint32(w-a9) {
		goto a
	}
	f = bf
	g = bg
Y:
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(c0)
	bh = 2
	c1 = int32(*(*uint8)(unsafe.Add(a, uint32(f+1))))
	*(*uint16)(unsafe.Add(a, uint32(g+bh))) = uint16(c1)
	bi = 4
	c2 = int32(*(*uint8)(unsafe.Add(a, uint32(f+bh))))
	*(*uint16)(unsafe.Add(a, uint32(g+bi))) = uint16(c2)
	bj = 6
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(f+3))))
	*(*uint16)(unsafe.Add(a, uint32(g+bj))) = uint16(c3)
	bk = 8
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(f+bi))))
	*(*uint16)(unsafe.Add(a, uint32(g+bk))) = uint16(c4)
	c5 = int32(*(*uint8)(unsafe.Add(a, uint32(f+5))))
	*(*uint16)(unsafe.Add(a, uint32(g+10))) = uint16(c5)
	c6 = int32(*(*uint8)(unsafe.Add(a, uint32(f+bj))))
	*(*uint16)(unsafe.Add(a, uint32(g+12))) = uint16(c6)
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(f+7))))
	*(*uint16)(unsafe.Add(a, uint32(g+14))) = uint16(c7)
	bl = f + bk
	if uint32(bl) < uint32(a4) {
		f = bl
		g = g + 16
		goto Y
	}
	goto a
i:
	if l != 1 {
		goto j
	}
	if t != 4 {
		goto j
	}
	if p == 0 {
		goto Z
	}
	if n&64 != 0 {
		goto aa
	}
	bm = 28
ab:
	bn = c + bm
ac:
	bo = 0
	if o == bo {
		goto ad
	}
	if k&64 != 0 {
		goto ae
	}
	bp = 28
af:
	af = b + bp
ag:
	bq = bn + bo
	K = af + j
	br = K + d
	bs = K + d&-4
	if uint32(bs) <= uint32(K) {
		ah = bq
		z = K
		goto ah
	}
	x = bq
	y = K
ai:
	da = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	*(*int32)(unsafe.Add(a, uint32(x))) = da
	bt = 4
	db = int32(*(*uint8)(unsafe.Add(a, uint32(y+1))))
	*(*int32)(unsafe.Add(a, uint32(x+bt))) = db
	dc = int32(*(*uint8)(unsafe.Add(a, uint32(y+2))))
	*(*int32)(unsafe.Add(a, uint32(x+8))) = dc
	dd = int32(*(*uint8)(unsafe.Add(a, uint32(y+3))))
	*(*int32)(unsafe.Add(a, uint32(x+12))) = dd
	bu = x + 16
	ag = y + bt
	if uint32(ag) < uint32(bs) {
		x = bu
		y = ag
		goto ai
	}
	ah = bu
	z = ag
ah:
	if uint32(br) <= uint32(z) {
		goto a
	}
	bv = d + j + af
	bw = (bv - z) & 7
	if bw != 0 {
		goto aj
	}
	bB = z
	bC = ah
ak:
	if 4294967288 < uint32(z-bv) {
		goto a
	}
	h = bB
	i = bC
al:
	df = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	*(*int32)(unsafe.Add(a, uint32(i))) = df
	bD = 4
	dg = int32(*(*uint8)(unsafe.Add(a, uint32(h+1))))
	*(*int32)(unsafe.Add(a, uint32(i+bD))) = dg
	bE = 8
	dh = int32(*(*uint8)(unsafe.Add(a, uint32(h+2))))
	*(*int32)(unsafe.Add(a, uint32(i+bE))) = dh
	di = int32(*(*uint8)(unsafe.Add(a, uint32(h+3))))
	*(*int32)(unsafe.Add(a, uint32(i+12))) = di
	dj = int32(*(*uint8)(unsafe.Add(a, uint32(h+bD))))
	*(*int32)(unsafe.Add(a, uint32(i+16))) = dj
	dk = int32(*(*uint8)(unsafe.Add(a, uint32(h+5))))
	*(*int32)(unsafe.Add(a, uint32(i+20))) = dk
	dl = int32(*(*uint8)(unsafe.Add(a, uint32(h+6))))
	*(*int32)(unsafe.Add(a, uint32(i+24))) = dl
	dm = int32(*(*uint8)(unsafe.Add(a, uint32(h+7))))
	*(*int32)(unsafe.Add(a, uint32(i+28))) = dm
	bF = h + bE
	if uint32(bF) < uint32(br) {
		h = bF
		i = i + 32
		goto al
	}
	goto a
M:
	cT = *(*int32)(unsafe.Add(a, uint32(c+28)))
	a0 = cT
	goto P
N:
	aZ = 20
	goto O
Q:
	cU = *(*int32)(unsafe.Add(a, uint32(b+28)))
	aa = cU
	goto T
R:
	a2 = 20
	goto S
W:
	ad = w
	ae = ac
	bb = ba
am:
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
	*(*uint16)(unsafe.Add(a, uint32(ae))) = uint16(cZ)
	bc = ae + 2
	bd = ad + 1
	be = bb + -1
	if be != 0 {
		ad = bd
		ae = bc
		bb = be
		goto am
	}
	bf = bd
	bg = bc
	goto X
j:
	if l != 2 {
		goto k
	}
	if t != 4 {
		goto k
	}
	if p == 0 {
		goto an
	}
	if n&64 != 0 {
		goto ao
	}
	bG = 28
ap:
	bH = c + bG
aq:
	bI = 0
	if o == bI {
		goto ar
	}
	if k&64 != 0 {
		goto as
	}
	bJ = 28
at:
	bK = b + bJ
au:
	bL = bH + bI
	bM = 1
	L = bK + 0
	bN = L + d<<(uint(bM)%32)
	bO = L + d&2147483644<<(uint(bM)%32)
	if uint32(bO) <= uint32(L) {
		bS = bL
		al = L
		goto av
	}
	A = bL
	B = L
aw:
	dp = int32(*(*uint16)(unsafe.Add(a, uint32(B))))
	*(*int32)(unsafe.Add(a, uint32(A))) = dp
	bP = 4
	dq = int32(*(*uint16)(unsafe.Add(a, uint32(B+2))))
	*(*int32)(unsafe.Add(a, uint32(A+bP))) = dq
	bQ = 8
	dr = int32(*(*uint16)(unsafe.Add(a, uint32(B+bP))))
	*(*int32)(unsafe.Add(a, uint32(A+bQ))) = dr
	ds = int32(*(*uint16)(unsafe.Add(a, uint32(B+6))))
	*(*int32)(unsafe.Add(a, uint32(A+12))) = ds
	bR = A + 16
	ak = B + bQ
	if uint32(ak) < uint32(bO) {
		A = bR
		B = ak
		goto aw
	}
	bS = bR
	al = ak
av:
	if uint32(bN) <= uint32(al) {
		goto a
	}
	am = bS
	an = al
ax:
	dt = int32(*(*uint16)(unsafe.Add(a, uint32(an))))
	*(*int32)(unsafe.Add(a, uint32(am))) = dt
	bT = an + 2
	if uint32(bT) < uint32(bN) {
		am = am + 4
		an = bT
		goto ax
	}
	goto a
Z:
	c8 = *(*int32)(unsafe.Add(a, uint32(c+28)))
	bn = c8
	goto ac
aa:
	bm = 20
	goto ab
ad:
	c9 = *(*int32)(unsafe.Add(a, uint32(b+28)))
	af = c9
	goto ag
ae:
	bp = 20
	goto af
aj:
	ai = z
	aj = ah
	bx = bw
ay:
	de = int32(*(*uint8)(unsafe.Add(a, uint32(ai))))
	*(*int32)(unsafe.Add(a, uint32(aj))) = de
	by = aj + 4
	bz = ai + 1
	bA = bx + -1
	if bA != 0 {
		ai = bz
		aj = by
		bx = bA
		goto ay
	}
	bB = bz
	bC = by
	goto ak
k:
	if l != 2 {
		goto l
	}
	if t != 1 {
		goto l
	}
	if p == 0 {
		goto az
	}
	if n&64 != 0 {
		goto aA
	}
	bU = 28
aB:
	bV = c + bU
aC:
	if o == 0 {
		goto aD
	}
	if k&64 != 0 {
		goto aE
	}
	bW = 28
aF:
	bX = b + bW
aG:
	bY = bV + j
	bZ = 1
	N = bX + 0
	b0 = N + d<<(uint(bZ)%32)
	b1 = N + d&2147483644<<(uint(bZ)%32)
	if uint32(b1) <= uint32(N) {
		b5 = bY
		ap = N
		goto aH
	}
	C = bY
	D = N
aI:
	dw = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	*(*uint8)(unsafe.Add(a, uint32(C))) = uint8(dw)
	b2 = 2
	dx = int32(*(*uint8)(unsafe.Add(a, uint32(D+b2))))
	*(*uint8)(unsafe.Add(a, uint32(C+1))) = uint8(dx)
	b3 = 4
	dy = int32(*(*uint8)(unsafe.Add(a, uint32(D+b3))))
	*(*uint8)(unsafe.Add(a, uint32(C+b2))) = uint8(dy)
	dz = int32(*(*uint8)(unsafe.Add(a, uint32(D+6))))
	*(*uint8)(unsafe.Add(a, uint32(C+3))) = uint8(dz)
	b4 = C + b3
	ao = D + 8
	if uint32(ao) < uint32(b1) {
		C = b4
		D = ao
		goto aI
	}
	b5 = b4
	ap = ao
aH:
	if uint32(b0) <= uint32(ap) {
		goto a
	}
	aq = b5
	ar = ap
aJ:
	dA = int32(*(*uint8)(unsafe.Add(a, uint32(ar))))
	*(*uint8)(unsafe.Add(a, uint32(aq))) = uint8(dA)
	b6 = ar + 2
	if uint32(b6) < uint32(b0) {
		aq = aq + 1
		ar = b6
		goto aJ
	}
	goto a
an:
	dn = *(*int32)(unsafe.Add(a, uint32(c+28)))
	bH = dn
	goto aq
ao:
	bG = 20
	goto ap
ar:
	do = *(*int32)(unsafe.Add(a, uint32(b+28)))
	bK = do
	goto au
as:
	bJ = 20
	goto at
l:
	if l != 4 {
		goto m
	}
	if t != 1 {
		goto m
	}
	if p == 0 {
		goto aK
	}
	if n&64 != 0 {
		goto aL
	}
	b7 = 28
aM:
	b8 = c + b7
aN:
	if o == 0 {
		goto aO
	}
	if k&64 != 0 {
		goto aP
	}
	b9 = 28
aQ:
	ca = b + b9
aR:
	cb = b8 + j
	cc = 2
	O = ca + 0
	cd = O + d<<(uint(cc)%32)
	ce = O + d&1073741820<<(uint(cc)%32)
	if uint32(ce) <= uint32(O) {
		ch = cb
		at = O
		goto aS
	}
	E = cb
	F = O
aT:
	dD = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*uint8)(unsafe.Add(a, uint32(E))) = uint8(dD)
	cf = 4
	dE = *(*int32)(unsafe.Add(a, uint32(F+cf)))
	*(*uint8)(unsafe.Add(a, uint32(E+1))) = uint8(dE)
	dF = *(*int32)(unsafe.Add(a, uint32(F+8)))
	*(*uint8)(unsafe.Add(a, uint32(E+2))) = uint8(dF)
	dG = *(*int32)(unsafe.Add(a, uint32(F+12)))
	*(*uint8)(unsafe.Add(a, uint32(E+3))) = uint8(dG)
	cg = E + cf
	as = F + 16
	if uint32(as) < uint32(ce) {
		E = cg
		F = as
		goto aT
	}
	ch = cg
	at = as
aS:
	if uint32(cd) <= uint32(at) {
		goto a
	}
	au = ch
	av = at
aU:
	dH = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*uint8)(unsafe.Add(a, uint32(au))) = uint8(dH)
	ci = av + 4
	if uint32(ci) < uint32(cd) {
		au = au + 1
		av = ci
		goto aU
	}
	goto a
az:
	du = *(*int32)(unsafe.Add(a, uint32(c+28)))
	bV = du
	goto aC
aA:
	bU = 20
	goto aB
aD:
	dv = *(*int32)(unsafe.Add(a, uint32(b+28)))
	bX = dv
	goto aG
aE:
	bW = 20
	goto aF
m:
	if p == 0 {
		goto aV
	}
	if n&64 != 0 {
		goto aW
	}
	cj = 28
aX:
	ck = c + cj
aY:
	cl = 0
	if o == cl {
		goto aZ
	}
	if k&64 != 0 {
		goto a0
	}
	cm = 28
a1:
	cn = b + cm
a2:
	co = ck + cl
	cp = 2
	P = cn + 0
	cq = P + d<<(uint(cp)%32)
	cr = P + d&1073741820<<(uint(cp)%32)
	if uint32(cr) <= uint32(P) {
		cv = co
		ax = P
		goto a3
	}
	G = co
	H = P
a4:
	dK = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*uint16)(unsafe.Add(a, uint32(G))) = uint16(dK)
	cs = 4
	dL = *(*int32)(unsafe.Add(a, uint32(H+cs)))
	*(*uint16)(unsafe.Add(a, uint32(G+2))) = uint16(dL)
	ct = 8
	dM = *(*int32)(unsafe.Add(a, uint32(H+ct)))
	*(*uint16)(unsafe.Add(a, uint32(G+cs))) = uint16(dM)
	dN = *(*int32)(unsafe.Add(a, uint32(H+12)))
	*(*uint16)(unsafe.Add(a, uint32(G+6))) = uint16(dN)
	cu = G + ct
	aw = H + 16
	if uint32(aw) < uint32(cr) {
		G = cu
		H = aw
		goto a4
	}
	cv = cu
	ax = aw
a3:
	if uint32(cq) <= uint32(ax) {
		goto a
	}
	ay = cv
	az = ax
a5:
	dO = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*uint16)(unsafe.Add(a, uint32(ay))) = uint16(dO)
	cw = az + 4
	if uint32(cw) < uint32(cq) {
		ay = ay + 2
		az = cw
		goto a5
	}
	goto a
aK:
	dB = *(*int32)(unsafe.Add(a, uint32(c+28)))
	b8 = dB
	goto aN
aL:
	b7 = 20
	goto aM
aO:
	dC = *(*int32)(unsafe.Add(a, uint32(b+28)))
	ca = dC
	goto aR
aP:
	b9 = 20
	goto aQ
aV:
	dI = *(*int32)(unsafe.Add(a, uint32(c+28)))
	ck = dI
	goto aY
aW:
	cj = 20
	goto aX
aZ:
	dJ = *(*int32)(unsafe.Add(a, uint32(b+28)))
	cn = dJ
	goto a2
a0:
	cm = 20
	goto a1
H:
	cA = int32(uint32(W)>>2) & 7
	dP = base.I32_div_u_s(int32(2147483647), cA)
	if dP <= l1 {
		goto g
	}
	cB = cA * (l1 + 1)
	aB = *(*int32)(unsafe.Add(a, uint32(b+24)))
	aC = *(*int32)(unsafe.Add(a, uint32(b+28)))
	if aB == aC {
		goto a6
	}
	if aB == 0 {
		goto a7
	}
	Fn2365(m, aB)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b+20))) = 0
a7:
	aD = Fn2374(m, aC, cB)
	a = m.M
	if aD == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b+28))) = aD
	V = aD
a8:
	*(*int32)(unsafe.Add(a, uint32(b+8))) = l1
	dQ = *(*int32)(unsafe.Add(a, uint32(b+16)))
	switch int32(uint32(dQ)>>2)&7 + -1 {
	case 0:
		goto a9
	case 1:
		goto ba
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(V+l1<<2))) = 0
n:
	if l1 < 536870911 {
		q = Q
		goto c
	}
g:
	dT = *(*int32)(unsafe.Add(a, _consts[0]))
	dU = Fn1132(m, dT)
	a = m.M
	goto e
a6:
	U = Fn2374(m, aC, cB)
	a = m.M
	if U == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b+24))) = U
	*(*int32)(unsafe.Add(a, uint32(b+20))) = l1
	*(*int32)(unsafe.Add(a, uint32(b+28))) = U
	V = U
	goto a8
ba:
	dS = 0
	*(*uint16)(unsafe.Add(a, uint32(V+l1<<1))) = uint16(dS)
	goto n
a9:
	dR = 0
	*(*uint8)(unsafe.Add(a, uint32(V+l1))) = uint8(dR)
	goto n
}
func Fn3126(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var b7, s, aL, aM, am, an, w, e, aN, aO, b8, aP, ao, O, y, aQ int32
	var aR, B, P, Q, ap, aq, aS, aT, aU, aV, R, C, aW, aX, ar, aY int32
	var aZ, f, b, t, a0, a1, ad, a2, as, ae, a3, at, a4, a5, b9, a6 int32
	var au, af, a7, a8, a9, S, I, k, l, n, av, ba, ca, bb, bc, bd int32
	var be, cb, bf, aw, T, z, bg, bh, D, U, V, ax, ay, bi, bj, bk int32
	var bl, W, E, bm, bn, az, bo, bp, g, c, u, bq, br, ag, bs, aA int32
	var ah, bt, aB, bu, bv, cc, bw, aC, ai, bx, by, bz, X, J, o, p int32
	var h, x, bA, bB, bC, bD, bE, bF, bG, cd, bH, aD, Y, A, bI, bJ int32
	var F, Z, aa, aE, aF, bK, bL, bM, bN, ab, G, bO, bP, aG, bQ, bR int32
	var i, d, v, bS, bT, aj, bU, aH, ak, bV, aI, bW, bX, ce, bY, aJ int32
	var al, bZ, b0, b1, ac, K, q, r, j, aK, L, H, b2, b3, b4, b5 int32
	var b6, N int32
	b7 = m.G0
	s = b7 - 16
	m.G0 = s
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = l0
	switch l5 + -1 {
	case 0:
		am = 0
		an = 1
		goto j
	case 1:
		goto w
	default:
		N = -3
	case 5:
		goto x
	}
e:
	m.G0 = s + 16
	return N
j:
	if l1 <= 536870910 {
		goto y
	}
	N = -1
	goto e
x:
	aM = 1
	am = aM
	an = aM
	goto j
w:
	aL = 0
	am = aL
	an = aL
	goto j
y:
	w = Fn2358(m, l1<<2+4)
	a = m.M
	if w == 0 {
		N = -1
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = 0
	e = l0 + l1
	if uint32(e) <= uint32(l0) {
		goto f
	}
	if an != 0 {
		goto z
	}
A:
	aN = s + 12
	aO = s + 8
	b8 = *(*int32)(unsafe.Add(a, uint32(aO)))
	aP = w + b8<<2
	ao = *(*int32)(unsafe.Add(a, uint32(aN)))
	if uint32(ao) < uint32(e) {
		goto B
	}
	k = aP
	l = ao
	n = 0
a:
	*(*int32)(unsafe.Add(a, uint32(aN))) = l
	*(*int32)(unsafe.Add(a, uint32(aO))) = (k - w) >> 2
	av = *(*int32)(unsafe.Add(a, uint32(s)+12))
	if n != 0 {
		goto C
	}
	if av == e {
		goto f
	}
C:
	ba = *(*int32)(unsafe.Add(a, uint32(s)+8))
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(av))))
	*(*int32)(unsafe.Add(a, uint32(w+ba<<2))) = ca | 56320
	bb = 1
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = ba + bb
	bc = av + bb
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = bc
	if uint32(bc) < uint32(e) {
		goto A
	}
f:
	b5 = *(*int32)(unsafe.Add(a, uint32(s)+8))
	b6 = 0
	*(*int32)(unsafe.Add(a, uint32(w+b5<<2))) = b6
	if l3 == b6 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = b5
D:
	*(*int32)(unsafe.Add(a, uint32(l2))) = w
	N = 0
	goto e
z:
	if am == 0 {
		goto E
	}
F:
	bd = s + 12
	be = s + 8
	cb = *(*int32)(unsafe.Add(a, uint32(be)))
	bf = w + cb<<2
	aw = *(*int32)(unsafe.Add(a, uint32(bd)))
	if uint32(aw) < uint32(e) {
		goto G
	}
	o = bf
	p = aw
	h = 0
b:
	*(*int32)(unsafe.Add(a, uint32(bd))) = p
	*(*int32)(unsafe.Add(a, uint32(be))) = (o - w) >> 2
	x = *(*int32)(unsafe.Add(a, uint32(s)+12))
	if h != 0 {
		goto H
	}
	if x == e {
		goto f
	}
H:
	if e-x < 3 {
		L = x
		H = h
		goto d
	}
	bA = int32(*(*int8)(unsafe.Add(a, uint32(x))))
	if bA&240 != 224 {
		L = x
		H = h
		goto d
	}
	bB = int32(*(*int8)(unsafe.Add(a, uint32(x+1))))
	if bB&192 != 128 {
		L = x
		H = h
		goto d
	}
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(x+2))))
	if bC&192 != 128 {
		L = x
		H = h
		goto d
	}
	bD = *(*int32)(unsafe.Add(a, uint32(s)+8))
	*(*int32)(unsafe.Add(a, uint32(w+bD<<2))) = bB<<6&4032 | bA<<12&61440 | bC&63
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = bD + 1
	bE = x + 3
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = bE
	if uint32(e) <= uint32(bE) {
		goto f
	}
	goto F
B:
	O = aP
	y = ao
I:
	aQ = int32(*(*int8)(unsafe.Add(a, uint32(y))))
	aR = aQ & 255
	if 0 <= aQ {
		goto J
	}
	f = O
	b = y
	t = aR
K:
	if 223 < uint32(t) {
		goto L
	}
	if 194 <= uint32(t) {
		goto M
	}
	k = f
	l = b
	n = 1
	goto a
N:
	k = S
	l = I
	n = 0
	goto a
g:
	if uint32(I) < uint32(e) {
		O = S
		y = I
		goto I
	}
	goto N
J:
	if y&3 == 0 {
		goto O
	}
	ar = O
	aY = y
	aZ = aR
P:
	*(*int32)(unsafe.Add(a, uint32(ar))) = aZ
	S = ar + 4
	I = aY + 1
	goto g
O:
	if uint32(y+4) <= uint32(e) {
		goto Q
	}
	R = O
	C = y
t:
	if C != e {
		goto R
	}
	k = R
	l = C
	n = 0
	goto a
Q:
	B = O
	P = y
S:
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	if Q&-2139062144 == 0 {
		goto T
	}
	R = B
	C = P
	goto t
U:
	R = aU
	C = aV
	goto t
T:
	*(*int32)(unsafe.Add(a, uint32(B+12))) = int32(uint32(Q) >> 24)
	ap = 127
	*(*int32)(unsafe.Add(a, uint32(B))) = Q & ap
	aq = 8
	aS = 16
	*(*int32)(unsafe.Add(a, uint32(B+aq))) = int32(uint32(Q)>>(uint(aS)%32)) & ap
	aT = 4
	*(*int32)(unsafe.Add(a, uint32(B+aT))) = int32(uint32(Q)>>(uint(aq)%32)) & ap
	aU = B + aS
	aV = P + aT
	if uint32(P+aq) <= uint32(e) {
		B = aU
		P = aV
		goto S
	}
	goto U
R:
	aW = int32(*(*int8)(unsafe.Add(a, uint32(C))))
	aX = aW & 255
	if aW < 0 {
		f = R
		b = C
		t = aX
		goto K
	}
	ar = R
	aY = C
	aZ = aX
	goto P
L:
	if 239 < uint32(t) {
		goto V
	}
	a1 = e - b
	if 2 < a1 {
		goto W
	}
	ad = 2
	if a1 != ad {
		goto k
	}
	a2 = int32(*(*int8)(unsafe.Add(a, uint32(b+1))))
	if -65 < a2 {
		k = f
		l = b
		n = ad
		goto a
	}
	if 4294967199 < uint32(a2) {
		goto X
	}
	if t != 224 {
		goto k
	}
	k = f
	l = b
	n = ad
	goto a
M:
	if !(2 <= e-b) {
		k = f
		l = b
		n = 0
		goto a
	}
	a0 = int32(*(*int8)(unsafe.Add(a, uint32(b+1))))
	if !(a0 <= -65) {
		k = f
		l = b
		n = 2
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = t<<6 + a0&255 + -12416
	S = f + 4
	I = b + 2
	goto g
V:
	if uint32(t) <= 244 {
		goto Y
	}
	k = f
	l = b
	n = 1
	goto a
W:
	as = 2
	ae = int32(*(*int8)(unsafe.Add(a, uint32(b+1))))
	if -65 < ae {
		k = f
		l = b
		n = as
		goto a
	}
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(b+2))))
	if t != 224 {
		goto Z
	}
	if 4294967200 <= uint32(ae) {
		goto l
	}
	k = f
	l = b
	n = as
	goto a
k:
	k = f
	l = b
	n = 0
	goto a
X:
	if t == 237 {
		k = f
		l = b
		n = ad
		goto a
	}
	goto k
l:
	if base.I32_extend8_s(a3) < -64 {
		goto aa
	}
	k = f
	l = b
	n = 3
	goto a
Z:
	if t != 237 {
		goto l
	}
	if 4294967199 < uint32(ae) {
		k = f
		l = b
		n = as
		goto a
	}
	goto l
aa:
	*(*int32)(unsafe.Add(a, uint32(f))) = t<<12 + ae&255<<6 + a3 + -925824
	S = f + 4
	I = b + 3
	goto g
Y:
	at = e - b
	if 3 < at {
		goto ab
	}
	a4 = 0
	if at < 2 {
		k = f
		l = b
		n = a4
		goto a
	}
	a5 = int32(*(*int8)(unsafe.Add(a, uint32(b+1))))
	if a5 <= -65 {
		goto ac
	}
	k = f
	l = b
	n = 2
	goto a
ab:
	au = 2
	af = int32(*(*int8)(unsafe.Add(a, uint32(b+1))))
	if -65 < af {
		k = f
		l = b
		n = au
		goto a
	}
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(b+3))))
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(b+2))))
	if t != 240 {
		goto ad
	}
	if 4294967184 <= uint32(af) {
		goto m
	}
	k = f
	l = b
	n = au
	goto a
ac:
	if 4294967183 < uint32(a5) {
		goto ae
	}
	if t == 240 {
		k = f
		l = b
		n = 2
		goto a
	}
af:
	if at != 3 {
		k = f
		l = b
		n = a4
		goto a
	}
	b9 = int32(*(*int8)(unsafe.Add(a, uint32(b+2))))
	if b9 < -64 {
		goto ag
	}
	a6 = 3
ah:
	k = f
	l = b
	n = a6
	goto a
ae:
	if t != 244 {
		goto af
	}
	k = f
	l = b
	n = 2
	goto a
ag:
	a6 = 0
	goto ah
m:
	if base.I32_extend8_s(a8) <= -65 {
		goto ai
	}
	k = f
	l = b
	n = 3
	goto a
ad:
	if t != 244 {
		goto m
	}
	if 4294967183 < uint32(af) {
		k = f
		l = b
		n = au
		goto a
	}
	goto m
ai:
	if !(base.I32_extend8_s(a7) <= -65) {
		k = f
		l = b
		n = 4
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = t<<18 + af&255<<12 + a8<<6 + a7 + -63447168
	a9 = 4
	S = f + a9
	I = b + a9
	goto g
d:
	Fn2361(m, w)
	a = m.M
	if l4 == 0 {
		goto aj
	}
	if H == 1 {
		goto ak
	}
	b2 = 16912523
al:
	if H != 0 {
		goto am
	}
	b3 = 16962507
an:
	*(*int32)(unsafe.Add(a, uint32(l4))) = b3
aj:
	b4 = -2
	if l3 == 0 {
		N = b4
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = L - l0
	N = b4
	goto e
E:
	bF = s + 12
	bG = s + 8
	cd = *(*int32)(unsafe.Add(a, uint32(bG)))
	bH = w + cd<<2
	aD = *(*int32)(unsafe.Add(a, uint32(bF)))
	if uint32(aD) < uint32(e) {
		goto ao
	}
	q = bH
	r = aD
	j = 0
c:
	*(*int32)(unsafe.Add(a, uint32(bF))) = r
	*(*int32)(unsafe.Add(a, uint32(bG))) = (q - w) >> 2
	aK = *(*int32)(unsafe.Add(a, uint32(s)+12))
	if j != 0 {
		L = aK
		H = j
		goto d
	}
	if aK == e {
		goto f
	}
	L = aK
	H = j
	goto d
G:
	T = bf
	z = aw
ap:
	bg = int32(*(*int8)(unsafe.Add(a, uint32(z))))
	bh = bg & 255
	if 0 <= bg {
		goto aq
	}
	g = T
	c = z
	u = bh
ar:
	if 223 < uint32(u) {
		goto as
	}
	if 194 <= uint32(u) {
		goto at
	}
	o = g
	p = c
	h = 1
	goto b
au:
	o = X
	p = J
	h = 0
	goto b
h:
	if uint32(J) < uint32(e) {
		T = X
		z = J
		goto ap
	}
	goto au
aq:
	if z&3 == 0 {
		goto av
	}
	az = T
	bo = z
	bp = bh
aw:
	*(*int32)(unsafe.Add(a, uint32(az))) = bp
	X = az + 4
	J = bo + 1
	goto h
av:
	if uint32(z+4) <= uint32(e) {
		goto ax
	}
	W = T
	E = z
u:
	if E != e {
		goto ay
	}
	o = W
	p = E
	h = 0
	goto b
ax:
	D = T
	U = z
az:
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	if V&-2139062144 == 0 {
		goto aA
	}
	W = D
	E = U
	goto u
aB:
	W = bk
	E = bl
	goto u
aA:
	*(*int32)(unsafe.Add(a, uint32(D+12))) = int32(uint32(V) >> 24)
	ax = 127
	*(*int32)(unsafe.Add(a, uint32(D))) = V & ax
	ay = 8
	bi = 16
	*(*int32)(unsafe.Add(a, uint32(D+ay))) = int32(uint32(V)>>(uint(bi)%32)) & ax
	bj = 4
	*(*int32)(unsafe.Add(a, uint32(D+bj))) = int32(uint32(V)>>(uint(ay)%32)) & ax
	bk = D + bi
	bl = U + bj
	if uint32(U+ay) <= uint32(e) {
		D = bk
		U = bl
		goto az
	}
	goto aB
ay:
	bm = int32(*(*int8)(unsafe.Add(a, uint32(E))))
	bn = bm & 255
	if bm < 0 {
		g = W
		c = E
		u = bn
		goto ar
	}
	az = W
	bo = E
	bp = bn
	goto aw
as:
	if 239 < uint32(u) {
		goto aC
	}
	br = e - c
	if 2 < br {
		goto aD
	}
	ag = 2
	if br != ag {
		goto n
	}
	bs = int32(*(*int8)(unsafe.Add(a, uint32(c+1))))
	if -65 < bs {
		o = g
		p = c
		h = ag
		goto b
	}
	if 4294967199 < uint32(bs) {
		goto aE
	}
	if u != 224 {
		goto n
	}
	o = g
	p = c
	h = ag
	goto b
at:
	if !(2 <= e-c) {
		o = g
		p = c
		h = 0
		goto b
	}
	bq = int32(*(*int8)(unsafe.Add(a, uint32(c+1))))
	if !(bq <= -65) {
		o = g
		p = c
		h = 2
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = u<<6 + bq&255 + -12416
	X = g + 4
	J = c + 2
	goto h
aC:
	if uint32(u) <= 244 {
		goto aF
	}
	o = g
	p = c
	h = 1
	goto b
aD:
	aA = 2
	ah = int32(*(*int8)(unsafe.Add(a, uint32(c+1))))
	if -65 < ah {
		o = g
		p = c
		h = aA
		goto b
	}
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(c+2))))
	if u != 224 {
		goto aG
	}
	if 4294967200 <= uint32(ah) {
		goto o
	}
	o = g
	p = c
	h = aA
	goto b
n:
	o = g
	p = c
	h = 0
	goto b
aE:
	if u == 237 {
		o = g
		p = c
		h = ag
		goto b
	}
	goto n
o:
	if base.I32_extend8_s(bt) < -64 {
		goto aH
	}
	o = g
	p = c
	h = 3
	goto b
aG:
	if u != 237 {
		goto o
	}
	if 4294967199 < uint32(ah) {
		o = g
		p = c
		h = aA
		goto b
	}
	goto o
aH:
	*(*int32)(unsafe.Add(a, uint32(g))) = u<<12 + ah&255<<6 + bt + -925824
	X = g + 4
	J = c + 3
	goto h
aF:
	aB = e - c
	if 3 < aB {
		goto aI
	}
	bu = 0
	if aB < 2 {
		o = g
		p = c
		h = bu
		goto b
	}
	bv = int32(*(*int8)(unsafe.Add(a, uint32(c+1))))
	if bv <= -65 {
		goto aJ
	}
	o = g
	p = c
	h = 2
	goto b
aI:
	aC = 2
	ai = int32(*(*int8)(unsafe.Add(a, uint32(c+1))))
	if -65 < ai {
		o = g
		p = c
		h = aC
		goto b
	}
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(c+3))))
	by = int32(*(*uint8)(unsafe.Add(a, uint32(c+2))))
	if u != 240 {
		goto aK
	}
	if 4294967184 <= uint32(ai) {
		goto p
	}
	o = g
	p = c
	h = aC
	goto b
aJ:
	if 4294967183 < uint32(bv) {
		goto aL
	}
	if u == 240 {
		o = g
		p = c
		h = 2
		goto b
	}
aM:
	if aB != 3 {
		o = g
		p = c
		h = bu
		goto b
	}
	cc = int32(*(*int8)(unsafe.Add(a, uint32(c+2))))
	if cc < -64 {
		goto aN
	}
	bw = 3
aO:
	o = g
	p = c
	h = bw
	goto b
aL:
	if u != 244 {
		goto aM
	}
	o = g
	p = c
	h = 2
	goto b
aN:
	bw = 0
	goto aO
p:
	if base.I32_extend8_s(by) <= -65 {
		goto aP
	}
	o = g
	p = c
	h = 3
	goto b
aK:
	if u != 244 {
		goto p
	}
	if 4294967183 < uint32(ai) {
		o = g
		p = c
		h = aC
		goto b
	}
	goto p
aP:
	if !(base.I32_extend8_s(bx) <= -65) {
		o = g
		p = c
		h = 4
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = u<<18 + ai&255<<12 + by<<6 + bx + -63447168
	bz = 4
	X = g + bz
	J = c + bz
	goto h
ao:
	Y = bH
	A = aD
aQ:
	bI = int32(*(*int8)(unsafe.Add(a, uint32(A))))
	bJ = bI & 255
	if 0 <= bI {
		goto aR
	}
	i = Y
	d = A
	v = bJ
aS:
	if 223 < uint32(v) {
		goto aT
	}
	if 194 <= uint32(v) {
		goto aU
	}
	q = i
	r = d
	j = 1
	goto c
aV:
	q = ac
	r = K
	j = 0
	goto c
i:
	if uint32(K) < uint32(e) {
		Y = ac
		A = K
		goto aQ
	}
	goto aV
aR:
	if A&3 == 0 {
		goto aW
	}
	aG = Y
	bQ = A
	bR = bJ
aX:
	*(*int32)(unsafe.Add(a, uint32(aG))) = bR
	ac = aG + 4
	K = bQ + 1
	goto i
aW:
	if uint32(A+4) <= uint32(e) {
		goto aY
	}
	ab = Y
	G = A
v:
	if G != e {
		goto aZ
	}
	q = ab
	r = G
	j = 0
	goto c
aY:
	F = Y
	Z = A
a0:
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	if aa&-2139062144 == 0 {
		goto a1
	}
	ab = F
	G = Z
	goto v
a2:
	ab = bM
	G = bN
	goto v
a1:
	*(*int32)(unsafe.Add(a, uint32(F+12))) = int32(uint32(aa) >> 24)
	aE = 127
	*(*int32)(unsafe.Add(a, uint32(F))) = aa & aE
	aF = 8
	bK = 16
	*(*int32)(unsafe.Add(a, uint32(F+aF))) = int32(uint32(aa)>>(uint(bK)%32)) & aE
	bL = 4
	*(*int32)(unsafe.Add(a, uint32(F+bL))) = int32(uint32(aa)>>(uint(aF)%32)) & aE
	bM = F + bK
	bN = Z + bL
	if uint32(Z+aF) <= uint32(e) {
		F = bM
		Z = bN
		goto a0
	}
	goto a2
aZ:
	bO = int32(*(*int8)(unsafe.Add(a, uint32(G))))
	bP = bO & 255
	if bO < 0 {
		i = ab
		d = G
		v = bP
		goto aS
	}
	aG = ab
	bQ = G
	bR = bP
	goto aX
aT:
	if 239 < uint32(v) {
		goto a3
	}
	bT = e - d
	if 2 < bT {
		goto a4
	}
	aj = 2
	if bT != aj {
		goto q
	}
	bU = int32(*(*int8)(unsafe.Add(a, uint32(d+1))))
	if -65 < bU {
		q = i
		r = d
		j = aj
		goto c
	}
	if 4294967199 < uint32(bU) {
		goto a5
	}
	if v != 224 {
		goto q
	}
	q = i
	r = d
	j = aj
	goto c
aU:
	if !(2 <= e-d) {
		q = i
		r = d
		j = 0
		goto c
	}
	bS = int32(*(*int8)(unsafe.Add(a, uint32(d+1))))
	if !(bS <= -65) {
		q = i
		r = d
		j = 2
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = v<<6 + bS&255 + -12416
	ac = i + 4
	K = d + 2
	goto i
a3:
	if uint32(v) <= 244 {
		goto a6
	}
	q = i
	r = d
	j = 1
	goto c
a4:
	aH = 2
	ak = int32(*(*int8)(unsafe.Add(a, uint32(d+1))))
	if -65 < ak {
		q = i
		r = d
		j = aH
		goto c
	}
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(d+2))))
	if v != 224 {
		goto a7
	}
	if 4294967200 <= uint32(ak) {
		goto r
	}
	q = i
	r = d
	j = aH
	goto c
q:
	q = i
	r = d
	j = 0
	goto c
a5:
	if v == 237 {
		q = i
		r = d
		j = aj
		goto c
	}
	goto q
r:
	if base.I32_extend8_s(bV) < -64 {
		goto a8
	}
	q = i
	r = d
	j = 3
	goto c
a7:
	if v != 237 {
		goto r
	}
	if 4294967199 < uint32(ak) {
		q = i
		r = d
		j = aH
		goto c
	}
	goto r
a8:
	*(*int32)(unsafe.Add(a, uint32(i))) = v<<12 + ak&255<<6 + bV + -925824
	ac = i + 4
	K = d + 3
	goto i
a6:
	aI = e - d
	if 3 < aI {
		goto a9
	}
	bW = 0
	if aI < 2 {
		q = i
		r = d
		j = bW
		goto c
	}
	bX = int32(*(*int8)(unsafe.Add(a, uint32(d+1))))
	if bX <= -65 {
		goto ba
	}
	q = i
	r = d
	j = 2
	goto c
a9:
	aJ = 2
	al = int32(*(*int8)(unsafe.Add(a, uint32(d+1))))
	if -65 < al {
		q = i
		r = d
		j = aJ
		goto c
	}
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(d+3))))
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(d+2))))
	if v != 240 {
		goto bb
	}
	if 4294967184 <= uint32(al) {
		goto s
	}
	q = i
	r = d
	j = aJ
	goto c
ba:
	if 4294967183 < uint32(bX) {
		goto bc
	}
	if v == 240 {
		q = i
		r = d
		j = 2
		goto c
	}
bd:
	if aI != 3 {
		q = i
		r = d
		j = bW
		goto c
	}
	ce = int32(*(*int8)(unsafe.Add(a, uint32(d+2))))
	if ce < -64 {
		goto be
	}
	bY = 3
bf:
	q = i
	r = d
	j = bY
	goto c
bc:
	if v != 244 {
		goto bd
	}
	q = i
	r = d
	j = 2
	goto c
be:
	bY = 0
	goto bf
s:
	if base.I32_extend8_s(b0) <= -65 {
		goto bg
	}
	q = i
	r = d
	j = 3
	goto c
bb:
	if v != 244 {
		goto s
	}
	if 4294967183 < uint32(al) {
		q = i
		r = d
		j = aJ
		goto c
	}
	goto s
bg:
	if !(base.I32_extend8_s(bZ) <= -65) {
		q = i
		r = d
		j = 4
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = v<<18 + al&255<<12 + b0<<6 + bZ + -63447168
	b1 = 4
	ac = i + b1
	K = d + b1
	goto i
ak:
	b2 = 16912504
	goto al
am:
	b3 = b2
	goto an
}
func Fn3562(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aK, b, aL, t, P, aM, aN, aO, aP, aQ, u, aR, n, Q, aS, aT int32
	var o, A, aU, aV, R, aW, aX, S, aY, aZ, T, a0, v, w, a1, a2 int32
	var U, i, V, W, X, Y, Z, B, aa, a3, ab, a4, e, ac, C, D int32
	var a5, p, ad, E, q, F, c, a6, ae, af, ag, ah, ai, a7, aj, ak int32
	var G, al, am, an, f, H, I, a8, a9, r, ao, J, s, K, d, ba int32
	var ap, aq, ar, as, at, bb, au, av, L, aw, ax, ay, g, az, N, bc int32
	var bd, be, bf, O, bg, bh, j, aA, aB, k, aC, aD, h, x, aE, aF int32
	var y, aG, aH, z, aI, aJ, l int32
	_ = aQ
	aK = m.G0
	b = aK - 16
	m.G0 = b
	if l1 == 0 {
		goto l
	}
	aL = m.G0
	t = aL - 16
	m.G0 = t
	P = 1
	if l1 == 0 {
		u = P
		goto e
	}
	aM = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if aM == 20216096 {
		goto s
	}
	Fn4147(m, 16961155, 2967)
	a = m.M
	u = 0
e:
	m.G0 = t + 16
	if u != 0 {
		goto l
	}
	l = 0
c:
	m.G0 = b + 16
	return l
l:
	aR = 0
	n = *(*int32)(unsafe.Add(a, _consts[7]))
	Q = n + 41388
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(n)+uint32(_consts[66]))))
	if aS == 4 {
		goto t
	}
	aT = Fn4604(m, Q, 1588, Q)
	a = m.M
	if aT < 0 {
		l = aR
		goto c
	}
t:
	o = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o
	A = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	aU = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[67])))
	aV = Fn2158(m, A, aU, b+12)
	a = m.M
	if aV < o {
		h = o
		goto d
	}
	R = 0
	aW = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[68])))
	aX = Fn2158(m, A, aW, b+8)
	a = m.M
	if aX < R {
		h = R
		goto d
	}
	S = 0
	aY = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[69])))
	aZ = Fn2158(m, l0, aY, b+4)
	a = m.M
	if aZ < S {
		h = S
		goto d
	}
	T = 20309452
	a0 = 0
	v = *(*int32)(unsafe.Add(a, _consts[7]))
	w = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[70])))
	if w == a0 {
		goto u
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[70]))) = a1
	a2 = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[71])))
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[71]))) = a2 + -1
	Fn2197(m, w)
	a = m.M
	i = w
v:
	V = 0
	W = *(*int32)(unsafe.Add(a, _consts[7]))
	X = *(*int32)(unsafe.Add(a, uint32(W+3836)))
	Y = X + 4
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	B = i + -8
	*(*int32)(unsafe.Add(a, uint32(Z))) = B
	aa = i + -4
	a3 = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = Z | a3&3
	*(*int32)(unsafe.Add(a, uint32(i+28))) = V
	*(*int32)(unsafe.Add(a, uint32(i+24))) = 20193444
	*(*int64)(unsafe.Add(a, uint32(i+16))) = 0
	*(*int32)(unsafe.Add(a, uint32(i+8))) = V
	ab = W + 3824
	a4 = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = a4 + 1
	*(*int32)(unsafe.Add(a, uint32(B))) = X
	*(*int32)(unsafe.Add(a, uint32(Y))) = B
	e = i
w:
	if e != 0 {
		goto x
	}
	k = 0
f:
	aC = *(*int32)(unsafe.Add(a, _consts[72]))
	if 1073741823 < aC {
		h = k
		goto d
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, _consts[72])) = aD
	if aD != 0 {
		h = k
		goto d
	}
	Fn2144(m, T)
	a = m.M
	h = k
d:
	x = *(*int32)(unsafe.Add(a, uint32(b)+4))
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
	Fn2144(m, x)
	a = m.M
g:
	y = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if y == 0 {
		goto h
	}
	aG = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aG {
		goto h
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aH
	if aH != 0 {
		goto h
	}
	Fn2144(m, y)
	a = m.M
h:
	z = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if z == 0 {
		l = h
		goto c
	}
	aI = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aI {
		l = h
		goto c
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aJ
	if aJ != 0 {
		l = h
		goto c
	}
	Fn2144(m, z)
	a = m.M
	l = h
	goto c
s:
	aN = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if aN == 0 {
		u = P
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = 16966711
	aO = 0
	aP = *(*int32)(unsafe.Add(a, _consts[12]))
	aQ = Fn4103(m, aP, 16806393, t)
	a = m.M
	u = aO
	goto e
x:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if ac == 0 {
		goto y
	}
	C = 0
	D = *(*int32)(unsafe.Add(a, uint32(b)+12))
	a5 = m.G0
	p = a5 - 16
	m.G0 = p
	if D == C {
		f = C
		goto a
	}
	ad = -1
	E = Fn565(m, D)
	a = m.M
	if E == ad {
		f = ad
		goto a
	}
	if E < 1 {
		f = 0
		goto a
	}
	q = -1
	F = 0
z:
	c = Fn506(m, D, F)
	a = m.M
	if c == 0 {
		f = q
		goto a
	}
	a6 = Fn1799(m, ac, c, p+12)
	a = m.M
	if -1 < a6 {
		goto A
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ae {
		f = q
		goto a
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = af
	if af != 0 {
		f = q
		goto a
	}
	Fn2144(m, c)
	a = m.M
	f = q
a:
	m.G0 = p + 16
	if f < 0 {
		j = C
		goto i
	}
	H = 0
	I = *(*int32)(unsafe.Add(a, uint32(b)+8))
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	a9 = m.G0
	r = a9 - 16
	m.G0 = r
	if I == H {
		g = H
		goto b
	}
	ao = -1
	J = Fn565(m, I)
	a = m.M
	if J == ao {
		g = ao
		goto b
	}
	if J < 1 {
		g = 0
		goto b
	}
	s = -1
	K = 0
B:
	d = Fn506(m, I, K)
	a = m.M
	if d == 0 {
		g = s
		goto b
	}
	ba = Fn1799(m, a8, d, r+12)
	a = m.M
	if -1 < ba {
		goto C
	}
	ap = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ap {
		g = s
		goto b
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aq
	if aq != 0 {
		g = s
		goto b
	}
	Fn2144(m, d)
	a = m.M
	g = s
b:
	m.G0 = r + 16
	if g < 0 {
		j = H
		goto i
	}
y:
	if l2 == 0 {
		goto D
	}
	az = 0
	if e == az {
		goto m
	}
	N = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if l2 == 0 {
		goto E
	}
	bc = *(*int32)(unsafe.Add(a, uint32(N+84)))
	if bc&536870912 != 0 {
		goto F
	}
E:
	if N == 20193232 {
		goto G
	}
	bd = Fn2627(m, N, 20193232)
	a = m.M
	if bd == 0 {
		goto m
	}
G:
	be = *(*int32)(unsafe.Add(a, _consts[12]))
	Fn4116(m, be, 16792923)
	a = m.M
	O = -1
n:
	if O < 0 {
		j = az
		goto i
	}
D:
	bg = *(*int32)(unsafe.Add(a, _consts[0]))
	bh = Fn860(m, bg, A, T, e)
	a = m.M
	j = bh
i:
	aA = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aA {
		k = j
		goto f
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aB
	if aB != 0 {
		k = j
		goto f
	}
	Fn2144(m, e)
	a = m.M
	k = j
	goto f
u:
	U = Fn4220(m, 20190240)
	a = m.M
	if U != 0 {
		i = U
		goto v
	}
	Fn1777(m, 20193444)
	a = m.M
	e = 0
	goto w
H:
	f = 0
	goto a
A:
	ag = *(*int32)(unsafe.Add(a, uint32(p)+12))
	if ag != 0 {
		goto I
	}
	ah = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ah {
		goto j
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ai
	if ai != 0 {
		goto j
	}
	Fn2144(m, c)
	a = m.M
j:
	an = F + 1
	if E != an {
		F = an
		goto z
	}
	goto H
I:
	a7 = Fn1807(m, e, c, ag)
	a = m.M
	aj = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aj {
		goto o
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ak
	if ak != 0 {
		goto o
	}
	Fn2144(m, c)
	a = m.M
o:
	G = *(*int32)(unsafe.Add(a, uint32(p)+12))
	al = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < al {
		goto p
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = am
	if am != 0 {
		goto p
	}
	Fn2144(m, G)
	a = m.M
p:
	if a7 <= -1 {
		f = q
		goto a
	}
	goto j
J:
	g = 0
	goto b
C:
	ar = *(*int32)(unsafe.Add(a, uint32(r)+12))
	if ar != 0 {
		goto K
	}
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
	ay = K + 1
	if J != ay {
		K = ay
		goto B
	}
	goto J
K:
	bb = Fn1807(m, e, d, ar)
	a = m.M
	au = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < au {
		goto q
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = av
	if av != 0 {
		goto q
	}
	Fn2144(m, d)
	a = m.M
q:
	L = *(*int32)(unsafe.Add(a, uint32(r)+12))
	aw = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < aw {
		goto r
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = ax
	if ax != 0 {
		goto r
	}
	Fn2144(m, L)
	a = m.M
r:
	if bb <= -1 {
		g = s
		goto b
	}
	goto k
F:
	bf = Fn1825(m, e, l2, 1, 0)
	a = m.M
	O = bf
	goto n
m:
	Fn4147(m, 16960634, 4369)
	a = m.M
	O = -1
	goto n
}
func Fn3737(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var d, D, E, F, G, o, H, I, J, K, e, p, L, N, f, q int32
	var r, s, O, P, t, Q, R, g, S, au, h, i, u, b, j, T int32
	var U, V, W, v, X, Y, w, k, Z, aa, x, ab, ac, ad, ae, af int32
	var ag, c, ah, ai, aj, ak, y, al, am, an, z, ao, ap, A, aq, ar int32
	var as, B, C, l, av, at, n int32
	_ = au
	d = l0 + 16
	D = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	E = d + D
	if D < 41 {
		u = d
		b = E
		goto b
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	G = F & 63
	if F&64 == 0 {
		K = G
		goto d
	}
	o = l0 + 17
	H = G
e:
	I = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	J = H<<6 | I&63
	if I&64 != 0 {
		o = o + 1
		H = J
		goto e
	}
	K = J
d:
	if K <= l1 {
		goto f
	}
	return 0
b:
	if uint32(u) < uint32(b) {
		goto g
	}
	return 0
f:
	e = d
	p = E
h:
	L = 1
	N = e + (p-e)>>(uint(L)%32)
	f = N
	q = N + L
i:
	r = -1
	s = int32(*(*int8)(unsafe.Add(a, uint32(f))))
	if r < s {
		f = f + r
		q = q + r
		goto i
	}
	O = s & 63
	if s&64 == 0 {
		g = O
		goto j
	}
	P = O
	t = q
k:
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	R = P<<6 | Q&63
	if Q&64 != 0 {
		P = R
		t = t + 1
		goto k
	}
	g = R
j:
	S = f + 0
	au = base.B2i32(l1 < g)
	if l1 < g {
		goto l
	}
	h = p
m:
	if l1 < g {
		goto n
	}
	i = S
o:
	if 40 < h-i {
		e = i
		p = h
		goto h
	}
	u = i
	b = h
	goto b
l:
	h = S
	goto m
n:
	i = e
	goto o
g:
	j = u
p:
	T = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	U = T & 63
	if T&64 == 0 {
		w = U
		k = j
		goto q
	}
	V = U
	W = j
r:
	v = W + 1
	X = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	Y = V<<6 | X&63
	if X&64 != 0 {
		V = Y
		W = v
		goto r
	}
	w = Y
	k = v
q:
	if l1 < w {
		goto a
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(k+1))))
	aa = Z & 63
	if Z&64 == 0 {
		af = k
		ag = aa
		goto s
	}
	x = k
	ab = aa
t:
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(x+2))))
	ad = ab<<6 | ac&63
	ae = x + 1
	if ac&64 != 0 {
		x = ae
		ab = ad
		goto t
	}
	af = ae
	ag = ad
s:
	c = af + 2
	if ag+w <= l1 {
		goto u
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	ai = ah & 63
	if ah&64 == 0 {
		an = ai
		z = c
		goto v
	}
	aj = ai
	ak = c
w:
	y = ak + 1
	al = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	am = aj<<6 | al&63
	if al&64 != 0 {
		aj = am
		ak = y
		goto w
	}
	an = am
	z = y
v:
	*(*int32)(unsafe.Add(a, uint32(l3))) = an
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(z+1))))
	ap = ao & 63
	if ao&64 == 0 {
		B = ap
		goto x
	}
	A = z + 2
	aq = ap
y:
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	as = aq<<6 | ar&63
	if ar&64 != 0 {
		A = A + 1
		aq = as
		goto y
	}
	B = as
x:
	C = 1
	*(*int32)(unsafe.Add(a, uint32(l2))) = B >> (uint(C) % 32)
	*(*int32)(unsafe.Add(a, uint32(l4))) = B & C
	return C
z:
	return 0
a:
	goto z
u:
	if uint32(b) <= uint32(c) {
		n = c
		goto c
	}
	l = c
A:
	av = int32(*(*int8)(unsafe.Add(a, uint32(l))))
	if av < 0 {
		n = l
		goto c
	}
	at = l + 1
	if at != b {
		l = at
		goto A
	}
	n = b
c:
	if uint32(n) < uint32(b) {
		j = n
		goto p
	}
	goto a
	goto a
}
func Fn3782(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var az, f, j, aA, I, o, p, J, K, L, q, N, aB, O, r, s int32
	var t, u, aC, e, v, aD, aE, aF, P, Q, g, aG, R, S, aH, T int32
	var aI, U, V, aJ, W, X, Y, aK, i, Z, aa, ab, k, l, w, ac int32
	var ad, ae, aL, af, aM, aN, n, ag, ah, aO, ai, x, h, aP, aj, ak int32
	var b, aQ, aR, aS, y, aT, aU, aV, al, am, aW, z, aX, A, an, B int32
	var C, ao, ap, aq, D, ar, aY, as, E, F, aZ, at, G, au, av, a0 int32
	var a1, a2, a3, d, H, aw, ax, ay, a4, a5, a6, a7, c int32
	_, _, _ = aJ, a1, a5
	az = m.G0
	f = az - 16
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 0
	j = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if j == 20193232 {
		goto i
	}
	aA = *(*int32)(unsafe.Add(a, uint32(j+84)))
	if aA&536870912 != 0 {
		goto i
	}
	I = 20193232
	o = *(*int32)(unsafe.Add(a, uint32(j+172)))
	if o != 0 {
		goto s
	}
	p = j
t:
	if p != I {
		goto u
	}
	s = 1
j:
	if s == 0 {
		goto v
	}
i:
	t = 20277264
	u = f + 12
	aC = m.G0
	e = aC - 16
	m.G0 = e
	v = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if v == 20193232 {
		goto b
	}
	aD = *(*int32)(unsafe.Add(a, uint32(v+84)))
	if aD&536870912 != 0 {
		goto b
	}
	aE = Fn2627(m, v, 20193232)
	a = m.M
	if aE != 0 {
		goto b
	}
	Fn4147(m, 16960634, 2568)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u))) = 0
	w = -1
k:
	m.G0 = e + 16
	if 0 <= w {
		goto l
	}
m:
	ah = *(*int32)(unsafe.Add(a, uint32(l0+88)))
	if ah == 0 {
		goto w
	}
	aO = *(*int32)(unsafe.Add(a, uint32(ah+4)))
	if aO != 0 {
		c = -1
		goto a
	}
w:
	ai = -1
	x = 0
	h = Fn3052(m, 16835801)
	a = m.M
	if h != 0 {
		goto x
	}
	b = 0
y:
	if b == 0 {
		c = ai
		goto a
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(aQ+87))))
	if aR&32 == 0 {
		goto z
	}
	aS = 20277264
	y = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(y+87))))
	if aT&32 != 0 {
		goto A
	}
	if y == 20193232 {
		goto B
	}
	aU = Fn2627(m, y, 20193232)
	a = m.M
	if aU == 0 {
		goto C
	}
B:
	aV = *(*int32)(unsafe.Add(a, _consts[12]))
	Fn4116(m, aV, 16792923)
	a = m.M
	z = -1
n:
	if z < 0 {
		goto c
	}
	d = b
o:
	if l2 == 0 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = d
	c = 0
a:
	m.G0 = f + 16
	return c
l:
	ag = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if ag != 0 {
		d = ag
		goto o
	}
	goto m
v:
	ac = 20277264
	ad = f + 12
	ae = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if ae == 20190240 {
		goto E
	}
	if ae != 20193232 {
		goto F
	}
E:
	aL = Fn1799(m, l1, ac, ad)
	a = m.M
	n = aL
d:
	if n <= -1 {
		goto m
	}
	goto l
e:
	s = r
	goto j
s:
	K = 0
	L = *(*int32)(unsafe.Add(a, uint32(o+8)))
	if L < 1 {
		r = K
		goto e
	}
	q = o + 16
	N = L
G:
	aB = *(*int32)(unsafe.Add(a, uint32(q)))
	if aB == I {
		goto H
	}
	O = N + -1
	if O == 0 {
		r = K
		goto e
	}
	q = q + 4
	N = O
	goto G
I:
	r = 0
	goto e
u:
	J = *(*int32)(unsafe.Add(a, uint32(p+128)))
	if J != 0 {
		p = J
		goto t
	}
	goto I
H:
	s = 1
	goto j
b:
	aF = *(*int32)(unsafe.Add(a, _consts[73]))
	if aF != 20225472 {
		goto J
	}
	P = *(*int32)(unsafe.Add(a, _consts[74]))
	if P != -1 {
		Y = P
		goto p
	}
J:
	Q = Fn2165(m, t)
	a = m.M
	if Q != -1 {
		Y = Q
		goto p
	}
	g = Fn4125(m)
	a = m.M
	aG = *(*int32)(unsafe.Add(a, uint32(g+4)))
	R = *(*int32)(unsafe.Add(a, _consts[12]))
	if aG == R {
		goto K
	}
	Fn4105(m, g)
	a = m.M
f:
	*(*int32)(unsafe.Add(a, uint32(u))) = 0
	w = -1
	goto k
p:
	aK = Fn1781(m, l1, t, Y, e+12)
	a = m.M
	if aK != -3 {
		goto L
	}
	k = 0
	l = -1
g:
	*(*int32)(unsafe.Add(a, uint32(u))) = k
	w = l
	goto k
K:
	S = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if S != 20193232 {
		goto M
	}
	U = 17036955
	V = R
N:
	*(*int32)(unsafe.Add(a, uint32(e))) = t
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = g
	aJ = Fn4103(m, V, U, e)
	a = m.M
	W = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < W {
		goto f
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = X
	if X != 0 {
		goto f
	}
	Fn2144(m, g)
	a = m.M
	goto f
M:
	aH = Fn2627(m, S, 20193232)
	a = m.M
	if aH != 0 {
		goto O
	}
	T = 17036996
P:
	aI = *(*int32)(unsafe.Add(a, _consts[12]))
	U = T
	V = aI
	goto N
O:
	T = 17036955
	goto P
L:
	i = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if i == 0 {
		Z = 0
		k = Z
		l = Z
		goto g
	}
	aa = 1
	ab = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ab {
		k = i
		l = aa
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = ab + 1
	k = i
	l = aa
	goto g
F:
	af = Fn504(m, l1, ac)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ad))) = af
	if af != 0 {
		n = 1
		goto d
	}
	aM = *(*int32)(unsafe.Add(a, _consts[25]))
	aN = Fn4122(m, aM)
	a = m.M
	if aN == 0 {
		n = -1
		goto d
	}
	Fn4127(m)
	a = m.M
	n = 0
	goto d
x:
	aP = Fn4398(m, h, x, h, x, x)
	a = m.M
	aj = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aj {
		goto q
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ak
	if ak != 0 {
		goto q
	}
	Fn2144(m, h)
	a = m.M
q:
	b = aP
	goto y
c:
	at = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < at {
		c = ai
		goto a
	}
	G = -1
	au = at + G
	*(*int32)(unsafe.Add(a, uint32(b))) = au
	if au != 0 {
		c = G
		goto a
	}
	av = *(*int32)(unsafe.Add(a, _consts[75]))
	if av == 0 {
		goto Q
	}
	a0 = *(*int32)(unsafe.Add(a, _consts[76]))
	a1 = m.T0[av].(func(*base.Module, int32, int32, int32) int32)(m, b, 1, a0)
	a = m.M
Q:
	a2 = *(*int32)(unsafe.Add(a, uint32(b+4)))
	a3 = *(*int32)(unsafe.Add(a, uint32(a2+24)))
	m.T0[a3].(func(*base.Module, int32))(m, b)
	a = m.M
	c = G
	goto a
z:
	aX = Fn510(m, l1, 20277264, b)
	a = m.M
	if -1 < aX {
		d = b
		goto o
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if A == 20193232 {
		goto R
	}
	an = 20193232
	B = *(*int32)(unsafe.Add(a, uint32(A+172)))
	if B != 0 {
		goto S
	}
	C = A
T:
	if C != an {
		goto U
	}
	F = 1
r:
	if F == 0 {
		goto c
	}
R:
	aZ = *(*int32)(unsafe.Add(a, _consts[12]))
	Fn4116(m, aZ, 16837506)
	a = m.M
	goto c
A:
	al = *(*int32)(unsafe.Add(a, _consts[77]))
	if 1073741823 < al {
		goto V
	}
	*(*int32)(unsafe.Add(a, _consts[77])) = al + 1
V:
	am = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < am {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = am + 1
W:
	aW = Fn1792(m, l1, aS, b)
	a = m.M
	z = aW
	goto n
C:
	Fn4147(m, 16960634, 2799)
	a = m.M
	z = -1
	goto n
h:
	F = E
	goto r
S:
	ap = 0
	aq = *(*int32)(unsafe.Add(a, uint32(B+8)))
	if aq < 1 {
		E = ap
		goto h
	}
	D = B + 16
	ar = aq
X:
	aY = *(*int32)(unsafe.Add(a, uint32(D)))
	if aY == an {
		goto Y
	}
	as = ar + -1
	if as == 0 {
		E = ap
		goto h
	}
	D = D + 4
	ar = as
	goto X
Z:
	E = 0
	goto h
U:
	ao = *(*int32)(unsafe.Add(a, uint32(C+128)))
	if ao != 0 {
		C = ao
		goto T
	}
	goto Z
Y:
	F = 1
	goto r
D:
	H = 0
	aw = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aw {
		c = H
		goto a
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ax
	if ax != 0 {
		c = H
		goto a
	}
	ay = *(*int32)(unsafe.Add(a, _consts[75]))
	if ay == 0 {
		goto aa
	}
	a4 = *(*int32)(unsafe.Add(a, _consts[76]))
	a5 = m.T0[ay].(func(*base.Module, int32, int32, int32) int32)(m, d, 1, a4)
	a = m.M
aa:
	a6 = *(*int32)(unsafe.Add(a, uint32(d+4)))
	a7 = *(*int32)(unsafe.Add(a, uint32(a6+24)))
	m.T0[a7].(func(*base.Module, int32))(m, d)
	a = m.M
	c = H
	goto a
}
func Fn4018(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var Q, g, x, y, R, z, A, S, d, T, q, r, B, U, s, C int32
	var D, b, h, t, l, E, V, W, i, u, F, G, v, H, X, I int32
	var J, n, w, o, K, L, e, Y, c, p, Z, N, O, j, f, aa int32
	var P, k int32
	_, _, _ = U, Z, aa
	Q = m.G0
	g = Q - 16
	m.G0 = g
	x = -1
	y = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	R = *(*int32)(unsafe.Add(a, uint32(y+3720)))
	z = R + 952
	if z == 0 {
		k = x
		goto a
	}
	A = y + 5524
	if A == 0 {
		k = x
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = A
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = z
	S = *(*int32)(unsafe.Add(a, uint32(l1+84)))
	d = *(*int32)(unsafe.Add(a, uint32(g+8+int32(uint32(S)>>7)&4)))
	T = *(*int32)(unsafe.Add(a, uint32(d)))
	if T == 0 {
		goto h
	}
	q = d + 8
	r = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if r != 0 {
		goto i
	}
	B = 1
j:
	*(*uint8)(unsafe.Add(a, uint32(q))) = uint8(B)
	if r != 0 {
		U = Fn4595(m, q, -1, 1)
		a = m.M
	}
h:
	s = 0
	C = d + 12
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	if D == s {
		e = s
		goto b
	}
	b = D
k:
	h = *(*int32)(unsafe.Add(a, uint32(b+12)))
	if h == 0 {
		goto d
	}
	t = *(*int32)(unsafe.Add(a, uint32(h+8)))
	if t == 20198636 {
		goto e
	}
	l = *(*int32)(unsafe.Add(a, uint32(t)))
	if l < 1 {
		goto e
	}
	if 1073741824 <= uint32(l) {
		goto d
	}
	if l == 1073741823 {
		goto l
	}
	E = l
m:
	*(*int32)(unsafe.Add(a, uint32(t))) = E
d:
	V = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if V == l1 {
		goto n
	}
	W = *(*int32)(unsafe.Add(a, uint32(b+4)))
	v = W
o:
	if v != 0 {
		b = v
		goto k
	}
	e = s
b:
	Y = *(*int32)(unsafe.Add(a, uint32(d)))
	if Y == 0 {
		k = e
		goto a
	}
	c = d + 8
	p = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	Z = base.B2i32(p == 1)
	if p == 1 {
		goto p
	}
	N = p
q:
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(N)
	if p == 1 {
		k = e
		goto a
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if O&1 == 0 {
		goto f
	}
	j = O
r:
	if j&2 == 0 {
		goto s
	}
	Fn4674(m, c, 1904, c)
	a = m.M
t:
	k = e
a:
	m.G0 = g + 16
	return k
i:
	B = r
	goto j
n:
	H = b + 16
	X = *(*int32)(unsafe.Add(a, uint32(H)))
	I = X + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = I
	J = 1
	if I != 0 {
		e = J
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(b+4)))
	w = *(*int32)(unsafe.Add(a, uint32(b)))
	if w == 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(w+4))) = n
v:
	if n == 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = w
w:
	o = *(*int32)(unsafe.Add(a, uint32(b+12)))
	if o == 0 {
		goto c
	}
	K = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < K {
		goto c
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = L
	if L != 0 {
		goto c
	}
	Fn2144(m, o)
	a = m.M
c:
	Fn2361(m, b)
	a = m.M
	e = J
	goto b
e:
	i = *(*int32)(unsafe.Add(a, uint32(b+4)))
	u = *(*int32)(unsafe.Add(a, uint32(b)))
	if u == 0 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(u+4))) = i
y:
	if i == 0 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = u
z:
	F = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < F {
		goto g
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = G
	if G != 0 {
		goto g
	}
	Fn2144(m, h)
	a = m.M
g:
	Fn2361(m, b)
	a = m.M
	v = i
	goto o
l:
	E = 1073741824
	goto m
x:
	*(*int32)(unsafe.Add(a, uint32(C))) = i
	goto y
u:
	*(*int32)(unsafe.Add(a, uint32(d+12))) = n
	goto v
p:
	N = 0
	goto q
f:
	Fn4734(m, 16895877, 16953874)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
A:
	goto f
s:
	f = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	aa = base.B2i32(f == j&255)
	if f == j&255 {
		goto B
	}
	P = f
C:
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(P)
	if f == j&255 {
		goto t
	}
	if f&1 != 0 {
		j = f
		goto r
	}
	goto A
B:
	P = 0
	goto C
}
func Fn4085(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var f, o, b, ab, ac, u, v, ad, w, k, x, d, ae, af, i, y int32
	var z, ag, c, ah, l, ai, aj, ak, al, am, A, an, B, ao, ap, C int32
	var aq, ar, g, as, e, at, au, D, E, av, F, G, aw, h, n, p int32
	var H, I, J, q, j, K, L, N, O, ax, ay, az, P, aA, r, s int32
	var Q, R, S, aB, T, aC, U, t, V, aD, W, aE, aF int32
	var X, Y, aG, Z, aa int64
	_, _, _, _, _, _ = ac, af, am, aq, ax, aF
	f = m.G0
	o = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if o < 0 {
		W = -1
		goto c
	}
	b = Fn2358(m, 8)
	a = m.M
	if b != 0 {
		goto g
	}
	ab = *(*int32)(unsafe.Add(a, _consts[0]))
	ac = Fn1132(m, ab)
	a = m.M
	m.G0 = f
	return -1
h:
	aE = *(*int32)(unsafe.Add(a, _consts[0]))
	aF = Fn1132(m, aE)
	a = m.M
	Fn2361(m, b)
	a = m.M
	m.G0 = f
	return -1
c:
	m.G0 = f
	return W
g:
	*(*int32)(unsafe.Add(a, uint32(b))) = o
	u = 4
	v = Fn2363(m, o, u)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b+u))) = v
	if v == 0 {
		goto h
	}
	ad = *(*int32)(unsafe.Add(a, uint32(b)))
	if ad < 1 {
		goto d
	}
	w = 0
	k = w
	x = w
i:
	d = Fn2359(m, 1, 24)
	a = m.M
	if d != 0 {
		goto j
	}
	ae = *(*int32)(unsafe.Add(a, _consts[0]))
	af = Fn1132(m, ae)
	a = m.M
k:
	p = b + 4
	H = *(*int32)(unsafe.Add(a, uint32(p)))
	I = *(*int32)(unsafe.Add(a, uint32(b)))
	if I < 1 {
		R = H
		goto l
	}
	J = 0
	q = H
	j = J
	K = I
	L = J
m:
	N = *(*int32)(unsafe.Add(a, uint32(q+j)))
	if N == 0 {
		r = q
		s = K
		goto n
	}
	O = 0
	ax = Fn4035(m, N, O)
	a = m.M
	ay = *(*int32)(unsafe.Add(a, uint32(p)))
	az = *(*int32)(unsafe.Add(a, uint32(ay+j)))
	Fn2361(m, az)
	a = m.M
	P = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(P+j))) = O
	aA = *(*int32)(unsafe.Add(a, uint32(b)))
	r = P
	s = aA
n:
	Q = L + 1
	if Q < s {
		q = r
		j = j + 4
		K = s
		L = Q
		goto m
	}
	R = r
l:
	Fn2365(m, R)
	a = m.M
	Fn2361(m, b)
	a = m.M
	m.G0 = f
	return -1
d:
	U = 8
	t = *(*int32)(unsafe.Add(a, uint32(l0+U)))
	X = 0
	*(*int64)(unsafe.Add(a, uint32(l3))) = X
	Y = -1
	*(*int64)(unsafe.Add(a, uint32(l3+U))) = Y
	*(*int64)(unsafe.Add(a, uint32(l3)+16)) = X
	*(*int32)(unsafe.Add(a, uint32(l3))) = b
	V = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < V {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = V + 1
o:
	*(*int32)(unsafe.Add(a, uint32(l3+4))) = l1
	if t == 0 {
		aa = Y
		goto p
	}
	if t != 0 {
		goto q
	}
	aD = *(*int32)(unsafe.Add(a, _consts[9]))
	Fn4116(m, aD, 16954805)
	a = m.M
	Z = -1
r:
	aa = Z
p:
	*(*int32)(unsafe.Add(a, uint32(l3+20))) = 1774
	*(*int32)(unsafe.Add(a, uint32(l3+16))) = 1775
	*(*int64)(unsafe.Add(a, uint32(l3+8))) = aa
	W = 0
	goto c
s:
	S = 4
	aB = *(*int32)(unsafe.Add(a, uint32(b+S)))
	*(*int32)(unsafe.Add(a, uint32(aB+k))) = d
	T = x + 1
	aC = *(*int32)(unsafe.Add(a, uint32(b)))
	if T < aC {
		k = k + S
		x = T
		goto i
	}
	goto d
j:
	i = *(*int32)(unsafe.Add(a, uint32(l1+16+k)))
	y = *(*int32)(unsafe.Add(a, uint32(l0+788)))
	if uint32(y) <= uint32(f) {
		goto e
	}
	if uint32(f) < uint32(y+-16384) {
		goto e
	}
	z = 16924546
	ag = m.G0
	c = ag - 112
	m.G0 = c
	ah = *(*int32)(unsafe.Add(a, uint32(l0+792)))
	if uint32(c) < uint32(ah) {
		goto t
	}
	l = l0 + 44
	ai = *(*int32)(unsafe.Add(a, uint32(l)))
	if ai != 0 {
		B = 0
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = 1
	aj = *(*int32)(unsafe.Add(a, uint32(l0+784)))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = z
	ak = base.I32_div_s(aj-c, int32(1024))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = ak
	al = *(*int32)(unsafe.Add(a, _consts[6]))
	am = Fn4108(m, l0, al, 16857192, c+16)
	a = m.M
	A = -1
	an = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = an + A
	B = A
u:
	m.G0 = c + 112
	if B != 0 {
		goto v
	}
e:
	switch l2 {
	case 0:
		goto w
	case 1:
		goto x
	default:
	}
	aw = *(*int32)(unsafe.Add(a, _consts[64]))
	Fn4115(m, l0, aw, 16878099)
	a = m.M
y:
	h = -1
a:
	n = h
b:
	if -1 < n {
		goto s
	}
v:
	Fn2361(m, d)
	a = m.M
	goto k
t:
	ao = *(*int32)(unsafe.Add(a, uint32(l0+784)))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = z
	ap = base.I32_div_s(ao-c, int32(1024))
	*(*int32)(unsafe.Add(a, uint32(c))) = ap
	C = c + 32
	aq = Fn12657(m, C, 80, 16857148, c)
	a = m.M
	Fn4734(m, 16893317, C)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
x:
	g = 0
	as = Fn4034(m, l0, i, 1, d)
	a = m.M
	if as == g {
		h = g
		goto a
	}
	e = Fn4110(m, l0)
	a = m.M
	at = *(*int32)(unsafe.Add(a, uint32(i+4)))
	if at != 20184656 {
		goto f
	}
	au = Fn4027(m, l0, i, d)
	a = m.M
	if au != 0 {
		goto z
	}
	D = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < D {
		h = g
		goto a
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = E
	if E != 0 {
		h = g
		goto a
	}
	Fn2144(m, e)
	a = m.M
	n = 0
	goto b
w:
	ar = Fn4034(m, l0, i, 0, d)
	a = m.M
	n = ar
	goto b
f:
	av = Fn4037(m, l0, i, d)
	a = m.M
	if av != 0 {
		goto A
	}
	F = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < F {
		h = g
		goto a
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = G
	if G != 0 {
		h = g
		goto a
	}
	Fn2144(m, e)
	a = m.M
	n = 0
	goto b
z:
	Fn4109(m, l0)
	a = m.M
	goto f
A:
	Fn4100(m, l0, e)
	a = m.M
	goto y
q:
	aG = *(*int64)(unsafe.Add(a, uint32(t+3648)))
	Z = aG
	goto r
}
func Fn4295(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var aL, b, L, aM, aN, N, O, aO, v, w, P, p, Q, q, n, x int32
	var f, R, y, r, z, aP, A, S, B, C, T, aQ, D, g, E, F int32
	var U, V, W, aR, X, Y, aS, Z, aa, ab, aT, G, ac, ad, s, H int32
	var c, aU, I, aV, e, t, ae, af, ag, ah, ai, aj, ak, al, am, an int32
	var ao, ap, aq, aW, u, ar, aX, as, at, aY, aZ, au, h, av, i, aw int32
	var j, ax, k, ay, J, az, aA, aB, aC, aD, aE, aF, aG, K, l, aH int32
	var aI, aJ, aK, o int32
	var d int64
	aL = m.G0
	b = aL - 80
	m.G0 = b
	if l0 != l1 {
		goto o
	}
	o = 1
b:
	m.G0 = b + 80
	return o
o:
	L = 16
	aM = *(*int32)(unsafe.Add(a, uint32(l0+L)))
	aN = *(*int32)(unsafe.Add(a, uint32(l1+L)))
	if aM != aN {
		o = 0
		goto b
	}
	N = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < N {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = N + 1
p:
	O = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < O {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = O + 1
q:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+69)) = d
	aO = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aO
	v = 1
r:
	w = b + 12
	P = b + 8
	p = b + 76
	Q = int32(*(*int8)(unsafe.Add(a, uint32(p))))
	if 0 <= Q {
		goto s
	}
	H = 1
f:
	if H != 0 {
		l = v
		goto e
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aU = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	if aU != 0 {
		goto t
	}
	i = 1
c:
	if i == 2 {
		goto u
	}
	switch i {
	default:
	case 1:
		l = 0
		goto e
	}
	l = -1
e:
	aH = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < aH {
		goto g
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = aI
	if aI != 0 {
		goto g
	}
	Fn2144(m, l0)
	a = m.M
g:
	aJ = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < aJ {
		o = l
		goto b
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = aK
	if aK != 0 {
		o = l
		goto b
	}
	Fn2144(m, l1)
	a = m.M
	o = l
	goto b
s:
	q = b + 44
	n = Q
v:
	x = n & 255 << 2
	f = *(*int32)(unsafe.Add(a, uint32(w+x)))
	R = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if R != 20235928 {
		goto w
	}
	y = q + x
	r = *(*int32)(unsafe.Add(a, uint32(y)))
	z = r + 1
	aP = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if aP <= z {
		goto d
	}
	A = f + 16
	S = *(*int32)(unsafe.Add(a, uint32(A+r<<2)))
	if S != 0 {
		goto x
	}
	B = n + 1
	*(*uint8)(unsafe.Add(a, uint32(p))) = uint8(B)
	C = 2
	*(*int32)(unsafe.Add(a, uint32(y))) = r + C
	T = base.I32_extend8_s(B) << (uint(C) % 32)
	*(*int32)(unsafe.Add(a, uint32(q+T))) = 0
	aQ = *(*int32)(unsafe.Add(a, uint32(A+z<<(uint(C)%32))))
	*(*int32)(unsafe.Add(a, uint32(w+T))) = aQ
	s = B
h:
	if 0 <= base.I32_extend8_s(s) {
		n = s
		goto v
	}
	H = 1
	goto f
d:
	ad = n + -1
	*(*uint8)(unsafe.Add(a, uint32(p))) = uint8(ad)
	s = ad
	goto h
y:
	*(*int32)(unsafe.Add(a, uint32(D))) = F
	G = n + 1
	*(*uint8)(unsafe.Add(a, uint32(p))) = uint8(G)
	ac = base.I32_extend8_s(G) << 2
	*(*int32)(unsafe.Add(a, uint32(q+ac))) = 0
	*(*int32)(unsafe.Add(a, uint32(w+ac))) = U
	s = G
	goto h
i:
	*(*int32)(unsafe.Add(a, uint32(ab))) = aa + 2
	aT = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(b+4))) = aT
	H = 0
	goto f
w:
	D = q + x
	g = *(*int32)(unsafe.Add(a, uint32(D)))
	if R != 20235716 {
		goto z
	}
	if 31 < g {
		goto d
	}
	E = f + g<<2 + 8
	F = g + 1
A:
	U = *(*int32)(unsafe.Add(a, uint32(E)))
	if U != 0 {
		goto y
	}
	V = F + 1
	if V == 33 {
		goto d
	}
	E = E + 4
	F = V
	goto A
x:
	*(*int32)(unsafe.Add(a, uint32(P))) = S
	Z = A + z<<2
	aa = r
	ab = y
	goto i
z:
	W = g + 1
	aR = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if aR <= W {
		goto d
	}
	X = f + 16
	Y = 2
	aS = *(*int32)(unsafe.Add(a, uint32(X+g<<(uint(Y)%32))))
	*(*int32)(unsafe.Add(a, uint32(P))) = aS
	Z = X + W<<(uint(Y)%32)
	aa = g
	ab = D
	goto i
u:
	aw = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aw {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aw + 1
B:
	j = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ax {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = ax + 1
C:
	k = *(*int32)(unsafe.Add(a, uint32(b)))
	ay = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ay {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = ay + 1
D:
	J = Fn2162(m, j, k, 2)
	a = m.M
	az = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < az {
		goto j
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aA
	if aA != 0 {
		goto j
	}
	Fn2144(m, c)
	a = m.M
j:
	aB = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aB {
		goto k
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aC
	if aC != 0 {
		goto k
	}
	Fn2144(m, j)
	a = m.M
k:
	aD = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aD {
		goto l
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aE
	if aE != 0 {
		goto l
	}
	Fn2144(m, k)
	a = m.M
l:
	if J != 0 {
		goto E
	}
	aF = 0
F:
	aG = -1
	if aG < J {
		goto G
	}
	K = aG
H:
	if 0 < J {
		v = K
		goto r
	}
	l = K
	goto e
t:
	I = Fn2165(m, c)
	a = m.M
	if I == -1 {
		i = 0
		goto c
	}
	aV = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	e = aV
	t = 0
I:
	ae = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if ae != 20235928 {
		goto J
	}
	af = 1
	ag = *(*int32)(unsafe.Add(a, uint32(e+12)))
	ah = af << (uint(int32(uint32(I)>>(uint(t)%32))) % 32)
	if ag&ah == 0 {
		h = af
		goto a
	}
	ai = e + base.I32_popcnt(ag&int32(int64(ah)+int64(int32(-1))))<<3
	aj = *(*int32)(unsafe.Add(a, uint32(ai+20)))
	ak = *(*int32)(unsafe.Add(a, uint32(ai+16)))
	if ak == 0 {
		av = aj
		goto m
	}
	al = 0
	am = Fn2162(m, c, ak, 2)
	a = m.M
	if am < al {
		h = al
		goto a
	}
	an = 1
	if am == an {
		au = aj
		goto n
	}
	h = an
a:
	i = h
	goto c
m:
	e = av
	t = t + 5
	goto I
n:
	*(*int32)(unsafe.Add(a, uint32(b))) = au
	h = 2
	goto a
J:
	if ae != 20235716 {
		goto K
	}
	ao = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(I)>>(uint(t)%32))&31<<2+8)))
	if ao != 0 {
		av = ao
		goto m
	}
	i = 1
	goto c
K:
	ap = 1
	aq = e + 8
	aW = *(*int32)(unsafe.Add(a, uint32(aq)))
	if aW < ap {
		h = ap
		goto a
	}
	u = e + 20
	ar = 0
L:
	aX = *(*int32)(unsafe.Add(a, uint32(u+-4)))
	as = Fn2162(m, c, aX, 2)
	a = m.M
	if 0 <= as {
		goto M
	}
	i = 0
	goto c
N:
	aZ = *(*int32)(unsafe.Add(a, uint32(u)))
	au = aZ
	goto n
M:
	if as == 1 {
		goto N
	}
	at = ar + 2
	aY = *(*int32)(unsafe.Add(a, uint32(aq)))
	if at < aY {
		u = u + 8
		ar = at
		goto L
	}
	h = 1
	goto a
E:
	aF = v
	goto F
G:
	K = aF
	goto H
}
func Fn4353(m *base.Module, l0 int32) int32 {
	a := m.M
	var N, O, g, h, P, d, Q, R, i, l, n, o, p, q, S, r int32
	var T, U, s, t, b, u, V, W, X, e, v, w, x, Y, y, Z int32
	var aa, z, A, f, B, C, D, E, ab, ac, j, F, G, H, ad, k int32
	var I, J, K, L, c int32
	_, _ = S, Y
	N = 0
	O = m.G0
	g = O - 16
	m.G0 = g
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	P = *(*int32)(unsafe.Add(a, uint32(h+8)))
	d = *(*int32)(unsafe.Add(a, uint32(P+3848)))
	if d != 0 {
		goto k
	}
	Q = 0
	R = *(*int32)(unsafe.Add(a, _consts[9]))
	i = Fn3052(m, 16844668)
	a = m.M
	if i == Q {
		goto c
	}
	Fn4107(m, h, R, i)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < l {
		goto c
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = n
	if n != 0 {
		goto c
	}
	Fn2144(m, i)
	a = m.M
c:
	c = N
a:
	m.G0 = g + 16
	return c
k:
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < o {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = o + 1
l:
	p = g + 8
	q = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if q == 20190240 {
		goto m
	}
	if q != 20193232 {
		goto n
	}
m:
	S = Fn1799(m, d, l0, p)
	a = m.M
d:
	s = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < s {
		goto g
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = t
	if t != 0 {
		goto g
	}
	Fn2144(m, d)
	a = m.M
g:
	b = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if b != 0 {
		goto o
	}
	c = b
	goto a
n:
	r = Fn504(m, d, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p))) = r
	if r != 0 {
		goto d
	}
	T = *(*int32)(unsafe.Add(a, _consts[25]))
	U = Fn4122(m, T)
	a = m.M
	if U == 0 {
		goto d
	}
	Fn4127(m)
	a = m.M
	goto d
o:
	if b == 20198636 {
		c = b
		goto a
	}
	u = h + 8
	V = *(*int32)(unsafe.Add(a, uint32(u)))
	W = Fn4354(m, V, b, l0)
	a = m.M
	if W < 0 {
		goto h
	}
	X = *(*int32)(unsafe.Add(a, uint32(u)))
	e = *(*int32)(unsafe.Add(a, uint32(X+3848)))
	if e == 0 {
		goto p
	}
	v = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < v {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = v + 1
q:
	w = g + 12
	x = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if x == 20190240 {
		goto r
	}
	if x != 20193232 {
		goto s
	}
r:
	Y = Fn1799(m, e, l0, w)
	a = m.M
e:
	z = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < z {
		goto i
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = A
	if A != 0 {
		goto i
	}
	Fn2144(m, e)
	a = m.M
i:
	f = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if f == b {
		goto t
	}
	if f == 0 {
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < B {
		goto b
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = C
	if C != 0 {
		goto b
	}
	Fn2144(m, f)
	a = m.M
b:
	H = *(*int32)(unsafe.Add(a, uint32(h+88)))
	if H == 0 {
		goto u
	}
	ad = *(*int32)(unsafe.Add(a, uint32(H+4)))
	if ad != 0 {
		goto h
	}
u:
	k = 0
	I = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < I {
		c = k
		goto a
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = J
	if J != 0 {
		c = k
		goto a
	}
	Fn2144(m, b)
	a = m.M
	c = k
	goto a
h:
	K = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < K {
		goto j
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = L
	if L != 0 {
		goto j
	}
	Fn2144(m, b)
	a = m.M
j:
	Fn4355(m, h)
	a = m.M
	c = 0
	goto a
p:
	ab = 0
	ac = *(*int32)(unsafe.Add(a, _consts[9]))
	j = Fn3052(m, 16844668)
	a = m.M
	if j == ab {
		goto f
	}
	Fn4107(m, h, ac, j)
	a = m.M
	F = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < F {
		goto f
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = G
	if G != 0 {
		goto f
	}
	Fn2144(m, j)
	a = m.M
f:
	goto b
s:
	y = Fn504(m, e, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w))) = y
	if y != 0 {
		goto e
	}
	Z = *(*int32)(unsafe.Add(a, _consts[25]))
	aa = Fn4122(m, Z)
	a = m.M
	if aa == 0 {
		goto e
	}
	Fn4127(m)
	a = m.M
	goto e
t:
	D = *(*int32)(unsafe.Add(a, uint32(f)))
	if !(D <= 1073741823) {
		c = b
		goto a
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = E
	if E != 0 {
		c = b
		goto a
	}
	Fn2144(m, f)
	a = m.M
	c = b
	goto a
}
func Fn4370(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ao, d, C, ap, aq, j, D, ar, as, at, E, b, au, q, av, aw int32
	var F, g, ax, ay, az, aA, r, G, aB, s, H, aC, t, aD, k, aE int32
	var I, J, K, h, f, aF, L, u, N, aG, O, P, Q, v, aH, w int32
	var aI, R, S, l, n, aJ, aK, T, e, U, V, W, X, x, Y, aL int32
	var Z, aM, y, c, aN, aa, aO, aP, ab, aQ, ac, z, aR, aS, A, ad int32
	var ae, aT, aU, af, ag, aV, ah, ai, aW, aX, aj, o, ak, al, B, aY int32
	var i, am, an, p int32
	_, _, _, _, _, _, _ = av, az, aA, aB, aD, aE, aF
	ao = m.G0
	d = ao - 32
	m.G0 = d
	C = Fn12685(m, l2)
	a = m.M
	if -1 < C {
		goto l
	}
	ap = 0
	aq = *(*int32)(unsafe.Add(a, _consts[20]))
	Fn4116(m, aq, 16900328)
	a = m.M
	b = ap
m:
	if b != 0 {
		goto n
	}
	p = -1
b:
	m.G0 = d + 32
	return p
n:
	au = int32(*(*uint8)(unsafe.Add(a, uint32(l1+24))))
	if au != 1 {
		goto o
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1+44)))
	if q != 0 {
		goto p
	}
o:
	av = 0
	aw = m.G0
	F = 16
	g = aw - F
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g))) = 16960498
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = 2426
	ax = *(*int32)(unsafe.Add(a, _consts[0]))
	ay = *(*int32)(unsafe.Add(a, _consts[64]))
	az = Fn4108(m, ax, ay, 16879944, g)
	a = m.M
	m.G0 = g + F
a:
	i = -1
f:
	am = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < am {
		p = i
		goto b
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = an
	if an != 0 {
		p = i
		goto b
	}
	Fn2144(m, b)
	a = m.M
	p = i
	goto b
l:
	j = 0
	D = Fn3050(m, l2, C, 1, j, j)
	a = m.M
	if D == j {
		E = j
		goto q
	}
	ar = 0
	as = *(*int32)(unsafe.Add(a, _consts[7]))
	at = Fn3053(m, as, D, ar)
	a = m.M
	E = at
q:
	b = E
	goto m
p:
	aA = 1924
	r = int32(*(*uint8)(unsafe.Add(a, _consts[78])))
	if r != 0 {
		goto r
	}
	G = 1
s:
	*(*uint8)(unsafe.Add(a, _consts[78])) = uint8(G)
	if r != 0 {
		aB = Fn4595(m, 20244964, -1, 1)
		a = m.M
	}
	s = 0
	H = Fn4367(m, b, b, s)
	a = m.M
	if H == s {
		t = s
		goto t
	}
	aC = *(*int32)(unsafe.Add(a, uint32(H+12)))
	t = aC
t:
	aD = 1924
	k = int32(*(*uint8)(unsafe.Add(a, _consts[78])))
	aE = base.B2i32(k == 1)
	if k == 1 {
		goto u
	}
	I = k
v:
	*(*uint8)(unsafe.Add(a, _consts[78])) = uint8(I)
	if k == 1 {
		goto g
	}
	J = 20244964
	K = int32(*(*uint8)(unsafe.Add(a, _consts[78])))
	if K&1 == 0 {
		goto h
	}
	h = K
w:
	if h&2 == 0 {
		goto x
	}
	Fn4674(m, J, 1904, J)
	a = m.M
g:
	if t != 0 {
		P = t
		goto y
	}
	u = 0
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = u
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = u
	*(*int64)(unsafe.Add(a, uint32(d)+20)) = 4294967296
	N = 12
	aG = *(*int32)(unsafe.Add(a, uint32(q+N)))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = aG
	O = Fn4371(m, l0, b, b, q, d+N)
	a = m.M
	if O == u {
		goto a
	}
	P = O
y:
	Q = 8
	v = *(*int32)(unsafe.Add(a, uint32(P+Q)))
	aH = *(*int32)(unsafe.Add(a, uint32(l0+Q)))
	w = aH + 3852
	aI = *(*int32)(unsafe.Add(a, uint32(w)))
	if aI != 0 {
		goto i
	}
	R = 0
	S = 0
	l = *(*int32)(unsafe.Add(a, _consts[7]))
	n = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[26])))
	if n == S {
		goto z
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[26]))) = aJ
	aK = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[27]))) = aK + -1
	Fn2197(m, n)
	a = m.M
	e = n
A:
	*(*int32)(unsafe.Add(a, uint32(e+12))) = 0
	U = *(*int32)(unsafe.Add(a, _consts[7]))
	V = *(*int32)(unsafe.Add(a, uint32(U+3836)))
	W = V + 4
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	x = e + -8
	*(*int32)(unsafe.Add(a, uint32(X))) = x
	Y = e + -4
	aL = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = X | aL&3
	*(*int32)(unsafe.Add(a, uint32(e+16))) = R
	*(*int32)(unsafe.Add(a, uint32(e+8))) = R
	Z = U + 3824
	aM = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = aM + 1
	*(*int32)(unsafe.Add(a, uint32(x))) = V
	*(*int32)(unsafe.Add(a, uint32(W))) = x
	y = e
B:
	*(*int32)(unsafe.Add(a, uint32(w))) = y
	if y == 0 {
		goto a
	}
i:
	c = *(*int32)(unsafe.Add(a, uint32(w)))
	aN = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if v < aN {
		goto C
	}
	aa = 20198636
	aO = *(*int32)(unsafe.Add(a, uint32(c+4)))
	aP = *(*int32)(unsafe.Add(a, uint32(aO+84)))
	if aP&33554432 == 0 {
		goto D
	}
	ab = *(*int32)(unsafe.Add(a, _consts[11]))
	if 1073741823 < ab {
		goto E
	}
	*(*int32)(unsafe.Add(a, _consts[11])) = ab + 1
E:
	aQ = *(*int32)(unsafe.Add(a, uint32(c+16)))
	ac = c + 8
	z = *(*int32)(unsafe.Add(a, uint32(ac)))
	if aQ <= z {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = z + 1
	aR = *(*int32)(unsafe.Add(a, uint32(c+12)))
	*(*int32)(unsafe.Add(a, uint32(aR+z<<2))) = aa
	A = 0
j:
	if 0 <= A {
		goto i
	}
	goto a
r:
	G = r
	goto s
u:
	I = 0
	goto v
h:
	Fn4734(m, 16895877, 16953874)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
G:
	goto h
x:
	f = int32(*(*uint8)(unsafe.Add(a, _consts[78])))
	aF = base.B2i32(f == h&255)
	if f == h&255 {
		goto H
	}
	L = f
I:
	*(*uint8)(unsafe.Add(a, _consts[78])) = uint8(L)
	if f == h&255 {
		goto g
	}
	if f&1 != 0 {
		h = f
		goto w
	}
	goto G
H:
	L = 0
	goto I
J:
	y = S
	goto B
z:
	T = Fn4220(m, 20187664)
	a = m.M
	if T == 0 {
		goto J
	}
	e = T
	goto A
C:
	ad = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < ad {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = ad + 1
K:
	ae = 0
	aT = *(*int32)(unsafe.Add(a, uint32(c+4)))
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(aT+87))))
	if aU&2 != 0 {
		goto L
	}
	if l1 == 0 {
		goto c
	}
	af = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < af {
		goto c
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = ag
	if ag != 0 {
		goto c
	}
	Fn2144(m, l1)
	a = m.M
c:
	Fn4147(m, 16960581, 480)
	a = m.M
	B = -1
k:
	if B < 0 {
		goto a
	}
	if l3 == 0 {
		i = ae
		goto f
	}
	aY = Fn510(m, l3, b, l1)
	a = m.M
	if -1 < aY {
		i = ae
		goto f
	}
	goto a
D:
	Fn4147(m, 16960581, 569)
	a = m.M
	A = -1
	goto j
F:
	aS = Fn1566(m, c, aa)
	a = m.M
	A = aS
	goto j
L:
	aV = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if uint32(v) < uint32(aV) {
		goto M
	}
	if l1 == 0 {
		goto d
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < ah {
		goto d
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = ai
	if ai != 0 {
		goto d
	}
	Fn2144(m, l1)
	a = m.M
d:
	aW = *(*int32)(unsafe.Add(a, _consts[79]))
	Fn4116(m, aW, 16929323)
	a = m.M
	B = -1
	goto k
M:
	aX = *(*int32)(unsafe.Add(a, uint32(c+12)))
	aj = aX + v<<2
	o = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = l1
	if o == 0 {
		goto e
	}
	ak = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ak {
		goto e
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = al
	if al != 0 {
		goto e
	}
	Fn2144(m, o)
	a = m.M
e:
	B = 0
	goto k
}
func Fn4794(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, t, f, T, u, p, q, v, U, d, w, x, V, y, z, A int32
	var l, W, B, C, j, h, X, D, E, b, n, g, Y, F, r, s int32
	var G, Z, e, H, I, aa, J, K, L, o, ab, N, O, k, i, ac int32
	var P, Q, R, S int32
	_, _, _, _, _, _ = U, W, X, Z, ab, ac
	if l0 == 0 {
		goto a
	}
	if l1 == 0 {
		goto h
	}
	c = l0
i:
	t = *(*int32)(unsafe.Add(a, uint32(c+4)))
	Fn4760(m, c)
	a = m.M
	f = c + 816
	T = *(*int32)(unsafe.Add(a, uint32(f)))
	if T == f {
		goto b
	}
	u = c + 8
	p = *(*int32)(unsafe.Add(a, uint32(u)))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(p)+uint32(_consts[80]))))
	if q != 0 {
		goto j
	}
	v = 1
k:
	*(*uint8)(unsafe.Add(a, uint32(p)+uint32(_consts[80]))) = uint8(v)
	if q != 0 {
		U = Fn4595(m, p+5680, -1, 1)
		a = m.M
	}
	d = *(*int32)(unsafe.Add(a, uint32(u)))
	w = *(*int32)(unsafe.Add(a, uint32(f)))
	if w == f {
		goto l
	}
	x = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(x))) = w
	V = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(V+4))) = x
	y = c + 820
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[81]))) = z
	*(*int32)(unsafe.Add(a, uint32(z))) = d + 5672
	*(*int32)(unsafe.Add(a, uint32(y))) = f
	*(*int32)(unsafe.Add(a, uint32(f))) = f
l:
	A = d + 5680
	l = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[80]))))
	W = base.B2i32(l == 1)
	if l == 1 {
		goto m
	}
	B = l
n:
	*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[80]))) = uint8(B)
	if l == 1 {
		goto b
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[80]))))
	if C&1 == 0 {
		goto d
	}
	j = C
o:
	if j&2 == 0 {
		goto p
	}
	Fn4674(m, A, 1904, A)
	a = m.M
b:
	E = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if c != E+114856 {
		goto q
	}
	base.MemoryCopy(m, c, int32(17484064), int32(840))
	*(*int32)(unsafe.Add(a, uint32(E+3700))) = c
r:
	if t != 0 {
		c = t
		goto i
	}
a:
	return
h:
	b = l0
e:
	n = *(*int32)(unsafe.Add(a, uint32(b+4)))
	Fn4760(m, b)
	a = m.M
	g = b + 816
	Y = *(*int32)(unsafe.Add(a, uint32(g)))
	if Y == g {
		goto c
	}
	F = b + 8
	r = *(*int32)(unsafe.Add(a, uint32(F)))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(r)+uint32(_consts[80]))))
	if s != 0 {
		goto s
	}
	G = 1
t:
	*(*uint8)(unsafe.Add(a, uint32(r)+uint32(_consts[80]))) = uint8(G)
	if s != 0 {
		Z = Fn4595(m, r+5680, -1, 1)
		a = m.M
	}
	e = *(*int32)(unsafe.Add(a, uint32(F)))
	H = *(*int32)(unsafe.Add(a, uint32(g)))
	if H == g {
		goto u
	}
	I = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(I))) = H
	aa = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(aa+4))) = I
	J = b + 820
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[81]))) = K
	*(*int32)(unsafe.Add(a, uint32(K))) = e + 5672
	*(*int32)(unsafe.Add(a, uint32(J))) = g
	*(*int32)(unsafe.Add(a, uint32(g))) = g
u:
	L = e + 5680
	o = int32(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[80]))))
	ab = base.B2i32(o == 1)
	if o == 1 {
		goto v
	}
	N = o
w:
	*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[80]))) = uint8(N)
	if o == 1 {
		goto c
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[80]))))
	if O&1 == 0 {
		goto f
	}
	k = O
x:
	if k&2 == 0 {
		goto y
	}
	Fn4674(m, L, 1904, L)
	a = m.M
c:
	Q = b + 780
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = R + -1
	if R != 1 {
		goto g
	}
	S = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if b == S+114856 {
		goto z
	}
	Fn2361(m, b)
	a = m.M
	if n != 0 {
		b = n
		goto e
	}
	goto a
j:
	v = q
	goto k
m:
	B = 0
	goto n
d:
	Fn4734(m, 16895877, 16953874)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
A:
	goto d
p:
	h = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[80]))))
	X = base.B2i32(h == j&255)
	if h == j&255 {
		goto B
	}
	D = h
C:
	*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[80]))) = uint8(D)
	if h == j&255 {
		goto b
	}
	if h&1 != 0 {
		j = h
		goto o
	}
	goto A
B:
	D = 0
	goto C
q:
	Fn2361(m, c)
	a = m.M
	goto r
s:
	G = s
	goto t
v:
	N = 0
	goto w
f:
	Fn4734(m, 16895877, 16953874)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
D:
	goto f
y:
	i = int32(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[80]))))
	ac = base.B2i32(i == k&255)
	if i == k&255 {
		goto E
	}
	P = i
F:
	*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[80]))) = uint8(P)
	if i == k&255 {
		goto c
	}
	if i&1 != 0 {
		k = i
		goto x
	}
	goto D
E:
	P = 0
	goto F
g:
	if n != 0 {
		b = n
		goto e
	}
	goto a
z:
	base.MemoryCopy(m, b, int32(17484064), int32(840))
	*(*int32)(unsafe.Add(a, uint32(S+3700))) = b
	goto g
}
func Fn4974(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var aK, b, o, aL, c, B, aM, u, C, i, D, E, F, G, H, aN int32
	var aO, aP, aQ, I, J, aR, aS, K, L, aT, p, q, aU, d, N, aV int32
	var v, O, j, P, Q, R, S, T, aW, aX, aY, aZ, U, V, a0, a1 int32
	var W, X, a2, r, s, a3, e, Y, a4, w, Z, k, aa, ab, ac, ad int32
	var ae, a5, a6, a7, a8, af, ag, a9, ba, ah, ai, bb, t, g, aj, ak int32
	var al, am, l, an, ao, x, ap, bc, aq, bd, ar, be, y, bf, bg, bh int32
	var as, at, au, bi, bj, bk, av, bl, bm, aw, h, ax, ay, az, aA, n int32
	var aB, aC, z, aD, bn, aE, bo, aF, bp, A, bq, br, bs, aG, aH, aI int32
	var bt, bu, bv, aJ, bw, bx, f int32
	var by, bz, bA, bB, bC, bD, bE, bF, bG, bH int64
	aK = m.G0
	b = aK - 48
	m.G0 = b
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	if o == 0 {
		goto e
	}
	aL = m.G0
	c = aL - 32
	m.G0 = c
	B = 1
	aM = *(*int32)(unsafe.Add(a, uint32(o)))
	if aM < B {
		p = B
		goto b
	}
	u = o + 8
	C = 0
k:
	i = *(*int32)(unsafe.Add(a, uint32(u)))
	D = *(*int32)(unsafe.Add(a, uint32(i+12)))
	E = *(*int32)(unsafe.Add(a, uint32(i+20)))
	F = *(*int32)(unsafe.Add(a, uint32(i+16)))
	G = *(*int32)(unsafe.Add(a, uint32(i)))
	H = *(*int32)(unsafe.Add(a, uint32(i+24)))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = H
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = F
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = E
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = D
	aN = Fn3172(m, G, 16966298)
	a = m.M
	if aN == 0 {
		goto l
	}
	aO = 0
	aP = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4116(m, aP, 16966257)
	a = m.M
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)))
	I = 1
	Fn4160(m, aQ, D, F+I, E, H+I)
	a = m.M
	p = aO
b:
	m.G0 = c + 32
	if p != 0 {
		goto e
	}
	f = 0
a:
	m.G0 = b + 48
	return f
e:
	q = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if q == 0 {
		goto f
	}
	aU = m.G0
	d = aU - 32
	m.G0 = d
	N = 1
	aV = *(*int32)(unsafe.Add(a, uint32(q)))
	if aV < N {
		r = N
		goto c
	}
	v = q + 8
	O = 0
m:
	j = *(*int32)(unsafe.Add(a, uint32(v)))
	P = *(*int32)(unsafe.Add(a, uint32(j+12)))
	Q = *(*int32)(unsafe.Add(a, uint32(j+20)))
	R = *(*int32)(unsafe.Add(a, uint32(j+16)))
	S = *(*int32)(unsafe.Add(a, uint32(j)))
	T = *(*int32)(unsafe.Add(a, uint32(j+24)))
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = T
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = R
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = Q
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = P
	aW = Fn3172(m, S, 16966298)
	a = m.M
	if aW == 0 {
		goto n
	}
	aX = 0
	aY = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4116(m, aY, 16966257)
	a = m.M
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)))
	U = 1
	Fn4160(m, aZ, P, R+U, Q, T+U)
	a = m.M
	r = aX
c:
	m.G0 = d + 32
	if r != 0 {
		goto f
	}
	f = 0
	goto a
o:
	p = 0
	goto b
l:
	J = 4
	aR = *(*int32)(unsafe.Add(a, uint32(l0+J)))
	by = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(c))) = bz
	aS = Fn4969(m, l0, G, J, aR, c)
	a = m.M
	if aS == 0 {
		goto o
	}
	K = 1
	L = C + K
	aT = *(*int32)(unsafe.Add(a, uint32(o)))
	if aT <= L {
		p = K
		goto b
	}
	u = u + 4
	C = L
	goto k
f:
	s = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	if s == 0 {
		goto g
	}
	a3 = m.G0
	e = a3 - 32
	m.G0 = e
	Y = 1
	a4 = *(*int32)(unsafe.Add(a, uint32(s)))
	if a4 < Y {
		t = Y
		goto d
	}
	w = s + 8
	Z = 0
p:
	k = *(*int32)(unsafe.Add(a, uint32(w)))
	aa = *(*int32)(unsafe.Add(a, uint32(k+12)))
	ab = *(*int32)(unsafe.Add(a, uint32(k+20)))
	ac = *(*int32)(unsafe.Add(a, uint32(k+16)))
	ad = *(*int32)(unsafe.Add(a, uint32(k)))
	ae = *(*int32)(unsafe.Add(a, uint32(k+24)))
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = ae
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = ac
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = ab
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = aa
	a5 = Fn3172(m, ad, 16966298)
	a = m.M
	if a5 == 0 {
		goto q
	}
	a6 = 0
	a7 = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4116(m, a7, 16966257)
	a = m.M
	a8 = *(*int32)(unsafe.Add(a, uint32(l0)))
	af = 1
	Fn4160(m, a8, aa, ac+af, ab, ae+af)
	a = m.M
	t = a6
d:
	m.G0 = e + 32
	if t != 0 {
		goto g
	}
	f = 0
	goto a
r:
	r = 0
	goto c
n:
	V = 4
	a0 = *(*int32)(unsafe.Add(a, uint32(l0+V)))
	bA = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(d))) = bB
	a1 = Fn4969(m, l0, S, V, a0, d)
	a = m.M
	if a1 == 0 {
		goto r
	}
	W = 1
	X = O + W
	a2 = *(*int32)(unsafe.Add(a, uint32(q)))
	if a2 <= X {
		r = W
		goto c
	}
	v = v + 4
	O = X
	goto m
g:
	g = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if g == 0 {
		goto h
	}
	aj = *(*int32)(unsafe.Add(a, uint32(g+12)))
	ak = *(*int32)(unsafe.Add(a, uint32(g+20)))
	al = 16
	am = *(*int32)(unsafe.Add(a, uint32(g+al)))
	l = *(*int32)(unsafe.Add(a, uint32(g)))
	an = *(*int32)(unsafe.Add(a, uint32(g+24)))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = an
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = am
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aj
	ao = 16966298
	x = 0
	ap = *(*int32)(unsafe.Add(a, uint32(l+al)))
	if ap&64 == x {
		y = x
		goto i
	}
	bc = Fn12685(m, ao)
	a = m.M
	aq = *(*int32)(unsafe.Add(a, uint32(l+8)))
	if bc != aq {
		y = x
		goto i
	}
	if ap&32 == 0 {
		goto s
	}
	ar = l + 20
t:
	be = Fn12675(m, ar, ao, aq)
	a = m.M
	y = base.B2i32(be == 0)
i:
	if y == 0 {
		goto u
	}
	bf = 0
	bg = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4116(m, bg, 16966257)
	a = m.M
	bh = *(*int32)(unsafe.Add(a, uint32(l0)))
	as = 1
	Fn4157(m, bh, aj, am+as, ak, an+as)
	a = m.M
	f = bf
	goto a
v:
	t = 0
	goto d
q:
	ag = 4
	a9 = *(*int32)(unsafe.Add(a, uint32(l0+ag)))
	bC = *(*int64)(unsafe.Add(a, uint32(e)+24))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(e))) = bD
	ba = Fn4969(m, l0, ad, ag, a9, e)
	a = m.M
	if ba == 0 {
		goto v
	}
	ah = 1
	ai = Z + ah
	bb = *(*int32)(unsafe.Add(a, uint32(s)))
	if bb <= ai {
		t = ah
		goto d
	}
	w = w + 4
	Z = ai
	goto p
h:
	aw = 1
	h = *(*int32)(unsafe.Add(a, uint32(l1+20)))
	if h == 0 {
		f = aw
		goto a
	}
	ax = *(*int32)(unsafe.Add(a, uint32(h+12)))
	ay = *(*int32)(unsafe.Add(a, uint32(h+20)))
	az = 16
	aA = *(*int32)(unsafe.Add(a, uint32(h+az)))
	n = *(*int32)(unsafe.Add(a, uint32(h)))
	aB = *(*int32)(unsafe.Add(a, uint32(h+24)))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aA
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ay
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ax
	aC = 16966298
	z = 0
	aD = *(*int32)(unsafe.Add(a, uint32(n+az)))
	if aD&64 == z {
		A = z
		goto j
	}
	bn = Fn12685(m, aC)
	a = m.M
	aE = *(*int32)(unsafe.Add(a, uint32(n+8)))
	if bn != aE {
		A = z
		goto j
	}
	if aD&32 == 0 {
		goto w
	}
	aF = n + 20
x:
	bp = Fn12675(m, aF, aC, aE)
	a = m.M
	A = base.B2i32(bp == 0)
j:
	if A == 0 {
		goto y
	}
	bq = 0
	br = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4116(m, br, 16966257)
	a = m.M
	bs = *(*int32)(unsafe.Add(a, uint32(l0)))
	aG = 1
	Fn4157(m, bs, ax, aA+aG, ay, aB+aG)
	a = m.M
	f = bq
	goto a
u:
	at = 4
	au = l0 + at
	bi = *(*int32)(unsafe.Add(a, uint32(au)))
	bE = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bF
	bj = Fn4969(m, l0, l, at, bi, b+16)
	a = m.M
	if bj != 0 {
		goto z
	}
	f = 0
	goto a
s:
	bd = *(*int32)(unsafe.Add(a, uint32(l+28)))
	ar = bd
	goto t
z:
	bk = *(*int32)(unsafe.Add(a, uint32(au)))
	av = bk + 60
	bl = int32(*(*uint16)(unsafe.Add(a, uint32(av))))
	bm = bl | 1
	*(*uint16)(unsafe.Add(a, uint32(av))) = uint16(bm)
	goto h
y:
	aH = 4
	aI = l0 + aH
	bt = *(*int32)(unsafe.Add(a, uint32(aI)))
	bG = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b))) = bH
	bu = Fn4969(m, l0, n, aH, bt, b)
	a = m.M
	if bu != 0 {
		goto A
	}
	f = 0
	goto a
w:
	bo = *(*int32)(unsafe.Add(a, uint32(n+28)))
	aF = bo
	goto x
A:
	bv = *(*int32)(unsafe.Add(a, uint32(aI)))
	aJ = bv + 60
	bw = int32(*(*uint16)(unsafe.Add(a, uint32(aJ))))
	bx = bw | 2
	*(*uint16)(unsafe.Add(a, uint32(aJ))) = uint16(bx)
	f = aw
	goto a
}
func Fn5155(m *base.Module, l0 int32) {
	a := m.M
	var x, b, y, z, h, k, A, B, C, D, e, E, l, F, G, n int32
	var H, i, d, I, j, f, J, K, o, L, p, N, O, P, Q, R int32
	var c, q, r, s, t, u, S, T, U int32
	var V, W, X, Y, Z, aa, v, g, w int64
	_, _, _, _, _, _ = y, z, D, E, F, I
	x = m.G0
	b = x - 16
	m.G0 = b
	y = 20248744
	z = 968
	h = int32(*(*uint8)(unsafe.Add(a, _consts[82])))
	if h != 0 {
		goto e
	}
	k = 1
f:
	*(*uint8)(unsafe.Add(a, _consts[82])) = uint8(k)
	if h == 0 {
		goto g
	}
	Fn4610(m, 20244008)
	a = m.M
g:
	switch int32(0) {
	case 0:
		goto h
	case 1:
		goto i
	case 2:
		goto j
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[84])) = 0
	v = 0
	*(*int64)(unsafe.Add(a, _consts[86])) = v
	*(*int64)(unsafe.Add(a, _consts[88])) = v
a:
	D = 968
	e = int32(*(*uint8)(unsafe.Add(a, _consts[82])))
	E = base.B2i32(e == 1)
	if e == 1 {
		goto k
	}
	l = e
l:
	*(*uint8)(unsafe.Add(a, _consts[82])) = uint8(l)
	if e == 1 {
		goto m
	}
	Fn4611(m, 20244008)
	a = m.M
m:
	F = 20248820
	G = *(*int32)(unsafe.Add(a, _consts[95]))
	if G == 0 {
		goto n
	}
	i = 0
d:
	if i == 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 16952822
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 16795663
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
b:
	m.G0 = b + 16
	return
e:
	k = h
	goto f
j:
	C = *(*int32)(unsafe.Add(a, _consts[92]))
	*(*int32)(unsafe.Add(a, _consts[84])) = C
	Z = *(*int64)(unsafe.Add(a, _consts[93]))
	*(*int64)(unsafe.Add(a, _consts[86])) = Z
	aa = *(*int64)(unsafe.Add(a, _consts[94]))
	*(*int64)(unsafe.Add(a, _consts[88])) = aa
	goto a
i:
	B = *(*int32)(unsafe.Add(a, _consts[89]))
	*(*int32)(unsafe.Add(a, _consts[84])) = B
	X = *(*int64)(unsafe.Add(a, _consts[90]))
	*(*int64)(unsafe.Add(a, _consts[86])) = X
	Y = *(*int64)(unsafe.Add(a, _consts[91]))
	*(*int64)(unsafe.Add(a, _consts[88])) = Y
	goto a
h:
	A = *(*int32)(unsafe.Add(a, _consts[83]))
	*(*int32)(unsafe.Add(a, _consts[84])) = A
	V = *(*int64)(unsafe.Add(a, _consts[85]))
	*(*int64)(unsafe.Add(a, _consts[86])) = V
	W = *(*int64)(unsafe.Add(a, _consts[87]))
	*(*int64)(unsafe.Add(a, _consts[88])) = W
	goto a
k:
	l = 0
	goto l
o:
	d = 0
	g = *(*int64)(unsafe.Add(a, _consts[96]))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = g
	I = 5756
	j = 2017
	f = b + 8
	J = Fn4339(m, 2015, 2016, j, d, f)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[97])) = J
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = g
	K = Fn4339(m, 2018, 2019, j, d, f)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[98])) = K
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = g
	o = 1777
	L = Fn4339(m, 1776, o, d, j, f)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[99])) = L
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = g
	p = Fn4339(m, 2020, o, d, 2021, f)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[100])) = p
	N = *(*int32)(unsafe.Add(a, _consts[97]))
	if N == d {
		goto c
	}
	O = *(*int32)(unsafe.Add(a, _consts[98]))
	if O == 0 {
		goto c
	}
	P = *(*int32)(unsafe.Add(a, _consts[99]))
	if P == 0 {
		goto c
	}
	if p != 0 {
		goto p
	}
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 16952822
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 16795663
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto b
n:
	n = 0
	H = Fn12483(m, 20248824, n)
	a = m.M
	if H != n {
		i = -1
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[95])) = 1
	i = 0
	goto d
p:
	Q = *(*int32)(unsafe.Add(a, _consts[88]))
	R = *(*int32)(unsafe.Add(a, _consts[101]))
	c = m.T0[R].(func(*base.Module, int32, int32) int32)(m, Q, 16)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[102])) = c
	if c == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 16952822
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 16795663
		*(*int32)(unsafe.Add(a, uint32(l0))) = 1
		goto b
	}
	q = c + 12
	*(*int32)(unsafe.Add(a, uint32(q))) = 0
	r = 17503524
	*(*int32)(unsafe.Add(a, uint32(c+8))) = r
	*(*int32)(unsafe.Add(a, uint32(c+4))) = 65537
	s = base.I32_rotl(r, int32(28))
	t = -2
	if uint32(s) < uint32(t) {
		goto q
	}
	u = t
r:
	*(*int32)(unsafe.Add(a, _consts[103])) = 1
	w = 0
	*(*int64)(unsafe.Add(a, uint32(l0))) = w
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = w
	S = *(*int32)(unsafe.Add(a, _consts[102]))
	T = *(*int32)(unsafe.Add(a, uint32(q)))
	U = int32(*(*uint16)(unsafe.Add(a, uint32(c+6))))
	*(*int32)(unsafe.Add(a, uint32(S))) = (u^T^3430008)*1000003 ^ U + 97531
	goto b
q:
	u = s
	goto r
}
func Fn5163(m *base.Module, l0 int32) int32 {
	a := m.M
	var aj, b, D, ak, al, am, u, E, an, F, ao, k, ap, G, aq, H int32
	var I, i, f, ar, J, as, at, K, au, av, aw, ax, v, L, ay, az int32
	var aA, aB, l, aC, N, c, aD, w, O, aE, aF, aG, aH, n, aI, P int32
	var aJ, Q, aK, x, R, aL, aM, aN, aO, o, aP, S, T, d, aQ, y int32
	var U, aR, aS, aT, aU, p, aV, V, aW, aX, z, W, aY, aZ, a0, a1 int32
	var q, a2, X, e, a3, A, Y, a4, a5, a6, a7, r, a8, Z, aa, a9 int32
	var ba, B, ab, bb, s, C, bc, t, bd, ac, ad, ae, j, g, be, af int32
	var h int32
	var bf, bg, bh, bi, bj, bk, ag, bl, bm, bn, bo, bp, bq, br, bs, bt int64
	var bu, bv, bw, ah, bx, by, bz, bA, bB, bC, bD, bE, bF, bG, bH, bI int64
	var ai, bJ, bK, bL, bM, bN, bO int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = al, am, an, ao, ap, ar, av, ax, aB, aC, aD, aH, aI, aK, aO, aP
	_, _, _, _, _, _, _, _, _, _, _, _, _, _ = aQ, aU, aV, aX, a1, a2, a3, a7, a8, ba, bb, bc, bd, be
	aj = m.G0
	b = aj - 32
	m.G0 = b
	D = -65536
	if uint32(D) < uint32(l0+D) {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 65535
	ak = *(*int32)(unsafe.Add(a, _consts[2]))
	al = Fn4103(m, ak, 16967234, b)
	a = m.M
	h = -1
a:
	m.G0 = b + 32
	return h
k:
	am = 5744
	u = int32(*(*uint8)(unsafe.Add(a, _consts[104])))
	if u != 0 {
		goto l
	}
	E = 1
m:
	*(*uint8)(unsafe.Add(a, _consts[104])) = uint8(E)
	if u == 0 {
		goto n
	}
	an = Fn4595(m, 20248784, -1, 0)
	a = m.M
n:
	F = 0
	ao = 5744
	k = int32(*(*uint8)(unsafe.Add(a, _consts[104])))
	ap = base.B2i32(k == 1)
	if k == 1 {
		goto o
	}
	G = k
p:
	*(*uint8)(unsafe.Add(a, _consts[104])) = uint8(G)
	aq = *(*int32)(unsafe.Add(a, _consts[105]))
	if k == 1 {
		goto h
	}
	H = 20248784
	I = int32(*(*uint8)(unsafe.Add(a, _consts[104])))
	if I&1 == 0 {
		goto i
	}
	i = I
q:
	if i&2 == 0 {
		goto r
	}
	Fn4674(m, H, 1904, H)
	a = m.M
h:
	if aq != 0 {
		h = F
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[106])) = l0
	as = *(*int32)(unsafe.Add(a, _consts[88]))
	at = *(*int32)(unsafe.Add(a, _consts[101]))
	K = m.T0[at].(func(*base.Module, int32, int32) int32)(m, as, l0<<3+8)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[107])) = K
	if K != 0 {
		goto s
	}
	au = *(*int32)(unsafe.Add(a, _consts[0]))
	av = Fn1132(m, au)
	a = m.M
	h = -1
	goto a
l:
	E = u
	goto m
o:
	G = F
	goto p
i:
	Fn4734(m, 16895877, 16953874)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
t:
	goto i
r:
	f = int32(*(*uint8)(unsafe.Add(a, _consts[104])))
	ar = base.B2i32(f == i&255)
	if f == i&255 {
		goto u
	}
	J = f
v:
	*(*uint8)(unsafe.Add(a, _consts[104])) = uint8(J)
	if f == i&255 {
		goto h
	}
	if f&1 != 0 {
		i = f
		goto q
	}
	goto t
u:
	J = 0
	goto v
s:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 2022
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 2023
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 2024
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2025
	aw = 20248744
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aw
	ax = 968
	v = int32(*(*uint8)(unsafe.Add(a, _consts[82])))
	if v != 0 {
		goto w
	}
	L = 1
x:
	*(*uint8)(unsafe.Add(a, _consts[82])) = uint8(L)
	if v == 0 {
		goto y
	}
	Fn4610(m, 20244008)
	a = m.M
y:
	switch int32(0) {
	case 0:
		goto z
	case 1:
		goto A
	case 2:
		goto B
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[84])) = 0
	ag = 0
	*(*int64)(unsafe.Add(a, _consts[86])) = ag
	*(*int64)(unsafe.Add(a, _consts[88])) = ag
b:
	aB = 968
	l = int32(*(*uint8)(unsafe.Add(a, _consts[82])))
	aC = base.B2i32(l == 1)
	if l == 1 {
		goto C
	}
	N = l
D:
	*(*uint8)(unsafe.Add(a, _consts[82])) = uint8(N)
	if l == 1 {
		goto E
	}
	Fn4611(m, 20244008)
	a = m.M
E:
	c = b + 12
	aD = 968
	w = int32(*(*uint8)(unsafe.Add(a, _consts[82])))
	if w != 0 {
		goto F
	}
	O = 1
G:
	*(*uint8)(unsafe.Add(a, _consts[82])) = uint8(O)
	if w == 0 {
		goto H
	}
	Fn4610(m, 20244008)
	a = m.M
H:
	switch int32(0) {
	case 0:
		goto I
	case 1:
		goto J
	case 2:
		goto K
	default:
	}
c:
	aH = 968
	n = int32(*(*uint8)(unsafe.Add(a, _consts[82])))
	aI = base.B2i32(n == 1)
	if n == 1 {
		goto L
	}
	P = n
M:
	*(*uint8)(unsafe.Add(a, _consts[82])) = uint8(P)
	if n == 1 {
		goto N
	}
	Fn4611(m, 20244008)
	a = m.M
N:
	aJ = 20248724
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aJ
	Q = 1
	aK = 968
	x = int32(*(*uint8)(unsafe.Add(a, _consts[82])))
	if x != 0 {
		goto O
	}
	R = Q
P:
	*(*uint8)(unsafe.Add(a, _consts[82])) = uint8(R)
	if x == 0 {
		goto Q
	}
	Fn4610(m, 20244008)
	a = m.M
Q:
	switch Q {
	case 0:
		goto R
	case 1:
		goto S
	case 2:
		goto T
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[108])) = 0
	ah = 0
	*(*int64)(unsafe.Add(a, _consts[109])) = ah
	*(*int64)(unsafe.Add(a, _consts[110])) = ah
d:
	aO = 968
	o = int32(*(*uint8)(unsafe.Add(a, _consts[82])))
	aP = base.B2i32(o == 1)
	if o == 1 {
		goto U
	}
	S = o
V:
	*(*uint8)(unsafe.Add(a, _consts[82])) = uint8(S)
	if o == 1 {
		goto W
	}
	Fn4611(m, 20244008)
	a = m.M
W:
	T = 1
	d = b + 12
	aQ = 968
	y = int32(*(*uint8)(unsafe.Add(a, _consts[82])))
	if y != 0 {
		goto X
	}
	U = T
Y:
	*(*uint8)(unsafe.Add(a, _consts[82])) = uint8(U)
	if y == 0 {
		goto Z
	}
	Fn4610(m, 20244008)
	a = m.M
Z:
	switch T {
	case 0:
		goto aa
	case 1:
		goto ab
	case 2:
		goto ac
	default:
	}
e:
	aU = 968
	p = int32(*(*uint8)(unsafe.Add(a, _consts[82])))
	aV = base.B2i32(p == 1)
	if p == 1 {
		goto ad
	}
	V = p
ae:
	*(*uint8)(unsafe.Add(a, _consts[82])) = uint8(V)
	if p == 1 {
		goto af
	}
	Fn4611(m, 20244008)
	a = m.M
af:
	aW = 20248764
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aW
	aX = 968
	z = int32(*(*uint8)(unsafe.Add(a, _consts[82])))
	if z != 0 {
		goto ag
	}
	W = 1
ah:
	*(*uint8)(unsafe.Add(a, _consts[82])) = uint8(W)
	if z == 0 {
		goto ai
	}
	Fn4610(m, 20244008)
	a = m.M
ai:
	switch int32(2) {
	case 0:
		goto aj
	case 1:
		goto ak
	case 2:
		goto al
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[111])) = 0
	ai = 0
	*(*int64)(unsafe.Add(a, _consts[112])) = ai
	*(*int64)(unsafe.Add(a, _consts[113])) = ai
f:
	a1 = 968
	q = int32(*(*uint8)(unsafe.Add(a, _consts[82])))
	a2 = base.B2i32(q == 1)
	if q == 1 {
		goto am
	}
	X = q
an:
	*(*uint8)(unsafe.Add(a, _consts[82])) = uint8(X)
	if q == 1 {
		goto ao
	}
	Fn4611(m, 20244008)
	a = m.M
ao:
	e = b + 12
	a3 = 968
	A = int32(*(*uint8)(unsafe.Add(a, _consts[82])))
	if A != 0 {
		goto ap
	}
	Y = 1
aq:
	*(*uint8)(unsafe.Add(a, _consts[82])) = uint8(Y)
	if A == 0 {
		goto ar
	}
	Fn4610(m, 20244008)
	a = m.M
ar:
	switch int32(2) {
	case 0:
		goto as
	case 1:
		goto at
	case 2:
		goto au
	default:
	}
g:
	a7 = 968
	r = int32(*(*uint8)(unsafe.Add(a, _consts[82])))
	a8 = base.B2i32(r == 1)
	if r == 1 {
		goto av
	}
	Z = r
aw:
	*(*uint8)(unsafe.Add(a, _consts[82])) = uint8(Z)
	if r == 1 {
		goto ax
	}
	Fn4611(m, 20244008)
	a = m.M
ax:
	aa = 0
	a9 = Fn2206(m, 2026, aa)
	a = m.M
	if aa <= a9 {
		goto ay
	}
	h = -1
	goto a
w:
	L = v
	goto x
B:
	aA = *(*int32)(unsafe.Add(a, _consts[92]))
	*(*int32)(unsafe.Add(a, _consts[84])) = aA
	bj = *(*int64)(unsafe.Add(a, _consts[93]))
	*(*int64)(unsafe.Add(a, _consts[86])) = bj
	bk = *(*int64)(unsafe.Add(a, _consts[94]))
	*(*int64)(unsafe.Add(a, _consts[88])) = bk
	goto b
A:
	az = *(*int32)(unsafe.Add(a, _consts[89]))
	*(*int32)(unsafe.Add(a, _consts[84])) = az
	bh = *(*int64)(unsafe.Add(a, _consts[90]))
	*(*int64)(unsafe.Add(a, _consts[86])) = bh
	bi = *(*int64)(unsafe.Add(a, _consts[91]))
	*(*int64)(unsafe.Add(a, _consts[88])) = bi
	goto b
z:
	ay = *(*int32)(unsafe.Add(a, _consts[83]))
	*(*int32)(unsafe.Add(a, _consts[84])) = ay
	bf = *(*int64)(unsafe.Add(a, _consts[85]))
	*(*int64)(unsafe.Add(a, _consts[86])) = bf
	bg = *(*int64)(unsafe.Add(a, _consts[87]))
	*(*int64)(unsafe.Add(a, _consts[88])) = bg
	goto b
C:
	N = 0
	goto D
F:
	O = w
	goto G
K:
	aG = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, _consts[92])) = aG
	bp = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, _consts[93])) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, _consts[94])) = bq
	goto c
J:
	aF = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, _consts[89])) = aF
	bn = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, _consts[90])) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, _consts[91])) = bo
	goto c
I:
	aE = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, _consts[83])) = aE
	bl = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, _consts[85])) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, _consts[87])) = bm
	goto c
L:
	P = 0
	goto M
O:
	R = x
	goto P
T:
	aN = *(*int32)(unsafe.Add(a, _consts[92]))
	*(*int32)(unsafe.Add(a, _consts[108])) = aN
	bv = *(*int64)(unsafe.Add(a, _consts[93]))
	*(*int64)(unsafe.Add(a, _consts[109])) = bv
	bw = *(*int64)(unsafe.Add(a, _consts[94]))
	*(*int64)(unsafe.Add(a, _consts[110])) = bw
	goto d
S:
	aM = *(*int32)(unsafe.Add(a, _consts[89]))
	*(*int32)(unsafe.Add(a, _consts[108])) = aM
	bt = *(*int64)(unsafe.Add(a, _consts[90]))
	*(*int64)(unsafe.Add(a, _consts[109])) = bt
	bu = *(*int64)(unsafe.Add(a, _consts[91]))
	*(*int64)(unsafe.Add(a, _consts[110])) = bu
	goto d
R:
	aL = *(*int32)(unsafe.Add(a, _consts[83]))
	*(*int32)(unsafe.Add(a, _consts[108])) = aL
	br = *(*int64)(unsafe.Add(a, _consts[85]))
	*(*int64)(unsafe.Add(a, _consts[109])) = br
	bs = *(*int64)(unsafe.Add(a, _consts[87]))
	*(*int64)(unsafe.Add(a, _consts[110])) = bs
	goto d
U:
	S = 0
	goto V
X:
	U = y
	goto Y
ac:
	aT = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, _consts[92])) = aT
	bB = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, _consts[93])) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, _consts[94])) = bC
	goto e
ab:
	aS = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, _consts[89])) = aS
	bz = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, _consts[90])) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, _consts[91])) = bA
	goto e
aa:
	aR = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, _consts[83])) = aR
	bx = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, _consts[85])) = bx
	by = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, _consts[87])) = by
	goto e
ad:
	V = 0
	goto ae
ag:
	W = z
	goto ah
al:
	a0 = *(*int32)(unsafe.Add(a, _consts[92]))
	*(*int32)(unsafe.Add(a, _consts[111])) = a0
	bH = *(*int64)(unsafe.Add(a, _consts[93]))
	*(*int64)(unsafe.Add(a, _consts[112])) = bH
	bI = *(*int64)(unsafe.Add(a, _consts[94]))
	*(*int64)(unsafe.Add(a, _consts[113])) = bI
	goto f
ak:
	aZ = *(*int32)(unsafe.Add(a, _consts[89]))
	*(*int32)(unsafe.Add(a, _consts[111])) = aZ
	bF = *(*int64)(unsafe.Add(a, _consts[90]))
	*(*int64)(unsafe.Add(a, _consts[112])) = bF
	bG = *(*int64)(unsafe.Add(a, _consts[91]))
	*(*int64)(unsafe.Add(a, _consts[113])) = bG
	goto f
aj:
	aY = *(*int32)(unsafe.Add(a, _consts[83]))
	*(*int32)(unsafe.Add(a, _consts[111])) = aY
	bD = *(*int64)(unsafe.Add(a, _consts[85]))
	*(*int64)(unsafe.Add(a, _consts[112])) = bD
	bE = *(*int64)(unsafe.Add(a, _consts[87]))
	*(*int64)(unsafe.Add(a, _consts[113])) = bE
	goto f
am:
	X = 0
	goto an
ap:
	Y = A
	goto aq
au:
	a6 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, _consts[92])) = a6
	bN = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, _consts[93])) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, _consts[94])) = bO
	goto g
at:
	a5 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, _consts[89])) = a5
	bL = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, _consts[90])) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, _consts[91])) = bM
	goto g
as:
	a4 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, _consts[83])) = a4
	bJ = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, _consts[85])) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, _consts[87])) = bK
	goto g
av:
	Z = 0
	goto aw
ay:
	ba = 5744
	B = int32(*(*uint8)(unsafe.Add(a, _consts[104])))
	if B != 0 {
		goto az
	}
	ab = 1
aA:
	*(*uint8)(unsafe.Add(a, _consts[104])) = uint8(ab)
	if B == 0 {
		goto aB
	}
	bb = Fn4595(m, 20248784, -1, 0)
	a = m.M
aB:
	s = 1
	*(*int32)(unsafe.Add(a, _consts[105])) = s
	C = 0
	bc = 5744
	t = int32(*(*uint8)(unsafe.Add(a, _consts[104])))
	bd = base.B2i32(t == s)
	if t == s {
		goto aC
	}
	ac = t
aD:
	*(*uint8)(unsafe.Add(a, _consts[104])) = uint8(ac)
	if t == s {
		h = C
		goto a
	}
	ad = 20248784
	ae = int32(*(*uint8)(unsafe.Add(a, _consts[104])))
	if ae&1 == 0 {
		goto j
	}
	j = ae
aE:
	if j&2 == 0 {
		goto aF
	}
	Fn4674(m, ad, 1904, ad)
	a = m.M
aG:
	h = C
	goto a
az:
	ab = B
	goto aA
aC:
	ac = C
	goto aD
j:
	Fn4734(m, 16895877, 16953874)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aH:
	goto j
aF:
	g = int32(*(*uint8)(unsafe.Add(a, _consts[104])))
	be = base.B2i32(g == j&255)
	if g == j&255 {
		goto aI
	}
	af = g
aJ:
	*(*uint8)(unsafe.Add(a, _consts[104])) = uint8(af)
	if g == j&255 {
		goto aG
	}
	if g&1 != 0 {
		j = g
		goto aE
	}
	goto aH
aI:
	af = 0
	goto aJ
}
func Fn5206(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var u, d, aa, v, h, i, j, w, x, y, z, A, B, b, ab, e int32
	var C, k, ac, D, l, E, F, G, H, I, J, K, f, L, ad, ae int32
	var N, af, c, O, n, o, ag, P, p, q, r, ah, Q, R, S, g int32
	var s, ai, T, U, aj, t, V, W, X, Y, ak, Z, al int32
	u = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	d = l0 + 20
	aa = *(*int32)(unsafe.Add(a, uint32(d)))
	if aa != 0 {
		goto c
	}
	if u == 1 {
		return l0
	}
c:
	v = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	h = int32(uint32(l1) >> 5)
	i = u + h
	j = i + 1
	w = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if j <= w {
		b = v
		goto d
	}
	x = w
	y = v
e:
	z = 1
	A = y + z
	B = x << (uint(z) % 32)
	if B < j {
		x = B
		y = A
		goto e
	}
	b = A
d:
	if 7 < b {
		goto f
	}
	ab = 0
	e = *(*int32)(unsafe.Add(a, _consts[7]))
	C = e + b<<2
	k = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[114])))
	if k == ab {
		goto g
	}
	ac = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[114]))) = ac
	c = k
h:
	*(*int64)(unsafe.Add(a, uint32(c+12))) = 0
	O = c + 20
	if h == 0 {
		o = O
		goto i
	}
	n = h << 2
	if n == 0 {
		goto j
	}
	base.MemoryFill(m, O, int32(0), n)
j:
	o = c + n + 20
i:
	ag = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	P = d + ag<<2
	p = l1 & 31
	if p != 0 {
		goto k
	}
	q = d
	r = o
l:
	ah = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(r))) = ah
	Q = 4
	R = q + Q
	if uint32(R) < uint32(P) {
		q = R
		r = r + Q
		goto l
	}
	X = i
m:
	*(*int32)(unsafe.Add(a, uint32(c+16))) = X
	Y = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if Y < 8 {
		goto n
	}
	Fn2365(m, l0)
	a = m.M
	return c
o:
	L = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if L < 8 {
		goto p
	}
	Fn2365(m, l0)
	a = m.M
	return 0
a:
	*(*int32)(unsafe.Add(a, uint32(f+8))) = K
	*(*int32)(unsafe.Add(a, uint32(f+4))) = b
	c = f
	goto h
b:
	J = Fn2362(m, H&-8)
	a = m.M
	if J == 0 {
		goto o
	}
	K = I
	f = J
	goto a
f:
	H = int32(int64(int32(4)<<(uint(b)%32)) + int64(int32(24)))
	I = int32(1) << (uint(b) % 32)
	goto b
g:
	D = int32(1) << (uint(b) % 32)
	l = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[115])))
	E = 3
	F = int32(int64(int32(4)<<(uint(b)%32)) + int64(int32(24)))
	G = int32(uint32(F) >> (uint(E) % 32))
	if 288 < uint32((l-e+-6224)>>(uint(E)%32)+G) {
		H = F
		I = D
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[115]))) = l + G<<3
	K = D
	f = l
	goto a
p:
	ad = 0
	ae = *(*int32)(unsafe.Add(a, _consts[7]))
	N = ae + L<<2
	af = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(l0))) = af
	*(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[114]))) = l0
	return ad
k:
	S = 0
	g = d
	s = o
q:
	ai = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(s))) = int32(int64(ai<<(uint(p)%32)) | int64(S))
	T = 4
	U = s + T
	aj = *(*int32)(unsafe.Add(a, uint32(g)))
	t = int32(uint32(aj) >> (uint(32-p) % 32))
	V = g + T
	if uint32(V) < uint32(P) {
		S = t
		g = V
		s = U
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = t
	if t != 0 {
		goto r
	}
	W = i
s:
	X = W
	goto m
r:
	W = j
	goto s
n:
	ak = *(*int32)(unsafe.Add(a, _consts[7]))
	Z = ak + Y<<2
	al = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(l0))) = al
	*(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[114]))) = l0
	return c
}
func Fn5220(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var a6, k, ab, E, a7, ac, u, F, ad, ae, o, a8, af, v, w, ag int32
	var G, ah, ai, H, aj, a9, x, ba, y, bb, ak, z, bc, I, l, al int32
	var am, an, ao, J, ap, aq, ar, K, as, at, bd, p, au, q, h, g int32
	var i, b, av, r, L, N, O, aw, ax, ay, be, az, aA, aB, P, Q int32
	var aC, aD, aE, A, aF, aG, R, B, aH, aI, bf, S, aJ, e, aK, bg int32
	var aL, T, aM, n, c, j, aN, s, U, V, W, aO, aP, aQ, bh, aR int32
	var aS, aT, X, Y, aU, aV, aW, C, aX, aY, Z, D, aZ, a0, bi, aa int32
	var a1, f, a2, a3, a4, t, a5, d int32
	a6 = m.G0
	k = a6 - 16
	m.G0 = k
	switch l4 + -1 {
	case 0:
		goto r
	case 1:
		ab = 0
		goto n
	default:
		d = -3
	}
a:
	m.G0 = k + 16
	return d
n:
	E = 0
	a7 = m.G0
	ac = 16
	u = a7 - ac
	m.G0 = u
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = l0
	F = Fn12603(m, E, u+12, E, E)
	a = m.M
	m.G0 = u + ac
	if F == -1 {
		goto o
	}
	ad = -1
	if 536870910 < uint32(F) {
		d = ad
		goto a
	}
	ae = F + 1
	o = Fn2358(m, ae<<2)
	a = m.M
	if o == 0 {
		d = ad
		goto a
	}
	a8 = m.G0
	af = 16
	v = a8 - af
	m.G0 = v
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = l0
	w = Fn12603(m, o, v+12, ae, 0)
	a = m.M
	m.G0 = v + af
	if 4294967293 < uint32(w+-1) {
		goto s
	}
	ag = w
	G = o
t:
	ah = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1114111 < ah {
		goto i
	}
	if ah&-2048 == 55296 {
		goto i
	}
	ai = ag + -1
	if ai != 0 {
		ag = ai
		G = G + 4
		goto t
	}
s:
	if w == -1 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = o
	H = 0
	if l2 == H {
		d = H
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = w
	d = H
	goto a
r:
	ab = 1
	goto n
o:
	aj = -1
	if l0&3 == 0 {
		l = l0
		goto b
	}
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if a9 != 0 {
		goto u
	}
	au = l0 - l0
v:
	q = au + 1
	if 536870911 < uint32(q) {
		d = aj
		goto a
	}
	h = Fn2358(m, q<<2)
	a = m.M
	if h == 0 {
		d = aj
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = 0
	if q == 0 {
		t = h
		goto g
	}
	if ab != 0 {
		goto w
	}
	g = l0
	i = q
	b = h
x:
	av = k + 8
	if av != 0 {
		goto y
	}
	r = 20541616
z:
	L = *(*int32)(unsafe.Add(a, uint32(r)))
	if g != 0 {
		goto A
	}
	if L != 0 {
		goto h
	}
	e = 0
c:
	if 4294967292 < uint32(e+-1) {
		goto B
	}
	aK = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1114111 < aK {
		goto j
	}
	if aK&-2048 == 55296 {
		goto j
	}
	aL = g + e
	T = i - e
C:
	aM = b + 4
	if T != 0 {
		g = aL
		i = T
		b = aM
		goto x
	}
	t = aM
g:
	if l2 == 0 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = (t - h) >> 2
D:
	*(*int32)(unsafe.Add(a, uint32(l1))) = h
	d = 0
	goto a
i:
	Fn2361(m, o)
	a = m.M
	goto o
d:
	au = p - l0
	goto v
b:
	al = l + -5
	am = l + -4
E:
	an = 4
	ao = al + an
	J = am + an
	ap = *(*int32)(unsafe.Add(a, uint32(J)))
	aq = -2139062144
	if (16843008-ap|ap)&aq == aq {
		al = ao
		am = J
		goto E
	}
	ar = ao
	K = J
F:
	as = 1
	at = ar + as
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	if bd != 0 {
		ar = at
		K = K + as
		goto F
	}
	p = at
	goto d
u:
	x = l0 + 1
	if x&3 == 0 {
		l = x
		goto b
	}
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if ba == 0 {
		p = x
		goto d
	}
	y = l0 + 2
	if y&3 == 0 {
		l = y
		goto b
	}
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if bb == 0 {
		p = y
		goto d
	}
	ak = 3
	z = l0 + ak
	if z&ak == 0 {
		l = z
		goto b
	}
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if bc == 0 {
		p = z
		goto d
	}
	I = l0 + 4
	if I&3 != 0 {
		p = I
		goto d
	}
	l = I
	goto b
k:
	Fn2361(m, h)
	a = m.M
	if l2 == 0 {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = j - l0
G:
	a5 = -2
	if l3 == 0 {
		d = a5
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 16862660
	d = a5
	goto a
w:
	n = q
	c = h
	j = l0
H:
	aN = k + 8
	if aN != 0 {
		goto I
	}
	s = 20541616
J:
	U = *(*int32)(unsafe.Add(a, uint32(s)))
	if j != 0 {
		goto K
	}
	if U != 0 {
		goto e
	}
	f = 0
f:
	if uint32(f+-1) < 4294967293 {
		goto L
	}
	if f == 0 {
		t = c
		goto g
	}
	goto k
j:
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	*(*int32)(unsafe.Add(a, uint32(b))) = bg | 56320
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = 0
	aL = g + 1
	T = i + -1
	goto C
B:
	if e == 0 {
		t = b
		goto g
	}
	goto j
y:
	r = av
	goto z
p:
	*(*int32)(unsafe.Add(a, uint32(r))) = aJ
	e = -2
	goto c
l:
	e = S
	goto c
h:
	bf = 0
	*(*int32)(unsafe.Add(a, _consts[116])) = 25
	*(*int32)(unsafe.Add(a, uint32(r))) = bf
	S = -1
	goto l
A:
	if i == 0 {
		S = -2
		goto l
	}
	if L == 0 {
		goto M
	}
	P = g
	Q = L
	aC = i
N:
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	aE = int32(uint32(aD) >> 3)
	if 7 < uint32(aE+-16|(Q>>26+aE)) {
		goto h
	}
	A = aC + -1
	aF = Q
	aG = aD
	R = P + 1
O:
	B = aG&255 + -128 | aF<<6
	if B < 0 {
		goto P
	}
	aH = 0
	*(*int32)(unsafe.Add(a, uint32(r))) = aH
	if b == aH {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = B
Q:
	e = i - A
	goto c
M:
	N = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	O = base.I32_extend8_s(N)
	if O < 0 {
		goto R
	}
	if b == 0 {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = N
S:
	e = base.B2i32(O != 0)
	goto c
R:
	aw = *(*int32)(unsafe.Add(a, _consts[117]))
	if aw != 0 {
		ay = aw
		goto T
	}
	ax = 20540192
	*(*int32)(unsafe.Add(a, _consts[117])) = ax
	ay = ax
T:
	be = *(*int32)(unsafe.Add(a, uint32(ay)))
	if be != 0 {
		goto U
	}
	if b == 0 {
		S = 1
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = O & 57343
	e = 1
	goto c
U:
	az = N + -194
	if 50 < uint32(az) {
		goto h
	}
	aA = *(*int32)(unsafe.Add(a, uint32(az<<2)+uint32(_consts[118])))
	aB = i + -1
	if aB == 0 {
		aJ = aA
		goto p
	}
	P = g + 1
	Q = aA
	aC = aB
	goto N
P:
	if A == 0 {
		aJ = B
		goto p
	}
	aI = int32(*(*int8)(unsafe.Add(a, uint32(R))))
	if aI < -64 {
		A = A + -1
		aF = B
		aG = aI
		R = R + 1
		goto O
	}
	goto h
V:
	t = a3
	goto g
L:
	a2 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1114111 < a2 {
		goto k
	}
	if a2&-2048 == 55296 {
		goto k
	}
	a3 = c + 4
	a4 = n - f
	if a4 != 0 {
		n = a4
		c = a3
		j = j + f
		goto H
	}
	goto V
I:
	s = aN
	goto J
q:
	*(*int32)(unsafe.Add(a, uint32(s))) = a1
	f = -2
	goto f
m:
	f = aa
	goto f
e:
	bi = 0
	*(*int32)(unsafe.Add(a, _consts[116])) = 25
	*(*int32)(unsafe.Add(a, uint32(s))) = bi
	aa = -1
	goto m
K:
	if n == 0 {
		aa = -2
		goto m
	}
	if U == 0 {
		goto W
	}
	X = j
	Y = U
	aU = n
X:
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	aW = int32(uint32(aV) >> 3)
	if 7 < uint32(aW+-16|(Y>>26+aW)) {
		goto e
	}
	C = aU + -1
	aX = Y
	aY = aV
	Z = X + 1
Y:
	D = aY&255 + -128 | aX<<6
	if D < 0 {
		goto Z
	}
	aZ = 0
	*(*int32)(unsafe.Add(a, uint32(s))) = aZ
	if c == aZ {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = D
aa:
	f = n - C
	goto f
W:
	V = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	W = base.I32_extend8_s(V)
	if W < 0 {
		goto ab
	}
	if c == 0 {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = V
ac:
	f = base.B2i32(W != 0)
	goto f
ab:
	aO = *(*int32)(unsafe.Add(a, _consts[117]))
	if aO != 0 {
		aQ = aO
		goto ad
	}
	aP = 20540192
	*(*int32)(unsafe.Add(a, _consts[117])) = aP
	aQ = aP
ad:
	bh = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if bh != 0 {
		goto ae
	}
	if c == 0 {
		aa = 1
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = W & 57343
	f = 1
	goto f
ae:
	aR = V + -194
	if 50 < uint32(aR) {
		goto e
	}
	aS = *(*int32)(unsafe.Add(a, uint32(aR<<2)+uint32(_consts[118])))
	aT = n + -1
	if aT == 0 {
		a1 = aS
		goto q
	}
	X = j + 1
	Y = aS
	aU = aT
	goto X
Z:
	if C == 0 {
		a1 = D
		goto q
	}
	a0 = int32(*(*int8)(unsafe.Add(a, uint32(Z))))
	if a0 < -64 {
		C = C + -1
		aX = D
		aY = a0
		Z = Z + 1
		goto Y
	}
	goto e
	goto e
}
func Fn5222(m *base.Module) int32 {
	a := m.M
	var n, Q, b, o, e, R, S, p, g, q, r, s, h, z, i, j int32
	var A, B, C, k, T, t, D, E, c, u, F, G, v, U, V, f int32
	var W, w, H, I, J, X, x, K, Y, Z, aa, ab, ac, ad, ae, y int32
	var af, L, l, N, O, P, d int32
	var ag, ah, ai, aj, ak, al, am, an, ao, ap, aq, ar, as, at, au, av int64
	n = 0
	Q = m.G0
	b = Q - 48
	m.G0 = b
	o = 1
	e = Fn12550(m, n, n)
	a = m.M
	if e == n {
		d = o
		goto b
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if R != 67 {
		goto i
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if S == 0 {
		goto j
	}
i:
	p = int32(*(*uint8)(unsafe.Add(a, _consts[119])))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if g == 0 {
		i = p
		j = g
		goto c
	}
	if g != p&255 {
		i = p
		j = g
		goto c
	}
	q = e + 1
	r = 16968949
k:
	s = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	h = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if h == 0 {
		i = s
		j = h
		goto c
	}
	z = 1
	if h == s&255 {
		q = q + z
		r = r + z
		goto k
	}
	i = s
	j = h
c:
	if j-i&255 != 0 {
		goto d
	}
j:
	A = *(*int32)(unsafe.Add(a, _consts[117]))
	if A != 0 {
		C = A
		goto l
	}
	B = 20540192
	*(*int32)(unsafe.Add(a, _consts[117])) = B
	C = B
l:
	k = Fn12544(m, 14, C)
	a = m.M
	if k == 0 {
		d = o
		goto b
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if T == 0 {
		d = o
		goto b
	}
	t = b + 16
	D = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if D != 0 {
		goto m
	}
	J = t
n:
	X = 0
	*(*uint8)(unsafe.Add(a, uint32(J))) = uint8(X)
	x = 1
g:
	if x == 0 {
		d = 1
		goto b
	}
	K = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Y = int32(*(*uint16)(unsafe.Add(a, uint32(b)+20)))
	if K^1768125281|(Y^105) == 0 {
		goto a
	}
	if K == 3552310 {
		goto a
	}
	ag = *(*int64)(unsafe.Add(a, uint32(b)+16))
	ah = *(*int64)(unsafe.Add(a, uint32(b)+23))
	if ag^3329136900743327329|(ah^15822217965155374) == 0 {
		goto a
	}
	ai = *(*int64)(unsafe.Add(a, uint32(b)+16))
	aj = *(*int64)(unsafe.Add(a, uint32(b)+23))
	if ai^3329136900743327329|(aj^15261467034989614) == 0 {
		goto a
	}
	ak = *(*int64)(unsafe.Add(a, uint32(b)+16))
	al = *(*int64)(unsafe.Add(a, uint32(b)+23))
	if ak^6859959008601796193|(al^15822217965155423) == 0 {
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(b)+16))
	aa = int32(*(*uint16)(unsafe.Add(a, uint32(b)+20)))
	if Z^909340771|(aa^55) == 0 {
		goto a
	}
	am = *(*int64)(unsafe.Add(a, uint32(b)+16))
	if am == 29670748413064035 {
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(b)+16))
	ac = *(*int32)(unsafe.Add(a, uint32(b)+19))
	if ab^862806633|(ac^3618355) == 0 {
		goto a
	}
	an = *(*int64)(unsafe.Add(a, uint32(b)+16))
	ao = int64(*(*uint16)(unsafe.Add(a, uint32(b)+24)))
	if an^8457538223104553833|(ao^115) == 0 {
		goto a
	}
	ap = *(*int64)(unsafe.Add(a, uint32(b)+16))
	aq = *(*int64)(unsafe.Add(a, uint32(b)+24))
	ar = int64(*(*uint8)(unsafe.Add(a, uint32(b+32))))
	if ap^3329906382621078377|(aq^3546929065748755049)|ar == 0 {
		goto a
	}
	as = *(*int64)(unsafe.Add(a, uint32(b)+16))
	at = int64(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	if as^3917975997733892969|at == 0 {
		goto a
	}
	ad = int32(*(*uint16)(unsafe.Add(a, uint32(b)+16)))
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(b)+18)))
	if (ad^29557|ae)&65535 == 0 {
		goto a
	}
	au = *(*int64)(unsafe.Add(a, uint32(b)+16))
	av = int64(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	if au^7595711593743086453|av != 0 {
		goto d
	}
a:
	y = 128
o:
	*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(y)
	af = m.G0
	L = 16
	l = af - L
	m.G0 = l
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = b + 15
	N = Fn12603(m, b+8, l+12, 1, 0)
	a = m.M
	m.G0 = l + L
	if 4294967293 < uint32(N+-1) {
		goto p
	}
	O = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if 1114111 < O {
		goto e
	}
	if O&-2048 == 55296 {
		goto e
	}
	d = 1
b:
	m.G0 = b + 48
	return d
d:
	d = 0
	goto b
m:
	E = b + 35
	c = t
	u = k + 1
	F = 0
	G = D
q:
	v = G & 255
	if v == 46 {
		goto h
	}
	U = *(*int32)(unsafe.Add(a, uint32(v<<2)+uint32(_consts[8])))
	if U&7 != 0 {
		goto h
	}
	w = c
	H = 1
r:
	I = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if I != 0 {
		c = w
		u = u + 1
		F = H
		G = I
		goto q
	}
	J = w
	goto n
h:
	if F == 0 {
		f = c
		goto f
	}
	if c == t {
		f = c
		goto f
	}
	if c != E {
		goto s
	}
	x = 0
	goto g
f:
	if f != E {
		goto t
	}
	x = 0
	goto g
s:
	V = 95
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(V)
	f = c + 1
	goto f
t:
	W = int32(*(*uint8)(unsafe.Add(a, uint32(v)+uint32(_consts[120]))))
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(W)
	w = f + 1
	H = 0
	goto r
e:
	P = y + 1
	if P != 256 {
		y = P
		goto o
	}
	goto d
p:
	if N == -1 {
		goto e
	}
	d = 1
	goto b
}
func Fn5359(m *base.Module, l0 int32, l1 int32, l2 int64) int32 {
	a := m.M
	var Y, b, Z, aa, r, ab, ac, ad, e, ae, s, af, f, t, ag, ah int32
	var u, v, ai, k, aj, w, x, l, y, z, ak, A, al, g, B, am int32
	var an, C, ao, n, ap, D, E, o, F, G, aq, H, I, ar, h, J int32
	var as, at, K, au, L, av, i, N, aw, ax, O, ay, az, aA, P, Q int32
	var aB, aC, R, aD, S, d, j, T, p, U, V, aE, q, W, X, c int32
	_, _, _ = aa, ac, az
	Y = m.G0
	b = Y - 80
	m.G0 = b
	switch l0 + 12 {
	case 0, 1:
		goto i
	default:
	case 11, 12:
		c = l0
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if r == 20198044 {
		goto e
	}
	ab = Fn2627(m, r, 20198044)
	a = m.M
	if ab != 0 {
		goto e
	}
	ac = Fn4136(m)
	a = m.M
	e = 0
j:
	switch l0 + 23 {
	case 0:
		goto k
	case 1:
		goto l
	case 2:
		goto m
	default:
	case 9:
		goto n
	case 10:
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = l0
	ay = *(*int32)(unsafe.Add(a, _consts[2]))
	az = Fn4103(m, ay, 16958337, b)
	a = m.M
	c = -1
a:
	m.G0 = b + 80
	return c
i:
	Z = *(*int32)(unsafe.Add(a, _consts[0]))
	aa = Fn1132(m, Z)
	a = m.M
	c = 1
	goto a
e:
	ad = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	e = ad
	goto j
b:
	T = -1
	if d == 0 {
		c = T
		goto a
	}
	p = Fn862(m, j, d)
	a = m.M
	U = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < U {
		goto f
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = V
	if V != 0 {
		goto f
	}
	Fn2144(m, d)
	a = m.M
f:
	if p == 0 {
		c = T
		goto a
	}
	aE = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4107(m, aE, j, p)
	a = m.M
	q = 1
	W = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < W {
		c = q
		goto a
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = X
	if X != 0 {
		c = q
		goto a
	}
	Fn2144(m, p)
	a = m.M
	c = q
	goto a
o:
	aA = *(*int32)(unsafe.Add(a, uint32(e+4)))
	P = 16847760
	Q = Fn12685(m, P)
	a = m.M
	if -1 < Q {
		goto p
	}
	aB = 0
	aC = *(*int32)(unsafe.Add(a, _consts[20]))
	Fn4116(m, aC, 16900328)
	a = m.M
	S = aB
q:
	d = S
	j = aA
	goto b
k:
	au = *(*int32)(unsafe.Add(a, uint32(e+4)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = l2
	L = b + 64
	av = m.G0
	i = av - 48
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = L
	N = i + 12
	Fn2994(m, N)
	a = m.M
	aw = Fn3065(m, N, 16944516, L)
	a = m.M
	if -1 < aw {
		goto r
	}
	Fn2998(m, i+12)
	a = m.M
	O = 0
s:
	m.G0 = i + 48
	d = O
	j = au
	goto b
l:
	ao = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if ao != 0 {
		goto c
	}
	n = Fn3052(m, 16840932)
	a = m.M
	if n != 0 {
		goto t
	}
	o = 0
u:
	if o != 0 {
		goto v
	}
	c = -1
	goto a
m:
	v = e + 12
	ai = *(*int32)(unsafe.Add(a, uint32(v)))
	if ai != 0 {
		goto d
	}
	k = Fn3052(m, 16840932)
	a = m.M
	if k != 0 {
		goto w
	}
	l = 0
x:
	if l != 0 {
		goto y
	}
	c = -1
	goto a
n:
	ae = *(*int32)(unsafe.Add(a, uint32(e+8)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = l2
	s = b + 16
	af = m.G0
	f = af - 48
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = s
	t = f + 12
	Fn2994(m, t)
	a = m.M
	ag = Fn3065(m, t, 16943823, s)
	a = m.M
	if -1 < ag {
		goto z
	}
	Fn2998(m, f+12)
	a = m.M
	u = 0
A:
	m.G0 = f + 48
	d = u
	j = ae
	goto b
z:
	ah = Fn3011(m, f+12)
	a = m.M
	u = ah
	goto A
d:
	ak = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = l2
	A = b + 32
	al = m.G0
	g = al - 48
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = A
	B = g + 12
	Fn2994(m, B)
	a = m.M
	am = Fn3065(m, B, 16781615, A)
	a = m.M
	if -1 < am {
		goto B
	}
	Fn2998(m, g+12)
	a = m.M
	C = 0
C:
	m.G0 = g + 48
	d = C
	j = ak
	goto b
y:
	y = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < y {
		goto d
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = z
	if z != 0 {
		goto d
	}
	Fn2144(m, l)
	a = m.M
	goto d
w:
	aj = Fn4396(m, k)
	a = m.M
	w = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < w {
		goto g
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = x
	if x != 0 {
		goto g
	}
	Fn2144(m, k)
	a = m.M
g:
	l = aj
	goto x
B:
	an = Fn3011(m, g+12)
	a = m.M
	C = an
	goto C
c:
	aq = *(*int32)(unsafe.Add(a, uint32(e+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = l2
	H = 48
	I = b + H
	ar = m.G0
	h = ar - H
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = I
	J = h + 12
	Fn2994(m, J)
	a = m.M
	as = Fn3065(m, J, 16892849, I)
	a = m.M
	if -1 < as {
		goto D
	}
	Fn2998(m, h+12)
	a = m.M
	K = 0
E:
	m.G0 = h + 48
	d = K
	j = aq
	goto b
v:
	F = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < F {
		goto c
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = G
	if G != 0 {
		goto c
	}
	Fn2144(m, o)
	a = m.M
	goto c
t:
	ap = Fn4396(m, n)
	a = m.M
	D = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < D {
		goto h
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = E
	if E != 0 {
		goto h
	}
	Fn2144(m, n)
	a = m.M
h:
	o = ap
	goto u
D:
	at = Fn3011(m, h+12)
	a = m.M
	K = at
	goto E
r:
	ax = Fn3011(m, i+12)
	a = m.M
	O = ax
	goto s
p:
	R = 0
	aD = Fn3050(m, P, Q, 1, R, R)
	a = m.M
	S = aD
	goto q
}
func Fn5628(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var as, e, at, y, z, au, f, g, av, aw, A, B, b, h, ax, ay int32
	var C, D, c, E, F, az, aA, aB, aC, G, H, aD, I, aE, aF, J int32
	var K, i, n, aG, L, N, O, P, Q, t, R, S, T, U, aH, aI int32
	var aJ, V, W, X, Y, Z, aK, aL, aa, ab, j, o, aM, ac, ad, ae int32
	var af, ag, u, ah, ai, aj, ak, aN, aO, aP, k, al, am, an, ao, ap int32
	var d int32
	var aQ, v, aR, p, aq, q, l, aS, w, aT, r, ar, s, x int64
	_ = aJ
	as = m.G0
	e = as - 16
	m.G0 = e
	if uint32(l2+-1) < 2 {
		goto j
	}
	at = Fn4245(m, 16891327, l2, 1, 2)
	a = m.M
	if at != 0 {
		goto j
	}
	d = 0
a:
	m.G0 = e + 16
	return d
j:
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	if l2 <= 1 {
		goto w
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if z != 20198636 {
		goto x
	}
w:
	au = Fn5623(m, l2, y)
	a = m.M
	d = au
	goto a
x:
	f = 0
	g = Fn507(m, y)
	a = m.M
	if g != 0 {
		goto y
	}
	b = 0
k:
	if b == 0 {
		d = f
		goto a
	}
	h = Fn507(m, z)
	a = m.M
	if h != 0 {
		goto z
	}
	c = 0
l:
	if c != 0 {
		goto A
	}
	E = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < E {
		d = f
		goto a
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = F
	if F != 0 {
		d = f
		goto a
	}
	Fn2144(m, b)
	a = m.M
	d = f
	goto a
y:
	av = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if av == 20189268 {
		b = g
		goto k
	}
	aw = Fn1647(m, g)
	a = m.M
	A = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < A {
		goto m
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = B
	if B != 0 {
		goto m
	}
	Fn2144(m, g)
	a = m.M
m:
	b = aw
	goto k
A:
	az = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if az&3 != 2 {
		goto B
	}
	aA = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4116(m, aA, 16870805)
	a = m.M
b:
	V = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < V {
		goto n
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = W
	if W != 0 {
		goto n
	}
	Fn2144(m, b)
	a = m.M
n:
	X = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < X {
		d = f
		goto a
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Y
	if Y == 0 {
		ap = f
		goto o
	}
	d = f
	goto a
z:
	ax = *(*int32)(unsafe.Add(a, uint32(h+4)))
	if ax == 20189268 {
		c = h
		goto l
	}
	ay = Fn1647(m, h)
	a = m.M
	C = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < C {
		goto p
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = D
	if D != 0 {
		goto p
	}
	Fn2144(m, h)
	a = m.M
p:
	c = ay
	goto l
o:
	Fn2144(m, c)
	a = m.M
	d = ap
	goto a
c:
	al = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < al {
		goto q
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = am
	if am != 0 {
		goto q
	}
	Fn2144(m, b)
	a = m.M
q:
	an = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < an {
		d = k
		goto a
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ao
	if ao != 0 {
		d = k
		goto a
	}
	ap = k
	goto o
C:
	Z = e + 12
	*(*int32)(unsafe.Add(a, uint32(Z))) = 0
	if b != 0 {
		goto D
	}
	Fn4147(m, 16960771, 1748)
	a = m.M
	x = -1
r:
	aN = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if aN != 0 {
		goto s
	}
	if l < 2 {
		goto s
	}
	aO = Fn5621(m, x, l, 0)
	a = m.M
	k = aO
	goto c
B:
	aB = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if aB&3 == 2 {
		aC = *(*int32)(unsafe.Add(a, _consts[2]))
		Fn4116(m, aC, 16870838)
		a = m.M
		goto b
	}
	G = 0
	H = Fn2162(m, b, c, G)
	a = m.M
	if H == G {
		goto E
	}
	if H < 1 {
		goto b
	}
	aD = Fn1648(m, 0)
	a = m.M
	k = aD
	goto c
E:
	I = e + 12
	*(*int32)(unsafe.Add(a, uint32(I))) = 0
	if c != 0 {
		goto F
	}
	Fn4147(m, 16960771, 1748)
	a = m.M
	l = -1
t:
	aH = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if aH < 1 {
		goto C
	}
	*(*int64)(unsafe.Add(a, uint32(e))) = 9223372036854775807
	aI = *(*int32)(unsafe.Add(a, _consts[20]))
	aJ = Fn4103(m, aI, 16945312, e)
	a = m.M
	goto b
F:
	aE = *(*int32)(unsafe.Add(a, uint32(c+4)))
	aF = *(*int32)(unsafe.Add(a, uint32(aE+84)))
	J = aF & 16777216
	if J != 0 {
		i = c
		goto u
	}
	K = Fn507(m, c)
	a = m.M
	if K != 0 {
		i = K
		goto u
	}
	l = -1
	goto t
u:
	n = *(*int32)(unsafe.Add(a, uint32(i+8)))
	if 15 < uint32(n) {
		goto G
	}
	aG = *(*int32)(unsafe.Add(a, uint32(i+12)))
	q = base.I64_extend_i32_s(aG * (1 - n&3))
d:
	if J != 0 {
		goto e
	}
	T = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < T {
		goto e
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = U
	if U != 0 {
		goto e
	}
	Fn2144(m, i)
	a = m.M
e:
	l = q
	goto t
G:
	L = 3
	N = int32(uint32(n) >> (uint(L) % 32))
	O = n & L
	P = 1 - O
	Q = N<<2 + i
	aQ = int64(*(*uint32)(unsafe.Add(a, uint32(Q+8))))
	t = Q + 4
	R = N + -1
	v = aQ
H:
	if 17179869184 <= uint64(v) {
		goto f
	}
	aR = int64(*(*uint32)(unsafe.Add(a, uint32(t))))
	p = v<<30 + aR
	S = R + -1
	if 0 < S {
		t = t + -4
		R = S
		v = p
		goto H
	}
	if p < 0 {
		goto I
	}
	q = p * base.I64_extend_i32_s(P)
	goto d
f:
	*(*int32)(unsafe.Add(a, uint32(I))) = P
	q = -1
	goto d
I:
	if uint32(O) < 2 {
		goto f
	}
	aq = int64(-9223372036854775807 - 1)
	if p == aq {
		q = aq
		goto d
	}
	goto f
D:
	aK = *(*int32)(unsafe.Add(a, uint32(b+4)))
	aL = *(*int32)(unsafe.Add(a, uint32(aK+84)))
	aa = aL & 16777216
	if aa != 0 {
		j = b
		goto v
	}
	ab = Fn507(m, b)
	a = m.M
	if ab != 0 {
		j = ab
		goto v
	}
	x = -1
	goto r
v:
	o = *(*int32)(unsafe.Add(a, uint32(j+8)))
	if 15 < uint32(o) {
		goto J
	}
	aM = *(*int32)(unsafe.Add(a, uint32(j+12)))
	s = base.I64_extend_i32_s(aM * (1 - o&3))
g:
	if aa != 0 {
		goto h
	}
	aj = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aj {
		goto h
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ak
	if ak != 0 {
		goto h
	}
	Fn2144(m, j)
	a = m.M
h:
	x = s
	goto r
J:
	ac = 3
	ad = int32(uint32(o) >> (uint(ac) % 32))
	ae = o & ac
	af = 1 - ae
	ag = ad<<2 + j
	aS = int64(*(*uint32)(unsafe.Add(a, uint32(ag+8))))
	u = ag + 4
	ah = ad + -1
	w = aS
K:
	if 17179869184 <= uint64(w) {
		goto i
	}
	aT = int64(*(*uint32)(unsafe.Add(a, uint32(u))))
	r = w<<30 + aT
	ai = ah + -1
	if 0 < ai {
		u = u + -4
		ah = ai
		w = r
		goto K
	}
	if r < 0 {
		goto L
	}
	s = r * base.I64_extend_i32_s(af)
	goto g
i:
	*(*int32)(unsafe.Add(a, uint32(Z))) = af
	s = -1
	goto g
L:
	if uint32(ae) < 2 {
		goto i
	}
	ar = int64(-9223372036854775807 - 1)
	if r == ar {
		s = ar
		goto g
	}
	goto i
s:
	aP = Fn5622(m, b, l, 0)
	a = m.M
	k = aP
	goto c
}
func Fn5695(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ao, j, ap, k, aq, l, n, ar, as, i, at, A, o, B, C, g int32
	var au, D, E, s, t, F, e, av, c, G, H, I, aw, ax, ay, J int32
	var u, K, az, L, N, aA, O, P, Q, d, v, R, S, T, U, w int32
	var V, aB, W, aC, aD, aE, X, Y, h, aF, f, Z, aa, aG, aH, aI int32
	var p, aJ, ab, ac, ad, ae, aK, x, y, af, aL, q, ag, ah, aM, ai int32
	var r, aj, ak, z, al, aN, am, aO, an, aP, aQ, b int32
	_, _, _, _ = at, au, ay, aD
	ao = m.G0
	j = ao - 16
	m.G0 = j
	ap = *(*int32)(unsafe.Add(a, uint32(l1+112)))
	if ap != 0 {
		goto k
	}
	k = -1
	if 1029 < uint32(l3+5) {
		goto l
	}
	e = l3<<4 + 20252432
b:
	if e == 0 {
		b = k
		goto a
	}
	av = *(*int32)(unsafe.Add(a, uint32(l1+108)))
	c = Fn862(m, av, e)
	a = m.M
	G = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < G {
		goto d
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = H
	if H != 0 {
		goto d
	}
	Fn2144(m, e)
	a = m.M
d:
	if c == 0 {
		b = k
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(c+4)))
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(I+87))))
	if aw&8 != 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = I
	ax = *(*int32)(unsafe.Add(a, _consts[2]))
	ay = Fn4103(m, ax, 17037375, j)
	a = m.M
	J = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < J {
		b = k
		goto a
	}
	u = -1
	K = J + u
	*(*int32)(unsafe.Add(a, uint32(c))) = K
	if K != 0 {
		b = u
		goto a
	}
	Fn2144(m, c)
	a = m.M
	b = u
a:
	m.G0 = j + 16
	return b
k:
	Q = -1
	d = Fn4220(m, 20195516)
	a = m.M
	if d != 0 {
		goto n
	}
	h = 0
o:
	if h == 0 {
		b = Q
		goto a
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l1+112)))
	f = Fn862(m, aF, h)
	a = m.M
	Z = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < Z {
		goto e
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aa
	if aa != 0 {
		goto e
	}
	Fn2144(m, h)
	a = m.M
e:
	if f == 0 {
		b = Q
		goto a
	}
	if f != 0 {
		goto p
	}
	Fn4147(m, 16960771, 714)
	a = m.M
f:
	ai = -1
q:
	r = ai
g:
	aj = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aj {
		goto h
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ak
	if ak != 0 {
		goto h
	}
	Fn2144(m, f)
	a = m.M
h:
	z = -1
	if z < r {
		goto r
	}
	al = 0
	aN = *(*int32)(unsafe.Add(a, _consts[0]))
	am = *(*int32)(unsafe.Add(a, uint32(aN+88)))
	if am == al {
		an = al
		goto s
	}
	aO = *(*int32)(unsafe.Add(a, uint32(am+4)))
	an = aO
s:
	if an != 0 {
		b = z
		goto a
	}
	aP = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4116(m, aP, 16907561)
	a = m.M
	b = z
	goto a
l:
	if 2147483646 < uint32(l3+1073741823) {
		goto t
	}
	aq = 0
	l = *(*int32)(unsafe.Add(a, _consts[7]))
	n = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[121])))
	if n == aq {
		goto u
	}
	ar = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[121]))) = ar
	as = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[122]))) = as + -1
	Fn2197(m, n)
	a = m.M
	o = n
v:
	B = l3 >> 31
	*(*int32)(unsafe.Add(a, uint32(o+12))) = l3 ^ B - B
	C = 8
	*(*int32)(unsafe.Add(a, uint32(o+C))) = int32(uint32(l3)>>30)&2 | C
	e = o
	goto b
t:
	g = Fn2372(m, 20)
	a = m.M
	if g != 0 {
		goto w
	}
	au = Fn4137(m)
	a = m.M
	e = 0
	goto b
u:
	i = Fn2372(m, 16)
	a = m.M
	if i == 0 {
		at = Fn4137(m)
		a = m.M
		e = 0
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(i+4))) = 20189268
	A = *(*int32)(unsafe.Add(a, _consts[123]))
	if 1073741823 < A {
		goto x
	}
	*(*int32)(unsafe.Add(a, _consts[123])) = A + 1
x:
	Fn2197(m, i)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i+8))) = 1
	o = i
	goto v
w:
	D = l3 >> 31
	*(*int32)(unsafe.Add(a, uint32(g+4))) = 20189268
	E = *(*int32)(unsafe.Add(a, _consts[123]))
	if 1073741823 < E {
		goto y
	}
	*(*int32)(unsafe.Add(a, _consts[123])) = E + 1
y:
	Fn2197(m, g)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g+8))) = int32(uint32(l3)>>30)&2 | 16
	s = g + 12
	t = l3 ^ D - D
z:
	*(*int32)(unsafe.Add(a, uint32(s))) = t & 1073741823
	F = int32(uint32(t) >> 30)
	if F != 0 {
		s = s + 4
		t = F
		goto z
	}
	e = g
	goto b
m:
	az = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if l3 <= az {
		goto A
	}
	L = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < L {
		goto i
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = N
	if N != 0 {
		goto i
	}
	Fn2144(m, c)
	a = m.M
i:
	aA = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	Fn4116(m, aA, 16950429)
	a = m.M
	b = k
	goto a
A:
	if l3 == 0 {
		goto B
	}
	base.MemoryCopy(m, l2, c+16, l3)
B:
	O = *(*int32)(unsafe.Add(a, uint32(c)))
	if !(O <= 1073741823) {
		b = l3
		goto a
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = P
	if P != 0 {
		b = l3
		goto a
	}
	Fn2144(m, c)
	a = m.M
	b = l3
	goto a
n:
	v = 0
	R = *(*int32)(unsafe.Add(a, _consts[7]))
	S = *(*int32)(unsafe.Add(a, uint32(R+3836)))
	T = S + 4
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	w = d + -8
	*(*int32)(unsafe.Add(a, uint32(U))) = w
	V = d + -4
	aB = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(V))) = U | aB&3
	*(*int32)(unsafe.Add(a, uint32(d+20))) = v
	*(*int64)(unsafe.Add(a, uint32(d+8))) = 0
	W = R + 3824
	aC = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(W))) = aC + 1
	*(*int32)(unsafe.Add(a, uint32(w))) = S
	*(*int32)(unsafe.Add(a, uint32(T))) = w
	aD = Fn518(m, d+16, v, l2, l3, 0, 284)
	a = m.M
	aE = Fn1996(m, d, v)
	a = m.M
	X = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < X {
		goto j
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = Y
	if Y != 0 {
		goto j
	}
	Fn2144(m, d)
	a = m.M
j:
	h = aE
	goto o
p:
	aG = *(*int32)(unsafe.Add(a, uint32(f+4)))
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(aG+87))))
	if aH&1 == 0 {
		aI = *(*int32)(unsafe.Add(a, _consts[12]))
		Fn4116(m, aI, 16951298)
		a = m.M
		goto f
	}
	p = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if !(15 < uint32(p)) {
		aJ = *(*int32)(unsafe.Add(a, uint32(f+12)))
		r = aJ * (1 - p&3)
		goto g
	}
	ab = 3
	ac = int32(uint32(p) >> (uint(ab) % 32))
	ad = p & ab
	ae = ac<<2 + f
	aK = *(*int32)(unsafe.Add(a, uint32(ae+8)))
	x = aK
	y = ae + 4
	af = ac + -1
C:
	if 3 < uint32(x) {
		goto c
	}
	aL = *(*int32)(unsafe.Add(a, uint32(y)))
	q = aL | x<<30
	ag = af + -1
	if 0 < ag {
		x = q
		y = y + -4
		af = ag
		goto C
	}
	if q < 0 {
		goto D
	}
	r = q * (1 - ad)
	goto g
c:
	aM = *(*int32)(unsafe.Add(a, _consts[20]))
	Fn4116(m, aM, 16803312)
	a = m.M
	goto f
D:
	if uint32(ad) < 2 {
		goto c
	}
	ah = -2147483648
	if q == ah {
		ai = ah
		goto q
	}
	goto c
r:
	if l3 <= r {
		b = l3
		goto a
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	Fn4116(m, aQ, 16950429)
	a = m.M
	b = -1
	goto a
}
func Fn5785(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var z, A, B, C, c, f, g, D, ao, l, d, E, F, b, n, ap int32
	var aq, h, ar, G, o, p, H, I, J, q, K, as, L, r, s, at int32
	var N, O, P, Q, i, au, j, av, R, t, u, S, T, U, v, V int32
	var aw, W, w, x, ax, X, Y, Z, aa, ab, ac, e, ad, ae, ay, az int32
	var af, aA, aB, ag, aC, aD, ah, aE, ai, aF, y, aG, aj, aH, ak, al int32
	var am, an, k int32
	z = 0
	A = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if A == z {
		goto n
	}
	base.MemoryFill(m, l2, int32(0), A)
n:
	B = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	if C == 0 {
		k = z
		goto b
	}
	c = B
	f = C
	g = 0
o:
	D = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if D == 0 {
		al = g
		goto e
	}
	ao = *(*int32)(unsafe.Add(a, uint32(c+4)))
	l = l1 + g<<2
	d = l2 + ao
	E = g
	F = D
p:
	b = *(*int32)(unsafe.Add(a, uint32(l)))
	n = *(*int32)(unsafe.Add(a, uint32(f)))
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	switch ap + -112 {
	case 0:
		goto q
	default:
	case 3:
		goto r
	}
f:
	ay = *(*int32)(unsafe.Add(a, uint32(f+16)))
	az = m.T0[ay].(func(*base.Module, int32, int32, int32, int32) int32)(m, l3, d, b, f)
	a = m.M
	if -1 < az {
		goto a
	}
	af = -1
	aA = *(*int32)(unsafe.Add(a, uint32(b+4)))
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(aA+87))))
	if aB&1 == 0 {
		k = af
		goto b
	}
	ag = 0
	aC = *(*int32)(unsafe.Add(a, _consts[20]))
	aD = *(*int32)(unsafe.Add(a, _consts[0]))
	ah = *(*int32)(unsafe.Add(a, uint32(aD+88)))
	if ah == ag {
		ai = ag
		goto s
	}
	aE = *(*int32)(unsafe.Add(a, uint32(ah+4)))
	ai = aE
s:
	aF = Fn4118(m, ai, aC)
	a = m.M
	if aF == 0 {
		k = af
		goto b
	}
	y = 16789610
g:
	aG = *(*int32)(unsafe.Add(a, uint32(l3+12)))
	Fn4116(m, aG, y)
	a = m.M
	k = -1
b:
	return k
t:
	return 0
e:
	am = c + 16
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	if an != 0 {
		c = am
		f = an
		g = al
		goto o
	}
	goto t
u:
	al = aj
	goto e
a:
	aj = E + 1
	aH = *(*int32)(unsafe.Add(a, uint32(c+8)))
	ak = F + -1
	if ak != 0 {
		l = l + 4
		d = d + aH
		E = aj
		F = ak
		goto p
	}
	goto u
q:
	au = int32(*(*uint8)(unsafe.Add(a, uint32(n)+1)))
	if au != 0 {
		goto f
	}
	j = *(*int32)(unsafe.Add(a, uint32(b+4)))
	av = int32(*(*uint8)(unsafe.Add(a, uint32(j+87))))
	if av&8 != 0 {
		goto v
	}
	if j == 20152128 {
		goto h
	}
	R = 20152128
	t = *(*int32)(unsafe.Add(a, uint32(j+172)))
	if t != 0 {
		goto w
	}
	u = j
x:
	if u != R {
		goto y
	}
	x = 1
i:
	if x != 0 {
		goto h
	}
	y = 16799326
	goto g
r:
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(n)+1)))
	if aq != 0 {
		goto f
	}
	h = *(*int32)(unsafe.Add(a, uint32(b+4)))
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(h+87))))
	if ar&8 != 0 {
		goto z
	}
	if h == 20152128 {
		goto j
	}
	G = 20152128
	o = *(*int32)(unsafe.Add(a, uint32(h+172)))
	if o != 0 {
		goto A
	}
	p = h
B:
	if p != G {
		goto C
	}
	s = 1
k:
	if s != 0 {
		goto j
	}
	y = 16799286
	goto g
l:
	O = 8
	P = *(*int32)(unsafe.Add(a, uint32(b+O)))
	Q = *(*int32)(unsafe.Add(a, uint32(c+O)))
	if P < Q {
		goto D
	}
	i = Q
E:
	if i < 1 {
		goto a
	}
	if i == 0 {
		goto a
	}
	base.MemoryCopy(m, d, N, i)
	goto a
j:
	at = *(*int32)(unsafe.Add(a, uint32(b+20)))
	N = at
	goto l
z:
	N = b + 16
	goto l
c:
	s = r
	goto k
A:
	I = 0
	J = *(*int32)(unsafe.Add(a, uint32(o+8)))
	if J < 1 {
		r = I
		goto c
	}
	q = o + 16
	K = J
F:
	as = *(*int32)(unsafe.Add(a, uint32(q)))
	if as == G {
		goto G
	}
	L = K + -1
	if L == 0 {
		r = I
		goto c
	}
	q = q + 4
	K = L
	goto F
H:
	r = 0
	goto c
C:
	H = *(*int32)(unsafe.Add(a, uint32(p+128)))
	if H != 0 {
		p = H
		goto B
	}
	goto H
G:
	s = 1
	goto k
D:
	i = P
	goto E
m:
	Y = 8
	Z = *(*int32)(unsafe.Add(a, uint32(b+Y)))
	aa = *(*int32)(unsafe.Add(a, uint32(c+Y)))
	ab = aa + -1
	if Z < ab {
		goto I
	}
	ac = ab
J:
	if aa != 0 {
		goto K
	}
	e = 0
L:
	if e < 1 {
		goto a
	}
	if e == 0 {
		goto M
	}
	base.MemoryCopy(m, d+1, X, e)
M:
	ad = 255
	if uint32(e) < uint32(ad) {
		goto N
	}
	ae = ad
O:
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(ae)
	goto a
h:
	ax = *(*int32)(unsafe.Add(a, uint32(b+20)))
	X = ax
	goto m
v:
	X = b + 16
	goto m
d:
	x = w
	goto i
w:
	T = 0
	U = *(*int32)(unsafe.Add(a, uint32(t+8)))
	if U < 1 {
		w = T
		goto d
	}
	v = t + 16
	V = U
P:
	aw = *(*int32)(unsafe.Add(a, uint32(v)))
	if aw == R {
		goto Q
	}
	W = V + -1
	if W == 0 {
		w = T
		goto d
	}
	v = v + 4
	V = W
	goto P
R:
	w = 0
	goto d
y:
	S = *(*int32)(unsafe.Add(a, uint32(u+128)))
	if S != 0 {
		u = S
		goto x
	}
	goto R
Q:
	x = 1
	goto i
I:
	ac = Z
	goto J
K:
	e = ac
	goto L
N:
	ae = e
	goto O
}
func Fn6000(m *base.Module, l0 int32, l1 float64, l2 float64) {
	a := m.M
	var ax, H, I, ay, J, t, K, L, N, u, O, az, aA, P, aB int32
	var Q, R, S, T, v, y, U, aC, h, i, j, b, V, W, c, d float64
	var z, X, Y, Z, aa, o, A, ab, p, B, ac, w, aD, ad, ae, k float64
	var l, n, e, af, ag, f, g, C, ah, ai, aj, ak, q, D, al, r float64
	var E, am, x, an, s, ao, ap, aq float64
	var aE, aF, F, ar, as, at, G, au, av, aw int64
	_, _ = az, aA
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(l1)<<1) {
		goto k
	}
	if uint64(base.I64_reinterpret_f64(l2)<<1) < 18437736874454810624 {
		goto l
	}
	ax = 0
	*(*int32)(unsafe.Add(a, _consts[116])) = ax
	Q = base.F64_copysign(float64(1), l1)
	if base.F64_eq(l1, float64(0)) != 0 {
		goto m
	}
	if base.F64_eq(Q, float64(1)) != 0 {
		goto n
	}
	H = 1
o:
	t = H
a:
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(l2)<<1) {
		goto p
	}
	S = base.F64_copysign(float64(1), l2)
	if base.F64_eq(l2, float64(0)) != 0 {
		goto q
	}
	if base.F64_eq(S, float64(1)) != 0 {
		goto r
	}
	K = 1
s:
	u = K
b:
	O = t*112 + 17575328 + u<<4
	aE = *(*int64)(unsafe.Add(a, uint32(O)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(O)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aF
	return
l:
	if base.F64_ne(l1, float64(0)) != 0 {
		goto e
	}
	if base.F64_ne(l2, float64(0)) != 0 {
		goto e
	}
	*(*float64)(unsafe.Add(a, uint32(l0)+8)) = l2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	return
k:
	ay = 0
	*(*int32)(unsafe.Add(a, _consts[116])) = ay
	if base.F64_eq(l1, l1) != 0 {
		goto t
	}
	t = 6
	goto a
m:
	if base.F64_eq(Q, float64(1)) != 0 {
		goto u
	}
	I = 2
v:
	t = I
	goto a
n:
	H = 4
	goto o
u:
	I = 3
	goto v
t:
	R = float64(1)
	if base.F64_eq(base.F64_copysign(R, l1), R) != 0 {
		goto w
	}
	J = 0
x:
	t = J
	goto a
w:
	J = 5
	goto x
p:
	if base.F64_eq(l2, l2) != 0 {
		goto y
	}
	u = 6
	goto b
q:
	if base.F64_eq(S, float64(1)) != 0 {
		goto z
	}
	L = 2
A:
	u = L
	goto b
r:
	K = 4
	goto s
z:
	L = 3
	goto A
y:
	T = float64(1)
	if base.F64_eq(base.F64_copysign(T, l2), T) != 0 {
		goto B
	}
	N = 0
C:
	u = N
	goto b
B:
	N = 5
	goto C
e:
	v = base.F64_abs(l2)
	y = base.F64_abs(l1)
	if base.F64_lt(y, float64(2.2250738585072014e-308)) == 0 {
		goto f
	}
	if base.F64_lt(v, float64(2.2250738585072014e-308)) == 0 {
		goto f
	}
	U = Fn12596(m, y, 53)
	a = m.M
	aC = Fn12596(m, v, 53)
	a = m.M
	h = base.F64_abs(U)
	i = base.F64_abs(aC)
	az = base.B2i32(uint64(base.I64_reinterpret_f64(h)) < uint64(base.I64_reinterpret_f64(i)))
	if uint64(base.I64_reinterpret_f64(h)) < uint64(base.I64_reinterpret_f64(i)) {
		goto D
	}
	j = i
E:
	F = base.I64_reinterpret_f64(j)
	ar = int64(uint64(F) >> 52)
	if ar == 2047 {
		ac = j
		goto g
	}
	if uint64(base.I64_reinterpret_f64(h)) < uint64(base.I64_reinterpret_f64(i)) {
		goto F
	}
	b = h
G:
	if base.B2i32(F == 0) == 0 {
		goto H
	}
	w = b
c:
	aD = Fn12596(m, base.F64_sqrt(base.F64_add(U, w)), -27)
	a = m.M
	s = aD
I:
	ao = base.F64_div(v, base.F64_add(s, s))
	P = base.F64_ge(l1, float64(0))
	if P != 0 {
		goto J
	}
	ap = ao
K:
	*(*float64)(unsafe.Add(a, uint32(l0))) = ap
	if P != 0 {
		goto L
	}
	aq = base.F64_copysign(s, l2)
M:
	*(*float64)(unsafe.Add(a, uint32(l0)+8)) = aq
	aB = 0
	*(*int32)(unsafe.Add(a, _consts[116])) = aB
	return
f:
	ad = float64(0.125)
	ae = base.F64_mul(y, ad)
	k = base.F64_abs(ae)
	l = base.F64_abs(base.F64_mul(v, ad))
	aA = base.B2i32(uint64(base.I64_reinterpret_f64(k)) < uint64(base.I64_reinterpret_f64(l)))
	if uint64(base.I64_reinterpret_f64(k)) < uint64(base.I64_reinterpret_f64(l)) {
		goto N
	}
	n = l
O:
	G = base.I64_reinterpret_f64(n)
	au = int64(uint64(G) >> 52)
	if au == 2047 {
		am = n
		goto h
	}
	if uint64(base.I64_reinterpret_f64(k)) < uint64(base.I64_reinterpret_f64(l)) {
		goto P
	}
	e = k
Q:
	if base.B2i32(G == 0) == 0 {
		goto R
	}
	x = e
d:
	an = base.F64_sqrt(base.F64_add(ae, x))
	s = base.F64_add(an, an)
	goto I
g:
	w = ac
	goto c
D:
	j = h
	goto E
F:
	b = i
	goto G
H:
	as = base.I64_reinterpret_f64(b)
	at = int64(uint64(as) >> 52)
	if at == 2047 {
		w = b
		goto c
	}
	if !(base.I32_wrap_i64(at)-base.I32_wrap_i64(ar) < 65) {
		w = base.F64_add(h, i)
		goto c
	}
	if uint64(as) < 6908521828386340864 {
		goto S
	}
	V = float64(1.90109156629516e-211)
	c = base.F64_mul(j, V)
	d = base.F64_mul(b, V)
	z = float64(5.260135901548374e+210)
i:
	X = base.F64_mul(d, d)
	Y = base.F64_mul(c, c)
	Z = float64(1.34217729e+08)
	aa = base.F64_mul(c, Z)
	o = base.F64_add(aa, base.F64_sub(c, aa))
	A = base.F64_sub(c, o)
	ab = base.F64_mul(d, Z)
	p = base.F64_add(ab, base.F64_sub(d, ab))
	B = base.F64_sub(d, p)
	ac = base.F64_mul(z, base.F64_sqrt(base.F64_add(X, base.F64_add(Y, base.F64_add(base.F64_add(base.F64_mul(A, A), base.F64_add(base.F64_mul(base.F64_add(o, o), A), base.F64_sub(base.F64_mul(o, o), Y))), base.F64_add(base.F64_mul(B, B), base.F64_add(base.F64_mul(base.F64_add(p, p), B), base.F64_sub(base.F64_mul(p, p), X))))))))
	goto g
S:
	if 2580562586483294207 < uint64(F) {
		c = j
		d = b
		z = float64(1)
		goto i
	}
	W = float64(5.260135901548374e+210)
	c = base.F64_mul(j, W)
	d = base.F64_mul(b, W)
	z = float64(1.90109156629516e-211)
	goto i
h:
	x = am
	goto d
N:
	n = k
	goto O
P:
	e = l
	goto Q
R:
	av = base.I64_reinterpret_f64(e)
	aw = int64(uint64(av) >> 52)
	if aw == 2047 {
		x = e
		goto d
	}
	if !(base.I32_wrap_i64(aw)-base.I32_wrap_i64(au) < 65) {
		x = base.F64_add(k, l)
		goto d
	}
	if uint64(av) < 6908521828386340864 {
		goto T
	}
	af = float64(1.90109156629516e-211)
	f = base.F64_mul(n, af)
	g = base.F64_mul(e, af)
	C = float64(5.260135901548374e+210)
j:
	ah = base.F64_mul(g, g)
	ai = base.F64_mul(f, f)
	aj = float64(1.34217729e+08)
	ak = base.F64_mul(f, aj)
	q = base.F64_add(ak, base.F64_sub(f, ak))
	D = base.F64_sub(f, q)
	al = base.F64_mul(g, aj)
	r = base.F64_add(al, base.F64_sub(g, al))
	E = base.F64_sub(g, r)
	am = base.F64_mul(C, base.F64_sqrt(base.F64_add(ah, base.F64_add(ai, base.F64_add(base.F64_add(base.F64_mul(D, D), base.F64_add(base.F64_mul(base.F64_add(q, q), D), base.F64_sub(base.F64_mul(q, q), ai))), base.F64_add(base.F64_mul(E, E), base.F64_add(base.F64_mul(base.F64_add(r, r), E), base.F64_sub(base.F64_mul(r, r), ah))))))))
	goto h
T:
	if 2580562586483294207 < uint64(G) {
		f = n
		g = e
		C = float64(1)
		goto j
	}
	ag = float64(5.260135901548374e+210)
	f = base.F64_mul(n, ag)
	g = base.F64_mul(e, ag)
	C = float64(1.90109156629516e-211)
	goto j
J:
	ap = s
	goto K
L:
	aq = base.F64_copysign(ao, l2)
	goto M
}
func Fn6309(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var G, i, l, H, c, n, d, o, I, J, K, e, L, N, p, O int32
	var P, Q, R, S, T, U, q, V, W, X, Y, Z, r, s, j, t int32
	var k, u, v, f, g, w, x, y, z, A, h, B, C, D, E, F int32
	var b int32
	_, _, _ = J, S, Z
	G = m.G0
	i = G - 32
	m.G0 = i
	if l2 == 2 {
		goto d
	}
	l = 2
	H = Fn4245(m, 16845258, l2, l, l)
	a = m.M
	if H != 0 {
		goto d
	}
	b = 0
a:
	m.G0 = i + 32
	return b
d:
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	n = 4
	d = *(*int32)(unsafe.Add(a, uint32(l1+n)))
	o = *(*int32)(unsafe.Add(a, uint32(l0+n)))
	if o == 20198044 {
		goto e
	}
	I = Fn2627(m, o, 20198044)
	a = m.M
	if I != 0 {
		goto e
	}
	J = Fn4136(m)
	a = m.M
	e = 0
i:
	if c != 0 {
		goto j
	}
	p = 0
k:
	if c == 20198636 {
		goto f
	}
	if p != 0 {
		goto f
	}
	O = *(*int32)(unsafe.Add(a, uint32(c+4)))
	P = *(*int32)(unsafe.Add(a, uint32(O+12)))
	*(*int32)(unsafe.Add(a, uint32(i))) = P
	Q = 0
	R = *(*int32)(unsafe.Add(a, _consts[12]))
	S = Fn4103(m, R, 16855686, i)
	a = m.M
	b = Q
	goto a
e:
	K = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	e = K
	goto i
j:
	L = *(*int32)(unsafe.Add(a, uint32(c+4)))
	N = *(*int32)(unsafe.Add(a, uint32(L+64)))
	p = base.B2i32(N != 0)
	goto k
f:
	if d != 0 {
		goto l
	}
	q = 0
m:
	if d == 20198636 {
		goto g
	}
	if q != 0 {
		goto g
	}
	V = *(*int32)(unsafe.Add(a, uint32(d+4)))
	W = *(*int32)(unsafe.Add(a, uint32(V+12)))
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = W
	X = 0
	Y = *(*int32)(unsafe.Add(a, _consts[12]))
	Z = Fn4103(m, Y, 16855731, i+16)
	a = m.M
	b = X
	goto a
l:
	T = *(*int32)(unsafe.Add(a, uint32(d+4)))
	U = *(*int32)(unsafe.Add(a, uint32(T+64)))
	q = base.B2i32(U != 0)
	goto m
g:
	r = e + 12
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	if s != 0 {
		goto n
	}
	j = 20198636
o:
	t = *(*int32)(unsafe.Add(a, uint32(e+16)))
	if t != 0 {
		goto p
	}
	k = 20198636
q:
	u = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < u {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = u + 1
r:
	v = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < v {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = v + 1
s:
	f = Fn2574(m, j, k)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(r)))
	if c != 20198636 {
		goto t
	}
	if g == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e+12))) = 0
	w = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < w {
		goto b
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = x
	if x == 0 {
		goto h
	}
b:
	h = *(*int32)(unsafe.Add(a, uint32(e+16)))
	if d != 20198636 {
		goto u
	}
	if h == 0 {
		b = f
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e+16))) = 0
	B = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < B {
		b = f
		goto a
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = C
	if C == 0 {
		goto c
	}
	b = f
	goto a
n:
	j = s
	goto o
p:
	k = t
	goto q
h:
	Fn2144(m, g)
	a = m.M
	goto b
t:
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < y {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = y + 1
v:
	*(*int32)(unsafe.Add(a, uint32(e+12))) = c
	if g == 0 {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < z {
		goto b
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = A
	if A != 0 {
		goto b
	}
	goto h
c:
	Fn2144(m, h)
	a = m.M
	b = f
	goto a
u:
	D = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < D {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = D + 1
w:
	*(*int32)(unsafe.Add(a, uint32(e+16))) = d
	if h == 0 {
		b = f
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < E {
		b = f
		goto a
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = F
	if F != 0 {
		b = f
		goto a
	}
	goto c
	goto c
}
func Fn6331(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var Y, g, r, Z, k, s, aa, w, ab, ac, ad, ae, af, x, y, z int32
	var t, b, ag, h, A, ah, e, ai, u, B, aj, ak, al, am, an, ao int32
	var C, D, E, F, ap, aq, l, n, G, H, f, I, o, J, K, L int32
	var N, O, P, c, ar, p, Q, R, i, as, q, S, T, U, V, j int32
	var v, W, X, d int32
	_ = an
	Y = m.G0
	g = Y - 16
	m.G0 = g
	r = l0 + 24
	Z = *(*int32)(unsafe.Add(a, uint32(r)))
	if Z == 0 {
		goto g
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0+80)))
	s = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if s != 0 {
		goto h
	}
	aa = *(*int32)(unsafe.Add(a, uint32(k+52)))
	w = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	ab = *(*int32)(unsafe.Add(a, uint32(k+20)))
	ac = Fn6333(m, aa, w, r, w+12, ab)
	a = m.M
	x = ac
i:
	y = 0
	if x < y {
		d = y
		goto a
	}
g:
	z = *(*int32)(unsafe.Add(a, uint32(l0+44)))
	if z == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = l1
	t = 0
	b = Fn859(m, z, g+8, 2, t)
	a = m.M
	if b == t {
		d = t
		goto a
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(l0+77))))
	if ag == 0 {
		c = b
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if h == 20198636 {
		c = b
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0+80)))
	ah = m.G0
	e = ah - 16
	m.G0 = e
	ai = *(*int32)(unsafe.Add(a, uint32(h+4)))
	u = *(*int32)(unsafe.Add(a, uint32(A+52)))
	if ai != u {
		goto k
	}
	B = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if B == u {
		goto e
	}
	aj = Fn2627(m, B, u)
	a = m.M
	if aj != 0 {
		goto e
	}
	ak = *(*int32)(unsafe.Add(a, uint32(b+4)))
	al = *(*int32)(unsafe.Add(a, uint32(ak+12)))
	*(*int32)(unsafe.Add(a, uint32(e))) = al
	am = *(*int32)(unsafe.Add(a, _consts[12]))
	an = Fn4103(m, am, 17051574, e)
	a = m.M
	f = -1
c:
	m.G0 = e + 16
	if f < 0 {
		j = b
		goto d
	}
	I = l0 + 20
	o = *(*int32)(unsafe.Add(a, uint32(I)))
	J = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < J {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = J + 1
l:
	*(*int32)(unsafe.Add(a, uint32(I))) = b
	if o == 0 {
		c = b
		goto b
	}
	K = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < K {
		c = b
		goto b
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = L
	if L != 0 {
		c = b
		goto b
	}
	Fn2144(m, o)
	a = m.M
	c = b
b:
	ar = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	if ar != 0 {
		goto m
	}
	d = c
a:
	m.G0 = g + 16
	return d
h:
	ad = *(*int32)(unsafe.Add(a, uint32(k+52)))
	ae = *(*int32)(unsafe.Add(a, uint32(k+24)))
	af = Fn6333(m, ad, s, r, s+16, ae)
	a = m.M
	x = af
	goto i
d:
	v = 0
	W = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < W {
		d = v
		goto a
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = X
	if X != 0 {
		d = v
		goto a
	}
	Fn2144(m, j)
	a = m.M
	d = v
	goto a
j:
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < N {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = N + 1
n:
	O = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < O {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = O + 1
o:
	P = Fn2574(m, l1, l2)
	a = m.M
	if P != 0 {
		c = P
		goto b
	}
	d = 0
	goto a
k:
	aq = *(*int32)(unsafe.Add(a, uint32(A+28)))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = h
	l = 0
	n = Fn873(m, aq, e+8, -2147483646, l)
	a = m.M
	if n != 0 {
		goto p
	}
	f = -1
	goto c
e:
	ao = Fn6308(m, h, 1)
	a = m.M
	if !(0 <= ao) {
		f = -1
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < C {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = C + 1
q:
	D = *(*int32)(unsafe.Add(a, uint32(h+20)))
	E = D + 4
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(E))) = F + 1
	ap = *(*int32)(unsafe.Add(a, uint32(D+12)))
	*(*int32)(unsafe.Add(a, uint32(ap+F<<2))) = b
	f = 0
	goto c
p:
	G = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < G {
		f = l
		goto c
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = H
	if H != 0 {
		f = l
		goto c
	}
	Fn2144(m, n)
	a = m.M
	f = l
	goto c
m:
	p = *(*int32)(unsafe.Add(a, uint32(l0+72)))
	if p == 0 {
		d = c
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < Q {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = Q + 1
r:
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < R {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = R + 1
s:
	i = Fn2574(m, p, c)
	a = m.M
	if i == 0 {
		j = c
		goto d
	}
	as = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	q = Fn862(m, as, i)
	a = m.M
	S = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < S {
		goto f
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = T
	if T != 0 {
		goto f
	}
	Fn2144(m, i)
	a = m.M
f:
	if q == 0 {
		j = c
		goto d
	}
	U = *(*int32)(unsafe.Add(a, uint32(q)))
	if !(U <= 1073741823) {
		d = c
		goto a
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = V
	if V != 0 {
		d = c
		goto a
	}
	Fn2144(m, q)
	a = m.M
	d = c
	goto a
}
func Fn6924(m *base.Module, l0 int32) int32 {
	a := m.M
	var P, e, Q, o, t, f, u, R, S, v, T, w, c, j, k, x int32
	var U, y, g, z, V, W, A, X, Y, p, Z, aa, ab, B, q, C int32
	var h, ac, i, D, E, r, F, G, H, s, ad, b, l, ae, af, ag int32
	var d, n, I, J, K, L, N, O int32
	_ = aa
	P = m.G0
	e = P - 32
	m.G0 = e
	Q = *(*int32)(unsafe.Add(a, _consts[124]))
	if Q == 0 {
		goto l
	}
	o = 0
	*(*int32)(unsafe.Add(a, _consts[124])) = o
	t = *(*int32)(unsafe.Add(a, uint32(l0+56)))
	if t == o {
		c = o
		goto c
	}
	f = t
m:
	u = int32(*(*int8)(unsafe.Add(a, uint32(f+38))))
	if 2 < u {
		goto h
	}
	if u != 1 {
		goto n
	}
	c = f
c:
	j = 20244232
	k = 1
o:
	x = j + -4
	U = *(*int32)(unsafe.Add(a, uint32(x)))
	if U == 0 {
		goto a
	}
	y = 0
	*(*int32)(unsafe.Add(a, uint32(x))) = y
	g = *(*int32)(unsafe.Add(a, uint32(j)))
	if g == y {
		goto d
	}
	if g == 20198636 {
		goto d
	}
	z = *(*int32)(unsafe.Add(a, _consts[125]))
	if z == 0 {
		goto i
	}
	V = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if V != 20189268 {
		goto i
	}
	W = Fn2162(m, g, z, 2)
	a = m.M
	if W == 1 {
		goto d
	}
i:
	A = *(*int32)(unsafe.Add(a, _consts[126]))
	if A == 0 {
		goto e
	}
	X = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if X != 20189268 {
		goto e
	}
	Y = Fn2162(m, g, A, 2)
	a = m.M
	if Y != 1 {
		goto e
	}
d:
	*(*int32)(unsafe.Add(a, uint32(e))) = k
	p = 0
	Z = *(*int32)(unsafe.Add(a, _consts[127]))
	aa = Fn4103(m, Z, 16879538, e)
	a = m.M
	ab = m.G0
	B = 16
	q = ab - B
	m.G0 = q
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = p
	Fn4120(m, 16868471, p, p)
	a = m.M
	m.G0 = q + B
a:
	N = k + 1
	if N != 65 {
		j = j + 8
		k = N
		goto o
	}
l:
	O = 0
p:
	m.G0 = e + 32
	return O
f:
	*(*int32)(unsafe.Add(a, _consts[124])) = 1
	O = -1
	goto p
q:
	c = 0
	goto c
h:
	w = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if w != 0 {
		f = w
		goto m
	}
	goto q
n:
	R = *(*int32)(unsafe.Add(a, uint32(f+28)))
	S = *(*int32)(unsafe.Add(a, uint32(f)))
	v = S & -2
	T = *(*int32)(unsafe.Add(a, uint32(v+120)))
	if uint32(R) < uint32(v+T<<1+128) {
		goto h
	}
	c = f
	goto c
e:
	if c != 0 {
		goto r
	}
	r = 20198636
j:
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = r
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = k
	F = 17037604
	G = 16
	H = e + G
	s = 0
	ad = m.G0
	b = ad - G
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = F
	l = Fn4648(m, F, s)
	a = m.M
	if l < s {
		d = s
		goto g
	}
	if l != 0 {
		goto s
	}
	d = 20198636
g:
	m.G0 = b + 16
	if d == 0 {
		goto f
	}
	n = Fn860(m, l0, g, d, 0)
	a = m.M
	I = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < I {
		goto k
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = J
	if J != 0 {
		goto k
	}
	Fn2144(m, d)
	a = m.M
k:
	if n == 0 {
		goto f
	}
	K = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < K {
		goto a
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = L
	if L != 0 {
		goto a
	}
	Fn2144(m, n)
	a = m.M
	goto a
r:
	C = *(*int32)(unsafe.Add(a, uint32(c+24)))
	if C != 0 {
		r = C
		goto j
	}
	h = Fn4125(m)
	a = m.M
	ac = *(*int32)(unsafe.Add(a, uint32(c)))
	i = Fn1401(m, ac&-2)
	a = m.M
	if i != 0 {
		goto t
	}
	if h == 0 {
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < D {
		goto b
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = E
	if E != 0 {
		goto b
	}
	Fn2144(m, h)
	a = m.M
u:
	if i == 0 {
		goto f
	}
	r = i
	goto j
b:
	goto u
t:
	Fn4105(m, h)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c+24))) = i
	*(*int32)(unsafe.Add(a, uint32(i+12))) = c
	goto b
s:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ae
	if l == 1 {
		af = Fn4649(m, b+8, b+4)
		a = m.M
		d = af
		goto g
	}
	ag = Fn4650(m, b+8, b+4, 0, l)
	a = m.M
	d = ag
	goto g
}
func Fn6965(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aq, b, ar, D, as, at, au, t, av, E, aw, ax, F, G, H, ay int32
	var I, az, aA, aB, p, J, K, L, N, u, g, O, P, Q, R, v int32
	var h, S, T, U, V, w, i, W, X, Y, Z, x, c, d, j, e int32
	var aa, f, aC, ab, aD, aE, q, k, r, s, aF, ac, aG, aH, y, ad int32
	var aI, ae, aJ, l, aK, aL, n, z, aM, aN, aO, af, aP, aQ, ag, ah int32
	var aR, aS, A, ai, aj, ak, al, aT, am, aU, B, o, aV, an, ao, ap int32
	var C int32
	aq = m.G0
	b = aq - 48
	m.G0 = b
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(l0+13))))
	D = 8
	as = int32(*(*uint8)(unsafe.Add(a, uint32(l0+14))))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ar<<(uint(D)%32) | as
	at = int32(*(*uint8)(unsafe.Add(a, uint32(l0+15))))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = at
	au = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	t = 16
	av = int32(*(*uint8)(unsafe.Add(a, uint32(l0+t))))
	E = au*l2 + av
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = E
	aw = *(*int32)(unsafe.Add(a, uint32(l1+t)))
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(l0+19))))
	F = aw*l2 + ax
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l0+18))))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l0+17))))
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(l0+21))))
	I = 20
	az = int32(*(*uint8)(unsafe.Add(a, uint32(l0+I))))
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(l0+22))))
	aB = *(*int32)(unsafe.Add(a, uint32(l1+I)))
	p = ay<<(uint(D)%32) | az<<(uint(t)%32) | aA + aB*l2
	if uint32(p) < 1000000 {
		u = p
		g = F
		goto i
	}
	J = 1000000
	K = base.I32_div_s(p, J)
	L = K*-1000000 + p
	N = L >> 31
	u = N&J + L
	g = K + F + N
i:
	if uint32(g) < 60 {
		v = g
		h = G
		goto j
	}
	O = 60
	P = base.I32_div_s(g, O)
	Q = P*-60 + g
	R = Q >> 31
	v = R&O + Q
	h = P + G + R
j:
	if uint32(h) < 60 {
		w = h
		i = H
		goto k
	}
	S = 60
	T = base.I32_div_s(h, S)
	U = T*-60 + h
	V = U >> 31
	w = V&S + U
	i = T + H + V
k:
	if uint32(i) < 24 {
		x = i
		goto l
	}
	W = 24
	X = base.I32_div_s(i, W)
	Y = X*-24 + i
	Z = Y >> 31
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = X + E + Z
	x = Z&W + Y
l:
	c = b + 44
	d = b + 40
	j = b + 36
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	aa = e & 3
	f = *(*int32)(unsafe.Add(a, uint32(d)))
	if f != 2 {
		goto c
	}
	if aa != 0 {
		goto c
	}
	aC = base.I32_rem_u_s(e, int32(400))
	ab = 29
	aD = base.I32_rem_u_s(e, int32(100))
	if aD != 0 {
		q = ab
		goto d
	}
	if aC == 0 {
		q = ab
		goto d
	}
c:
	aE = *(*int32)(unsafe.Add(a, uint32(f<<2)+uint32(_consts[128])))
	q = aE
d:
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	if k < 1 {
		goto m
	}
	if k <= q {
		goto a
	}
m:
	if k != 0 {
		goto n
	}
	r = f + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = r
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	if r < 1 {
		goto o
	}
	if r != 2 {
		goto e
	}
	if s&3 != 0 {
		goto e
	}
	aF = base.I32_rem_u_s(s, int32(400))
	ac = 29
	aG = base.I32_rem_u_s(s, int32(100))
	if aG != 0 {
		y = ac
		goto f
	}
	if aF == 0 {
		y = ac
		goto f
	}
e:
	aH = *(*int32)(unsafe.Add(a, uint32(r<<2)+uint32(_consts[128])))
	y = aH
f:
	*(*int32)(unsafe.Add(a, uint32(j))) = y
a:
	aP = *(*int32)(unsafe.Add(a, uint32(c)))
	if uint32(aP+-1) < 9999 {
		ag = 0
		goto p
	}
q:
	aQ = *(*int32)(unsafe.Add(a, _consts[20]))
	Fn4116(m, aQ, 16929912)
	a = m.M
	ag = -1
p:
	ah = ag
r:
	if ah < 0 {
		C = 0
		goto g
	}
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(l0+12))))
	if aR != 0 {
		goto s
	}
	A = 20198636
t:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+36))
	aj = *(*int32)(unsafe.Add(a, uint32(b)+40))
	ak = *(*int32)(unsafe.Add(a, uint32(b)+44))
	al = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if al != 20477916 {
		goto u
	}
	aT = Fn6954(m, ak, aj, ai, x, w, v, u, A, 0, 20477916)
	a = m.M
	C = aT
g:
	m.G0 = b + 48
	return C
o:
	*(*int32)(unsafe.Add(a, uint32(c))) = s + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = 12
	*(*int32)(unsafe.Add(a, uint32(j))) = 31
	goto a
n:
	if k != q+1 {
		goto v
	}
	ad = 1
	*(*int32)(unsafe.Add(a, uint32(d))) = f + ad
	*(*int32)(unsafe.Add(a, uint32(j))) = ad
	aI = *(*int32)(unsafe.Add(a, uint32(d)))
	if aI < 13 {
		goto a
	}
	ae = 1
	*(*int32)(unsafe.Add(a, uint32(d))) = ae
	aJ = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = aJ + ae
	goto a
v:
	l = *(*int32)(unsafe.Add(a, uint32(f<<2)+uint32(_consts[129])))
	if f < 3 {
		n = l
		goto b
	}
	if aa != 0 {
		n = l
		goto b
	}
	aK = base.I32_rem_u_s(e, int32(100))
	if aK == 0 {
		goto w
	}
	n = l + 1
b:
	z = e + -1
	aM = base.I32_div_s(z, int32(4))
	aN = base.I32_div_s(z, int32(-100))
	aO = base.I32_div_s(z, int32(400))
	af = e*365 + aM + aN + aO + k + n
	if uint32(af+-3652425) < 4291315237 {
		goto q
	}
	Fn6972(m, af+-365, c, d, j)
	a = m.M
	ah = 0
	goto r
w:
	aL = base.I32_rem_u_s(e, int32(400))
	if aL != 0 {
		n = l
		goto b
	}
	n = l + 1
	goto b
s:
	aS = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	A = aS
	goto t
u:
	*(*int32)(unsafe.Add(a, uint32(b+28))) = A
	*(*int32)(unsafe.Add(a, uint32(b+24))) = u
	*(*int32)(unsafe.Add(a, uint32(b+20))) = v
	am = 16
	*(*int32)(unsafe.Add(a, uint32(b+am))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aj
	*(*int32)(unsafe.Add(a, uint32(b))) = ak
	aU = m.G0
	B = aU - am
	m.G0 = B
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = b
	o = Fn4651(m, 16984605, b)
	a = m.M
	if o != 0 {
		goto x
	}
	ap = 0
y:
	m.G0 = B + 16
	C = ap
	goto g
x:
	aV = Fn861(m, al, o, 0)
	a = m.M
	an = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < an {
		goto h
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ao
	if ao != 0 {
		goto h
	}
	Fn2144(m, o)
	a = m.M
h:
	ap = aV
	goto y
}
func Fn6993(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, H, n, o, I, J, K, p, L, aw, N, q, r, s, O, t int32
	var u, P, Q, R, v, S, ax, T, w, x, y, b, e, U, V, z int32
	var ay, f, W, az, X, Y, Z, aA, aa, aB, aC, aD, aE, aF, k, ab int32
	var ac, ad, ae, af, ag, A, ah, B, C, ai, aj, ak, D, al, aG, am int32
	var E, F, aH, aI, aJ, h, i, j, an, ao, ap, c, aq, ar, G, as int32
	var at, d, au, av, g int32
	_ = aF
	l = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if l == 20474960 {
		goto o
	}
	H = 20474960
	n = *(*int32)(unsafe.Add(a, uint32(l+172)))
	if n != 0 {
		goto p
	}
	o = l
q:
	if o != H {
		goto r
	}
	r = 1
h:
	if r == 0 {
		goto c
	}
o:
	s = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if s == 20474960 {
		goto s
	}
	O = 20474960
	t = *(*int32)(unsafe.Add(a, uint32(s+172)))
	if t != 0 {
		goto t
	}
	u = s
u:
	if u != O {
		goto v
	}
	x = 1
i:
	if x == 0 {
		goto w
	}
s:
	y = 0
	b = Fn6983(m, l0)
	a = m.M
	if b == y {
		g = y
		goto b
	}
	e = Fn6983(m, l1)
	a = m.M
	if e != 0 {
		goto x
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < U {
		g = y
		goto b
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = V
	z = 0
	if V == z {
		af = b
		ag = z
		goto j
	}
	g = z
b:
	return g
c:
	au = 20199428
	av = *(*int32)(unsafe.Add(a, _consts[19]))
	if 1073741823 < av {
		g = au
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[19])) = av + 1
	g = au
	goto b
d:
	r = q
	goto h
p:
	J = 0
	K = *(*int32)(unsafe.Add(a, uint32(n+8)))
	if K < 1 {
		q = J
		goto d
	}
	p = n + 16
	L = K
y:
	aw = *(*int32)(unsafe.Add(a, uint32(p)))
	if aw == H {
		goto z
	}
	N = L + -1
	if N == 0 {
		q = J
		goto d
	}
	p = p + 4
	L = N
	goto y
A:
	q = 0
	goto d
r:
	I = *(*int32)(unsafe.Add(a, uint32(o+128)))
	if I != 0 {
		o = I
		goto q
	}
	goto A
z:
	r = 1
	goto h
a:
	if d != 20199428 {
		g = d
		goto b
	}
	goto c
w:
	A = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if A == 20182860 {
		goto B
	}
	ah = 20182860
	B = *(*int32)(unsafe.Add(a, uint32(A+172)))
	if B != 0 {
		goto C
	}
	C = A
D:
	if C != ah {
		goto E
	}
	F = 1
k:
	if F == 0 {
		goto F
	}
B:
	aH = Fn6984(m, l0, l1, 1)
	a = m.M
	d = aH
	goto a
e:
	x = w
	goto i
t:
	Q = 0
	R = *(*int32)(unsafe.Add(a, uint32(t+8)))
	if R < 1 {
		w = Q
		goto e
	}
	v = t + 16
	S = R
G:
	ax = *(*int32)(unsafe.Add(a, uint32(v)))
	if ax == O {
		goto H
	}
	T = S + -1
	if T == 0 {
		w = Q
		goto e
	}
	v = v + 4
	S = T
	goto G
I:
	w = 0
	goto e
v:
	P = *(*int32)(unsafe.Add(a, uint32(u+128)))
	if P != 0 {
		u = P
		goto u
	}
	goto I
H:
	x = 1
	goto i
j:
	Fn2144(m, af)
	a = m.M
	d = ag
	goto a
x:
	ay = m.G0
	f = ay - 16
	m.G0 = f
	W = Fn524(m, b, e, 120)
	a = m.M
	if W != 20199428 {
		k = W
		goto J
	}
	az = 0
	X = *(*int32)(unsafe.Add(a, _consts[19]))
	if 1073741823 < X {
		goto l
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, _consts[19])) = Y
	if Y != 0 {
		goto l
	}
	Fn2144(m, 20199428)
	a = m.M
l:
	Z = 4
	aA = *(*int32)(unsafe.Add(a, uint32(e+Z)))
	aa = 12
	aB = *(*int32)(unsafe.Add(a, uint32(aA+aa)))
	aC = *(*int32)(unsafe.Add(a, uint32(b+Z)))
	aD = *(*int32)(unsafe.Add(a, uint32(aC+aa)))
	*(*int32)(unsafe.Add(a, uint32(f))) = 17003707
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = aD
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = aB
	aE = *(*int32)(unsafe.Add(a, _consts[12]))
	aF = Fn4103(m, aE, 17045799, f)
	a = m.M
	k = az
J:
	m.G0 = f + 16
	ab = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < ab {
		goto m
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = ac
	if ac != 0 {
		goto m
	}
	Fn2144(m, b)
	a = m.M
m:
	ad = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ad {
		d = k
		goto a
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ae
	if ae != 0 {
		d = k
		goto a
	}
	af = e
	ag = k
	goto j
F:
	aI = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(aI+87))))
	if aJ&1 == 0 {
		goto c
	}
	h = Fn6983(m, l0)
	a = m.M
	if h != 0 {
		goto K
	}
	return 0
f:
	F = E
	goto k
C:
	aj = 0
	ak = *(*int32)(unsafe.Add(a, uint32(B+8)))
	if ak < 1 {
		E = aj
		goto f
	}
	D = B + 16
	al = ak
L:
	aG = *(*int32)(unsafe.Add(a, uint32(D)))
	if aG == ah {
		goto M
	}
	am = al + -1
	if am == 0 {
		E = aj
		goto f
	}
	D = D + 4
	al = am
	goto L
N:
	E = 0
	goto f
E:
	ai = *(*int32)(unsafe.Add(a, uint32(C+128)))
	if ai != 0 {
		C = ai
		goto D
	}
	goto N
M:
	F = 1
	goto k
K:
	i = Fn1709(m, h, l1)
	a = m.M
	if i != 0 {
		goto O
	}
	c = 0
g:
	aq = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aq {
		goto n
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ar
	if ar != 0 {
		goto n
	}
	Fn2144(m, h)
	a = m.M
n:
	if c != 0 {
		goto P
	}
	return 0
O:
	j = *(*int32)(unsafe.Add(a, uint32(i+16)))
	an = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < an {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = an + 1
Q:
	ao = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ao {
		c = j
		goto g
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ap
	if ap != 0 {
		c = j
		goto g
	}
	Fn2144(m, i)
	a = m.M
	c = j
	goto g
P:
	G = Fn6980(m, c, 20474960)
	a = m.M
	as = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < as {
		d = G
		goto a
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = at
	if at != 0 {
		d = G
		goto a
	}
	Fn2144(m, c)
	a = m.M
	d = G
	goto a
}
func Fn7078(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int32, l4 int32) int32 {
	a := m.M
	var as, b, at, K, L, t, au, u, v, w, N, B, C, D, av, aw int32
	var i, O, ax, ay, j, E, P, az, aA, Q, aB, R, aC, S, aD, c int32
	var aE, x, T, aF, aG, aH, aI, U, k, V, aJ, aK, l, F, W, aL int32
	var aM, aN, d, aO, y, X, aP, aQ, aR, aS, Y, n, Z, aT, aU, o int32
	var G, aa, aV, aW, g, aX, ab, aY, H, p, ac, q, r, aZ, ad, ae int32
	var af, I, a0, e, f, ag, ah, ai, aj, s, h int32
	var ak, al, J, am, an, a1, a2, a3, ao, z, ap, aq, a4, a5, a6, ar int64
	var A int64
	_, _, _ = aw, aG, aQ
	as = m.G0
	b = as - 96
	m.G0 = b
	at = m.T0[l1].(func(*base.Module, int64, int32) int32)(m, l2, b+48)
	a = m.M
	if at == 0 {
		goto m
	}
	h = 0
a:
	m.G0 = b + 96
	return h
m:
	K = *(*int32)(unsafe.Add(a, uint32(b)+48))
	L = 59
	if K < L {
		goto n
	}
	t = L
o:
	au = *(*int32)(unsafe.Add(a, uint32(b)+64))
	u = au + 1
	v = *(*int32)(unsafe.Add(a, uint32(b)+68))
	w = v + 1900
	N = 0
	B = *(*int32)(unsafe.Add(a, uint32(b)+52))
	C = *(*int32)(unsafe.Add(a, uint32(b)+56))
	D = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if l1 != 3517 {
		g = N
		goto b
	}
	if l4 != 20198636 {
		g = N
		goto b
	}
	if 4294957296 < uint32(v+-8100) {
		goto p
	}
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = 42945377992705
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = w
	av = *(*int32)(unsafe.Add(a, _consts[2]))
	aw = Fn4103(m, av, 16956848, b+32)
	a = m.M
q:
	Q = 0
	aB = *(*int32)(unsafe.Add(a, _consts[0]))
	R = *(*int32)(unsafe.Add(a, uint32(aB+88)))
	if R == Q {
		S = Q
		goto r
	}
	aC = *(*int32)(unsafe.Add(a, uint32(R+4)))
	S = aC
r:
	if S == 0 {
		goto s
	}
	h = 0
	goto a
n:
	t = K
	goto o
b:
	if l0 != 20477916 {
		goto t
	}
	aX = Fn6954(m, w, u, D, C, B, t, l3, l4, g, 20477916)
	a = m.M
	h = aX
	goto a
h:
	am = l2 + 62135596800
	aD = m.G0
	c = aD - 64
	m.G0 = c
	an = -1
	aE = Fn4894(m, am+-62135683200, c+16)
	a = m.M
	if aE != 0 {
		z = an
		goto i
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)+36))
	T = x + 1900
	if 4294957296 < uint32(x+-8100) {
		goto u
	}
	*(*int64)(unsafe.Add(a, uint32(c))) = 42945377992705
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = T
	aF = *(*int32)(unsafe.Add(a, _consts[2]))
	aG = Fn4103(m, aF, 16956848, c)
	a = m.M
	z = an
i:
	m.G0 = c + 64
	if z != -1 {
		goto v
	}
	h = 0
	goto a
p:
	i = *(*int32)(unsafe.Add(a, uint32(u<<2)+uint32(_consts[129])))
	if u < 3 {
		j = i
		goto c
	}
	if v&3 != 0 {
		j = i
		goto c
	}
	O = w & 65535
	ax = base.I32_rem_u_s(O, int32(100))
	if ax == 0 {
		goto w
	}
	j = i + 1
c:
	E = v + 1899
	P = E & 65535
	az = base.I32_div_u_s(P, int32(100))
	aA = base.I32_div_u_s(P, int32(400))
	ak = 60
	al = ((base.I64_extend_i32_s(D+E*365+int32(uint32(E)>>2)-az+aA+j)*24+base.I64_extend_i32_s(C))*ak+base.I64_extend_i32_s(B))*ak + base.I64_extend_i32_s(t)
	if al != -1 {
		J = al
		goto h
	}
	goto q
w:
	ay = base.I32_rem_u_s(O, int32(400))
	if ay != 0 {
		j = i
		goto c
	}
	j = i + 1
	goto c
s:
	J = -1
	goto h
v:
	ap = J - z
	if 86399 < ap {
		g = 0
		goto b
	}
	aN = m.G0
	d = aN - 64
	m.G0 = d
	aq = -1
	aO = Fn4894(m, am+ap+-62135683200, d+16)
	a = m.M
	if aO != 0 {
		A = aq
		goto j
	}
	y = *(*int32)(unsafe.Add(a, uint32(d)+36))
	X = y + 1900
	if 4294957296 < uint32(y+-8100) {
		goto x
	}
	*(*int64)(unsafe.Add(a, uint32(d))) = 42945377992705
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = X
	aP = *(*int32)(unsafe.Add(a, _consts[2]))
	aQ = Fn4103(m, aP, 16956848, d)
	a = m.M
	A = aq
j:
	m.G0 = d + 64
	if A != -1 {
		goto y
	}
	h = 0
	goto a
u:
	a1 = int64(*(*int32)(unsafe.Add(a, uint32(c)+16)))
	a2 = int64(*(*int32)(unsafe.Add(a, uint32(c)+20)))
	a3 = int64(*(*int32)(unsafe.Add(a, uint32(c)+24)))
	aH = *(*int32)(unsafe.Add(a, uint32(c)+28))
	aI = *(*int32)(unsafe.Add(a, uint32(c)+32))
	U = aI + 1
	k = *(*int32)(unsafe.Add(a, uint32(U<<2)+uint32(_consts[129])))
	if U < 3 {
		l = k
		goto d
	}
	if x&3 != 0 {
		l = k
		goto d
	}
	V = T & 65535
	aJ = base.I32_rem_u_s(V, int32(100))
	if aJ == 0 {
		goto z
	}
	l = k + 1
d:
	F = x + 1899
	W = F & 65535
	aL = base.I32_div_u_s(W, int32(100))
	aM = base.I32_div_u_s(W, int32(400))
	ao = 60
	z = ((base.I64_extend_i32_s(F*365+aH+int32(uint32(F)>>2)-aL+aM+l)*24+a3)*ao+a2)*ao + a1
	goto i
z:
	aK = base.I32_rem_u_s(V, int32(400))
	if aK != 0 {
		l = k
		goto d
	}
	l = k + 1
	goto d
y:
	g = base.B2i32(A == J)
	goto b
x:
	a4 = int64(*(*int32)(unsafe.Add(a, uint32(d)+16)))
	a5 = int64(*(*int32)(unsafe.Add(a, uint32(d)+20)))
	a6 = int64(*(*int32)(unsafe.Add(a, uint32(d)+24)))
	aR = *(*int32)(unsafe.Add(a, uint32(d)+28))
	aS = *(*int32)(unsafe.Add(a, uint32(d)+32))
	Y = aS + 1
	n = *(*int32)(unsafe.Add(a, uint32(Y<<2)+uint32(_consts[129])))
	if Y < 3 {
		o = n
		goto e
	}
	if y&3 != 0 {
		o = n
		goto e
	}
	Z = X & 65535
	aT = base.I32_rem_u_s(Z, int32(100))
	if aT == 0 {
		goto A
	}
	o = n + 1
e:
	G = y + 1899
	aa = G & 65535
	aV = base.I32_div_u_s(aa, int32(100))
	aW = base.I32_div_u_s(aa, int32(400))
	ar = 60
	A = ((base.I64_extend_i32_s(G*365+aR+int32(uint32(G)>>2)-aV+aW+o)*24+a6)*ar+a5)*ar + a4
	goto j
A:
	aU = base.I32_rem_u_s(Z, int32(400))
	if aU != 0 {
		o = n
		goto e
	}
	o = n + 1
	goto e
t:
	*(*int32)(unsafe.Add(a, uint32(b+28))) = l4
	*(*int32)(unsafe.Add(a, uint32(b+24))) = l3
	*(*int32)(unsafe.Add(a, uint32(b+20))) = t
	ab = 16
	*(*int32)(unsafe.Add(a, uint32(b+ab))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(b))) = w
	aY = m.G0
	H = aY - ab
	m.G0 = H
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = b
	p = Fn4651(m, 16984605, b)
	a = m.M
	if p != 0 {
		goto B
	}
	s = 0
f:
	m.G0 = H + 16
	h = s
	goto a
B:
	if g != 0 {
		goto C
	}
	I = 0
D:
	a0 = Fn861(m, l0, p, I)
	a = m.M
	e = I
	f = a0
g:
	ag = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ag {
		goto k
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ah
	if ah != 0 {
		goto k
	}
	Fn2144(m, p)
	a = m.M
k:
	if e == 0 {
		s = f
		goto f
	}
	ai = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ai {
		s = f
		goto f
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aj
	if aj != 0 {
		s = f
		goto f
	}
	Fn2144(m, e)
	a = m.M
	s = f
	goto f
C:
	ac = 0
	q = Fn1776(m)
	a = m.M
	if q == 0 {
		e = 0
		f = ac
		goto g
	}
	r = Fn1648(m, g)
	a = m.M
	if r == 0 {
		e = q
		f = ac
		goto g
	}
	aZ = Fn1870(m, q, 16945246, r)
	a = m.M
	ad = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ad {
		goto l
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ae
	if ae != 0 {
		goto l
	}
	Fn2144(m, r)
	a = m.M
l:
	af = 0
	if aZ < af {
		e = q
		f = af
		goto g
	}
	I = q
	goto D
}
func Fn7084(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var az, b, aA, r, i, K, h, L, N, s, O, t, u, P, Q, R int32
	var v, S, aB, T, w, x, y, aC, aD, aE, d, aF, aG, aH, U, aI int32
	var j, V, W, z, X, A, B, Y, Z, aa, C, ab, aJ, ac, D, E int32
	var F, aK, aL, aM, e, aN, aO, aP, ad, aQ, c, ae, aR, aS, q, af int32
	var aT, ag, ah, aU, ai, aV, G, aW, aX, aj, H, ak, al, am, an, ao int32
	var ap, aY, aq, aZ, I, k, ar, l, n, a0, as, at, au, J, a1, f int32
	var g, av, aw, ax, ay, o, p int32
	_, _ = aI, aQ
	az = m.G0
	b = az - 48
	m.G0 = b
	if l3 == 0 {
		goto n
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l3+8)))
	r = aA + l2
f:
	i = 0
	K = Fn4244(m, l1, l2, i, l3, 20478312, 2, 3, i, i, b+36)
	a = m.M
	if K == i {
		p = i
		goto a
	}
	h = K
	L = r
o:
	N = *(*int32)(unsafe.Add(a, uint32(h)))
	s = *(*int32)(unsafe.Add(a, uint32(N+4)))
	if s == 20475824 {
		j = N
		goto g
	}
	O = 20475824
	t = *(*int32)(unsafe.Add(a, uint32(s+172)))
	if t != 0 {
		goto p
	}
	u = s
q:
	if u != O {
		goto r
	}
	x = 1
h:
	y = *(*int32)(unsafe.Add(a, uint32(h)))
	if x != 0 {
		j = y
		goto g
	}
	aC = 0
	aD = *(*int32)(unsafe.Add(a, _consts[130]))
	aE = m.G0
	d = aE - 16
	m.G0 = d
	aF = *(*int32)(unsafe.Add(a, _consts[12]))
	if y != 20198636 {
		goto s
	}
	U = 16920033
t:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = U
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aD
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 17048150
	*(*int32)(unsafe.Add(a, uint32(d))) = 16920695
	aI = Fn4103(m, aF, 16847981, d)
	a = m.M
	m.G0 = d + 16
	p = aC
a:
	m.G0 = b + 48
	return p
n:
	if l1 == 0 {
		r = l2
		goto f
	}
	if l2&-2 != 2 {
		r = l2
		goto f
	}
	h = l1
	L = l2
	goto o
g:
	V = 4
	W = *(*int32)(unsafe.Add(a, uint32(h+V)))
	z = *(*int32)(unsafe.Add(a, uint32(W+V)))
	if z == 20476700 {
		c = W
		goto i
	}
	X = 20476700
	A = *(*int32)(unsafe.Add(a, uint32(z+172)))
	if A != 0 {
		goto u
	}
	B = z
v:
	if B != X {
		goto w
	}
	E = 1
j:
	F = *(*int32)(unsafe.Add(a, uint32(h+4)))
	if E != 0 {
		c = F
		goto i
	}
	aK = 0
	aL = *(*int32)(unsafe.Add(a, _consts[131]))
	aM = m.G0
	e = aM - 16
	m.G0 = e
	aN = *(*int32)(unsafe.Add(a, _consts[12]))
	if F != 20198636 {
		goto x
	}
	ad = 16920033
y:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = ad
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = aL
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 17048269
	*(*int32)(unsafe.Add(a, uint32(e))) = 16920695
	aQ = Fn4103(m, aN, 16847981, e)
	a = m.M
	m.G0 = e + 16
	p = aK
	goto a
c:
	x = w
	goto h
p:
	Q = 0
	R = *(*int32)(unsafe.Add(a, uint32(t+8)))
	if R < 1 {
		w = Q
		goto c
	}
	v = t + 16
	S = R
z:
	aB = *(*int32)(unsafe.Add(a, uint32(v)))
	if aB == O {
		goto A
	}
	T = S + -1
	if T == 0 {
		w = Q
		goto c
	}
	v = v + 4
	S = T
	goto z
B:
	w = 0
	goto c
r:
	P = *(*int32)(unsafe.Add(a, uint32(u+128)))
	if P != 0 {
		u = P
		goto q
	}
	goto B
A:
	x = 1
	goto h
s:
	aG = *(*int32)(unsafe.Add(a, uint32(y+4)))
	aH = *(*int32)(unsafe.Add(a, uint32(aG+12)))
	U = aH
	goto t
i:
	if L == 2 {
		goto C
	}
	ae = *(*int32)(unsafe.Add(a, uint32(h+8)))
	if ae != 0 {
		q = ae
		goto k
	}
C:
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(c+12))))
	if aR != 0 {
		goto D
	}
	q = 20198636
k:
	af = 13
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(j+af))))
	ag = 8
	ah = 14
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(j+ah))))
	ai = aT<<(uint(ag)%32) | aU
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(c+17))))
	G = 16
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(c+G))))
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(c+18))))
	aj = aV<<(uint(ag)%32) | aW<<(uint(G)%32) | aX
	H = int32(*(*uint8)(unsafe.Add(a, uint32(c+19))))
	ak = 15
	al = int32(*(*uint8)(unsafe.Add(a, uint32(c+ak))))
	am = int32(*(*uint8)(unsafe.Add(a, uint32(c+ah))))
	an = int32(*(*uint8)(unsafe.Add(a, uint32(c+af))))
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(j+G))))
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(j+ak))))
	if l0 != 20477916 {
		goto E
	}
	aY = Fn6954(m, ai, ap, ao, an, am, al, aj, q, H, 20477916)
	a = m.M
	p = aY
	goto a
d:
	E = D
	goto j
u:
	Z = 0
	aa = *(*int32)(unsafe.Add(a, uint32(A+8)))
	if aa < 1 {
		D = Z
		goto d
	}
	C = A + 16
	ab = aa
F:
	aJ = *(*int32)(unsafe.Add(a, uint32(C)))
	if aJ == X {
		goto G
	}
	ac = ab + -1
	if ac == 0 {
		D = Z
		goto d
	}
	C = C + 4
	ab = ac
	goto F
H:
	D = 0
	goto d
w:
	Y = *(*int32)(unsafe.Add(a, uint32(B+128)))
	if Y != 0 {
		B = Y
		goto v
	}
	goto H
G:
	E = 1
	goto j
x:
	aO = *(*int32)(unsafe.Add(a, uint32(F+4)))
	aP = *(*int32)(unsafe.Add(a, uint32(aO+12)))
	ad = aP
	goto y
D:
	aS = *(*int32)(unsafe.Add(a, uint32(c+20)))
	q = aS
	goto k
E:
	*(*int32)(unsafe.Add(a, uint32(b+28))) = q
	*(*int32)(unsafe.Add(a, uint32(b+24))) = aj
	*(*int32)(unsafe.Add(a, uint32(b+20))) = al
	aq = 16
	*(*int32)(unsafe.Add(a, uint32(b+aq))) = am
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = an
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ap
	*(*int32)(unsafe.Add(a, uint32(b))) = ai
	aZ = m.G0
	I = aZ - aq
	m.G0 = I
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = b
	k = Fn4651(m, 16984605, b)
	a = m.M
	if k != 0 {
		goto I
	}
	o = 0
b:
	m.G0 = I + 16
	p = o
	goto a
I:
	if H != 0 {
		goto J
	}
	J = 0
K:
	a1 = Fn861(m, l0, k, J)
	a = m.M
	f = J
	g = a1
e:
	av = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < av {
		goto l
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aw
	if aw != 0 {
		goto l
	}
	Fn2144(m, k)
	a = m.M
l:
	if f == 0 {
		o = g
		goto b
	}
	ax = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ax {
		o = g
		goto b
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ay
	if ay != 0 {
		o = g
		goto b
	}
	Fn2144(m, f)
	a = m.M
	o = g
	goto b
J:
	ar = 0
	l = Fn1776(m)
	a = m.M
	if l == 0 {
		f = 0
		g = ar
		goto e
	}
	n = Fn1648(m, H)
	a = m.M
	if n == 0 {
		f = l
		g = ar
		goto e
	}
	a0 = Fn1870(m, l, 16945246, n)
	a = m.M
	as = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < as {
		goto m
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = at
	if at != 0 {
		goto m
	}
	Fn2144(m, n)
	a = m.M
m:
	au = 0
	if a0 < au {
		f = l
		g = au
		goto e
	}
	J = l
	goto K
}
func Fn7319(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var ao, h, f, F, G, ap, g, s, aq, ar, as, at, au, av, aw, t int32
	var ax, l, u, H, I, J, K, ay, v, az, aA, aB, n, o, aC, aD int32
	var i, aE, L, p, w, N, O, x, q, y, j, z, P, b, aF, k int32
	var aG, aH, Q, R, e, S, aI, T, A, aJ, U, V, W, X, aK, Y int32
	var aL, Z, B, aa, ab, C, D, aM, ac, ad, ae, af, aN, aO, ag, ah int32
	var ai, aj, c int32
	var aP, d, ak, al, E, am, aQ, an, r int64
	_, _, _ = aA, aE, aO
	ao = m.G0
	h = ao - 16
	m.G0 = h
	if l2 == 0 {
		goto e
	}
	if 1 < uint32(l3) {
		goto e
	}
	if l4 == 0 {
		G = l2
		goto h
	}
e:
	f = 0
	F = Fn4244(m, l2, l3, f, l4, 20484008, f, 1, f, f, h+12)
	a = m.M
	if F == f {
		c = f
		goto a
	}
	G = F
h:
	if 1 <= l3 {
		goto i
	}
	g = 20198636
j:
	s = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if -1 < s {
		goto k
	}
	aq = 0
	ar = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4116(m, ar, 16925711)
	a = m.M
	c = aq
a:
	m.G0 = h + 16
	return c
i:
	ap = *(*int32)(unsafe.Add(a, uint32(G)))
	g = ap
	goto j
k:
	as = int32(*(*uint8)(unsafe.Add(a, uint32(l0+12))))
	if as&4 == 0 {
		at = *(*int32)(unsafe.Add(a, uint32(l1+448)))
		au = *(*int32)(unsafe.Add(a, uint32(at+12)))
		av = *(*int32)(unsafe.Add(a, uint32(au+4)))
		*(*int32)(unsafe.Add(a, uint32(h))) = 16901249
		aw = Fn4103(m, av, 16858519, h)
		a = m.M
		c = aw
		goto a
	}
	if g != 20198636 {
		goto l
	}
	t = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4764(m, t)
	a = m.M
	ax = m.G0
	l = ax - 16
	m.G0 = l
	u = Fn12359(m, s, l+8)
	a = m.M
	if u == 0 {
		goto m
	}
	if u == 76 {
		goto n
	}
	H = u
o:
	*(*int32)(unsafe.Add(a, _consts[116])) = H
	d = -1
p:
	m.G0 = l + 16
	if t != 0 {
		goto q
	}
	Fn4734(m, 16956018, 17037819)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	aF = m.G0
	k = aF - 16
	m.G0 = k
	if b != 0 {
		goto r
	}
	Fn4147(m, 16960771, 1591)
	a = m.M
	r = -1
f:
	m.G0 = k + 16
	X = 0
	aK = *(*int32)(unsafe.Add(a, _consts[0]))
	Y = *(*int32)(unsafe.Add(a, uint32(aK+88)))
	if Y == X {
		Z = X
		goto s
	}
	aL = *(*int32)(unsafe.Add(a, uint32(Y+4)))
	Z = aL
s:
	if Z == 0 {
		goto t
	}
	B = 0
	aa = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aa {
		c = B
		goto a
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = ab
	if ab != 0 {
		c = B
		goto a
	}
	Fn2144(m, b)
	a = m.M
	c = B
	goto a
l:
	P = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < P {
		b = g
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = P + 1
	b = g
	goto c
m:
	aP = *(*int64)(unsafe.Add(a, uint32(l)+8))
	d = aP
	goto p
n:
	H = 70
	goto o
u:
	I = l0 + 12
	J = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	if J&32 == 0 {
		goto v
	}
	if -1 < d {
		goto w
	}
	K = 0
x:
	ay = J&207 | K
	*(*uint8)(unsafe.Add(a, uint32(I))) = uint8(ay)
v:
	if -1 < d {
		goto y
	}
	v = 0
	az = *(*int32)(unsafe.Add(a, _consts[127]))
	aA = Fn4139(m, az, v, v)
	a = m.M
	z = v
z:
	if z != 0 {
		b = z
		goto c
	}
	c = 0
	goto a
q:
	Fn4781(m, t)
	a = m.M
	goto u
w:
	K = 16
	goto x
y:
	if 1029 < uint64(d+5) {
		goto A
	}
	j = base.I32_wrap_i64(d)<<4 + 20252432
b:
	z = j
	goto z
A:
	if 2147483646 < uint64(d+1073741823) {
		goto B
	}
	aB = 0
	n = *(*int32)(unsafe.Add(a, _consts[7]))
	o = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[121])))
	if o == aB {
		goto C
	}
	aC = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[121]))) = aC
	aD = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[122]))) = aD + -1
	Fn2197(m, o)
	a = m.M
	p = o
D:
	w = base.I32_wrap_i64(d)
	N = w >> 31
	*(*int32)(unsafe.Add(a, uint32(p+12))) = w ^ N - N
	O = 8
	*(*int32)(unsafe.Add(a, uint32(p+O))) = int32(uint32(w)>>30)&2 | O
	j = p
	goto b
B:
	ak = d >> 63
	al = d ^ ak - ak
	if uint64(al) < 1152921504606846976 {
		goto E
	}
	x = 3
F:
	q = Fn1646(m, x)
	a = m.M
	if q != 0 {
		goto G
	}
	j = 0
	goto b
C:
	i = Fn2372(m, 16)
	a = m.M
	if i == 0 {
		aE = Fn4137(m)
		a = m.M
		j = 0
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(i+4))) = 20189268
	L = *(*int32)(unsafe.Add(a, _consts[123]))
	if 1073741823 < L {
		goto H
	}
	*(*int32)(unsafe.Add(a, _consts[123])) = L + 1
H:
	Fn2197(m, i)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i+8))) = 1
	p = i
	goto D
G:
	*(*int32)(unsafe.Add(a, uint32(q+8))) = x<<3 | base.I32_wrap_i64(int64(uint64(d)>>62))&2
	y = q + 12
	E = al
I:
	*(*int32)(unsafe.Add(a, uint32(y))) = base.I32_wrap_i64(E) & 1073741823
	am = int64(uint64(E) >> 30)
	if am != 0 {
		y = y + 4
		E = am
		goto I
	}
	j = q
	goto b
E:
	x = 2
	goto F
r:
	aG = *(*int32)(unsafe.Add(a, uint32(b+4)))
	aH = *(*int32)(unsafe.Add(a, uint32(aG+84)))
	Q = aH & 16777216
	if Q != 0 {
		e = b
		goto g
	}
	R = Fn507(m, b)
	a = m.M
	if R != 0 {
		e = R
		goto g
	}
	r = -1
	goto f
g:
	S = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if 15 < uint32(S) {
		goto J
	}
	aI = *(*int32)(unsafe.Add(a, uint32(e+12)))
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = base.I64_extend_i32_s(aI * (1 - S&3))
	U = 0
K:
	if Q != 0 {
		goto d
	}
	V = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < V {
		goto d
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = W
	if W != 0 {
		goto d
	}
	Fn2144(m, e)
	a = m.M
d:
	aQ = *(*int64)(unsafe.Add(a, uint32(k)+8))
	if U != 0 {
		goto L
	}
	an = aQ
M:
	r = an
	goto f
J:
	T = 8
	A = 1
	aJ = Fn1664(m, e, k+T, T, A, A, A)
	a = m.M
	U = int32(uint32(aJ) >> 31)
	goto K
L:
	an = -1
	goto M
t:
	C = 0
	D = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4764(m, D)
	a = m.M
	aM = 0
	*(*int32)(unsafe.Add(a, _consts[116])) = aM
	if 0 <= r {
		goto N
	}
	ad = 28
O:
	*(*int32)(unsafe.Add(a, _consts[116])) = ad
	ae = -1
P:
	if D != 0 {
		goto Q
	}
	Fn4734(m, 16956018, 17037819)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
N:
	ac = Fn12349(m, s, r)
	a = m.M
	if ac != 0 {
		ad = ac
		goto O
	}
	ae = 0
	goto P
R:
	if ae == 0 {
		goto S
	}
	af = 0
	aN = *(*int32)(unsafe.Add(a, _consts[127]))
	aO = Fn4139(m, aN, af, af)
	a = m.M
	ag = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < ag {
		c = C
		goto a
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = ah
	if ah != 0 {
		c = C
		goto a
	}
	Fn2144(m, b)
	a = m.M
	c = C
	goto a
Q:
	Fn4781(m, D)
	a = m.M
	goto R
S:
	ai = l0 + 16
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	if aj == 0 {
		goto T
	}
	Fn2365(m, aj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ai))) = 0
T:
	c = b
	goto a
}
func Fn7421(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aP, c, P, i, Q, aQ, j, aR, z, aS, R, S, A, T, U, aT int32
	var B, aU, V, aV, aW, aX, aY, C, W, aZ, X, Y, a0, a1, a2, k int32
	var Z, a3, a4, a5, a6, a7, l, D, a8, a9, aa, ab, ac, ba, d, bb int32
	var bc, bd, n, be, ad, ae, af, ag, bf, E, F, ah, bg, o, ai, aj int32
	var bh, ak, p, al, am, an, ao, bi, ap, bj, aq, q, r, ar, bk, s int32
	var bl, G, bm, as, at, H, au, av, bn, I, bo, aw, bp, bq, br, bs int32
	var J, ax, t, u, bt, v, e, ay, az, bu, aA, aB, aC, f, w, bv int32
	var x, g, aD, aE, bw, aF, aG, aH, h, bx, K, aI, by, L, bz, aJ int32
	var bA, bB, aK, N, bC, aL, aM, y, aN, O, aO, b int32
	_, _, _ = aY, a7, bs
	aP = m.G0
	c = aP - 32
	m.G0 = c
	P = l0 + 4
	i = *(*int32)(unsafe.Add(a, uint32(P)))
	Q = 20482280
	aQ = m.G0
	j = aQ - 16
	m.G0 = j
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(i+85))))
	if aR&2 == 0 {
		goto g
	}
	z = *(*int32)(unsafe.Add(a, uint32(i+448)))
	if z == 0 {
		goto u
	}
	aS = *(*int32)(unsafe.Add(a, uint32(z+44)))
	if aS == Q {
		C = z
		goto h
	}
u:
	R = *(*int32)(unsafe.Add(a, uint32(i+172)))
	S = *(*int32)(unsafe.Add(a, uint32(R+8)))
	if S < 2 {
		goto g
	}
	A = R + 20
	T = S + -1
v:
	U = *(*int32)(unsafe.Add(a, uint32(A)))
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(U+85))))
	if aT&2 == 0 {
		goto i
	}
	B = *(*int32)(unsafe.Add(a, uint32(U+448)))
	if B == 0 {
		goto i
	}
	aU = *(*int32)(unsafe.Add(a, uint32(B+44)))
	if aU == Q {
		C = B
		goto h
	}
i:
	V = T + -1
	if V != 0 {
		A = A + 4
		T = V
		goto v
	}
g:
	aV = *(*int32)(unsafe.Add(a, uint32(i+12)))
	*(*int32)(unsafe.Add(a, uint32(j))) = aV
	aW = 0
	aX = *(*int32)(unsafe.Add(a, _consts[12]))
	aY = Fn4103(m, aX, 16923199, j)
	a = m.M
	C = aW
h:
	m.G0 = j + 16
	W = *(*int32)(unsafe.Add(a, uint32(P)))
	aZ = *(*int32)(unsafe.Add(a, uint32(C+12)))
	X = *(*int32)(unsafe.Add(a, uint32(aZ+24)))
	if W == X {
		goto w
	}
	if l2 == 0 {
		goto d
	}
	Y = 156
	a0 = *(*int32)(unsafe.Add(a, uint32(W+Y)))
	a1 = *(*int32)(unsafe.Add(a, uint32(X+Y)))
	if a0 == a1 {
		goto j
	}
d:
	D = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if D&-2 == 2 {
		aa = D
		goto k
	}
	a8 = Fn4245(m, 16864745, D, 2, 3)
	a = m.M
	if a8 != 0 {
		goto x
	}
	b = -1
a:
	m.G0 = c + 32
	return b
j:
	a2 = m.G0
	k = a2 - 16
	m.G0 = k
	Z = 1
	if l2 == 0 {
		l = Z
		goto e
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	if a3 == 20190240 {
		goto y
	}
	Fn4147(m, 16961155, 2949)
	a = m.M
	l = 0
e:
	m.G0 = k + 16
	if l != 0 {
		goto d
	}
	b = -1
	goto a
w:
	if l2 == 0 {
		goto d
	}
	goto j
y:
	a4 = *(*int32)(unsafe.Add(a, uint32(l2+8)))
	if a4 == 0 {
		l = Z
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = 16864745
	a5 = 0
	a6 = *(*int32)(unsafe.Add(a, _consts[12]))
	a7 = Fn4103(m, a6, 16806929, k)
	a = m.M
	l = a5
	goto e
k:
	ab = *(*int32)(unsafe.Add(a, uint32(l1+20)))
	ac = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	if aa < 3 {
		q = 131072
		goto l
	}
	ba = *(*int32)(unsafe.Add(a, uint32(l1+24)))
	d = Fn507(m, ba)
	a = m.M
	if d == 0 {
		goto z
	}
	if d != 0 {
		goto A
	}
	Fn4147(m, 16960771, 714)
	a = m.M
m:
	ak = -1
B:
	p = ak
n:
	al = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < al {
		goto o
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = am
	if am != 0 {
		goto o
	}
	Fn2144(m, d)
	a = m.M
o:
	if p != -1 {
		q = p
		goto l
	}
z:
	an = -1
	ao = 0
	bi = *(*int32)(unsafe.Add(a, _consts[0]))
	ap = *(*int32)(unsafe.Add(a, uint32(bi+88)))
	if ap == ao {
		aq = ao
		goto C
	}
	bj = *(*int32)(unsafe.Add(a, uint32(ap+4)))
	aq = bj
C:
	if aq != 0 {
		b = an
		goto a
	}
	q = an
l:
	r = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	ar = 20482280
	bk = m.G0
	s = bk - 16
	m.G0 = s
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(r+85))))
	if bl&2 == 0 {
		goto p
	}
	G = *(*int32)(unsafe.Add(a, uint32(r+448)))
	if G == 0 {
		goto D
	}
	bm = *(*int32)(unsafe.Add(a, uint32(G+44)))
	if bm == ar {
		J = G
		goto q
	}
D:
	as = *(*int32)(unsafe.Add(a, uint32(r+172)))
	at = *(*int32)(unsafe.Add(a, uint32(as+8)))
	if at < 2 {
		goto p
	}
	H = as + 20
	au = at + -1
E:
	av = *(*int32)(unsafe.Add(a, uint32(H)))
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(av+85))))
	if bn&2 == 0 {
		goto r
	}
	I = *(*int32)(unsafe.Add(a, uint32(av+448)))
	if I == 0 {
		goto r
	}
	bo = *(*int32)(unsafe.Add(a, uint32(I+44)))
	if bo == ar {
		J = I
		goto q
	}
r:
	aw = au + -1
	if aw != 0 {
		H = H + 4
		au = aw
		goto E
	}
p:
	bp = *(*int32)(unsafe.Add(a, uint32(r+12)))
	*(*int32)(unsafe.Add(a, uint32(s))) = bp
	bq = 0
	br = *(*int32)(unsafe.Add(a, _consts[12]))
	bs = Fn4103(m, br, 16923199, s)
	a = m.M
	J = bq
q:
	m.G0 = s + 16
	ax = 12
	t = *(*int32)(unsafe.Add(a, uint32(J+ax)))
	u = 0
	bt = m.G0
	v = bt - 16
	m.G0 = v
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = ac
	e = Fn873(m, 20297448, v+ax, -2147483647, u)
	a = m.M
	if e == u {
		f = u
		goto b
	}
	if e == 20150616 {
		goto F
	}
	ay = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ay {
		goto s
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = az
	if az != 0 {
		goto s
	}
	Fn2144(m, e)
	a = m.M
s:
	bu = *(*int32)(unsafe.Add(a, uint32(t+4)))
	Fn4116(m, bu, 17015541)
	a = m.M
	f = u
b:
	m.G0 = v + 16
	if f != 0 {
		goto G
	}
	b = -1
	goto a
x:
	a9 = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	aa = a9
	goto k
A:
	bb = *(*int32)(unsafe.Add(a, uint32(d+4)))
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(bb+87))))
	if bc&1 == 0 {
		bd = *(*int32)(unsafe.Add(a, _consts[12]))
		Fn4116(m, bd, 16951298)
		a = m.M
		goto m
	}
	n = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if !(15 < uint32(n)) {
		be = *(*int32)(unsafe.Add(a, uint32(d+12)))
		p = be * (1 - n&3)
		goto n
	}
	ad = 3
	ae = int32(uint32(n) >> (uint(ad) % 32))
	af = n & ad
	ag = ae<<2 + d
	bf = *(*int32)(unsafe.Add(a, uint32(ag+8)))
	E = bf
	F = ag + 4
	ah = ae + -1
H:
	if 3 < uint32(E) {
		goto f
	}
	bg = *(*int32)(unsafe.Add(a, uint32(F)))
	o = bg | E<<30
	ai = ah + -1
	if 0 < ai {
		E = o
		F = F + -4
		ah = ai
		goto H
	}
	if o < 0 {
		goto I
	}
	p = o * (1 - af)
	goto n
f:
	bh = *(*int32)(unsafe.Add(a, _consts[20]))
	Fn4116(m, bh, 16803312)
	a = m.M
	goto m
I:
	if uint32(af) < 2 {
		goto f
	}
	aj = -2147483648
	if o == aj {
		ak = aj
		goto B
	}
	goto f
G:
	w = 0
	bv = m.G0
	x = bv - 16
	m.G0 = x
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = ab
	g = Fn873(m, 20302092, x+12, -2147483647, w)
	a = m.M
	if g == w {
		h = w
		goto c
	}
	if g == 20150616 {
		goto J
	}
	aD = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aD {
		goto t
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aE
	if aE != 0 {
		goto t
	}
	Fn2144(m, g)
	a = m.M
t:
	bw = *(*int32)(unsafe.Add(a, uint32(t+4)))
	Fn4116(m, bw, 17015477)
	a = m.M
	h = w
c:
	m.G0 = x + 16
	if h != 0 {
		goto K
	}
	b = -1
	goto a
F:
	aA = *(*int32)(unsafe.Add(a, _consts[132]))
	if !(aA <= 1073741823) {
		f = 20150616
		goto b
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, _consts[132])) = aB
	if aB != 0 {
		f = 20150616
		goto b
	}
	aC = 20150616
	Fn2144(m, aC)
	a = m.M
	f = aC
	goto b
K:
	bx = *(*int32)(unsafe.Add(a, uint32(t+32)))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = q
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = ac
	K = 16
	aI = c + K
	by = m.G0
	L = by - K
	m.G0 = L
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = aI
	bz = *(*int32)(unsafe.Add(a, _consts[0]))
	aJ = Fn868(m, bz, bx, 16890628, aI)
	a = m.M
	m.G0 = L + K
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = aJ
	if aJ != 0 {
		goto L
	}
	b = -1
	goto a
J:
	aF = *(*int32)(unsafe.Add(a, _consts[132]))
	if !(aF <= 1073741823) {
		h = 20150616
		goto c
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, _consts[132])) = aG
	if aG != 0 {
		h = 20150616
		goto c
	}
	aH = 20150616
	Fn2144(m, aH)
	a = m.M
	h = aH
	goto c
L:
	bA = *(*int32)(unsafe.Add(a, uint32(t+36)))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(c))) = ab
	bB = m.G0
	aK = 16
	N = bB - aK
	m.G0 = N
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = c
	bC = *(*int32)(unsafe.Add(a, _consts[0]))
	aL = Fn868(m, bC, bA, 16890628, c)
	a = m.M
	m.G0 = N + aK
	*(*int32)(unsafe.Add(a, uint32(l0+12))) = aL
	if aL != 0 {
		b = 0
		goto a
	}
	aM = l0 + 8
	y = *(*int32)(unsafe.Add(a, uint32(aM)))
	if y == 0 {
		b = -1
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = 0
	aN = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aN {
		b = -1
		goto a
	}
	O = -1
	aO = aN + O
	*(*int32)(unsafe.Add(a, uint32(y))) = aO
	if aO != 0 {
		b = O
		goto a
	}
	Fn2144(m, y)
	a = m.M
	b = O
	goto a
}
func Fn7434(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aU, E, e, aV, o, F, G, H, Q, I, R, c, aW, b, aX, aY int32
	var aZ, p, a0, S, T, U, V, a1, J, K, W, a2, q, X, Y, a3 int32
	var Z, r, aa, ab, ac, ad, a4, ae, a5, af, f, s, t, ag, a6, u int32
	var a7, L, a8, ah, ai, N, aj, ak, a9, O, ba, al, bb, bc, bd, be int32
	var P, am, g, v, bf, w, h, an, ao, bg, ap, aq, ar, i, x, bh int32
	var y, j, as, at, bi, au, av, aw, k, z, bj, A, l, ax, ay, bk int32
	var az, aA, aB, n, aC, aD, B, aE, aF, aG, bl, aH, aI, bm, aJ, aK int32
	var bn, aL, aM, aN, bo, bp, aO, C, aP, aQ, D, bq, br, bs, bt, aR int32
	var d int32
	var bu, aS, aT int64
	_, _ = be, bn
	aU = m.G0
	E = aU - 16
	m.G0 = E
	e = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if l2 == 0 {
		goto t
	}
	aV = *(*int32)(unsafe.Add(a, uint32(l2+8)))
	F = l1 + 16
	G = aV + e
h:
	H = 0
	Q = Fn4244(m, F, e, l2, H, 20487632, 1, 2, H, H, E+8)
	a = m.M
	if Q != 0 {
		I = Q
		R = G
		goto i
	}
	d = -1
a:
	m.G0 = E + 16
	return d
i:
	c = *(*int32)(unsafe.Add(a, uint32(I)))
	if R == 1 {
		f = 131072
		goto j
	}
	aW = *(*int32)(unsafe.Add(a, uint32(I+4)))
	b = Fn507(m, aW)
	a = m.M
	if b == 0 {
		goto u
	}
	if b != 0 {
		goto v
	}
	Fn4147(m, 16960771, 714)
	a = m.M
k:
	Z = -1
w:
	r = Z
l:
	aa = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aa {
		goto m
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = ab
	if ab != 0 {
		goto m
	}
	Fn2144(m, b)
	a = m.M
m:
	if r != -1 {
		f = r
		goto j
	}
u:
	ac = -1
	ad = 0
	a4 = *(*int32)(unsafe.Add(a, _consts[0]))
	ae = *(*int32)(unsafe.Add(a, uint32(a4+88)))
	if ae == ad {
		af = ad
		goto x
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(ae+4)))
	af = a5
x:
	if af != 0 {
		d = ac
		goto a
	}
	f = ac
j:
	*(*int64)(unsafe.Add(a, uint32(l0+12))) = 0
	s = -1
	t = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	ag = 20482280
	a6 = m.G0
	u = a6 - 16
	m.G0 = u
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(t+85))))
	if a7&2 == 0 {
		goto n
	}
	L = *(*int32)(unsafe.Add(a, uint32(t+448)))
	if L == 0 {
		goto y
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(L+44)))
	if a8 == ag {
		P = L
		goto o
	}
y:
	ah = *(*int32)(unsafe.Add(a, uint32(t+172)))
	ai = *(*int32)(unsafe.Add(a, uint32(ah+8)))
	if ai < 2 {
		goto n
	}
	N = ah + 20
	aj = ai + -1
z:
	ak = *(*int32)(unsafe.Add(a, uint32(N)))
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(ak+85))))
	if a9&2 == 0 {
		goto p
	}
	O = *(*int32)(unsafe.Add(a, uint32(ak+448)))
	if O == 0 {
		goto p
	}
	ba = *(*int32)(unsafe.Add(a, uint32(O+44)))
	if ba == ag {
		P = O
		goto o
	}
p:
	al = aj + -1
	if al != 0 {
		N = N + 4
		aj = al
		goto z
	}
n:
	bb = *(*int32)(unsafe.Add(a, uint32(t+12)))
	*(*int32)(unsafe.Add(a, uint32(u))) = bb
	bc = 0
	bd = *(*int32)(unsafe.Add(a, _consts[12]))
	be = Fn4103(m, bd, 16923199, u)
	a = m.M
	P = bc
o:
	m.G0 = u + 16
	am = 12
	g = *(*int32)(unsafe.Add(a, uint32(P+am)))
	v = 0
	bf = m.G0
	w = bf - 16
	m.G0 = w
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = c
	h = Fn873(m, 20298592, w+am, -2147483647, v)
	a = m.M
	if h == v {
		i = v
		goto b
	}
	if h == 20150616 {
		goto A
	}
	an = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < an {
		goto q
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ao
	if ao != 0 {
		goto q
	}
	Fn2144(m, h)
	a = m.M
q:
	bg = *(*int32)(unsafe.Add(a, uint32(g+4)))
	Fn4116(m, bg, 17015509)
	a = m.M
	i = v
b:
	m.G0 = w + 16
	if i == 0 {
		d = s
		goto a
	}
	x = 0
	bh = m.G0
	y = bh - 16
	m.G0 = y
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = c
	j = Fn873(m, 20297448, y+12, -2147483647, x)
	a = m.M
	if j == x {
		k = x
		goto c
	}
	if j == 20150616 {
		goto B
	}
	as = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < as {
		goto r
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = at
	if at != 0 {
		goto r
	}
	Fn2144(m, j)
	a = m.M
r:
	bi = *(*int32)(unsafe.Add(a, uint32(g+4)))
	Fn4116(m, bi, 17015541)
	a = m.M
	k = x
c:
	m.G0 = y + 16
	if k == 0 {
		d = s
		goto a
	}
	z = 0
	bj = m.G0
	A = bj - 16
	m.G0 = A
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = c
	l = Fn873(m, 20302092, A+12, -2147483647, z)
	a = m.M
	if l == z {
		n = z
		goto d
	}
	if l == 20150616 {
		goto C
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ax {
		goto s
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ay
	if ay != 0 {
		goto s
	}
	Fn2144(m, l)
	a = m.M
s:
	bk = *(*int32)(unsafe.Add(a, uint32(g+4)))
	Fn4116(m, bk, 17015477)
	a = m.M
	n = z
d:
	m.G0 = A + 16
	if n == 0 {
		d = s
		goto a
	}
	aC = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aC {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aC + 1
D:
	aD = l0 + 8
	B = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = c
	if B == 0 {
		goto e
	}
	aE = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aE {
		goto e
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aF
	if aF != 0 {
		goto e
	}
	Fn2144(m, B)
	a = m.M
e:
	*(*int64)(unsafe.Add(a, uint32(l0+20))) = 4294967297
	*(*int32)(unsafe.Add(a, uint32(l0+104))) = f
	aG = 0
	if aG < f {
		goto E
	}
	bl = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4116(m, bl, 16908063)
	a = m.M
	D = -1
f:
	if D < 0 {
		d = s
		goto a
	}
	aS = -1
	*(*int64)(unsafe.Add(a, uint32(l0+88))) = aS
	aT = 0
	*(*int64)(unsafe.Add(a, uint32(l0+80))) = aT
	*(*int64)(unsafe.Add(a, uint32(l0+72))) = aS
	*(*int64)(unsafe.Add(a, uint32(l0+56))) = aT
	bq = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	br = *(*int32)(unsafe.Add(a, uint32(g+28)))
	if bq != br {
		aR = aG
		goto F
	}
	bs = *(*int32)(unsafe.Add(a, uint32(c+4)))
	bt = *(*int32)(unsafe.Add(a, uint32(g+48)))
	aR = base.B2i32(bs == bt)
F:
	*(*int32)(unsafe.Add(a, uint32(l0+12))) = 1
	*(*int32)(unsafe.Add(a, uint32(l0+32))) = aR
	d = 0
	goto a
t:
	o = l1 + 16
	if o == 0 {
		F = o
		G = e
		goto h
	}
	if 2 <= uint32(e+-1) {
		F = o
		G = e
		goto h
	}
	I = o
	R = e
	goto i
v:
	aX = *(*int32)(unsafe.Add(a, uint32(b+4)))
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(aX+87))))
	if aY&1 == 0 {
		aZ = *(*int32)(unsafe.Add(a, _consts[12]))
		Fn4116(m, aZ, 16951298)
		a = m.M
		goto k
	}
	p = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if !(15 < uint32(p)) {
		a0 = *(*int32)(unsafe.Add(a, uint32(b+12)))
		r = a0 * (1 - p&3)
		goto l
	}
	S = 3
	T = int32(uint32(p) >> (uint(S) % 32))
	U = p & S
	V = T<<2 + b
	a1 = *(*int32)(unsafe.Add(a, uint32(V+8)))
	J = a1
	K = V + 4
	W = T + -1
G:
	if 3 < uint32(J) {
		goto g
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(K)))
	q = a2 | J<<30
	X = W + -1
	if 0 < X {
		J = q
		K = K + -4
		W = X
		goto G
	}
	if q < 0 {
		goto H
	}
	r = q * (1 - U)
	goto l
g:
	a3 = *(*int32)(unsafe.Add(a, _consts[20]))
	Fn4116(m, a3, 16803312)
	a = m.M
	goto k
H:
	if uint32(U) < 2 {
		goto g
	}
	Y = -2147483648
	if q == Y {
		Z = Y
		goto w
	}
	goto g
A:
	ap = *(*int32)(unsafe.Add(a, _consts[132]))
	if !(ap <= 1073741823) {
		i = 20150616
		goto b
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, _consts[132])) = aq
	if aq != 0 {
		i = 20150616
		goto b
	}
	ar = 20150616
	Fn2144(m, ar)
	a = m.M
	i = ar
	goto b
B:
	au = *(*int32)(unsafe.Add(a, _consts[132]))
	if !(au <= 1073741823) {
		k = 20150616
		goto c
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, _consts[132])) = av
	if av != 0 {
		k = 20150616
		goto c
	}
	aw = 20150616
	Fn2144(m, aw)
	a = m.M
	k = aw
	goto c
C:
	az = *(*int32)(unsafe.Add(a, _consts[132]))
	if !(az <= 1073741823) {
		n = 20150616
		goto d
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, _consts[132])) = aA
	if aA != 0 {
		n = 20150616
		goto d
	}
	aB = 20150616
	Fn2144(m, aB)
	a = m.M
	n = aB
	goto d
E:
	aH = l0 + 48
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	if aI == 0 {
		aJ = f
		goto I
	}
	Fn2365(m, aI)
	a = m.M
	bm = *(*int32)(unsafe.Add(a, uint32(l0+104)))
	aJ = bm
I:
	aK = Fn2362(m, aJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aH))) = aK
	if aK == 0 {
		bn = Fn4137(m)
		a = m.M
		D = -1
		goto f
	}
	aL = l0 + 96
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	if aM == 0 {
		goto J
	}
	Fn5122(m, aM)
	a = m.M
J:
	aN = Fn5121(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aL))) = aN
	if aN == 0 {
		bo = *(*int32)(unsafe.Add(a, _consts[9]))
		Fn4116(m, bo, 16896606)
		a = m.M
		D = -1
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0+100))) = 0
	bp = *(*int32)(unsafe.Add(a, uint32(l0+104)))
	aO = bp + -1
	C = aO
K:
	aP = 1
	if C&aP != 0 {
		C = C >> (uint(aP) % 32)
		goto K
	}
	if C != 0 {
		goto L
	}
	aQ = aO
M:
	*(*int32)(unsafe.Add(a, uint32(l0+108))) = aQ
	bu = Fn7407(m, l0)
	a = m.M
	if bu != -1 {
		goto N
	}
	Fn4127(m)
	a = m.M
N:
	D = 0
	goto f
L:
	aQ = 0
	goto M
}
func Fn7539(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var a8, a9, ba, f, bb, bc, bd, s, be, Q, R, S, T, bf, B, C int32
	var U, bg, t, V, W, bh, X, c, Y, Z, aa, bi, ab, bj, ac, bk int32
	var bl, bm, bn, u, v, bo, bp, ad, ae, D, o, af, ag, ah, ai, aj int32
	var E, ak, bq, al, br, j, am, bs, w, x, bt, bu, an, k, ao, ap int32
	var aq, ar, F, as, bv, at, bw, G, H, d, p, au, av, aw, y, e int32
	var I, ax, bx, by, ay, l, J, az, aA, bz, aB, bA, bB, g, aC, bC int32
	var q, K, aD, aE, L, n, aF, aG, z, aH, aI, aJ, aK, aL, N, r int32
	var aM, aN, h, aO, O, aP, aQ, bD, bE, aR, aS, b, aT, bF, P, aU int32
	var aV, aW, bG, aX, bH, A, bI, aY, aZ, a0, a1, a2, bJ, a3, bK, a4 int32
	var a5, a6, a7, i int32
	if uint32(l2+-1) < 2 {
		goto r
	}
	a8 = Fn4245(m, 16930539, l2, 1, 2)
	a = m.M
	if a8 == 0 {
		goto c
	}
r:
	a9 = *(*int32)(unsafe.Add(a, uint32(l1)))
	if l2 < 2 {
		goto s
	}
	ba = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	f = Fn507(m, ba)
	a = m.M
	if f == 0 {
		goto t
	}
	if f != 0 {
		goto u
	}
	Fn4147(m, 16960771, 714)
	a = m.M
g:
	X = -1
v:
	c = X
h:
	Y = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < Y {
		goto i
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = Z
	if Z != 0 {
		goto i
	}
	Fn2144(m, f)
	a = m.M
i:
	if c != -1 {
		goto w
	}
t:
	aa = 0
	bi = *(*int32)(unsafe.Add(a, _consts[0]))
	ab = *(*int32)(unsafe.Add(a, uint32(bi+88)))
	if ab == aa {
		ac = aa
		goto x
	}
	bj = *(*int32)(unsafe.Add(a, uint32(ab+4)))
	ac = bj
x:
	if ac == 0 {
		goto j
	}
c:
	i = 0
a:
	return i
k:
	p = Fn571(m, a9)
	a = m.M
	if p != 0 {
		goto y
	}
	au = 0
	av = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < av {
		i = au
		goto a
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aw
	if aw == 0 {
		goto d
	}
	i = au
	goto a
s:
	am = 2
	bs = 0
	w = *(*int32)(unsafe.Add(a, _consts[7]))
	x = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[133])))
	if x == bs {
		goto z
	}
	bt = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[133]))) = bt
	bu = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[134]))) = bu + -1
	Fn2197(m, x)
	a = m.M
	k = x
A:
	*(*int32)(unsafe.Add(a, uint32(k+12))) = -1
	base.MemoryFill(m, k+16, int32(0), int32(8))
	ao = *(*int32)(unsafe.Add(a, _consts[7]))
	ap = *(*int32)(unsafe.Add(a, uint32(ao+3836)))
	aq = ap + 4
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	F = k + -8
	*(*int32)(unsafe.Add(a, uint32(ar))) = F
	as = k + -4
	bv = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(as))) = ar | bv&3
	at = ao + 3824
	bw = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(at))) = bw + 1
	*(*int32)(unsafe.Add(a, uint32(F))) = ap
	*(*int32)(unsafe.Add(a, uint32(aq))) = F
	G = k
B:
	if G == 0 {
		goto c
	}
	H = am
	d = G
	goto k
C:
	if c != 0 {
		goto D
	}
	j = 20309452
e:
	if j == 0 {
		goto c
	}
	if c != 0 {
		H = c
		d = j
		goto k
	}
	i = j
	goto a
j:
	bk = 0
	bl = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4116(m, bl, 16908678)
	a = m.M
	return bk
w:
	if -1 < c {
		goto C
	}
	goto j
u:
	bb = *(*int32)(unsafe.Add(a, uint32(f+4)))
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(bb+87))))
	if bc&1 == 0 {
		bd = *(*int32)(unsafe.Add(a, _consts[12]))
		Fn4116(m, bd, 16951298)
		a = m.M
		goto g
	}
	s = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if !(15 < uint32(s)) {
		be = *(*int32)(unsafe.Add(a, uint32(f+12)))
		c = be * (1 - s&3)
		goto h
	}
	Q = 3
	R = int32(uint32(s) >> (uint(Q) % 32))
	S = s & Q
	T = R<<2 + f
	bf = *(*int32)(unsafe.Add(a, uint32(T+8)))
	B = bf
	C = T + 4
	U = R + -1
E:
	if 3 < uint32(B) {
		goto f
	}
	bg = *(*int32)(unsafe.Add(a, uint32(C)))
	t = bg | B<<30
	V = U + -1
	if 0 < V {
		B = t
		C = C + -4
		U = V
		goto E
	}
	if t < 0 {
		goto F
	}
	c = t * (1 - S)
	goto h
f:
	bh = *(*int32)(unsafe.Add(a, _consts[20]))
	Fn4116(m, bh, 16803312)
	a = m.M
	goto g
F:
	if uint32(S) < 2 {
		goto f
	}
	W = -2147483648
	if t == W {
		X = W
		goto v
	}
	goto f
D:
	if !(-1 < c) {
		Fn4147(m, 16960884, 40)
		a = m.M
		j = 0
		goto e
	}
	if 20 < uint32(c) {
		goto G
	}
	bm = 0
	bn = *(*int32)(unsafe.Add(a, _consts[7]))
	u = bn + c<<3
	v = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[121])))
	if v == bm {
		goto l
	}
	bo = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[121]))) = bo
	bp = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[122]))) = bp + -1
	Fn2197(m, v)
	a = m.M
	D = v
H:
	*(*int32)(unsafe.Add(a, uint32(D+12))) = -1
	o = D
I:
	af = c << 2
	if af == 0 {
		goto J
	}
	base.MemoryFill(m, o+16, int32(0), af)
J:
	ag = *(*int32)(unsafe.Add(a, _consts[7]))
	ah = *(*int32)(unsafe.Add(a, uint32(ag+3836)))
	ai = ah + 4
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	E = o + -8
	*(*int32)(unsafe.Add(a, uint32(aj))) = E
	ak = o + -4
	bq = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = aj | bq&3
	al = ag + 3824
	br = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(al))) = br + 1
	*(*int32)(unsafe.Add(a, uint32(E))) = ah
	*(*int32)(unsafe.Add(a, uint32(ai))) = E
	j = o
	goto e
m:
	j = 0
	goto e
K:
	ae = Fn4137(m)
	a = m.M
	if ae != 0 {
		o = ae
		goto I
	}
	goto m
l:
	ad = Fn4222(m, 20216096, c)
	a = m.M
	if ad != 0 {
		D = ad
		goto H
	}
	goto m
G:
	if 536870907 < uint32(c) {
		goto K
	}
	goto l
L:
	G = 0
	goto B
z:
	an = Fn4222(m, 20216096, am)
	a = m.M
	if an != 0 {
		k = an
		goto A
	}
	goto L
d:
	Fn2144(m, d)
	a = m.M
	goto c
y:
	y = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	e = Fn571(m, p)
	a = m.M
	if e != 0 {
		goto M
	}
	z = 0
N:
	aH = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aH {
		goto n
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aI
	if aI != 0 {
		goto n
	}
	Fn2144(m, p)
	a = m.M
n:
	if z != 0 {
		goto O
	}
	aJ = 0
	aK = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aK {
		i = aJ
		goto a
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aL
	if aL == 0 {
		goto d
	}
	i = aJ
	goto a
M:
	I = *(*int32)(unsafe.Add(a, uint32(e+4)))
	ax = *(*int32)(unsafe.Add(a, uint32(y+76)))
	if I == ax {
		ay = I
		goto P
	}
	bx = Fn2627(m, I, ax)
	a = m.M
	if bx == 0 {
		goto Q
	}
	by = *(*int32)(unsafe.Add(a, uint32(e+4)))
	ay = by
P:
	l = Fn4220(m, ay)
	a = m.M
	if l != 0 {
		goto R
	}
	n = 0
b:
	aF = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aF {
		goto o
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aG
	if aG != 0 {
		goto o
	}
	Fn2144(m, e)
	a = m.M
o:
	z = n
	goto N
p:
	Fn4215(m, L)
	a = m.M
	n = L
	goto b
Q:
	bB = *(*int32)(unsafe.Add(a, uint32(y+80)))
	g = Fn4220(m, bB)
	a = m.M
	if g != 0 {
		goto S
	}
	n = 0
	goto b
R:
	J = *(*int32)(unsafe.Add(a, uint32(e+8)))
	az = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < az {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = az + 1
T:
	*(*int32)(unsafe.Add(a, uint32(l+8))) = J
	*(*int32)(unsafe.Add(a, uint32(l+16))) = 0
	aA = 12
	bz = *(*int32)(unsafe.Add(a, uint32(e+aA)))
	*(*int32)(unsafe.Add(a, uint32(l+aA))) = bz
	aB = 20
	bA = *(*int32)(unsafe.Add(a, uint32(e+aB)))
	*(*int32)(unsafe.Add(a, uint32(l+aB))) = bA
	L = l
	goto p
S:
	*(*int32)(unsafe.Add(a, uint32(g+20))) = 0
	*(*int64)(unsafe.Add(a, uint32(g+12))) = 0
	aC = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aC {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = aC + 1
U:
	*(*int32)(unsafe.Add(a, uint32(g+8))) = e
	Fn4215(m, g)
	a = m.M
	bC = *(*int32)(unsafe.Add(a, uint32(y+76)))
	q = Fn4220(m, bC)
	a = m.M
	if q != 0 {
		goto V
	}
	K = 0
	aD = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aD {
		n = K
		goto b
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aE
	if aE != 0 {
		n = K
		goto b
	}
	Fn2144(m, g)
	a = m.M
	n = K
	goto b
V:
	*(*int32)(unsafe.Add(a, uint32(q+20))) = y
	*(*int64)(unsafe.Add(a, uint32(q+12))) = 0
	*(*int32)(unsafe.Add(a, uint32(q+8))) = g
	L = q
	goto p
O:
	*(*int32)(unsafe.Add(a, uint32(d+16))) = z
	if !(2 <= uint32(H)) {
		return d
	}
	N = d + 20
	r = z
	aM = H + -1
W:
	aN = 4
	h = *(*int32)(unsafe.Add(a, uint32(r+aN)))
	aO = 0
	O = *(*int32)(unsafe.Add(a, uint32(h+84)))
	aP = *(*int32)(unsafe.Add(a, uint32(h+16)))
	if O&aN == aO {
		aS = aP
		goto X
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(h+444)))
	bD = *(*int32)(unsafe.Add(a, uint32(aQ+16)))
	bE = *(*int32)(unsafe.Add(a, uint32(aQ+12)))
	aR = bD + bE
	aS = aP + aR<<2 + (aR+3)&-4 + 4
X:
	b = Fn4221(m, aS, (int32(uint32(O)>>14)&1+base.B2i32(O&24 != aO))<<3)
	a = m.M
	if b == 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(b+4))) = h
	aT = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aT {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = aT + 1
Y:
	Fn2197(m, b)
	a = m.M
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(h+84))))
	if bF&4 == 0 {
		goto q
	}
	Fn1893(m, b, h)
	a = m.M
q:
	if b == 0 {
		goto Z
	}
	P = *(*int32)(unsafe.Add(a, uint32(r+8)))
	aU = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < aU {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = aU + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b+8))) = P
	aV = 0
	*(*int32)(unsafe.Add(a, uint32(b+16))) = aV
	aW = 12
	bG = *(*int32)(unsafe.Add(a, uint32(r+aW)))
	*(*int32)(unsafe.Add(a, uint32(b+aW))) = bG
	aX = 20
	bH = *(*int32)(unsafe.Add(a, uint32(r+aX)))
	*(*int32)(unsafe.Add(a, uint32(b+aX))) = bH
	A = b + -8
	bI = *(*int32)(unsafe.Add(a, uint32(A)))
	if bI == aV {
		goto ab
	}
	Fn2141(m, b, 0, 16860797, 16961392, 1941, 16896913)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	a5 = 0
	a6 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a6 {
		i = a5
		goto a
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a7
	if a7 != 0 {
		i = a5
		goto a
	}
	goto d
ac:
	return d
ad:
	*(*int32)(unsafe.Add(a, uint32(N))) = b
	a4 = aM + -1
	if a4 != 0 {
		N = N + 4
		r = b
		aM = a4
		goto W
	}
	goto ac
ab:
	aY = *(*int32)(unsafe.Add(a, _consts[7]))
	aZ = *(*int32)(unsafe.Add(a, uint32(aY+3836)))
	a0 = aZ + 4
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = A
	a2 = b + -4
	bJ = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a1 | bJ&3
	a3 = aY + 3824
	bK = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = bK + 1
	*(*int32)(unsafe.Add(a, uint32(A))) = aZ
	*(*int32)(unsafe.Add(a, uint32(a0))) = A
	goto ad
}
func Fn7647(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var w, aj, x, e, ak, al, am, c, an, ao, ap, y, aq, l, ar, as int32
	var z, at, f, g, r, au, av, A, B, h, C, D, b, E, aw, s int32
	var F, G, H, i, n, ax, j, ay, az, aA, o, aB, I, J, K, L int32
	var aC, t, u, N, aD, p, O, P, aE, Q, k, R, aF, S, aG, T int32
	var U, V, W, aH, d, aI, X, aJ, aK, Y, aL, Z, v, aa, q, aM int32
	var ab, ac, ad, ae, af, aN, ag, aO, aP, ah, ai int32
	_ = aq
	if l2 == 2 {
		goto j
	}
	w = 2
	aj = Fn4245(m, 16914704, l2, w, w)
	a = m.M
	if aj == 0 {
		goto a
	}
j:
	x = 4
	e = *(*int32)(unsafe.Add(a, uint32(l1+x)))
	ak = *(*int32)(unsafe.Add(a, uint32(e+x)))
	al = int32(*(*uint8)(unsafe.Add(a, uint32(ak+87))))
	if al&2 != 0 {
		goto k
	}
	am = m.G0
	c = am - 16
	m.G0 = c
	an = *(*int32)(unsafe.Add(a, _consts[12]))
	if e != 20198636 {
		goto l
	}
	y = 16920033
m:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = y
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 16788568
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 17001895
	*(*int32)(unsafe.Add(a, uint32(c))) = 16914704
	aq = Fn4103(m, an, 16847981, c)
	a = m.M
	m.G0 = c + 16
	return 0
a:
	return 0
k:
	l = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if l < 1 {
		goto n
	}
	if l&1 != 0 {
		goto o
	}
n:
	ar = 0
	as = *(*int32)(unsafe.Add(a, _consts[12]))
	Fn4116(m, as, 16914696)
	a = m.M
	return ar
l:
	ao = *(*int32)(unsafe.Add(a, uint32(e+4)))
	ap = *(*int32)(unsafe.Add(a, uint32(ao+12)))
	y = ap
	goto m
o:
	z = 12
	at = *(*int32)(unsafe.Add(a, uint32(l0+z)))
	f = *(*int32)(unsafe.Add(a, uint32(at+z)))
	g = int32(uint32(l) >> 1)
	if -1 < g {
		goto p
	}
	Fn4147(m, 16961392, 2056)
	a = m.M
	b = 0
q:
	if b == 0 {
		goto a
	}
	E = 12
	*(*int32)(unsafe.Add(a, uint32(b+E))) = l
	aw = *(*int32)(unsafe.Add(a, uint32(e+E)))
	s = *(*int32)(unsafe.Add(a, uint32(aw)))
	F = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < F {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = F + 1
r:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = s
	if g == 0 {
		goto c
	}
	G = e + 12
	H = 0
	i = H
	n = H
s:
	ax = *(*int32)(unsafe.Add(a, uint32(G)))
	j = *(*int32)(unsafe.Add(a, uint32(ax+i+4)))
	if j != 0 {
		goto t
	}
	Fn4147(m, 16960771, 714)
	a = m.M
d:
	Q = -1
u:
	k = Q
e:
	if k != -1 {
		goto v
	}
	R = 0
	aF = *(*int32)(unsafe.Add(a, _consts[0]))
	S = *(*int32)(unsafe.Add(a, uint32(aF+88)))
	if S == R {
		T = R
		goto w
	}
	aG = *(*int32)(unsafe.Add(a, uint32(S+4)))
	T = aG
w:
	if T == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+8))) = n
	U = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < U {
		goto a
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = V
	if V == 0 {
		goto g
	}
	goto a
p:
	r = 0
	au = *(*int32)(unsafe.Add(a, uint32(f+16)))
	av = *(*int32)(unsafe.Add(a, uint32(f+20)))
	A = 3
	B = *(*int32)(unsafe.Add(a, uint32(f+84)))
	h = Fn4221(m, (au+av*g+A)&-4, (int32(uint32(B)>>14)&1+base.B2i32(B&24 != r))<<(uint(A)%32))
	a = m.M
	if h == r {
		D = r
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(h+4))) = f
	C = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < C {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = C + 1
y:
	Fn2197(m, h)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h+8))) = g
	D = h
x:
	b = D
	goto q
g:
	Fn2144(m, b)
	a = m.M
	goto a
f:
	*(*int32)(unsafe.Add(a, uint32(b+8))) = n
	aP = *(*int32)(unsafe.Add(a, _consts[12]))
	Fn4116(m, aP, 16914696)
	a = m.M
	ah = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < ah {
		goto a
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = ai
	if ai != 0 {
		goto a
	}
	goto g
c:
	q = b + -8
	aM = *(*int32)(unsafe.Add(a, uint32(q)))
	if aM == 0 {
		goto z
	}
	Fn2141(m, b, 0, 16860797, 16961392, 1941, 16896913)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
A:
	goto c
v:
	if k < 0 {
		goto f
	}
	W = b + i
	*(*int32)(unsafe.Add(a, uint32(W+20))) = k
	aH = *(*int32)(unsafe.Add(a, uint32(G)))
	d = *(*int32)(unsafe.Add(a, uint32(aH+i+8)))
	aI = *(*int32)(unsafe.Add(a, uint32(d+4)))
	X = *(*int32)(unsafe.Add(a, uint32(aI+84)))
	if X&268435456 == 0 {
		goto B
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if aJ == 0 {
		goto C
	}
B:
	if X&134217728 == 0 {
		goto h
	}
	aK = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if aK != 0 {
		goto h
	}
C:
	Y = b + 12
	aL = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = aL + -1
	v = 0
i:
	*(*int32)(unsafe.Add(a, uint32(W+24))) = v
	aa = n + 1
	if g != aa {
		i = i + 8
		n = aa
		goto s
	}
	goto A
t:
	ay = *(*int32)(unsafe.Add(a, uint32(j+4)))
	az = int32(*(*uint8)(unsafe.Add(a, uint32(ay+87))))
	if az&1 == 0 {
		aA = *(*int32)(unsafe.Add(a, _consts[12]))
		Fn4116(m, aA, 16951298)
		a = m.M
		goto d
	}
	o = *(*int32)(unsafe.Add(a, uint32(j+8)))
	if !(15 < uint32(o)) {
		aB = *(*int32)(unsafe.Add(a, uint32(j+12)))
		k = aB * (1 - o&3)
		goto e
	}
	I = 3
	J = int32(uint32(o) >> (uint(I) % 32))
	K = o & I
	L = J<<2 + j
	aC = *(*int32)(unsafe.Add(a, uint32(L+8)))
	t = aC
	u = L + 4
	N = J + -1
D:
	if 3 < uint32(t) {
		goto b
	}
	aD = *(*int32)(unsafe.Add(a, uint32(u)))
	p = aD | t<<30
	O = N + -1
	if 0 < O {
		t = p
		u = u + -4
		N = O
		goto D
	}
	if p < 0 {
		goto E
	}
	k = p * (1 - K)
	goto e
b:
	aE = *(*int32)(unsafe.Add(a, _consts[20]))
	Fn4116(m, aE, 16803312)
	a = m.M
	goto d
E:
	if uint32(K) < 2 {
		goto b
	}
	P = -2147483648
	if p == P {
		Q = P
		goto u
	}
	goto b
h:
	Z = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < Z {
		v = d
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = Z + 1
	v = d
	goto i
F:
	return b
z:
	ab = *(*int32)(unsafe.Add(a, _consts[7]))
	ac = *(*int32)(unsafe.Add(a, uint32(ab+3836)))
	ad = ac + 4
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = q
	af = b + -4
	aN = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(af))) = ae | aN&3
	ag = ab + 3824
	aO = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = aO + 1
	*(*int32)(unsafe.Add(a, uint32(q))) = ac
	*(*int32)(unsafe.Add(a, uint32(ad))) = q
	goto F
}
func Fn8300(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, F, G, i, e, t, j, H, k, l, u, n, o, p, f, v int32
	var b, w, c, x, g, q, y, r, z, A, I, B, J, C, D, d int32
	var K, E, L, s int32
	h = 0
	if l0 == h {
		s = h
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0+636)))
	if F != 0 {
		s = h
		goto a
	}
	if -1 < l1 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l0+304))) = 1
	return 0
k:
	*(*int32)(unsafe.Add(a, uint32(l0+304))) = 1
	return 0
a:
	return s
j:
	G = *(*int32)(unsafe.Add(a, uint32(l0+520)))
	switch G + -2 {
	case 0:
		goto l
	case 1:
		goto m
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = l1
	i = 0
	e = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	if e == i {
		j = i
		goto c
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	if t == 0 {
		j = i
		goto c
	}
	j = e - t
c:
	if j < l1 {
		goto n
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if H != 0 {
		goto d
	}
n:
	k = 0
	l = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	if l == k {
		n = k
		goto e
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	if u == 0 {
		n = k
		goto e
	}
	n = l - u
e:
	o = n + l1
	if -1 < o {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l0+304))) = 1
	return 0
l:
	*(*int32)(unsafe.Add(a, uint32(l0+304))) = 36
	return 0
m:
	*(*int32)(unsafe.Add(a, uint32(l0+304))) = 33
	return 0
d:
	L = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	s = L
	goto a
o:
	p = 0
	f = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	if f == p {
		b = p
		goto f
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if v == 0 {
		b = p
		goto f
	}
	b = f - v
f:
	w = 1024
	if b < w {
		goto p
	}
	c = w
q:
	if !(c <= o^2147483647) {
		*(*int32)(unsafe.Add(a, uint32(l0+304))) = 1
		return 0
	}
	x = c + o
	g = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if g == 0 {
		goto b
	}
	q = e - g
	if f == 0 {
		goto g
	}
	if e != 0 {
		goto r
	}
	y = 0
s:
	if y < x {
		goto g
	}
	if b < 1025 {
		goto h
	}
	r = b - c
	z = l - f + c
	if z == 0 {
		goto t
	}
	base.MemoryCopy(m, g, g+r, z)
t:
	A = l0 + 28
	I = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(A))) = I - r
	B = l0 + 24
	J = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(B))) = J - r
h:
	*(*int32)(unsafe.Add(a, uint32(l0+316))) = 0
	*(*int64)(unsafe.Add(a, uint32(l0+308))) = 0
	goto d
p:
	c = b
	goto q
i:
	D = C
u:
	d = D << 1
	if x <= d {
		goto v
	}
	if 0 < d {
		D = d
		goto u
	}
v:
	if 0 < d {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(l0+304))) = 1
	return 0
b:
	C = 1024
	goto i
g:
	if e == 0 {
		goto b
	}
	if q != 0 {
		C = q
		goto i
	}
	goto b
r:
	y = q
	goto s
w:
	K = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	E = m.T0[K].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	if E == 0 {
		goto k
	}
	Fn8302(m, l0, E, d, c)
	a = m.M
	goto h
}
func Fn8682(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var D, b, q, E, F, r, e, c, f, h, s, t, G, H, I, u int32
	var J, v, w, K, L, i, x, N, j, n, O, k, o, P, y, p int32
	var Q, z, R, A, B, S, T, U, g, l, C, d int32
	D = m.G0
	b = D - 16
	m.G0 = b
	if l3&1 != 0 {
		goto c
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	if q != 0 {
		goto d
	}
	d = 0
a:
	m.G0 = b + 16
	return d
d:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	e = l2
	c = q
	f = 0
e:
	h = e + 1
	if -1 < base.I32_extend8_s(c) {
		goto f
	}
	s = c & 255
	if s == 128 {
		goto g
	}
	if s != 192 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(b))) = l0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 1610612768
	t = l3 + f<<3
	G = *(*int32)(unsafe.Add(a, uint32(t)))
	H = *(*int32)(unsafe.Add(a, uint32(t)+4))
	I = m.T0[H].(func(*base.Module, int32, int32) int32)(m, G, b)
	a = m.M
	if I == 0 {
		goto i
	}
	d = 1
	goto a
c:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	F = m.T0[E].(func(*base.Module, int32, int32, int32) int32)(m, l0, l2, int32(uint32(l3)>>1))
	a = m.M
	d = F
	goto a
j:
	d = 0
	goto a
b:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if C != 0 {
		e = g
		c = C
		f = l
		goto e
	}
	goto j
h:
	if c&1 == 0 {
		i = h
		x = 1610612768
		goto k
	}
	L = *(*int32)(unsafe.Add(a, uint32(e)+1))
	i = e + 5
	x = L
k:
	if c&2 != 0 {
		goto l
	}
	j = i
	n = 0
m:
	if c&4 != 0 {
		goto n
	}
	k = j
	o = 0
o:
	if c&8 != 0 {
		goto p
	}
	y = k
	p = f
q:
	if c&16 == 0 {
		z = n
		goto r
	}
	Q = int32(*(*uint16)(unsafe.Add(a, uint32(l3+n&65535<<3)+4)))
	z = Q
r:
	if c&32 == 0 {
		A = o
		goto s
	}
	R = int32(*(*uint16)(unsafe.Add(a, uint32(l3+o&65535<<3)+4)))
	A = R
s:
	*(*uint16)(unsafe.Add(a, uint32(b)+14)) = uint16(A)
	*(*uint16)(unsafe.Add(a, uint32(b)+12)) = uint16(z)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(b))) = l0
	B = l3 + p<<3
	S = *(*int32)(unsafe.Add(a, uint32(B)))
	T = *(*int32)(unsafe.Add(a, uint32(B)+4))
	U = m.T0[T].(func(*base.Module, int32, int32) int32)(m, S, b)
	a = m.M
	if U == 0 {
		goto t
	}
	d = 1
	goto a
i:
	g = h
	l = f + 1
	goto b
g:
	v = e + 3
	w = int32(*(*uint16)(unsafe.Add(a, uint32(e)+1)))
	K = m.T0[r].(func(*base.Module, int32, int32, int32) int32)(m, l0, v, w)
	a = m.M
	if K != 0 {
		goto u
	}
	g = v + w
	l = f
	goto b
f:
	u = c & 255
	J = m.T0[r].(func(*base.Module, int32, int32, int32) int32)(m, l0, h, u)
	a = m.M
	if J == 0 {
		g = h + u
		l = f
		goto b
	}
	d = 1
	goto a
u:
	d = 1
	goto a
l:
	N = int32(*(*uint16)(unsafe.Add(a, uint32(i))))
	j = i + 2
	n = N
	goto m
n:
	O = int32(*(*uint16)(unsafe.Add(a, uint32(j))))
	k = j + 2
	o = O
	goto o
p:
	P = int32(*(*uint16)(unsafe.Add(a, uint32(k))))
	y = k + 2
	p = P
	goto q
t:
	g = y
	l = p + 1
	goto b
}
func Fn8760(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var F, b, x, y, g, h, i, j, G, H, I, J, K, p, q, L int32
	var N, z, O, P, Q, d, r, R, k, s, S, T, l, U, A, e int32
	var t, u, V, n, v, W, X, o, Y, B, f, w, C, Z, c int32
	var aa, ab, ac, D int64
	var E float64
	F = m.G0
	b = F - 80
	m.G0 = b
	Fn8853(m, b+24, l2)
	a = m.M
	x = 1
	y = int32(*(*uint8)(unsafe.Add(a, uint32(b)+43)))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(b)+42)))
	h = int32(*(*uint8)(unsafe.Add(a, uint32(b)+41)))
	i = int32(*(*uint8)(unsafe.Add(a, uint32(b)+40)))
	j = *(*int32)(unsafe.Add(a, uint32(b)+36))
	G = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if G != x {
		goto e
	}
	aa = *(*int64)(unsafe.Add(a, uint32(b)+44))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+52))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = ab
	H = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = H
	I = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*uint8)(unsafe.Add(a, uint32(l0)+19)) = uint8(y)
	*(*uint8)(unsafe.Add(a, uint32(l0)+18)) = uint8(g)
	*(*uint8)(unsafe.Add(a, uint32(l0)+17)) = uint8(h)
	*(*uint8)(unsafe.Add(a, uint32(l0)+16)) = uint8(i)
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = I
	C = x
f:
	*(*int32)(unsafe.Add(a, uint32(l0))) = C
	m.G0 = b + 80
	return
g:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	Z = m.G0
	c = Z - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(c))) = 20089860
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 19589428
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b + 79
	D = 32
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = base.I64_extend_i32_u(int32(4626))<<(uint(D)%64) | base.I64_extend_i32_u(c+8)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = base.I64_extend_i32_u(int32(4606))<<(uint(D)%64) | base.I64_extend_i32_u(c)
	Fn8594(m, 16780435, c+16, 20089916)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	*(*uint8)(unsafe.Add(a, uint32(b)+23)) = uint8(y)
	*(*uint8)(unsafe.Add(a, uint32(b)+22)) = uint8(g)
	*(*uint8)(unsafe.Add(a, uint32(b)+21)) = uint8(h)
	*(*uint8)(unsafe.Add(a, uint32(b)+20)) = uint8(i)
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = j
	ac = *(*int64)(unsafe.Add(a, uint32(b)+28))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ac
	switch l1 & 255 {
	default:
	case 1:
		goto k
	case 2:
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 19618064
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + 64
	J = Fn8850(m, b+8, b+24)
	a = m.M
	if J != 0 {
		goto j
	}
	K = *(*int32)(unsafe.Add(a, uint32(b)+64))
	p = *(*int32)(unsafe.Add(a, uint32(b)+68))
	q = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if -1 < q {
		goto m
	}
	L = 0
	N = *(*int32)(unsafe.Add(a, _consts[64]))
	Fn4116(m, N, 16907809)
	a = m.M
	d = L
a:
	if d == 0 {
		goto i
	}
	if K != 0 {
		Fn12726(m, p)
		a = m.M
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = d
b:
	C = 0
	goto f
l:
	E = float64(1000)
	u = 255
	V = 0
	n = *(*int32)(unsafe.Add(a, _consts[7]))
	v = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[21])))
	if v == V {
		goto n
	}
	W = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[21]))) = W
	X = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[22]))) = X + -1
	f = v
c:
	Fn2197(m, f)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(f+8))) = base.F64_add(base.F64_div(base.F64_convert_i32_u(j), E), base.F64_add(base.F64_add(base.F64_mul(base.F64_convert_i32_u(i&u), float64(3.6e+06)), base.F64_mul(base.F64_convert_i32_u(h&u), float64(60000))), base.F64_mul(base.F64_convert_i32_u(g&u), E)))
	w = f
o:
	if w == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = w
	goto b
k:
	r = 255
	R = 0
	k = *(*int32)(unsafe.Add(a, _consts[7]))
	s = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[21])))
	if s == R {
		goto p
	}
	S = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[21]))) = S
	T = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[22]))) = T + -1
	e = s
d:
	Fn2197(m, e)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(e+8))) = base.F64_add(base.F64_div(base.F64_convert_i32_u(j), float64(1e+06)), base.F64_add(base.F64_add(base.F64_mul(base.F64_convert_i32_u(i&r), float64(3600)), base.F64_mul(base.F64_convert_i32_u(h&r), float64(60))), base.F64_convert_i32_u(g&r)))
	t = e
q:
	if t == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = t
	goto b
m:
	if p != 0 {
		z = 0
		O = Fn3050(m, p, q, 1, z, z)
		a = m.M
		d = O
		goto a
	}
	if q == 0 {
		d = 20275416
		goto a
	}
	P = 0
	Q = *(*int32)(unsafe.Add(a, _consts[64]))
	Fn4116(m, Q, 16907861)
	a = m.M
	d = P
	goto a
p:
	l = Fn2372(m, 16)
	a = m.M
	if l == 0 {
		U = Fn4137(m)
		a = m.M
		t = U
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(l+4))) = 20182860
	A = *(*int32)(unsafe.Add(a, _consts[23]))
	if 1073741823 < A {
		e = l
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[23])) = A + 1
	e = l
	goto d
n:
	o = Fn2372(m, 16)
	a = m.M
	if o == 0 {
		Y = Fn4137(m)
		a = m.M
		w = Y
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(o+4))) = 20182860
	B = *(*int32)(unsafe.Add(a, _consts[23]))
	if 1073741823 < B {
		f = o
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[23])) = B + 1
	f = o
	goto c
}
func Fn8866(m *base.Module, l0 int32) {
	a := m.M
	var S, T, o, p, q, b, r, U, V, s, t, l, u, k, W, X int32
	var v, w, x, Y, y, c, Z, aa, z, A, ab, ac, d, ad, ae, B int32
	var C, D, af, ag, n, E, ah, e, ai, aj, F, G, f, ak, al, H int32
	var I, g, am, an, J, K, h, ao, ap, L, N, i, aq, ar, O, P int32
	var j, as, at, Q, R int32
	S = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	if !(S < 1) {
		T = *(*int32)(unsafe.Add(a, uint32(l0)+164))
		Fn12726(m, T)
		a = m.M
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+148))
	p = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	if p == 0 {
		goto l
	}
	q = p
	b = o
m:
	r = *(*int32)(unsafe.Add(a, uint32(b)))
	if r == 2 {
		goto i
	}
	if r != 0 {
		goto n
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if U == 0 {
		goto i
	}
	V = *(*int32)(unsafe.Add(a, uint32(b)+8))
	y = V
o:
	Fn12725(m, y)
	a = m.M
i:
	c = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if c == 0 {
		goto a
	}
	Z = 0
	aa = *(*int32)(unsafe.Add(a, _consts[135]))
	if Z < aa {
		goto p
	}
	Fn8601(m, c)
	a = m.M
a:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if ab < 1 {
		goto q
	}
	ac = *(*int32)(unsafe.Add(a, uint32(b)+20))
	Fn12725(m, ac)
	a = m.M
q:
	d = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if d == 0 {
		goto b
	}
	ad = 0
	ae = *(*int32)(unsafe.Add(a, _consts[135]))
	if ad < ae {
		goto r
	}
	Fn8601(m, d)
	a = m.M
s:
	D = q + -1
	if D != 0 {
		q = D
		b = b + 36
		goto m
	}
l:
	af = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	if af != 0 {
		Fn12726(m, o)
		a = m.M
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l0)))
	if ag == 0 {
		goto k
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if n == 0 {
		goto k
	}
	E = n << 3
	if E+n != -17 {
		ah = *(*int32)(unsafe.Add(a, uint32(l0)+8))
		Fn12726(m, ah-E+-8)
		a = m.M
	}
k:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+176))
	if e == 0 {
		goto c
	}
	ai = 0
	aj = *(*int32)(unsafe.Add(a, _consts[135]))
	if ai < aj {
		goto t
	}
	Fn8601(m, e)
	a = m.M
c:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	if f == 0 {
		goto d
	}
	ak = 0
	al = *(*int32)(unsafe.Add(a, _consts[135]))
	if ak < al {
		goto u
	}
	Fn8601(m, f)
	a = m.M
d:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	if g == 0 {
		goto e
	}
	am = 0
	an = *(*int32)(unsafe.Add(a, _consts[135]))
	if am < an {
		goto v
	}
	Fn8601(m, g)
	a = m.M
e:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+188))
	if h == 0 {
		goto f
	}
	ao = 0
	ap = *(*int32)(unsafe.Add(a, _consts[135]))
	if ao < ap {
		goto w
	}
	Fn8601(m, h)
	a = m.M
f:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+192))
	if i == 0 {
		goto g
	}
	aq = 0
	ar = *(*int32)(unsafe.Add(a, _consts[135]))
	if aq < ar {
		goto x
	}
	Fn8601(m, i)
	a = m.M
g:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+196))
	if j == 0 {
		goto h
	}
	as = 0
	at = *(*int32)(unsafe.Add(a, _consts[135]))
	if as < at {
		goto y
	}
	Fn8601(m, j)
	a = m.M
	return
n:
	s = *(*int32)(unsafe.Add(a, uint32(b)+8))
	t = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if t == 0 {
		goto z
	}
	l = s
	u = t
A:
	k = *(*int32)(unsafe.Add(a, uint32(l)))
	W = 0
	X = *(*int32)(unsafe.Add(a, _consts[135]))
	if W < X {
		goto B
	}
	Fn8601(m, k)
	a = m.M
j:
	x = u + -1
	if x != 0 {
		l = l + 4
		u = x
		goto A
	}
z:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if Y == 0 {
		goto i
	}
	y = s
	goto o
B:
	v = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < v {
		goto j
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = w
	if w != 0 {
		goto j
	}
	Fn2144(m, k)
	a = m.M
	goto j
p:
	z = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < z {
		goto a
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = A
	if A != 0 {
		goto a
	}
	Fn2144(m, c)
	a = m.M
	goto a
b:
	goto s
r:
	B = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < B {
		goto b
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = C
	if C != 0 {
		goto b
	}
	Fn2144(m, d)
	a = m.M
	goto b
t:
	F = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < F {
		goto c
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = G
	if G != 0 {
		goto c
	}
	Fn2144(m, e)
	a = m.M
	goto c
u:
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < H {
		goto d
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = I
	if I != 0 {
		goto d
	}
	Fn2144(m, f)
	a = m.M
	goto d
v:
	J = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < J {
		goto e
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = K
	if K != 0 {
		goto e
	}
	Fn2144(m, g)
	a = m.M
	goto e
w:
	L = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < L {
		goto f
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = N
	if N != 0 {
		goto f
	}
	Fn2144(m, h)
	a = m.M
	goto f
x:
	O = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < O {
		goto g
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = P
	if P != 0 {
		goto g
	}
	Fn2144(m, i)
	a = m.M
	goto g
h:
	return
y:
	Q = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < Q {
		goto h
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = R
	if R != 0 {
		goto h
	}
	Fn2144(m, j)
	a = m.M
	goto h
}
func Fn8953(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	a := m.M
	var F, b, G, H, I, J, e, f, K, o, L, N, O, p, P, Q int32
	var g, R, c, h, S, d, q, T, i, U, V, W, j, r, s, t int32
	var u, k, l, v, w, x, y, z, A, B, C int32
	var X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah, ai, D, E, aj, ak int64
	var al, am, an, n int64
	F = m.G0
	b = F - 48
	m.G0 = b
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Fn8921(m, b+8, G, H, l2, l4)
	a = m.M
	I = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if I != 1 {
		goto i
	}
	X = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0))) = 1
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aa
a:
	m.G0 = b + 48
	return
i:
	J = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if J != 1 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)+20))
	f = *(*int32)(unsafe.Add(a, uint32(b)+16))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+194)))
	o = *(*int32)(unsafe.Add(a, uint32(l3)))
	if K&base.B2i32(o == 20198636) != 0 {
		goto e
	}
	L = *(*int32)(unsafe.Add(a, uint32(l5)))
	if o == L {
		goto e
	}
	N = *(*int32)(unsafe.Add(a, uint32(l4)+164))
	*(*int32)(unsafe.Add(a, uint32(l4)+164)) = e
	O = *(*int32)(unsafe.Add(a, uint32(l4)+160))
	*(*int32)(unsafe.Add(a, uint32(l4)+160)) = f
	p = 8
	P = *(*int32)(unsafe.Add(a, uint32(l6)))
	Fn8828(m, b+p, P+p, l3, l4)
	a = m.M
	Q = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if Q != 1 {
		goto j
	}
	ab = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ae
	n = 1
f:
	*(*int64)(unsafe.Add(a, uint32(l0))) = n
	k = *(*int32)(unsafe.Add(a, uint32(l4)+160))
	*(*int32)(unsafe.Add(a, uint32(l4)+160)) = O
	l = *(*int32)(unsafe.Add(a, uint32(l4)+164))
	*(*int32)(unsafe.Add(a, uint32(l4)+164)) = N
	if k == 0 {
		goto c
	}
	v = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < v {
		goto c
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = w
	if w != 0 {
		goto c
	}
	Fn2144(m, k)
	a = m.M
c:
	if l == 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < x {
		goto a
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = y
	if y != 0 {
		goto a
	}
	Fn2144(m, l)
	a = m.M
	goto a
b:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto a
e:
	if f == 0 {
		goto d
	}
	z = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < z {
		goto d
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = A
	if A != 0 {
		goto d
	}
	Fn2144(m, f)
	a = m.M
d:
	if e == 0 {
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < B {
		goto b
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = C
	if C != 0 {
		goto b
	}
	Fn2144(m, e)
	a = m.M
	goto b
j:
	g = b + 8
	R = *(*int32)(unsafe.Add(a, uint32(l7)))
	c = *(*int32)(unsafe.Add(a, uint32(l2)))
	h = *(*int32)(unsafe.Add(a, uint32(b)+12))
	S = m.G0
	d = S - 48
	m.G0 = d
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < q {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = q + 1
k:
	T = Fn1807(m, R, c, h)
	a = m.M
	if -1 < T {
		D = 0
		goto l
	}
	i = Fn4125(m)
	a = m.M
	if i == 0 {
		goto m
	}
	U = *(*int32)(unsafe.Add(a, uint32(i)+4))
	V = *(*int32)(unsafe.Add(a, _consts[136]))
	if V == 2 {
		goto n
	}
	Fn8564(m, d+47)
	a = m.M
n:
	W = *(*int32)(unsafe.Add(a, _consts[137]))
	if U == W {
		goto o
	}
	Fn8565(m, d+8, i)
	a = m.M
p:
	j = d + 8
	af = *(*int64)(unsafe.Add(a, uint32(j)+24))
	*(*int64)(unsafe.Add(a, uint32(g)+32)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(j)+16))
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(j)+8))
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(j)))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = ai
	D = 1
l:
	*(*int64)(unsafe.Add(a, uint32(g))) = D
	r = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < r {
		goto g
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = s
	if s != 0 {
		goto g
	}
	Fn2144(m, h)
	a = m.M
g:
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < t {
		goto h
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = u
	if u != 0 {
		goto h
	}
	Fn2144(m, c)
	a = m.M
h:
	m.G0 = d + 48
	E = 1
	aj = *(*int64)(unsafe.Add(a, uint32(b)+8))
	if aj != E {
		goto q
	}
	ak = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = an
	n = E
	goto f
o:
	Fn8570(m, i)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	Fn8566(m, d+8)
	a = m.M
	goto p
q:
	n = 0
	goto f
}
func Fn8963(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var J, b, K, e, L, p, N, O, d, q, r, P, s, Q, t, R int32
	var u, S, v, T, U, w, h, V, W, x, X, Y, y, i, Z, aa int32
	var ab, ac, f, z, A, ad, ae, af, ag, j, B, ah, C, c, ai, g int32
	var k, D, l, E, aj, ak, F, G, n, H, I, o int32
	var al, am, an, ao, ap, aq, ar, as, at, au, av, aw, ax, ay, az, aA int64
	var aB, aC int64
	J = m.G0
	b = J - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 7
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 19580388
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 11
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 19582823
	K = *(*int32)(unsafe.Add(a, _consts[138]))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = b + 16
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = b + 127
	if K != 2 {
		goto d
	}
	w = 20539416
e:
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	V = *(*int32)(unsafe.Add(a, uint32(w)))
	W = *(*int32)(unsafe.Add(a, _consts[0]))
	x = Fn586(m, W, h, V)
	a = m.M
	if -1 < x {
		goto f
	}
	X = 0
	Y = *(*int32)(unsafe.Add(a, _consts[0]))
	y = Y + 88
	i = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(y))) = X
	if i == 0 {
		goto g
	}
	Z = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aa = *(*int32)(unsafe.Add(a, _consts[136]))
	if aa == 2 {
		goto h
	}
	ab = 0
	ac = m.G0
	f = ac - 16
	m.G0 = f
	z = *(*int32)(unsafe.Add(a, _consts[135]))
	*(*int32)(unsafe.Add(a, _consts[135])) = ab
	A = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = A
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = b + 127
	ad = *(*int32)(unsafe.Add(a, _consts[136]))
	if ad != 2 {
		goto i
	}
	Fn4273(m, A)
	a = m.M
	ae = 0
	*(*int32)(unsafe.Add(a, _consts[135])) = z
	af = int32(*(*uint8)(unsafe.Add(a, _consts[140])))
	if af == ae {
		goto c
	}
	Fn8563(m)
	a = m.M
c:
	m.G0 = f + 16
h:
	ag = *(*int32)(unsafe.Add(a, _consts[137]))
	if Z == ag {
		goto j
	}
	j = b + 88
	B = 0
	ah = m.G0
	C = 48
	c = ah - C
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = i
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(B)
	*(*uint8)(unsafe.Add(a, uint32(c)+36)) = uint8(B)
	ai = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+47)) = uint8(ai)
	Fn11411(m, c+36, c+47)
	a = m.M
	ar = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = as
	at = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = at
	au = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(j))) = au
	m.G0 = c + C
k:
	l = b + 88
	av = *(*int64)(unsafe.Add(a, uint32(l)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(l)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(l)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ay
l:
	o = 1
a:
	*(*int32)(unsafe.Add(a, uint32(l0))) = o
	m.G0 = b + 128
	return
m:
	Fn11121(m, 8, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	Fn8570(m, i)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l1
	o = 0
	goto a
o:
	az = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aC
	goto l
d:
	e = b + 24
	L = 20539412
	p = b + 68
	N = 0
	O = m.G0
	d = O - 64
	m.G0 = d
	q = *(*int32)(unsafe.Add(a, _consts[135]))
	*(*int32)(unsafe.Add(a, _consts[135])) = N
	r = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = r
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = q
	al = *(*int64)(unsafe.Add(a, uint32(p)))
	*(*int64)(unsafe.Add(a, uint32(d))) = al
	P = *(*int32)(unsafe.Add(a, uint32(p)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = P
	s = 20539416
	Q = *(*int32)(unsafe.Add(a, _consts[138]))
	if Q != 2 {
		goto p
	}
	t = 0
	*(*int32)(unsafe.Add(a, uint32(e))) = t
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = s
	Fn4273(m, r)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[135])) = q
	R = int32(*(*uint8)(unsafe.Add(a, _consts[140])))
	if R == t {
		goto b
	}
	Fn8563(m)
	a = m.M
b:
	m.G0 = d + 64
	T = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if T != 0 {
		goto o
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+28))
	w = U
	goto e
p:
	Fn9145(m, d+24, L, d)
	a = m.M
	am = *(*int64)(unsafe.Add(a, uint32(d)+24))
	if am == 1 {
		an = *(*int64)(unsafe.Add(a, uint32(d)+56))
		*(*int64)(unsafe.Add(a, uint32(e)+32)) = an
		ao = *(*int64)(unsafe.Add(a, uint32(d)+48))
		*(*int64)(unsafe.Add(a, uint32(e)+24)) = ao
		ap = *(*int64)(unsafe.Add(a, uint32(d)+40))
		*(*int64)(unsafe.Add(a, uint32(e)+16)) = ap
		aq = *(*int64)(unsafe.Add(a, uint32(d)+32))
		*(*int64)(unsafe.Add(a, uint32(e)+8)) = aq
		*(*int32)(unsafe.Add(a, uint32(e))) = 1
		goto b
	}
	u = 0
	*(*int32)(unsafe.Add(a, uint32(e))) = u
	S = *(*int32)(unsafe.Add(a, _consts[139]))
	if S != 0 {
		goto q
	}
	v = u
r:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = v
	goto b
q:
	v = s
	goto r
f:
	if x == 1 {
		goto s
	}
	E = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = E
	o = E
	goto a
g:
	g = b + 88
	k = Fn12722(m, 8)
	a = m.M
	if k != 0 {
		goto t
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	Fn11406(m, f+4)
	a = m.M
	goto c
t:
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(k))) = 19765396
	D = 0
	*(*uint8)(unsafe.Add(a, uint32(g)+28)) = uint8(D)
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = k
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(D)
	goto k
s:
	aj = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(aj)+87)))
	if ak&32 != 0 {
		goto n
	}
	F = *(*int32)(unsafe.Add(a, _consts[141]))
	if 1073741823 < F {
		goto u
	}
	*(*int32)(unsafe.Add(a, _consts[141])) = F + 1
u:
	G = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < G {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = G + 1
v:
	n = Fn12723(m, 8)
	a = m.M
	if n == 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = 20190240
	*(*int32)(unsafe.Add(a, uint32(n))) = h
	H = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(H)
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 19765972
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = n
	I = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = I
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(H)
	o = I
	goto a
}
func Fn8968(m *base.Module, l0 int32) {
	a := m.M
	var c, b, h, t, d, i, j, k, u, v, w, x, S, y, e, l int32
	var n, o, z, A, B, C, D, f, p, q, E, F, G, H, I, J int32
	var K, L, g, r, s, N, O, P, Q, R int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	b = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	if b == h {
	} else {
		if 16 < uint32(c) {
			S = *(*int32)(unsafe.Add(a, uint32(l0)+8))
			y = b
			e = S + b<<3
			for {
				l = y + 1
				*(*int32)(unsafe.Add(a, uint32(l0)+136)) = l
				n = *(*int32)(unsafe.Add(a, uint32(e+4)))
				o = *(*int32)(unsafe.Add(a, uint32(e)))
				z = *(*int32)(unsafe.Add(a, uint32(o)))
				if 1073741823 < z {
				} else {
					A = z + -1
					*(*int32)(unsafe.Add(a, uint32(o))) = A
					if A != 0 {
					} else {
						Fn2144(m, o)
						a = m.M
					}
				}
				B = *(*int32)(unsafe.Add(a, uint32(n)))
				if 1073741823 < B {
				} else {
					C = B + -1
					*(*int32)(unsafe.Add(a, uint32(n))) = C
					if C != 0 {
					} else {
						Fn2144(m, n)
						a = m.M
					}
				}
				if h != l {
					y = l
					e = e + 8
					continue
				}
				break
				break
			}
		} else {
			t = b
			d = b<<3 + l0 + 8
			for {
				i = t + 1
				*(*int32)(unsafe.Add(a, uint32(l0)+136)) = i
				j = *(*int32)(unsafe.Add(a, uint32(d)))
				k = *(*int32)(unsafe.Add(a, uint32(d+-4)))
				u = *(*int32)(unsafe.Add(a, uint32(k)))
				if 1073741823 < u {
				} else {
					v = u + -1
					*(*int32)(unsafe.Add(a, uint32(k))) = v
					if v != 0 {
					} else {
						Fn2144(m, k)
						a = m.M
					}
				}
				w = *(*int32)(unsafe.Add(a, uint32(j)))
				if 1073741823 < w {
				} else {
					x = w + -1
					*(*int32)(unsafe.Add(a, uint32(j))) = x
					if x != 0 {
					} else {
						Fn2144(m, j)
						a = m.M
					}
				}
				if h != i {
					t = i
					d = d + 8
					continue
				}
				break
				break
			}
		}
	}
	if 16 < uint32(c) {
		J = *(*int32)(unsafe.Add(a, uint32(l0)+8))
		K = *(*int32)(unsafe.Add(a, uint32(l0)+4))
		if K == 0 {
		} else {
			L = K
			g = J
			for {
				r = *(*int32)(unsafe.Add(a, uint32(g+4)))
				s = *(*int32)(unsafe.Add(a, uint32(g)))
				N = *(*int32)(unsafe.Add(a, uint32(s)))
				if 1073741823 < N {
				} else {
					O = N + -1
					*(*int32)(unsafe.Add(a, uint32(s))) = O
					if O != 0 {
					} else {
						Fn2144(m, s)
						a = m.M
					}
				}
				P = *(*int32)(unsafe.Add(a, uint32(r)))
				if 1073741823 < P {
				} else {
					Q = P + -1
					*(*int32)(unsafe.Add(a, uint32(r))) = Q
					if Q != 0 {
					} else {
						Fn2144(m, r)
						a = m.M
					}
				}
				R = L + -1
				if R != 0 {
					L = R
					g = g + 8
					continue
				}
				break
				break
			}
		}
		Fn12726(m, J)
		a = m.M
	} else {
		if c == 0 {
		} else {
			D = c
			f = l0 + 8
			for {
				p = *(*int32)(unsafe.Add(a, uint32(f)))
				q = *(*int32)(unsafe.Add(a, uint32(f+-4)))
				E = *(*int32)(unsafe.Add(a, uint32(q)))
				if 1073741823 < E {
				} else {
					F = E + -1
					*(*int32)(unsafe.Add(a, uint32(q))) = F
					if F != 0 {
					} else {
						Fn2144(m, q)
						a = m.M
					}
				}
				G = *(*int32)(unsafe.Add(a, uint32(p)))
				if 1073741823 < G {
				} else {
					H = G + -1
					*(*int32)(unsafe.Add(a, uint32(p))) = H
					if H != 0 {
					} else {
						Fn2144(m, p)
						a = m.M
					}
				}
				I = D + -1
				if I != 0 {
					D = I
					f = f + 8
					continue
				}
				break
				break
			}
		}
	}
	return
}
func Fn9796(m *base.Module, l0 int32) {
	a := m.M
	var N, O, P, Q, o, p, q, c, r, s, d, R, t, u, S, g int32
	var v, h, w, i, j, k, x, y, z, A, l, B, C, D, E, e int32
	var T, F, G, H, U, V, W, X, Y, Z, aa, ab, ac, ad, ae, af int32
	var ag, ah, b, I, ai, J int32
	var aj, n, ak, K, L, f int64
	N = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	if N == 0 {
	} else {
		O = *(*int32)(unsafe.Add(a, uint32(l0)+120))
		Fn12726(m, O)
		a = m.M
	}
	P = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	if P == 0 {
	} else {
		Q = *(*int32)(unsafe.Add(a, uint32(l0)+132))
		Fn12726(m, Q)
		a = m.M
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	p = *(*int32)(unsafe.Add(a, uint32(l0)+148))
	if p == 0 {
	} else {
		q = p
		c = o
		for {
			r = *(*int32)(unsafe.Add(a, uint32(c)))
			s = *(*int32)(unsafe.Add(a, uint32(r)))
			*(*int32)(unsafe.Add(a, uint32(r))) = s + -1
			if s != 1 {
			} else {
				d = *(*int32)(unsafe.Add(a, uint32(c)))
				R = *(*int32)(unsafe.Add(a, uint32(c+4)))
				if d == -1 {
				} else {
					t = *(*int32)(unsafe.Add(a, uint32(d)+4))
					*(*int32)(unsafe.Add(a, uint32(d)+4)) = t + -1
					if t != 1 {
					} else {
						if uint32(R+11) < 4 {
						} else {
							Fn12725(m, d)
							a = m.M
						}
					}
				}
			}
			u = q + -1
			if u != 0 {
				q = u
				c = c + 8
				continue
			}
			break
			break
		}
	}
	S = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	if S == 0 {
	} else {
		Fn12726(m, o)
		a = m.M
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if g == 0 {
	} else {
		v = *(*int32)(unsafe.Add(a, uint32(l0)+12))
		if v == 0 {
		} else {
			h = *(*int32)(unsafe.Add(a, uint32(l0)))
			aj = *(*int64)(unsafe.Add(a, uint32(h)))
			w = v
			i = h + 8
			j = h
			n = (aj ^ -1) & -9187201950435737472
			for {
				if n != 0 {
					A = i
					l = j
					f = n
				} else {
					k = i
					x = j
					for {
						y = k + 8
						z = x + -96
						ak = *(*int64)(unsafe.Add(a, uint32(k)))
						K = -9187201950435737472
						L = ak & K
						if L == K {
							k = y
							x = z
							continue
						}
						break
						break
					}
					A = y
					l = z
					f = L ^ -9187201950435737472
				}
				B = l + (0-int32(uint32(base.I32_wrap_i64(base.I64_ctz(f)))>>3))*12
				C = B + -12
				D = *(*int32)(unsafe.Add(a, uint32(C)))
				E = *(*int32)(unsafe.Add(a, uint32(D)))
				*(*int32)(unsafe.Add(a, uint32(D))) = E + -1
				if E != 1 {
				} else {
					e = *(*int32)(unsafe.Add(a, uint32(C)))
					T = *(*int32)(unsafe.Add(a, uint32(B+-8)))
					if e == -1 {
					} else {
						F = *(*int32)(unsafe.Add(a, uint32(e)+4))
						*(*int32)(unsafe.Add(a, uint32(e)+4)) = F + -1
						if F != 1 {
						} else {
							if uint32(T+11) < 4 {
							} else {
								Fn12725(m, e)
								a = m.M
							}
						}
					}
				}
				G = w + -1
				if G != 0 {
					w = G
					i = A
					j = l
					n = (f + -1) & f
					continue
				}
				break
				break
			}
		}
		H = g * 12 & -8
		if H+g == -25 {
		} else {
			U = *(*int32)(unsafe.Add(a, uint32(l0)))
			Fn12726(m, U-H+-16)
			a = m.M
		}
	}
	V = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if V == 0 {
	} else {
		W = *(*int32)(unsafe.Add(a, uint32(l0)+52))
		Fn12726(m, W)
		a = m.M
	}
	X = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if X == 0 {
	} else {
		Y = *(*int32)(unsafe.Add(a, uint32(l0)+64))
		Fn12726(m, Y)
		a = m.M
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if Z == 0 {
	} else {
		aa = *(*int32)(unsafe.Add(a, uint32(l0)+80))
		Fn12726(m, aa)
		a = m.M
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if ab == 0 {
	} else {
		ac = *(*int32)(unsafe.Add(a, uint32(l0)+92))
		Fn12726(m, ac)
		a = m.M
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	if ad == 0 {
	} else {
		ae = *(*int32)(unsafe.Add(a, uint32(l0)+156))
		Fn12726(m, ae)
		a = m.M
	}
	af = *(*int32)(unsafe.Add(a, uint32(l0)+164))
	if af == 0 {
	} else {
		ag = *(*int32)(unsafe.Add(a, uint32(l0)+168))
		Fn12726(m, ag)
		a = m.M
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if ah != 1 {
	} else {
		b = *(*int32)(unsafe.Add(a, uint32(l0)+40))
		I = *(*int32)(unsafe.Add(a, uint32(b)))
		*(*int32)(unsafe.Add(a, uint32(b))) = I + -1
		if I != 1 {
		} else {
			ai = *(*int32)(unsafe.Add(a, uint32(l0)+44))
			if b == -1 {
			} else {
				J = *(*int32)(unsafe.Add(a, uint32(b)+4))
				*(*int32)(unsafe.Add(a, uint32(b)+4)) = J + -1
				if J != 1 {
				} else {
					if uint32(ai+11) < 4 {
					} else {
						Fn12725(m, b)
						a = m.M
					}
				}
			}
		}
	}
	return
}
func Fn9939(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var u, b, h, e, i, j, v, w, x, k, y, l, n, o, z, A int32
	var p, B, C, D, E, F, G, c, f, q, r, H, I, J, K, L int32
	var N, O, P, Q, R, S, T, d, s, g, U, V, W, X, t int32
	var Y, Z, aa int64
	u = m.G0
	b = u - 48
	m.G0 = b
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	e = *(*int32)(unsafe.Add(a, uint32(h+8)))
	i = *(*int32)(unsafe.Add(a, uint32(h+4)))
	j = 1
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	x = *(*int32)(unsafe.Add(a, uint32(w)+12))
	k = m.T0[x].(func(*base.Module, int32, int32, int32) int32)(m, v, 20106744, j)
	a = m.M
	if e != 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+12)) = i
		if k != 0 {
			c = j
		} else {
			y = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
			if y&128 == 0 {
				G = Fn9300(m, b+12, l1)
				a = m.M
				c = G
			} else {
				l = 1
				n = *(*int32)(unsafe.Add(a, uint32(l1)))
				o = *(*int32)(unsafe.Add(a, uint32(l1)+4))
				z = *(*int32)(unsafe.Add(a, uint32(o)+12))
				A = m.T0[z].(func(*base.Module, int32, int32, int32) int32)(m, n, 19775650, l)
				a = m.M
				if A != 0 {
					c = l
				} else {
					p = 1
					*(*uint8)(unsafe.Add(a, uint32(b)+31)) = uint8(p)
					*(*int32)(unsafe.Add(a, uint32(b)+20)) = o
					*(*int32)(unsafe.Add(a, uint32(b)+16)) = n
					*(*int32)(unsafe.Add(a, uint32(b)+36)) = 19630584
					Y = *(*int64)(unsafe.Add(a, uint32(l1)+8))
					*(*int64)(unsafe.Add(a, uint32(b)+40)) = Y
					*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + 31
					*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + 16
					B = Fn9300(m, b+12, b+32)
					a = m.M
					if B != 0 {
						c = p
					} else {
						C = *(*int32)(unsafe.Add(a, uint32(b)+32))
						D = *(*int32)(unsafe.Add(a, uint32(b)+36))
						E = *(*int32)(unsafe.Add(a, uint32(D)+12))
						F = m.T0[E].(func(*base.Module, int32, int32, int32) int32)(m, C, 19630309, 2)
						a = m.M
						c = F
					}
				}
			}
		}
		if e == 1 {
			g = c
		} else {
			f = i + 4
			q = e<<2 + -4
			r = c
			for {
				*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
				if r&1 == 0 {
					H = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
					if H&128 == 0 {
						K = *(*int32)(unsafe.Add(a, uint32(l1)))
						L = *(*int32)(unsafe.Add(a, uint32(l1)+4))
						N = *(*int32)(unsafe.Add(a, uint32(L)+12))
						O = m.T0[N].(func(*base.Module, int32, int32, int32) int32)(m, K, 19774836, 2)
						a = m.M
						if O != 0 {
							d = 1
						} else {
							P = Fn9300(m, b+12, l1)
							a = m.M
							d = P
						}
					} else {
						Z = *(*int64)(unsafe.Add(a, uint32(l1)))
						I = 1
						*(*uint8)(unsafe.Add(a, uint32(b)+31)) = uint8(I)
						*(*int64)(unsafe.Add(a, uint32(b)+16)) = Z
						*(*int32)(unsafe.Add(a, uint32(b)+36)) = 19630584
						aa = *(*int64)(unsafe.Add(a, uint32(l1)+8))
						*(*int64)(unsafe.Add(a, uint32(b)+40)) = aa
						*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + 31
						*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + 16
						J = Fn9300(m, b+12, b+32)
						a = m.M
						if J == 0 {
							Q = *(*int32)(unsafe.Add(a, uint32(b)+32))
							R = *(*int32)(unsafe.Add(a, uint32(b)+36))
							S = *(*int32)(unsafe.Add(a, uint32(R)+12))
							T = m.T0[S].(func(*base.Module, int32, int32, int32) int32)(m, Q, 19630309, 2)
							a = m.M
							d = T
						} else {
							d = 1
						}
					}
				} else {
					d = 1
				}
				s = q + -4
				if s != 0 {
					f = f + 4
					q = s
					r = d
					continue
				}
				break
				break
			}
			g = d
		}
	} else {
		g = k
	}
	if g != 0 {
		t = 1
	} else {
		U = *(*int32)(unsafe.Add(a, uint32(l1)))
		V = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		W = *(*int32)(unsafe.Add(a, uint32(V)+12))
		X = m.T0[W].(func(*base.Module, int32, int32, int32) int32)(m, U, 20106745, 1)
		a = m.M
		t = X
	}
	m.G0 = b + 48
	return t
}
func Fn9963(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var X, b, Y, D, f, E, h, Z, aa, k, ab, ac, ad, ae, af, ag int32
	var l, ah, ai, aj, ak, al, F, G, am, H, g, I, i, an, ao, n int32
	var ap, aq, d, J, K, ar, o, as, p, at, q, au, r, av, s, aw int32
	var ax, ay, az, t, L, j, aA, e, N, O, aB, u, aC, v, aD, w int32
	var aE, x, aF, y, aG, aH, aI, aJ, P, Q, aK, c int32
	var aL, R, aM, z, S, A, T, aN, U, aO, B, V, C, W int64
	X = m.G0
	b = X - 48
	m.G0 = b
	Y = *(*int32)(unsafe.Add(a, uint32(l0)))
	if Y == -1 {
		goto d
	}
	D = 1
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	h = *(*int32)(unsafe.Add(a, uint32(E)+12))
	Z = m.T0[h].(func(*base.Module, int32, int32, int32) int32)(m, f, 19620286, 3)
	a = m.M
	if Z != 0 {
		c = D
		goto a
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if aa&128 != 0 {
		goto e
	}
	k = 1
	ab = m.T0[h].(func(*base.Module, int32, int32, int32) int32)(m, f, 19630311, k)
	a = m.M
	if ab != 0 {
		c = k
		goto a
	}
	ac = Fn9135(m, l0, l1)
	a = m.M
	if ac != 0 {
		c = k
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l1)))
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	af = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	F = ad
	G = af
f:
	am = m.T0[G].(func(*base.Module, int32, int32, int32) int32)(m, F, 19775928, 1)
	a = m.M
	c = am
a:
	m.G0 = b + 48
	return c
d:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l0 + 8
	H = 1
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	i = *(*int32)(unsafe.Add(a, uint32(I)+12))
	an = m.T0[i].(func(*base.Module, int32, int32, int32) int32)(m, g, 19620283, 3)
	a = m.M
	if an != 0 {
		c = H
		goto a
	}
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if ao&128 != 0 {
		goto g
	}
	n = 1
	ap = m.T0[i].(func(*base.Module, int32, int32, int32) int32)(m, g, 19630311, n)
	a = m.M
	if ap != 0 {
		c = n
		goto a
	}
	aq = m.G0
	d = aq - 16
	m.G0 = d
	J = *(*int32)(unsafe.Add(a, uint32(b+12)))
	K = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if K&33554432 != 0 {
		goto h
	}
	R = *(*int64)(unsafe.Add(a, uint32(J)))
	if K&67108864 != 0 {
		goto i
	}
	ar = Fn9289(m, R, l1)
	a = m.M
	s = ar
b:
	m.G0 = d + 16
	if s != 0 {
		c = n
		goto a
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l1)))
	ax = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(ax)+12))
	P = aw
	Q = ay
j:
	aK = m.T0[Q].(func(*base.Module, int32, int32, int32) int32)(m, P, 19775928, 1)
	a = m.M
	c = aK
	goto a
e:
	ag = m.T0[h].(func(*base.Module, int32, int32, int32) int32)(m, f, 19630312, 2)
	a = m.M
	if ag != 0 {
		c = D
		goto a
	}
	l = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(l)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 19630584
	aL = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aL
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + 16
	ah = Fn9135(m, l0, b+32)
	a = m.M
	if ah != 0 {
		c = l
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, uint32(b)+32))
	aj = *(*int32)(unsafe.Add(a, uint32(b)+36))
	ak = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	al = m.T0[ak].(func(*base.Module, int32, int32, int32) int32)(m, ai, 19630309, 2)
	a = m.M
	if al != 0 {
		c = l
		goto a
	}
	F = f
	G = h
	goto f
g:
	az = m.T0[i].(func(*base.Module, int32, int32, int32) int32)(m, g, 19630312, 2)
	a = m.M
	if az != 0 {
		c = H
		goto a
	}
	t = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+31)) = uint8(t)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 19630584
	aN = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aN
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + 31
	L = 16
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + L
	j = b + 32
	aA = m.G0
	e = aA - L
	m.G0 = e
	N = *(*int32)(unsafe.Add(a, uint32(b+12)))
	O = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if O&33554432 != 0 {
		goto k
	}
	U = *(*int64)(unsafe.Add(a, uint32(N)))
	if O&67108864 != 0 {
		goto l
	}
	aB = Fn9289(m, U, j)
	a = m.M
	y = aB
c:
	m.G0 = e + 16
	if y != 0 {
		c = t
		goto a
	}
	aG = *(*int32)(unsafe.Add(a, uint32(b)+32))
	aH = *(*int32)(unsafe.Add(a, uint32(b)+36))
	aI = *(*int32)(unsafe.Add(a, uint32(aH)+12))
	aJ = m.T0[aI].(func(*base.Module, int32, int32, int32) int32)(m, aG, 19630309, 2)
	a = m.M
	if aJ != 0 {
		c = t
		goto a
	}
	P = g
	Q = i
	goto j
i:
	q = 17
	A = R
m:
	au = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(A)&15)+uint32(_consts[143]))))
	*(*uint8)(unsafe.Add(a, uint32(d+q+-2))) = uint8(au)
	r = q + -1
	T = int64(uint64(A) >> 4)
	if T != 0 {
		q = r
		A = T
		goto m
	}
	av = Fn9165(m, l1, 1, 20106596, 2, d+r+-1, 17-r)
	a = m.M
	s = av
	goto b
h:
	aM = *(*int64)(unsafe.Add(a, uint32(J)))
	o = 17
	z = aM
n:
	as = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(z)&15)+uint32(_consts[142]))))
	*(*uint8)(unsafe.Add(a, uint32(d+o+-2))) = uint8(as)
	p = o + -1
	S = int64(uint64(z) >> 4)
	if S != 0 {
		o = p
		z = S
		goto n
	}
	at = Fn9165(m, l1, 1, 20106596, 2, d+p+-1, 17-p)
	a = m.M
	s = at
	goto b
l:
	w = 17
	C = U
o:
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(C)&15)+uint32(_consts[143]))))
	*(*uint8)(unsafe.Add(a, uint32(e+w+-2))) = uint8(aE)
	x = w + -1
	W = int64(uint64(C) >> 4)
	if W != 0 {
		w = x
		C = W
		goto o
	}
	aF = Fn9165(m, j, 1, 20106596, 2, e+x+-1, 17-x)
	a = m.M
	y = aF
	goto c
k:
	aO = *(*int64)(unsafe.Add(a, uint32(N)))
	u = 17
	B = aO
p:
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(B)&15)+uint32(_consts[142]))))
	*(*uint8)(unsafe.Add(a, uint32(e+u+-2))) = uint8(aC)
	v = u + -1
	V = int64(uint64(B) >> 4)
	if V != 0 {
		u = v
		B = V
		goto p
	}
	aD = Fn9165(m, j, 1, 20106596, 2, e+v+-1, 17-v)
	a = m.M
	y = aD
	goto c
}
func Fn10174(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var Q, c, R, o, i, S, T, p, j, U, k, f, e, C, v, d int32
	var q, r, s, D, V, W, w, X, x, E, F, Y, t, y, G, Z int32
	var z, aa, A, ab, B, l, u, ac, H, n, ad, g, I, J int32
	var ae, af, ag, ah, ai, aj, h, b, ak, K, L, N, O, P, al int64
	Q = m.G0
	c = Q - 64
	m.G0 = c
	R = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	o = *(*int32)(unsafe.Add(a, uint32(R)+84))
	if o&268435456 != 0 {
		goto k
	}
	i = *(*int32)(unsafe.Add(a, _consts[65]))
	if 1073741823 < i {
		p = o
		goto e
	}
	*(*int32)(unsafe.Add(a, _consts[65])) = i + 1
	if i == 1073741823 {
		p = o
		goto e
	}
	*(*int32)(unsafe.Add(a, _consts[65])) = i
	if i != 0 {
		p = o
		goto e
	}
	Fn2144(m, 20225472)
	a = m.M
	S = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	T = *(*int32)(unsafe.Add(a, uint32(S)+84))
	p = T
e:
	if p&134217728 != 0 {
		goto l
	}
	j = *(*int32)(unsafe.Add(a, _consts[144]))
	if 1073741824 <= j {
		goto f
	}
	*(*int32)(unsafe.Add(a, _consts[144])) = j + 1
	if j == 1073741823 {
		goto f
	}
	*(*int32)(unsafe.Add(a, _consts[144])) = j
	if j != 0 {
		goto f
	}
	Fn2144(m, 20154224)
	a = m.M
f:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967295
	Fn9357(m, l2)
	a = m.M
b:
	m.G0 = c + 64
	return
l:
	k = c + 4
	f = l1 + 16
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if e == 0 {
		goto i
	}
	C = e + -7
	if uint32(e) < uint32(C) {
		goto m
	}
	v = C
n:
	d = 0
o:
	q = int32(*(*uint8)(unsafe.Add(a, uint32(f+d))))
	r = base.I32_extend8_s(q)
	if r < 0 {
		goto p
	}
	if ((l1+19)&-4-f-d)&3 != 0 {
		goto q
	}
	if uint32(v) <= uint32(d) {
		l = d
		goto j
	}
	s = d
r:
	D = f + s
	V = *(*int32)(unsafe.Add(a, uint32(D+4)))
	W = *(*int32)(unsafe.Add(a, uint32(D)))
	if (V|W)&-2139062144 != 0 {
		l = s
		goto j
	}
	w = s + 8
	if uint32(w) < uint32(v) {
		s = w
		goto r
	}
	l = w
j:
	if uint32(e) <= uint32(l) {
		n = l
		goto c
	}
	u = l
s:
	ac = int32(*(*int8)(unsafe.Add(a, uint32(f+u))))
	if ac < 0 {
		n = u
		goto c
	}
	H = u + 1
	if e != H {
		u = H
		goto s
	}
i:
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(k))) = 0
t:
	ad = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if ad != 1 {
		goto u
	}
	g = Fn12723(m, 72)
	a = m.M
	if g == 0 {
		goto v
	}
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < I {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = I + 1
w:
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = l1
	J = -1
	*(*int32)(unsafe.Add(a, uint32(g))) = J
	ak = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = ak
	K = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l2)+16))
	*(*int64)(unsafe.Add(a, uint32(g)+32)) = N
	O = *(*int64)(unsafe.Add(a, uint32(l2)+24))
	*(*int64)(unsafe.Add(a, uint32(g)+40)) = O
	P = *(*int64)(unsafe.Add(a, uint32(l2)+32))
	*(*int64)(unsafe.Add(a, uint32(g)+48)) = P
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = P
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = O
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = N
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = L
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = K
	*(*int32)(unsafe.Add(a, uint32(g)+56)) = J
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = g
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	goto b
k:
	Fn9641(m, c+16, l1)
	a = m.M
	U = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if U != -1 {
		ae = *(*int64)(unsafe.Add(a, uint32(c)+48))
		*(*int64)(unsafe.Add(a, uint32(l0)+32)) = ae
		af = *(*int64)(unsafe.Add(a, uint32(c)+40))
		*(*int64)(unsafe.Add(a, uint32(l0)+24)) = af
		ag = *(*int64)(unsafe.Add(a, uint32(c)+32))
		*(*int64)(unsafe.Add(a, uint32(l0)+16)) = ag
		ah = *(*int64)(unsafe.Add(a, uint32(c)+24))
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ah
		ai = *(*int64)(unsafe.Add(a, uint32(c)+16))
		*(*int64)(unsafe.Add(a, uint32(l0))) = ai
		Fn9357(m, l2)
		a = m.M
		goto b
	}
	aj = *(*int64)(unsafe.Add(a, uint32(c)+20))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = aj
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	Fn9357(m, l2)
	a = m.M
	goto b
m:
	v = 0
	goto n
c:
	if uint32(n) < uint32(e) {
		d = n
		goto o
	}
	goto i
q:
	n = d + 1
	goto c
p:
	h = 1103806595072
	X = int32(*(*uint8)(unsafe.Add(a, uint32(q)+uint32(_consts[145]))))
	switch X + -2 {
	case 0:
		goto x
	case 1:
		goto y
	case 2:
		goto z
	default:
		b = h
	}
a:
	*(*int64)(unsafe.Add(a, uint32(k)+4)) = b | base.I64_extend_i32_u(d)
	*(*int32)(unsafe.Add(a, uint32(k))) = 1
	goto t
g:
	n = B + 1
	goto c
d:
	A = d + 2
	if uint32(e) <= uint32(A) {
		b = 0
		goto a
	}
	ab = int32(*(*int8)(unsafe.Add(a, uint32(f+A))))
	if ab <= -65 {
		B = A
		goto g
	}
	b = 2203318222848
	goto a
A:
	y = int32(*(*int8)(unsafe.Add(a, uint32(f+F))))
	switch q + -240 {
	case 0:
		goto B
	default:
	case 4:
		goto C
	}
	if 2 < uint32((r+15)&255) {
		b = h
		goto a
	}
	if y < -64 {
		goto h
	}
	b = h
	goto a
D:
	t = int32(*(*int8)(unsafe.Add(a, uint32(f+E))))
	switch q + -224 {
	case 0:
		goto E
	default:
	case 13:
		goto F
	}
	if uint32((r+31)&255) < 12 {
		goto G
	}
	if r&-2 != -18 {
		b = h
		goto a
	}
	if t < -64 {
		goto d
	}
	b = h
	goto a
H:
	Y = int32(*(*int8)(unsafe.Add(a, uint32(f+x))))
	if -65 < Y {
		b = h
		goto a
	}
	B = x
	goto g
z:
	F = d + 1
	if uint32(F) < uint32(e) {
		goto A
	}
	b = 0
	goto a
y:
	E = d + 1
	if uint32(E) < uint32(e) {
		goto D
	}
	b = 0
	goto a
x:
	x = d + 1
	if uint32(x) < uint32(e) {
		goto H
	}
	b = 0
	goto a
F:
	if -97 < t {
		b = h
		goto a
	}
	goto d
E:
	if t&-32 == -96 {
		goto d
	}
	b = h
	goto a
G:
	if t < -64 {
		goto d
	}
	b = h
	goto a
h:
	G = d + 2
	if uint32(G) < uint32(e) {
		goto I
	}
	b = 0
	goto a
C:
	if -113 < y {
		b = h
		goto a
	}
	goto h
B:
	if uint32((y+112)&255) < 48 {
		goto h
	}
	b = h
	goto a
I:
	Z = int32(*(*int8)(unsafe.Add(a, uint32(f+G))))
	if !(Z <= -65) {
		b = 2203318222848
		goto a
	}
	z = d + 3
	if uint32(e) <= uint32(z) {
		b = 0
		goto a
	}
	aa = int32(*(*int8)(unsafe.Add(a, uint32(f+z))))
	if aa < -64 {
		B = z
		goto g
	}
	b = 3302829850624
	goto a
u:
	al = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = al
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	Fn9357(m, l2)
	a = m.M
	goto b
v:
	Fn11121(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn10282(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var C, b, l, n, o, D, E, p, F, q, d, h, c, r, s, G int32
	var t, u, H, f, i, I, J, g, K, v, e, j, k int32
	var L, N, O, P, Q, w, x, y, z, A int64
	var R, B float64
	C = m.G0
	b = C - 48
	m.G0 = b
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+14)))
	if l == 2 {
		goto f
	}
	n = l
g:
	Fn10385(m, b, l3, n&1)
	a = m.M
	o = *(*int32)(unsafe.Add(a, uint32(b)))
	if o == -1 {
		goto h
	}
	L = *(*int64)(unsafe.Add(a, uint32(b)+25))
	*(*int64)(unsafe.Add(a, uint32(l0)+25)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+4))
	D = *(*int32)(unsafe.Add(a, uint32(b)+12))
	R = *(*float64)(unsafe.Add(a, uint32(b)+16))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+24)) = uint8(E)
	*(*float64)(unsafe.Add(a, uint32(l0)+16)) = R
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = D
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = O
	*(*int32)(unsafe.Add(a, uint32(l0))) = o
a:
	m.G0 = b + 48
	return
f:
	n = l1
	goto g
h:
	p = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+38)))
	switch F {
	default:
	case 1:
		goto i
	case 2:
		q = p
		goto c
	}
d:
	B = *(*float64)(unsafe.Add(a, uint32(b)+16))
	d = *(*int32)(unsafe.Add(a, uint32(b)+12))
	h = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if l2&1 == 0 {
		goto j
	}
	if h&1 != 0 {
		k = d
		goto b
	}
k:
	H = 0
	f = *(*int32)(unsafe.Add(a, _consts[7]))
	i = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[21])))
	if i == H {
		goto l
	}
	I = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[21]))) = I
	J = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[22]))) = J + -1
	e = i
e:
	Fn2197(m, e)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(e+8))) = B
	j = e
m:
	if j != 0 {
		k = j
		goto b
	}
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	*(*uint8)(unsafe.Add(a, uint32(l4)+38)) = uint8(q)
	goto d
i:
	if p&255 != 0 {
		goto d
	}
	q = 0
	goto c
b:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = k
	goto a
j:
	if h&1 != 0 {
		goto n
	}
	if uint64(base.I64_reinterpret_f64(B)<<1) < 18437736874454810624 {
		goto k
	}
o:
	c = Fn12723(m, 72)
	a = m.M
	if c == 0 {
		goto p
	}
	r = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 1073741823 < r {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = r + 1
q:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l3
	s = -1
	*(*int32)(unsafe.Add(a, uint32(c))) = s
	Q = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = Q
	G = 0
	w = *(*int64)(unsafe.Add(a, _consts[146]))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = w
	x = *(*int64)(unsafe.Add(a, _consts[147]))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = x
	y = *(*int64)(unsafe.Add(a, _consts[148]))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = y
	z = *(*int64)(unsafe.Add(a, _consts[149]))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = z
	A = *(*int64)(unsafe.Add(a, _consts[150]))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = s
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	if h == G {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < t {
		goto a
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = u
	if u != 0 {
		goto a
	}
	Fn2144(m, d)
	a = m.M
	goto a
n:
	P = *(*int64)(unsafe.Add(a, uint32(d)+8))
	if uint64(P<<1) <= 18437736874454810623 {
		k = d
		goto b
	}
	goto o
p:
	Fn11121(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	g = Fn2372(m, 16)
	a = m.M
	if g == 0 {
		K = Fn4137(m)
		a = m.M
		j = K
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(g+4))) = 20182860
	v = *(*int32)(unsafe.Add(a, _consts[23]))
	if 1073741823 < v {
		e = g
		goto e
	}
	*(*int32)(unsafe.Add(a, _consts[23])) = v + 1
	e = g
	goto e
}
func Fn10594(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var T, b, f, U, V, W, X, v, h, Y, Z, w, g, d, aa, ab int32
	var ac, p, ad, x, y, l, ae, af, z, A, n, ag, ah, B, C, o int32
	var ai, aj, D, E, F, G, e, t, ak, u, al, am, H, q, an, ao int32
	var ap, aq, i, I, J, ar, as, at, au, r, K, av, L, c, aw, ax int32
	var j, k, s, N, O, P, Q, R, S int32
	var ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL int64
	T = m.G0
	b = T - 96
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, uint32(l2)))
	U = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	W = int32(*(*uint8)(unsafe.Add(a, _consts[151])))
	if W == 3 {
		w = 20513600
		goto j
	}
	X = m.G0
	v = 16
	h = X - v
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 19602288
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = 19602256
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = 0
	Fn8573(m, b+48, 20513560, 4907, 19579846, 14, h+4)
	a = m.M
	m.G0 = h + v
	Y = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if Y != 0 {
		goto k
	}
	Z = *(*int32)(unsafe.Add(a, uint32(b)+52))
	w = Z
j:
	g = l2 + 8
	d = b + 16
	aa = *(*int32)(unsafe.Add(a, uint32(w)))
	Fn8599(m, b+48, 20217688, aa)
	a = m.M
	ab = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if ab != 1 {
		goto l
	}
	ay = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(d))) = aB
	ac = 0
	p = *(*int32)(unsafe.Add(a, uint32(g)))
	ad = *(*int32)(unsafe.Add(a, _consts[135]))
	if ac < ad {
		goto m
	}
	Fn8601(m, p)
	a = m.M
d:
	l = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if l == 0 {
		goto a
	}
	ae = 0
	af = *(*int32)(unsafe.Add(a, _consts[135]))
	if ae < af {
		goto n
	}
	Fn8601(m, l)
	a = m.M
a:
	n = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if n == 0 {
		goto b
	}
	ag = 0
	ah = *(*int32)(unsafe.Add(a, _consts[135]))
	if ag < ah {
		goto o
	}
	Fn8601(m, n)
	a = m.M
b:
	o = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if o == 0 {
		goto c
	}
	ai = 0
	aj = *(*int32)(unsafe.Add(a, _consts[135]))
	if ai < aj {
		goto p
	}
	Fn8601(m, o)
	a = m.M
q:
	F = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < F {
		goto e
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = G
	if G != 0 {
		goto e
	}
	Fn2144(m, f)
	a = m.M
e:
	aI = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aL
	S = 1
r:
	*(*int32)(unsafe.Add(a, uint32(l0))) = S
	m.G0 = b + 96
	return
s:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = u
	S = 0
	goto r
f:
	O = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < O {
		goto g
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = P
	if P != 0 {
		goto g
	}
	Fn2144(m, f)
	a = m.M
g:
	Q = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Q {
		goto h
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = R
	if R != 0 {
		goto h
	}
	Fn2144(m, e)
	a = m.M
h:
	if u != 0 {
		goto s
	}
	goto e
t:
	Fn8570(m, q)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
u:
	k = b + 16
	s = Fn12722(m, 8)
	a = m.M
	if s != 0 {
		goto v
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	ax = m.G0
	j = ax - 16
	m.G0 = j
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = 14
	*(*int32)(unsafe.Add(a, uint32(j))) = 19579846
	Fn11408(m, b+56)
	a = m.M
	Fn4155(m, 0)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(j)
	Fn8594(m, 16963262, j+8, 19765732)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	e = *(*int32)(unsafe.Add(a, uint32(b)+52))
	t = 0
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = t
	ak = *(*int32)(unsafe.Add(a, uint32(g)+16))
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = ak
	aC = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = aD
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = t
	u = Fn859(m, l1, b+52, -2147483645, t)
	a = m.M
	if u != 0 {
		goto f
	}
	al = 0
	am = *(*int32)(unsafe.Add(a, _consts[0]))
	H = am + 88
	q = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(H))) = al
	if q == 0 {
		goto u
	}
	an = *(*int32)(unsafe.Add(a, uint32(q)+4))
	ao = *(*int32)(unsafe.Add(a, _consts[136]))
	if ao == 2 {
		goto w
	}
	ap = 0
	aq = m.G0
	i = aq - 16
	m.G0 = i
	I = *(*int32)(unsafe.Add(a, _consts[135]))
	*(*int32)(unsafe.Add(a, _consts[135])) = ap
	J = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = J
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = I
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = b + 95
	ar = *(*int32)(unsafe.Add(a, _consts[136]))
	if ar != 2 {
		goto x
	}
	Fn4273(m, J)
	a = m.M
	as = 0
	*(*int32)(unsafe.Add(a, _consts[135])) = I
	at = int32(*(*uint8)(unsafe.Add(a, _consts[140])))
	if at == as {
		goto i
	}
	Fn8563(m)
	a = m.M
i:
	m.G0 = i + 16
w:
	au = *(*int32)(unsafe.Add(a, _consts[137]))
	if an == au {
		goto t
	}
	r = b + 16
	K = 0
	av = m.G0
	L = 48
	c = av - L
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = q
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(K)
	*(*uint8)(unsafe.Add(a, uint32(c)+36)) = uint8(K)
	aw = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+47)) = uint8(aw)
	Fn11411(m, c+36, c+47)
	a = m.M
	aE = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(r)+24)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(r)+16)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(r))) = aH
	m.G0 = c + L
	goto f
m:
	x = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < x {
		goto d
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = y
	if y != 0 {
		goto d
	}
	Fn2144(m, p)
	a = m.M
	goto d
n:
	z = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < z {
		goto a
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = A
	if A != 0 {
		goto a
	}
	Fn2144(m, l)
	a = m.M
	goto a
o:
	B = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < B {
		goto b
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = C
	if C != 0 {
		goto b
	}
	Fn2144(m, n)
	a = m.M
	goto b
c:
	goto q
p:
	D = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < D {
		goto c
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = E
	if E != 0 {
		goto c
	}
	Fn2144(m, o)
	a = m.M
	goto c
x:
	Fn11406(m, i+4)
	a = m.M
	goto i
v:
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(s))) = 19765396
	N = 0
	*(*uint8)(unsafe.Add(a, uint32(k)+28)) = uint8(N)
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = s
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(k))) = uint8(N)
	goto f
}
func Fn10801(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var x, b, h, j, y, z, A, B, i, k, C, D, l, E, F, n int32
	var c, G, H, o, I, J, K, f, L, p, N, q, r, O, P, g int32
	var s, t, Q, d, u, v, w, R, e int32
	var S, T, U, V, W, X, Y, Z, aa, ab, ac, ad int64
	x = m.G0
	b = x - 448
	m.G0 = b
	h = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	j = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = j + 1
	if j < 0 {
		goto e
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+29)))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+30)))
	Fn10418(m, b+216, 19579877, 27, h, l5, y, z)
	a = m.M
	A = 0
	B = *(*int32)(unsafe.Add(a, _consts[135]))
	if B <= A {
		goto f
	}
	i = *(*int32)(unsafe.Add(a, uint32(l3)))
	k = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < k {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = k + 1
g:
	C = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	D = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	l = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 1073741824 <= l {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = l + 1
h:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = i
	base.MemoryCopy(m, b, b+216, int32(200))
	E = int32(*(*uint8)(unsafe.Add(a, _consts[152])))
	if E == 3 {
		o = 20515024
		goto i
	}
	F = m.G0
	n = 16
	c = F - n
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 19601948
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 19619716
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	Fn8573(m, b+216, 20514984, 4912, 19579877, 27, c+4)
	a = m.M
	m.G0 = c + n
	G = *(*int32)(unsafe.Add(a, uint32(b)+216))
	if G != 0 {
		goto j
	}
	H = *(*int32)(unsafe.Add(a, uint32(b)+220))
	o = H
i:
	I = *(*int32)(unsafe.Add(a, uint32(o)))
	Fn8599(m, b+216, 20217688, I)
	a = m.M
	J = *(*int32)(unsafe.Add(a, uint32(b)+216))
	if J != 1 {
		goto k
	}
	S = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = V
	K = 0
	f = *(*int32)(unsafe.Add(a, uint32(b)+200))
	L = *(*int32)(unsafe.Add(a, _consts[135]))
	if K < L {
		goto l
	}
	Fn8601(m, f)
	a = m.M
b:
	r = *(*int32)(unsafe.Add(a, uint32(b)+212))
	O = 0
	P = *(*int32)(unsafe.Add(a, _consts[135]))
	if O < P {
		g = r
		goto c
	}
	Fn8601(m, r)
	a = m.M
d:
	Fn10420(m, b)
	a = m.M
m:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	W = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+220)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+228)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+236)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+244)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = ad
	Q = *(*int32)(unsafe.Add(a, uint32(b)+248))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = Q
a:
	m.G0 = b + 448
	return
j:
	R = m.G0
	e = R - 16
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 27
	*(*int32)(unsafe.Add(a, uint32(e))) = 19579877
	Fn11408(m, b+224)
	a = m.M
	Fn4155(m, 0)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(e)
	Fn8594(m, 16963262, e+8, 19765732)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Fn8594(m, 19765812, 145, 19619776)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	d = *(*int32)(unsafe.Add(a, uint32(b)+220))
	u = 216
	base.MemoryCopy(m, d+8, b, u)
	*(*int32)(unsafe.Add(a, uint32(d)+224)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = d
	Fn10421(m, l0, l1, b+u, l2, l5)
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < v {
		goto a
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = w
	if w != 0 {
		goto a
	}
	Fn2144(m, d)
	a = m.M
	goto a
c:
	s = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < s {
		goto d
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = t
	if t != 0 {
		goto d
	}
	Fn2144(m, g)
	a = m.M
	Fn10420(m, b)
	a = m.M
	goto m
l:
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	if !(p < 1073741824) {
		N = *(*int32)(unsafe.Add(a, uint32(b)+212))
		g = N
		goto c
	}
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = q
	if q != 0 {
		goto b
	}
	Fn2144(m, f)
	a = m.M
	goto b
}
func Fn10898(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var u, b, h, v, w, i, j, x, y, z, A, k, B, d, e, g int32
	var l, n, C, o, D, f, p, q, r, s, E, c int32
	var F, G, t int64
	u = m.G0
	b = u - 64
	m.G0 = b
	h = 1
	if l1 != h {
		goto f
	}
	Fn8725(m, b+8, l2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 4294967296
	v = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if v == -1 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = b + 8
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = base.I64_extend_i32_u(int32(4644))<<32 | base.I64_extend_i32_u(b+48)
	w = Fn8682(m, b+20, 19618064, 16780778, b+32)
	a = m.M
	if w == 0 {
		goto h
	}
i:
	E = m.G0
	c = E - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(c))) = 20089860
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 19589428
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b + 63
	t = 32
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = base.I64_extend_i32_u(int32(4626))<<(uint(t)%64) | base.I64_extend_i32_u(c+8)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = base.I64_extend_i32_u(int32(4606))<<(uint(t)%64) | base.I64_extend_i32_u(c)
	Fn8594(m, 16780435, c+16, 20089916)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = b + 64
	return
c:
	Fn2144(m, l2)
	a = m.M
	goto a
b:
	r = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < r {
		goto a
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(l2))) = s
	if s != 0 {
		goto a
	}
	goto c
d:
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < p {
		goto b
	}
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = q
	if q != 0 {
		goto b
	}
	Fn2144(m, f)
	a = m.M
	goto b
j:
	Fn12726(m, o)
	a = m.M
	goto b
k:
	Fn8571(m, 1, d)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	G = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = G
	C = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = C
	o = *(*int32)(unsafe.Add(a, uint32(b)+12))
	D = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	switch D + 1 {
	case 0:
		f = o
		goto d
	case 1:
		goto b
	default:
		goto j
	}
f:
	Fn8802(m, b+32, l2)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(b)+36))
	B = *(*int32)(unsafe.Add(a, uint32(b)+32))
	d = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if d == 0 {
		g = h
		goto e
	}
	e = Fn12723(m, d)
	a = m.M
	if e == 0 {
		goto k
	}
	if d == 0 {
		g = e
		goto e
	}
	base.MemoryCopy(m, e, k, d)
	g = e
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	if !(B < 1) {
		Fn12726(m, k)
		a = m.M
	}
	l = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < l {
		goto a
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(l2))) = n
	if n != 0 {
		goto a
	}
	goto c
g:
	i = b + 32
	j = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn8802(m, i, j)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = base.I64_extend_i32_u(int32(4645))<<32 | base.I64_extend_i32_u(i)
	x = Fn8682(m, b+20, 19618064, 16780778, b+48)
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if !(y < 1) {
		z = *(*int32)(unsafe.Add(a, uint32(b)+36))
		Fn12726(m, z)
		a = m.M
	}
	if x != 0 {
		goto i
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = A
	F = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = F
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	f = j
	goto d
}
func Fn10910(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var t, b, c, e, f, u, v, w, x, y, d, g, h, z, A int32
	var B, i, j, k, l, n, C, D, E, F, G, H, o, p, q, r int64
	var s, I int64
	_ = u
	t = m.G0
	b = t - 128
	m.G0 = b
	if l1 != 1 {
		goto b
	}
	c = Fn12723(m, 72)
	a = m.M
	if c == 0 {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < e {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = e + 1
d:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l2
	f = -1
	*(*int32)(unsafe.Add(a, uint32(c))) = f
	B = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = B
	u = 0
	i = *(*int64)(unsafe.Add(a, _consts[153]))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = i
	j = *(*int64)(unsafe.Add(a, _consts[154]))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = j
	k = *(*int64)(unsafe.Add(a, _consts[155]))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = k
	l = *(*int64)(unsafe.Add(a, _consts[156]))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = l
	n = *(*int64)(unsafe.Add(a, _consts[157]))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = f
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
a:
	m.G0 = b + 128
	return
e:
	Fn11121(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Fn11121(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	Fn9641(m, b, l2)
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(b)))
	if v != -1 {
		C = *(*int64)(unsafe.Add(a, uint32(b)+32))
		*(*int64)(unsafe.Add(a, uint32(l0)+32)) = C
		D = *(*int64)(unsafe.Add(a, uint32(b)+24))
		*(*int64)(unsafe.Add(a, uint32(l0)+24)) = D
		E = *(*int64)(unsafe.Add(a, uint32(b)+16))
		*(*int64)(unsafe.Add(a, uint32(l0)+16)) = E
		F = *(*int64)(unsafe.Add(a, uint32(b)+8))
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = F
		G = *(*int64)(unsafe.Add(a, uint32(b)))
		*(*int64)(unsafe.Add(a, uint32(l0))) = G
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(b)+4))
	x = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Fn9642(m, b+40, l3, w, x)
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if y == -1 {
		goto f
	}
	d = Fn12723(m, 72)
	a = m.M
	if d == 0 {
		goto e
	}
	g = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < g {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = g + 1
g:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = l2
	h = -1
	*(*int32)(unsafe.Add(a, uint32(d))) = h
	H = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = H
	o = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = o
	p = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = p
	q = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = q
	r = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = o
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = h
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	goto a
f:
	z = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = z
	I = *(*int64)(unsafe.Add(a, uint32(b)+44))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = I
	A = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+16)) = uint8(A)
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto a
}
func Fn10941(m *base.Module, l0 int32) int32 {
	a := m.M
	var cW, b, af, cX, cY, cZ, c0, E, ag, aK, c1, aL, aM, aN, aO, aP int32
	var aQ, c2, ah, ai, aR, aS, aT, c3, c, g, h, c4, F, x, c5, G int32
	var q, H, y, aU, I, aV, aj, ak, J, aW, r, K, c6, d, i, j int32
	var c7, L, z, c8, N, s, O, A, aX, P, aY, al, am, Q, aZ, t int32
	var R, c9, f, da, db, B, an, k, dc, a0, S, T, u, l, dd, de int32
	var a1, a2, df, dg, dh, ao, e, n, o, di, U, C, dj, V, v, W int32
	var D, a3, X, a4, ap, aq, Y, a5, w, Z, dk, dl, a6, a7, a8, dm int32
	var ar int32
	var aa, dn, as, do, at, dp, a9, dq, au, dr, ds, ba, bb, bc, dt, bd int64
	var be, bf, bg, bh, bi, du, dv, dw, dx, av, bj, bk, bl, bm, bn, bo int64
	var bp, bq, br, bs, bt, bu, bv, bw, bx, by, dy, aw, dz, ax, dA, bz int64
	var dB, ay, dC, az, dD, bA, dE, aA, dF, dG, bB, bC, bD, dH, bE, bF int64
	var bG, bH, bI, bJ, dI, dJ, dK, dL, aB, bK, bL, bM, bN, bO, bP, bQ int64
	var bR, bS, bT, bU, bV, bW, bX, bY, bZ, dM, aC, dN, aD, dO, b0, dP int64
	var aE, dQ, aF, dR, b1, dS, aG, dT, dU, b2, b3, b4, dV, b5, b6, b7 int64
	var b8, b9, ca, dW, dX, dY, dZ, aH, cb, cc, cd, ce, cf, cg, ch, ci int64
	var cj, ck, cl, cm, cn, co, cp, cq, d0, aI, d1, aJ, d2, cr, d3, cs int64
	var d4, d5, d6, d7, ct, cu, ab, cv, cw, ac, cx, p, cy, cz, ad, cA int64
	var cB, cC, cD, ae, cE, cF, cG, cH, cI, cJ, cK, cL, cM, cN, cO, cP int64
	var cQ, cR, cS, cT, cU, cV int64
	_, _, _, _, _ = c1, c5, c8, dj, dk
	cW = m.G0
	b = cW - 80
	m.G0 = b
	af = *(*int32)(unsafe.Add(a, _consts[135]))
	if af <= -1 {
		goto g
	}
	cX = 0
	*(*int32)(unsafe.Add(a, _consts[135])) = af + 1
	cY = int32(*(*uint8)(unsafe.Add(a, _consts[140])))
	if cY == cX {
		goto h
	}
	cZ = 0
	c0 = m.G0
	E = c0 - 16
	m.G0 = E
	ag = int32(*(*uint8)(unsafe.Add(a, _consts[140])))
	if ag == 1 {
		goto i
	}
	aK = ag
j:
	*(*uint8)(unsafe.Add(a, _consts[140])) = uint8(aK)
	if ag != 1 {
		goto b
	}
	c1 = 0
	aL = int32(*(*uint8)(unsafe.Add(a, _consts[158])))
	aM = 1
	*(*uint8)(unsafe.Add(a, _consts[158])) = uint8(aM)
	*(*uint8)(unsafe.Add(a, uint32(E)+15)) = uint8(aL)
	if aL == aM {
		goto k
	}
	aN = 0
	aO = *(*int32)(unsafe.Add(a, _consts[159]))
	if aO == aN {
		goto l
	}
	aP = 0
	aQ = *(*int32)(unsafe.Add(a, _consts[160]))
	c2 = *(*int32)(unsafe.Add(a, _consts[161]))
	*(*int64)(unsafe.Add(a, _consts[161])) = 17179869184
	*(*int32)(unsafe.Add(a, _consts[159])) = aP
	*(*uint8)(unsafe.Add(a, _consts[158])) = uint8(aP)
	ah = aN
m:
	ai = *(*int32)(unsafe.Add(a, uint32(aQ+ah)))
	aR = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < aR {
		goto d
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = aS
	if aS != 0 {
		goto d
	}
	Fn2144(m, ai)
	a = m.M
d:
	aT = ah + 4
	if aO<<2 != aT {
		ah = aT
		goto m
	}
	if c2 == 0 {
		goto b
	}
	Fn12725(m, aQ)
	a = m.M
b:
	m.G0 = E + 16
h:
	aa = 0
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = 8387220255154660723
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 7237128888997146477
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 7816392313619706465
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 8317987319222330741
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aa
	c = b + 8
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	c4 = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = c4 + h
	F = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if F != 0 {
		goto n
	}
	y = 0
o:
	aU = h - y
	I = aU & 7
	aV = aU & -8
	if uint32(aV) <= uint32(y) {
		J = y
		goto p
	}
	du = *(*int64)(unsafe.Add(a, uint32(c)+8))
	dv = *(*int64)(unsafe.Add(a, uint32(c)+16))
	dw = *(*int64)(unsafe.Add(a, uint32(c)+24))
	dx = *(*int64)(unsafe.Add(a, uint32(c)))
	aj = y
	av = dv
	bj = du
	bk = dw
	bl = dx
q:
	bm = *(*int64)(unsafe.Add(a, uint32(g+aj)))
	bn = bk ^ bm
	bo = bj + bn
	bp = av + bl
	bq = base.I64_rotl(av, int64(13)) ^ bp
	br = bo + bq
	bs = br ^ base.I64_rotl(bq, int64(17))
	bt = bo ^ base.I64_rotl(bn, int64(16))
	bu = 32
	bv = bt + base.I64_rotl(bp, bu)
	bw = base.I64_rotl(bt, int64(21)) ^ bv
	bx = base.I64_rotl(br, bu)
	by = bv ^ bm
	ak = aj + 8
	if uint32(ak) < uint32(aV) {
		aj = ak
		av = bs
		bj = bx
		bk = bw
		bl = by
		goto q
	}
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = bs
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = bw
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = bx
	*(*int64)(unsafe.Add(a, uint32(c))) = by
	J = ak
p:
	aW = 4
	if uint32(aW) <= uint32(I) {
		goto r
	}
	r = 0
	aw = 0
s:
	if uint32(I) <= uint32(r|1) {
		K = r
		ax = aw
		goto t
	}
	dz = int64(*(*uint16)(unsafe.Add(a, uint32(g+J+r))))
	K = r | 2
	ax = dz<<(uint(base.I64_extend_i32_u(r<<3))%64) | aw
t:
	if uint32(I) <= uint32(K) {
		bz = ax
		goto u
	}
	dA = int64(*(*uint8)(unsafe.Add(a, uint32(g+(K+J)))))
	bz = dA<<(uint(base.I64_extend_i32_u(K<<3))%64) | ax
u:
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = bz
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = I
v:
	c6 = 255
	*(*uint8)(unsafe.Add(a, uint32(b)+79)) = uint8(c6)
	d = b + 8
	i = b + 79
	j = 1
	c7 = *(*int32)(unsafe.Add(a, uint32(d)+56))
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = c7 + j
	L = *(*int32)(unsafe.Add(a, uint32(d)+60))
	if L != 0 {
		goto w
	}
	A = 0
x:
	aX = j - A
	P = aX & 7
	aY = aX & -8
	if uint32(aY) <= uint32(A) {
		Q = A
		goto y
	}
	dI = *(*int64)(unsafe.Add(a, uint32(d)+8))
	dJ = *(*int64)(unsafe.Add(a, uint32(d)+16))
	dK = *(*int64)(unsafe.Add(a, uint32(d)+24))
	dL = *(*int64)(unsafe.Add(a, uint32(d)))
	al = A
	aB = dJ
	bK = dI
	bL = dK
	bM = dL
z:
	bN = *(*int64)(unsafe.Add(a, uint32(i+al)))
	bO = bL ^ bN
	bP = bK + bO
	bQ = aB + bM
	bR = base.I64_rotl(aB, int64(13)) ^ bQ
	bS = bP + bR
	bT = bS ^ base.I64_rotl(bR, int64(17))
	bU = bP ^ base.I64_rotl(bO, int64(16))
	bV = 32
	bW = bU + base.I64_rotl(bQ, bV)
	bX = base.I64_rotl(bU, int64(21)) ^ bW
	bY = base.I64_rotl(bS, bV)
	bZ = bW ^ bN
	am = al + 8
	if uint32(am) < uint32(aY) {
		al = am
		aB = bT
		bK = bY
		bL = bX
		bM = bZ
		goto z
	}
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = bT
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = bX
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = bY
	*(*int64)(unsafe.Add(a, uint32(d))) = bZ
	Q = am
y:
	aZ = 4
	if uint32(aZ) <= uint32(P) {
		goto A
	}
	t = 0
	aC = 0
B:
	if uint32(P) <= uint32(t|1) {
		R = t
		aD = aC
		goto C
	}
	dN = int64(*(*uint16)(unsafe.Add(a, uint32(i+Q+t))))
	R = t | 2
	aD = dN<<(uint(base.I64_extend_i32_u(t<<3))%64) | aC
C:
	if uint32(P) <= uint32(R) {
		b0 = aD
		goto D
	}
	dO = int64(*(*uint8)(unsafe.Add(a, uint32(i+(R+Q)))))
	b0 = dO<<(uint(base.I64_extend_i32_u(R<<3))%64) | aD
D:
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = b0
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = P
E:
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+96)))
	if c9 != 1 {
		ao = 0
		goto e
	}
	f = l0 + 8
	da = *(*int32)(unsafe.Add(a, uint32(f)))
	if da != 1 {
		goto F
	}
	a0 = l0 + 12
G:
	S = *(*int32)(unsafe.Add(a, uint32(f)+24))
	T = *(*int32)(unsafe.Add(a, uint32(f)+20))
	u = *(*int32)(unsafe.Add(a, uint32(a0)))
	l = *(*int32)(unsafe.Add(a, uint32(f)+48))
	if uint32(u) < uint32(l) {
		goto a
	}
	if uint32(S) < uint32(u) {
		goto a
	}
	if l == S {
		goto f
	}
	if l == 0 {
		goto H
	}
	dd = int32(*(*int8)(unsafe.Add(a, uint32(T+l))))
	if dd <= -65 {
		goto a
	}
H:
	if u == S {
		goto f
	}
	de = int32(*(*int8)(unsafe.Add(a, uint32(T+u))))
	if de <= -65 {
		goto a
	}
f:
	a1 = u - l
	a2 = T + l
I:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = a1
	*(*int32)(unsafe.Add(a, uint32(b))) = a2
	df = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if df != 1 {
		ao = 0
		goto e
	}
	dg = *(*int32)(unsafe.Add(a, uint32(b)))
	dh = int32(*(*uint8)(unsafe.Add(a, uint32(dg))))
	ao = base.B2i32(dh == 47)
e:
	*(*uint8)(unsafe.Add(a, uint32(b)+79)) = uint8(ao)
	e = b + 8
	n = b + 79
	o = 1
	di = *(*int32)(unsafe.Add(a, uint32(e)+56))
	*(*int32)(unsafe.Add(a, uint32(e)+56)) = di + o
	U = *(*int32)(unsafe.Add(a, uint32(e)+60))
	if U != 0 {
		goto J
	}
	D = 0
K:
	a3 = o - D
	X = a3 & 7
	a4 = a3 & -8
	if uint32(a4) <= uint32(D) {
		Y = D
		goto L
	}
	dW = *(*int64)(unsafe.Add(a, uint32(e)+8))
	dX = *(*int64)(unsafe.Add(a, uint32(e)+16))
	dY = *(*int64)(unsafe.Add(a, uint32(e)+24))
	dZ = *(*int64)(unsafe.Add(a, uint32(e)))
	ap = D
	aH = dX
	cb = dW
	cc = dY
	cd = dZ
M:
	ce = *(*int64)(unsafe.Add(a, uint32(n+ap)))
	cf = cc ^ ce
	cg = cb + cf
	ch = aH + cd
	ci = base.I64_rotl(aH, int64(13)) ^ ch
	cj = cg + ci
	ck = cj ^ base.I64_rotl(ci, int64(17))
	cl = cg ^ base.I64_rotl(cf, int64(16))
	cm = 32
	cn = cl + base.I64_rotl(ch, cm)
	co = base.I64_rotl(cl, int64(21)) ^ cn
	cp = base.I64_rotl(cj, cm)
	cq = cn ^ ce
	aq = ap + 8
	if uint32(aq) < uint32(a4) {
		ap = aq
		aH = ck
		cb = cp
		cc = co
		cd = cq
		goto M
	}
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = ck
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = co
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = cp
	*(*int64)(unsafe.Add(a, uint32(e))) = cq
	Y = aq
L:
	a5 = 4
	if uint32(a5) <= uint32(X) {
		goto N
	}
	w = 0
	aI = 0
O:
	if uint32(X) <= uint32(w|1) {
		Z = w
		aJ = aI
		goto P
	}
	d1 = int64(*(*uint16)(unsafe.Add(a, uint32(n+Y+w))))
	Z = w | 2
	aJ = d1<<(uint(base.I64_extend_i32_u(w<<3))%64) | aI
P:
	if uint32(X) <= uint32(Z) {
		cr = aJ
		goto Q
	}
	d2 = int64(*(*uint8)(unsafe.Add(a, uint32(n+(Z+Y)))))
	cr = d2<<(uint(base.I64_extend_i32_u(Z<<3))%64) | aJ
Q:
	*(*int64)(unsafe.Add(a, uint32(e)+48)) = cr
	*(*int32)(unsafe.Add(a, uint32(e)+60)) = X
R:
	dk = 0
	dl = *(*int32)(unsafe.Add(a, _consts[135]))
	*(*int32)(unsafe.Add(a, _consts[135])) = dl + -1
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+8))
	cs = *(*int64)(unsafe.Add(a, uint32(b)+24))
	d4 = int64(*(*uint32)(unsafe.Add(a, uint32(b)+64)))
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+56))
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+32))
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+16))
	m.G0 = b + 80
	ct = d5 | d4<<56
	cu = d6 ^ ct
	ab = 16
	cv = cu + d7
	cw = base.I64_rotl(cu, ab) ^ cv
	ac = 21
	cx = cs + d3
	p = 32
	cy = cw + base.I64_rotl(cx, p)
	cz = base.I64_rotl(cw, ac) ^ cy
	ad = 13
	cA = base.I64_rotl(cs, ad) ^ cx
	cB = cv + cA
	cC = cz + (base.I64_rotl(cB, p) ^ 255)
	cD = base.I64_rotl(cz, ab) ^ cC
	ae = 17
	cE = cB ^ base.I64_rotl(cA, ae)
	cF = cy ^ ct + cE
	cG = cD + base.I64_rotl(cF, p)
	cH = base.I64_rotl(cD, ac) ^ cG
	cI = cF ^ base.I64_rotl(cE, ad)
	cJ = cI + cC
	cK = cH + base.I64_rotl(cJ, p)
	cL = base.I64_rotl(cH, ab) ^ cK
	cM = cJ ^ base.I64_rotl(cI, ae)
	cN = cM + cG
	cO = cL + base.I64_rotl(cN, p)
	cP = base.I64_rotl(cL, ac) ^ cO
	cQ = base.I64_rotl(cM, ad) ^ cN
	cR = cQ + cK
	cS = cP + base.I64_rotl(cR, p)
	cT = base.I64_rotl(cQ, ae) ^ cR
	cU = base.I64_rotl(cT, ad) ^ (cT + cO)
	cV = cU + cS
	a6 = base.I32_wrap_i64(base.I64_rotl(base.I64_rotl(cP, ab)^cS, ac) ^ base.I64_rotl(cU, ae) ^ int64(uint64(cV)>>(uint(p)%64)) ^ cV)
	a7 = -2
	if uint32(a6) < uint32(a7) {
		goto S
	}
	a8 = a7
T:
	return a8
g:
	dm = m.G0
	ar = dm - 16
	m.G0 = ar
	if af != -1 {
		goto U
	}
	*(*int64)(unsafe.Add(a, uint32(ar)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(int32(19764236))
	Fn8594(m, 16780778, ar+8, 19764788)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	aK = cZ
	goto j
l:
	c3 = 0
	*(*uint8)(unsafe.Add(a, _consts[158])) = uint8(c3)
	goto b
k:
	Fn10203(m, E+15, 17063712, 20103702, 20103736)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	x = 8 - F
	c5 = base.B2i32(uint32(h) < uint32(x))
	if uint32(h) < uint32(x) {
		goto V
	}
	G = x
W:
	if 4 <= uint32(G) {
		goto X
	}
	q = 0
	as = 0
Y:
	if uint32(G) <= uint32(q|1) {
		H = q
		at = as
		goto Z
	}
	do = int64(*(*uint16)(unsafe.Add(a, uint32(g+q))))
	H = q | 2
	at = do<<(uint(base.I64_extend_i32_u(q<<3))%64) | as
Z:
	if uint32(G) <= uint32(H) {
		a9 = at
		goto aa
	}
	dp = int64(*(*uint8)(unsafe.Add(a, uint32(g+H))))
	a9 = dp<<(uint(base.I64_extend_i32_u(H<<3))%64) | at
aa:
	dq = *(*int64)(unsafe.Add(a, uint32(c)+48))
	au = dq | a9<<(uint(base.I64_extend_i32_u(F<<3))%64)
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = au
	if uint32(h) < uint32(x) {
		goto ab
	}
	dr = *(*int64)(unsafe.Add(a, uint32(c)+8))
	ds = *(*int64)(unsafe.Add(a, uint32(c)+24))
	ba = ds ^ au
	bb = dr + ba
	bc = *(*int64)(unsafe.Add(a, uint32(c)+16))
	dt = *(*int64)(unsafe.Add(a, uint32(c)))
	bd = bc + dt
	be = base.I64_rotl(bc, int64(13)) ^ bd
	bf = bb + be
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = bf ^ base.I64_rotl(be, int64(17))
	bg = 32
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = base.I64_rotl(bf, bg)
	bh = bb ^ base.I64_rotl(ba, int64(16))
	bi = bh + base.I64_rotl(bd, bg)
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = base.I64_rotl(bh, int64(21)) ^ bi
	*(*int64)(unsafe.Add(a, uint32(c))) = bi ^ au
	y = x
	goto o
X:
	dn = int64(*(*uint32)(unsafe.Add(a, uint32(g))))
	q = 4
	as = dn
	goto Y
V:
	G = h
	goto W
ab:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = F + h
	goto v
r:
	dy = int64(*(*uint32)(unsafe.Add(a, uint32(g+J))))
	r = aW
	aw = dy
	goto s
w:
	z = 8 - L
	c8 = base.B2i32(uint32(j) < uint32(z))
	if uint32(j) < uint32(z) {
		goto ac
	}
	N = z
ad:
	if 4 <= uint32(N) {
		goto ae
	}
	s = 0
	ay = 0
af:
	if uint32(N) <= uint32(s|1) {
		O = s
		az = ay
		goto ag
	}
	dC = int64(*(*uint16)(unsafe.Add(a, uint32(i+s))))
	O = s | 2
	az = dC<<(uint(base.I64_extend_i32_u(s<<3))%64) | ay
ag:
	if uint32(N) <= uint32(O) {
		bA = az
		goto ah
	}
	dD = int64(*(*uint8)(unsafe.Add(a, uint32(i+O))))
	bA = dD<<(uint(base.I64_extend_i32_u(O<<3))%64) | az
ah:
	dE = *(*int64)(unsafe.Add(a, uint32(d)+48))
	aA = dE | bA<<(uint(base.I64_extend_i32_u(L<<3))%64)
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = aA
	if uint32(j) < uint32(z) {
		goto ai
	}
	dF = *(*int64)(unsafe.Add(a, uint32(d)+8))
	dG = *(*int64)(unsafe.Add(a, uint32(d)+24))
	bB = dG ^ aA
	bC = dF + bB
	bD = *(*int64)(unsafe.Add(a, uint32(d)+16))
	dH = *(*int64)(unsafe.Add(a, uint32(d)))
	bE = bD + dH
	bF = base.I64_rotl(bD, int64(13)) ^ bE
	bG = bC + bF
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = bG ^ base.I64_rotl(bF, int64(17))
	bH = 32
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = base.I64_rotl(bG, bH)
	bI = bC ^ base.I64_rotl(bB, int64(16))
	bJ = bI + base.I64_rotl(bE, bH)
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = base.I64_rotl(bI, int64(21)) ^ bJ
	*(*int64)(unsafe.Add(a, uint32(d))) = bJ ^ aA
	A = z
	goto x
ae:
	dB = int64(*(*uint32)(unsafe.Add(a, uint32(i))))
	s = 4
	ay = dB
	goto af
ac:
	N = j
	goto ad
ai:
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = L + j
	goto E
A:
	dM = int64(*(*uint32)(unsafe.Add(a, uint32(i+Q))))
	t = aZ
	aC = dM
	goto B
a:
	Fn8634(m, T, S, l, u, 20106344)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
F:
	db = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if db != 0 {
		a0 = l0 + 20
		goto G
	}
	B = *(*int32)(unsafe.Add(a, uint32(f)+24))
	an = *(*int32)(unsafe.Add(a, uint32(f)+20))
	k = *(*int32)(unsafe.Add(a, uint32(f)+48))
	if k == 0 {
		goto c
	}
	if uint32(k) < uint32(B) {
		goto aj
	}
	if B == k {
		goto c
	}
ak:
	Fn8634(m, an, B, k, B, 20105264)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	a1 = B - k
	a2 = an + k
	goto I
aj:
	dc = int32(*(*int8)(unsafe.Add(a, uint32(an+k))))
	if dc < -64 {
		goto ak
	}
	goto c
J:
	C = 8 - U
	dj = base.B2i32(uint32(o) < uint32(C))
	if uint32(o) < uint32(C) {
		goto al
	}
	V = C
am:
	if 4 <= uint32(V) {
		goto an
	}
	v = 0
	aE = 0
ao:
	if uint32(V) <= uint32(v|1) {
		W = v
		aF = aE
		goto ap
	}
	dQ = int64(*(*uint16)(unsafe.Add(a, uint32(n+v))))
	W = v | 2
	aF = dQ<<(uint(base.I64_extend_i32_u(v<<3))%64) | aE
ap:
	if uint32(V) <= uint32(W) {
		b1 = aF
		goto aq
	}
	dR = int64(*(*uint8)(unsafe.Add(a, uint32(n+W))))
	b1 = dR<<(uint(base.I64_extend_i32_u(W<<3))%64) | aF
aq:
	dS = *(*int64)(unsafe.Add(a, uint32(e)+48))
	aG = dS | b1<<(uint(base.I64_extend_i32_u(U<<3))%64)
	*(*int64)(unsafe.Add(a, uint32(e)+48)) = aG
	if uint32(o) < uint32(C) {
		goto ar
	}
	dT = *(*int64)(unsafe.Add(a, uint32(e)+8))
	dU = *(*int64)(unsafe.Add(a, uint32(e)+24))
	b2 = dU ^ aG
	b3 = dT + b2
	b4 = *(*int64)(unsafe.Add(a, uint32(e)+16))
	dV = *(*int64)(unsafe.Add(a, uint32(e)))
	b5 = b4 + dV
	b6 = base.I64_rotl(b4, int64(13)) ^ b5
	b7 = b3 + b6
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = b7 ^ base.I64_rotl(b6, int64(17))
	b8 = 32
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = base.I64_rotl(b7, b8)
	b9 = b3 ^ base.I64_rotl(b2, int64(16))
	ca = b9 + base.I64_rotl(b5, b8)
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = base.I64_rotl(b9, int64(21)) ^ ca
	*(*int64)(unsafe.Add(a, uint32(e))) = ca ^ aG
	D = C
	goto K
an:
	dP = int64(*(*uint32)(unsafe.Add(a, uint32(n))))
	v = 4
	aE = dP
	goto ao
al:
	V = o
	goto am
ar:
	*(*int32)(unsafe.Add(a, uint32(e)+60)) = U + o
	goto R
N:
	d0 = int64(*(*uint32)(unsafe.Add(a, uint32(n+Y))))
	w = a5
	aI = d0
	goto O
S:
	a8 = a6
	goto T
U:
	Fn8594(m, 19764804, 125, 19764868)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn10949(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var aa, c, t, ab, ac, ad, ae, k, u, G, af, H, I, J, K, L int32
	var N, ag, v, w, O, P, Q, ah, ai, l, n, g, d, aj, x, ak int32
	var al, y, R, o, am, b, z, h, A, an, S, ao, T, U, V, B int32
	var ap, aq, W, ar, as, p, q, i, e, at, au, f, r, C, D, E int32
	var F, av, aw, X, ax, ay, az, j, Y, Z, s, aA, aB int32
	_, _ = af, aA
	aa = m.G0
	c = aa - 16
	m.G0 = c
	t = *(*int32)(unsafe.Add(a, _consts[135]))
	if t <= -1 {
		goto p
	}
	ab = 0
	*(*int32)(unsafe.Add(a, _consts[135])) = t + 1
	ac = int32(*(*uint8)(unsafe.Add(a, _consts[140])))
	if ac == ab {
		goto q
	}
	ad = 0
	ae = m.G0
	k = ae - 16
	m.G0 = k
	u = int32(*(*uint8)(unsafe.Add(a, _consts[140])))
	if u == 1 {
		goto r
	}
	G = u
s:
	*(*uint8)(unsafe.Add(a, _consts[140])) = uint8(G)
	if u != 1 {
		goto b
	}
	af = 0
	H = int32(*(*uint8)(unsafe.Add(a, _consts[158])))
	I = 1
	*(*uint8)(unsafe.Add(a, _consts[158])) = uint8(I)
	*(*uint8)(unsafe.Add(a, uint32(k)+15)) = uint8(H)
	if H == I {
		goto t
	}
	J = 0
	K = *(*int32)(unsafe.Add(a, _consts[159]))
	if K == J {
		goto u
	}
	L = 0
	N = *(*int32)(unsafe.Add(a, _consts[160]))
	ag = *(*int32)(unsafe.Add(a, _consts[161]))
	*(*int64)(unsafe.Add(a, _consts[161])) = 17179869184
	*(*int32)(unsafe.Add(a, _consts[159])) = L
	*(*uint8)(unsafe.Add(a, _consts[158])) = uint8(L)
	v = J
v:
	w = *(*int32)(unsafe.Add(a, uint32(N+v)))
	O = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < O {
		goto i
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = P
	if P != 0 {
		goto i
	}
	Fn2144(m, w)
	a = m.M
i:
	Q = v + 4
	if K<<2 != Q {
		v = Q
		goto v
	}
	if ag == 0 {
		goto b
	}
	Fn12725(m, N)
	a = m.M
b:
	m.G0 = k + 16
q:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+60)))
	switch ai {
	default:
	case 1:
		goto w
	case 2, 3:
		goto j
	}
k:
	Y = 20198636
	Z = *(*int32)(unsafe.Add(a, _consts[11]))
	if 1073741823 < Z {
		s = Y
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[11])) = Z + 1
	s = Y
c:
	aA = 0
	aB = *(*int32)(unsafe.Add(a, _consts[135]))
	*(*int32)(unsafe.Add(a, _consts[135])) = aB + -1
	m.G0 = c + 16
	return s
x:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
y:
	Fn8571(m, 1, f)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	if D == -1 {
		goto k
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)+8))
	F = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if -1 < F {
		goto z
	}
	av = 0
	aw = *(*int32)(unsafe.Add(a, _consts[64]))
	Fn4116(m, aw, 16907809)
	a = m.M
	j = av
d:
	if j == 0 {
		goto x
	}
	if D == 0 {
		s = j
		goto c
	}
	Fn12726(m, E)
	a = m.M
	s = j
	goto c
j:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	q = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	e = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if uint32(i) < uint32(e) {
		goto e
	}
	if uint32(p) < uint32(i) {
		goto e
	}
	if e == p {
		goto f
	}
	if e == 0 {
		goto A
	}
	at = int32(*(*int8)(unsafe.Add(a, uint32(q+e))))
	if at <= -65 {
		goto e
	}
A:
	if i == p {
		goto f
	}
	au = int32(*(*int8)(unsafe.Add(a, uint32(q+i))))
	if -65 < au {
		goto f
	}
e:
	Fn11158(m, q, p, e, i, 20106344)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	y = l0 + 8
	R = n + d
	o = g - d
	am = m.G0
	b = am - 48
	m.G0 = b
	z = *(*int32)(unsafe.Add(a, uint32(y)+20))
	h = *(*int32)(unsafe.Add(a, uint32(y)+32))
	if h == 0 {
		goto h
	}
	A = *(*int32)(unsafe.Add(a, uint32(y)+24))
	if uint32(h) < uint32(A) {
		goto B
	}
	if h == A {
		goto h
	}
C:
	Fn8634(m, z, A, 0, h, 20105192)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	Fn11158(m, n, l, d, g, 20106344)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	if g == l {
		goto g
	}
	al = int32(*(*int8)(unsafe.Add(a, uint32(n+g))))
	if -65 < al {
		goto g
	}
	goto a
D:
	ak = int32(*(*int8)(unsafe.Add(a, uint32(n+d))))
	if ak <= -65 {
		goto a
	}
	goto m
p:
	aj = m.G0
	x = aj - 16
	m.G0 = x
	if t != -1 {
		goto E
	}
	*(*int64)(unsafe.Add(a, uint32(x)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(int32(19764236))
	Fn8594(m, 16780778, x+8, 19764788)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
r:
	G = ad
	goto s
u:
	ah = 0
	*(*uint8)(unsafe.Add(a, _consts[158])) = uint8(ah)
	goto b
t:
	Fn10203(m, k+15, 17063712, 20103702, 20103736)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
w:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	g = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if uint32(g) < uint32(d) {
		goto a
	}
	if uint32(l) < uint32(g) {
		goto a
	}
	if d == l {
		goto g
	}
	if d != 0 {
		goto D
	}
	goto m
E:
	Fn8594(m, 19764804, 125, 19764868)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
F:
	Fn10951(m, c+4, R, o)
	a = m.M
	as = *(*int32)(unsafe.Add(a, uint32(c)+4))
	D = as
	goto l
G:
	if W != 0 {
		goto F
	}
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+60)))
	if ar != 0 {
		goto j
	}
	goto k
h:
	S = 0
	ao = Fn9155(m, z, h)
	a = m.M
	if ao == S {
		W = S
		goto H
	}
	T = 1
	*(*uint16)(unsafe.Add(a, uint32(b)+44)) = uint16(T)
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = o
	U = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = U
	*(*uint8)(unsafe.Add(a, uint32(b)+32)) = uint8(T)
	V = 46
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = V
n:
	Fn9372(m, b, b+8)
	a = m.M
	B = *(*int32)(unsafe.Add(a, uint32(b)))
	if B == 0 {
		goto I
	}
	ap = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if uint32(ap) < 4 {
		goto n
	}
	aq = *(*int32)(unsafe.Add(a, uint32(B)))
	if aq != 757952120 {
		goto n
	}
I:
	W = base.B2i32(B != 0)
H:
	m.G0 = b + 48
	goto G
B:
	an = int32(*(*int8)(unsafe.Add(a, uint32(z+h))))
	if an < -64 {
		goto C
	}
	goto h
f:
	f = i - e
	if f != 0 {
		goto J
	}
	C = 1
o:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = C
	D = f
	goto l
J:
	r = Fn12723(m, f)
	a = m.M
	if r == 0 {
		goto y
	}
	if f == 0 {
		C = r
		goto o
	}
	base.MemoryCopy(m, r, q+e, f)
	C = r
	goto o
z:
	if E != 0 {
		X = 0
		ax = Fn3050(m, E, F, 1, X, X)
		a = m.M
		j = ax
		goto d
	}
	if F == 0 {
		j = 20275416
		goto d
	}
	ay = 0
	az = *(*int32)(unsafe.Add(a, _consts[64]))
	Fn4116(m, az, 16907861)
	a = m.M
	j = ay
	goto d
}
func Fn11098(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var u, H, b, c, k, h, v, I, J, i, w, x, K, L, q, N int32
	var l, n, d, j, f, e, r, y, s, g, o, O, z, A, B, C int32
	var D, E, F, P, Q, R, S, p int32
	var t, G int64
	u = 0
	H = m.G0
	b = H - 32
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	k = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	h = *(*int32)(unsafe.Add(a, uint32(k)+12))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+255)))
	if v != 255 {
		goto f
	}
	I = m.T0[h].(func(*base.Module, int32, int32, int32) int32)(m, c, 19623802, 33)
	a = m.M
	p = I
b:
	m.G0 = b + 32
	return p
f:
	J = m.T0[h].(func(*base.Module, int32, int32, int32) int32)(m, c, 19775916, 12)
	a = m.M
	if J != 0 {
		p = 1
		goto b
	}
	t = base.I64_extend_i32_u(int32(4869)) << 32
	G = t | base.I64_extend_i32_u(b+14)
	i = 0
	w = u
	x = u
g:
	*(*uint8)(unsafe.Add(a, uint32(b)+13)) = uint8(i)
	if i == 0 {
		goto h
	}
	K = m.T0[h].(func(*base.Module, int32, int32, int32) int32)(m, c, 19774836, 2)
	a = m.M
	if K != 0 {
		goto a
	}
h:
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = t | base.I64_extend_i32_u(b+13)
	L = Fn8682(m, c, k, 16968403, b+16)
	a = m.M
	if L != 0 {
		goto a
	}
	q = 0
	N = int32(*(*uint8)(unsafe.Add(a, uint32(b)+13)))
	l = q
	n = q
	d = w
	j = q
	f = x
c:
	e = l
	r = n
i:
	if r&1 != 0 {
		goto j
	}
	y = 255
	s = e & y
	g = s + 1
	o = base.B2i32(g&y != g)
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l0+s))))
	if N&255 != O {
		e = g
		r = o
		goto i
	}
	if j&1 != 0 {
		goto k
	}
	l = g
	n = o
	d = e
	j = 1
	f = e
	goto c
a:
	p = 1
	goto b
d:
	l = B
	n = C
	d = D
	j = r ^ 1
	f = E
	goto c
l:
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = G
	S = Fn8682(m, c, k, 16780778, b+16)
	a = m.M
	if S != 0 {
		goto a
	}
	goto d
m:
	Q = m.T0[h].(func(*base.Module, int32, int32, int32) int32)(m, c, 20106745, 1)
	a = m.M
	if Q != 0 {
		goto a
	}
	if base.B2i32(i == v) == 0 {
		i = i + 1
		w = d
		x = f
		goto g
	}
	R = m.T0[h].(func(*base.Module, int32, int32, int32) int32)(m, c, 19775928, 1)
	a = m.M
	p = R
	goto b
e:
	*(*uint8)(unsafe.Add(a, uint32(b)+14)) = uint8(f)
	*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(d)
	F = 255
	if f&F == d&F {
		goto l
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = t | base.I64_extend_i32_u(b+15)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = G
	P = Fn8682(m, c, k, 16777402, b+16)
	a = m.M
	if P != 0 {
		goto a
	}
	goto d
j:
	A = 1
	if j&A == 0 {
		goto m
	}
	B = e
	C = A
	D = d
	E = f
	goto e
k:
	z = 1
	if d&255+z == s {
		l = g
		n = o
		d = e
		j = z
		goto c
	}
	B = g
	C = o
	D = e
	E = e
	goto e
}
func Fn11124(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var bf, b, y, B, n, k, c, e, C, D, bg, aB, bh, aC, E, aD int32
	var W, X, aE, bi, Y, aF, bj, Z, aG, bk, q, g, h, aa, p, bl int32
	var aH, F, ab, G, bm, r, ac, aI, aJ, bn, aK, ad, aL, ae, bo, bp int32
	var bq, br, bs, bt, bu, af, H, I, ag, ah, ai, J, K, aM, bv, s int32
	var aj, aN, aO, bw, aP, ak, aQ, al, bx, by, bz, bA, bB, bC, am, an int32
	var aR, bD, aS, aT, aU, x, L, z, N, o, l, d, f, O, P, bE int32
	var aV, bF, aW, Q, aX, ao, ap, aY, bG, aq, aZ, bH, ar, a0, bI, t int32
	var i, j, a1, bJ, u, bK, R, bL, v, as, a2, a3, bM, a4, at, a5 int32
	var au, bN, bO, bP, bQ, bR, bS, S, T, av, U, A, bT, V, a6, bU int32
	var w, aw, a7, a8, bV, a9, ax, ba, ay, bW, bX, bY, bZ, b0, b1, az int32
	var aA, bb, bc, b2, bd, be int32
	var b3, b4 int64
	_ = bD
	bf = m.G0
	b = bf - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l1
	y = b + 20
	B = b + 4
	n = *(*int32)(unsafe.Add(a, uint32(B)+4))
	if n == 0 {
		goto r
	}
	k = *(*int32)(unsafe.Add(a, uint32(B)))
	c = 0
s:
	e = c + 1
	C = int32(*(*uint8)(unsafe.Add(a, uint32(k+c))))
	D = base.I32_extend8_s(C)
	if D <= -1 {
		goto t
	}
	q = e
e:
	if uint32(q) < uint32(n) {
		c = q
		goto s
	}
	g = q
	h = q
a:
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(y))) = k
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = n - h
	*(*int32)(unsafe.Add(a, uint32(B))) = k + h
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = h - g
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = k + g
u:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if aa == 0 {
		goto v
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+24))
	bl = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if bl == 0 {
		bd = p
		be = aa
		goto k
	}
	if l2 != 0 {
		goto w
	}
	F = 1
x:
	ab = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l2
	if uint32(p) <= uint32(l2) {
		goto y
	}
	G = b + 36
	bm = m.G0
	r = bm - 16
	m.G0 = r
	ac = p + 0
	if uint32(p) <= uint32(ac) {
		goto z
	}
	aI = 0
	Fn8633(m, aI, aI)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
r:
	*(*int32)(unsafe.Add(a, uint32(y))) = 0
	goto u
t:
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(C)+uint32(_consts[145]))))
	switch bg + -2 {
	case 0:
		goto A
	case 1:
		goto B
	case 2:
		goto C
	default:
		g = c
		h = e
		goto a
	}
c:
	Z = c + 2
	if uint32(Z) < uint32(n) {
		goto D
	}
	aG = 17063712
E:
	bk = int32(*(*int8)(unsafe.Add(a, uint32(aG))))
	if -64 <= bk {
		g = c
		h = Z
		goto a
	}
	q = c + 3
	goto e
f:
	X = c + 2
	if uint32(X) < uint32(n) {
		goto F
	}
	aE = 17063712
G:
	bi = int32(*(*int8)(unsafe.Add(a, uint32(aE))))
	if -65 < bi {
		g = c
		h = X
		goto a
	}
	Y = c + 3
	if uint32(Y) < uint32(n) {
		goto H
	}
	aF = 17063712
I:
	bj = int32(*(*int8)(unsafe.Add(a, uint32(aF))))
	if -65 < bj {
		g = c
		h = Y
		goto a
	}
	q = c + 4
	goto e
J:
	if -113 < W {
		g = c
		h = e
		goto a
	}
	goto f
K:
	if 48 <= uint32((W+112)&255) {
		g = c
		h = e
		goto a
	}
	goto f
L:
	if 2 < uint32((D+15)&255) {
		g = c
		h = e
		goto a
	}
	if -64 <= W {
		g = c
		h = e
		goto a
	}
	goto f
M:
	if uint32((D+31)&255) < 12 {
		goto N
	}
	if D&-2 != -18 {
		g = c
		h = e
		goto a
	}
	if -64 <= E {
		g = c
		h = e
		goto a
	}
	goto c
O:
	if -97 < E {
		g = c
		h = e
		goto a
	}
	goto c
P:
	if E&-32 != -96 {
		g = c
		h = e
		goto a
	}
	goto c
C:
	if uint32(e) < uint32(n) {
		goto Q
	}
	aD = 17063712
R:
	W = int32(*(*int8)(unsafe.Add(a, uint32(aD))))
	switch C + -240 {
	case 0:
		goto K
	default:
		goto L
	case 4:
		goto J
	}
B:
	if uint32(e) < uint32(n) {
		goto S
	}
	aC = 17063712
T:
	E = int32(*(*int8)(unsafe.Add(a, uint32(aC))))
	switch C + -224 {
	case 0:
		goto P
	default:
		goto M
	case 13:
		goto O
	}
A:
	if uint32(e) < uint32(n) {
		goto U
	}
	aB = 17063712
V:
	bh = int32(*(*int8)(unsafe.Add(a, uint32(aB))))
	if -64 <= bh {
		g = c
		h = e
		goto a
	}
	q = c + 2
	goto e
U:
	aB = k + e
	goto V
S:
	aC = k + e
	goto T
Q:
	aD = k + e
	goto R
N:
	if -64 <= E {
		g = c
		h = e
		goto a
	}
	goto c
F:
	aE = k + X
	goto G
H:
	aF = k + Y
	goto I
D:
	aG = k + Z
	goto E
l:
	m.G0 = b + 48
	return
W:
	Fn8571(m, 1, l2)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = bd
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = be
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto l
v:
	bd = 0
	be = 1
	goto k
w:
	aH = Fn12723(m, l2)
	a = m.M
	if aH == 0 {
		goto W
	}
	F = aH
	goto x
g:
	J = ai + p
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = J
	if 2 < uint32(ag-J) {
		am = J
		an = ah
		goto m
	}
	K = b + 36
	aM = 3
	bv = m.G0
	s = bv - 16
	m.G0 = s
	aj = aM + J
	if uint32(aM) <= uint32(aj) {
		goto X
	}
	aN = 0
	Fn8633(m, aN, aN)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	if p == 0 {
		ag = af
		ah = H
		ai = I
		goto g
	}
	base.MemoryCopy(m, H+I, aa, p)
	ag = af
	ah = H
	ai = I
	goto g
y:
	if p == 0 {
		ag = l2
		ah = F
		ai = ab
		goto g
	}
	af = l2
	H = F
	I = ab
	goto n
Y:
	bs = *(*int32)(unsafe.Add(a, uint32(b)+36))
	bt = *(*int32)(unsafe.Add(a, uint32(b)+40))
	bu = *(*int32)(unsafe.Add(a, uint32(b)+44))
	af = bs
	H = bt
	I = bu
	goto n
z:
	aJ = *(*int32)(unsafe.Add(a, uint32(G)))
	bn = *(*int32)(unsafe.Add(a, uint32(G)+4))
	aK = aJ << 1
	if uint32(ac) < uint32(aK) {
		goto Z
	}
	ad = ac
aa:
	aL = 8
	if uint32(aL) < uint32(ad) {
		goto ab
	}
	ae = aL
ac:
	Fn11123(m, r+4, aJ, bn, ae)
	a = m.M
	bo = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if bo != 1 {
		goto ad
	}
	bp = *(*int32)(unsafe.Add(a, uint32(r)+8))
	bq = *(*int32)(unsafe.Add(a, uint32(r)+12))
	Fn8633(m, bp, bq)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	ad = aK
	goto aa
ab:
	ae = ad
	goto ac
ad:
	br = *(*int32)(unsafe.Add(a, uint32(r)+8))
	*(*int32)(unsafe.Add(a, uint32(G))) = ae
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = br
	m.G0 = r + 16
	goto Y
m:
	aR = an + am
	bD = 0
	aS = int32(*(*uint8)(unsafe.Add(a, _consts[162])))
	*(*uint8)(unsafe.Add(a, uint32(aR)+2)) = uint8(aS)
	aT = int32(*(*uint16)(unsafe.Add(a, _consts[163])))
	*(*uint16)(unsafe.Add(a, uint32(aR))) = uint16(aT)
	aU = am + 3
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aU
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+4))
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = b3
	x = aU
	L = an
o:
	z = b + 20
	N = b + 12
	o = *(*int32)(unsafe.Add(a, uint32(N)+4))
	if o == 0 {
		goto ae
	}
	l = *(*int32)(unsafe.Add(a, uint32(N)))
	d = 0
af:
	f = d + 1
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l+d))))
	P = base.I32_extend8_s(O)
	if P <= -1 {
		goto ag
	}
	t = f
h:
	if uint32(t) < uint32(o) {
		d = t
		goto af
	}
	i = t
	j = t
b:
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(z))) = l
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = o - j
	*(*int32)(unsafe.Add(a, uint32(N))) = l + j
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = j - i
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = l + i
ah:
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if a1 == 0 {
		goto ai
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+32))
	u = *(*int32)(unsafe.Add(a, uint32(b)+24))
	bK = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if uint32(u) <= uint32(bK-x) {
		goto aj
	}
	R = b + 36
	bL = m.G0
	v = bL - 16
	m.G0 = v
	as = u + x
	if uint32(u) <= uint32(as) {
		goto ak
	}
	a2 = 0
	Fn8633(m, a2, a2)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
al:
	bB = *(*int32)(unsafe.Add(a, uint32(b)+40))
	bC = *(*int32)(unsafe.Add(a, uint32(b)+44))
	am = bC
	an = bB
	goto m
X:
	aO = *(*int32)(unsafe.Add(a, uint32(K)))
	bw = *(*int32)(unsafe.Add(a, uint32(K)+4))
	aP = aO << 1
	if uint32(aj) < uint32(aP) {
		goto am
	}
	ak = aj
an:
	aQ = 8
	if uint32(aQ) < uint32(ak) {
		goto ao
	}
	al = aQ
ap:
	Fn11123(m, s+4, aO, bw, al)
	a = m.M
	bx = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if bx != 1 {
		goto aq
	}
	by = *(*int32)(unsafe.Add(a, uint32(s)+8))
	bz = *(*int32)(unsafe.Add(a, uint32(s)+12))
	Fn8633(m, by, bz)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
am:
	ak = aP
	goto an
ao:
	al = ak
	goto ap
aq:
	bA = *(*int32)(unsafe.Add(a, uint32(s)+8))
	*(*int32)(unsafe.Add(a, uint32(K))) = al
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = bA
	m.G0 = s + 16
	goto al
ai:
	b2 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = b2
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+36))
	*(*int64)(unsafe.Add(a, uint32(l0))) = b4
	goto l
ae:
	*(*int32)(unsafe.Add(a, uint32(z))) = 0
	goto ah
ag:
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(O)+uint32(_consts[145]))))
	switch bE + -2 {
	case 0:
		goto ar
	case 1:
		goto as
	case 2:
		goto at
	default:
		i = d
		j = f
		goto b
	}
d:
	ar = d + 2
	if uint32(ar) < uint32(o) {
		goto au
	}
	a0 = 17063712
av:
	bI = int32(*(*int8)(unsafe.Add(a, uint32(a0))))
	if -64 <= bI {
		i = d
		j = ar
		goto b
	}
	t = d + 3
	goto h
i:
	ap = d + 2
	if uint32(ap) < uint32(o) {
		goto aw
	}
	aY = 17063712
ax:
	bG = int32(*(*int8)(unsafe.Add(a, uint32(aY))))
	if -65 < bG {
		i = d
		j = ap
		goto b
	}
	aq = d + 3
	if uint32(aq) < uint32(o) {
		goto ay
	}
	aZ = 17063712
az:
	bH = int32(*(*int8)(unsafe.Add(a, uint32(aZ))))
	if -65 < bH {
		i = d
		j = aq
		goto b
	}
	t = d + 4
	goto h
aA:
	if -113 < ao {
		i = d
		j = f
		goto b
	}
	goto i
aB:
	if 48 <= uint32((ao+112)&255) {
		i = d
		j = f
		goto b
	}
	goto i
aC:
	if 2 < uint32((P+15)&255) {
		i = d
		j = f
		goto b
	}
	if -64 <= ao {
		i = d
		j = f
		goto b
	}
	goto i
aD:
	if uint32((P+31)&255) < 12 {
		goto aE
	}
	if P&-2 != -18 {
		i = d
		j = f
		goto b
	}
	if -64 <= Q {
		i = d
		j = f
		goto b
	}
	goto d
aF:
	if -97 < Q {
		i = d
		j = f
		goto b
	}
	goto d
aG:
	if Q&-32 != -96 {
		i = d
		j = f
		goto b
	}
	goto d
at:
	if uint32(f) < uint32(o) {
		goto aH
	}
	aX = 17063712
aI:
	ao = int32(*(*int8)(unsafe.Add(a, uint32(aX))))
	switch O + -240 {
	case 0:
		goto aB
	default:
		goto aC
	case 4:
		goto aA
	}
as:
	if uint32(f) < uint32(o) {
		goto aJ
	}
	aW = 17063712
aK:
	Q = int32(*(*int8)(unsafe.Add(a, uint32(aW))))
	switch O + -224 {
	case 0:
		goto aG
	default:
		goto aD
	case 13:
		goto aF
	}
ar:
	if uint32(f) < uint32(o) {
		goto aL
	}
	aV = 17063712
aM:
	bF = int32(*(*int8)(unsafe.Add(a, uint32(aV))))
	if -64 <= bF {
		i = d
		j = f
		goto b
	}
	t = d + 2
	goto h
aL:
	aV = l + f
	goto aM
aJ:
	aW = l + f
	goto aK
aH:
	aX = l + f
	goto aI
aE:
	if -64 <= Q {
		i = d
		j = f
		goto b
	}
	goto d
aw:
	aY = l + ap
	goto ax
ay:
	aZ = l + aq
	goto az
au:
	a0 = l + ar
	goto av
j:
	A = av + u
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = A
	if bJ == 0 {
		x = A
		L = U
		goto o
	}
	bT = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if 2 < uint32(bT-A) {
		az = A
		aA = U
		goto p
	}
	V = b + 36
	a6 = 3
	bU = m.G0
	w = bU - 16
	m.G0 = w
	aw = a6 + A
	if uint32(a6) <= uint32(aw) {
		goto aN
	}
	a7 = 0
	Fn8633(m, a7, a7)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	if u == 0 {
		av = S
		U = T
		goto j
	}
	base.MemoryCopy(m, T+S, a1, u)
	av = S
	U = T
	goto j
aj:
	if u == 0 {
		av = x
		U = L
		goto j
	}
	S = x
	T = L
	goto q
aO:
	bR = *(*int32)(unsafe.Add(a, uint32(b)+40))
	bS = *(*int32)(unsafe.Add(a, uint32(b)+44))
	S = bS
	T = bR
	goto q
ak:
	a3 = *(*int32)(unsafe.Add(a, uint32(R)))
	bM = *(*int32)(unsafe.Add(a, uint32(R)+4))
	a4 = a3 << 1
	if uint32(as) < uint32(a4) {
		goto aP
	}
	at = as
aQ:
	a5 = 8
	if uint32(a5) < uint32(at) {
		goto aR
	}
	au = a5
aS:
	Fn11123(m, v+4, a3, bM, au)
	a = m.M
	bN = *(*int32)(unsafe.Add(a, uint32(v)+4))
	if bN != 1 {
		goto aT
	}
	bO = *(*int32)(unsafe.Add(a, uint32(v)+8))
	bP = *(*int32)(unsafe.Add(a, uint32(v)+12))
	Fn8633(m, bO, bP)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aP:
	at = a4
	goto aQ
aR:
	au = at
	goto aS
aT:
	bQ = *(*int32)(unsafe.Add(a, uint32(v)+8))
	*(*int32)(unsafe.Add(a, uint32(R))) = au
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = bQ
	m.G0 = v + 16
	goto aO
p:
	bb = aA + az
	*(*uint8)(unsafe.Add(a, uint32(bb)+2)) = uint8(aS)
	*(*uint16)(unsafe.Add(a, uint32(bb))) = uint16(aT)
	bc = az + 3
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bc
	x = bc
	L = aA
	goto o
aU:
	b0 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	b1 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	az = b1
	aA = b0
	goto p
aN:
	a8 = *(*int32)(unsafe.Add(a, uint32(V)))
	bV = *(*int32)(unsafe.Add(a, uint32(V)+4))
	a9 = a8 << 1
	if uint32(aw) < uint32(a9) {
		goto aV
	}
	ax = aw
aW:
	ba = 8
	if uint32(ba) < uint32(ax) {
		goto aX
	}
	ay = ba
aY:
	Fn11123(m, w+4, a8, bV, ay)
	a = m.M
	bW = *(*int32)(unsafe.Add(a, uint32(w)+4))
	if bW != 1 {
		goto aZ
	}
	bX = *(*int32)(unsafe.Add(a, uint32(w)+8))
	bY = *(*int32)(unsafe.Add(a, uint32(w)+12))
	Fn8633(m, bX, bY)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aV:
	ax = a9
	goto aW
aX:
	ay = ax
	goto aY
aZ:
	bZ = *(*int32)(unsafe.Add(a, uint32(w)+8))
	*(*int32)(unsafe.Add(a, uint32(V))) = ay
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = bZ
	m.G0 = w + 16
	goto aU
}
func Fn11334(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var W, b, d, I, w, q, f, x, g, y, h, z, J, i, A, r int32
	var K, X, s, p, L, Y, Z, c, N, O, j, P, e, Q, B, t int32
	var k, C, l, D, n, E, R, o, F, u, S, aa, v, G, T, ab int32
	var ac, H, U, V, ad int32
	var ae, af int64
	W = m.G0
	b = W - 32
	m.G0 = b
	d = b + 12
	I = l3 + 5
	w = l3 + 1
	if uint32(I) < uint32(w) {
		goto h
	}
	if uint32(l2) < uint32(I) {
		goto h
	}
	q = l1 + w
	f = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if uint32((f+-48)&255) < 10 {
		x = f
		goto i
	}
	if uint32((f+-97)&255) < 6 {
		goto q
	}
	if 6 <= uint32((f+-65)&255) {
		s = w
		goto b
	}
	x = f + -55
i:
	g = int32(*(*uint8)(unsafe.Add(a, uint32(q)+1)))
	if uint32((g+-48)&255) < 10 {
		goto r
	}
	if uint32((g+-97)&255) < 6 {
		goto s
	}
	if uint32((g+-65)&255) <= 5 {
		goto t
	}
	s = l3 + 2
b:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = s
	*(*int32)(unsafe.Add(a, uint32(d))) = 12
j:
	p = int32(*(*uint16)(unsafe.Add(a, uint32(b)+16)))
	L = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if L == -1 {
		goto u
	}
	Y = int32(*(*uint16)(unsafe.Add(a, uint32(b)+18)))
	Z = *(*int32)(unsafe.Add(a, uint32(b)+20))
	ae = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = ae
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = Z
	*(*uint16)(unsafe.Add(a, uint32(l0)+6)) = uint16(Y)
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(p)
	*(*int32)(unsafe.Add(a, uint32(l0))) = L
a:
	m.G0 = b + 32
	return
q:
	x = f + -87
	goto i
h:
	*(*int32)(unsafe.Add(a, uint32(d))) = 5
	*(*int64)(unsafe.Add(a, uint32(d)+12)) = base.I64_extend_i32_u(l2) << 32
	goto j
c:
	h = int32(*(*uint8)(unsafe.Add(a, uint32(q)+2)))
	if uint32((h+-48)&255) < 10 {
		goto v
	}
	if uint32((h+-97)&255) < 6 {
		goto w
	}
	if uint32((h+-65)&255) <= 5 {
		goto x
	}
	s = l3 + 3
	goto b
r:
	y = g & 15
	goto c
s:
	y = g + -87
	goto c
t:
	y = g + -55
	goto c
d:
	J = l3 + 4
	i = int32(*(*uint8)(unsafe.Add(a, uint32(q)+3)))
	if uint32((i+-48)&255) < 10 {
		goto y
	}
	if uint32((i+-97)&255) < 6 {
		goto z
	}
	if 5 < uint32((i+-65)&255) {
		s = J
		goto b
	}
	A = i + -55
k:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = J
	*(*int32)(unsafe.Add(a, uint32(d))) = -1
	r = 255
	K = 4
	X = (x&r<<8+y&r<<(uint(K)%32)+z&r)<<(uint(K)%32) + A&r
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(X)
	goto j
v:
	z = h & 15
	goto d
w:
	z = h + -87
	goto d
x:
	z = h + -55
	goto d
y:
	A = i & 15
	goto k
z:
	A = i + -87
	goto k
u:
	c = *(*int32)(unsafe.Add(a, uint32(b)+20))
	N = p & 64512
	if N == 55296 {
		goto A
	}
	if N != 56320 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = c
	*(*int32)(unsafe.Add(a, uint32(l0))) = 18
	goto a
l:
	if uint32(l2) <= uint32(j) {
		goto C
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(l1+j))))
	if ad != 92 {
		goto D
	}
C:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = l2
	*(*int32)(unsafe.Add(a, uint32(l0))) = 5
	goto a
E:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 21
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = c + 2
	goto a
F:
	e = b + 12
	Q = c + 7
	B = c + 3
	if uint32(Q) < uint32(B) {
		goto m
	}
	if uint32(l2) < uint32(Q) {
		goto m
	}
	t = l1 + B
	k = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if uint32((k+-48)&255) < 10 {
		C = k
		goto n
	}
	if uint32((k+-97)&255) < 6 {
		goto G
	}
	if 6 <= uint32((k+-65)&255) {
		v = B
		goto e
	}
	C = k + -55
n:
	l = int32(*(*uint8)(unsafe.Add(a, uint32(t)+1)))
	if uint32((l+-48)&255) < 10 {
		goto H
	}
	if uint32((l+-97)&255) < 6 {
		goto I
	}
	if uint32((l+-65)&255) <= 5 {
		goto J
	}
	v = c + 4
e:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = v
	*(*int32)(unsafe.Add(a, uint32(e))) = 12
o:
	G = int32(*(*uint16)(unsafe.Add(a, uint32(b)+16)))
	T = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if T == -1 {
		goto K
	}
	ab = int32(*(*uint16)(unsafe.Add(a, uint32(b)+18)))
	ac = *(*int32)(unsafe.Add(a, uint32(b)+20))
	af = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = af
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = ac
	*(*uint16)(unsafe.Add(a, uint32(l0)+6)) = uint16(ab)
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(G)
	*(*int32)(unsafe.Add(a, uint32(l0))) = T
	goto a
B:
	if uint32(p^-1058816) < 4293855232 {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto a
A:
	O = c + 3
	j = c + 1
	if uint32(O) < uint32(j) {
		goto l
	}
	if uint32(l2) < uint32(O) {
		goto l
	}
	P = int32(*(*uint16)(unsafe.Add(a, uint32(l1+j))))
	if P == 30044 {
		goto F
	}
	if P&255 == 92 {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(l0))) = 21
	goto a
L:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = c
	*(*int32)(unsafe.Add(a, uint32(l0))) = 12
	goto a
G:
	C = k + -87
	goto n
m:
	*(*int32)(unsafe.Add(a, uint32(e))) = 5
	*(*int64)(unsafe.Add(a, uint32(e)+12)) = base.I64_extend_i32_u(l2) << 32
	goto o
f:
	n = int32(*(*uint8)(unsafe.Add(a, uint32(t)+2)))
	if uint32((n+-48)&255) < 10 {
		goto M
	}
	if uint32((n+-97)&255) < 6 {
		goto N
	}
	if uint32((n+-65)&255) <= 5 {
		goto O
	}
	v = c + 5
	goto e
H:
	D = l & 15
	goto f
I:
	D = l + -87
	goto f
J:
	D = l + -55
	goto f
g:
	R = c + 6
	o = int32(*(*uint8)(unsafe.Add(a, uint32(t)+3)))
	if uint32((o+-48)&255) < 10 {
		goto P
	}
	if uint32((o+-97)&255) < 6 {
		goto Q
	}
	if 5 < uint32((o+-65)&255) {
		v = R
		goto e
	}
	F = o + -55
p:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = R
	*(*int32)(unsafe.Add(a, uint32(e))) = -1
	u = 255
	S = 4
	aa = (C&u<<8+D&u<<(uint(S)%32)+E&u)<<(uint(S)%32) + F&u
	*(*uint16)(unsafe.Add(a, uint32(e)+4)) = uint16(aa)
	goto o
M:
	E = n & 15
	goto g
N:
	E = n + -87
	goto g
O:
	E = n + -55
	goto g
P:
	F = o & 15
	goto p
Q:
	F = o + -87
	goto p
K:
	H = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if G&64512 != 56320 {
		*(*int32)(unsafe.Add(a, uint32(l0)+16)) = H
		*(*int32)(unsafe.Add(a, uint32(l0))) = 18
		goto a
	}
	U = 65535
	V = (p+10240)&U<<10 + (G+9216)&U + 65536
	if !(uint32(V^55296+-1114112) < 4293855232) {
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = H
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = V
		*(*int32)(unsafe.Add(a, uint32(l0))) = -1
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = H
	*(*int32)(unsafe.Add(a, uint32(l0))) = 5
	goto a
D:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(l0))) = 21
	goto a
}
func Fn11530(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var y, b, z, q, A, B, d, j, C, D, e, f, E, F, G, H int32
	var r, s, I, k, l, n, g, o, J, p, t, u, v, w, h, i int32
	var K, c, L int32
	var x int64
	y = m.G0
	b = y - 64
	m.G0 = b
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	if z == 0 {
		goto i
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if uint32(q) <= uint32(l4) {
		goto j
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	B = int32(*(*int8)(unsafe.Add(a, uint32(A+l4))))
	if B <= -65 {
		goto c
	}
k:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l3
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
b:
	m.G0 = b + 64
	return
d:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = d
	x = 32
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = base.I64_extend_i32_u(int32(4630))<<(uint(x)%64) | base.I64_extend_i32_u(b+44)
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = base.I64_extend_i32_u(int32(4956))<<(uint(x)%64) | base.I64_extend_i32_u(b+36)
	K = m.G0
	c = K - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = b + 48
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 16778523
	L = 1
	*(*uint16)(unsafe.Add(a, uint32(c)+28)) = uint16(L)
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 19766456
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = c + 12
	Fn11145(m, c+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto b
e:
	Fn8672(m, 19631636, 43, 19767404)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	k = e + 1
	l = l2
	n = l3
	g = l4
	o = e
m:
	if uint32(d) <= uint32(g) {
		goto n
	}
	J = int32(*(*int8)(unsafe.Add(a, uint32(j+g))))
	if -65 < J {
		h = l
		i = n
		goto a
	}
o:
	if k == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = f
	p = o + 1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = p
	if o == s {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = p
	Fn11531(m, b+48, H, G, b+8, F, E)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(b)+52))
	u = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if u == 2 {
		goto p
	}
	if u != 1 {
		goto f
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+56))
	k = k + 1
	l = t
	n = v
	g = v
	o = p
	goto m
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l3
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	goto b
j:
	if l4 == q {
		goto k
	}
	goto c
i:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	d = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	j = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = j
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+24)))
	*(*uint8)(unsafe.Add(a, uint32(b)+32)) = uint8(C)
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = D
	e = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	f = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if uint32(d) < uint32(f) {
		goto q
	}
	E = *(*int32)(unsafe.Add(a, uint32(l5)+12))
	F = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	G = *(*int32)(unsafe.Add(a, uint32(l5)+4))
	H = *(*int32)(unsafe.Add(a, uint32(l5)))
	r = f + 1
	if uint32(r) < uint32(e) {
		goto r
	}
	s = r
s:
	goto l
q:
	if uint32(l4) < uint32(d) {
		goto t
	}
	if l4 != d {
		goto g
	}
	h = l2
	i = l3
	goto a
r:
	s = e
	goto s
g:
	if e == -1 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = e + 1
	goto d
t:
	I = int32(*(*int8)(unsafe.Add(a, uint32(j+l4))))
	if -65 < I {
		h = l2
		i = l3
		goto a
	}
	goto g
h:
	*(*int32)(unsafe.Add(a, uint32(l0))) = w
	goto b
p:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = t
	w = 2
	goto h
f:
	w = 0
	goto h
n:
	if g == d {
		h = l
		i = n
		goto a
	}
	goto o
	goto f
}
func Fn11573(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var ay, b, az, j, r, A, aA, d, aB, v, s, aC, X, B, aD, Y int32
	var aE, t, c, aF, aG, w, Z, aH, x, aI, aJ, aK, C, aa, aL, f int32
	var aM, k, D, aN, aO, E, aP, aQ, ab, ac, ad, F, G, H, aR, y int32
	var aS, g, I, ae, aT, af, J, aU, aV, aW, aX, aY, l, ag, ah, aZ int32
	var h, a0, n, K, a1, a2, L, a3, a4, ai, aj, ak, N, O, a5, a6 int32
	var al, P, u, a7, a8, i, Q, am, a9, an, R, ba, bb, bc, bd, be int32
	var ao, bf, o, ap, p, aq, S, bg, ar, as, at, T, au, U, e, V int32
	var bh, bi, av, aw, bj, q, ax, bk, z int32
	var bl, bm, bn, bo, bp, bq, br, bs, bt, bu, bv, bw, bx, by, bz, bA int64
	var bB, bC, bD, bE, bF, bG, bH, bI, W, bJ, bK int64
	ay = m.G0
	b = ay - 96
	m.G0 = b
	az = m.G0
	j = az - 16
	m.G0 = j
	r = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(l1)))
	d = *(*int32)(unsafe.Add(a, uint32(aA)+80))
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = d
	if d == 0 {
		goto c
	}
	if uint32(d) < uint32(r) {
		goto m
	}
	if d == r {
		goto c
	}
n:
	Fn8634(m, A, r, d, r, 19779940)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = t
	if t != 124 {
		goto p
	}
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	bl = *(*int64)(unsafe.Add(a, uint32(c)+80))
	*(*int64)(unsafe.Add(a, uint32(l2)+24)) = bl
	aF = *(*int32)(unsafe.Add(a, uint32(c)+88))
	*(*int32)(unsafe.Add(a, uint32(l2)+32)) = aF
	aG = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if aG != 0 {
		goto q
	}
	w = c + 80
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = -1
	Z = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if Z == 0 {
		goto r
	}
	aH = *(*int32)(unsafe.Add(a, uint32(c)+24))
	x = aH + Z*112
	aI = *(*int32)(unsafe.Add(a, uint32(x+-112)))
	if aI == -1 {
		goto s
	}
r:
	aJ = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aJ
	bm = *(*int64)(unsafe.Add(a, uint32(l2)+12))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(w)))
	*(*int64)(unsafe.Add(a, uint32(b)+84)) = bn
	aK = *(*int32)(unsafe.Add(a, uint32(w)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aK
	C = Fn12723(m, 8)
	a = m.M
	if C == 0 {
		goto t
	}
	aa = b + 8
	aL = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	switch aL {
	case 0:
		goto u
	case 1:
		goto v
	default:
	}
	f = Fn12722(m, 36)
	a = m.M
	if f == 0 {
		goto w
	}
	aM = *(*int32)(unsafe.Add(a, uint32(l2)+32))
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = aM
	bo = *(*int64)(unsafe.Add(a, uint32(l2)+24))
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(l2)+16))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(f))) = br
	F = f
	G = 11
e:
	*(*int32)(unsafe.Add(a, uint32(aa)+4)) = F
	*(*int32)(unsafe.Add(a, uint32(aa))) = G
	bv = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(C))) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = by
	H = *(*int32)(unsafe.Add(a, uint32(c)+28))
	aR = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if H != aR {
		goto f
	}
	y = c + 20
	aS = m.G0
	g = aS - 16
	m.G0 = g
	I = 4
	ae = *(*int32)(unsafe.Add(a, uint32(y)))
	aT = *(*int32)(unsafe.Add(a, uint32(y)+4))
	af = ae << 1
	if uint32(I) < uint32(af) {
		goto x
	}
	J = I
y:
	Fn12063(m, g+I, ae, aT, J, 4, 112)
	a = m.M
	aU = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if aU != 1 {
		goto z
	}
	aV = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aW = *(*int32)(unsafe.Add(a, uint32(g)+12))
	Fn8633(m, aV, aW)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	if d == r {
		goto A
	}
	v = A + d
	s = int32(*(*int8)(unsafe.Add(a, uint32(v))))
	if s <= -1 {
		goto B
	}
	t = s & 255
d:
	m.G0 = j + 16
	goto o
m:
	aB = int32(*(*int8)(unsafe.Add(a, uint32(A+d))))
	if aB < -64 {
		goto n
	}
	goto c
C:
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(v)+3)))
	t = Y<<6 | aE&63 | B<<18&1835008
	goto d
A:
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = base.I64_extend_i32_u(int32(4630))<<32 | base.I64_extend_i32_u(j+4)
	Fn8594(m, 16778016, j+8, 19779956)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
B:
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(v)+1)))
	X = aC & 63
	B = s & 31
	if !(4294967263 < uint32(s)) {
		t = B<<6 | X
		goto d
	}
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(v)+2)))
	Y = X<<6 | aD&63
	if 4294967280 <= uint32(s) {
		goto C
	}
	t = Y | B<<12
	goto d
t:
	Fn11121(m, 8, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	bk = m.G0
	z = bk - 16
	m.G0 = z
	*(*int64)(unsafe.Add(a, uint32(z))) = base.I64_extend_i32_u(int32(4667))<<32 | base.I64_extend_i32_u(z+15)
	Fn8594(m, 16780778, z, 19779844)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	aw = 0
	bj = m.G0
	q = bj - 16
	m.G0 = q
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = 19779664
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = b + 72
	ax = 19778732
	Fn9160(m, aw, q+8, ax, q+12, ax, aw, q, 19779668)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	bf = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = bf + 1
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	ap = *(*int32)(unsafe.Add(a, uint32(o)+80))
	p = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if ap == p {
		goto a
	}
	aq = *(*int32)(unsafe.Add(a, uint32(o)+88))
	S = *(*int32)(unsafe.Add(a, uint32(o)+84))
	bg = Fn11568(m, l1)
	a = m.M
	if bg != 10 {
		goto D
	}
	if S == -1 {
		goto E
	}
	ar = 1
	as = ar
	at = S + ar
F:
	T = Fn11568(m, l1)
	a = m.M
	if 128 <= uint32(T) {
		goto G
	}
	U = 1
h:
	*(*int32)(unsafe.Add(a, uint32(o)+88)) = as
	*(*int32)(unsafe.Add(a, uint32(o)+84)) = at
	e = U + ap
	*(*int32)(unsafe.Add(a, uint32(o)+80)) = e
	V = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if e == 0 {
		goto b
	}
	if uint32(e) < uint32(p) {
		goto H
	}
	if e == p {
		goto b
	}
I:
	Fn8634(m, V, p, e, p, 19779876)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
s:
	ah = b + 16
	aZ = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	switch aZ {
	case 0:
		goto J
	case 1:
		goto K
	default:
	}
	h = Fn12722(m, 36)
	a = m.M
	if h == 0 {
		goto L
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(l2)+32))
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = a0
	bC = *(*int64)(unsafe.Add(a, uint32(l2)+24))
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(l2)+16))
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(h))) = bF
	N = h
	O = 11
i:
	*(*int32)(unsafe.Add(a, uint32(ah)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(ah))) = O
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	al = x + -100
	P = *(*int32)(unsafe.Add(a, uint32(al)))
	u = x + -108
	a7 = *(*int32)(unsafe.Add(a, uint32(u)))
	if P != a7 {
		goto j
	}
	a8 = m.G0
	i = a8 - 16
	m.G0 = i
	Q = 4
	am = *(*int32)(unsafe.Add(a, uint32(u)))
	a9 = *(*int32)(unsafe.Add(a, uint32(u)+4))
	an = am << 1
	if uint32(Q) < uint32(an) {
		goto M
	}
	R = Q
N:
	Fn12063(m, i+Q, am, a9, R, 4, 8)
	a = m.M
	ba = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if ba != 1 {
		goto O
	}
	bb = *(*int32)(unsafe.Add(a, uint32(i)+8))
	bc = *(*int32)(unsafe.Add(a, uint32(i)+12))
	Fn8633(m, bb, bc)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	Fn12725(m, ab)
	a = m.M
	F = ac
	G = ad
	goto e
v:
	E = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	aP = *(*int32)(unsafe.Add(a, uint32(E)+4))
	aQ = *(*int32)(unsafe.Add(a, uint32(E)))
	ab = E
	ac = aP
	ad = aQ
	goto k
P:
	Fn8571(m, 4, 24)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
w:
	Fn8571(m, 4, 36)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
u:
	k = Fn12722(m, 24)
	a = m.M
	if k == 0 {
		goto P
	}
	bs = *(*int64)(unsafe.Add(a, uint32(l2)+28))
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(l2)+20))
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(l2)+12))
	*(*int64)(unsafe.Add(a, uint32(k))) = bu
	D = 0
	aN = *(*int32)(unsafe.Add(a, uint32(l2)))
	if aN == D {
		F = k
		G = D
		goto e
	}
	aO = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	ab = aO
	ac = k
	ad = D
	goto k
f:
	aY = *(*int32)(unsafe.Add(a, uint32(c)+24))
	l = aY + H*112
	ag = 1
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = ag
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = C
	*(*int64)(unsafe.Add(a, uint32(l))) = 8589934591
	bz = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l)+16)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l)+24)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l)+32)) = bB
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = H + ag
	goto g
x:
	J = af
	goto y
z:
	aX = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(y))) = J
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = aX
	m.G0 = g + 16
	goto f
l:
	Fn12725(m, ai)
	a = m.M
	N = aj
	O = ak
	goto i
K:
	L = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	a3 = *(*int32)(unsafe.Add(a, uint32(L)+4))
	a4 = *(*int32)(unsafe.Add(a, uint32(L)))
	ai = L
	aj = a3
	ak = a4
	goto l
Q:
	Fn8571(m, 4, 24)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
L:
	Fn8571(m, 4, 36)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
J:
	n = Fn12722(m, 24)
	a = m.M
	if n == 0 {
		goto Q
	}
	bG = *(*int64)(unsafe.Add(a, uint32(l2)+28))
	*(*int64)(unsafe.Add(a, uint32(n)+16)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(l2)+20))
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(l2)+12))
	*(*int64)(unsafe.Add(a, uint32(n))) = bI
	K = 0
	a1 = *(*int32)(unsafe.Add(a, uint32(l2)))
	if a1 == K {
		N = n
		O = K
		goto i
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	ai = a2
	aj = n
	ak = K
	goto l
j:
	be = *(*int32)(unsafe.Add(a, uint32(x+-104)))
	ao = be + P<<3
	*(*int32)(unsafe.Add(a, uint32(ao)+4)) = a5
	*(*int32)(unsafe.Add(a, uint32(ao))) = a6
	*(*int32)(unsafe.Add(a, uint32(al))) = P + 1
	goto g
M:
	R = an
	goto N
O:
	bd = *(*int32)(unsafe.Add(a, uint32(i)+8))
	*(*int32)(unsafe.Add(a, uint32(u))) = R
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = bd
	m.G0 = i + 16
	goto j
R:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = 17179869184
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	W = *(*int64)(unsafe.Add(a, uint32(w)))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = W
	av = *(*int32)(unsafe.Add(a, uint32(w)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = W
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = bJ
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = av
	bK = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = bK
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = W
	m.G0 = b + 96
	return
a:
	goto R
E:
	Fn8624(m, 19779860)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
D:
	if aq != -1 {
		as = aq + 1
		at = S
		goto F
	}
	Fn8624(m, 19779892)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
G:
	if !(2048 <= uint32(T)) {
		U = 2
		goto h
	}
	if uint32(T) < 65536 {
		goto S
	}
	au = 4
T:
	U = au
	goto h
S:
	au = 3
	goto T
b:
	if e == p {
		goto a
	}
	bi = int32(*(*int8)(unsafe.Add(a, uint32(V+e))))
	if -1 < bi {
		goto a
	}
	goto a
H:
	bh = int32(*(*int8)(unsafe.Add(a, uint32(V+e))))
	if bh < -64 {
		goto I
	}
	goto b
	goto b
}
func Fn11583(m *base.Module, l0 int32) {
	a := m.M
	var aF, i, b, c, R, j, S, A, B, o, T, p, U, V, W, aG int32
	var C, D, X, E, q, F, G, k, H, I, J, K, L, Y, aH, Z int32
	var r, aa, s, t, ab, ac, aI, ad, ae, af, ag, ah, ai, h, d, u int32
	var v, aj, ak, w, al, x, am, an, y, z, ao, ap, aJ, aK, aL, aM int32
	var f, N, aq, aN, ar, O, aO, aP, aQ, aR, aS, P, as, at, l, n int32
	var au, av, aw, g, ax, aT, e, ay, az, aA, Q, aB, aC, aU, aV int32
	var aD, aW, aE int64
	aF = m.G0
	i = aF - 16
	m.G0 = i
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	R = b + 1
	j = c
e:
	S = R + -1
	if uint32(S) < 2 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(j+4)))
	B = *(*int32)(unsafe.Add(a, uint32(j+12)))
	o = *(*int32)(unsafe.Add(a, uint32(j)))
	T = j + 8
	p = *(*int32)(unsafe.Add(a, uint32(T)))
	if o == p {
		goto f
	}
	U = base.B2i32(uint32(p) <= uint32(o))
g:
	if U != 0 {
		goto h
	}
	if uint32(p) < uint32(o) {
		goto i
	}
	V = p
j:
	if uint32(A) < uint32(B) {
		goto k
	}
	W = B
l:
	if uint32(W+1) < uint32(V) {
		R = S
		j = T
		goto e
	}
h:
	if uint32(b) < 2 {
		goto m
	}
	if uint32(b) < 21 {
		goto n
	}
	aG = m.G0
	C = aG - 4096
	m.G0 = C
	D = b - int32(uint32(b)>>1)
	X = 1000000
	if uint32(b) < uint32(X) {
		goto o
	}
	E = X
p:
	if uint32(E) < uint32(D) {
		goto q
	}
	q = E
r:
	if uint32(q) < 513 {
		goto s
	}
	if 536870911 < uint32(D) {
		goto b
	}
	F = q << 3
	if 2147483645 <= uint32(F) {
		goto b
	}
	G = Fn12722(m, F)
	a = m.M
	if G == 0 {
		goto t
	}
	Fn12059(m, c, b, G, q, base.B2i32(uint32(b) < 65))
	a = m.M
	Fn12725(m, G)
	a = m.M
u:
	m.G0 = C + 4096
v:
	ai = b
w:
	h = c
	d = ai
	u = 4
	v = 0
x:
	if uint32(d) <= uint32(b) {
		goto y
	}
	aj = h + d<<3
	ak = aj + -8
	w = *(*int32)(unsafe.Add(a, uint32(ak)))
	al = h + u
	x = *(*int32)(unsafe.Add(a, uint32(al+-4)))
	if uint32(x) < uint32(w) {
		goto z
	}
	am = x
A:
	an = aj + -4
	y = *(*int32)(unsafe.Add(a, uint32(an)))
	z = *(*int32)(unsafe.Add(a, uint32(al)))
	if uint32(y) < uint32(z) {
		goto B
	}
	ao = z
C:
	if uint32(am) <= uint32(ao+1) {
		goto D
	}
y:
	if uint32(d) <= uint32(v) {
		goto E
	}
	ap = h + u
	aJ = *(*int32)(unsafe.Add(a, uint32(ap)))
	aK = *(*int32)(unsafe.Add(a, uint32(ap+-4)))
	aL = *(*int32)(unsafe.Add(a, uint32(l0)))
	if d != aL {
		P = h
		goto c
	}
	aM = m.G0
	f = aM - 16
	m.G0 = f
	N = 4
	aq = *(*int32)(unsafe.Add(a, uint32(l0)))
	aN = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ar = aq << 1
	if uint32(N) < uint32(ar) {
		goto F
	}
	O = N
G:
	Fn12063(m, f+N, aq, aN, O, 4, 8)
	a = m.M
	aO = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if aO != 1 {
		goto H
	}
	aP = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aQ = *(*int32)(unsafe.Add(a, uint32(f)+12))
	Fn8633(m, aP, aQ)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
I:
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = b
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = 0
	Q = i + 4
	aB = 19778612
	aC = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	aU = *(*int32)(unsafe.Add(a, uint32(Q)))
	if aU != 1 {
		goto J
	}
	aV = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	Fn8618(m, aC, aV, g, aB)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = i + 16
	return
f:
	U = base.B2i32(uint32(B) <= uint32(A))
	goto g
i:
	V = o
	goto j
k:
	W = A
	goto l
m:
	if b != 0 {
		ai = 1
		goto w
	}
	Fn8594(m, 19779080, 83, 19779124)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	H = c
	J = c + 8
	L = 0
	k = H
	I = J
	K = L
K:
	Y = *(*int32)(unsafe.Add(a, uint32(k+12)))
	aH = *(*int32)(unsafe.Add(a, uint32(k+4)))
	Z = *(*int32)(unsafe.Add(a, uint32(k)))
	aD = *(*int64)(unsafe.Add(a, uint32(k)+8))
	r = base.I32_wrap_i64(aD)
	if Z == r {
		goto L
	}
	aa = base.B2i32(uint32(r) < uint32(Z))
M:
	if aa != 1 {
		goto N
	}
	s = K
O:
	t = c + s
	aW = *(*int64)(unsafe.Add(a, uint32(t)))
	*(*int64)(unsafe.Add(a, uint32(t+8))) = aW
	if s != 0 {
		goto P
	}
	af = c
Q:
	*(*int64)(unsafe.Add(a, uint32(af))) = aD
N:
	ag = 8
	ah = I + ag
	if ah != c+b<<3 {
		H = I
		J = ah
		L = K + ag
		k = H
		I = J
		K = L
		goto K
	}
	goto v
t:
	Fn8633(m, 4, F)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	Fn8632(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
s:
	Fn12059(m, c, b, C, 512, base.B2i32(uint32(b) < 65))
	a = m.M
	goto u
o:
	E = b
	goto p
q:
	q = D
	goto r
L:
	aa = base.B2i32(uint32(Y) < uint32(aH))
	goto M
R:
	af = c + ac + 8
	goto Q
P:
	ab = -8
	ac = s + ab
	aI = *(*int32)(unsafe.Add(a, uint32(t+-4)))
	ad = *(*int32)(unsafe.Add(a, uint32(t+ab)))
	if ad == r {
		goto S
	}
	ae = base.B2i32(uint32(r) < uint32(ad))
T:
	if ae != 0 {
		s = ac
		goto O
	}
	goto R
S:
	ae = base.B2i32(uint32(Y) < uint32(aI))
	goto T
U:
	if uint32(g) < uint32(b) {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	if g == b {
		goto a
	}
	ay = g - b
	az = ay << 3
	if az == 0 {
		goto V
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, aA, aA+b<<3, az)
V:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = ay
	goto a
E:
	aT = m.G0
	e = aT - 32
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = v
	aE = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = aE | base.I64_extend_i32_u(e+8)
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = aE | base.I64_extend_i32_u(e+12)
	Fn8594(m, 16778292, e+16, 19779064)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ax = v + 1
	if b == ax {
		goto U
	}
	h = aw
	d = g
	u = u + 8
	v = ax
	goto x
D:
	if uint32(w) < uint32(x) {
		goto W
	}
	l = x
X:
	if uint32(z) < uint32(y) {
		goto Y
	}
	n = z
Z:
	if uint32(n) < uint32(l) {
		goto aa
	}
	au = n
ab:
	*(*int32)(unsafe.Add(a, uint32(an))) = au
	if uint32(l) < uint32(n) {
		goto ac
	}
	av = n
ad:
	*(*int32)(unsafe.Add(a, uint32(ak))) = av
	aw = h
	g = d
	goto d
z:
	am = w
	goto A
B:
	ao = y
	goto C
c:
	as = P + d<<3
	*(*int32)(unsafe.Add(a, uint32(as)+4)) = aJ
	*(*int32)(unsafe.Add(a, uint32(as))) = aK
	at = d + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = at
	aw = P
	g = at
	goto d
ae:
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	P = aS
	goto c
F:
	O = ar
	goto G
H:
	aR = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(l0))) = O
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aR
	m.G0 = f + 16
	goto ae
W:
	l = w
	goto X
Y:
	n = y
	goto Z
aa:
	au = l
	goto ab
ac:
	av = l
	goto ad
J:
	Fn8618(m, 0, aC, g, aB)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn11584(m *base.Module, l0 int32) {
	a := m.M
	var aG, i, b, c, R, j, S, A, B, q, T, r, U, V, W, aH int32
	var C, X, Y, D, k, E, F, l, G, H, I, J, K, L, aI, n int32
	var Z, aa, s, t, aJ, ab, ac, aK, ad, ae, af, aL, ag, ah, ai, h int32
	var d, u, v, aj, ak, w, al, x, am, an, y, z, ao, ap, aM, aN int32
	var aO, aP, f, N, aq, aQ, ar, O, as, aR, aS, aT, aU, aV, P, at int32
	var au, av, o, p, aw, ax, ay, g, az, aW, e, aA, aB, aC, Q, aD int32
	var aE, aX, aY int32
	var aF int64
	aG = m.G0
	i = aG - 16
	m.G0 = i
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	R = b + 1
	j = c
d:
	S = R + -1
	if uint32(S) < 2 {
		goto a
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(j+1))))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(j+3))))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	T = j + 2
	r = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	if q == r {
		goto e
	}
	U = base.B2i32(uint32(r) <= uint32(q))
f:
	if U != 0 {
		goto g
	}
	if uint32(A) < uint32(B) {
		goto h
	}
	V = B
i:
	if uint32(r) < uint32(q) {
		goto j
	}
	W = r
k:
	if uint32(V+1) < uint32(W) {
		R = S
		j = T
		goto d
	}
g:
	if uint32(b) < 2 {
		goto l
	}
	if uint32(b) < 21 {
		goto m
	}
	aH = m.G0
	C = aH - 4096
	m.G0 = C
	X = b - int32(uint32(b)>>1)
	Y = 4000000
	if uint32(b) < uint32(Y) {
		goto n
	}
	D = Y
o:
	if uint32(D) < uint32(X) {
		goto p
	}
	k = D
q:
	if uint32(k) < 2049 {
		goto r
	}
	E = k << 1
	if E|k <= -1 {
		goto s
	}
	F = Fn12722(m, E)
	a = m.M
	if F == 0 {
		goto t
	}
	Fn12054(m, c, b, F, k, base.B2i32(uint32(b) < 65))
	a = m.M
	Fn12725(m, F)
	a = m.M
u:
	m.G0 = C + 4096
v:
	ai = b
w:
	h = c
	d = ai
	u = 1
	v = 0
x:
	if uint32(d) <= uint32(b) {
		goto y
	}
	aj = h + d<<1
	ak = aj + -1
	w = int32(*(*uint8)(unsafe.Add(a, uint32(ak))))
	al = h + u
	x = int32(*(*uint8)(unsafe.Add(a, uint32(al))))
	if uint32(w) < uint32(x) {
		goto z
	}
	am = x
A:
	an = aj + -2
	y = int32(*(*uint8)(unsafe.Add(a, uint32(an))))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(al+-1))))
	if uint32(z) < uint32(y) {
		goto B
	}
	ao = z
C:
	if uint32(ao) <= uint32(am+1) {
		goto D
	}
y:
	if uint32(d) <= uint32(v) {
		goto E
	}
	ap = h + u
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(ap))))
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(ap+-1))))
	aO = *(*int32)(unsafe.Add(a, uint32(l0)))
	if d != aO {
		P = h
		goto b
	}
	aP = m.G0
	f = aP - 16
	m.G0 = f
	N = 4
	aq = *(*int32)(unsafe.Add(a, uint32(l0)))
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ar = aq << 1
	if uint32(N) < uint32(ar) {
		goto F
	}
	O = N
G:
	as = 1
	Fn12063(m, f+N, aq, aQ, O, as, 2)
	a = m.M
	aR = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if aR != as {
		goto H
	}
	aS = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aT = *(*int32)(unsafe.Add(a, uint32(f)+12))
	Fn8633(m, aS, aT)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
I:
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = b
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = 0
	Q = i + 4
	aD = 19778612
	aE = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	aX = *(*int32)(unsafe.Add(a, uint32(Q)))
	if aX != 1 {
		goto J
	}
	aY = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	Fn8618(m, aE, aY, g, aD)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = i + 16
	return
e:
	U = base.B2i32(uint32(B) <= uint32(A))
	goto f
h:
	V = A
	goto i
j:
	W = q
	goto k
l:
	if b != 0 {
		ai = 1
		goto w
	}
	Fn8594(m, 19779080, 83, 19779124)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	G = c
	I = c + 2
	K = 0
	l = G
	H = I
	J = K
K:
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l+3))))
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(l+1))))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l)+2)))
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if n == Z {
		goto L
	}
	aa = base.B2i32(uint32(n) < uint32(Z))
M:
	if aa != 1 {
		goto N
	}
	s = J
O:
	t = c + s
	aJ = int32(*(*uint16)(unsafe.Add(a, uint32(t))))
	*(*uint16)(unsafe.Add(a, uint32(t+2))) = uint16(aJ)
	if s != 0 {
		goto P
	}
	af = c
Q:
	aL = L<<8 | n
	*(*uint16)(unsafe.Add(a, uint32(af))) = uint16(aL)
N:
	ag = 2
	ah = H + ag
	if ah != c+b<<1 {
		G = H
		I = ah
		K = J + ag
		l = G
		H = I
		J = K
		goto K
	}
	goto v
t:
	Fn8633(m, 1, E)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
s:
	Fn8632(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
r:
	Fn12054(m, c, b, C, 2048, base.B2i32(uint32(b) < 65))
	a = m.M
	goto u
n:
	D = b
	goto o
p:
	k = X
	goto q
L:
	aa = base.B2i32(uint32(L) < uint32(aI))
	goto M
R:
	af = c + ac + 2
	goto Q
P:
	ab = -2
	ac = s + ab
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(t+-1))))
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(t+ab))))
	if n == ad {
		goto S
	}
	ae = base.B2i32(uint32(n) < uint32(ad))
T:
	if ae != 0 {
		s = ac
		goto O
	}
	goto R
S:
	ae = base.B2i32(uint32(L) < uint32(aK))
	goto T
U:
	if uint32(g) < uint32(b) {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	if g == b {
		goto a
	}
	aA = g - b
	aB = aA << 1
	if aB == 0 {
		goto V
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, aC, aC+b<<1, aB)
V:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aA
	goto a
E:
	aW = m.G0
	e = aW - 32
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = v
	aF = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = aF | base.I64_extend_i32_u(e+8)
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = aF | base.I64_extend_i32_u(e+12)
	Fn8594(m, 16778292, e+16, 19779064)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	az = v + 1
	if b == az {
		goto U
	}
	h = ay
	d = g
	u = u + 2
	v = az
	goto x
D:
	if uint32(y) < uint32(z) {
		goto W
	}
	o = z
X:
	if uint32(x) < uint32(w) {
		goto Y
	}
	p = x
Z:
	if uint32(p) < uint32(o) {
		goto aa
	}
	aw = p
ab:
	*(*uint8)(unsafe.Add(a, uint32(ak))) = uint8(aw)
	if uint32(o) < uint32(p) {
		goto ac
	}
	ax = p
ad:
	*(*uint8)(unsafe.Add(a, uint32(an))) = uint8(ax)
	ay = h
	g = d
	goto c
z:
	am = w
	goto A
B:
	ao = y
	goto C
b:
	at = 1
	au = P + d<<(uint(at)%32)
	*(*uint8)(unsafe.Add(a, uint32(au)+1)) = uint8(aM)
	*(*uint8)(unsafe.Add(a, uint32(au))) = uint8(aN)
	av = d + at
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = av
	ay = P
	g = av
	goto c
ae:
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	P = aV
	goto b
F:
	O = ar
	goto G
H:
	aU = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(l0))) = O
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aU
	m.G0 = f + 16
	goto ae
W:
	o = y
	goto X
Y:
	p = w
	goto Z
aa:
	aw = o
	goto ab
ac:
	ax = o
	goto ad
J:
	Fn8618(m, 0, aE, g, aD)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn11670(m *base.Module, l0 int32) {
	a := m.M
	var aF, i, b, c, S, j, T, B, C, q, U, r, V, W, X, aG int32
	var D, Y, Z, E, k, F, G, l, H, I, J, K, L, N, aH, n int32
	var aa, ab, s, t, aI, ac, ad, aJ, ae, af, ag, aK, ah, ai, aj, h int32
	var d, u, v, ak, al, w, am, x, an, ao, y, z, ap, aq, aL, aM int32
	var aN, aO, f, O, ar, aP, as, P, at, aQ, aR, aS, aT, aU, Q, au int32
	var av, aw, o, p, ax, ay, A, g, az, aV, e, aA, aB, R, aC, aD int32
	var aW, aX int32
	var aE int64
	aF = m.G0
	i = aF - 16
	m.G0 = i
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	S = b + 1
	j = c
d:
	T = S + -1
	if uint32(T) < 2 {
		goto a
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(j+1))))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(j+3))))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	U = j + 2
	r = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	if q == r {
		goto e
	}
	V = base.B2i32(uint32(r) <= uint32(q))
f:
	if V != 0 {
		goto g
	}
	if uint32(B) < uint32(C) {
		goto h
	}
	W = C
i:
	if uint32(r) < uint32(q) {
		goto j
	}
	X = r
k:
	if uint32(W+1) < uint32(X) {
		S = T
		j = U
		goto d
	}
g:
	if uint32(b) < 2 {
		goto l
	}
	if uint32(b) < 21 {
		goto m
	}
	aG = m.G0
	D = aG - 4096
	m.G0 = D
	Y = b - int32(uint32(b)>>1)
	Z = 4000000
	if uint32(b) < uint32(Z) {
		goto n
	}
	E = Z
o:
	if uint32(E) < uint32(Y) {
		goto p
	}
	k = E
q:
	if uint32(k) < 2049 {
		goto r
	}
	F = k << 1
	if F|k <= -1 {
		goto s
	}
	G = Fn12722(m, F)
	a = m.M
	if G == 0 {
		goto t
	}
	Fn12054(m, c, b, G, k, base.B2i32(uint32(b) < 65))
	a = m.M
	Fn12725(m, G)
	a = m.M
u:
	m.G0 = D + 4096
v:
	aj = b
w:
	h = c
	d = aj
	u = 1
	v = 0
x:
	if uint32(d) <= uint32(b) {
		goto y
	}
	ak = h + d<<1
	al = ak + -1
	w = int32(*(*uint8)(unsafe.Add(a, uint32(al))))
	am = h + u
	x = int32(*(*uint8)(unsafe.Add(a, uint32(am))))
	if uint32(w) < uint32(x) {
		goto z
	}
	an = x
A:
	ao = ak + -2
	y = int32(*(*uint8)(unsafe.Add(a, uint32(ao))))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(am+-1))))
	if uint32(z) < uint32(y) {
		goto B
	}
	ap = z
C:
	if uint32(ap) <= uint32(an+1) {
		goto D
	}
y:
	if uint32(d) <= uint32(v) {
		goto E
	}
	aq = h + u
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(aq))))
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(aq+-1))))
	aN = *(*int32)(unsafe.Add(a, uint32(l0)))
	if d != aN {
		Q = h
		goto b
	}
	aO = m.G0
	f = aO - 16
	m.G0 = f
	O = 4
	ar = *(*int32)(unsafe.Add(a, uint32(l0)))
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	as = ar << 1
	if uint32(O) < uint32(as) {
		goto F
	}
	P = O
G:
	at = 1
	Fn12063(m, f+O, ar, aP, P, at, 2)
	a = m.M
	aQ = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if aQ != at {
		goto H
	}
	aR = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aS = *(*int32)(unsafe.Add(a, uint32(f)+12))
	Fn8633(m, aR, aS)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
I:
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = b
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = 0
	R = i + 4
	aC = 19778612
	aD = *(*int32)(unsafe.Add(a, uint32(R)+4))
	aW = *(*int32)(unsafe.Add(a, uint32(R)))
	if aW != 1 {
		goto J
	}
	aX = *(*int32)(unsafe.Add(a, uint32(R)+8))
	Fn8618(m, aD, aX, g, aC)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = i + 16
	return
e:
	V = base.B2i32(uint32(C) <= uint32(B))
	goto f
h:
	W = B
	goto i
j:
	X = q
	goto k
l:
	if b != 0 {
		aj = 1
		goto w
	}
	Fn8594(m, 19779080, 83, 19779124)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	H = c
	J = c + 2
	L = 0
	l = H
	I = J
	K = L
K:
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l+3))))
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(l+1))))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l)+2)))
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if n == aa {
		goto L
	}
	ab = base.B2i32(uint32(n) < uint32(aa))
M:
	if ab != 1 {
		goto N
	}
	s = K
O:
	t = c + s
	aI = int32(*(*uint16)(unsafe.Add(a, uint32(t))))
	*(*uint16)(unsafe.Add(a, uint32(t+2))) = uint16(aI)
	if s != 0 {
		goto P
	}
	ag = c
Q:
	aK = N<<8 | n
	*(*uint16)(unsafe.Add(a, uint32(ag))) = uint16(aK)
N:
	ah = 2
	ai = I + ah
	if ai != c+b<<1 {
		H = I
		J = ai
		L = K + ah
		l = H
		I = J
		K = L
		goto K
	}
	goto v
t:
	Fn8633(m, 1, F)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
s:
	Fn8632(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
r:
	Fn12054(m, c, b, D, 2048, base.B2i32(uint32(b) < 65))
	a = m.M
	goto u
n:
	E = b
	goto o
p:
	k = Y
	goto q
L:
	ab = base.B2i32(uint32(N) < uint32(aH))
	goto M
R:
	ag = c + ad + 2
	goto Q
P:
	ac = -2
	ad = s + ac
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(t+-1))))
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(t+ac))))
	if n == ae {
		goto S
	}
	af = base.B2i32(uint32(n) < uint32(ae))
T:
	if af != 0 {
		s = ad
		goto O
	}
	goto R
S:
	af = base.B2i32(uint32(N) < uint32(aJ))
	goto T
U:
	if uint32(g) < uint32(b) {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	if g == b {
		goto a
	}
	aA = g - b
	aB = aA << 1
	if aB == 0 {
		goto V
	}
	base.MemoryCopy(m, A, A+b<<1, aB)
V:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aA
	goto a
E:
	aV = m.G0
	e = aV - 32
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = v
	aE = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = aE | base.I64_extend_i32_u(e+8)
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = aE | base.I64_extend_i32_u(e+12)
	Fn8594(m, 16778292, e+16, 19779064)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	az = v + 1
	if b == az {
		goto U
	}
	h = A
	d = g
	u = u + 2
	v = az
	goto x
D:
	if uint32(y) < uint32(z) {
		goto W
	}
	o = z
X:
	if uint32(x) < uint32(w) {
		goto Y
	}
	p = x
Z:
	if uint32(p) < uint32(o) {
		goto aa
	}
	ax = p
ab:
	*(*uint8)(unsafe.Add(a, uint32(al))) = uint8(ax)
	if uint32(o) < uint32(p) {
		goto ac
	}
	ay = p
ad:
	*(*uint8)(unsafe.Add(a, uint32(ao))) = uint8(ay)
	A = h
	g = d
	goto c
z:
	an = w
	goto A
B:
	ap = y
	goto C
b:
	au = 1
	av = Q + d<<(uint(au)%32)
	*(*uint8)(unsafe.Add(a, uint32(av)+1)) = uint8(aL)
	*(*uint8)(unsafe.Add(a, uint32(av))) = uint8(aM)
	aw = d + au
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aw
	A = Q
	g = aw
	goto c
ae:
	aU = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Q = aU
	goto b
F:
	P = as
	goto G
H:
	aT = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(l0))) = P
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aT
	m.G0 = f + 16
	goto ae
W:
	o = y
	goto X
Y:
	p = w
	goto Z
aa:
	ax = o
	goto ab
ac:
	ay = o
	goto ad
J:
	Fn8618(m, 0, aD, g, aC)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn12184(m *base.Module, l0 int32) {
	a := m.M
	var l, K, b, r, f, s, t, e, n, g, L, N, O, u, P, Q int32
	var h, v, d, w, R, S, T, U, V, x, i, y, o, j, W, z int32
	var A, X, p, B, q, C, Y, D, E, F, k, G, Z, aa, H, ab int32
	var ac, ad, ae, c int32
	var I, af, ag, J int64
	l = 0
	K = m.G0
	b = K - 64
	m.G0 = b
	r = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+11)) = uint8(r)
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = 4
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 0
	I = 17179869184
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = b + 40
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = b + 11
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = b + 12
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if f == l {
		j = l
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	t = 0
	e = t
	n = t
c:
	g = s + n
	L = *(*int32)(unsafe.Add(a, uint32(g+4)))
	N = *(*int32)(unsafe.Add(a, uint32(g+8)))
	O = Fn12185(m, b+52, L, N)
	a = m.M
	if O == 0 {
		goto d
	}
	u = n + 16
	if f<<4 != u {
		e = e + 1
		n = u
		goto c
	}
	j = f
a:
	W = *(*int32)(unsafe.Add(a, uint32(b)+40))
	z = *(*int32)(unsafe.Add(a, uint32(b)+44))
	A = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if A == 0 {
		goto e
	}
	X = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	p = z
	B = A << 2
f:
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	if uint32(j) <= uint32(q) {
		goto g
	}
	C = 4
	Y = 0
	*(*uint8)(unsafe.Add(a, uint32(X+q<<(uint(C)%32))+12)) = uint8(Y)
	D = B + -4
	if D != 0 {
		p = p + C
		B = D
		goto f
	}
e:
	if W != 0 {
		Fn12726(m, z)
		a = m.M
	}
	E = *(*int32)(unsafe.Add(a, uint32(b)+16))
	F = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if F == 0 {
		goto h
	}
	k = E
	G = F
i:
	Z = *(*int32)(unsafe.Add(a, uint32(k)))
	if Z != 0 {
		aa = *(*int32)(unsafe.Add(a, uint32(k+4)))
		Fn12726(m, aa)
		a = m.M
	}
	H = G + -1
	if H != 0 {
		k = k + 12
		G = H
		goto i
	}
h:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if ab != 0 {
		Fn12726(m, E)
		a = m.M
	}
	ac = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if ac != 0 {
		ad = *(*int32)(unsafe.Add(a, uint32(b)+28))
		Fn12726(m, ad)
		a = m.M
	}
	m.G0 = b + 64
	return
d:
	P = *(*int32)(unsafe.Add(a, uint32(g)))
	if P != 0 {
		Q = *(*int32)(unsafe.Add(a, uint32(g+4)))
		Fn12726(m, Q)
		a = m.M
	}
	if uint32(f) <= uint32(e+1) {
		o = e
		goto j
	}
	h = e
	v = e ^ -1 + f
	d = g + 16
k:
	w = d + 4
	R = *(*int32)(unsafe.Add(a, uint32(w)))
	S = *(*int32)(unsafe.Add(a, uint32(d+8)))
	T = Fn12185(m, b+52, R, S)
	a = m.M
	if T != 0 {
		goto l
	}
	U = *(*int32)(unsafe.Add(a, uint32(d)))
	if U == 0 {
		i = h
		goto b
	}
	V = *(*int32)(unsafe.Add(a, uint32(w)))
	Fn12726(m, V)
	a = m.M
	i = h
b:
	y = v + -1
	if y != 0 {
		h = i
		v = y
		d = d + 16
		goto k
	}
	o = i
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = o
	j = o
	goto a
l:
	x = s + h<<4
	af = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(x)+8)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(x))) = ag
	i = h + 1
	goto b
g:
	ae = m.G0
	c = ae - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = q
	J = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = J | base.I64_extend_i32_u(c+8)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = J | base.I64_extend_i32_u(c+12)
	Fn8594(m, 16778292, c+16, 19830692)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn12239(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var aa, e, C, D, v, E, w, ab, F, f, d, l, G, x, ac, n int32
	var H, I, J, ad, j, ae, y, K, af, ag, ah, ai, L, N, O, p int32
	var z, A, P, Q, R, o, g, k, S, aj, h, ak, al, i, am, T int32
	var an, ao, U, ap, q, B, r, aq, b, s, ar, c, as, V int32
	var t, W, X, u, Y, Z, at int64
	aa = m.G0
	e = aa - 16
	m.G0 = e
	if l3 == 0 {
		goto a
	}
	C = 3
	D = l3 << (uint(C) % 32)
	v = l2 + 4
	E = D
	w = 0
d:
	ab = *(*int32)(unsafe.Add(a, uint32(v)))
	if ab != 0 {
		f = w
		goto e
	}
	F = E + -8
	if F != 0 {
		v = v + 8
		E = F
		w = w + 1
		goto d
	}
	f = int32(uint32(D+-8)>>(uint(C)%32)) + 1
e:
	if uint32(l3) < uint32(f) {
		goto f
	}
	if l3 == f {
		goto a
	}
	d = l3 - f
	l = l2 + f<<3
g:
	G = 16
	if uint32(d) < uint32(G) {
		goto h
	}
	x = G
i:
	ac = m.G0
	n = ac - 16
	m.G0 = n
	H = -1
	if H < x {
		goto j
	}
	*(*int32)(unsafe.Add(a, _consts[116])) = 28
	j = H
c:
	m.G0 = n + 16
	if j != -1 {
		goto k
	}
	ae = *(*int32)(unsafe.Add(a, _consts[164]))
	if ae == 20103312 {
		goto l
	}
	*(*int32)(unsafe.Add(a, _consts[164])) = 20103312
l:
	y = 0
	K = *(*int32)(unsafe.Add(a, _consts[116]))
	*(*uint8)(unsafe.Add(a, uint32(e)+11)) = uint8(y)
	*(*uint16)(unsafe.Add(a, uint32(e)+9)) = uint16(y)
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = K
	*(*uint8)(unsafe.Add(a, uint32(e)+8)) = uint8(y)
	af = *(*int32)(unsafe.Add(a, _consts[164]))
	ag = *(*int32)(unsafe.Add(a, uint32(af)+8))
	ah = m.T0[ag].(func(*base.Module, int32) int32)(m, K)
	a = m.M
	if ah != 0 {
		q = d
		B = l
		goto b
	}
	V = e + 8
m:
	at = *(*int64)(unsafe.Add(a, uint32(V)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = at
n:
	m.G0 = e + 16
	return
a:
	as = 255
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(as)
	goto n
o:
	s = 20103916
	ar = m.G0
	c = ar - 32
	m.G0 = c
	if uint32(d) < uint32(g) {
		goto p
	}
	if uint32(d) < uint32(d) {
		goto q
	}
	u = base.I64_extend_i32_u(int32(4630)) << 32
	if uint32(g) <= uint32(d) {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = u | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = u | base.I64_extend_i32_u(c+8)
	Fn8594(m, 16778123, c+16, s)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	r = 20103916
	aq = m.G0
	b = aq - 32
	m.G0 = b
	if uint32(l3) < uint32(f) {
		goto s
	}
	if uint32(l3) < uint32(l3) {
		goto t
	}
	t = base.I64_extend_i32_u(int32(4630)) << 32
	if uint32(f) <= uint32(l3) {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = t | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = t | base.I64_extend_i32_u(b+8)
	Fn8594(m, 16778123, b+16, r)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	if q != 0 {
		d = q
		l = B
		goto g
	}
	goto a
k:
	ai = 255
	*(*uint8)(unsafe.Add(a, uint32(e)+8)) = uint8(ai)
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = j
	if j != 0 {
		goto v
	}
	V = 20104552
	goto m
h:
	x = d
	goto i
j:
	I = 0
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = I
	J = Fn12360(m, 2, l, x, n+12)
	a = m.M
	if J != I {
		*(*int32)(unsafe.Add(a, _consts[116])) = J
		j = -1
		goto c
	}
	ad = *(*int32)(unsafe.Add(a, uint32(n)+12))
	j = ad
	goto c
v:
	L = 3
	N = d << (uint(L) % 32)
	O = N
	p = j
	z = 0
	A = l + 4
w:
	P = *(*int32)(unsafe.Add(a, uint32(A)))
	if uint32(p) < uint32(P) {
		o = p
		g = z
		goto x
	}
	Q = p - P
	R = O + -8
	if R != 0 {
		O = R
		p = Q
		z = z + 1
		A = A + 8
		goto w
	}
	o = Q
	g = int32(uint32(N+-8)>>(uint(L)%32)) + 1
x:
	if uint32(d) < uint32(g) {
		goto o
	}
	if d != g {
		goto y
	}
	if o != 0 {
		goto z
	}
	goto a
A:
	T = d - g
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = S - o
	an = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = an + o
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if ao != 3 {
		q = T
		B = k
		goto b
	}
	U = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ap = *(*int32)(unsafe.Add(a, uint32(U)+12))
	m.T0[ap].(func(*base.Module, int32))(m, U)
	a = m.M
	q = T
	B = k
	goto b
z:
	al = m.G0
	i = al - 32
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = 79
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = 20103860
	am = 1
	*(*uint16)(unsafe.Add(a, uint32(i)+28)) = uint16(am)
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = 20103900
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = i + 12
	Fn11145(m, i+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
y:
	k = l + g<<3
	S = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if uint32(o) <= uint32(S) {
		goto A
	}
	aj = m.G0
	h = aj - 32
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = 71
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = 20103808
	ak = 1
	*(*uint16)(unsafe.Add(a, uint32(h)+28)) = uint16(ak)
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = 20103844
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = h + 12
	Fn11145(m, h+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
u:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = t | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = t | base.I64_extend_i32_u(b+8)
	Fn8594(m, 16778798, b+16, r)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
t:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l3
	X = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = X | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = X | base.I64_extend_i32_u(b+8)
	Fn8594(m, 16778798, b+16, r)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
s:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l3
	W = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = W | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = W | base.I64_extend_i32_u(b+8)
	Fn8594(m, 16778741, b+16, r)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
r:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = u | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = u | base.I64_extend_i32_u(c+8)
	Fn8594(m, 16778798, c+16, s)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
	Z = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = Z | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = Z | base.I64_extend_i32_u(c+8)
	Fn8594(m, 16778798, c+16, s)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
	Y = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = Y | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = Y | base.I64_extend_i32_u(c+8)
	Fn8594(m, 16778741, c+16, s)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn12268(m *base.Module) {
	a := m.M
	var O, P, f, y, Q, R, d, k, S, i, r, z, T, g, U, s int32
	var A, V, W, X, Y, t, B, e, l, Z, j, u, C, aa, h, ab int32
	var v, D, ac, ad, ae, af, w, E, ag, ah, n, ai, b, o, aj, c int32
	var F, G, ak, H, I, al, x, am int32
	var p, J, K, q, L, N int64
	O = 0
	P = m.G0
	f = P - 16
	m.G0 = f
	y = *(*int32)(unsafe.Add(a, _consts[165]))
	*(*int32)(unsafe.Add(a, _consts[165])) = y + 1
	if y < O {
		goto e
	}
	Q = 0
	R = int32(*(*uint8)(unsafe.Add(a, _consts[166])))
	if R == Q {
		goto f
	}
	d = 50
	k = 20103994
g:
	S = m.G0
	i = S - 16
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = k
	r = Fn12360(m, 2, i+8, 1, i+4)
	a = m.M
	if r == 0 {
		goto h
	}
	if r == 76 {
		goto i
	}
	z = r
j:
	*(*int32)(unsafe.Add(a, _consts[116])) = z
	g = -1
k:
	m.G0 = i + 16
	if g != -1 {
		goto l
	}
	U = *(*int32)(unsafe.Add(a, _consts[164]))
	if U == 20103312 {
		goto m
	}
	*(*int32)(unsafe.Add(a, _consts[164])) = 20103312
m:
	s = 0
	A = *(*int32)(unsafe.Add(a, _consts[116]))
	*(*uint8)(unsafe.Add(a, uint32(f)+3)) = uint8(s)
	*(*uint16)(unsafe.Add(a, uint32(f)+1)) = uint16(s)
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(s)
	V = *(*int32)(unsafe.Add(a, _consts[164]))
	W = *(*int32)(unsafe.Add(a, uint32(V)+8))
	X = m.T0[W].(func(*base.Module, int32) int32)(m, A)
	a = m.M
	if X != 0 {
		t = d
		B = k
		goto b
	}
	H = f
	I = A
n:
	al = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	if al != 3 {
		goto a
	}
	x = I
o:
	am = *(*int32)(unsafe.Add(a, uint32(x)+12))
	m.T0[am].(func(*base.Module, int32))(m, x)
	a = m.M
	Fn12222(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	Fn12222(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if ak != 3 {
		goto a
	}
	x = G
	goto o
p:
	o = 20105040
	aj = m.G0
	c = aj - 32
	m.G0 = c
	if uint32(e) < uint32(h) {
		goto q
	}
	if uint32(e) < uint32(e) {
		goto r
	}
	q = base.I64_extend_i32_u(int32(4630)) << 32
	if uint32(h) <= uint32(e) {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = q | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = q | base.I64_extend_i32_u(c+8)
	Fn8594(m, 16778123, c+16, o)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
t:
	n = 20105040
	ai = m.G0
	b = ai - 32
	m.G0 = b
	if uint32(d) < uint32(g) {
		goto u
	}
	if uint32(d) < uint32(d) {
		goto v
	}
	p = base.I64_extend_i32_u(int32(4630)) << 32
	if uint32(g) <= uint32(d) {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = p | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = p | base.I64_extend_i32_u(b+8)
	Fn8594(m, 16778123, b+16, n)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	ag = 0
	ah = *(*int32)(unsafe.Add(a, _consts[167]))
	*(*int32)(unsafe.Add(a, _consts[167])) = ah + 1
	*(*uint8)(unsafe.Add(a, _consts[166])) = uint8(ag)
	Fn11392(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	e = 22
	l = 20103972
x:
	Z = m.G0
	j = Z - 16
	m.G0 = j
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = l
	u = Fn12360(m, 2, j+8, 1, j+4)
	a = m.M
	if u == 0 {
		goto y
	}
	if u == 76 {
		goto z
	}
	C = u
A:
	*(*int32)(unsafe.Add(a, _consts[116])) = C
	h = -1
B:
	m.G0 = j + 16
	if h != -1 {
		goto C
	}
	ab = *(*int32)(unsafe.Add(a, _consts[164]))
	if ab == 20103312 {
		goto D
	}
	*(*int32)(unsafe.Add(a, _consts[164])) = 20103312
D:
	v = 0
	D = *(*int32)(unsafe.Add(a, _consts[116]))
	*(*uint8)(unsafe.Add(a, uint32(f)+11)) = uint8(v)
	*(*uint16)(unsafe.Add(a, uint32(f)+9)) = uint16(v)
	*(*uint8)(unsafe.Add(a, uint32(f)+8)) = uint8(v)
	ac = *(*int32)(unsafe.Add(a, _consts[164]))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	ae = m.T0[ad].(func(*base.Module, int32) int32)(m, D)
	a = m.M
	if ae != 0 {
		w = e
		E = l
		goto d
	}
	F = f + 8
	G = D
	goto c
b:
	if t != 0 {
		d = t
		k = B
		goto g
	}
	goto a
l:
	Y = 255
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(Y)
	if g != 0 {
		goto E
	}
	H = 20104552
	I = 20104540
	goto n
h:
	T = *(*int32)(unsafe.Add(a, uint32(i)+4))
	g = T
	goto k
i:
	z = 8
	goto j
E:
	if uint32(d) < uint32(g) {
		goto t
	}
	t = d - g
	B = k + g
	goto b
d:
	if w != 0 {
		e = w
		l = E
		goto x
	}
	goto a
C:
	af = 255
	*(*uint8)(unsafe.Add(a, uint32(f)+8)) = uint8(af)
	if h != 0 {
		goto F
	}
	F = 20104552
	G = 20104540
	goto c
y:
	aa = *(*int32)(unsafe.Add(a, uint32(j)+4))
	h = aa
	goto B
z:
	C = 8
	goto A
F:
	if uint32(e) < uint32(h) {
		goto p
	}
	w = e - h
	E = l + h
	goto d
w:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = p | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = p | base.I64_extend_i32_u(b+8)
	Fn8594(m, 16778798, b+16, n)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
v:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	K = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = K | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = K | base.I64_extend_i32_u(b+8)
	Fn8594(m, 16778798, b+16, n)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
u:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	J = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = J | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = J | base.I64_extend_i32_u(b+8)
	Fn8594(m, 16778741, b+16, n)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
s:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = q | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = q | base.I64_extend_i32_u(c+8)
	Fn8594(m, 16778798, c+16, o)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
r:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = e
	N = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = N | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = N | base.I64_extend_i32_u(c+8)
	Fn8594(m, 16778798, c+16, o)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = e
	L = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = L | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = L | base.I64_extend_i32_u(c+8)
	Fn8594(m, 16778741, c+16, o)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn12589(m *base.Module, l0 float64) float64 {
	a := m.M
	var d, h, i int64
	var z, j, k, f, A int32
	var l, b, n, o, e, B, C, p, q, r, D, E, F, G, H, I float64
	var J, K, L, s, N, t, u, O, P, Q, c, v, w, x, g, R float64
	var S, T, U, V, W, X, y float64
	_, _ = z, A
	d = base.I64_reinterpret_f64(l0)
	if !(581272283906047 < uint64(d+-4606800540372828160)) {
		z = 0
		l = *(*float64)(unsafe.Add(a, _consts[169]))
		b = base.F64_add(l0, float64(-1))
		n = base.F64_reinterpret_i64(base.I64_reinterpret_f64(b) & -4294967296)
		o = base.F64_mul(l, n)
		e = base.F64_mul(b, b)
		B = *(*float64)(unsafe.Add(a, _consts[180]))
		C = *(*float64)(unsafe.Add(a, _consts[181]))
		p = base.F64_mul(e, base.F64_add(base.F64_mul(b, B), C))
		q = base.F64_add(o, p)
		r = base.F64_mul(e, e)
		D = *(*float64)(unsafe.Add(a, _consts[182]))
		E = *(*float64)(unsafe.Add(a, _consts[183]))
		F = *(*float64)(unsafe.Add(a, _consts[184]))
		G = *(*float64)(unsafe.Add(a, _consts[185]))
		H = *(*float64)(unsafe.Add(a, _consts[186]))
		I = *(*float64)(unsafe.Add(a, _consts[187]))
		J = *(*float64)(unsafe.Add(a, _consts[188]))
		K = *(*float64)(unsafe.Add(a, _consts[189]))
		L = *(*float64)(unsafe.Add(a, _consts[179]))
		return base.F64_add(q, base.F64_add(base.F64_mul(r, base.F64_add(base.F64_mul(r, base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(b, D), E)), base.F64_add(base.F64_mul(b, F), G))), base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(b, H), I)), base.F64_add(base.F64_mul(b, J), K)))), base.F64_add(base.F64_add(base.F64_mul(base.F64_sub(b, n), l), base.F64_mul(b, L)), base.F64_add(p, base.F64_sub(o, q)))))
	}
	j = base.I32_wrap_i64(int64(uint64(d) >> 48))
	if 4294934559 < uint32(j+-32752) {
		h = d
		goto a
	}
	if base.F64_ne(l0, float64(0)) != 0 {
		goto c
	}
	return math.Float64frombits(uint64(0xfff0000000000000))
b:
	return y
a:
	i = h + -4604367669032910848
	f = base.I32_wrap_i64(int64(uint64(i)>>46)) & 63 << 4
	N = *(*float64)(unsafe.Add(a, uint32(f)+uint32(_consts[168])))
	t = base.F64_add(N, base.F64_convert_i64_s(i>>52))
	A = 0
	u = *(*float64)(unsafe.Add(a, _consts[169]))
	O = *(*float64)(unsafe.Add(a, uint32(f)+uint32(_consts[170])))
	P = *(*float64)(unsafe.Add(a, uint32(f)+uint32(_consts[171])))
	Q = *(*float64)(unsafe.Add(a, uint32(f)+uint32(_consts[172])))
	c = base.F64_mul(O, base.F64_sub(base.F64_sub(base.F64_reinterpret_i64(h-i&-4503599627370496), P), Q))
	v = base.F64_reinterpret_i64(base.I64_reinterpret_f64(c) & -4294967296)
	w = base.F64_mul(u, v)
	x = base.F64_add(t, w)
	g = base.F64_mul(c, c)
	R = *(*float64)(unsafe.Add(a, _consts[173]))
	S = *(*float64)(unsafe.Add(a, _consts[174]))
	T = *(*float64)(unsafe.Add(a, _consts[175]))
	U = *(*float64)(unsafe.Add(a, _consts[176]))
	V = *(*float64)(unsafe.Add(a, _consts[177]))
	W = *(*float64)(unsafe.Add(a, _consts[178]))
	X = *(*float64)(unsafe.Add(a, _consts[179]))
	y = base.F64_add(x, base.F64_add(base.F64_mul(g, base.F64_add(base.F64_mul(base.F64_mul(g, g), base.F64_add(base.F64_mul(c, R), S)), base.F64_add(base.F64_mul(g, base.F64_add(base.F64_mul(c, T), U)), base.F64_add(base.F64_mul(c, V), W)))), base.F64_add(base.F64_add(base.F64_mul(base.F64_sub(c, v), u), base.F64_mul(X, c)), base.F64_add(w, base.F64_sub(t, x)))))
	goto b
c:
	if d == 9218868437227405312 {
		y = l0
		goto b
	}
	if d < 0 {
		goto d
	}
	k = 32752
	if j&k != k {
		goto e
	}
d:
	s = base.F64_sub(l0, l0)
	return base.F64_div(s, s)
e:
	h = base.I64_reinterpret_f64(base.F64_mul(l0, float64(4.503599627370496e+15))) + -234187180623265792
	goto a
}
