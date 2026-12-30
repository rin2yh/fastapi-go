//go:build !arm64 && !amd64

package p34

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/p/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/p/p33"
	"unsafe"
)

func Fn163(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var aq, b, w, ar, as, x, d, q, at, au, av, y, aw, ax, j, z int32
	var A, ay, B, az, aA, C, e, r, aB, aC, aD, D, aE, aF, k, E int32
	var F, aG, G, aH, aI, H, f, s, aJ, I, aK, aL, J, aM, aN, l int32
	var K, L, aO, N, aP, aQ, O, g, t, aR, P, aS, aT, Q, aU, aV int32
	var n, R, S, aW, T, aX, aY, U, h, u, aZ, a0, a1, V, a2, a3 int32
	var o, W, X, a4, Y, a5, a6, Z, i, v, a7, a8, a9, aa, ba, bb int32
	var p, ab, ac, bc, bd, be, bf, bg int32
	var bh, bi, bj, bk, ad, bl, bm, bn, bo, bp, bq, br, bs, bt, ae, bu int64
	var bv, bw, bx, by, bz, bA, bB, bC, af, bD, bE, bF, bG, bH, bI, bJ int64
	var bK, bL, ag, bM, bN, bO, bP, bQ, bR, bS, bT, bU, ah, bV, bW, bX int64
	var bY, bZ, b0, b1, b2, b3, ai, b4, b5, b6, b7, b8, b9, ca, cb, cc int64
	var cd, aj, ce, cf, cg, ch, ci, cj, ck, cl, cm, cn, ak, co, cp, cq int64
	var cr, cs, ct, cu, cv, cw, cx, al, cy, cz, cA, cB, cC, cD, cE, cF int64
	var cG, cH, am, cI, cJ, cK, cL, cM, cN, cO, cP, cQ, cR, an, cS, cT int64
	var cU, cV, cW, cX, cY, cZ, c0, c1, ao, c2, c3, c4, c5, c6, c7, c8 int64
	var c9, da, db, ap, dc, dd, de, df, dg, dh, di, dj, dk, dl, dm, dn int64
	var do, dp, dq, c int64
	aq = m.G0
	b = aq - 128
	m.G0 = b
	w = m.G1
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(w)+uint32(_consts[0]))))
	if ar != 3 {
		goto i
	}
	y = w + 509092
j:
	aw = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(y)))
	j = m.Env.PyUnicode_FromStringAndSize(m, aw+41751, int32(10))
	a = m.M
	if j == 0 {
		goto k
	}
	Fn166(m, b+8, l1, j, ax)
	a = m.M
	z = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < z {
		goto c
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = A
	if A != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
c:
	ad = 1
	bl = *(*int64)(unsafe.Add(a, uint32(b)+8))
	if bl != ad {
		goto l
	}
	bm = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bp
	c = ad
a:
	*(*int64)(unsafe.Add(a, uint32(l0))) = c
	m.G0 = b + 128
	return
k:
	ay = m.G1
	Fn167(m, ay+525588)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	bh = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 1
	goto c
i:
	as = m.G0
	x = 16
	d = as - x
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 0
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = q + 511480
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = q + 509036
	at = m.G2
	Fn196(m, b+88, q+509052, at+1, q+41751, 10, d+4)
	a = m.M
	m.G0 = d + x
	au = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if au != 0 {
		goto m
	}
	av = *(*int32)(unsafe.Add(a, uint32(b)+92))
	y = av
	goto j
l:
	B = m.G1
	az = int32(*(*uint8)(unsafe.Add(a, uint32(B)+uint32(_consts[1]))))
	if az != 3 {
		goto n
	}
	D = B + 513256
o:
	aE = m.G1
	aF = *(*int32)(unsafe.Add(a, uint32(D)))
	k = m.Env.PyUnicode_FromStringAndSize(m, aE+41782, int32(12))
	a = m.M
	if k == 0 {
		goto p
	}
	Fn166(m, b+8, l1, k, aF)
	a = m.M
	E = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < E {
		goto d
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = F
	if F != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
d:
	ae = 1
	bu = *(*int64)(unsafe.Add(a, uint32(b)+8))
	if bu != ae {
		goto q
	}
	bv = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = by
	c = ae
	goto a
p:
	aG = m.G1
	Fn167(m, aG+525588)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
r:
	bq = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bt
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 1
	goto d
n:
	aA = m.G0
	C = 16
	e = aA - C
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 0
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = r + 514228
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = r + 68004
	aB = m.G2
	Fn196(m, b+88, r+513216, aB+2, r+41782, 12, e+4)
	a = m.M
	m.G0 = e + C
	aC = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if aC != 0 {
		goto r
	}
	aD = *(*int32)(unsafe.Add(a, uint32(b)+92))
	D = aD
	goto o
q:
	G = m.G1
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(G)+uint32(_consts[2]))))
	if aH != 3 {
		goto s
	}
	J = G + 509704
t:
	aM = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(J)))
	l = m.Env.PyUnicode_FromStringAndSize(m, aM+474120, int32(4))
	a = m.M
	if l == 0 {
		goto u
	}
	Fn166(m, b+8, l1, l, aN)
	a = m.M
	K = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < K {
		goto e
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = L
	if L != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
e:
	af = 1
	bD = *(*int64)(unsafe.Add(a, uint32(b)+8))
	if bD != af {
		goto v
	}
	bE = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bH
	c = af
	goto a
u:
	aO = m.G1
	Fn167(m, aO+525588)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
w:
	bz = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bC
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 1
	goto e
s:
	aI = m.G0
	H = 16
	f = aI - H
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 0
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = s + 511624
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = s + 509648
	aJ = m.G2
	I = 4
	Fn196(m, b+88, s+509664, aJ+3, s+474120, I, f+I)
	a = m.M
	m.G0 = f + H
	aK = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if aK != 0 {
		goto w
	}
	aL = *(*int32)(unsafe.Add(a, uint32(b)+92))
	J = aL
	goto t
v:
	N = m.G1
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(N)+uint32(_consts[3]))))
	if aP != 3 {
		goto x
	}
	Q = N + 511776
y:
	aU = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(Q)))
	n = m.Env.PyUnicode_FromStringAndSize(m, aU+41794, int32(3))
	a = m.M
	if n == 0 {
		goto z
	}
	Fn166(m, b+8, l1, n, aV)
	a = m.M
	R = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < R {
		goto f
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = S
	if S != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
f:
	ag = 1
	bM = *(*int64)(unsafe.Add(a, uint32(b)+8))
	if bM != ag {
		goto A
	}
	bN = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bQ
	c = ag
	goto a
z:
	aW = m.G1
	Fn167(m, aW+525588)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
B:
	bI = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bL
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 1
	goto f
x:
	aQ = m.G0
	O = 16
	g = aQ - O
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = 0
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = t + 512628
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = t + 68004
	aR = m.G2
	P = 4
	Fn196(m, b+88, t+511736, aR+P, t+41794, 3, g+P)
	a = m.M
	m.G0 = g + O
	aS = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if aS != 0 {
		goto B
	}
	aT = *(*int32)(unsafe.Add(a, uint32(b)+92))
	Q = aT
	goto y
A:
	T = m.G1
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(T)+uint32(_consts[4]))))
	if aX != 3 {
		goto C
	}
	V = T + 513852
D:
	a2 = m.G1
	a3 = *(*int32)(unsafe.Add(a, uint32(V)))
	o = m.Env.PyUnicode_FromStringAndSize(m, a2+41988, int32(19))
	a = m.M
	if o == 0 {
		goto E
	}
	Fn166(m, b+8, l1, o, a3)
	a = m.M
	W = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < W {
		goto g
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = X
	if X != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
g:
	ah = 1
	bV = *(*int64)(unsafe.Add(a, uint32(b)+8))
	if bV != ah {
		goto F
	}
	bW = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bZ
	c = ah
	goto a
E:
	a4 = m.G1
	Fn167(m, a4+525588)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
G:
	bR = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bU
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 1
	goto g
C:
	aY = m.G0
	U = 16
	h = aY - U
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = 0
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = u + 514872
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = u + 68004
	aZ = m.G2
	Fn196(m, b+88, u+513812, aZ+5, u+41988, 19, h+4)
	a = m.M
	m.G0 = h + U
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if a0 != 0 {
		goto G
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+92))
	V = a1
	goto D
F:
	Y = m.G1
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+uint32(_consts[5]))))
	if a5 != 3 {
		goto H
	}
	aa = Y + 510316
I:
	ba = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(aa)))
	p = m.Env.PyUnicode_FromStringAndSize(m, ba+41952, int32(18))
	a = m.M
	if p == 0 {
		goto J
	}
	Fn166(m, b+8, l1, p, bb)
	a = m.M
	ab = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ab {
		goto h
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ac
	if ac != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
h:
	ai = 1
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+8))
	if b4 != ai {
		goto K
	}
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = b8
	c = ai
	goto a
J:
	bc = m.G1
	Fn167(m, bc+525588)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
L:
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = b3
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 1
	goto h
H:
	a6 = m.G0
	Z = 16
	i = a6 - Z
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = 0
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = v + 510516
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = v + 68004
	a7 = m.G2
	Fn196(m, b+88, v+510276, a7+6, v+41952, 18, i+4)
	a = m.M
	m.G0 = i + Z
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if a8 != 0 {
		goto L
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+92))
	aa = a9
	goto I
K:
	Fn173(m, b+88, l1)
	a = m.M
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+88))
	if b9 != 1 {
		goto M
	}
	ca = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cd
b:
	c = 1
	goto a
M:
	Fn174(m, b+88, l1)
	a = m.M
	aj = 1
	ce = *(*int64)(unsafe.Add(a, uint32(b)+88))
	if ce == aj {
		cf = *(*int64)(unsafe.Add(a, uint32(b)+120))
		*(*int64)(unsafe.Add(a, uint32(l0)+32)) = cf
		cg = *(*int64)(unsafe.Add(a, uint32(b)+112))
		*(*int64)(unsafe.Add(a, uint32(l0)+24)) = cg
		ch = *(*int64)(unsafe.Add(a, uint32(b)+104))
		*(*int64)(unsafe.Add(a, uint32(l0)+16)) = ch
		ci = *(*int64)(unsafe.Add(a, uint32(b)+96))
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ci
		c = aj
		goto a
	}
	Fn175(m, b+88, l1)
	a = m.M
	cj = *(*int64)(unsafe.Add(a, uint32(b)+88))
	if cj == 1 {
		ck = *(*int64)(unsafe.Add(a, uint32(b)+120))
		*(*int64)(unsafe.Add(a, uint32(l0)+32)) = ck
		cl = *(*int64)(unsafe.Add(a, uint32(b)+112))
		*(*int64)(unsafe.Add(a, uint32(l0)+24)) = cl
		cm = *(*int64)(unsafe.Add(a, uint32(b)+104))
		*(*int64)(unsafe.Add(a, uint32(l0)+16)) = cm
		cn = *(*int64)(unsafe.Add(a, uint32(b)+96))
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cn
		goto b
	}
	Fn176(m, b+88, l1)
	a = m.M
	ak = 1
	co = *(*int64)(unsafe.Add(a, uint32(b)+88))
	if co == ak {
		cp = *(*int64)(unsafe.Add(a, uint32(b)+120))
		*(*int64)(unsafe.Add(a, uint32(l0)+32)) = cp
		cq = *(*int64)(unsafe.Add(a, uint32(b)+112))
		*(*int64)(unsafe.Add(a, uint32(l0)+24)) = cq
		cr = *(*int64)(unsafe.Add(a, uint32(b)+104))
		*(*int64)(unsafe.Add(a, uint32(l0)+16)) = cr
		cs = *(*int64)(unsafe.Add(a, uint32(b)+96))
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cs
		c = ak
		goto a
	}
	Fn177(m, b+88, l1)
	a = m.M
	ct = *(*int64)(unsafe.Add(a, uint32(b)+88))
	if ct == 1 {
		cu = *(*int64)(unsafe.Add(a, uint32(b)+120))
		*(*int64)(unsafe.Add(a, uint32(l0)+32)) = cu
		cv = *(*int64)(unsafe.Add(a, uint32(b)+112))
		*(*int64)(unsafe.Add(a, uint32(l0)+24)) = cv
		cw = *(*int64)(unsafe.Add(a, uint32(b)+104))
		*(*int64)(unsafe.Add(a, uint32(l0)+16)) = cw
		cx = *(*int64)(unsafe.Add(a, uint32(b)+96))
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cx
		goto b
	}
	Fn178(m, b+88, l1)
	a = m.M
	al = 1
	cy = *(*int64)(unsafe.Add(a, uint32(b)+88))
	if cy == al {
		cz = *(*int64)(unsafe.Add(a, uint32(b)+120))
		*(*int64)(unsafe.Add(a, uint32(l0)+32)) = cz
		cA = *(*int64)(unsafe.Add(a, uint32(b)+112))
		*(*int64)(unsafe.Add(a, uint32(l0)+24)) = cA
		cB = *(*int64)(unsafe.Add(a, uint32(b)+104))
		*(*int64)(unsafe.Add(a, uint32(l0)+16)) = cB
		cC = *(*int64)(unsafe.Add(a, uint32(b)+96))
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cC
		c = al
		goto a
	}
	Fn179(m, b+88, l1)
	a = m.M
	cD = *(*int64)(unsafe.Add(a, uint32(b)+88))
	if cD == 1 {
		cE = *(*int64)(unsafe.Add(a, uint32(b)+120))
		*(*int64)(unsafe.Add(a, uint32(l0)+32)) = cE
		cF = *(*int64)(unsafe.Add(a, uint32(b)+112))
		*(*int64)(unsafe.Add(a, uint32(l0)+24)) = cF
		cG = *(*int64)(unsafe.Add(a, uint32(b)+104))
		*(*int64)(unsafe.Add(a, uint32(l0)+16)) = cG
		cH = *(*int64)(unsafe.Add(a, uint32(b)+96))
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cH
		goto b
	}
	Fn180(m, b+88, l1)
	a = m.M
	am = 1
	cI = *(*int64)(unsafe.Add(a, uint32(b)+88))
	if cI == am {
		cJ = *(*int64)(unsafe.Add(a, uint32(b)+120))
		*(*int64)(unsafe.Add(a, uint32(l0)+32)) = cJ
		cK = *(*int64)(unsafe.Add(a, uint32(b)+112))
		*(*int64)(unsafe.Add(a, uint32(l0)+24)) = cK
		cL = *(*int64)(unsafe.Add(a, uint32(b)+104))
		*(*int64)(unsafe.Add(a, uint32(l0)+16)) = cL
		cM = *(*int64)(unsafe.Add(a, uint32(b)+96))
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cM
		c = am
		goto a
	}
	Fn181(m, b+88, l1)
	a = m.M
	cN = *(*int64)(unsafe.Add(a, uint32(b)+88))
	if cN == 1 {
		cO = *(*int64)(unsafe.Add(a, uint32(b)+120))
		*(*int64)(unsafe.Add(a, uint32(l0)+32)) = cO
		cP = *(*int64)(unsafe.Add(a, uint32(b)+112))
		*(*int64)(unsafe.Add(a, uint32(l0)+24)) = cP
		cQ = *(*int64)(unsafe.Add(a, uint32(b)+104))
		*(*int64)(unsafe.Add(a, uint32(l0)+16)) = cQ
		cR = *(*int64)(unsafe.Add(a, uint32(b)+96))
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cR
		goto b
	}
	Fn182(m, b+88, l1)
	a = m.M
	an = 1
	cS = *(*int64)(unsafe.Add(a, uint32(b)+88))
	if cS == an {
		cT = *(*int64)(unsafe.Add(a, uint32(b)+120))
		*(*int64)(unsafe.Add(a, uint32(l0)+32)) = cT
		cU = *(*int64)(unsafe.Add(a, uint32(b)+112))
		*(*int64)(unsafe.Add(a, uint32(l0)+24)) = cU
		cV = *(*int64)(unsafe.Add(a, uint32(b)+104))
		*(*int64)(unsafe.Add(a, uint32(l0)+16)) = cV
		cW = *(*int64)(unsafe.Add(a, uint32(b)+96))
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cW
		c = an
		goto a
	}
	bd = m.G1
	Fn183(m, b+88, bd+500048, l1)
	a = m.M
	cX = *(*int64)(unsafe.Add(a, uint32(b)+88))
	if cX == 1 {
		cY = *(*int64)(unsafe.Add(a, uint32(b)+120))
		*(*int64)(unsafe.Add(a, uint32(l0)+32)) = cY
		cZ = *(*int64)(unsafe.Add(a, uint32(b)+112))
		*(*int64)(unsafe.Add(a, uint32(l0)+24)) = cZ
		c0 = *(*int64)(unsafe.Add(a, uint32(b)+104))
		*(*int64)(unsafe.Add(a, uint32(l0)+16)) = c0
		c1 = *(*int64)(unsafe.Add(a, uint32(b)+96))
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c1
		goto b
	}
	be = m.G1
	Fn183(m, b+88, be+500912, l1)
	a = m.M
	ao = 1
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+88))
	if c2 == ao {
		c3 = *(*int64)(unsafe.Add(a, uint32(b)+120))
		*(*int64)(unsafe.Add(a, uint32(l0)+32)) = c3
		c4 = *(*int64)(unsafe.Add(a, uint32(b)+112))
		*(*int64)(unsafe.Add(a, uint32(l0)+24)) = c4
		c5 = *(*int64)(unsafe.Add(a, uint32(b)+104))
		*(*int64)(unsafe.Add(a, uint32(l0)+16)) = c5
		c6 = *(*int64)(unsafe.Add(a, uint32(b)+96))
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c6
		c = ao
		goto a
	}
	bf = m.G1
	Fn183(m, b+88, bf+500512, l1)
	a = m.M
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+88))
	if c7 == 1 {
		c8 = *(*int64)(unsafe.Add(a, uint32(b)+120))
		*(*int64)(unsafe.Add(a, uint32(l0)+32)) = c8
		c9 = *(*int64)(unsafe.Add(a, uint32(b)+112))
		*(*int64)(unsafe.Add(a, uint32(l0)+24)) = c9
		da = *(*int64)(unsafe.Add(a, uint32(b)+104))
		*(*int64)(unsafe.Add(a, uint32(l0)+16)) = da
		db = *(*int64)(unsafe.Add(a, uint32(b)+96))
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = db
		goto b
	}
	bg = m.G1
	Fn183(m, b+88, bg+500344, l1)
	a = m.M
	ap = 1
	dc = *(*int64)(unsafe.Add(a, uint32(b)+88))
	if dc == ap {
		dd = *(*int64)(unsafe.Add(a, uint32(b)+120))
		*(*int64)(unsafe.Add(a, uint32(l0)+32)) = dd
		de = *(*int64)(unsafe.Add(a, uint32(b)+112))
		*(*int64)(unsafe.Add(a, uint32(l0)+24)) = de
		df = *(*int64)(unsafe.Add(a, uint32(b)+104))
		*(*int64)(unsafe.Add(a, uint32(l0)+16)) = df
		dg = *(*int64)(unsafe.Add(a, uint32(b)+96))
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dg
		c = ap
		goto a
	}
	Fn184(m, b+88, l1)
	a = m.M
	dh = *(*int64)(unsafe.Add(a, uint32(b)+88))
	if dh == 1 {
		di = *(*int64)(unsafe.Add(a, uint32(b)+120))
		*(*int64)(unsafe.Add(a, uint32(l0)+32)) = di
		dj = *(*int64)(unsafe.Add(a, uint32(b)+112))
		*(*int64)(unsafe.Add(a, uint32(l0)+24)) = dj
		dk = *(*int64)(unsafe.Add(a, uint32(b)+104))
		*(*int64)(unsafe.Add(a, uint32(l0)+16)) = dk
		dl = *(*int64)(unsafe.Add(a, uint32(b)+96))
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dl
		goto b
	}
	Fn185(m, b+48, l1)
	a = m.M
	dm = *(*int64)(unsafe.Add(a, uint32(b)+48))
	if dm != 1 {
		c = 0
		goto a
	}
	dn = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = dn
	do = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = do
	dp = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = dp
	dq = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dq
	goto b
}
func Fn392(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var ac, bQ, bR, bS, bT, bU, bV, bW, bX, bY, aX, bZ, b0, aY, ad, ae int64
	var b1, b2, b3, b4, aZ, b5, b6, af, w, J, a0, b7, a1, a2, a3, ag int64
	var ah, b8, b9, ca, cb, a4, cc, cd, ai, aj, ak, al, am, an, ao, ap int64
	var aq, B, s, t, ar, as, at, C, i, l, a5, K, L, x, a6, a7 int64
	var y, N, z, O, a8, au, a9, A, ba, bb, bc, ce int64
	var cf, b, av, cg, ch, ci, bd, cj, ck, p, P, cl, cm, cn, co, cp int32
	var Q, be, cq, bf, f, cr, R, cs, ct, cu, cv, cw, cx, cy, q, cz int32
	var cA, cB, bg, aw, bh, bi, cC, S, cD, cE, cF, cG, cH, T, bj, cI int32
	var bk, g, cJ, cK, cL, cM, cN, cO, n, cP, ax, bl, bm, bn, o, bo int32
	var ay, U, az, cQ, V, W, cR, cS, cT, cU, cV, aA, X, bp, cW, h int32
	var cX, cY, cZ, c0, c1, c2, Y, aB, aC, aD, aE, aF, bq, aG, aH, br int32
	var aI, aJ, aK, aL, aM, aN, aO, aP, aQ, D, u, E, F, G, H, bs int32
	var bt, Z, aR, aS, aT, aU, c3, bu, bv, I, bw, bx, aa, by, bz, c4 int32
	var v, bA, c5, bB, bC, aV, aW, c6, c7, c8, c9, da, bD, c, ab, db int32
	var d, bE, e, dc, j, dd, bF, de, bG, df, k, dg, bH, dh, bI, di int32
	var dj, r, dk, dl, dm, dn, bJ, do, bK, dp, bL, dq, bM, dr, ds, dt int32
	var du, dv, dw, dx, dy, dz, dA, bN, dB, bO, dC, bP, dD, dE, dF, dG int32
	var dH int32
	ac = 0
	cf = m.G0
	b = cf - 176
	m.G0 = b
	av = m.G1
	bQ = *(*int64)(unsafe.Add(a, uint32(av)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+132)) = bQ
	cg = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = b + 175
	if cg != 2 {
		goto m
	}
	bd = av + 504332
n:
	cj = *(*int32)(unsafe.Add(a, uint32(l1)))
	ck = *(*int32)(unsafe.Add(a, uint32(bd)))
	p = m.Env.PyObject_GetAttr(m, cj, ck)
	a = m.M
	if p != 0 {
		goto o
	}
	P = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if P == 0 {
		goto p
	}
	cl = m.G1
	cm = *(*int32)(unsafe.Add(a, uint32(P)+4))
	cn = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[10])))
	if cn == 2 {
		goto q
	}
	Fn187(m, b+175)
	a = m.M
q:
	co = m.G1
	cp = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[11])))
	if cm == cp {
		goto r
	}
	Q = b + 8
	be = 0
	cq = m.G0
	bf = 48
	f = cq - bf
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = P
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+8)) = uint8(be)
	*(*uint8)(unsafe.Add(a, uint32(f)+36)) = uint8(be)
	cr = 1
	*(*uint8)(unsafe.Add(a, uint32(f)+47)) = uint8(cr)
	Fn3039(m, f+36, f+47)
	a = m.M
	bR = *(*int64)(unsafe.Add(a, uint32(f)+32))
	*(*int64)(unsafe.Add(a, uint32(Q)+24)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(f)+24))
	*(*int64)(unsafe.Add(a, uint32(Q)+16)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(f)+16))
	*(*int64)(unsafe.Add(a, uint32(Q)+8)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(Q))) = bU
	m.G0 = f + bf
s:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	R = b + 8
	bV = *(*int64)(unsafe.Add(a, uint32(R)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(R)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(R)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(R)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bY
b:
	m.G0 = b + 176
	return
m:
	ch = m.G1
	ci = Fn272(m, ch+504328, b+128)
	a = m.M
	bd = ci
	goto n
a:
	l = base.I64_extend_i32_u(I)<<32 | C&4294967295
	bw = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bw {
		goto j
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bx
	if bx != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
j:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = 4294967296
	aa = b + 128
	by = 36
	bz = 1
	c4 = m.G0
	v = c4 - 16
	m.G0 = v
	bA = *(*int32)(unsafe.Add(a, uint32(aa)))
	c5 = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	bB = 8
	bC = bA << 1
	if uint32(by) < uint32(bC) {
		goto t
	}
	aV = by
u:
	if uint32(aV) < uint32(bB) {
		goto v
	}
	aW = aV
w:
	Fn259(m, v+4, bA, c5, aW, bz, bz)
	a = m.M
	c6 = *(*int32)(unsafe.Add(a, uint32(v)+4))
	if c6 != 1 {
		goto x
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(v)+8))
	c8 = *(*int32)(unsafe.Add(a, uint32(v)+12))
	Fn257(m, c7, c8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	*(*uint16)(unsafe.Add(a, uint32(l0)+37)) = uint16(Z)
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = at
	*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(aS)
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = aT
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = aR
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	c3 = int32(uint32(Z) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(l0+39))) = uint8(c3)
	*(*uint32)(unsafe.Add(a, uint32(l0)+24)) = uint32(as)
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ar<<8 | base.I64_extend_i32_u(aU)&255
	bu = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bu {
		goto b
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bv
	if bv != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto b
c:
	bs = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bs {
		goto k
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bt
	if bt != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	if H != 0 {
		Z = D
		aR = u
		ar = B
		as = s
		at = t
		aS = E
		aT = F
		aU = G
		goto d
	}
	I = u
	C = s
	i = t
	goto a
e:
	D = aM
	u = aN
	B = ao
	s = ap
	t = aq
	E = 0
	F = aO
	G = aP
	H = aQ
	goto c
f:
	m.Env.PyLong_FreeExport(m, b+104)
	a = m.M
	aM = aI
	aN = aJ
	ao = w
	ap = am
	aq = an
	aO = aK
	aP = 0
	aQ = aL
	goto e
l:
	*(*int32)(unsafe.Add(a, uint32(aH)+4)) = aG
	aI = aG
	aJ = aH
	am = 1
	an = 0
	aK = br
	aL = 1
	goto f
g:
	aF = m.Env.Malloc(m, int32(8))
	a = m.M
	if aF == 0 {
		goto y
	}
	bq = m.G1
	*(*int32)(unsafe.Add(a, uint32(aF))) = bq + 205026
	aG = 31
	aH = aF
	br = bq + 525812
	goto l
h:
	if uint64(w) <= 25769803775 {
		aI = n
		aJ = aD
		am = ak
		an = al
		aK = aE
		aL = bm
		goto f
	}
	goto g
i:
	aD = 0
	ak = ai
	al = aj
	aE = aC
	goto h
z:
	Fn193(m, W)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
A:
	Fn2748(m, 8, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
B:
	Fn2748(m, 8, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
C:
	Fn2748(m, 8, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
D:
	Fn193(m, S)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
r:
	Fn193(m, P)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	Fn457(m, b+128, p)
	a = m.M
	cs = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if cs != 1 {
		goto E
	}
	aX = *(*int64)(unsafe.Add(a, uint32(b)+136))
	ct = int32(*(*uint16)(unsafe.Add(a, uint32(b)+165)))
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(b+167))))
	bZ = int64(*(*uint32)(unsafe.Add(a, uint32(b+152))))
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+144))
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(b)+164)))
	cw = *(*int32)(unsafe.Add(a, uint32(b)+160))
	cx = *(*int32)(unsafe.Add(a, uint32(b)+156))
	Z = ct | cu<<16
	aR = cx
	ar = int64(uint64(aX) >> 8)
	as = bZ
	at = b0
	aS = cv
	aT = cw
	aU = base.I32_wrap_i64(aX)
	goto d
p:
	Fn189(m, b+8)
	a = m.M
	goto s
E:
	cy = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(b)+132))
	cz = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[8])))
	if cz == 2 {
		goto F
	}
	Fn458(m)
	a = m.M
F:
	cA = m.G1
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(cA)+uint32(_consts[9]))))
	if cB != 0 {
		goto G
	}
	aY = 0
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aY
	bg = m.Env.PyLong_AsNativeBytes(m, q, b+128, int32(16), int32(15))
	a = m.M
	if bg <= -1 {
		goto H
	}
	if 16 < uint32(bg) {
		goto I
	}
	ad = int64(*(*uint32)(unsafe.Add(a, uint32(b)+136)))
	ae = *(*int64)(unsafe.Add(a, uint32(b)+128))
	aw = *(*int32)(unsafe.Add(a, uint32(b)+140))
	bh = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bh {
		I = aw
		C = ad
		i = ae
		goto a
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bi
	if bi != 0 {
		I = aw
		C = ad
		i = ae
		goto a
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	I = aw
	C = ad
	i = ae
	goto a
I:
	Y = m.Env.Malloc(m, int32(8))
	a = m.M
	if Y == 0 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(Y)+4)) = 31
	aB = m.G1
	*(*int32)(unsafe.Add(a, uint32(Y))) = aB + 205026
	aM = aB
	aN = Y
	ao = ac
	ap = 1
	aq = 0
	aO = aB + 525812
	aP = 0
	aQ = 1
	goto e
H:
	W = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if W == 0 {
		goto J
	}
	cR = m.G1
	cS = *(*int32)(unsafe.Add(a, uint32(W)+4))
	cT = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[10])))
	if cT == 2 {
		goto K
	}
	Fn187(m, b+175)
	a = m.M
K:
	cU = m.G1
	cV = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[11])))
	if cS == cV {
		goto z
	}
	aA = 48
	X = b + aA
	bp = 0
	cW = m.G0
	h = cW - aA
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = W
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(h)+8)) = uint8(bp)
	*(*uint8)(unsafe.Add(a, uint32(h)+36)) = uint8(bp)
	cX = 1
	*(*uint8)(unsafe.Add(a, uint32(h)+47)) = uint8(cX)
	Fn3039(m, h+36, h+47)
	a = m.M
	b8 = *(*int64)(unsafe.Add(a, uint32(h)+32))
	*(*int64)(unsafe.Add(a, uint32(X)+24)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(h)+24))
	*(*int64)(unsafe.Add(a, uint32(X)+16)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(h)+16))
	*(*int64)(unsafe.Add(a, uint32(X)+8)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, uint32(X))) = cb
	m.G0 = h + aA
L:
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+48))
	cY = int32(*(*uint16)(unsafe.Add(a, uint32(b)+77)))
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(b+79))))
	cc = int64(*(*uint32)(unsafe.Add(a, uint32(b+64))))
	cd = *(*int64)(unsafe.Add(a, uint32(b)+56))
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+76)))
	c1 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	c2 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	D = cY | cZ<<16
	u = c2
	B = int64(uint64(a4) >> 8)
	s = cc
	t = cd
	E = c0
	F = c1
	G = base.I32_wrap_i64(a4)
	H = 1
	goto c
G:
	cC = m.Env.PyLong_Export(m, q, b+80)
	a = m.M
	if -1 < cC {
		goto M
	}
	S = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if S == 0 {
		goto N
	}
	cD = m.G1
	cE = *(*int32)(unsafe.Add(a, uint32(S)+4))
	cF = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[10])))
	if cF == 2 {
		goto O
	}
	Fn187(m, b+175)
	a = m.M
O:
	cG = m.G1
	cH = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[11])))
	if cE == cH {
		goto D
	}
	T = b + 136
	bj = 0
	cI = m.G0
	bk = 48
	g = cI - bk
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = S
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(g)+8)) = uint8(bj)
	*(*uint8)(unsafe.Add(a, uint32(g)+36)) = uint8(bj)
	cJ = 1
	*(*uint8)(unsafe.Add(a, uint32(g)+47)) = uint8(cJ)
	Fn3039(m, g+36, g+47)
	a = m.M
	b1 = *(*int64)(unsafe.Add(a, uint32(g)+32))
	*(*int64)(unsafe.Add(a, uint32(T)+24)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(g)+24))
	*(*int64)(unsafe.Add(a, uint32(T)+16)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(g)+16))
	*(*int64)(unsafe.Add(a, uint32(T)+8)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(T))) = b4
	m.G0 = g + bk
P:
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+136))
	cK = int32(*(*uint16)(unsafe.Add(a, uint32(b)+165)))
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(b+167))))
	b5 = int64(*(*uint32)(unsafe.Add(a, uint32(b+152))))
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+144))
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(b)+164)))
	cN = *(*int32)(unsafe.Add(a, uint32(b)+160))
	cO = *(*int32)(unsafe.Add(a, uint32(b)+156))
	D = cK | cL<<16
	u = cO
	B = int64(uint64(aZ) >> 8)
	s = b5
	t = b6
	E = cM
	F = cN
	G = base.I32_wrap_i64(aZ)
	H = 1
	goto c
M:
	af = *(*int64)(unsafe.Add(a, uint32(b)+80))
	n = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if n == 0 {
		goto Q
	}
	w = *(*int64)(unsafe.Add(a, uint32(b)+88))
	cP = *(*int32)(unsafe.Add(a, uint32(b)+100))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cP
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = af
	if w&255 == 0 {
		goto R
	}
	ax = m.Env.Malloc(m, int32(8))
	a = m.M
	if ax == 0 {
		goto C
	}
	bl = m.G1
	*(*int32)(unsafe.Add(a, uint32(ax))) = bl + 204988
	aG = 38
	aH = ax
	br = bl + 525796
	goto l
N:
	Fn189(m, b+136)
	a = m.M
	goto P
Q:
	if -1 < af {
		goto S
	}
	U = m.Env.Malloc(m, int32(8))
	a = m.M
	if U == 0 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = 38
	az = m.G1
	*(*int32)(unsafe.Add(a, uint32(U))) = az + 204988
	aM = az
	aN = U
	ao = ac
	ap = 1
	aq = 0
	aO = az + 525796
	aP = 0
	aQ = 1
	goto e
R:
	J = 0
	bm = 0
	a0 = int64(uint64(w) >> 32)
	if base.B2i32(a0 == J) != bm {
		ai = J
		aj = 0
		aC = 0
		goto i
	}
	bn = *(*int32)(unsafe.Add(a, uint32(n)))
	o = (base.I32_wrap_i64(a0) + -1) & 1073741823
	if o == 0 {
		ai = J
		aj = base.I64_extend_i32_u(bn)
		aC = o
		goto i
	}
	b7 = int64(*(*uint32)(unsafe.Add(a, uint32(n)+4)))
	a1 = b7<<30 | base.I64_extend_i32_u(bn)
	if o == 1 {
		aD = 0
		ak = J
		al = a1
		aE = o
		goto h
	}
	a2 = int64(*(*uint32)(unsafe.Add(a, uint32(n)+8)))
	a3 = int64(uint64(a2) >> 4)
	ag = a2<<60 | a1
	if o == 2 {
		ai = a3
		aj = ag
		aC = o
		goto i
	}
	bo = *(*int32)(unsafe.Add(a, uint32(n)+12))
	ah = base.I64_extend_i32_u(bo)<<26 | a3
	if o == 3 {
		aD = int32(uint32(bo) >> 6)
		ak = ah
		al = ag
		aE = o
		goto h
	}
	ay = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if 255 < uint32(ay) {
		goto g
	}
	if 25769803776 <= uint64(w) {
		goto g
	}
	aI = ay
	aJ = base.I32_wrap_i64(int64(uint64(base.I64_extend_i32_u(ay)<<56|ah) >> 32))
	am = ah
	an = ag
	aK = o
	aL = 0
	goto f
S:
	cQ = m.G1
	V = 0
	D = n
	u = V
	B = ac
	s = 0
	t = af
	E = V
	F = cQ + 525796
	G = V
	H = V
	goto c
J:
	Fn189(m, b+48)
	a = m.M
	goto L
y:
	Fn2748(m, 8, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	if H == 0 {
		I = u
		C = s
		i = t
		goto a
	}
	Z = D
	aR = u
	ar = B
	as = s
	at = t
	aS = E
	aT = F
	aU = G
	goto d
T:
	da = *(*int32)(unsafe.Add(a, uint32(b)+132))
	bD = *(*int32)(unsafe.Add(a, uint32(b)+136))
	c = da + bD
	ab = 45
	*(*uint8)(unsafe.Add(a, uint32(c)+23)) = uint8(ab)
	*(*uint8)(unsafe.Add(a, uint32(c)+18)) = uint8(ab)
	*(*uint8)(unsafe.Add(a, uint32(c)+13)) = uint8(ab)
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(ab)
	db = m.G1
	d = db + 477204
	a5 = 255
	bE = base.I32_wrap_i64(i & a5)
	e = 15
	dc = int32(*(*uint8)(unsafe.Add(a, uint32(d+bE&e))))
	*(*uint8)(unsafe.Add(a, uint32(c)+35)) = uint8(dc)
	j = 4
	dd = int32(*(*uint8)(unsafe.Add(a, uint32(d+int32(uint32(bE)>>(uint(j)%32))))))
	*(*uint8)(unsafe.Add(a, uint32(c)+34)) = uint8(dd)
	K = 56
	L = 65280
	x = 40
	a6 = i<<(uint(K)%64) | i&L<<(uint(x)%64)
	a7 = 48
	bF = base.I32_wrap_i64(int64(uint64(a6) >> (uint(a7) % 64)))
	de = int32(*(*uint8)(unsafe.Add(a, uint32(d+bF&e))))
	*(*uint8)(unsafe.Add(a, uint32(c)+33)) = uint8(de)
	y = 8
	N = 4278190080
	z = 24
	O = 16711680
	a8 = int64(uint64(i)>>(uint(y)%64))&N | int64(uint64(i)>>(uint(z)%64))&O | (int64(uint64(i)>>(uint(x)%64))&L | int64(uint64(i)>>(uint(K)%64)))
	bG = base.I32_wrap_i64(a8)
	df = int32(*(*uint8)(unsafe.Add(a, uint32(d+bG&e))))
	*(*uint8)(unsafe.Add(a, uint32(c)+20)) = uint8(df)
	k = 240
	dg = int32(*(*uint8)(unsafe.Add(a, uint32(d+int32(uint32(bF&k)>>(uint(j)%32))))))
	*(*uint8)(unsafe.Add(a, uint32(c)+32)) = uint8(dg)
	au = a6 | (i&O<<(uint(z)%64) | i&N<<(uint(y)%64))
	bH = base.I32_wrap_i64(int64(uint64(au) >> (uint(x) % 64)))
	dh = int32(*(*uint8)(unsafe.Add(a, uint32(d+bH&e))))
	*(*uint8)(unsafe.Add(a, uint32(c)+31)) = uint8(dh)
	a9 = 32
	bI = base.I32_wrap_i64(int64(uint64(au) >> (uint(a9) % 64)))
	di = int32(*(*uint8)(unsafe.Add(a, uint32(d+bI&e))))
	*(*uint8)(unsafe.Add(a, uint32(c)+29)) = uint8(di)
	dj = int32(*(*uint8)(unsafe.Add(a, uint32(d+int32(uint32(bG&k)>>(uint(j)%32))))))
	*(*uint8)(unsafe.Add(a, uint32(c)+19)) = uint8(dj)
	r = base.I32_wrap_i64(int64(uint64(l)>>(uint(y)%64))&N | int64(uint64(l)>>(uint(z)%64))&O | (int64(uint64(l)>>(uint(x)%64))&L | int64(uint64(l)>>(uint(K)%64))))
	dk = int32(*(*uint8)(unsafe.Add(a, uint32(d+int32(uint32(r)>>28)))))
	*(*uint8)(unsafe.Add(a, uint32(c)+6)) = uint8(dk)
	dl = int32(*(*uint8)(unsafe.Add(a, uint32(d+r&e))))
	*(*uint8)(unsafe.Add(a, uint32(c)+1)) = uint8(dl)
	dm = int32(*(*uint8)(unsafe.Add(a, uint32(d+int32(uint32(bH&k)>>(uint(j)%32))))))
	*(*uint8)(unsafe.Add(a, uint32(c)+30)) = uint8(dm)
	dn = int32(*(*uint8)(unsafe.Add(a, uint32(d+int32(uint32(bI&k)>>(uint(j)%32))))))
	*(*uint8)(unsafe.Add(a, uint32(c)+28)) = uint8(dn)
	A = au | a8
	bJ = base.I32_wrap_i64(int64(uint64(A) >> (uint(z) % 64)))
	do = int32(*(*uint8)(unsafe.Add(a, uint32(d+bJ&e))))
	*(*uint8)(unsafe.Add(a, uint32(c)+27)) = uint8(do)
	ba = 16
	bK = base.I32_wrap_i64(int64(uint64(A) >> (uint(ba) % 64)))
	dp = int32(*(*uint8)(unsafe.Add(a, uint32(d+bK&e))))
	*(*uint8)(unsafe.Add(a, uint32(c)+25)) = uint8(dp)
	bL = base.I32_wrap_i64(int64(uint64(A) >> (uint(y) % 64)))
	dq = int32(*(*uint8)(unsafe.Add(a, uint32(d+bL&e))))
	*(*uint8)(unsafe.Add(a, uint32(c)+22)) = uint8(dq)
	bb = l<<(uint(K)%64) | l&L<<(uint(x)%64)
	bc = bb | (l&O<<(uint(z)%64) | l&N<<(uint(y)%64))
	bM = base.I32_wrap_i64(int64(uint64(bc) >> (uint(a9) % 64)))
	dr = int32(*(*uint8)(unsafe.Add(a, uint32(d+bM&e))))
	*(*uint8)(unsafe.Add(a, uint32(c)+10)) = uint8(dr)
	ds = int32(*(*uint8)(unsafe.Add(a, uint32(d+int32(uint32(r)>>24)&e))))
	*(*uint8)(unsafe.Add(a, uint32(c)+7)) = uint8(ds)
	dt = int32(*(*uint8)(unsafe.Add(a, uint32(d+int32(uint32(r)>>16)&e))))
	*(*uint8)(unsafe.Add(a, uint32(c)+5)) = uint8(dt)
	du = int32(*(*uint8)(unsafe.Add(a, uint32(d+int32(uint32(r)>>20)&e))))
	*(*uint8)(unsafe.Add(a, uint32(c)+4)) = uint8(du)
	dv = int32(*(*uint8)(unsafe.Add(a, uint32(d+int32(uint32(r)>>8)&e))))
	*(*uint8)(unsafe.Add(a, uint32(c)+3)) = uint8(dv)
	dw = int32(*(*uint8)(unsafe.Add(a, uint32(d+int32(uint32(r)>>12)&e))))
	*(*uint8)(unsafe.Add(a, uint32(c)+2)) = uint8(dw)
	dx = int32(*(*uint8)(unsafe.Add(a, uint32(d+int32(uint32(r&k)>>(uint(j)%32))))))
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(dx)
	dy = int32(*(*uint8)(unsafe.Add(a, uint32(d+int32(uint32(bJ&k)>>(uint(j)%32))))))
	*(*uint8)(unsafe.Add(a, uint32(c)+26)) = uint8(dy)
	dz = int32(*(*uint8)(unsafe.Add(a, uint32(d+int32(uint32(bK&k)>>(uint(j)%32))))))
	*(*uint8)(unsafe.Add(a, uint32(c)+24)) = uint8(dz)
	dA = int32(*(*uint8)(unsafe.Add(a, uint32(d+int32(uint32(bL&k)>>(uint(j)%32))))))
	*(*uint8)(unsafe.Add(a, uint32(c)+21)) = uint8(dA)
	bN = base.I32_wrap_i64(l&a5 | A<<(uint(y)%64))
	dB = int32(*(*uint8)(unsafe.Add(a, uint32(d+bN&e))))
	*(*uint8)(unsafe.Add(a, uint32(c)+17)) = uint8(dB)
	bO = base.I32_wrap_i64(int64(uint64(bb)>>(uint(a7)%64)) | A<<(uint(ba)%64))
	dC = int32(*(*uint8)(unsafe.Add(a, uint32(d+bO&e))))
	*(*uint8)(unsafe.Add(a, uint32(c)+15)) = uint8(dC)
	bP = base.I32_wrap_i64(int64(uint64(bc)>>(uint(x)%64)) | A<<(uint(z)%64))
	dD = int32(*(*uint8)(unsafe.Add(a, uint32(d+bP&e))))
	*(*uint8)(unsafe.Add(a, uint32(c)+12)) = uint8(dD)
	dE = int32(*(*uint8)(unsafe.Add(a, uint32(d+int32(uint32(bM&k)>>(uint(j)%32))))))
	*(*uint8)(unsafe.Add(a, uint32(c)+9)) = uint8(dE)
	dF = int32(*(*uint8)(unsafe.Add(a, uint32(d+int32(uint32(bN&k)>>(uint(j)%32))))))
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(dF)
	dG = int32(*(*uint8)(unsafe.Add(a, uint32(d+int32(uint32(bO&k)>>(uint(j)%32))))))
	*(*uint8)(unsafe.Add(a, uint32(c)+14)) = uint8(dG)
	dH = int32(*(*uint8)(unsafe.Add(a, uint32(d+int32(uint32(bP&k)>>(uint(j)%32))))))
	*(*uint8)(unsafe.Add(a, uint32(c)+11)) = uint8(dH)
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = bD + 36
	ce = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = ce
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	goto b
t:
	aV = bC
	goto u
v:
	aW = bB
	goto w
x:
	c9 = *(*int32)(unsafe.Add(a, uint32(v)+8))
	*(*int32)(unsafe.Add(a, uint32(aa))) = aW
	*(*int32)(unsafe.Add(a, uint32(aa)+4)) = c9
	m.G0 = v + 16
	goto T
}
func Fn454(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var ap, b, I, g, h, aq, t, ar, as, k, at, au, av, aw, l, J int32
	var ax, ay, az, aA, n, aB, aC, aD, aE, aF, aG, e, aH, A, aI, K int32
	var B, aJ, aK, aL, aM, L, aN, aO, aP, aQ, aR, o, aS, aT, aU, aV int32
	var N, O, aW, aX, u, aY, aZ, a0, a1, a2, v, P, a3, Q, d, a4 int32
	var w, C, a5, a6, a7, R, a8, a9, ba, bb, x, S, T, U, V, c int32
	var W, i, bc, X, y, bd, be, p, bf, bg, bh, bi, q, bj, bk, bl int32
	var bm, r, bn, bo, bp, bq, br, bs, f, bt, D, bu, Y, E, bv, bw int32
	var bx, by, Z, bz, bA, bB, bC, bD, s, bE, bF, bG, bH, aa, ab, bI int32
	var bJ, z, bK, j, bL, bM, ac, bN, bO, bP, bQ, F, ad, ae, af, ag int32
	var ah, ai int32
	var bR, bS, bT, bU, bV, bW, bX, bY, bZ, b0, b1, b2, b3, b4, b5, b6 int64
	var b7, b8, b9, ca, cb, cc, G, aj, ak, al, cd, ce, cf, cg, ch, ci int64
	var cj, ck, cl, cm, cn, co, cp, H, am, an, ao, cq, cr, cs, ct, cu int64
	ap = m.G0
	b = ap - 240
	m.G0 = b
	I = *(*int32)(unsafe.Add(a, uint32(l2)+160))
	g = *(*int32)(unsafe.Add(a, uint32(l2)+164))
	if I|g != 0 {
		goto q
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
a:
	m.G0 = b + 240
	return
q:
	h = 0
	if g == h {
		c = h
		goto b
	}
	aq = m.G15
	if g == aq {
		c = h
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(t)+87)))
	if ar&32 != 0 {
		goto r
	}
	as = m.G14
	k = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < k {
		l = t
		goto e
	}
	at = m.G14
	*(*int32)(unsafe.Add(a, uint32(at))) = k + 1
	if k == 1073741823 {
		l = t
		goto e
	}
	au = m.G14
	*(*int32)(unsafe.Add(a, uint32(au))) = k
	if k != 0 {
		l = t
		goto e
	}
	av = m.G14
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
	aw = *(*int32)(unsafe.Add(a, uint32(g)+4))
	l = aw
e:
	J = l2 + 164
	ax = m.G22
	if l == ax {
		goto k
	}
	ay = m.G22
	az = m.Env.PyType_IsSubtype(m, l, ay)
	a = m.M
	if az != 0 {
		goto k
	}
	aA = m.G22
	n = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741824 <= n {
		goto f
	}
	aB = m.G22
	*(*int32)(unsafe.Add(a, uint32(aB))) = n + 1
	if n == 1073741823 {
		goto f
	}
	aC = m.G22
	*(*int32)(unsafe.Add(a, uint32(aC))) = n
	if n != 0 {
		goto f
	}
	aD = m.G22
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
f:
	Fn770(m, b+80, J, l1)
	a = m.M
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(b)+80)))
	if aE == 0 {
		goto s
	}
	bR = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bU
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto a
b:
	if I == 0 {
		goto t
	}
	W = l2 + 160
	i = *(*int32)(unsafe.Add(a, uint32(W)))
	bc = m.G15
	if i != bc {
		goto u
	}
t:
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = 1
	if c != 0 {
		goto v
	}
	X = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = X
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = X
	goto a
w:
	Fn2748(m, 8, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
x:
	Fn193(m, u)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
s:
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(b)+81)))
	switch bb {
	case 0:
		c = h
		goto b
	default:
	case 2:
		goto y
	}
	V = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = V
	*(*int32)(unsafe.Add(a, uint32(l0))) = V
	goto a
k:
	aW = *(*int32)(unsafe.Add(a, uint32(l1)))
	aX = m.Env.PySet_Contains(m, g, aW)
	a = m.M
	switch aX {
	case 0:
		goto z
	case 1:
		goto l
	default:
	}
	u = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if u == 0 {
		goto A
	}
	aY = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(u)+4))
	a0 = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[10])))
	if a0 == 2 {
		goto B
	}
	Fn187(m, b+239)
	a = m.M
B:
	a1 = m.G1
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[11])))
	if aZ == a2 {
		goto x
	}
	v = b + 128
	P = 0
	a3 = m.G0
	Q = 48
	d = a3 - Q
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = u
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(P)
	*(*uint8)(unsafe.Add(a, uint32(d)+36)) = uint8(P)
	a4 = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+47)) = uint8(a4)
	Fn3039(m, d+36, d+47)
	a = m.M
	bZ = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(v)+24)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(v)+16)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(v)+8)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(v))) = b2
	m.G0 = d + Q
C:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	w = b + 128
	b3 = *(*int64)(unsafe.Add(a, uint32(w)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(w)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(w)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(w)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = b6
	goto a
r:
	aF = *(*int32)(unsafe.Add(a, uint32(l1)))
	Fn771(m, b+192, g, aF)
	a = m.M
	aG = *(*int32)(unsafe.Add(a, uint32(b)+192))
	if aG == 1 {
		bV = *(*int64)(unsafe.Add(a, uint32(b)+224))
		*(*int64)(unsafe.Add(a, uint32(l0)+32)) = bV
		bW = *(*int64)(unsafe.Add(a, uint32(b)+216))
		*(*int64)(unsafe.Add(a, uint32(l0)+24)) = bW
		bX = *(*int64)(unsafe.Add(a, uint32(b)+208))
		*(*int64)(unsafe.Add(a, uint32(l0)+16)) = bX
		bY = *(*int64)(unsafe.Add(a, uint32(b)+200))
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bY
		*(*int32)(unsafe.Add(a, uint32(l0))) = 1
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)+196))
	if e == 0 {
		c = h
		goto b
	}
	aH = m.G28
	A = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < A {
		B = A
		goto D
	}
	aI = m.G28
	K = A + 1
	*(*int32)(unsafe.Add(a, uint32(aI))) = K
	B = K
D:
	aJ = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[12])))
	if 0 < aK {
		goto E
	}
	aL = m.G28
	Fn224(m, aL)
	a = m.M
g:
	aO = m.G28
	if e == aO {
		goto m
	}
	aP = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aQ = m.G18
	if aP == aQ {
		goto F
	}
	aR = m.G18
	o = *(*int32)(unsafe.Add(a, uint32(aR)))
	if o <= 1073741823 {
		goto G
	}
	c = e
	goto b
E:
	if 1073741823 < B {
		goto g
	}
	aM = m.G28
	L = B + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = L
	if L != 0 {
		goto g
	}
	aN = m.G28
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
	goto g
m:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	N = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < N {
		goto a
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = O
	if O != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto a
F:
	aV = m.G19
	if e == aV {
		goto m
	}
	c = e
	goto b
G:
	aS = m.G18
	*(*int32)(unsafe.Add(a, uint32(aS))) = o + 1
	if o == 1073741823 {
		c = e
		goto b
	}
	aT = m.G18
	*(*int32)(unsafe.Add(a, uint32(aT))) = o
	if o != 0 {
		c = e
		goto b
	}
	aU = m.G18
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
	c = e
	goto b
l:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto a
z:
	C = m.G1
	b7 = *(*int64)(unsafe.Add(a, uint32(C)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+196)) = b7
	a5 = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = b + 239
	if a5 != 2 {
		goto H
	}
	R = C + 504428
I:
	a8 = *(*int32)(unsafe.Add(a, uint32(J)))
	a9 = *(*int32)(unsafe.Add(a, uint32(R)))
	ba = m.Env.PySet_Contains(m, a8, a9)
	a = m.M
	switch ba {
	case 0:
		c = h
		goto b
	case 1:
		goto l
	default:
	}
	Fn286(m, b+192)
	a = m.M
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+192))
	if b8 != 1 {
		goto J
	}
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b))) = cc
K:
	G = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+102)) = G
	aj = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = G
	al = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = al
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = al
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = G
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = ak
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aj
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto a
A:
	Fn189(m, b+128)
	a = m.M
	goto C
H:
	a6 = m.G1
	a7 = Fn272(m, a6+504424, b+192)
	a = m.M
	R = a7
	goto I
J:
	Fn189(m, b)
	a = m.M
	goto K
y:
	x = m.Env.Malloc(m, int32(8))
	a = m.M
	if x == 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = 41
	S = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(S)
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = x
	T = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = T
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(S)
	*(*int32)(unsafe.Add(a, uint32(l0))) = T
	U = m.G1
	*(*int32)(unsafe.Add(a, uint32(x))) = U + 42795
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = U + 493664
	goto a
c:
	if c == 0 {
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ah {
		goto a
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ai
	if ai != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto a
L:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto c
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = f
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	goto a
M:
	cr = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cu
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto c
v:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c
	goto a
u:
	y = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(y)+87)))
	if bd&32 != 0 {
		goto N
	}
	be = m.G14
	p = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < p {
		q = y
		goto h
	}
	bf = m.G14
	*(*int32)(unsafe.Add(a, uint32(bf))) = p + 1
	if p == 1073741823 {
		q = y
		goto h
	}
	bg = m.G14
	*(*int32)(unsafe.Add(a, uint32(bg))) = p
	if p != 0 {
		q = y
		goto h
	}
	bh = m.G14
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
	bi = *(*int32)(unsafe.Add(a, uint32(i)+4))
	q = bi
h:
	bj = m.G22
	if q == bj {
		goto n
	}
	bk = m.G22
	bl = m.Env.PyType_IsSubtype(m, q, bk)
	a = m.M
	if bl != 0 {
		goto n
	}
	bm = m.G22
	r = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741824 <= r {
		goto i
	}
	bn = m.G22
	*(*int32)(unsafe.Add(a, uint32(bn))) = r + 1
	if r == 1073741823 {
		goto i
	}
	bo = m.G22
	*(*int32)(unsafe.Add(a, uint32(bo))) = r
	if r != 0 {
		goto i
	}
	bp = m.G22
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
i:
	Fn770(m, b+192, W, l1)
	a = m.M
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(b)+192)))
	if bq != 0 {
		cd = *(*int64)(unsafe.Add(a, uint32(b)+224))
		*(*int64)(unsafe.Add(a, uint32(l0)+32)) = cd
		ce = *(*int64)(unsafe.Add(a, uint32(b)+216))
		*(*int64)(unsafe.Add(a, uint32(l0)+24)) = ce
		cf = *(*int64)(unsafe.Add(a, uint32(b)+208))
		*(*int64)(unsafe.Add(a, uint32(l0)+16)) = cf
		cg = *(*int64)(unsafe.Add(a, uint32(b)+200))
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cg
		*(*int32)(unsafe.Add(a, uint32(l0))) = 1
		goto c
	}
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+193)))
	switch bQ {
	case 0:
		goto O
	default:
	case 2:
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	goto a
n:
	bI = *(*int32)(unsafe.Add(a, uint32(l1)))
	bJ = m.Env.PySet_Contains(m, i, bI)
	a = m.M
	switch bJ {
	case 0:
		goto Q
	case 1:
		goto o
	default:
	}
	Fn286(m, b+192)
	a = m.M
	cl = *(*int64)(unsafe.Add(a, uint32(b)+192))
	if cl != 1 {
		goto R
	}
	cm = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = cp
S:
	H = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = H
	am = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+6)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+14)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+22)) = H
	ao = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+30)) = ao
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = ao
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = H
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = an
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = am
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto c
N:
	br = *(*int32)(unsafe.Add(a, uint32(l1)))
	Fn771(m, b+192, i, br)
	a = m.M
	bs = *(*int32)(unsafe.Add(a, uint32(b)+192))
	if bs == 1 {
		ch = *(*int64)(unsafe.Add(a, uint32(b)+224))
		*(*int64)(unsafe.Add(a, uint32(l0)+32)) = ch
		ci = *(*int64)(unsafe.Add(a, uint32(b)+216))
		*(*int64)(unsafe.Add(a, uint32(l0)+24)) = ci
		cj = *(*int64)(unsafe.Add(a, uint32(b)+208))
		*(*int64)(unsafe.Add(a, uint32(l0)+16)) = cj
		ck = *(*int64)(unsafe.Add(a, uint32(b)+200))
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ck
		*(*int32)(unsafe.Add(a, uint32(l0))) = 1
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+196))
	if f == 0 {
		goto L
	}
	bt = m.G28
	D = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < D {
		E = D
		goto T
	}
	bu = m.G28
	Y = D + 1
	*(*int32)(unsafe.Add(a, uint32(bu))) = Y
	E = Y
T:
	bv = m.G1
	bw = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[12])))
	if 0 < bw {
		goto U
	}
	bx = m.G28
	Fn224(m, bx)
	a = m.M
j:
	bA = m.G28
	if f == bA {
		goto p
	}
	bB = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bC = m.G18
	if bB == bC {
		goto V
	}
	bD = m.G18
	s = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < s {
		goto d
	}
	bE = m.G18
	*(*int32)(unsafe.Add(a, uint32(bE))) = s + 1
	if s == 1073741823 {
		goto d
	}
	bF = m.G18
	*(*int32)(unsafe.Add(a, uint32(bF))) = s
	if s != 0 {
		goto d
	}
	bG = m.G18
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
	goto d
U:
	if 1073741823 < E {
		goto j
	}
	by = m.G28
	Z = E + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = Z
	if Z != 0 {
		goto j
	}
	bz = m.G28
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
	goto j
p:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	aa = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aa {
		goto a
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ab
	if ab != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto a
V:
	bH = m.G19
	if f != bH {
		goto d
	}
	goto p
o:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	goto a
Q:
	z = m.G1
	bK = m.G0
	j = bK - 16
	m.G0 = j
	cq = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(j)+4)) = cq
	bL = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[16])))
	*(*int32)(unsafe.Add(a, uint32(j))) = j + 15
	if bL != 2 {
		goto W
	}
	ac = z + 504444
X:
	m.G0 = j + 16
	bN = *(*int32)(unsafe.Add(a, uint32(ac)))
	Fn469(m, b+192, i, bN)
	a = m.M
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(b)+192)))
	if bO != 0 {
		goto M
	}
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(b)+193)))
	if bP != 0 {
		goto o
	}
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto c
R:
	Fn189(m, b+160)
	a = m.M
	goto S
W:
	bM = Fn272(m, z+504440, j)
	a = m.M
	ac = bM
	goto X
O:
	ag = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ag
	*(*int32)(unsafe.Add(a, uint32(l0))) = ag
	goto c
P:
	F = Fn289(m, 4, 8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = 41
	ad = m.G1
	*(*int32)(unsafe.Add(a, uint32(F))) = ad + 42836
	ae = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(ae)
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = ad + 493664
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = F
	af = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = af
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(ae)
	*(*int32)(unsafe.Add(a, uint32(l0))) = af
	goto c
}
func Fn531(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var a4, b, V, j, a5, a6, a7, w, W, a8, a9, k, x, ba, l, bb int32
	var d, X, bc, bd, be, Y, bf, bg, bh, Z, aa, ab, J, ac, bi, bj int32
	var y, ad, K, z, bk, bl, bm, bn, bo, A, ae, bp, af, c, bq, br int32
	var bs, B, bt, n, bu, e, ag, bv, bw, bx, ah, by, bz, bA, ai, aj int32
	var ak, L, al, bB, am, bC, an, o, bD, bE, ao, s, C, bF, bG, bH int32
	var ap, bI, bJ, bK, aq, ar, h, N, t, bL, O, bM, as, P, bN, bO int32
	var D, at, au, E, bP, p, bQ, f, av, bR, bS, bT, aw, bU, bV, bW int32
	var ax, ay, az, Q, aA, bX, bY, F, aB, R, bZ, b0, G, b1, b2, q int32
	var b3, g, aC, b4, b5, b6, aD, b7, b8, b9, aE, aF, aG, S, aH, ca int32
	var aI, cb, aJ, r, cc, cd, aK, u, H, ce, cf, cg, aL, ch, ci, cj int32
	var aM, aN, i, T, v, ck, U, cl, cm, cn, aO, aP, aQ, aR, aS, aT int32
	var aU, aV, aW, aX, aY, aZ, a0, a1, I, co, a2, a3 int32
	var cp, cq, cr, cs, ct, cu, cv, cw, cx, cy, cz, cA, cB, cC, cD, cE int64
	var cF, cG, cH, cI, cJ, cK, cL, cM, cN, cO, cP, cQ, cR, cS, cT, cU int64
	var cV, cW, cX, cY, cZ, c0, c1, c2, c3, c4, c5, c6, c7, c8, c9, da int64
	var db, dc, dd, de, df, dg, dh, di, dj, dk, dl, dm, dn, do, dp, dq int64
	var dr, ds, dt, du, dv, dw, dx, dy, dz, dA, dB, dC, dD, dE, dF, dG int64
	var dH, dI, dJ, dK, dL, dM, dN, dO, dP, dQ, dR, dS, dT, dU, dV, dW int64
	var dX, dY, dZ, d0 int64
	a4 = m.G0
	b = a4 - 752
	m.G0 = b
	V = *(*int32)(unsafe.Add(a, uint32(l3)+168))
	j = *(*int32)(unsafe.Add(a, uint32(l2)))
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+38)))
	switch a5 {
	default:
	case 1:
		goto s
	case 2:
		goto t
	case 3:
		goto u
	}
f:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	W = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(w))) = W + 1
	if W <= -1 {
		goto v
	}
	Fn485(m, b+8, l3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = w
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+36)))
	if a8 != 0 {
		goto w
	}
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+37)))
	if a9 != 0 {
		goto x
	}
	k = b + 616
	x = b + 240
	base.MemoryCopy(m, x, b+8, int32(224))
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = l2
	ba = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	l = b + 704
	bb = m.G0
	d = bb - 48
	m.G0 = d
	X = m.G1
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(X)+uint32(_consts[17]))))
	if bc != 3 {
		goto y
	}
	Y = X + 512920
z:
	bf = *(*int32)(unsafe.Add(a, uint32(Y)))
	bg = m.G8
	Fn222(m, d+8, bg, bf)
	a = m.M
	bh = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if bh != 1 {
		goto A
	}
	cp = *(*int64)(unsafe.Add(a, uint32(d)+40))
	*(*int64)(unsafe.Add(a, uint32(l)+32)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(l)+24)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(l)+16)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = cs
	Z = 1
	*(*int32)(unsafe.Add(a, uint32(l))) = Z
	aa = *(*int32)(unsafe.Add(a, uint32(x)+216))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = ab + -1
	if ab != Z {
		goto B
	}
	Fn489(m, b+456)
	a = m.M
B:
	Fn490(m, x)
	a = m.M
C:
	m.G0 = d + 48
	bj = *(*int32)(unsafe.Add(a, uint32(b)+704))
	if bj != 1 {
		goto D
	}
	ct = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(k))) = cw
E:
	dX = *(*int64)(unsafe.Add(a, uint32(k)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = dX
	dY = *(*int64)(unsafe.Add(a, uint32(k)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = dY
	dZ = *(*int64)(unsafe.Add(a, uint32(k)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = dZ
	d0 = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = d0
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
a:
	m.G0 = b + 752
	return
d:
	a2 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741824 <= a2 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = a2 + 1
F:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = j
	a3 = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+4)) = uint8(a3)
	*(*int32)(unsafe.Add(a, uint32(l0))) = a3
	goto a
t:
	if V != -2147483647 {
		goto d
	}
	goto f
s:
	a7 = m.G15
	if j != a7 {
		goto f
	}
	goto d
u:
	if V != -2147483647 {
		goto d
	}
	a6 = m.G15
	if j == a6 {
		goto d
	}
	goto f
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = I
	co = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+4)) = uint8(co)
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	goto a
g:
	a0 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < a0 {
		goto l
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = a1
	if a1 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
l:
	if K != 0 {
		I = K
		goto e
	}
	goto E
b:
	dT = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = dT
	dU = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = dU
	dV = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = dV
	dW = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dW
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto a
h:
	aW = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aW {
		goto m
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aX
	if aX != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
m:
	aY = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aY {
		goto n
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aZ
	if aZ != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
n:
	if O != 0 {
		I = O
		goto e
	}
	goto b
i:
	aU = 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = aU
	aV = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(w))) = aV + -1
	if aV != aU {
		goto G
	}
	Fn489(m, b+224)
	a = m.M
G:
	Fn490(m, b+8)
	a = m.M
	goto a
o:
	dP = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = dP
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = dQ
	dR = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = dR
	dS = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dS
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto a
j:
	aS = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aS {
		goto p
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = aT
	if aT != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
p:
	if R != 0 {
		I = R
		goto e
	}
	goto o
c:
	dL = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = dL
	dM = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = dM
	dN = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = dN
	dO = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dO
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto a
k:
	aO = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aO {
		goto q
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aP
	if aP != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
q:
	aQ = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aQ {
		goto r
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aR
	if aR != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
r:
	if U != 0 {
		I = U
		goto e
	}
	goto c
H:
	Fn193(m, z)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
I:
	Fn189(m, b+672)
	a = m.M
	goto k
J:
	cn = m.G1
	Fn225(m, b+712, cn+42033, 17)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
K:
	Fn189(m, b+672)
	a = m.M
	goto j
L:
	Fn2748(m, 8, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
M:
	Fn189(m, b+672)
	a = m.M
	goto h
N:
	cm = m.G1
	Fn225(m, b+712, cm+42033, 17)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
O:
	Fn189(m, b+616)
	a = m.M
	goto g
v:
	base.Wasm_trap_unreachable()
	for {
	}
w:
	as = *(*int32)(unsafe.Add(a, uint32(l3)+208))
	if as == 0 {
		goto P
	}
	P = l3 + 208
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+37)))
	if bN == 0 {
		goto Q
	}
	Fn748(m, b+512, l3, 1)
	a = m.M
	bO = *(*int32)(unsafe.Add(a, uint32(b)+512))
	if bO == 0 {
		goto R
	}
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c8
	goto i
x:
	Fn748(m, b+560, l3, 0)
	a = m.M
	br = *(*int32)(unsafe.Add(a, uint32(b)+560))
	if br != 0 {
		goto S
	}
	bs = *(*int32)(unsafe.Add(a, uint32(b)+604))
	*(*int32)(unsafe.Add(a, uint32(b)+500)) = bs
	cB = *(*int64)(unsafe.Add(a, uint32(b)+596))
	*(*int64)(unsafe.Add(a, uint32(b)+492)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(b)+588))
	*(*int64)(unsafe.Add(a, uint32(b)+484)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(b)+580))
	*(*int64)(unsafe.Add(a, uint32(b)+476)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(b)+572))
	*(*int64)(unsafe.Add(a, uint32(b)+468)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(b)+564))
	*(*int64)(unsafe.Add(a, uint32(b)+460)) = cF
	B = b + 232
	base.MemoryCopy(m, B, b+8, int32(224))
	*(*int32)(unsafe.Add(a, uint32(b)+456)) = l2
	bt = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	n = b + 704
	bu = m.G0
	e = bu - 48
	m.G0 = e
	ag = m.G1
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(ag)+uint32(_consts[17]))))
	if bv != 3 {
		goto T
	}
	ah = ag + 512920
U:
	by = *(*int32)(unsafe.Add(a, uint32(ah)))
	bz = m.G8
	Fn222(m, e+8, bz, by)
	a = m.M
	bA = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if bA != 1 {
		goto V
	}
	cG = *(*int64)(unsafe.Add(a, uint32(e)+40))
	*(*int64)(unsafe.Add(a, uint32(n)+32)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(e)+32))
	*(*int64)(unsafe.Add(a, uint32(n)+24)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(e)+24))
	*(*int64)(unsafe.Add(a, uint32(n)+16)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = cJ
	ai = 1
	*(*int32)(unsafe.Add(a, uint32(n))) = ai
	aj = *(*int32)(unsafe.Add(a, uint32(B)+216))
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = ak + -1
	if ak != ai {
		goto W
	}
	Fn489(m, b+448)
	a = m.M
W:
	Fn490(m, B)
	a = m.M
X:
	m.G0 = e + 48
	am = b + 460
	bC = *(*int32)(unsafe.Add(a, uint32(b)+704))
	if bC != 1 {
		goto Y
	}
	cK = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = cN
	Fn750(m, am)
	a = m.M
	goto b
Z:
	bi = m.G1
	Fn225(m, d+16, bi+42050, 21)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
y:
	Fn1179(m, d+8)
	a = m.M
	bd = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if bd != 0 {
		goto Z
	}
	be = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Y = be
	goto z
A:
	J = *(*int32)(unsafe.Add(a, uint32(d)+12))
	base.MemoryCopy(m, J+8, x, int32(224))
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = J
	ac = 0
	*(*int32)(unsafe.Add(a, uint32(J)+232)) = ac
	*(*int32)(unsafe.Add(a, uint32(l))) = ac
	goto C
D:
	y = *(*int32)(unsafe.Add(a, uint32(b)+708))
	*(*int32)(unsafe.Add(a, uint32(b)+712)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+708)) = j
	ad = 0
	*(*int32)(unsafe.Add(a, uint32(b)+704)) = ad
	K = m.Env.PyObject_Vectorcall(m, ba, b+708, int32(-2147483646), ad)
	a = m.M
	if K != 0 {
		goto g
	}
	z = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if z == 0 {
		goto O
	}
	bk = m.G1
	bl = *(*int32)(unsafe.Add(a, uint32(z)+4))
	bm = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[10])))
	if bm == 2 {
		goto aa
	}
	Fn187(m, b+751)
	a = m.M
aa:
	bn = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[11])))
	if bl == bo {
		goto H
	}
	A = b + 616
	ae = 0
	bp = m.G0
	af = 48
	c = bp - af
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = z
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(ae)
	*(*uint8)(unsafe.Add(a, uint32(c)+36)) = uint8(ae)
	bq = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+47)) = uint8(bq)
	Fn3039(m, c+36, c+47)
	a = m.M
	cx = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(A)+24)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(A)+16)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(A)+8)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(A))) = cA
	m.G0 = c + af
	goto g
S:
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c4
	goto i
ab:
	bB = m.G1
	Fn225(m, e+16, bB+42050, 21)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
T:
	Fn1179(m, e+8)
	a = m.M
	bw = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if bw != 0 {
		goto ab
	}
	bx = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ah = bx
	goto U
V:
	L = *(*int32)(unsafe.Add(a, uint32(e)+12))
	base.MemoryCopy(m, L+8, B, int32(224))
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = L
	al = 0
	*(*int32)(unsafe.Add(a, uint32(L)+232)) = al
	*(*int32)(unsafe.Add(a, uint32(n))) = al
	goto X
Y:
	an = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(b)+708))
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(an)+uint32(_consts[18]))))
	if bD != 3 {
		goto ac
	}
	ap = an + 514700
ad:
	bI = *(*int32)(unsafe.Add(a, uint32(ap)))
	bJ = m.G8
	Fn222(m, b+704, bJ, bI)
	a = m.M
	bK = *(*int32)(unsafe.Add(a, uint32(b)+704))
	if bK != 1 {
		goto ae
	}
	cO = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = cR
	Fn750(m, am)
	a = m.M
	aq = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aq {
		goto b
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ar
	if ar != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto b
ac:
	bE = m.G0
	ao = 16
	s = bE - ao
	m.G0 = s
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = 0
	C = m.G1
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = C + 510260
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = C + 514644
	bF = m.G2
	Fn196(m, b+704, C+514660, bF+65, C+42033, 17, s+4)
	a = m.M
	m.G0 = s + ao
	bG = *(*int32)(unsafe.Add(a, uint32(b)+704))
	if bG != 0 {
		goto N
	}
	bH = *(*int32)(unsafe.Add(a, uint32(b)+708))
	ap = bH
	goto ad
ae:
	h = *(*int32)(unsafe.Add(a, uint32(b)+708))
	N = 0
	*(*int32)(unsafe.Add(a, uint32(h)+52)) = N
	t = b + 560 | 4
	bL = *(*int32)(unsafe.Add(a, uint32(t)+40))
	*(*int32)(unsafe.Add(a, uint32(h)+48)) = bL
	cS = *(*int64)(unsafe.Add(a, uint32(t)+32))
	*(*int64)(unsafe.Add(a, uint32(h)+40)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(t)+24))
	*(*int64)(unsafe.Add(a, uint32(h)+32)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(t)+16))
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(t)+8))
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(t)))
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = cW
	*(*int32)(unsafe.Add(a, uint32(b)+664)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+660)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+652)) = N
	O = m.Env.PyObject_Vectorcall(m, bt, b+656, int32(-2147483645), N)
	a = m.M
	if O != 0 {
		goto h
	}
	Fn286(m, b+704)
	a = m.M
	bM = *(*int32)(unsafe.Add(a, uint32(b)+704))
	if bM == 0 {
		goto M
	}
	cX = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = c0
	goto h
R:
	b0 = *(*int32)(unsafe.Add(a, uint32(b)+556))
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = b0
	dl = *(*int64)(unsafe.Add(a, uint32(b)+548))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(b)+540))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = dm
	dn = *(*int64)(unsafe.Add(a, uint32(b)+532))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = dn
	do = *(*int64)(unsafe.Add(a, uint32(b)+524))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = do
	dp = *(*int64)(unsafe.Add(a, uint32(b)+516))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = dp
	G = b + 232
	base.MemoryCopy(m, G, b+8, int32(224))
	*(*int32)(unsafe.Add(a, uint32(b)+460)) = l2
	b1 = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+456)) = P
	b2 = *(*int32)(unsafe.Add(a, uint32(P)))
	q = b + 704
	b3 = m.G0
	g = b3 - 48
	m.G0 = g
	aC = m.G1
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(aC)+uint32(_consts[17]))))
	if b4 != 3 {
		goto af
	}
	aD = aC + 512920
ag:
	b7 = *(*int32)(unsafe.Add(a, uint32(aD)))
	b8 = m.G8
	Fn222(m, g+8, b8, b7)
	a = m.M
	b9 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if b9 != 1 {
		goto ah
	}
	dq = *(*int64)(unsafe.Add(a, uint32(g)+40))
	*(*int64)(unsafe.Add(a, uint32(q)+32)) = dq
	dr = *(*int64)(unsafe.Add(a, uint32(g)+32))
	*(*int64)(unsafe.Add(a, uint32(q)+24)) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(g)+24))
	*(*int64)(unsafe.Add(a, uint32(q)+16)) = ds
	dt = *(*int64)(unsafe.Add(a, uint32(g)+16))
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = dt
	aE = 1
	*(*int32)(unsafe.Add(a, uint32(q))) = aE
	aF = *(*int32)(unsafe.Add(a, uint32(G)+216))
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aG + -1
	if aG != aE {
		goto ai
	}
	Fn489(m, b+448)
	a = m.M
ai:
	Fn490(m, G)
	a = m.M
aj:
	m.G0 = g + 48
	aI = b + 464
	cb = *(*int32)(unsafe.Add(a, uint32(b)+704))
	if cb != 1 {
		goto ak
	}
	du = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = du
	dv = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = dv
	dw = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = dw
	dx = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = dx
	Fn750(m, aI)
	a = m.M
	goto c
Q:
	E = b + 240
	base.MemoryCopy(m, E, b+8, int32(224))
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = P
	bP = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	p = b + 704
	bQ = m.G0
	f = bQ - 48
	m.G0 = f
	av = m.G1
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(av)+uint32(_consts[17]))))
	if bR != 3 {
		goto al
	}
	aw = av + 512920
am:
	bU = *(*int32)(unsafe.Add(a, uint32(aw)))
	bV = m.G8
	Fn222(m, f+8, bV, bU)
	a = m.M
	bW = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if bW != 1 {
		goto an
	}
	c9 = *(*int64)(unsafe.Add(a, uint32(f)+40))
	*(*int64)(unsafe.Add(a, uint32(p)+32)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(f)+32))
	*(*int64)(unsafe.Add(a, uint32(p)+24)) = da
	db = *(*int64)(unsafe.Add(a, uint32(f)+24))
	*(*int64)(unsafe.Add(a, uint32(p)+16)) = db
	dc = *(*int64)(unsafe.Add(a, uint32(f)+16))
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = dc
	ax = 1
	*(*int32)(unsafe.Add(a, uint32(p))) = ax
	ay = *(*int32)(unsafe.Add(a, uint32(E)+216))
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = az + -1
	if az != ax {
		goto ao
	}
	Fn489(m, b+456)
	a = m.M
ao:
	Fn490(m, E)
	a = m.M
ap:
	m.G0 = f + 48
	bY = *(*int32)(unsafe.Add(a, uint32(b)+704))
	if bY != 1 {
		goto aq
	}
	dd = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = de
	df = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = df
	dg = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = dg
	goto o
P:
	D = m.Env.Malloc(m, int32(8))
	a = m.M
	if D == 0 {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = 102
	at = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(at)
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = D
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(at)
	au = m.G1
	*(*int32)(unsafe.Add(a, uint32(D))) = au + 51371
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = au + 495716
	goto i
ar:
	bX = m.G1
	Fn225(m, f+16, bX+42050, 21)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
al:
	Fn1179(m, f+8)
	a = m.M
	bS = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if bS != 0 {
		goto ar
	}
	bT = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aw = bT
	goto am
an:
	Q = *(*int32)(unsafe.Add(a, uint32(f)+12))
	base.MemoryCopy(m, Q+8, E, int32(224))
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = Q
	aA = 0
	*(*int32)(unsafe.Add(a, uint32(Q)+232)) = aA
	*(*int32)(unsafe.Add(a, uint32(p))) = aA
	goto ap
aq:
	F = *(*int32)(unsafe.Add(a, uint32(b)+708))
	*(*int32)(unsafe.Add(a, uint32(b)+664)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+660)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = as
	aB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+652)) = aB
	R = m.Env.PyObject_Vectorcall(m, bP, b+656, int32(-2147483645), aB)
	a = m.M
	if R != 0 {
		goto j
	}
	Fn286(m, b+704)
	a = m.M
	bZ = *(*int32)(unsafe.Add(a, uint32(b)+704))
	if bZ == 0 {
		goto K
	}
	dh = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = di
	dj = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = dk
	goto j
as:
	ca = m.G1
	Fn225(m, g+16, ca+42050, 21)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
af:
	Fn1179(m, g+8)
	a = m.M
	b5 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if b5 != 0 {
		goto as
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aD = b6
	goto ag
ah:
	S = *(*int32)(unsafe.Add(a, uint32(g)+12))
	base.MemoryCopy(m, S+8, G, int32(224))
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = S
	aH = 0
	*(*int32)(unsafe.Add(a, uint32(S)+232)) = aH
	*(*int32)(unsafe.Add(a, uint32(q))) = aH
	goto aj
ak:
	aJ = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(b)+708))
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(aJ)+uint32(_consts[18]))))
	if cc != 3 {
		goto at
	}
	aL = aJ + 514700
au:
	ch = *(*int32)(unsafe.Add(a, uint32(aL)))
	ci = m.G8
	Fn222(m, b+704, ci, ch)
	a = m.M
	cj = *(*int32)(unsafe.Add(a, uint32(b)+704))
	if cj != 1 {
		goto av
	}
	dy = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = dy
	dz = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = dz
	dA = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = dA
	dB = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = dB
	Fn750(m, aI)
	a = m.M
	aM = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aM {
		goto c
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aN
	if aN != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	goto c
at:
	cd = m.G0
	aK = 16
	u = cd - aK
	m.G0 = u
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = 0
	H = m.G1
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = H + 510260
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = H + 514644
	ce = m.G2
	Fn196(m, b+704, H+514660, ce+65, H+42033, 17, u+4)
	a = m.M
	m.G0 = u + aK
	cf = *(*int32)(unsafe.Add(a, uint32(b)+704))
	if cf != 0 {
		goto J
	}
	cg = *(*int32)(unsafe.Add(a, uint32(b)+708))
	aL = cg
	goto au
av:
	i = *(*int32)(unsafe.Add(a, uint32(b)+708))
	T = 0
	*(*int32)(unsafe.Add(a, uint32(i)+52)) = T
	v = b + 512 | 4
	ck = *(*int32)(unsafe.Add(a, uint32(v)+40))
	*(*int32)(unsafe.Add(a, uint32(i)+48)) = ck
	dC = *(*int64)(unsafe.Add(a, uint32(v)+32))
	*(*int64)(unsafe.Add(a, uint32(i)+40)) = dC
	dD = *(*int64)(unsafe.Add(a, uint32(v)+24))
	*(*int64)(unsafe.Add(a, uint32(i)+32)) = dD
	dE = *(*int64)(unsafe.Add(a, uint32(v)+16))
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = dE
	dF = *(*int64)(unsafe.Add(a, uint32(v)+8))
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = dF
	dG = *(*int64)(unsafe.Add(a, uint32(v)))
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = dG
	*(*int32)(unsafe.Add(a, uint32(b)+668)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+664)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+660)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = b2
	*(*int32)(unsafe.Add(a, uint32(b)+652)) = T
	U = m.Env.PyObject_Vectorcall(m, b1, b+656, int32(-2147483644), T)
	a = m.M
	if U != 0 {
		goto k
	}
	Fn286(m, b+704)
	a = m.M
	cl = *(*int32)(unsafe.Add(a, uint32(b)+704))
	if cl == 0 {
		goto I
	}
	dH = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = dH
	dI = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = dI
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = dJ
	dK = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = dK
	goto k
}
func Fn548(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var s, b, h, i, j, t, k, e, u, v, l, w, d, x, g, n int32
	var f, y, z, A, B, o, C, c, D, p, E int32
	var q, r, F, G int64
	s = m.G0
	b = s - 32
	m.G0 = b
	h = Fn442(m)
	a = m.M
	Fn423(m, b+4, l1)
	a = m.M
	if h == 2 {
		goto c
	}
	m.Env.PyGILState_Release(m, h)
	a = m.M
c:
	i = -1
	j = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[12])))
	k = t + i
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[12]))) = k
	e = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	if e == 0 {
		goto a
	}
	if 0 < k {
		goto d
	}
	u = m.G1
	v = m.G1
	Fn217(m, v+206209, 145, u+494528)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if w != -1 {
		goto e
	}
	n = i
	r = 0
f:
	f = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if f == 0 {
		goto b
	}
	y = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[12])))
	if 0 < z {
		goto g
	}
	A = m.G1
	B = m.G1
	Fn217(m, B+206209, 145, A+494528)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	l = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < l {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = l + 1
	goto a
b:
	C = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = C
	F = *(*int64)(unsafe.Add(a, uint32(b)+4))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = F
	c = m.Env.Malloc(m, int32(32))
	a = m.M
	if c == 0 {
		goto h
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = D
	G = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(c))) = G
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = r
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = n
	p = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+28)) = uint8(p)
	E = m.G1
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = E + 495780
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(p)
	m.G0 = b + 32
	return
i:
	Fn194(m, 1, d)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	d = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if d != 0 {
		goto j
	}
	q = 1
k:
	n = d
	r = base.I64_extend_i32_u(d)<<32 | q
	goto f
j:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	g = m.Env.Malloc(m, d)
	a = m.M
	if g == 0 {
		goto i
	}
	if d == 0 {
		goto l
	}
	base.MemoryCopy(m, g, x, d)
l:
	q = base.I64_extend_i32_u(g)
	goto k
g:
	o = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < o {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = o + 1
	goto b
h:
	Fn2748(m, 32, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1083(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var p, bJ, b, Q, bK, bL, bM, ap, aq, bN, e, bO, bP, ar, as, at int32
	var au, R, S, T, av, U, q, bQ, V, aw, ax, u, v, w, x, y int32
	var z, A, B, ay, az, W, bR, bS, bT, aA, bU, o, bV, C, D, aB int32
	var bW, aC, E, X, Y, bX, Z, aD, f, aE, bY, aa, bZ, b0, g, aF int32
	var c, aG, aH, b1, b2, b3, aI, b4, aJ, F, b5, aK, aL, b6, ab, aM int32
	var aN, G, b7, b8, b9, aO, aP, ca, aQ, aR, cb, aS, aT, r, aU, cc int32
	var cd, ce, aV, aW, aX, aY, cf, cg, H, ch, k, ac, aZ, ci, a0, ad int32
	var a1, cj, ck, cl, cm, cn, ae, s, t, I, co, cp, cq, cr, cs, J int32
	var a2, ct, a3, d, cu, a4, a5, a6, a7, l, af, a8, a9, ba, K, bb int32
	var bc, bd, be, cv, h, L, ag, bf, ah, ai, bg, bh, bi, bj, cw, N int32
	var aj, bk, bl, cx, n, O, ak, bm, al, am, bn, bo, cy, P, bp, cz int32
	var bq, cA, br, bs, bt, bu, bv, an, cB, bw, bx, cC, by, cD, bz, cE int32
	var i, cF, bA, bB, cG, j, cH, ao int32
	var cI, cJ, cK, cL, cM, cN, cO, cP, cQ, cR, cS, cT, cU, cV, cW, cX int64
	var cY, cZ, c0, c1, c2, c3, c4, c5, c6, c7, c8, c9, da, db, dc, dd int64
	var de, bC, df, bD, bE, dg, bF, dh, bG, di, bH, bI, dj int64
	_ = cx
	p = 0
	bJ = m.G0
	b = bJ - 240
	m.G0 = b
	Q = m.G1
	cI = *(*int64)(unsafe.Add(a, uint32(Q)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = cI
	bK = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b + 239
	if bK != 2 {
		goto o
	}
	ap = Q + 508740
p:
	aq = *(*int32)(unsafe.Add(a, uint32(l1)))
	Fn1114(m, b+48, aq, ap)
	a = m.M
	bN = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if bN != 1 {
		goto q
	}
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cM
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
a:
	m.G0 = b + 240
	return
o:
	bL = m.G1
	bM = Fn272(m, bL+508736, b+16)
	a = m.M
	ap = bM
	goto p
q:
	e = *(*int32)(unsafe.Add(a, uint32(b)+52))
	bO = m.Env.PyCallable_Check(m, e)
	a = m.M
	if bO != 0 {
		goto r
	}
	Fn1115(m, b+48, e)
	a = m.M
	bP = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if bP != 0 {
		goto s
	}
	ar = *(*int32)(unsafe.Add(a, uint32(b)+76))
	as = *(*int32)(unsafe.Add(a, uint32(b)+72))
	at = *(*int32)(unsafe.Add(a, uint32(b)+68))
	au = 1
	R = *(*int32)(unsafe.Add(a, uint32(b)+64))
	S = *(*int32)(unsafe.Add(a, uint32(b)+60))
	T = *(*int32)(unsafe.Add(a, uint32(b)+56))
	av = 2
	U = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if uint32(U) < uint32(av) {
		goto t
	}
	q = U + -2
u:
	switch q {
	default:
		u = q
		v = 4
		w = au
		x = R
		y = S
		z = T
		A = q
		B = q
	case 1:
		goto v
	case 2:
		goto w
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = B
	ay = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ay {
		goto f
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = az
	if az != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
f:
	W = m.G1
	cR = *(*int64)(unsafe.Add(a, uint32(W)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = cR
	bR = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b + 239
	if bR != 2 {
		goto x
	}
	aA = W + 508756
y:
	Fn1049(m, b+48, aq, aA)
	a = m.M
	bU = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if bU != 1 {
		goto z
	}
	cS = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cV
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
A:
	Fn499(m, b+156)
	a = m.M
	goto a
v:
	u = R
	v = S
	w = au
	x = ar
	y = as
	z = at
	A = T
	B = 0
	goto c
s:
	cN = *(*int64)(unsafe.Add(a, uint32(b)+56))
	cO = *(*int64)(unsafe.Add(a, uint32(b)+64))
	cP = *(*int64)(unsafe.Add(a, uint32(b)+72))
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = cQ
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = cP
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = cO
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cN
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	aw = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aw {
		goto a
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ax
	if ax != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto a
r:
	V = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741824 <= V {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = V + 1
B:
	u = V
	v = p
	w = p
	x = p
	y = p
	z = p
	A = e
	B = 2
	goto c
t:
	q = av
	goto u
w:
	bQ = *(*int32)(unsafe.Add(a, uint32(b)+80))
	u = R
	v = S
	w = bQ
	x = ar
	y = as
	z = at
	A = T
	B = U
	goto c
x:
	bS = m.G1
	bT = Fn272(m, bS+508752, b+16)
	a = m.M
	aA = bT
	goto y
z:
	o = *(*int32)(unsafe.Add(a, uint32(b)+52))
	bV = *(*int32)(unsafe.Add(a, uint32(o)+8))
	Fn1116(m, b, 16, bV)
	a = m.M
	C = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if 1073741823 < uint32(C) {
		goto g
	}
	D = C << 2
	if 2147483645 <= uint32(D) {
		goto g
	}
	if D != 0 {
		goto C
	}
	aC = 0
	E = C
	X = 4
D:
	Y = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aC
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = o
	bX = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if E != bX {
		goto h
	}
	Z = b + 208
	aD = o
	f = 0
	aE = X
E:
	bY = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if bY == -1 {
		goto F
	}
	aa = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aa
	bZ = m.Env.PyDict_Next(m, aD, b+20, b+188, b+48)
	a = m.M
	if bZ == aa {
		goto G
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b0 + -1
	g = *(*int32)(unsafe.Add(a, uint32(b)+188))
	aF = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aF {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = aF + 1
H:
	c = *(*int32)(unsafe.Add(a, uint32(b)+48))
	aG = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aG {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aG + 1
I:
	aH = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aH + 1
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = c
	b1 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(b1)+87)))
	if b2&32 != 0 {
		goto J
	}
	b3 = m.G14
	aI = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < aI {
		goto K
	}
	b4 = m.G14
	*(*int32)(unsafe.Add(a, uint32(b4))) = aI + 1
K:
	aJ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aJ {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aJ + 1
L:
	F = m.Env.Malloc(m, int32(8))
	a = m.M
	if F == 0 {
		goto M
	}
	b5 = m.G14
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = b5
	*(*int32)(unsafe.Add(a, uint32(F))) = c
	aK = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(aK)
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = F
	aL = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = aL
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(aK)
	*(*int32)(unsafe.Add(a, uint32(l0))) = aL
	b6 = m.G1
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = b6 + 526564
N:
	aV = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aV {
		goto i
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aW
	if aW != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
i:
	aX = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aX {
		l = f
		goto b
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aY
	if aY != 0 {
		l = f
		goto b
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	l = f
b:
	af = *(*int32)(unsafe.Add(a, uint32(b)+16))
	a8 = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < a8 {
		goto j
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = a9
	if a9 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
j:
	ba = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if l == 0 {
		goto O
	}
	K = ba
	bb = l
P:
	bc = *(*int32)(unsafe.Add(a, uint32(K)))
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = bd + -1
	if bd != 1 {
		goto Q
	}
	Fn489(m, K)
	a = m.M
Q:
	be = bb + -1
	if be != 0 {
		K = K + 4
		bb = be
		goto P
	}
O:
	cv = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if cv == 0 {
		goto d
	}
	m.Env.Free(m, ba)
	a = m.M
d:
	Fn500(m, b)
	a = m.M
	goto A
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ao
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	goto d
R:
	Fn193(m, I)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
M:
	Fn2748(m, 8, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
S:
	Fn2748(m, 8, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
F:
	bB = m.G1
	cG = m.G0
	j = cG - 32
	m.G0 = j
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = 81
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = bB + 50868
	cH = 1
	*(*uint16)(unsafe.Add(a, uint32(j)+28)) = uint16(cH)
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = bB + 495604
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = j + 12
	Fn2772(m, j+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
T:
	Fn194(m, 4, D)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	bA = m.G1
	Fn217(m, bA+202154, 35, bA+521508)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
C:
	aB = m.Env.Malloc(m, D)
	a = m.M
	if aB == 0 {
		goto T
	}
	bW = *(*int32)(unsafe.Add(a, uint32(o)+8))
	aC = C
	E = bW
	X = aB
	goto D
h:
	bz = m.G1
	cE = m.G0
	i = cE - 32
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = 81
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = bz + 50908
	cF = 1
	*(*uint16)(unsafe.Add(a, uint32(i)+28)) = uint16(cF)
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = bz + 495620
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = i + 12
	Fn2772(m, i+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
U:
	goto h
V:
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	L = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ag = L & t
	de = *(*int64)(unsafe.Add(a, uint32(h+ag)))
	bC = de & -9187201950435737472
	if bC != 0 {
		bg = ag
		bE = bC
		goto W
	}
	bf = ag
	ah = 8
X:
	ai = (bf + ah) & L
	df = *(*int64)(unsafe.Add(a, uint32(h+ai)))
	bD = df & -9187201950435737472
	if bD == 0 {
		bf = ai
		ah = ah + 8
		goto X
	}
	bg = ai
	bE = bD
W:
	bh = (int32(uint32(base.I32_wrap_i64(base.I64_ctz(bE)))>>3) + bg) & L
	bi = int32(*(*int8)(unsafe.Add(a, uint32(h+bh))))
	if bi < 0 {
		N = bh
		aj = bi
		goto Y
	}
	dg = *(*int64)(unsafe.Add(a, uint32(h)))
	bj = int32(uint32(base.I32_wrap_i64(base.I64_ctz(dg&-9187201950435737472))) >> 3)
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(h+bj))))
	N = bj
	aj = cw
Y:
	bF = base.I64_extend_i32_u(t)
	bk = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if bk != 0 {
		goto Z
	}
	if aj&1 != 0 {
		goto aa
	}
Z:
	bl = int32(uint32(t) >> 25)
	*(*uint8)(unsafe.Add(a, uint32(h+N))) = uint8(bl)
	br = h
	bs = bl
	bt = N
	bu = h + (N+-8)&L
	bv = bk - aj&1
ab:
	*(*uint8)(unsafe.Add(a, uint32(bu+8))) = uint8(bs)
	an = br - bt<<4
	*(*int32)(unsafe.Add(a, uint32(an+-4))) = g
	*(*int32)(unsafe.Add(a, uint32(an+-8))) = aH
	*(*int64)(unsafe.Add(a, uint32(an+-16))) = bF
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bv
	cB = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cB + 1
	bw = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bw {
		goto k
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bx
	if bx != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
k:
	cC = *(*int32)(unsafe.Add(a, uint32(b)+24))
	by = *(*int32)(unsafe.Add(a, uint32(b)+16))
	cD = *(*int32)(unsafe.Add(a, uint32(by)+8))
	if cC == cD {
		aD = by
		f = s
		aE = ae
		goto E
	}
	goto U
ac:
	cf = *(*int32)(unsafe.Add(a, uint32(b)+52))
	cg = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if f != cg {
		ae = aE
		goto l
	}
	H = b + 36
	ch = m.G0
	k = ch - 16
	m.G0 = k
	ac = 4
	aZ = *(*int32)(unsafe.Add(a, uint32(H)))
	ci = *(*int32)(unsafe.Add(a, uint32(H)+4))
	a0 = aZ << 1
	if uint32(ac) < uint32(a0) {
		goto ad
	}
	ad = ac
ae:
	a1 = 4
	Fn259(m, k+ac, aZ, ci, ad, a1, a1)
	a = m.M
	cj = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if cj != 1 {
		goto af
	}
	ck = *(*int32)(unsafe.Add(a, uint32(k)+8))
	cl = *(*int32)(unsafe.Add(a, uint32(k)+12))
	Fn257(m, ck, cl)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
J:
	Fn850(m, b+48, b+188, l2, l3)
	a = m.M
	ce = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if ce != 1 {
		goto ac
	}
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c5
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto N
G:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+16))
	aM = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < aM {
		goto m
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = aN
	if aN != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
m:
	switch f {
	case 0:
		goto ag
	case 1:
		goto ah
	default:
	}
	aS = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aT = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if aT == -1 {
		ao = aS
		goto e
	}
	r = Fn289(m, 4, 32)
	a = m.M
	cW = *(*int64)(unsafe.Add(a, uint32(b)+180))
	*(*int64)(unsafe.Add(a, uint32(r)+24)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(b)+172))
	*(*int64)(unsafe.Add(a, uint32(r)+16)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(b)+164))
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+156))
	*(*int64)(unsafe.Add(a, uint32(r))) = cZ
	aU = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+96)) = uint8(aU)
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aS
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aT
	cc = 39
	*(*uint8)(unsafe.Add(a, uint32(b)+48)) = uint8(cc)
	c0 = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(b)+68)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+76)) = c1
	cd = Fn1054(m, b+48)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0))) = aU
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = cd
	goto a
ah:
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	cb = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if cb == 0 {
		ao = aR
		goto e
	}
	m.Env.Free(m, aQ)
	a = m.M
	ao = aR
	goto e
ag:
	G = m.Env.Malloc(m, int32(8))
	a = m.M
	if G == 0 {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = 34
	b7 = m.G1
	*(*int32)(unsafe.Add(a, uint32(G))) = b7 + 51337
	b8 = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if b8 == 0 {
		goto ai
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	m.Env.Free(m, b9)
	a = m.M
ai:
	aO = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(aO)
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = G
	aP = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = aP
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aO
	ca = m.G1
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = ca + 493600
	*(*int32)(unsafe.Add(a, uint32(l0))) = aP
	goto d
l:
	*(*int32)(unsafe.Add(a, uint32(ae+f<<2))) = cf
	s = f + 1
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s
	t = m.Env.PyObject_Hash(m, g)
	a = m.M
	if t != -1 {
		goto V
	}
	I = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if I == 0 {
		goto aj
	}
	co = m.G1
	cp = *(*int32)(unsafe.Add(a, uint32(I)+4))
	cq = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[10])))
	if cq == 2 {
		goto ak
	}
	Fn187(m, b+239)
	a = m.M
ak:
	cr = m.G1
	cs = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[11])))
	if cp == cs {
		goto R
	}
	J = b + 200
	a2 = 0
	ct = m.G0
	a3 = 48
	d = ct - a3
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = I
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(a2)
	*(*uint8)(unsafe.Add(a, uint32(d)+36)) = uint8(a2)
	cu = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+47)) = uint8(cu)
	Fn3039(m, d+36, d+47)
	a = m.M
	c6 = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(J)+24)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(J)+16)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(J)+8)) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(J))) = c9
	m.G0 = d + a3
al:
	da = *(*int64)(unsafe.Add(a, uint32(b)+200))
	a4 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a4 {
		goto n
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a5
	if a5 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
n:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = da
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	db = *(*int64)(unsafe.Add(a, uint32(Z)))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = db
	dc = *(*int64)(unsafe.Add(a, uint32(Z)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(Z)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = dd
	a6 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a6 {
		l = s
		goto b
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a7
	if a7 != 0 {
		l = s
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	l = s
	goto b
am:
	cn = *(*int32)(unsafe.Add(a, uint32(b)+40))
	ae = cn
	goto l
ad:
	ad = a0
	goto ae
af:
	cm = *(*int32)(unsafe.Add(a, uint32(k)+8))
	*(*int32)(unsafe.Add(a, uint32(H))) = ad
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = cm
	m.G0 = k + 16
	goto am
aj:
	Fn189(m, b+200)
	a = m.M
	goto al
aa:
	cx = Fn1117(m, b)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(b)))
	O = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ak = O & base.I32_wrap_i64(bF)
	dh = *(*int64)(unsafe.Add(a, uint32(n+ak)))
	bG = dh & -9187201950435737472
	if bG != 0 {
		bI = bG
		bn = ak
		goto an
	}
	bm = ak
	al = 8
ao:
	am = (bm + al) & O
	di = *(*int64)(unsafe.Add(a, uint32(n+am)))
	bH = di & -9187201950435737472
	if bH == 0 {
		bm = am
		al = al + 8
		goto ao
	}
	bI = bH
	bn = am
an:
	bo = (int32(uint32(base.I32_wrap_i64(base.I64_ctz(bI)))>>3) + bn) & O
	cy = int32(*(*int8)(unsafe.Add(a, uint32(n+bo))))
	if cy < 0 {
		P = bo
		goto ap
	}
	dj = *(*int64)(unsafe.Add(a, uint32(n)))
	P = int32(uint32(base.I32_wrap_i64(base.I64_ctz(dj&-9187201950435737472))) >> 3)
ap:
	bp = n + P
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(bp))))
	bq = int32(uint32(t) >> 25)
	*(*uint8)(unsafe.Add(a, uint32(bp))) = uint8(bq)
	cA = *(*int32)(unsafe.Add(a, uint32(b)+8))
	br = n
	bs = bq
	bt = P
	bu = n + O&(P+-8)
	bv = cA - cz&1
	goto ab
}
func Fn1127(m *base.Module, l0 int32, l1 int32) {
	h := m.M
	var af, i, T, V, W, X, ag, Y, ah, U, ai, aj, ak, Z, al, N int32
	var am, an, aa int32
	var O, P, a, b, c, d, e, f, g, o, z, p, Q, ab, q, A int64
	var ac, r, B, j, s, R, C, S, ad, t, D, ae, u, E, k, F int64
	var v, G, w, H, l, I, x, J, y, K, n, L, ao, ap, aq, ar int64
	var as, at int64
	af = m.G0
	i = af - 48
	m.G0 = i
	if 59652324 <= uint32(l1) {
		goto a
	}
	T = l1 * 36
	if T != 0 {
		goto b
	}
	W = 4
	X = 0
c:
	ag = m.G1
	Y = *(*int32)(unsafe.Add(h, uint32(ag)+uint32(_consts[23])))
	if Y != 0 {
		U = Y
		goto d
	}
	ah = Fn267(m)
	h = m.M
	U = ah
d:
	ai = m.G1
	aj = *(*int32)(unsafe.Add(h, uint32(U)+4))
	ak = *(*int32)(unsafe.Add(h, uint32(U)))
	Z = *(*int32)(unsafe.Add(h, uint32(ai)+uint32(_consts[24])))
	if Z != 0 {
		N = Z
		goto e
	}
	al = Fn268(m)
	h = m.M
	N = al
e:
	am = *(*int32)(unsafe.Add(h, uint32(aj)+12))
	an = m.T0[am].(func(*base.Module, int32) int32)(m, ak)
	h = m.M
	O = *(*int64)(unsafe.Add(h, uint32(N+8)))
	P = O ^ base.I64_extend_i32_u(an)
	a = 56
	b = 65280
	c = 40
	d = 16711680
	e = 24
	f = 4278190080
	g = 8
	o = -6364136223846793006
	z = (P<<(uint(a)%64) | P&b<<(uint(c)%64) | (P&d<<(uint(e)%64) | P&f<<(uint(g)%64)) | (int64(uint64(O)>>(uint(g)%64))&f | int64(uint64(O)>>(uint(e)%64))&d | (int64(uint64(O)>>(uint(c)%64))&b | int64(uint64(O)>>(uint(a)%64))))) * o
	p = 3278503208170049880
	Q = z<<(uint(a)%64) | z&b<<(uint(c)%64) | (z&d<<(uint(e)%64) | z&f<<(uint(g)%64)) | (int64(uint64(z)>>(uint(g)%64))&f | int64(uint64(z)>>(uint(e)%64))&d | (int64(uint64(z)>>(uint(c)%64))&b | int64(uint64(z)>>(uint(a)%64)))) ^ P*p
	ab = *(*int64)(unsafe.Add(h, uint32(N)+56))
	q = Q ^ ab
	A = (q<<(uint(a)%64) | q&b<<(uint(c)%64) | (q&d<<(uint(e)%64) | q&f<<(uint(g)%64)) | (int64(uint64(q)>>(uint(g)%64))&f | int64(uint64(q)>>(uint(e)%64))&d | (int64(uint64(q)>>(uint(c)%64))&b | int64(uint64(q)>>(uint(a)%64))))) * o
	ac = *(*int64)(unsafe.Add(h, uint32(N)+32))
	r = q*p ^ (A<<(uint(a)%64) | A&b<<(uint(c)%64) | (A&d<<(uint(e)%64) | A&f<<(uint(g)%64)) | (int64(uint64(A)>>(uint(g)%64))&f | int64(uint64(A)>>(uint(e)%64))&d | (int64(uint64(A)>>(uint(c)%64))&b | int64(uint64(A)>>(uint(a)%64))))) ^ ac
	B = (r<<(uint(a)%64) | r&b<<(uint(c)%64) | (r&d<<(uint(e)%64) | r&f<<(uint(g)%64)) | (int64(uint64(r)>>(uint(g)%64))&f | int64(uint64(r)>>(uint(e)%64))&d | (int64(uint64(r)>>(uint(c)%64))&b | int64(uint64(r)>>(uint(a)%64))))) * o
	j = B<<(uint(a)%64) | B&b<<(uint(c)%64) | (B&d<<(uint(e)%64) | B&f<<(uint(g)%64)) | (int64(uint64(B)>>(uint(g)%64))&f | int64(uint64(B)>>(uint(e)%64))&d | (int64(uint64(B)>>(uint(c)%64))&b | int64(uint64(B)>>(uint(a)%64)))) ^ r*p
	s = *(*int64)(unsafe.Add(h, uint32(N)))
	R = s ^ -1
	C = (j<<(uint(a)%64) | j&b<<(uint(c)%64) | (j&d<<(uint(e)%64) | j&f<<(uint(g)%64)) | (int64(uint64(j)>>(uint(g)%64))&f | int64(uint64(j)>>(uint(e)%64))&d | (int64(uint64(j)>>(uint(c)%64))&b | int64(uint64(j)>>(uint(a)%64))))) * R
	S = s<<(uint(a)%64) | s&b<<(uint(c)%64) | (s&d<<(uint(e)%64) | s&f<<(uint(g)%64)) | (int64(uint64(s)>>(uint(g)%64))&f | int64(uint64(s)>>(uint(e)%64))&d | (int64(uint64(s)>>(uint(c)%64))&b | int64(uint64(s)>>(uint(a)%64))))
	*(*int64)(unsafe.Add(h, uint32(i)+40)) = base.I64_rotl(C<<(uint(a)%64)|C&b<<(uint(c)%64)|(C&d<<(uint(e)%64)|C&f<<(uint(g)%64))|(int64(uint64(C)>>(uint(g)%64))&f|int64(uint64(C)>>(uint(e)%64))&d|(int64(uint64(C)>>(uint(c)%64))&b|int64(uint64(C)>>(uint(a)%64))))^j*S, j)
	ad = *(*int64)(unsafe.Add(h, uint32(N)+48))
	t = Q ^ ad
	D = (t<<(uint(a)%64) | t&b<<(uint(c)%64) | (t&d<<(uint(e)%64) | t&f<<(uint(g)%64)) | (int64(uint64(t)>>(uint(g)%64))&f | int64(uint64(t)>>(uint(e)%64))&d | (int64(uint64(t)>>(uint(c)%64))&b | int64(uint64(t)>>(uint(a)%64))))) * o
	ae = *(*int64)(unsafe.Add(h, uint32(N)+40))
	u = t*p ^ (D<<(uint(a)%64) | D&b<<(uint(c)%64) | (D&d<<(uint(e)%64) | D&f<<(uint(g)%64)) | (int64(uint64(D)>>(uint(g)%64))&f | int64(uint64(D)>>(uint(e)%64))&d | (int64(uint64(D)>>(uint(c)%64))&b | int64(uint64(D)>>(uint(a)%64))))) ^ ae
	E = (u<<(uint(a)%64) | u&b<<(uint(c)%64) | (u&d<<(uint(e)%64) | u&f<<(uint(g)%64)) | (int64(uint64(u)>>(uint(g)%64))&f | int64(uint64(u)>>(uint(e)%64))&d | (int64(uint64(u)>>(uint(c)%64))&b | int64(uint64(u)>>(uint(a)%64))))) * o
	k = E<<(uint(a)%64) | E&b<<(uint(c)%64) | (E&d<<(uint(e)%64) | E&f<<(uint(g)%64)) | (int64(uint64(E)>>(uint(g)%64))&f | int64(uint64(E)>>(uint(e)%64))&d | (int64(uint64(E)>>(uint(c)%64))&b | int64(uint64(E)>>(uint(a)%64)))) ^ u*p
	F = (k<<(uint(a)%64) | k&b<<(uint(c)%64) | (k&d<<(uint(e)%64) | k&f<<(uint(g)%64)) | (int64(uint64(k)>>(uint(g)%64))&f | int64(uint64(k)>>(uint(e)%64))&d | (int64(uint64(k)>>(uint(c)%64))&b | int64(uint64(k)>>(uint(a)%64))))) * R
	*(*int64)(unsafe.Add(h, uint32(i)+32)) = base.I64_rotl(F<<(uint(a)%64)|F&b<<(uint(c)%64)|(F&d<<(uint(e)%64)|F&f<<(uint(g)%64))|(int64(uint64(F)>>(uint(g)%64))&f|int64(uint64(F)>>(uint(e)%64))&d|(int64(uint64(F)>>(uint(c)%64))&b|int64(uint64(F)>>(uint(a)%64))))^k*S, k)
	v = Q ^ ae
	G = (v<<(uint(a)%64) | v&b<<(uint(c)%64) | (v&d<<(uint(e)%64) | v&f<<(uint(g)%64)) | (int64(uint64(v)>>(uint(g)%64))&f | int64(uint64(v)>>(uint(e)%64))&d | (int64(uint64(v)>>(uint(c)%64))&b | int64(uint64(v)>>(uint(a)%64))))) * o
	w = ab ^ (v*p ^ (G<<(uint(a)%64) | G&b<<(uint(c)%64) | (G&d<<(uint(e)%64) | G&f<<(uint(g)%64)) | (int64(uint64(G)>>(uint(g)%64))&f | int64(uint64(G)>>(uint(e)%64))&d | (int64(uint64(G)>>(uint(c)%64))&b | int64(uint64(G)>>(uint(a)%64))))))
	H = (w<<(uint(a)%64) | w&b<<(uint(c)%64) | (w&d<<(uint(e)%64) | w&f<<(uint(g)%64)) | (int64(uint64(w)>>(uint(g)%64))&f | int64(uint64(w)>>(uint(e)%64))&d | (int64(uint64(w)>>(uint(c)%64))&b | int64(uint64(w)>>(uint(a)%64))))) * o
	l = H<<(uint(a)%64) | H&b<<(uint(c)%64) | (H&d<<(uint(e)%64) | H&f<<(uint(g)%64)) | (int64(uint64(H)>>(uint(g)%64))&f | int64(uint64(H)>>(uint(e)%64))&d | (int64(uint64(H)>>(uint(c)%64))&b | int64(uint64(H)>>(uint(a)%64)))) ^ w*p
	I = (l<<(uint(a)%64) | l&b<<(uint(c)%64) | (l&d<<(uint(e)%64) | l&f<<(uint(g)%64)) | (int64(uint64(l)>>(uint(g)%64))&f | int64(uint64(l)>>(uint(e)%64))&d | (int64(uint64(l)>>(uint(c)%64))&b | int64(uint64(l)>>(uint(a)%64))))) * R
	*(*int64)(unsafe.Add(h, uint32(i)+24)) = base.I64_rotl(I<<(uint(a)%64)|I&b<<(uint(c)%64)|(I&d<<(uint(e)%64)|I&f<<(uint(g)%64))|(int64(uint64(I)>>(uint(g)%64))&f|int64(uint64(I)>>(uint(e)%64))&d|(int64(uint64(I)>>(uint(c)%64))&b|int64(uint64(I)>>(uint(a)%64))))^l*S, l)
	x = Q ^ ac
	J = (x<<(uint(a)%64) | x&b<<(uint(c)%64) | (x&d<<(uint(e)%64) | x&f<<(uint(g)%64)) | (int64(uint64(x)>>(uint(g)%64))&f | int64(uint64(x)>>(uint(e)%64))&d | (int64(uint64(x)>>(uint(c)%64))&b | int64(uint64(x)>>(uint(a)%64))))) * o
	y = ad ^ (x*p ^ (J<<(uint(a)%64) | J&b<<(uint(c)%64) | (J&d<<(uint(e)%64) | J&f<<(uint(g)%64)) | (int64(uint64(J)>>(uint(g)%64))&f | int64(uint64(J)>>(uint(e)%64))&d | (int64(uint64(J)>>(uint(c)%64))&b | int64(uint64(J)>>(uint(a)%64))))))
	K = (y<<(uint(a)%64) | y&b<<(uint(c)%64) | (y&d<<(uint(e)%64) | y&f<<(uint(g)%64)) | (int64(uint64(y)>>(uint(g)%64))&f | int64(uint64(y)>>(uint(e)%64))&d | (int64(uint64(y)>>(uint(c)%64))&b | int64(uint64(y)>>(uint(a)%64))))) * o
	n = K<<(uint(a)%64) | K&b<<(uint(c)%64) | (K&d<<(uint(e)%64) | K&f<<(uint(g)%64)) | (int64(uint64(K)>>(uint(g)%64))&f | int64(uint64(K)>>(uint(e)%64))&d | (int64(uint64(K)>>(uint(c)%64))&b | int64(uint64(K)>>(uint(a)%64)))) ^ y*p
	L = (n<<(uint(a)%64) | n&b<<(uint(c)%64) | (n&d<<(uint(e)%64) | n&f<<(uint(g)%64)) | (int64(uint64(n)>>(uint(g)%64))&f | int64(uint64(n)>>(uint(e)%64))&d | (int64(uint64(n)>>(uint(c)%64))&b | int64(uint64(n)>>(uint(a)%64))))) * R
	*(*int64)(unsafe.Add(h, uint32(i)+16)) = base.I64_rotl(L<<(uint(a)%64)|L&b<<(uint(c)%64)|(L&d<<(uint(e)%64)|L&f<<(uint(g)%64))|(int64(uint64(L)>>(uint(g)%64))&f|int64(uint64(L)>>(uint(e)%64))&d|(int64(uint64(L)>>(uint(c)%64))&b|int64(uint64(L)>>(uint(a)%64))))^n*S, n)
	Fn293(m, i, 16, l1)
	h = m.M
	*(*int32)(unsafe.Add(h, uint32(l0)+56)) = 0
	*(*int32)(unsafe.Add(h, uint32(l0)+52)) = W
	*(*int32)(unsafe.Add(h, uint32(l0)+48)) = X
	ao = *(*int64)(unsafe.Add(h, uint32(i)))
	*(*int64)(unsafe.Add(h, uint32(l0))) = ao
	ap = *(*int64)(unsafe.Add(h, uint32(i)+8))
	*(*int64)(unsafe.Add(h, uint32(l0)+8)) = ap
	aq = *(*int64)(unsafe.Add(h, uint32(i)+16))
	*(*int64)(unsafe.Add(h, uint32(l0)+16)) = aq
	ar = *(*int64)(unsafe.Add(h, uint32(i)+24))
	*(*int64)(unsafe.Add(h, uint32(l0)+24)) = ar
	as = *(*int64)(unsafe.Add(h, uint32(i)+32))
	*(*int64)(unsafe.Add(h, uint32(l0)+32)) = as
	at = *(*int64)(unsafe.Add(h, uint32(i)+40))
	*(*int64)(unsafe.Add(h, uint32(l0)+40)) = at
	m.G0 = i + 48
	return
f:
	Fn194(m, 4, T)
	h = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	aa = m.G1
	Fn217(m, aa+202154, 35, aa+521508)
	h = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	V = m.Env.Malloc(m, T)
	h = m.M
	if V == 0 {
		goto f
	}
	W = V
	X = l1
	goto c
}
func Fn1138(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var q, bq, b, br, bs, bt, ah, bu, ai, J, bv, bw, aj, O, ak, bx int32
	var by, P, Q, bz, bA, bB, al, bC, bD, bE, bF, bG, bH, bI, bJ, bK int32
	var bL, R, bM, bN, bO, am, bP, bQ, bR, bS, bT, bU, bV, bW, bX, d int32
	var bY, an, ao, bZ, K, b0, b1, y, S, ap, b2, b3, b4, aq, ar, L int32
	var b5, b6, b7, f, T, b8, b9, ca, as, cb, cc, cd, ce, at, au, av int32
	var aw, ax, ay, az, A, B, C, D, E, F, aA, aB, r, s, t, u int32
	var v, w, cf, N, cg, aC, ch, ci, cj, ck, U, aD, cl, cm, aE, aF int32
	var V, cn, W, co, aG, cp, cq, aH, cr, cs, ct, cu, aI, X, cv, cw int32
	var cx, aJ, cy, aK, aL, n, G, aM, cz, cA, aN, aO, aP, aQ, aR, aS int32
	var aT, H, cB, cC, cD, aU, aV, cE, cF, aW, aX, aY, aZ, a0, a1, a2 int32
	var a3, a4, a5, a6, a7, a8, Y, Z, aa, ab, ac, ad, a9, ba, bb, bc int32
	var cG, cH, e, g, h, i, j, k, o, p, bd, be, c, cI, z, ae int32
	var bf, cJ, cK, cL, bg, bh, bi, af, bj, cM, cN, bk int32
	var cO, cP, cQ, cR, cS, cT, cU, cV, cW, bl, cX, cY, cZ, bm, I, x int64
	var c0, c1, c2, c3, c4, c5, c6, c7, bn, c8, bo, bp, ag, l, c9 int64
	q = 0
	bq = m.G0
	b = bq - 192
	m.G0 = b
	br = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(br)+87)))
	if bs&32 != 0 {
		goto l
	}
	bt = m.G14
	ah = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < ah {
		goto m
	}
	bu = m.G14
	*(*int32)(unsafe.Add(a, uint32(bu))) = ah + 1
m:
	ai = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < ai {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = ai + 1
n:
	J = m.Env.Malloc(m, int32(8))
	a = m.M
	if J == 0 {
		goto o
	}
	bv = m.G14
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = bv
	*(*int32)(unsafe.Add(a, uint32(J))) = l2
	bw = m.G1
	aj = 1
	O = 0
	e = O
	g = J
	h = bw + 526564
	i = aj
	l = 0
	j = O
	k = O
	o = aj
	p = q
a:
	bd = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < bd {
		goto g
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(l2))) = be
	if be != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, l2)
	a = m.M
g:
	if o == 0 {
		goto p
	}
	c = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c9 = *(*int64)(unsafe.Add(a, uint32(c)))
	if c9 == 0 {
		goto b
	}
	cI = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if cI == 0 {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(c)+32))
	ae = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if ae == 0 {
		goto q
	}
	bf = *(*int32)(unsafe.Add(a, uint32(z)))
	if bf == 0 {
		goto r
	}
	m.T0[bf].(func(*base.Module, int32))(m, ae)
	a = m.M
r:
	cJ = *(*int32)(unsafe.Add(a, uint32(z)+4))
	if cJ == 0 {
		goto b
	}
	m.Env.Free(m, ae)
	a = m.M
b:
	*(*uint8)(unsafe.Add(a, uint32(c)+36)) = uint8(e)
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = k
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = l
	*(*int64)(unsafe.Add(a, uint32(c))) = 1
	af = c + 37
	bj = 255
s:
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(b)+10)))
	*(*uint8)(unsafe.Add(a, uint32(af)+2)) = uint8(cM)
	cN = int32(*(*uint16)(unsafe.Add(a, uint32(b)+8)))
	*(*uint16)(unsafe.Add(a, uint32(af))) = uint16(cN)
	bk = bj
t:
	*(*uint8)(unsafe.Add(a, uint32(l0)+32)) = uint8(bk)
	m.G0 = b + 192
	return
u:
	cG = m.G1
	cH = m.G1
	Fn217(m, cH+206209, 145, cG+518612)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
v:
	Fn2748(m, 12, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	Fn2748(m, 8, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bx = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	by = *(*int32)(unsafe.Add(a, uint32(ak)))
	P = *(*int32)(unsafe.Add(a, uint32(by)))
	Q = m.G1
	cO = *(*int64)(unsafe.Add(a, uint32(Q)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = cO
	bz = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + 191
	if bz != 2 {
		goto w
	}
	al = Q + 502220
x:
	Fn1122(m, b+136, l2, al)
	a = m.M
	bC = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if bC != 1 {
		goto y
	}
	bD = int32(*(*uint16)(unsafe.Add(a, uint32(b)+173)))
	*(*uint16)(unsafe.Add(a, uint32(b)+8)) = uint16(bD)
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(b)+175)))
	*(*uint8)(unsafe.Add(a, uint32(b)+10)) = uint8(bE)
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(b)+172)))
	bG = *(*int32)(unsafe.Add(a, uint32(b)+168))
	bH = *(*int32)(unsafe.Add(a, uint32(b)+164))
	bI = *(*int32)(unsafe.Add(a, uint32(b)+160))
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+156))
	bK = *(*int32)(unsafe.Add(a, uint32(b)+152))
	cP = *(*int64)(unsafe.Add(a, uint32(b)+144))
	e = bF
	g = bH
	h = bG
	i = bI
	l = cP
	j = bJ
	k = bK
	o = 1
	p = q
	goto a
w:
	bA = m.G1
	bB = Fn272(m, bA+502216, b+32)
	a = m.M
	al = bB
	goto x
y:
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cQ
	bL = *(*int32)(unsafe.Add(a, uint32(b)+140))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bL
	R = m.G1
	cR = *(*int64)(unsafe.Add(a, uint32(R)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = cR
	bM = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + 191
	if bM != 2 {
		goto z
	}
	am = R + 502284
A:
	Fn1049(m, b+136, l2, am)
	a = m.M
	bP = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if bP != 1 {
		goto B
	}
	bQ = int32(*(*uint16)(unsafe.Add(a, uint32(b)+173)))
	*(*uint16)(unsafe.Add(a, uint32(b)+8)) = uint16(bQ)
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(b)+175)))
	*(*uint8)(unsafe.Add(a, uint32(b)+10)) = uint8(bR)
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(b)+172)))
	bT = *(*int32)(unsafe.Add(a, uint32(b)+168))
	bU = *(*int32)(unsafe.Add(a, uint32(b)+164))
	bV = *(*int32)(unsafe.Add(a, uint32(b)+160))
	bW = *(*int32)(unsafe.Add(a, uint32(b)+156))
	bX = *(*int32)(unsafe.Add(a, uint32(b)+152))
	cS = *(*int64)(unsafe.Add(a, uint32(b)+144))
	r = bS
	s = bU
	t = bT
	u = bV
	x = cS
	v = bW
	w = bX
e:
	cf = m.G1
	N = *(*int32)(unsafe.Add(a, uint32(b)+12))
	cg = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[12])))
	if 0 < cg {
		goto C
	}
	Fn224(m, N)
	a = m.M
	e = r
	g = s
	h = t
	i = u
	l = x
	j = v
	k = w
	o = 1
	p = q
	goto a
z:
	bN = m.G1
	bO = Fn272(m, bN+502280, b+32)
	a = m.M
	am = bO
	goto A
C:
	bb = *(*int32)(unsafe.Add(a, uint32(N)))
	if bb <= 1073741823 {
		goto D
	}
	e = r
	g = s
	h = t
	i = u
	l = x
	j = v
	k = w
	o = 1
	p = q
	goto a
E:
	aC = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if aC == 0 {
		goto F
	}
	ch = *(*int32)(unsafe.Add(a, uint32(b)+148))
	ci = *(*int32)(unsafe.Add(a, uint32(b)+144))
	aE = aC
	aF = ch
	V = ci
G:
	cn = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cn
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = aF
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = aE
	W = m.G1
	c1 = *(*int64)(unsafe.Add(a, uint32(W)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+92)) = c1
	co = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[32])))
	aG = 2
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = b + 191
	if co != aG {
		goto H
	}
	aH = W + 502252
I:
	if P == 0 {
		aI = aG
		goto J
	}
	cr = *(*int32)(unsafe.Add(a, uint32(P)))
	cs = *(*int32)(unsafe.Add(a, uint32(aH)))
	Fn973(m, b+136, cr, cs)
	a = m.M
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(b)+136)))
	if ct != 0 {
		goto K
	}
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(b)+137)))
	aI = cu
J:
	X = m.G1
	c2 = *(*int64)(unsafe.Add(a, uint32(X)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+140)) = c2
	cv = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = b + 191
	if cv != 2 {
		goto L
	}
	aJ = X + 502268
M:
	cy = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aK
	aL = m.Env.PyDict_GetItemRef(m, l2, cy, b+88)
	a = m.M
	if aL < aK {
		goto N
	}
	if aL == 0 {
		goto O
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+88))
	G = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741824 <= G {
		H = n
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = G + 1
	if G == 1073741823 {
		H = n
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = G
	if G != 0 {
		H = n
		goto d
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	H = n
d:
	cB = *(*int32)(unsafe.Add(a, uint32(b)+184))
	cC = *(*int32)(unsafe.Add(a, uint32(b)+176))
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+76))
	cD = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aU = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aU {
		goto h
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aV
	if aV != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
h:
	e = aI
	g = cB
	h = H
	i = V
	l = c8
	j = cC
	k = f
	o = 0
	p = cD
	goto a
B:
	d = *(*int32)(unsafe.Add(a, uint32(b)+140))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	Fn850(m, b+32, b+24, P, bx)
	a = m.M
	bY = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if bY != 1 {
		goto P
	}
	cT = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cW
	an = m.G2
	bl = 32
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = base.I64_extend_i32_u(an+60)<<(uint(bl)%64) | base.I64_extend_i32_u(b+136)
	ao = 12
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = base.I64_extend_i32_u(an+33)<<(uint(bl)%64) | base.I64_extend_i32_u(b+ao)
	bZ = m.G1
	Fn214(m, b+176, bZ+3734, b+88)
	a = m.M
	K = m.Env.Malloc(m, ao)
	a = m.M
	if K == 0 {
		goto v
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(b)+184))
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = b0
	cX = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(K))) = cX
	b1 = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if b1 == 0 {
		goto c
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+160))
	S = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if S == 0 {
		goto Q
	}
	ap = *(*int32)(unsafe.Add(a, uint32(y)))
	if ap == 0 {
		goto R
	}
	m.T0[ap].(func(*base.Module, int32))(m, S)
	a = m.M
R:
	b2 = *(*int32)(unsafe.Add(a, uint32(y)+4))
	if b2 == 0 {
		goto c
	}
	m.Env.Free(m, S)
	a = m.M
c:
	L = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+40)) = uint8(L)
	b5 = int32(*(*uint16)(unsafe.Add(a, uint32(b)+69)))
	*(*uint16)(unsafe.Add(a, uint32(b)+8)) = uint16(b5)
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+71)))
	*(*uint8)(unsafe.Add(a, uint32(b)+10)) = uint8(b6)
	b7 = m.G1
	cY = *(*int64)(unsafe.Add(a, uint32(b)+40))
	A = L
	B = K
	C = b7 + 493616
	D = 1
	I = cY
	E = L
	F = L
i:
	aA = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aA {
		r = A
		s = B
		t = C
		u = D
		x = I
		v = E
		w = F
		goto e
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aB
	if aB != 0 {
		r = A
		s = B
		t = C
		u = D
		x = I
		v = E
		w = F
		goto e
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	r = A
	s = B
	t = C
	u = D
	x = I
	v = E
	w = F
	goto e
P:
	f = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	T = m.G1
	cZ = *(*int64)(unsafe.Add(a, uint32(T)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+92)) = cZ
	b8 = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = b + 191
	if b8 != 2 {
		goto S
	}
	as = T + 502236
T:
	cb = *(*int32)(unsafe.Add(a, uint32(as)))
	Fn1129(m, b+136, l2, cb)
	a = m.M
	cc = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if cc != 1 {
		goto E
	}
	cd = int32(*(*uint16)(unsafe.Add(a, uint32(b)+173)))
	*(*uint16)(unsafe.Add(a, uint32(b)+8)) = uint16(cd)
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(b)+175)))
	*(*uint8)(unsafe.Add(a, uint32(b)+10)) = uint8(ce)
	at = int32(*(*uint8)(unsafe.Add(a, uint32(b)+172)))
	au = *(*int32)(unsafe.Add(a, uint32(b)+168))
	av = *(*int32)(unsafe.Add(a, uint32(b)+164))
	aw = *(*int32)(unsafe.Add(a, uint32(b)+160))
	ax = *(*int32)(unsafe.Add(a, uint32(b)+156))
	ay = *(*int32)(unsafe.Add(a, uint32(b)+152))
	bm = *(*int64)(unsafe.Add(a, uint32(b)+144))
	az = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = az + -1
	if az != 1 {
		A = at
		B = av
		C = au
		D = aw
		I = bm
		E = ax
		F = ay
		goto i
	}
	Fn489(m, b+28)
	a = m.M
	A = at
	B = av
	C = au
	D = aw
	I = bm
	E = ax
	F = ay
	goto i
Q:
	b3 = m.G1
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[12])))
	if !(0 < b4) {
		Fn224(m, y)
		a = m.M
		goto c
	}
	aq = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aq {
		goto c
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = ar
	if ar != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	goto c
S:
	b9 = m.G1
	ca = Fn272(m, b9+502232, b+88)
	a = m.M
	as = ca
	goto T
F:
	cj = m.G1
	ck = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[12])))
	if ck <= 0 {
		goto u
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aD = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < aD {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = aD + 1
U:
	cl = *(*int32)(unsafe.Add(a, uint32(b)+16))
	cm = *(*int32)(unsafe.Add(a, uint32(b)+20))
	aE = U
	aF = cm
	V = cl
	goto G
H:
	cp = m.G1
	cq = Fn272(m, cp+502248, b+88)
	a = m.M
	aH = cq
	goto I
f:
	Fn686(m, b+72)
	a = m.M
	a9 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a9 {
		goto j
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ba
	if ba != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
j:
	e = Y
	g = Z
	h = aa
	i = ab
	l = ag
	j = ac
	k = ad
	o = 1
	p = q
	goto a
k:
	Fn489(m, b+84)
	a = m.M
	Y = a3
	Z = a4
	aa = a5
	ab = a6
	ag = bp
	ac = a7
	ad = a8
	goto f
K:
	cE = int32(*(*uint16)(unsafe.Add(a, uint32(b)+173)))
	*(*uint16)(unsafe.Add(a, uint32(b)+8)) = uint16(cE)
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(b)+175)))
	*(*uint8)(unsafe.Add(a, uint32(b)+10)) = uint8(cF)
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(b)+172)))
	aX = *(*int32)(unsafe.Add(a, uint32(b)+168))
	aY = *(*int32)(unsafe.Add(a, uint32(b)+164))
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+160))
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+156))
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+152))
	bo = *(*int64)(unsafe.Add(a, uint32(b)+144))
	Fn686(m, b+176)
	a = m.M
	a2 = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = a2 + -1
	if a2 != 1 {
		Y = aW
		Z = aY
		aa = aX
		ab = aZ
		ag = bo
		ac = a0
		ad = a1
		goto f
	}
	a3 = aW
	a4 = aY
	a5 = aX
	a6 = aZ
	bp = bo
	a7 = a0
	a8 = a1
	goto k
L:
	cw = m.G1
	cx = Fn272(m, cw+502264, b+136)
	a = m.M
	aJ = cx
	goto M
O:
	H = 0
	goto d
N:
	aM = b + 133
	Fn286(m, b+136)
	a = m.M
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+136))
	if c3 != 1 {
		goto V
	}
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = c7
W:
	cz = int32(*(*uint16)(unsafe.Add(a, uint32(aM))))
	*(*uint16)(unsafe.Add(a, uint32(b)+8)) = uint16(cz)
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(aM)+2)))
	*(*uint8)(unsafe.Add(a, uint32(b)+10)) = uint8(cA)
	bn = *(*int64)(unsafe.Add(a, uint32(b)+104))
	aN = *(*int32)(unsafe.Add(a, uint32(b)+112))
	aO = *(*int32)(unsafe.Add(a, uint32(b)+128))
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(b)+132)))
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+116))
	aR = *(*int32)(unsafe.Add(a, uint32(b)+120))
	aS = *(*int32)(unsafe.Add(a, uint32(b)+124))
	Fn686(m, b+176)
	a = m.M
	aT = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = aT + -1
	if aT == 1 {
		a3 = aP
		a4 = aS
		a5 = aO
		a6 = aR
		bp = bn
		a7 = aQ
		a8 = aN
		goto k
	}
	Y = aP
	Z = aS
	aa = aO
	ab = aR
	ag = bn
	ac = aQ
	ad = aN
	goto f
V:
	Fn189(m, b+104)
	a = m.M
	goto W
D:
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bc
	if bc != 0 {
		e = r
		g = s
		h = t
		i = u
		l = x
		j = v
		k = w
		o = 1
		p = q
		goto a
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	e = r
	g = s
	h = t
	i = u
	l = x
	j = v
	k = w
	o = 1
	p = q
	goto a
p:
	bi = 255
	if e&bi != bi {
		goto X
	}
	bk = 254
	goto t
q:
	cK = m.G1
	cL = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[12])))
	if !(0 < cL) {
		Fn224(m, z)
		a = m.M
		goto b
	}
	bg = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bg {
		goto b
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bh
	if bh != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	goto b
X:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = h
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = g
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = i
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = k
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(l0))) = p
	af = l0 + 33
	bj = e
	goto s
}
func Fn1719(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var kf, b, kg, a4, kh, f, o, L, h, bA, bB, a5, bC, bD, z, bE int32
	var bF, a6, A, al, N, ki, a7, a8, bG, aA, bH, bI, bJ, bK, kj, kk int32
	var kl, bL, B, km, bM, kn, ko, a9, kp, kq, kr, ks, kt, ku, V, kv int32
	var bN, kw, bO, g, y, O, i, bP, bQ, ba, bR, bS, C, bT, bU, bb int32
	var D, am, P, kx, bc, aB, aC, aD, bV, bW, bd, bX, bY, ky, kz, kA int32
	var bZ, b0, b1, b2, b3, kB, be, kC, j, kD, kE, kF, b4, kG, kH, kI int32
	var kJ, k, b5, bf, b6, kK, l, E, Q, n, b7, b8, bg, b9, ca, F int32
	var cb, cc, bh, G, an, R, kL, kM, kN, cd, kO, kP, ce, ao, H, cf int32
	var bi, ap, cg, ch, ci, cj, ck, cl, kQ, kR, kS, kT, aE, cm, cn, kU int32
	var aq, co, cp, cq, aF, kV, cr, kW, cs, ct, cu, cv, bj int32
	var kX, p, kY, bk, kZ, k0, cw, k1, cx, k2, k3, W, cy, cz, cA, cB int64
	var cC, cD, k4, cE, c, cF, k5, cG, cH, q, cI, cJ, cK, k6, cL, cM int64
	var k7, cN, cO, cP, cQ, cR, k8, cS, cT, k9, cU, cV, cW, cX, cY, la int64
	var cZ, c0, lb, c1, c2, c3, c4, c5, lc, c6, c7, ld, c8, c9, da, db int64
	var dc, le, dd, de, lf, df, dg, dh, di, dj, dk, dl, dm, dn, ar, do int64
	var dp, dq, dr, lg, ds, r, dt, lh, du, dv, S, dw, dx, dy, li, dz int64
	var dA, lj, dB, dC, dD, dE, dF, lk, dG, dH, ll, dI, dJ, dK, dL, dM int64
	var lm, dN, dO, ln, dP, dQ, dR, dS, dT, dU, dV, I, lo, dW, X, dX int64
	var lp, dY, dZ, aG, d0, d1, d2, lq, d3, d4, lr, d5, d6, d7, d8, d9 int64
	var ls, ea, Y, eb, lt, ec, ed, aH, ee, ef, eg, lu, eh, ei, lv, ej int64
	var ek, el, em, en, lw, eo, Z, ep, lx, eq, er, aI, es, et, eu, ly int64
	var ev, ew, lz, ex, ey, ez, eA, eB, lA, eC, aa, eD, lB, eE, eF, aJ int64
	var eG, eH, lC, eI, eJ, lD, eK, eL, eM, eN, aK, aL, aM, lE, lF, lG int64
	var lH, lI, lJ, lK, as, at, bl, eO, eP, eQ, eR, eS, bm, eT, bn, eU int64
	var eV, eW, eX, eY, eZ, bo, e0, e1, aN, e2, lL, lM, lN, lO, lP, lQ int64
	var lR, s, lS, bp, lT, lU, e3, lV, e4, lW, lX, ab, e5, e6, e7, e8 int64
	var e9, fa, lY, fb, d, fc, lZ, fd, fe, t, ff, fg, fh, l2, fi, fj int64
	var l3, fk, fl, fm, fn, fo, l4, fp, fq, l5, fr, fs, ft, fu, fv, l6 int64
	var fw, fx, l7, fy, fz, fA, fB, fC, l8, fD, fE, l9, fF, fG, fH, fI int64
	var fJ, ma, fK, fL, mb, fM, fN, fO, fP, fQ, fR, fS, fT, fU, au, fV int64
	var fW, fX, fY, mc, fZ, u, f0, md, f1, f2, T, f3, f4, f5, me, f6 int64
	var f7, mf, f8, f9, ga, gb, gc, mg, gd, ge, mh, gf, gg, gh, gi, gj int64
	var mi, gk, gl, mj, gm, gn, gp, gq, gr, gs, gt, J, mk, gu, ac, gv int64
	var ml, gw, gx, aO, gy, gz, gA, mm, gB, gC, mn, gD, gE, gF, gG, gH int64
	var mo, gI, ad, gJ, mp, gK, gL, aP, gM, gN, gO, mq, gP, gQ, mr, gR int64
	var gS, gT, gU, gV, ms, gW, ae, gX, mt, gY, gZ, aQ, g0, g1, g2, mu int64
	var g3, g4, mv, g5, g6, g7, g8, g9, mw, ha, af, hb, mx, hc, hd, aR int64
	var he, hf, my, hg, hh, mz, hi, hj, hk, hl, aS, aT, aU, mA, mB, mC int64
	var mD, mE, mF, mG, av, aw, bq, hm, hn, ho, hp, hq, br, hr, bs, hs int64
	var ht, hu, hv, hw, hx, bt, hy, hz, aV, hA, hB, hC, hD, hE, mH, mI int64
	var mJ, mK, mL, mM, mN, mO, mP, hF, v, mQ, bu, mR, mS, hG, mT, hH int64
	var mU, mV, ag, hI, hJ, hK, hL, hM, hN, mW, hO, e, hP, mX, hQ, hR int64
	var w, hS, hT, hU, mY, hV, hW, mZ, hX, hY, hZ, h0, h1, m0, h2, h3 int64
	var m1, h4, h5, h6, h7, h8, m2, h9, ia, m3, ib, ic, id, ie, ig, m4 int64
	var ih, ii, m5, ij, ik, il, im, in, m6, io, ip, m7, iq, ir, is, it int64
	var iu, iv, iw, ix, iy, ax, iz, iA, iB, iC, m8, iD, x, iE, m9, iF int64
	var iG, U, iH, iI, iJ, na, iK, iL, nb, iM, iN, iO, iP, iQ, nc, iR int64
	var iS, nd, iT, iU, iV, iW, iX, ne, iY, iZ, nf, i0, i1, i2, i3, i4 int64
	var i5, i6, K, ng, i7, ah, i8, nh, i9, ja, aW, jb, jc, jd, ni, je int64
	var jf, nj, jg, jh, ji, jj, jk, nk, jl, ai, jm, nl, jn, jo, aX, jp int64
	var jq, jr, nm, js, jt, nn, ju, jv, jw, jx, jy, no, jz, aj, jA, np int64
	var jB, jC, aY, jD, jE, jF, nq, jG, jH, nr, jI, jJ, jK, jL, jM, ns int64
	var jN, ak, jO, nt, jP, jQ, aZ, jR, jS, nu, jT, jU, nv, jV, jW, jX int64
	var jY, a0, a1, a2, nw, nx, ny, nz, nA, nB, nC, ay, az, bv, jZ, j0 int64
	var j1, j2, j3, bw, j4, bx, j5, j6, j7, j8, j9, ka, kb, by, kc, kd int64
	var a3, ke, bz, nD int64
	_ = kP
	kf = m.G0
	b = kf - 64
	m.G0 = b
	kg = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(kg)+uint32(_consts[35])))
	if a4 == 0 {
		goto h
	}
	kh = m.G1
	kX = *(*int64)(unsafe.Add(a, uint32(kh)+uint32(_consts[36])))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	p = base.I64_rotr(kX, base.I64_extend_i32_u(f))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(f) < 17 {
		goto n
	}
	L = m.G1
	kY = *(*int64)(unsafe.Add(a, uint32(L)+uint32(_consts[37])))
	bk = kY + p
	if 128 < uint32(f) {
		goto o
	}
	kZ = *(*int64)(unsafe.Add(a, uint32(L)+uint32(_consts[38])))
	A = o
	al = f
	dU = p
	dV = bk
	I = kZ
p:
	N = A + al
	lo = *(*int64)(unsafe.Add(a, uint32(N+-8)))
	dW = lo ^ I
	X = 32
	dX = int64(uint64(dW) >> (uint(X) % 64))
	lp = *(*int64)(unsafe.Add(a, uint32(A)+8))
	dY = lp ^ dV
	dZ = int64(uint64(dY) >> (uint(X) % 64))
	aG = 4294967295
	d0 = dW & aG
	d1 = dY & aG
	d2 = dX*dZ ^ d0*d1 ^ base.I64_rotl(d0*dZ^dX*d1, X)
	lq = *(*int64)(unsafe.Add(a, uint32(N+-16)))
	d3 = I ^ lq
	d4 = int64(uint64(d3) >> (uint(X) % 64))
	lr = *(*int64)(unsafe.Add(a, uint32(A)))
	d5 = lr ^ dU
	d6 = int64(uint64(d5) >> (uint(X) % 64))
	d7 = d3 & aG
	d8 = d5 & aG
	d9 = d4*d6 ^ d7*d8 ^ base.I64_rotl(d7*d6^d4*d8, X)
	if uint32(al) <= 31 {
		aK = d9
		aL = d2
		goto c
	}
	ls = *(*int64)(unsafe.Add(a, uint32(N+-24)))
	ea = ls ^ I
	Y = 32
	eb = int64(uint64(ea) >> (uint(Y) % 64))
	lt = *(*int64)(unsafe.Add(a, uint32(A)+24))
	ec = lt ^ d2
	ed = int64(uint64(ec) >> (uint(Y) % 64))
	aH = 4294967295
	ee = ea & aH
	ef = ec & aH
	eg = eb*ed ^ ee*ef ^ base.I64_rotl(ee*ed^eb*ef, Y)
	lu = *(*int64)(unsafe.Add(a, uint32(N+-32)))
	eh = lu ^ I
	ei = int64(uint64(eh) >> (uint(Y) % 64))
	lv = *(*int64)(unsafe.Add(a, uint32(A)+16))
	ej = lv ^ d9
	ek = int64(uint64(ej) >> (uint(Y) % 64))
	el = eh & aH
	em = ej & aH
	en = ei*ek ^ el*em ^ base.I64_rotl(el*ek^ei*em, Y)
	if uint32(al) < 64 {
		aK = en
		aL = eg
		goto c
	}
	lw = *(*int64)(unsafe.Add(a, uint32(N+-40)))
	eo = lw ^ I
	Z = 32
	ep = int64(uint64(eo) >> (uint(Z) % 64))
	lx = *(*int64)(unsafe.Add(a, uint32(A)+40))
	eq = lx ^ eg
	er = int64(uint64(eq) >> (uint(Z) % 64))
	aI = 4294967295
	es = eo & aI
	et = eq & aI
	eu = ep*er ^ es*et ^ base.I64_rotl(es*er^ep*et, Z)
	ly = *(*int64)(unsafe.Add(a, uint32(N+-48)))
	ev = ly ^ I
	ew = int64(uint64(ev) >> (uint(Z) % 64))
	lz = *(*int64)(unsafe.Add(a, uint32(A)+32))
	ex = lz ^ en
	ey = int64(uint64(ex) >> (uint(Z) % 64))
	ez = ev & aI
	eA = ex & aI
	eB = ew*ey ^ ez*eA ^ base.I64_rotl(ez*ey^ew*eA, Z)
	if uint32(al) < 96 {
		aK = eB
		aL = eu
		goto c
	}
	lA = *(*int64)(unsafe.Add(a, uint32(N+-56)))
	eC = lA ^ I
	aa = 32
	eD = int64(uint64(eC) >> (uint(aa) % 64))
	lB = *(*int64)(unsafe.Add(a, uint32(A)+56))
	eE = lB ^ eu
	eF = int64(uint64(eE) >> (uint(aa) % 64))
	aJ = 4294967295
	eG = eC & aJ
	eH = eE & aJ
	lC = *(*int64)(unsafe.Add(a, uint32(N+-64)))
	eI = lC ^ I
	eJ = int64(uint64(eI) >> (uint(aa) % 64))
	lD = *(*int64)(unsafe.Add(a, uint32(A)+48))
	eK = lD ^ eB
	eL = int64(uint64(eK) >> (uint(aa) % 64))
	eM = eI & aJ
	eN = eK & aJ
	aK = eJ*eL ^ eM*eN ^ base.I64_rotl(eM*eL^eJ*eN, aa)
	aL = eD*eF ^ eG*eH ^ base.I64_rotl(eG*eF^eD*eH, aa)
c:
	bm = aK ^ aL
q:
	a7 = m.G1
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[39])))
	eT = *(*int64)(unsafe.Add(a, uint32(a7)+uint32(_consts[38])))
	bn = 32
	eU = int64(uint64(eT) >> (uint(bn) % 64))
	eV = int64(uint64(bm) >> (uint(bn) % 64))
	eW = 4294967295
	eX = eT & eW
	eY = bm&eW ^ 255
	eZ = eU*eV ^ eX*eY ^ int64(uint64(eX*eV^eU*eY)>>(uint(bn)%64))
	bG = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[40])))
	aA = a8 & base.I32_wrap_i64(eZ)
	bH = 0
r:
	bo = *(*int64)(unsafe.Add(a, uint32(bG+aA)))
	e0 = bo ^ int64(uint64(eZ)>>25)&127*72340172838076673
	e1 = (e0 ^ -1) & (e0 + -72340172838076673) & -9187201950435737472
	if e1 == 0 {
		goto s
	}
	aN = e1
t:
	bI = 3
	bJ = bG - (int32(uint32(base.I32_wrap_i64(base.I64_ctz(aN)))>>(uint(bI)%32))+aA)&a8<<(uint(bI)%32)
	bK = *(*int32)(unsafe.Add(a, uint32(bJ+-8)))
	kj = *(*int32)(unsafe.Add(a, uint32(bK+8)))
	if f != kj {
		goto u
	}
	kk = *(*int32)(unsafe.Add(a, uint32(bK+4)))
	kl = m.Env.Memcmp(m, o, kk, f)
	a = m.M
	if kl == 0 {
		goto v
	}
u:
	e2 = (aN + -1) & aN
	if base.B2i32(e2 == 0) == 0 {
		aN = e2
		goto t
	}
s:
	if base.B2i32(bo&(bo<<1)&-9187201950435737472 == 0) == 0 {
		goto h
	}
	bL = bH + 8
	aA = (aA + bL) & a8
	bH = bL
	goto r
d:
	m.G0 = b + 64
	return bj
h:
	ks = m.G1
	kt = *(*int32)(unsafe.Add(a, uint32(ks)+uint32(_consts[41])))
	if a4 == kt {
		goto w
	}
	ku = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ku
	lL = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = lL
	lM = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = lM
	lN = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = lN
	V = m.Env.Malloc(m, int32(36))
	a = m.M
	if V == 0 {
		goto x
	}
	kv = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(V)+24)) = kv
	lO = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(V)+16)) = lO
	lP = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(V)+8)) = lP
	lQ = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(V))) = lQ
	*(*int64)(unsafe.Add(a, uint32(V)+28)) = 0
	k = V
i:
	b5 = m.G1
	bf = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[42])))
	b6 = *(*int32)(unsafe.Add(a, uint32(bf)+32))
	*(*int32)(unsafe.Add(a, uint32(k)+28)) = bf
	*(*int32)(unsafe.Add(a, uint32(k)+32)) = b6
	*(*int32)(unsafe.Add(a, uint32(bf)+32)) = k
	kK = *(*int32)(unsafe.Add(a, uint32(k)+32))
	*(*int32)(unsafe.Add(a, uint32(kK)+28)) = k
	hF = *(*int64)(unsafe.Add(a, uint32(b5)+uint32(_consts[36])))
	l = *(*int32)(unsafe.Add(a, uint32(k+24)))
	v = base.I64_rotr(hF, base.I64_extend_i32_u(l))
	E = *(*int32)(unsafe.Add(a, uint32(k+20)))
	if uint32(l) < 17 {
		goto y
	}
	Q = m.G1
	mQ = *(*int64)(unsafe.Add(a, uint32(Q)+uint32(_consts[37])))
	bu = mQ + v
	if 128 < uint32(l) {
		goto z
	}
	mR = *(*int64)(unsafe.Add(a, uint32(Q)+uint32(_consts[38])))
	G = E
	an = l
	i5 = v
	i6 = bu
	K = mR
A:
	R = G + an
	ng = *(*int64)(unsafe.Add(a, uint32(R+-8)))
	i7 = ng ^ K
	ah = 32
	i8 = int64(uint64(i7) >> (uint(ah) % 64))
	nh = *(*int64)(unsafe.Add(a, uint32(G)+8))
	i9 = nh ^ i6
	ja = int64(uint64(i9) >> (uint(ah) % 64))
	aW = 4294967295
	jb = i7 & aW
	jc = i9 & aW
	jd = i8*ja ^ jb*jc ^ base.I64_rotl(jb*ja^i8*jc, ah)
	ni = *(*int64)(unsafe.Add(a, uint32(R+-16)))
	je = K ^ ni
	jf = int64(uint64(je) >> (uint(ah) % 64))
	nj = *(*int64)(unsafe.Add(a, uint32(G)))
	jg = nj ^ i5
	jh = int64(uint64(jg) >> (uint(ah) % 64))
	ji = je & aW
	jj = jg & aW
	jk = jf*jh ^ ji*jj ^ base.I64_rotl(ji*jh^jf*jj, ah)
	if uint32(an) <= 31 {
		a0 = jk
		a1 = jd
		goto e
	}
	nk = *(*int64)(unsafe.Add(a, uint32(R+-24)))
	jl = nk ^ K
	ai = 32
	jm = int64(uint64(jl) >> (uint(ai) % 64))
	nl = *(*int64)(unsafe.Add(a, uint32(G)+24))
	jn = nl ^ jd
	jo = int64(uint64(jn) >> (uint(ai) % 64))
	aX = 4294967295
	jp = jl & aX
	jq = jn & aX
	jr = jm*jo ^ jp*jq ^ base.I64_rotl(jp*jo^jm*jq, ai)
	nm = *(*int64)(unsafe.Add(a, uint32(R+-32)))
	js = nm ^ K
	jt = int64(uint64(js) >> (uint(ai) % 64))
	nn = *(*int64)(unsafe.Add(a, uint32(G)+16))
	ju = nn ^ jk
	jv = int64(uint64(ju) >> (uint(ai) % 64))
	jw = js & aX
	jx = ju & aX
	jy = jt*jv ^ jw*jx ^ base.I64_rotl(jw*jv^jt*jx, ai)
	if uint32(an) < 64 {
		a0 = jy
		a1 = jr
		goto e
	}
	no = *(*int64)(unsafe.Add(a, uint32(R+-40)))
	jz = no ^ K
	aj = 32
	jA = int64(uint64(jz) >> (uint(aj) % 64))
	np = *(*int64)(unsafe.Add(a, uint32(G)+40))
	jB = np ^ jr
	jC = int64(uint64(jB) >> (uint(aj) % 64))
	aY = 4294967295
	jD = jz & aY
	jE = jB & aY
	jF = jA*jC ^ jD*jE ^ base.I64_rotl(jD*jC^jA*jE, aj)
	nq = *(*int64)(unsafe.Add(a, uint32(R+-48)))
	jG = nq ^ K
	jH = int64(uint64(jG) >> (uint(aj) % 64))
	nr = *(*int64)(unsafe.Add(a, uint32(G)+32))
	jI = nr ^ jy
	jJ = int64(uint64(jI) >> (uint(aj) % 64))
	jK = jG & aY
	jL = jI & aY
	jM = jH*jJ ^ jK*jL ^ base.I64_rotl(jK*jJ^jH*jL, aj)
	if uint32(an) < 96 {
		a0 = jM
		a1 = jF
		goto e
	}
	ns = *(*int64)(unsafe.Add(a, uint32(R+-56)))
	jN = ns ^ K
	ak = 32
	jO = int64(uint64(jN) >> (uint(ak) % 64))
	nt = *(*int64)(unsafe.Add(a, uint32(G)+56))
	jP = nt ^ jF
	jQ = int64(uint64(jP) >> (uint(ak) % 64))
	aZ = 4294967295
	jR = jN & aZ
	jS = jP & aZ
	nu = *(*int64)(unsafe.Add(a, uint32(R+-64)))
	jT = nu ^ K
	jU = int64(uint64(jT) >> (uint(ak) % 64))
	nv = *(*int64)(unsafe.Add(a, uint32(G)+48))
	jV = nv ^ jM
	jW = int64(uint64(jV) >> (uint(ak) % 64))
	jX = jT & aZ
	jY = jV & aZ
	a0 = jU*jW ^ jX*jY ^ base.I64_rotl(jX*jW^jU*jY, ak)
	a1 = jO*jQ ^ jR*jS ^ base.I64_rotl(jR*jQ^jO*jS, ak)
e:
	bw = a0 ^ a1
B:
	cd = m.G1
	j4 = *(*int64)(unsafe.Add(a, uint32(cd)+uint32(_consts[38])))
	bx = 32
	j5 = int64(uint64(j4) >> (uint(bx) % 64))
	j6 = int64(uint64(bw) >> (uint(bx) % 64))
	j7 = 4294967295
	j8 = j4 & j7
	j9 = bw&j7 ^ 255
	ka = j5*j6 ^ j8*j9 ^ int64(uint64(j8*j6^j5*j9)>>(uint(bx)%64))
	kO = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[43])))
	if kO != 0 {
		goto C
	}
	kP = Fn1829(m, hF)
	a = m.M
C:
	kb = int64(uint64(ka) >> 25)
	ce = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[39])))
	H = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[40])))
	cf = 0
	bi = b6
	ap = ao & base.I32_wrap_i64(ka)
	cg = cf
	ch = cf
D:
	by = *(*int64)(unsafe.Add(a, uint32(H+ap)))
	kc = by ^ kb&127*72340172838076673
	kd = (kc ^ -1) & (kc + -72340172838076673) & -9187201950435737472
	if kd == 0 {
		goto j
	}
	ci = *(*int32)(unsafe.Add(a, uint32(k+24)))
	a3 = kd
E:
	cj = 3
	ck = (int32(uint32(base.I32_wrap_i64(base.I64_ctz(a3)))>>(uint(cj)%32)) + ap) & ao
	cl = *(*int32)(unsafe.Add(a, uint32(H-ck<<(uint(cj)%32)+-8)))
	kQ = *(*int32)(unsafe.Add(a, uint32(cl+8)))
	if ci != kQ {
		goto k
	}
	kR = *(*int32)(unsafe.Add(a, uint32(k+20)))
	kS = *(*int32)(unsafe.Add(a, uint32(cl+4)))
	kT = m.Env.Memcmp(m, kR, kS, ci)
	a = m.M
	if kT != 0 {
		goto k
	}
	cs = 0 - ck
F:
	*(*int32)(unsafe.Add(a, uint32(H+cs<<3+-4))) = k
	bj = k
	goto d
n:
	ki = m.G1
	aM = *(*int64)(unsafe.Add(a, uint32(ki)+uint32(_consts[37])))
	if 7 < uint32(f) {
		goto G
	}
	if 3 < uint32(f) {
		goto H
	}
	if f == 0 {
		as = p
		at = aM
		goto f
	}
	lE = int64(*(*uint8)(unsafe.Add(a, uint32(o+f+-1))))
	lF = int64(*(*uint8)(unsafe.Add(a, uint32(o+int32(uint32(f)>>1)))))
	lG = int64(*(*uint8)(unsafe.Add(a, uint32(o))))
	as = p ^ lG
	at = lE<<8 | lF ^ aM
f:
	bl = 32
	eO = int64(uint64(as) >> (uint(bl) % 64))
	eP = int64(uint64(at) >> (uint(bl) % 64))
	eQ = 4294967295
	eR = as & eQ
	eS = at & eQ
	bm = eO*eP ^ eR*eS ^ base.I64_rotl(eO*eS^eR*eP, bl)
	goto q
o:
	k0 = *(*int64)(unsafe.Add(a, uint32(L)+uint32(_consts[44])))
	cw = k0 + p
	k1 = *(*int64)(unsafe.Add(a, uint32(L)+uint32(_consts[45])))
	cx = k1 + p
	if uint32(f) <= 256 {
		bC = o
		bD = f
		dk = p
		dl = bk
		dm = cw
		dn = cx
		goto I
	}
	k2 = *(*int64)(unsafe.Add(a, uint32(L)+uint32(_consts[46])))
	k3 = *(*int64)(unsafe.Add(a, uint32(L)+uint32(_consts[47])))
	W = *(*int64)(unsafe.Add(a, uint32(L)+uint32(_consts[38])))
	h = o
	bA = f
	cy = p
	cz = bk
	cA = cw
	cB = cx
	cC = k2 + p
	cD = k3 + p
J:
	k4 = *(*int64)(unsafe.Add(a, uint32(h+88)))
	cE = k4 ^ W
	c = 32
	cF = int64(uint64(cE) >> (uint(c) % 64))
	k5 = *(*int64)(unsafe.Add(a, uint32(h+40)))
	cG = k5 ^ cC
	cH = int64(uint64(cG) >> (uint(c) % 64))
	q = 4294967295
	cI = cE & q
	cJ = cG & q
	cK = cF*cH ^ cI*cJ ^ base.I64_rotl(cI*cH^cF*cJ, c)
	k6 = *(*int64)(unsafe.Add(a, uint32(h+80)))
	cL = k6 ^ W
	cM = int64(uint64(cL) >> (uint(c) % 64))
	k7 = *(*int64)(unsafe.Add(a, uint32(h+32)))
	cN = k7 ^ cD
	cO = int64(uint64(cN) >> (uint(c) % 64))
	cP = cL & q
	cQ = cN & q
	cR = cM*cO ^ cP*cQ ^ base.I64_rotl(cP*cO^cM*cQ, c)
	k8 = *(*int64)(unsafe.Add(a, uint32(h+72)))
	cS = k8 ^ W
	cT = int64(uint64(cS) >> (uint(c) % 64))
	k9 = *(*int64)(unsafe.Add(a, uint32(h+24)))
	cU = k9 ^ cA
	cV = int64(uint64(cU) >> (uint(c) % 64))
	cW = cS & q
	cX = cU & q
	cY = cT*cV ^ cW*cX ^ base.I64_rotl(cW*cV^cT*cX, c)
	la = *(*int64)(unsafe.Add(a, uint32(h+64)))
	cZ = la ^ W
	c0 = int64(uint64(cZ) >> (uint(c) % 64))
	lb = *(*int64)(unsafe.Add(a, uint32(h+16)))
	c1 = lb ^ cB
	c2 = int64(uint64(c1) >> (uint(c) % 64))
	c3 = cZ & q
	c4 = c1 & q
	c5 = c0*c2 ^ c3*c4 ^ base.I64_rotl(c3*c2^c0*c4, c)
	lc = *(*int64)(unsafe.Add(a, uint32(h+56)))
	c6 = lc ^ W
	c7 = int64(uint64(c6) >> (uint(c) % 64))
	ld = *(*int64)(unsafe.Add(a, uint32(h+8)))
	c8 = ld ^ cz
	c9 = int64(uint64(c8) >> (uint(c) % 64))
	da = c6 & q
	db = c8 & q
	dc = c7*c9 ^ da*db ^ base.I64_rotl(da*c9^c7*db, c)
	le = *(*int64)(unsafe.Add(a, uint32(h+48)))
	dd = W ^ le
	de = int64(uint64(dd) >> (uint(c) % 64))
	lf = *(*int64)(unsafe.Add(a, uint32(h)))
	df = lf ^ cy
	dg = int64(uint64(df) >> (uint(c) % 64))
	dh = dd & q
	di = df & q
	dj = de*dg ^ dh*di ^ base.I64_rotl(dh*dg^de*di, c)
	bB = h + 96
	a5 = bA + -96
	if 256 < uint32(a5) {
		h = bB
		bA = a5
		cy = dj
		cz = dc
		cA = cY
		cB = c5
		cC = cK
		cD = cR
		goto J
	}
	bC = bB
	bD = a5
	dk = cR ^ dj
	dl = cK ^ dc
	dm = cY
	dn = c5
I:
	ar = *(*int64)(unsafe.Add(a, uint32(L)+uint32(_consts[38])))
	z = bC
	bE = bD
	do = dk
	dp = dl
	dq = dm
	dr = dn
K:
	lg = *(*int64)(unsafe.Add(a, uint32(z+56)))
	ds = lg ^ ar
	r = 32
	dt = int64(uint64(ds) >> (uint(r) % 64))
	lh = *(*int64)(unsafe.Add(a, uint32(z+24)))
	du = lh ^ dq
	dv = int64(uint64(du) >> (uint(r) % 64))
	S = 4294967295
	dw = ds & S
	dx = du & S
	dy = dt*dv ^ dw*dx ^ base.I64_rotl(dw*dv^dt*dx, r)
	li = *(*int64)(unsafe.Add(a, uint32(z+48)))
	dz = li ^ ar
	dA = int64(uint64(dz) >> (uint(r) % 64))
	lj = *(*int64)(unsafe.Add(a, uint32(z+16)))
	dB = lj ^ dr
	dC = int64(uint64(dB) >> (uint(r) % 64))
	dD = dz & S
	dE = dB & S
	dF = dA*dC ^ dD*dE ^ base.I64_rotl(dD*dC^dA*dE, r)
	lk = *(*int64)(unsafe.Add(a, uint32(z+40)))
	dG = lk ^ ar
	dH = int64(uint64(dG) >> (uint(r) % 64))
	ll = *(*int64)(unsafe.Add(a, uint32(z+8)))
	dI = ll ^ dp
	dJ = int64(uint64(dI) >> (uint(r) % 64))
	dK = dG & S
	dL = dI & S
	dM = dH*dJ ^ dK*dL ^ base.I64_rotl(dK*dJ^dH*dL, r)
	lm = *(*int64)(unsafe.Add(a, uint32(z+32)))
	dN = ar ^ lm
	dO = int64(uint64(dN) >> (uint(r) % 64))
	ln = *(*int64)(unsafe.Add(a, uint32(z)))
	dP = ln ^ do
	dQ = int64(uint64(dP) >> (uint(r) % 64))
	dR = dN & S
	dS = dP & S
	dT = dO*dQ ^ dR*dS ^ base.I64_rotl(dR*dQ^dO*dS, r)
	bF = z + 64
	a6 = bE + -64
	if 128 < uint32(a6) {
		z = bF
		bE = a6
		do = dT
		dp = dM
		dq = dy
		dr = dF
		goto K
	}
	A = bF
	al = a6
	dU = dF ^ dT
	dV = dy ^ dM
	I = ar
	goto p
H:
	lJ = int64(*(*uint32)(unsafe.Add(a, uint32(o))))
	lK = int64(*(*uint32)(unsafe.Add(a, uint32(o+f+-4))))
	as = p ^ lJ
	at = aM ^ lK
	goto f
G:
	lH = *(*int64)(unsafe.Add(a, uint32(o)))
	lI = *(*int64)(unsafe.Add(a, uint32(o+f+-8)))
	as = lH ^ p
	at = lI ^ aM
	goto f
v:
	B = *(*int32)(unsafe.Add(a, uint32(bJ+-4)))
	km = *(*int32)(unsafe.Add(a, uint32(B)+28))
	bM = *(*int32)(unsafe.Add(a, uint32(B)+32))
	*(*int32)(unsafe.Add(a, uint32(km)+32)) = bM
	kn = *(*int32)(unsafe.Add(a, uint32(B)+28))
	*(*int32)(unsafe.Add(a, uint32(bM)+28)) = kn
	ko = m.G1
	a9 = *(*int32)(unsafe.Add(a, uint32(ko)+uint32(_consts[42])))
	kp = *(*int32)(unsafe.Add(a, uint32(a9)+32))
	*(*int32)(unsafe.Add(a, uint32(B)+28)) = a9
	*(*int32)(unsafe.Add(a, uint32(B)+32)) = kp
	*(*int32)(unsafe.Add(a, uint32(a9)+32)) = B
	kq = *(*int32)(unsafe.Add(a, uint32(B)+32))
	*(*int32)(unsafe.Add(a, uint32(kq)+28)) = B
	Fn1410(m, l1)
	a = m.M
	kr = *(*int32)(unsafe.Add(a, uint32(l0)))
	if kr == 0 {
		bj = B
		goto d
	}
	m.Env.Free(m, o)
	a = m.M
	bj = B
	goto d
a:
	bv = 32
	jZ = int64(uint64(ay) >> (uint(bv) % 64))
	j0 = int64(uint64(az) >> (uint(bv) % 64))
	j1 = 4294967295
	j2 = ay & j1
	j3 = az & j1
	bw = jZ*j0 ^ j2*j3 ^ base.I64_rotl(jZ*j3^j2*j0, bv)
	goto B
L:
	nB = int64(*(*uint32)(unsafe.Add(a, uint32(E))))
	nC = int64(*(*uint32)(unsafe.Add(a, uint32(E+l+-4))))
	ay = v ^ nB
	az = a2 ^ nC
	goto a
M:
	nz = *(*int64)(unsafe.Add(a, uint32(E)))
	nA = *(*int64)(unsafe.Add(a, uint32(E+l+-8)))
	ay = nz ^ v
	az = nA ^ a2
	goto a
N:
	kM = m.G1
	kN = m.G1
	Fn296(m, kN+76355, 43, kM+495908)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	bc = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[39])))
	hr = *(*int64)(unsafe.Add(a, uint32(bc)+uint32(_consts[38])))
	bs = 32
	hs = int64(uint64(hr) >> (uint(bs) % 64))
	ht = int64(uint64(br) >> (uint(bs) % 64))
	hu = 4294967295
	hv = hr & hu
	hw = br&hu ^ 255
	hx = hs*ht ^ hv*hw ^ int64(uint64(hv*ht^hs*hw)>>(uint(bs)%64))
	aC = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[40])))
	aD = aB & base.I32_wrap_i64(hx)
	bV = 0
O:
	bt = *(*int64)(unsafe.Add(a, uint32(aC+aD)))
	hy = bt ^ int64(uint64(hx)>>25)&127*72340172838076673
	hz = (hy ^ -1) & (hy + -72340172838076673) & -9187201950435737472
	if hz == 0 {
		goto P
	}
	aV = hz
Q:
	bW = 3
	bd = (int32(uint32(base.I32_wrap_i64(base.I64_ctz(aV)))>>(uint(bW)%32)) + aD) & aB
	bX = aC - bd<<(uint(bW)%32)
	bY = *(*int32)(unsafe.Add(a, uint32(bX+-8)))
	ky = *(*int32)(unsafe.Add(a, uint32(bY+8)))
	if g != ky {
		goto R
	}
	kz = *(*int32)(unsafe.Add(a, uint32(bY+4)))
	kA = m.Env.Memcmp(m, y, kz, g)
	a = m.M
	if kA == 0 {
		goto S
	}
R:
	hA = (aV + -1) & aV
	if base.B2i32(hA == 0) == 0 {
		aV = hA
		goto Q
	}
P:
	if base.B2i32(bt&(bt<<1)&-9187201950435737472 == 0) == 0 {
		goto N
	}
	bZ = bV + 8
	aD = (aD + bZ) & aB
	bV = bZ
	goto O
b:
	bq = 32
	hm = int64(uint64(av) >> (uint(bq) % 64))
	hn = int64(uint64(aw) >> (uint(bq) % 64))
	ho = 4294967295
	hp = av & ho
	hq = aw & ho
	br = hm*hn ^ hp*hq ^ base.I64_rotl(hm*hq^hp*hn, bq)
	goto l
T:
	mF = int64(*(*uint32)(unsafe.Add(a, uint32(y))))
	mG = int64(*(*uint32)(unsafe.Add(a, uint32(y+g+-4))))
	av = s ^ mF
	aw = aU ^ mG
	goto b
U:
	mD = *(*int64)(unsafe.Add(a, uint32(y)))
	mE = *(*int64)(unsafe.Add(a, uint32(y+g+-8)))
	av = mD ^ s
	aw = mE ^ aU
	goto b
x:
	Fn2748(m, 36, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
w:
	bN = m.G1
	lR = *(*int64)(unsafe.Add(a, uint32(bN)+uint32(_consts[36])))
	kw = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[48])))
	bO = *(*int32)(unsafe.Add(a, uint32(kw)+28))
	g = *(*int32)(unsafe.Add(a, uint32(bO+24)))
	s = base.I64_rotr(lR, base.I64_extend_i32_u(g))
	y = *(*int32)(unsafe.Add(a, uint32(bO+20)))
	if uint32(g) < 17 {
		goto V
	}
	O = m.G1
	lS = *(*int64)(unsafe.Add(a, uint32(O)+uint32(_consts[37])))
	bp = lS + s
	if 128 < uint32(g) {
		goto W
	}
	lT = *(*int64)(unsafe.Add(a, uint32(O)+uint32(_consts[38])))
	D = y
	am = g
	gs = s
	gt = bp
	J = lT
X:
	P = D + am
	mk = *(*int64)(unsafe.Add(a, uint32(P+-8)))
	gu = mk ^ J
	ac = 32
	gv = int64(uint64(gu) >> (uint(ac) % 64))
	ml = *(*int64)(unsafe.Add(a, uint32(D)+8))
	gw = ml ^ gt
	gx = int64(uint64(gw) >> (uint(ac) % 64))
	aO = 4294967295
	gy = gu & aO
	gz = gw & aO
	gA = gv*gx ^ gy*gz ^ base.I64_rotl(gy*gx^gv*gz, ac)
	mm = *(*int64)(unsafe.Add(a, uint32(P+-16)))
	gB = J ^ mm
	gC = int64(uint64(gB) >> (uint(ac) % 64))
	mn = *(*int64)(unsafe.Add(a, uint32(D)))
	gD = mn ^ gs
	gE = int64(uint64(gD) >> (uint(ac) % 64))
	gF = gB & aO
	gG = gD & aO
	gH = gC*gE ^ gF*gG ^ base.I64_rotl(gF*gE^gC*gG, ac)
	if uint32(am) <= 31 {
		aS = gH
		aT = gA
		goto g
	}
	mo = *(*int64)(unsafe.Add(a, uint32(P+-24)))
	gI = mo ^ J
	ad = 32
	gJ = int64(uint64(gI) >> (uint(ad) % 64))
	mp = *(*int64)(unsafe.Add(a, uint32(D)+24))
	gK = mp ^ gA
	gL = int64(uint64(gK) >> (uint(ad) % 64))
	aP = 4294967295
	gM = gI & aP
	gN = gK & aP
	gO = gJ*gL ^ gM*gN ^ base.I64_rotl(gM*gL^gJ*gN, ad)
	mq = *(*int64)(unsafe.Add(a, uint32(P+-32)))
	gP = mq ^ J
	gQ = int64(uint64(gP) >> (uint(ad) % 64))
	mr = *(*int64)(unsafe.Add(a, uint32(D)+16))
	gR = mr ^ gH
	gS = int64(uint64(gR) >> (uint(ad) % 64))
	gT = gP & aP
	gU = gR & aP
	gV = gQ*gS ^ gT*gU ^ base.I64_rotl(gT*gS^gQ*gU, ad)
	if uint32(am) < 64 {
		aS = gV
		aT = gO
		goto g
	}
	ms = *(*int64)(unsafe.Add(a, uint32(P+-40)))
	gW = ms ^ J
	ae = 32
	gX = int64(uint64(gW) >> (uint(ae) % 64))
	mt = *(*int64)(unsafe.Add(a, uint32(D)+40))
	gY = mt ^ gO
	gZ = int64(uint64(gY) >> (uint(ae) % 64))
	aQ = 4294967295
	g0 = gW & aQ
	g1 = gY & aQ
	g2 = gX*gZ ^ g0*g1 ^ base.I64_rotl(g0*gZ^gX*g1, ae)
	mu = *(*int64)(unsafe.Add(a, uint32(P+-48)))
	g3 = mu ^ J
	g4 = int64(uint64(g3) >> (uint(ae) % 64))
	mv = *(*int64)(unsafe.Add(a, uint32(D)+32))
	g5 = mv ^ gV
	g6 = int64(uint64(g5) >> (uint(ae) % 64))
	g7 = g3 & aQ
	g8 = g5 & aQ
	g9 = g4*g6 ^ g7*g8 ^ base.I64_rotl(g7*g6^g4*g8, ae)
	if uint32(am) < 96 {
		aS = g9
		aT = g2
		goto g
	}
	mw = *(*int64)(unsafe.Add(a, uint32(P+-56)))
	ha = mw ^ J
	af = 32
	hb = int64(uint64(ha) >> (uint(af) % 64))
	mx = *(*int64)(unsafe.Add(a, uint32(D)+56))
	hc = mx ^ g2
	hd = int64(uint64(hc) >> (uint(af) % 64))
	aR = 4294967295
	he = ha & aR
	hf = hc & aR
	my = *(*int64)(unsafe.Add(a, uint32(P+-64)))
	hg = my ^ J
	hh = int64(uint64(hg) >> (uint(af) % 64))
	mz = *(*int64)(unsafe.Add(a, uint32(D)+48))
	hi = mz ^ g9
	hj = int64(uint64(hi) >> (uint(af) % 64))
	hk = hg & aR
	hl = hi & aR
	aS = hh*hj ^ hk*hl ^ base.I64_rotl(hk*hj^hh*hl, af)
	aT = hb*hd ^ he*hf ^ base.I64_rotl(he*hd^hb*hf, af)
g:
	br = aS ^ aT
	goto l
V:
	kx = m.G1
	aU = *(*int64)(unsafe.Add(a, uint32(kx)+uint32(_consts[37])))
	if 7 < uint32(g) {
		goto U
	}
	if 3 < uint32(g) {
		goto T
	}
	if g == 0 {
		av = s
		aw = aU
		goto b
	}
	mA = int64(*(*uint8)(unsafe.Add(a, uint32(y+g+-1))))
	mB = int64(*(*uint8)(unsafe.Add(a, uint32(y+int32(uint32(g)>>1)))))
	mC = int64(*(*uint8)(unsafe.Add(a, uint32(y))))
	av = s ^ mC
	aw = mA<<8 | mB ^ aU
	goto b
W:
	lU = *(*int64)(unsafe.Add(a, uint32(O)+uint32(_consts[44])))
	e3 = lU + s
	lV = *(*int64)(unsafe.Add(a, uint32(O)+uint32(_consts[45])))
	e4 = lV + s
	if uint32(g) <= 256 {
		bR = y
		bS = g
		fR = s
		fS = bp
		fT = e3
		fU = e4
		goto Y
	}
	lW = *(*int64)(unsafe.Add(a, uint32(O)+uint32(_consts[46])))
	lX = *(*int64)(unsafe.Add(a, uint32(O)+uint32(_consts[47])))
	ab = *(*int64)(unsafe.Add(a, uint32(O)+uint32(_consts[38])))
	i = y
	bP = g
	e5 = s
	e6 = bp
	e7 = e3
	e8 = e4
	e9 = lW + s
	fa = lX + s
Z:
	lY = *(*int64)(unsafe.Add(a, uint32(i+88)))
	fb = lY ^ ab
	d = 32
	fc = int64(uint64(fb) >> (uint(d) % 64))
	lZ = *(*int64)(unsafe.Add(a, uint32(i+40)))
	fd = lZ ^ e9
	fe = int64(uint64(fd) >> (uint(d) % 64))
	t = 4294967295
	ff = fb & t
	fg = fd & t
	fh = fc*fe ^ ff*fg ^ base.I64_rotl(ff*fe^fc*fg, d)
	l2 = *(*int64)(unsafe.Add(a, uint32(i+80)))
	fi = l2 ^ ab
	fj = int64(uint64(fi) >> (uint(d) % 64))
	l3 = *(*int64)(unsafe.Add(a, uint32(i+32)))
	fk = l3 ^ fa
	fl = int64(uint64(fk) >> (uint(d) % 64))
	fm = fi & t
	fn = fk & t
	fo = fj*fl ^ fm*fn ^ base.I64_rotl(fm*fl^fj*fn, d)
	l4 = *(*int64)(unsafe.Add(a, uint32(i+72)))
	fp = l4 ^ ab
	fq = int64(uint64(fp) >> (uint(d) % 64))
	l5 = *(*int64)(unsafe.Add(a, uint32(i+24)))
	fr = l5 ^ e7
	fs = int64(uint64(fr) >> (uint(d) % 64))
	ft = fp & t
	fu = fr & t
	fv = fq*fs ^ ft*fu ^ base.I64_rotl(ft*fs^fq*fu, d)
	l6 = *(*int64)(unsafe.Add(a, uint32(i+64)))
	fw = l6 ^ ab
	fx = int64(uint64(fw) >> (uint(d) % 64))
	l7 = *(*int64)(unsafe.Add(a, uint32(i+16)))
	fy = l7 ^ e8
	fz = int64(uint64(fy) >> (uint(d) % 64))
	fA = fw & t
	fB = fy & t
	fC = fx*fz ^ fA*fB ^ base.I64_rotl(fA*fz^fx*fB, d)
	l8 = *(*int64)(unsafe.Add(a, uint32(i+56)))
	fD = l8 ^ ab
	fE = int64(uint64(fD) >> (uint(d) % 64))
	l9 = *(*int64)(unsafe.Add(a, uint32(i+8)))
	fF = l9 ^ e6
	fG = int64(uint64(fF) >> (uint(d) % 64))
	fH = fD & t
	fI = fF & t
	fJ = fE*fG ^ fH*fI ^ base.I64_rotl(fH*fG^fE*fI, d)
	ma = *(*int64)(unsafe.Add(a, uint32(i+48)))
	fK = ab ^ ma
	fL = int64(uint64(fK) >> (uint(d) % 64))
	mb = *(*int64)(unsafe.Add(a, uint32(i)))
	fM = mb ^ e5
	fN = int64(uint64(fM) >> (uint(d) % 64))
	fO = fK & t
	fP = fM & t
	fQ = fL*fN ^ fO*fP ^ base.I64_rotl(fO*fN^fL*fP, d)
	bQ = i + 96
	ba = bP + -96
	if 256 < uint32(ba) {
		i = bQ
		bP = ba
		e5 = fQ
		e6 = fJ
		e7 = fv
		e8 = fC
		e9 = fh
		fa = fo
		goto Z
	}
	bR = bQ
	bS = ba
	fR = fo ^ fQ
	fS = fh ^ fJ
	fT = fv
	fU = fC
Y:
	au = *(*int64)(unsafe.Add(a, uint32(O)+uint32(_consts[38])))
	C = bR
	bT = bS
	fV = fR
	fW = fS
	fX = fT
	fY = fU
aa:
	mc = *(*int64)(unsafe.Add(a, uint32(C+56)))
	fZ = mc ^ au
	u = 32
	f0 = int64(uint64(fZ) >> (uint(u) % 64))
	md = *(*int64)(unsafe.Add(a, uint32(C+24)))
	f1 = md ^ fX
	f2 = int64(uint64(f1) >> (uint(u) % 64))
	T = 4294967295
	f3 = fZ & T
	f4 = f1 & T
	f5 = f0*f2 ^ f3*f4 ^ base.I64_rotl(f3*f2^f0*f4, u)
	me = *(*int64)(unsafe.Add(a, uint32(C+48)))
	f6 = me ^ au
	f7 = int64(uint64(f6) >> (uint(u) % 64))
	mf = *(*int64)(unsafe.Add(a, uint32(C+16)))
	f8 = mf ^ fY
	f9 = int64(uint64(f8) >> (uint(u) % 64))
	ga = f6 & T
	gb = f8 & T
	gc = f7*f9 ^ ga*gb ^ base.I64_rotl(ga*f9^f7*gb, u)
	mg = *(*int64)(unsafe.Add(a, uint32(C+40)))
	gd = mg ^ au
	ge = int64(uint64(gd) >> (uint(u) % 64))
	mh = *(*int64)(unsafe.Add(a, uint32(C+8)))
	gf = mh ^ fW
	gg = int64(uint64(gf) >> (uint(u) % 64))
	gh = gd & T
	gi = gf & T
	gj = ge*gg ^ gh*gi ^ base.I64_rotl(gh*gg^ge*gi, u)
	mi = *(*int64)(unsafe.Add(a, uint32(C+32)))
	gk = au ^ mi
	gl = int64(uint64(gk) >> (uint(u) % 64))
	mj = *(*int64)(unsafe.Add(a, uint32(C)))
	gm = mj ^ fV
	gn = int64(uint64(gm) >> (uint(u) % 64))
	gp = gk & T
	gq = gm & T
	gr = gl*gn ^ gp*gq ^ base.I64_rotl(gp*gn^gl*gq, u)
	bU = C + 64
	bb = bT + -64
	if 128 < uint32(bb) {
		C = bU
		bT = bb
		fV = gr
		fW = gj
		fX = f5
		fY = gc
		goto aa
	}
	D = bU
	am = bb
	gs = gc ^ gr
	gt = f5 ^ gj
	J = au
	goto X
S:
	b0 = aC + bd
	hB = *(*int64)(unsafe.Add(a, uint32(b0)))
	hC = 1
	hD = -9187201950435737472
	b1 = 3
	b2 = aC + (bd+-8)&aB
	hE = *(*int64)(unsafe.Add(a, uint32(b2)))
	if 7 < uint32(int32(uint32(base.I32_wrap_i64(base.I64_ctz(hB&(hB<<(uint(hC)%64))&hD)))>>(uint(b1)%32))+int32(uint32(base.I32_wrap_i64(base.I64_clz(hE&(hE<<(uint(hC)%64))&hD)))>>(uint(b1)%32))) {
		be = 128
		goto ab
	}
	b3 = m.G1
	kB = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[43]))) = kB + 1
	be = 255
ab:
	*(*uint8)(unsafe.Add(a, uint32(b0))) = uint8(be)
	*(*uint8)(unsafe.Add(a, uint32(b2+8))) = uint8(be)
	kC = m.G1
	*(*int32)(unsafe.Add(a, uint32(kC)+uint32(_consts[35]))) = a4 + -1
	j = *(*int32)(unsafe.Add(a, uint32(bX+-4)))
	mH = *(*int64)(unsafe.Add(a, uint32(j)+8))
	mI = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = mI
	kD = *(*int32)(unsafe.Add(a, uint32(j)+24))
	kE = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = kE
	mJ = *(*int64)(unsafe.Add(a, uint32(j)+16))
	mK = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = mK
	mL = *(*int64)(unsafe.Add(a, uint32(j)))
	mM = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(j))) = mM
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = mJ
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = kD
	*(*int64)(unsafe.Add(a, uint32(b)+44)) = mL
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = mH
	kF = *(*int32)(unsafe.Add(a, uint32(j)+28))
	b4 = *(*int32)(unsafe.Add(a, uint32(j)+32))
	*(*int32)(unsafe.Add(a, uint32(kF)+32)) = b4
	kG = *(*int32)(unsafe.Add(a, uint32(j)+28))
	*(*int32)(unsafe.Add(a, uint32(b4)+28)) = kG
	kH = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = kH
	mN = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = mN
	mO = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = mO
	mP = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b))) = mP
	kI = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	switch kI + 1 {
	case 0:
		k = j
		goto i
	case 1:
		goto ac
	default:
	}
	kJ = *(*int32)(unsafe.Add(a, uint32(b)+4))
	m.Env.Free(m, kJ)
	a = m.M
ac:
	Fn1410(m, b+12)
	a = m.M
	k = j
	goto i
y:
	kL = m.G1
	a2 = *(*int64)(unsafe.Add(a, uint32(kL)+uint32(_consts[37])))
	if 7 < uint32(l) {
		goto M
	}
	if 3 < uint32(l) {
		goto L
	}
	if l == 0 {
		ay = v
		az = a2
		goto a
	}
	nw = int64(*(*uint8)(unsafe.Add(a, uint32(E+l+-1))))
	nx = int64(*(*uint8)(unsafe.Add(a, uint32(E+int32(uint32(l)>>1)))))
	ny = int64(*(*uint8)(unsafe.Add(a, uint32(E))))
	ay = v ^ ny
	az = nw<<8 | nx ^ a2
	goto a
z:
	mS = *(*int64)(unsafe.Add(a, uint32(Q)+uint32(_consts[44])))
	hG = mS + v
	mT = *(*int64)(unsafe.Add(a, uint32(Q)+uint32(_consts[45])))
	hH = mT + v
	if uint32(l) <= 256 {
		b9 = E
		ca = l
		iv = v
		iw = bu
		ix = hG
		iy = hH
		goto ad
	}
	mU = *(*int64)(unsafe.Add(a, uint32(Q)+uint32(_consts[46])))
	mV = *(*int64)(unsafe.Add(a, uint32(Q)+uint32(_consts[47])))
	ag = *(*int64)(unsafe.Add(a, uint32(Q)+uint32(_consts[38])))
	n = E
	b7 = l
	hI = v
	hJ = bu
	hK = hG
	hL = hH
	hM = mU + v
	hN = mV + v
ae:
	mW = *(*int64)(unsafe.Add(a, uint32(n+88)))
	hO = mW ^ ag
	e = 32
	hP = int64(uint64(hO) >> (uint(e) % 64))
	mX = *(*int64)(unsafe.Add(a, uint32(n+40)))
	hQ = mX ^ hM
	hR = int64(uint64(hQ) >> (uint(e) % 64))
	w = 4294967295
	hS = hO & w
	hT = hQ & w
	hU = hP*hR ^ hS*hT ^ base.I64_rotl(hS*hR^hP*hT, e)
	mY = *(*int64)(unsafe.Add(a, uint32(n+80)))
	hV = mY ^ ag
	hW = int64(uint64(hV) >> (uint(e) % 64))
	mZ = *(*int64)(unsafe.Add(a, uint32(n+32)))
	hX = mZ ^ hN
	hY = int64(uint64(hX) >> (uint(e) % 64))
	hZ = hV & w
	h0 = hX & w
	h1 = hW*hY ^ hZ*h0 ^ base.I64_rotl(hZ*hY^hW*h0, e)
	m0 = *(*int64)(unsafe.Add(a, uint32(n+72)))
	h2 = m0 ^ ag
	h3 = int64(uint64(h2) >> (uint(e) % 64))
	m1 = *(*int64)(unsafe.Add(a, uint32(n+24)))
	h4 = m1 ^ hK
	h5 = int64(uint64(h4) >> (uint(e) % 64))
	h6 = h2 & w
	h7 = h4 & w
	h8 = h3*h5 ^ h6*h7 ^ base.I64_rotl(h6*h5^h3*h7, e)
	m2 = *(*int64)(unsafe.Add(a, uint32(n+64)))
	h9 = m2 ^ ag
	ia = int64(uint64(h9) >> (uint(e) % 64))
	m3 = *(*int64)(unsafe.Add(a, uint32(n+16)))
	ib = m3 ^ hL
	ic = int64(uint64(ib) >> (uint(e) % 64))
	id = h9 & w
	ie = ib & w
	ig = ia*ic ^ id*ie ^ base.I64_rotl(id*ic^ia*ie, e)
	m4 = *(*int64)(unsafe.Add(a, uint32(n+56)))
	ih = m4 ^ ag
	ii = int64(uint64(ih) >> (uint(e) % 64))
	m5 = *(*int64)(unsafe.Add(a, uint32(n+8)))
	ij = m5 ^ hJ
	ik = int64(uint64(ij) >> (uint(e) % 64))
	il = ih & w
	im = ij & w
	in = ii*ik ^ il*im ^ base.I64_rotl(il*ik^ii*im, e)
	m6 = *(*int64)(unsafe.Add(a, uint32(n+48)))
	io = ag ^ m6
	ip = int64(uint64(io) >> (uint(e) % 64))
	m7 = *(*int64)(unsafe.Add(a, uint32(n)))
	iq = m7 ^ hI
	ir = int64(uint64(iq) >> (uint(e) % 64))
	is = io & w
	it = iq & w
	iu = ip*ir ^ is*it ^ base.I64_rotl(is*ir^ip*it, e)
	b8 = n + 96
	bg = b7 + -96
	if 256 < uint32(bg) {
		n = b8
		b7 = bg
		hI = iu
		hJ = in
		hK = h8
		hL = ig
		hM = hU
		hN = h1
		goto ae
	}
	b9 = b8
	ca = bg
	iv = h1 ^ iu
	iw = hU ^ in
	ix = h8
	iy = ig
ad:
	ax = *(*int64)(unsafe.Add(a, uint32(Q)+uint32(_consts[38])))
	F = b9
	cb = ca
	iz = iv
	iA = iw
	iB = ix
	iC = iy
af:
	m8 = *(*int64)(unsafe.Add(a, uint32(F+56)))
	iD = m8 ^ ax
	x = 32
	iE = int64(uint64(iD) >> (uint(x) % 64))
	m9 = *(*int64)(unsafe.Add(a, uint32(F+24)))
	iF = m9 ^ iB
	iG = int64(uint64(iF) >> (uint(x) % 64))
	U = 4294967295
	iH = iD & U
	iI = iF & U
	iJ = iE*iG ^ iH*iI ^ base.I64_rotl(iH*iG^iE*iI, x)
	na = *(*int64)(unsafe.Add(a, uint32(F+48)))
	iK = na ^ ax
	iL = int64(uint64(iK) >> (uint(x) % 64))
	nb = *(*int64)(unsafe.Add(a, uint32(F+16)))
	iM = nb ^ iC
	iN = int64(uint64(iM) >> (uint(x) % 64))
	iO = iK & U
	iP = iM & U
	iQ = iL*iN ^ iO*iP ^ base.I64_rotl(iO*iN^iL*iP, x)
	nc = *(*int64)(unsafe.Add(a, uint32(F+40)))
	iR = nc ^ ax
	iS = int64(uint64(iR) >> (uint(x) % 64))
	nd = *(*int64)(unsafe.Add(a, uint32(F+8)))
	iT = nd ^ iA
	iU = int64(uint64(iT) >> (uint(x) % 64))
	iV = iR & U
	iW = iT & U
	iX = iS*iU ^ iV*iW ^ base.I64_rotl(iV*iU^iS*iW, x)
	ne = *(*int64)(unsafe.Add(a, uint32(F+32)))
	iY = ax ^ ne
	iZ = int64(uint64(iY) >> (uint(x) % 64))
	nf = *(*int64)(unsafe.Add(a, uint32(F)))
	i0 = nf ^ iz
	i1 = int64(uint64(i0) >> (uint(x) % 64))
	i2 = iY & U
	i3 = i0 & U
	i4 = iZ*i1 ^ i2*i3 ^ base.I64_rotl(i2*i1^iZ*i3, x)
	cc = F + 64
	bh = cb + -64
	if 128 < uint32(bh) {
		F = cc
		cb = bh
		iz = i4
		iA = iX
		iB = iJ
		iC = iQ
		goto af
	}
	G = cc
	an = bh
	i5 = iQ ^ i4
	i6 = iJ ^ iX
	K = ax
	goto A
m:
	cv = ch + 8
	bi = ct
	ap = (cv + ap) & ao
	cg = cu
	ch = cv
	goto D
ag:
	ct = bi
	cu = 0
	goto m
j:
	bz = by & -9187201950435737472
	if cg == 1 {
		aE = bi
		goto ah
	}
	if bz == 0 {
		goto ag
	}
	aE = (int32(uint32(base.I32_wrap_i64(base.I64_ctz(bz)))>>3) + ap) & ao
ah:
	if bz&(by<<1) != 0 {
		goto ai
	}
	ct = aE
	cu = 1
	goto m
k:
	ke = (a3 + -1) & a3
	if base.B2i32(ke == 0) == 0 {
		a3 = ke
		goto E
	}
	goto j
ai:
	cm = int32(*(*int8)(unsafe.Add(a, uint32(H+aE))))
	if cm < 0 {
		aq = aE
		co = cm
		goto aj
	}
	nD = *(*int64)(unsafe.Add(a, uint32(H)))
	cn = int32(uint32(base.I32_wrap_i64(base.I64_ctz(nD&-9187201950435737472))) >> 3)
	kU = int32(*(*uint8)(unsafe.Add(a, uint32(H+cn))))
	aq = cn
	co = kU
aj:
	cp = base.I32_wrap_i64(kb) & 127
	*(*uint8)(unsafe.Add(a, uint32(H+aq))) = uint8(cp)
	cq = -8
	*(*uint8)(unsafe.Add(a, uint32(H+(aq+cq)&ao+8))) = uint8(cp)
	aF = m.G1
	kV = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[43])))
	cr = 1
	*(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[43]))) = kV - co&cr
	kW = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[35]))) = kW + cr
	*(*int32)(unsafe.Add(a, uint32(H-aq<<3+cq))) = k + 16
	cs = 0 - aq
	goto F
}
func Fn1814(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var aN, b, c, r, aO, aP, k, x, s, A, aQ, aR, aS, t, aT, aU int32
	var aV, aW, aX, u, B, aY, C, d, aZ, a0, j, y, D, a1, a2, a3 int32
	var a4, a5, a6, E, F, G, H, a7, a8, e, I, z, l, a9, f, J int32
	var K, n, g, L, N, o, ba, O, P, bb, bc, bd, be, bf, v, Q int32
	var R, S, bg, w, T, U, V, W, bh, bi, X, bj, bk, bl, Y, Z int32
	var bm, bn, bo, h, aa, ab, p, ac, ad, ae, bp, bq, br, bs, i, af int32
	var ag, q int32
	var bt, bu, bv, bw, bx, by, bz, bA, ah, bB, bC, bD, bE, bF, bG, bH int64
	var ai, aj, ak, al, am, bI, an, ao, ap, aq, ar, bJ, as, at, au, av int64
	var aw, bK, bL, bM, bN, bO, ax, ay, az, aA, bP, bQ, bR, bS, bT, bU int64
	var aB, aC, aD, aE, aF, bV, bW, bX, bY, aG, bZ, b0, b1, b2, b3, b4 int64
	var b5, b6, b7, b8, b9, aH, aI, aJ, aK, aL int64
	var aM, ca float64
	aN = m.G0
	b = aN - 160
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	r = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aO = m.G30
	if r == aO {
		goto l
	}
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(r)+87)))
	if aP&1 != 0 {
		goto m
	}
	if l2 != 0 {
		goto e
	}
	k = m.G1
	bt = *(*int64)(unsafe.Add(a, uint32(k)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(k)+uint32(_consts[50])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(k)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(k)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(k)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bx
	Fn1798(m, b+64, c, b+104)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(b)+72))
	s = *(*int32)(unsafe.Add(a, uint32(b)+68))
	A = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if A == -1 {
		goto n
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+100))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = aQ
	by = *(*int64)(unsafe.Add(a, uint32(b)+92))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+84))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+76))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = bA
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(l0))) = A
b:
	m.G0 = b + 160
	return
o:
	Fn2748(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	i = m.Env.Malloc(m, int32(72))
	a = m.M
	if i == 0 {
		goto o
	}
	af = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < af {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = af + 1
p:
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = c
	ag = -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ag
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = b9
	q = m.G1
	aH = *(*int64)(unsafe.Add(a, uint32(q)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(q)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(q)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(i)+32)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(q)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(i)+40)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(q)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(i)+48)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aH
	*(*int32)(unsafe.Add(a, uint32(i)+56)) = ag
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = i
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	goto b
f:
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = b8
	bs = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+24)) = uint8(bs)
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto b
a:
	br = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if br == -1 {
		goto f
	}
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0))) = b6
	goto b
d:
	if G < 1 {
		goto a
	}
	m.Env.Free(m, H)
	a = m.M
	goto a
g:
	bq = *(*int32)(unsafe.Add(a, uint32(b)+76))
	m.Env.Free(m, bq)
	a = m.M
	goto d
q:
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = b1
	*(*float64)(unsafe.Add(a, uint32(l0)+8)) = aM
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto b
r:
	Fn2748(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
s:
	Fn193(m, t)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
t:
	ca = *(*float64)(unsafe.Add(a, uint32(b)+112))
	Fn1799(m, b+8, c, ca)
	a = m.M
	Fn633(m, b+104)
	a = m.M
	goto a
u:
	Fn2748(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
v:
	Fn2748(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
w:
	Fn2748(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741824 <= ae {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ae + 1
x:
	bp = 2
	*(*uint8)(unsafe.Add(a, uint32(l0)+24)) = uint8(bp)
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = -2147483645
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto b
h:
	*(*uint8)(unsafe.Add(a, uint32(l0)+24)) = uint8(base.B2i32(r != aR))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = aG
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = ad
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = ac
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto b
i:
	ac = -2147483648
	ad = c
	aG = ah
	goto h
y:
	bV = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(b)+72))
	bY = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = bY
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bX
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto b
z:
	h = m.Env.Malloc(m, int32(72))
	a = m.M
	if h == 0 {
		goto r
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aa {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aa + 1
A:
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = c
	ab = -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ab
	bU = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = bU
	p = m.G1
	aB = *(*int64)(unsafe.Add(a, uint32(p)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(p)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(p)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(h)+32)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(p)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(h)+40)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(p)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(h)+48)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aB
	*(*int32)(unsafe.Add(a, uint32(h)+56)) = ab
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = h
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	goto b
c:
	Fn447(m, b+64, c)
	a = m.M
	bm = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if bm != 0 {
		goto y
	}
	bT = *(*int64)(unsafe.Add(a, uint32(b)+76))
	bn = *(*int32)(unsafe.Add(a, uint32(b)+72))
	bo = *(*int32)(unsafe.Add(a, uint32(b)+68))
	ac = bo
	ad = bn
	aG = bT
	goto h
B:
	bk = m.G1
	bl = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[12])))
	if 0 < bl {
		goto C
	}
	Fn224(m, j)
	a = m.M
	goto c
n:
	if s == 0 {
		goto D
	}
	Fn1819(m, b+64, s, x)
	a = m.M
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if a2 != 1 {
		goto E
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+76))
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	switch a5 + -1 {
	case 0, 1:
		goto F
	default:
	case 13:
		goto G
	}
j:
	Fn1820(m, b+52, s, x)
	a = m.M
	G = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if G == -2 {
		goto H
	}
	H = *(*int32)(unsafe.Add(a, uint32(b)+56))
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn1819(m, b+64, H, a7)
	a = m.M
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if a8 == 0 {
		goto I
	}
	e = m.Env.Malloc(m, int32(72))
	a = m.M
	if e == 0 {
		goto u
	}
	I = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < I {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = I + 1
J:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = c
	z = -1
	*(*int32)(unsafe.Add(a, uint32(e))) = z
	bH = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = bH
	l = m.G1
	ai = *(*int64)(unsafe.Add(a, uint32(l)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l)+uint32(_consts[50])))
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = al
	am = *(*int64)(unsafe.Add(a, uint32(l)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(a, uint32(e)+48)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ai
	*(*int32)(unsafe.Add(a, uint32(e)+56)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = e
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	switch a9 + z {
	case 0:
		goto K
	case 1:
		goto L
	default:
		goto d
	}
m:
	aR = m.G18
	if l2 == 0 {
		goto M
	}
	aS = m.G18
	if r == aS {
		goto z
	}
M:
	ah = m.Env.PyLong_AsLongLong(m, c)
	a = m.M
	if ah != -1 {
		goto i
	}
	t = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if t == 0 {
		goto i
	}
	aT = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(t)+4))
	aV = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[10])))
	if aV == 2 {
		goto N
	}
	Fn187(m, b+159)
	a = m.M
N:
	aW = m.G1
	aX = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[11])))
	if aU == aX {
		goto s
	}
	u = b + 112
	B = 0
	aY = m.G0
	C = 48
	d = aY - C
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = t
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(B)
	*(*uint8)(unsafe.Add(a, uint32(d)+36)) = uint8(B)
	aZ = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+47)) = uint8(aZ)
	Fn3039(m, d+36, d+47)
	a = m.M
	bB = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(u)+24)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(u)+16)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(u))) = bE
	m.G0 = d + C
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if a0 == 0 {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+136))
	y = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if y == 0 {
		goto B
	}
	D = *(*int32)(unsafe.Add(a, uint32(j)))
	if D == 0 {
		goto O
	}
	m.T0[D].(func(*base.Module, int32))(m, y)
	a = m.M
O:
	a1 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if a1 == 0 {
		goto c
	}
	m.Env.Free(m, y)
	a = m.M
	goto c
D:
	bd = *(*int32)(unsafe.Add(a, uint32(c)+4))
	be = m.G20
	if bd == be {
		goto P
	}
	Fn1809(m, b+104, l1, 1)
	a = m.M
	bf = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if bf != -1 {
		goto Q
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+108))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = v
	Fn1821(m, b+8, l1, b+64)
	a = m.M
	Q = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < Q {
		goto a
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = R
	if R != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	goto a
k:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = -1
	goto a
R:
	bN = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bN
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = -2147483648
	goto k
L:
	bc = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if bc != 0 {
		goto g
	}
	goto d
K:
	bb = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if bb == 0 {
		goto d
	}
	goto g
I:
	ba = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ba == -1 {
		goto S
	}
	O = b + 16
	P = b + 72
	bK = *(*int64)(unsafe.Add(a, uint32(P)+8))
	*(*int64)(unsafe.Add(a, uint32(O)+8)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(P)))
	*(*int64)(unsafe.Add(a, uint32(O))) = bL
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = -1
	goto d
H:
	g = m.Env.Malloc(m, int32(72))
	a = m.M
	if g == 0 {
		goto v
	}
	L = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < L {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = L + 1
T:
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = c
	N = -1
	*(*int32)(unsafe.Add(a, uint32(g))) = N
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = bJ
	o = m.G1
	as = *(*int64)(unsafe.Add(a, uint32(o)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = as
	at = *(*int64)(unsafe.Add(a, uint32(o)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = at
	au = *(*int64)(unsafe.Add(a, uint32(o)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(g)+32)) = au
	av = *(*int64)(unsafe.Add(a, uint32(o)+uint32(_consts[50])))
	*(*int64)(unsafe.Add(a, uint32(g)+40)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(o)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(a, uint32(g)+48)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = as
	*(*int32)(unsafe.Add(a, uint32(g)+56)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = g
	goto a
G:
	f = m.Env.Malloc(m, int32(72))
	a = m.M
	if f == 0 {
		goto w
	}
	J = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < J {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = J + 1
U:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = c
	K = -1
	*(*int32)(unsafe.Add(a, uint32(f))) = K
	bI = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = bI
	n = m.G1
	an = *(*int64)(unsafe.Add(a, uint32(n)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(n)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(n)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(n)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(n)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(a, uint32(f)+48)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = an
	*(*int32)(unsafe.Add(a, uint32(f)+56)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = f
	goto a
F:
	if a4 == 0 {
		goto j
	}
	m.Env.Free(m, a3)
	a = m.M
	goto j
E:
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if a6 == -1 {
		goto R
	}
	E = b + 16
	F = b + 72
	bF = *(*int64)(unsafe.Add(a, uint32(F)+8))
	*(*int64)(unsafe.Add(a, uint32(E)+8)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(F)))
	*(*int64)(unsafe.Add(a, uint32(E))) = bG
	goto k
S:
	bM = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bM
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = -2147483648
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = -1
	goto d
P:
	Fn353(m, b+104, c)
	a = m.M
	aM = *(*float64)(unsafe.Add(a, uint32(b)+112))
	bj = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if bj != 0 {
		goto q
	}
	Fn1799(m, b+8, c, aM)
	a = m.M
	goto a
Q:
	S = b + 104
	Fn1811(m, S)
	a = m.M
	Fn1806(m, S, l1, 1)
	a = m.M
	bg = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if bg != -1 {
		goto V
	}
	w = *(*int32)(unsafe.Add(a, uint32(b)+108))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = w
	Fn1822(m, b+8, l1, b+64)
	a = m.M
	T = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < T {
		goto a
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = U
	if U != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	goto a
V:
	V = b + 104
	Fn1811(m, V)
	a = m.M
	Fn353(m, V, c)
	a = m.M
	bO = *(*int64)(unsafe.Add(a, uint32(b)+104))
	if bO != 1 {
		goto t
	}
	W = b + 104
	Fn633(m, W)
	a = m.M
	Fn1823(m, W, l1)
	a = m.M
	bh = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if bh != 0 {
		ax = *(*int64)(unsafe.Add(a, uint32(b)+136))
		*(*int64)(unsafe.Add(a, uint32(b)+88)) = ax
		ay = *(*int64)(unsafe.Add(a, uint32(b)+128))
		*(*int64)(unsafe.Add(a, uint32(b)+80)) = ay
		az = *(*int64)(unsafe.Add(a, uint32(b)+120))
		*(*int64)(unsafe.Add(a, uint32(b)+72)) = az
		aA = *(*int64)(unsafe.Add(a, uint32(b)+112))
		*(*int64)(unsafe.Add(a, uint32(b)+64)) = aA
		*(*int32)(unsafe.Add(a, uint32(l0))) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+108)) = aA
		bP = *(*int64)(unsafe.Add(a, uint32(b)+104))
		*(*int64)(unsafe.Add(a, uint32(l0)+4)) = bP
		*(*int64)(unsafe.Add(a, uint32(b)+116)) = az
		bQ = *(*int64)(unsafe.Add(a, uint32(b)+112))
		*(*int64)(unsafe.Add(a, uint32(l0)+12)) = bQ
		*(*int64)(unsafe.Add(a, uint32(b)+124)) = ay
		bR = *(*int64)(unsafe.Add(a, uint32(b)+120))
		*(*int64)(unsafe.Add(a, uint32(l0)+20)) = bR
		*(*int64)(unsafe.Add(a, uint32(b)+132)) = ax
		bS = *(*int64)(unsafe.Add(a, uint32(b)+128))
		*(*int64)(unsafe.Add(a, uint32(l0)+28)) = bS
		bi = *(*int32)(unsafe.Add(a, uint32(b)+136))
		*(*int32)(unsafe.Add(a, uint32(l0)+36)) = bi
		goto b
	}
	X = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if X == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = -2147483645
	goto f
C:
	Y = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < Y {
		goto c
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = Z
	if Z != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto c
}
func Fn1835(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ds, d, U, bs, f, R, ca, cb, bP, cc, cd, V, k, dt, du, be int32
	var bQ, ce, bR, cf, cg, ch, ci, bS, bT, cj, ck, cl, g, B, cm, cn int32
	var bt, co, cp, cq, cr, bU, cs, bV, bW, ct, cu, dv, bu, cv, bX, bY int32
	var cw, cx, bZ, cy, e, cz, b0, b1, cA, b2, cB, cC, cD, cE, cF, l int32
	var b3, dw, cG, b, cH, h, C, cI, cJ, bv, cK, cL, cM, b4, bf, cN int32
	var b5, b6, cO, cP, dx, bg, cQ, dy, cR, c, cS, dz, dA, dB, dC, dD int32
	var dE, dF, dG, dH, dI, dJ, dK, dL, dM, dN, dO, dP, dQ, dR, dS, dT int32
	var dU, dV, dW, dX, dY, dZ, d0, d1, d2, d3, d4, d5, d6, d7, d8, d9 int32
	var ea, eb, ec, ed, ee, ef, eg, eh, ei, ej, ek, el, em, en, eo, ep int32
	var eq, er, es, et, eu, ev, ew, cT, cU, cV, bh, cW, ex, D, ey int32
	var ez, eA, eB, eC, cX, b7, eD, cY, cZ, bw, b8, c0, c1, eE, eF, eG int64
	var eH, bx, by, bi, bj, W, X, Y, Z, aa, ab, ac, bk, bl, E, eI int64
	var eJ, eK, n, ad, ae, af, ag, ah, ai, aj, eL, eM, o, F, eN, c2 int64
	var eO, p, ak, al, am, an, ao, ap, aq, c3, eP, q, G, c4, c5, eQ int64
	var r, ar, as, at, au, av, aw, ax, eR, s, H, c6, S, bm, bz, bA int64
	var bB, bC, bD, bE, bF, I, t, ay, az, aA, aB, aC, aD, aE, i, J int64
	var eS, c7, eT, c8, c9, eU, da, db, dc, dd, de, df, dg, eV, eW, eX int64
	var eY, dh, b9, di, dj, eZ, e0, e1, e2, bG, bH, bn, bo, aF, aG, aH int64
	var aI, aJ, aK, aL, bp, bq, K, e3, e4, e5, u, aM, aN, aO, aP, aQ int64
	var aR, aS, e6, e7, v, L, e8, dk, e9, w, aT, aU, aV, aW, aX, aY int64
	var aZ, dl, fa, x, N, dm, dn, fb, y, a0, a1, a2, a3, a4, a5, a6 int64
	var fc, z, O, do, T, br, bI, bJ, bK, bL, bM, bN, bO, P, A, a7 int64
	var a8, a9, ba, bb, bc, bd, j, Q, fd, dp, fe, dq, dr, ff, fg, fh int64
	var fi, fj int64
	ds = m.G0
	d = ds - 32
	m.G0 = d
	U = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bs = U + l1
	if uint32(bs) < uint32(U) {
		goto h
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	R = f + 1
	ca = int32(uint32(R) >> 3)
	cb = ca * 7
	if uint32(f) < 8 {
		goto i
	}
	bP = cb
j:
	if uint32(bs) <= uint32(int32(uint32(bP)>>1)) {
		goto k
	}
	cc = bP + 1
	if uint32(cc) < uint32(bs) {
		goto l
	}
	cd = cc
m:
	Fn293(m, d, 136, cd)
	a = m.M
	V = *(*int32)(unsafe.Add(a, uint32(d)+4))
	k = *(*int32)(unsafe.Add(a, uint32(d)))
	if k == 0 {
		bh = V
		goto a
	}
	dt = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if U != 0 {
		goto n
	}
	du = *(*int32)(unsafe.Add(a, uint32(l0)))
	cx = du
o:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = V
	*(*int32)(unsafe.Add(a, uint32(l0))) = k
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = dt - U
	bZ = -1
	if f == 0 {
		bh = bZ
		goto a
	}
	cy = (f*136 + 143) & -8
	if f+cy == -9 {
		bh = bZ
		goto a
	}
	m.Env.Free(m, cx-cy)
	a = m.M
	bh = bZ
a:
	m.G0 = d + 32
	return bh
h:
	cW = m.G1
	ex = m.G0
	D = ex - 32
	m.G0 = D
	*(*int32)(unsafe.Add(a, uint32(D)+16)) = 57
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = cW + 86859
	ey = 1
	*(*uint16)(unsafe.Add(a, uint32(D)+28)) = uint16(ey)
	*(*int32)(unsafe.Add(a, uint32(D)+24)) = cW + 523016
	*(*int32)(unsafe.Add(a, uint32(D)+20)) = D + 12
	Fn2772(m, D+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	if R != 0 {
		goto p
	}
	cV = 0
q:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = cV - U
	bh = -1
	goto a
i:
	bP = f
	goto j
l:
	cd = bs
	goto m
n:
	be = *(*int32)(unsafe.Add(a, uint32(l0)))
	ez = *(*int64)(unsafe.Add(a, uint32(be)))
	eA = *(*int64)(unsafe.Add(a, uint32(l2)+24))
	eB = *(*int64)(unsafe.Add(a, uint32(l2)+16))
	eC = *(*int64)(unsafe.Add(a, uint32(l2)))
	cX = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	bQ = 0
	ce = U
	bR = be
	b7 = (ez ^ -1) & -9187201950435737472
r:
	if b7 != 0 {
		bT = bQ
		cj = bR
		bw = b7
		goto s
	}
	cf = bQ
	cg = bR
t:
	ch = 8
	ci = cf + ch
	bS = cg + ch
	eD = *(*int64)(unsafe.Add(a, uint32(bS)))
	cY = -9187201950435737472
	cZ = eD & cY
	if cZ == cY {
		cf = ci
		cg = bS
		goto t
	}
	bT = ci
	cj = bS
	bw = cZ ^ -9187201950435737472
s:
	ck = int32(uint32(base.I32_wrap_i64(base.I64_ctz(bw)))>>3) + bT
	cl = be + (0-ck)*136
	g = *(*int32)(unsafe.Add(a, uint32(cl+-128)))
	B = *(*int32)(unsafe.Add(a, uint32(cl+-132)))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = eC
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = cX
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = eA
	*(*int64)(unsafe.Add(a, uint32(d))) = eB
	b8 = (cX + base.I64_extend_i32_u(g)) * 6364136223846793005
	if 8 < uint32(g) {
		goto u
	}
	if 1 < uint32(g) {
		goto v
	}
	c0 = 0
	if g != 1 {
		bx = c0
		by = c0
		goto b
	}
	c1 = int64(*(*uint8)(unsafe.Add(a, uint32(B))))
	bx = c1
	by = c1
b:
	bi = *(*int64)(unsafe.Add(a, uint32(d)))
	bj = bi ^ bx
	W = 56
	X = 65280
	Y = 40
	Z = 16711680
	aa = 24
	ab = 4278190080
	ac = 8
	bk = *(*int64)(unsafe.Add(a, uint32(d)+8))
	bl = bk ^ by
	E = (bj<<(uint(W)%64) | bj&X<<(uint(Y)%64) | (bj&Z<<(uint(aa)%64) | bj&ab<<(uint(ac)%64)) | (int64(uint64(bi)>>(uint(ac)%64))&ab | int64(uint64(bi)>>(uint(aa)%64))&Z | (int64(uint64(bi)>>(uint(Y)%64))&X | int64(uint64(bi)>>(uint(W)%64))))) * (bl ^ -1)
	eI = *(*int64)(unsafe.Add(a, uint32(d)+24))
	S = base.I64_rotl(E<<(uint(W)%64)|E&X<<(uint(Y)%64)|(E&Z<<(uint(aa)%64)|E&ab<<(uint(ac)%64))|(int64(uint64(E)>>(uint(ac)%64))&ab|int64(uint64(E)>>(uint(aa)%64))&Z|(int64(uint64(E)>>(uint(Y)%64))&X|int64(uint64(E)>>(uint(W)%64))))^(eI+b8)^(bl<<(uint(W)%64)|bl&X<<(uint(Y)%64)|(bl&Z<<(uint(aa)%64)|bl&ab<<(uint(ac)%64))|(int64(uint64(bk)>>(uint(ac)%64))&ab|int64(uint64(bk)>>(uint(aa)%64))&Z|(int64(uint64(bk)>>(uint(Y)%64))&X|int64(uint64(bk)>>(uint(W)%64)))))*bj, int64(23))
d:
	bm = S ^ 255
	bz = 56
	bA = 65280
	bB = 40
	bC = 16711680
	bD = 24
	bE = 4278190080
	bF = 8
	I = (bm<<(uint(bz)%64) | bm&bA<<(uint(bB)%64) | (bm&bC<<(uint(bD)%64) | bm&bE<<(uint(bF)%64)) | (int64(uint64(S)>>(uint(bF)%64))&bE | int64(uint64(S)>>(uint(bD)%64))&bC | (int64(uint64(S)>>(uint(bB)%64))&bA | int64(uint64(S)>>(uint(bz)%64))))) * -6364136223846793006
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = I<<(uint(bz)%64) | I&bA<<(uint(bB)%64) | (I&bC<<(uint(bD)%64) | I&bE<<(uint(bF)%64)) | (int64(uint64(I)>>(uint(bF)%64))&bE | int64(uint64(I)>>(uint(bD)%64))&bC | (int64(uint64(I)>>(uint(bB)%64))&bA | int64(uint64(I)>>(uint(bz)%64)))) ^ bm*3278503208170049880
	t = *(*int64)(unsafe.Add(a, uint32(d)+24))
	ay = 56
	az = 65280
	aA = 40
	aB = 16711680
	aC = 24
	aD = 4278190080
	aE = 8
	i = *(*int64)(unsafe.Add(a, uint32(d)+16))
	J = (i<<(uint(ay)%64) | i&az<<(uint(aA)%64) | (i&aB<<(uint(aC)%64) | i&aD<<(uint(aE)%64)) | (int64(uint64(i)>>(uint(aE)%64))&aD | int64(uint64(i)>>(uint(aC)%64))&aB | (int64(uint64(i)>>(uint(aA)%64))&az | int64(uint64(i)>>(uint(ay)%64))))) * (t ^ -1)
	cr = base.I32_wrap_i64(base.I64_rotl((t<<(uint(ay)%64)|t&az<<(uint(aA)%64)|(t&aB<<(uint(aC)%64)|t&aD<<(uint(aE)%64))|(int64(uint64(t)>>(uint(aE)%64))&aD|int64(uint64(t)>>(uint(aC)%64))&aB|(int64(uint64(t)>>(uint(aA)%64))&az|int64(uint64(t)>>(uint(ay)%64)))))*i^(J<<(uint(ay)%64)|J&az<<(uint(aA)%64)|(J&aB<<(uint(aC)%64)|J&aD<<(uint(aE)%64))|(int64(uint64(J)>>(uint(aE)%64))&aD|int64(uint64(J)>>(uint(aC)%64))&aB|(int64(uint64(J)>>(uint(aA)%64))&az|int64(uint64(J)>>(uint(ay)%64))))), i))
	bU = V & cr
	eS = *(*int64)(unsafe.Add(a, uint32(k+bU)))
	c7 = eS & -9187201950435737472
	if c7 != 0 {
		c9 = c7
		ct = bU
		goto w
	}
	cs = bU
	bV = 8
x:
	bW = (cs + bV) & V
	eT = *(*int64)(unsafe.Add(a, uint32(k+bW)))
	c8 = eT & -9187201950435737472
	if c8 == 0 {
		cs = bW
		bV = bV + 8
		goto x
	}
	c9 = c8
	ct = bW
w:
	cu = (int32(uint32(base.I32_wrap_i64(base.I64_ctz(c9)))>>3) + ct) & V
	dv = int32(*(*int8)(unsafe.Add(a, uint32(k+cu))))
	if dv < 0 {
		bu = cu
		goto y
	}
	eU = *(*int64)(unsafe.Add(a, uint32(k)))
	bu = int32(uint32(base.I32_wrap_i64(base.I64_ctz(eU&-9187201950435737472))) >> 3)
y:
	cv = int32(uint32(cr) >> 25)
	*(*uint8)(unsafe.Add(a, uint32(k+bu))) = uint8(cv)
	*(*uint8)(unsafe.Add(a, uint32(k+(bu+-8)&V+8))) = uint8(cv)
	bX = -1
	bY = 136
	base.MemoryCopy(m, k+(bu^bX)*bY, be+(ck^bX)*bY, bY)
	cw = ce + bX
	if cw != 0 {
		bQ = bT
		ce = cw
		bR = cj
		b7 = (bw + -1) & bw
		goto r
	}
	cx = be
	goto o
u:
	if 16 < uint32(g) {
		goto z
	}
	eJ = *(*int64)(unsafe.Add(a, uint32(d)))
	eK = *(*int64)(unsafe.Add(a, uint32(B)))
	n = eJ ^ eK
	ad = 56
	ae = 65280
	af = 40
	ag = 16711680
	ah = 24
	ai = 4278190080
	aj = 8
	eL = *(*int64)(unsafe.Add(a, uint32(d)+8))
	eM = *(*int64)(unsafe.Add(a, uint32(B+g+-8)))
	o = eL ^ eM
	F = (n<<(uint(ad)%64) | n&ae<<(uint(af)%64) | (n&ag<<(uint(ah)%64) | n&ai<<(uint(aj)%64)) | (int64(uint64(n)>>(uint(aj)%64))&ai | int64(uint64(n)>>(uint(ah)%64))&ag | (int64(uint64(n)>>(uint(af)%64))&ae | int64(uint64(n)>>(uint(ad)%64))))) * (o ^ -1)
	eN = *(*int64)(unsafe.Add(a, uint32(d)+24))
	S = base.I64_rotl(F<<(uint(ad)%64)|F&ae<<(uint(af)%64)|(F&ag<<(uint(ah)%64)|F&ai<<(uint(aj)%64))|(int64(uint64(F)>>(uint(aj)%64))&ai|int64(uint64(F)>>(uint(ah)%64))&ag|(int64(uint64(F)>>(uint(af)%64))&ae|int64(uint64(F)>>(uint(ad)%64))))^(eN+b8)^(o<<(uint(ad)%64)|o&ae<<(uint(af)%64)|(o&ag<<(uint(ah)%64)|o&ai<<(uint(aj)%64))|(int64(uint64(o)>>(uint(aj)%64))&ai|int64(uint64(o)>>(uint(ah)%64))&ag|(int64(uint64(o)>>(uint(af)%64))&ae|int64(uint64(o)>>(uint(ad)%64)))))*n, int64(23))
	goto d
v:
	cm = B + g
	if !(3 < uint32(g)) {
		eE = int64(*(*uint8)(unsafe.Add(a, uint32(cm+-1))))
		eF = int64(*(*uint16)(unsafe.Add(a, uint32(B))))
		bx = eF
		by = eE
		goto b
	}
	eG = int64(*(*uint32)(unsafe.Add(a, uint32(cm+-4))))
	eH = int64(*(*uint32)(unsafe.Add(a, uint32(B))))
	bx = eH
	by = eG
	goto b
z:
	c2 = *(*int64)(unsafe.Add(a, uint32(d)))
	cn = B + g + -16
	eO = *(*int64)(unsafe.Add(a, uint32(cn)))
	p = c2 ^ eO
	ak = 56
	al = 65280
	am = 40
	an = 16711680
	ao = 24
	ap = 4278190080
	aq = 8
	c3 = *(*int64)(unsafe.Add(a, uint32(d)+8))
	eP = *(*int64)(unsafe.Add(a, uint32(cn)+8))
	q = c3 ^ eP
	G = (p<<(uint(ak)%64) | p&al<<(uint(am)%64) | (p&an<<(uint(ao)%64) | p&ap<<(uint(aq)%64)) | (int64(uint64(p)>>(uint(aq)%64))&ap | int64(uint64(p)>>(uint(ao)%64))&an | (int64(uint64(p)>>(uint(am)%64))&al | int64(uint64(p)>>(uint(ak)%64))))) * (q ^ -1)
	c4 = *(*int64)(unsafe.Add(a, uint32(d)+24))
	bt = B
	co = g
	c5 = base.I64_rotl(G<<(uint(ak)%64)|G&al<<(uint(am)%64)|(G&an<<(uint(ao)%64)|G&ap<<(uint(aq)%64))|(int64(uint64(G)>>(uint(aq)%64))&ap|int64(uint64(G)>>(uint(ao)%64))&an|(int64(uint64(G)>>(uint(am)%64))&al|int64(uint64(G)>>(uint(ak)%64))))^(c4+b8)^(q<<(uint(ak)%64)|q&al<<(uint(am)%64)|(q&an<<(uint(ao)%64)|q&ap<<(uint(aq)%64))|(int64(uint64(q)>>(uint(aq)%64))&ap|int64(uint64(q)>>(uint(ao)%64))&an|(int64(uint64(q)>>(uint(am)%64))&al|int64(uint64(q)>>(uint(ak)%64)))))*p, int64(23))
A:
	eQ = *(*int64)(unsafe.Add(a, uint32(bt)))
	r = c2 ^ eQ
	ar = 56
	as = 65280
	at = 40
	au = 16711680
	av = 24
	aw = 4278190080
	ax = 8
	eR = *(*int64)(unsafe.Add(a, uint32(bt)+8))
	s = c3 ^ eR
	H = (r<<(uint(ar)%64) | r&as<<(uint(at)%64) | (r&au<<(uint(av)%64) | r&aw<<(uint(ax)%64)) | (int64(uint64(r)>>(uint(ax)%64))&aw | int64(uint64(r)>>(uint(av)%64))&au | (int64(uint64(r)>>(uint(at)%64))&as | int64(uint64(r)>>(uint(ar)%64))))) * (s ^ -1)
	c6 = base.I64_rotl(H<<(uint(ar)%64)|H&as<<(uint(at)%64)|(H&au<<(uint(av)%64)|H&aw<<(uint(ax)%64))|(int64(uint64(H)>>(uint(ax)%64))&aw|int64(uint64(H)>>(uint(av)%64))&au|(int64(uint64(H)>>(uint(at)%64))&as|int64(uint64(H)>>(uint(ar)%64))))^(c5+c4)^(s<<(uint(ar)%64)|s&as<<(uint(at)%64)|(s&au<<(uint(av)%64)|s&aw<<(uint(ax)%64))|(int64(uint64(s)>>(uint(ax)%64))&aw|int64(uint64(s)>>(uint(av)%64))&au|(int64(uint64(s)>>(uint(at)%64))&as|int64(uint64(s)>>(uint(ar)%64)))))*r, int64(23))
	cp = 16
	cq = co + -16
	if uint32(cp) < uint32(cq) {
		bt = bt + cp
		co = cq
		c5 = c6
		goto A
	}
	S = c6
	goto d
p:
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	cz = 0
	b0 = ca + base.B2i32(R&7 != cz)
	if b0 == 1 {
		cE = cz
		goto B
	}
	b1 = 0
	cA = b0 & 1073741822
C:
	b2 = e + b1
	da = *(*int64)(unsafe.Add(a, uint32(b2)))
	db = -1
	dc = 7
	dd = 72340172838076673
	de = 9187201950435737471
	*(*int64)(unsafe.Add(a, uint32(b2))) = int64(uint64(da^db)>>(uint(dc)%64))&dd + (da | de)
	cB = b2 + 8
	df = *(*int64)(unsafe.Add(a, uint32(cB)))
	*(*int64)(unsafe.Add(a, uint32(cB))) = int64(uint64(df^db)>>(uint(dc)%64))&dd + (df | de)
	cC = b1 + 16
	cD = cA + -2
	if cD != 0 {
		b1 = cC
		cA = cD
		goto C
	}
	if b0&1 == 0 {
		goto D
	}
	cE = cC
B:
	cF = e + cE
	dg = *(*int64)(unsafe.Add(a, uint32(cF)))
	*(*int64)(unsafe.Add(a, uint32(cF))) = int64(uint64(dg^-1)>>7)&72340172838076673 + (dg | 9187201950435737471)
D:
	if uint32(R) < 8 {
		goto E
	}
	eV = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(e+R))) = eV
e:
	eW = *(*int64)(unsafe.Add(a, uint32(l2)+24))
	eX = *(*int64)(unsafe.Add(a, uint32(l2)+16))
	eY = *(*int64)(unsafe.Add(a, uint32(l2)))
	dh = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	l = 0
F:
	b3 = e + l
	dw = int32(*(*uint8)(unsafe.Add(a, uint32(b3))))
	if dw != 128 {
		goto f
	}
	cG = 136
	b = e + (l^-1)*cG
	cH = e + (0-l)*cG
G:
	h = *(*int32)(unsafe.Add(a, uint32(cH+-128)))
	C = *(*int32)(unsafe.Add(a, uint32(cH+-132)))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = eY
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = dh
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = eW
	*(*int64)(unsafe.Add(a, uint32(d))) = eX
	b9 = (dh + base.I64_extend_i32_u(h)) * 6364136223846793005
	if 8 < uint32(h) {
		goto H
	}
	if 1 < uint32(h) {
		goto I
	}
	di = 0
	if h != 1 {
		bG = di
		bH = di
		goto c
	}
	dj = int64(*(*uint8)(unsafe.Add(a, uint32(C))))
	bG = dj
	bH = dj
c:
	bn = *(*int64)(unsafe.Add(a, uint32(d)))
	bo = bn ^ bG
	aF = 56
	aG = 65280
	aH = 40
	aI = 16711680
	aJ = 24
	aK = 4278190080
	aL = 8
	bp = *(*int64)(unsafe.Add(a, uint32(d)+8))
	bq = bp ^ bH
	K = (bo<<(uint(aF)%64) | bo&aG<<(uint(aH)%64) | (bo&aI<<(uint(aJ)%64) | bo&aK<<(uint(aL)%64)) | (int64(uint64(bn)>>(uint(aL)%64))&aK | int64(uint64(bn)>>(uint(aJ)%64))&aI | (int64(uint64(bn)>>(uint(aH)%64))&aG | int64(uint64(bn)>>(uint(aF)%64))))) * (bq ^ -1)
	e3 = *(*int64)(unsafe.Add(a, uint32(d)+24))
	T = base.I64_rotl(K<<(uint(aF)%64)|K&aG<<(uint(aH)%64)|(K&aI<<(uint(aJ)%64)|K&aK<<(uint(aL)%64))|(int64(uint64(K)>>(uint(aL)%64))&aK|int64(uint64(K)>>(uint(aJ)%64))&aI|(int64(uint64(K)>>(uint(aH)%64))&aG|int64(uint64(K)>>(uint(aF)%64))))^(e3+b9)^(bq<<(uint(aF)%64)|bq&aG<<(uint(aH)%64)|(bq&aI<<(uint(aJ)%64)|bq&aK<<(uint(aL)%64))|(int64(uint64(bp)>>(uint(aL)%64))&aK|int64(uint64(bp)>>(uint(aJ)%64))&aI|(int64(uint64(bp)>>(uint(aH)%64))&aG|int64(uint64(bp)>>(uint(aF)%64)))))*bo, int64(23))
g:
	br = T ^ 255
	bI = 56
	bJ = 65280
	bK = 40
	bL = 16711680
	bM = 24
	bN = 4278190080
	bO = 8
	P = (br<<(uint(bI)%64) | br&bJ<<(uint(bK)%64) | (br&bL<<(uint(bM)%64) | br&bN<<(uint(bO)%64)) | (int64(uint64(T)>>(uint(bO)%64))&bN | int64(uint64(T)>>(uint(bM)%64))&bL | (int64(uint64(T)>>(uint(bK)%64))&bJ | int64(uint64(T)>>(uint(bI)%64))))) * -6364136223846793006
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = P<<(uint(bI)%64) | P&bJ<<(uint(bK)%64) | (P&bL<<(uint(bM)%64) | P&bN<<(uint(bO)%64)) | (int64(uint64(P)>>(uint(bO)%64))&bN | int64(uint64(P)>>(uint(bM)%64))&bL | (int64(uint64(P)>>(uint(bK)%64))&bJ | int64(uint64(P)>>(uint(bI)%64)))) ^ br*3278503208170049880
	A = *(*int64)(unsafe.Add(a, uint32(d)+24))
	a7 = 56
	a8 = 65280
	a9 = 40
	ba = 16711680
	bb = 24
	bc = 4278190080
	bd = 8
	j = *(*int64)(unsafe.Add(a, uint32(d)+16))
	Q = (j<<(uint(a7)%64) | j&a8<<(uint(a9)%64) | (j&ba<<(uint(bb)%64) | j&bc<<(uint(bd)%64)) | (int64(uint64(j)>>(uint(bd)%64))&bc | int64(uint64(j)>>(uint(bb)%64))&ba | (int64(uint64(j)>>(uint(a9)%64))&a8 | int64(uint64(j)>>(uint(a7)%64))))) * (A ^ -1)
	b4 = base.I32_wrap_i64(base.I64_rotl((A<<(uint(a7)%64)|A&a8<<(uint(a9)%64)|(A&ba<<(uint(bb)%64)|A&bc<<(uint(bd)%64))|(int64(uint64(A)>>(uint(bd)%64))&bc|int64(uint64(A)>>(uint(bb)%64))&ba|(int64(uint64(A)>>(uint(a9)%64))&a8|int64(uint64(A)>>(uint(a7)%64)))))*j^(Q<<(uint(a7)%64)|Q&a8<<(uint(a9)%64)|(Q&ba<<(uint(bb)%64)|Q&bc<<(uint(bd)%64))|(int64(uint64(Q)>>(uint(bd)%64))&bc|int64(uint64(Q)>>(uint(bb)%64))&ba|(int64(uint64(Q)>>(uint(a9)%64))&a8|int64(uint64(Q)>>(uint(a7)%64))))), j))
	bf = f & b4
	fd = *(*int64)(unsafe.Add(a, uint32(e+bf)))
	dp = fd & -9187201950435737472
	if dp != 0 {
		cO = bf
		dr = dp
		goto J
	}
	cN = bf
	b5 = 8
K:
	b6 = (cN + b5) & f
	fe = *(*int64)(unsafe.Add(a, uint32(e+b6)))
	dq = fe & -9187201950435737472
	if dq == 0 {
		cN = b6
		b5 = b5 + 8
		goto K
	}
	cO = b6
	dr = dq
J:
	cP = (int32(uint32(base.I32_wrap_i64(base.I64_ctz(dr)))>>3) + cO) & f
	dx = int32(*(*int8)(unsafe.Add(a, uint32(e+cP))))
	if dx < 0 {
		bg = cP
		goto L
	}
	ff = *(*int64)(unsafe.Add(a, uint32(e)))
	bg = int32(uint32(base.I32_wrap_i64(base.I64_ctz(ff&-9187201950435737472))) >> 3)
L:
	if uint32((bg-bf^(l-bf))&f) < 8 {
		goto M
	}
	cQ = e + bg
	dy = int32(*(*uint8)(unsafe.Add(a, uint32(cQ))))
	cR = int32(uint32(b4) >> 25)
	*(*uint8)(unsafe.Add(a, uint32(cQ))) = uint8(cR)
	*(*uint8)(unsafe.Add(a, uint32(e+(bg+-8)&f+8))) = uint8(cR)
	c = e + (bg^-1)*136
	if dy != 255 {
		goto N
	}
	cS = 255
	*(*uint8)(unsafe.Add(a, uint32(b3))) = uint8(cS)
	*(*uint8)(unsafe.Add(a, uint32(e+f&(l+-8)+8))) = uint8(cS)
	base.MemoryCopy(m, c, b, int32(136))
f:
	if l != f {
		l = l + 1
		goto F
	}
	if uint32(f) < 8 {
		goto O
	}
	cU = cb
P:
	cV = cU
	goto q
E:
	if R == 0 {
		goto e
	}
	base.MemoryCopy(m, e+8, e, R)
	goto e
M:
	cT = int32(uint32(b4) >> 25)
	*(*uint8)(unsafe.Add(a, uint32(b3))) = uint8(cT)
	*(*uint8)(unsafe.Add(a, uint32(e+f&(l+-8)+8))) = uint8(cT)
	goto f
H:
	if 16 < uint32(h) {
		goto Q
	}
	e4 = *(*int64)(unsafe.Add(a, uint32(d)))
	e5 = *(*int64)(unsafe.Add(a, uint32(C)))
	u = e4 ^ e5
	aM = 56
	aN = 65280
	aO = 40
	aP = 16711680
	aQ = 24
	aR = 4278190080
	aS = 8
	e6 = *(*int64)(unsafe.Add(a, uint32(d)+8))
	e7 = *(*int64)(unsafe.Add(a, uint32(C+h+-8)))
	v = e6 ^ e7
	L = (u<<(uint(aM)%64) | u&aN<<(uint(aO)%64) | (u&aP<<(uint(aQ)%64) | u&aR<<(uint(aS)%64)) | (int64(uint64(u)>>(uint(aS)%64))&aR | int64(uint64(u)>>(uint(aQ)%64))&aP | (int64(uint64(u)>>(uint(aO)%64))&aN | int64(uint64(u)>>(uint(aM)%64))))) * (v ^ -1)
	e8 = *(*int64)(unsafe.Add(a, uint32(d)+24))
	T = base.I64_rotl(L<<(uint(aM)%64)|L&aN<<(uint(aO)%64)|(L&aP<<(uint(aQ)%64)|L&aR<<(uint(aS)%64))|(int64(uint64(L)>>(uint(aS)%64))&aR|int64(uint64(L)>>(uint(aQ)%64))&aP|(int64(uint64(L)>>(uint(aO)%64))&aN|int64(uint64(L)>>(uint(aM)%64))))^(e8+b9)^(v<<(uint(aM)%64)|v&aN<<(uint(aO)%64)|(v&aP<<(uint(aQ)%64)|v&aR<<(uint(aS)%64))|(int64(uint64(v)>>(uint(aS)%64))&aR|int64(uint64(v)>>(uint(aQ)%64))&aP|(int64(uint64(v)>>(uint(aO)%64))&aN|int64(uint64(v)>>(uint(aM)%64)))))*u, int64(23))
	goto g
I:
	cI = C + h
	if !(3 < uint32(h)) {
		eZ = int64(*(*uint8)(unsafe.Add(a, uint32(cI+-1))))
		e0 = int64(*(*uint16)(unsafe.Add(a, uint32(C))))
		bG = e0
		bH = eZ
		goto c
	}
	e1 = int64(*(*uint32)(unsafe.Add(a, uint32(cI+-4))))
	e2 = int64(*(*uint32)(unsafe.Add(a, uint32(C))))
	bG = e2
	bH = e1
	goto c
Q:
	dk = *(*int64)(unsafe.Add(a, uint32(d)))
	cJ = C + h + -16
	e9 = *(*int64)(unsafe.Add(a, uint32(cJ)))
	w = dk ^ e9
	aT = 56
	aU = 65280
	aV = 40
	aW = 16711680
	aX = 24
	aY = 4278190080
	aZ = 8
	dl = *(*int64)(unsafe.Add(a, uint32(d)+8))
	fa = *(*int64)(unsafe.Add(a, uint32(cJ)+8))
	x = dl ^ fa
	N = (w<<(uint(aT)%64) | w&aU<<(uint(aV)%64) | (w&aW<<(uint(aX)%64) | w&aY<<(uint(aZ)%64)) | (int64(uint64(w)>>(uint(aZ)%64))&aY | int64(uint64(w)>>(uint(aX)%64))&aW | (int64(uint64(w)>>(uint(aV)%64))&aU | int64(uint64(w)>>(uint(aT)%64))))) * (x ^ -1)
	dm = *(*int64)(unsafe.Add(a, uint32(d)+24))
	bv = C
	cK = h
	dn = base.I64_rotl(N<<(uint(aT)%64)|N&aU<<(uint(aV)%64)|(N&aW<<(uint(aX)%64)|N&aY<<(uint(aZ)%64))|(int64(uint64(N)>>(uint(aZ)%64))&aY|int64(uint64(N)>>(uint(aX)%64))&aW|(int64(uint64(N)>>(uint(aV)%64))&aU|int64(uint64(N)>>(uint(aT)%64))))^(dm+b9)^(x<<(uint(aT)%64)|x&aU<<(uint(aV)%64)|(x&aW<<(uint(aX)%64)|x&aY<<(uint(aZ)%64))|(int64(uint64(x)>>(uint(aZ)%64))&aY|int64(uint64(x)>>(uint(aX)%64))&aW|(int64(uint64(x)>>(uint(aV)%64))&aU|int64(uint64(x)>>(uint(aT)%64)))))*w, int64(23))
R:
	fb = *(*int64)(unsafe.Add(a, uint32(bv)))
	y = dk ^ fb
	a0 = 56
	a1 = 65280
	a2 = 40
	a3 = 16711680
	a4 = 24
	a5 = 4278190080
	a6 = 8
	fc = *(*int64)(unsafe.Add(a, uint32(bv)+8))
	z = dl ^ fc
	O = (y<<(uint(a0)%64) | y&a1<<(uint(a2)%64) | (y&a3<<(uint(a4)%64) | y&a5<<(uint(a6)%64)) | (int64(uint64(y)>>(uint(a6)%64))&a5 | int64(uint64(y)>>(uint(a4)%64))&a3 | (int64(uint64(y)>>(uint(a2)%64))&a1 | int64(uint64(y)>>(uint(a0)%64))))) * (z ^ -1)
	do = base.I64_rotl(O<<(uint(a0)%64)|O&a1<<(uint(a2)%64)|(O&a3<<(uint(a4)%64)|O&a5<<(uint(a6)%64))|(int64(uint64(O)>>(uint(a6)%64))&a5|int64(uint64(O)>>(uint(a4)%64))&a3|(int64(uint64(O)>>(uint(a2)%64))&a1|int64(uint64(O)>>(uint(a0)%64))))^(dn+dm)^(z<<(uint(a0)%64)|z&a1<<(uint(a2)%64)|(z&a3<<(uint(a4)%64)|z&a5<<(uint(a6)%64))|(int64(uint64(z)>>(uint(a6)%64))&a5|int64(uint64(z)>>(uint(a4)%64))&a3|(int64(uint64(z)>>(uint(a2)%64))&a1|int64(uint64(z)>>(uint(a0)%64)))))*y, int64(23))
	cL = 16
	cM = cK + -16
	if uint32(cL) < uint32(cM) {
		bv = bv + cL
		cK = cM
		dn = do
		goto R
	}
	T = do
	goto g
N:
	fg = *(*int64)(unsafe.Add(a, uint32(c)))
	fh = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(c))) = fh
	*(*int64)(unsafe.Add(a, uint32(b))) = fg
	fi = *(*int64)(unsafe.Add(a, uint32(b)+8))
	fj = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = fj
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = fi
	dz = *(*int32)(unsafe.Add(a, uint32(c)+16))
	dA = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = dA
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = dz
	dB = *(*int32)(unsafe.Add(a, uint32(b)+20))
	dC = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = dC
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = dB
	dD = *(*int32)(unsafe.Add(a, uint32(b)+24))
	dE = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = dE
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = dD
	dF = *(*int32)(unsafe.Add(a, uint32(c)+28))
	dG = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = dG
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = dF
	dH = *(*int32)(unsafe.Add(a, uint32(c)+32))
	dI = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = dI
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = dH
	dJ = *(*int32)(unsafe.Add(a, uint32(b)+36))
	dK = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = dK
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = dJ
	dL = *(*int32)(unsafe.Add(a, uint32(b)+40))
	dM = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = dM
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = dL
	dN = *(*int32)(unsafe.Add(a, uint32(c)+44))
	dO = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = dO
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = dN
	dP = *(*int32)(unsafe.Add(a, uint32(c)+48))
	dQ = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = dQ
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = dP
	dR = *(*int32)(unsafe.Add(a, uint32(b)+52))
	dS = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dS
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = dR
	dT = *(*int32)(unsafe.Add(a, uint32(b)+56))
	dU = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = dU
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = dT
	dV = *(*int32)(unsafe.Add(a, uint32(c)+60))
	dW = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = dW
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = dV
	dX = *(*int32)(unsafe.Add(a, uint32(c)+64))
	dY = *(*int32)(unsafe.Add(a, uint32(b)+64))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = dY
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = dX
	dZ = *(*int32)(unsafe.Add(a, uint32(b)+68))
	d0 = *(*int32)(unsafe.Add(a, uint32(c)+68))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d0
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = dZ
	d1 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	d2 = *(*int32)(unsafe.Add(a, uint32(c)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = d2
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = d1
	d3 = *(*int32)(unsafe.Add(a, uint32(c)+76))
	d4 = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = d4
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = d3
	d5 = *(*int32)(unsafe.Add(a, uint32(c)+80))
	d6 = *(*int32)(unsafe.Add(a, uint32(b)+80))
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = d6
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = d5
	d7 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	d8 = *(*int32)(unsafe.Add(a, uint32(c)+84))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = d8
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = d7
	d9 = *(*int32)(unsafe.Add(a, uint32(b)+88))
	ea = *(*int32)(unsafe.Add(a, uint32(c)+88))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ea
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = d9
	eb = *(*int32)(unsafe.Add(a, uint32(c)+92))
	ec = *(*int32)(unsafe.Add(a, uint32(b)+92))
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = ec
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = eb
	ed = *(*int32)(unsafe.Add(a, uint32(c)+96))
	ee = *(*int32)(unsafe.Add(a, uint32(b)+96))
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = ee
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ed
	ef = *(*int32)(unsafe.Add(a, uint32(b)+100))
	eg = *(*int32)(unsafe.Add(a, uint32(c)+100))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = eg
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = ef
	eh = *(*int32)(unsafe.Add(a, uint32(b)+104))
	ei = *(*int32)(unsafe.Add(a, uint32(c)+104))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ei
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = eh
	ej = *(*int32)(unsafe.Add(a, uint32(c)+108))
	ek = *(*int32)(unsafe.Add(a, uint32(b)+108))
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = ek
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ej
	el = *(*int32)(unsafe.Add(a, uint32(c)+112))
	em = *(*int32)(unsafe.Add(a, uint32(b)+112))
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = em
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = el
	en = *(*int32)(unsafe.Add(a, uint32(b)+116))
	eo = *(*int32)(unsafe.Add(a, uint32(c)+116))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = eo
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = en
	ep = *(*int32)(unsafe.Add(a, uint32(b)+120))
	eq = *(*int32)(unsafe.Add(a, uint32(c)+120))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = eq
	*(*int32)(unsafe.Add(a, uint32(c)+120)) = ep
	er = *(*int32)(unsafe.Add(a, uint32(c)+124))
	es = *(*int32)(unsafe.Add(a, uint32(b)+124))
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = es
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = er
	et = *(*int32)(unsafe.Add(a, uint32(c)+128))
	eu = *(*int32)(unsafe.Add(a, uint32(b)+128))
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = eu
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = et
	ev = *(*int32)(unsafe.Add(a, uint32(b)+132))
	ew = *(*int32)(unsafe.Add(a, uint32(c)+132))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ew
	*(*int32)(unsafe.Add(a, uint32(c)+132)) = ev
	goto G
O:
	cU = f
	goto P
}
func Fn1847(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var bq, I, J, Q, e, H, al, am, T, an, ao, K, h, br, L, U int32
	var ap, V, aq, ar, as, at, W, X, au, av, aw, Y, ax, Z, aa, ay int32
	var az, bs, R, aA, ab, aB, aC, ac, aD, d, aE, ad, ae, aF, af, aG int32
	var aH, aI, aJ, aK, i, ag, bt, aL, b, ah, N, aM, ai, aj, aN, aO int32
	var bu, O, aP, bv, aQ, c, aR, bw, bx, by, bz, bA, bB, bC, bD, bE int32
	var bF, bG, bH, bI, bJ, bK, bL, bM, bN, bO, bP, bQ, bR, bS, bT, bU int32
	var bV, bW, bX, bY, bZ, b0, b1, b2, b3, b4, b5, b6, b7, b8, b9, ca int32
	var cb, cc, cd, ce, cf, cg, ch, ci, cj, ck, cl, cm, cn, aS, aT, aU int32
	var P, aV, co, o, cp int32
	var j, aW, aX, aY, aZ, a0, a1, a2, a3, cq, cr, ak, cs, a4, a5, S int64
	var ct, k, p, q, r, s, t, u, v, w, f, x, cu, a6, cv, a7 int64
	var a8, cw, a9, ba, bb, bc, bd, be, bf, cx, l, bg, bh, bi, bj, bk int64
	var bl, bm, cy, cz, n, y, z, A, B, C, D, E, F, g, G, cA int64
	var bn, cB, bo, bp, cC, cD, cE, cF, cG, cH int64
	bq = m.G0
	I = bq - 16
	m.G0 = I
	J = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	Q = J + l1
	if uint32(Q) < uint32(J) {
		goto d
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	H = e + 1
	al = int32(uint32(H) >> 3)
	am = al * 7
	if uint32(e) < 8 {
		goto e
	}
	T = am
f:
	if uint32(Q) <= uint32(int32(uint32(T)>>1)) {
		goto g
	}
	an = T + 1
	if uint32(an) < uint32(Q) {
		goto h
	}
	ao = an
i:
	Fn293(m, I, 128, ao)
	a = m.M
	K = *(*int32)(unsafe.Add(a, uint32(I)+4))
	h = *(*int32)(unsafe.Add(a, uint32(I)))
	if h == 0 {
		P = K
		goto a
	}
	br = *(*int32)(unsafe.Add(a, uint32(I)+8))
	L = *(*int32)(unsafe.Add(a, uint32(l0)))
	if J == 0 {
		goto j
	}
	j = *(*int64)(unsafe.Add(a, uint32(l2)))
	aW = 56
	aX = 65280
	aY = 40
	aZ = 16711680
	a0 = 24
	a1 = 4278190080
	a2 = 8
	a3 = -1
	cq = *(*int64)(unsafe.Add(a, uint32(L)))
	cr = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	U = 0
	ap = J
	V = L
	ak = (cq ^ a3) & -9187201950435737472
k:
	if ak != 0 {
		X = U
		au = V
		S = ak
		goto l
	}
	aq = U
	ar = V
m:
	as = 8
	at = aq + as
	W = ar + as
	cs = *(*int64)(unsafe.Add(a, uint32(W)))
	a4 = -9187201950435737472
	a5 = cs & a4
	if a5 == a4 {
		aq = at
		ar = W
		goto m
	}
	X = at
	au = W
	S = a5 ^ -9187201950435737472
l:
	av = int32(uint32(base.I32_wrap_i64(base.I64_ctz(S)))>>3) + X
	ct = *(*int64)(unsafe.Add(a, uint32(L-av<<7+-128)))
	k = cr ^ ct
	p = 56
	q = 65280
	r = 40
	s = 16711680
	t = 24
	u = 4278190080
	v = 8
	w = (k<<(uint(p)%64) | k&q<<(uint(r)%64) | (k&s<<(uint(t)%64) | k&u<<(uint(v)%64)) | (int64(uint64(k)>>(uint(v)%64))&u | int64(uint64(k)>>(uint(t)%64))&s | (int64(uint64(k)>>(uint(r)%64))&q | int64(uint64(k)>>(uint(p)%64))))) * -6364136223846793006
	f = w<<(uint(p)%64) | w&q<<(uint(r)%64) | (w&s<<(uint(t)%64) | w&u<<(uint(v)%64)) | (int64(uint64(w)>>(uint(v)%64))&u | int64(uint64(w)>>(uint(t)%64))&s | (int64(uint64(w)>>(uint(r)%64))&q | int64(uint64(w)>>(uint(p)%64)))) ^ k*3278503208170049880
	x = (f<<(uint(p)%64) | f&q<<(uint(r)%64) | (f&s<<(uint(t)%64) | f&u<<(uint(v)%64)) | (int64(uint64(f)>>(uint(v)%64))&u | int64(uint64(f)>>(uint(t)%64))&s | (int64(uint64(f)>>(uint(r)%64))&q | int64(uint64(f)>>(uint(p)%64))))) * (j ^ a3)
	aw = base.I32_wrap_i64(base.I64_rotl(x<<(uint(p)%64)|x&q<<(uint(r)%64)|(x&s<<(uint(t)%64)|x&u<<(uint(v)%64))|(int64(uint64(x)>>(uint(v)%64))&u|int64(uint64(x)>>(uint(t)%64))&s|(int64(uint64(x)>>(uint(r)%64))&q|int64(uint64(x)>>(uint(p)%64))))^f*(j<<(uint(aW)%64)|j&aX<<(uint(aY)%64)|(j&aZ<<(uint(a0)%64)|j&a1<<(uint(a2)%64))|(int64(uint64(j)>>(uint(a2)%64))&a1|int64(uint64(j)>>(uint(a0)%64))&aZ|(int64(uint64(j)>>(uint(aY)%64))&aX|int64(uint64(j)>>(uint(aW)%64))))), f))
	Y = K & aw
	cu = *(*int64)(unsafe.Add(a, uint32(h+Y)))
	a6 = cu & -9187201950435737472
	if a6 != 0 {
		a8 = a6
		ay = Y
		goto n
	}
	ax = Y
	Z = 8
o:
	aa = (ax + Z) & K
	cv = *(*int64)(unsafe.Add(a, uint32(h+aa)))
	a7 = cv & -9187201950435737472
	if a7 == 0 {
		ax = aa
		Z = Z + 8
		goto o
	}
	a8 = a7
	ay = aa
n:
	az = (int32(uint32(base.I32_wrap_i64(base.I64_ctz(a8)))>>3) + ay) & K
	bs = int32(*(*int8)(unsafe.Add(a, uint32(h+az))))
	if bs < 0 {
		R = az
		goto p
	}
	cw = *(*int64)(unsafe.Add(a, uint32(h)))
	R = int32(uint32(base.I32_wrap_i64(base.I64_ctz(cw&-9187201950435737472))) >> 3)
p:
	aA = int32(uint32(aw) >> 25)
	*(*uint8)(unsafe.Add(a, uint32(h+R))) = uint8(aA)
	*(*uint8)(unsafe.Add(a, uint32(h+(R+-8)&K+8))) = uint8(aA)
	ab = -1
	aB = 7
	base.MemoryCopy(m, h+(R^ab)<<(uint(aB)%32), L+(av^ab)<<(uint(aB)%32), int32(128))
	aC = ap + ab
	if aC != 0 {
		U = X
		ap = aC
		V = au
		ak = (S + -1) & S
		goto k
	}
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = K
	*(*int32)(unsafe.Add(a, uint32(l0))) = h
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = br - J
	ac = -1
	if e == 0 {
		P = ac
		goto a
	}
	aD = (e<<7 + 135) & -128
	if e+aD == -9 {
		P = ac
		goto a
	}
	m.Env.Free(m, L-aD)
	a = m.M
	P = ac
a:
	m.G0 = I + 16
	return P
d:
	aV = m.G1
	co = m.G0
	o = co - 32
	m.G0 = o
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = 57
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = aV + 86859
	cp = 1
	*(*uint16)(unsafe.Add(a, uint32(o)+28)) = uint16(cp)
	*(*int32)(unsafe.Add(a, uint32(o)+24)) = aV + 523016
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = o + 12
	Fn2772(m, o+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	if H != 0 {
		goto q
	}
	aU = 0
r:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aU - J
	P = -1
	goto a
e:
	T = e
	goto f
h:
	ao = Q
	goto i
q:
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	aE = 0
	ad = al + base.B2i32(H&7 != aE)
	if ad == 1 {
		aJ = aE
		goto s
	}
	ae = 0
	aF = ad & 1073741822
t:
	af = d + ae
	a9 = *(*int64)(unsafe.Add(a, uint32(af)))
	ba = -1
	bb = 7
	bc = 72340172838076673
	bd = 9187201950435737471
	*(*int64)(unsafe.Add(a, uint32(af))) = int64(uint64(a9^ba)>>(uint(bb)%64))&bc + (a9 | bd)
	aG = af + 8
	be = *(*int64)(unsafe.Add(a, uint32(aG)))
	*(*int64)(unsafe.Add(a, uint32(aG))) = int64(uint64(be^ba)>>(uint(bb)%64))&bc + (be | bd)
	aH = ae + 16
	aI = aF + -2
	if aI != 0 {
		ae = aH
		aF = aI
		goto t
	}
	if ad&1 == 0 {
		goto u
	}
	aJ = aH
s:
	aK = d + aJ
	bf = *(*int64)(unsafe.Add(a, uint32(aK)))
	*(*int64)(unsafe.Add(a, uint32(aK))) = int64(uint64(bf^-1)>>7)&72340172838076673 + (bf | 9187201950435737471)
u:
	if uint32(H) < 8 {
		goto v
	}
	cx = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(d+H))) = cx
b:
	l = *(*int64)(unsafe.Add(a, uint32(l2)))
	bg = 56
	bh = 65280
	bi = 40
	bj = 16711680
	bk = 24
	bl = 4278190080
	bm = 8
	cy = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	i = 0
w:
	ag = d + i
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(ag))))
	if bt != 128 {
		goto c
	}
	aL = 7
	b = d + (i^-1)<<(uint(aL)%32)
x:
	cz = *(*int64)(unsafe.Add(a, uint32(d-i<<(uint(aL)%32)+-128)))
	n = cy ^ cz
	y = 56
	z = 65280
	A = 40
	B = 16711680
	C = 24
	D = 4278190080
	E = 8
	F = (n<<(uint(y)%64) | n&z<<(uint(A)%64) | (n&B<<(uint(C)%64) | n&D<<(uint(E)%64)) | (int64(uint64(n)>>(uint(E)%64))&D | int64(uint64(n)>>(uint(C)%64))&B | (int64(uint64(n)>>(uint(A)%64))&z | int64(uint64(n)>>(uint(y)%64))))) * -6364136223846793006
	g = F<<(uint(y)%64) | F&z<<(uint(A)%64) | (F&B<<(uint(C)%64) | F&D<<(uint(E)%64)) | (int64(uint64(F)>>(uint(E)%64))&D | int64(uint64(F)>>(uint(C)%64))&B | (int64(uint64(F)>>(uint(A)%64))&z | int64(uint64(F)>>(uint(y)%64)))) ^ n*3278503208170049880
	G = (g<<(uint(y)%64) | g&z<<(uint(A)%64) | (g&B<<(uint(C)%64) | g&D<<(uint(E)%64)) | (int64(uint64(g)>>(uint(E)%64))&D | int64(uint64(g)>>(uint(C)%64))&B | (int64(uint64(g)>>(uint(A)%64))&z | int64(uint64(g)>>(uint(y)%64))))) * (l ^ -1)
	ah = base.I32_wrap_i64(base.I64_rotl(G<<(uint(y)%64)|G&z<<(uint(A)%64)|(G&B<<(uint(C)%64)|G&D<<(uint(E)%64))|(int64(uint64(G)>>(uint(E)%64))&D|int64(uint64(G)>>(uint(C)%64))&B|(int64(uint64(G)>>(uint(A)%64))&z|int64(uint64(G)>>(uint(y)%64))))^g*(l<<(uint(bg)%64)|l&bh<<(uint(bi)%64)|(l&bj<<(uint(bk)%64)|l&bl<<(uint(bm)%64))|(int64(uint64(l)>>(uint(bm)%64))&bl|int64(uint64(l)>>(uint(bk)%64))&bj|(int64(uint64(l)>>(uint(bi)%64))&bh|int64(uint64(l)>>(uint(bg)%64))))), g))
	N = e & ah
	cA = *(*int64)(unsafe.Add(a, uint32(d+N)))
	bn = cA & -9187201950435737472
	if bn != 0 {
		aN = N
		bp = bn
		goto y
	}
	aM = N
	ai = 8
z:
	aj = (aM + ai) & e
	cB = *(*int64)(unsafe.Add(a, uint32(d+aj)))
	bo = cB & -9187201950435737472
	if bo == 0 {
		aM = aj
		ai = ai + 8
		goto z
	}
	aN = aj
	bp = bo
y:
	aO = (int32(uint32(base.I32_wrap_i64(base.I64_ctz(bp)))>>3) + aN) & e
	bu = int32(*(*int8)(unsafe.Add(a, uint32(d+aO))))
	if bu < 0 {
		O = aO
		goto A
	}
	cC = *(*int64)(unsafe.Add(a, uint32(d)))
	O = int32(uint32(base.I32_wrap_i64(base.I64_ctz(cC&-9187201950435737472))) >> 3)
A:
	if uint32((O-N^(i-N))&e) < 8 {
		goto B
	}
	aP = d + O
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(aP))))
	aQ = int32(uint32(ah) >> 25)
	*(*uint8)(unsafe.Add(a, uint32(aP))) = uint8(aQ)
	*(*uint8)(unsafe.Add(a, uint32(d+(O+-8)&e+8))) = uint8(aQ)
	c = d + (O^-1)<<7
	if bv != 255 {
		goto C
	}
	aR = 255
	*(*uint8)(unsafe.Add(a, uint32(ag))) = uint8(aR)
	*(*uint8)(unsafe.Add(a, uint32(d+e&(i+-8)+8))) = uint8(aR)
	base.MemoryCopy(m, c, b, int32(128))
c:
	if i != e {
		i = i + 1
		goto w
	}
	if uint32(e) < 8 {
		goto D
	}
	aT = am
E:
	aU = aT
	goto r
v:
	if H == 0 {
		goto b
	}
	base.MemoryCopy(m, d+8, d, H)
	goto b
B:
	aS = int32(uint32(ah) >> 25)
	*(*uint8)(unsafe.Add(a, uint32(ag))) = uint8(aS)
	*(*uint8)(unsafe.Add(a, uint32(d+e&(i+-8)+8))) = uint8(aS)
	goto c
C:
	bw = *(*int32)(unsafe.Add(a, uint32(b)+20))
	bx = *(*int32)(unsafe.Add(a, uint32(b)+16))
	cD = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(b)))
	cF = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(b))) = cF
	*(*int64)(unsafe.Add(a, uint32(c))) = cE
	cG = *(*int64)(unsafe.Add(a, uint32(b)+8))
	cH = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cH
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = cG
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = bx
	by = *(*int32)(unsafe.Add(a, uint32(b)+24))
	bz = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bz
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = bw
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = by
	bA = *(*int32)(unsafe.Add(a, uint32(b)+28))
	bB = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bB
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = bA
	bC = *(*int32)(unsafe.Add(a, uint32(b)+32))
	bD = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bD
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = bC
	bE = *(*int32)(unsafe.Add(a, uint32(b)+36))
	bF = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bF
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = bE
	bG = *(*int32)(unsafe.Add(a, uint32(b)+40))
	bH = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bH
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = bG
	bI = *(*int32)(unsafe.Add(a, uint32(b)+44))
	bJ = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bJ
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = bI
	bK = *(*int32)(unsafe.Add(a, uint32(b)+48))
	bL = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bL
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = bK
	bM = *(*int32)(unsafe.Add(a, uint32(b)+52))
	bN = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bN
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = bM
	bO = *(*int32)(unsafe.Add(a, uint32(b)+56))
	bP = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bP
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = bO
	bQ = *(*int32)(unsafe.Add(a, uint32(b)+60))
	bR = *(*int32)(unsafe.Add(a, uint32(c)+60))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bR
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = bQ
	bS = *(*int32)(unsafe.Add(a, uint32(b)+64))
	bT = *(*int32)(unsafe.Add(a, uint32(c)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bT
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = bS
	bU = *(*int32)(unsafe.Add(a, uint32(b)+68))
	bV = *(*int32)(unsafe.Add(a, uint32(c)+68))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bV
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = bU
	bW = *(*int32)(unsafe.Add(a, uint32(b)+72))
	bX = *(*int32)(unsafe.Add(a, uint32(c)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bX
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = bW
	bY = *(*int32)(unsafe.Add(a, uint32(b)+76))
	bZ = *(*int32)(unsafe.Add(a, uint32(c)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bZ
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = bY
	b0 = *(*int32)(unsafe.Add(a, uint32(b)+80))
	b1 = *(*int32)(unsafe.Add(a, uint32(c)+80))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = b1
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = b0
	b2 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	b3 = *(*int32)(unsafe.Add(a, uint32(c)+84))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = b3
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = b2
	b4 = *(*int32)(unsafe.Add(a, uint32(b)+88))
	b5 = *(*int32)(unsafe.Add(a, uint32(c)+88))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = b5
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = b4
	b6 = *(*int32)(unsafe.Add(a, uint32(b)+92))
	b7 = *(*int32)(unsafe.Add(a, uint32(c)+92))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = b7
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = b6
	b8 = *(*int32)(unsafe.Add(a, uint32(b)+96))
	b9 = *(*int32)(unsafe.Add(a, uint32(c)+96))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = b9
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = b8
	ca = *(*int32)(unsafe.Add(a, uint32(b)+100))
	cb = *(*int32)(unsafe.Add(a, uint32(c)+100))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cb
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = ca
	cc = *(*int32)(unsafe.Add(a, uint32(b)+104))
	cd = *(*int32)(unsafe.Add(a, uint32(c)+104))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cd
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = cc
	ce = *(*int32)(unsafe.Add(a, uint32(b)+108))
	cf = *(*int32)(unsafe.Add(a, uint32(c)+108))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cf
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = ce
	cg = *(*int32)(unsafe.Add(a, uint32(b)+112))
	ch = *(*int32)(unsafe.Add(a, uint32(c)+112))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ch
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = cg
	ci = *(*int32)(unsafe.Add(a, uint32(b)+116))
	cj = *(*int32)(unsafe.Add(a, uint32(c)+116))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cj
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = ci
	ck = *(*int32)(unsafe.Add(a, uint32(b)+120))
	cl = *(*int32)(unsafe.Add(a, uint32(c)+120))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cl
	*(*int32)(unsafe.Add(a, uint32(c)+120)) = ck
	cm = *(*int32)(unsafe.Add(a, uint32(b)+124))
	cn = *(*int32)(unsafe.Add(a, uint32(c)+124))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cn
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = cm
	goto x
D:
	aT = e
	goto E
}
func Fn1862(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ds, d, bd, bs, f, R, ca, cb, bP, cc, cd, U, k, dt, du, be int32
	var ce, bQ, bR, cf, cg, ch, ci, bS, bT, cj, ck, cl, g, B, cm, cn int32
	var bt, co, cp, cq, cr, bU, cs, bV, bW, ct, cu, dv, bu, cv, bX, bY int32
	var cw, cx, bZ, cy, e, cz, b0, b1, cA, b2, cB, cC, cD, cE, cF, l int32
	var b3, dw, cG, b, cH, h, C, cI, cJ, bv, cK, cL, cM, b4, bf, cN int32
	var b5, b6, cO, cP, dx, bg, cQ, dy, cR, c, cS, dz, dA, dB, dC, dD int32
	var dE, dF, dG, dH, dI, dJ, dK, dL, dM, dN, dO, dP, dQ, dR, dS, dT int32
	var dU, dV, dW, dX, dY, dZ, d0, d1, d2, d3, d4, d5, d6, d7, d8, d9 int32
	var ea, eb, ec, ed, ee, ef, eg, eh, ei, ej, ek, el, em, en, eo, ep int32
	var eq, er, es, et, eu, ev, ew, cT, cU, cV, bh, cW, ex, D, ey int32
	var ez, eA, eB, eC, cX, b7, eD, cY, cZ, bw, b8, c0, c1, eE, eF, eG int64
	var eH, bx, by, bi, bj, V, W, X, Y, Z, aa, ab, bk, bl, E, eI int64
	var eJ, eK, n, ac, ad, ae, af, ag, ah, ai, eL, eM, o, F, eN, c2 int64
	var eO, p, aj, ak, al, am, an, ao, ap, c3, eP, q, G, c4, c5, eQ int64
	var r, aq, ar, as, at, au, av, aw, eR, s, H, c6, S, bm, bz, bA int64
	var bB, bC, bD, bE, bF, I, t, ax, ay, az, aA, aB, aC, aD, i, J int64
	var eS, c7, eT, c8, c9, eU, da, db, dc, dd, de, df, dg, eV, eW, eX int64
	var eY, dh, b9, di, dj, eZ, e0, e1, e2, bG, bH, bn, bo, aE, aF, aG int64
	var aH, aI, aJ, aK, bp, bq, K, e3, e4, e5, u, aL, aM, aN, aO, aP int64
	var aQ, aR, e6, e7, v, L, e8, dk, e9, w, aS, aT, aU, aV, aW, aX int64
	var aY, dl, fa, x, N, dm, dn, fb, y, aZ, a0, a1, a2, a3, a4, a5 int64
	var fc, z, O, do, T, br, bI, bJ, bK, bL, bM, bN, bO, P, A, a6 int64
	var a7, a8, a9, ba, bb, bc, j, Q, fd, dp, fe, dq, dr, ff, fg, fh int64
	var fi, fj int64
	ds = m.G0
	d = ds - 32
	m.G0 = d
	bd = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bs = bd + 1
	if bs == 0 {
		goto h
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	R = f + 1
	ca = int32(uint32(R) >> 3)
	cb = ca * 7
	if uint32(f) < 8 {
		goto i
	}
	bP = cb
j:
	if uint32(bs) <= uint32(int32(uint32(bP)>>1)) {
		goto k
	}
	cc = bP + 1
	if uint32(cc) < uint32(bs) {
		goto l
	}
	cd = cc
m:
	Fn293(m, d, 136, cd)
	a = m.M
	U = *(*int32)(unsafe.Add(a, uint32(d)+4))
	k = *(*int32)(unsafe.Add(a, uint32(d)))
	if k == 0 {
		bh = U
		goto a
	}
	dt = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if bd != 0 {
		goto n
	}
	du = *(*int32)(unsafe.Add(a, uint32(l0)))
	cx = du
o:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = U
	*(*int32)(unsafe.Add(a, uint32(l0))) = k
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = dt - bd
	bZ = -1
	if f == 0 {
		bh = bZ
		goto a
	}
	cy = (f*136 + 143) & -8
	if f+cy == -9 {
		bh = bZ
		goto a
	}
	m.Env.Free(m, cx-cy)
	a = m.M
	bh = bZ
a:
	m.G0 = d + 32
	return bh
h:
	cW = m.G1
	ex = m.G0
	D = ex - 32
	m.G0 = D
	*(*int32)(unsafe.Add(a, uint32(D)+16)) = 57
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = cW + 86859
	ey = 1
	*(*uint16)(unsafe.Add(a, uint32(D)+28)) = uint16(ey)
	*(*int32)(unsafe.Add(a, uint32(D)+24)) = cW + 523016
	*(*int32)(unsafe.Add(a, uint32(D)+20)) = D + 12
	Fn2772(m, D+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	if R != 0 {
		goto p
	}
	cV = 0
q:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = cV - bd
	bh = -1
	goto a
i:
	bP = f
	goto j
l:
	cd = bs
	goto m
n:
	be = *(*int32)(unsafe.Add(a, uint32(l0)))
	ez = *(*int64)(unsafe.Add(a, uint32(be)))
	eA = *(*int64)(unsafe.Add(a, uint32(l1)+24))
	eB = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	eC = *(*int64)(unsafe.Add(a, uint32(l1)))
	cX = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	ce = bd
	bQ = 0
	bR = be
	b7 = (ez ^ -1) & -9187201950435737472
r:
	if b7 != 0 {
		bT = bQ
		cj = bR
		bw = b7
		goto s
	}
	cf = bQ
	cg = bR
t:
	ch = 8
	ci = cf + ch
	bS = cg + ch
	eD = *(*int64)(unsafe.Add(a, uint32(bS)))
	cY = -9187201950435737472
	cZ = eD & cY
	if cZ == cY {
		cf = ci
		cg = bS
		goto t
	}
	bT = ci
	cj = bS
	bw = cZ ^ -9187201950435737472
s:
	ck = int32(uint32(base.I32_wrap_i64(base.I64_ctz(bw)))>>3) + bT
	cl = be + (0-ck)*136
	g = *(*int32)(unsafe.Add(a, uint32(cl+-128)))
	B = *(*int32)(unsafe.Add(a, uint32(cl+-132)))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = eC
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = cX
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = eA
	*(*int64)(unsafe.Add(a, uint32(d))) = eB
	b8 = (cX + base.I64_extend_i32_u(g)) * 6364136223846793005
	if 8 < uint32(g) {
		goto u
	}
	if 1 < uint32(g) {
		goto v
	}
	c0 = 0
	if g != 1 {
		bx = c0
		by = c0
		goto b
	}
	c1 = int64(*(*uint8)(unsafe.Add(a, uint32(B))))
	bx = c1
	by = c1
b:
	bi = *(*int64)(unsafe.Add(a, uint32(d)))
	bj = bi ^ bx
	V = 56
	W = 65280
	X = 40
	Y = 16711680
	Z = 24
	aa = 4278190080
	ab = 8
	bk = *(*int64)(unsafe.Add(a, uint32(d)+8))
	bl = bk ^ by
	E = (bj<<(uint(V)%64) | bj&W<<(uint(X)%64) | (bj&Y<<(uint(Z)%64) | bj&aa<<(uint(ab)%64)) | (int64(uint64(bi)>>(uint(ab)%64))&aa | int64(uint64(bi)>>(uint(Z)%64))&Y | (int64(uint64(bi)>>(uint(X)%64))&W | int64(uint64(bi)>>(uint(V)%64))))) * (bl ^ -1)
	eI = *(*int64)(unsafe.Add(a, uint32(d)+24))
	S = base.I64_rotl(E<<(uint(V)%64)|E&W<<(uint(X)%64)|(E&Y<<(uint(Z)%64)|E&aa<<(uint(ab)%64))|(int64(uint64(E)>>(uint(ab)%64))&aa|int64(uint64(E)>>(uint(Z)%64))&Y|(int64(uint64(E)>>(uint(X)%64))&W|int64(uint64(E)>>(uint(V)%64))))^(eI+b8)^(bl<<(uint(V)%64)|bl&W<<(uint(X)%64)|(bl&Y<<(uint(Z)%64)|bl&aa<<(uint(ab)%64))|(int64(uint64(bk)>>(uint(ab)%64))&aa|int64(uint64(bk)>>(uint(Z)%64))&Y|(int64(uint64(bk)>>(uint(X)%64))&W|int64(uint64(bk)>>(uint(V)%64)))))*bj, int64(23))
d:
	bm = S ^ 255
	bz = 56
	bA = 65280
	bB = 40
	bC = 16711680
	bD = 24
	bE = 4278190080
	bF = 8
	I = (bm<<(uint(bz)%64) | bm&bA<<(uint(bB)%64) | (bm&bC<<(uint(bD)%64) | bm&bE<<(uint(bF)%64)) | (int64(uint64(S)>>(uint(bF)%64))&bE | int64(uint64(S)>>(uint(bD)%64))&bC | (int64(uint64(S)>>(uint(bB)%64))&bA | int64(uint64(S)>>(uint(bz)%64))))) * -6364136223846793006
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = I<<(uint(bz)%64) | I&bA<<(uint(bB)%64) | (I&bC<<(uint(bD)%64) | I&bE<<(uint(bF)%64)) | (int64(uint64(I)>>(uint(bF)%64))&bE | int64(uint64(I)>>(uint(bD)%64))&bC | (int64(uint64(I)>>(uint(bB)%64))&bA | int64(uint64(I)>>(uint(bz)%64)))) ^ bm*3278503208170049880
	t = *(*int64)(unsafe.Add(a, uint32(d)+24))
	ax = 56
	ay = 65280
	az = 40
	aA = 16711680
	aB = 24
	aC = 4278190080
	aD = 8
	i = *(*int64)(unsafe.Add(a, uint32(d)+16))
	J = (i<<(uint(ax)%64) | i&ay<<(uint(az)%64) | (i&aA<<(uint(aB)%64) | i&aC<<(uint(aD)%64)) | (int64(uint64(i)>>(uint(aD)%64))&aC | int64(uint64(i)>>(uint(aB)%64))&aA | (int64(uint64(i)>>(uint(az)%64))&ay | int64(uint64(i)>>(uint(ax)%64))))) * (t ^ -1)
	cr = base.I32_wrap_i64(base.I64_rotl((t<<(uint(ax)%64)|t&ay<<(uint(az)%64)|(t&aA<<(uint(aB)%64)|t&aC<<(uint(aD)%64))|(int64(uint64(t)>>(uint(aD)%64))&aC|int64(uint64(t)>>(uint(aB)%64))&aA|(int64(uint64(t)>>(uint(az)%64))&ay|int64(uint64(t)>>(uint(ax)%64)))))*i^(J<<(uint(ax)%64)|J&ay<<(uint(az)%64)|(J&aA<<(uint(aB)%64)|J&aC<<(uint(aD)%64))|(int64(uint64(J)>>(uint(aD)%64))&aC|int64(uint64(J)>>(uint(aB)%64))&aA|(int64(uint64(J)>>(uint(az)%64))&ay|int64(uint64(J)>>(uint(ax)%64))))), i))
	bU = U & cr
	eS = *(*int64)(unsafe.Add(a, uint32(k+bU)))
	c7 = eS & -9187201950435737472
	if c7 != 0 {
		c9 = c7
		ct = bU
		goto w
	}
	cs = bU
	bV = 8
x:
	bW = (cs + bV) & U
	eT = *(*int64)(unsafe.Add(a, uint32(k+bW)))
	c8 = eT & -9187201950435737472
	if c8 == 0 {
		cs = bW
		bV = bV + 8
		goto x
	}
	c9 = c8
	ct = bW
w:
	cu = (int32(uint32(base.I32_wrap_i64(base.I64_ctz(c9)))>>3) + ct) & U
	dv = int32(*(*int8)(unsafe.Add(a, uint32(k+cu))))
	if dv < 0 {
		bu = cu
		goto y
	}
	eU = *(*int64)(unsafe.Add(a, uint32(k)))
	bu = int32(uint32(base.I32_wrap_i64(base.I64_ctz(eU&-9187201950435737472))) >> 3)
y:
	cv = int32(uint32(cr) >> 25)
	*(*uint8)(unsafe.Add(a, uint32(k+bu))) = uint8(cv)
	*(*uint8)(unsafe.Add(a, uint32(k+(bu+-8)&U+8))) = uint8(cv)
	bX = -1
	bY = 136
	base.MemoryCopy(m, k+(bu^bX)*bY, be+(ck^bX)*bY, bY)
	cw = ce + bX
	if cw != 0 {
		ce = cw
		bQ = bT
		bR = cj
		b7 = (bw + -1) & bw
		goto r
	}
	cx = be
	goto o
u:
	if 16 < uint32(g) {
		goto z
	}
	eJ = *(*int64)(unsafe.Add(a, uint32(d)))
	eK = *(*int64)(unsafe.Add(a, uint32(B)))
	n = eJ ^ eK
	ac = 56
	ad = 65280
	ae = 40
	af = 16711680
	ag = 24
	ah = 4278190080
	ai = 8
	eL = *(*int64)(unsafe.Add(a, uint32(d)+8))
	eM = *(*int64)(unsafe.Add(a, uint32(B+g+-8)))
	o = eL ^ eM
	F = (n<<(uint(ac)%64) | n&ad<<(uint(ae)%64) | (n&af<<(uint(ag)%64) | n&ah<<(uint(ai)%64)) | (int64(uint64(n)>>(uint(ai)%64))&ah | int64(uint64(n)>>(uint(ag)%64))&af | (int64(uint64(n)>>(uint(ae)%64))&ad | int64(uint64(n)>>(uint(ac)%64))))) * (o ^ -1)
	eN = *(*int64)(unsafe.Add(a, uint32(d)+24))
	S = base.I64_rotl(F<<(uint(ac)%64)|F&ad<<(uint(ae)%64)|(F&af<<(uint(ag)%64)|F&ah<<(uint(ai)%64))|(int64(uint64(F)>>(uint(ai)%64))&ah|int64(uint64(F)>>(uint(ag)%64))&af|(int64(uint64(F)>>(uint(ae)%64))&ad|int64(uint64(F)>>(uint(ac)%64))))^(eN+b8)^(o<<(uint(ac)%64)|o&ad<<(uint(ae)%64)|(o&af<<(uint(ag)%64)|o&ah<<(uint(ai)%64))|(int64(uint64(o)>>(uint(ai)%64))&ah|int64(uint64(o)>>(uint(ag)%64))&af|(int64(uint64(o)>>(uint(ae)%64))&ad|int64(uint64(o)>>(uint(ac)%64)))))*n, int64(23))
	goto d
v:
	cm = B + g
	if !(3 < uint32(g)) {
		eE = int64(*(*uint8)(unsafe.Add(a, uint32(cm+-1))))
		eF = int64(*(*uint16)(unsafe.Add(a, uint32(B))))
		bx = eF
		by = eE
		goto b
	}
	eG = int64(*(*uint32)(unsafe.Add(a, uint32(cm+-4))))
	eH = int64(*(*uint32)(unsafe.Add(a, uint32(B))))
	bx = eH
	by = eG
	goto b
z:
	c2 = *(*int64)(unsafe.Add(a, uint32(d)))
	cn = B + g + -16
	eO = *(*int64)(unsafe.Add(a, uint32(cn)))
	p = c2 ^ eO
	aj = 56
	ak = 65280
	al = 40
	am = 16711680
	an = 24
	ao = 4278190080
	ap = 8
	c3 = *(*int64)(unsafe.Add(a, uint32(d)+8))
	eP = *(*int64)(unsafe.Add(a, uint32(cn)+8))
	q = c3 ^ eP
	G = (p<<(uint(aj)%64) | p&ak<<(uint(al)%64) | (p&am<<(uint(an)%64) | p&ao<<(uint(ap)%64)) | (int64(uint64(p)>>(uint(ap)%64))&ao | int64(uint64(p)>>(uint(an)%64))&am | (int64(uint64(p)>>(uint(al)%64))&ak | int64(uint64(p)>>(uint(aj)%64))))) * (q ^ -1)
	c4 = *(*int64)(unsafe.Add(a, uint32(d)+24))
	bt = B
	co = g
	c5 = base.I64_rotl(G<<(uint(aj)%64)|G&ak<<(uint(al)%64)|(G&am<<(uint(an)%64)|G&ao<<(uint(ap)%64))|(int64(uint64(G)>>(uint(ap)%64))&ao|int64(uint64(G)>>(uint(an)%64))&am|(int64(uint64(G)>>(uint(al)%64))&ak|int64(uint64(G)>>(uint(aj)%64))))^(c4+b8)^(q<<(uint(aj)%64)|q&ak<<(uint(al)%64)|(q&am<<(uint(an)%64)|q&ao<<(uint(ap)%64))|(int64(uint64(q)>>(uint(ap)%64))&ao|int64(uint64(q)>>(uint(an)%64))&am|(int64(uint64(q)>>(uint(al)%64))&ak|int64(uint64(q)>>(uint(aj)%64)))))*p, int64(23))
A:
	eQ = *(*int64)(unsafe.Add(a, uint32(bt)))
	r = c2 ^ eQ
	aq = 56
	ar = 65280
	as = 40
	at = 16711680
	au = 24
	av = 4278190080
	aw = 8
	eR = *(*int64)(unsafe.Add(a, uint32(bt)+8))
	s = c3 ^ eR
	H = (r<<(uint(aq)%64) | r&ar<<(uint(as)%64) | (r&at<<(uint(au)%64) | r&av<<(uint(aw)%64)) | (int64(uint64(r)>>(uint(aw)%64))&av | int64(uint64(r)>>(uint(au)%64))&at | (int64(uint64(r)>>(uint(as)%64))&ar | int64(uint64(r)>>(uint(aq)%64))))) * (s ^ -1)
	c6 = base.I64_rotl(H<<(uint(aq)%64)|H&ar<<(uint(as)%64)|(H&at<<(uint(au)%64)|H&av<<(uint(aw)%64))|(int64(uint64(H)>>(uint(aw)%64))&av|int64(uint64(H)>>(uint(au)%64))&at|(int64(uint64(H)>>(uint(as)%64))&ar|int64(uint64(H)>>(uint(aq)%64))))^(c5+c4)^(s<<(uint(aq)%64)|s&ar<<(uint(as)%64)|(s&at<<(uint(au)%64)|s&av<<(uint(aw)%64))|(int64(uint64(s)>>(uint(aw)%64))&av|int64(uint64(s)>>(uint(au)%64))&at|(int64(uint64(s)>>(uint(as)%64))&ar|int64(uint64(s)>>(uint(aq)%64)))))*r, int64(23))
	cp = 16
	cq = co + -16
	if uint32(cp) < uint32(cq) {
		bt = bt + cp
		co = cq
		c5 = c6
		goto A
	}
	S = c6
	goto d
p:
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	cz = 0
	b0 = ca + base.B2i32(R&7 != cz)
	if b0 == 1 {
		cE = cz
		goto B
	}
	b1 = 0
	cA = b0 & 1073741822
C:
	b2 = e + b1
	da = *(*int64)(unsafe.Add(a, uint32(b2)))
	db = -1
	dc = 7
	dd = 72340172838076673
	de = 9187201950435737471
	*(*int64)(unsafe.Add(a, uint32(b2))) = int64(uint64(da^db)>>(uint(dc)%64))&dd + (da | de)
	cB = b2 + 8
	df = *(*int64)(unsafe.Add(a, uint32(cB)))
	*(*int64)(unsafe.Add(a, uint32(cB))) = int64(uint64(df^db)>>(uint(dc)%64))&dd + (df | de)
	cC = b1 + 16
	cD = cA + -2
	if cD != 0 {
		b1 = cC
		cA = cD
		goto C
	}
	if b0&1 == 0 {
		goto D
	}
	cE = cC
B:
	cF = e + cE
	dg = *(*int64)(unsafe.Add(a, uint32(cF)))
	*(*int64)(unsafe.Add(a, uint32(cF))) = int64(uint64(dg^-1)>>7)&72340172838076673 + (dg | 9187201950435737471)
D:
	if uint32(R) < 8 {
		goto E
	}
	eV = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(e+R))) = eV
e:
	eW = *(*int64)(unsafe.Add(a, uint32(l1)+24))
	eX = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	eY = *(*int64)(unsafe.Add(a, uint32(l1)))
	dh = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	l = 0
F:
	b3 = e + l
	dw = int32(*(*uint8)(unsafe.Add(a, uint32(b3))))
	if dw != 128 {
		goto f
	}
	cG = 136
	b = e + (l^-1)*cG
	cH = e + (0-l)*cG
G:
	h = *(*int32)(unsafe.Add(a, uint32(cH+-128)))
	C = *(*int32)(unsafe.Add(a, uint32(cH+-132)))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = eY
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = dh
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = eW
	*(*int64)(unsafe.Add(a, uint32(d))) = eX
	b9 = (dh + base.I64_extend_i32_u(h)) * 6364136223846793005
	if 8 < uint32(h) {
		goto H
	}
	if 1 < uint32(h) {
		goto I
	}
	di = 0
	if h != 1 {
		bG = di
		bH = di
		goto c
	}
	dj = int64(*(*uint8)(unsafe.Add(a, uint32(C))))
	bG = dj
	bH = dj
c:
	bn = *(*int64)(unsafe.Add(a, uint32(d)))
	bo = bn ^ bG
	aE = 56
	aF = 65280
	aG = 40
	aH = 16711680
	aI = 24
	aJ = 4278190080
	aK = 8
	bp = *(*int64)(unsafe.Add(a, uint32(d)+8))
	bq = bp ^ bH
	K = (bo<<(uint(aE)%64) | bo&aF<<(uint(aG)%64) | (bo&aH<<(uint(aI)%64) | bo&aJ<<(uint(aK)%64)) | (int64(uint64(bn)>>(uint(aK)%64))&aJ | int64(uint64(bn)>>(uint(aI)%64))&aH | (int64(uint64(bn)>>(uint(aG)%64))&aF | int64(uint64(bn)>>(uint(aE)%64))))) * (bq ^ -1)
	e3 = *(*int64)(unsafe.Add(a, uint32(d)+24))
	T = base.I64_rotl(K<<(uint(aE)%64)|K&aF<<(uint(aG)%64)|(K&aH<<(uint(aI)%64)|K&aJ<<(uint(aK)%64))|(int64(uint64(K)>>(uint(aK)%64))&aJ|int64(uint64(K)>>(uint(aI)%64))&aH|(int64(uint64(K)>>(uint(aG)%64))&aF|int64(uint64(K)>>(uint(aE)%64))))^(e3+b9)^(bq<<(uint(aE)%64)|bq&aF<<(uint(aG)%64)|(bq&aH<<(uint(aI)%64)|bq&aJ<<(uint(aK)%64))|(int64(uint64(bp)>>(uint(aK)%64))&aJ|int64(uint64(bp)>>(uint(aI)%64))&aH|(int64(uint64(bp)>>(uint(aG)%64))&aF|int64(uint64(bp)>>(uint(aE)%64)))))*bo, int64(23))
g:
	br = T ^ 255
	bI = 56
	bJ = 65280
	bK = 40
	bL = 16711680
	bM = 24
	bN = 4278190080
	bO = 8
	P = (br<<(uint(bI)%64) | br&bJ<<(uint(bK)%64) | (br&bL<<(uint(bM)%64) | br&bN<<(uint(bO)%64)) | (int64(uint64(T)>>(uint(bO)%64))&bN | int64(uint64(T)>>(uint(bM)%64))&bL | (int64(uint64(T)>>(uint(bK)%64))&bJ | int64(uint64(T)>>(uint(bI)%64))))) * -6364136223846793006
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = P<<(uint(bI)%64) | P&bJ<<(uint(bK)%64) | (P&bL<<(uint(bM)%64) | P&bN<<(uint(bO)%64)) | (int64(uint64(P)>>(uint(bO)%64))&bN | int64(uint64(P)>>(uint(bM)%64))&bL | (int64(uint64(P)>>(uint(bK)%64))&bJ | int64(uint64(P)>>(uint(bI)%64)))) ^ br*3278503208170049880
	A = *(*int64)(unsafe.Add(a, uint32(d)+24))
	a6 = 56
	a7 = 65280
	a8 = 40
	a9 = 16711680
	ba = 24
	bb = 4278190080
	bc = 8
	j = *(*int64)(unsafe.Add(a, uint32(d)+16))
	Q = (j<<(uint(a6)%64) | j&a7<<(uint(a8)%64) | (j&a9<<(uint(ba)%64) | j&bb<<(uint(bc)%64)) | (int64(uint64(j)>>(uint(bc)%64))&bb | int64(uint64(j)>>(uint(ba)%64))&a9 | (int64(uint64(j)>>(uint(a8)%64))&a7 | int64(uint64(j)>>(uint(a6)%64))))) * (A ^ -1)
	b4 = base.I32_wrap_i64(base.I64_rotl((A<<(uint(a6)%64)|A&a7<<(uint(a8)%64)|(A&a9<<(uint(ba)%64)|A&bb<<(uint(bc)%64))|(int64(uint64(A)>>(uint(bc)%64))&bb|int64(uint64(A)>>(uint(ba)%64))&a9|(int64(uint64(A)>>(uint(a8)%64))&a7|int64(uint64(A)>>(uint(a6)%64)))))*j^(Q<<(uint(a6)%64)|Q&a7<<(uint(a8)%64)|(Q&a9<<(uint(ba)%64)|Q&bb<<(uint(bc)%64))|(int64(uint64(Q)>>(uint(bc)%64))&bb|int64(uint64(Q)>>(uint(ba)%64))&a9|(int64(uint64(Q)>>(uint(a8)%64))&a7|int64(uint64(Q)>>(uint(a6)%64))))), j))
	bf = f & b4
	fd = *(*int64)(unsafe.Add(a, uint32(e+bf)))
	dp = fd & -9187201950435737472
	if dp != 0 {
		cO = bf
		dr = dp
		goto J
	}
	cN = bf
	b5 = 8
K:
	b6 = (cN + b5) & f
	fe = *(*int64)(unsafe.Add(a, uint32(e+b6)))
	dq = fe & -9187201950435737472
	if dq == 0 {
		cN = b6
		b5 = b5 + 8
		goto K
	}
	cO = b6
	dr = dq
J:
	cP = (int32(uint32(base.I32_wrap_i64(base.I64_ctz(dr)))>>3) + cO) & f
	dx = int32(*(*int8)(unsafe.Add(a, uint32(e+cP))))
	if dx < 0 {
		bg = cP
		goto L
	}
	ff = *(*int64)(unsafe.Add(a, uint32(e)))
	bg = int32(uint32(base.I32_wrap_i64(base.I64_ctz(ff&-9187201950435737472))) >> 3)
L:
	if uint32((bg-bf^(l-bf))&f) < 8 {
		goto M
	}
	cQ = e + bg
	dy = int32(*(*uint8)(unsafe.Add(a, uint32(cQ))))
	cR = int32(uint32(b4) >> 25)
	*(*uint8)(unsafe.Add(a, uint32(cQ))) = uint8(cR)
	*(*uint8)(unsafe.Add(a, uint32(e+(bg+-8)&f+8))) = uint8(cR)
	c = e + (bg^-1)*136
	if dy != 255 {
		goto N
	}
	cS = 255
	*(*uint8)(unsafe.Add(a, uint32(b3))) = uint8(cS)
	*(*uint8)(unsafe.Add(a, uint32(e+f&(l+-8)+8))) = uint8(cS)
	base.MemoryCopy(m, c, b, int32(136))
f:
	if l != f {
		l = l + 1
		goto F
	}
	if uint32(f) < 8 {
		goto O
	}
	cU = cb
P:
	cV = cU
	goto q
E:
	if R == 0 {
		goto e
	}
	base.MemoryCopy(m, e+8, e, R)
	goto e
M:
	cT = int32(uint32(b4) >> 25)
	*(*uint8)(unsafe.Add(a, uint32(b3))) = uint8(cT)
	*(*uint8)(unsafe.Add(a, uint32(e+f&(l+-8)+8))) = uint8(cT)
	goto f
H:
	if 16 < uint32(h) {
		goto Q
	}
	e4 = *(*int64)(unsafe.Add(a, uint32(d)))
	e5 = *(*int64)(unsafe.Add(a, uint32(C)))
	u = e4 ^ e5
	aL = 56
	aM = 65280
	aN = 40
	aO = 16711680
	aP = 24
	aQ = 4278190080
	aR = 8
	e6 = *(*int64)(unsafe.Add(a, uint32(d)+8))
	e7 = *(*int64)(unsafe.Add(a, uint32(C+h+-8)))
	v = e6 ^ e7
	L = (u<<(uint(aL)%64) | u&aM<<(uint(aN)%64) | (u&aO<<(uint(aP)%64) | u&aQ<<(uint(aR)%64)) | (int64(uint64(u)>>(uint(aR)%64))&aQ | int64(uint64(u)>>(uint(aP)%64))&aO | (int64(uint64(u)>>(uint(aN)%64))&aM | int64(uint64(u)>>(uint(aL)%64))))) * (v ^ -1)
	e8 = *(*int64)(unsafe.Add(a, uint32(d)+24))
	T = base.I64_rotl(L<<(uint(aL)%64)|L&aM<<(uint(aN)%64)|(L&aO<<(uint(aP)%64)|L&aQ<<(uint(aR)%64))|(int64(uint64(L)>>(uint(aR)%64))&aQ|int64(uint64(L)>>(uint(aP)%64))&aO|(int64(uint64(L)>>(uint(aN)%64))&aM|int64(uint64(L)>>(uint(aL)%64))))^(e8+b9)^(v<<(uint(aL)%64)|v&aM<<(uint(aN)%64)|(v&aO<<(uint(aP)%64)|v&aQ<<(uint(aR)%64))|(int64(uint64(v)>>(uint(aR)%64))&aQ|int64(uint64(v)>>(uint(aP)%64))&aO|(int64(uint64(v)>>(uint(aN)%64))&aM|int64(uint64(v)>>(uint(aL)%64)))))*u, int64(23))
	goto g
I:
	cI = C + h
	if !(3 < uint32(h)) {
		eZ = int64(*(*uint8)(unsafe.Add(a, uint32(cI+-1))))
		e0 = int64(*(*uint16)(unsafe.Add(a, uint32(C))))
		bG = e0
		bH = eZ
		goto c
	}
	e1 = int64(*(*uint32)(unsafe.Add(a, uint32(cI+-4))))
	e2 = int64(*(*uint32)(unsafe.Add(a, uint32(C))))
	bG = e2
	bH = e1
	goto c
Q:
	dk = *(*int64)(unsafe.Add(a, uint32(d)))
	cJ = C + h + -16
	e9 = *(*int64)(unsafe.Add(a, uint32(cJ)))
	w = dk ^ e9
	aS = 56
	aT = 65280
	aU = 40
	aV = 16711680
	aW = 24
	aX = 4278190080
	aY = 8
	dl = *(*int64)(unsafe.Add(a, uint32(d)+8))
	fa = *(*int64)(unsafe.Add(a, uint32(cJ)+8))
	x = dl ^ fa
	N = (w<<(uint(aS)%64) | w&aT<<(uint(aU)%64) | (w&aV<<(uint(aW)%64) | w&aX<<(uint(aY)%64)) | (int64(uint64(w)>>(uint(aY)%64))&aX | int64(uint64(w)>>(uint(aW)%64))&aV | (int64(uint64(w)>>(uint(aU)%64))&aT | int64(uint64(w)>>(uint(aS)%64))))) * (x ^ -1)
	dm = *(*int64)(unsafe.Add(a, uint32(d)+24))
	bv = C
	cK = h
	dn = base.I64_rotl(N<<(uint(aS)%64)|N&aT<<(uint(aU)%64)|(N&aV<<(uint(aW)%64)|N&aX<<(uint(aY)%64))|(int64(uint64(N)>>(uint(aY)%64))&aX|int64(uint64(N)>>(uint(aW)%64))&aV|(int64(uint64(N)>>(uint(aU)%64))&aT|int64(uint64(N)>>(uint(aS)%64))))^(dm+b9)^(x<<(uint(aS)%64)|x&aT<<(uint(aU)%64)|(x&aV<<(uint(aW)%64)|x&aX<<(uint(aY)%64))|(int64(uint64(x)>>(uint(aY)%64))&aX|int64(uint64(x)>>(uint(aW)%64))&aV|(int64(uint64(x)>>(uint(aU)%64))&aT|int64(uint64(x)>>(uint(aS)%64)))))*w, int64(23))
R:
	fb = *(*int64)(unsafe.Add(a, uint32(bv)))
	y = dk ^ fb
	aZ = 56
	a0 = 65280
	a1 = 40
	a2 = 16711680
	a3 = 24
	a4 = 4278190080
	a5 = 8
	fc = *(*int64)(unsafe.Add(a, uint32(bv)+8))
	z = dl ^ fc
	O = (y<<(uint(aZ)%64) | y&a0<<(uint(a1)%64) | (y&a2<<(uint(a3)%64) | y&a4<<(uint(a5)%64)) | (int64(uint64(y)>>(uint(a5)%64))&a4 | int64(uint64(y)>>(uint(a3)%64))&a2 | (int64(uint64(y)>>(uint(a1)%64))&a0 | int64(uint64(y)>>(uint(aZ)%64))))) * (z ^ -1)
	do = base.I64_rotl(O<<(uint(aZ)%64)|O&a0<<(uint(a1)%64)|(O&a2<<(uint(a3)%64)|O&a4<<(uint(a5)%64))|(int64(uint64(O)>>(uint(a5)%64))&a4|int64(uint64(O)>>(uint(a3)%64))&a2|(int64(uint64(O)>>(uint(a1)%64))&a0|int64(uint64(O)>>(uint(aZ)%64))))^(dn+dm)^(z<<(uint(aZ)%64)|z&a0<<(uint(a1)%64)|(z&a2<<(uint(a3)%64)|z&a4<<(uint(a5)%64))|(int64(uint64(z)>>(uint(a5)%64))&a4|int64(uint64(z)>>(uint(a3)%64))&a2|(int64(uint64(z)>>(uint(a1)%64))&a0|int64(uint64(z)>>(uint(aZ)%64)))))*y, int64(23))
	cL = 16
	cM = cK + -16
	if uint32(cL) < uint32(cM) {
		bv = bv + cL
		cK = cM
		dn = do
		goto R
	}
	T = do
	goto g
N:
	fg = *(*int64)(unsafe.Add(a, uint32(c)))
	fh = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(c))) = fh
	*(*int64)(unsafe.Add(a, uint32(b))) = fg
	fi = *(*int64)(unsafe.Add(a, uint32(b)+8))
	fj = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = fj
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = fi
	dz = *(*int32)(unsafe.Add(a, uint32(c)+16))
	dA = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = dA
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = dz
	dB = *(*int32)(unsafe.Add(a, uint32(b)+20))
	dC = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = dC
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = dB
	dD = *(*int32)(unsafe.Add(a, uint32(b)+24))
	dE = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = dE
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = dD
	dF = *(*int32)(unsafe.Add(a, uint32(c)+28))
	dG = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = dG
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = dF
	dH = *(*int32)(unsafe.Add(a, uint32(c)+32))
	dI = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = dI
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = dH
	dJ = *(*int32)(unsafe.Add(a, uint32(b)+36))
	dK = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = dK
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = dJ
	dL = *(*int32)(unsafe.Add(a, uint32(b)+40))
	dM = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = dM
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = dL
	dN = *(*int32)(unsafe.Add(a, uint32(c)+44))
	dO = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = dO
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = dN
	dP = *(*int32)(unsafe.Add(a, uint32(c)+48))
	dQ = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = dQ
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = dP
	dR = *(*int32)(unsafe.Add(a, uint32(b)+52))
	dS = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dS
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = dR
	dT = *(*int32)(unsafe.Add(a, uint32(b)+56))
	dU = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = dU
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = dT
	dV = *(*int32)(unsafe.Add(a, uint32(c)+60))
	dW = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = dW
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = dV
	dX = *(*int32)(unsafe.Add(a, uint32(c)+64))
	dY = *(*int32)(unsafe.Add(a, uint32(b)+64))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = dY
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = dX
	dZ = *(*int32)(unsafe.Add(a, uint32(b)+68))
	d0 = *(*int32)(unsafe.Add(a, uint32(c)+68))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d0
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = dZ
	d1 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	d2 = *(*int32)(unsafe.Add(a, uint32(c)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = d2
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = d1
	d3 = *(*int32)(unsafe.Add(a, uint32(c)+76))
	d4 = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = d4
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = d3
	d5 = *(*int32)(unsafe.Add(a, uint32(c)+80))
	d6 = *(*int32)(unsafe.Add(a, uint32(b)+80))
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = d6
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = d5
	d7 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	d8 = *(*int32)(unsafe.Add(a, uint32(c)+84))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = d8
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = d7
	d9 = *(*int32)(unsafe.Add(a, uint32(b)+88))
	ea = *(*int32)(unsafe.Add(a, uint32(c)+88))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ea
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = d9
	eb = *(*int32)(unsafe.Add(a, uint32(c)+92))
	ec = *(*int32)(unsafe.Add(a, uint32(b)+92))
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = ec
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = eb
	ed = *(*int32)(unsafe.Add(a, uint32(c)+96))
	ee = *(*int32)(unsafe.Add(a, uint32(b)+96))
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = ee
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ed
	ef = *(*int32)(unsafe.Add(a, uint32(b)+100))
	eg = *(*int32)(unsafe.Add(a, uint32(c)+100))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = eg
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = ef
	eh = *(*int32)(unsafe.Add(a, uint32(b)+104))
	ei = *(*int32)(unsafe.Add(a, uint32(c)+104))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ei
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = eh
	ej = *(*int32)(unsafe.Add(a, uint32(c)+108))
	ek = *(*int32)(unsafe.Add(a, uint32(b)+108))
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = ek
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ej
	el = *(*int32)(unsafe.Add(a, uint32(c)+112))
	em = *(*int32)(unsafe.Add(a, uint32(b)+112))
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = em
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = el
	en = *(*int32)(unsafe.Add(a, uint32(b)+116))
	eo = *(*int32)(unsafe.Add(a, uint32(c)+116))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = eo
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = en
	ep = *(*int32)(unsafe.Add(a, uint32(b)+120))
	eq = *(*int32)(unsafe.Add(a, uint32(c)+120))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = eq
	*(*int32)(unsafe.Add(a, uint32(c)+120)) = ep
	er = *(*int32)(unsafe.Add(a, uint32(c)+124))
	es = *(*int32)(unsafe.Add(a, uint32(b)+124))
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = es
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = er
	et = *(*int32)(unsafe.Add(a, uint32(c)+128))
	eu = *(*int32)(unsafe.Add(a, uint32(b)+128))
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = eu
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = et
	ev = *(*int32)(unsafe.Add(a, uint32(b)+132))
	ew = *(*int32)(unsafe.Add(a, uint32(c)+132))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ew
	*(*int32)(unsafe.Add(a, uint32(c)+132)) = ev
	goto G
O:
	cU = f
	goto P
}
func Fn1863(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var bq, I, K, Q, e, H, al, am, T, an, ao, J, h, br, L, ap int32
	var U, V, aq, ar, as, at, W, X, au, av, aw, Y, ax, Z, aa, ay int32
	var az, bs, R, aA, ab, aB, aC, ac, aD, d, aE, ad, ae, aF, af, aG int32
	var aH, aI, aJ, aK, i, ag, bt, aL, b, ah, N, aM, ai, aj, aN, aO int32
	var bu, O, aP, bv, aQ, c, aR, bw, bx, by, bz, bA, bB, bC, bD, bE int32
	var bF, bG, bH, bI, bJ, bK, bL, bM, bN, bO, bP, bQ, bR, bS, bT, bU int32
	var bV, bW, bX, bY, bZ, b0, b1, b2, b3, b4, b5, b6, b7, b8, b9, ca int32
	var cb, cc, cd, ce, cf, cg, ch, ci, cj, ck, cl, cm, cn, aS, aT, aU int32
	var P, aV, co, o, cp int32
	var j, aW, aX, aY, aZ, a0, a1, a2, a3, cq, cr, ak, cs, a4, a5, S int64
	var ct, k, p, q, r, s, t, u, v, w, f, x, cu, a6, cv, a7 int64
	var a8, cw, a9, ba, bb, bc, bd, be, bf, cx, l, bg, bh, bi, bj, bk int64
	var bl, bm, cy, cz, n, y, z, A, B, C, D, E, F, g, G, cA int64
	var bn, cB, bo, bp, cC, cD, cE, cF, cG, cH int64
	bq = m.G0
	I = bq - 16
	m.G0 = I
	K = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	Q = K + 1
	if Q == 0 {
		goto d
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	H = e + 1
	al = int32(uint32(H) >> 3)
	am = al * 7
	if uint32(e) < 8 {
		goto e
	}
	T = am
f:
	if uint32(Q) <= uint32(int32(uint32(T)>>1)) {
		goto g
	}
	an = T + 1
	if uint32(an) < uint32(Q) {
		goto h
	}
	ao = an
i:
	Fn293(m, I, 128, ao)
	a = m.M
	J = *(*int32)(unsafe.Add(a, uint32(I)+4))
	h = *(*int32)(unsafe.Add(a, uint32(I)))
	if h == 0 {
		P = J
		goto a
	}
	br = *(*int32)(unsafe.Add(a, uint32(I)+8))
	L = *(*int32)(unsafe.Add(a, uint32(l0)))
	if K == 0 {
		goto j
	}
	j = *(*int64)(unsafe.Add(a, uint32(l1)))
	aW = 56
	aX = 65280
	aY = 40
	aZ = 16711680
	a0 = 24
	a1 = 4278190080
	a2 = 8
	a3 = -1
	cq = *(*int64)(unsafe.Add(a, uint32(L)))
	cr = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	ap = K
	U = 0
	V = L
	ak = (cq ^ a3) & -9187201950435737472
k:
	if ak != 0 {
		X = U
		au = V
		S = ak
		goto l
	}
	aq = U
	ar = V
m:
	as = 8
	at = aq + as
	W = ar + as
	cs = *(*int64)(unsafe.Add(a, uint32(W)))
	a4 = -9187201950435737472
	a5 = cs & a4
	if a5 == a4 {
		aq = at
		ar = W
		goto m
	}
	X = at
	au = W
	S = a5 ^ -9187201950435737472
l:
	av = int32(uint32(base.I32_wrap_i64(base.I64_ctz(S)))>>3) + X
	ct = *(*int64)(unsafe.Add(a, uint32(L-av<<7+-128)))
	k = cr ^ ct
	p = 56
	q = 65280
	r = 40
	s = 16711680
	t = 24
	u = 4278190080
	v = 8
	w = (k<<(uint(p)%64) | k&q<<(uint(r)%64) | (k&s<<(uint(t)%64) | k&u<<(uint(v)%64)) | (int64(uint64(k)>>(uint(v)%64))&u | int64(uint64(k)>>(uint(t)%64))&s | (int64(uint64(k)>>(uint(r)%64))&q | int64(uint64(k)>>(uint(p)%64))))) * -6364136223846793006
	f = w<<(uint(p)%64) | w&q<<(uint(r)%64) | (w&s<<(uint(t)%64) | w&u<<(uint(v)%64)) | (int64(uint64(w)>>(uint(v)%64))&u | int64(uint64(w)>>(uint(t)%64))&s | (int64(uint64(w)>>(uint(r)%64))&q | int64(uint64(w)>>(uint(p)%64)))) ^ k*3278503208170049880
	x = (f<<(uint(p)%64) | f&q<<(uint(r)%64) | (f&s<<(uint(t)%64) | f&u<<(uint(v)%64)) | (int64(uint64(f)>>(uint(v)%64))&u | int64(uint64(f)>>(uint(t)%64))&s | (int64(uint64(f)>>(uint(r)%64))&q | int64(uint64(f)>>(uint(p)%64))))) * (j ^ a3)
	aw = base.I32_wrap_i64(base.I64_rotl(x<<(uint(p)%64)|x&q<<(uint(r)%64)|(x&s<<(uint(t)%64)|x&u<<(uint(v)%64))|(int64(uint64(x)>>(uint(v)%64))&u|int64(uint64(x)>>(uint(t)%64))&s|(int64(uint64(x)>>(uint(r)%64))&q|int64(uint64(x)>>(uint(p)%64))))^f*(j<<(uint(aW)%64)|j&aX<<(uint(aY)%64)|(j&aZ<<(uint(a0)%64)|j&a1<<(uint(a2)%64))|(int64(uint64(j)>>(uint(a2)%64))&a1|int64(uint64(j)>>(uint(a0)%64))&aZ|(int64(uint64(j)>>(uint(aY)%64))&aX|int64(uint64(j)>>(uint(aW)%64))))), f))
	Y = J & aw
	cu = *(*int64)(unsafe.Add(a, uint32(h+Y)))
	a6 = cu & -9187201950435737472
	if a6 != 0 {
		a8 = a6
		ay = Y
		goto n
	}
	ax = Y
	Z = 8
o:
	aa = (ax + Z) & J
	cv = *(*int64)(unsafe.Add(a, uint32(h+aa)))
	a7 = cv & -9187201950435737472
	if a7 == 0 {
		ax = aa
		Z = Z + 8
		goto o
	}
	a8 = a7
	ay = aa
n:
	az = (int32(uint32(base.I32_wrap_i64(base.I64_ctz(a8)))>>3) + ay) & J
	bs = int32(*(*int8)(unsafe.Add(a, uint32(h+az))))
	if bs < 0 {
		R = az
		goto p
	}
	cw = *(*int64)(unsafe.Add(a, uint32(h)))
	R = int32(uint32(base.I32_wrap_i64(base.I64_ctz(cw&-9187201950435737472))) >> 3)
p:
	aA = int32(uint32(aw) >> 25)
	*(*uint8)(unsafe.Add(a, uint32(h+R))) = uint8(aA)
	*(*uint8)(unsafe.Add(a, uint32(h+(R+-8)&J+8))) = uint8(aA)
	ab = -1
	aB = 7
	base.MemoryCopy(m, h+(R^ab)<<(uint(aB)%32), L+(av^ab)<<(uint(aB)%32), int32(128))
	aC = ap + ab
	if aC != 0 {
		ap = aC
		U = X
		V = au
		ak = (S + -1) & S
		goto k
	}
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = J
	*(*int32)(unsafe.Add(a, uint32(l0))) = h
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = br - K
	ac = -1
	if e == 0 {
		P = ac
		goto a
	}
	aD = (e<<7 + 135) & -128
	if e+aD == -9 {
		P = ac
		goto a
	}
	m.Env.Free(m, L-aD)
	a = m.M
	P = ac
a:
	m.G0 = I + 16
	return P
d:
	aV = m.G1
	co = m.G0
	o = co - 32
	m.G0 = o
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = 57
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = aV + 86859
	cp = 1
	*(*uint16)(unsafe.Add(a, uint32(o)+28)) = uint16(cp)
	*(*int32)(unsafe.Add(a, uint32(o)+24)) = aV + 523016
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = o + 12
	Fn2772(m, o+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	if H != 0 {
		goto q
	}
	aU = 0
r:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aU - K
	P = -1
	goto a
e:
	T = e
	goto f
h:
	ao = Q
	goto i
q:
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	aE = 0
	ad = al + base.B2i32(H&7 != aE)
	if ad == 1 {
		aJ = aE
		goto s
	}
	ae = 0
	aF = ad & 1073741822
t:
	af = d + ae
	a9 = *(*int64)(unsafe.Add(a, uint32(af)))
	ba = -1
	bb = 7
	bc = 72340172838076673
	bd = 9187201950435737471
	*(*int64)(unsafe.Add(a, uint32(af))) = int64(uint64(a9^ba)>>(uint(bb)%64))&bc + (a9 | bd)
	aG = af + 8
	be = *(*int64)(unsafe.Add(a, uint32(aG)))
	*(*int64)(unsafe.Add(a, uint32(aG))) = int64(uint64(be^ba)>>(uint(bb)%64))&bc + (be | bd)
	aH = ae + 16
	aI = aF + -2
	if aI != 0 {
		ae = aH
		aF = aI
		goto t
	}
	if ad&1 == 0 {
		goto u
	}
	aJ = aH
s:
	aK = d + aJ
	bf = *(*int64)(unsafe.Add(a, uint32(aK)))
	*(*int64)(unsafe.Add(a, uint32(aK))) = int64(uint64(bf^-1)>>7)&72340172838076673 + (bf | 9187201950435737471)
u:
	if uint32(H) < 8 {
		goto v
	}
	cx = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(d+H))) = cx
b:
	l = *(*int64)(unsafe.Add(a, uint32(l1)))
	bg = 56
	bh = 65280
	bi = 40
	bj = 16711680
	bk = 24
	bl = 4278190080
	bm = 8
	cy = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	i = 0
w:
	ag = d + i
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(ag))))
	if bt != 128 {
		goto c
	}
	aL = 7
	b = d + (i^-1)<<(uint(aL)%32)
x:
	cz = *(*int64)(unsafe.Add(a, uint32(d-i<<(uint(aL)%32)+-128)))
	n = cy ^ cz
	y = 56
	z = 65280
	A = 40
	B = 16711680
	C = 24
	D = 4278190080
	E = 8
	F = (n<<(uint(y)%64) | n&z<<(uint(A)%64) | (n&B<<(uint(C)%64) | n&D<<(uint(E)%64)) | (int64(uint64(n)>>(uint(E)%64))&D | int64(uint64(n)>>(uint(C)%64))&B | (int64(uint64(n)>>(uint(A)%64))&z | int64(uint64(n)>>(uint(y)%64))))) * -6364136223846793006
	g = F<<(uint(y)%64) | F&z<<(uint(A)%64) | (F&B<<(uint(C)%64) | F&D<<(uint(E)%64)) | (int64(uint64(F)>>(uint(E)%64))&D | int64(uint64(F)>>(uint(C)%64))&B | (int64(uint64(F)>>(uint(A)%64))&z | int64(uint64(F)>>(uint(y)%64)))) ^ n*3278503208170049880
	G = (g<<(uint(y)%64) | g&z<<(uint(A)%64) | (g&B<<(uint(C)%64) | g&D<<(uint(E)%64)) | (int64(uint64(g)>>(uint(E)%64))&D | int64(uint64(g)>>(uint(C)%64))&B | (int64(uint64(g)>>(uint(A)%64))&z | int64(uint64(g)>>(uint(y)%64))))) * (l ^ -1)
	ah = base.I32_wrap_i64(base.I64_rotl(G<<(uint(y)%64)|G&z<<(uint(A)%64)|(G&B<<(uint(C)%64)|G&D<<(uint(E)%64))|(int64(uint64(G)>>(uint(E)%64))&D|int64(uint64(G)>>(uint(C)%64))&B|(int64(uint64(G)>>(uint(A)%64))&z|int64(uint64(G)>>(uint(y)%64))))^g*(l<<(uint(bg)%64)|l&bh<<(uint(bi)%64)|(l&bj<<(uint(bk)%64)|l&bl<<(uint(bm)%64))|(int64(uint64(l)>>(uint(bm)%64))&bl|int64(uint64(l)>>(uint(bk)%64))&bj|(int64(uint64(l)>>(uint(bi)%64))&bh|int64(uint64(l)>>(uint(bg)%64))))), g))
	N = e & ah
	cA = *(*int64)(unsafe.Add(a, uint32(d+N)))
	bn = cA & -9187201950435737472
	if bn != 0 {
		aN = N
		bp = bn
		goto y
	}
	aM = N
	ai = 8
z:
	aj = (aM + ai) & e
	cB = *(*int64)(unsafe.Add(a, uint32(d+aj)))
	bo = cB & -9187201950435737472
	if bo == 0 {
		aM = aj
		ai = ai + 8
		goto z
	}
	aN = aj
	bp = bo
y:
	aO = (int32(uint32(base.I32_wrap_i64(base.I64_ctz(bp)))>>3) + aN) & e
	bu = int32(*(*int8)(unsafe.Add(a, uint32(d+aO))))
	if bu < 0 {
		O = aO
		goto A
	}
	cC = *(*int64)(unsafe.Add(a, uint32(d)))
	O = int32(uint32(base.I32_wrap_i64(base.I64_ctz(cC&-9187201950435737472))) >> 3)
A:
	if uint32((O-N^(i-N))&e) < 8 {
		goto B
	}
	aP = d + O
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(aP))))
	aQ = int32(uint32(ah) >> 25)
	*(*uint8)(unsafe.Add(a, uint32(aP))) = uint8(aQ)
	*(*uint8)(unsafe.Add(a, uint32(d+(O+-8)&e+8))) = uint8(aQ)
	c = d + (O^-1)<<7
	if bv != 255 {
		goto C
	}
	aR = 255
	*(*uint8)(unsafe.Add(a, uint32(ag))) = uint8(aR)
	*(*uint8)(unsafe.Add(a, uint32(d+e&(i+-8)+8))) = uint8(aR)
	base.MemoryCopy(m, c, b, int32(128))
c:
	if i != e {
		i = i + 1
		goto w
	}
	if uint32(e) < 8 {
		goto D
	}
	aT = am
E:
	aU = aT
	goto r
v:
	if H == 0 {
		goto b
	}
	base.MemoryCopy(m, d+8, d, H)
	goto b
B:
	aS = int32(uint32(ah) >> 25)
	*(*uint8)(unsafe.Add(a, uint32(ag))) = uint8(aS)
	*(*uint8)(unsafe.Add(a, uint32(d+e&(i+-8)+8))) = uint8(aS)
	goto c
C:
	bw = *(*int32)(unsafe.Add(a, uint32(b)+20))
	bx = *(*int32)(unsafe.Add(a, uint32(b)+16))
	cD = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(b)))
	cF = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(b))) = cF
	*(*int64)(unsafe.Add(a, uint32(c))) = cE
	cG = *(*int64)(unsafe.Add(a, uint32(b)+8))
	cH = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cH
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = cG
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = bx
	by = *(*int32)(unsafe.Add(a, uint32(b)+24))
	bz = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bz
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = bw
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = by
	bA = *(*int32)(unsafe.Add(a, uint32(b)+28))
	bB = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bB
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = bA
	bC = *(*int32)(unsafe.Add(a, uint32(b)+32))
	bD = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bD
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = bC
	bE = *(*int32)(unsafe.Add(a, uint32(b)+36))
	bF = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bF
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = bE
	bG = *(*int32)(unsafe.Add(a, uint32(b)+40))
	bH = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bH
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = bG
	bI = *(*int32)(unsafe.Add(a, uint32(b)+44))
	bJ = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bJ
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = bI
	bK = *(*int32)(unsafe.Add(a, uint32(b)+48))
	bL = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bL
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = bK
	bM = *(*int32)(unsafe.Add(a, uint32(b)+52))
	bN = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bN
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = bM
	bO = *(*int32)(unsafe.Add(a, uint32(b)+56))
	bP = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bP
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = bO
	bQ = *(*int32)(unsafe.Add(a, uint32(b)+60))
	bR = *(*int32)(unsafe.Add(a, uint32(c)+60))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bR
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = bQ
	bS = *(*int32)(unsafe.Add(a, uint32(b)+64))
	bT = *(*int32)(unsafe.Add(a, uint32(c)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bT
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = bS
	bU = *(*int32)(unsafe.Add(a, uint32(b)+68))
	bV = *(*int32)(unsafe.Add(a, uint32(c)+68))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bV
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = bU
	bW = *(*int32)(unsafe.Add(a, uint32(b)+72))
	bX = *(*int32)(unsafe.Add(a, uint32(c)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bX
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = bW
	bY = *(*int32)(unsafe.Add(a, uint32(b)+76))
	bZ = *(*int32)(unsafe.Add(a, uint32(c)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bZ
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = bY
	b0 = *(*int32)(unsafe.Add(a, uint32(b)+80))
	b1 = *(*int32)(unsafe.Add(a, uint32(c)+80))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = b1
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = b0
	b2 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	b3 = *(*int32)(unsafe.Add(a, uint32(c)+84))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = b3
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = b2
	b4 = *(*int32)(unsafe.Add(a, uint32(b)+88))
	b5 = *(*int32)(unsafe.Add(a, uint32(c)+88))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = b5
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = b4
	b6 = *(*int32)(unsafe.Add(a, uint32(b)+92))
	b7 = *(*int32)(unsafe.Add(a, uint32(c)+92))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = b7
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = b6
	b8 = *(*int32)(unsafe.Add(a, uint32(b)+96))
	b9 = *(*int32)(unsafe.Add(a, uint32(c)+96))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = b9
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = b8
	ca = *(*int32)(unsafe.Add(a, uint32(b)+100))
	cb = *(*int32)(unsafe.Add(a, uint32(c)+100))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cb
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = ca
	cc = *(*int32)(unsafe.Add(a, uint32(b)+104))
	cd = *(*int32)(unsafe.Add(a, uint32(c)+104))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cd
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = cc
	ce = *(*int32)(unsafe.Add(a, uint32(b)+108))
	cf = *(*int32)(unsafe.Add(a, uint32(c)+108))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cf
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = ce
	cg = *(*int32)(unsafe.Add(a, uint32(b)+112))
	ch = *(*int32)(unsafe.Add(a, uint32(c)+112))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ch
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = cg
	ci = *(*int32)(unsafe.Add(a, uint32(b)+116))
	cj = *(*int32)(unsafe.Add(a, uint32(c)+116))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cj
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = ci
	ck = *(*int32)(unsafe.Add(a, uint32(b)+120))
	cl = *(*int32)(unsafe.Add(a, uint32(c)+120))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cl
	*(*int32)(unsafe.Add(a, uint32(c)+120)) = ck
	cm = *(*int32)(unsafe.Add(a, uint32(b)+124))
	cn = *(*int32)(unsafe.Add(a, uint32(c)+124))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cn
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = cm
	goto x
D:
	aT = e
	goto E
}
func Fn1865(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aO, b, aP, u, S, aQ, aR, aS, aT, aU, j, T, v, aV, aW, aX int32
	var w, aY, aZ, U, V, k, a0, a1, a2, a3, W, a4, X, a5, a6, l int32
	var Y, x, a7, a8, a9, y, ba, bb, bc, Z, o, z, bd, A, B, be int32
	var C, aa, bf, ab, bg, bh, ac, ad, D, bi, bj, bk, E, bl, bm, bn int32
	var ae, F, bo, bp, bq, G, br, bs, bt, af, bu, f, bv, bw, p, ag int32
	var bx, g, by, bz, bA, bB, ah, bC, bD, bE, bF, bG, ai, bH, bI, bJ int32
	var bK, bL, bM, bN, q, bO, bP, h, H, aj, bQ, bR, bS, ak, al, am int32
	var bT, bU, an, bV, bW, bX, I, ao, bY, bZ, b0, d, b1, b2, b3, b4 int32
	var b5, J, b6, ap, K, aq, ar, b7, e, b8, L, b9, c, as, at, ca int32
	var cb, cc, cd, r, N, n, ce, cf, au, cg, i, ch, av, ci, O, aw int32
	var cj int32
	var s, ck, ax, ay, az, aA, cl, cm, cn, co, aB, aC, aD, aE, aF, aG int64
	var aH, aI, cp, cq, cr, cs, ct, cu, cv, cw, cx, cy, cz, cA, cB, t int64
	var P, Q, R, aJ, aK, aL, aM, aN int64
	aO = m.G0
	b = aO - 624
	m.G0 = b
	aP = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[12])))
	if u <= -1 {
		goto k
	}
	S = m.G1
	*(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[12]))) = u + 1
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(S)+uint32(_consts[64]))))
	if aQ == 0 {
		goto l
	}
	Fn186(m)
	a = m.M
l:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	s = 0
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = s
	*(*int64)(unsafe.Add(a, uint32(b))) = s
	aR = m.G1
	Fn249(m, b+536, aR+498276, l1, l2, l3, b, 9)
	a = m.M
	ck = *(*int64)(unsafe.Add(a, uint32(b)+536))
	if ck != 1 {
		goto m
	}
	aS = *(*int32)(unsafe.Add(a, uint32(b)+568))
	aT = *(*int32)(unsafe.Add(a, uint32(b)+564))
	aU = *(*int32)(unsafe.Add(a, uint32(b)+560))
	r = aT
	N = aU
	n = aS
e:
	if N != 1 {
		goto n
	}
	if r != 0 {
		goto o
	}
	m.Env.PyErr_SetRaisedException(m, n)
	a = m.M
	O = 0
f:
	aw = m.G1
	cj = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[12]))) = cj + -1
	m.G0 = b + 624
	return O
g:
	cb = *(*int32)(unsafe.Add(a, uint32(b)+80))
	cc = *(*int32)(unsafe.Add(a, uint32(b)+84))
	cd = *(*int32)(unsafe.Add(a, uint32(b)+88))
	r = cc
	N = cb
	n = cd
	goto e
p:
	Fn2748(m, 12, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	L = m.G1
	b9 = m.G0
	c = b9 - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(c))) = L + 461977
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = L + 495508
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b + 623
	as = m.G2
	aN = 32
	at = 8
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = base.I64_extend_i32_u(as+28)<<(uint(aN)%64) | base.I64_extend_i32_u(c+at)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = base.I64_extend_i32_u(as+at)<<(uint(aN)%64) | base.I64_extend_i32_u(c)
	ca = m.G1
	Fn217(m, ca+3518, c+16, L+594668)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
r:
	ar = m.G1
	b7 = m.G0
	e = b7 - 32
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 155
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = ar + 202413
	b8 = 1
	*(*uint16)(unsafe.Add(a, uint32(e)+28)) = uint16(b8)
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = ar + 523828
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = e + 12
	Fn2772(m, e+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	b5 = m.G0
	J = b5 - 16
	m.G0 = J
	if u != -1 {
		goto s
	}
	b6 = m.G2
	ap = 8
	K = m.G1
	*(*int64)(unsafe.Add(a, uint32(J)+8)) = base.I64_extend_i32_u(b6+ap)<<32 | base.I64_extend_i32_u(K+525876)
	Fn217(m, K+3861, J+ap, K+526108)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	j = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = j
	T = *(*int32)(unsafe.Add(a, uint32(b)))
	if T == j {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = T
	v = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if v == 0 {
		goto t
	}
	aV = m.G15
	if v != aV {
		goto u
	}
	w = 2
v:
	aY = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+96)) = uint8(aY)
	*(*uint8)(unsafe.Add(a, uint32(b)+97)) = uint8(w)
	U = w
w:
	V = 0
	k = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if k == V {
		l = V
		goto c
	}
	a0 = m.G15
	if k == a0 {
		l = 0
		goto c
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(a1)+87)))
	if a2&16 != 0 {
		goto x
	}
	a3 = m.G6
	W = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < W {
		goto y
	}
	a4 = m.G6
	*(*int32)(unsafe.Add(a, uint32(a4))) = W + 1
y:
	X = b + 536
	a5 = m.G6
	Fn274(m, X, k, a5)
	a = m.M
	a6 = m.G1
	Fn265(m, b+144, a6+53747, 5, X)
	a = m.M
	d = b + 136
b:
	b1 = *(*int32)(unsafe.Add(a, uint32(d)+32))
	b2 = *(*int32)(unsafe.Add(a, uint32(d)+28))
	b3 = *(*int32)(unsafe.Add(a, uint32(d)+24))
	r = b2
	N = b3
	n = b1
	goto e
z:
	b4 = *(*int32)(unsafe.Add(a, uint32(b)+500))
	O = b4
	goto f
A:
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+526)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+518)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+510)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+502)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = aM
	b0 = m.G1
	Fn265(m, b+104, b0+53741, 6, b+536)
	a = m.M
	d = b + 96
	goto b
t:
	aZ = 512
	*(*uint16)(unsafe.Add(a, uint32(b)+96)) = uint16(aZ)
	U = 2
	goto w
u:
	Fn314(m, b+536, v)
	a = m.M
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(b)+536)))
	if aW != 0 {
		goto A
	}
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(b)+537)))
	w = aX
	goto v
c:
	Y = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = l
	x = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if x == Y {
		goto B
	}
	a7 = m.G15
	if x != a7 {
		goto C
	}
	y = 2
D:
	ba = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+176)) = uint8(ba)
	*(*uint8)(unsafe.Add(a, uint32(b)+177)) = uint8(y)
	Z = y
E:
	o = 0
	z = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if z == o {
		A = o
		goto h
	}
	bd = m.G15
	if z == bd {
		A = 0
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = z
	A = b + 48
h:
	B = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if B == 0 {
		C = o
		goto i
	}
	be = m.G15
	if B == be {
		C = o
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = B
	C = b + 52
i:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if aa == 0 {
		goto F
	}
	Fn1259(m, b+536, aa)
	a = m.M
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(b)+536)))
	if bf != 0 {
		goto G
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(b)+537)))
	*(*uint8)(unsafe.Add(a, uint32(b)+217)) = uint8(ab)
	bg = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+216)) = uint8(bg)
	ad = ab
H:
	D = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if D == 0 {
		goto I
	}
	bi = m.G15
	if D != bi {
		goto J
	}
	E = 2
K:
	bl = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+256)) = uint8(bl)
	*(*uint8)(unsafe.Add(a, uint32(b)+257)) = uint8(E)
	ae = E
L:
	F = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if F == 0 {
		goto M
	}
	bo = m.G15
	if F != bo {
		goto N
	}
	G = 2
O:
	br = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+296)) = uint8(br)
	*(*uint8)(unsafe.Add(a, uint32(b)+297)) = uint8(G)
	af = G
P:
	if l != 0 {
		goto Q
	}
	an = 255
R:
	bV = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	Fn1866(m, b+496, bV, bW, b+40, U, an, Z, A, C, ad, ae, af)
	a = m.M
	bX = *(*int32)(unsafe.Add(a, uint32(b)+496))
	if bX == -1 {
		goto z
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	ao = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ao {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = ao + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = -1
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+73)))
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+74)))
	Fn1867(m, b+64, I, 0, b+496, b+536, bY, bZ)
	a = m.M
	goto g
x:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k
	l = b + 44
	goto c
B:
	bc = 512
	*(*uint16)(unsafe.Add(a, uint32(b)+176)) = uint16(bc)
	Z = 2
	goto E
T:
	ax = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+526)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+518)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+510)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+502)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = aA
	bb = m.G1
	Fn265(m, b+184, bb+53787, 15, b+536)
	a = m.M
	d = b + 176
	goto b
C:
	Fn314(m, b+536, x)
	a = m.M
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+536)))
	if a8 != 0 {
		goto T
	}
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+537)))
	y = a9
	goto D
F:
	ac = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+216)) = uint16(ac)
	ad = ac
	goto H
G:
	cl = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = co
	bh = m.G1
	Fn265(m, b+224, bh+43583, 13, b+496)
	a = m.M
	d = b + 216
	goto b
I:
	bn = 512
	*(*uint16)(unsafe.Add(a, uint32(b)+256)) = uint16(bn)
	ae = 2
	goto L
U:
	aB = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+526)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+518)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+510)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+502)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = aE
	bm = m.G1
	Fn265(m, b+264, bm+52687, 8, b+536)
	a = m.M
	d = b + 256
	goto b
J:
	Fn314(m, b+536, D)
	a = m.M
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(b)+536)))
	if bj != 0 {
		goto U
	}
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(b)+537)))
	E = bk
	goto K
M:
	bt = 512
	*(*uint16)(unsafe.Add(a, uint32(b)+296)) = uint16(bt)
	af = 2
	goto P
V:
	aF = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+526)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+518)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+510)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+502)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = aI
	bs = m.G1
	Fn265(m, b+304, bs+53765, 7, b+536)
	a = m.M
	d = b + 296
	goto b
N:
	Fn314(m, b+536, F)
	a = m.M
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(b)+536)))
	if bp != 0 {
		goto V
	}
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(b)+537)))
	G = bq
	goto O
Q:
	bu = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(b)+604)) = 0
	f = m.Env.PyUnicode_AsUTF8AndSize(m, bu, b+604)
	a = m.M
	if f != 0 {
		goto W
	}
	Fn239(m, b+544)
	a = m.M
	cp = *(*int64)(unsafe.Add(a, uint32(b)+548))
	*(*int64)(unsafe.Add(a, uint32(b)+468)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(b)+556))
	*(*int64)(unsafe.Add(a, uint32(b)+476)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(b)+564))
	*(*int64)(unsafe.Add(a, uint32(b)+484)) = cr
	bv = *(*int32)(unsafe.Add(a, uint32(b)+572))
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = bv
	bw = *(*int32)(unsafe.Add(a, uint32(b)+544))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = bw
X:
	cy = *(*int64)(unsafe.Add(a, uint32(b)+466))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(b)+458))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(b)+474))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(b)+482))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = cB
	t = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+446)) = t
	P = *(*int64)(unsafe.Add(a, uint32(b)+422))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+430))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+438))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+370)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+362)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+354)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+346)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = P
	goto g
Y:
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(b)+457)))
	an = bU
	goto R
W:
	p = b + 456
	ag = *(*int32)(unsafe.Add(a, uint32(b)+604))
	bx = m.G0
	g = bx - 16
	m.G0 = g
	switch ag + -5 {
	case 0:
		goto Z
	case 1:
		goto aa
	default:
	}
j:
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = ag
	*(*int32)(unsafe.Add(a, uint32(g))) = f
	bG = m.G2
	ai = 8
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = base.I64_extend_i32_u(bG+ai)<<32 | base.I64_extend_i32_u(g)
	bH = m.G1
	Fn975(m, b+464, bH+30104, g+ai)
	a = m.M
	bI = 1
	*(*uint8)(unsafe.Add(a, uint32(p))) = uint8(bI)
d:
	m.G0 = g + 16
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(b)+456)))
	if bK != 1 {
		goto Y
	}
	cs = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = cv
	*(*int32)(unsafe.Add(a, uint32(b)+600)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = 4294967296
	bL = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+608)) = bL + 518148
	*(*int64)(unsafe.Add(a, uint32(b)+612)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(b)+604)) = b + 592
	bM = Fn438(m, b+536, b+604)
	a = m.M
	if bM != 0 {
		goto q
	}
	bN = *(*int32)(unsafe.Add(a, uint32(b)+600))
	*(*int32)(unsafe.Add(a, uint32(b)+584)) = bN
	cw = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = cw
	q = m.Env.Malloc(m, int32(12))
	a = m.M
	if q == 0 {
		goto p
	}
	bO = *(*int32)(unsafe.Add(a, uint32(b)+584))
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = bO
	cx = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(q))) = cx
	bP = *(*int32)(unsafe.Add(a, uint32(b)+552))
	if bP == 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+560))
	H = *(*int32)(unsafe.Add(a, uint32(b)+556))
	if H == 0 {
		goto ab
	}
	aj = *(*int32)(unsafe.Add(a, uint32(h)))
	if aj == 0 {
		goto ac
	}
	m.T0[aj].(func(*base.Module, int32))(m, H)
	a = m.M
ac:
	bQ = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if bQ == 0 {
		goto a
	}
	m.Env.Free(m, H)
	a = m.M
a:
	am = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+492)) = uint8(am)
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+480)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+464)) = uint8(am)
	bT = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = bT + 493696
	goto X
ad:
	bJ = 512
	*(*uint16)(unsafe.Add(a, uint32(p))) = uint16(bJ)
	goto d
aa:
	bB = *(*int32)(unsafe.Add(a, uint32(f)))
	ah = f + 4
	bC = int32(*(*uint16)(unsafe.Add(a, uint32(ah))))
	if bB^1651666790|(bC^25705) != 0 {
		goto ae
	}
	bD = 256
	*(*uint16)(unsafe.Add(a, uint32(p))) = uint16(bD)
	goto d
Z:
	by = *(*int32)(unsafe.Add(a, uint32(f)))
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(f+4))))
	if by^1869376609|(bz^119) != 0 {
		goto j
	}
	bA = 0
	*(*uint16)(unsafe.Add(a, uint32(p))) = uint16(bA)
	goto d
ae:
	bE = *(*int32)(unsafe.Add(a, uint32(f)))
	bF = int32(*(*uint16)(unsafe.Add(a, uint32(ah))))
	if bE^1869506409|(bF^25970) == 0 {
		goto ad
	}
	goto j
ab:
	bR = m.G1
	bS = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[12])))
	if !(0 < bS) {
		Fn224(m, h)
		a = m.M
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ak {
		goto a
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = al
	if al != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto a
s:
	aq = m.G1
	Fn217(m, aq+205496, 125, aq+526124)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	au = m.G1
	cg = m.G0
	i = cg - 16
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = 60
	*(*int32)(unsafe.Add(a, uint32(i))) = au + 205295
	ch = m.G2
	av = 8
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = base.I64_extend_i32_u(ch+av)<<32 | base.I64_extend_i32_u(i)
	ci = m.G1
	Fn217(m, ci+3861, i+av, au+525980)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	ce = *(*int32)(unsafe.Add(a, uint32(n+4)))
	cf = *(*int32)(unsafe.Add(a, uint32(n+12)))
	Fn190(m, r, ce, cf)
	a = m.M
	O = 0
	goto f
}
func Fn1934(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var a4, b, a5, E, F, a6, p, G, a7, a8, H, o, q, a9, l, n int32
	var r, I, J, K, ba, bb, bc, L, N, bd, be, bf, bg, bh, e, O int32
	var P, bi, s, bj, f, Q, R, bk, S, t, T, U, V, bl, bm, bn int32
	var W, X, bo, bp, bq, br, bs, g, Y, Z, bt, u, bu, h, aa, ab int32
	var bv, ac, v, ad, ae, af, bw, bx, by, ag, ah, bz, bA, bB, bC, bD int32
	var i, ai, aj, bE, w, bF, j, ak, al, bG, am, x, an, ao, ap, bH int32
	var bI, bJ, aq, ar, bK, bL, as, at, bM, d, bN, bO, y, bP, au, bQ int32
	var bR, bS, bT, z, av, aw, ax, bU, bV, bW, bX, bY, k, ay, az, aA int32
	var bZ, b0, aB, b1 int32
	var b2, b3, b4, b5, b6, b7, b8, aC, b9, ca, c, aD, A, aE, aF, aG int64
	var cb, cc, cd, ce, aH, cf, cg, aI, aJ, B, aK, aL, aM, ch, ci, cj int64
	var ck, aN, cl, cm, aO, aP, C, aQ, aR, aS, cn, co, cp, cq, aT, cr int64
	var cs, aU, aV, D, aW, aX, aY, ct, cu, cv, cw, aZ, cx, cy, cz, cA int64
	var cB, cC, cD, cE, cF, cG, cH, cI, cJ, a0, a1, a2, a3, cK, cL, cM int64
	var cN int64
	a4 = m.G0
	b = a4 - 192
	m.G0 = b
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+72)))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+14)))
	if E == 2 {
		goto p
	}
	F = E
q:
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+73)))
	Fn1787(m, b+104, l2, F&3, a6)
	a = m.M
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+108))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+116))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = b3
	p = int32(*(*uint8)(unsafe.Add(a, uint32(b)+124)))
	G = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if G == -1 {
		goto r
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+140))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = a7
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+133))
	*(*int64)(unsafe.Add(a, uint32(l0)+29)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+125))
	*(*int64)(unsafe.Add(a, uint32(l0)+21)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = b7
	*(*uint8)(unsafe.Add(a, uint32(l0)+20)) = uint8(p)
	*(*int32)(unsafe.Add(a, uint32(l0))) = G
a:
	m.G0 = b + 192
	return
p:
	F = a5
	goto q
r:
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+38)))
	switch a8 {
	default:
	case 1:
		goto s
	case 2:
		H = p
		goto m
	}
n:
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = b8
	aC = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b))) = aC
	o = base.I32_wrap_i64(aC)
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	if q == -1 {
		goto c
	}
	if o == 2 {
		goto t
	}
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+116)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+108)) = ca
u:
	c = *(*int64)(unsafe.Add(a, uint32(b)+116))
	l = *(*int32)(unsafe.Add(a, uint32(b)+112))
	n = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if q == 2 {
		goto d
	}
	aD = int64(uint64(c) >> 48)
	if q&n != 0 {
		goto v
	}
	r = 255
	I = 3600
	J = 60
	K = base.I32_wrap_i64(int64(uint64(c)>>32))&r*I + base.I32_wrap_i64(aD)&r + base.I32_wrap_i64(int64(uint64(c)>>40))&r*J
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+13)))
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+12)))
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+14)))
	L = ba*J + bb*I + bc
	if K == L {
		goto w
	}
	N = base.B2i32(uint32(K) <= uint32(L))
x:
	if N == 0 {
		goto e
	}
d:
	S = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if S == 2 {
		goto f
	}
	aJ = int64(uint64(c) >> 48)
	if n&S&1 != 0 {
		goto y
	}
	t = 255
	T = 3600
	U = 60
	V = base.I32_wrap_i64(int64(uint64(c)>>32))&t*T + base.I32_wrap_i64(aJ)&t + base.I32_wrap_i64(int64(uint64(c)>>40))&t*U
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+29)))
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+28)))
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+30)))
	W = bl*U + bm*T + bn
	if V == W {
		goto z
	}
	X = base.B2i32(uint32(V) < uint32(W))
A:
	if X == 0 {
		goto g
	}
f:
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if ac == 2 {
		goto h
	}
	aP = int64(uint64(c) >> 48)
	if n&ac&1 != 0 {
		goto B
	}
	v = 255
	ad = 3600
	ae = 60
	af = base.I32_wrap_i64(int64(uint64(c)>>32))&v*ad + base.I32_wrap_i64(aP)&v + base.I32_wrap_i64(int64(uint64(c)>>40))&v*ae
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+45)))
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+44)))
	by = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+46)))
	ag = bw*ae + bx*ad + by
	if af == ag {
		goto C
	}
	ah = base.B2i32(uint32(ag) <= uint32(af))
D:
	if ah == 0 {
		goto i
	}
h:
	am = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	if am == 2 {
		goto j
	}
	aV = int64(uint64(c) >> 48)
	if n&am&1 != 0 {
		goto E
	}
	x = 255
	an = 3600
	ao = 60
	ap = base.I32_wrap_i64(int64(uint64(c)>>32))&x*an + base.I32_wrap_i64(aV)&x + base.I32_wrap_i64(int64(uint64(c)>>40))&x*ao
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+61)))
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+60)))
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+62)))
	aq = bH*ao + bI*an + bJ
	if ap == aq {
		goto F
	}
	ar = base.B2i32(uint32(aq) < uint32(ap))
G:
	if ar == 0 {
		goto k
	}
j:
	au = *(*int32)(unsafe.Add(a, uint32(l1)+64))
	if au == -1 {
		goto c
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(l1)+68))
	Fn2059(m, b+104, au, bQ, n, l, l2)
	a = m.M
	bR = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if bR == -1 {
		goto c
	}
	cy = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cC
b:
	if o != 2 {
		goto a
	}
H:
	z = *(*int32)(unsafe.Add(a, uint32(b)+4))
	av = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < av {
		goto a
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aw
	if aw != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	goto a
m:
	*(*uint8)(unsafe.Add(a, uint32(l3)+38)) = uint8(H)
	goto n
s:
	if p&255 != 0 {
		goto n
	}
	H = 0
	goto m
c:
	ax = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if o == 2 {
		aB = ax
		goto o
	}
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(b)+14)))
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(b)+13)))
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	bX = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Fn2060(m, b+104, o, ax)
	a = m.M
	bY = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if bY != 1 {
		goto I
	}
	cG = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cJ
J:
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = a3
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+108)) = a3
	cK = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = cK
	*(*int64)(unsafe.Add(a, uint32(b)+116)) = a2
	cL = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = cL
	*(*int64)(unsafe.Add(a, uint32(b)+124)) = a1
	cM = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = cM
	*(*int64)(unsafe.Add(a, uint32(b)+132)) = a0
	cN = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = cN
	b1 = *(*int32)(unsafe.Add(a, uint32(b)+136))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = b1
	goto a
K:
	cD = *(*int64)(unsafe.Add(a, uint32(b)+124))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(b)+132))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = cE
	bS = *(*int32)(unsafe.Add(a, uint32(b)+140))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = bS
	bT = *(*int32)(unsafe.Add(a, uint32(b)+112))
	cF = *(*int64)(unsafe.Add(a, uint32(b)+116))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = cF
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = bT
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto H
t:
	Fn477(m, b+104, b|4)
	a = m.M
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if a9 != 0 {
		goto K
	}
	goto u
e:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 4294967296
	bf = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bf + 518148
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = b + 64
	bg = Fn474(m, l1, b+104)
	a = m.M
	if bg != 0 {
		goto L
	}
	bh = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bh
	cf = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cf
	e = m.Env.Malloc(m, int32(72))
	a = m.M
	if e == 0 {
		goto M
	}
	O = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < O {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = O + 1
N:
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = -2147483645
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = -2147483626
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = l2
	P = -1
	*(*int32)(unsafe.Add(a, uint32(e))) = P
	cg = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(e)+28)) = cg
	bi = *(*int32)(unsafe.Add(a, uint32(b)+152))
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = bi
	*(*int32)(unsafe.Add(a, uint32(e)+56)) = P
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	goto b
w:
	be = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if uint32(base.I32_wrap_i64(c)) <= uint32(be) {
		goto d
	}
	goto e
O:
	bd = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if uint32(base.I32_wrap_i64(c)) <= uint32(bd) {
		goto d
	}
	goto e
v:
	A = 255
	aE = 3600
	aF = 60
	aG = aD&A - base.I64_extend_i32_s(l) + int64(uint64(c)>>32)&A*aE + int64(uint64(c)>>40)&A*aF
	cb = int64(*(*uint8)(unsafe.Add(a, uint32(l1)+12)))
	cc = int64(*(*int32)(unsafe.Add(a, uint32(l1)+4)))
	cd = int64(*(*uint8)(unsafe.Add(a, uint32(l1)+13)))
	ce = int64(*(*uint8)(unsafe.Add(a, uint32(l1)+14)))
	aH = cb*aE - cc + cd*aF + ce
	if aG == aH {
		goto O
	}
	N = base.B2i32(aG <= aH)
	goto x
M:
	Fn2748(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
L:
	s = m.G1
	bj = m.G0
	f = bj - 32
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(f))) = s + 461977
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = s + 495508
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = b + 191
	Q = m.G2
	aI = 32
	R = 8
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = base.I64_extend_i32_u(Q+28)<<(uint(aI)%64) | base.I64_extend_i32_u(f+R)
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = base.I64_extend_i32_u(Q+R)<<(uint(aI)%64) | base.I64_extend_i32_u(f)
	bk = m.G1
	Fn217(m, bk+3518, f+16, s+594668)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 4294967296
	bq = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bq + 518148
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = b + 64
	br = Fn474(m, l1+16, b+104)
	a = m.M
	if br != 0 {
		goto P
	}
	bs = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bs
	cl = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = cl
	g = m.Env.Malloc(m, int32(72))
	a = m.M
	if g == 0 {
		goto Q
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < Y {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = Y + 1
R:
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = -2147483645
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = -2147483627
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = l2
	Z = -1
	*(*int32)(unsafe.Add(a, uint32(g))) = Z
	cm = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(g)+28)) = cm
	bt = *(*int32)(unsafe.Add(a, uint32(b)+168))
	*(*int32)(unsafe.Add(a, uint32(g)+36)) = bt
	*(*int32)(unsafe.Add(a, uint32(g)+56)) = Z
	*(*int32)(unsafe.Add(a, uint32(g)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = g
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	goto b
z:
	bp = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if uint32(base.I32_wrap_i64(c)) < uint32(bp) {
		goto f
	}
	goto g
S:
	bo = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if uint32(base.I32_wrap_i64(c)) < uint32(bo) {
		goto f
	}
	goto g
y:
	B = 255
	aK = 3600
	aL = 60
	aM = aJ&B - base.I64_extend_i32_s(l) + int64(uint64(c)>>32)&B*aK + int64(uint64(c)>>40)&B*aL
	ch = int64(*(*uint8)(unsafe.Add(a, uint32(l1)+28)))
	ci = int64(*(*int32)(unsafe.Add(a, uint32(l1)+20)))
	cj = int64(*(*uint8)(unsafe.Add(a, uint32(l1)+29)))
	ck = int64(*(*uint8)(unsafe.Add(a, uint32(l1)+30)))
	aN = ch*aK - ci + cj*aL + ck
	if aM == aN {
		goto S
	}
	X = base.B2i32(aM < aN)
	goto A
Q:
	Fn2748(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
P:
	u = m.G1
	bu = m.G0
	h = bu - 32
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(h))) = u + 461977
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = u + 495508
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = b + 191
	aa = m.G2
	aO = 32
	ab = 8
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = base.I64_extend_i32_u(aa+28)<<(uint(aO)%64) | base.I64_extend_i32_u(h+ab)
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = base.I64_extend_i32_u(aa+ab)<<(uint(aO)%64) | base.I64_extend_i32_u(h)
	bv = m.G1
	Fn217(m, bv+3518, h+16, u+594668)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 4294967296
	bB = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bB + 518148
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = b + 64
	bC = Fn474(m, l1+32, b+104)
	a = m.M
	if bC != 0 {
		goto T
	}
	bD = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = bD
	cr = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = cr
	i = m.Env.Malloc(m, int32(72))
	a = m.M
	if i == 0 {
		goto U
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < ai {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = ai + 1
V:
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = -2147483645
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = -2147483628
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = l2
	aj = -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aj
	cs = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(i)+28)) = cs
	bE = *(*int32)(unsafe.Add(a, uint32(b)+184))
	*(*int32)(unsafe.Add(a, uint32(i)+36)) = bE
	*(*int32)(unsafe.Add(a, uint32(i)+56)) = aj
	*(*int32)(unsafe.Add(a, uint32(i)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = i
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	goto b
C:
	bA = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	if uint32(bA) <= uint32(base.I32_wrap_i64(c)) {
		goto h
	}
	goto i
W:
	bz = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	if uint32(bz) <= uint32(base.I32_wrap_i64(c)) {
		goto h
	}
	goto i
B:
	C = 255
	aQ = 3600
	aR = 60
	aS = aP&C - base.I64_extend_i32_s(l) + int64(uint64(c)>>32)&C*aQ + int64(uint64(c)>>40)&C*aR
	cn = int64(*(*uint8)(unsafe.Add(a, uint32(l1)+44)))
	co = int64(*(*int32)(unsafe.Add(a, uint32(l1)+36)))
	cp = int64(*(*uint8)(unsafe.Add(a, uint32(l1)+45)))
	cq = int64(*(*uint8)(unsafe.Add(a, uint32(l1)+46)))
	aT = cn*aQ - co + cp*aR + cq
	if aS == aT {
		goto W
	}
	ah = base.B2i32(aT <= aS)
	goto D
U:
	Fn2748(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
T:
	w = m.G1
	bF = m.G0
	j = bF - 32
	m.G0 = j
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(j))) = w + 461977
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = w + 495508
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = b + 191
	ak = m.G2
	aU = 32
	al = 8
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = base.I64_extend_i32_u(ak+28)<<(uint(aU)%64) | base.I64_extend_i32_u(j+al)
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = base.I64_extend_i32_u(ak+al)<<(uint(aU)%64) | base.I64_extend_i32_u(j)
	bG = m.G1
	Fn217(m, bG+3518, j+16, w+594668)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	as = b + 116
	at = 0
	bM = m.G0
	d = bM - 32
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = at
	*(*int64)(unsafe.Add(a, uint32(d))) = 4294967296
	bN = m.G1
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = bN + 518148
	*(*int64)(unsafe.Add(a, uint32(d)+20)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = d
	bO = Fn474(m, l1+48, d+12)
	a = m.M
	if bO == at {
		goto X
	}
	y = m.G1
	Fn223(m, y+461977, 55, d+31, y+495508, y+594668)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
F:
	bL = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	if uint32(bL) < uint32(base.I32_wrap_i64(c)) {
		goto j
	}
	goto k
Y:
	bK = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	if uint32(bK) < uint32(base.I32_wrap_i64(c)) {
		goto j
	}
	goto k
E:
	D = 255
	aW = 3600
	aX = 60
	aY = aV&D - base.I64_extend_i32_s(l) + int64(uint64(c)>>32)&D*aW + int64(uint64(c)>>40)&D*aX
	ct = int64(*(*uint8)(unsafe.Add(a, uint32(l1)+60)))
	cu = int64(*(*int32)(unsafe.Add(a, uint32(l1)+52)))
	cv = int64(*(*uint8)(unsafe.Add(a, uint32(l1)+61)))
	cw = int64(*(*uint8)(unsafe.Add(a, uint32(l1)+62)))
	aZ = ct*aW - cu + cv*aX + cw
	if aY == aZ {
		goto Y
	}
	ar = base.B2i32(aZ < aY)
	goto G
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = -2147483645
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = -2147483629
	Fn1267(m, l0, b+104, l2)
	a = m.M
	goto b
X:
	bP = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(as)+8)) = bP
	cx = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(as))) = cx
	m.G0 = d + 32
	goto Z
o:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aB
	goto a
I:
	k = *(*int32)(unsafe.Add(a, uint32(b)+108))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = k
	if k != 0 {
		goto aa
	}
	ay = 0
ab:
	Fn2061(m, b+64, bW, bV, bU, bX, ay)
	a = m.M
	if k == 0 {
		goto l
	}
	az = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < az {
		goto l
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aA
	if aA != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
l:
	bZ = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if bZ != 0 {
		goto J
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	aB = b0
	goto o
aa:
	ay = b + 16
	goto ab
}
func Fn1949(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var B, bA, b, ax, bB, U, l, h, ag, bC, bD, bE, L, ah, n, bF int32
	var bG, ay, V, W, C, o, bH, bI, az, aA, bJ, bK, bL, bM, bN, aB int32
	var bO, D, bP, bQ, aC, ai, aj, bR, aD, ak, p, aE, aF, al, X, bS int32
	var bT, bU, bV, bW, am, e, aG, aH, N, aI, aJ, bX, Y, aK, aL, aM int32
	var aN, bY, bZ, an, ao, Z, ap, O, q, P, b0, aO, b1, i, b2, b3 int32
	var b4, b5, aq, r, aP, aQ, aR, Q, R, S, T, b6, b7, E, F, G int32
	var H, I, J, aS, aT, aa, ab, ac, ad, ae, aU, aV, s, t, u, v int32
	var c, j, d, w, x, y, z, b8, b9, aW, ca, aX, ar, aY, aZ, K int32
	var a0, a1, as, cb, cc, cd, ce, cf, a2, cg, ch, ci, a3, cj, ck, cl int32
	var cm, A, cn, af, at, au, g, a4, a5, a6, a7, co, av, f, a8, a9 int32
	var cp, aw, ba, bb, cq, cr, bc, bd, cs, k, ct, cu, cv, cw, be, cx int32
	var cy int32
	var cz, cA, cB, cC, bf, cD, bg, bh, bi, bj, bk, cE, cF, cG, cH, cI int64
	var cJ, cK, cL, cM, cN, cO, cP, cQ, cR, cS, cT, cU, cV, cW, cX, cY int64
	var bl, bm, bn, bo, bp, bq, cZ, c0, c1, c2, br, bs, bt, bu, bv, bw int64
	var bx, by, bz, c3, c4, c5, c6 int64
	_, _ = bO, ca
	B = 0
	bA = m.G0
	b = bA - 352
	m.G0 = b
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+14)))
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+112)))
	U = Fn2085(m, l2)
	a = m.M
	if U == B {
		goto p
	}
	l = *(*int32)(unsafe.Add(a, uint32(U)))
	h = l + 8
	ag = 24
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(l)+96)))
	if bC != 1 {
		D = ag
		goto d
	}
	bD = *(*int32)(unsafe.Add(a, uint32(h)))
	if bD != 1 {
		goto q
	}
	ay = l + 12
r:
	V = *(*int32)(unsafe.Add(a, uint32(h)+24))
	W = *(*int32)(unsafe.Add(a, uint32(h)+20))
	C = *(*int32)(unsafe.Add(a, uint32(ay)))
	o = *(*int32)(unsafe.Add(a, uint32(h)+48))
	if uint32(C) < uint32(o) {
		goto e
	}
	if uint32(V) < uint32(C) {
		goto e
	}
	if o == V {
		goto g
	}
	if o == 0 {
		goto s
	}
	bH = int32(*(*int8)(unsafe.Add(a, uint32(W+o))))
	if bH <= -65 {
		goto e
	}
s:
	if C == V {
		goto g
	}
	bI = int32(*(*int8)(unsafe.Add(a, uint32(W+C))))
	if bI <= -65 {
		goto e
	}
g:
	az = C - o
	aA = W + o
t:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = az
	*(*int32)(unsafe.Add(a, uint32(b))) = aA
	bK = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if bK != 1 {
		D = ag
		goto d
	}
	bL = *(*int32)(unsafe.Add(a, uint32(b)))
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(bL))))
	if bM != 47 {
		D = ag
		goto d
	}
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(l)+92)))
	if bN == 3 {
		D = 80
		goto d
	}
	aB = 80
	bO = Fn570(m, l+aB, l+8)
	a = m.M
	D = aB
d:
	bP = *(*int32)(unsafe.Add(a, uint32(l1)))
	if bP == 0 {
		goto u
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(h+D)))
	aC = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if uint32(aC) < uint32(bQ) {
		goto v
	}
u:
	ai = *(*int32)(unsafe.Add(a, uint32(U)))
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741824 <= aj {
		aD = ai
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = aj + 1
	bR = *(*int32)(unsafe.Add(a, uint32(U)))
	aD = bR
w:
	c = aD
	j = aj
	d = 2
	w = D
	x = B
	y = B
	z = B
c:
	bo = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bq
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c1
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = bo
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = bp
	*(*int64)(unsafe.Add(a, uint32(b)+44)) = bq
	*(*uint8)(unsafe.Add(a, uint32(b)+96)) = uint8(x)
	b8 = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+92)) = uint8(b8)
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	b9 = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	if b9 == -1 {
		goto x
	}
	aW = 28
	ca = base.B2i32(d == 2)
	if d == 2 {
		goto y
	}
	aX = b + aW
z:
	ar = *(*int32)(unsafe.Add(a, uint32(aX)))
	aY = 40
	if d == 2 {
		goto A
	}
	aZ = b + aY
B:
	K = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if K == 0 {
		goto h
	}
	a0 = 32
	if d == 2 {
		goto C
	}
	a1 = b + a0
D:
	as = *(*int32)(unsafe.Add(a, uint32(a1)))
	if uint32(K) < uint32(as) {
		goto E
	}
	if K != as {
		goto i
	}
h:
	cd = Fn609(m, l1+8, ar, K)
	a = m.M
	if cd == 0 {
		goto F
	}
x:
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+113)))
	cf = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	if cf == -1 {
		goto G
	}
	a2 = l1 + 84
H:
	cg = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+108)))
	ch = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+110)))
	ci = *(*int32)(unsafe.Add(a, uint32(l1)+96))
	if ci == -1 {
		goto I
	}
	a3 = l1 + 96
J:
	Fn2089(m, b+224, b+8, ce, a2, cg, ch, a3)
	a = m.M
	cj = *(*int32)(unsafe.Add(a, uint32(b)+224))
	if cj != -1 {
		goto K
	}
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+38)))
	if 253 < uint32((ck+-1)&255) {
		goto L
	}
	cl = 0
	*(*uint8)(unsafe.Add(a, uint32(l3)+38)) = uint8(cl)
L:
	base.MemoryCopy(m, b+128, b+8, int32(92))
	cm = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if cm != 2 {
		goto M
	}
	be = b + 132
N:
	cx = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = cx
a:
	m.G0 = b + 352
	return
O:
	Fn2748(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	bl = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bn
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = bn
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = bm
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = bl
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(l0))) = v
	goto a
j:
	aU = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < aU {
		s = aa
		t = ab
		u = ac
		v = ad
		goto b
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = aV
	if aV != 0 {
		s = aa
		t = ab
		u = ac
		v = ad
		goto b
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
	s = aa
	t = ab
	u = ac
	v = ad
	goto b
k:
	b0 = *(*int32)(unsafe.Add(a, uint32(l1)))
	if b0 == 0 {
		goto P
	}
	aO = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if uint32(aO) < uint32(Z) {
		goto Q
	}
P:
	b1 = *(*int32)(unsafe.Add(a, uint32(l2)))
	Fn2087(m, b+128, O, Z, b1, al&1)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if i != 2 {
		goto R
	}
	cI = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = cK
	b2 = *(*int32)(unsafe.Add(a, uint32(b)+148))
	b3 = *(*int32)(unsafe.Add(a, uint32(b)+144))
	b4 = *(*int32)(unsafe.Add(a, uint32(b)+140))
	b5 = *(*int32)(unsafe.Add(a, uint32(b)+136))
	Q = b2
	R = b4
	S = b3
	T = b5
S:
	if ap == 0 {
		goto T
	}
	m.Env.Free(m, O)
	a = m.M
T:
	if X != 0 {
		s = Q
		t = R
		u = S
		v = T
		goto b
	}
	if P == -2 {
		aa = Q
		ab = R
		ac = S
		ad = T
		ae = q
		goto j
	}
	if P < 1 {
		s = Q
		t = R
		u = S
		v = T
		goto b
	}
	m.Env.Free(m, q)
	a = m.M
	s = Q
	t = R
	u = S
	v = T
	goto b
l:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+320))
	aK = *(*int32)(unsafe.Add(a, uint32(b)+316))
	if aK != -2 {
		goto U
	}
	Fn1265(m, b+8, Y)
	a = m.M
	aL = *(*int32)(unsafe.Add(a, uint32(b)+16))
	aM = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aN = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if aN == -1 {
		an = aL
		ao = aM
		goto m
	}
	cF = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = cH
	bY = *(*int32)(unsafe.Add(a, uint32(b)+20))
	aa = bY
	ab = aM
	ac = aL
	ad = aN
	ae = Y
	goto j
V:
	bX = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = bX
	cE = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(b)+316)) = cE
	goto l
W:
	Fn2748(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
X:
	Fn2748(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	aJ = 1
	s = aJ
	t = aJ
	u = aI
	v = 0
	goto b
p:
	if ax == 2 {
		goto Y
	}
	al = ax
Z:
	X = Fn2086(m, l2)
	a = m.M
	if X == 0 {
		goto aa
	}
	bS = *(*int32)(unsafe.Add(a, uint32(X)))
	Fn568(m, b+300, bS+8)
	a = m.M
	bT = *(*int32)(unsafe.Add(a, uint32(b)+300))
	bU = *(*int32)(unsafe.Add(a, uint32(b)+308))
	bV = *(*int32)(unsafe.Add(a, uint32(b)+304))
	Z = bU
	ap = base.B2i32(0 < bT)
	O = bV
	q = B
	P = B
	goto k
e:
	bJ = m.G1
	Fn258(m, W, V, o, C, bJ+596728)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	bE = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if bE != 0 {
		ay = l + 20
		goto r
	}
	L = *(*int32)(unsafe.Add(a, uint32(h)+24))
	ah = *(*int32)(unsafe.Add(a, uint32(h)+20))
	n = *(*int32)(unsafe.Add(a, uint32(h)+48))
	if n == 0 {
		goto f
	}
	if uint32(n) < uint32(L) {
		goto ab
	}
	if L == n {
		goto f
	}
ac:
	bG = m.G1
	Fn258(m, ah, L, n, L, bG+596088)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	az = L - n
	aA = ah + n
	goto t
ab:
	bF = int32(*(*int8)(unsafe.Add(a, uint32(ah+n))))
	if bF < -64 {
		goto ac
	}
	goto f
v:
	ak = *(*int32)(unsafe.Add(a, uint32(l2)))
	p = m.Env.Malloc(m, int32(72))
	a = m.M
	if p == 0 {
		goto X
	}
	aE = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < aE {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = aE + 1
ad:
	aF = -1
	*(*int32)(unsafe.Add(a, uint32(p)+56)) = aF
	*(*int32)(unsafe.Add(a, uint32(p)+24)) = aC
	*(*int64)(unsafe.Add(a, uint32(p)+16)) = 2147483747
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = ak
	*(*int32)(unsafe.Add(a, uint32(p))) = aF
	aI = p
	goto n
Y:
	al = bB
	goto Z
aa:
	Fn1967(m, b+8, l2, al&1, 0)
	a = m.M
	bW = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if bW == -1 {
		goto V
	}
	cz = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = cC
	bf = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bf
	if base.I32_wrap_i64(bf) == -1 {
		goto l
	}
	Fn1261(m, b+312)
	a = m.M
	am = *(*int32)(unsafe.Add(a, uint32(l2)))
	e = m.Env.Malloc(m, int32(72))
	a = m.M
	if e == 0 {
		goto W
	}
	aG = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < aG {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = aG + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = am
	aH = -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aH
	cD = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = cD
	N = m.G1
	bg = *(*int64)(unsafe.Add(a, uint32(N)+uint32(_consts[65])))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(N)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(N)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(N)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(N)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(e)+48)) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bi
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bg
	*(*int32)(unsafe.Add(a, uint32(e)+56)) = aH
	aI = e
	goto n
m:
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = an
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = -1
	Z = an
	ap = 0
	O = ao
	q = Y
	P = aK
	goto k
U:
	bZ = *(*int32)(unsafe.Add(a, uint32(b)+324))
	an = bZ
	ao = Y
	goto m
R:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = i
	cL = *(*int64)(unsafe.Add(a, uint32(b)+132))
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(b)+140))
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(b)+148))
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(b)+156))
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(b)+164))
	*(*int64)(unsafe.Add(a, uint32(b)+44)) = cP
	b6 = *(*int32)(unsafe.Add(a, uint32(b)+172))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = b6
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cS
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+114)))
	E = Fn2088(m, b+8, O, Z, b7)
	a = m.M
	cT = *(*int64)(unsafe.Add(a, uint32(b)+148))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(b)+156))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(b)+164))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = cY
	F = *(*int32)(unsafe.Add(a, uint32(b)+144))
	G = *(*int32)(unsafe.Add(a, uint32(b)+140))
	H = *(*int32)(unsafe.Add(a, uint32(b)+136))
	I = *(*int32)(unsafe.Add(a, uint32(b)+132))
	J = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if ap == 0 {
		goto af
	}
	m.Env.Free(m, O)
	a = m.M
af:
	if X != 0 {
		c = I
		j = F
		d = i
		w = J
		x = E
		y = G
		z = H
		goto c
	}
	if P == -2 {
		goto ag
	}
	if P < 1 {
		c = I
		j = F
		d = i
		w = J
		x = E
		y = G
		z = H
		goto c
	}
	m.Env.Free(m, q)
	a = m.M
	c = I
	j = F
	d = i
	w = J
	x = E
	y = G
	z = H
	goto c
Q:
	aq = *(*int32)(unsafe.Add(a, uint32(l2)))
	r = m.Env.Malloc(m, int32(72))
	a = m.M
	if r == 0 {
		goto O
	}
	aP = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < aP {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = aP + 1
ah:
	aQ = -1
	*(*int32)(unsafe.Add(a, uint32(r)+56)) = aQ
	*(*int32)(unsafe.Add(a, uint32(r)+24)) = aO
	*(*int64)(unsafe.Add(a, uint32(r)+16)) = 2147483747
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = aq
	*(*int32)(unsafe.Add(a, uint32(r))) = aQ
	aR = 1
	Q = aR
	R = aR
	S = r
	T = 0
	goto S
ag:
	aS = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aS {
		c = I
		j = F
		d = i
		w = J
		x = E
		y = G
		z = H
		goto c
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aT
	if aT != 0 {
		c = I
		j = F
		d = i
		w = J
		x = E
		y = G
		z = H
		goto c
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	c = I
	j = F
	d = i
	w = J
	x = E
	y = G
	z = H
	goto c
ai:
	bw = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bz
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+132)) = bz
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = c3
	*(*int64)(unsafe.Add(a, uint32(b)+140)) = by
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = c4
	*(*int64)(unsafe.Add(a, uint32(b)+148)) = bx
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = c5
	*(*int64)(unsafe.Add(a, uint32(b)+156)) = bw
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = c6
	cy = *(*int32)(unsafe.Add(a, uint32(b)+160))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = cy
	goto a
aj:
	Fn2748(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ak:
	Fn2748(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
al:
	Fn194(m, 1, A)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
M:
	Fn2090(m, b+312, b+128)
	a = m.M
	cw = *(*int32)(unsafe.Add(a, uint32(b)+312))
	if cw == 1 {
		goto ai
	}
	be = b + 312 | 4
	goto N
K:
	av = *(*int32)(unsafe.Add(a, uint32(l2)))
	f = m.Env.Malloc(m, int32(72))
	a = m.M
	if f == 0 {
		goto aj
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < a8 {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = a8 + 1
am:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = av
	a9 = -1
	*(*int32)(unsafe.Add(a, uint32(f))) = a9
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = c2
	br = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(f)+48)) = bv
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bv
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bu
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bt
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bs
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = br
	*(*int32)(unsafe.Add(a, uint32(f)+56)) = a9
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = f
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	cp = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if cp != 2 {
		goto an
	}
	aw = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ba = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < ba {
		goto a
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = bb
	if bb != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
	goto a
F:
	A = *(*int32)(unsafe.Add(a, uint32(l1+64)))
	if A != 0 {
		goto ao
	}
	at = 1
o:
	au = *(*int32)(unsafe.Add(a, uint32(l2)))
	g = m.Env.Malloc(m, int32(72))
	a = m.M
	if g == 0 {
		goto ak
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < a4 {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = a4 + 1
ap:
	a5 = -1
	*(*int32)(unsafe.Add(a, uint32(g)+56)) = a5
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = A
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = at
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = A
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = -2147483548
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = au
	*(*int32)(unsafe.Add(a, uint32(g))) = a5
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = g
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	if d != 2 {
		goto aq
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a6 {
		goto a
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a7
	if a7 != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto a
y:
	aX = c + aW
	goto z
A:
	aZ = c + aY
	goto B
i:
	cc = m.G1
	Fn2785(m, ar, as, 0, K, cc+596024)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
E:
	cb = int32(*(*int8)(unsafe.Add(a, uint32(ar+K))))
	if -65 < cb {
		goto h
	}
	goto i
C:
	a1 = c + a0
	goto D
G:
	a2 = 0
	goto H
I:
	a3 = 0
	goto J
ao:
	cn = *(*int32)(unsafe.Add(a, uint32(l1+60)))
	af = m.Env.Malloc(m, A)
	a = m.M
	if af == 0 {
		goto al
	}
	if A == 0 {
		at = af
		goto o
	}
	base.MemoryCopy(m, af, cn, A)
	at = af
	goto o
aq:
	if j == 0 {
		goto a
	}
	co = *(*int32)(unsafe.Add(a, uint32(b)+28))
	m.Env.Free(m, co)
	a = m.M
	goto a
an:
	cq = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if cq == 0 {
		goto ar
	}
	cr = *(*int32)(unsafe.Add(a, uint32(b)+28))
	m.Env.Free(m, cr)
	a = m.M
ar:
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(b)+92)))
	if uint32(bc) < 2 {
		goto a
	}
	switch bc + -2 {
	default:
	case 1:
		goto as
	}
	bd = m.G1
	cs = m.G0
	k = cs - 32
	m.G0 = k
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = 121
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = bd + 474617
	ct = 1
	*(*uint16)(unsafe.Add(a, uint32(k)+28)) = uint16(ct)
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = bd + 595524
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = k + 12
	Fn2772(m, k+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
as:
	cu = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if cu == 0 {
		goto a
	}
	cv = *(*int32)(unsafe.Add(a, uint32(b)+84))
	m.Env.Free(m, cv)
	a = m.M
	goto a
}
func Fn1953(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var a2, b, U, a3, a4, a5, a6, z, a7, a8, a9, ba, V, bb, bc, A int32
	var G, bd, be, bf, bg, bh, H, W, bi, X, d, bj, Y, Z, aa, bk int32
	var bl, bm, B, bn, bo, bp, bq, br, bs, bt, g, I, bu, bv, bw, bx int32
	var by, J, ab, bz, ac, e, bA, bB, u, ad, bC, bD, bE, bF, ae, bG int32
	var v, af, bH, ag, ah, ai, aj, bI, bJ, c, ak, al, C, K, s, bK int32
	var w, R, am, bL, D, bM, bN, an, ao, k, l, n, ap, bO, bP, bQ int32
	var bR, aq, bS, bT, ar, as, E, bU, bV, L, at, au, bW, x, S, bX int32
	var o, j, av, bY, bZ, aw, b0, b1, b2, ax, ay, b3, b4, b5, p, q int32
	var r, h, az, aA, b6, aB, b7, aC, b8, aD, b9, ca, cb, cc, t, N int32
	var cd, ce, cf, cg, ch, T, O, aE, ci, f, cj, aF, ck, cl, cm, cn int32
	var aG, co, aH, aI, cp, aJ, cq, aK, cr, P, i, aL, aM, F, Q, y int32
	var aN, aO, aP, cs, aQ, aR int32
	var ct, cu, cv, cw, cx, cy, cz, cA, cB, cC, cD, cE, cF, cG, cH, cI int64
	var cJ, cK, cL, cM, aS, aT, aU, aV, aW, cN, cO, cP, cQ, cR, cS, cT int64
	var cU, cV, cW, cX, cY, cZ, c0, c1, c2, aX, aY, aZ, a0, a1 int64
	a2 = m.G0
	b = a2 - 224
	m.G0 = b
	U = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	a3 = m.G24
	if U == a3 {
		goto i
	}
	a4 = m.G24
	a5 = m.Env.PyType_IsSubtype(m, U, a4)
	a = m.M
	if a5 != 0 {
		goto i
	}
	a6 = m.G24
	z = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < z {
		goto e
	}
	a7 = m.G24
	*(*int32)(unsafe.Add(a, uint32(a7))) = z + 1
	if z == 1073741823 {
		goto e
	}
	a8 = m.G24
	*(*int32)(unsafe.Add(a, uint32(a8))) = z
	if z != 0 {
		goto e
	}
	a9 = m.G24
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
e:
	if l1&1 == 0 {
		goto t
	}
	ba = m.G24
	V = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741824 <= V {
		goto u
	}
	bb = m.G24
	*(*int32)(unsafe.Add(a, uint32(bb))) = V + 1
u:
	bc = m.G24
	A = m.Env.PyType_GetQualName(m, bc)
	a = m.M
	if A != 0 {
		goto v
	}
	G = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if G == 0 {
		goto w
	}
	bd = m.G1
	be = *(*int32)(unsafe.Add(a, uint32(G)+4))
	bf = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[10])))
	if bf == 2 {
		goto x
	}
	Fn187(m, b+223)
	a = m.M
x:
	bg = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[11])))
	if be == bh {
		goto y
	}
	H = b + 176
	W = 0
	bi = m.G0
	X = 48
	d = bi - X
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = G
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(W)
	*(*uint8)(unsafe.Add(a, uint32(d)+36)) = uint8(W)
	bj = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+47)) = uint8(bj)
	Fn3039(m, d+36, d+47)
	a = m.M
	ct = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(H)+24)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(H)+16)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(H)+8)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(H))) = cw
	m.G0 = d + X
z:
	L = b + 176
	cQ = *(*int64)(unsafe.Add(a, uint32(L)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(L)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(L)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(L)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cT
A:
	x = *(*int32)(unsafe.Add(a, uint32(b)+32))
	S = *(*int32)(unsafe.Add(a, uint32(b)+28))
	bX = *(*int32)(unsafe.Add(a, uint32(b)+24))
	o = 7
	j = m.Env.Malloc(m, o)
	a = m.M
	if j == 0 {
		goto B
	}
	av = m.G1
	bY = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(j)+3)) = bY
	bZ = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[71])))
	*(*int32)(unsafe.Add(a, uint32(j))) = bZ
	if bX != 0 {
		goto C
	}
	p = o
	q = j
	r = 7
a:
	h = m.Env.Malloc(m, int32(72))
	a = m.M
	if h == 0 {
		goto D
	}
	az = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < az {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = az + 1
E:
	aA = -1
	*(*int32)(unsafe.Add(a, uint32(h)+56)) = aA
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = r
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = q
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = p
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = -2147483564
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(h))) = aA
	b6 = m.G24
	aB = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < aB {
		Q = h
		goto f
	}
	b7 = m.G24
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(b7))) = aC
	if aC != 0 {
		Q = h
		goto f
	}
	b8 = m.G24
	m.Env.X_Py_Dealloc(m, b8)
	a = m.M
	Q = h
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = Q
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
F:
	m.G0 = b + 224
	return
j:
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+38)))
	switch cs {
	default:
	case 1:
		goto G
	case 2:
		aR = aN
		goto k
	}
l:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aO
	goto F
c:
	aN = 0
	aO = y
	aP = 1
	goto j
H:
	Fn2748(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
I:
	Fn193(m, N)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	b9 = m.G1
	ca = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[72])))
	if ca == 2 {
		goto J
	}
	Fn2101(m, b+223)
	a = m.M
J:
	cb = m.G1
	cc = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[73])))
	t = m.Env.PyObject_CallOneArg(m, cc, l2)
	a = m.M
	if t != 0 {
		goto K
	}
	N = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if N == 0 {
		goto L
	}
	cd = m.G1
	ce = *(*int32)(unsafe.Add(a, uint32(N)+4))
	cf = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[10])))
	if cf == 2 {
		goto M
	}
	Fn187(m, b+223)
	a = m.M
M:
	cg = m.G1
	ch = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[11])))
	if ce == ch {
		goto I
	}
	T = 48
	O = b + T
	aE = 0
	ci = m.G0
	f = ci - T
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = N
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+8)) = uint8(aE)
	*(*uint8)(unsafe.Add(a, uint32(f)+36)) = uint8(aE)
	cj = 1
	*(*uint8)(unsafe.Add(a, uint32(f)+47)) = uint8(cj)
	Fn3039(m, f+36, f+47)
	a = m.M
	cU = *(*int64)(unsafe.Add(a, uint32(f)+32))
	*(*int64)(unsafe.Add(a, uint32(O)+24)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(f)+24))
	*(*int64)(unsafe.Add(a, uint32(O)+16)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(f)+16))
	*(*int64)(unsafe.Add(a, uint32(O)+8)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(O))) = cX
	m.G0 = f + T
N:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 1
	P = b + 48
	cY = *(*int64)(unsafe.Add(a, uint32(P)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(P)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(P)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(P)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = c1
	Fn440(m, b+168)
	a = m.M
g:
	i = m.Env.Malloc(m, int32(72))
	a = m.M
	if i == 0 {
		goto H
	}
	aL = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < aL {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = aL + 1
O:
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = l2
	aM = -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aM
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = c2
	F = m.G1
	aX = *(*int64)(unsafe.Add(a, uint32(F)+uint32(_consts[74])))
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(F)+uint32(_consts[75])))
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(F)+uint32(_consts[76])))
	*(*int64)(unsafe.Add(a, uint32(i)+32)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(F)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(a, uint32(i)+40)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(F)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(a, uint32(i)+48)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aX
	*(*int32)(unsafe.Add(a, uint32(i)+56)) = aM
	Q = i
	goto f
D:
	Fn2748(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
B:
	Fn194(m, 1, 7)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
y:
	Fn193(m, G)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
P:
	Fn2748(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	aD = m.G1
	Fn217(m, aD+211340, 81, aD+525932)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	Fn193(m, I)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
R:
	b3 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	b4 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	b5 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	p = b5
	q = b4
	r = b3
	goto a
v:
	Fn434(m, b, A)
	a = m.M
	at = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < at {
		goto n
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = au
	if au != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
n:
	bW = *(*int32)(unsafe.Add(a, uint32(b)))
	if bW != 1 {
		goto R
	}
	goto A
w:
	Fn189(m, b+176)
	a = m.M
	goto z
t:
	bk = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(bk)+87)))
	if bl&16 != 0 {
		goto S
	}
	bm = m.G6
	B = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741824 <= B {
		goto d
	}
	bn = m.G6
	*(*int32)(unsafe.Add(a, uint32(bn))) = B + 1
	if B == 1073741823 {
		goto d
	}
	bo = m.G6
	*(*int32)(unsafe.Add(a, uint32(bo))) = B
	if B != 0 {
		goto d
	}
	bp = m.G6
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
	goto d
i:
	Y = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < Y {
		aa = 1
		goto T
	}
	Z = 1
	*(*int32)(unsafe.Add(a, uint32(l2))) = Y + Z
	aa = Z
T:
	aN = aa
	aO = l2
	aP = 0
	goto j
S:
	bq = m.G1
	br = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[72])))
	if br == 2 {
		goto U
	}
	Fn2101(m, b+223)
	a = m.M
U:
	bs = m.G1
	bt = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[73])))
	g = m.Env.PyObject_CallOneArg(m, bt, l2)
	a = m.M
	if g != 0 {
		goto V
	}
	I = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if I == 0 {
		goto W
	}
	bu = m.G1
	bv = *(*int32)(unsafe.Add(a, uint32(I)+4))
	bw = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[10])))
	if bw == 2 {
		goto X
	}
	Fn187(m, b+223)
	a = m.M
X:
	bx = m.G1
	by = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[11])))
	if bv == by {
		goto Q
	}
	J = b + 176
	ab = 0
	bz = m.G0
	ac = 48
	e = bz - ac
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = I
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+8)) = uint8(ab)
	*(*uint8)(unsafe.Add(a, uint32(e)+36)) = uint8(ab)
	bA = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+47)) = uint8(bA)
	Fn3039(m, e+36, e+47)
	a = m.M
	cx = *(*int64)(unsafe.Add(a, uint32(e)+32))
	*(*int64)(unsafe.Add(a, uint32(J)+24)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(e)+24))
	*(*int64)(unsafe.Add(a, uint32(J)+16)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(J)+8)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(J))) = cA
	m.G0 = e + ac
	cB = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cE
Y:
	cF = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cI
	bB = m.G9
	u = *(*int32)(unsafe.Add(a, uint32(bB)))
	ad = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ad {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = ad + 1
Z:
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(b)+108)))
	if bC == 3 {
		goto aa
	}
	bD = Fn615(m, b+80)
	a = m.M
	ae = bD
ab:
	bG = *(*int32)(unsafe.Add(a, uint32(ae)))
	v = *(*int32)(unsafe.Add(a, uint32(bG)+4))
	af = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < af {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = af + 1
ac:
	bH = m.Env.PyErr_GivenExceptionMatches(m, v, u)
	a = m.M
	ag = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ag {
		goto o
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ah
	if ah != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
o:
	ai = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ai {
		goto p
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aj
	if aj != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
p:
	if bH != 0 {
		goto ad
	}
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cL
	bI = *(*int32)(unsafe.Add(a, uint32(b)+84))
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+80))
	k = 1
	l = bJ
	n = bI
b:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(b))) = k
	cN = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cP
h:
	bU = *(*int32)(unsafe.Add(a, uint32(b)))
	if bU != -1 {
		goto ae
	}
	bV = *(*int32)(unsafe.Add(a, uint32(b)+4))
	y = bV
	goto c
V:
	ap = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bO = m.G24
	if ap == bO {
		goto q
	}
	bP = m.G24
	bQ = m.Env.PyType_IsSubtype(m, ap, bP)
	a = m.M
	if bQ != 0 {
		goto q
	}
	bR = m.G24
	aq = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < aq {
		goto af
	}
	bS = m.G24
	*(*int32)(unsafe.Add(a, uint32(bS))) = aq + 1
af:
	bT = m.G24
	Fn1984(m, b, g, bT)
	a = m.M
	ar = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ar {
		goto h
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = as
	if as == 0 {
		goto r
	}
	goto h
W:
	Fn189(m, b+136)
	a = m.M
	goto Y
aa:
	bE = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if bE != 1 {
		goto m
	}
	bF = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if bF != 0 {
		goto m
	}
	ae = b + 104
	goto ab
ad:
	c = m.Env.Malloc(m, int32(72))
	a = m.M
	if c == 0 {
		goto P
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < ak {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = ak + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l2
	al = -1
	*(*int32)(unsafe.Add(a, uint32(c))) = al
	cM = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = cM
	C = m.G1
	aS = *(*int64)(unsafe.Add(a, uint32(C)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(C)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(C)+uint32(_consts[81])))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(C)+uint32(_consts[82])))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(C)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aS
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = al
	K = 0
	s = 1
	bK = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if bK == K {
		k = K
		l = c
		n = s
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(b)+104))
	R = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if R == 0 {
		goto ah
	}
	am = *(*int32)(unsafe.Add(a, uint32(w)))
	if am == 0 {
		goto ai
	}
	m.T0[am].(func(*base.Module, int32))(m, R)
	a = m.M
ai:
	bL = *(*int32)(unsafe.Add(a, uint32(w)+4))
	if bL == 0 {
		k = K
		l = c
		n = s
		goto b
	}
	m.Env.Free(m, R)
	a = m.M
	k = K
	l = c
	n = s
	goto b
ah:
	D = 0
	bM = m.G1
	bN = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[12])))
	if !(D < bN) {
		Fn224(m, w)
		a = m.M
		k = D
		l = c
		n = s
		goto b
	}
	an = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < an {
		k = D
		l = c
		n = s
		goto b
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = ao
	if ao != 0 {
		k = D
		l = c
		n = s
		goto b
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	k = D
	l = c
	n = s
	goto b
r:
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto h
q:
	E = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < E {
		y = g
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = E + 1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(b))) = -1
	if E == 1073741823 {
		y = g
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = E
	if E != 0 {
		y = g
		goto c
	}
	goto r
ae:
	Fn1261(m, b)
	a = m.M
	goto d
C:
	if S == 0 {
		goto aj
	}
	aw = *(*int32)(unsafe.Add(a, uint32(x)))
	if aw == 0 {
		goto ak
	}
	m.T0[aw].(func(*base.Module, int32))(m, S)
	a = m.M
ak:
	b0 = *(*int32)(unsafe.Add(a, uint32(x)+4))
	if b0 != 0 {
		goto al
	}
	p = o
	q = j
	r = 7
	goto a
aj:
	b1 = m.G1
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[12])))
	if 0 < b2 {
		goto am
	}
	Fn224(m, x)
	a = m.M
	p = o
	q = j
	r = 7
	goto a
al:
	m.Env.Free(m, S)
	a = m.M
	p = o
	q = j
	r = 7
	goto a
am:
	ax = *(*int32)(unsafe.Add(a, uint32(x)))
	if !(ax <= 1073741823) {
		p = o
		q = j
		r = 7
		goto a
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = ay
	if ay != 0 {
		p = o
		q = j
		r = 7
		goto a
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	p = o
	q = j
	r = 7
	goto a
L:
	Fn189(m, b+48)
	a = m.M
	goto N
K:
	aF = *(*int32)(unsafe.Add(a, uint32(t)+4))
	ck = m.G24
	if aF == ck {
		y = t
		goto c
	}
	cl = m.G24
	cm = m.Env.PyType_IsSubtype(m, aF, cl)
	a = m.M
	if cm != 0 {
		y = t
		goto c
	}
	cn = m.G24
	aG = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < aG {
		goto an
	}
	co = m.G24
	*(*int32)(unsafe.Add(a, uint32(co))) = aG + 1
an:
	aH = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aH {
		goto s
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aI
	if aI != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
s:
	cp = m.G24
	aJ = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < aJ {
		goto g
	}
	cq = m.G24
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(cq))) = aK
	if aK != 0 {
		goto g
	}
	cr = m.G24
	m.Env.X_Py_Dealloc(m, cr)
	a = m.M
	goto g
k:
	*(*uint8)(unsafe.Add(a, uint32(l3)+38)) = uint8(aR)
	goto l
G:
	aQ = 0
	if aP == aQ {
		goto l
	}
	aR = aQ
	goto k
}
func Fn1967(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var ba, b, c, C, bb, bc, r, bd, be, bf, bg, D, bh, bi, s, bj int32
	var bk, bl, E, bm, bn, t, bo, bp, bq, br, u, bs, bt, bu, bv, v int32
	var bw, bx, by, ae, bz, af, ag, ah, bA, bB, ai, w, h, g, aj, Q int32
	var e, F, G, H, ak, bC, bD, R, bE, bF, S, al, am, bG, I, T int32
	var an, bH, U, bI, V, bJ, W, x, J, bK, ao, y, bL, i, ap, aq int32
	var z, X, bM, bN, bO, ar, Y, bP, bQ, bR, as, bS, bT, bU, K, L int32
	var bV, bW, bX, bY, bZ, N, at, b0, au, f, b1, O, b2, b3, b4, av int32
	var b5, b6, j, aw, ax, A, b7, b8, b9, ca, ay, Z, cb, cc, cd, ce int32
	var cf, az, aa, cg, ch, ci, cj, ck, cl, cm, cn, co, cp, cq, cr, aA int32
	var cs, ct, n, cu, cv, aB, aC, ab, ac, ad, P, o, p, q, cw, k int32
	var aD, aE, B int32
	var cx, cy, cz, l, d, cA, aF, aG, aH, aI, aJ, cB, cC, cD, cE, cF int64
	var cG, cH, cI, cJ, cK, cL, aK, aL, aM, aN, aO, aP, aQ, aR, aS, cM int64
	var cN, cO, cP, aT, aU, aV, aW, cQ, cR, cS, cT, aX, aY, aZ, a0, cU int64
	var cV, cW, cX, a1, a2, a3, a4, cY, cZ, c0, c1, c2, a5, a6, a7, a8 int64
	var a9 int64
	ba = m.G0
	b = ba - 160
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bb = m.G6
	if C == bb {
		goto s
	}
	bc = m.G6
	r = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < r {
		D = C
		goto f
	}
	bd = m.G6
	*(*int32)(unsafe.Add(a, uint32(bd))) = r + 1
	if r == 1073741823 {
		D = C
		goto f
	}
	be = m.G6
	*(*int32)(unsafe.Add(a, uint32(be))) = r
	if r != 0 {
		D = C
		goto f
	}
	bf = m.G6
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
	bg = *(*int32)(unsafe.Add(a, uint32(c)+4))
	D = bg
f:
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(D)+87)))
	if bh&16 != 0 {
		goto t
	}
	bi = m.G6
	s = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741824 <= s {
		goto g
	}
	bj = m.G6
	*(*int32)(unsafe.Add(a, uint32(bj))) = s + 1
	if s == 1073741823 {
		goto g
	}
	bk = m.G6
	*(*int32)(unsafe.Add(a, uint32(bk))) = s
	if s != 0 {
		goto g
	}
	bl = m.G6
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
g:
	if l2 != 0 {
		goto n
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(E)+87)))
	if bm&8 != 0 {
		goto u
	}
	bn = m.G25
	t = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741824 <= t {
		u = E
		goto h
	}
	bo = m.G25
	*(*int32)(unsafe.Add(a, uint32(bo))) = t + 1
	if t == 1073741823 {
		u = E
		goto h
	}
	bp = m.G25
	*(*int32)(unsafe.Add(a, uint32(bp))) = t
	if t != 0 {
		u = E
		goto h
	}
	bq = m.G25
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
	br = *(*int32)(unsafe.Add(a, uint32(c)+4))
	u = br
h:
	bs = m.G21
	if u == bs {
		goto o
	}
	bt = m.G21
	bu = m.Env.PyType_IsSubtype(m, u, bt)
	a = m.M
	if bu != 0 {
		goto o
	}
	bv = m.G21
	v = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741824 <= v {
		goto i
	}
	bw = m.G21
	*(*int32)(unsafe.Add(a, uint32(bw))) = v + 1
	if v == 1073741823 {
		goto i
	}
	bx = m.G21
	*(*int32)(unsafe.Add(a, uint32(bx))) = v
	if v != 0 {
		goto i
	}
	by = m.G21
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
i:
	if l3 != 0 {
		goto v
	}
j:
	Fn1823(m, b+88, l1)
	a = m.M
	cs = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if cs == 0 {
		goto w
	}
	aX = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = a0
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+92)) = a0
	cU = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = cU
	*(*int64)(unsafe.Add(a, uint32(b)+100)) = aZ
	cV = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = cV
	*(*int64)(unsafe.Add(a, uint32(b)+108)) = aY
	cW = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = cW
	*(*int64)(unsafe.Add(a, uint32(b)+116)) = aX
	cX = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = cX
	ct = *(*int32)(unsafe.Add(a, uint32(b)+120))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = ct
b:
	m.G0 = b + 160
	return
n:
	k = m.Env.Malloc(m, int32(72))
	a = m.M
	if k == 0 {
		goto x
	}
	aD = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aD {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aD + 1
y:
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = c
	aE = -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aE
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = c2
	B = m.G1
	a5 = *(*int64)(unsafe.Add(a, uint32(B)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(B)+uint32(_consts[85])))
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(B)+uint32(_consts[86])))
	*(*int64)(unsafe.Add(a, uint32(k)+32)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(B)+uint32(_consts[87])))
	*(*int64)(unsafe.Add(a, uint32(k)+40)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(B)+uint32(_consts[88])))
	*(*int64)(unsafe.Add(a, uint32(k)+48)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = a5
	*(*int32)(unsafe.Add(a, uint32(k)+56)) = aE
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = k
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	goto b
c:
	cw = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+16)) = uint8(cw)
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto b
p:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aA
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	goto b
z:
	Fn335(m, b+88)
	a = m.M
	goto j
A:
	aT = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aW
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+92)) = aW
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = cQ
	*(*int64)(unsafe.Add(a, uint32(b)+100)) = aV
	cR = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = cR
	*(*int64)(unsafe.Add(a, uint32(b)+108)) = aU
	cS = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = cS
	*(*int64)(unsafe.Add(a, uint32(b)+116)) = aT
	cT = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = cT
	cr = *(*int32)(unsafe.Add(a, uint32(b)+120))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = cr
	goto b
B:
	o = K
	p = 1
	q = -2
	goto c
C:
	Fn2748(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
D:
	Fn193(m, L)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
E:
	Fn2748(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
v:
	b9 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ca = m.G18
	if b9 == ca {
		goto j
	}
	ay = 7
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = ay
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = ay
	Z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = Z + 203044
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = Z + 203051
	cb = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b + 148
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b + 140
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 159
	if cb != 2 {
		goto F
	}
	cc = m.G1
	az = cc + 604412
G:
	aa = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cg = *(*int32)(unsafe.Add(a, uint32(aa)+84))
	ch = m.G20
	if aa == ch {
		goto k
	}
	if cg&16777216 != 0 {
		goto k
	}
	ci = m.G20
	cj = m.Env.PyType_IsSubtype(m, aa, ci)
	a = m.M
	if cj != 0 {
		goto k
	}
	ck = *(*int32)(unsafe.Add(a, uint32(az)))
	Fn337(m, b+88, c, ck)
	a = m.M
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(b)+88)))
	if cl != 0 {
		goto z
	}
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(b)+89)))
	if cm != 1 {
		goto j
	}
k:
	cn = *(*int32)(unsafe.Add(a, uint32(l1)))
	Fn345(m, b+88, cn)
	a = m.M
	co = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if co == 0 {
		goto H
	}
	aP = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aS
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+92)) = aS
	cM = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = cM
	*(*int64)(unsafe.Add(a, uint32(b)+100)) = aR
	cN = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = cN
	*(*int64)(unsafe.Add(a, uint32(b)+108)) = aQ
	cO = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = cO
	*(*int64)(unsafe.Add(a, uint32(b)+116)) = aP
	cP = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = cP
	cp = *(*int32)(unsafe.Add(a, uint32(b)+120))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = cp
	goto b
I:
	b7 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	b8 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	o = b8
	p = b7
	q = -1
	goto c
o:
	X = m.G1
	cB = *(*int64)(unsafe.Add(a, uint32(X)+uint32(_consts[90])))
	*(*int64)(unsafe.Add(a, uint32(b)+92)) = cB
	bM = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = b + 159
	if bM != 2 {
		goto J
	}
	ar = X + 503916
K:
	Y = m.G1
	cC = *(*int64)(unsafe.Add(a, uint32(Y)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(a, uint32(b)+92)) = cC
	bP = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = b + 159
	if bP != 2 {
		goto L
	}
	as = Y + 503932
M:
	bS = *(*int32)(unsafe.Add(a, uint32(ar)))
	bT = *(*int32)(unsafe.Add(a, uint32(l1)))
	bU = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bU
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bT
	K = m.Env.PyObject_VectorcallMethod(m, bS, b+88, int32(-2147483646), int32(0))
	a = m.M
	if K != 0 {
		goto N
	}
	L = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if L == 0 {
		goto O
	}
	bV = m.G1
	bW = *(*int32)(unsafe.Add(a, uint32(L)+4))
	bX = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[10])))
	if bX == 2 {
		goto P
	}
	Fn187(m, b+159)
	a = m.M
P:
	bY = m.G1
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[11])))
	if bW == bZ {
		goto D
	}
	N = b + 56
	at = 0
	b0 = m.G0
	au = 48
	f = b0 - au
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = L
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+8)) = uint8(at)
	*(*uint8)(unsafe.Add(a, uint32(f)+36)) = uint8(at)
	b1 = 1
	*(*uint8)(unsafe.Add(a, uint32(f)+47)) = uint8(b1)
	Fn3039(m, f+36, f+47)
	a = m.M
	cD = *(*int64)(unsafe.Add(a, uint32(f)+32))
	*(*int64)(unsafe.Add(a, uint32(N)+24)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(f)+24))
	*(*int64)(unsafe.Add(a, uint32(N)+16)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(f)+16))
	*(*int64)(unsafe.Add(a, uint32(N)+8)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(N))) = cG
	m.G0 = f + au
Q:
	O = b + 56
	cH = *(*int64)(unsafe.Add(a, uint32(O)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(O)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(O)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(O)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cK
R:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	j = m.Env.Malloc(m, int32(72))
	a = m.M
	if j == 0 {
		goto C
	}
	aw = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aw {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aw + 1
S:
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = c
	ax = -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ax
	cL = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = cL
	A = m.G1
	aK = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[94])))
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[96])))
	*(*int64)(unsafe.Add(a, uint32(j)+32)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[97])))
	*(*int64)(unsafe.Add(a, uint32(j)+40)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[98])))
	*(*int64)(unsafe.Add(a, uint32(j)+48)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aK
	*(*int32)(unsafe.Add(a, uint32(j)+56)) = ax
	Fn440(m, b+8)
	a = m.M
	aA = j
	goto p
u:
	w = b + 8
	h = c + 16
	g = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if g == 0 {
		goto q
	}
	aj = g + -7
	if uint32(g) < uint32(aj) {
		goto T
	}
	Q = aj
U:
	e = 0
V:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(h+e))))
	G = base.I32_extend8_s(F)
	if G < 0 {
		goto W
	}
	if ((c+19)&-4-h-e)&3 != 0 {
		goto X
	}
	if uint32(Q) <= uint32(e) {
		x = e
		goto r
	}
	H = e
Y:
	ak = h + H
	bC = *(*int32)(unsafe.Add(a, uint32(ak+4)))
	bD = *(*int32)(unsafe.Add(a, uint32(ak)))
	if (bC|bD)&-2139062144 != 0 {
		x = H
		goto r
	}
	R = H + 8
	if uint32(R) < uint32(Q) {
		H = R
		goto Y
	}
	x = R
r:
	if uint32(g) <= uint32(x) {
		y = x
		goto d
	}
	J = x
Z:
	bK = int32(*(*int8)(unsafe.Add(a, uint32(h+J))))
	if bK < 0 {
		y = J
		goto d
	}
	ao = J + 1
	if g != ao {
		J = ao
		goto Z
	}
q:
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(w))) = 0
aa:
	bL = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if bL != 1 {
		goto I
	}
	i = m.Env.Malloc(m, int32(72))
	a = m.M
	if i == 0 {
		goto E
	}
	ap = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ap {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ap + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = c
	aq = -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aq
	cA = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = cA
	z = m.G1
	aF = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[94])))
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[96])))
	*(*int64)(unsafe.Add(a, uint32(i)+32)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[97])))
	*(*int64)(unsafe.Add(a, uint32(i)+40)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[98])))
	*(*int64)(unsafe.Add(a, uint32(i)+48)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aF
	*(*int32)(unsafe.Add(a, uint32(i)+56)) = aq
	aA = i
	goto p
t:
	Fn1265(m, b+88, c)
	a = m.M
	af = *(*int32)(unsafe.Add(a, uint32(b)+96))
	ag = *(*int32)(unsafe.Add(a, uint32(b)+92))
	ah = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if ah == -1 {
		goto ac
	}
	bA = *(*int32)(unsafe.Add(a, uint32(b)+124))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = bA
	cx = *(*int64)(unsafe.Add(a, uint32(b)+116))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(b)+108))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(b)+100))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = cz
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = af
	ai = ag
ad:
	*(*int32)(unsafe.Add(a, uint32(l0))) = ah
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ai
	goto b
s:
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ae {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ae + 1
ae:
	bz = 2
	*(*uint8)(unsafe.Add(a, uint32(l0)+16)) = uint8(bz)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(l0))) = -4294967297
	goto b
ac:
	bB = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+16)) = uint8(bB)
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = af
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = ag
	ai = -1
	goto ad
T:
	Q = 0
	goto U
d:
	if uint32(y) < uint32(g) {
		e = y
		goto V
	}
	goto q
X:
	y = e + 1
	goto d
W:
	l = 1103806595072
	bE = m.G1
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(bE+76402+F))))
	switch bF + -2 {
	case 0:
		goto af
	case 1:
		goto ag
	case 2:
		goto ah
	default:
		d = l
	}
a:
	*(*int64)(unsafe.Add(a, uint32(w)+4)) = d | base.I64_extend_i32_u(e)
	*(*int32)(unsafe.Add(a, uint32(w))) = 1
	goto aa
l:
	y = W + 1
	goto d
e:
	V = e + 2
	if uint32(g) <= uint32(V) {
		d = 0
		goto a
	}
	bJ = int32(*(*int8)(unsafe.Add(a, uint32(h+V))))
	if bJ <= -65 {
		W = V
		goto l
	}
	d = 2203318222848
	goto a
ai:
	T = int32(*(*int8)(unsafe.Add(a, uint32(h+am))))
	switch F + -240 {
	case 0:
		goto aj
	default:
	case 4:
		goto ak
	}
	if 2 < uint32((G+15)&255) {
		d = l
		goto a
	}
	if T < -64 {
		goto m
	}
	d = l
	goto a
al:
	I = int32(*(*int8)(unsafe.Add(a, uint32(h+al))))
	switch F + -224 {
	case 0:
		goto am
	default:
	case 13:
		goto an
	}
	if uint32((G+31)&255) < 12 {
		goto ao
	}
	if G&-2 != -18 {
		d = l
		goto a
	}
	if I < -64 {
		goto e
	}
	d = l
	goto a
ap:
	bG = int32(*(*int8)(unsafe.Add(a, uint32(h+S))))
	if -65 < bG {
		d = l
		goto a
	}
	W = S
	goto l
ah:
	am = e + 1
	if uint32(am) < uint32(g) {
		goto ai
	}
	d = 0
	goto a
ag:
	al = e + 1
	if uint32(al) < uint32(g) {
		goto al
	}
	d = 0
	goto a
af:
	S = e + 1
	if uint32(S) < uint32(g) {
		goto ap
	}
	d = 0
	goto a
an:
	if -97 < I {
		d = l
		goto a
	}
	goto e
am:
	if I&-32 == -96 {
		goto e
	}
	d = l
	goto a
ao:
	if I < -64 {
		goto e
	}
	d = l
	goto a
m:
	an = e + 2
	if uint32(an) < uint32(g) {
		goto aq
	}
	d = 0
	goto a
ak:
	if -113 < T {
		d = l
		goto a
	}
	goto m
aj:
	if uint32((T+112)&255) < 48 {
		goto m
	}
	d = l
	goto a
aq:
	bH = int32(*(*int8)(unsafe.Add(a, uint32(h+an))))
	if !(bH <= -65) {
		d = 2203318222848
		goto a
	}
	U = e + 3
	if uint32(g) <= uint32(U) {
		d = 0
		goto a
	}
	bI = int32(*(*int8)(unsafe.Add(a, uint32(h+U))))
	if bI < -64 {
		W = U
		goto l
	}
	d = 3302829850624
	goto a
J:
	bN = m.G1
	bO = Fn272(m, bN+503912, b+88)
	a = m.M
	ar = bO
	goto K
L:
	bQ = m.G1
	bR = Fn272(m, bQ+503928, b+88)
	a = m.M
	as = bR
	goto M
N:
	b2 = *(*int32)(unsafe.Add(a, uint32(K)+4))
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(b2)+87)))
	if b3&16 != 0 {
		goto B
	}
	b4 = m.G6
	av = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < av {
		goto ar
	}
	b5 = m.G6
	*(*int32)(unsafe.Add(a, uint32(b5))) = av + 1
ar:
	b6 = m.G6
	Fn271(m, b+16, K, b6)
	a = m.M
	goto R
O:
	Fn189(m, b+56)
	a = m.M
	goto Q
F:
	cd = m.G1
	Fn449(m, b+88, cd+604408, b+8)
	a = m.M
	ce = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if ce != 0 {
		goto A
	}
	cf = *(*int32)(unsafe.Add(a, uint32(b)+92))
	az = cf
	goto G
H:
	cq = *(*int32)(unsafe.Add(a, uint32(b)+92))
	o = cq
	p = c
	q = -2
	goto c
w:
	n = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if n == 0 {
		goto n
	}
	Fn345(m, b+88, n)
	a = m.M
	cu = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if cu != 1 {
		goto as
	}
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = a4
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+92)) = a4
	cY = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = cY
	*(*int64)(unsafe.Add(a, uint32(b)+100)) = a3
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = cZ
	*(*int64)(unsafe.Add(a, uint32(b)+108)) = a2
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = c0
	*(*int64)(unsafe.Add(a, uint32(b)+116)) = a1
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = c1
	cv = *(*int32)(unsafe.Add(a, uint32(b)+120))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = cv
	aB = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aB {
		goto b
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aC
	if aC != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto b
as:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+92))
	ac = -2
	ad = *(*int32)(unsafe.Add(a, uint32(n)))
	if !(ad <= 1073741823) {
		o = ab
		p = ad
		q = ac
		goto c
	}
	P = ad + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = P
	if P != 0 {
		o = ab
		p = P
		q = ac
		goto c
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	o = ab
	p = P
	q = ac
	goto c
x:
	Fn2748(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2179(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var bg, b, ar, Y, bh, bi, bj, bk, bl, Z, as, bm, at, au, bn, bo int32
	var aa, bp, bq, ab, br, bs, I, Q, bt, bu, bv, bw, bx, R, av, by int32
	var aw, f, bz, bA, bB, bC, bD, bE, ac, bF, bG, bH, bI, bJ, bK, ax int32
	var J, ay, az, bL, ad, aA, aB, K, bM, bN, h, L, bO, bP, d, e int32
	var N, aC, ae, g, S, T, U, aD, bQ, bR, af, bS, bT, ag, aE, aF int32
	var bU, V, ah, aG, bV, ai, bW, aj, bX, ak, O, W, bY, aH, P, bZ int32
	var b0, b1, b2, b3, b4, b5, b6, b7, b8, aI, aJ, aK, b9, X, aL, aM int32
	var ca, A, al, cb, n, l, aN, cc, cd, ce, aO, aP, cf, cg, ch, o int32
	var p, q, am, aQ, aR, an, ci, j, aS, aT, cj, aU, ck, cl, aV, cm int32
	var cn, co, cp, B, C, D, E, F, G, aW, aX, aY, cq, cr, cs, v int32
	var aZ, a0, H, ct, a1, a2, ao, cu, k, a3, a4, cv, r, s, w, x int32
	var y, z, ap, a5, a6, t, u, a7, cw, cx, aq, a8, a9 int32
	var ba, bb, bc, bd, cy, cz, cA, cB, cC, cD, cE, cF, cG, cH, cI, cJ int64
	var cK, cL, cM, cN, cO, cP, cQ, cR, cS, cT, cU, i, c, cV, cW, cX int64
	var cY, cZ, be, c0, c1, bf, c2, c3 int64
	bg = m.G0
	b = bg - 304
	m.G0 = b
	ar = 4
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = ar
	Y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = Y + 43161
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Y + 42300
	bh = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = b + 48
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = b + 280
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = b + 303
	if bh != 2 {
		goto s
	}
	bi = m.G1
	Z = bi + 604396
t:
	as = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+13)))
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	at = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+14)))
	if at == 2 {
		goto u
	}
	au = at
v:
	if au&1 == 0 {
		goto w
	}
	if as&255 == 0 {
		goto x
	}
w:
	if as&255 != 0 {
		goto j
	}
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+38)))
	if 254 <= uint32((bn+-1)&255) {
		goto j
	}
	bo = 0
	*(*uint8)(unsafe.Add(a, uint32(l3)+38)) = uint8(bo)
j:
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bp = *(*int32)(unsafe.Add(a, uint32(l1)))
	bq = *(*int32)(unsafe.Add(a, uint32(l2)))
	if bq == -2147483643 {
		goto y
	}
	ab = m.Env.Malloc(m, int32(72))
	a = m.M
	if ab != 0 {
		goto z
	}
	Fn2748(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	m.G0 = b + 304
	return
A:
	Fn2748(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
B:
	Fn2748(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
C:
	aq = m.Env.Malloc(m, int32(72))
	a = m.M
	if aq == 0 {
		goto A
	}
	a8 = b + 128
	Fn2183(m, a8, l2)
	a = m.M
	a9 = b + 168
	Fn2184(m, a9, a8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = -1
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = 2147483751
	base.MemoryCopy(m, aq, a9, int32(72))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aq
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	goto e
k:
	Fn2100(m, l0, Z, b+8)
	a = m.M
	goto e
D:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = w
	*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(x)
	*(*uint8)(unsafe.Add(a, uint32(b)+14)) = uint8(r)
	*(*uint16)(unsafe.Add(a, uint32(b)+12)) = uint16(y)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = s
	if s&192 != 128 {
		goto C
	}
	goto k
b:
	a7 = 0
	*(*uint16)(unsafe.Add(a, uint32(l0)+13)) = uint16(a7)
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = t
	cw = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+12)) = uint8(cw)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = u
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = c3
	cx = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = cx
	*(*uint8)(unsafe.Add(a, uint32(l0+15))) = uint8(a7)
	goto e
d:
	if bp&1 != 0 {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = s
	*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(x)
	*(*uint8)(unsafe.Add(a, uint32(b)+14)) = uint8(r)
	*(*uint16)(unsafe.Add(a, uint32(b)+12)) = uint16(y)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = z
	goto k
F:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = e
	aY = 1
	*(*int32)(unsafe.Add(a, uint32(b)+115)) = aY
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = aY
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = e
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(b)+92)))
	*(*uint8)(unsafe.Add(a, uint32(b)+288)) = uint8(cq)
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = 4294967296
	cr = Fn2099(m, b+280, b+168)
	a = m.M
	if cr != 0 {
		goto G
	}
	cs = *(*int32)(unsafe.Add(a, uint32(b)+176))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cs
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = c0
	v = m.Env.Malloc(m, int32(72))
	a = m.M
	if v == 0 {
		goto H
	}
	aZ = b + 48
	Fn2183(m, aZ, l2)
	a = m.M
	a0 = b + 168
	Fn2184(m, a0, aZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = -2147483546
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = -1
	H = 0
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = H
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+188)) = c1
	ct = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = ct
	base.MemoryCopy(m, v, a0, int32(72))
	if L == -2 {
		goto I
	}
	if 4294967293 < uint32(L+-1) {
		t = H
		u = v
		goto b
	}
	m.Env.Free(m, h)
	a = m.M
	t = H
	u = v
	goto b
l:
	if L == -2 {
		goto J
	}
	if 4294967293 < uint32(L+-1) {
		r = B
		s = C
		w = D
		x = E
		y = F
		z = G
		goto d
	}
	m.Env.Free(m, h)
	a = m.M
	r = B
	s = C
	w = D
	x = E
	y = F
	z = G
	goto d
m:
	if e != 16 {
		goto F
	}
	aU = *(*int32)(unsafe.Add(a, uint32(d)+7))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aU
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(d)+11)))
	*(*uint8)(unsafe.Add(a, uint32(b)+92)) = uint8(ck)
	cl = *(*int32)(unsafe.Add(a, uint32(d)+3))
	*(*int32)(unsafe.Add(a, uint32(b)+115)) = cl
	aV = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aV
	cm = *(*int32)(unsafe.Add(a, uint32(d)+12))
	cn = *(*int32)(unsafe.Add(a, uint32(b)+89))
	co = int32(*(*uint16)(unsafe.Add(a, uint32(b)+116)))
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(b)+118)))
	B = cp
	C = cn
	D = cm
	E = aU
	F = co
	G = aV
	goto l
K:
	Fn2748(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
L:
	Fn194(m, 1, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
M:
	Fn2748(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
N:
	an = m.G1
	ci = m.G0
	j = ci - 32
	m.G0 = j
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(j))) = an + 461977
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = an + 495508
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = b + 303
	aS = m.G2
	be = 32
	aT = 8
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = base.I64_extend_i32_u(aS+28)<<(uint(be)%64) | base.I64_extend_i32_u(j+aT)
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = base.I64_extend_i32_u(aS+aT)<<(uint(be)%64) | base.I64_extend_i32_u(j)
	cj = m.G1
	Fn217(m, cj+3518, j+16, an+594668)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
O:
	Fn193(m, Q)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	am = m.Env.Malloc(m, int32(72))
	a = m.M
	if am == 0 {
		goto K
	}
	aQ = b + 128
	Fn2183(m, aQ, l2)
	a = m.M
	aR = b + 168
	Fn2184(m, aR, aQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = -1
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = -2147483564
	base.MemoryCopy(m, am, aR, int32(72))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = am
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	goto e
P:
	cf = *(*int32)(unsafe.Add(a, uint32(b)+180))
	cg = *(*int32)(unsafe.Add(a, uint32(b)+176))
	ch = *(*int32)(unsafe.Add(a, uint32(b)+172))
	o = ch
	p = cg
	q = cf
	goto c
n:
	A = *(*int32)(unsafe.Add(a, uint32(b)+200))
	al = *(*int32)(unsafe.Add(a, uint32(b)+196))
	cb = *(*int32)(unsafe.Add(a, uint32(b)+192))
	n = 4
	l = m.Env.Malloc(m, n)
	a = m.M
	if l == 0 {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = 1145656661
	if cb != 0 {
		goto Q
	}
	o = n
	p = l
	q = 4
	goto c
R:
	Fn434(m, b+168, I)
	a = m.M
	aL = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aL {
		goto o
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = aM
	if aM != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
o:
	ca = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if ca != 1 {
		goto P
	}
	goto n
p:
	X = b + 248
	cW = *(*int64)(unsafe.Add(a, uint32(X)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(X)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(X)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(X)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = cZ
	goto n
S:
	Fn189(m, b+248)
	a = m.M
	goto p
T:
	aI = b + 280
	Fn2183(m, aI, l2)
	a = m.M
	aJ = b + 168
	Fn2184(m, aJ, aI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = -2147483546
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = -1
	aK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = aK
	cV = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+188)) = cV
	b9 = *(*int32)(unsafe.Add(a, uint32(b)+120))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = b9
	base.MemoryCopy(m, ac, aJ, int32(72))
	t = aK
	u = ac
	goto b
z:
	ax = b + 280
	Fn2183(m, ax, l2)
	a = m.M
	J = m.G1
	ay = b + 168
	Fn2184(m, ay, ax)
	a = m.M
	cJ = *(*int64)(unsafe.Add(a, uint32(J)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(J)+uint32(_consts[85])))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(J)+uint32(_consts[86])))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(J)+uint32(_consts[87])))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(J)+uint32(_consts[88])))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = cN
	az = -1
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = az
	base.MemoryCopy(m, ab, ay, int32(72))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = 4294967296
	Fn1261(m, b+48)
	a = m.M
	Fn2222(m, b+128, l2, 0)
	a = m.M
	bL = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if bL == az {
		goto U
	}
	ad = m.Env.Malloc(m, int32(72))
	a = m.M
	if ad == 0 {
		goto M
	}
	aA = b + 48
	Fn2183(m, aA, l2)
	a = m.M
	aB = b + 168
	Fn2184(m, aB, aA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = -1
	K = m.G1
	cO = *(*int64)(unsafe.Add(a, uint32(K)+uint32(_consts[100])))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(K)+uint32(_consts[101])))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(K)+uint32(_consts[102])))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(K)+uint32(_consts[103])))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(K)+uint32(_consts[104])))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = cS
	base.MemoryCopy(m, ad, aB, int32(72))
	Fn1261(m, b+128)
	a = m.M
	cT = *(*int64)(unsafe.Add(a, uint32(b)+148))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(b)+156))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cU
	bM = *(*int32)(unsafe.Add(a, uint32(b)+164))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bM
	bN = *(*int32)(unsafe.Add(a, uint32(b)+144))
	t = bN
	u = ad
	goto b
y:
	bA = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	bB = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	Fn2098(m, b+48, bA, bB)
	a = m.M
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(b)+48)))
	if bC != 1 {
		goto V
	}
	cG = *(*int64)(unsafe.Add(a, uint32(b)+60))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(b)+52))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cH
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = 4294967296
	bD = Fn2099(m, b+96, b+168)
	a = m.M
	if bD != 0 {
		goto N
	}
	bE = *(*int32)(unsafe.Add(a, uint32(b)+176))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bE
	cI = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cI
	ac = m.Env.Malloc(m, int32(72))
	a = m.M
	if ac != 0 {
		goto T
	}
	Fn2748(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
x:
	bs = *(*int32)(unsafe.Add(a, uint32(Z)))
	I = m.Env.PyType_GetQualName(m, bs)
	a = m.M
	if I != 0 {
		goto R
	}
	Q = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if Q == 0 {
		goto S
	}
	bt = m.G1
	bu = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	bv = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[10])))
	if bv == 2 {
		goto W
	}
	Fn187(m, b+303)
	a = m.M
W:
	bw = m.G1
	bx = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[11])))
	if bu == bx {
		goto O
	}
	R = b + 248
	av = 0
	by = m.G0
	aw = 48
	f = by - aw
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = Q
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+8)) = uint8(av)
	*(*uint8)(unsafe.Add(a, uint32(f)+36)) = uint8(av)
	bz = 1
	*(*uint8)(unsafe.Add(a, uint32(f)+47)) = uint8(bz)
	Fn3039(m, f+36, f+47)
	a = m.M
	cC = *(*int64)(unsafe.Add(a, uint32(f)+32))
	*(*int64)(unsafe.Add(a, uint32(R)+24)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(f)+24))
	*(*int64)(unsafe.Add(a, uint32(R)+16)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(f)+16))
	*(*int64)(unsafe.Add(a, uint32(R)+8)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(R))) = cF
	m.G0 = f + aw
	goto p
X:
	ba = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bd
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+172)) = bd
	cy = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = cy
	*(*int64)(unsafe.Add(a, uint32(b)+180)) = bc
	cz = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = cz
	*(*int64)(unsafe.Add(a, uint32(b)+188)) = bb
	cA = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = cA
	*(*int64)(unsafe.Add(a, uint32(b)+196)) = ba
	cB = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = cB
	br = *(*int32)(unsafe.Add(a, uint32(b)+200))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = br
	goto e
s:
	bj = m.G1
	Fn449(m, b+168, bj+604392, b+128)
	a = m.M
	bk = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if bk != 0 {
		goto X
	}
	bl = *(*int32)(unsafe.Add(a, uint32(b)+172))
	Z = bl
	goto t
u:
	au = bm
	goto v
V:
	bF = *(*int32)(unsafe.Add(a, uint32(b)+61))
	bG = *(*int32)(unsafe.Add(a, uint32(b)+57))
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(b)+56)))
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(b)+55)))
	bJ = int32(*(*uint16)(unsafe.Add(a, uint32(b)+53)))
	bK = *(*int32)(unsafe.Add(a, uint32(b)+49))
	r = bI
	s = bG
	w = bF
	x = bH
	y = bJ
	z = bK
	goto d
U:
	h = *(*int32)(unsafe.Add(a, uint32(b)+136))
	L = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if L == -2 {
		goto Y
	}
	bO = *(*int32)(unsafe.Add(a, uint32(b)+140))
	d = h
	e = bO
Z:
	N = b + 48
	if e == 0 {
		goto q
	}
	aC = e + -7
	if uint32(e) < uint32(aC) {
		goto aa
	}
	ae = aC
ab:
	g = 0
ac:
	S = int32(*(*uint8)(unsafe.Add(a, uint32(d+g))))
	T = base.I32_extend8_s(S)
	if T < 0 {
		goto ad
	}
	if ((d+3)&-4-d-g)&3 != 0 {
		goto ae
	}
	if uint32(ae) <= uint32(g) {
		O = g
		goto r
	}
	U = g
af:
	aD = d + U
	bQ = *(*int32)(unsafe.Add(a, uint32(aD+4)))
	bR = *(*int32)(unsafe.Add(a, uint32(aD)))
	if (bQ|bR)&-2139062144 != 0 {
		O = U
		goto r
	}
	af = U + 8
	if uint32(af) < uint32(ae) {
		U = af
		goto af
	}
	O = af
r:
	if uint32(e) <= uint32(O) {
		P = O
		goto f
	}
	W = O
ag:
	bY = int32(*(*int8)(unsafe.Add(a, uint32(d+W))))
	if bY < 0 {
		P = W
		goto f
	}
	aH = W + 1
	if e != aH {
		W = aH
		goto ag
	}
q:
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(N))) = 0
ah:
	bZ = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if bZ == 1 {
		goto m
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	b1 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn2098(m, b+168, b0, b1)
	a = m.M
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+168)))
	if b2 == 1 {
		goto m
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(b)+181))
	b4 = *(*int32)(unsafe.Add(a, uint32(b)+177))
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+176)))
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+175)))
	b7 = int32(*(*uint16)(unsafe.Add(a, uint32(b)+173)))
	b8 = *(*int32)(unsafe.Add(a, uint32(b)+169))
	B = b6
	C = b4
	D = b3
	E = b5
	F = b7
	G = b8
	goto l
Y:
	bP = *(*int32)(unsafe.Add(a, uint32(h)+8))
	d = h + 16
	e = bP
	goto Z
aa:
	ae = 0
	goto ab
f:
	if uint32(P) < uint32(e) {
		g = P
		goto ac
	}
	goto q
ae:
	P = g + 1
	goto f
ad:
	i = 1103806595072
	bS = m.G1
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(bS+76402+S))))
	switch bT + -2 {
	case 0:
		goto ai
	case 1:
		goto aj
	case 2:
		goto ak
	default:
		c = i
	}
a:
	*(*int64)(unsafe.Add(a, uint32(N)+4)) = c | base.I64_extend_i32_u(g)
	*(*int32)(unsafe.Add(a, uint32(N))) = 1
	goto ah
h:
	P = ak + 1
	goto f
g:
	aj = g + 2
	if uint32(e) <= uint32(aj) {
		c = 0
		goto a
	}
	bX = int32(*(*int8)(unsafe.Add(a, uint32(d+aj))))
	if bX <= -65 {
		ak = aj
		goto h
	}
	c = 2203318222848
	goto a
al:
	ah = int32(*(*int8)(unsafe.Add(a, uint32(d+aF))))
	switch S + -240 {
	case 0:
		goto am
	default:
	case 4:
		goto an
	}
	if 2 < uint32((T+15)&255) {
		c = i
		goto a
	}
	if ah < -64 {
		goto i
	}
	c = i
	goto a
ao:
	V = int32(*(*int8)(unsafe.Add(a, uint32(d+aE))))
	switch S + -224 {
	case 0:
		goto ap
	default:
	case 13:
		goto aq
	}
	if uint32((T+31)&255) < 12 {
		goto ar
	}
	if T&-2 != -18 {
		c = i
		goto a
	}
	if V < -64 {
		goto g
	}
	c = i
	goto a
as:
	bU = int32(*(*int8)(unsafe.Add(a, uint32(d+ag))))
	if -65 < bU {
		c = i
		goto a
	}
	ak = ag
	goto h
ak:
	aF = g + 1
	if uint32(aF) < uint32(e) {
		goto al
	}
	c = 0
	goto a
aj:
	aE = g + 1
	if uint32(aE) < uint32(e) {
		goto ao
	}
	c = 0
	goto a
ai:
	ag = g + 1
	if uint32(ag) < uint32(e) {
		goto as
	}
	c = 0
	goto a
aq:
	if -97 < V {
		c = i
		goto a
	}
	goto g
ap:
	if V&-32 == -96 {
		goto g
	}
	c = i
	goto a
ar:
	if V < -64 {
		goto g
	}
	c = i
	goto a
i:
	aG = g + 2
	if uint32(aG) < uint32(e) {
		goto at
	}
	c = 0
	goto a
an:
	if -113 < ah {
		c = i
		goto a
	}
	goto i
am:
	if uint32((ah+112)&255) < 48 {
		goto i
	}
	c = i
	goto a
at:
	bV = int32(*(*int8)(unsafe.Add(a, uint32(d+aG))))
	if !(bV <= -65) {
		c = 2203318222848
		goto a
	}
	ai = g + 3
	if uint32(e) <= uint32(ai) {
		c = 0
		goto a
	}
	bW = int32(*(*int8)(unsafe.Add(a, uint32(d+ai))))
	if bW < -64 {
		ak = ai
		goto h
	}
	c = 3302829850624
	goto a
Q:
	if al == 0 {
		goto au
	}
	aN = *(*int32)(unsafe.Add(a, uint32(A)))
	if aN == 0 {
		goto av
	}
	m.T0[aN].(func(*base.Module, int32))(m, al)
	a = m.M
av:
	cc = *(*int32)(unsafe.Add(a, uint32(A)+4))
	if cc != 0 {
		goto aw
	}
	o = n
	p = l
	q = 4
	goto c
au:
	cd = m.G1
	ce = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[12])))
	if 0 < ce {
		goto ax
	}
	Fn224(m, A)
	a = m.M
	o = n
	p = l
	q = 4
	goto c
aw:
	m.Env.Free(m, al)
	a = m.M
	o = n
	p = l
	q = 4
	goto c
ax:
	aO = *(*int32)(unsafe.Add(a, uint32(A)))
	if !(aO <= 1073741823) {
		o = n
		p = l
		q = 4
		goto c
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aP
	if aP != 0 {
		o = n
		p = l
		q = 4
		goto c
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	o = n
	p = l
	q = 4
	goto c
J:
	aW = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aW {
		r = B
		s = C
		w = D
		x = E
		y = F
		z = G
		goto d
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aX
	if aX != 0 {
		r = B
		s = C
		w = D
		x = E
		y = F
		z = G
		goto d
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	r = B
	s = C
	w = D
	x = E
	y = F
	z = G
	goto d
H:
	Fn2748(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
G:
	ao = m.G1
	cu = m.G0
	k = cu - 32
	m.G0 = k
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(k))) = ao + 461977
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = ao + 495508
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = b + 303
	a3 = m.G2
	bf = 32
	a4 = 8
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = base.I64_extend_i32_u(a3+28)<<(uint(bf)%64) | base.I64_extend_i32_u(k+a4)
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = base.I64_extend_i32_u(a3+a4)<<(uint(bf)%64) | base.I64_extend_i32_u(k)
	cv = m.G1
	Fn217(m, cv+3518, k+16, ao+594668)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
I:
	a1 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < a1 {
		t = H
		u = v
		goto b
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = a2
	if a2 != 0 {
		t = H
		u = v
		goto b
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	t = H
	u = v
	goto b
E:
	if aa == int32(uint32(r&240)>>4) {
		goto D
	}
	ap = m.Env.Malloc(m, int32(72))
	a = m.M
	if ap == 0 {
		goto B
	}
	a5 = b + 48
	Fn2183(m, a5, l2)
	a = m.M
	a6 = b + 168
	Fn2184(m, a6, a5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = -1
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = 2147483751
	base.MemoryCopy(m, ap, a6, int32(72))
	t = 0
	u = ap
	goto b
}
func Fn2384(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var a1, b, Q, R, S, T, U, a2, a3, V, h, p, q, a4, a5, z int32
	var a6, W, r, a7, i, A, X, a8, Y, B, a9, ba, bb, bc, bd, Z int32
	var C, aa, be, ab, ac, bf, ad, bg, bh, l, g, bi, ae, af, s, bj int32
	var bk, bl, bm, bn, t, ag, bo, ah, d, bp, u, bq, ai, aj, br, bs int32
	var D, ak, al, am, an, E, ao, bt, ap, bu, bv, bw, aq, ar, as, v int32
	var bx, at, au, av, w, e, aw, ax, by, F, bz, bA, j, G, ay, bB int32
	var az, H, bC, bD, bE, bF, I, bG, aA, J, c, aB, bH, aC, x, bI int32
	var aD, aE, aF, y, f, aG, aH, bJ, K, bK, bL, k, L, aI, bM, aJ int32
	var N, bN, bO, bP, bQ, O, bR, aK, P, bS, aL, aM, n, bT, bU, aN int32
	var aO, o, bV, aP, aQ, aR, bW, bX, aS, aT, aU, bY, bZ, b0, b1, aV int32
	var aW int32
	var b2, b3, b4, b5, b6, b7, b8, b9, ca, cb, cc, cd, ce, cf, cg, ch int64
	var ci, cj, ck, cl, cm, cn, co, cp, cq, cr, cs, ct, cu, cv, cw, cx int64
	var cy, cz, cA, cB, cC, cD, cE, cF, cG, cH, cI, cJ, cK, cL, cM, cN int64
	var cO, cP, cQ, cR, cS, cT, cU, cV, cW, cX, cY, cZ, c0, c1, c2, c3 int64
	var c4, c5, c6, c7, aX, aY, aZ, a0, c8, c9, da, db int64
	a1 = m.G0
	b = a1 - 336
	m.G0 = b
	Q = *(*int32)(unsafe.Add(a, uint32(l2)))
	if Q != -2 {
		goto s
	}
	R = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	Fn1265(m, b+136, R)
	a = m.M
	S = *(*int32)(unsafe.Add(a, uint32(b)+144))
	T = *(*int32)(unsafe.Add(a, uint32(b)+140))
	U = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if U == -1 {
		h = R
		p = S
		q = T
		goto f
	}
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = b4
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+148))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = a2
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = S
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = T
	*(*int32)(unsafe.Add(a, uint32(l0))) = U
a:
	m.G0 = b + 336
	return
f:
	a4 = *(*int32)(unsafe.Add(a, uint32(l1)))
	switch a4 {
	default:
	case 1:
		goto t
	case 2:
		goto u
	}
	a5 = m.G1
	Fn2188(m, b+136, a5+39856, l5, q, p)
	a = m.M
	z = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	a6 = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if z != a6 {
		goto g
	}
	W = 16
	r = l1 + W
	a7 = m.G0
	i = a7 - W
	m.G0 = i
	A = 4
	X = *(*int32)(unsafe.Add(a, uint32(r)))
	a8 = *(*int32)(unsafe.Add(a, uint32(r)+4))
	Y = X << 1
	if uint32(A) < uint32(Y) {
		goto v
	}
	B = A
w:
	Fn259(m, i+A, X, a8, B, 8, 72)
	a = m.M
	a9 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if a9 != 1 {
		goto x
	}
	ba = *(*int32)(unsafe.Add(a, uint32(i)+8))
	bb = *(*int32)(unsafe.Add(a, uint32(i)+12))
	Fn257(m, ba, bb)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
s:
	a3 = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	V = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	h = V
	p = a3
	q = V
	goto f
u:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if aa == 0 {
		goto y
	}
	Fn2216(m, b+8, aa, l3, l4, C)
	a = m.M
	be = *(*int32)(unsafe.Add(a, uint32(b)+8))
	switch be + 1 {
	case 0:
		goto z
	case 1:
		goto A
	default:
	}
	cq = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cu
	goto a
t:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto a
g:
	bd = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	Z = 72
	base.MemoryCopy(m, bd+z*Z, b+136, Z)
	*(*int32)(unsafe.Add(a, uint32(l1)+24)) = z + 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto a
v:
	B = Y
	goto w
x:
	bc = *(*int32)(unsafe.Add(a, uint32(i)+8))
	*(*int32)(unsafe.Add(a, uint32(r))) = B
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = bc
	m.G0 = i + 16
	goto g
b:
	aB = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if aB == 0 {
		goto B
	}
	Fn1873(m, b+8, aB, l5, C)
	a = m.M
	bH = *(*int32)(unsafe.Add(a, uint32(b)+8))
	switch bH + 1 {
	case 0:
		goto C
	case 1:
		goto D
	default:
	}
	cD = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cH
	if c == 0 {
		goto a
	}
h:
	b0 = m.G1
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[12])))
	if 0 < b1 {
		goto E
	}
	Fn224(m, c)
	a = m.M
	goto a
c:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = J
	Fn1887(m, b+48)
	a = m.M
	c = 0
	goto b
F:
	J = e + 72
	goto c
G:
	Fn193(m, s)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
A:
	as = *(*int32)(unsafe.Add(a, uint32(b)+20))
	v = *(*int32)(unsafe.Add(a, uint32(b)+16))
	bx = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bx
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = v
	at = as * 72
	au = v + at
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = au
	if as == 0 {
		J = v
		goto c
	}
	av = b + 124
	w = l1 + 16
	e = v
	aw = at
H:
	ax = *(*int32)(unsafe.Add(a, uint32(e+56)))
	if ax == -2 {
		goto F
	}
	ci = *(*int64)(unsafe.Add(a, uint32(e+60)))
	*(*int64)(unsafe.Add(a, uint32(av))) = ci
	by = *(*int32)(unsafe.Add(a, uint32(e+68)))
	*(*int32)(unsafe.Add(a, uint32(av)+8)) = by
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ax
	cj = *(*int64)(unsafe.Add(a, uint32(e)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(e)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(e)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(e)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cp
	Fn2186(m, b+136, b+64, q, p)
	a = m.M
	F = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	bz = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if F != bz {
		goto i
	}
	bA = m.G0
	j = bA - 16
	m.G0 = j
	G = 4
	ay = *(*int32)(unsafe.Add(a, uint32(w)))
	bB = *(*int32)(unsafe.Add(a, uint32(w)+4))
	az = ay << 1
	if uint32(G) < uint32(az) {
		goto I
	}
	H = G
J:
	Fn259(m, j+G, ay, bB, H, 8, 72)
	a = m.M
	bC = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if bC != 1 {
		goto K
	}
	bD = *(*int32)(unsafe.Add(a, uint32(j)+8))
	bE = *(*int32)(unsafe.Add(a, uint32(j)+12))
	Fn257(m, bD, bE)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
z:
	l = *(*int32)(unsafe.Add(a, uint32(b)+12))
	g = *(*int32)(unsafe.Add(a, uint32(l)+4))
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(g)+87)))
	if bi&16 != 0 {
		c = l
		goto b
	}
	ae = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ae {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = ae + 1
L:
	af = m.Env.PyType_GetQualName(m, g)
	a = m.M
	if af != 0 {
		goto M
	}
	s = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if s == 0 {
		goto N
	}
	bj = m.G1
	bk = *(*int32)(unsafe.Add(a, uint32(s)+4))
	bl = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[10])))
	if bl == 2 {
		goto O
	}
	Fn187(m, b+335)
	a = m.M
O:
	bm = m.G1
	bn = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[11])))
	if bk == bn {
		goto G
	}
	t = b + 296
	ag = 0
	bo = m.G0
	ah = 48
	d = bo - ah
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = s
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(ag)
	*(*uint8)(unsafe.Add(a, uint32(d)+36)) = uint8(ag)
	bp = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+47)) = uint8(bp)
	Fn3039(m, d+36, d+47)
	a = m.M
	b5 = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(t)+24)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(t)+16)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(t))) = b8
	m.G0 = d + ah
P:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	u = b + 296
	b9 = *(*int64)(unsafe.Add(a, uint32(u)))
	*(*int64)(unsafe.Add(a, uint32(b)+140)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(u)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+148)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(u)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+156)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(u)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+164)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = cg
	bq = *(*int32)(unsafe.Add(a, uint32(b)+168))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = bq
	ai = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ai {
		goto d
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aj
	if aj != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
d:
	bv = m.G1
	bw = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[12])))
	if 0 < bw {
		goto Q
	}
	Fn224(m, l)
	a = m.M
	goto a
y:
	if Q != -2 {
		goto R
	}
	ab = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741824 <= ab {
		c = h
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = ab + 1
	c = h
	goto b
R:
	ac = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(C+16))))
	if bf&255 == 0 {
		goto S
	}
	ad = m.Env.PyUnicode_FromStringAndSize(m, h, ac)
	a = m.M
	if ad != 0 {
		c = ad
		goto b
	}
	bg = m.G1
	Fn167(m, bg+525588)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
S:
	bh = Fn1970(m, h, ac)
	a = m.M
	c = bh
	goto b
M:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = af
	br = m.G2
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = base.I64_extend_i32_u(br+45)<<32 | base.I64_extend_i32_u(b+64)
	bs = m.G1
	Fn837(m, b+212, bs+29989, b+136)
	a = m.M
	D = *(*int32)(unsafe.Add(a, uint32(b)+64))
	ak = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < ak {
		goto j
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = al
	if al != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
j:
	am = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < am {
		goto k
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = an
	if an != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
k:
	E = Fn289(m, 4, 12)
	a = m.M
	ao = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(ao)
	bt = m.G1
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = bt + 493136
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = E
	ap = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = ap
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(ao)
	*(*int32)(unsafe.Add(a, uint32(l0))) = ap
	bu = *(*int32)(unsafe.Add(a, uint32(b)+220))
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = bu
	ch = *(*int64)(unsafe.Add(a, uint32(b)+212))
	*(*int64)(unsafe.Add(a, uint32(E))) = ch
	goto d
N:
	Fn189(m, b+296)
	a = m.M
	goto P
Q:
	aq = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aq {
		goto a
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ar
	if ar != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto a
T:
	J = au
	goto c
i:
	I = 72
	bG = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	base.MemoryCopy(m, bG+F*I, b+136, I)
	*(*int32)(unsafe.Add(a, uint32(l1)+24)) = F + 1
	aA = aw + -72
	if aA != 0 {
		e = e + I
		aw = aA
		goto H
	}
	goto T
I:
	H = az
	goto J
K:
	bF = *(*int32)(unsafe.Add(a, uint32(j)+8))
	*(*int32)(unsafe.Add(a, uint32(w))) = H
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = bF
	m.G0 = j + 16
	goto i
U:
	aX = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a0
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+140)) = a0
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = c8
	*(*int64)(unsafe.Add(a, uint32(b)+148)) = aZ
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = c9
	*(*int64)(unsafe.Add(a, uint32(b)+156)) = aY
	da = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = da
	*(*int64)(unsafe.Add(a, uint32(b)+164)) = aX
	db = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = db
	bZ = *(*int32)(unsafe.Add(a, uint32(b)+168))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = bZ
	if c == 0 {
		goto a
	}
	goto h
l:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	bV = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aP = m.Env.PyDict_SetItem(m, bV, c, o)
	a = m.M
	if -1 < aP {
		goto m
	}
	Fn286(m, b+136)
	a = m.M
	cI = *(*int64)(unsafe.Add(a, uint32(b)+136))
	if cI != 1 {
		goto V
	}
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = cM
m:
	aQ = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aQ {
		goto n
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aR
	if aR != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
n:
	if 0 <= aP {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	cN = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+140)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+148)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+156)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+164)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = cU
	bW = *(*int32)(unsafe.Add(a, uint32(b)+168))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = bW
	Fn402(m, b+64)
	a = m.M
	goto a
o:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	bT = m.G1
	bU = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[12])))
	if 0 < bU {
		goto X
	}
	Fn224(m, n)
	a = m.M
	goto a
C:
	aM = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if c != 0 {
		o = aM
		goto l
	}
	n = aM
	goto o
B:
	Fn2187(m, b+136, l5)
	a = m.M
	bS = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if bS != 0 {
		goto U
	}
	aL = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if c == 0 {
		n = aL
		goto o
	}
	o = aL
	goto l
D:
	aC = *(*int32)(unsafe.Add(a, uint32(b)+20))
	x = *(*int32)(unsafe.Add(a, uint32(b)+16))
	bI = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bI
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = x
	aD = aC * 72
	aE = x + aD
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aE
	if aC == 0 {
		P = x
		goto e
	}
	aF = b + 124
	y = l1 + 16
	f = x
	aG = aD
Y:
	aH = *(*int32)(unsafe.Add(a, uint32(f+56)))
	if aH == -2 {
		goto Z
	}
	cv = *(*int64)(unsafe.Add(a, uint32(f+60)))
	*(*int64)(unsafe.Add(a, uint32(aF))) = cv
	bJ = *(*int32)(unsafe.Add(a, uint32(f+68)))
	*(*int32)(unsafe.Add(a, uint32(aF)+8)) = bJ
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aH
	cw = *(*int64)(unsafe.Add(a, uint32(f)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(f)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(f)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(f)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(f)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cC
	Fn2186(m, b+136, b+64, q, p)
	a = m.M
	K = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	bK = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if K != bK {
		goto p
	}
	bL = m.G0
	k = bL - 16
	m.G0 = k
	L = 4
	aI = *(*int32)(unsafe.Add(a, uint32(y)))
	bM = *(*int32)(unsafe.Add(a, uint32(y)+4))
	aJ = aI << 1
	if uint32(L) < uint32(aJ) {
		goto aa
	}
	N = L
ab:
	Fn259(m, k+L, aI, bM, N, 8, 72)
	a = m.M
	bN = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if bN != 1 {
		goto ac
	}
	bO = *(*int32)(unsafe.Add(a, uint32(k)+8))
	bP = *(*int32)(unsafe.Add(a, uint32(k)+12))
	Fn257(m, bO, bP)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = P
	Fn1887(m, b+48)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	if c == 0 {
		goto a
	}
	goto h
Z:
	P = f + 72
	goto e
ad:
	P = aE
	goto e
p:
	O = 72
	bR = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	base.MemoryCopy(m, bR+K*O, b+136, O)
	*(*int32)(unsafe.Add(a, uint32(l1)+24)) = K + 1
	aK = aG + -72
	if aK != 0 {
		f = f + O
		aG = aK
		goto Y
	}
	goto ad
aa:
	N = aJ
	goto ab
ac:
	bQ = *(*int32)(unsafe.Add(a, uint32(k)+8))
	*(*int32)(unsafe.Add(a, uint32(y))) = N
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = bQ
	m.G0 = k + 16
	goto p
X:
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
V:
	Fn189(m, b+224)
	a = m.M
	goto m
W:
	bX = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	aS = m.Env.PySet_Add(m, bX, c)
	a = m.M
	if -1 < aS {
		goto q
	}
	Fn286(m, b+136)
	a = m.M
	cV = *(*int64)(unsafe.Add(a, uint32(b)+136))
	if cV != 1 {
		goto ae
	}
	cW = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = cZ
q:
	aT = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aT {
		goto r
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aU
	if aU != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
r:
	if -1 < aS {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+140)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+148)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+156)) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+164)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = c7
	bY = *(*int32)(unsafe.Add(a, uint32(b)+168))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = bY
	goto a
ae:
	Fn189(m, b+256)
	a = m.M
	goto q
af:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto a
E:
	aV = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aV {
		goto a
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aW
	if aW != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto a
}
func Fn2409(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var aO, b, k, aP, aQ, aR, L, aS, aT, N, aU, O, s, aV, aW, z int32
	var j, P, aX, Q, aY, R, S, A, T, aZ, a0, a1, e, t, a2, a3 int32
	var a4, a5, a6, u, U, a7, V, c, a8, a9, ba, B, W, C, d, X int32
	var n, D, p, bb, o, Y, Z, aa, ab, bc, v, bd, be, bf, bg, ac int32
	var bh, f, ad, ae, l, q, af, ag, bi, ah, ai, aj, ak, bj, bk, bl int32
	var bm, bn, bo, E, g, al, r, F, bp, bq, G, w, am, br, an, bs int32
	var bt, bu, bv, H, bw, h, ao, ap, bx, I, by, i, aq, ar, bz, bA int32
	var as, at, au, bB, J, av, bC, aw, bD, bE, bF, bG, bH, K, bI, x int32
	var ax, ay, y, az, aA, aB, aC int32
	var bJ, aD, aE, aF, aG, bK, bL, bM, bN, bO, bP, bQ, bR, bS, aH, aI int64
	var aJ, aK, aL, bT, bU, bV, bW, bX, bY, bZ, b0, b1, b2, b3, b4, b5 int64
	var b6, b7, b8, b9, ca, cb, cc, cd, ce, cf, cg, ch, ci, cj, ck, cl int64
	var cm, cn, co, cp, aM, aN, cq, cr, cs, ct, cu int64
	aO = m.G0
	b = aO - 176
	m.G0 = b
	k = *(*int32)(unsafe.Add(a, uint32(l2)))
	aP = *(*int32)(unsafe.Add(a, uint32(k)+4))
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(aP)+87)))
	if aQ&32 != 0 {
		goto m
	}
	aR = m.G14
	L = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < L {
		goto n
	}
	aS = m.G14
	*(*int32)(unsafe.Add(a, uint32(aS))) = L + 1
n:
	aT = m.G14
	Fn1984(m, l0, k, aT)
	a = m.M
a:
	m.G0 = b + 176
	return
m:
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l5)+12)))
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+53)))
	O = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if O == 0 {
		goto o
	}
	s = b + 128
	aV = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aW = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	z = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	j = aV
	P = O * 76
p:
	aX = *(*int32)(unsafe.Add(a, uint32(j+64)))
	if aX != z {
		goto q
	}
	Q = *(*int32)(unsafe.Add(a, uint32(j+60)))
	aY = m.Env.Memcmp(m, Q, aW, z)
	a = m.M
	if aY == 0 {
		goto r
	}
q:
	R = P + -76
	if R != 0 {
		j = j + 76
		P = R
		goto p
	}
o:
	if N == 255 {
		goto s
	}
	S = N
t:
	if S&255 != 0 {
		goto u
	}
	A = *(*int32)(unsafe.Add(a, uint32(l4)))
	T = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741824 <= T {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = T + 1
v:
	aZ = *(*int32)(unsafe.Add(a, uint32(l3)))
	Fn579(m, b+40, k, aZ, A)
	a = m.M
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+40))
	if bJ != 1 {
		goto w
	}
	aD = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aG
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+44)) = aG
	bK = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = bK
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = aF
	bL = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = bL
	*(*int64)(unsafe.Add(a, uint32(b)+60)) = aE
	bM = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = bM
	*(*int64)(unsafe.Add(a, uint32(b)+68)) = aD
	bN = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = bN
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = a0
	goto a
f:
	au = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < au {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = au + 1
x:
	bB = *(*int32)(unsafe.Add(a, uint32(l5)+28))
	*(*int32)(unsafe.Add(a, uint32(l5)+28)) = e
	J = *(*int32)(unsafe.Add(a, uint32(j)+56))
	av = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < av {
		aw = J
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = av + 1
	bC = *(*int32)(unsafe.Add(a, uint32(j)+56))
	aw = bC
y:
	bD = *(*int32)(unsafe.Add(a, uint32(l5)+24))
	*(*int32)(unsafe.Add(a, uint32(l5)+24)) = aw
	bE = *(*int32)(unsafe.Add(a, uint32(j)+68))
	Fn1891(m, b+40, bE+8, l4, l5)
	a = m.M
	bF = *(*int32)(unsafe.Add(a, uint32(b)+40))
	switch bF + 1 {
	case 0:
		goto z
	case 1:
		goto A
	default:
	}
	cq = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cu
g:
	x = *(*int32)(unsafe.Add(a, uint32(l5)+24))
	*(*int32)(unsafe.Add(a, uint32(l5)+24)) = bD
	if x == 0 {
		goto b
	}
	ax = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ax {
		goto b
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = ay
	if ay != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
b:
	y = *(*int32)(unsafe.Add(a, uint32(l5)+28))
	*(*int32)(unsafe.Add(a, uint32(l5)+28)) = bB
	if y == 0 {
		goto c
	}
	az = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < az {
		goto c
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aA
	if aA != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
c:
	aB = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aB {
		goto a
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aC
	if aC != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto a
d:
	as = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < as {
		goto h
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = at
	if at != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
h:
	Fn659(m, b+88)
	a = m.M
	goto f
B:
	bA = m.G1
	Fn167(m, bA+525588)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
C:
	Fn194(m, 8, 48)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
D:
	Fn2748(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
E:
	I = m.G1
	by = m.G0
	i = by - 32
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(i))) = I + 461977
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = I + 495508
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = b + 175
	aq = m.G2
	aN = 32
	ar = 8
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = base.I64_extend_i32_u(aq+28)<<(uint(aN)%64) | base.I64_extend_i32_u(i+ar)
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = base.I64_extend_i32_u(aq+ar)<<(uint(aN)%64) | base.I64_extend_i32_u(i)
	bz = m.G1
	Fn217(m, bz+3518, i+16, I+594668)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
F:
	H = m.G1
	bw = m.G0
	h = bw - 32
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(h))) = H + 461977
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = H + 495508
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = b + 175
	ao = m.G2
	aM = 32
	ap = 8
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = base.I64_extend_i32_u(ao+28)<<(uint(aM)%64) | base.I64_extend_i32_u(h+ap)
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = base.I64_extend_i32_u(ao+ap)<<(uint(aM)%64) | base.I64_extend_i32_u(h)
	bx = m.G1
	Fn217(m, bx+3518, h+16, H+594668)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
G:
	Fn194(m, 8, 48)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
H:
	Fn2748(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
I:
	bu = m.G1
	bv = m.G1
	Fn217(m, bv+206209, 145, bu+518612)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
J:
	Fn193(m, t)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
w:
	w = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if w == 0 {
		goto B
	}
	am = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < am {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = am + 1
K:
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = k
	br = m.G15
	an = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < an {
		goto L
	}
	bs = m.G15
	*(*int32)(unsafe.Add(a, uint32(bs))) = an + 1
L:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = w
	bt = m.G15
	*(*int32)(unsafe.Add(a, uint32(w)+20)) = bt
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto a
u:
	aj = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	ak = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = 4294967296
	bj = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bj + 518148
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = b + 88
	bk = Fn439(m, b+40, ak, aj)
	a = m.M
	if bk != 0 {
		goto F
	}
	bl = *(*int32)(unsafe.Add(a, uint32(b)+96))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bl
	cm = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = cm
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = 4294967296
	bm = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bm + 518148
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = b + 88
	bn = Fn439(m, b+40, ak, aj)
	a = m.M
	if bn != 0 {
		goto E
	}
	bo = *(*int32)(unsafe.Add(a, uint32(b)+96))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bo
	cn = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cn
	E = *(*int32)(unsafe.Add(a, uint32(l4)))
	g = m.Env.Malloc(m, int32(72))
	a = m.M
	if g == 0 {
		goto D
	}
	al = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < al {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = al + 1
M:
	r = m.Env.Malloc(m, int32(48))
	a = m.M
	if r == 0 {
		goto C
	}
	F = 0
	*(*int32)(unsafe.Add(a, uint32(r))) = F
	co = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(r)+4)) = co
	bp = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = bp
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = -2147483648
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(g))) = -1
	cp = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(g)+20)) = cp
	bq = *(*int32)(unsafe.Add(a, uint32(b)+168))
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = bq
	G = 1
	*(*int32)(unsafe.Add(a, uint32(g)+64)) = G
	*(*int32)(unsafe.Add(a, uint32(g)+60)) = r
	*(*int32)(unsafe.Add(a, uint32(g)+56)) = 3
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = F
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = G
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(l0))) = F
	goto a
r:
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(j)+75)))
	if a1 != 0 {
		goto N
	}
	e = m.Env.PyDict_Copy(m, k)
	a = m.M
	if e != 0 {
		goto O
	}
	t = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if t == 0 {
		goto P
	}
	a2 = m.G1
	a3 = *(*int32)(unsafe.Add(a, uint32(t)+4))
	a4 = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[10])))
	if a4 == 2 {
		goto Q
	}
	Fn187(m, b+175)
	a = m.M
Q:
	a5 = m.G1
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[11])))
	if a3 == a6 {
		goto J
	}
	u = b + 128
	U = 0
	a7 = m.G0
	V = 48
	c = a7 - V
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = t
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(U)
	*(*uint8)(unsafe.Add(a, uint32(c)+36)) = uint8(U)
	a8 = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+47)) = uint8(a8)
	Fn3039(m, c+36, c+47)
	a = m.M
	bO = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(u)+24)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(u)+16)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(u))) = bR
	m.G0 = c + V
R:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	bT = *(*int64)(unsafe.Add(a, uint32(s)))
	*(*int64)(unsafe.Add(a, uint32(b)+44)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(s)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(s)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+60)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(s)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+68)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = b0
	bb = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = bb
	goto a
s:
	S = aU
	goto t
O:
	o = *(*int32)(unsafe.Add(a, uint32(l3)))
	Y = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < Y {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = Y + 1
S:
	Z = m.Env.PyDict_DelItem(m, e, o)
	a = m.M
	if -1 < Z {
		goto T
	}
	Fn286(m, b+40)
	a = m.M
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+40))
	if b1 != 1 {
		goto U
	}
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = b5
V:
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = b9
T:
	aa = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aa {
		goto i
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ab
	if ab != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
i:
	if -1 < Z {
		goto f
	}
	ca = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cd
	bc = m.G17
	v = b + 88
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(v)+28)))
	if bd == 3 {
		goto W
	}
	be = Fn615(m, v)
	a = m.M
	ac = be
X:
	bh = *(*int32)(unsafe.Add(a, uint32(ac)))
	f = *(*int32)(unsafe.Add(a, uint32(bh)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ad {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = ad + 1
Y:
	l = *(*int32)(unsafe.Add(a, uint32(bc)))
	q = *(*int32)(unsafe.Add(a, uint32(l)))
	if q < 1073741824 {
		goto Z
	}
	if f != l {
		goto e
	}
	goto d
P:
	Fn189(m, b+128)
	a = m.M
	goto R
N:
	a9 = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[12])))
	if ba <= 0 {
		goto I
	}
	B = *(*int32)(unsafe.Add(a, uint32(j)+56))
	W = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < W {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = W + 1
aa:
	C = *(*int32)(unsafe.Add(a, uint32(l4)))
	d = m.Env.Malloc(m, int32(72))
	a = m.M
	if d == 0 {
		goto H
	}
	X = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < X {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = X + 1
ab:
	n = m.Env.Malloc(m, int32(48))
	a = m.M
	if n == 0 {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = z
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = Q
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = B
	D = 1
	*(*int32)(unsafe.Add(a, uint32(n))) = D
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(d))) = -1
	bS = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = bS
	p = m.G1
	aH = *(*int64)(unsafe.Add(a, uint32(p)+uint32(_consts[105])))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(p)+uint32(_consts[106])))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(p)+uint32(_consts[107])))
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(p)+uint32(_consts[108])))
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(p)+uint32(_consts[109])))
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aL
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = D
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = n
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = 3
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = D
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	goto a
U:
	Fn189(m, b+88)
	a = m.M
	goto V
j:
	ae = m.G1
	Fn296(m, ae+211340, 40, ae+525932)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
W:
	bf = *(*int32)(unsafe.Add(a, uint32(v)+16))
	if bf != 1 {
		goto j
	}
	bg = *(*int32)(unsafe.Add(a, uint32(v)+20))
	if bg != 0 {
		goto j
	}
	ac = b + 112
	goto X
e:
	af = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < af {
		goto k
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ag
	if ag != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
k:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	ce = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+44)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+60)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+68)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = cl
	bi = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = bi
	ah = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ah {
		goto a
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ai
	if ai != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto a
Z:
	*(*int32)(unsafe.Add(a, uint32(l))) = q + 1
	if q == 1073741823 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = q
	if q != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	if f == l {
		goto d
	}
	goto e
l:
	if f == l {
		goto d
	}
	goto e
A:
	bH = *(*int32)(unsafe.Add(a, uint32(b)+52))
	K = *(*int32)(unsafe.Add(a, uint32(b)+48))
	bI = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bI
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = K + bH*72
	Fn2448(m, l0+4, b+88)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	goto g
z:
	bG = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Fn2447(m, l0, l2, l3, bG)
	a = m.M
	goto g
}
func Fn3238(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var a8, b, w, x, a9, S, ba, bb, T, U, bc, bd, be, bf, bg, y int32
	var V, bh, W, bi, bj, bk, bl, bm, bn, bo, bp, bq, d, X, br, f int32
	var g, h, bs, i, Y, z, Z, A, e, B, aa, ab, C, ac, D, ad int32
	var E, ae, j, F, G, H, I, J, af, K, ag, L, ah, ai, bt, bu int32
	var aj, k, bv, l, ak, bw, bx, n, al, by, bz, am, an, bA, N, bB int32
	var bC, o, ao, bD, bE, ap, p, bF, q, aq, r, ar, bG, bH, as, bI int32
	var bJ, bK, bL, bM, at, au, bN, av, aw, s, ax, bO, bP, ay, bQ, bR int32
	var bS, bT, az, t, aA, O, aB, bU, bV, bW, bX, aC, aD, bY, bZ, aE int32
	var aF, b0, P, b1, b2, b3, b4, b5, b6, b7, u, aG, aH, b8, c, b9 int32
	var ca, v, cb, aI, aJ, aK, aL, aM, aN, aO, aP, cc, cd, ce, cf, cg int32
	var ch, aQ, aR, aS, Q, aT, aU, aV, aW, aX, aY, aZ, a0 int32
	var a1, a2, a3, a4, a5, a6, a7, ci, cj, ck, cl, cm, cn, co, cp, cq int64
	var cr, cs, ct, cu, cv, cw, cx, cy, cz, R, cA, cB, cC int64
	_ = b0
	a8 = m.G0
	b = a8 - 1840
	m.G0 = b
	if l2 != 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
a:
	m.G0 = b + 1840
	return
m:
	w = l2 << 4
	x = l1
n:
	if w == 0 {
		goto o
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(x+8)))
	if a9 != 0 {
		w = w + -16
		x = x + 16
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto a
o:
	if l2 != 1 {
		goto p
	}
	S = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if S != 1 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = -2147483648
	ba = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(ba))))
	*(*uint8)(unsafe.Add(a, uint32(l0)+4)) = uint8(bb)
	goto a
b:
	aA = 0
	base.MemoryFill(m, b+800, aA, int32(256))
	O = aA
r:
	aB = l1 + O
	bU = *(*int32)(unsafe.Add(a, uint32(aB+8)))
	if bU != 1 {
		goto f
	}
	bV = *(*int32)(unsafe.Add(a, uint32(aB+4)))
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(bV))))
	bX = 1
	*(*uint8)(unsafe.Add(a, uint32(b+800+bW))) = uint8(bX)
	aC = O + 16
	if aj != aC {
		O = aC
		goto r
	}
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(b)+800)))
	base.MemoryCopy(m, b+440, b+801, int32(255))
	if aD == 2 {
		goto f
	}
	base.MemoryCopy(m, l0+5, b+440, int32(255))
	*(*uint8)(unsafe.Add(a, uint32(l0)+4)) = uint8(aD)
	*(*int32)(unsafe.Add(a, uint32(l0))) = -2147483643
	goto a
s:
	Fn2748(m, d, 1)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	bt = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+480)) = uint16(bt)
	*(*int32)(unsafe.Add(a, uint32(b)+476)) = 33685760
	bu = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+472)) = uint8(bu)
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = 4294967295
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = 4
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = 17179869184
	aj = l2 << 4
	k = l1
t:
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(b)+481)))
	if bv != 0 {
		goto h
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)+448))
	if uint32(l) < 128 {
		goto u
	}
	ak = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+472)) = uint8(ak)
	bw = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+481)) = uint8(bw)
	*(*int32)(unsafe.Add(a, uint32(b)+448)) = ak
	bx = *(*int32)(unsafe.Add(a, uint32(b)+444))
	n = bx
	al = l
v:
	by = *(*int32)(unsafe.Add(a, uint32(n)))
	if by == 0 {
		goto w
	}
	bz = *(*int32)(unsafe.Add(a, uint32(n+4)))
	m.Env.Free(m, bz)
	a = m.M
w:
	am = al + -1
	if am != 0 {
		n = n + 12
		al = am
		goto v
	}
i:
	*(*int64)(unsafe.Add(a, uint32(b)+460)) = -4294967296
h:
	p = k + 16
	if p != l1+aj {
		k = p
		goto t
	}
	Fn2665(m, b+800, b+440)
	a = m.M
	bF = *(*int32)(unsafe.Add(a, uint32(b)+800))
	if bF == -1 {
		goto x
	}
	cp = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = cu
	q = *(*int32)(unsafe.Add(a, uint32(b)+444))
	aq = *(*int32)(unsafe.Add(a, uint32(b)+448))
	if aq == 0 {
		goto y
	}
	r = q
	ar = aq
z:
	bG = *(*int32)(unsafe.Add(a, uint32(r)))
	if bG == 0 {
		goto A
	}
	bH = *(*int32)(unsafe.Add(a, uint32(r+4)))
	m.Env.Free(m, bH)
	a = m.M
A:
	as = ar + -1
	if as != 0 {
		r = r + 12
		ar = as
		goto z
	}
y:
	bI = *(*int32)(unsafe.Add(a, uint32(b)+440))
	if bI == 0 {
		goto B
	}
	m.Env.Free(m, q)
	a = m.M
B:
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+452))
	if bJ == 0 {
		goto C
	}
	bK = *(*int32)(unsafe.Add(a, uint32(b)+456))
	m.Env.Free(m, bK)
	a = m.M
C:
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = 4294967299
	bL = 258
	*(*uint16)(unsafe.Add(a, uint32(b)+408)) = uint16(bL)
	Fn3292(m, b+800, b+400, l1, l2)
	a = m.M
	bM = *(*int32)(unsafe.Add(a, uint32(b)+800))
	if bM == 1 {
		goto D
	}
	at = b + 440
	au = b + 800 | 4
	base.MemoryCopy(m, at, au, int32(356))
	Fn2711(m, b+1488, 2, at)
	a = m.M
	Fn3251(m, au)
	a = m.M
	bN = *(*int32)(unsafe.Add(a, uint32(b)+1488))
	if bN == 0 {
		goto E
	}
D:
	Fn3293(m, b+1160)
	a = m.M
	t = q
	goto b
d:
	J = I<<4 + l1 + 24
	af = G
	K = H
F:
	ag = *(*int32)(unsafe.Add(a, uint32(J)))
	if uint32(K) < uint32(ag) {
		goto G
	}
	L = ag
H:
	ah = af + -1
	if ah != 0 {
		J = J + 16
		af = ah
		K = L
		goto F
	}
	ai = L
	goto g
j:
	Y = 268435455
	z = l2 + Y
	Z = 3
	A = z & Z
	if uint32(Z) <= uint32(z&Y+-1) {
		goto I
	}
	G = A
	H = y
	I = 0
	goto d
c:
	G = (l2 + -1) & 3
	H = i
	I = 0
	goto d
q:
	bq = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	Fn3291(m, b+800, bq, S)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+864))
	X = *(*int32)(unsafe.Add(a, uint32(b)+860))
	br = *(*int32)(unsafe.Add(a, uint32(b)+856))
	if br&1 == 0 {
		goto J
	}
	g = d
	h = X
e:
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = a7
	*(*int32)(unsafe.Add(a, uint32(l0))) = -2147483645
	*(*int64)(unsafe.Add(a, uint32(b)+804)) = a7
	ci = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = ci
	*(*int64)(unsafe.Add(a, uint32(b)+812)) = a6
	cj = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = cj
	*(*int64)(unsafe.Add(a, uint32(b)+820)) = a5
	ck = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = ck
	*(*int64)(unsafe.Add(a, uint32(b)+828)) = a4
	cl = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = cl
	*(*int64)(unsafe.Add(a, uint32(b)+836)) = a3
	cm = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(l0)+36)) = cm
	*(*int64)(unsafe.Add(a, uint32(b)+844)) = a2
	cn = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(l0)+44)) = cn
	*(*int64)(unsafe.Add(a, uint32(b)+852)) = a1
	co = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(l0)+52)) = co
	bs = *(*int32)(unsafe.Add(a, uint32(b)+856))
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = bs
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = g
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = h
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = 1
	goto a
p:
	if l2 != 2 {
		goto K
	}
	T = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if T != 1 {
		i = T
		goto c
	}
	U = 1
	bc = *(*int32)(unsafe.Add(a, uint32(l1+24)))
	if bc != U {
		i = U
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = -2147483647
	bd = *(*int32)(unsafe.Add(a, uint32(l1+20)))
	be = int32(*(*uint8)(unsafe.Add(a, uint32(bd))))
	*(*uint8)(unsafe.Add(a, uint32(l0)+5)) = uint8(be)
	bf = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(bf))))
	*(*uint8)(unsafe.Add(a, uint32(l0)+4)) = uint8(bg)
	goto a
K:
	y = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if l2 != 3 {
		goto j
	}
	V = 1
	if y != V {
		goto j
	}
	bh = *(*int32)(unsafe.Add(a, uint32(l1+24)))
	if bh != 1 {
		i = V
		goto c
	}
	W = 1
	bi = *(*int32)(unsafe.Add(a, uint32(l1+40)))
	if bi != W {
		i = W
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = -2147483646
	bj = *(*int32)(unsafe.Add(a, uint32(l1+36)))
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(bj))))
	*(*uint8)(unsafe.Add(a, uint32(l0+6))) = uint8(bk)
	bl = *(*int32)(unsafe.Add(a, uint32(l1+20)))
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(bl))))
	bn = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(bn))))
	bp = bm<<8 | bo
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(bp)
	goto a
J:
	if d == 0 {
		g = 0
		h = 1
		goto e
	}
	f = m.Env.Malloc(m, d)
	a = m.M
	if f == 0 {
		goto s
	}
	if d == 0 {
		g = d
		h = f
		goto e
	}
	base.MemoryCopy(m, f, X, d)
	g = d
	h = f
	goto e
I:
	e = l1 + 72
	B = y
	aa = 0
L:
	ab = *(*int32)(unsafe.Add(a, uint32(e+-48)))
	if uint32(B) < uint32(ab) {
		goto M
	}
	C = ab
N:
	ac = *(*int32)(unsafe.Add(a, uint32(e+-32)))
	if uint32(C) < uint32(ac) {
		goto O
	}
	D = ac
P:
	ad = *(*int32)(unsafe.Add(a, uint32(e+-16)))
	if uint32(D) < uint32(ad) {
		goto Q
	}
	E = ad
R:
	ae = *(*int32)(unsafe.Add(a, uint32(e)))
	if uint32(E) < uint32(ae) {
		goto S
	}
	j = ae
T:
	F = aa + 4
	if z&268435452 != F {
		e = e + 64
		B = j
		aa = F
		goto L
	}
	if A == 0 {
		ai = j
		goto g
	}
	G = A
	H = j
	I = F
	goto d
M:
	C = B
	goto N
O:
	D = C
	goto P
Q:
	E = D
	goto R
S:
	j = E
	goto T
G:
	L = K
	goto H
u:
	an = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if an != 0 {
		bA = *(*int32)(unsafe.Add(a, uint32(k)+4))
		Fn2652(m, b+440, bA, an)
		a = m.M
		goto h
	}
	N = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+472)) = uint8(N)
	bB = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+481)) = uint8(bB)
	*(*int32)(unsafe.Add(a, uint32(b)+448)) = N
	if l == N {
		goto i
	}
	bC = *(*int32)(unsafe.Add(a, uint32(b)+444))
	o = bC
	ao = l
U:
	bD = *(*int32)(unsafe.Add(a, uint32(o)))
	if bD == 0 {
		goto V
	}
	bE = *(*int32)(unsafe.Add(a, uint32(o+4)))
	m.Env.Free(m, bE)
	a = m.M
V:
	ap = ao + -1
	if ap != 0 {
		o = o + 12
		ao = ap
		goto U
	}
	goto i
E:
	base.MemoryCopy(m, b+52, b+1488|4, int32(348))
	cv = *(*int64)(unsafe.Add(a, uint32(b)+1164))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(b)+1172))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(b)+1180))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(b)+1188))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(b)+1196))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cz
	bT = *(*int32)(unsafe.Add(a, uint32(b)+1204))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bT
	az = *(*int32)(unsafe.Add(a, uint32(b)+1160))
	if az == -1 {
		t = q
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = az
	base.MemoryCopy(m, l0+4, b+8, int32(392))
	*(*int32)(unsafe.Add(a, uint32(l0)+396)) = ai
	goto a
x:
	av = *(*int32)(unsafe.Add(a, uint32(b)+444))
	aw = *(*int32)(unsafe.Add(a, uint32(b)+448))
	if aw == 0 {
		goto W
	}
	s = av
	ax = aw
X:
	bO = *(*int32)(unsafe.Add(a, uint32(s)))
	if bO == 0 {
		goto Y
	}
	bP = *(*int32)(unsafe.Add(a, uint32(s+4)))
	m.Env.Free(m, bP)
	a = m.M
Y:
	ay = ax + -1
	if ay != 0 {
		s = s + 12
		ax = ay
		goto X
	}
W:
	bQ = *(*int32)(unsafe.Add(a, uint32(b)+440))
	if bQ == 0 {
		goto Z
	}
	m.Env.Free(m, av)
	a = m.M
Z:
	bR = *(*int32)(unsafe.Add(a, uint32(b)+452))
	if bR == 0 {
		t = p
		goto b
	}
	bS = *(*int32)(unsafe.Add(a, uint32(b)+456))
	m.Env.Free(m, bS)
	a = m.M
	t = p
	goto b
f:
	R = 4294967299
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+404)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+428)) = R
	bY = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+437)) = uint8(bY)
	bZ = 256
	*(*uint16)(unsafe.Add(a, uint32(b)+424)) = uint16(bZ)
	aE = 2
	*(*int32)(unsafe.Add(a, uint32(b)+400)) = aE
	aF = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+412)) = uint8(aF)
	b0 = base.B2i32(uint32(l2) < 501)
	if uint32(l2) < 501 {
		goto aa
	}
	P = aF
ab:
	*(*uint8)(unsafe.Add(a, uint32(b)+436)) = uint8(P)
	Fn3292(m, b+800, b+428, l1, l2)
	a = m.M
	b1 = *(*int32)(unsafe.Add(a, uint32(b)+800))
	if b1 != 1 {
		goto ac
	}
	b2 = int32(*(*uint16)(unsafe.Add(a, uint32(b)+822)))
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+821)))
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+820)))
	b5 = *(*int32)(unsafe.Add(a, uint32(b)+816))
	b6 = *(*int32)(unsafe.Add(a, uint32(b)+812))
	b7 = *(*int32)(unsafe.Add(a, uint32(b)+808))
	aQ = b5
	aR = b6
	aS = b4
	Q = b3
	aT = b7
	aU = b2
ad:
	if aT != -1 {
		goto ae
	}
	aV = 255
	if Q&aV != aV {
		aW = aQ
		aX = aR
		aY = aS
		aZ = Q
		a0 = aU
		goto k
	}
ae:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto a
aa:
	P = aE
	goto ab
k:
	*(*uint16)(unsafe.Add(a, uint32(l0)+14)) = uint16(a0)
	*(*uint8)(unsafe.Add(a, uint32(l0)+13)) = uint8(aZ)
	*(*uint8)(unsafe.Add(a, uint32(l0)+12)) = uint8(aY)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aW
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aX
	*(*int32)(unsafe.Add(a, uint32(l0))) = -2147483642
	goto a
ac:
	u = b + 800 | 4
	base.MemoryCopy(m, b+440, u, int32(356))
	if uint32(l2) < 501 {
		goto af
	}
	Fn2718(m, b+1160, u)
	a = m.M
	aG = *(*int32)(unsafe.Add(a, uint32(b)+1160))
	if aG != -1 {
		goto ag
	}
	aK = b + 1180
	aL = b + 1182
	aM = b + 1181
	aN = b + 1176
	aO = b + 1172
	aP = b + 1168
ah:
	cc = int32(*(*uint16)(unsafe.Add(a, uint32(aL))))
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(aM))))
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(aK))))
	cf = *(*int32)(unsafe.Add(a, uint32(aN)))
	cg = *(*int32)(unsafe.Add(a, uint32(aO)))
	ch = *(*int32)(unsafe.Add(a, uint32(aP)))
	Fn3251(m, u)
	a = m.M
	aQ = cf
	aR = cg
	aS = ce
	Q = cd
	aT = ch
	aU = cc
	goto ad
l:
	Fn3251(m, u)
	a = m.M
	aW = aI
	aX = aJ
	aY = P
	aZ = 0
	a0 = t
	goto k
ai:
	Fn2748(m, 356, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aj:
	Fn2748(m, 336, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ak:
	v = m.Env.Malloc(m, int32(356))
	a = m.M
	if v == 0 {
		goto ai
	}
	*(*int64)(unsafe.Add(a, uint32(v))) = 4294967297
	base.MemoryCopy(m, v+8, b+1488|4, int32(348))
	cb = m.G1
	aI = cb + 527140
	aJ = v
	goto l
ag:
	c = m.Env.Malloc(m, int32(336))
	a = m.M
	if c == 0 {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aG
	*(*int64)(unsafe.Add(a, uint32(c))) = 4294967297
	cA = *(*int64)(unsafe.Add(a, uint32(b)+1164))
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(b)+1172))
	*(*int64)(unsafe.Add(a, uint32(c)+20)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(b)+1180))
	*(*int64)(unsafe.Add(a, uint32(c)+28)) = cC
	b9 = *(*int32)(unsafe.Add(a, uint32(b)+1188))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = b9
	base.MemoryCopy(m, c+40, b+1192, int32(296))
	ca = m.G1
	aI = ca + 527036
	aJ = c
	goto l
af:
	aH = 0
	Fn2711(m, b+1488, aH, b+440)
	a = m.M
	b8 = *(*int32)(unsafe.Add(a, uint32(b)+1488))
	if b8 == aH {
		goto ak
	}
	aK = b + 1508
	aL = b + 1510
	aM = b + 1509
	aN = b + 1504
	aO = b + 1500
	aP = b + 1496
	goto ah
}
