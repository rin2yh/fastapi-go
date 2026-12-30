//go:build !arm64 && !amd64

package p33

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/p/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/p/p32"
	"unsafe"
)

func Fn388(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var aS, b, A, aT, aU, aV, J, aW, aX, c, p, aY, aZ, a0, a1, a2 int32
	var q, K, a3, L, e, a4, r, a5, a6, a7, N, a8, O, s, a9, P int32
	var ba, Q, R, B, bb, bc, bd, be, bf, C, S, D, o, bg, bh, bi int32
	var k, t, i, u, v, T, E, U, bj, F, bk, bl, d, V, g, W int32
	var G, bm, bn, bo, X, bp, h, w, bq, br, bs, bt, bu, x, Y, bv int32
	var Z, f, bw, bx, aa, ab, ac, ad, ae, af, by, ag, bz, bA, bB, bC int32
	var ah, bD, bE, bF, j, ai, aj, ak, al, am, an, bG, bH, bI, ao, ap int32
	var aq, ar, bJ, H, as, at, bK, bL, bM, bN, bO, bP, au, av, aw, ax int32
	var ay, y, z, az, aA, aB, aC, aD, aE, aF, aG, bQ, bR, bS, aH, bT int32
	var bU, aI, bV, l, bW, I, aJ, aK, aL, aM, aN, aO, aP, bX, n, bY int32
	var aQ, aR int32
	var bZ, b0, b1, b2, b3, b4, b5, b6, b7, b8, b9, ca, cb, cc, cd, ce int64
	var cf, cg, ch, ci, cj, ck, cl, cm, cn, co, cp, cq, cr, cs, ct, cu int64
	var cv, cw, cx, cy, cz, cA, cB, cC, cD, cE, cF, cG, cH, cI, cJ, cK int64
	aS = m.G0
	b = aS - 272
	m.G0 = b
	A = m.G1
	bZ = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+228)) = bZ
	aT = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[1])))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = b + 271
	if aT != 2 {
		goto x
	}
	J = A + 503660
y:
	aW = *(*int32)(unsafe.Add(a, uint32(l1)))
	aX = *(*int32)(unsafe.Add(a, uint32(J)))
	c = m.Env.PyObject_GetAttr(m, aW, aX)
	a = m.M
	if c != 0 {
		goto z
	}
	p = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if p == 0 {
		goto A
	}
	aY = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(p)+4))
	a0 = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[2])))
	if a0 == 2 {
		goto B
	}
	Fn187(m, b+271)
	a = m.M
B:
	a1 = m.G1
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[3])))
	if aZ == a2 {
		goto C
	}
	q = b + 8
	K = 0
	a3 = m.G0
	L = 48
	e = a3 - L
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = p
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+8)) = uint8(K)
	*(*uint8)(unsafe.Add(a, uint32(e)+36)) = uint8(K)
	a4 = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+47)) = uint8(a4)
	Fn3039(m, e+36, e+47)
	a = m.M
	b0 = *(*int64)(unsafe.Add(a, uint32(e)+32))
	*(*int64)(unsafe.Add(a, uint32(q)+24)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(e)+24))
	*(*int64)(unsafe.Add(a, uint32(q)+16)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(q))) = b3
	m.G0 = e + L
D:
	r = b + 8
	b4 = *(*int64)(unsafe.Add(a, uint32(r)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(r)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(r)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(r)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = b7
e:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
a:
	m.G0 = b + 272
	return
x:
	aU = m.G1
	aV = Fn272(m, aU+503656, b+224)
	a = m.M
	J = aV
	goto y
i:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto a
E:
	cH = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cK
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	aQ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aQ {
		goto a
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aR
	if aR != 0 {
		goto a
	}
	goto i
f:
	aP = m.G1
	bX = m.G0
	n = bX - 32
	m.G0 = n
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = 81
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = aP + 50908
	bY = 1
	*(*uint16)(unsafe.Add(a, uint32(n)+28)) = uint16(bY)
	*(*int32)(unsafe.Add(a, uint32(n)+24)) = aP + 495620
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = n + 12
	Fn2772(m, n+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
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
d:
	I = *(*int32)(unsafe.Add(a, uint32(b)+44))
	aJ = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aJ {
		goto j
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = aK
	if aK != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
j:
	aL = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aL {
		goto c
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aM
	if aM != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto c
F:
	Fn193(m, w)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
G:
	aI = m.G1
	bV = m.G0
	l = bV - 32
	m.G0 = l
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = 81
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = aI + 50868
	bW = 1
	*(*uint16)(unsafe.Add(a, uint32(l)+28)) = uint16(bW)
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = aI + 495604
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = l + 12
	Fn2772(m, l+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
H:
	bU = m.G1
	Fn167(m, bU+525588)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
I:
	Fn2748(m, 8, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
C:
	Fn193(m, p)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
J:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = 6
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 11
	B = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = B + 54803
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = B + 54814
	bb = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[4])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = b + 192
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = b + 44
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = b + 271
	if bb != 2 {
		goto K
	}
	bc = m.G1
	C = bc + 604724
L:
	S = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < S {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = S + 1
M:
	D = *(*int32)(unsafe.Add(a, uint32(c)+8))
	o = m.Env.PyDict_New(m)
	a = m.M
	if o == 0 {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = o
	bg = m.G1
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(bg)+uint32(_consts[5]))))
	if bh == 3 {
		goto N
	}
	Fn406(m)
	a = m.M
N:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = c
	bi = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if D != bi {
		goto f
	}
	k = b + 84
	t = b + 160
	i = b + 120
	u = b + 232
	v = b + 124
	T = l1
	E = c
	U = C
k:
	bj = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if bj == -1 {
		goto G
	}
	F = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = F
	bk = m.Env.PyDict_Next(m, E, b+48, b+112, b+224)
	a = m.M
	if bk == F {
		goto O
	}
	bl = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bl + -1
	d = *(*int32)(unsafe.Add(a, uint32(b)+112))
	V = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < V {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = V + 1
P:
	g = *(*int32)(unsafe.Add(a, uint32(b)+224))
	W = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < W {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = W + 1
Q:
	G = m.G1
	b8 = *(*int64)(unsafe.Add(a, uint32(G)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+228)) = b8
	bm = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = b + 271
	if bm != 2 {
		goto R
	}
	X = G + 499336
S:
	bp = *(*int32)(unsafe.Add(a, uint32(X)))
	h = m.Env.PyObject_GetAttr(m, g, bp)
	a = m.M
	if h != 0 {
		goto T
	}
	w = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if w == 0 {
		goto U
	}
	bq = m.G1
	br = *(*int32)(unsafe.Add(a, uint32(w)+4))
	bs = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[2])))
	if bs == 2 {
		goto V
	}
	Fn187(m, b+271)
	a = m.M
V:
	bt = m.G1
	bu = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[3])))
	if br == bu {
		goto F
	}
	x = b + 160
	Y = 0
	bv = m.G0
	Z = 48
	f = bv - Z
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = w
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+8)) = uint8(Y)
	*(*uint8)(unsafe.Add(a, uint32(f)+36)) = uint8(Y)
	bw = 1
	*(*uint8)(unsafe.Add(a, uint32(f)+47)) = uint8(bw)
	Fn3039(m, f+36, f+47)
	a = m.M
	b9 = *(*int64)(unsafe.Add(a, uint32(f)+32))
	*(*int64)(unsafe.Add(a, uint32(x)+24)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(f)+24))
	*(*int64)(unsafe.Add(a, uint32(x)+16)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(f)+16))
	*(*int64)(unsafe.Add(a, uint32(x)+8)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(x))) = cc
	m.G0 = f + Z
W:
	cd = *(*int64)(unsafe.Add(a, uint32(t)+24))
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(t)+16))
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(t)+8))
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(t)))
	*(*int64)(unsafe.Add(a, uint32(i))) = cg
g:
	ak = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ak {
		goto l
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = al
	if al != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
l:
	am = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < am {
		goto m
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = an
	if an != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
m:
	cq = *(*int64)(unsafe.Add(a, uint32(v)))
	*(*int64)(unsafe.Add(a, uint32(k))) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(v)+8))
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(v)+16))
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = cs
	bG = *(*int32)(unsafe.Add(a, uint32(v)+24))
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = bG
	bH = *(*int32)(unsafe.Add(a, uint32(b)+120))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = bH
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	bI = *(*int32)(unsafe.Add(a, uint32(k)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = bI
	ct = *(*int64)(unsafe.Add(a, uint32(k)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(k)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = cv
	goto d
z:
	a5 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(a5)+87)))
	if a6&32 != 0 {
		goto J
	}
	a7 = m.G14
	N = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741824 <= N {
		goto X
	}
	a8 = m.G14
	*(*int32)(unsafe.Add(a, uint32(a8))) = N + 1
X:
	O = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < O {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = O + 1
Y:
	s = m.Env.Malloc(m, int32(8))
	a = m.M
	if s == 0 {
		goto I
	}
	a9 = m.G14
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = a9
	*(*int32)(unsafe.Add(a, uint32(s))) = c
	P = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(P)
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = s
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(P)
	ba = m.G1
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = ba + 526564
	Q = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Q {
		goto e
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = R
	if R != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto e
A:
	Fn189(m, b+8)
	a = m.M
	goto D
K:
	bd = m.G1
	Fn453(m, b+224, bd+604720, b+112)
	a = m.M
	be = *(*int32)(unsafe.Add(a, uint32(b)+224))
	if be != 0 {
		goto E
	}
	bf = *(*int32)(unsafe.Add(a, uint32(b)+228))
	C = bf
	goto L
b:
	aD = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aD {
		goto n
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aE
	if aE != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
n:
	aF = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aF {
		goto o
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aG
	if aG != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
o:
	bQ = *(*int32)(unsafe.Add(a, uint32(b)+64))
	bR = *(*int32)(unsafe.Add(a, uint32(b)+60))
	bS = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aH = *(*int32)(unsafe.Add(a, uint32(b)+44))
	bT = *(*int32)(unsafe.Add(a, uint32(aH)+8))
	if bS == bT {
		T = bQ
		E = aH
		U = bR
		goto k
	}
	goto f
Z:
	y = *(*int32)(unsafe.Add(a, uint32(l2)+164))
	z = *(*int32)(unsafe.Add(a, uint32(l2)+160))
	cG = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l2)+160)) = cG
	if z == 0 {
		goto h
	}
	az = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < az {
		goto h
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aA
	if aA != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
h:
	if y == 0 {
		goto b
	}
	aB = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aB {
		goto b
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aC
	if aC != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	goto b
p:
	av = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < av {
		goto q
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aw
	if aw != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
q:
	ax = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ax {
		goto d
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ay
	if ay != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto d
aa:
	bK = *(*int32)(unsafe.Add(a, uint32(b)+228))
	if bK != 1 {
		goto b
	}
	bL = *(*int32)(unsafe.Add(a, uint32(b)+232))
	cA = *(*int64)(unsafe.Add(a, uint32(l2)+160))
	bM = *(*int32)(unsafe.Add(a, uint32(b)+236))
	*(*int32)(unsafe.Add(a, uint32(l2)+164)) = bM
	*(*int32)(unsafe.Add(a, uint32(l2)+160)) = bL
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = l2
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cA
	bN = m.G2
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bN + 44
	bO = m.G1
	bP = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[8])))
	au = bP + 8
	Fn456(m, b+224, b+40, b+68, au, b+192, au, l2)
	a = m.M
	cB = *(*int64)(unsafe.Add(a, uint32(b)+224))
	if cB != 1 {
		goto Z
	}
	cC = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cF
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	Fn367(m, b+112)
	a = m.M
	goto p
O:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 2
	Fn455(m, b+72)
	a = m.M
	H = *(*int32)(unsafe.Add(a, uint32(b)+44))
	as = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < as {
		goto r
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = at
	if at != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
r:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = o
	goto c
R:
	bn = m.G1
	bo = Fn272(m, bn+499332, b+224)
	a = m.M
	X = bo
	goto S
ab:
	ao = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ao {
		goto s
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ap
	if ap != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
s:
	aq = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aq {
		goto t
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ar
	if ar != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
t:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = j
	Fn454(m, b+224, b+68, l2)
	a = m.M
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+224))
	if bJ != 1 {
		goto aa
	}
	cw = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cz
	goto p
T:
	bx = *(*int32)(unsafe.Add(a, uint32(U)))
	if h == bx {
		goto ac
	}
	aa = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aa {
		goto u
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ab
	if ab != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
u:
	ac = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ac {
		goto v
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ad
	if ad != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
v:
	ae = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ae {
		goto w
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = af
	if af != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
w:
	by = *(*int32)(unsafe.Add(a, uint32(b)+52))
	ag = *(*int32)(unsafe.Add(a, uint32(b)+44))
	bz = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	if by == bz {
		E = ag
		goto k
	}
	goto f
U:
	Fn189(m, b+160)
	a = m.M
	goto W
ac:
	bA = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(bA)+87)))
	if bB&16 != 0 {
		goto ad
	}
	bC = m.G6
	ah = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < ah {
		goto ae
	}
	bD = m.G6
	*(*int32)(unsafe.Add(a, uint32(bD))) = ah + 1
ae:
	bE = m.G6
	Fn274(m, i, d, bE)
	a = m.M
af:
	ai = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ai {
		goto g
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aj
	if aj != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto g
ad:
	bF = *(*int32)(unsafe.Add(a, uint32(T)))
	j = m.Env.PyObject_GetAttr(m, bF, d)
	a = m.M
	if j != 0 {
		goto ab
	}
	Fn286(m, b+224)
	a = m.M
	ch = *(*int64)(unsafe.Add(a, uint32(b)+224))
	if ch != 1 {
		goto ag
	}
	ci = *(*int64)(unsafe.Add(a, uint32(u)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(u)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(u)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(u)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = cl
ah:
	cm = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(i))) = cp
	goto af
ag:
	Fn189(m, b+192)
	a = m.M
	goto ah
}
func Fn931(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, b, o, p, q, r, s, t, u, h, d, i, e, v, w, f int32
	var x, y, z, A, B, C, D, E, g, F, G, H, I, J, K, L int32
	var j, k, N, O, l, P, Q, c int32
	var R int64
	n = m.G0
	b = n - 48
	m.G0 = b
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	switch o {
	default:
	case 1:
		goto b
	case 2:
		goto c
	}
	p = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	s = *(*int32)(unsafe.Add(a, uint32(r)+12))
	t = m.T0[s].(func(*base.Module, int32, int32, int32) int32)(m, q, p+474116, 4)
	a = m.M
	c = t
a:
	m.G0 = b + 48
	return c
c:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l0 + 1
	l = m.G2
	P = m.G1
	Q = Fn933(m, l1, P+64427, 14, l0+4, l+89, b+32, l+90)
	a = m.M
	c = Q
	goto a
b:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l0 + 4
	u = m.G1
	h = 1
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = *(*int32)(unsafe.Add(a, uint32(i)+12))
	v = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, u+64420, 7)
	a = m.M
	if v != 0 {
		c = h
		goto a
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if w&128 != 0 {
		goto d
	}
	f = 1
	x = m.G1
	y = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, x+75301, f)
	a = m.M
	if y != 0 {
		c = f
		goto a
	}
	z = Fn924(m, b+12, l1)
	a = m.M
	if z != 0 {
		c = f
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	C = *(*int32)(unsafe.Add(a, uint32(B)+12))
	j = C
	k = A
e:
	N = m.G1
	O = m.T0[j].(func(*base.Module, int32, int32, int32) int32)(m, k, N+209296, 1)
	a = m.M
	c = O
	goto a
d:
	D = m.G1
	E = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, D+75302, 2)
	a = m.M
	if E != 0 {
		c = h
		goto a
	}
	g = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+31)) = uint8(g)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	F = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = F + 521948
	R = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + 31
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + 16
	G = Fn924(m, b+12, b+32)
	a = m.M
	if G != 0 {
		c = g
		goto a
	}
	H = m.G1
	I = *(*int32)(unsafe.Add(a, uint32(b)+32))
	J = *(*int32)(unsafe.Add(a, uint32(b)+36))
	K = *(*int32)(unsafe.Add(a, uint32(J)+12))
	L = m.T0[K].(func(*base.Module, int32, int32, int32) int32)(m, I, H+75299, 2)
	a = m.M
	if L != 0 {
		c = g
		goto a
	}
	j = e
	k = d
	goto e
}
func Fn1001(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b, c, d, e, f, g, h, i, j, k, l, n, o, p, q int32
	var r, s, t, u, v, w, x, y, z, A, B, C, D, E, F, G int32
	var H, I, J, K, L, M, N, O, P, Q, R, S, T, U, V, W int32
	var X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am int32
	var an, ao, ap, aq, ar, as, at, au, av, aw, ax, ay, az, aA, aB, aC int32
	var aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS int32
	var aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8 int32
	var a9, ba, bb, bc, bd, be, bf, bg, bh, bi, bj, bk, bl, bm, bn, bo int32
	var bp, bq, br, bs, bt, bu, bv, bw, bx, by, bz, bA, bB, bC, bD, bE int32
	var bF, bG, bH, bI, bJ, bK, bL, bM, bN, bO, bP, bQ, bR, bS, bT, bU int32
	var bV, bW, bX, bY, bZ, b0, b1, b2, b3, b4, b5, b6, b7, b8, b9, ca int32
	var cb, cc, cd, ce, cf, cg, ch, ci, cj, ck, cl, cm, cn, co, cp, cq int32
	var cr, cs, ct, cu, cv, cw, cx, cy, cz, cA, cB, cC, cD, cE, cF, cG int32
	var cH, cI, cJ, cK, cL, cM, cN, cO, cP, cQ, cR, cS, cT, cU, cV, cW int32
	var cX, cY, cZ int32
	if l0 < 0 {
		a = l0 ^ -2147483648
	} else {
		a = 87
	}
	switch a {
	default:
		b = m.G1
		c = Fn439(m, l1, b+57195, 17)
		return c
	case 1:
		d = m.G1
		e = Fn439(m, l1, d+58494, 12)
		return e
	case 2:
		f = m.G1
		g = Fn439(m, l1, f+57212, 9)
		return g
	case 3:
		h = m.G1
		i = Fn439(m, l1, h+57550, 19)
		return i
	case 4:
		j = m.G1
		k = Fn439(m, l1, j+58037, 14)
		return k
	case 5:
		l = m.G1
		n = Fn439(m, l1, l+58051, 24)
		return n
	case 6:
		o = m.G1
		p = Fn439(m, l1, o+58075, 7)
		return p
	case 7:
		q = m.G1
		r = Fn439(m, l1, q+58082, 12)
		return r
	case 8:
		s = m.G1
		t = Fn439(m, l1, s+58094, 15)
		return t
	case 9:
		u = m.G1
		v = Fn439(m, l1, u+58109, 15)
		return v
	case 10:
		w = m.G1
		x = Fn439(m, l1, w+58124, 11)
		return x
	case 11:
		y = m.G1
		z = Fn439(m, l1, y+58135, 19)
		return z
	case 12:
		A = m.G1
		B = Fn439(m, l1, A+58506, 10)
		return B
	case 13:
		C = m.G1
		D = Fn439(m, l1, C+58516, 21)
		return D
	case 14:
		E = m.G1
		F = Fn439(m, l1, E+58537, 14)
		return F
	case 15:
		G = m.G1
		H = Fn439(m, l1, G+58551, 20)
		return H
	case 16:
		I = m.G1
		J = Fn439(m, l1, I+58571, 16)
		return J
	case 17:
		K = m.G1
		L = Fn439(m, l1, K+58587, 26)
		return L
	case 18:
		M = m.G1
		N = Fn439(m, l1, M+58613, 13)
		return N
	case 19:
		O = m.G1
		P = Fn439(m, l1, O+58626, 12)
		return P
	case 20:
		Q = m.G1
		R = Fn439(m, l1, Q+58638, 18)
		return R
	case 21:
		S = m.G1
		T = Fn439(m, l1, S+58656, 9)
		return T
	case 22:
		U = m.G1
		V = Fn439(m, l1, U+58665, 15)
		return V
	case 23:
		W = m.G1
		X = Fn439(m, l1, W+42581, 11)
		return X
	case 24:
		Y = m.G1
		Z = Fn439(m, l1, Y+58680, 13)
		return Z
	case 25:
		aa = m.G1
		ab = Fn439(m, l1, aa+474016, 9)
		return ab
	case 26:
		ac = m.G1
		ad = Fn439(m, l1, ac+58693, 8)
		return ad
	case 27:
		ae = m.G1
		af = Fn439(m, l1, ae+58701, 13)
		return af
	case 28:
		ag = m.G1
		ah = Fn439(m, l1, ag+58714, 15)
		return ah
	case 29:
		ai = m.G1
		aj = Fn439(m, l1, ai+58729, 11)
		return aj
	case 30:
		ak = m.G1
		al = Fn439(m, l1, ak+58740, 14)
		return al
	case 31:
		am = m.G1
		an = Fn439(m, l1, am+58754, 16)
		return an
	case 32:
		ao = m.G1
		ap = Fn439(m, l1, ao+58770, 15)
		return ap
	case 33:
		aq = m.G1
		ar = Fn439(m, l1, aq+58785, 23)
		return ar
	case 34:
		as = m.G1
		at = Fn439(m, l1, as+58808, 16)
		return at
	case 35:
		au = m.G1
		av = Fn439(m, l1, au+43846, 4)
		return av
	case 36:
		aw = m.G1
		ax = Fn439(m, l1, aw+58824, 9)
		return ax
	case 37:
		ay = m.G1
		az = Fn439(m, l1, ay+58833, 16)
		return az
	case 38:
		aA = m.G1
		aB = Fn439(m, l1, aA+58154, 17)
		return aB
	case 39:
		aC = m.G1
		aD = Fn439(m, l1, aC+58171, 12)
		return aD
	case 40:
		aE = m.G1
		aF = Fn439(m, l1, aE+58183, 12)
		return aF
	case 41:
		aG = m.G1
		aH = Fn439(m, l1, aG+58195, 9)
		return aH
	case 42:
		aI = m.G1
		aJ = Fn439(m, l1, aI+58204, 10)
		return aJ
	case 43:
		aK = m.G1
		aL = Fn439(m, l1, aK+58214, 10)
		return aL
	case 44:
		aM = m.G1
		aN = Fn439(m, l1, aM+58224, 8)
		return aN
	case 45:
		aO = m.G1
		aP = Fn439(m, l1, aO+58232, 21)
		return aP
	case 46:
		aQ = m.G1
		aR = Fn439(m, l1, aQ+58253, 9)
		return aR
	case 47:
		aS = m.G1
		aT = Fn439(m, l1, aS+58262, 12)
		return aT
	case 48:
		aU = m.G1
		aV = Fn439(m, l1, aU+58274, 8)
		return aV
	case 49:
		aW = m.G1
		aX = Fn439(m, l1, aW+58282, 11)
		return aX
	case 50:
		aY = m.G1
		aZ = Fn439(m, l1, aY+58293, 16)
		return aZ
	case 51:
		a0 = m.G1
		a1 = Fn439(m, l1, a0+58309, 14)
		return a1
	case 52:
		a2 = m.G1
		a3 = Fn439(m, l1, a2+58323, 10)
		return a3
	case 53:
		a4 = m.G1
		a5 = Fn439(m, l1, a4+58333, 13)
		return a5
	case 54:
		a6 = m.G1
		a7 = Fn439(m, l1, a6+58346, 10)
		return a7
	case 55:
		a8 = m.G1
		a9 = Fn439(m, l1, a8+58356, 15)
		return a9
	case 56:
		ba = m.G1
		bb = Fn439(m, l1, ba+58371, 14)
		return bb
	case 57:
		bc = m.G1
		bd = Fn439(m, l1, bc+58385, 22)
		return bd
	case 58:
		be = m.G1
		bf = Fn439(m, l1, be+58407, 11)
		return bf
	case 59:
		bg = m.G1
		bh = Fn439(m, l1, bg+58418, 15)
		return bh
	case 60:
		bi = m.G1
		bj = Fn439(m, l1, bi+58433, 12)
		return bj
	case 61:
		bk = m.G1
		bl = Fn439(m, l1, bk+58445, 13)
		return bl
	case 62:
		bm = m.G1
		bn = Fn439(m, l1, bm+58458, 22)
		return bn
	case 63:
		bo = m.G1
		bp = Fn439(m, l1, bo+58480, 14)
		return bp
	case 64:
		bq = m.G1
		br = Fn439(m, l1, bq+57221, 9)
		return br
	case 65:
		bs = m.G1
		bt = Fn439(m, l1, bs+57230, 12)
		return bt
	case 66:
		bu = m.G1
		bv = Fn439(m, l1, bu+57242, 26)
		return bv
	case 67:
		bw = m.G1
		bx = Fn439(m, l1, bw+57268, 26)
		return bx
	case 68:
		by = m.G1
		bz = Fn439(m, l1, by+57294, 9)
		return bz
	case 69:
		bA = m.G1
		bB = Fn439(m, l1, bA+57303, 11)
		return bB
	case 70:
		bC = m.G1
		bD = Fn439(m, l1, bC+57314, 9)
		return bD
	case 71:
		bE = m.G1
		bF = Fn439(m, l1, bE+57323, 12)
		return bF
	case 72:
		bG = m.G1
		bH = Fn439(m, l1, bG+57335, 13)
		return bH
	case 73:
		bI = m.G1
		bJ = Fn439(m, l1, bI+57348, 16)
		return bJ
	case 74:
		bK = m.G1
		bL = Fn439(m, l1, bK+57569, 23)
		return bL
	case 75:
		bM = m.G1
		bN = Fn439(m, l1, bM+57592, 26)
		return bN
	case 76:
		bO = m.G1
		bP = Fn439(m, l1, bO+57618, 13)
		return bP
	case 77:
		bQ = m.G1
		bR = Fn439(m, l1, bQ+57631, 15)
		return bR
	case 78:
		bS = m.G1
		bT = Fn439(m, l1, bS+57646, 14)
		return bT
	case 79:
		bU = m.G1
		bV = Fn439(m, l1, bU+57660, 14)
		return bV
	case 80:
		bW = m.G1
		bX = Fn439(m, l1, bW+57674, 15)
		return bX
	case 81:
		bY = m.G1
		bZ = Fn439(m, l1, bY+57689, 15)
		return bZ
	case 82:
		b0 = m.G1
		b1 = Fn439(m, l1, b0+57704, 18)
		return b1
	case 83:
		b2 = m.G1
		b3 = Fn439(m, l1, b2+57722, 15)
		return b3
	case 84:
		b4 = m.G1
		b5 = Fn439(m, l1, b4+57737, 14)
		return b5
	case 85:
		b6 = m.G1
		b7 = Fn439(m, l1, b6+57751, 14)
		return b7
	case 86:
		b8 = m.G1
		b9 = Fn439(m, l1, b8+57765, 13)
		return b9
	case 87:
		ca = m.G1
		cb = Fn439(m, l1, ca+57778, 17)
		return cb
	case 88:
		cc = m.G1
		cd = Fn439(m, l1, cc+57795, 19)
		return cd
	case 89:
		ce = m.G1
		cf = Fn439(m, l1, ce+57814, 14)
		return cf
	case 90:
		cg = m.G1
		ch = Fn439(m, l1, cg+57828, 16)
		return ch
	case 91:
		ci = m.G1
		cj = Fn439(m, l1, ci+57844, 27)
		return cj
	case 92:
		ck = m.G1
		cl = Fn439(m, l1, ck+57871, 29)
		return cl
	case 93:
		cm = m.G1
		cn = Fn439(m, l1, cm+57900, 30)
		return cn
	case 94:
		co = m.G1
		cp = Fn439(m, l1, co+57930, 32)
		return cp
	case 95:
		cq = m.G1
		cr = Fn439(m, l1, cq+57962, 24)
		return cr
	case 96:
		cs = m.G1
		ct = Fn439(m, l1, cs+57986, 8)
		return ct
	case 97:
		cu = m.G1
		cv = Fn439(m, l1, cu+57994, 11)
		return cv
	case 98:
		cw = m.G1
		cx = Fn439(m, l1, cw+58005, 20)
		return cx
	case 99:
		cy = m.G1
		cz = Fn439(m, l1, cy+58025, 12)
		return cz
	case 100:
		cA = m.G1
		cB = Fn439(m, l1, cA+57364, 10)
		return cB
	case 101:
		cC = m.G1
		cD = Fn439(m, l1, cC+57374, 9)
		return cD
	case 102:
		cE = m.G1
		cF = Fn439(m, l1, cE+57383, 12)
		return cF
	case 103:
		cG = m.G1
		cH = Fn439(m, l1, cG+57395, 12)
		return cH
	case 104:
		cI = m.G1
		cJ = Fn439(m, l1, cI+57407, 12)
		return cJ
	case 105:
		cK = m.G1
		cL = Fn439(m, l1, cK+57419, 15)
		return cL
	case 106:
		cM = m.G1
		cN = Fn439(m, l1, cM+57434, 18)
		return cN
	case 107:
		cO = m.G1
		cP = Fn439(m, l1, cO+57452, 18)
		return cP
	case 108:
		cQ = m.G1
		cR = Fn439(m, l1, cQ+57470, 20)
		return cR
	case 109:
		cS = m.G1
		cT = Fn439(m, l1, cS+57490, 13)
		return cT
	case 110:
		cU = m.G1
		cV = Fn439(m, l1, cU+57503, 16)
		return cV
	case 111:
		cW = m.G1
		cX = Fn439(m, l1, cW+57519, 12)
		return cX
	case 112:
		cY = m.G1
		cZ = Fn439(m, l1, cY+57531, 19)
		return cZ
	}
}
func Fn1626(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var aU, b, C, aV, aW, aX, N, f, aY, aZ, a0, D, a1, a2, a3, O int32
	var a4, E, n, a5, a6, a7, P, a8, a9, F, g, ba, bb, bc, Q, bd int32
	var c, be, R, bf, S, T, U, V, d, G, bg, bh, bi, W, bj, j int32
	var bk, X, Y, Z, aa, ab, bl, H, I, ac, ad, ae, h, bm, J, t int32
	var bn, o, bo, bp, af, ag, bq, i, br, ah, bs, bt, k, ai, bu, bv int32
	var u, bw, aj, ak, e, K, v, bx, l, by, bz, bA, bB, bC, bD, bE int32
	var al, bF, bG, bH, bI, am, an, ao, ap, aq, ar, as, bJ, w, bK, p int32
	var bL, bM, at, bN, bO, au, av, aw, x, bP, q, bQ, bR, ax, bS, bT int32
	var ay, az, y, aA, bU, r, bV, bW, aB, bX, bY, aC, aD, z, aE, bZ int32
	var s, b0, b1, aF, b2, b3, aG, aH, A, aI, b4, b5, aJ, aK, aL, b6 int32
	var L, aM, b7, b8, aN, b9, aO, aP, ca, aQ, aR, B, aS, aT int32
	var cb, cc, cd, ce, cf, cg, ch, ci, cj, ck, cl, cm, cn, co, cp, cq int64
	var cr, cs, ct, cu, cv, cw, cx, cy, cz, cA, cB, cC, cD, cE, cF, cG int64
	var cH, cI, cJ, cK, cL, cM, cN, cO, cP, cQ, cR, cS, cT, cU, cV, cW int64
	var cX, cY, cZ, c0, c1, c2, c3, c4, c5, c6, c7, c8, c9, da, db, dc int64
	var dd, de, df, dg, dh, di, dj, dk, dl, dm, dn, do, dp int64
	aU = m.G0
	b = aU - 416
	m.G0 = b
	C = m.G1
	cb = *(*int64)(unsafe.Add(a, uint32(C)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+140)) = cb
	aV = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[10])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = b + 415
	if aV != 2 {
		goto r
	}
	N = C + 510796
s:
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	aY = *(*int32)(unsafe.Add(a, uint32(N)))
	Fn962(m, b+16, f, aY)
	a = m.M
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if aZ != 1 {
		goto t
	}
	cc = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cf
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
c:
	m.G0 = b + 416
	return
r:
	aW = m.G1
	aX = Fn272(m, aW+510792, b+136)
	a = m.M
	N = aX
	goto s
t:
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = a0
	D = m.G1
	cg = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+140)) = cg
	a1 = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = b + 415
	if a1 != 2 {
		goto u
	}
	O = D + 510940
v:
	Fn969(m, b+16, f, O)
	a = m.M
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if a4 != 1 {
		goto w
	}
	ch = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ck
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
b:
	B = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if B == 0 {
		goto c
	}
	aS = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aS {
		goto c
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aT
	if aT != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	goto c
u:
	a2 = m.G1
	a3 = Fn272(m, a2+510936, b+136)
	a = m.M
	O = a3
	goto v
w:
	E = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(b)+20))
	cl = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+140)) = cl
	a5 = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = b + 415
	if a5 != 2 {
		goto x
	}
	P = E + 510812
y:
	a8 = *(*int32)(unsafe.Add(a, uint32(P)))
	Fn1704(m, b+16, f, a8)
	a = m.M
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if a9 != 1 {
		goto z
	}
	cm = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cp
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
a:
	ar = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ar {
		goto b
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = as
	if as != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto b
x:
	a6 = m.G1
	a7 = Fn272(m, a6+510808, b+136)
	a = m.M
	P = a7
	goto y
A:
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+217)))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = g
	w = m.G1
	bK = m.G0
	p = bK - 16
	m.G0 = p
	c6 = *(*int64)(unsafe.Add(a, uint32(w)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(p)+4)) = c6
	bL = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(p))) = p + 15
	if bL != 2 {
		goto B
	}
	at = w + 510876
C:
	m.G0 = p + 16
	bN = *(*int32)(unsafe.Add(a, uint32(at)))
	Fn1707(m, b+136, f, bN)
	a = m.M
	bO = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if bO != 1 {
		goto D
	}
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = da
	au = 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = au
	Fn985(m, b+128)
	a = m.M
	Fn402(m, b+124)
	a = m.M
	av = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = av + -1
	if av != au {
		goto d
	}
g:
	Fn1374(m, b+120)
	a = m.M
d:
	Fn323(m, k)
	a = m.M
	if I == 0 {
		goto E
	}
	m.Env.Free(m, H)
	a = m.M
E:
	aQ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aQ {
		goto b
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aR
	if aR != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto b
z:
	F = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(b)+20))
	cq = *(*int64)(unsafe.Add(a, uint32(F)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+140)) = cq
	ba = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[16])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = b + 415
	if ba != 2 {
		goto F
	}
	Q = F + 510828
G:
	Fn1114(m, b+16, f, Q)
	a = m.M
	bd = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if bd != 1 {
		goto H
	}
	cr = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cu
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
h:
	if g == 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < U {
		goto a
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = V
	if V == 0 {
		goto m
	}
	goto a
F:
	bb = m.G1
	bc = Fn272(m, bb+510824, b+136)
	a = m.M
	Q = bc
	goto G
m:
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto a
I:
	d = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	G = m.G1
	cz = *(*int64)(unsafe.Add(a, uint32(G)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = cz
	bg = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b + 415
	if bg != 2 {
		goto J
	}
	W = G + 510844
K:
	bj = *(*int32)(unsafe.Add(a, uint32(W)))
	j = m.Env.PyObject_GetAttr(m, n, bj)
	a = m.M
	if j != 0 {
		goto L
	}
	Fn286(m, b+16)
	a = m.M
	cA = *(*int64)(unsafe.Add(a, uint32(b)+16))
	if cA != 1 {
		goto M
	}
	cB = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = cE
N:
	cF = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cI
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
i:
	Z = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = Z + -1
	if Z != 1 {
		goto O
	}
	Fn1374(m, b+12)
	a = m.M
O:
	aa = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aa {
		goto e
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ab
	if ab == 0 {
		goto n
	}
e:
	if g == 0 {
		goto a
	}
	ap = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ap {
		goto a
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aq
	if aq != 0 {
		goto a
	}
	goto m
H:
	c = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	be = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if be != 0 {
		goto P
	}
	R = 0
Q:
	Fn1428(m, b+16, b+8, R, l2)
	a = m.M
	bf = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if bf != 1 {
		goto I
	}
	cv = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cy
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	S = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < S {
		goto h
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = T
	if T != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto h
P:
	R = b + 4
	goto Q
J:
	bh = m.G1
	bi = Fn272(m, bh+510840, b+16)
	a = m.M
	W = bi
	goto K
n:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto e
R:
	bl = *(*int32)(unsafe.Add(a, uint32(b)+148))
	H = *(*int32)(unsafe.Add(a, uint32(b)+144))
	I = *(*int32)(unsafe.Add(a, uint32(b)+140))
	ac = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ac {
		goto o
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ad
	if ad != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
o:
	ae = 0
	h = b + 136
	bm = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if bm != 0 {
		goto S
	}
	J = ae
T:
	t = m.G1
	bn = m.G0
	o = bn - 16
	m.G0 = o
	cN = *(*int64)(unsafe.Add(a, uint32(t)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(o)+4)) = cN
	bo = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(o))) = o + 15
	if bo != 2 {
		goto U
	}
	af = t + 510860
V:
	m.G0 = o + 16
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	bq = m.G0
	i = bq - 48
	m.G0 = i
	Fn963(m, i+8, f, ag)
	a = m.M
	br = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if br != 1 {
		goto W
	}
	cO = *(*int64)(unsafe.Add(a, uint32(i)+40))
	*(*int64)(unsafe.Add(a, uint32(h)+32)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(i)+32))
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(i)+24))
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(i)+16))
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = cR
	*(*int32)(unsafe.Add(a, uint32(h))) = 1
j:
	m.G0 = i + 48
	bt = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if bt != 1 {
		goto X
	}
	cS = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cV
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
f:
	if I == 0 {
		goto Y
	}
	m.Env.Free(m, H)
	a = m.M
Y:
	am = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = am + -1
	if am != 1 {
		goto Z
	}
	Fn1374(m, b+12)
	a = m.M
Z:
	an = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < an {
		goto e
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ao
	if ao != 0 {
		goto e
	}
	goto n
L:
	Fn434(m, b+136, j)
	a = m.M
	bk = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if bk != 1 {
		goto R
	}
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cM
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
	goto i
M:
	Fn189(m, b+376)
	a = m.M
	goto N
S:
	J = b + 4
	goto T
U:
	bp = Fn272(m, t+510856, o)
	a = m.M
	af = bp
	goto V
W:
	ah = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if ah != 0 {
		*(*int32)(unsafe.Add(a, uint32(h))) = 0
		*(*int32)(unsafe.Add(a, uint32(h)+4)) = ah
		goto j
	}
	if J != 0 {
		bs = *(*int32)(unsafe.Add(a, uint32(J)))
		Fn963(m, h, bs, ag)
		a = m.M
		goto j
	}
	*(*int64)(unsafe.Add(a, uint32(h))) = 0
	goto j
X:
	k = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if k != 0 {
		goto aa
	}
	e = ae
	K = 0
ab:
	v = b + 216
	bx = m.G0
	l = bx - 16
	m.G0 = l
	if e == 0 {
		goto p
	}
	switch K + -5 {
	case 0:
		goto ac
	case 1:
		goto ad
	default:
	case 13:
		goto ae
	}
k:
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = K
	*(*int32)(unsafe.Add(a, uint32(l))) = e
	bE = m.G2
	al = 8
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = base.I64_extend_i32_u(bE+al)<<32 | base.I64_extend_i32_u(l)
	bF = m.G1
	Fn975(m, b+224, bF+2898, l+al)
	a = m.M
	bG = 1
	*(*uint8)(unsafe.Add(a, uint32(v))) = uint8(bG)
l:
	m.G0 = l + 16
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(b)+216)))
	if bI == 0 {
		goto A
	}
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c5
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	Fn323(m, k)
	a = m.M
	goto f
aa:
	Fn356(m, b+176, k)
	a = m.M
	ai = *(*int32)(unsafe.Add(a, uint32(b)+184))
	bu = *(*int32)(unsafe.Add(a, uint32(b)+176))
	if bu&1 == 0 {
		bv = *(*int32)(unsafe.Add(a, uint32(b)+180))
		e = bv
		K = ai
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = ai
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	u = b + 188
	bw = *(*int32)(unsafe.Add(a, uint32(u)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = bw
	cW = *(*int64)(unsafe.Add(a, uint32(u)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(u)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(u)))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = cY
	aj = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aj {
		goto f
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ak
	if ak != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	goto f
af:
	bH = 512
	*(*uint16)(unsafe.Add(a, uint32(v))) = uint16(bH)
	goto l
ae:
	cZ = *(*int64)(unsafe.Add(a, uint32(e)))
	c0 = *(*int64)(unsafe.Add(a, uint32(e+8)))
	c1 = int64(*(*uint16)(unsafe.Add(a, uint32(e+16))))
	if cZ^8319100054835197299|(c0^7164771209973754157)|(c1^29541) == 0 {
		goto af
	}
	goto k
p:
	bD = 256
	*(*uint16)(unsafe.Add(a, uint32(v))) = uint16(bD)
	goto l
ac:
	bB = *(*int32)(unsafe.Add(a, uint32(e)))
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(e+4))))
	if bB^1702258030|(bC^114) != 0 {
		goto k
	}
	goto p
ad:
	by = *(*int32)(unsafe.Add(a, uint32(e)))
	bz = int32(*(*uint16)(unsafe.Add(a, uint32(e+4))))
	if by^1635216481|(bz^29561) != 0 {
		goto k
	}
	bA = 0
	*(*uint16)(unsafe.Add(a, uint32(v))) = uint16(bA)
	goto l
B:
	bM = Fn272(m, w+510872, p)
	a = m.M
	at = bM
	goto C
ag:
	A = 2
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(b)+337)))
	b4 = m.G1
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[23])))
	if b5 == A {
		goto ah
	}
	Fn215(m, b+415)
	a = m.M
ah:
	if aA == A {
		goto ai
	}
	aJ = aA
aj:
	if aE == A {
		goto ak
	}
	aK = aE
al:
	if aI == A {
		goto am
	}
	aL = aI
an:
	b6 = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[24])))
	aM = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < aM {
		aN = L
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = aM + 1
	b7 = m.G1
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[24])))
	aN = b8
ao:
	*(*uint8)(unsafe.Add(a, uint32(b)+55)) = uint8(bJ)
	*(*uint8)(unsafe.Add(a, uint32(b)+54)) = uint8(aL)
	*(*uint8)(unsafe.Add(a, uint32(b)+53)) = uint8(aK)
	*(*uint8)(unsafe.Add(a, uint32(b)+52)) = uint8(aJ)
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aw
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aN
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bl
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 7
	b9 = Fn1054(m, b+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = b9
	Fn323(m, k)
	a = m.M
	aO = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aO {
		goto q
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aP
	if aP != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
q:
	ca = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn323(m, ca)
	a = m.M
	goto c
D:
	aw = *(*int32)(unsafe.Add(a, uint32(b)+140))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aw
	x = m.G1
	bP = m.G0
	q = bP - 16
	m.G0 = q
	db = *(*int64)(unsafe.Add(a, uint32(x)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(q)+4)) = db
	bQ = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(q))) = q + 15
	if bQ != 2 {
		goto ap
	}
	ax = x + 510892
aq:
	m.G0 = q + 16
	bS = *(*int32)(unsafe.Add(a, uint32(ax)))
	Fn973(m, b+256, f, bS)
	a = m.M
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(b)+256)))
	if bT != 1 {
		goto ar
	}
	dc = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = de
	df = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = df
	ay = 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = ay
	Fn985(m, b+132)
	a = m.M
	Fn985(m, b+128)
	a = m.M
	Fn402(m, b+124)
	a = m.M
	az = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = az + -1
	if az != ay {
		goto d
	}
	goto g
ap:
	bR = Fn272(m, x+510888, q)
	a = m.M
	ax = bR
	goto aq
ar:
	y = m.G1
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(b)+257)))
	bU = m.G0
	r = bU - 16
	m.G0 = r
	dg = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(r)+4)) = dg
	bV = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(r))) = r + 15
	if bV != 2 {
		goto as
	}
	aB = y + 510908
at:
	m.G0 = r + 16
	bX = *(*int32)(unsafe.Add(a, uint32(aB)))
	Fn973(m, b+296, f, bX)
	a = m.M
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(b)+296)))
	if bY != 1 {
		goto au
	}
	dh = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = di
	dj = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dk
	aC = 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = aC
	Fn985(m, b+132)
	a = m.M
	Fn985(m, b+128)
	a = m.M
	Fn402(m, b+124)
	a = m.M
	aD = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = aD + -1
	if aD == aC {
		goto g
	}
	goto d
as:
	bW = Fn272(m, y+510904, r)
	a = m.M
	aB = bW
	goto at
au:
	z = m.G1
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(b)+297)))
	bZ = m.G0
	s = bZ - 16
	m.G0 = s
	dl = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(s)+4)) = dl
	b0 = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(s))) = s + 15
	if b0 != 2 {
		goto av
	}
	aF = z + 510924
aw:
	m.G0 = s + 16
	b2 = *(*int32)(unsafe.Add(a, uint32(aF)))
	Fn973(m, b+336, f, b2)
	a = m.M
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+336)))
	if b3 != 1 {
		goto ag
	}
	dm = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = dm
	dn = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = dn
	do = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = do
	dp = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dp
	aG = 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = aG
	Fn985(m, b+132)
	a = m.M
	Fn985(m, b+128)
	a = m.M
	Fn402(m, b+124)
	a = m.M
	aH = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = aH + -1
	if aH != aG {
		goto d
	}
	goto g
av:
	b1 = Fn272(m, z+510920, s)
	a = m.M
	aF = b1
	goto aw
ai:
	aJ = 0
	goto aj
ak:
	aK = 0
	goto al
am:
	aL = 0
	goto an
}
func Fn1637(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var d, bV, b, S, bW, bX, bY, aB, j, bZ, c, T, aC, aD, f, b0 int32
	var k, aE, aF, aG, b1, b2, b3, b4, b5, b6, b7, b8, U, V, W, X int32
	var Y, Z, aa, aH, b9, p, aI, aJ, aK, q, aL, s, ca, l, aM, ab int32
	var t, ac, cb, cc, cd, ce, cf, cg, ch, ci, cj, u, aN, aO, ck, g int32
	var ad, aP, ae, aQ, cl, aR, af, ag, cm, cn, co, cp, cq, v, w, aS int32
	var aT, aU, aV, aW, ah, n, ai, aj, ak, al, am, aX, aY, aZ, x, a0 int32
	var y, a1, a2, a3, a4, an, a5, z, a6, a7, ao, a8, ap, aq, cr, a9 int32
	var ba, bb, bc, A, B, bd, ar, as, cs, ct, cu, be, cv, cw, cx, cy int32
	var bf, h, bg, cz, r, cA, C, cB, i, at, bh, cC, bi, au, cD, cE int32
	var cF, cG, bj, D, bk, cH, bl, bm, bn, bo, bp, cI, cJ, cK, cL, av int32
	var E, F, cM, cN, cO, cP, bq, br, cQ, aw, cR, cS, cT, G, ax, cU int32
	var cV, cW, bs, cX, cY, cZ, c0, bt, bu, bv, H, bw, bx, by, c1, ay int32
	var c2, c3, c4, c5, c6, bz, c7, c8, c9, da, I, db, dc, dd, o, de int32
	var df, bA, dg, dh, di, dj, dk, bB, bC, bD, dl, bE, dm, dn, bF, bG int32
	var bH, do, dp, bI, e, dq, dr, ds, dt, J, bJ, bK, bL, bM, K, L int32
	var N, O, P, Q, bN, bO int32
	var bP, du, dv, dw, dx, dy, dz, az, dA, aA, dB, dC, dD, dE, dF, dG int64
	var dH, dI, dJ, dK, dL, dM, dN, dO, dP, dQ, dR, dS, dT, dU, dV, dW int64
	var dX, dY, dZ, bQ, bR, bS, bT, bU, R int64
	d = 0
	bP = 0
	bV = m.G0
	b = bV - 336
	m.G0 = b
	S = m.G1
	du = *(*int64)(unsafe.Add(a, uint32(S)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+292)) = du
	bW = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = b + 335
	if bW != 2 {
		goto q
	}
	aB = S + 506124
r:
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	Fn1092(m, b+24, j, aB)
	a = m.M
	bZ = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if bZ != 1 {
		goto s
	}
	dv = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = dv
	dw = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = dw
	dx = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = dx
	dy = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dy
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
a:
	m.G0 = b + 336
	return
q:
	bX = m.G1
	bY = Fn272(m, bX+506120, b+288)
	a = m.M
	aB = bY
	goto r
t:
	Fn194(m, 4, 16)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
s:
	c = *(*int32)(unsafe.Add(a, uint32(b)+28))
	T = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < T {
		aD = T
		goto u
	}
	aC = T + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = aC
	aD = aC
u:
	f = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if f != 0 {
		goto v
	}
	U = l3
	V = aD
	W = d
	X = d
	az = bP
	Y = d
	Z = d
	aa = d
w:
	if 1073741823 < V {
		goto d
	}
	aH = V + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aH
	if aH != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	if f != 0 {
		K = U
		L = W
		N = X
		R = az
		O = Y
		P = Z
		Q = aa
		goto b
	}
x:
	an = 0
	a5 = 4
	bb = an
	bc = 1
	A = an
	B = a5
	bd = a5
	ar = an
y:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bd
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bb
	as = m.G1
	dC = *(*int64)(unsafe.Add(a, uint32(as)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+292)) = dC
	cs = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = b + 335
	if cs != 2 {
		goto z
	}
	be = as + 506188
A:
	cv = *(*int32)(unsafe.Add(a, uint32(be)))
	Fn1125(m, b+24, j, cv)
	a = m.M
	cw = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if cw != 1 {
		goto B
	}
	dD = *(*int64)(unsafe.Add(a, uint32(b)+36))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = dD
	dE = *(*int64)(unsafe.Add(a, uint32(b)+44))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = dE
	dF = *(*int64)(unsafe.Add(a, uint32(b)+52))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = dF
	cx = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = cx
	cy = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = cy
e:
	ds = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if ds == 0 {
		goto C
	}
	dt = *(*int32)(unsafe.Add(a, uint32(b)+16))
	m.Env.Free(m, dt)
	a = m.M
C:
	if bc != 0 {
		goto D
	}
	J = B
	bJ = A
E:
	bK = *(*int32)(unsafe.Add(a, uint32(J)))
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bL + -1
	if bL != 1 {
		goto F
	}
	Fn1374(m, J)
	a = m.M
F:
	bM = bJ + -1
	if bM != 0 {
		J = J + 4
		bJ = bM
		goto E
	}
D:
	if ar == 0 {
		goto c
	}
	m.Env.Free(m, B)
	a = m.M
c:
	bN = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bN {
		goto a
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bO
	if bO != 0 {
		goto a
	}
G:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto a
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = Q
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = K
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = P
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = O
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = R
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = N
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = L
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto c
f:
	bR = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bU
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = bU
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = bT
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = bS
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bR
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	if E == 0 {
		goto e
	}
	m.Env.Free(m, F)
	a = m.M
	goto e
H:
	do = m.G1
	dp = m.G0
	bI = 32
	e = dp - bI
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = r
	dq = m.G2
	bQ = base.I64_extend_i32_u(dq+bI) << 32
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = bQ | base.I64_extend_i32_u(e+12)
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = bQ | base.I64_extend_i32_u(e+8)
	dr = m.G1
	Fn217(m, dr+33259, e+16, do+515132)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
I:
	Fn194(m, 4, z)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
J:
	bH = m.G1
	Fn217(m, bH+202154, 35, bH+521508)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
K:
	z = n << 3
	if 2147483645 <= uint32(z) {
		goto J
	}
	if z != 0 {
		goto L
	}
	a7 = 0
	ao = 4
M:
	a8 = n
	ap = ao
	aq = x
N:
	cr = *(*int32)(unsafe.Add(a, uint32(aq)))
	a9 = 8
	Fn1429(m, b, cr+a9)
	a = m.M
	dB = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(ap))) = dB
	ba = a8 + -1
	if ba != 0 {
		a8 = ba
		ap = ap + a9
		aq = aq + 4
		goto N
	}
	bb = a7
	bc = 0
	A = n
	B = x
	bd = ao
	ar = a0
	goto y
d:
	if f != 0 {
		K = U
		L = W
		N = X
		R = az
		O = Y
		P = Z
		Q = aa
		goto b
	}
	goto x
O:
	b9 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	p = m.Env.Malloc(m, int32(16))
	a = m.M
	if p == 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = b9
	aI = 1
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = aI
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = 4
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if uint32(f) < uint32(aJ) {
		goto P
	}
	aK = aJ
Q:
	if uint32(aK) < 2 {
		aU = aI
		aV = p
		aW = d
		goto g
	}
	q = 1
	aL = p
	s = 4
R:
	ca = *(*int32)(unsafe.Add(a, uint32(c)+12))
	l = *(*int32)(unsafe.Add(a, uint32(ca+s)))
	aM = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aM {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = aM + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = l
	Fn1428(m, b+24, b+248, l2, l3)
	a = m.M
	ab = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ab {
		ac = ab
		goto h
	}
	t = ab + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = t
	if t != 0 {
		ac = t
		goto h
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	ac = t
h:
	cb = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if cb != 1 {
		goto T
	}
	cc = *(*int32)(unsafe.Add(a, uint32(b)+32))
	cd = *(*int32)(unsafe.Add(a, uint32(b)+36))
	dA = *(*int64)(unsafe.Add(a, uint32(b)+40))
	ce = *(*int32)(unsafe.Add(a, uint32(b)+48))
	cf = *(*int32)(unsafe.Add(a, uint32(b)+52))
	cg = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ch = *(*int32)(unsafe.Add(a, uint32(b)+60))
	ah = cg
	n = q
	ai = cc
	aj = cd
	aA = dA
	ak = ce
	al = cf
	am = ch
	aX = 1
U:
	aY = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aY {
		goto i
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aZ
	if aZ != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
i:
	x = *(*int32)(unsafe.Add(a, uint32(b)+292))
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+288))
	if aX == 0 {
		goto K
	}
	y = x
	a1 = n
V:
	a2 = *(*int32)(unsafe.Add(a, uint32(y)))
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a3 + -1
	if a3 != 1 {
		goto W
	}
	Fn1374(m, y)
	a = m.M
W:
	a4 = a1 + -1
	if a4 != 0 {
		y = y + 4
		a1 = a4
		goto V
	}
	if a0 == 0 {
		K = ah
		L = ai
		N = aj
		R = aA
		O = ak
		P = al
		Q = am
		goto b
	}
	m.Env.Free(m, x)
	a = m.M
	K = ah
	L = ai
	N = aj
	R = aA
	O = ak
	P = al
	Q = am
	goto b
v:
	b0 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	k = *(*int32)(unsafe.Add(a, uint32(b0)))
	aE = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aE {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = aE + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = k
	Fn1428(m, b+24, b+248, l2, l3)
	a = m.M
	aF = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aF {
		goto j
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aG
	if aG != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
j:
	b1 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if b1 != 1 {
		goto O
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(b)+32))
	b3 = *(*int32)(unsafe.Add(a, uint32(b)+36))
	dz = *(*int64)(unsafe.Add(a, uint32(b)+40))
	b4 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	b5 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	b6 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	b7 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	b8 = *(*int32)(unsafe.Add(a, uint32(c)))
	U = b6
	V = b8
	W = b2
	X = b3
	az = dz
	Y = b4
	Z = b5
	aa = b7
	goto w
g:
	ah = l3
	n = aU
	ai = d
	aj = d
	aA = bP
	ak = aV
	al = aW
	am = d
	aX = 0
	goto U
P:
	aK = f
	goto Q
Y:
	aU = w
	aV = v
	aW = ac
	goto g
T:
	ci = *(*int32)(unsafe.Add(a, uint32(b)+28))
	cj = *(*int32)(unsafe.Add(a, uint32(b)+288))
	if q != cj {
		v = aL
		goto k
	}
	u = b + 288
	aN = 1
	aO = 4
	ck = m.G0
	g = ck - 16
	m.G0 = g
	ad = aN + q
	if uint32(aN) <= uint32(ad) {
		goto Z
	}
	aP = 0
	Fn257(m, aP, aP)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	*(*int32)(unsafe.Add(a, uint32(v+s))) = ci
	w = q + 1
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = w
	aS = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if uint32(f) < uint32(aS) {
		goto aa
	}
	aT = aS
ab:
	if uint32(w) < uint32(aT) {
		q = w
		aL = v
		s = s + 4
		goto R
	}
	goto Y
ac:
	cq = *(*int32)(unsafe.Add(a, uint32(b)+292))
	v = cq
	goto k
Z:
	ae = 4
	aQ = *(*int32)(unsafe.Add(a, uint32(u)))
	cl = *(*int32)(unsafe.Add(a, uint32(u)+4))
	aR = aQ << 1
	if uint32(ad) < uint32(aR) {
		goto ad
	}
	af = ad
ae:
	if uint32(af) < uint32(ae) {
		goto af
	}
	ag = af
ag:
	Fn259(m, g+ae, aQ, cl, ag, aO, aO)
	a = m.M
	cm = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if cm != 1 {
		goto ah
	}
	cn = *(*int32)(unsafe.Add(a, uint32(g)+8))
	co = *(*int32)(unsafe.Add(a, uint32(g)+12))
	Fn257(m, cn, co)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ad:
	af = aR
	goto ae
af:
	ag = ae
	goto ag
ah:
	cp = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(u))) = ag
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = cp
	m.G0 = g + 16
	goto ac
aa:
	aT = f
	goto ab
L:
	a6 = Fn252(m, z, 4)
	a = m.M
	if a6 == 0 {
		goto I
	}
	a7 = n
	ao = a6
	goto M
z:
	ct = m.G1
	cu = Fn272(m, ct+506184, b+288)
	a = m.M
	be = cu
	goto A
B:
	bf = *(*int32)(unsafe.Add(a, uint32(b)+32))
	h = *(*int32)(unsafe.Add(a, uint32(b)+20))
	bg = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if bg != 0 {
		goto ai
	}
	cz = *(*int32)(unsafe.Add(a, uint32(b)+16))
	bm = h
	bn = cz
aj:
	bo = b + 24
	bp = m.G1
	Fn997(m, bo, bn, bm, bp+208740, 2)
	a = m.M
	cI = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = cI
	dG = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = dG
	cJ = m.G2
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = base.I64_extend_i32_u(cJ+33)<<32 | base.I64_extend_i32_u(b+288)
	Fn214(m, bo, bp+30583, b+248)
	a = m.M
	cK = *(*int32)(unsafe.Add(a, uint32(b)+288))
	if cK == 0 {
		goto ak
	}
	cL = *(*int32)(unsafe.Add(a, uint32(b)+292))
	m.Env.Free(m, cL)
	a = m.M
ak:
	av = m.G1
	E = *(*int32)(unsafe.Add(a, uint32(b)+24))
	F = *(*int32)(unsafe.Add(a, uint32(b)+28))
	cM = *(*int32)(unsafe.Add(a, uint32(b)+32))
	dH = *(*int64)(unsafe.Add(a, uint32(av)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+292)) = dH
	cN = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = b + 335
	if cN != 2 {
		goto al
	}
	bq = av + 502540
am:
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	Fn973(m, b+288, j, br)
	a = m.M
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+288)))
	if cQ != 1 {
		goto an
	}
	dI = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = dI
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = dJ
	dK = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = dK
	dL = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = dL
	goto f
ai:
	r = bf + 1
	if uint32(h) < uint32(r) {
		goto H
	}
	cA = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if h != cA {
		goto l
	}
	C = b + 12
	cB = m.G0
	i = cB - 16
	m.G0 = i
	at = 4
	bh = *(*int32)(unsafe.Add(a, uint32(C)))
	cC = *(*int32)(unsafe.Add(a, uint32(C)+4))
	bi = bh << 1
	if uint32(at) < uint32(bi) {
		goto ao
	}
	au = at
ap:
	Fn2967(m, i+at, bh, cC, au, 4, 8)
	a = m.M
	cD = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if cD != 1 {
		goto aq
	}
	cE = *(*int32)(unsafe.Add(a, uint32(i)+8))
	cF = *(*int32)(unsafe.Add(a, uint32(i)+12))
	Fn257(m, cE, cF)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	bj = *(*int32)(unsafe.Add(a, uint32(b)+16))
	D = bj + r<<3
	if uint32(h) <= uint32(r) {
		goto m
	}
	bk = (h - r) << 3
	if bk == 0 {
		goto m
	}
	base.MemoryCopy(m, D+8, D, bk)
m:
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = 3
	cH = m.G1
	*(*int32)(unsafe.Add(a, uint32(D))) = cH + 40340
	bl = h + 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bl
	bm = bl
	bn = bj
	goto aj
ao:
	au = bi
	goto ap
aq:
	cG = *(*int32)(unsafe.Add(a, uint32(i)+8))
	*(*int32)(unsafe.Add(a, uint32(C))) = au
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = cG
	m.G0 = i + 16
	goto l
al:
	cO = m.G1
	cP = Fn272(m, cO+502536, b+288)
	a = m.M
	bq = cP
	goto am
an:
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(b)+289)))
	if l2 == 0 {
		G = aw
		goto n
	}
	if aw&255 != 2 {
		G = aw
		goto n
	}
	cR = *(*int32)(unsafe.Add(a, uint32(l2)))
	Fn973(m, b+248, cR, br)
	a = m.M
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(b)+248)))
	if cS != 0 {
		goto f
	}
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(b)+249)))
	G = cT
n:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = ar
	ax = m.G1
	dM = *(*int64)(unsafe.Add(a, uint32(ax)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+252)) = dM
	cU = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = b + 335
	if cU != 2 {
		goto ar
	}
	bs = ax + 506140
as:
	cX = *(*int32)(unsafe.Add(a, uint32(bs)))
	Fn1125(m, b+288, j, cX)
	a = m.M
	cY = *(*int32)(unsafe.Add(a, uint32(b)+288))
	if cY != 1 {
		goto at
	}
	dN = *(*int64)(unsafe.Add(a, uint32(b)+300))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = dN
	dO = *(*int64)(unsafe.Add(a, uint32(b)+308))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = dO
	dP = *(*int64)(unsafe.Add(a, uint32(b)+316))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = dP
	cZ = *(*int32)(unsafe.Add(a, uint32(b)+324))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = cZ
	c0 = *(*int32)(unsafe.Add(a, uint32(b)+296))
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = c0
	bt = *(*int32)(unsafe.Add(a, uint32(b)+172))
	bu = *(*int32)(unsafe.Add(a, uint32(b)+176))
	if bu == 0 {
		goto au
	}
	bv = bu
	H = bt
av:
	bw = *(*int32)(unsafe.Add(a, uint32(H)))
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = bx + -1
	if bx != 1 {
		goto aw
	}
	Fn1374(m, H)
	a = m.M
aw:
	by = bv + -1
	if by != 0 {
		bv = by
		H = H + 4
		goto av
	}
au:
	c1 = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if c1 == 0 {
		goto o
	}
	m.Env.Free(m, bt)
	a = m.M
o:
	if E == 0 {
		goto p
	}
	m.Env.Free(m, F)
	a = m.M
p:
	di = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if di == 0 {
		goto c
	}
	dj = *(*int32)(unsafe.Add(a, uint32(b)+16))
	m.Env.Free(m, dj)
	a = m.M
	goto c
ar:
	cV = m.G1
	cW = Fn272(m, cV+506136, b+248)
	a = m.M
	bs = cW
	goto as
ax:
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = dZ
	dk = *(*int32)(unsafe.Add(a, uint32(b)+176))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = dk
	if G&255 == 2 {
		goto ay
	}
	bB = G
az:
	*(*uint8)(unsafe.Add(a, uint32(b)+76)) = uint8(bB)
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cM
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = db
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = dc
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = c2
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = c3
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bf
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bg
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 24
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(b)+209)))
	if bC == 2 {
		goto aA
	}
	bD = bC
aB:
	*(*uint8)(unsafe.Add(a, uint32(b)+77)) = uint8(bD)
	dl = Fn1054(m, b+24)
	a = m.M
	bE = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = bE
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = dl
	dm = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if dm == bE {
		goto aC
	}
	dn = *(*int32)(unsafe.Add(a, uint32(b)+16))
	m.Env.Free(m, dn)
	a = m.M
aC:
	bF = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bF {
		goto a
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bG
	if bG != 0 {
		goto a
	}
	goto G
aD:
	I = m.G1
	db = *(*int32)(unsafe.Add(a, uint32(b)+296))
	dc = *(*int32)(unsafe.Add(a, uint32(b)+292))
	dd = m.G0
	o = dd - 16
	m.G0 = o
	dU = *(*int64)(unsafe.Add(a, uint32(I)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(o)+4)) = dU
	de = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(o))) = o + 15
	if de != 2 {
		goto aE
	}
	bA = I + 506172
aF:
	m.G0 = o + 16
	dg = *(*int32)(unsafe.Add(a, uint32(bA)))
	Fn973(m, b+208, j, dg)
	a = m.M
	dh = int32(*(*uint8)(unsafe.Add(a, uint32(b)+208)))
	if dh != 1 {
		goto ax
	}
	dV = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = dV
	dW = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = dW
	dX = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = dX
	dY = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dY
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	if E == 0 {
		goto aG
	}
	m.Env.Free(m, F)
	a = m.M
aG:
	Fn1392(m, b+168)
	a = m.M
	goto p
at:
	ay = m.G1
	c2 = *(*int32)(unsafe.Add(a, uint32(b)+296))
	c3 = *(*int32)(unsafe.Add(a, uint32(b)+292))
	dQ = *(*int64)(unsafe.Add(a, uint32(ay)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+252)) = dQ
	c4 = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = b + 335
	if c4 != 2 {
		goto aH
	}
	bz = ay + 506156
aI:
	c7 = *(*int32)(unsafe.Add(a, uint32(bz)))
	Fn1125(m, b+288, j, c7)
	a = m.M
	c8 = *(*int32)(unsafe.Add(a, uint32(b)+288))
	if c8 != 1 {
		goto aD
	}
	dR = *(*int64)(unsafe.Add(a, uint32(b)+300))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = dR
	dS = *(*int64)(unsafe.Add(a, uint32(b)+308))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = dS
	dT = *(*int64)(unsafe.Add(a, uint32(b)+316))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = dT
	c9 = *(*int32)(unsafe.Add(a, uint32(b)+324))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = c9
	da = *(*int32)(unsafe.Add(a, uint32(b)+296))
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = da
	Fn1392(m, b+168)
	a = m.M
	goto o
aH:
	c5 = m.G1
	c6 = Fn272(m, c5+506152, b+248)
	a = m.M
	bz = c6
	goto aI
aE:
	df = Fn272(m, I+506168, o)
	a = m.M
	bA = df
	goto aF
ay:
	bB = 0
	goto az
aA:
	bD = 0
	goto aB
}
func Fn1668(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var di, b, aj, dj, dk, dl, bm, dm, dn, d, bn, do, L, dp, z, ak int32
	var al, bo, bp, dq, bq, am, A, br, dr, ds, N, bs, dt, j, an, bt int32
	var ao, bu, du, bv, ap, aq, dv, dw, dx, dy, dz, ar, bw, dA, bx, as int32
	var by, bz, dB, dC, t, B, f, dD, dE, at, au, bA, bB, bC, O, bD int32
	var bE, bF, dF, bG, bH, bI, av, bJ, bK, dG, dH, dI, aw, P, C, u int32
	var D, Q, bL, ax, bM, bN, bO, bP, bQ, bR, R, dJ, bS, bT, ay, k int32
	var az, l, v, bU, w, h, c, i, dK, dL, S, E, aA, bV, F, aB int32
	var T, aC, U, V, bW, bX, bY, bZ, b0, aD, aE, aF, b1, dM, dN, W int32
	var b2, b3, b4, b5, b6, dO, n, aG, b7, aH, b8, dP, b9, aI, aJ, dQ int32
	var dR, dS, dT, dU, aK, ca, o, e, G, x, cb, X, H, I, Y, cc int32
	var aL, aM, cd, ce, cf, cg, ch, aN, aO, aP, ci, dV, dW, Z, cj, ck int32
	var cl, cm, cn, dX, p, aQ, co, aR, cp, dY, cq, aS, aT, dZ, d0, d1 int32
	var d2, d3, aU, cr, aV, J, aW, cs, K, aa, ab, aX, aY, ct, aZ, cu int32
	var cv, cw, cx, a0, a1, a2, cy, d4, d5, ac, cz, cA, cB, cC, d6, q int32
	var a3, cD, a4, cE, d7, cF, a5, a6, d8, d9, ea, eb, ec, a7, cG, cH int32
	var cI, cJ, cK, ed, cL, ad, cM, a8, a9, ae, ee, af, cN, cO, ef, r int32
	var ba, cP, bb, cQ, eg, cR, bc, bd, eh, ei, ej, ek, el, em, be, cS int32
	var cT, cU, cV, cW, cX, bf, bg, bh, cY, en, eo, ep, s, y, ag, cZ int32
	var c0, c1, ah, bi, bj, c2, eq, c3, c4, c5, bk, c6, g, er, c7, es int32
	var et, ai, bl, c8, c9, eu, da int32
	var ev, ew, ex, ey, ez, eA, eB, eC, eD, eE, eF, eG, eH, eI, eJ, eK int64
	var eL, db, eM, eN, dc, dd, de, df, dg, eO, dh, eP int64
	di = m.G0
	b = di - 224
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l2
	aj = m.G1
	ev = *(*int64)(unsafe.Add(a, uint32(aj)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+188)) = ev
	dj = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = b + 223
	if dj != 2 {
		goto z
	}
	bm = aj + 505900
A:
	dm = *(*int32)(unsafe.Add(a, uint32(l1)))
	Fn1092(m, b+88, dm, bm)
	a = m.M
	dn = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if dn != 1 {
		goto B
	}
	ew = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = ew
	ex = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = ex
	ey = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = ey
	ez = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ez
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
a:
	m.G0 = b + 224
	return
z:
	dk = m.G1
	dl = Fn272(m, dk+505896, b+184)
	a = m.M
	bm = dl
	goto A
C:
	Fn2748(m, 8, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
D:
	Fn2748(m, 112, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
E:
	Fn194(m, 4, c1)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	da = m.G1
	Fn217(m, da+202154, 35, da+521508)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
B:
	d = *(*int32)(unsafe.Add(a, uint32(b)+92))
	bn = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bn {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bn + 1
F:
	do = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = do
	L = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = b + 88
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = b + 12
	Fn1752(m, b+172, b+136)
	a = m.M
	dp = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if dp == -1 {
		goto G
	}
	z = m.Env.Malloc(m, int32(48))
	a = m.M
	if z != 0 {
		goto H
	}
	Fn194(m, 4, 48)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	eF = *(*int64)(unsafe.Add(a, uint32(b)+88))
	if eF != 1 {
		goto I
	}
	eG = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = eG
	eH = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = eH
	eI = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = eI
	dD = *(*int32)(unsafe.Add(a, uint32(b)+100))
	dE = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if t == 0 {
		goto J
	}
	at = 0
K:
	au = f + at*12
	bA = *(*int32)(unsafe.Add(a, uint32(au)+4))
	bB = *(*int32)(unsafe.Add(a, uint32(au)+8))
	if bB == 0 {
		goto L
	}
	bC = bB
	O = bA
M:
	bD = *(*int32)(unsafe.Add(a, uint32(O)))
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bE + -1
	if bE != 1 {
		goto N
	}
	Fn1374(m, O)
	a = m.M
N:
	bF = bC + -1
	if bF != 0 {
		bC = bF
		O = O + 4
		goto M
	}
L:
	dF = *(*int32)(unsafe.Add(a, uint32(au)))
	if dF == 0 {
		goto O
	}
	m.Env.Free(m, bA)
	a = m.M
O:
	bG = at + 1
	if bG != t {
		at = bG
		goto K
	}
J:
	if B == 0 {
		goto P
	}
	m.Env.Free(m, f)
	a = m.M
P:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = dD
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = dE
	eJ = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = eJ
	eK = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = eK
	eL = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = eL
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	bH = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bH {
		goto a
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bI
	if bI != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto a
H:
	dq = *(*int32)(unsafe.Add(a, uint32(b)+180))
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = dq
	eA = *(*int64)(unsafe.Add(a, uint32(b)+172))
	*(*int64)(unsafe.Add(a, uint32(z))) = eA
	bq = 1
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bq
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = 4
	eB = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = eB
	eC = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = eC
	eD = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = eD
	am = 12
	A = bq
	br = z
Q:
	Fn1752(m, b+208, b+184)
	a = m.M
	dr = *(*int32)(unsafe.Add(a, uint32(b)+208))
	if dr == -1 {
		goto R
	}
	ds = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if A != ds {
		ar = br
		goto e
	}
	N = b + 160
	bs = 1
	dt = m.G0
	j = dt - 16
	m.G0 = j
	an = bs + A
	if uint32(bs) <= uint32(an) {
		goto S
	}
	bt = 0
	Fn257(m, bt, bt)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
G:
	ak = 4
	al = *(*int32)(unsafe.Add(a, uint32(b)+136))
	bo = *(*int32)(unsafe.Add(a, uint32(al)))
	if !(bo <= 1073741823) {
		t = 0
		B = L
		f = ak
		goto b
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = bp
	if bp != 0 {
		t = 0
		B = L
		f = ak
		goto b
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
	t = 0
	B = L
	f = ak
	goto b
R:
	as = *(*int32)(unsafe.Add(a, uint32(b)+184))
	by = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < by {
		goto f
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = bz
	if bz != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
f:
	dB = *(*int32)(unsafe.Add(a, uint32(b)+160))
	dC = *(*int32)(unsafe.Add(a, uint32(b)+164))
	t = A
	B = dB
	f = dC
	goto b
e:
	eE = *(*int64)(unsafe.Add(a, uint32(b)+208))
	bw = ar + am
	dA = *(*int32)(unsafe.Add(a, uint32(b)+216))
	*(*int32)(unsafe.Add(a, uint32(bw)+8)) = dA
	*(*int64)(unsafe.Add(a, uint32(bw))) = eE
	bx = A + 1
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bx
	am = am + 12
	A = bx
	br = ar
	goto Q
T:
	dz = *(*int32)(unsafe.Add(a, uint32(b)+164))
	ar = dz
	goto e
S:
	ao = 4
	bu = *(*int32)(unsafe.Add(a, uint32(N)))
	du = *(*int32)(unsafe.Add(a, uint32(N)+4))
	bv = bu << 1
	if uint32(an) < uint32(bv) {
		goto U
	}
	ap = an
V:
	if uint32(ap) < uint32(ao) {
		goto W
	}
	aq = ap
X:
	Fn259(m, j+ao, bu, du, aq, 4, 12)
	a = m.M
	dv = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if dv != 1 {
		goto Y
	}
	dw = *(*int32)(unsafe.Add(a, uint32(j)+8))
	dx = *(*int32)(unsafe.Add(a, uint32(j)+12))
	Fn257(m, dw, dx)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
U:
	ap = bv
	goto V
W:
	aq = ao
	goto X
Y:
	dy = *(*int32)(unsafe.Add(a, uint32(j)+8))
	*(*int32)(unsafe.Add(a, uint32(N))) = aq
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = dy
	m.G0 = j + 16
	goto T
I:
	av = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = av
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = av
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = f
	bJ = t * 12
	bK = f + bJ
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bK
	dG = *(*int32)(unsafe.Add(a, uint32(b)+40))
	dH = *(*int32)(unsafe.Add(a, uint32(b)+36))
	dI = *(*int32)(unsafe.Add(a, uint32(b)+44))
	aw = bJ
	P = av
	C = dI
	u = f
	D = dH
	Q = dG
Z:
	if P == 0 {
		goto g
	}
	if D != C {
		goto aa
	}
	if Q == 0 {
		goto g
	}
	m.Env.Free(m, P)
	a = m.M
g:
	if aw == 0 {
		bT = bK
		goto h
	}
	bL = *(*int32)(unsafe.Add(a, uint32(u)))
	if bL == -1 {
		goto ab
	}
	db = *(*int64)(unsafe.Add(a, uint32(u+4)))
	ax = base.I32_wrap_i64(db)
	aw = aw + -12
	P = ax
	C = ax + base.I32_wrap_i64(int64(uint64(db)>>32))<<2
	u = u + 12
	D = ax
	Q = bL
	goto Z
i:
	cZ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cZ {
		goto j
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = c0
	if c0 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
j:
	switch s {
	case 0:
		goto ac
	case 1:
		goto ad
	default:
	}
	if 268435456 <= uint32(s) {
		goto c
	}
	c1 = s << 3
	ah = m.Env.Malloc(m, c1)
	a = m.M
	if ah == 0 {
		goto E
	}
	bi = ah
	bj = y
	c2 = s
ae:
	eq = *(*int32)(unsafe.Add(a, uint32(bj)))
	c3 = 8
	Fn1429(m, b, eq+c3)
	a = m.M
	eO = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(bi))) = eO
	c4 = c2 + -1
	if c4 != 0 {
		bi = bi + c3
		bj = bj + 4
		c2 = c4
		goto ae
	}
	c5 = b + 184
	bk = m.G1
	Fn997(m, c5, ah, s, bk+75304, 1)
	a = m.M
	m.Env.Free(m, ah)
	a = m.M
	c6 = m.G2
	dh = 32
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = base.I64_extend_i32_u(c6+33)<<(uint(dh)%64) | base.I64_extend_i32_u(c5)
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = base.I64_extend_i32_u(c6+8)<<(uint(dh)%64) | base.I64_extend_i32_u(bk+515124)
	Fn214(m, b+16, bk+30594, b+88)
	a = m.M
	g = m.Env.Malloc(m, int32(112))
	a = m.M
	if g == 0 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = s
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = y
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = ag
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 56
	*(*int64)(unsafe.Add(a, uint32(g))) = 4294967297
	eP = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = eP
	er = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = er
	c7 = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = c7
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = g
	es = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if es == c7 {
		goto a
	}
	et = *(*int32)(unsafe.Add(a, uint32(b)+188))
	m.Env.Free(m, et)
	a = m.M
	goto a
k:
	*(*int32)(unsafe.Add(a, uint32(k))) = dJ
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = az
	eM = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = eM
	eN = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = eN
	dc = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = dd
	l = base.I32_wrap_i64(dc)
	de = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = de
	v = base.I32_wrap_i64(de)
	df = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = df
	bU = base.I32_wrap_i64(df)
	w = *(*int32)(unsafe.Add(a, uint32(b)+132))
	h = *(*int32)(unsafe.Add(a, uint32(b)+124))
	c = *(*int32)(unsafe.Add(a, uint32(b)+108))
	i = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if base.I32_wrap_i64(dd) == 0 {
		goto af
	}
	dK = *(*int32)(unsafe.Add(a, uint32(b)+100))
	dL = *(*int32)(unsafe.Add(a, uint32(b)+92))
	o = c
	e = dL
	G = i
	x = l
	cb = k
	X = bU
	H = 1
	I = h
	Y = h
l:
	if x == 0 {
		goto m
	}
	if o != G {
		goto ag
	}
	if X == 0 {
		goto m
	}
	m.Env.Free(m, x)
	a = m.M
m:
	if e == dK {
		aM = e
		goto n
	}
	cc = *(*int32)(unsafe.Add(a, uint32(e)))
	if cc == -1 {
		goto ah
	}
	dg = *(*int64)(unsafe.Add(a, uint32(e+4)))
	aL = base.I32_wrap_i64(dg)
	o = aL
	e = e + 12
	G = aL + base.I32_wrap_i64(int64(uint64(dg)>>32))<<2
	x = aL
	X = cc
	goto l
h:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bT
	ay = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ay
	Fn1753(m, b+16)
	a = m.M
	s = ay
	y = 4
	ag = ay
	goto i
ab:
	bT = u + 12
	goto h
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = P
	bM = D + 4
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bM
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = C
	bN = C - bM
	if bN == -4 {
		goto c
	}
	bO = int32(uint32(bN) >> 2)
	bP = 3
	if uint32(bP) < uint32(bO) {
		goto ai
	}
	bQ = bP
aj:
	bR = bQ + 1
	R = bR << 2
	if 2147483645 <= uint32(R) {
		goto c
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(D)))
	if R != 0 {
		goto ak
	}
	k = 4
	az = 0
	goto k
ai:
	bQ = bO
	goto aj
ak:
	bS = Fn252(m, R, 4)
	a = m.M
	if bS != 0 {
		k = bS
		az = bR
		goto k
	}
	Fn194(m, 4, R)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	Fn1753(m, b+88)
	a = m.M
	en = *(*int32)(unsafe.Add(a, uint32(b)+184))
	eo = *(*int32)(unsafe.Add(a, uint32(b)+188))
	ep = *(*int32)(unsafe.Add(a, uint32(b)+192))
	s = ep
	y = eo
	ag = en
	goto i
p:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cY
	goto o
d:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bf
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bg
	cY = bh
	goto p
al:
	cL = 0
	if l != 0 {
		goto am
	}
	bf = cL
	bg = c
	bh = h
	goto d
q:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cK
	ed = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if ed == 0 {
		goto an
	}
	m.Env.Free(m, v)
	a = m.M
an:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	goto o
r:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cI
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cH
	cK = cJ
	goto q
ao:
	if v == 0 {
		goto al
	}
	aV = c
	J = c
	aW = l
	cs = k
	K = h
	aa = l
	ab = 1
	aX = 4
	aY = h
ap:
	if aa == 0 {
		aZ = aW
		goto s
	}
	if J == i {
		goto aq
	}
	ct = J + 4
	cv = ct
	cw = J
	cx = aW
	a0 = ct
	a1 = aa
	a2 = K
	cy = aY
ar:
	d4 = *(*int32)(unsafe.Add(a, uint32(cw)))
	d5 = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if ab != d5 {
		a7 = cs
		goto t
	}
	ac = b + 184
	cz = 2
	if a1 != 0 {
		goto as
	}
	cA = 0
at:
	cB = int32(uint32(w-a2)>>(uint(cz)%32)) + cA + 1
	cC = 4
	d6 = m.G0
	q = d6 - 16
	m.G0 = q
	a3 = cB + ab
	if uint32(cB) <= uint32(a3) {
		goto au
	}
	cD = 0
	Fn257(m, cD, cD)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
af:
	if bU != 0 {
		goto ao
	}
	S = c
	E = c
	aA = l
	bV = k
	F = h
	aB = l
	T = 1
	aC = 4
	U = h
av:
	if aB == 0 {
		V = aA
		goto aw
	}
	if E != i {
		goto ax
	}
	V = 0
aw:
	if v != 0 {
		goto ay
	}
	bf = V
	bg = S
	bh = U
	goto d
u:
	dM = *(*int32)(unsafe.Add(a, uint32(bZ)))
	dN = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if T != dN {
		aK = bV
		goto v
	}
	W = b + 184
	b2 = 1
	if v != 0 {
		goto az
	}
	b3 = b2
aA:
	if aE != 0 {
		goto aB
	}
	b4 = 0
aC:
	b5 = b3 + b4
	b6 = 4
	dO = m.G0
	n = dO - 16
	m.G0 = n
	aG = b5 + T
	if uint32(b5) <= uint32(aG) {
		goto aD
	}
	b7 = 0
	Fn257(m, b7, b7)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ax:
	bX = E + 4
	bY = bX
	bZ = E
	b0 = aA
	aD = bX
	aE = aB
	aF = F
	b1 = U
	goto u
ay:
	if F == w {
		cH = S
		cI = V
		cJ = U
		goto r
	}
	bW = F + 4
	bY = S
	bZ = F
	b0 = V
	aD = E
	aE = 0
	aF = bW
	b1 = bW
	goto u
v:
	*(*int32)(unsafe.Add(a, uint32(aK+aC))) = dM
	ca = T + 1
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = ca
	S = bY
	E = aD
	aA = b0
	bV = aK
	F = aF
	aB = aE
	T = ca
	aC = aC + 4
	U = b1
	goto av
az:
	b3 = int32(uint32(w-aF)>>2) + b2
	goto aA
aB:
	b4 = int32(uint32(i-aD) >> 2)
	goto aC
aE:
	dU = *(*int32)(unsafe.Add(a, uint32(b)+188))
	aK = dU
	goto v
aD:
	aH = 4
	b8 = *(*int32)(unsafe.Add(a, uint32(W)))
	dP = *(*int32)(unsafe.Add(a, uint32(W)+4))
	b9 = b8 << 1
	if uint32(aG) < uint32(b9) {
		goto aF
	}
	aI = aG
aG:
	if uint32(aI) < uint32(aH) {
		goto aH
	}
	aJ = aI
aI:
	Fn259(m, n+aH, b8, dP, aJ, b6, b6)
	a = m.M
	dQ = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if dQ != 1 {
		goto aJ
	}
	dR = *(*int32)(unsafe.Add(a, uint32(n)+8))
	dS = *(*int32)(unsafe.Add(a, uint32(n)+12))
	Fn257(m, dR, dS)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aF:
	aI = b9
	goto aG
aH:
	aJ = aH
	goto aI
aJ:
	dT = *(*int32)(unsafe.Add(a, uint32(n)+8))
	*(*int32)(unsafe.Add(a, uint32(W))) = aJ
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = dT
	m.G0 = n + 16
	goto aE
w:
	dV = *(*int32)(unsafe.Add(a, uint32(cg)))
	dW = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if H != dW {
		aU = cb
		goto x
	}
	Z = b + 184
	cj = 1
	if v != 0 {
		goto aK
	}
	ck = cj
aL:
	if aN != 0 {
		goto aM
	}
	cl = 0
aN:
	cm = ck + cl
	cn = 4
	dX = m.G0
	p = dX - 16
	m.G0 = p
	aQ = cm + H
	if uint32(cm) <= uint32(aQ) {
		goto aO
	}
	co = 0
	Fn257(m, co, co)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = x
	cf = o + 4
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cf
	cg = o
	ch = e
	aN = x
	aO = I
	aP = cf
	ci = Y
	goto w
n:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aM
	cd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cd
	if v == cd {
		cY = Y
		goto p
	}
	if I == w {
		cK = Y
		goto q
	}
	ce = I + 4
	cg = I
	ch = aM
	aN = 0
	aO = ce
	aP = o
	ci = ce
	goto w
ah:
	aM = e + 12
	goto n
x:
	*(*int32)(unsafe.Add(a, uint32(aU+H<<2))) = dV
	cr = H + 1
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = cr
	o = aP
	e = ch
	x = aN
	cb = aU
	H = cr
	I = aO
	Y = ci
	goto l
aK:
	ck = int32(uint32(w-aO)>>2) + cj
	goto aL
aM:
	cl = int32(uint32(G-aP) >> 2)
	goto aN
aP:
	d3 = *(*int32)(unsafe.Add(a, uint32(b)+188))
	aU = d3
	goto x
aO:
	aR = 4
	cp = *(*int32)(unsafe.Add(a, uint32(Z)))
	dY = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	cq = cp << 1
	if uint32(aQ) < uint32(cq) {
		goto aQ
	}
	aS = aQ
aR:
	if uint32(aS) < uint32(aR) {
		goto aS
	}
	aT = aS
aT:
	Fn259(m, p+aR, cp, dY, aT, cn, cn)
	a = m.M
	dZ = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if dZ != 1 {
		goto aU
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(p)+8))
	d1 = *(*int32)(unsafe.Add(a, uint32(p)+12))
	Fn257(m, d0, d1)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aQ:
	aS = cq
	goto aR
aS:
	aT = aR
	goto aT
aU:
	d2 = *(*int32)(unsafe.Add(a, uint32(p)+8))
	*(*int32)(unsafe.Add(a, uint32(Z))) = aT
	*(*int32)(unsafe.Add(a, uint32(Z)+4)) = d2
	m.G0 = p + 16
	goto aP
s:
	if K == w {
		cH = aV
		cI = aZ
		cJ = aY
		goto r
	}
	cu = K + 4
	cv = aV
	cw = K
	cx = aZ
	a0 = J
	a1 = 0
	a2 = cu
	cy = cu
	goto ar
aq:
	m.Env.Free(m, aa)
	a = m.M
	aZ = 0
	goto s
t:
	*(*int32)(unsafe.Add(a, uint32(a7+aX))) = d4
	cG = ab + 1
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = cG
	aV = cv
	J = a0
	aW = cx
	cs = a7
	K = a2
	aa = a1
	ab = cG
	aX = aX + 4
	aY = cy
	goto ap
as:
	cA = int32(uint32(i-a0) >> (uint(cz) % 32))
	goto at
aV:
	ec = *(*int32)(unsafe.Add(a, uint32(b)+188))
	a7 = ec
	goto t
au:
	a4 = 4
	cE = *(*int32)(unsafe.Add(a, uint32(ac)))
	d7 = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	cF = cE << 1
	if uint32(a3) < uint32(cF) {
		goto aW
	}
	a5 = a3
aX:
	if uint32(a5) < uint32(a4) {
		goto aY
	}
	a6 = a5
aZ:
	Fn259(m, q+a4, cE, d7, a6, cC, cC)
	a = m.M
	d8 = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if d8 != 1 {
		goto a0
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(q)+8))
	ea = *(*int32)(unsafe.Add(a, uint32(q)+12))
	Fn257(m, d9, ea)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aW:
	a5 = cF
	goto aX
aY:
	a6 = a4
	goto aZ
a0:
	eb = *(*int32)(unsafe.Add(a, uint32(q)+8))
	*(*int32)(unsafe.Add(a, uint32(ac))) = a6
	*(*int32)(unsafe.Add(a, uint32(ac)+4)) = eb
	m.G0 = q + 16
	goto aV
am:
	if c != i {
		goto a1
	}
	cX = c
a2:
	m.Env.Free(m, l)
	a = m.M
	bf = cL
	bg = cX
	bh = h
	goto d
a1:
	ad = 0
	cM = k
	a8 = 1
	a9 = i - c + -4
	ae = az
a3:
	ee = *(*int32)(unsafe.Add(a, uint32(c+ad)))
	if a8 != ae {
		be = cM
		cS = ae
		goto y
	}
	af = b + 184
	cN = int32(uint32(a9)>>2) + 1
	cO = 4
	ef = m.G0
	r = ef - 16
	m.G0 = r
	ba = cN + ae
	if uint32(cN) <= uint32(ba) {
		goto a4
	}
	cP = 0
	Fn257(m, cP, cP)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a5:
	cX = cW
	goto a2
y:
	cT = 4
	*(*int32)(unsafe.Add(a, uint32(be+ad+cT))) = ee
	cU = a8 + 1
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = cU
	cV = ad + cT
	cW = c + cV
	if cW != i {
		ad = cV
		cM = be
		a8 = cU
		a9 = a9 + -4
		ae = cS
		goto a3
	}
	goto a5
a6:
	el = *(*int32)(unsafe.Add(a, uint32(b)+188))
	em = *(*int32)(unsafe.Add(a, uint32(b)+184))
	be = el
	cS = em
	goto y
a4:
	bb = 4
	cQ = *(*int32)(unsafe.Add(a, uint32(af)))
	eg = *(*int32)(unsafe.Add(a, uint32(af)+4))
	cR = cQ << 1
	if uint32(ba) < uint32(cR) {
		goto a7
	}
	bc = ba
a8:
	if uint32(bc) < uint32(bb) {
		goto a9
	}
	bd = bc
ba:
	Fn259(m, r+bb, cQ, eg, bd, cO, cO)
	a = m.M
	eh = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if eh != 1 {
		goto bb
	}
	ei = *(*int32)(unsafe.Add(a, uint32(r)+8))
	ej = *(*int32)(unsafe.Add(a, uint32(r)+12))
	Fn257(m, ei, ej)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a7:
	bc = cR
	goto a8
a9:
	bd = bb
	goto ba
bb:
	ek = *(*int32)(unsafe.Add(a, uint32(r)+8))
	*(*int32)(unsafe.Add(a, uint32(af))) = bd
	*(*int32)(unsafe.Add(a, uint32(af)+4)) = ek
	m.G0 = r + 16
	goto a6
ad:
	eu = *(*int32)(unsafe.Add(a, uint32(y)))
	if ag == 0 {
		goto bc
	}
	m.Env.Free(m, y)
	a = m.M
bc:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = eu
	goto a
ac:
	ai = m.Env.Malloc(m, int32(8))
	a = m.M
	if ai == 0 {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(ai)+4)) = 52
	bl = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(bl)
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = ai
	c8 = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = c8
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(bl)
	*(*int32)(unsafe.Add(a, uint32(l0))) = c8
	c9 = m.G1
	*(*int32)(unsafe.Add(a, uint32(ai))) = c9 + 59788
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = c9 + 493600
	if ag == bl {
		goto a
	}
	m.Env.Free(m, y)
	a = m.M
	goto a
}
func Fn1675(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var bi, b, bj, j, r, X, p, k, h, A, Y, s, bk, B, bl, bm int32
	var bn, Z, l, bo, bp, e, d, f, bq, br, bs, bt, bu, bv, bw, aa int32
	var t, C, bx, ab, ac, ad, ae, u, af, ag, ah, ai, aj, ak, D, q int32
	var E, by, al, F, bz, bA, bB, am, an, bC, G, bD, bE, bF, v, H int32
	var bG, bH, bI, ao, bJ, bK, bL, bM, bN, ap, I, bO, bP, bQ, aq, bR int32
	var bS, ar, bT, J, as, bU, bV, bW, at, bX, bY, w, bZ, au, b0, n int32
	var b1, b2, av, b3, b4, b5, aw, K, o, b6, c, L, b7, b8, b9, ax int32
	var N, ca, cb, cc, ay, cd, ce, cf, cg, az, ch, ci, cj, x, aA, aB int32
	var aC, ck, O, aD, P, cl, aE, aF, cm, g, aG, cn, aH, aI, aJ, co int32
	var aK, aL, aM, cp, aN, aO, aP, cq, aQ, aR, i, aS, aT, cr, Q, aU int32
	var cs, y, R, aV, aW, S, T, aX, aY, U, aZ, a0, V, a1, a2, a3 int32
	var ct, cu, a4, a5 int32
	var a6, a7, a8, a9, ba, bb, cv, cw, cx, cy, cz, cA, cB, cC, cD, cE int64
	var cF, cG, cH, cI, cJ, cK, cL, cM, cN, cO, cP, cQ, cR, cS, cT, cU int64
	var cV, cW, cX, cY, cZ, c0, c1, c2, c3, c4, c5, c6, c7, c8, c9, da int64
	var db, dc, dd, de, df, dg, dh, di, dj, dk, dl, dm, dn, do, bc, bd int64
	var be, bf, dp, W, dq, bg, bh, z int64
	bi = m.G0
	b = bi - 512
	m.G0 = b
	bj = m.G1
	Fn1754(m, b+120, l1, bj+43233, 14)
	a = m.M
	j = b + 136
	r = *(*int32)(unsafe.Add(a, uint32(b)+132))
	X = *(*int32)(unsafe.Add(a, uint32(b)+128))
	p = *(*int32)(unsafe.Add(a, uint32(b)+124))
	k = *(*int32)(unsafe.Add(a, uint32(b)+120))
	h = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if h != -1 {
		goto p
	}
	a6 = *(*int64)(unsafe.Add(a, uint32(j)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(j)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = a7
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = a6
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = a7
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = r
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = X
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
b:
	m.G0 = b + 512
	return
q:
	Fn2748(m, 8, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	a8 = *(*int64)(unsafe.Add(a, uint32(j)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(j)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(j)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(j)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bb
	A = *(*int32)(unsafe.Add(a, uint32(b)+168))
	Y = *(*int32)(unsafe.Add(a, uint32(b)+172))
	cv = *(*int64)(unsafe.Add(a, uint32(b)+176))
	s = *(*int32)(unsafe.Add(a, uint32(b)+188))
	bk = *(*int32)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bb
	B = m.G1
	cw = *(*int64)(unsafe.Add(a, uint32(B)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+468)) = cw
	bl = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = b + 511
	if bl != 2 {
		goto r
	}
	Z = B + 509280
s:
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	bo = *(*int32)(unsafe.Add(a, uint32(Z)))
	Fn1091(m, b+120, l, bo)
	a = m.M
	bp = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if bp != 1 {
		goto t
	}
	cx = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cA
	if h != 0 {
		goto f
	}
g:
	if A == -1 {
		goto b
	}
	if p == 0 {
		goto h
	}
	if r == 0 {
		goto u
	}
	dp = *(*int64)(unsafe.Add(a, uint32(k)))
	S = k
	T = k + 8
	aX = r
	W = (dp ^ -1) & -9187201950435737472
v:
	if W != 0 {
		V = S
		a1 = T
		z = W
		goto w
	}
	aY = S
	U = T
x:
	aZ = U + 8
	a0 = aY + -96
	dq = *(*int64)(unsafe.Add(a, uint32(U)))
	bg = -9187201950435737472
	bh = dq & bg
	if bh == bg {
		aY = a0
		U = aZ
		goto x
	}
	V = a0
	a1 = aZ
	z = bh ^ -9187201950435737472
w:
	a2 = 0
	a3 = V + (a2-int32(uint32(base.I32_wrap_i64(base.I64_ctz(z)))>>3))*12
	ct = *(*int32)(unsafe.Add(a, uint32(a3+-12)))
	if ct == a2 {
		goto y
	}
	cu = *(*int32)(unsafe.Add(a, uint32(a3+-8)))
	m.Env.Free(m, cu)
	a = m.M
y:
	a4 = aX + -1
	if a4 != 0 {
		S = V
		T = a1
		aX = a4
		W = (z + -1) & z
		goto v
	}
u:
	a5 = p * 12 & -8
	if a5+p == -25 {
		goto h
	}
	m.Env.Free(m, k-a5+-16)
	a = m.M
h:
	if A == 0 {
		goto b
	}
	m.Env.Free(m, Y)
	a = m.M
	goto b
r:
	bm = m.G1
	bn = Fn272(m, bm+509276, b+464)
	a = m.M
	Z = bn
	goto s
f:
	m.Env.Free(m, s)
	a = m.M
	goto g
t:
	e = *(*int32)(unsafe.Add(a, uint32(b)+132))
	d = *(*int32)(unsafe.Add(a, uint32(b)+128))
	f = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if f == -1 {
		goto a
	}
	if 7 < uint32(e) {
		goto z
	}
	if e == 0 {
		goto a
	}
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if bq == 44 {
		goto c
	}
	if e == 1 {
		goto a
	}
	br = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if br == 44 {
		goto c
	}
	if e == 2 {
		goto a
	}
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	if bs == 44 {
		goto c
	}
	if e == 3 {
		goto a
	}
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(d)+3)))
	if bt == 44 {
		goto c
	}
	if e == 4 {
		goto a
	}
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if bu == 44 {
		goto c
	}
	if e == 5 {
		goto a
	}
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(d)+5)))
	if bv == 44 {
		goto c
	}
	if e == 6 {
		goto a
	}
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(d)+6)))
	if bw != 44 {
		goto a
	}
c:
	y = m.Env.Malloc(m, int32(8))
	a = m.M
	if y == 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = 58
	R = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(R)
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = y
	aV = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = aV
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(R)
	*(*int32)(unsafe.Add(a, uint32(l0))) = aV
	aW = m.G1
	*(*int32)(unsafe.Add(a, uint32(y))) = aW + 64441
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = aW + 493600
	if f == R {
		goto A
	}
	m.Env.Free(m, d)
	a = m.M
A:
	if h == 0 {
		goto g
	}
	goto f
a:
	F = m.G1
	cB = *(*int64)(unsafe.Add(a, uint32(F)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+124)) = cB
	bz = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = b + 511
	if bz != 2 {
		goto B
	}
	am = F + 502540
C:
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	Fn973(m, b+120, l, an)
	a = m.M
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(b)+120)))
	if bC != 1 {
		goto D
	}
	cC = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = cF
E:
	bc = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+50)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+58)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+66)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+74)) = bf
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = bf
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = be
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = bd
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bc
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	if 4294967293 < uint32(f+-1) {
		goto F
	}
	m.Env.Free(m, d)
	a = m.M
F:
	if h != 0 {
		goto f
	}
	goto g
z:
	aa = (d + 3) & -4
	if aa == d {
		goto G
	}
	t = aa - d
	C = 0
H:
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(d+C))))
	if bx == 44 {
		goto c
	}
	ab = C + 1
	if t != ab {
		C = ab
		goto H
	}
	ac = e + -8
	if uint32(ac) < uint32(t) {
		q = t
		goto i
	}
	ad = t
	ae = ac
I:
	u = ad
J:
	af = 16843008
	ag = d + u
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	ai = 741092396
	aj = *(*int32)(unsafe.Add(a, uint32(ag+4)))
	ak = -2139062144
	if (af-(ah^ai)|ah)&(af-(aj^ai)|aj)&ak != ak {
		q = u
		goto i
	}
	D = u + 8
	if uint32(D) <= uint32(ae) {
		u = D
		goto J
	}
	q = D
i:
	if e == q {
		goto a
	}
	E = 0
K:
	by = int32(*(*uint8)(unsafe.Add(a, uint32(d+q+E))))
	if by == 44 {
		goto c
	}
	al = E + 1
	if e-q != al {
		E = al
		goto K
	}
	goto a
G:
	ad = 0
	ae = e + -8
	goto I
B:
	bA = m.G1
	bB = Fn272(m, bA+502536, b+120)
	a = m.M
	am = bB
	goto C
D:
	G = int32(*(*uint8)(unsafe.Add(a, uint32(b)+121)))
	if l2 == 0 {
		v = G
		goto j
	}
	if G&255 != 2 {
		v = G
		goto j
	}
	bD = *(*int32)(unsafe.Add(a, uint32(l2)))
	Fn973(m, b+464, bD, an)
	a = m.M
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(b)+464)))
	if bE != 0 {
		goto E
	}
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(b)+465)))
	v = bF
j:
	H = m.G1
	cG = *(*int64)(unsafe.Add(a, uint32(H)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+468)) = cG
	bG = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = b + 511
	if bG != 2 {
		goto L
	}
	ao = H + 509344
M:
	bJ = *(*int32)(unsafe.Add(a, uint32(ao)))
	Fn1125(m, b+120, l, bJ)
	a = m.M
	bK = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if bK != 1 {
		goto N
	}
	cH = *(*int64)(unsafe.Add(a, uint32(b)+132))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(b)+140))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+148))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = cJ
	bL = *(*int32)(unsafe.Add(a, uint32(b)+156))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = bL
	bM = *(*int32)(unsafe.Add(a, uint32(b)+128))
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = bM
	if 4294967293 < uint32(f+-1) {
		goto O
	}
	m.Env.Free(m, d)
	a = m.M
O:
	if h != 0 {
		goto f
	}
	goto g
L:
	bH = m.G1
	bI = Fn272(m, bH+509340, b+464)
	a = m.M
	ao = bI
	goto M
N:
	bN = *(*int32)(unsafe.Add(a, uint32(b)+128))
	ap = *(*int32)(unsafe.Add(a, uint32(b)+124))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = k
	cK = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = cN
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = cv
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = A
	I = m.G1
	cO = *(*int64)(unsafe.Add(a, uint32(I)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(a, uint32(b)+468)) = cO
	bO = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[50])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = b + 511
	if bO != 2 {
		goto P
	}
	aq = I + 509296
Q:
	bR = *(*int32)(unsafe.Add(a, uint32(aq)))
	Fn973(m, b+344, l, bR)
	a = m.M
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(b)+344)))
	if bS != 1 {
		goto R
	}
	cP = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cS
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	ar = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if ar == -1 {
		goto k
	}
	Fn511(m, b+120)
	a = m.M
	if ar == 0 {
		goto k
	}
	bT = *(*int32)(unsafe.Add(a, uint32(b)+172))
	m.Env.Free(m, bT)
	a = m.M
k:
	if 4294967293 < uint32(f+-1) {
		goto S
	}
	m.Env.Free(m, d)
	a = m.M
S:
	if h != 0 {
		goto l
	}
	goto b
P:
	bP = m.G1
	bQ = Fn272(m, bP+509292, b+464)
	a = m.M
	aq = bQ
	goto Q
l:
	m.Env.Free(m, s)
	a = m.M
	goto b
R:
	J = m.G1
	as = int32(*(*uint8)(unsafe.Add(a, uint32(b)+345)))
	cT = *(*int64)(unsafe.Add(a, uint32(J)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+468)) = cT
	bU = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = b + 511
	if bU != 2 {
		goto T
	}
	at = J + 509312
U:
	bX = *(*int32)(unsafe.Add(a, uint32(at)))
	Fn1755(m, b+384, l, bX)
	a = m.M
	bY = int32(*(*uint16)(unsafe.Add(a, uint32(b)+384)))
	if bY != 1 {
		goto V
	}
	cU = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cX
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	if uint32(f+-1) < 4294967294 {
		goto m
	}
n:
	Fn1506(m, b+120)
	a = m.M
	if h == 0 {
		goto b
	}
	goto l
T:
	bV = m.G1
	bW = Fn272(m, bV+509308, b+464)
	a = m.M
	at = bW
	goto U
W:
	b5 = *(*int32)(unsafe.Add(a, uint32(b)+476))
	aw = *(*int32)(unsafe.Add(a, uint32(b)+472))
	K = *(*int32)(unsafe.Add(a, uint32(b)+468))
	o = b + 424
	b6 = m.G0
	c = b6 - 96
	m.G0 = c
	L = m.G1
	c3 = *(*int64)(unsafe.Add(a, uint32(L)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(c)+52)) = c3
	b7 = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = c + 95
	if b7 != 2 {
		goto X
	}
	ax = L + 503308
Y:
	N = m.G1
	c4 = *(*int64)(unsafe.Add(a, uint32(N)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(c)+52)) = c4
	ca = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = c + 95
	if ca != 2 {
		goto Z
	}
	ay = N + 503324
aa:
	cd = *(*int32)(unsafe.Add(a, uint32(ay)))
	ce = *(*int32)(unsafe.Add(a, uint32(l1)))
	cf = *(*int32)(unsafe.Add(a, uint32(ax)))
	Fn973(m, c+48, ce, cf)
	a = m.M
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(c)+48)))
	if cg != 1 {
		goto ab
	}
	c5 = *(*int64)(unsafe.Add(a, uint32(c)+80))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(c)+72))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(c)+64))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(c)+56))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = c8
ac:
	c9 = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(o)+32)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(o)+24)) = da
	db = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(o)+16)) = db
	dc = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = dc
	aC = 1
ad:
	*(*uint8)(unsafe.Add(a, uint32(o))) = uint8(aC)
	m.G0 = c + 96
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(b)+424)))
	if ck != 1 {
		goto ae
	}
	dd = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = de
	df = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = df
	dg = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dg
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	if h == 0 {
		goto af
	}
	m.Env.Free(m, s)
	a = m.M
af:
	if 4294967293 < uint32(K+-1) {
		goto ag
	}
	m.Env.Free(m, aw)
	a = m.M
ag:
	if 4294967293 < uint32(f+-1) {
		goto ah
	}
	m.Env.Free(m, d)
	a = m.M
ah:
	Fn1506(m, b+120)
	a = m.M
	goto b
m:
	m.Env.Free(m, d)
	a = m.M
	goto n
V:
	w = m.G1
	bZ = int32(*(*uint16)(unsafe.Add(a, uint32(b)+388)))
	au = int32(*(*uint16)(unsafe.Add(a, uint32(b)+386)))
	b0 = m.G0
	n = b0 - 16
	m.G0 = n
	cY = *(*int64)(unsafe.Add(a, uint32(w)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(n)+4)) = cY
	b1 = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(n))) = n + 15
	if b1 != 2 {
		goto ai
	}
	av = w + 509328
aj:
	m.G0 = n + 16
	b3 = *(*int32)(unsafe.Add(a, uint32(av)))
	Fn1091(m, b+464, l, b3)
	a = m.M
	b4 = *(*int32)(unsafe.Add(a, uint32(b)+464))
	if b4 != 1 {
		goto W
	}
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c2
	if 4294967294 <= uint32(f+-1) {
		goto n
	}
	goto m
ai:
	b2 = Fn272(m, w+509324, n)
	a = m.M
	av = b2
	goto aj
X:
	b8 = m.G1
	b9 = Fn272(m, b8+503304, c+48)
	a = m.M
	ax = b9
	goto Y
Z:
	cb = m.G1
	cc = Fn272(m, cb+503320, c+48)
	a = m.M
	ay = cc
	goto aa
ab:
	az = int32(*(*uint8)(unsafe.Add(a, uint32(c)+49)))
	if az != 2 {
		x = az
		goto o
	}
	if l2 == 0 {
		x = 2
		goto o
	}
	ch = *(*int32)(unsafe.Add(a, uint32(l2)))
	Fn973(m, c+8, ch, cd)
	a = m.M
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if ci != 0 {
		goto ac
	}
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	x = cj
o:
	aA = 0
	if x&255 == 2 {
		goto ak
	}
	aB = x
al:
	*(*uint8)(unsafe.Add(a, uint32(o)+1)) = uint8(aB)
	aC = aA
	goto ad
ak:
	aB = aA
	goto al
ae:
	if v&255 == 2 {
		goto am
	}
	O = v
an:
	*(*uint8)(unsafe.Add(a, uint32(b)+336)) = uint8(O)
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = bN
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = ap
	dh = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = di
	dj = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = dk
	dl = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = dm
	dn = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = dn
	do = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = do
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(b)+425)))
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = f
	if as == 2 {
		goto ao
	}
	P = as
ap:
	*(*uint8)(unsafe.Add(a, uint32(b)+337)) = uint8(P)
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = e
	*(*uint16)(unsafe.Add(a, uint32(b)+334)) = uint16(bZ)
	*(*uint16)(unsafe.Add(a, uint32(b)+332)) = uint16(au)
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = aw
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = b5
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = bk
	*(*uint8)(unsafe.Add(a, uint32(b)+338)) = uint8(aD)
	if ap != 0 {
		goto e
	}
	if f != -1 {
		goto e
	}
	if au&65535 != 0 {
		goto e
	}
	cl = *(*int32)(unsafe.Add(a, uint32(b)+280))
	if cl != -1 {
		goto e
	}
	if P&1 != 0 {
		goto e
	}
	if K != -1 {
		goto e
	}
	aE = 1
	aF = aD & aE
	cm = m.G0
	g = cm - 16
	m.G0 = g
	if O&aE != 0 {
		goto aq
	}
	if aF != 0 {
		goto ar
	}
	aG = m.G1
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(aG)+uint32(_consts[59]))))
	if cn == 3 {
		i = aG + 500120
		goto d
	}
	aH = m.G1
	aI = aH + 500120
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = aI
	Fn1058(m, aH+500124, g+12)
	a = m.M
	i = aI
d:
	m.G0 = g + 16
	aS = *(*int32)(unsafe.Add(a, uint32(i)))
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aT + 1
	if aT < 0 {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	cr = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = cr
	Fn1405(m, b+224)
	a = m.M
	goto b
am:
	O = 0
	goto an
ao:
	P = 0
	goto ap
e:
	Q = 120
	aU = Fn289(m, 8, Q)
	a = m.M
	base.MemoryCopy(m, aU, b+224, Q)
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 62
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aU
	cs = Fn1054(m, b+Q)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = cs
	goto b
aq:
	if aF != 0 {
		goto at
	}
	aM = m.G1
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(aM)+uint32(_consts[60]))))
	if cp == 3 {
		i = aM + 500128
		goto d
	}
	aN = m.G1
	aO = aN + 500128
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = aO
	Fn1058(m, aN+500132, g+12)
	a = m.M
	i = aO
	goto d
ar:
	aJ = m.G1
	co = int32(*(*uint8)(unsafe.Add(a, uint32(aJ)+uint32(_consts[61]))))
	if co == 3 {
		i = aJ + 500152
		goto d
	}
	aK = m.G1
	aL = aK + 500152
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = aL
	Fn1058(m, aK+500156, g+12)
	a = m.M
	i = aL
	goto d
at:
	aP = m.G1
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(aP)+uint32(_consts[62]))))
	if cq == 3 {
		i = aP + 500160
		goto d
	}
	aQ = m.G1
	aR = aQ + 500160
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = aR
	Fn1058(m, aQ+500164, g+12)
	a = m.M
	i = aR
	goto d
as:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1937(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var bK, b, bL, ad, ae, bM, F, af, bN, bO, ag, c, l, n, ah, ai int32
	var aj, ak, o, bP, bQ, bR, bS, bT, f, al, bU, bV, G, bW, am, an int32
	var ao, ap, aq, bX, ar, as, p, bY, bZ, b0, q, b1, r, H, s, i int32
	var b2, at, au, t, av, aw, ax, u, v, w, b3, b4, b5, b6, x, y int32
	var ay, z, b7, b8, b9, ca, I, cb, az, aA, aB, aC, cc, cd, aD, aE int32
	var aF, aG, A, ce, cf, B, cg, C, ch, ci, cj, ck, cl, cm, cn, aH int32
	var g, d, aI, co, J, K, L, N, aJ, aK, aL, O, P, Q, R, aM int32
	var aN, S, j, h, e, aO, cp, T, U, V, W, aP, aQ, aR, X, Y int32
	var Z, aa, aS, aT, ab, k, cq, D, cr, cs, ct, cu, cv, cw, cx, E int32
	var cy, cz, cA, cB, cC, cD, aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3 int32
	var cE, cF, cG, cH, cI, cJ, a4, a5, a6, a7, cK, cL, cM, cN, cO, cP int64
	var cQ, cR, cS, cT, cU, cV, cW, cX, a8, a9, ba, bb, bc, bd, be, bf int64
	var bg, bh, bi, bj, cY, bk, bl, bm, ac, cZ, bn, bo, bp, c0, c1, bq int64
	var br, bs, bt, c2, c3, c4, c5, bu, bv, bw, bx, c6, c7, c8, c9, by int64
	var bz, bA, bB, da, db, dc, dd, bC, bD, bE, bF, de, df, dg, dh, bG int64
	var bH, bI, bJ, di, dj, dk, dl int64
	bK = m.G0
	b = bK - 240
	m.G0 = b
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+80)))
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+14)))
	if ad == 2 {
		goto v
	}
	ae = ad
w:
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+81)))
	Fn1772(m, b+112, l2, ae&3, bM)
	a = m.M
	cE = *(*int64)(unsafe.Add(a, uint32(b)+116))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(b)+124))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = cF
	F = int32(*(*uint8)(unsafe.Add(a, uint32(b)+132)))
	af = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if af == -1 {
		goto x
	}
	bN = *(*int32)(unsafe.Add(a, uint32(b)+148))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = bN
	cG = *(*int64)(unsafe.Add(a, uint32(b)+141))
	*(*int64)(unsafe.Add(a, uint32(l0)+29)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(b)+133))
	*(*int64)(unsafe.Add(a, uint32(l0)+21)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = cJ
	*(*uint8)(unsafe.Add(a, uint32(l0)+20)) = uint8(F)
	*(*int32)(unsafe.Add(a, uint32(l0))) = af
a:
	m.G0 = b + 240
	return
v:
	ae = bL
	goto w
x:
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+38)))
	switch bO {
	default:
	case 1:
		goto y
	case 2:
		ag = F
		goto o
	}
p:
	c = *(*int32)(unsafe.Add(a, uint32(b)+224))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(b)+236)))
	if 1 < uint32(l) {
		goto z
	}
	n = 0
A:
	switch n {
	default:
	case 1:
		goto B
	case 2:
		goto C
	}
	if 2 <= uint32(l) {
		goto f
	}
	ak = 1
	if l&ak != 0 {
		goto D
	}
	o = -1
E:
	bP = *(*int32)(unsafe.Add(a, uint32(b)+228))
	bQ = *(*int32)(unsafe.Add(a, uint32(b)+232))
	Fn1346(m, b+112, c*o, bP*o, bQ*o)
	a = m.M
	bR = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if bR != 0 {
		goto F
	}
	bS = *(*int32)(unsafe.Add(a, uint32(b)+116))
	f = bS
G:
	al = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+76)))
	if al == 255 {
		goto j
	}
	Fn478(m, b+152, b+224)
	a = m.M
	bU = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if bU == 0 {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	cO = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+116)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+124)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+132)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+140)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = cV
	bV = *(*int32)(unsafe.Add(a, uint32(b)+144))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = bV
b:
	aU = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aU {
		goto q
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aV
	if aV != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
q:
	switch n {
	case 0:
		goto a
	case 1:
		goto I
	default:
	}
	aW = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aW {
		goto a
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aX
	if aX != 0 {
		goto a
	}
r:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto a
o:
	*(*uint8)(unsafe.Add(a, uint32(l3)+38)) = uint8(ag)
	goto p
y:
	if F&255 != 0 {
		goto p
	}
	ag = 0
	goto o
f:
	f = c
	goto G
s:
	*(*int32)(unsafe.Add(a, uint32(c))) = aj + 1
	goto f
C:
	ai = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741824 <= ai {
		goto f
	}
	aj = ai
	goto s
B:
	ah = *(*int32)(unsafe.Add(a, uint32(c)))
	if ah < 1073741824 {
		aj = ah
		goto s
	}
	goto f
z:
	n = l + -1
	goto A
D:
	o = ak
	goto E
F:
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a7
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+116)) = a7
	cK = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = cK
	*(*int64)(unsafe.Add(a, uint32(b)+124)) = a6
	cL = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = cL
	*(*int64)(unsafe.Add(a, uint32(b)+132)) = a5
	cM = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = cM
	*(*int64)(unsafe.Add(a, uint32(b)+140)) = a4
	cN = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = cN
	bT = *(*int32)(unsafe.Add(a, uint32(b)+144))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = bT
	goto a
t:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto a
J:
	a2 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a2 {
		goto a
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a3
	if a3 != 0 {
		goto a
	}
	goto t
K:
	a0 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a0 {
		goto a
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a1
	if a1 == 0 {
		goto t
	}
	goto a
L:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(e)+12)))
	if cx != 0 {
		goto M
	}
	E = -1
N:
	cy = *(*int32)(unsafe.Add(a, uint32(e)))
	cz = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cA = *(*int32)(unsafe.Add(a, uint32(e)+8))
	Fn1346(m, b+112, E*cy, E*cz, cA*E)
	a = m.M
	cB = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if cB != 1 {
		goto O
	}
	bG = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bJ
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+116)) = bJ
	di = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = di
	*(*int64)(unsafe.Add(a, uint32(b)+124)) = bI
	dj = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = dj
	*(*int64)(unsafe.Add(a, uint32(b)+132)) = bH
	dk = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = dk
	*(*int64)(unsafe.Add(a, uint32(b)+140)) = bG
	dl = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = dl
	cC = *(*int32)(unsafe.Add(a, uint32(b)+144))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = cC
	Fn983(m, b+108)
	a = m.M
	goto b
P:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(d)+12)))
	if cq != 0 {
		goto Q
	}
	D = -1
R:
	cr = *(*int32)(unsafe.Add(a, uint32(d)))
	cs = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ct = *(*int32)(unsafe.Add(a, uint32(d)+8))
	Fn1346(m, b+112, D*cr, D*cs, ct*D)
	a = m.M
	cu = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if cu != 1 {
		goto S
	}
	bC = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bF
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+116)) = bF
	de = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = de
	*(*int64)(unsafe.Add(a, uint32(b)+124)) = bE
	df = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = df
	*(*int64)(unsafe.Add(a, uint32(b)+132)) = bD
	dg = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = dg
	*(*int64)(unsafe.Add(a, uint32(b)+140)) = bC
	dh = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = dh
	cv = *(*int32)(unsafe.Add(a, uint32(b)+144))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = cv
	Fn983(m, b+108)
	a = m.M
	goto b
j:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = f
	switch n {
	case 0:
		goto a
	case 1:
		goto K
	default:
		goto J
	}
H:
	cW = *(*int64)(unsafe.Add(a, uint32(b)+164))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(b)+156))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cX
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+12)))
	if G == 2 {
		goto u
	}
	a8 = int64(*(*uint32)(unsafe.Add(a, uint32(b)+52)))
	a9 = int64(*(*uint32)(unsafe.Add(a, uint32(b)+48)))
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(b)+60)))
	if bW != 0 {
		goto T
	}
	ba = a9*-86400 - a8
	bb = ba
	bc = ba >> 63
	am = -1
U:
	bd = 0
	m.Env.X__multi3(m, b+32, bb, bc, int64(1000000), bd)
	a = m.M
	an = 1
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	be = base.I64_extend_i32_u(ao)
	ap = *(*int32)(unsafe.Add(a, uint32(l1)))
	bf = base.I64_extend_i32_u(ap)
	if G&an != 0 {
		goto V
	}
	bg = bf*-86400 - be
	bh = bg >> 63
	bi = bg
	aq = -1
W:
	bX = *(*int32)(unsafe.Add(a, uint32(b)+56))
	bj = *(*int64)(unsafe.Add(a, uint32(b)+32))
	cY = *(*int64)(unsafe.Add(a, uint32(b)+40))
	bk = 0
	m.Env.X__multi3(m, b+16, bi, bh, int64(1000000), bk)
	a = m.M
	bl = *(*int64)(unsafe.Add(a, uint32(b)+16))
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bm = base.I64_extend_i32_s(ar * aq)
	ac = bl + bm
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+24))
	bn = cZ + bm>>63 + base.I64_extend_i32_u(base.B2i32(uint64(ac) < uint64(bl)))
	if ac|bn == bk {
		goto X
	}
	bo = base.I64_extend_i32_s(bX * am)
	bp = bj + bo
	m.Env.X__modti3(m, b, bp, cY+bo>>63+base.I64_extend_i32_u(base.B2i32(uint64(bp) < uint64(bj))), ac, bn)
	a = m.M
	c0 = *(*int64)(unsafe.Add(a, uint32(b)))
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+8))
	if c0|c1 == 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = 0
	as = 1
	if G&as != 0 {
		goto Y
	}
	p = -1
Z:
	Fn1346(m, b+112, p*ap, p*ao, ar*p)
	a = m.M
	bY = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if bY != 1 {
		goto aa
	}
	bq = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bt
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+116)) = bt
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = c2
	*(*int64)(unsafe.Add(a, uint32(b)+124)) = bs
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = c3
	*(*int64)(unsafe.Add(a, uint32(b)+132)) = br
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = c4
	*(*int64)(unsafe.Add(a, uint32(b)+140)) = bq
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = c5
	bZ = *(*int32)(unsafe.Add(a, uint32(b)+144))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = bZ
	Fn983(m, b+192)
	a = m.M
	goto b
c:
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+44)))
	if I == 2 {
		goto g
	}
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(b)+60)))
	if cb != 0 {
		goto ab
	}
	if I&1 != 0 {
		goto g
	}
	az = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	aA = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if az == aA {
		goto ac
	}
	A = base.B2i32(uint32(az) < uint32(aA))
k:
	if A == 0 {
		goto h
	}
g:
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+60)))
	if cn == 2 {
		goto ad
	}
	aH = 48
	g = b + aH
	d = l1 + aH
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(d)+12)))
	co = int32(*(*uint8)(unsafe.Add(a, uint32(g)+12)))
	if co != 0 {
		goto ae
	}
	if aI&1 != 0 {
		S = 255
		goto l
	}
	J = *(*int32)(unsafe.Add(a, uint32(d)))
	K = *(*int32)(unsafe.Add(a, uint32(g)))
	if J == K {
		goto af
	}
	j = base.B2i32(uint32(K) < uint32(J)) - base.B2i32(uint32(J) < uint32(K))
d:
	if base.I32_extend8_s(j) < 0 {
		goto P
	}
ad:
	if al == 2 {
		goto j
	}
	h = b + 48
	e = l1 + 64
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(e)+12)))
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(h)+12)))
	if cp != 0 {
		goto ag
	}
	if aO&1 != 0 {
		ab = 255
		goto m
	}
	T = *(*int32)(unsafe.Add(a, uint32(e)))
	U = *(*int32)(unsafe.Add(a, uint32(h)))
	if T == U {
		goto ah
	}
	k = base.B2i32(uint32(U) < uint32(T)) - base.B2i32(uint32(T) < uint32(U))
e:
	if base.I32_extend8_s(k) < 1 {
		goto L
	}
	goto j
i:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	ay = 1
	if q&ay != 0 {
		goto ai
	}
	z = -1
aj:
	b7 = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	Fn1346(m, b+112, z*y, z*b7, x*z)
	a = m.M
	b8 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if b8 != 1 {
		goto ak
	}
	bu = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bx
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+116)) = bx
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = c6
	*(*int64)(unsafe.Add(a, uint32(b)+124)) = bw
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = c7
	*(*int64)(unsafe.Add(a, uint32(b)+132)) = bv
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = c8
	*(*int64)(unsafe.Add(a, uint32(b)+140)) = bu
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = c9
	b9 = *(*int32)(unsafe.Add(a, uint32(b)+144))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = b9
	Fn983(m, b+108)
	a = m.M
	goto b
al:
	b6 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if uint32(b6) <= uint32(t) {
		goto c
	}
	x = t
	y = i
	goto i
X:
	b4 = m.G1
	b5 = m.G1
	Fn217(m, b5+76658, 115, b4+494480)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
u:
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+28)))
	if q == 2 {
		goto c
	}
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+60)))
	if b1 != 0 {
		goto am
	}
	if q&1 != 0 {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	H = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	s = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if H == s {
		goto an
	}
	u = r
	v = H
	w = base.B2i32(uint32(H) <= uint32(s))
n:
	if w == 0 {
		x = u
		y = v
		goto i
	}
	goto c
T:
	bb = a9*86400 + a8
	bc = 0
	am = 1
	goto U
V:
	bh = bd
	bi = bf*86400 + be
	aq = an
	goto W
Y:
	p = as
	goto Z
aa:
	b0 = *(*int32)(unsafe.Add(a, uint32(b)+116))
	Fn2067(m, b+124, b0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = -2147483645
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = -2147483625
	Fn1267(m, l0, b+112, f)
	a = m.M
	goto b
ao:
	b3 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if uint32(r) <= uint32(b3) {
		goto c
	}
	x = r
	y = s
	goto i
ap:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	av = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if av == i {
		goto aq
	}
	u = t
	v = i
	w = base.B2i32(uint32(av) <= uint32(i))
	goto n
an:
	at = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	au = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if at == au {
		goto ao
	}
	u = r
	v = s
	w = base.B2i32(uint32(at) <= uint32(au))
	goto n
am:
	i = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if q&1 != 0 {
		goto ap
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	x = b2
	y = i
	goto i
aq:
	aw = *(*int32)(unsafe.Add(a, uint32(b)+52))
	ax = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if aw == ax {
		goto al
	}
	u = t
	v = i
	w = base.B2i32(uint32(aw) <= uint32(ax))
	goto n
ai:
	z = ay
	goto aj
ak:
	ca = *(*int32)(unsafe.Add(a, uint32(b)+116))
	Fn2067(m, b+76, ca)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = -2147483645
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = -2147483626
	Fn1267(m, l0, b+64, f)
	a = m.M
	goto b
h:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	B = l1 + 32
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(B)+12)))
	if cg != 0 {
		goto ar
	}
	C = -1
as:
	ch = *(*int32)(unsafe.Add(a, uint32(B)))
	ci = *(*int32)(unsafe.Add(a, uint32(B)+4))
	cj = *(*int32)(unsafe.Add(a, uint32(B)+8))
	Fn1346(m, b+112, C*ch, C*ci, cj*C)
	a = m.M
	ck = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if ck != 1 {
		goto at
	}
	by = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bB
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+116)) = bB
	da = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = da
	*(*int64)(unsafe.Add(a, uint32(b)+124)) = bA
	db = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = db
	*(*int64)(unsafe.Add(a, uint32(b)+132)) = bz
	dc = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = dc
	*(*int64)(unsafe.Add(a, uint32(b)+140)) = by
	dd = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = dd
	cl = *(*int32)(unsafe.Add(a, uint32(b)+144))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = cl
	Fn983(m, b+108)
	a = m.M
	goto b
au:
	ce = *(*int32)(unsafe.Add(a, uint32(b)+56))
	cf = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	if uint32(ce) < uint32(cf) {
		goto g
	}
	goto h
ab:
	if I&1 == 0 {
		goto h
	}
	aD = *(*int32)(unsafe.Add(a, uint32(b)+48))
	aE = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if aD == aE {
		goto av
	}
	A = base.B2i32(uint32(aD) < uint32(aE))
	goto k
ac:
	aB = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	aC = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aB != aC {
		A = base.B2i32(uint32(aB) < uint32(aC))
		goto k
	}
	cc = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	cd = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if uint32(cc) < uint32(cd) {
		goto g
	}
	goto h
av:
	aF = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aG = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if aF == aG {
		goto au
	}
	A = base.B2i32(uint32(aF) < uint32(aG))
	goto k
ar:
	C = 1
	goto as
at:
	cm = *(*int32)(unsafe.Add(a, uint32(b)+116))
	Fn2067(m, b+76, cm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = -2147483645
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = -2147483627
	Fn1267(m, l0, b+64, f)
	a = m.M
	goto b
l:
	j = S
	goto d
ae:
	aL = 1
	if aI&aL == 0 {
		S = aL
		goto l
	}
	O = *(*int32)(unsafe.Add(a, uint32(g)))
	P = *(*int32)(unsafe.Add(a, uint32(d)))
	if O == P {
		goto aw
	}
	j = base.B2i32(uint32(P) < uint32(O)) - base.B2i32(uint32(O) < uint32(P))
	goto d
af:
	L = *(*int32)(unsafe.Add(a, uint32(d)+4))
	N = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if L != N {
		j = base.B2i32(uint32(N) < uint32(L)) - base.B2i32(uint32(L) < uint32(N))
		goto d
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aK = *(*int32)(unsafe.Add(a, uint32(g)+8))
	S = base.B2i32(uint32(aK) < uint32(aJ)) - base.B2i32(uint32(aJ) < uint32(aK))
	goto l
aw:
	Q = *(*int32)(unsafe.Add(a, uint32(g)+4))
	R = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if Q != R {
		j = base.B2i32(uint32(R) < uint32(Q)) - base.B2i32(uint32(Q) < uint32(R))
		goto d
	}
	aM = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aN = *(*int32)(unsafe.Add(a, uint32(d)+8))
	j = base.B2i32(uint32(aN) < uint32(aM)) - base.B2i32(uint32(aM) < uint32(aN))
	goto d
m:
	k = ab
	goto e
ag:
	aR = 1
	if aO&aR == 0 {
		ab = aR
		goto m
	}
	X = *(*int32)(unsafe.Add(a, uint32(h)))
	Y = *(*int32)(unsafe.Add(a, uint32(e)))
	if X == Y {
		goto ax
	}
	k = base.B2i32(uint32(Y) < uint32(X)) - base.B2i32(uint32(X) < uint32(Y))
	goto e
ah:
	V = *(*int32)(unsafe.Add(a, uint32(e)+4))
	W = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if V != W {
		k = base.B2i32(uint32(W) < uint32(V)) - base.B2i32(uint32(V) < uint32(W))
		goto e
	}
	aP = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aQ = *(*int32)(unsafe.Add(a, uint32(h)+8))
	ab = base.B2i32(uint32(aQ) < uint32(aP)) - base.B2i32(uint32(aP) < uint32(aQ))
	goto m
ax:
	Z = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if Z != aa {
		k = base.B2i32(uint32(aa) < uint32(Z)) - base.B2i32(uint32(Z) < uint32(aa))
		goto e
	}
	aS = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aT = *(*int32)(unsafe.Add(a, uint32(e)+8))
	k = base.B2i32(uint32(aT) < uint32(aS)) - base.B2i32(uint32(aS) < uint32(aT))
	goto e
Q:
	D = 1
	goto R
S:
	cw = *(*int32)(unsafe.Add(a, uint32(b)+116))
	Fn2067(m, b+76, cw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = -2147483645
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = -2147483628
	Fn1267(m, l0, b+64, f)
	a = m.M
	goto b
M:
	E = 1
	goto N
O:
	cD = *(*int32)(unsafe.Add(a, uint32(b)+116))
	Fn2067(m, b+76, cD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = -2147483645
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = -2147483629
	Fn1267(m, l0, b+64, f)
	a = m.M
	goto b
I:
	aY = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aY {
		goto a
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aZ
	if aZ != 0 {
		goto a
	}
	goto r
	goto r
}
func Fn1985(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var aS, b, aT, k, aU, aV, aW, p, aX, aY, aZ, C, a0, a1, a2, D int32
	var E, a3, f, g, h, F, z, a4, a5, a6, q, A, G, a7, H, I int32
	var a8, a9, i, J, ba, bb, bc, K, L, N, O, P, Q, n, R, bd int32
	var S, T, U, V, W, X, Y, Z, aa, ab, ac, ad, be, bf, bg, bh int32
	var bi, ae, af, o, bj, bk, c, l, r, bl, bm, bn, bo, bp, s, ag int32
	var bq, ah, d, br, bs, bt, ai, aj, t, bu, bv, bw, bx, by, u, ak int32
	var bz, al, e, bA, bB, B, bC, bD, bE, am, bF, bG, v, bH, bI, an int32
	var ao, bJ, bK, ap, aq, ar, as, bL, bM, at, au, bN, bO, av, w, bP int32
	var aw, ax, x, bQ, bR, bS, j, ay, az, y, aA, aB int32
	var bT, bU, bV, bW, bX, bY, bZ, b0, b1, b2, b3, b4, aC, aD, aE, aF int64
	var b5, b6, b7, b8, b9, aG, aH, aI, aJ, ca, cb, cc, cd, aK, aL, aM int64
	var aN, ce, cf, cg, ch, ci, cj, ck, cl, cm, cn, co, cp, cq, cr, cs int64
	var ct, cu, cv, cw, cx, cy, cz, cA, cB, cC, cD, cE, cF, cG, cH, cI int64
	var cJ, cK, cL, cM, cN, cO, cP, cQ, cR, cS, cT, cU, cV, cW, cX, cY int64
	var cZ, aO, aP, aQ, aR, c0, c1, c2, c3 int64
	aS = m.G0
	b = aS - 224
	m.G0 = b
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+33)))
	if aT == 0 {
		goto e
	}
	k = *(*int32)(unsafe.Add(a, uint32(l2)))
	aU = *(*int32)(unsafe.Add(a, uint32(k)+4))
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(aU)+87)))
	if aV&32 != 0 {
		goto s
	}
	aW = m.G14
	p = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741824 <= p {
		goto e
	}
	aX = m.G14
	*(*int32)(unsafe.Add(a, uint32(aX))) = p + 1
	if p == 1073741823 {
		goto e
	}
	aY = m.G14
	*(*int32)(unsafe.Add(a, uint32(aY))) = p
	if p != 0 {
		goto e
	}
	aZ = m.G14
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
e:
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+34)))
	if a3 != 0 {
		goto t
	}
	Fn1981(m, b+96, l1, l2, l4)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(b)+104))
	g = *(*int32)(unsafe.Add(a, uint32(b)+108))
	h = *(*int32)(unsafe.Add(a, uint32(b)+100))
	F = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if F == -1 {
		goto u
	}
	bX = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = bZ
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(l0))) = F
a:
	m.G0 = b + 224
	return
s:
	C = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < C {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = C + 1
v:
	a0 = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	Fn757(m, b+96, a0, k)
	a = m.M
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if a1 != 1 {
		goto w
	}
	bT = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bW
	Fn2041(m, l0, b+32, k)
	a = m.M
x:
	D = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < D {
		goto a
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = E
	if E != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	goto a
w:
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+100))
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = a2
	goto x
d:
	y = *(*int32)(unsafe.Add(a, uint32(l4)+24))
	*(*int32)(unsafe.Add(a, uint32(l4)+24)) = I
	if y == 0 {
		goto a
	}
	aA = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aA {
		goto a
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aB
	if aB != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	goto a
b:
	ay = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ay {
		goto a
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = az
	if az != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto a
f:
	bQ = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	bR = *(*int32)(unsafe.Add(a, uint32(l2)))
	bS = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	Fn1986(m, l0, bQ, x, bR, bS)
	a = m.M
	goto a
y:
	be = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	Fn1994(m, b+96, be)
	a = m.M
	bf = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if bf != 1 {
		goto z
	}
	aK = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aN
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+100)) = aN
	ce = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = ce
	*(*int64)(unsafe.Add(a, uint32(b)+108)) = aM
	cf = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = cf
	*(*int64)(unsafe.Add(a, uint32(b)+116)) = aL
	cg = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = cg
	*(*int64)(unsafe.Add(a, uint32(b)+124)) = aK
	ch = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = ch
	bg = *(*int32)(unsafe.Add(a, uint32(b)+128))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = bg
	bh = m.G1
	bi = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[67])))
	if 0 < bi {
		goto A
	}
	Fn224(m, i)
	a = m.M
	goto d
u:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	ba = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	Fn1994(m, b+96, ba)
	a = m.M
	bb = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if bb != 1 {
		goto B
	}
	aC = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aF
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+100)) = aF
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = b5
	*(*int64)(unsafe.Add(a, uint32(b)+108)) = aE
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = b6
	*(*int64)(unsafe.Add(a, uint32(b)+116)) = aD
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = b7
	*(*int64)(unsafe.Add(a, uint32(b)+124)) = aC
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = b8
	bc = *(*int32)(unsafe.Add(a, uint32(b)+128))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = bc
	K = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < K {
		goto i
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = L
	if L != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
i:
	N = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < N {
		goto j
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = O
	if O != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
j:
	P = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < P {
		goto a
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = Q
	if Q != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto a
t:
	z = m.G1
	b0 = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(a, uint32(b)+100)) = b0
	a4 = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = b + 223
	if a4 != 2 {
		goto C
	}
	q = z + 503260
D:
	A = *(*int32)(unsafe.Add(a, uint32(q)))
	G = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741824 <= G {
		H = A
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = G + 1
	a7 = *(*int32)(unsafe.Add(a, uint32(q)))
	H = a7
E:
	I = *(*int32)(unsafe.Add(a, uint32(l4)+24))
	*(*int32)(unsafe.Add(a, uint32(l4)+24)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = I
	a8 = m.G2
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = a8 + 297
	a9 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	Fn1891(m, b+96, a9+8, l2, l4)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(b)+100))
	J = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if J == -1 {
		goto y
	}
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = b4
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(l0))) = J
	goto d
C:
	a5 = m.G1
	a6 = Fn272(m, a5+503256, b+96)
	a = m.M
	q = a6
	goto D
B:
	n = *(*int32)(unsafe.Add(a, uint32(b)+100))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = n
	if l3 != 0 {
		goto F
	}
	R = b + 12
G:
	Fn1982(m, b+96, b+8, b+24, b+28, R)
	a = m.M
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+96))
	if b9 != 1 {
		goto H
	}
	aG = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aJ
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+100)) = aJ
	ca = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = ca
	*(*int64)(unsafe.Add(a, uint32(b)+108)) = aI
	cb = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = cb
	*(*int64)(unsafe.Add(a, uint32(b)+116)) = aH
	cc = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = cc
	*(*int64)(unsafe.Add(a, uint32(b)+124)) = aG
	cd = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = cd
	bd = *(*int32)(unsafe.Add(a, uint32(b)+128))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = bd
	S = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < S {
		goto k
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = T
	if T != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
k:
	U = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < U {
		goto l
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = V
	if V != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
l:
	W = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < W {
		j = n
		goto b
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = X
	if X != 0 {
		j = n
		goto b
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	j = n
	goto b
F:
	R = l3
	goto G
H:
	Y = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < Y {
		goto m
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = Z
	if Z != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
m:
	aa = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aa {
		goto n
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ab
	if ab != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
n:
	ac = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ac {
		x = n
		goto f
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ad
	if ad != 0 {
		x = n
		goto f
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	x = n
	goto f
z:
	o = *(*int32)(unsafe.Add(a, uint32(b)+100))
	bj = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	bk = *(*int32)(unsafe.Add(a, uint32(l2)))
	c = m.Env.PySet_New(m, int32(0))
	a = m.M
	if bk == bj {
		goto I
	}
	l = b + 144
	if c != 0 {
		goto J
	}
	r = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if r == 0 {
		goto K
	}
	bl = m.G1
	bm = *(*int32)(unsafe.Add(a, uint32(r)+4))
	bn = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[2])))
	if bn == 2 {
		goto L
	}
	Fn187(m, b+223)
	a = m.M
L:
	bo = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[3])))
	if bm == bp {
		goto M
	}
	s = b + 144
	ag = 0
	bq = m.G0
	ah = 48
	d = bq - ah
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = r
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(ag)
	*(*uint8)(unsafe.Add(a, uint32(d)+36)) = uint8(ag)
	br = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+47)) = uint8(br)
	Fn3039(m, d+36, d+47)
	a = m.M
	ci = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(s)+24)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(s)+16)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(s))) = cl
	m.G0 = d + ah
g:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	cv = *(*int64)(unsafe.Add(a, uint32(l)))
	*(*int64)(unsafe.Add(a, uint32(b)+100)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(l)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+108)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(l)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+116)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(l)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+124)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = cC
	bB = *(*int32)(unsafe.Add(a, uint32(b)+128))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = bB
h:
	bL = m.G1
	bM = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[67])))
	if 0 < bM {
		goto N
	}
	Fn224(m, i)
	a = m.M
c:
	bN = *(*int32)(unsafe.Add(a, uint32(b)+12))
	bO = *(*int32)(unsafe.Add(a, uint32(b)+16))
	av = m.T0[bO].(func(*base.Module, int32) int32)(m, bN)
	a = m.M
	w = *(*int32)(unsafe.Add(a, uint32(av)))
	bP = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(av))) = bP
	if w == 0 {
		j = o
		goto b
	}
	aw = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aw {
		j = o
		goto b
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = ax
	if ax != 0 {
		j = o
		goto b
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	j = o
	goto b
A:
	ae = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ae {
		goto d
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = af
	if af != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto d
O:
	Fn193(m, t)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
M:
	Fn193(m, r)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
P:
	bJ = *(*int32)(unsafe.Add(a, uint32(q)))
	Fn2196(m, b+96, o, bJ, i)
	a = m.M
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+96))
	if cZ != 1 {
		goto Q
	}
	aO = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aR
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+100)) = aR
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = c0
	*(*int64)(unsafe.Add(a, uint32(b)+108)) = aQ
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = c1
	*(*int64)(unsafe.Add(a, uint32(b)+116)) = aP
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = c2
	*(*int64)(unsafe.Add(a, uint32(b)+124)) = aO
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = c3
	bK = *(*int32)(unsafe.Add(a, uint32(b)+128))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = bK
	ap = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ap {
		goto c
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aq
	if aq != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto c
o:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	cR = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+100)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+108)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+116)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+124)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = cY
	bI = *(*int32)(unsafe.Add(a, uint32(b)+128))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = bI
	an = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < an {
		goto h
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ao
	if ao != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto h
R:
	Fn189(m, b+64)
	a = m.M
	goto o
p:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	v = b + 184
	cJ = *(*int64)(unsafe.Add(a, uint32(v)))
	*(*int64)(unsafe.Add(a, uint32(b)+100)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(v)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+108)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(v)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+116)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(v)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+124)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = cQ
	bH = *(*int32)(unsafe.Add(a, uint32(b)+128))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = bH
	goto h
S:
	Fn189(m, b+184)
	a = m.M
	goto p
q:
	B = m.G1
	cD = *(*int64)(unsafe.Add(a, uint32(B)+uint32(_consts[65])))
	*(*int64)(unsafe.Add(a, uint32(b)+100)) = cD
	bC = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = b + 223
	if bC != 2 {
		goto T
	}
	am = B + 501692
U:
	bF = *(*int32)(unsafe.Add(a, uint32(am)))
	bG = m.Env.PyObject_GenericSetAttr(m, o, bF, c)
	a = m.M
	if bG != -1 {
		goto P
	}
	Fn286(m, b+96)
	a = m.M
	cE = *(*int64)(unsafe.Add(a, uint32(b)+96))
	if cE != 1 {
		goto R
	}
	cF = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cI
	goto o
K:
	Fn189(m, b+144)
	a = m.M
	goto g
I:
	if c != 0 {
		goto q
	}
	t = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if t == 0 {
		goto S
	}
	bu = m.G1
	bv = *(*int32)(unsafe.Add(a, uint32(t)+4))
	bw = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[2])))
	if bw == 2 {
		goto V
	}
	Fn187(m, b+223)
	a = m.M
V:
	bx = m.G1
	by = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[3])))
	if bv == by {
		goto O
	}
	u = b + 184
	ak = 0
	bz = m.G0
	al = 48
	e = bz - al
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = t
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+8)) = uint8(ak)
	*(*uint8)(unsafe.Add(a, uint32(e)+36)) = uint8(ak)
	bA = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+47)) = uint8(bA)
	Fn3039(m, e+36, e+47)
	a = m.M
	cr = *(*int64)(unsafe.Add(a, uint32(e)+32))
	*(*int64)(unsafe.Add(a, uint32(u)+24)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(e)+24))
	*(*int64)(unsafe.Add(a, uint32(u)+16)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(u))) = cu
	m.G0 = e + al
	goto p
J:
	bs = *(*int32)(unsafe.Add(a, uint32(q)))
	bt = m.Env.PySet_Add(m, c, bs)
	a = m.M
	if -1 < bt {
		goto q
	}
	Fn286(m, b+96)
	a = m.M
	cm = *(*int64)(unsafe.Add(a, uint32(b)+96))
	if cm != 1 {
		goto W
	}
	cn = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l)+24)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l)+16)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l))) = cq
X:
	ai = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ai {
		goto g
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aj
	if aj != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto g
W:
	Fn189(m, b+144)
	a = m.M
	goto X
T:
	bD = m.G1
	bE = Fn272(m, bD+501688, b+96)
	a = m.M
	am = bE
	goto U
Q:
	ar = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ar {
		goto r
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = as
	if as != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
r:
	Fn1964(m, b+12)
	a = m.M
	x = o
	goto f
N:
	at = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < at {
		goto c
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = au
	if au != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto c
}
func Fn2004(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c6, b, F, bw, at, W, e, f, au, h, i, g, av, aw, ax, ay int32
	var az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, bx, c7, by, c8, bz int32
	var c9, bA, da, bB, db, bC, dc, bD, dd, bE, de, bF, df, bG, dg, bH int32
	var dh, bI, di, bJ, dj, bK, dk, bL, dl, bM, dm, aK, ad, ae, aL, af int32
	var aM, ag, aN, aO, X, aP, bN, dn, aQ, bO, aR, aS, n, ah, A, Y int32
	var do, bP, aT, dp, bQ, dq, c, j, B, dr, S, bR, bS, aU, aV, bT int32
	var bU, ds, aW, bV, bW, ai, aX, bX, dt, du, dv, bY, bZ, aY, aZ, b0 int32
	var b1, dw, a0, b2, b3, aj, dx, b4, dy, a1, dz, dA, dB, Z, b5, dC int32
	var b6, dD, d, k, a2, a3, b7, b8, b9, ca, cb, p, dE, cc, T, dF int32
	var ak, dG, I, a4, cd, ce, dH, cf, a5, cg, a6, dI, dJ, dK, dL, dM int32
	var ch, q, a7, ci, dN, cj, ck, dO, dP, dQ, aa, dR, cl, U, dS, al int32
	var dT, J, a8, cm, cn, dU, co, a9, cp, ba, dV, dW, dX, dY, cq, r int32
	var bb, cr, dZ, cs, ct, d0, d1, d2, G, d3, cu, C, d4, am, d5, K int32
	var bc, cv, cw, d6, cx, bd, cy, be, d7, d8, d9, ea, eb, V, s, bf int32
	var cz, ec, cA, cB, ed, ee, ef, cC, cD, l, t, L, an, eg, ao, eh int32
	var N, bg, cE, cF, ei, cG, bh, cH, bi, ej, ek, el, em, en, cI, u int32
	var bj, cJ, eo, cK, cL, ep, eq, er, H, es, cM, D, et, ap, eu, O int32
	var bk, cN, cO, ev, cP, bl, cQ, bm, ew, ex, ey, ez, ab, v, bn, cR int32
	var eA, cS, cT, eB, eC, eD, aq, bo, cU, ar, bp, cV, ac, bq, cW, cX int32
	var o, w, P, Q, eE, as, eF, R, br, cY, cZ, eG, c0, bs, c1, bt int32
	var eH, eI, eJ, eK, eL, bu, x, bv, c2, eM, c3, c4, eN, eO, eP, y int32
	var E, z, eQ, c5 int32
	var eR, eS int64
	c6 = m.G0
	b = c6 - 32
	m.G0 = b
	if l2 <= -1 {
		goto z
	}
	if l2 != 0 {
		goto A
	}
	aR = 0
	aS = 1
j:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aR
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aS
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l2
B:
	eQ = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = eQ
	eS = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0))) = eS
	m.G0 = b + 32
	return
z:
	c5 = m.G1
	Fn217(m, c5+202154, 35, c5+521508)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
C:
	Fn194(m, 1, l2)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
D:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l2
	n = ag
	ah = F
	A = X
E:
	Y = int32(*(*int8)(unsafe.Add(a, uint32(A))))
	if Y <= -1 {
		goto F
	}
	aq = Y & 255
	bo = A + 1
G:
	if 26 <= uint32(aq+-97) {
		ar = aq
		bp = bo
		goto k
	}
	cU = 1
	o = aq & 95
	w = cU
	P = bo
	Q = cU
b:
	eE = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if uint32(w) <= uint32(eE-n) {
		bu = ah
		goto l
	}
	as = b + 8
	eF = m.G0
	R = eF - 16
	m.G0 = R
	br = w + n
	if uint32(w) <= uint32(br) {
		goto H
	}
	cY = 0
	Fn257(m, cY, cY)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
A:
	F = m.Env.Malloc(m, l2)
	a = m.M
	if F == 0 {
		goto C
	}
	if 16 <= uint32(l2) {
		goto I
	}
	ae = 0
	aL = F
	af = l2
	aM = l1
m:
	ag = ae
	aN = aL
	aO = af
	X = aM
J:
	aP = int32(*(*int8)(unsafe.Add(a, uint32(X))))
	if aP < 0 {
		goto D
	}
	if uint32((aP+-97)&255) < 26 {
		goto K
	}
	bN = 0
L:
	dn = bN ^ aP
	*(*uint8)(unsafe.Add(a, uint32(aN))) = uint8(dn)
	aQ = 1
	bO = aO + -1
	if bO != 0 {
		ag = ag + aQ
		aN = aN + aQ
		aO = bO
		X = X + aQ
		goto J
	}
	aR = af + ae
	aS = F
	goto j
I:
	bw = l2 & 2147483632
	at = l2
	W = 0
M:
	e = F + W
	f = l1 + W
	au = int32(*(*int8)(unsafe.Add(a, uint32(f+1))))
	h = -1
	i = 128
	g = 7
	av = int32(*(*int8)(unsafe.Add(a, uint32(f))))
	aw = int32(*(*int8)(unsafe.Add(a, uint32(f+2))))
	ax = int32(*(*int8)(unsafe.Add(a, uint32(f+3))))
	ay = int32(*(*int8)(unsafe.Add(a, uint32(f+4))))
	az = int32(*(*int8)(unsafe.Add(a, uint32(f+5))))
	aA = int32(*(*int8)(unsafe.Add(a, uint32(f+6))))
	aB = int32(*(*int8)(unsafe.Add(a, uint32(f+g))))
	aC = int32(*(*int8)(unsafe.Add(a, uint32(f+8))))
	aD = int32(*(*int8)(unsafe.Add(a, uint32(f+9))))
	aE = int32(*(*int8)(unsafe.Add(a, uint32(f+10))))
	aF = int32(*(*int8)(unsafe.Add(a, uint32(f+11))))
	aG = int32(*(*int8)(unsafe.Add(a, uint32(f+12))))
	aH = int32(*(*int8)(unsafe.Add(a, uint32(f+13))))
	aI = int32(*(*int8)(unsafe.Add(a, uint32(f+14))))
	aJ = int32(*(*int8)(unsafe.Add(a, uint32(f+15))))
	if (int32(uint32((au^h)&i)>>(uint(g)%32))+int32(uint32((av^h)&i)>>(uint(g)%32))+int32(uint32((aw^h)&i)>>(uint(g)%32))+int32(uint32((ax^h)&i)>>(uint(g)%32))+int32(uint32((ay^h)&i)>>(uint(g)%32))+int32(uint32((az^h)&i)>>(uint(g)%32))+int32(uint32((aA^h)&i)>>(uint(g)%32))+int32(uint32((aB^h)&i)>>(uint(g)%32))+int32(uint32((aC^h)&i)>>(uint(g)%32))+int32(uint32((aD^h)&i)>>(uint(g)%32))+int32(uint32((aE^h)&i)>>(uint(g)%32))+int32(uint32((aF^h)&i)>>(uint(g)%32))+int32(uint32((aG^h)&i)>>(uint(g)%32))+int32(uint32((aH^h)&i)>>(uint(g)%32))+int32(uint32((aI^h)&i)>>(uint(g)%32))+int32(uint32((aJ^h)&i)>>(uint(g)%32)))&255 == 16 {
		goto N
	}
	ae = W
	aL = e
	af = at
	aM = f
	goto m
O:
	if ad == 0 {
		aR = bw
		aS = F
		goto j
	}
	ae = bw
	aL = F + aK
	af = ad
	aM = l1 + aK
	goto m
N:
	if uint32((aJ+-97)&255) < 26 {
		goto P
	}
	bx = 0
Q:
	c7 = bx ^ aJ
	*(*uint8)(unsafe.Add(a, uint32(e+15))) = uint8(c7)
	if uint32((aI+-97)&255) < 26 {
		goto R
	}
	by = 0
S:
	c8 = by ^ aI
	*(*uint8)(unsafe.Add(a, uint32(e+14))) = uint8(c8)
	if uint32((aH+-97)&255) < 26 {
		goto T
	}
	bz = 0
U:
	c9 = bz ^ aH
	*(*uint8)(unsafe.Add(a, uint32(e+13))) = uint8(c9)
	if uint32((aG+-97)&255) < 26 {
		goto V
	}
	bA = 0
W:
	da = bA ^ aG
	*(*uint8)(unsafe.Add(a, uint32(e+12))) = uint8(da)
	if uint32((aF+-97)&255) < 26 {
		goto X
	}
	bB = 0
Y:
	db = bB ^ aF
	*(*uint8)(unsafe.Add(a, uint32(e+11))) = uint8(db)
	if uint32((aE+-97)&255) < 26 {
		goto Z
	}
	bC = 0
aa:
	dc = bC ^ aE
	*(*uint8)(unsafe.Add(a, uint32(e+10))) = uint8(dc)
	if uint32((aD+-97)&255) < 26 {
		goto ab
	}
	bD = 0
ac:
	dd = bD ^ aD
	*(*uint8)(unsafe.Add(a, uint32(e+9))) = uint8(dd)
	if uint32((aC+-97)&255) < 26 {
		goto ad
	}
	bE = 0
ae:
	de = bE ^ aC
	*(*uint8)(unsafe.Add(a, uint32(e+8))) = uint8(de)
	if uint32((aB+-97)&255) < 26 {
		goto af
	}
	bF = 0
ag:
	df = bF ^ aB
	*(*uint8)(unsafe.Add(a, uint32(e+7))) = uint8(df)
	if uint32((aA+-97)&255) < 26 {
		goto ah
	}
	bG = 0
ai:
	dg = bG ^ aA
	*(*uint8)(unsafe.Add(a, uint32(e+6))) = uint8(dg)
	if uint32((az+-97)&255) < 26 {
		goto aj
	}
	bH = 0
ak:
	dh = bH ^ az
	*(*uint8)(unsafe.Add(a, uint32(e+5))) = uint8(dh)
	if uint32((ay+-97)&255) < 26 {
		goto al
	}
	bI = 0
am:
	di = bI ^ ay
	*(*uint8)(unsafe.Add(a, uint32(e+4))) = uint8(di)
	if uint32((ax+-97)&255) < 26 {
		goto an
	}
	bJ = 0
ao:
	dj = bJ ^ ax
	*(*uint8)(unsafe.Add(a, uint32(e+3))) = uint8(dj)
	if uint32((aw+-97)&255) < 26 {
		goto ap
	}
	bK = 0
aq:
	dk = bK ^ aw
	*(*uint8)(unsafe.Add(a, uint32(e+2))) = uint8(dk)
	if uint32((au+-97)&255) < 26 {
		goto ar
	}
	bL = 0
as:
	dl = bL ^ au
	*(*uint8)(unsafe.Add(a, uint32(e+1))) = uint8(dl)
	if uint32((av+-97)&255) < 26 {
		goto at
	}
	bM = 0
au:
	dm = bM ^ av
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(dm)
	aK = W + 16
	ad = at + -16
	if 15 < uint32(ad) {
		at = ad
		W = aK
		goto M
	}
	goto O
P:
	bx = 32
	goto Q
R:
	by = 32
	goto S
T:
	bz = 32
	goto U
V:
	bA = 32
	goto W
X:
	bB = 32
	goto Y
Z:
	bC = 32
	goto aa
ab:
	bD = 32
	goto ac
ad:
	bE = 32
	goto ae
af:
	bF = 32
	goto ag
ah:
	bG = 32
	goto ai
aj:
	bH = 32
	goto ak
al:
	bI = 32
	goto am
an:
	bJ = 32
	goto ao
ap:
	bK = 32
	goto aq
ar:
	bL = 32
	goto as
at:
	bM = 32
	goto au
K:
	bN = 32
	goto L
a:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = y
	if z != X+aO {
		n = y
		ah = E
		A = z
		goto E
	}
	goto B
n:
	cW = 0
	if 2048 <= uint32(ac) {
		goto av
	}
	o = ac
	w = 2
	P = bq
	Q = cW
	goto b
k:
	cV = 1
	if uint32(ar) < 128 {
		o = ar
		w = cV
		P = bp
		Q = cV
		goto b
	}
	ac = ar
	bq = bp
	goto n
F:
	do = int32(*(*uint8)(unsafe.Add(a, uint32(A)+1)))
	bP = do & 63
	aT = Y & 31
	if 4294967263 < uint32(Y) {
		goto aw
	}
	c = aT<<6 | bP
	j = A + 2
o:
	if uint32(c) < 181 {
		aq = c
		bo = j
		goto G
	}
	if uint32(c) < 256 {
		goto ax
	}
	B = b + 20
	dr = m.G1
	if uint32(c) < 131072 {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = -1
c:
	d = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if d == -1 {
		ac = c
		bq = j
		goto n
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if k != 0 {
		goto az
	}
	ar = d
	bp = j
	goto k
aw:
	dp = int32(*(*uint8)(unsafe.Add(a, uint32(A)+2)))
	bQ = bP<<6 | dp&63
	if !(4294967280 <= uint32(Y)) {
		c = bQ | aT<<12
		j = A + 3
		goto o
	}
	dq = int32(*(*uint8)(unsafe.Add(a, uint32(A)+3)))
	c = bQ<<6 | dq&63 | aT<<18&1835008
	j = A + 4
	goto o
d:
	eg = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if uint32(L) <= uint32(eg-n) {
		cI = ah
		goto p
	}
	ao = b + 8
	eh = m.G0
	N = eh - 16
	m.G0 = N
	bg = L + n
	if uint32(L) <= uint32(bg) {
		goto aA
	}
	cE = 0
	Fn257(m, cE, cE)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
az:
	p = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if p == 0 {
		goto aB
	}
	dE = base.B2i32(uint32(d) < 128)
	if dE == 0 {
		goto aC
	}
	T = 1
q:
	dF = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if uint32(T) <= uint32(dF-n) {
		ch = ah
		goto r
	}
	ak = b + 8
	dG = m.G0
	I = dG - 16
	m.G0 = I
	a4 = T + n
	if uint32(T) <= uint32(a4) {
		goto aD
	}
	cd = 0
	Fn257(m, cd, cd)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ax:
	a2 = 2
	a3 = 0
	if c != 181 {
		goto aE
	}
	o = 924
	w = a2
	P = j
	Q = a3
	goto b
ay:
	S = dr + 522304 + int32(uint32(c)>>16)*24
	bR = *(*int32)(unsafe.Add(a, uint32(S)))
	bS = *(*int32)(unsafe.Add(a, uint32(S)+4))
	switch bS {
	case 0:
		goto e
	case 1:
		bW = 0
		goto aF
	default:
	}
	aU = 0
	aV = bS
aG:
	bT = int32(uint32(aV) >> 1)
	bU = bT + aU
	ds = int32(*(*uint16)(unsafe.Add(a, uint32(bR+bU*6))))
	if uint32(c&65535) < uint32(ds) {
		goto aH
	}
	aW = bU
aI:
	bV = aV - bT
	if 1 < uint32(bV) {
		aU = aW
		aV = bV
		goto aG
	}
	bW = aW
aF:
	ai = bR + bW*6
	aX = int32(*(*uint16)(unsafe.Add(a, uint32(ai))))
	bX = c & 65535
	if uint32(bX) < uint32(aX) {
		goto e
	}
	dt = int32(*(*uint8)(unsafe.Add(a, uint32(ai+2))))
	if uint32((aX+dt)&65535) < uint32(bX) {
		goto e
	}
	du = int32(*(*uint8)(unsafe.Add(a, uint32(ai)+3)))
	if (aX^c)&du&1 == 0 {
		*(*int64)(unsafe.Add(a, uint32(B)+4)) = 0
		dv = int32(*(*uint16)(unsafe.Add(a, uint32(ai)+4)))
		*(*int32)(unsafe.Add(a, uint32(B))) = c&65536 | (dv+c)&65535
		goto c
	}
e:
	bY = *(*int32)(unsafe.Add(a, uint32(S)+8))
	bZ = *(*int32)(unsafe.Add(a, uint32(S)+12))
	switch bZ {
	case 0:
		goto aJ
	case 1:
		b3 = 0
		goto aK
	default:
	}
	aY = 0
	aZ = bZ
aL:
	b0 = int32(uint32(aZ) >> 1)
	b1 = b0 + aY
	dw = int32(*(*uint16)(unsafe.Add(a, uint32(bY+b1<<3))))
	if uint32(c&65535) < uint32(dw) {
		goto aM
	}
	a0 = b1
aN:
	b2 = aZ - b0
	if 1 < uint32(b2) {
		aY = a0
		aZ = b2
		goto aL
	}
	b3 = a0
aK:
	aj = bY + b3<<3
	dx = int32(*(*uint16)(unsafe.Add(a, uint32(aj))))
	if dx == c&65535 {
		goto aO
	}
aJ:
	b4 = *(*int32)(unsafe.Add(a, uint32(S)+20))
	if b4 == 0 {
		goto s
	}
	dy = *(*int32)(unsafe.Add(a, uint32(S)+16))
	Z = dy
	b5 = b4 << 4
aP:
	dC = int32(*(*uint16)(unsafe.Add(a, uint32(Z))))
	if dC == c&65535 {
		goto aQ
	}
	b6 = b5 + -16
	if b6 == 0 {
		goto s
	}
	Z = Z + 16
	b5 = b6
	goto aP
aH:
	aW = aU
	goto aI
s:
	*(*int32)(unsafe.Add(a, uint32(B))) = -1
	goto c
aO:
	a1 = c & 65536
	dz = int32(*(*uint16)(unsafe.Add(a, uint32(aj)+6)))
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = a1 | dz
	dA = int32(*(*uint16)(unsafe.Add(a, uint32(aj)+4)))
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = a1 | dA
	dB = int32(*(*uint16)(unsafe.Add(a, uint32(aj)+2)))
	*(*int32)(unsafe.Add(a, uint32(B))) = a1 | dB
	goto c
aM:
	a0 = aY
	goto aN
aQ:
	dD = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = dD
	eR = *(*int64)(unsafe.Add(a, uint32(Z)+4))
	*(*int64)(unsafe.Add(a, uint32(B))) = eR
	goto c
aE:
	if c == 223 {
		goto aR
	}
	if c == 255 {
		goto aS
	}
	b7 = 247
	if c&b7 == b7 {
		goto aT
	}
	b8 = c + -32
aU:
	if uint32(c) < 224 {
		goto aV
	}
	b9 = b8
aW:
	o = b9
	w = a2
	P = j
	Q = a3
	goto b
aS:
	o = 376
	w = a2
	P = j
	Q = a3
	goto b
aR:
	ca = 1
	cb = 83
	l = cb
	t = cb
	L = ca
	an = ca
	goto d
aT:
	b8 = c
	goto aU
aV:
	b9 = c
	goto aW
aB:
	if 128 <= uint32(d) {
		goto aX
	}
	l = k
	t = d
	L = 1
	an = 1
	goto d
aC:
	if !(2048 <= uint32(d)) {
		T = 2
		goto q
	}
	if uint32(d) < 65536 {
		goto aY
	}
	cc = 4
aZ:
	T = cc
	goto q
aY:
	cc = 3
	goto aZ
r:
	q = ch + n
	if uint32(d) < 128 {
		goto a0
	}
	a7 = d&63 | -128
	ci = int32(uint32(d) >> 6)
	if 2048 <= uint32(d) {
		goto a1
	}
	*(*uint8)(unsafe.Add(a, uint32(q)+1)) = uint8(a7)
	dN = ci | 192
	*(*uint8)(unsafe.Add(a, uint32(q))) = uint8(dN)
f:
	aa = T + n
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aa
	dR = base.B2i32(uint32(k) < 128)
	if dR == 0 {
		goto a2
	}
	U = 1
t:
	dS = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if uint32(U) <= uint32(dS-aa) {
		goto u
	}
	al = b + 8
	dT = m.G0
	J = dT - 16
	m.G0 = J
	a8 = U + aa
	if uint32(U) <= uint32(a8) {
		goto a3
	}
	cm = 0
	Fn257(m, cm, cm)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a4:
	dM = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ch = dM
	goto r
aD:
	ce = *(*int32)(unsafe.Add(a, uint32(ak)))
	dH = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	cf = ce << 1
	if uint32(a4) < uint32(cf) {
		goto a5
	}
	a5 = a4
a6:
	cg = 8
	if uint32(cg) < uint32(a5) {
		goto a7
	}
	a6 = cg
a8:
	Fn2750(m, I+4, ce, dH, a6)
	a = m.M
	dI = *(*int32)(unsafe.Add(a, uint32(I)+4))
	if dI != 1 {
		goto a9
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(I)+8))
	dK = *(*int32)(unsafe.Add(a, uint32(I)+12))
	Fn257(m, dJ, dK)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a5:
	a5 = cf
	goto a6
a7:
	a6 = a5
	goto a8
a9:
	dL = *(*int32)(unsafe.Add(a, uint32(I)+8))
	*(*int32)(unsafe.Add(a, uint32(ak))) = a6
	*(*int32)(unsafe.Add(a, uint32(ak)+4)) = dL
	m.G0 = I + 16
	goto a4
a0:
	*(*uint8)(unsafe.Add(a, uint32(q))) = uint8(d)
	goto f
a1:
	cj = int32(uint32(d) >> 12)
	ck = ci&63 | -128
	if !(65535 < uint32(d)) {
		*(*uint8)(unsafe.Add(a, uint32(q)+2)) = uint8(a7)
		*(*uint8)(unsafe.Add(a, uint32(q)+1)) = uint8(ck)
		dO = cj | 224
		*(*uint8)(unsafe.Add(a, uint32(q))) = uint8(dO)
		goto f
	}
	*(*uint8)(unsafe.Add(a, uint32(q)+3)) = uint8(a7)
	*(*uint8)(unsafe.Add(a, uint32(q)+2)) = uint8(ck)
	dP = cj&63 | -128
	*(*uint8)(unsafe.Add(a, uint32(q)+1)) = uint8(dP)
	dQ = int32(uint32(d)>>18) | -16
	*(*uint8)(unsafe.Add(a, uint32(q))) = uint8(dQ)
	goto f
a2:
	if !(2048 <= uint32(k)) {
		U = 2
		goto t
	}
	if uint32(k) < 65536 {
		goto ba
	}
	cl = 4
bb:
	U = cl
	goto t
ba:
	cl = 3
	goto bb
u:
	cq = *(*int32)(unsafe.Add(a, uint32(b)+12))
	r = cq + aa
	if uint32(k) < 128 {
		goto bc
	}
	bb = k&63 | -128
	cr = int32(uint32(k) >> 6)
	if 2048 <= uint32(k) {
		goto bd
	}
	*(*uint8)(unsafe.Add(a, uint32(r)+1)) = uint8(bb)
	dZ = cr | 192
	*(*uint8)(unsafe.Add(a, uint32(r))) = uint8(dZ)
g:
	G = U + aa
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = G
	d3 = base.B2i32(uint32(p) < 128)
	if d3 == 0 {
		goto be
	}
	C = 1
v:
	d4 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if uint32(C) <= uint32(d4-G) {
		V = cq
		goto w
	}
	am = b + 8
	d5 = m.G0
	K = d5 - 16
	m.G0 = K
	bc = C + G
	if uint32(C) <= uint32(bc) {
		goto bf
	}
	cv = 0
	Fn257(m, cv, cv)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bg:
	goto u
a3:
	cn = *(*int32)(unsafe.Add(a, uint32(al)))
	dU = *(*int32)(unsafe.Add(a, uint32(al)+4))
	co = cn << 1
	if uint32(a8) < uint32(co) {
		goto bh
	}
	a9 = a8
bi:
	cp = 8
	if uint32(cp) < uint32(a9) {
		goto bj
	}
	ba = cp
bk:
	Fn2750(m, J+4, cn, dU, ba)
	a = m.M
	dV = *(*int32)(unsafe.Add(a, uint32(J)+4))
	if dV != 1 {
		goto bl
	}
	dW = *(*int32)(unsafe.Add(a, uint32(J)+8))
	dX = *(*int32)(unsafe.Add(a, uint32(J)+12))
	Fn257(m, dW, dX)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bh:
	a9 = co
	goto bi
bj:
	ba = a9
	goto bk
bl:
	dY = *(*int32)(unsafe.Add(a, uint32(J)+8))
	*(*int32)(unsafe.Add(a, uint32(al))) = ba
	*(*int32)(unsafe.Add(a, uint32(al)+4)) = dY
	m.G0 = J + 16
	goto bg
bc:
	*(*uint8)(unsafe.Add(a, uint32(r))) = uint8(k)
	goto g
bd:
	cs = int32(uint32(k) >> 12)
	ct = cr&63 | -128
	if !(65535 < uint32(k)) {
		*(*uint8)(unsafe.Add(a, uint32(r)+2)) = uint8(bb)
		*(*uint8)(unsafe.Add(a, uint32(r)+1)) = uint8(ct)
		d0 = cs | 224
		*(*uint8)(unsafe.Add(a, uint32(r))) = uint8(d0)
		goto g
	}
	*(*uint8)(unsafe.Add(a, uint32(r)+3)) = uint8(bb)
	*(*uint8)(unsafe.Add(a, uint32(r)+2)) = uint8(ct)
	d1 = cs&63 | -128
	*(*uint8)(unsafe.Add(a, uint32(r)+1)) = uint8(d1)
	d2 = int32(uint32(k)>>18) | -16
	*(*uint8)(unsafe.Add(a, uint32(r))) = uint8(d2)
	goto g
be:
	if !(2048 <= uint32(p)) {
		C = 2
		goto v
	}
	if uint32(p) < 65536 {
		goto bm
	}
	cu = 4
bn:
	C = cu
	goto v
bm:
	cu = 3
	goto bn
w:
	s = V + G
	if uint32(p) < 128 {
		goto bo
	}
	bf = p&63 | -128
	cz = int32(uint32(p) >> 6)
	if 2048 <= uint32(p) {
		goto bp
	}
	*(*uint8)(unsafe.Add(a, uint32(s)+1)) = uint8(bf)
	ec = cz | 192
	*(*uint8)(unsafe.Add(a, uint32(s))) = uint8(ec)
	y = C + G
	E = V
	z = j
	goto a
bq:
	eb = *(*int32)(unsafe.Add(a, uint32(b)+12))
	V = eb
	goto w
bf:
	cw = *(*int32)(unsafe.Add(a, uint32(am)))
	d6 = *(*int32)(unsafe.Add(a, uint32(am)+4))
	cx = cw << 1
	if uint32(bc) < uint32(cx) {
		goto br
	}
	bd = bc
bs:
	cy = 8
	if uint32(cy) < uint32(bd) {
		goto bt
	}
	be = cy
bu:
	Fn2750(m, K+4, cw, d6, be)
	a = m.M
	d7 = *(*int32)(unsafe.Add(a, uint32(K)+4))
	if d7 != 1 {
		goto bv
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(K)+8))
	d9 = *(*int32)(unsafe.Add(a, uint32(K)+12))
	Fn257(m, d8, d9)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
br:
	bd = cx
	goto bs
bt:
	be = bd
	goto bu
bv:
	ea = *(*int32)(unsafe.Add(a, uint32(K)+8))
	*(*int32)(unsafe.Add(a, uint32(am))) = be
	*(*int32)(unsafe.Add(a, uint32(am)+4)) = ea
	m.G0 = K + 16
	goto bq
bo:
	*(*uint8)(unsafe.Add(a, uint32(s))) = uint8(p)
	y = C + G
	E = V
	z = j
	goto a
bp:
	cA = int32(uint32(p) >> 12)
	cB = cz&63 | -128
	if !(65535 < uint32(p)) {
		*(*uint8)(unsafe.Add(a, uint32(s)+2)) = uint8(bf)
		*(*uint8)(unsafe.Add(a, uint32(s)+1)) = uint8(cB)
		ed = cA | 224
		*(*uint8)(unsafe.Add(a, uint32(s))) = uint8(ed)
		y = C + G
		E = V
		z = j
		goto a
	}
	*(*uint8)(unsafe.Add(a, uint32(s)+3)) = uint8(bf)
	*(*uint8)(unsafe.Add(a, uint32(s)+2)) = uint8(cB)
	ee = cA&63 | -128
	*(*uint8)(unsafe.Add(a, uint32(s)+1)) = uint8(ee)
	ef = int32(uint32(p)>>18) | -16
	*(*uint8)(unsafe.Add(a, uint32(s))) = uint8(ef)
	y = C + G
	E = V
	z = j
	goto a
aX:
	cC = 0
	if uint32(d) < 2048 {
		l = k
		t = d
		L = 2
		an = cC
		goto d
	}
	if uint32(d) < 65536 {
		goto bw
	}
	cD = 4
bx:
	l = k
	t = d
	L = cD
	an = cC
	goto d
bw:
	cD = 3
	goto bx
p:
	u = cI + n
	if an != 0 {
		goto by
	}
	bj = t&63 | -128
	cJ = int32(uint32(t) >> 6)
	if 2048 <= uint32(t) {
		goto bz
	}
	*(*uint8)(unsafe.Add(a, uint32(u)+1)) = uint8(bj)
	eo = cJ | 192
	*(*uint8)(unsafe.Add(a, uint32(u))) = uint8(eo)
h:
	H = L + n
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = H
	es = base.B2i32(uint32(l) < 128)
	if es == 0 {
		goto bA
	}
	D = 1
x:
	et = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if uint32(D) <= uint32(et-H) {
		goto y
	}
	ap = b + 8
	eu = m.G0
	O = eu - 16
	m.G0 = O
	bk = D + H
	if uint32(D) <= uint32(bk) {
		goto bB
	}
	cN = 0
	Fn257(m, cN, cN)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bC:
	en = *(*int32)(unsafe.Add(a, uint32(b)+12))
	cI = en
	goto p
aA:
	cF = *(*int32)(unsafe.Add(a, uint32(ao)))
	ei = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	cG = cF << 1
	if uint32(bg) < uint32(cG) {
		goto bD
	}
	bh = bg
bE:
	cH = 8
	if uint32(cH) < uint32(bh) {
		goto bF
	}
	bi = cH
bG:
	Fn2750(m, N+4, cF, ei, bi)
	a = m.M
	ej = *(*int32)(unsafe.Add(a, uint32(N)+4))
	if ej != 1 {
		goto bH
	}
	ek = *(*int32)(unsafe.Add(a, uint32(N)+8))
	el = *(*int32)(unsafe.Add(a, uint32(N)+12))
	Fn257(m, ek, el)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bD:
	bh = cG
	goto bE
bF:
	bi = bh
	goto bG
bH:
	em = *(*int32)(unsafe.Add(a, uint32(N)+8))
	*(*int32)(unsafe.Add(a, uint32(ao))) = bi
	*(*int32)(unsafe.Add(a, uint32(ao)+4)) = em
	m.G0 = N + 16
	goto bC
by:
	*(*uint8)(unsafe.Add(a, uint32(u))) = uint8(t)
	goto h
bz:
	cK = int32(uint32(t) >> 12)
	cL = cJ&63 | -128
	if !(65535 < uint32(t)) {
		*(*uint8)(unsafe.Add(a, uint32(u)+2)) = uint8(bj)
		*(*uint8)(unsafe.Add(a, uint32(u)+1)) = uint8(cL)
		ep = cK | 224
		*(*uint8)(unsafe.Add(a, uint32(u))) = uint8(ep)
		goto h
	}
	*(*uint8)(unsafe.Add(a, uint32(u)+3)) = uint8(bj)
	*(*uint8)(unsafe.Add(a, uint32(u)+2)) = uint8(cL)
	eq = cK&63 | -128
	*(*uint8)(unsafe.Add(a, uint32(u)+1)) = uint8(eq)
	er = int32(uint32(t)>>18) | -16
	*(*uint8)(unsafe.Add(a, uint32(u))) = uint8(er)
	goto h
bA:
	if !(2048 <= uint32(l)) {
		D = 2
		goto x
	}
	if uint32(l) < 65536 {
		goto bI
	}
	cM = 4
bJ:
	D = cM
	goto x
bI:
	cM = 3
	goto bJ
y:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+12))
	v = ab + H
	if uint32(l) < 128 {
		goto bK
	}
	bn = l&63 | -128
	cR = int32(uint32(l) >> 6)
	if 2048 <= uint32(l) {
		goto bL
	}
	*(*uint8)(unsafe.Add(a, uint32(v)+1)) = uint8(bn)
	eA = cR | 192
	*(*uint8)(unsafe.Add(a, uint32(v))) = uint8(eA)
	y = D + H
	E = ab
	z = j
	goto a
bB:
	cO = *(*int32)(unsafe.Add(a, uint32(ap)))
	ev = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	cP = cO << 1
	if uint32(bk) < uint32(cP) {
		goto bM
	}
	bl = bk
bN:
	cQ = 8
	if uint32(cQ) < uint32(bl) {
		goto bO
	}
	bm = cQ
bP:
	Fn2750(m, O+4, cO, ev, bm)
	a = m.M
	ew = *(*int32)(unsafe.Add(a, uint32(O)+4))
	if ew != 1 {
		goto bQ
	}
	ex = *(*int32)(unsafe.Add(a, uint32(O)+8))
	ey = *(*int32)(unsafe.Add(a, uint32(O)+12))
	Fn257(m, ex, ey)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bM:
	bl = cP
	goto bN
bO:
	bm = bl
	goto bP
bQ:
	ez = *(*int32)(unsafe.Add(a, uint32(O)+8))
	*(*int32)(unsafe.Add(a, uint32(ap))) = bm
	*(*int32)(unsafe.Add(a, uint32(ap)+4)) = ez
	m.G0 = O + 16
	goto y
bK:
	*(*uint8)(unsafe.Add(a, uint32(v))) = uint8(l)
	y = D + H
	E = ab
	z = j
	goto a
bL:
	cS = int32(uint32(l) >> 12)
	cT = cR&63 | -128
	if !(65535 < uint32(l)) {
		*(*uint8)(unsafe.Add(a, uint32(v)+2)) = uint8(bn)
		*(*uint8)(unsafe.Add(a, uint32(v)+1)) = uint8(cT)
		eB = cS | 224
		*(*uint8)(unsafe.Add(a, uint32(v))) = uint8(eB)
		y = D + H
		E = ab
		z = j
		goto a
	}
	*(*uint8)(unsafe.Add(a, uint32(v)+3)) = uint8(bn)
	*(*uint8)(unsafe.Add(a, uint32(v)+2)) = uint8(cT)
	eC = cS&63 | -128
	*(*uint8)(unsafe.Add(a, uint32(v)+1)) = uint8(eC)
	eD = int32(uint32(l)>>18) | -16
	*(*uint8)(unsafe.Add(a, uint32(v))) = uint8(eD)
	y = D + H
	E = ab
	z = j
	goto a
av:
	if uint32(ac) < 65536 {
		goto bR
	}
	cX = 4
bS:
	o = ac
	w = cX
	P = bq
	Q = cW
	goto b
bR:
	cX = 3
	goto bS
l:
	x = bu + n
	if Q != 0 {
		goto bT
	}
	bv = o&63 | -128
	c2 = int32(uint32(o) >> 6)
	if 2048 <= uint32(o) {
		goto bU
	}
	*(*uint8)(unsafe.Add(a, uint32(x)+1)) = uint8(bv)
	eM = c2 | 192
	*(*uint8)(unsafe.Add(a, uint32(x))) = uint8(eM)
i:
	y = w + n
	E = bu
	z = P
	goto a
bV:
	eL = *(*int32)(unsafe.Add(a, uint32(b)+12))
	bu = eL
	goto l
H:
	cZ = *(*int32)(unsafe.Add(a, uint32(as)))
	eG = *(*int32)(unsafe.Add(a, uint32(as)+4))
	c0 = cZ << 1
	if uint32(br) < uint32(c0) {
		goto bW
	}
	bs = br
bX:
	c1 = 8
	if uint32(c1) < uint32(bs) {
		goto bY
	}
	bt = c1
bZ:
	Fn2750(m, R+4, cZ, eG, bt)
	a = m.M
	eH = *(*int32)(unsafe.Add(a, uint32(R)+4))
	if eH != 1 {
		goto b0
	}
	eI = *(*int32)(unsafe.Add(a, uint32(R)+8))
	eJ = *(*int32)(unsafe.Add(a, uint32(R)+12))
	Fn257(m, eI, eJ)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bW:
	bs = c0
	goto bX
bY:
	bt = bs
	goto bZ
b0:
	eK = *(*int32)(unsafe.Add(a, uint32(R)+8))
	*(*int32)(unsafe.Add(a, uint32(as))) = bt
	*(*int32)(unsafe.Add(a, uint32(as)+4)) = eK
	m.G0 = R + 16
	goto bV
bT:
	*(*uint8)(unsafe.Add(a, uint32(x))) = uint8(o)
	goto i
bU:
	c3 = int32(uint32(o) >> 12)
	c4 = c2&63 | -128
	if !(65535 < uint32(o)) {
		*(*uint8)(unsafe.Add(a, uint32(x)+2)) = uint8(bv)
		*(*uint8)(unsafe.Add(a, uint32(x)+1)) = uint8(c4)
		eN = c3 | 224
		*(*uint8)(unsafe.Add(a, uint32(x))) = uint8(eN)
		goto i
	}
	*(*uint8)(unsafe.Add(a, uint32(x)+3)) = uint8(bv)
	*(*uint8)(unsafe.Add(a, uint32(x)+2)) = uint8(c4)
	eO = c3&63 | -128
	*(*uint8)(unsafe.Add(a, uint32(x)+1)) = uint8(eO)
	eP = int32(uint32(o)>>18) | -16
	*(*uint8)(unsafe.Add(a, uint32(x))) = uint8(eP)
	goto i
}
func Fn2098(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var cR, b, at, au, cS, av, cT, aw, cU, ax, ay, az, aA, cV, aB, cW int32
	var aC, aD, cX, aE, aF, cY, aG, cZ, aH, aI, c0, aJ, aK, c1, aL, c2 int32
	var aM, aN, c3, aO, aP, c4, aQ, c5, aR, aS, c6, aT, aU, c7, aV, c8 int32
	var aW, aX, c9, aY, aZ, da, a0, db, a1, a2, dc, a3, a4, dd, a5, de int32
	var a6, a7, df, a8, a9, dg, ba, dh, bb, bc, di, bd, be, dj, bf, dk int32
	var bg, bh, dl, bi, bj, dm, bk, dn, bl, bm, do, bn, bo, dp, bp, dq int32
	var bq, br, dr, bs, bt, ds, bu, dt, bv, bw, du, bx, by, dv, bz, dw int32
	var bA, bB, dx, bC, bD, dy, bE, dz, bF, bG, dA, S, dB, bH, dC, bI int32
	var dD, bJ, bK, T, dE, bL, dF, dG, dH, dI, dJ, dK, dL, dM, dN, dO int32
	var dP, dQ, dR, h, dS, dT, dU, dV, U, V, k, dW, bM, dX, bN, dY int32
	var bO, dZ, bP, d0, bQ, bR, d1, bS, d2, d3, bT, bU, bV, bW, bX, d4 int32
	var bY, d5, d6, d7, d8, bZ, H, d9, ea, eb, ec, ed, ee, ef, eg, eh int32
	var b0, b1, b2, b3, b4, b5, b6, b7, b8, b9, ca, cb, cc, W, ei, ej int32
	var cd, n, ek, el, em, en, ce, o, eo, ep, eq, er, cf, p, es, et int32
	var eu, ev, cg, q, ew, ex, ch, ci, cj, ck, cl, c, X, w, Y, Z int32
	var aa, ab, d, cm, r, x, cn, ac, f, I, J, K, co, ey, ez, ad int32
	var eA, eB, ae, cp, cq, eC, L, af, cr, eD, ag, eE, ah, eF, ai, y int32
	var N, eG, cs, z, ct, eH, eI, cu, eJ, eK, eL, eM, eN, eO, eP, eQ int32
	var eR, eS, l, O, aj, g, s, A, eT, eU, cv, j, ak, B, al, t int32
	var am, C, an, D, eV, cw, ao, eW, cx, eX, u, v, cy, P, cz, cA int32
	var Q, E, cB, cC, cD, cE, cF, R, F, eY, cG, ap, aq, ar, as, eZ int32
	var cH, cI, cJ, cK, G int32
	var cL, cM, cN, cO, cP, i, e, cQ int64
	cR = m.G0
	b = cR - 32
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
	Z = int32(uint32(l2) >> 24)
	aa = int32(uint32(l2) >> 16)
q:
	ab = 255
	d = Z<<24 | aa&ab<<16 | Y&ab<<8 | X&ab
	cm = -46
	if uint32(cm) < uint32(d+cm) {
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
	cl = 0
	c = ch
	X = ci
	w = cj
	Y = ck
	Z = cl
	aa = cl
	goto q
b:
	ch = l1
	ci = at
	cj = au
	ck = 0
	goto r
e:
	ch = h
	ci = 36
	cj = 2
	ck = 0
	goto r
H:
	eu = m.G1
	ev = m.G0
	cg = 32
	q = ev - cg
	m.G0 = q
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = 36
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = bQ
	ew = m.G2
	cP = base.I64_extend_i32_u(ew+cg) << 32
	*(*int64)(unsafe.Add(a, uint32(q)+24)) = cP | base.I64_extend_i32_u(q+8)
	*(*int64)(unsafe.Add(a, uint32(q)+16)) = cP | base.I64_extend_i32_u(q+12)
	ex = m.G1
	Fn217(m, ex+1375, q+16, eu+597152)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
I:
	eq = m.G1
	er = m.G0
	cf = 32
	p = er - cf
	m.G0 = p
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = 36
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = bO
	es = m.G2
	cO = base.I64_extend_i32_u(es+cf) << 32
	*(*int64)(unsafe.Add(a, uint32(p)+24)) = cO | base.I64_extend_i32_u(p+8)
	*(*int64)(unsafe.Add(a, uint32(p)+16)) = cO | base.I64_extend_i32_u(p+12)
	et = m.G1
	Fn217(m, et+1375, p+16, eq+597136)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
J:
	em = m.G1
	en = m.G0
	ce = 32
	o = en - ce
	m.G0 = o
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = 36
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = bM
	eo = m.G2
	cN = base.I64_extend_i32_u(eo+ce) << 32
	*(*int64)(unsafe.Add(a, uint32(o)+24)) = cN | base.I64_extend_i32_u(o+8)
	*(*int64)(unsafe.Add(a, uint32(o)+16)) = cN | base.I64_extend_i32_u(o+12)
	ep = m.G1
	Fn217(m, ep+1375, o+16, em+597120)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
K:
	ei = m.G1
	ej = m.G0
	cd = 32
	n = ej - cd
	m.G0 = n
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = 36
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = k
	ek = m.G2
	cM = base.I64_extend_i32_u(ek+cd) << 32
	*(*int64)(unsafe.Add(a, uint32(n)+24)) = cM | base.I64_extend_i32_u(n+8)
	*(*int64)(unsafe.Add(a, uint32(n)+16)) = cM | base.I64_extend_i32_u(n+12)
	el = m.G1
	Fn217(m, el+1375, n+16, ei+597104)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
s:
	*(*uint8)(unsafe.Add(a, uint32(l0)+16)) = uint8(cb)
	*(*uint8)(unsafe.Add(a, uint32(l0)+15)) = uint8(cc)
	*(*uint8)(unsafe.Add(a, uint32(l0)+14)) = uint8(b9)
	*(*uint8)(unsafe.Add(a, uint32(l0)+13)) = uint8(b8)
	*(*uint8)(unsafe.Add(a, uint32(l0)+12)) = uint8(b7)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ca
	*(*uint8)(unsafe.Add(a, uint32(l0)+3)) = uint8(b6)
	*(*uint8)(unsafe.Add(a, uint32(l0)+2)) = uint8(b3)
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(b0)
	W = 255
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = b4<<24 | b2&W<<16 | b5&W<<8 | b1&W
	G = 0
	goto f
j:
	dS = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if dS != 45 {
		goto e
	}
	dT = int32(*(*uint8)(unsafe.Add(a, uint32(h)+13)))
	if dT&255 != 45 {
		goto e
	}
	dU = int32(*(*uint8)(unsafe.Add(a, uint32(h)+18)))
	if dU&255 != 45 {
		goto e
	}
	dV = int32(*(*uint8)(unsafe.Add(a, uint32(h)+23)))
	if dV&255 != 45 {
		goto e
	}
	cL = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cL
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 2313750778680509440
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cL
	U = 0
	V = b + 8
L:
	k = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	if 36 <= uint32(k) {
		goto K
	}
	dW = m.G1
	bM = (k + 1) & 255
	if k == 35 {
		goto J
	}
	dX = int32(*(*uint8)(unsafe.Add(a, uint32(h+k))))
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(dW+477220+dX))))
	dY = m.G1
	bO = (k + 2) & 255
	if 34 <= uint32(k) {
		goto I
	}
	dZ = int32(*(*uint8)(unsafe.Add(a, uint32(h+bM))))
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(dY+477220+dZ))))
	d0 = m.G1
	bQ = (k + 3) & 255
	if k == 33 {
		goto H
	}
	bR = 477220
	d1 = int32(*(*uint8)(unsafe.Add(a, uint32(h+bO))))
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(d0+bR+d1))))
	d2 = m.G1
	d3 = int32(*(*uint8)(unsafe.Add(a, uint32(h+bQ))))
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(d2+bR+d3))))
	bU = 255
	if (bP|bN|bS|bT)&bU == bU {
		goto e
	}
	bV = 16
	bW = b + bV + U
	bX = 1
	d4 = m.G1
	bY = d4 + 477476
	d5 = int32(*(*uint8)(unsafe.Add(a, uint32(bY+bS))))
	d6 = d5 | bT
	*(*uint8)(unsafe.Add(a, uint32(bW+bX))) = uint8(d6)
	d7 = int32(*(*uint8)(unsafe.Add(a, uint32(bY+bN))))
	d8 = d7 | bP
	*(*uint8)(unsafe.Add(a, uint32(bW))) = uint8(d8)
	bZ = U + 2
	if bZ != bV {
		U = bZ
		V = V + bX
		goto L
	}
	H = *(*int32)(unsafe.Add(a, uint32(b)+23))
	d9 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+31)))
	ea = int32(*(*uint8)(unsafe.Add(a, uint32(b)+30)))
	eb = int32(*(*uint8)(unsafe.Add(a, uint32(b)+29)))
	ec = int32(*(*uint8)(unsafe.Add(a, uint32(b)+28)))
	ed = int32(*(*uint8)(unsafe.Add(a, uint32(b)+27)))
	ee = *(*int32)(unsafe.Add(a, uint32(b)+19))
	ef = int32(*(*uint8)(unsafe.Add(a, uint32(b)+18)))
	eg = int32(*(*uint8)(unsafe.Add(a, uint32(b)+17)))
	eh = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	b0 = eh
	b1 = H
	b2 = int32(uint32(H) >> 16)
	b3 = eg
	b4 = int32(uint32(H) >> 24)
	b5 = int32(uint32(H) >> 8)
	b6 = ef
	b7 = ed
	b8 = ec
	b9 = eb
	ca = ee
	cb = d9
	cc = ea
	goto s
F:
	dJ = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if dJ != 117 {
		goto d
	}
	dK = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	if dK != 114 {
		goto d
	}
	dL = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
	if dL != 110 {
		goto d
	}
	dM = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+3)))
	if dM != 58 {
		goto d
	}
	dN = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	if dN != 117 {
		goto d
	}
	dO = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+5)))
	if dO != 117 {
		goto d
	}
	dP = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+6)))
	if dP != 105 {
		goto d
	}
	dQ = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+7)))
	if dQ != 100 {
		goto d
	}
	dR = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if dR != 58 {
		goto d
	}
	h = l1 + 9
	goto j
E:
	dH = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if dH != 123 {
		goto d
	}
	dI = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+37)))
	if dI != 125 {
		goto d
	}
	h = l1 + 1
	goto j
D:
	at = 32
	au = 0
	cS = m.G1
	av = cS + 477220
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(av+cT))))
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(av+cU))))
	ay = 255
	if (aw|ax)&ay == ay {
		goto b
	}
	az = m.G1
	aA = az + 477220
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+3)))
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(aA+cV))))
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(aA+cW))))
	aD = 255
	if (aB|aC)&aD == aD {
		goto b
	}
	cX = int32(*(*uint8)(unsafe.Add(a, uint32(az+477476+ax))))
	aE = m.G1
	aF = aE + 477220
	cY = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+5)))
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(aF+cY))))
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(aF+cZ))))
	aI = 255
	if (aG|aH)&aI == aI {
		goto b
	}
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(aE+477476+aC))))
	aJ = m.G1
	aK = aJ + 477220
	c1 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+7)))
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(aK+c1))))
	c2 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+6)))
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(aK+c2))))
	aN = 255
	if (aL|aM)&aN == aN {
		goto b
	}
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(aJ+477476+aH))))
	aO = m.G1
	aP = aO + 477220
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+9)))
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(aP+c4))))
	c5 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(aP+c5))))
	aS = 255
	if (aQ|aR)&aS == aS {
		goto b
	}
	c6 = int32(*(*uint8)(unsafe.Add(a, uint32(aO+477476+aM))))
	aT = m.G1
	aU = aT + 477220
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+11)))
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(aU+c7))))
	c8 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(aU+c8))))
	aX = 255
	if (aV|aW)&aX == aX {
		goto b
	}
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(aT+477476+aR))))
	aY = m.G1
	aZ = aY + 477220
	da = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+13)))
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(aZ+da))))
	db = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+12)))
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(aZ+db))))
	a2 = 255
	if (a0|a1)&a2 == a2 {
		goto b
	}
	dc = int32(*(*uint8)(unsafe.Add(a, uint32(aY+477476+aW))))
	a3 = m.G1
	a4 = a3 + 477220
	dd = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+15)))
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(a4+dd))))
	de = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+14)))
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(a4+de))))
	a7 = 255
	if (a5|a6)&a7 == a7 {
		goto b
	}
	df = int32(*(*uint8)(unsafe.Add(a, uint32(a3+477476+a1))))
	a8 = m.G1
	a9 = a8 + 477220
	dg = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+17)))
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(a9+dg))))
	dh = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(a9+dh))))
	bc = 255
	if (ba|bb)&bc == bc {
		goto b
	}
	di = int32(*(*uint8)(unsafe.Add(a, uint32(a8+477476+a6))))
	bd = m.G1
	be = bd + 477220
	dj = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+19)))
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(be+dj))))
	dk = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+18)))
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(be+dk))))
	bh = 255
	if (bf|bg)&bh == bh {
		goto b
	}
	dl = int32(*(*uint8)(unsafe.Add(a, uint32(bd+477476+bb))))
	bi = m.G1
	bj = bi + 477220
	dm = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+21)))
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(bj+dm))))
	dn = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+20)))
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(bj+dn))))
	bm = 255
	if (bk|bl)&bm == bm {
		goto b
	}
	do = int32(*(*uint8)(unsafe.Add(a, uint32(bi+477476+bg))))
	bn = m.G1
	bo = bn + 477220
	dp = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+23)))
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(bo+dp))))
	dq = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+22)))
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(bo+dq))))
	br = 255
	if (bp|bq)&br == br {
		goto b
	}
	dr = int32(*(*uint8)(unsafe.Add(a, uint32(bn+477476+bl))))
	bs = m.G1
	bt = bs + 477220
	ds = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(bt+ds))))
	dt = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+24)))
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(bt+dt))))
	bw = 255
	if (bu|bv)&bw == bw {
		goto b
	}
	du = int32(*(*uint8)(unsafe.Add(a, uint32(bs+477476+bq))))
	bx = m.G1
	by = bx + 477220
	dv = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(by+dv))))
	dw = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+26)))
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(by+dw))))
	bB = 255
	if (bz|bA)&bB == bB {
		goto b
	}
	dx = int32(*(*uint8)(unsafe.Add(a, uint32(bx+477476+bv))))
	bC = m.G1
	bD = bC + 477220
	dy = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+29)))
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(bD+dy))))
	dz = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+28)))
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(bD+dz))))
	bG = 255
	if (bE|bF)&bG == bG {
		goto b
	}
	dA = int32(*(*uint8)(unsafe.Add(a, uint32(bC+477476+bA))))
	S = 0
	dB = m.G1
	bH = dB + 477220
	dC = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+31)))
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(bH+dC))))
	dD = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+30)))
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(bH+dD))))
	bK = 255
	if (bI|bJ)&bK == bK {
		c = l1
		X = at
		w = au
		Y = S
		Z = S
		aa = S
		goto q
	}
	T = 255
	dE = m.G1
	bL = dE + 477476
	dF = int32(*(*uint8)(unsafe.Add(a, uint32(bL+bJ))))
	dG = int32(*(*uint8)(unsafe.Add(a, uint32(bL+bF))))
	b0 = cX | aw
	b1 = di | a5
	b2 = do | bf
	b3 = c0 | aB
	b4 = dr | bk
	b5 = dl | ba
	b6 = c3 | aG
	b7 = du | bp
	b8 = dx | bu
	b9 = dA | bz
	ca = (c9|aQ)&T<<8 | (c6|aL)&T | (dc|aV)&T<<16 | (df|a0)<<24
	cb = dF | bI
	cc = dG | bE
	goto s
G:
	r = l0 + 4
	x = b + 16
	if d == 0 {
		goto t
	}
	cn = d + -7
	if uint32(d) < uint32(cn) {
		goto M
	}
	ac = cn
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
	co = c + K
	ey = *(*int32)(unsafe.Add(a, uint32(co+4)))
	ez = *(*int32)(unsafe.Add(a, uint32(co)))
	if (ey|ez)&-2139062144 != 0 {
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
	eG = int32(*(*int8)(unsafe.Add(a, uint32(c+N))))
	if eG < 0 {
		z = N
		goto g
	}
	cs = N + 1
	if d != cs {
		N = cs
		goto S
	}
t:
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(x))) = 0
T:
	ct = 1
	eH = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if eH != ct {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = 4
	G = ct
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
	eA = m.G1
	eB = int32(*(*uint8)(unsafe.Add(a, uint32(eA+76402+I))))
	switch eB + -2 {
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
	eF = int32(*(*int8)(unsafe.Add(a, uint32(c+ah))))
	if eF <= -65 {
		ai = ah
		goto k
	}
	e = 2203318222848
	goto a
Y:
	af = int32(*(*int8)(unsafe.Add(a, uint32(c+cq))))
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
	L = int32(*(*int8)(unsafe.Add(a, uint32(c+cp))))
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
	eC = int32(*(*int8)(unsafe.Add(a, uint32(c+ae))))
	if -65 < eC {
		e = i
		goto a
	}
	ai = ae
	goto k
X:
	cq = f + 1
	if uint32(cq) < uint32(d) {
		goto Y
	}
	e = 0
	goto a
W:
	cp = f + 1
	if uint32(cp) < uint32(d) {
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
	cr = f + 2
	if uint32(cr) < uint32(d) {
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
	eD = int32(*(*int8)(unsafe.Add(a, uint32(c+cr))))
	if !(eD <= -65) {
		e = 2203318222848
		goto a
	}
	ag = f + 3
	if uint32(d) <= uint32(ag) {
		e = 0
		goto a
	}
	eE = int32(*(*int8)(unsafe.Add(a, uint32(c+ag))))
	if eE < -64 {
		ai = ag
		goto k
	}
	e = 3302829850624
	goto a
U:
	if uint32(d) < 2 {
		goto c
	}
	eI = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if eI != 123 {
		goto m
	}
	cu = d + -1
	eJ = int32(*(*uint8)(unsafe.Add(a, uint32(c+cu))))
	if eJ != 125 {
		goto m
	}
	if w != 0 {
		goto m
	}
	l = cu
	O = 3
	aj = 0
	g = 1
v:
	s = *(*int32)(unsafe.Add(a, uint32(b)+24))
	A = *(*int32)(unsafe.Add(a, uint32(b)+20))
	cQ = 0
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cQ
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cQ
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
	eT = int32(*(*int8)(unsafe.Add(a, uint32(A+g))))
	if eT <= -65 {
		goto i
	}
ah:
	if l == s {
		goto w
	}
	eU = int32(*(*int8)(unsafe.Add(a, uint32(A+l))))
	if eU <= -65 {
		goto i
	}
w:
	if g == l {
		goto ai
	}
	cv = 0
	ak = A + g
	al = O
	am = cv
	an = cv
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
	cy = 0
am:
	P = cy | v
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
	cz = B & 255
	if cz != 1 {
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
	aj = 1
	g = 0
	goto v
m:
	if uint32(d) < 9 {
		goto c
	}
	eK = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if eK != 117 {
		goto c
	}
	eL = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if eL != 114 {
		goto c
	}
	eM = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	if eM != 110 {
		goto c
	}
	eN = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	if eN != 58 {
		goto c
	}
	eO = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if eO != 117 {
		goto c
	}
	eP = int32(*(*uint8)(unsafe.Add(a, uint32(c)+5)))
	if eP != 117 {
		goto c
	}
	eQ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+6)))
	if eQ != 105 {
		goto c
	}
	eR = int32(*(*uint8)(unsafe.Add(a, uint32(c)+7)))
	if eR != 100 {
		goto c
	}
	eS = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if eS != 58 {
		goto c
	}
	if uint32(w+-1) <= 2 {
		goto c
	}
	l = d
	O = 4
	aj = 0
	g = 9
	goto v
z:
	*(*int32)(unsafe.Add(a, uint32(r+cJ))) = cK
	G = 1
	goto f
A:
	cJ = 4
	cK = cI
	goto z
B:
	*(*int32)(unsafe.Add(a, uint32(r))) = 2
	cI = cH + 1
	goto A
C:
	*(*int32)(unsafe.Add(a, uint32(r))) = 5
	cI = s
	goto A
ai:
	if 1 < uint32(O) {
		cH = 0
		goto B
	}
	goto C
ao:
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = 17179869187
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = s + -24
	cJ = 12
	cK = g + 25
	goto z
i:
	eZ = m.G1
	Fn2785(m, A, s, g, l, eZ+597088)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ap:
	if uint32(Q&255) < 2 {
		goto C
	}
	if E != 4 {
		cH = E
		goto B
	}
	cB = 8
	cC = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if cC == cB {
		goto aq
	}
	R = cC
	F = 0
p:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = F
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 3
	eY = m.G1
	cG = *(*int32)(unsafe.Add(a, uint32(eY+477184+F<<2)))
	ap = R - cG
	aq = cB
	ar = g + cG + 1
	as = 12
	goto y
ak:
	eV = int32(*(*uint8)(unsafe.Add(a, uint32(j)+1)))
	cw = eV & 63
	ao = D & 31
	if !(4294967263 < uint32(D)) {
		u = j + 2
		v = ao<<6 | cw
		goto n
	}
	eW = int32(*(*uint8)(unsafe.Add(a, uint32(j)+2)))
	cx = cw<<6 | eW&63
	if !(4294967280 <= uint32(D)) {
		u = j + 3
		v = cx | ao<<12
		goto n
	}
	eX = int32(*(*uint8)(unsafe.Add(a, uint32(j)+3)))
	u = j + 4
	v = cx<<6 | eX&63 | ao<<18&1835008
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
	cy = 32
	goto am
ar:
	if 4 <= uint32(t) {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(b+16+t<<2))) = C
as:
	if cz != 0 {
		goto at
	}
	cA = 2
au:
	Q = cA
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
	cA = B
	goto au
aq:
	cD = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if cD != 13 {
		R = cD
		F = 1
		goto p
	}
	cE = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if cE != 18 {
		R = cE
		F = 2
		goto p
	}
	cF = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if cF == 23 {
		goto ao
	}
	R = cF
	F = 3
	goto p
}
func Fn2139(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var bF, b, bG, ad, aC, aD, t, bH, bI, h, J, bJ, bK, bL, bM, bN int32
	var K, aE, bO, aF, c, bP, L, bQ, e, bR, aG, bS, bT, aH, ae, af int32
	var aI, aJ, aK, aL, aM, u, v, f, N, n, aN, O, P, Q, w, i int32
	var x, y, z, g, A, B, C, o, D, E, F, bU, aO, aP, aQ, ag int32
	var ah, aR, bV, bW, aS, j, G, ai, bX, R, bY, bZ, b0, b1, b2, aT int32
	var b3, aU, d, b4, aV, aW, b5, p, aX, b6, b7, b8, b9, ca, cb, cc int32
	var cd, aY, ce, q, aZ, cf, a0, a1, a2, a3, cg, a4, a5, S, a6, H int32
	var a7, ch, r, aj, a8, ci, cj, ck, a9, ba, bb, bc, cl, cm, s, ak int32
	var bd, cn, T, co, k, al, be, am, bf, cp, bg, an, ao, cq, cr, cs int32
	var ct, cu, cv, ap, aq, bh, ar, as, bi, bj, bk, at, cw, l, au, bl int32
	var cx, bm, av, cy, cz, cA, cB, cC, bn, U, bo, V, bp, bq, br, W int32
	var bs, bt, X, aw, Y, bu, ax, Z, I, cD, cE, bv, bw, ay, az, aa int32
	var bx, cF, cG, aA, cH, by, ab, bz, bA int32
	var cI, cJ, cK, cL, cM, cN, cO, cP, cQ, cR, cS, cT, cU, cV, cW, cX int64
	var cY, cZ, c0, c1, c2, c3, c4, c5, c6, c7, c8, c9, da, db, dc, dd int64
	var de, df, dg, dh, di, dj, dk, dl, dm, dn, do, dp, dq, dr, bB, ds int64
	var dt, du, dv, dw, dx, dy, dz, dA, dB, dC, dD, dE, dF, dG, bC, bD int64
	var bE, ac, dH, aB, dI, dJ, dK int64
	_, _ = bU, bX
	bF = m.G0
	b = bF - 336
	m.G0 = b
	bG = *(*int32)(unsafe.Add(a, uint32(l2)))
	if bG == -2147483642 {
		goto w
	}
	ad = m.Env.Malloc(m, int32(72))
	a = m.M
	if ad == 0 {
		goto x
	}
	aC = b + 96
	Fn2183(m, aC, l2)
	a = m.M
	aD = b + 200
	Fn2184(m, aD, aC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = -1
	t = m.G1
	cI = *(*int64)(unsafe.Add(a, uint32(t)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(t)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(t)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(t)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(t)+uint32(_consts[72])))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = cM
	base.MemoryCopy(m, ad, aD, int32(72))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = ad
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
b:
	m.G0 = b + 336
	return
y:
	Fn2748(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
z:
	Fn194(m, 1, 3)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	h = m.Env.PySet_New(m, int32(0))
	a = m.M
	if h != 0 {
		goto A
	}
	J = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if J == 0 {
		goto B
	}
	bJ = m.G1
	bK = *(*int32)(unsafe.Add(a, uint32(J)+4))
	bL = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[2])))
	if bL == 2 {
		goto C
	}
	Fn187(m, b+335)
	a = m.M
C:
	bM = m.G1
	bN = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[3])))
	if bK == bN {
		goto D
	}
	K = b + 280
	aE = 0
	bO = m.G0
	aF = 48
	c = bO - aF
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = J
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(aE)
	*(*uint8)(unsafe.Add(a, uint32(c)+36)) = uint8(aE)
	bP = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+47)) = uint8(bP)
	Fn3039(m, c+36, c+47)
	a = m.M
	cN = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(K)+24)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(K)+16)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(K)+8)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(K))) = cQ
	m.G0 = c + aF
E:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	L = b + 280
	cR = *(*int64)(unsafe.Add(a, uint32(L)))
	*(*int64)(unsafe.Add(a, uint32(b)+204)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(L)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+212)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(L)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+220)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(L)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+228)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = cY
	bQ = *(*int32)(unsafe.Add(a, uint32(b)+232))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = bQ
	goto b
x:
	Fn2748(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
w:
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+38)))
	if bH != 2 {
		goto g
	}
	bI = 1
	*(*uint8)(unsafe.Add(a, uint32(l3)+38)) = uint8(bI)
	goto g
h:
	bz = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bz {
		goto b
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bA
	if bA != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto b
F:
	aa = m.Env.Malloc(m, int32(3))
	a = m.M
	if aa == 0 {
		goto z
	}
	bx = m.G1
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(bx)+uint32(_consts[73]))))
	*(*uint8)(unsafe.Add(a, uint32(aa)+2)) = uint8(cF)
	cG = int32(*(*uint16)(unsafe.Add(a, uint32(bx)+uint32(_consts[74]))))
	*(*uint16)(unsafe.Add(a, uint32(aa))) = uint16(cG)
	aA = m.Env.Malloc(m, int32(72))
	a = m.M
	if aA == 0 {
		goto y
	}
	cH = m.G0
	by = 16
	ab = cH - by
	m.G0 = ab
	Fn2183(m, ab, l2)
	a = m.M
	Fn2184(m, b+200, ab)
	a = m.M
	m.G0 = ab + by
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = -1
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = bv
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = bw
	*(*int64)(unsafe.Add(a, uint32(b)+228)) = 3
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = 15032385561
	base.MemoryCopy(m, aA, b+200, int32(72))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aA
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	goto h
d:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aB
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ay
	*(*int32)(unsafe.Add(a, uint32(l0))) = az
	dI = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = dI
	dJ = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = dJ
	dK = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = dK
	goto h
i:
	cE = *(*int32)(unsafe.Add(a, uint32(l1)))
	if cE != 1 {
		goto G
	}
	bv = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bw = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if uint32(bv) < uint32(bw) {
		goto F
	}
G:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = h
	goto b
H:
	Fn1268(m, b+4)
	a = m.M
	goto i
j:
	dH = *(*int64)(unsafe.Add(a, uint32(b)+8))
	cD = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ay = cD
	az = 0
	aB = dH
	goto d
k:
	if B == 0 {
		goto H
	}
	goto j
c:
	Fn1268(m, b+4)
	a = m.M
	if I != -1 {
		ay = Z
		az = I
		aB = ac
		goto d
	}
	goto i
D:
	Fn193(m, J)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
A:
	e = b + 72
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+33)))
	aG = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	bS = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bT = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	aH = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(aH)+12))
	af = *(*int32)(unsafe.Add(a, uint32(aH)+16))
	aI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = 34359738368
	if af != 0 {
		goto I
	}
	aJ = 2
J:
	if af != 0 {
		goto K
	}
	aK = 0
L:
	aL = 8
	aM = 4
	u = ae + af<<(uint(aM)%32)
	v = b + 216
	f = b + 208
	N = b + 24
	n = b + 16 | aM
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+37)))
	O = 0
	P = b + 256
	w = ae
	x = O
	z = aJ
	A = ae + aK
	C = O
	D = aL
	F = O
	Q = w
	i = x
	y = z
	g = A
	B = C
	o = D
	E = F
l:
	bU = base.B2i32(g != u)
	if g != u {
		goto M
	}
	aO = 2
	if y != aO {
		aQ = aN
		ag = aO
		ah = u
		goto m
	}
	goto k
B:
	Fn189(m, b+280)
	a = m.M
	goto E
I:
	aJ = aI
	goto J
K:
	aK = 16
	goto L
m:
	*(*uint8)(unsafe.Add(a, uint32(l3)+37)) = uint8(aQ)
	if y&1 == 0 {
		goto N
	}
	aR = b + 200
	Fn2024(m, aR|4, b+96)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = -2147483620
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = 0
	Fn2212(m, b+56, aR, l2, E)
	a = m.M
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+64))
	bV = *(*int32)(unsafe.Add(a, uint32(b)+60))
	bW = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Z = bV
	I = bW
	ac = cZ
	goto c
M:
	if y == 2 {
		goto k
	}
	aP = 0
	aQ = aP
	ag = aP
	ah = g + 16
	goto m
N:
	aS = base.B2i32(g == u)
	Fn1873(m, b+200, bT+aL, Q, l3)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(b)+204))
	G = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if G != -1 {
		goto O
	}
	ai = m.Env.PySet_Add(m, h, j)
	a = m.M
	bX = base.B2i32(-1 < ai)
	if -1 < ai {
		goto P
	}
	R = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if R == 0 {
		goto Q
	}
	bY = m.G1
	bZ = *(*int32)(unsafe.Add(a, uint32(R)+4))
	b0 = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[2])))
	if b0 == 2 {
		goto R
	}
	Fn187(m, b+335)
	a = m.M
R:
	b1 = m.G1
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[3])))
	if bZ == b2 {
		goto S
	}
	aT = 0
	b3 = m.G0
	aU = 48
	d = b3 - aU
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = R
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(aT)
	*(*uint8)(unsafe.Add(a, uint32(d)+36)) = uint8(aT)
	b4 = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+47)) = uint8(b4)
	Fn3039(m, d+36, d+47)
	a = m.M
	c0 = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(f))) = c3
	m.G0 = d + aU
	c4 = *(*int64)(unsafe.Add(a, uint32(f)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(f)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = c7
T:
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = da
	db = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = db
P:
	aV = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aV {
		goto n
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aW
	if aW != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
n:
	if -1 < ai {
		goto U
	}
	dc = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = de
	df = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = df
	b5 = m.G7
	p = *(*int32)(unsafe.Add(a, uint32(b5)))
	aX = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741824 <= aX {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = aX + 1
V:
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+124)))
	if b6 == 3 {
		goto W
	}
	b7 = Fn615(m, b+96)
	a = m.M
	aY = b7
X:
	ce = *(*int32)(unsafe.Add(a, uint32(aY)))
	q = *(*int32)(unsafe.Add(a, uint32(ce)+4))
	aZ = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aZ {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = aZ + 1
Y:
	cf = m.Env.PyErr_GivenExceptionMatches(m, q, p)
	a = m.M
	a0 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < a0 {
		goto o
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = a1
	if a1 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
o:
	a2 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < a2 {
		goto p
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = a3
	if a3 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
p:
	if cf != 0 {
		goto Z
	}
	dk = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+204)) = dk
	dl = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(n))) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+212)) = dm
	dn = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = dn
	do = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+220)) = do
	dp = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(n)+16)) = dp
	dq = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+228)) = dq
	dr = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(n)+24)) = dr
	cg = *(*int32)(unsafe.Add(a, uint32(b)+232))
	*(*int32)(unsafe.Add(a, uint32(n)+32)) = cg
	bB = *(*int64)(unsafe.Add(a, uint32(b)+24))
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	ds = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(e))) = ds
	dt = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = dt
	du = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = du
	a5 = 1
	if aS == 0 {
		Z = a4
		I = a5
		ac = bB
		goto c
	}
	bb = a4
	bc = a5
	bD = bB
aa:
	Fn1268(m, b+4)
	a = m.M
	ay = bb
	az = bc
	aB = bD
	goto d
e:
	bu = E + 1
	if bR&1 == 0 {
		w = g
		x = aw
		z = ag
		A = ah
		C = X
		D = Y
		F = bu
		Q = w
		i = x
		y = z
		g = A
		B = C
		o = D
		E = F
		goto l
	}
	ax = 0
	if X == ax {
		w = g
		x = ax
		z = ag
		A = ah
		C = ax
		D = Y
		F = bu
		Q = w
		i = x
		y = z
		g = A
		B = C
		o = D
		E = F
		goto l
	}
	goto j
f:
	X = B
	aw = i
	Y = o
	goto e
ab:
	Fn1261(m, b+16)
	a = m.M
	goto f
ac:
	Fn194(m, 8, 48)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ad:
	Fn2748(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	bt = m.G1
	Fn217(m, bt+211340, 81, bt+525932)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
S:
	Fn193(m, R)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
r:
	if base.B2i32(aN&255 != O)&aS != 0 {
		goto ae
	}
	cn = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if uint32(s) <= uint32(cn-i) {
		goto af
	}
	T = b + 4
	co = m.G0
	k = co - 16
	m.G0 = k
	al = s + i
	if uint32(s) <= uint32(al) {
		goto ag
	}
	be = 0
	Fn257(m, be, be)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ah:
	cl = *(*int32)(unsafe.Add(a, uint32(b)+28))
	cm = *(*int32)(unsafe.Add(a, uint32(b)+24))
	s = cl
	ak = cm
	bd = base.B2i32(j == 0)
	goto r
O:
	dA = *(*int64)(unsafe.Add(a, uint32(f)+24))
	*(*int64)(unsafe.Add(a, uint32(N)+24)) = dA
	dB = *(*int64)(unsafe.Add(a, uint32(f)+16))
	*(*int64)(unsafe.Add(a, uint32(N)+16)) = dB
	dC = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(N)+8)) = dC
	dD = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(N))) = dD
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = G
	switch G {
	case 0:
		goto ah
	default:
	case 2:
		goto ab
	}
	dE = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(e))) = dE
	dF = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = dF
	dG = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = dG
	bC = *(*int64)(unsafe.Add(a, uint32(b)+24))
	if g != u {
		Z = j
		I = G
		ac = bC
		goto c
	}
	bb = j
	bc = G
	bD = bC
	goto aa
Q:
	Fn189(m, b+96)
	a = m.M
	goto T
W:
	cc = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if cc != 1 {
		goto q
	}
	cd = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if cd != 0 {
		goto q
	}
	aY = b + 120
	goto X
U:
	if bS == 0 {
		goto f
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if uint32(b8) <= uint32(aG) {
		X = B
		aw = i
		Y = o
		goto e
	}
	b9 = m.G1
	Fn655(m, b+212, b9+42216, 3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = aG
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = 2147483674
	Fn2204(m, b+96, b+200, l2)
	a = m.M
	dg = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(e))) = dg
	dh = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = di
	ca = *(*int32)(unsafe.Add(a, uint32(b)+96))
	cb = *(*int32)(unsafe.Add(a, uint32(b)+100))
	dj = *(*int64)(unsafe.Add(a, uint32(b)+104))
	Z = cb
	I = ca
	ac = dj
	goto c
Z:
	S = m.Env.Malloc(m, int32(72))
	a = m.M
	if S == 0 {
		goto ad
	}
	a6 = b + 312
	Fn2183(m, a6, Q)
	a = m.M
	H = m.G1
	a7 = b + 200
	Fn2184(m, a7, a6)
	a = m.M
	dv = *(*int64)(unsafe.Add(a, uint32(H)+uint32(_consts[75])))
	*(*int64)(unsafe.Add(a, uint32(v)+32)) = dv
	dw = *(*int64)(unsafe.Add(a, uint32(H)+uint32(_consts[76])))
	*(*int64)(unsafe.Add(a, uint32(v)+24)) = dw
	dx = *(*int64)(unsafe.Add(a, uint32(H)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(a, uint32(v)+16)) = dx
	dy = *(*int64)(unsafe.Add(a, uint32(H)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(a, uint32(v)+8)) = dy
	dz = *(*int64)(unsafe.Add(a, uint32(H)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(v))) = dz
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = -1
	base.MemoryCopy(m, S, a7, int32(72))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 4294967296
	ch = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if ch == 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+120))
	aj = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if aj == 0 {
		goto ai
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(r)))
	if a8 == 0 {
		goto aj
	}
	m.T0[a8].(func(*base.Module, int32))(m, aj)
	a = m.M
aj:
	ci = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if ci == 0 {
		goto a
	}
	m.Env.Free(m, aj)
	a = m.M
a:
	s = 1
	ak = S
	bd = 0
	goto r
ai:
	cj = m.G1
	ck = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[67])))
	if !(0 < ck) {
		Fn224(m, r)
		a = m.M
		goto a
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < a9 {
		goto a
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ba
	if ba != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	goto a
ae:
	Fn1268(m, n)
	a = m.M
	goto f
s:
	if bd != 0 {
		goto ak
	}
	m.Env.Free(m, ak)
	a = m.M
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = W
	X = W
	aw = W
	Y = bs
	goto e
t:
	bh = 72
	bE = base.I64_extend_i32_u(E)
	ar = aq + ap*bh
	as = ak
	bi = ap
	bj = s * bh
al:
	base.MemoryCopy(m, b+200, as, int32(72))
	bk = *(*int32)(unsafe.Add(a, uint32(b)+256))
	if bk == -1 {
		goto am
	}
	at = *(*int32)(unsafe.Add(a, uint32(b)+264))
	if at != bk {
		goto u
	}
	cw = m.G0
	l = cw - 16
	m.G0 = l
	au = 4
	bl = *(*int32)(unsafe.Add(a, uint32(P)))
	cx = *(*int32)(unsafe.Add(a, uint32(P)+4))
	bm = bl << 1
	if uint32(au) < uint32(bm) {
		goto an
	}
	av = au
ao:
	Fn259(m, l+au, bl, cx, av, 8, 16)
	a = m.M
	cy = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if cy != 1 {
		goto ap
	}
	cz = *(*int32)(unsafe.Add(a, uint32(l)+8))
	cA = *(*int32)(unsafe.Add(a, uint32(l)+12))
	Fn257(m, cz, cA)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
af:
	if s == 0 {
		W = i
		bs = o
		goto s
	}
	ap = i
	aq = o
	goto t
aq:
	cu = *(*int32)(unsafe.Add(a, uint32(b)+8))
	cv = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ap = cv
	aq = cu
	goto t
ag:
	am = 4
	bf = *(*int32)(unsafe.Add(a, uint32(T)))
	cp = *(*int32)(unsafe.Add(a, uint32(T)+4))
	bg = bf << 1
	if uint32(al) < uint32(bg) {
		goto ar
	}
	an = al
as:
	if uint32(an) < uint32(am) {
		goto at
	}
	ao = an
au:
	Fn259(m, k+am, bf, cp, ao, 8, 72)
	a = m.M
	cq = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if cq != 1 {
		goto av
	}
	cr = *(*int32)(unsafe.Add(a, uint32(k)+8))
	cs = *(*int32)(unsafe.Add(a, uint32(k)+12))
	Fn257(m, cr, cs)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ar:
	an = bg
	goto as
at:
	ao = am
	goto au
av:
	ct = *(*int32)(unsafe.Add(a, uint32(k)+8))
	*(*int32)(unsafe.Add(a, uint32(T))) = ao
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = ct
	m.G0 = k + 16
	goto aq
aw:
	W = bq
	bs = aq
	goto s
v:
	V = 72
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = bo
	bp = b + 96
	base.MemoryCopy(m, bp, b+200, V)
	base.MemoryCopy(m, ar, bp, V)
	bq = bi + 1
	br = bj + -72
	if br != 0 {
		ar = ar + V
		as = as + V
		bi = bq
		bj = br
		goto al
	}
	goto aw
am:
	U = m.Env.Malloc(m, int32(48))
	a = m.M
	if U == 0 {
		goto ac
	}
	*(*int64)(unsafe.Add(a, uint32(U)+8)) = bE
	*(*int32)(unsafe.Add(a, uint32(U))) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = 3
	bo = 1
	goto v
u:
	cC = *(*int32)(unsafe.Add(a, uint32(b)+260))
	bn = cC + at<<4
	*(*int64)(unsafe.Add(a, uint32(bn)+8)) = bE
	*(*int32)(unsafe.Add(a, uint32(bn))) = 2
	bo = at + 1
	goto v
an:
	av = bm
	goto ao
ap:
	cB = *(*int32)(unsafe.Add(a, uint32(l)+8))
	*(*int32)(unsafe.Add(a, uint32(P))) = av
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = cB
	m.G0 = l + 16
	goto u
}
func Fn2164(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var bF, b, bG, ad, aC, aD, t, bH, bI, i, J, bJ, bK, bL, bM, bN int32
	var K, aE, bO, aF, c, bP, L, bQ, e, bR, aG, bS, bT, aH, ae, af int32
	var aI, aJ, aK, aL, aM, u, v, f, N, n, aN, O, P, Q, w, j int32
	var x, y, z, g, A, B, C, o, D, E, F, bU, aO, aP, aQ, ag int32
	var ah, aR, bV, bW, aS, h, G, ai, bX, R, bY, bZ, b0, b1, b2, aT int32
	var b3, aU, d, b4, b5, b6, aV, aW, b7, p, aX, b8, b9, ca, cb, cc int32
	var cd, ce, cf, aY, cg, q, aZ, ch, a0, a1, a2, a3, ci, a4, a5, S int32
	var a6, H, a7, cj, r, aj, a8, ck, cl, cm, a9, ba, bb, bc, cn, co int32
	var s, ak, bd, cp, T, cq, k, al, be, am, bf, cr, bg, an, ao, cs int32
	var ct, cu, cv, cw, cx, ap, aq, bh, ar, as, bi, bj, bk, at, cy, l int32
	var au, bl, cz, bm, av, cA, cB, cC, cD, cE, bn, U, bo, V, bp, bq int32
	var br, W, bs, bt, X, aw, Y, bu, ax, Z, I, cF, cG, bv, bw, ay int32
	var az, aa, bx, cH, aA, cI, by, ab, bz, bA int32
	var cJ, cK, cL, cM, cN, cO, cP, cQ, cR, cS, cT, cU, cV, cW, cX, cY int64
	var cZ, c0, c1, c2, c3, c4, c5, c6, c7, c8, c9, da, db, dc, dd, de int64
	var df, dg, dh, di, dj, dk, dl, dm, dn, do, dp, dq, dr, ds, bB, dt int64
	var du, dv, dw, dx, dy, dz, dA, dB, dC, dD, dE, dF, dG, dH, bC, bD int64
	var bE, ac, dI, aB, dJ, dK, dL, dM int64
	_, _ = bU, bX
	bF = m.G0
	b = bF - 336
	m.G0 = b
	bG = *(*int32)(unsafe.Add(a, uint32(l2)))
	if bG == -2147483642 {
		goto w
	}
	ad = m.Env.Malloc(m, int32(72))
	a = m.M
	if ad == 0 {
		goto x
	}
	aC = b + 96
	Fn2183(m, aC, l2)
	a = m.M
	aD = b + 200
	Fn2184(m, aD, aC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = -1
	t = m.G1
	cJ = *(*int64)(unsafe.Add(a, uint32(t)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(t)+uint32(_consts[81])))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(t)+uint32(_consts[82])))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(t)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(t)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = cN
	base.MemoryCopy(m, ad, aD, int32(72))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = ad
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
b:
	m.G0 = b + 336
	return
y:
	Fn2748(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
z:
	Fn194(m, 1, 9)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	i = m.Env.PyFrozenSet_New(m, int32(0))
	a = m.M
	if i != 0 {
		goto A
	}
	J = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if J == 0 {
		goto B
	}
	bJ = m.G1
	bK = *(*int32)(unsafe.Add(a, uint32(J)+4))
	bL = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[2])))
	if bL == 2 {
		goto C
	}
	Fn187(m, b+335)
	a = m.M
C:
	bM = m.G1
	bN = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[3])))
	if bK == bN {
		goto D
	}
	K = b + 280
	aE = 0
	bO = m.G0
	aF = 48
	c = bO - aF
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = J
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(aE)
	*(*uint8)(unsafe.Add(a, uint32(c)+36)) = uint8(aE)
	bP = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+47)) = uint8(bP)
	Fn3039(m, c+36, c+47)
	a = m.M
	cO = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(K)+24)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(K)+16)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(K)+8)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(K))) = cR
	m.G0 = c + aF
E:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	L = b + 280
	cS = *(*int64)(unsafe.Add(a, uint32(L)))
	*(*int64)(unsafe.Add(a, uint32(b)+204)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(L)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+212)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(L)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+220)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(L)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+228)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = cZ
	bQ = *(*int32)(unsafe.Add(a, uint32(b)+232))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = bQ
	goto b
x:
	Fn2748(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
w:
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+38)))
	if bH != 2 {
		goto h
	}
	bI = 1
	*(*uint8)(unsafe.Add(a, uint32(l3)+38)) = uint8(bI)
	goto h
i:
	bz = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bz {
		goto b
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bA
	if bA != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto b
F:
	aa = m.Env.Malloc(m, int32(9))
	a = m.M
	if aa == 0 {
		goto z
	}
	bx = m.G1
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(bx)+uint32(_consts[85]))))
	*(*uint8)(unsafe.Add(a, uint32(aa)+8)) = uint8(cH)
	dM = *(*int64)(unsafe.Add(a, uint32(bx)+uint32(_consts[86])))
	*(*int64)(unsafe.Add(a, uint32(aa))) = dM
	aA = m.Env.Malloc(m, int32(72))
	a = m.M
	if aA == 0 {
		goto y
	}
	cI = m.G0
	by = 16
	ab = cI - by
	m.G0 = ab
	Fn2183(m, ab, l2)
	a = m.M
	Fn2184(m, b+200, ab)
	a = m.M
	m.G0 = ab + by
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = -1
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = bv
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = bw
	*(*int64)(unsafe.Add(a, uint32(b)+228)) = 9
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = 40802189337
	base.MemoryCopy(m, aA, b+200, int32(72))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aA
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	goto i
d:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aB
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ay
	*(*int32)(unsafe.Add(a, uint32(l0))) = az
	dJ = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = dJ
	dK = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = dK
	dL = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = dL
	goto i
j:
	cG = *(*int32)(unsafe.Add(a, uint32(l1)))
	if cG != 1 {
		goto G
	}
	bv = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bw = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if uint32(bv) < uint32(bw) {
		goto F
	}
G:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = i
	goto b
H:
	Fn1268(m, b+4)
	a = m.M
	goto j
k:
	dI = *(*int64)(unsafe.Add(a, uint32(b)+8))
	cF = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ay = cF
	az = 0
	aB = dI
	goto d
l:
	if B == 0 {
		goto H
	}
	goto k
c:
	Fn1268(m, b+4)
	a = m.M
	if I != -1 {
		ay = Z
		az = I
		aB = ac
		goto d
	}
	goto j
D:
	Fn193(m, J)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
A:
	e = b + 72
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+33)))
	aG = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	bS = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bT = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	aH = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(aH)+12))
	af = *(*int32)(unsafe.Add(a, uint32(aH)+16))
	aI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = 34359738368
	if af != 0 {
		goto I
	}
	aJ = 2
J:
	if af != 0 {
		goto K
	}
	aK = 0
L:
	aL = 8
	aM = 4
	u = ae + af<<(uint(aM)%32)
	v = b + 216
	f = b + 208
	N = b + 24
	n = b + 16 | aM
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+37)))
	O = 0
	P = b + 256
	w = ae
	x = O
	z = aJ
	A = ae + aK
	C = O
	D = aL
	F = O
	Q = w
	j = x
	y = z
	g = A
	B = C
	o = D
	E = F
m:
	bU = base.B2i32(g != u)
	if g != u {
		goto M
	}
	aO = 2
	if y != aO {
		aQ = aN
		ag = aO
		ah = u
		goto n
	}
	goto l
B:
	Fn189(m, b+280)
	a = m.M
	goto E
I:
	aJ = aI
	goto J
K:
	aK = 16
	goto L
n:
	*(*uint8)(unsafe.Add(a, uint32(l3)+37)) = uint8(aQ)
	if y&1 == 0 {
		goto N
	}
	aR = b + 200
	Fn2024(m, aR|4, b+96)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = -2147483620
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = 0
	Fn2212(m, b+56, aR, l2, E)
	a = m.M
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+64))
	bV = *(*int32)(unsafe.Add(a, uint32(b)+60))
	bW = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Z = bV
	I = bW
	ac = c0
	goto c
M:
	if y == 2 {
		goto l
	}
	aP = 0
	aQ = aP
	ag = aP
	ah = g + 16
	goto n
N:
	aS = base.B2i32(g == u)
	Fn1873(m, b+200, bT+aL, Q, l3)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(b)+204))
	G = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if G != -1 {
		goto O
	}
	ai = m.Env.PySet_Add(m, i, h)
	a = m.M
	bX = base.B2i32(ai != -1)
	if ai != -1 {
		goto P
	}
	R = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if R == 0 {
		goto Q
	}
	bY = m.G1
	bZ = *(*int32)(unsafe.Add(a, uint32(R)+4))
	b0 = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[2])))
	if b0 == 2 {
		goto R
	}
	Fn187(m, b+335)
	a = m.M
R:
	b1 = m.G1
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[3])))
	if bZ == b2 {
		goto S
	}
	aT = 0
	b3 = m.G0
	aU = 48
	d = b3 - aU
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = R
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(aT)
	*(*uint8)(unsafe.Add(a, uint32(d)+36)) = uint8(aT)
	b4 = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+47)) = uint8(b4)
	Fn3039(m, d+36, d+47)
	a = m.M
	c1 = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(f))) = c4
	m.G0 = d + aU
	c5 = *(*int64)(unsafe.Add(a, uint32(f)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(f)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = c8
T:
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = da
	db = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = db
	dc = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = dc
P:
	b5 = m.G1
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[67])))
	if 0 < b6 {
		goto U
	}
	Fn224(m, h)
	a = m.M
e:
	if ai != -1 {
		goto V
	}
	dd = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = de
	df = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = df
	dg = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = dg
	b7 = m.G7
	p = *(*int32)(unsafe.Add(a, uint32(b7)))
	aX = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741824 <= aX {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = aX + 1
W:
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+124)))
	if b8 == 3 {
		goto X
	}
	b9 = Fn615(m, b+96)
	a = m.M
	aY = b9
Y:
	cg = *(*int32)(unsafe.Add(a, uint32(aY)))
	q = *(*int32)(unsafe.Add(a, uint32(cg)+4))
	aZ = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aZ {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = aZ + 1
Z:
	ch = m.Env.PyErr_GivenExceptionMatches(m, q, p)
	a = m.M
	a0 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < a0 {
		goto o
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = a1
	if a1 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
o:
	a2 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < a2 {
		goto p
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = a3
	if a3 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
p:
	if ch != 0 {
		goto aa
	}
	dl = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+204)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(n))) = dm
	dn = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+212)) = dn
	do = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = do
	dp = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+220)) = dp
	dq = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(n)+16)) = dq
	dr = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+228)) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(n)+24)) = ds
	ci = *(*int32)(unsafe.Add(a, uint32(b)+232))
	*(*int32)(unsafe.Add(a, uint32(n)+32)) = ci
	bB = *(*int64)(unsafe.Add(a, uint32(b)+24))
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	dt = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(e))) = dt
	du = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = du
	dv = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = dv
	a5 = 1
	if aS == 0 {
		Z = a4
		I = a5
		ac = bB
		goto c
	}
	bb = a4
	bc = a5
	bD = bB
ab:
	Fn1268(m, b+4)
	a = m.M
	ay = bb
	az = bc
	aB = bD
	goto d
f:
	bu = E + 1
	if bR&1 == 0 {
		w = g
		x = aw
		z = ag
		A = ah
		C = X
		D = Y
		F = bu
		Q = w
		j = x
		y = z
		g = A
		B = C
		o = D
		E = F
		goto m
	}
	ax = 0
	if X == ax {
		w = g
		x = ax
		z = ag
		A = ah
		C = ax
		D = Y
		F = bu
		Q = w
		j = x
		y = z
		g = A
		B = C
		o = D
		E = F
		goto m
	}
	goto k
g:
	X = B
	aw = j
	Y = o
	goto f
ac:
	Fn1261(m, b+16)
	a = m.M
	goto g
ad:
	Fn194(m, 8, 48)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ae:
	Fn2748(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	bt = m.G1
	Fn217(m, bt+211340, 81, bt+525932)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
S:
	Fn193(m, R)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
r:
	if base.B2i32(aN&255 != O)&aS != 0 {
		goto af
	}
	cp = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if uint32(s) <= uint32(cp-j) {
		goto ag
	}
	T = b + 4
	cq = m.G0
	k = cq - 16
	m.G0 = k
	al = s + j
	if uint32(s) <= uint32(al) {
		goto ah
	}
	be = 0
	Fn257(m, be, be)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ai:
	cn = *(*int32)(unsafe.Add(a, uint32(b)+28))
	co = *(*int32)(unsafe.Add(a, uint32(b)+24))
	s = cn
	ak = co
	bd = base.B2i32(h == 0)
	goto r
O:
	dB = *(*int64)(unsafe.Add(a, uint32(f)+24))
	*(*int64)(unsafe.Add(a, uint32(N)+24)) = dB
	dC = *(*int64)(unsafe.Add(a, uint32(f)+16))
	*(*int64)(unsafe.Add(a, uint32(N)+16)) = dC
	dD = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(N)+8)) = dD
	dE = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(N))) = dE
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = G
	switch G {
	case 0:
		goto ai
	default:
	case 2:
		goto ac
	}
	dF = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(e))) = dF
	dG = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = dG
	dH = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = dH
	bC = *(*int64)(unsafe.Add(a, uint32(b)+24))
	if g != u {
		Z = h
		I = G
		ac = bC
		goto c
	}
	bb = h
	bc = G
	bD = bC
	goto ab
Q:
	Fn189(m, b+96)
	a = m.M
	goto T
U:
	aV = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aV {
		goto e
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aW
	if aW != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto e
X:
	ce = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if ce != 1 {
		goto q
	}
	cf = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if cf != 0 {
		goto q
	}
	aY = b + 120
	goto Y
V:
	if bS == 0 {
		goto g
	}
	ca = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if uint32(ca) <= uint32(aG) {
		X = B
		aw = j
		Y = o
		goto f
	}
	cb = m.G1
	Fn655(m, b+212, cb+42236, 9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = aG
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = 2147483674
	Fn2204(m, b+96, b+200, l2)
	a = m.M
	dh = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(e))) = dh
	di = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = di
	dj = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = dj
	cc = *(*int32)(unsafe.Add(a, uint32(b)+96))
	cd = *(*int32)(unsafe.Add(a, uint32(b)+100))
	dk = *(*int64)(unsafe.Add(a, uint32(b)+104))
	Z = cd
	I = cc
	ac = dk
	goto c
aa:
	S = m.Env.Malloc(m, int32(72))
	a = m.M
	if S == 0 {
		goto ae
	}
	a6 = b + 312
	Fn2183(m, a6, Q)
	a = m.M
	H = m.G1
	a7 = b + 200
	Fn2184(m, a7, a6)
	a = m.M
	dw = *(*int64)(unsafe.Add(a, uint32(H)+uint32(_consts[75])))
	*(*int64)(unsafe.Add(a, uint32(v)+32)) = dw
	dx = *(*int64)(unsafe.Add(a, uint32(H)+uint32(_consts[76])))
	*(*int64)(unsafe.Add(a, uint32(v)+24)) = dx
	dy = *(*int64)(unsafe.Add(a, uint32(H)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(a, uint32(v)+16)) = dy
	dz = *(*int64)(unsafe.Add(a, uint32(H)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(a, uint32(v)+8)) = dz
	dA = *(*int64)(unsafe.Add(a, uint32(H)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(v))) = dA
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = -1
	base.MemoryCopy(m, S, a7, int32(72))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 4294967296
	cj = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if cj == 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+120))
	aj = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if aj == 0 {
		goto aj
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(r)))
	if a8 == 0 {
		goto ak
	}
	m.T0[a8].(func(*base.Module, int32))(m, aj)
	a = m.M
ak:
	ck = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if ck == 0 {
		goto a
	}
	m.Env.Free(m, aj)
	a = m.M
a:
	s = 1
	ak = S
	bd = 0
	goto r
aj:
	cl = m.G1
	cm = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[67])))
	if !(0 < cm) {
		Fn224(m, r)
		a = m.M
		goto a
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < a9 {
		goto a
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ba
	if ba != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	goto a
af:
	Fn1268(m, n)
	a = m.M
	goto g
s:
	if bd != 0 {
		goto al
	}
	m.Env.Free(m, ak)
	a = m.M
al:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = W
	X = W
	aw = W
	Y = bs
	goto f
t:
	bh = 72
	bE = base.I64_extend_i32_u(E)
	ar = aq + ap*bh
	as = ak
	bi = ap
	bj = s * bh
am:
	base.MemoryCopy(m, b+200, as, int32(72))
	bk = *(*int32)(unsafe.Add(a, uint32(b)+256))
	if bk == -1 {
		goto an
	}
	at = *(*int32)(unsafe.Add(a, uint32(b)+264))
	if at != bk {
		goto u
	}
	cy = m.G0
	l = cy - 16
	m.G0 = l
	au = 4
	bl = *(*int32)(unsafe.Add(a, uint32(P)))
	cz = *(*int32)(unsafe.Add(a, uint32(P)+4))
	bm = bl << 1
	if uint32(au) < uint32(bm) {
		goto ao
	}
	av = au
ap:
	Fn259(m, l+au, bl, cz, av, 8, 16)
	a = m.M
	cA = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if cA != 1 {
		goto aq
	}
	cB = *(*int32)(unsafe.Add(a, uint32(l)+8))
	cC = *(*int32)(unsafe.Add(a, uint32(l)+12))
	Fn257(m, cB, cC)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ag:
	if s == 0 {
		W = j
		bs = o
		goto s
	}
	ap = j
	aq = o
	goto t
ar:
	cw = *(*int32)(unsafe.Add(a, uint32(b)+8))
	cx = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ap = cx
	aq = cw
	goto t
ah:
	am = 4
	bf = *(*int32)(unsafe.Add(a, uint32(T)))
	cr = *(*int32)(unsafe.Add(a, uint32(T)+4))
	bg = bf << 1
	if uint32(al) < uint32(bg) {
		goto as
	}
	an = al
at:
	if uint32(an) < uint32(am) {
		goto au
	}
	ao = an
av:
	Fn259(m, k+am, bf, cr, ao, 8, 72)
	a = m.M
	cs = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if cs != 1 {
		goto aw
	}
	ct = *(*int32)(unsafe.Add(a, uint32(k)+8))
	cu = *(*int32)(unsafe.Add(a, uint32(k)+12))
	Fn257(m, ct, cu)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
as:
	an = bg
	goto at
au:
	ao = am
	goto av
aw:
	cv = *(*int32)(unsafe.Add(a, uint32(k)+8))
	*(*int32)(unsafe.Add(a, uint32(T))) = ao
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = cv
	m.G0 = k + 16
	goto ar
ax:
	W = bq
	bs = aq
	goto s
v:
	V = 72
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = bo
	bp = b + 96
	base.MemoryCopy(m, bp, b+200, V)
	base.MemoryCopy(m, ar, bp, V)
	bq = bi + 1
	br = bj + -72
	if br != 0 {
		ar = ar + V
		as = as + V
		bi = bq
		bj = br
		goto am
	}
	goto ax
an:
	U = m.Env.Malloc(m, int32(48))
	a = m.M
	if U == 0 {
		goto ad
	}
	*(*int64)(unsafe.Add(a, uint32(U)+8)) = bE
	*(*int32)(unsafe.Add(a, uint32(U))) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = 3
	bo = 1
	goto v
u:
	cE = *(*int32)(unsafe.Add(a, uint32(b)+260))
	bn = cE + at<<4
	*(*int64)(unsafe.Add(a, uint32(bn)+8)) = bE
	*(*int32)(unsafe.Add(a, uint32(bn))) = 2
	bo = at + 1
	goto v
ao:
	av = bm
	goto ap
aq:
	cD = *(*int32)(unsafe.Add(a, uint32(l)+8))
	*(*int32)(unsafe.Add(a, uint32(P))) = av
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = cD
	m.G0 = l + 16
	goto u
}
func Fn2322(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var bL, b, bM, bN, af, ag, bO, bP, d, n, H, ah, bQ, bR, c, o int32
	var p, ai, aj, ak, al, q, bS, bT, bU, bV, bW, g, am, bX, bY, I int32
	var bZ, an, ao, ap, aq, ar, b0, as, at, r, b1, b2, b3, s, b4, t int32
	var J, u, j, b5, au, av, v, aw, ax, ay, w, x, y, b6, b7, b8 int32
	var b9, z, A, az, B, ca, cb, cc, cd, K, ce, aA, aB, aC, aD, cf int32
	var cg, aE, aF, aG, aH, C, ch, ci, D, cj, E, ck, cl, cm, cn, co int32
	var cp, cq, aI, h, e, aJ, cr, L, N, O, P, aK, aL, aM, Q, R int32
	var S, T, aN, aO, U, k, i, f, aP, cs, V, W, X, Y, aQ, aR int32
	var aS, Z, aa, ab, ac, aT, aU, ad, l, ct, F, cu, cv, cw, cx, cy int32
	var cz, cA, G, cB, cC, cD, cE, cF, cG, aV, aW, aX, aY, aZ, a0, a1 int32
	var a2, a3, a4 int32
	var cH, cI, cJ, cK, cL, cM, a5, a6, a7, a8, cN, cO, cP, cQ, cR, cS int64
	var cT, cU, cV, cW, cX, cY, cZ, c0, a9, ba, bb, bc, bd, be, bf, bg int64
	var bh, bi, bj, bk, c1, bl, bm, bn, ae, c2, bo, bp, bq, c3, c4, br int64
	var bs, bt, bu, c5, c6, c7, c8, bv, bw, bx, by, c9, da, db, dc, bz int64
	var bA, bB, bC, dd, de, df, dg, bD, bE, bF, bG, dh, di, dj, dk, bH int64
	var bI, bJ, bK, dl, dm, dn, do int64
	bL = m.G0
	b = bL - 240
	m.G0 = b
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+81)))
	Fn1773(m, b+64, l2, l3, bM)
	a = m.M
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(b)+76)))
	if bN != 2 {
		goto v
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(b)+64)))
	ag = m.G1
	bO = *(*int32)(unsafe.Add(a, uint32(ag+600112+af<<2)))
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(af+(ag+490916)))))
	d = m.Env.Malloc(m, int32(72))
	a = m.M
	if d == 0 {
		goto w
	}
	if l3 == 0 {
		H = 1
		goto o
	}
	n = m.Env.Malloc(m, l3)
	a = m.M
	if n == 0 {
		goto x
	}
	if l3 == 0 {
		H = n
		goto o
	}
	base.MemoryCopy(m, n, l2, l3)
	H = n
o:
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = -1
	ah = 0
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = ah
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = bP
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = bO
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = -2147483566
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l3
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = H
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = l3
	*(*int32)(unsafe.Add(a, uint32(d))) = -2147483643
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 1
	cH = *(*int64)(unsafe.Add(a, uint32(b)+116))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(b)+124))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = cI
	*(*int32)(unsafe.Add(a, uint32(l0))) = ah
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = cK
a:
	m.G0 = b + 240
	return
p:
	am = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+76)))
	if am == 255 {
		goto j
	}
	Fn478(m, b+152, b+224)
	a = m.M
	bX = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if bX == 0 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	cR = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+116)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+124)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+132)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+140)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = cY
	bY = *(*int32)(unsafe.Add(a, uint32(b)+144))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = bY
b:
	aV = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aV {
		goto q
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aW
	if aW != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
q:
	switch p {
	case 0:
		goto a
	case 1:
		goto z
	default:
	}
	aX = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aX {
		goto a
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aY
	if aY != 0 {
		goto a
	}
r:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto a
f:
	g = c
	goto p
x:
	Fn194(m, 1, l3)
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
v:
	cL = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = cM
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+38)))
	if 254 <= uint32((bQ+-1)&255) {
		goto A
	}
	bR = 0
	*(*uint8)(unsafe.Add(a, uint32(l4)+38)) = uint8(bR)
A:
	c = *(*int32)(unsafe.Add(a, uint32(b)+224))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(b)+236)))
	if 1 < uint32(o) {
		goto B
	}
	p = 0
C:
	switch p {
	default:
	case 1:
		goto D
	case 2:
		goto E
	}
	if 2 <= uint32(o) {
		goto f
	}
	al = 1
	if o&al != 0 {
		goto F
	}
	q = -1
G:
	bS = *(*int32)(unsafe.Add(a, uint32(b)+228))
	bT = *(*int32)(unsafe.Add(a, uint32(b)+232))
	Fn1346(m, b+112, c*q, bS*q, bT*q)
	a = m.M
	bU = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if bU != 0 {
		goto H
	}
	bV = *(*int32)(unsafe.Add(a, uint32(b)+116))
	g = bV
	goto p
s:
	*(*int32)(unsafe.Add(a, uint32(c))) = ak + 1
	goto f
E:
	aj = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741824 <= aj {
		goto f
	}
	ak = aj
	goto s
D:
	ai = *(*int32)(unsafe.Add(a, uint32(c)))
	if ai < 1073741824 {
		ak = ai
		goto s
	}
	goto f
B:
	p = o + -1
	goto C
F:
	q = al
	goto G
H:
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a8
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+116)) = a8
	cN = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = cN
	*(*int64)(unsafe.Add(a, uint32(b)+124)) = a7
	cO = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = cO
	*(*int64)(unsafe.Add(a, uint32(b)+132)) = a6
	cP = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = cP
	*(*int64)(unsafe.Add(a, uint32(b)+140)) = a5
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = cQ
	bW = *(*int32)(unsafe.Add(a, uint32(b)+144))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = bW
	goto a
t:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto a
I:
	a3 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a3 {
		goto a
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a4
	if a4 != 0 {
		goto a
	}
	goto t
J:
	a1 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a1 {
		goto a
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a2
	if a2 == 0 {
		goto t
	}
	goto a
K:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(f)+12)))
	if cA != 0 {
		goto L
	}
	G = -1
M:
	cB = *(*int32)(unsafe.Add(a, uint32(f)))
	cC = *(*int32)(unsafe.Add(a, uint32(f)+4))
	cD = *(*int32)(unsafe.Add(a, uint32(f)+8))
	Fn1346(m, b+112, G*cB, G*cC, cD*G)
	a = m.M
	cE = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if cE != 1 {
		goto N
	}
	bH = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bK
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+116)) = bK
	dl = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = dl
	*(*int64)(unsafe.Add(a, uint32(b)+124)) = bJ
	dm = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = dm
	*(*int64)(unsafe.Add(a, uint32(b)+132)) = bI
	dn = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = dn
	*(*int64)(unsafe.Add(a, uint32(b)+140)) = bH
	do = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = do
	cF = *(*int32)(unsafe.Add(a, uint32(b)+144))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = cF
	Fn983(m, b+108)
	a = m.M
	goto b
O:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(e)+12)))
	if ct != 0 {
		goto P
	}
	F = -1
Q:
	cu = *(*int32)(unsafe.Add(a, uint32(e)))
	cv = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cw = *(*int32)(unsafe.Add(a, uint32(e)+8))
	Fn1346(m, b+112, F*cu, F*cv, cw*F)
	a = m.M
	cx = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if cx != 1 {
		goto R
	}
	bD = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bG
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+116)) = bG
	dh = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = dh
	*(*int64)(unsafe.Add(a, uint32(b)+124)) = bF
	di = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = di
	*(*int64)(unsafe.Add(a, uint32(b)+132)) = bE
	dj = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = dj
	*(*int64)(unsafe.Add(a, uint32(b)+140)) = bD
	dk = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = dk
	cy = *(*int32)(unsafe.Add(a, uint32(b)+144))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = cy
	Fn983(m, b+108)
	a = m.M
	goto b
j:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = g
	switch p {
	case 0:
		goto a
	case 1:
		goto J
	default:
		goto I
	}
y:
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+164))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+156))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c0
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+12)))
	if I == 2 {
		goto u
	}
	a9 = int64(*(*uint32)(unsafe.Add(a, uint32(b)+52)))
	ba = int64(*(*uint32)(unsafe.Add(a, uint32(b)+48)))
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+60)))
	if bZ != 0 {
		goto S
	}
	bb = ba*-86400 - a9
	bc = bb
	bd = bb >> 63
	an = -1
T:
	be = 0
	m.Env.X__multi3(m, b+32, bc, bd, int64(1000000), be)
	a = m.M
	ao = 1
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bf = base.I64_extend_i32_u(ap)
	aq = *(*int32)(unsafe.Add(a, uint32(l1)))
	bg = base.I64_extend_i32_u(aq)
	if I&ao != 0 {
		goto U
	}
	bh = bg*-86400 - bf
	bi = bh >> 63
	bj = bh
	ar = -1
V:
	b0 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	bk = *(*int64)(unsafe.Add(a, uint32(b)+32))
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+40))
	bl = 0
	m.Env.X__multi3(m, b+16, bj, bi, int64(1000000), bl)
	a = m.M
	bm = *(*int64)(unsafe.Add(a, uint32(b)+16))
	as = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bn = base.I64_extend_i32_s(as * ar)
	ae = bm + bn
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+24))
	bo = c2 + bn>>63 + base.I64_extend_i32_u(base.B2i32(uint64(ae) < uint64(bm)))
	if ae|bo == bl {
		goto W
	}
	bp = base.I64_extend_i32_s(b0 * an)
	bq = bk + bp
	m.Env.X__modti3(m, b, bq, c1+bp>>63+base.I64_extend_i32_u(base.B2i32(uint64(bq) < uint64(bk))), ae, bo)
	a = m.M
	c3 = *(*int64)(unsafe.Add(a, uint32(b)))
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+8))
	if c3|c4 == 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = 0
	at = 1
	if I&at != 0 {
		goto X
	}
	r = -1
Y:
	Fn1346(m, b+112, r*aq, r*ap, as*r)
	a = m.M
	b1 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if b1 != 1 {
		goto Z
	}
	br = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bu
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+116)) = bu
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = c5
	*(*int64)(unsafe.Add(a, uint32(b)+124)) = bt
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = c6
	*(*int64)(unsafe.Add(a, uint32(b)+132)) = bs
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = c7
	*(*int64)(unsafe.Add(a, uint32(b)+140)) = br
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = c8
	b2 = *(*int32)(unsafe.Add(a, uint32(b)+144))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = b2
	Fn983(m, b+192)
	a = m.M
	goto b
c:
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+44)))
	if K == 2 {
		goto g
	}
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(b)+60)))
	if ce != 0 {
		goto aa
	}
	if K&1 != 0 {
		goto g
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	aB = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if aA == aB {
		goto ab
	}
	C = base.B2i32(uint32(aA) < uint32(aB))
k:
	if C == 0 {
		goto h
	}
g:
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+60)))
	if cq == 2 {
		goto ac
	}
	aI = 48
	h = b + aI
	e = l1 + aI
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(e)+12)))
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(h)+12)))
	if cr != 0 {
		goto ad
	}
	if aJ&1 != 0 {
		U = 255
		goto l
	}
	L = *(*int32)(unsafe.Add(a, uint32(e)))
	N = *(*int32)(unsafe.Add(a, uint32(h)))
	if L == N {
		goto ae
	}
	k = base.B2i32(uint32(N) < uint32(L)) - base.B2i32(uint32(L) < uint32(N))
d:
	if base.I32_extend8_s(k) < 0 {
		goto O
	}
ac:
	if am == 2 {
		goto j
	}
	i = b + 48
	f = l1 + 64
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(f)+12)))
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(i)+12)))
	if cs != 0 {
		goto af
	}
	if aP&1 != 0 {
		ad = 255
		goto m
	}
	V = *(*int32)(unsafe.Add(a, uint32(f)))
	W = *(*int32)(unsafe.Add(a, uint32(i)))
	if V == W {
		goto ag
	}
	l = base.B2i32(uint32(W) < uint32(V)) - base.B2i32(uint32(V) < uint32(W))
e:
	if base.I32_extend8_s(l) < 1 {
		goto K
	}
	goto j
i:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	az = 1
	if s&az != 0 {
		goto ah
	}
	B = -1
ai:
	ca = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	Fn1346(m, b+112, B*A, B*ca, z*B)
	a = m.M
	cb = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if cb != 1 {
		goto aj
	}
	bv = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = by
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+116)) = by
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = c9
	*(*int64)(unsafe.Add(a, uint32(b)+124)) = bx
	da = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = da
	*(*int64)(unsafe.Add(a, uint32(b)+132)) = bw
	db = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = db
	*(*int64)(unsafe.Add(a, uint32(b)+140)) = bv
	dc = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = dc
	cc = *(*int32)(unsafe.Add(a, uint32(b)+144))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = cc
	Fn983(m, b+108)
	a = m.M
	goto b
ak:
	b9 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if uint32(b9) <= uint32(v) {
		goto c
	}
	z = v
	A = j
	goto i
W:
	b7 = m.G1
	b8 = m.G1
	Fn217(m, b8+76658, 115, b7+494480)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
u:
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+28)))
	if s == 2 {
		goto c
	}
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+60)))
	if b4 != 0 {
		goto al
	}
	if s&1 != 0 {
		goto c
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	J = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	u = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if J == u {
		goto am
	}
	w = t
	x = J
	y = base.B2i32(uint32(J) <= uint32(u))
n:
	if y == 0 {
		z = w
		A = x
		goto i
	}
	goto c
S:
	bc = ba*86400 + a9
	bd = 0
	an = 1
	goto T
U:
	bi = be
	bj = bg*86400 + bf
	ar = ao
	goto V
X:
	r = at
	goto Y
Z:
	b3 = *(*int32)(unsafe.Add(a, uint32(b)+116))
	Fn2067(m, b+124, b3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = -2147483645
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = -2147483625
	Fn1267(m, l0, b+112, g)
	a = m.M
	goto b
an:
	b6 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if uint32(t) <= uint32(b6) {
		goto c
	}
	z = t
	A = u
	goto i
ao:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	aw = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if aw == j {
		goto ap
	}
	w = v
	x = j
	y = base.B2i32(uint32(aw) <= uint32(j))
	goto n
am:
	au = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	av = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if au == av {
		goto an
	}
	w = t
	x = u
	y = base.B2i32(uint32(au) <= uint32(av))
	goto n
al:
	j = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if s&1 != 0 {
		goto ao
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	z = b5
	A = j
	goto i
ap:
	ax = *(*int32)(unsafe.Add(a, uint32(b)+52))
	ay = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if ax == ay {
		goto ak
	}
	w = v
	x = j
	y = base.B2i32(uint32(ax) <= uint32(ay))
	goto n
ah:
	B = az
	goto ai
aj:
	cd = *(*int32)(unsafe.Add(a, uint32(b)+116))
	Fn2067(m, b+76, cd)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = -2147483645
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = -2147483626
	Fn1267(m, l0, b+64, g)
	a = m.M
	goto b
h:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	D = l1 + 32
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(D)+12)))
	if cj != 0 {
		goto aq
	}
	E = -1
ar:
	ck = *(*int32)(unsafe.Add(a, uint32(D)))
	cl = *(*int32)(unsafe.Add(a, uint32(D)+4))
	cm = *(*int32)(unsafe.Add(a, uint32(D)+8))
	Fn1346(m, b+112, E*ck, E*cl, cm*E)
	a = m.M
	cn = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if cn != 1 {
		goto as
	}
	bz = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bC
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+116)) = bC
	dd = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = dd
	*(*int64)(unsafe.Add(a, uint32(b)+124)) = bB
	de = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = de
	*(*int64)(unsafe.Add(a, uint32(b)+132)) = bA
	df = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = df
	*(*int64)(unsafe.Add(a, uint32(b)+140)) = bz
	dg = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = dg
	co = *(*int32)(unsafe.Add(a, uint32(b)+144))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = co
	Fn983(m, b+108)
	a = m.M
	goto b
at:
	ch = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ci = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	if uint32(ch) < uint32(ci) {
		goto g
	}
	goto h
aa:
	if K&1 == 0 {
		goto h
	}
	aE = *(*int32)(unsafe.Add(a, uint32(b)+48))
	aF = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if aE == aF {
		goto au
	}
	C = base.B2i32(uint32(aE) < uint32(aF))
	goto k
ab:
	aC = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	aD = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aC != aD {
		C = base.B2i32(uint32(aC) < uint32(aD))
		goto k
	}
	cf = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	cg = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if uint32(cf) < uint32(cg) {
		goto g
	}
	goto h
au:
	aG = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aH = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if aG == aH {
		goto at
	}
	C = base.B2i32(uint32(aG) < uint32(aH))
	goto k
aq:
	E = 1
	goto ar
as:
	cp = *(*int32)(unsafe.Add(a, uint32(b)+116))
	Fn2067(m, b+76, cp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = -2147483645
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = -2147483627
	Fn1267(m, l0, b+64, g)
	a = m.M
	goto b
l:
	k = U
	goto d
ad:
	aM = 1
	if aJ&aM == 0 {
		U = aM
		goto l
	}
	Q = *(*int32)(unsafe.Add(a, uint32(h)))
	R = *(*int32)(unsafe.Add(a, uint32(e)))
	if Q == R {
		goto av
	}
	k = base.B2i32(uint32(R) < uint32(Q)) - base.B2i32(uint32(Q) < uint32(R))
	goto d
ae:
	O = *(*int32)(unsafe.Add(a, uint32(e)+4))
	P = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if O != P {
		k = base.B2i32(uint32(P) < uint32(O)) - base.B2i32(uint32(O) < uint32(P))
		goto d
	}
	aK = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aL = *(*int32)(unsafe.Add(a, uint32(h)+8))
	U = base.B2i32(uint32(aL) < uint32(aK)) - base.B2i32(uint32(aK) < uint32(aL))
	goto l
av:
	S = *(*int32)(unsafe.Add(a, uint32(h)+4))
	T = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if S != T {
		k = base.B2i32(uint32(T) < uint32(S)) - base.B2i32(uint32(S) < uint32(T))
		goto d
	}
	aN = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aO = *(*int32)(unsafe.Add(a, uint32(e)+8))
	k = base.B2i32(uint32(aO) < uint32(aN)) - base.B2i32(uint32(aN) < uint32(aO))
	goto d
m:
	l = ad
	goto e
af:
	aS = 1
	if aP&aS == 0 {
		ad = aS
		goto m
	}
	Z = *(*int32)(unsafe.Add(a, uint32(i)))
	aa = *(*int32)(unsafe.Add(a, uint32(f)))
	if Z == aa {
		goto aw
	}
	l = base.B2i32(uint32(aa) < uint32(Z)) - base.B2i32(uint32(Z) < uint32(aa))
	goto e
ag:
	X = *(*int32)(unsafe.Add(a, uint32(f)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if X != Y {
		l = base.B2i32(uint32(Y) < uint32(X)) - base.B2i32(uint32(X) < uint32(Y))
		goto e
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aR = *(*int32)(unsafe.Add(a, uint32(i)+8))
	ad = base.B2i32(uint32(aR) < uint32(aQ)) - base.B2i32(uint32(aQ) < uint32(aR))
	goto m
aw:
	ab = *(*int32)(unsafe.Add(a, uint32(i)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if ab != ac {
		l = base.B2i32(uint32(ac) < uint32(ab)) - base.B2i32(uint32(ab) < uint32(ac))
		goto e
	}
	aT = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aU = *(*int32)(unsafe.Add(a, uint32(f)+8))
	l = base.B2i32(uint32(aU) < uint32(aT)) - base.B2i32(uint32(aT) < uint32(aU))
	goto e
P:
	F = 1
	goto Q
R:
	cz = *(*int32)(unsafe.Add(a, uint32(b)+116))
	Fn2067(m, b+76, cz)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = -2147483645
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = -2147483628
	Fn1267(m, l0, b+64, g)
	a = m.M
	goto b
L:
	G = 1
	goto M
N:
	cG = *(*int32)(unsafe.Add(a, uint32(b)+116))
	Fn2067(m, b+76, cG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = -2147483645
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = -2147483629
	Fn1267(m, l0, b+64, g)
	a = m.M
	goto b
z:
	aZ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aZ {
		goto a
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a0
	if a0 != 0 {
		goto a
	}
	goto r
	goto r
}
func Fn2351(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var a6, b, a7, h, W, a8, a9, ba, bb, X, bc, i, Y, bd, Z, aa int32
	var ab, ac, be, j, ad, bf, bg, bh, bi, ae, bj, k, af, bk, ag, ah int32
	var ai, aj, bl, bm, bn, bo, bp, bq, l, ak, br, bs, bt, al, n, B int32
	var bu, bv, bw, am, an, ao, bx, ap, by, bz, aq, o, C, bA, bB, bC int32
	var ar, D, v, as, bD, bE, bF, bG, bH, bI, at, bJ, c, w, bK, au int32
	var av, bL, aw, ax, bM, ay, p, E, bN, bO, bP, az, aA, aB, bQ, aC int32
	var bR, bS, aD, q, F, bT, bU, bV, aE, G, x, bW, bX, aF, y, d int32
	var bY, H, Q, e, bZ, I, R, J, b0, b1, aG, b2, b3, S, aH, b4 int32
	var b5, b6, aI, r, K, b7, b8, b9, aJ, aK, aL, ca, aM, cb, cc, aN int32
	var s, L, cd, ce, cf, aO, N, z, cg, ch, aP, ci, O, t, cj, aQ int32
	var P, A, aR, f, aS, T, ck, cl, U, aT, cm, g, cn, aU, aV, co int32
	var aW, aX, aY, aZ, a0, cp, cq, a1, cr, cs, ct, cu, a2, cv, cw, cx int32
	var cy, cz, u, V, a3, cA, cB, cC, a4, a5 int32
	var cD, cE, cF, cG, cH, cI, cJ, cK, cL, cM, cN, cO, cP, cQ, cR, cS int64
	var cT, cU, cV, cW, cX, cY, cZ, c0, c1, c2, c3, c4, c5, c6, c7, c8 int64
	var c9, da, db int64
	a6 = m.G0
	b = a6 - 256
	m.G0 = b
	a7 = m.G9
	h = *(*int32)(unsafe.Add(a, uint32(a7)))
	W = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < W {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = W + 1
x:
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+28)))
	if a8 == 3 {
		goto y
	}
	a9 = Fn615(m, l1)
	a = m.M
	X = a9
z:
	bc = *(*int32)(unsafe.Add(a, uint32(X)))
	i = *(*int32)(unsafe.Add(a, uint32(bc)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < Y {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = Y + 1
A:
	bd = m.Env.PyErr_GivenExceptionMatches(m, i, h)
	a = m.M
	Z = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < Z {
		goto f
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aa
	if aa != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
f:
	ab = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ab {
		goto g
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ac
	if ac != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
g:
	if bd != 0 {
		goto B
	}
	be = m.G43
	j = *(*int32)(unsafe.Add(a, uint32(be)))
	ad = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ad {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = ad + 1
C:
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+28)))
	if bf == 3 {
		goto D
	}
	bg = Fn615(m, l1)
	a = m.M
	ae = bg
E:
	bj = *(*int32)(unsafe.Add(a, uint32(ae)))
	k = *(*int32)(unsafe.Add(a, uint32(bj)+4))
	af = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < af {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = af + 1
F:
	bk = m.Env.PyErr_GivenExceptionMatches(m, k, j)
	a = m.M
	ag = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ag {
		goto h
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ah
	if ah != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
h:
	ai = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ai {
		goto i
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aj
	if aj != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
i:
	if bk != 0 {
		goto G
	}
	bl = Fn2260(m, l1)
	a = m.M
	if bl != 0 {
		goto H
	}
	bm = Fn2261(m, l1)
	a = m.M
	if bm != 0 {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	cD = *(*int64)(unsafe.Add(a, uint32(l1)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cG
a:
	m.G0 = b + 256
	return
b:
	cz = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if cz == 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	V = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if V == 0 {
		goto J
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(u)))
	if a3 == 0 {
		goto K
	}
	m.T0[a3].(func(*base.Module, int32))(m, V)
	a = m.M
K:
	cA = *(*int32)(unsafe.Add(a, uint32(u)+4))
	if cA == 0 {
		goto a
	}
	m.Env.Free(m, V)
	a = m.M
	goto a
L:
	cx = m.G1
	cy = m.G1
	Fn217(m, cy+206209, 145, cx+518516)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
M:
	Fn194(m, 8, aQ)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
N:
	cw = m.G1
	Fn225(m, b+168, cw+42018, 15)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
O:
	cv = m.G1
	Fn225(m, b+168, cv+42018, 15)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	a2 = m.G1
	Fn217(m, a2+211340, 81, a2+525932)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
P:
	ct = m.G1
	cu = m.G1
	Fn217(m, cu+206209, 145, ct+494528)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	Fn194(m, 1, e)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
R:
	Fn194(m, 1, d)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
S:
	cs = m.G1
	Fn225(m, b+168, cs+41952, 18)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
T:
	cr = m.G1
	Fn225(m, b+168, cr+41952, 18)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	a1 = m.G1
	Fn217(m, a1+211340, 81, a1+525932)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
U:
	cq = m.G1
	Fn225(m, b+168, cq+41988, 19)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
V:
	cp = m.G1
	Fn225(m, b+168, cp+41988, 19)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	a0 = m.G1
	Fn217(m, a0+211340, 81, a0+525932)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	aZ = m.G1
	Fn217(m, aZ+211340, 81, aZ+525932)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	aY = m.G1
	Fn217(m, aY+211340, 81, aY+525932)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
y:
	ba = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if ba != 1 {
		goto n
	}
	bb = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if bb != 0 {
		goto n
	}
	X = l1 + 24
	goto z
W:
	g = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn356(m, b+80, g)
	a = m.M
	cn = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if cn != 1 {
		goto X
	}
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c7
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	aU = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aU {
		goto b
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aV
	if aV != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto b
o:
	O = *(*int32)(unsafe.Add(a, uint32(S)))
	t = *(*int32)(unsafe.Add(a, uint32(O)+44))
	if t != 0 {
		goto Y
	}
	T = 8
p:
	ck = m.G1
	cl = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[67])))
	if cl <= 0 {
		goto L
	}
	U = *(*int32)(unsafe.Add(a, uint32(O)+48))
	aT = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < aT {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = aT + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = t
	cm = int32(*(*uint16)(unsafe.Add(a, uint32(O)+52)))
	*(*uint16)(unsafe.Add(a, uint32(b)+176)) = uint16(cm)
	Fn2262(m, l0, b+160)
	a = m.M
	goto b
q:
	aP = b + 120
	ci = *(*int32)(unsafe.Add(a, uint32(l)))
	Fn1290(m, aP, ci+40)
	a = m.M
	Fn2347(m, l0, aP, l2, l3)
	a = m.M
	goto b
r:
	aH = m.G1
	b4 = *(*int32)(unsafe.Add(a, uint32(S)))
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(aH)+uint32(_consts[87]))))
	if b5 != 3 {
		goto aa
	}
	aJ = aH + 510144
ab:
	aK = *(*int32)(unsafe.Add(a, uint32(b4)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if aK == aL {
		goto o
	}
	ca = m.Env.PyType_IsSubtype(m, aK, aL)
	a = m.M
	if ca != 0 {
		goto o
	}
	aM = m.G1
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(aM)+uint32(_consts[87]))))
	if cb != 3 {
		goto ac
	}
	aO = aM + 510144
ad:
	N = *(*int32)(unsafe.Add(a, uint32(aO)))
	z = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741824 <= z {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = z + 1
	if z == 1073741823 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = z
	if z != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
c:
	cg = *(*int32)(unsafe.Add(a, uint32(l)))
	Fn345(m, b+8, cg)
	a = m.M
	ch = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if ch == 0 {
		goto W
	}
	cT = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cW
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto b
ae:
	b2 = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if b2 != 1 {
		goto j
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if b3 != 0 {
		goto j
	}
	S = l1 + 24
	goto r
s:
	aF = 1
	y = *(*int32)(unsafe.Add(a, uint32(l)))
	d = *(*int32)(unsafe.Add(a, uint32(y+44)))
	if d == 0 {
		Q = aF
		goto t
	}
	bY = *(*int32)(unsafe.Add(a, uint32(y+40)))
	H = m.Env.Malloc(m, d)
	a = m.M
	if H == 0 {
		goto R
	}
	if d == 0 {
		Q = H
		goto t
	}
	base.MemoryCopy(m, H, bY, d)
	Q = H
t:
	e = *(*int32)(unsafe.Add(a, uint32(y+56)))
	if e == 0 {
		R = aF
		goto u
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(y+52)))
	I = m.Env.Malloc(m, e)
	a = m.M
	if I == 0 {
		goto Q
	}
	if e == 0 {
		R = I
		goto u
	}
	base.MemoryCopy(m, I, bZ, e)
	R = I
u:
	J = *(*int32)(unsafe.Add(a, uint32(y)+60))
	if J == 0 {
		goto v
	}
	b0 = m.G1
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[67])))
	if b1 <= 0 {
		goto P
	}
	aG = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < aG {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = aG + 1
v:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = -2147483588
	Fn2347(m, l0, b+160, l2, l3)
	a = m.M
	goto b
w:
	aA = *(*int32)(unsafe.Add(a, uint32(bD)+4))
	aB = *(*int32)(unsafe.Add(a, uint32(az)))
	if aA == aB {
		goto q
	}
	bQ = m.Env.PyType_IsSubtype(m, aA, aB)
	a = m.M
	if bQ != 0 {
		goto q
	}
	aC = m.G1
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(aC)+uint32(_consts[88]))))
	if bR != 3 {
		goto af
	}
	aE = aC + 510316
ag:
	G = *(*int32)(unsafe.Add(a, uint32(aE)))
	x = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741824 <= x {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = x + 1
	if x == 1073741823 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = x
	if x != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
d:
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+28)))
	if bW == 3 {
		goto ae
	}
	bX = Fn615(m, l1)
	a = m.M
	S = bX
	goto r
ah:
	bM = m.G0
	ay = 16
	p = bM - ay
	m.G0 = p
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = 0
	E = m.G1
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = E + 510516
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = E + 68004
	bN = m.G2
	Fn196(m, b+160, E+510276, bN+6, E+41952, 18, p+4)
	a = m.M
	m.G0 = p + ay
	bO = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if bO != 0 {
		goto T
	}
	bP = *(*int32)(unsafe.Add(a, uint32(b)+164))
	az = bP
	goto w
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = 0
	bK = m.Env.PyUnicode_AsUTF8AndSize(m, c, b+160)
	a = m.M
	if bK != 0 {
		goto aj
	}
	Fn239(m, b+88)
	a = m.M
	cL = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cO
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	au = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < au {
		goto b
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = av
	if av != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto b
I:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 3
	goto b
H:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2
	goto b
G:
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+28)))
	if bF == 3 {
		goto ak
	}
	bG = Fn615(m, l1)
	a = m.M
	at = bG
al:
	bJ = *(*int32)(unsafe.Add(a, uint32(at)))
	c = m.Env.PyObject_Str(m, bJ)
	a = m.M
	if c != 0 {
		goto ai
	}
	w = b + 224
	Fn239(m, w)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	cH = *(*int64)(unsafe.Add(a, uint32(w)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(w)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(w)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(w)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cK
	goto b
B:
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+28)))
	if bn == 3 {
		goto am
	}
	bo = Fn615(m, l1)
	a = m.M
	l = bo
an:
	ak = m.G1
	br = *(*int32)(unsafe.Add(a, uint32(l)))
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(ak)+uint32(_consts[89]))))
	if bs != 3 {
		goto ao
	}
	am = ak + 513852
ap:
	an = *(*int32)(unsafe.Add(a, uint32(br)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(am)))
	if an == ao {
		goto s
	}
	bx = m.Env.PyType_IsSubtype(m, an, ao)
	a = m.M
	if bx != 0 {
		goto s
	}
	ap = m.G1
	by = int32(*(*uint8)(unsafe.Add(a, uint32(ap)+uint32(_consts[89]))))
	if by != 3 {
		goto aq
	}
	ar = ap + 513852
ar:
	D = *(*int32)(unsafe.Add(a, uint32(ar)))
	v = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741824 <= v {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = v + 1
	if v == 1073741823 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = v
	if v != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
e:
	as = m.G1
	bD = *(*int32)(unsafe.Add(a, uint32(l)))
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(as)+uint32(_consts[88]))))
	if bE != 3 {
		goto ah
	}
	az = as + 510316
	goto w
D:
	bh = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if bh != 1 {
		goto m
	}
	bi = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if bi != 0 {
		goto m
	}
	ae = l1 + 24
	goto E
am:
	bp = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if bp != 1 {
		goto l
	}
	bq = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if bq != 0 {
		goto l
	}
	l = l1 + 24
	goto an
ao:
	bt = m.G0
	al = 16
	n = bt - al
	m.G0 = n
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = 0
	B = m.G1
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = B + 514872
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = B + 68004
	bu = m.G2
	Fn196(m, b+160, B+513812, bu+5, B+41988, 19, n+4)
	a = m.M
	m.G0 = n + al
	bv = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if bv != 0 {
		goto V
	}
	bw = *(*int32)(unsafe.Add(a, uint32(b)+164))
	am = bw
	goto ap
aq:
	bz = m.G0
	aq = 16
	o = bz - aq
	m.G0 = o
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = 0
	C = m.G1
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = C + 514872
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = C + 68004
	bA = m.G2
	Fn196(m, b+160, C+513812, bA+5, C+41988, 19, o+4)
	a = m.M
	m.G0 = o + aq
	bB = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if bB != 0 {
		goto U
	}
	bC = *(*int32)(unsafe.Add(a, uint32(b)+164))
	ar = bC
	goto ar
ak:
	bH = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if bH != 1 {
		goto k
	}
	bI = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if bI != 0 {
		goto k
	}
	at = l1 + 24
	goto al
aj:
	cP = *(*int64)(unsafe.Add(a, uint32(l1)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cS
	bL = Fn1888(m, b+8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bL
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = 2147483707
	Fn2347(m, l0, b+160, l2, l3)
	a = m.M
	aw = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aw {
		goto a
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ax
	if ax != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto a
af:
	bS = m.G0
	aD = 16
	q = bS - aD
	m.G0 = q
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = 0
	F = m.G1
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = F + 510516
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = F + 68004
	bT = m.G2
	Fn196(m, b+160, F+510276, bT+6, F+41952, 18, q+4)
	a = m.M
	m.G0 = q + aD
	bU = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if bU != 0 {
		goto S
	}
	bV = *(*int32)(unsafe.Add(a, uint32(b)+164))
	aE = bV
	goto ag
aa:
	b6 = m.G0
	aI = 16
	r = b6 - aI
	m.G0 = r
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = 0
	K = m.G1
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = K + 512124
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = K + 68004
	b7 = m.G2
	Fn196(m, b+160, K+510104, b7+27, K+42018, 15, r+4)
	a = m.M
	m.G0 = r + aI
	b8 = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if b8 != 0 {
		goto O
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(b)+164))
	aJ = b9
	goto ab
ac:
	cc = m.G0
	aN = 16
	s = cc - aN
	m.G0 = s
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = 0
	L = m.G1
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = L + 512124
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = L + 68004
	cd = m.G2
	Fn196(m, b+160, L+510104, cd+27, L+42018, 15, s+4)
	a = m.M
	m.G0 = s + aN
	ce = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if ce != 0 {
		goto N
	}
	cf = *(*int32)(unsafe.Add(a, uint32(b)+164))
	aO = cf
	goto ad
Y:
	cj = *(*int32)(unsafe.Add(a, uint32(O)+40))
	aQ = t * 56
	P = Fn252(m, aQ, 8)
	a = m.M
	if P == 0 {
		goto M
	}
	A = 0
	aR = t
as:
	if t*56 == A {
		T = P
		goto p
	}
	Fn1283(m, b+160, cj+A)
	a = m.M
	f = P + A
	cX = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(f)+48)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(f))) = c3
	aS = aR + -1
	if aS != 0 {
		A = A + 56
		aR = aS
		goto as
	}
	T = P
	goto p
X:
	c8 = *(*int64)(unsafe.Add(a, uint32(l1)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = da
	db = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = db
	co = Fn1888(m, b+48)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = co
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = 2147483706
	Fn2347(m, l0, b+160, l2, l3)
	a = m.M
	aW = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aW {
		goto a
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aX
	if aX != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto a
J:
	cB = m.G1
	cC = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[67])))
	if !(0 < cC) {
		Fn224(m, u)
		a = m.M
		goto a
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < a4 {
		goto a
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = a5
	if a5 != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	goto a
}
func Fn2400(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var aS, cq, b, R, aj, aT, aU, cr, ak, al, am, aV, F, aW, j, cs int32
	var aX, S, h, T, i, z, G, ct, cu, l, aY, aZ, a0, a1, cv, a2 int32
	var a3, a4, cw, cx, cy, cz, cA, a5, an, H, U, ao, I, V, J, A int32
	var cB, n, a6, a7, ap, a8, aq, cC, cD, s, ar, a9, cE, ba, as, bb int32
	var cF, cG, cH, cI, cJ, at, bc, B, K, cK, W, cL, t, au, bd, cM int32
	var be, av, cN, cO, cP, cQ, cR, aw, f, bf, bg, bh, bi, bj, bk, ax int32
	var c, bl, X, bm, bn, g, bo, k, u, ay, bp, cS, bq, br, cT, cU int32
	var cV, az, cW, cX, v, aA, bs, cY, bt, aB, bu, cZ, c0, c1, c2, c3 int32
	var c4, bv, L, c5, Y, c6, w, aC, bw, aD, bx, c7, by, aE, aF, c8 int32
	var c9, da, db, dc, dd, aG, aH, bz, bA, aI, aJ, bB, de, df, bC, bD int32
	var aK, dg, x, aL, bE, dh, bF, aM, di, dj, dk, dl, dm, aN, N, bG int32
	var Z, bH, bI, bJ, aO, bK, aa, ab, ac, bL, bM, bN, bO, ad, bP, bQ int32
	var bR, bS, dn, do, dp, dq, dr, ds, o, d, p, ae, q, dt, du, bT int32
	var bU, y, C, D, E, bV, bW, dv, af, dw, bX, bY, bZ, b0, aP, dx int32
	var ag, dy, b1, b2, b3, dz, dA, b4, b5, ah, b6, dB, dC, dD, dE, aQ int32
	var dF, e, b7, b8, r, O, dG, dH, b9, ca, cb, cc, cd, aR, dI, ai int32
	var dJ, ce, cf, cg, dK, ch, ci, cj, P int32
	var Q, dL, dM, dN, dO, dP, dQ, dR, dS, dT, dU, dV, dW, dX, dY, dZ int64
	var d0, d1, d2, d3, d4, d5, d6, ck, cl, cm, cn, co, cp, d7, d8, d9 int64
	var ea, eb, ec, ed, ee int64
	aS = 0
	cq = m.G0
	b = cq - 256
	m.G0 = b
	R = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aj = *(*int32)(unsafe.Add(a, uint32(R)+8))
	if aj != 0 {
		goto x
	}
	ak = 4
	al = 0
y:
	am = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = am
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ak
	*(*int32)(unsafe.Add(a, uint32(b))) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 34359738368
	if al == am {
		bW = aS
		goto k
	}
	aV = *(*int32)(unsafe.Add(a, uint32(R)+4))
	F = b + 192
	aW = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	j = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+20)))
	aX = cs & 1
	S = b + 240
	h = 0
	T = ak
	i = aV
	Q = 0
	z = 8
	G = aS
z:
	if aX == 0 {
		goto A
	}
	ct = m.G1
	cu = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[67])))
	if cu <= 0 {
		goto B
	}
	l = *(*int32)(unsafe.Add(a, uint32(i)+56))
	aY = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aY {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = aY + 1
C:
	aZ = *(*int32)(unsafe.Add(a, uint32(i)+64))
	a0 = *(*int32)(unsafe.Add(a, uint32(i)+60))
	Fn297(m, b+24, l2)
	a = m.M
	a1 = 1
	cv = *(*int32)(unsafe.Add(a, uint32(b)+24))
	switch cv {
	case 0:
		bn = aZ
		g = l
		bo = a0
		k = a1
		goto l
	default:
		bh = l
		bi = a1
	case 2:
		goto D
	}
E:
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = d2
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = d3
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = d4
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = d5
	bj = 72
	Fn2024(m, b+112|4, b+bj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = -2147483620
	bk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bk
	ax = *(*int32)(unsafe.Add(a, uint32(aW)))
	c = m.Env.Malloc(m, bj)
	a = m.M
	if c == bk {
		goto F
	}
	bl = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < bl {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = bl + 1
G:
	X = m.Env.Malloc(m, int32(48))
	a = m.M
	if X == 0 {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = 2
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ax
	*(*int32)(unsafe.Add(a, uint32(c))) = -1
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = d6
	ck = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = co
	*(*int64)(unsafe.Add(a, uint32(X)+8)) = Q & 4294967295
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ck
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = cl
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = cm
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = cn
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = co
	bm = 1
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = bm
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = X
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = 3
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = bm
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	r = bh
	O = bi
c:
	if O != 1 {
		goto b
	}
	dG = m.G1
	dH = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[67])))
	if 0 < dH {
		goto I
	}
	Fn224(m, r)
	a = m.M
b:
	Fn1268(m, b+12)
	a = m.M
	cb = *(*int32)(unsafe.Add(a, uint32(b)+4))
	cc = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if cc == 0 {
		goto J
	}
	cd = cc
	aR = cb
K:
	dI = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(aR)))
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[67])))
	if 0 < dJ {
		goto L
	}
	Fn224(m, ai)
	a = m.M
g:
	cg = cd + -1
	if cg != 0 {
		cd = cg
		aR = aR + 4
		goto K
	}
J:
	dK = *(*int32)(unsafe.Add(a, uint32(b)))
	if dK == 0 {
		goto M
	}
	m.Env.Free(m, cb)
	a = m.M
M:
	ch = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < ch {
		P = b
		goto d
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(l2))) = ci
	if ci != 0 {
		P = b
		goto d
	}
	cj = b
N:
	m.Env.X_Py_Dealloc(m, l2)
	a = m.M
	P = cj
d:
	m.G0 = P + 256
	return
O:
	Fn440(m, b+184)
	a = m.M
	ah = m.Env.Malloc(m, int32(10))
	a = m.M
	if ah == 0 {
		goto P
	}
	b6 = m.G1
	dB = int32(*(*uint16)(unsafe.Add(a, uint32(b6)+uint32(_consts[90]))))
	*(*uint16)(unsafe.Add(a, uint32(ah)+8)) = uint16(dB)
	ee = *(*int64)(unsafe.Add(a, uint32(b6)+uint32(_consts[91])))
	*(*int64)(unsafe.Add(a, uint32(ah))) = ee
	dC = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	dD = *(*int32)(unsafe.Add(a, uint32(l1)))
	dE = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aQ = *(*int32)(unsafe.Add(a, uint32(dE)))
	dF = *(*int32)(unsafe.Add(a, uint32(R)+8))
	e = m.Env.Malloc(m, int32(72))
	a = m.M
	if e == 0 {
		goto Q
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < b7 {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = b7 + 1
R:
	b8 = -1
	*(*int32)(unsafe.Add(a, uint32(e)+56)) = b8
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = dF
	*(*int64)(unsafe.Add(a, uint32(e)+36)) = 10
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = ah
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = 10
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = dC
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = dD
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = -2147483622
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = aQ
	*(*int32)(unsafe.Add(a, uint32(e))) = b8
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	goto b
S:
	Fn194(m, 4, aT)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
x:
	aT = aj << 2
	aU = m.Env.Malloc(m, aT)
	a = m.M
	if aU == 0 {
		goto S
	}
	cr = *(*int32)(unsafe.Add(a, uint32(R)+8))
	ak = aU
	al = cr
	goto y
k:
	Fn297(m, b+184, l2)
	a = m.M
	dv = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if dv != 2 {
		goto O
	}
	af = l0 + 4
	if bW == 0 {
		goto T
	}
	dw = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(af)+8)) = dw
	ec = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(af))) = ec
	bX = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = bX
	bY = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bZ = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if bZ == bX {
		goto U
	}
	b0 = bZ
	aP = bY
V:
	dx = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(aP)))
	dy = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[67])))
	if 0 < dy {
		goto W
	}
	Fn224(m, ag)
	a = m.M
h:
	b3 = b0 + -1
	if b3 != 0 {
		b0 = b3
		aP = aP + 4
		goto V
	}
U:
	dz = *(*int32)(unsafe.Add(a, uint32(b)))
	if dz == 0 {
		goto m
	}
	m.Env.Free(m, bY)
	a = m.M
m:
	b4 = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < b4 {
		P = b
		goto d
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(l2))) = b5
	if b5 != 0 {
		P = b
		goto d
	}
	cj = b
	goto N
X:
	bW = y
	goto k
a:
	bV = i + 72
	if bV != aV+al*72 {
		h = y
		T = C
		i = bV
		Q = Q + 1
		z = D
		G = E
		goto z
	}
	goto X
e:
	if ae != 1 {
		y = o
		C = d
		D = p
		E = q
		goto a
	}
	dt = m.G1
	du = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[67])))
	if 0 < du {
		goto Y
	}
	Fn224(m, d)
	a = m.M
	y = o
	C = d
	D = p
	E = q
	goto a
Z:
	Fn194(m, 8, 48)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	dr = m.G1
	ds = m.G1
	Fn217(m, ds+206209, 145, dr+518612)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
H:
	Fn194(m, 8, 48)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
F:
	Fn2748(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	Fn194(m, 8, 48)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	dp = m.G1
	dq = m.G1
	Fn217(m, dq+206209, 145, dp+518612)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
B:
	dn = m.G1
	do = m.G1
	Fn217(m, do+206209, 145, dn+518612)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	u = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = u
	ay = *(*int32)(unsafe.Add(a, uint32(i)+56))
	bp = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < bp {
		bq = ay
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = bp + 1
	cS = *(*int32)(unsafe.Add(a, uint32(i)+56))
	bq = cS
ad:
	br = *(*int32)(unsafe.Add(a, uint32(j)+24))
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = bq
	cT = *(*int32)(unsafe.Add(a, uint32(i)+68))
	Fn1891(m, b+72, cT+8, b+68, j)
	a = m.M
	cU = *(*int32)(unsafe.Add(a, uint32(b)+72))
	switch cU + 1 {
	case 0:
		goto ae
	case 1:
		goto af
	default:
	}
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = d7
	d8 = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = d8
	d9 = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = d9
	ea = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ea
	eb = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l0))) = eb
	ad = *(*int32)(unsafe.Add(a, uint32(j)+24))
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = br
	if ad == 0 {
		goto i
	}
	bP = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < bP {
		goto i
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = bQ
	if bQ != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
i:
	bR = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bR {
		r = g
		O = k
		goto c
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bS
	if bS != 0 {
		r = g
		O = k
		goto c
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	r = g
	O = k
	goto c
n:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = an
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = I
	J = b + 184
	A = b + 112
	cB = m.G0
	n = cB - 32
	m.G0 = n
	a6 = *(*int32)(unsafe.Add(a, uint32(U+8)))
	if 2 < a6 {
		goto ag
	}
	a7 = 44
ah:
	switch a7 {
	default:
	case 2, 12:
		goto ai
	case 52:
		goto aj
	case 58, 59:
		goto ak
	case 61:
		goto al
	}
	Fn2377(m, J, A)
	a = m.M
f:
	m.G0 = n + 32
	ap = *(*int32)(unsafe.Add(a, uint32(b)+188))
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if a8 == -1 {
		goto am
	}
	dN = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = dN
	dO = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = dO
	dP = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = dP
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dQ
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ap
	*(*int32)(unsafe.Add(a, uint32(l0))) = a8
	r = H
	O = I
	goto c
D:
	cy = m.G1
	cz = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[67])))
	if cz <= 0 {
		goto ac
	}
	cA = *(*int32)(unsafe.Add(a, uint32(i)+68))
	a5 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < a5 {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = a5 + 1
an:
	an = aZ
	H = l
	U = cA
	ao = a0
	I = 1
	V = l
	goto n
A:
	Fn297(m, b+24, l2)
	a = m.M
	a2 = 2
	a3 = base.I32_wrap_i64(int64(uint64(Q) >> 32))
	a4 = base.I32_wrap_i64(Q)
	cw = *(*int32)(unsafe.Add(a, uint32(b)+24))
	switch cw {
	case 0:
		bn = a3
		g = T
		bo = a4
		k = a2
		goto l
	default:
		bh = T
		bi = a2
		goto E
	case 2:
	}
	cx = *(*int32)(unsafe.Add(a, uint32(i)+68))
	an = a3
	H = T
	U = cx
	ao = a4
	I = 2
	V = G
	goto n
al:
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = j
	dL = *(*int64)(unsafe.Add(a, uint32(A)))
	*(*int64)(unsafe.Add(a, uint32(n))) = dL
	dM = *(*int64)(unsafe.Add(a, uint32(A)+8))
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = dM
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = n + 31
	Fn2376(m, J, U+12, n)
	a = m.M
	goto f
ak:
	Fn2374(m, J, A)
	a = m.M
	goto f
aj:
	Fn2375(m, J, U+12, A, j)
	a = m.M
	goto f
ai:
	Fn2374(m, J, A)
	a = m.M
	goto f
ag:
	a7 = a6 + -3
	goto ah
am:
	if ap == 0 {
		goto ao
	}
	aq = *(*int32)(unsafe.Add(a, uint32(b)+8))
	cC = *(*int32)(unsafe.Add(a, uint32(b)))
	if aq != cC {
		goto o
	}
	cD = m.G0
	s = cD - 16
	m.G0 = s
	ar = 4
	a9 = *(*int32)(unsafe.Add(a, uint32(b)))
	cE = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ba = a9 << 1
	if uint32(ar) < uint32(ba) {
		goto ap
	}
	as = ar
aq:
	bb = 4
	Fn3040(m, s+ar, a9, cE, as, bb, bb)
	a = m.M
	cF = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if cF != 1 {
		goto ar
	}
	cG = *(*int32)(unsafe.Add(a, uint32(s)+8))
	cH = *(*int32)(unsafe.Add(a, uint32(s)+12))
	Fn257(m, cG, cH)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ao:
	at = *(*int32)(unsafe.Add(a, uint32(aW)))
	bc = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < bc {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = bc + 1
as:
	B = m.Env.Malloc(m, int32(48))
	a = m.M
	if B == 0 {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = an
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = ao
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = H
	*(*int32)(unsafe.Add(a, uint32(B))) = I
	K = m.G1
	dR = *(*int64)(unsafe.Add(a, uint32(K)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(a, uint32(F))) = dR
	dS = *(*int64)(unsafe.Add(a, uint32(K)+uint32(_consts[93])))
	*(*int64)(unsafe.Add(a, uint32(F)+8)) = dS
	dT = *(*int64)(unsafe.Add(a, uint32(K)+uint32(_consts[94])))
	*(*int64)(unsafe.Add(a, uint32(F)+16)) = dT
	dU = *(*int64)(unsafe.Add(a, uint32(K)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(a, uint32(F)+24)) = dU
	dV = *(*int64)(unsafe.Add(a, uint32(K)+uint32(_consts[96])))
	*(*int64)(unsafe.Add(a, uint32(F)+32)) = dV
	cK = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if h != cK {
		aw = z
		goto p
	}
	W = b + 12
	cL = m.G0
	t = cL - 16
	m.G0 = t
	au = 4
	bd = *(*int32)(unsafe.Add(a, uint32(W)))
	cM = *(*int32)(unsafe.Add(a, uint32(W)+4))
	be = bd << 1
	if uint32(au) < uint32(be) {
		goto at
	}
	av = au
au:
	Fn259(m, t+au, bd, cM, av, 8, 72)
	a = m.M
	cN = *(*int32)(unsafe.Add(a, uint32(t)+4))
	if cN != 1 {
		goto av
	}
	cO = *(*int32)(unsafe.Add(a, uint32(t)+8))
	cP = *(*int32)(unsafe.Add(a, uint32(t)+12))
	Fn257(m, cO, cP)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	cJ = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(cJ+aq<<2))) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aq + 1
	o = h
	d = H
	p = z
	ae = I
	q = V
	goto e
ap:
	as = ba
	goto aq
ar:
	cI = *(*int32)(unsafe.Add(a, uint32(s)+8))
	*(*int32)(unsafe.Add(a, uint32(b))) = as
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cI
	m.G0 = s + 16
	goto o
p:
	f = aw + h*72
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = at
	*(*int32)(unsafe.Add(a, uint32(f))) = -1
	dW = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = dW
	dX = *(*int64)(unsafe.Add(a, uint32(b)+224))
	dY = *(*int64)(unsafe.Add(a, uint32(b)+216))
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+208))
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+200))
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+192))
	bf = 1
	*(*int32)(unsafe.Add(a, uint32(f)+64)) = bf
	*(*int32)(unsafe.Add(a, uint32(f)+60)) = B
	*(*int32)(unsafe.Add(a, uint32(f)+56)) = 3
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = d1
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = d0
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = dZ
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = dY
	*(*int64)(unsafe.Add(a, uint32(f)+48)) = dX
	bg = h + bf
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bg
	y = bg
	C = H
	D = aw
	E = V
	goto a
aw:
	cR = *(*int32)(unsafe.Add(a, uint32(b)+16))
	aw = cR
	goto p
at:
	av = be
	goto au
av:
	cQ = *(*int32)(unsafe.Add(a, uint32(t)+8))
	*(*int32)(unsafe.Add(a, uint32(W))) = av
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = cQ
	m.G0 = t + 16
	goto aw
q:
	ac = *(*int32)(unsafe.Add(a, uint32(j)+24))
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = br
	if ac == 0 {
		goto j
	}
	bL = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < bL {
		goto j
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = bM
	if bM != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
j:
	bN = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bN {
		o = aa
		d = g
		p = ab
		ae = k
		q = G
		goto e
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bO
	if bO != 0 {
		o = aa
		d = g
		p = ab
		ae = k
		q = G
		goto e
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	o = aa
	d = g
	p = ab
	ae = k
	q = G
	goto e
af:
	c4 = *(*int32)(unsafe.Add(a, uint32(b)+76))
	bv = *(*int32)(unsafe.Add(a, uint32(b)+80))
	L = *(*int32)(unsafe.Add(a, uint32(b)+84))
	c5 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(L) <= uint32(c5-h) {
		goto ax
	}
	Y = b + 12
	c6 = m.G0
	w = c6 - 16
	m.G0 = w
	aC = L + h
	if uint32(L) <= uint32(aC) {
		goto ay
	}
	bw = 0
	Fn257(m, bw, bw)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ae:
	cV = *(*int32)(unsafe.Add(a, uint32(b)+76))
	az = *(*int32)(unsafe.Add(a, uint32(b)+8))
	cW = *(*int32)(unsafe.Add(a, uint32(b)))
	if az != cW {
		goto r
	}
	cX = m.G0
	v = cX - 16
	m.G0 = v
	aA = 4
	bs = *(*int32)(unsafe.Add(a, uint32(b)))
	cY = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bt = bs << 1
	if uint32(aA) < uint32(bt) {
		goto az
	}
	aB = aA
aA:
	bu = 4
	Fn3040(m, v+aA, bs, cY, aB, bu, bu)
	a = m.M
	cZ = *(*int32)(unsafe.Add(a, uint32(v)+4))
	if cZ != 1 {
		goto aB
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(v)+8))
	c1 = *(*int32)(unsafe.Add(a, uint32(v)+12))
	Fn257(m, c0, c1)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
r:
	c3 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(c3+az<<2))) = cV
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = az + 1
	aa = h
	ab = z
	goto q
az:
	aB = bt
	goto aA
aB:
	c2 = *(*int32)(unsafe.Add(a, uint32(v)+8))
	*(*int32)(unsafe.Add(a, uint32(b))) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = c2
	m.G0 = v + 16
	goto r
s:
	if c4 == 0 {
		goto aC
	}
	m.Env.Free(m, bv)
	a = m.M
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aO
	aa = aO
	ab = bK
	goto q
t:
	bz = 72
	cp = base.I64_extend_i32_u(bn)<<32 | base.I64_extend_i32_u(bo)
	bA = aG
	aI = bv
	aJ = aH + aG*bz
	bB = L * bz
aD:
	base.MemoryCopy(m, b+184, aI, int32(72))
	if aX == 0 {
		goto u
	}
	de = m.G1
	df = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[67])))
	if df <= 0 {
		goto aa
	}
	bC = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bC {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = bC + 1
u:
	bD = *(*int32)(unsafe.Add(a, uint32(b)+240))
	if bD == -1 {
		goto aE
	}
	aK = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if aK != bD {
		goto v
	}
	dg = m.G0
	x = dg - 16
	m.G0 = x
	aL = 4
	bE = *(*int32)(unsafe.Add(a, uint32(S)))
	dh = *(*int32)(unsafe.Add(a, uint32(S)+4))
	bF = bE << 1
	if uint32(aL) < uint32(bF) {
		goto aF
	}
	aM = aL
aG:
	Fn259(m, x+aL, bE, dh, aM, 8, 16)
	a = m.M
	di = *(*int32)(unsafe.Add(a, uint32(x)+4))
	if di != 1 {
		goto aH
	}
	dj = *(*int32)(unsafe.Add(a, uint32(x)+8))
	dk = *(*int32)(unsafe.Add(a, uint32(x)+12))
	Fn257(m, dj, dk)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ax:
	if L == 0 {
		aO = h
		bK = z
		goto s
	}
	aG = h
	aH = z
	goto t
aI:
	dc = *(*int32)(unsafe.Add(a, uint32(b)+16))
	dd = *(*int32)(unsafe.Add(a, uint32(b)+20))
	aG = dd
	aH = dc
	goto t
ay:
	aD = 4
	bx = *(*int32)(unsafe.Add(a, uint32(Y)))
	c7 = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	by = bx << 1
	if uint32(aC) < uint32(by) {
		goto aJ
	}
	aE = aC
aK:
	if uint32(aE) < uint32(aD) {
		goto aL
	}
	aF = aE
aM:
	Fn259(m, w+aD, bx, c7, aF, 8, 72)
	a = m.M
	c8 = *(*int32)(unsafe.Add(a, uint32(w)+4))
	if c8 != 1 {
		goto aN
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(w)+8))
	da = *(*int32)(unsafe.Add(a, uint32(w)+12))
	Fn257(m, c9, da)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aJ:
	aE = by
	goto aK
aL:
	aF = aD
	goto aM
aN:
	db = *(*int32)(unsafe.Add(a, uint32(w)+8))
	*(*int32)(unsafe.Add(a, uint32(Y))) = aF
	*(*int32)(unsafe.Add(a, uint32(Y)+4)) = db
	m.G0 = w + 16
	goto aI
aO:
	aO = bI
	bK = aH
	goto s
w:
	Z = 72
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = bG
	bH = b + 112
	base.MemoryCopy(m, bH, b+184, Z)
	base.MemoryCopy(m, aJ, bH, Z)
	bI = bA + 1
	bJ = bB + -72
	if bJ != 0 {
		bA = bI
		aI = aI + Z
		aJ = aJ + Z
		bB = bJ
		goto aD
	}
	goto aO
aE:
	N = m.Env.Malloc(m, int32(48))
	a = m.M
	if N == 0 {
		goto Z
	}
	*(*int64)(unsafe.Add(a, uint32(N)+8)) = cp
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(N))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = 3
	bG = 1
	goto w
v:
	dm = *(*int32)(unsafe.Add(a, uint32(b)+244))
	aN = dm + aK<<4
	*(*int64)(unsafe.Add(a, uint32(aN)+8)) = cp
	*(*int32)(unsafe.Add(a, uint32(aN)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(aN))) = k
	bG = aK + 1
	goto w
aF:
	aM = bF
	goto aG
aH:
	dl = *(*int32)(unsafe.Add(a, uint32(x)+8))
	*(*int32)(unsafe.Add(a, uint32(S))) = aM
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = dl
	m.G0 = x + 16
	goto v
Y:
	bT = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bT {
		y = o
		C = d
		D = p
		E = q
		goto a
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bU
	if bU != 0 {
		y = o
		C = d
		D = p
		E = q
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	y = o
	C = d
	D = p
	E = q
	goto a
T:
	dA = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(af)+8)) = dA
	ed = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(af))) = ed
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	Fn1268(m, b+12)
	a = m.M
	goto m
W:
	b1 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < b1 {
		goto h
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = b2
	if b2 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
	goto h
Q:
	Fn2748(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
P:
	Fn194(m, 1, 10)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
I:
	b9 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < b9 {
		goto b
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ca
	if ca != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	goto b
L:
	ce = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < ce {
		goto g
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = cf
	if cf != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
	goto g
}
func Fn2402(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var bg, b, Y, Z, aa, ab, ac, bh, bi, ad, l, i, t, bj, ae, u int32
	var G, q, s, af, ag, H, bk, ah, v, bl, n, I, ai, bm, aj, J int32
	var bn, bo, bp, bq, br, h, ak, al, K, am, bs, an, ao, bt, ap, bu int32
	var bv, r, j, bw, aq, ar, w, bx, by, bz, bA, bB, x, as, bC, at int32
	var d, bD, y, bE, au, av, bF, bG, L, aw, ax, ay, az, N, aA, bH int32
	var aB, bI, bJ, bK, aC, aD, aE, z, bL, aF, aG, aH, A, f, aI, aJ int32
	var bM, O, bN, bO, o, P, aK, bP, aL, Q, bQ, bR, bS, bT, R, bU int32
	var aM, S, c, aN, bV, aO, bW, k, bX, aP, B, bY, bZ, b0, b1, b2 int32
	var C, aQ, b3, aR, e, b4, aS, D, b5, aT, aU, aV, E, g, aW, aX int32
	var b6, T, b7, b8, p, U, aY, b9, aZ, V, ca, cb, cc, cd, W, ce int32
	var a0, X, cf, cg, a1, a2, a3, a4, ch, a5, ci, cj, a6, a7, F, ck int32
	var cl, cm, a8, a9, ba, bb, cn, bc, bd, be, bf int32
	var co, cp, cq, cr, cs, ct, cu, cv, cw, cx, cy, cz, cA, cB, cC, cD int64
	var cE, cF, cG, cH, cI, cJ, cK, cL, cM, cN, cO, cP, cQ, cR, cS, cT int64
	var cU, cV, cW, cX, cY, cZ, c0, c1, c2, c3, c4, c5, c6, c7, c8, c9 int64
	var da, db, dc, dd, de, df, dg, dh, di, dj, dk, dl, dm, dn, do, dp int64
	var dq, dr, ds, dt, du, dv, dw, dx, dy, dz, dA, dB, dC, dD int64
	bg = m.G0
	b = bg - 352
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l4
	Y = *(*int32)(unsafe.Add(a, uint32(l2)))
	if Y != -2 {
		goto u
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	Fn1265(m, b+144, Z)
	a = m.M
	aa = *(*int32)(unsafe.Add(a, uint32(b)+152))
	ab = *(*int32)(unsafe.Add(a, uint32(b)+148))
	ac = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if ac == -1 {
		l = Z
		i = aa
		t = ab
		goto k
	}
	co = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = cq
	bh = *(*int32)(unsafe.Add(a, uint32(b)+156))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = bh
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aa
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ab
	*(*int32)(unsafe.Add(a, uint32(l0))) = ac
a:
	bc = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 1073741823 < bc {
		goto b
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(l4))) = bd
	if bd != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, l4)
	a = m.M
b:
	m.G0 = b + 352
	return
c:
	be = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 1073741823 < be {
		goto b
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(l4))) = bf
	if bf != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, l4)
	a = m.M
	goto b
v:
	Fn193(m, B)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	bj = *(*int32)(unsafe.Add(a, uint32(l1)))
	switch bj {
	default:
	case 1:
		goto w
	case 2:
		goto x
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 1073741823 < ae {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = ae + 1
y:
	if i != 0 {
		goto z
	}
	G = 1
l:
	q = m.Env.Malloc(m, int32(48))
	a = m.M
	if q == 0 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = G
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(q))) = 0
	s = m.G1
	cr = *(*int64)(unsafe.Add(a, uint32(s)+uint32(_consts[97])))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(s)+uint32(_consts[98])))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(s)+uint32(_consts[99])))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(s)+uint32(_consts[100])))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(s)+uint32(_consts[101])))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = cv
	af = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 1073741823 < af {
		goto m
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(l4))) = ag
	if ag != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, l4)
	a = m.M
m:
	H = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	bk = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if H != bk {
		goto n
	}
	ah = 16
	v = l1 + ah
	bl = m.G0
	n = bl - ah
	m.G0 = n
	I = 4
	ai = *(*int32)(unsafe.Add(a, uint32(v)))
	bm = *(*int32)(unsafe.Add(a, uint32(v)+4))
	aj = ai << 1
	if uint32(I) < uint32(aj) {
		goto B
	}
	J = I
C:
	Fn259(m, n+I, ai, bm, J, 8, 72)
	a = m.M
	bn = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if bn != 1 {
		goto D
	}
	bo = *(*int32)(unsafe.Add(a, uint32(n)+8))
	bp = *(*int32)(unsafe.Add(a, uint32(n)+12))
	Fn257(m, bo, bp)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
u:
	bi = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	ad = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	l = ad
	i = bi
	t = ad
	goto k
d:
	aN = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if aN == 0 {
		goto E
	}
	Fn1891(m, b+16, aN, b+12, K)
	a = m.M
	bV = *(*int32)(unsafe.Add(a, uint32(b)+16))
	switch bV + 1 {
	case 0:
		goto F
	case 1:
		goto G
	default:
	}
	de = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = de
	df = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = df
	dg = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = dg
	dh = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0))) = di
	if c == 0 {
		goto a
	}
H:
	cf = m.G1
	cg = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[67])))
	if 0 < cg {
		goto I
	}
	Fn224(m, c)
	a = m.M
	goto a
e:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = S
	Fn1887(m, b+56)
	a = m.M
	c = 0
	goto d
J:
	S = f + 72
	goto e
K:
	Fn193(m, w)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
A:
	Fn194(m, 8, 48)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
L:
	Fn194(m, 1, i)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
x:
	K = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	am = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if am == 0 {
		goto M
	}
	Fn1891(m, b+16, am, l3, K)
	a = m.M
	bs = *(*int32)(unsafe.Add(a, uint32(b)+16))
	switch bs + 1 {
	case 0:
		goto N
	case 1:
		goto O
	default:
	}
	cX = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0))) = c1
	goto a
w:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto c
z:
	u = m.Env.Malloc(m, i)
	a = m.M
	if u == 0 {
		goto L
	}
	if i == 0 {
		G = u
		goto l
	}
	base.MemoryCopy(m, u, t, i)
	G = u
	goto l
n:
	br = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	h = br + H*72
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = l4
	ak = -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ak
	cw = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(h)+32)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(h)+40)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(h)+48)) = cB
	al = 1
	*(*int32)(unsafe.Add(a, uint32(h)+64)) = al
	*(*int32)(unsafe.Add(a, uint32(h)+60)) = q
	*(*int32)(unsafe.Add(a, uint32(h)+56)) = 3
	*(*int32)(unsafe.Add(a, uint32(l1)+24)) = H + al
	*(*int32)(unsafe.Add(a, uint32(l0))) = ak
	goto b
B:
	J = aj
	goto C
D:
	bq = *(*int32)(unsafe.Add(a, uint32(n)+8))
	*(*int32)(unsafe.Add(a, uint32(v))) = J
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = bq
	m.G0 = n + 16
	goto n
O:
	aE = *(*int32)(unsafe.Add(a, uint32(b)+28))
	z = *(*int32)(unsafe.Add(a, uint32(b)+24))
	bL = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bL
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = z
	aF = aE * 72
	aG = z + aF
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aG
	if aE == 0 {
		S = z
		goto e
	}
	aH = b + 132
	A = l1 + 16
	f = z
	aI = aF
P:
	aJ = *(*int32)(unsafe.Add(a, uint32(f+56)))
	if aJ == -2 {
		goto J
	}
	cP = *(*int64)(unsafe.Add(a, uint32(f+60)))
	*(*int64)(unsafe.Add(a, uint32(aH))) = cP
	bM = *(*int32)(unsafe.Add(a, uint32(f+68)))
	*(*int32)(unsafe.Add(a, uint32(aH)+8)) = bM
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aJ
	cQ = *(*int64)(unsafe.Add(a, uint32(f)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(f)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(f)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(f)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(f)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cW
	Fn2186(m, b+144, b+72, t, i)
	a = m.M
	O = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	bN = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if O != bN {
		goto o
	}
	bO = m.G0
	o = bO - 16
	m.G0 = o
	P = 4
	aK = *(*int32)(unsafe.Add(a, uint32(A)))
	bP = *(*int32)(unsafe.Add(a, uint32(A)+4))
	aL = aK << 1
	if uint32(P) < uint32(aL) {
		goto Q
	}
	Q = P
R:
	Fn259(m, o+P, aK, bP, Q, 8, 72)
	a = m.M
	bQ = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if bQ != 1 {
		goto S
	}
	bR = *(*int32)(unsafe.Add(a, uint32(o)+8))
	bS = *(*int32)(unsafe.Add(a, uint32(o)+12))
	Fn257(m, bR, bS)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
N:
	r = *(*int32)(unsafe.Add(a, uint32(b)+20))
	j = *(*int32)(unsafe.Add(a, uint32(r)+4))
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(j)+87)))
	if bw&16 != 0 {
		c = r
		goto d
	}
	aq = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aq {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = aq + 1
T:
	ar = m.Env.PyType_GetQualName(m, j)
	a = m.M
	if ar != 0 {
		goto U
	}
	w = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if w == 0 {
		goto V
	}
	bx = m.G1
	by = *(*int32)(unsafe.Add(a, uint32(w)+4))
	bz = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[2])))
	if bz == 2 {
		goto W
	}
	Fn187(m, b+351)
	a = m.M
W:
	bA = m.G1
	bB = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[3])))
	if by == bB {
		goto K
	}
	x = b + 312
	as = 0
	bC = m.G0
	at = 48
	d = bC - at
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = w
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(as)
	*(*uint8)(unsafe.Add(a, uint32(d)+36)) = uint8(as)
	bD = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+47)) = uint8(bD)
	Fn3039(m, d+36, d+47)
	a = m.M
	cC = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(x)+24)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(x)+16)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(x)+8)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(x))) = cF
	m.G0 = d + at
X:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	y = b + 312
	cG = *(*int64)(unsafe.Add(a, uint32(y)))
	*(*int64)(unsafe.Add(a, uint32(b)+148)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(y)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+156)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(y)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+164)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(y)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+172)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = cN
	bE = *(*int32)(unsafe.Add(a, uint32(b)+176))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = bE
	au = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < au {
		goto f
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = av
	if av != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
f:
	bJ = m.G1
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[67])))
	if 0 < bK {
		goto Y
	}
	Fn224(m, r)
	a = m.M
	goto a
M:
	if Y != -2 {
		goto Z
	}
	an = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741824 <= an {
		c = l
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = an + 1
	c = l
	goto d
Z:
	ao = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(K+16))))
	if bt&255 == 0 {
		goto aa
	}
	ap = m.Env.PyUnicode_FromStringAndSize(m, l, ao)
	a = m.M
	if ap != 0 {
		c = ap
		goto d
	}
	bu = m.G1
	Fn167(m, bu+525588)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	bv = Fn1970(m, l, ao)
	a = m.M
	c = bv
	goto d
U:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ar
	bF = m.G2
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = base.I64_extend_i32_u(bF+45)<<32 | base.I64_extend_i32_u(b+72)
	bG = m.G1
	Fn837(m, b+220, bG+29989, b+144)
	a = m.M
	L = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aw = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < aw {
		goto p
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = ax
	if ax != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
p:
	ay = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ay {
		goto q
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = az
	if az != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
q:
	N = Fn289(m, 4, 12)
	a = m.M
	aA = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(aA)
	bH = m.G1
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = bH + 493136
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = N
	aB = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = aB
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(aA)
	*(*int32)(unsafe.Add(a, uint32(l0))) = aB
	bI = *(*int32)(unsafe.Add(a, uint32(b)+228))
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = bI
	cO = *(*int64)(unsafe.Add(a, uint32(b)+220))
	*(*int64)(unsafe.Add(a, uint32(N))) = cO
	goto f
V:
	Fn189(m, b+312)
	a = m.M
	goto X
Y:
	aC = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aC {
		goto a
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aD
	if aD != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	goto a
ab:
	S = aG
	goto e
o:
	R = 72
	bU = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	base.MemoryCopy(m, bU+O*R, b+144, R)
	*(*int32)(unsafe.Add(a, uint32(l1)+24)) = O + 1
	aM = aI + -72
	if aM != 0 {
		f = f + R
		aI = aM
		goto P
	}
	goto ab
Q:
	Q = aL
	goto R
S:
	bT = *(*int32)(unsafe.Add(a, uint32(o)+8))
	*(*int32)(unsafe.Add(a, uint32(A))) = Q
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = bT
	m.G0 = o + 16
	goto o
g:
	ba = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ba {
		goto r
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bb
	if bb != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
r:
	if -1 < a5 {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	dw = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+148)) = dw
	dx = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = dx
	dy = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+156)) = dy
	dz = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = dz
	dA = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+164)) = dA
	dB = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = dB
	dC = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+172)) = dC
	dD = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = dD
	cn = *(*int32)(unsafe.Add(a, uint32(b)+176))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = cn
	goto a
ad:
	Fn189(m, b+272)
	a = m.M
	goto g
ae:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	F = b + 240
	do = *(*int64)(unsafe.Add(a, uint32(F)))
	*(*int64)(unsafe.Add(a, uint32(b)+148)) = do
	dp = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = dp
	dq = *(*int64)(unsafe.Add(a, uint32(F)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+156)) = dq
	dr = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(F)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+164)) = ds
	dt = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = dt
	du = *(*int64)(unsafe.Add(a, uint32(F)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+172)) = du
	dv = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = dv
	ck = *(*int32)(unsafe.Add(a, uint32(b)+176))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = ck
	cl = m.G1
	cm = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[67])))
	if 0 < cm {
		goto af
	}
	Fn224(m, c)
	a = m.M
	goto a
ag:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	ci = m.G1
	cj = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[67])))
	if 0 < cj {
		goto ah
	}
	Fn224(m, k)
	a = m.M
	goto c
h:
	a3 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < a3 {
		goto s
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = a4
	if a4 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
s:
	if aP < 0 {
		goto ae
	}
	ch = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	a5 = m.Env.PySet_Add(m, ch, c)
	a = m.M
	if -1 < a5 {
		goto g
	}
	Fn286(m, b+144)
	a = m.M
	dj = *(*int64)(unsafe.Add(a, uint32(b)+144))
	if dj != 1 {
		goto ad
	}
	dk = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = dk
	dl = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = dm
	dn = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = dn
	goto g
ai:
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = 0
	Fn189(m, b+240)
	a = m.M
	goto h
G:
	aS = *(*int32)(unsafe.Add(a, uint32(b)+28))
	D = *(*int32)(unsafe.Add(a, uint32(b)+24))
	b5 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = b5
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = D
	aT = aS * 72
	aU = D + aT
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aU
	if aS == 0 {
		X = D
		goto i
	}
	aV = b + 132
	E = l1 + 16
	g = D
	aW = aT
aj:
	aX = *(*int32)(unsafe.Add(a, uint32(g+56)))
	if aX == -2 {
		goto ak
	}
	c6 = *(*int64)(unsafe.Add(a, uint32(g+60)))
	*(*int64)(unsafe.Add(a, uint32(aV))) = c6
	b6 = *(*int32)(unsafe.Add(a, uint32(g+68)))
	*(*int32)(unsafe.Add(a, uint32(aV)+8)) = b6
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aX
	c7 = *(*int64)(unsafe.Add(a, uint32(g)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(g)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(g)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(g)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = da
	db = *(*int64)(unsafe.Add(a, uint32(g)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = db
	dc = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = dd
	Fn2186(m, b+144, b+72, t, i)
	a = m.M
	T = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	b7 = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if T != b7 {
		goto t
	}
	b8 = m.G0
	p = b8 - 16
	m.G0 = p
	U = 4
	aY = *(*int32)(unsafe.Add(a, uint32(E)))
	b9 = *(*int32)(unsafe.Add(a, uint32(E)+4))
	aZ = aY << 1
	if uint32(U) < uint32(aZ) {
		goto al
	}
	V = U
am:
	Fn259(m, p+U, aY, b9, V, 8, 72)
	a = m.M
	ca = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if ca != 1 {
		goto an
	}
	cb = *(*int32)(unsafe.Add(a, uint32(p)+8))
	cc = *(*int32)(unsafe.Add(a, uint32(p)+12))
	Fn257(m, cb, cc)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	if c == 0 {
		goto ag
	}
	bX = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aP = m.Env.PyDict_SetItem(m, bX, c, k)
	a = m.M
	if -1 < aP {
		goto h
	}
	B = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if B == 0 {
		goto ai
	}
	bY = m.G1
	bZ = *(*int32)(unsafe.Add(a, uint32(B)+4))
	b0 = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[2])))
	if b0 == 2 {
		goto ao
	}
	Fn187(m, b+351)
	a = m.M
ao:
	b1 = m.G1
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[3])))
	if bZ == b2 {
		goto v
	}
	C = b + 240
	aQ = 0
	b3 = m.G0
	aR = 48
	e = b3 - aR
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = B
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+8)) = uint8(aQ)
	*(*uint8)(unsafe.Add(a, uint32(e)+36)) = uint8(aQ)
	b4 = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+47)) = uint8(b4)
	Fn3039(m, e+36, e+47)
	a = m.M
	c2 = *(*int64)(unsafe.Add(a, uint32(e)+32))
	*(*int64)(unsafe.Add(a, uint32(C)+24)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(e)+24))
	*(*int64)(unsafe.Add(a, uint32(C)+16)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(C)+8)) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(C))) = c5
	m.G0 = e + aR
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = 1
	goto h
F:
	bW = *(*int32)(unsafe.Add(a, uint32(b)+20))
	k = bW
	goto j
E:
	aO = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 1073741823 < aO {
		k = l4
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = aO + 1
	k = l4
	goto j
i:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = X
	Fn1887(m, b+56)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	if c != 0 {
		goto H
	}
	goto a
ak:
	X = g + 72
	goto i
ap:
	X = aU
	goto i
t:
	W = 72
	ce = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	base.MemoryCopy(m, ce+T*W, b+144, W)
	*(*int32)(unsafe.Add(a, uint32(l1)+24)) = T + 1
	a0 = aW + -72
	if a0 != 0 {
		g = g + W
		aW = a0
		goto aj
	}
	goto ap
al:
	V = aZ
	goto am
an:
	cd = *(*int32)(unsafe.Add(a, uint32(p)+8))
	*(*int32)(unsafe.Add(a, uint32(E))) = V
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = cd
	m.G0 = p + 16
	goto t
I:
	a1 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a1 {
		goto a
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a2
	if a2 != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto a
ah:
	a6 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < a6 {
		goto c
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = a7
	if a7 != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	goto c
af:
	a8 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a8 {
		goto a
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a9
	if a9 != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto a
ac:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto c
}
func Fn2873(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var bb, b, bc, V, ao, bd, W, F, ap, aq, be, X, c, bf, k, ar int32
	var G, Y, bg, bh, bi, Z, as, H, bj, bk, bl, bm, bn, bo, t, aa int32
	var at, bp, bq, br, au, av, bs, bt, bu, bv, bw, ab, bx, aw, ac, ax int32
	var d, ay, az, by, g, bz, bA, bB, I, bC, bD, x, bE, bF, bG, bH int32
	var y, bI, bJ, bK, bL, z, bM, bN, bO, bP, bQ, bR, ad, bS, bT, bU int32
	var o, ae, p, af, bV, bW, bX, aA, ag, aB, A, J, bY, bZ, b0, b1 int32
	var b2, K, aC, b3, aD, e, b4, ah, b5, h, aE, aF, b6, q, L, b7 int32
	var u, ai, aG, b8, B, b9, ca, aH, aI, aJ, i, j, l, N, cb, cc int32
	var cd, ce, cf, O, aK, cg, aL, f, ch, P, Q, aM, aN, aO, ci, r int32
	var cj, aP, aQ, aR, aS, ck, cl, aj, cm, R, cn, s, aT, co, aU, aV int32
	var ak, cp, cq, cr, cs, ct, aW, aX, S, aY, aZ, a0, cu, n, cv, a1 int32
	var cw, cx, al, T, am, a2, C, cy, cz, cA, cB, cC, a3, a4, a5, v int32
	var D, U, cD, cE, a6, cF, w, cG, a7, cH, E, an, a8, cI int32
	var cJ, cK, cL, cM, cN, cO, cP, cQ, cR, cS, cT, cU, cV, cW, cX, cY int64
	var a9, cZ, c0, c1, c2, c3, c4, c5, c6, c7, c8, c9, da, db, dc, dd int64
	var de, df, dg, dh, di, dj, ba, dk, dl, dm, dn int64
	bb = m.G0
	b = bb - 384
	m.G0 = b
	bc = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[67])))
	if V <= -1 {
		goto v
	}
	ao = m.G1
	*(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[67]))) = V + 1
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(ao)+uint32(_consts[102]))))
	if bd == 0 {
		goto w
	}
	Fn186(m)
	a = m.M
w:
	W = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = W
	if l1 == W {
		goto x
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if F == 0 {
		X = W
		goto k
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ap
	if F == 1 {
		X = ap
		goto k
	}
	aq = b + 80
	be = m.G1
	Fn235(m, aq, be+524044, F)
	a = m.M
	g = aq
a:
	bz = *(*int32)(unsafe.Add(a, uint32(g)+24))
	bA = *(*int32)(unsafe.Add(a, uint32(g)+20))
	bB = *(*int32)(unsafe.Add(a, uint32(g)+16))
	v = bz
	D = bA
	U = bB
e:
	if U != 1 {
		goto y
	}
	if D != 0 {
		goto z
	}
	m.Env.PyErr_SetRaisedException(m, v)
	a = m.M
	an = 0
l:
	a8 = m.G1
	cI = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[67]))) = cI + -1
	m.G0 = b + 384
	return an
A:
	E = *(*int32)(unsafe.Add(a, uint32(b)+260))
	*(*int32)(unsafe.Add(a, uint32(E)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(E)+16)) = al
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = T
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = am
	an = E
	goto l
B:
	cB = m.G8
	Fn222(m, b+256, cB, l0)
	a = m.M
	cC = *(*int32)(unsafe.Add(a, uint32(b)+256))
	if cC != 1 {
		goto A
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+288))
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+284))
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+280))
	if am == 0 {
		v = a3
		D = a4
		U = a5
		goto e
	}
	m.Env.Free(m, T)
	a = m.M
	v = a3
	D = a4
	U = a5
	goto e
f:
	cy = *(*int32)(unsafe.Add(a, uint32(C)+16))
	cz = *(*int32)(unsafe.Add(a, uint32(C)+12))
	cA = *(*int32)(unsafe.Add(a, uint32(C)+8))
	v = cy
	D = cz
	U = cA
	goto e
c:
	al = *(*int32)(unsafe.Add(a, uint32(b)+140))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = al
	ba = *(*int64)(unsafe.Add(a, uint32(b)+132))
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = ba
	T = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Fn2875(m, b+256, T, al)
	a = m.M
	am = base.I32_wrap_i64(ba)
	dk = *(*int64)(unsafe.Add(a, uint32(b)+256))
	if dk != 1 {
		goto B
	}
	dl = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = dm
	dn = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = dn
	a2 = b + 48
	if am == 0 {
		C = a2
		goto f
	}
	m.Env.Free(m, T)
	a = m.M
	C = a2
	goto f
d:
	dg = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = dg
	dh = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = di
	dj = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = dj
	cx = m.G1
	Fn265(m, b+16, cx+202812, 3, b+256)
	a = m.M
	C = b + 24
	goto f
m:
	if a1 == 0 {
		goto d
	}
	cw = *(*int32)(unsafe.Add(a, uint32(b)+260))
	m.Env.Free(m, cw)
	a = m.M
	goto d
C:
	a0 = m.G1
	cu = m.G0
	n = cu - 32
	m.G0 = n
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = 155
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = a0 + 202413
	cv = 1
	*(*uint16)(unsafe.Add(a, uint32(n)+28)) = uint16(cv)
	*(*int32)(unsafe.Add(a, uint32(n)+24)) = a0 + 523828
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = n + 12
	Fn2772(m, n+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	I = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(I)+87)))
	if bC&8 != 0 {
		goto D
	}
	bD = m.G25
	x = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < x {
		y = I
		goto g
	}
	bE = m.G25
	*(*int32)(unsafe.Add(a, uint32(bE))) = x + 1
	if x == 1073741823 {
		y = I
		goto g
	}
	bF = m.G25
	*(*int32)(unsafe.Add(a, uint32(bF))) = x
	if x != 0 {
		y = I
		goto g
	}
	bG = m.G25
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
	bH = *(*int32)(unsafe.Add(a, uint32(d)+4))
	y = bH
g:
	bI = m.G21
	if y == bI {
		goto o
	}
	bJ = m.G21
	bK = m.Env.PyType_IsSubtype(m, y, bJ)
	a = m.M
	if bK != 0 {
		goto o
	}
	bL = m.G21
	z = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < z {
		goto h
	}
	bM = m.G21
	*(*int32)(unsafe.Add(a, uint32(bM))) = z + 1
	if z == 1073741823 {
		goto h
	}
	bN = m.G21
	*(*int32)(unsafe.Add(a, uint32(bN))) = z
	if z != 0 {
		goto h
	}
	bO = m.G21
	m.Env.X_Py_Dealloc(m, bO)
	a = m.M
h:
	bP = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(bP)+87)))
	if bQ&16 != 0 {
		goto E
	}
	bR = m.Env.PySequence_Check(m, d)
	a = m.M
	if bR != 0 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 8
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = 15
	ad = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = ad + 202508
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ad + 202523
	bS = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = b + 116
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = b + 248
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = b + 383
	if bS != 2 {
		goto G
	}
	bT = m.G1
	aA = bT + 604912
H:
	ag = *(*int32)(unsafe.Add(a, uint32(aA)))
	aB = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < aB {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = aB + 1
I:
	Fn274(m, b+136, d, ag)
	a = m.M
	goto d
J:
	if d == 0 {
		goto C
	}
	goto n
p:
	if ay != 0 {
		goto J
	}
	if d != 0 {
		goto n
	}
	az = b + 176
	by = m.G1
	Fn242(m, az, by+524044, b+4, 1)
	a = m.M
	g = az
	goto a
v:
	bw = m.G0
	ab = bw - 16
	m.G0 = ab
	if V != -1 {
		goto K
	}
	bx = m.G2
	aw = 8
	ac = m.G1
	*(*int64)(unsafe.Add(a, uint32(ab)+8)) = base.I64_extend_i32_u(bx+aw)<<32 | base.I64_extend_i32_u(ac+525876)
	Fn217(m, ac+3861, ab+aw, ac+526108)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
x:
	bv = m.G1
	Fn167(m, bv+526140)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	if l2 == 0 {
		d = X
		ay = F
		goto p
	}
	c = b + 136
	bf = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bf
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = l2
	k = b + 264
	ar = l2
	G = X
L:
	Y = 0
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = Y
	bg = m.Env.PyDict_Next(m, ar, b+120, b+248, b+208)
	a = m.M
	if bg == Y {
		goto M
	}
	bh = *(*int32)(unsafe.Add(a, uint32(b)+124))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bh + -1
	bi = *(*int32)(unsafe.Add(a, uint32(b)+208))
	Z = *(*int32)(unsafe.Add(a, uint32(b)+248))
	as = 0
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = as
	H = m.Env.PyUnicode_AsUTF8AndSize(m, Z, b+248)
	a = m.M
	if H == as {
		goto N
	}
	bj = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if bj != 3 {
		goto q
	}
	bk = int32(*(*uint16)(unsafe.Add(a, uint32(H))))
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(H+2))))
	if (bk^24946|(bl^119))&65535 != 0 {
		goto q
	}
	if G != 0 {
		bm = m.G1
		Fn238(m, b+136, bm+524044, H, 3)
		a = m.M
		g = c
		goto a
	}
	bu = *(*int32)(unsafe.Add(a, uint32(b)+116))
	ar = bu
	G = bi
	goto L
q:
	bt = m.G1
	Fn236(m, b+264, bt+524044, Z)
	a = m.M
	cN = *(*int64)(unsafe.Add(a, uint32(k)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(k)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(k)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(c))) = cQ
	g = c
	goto a
M:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = G
	bs = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	d = G
	ay = bs
	goto p
N:
	Fn239(m, b+216)
	a = m.M
	bn = m.G1
	Fn236(m, b+264, bn+524044, Z)
	a = m.M
	cJ = *(*int64)(unsafe.Add(a, uint32(k)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(k)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(k)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(c))) = cM
	bo = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if bo == 0 {
		g = c
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+240))
	aa = *(*int32)(unsafe.Add(a, uint32(b)+236))
	if aa == 0 {
		goto O
	}
	at = *(*int32)(unsafe.Add(a, uint32(t)))
	if at == 0 {
		goto P
	}
	m.T0[at].(func(*base.Module, int32))(m, aa)
	a = m.M
P:
	bp = *(*int32)(unsafe.Add(a, uint32(t)+4))
	if bp == 0 {
		g = c
		goto a
	}
	m.Env.Free(m, aa)
	a = m.M
	g = c
	goto a
O:
	bq = m.G1
	br = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[67])))
	if !(0 < br) {
		Fn224(m, t)
		a = m.M
		g = c
		goto a
	}
	au = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < au {
		g = c
		goto a
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = av
	if av != 0 {
		g = c
		goto a
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	g = c
	goto a
K:
	ax = m.G1
	Fn217(m, ax+205496, 125, ax+526124)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	Fn2748(m, 8, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
R:
	Fn193(m, N)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
S:
	Fn194(m, 1, A)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
T:
	Fn193(m, J)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
U:
	Fn194(m, 1, p)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
V:
	Fn194(m, 1, o)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
E:
	S = m.Env.Malloc(m, int32(8))
	a = m.M
	if S == 0 {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = 28
	aY = m.G1
	*(*int32)(unsafe.Add(a, uint32(S))) = aY + 203425
	aZ = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+164)) = uint8(aZ)
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+136)) = uint8(aZ)
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = aY + 524396
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = i
	l = m.Env.PyObject_GetIter(m, d)
	a = m.M
	if l != 0 {
		goto W
	}
	N = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if N == 0 {
		goto X
	}
	cb = m.G1
	cc = *(*int32)(unsafe.Add(a, uint32(N)+4))
	cd = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[2])))
	if cd == 2 {
		goto Y
	}
	Fn187(m, b+383)
	a = m.M
Y:
	ce = m.G1
	cf = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[3])))
	if cc == cf {
		goto R
	}
	O = b + 344
	aK = 0
	cg = m.G0
	aL = 48
	f = cg - aL
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = N
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+8)) = uint8(aK)
	*(*uint8)(unsafe.Add(a, uint32(f)+36)) = uint8(aK)
	ch = 1
	*(*uint8)(unsafe.Add(a, uint32(f)+47)) = uint8(ch)
	Fn3039(m, f+36, f+47)
	a = m.M
	cZ = *(*int64)(unsafe.Add(a, uint32(f)+32))
	*(*int64)(unsafe.Add(a, uint32(O)+24)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(f)+24))
	*(*int64)(unsafe.Add(a, uint32(O)+16)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(f)+16))
	*(*int64)(unsafe.Add(a, uint32(O)+8)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(O))) = c2
	m.G0 = f + aL
Z:
	P = b + 344
	c3 = *(*int64)(unsafe.Add(a, uint32(P)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(P)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(P)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(P)))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = c6
	a1 = i
	goto m
aa:
	if A != 0 {
		goto ab
	}
	i = 0
	j = 1
	goto b
r:
	q = 1
	L = 0
	b7 = *(*int32)(unsafe.Add(a, uint32(b)+320))
	if b7 == L {
		i = L
		j = q
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+328))
	ai = *(*int32)(unsafe.Add(a, uint32(b)+324))
	if ai == 0 {
		goto ac
	}
	aG = *(*int32)(unsafe.Add(a, uint32(u)))
	if aG == 0 {
		goto ad
	}
	m.T0[aG].(func(*base.Module, int32))(m, ai)
	a = m.M
ad:
	b8 = *(*int32)(unsafe.Add(a, uint32(u)+4))
	if b8 == 0 {
		i = L
		j = q
		goto b
	}
	m.Env.Free(m, ai)
	a = m.M
	i = L
	j = q
	goto b
ae:
	Fn189(m, b+304)
	a = m.M
	goto r
af:
	cV = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cY
	ah = m.G1
	b5 = m.G0
	h = b5 - 32
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = 43
	*(*int32)(unsafe.Add(a, uint32(h))) = ah + 475994
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = ah + 523844
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = b + 72
	aE = m.G2
	a9 = 32
	aF = 8
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = base.I64_extend_i32_u(aE+28)<<(uint(a9)%64) | base.I64_extend_i32_u(h+aF)
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = base.I64_extend_i32_u(aE+aF)<<(uint(a9)%64) | base.I64_extend_i32_u(h)
	b6 = m.G1
	Fn217(m, b6+3518, h+16, ah+523860)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
F:
	A = m.Env.PyObject_Size(m, d)
	a = m.M
	if -1 < A {
		goto aa
	}
	J = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if J == 0 {
		goto ae
	}
	bY = m.G1
	bZ = *(*int32)(unsafe.Add(a, uint32(J)+4))
	b0 = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[2])))
	if b0 == 2 {
		goto ag
	}
	Fn187(m, b+383)
	a = m.M
ag:
	b1 = m.G1
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[3])))
	if bZ == b2 {
		goto T
	}
	K = b + 304
	aC = 0
	b3 = m.G0
	aD = 48
	e = b3 - aD
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = J
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+8)) = uint8(aC)
	*(*uint8)(unsafe.Add(a, uint32(e)+36)) = uint8(aC)
	b4 = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+47)) = uint8(b4)
	Fn3039(m, e+36, e+47)
	a = m.M
	cR = *(*int64)(unsafe.Add(a, uint32(e)+32))
	*(*int64)(unsafe.Add(a, uint32(K)+24)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(e)+24))
	*(*int64)(unsafe.Add(a, uint32(K)+16)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(K)+8)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(K))) = cU
	m.G0 = e + aD
	goto r
G:
	bV = m.G1
	Fn2874(m, b+256, bV+604908, b+72)
	a = m.M
	bW = *(*int32)(unsafe.Add(a, uint32(b)+256))
	if bW != 0 {
		goto af
	}
	bX = *(*int32)(unsafe.Add(a, uint32(b)+260))
	aA = bX
	goto H
D:
	p = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if p != 0 {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+132)) = 4294967296
	goto c
o:
	bU = m.Env.PyByteArray_AsString(m, d)
	a = m.M
	o = m.Env.PyByteArray_Size(m, d)
	a = m.M
	if o == 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
		*(*int64)(unsafe.Add(a, uint32(b)+132)) = 4294967296
		goto c
	}
	ae = m.Env.Malloc(m, o)
	a = m.M
	if ae == 0 {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = o
	if o == 0 {
		goto ai
	}
	base.MemoryCopy(m, ae, bU, o)
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = o
	goto c
ah:
	af = m.Env.Malloc(m, p)
	a = m.M
	if af == 0 {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = af
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = p
	if p == 0 {
		goto aj
	}
	base.MemoryCopy(m, af, d+16, p)
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = p
	goto c
ac:
	B = 0
	b9 = m.G1
	ca = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[67])))
	if !(B < ca) {
		Fn224(m, u)
		a = m.M
		i = B
		j = q
		goto b
	}
	aH = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aH {
		i = B
		j = q
		goto b
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aI
	if aI != 0 {
		i = B
		j = q
		goto b
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	i = B
	j = q
	goto b
ab:
	aJ = m.Env.Malloc(m, A)
	a = m.M
	if aJ == 0 {
		goto S
	}
	i = A
	j = aJ
	goto b
W:
	Q = b + 176
i:
	Fn297(m, b+168, l)
	a = m.M
	aM = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if aM == 2 {
		goto ak
	}
	if aM&1 == 0 {
		goto al
	}
	c7 = *(*int64)(unsafe.Add(a, uint32(Q)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(Q)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(Q)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(Q)))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = da
j:
	aR = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aR {
		goto s
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aS
	if aS != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
s:
	ck = *(*int32)(unsafe.Add(a, uint32(b)+256))
	a1 = ck
	goto m
X:
	Fn189(m, b+344)
	a = m.M
	goto Z
am:
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(b)+209)))
	aj = *(*int32)(unsafe.Add(a, uint32(b)+264))
	cm = *(*int32)(unsafe.Add(a, uint32(b)+256))
	if aj != cm {
		goto t
	}
	R = b + 256
	cn = m.G0
	s = cn - 16
	m.G0 = s
	aT = *(*int32)(unsafe.Add(a, uint32(R)))
	co = *(*int32)(unsafe.Add(a, uint32(R)+4))
	aU = aT << 1
	aV = 8
	if uint32(aV) < uint32(aU) {
		goto an
	}
	ak = aV
ao:
	Fn2750(m, s+4, aT, co, ak)
	a = m.M
	cp = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if cp != 1 {
		goto ap
	}
	cq = *(*int32)(unsafe.Add(a, uint32(s)+8))
	cr = *(*int32)(unsafe.Add(a, uint32(s)+12))
	Fn257(m, cq, cr)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
al:
	r = *(*int32)(unsafe.Add(a, uint32(b)+172))
	Fn815(m, b+208, r)
	a = m.M
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(b)+208)))
	if cj != 1 {
		goto am
	}
	dc = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = de
	df = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = df
	aP = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aP {
		goto j
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aQ
	if aQ != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	goto j
ak:
	aN = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aN {
		goto u
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aO
	if aO != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
u:
	ci = *(*int32)(unsafe.Add(a, uint32(b)+264))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = ci
	db = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+132)) = db
	goto c
t:
	ct = *(*int32)(unsafe.Add(a, uint32(b)+260))
	*(*uint8)(unsafe.Add(a, uint32(ct+aj))) = uint8(cl)
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = aj + 1
	aW = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aW {
		goto i
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aX
	if aX != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	goto i
an:
	ak = aU
	goto ao
ap:
	cs = *(*int32)(unsafe.Add(a, uint32(s)+8))
	*(*int32)(unsafe.Add(a, uint32(R))) = ak
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = cs
	m.G0 = s + 16
	goto t
y:
	a6 = m.G1
	cF = m.G0
	w = cF - 16
	m.G0 = w
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = 60
	*(*int32)(unsafe.Add(a, uint32(w))) = a6 + 205295
	cG = m.G2
	a7 = 8
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = base.I64_extend_i32_u(cG+a7)<<32 | base.I64_extend_i32_u(w)
	cH = m.G1
	Fn217(m, cH+3861, w+a7, a6+525980)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
z:
	cD = *(*int32)(unsafe.Add(a, uint32(v+4)))
	cE = *(*int32)(unsafe.Add(a, uint32(v+12)))
	Fn190(m, D, cD, cE)
	a = m.M
	an = 0
	goto l
}
func Fn3024(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var bc, bd, b, be, ai, bf, bg, bh, bi, bj, bk, bl, bm, aj, bn, Z int32
	var ak, bo, bp, bq, br, bs, bt, bu, al, bv, bw, bx, by, bz, bA, bB int32
	var am, bC, D, aa, bD, bE, bF, an, bG, l, E, bH, bI, bJ, bK, bL int32
	var F, ao, bM, ap, c, bN, bO, bP, bQ, ab, bR, bS, bT, aq, bU, n int32
	var G, bV, bW, bX, bY, bZ, H, ar, b0, as, d, b1, b2, b3, b4, j int32
	var I, b5, b6, b7, b8, b9, J, at, ca, au, e, cb, ac, ad, ae, av int32
	var aw, v, w, x, ax, ay, az, aA, aB, aC, cc, cd, K, ce, cf, cg int32
	var ch, ci, L, aD, cj, aE, f, ck, cl, cm, cn, af, co, cp, cq, aF int32
	var cr, o, N, cs, ct, cu, cv, cw, O, aG, cx, aH, g, cy, cz, cA int32
	var cB, i, P, cC, cD, cE, cF, cG, Q, aI, cH, aJ, h, cI, cJ, cK int32
	var cL, cM, cN, cO, aK, cP, aL, R, cQ, cR, aM, cS, cT, cU, S, T int32
	var U, aN, aO, y, z, A, aP, aQ, q, V, ag, W, aR, aS, aT, aU int32
	var aV, aW, aX, aY, aZ, r, s, t, a0, a1, k, p, u, a2, cV, B int32
	var cW, a3, cX, cY, cZ, c0, c1, c2, X, a4, a5, c3, c4, c5, c6, a6 int32
	var a7, a8, C, c7, c8, c9, da, db, dc, dd, de, df, dg, dh, Y, di int32
	var dj, ah, a9, ba, bb, dk int32
	var dl, dm, dn, do, dp, dq, dr, ds, dt, du, dv, dw, dx, dy, dz, dA int64
	var dB, dC, dD, dE, dF, dG, dH, dI, dJ, dK, dL, dM int64
	bc = 0
	bd = m.G0
	b = bd - 304
	m.G0 = b
	be = m.G1
	ai = Fn442(m)
	a = m.M
	bf = *(*int32)(unsafe.Add(a, uint32(l1)))
	bg = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bh = *(*int32)(unsafe.Add(a, uint32(bg)+12))
	bi = m.T0[bh].(func(*base.Module, int32, int32, int32) int32)(m, bf, be+204884, 5)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(b)+5)) = uint8(bc)
	*(*uint8)(unsafe.Add(a, uint32(b)+4)) = uint8(bi)
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+28)))
	if bj == 3 {
		goto q
	}
	bk = Fn615(m, l0)
	a = m.M
	aj = bk
r:
	bn = *(*int32)(unsafe.Add(a, uint32(aj)))
	Z = *(*int32)(unsafe.Add(a, uint32(bn)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < ak {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = ak + 1
s:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = Z
	bo = m.G2
	bp = m.G1
	bq = Fn302(m, b, bp+204889, 4, b+8, bo+349)
	a = m.M
	br = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+28)))
	if br == 3 {
		goto t
	}
	bs = Fn615(m, l0)
	a = m.M
	al = bs
u:
	bv = m.G2
	bw = m.G1
	bx = Fn302(m, bq, bw+204893, 5, al, bv+349)
	a = m.M
	by = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+28)))
	if by == 3 {
		goto v
	}
	bz = Fn615(m, l0)
	a = m.M
	am = bz
w:
	bC = *(*int32)(unsafe.Add(a, uint32(am)))
	D = m.Env.PyException_GetTraceback(m, bC)
	a = m.M
	if D == 0 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = D
	aa = m.G1
	dl = *(*int64)(unsafe.Add(a, uint32(aa)+uint32(_consts[104])))
	*(*int64)(unsafe.Add(a, uint32(b)+260)) = dl
	bD = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = b + 303
	if bD != 2 {
		goto y
	}
	an = aa + 526512
z:
	bG = *(*int32)(unsafe.Add(a, uint32(an)))
	l = m.Env.PyImport_Import(m, bG)
	a = m.M
	if l != 0 {
		goto A
	}
	E = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if E == 0 {
		goto B
	}
	bH = m.G1
	bI = *(*int32)(unsafe.Add(a, uint32(E)+4))
	bJ = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[2])))
	if bJ == 2 {
		goto C
	}
	Fn187(m, b+303)
	a = m.M
C:
	bK = m.G1
	bL = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[3])))
	if bI == bL {
		goto D
	}
	F = b + 24
	ao = 0
	bM = m.G0
	ap = 48
	c = bM - ap
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = E
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(ao)
	*(*uint8)(unsafe.Add(a, uint32(c)+36)) = uint8(ao)
	bN = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+47)) = uint8(bN)
	Fn3039(m, c+36, c+47)
	a = m.M
	dm = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(F)+24)) = dm
	dn = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(F)+16)) = dn
	do = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(F)+8)) = do
	dp = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(F))) = dp
	m.G0 = c + ap
E:
	bO = *(*int32)(unsafe.Add(a, uint32(b)+48))
	bP = *(*int32)(unsafe.Add(a, uint32(b)+44))
	bQ = *(*int32)(unsafe.Add(a, uint32(b)+40))
	k = bO
	p = bP
	u = bQ
a:
	if u != 1 {
		goto F
	}
	if p != 0 {
		goto G
	}
	m.Env.PyErr_SetRaisedException(m, k)
	a = m.M
H:
	m.Env.PyErr_WriteUnraisable(m, D)
	a = m.M
	c0 = m.G2
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = base.I64_extend_i32_u(c0+349)<<32 | base.I64_extend_i32_u(b+12)
	c1 = m.G1
	Fn214(m, b+256, c1+31063, b+216)
	a = m.M
	c2 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	X = c2
I:
	a4 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < a4 {
		goto f
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = a5
	if a5 != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
f:
	dM = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = dM
	c3 = *(*int32)(unsafe.Add(a, uint32(b)+264))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = c3
J:
	c4 = m.G2
	c5 = m.G1
	c6 = Fn302(m, bx, c5+204898, 9, b+216, c4+350)
	a = m.M
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	a8 = a6 | a7
	if a6 != 1 {
		Y = a8
		goto c
	}
	if a7&1 != 0 {
		Y = a8
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(c6)))
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(C)+10)))
	if c7&128 != 0 {
		goto K
	}
	c8 = m.G1
	c9 = *(*int32)(unsafe.Add(a, uint32(C)))
	da = *(*int32)(unsafe.Add(a, uint32(C)+4))
	db = *(*int32)(unsafe.Add(a, uint32(da)+12))
	dc = m.T0[db].(func(*base.Module, int32, int32, int32) int32)(m, c9, c8+75474, 2)
	a = m.M
	Y = dc
c:
	di = *(*int32)(unsafe.Add(a, uint32(b)+216))
	if di < 1 {
		goto L
	}
	dj = *(*int32)(unsafe.Add(a, uint32(b)+220))
	m.Env.Free(m, dj)
	a = m.M
L:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+8))
	a9 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < a9 {
		goto g
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = ba
	if ba != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
g:
	if ai == 2 {
		goto M
	}
	m.Env.PyGILState_Release(m, ai)
	a = m.M
M:
	bb = m.G1
	dk = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[67]))) = dk + -1
	m.G0 = b + 304
	return Y & 1
b:
	a0 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < a0 {
		k = r
		p = s
		u = t
		goto a
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = a1
	if a1 != 0 {
		k = r
		p = s
		u = t
		goto a
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	k = r
	p = s
	u = t
	goto a
N:
	Fn194(m, 1, q)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
O:
	Fn2748(m, 8, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
P:
	Fn193(m, P)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	Fn193(m, N)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
R:
	Fn193(m, K)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
S:
	Fn193(m, I)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
T:
	Fn193(m, G)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
D:
	Fn193(m, E)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	aZ = m.G1
	Fn217(m, aZ+211340, 81, aZ+525932)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	aY = m.G1
	Fn217(m, aY+211340, 81, aY+525932)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	aX = m.G1
	Fn217(m, aX+211340, 81, aX+525932)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	bl = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if bl != 1 {
		goto j
	}
	bm = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if bm != 0 {
		goto j
	}
	aj = l0 + 24
	goto r
t:
	bt = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if bt != 1 {
		goto i
	}
	bu = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if bu != 0 {
		goto i
	}
	al = l0 + 24
	goto u
v:
	bA = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if bA != 1 {
		goto h
	}
	bB = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if bB != 0 {
		goto h
	}
	am = l0 + 24
	goto w
x:
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = -1
	goto J
y:
	bE = m.G1
	bF = Fn3026(m, bE+526508, b+256)
	a = m.M
	an = bF
	goto z
A:
	ab = m.G1
	dq = *(*int64)(unsafe.Add(a, uint32(ab)+uint32(_consts[106])))
	*(*int64)(unsafe.Add(a, uint32(b)+260)) = dq
	bR = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[107])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = b + 303
	if bR != 2 {
		goto U
	}
	aq = ab + 526544
V:
	bU = *(*int32)(unsafe.Add(a, uint32(aq)))
	n = m.Env.PyObject_GetAttr(m, l, bU)
	a = m.M
	if n != 0 {
		goto W
	}
	G = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if G == 0 {
		goto X
	}
	bV = m.G1
	bW = *(*int32)(unsafe.Add(a, uint32(G)+4))
	bX = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[2])))
	if bX == 2 {
		goto Y
	}
	Fn187(m, b+303)
	a = m.M
Y:
	bY = m.G1
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[3])))
	if bW == bZ {
		goto T
	}
	H = b + 64
	ar = 0
	b0 = m.G0
	as = 48
	d = b0 - as
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = G
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(ar)
	*(*uint8)(unsafe.Add(a, uint32(d)+36)) = uint8(ar)
	b1 = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+47)) = uint8(b1)
	Fn3039(m, d+36, d+47)
	a = m.M
	dr = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(H)+24)) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(H)+16)) = ds
	dt = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(H)+8)) = dt
	du = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(H))) = du
	m.G0 = d + as
Z:
	b2 = *(*int32)(unsafe.Add(a, uint32(b)+88))
	b3 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	b4 = *(*int32)(unsafe.Add(a, uint32(b)+80))
	v = b2
	w = b3
	x = b4
d:
	ax = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ax {
		k = v
		p = w
		u = x
		goto a
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ay
	if ay != 0 {
		k = v
		p = w
		u = x
		goto a
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	k = v
	p = w
	u = x
	goto a
B:
	Fn189(m, b+24)
	a = m.M
	goto E
U:
	bS = m.G1
	bT = Fn3026(m, bS+526540, b+256)
	a = m.M
	aq = bT
	goto V
aa:
	az = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < az {
		goto k
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aA
	if aA != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
k:
	aB = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aB {
		goto l
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aC
	if aC != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
l:
	cc = *(*int32)(unsafe.Add(a, uint32(b)+12))
	cd = m.Env.PyTraceBack_Print(m, cc, j)
	a = m.M
	if -1 < cd {
		goto ab
	}
	K = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if K == 0 {
		goto ac
	}
	ce = m.G1
	cf = *(*int32)(unsafe.Add(a, uint32(K)+4))
	cg = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[2])))
	if cg == 2 {
		goto ad
	}
	Fn187(m, b+303)
	a = m.M
ad:
	ch = m.G1
	ci = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[3])))
	if cf == ci {
		goto R
	}
	L = b + 144
	aD = 0
	cj = m.G0
	aE = 48
	f = cj - aE
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = K
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+8)) = uint8(aD)
	*(*uint8)(unsafe.Add(a, uint32(f)+36)) = uint8(aD)
	ck = 1
	*(*uint8)(unsafe.Add(a, uint32(f)+47)) = uint8(ck)
	Fn3039(m, f+36, f+47)
	a = m.M
	dz = *(*int64)(unsafe.Add(a, uint32(f)+32))
	*(*int64)(unsafe.Add(a, uint32(L)+24)) = dz
	dA = *(*int64)(unsafe.Add(a, uint32(f)+24))
	*(*int64)(unsafe.Add(a, uint32(L)+16)) = dA
	dB = *(*int64)(unsafe.Add(a, uint32(f)+16))
	*(*int64)(unsafe.Add(a, uint32(L)+8)) = dB
	dC = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(L))) = dC
	m.G0 = f + aE
ae:
	cl = *(*int32)(unsafe.Add(a, uint32(b)+168))
	cm = *(*int32)(unsafe.Add(a, uint32(b)+164))
	cn = *(*int32)(unsafe.Add(a, uint32(b)+160))
	r = cl
	s = cm
	t = cn
	goto b
W:
	j = m.Env.PyObject_CallNoArgs(m, n)
	a = m.M
	if j != 0 {
		goto aa
	}
	I = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if I == 0 {
		goto af
	}
	b5 = m.G1
	b6 = *(*int32)(unsafe.Add(a, uint32(I)+4))
	b7 = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[2])))
	if b7 == 2 {
		goto ag
	}
	Fn187(m, b+303)
	a = m.M
ag:
	b8 = m.G1
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[3])))
	if b6 == b9 {
		goto S
	}
	J = b + 104
	at = 0
	ca = m.G0
	au = 48
	e = ca - au
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = I
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+8)) = uint8(at)
	*(*uint8)(unsafe.Add(a, uint32(e)+36)) = uint8(at)
	cb = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+47)) = uint8(cb)
	Fn3039(m, e+36, e+47)
	a = m.M
	dv = *(*int64)(unsafe.Add(a, uint32(e)+32))
	*(*int64)(unsafe.Add(a, uint32(J)+24)) = dv
	dw = *(*int64)(unsafe.Add(a, uint32(e)+24))
	*(*int64)(unsafe.Add(a, uint32(J)+16)) = dw
	dx = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(J)+8)) = dx
	dy = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(J))) = dy
	m.G0 = e + au
ah:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+128))
	ad = *(*int32)(unsafe.Add(a, uint32(b)+124))
	ae = *(*int32)(unsafe.Add(a, uint32(b)+120))
	av = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < av {
		v = ac
		w = ad
		x = ae
		goto d
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aw
	if aw != 0 {
		v = ac
		w = ad
		x = ae
		goto d
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	v = ac
	w = ad
	x = ae
	goto d
X:
	Fn189(m, b+64)
	a = m.M
	goto Z
af:
	Fn189(m, b+104)
	a = m.M
	goto ah
ab:
	af = m.G1
	dD = *(*int64)(unsafe.Add(a, uint32(af)+uint32(_consts[108])))
	*(*int64)(unsafe.Add(a, uint32(b)+260)) = dD
	co = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = b + 303
	if co != 2 {
		goto ai
	}
	aF = af + 526528
aj:
	cr = *(*int32)(unsafe.Add(a, uint32(aF)))
	o = m.Env.PyObject_GetAttr(m, j, cr)
	a = m.M
	if o != 0 {
		goto ak
	}
	N = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if N == 0 {
		goto al
	}
	cs = m.G1
	ct = *(*int32)(unsafe.Add(a, uint32(N)+4))
	cu = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[2])))
	if cu == 2 {
		goto am
	}
	Fn187(m, b+303)
	a = m.M
am:
	cv = m.G1
	cw = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[3])))
	if ct == cw {
		goto Q
	}
	O = b + 184
	aG = 0
	cx = m.G0
	aH = 48
	g = cx - aH
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = N
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(g)+8)) = uint8(aG)
	*(*uint8)(unsafe.Add(a, uint32(g)+36)) = uint8(aG)
	cy = 1
	*(*uint8)(unsafe.Add(a, uint32(g)+47)) = uint8(cy)
	Fn3039(m, g+36, g+47)
	a = m.M
	dE = *(*int64)(unsafe.Add(a, uint32(g)+32))
	*(*int64)(unsafe.Add(a, uint32(O)+24)) = dE
	dF = *(*int64)(unsafe.Add(a, uint32(g)+24))
	*(*int64)(unsafe.Add(a, uint32(O)+16)) = dF
	dG = *(*int64)(unsafe.Add(a, uint32(g)+16))
	*(*int64)(unsafe.Add(a, uint32(O)+8)) = dG
	dH = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(O))) = dH
	m.G0 = g + aH
an:
	cz = *(*int32)(unsafe.Add(a, uint32(b)+208))
	cA = *(*int32)(unsafe.Add(a, uint32(b)+204))
	cB = *(*int32)(unsafe.Add(a, uint32(b)+200))
	r = cz
	s = cA
	t = cB
	goto b
ac:
	Fn189(m, b+144)
	a = m.M
	goto ae
ai:
	cp = m.G1
	cq = Fn3026(m, cp+526524, b+256)
	a = m.M
	aF = cq
	goto aj
ak:
	i = m.Env.PyObject_CallNoArgs(m, o)
	a = m.M
	if i != 0 {
		goto ao
	}
	P = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if P == 0 {
		goto ap
	}
	cC = m.G1
	cD = *(*int32)(unsafe.Add(a, uint32(P)+4))
	cE = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[2])))
	if cE == 2 {
		goto aq
	}
	Fn187(m, b+303)
	a = m.M
aq:
	cF = m.G1
	cG = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[3])))
	if cD == cG {
		goto P
	}
	Q = b + 224
	aI = 0
	cH = m.G0
	aJ = 48
	h = cH - aJ
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = P
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(h)+8)) = uint8(aI)
	*(*uint8)(unsafe.Add(a, uint32(h)+36)) = uint8(aI)
	cI = 1
	*(*uint8)(unsafe.Add(a, uint32(h)+47)) = uint8(cI)
	Fn3039(m, h+36, h+47)
	a = m.M
	dI = *(*int64)(unsafe.Add(a, uint32(h)+32))
	*(*int64)(unsafe.Add(a, uint32(Q)+24)) = dI
	dJ = *(*int64)(unsafe.Add(a, uint32(h)+24))
	*(*int64)(unsafe.Add(a, uint32(Q)+16)) = dJ
	dK = *(*int64)(unsafe.Add(a, uint32(h)+16))
	*(*int64)(unsafe.Add(a, uint32(Q)+8)) = dK
	dL = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, uint32(Q))) = dL
	m.G0 = h + aJ
ar:
	cJ = *(*int32)(unsafe.Add(a, uint32(b)+248))
	cK = *(*int32)(unsafe.Add(a, uint32(b)+244))
	cL = *(*int32)(unsafe.Add(a, uint32(b)+240))
	y = cJ
	z = cK
	A = cL
e:
	aP = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aP {
		r = y
		s = z
		t = A
		goto b
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aQ
	if aQ != 0 {
		r = y
		s = z
		t = A
		goto b
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	r = y
	s = z
	t = A
	goto b
al:
	Fn189(m, b+184)
	a = m.M
	goto an
as:
	q = *(*int32)(unsafe.Add(a, uint32(b)+296))
	if q != 0 {
		goto at
	}
	ag = 1
	W = 0
m:
	aR = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aR {
		goto n
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aS
	if aS != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
n:
	aT = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aT {
		goto o
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aU
	if aU != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
o:
	aV = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aV {
		goto p
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aW
	if aW != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
p:
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = W
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = W
	X = D
	goto I
ao:
	cM = *(*int32)(unsafe.Add(a, uint32(i)+4))
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(cM)+87)))
	if cN&16 != 0 {
		goto au
	}
	cO = m.G6
	aK = *(*int32)(unsafe.Add(a, uint32(cO)))
	if 1073741823 < aK {
		goto av
	}
	cP = m.G6
	*(*int32)(unsafe.Add(a, uint32(cP))) = aK + 1
av:
	aL = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aL {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = aL + 1
aw:
	R = m.Env.Malloc(m, int32(8))
	a = m.M
	if R == 0 {
		goto O
	}
	cQ = m.G6
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = cQ
	*(*int32)(unsafe.Add(a, uint32(R))) = i
	cR = m.G1
	S = cR + 526564
	T = R
	U = 1
ax:
	aN = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aN {
		y = S
		z = T
		A = U
		goto e
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aO
	if aO != 0 {
		y = S
		z = T
		A = U
		goto e
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	y = S
	z = T
	A = U
	goto e
ap:
	Fn189(m, b+224)
	a = m.M
	goto ar
au:
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = 0
	aM = m.Env.PyUnicode_AsUTF8AndSize(m, i, b+296)
	a = m.M
	if aM != 0 {
		goto as
	}
	Fn239(m, b+264)
	a = m.M
	cS = *(*int32)(unsafe.Add(a, uint32(b)+280))
	cT = *(*int32)(unsafe.Add(a, uint32(b)+284))
	cU = *(*int32)(unsafe.Add(a, uint32(b)+288))
	S = cU
	T = cT
	U = cS
	goto ax
at:
	V = m.Env.Malloc(m, q)
	a = m.M
	if V == 0 {
		goto N
	}
	if q == 0 {
		ag = V
		W = q
		goto m
	}
	base.MemoryCopy(m, V, aM, q)
	ag = V
	W = q
	goto m
G:
	cY = *(*int32)(unsafe.Add(a, uint32(k+4)))
	cZ = *(*int32)(unsafe.Add(a, uint32(k+12)))
	Fn190(m, p, cY, cZ)
	a = m.M
	goto H
F:
	a2 = m.G1
	cV = m.G0
	B = cV - 16
	m.G0 = B
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = 60
	*(*int32)(unsafe.Add(a, uint32(B))) = a2 + 205295
	cW = m.G2
	a3 = 8
	*(*int64)(unsafe.Add(a, uint32(B)+8)) = base.I64_extend_i32_u(cW+a3)<<32 | base.I64_extend_i32_u(B)
	cX = m.G1
	Fn217(m, cX+3861, B+a3, a2+525980)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
K:
	dd = m.G1
	de = *(*int32)(unsafe.Add(a, uint32(C)))
	df = *(*int32)(unsafe.Add(a, uint32(C)+4))
	dg = *(*int32)(unsafe.Add(a, uint32(df)+12))
	dh = m.T0[dg].(func(*base.Module, int32, int32, int32) int32)(m, de, dd+208778, 1)
	a = m.M
	Y = dh
	goto c
}
func Fn3270(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var t, d6, b, X, cj, aR, d7, aS, aT, q, D, E, I, r, J, K int32
	var aU, ck, cl, k, cm, cn, aV, co, d8, cp, cq, cr, d9, Y, Z, ea int32
	var u, cs, eb, ct, aW, ec, ed, ee, ef, eg, aX, aa, eh, cu, ab, cv int32
	var ei, ac, ad, ej, v, cw, ek, cx, aY, el, em, en, eo, ep, aZ, ae int32
	var cy, g, a0, cz, cA, af, cB, eq, w, a1, cC, cD, er, cE, cF, a2 int32
	var a3, es, et, eu, ev, ew, ag, a4, a5, a6, cG, ah, ai, a7, a8, a9 int32
	var ba, aj, cH, bb, ex, x, y, ak, s, c, L, N, bc, cI, cJ, cK int32
	var ey, e, al, l, bd, cL, cM, ez, cN, eA, cO, cP, am, cQ, eB, z int32
	var be, cR, cS, eC, cT, cU, bf, bg, eD, eE, eF, eG, eH, eI, an, ao int32
	var bh, bi, cV, ap, aq, cW, cX, eJ, cY, cZ, c0, h, O, c1, bj, i int32
	var ar, as, at, c2, eK, eL, bk, eM, eN, bl, c3, c4, eO, au, bm, c5 int32
	var eP, bn, eQ, bo, eR, bp, P, av, eS, c6, Q, eT, c7, c8, c9, da int32
	var j, bq, aw, db, br, bs, bt, eU, ax, ay, eV, A, dc, eW, dd, bu int32
	var eX, eY, eZ, e0, e1, de, az, df, aA, dg, dh, e2, aB, aC, e3, B int32
	var di, e4, dj, bv, e5, e6, e7, e8, dk, F, e9, dl, bw, bx, by, bz int32
	var bA, bB, dm, aD, bC, bD, bE, bF, bG, bH, fa, R, dn, fb, do, bI int32
	var bJ, bK, bL, bM, bN, fc, dp, bO, bP, bQ, bR, bS, bT, aE, bU, bV int32
	var bW, bX, bY, bZ, aF, fd, dq, S, fe, dr, G, ds, ff, aG, aH, fg int32
	var C, dt, fh, du, b0, fi, fj, fk, fl, fm, aI, fn, dv, b1, n, b2 int32
	var T, b3, H, b4, dw, dx, dy, dz, b5, dA, dB, dC, dD, U, dE, V int32
	var o, dF, fo, b6, b7, fp, b8, fq, dG, fr, b9, dH, dI, dJ, fs, ft int32
	var dK, dL, aJ, aK, fu, fv, dM, fw, fx, dN, aL, aM, dO, ca, cb, dP int32
	var dQ, dR, cc, cd, dS, dT, aN, fy, dU, fz, dV, fA, fB, dW, dX, aO int32
	var dY, aP, fC, dZ, fD, d0, fE, fF, f, fG, d1, aQ, fH, fI, W, fJ int32
	var d2 int32
	var fK, fL, fM, fN, fO, fP, ce, d3, fQ, fR, fS, cf, fT, fU, fV, fW int64
	var fX, fY, fZ, f0, f1, f2, cg, d4, f3, f4, p, d, ch, f5, f6, f7 int64
	var f8, f9, ga, ci, d5, gb, gc, gd int64
	t = 0
	d6 = m.G0
	b = d6 - 160
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = 17179869184
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = -1
	X = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cj = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aR = X + cj*28
	d7 = *(*int32)(unsafe.Add(a, uint32(l1)))
	if cj == t {
		bZ = t
		aF = X
		goto l
	}
	aS = b + 116
	aT = b + 32
	q = 0
	D = X
	E = 4
	I = t
	r = t
	J = t
	K = t
M:
	aU = D + 28
	ck = *(*int32)(unsafe.Add(a, uint32(D)))
	if ck == -1 {
		bZ = q
		aF = aU
		goto l
	}
	fK = *(*int64)(unsafe.Add(a, uint32(D)+20))
	*(*int64)(unsafe.Add(a, uint32(aT)+16)) = fK
	fL = *(*int64)(unsafe.Add(a, uint32(D)+12))
	*(*int64)(unsafe.Add(a, uint32(aT)+8)) = fL
	fM = *(*int64)(unsafe.Add(a, uint32(D)+4))
	*(*int64)(unsafe.Add(a, uint32(aT))) = fM
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ck
	fN = *(*int64)(unsafe.Add(a, uint32(b)+28))
	cl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = cl
	fO = *(*int64)(unsafe.Add(a, uint32(b)+44))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = fO
	fP = *(*int64)(unsafe.Add(a, uint32(b)+36))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = fP
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = fN
	k = m.Env.Malloc(m, int32(52))
	a = m.M
	if k == cl {
		goto N
	}
	ce = 0
	*(*int64)(unsafe.Add(a, uint32(k)+20)) = ce
	cm = 1
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = cm
	d3 = 1
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = d3
	*(*int64)(unsafe.Add(a, uint32(k))) = d3
	*(*int64)(unsafe.Add(a, uint32(k)+28)) = ce
	*(*int64)(unsafe.Add(a, uint32(k)+36)) = ce
	cn = 0
	*(*int32)(unsafe.Add(a, uint32(k)+44)) = cn
	*(*uint8)(unsafe.Add(a, uint32(k)+50)) = uint8(cn)
	*(*uint16)(unsafe.Add(a, uint32(k)+48)) = uint16(cm)
	aV = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = k
	fQ = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = fQ
	fR = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = fR
	fS = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = fS
	co = b + 28
	Fn3227(m, co)
	a = m.M
	Fn3713(m, co)
	a = m.M
	d8 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	m.Env.Free(m, d8)
	a = m.M
	cp = *(*int32)(unsafe.Add(a, uint32(b)+88))
	switch cp {
	case 0:
		a9 = I
		ba = r
		goto d
	case 1:
		goto O
	default:
	case 6:
		goto P
	}
	cq = *(*int32)(unsafe.Add(a, uint32(b)+16))
	cr = -1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = cr
	cf = *(*int64)(unsafe.Add(a, uint32(b)+20))
	if cq == cr {
		ab = q
		cv = E
		goto m
	}
	*(*int64)(unsafe.Add(a, uint32(b)+148)) = cf
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = cq
	Fn3230(m, b+112, b+144)
	a = m.M
	d9 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if q != d9 {
		aX = E
		goto n
	}
	Y = 4
	Z = b + Y
	ea = m.G0
	u = ea - 16
	m.G0 = u
	cs = *(*int32)(unsafe.Add(a, uint32(Z)))
	eb = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	ct = cs << 1
	if uint32(Y) < uint32(ct) {
		goto Q
	}
	aW = Y
R:
	Fn3691(m, u+Y, cs, eb, aW, 4, 28)
	a = m.M
	ec = *(*int32)(unsafe.Add(a, uint32(u)+4))
	if ec != 1 {
		goto S
	}
	ed = *(*int32)(unsafe.Add(a, uint32(u)+8))
	ee = *(*int32)(unsafe.Add(a, uint32(u)+12))
	Fn257(m, ed, ee)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	if d7 == 0 {
		goto T
	}
	m.Env.Free(m, X)
	a = m.M
T:
	ds = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if ds == -1 {
		b1 = G
		goto o
	}
	f6 = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = f6
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ds
	Fn3230(m, b+112, b+28)
	a = m.M
	ff = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if G != ff {
		goto p
	}
	aG = 4
	aH = b + aG
	fg = m.G0
	C = fg - 16
	m.G0 = C
	dt = *(*int32)(unsafe.Add(a, uint32(aH)))
	fh = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	du = dt << 1
	if uint32(aG) < uint32(du) {
		goto U
	}
	b0 = aG
V:
	Fn3691(m, C+aG, dt, fh, b0, 4, 28)
	a = m.M
	fi = *(*int32)(unsafe.Add(a, uint32(C)+4))
	if fi != 1 {
		goto W
	}
	fj = *(*int32)(unsafe.Add(a, uint32(C)+8))
	fk = *(*int32)(unsafe.Add(a, uint32(C)+12))
	Fn257(m, fj, fk)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	fd = base.I32_div_u_s(aR-aF, int32(28))
	if aR == aF {
		G = bZ
		goto e
	}
	dq = fd
	S = aF
X:
	Fn3227(m, S)
	a = m.M
	Fn3713(m, S)
	a = m.M
	fe = *(*int32)(unsafe.Add(a, uint32(S+24)))
	m.Env.Free(m, fe)
	a = m.M
	dr = dq + -1
	if dr != 0 {
		dq = dr
		S = S + 28
		goto X
	}
	G = bZ
	goto e
f:
	if aU != aR {
		q = aE
		D = aU
		E = bU
		I = bV
		r = bW
		J = bX
		K = bY
		goto M
	}
	G = aE
	goto e
q:
	switch dp + -1 {
	case 0, 5:
		aE = bO
		bU = bP
		bV = bQ
		bW = bR
		bX = bS
		bY = bT
		goto f
	default:
	}
	Fn3713(m, b+88)
	a = m.M
	aE = bO
	bU = bP
	bV = bQ
	bW = bR
	bX = bS
	bY = bT
	goto f
g:
	if ex == 0 {
		goto Y
	}
	m.Env.Free(m, aj)
	a = m.M
Y:
	m.Env.Free(m, aV)
	a = m.M
	fc = *(*int32)(unsafe.Add(a, uint32(b)+88))
	dp = fc
	bO = bI
	bP = bJ
	bQ = bK
	bR = bL
	bS = bM
	bT = bN
	goto q
r:
	fa = base.I32_div_u_s(bb-aD, int32(28))
	if bb == aD {
		bI = bC
		bJ = bD
		bK = bE
		bL = bF
		bM = bG
		bN = bH
		goto g
	}
	R = aD
	dn = fa
Z:
	Fn3227(m, R)
	a = m.M
	Fn3713(m, R)
	a = m.M
	fb = *(*int32)(unsafe.Add(a, uint32(R+24)))
	m.Env.Free(m, fb)
	a = m.M
	do = dn + -1
	if do != 0 {
		R = R + 28
		dn = do
		goto Z
	}
	bI = bC
	bJ = bD
	bK = bE
	bL = bF
	bM = bG
	bN = bH
	goto g
N:
	Fn2748(m, 52, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	Fn194(m, 1, g)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
P:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+96))
	cH = *(*int32)(unsafe.Add(a, uint32(b)+100))
	bb = aj + cH*28
	ex = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if cH == 0 {
		aD = aj
		bC = q
		bD = E
		bE = I
		bF = r
		bG = J
		bH = K
		goto r
	}
	x = q
	y = aj
	ak = E
	s = I
	c = r
	L = J
	N = K
ab:
	bc = *(*int32)(unsafe.Add(a, uint32(y)))
	if bc == -1 {
		goto ac
	}
	cI = y + 20
	fZ = *(*int64)(unsafe.Add(a, uint32(cI)))
	*(*int64)(unsafe.Add(a, uint32(aS)+16)) = fZ
	cJ = y + 12
	f0 = *(*int64)(unsafe.Add(a, uint32(cJ)))
	*(*int64)(unsafe.Add(a, uint32(aS)+8)) = f0
	f1 = *(*int64)(unsafe.Add(a, uint32(y+4)))
	*(*int64)(unsafe.Add(a, uint32(aS))) = f1
	cK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = cK
	f2 = *(*int64)(unsafe.Add(a, uint32(cJ)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = f2
	ey = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = ey
	e = *(*int32)(unsafe.Add(a, uint32(b)+120))
	al = *(*int32)(unsafe.Add(a, uint32(b)+116))
	l = m.Env.Malloc(m, int32(52))
	a = m.M
	if l == cK {
		goto ad
	}
	cg = 0
	*(*int64)(unsafe.Add(a, uint32(l)+20)) = cg
	bd = 1
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = bd
	d4 = 1
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = d4
	*(*int64)(unsafe.Add(a, uint32(l))) = d4
	*(*int64)(unsafe.Add(a, uint32(l)+28)) = cg
	*(*int64)(unsafe.Add(a, uint32(l)+36)) = cg
	cL = 0
	*(*int32)(unsafe.Add(a, uint32(l)+44)) = cL
	*(*uint8)(unsafe.Add(a, uint32(l)+50)) = uint8(cL)
	*(*uint16)(unsafe.Add(a, uint32(l)+48)) = uint16(bd)
	cM = *(*int32)(unsafe.Add(a, uint32(b)+136))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = l
	ez = *(*int32)(unsafe.Add(a, uint32(b)+152))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ez
	f3 = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = f3
	cN = b + 112
	Fn3227(m, cN)
	a = m.M
	Fn3713(m, cN)
	a = m.M
	eA = *(*int32)(unsafe.Add(a, uint32(b)+136))
	m.Env.Free(m, eA)
	a = m.M
	if bc != bd {
		goto ae
	}
	cO = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if cO != -1 {
		goto af
	}
	if e != 0 {
		goto ag
	}
	aq = 1
s:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = e
	cW = aq
	cX = e
ah:
	if e == 0 {
		goto ai
	}
	m.Env.Free(m, al)
	a = m.M
ai:
	m.Env.Free(m, cM)
	a = m.M
	bw = x
	bx = ak
	by = cW
	bz = cX
	bA = L
	bB = N
aj:
	dm = y + 28
	if dm != bb {
		x = bw
		y = dm
		ak = bx
		s = by
		c = bz
		L = bA
		N = bB
		goto ab
	}
	bI = bw
	bJ = bx
	bK = by
	bL = bz
	bM = bA
	bN = bB
	goto g
d:
	m.Env.Free(m, aV)
	a = m.M
	dp = cp
	bO = q
	bP = E
	bQ = a9
	bR = ba
	bS = J
	bT = K
	goto q
O:
	g = *(*int32)(unsafe.Add(a, uint32(b)+96))
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+92))
	cz = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if cz == -1 {
		goto ak
	}
	if uint32(g) <= uint32(cz-r) {
		goto al
	}
	cA = 16
	af = b + cA
	cB = 1
	eq = m.G0
	w = eq - cA
	m.G0 = w
	a1 = g + r
	if uint32(g) <= uint32(a1) {
		goto am
	}
	cC = 0
	Fn257(m, cC, cC)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	ei = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if ab != ei {
		aZ = cv
		goto t
	}
	ac = 4
	ad = b + ac
	ej = m.G0
	v = ej - 16
	m.G0 = v
	cw = *(*int32)(unsafe.Add(a, uint32(ad)))
	ek = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	cx = cw << 1
	if uint32(ac) < uint32(cx) {
		goto an
	}
	aY = ac
ao:
	Fn3691(m, v+ac, cw, ek, aY, 4, 28)
	a = m.M
	el = *(*int32)(unsafe.Add(a, uint32(v)+4))
	if el != 1 {
		goto ap
	}
	em = *(*int32)(unsafe.Add(a, uint32(v)+8))
	en = *(*int32)(unsafe.Add(a, uint32(v)+12))
	Fn257(m, em, en)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	aa = aX + q*28
	fT = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(aa))) = fT
	eh = *(*int32)(unsafe.Add(a, uint32(b)+136))
	*(*int32)(unsafe.Add(a, uint32(aa)+24)) = eh
	fU = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(aa)+16)) = fU
	fV = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(aa)+8)) = fV
	cu = q + 1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cu
	ab = cu
	cv = aX
	goto m
aq:
	eg = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aX = eg
	goto n
Q:
	aW = ct
	goto R
S:
	ef = *(*int32)(unsafe.Add(a, uint32(u)+8))
	*(*int32)(unsafe.Add(a, uint32(Z))) = aW
	*(*int32)(unsafe.Add(a, uint32(Z)+4)) = ef
	m.G0 = u + 16
	goto aq
t:
	fW = *(*int64)(unsafe.Add(a, uint32(b)+96))
	fX = *(*int64)(unsafe.Add(a, uint32(b)+104))
	ae = aZ + ab*28
	fY = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(ae))) = fY
	*(*int32)(unsafe.Add(a, uint32(ae)+24)) = aV
	*(*int64)(unsafe.Add(a, uint32(ae)+16)) = fX
	*(*int64)(unsafe.Add(a, uint32(ae)+8)) = fW
	cy = ab + 1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cy
	aE = cy
	bU = aZ
	bV = base.I32_wrap_i64(cf)
	bW = base.I32_wrap_i64(int64(uint64(cf) >> 32))
	bX = J
	bY = K
	goto f
ar:
	ep = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aZ = ep
	goto t
an:
	aY = cx
	goto ao
ap:
	eo = *(*int32)(unsafe.Add(a, uint32(v)+8))
	*(*int32)(unsafe.Add(a, uint32(ad))) = aY
	*(*int32)(unsafe.Add(a, uint32(ad)+4)) = eo
	m.G0 = v + 16
	goto ar
u:
	if g == 0 {
		a9 = a7
		ba = a8
		goto d
	}
	m.Env.Free(m, a0)
	a = m.M
	a9 = a7
	ba = a8
	goto d
ak:
	if g != 0 {
		goto as
	}
	ai = 1
v:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = g
	a7 = ai
	a8 = g
	goto u
h:
	cG = a6 + g
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = cG
	a7 = a5
	a8 = cG
	goto u
w:
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if g == 0 {
		a5 = a4
		a6 = ag
		goto h
	}
	base.MemoryCopy(m, a4+ag, a0, g)
	a5 = a4
	a6 = ag
	goto h
al:
	if g == 0 {
		a5 = I
		a6 = r
		goto h
	}
	ag = r
	goto w
at:
	ew = *(*int32)(unsafe.Add(a, uint32(b)+24))
	ag = ew
	goto w
am:
	cD = *(*int32)(unsafe.Add(a, uint32(af)))
	er = *(*int32)(unsafe.Add(a, uint32(af)+4))
	cE = 8
	cF = cD << 1
	if uint32(a1) < uint32(cF) {
		goto au
	}
	a2 = a1
av:
	if uint32(a2) < uint32(cE) {
		goto aw
	}
	a3 = a2
ax:
	Fn3691(m, w+4, cD, er, a3, cB, cB)
	a = m.M
	es = *(*int32)(unsafe.Add(a, uint32(w)+4))
	if es != 1 {
		goto ay
	}
	et = *(*int32)(unsafe.Add(a, uint32(w)+8))
	eu = *(*int32)(unsafe.Add(a, uint32(w)+12))
	Fn257(m, et, eu)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
au:
	a2 = cF
	goto av
aw:
	a3 = cE
	goto ax
ay:
	ev = *(*int32)(unsafe.Add(a, uint32(w)+8))
	*(*int32)(unsafe.Add(a, uint32(af))) = a3
	*(*int32)(unsafe.Add(a, uint32(af)+4)) = ev
	m.G0 = w + 16
	goto at
as:
	ah = m.Env.Malloc(m, g)
	a = m.M
	if ah == 0 {
		goto aa
	}
	if g == 0 {
		ai = ah
		goto v
	}
	base.MemoryCopy(m, ah, a0, g)
	ai = ah
	goto v
az:
	Fn2748(m, 52, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
x:
	e2 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if aA != e2 {
		goto y
	}
	aB = 4
	aC = b + aB
	e3 = m.G0
	B = e3 - 16
	m.G0 = B
	di = *(*int32)(unsafe.Add(a, uint32(aC)))
	e4 = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	dj = di << 1
	if uint32(aB) < uint32(dj) {
		goto aA
	}
	bv = aB
aB:
	Fn3691(m, B+aB, di, e4, bv, 4, 28)
	a = m.M
	e5 = *(*int32)(unsafe.Add(a, uint32(B)+4))
	if e5 != 1 {
		goto aC
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(B)+8))
	e7 = *(*int32)(unsafe.Add(a, uint32(B)+12))
	Fn257(m, e6, e7)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
z:
	ch = 0
	*(*int64)(unsafe.Add(a, uint32(j)+20)) = ch
	bt = 1
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = bt
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = bq
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = bt
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = bq
	*(*int32)(unsafe.Add(a, uint32(j))) = bt
	*(*int64)(unsafe.Add(a, uint32(j)+28)) = ch
	*(*int64)(unsafe.Add(a, uint32(j)+36)) = ch
	*(*int32)(unsafe.Add(a, uint32(j)+44)) = 0
	*(*uint8)(unsafe.Add(a, uint32(j)+50)) = uint8(aw)
	*(*uint8)(unsafe.Add(a, uint32(j)+49)) = uint8(aw)
	*(*uint8)(unsafe.Add(a, uint32(j)+48)) = uint8(db)
	eU = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if x != eU {
		de = ak
		goto A
	}
	ax = 4
	ay = b + ax
	eV = m.G0
	A = eV - 16
	m.G0 = A
	dc = *(*int32)(unsafe.Add(a, uint32(ay)))
	eW = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	dd = dc << 1
	if uint32(ax) < uint32(dd) {
		goto aD
	}
	bu = ax
aE:
	Fn3691(m, A+ax, dc, eW, bu, 4, 28)
	a = m.M
	eX = *(*int32)(unsafe.Add(a, uint32(A)+4))
	if eX != 1 {
		goto aF
	}
	eY = *(*int32)(unsafe.Add(a, uint32(A)+8))
	eZ = *(*int32)(unsafe.Add(a, uint32(A)+12))
	Fn257(m, eY, eZ)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
B:
	c9 = m.Env.Malloc(m, int32(52))
	a = m.M
	if c9 == 0 {
		goto az
	}
	da = 0
	j = c9
	bq = da
	aw = da
	db = 1
	br = L
	bs = N
	goto z
aG:
	Fn2748(m, 52, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aH:
	Fn194(m, 1, e)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ad:
	Fn2748(m, 52, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ae:
	eJ = *(*int32)(unsafe.Add(a, uint32(b)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = eJ
	f4 = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = f4
	cY = *(*int32)(unsafe.Add(a, uint32(b)+16))
	cZ = -1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = cZ
	if cY == cZ {
		aA = x
		dg = L
		dh = N
		goto x
	}
	if uint32(cY) <= uint32(c) {
		goto aI
	}
	if c != 0 {
		goto aJ
	}
	m.Env.Free(m, s)
	a = m.M
	goto B
ag:
	ap = m.Env.Malloc(m, e)
	a = m.M
	if ap == 0 {
		goto aH
	}
	if e == 0 {
		aq = ap
		goto s
	}
	base.MemoryCopy(m, ap, al, e)
	aq = ap
	goto s
af:
	if uint32(e) <= uint32(cO-c) {
		goto aK
	}
	cP = 16
	am = b + cP
	cQ = 1
	eB = m.G0
	z = eB - cP
	m.G0 = z
	be = e + c
	if uint32(e) <= uint32(be) {
		goto aL
	}
	cR = 0
	Fn257(m, cR, cR)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	aD = y + 28
	bC = x
	bD = ak
	bE = s
	bF = c
	bG = L
	bH = N
	goto r
i:
	cV = bi + e
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = cV
	cW = bh
	cX = cV
	goto ah
C:
	if e == 0 {
		bh = an
		bi = ao
		goto i
	}
	base.MemoryCopy(m, an+ao, al, e)
	bh = an
	bi = ao
	goto i
aK:
	if e == 0 {
		bh = s
		bi = c
		goto i
	}
	an = s
	ao = c
	goto C
aM:
	eH = *(*int32)(unsafe.Add(a, uint32(b)+20))
	eI = *(*int32)(unsafe.Add(a, uint32(b)+24))
	an = eH
	ao = eI
	goto C
aL:
	cS = *(*int32)(unsafe.Add(a, uint32(am)))
	eC = *(*int32)(unsafe.Add(a, uint32(am)+4))
	cT = 8
	cU = cS << 1
	if uint32(be) < uint32(cU) {
		goto aN
	}
	bf = be
aO:
	if uint32(bf) < uint32(cT) {
		goto aP
	}
	bg = bf
aQ:
	Fn3691(m, z+4, cS, eC, bg, cQ, cQ)
	a = m.M
	eD = *(*int32)(unsafe.Add(a, uint32(z)+4))
	if eD != 1 {
		goto aR
	}
	eE = *(*int32)(unsafe.Add(a, uint32(z)+8))
	eF = *(*int32)(unsafe.Add(a, uint32(z)+12))
	Fn257(m, eE, eF)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aN:
	bf = cU
	goto aO
aP:
	bg = cT
	goto aQ
aR:
	eG = *(*int32)(unsafe.Add(a, uint32(z)+8))
	*(*int32)(unsafe.Add(a, uint32(am))) = bg
	*(*int32)(unsafe.Add(a, uint32(am)+4)) = eG
	m.G0 = z + 16
	goto aM
D:
	O = b + 144
	if c == 0 {
		goto E
	}
	c1 = c + -7
	if uint32(c) < uint32(c1) {
		goto aS
	}
	bj = c1
aT:
	i = 0
aU:
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(h+i))))
	as = base.I32_extend8_s(ar)
	if as < 0 {
		goto aV
	}
	if ((h+3)&-4-h-i)&3 != 0 {
		goto aW
	}
	if uint32(bj) <= uint32(i) {
		P = i
		goto F
	}
	at = i
aX:
	c2 = h + at
	eK = *(*int32)(unsafe.Add(a, uint32(c2+4)))
	eL = *(*int32)(unsafe.Add(a, uint32(c2)))
	if (eK|eL)&-2139062144 != 0 {
		P = at
		goto F
	}
	bk = at + 8
	if uint32(bk) < uint32(bj) {
		at = bk
		goto aX
	}
	P = bk
F:
	if uint32(c) <= uint32(P) {
		Q = P
		goto b
	}
	av = P
aY:
	eS = int32(*(*int8)(unsafe.Add(a, uint32(h+av))))
	if eS < 0 {
		Q = av
		goto b
	}
	c6 = av + 1
	if c != c6 {
		av = c6
		goto aY
	}
E:
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(O))) = 0
aZ:
	eT = *(*int32)(unsafe.Add(a, uint32(b)+144))
	c7 = m.Env.Malloc(m, int32(52))
	a = m.M
	if c7 == 0 {
		goto aG
	}
	c8 = 1
	j = c7
	bq = c
	aw = c8
	db = eT ^ c8
	br = h
	bs = c
	goto z
aI:
	if c == 0 {
		goto B
	}
	h = s
	goto D
aJ:
	c0 = m.Env.Realloc(m, s, c)
	a = m.M
	if c0 != 0 {
		h = c0
		goto D
	}
	Fn194(m, 1, c)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aS:
	bj = 0
	goto aT
b:
	if uint32(Q) < uint32(c) {
		i = Q
		goto aU
	}
	goto E
aW:
	Q = i + 1
	goto b
aV:
	p = 1103806595072
	eM = m.G1
	eN = int32(*(*uint8)(unsafe.Add(a, uint32(eM+76402+ar))))
	switch eN + -2 {
	case 0:
		goto a0
	case 1:
		goto a1
	case 2:
		goto a2
	default:
		d = p
	}
a:
	*(*int64)(unsafe.Add(a, uint32(O)+4)) = d | base.I64_extend_i32_u(i)
	*(*int32)(unsafe.Add(a, uint32(O))) = 1
	goto aZ
j:
	Q = bp + 1
	goto b
c:
	bo = i + 2
	if uint32(c) <= uint32(bo) {
		d = 0
		goto a
	}
	eR = int32(*(*int8)(unsafe.Add(a, uint32(h+bo))))
	if eR <= -65 {
		bp = bo
		goto j
	}
	d = 2203318222848
	goto a
a3:
	bm = int32(*(*int8)(unsafe.Add(a, uint32(h+c4))))
	switch ar + -240 {
	case 0:
		goto a4
	default:
	case 4:
		goto a5
	}
	if 2 < uint32((as+15)&255) {
		d = p
		goto a
	}
	if bm < -64 {
		goto k
	}
	d = p
	goto a
a6:
	au = int32(*(*int8)(unsafe.Add(a, uint32(h+c3))))
	switch ar + -224 {
	case 0:
		goto a7
	default:
	case 13:
		goto a8
	}
	if uint32((as+31)&255) < 12 {
		goto a9
	}
	if as&-2 != -18 {
		d = p
		goto a
	}
	if au < -64 {
		goto c
	}
	d = p
	goto a
ba:
	eO = int32(*(*int8)(unsafe.Add(a, uint32(h+bl))))
	if -65 < eO {
		d = p
		goto a
	}
	bp = bl
	goto j
a2:
	c4 = i + 1
	if uint32(c4) < uint32(c) {
		goto a3
	}
	d = 0
	goto a
a1:
	c3 = i + 1
	if uint32(c3) < uint32(c) {
		goto a6
	}
	d = 0
	goto a
a0:
	bl = i + 1
	if uint32(bl) < uint32(c) {
		goto ba
	}
	d = 0
	goto a
a8:
	if -97 < au {
		d = p
		goto a
	}
	goto c
a7:
	if au&-32 == -96 {
		goto c
	}
	d = p
	goto a
a9:
	if au < -64 {
		goto c
	}
	d = p
	goto a
k:
	c5 = i + 2
	if uint32(c5) < uint32(c) {
		goto bb
	}
	d = 0
	goto a
a5:
	if -113 < bm {
		d = p
		goto a
	}
	goto k
a4:
	if uint32((bm+112)&255) < 48 {
		goto k
	}
	d = p
	goto a
bb:
	eP = int32(*(*int8)(unsafe.Add(a, uint32(h+c5))))
	if !(eP <= -65) {
		d = 2203318222848
		goto a
	}
	bn = i + 3
	if uint32(c) <= uint32(bn) {
		d = 0
		goto a
	}
	eQ = int32(*(*int8)(unsafe.Add(a, uint32(h+bn))))
	if eQ < -64 {
		bp = bn
		goto j
	}
	d = 3302829850624
	goto a
A:
	az = de + x*28
	*(*int32)(unsafe.Add(a, uint32(az)+24)) = j
	*(*int32)(unsafe.Add(a, uint32(az)+8)) = bs
	*(*int32)(unsafe.Add(a, uint32(az)+4)) = br
	*(*int32)(unsafe.Add(a, uint32(az))) = aw
	df = x + 1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = df
	aA = df
	dg = br
	dh = bs
	goto x
bc:
	e1 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	de = e1
	goto A
aD:
	bu = dd
	goto aE
aF:
	e0 = *(*int32)(unsafe.Add(a, uint32(A)+8))
	*(*int32)(unsafe.Add(a, uint32(ay))) = bu
	*(*int32)(unsafe.Add(a, uint32(ay)+4)) = e0
	m.G0 = A + 16
	goto bc
y:
	dk = *(*int32)(unsafe.Add(a, uint32(b)+8))
	F = dk + aA*28
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = al
	*(*int32)(unsafe.Add(a, uint32(F))) = bc
	f5 = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(F)+12)) = f5
	e9 = *(*int32)(unsafe.Add(a, uint32(b)+80))
	*(*int32)(unsafe.Add(a, uint32(F)+20)) = e9
	*(*int32)(unsafe.Add(a, uint32(F)+24)) = cM
	dl = aA + 1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = dl
	bw = dl
	bx = dk
	by = s
	bz = c
	bA = dg
	bB = dh
	goto aj
aA:
	bv = dj
	goto aB
aC:
	e8 = *(*int32)(unsafe.Add(a, uint32(B)+8))
	*(*int32)(unsafe.Add(a, uint32(aC))) = bv
	*(*int32)(unsafe.Add(a, uint32(aC)+4)) = e8
	m.G0 = B + 16
	goto y
o:
	switch b1 {
	case 0:
		goto bd
	case 1:
		goto be
	default:
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	T = 0
	b3 = b1 * 28
	H = 1
	b4 = b2 + 24
	dw = H
	dx = H
	dy = b3
	dz = T
	b5 = T
	dA = H
	dB = T
	dC = H
	dD = H
	U = T
	dE = H
	V = T
bf:
	o = *(*int32)(unsafe.Add(a, uint32(b4)))
	dF = 0
	if dA&1 == dF {
		b6 = dF
		goto bg
	}
	fo = int32(*(*uint8)(unsafe.Add(a, uint32(o)+48)))
	b6 = fo
bg:
	b7 = 0
	if dD&1 == b7 {
		b8 = b7
		goto bh
	}
	fp = int32(*(*uint8)(unsafe.Add(a, uint32(o)+49)))
	b8 = fp
bh:
	fq = *(*int32)(unsafe.Add(a, uint32(o)+44))
	dG = *(*int32)(unsafe.Add(a, uint32(o)+20))
	if dw&1 == 0 {
		b9 = b7
		goto bi
	}
	fr = int32(*(*uint8)(unsafe.Add(a, uint32(o)+50)))
	b9 = fr
bi:
	dH = b5 + fq
	dI = dG + dz
	if dC == 1 {
		goto bj
	}
	aJ = 0
	aK = V
G:
	fu = *(*int32)(unsafe.Add(a, uint32(o)+24))
	fv = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if dE&1 != 0 {
		goto bk
	}
	aL = U
	aM = 0
H:
	dO = fu | dB
	if uint32(dH) < uint32(b5) {
		goto bl
	}
	ca = dH
bm:
	if uint32(dI) < uint32(dG) {
		goto bn
	}
	cb = dI
bo:
	dP = fv & dx
	dQ = dy + -28
	if dQ != 0 {
		b4 = b4 + 28
		dw = b9
		dx = dP
		dy = dQ
		dz = cb
		b5 = ca
		dA = b6
		dB = dO
		dC = aJ
		dD = b8
		U = aL
		dE = aM
		V = aK
		goto bf
	}
	dR = 0
	cc = b3 + -28
	cd = b2 + 24
	dS = dR
	dT = dR
bp:
	aN = *(*int32)(unsafe.Add(a, uint32(cd)))
	fy = *(*int32)(unsafe.Add(a, uint32(aN)+36))
	dU = fy | dT
	fz = *(*int32)(unsafe.Add(a, uint32(aN)+28))
	dV = fz | dS
	fA = *(*int32)(unsafe.Add(a, uint32(aN)+8))
	if fA != 1 {
		goto I
	}
	fB = *(*int32)(unsafe.Add(a, uint32(aN)+12))
	if fB != 0 {
		goto I
	}
	if cc != 0 {
		cc = cc + -28
		cd = cd + 28
		dS = dV
		dT = dU
		goto bp
	}
I:
	dW = 0
	dX = dW
	aO = b3
	dY = dW
bq:
	aP = *(*int32)(unsafe.Add(a, uint32(b2+-4+aO)))
	fC = *(*int32)(unsafe.Add(a, uint32(aP)+40))
	dZ = fC | dX
	fD = *(*int32)(unsafe.Add(a, uint32(aP)+32))
	d0 = fD | dY
	fE = *(*int32)(unsafe.Add(a, uint32(aP)+8))
	if fE != 1 {
		goto J
	}
	fF = *(*int32)(unsafe.Add(a, uint32(aP)+12))
	if fF != 0 {
		goto J
	}
	if aO != 28 {
		dX = dZ
		aO = aO + -28
		dY = d0
		goto bq
	}
J:
	f = m.Env.Malloc(m, int32(52))
	a = m.M
	if f == 0 {
		goto br
	}
	*(*uint8)(unsafe.Add(a, uint32(f)+50)) = uint8(b9)
	*(*uint8)(unsafe.Add(a, uint32(f)+49)) = uint8(b8)
	*(*uint8)(unsafe.Add(a, uint32(f)+48)) = uint8(b6)
	*(*int32)(unsafe.Add(a, uint32(f)+44)) = ca
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = dZ
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = dU
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = d0
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = dV
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = dO
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = cb
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = dP
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = aL
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = aM
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = aK
	*(*int32)(unsafe.Add(a, uint32(f))) = aJ
	ga = *(*int64)(unsafe.Add(a, uint32(b)+4))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = ga
	fG = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = fG
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = f
	*(*int32)(unsafe.Add(a, uint32(l0))) = 6
K:
	m.G0 = b + 160
	return
p:
	fm = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aI = fm + G*28
	f7 = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(aI))) = f7
	f8 = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(aI)+8)) = f8
	f9 = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(aI)+16)) = f9
	fn = *(*int32)(unsafe.Add(a, uint32(b)+136))
	*(*int32)(unsafe.Add(a, uint32(aI)+24)) = fn
	dv = G + 1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = dv
	b1 = dv
	goto o
U:
	b0 = du
	goto V
W:
	fl = *(*int32)(unsafe.Add(a, uint32(C)+8))
	*(*int32)(unsafe.Add(a, uint32(aH))) = b0
	*(*int32)(unsafe.Add(a, uint32(aH)+4)) = fl
	m.G0 = C + 16
	goto p
L:
	m.Env.Free(m, d2)
	a = m.M
	goto K
be:
	W = *(*int32)(unsafe.Add(a, uint32(b)+8))
	gb = *(*int64)(unsafe.Add(a, uint32(W)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = gb
	gc = *(*int64)(unsafe.Add(a, uint32(W)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = gc
	gd = *(*int64)(unsafe.Add(a, uint32(W)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = gd
	fJ = *(*int32)(unsafe.Add(a, uint32(W)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = fJ
	d2 = W
	goto L
bs:
	ci = 0
	*(*int64)(unsafe.Add(a, uint32(n)+20)) = ci
	d1 = 1
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = d1
	d5 = 1
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = d5
	*(*int64)(unsafe.Add(a, uint32(n))) = d5
	*(*int64)(unsafe.Add(a, uint32(n)+28)) = ci
	*(*int64)(unsafe.Add(a, uint32(n)+36)) = ci
	aQ = 0
	*(*int32)(unsafe.Add(a, uint32(n)+44)) = aQ
	*(*uint8)(unsafe.Add(a, uint32(n)+50)) = uint8(aQ)
	*(*uint16)(unsafe.Add(a, uint32(n)+48)) = uint16(d1)
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = n
	*(*int32)(unsafe.Add(a, uint32(l0))) = aQ
	fH = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if fH == aQ {
		goto K
	}
	fI = *(*int32)(unsafe.Add(a, uint32(b)+8))
	d2 = fI
	goto L
bd:
	n = m.Env.Malloc(m, int32(52))
	a = m.M
	if n != 0 {
		goto bs
	}
	Fn2748(m, 52, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bj:
	dJ = 0
	fs = *(*int32)(unsafe.Add(a, uint32(o)))
	if fs == dJ {
		aJ = dJ
		aK = V
		goto G
	}
	ft = *(*int32)(unsafe.Add(a, uint32(o)+4))
	dK = V + ft
	if uint32(dK) < uint32(V) {
		goto bt
	}
	dL = dK
bu:
	aJ = 1
	aK = dL
	goto G
bt:
	dL = -1
	goto bu
bk:
	dM = 0
	fw = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if fw == dM {
		aL = U
		aM = dM
		goto H
	}
	fx = *(*int32)(unsafe.Add(a, uint32(o)+12))
	dN = fx + U
	aL = dN
	aM = base.B2i32(uint32(U) <= uint32(dN))
	goto H
bl:
	ca = -1
	goto bm
bn:
	cb = -1
	goto bo
br:
	Fn2748(m, 52, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3349(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var al, cm, Q, t, cn, co, aW, P, d, R, j, am, aX, S, aY, w int32
	var Y, an, aZ, a0, ao, ap, aq, a1, a2, a3, cp, a4, cq, T, a5, cr int32
	var cs, ct, cu, cv, Z, cw, cx, cy, cz, cA, cB, cC, a6, cD, cE, a7 int32
	var z, cF, cG, cH, a8, a9, cI, cJ, ba, A, cK, cL, U, cM, bb, bc int32
	var u, ar, bd, cN, cO, be, bf, aa, N, cP, cQ, i, ab, l, n, cR int32
	var cS, bg, B, cT, cU, bh, o, C, cV, as, V, at, p, bi, au, cW int32
	var cX, cY, cZ, bj, D, c0, c1, c2, c3, bk, E, c4, c5, c6, c7, c8 int32
	var c9, da, av, db, bl, dc, dd, de, df, dg, bm, F, dh, di, dj, bn int32
	var dk, dl, dm, dn, do, dp, dq, W, bo, bp, aw, bq, ax, br, bs, bt int32
	var bu, ac, dr, ad, ds, e, dt, du, dv, dw, dx, dy, dz, b, c, q int32
	var bv, ay, dA, dB, dC, dD, dE, dF, dG, dH, dI, az, dJ, dK, aA, dL int32
	var bw, dM, dN, dO, dP, dQ, dR, bx, G, dS, dT, by, dU, bz, dV, dW int32
	var dX, aB, dY, dZ, d0, d1, aC, bA, aD, bB, bC, bD, bE, aE, bF, r int32
	var s, d2, d3, aF, bG, d4, x, bH, k, v, aG, d5, d6, d7, d8, bI int32
	var H, d9, ea, eb, ec, bJ, I, ed, ee, ef, eg, eh, ei, bK, J, ej int32
	var ek, aH, el, em, en, aI, aJ, bL, eo, ep, eq, ae, bM, aK, er, es int32
	var et, eu, aL, ev, ew, ex, bN, aM, ey, ez, eA, eB, aN, eC, eD, eE int32
	var bO, eF, eG, X, bP, bQ, bR, aO, bS, eH, eI, O, bT, bU, bV, eJ int32
	var aP, bW, bX, bY, aQ, bZ, b0, b1, af, eK, ag, eL, f, eM, eN, eO int32
	var eP, eQ, eR, eS, g, h, y, ah, aR, aS, b2, aT, b3, eT, eU, eV int32
	var eW, b4, K, eX, eY, eZ, e0, e1, e2, b5, L, e3, e4, e5, e6 int32
	var b6, b7, b8, ai, aU, b9, ca, cb, aj, cc, cd, ce, aV, cf, cg, ch int64
	var ak, ci, cj, ck, cl int64
	al = 0
	cm = m.G0
	Q = cm - 16
	m.G0 = Q
	t = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(t)+354)))
	if cn != 1 {
		aW = al
		goto L
	}
	co = int32(*(*uint8)(unsafe.Add(a, uint32(t)+355)))
	aW = co
L:
	P = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	d = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	if uint32(d) < uint32(P) {
		goto t
	}
	R = *(*int32)(unsafe.Add(a, uint32(l1)+312))
	j = l5 - R
	if uint32(l5) < uint32(j) {
		goto M
	}
	am = j
N:
	aX = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if uint32(am) < uint32(aX) {
		goto O
	}
	S = aX
P:
	aY = 32
	if uint32(S) < uint32(aY) {
		goto Q
	}
	w = aY
R:
	*(*int32)(unsafe.Add(a, uint32(l2)+12)) = w
	Y = w << 2
	an = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if S == 0 {
		goto u
	}
	if Y == 0 {
		goto u
	}
	base.MemoryFill(m, an, int32(0), Y)
u:
	if l5 == 0 {
		goto v
	}
	aZ = l5 << 2
	if aZ == 0 {
		goto v
	}
	base.MemoryFill(m, l4, int32(0), aZ)
v:
	a0 = *(*int32)(unsafe.Add(a, uint32(t)+348))
	if a0 == 0 {
		goto w
	}
	ao = 1
	ap = int32(uint32(l5+ao) >> (uint(ao) % 32))
	aq = l4
	a1 = a0
S:
	if ap == 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = P + ao
	a2 = -1
	a3 = a1 + a2
	if a3 != 0 {
		ap = ap + a2
		aq = aq + 8
		a1 = a3
		goto S
	}
w:
	cp = *(*int32)(unsafe.Add(a, uint32(l3)))
	switch cp {
	default:
	case 1:
		goto T
	case 2:
		goto U
	}
	cu = *(*int32)(unsafe.Add(a, uint32(t)+304))
	cv = *(*int32)(unsafe.Add(a, uint32(t)+308))
	if cu == cv {
		goto V
	}
	Z = m.Env.Malloc(m, int32(12))
	a = m.M
	if Z == 0 {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(Z)+4)) = 0
	cw = 3
	*(*uint8)(unsafe.Add(a, uint32(Z))) = uint8(cw)
	a8 = Z
X:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = a8
f:
	m.G0 = Q + 16
	return
c:
	if aW&1 != 0 {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto f
t:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	goto f
M:
	am = 0
	goto N
O:
	S = am
	goto P
Q:
	w = S
	goto R
g:
	if uint32(P) < uint32(d) {
		goto Z
	}
	cM = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	aE = U
	bF = cM
	r = 0
	s = al
aa:
	if uint32(aE) < uint32(bF) {
		g = r
		h = s
		goto a
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(l1)+304))
	d3 = *(*int32)(unsafe.Add(a, uint32(l1)+308))
	aF = int32(int64(aE<<(uint(d2)%32)) + int64(d3))
	bG = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if uint32(bG) <= uint32(aF) {
		goto ab
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aV = *(*int64)(unsafe.Add(a, uint32(d4+aF<<3)))
	x = base.I32_wrap_i64(aV)
	bH = x & 1023
	if bH == 0 {
		goto x
	}
	k = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	v = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if d == 0 {
		goto ac
	}
	if x&1 != 0 {
		g = r
		h = s
		goto a
	}
ac:
	if x&2 == 0 {
		goto ad
	}
	if d != k {
		g = r
		h = s
		goto a
	}
ad:
	if d == 0 {
		goto y
	}
	if x&4 == 0 {
		goto y
	}
	aG = d + -1
	if uint32(k) <= uint32(aG) {
		goto ae
	}
	d5 = int32(*(*uint8)(unsafe.Add(a, uint32(v+aG))))
	d6 = int32(*(*uint8)(unsafe.Add(a, uint32(t)+352)))
	if d5 != d6 {
		g = r
		h = s
		goto a
	}
y:
	if x&8 == 0 {
		goto z
	}
	if d == k {
		goto z
	}
	if uint32(k) <= uint32(d) {
		goto af
	}
	ef = int32(*(*uint8)(unsafe.Add(a, uint32(v+d))))
	eg = int32(*(*uint8)(unsafe.Add(a, uint32(t)+352)))
	if ef != eg {
		g = r
		h = s
		goto a
	}
z:
	if x&16 == 0 {
		goto ag
	}
	if d == 0 {
		goto k
	}
	aH = d + -1
	if uint32(k) <= uint32(aH) {
		goto ah
	}
	el = int32(*(*uint8)(unsafe.Add(a, uint32(v+aH))))
	switch el + -10 {
	case 0:
		goto k
	default:
	case 3:
		goto ai
	}
	aI = 0
A:
	if aI == 0 {
		g = r
		h = s
		goto a
	}
ag:
	if x&32 == 0 {
		goto aj
	}
	aJ = 1
	if d == k {
		ae = aJ
		goto h
	}
	if uint32(k) <= uint32(d) {
		goto ak
	}
	bL = v + d
	eo = int32(*(*uint8)(unsafe.Add(a, uint32(bL))))
	switch eo + -10 {
	case 0:
		goto al
	default:
	case 3:
		ae = aJ
		goto h
	}
	bM = 0
am:
	if bM == 0 {
		g = r
		h = s
		goto a
	}
aj:
	if x&64 == 0 {
		goto an
	}
	if d != 0 {
		goto ao
	}
	aL = 0
ap:
	if uint32(k) <= uint32(d) {
		bN = aL
		goto aq
	}
	ev = m.G1
	ew = int32(*(*uint8)(unsafe.Add(a, uint32(v+d))))
	ex = int32(*(*uint8)(unsafe.Add(a, uint32(ev+207168+ew))))
	bN = aL ^ ex
aq:
	if bN&1 == 0 {
		g = r
		h = s
		goto a
	}
an:
	if x&128 == 0 {
		goto ar
	}
	if d != 0 {
		goto as
	}
	aN = 0
at:
	if uint32(k) <= uint32(d) {
		bO = aN
		goto au
	}
	eC = m.G1
	eD = int32(*(*uint8)(unsafe.Add(a, uint32(v+d))))
	eE = int32(*(*uint8)(unsafe.Add(a, uint32(eC+207168+eD))))
	bO = aN ^ eE
au:
	if bO&1 != 0 {
		g = r
		h = s
		goto a
	}
ar:
	if x&256 == 0 {
		goto av
	}
	eF = Fn3147(m, v, k, d)
	a = m.M
	if eF&255 == 0 {
		g = r
		h = s
		goto a
	}
av:
	if uint32(bH) < 512 {
		goto x
	}
	eG = Fn3148(m, v, k, d)
	a = m.M
	if eG&255 == 0 {
		g = r
		h = s
		goto a
	}
x:
	X = base.I32_wrap_i64(int64(uint64(aV) >> 42))
	bP = 1
	bQ = X<<(uint(bP)%32) | bP
	if uint32(l5) <= uint32(bQ) {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(l4+bQ<<2))) = d + 1
aw:
	if uint32(l5) <= uint32(R) {
		y = X
		goto c
	}
	bR = Q + 8
	aO = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	bS = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if uint32(aO) <= uint32(bS) {
		goto ax
	}
	eH = m.G1
	Fn241(m, 0, aO, bS, eH+531128)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ay:
	a9 = 0
	cI = m.G1
	cJ = m.G0
	ba = 32
	A = cJ - ba
	m.G0 = A
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = a9
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = a9
	cK = m.G2
	b7 = base.I64_extend_i32_u(cK+ba) << 32
	*(*int64)(unsafe.Add(a, uint32(A)+24)) = b7 | base.I64_extend_i32_u(A+8)
	*(*int64)(unsafe.Add(a, uint32(A)+16)) = b7 | base.I64_extend_i32_u(A+12)
	cL = m.G1
	Fn217(m, cL+1375, A+16, cI+530072)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
W:
	Fn2748(m, 12, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
az:
	*(*int32)(unsafe.Add(a, uint32(T)+8)) = a4
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = 2
	cH = 3
	*(*uint8)(unsafe.Add(a, uint32(T))) = uint8(cH)
	a8 = T
	goto X
T:
	cA = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if cA == 0 {
		goto aA
	}
	cB = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	U = cC
	goto g
U:
	a4 = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+9)))
	if cq == 1 {
		goto aB
	}
	T = m.Env.Malloc(m, int32(12))
	a = m.M
	if T != 0 {
		goto az
	}
	Fn2748(m, 12, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aB:
	a5 = a4 + 1
	cr = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if uint32(cr) <= uint32(a5) {
		U = 0
		goto g
	}
	cs = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	ct = *(*int32)(unsafe.Add(a, uint32(cs+a5<<2)))
	U = ct
	goto g
V:
	cx = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if cx == 0 {
		goto ay
	}
	cy = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	U = cz
	goto g
aA:
	a6 = 0
	cD = m.G1
	cE = m.G0
	a7 = 32
	z = cE - a7
	m.G0 = z
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = a6
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = a6
	cF = m.G2
	b6 = base.I64_extend_i32_u(cF+a7) << 32
	*(*int64)(unsafe.Add(a, uint32(z)+24)) = b6 | base.I64_extend_i32_u(z+8)
	*(*int64)(unsafe.Add(a, uint32(z)+16)) = b6 | base.I64_extend_i32_u(z+12)
	cG = m.G1
	Fn217(m, cG+1375, z+16, cD+530072)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	if g&1 != 0 {
		y = h
		goto c
	}
	goto t
Z:
	bb = 32
	if uint32(j) < uint32(bb) {
		goto aC
	}
	bc = bb
aD:
	u = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	if uint32(u) < uint32(P) {
		goto aE
	}
	ar = u
aF:
	bd = l4 + R<<2
	cN = *(*int32)(unsafe.Add(a, uint32(l1)+304))
	cO = *(*int32)(unsafe.Add(a, uint32(l1)+308))
	be = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	bf = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	N = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+24)))
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	i = P
	ab = U
	l = 0
	n = al
aG:
	if i != ar {
		goto aH
	}
	cR = m.G1
	cS = m.G0
	bg = 32
	B = cS - bg
	m.G0 = B
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = u
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = ar
	cT = m.G2
	b8 = base.I64_extend_i32_u(cT+bg) << 32
	*(*int64)(unsafe.Add(a, uint32(B)+24)) = b8 | base.I64_extend_i32_u(B+8)
	*(*int64)(unsafe.Add(a, uint32(B)+16)) = b8 | base.I64_extend_i32_u(B+12)
	cU = m.G1
	Fn217(m, cU+1375, B+16, cR+530088)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aC:
	bc = j
	goto aD
aE:
	ar = P
	goto aF
aI:
	aE = bE
	bF = be
	r = b
	s = c
	goto aa
aH:
	bh = ab << (uint(cN&31) % 32)
	o = N + i
	C = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(l1+44+C))))
	as = int32(int64(bh) + int64(cV))
	if uint32(aa) <= uint32(as) {
		goto aJ
	}
	V = i + 1
	ai = *(*int64)(unsafe.Add(a, uint32(bf+as<<3)))
	if uint32(ab) < uint32(be) {
		b = l
		c = n
		goto b
	}
	at = int32(int64(bh) + int64(cO))
	if uint32(aa) <= uint32(at) {
		goto aK
	}
	aU = *(*int64)(unsafe.Add(a, uint32(bf+at<<3)))
	p = base.I32_wrap_i64(aU)
	bi = p & 1023
	if bi == 0 {
		goto l
	}
	if p&2 != 0 {
		b = l
		c = n
		goto b
	}
	au = 0
	if base.B2i32(i == au)|base.B2i32(p&1 == au) == au {
		b = l
		c = n
		goto b
	}
	if i == 0 {
		goto B
	}
	if p&4 == 0 {
		goto B
	}
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(o+-1))))
	cX = int32(*(*uint8)(unsafe.Add(a, uint32(t)+352)))
	if cW != cX {
		b = l
		c = n
		goto b
	}
B:
	if p&8 == 0 {
		goto aL
	}
	c6 = int32(*(*uint8)(unsafe.Add(a, uint32(t)+352)))
	if C != c6 {
		b = l
		c = n
		goto b
	}
aL:
	if i == 0 {
		goto i
	}
	if p&16 == 0 {
		goto i
	}
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(o+-1))))
	switch c7 + -10 {
	case 0:
		goto i
	default:
		b = l
		c = n
	case 3:
		goto aM
	}
b:
	if ab == 0 {
		g = b
		h = c
		goto a
	}
	q = base.I32_wrap_i64(ai)
	bv = q & 1023
	if bv == 0 {
		goto m
	}
	if q&2 != 0 {
		g = b
		h = c
		goto a
	}
	ay = 0
	if base.B2i32(i == ay)|base.B2i32(q&1 == ay) == ay {
		g = b
		h = c
		goto a
	}
	if i == 0 {
		goto C
	}
	if q&4 == 0 {
		goto C
	}
	dA = int32(*(*uint8)(unsafe.Add(a, uint32(o+-1))))
	dB = int32(*(*uint8)(unsafe.Add(a, uint32(t)+352)))
	if dA != dB {
		g = b
		h = c
		goto a
	}
C:
	if q&8 == 0 {
		goto aN
	}
	dC = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	dD = int32(*(*uint8)(unsafe.Add(a, uint32(t)+352)))
	if dC != dD {
		g = b
		h = c
		goto a
	}
aN:
	if i == 0 {
		goto j
	}
	if q&16 == 0 {
		goto j
	}
	dE = int32(*(*uint8)(unsafe.Add(a, uint32(o+-1))))
	switch dE + -10 {
	case 0:
		goto j
	default:
		g = b
		h = c
		goto a
	case 3:
		goto aO
	}
l:
	W = base.I32_wrap_i64(int64(uint64(aU) >> 42))
	bo = 1
	bp = W<<(uint(bo)%32) | bo
	if uint32(l5) <= uint32(bp) {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(l4+bp<<2))) = V
aP:
	if uint32(l5) <= uint32(R) {
		goto n
	}
	if uint32(j) < uint32(w) {
		goto aQ
	}
	if Y == 0 {
		goto aR
	}
	base.MemoryCopy(m, bd, an, Y)
aR:
	aw = base.I32_wrap_i64(int64(uint64(aU) >> 10))
	if aw == 0 {
		goto n
	}
	bq = base.I32_ctz(aw)
	if uint32(j) <= uint32(bq) {
		goto n
	}
	ax = bq
	br = aw
aS:
	*(*int32)(unsafe.Add(a, uint32(bd+ax<<2))) = V
	bs = br & base.I32_rotl(int32(-2), ax)
	bt = base.I32_ctz(bs)
	if uint32(bt) < uint32(bc) {
		ax = bt
		br = bs
		goto aS
	}
n:
	if cP&1 != 0 {
		y = W
		goto c
	}
	bu = 1
	if cQ&255 == 0 {
		b = bu
		c = W
		goto b
	}
	if ai&4398046511104 == 0 {
		b = bu
		c = W
		goto b
	}
	y = W
	goto c
aK:
	c2 = m.G1
	c3 = m.G0
	bk = 32
	E = c3 - bk
	m.G0 = E
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = aa
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = at
	c4 = m.G2
	ca = base.I64_extend_i32_u(c4+bk) << 32
	*(*int64)(unsafe.Add(a, uint32(E)+24)) = ca | base.I64_extend_i32_u(E+8)
	*(*int64)(unsafe.Add(a, uint32(E)+16)) = ca | base.I64_extend_i32_u(E+12)
	c5 = m.G1
	Fn217(m, c5+1375, E+16, c2+528600)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aJ:
	cY = m.G1
	cZ = m.G0
	bj = 32
	D = cZ - bj
	m.G0 = D
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = aa
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = as
	c0 = m.G2
	b9 = base.I64_extend_i32_u(c0+bj) << 32
	*(*int64)(unsafe.Add(a, uint32(D)+24)) = b9 | base.I64_extend_i32_u(D+8)
	*(*int64)(unsafe.Add(a, uint32(D)+16)) = b9 | base.I64_extend_i32_u(D+12)
	c1 = m.G1
	Fn217(m, c1+1375, D+16, cY+530568)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	if p&32 == 0 {
		goto D
	}
	switch C + -10 {
	case 0:
		goto aT
	default:
		b = l
		c = n
		goto b
	case 3:
		goto D
	}
aM:
	if C == 10 {
		b = l
		c = n
		goto b
	}
	goto i
d:
	if p&256 == 0 {
		goto aU
	}
	dp = Fn3147(m, N, u, i)
	a = m.M
	if dp&255 == 0 {
		b = l
		c = n
		goto b
	}
aU:
	if uint32(bi) < 512 {
		goto l
	}
	dq = Fn3148(m, N, u, i)
	a = m.M
	if dq&255 == 0 {
		b = l
		c = n
		goto b
	}
	goto l
o:
	dn = m.G1
	do = int32(*(*uint8)(unsafe.Add(a, uint32(dn+207168+C))))
	if do != 0 {
		b = l
		c = n
		goto b
	}
	goto d
p:
	if p&128 == 0 {
		goto d
	}
	if i == 0 {
		goto o
	}
	dj = m.G1
	bn = dj + 207168
	dk = int32(*(*uint8)(unsafe.Add(a, uint32(o+-1))))
	dl = int32(*(*uint8)(unsafe.Add(a, uint32(bn+dk))))
	dm = int32(*(*uint8)(unsafe.Add(a, uint32(bn+C))))
	if dl != dm {
		b = l
		c = n
		goto b
	}
	goto d
E:
	av = i + -1
	if uint32(u) <= uint32(av) {
		goto aV
	}
	db = m.G1
	bl = db + 207168
	dc = int32(*(*uint8)(unsafe.Add(a, uint32(N+av))))
	dd = int32(*(*uint8)(unsafe.Add(a, uint32(bl+dc))))
	de = int32(*(*uint8)(unsafe.Add(a, uint32(bl+C))))
	if dd == de {
		b = l
		c = n
		goto b
	}
	goto p
F:
	c9 = m.G1
	da = int32(*(*uint8)(unsafe.Add(a, uint32(c9+207168+C))))
	if da == 0 {
		b = l
		c = n
		goto b
	}
	if p&128 == 0 {
		goto d
	}
	goto o
D:
	if p&64 == 0 {
		goto p
	}
	if i != 0 {
		goto E
	}
	goto F
aT:
	if i == 0 {
		goto aW
	}
	c8 = int32(*(*uint8)(unsafe.Add(a, uint32(o+-1))))
	if c8 == 13 {
		b = l
		c = n
		goto b
	}
	if p&64 == 0 {
		goto p
	}
	goto E
aW:
	if p&64 != 0 {
		goto F
	}
	if p&128 != 0 {
		goto o
	}
	goto d
aV:
	df = m.G1
	dg = m.G0
	bm = 32
	F = dg - bm
	m.G0 = F
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = u
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = av
	dh = m.G2
	cb = base.I64_extend_i32_u(dh+bm) << 32
	*(*int64)(unsafe.Add(a, uint32(F)+24)) = cb | base.I64_extend_i32_u(F+8)
	*(*int64)(unsafe.Add(a, uint32(F)+16)) = cb | base.I64_extend_i32_u(F+12)
	di = m.G1
	Fn217(m, di+1375, F+16, df+529224)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aQ:
	ac = 0
	dr = m.G1
	ad = dr + 530056
	ds = m.G0
	e = ds - 32
	m.G0 = e
	if uint32(j) < uint32(ac) {
		goto aX
	}
	if uint32(j) < uint32(w) {
		goto aY
	}
	dt = m.G2
	aj = base.I64_extend_i32_u(dt+32) << 32
	if uint32(ac) <= uint32(w) {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = ac
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = w
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = aj | base.I64_extend_i32_u(e+12)
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = aj | base.I64_extend_i32_u(e+8)
	du = m.G1
	Fn217(m, du+1206, e+16, ad)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aZ:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = j
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = aj | base.I64_extend_i32_u(e+12)
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = aj | base.I64_extend_i32_u(e+8)
	dz = m.G1
	Fn217(m, dz+1881, e+16, ad)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aY:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = j
	dx = m.G2
	cd = base.I64_extend_i32_u(dx+32) << 32
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = cd | base.I64_extend_i32_u(e+12)
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = cd | base.I64_extend_i32_u(e+8)
	dy = m.G1
	Fn217(m, dy+1881, e+16, ad)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aX:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = ac
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = j
	dv = m.G2
	cc = base.I64_extend_i32_u(dv+32) << 32
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = cc | base.I64_extend_i32_u(e+12)
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = cc | base.I64_extend_i32_u(e+8)
	dw = m.G1
	Fn217(m, dw+1824, e+16, ad)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	aC = base.I32_wrap_i64(int64(uint64(ai) >> 10))
	if aC == 0 {
		goto G
	}
	bA = base.I32_ctz(aC)
	if uint32(S) <= uint32(bA) {
		goto G
	}
	aD = bA
	bB = aC
a0:
	*(*int32)(unsafe.Add(a, uint32(an+aD<<2))) = V
	bC = bB & base.I32_rotl(int32(-2), aD)
	bD = base.I32_ctz(bC)
	if uint32(bD) < uint32(w) {
		aD = bD
		bB = bC
		goto a0
	}
G:
	bE = base.I32_wrap_i64(int64(uint64(ai) >> 43))
	if V != d {
		i = V
		ab = bE
		l = b
		n = c
		goto aG
	}
	goto aI
j:
	if q&32 == 0 {
		goto H
	}
	dG = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	switch dG + -10 {
	case 0:
		goto a1
	default:
		g = b
		h = c
		goto a
	case 3:
		goto H
	}
aO:
	dF = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if dF == 10 {
		g = b
		h = c
		goto a
	}
	goto j
e:
	if q&256 == 0 {
		goto a2
	}
	d0 = Fn3147(m, N, u, i)
	a = m.M
	if d0&255 == 0 {
		g = b
		h = c
		goto a
	}
a2:
	if uint32(bv) < 512 {
		goto m
	}
	d1 = Fn3148(m, N, u, i)
	a = m.M
	if d1&255 == 0 {
		g = b
		h = c
		goto a
	}
	goto m
q:
	dY = m.G1
	dZ = int32(*(*uint8)(unsafe.Add(a, uint32(dY+207168+aB&255))))
	if dZ != 0 {
		g = b
		h = c
		goto a
	}
	goto e
r:
	if q&128 == 0 {
		goto e
	}
	by = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if i == 0 {
		aB = by
		goto q
	}
	dU = m.G1
	bz = dU + 207168
	dV = int32(*(*uint8)(unsafe.Add(a, uint32(o+-1))))
	dW = int32(*(*uint8)(unsafe.Add(a, uint32(bz+dV))))
	dX = int32(*(*uint8)(unsafe.Add(a, uint32(bz+by))))
	if dW != dX {
		g = b
		h = c
		goto a
	}
	goto e
I:
	aA = i + -1
	if uint32(u) <= uint32(aA) {
		goto a3
	}
	dL = m.G1
	bw = dL + 207168
	dM = int32(*(*uint8)(unsafe.Add(a, uint32(N+aA))))
	dN = int32(*(*uint8)(unsafe.Add(a, uint32(bw+dM))))
	dO = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	dP = int32(*(*uint8)(unsafe.Add(a, uint32(bw+dO))))
	if dN == dP {
		g = b
		h = c
		goto a
	}
	goto r
J:
	dJ = m.G1
	dK = int32(*(*uint8)(unsafe.Add(a, uint32(dJ+207168+az&255))))
	if dK == 0 {
		g = b
		h = c
		goto a
	}
	if q&128 == 0 {
		goto e
	}
	aB = az
	goto q
H:
	if q&64 == 0 {
		goto r
	}
	if i != 0 {
		goto I
	}
	dI = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	az = dI
	goto J
a1:
	if i == 0 {
		goto a4
	}
	dH = int32(*(*uint8)(unsafe.Add(a, uint32(o+-1))))
	if dH == 13 {
		g = b
		h = c
		goto a
	}
	if q&64 == 0 {
		goto r
	}
	goto I
a4:
	if q&64 != 0 {
		az = 10
		goto J
	}
	if q&128 != 0 {
		aB = 10
		goto q
	}
	goto e
a3:
	dQ = m.G1
	dR = m.G0
	bx = 32
	G = dR - bx
	m.G0 = G
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = u
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = aA
	dS = m.G2
	ce = base.I64_extend_i32_u(dS+bx) << 32
	*(*int64)(unsafe.Add(a, uint32(G)+24)) = ce | base.I64_extend_i32_u(G+8)
	*(*int64)(unsafe.Add(a, uint32(G)+16)) = ce | base.I64_extend_i32_u(G+12)
	dT = m.G1
	Fn217(m, dT+1375, G+16, dQ+529224)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	eb = m.G1
	ec = m.G0
	bJ = 32
	I = ec - bJ
	m.G0 = I
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = bG
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = aF
	ed = m.G2
	cg = base.I64_extend_i32_u(ed+bJ) << 32
	*(*int64)(unsafe.Add(a, uint32(I)+24)) = cg | base.I64_extend_i32_u(I+8)
	*(*int64)(unsafe.Add(a, uint32(I)+16)) = cg | base.I64_extend_i32_u(I+12)
	ee = m.G1
	Fn217(m, ee+1375, I+16, eb+528600)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ae:
	d7 = m.G1
	d8 = m.G0
	bI = 32
	H = d8 - bI
	m.G0 = H
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = aG
	d9 = m.G2
	cf = base.I64_extend_i32_u(d9+bI) << 32
	*(*int64)(unsafe.Add(a, uint32(H)+24)) = cf | base.I64_extend_i32_u(H+8)
	*(*int64)(unsafe.Add(a, uint32(H)+16)) = cf | base.I64_extend_i32_u(H+12)
	ea = m.G1
	Fn217(m, ea+1375, H+16, d7+529256)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
af:
	eh = m.G1
	ei = m.G0
	bK = 32
	J = ei - bK
	m.G0 = J
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = d
	ej = m.G2
	ch = base.I64_extend_i32_u(ej+bK) << 32
	*(*int64)(unsafe.Add(a, uint32(J)+24)) = ch | base.I64_extend_i32_u(J+8)
	*(*int64)(unsafe.Add(a, uint32(J)+16)) = ch | base.I64_extend_i32_u(J+12)
	ek = m.G1
	Fn217(m, ek+1375, J+16, eh+529272)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a5:
	en = int32(*(*uint8)(unsafe.Add(a, uint32(v+d))))
	aI = base.B2i32(en != 10)
	goto A
k:
	aI = 1
	goto A
ai:
	if uint32(d) < uint32(k) {
		goto a5
	}
	goto k
ah:
	em = m.G1
	Fn234(m, aH, k, em+529208)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	bM = ae
	goto am
al:
	if d == 0 {
		ae = aJ
		goto h
	}
	eq = int32(*(*uint8)(unsafe.Add(a, uint32(bL+-1))))
	ae = base.B2i32(eq != 13)
	goto h
ak:
	ep = m.G1
	Fn234(m, d, k, ep+529192)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ao:
	aK = d + -1
	if !(uint32(k) <= uint32(aK)) {
		er = m.G1
		es = int32(*(*uint8)(unsafe.Add(a, uint32(v+aK))))
		et = int32(*(*uint8)(unsafe.Add(a, uint32(er+207168+es))))
		aL = et
		goto ap
	}
	eu = m.G1
	Fn234(m, aK, k, eu+529224)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
as:
	aM = d + -1
	if !(uint32(k) <= uint32(aM)) {
		ey = m.G1
		ez = int32(*(*uint8)(unsafe.Add(a, uint32(v+aM))))
		eA = int32(*(*uint8)(unsafe.Add(a, uint32(ey+207168+ez))))
		aN = eA
		goto at
	}
	eB = m.G1
	Fn234(m, aM, k, eB+529224)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a6:
	O = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	if uint32(j) < uint32(O) {
		goto a7
	}
	bT = 2
	bU = l4 + R<<(uint(bT)%32)
	bV = O << (uint(bT) % 32)
	if bV == 0 {
		goto a8
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	base.MemoryCopy(m, bU, eJ, bV)
a8:
	aP = base.I32_wrap_i64(int64(uint64(aV) >> 10))
	if aP == 0 {
		y = X
		goto c
	}
	bW = base.I32_ctz(aP)
	if uint32(j) <= uint32(bW) {
		y = X
		goto c
	}
	bX = 32
	if uint32(j) < uint32(bX) {
		goto a9
	}
	bY = bX
ba:
	aQ = bW
	bZ = aP
bb:
	*(*int32)(unsafe.Add(a, uint32(bU+aQ<<2))) = d + 1
	b0 = bZ & base.I32_rotl(int32(-2), aQ)
	b1 = base.I32_ctz(b0)
	if uint32(b1) < uint32(bY) {
		aQ = b1
		bZ = b0
		goto bb
	}
	y = X
	goto c
ax:
	*(*int32)(unsafe.Add(a, uint32(bR)+4)) = aO
	eI = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(bR))) = eI
	goto a6
a7:
	af = 0
	eK = m.G1
	ag = eK + 530056
	eL = m.G0
	f = eL - 32
	m.G0 = f
	if uint32(j) < uint32(af) {
		goto bc
	}
	if uint32(j) < uint32(O) {
		goto bd
	}
	eM = m.G2
	ak = base.I64_extend_i32_u(eM+32) << 32
	if uint32(af) <= uint32(O) {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = af
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = O
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = ak | base.I64_extend_i32_u(f+12)
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = ak | base.I64_extend_i32_u(f+8)
	eN = m.G1
	Fn217(m, eN+1206, f+16, ag)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a9:
	bY = j
	goto ba
be:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = O
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = j
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = ak | base.I64_extend_i32_u(f+12)
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = ak | base.I64_extend_i32_u(f+8)
	eS = m.G1
	Fn217(m, eS+1881, f+16, ag)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bd:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = O
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = j
	eQ = m.G2
	cj = base.I64_extend_i32_u(eQ+32) << 32
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = cj | base.I64_extend_i32_u(f+12)
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = cj | base.I64_extend_i32_u(f+8)
	eR = m.G1
	Fn217(m, eR+1881, f+16, ag)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bc:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = af
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = j
	eO = m.G2
	ci = base.I64_extend_i32_u(eO+32) << 32
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = ci | base.I64_extend_i32_u(f+12)
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = ci | base.I64_extend_i32_u(f+8)
	eP = m.G1
	Fn217(m, eP+1824, f+16, ag)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	ah = y << 1
	if uint32(l5) <= uint32(ah) {
		goto bf
	}
	aR = *(*int32)(unsafe.Add(a, uint32(l4+ah<<2)))
	if aR == 0 {
		goto bg
	}
	aS = ah | 1
	if uint32(l5) <= uint32(aS) {
		goto bh
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(l4+aS<<2)))
	if b2 == 0 {
		goto bi
	}
	if aR != b2 {
		goto s
	}
	aT = aR + -1
	b3 = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	if uint32(b3) <= uint32(aT) {
		goto bj
	}
	eT = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	eU = int32(*(*int8)(unsafe.Add(a, uint32(eT+aT))))
	if -65 < eU {
		goto s
	}
K:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	goto f
s:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto f
bi:
	e5 = m.G1
	e6 = m.G1
	Fn296(m, e6+76355, 43, e5+529128)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bh:
	e1 = m.G1
	e2 = m.G0
	b5 = 32
	L = e2 - b5
	m.G0 = L
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = l5
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = aS
	e3 = m.G2
	cl = base.I64_extend_i32_u(e3+b5) << 32
	*(*int64)(unsafe.Add(a, uint32(L)+24)) = cl | base.I64_extend_i32_u(L+8)
	*(*int64)(unsafe.Add(a, uint32(L)+16)) = cl | base.I64_extend_i32_u(L+12)
	e4 = m.G1
	Fn217(m, e4+1375, L+16, e1+529112)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bg:
	eZ = m.G1
	e0 = m.G1
	Fn296(m, e0+76355, 43, eZ+529096)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bf:
	eV = m.G1
	eW = m.G0
	b4 = 32
	K = eW - b4
	m.G0 = K
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = l5
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = ah
	eX = m.G2
	ck = base.I64_extend_i32_u(eX+b4) << 32
	*(*int64)(unsafe.Add(a, uint32(K)+24)) = ck | base.I64_extend_i32_u(K+8)
	*(*int64)(unsafe.Add(a, uint32(K)+16)) = ck | base.I64_extend_i32_u(K+12)
	eY = m.G1
	Fn217(m, eY+1375, K+16, eV+529080)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bj:
	if aT == b3 {
		goto s
	}
	goto K
	goto K
}
