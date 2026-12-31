//go:build !arm64 && !amd64

package p36

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/p/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/p/p35"
	"unsafe"
)

func Fn448(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var aO, b, H, aP, aQ, aR, S, aS, aT, aU, q, aV, aW, aX, aY, aZ int32
	var r, T, a0, U, d, a1, s, V, c, a2, a3, a4, I, i, t, a5 int32
	var a6, a7, W, a8, X, a9, ba, J, j, u, bb, bc, bd, Y, v, o int32
	var K, be, bf, bg, Z, bh, bi, w, bj, bk, bl, bm, bn, x, aa, bo int32
	var ab, e, bp, ac, y, h, L, bq, br, bs, ad, bt, ae, p, af, z int32
	var bu, bv, bw, bx, by, A, ag, bz, ah, f, bA, ai, aj, N, bB, bC int32
	var bD, ak, bE, k, al, am, an, bF, bG, B, C, bH, g, ao, bI, bJ int32
	var bK, bL, ap, bM, aq, bN, bO, bP, ar, O, as, at, bQ, au, bR, av int32
	var aw, bS, ax, bT, ay, bU, az, aA, D, aB, aC, bV, bW, bX, bY, aD int32
	var bZ, b0, b1, P, l, E, b2, b3, b4, aE, b5, aF, b6, b7, Q, n int32
	var F, b8, b9, ca, aG, R, aH, aI, G, aJ, cb, aK, aL, cc, cd, aM int32
	var aN int32
	var ce, cf, cg, ch, ci, cj, ck, cl, cm, cn, co, cp, cq, cr, cs, ct int64
	var cu, cv, cw, cx, cy, cz, cA, cB, cC, cD, cE, cF, cG, cH, cI, cJ int64
	var cK, cL, cM, cN, cO, cP, cQ, cR, cS, cT, cU, cV, cW int64
	aO = m.G0
	b = aO - 240
	m.G0 = b
	H = m.G1
	ce = *(*int64)(unsafe.Add(a, uint32(H)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+196)) = ce
	aP = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[1])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = b + 239
	if aP != 2 {
		goto k
	}
	S = H + 503404
l:
	aS = *(*int32)(unsafe.Add(a, uint32(S)))
	aT = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = 0
	aU = m.Env.PyObject_GetOptionalAttr(m, aT, aS, b+192)
	a = m.M
	switch aU {
	case 0:
		goto m
	case 1:
		goto n
	default:
	}
	q = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if q == 0 {
		goto o
	}
	aV = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(q)+4))
	aX = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[3])))
	if aX == 2 {
		goto p
	}
	Fn187(m, b+239)
	a = m.M
p:
	aY = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[4])))
	if aW == aZ {
		goto q
	}
	r = b + 56
	T = 0
	a0 = m.G0
	U = 48
	d = a0 - U
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = q
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(T)
	*(*uint8)(unsafe.Add(a, uint32(d)+36)) = uint8(T)
	a1 = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+47)) = uint8(a1)
	Fn3039(m, d+36, d+47)
	a = m.M
	cf = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(r)+24)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(r)+16)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(r))) = ci
	m.G0 = d + U
r:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	s = b + 56
	cj = *(*int64)(unsafe.Add(a, uint32(s)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(s)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(s)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(s)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cm
a:
	m.G0 = b + 240
	return
k:
	aQ = m.G1
	aR = Fn272(m, aQ+503400, b+192)
	a = m.M
	S = aR
	goto l
b:
	aM = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aM {
		goto a
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aN
	if aN != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto a
c:
	aD = m.G1
	bZ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(aD)+uint32(_consts[2]))))
	if b0 != 3 {
		goto s
	}
	aE = aD + 509068
t:
	b5 = *(*int32)(unsafe.Add(a, uint32(aE)))
	if bZ == b5 {
		goto u
	}
	aF = m.G1
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(aF)+uint32(_consts[2]))))
	if b6 != 3 {
		goto v
	}
	aG = aF + 509068
w:
	R = *(*int32)(unsafe.Add(a, uint32(aG)))
	aH = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < aH {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = aH + 1
x:
	aI = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aI {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aI + 1
y:
	G = m.Env.Malloc(m, int32(8))
	a = m.M
	if G == 0 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = R
	*(*int32)(unsafe.Add(a, uint32(G))) = c
	aJ = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(aJ)
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = G
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(aJ)
	cb = m.G1
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = cb + 526372
	aK = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aK {
		goto g
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aL
	if aL != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
g:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto a
A:
	Fn193(m, z)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
B:
	bY = m.G1
	Fn167(m, bY+525396)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
C:
	bX = m.G1
	Fn167(m, bX+525396)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
D:
	Fn193(m, w)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto a
E:
	bW = m.G1
	Fn225(m, b+200, bW+40522, 16)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
F:
	bV = m.G1
	Fn225(m, b+200, bV+40522, 16)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	Fn193(m, q)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	V = m.G1
	c = *(*int32)(unsafe.Add(a, uint32(b)+192))
	a2 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(V)+uint32(_consts[2]))))
	if a3 != 3 {
		goto G
	}
	W = V + 509068
H:
	a8 = *(*int32)(unsafe.Add(a, uint32(W)))
	if a2 == a8 {
		goto I
	}
	X = m.G1
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(X)+uint32(_consts[2]))))
	if a9 != 3 {
		goto J
	}
	Y = X + 509068
K:
	v = *(*int32)(unsafe.Add(a, uint32(Y)))
	o = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741824 <= o {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = o + 1
	if o == 1073741823 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = o
	if o != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
d:
	K = m.G1
	cn = *(*int64)(unsafe.Add(a, uint32(K)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+196)) = cn
	be = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = b + 239
	if be != 2 {
		goto L
	}
	Z = K + 503452
M:
	bh = *(*int32)(unsafe.Add(a, uint32(Z)))
	bi = m.Env.PyObject_HasAttrWithError(m, c, bh)
	a = m.M
	switch bi {
	case 0:
		goto c
	case 1:
		goto N
	default:
	}
	w = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if w == 0 {
		goto O
	}
	bj = m.G1
	bk = *(*int32)(unsafe.Add(a, uint32(w)+4))
	bl = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[3])))
	if bl == 2 {
		goto P
	}
	Fn187(m, b+239)
	a = m.M
P:
	bm = m.G1
	bn = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[4])))
	if bk == bn {
		goto D
	}
	x = b + 96
	aa = 0
	bo = m.G0
	ab = 48
	e = bo - ab
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = w
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+8)) = uint8(aa)
	*(*uint8)(unsafe.Add(a, uint32(e)+36)) = uint8(aa)
	bp = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+47)) = uint8(bp)
	Fn3039(m, e+36, e+47)
	a = m.M
	co = *(*int64)(unsafe.Add(a, uint32(e)+32))
	*(*int64)(unsafe.Add(a, uint32(x)+24)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(e)+24))
	*(*int64)(unsafe.Add(a, uint32(x)+16)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(x)+8)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(x))) = cr
	m.G0 = e + ab
Q:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	y = b + 96
	cs = *(*int64)(unsafe.Add(a, uint32(y)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(y)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(y)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(y)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cv
	goto b
o:
	Fn189(m, b+56)
	a = m.M
	goto r
G:
	a4 = m.G0
	I = 16
	i = a4 - I
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = 0
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = t + 509832
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = t + 67804
	a5 = m.G2
	Fn196(m, b+192, t+509028, a5+24, t+40522, I, i+4)
	a = m.M
	m.G0 = i + I
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+192))
	if a6 != 0 {
		goto F
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+196))
	W = a7
	goto H
N:
	h = m.Env.PyDict_New(m)
	a = m.M
	if h == 0 {
		goto C
	}
	L = m.G1
	cw = *(*int64)(unsafe.Add(a, uint32(L)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+196)) = cw
	bq = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = b + 239
	if bq != 2 {
		goto R
	}
	ad = L + 503420
S:
	bt = *(*int32)(unsafe.Add(a, uint32(ad)))
	ae = 0
	p = m.Env.PyLong_FromLong(m, ae)
	a = m.M
	if p == ae {
		goto B
	}
	af = m.Env.PyDict_SetItem(m, h, bt, p)
	a = m.M
	if -1 < af {
		goto h
	}
	z = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if z == 0 {
		goto T
	}
	bu = m.G1
	bv = *(*int32)(unsafe.Add(a, uint32(z)+4))
	bw = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[3])))
	if bw == 2 {
		goto U
	}
	Fn187(m, b+239)
	a = m.M
U:
	bx = m.G1
	by = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[4])))
	if bv == by {
		goto A
	}
	A = b + 200
	ag = 0
	bz = m.G0
	ah = 48
	f = bz - ah
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = z
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+8)) = uint8(ag)
	*(*uint8)(unsafe.Add(a, uint32(f)+36)) = uint8(ag)
	bA = 1
	*(*uint8)(unsafe.Add(a, uint32(f)+47)) = uint8(bA)
	Fn3039(m, f+36, f+47)
	a = m.M
	cx = *(*int64)(unsafe.Add(a, uint32(f)+32))
	*(*int64)(unsafe.Add(a, uint32(A)+24)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(f)+24))
	*(*int64)(unsafe.Add(a, uint32(A)+16)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(f)+16))
	*(*int64)(unsafe.Add(a, uint32(A)+8)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(A))) = cA
	m.G0 = f + ah
	cB = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cE
h:
	ai = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ai {
		goto i
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aj
	if aj != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
i:
	if 0 <= af {
		goto V
	}
	cF = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cI
	D = 1
e:
	*(*int32)(unsafe.Add(a, uint32(l0))) = D
	aB = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aB {
		goto b
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aC
	if aC != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto b
O:
	Fn189(m, b+96)
	a = m.M
	goto Q
I:
	ac = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ac {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ac + 1
W:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = c
	goto b
J:
	ba = m.G0
	J = 16
	j = ba - J
	m.G0 = j
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = 0
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = u + 509832
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = u + 67804
	bb = m.G2
	Fn196(m, b+192, u+509028, bb+24, u+40522, J, j+4)
	a = m.M
	m.G0 = j + J
	bc = *(*int32)(unsafe.Add(a, uint32(b)+192))
	if bc != 0 {
		goto E
	}
	bd = *(*int32)(unsafe.Add(a, uint32(b)+196))
	Y = bd
	goto K
L:
	bf = m.G1
	bg = Fn272(m, bf+503448, b+192)
	a = m.M
	Z = bg
	goto M
R:
	br = m.G1
	bs = Fn272(m, br+503416, b+192)
	a = m.M
	ad = bs
	goto S
T:
	Fn189(m, b+128)
	a = m.M
	goto h
V:
	N = m.G1
	cJ = *(*int64)(unsafe.Add(a, uint32(N)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+196)) = cJ
	bB = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[10])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = b + 239
	if bB != 2 {
		goto X
	}
	ak = N + 503436
Y:
	bE = *(*int32)(unsafe.Add(a, uint32(ak)))
	k = m.Env.PyObject_GetAttr(m, c, bE)
	a = m.M
	if k != 0 {
		goto Z
	}
	Fn286(m, b+192)
	a = m.M
	cK = *(*int64)(unsafe.Add(a, uint32(b)+192))
	if cK != 1 {
		goto aa
	}
	cL = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = cO
ab:
	cP = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cS
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
f:
	an = 1
	bF = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if bF != an {
		goto ac
	}
	cT = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cW
	D = an
	goto e
X:
	bC = m.G1
	bD = Fn272(m, bC+503432, b+192)
	a = m.M
	ak = bD
	goto Y
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k
	Fn754(m, b+8, k, h)
	a = m.M
	al = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < al {
		goto f
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = am
	if am != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	goto f
aa:
	Fn189(m, b+160)
	a = m.M
	goto ab
ac:
	bG = m.G15
	B = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if bG == B {
		goto ad
	}
	C = b + 192
	bH = m.G0
	g = bH - 48
	m.G0 = g
	ao = m.G1
	bI = *(*int32)(unsafe.Add(a, uint32(B)+4))
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(ao)+uint32(_consts[2]))))
	if bJ != 3 {
		goto ae
	}
	ap = ao + 509068
af:
	bM = *(*int32)(unsafe.Add(a, uint32(ap)))
	if bI == bM {
		goto ag
	}
	aq = m.G1
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(aq)+uint32(_consts[2]))))
	if bN != 3 {
		goto ah
	}
	ar = aq + 509068
ai:
	O = *(*int32)(unsafe.Add(a, uint32(ar)))
	as = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < as {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = as + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = O
	*(*int32)(unsafe.Add(a, uint32(C))) = B
ak:
	m.G0 = g + 48
	av = *(*int32)(unsafe.Add(a, uint32(b)+196))
	aw = *(*int32)(unsafe.Add(a, uint32(b)+192))
	if aw != 0 {
		Fn271(m, l0+8, aw, av)
		a = m.M
		D = 1
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = av
	D = 0
	goto e
ad:
	bS = m.G15
	ax = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < ax {
		goto j
	}
	bT = m.G15
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(bT))) = ay
	if ay != 0 {
		goto j
	}
	bU = m.G15
	m.Env.X_Py_Dealloc(m, bU)
	a = m.M
j:
	az = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < az {
		goto c
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aA
	if aA != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto c
al:
	au = 16
	bR = m.G1
	Fn225(m, g+au, bR+40522, au)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
am:
	at = 16
	bQ = m.G1
	Fn225(m, g+at, bQ+40522, at)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ae:
	Fn208(m, g+8)
	a = m.M
	bK = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if bK != 0 {
		goto am
	}
	bL = *(*int32)(unsafe.Add(a, uint32(g)+12))
	ap = bL
	goto af
ag:
	*(*int32)(unsafe.Add(a, uint32(C))) = 0
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = B
	goto ak
ah:
	Fn208(m, g+8)
	a = m.M
	bO = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if bO != 0 {
		goto al
	}
	bP = *(*int32)(unsafe.Add(a, uint32(g)+12))
	ar = bP
	goto ai
z:
	Fn2746(m, 8, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
an:
	cd = m.G1
	Fn225(m, b+200, cd+40522, 16)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ao:
	cc = m.G1
	Fn225(m, b+200, cc+40522, 16)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
s:
	b1 = m.G0
	P = 16
	l = b1 - P
	m.G0 = l
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = 0
	E = m.G1
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = E + 509832
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = E + 67804
	b2 = m.G2
	Fn196(m, b+192, E+509028, b2+24, E+40522, P, l+4)
	a = m.M
	m.G0 = l + P
	b3 = *(*int32)(unsafe.Add(a, uint32(b)+192))
	if b3 != 0 {
		goto ao
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(b)+196))
	aE = b4
	goto t
u:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = c
	goto a
v:
	b7 = m.G0
	Q = 16
	n = b7 - Q
	m.G0 = n
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = 0
	F = m.G1
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = F + 509832
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = F + 67804
	b8 = m.G2
	Fn196(m, b+192, F+509028, b8+24, F+40522, Q, n+4)
	a = m.M
	m.G0 = n + Q
	b9 = *(*int32)(unsafe.Add(a, uint32(b)+192))
	if b9 != 0 {
		goto an
	}
	ca = *(*int32)(unsafe.Add(a, uint32(b)+196))
	aG = ca
	goto w
}
func Fn756(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c3, b, a4, k, al, a5, C, c4, D, a6, a7, I, J, a8, am, a9 int32
	var c5, K, c6, l, an, ba, c7, bb, ao, c8, c9, da, db, dc, n, E int32
	var dd, ap, de, F, df, aq, ar, as, z, dg, bc, L, dh, bd, be, bf int32
	var di, dj, at, bg, N, dk, bh, bi, dl, bj, bk, bl, au, A, O, bm int32
	var bn, bo, G, bp, bq, av, dm, dn, do, br, bs, dp, dq, dr, g, h int32
	var H, bt, aw, bu, bv, bw, ax, bx, by, P, bz, Q, bA, bB, bC, R int32
	var ds, S, T, dt, bD, o, d, bE, bF, bG, bH, du, i, dv, U, V int32
	var bI, bJ, dw, B, bK, W, dx, p, bL, dy, bM, bN, ay, dz, dA, dB int32
	var dC, dD, az, bO, aA, dE, X, dF, q, bP, dG, bQ, bR, aB, dH, dI int32
	var dJ, dK, dL, dM, bS, aC, aD, dN, dO, Y, dP, r, bT, dQ, bU, bV int32
	var aE, dR, dS, dT, dU, dV, bW, aF, dW, dX, dY, Z, dZ, s, bX, d0 int32
	var bY, bZ, aG, d1, d2, d3, d4, d5, b0, b1, b2, d6, d7, aa, d8, c int32
	var d9, ab, b3, b4, ea, b5, ac, eb, t, b6, ec, b7, b8, aH, ed, ee int32
	var ef, eg, eh, aI, b9, ca, ei, ad, ej, u, cb, ek, cc, cd, aJ, el int32
	var em, en, eo, ep, eq, ce, aK, cf, er, es, ae, et, v, cg, eu, ch int32
	var ci, aL, ev, ew, ex, ey, ez, cj, ck, eA, eB, eC, af, eD, w, cl int32
	var eE, cm, cn, aM, eF, eG, eH, eI, eJ, co, aN, cp, cq, eK, eL, cr int32
	var j, eM, eN, cs, eO, ct, eP, eQ, eR, ag, ah, aO, cu, cv, eS, ai int32
	var eT, x, cw, eU, cx, cy, aP, eV, eW, eX, eY, eZ, aQ, cz, aR, e int32
	var f, cA, e0, e1, cB, cC, aj, cD, aS, cE, cF, cG, cH, aT, y, aU int32
	var cI, cJ, aV, cK, cL, aW, cM, cN, aX, cO, cP, cQ, ak, aY, cR, e2 int32
	var aZ, e3, cS, cT, e4, cU, e5, a0, a1, cV, e6, cW, e7, cX, a2, cY int32
	var cZ, c0, c1 int32
	var a3 float64
	var e8, e9, fa, fb, fc, fd, fe, c2 int64
	c3 = m.G0
	b = c3 - 96
	m.G0 = b
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+12)))
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if k == 0 {
		goto v
	}
	al = 1
	a5 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	C = k << 2
	c4 = *(*int32)(unsafe.Add(a, uint32(a5+C+-4)))
	a3 = base.F64_ceil(base.F64_div(base.F64_convert_i64_u(base.I64_extend_i32_u(k)<<5-base.I64_extend_i32_u(base.I32_clz(c4))), float64(3.321928094887362)))
	if base.F64_le(a3, float64(-1)) == 0 {
		goto w
	}
	I = al
	J = 0
a:
	a8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = a8
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = J
	am = m.Env.Malloc(m, C)
	a = m.M
	if am == a8 {
		goto x
	}
	if C == 0 {
		goto y
	}
	base.MemoryCopy(m, am, a5, C)
y:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = am
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = k
	if uint32(k) <= 63 {
		aa = k
		goto b
	}
	a9 = m.G1
	c5 = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c5
	e8 = *(*int64)(unsafe.Add(a, uint32(a9)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = e8
	K = b + 56
	c6 = m.G0
	l = c6 - 16
	m.G0 = l
	an = 4
	ba = *(*int32)(unsafe.Add(a, uint32(K)))
	c7 = *(*int32)(unsafe.Add(a, uint32(K)+4))
	bb = ba << 1
	if uint32(an) < uint32(bb) {
		goto z
	}
	ao = an
A:
	Fn2992(m, l+an, ba, c7, ao)
	a = m.M
	c8 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if c8 != 1 {
		goto B
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(l)+8))
	da = *(*int32)(unsafe.Add(a, uint32(l)+12))
	Fn257(m, c9, da)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	m.G0 = b + 96
	return c1
f:
	m.Env.Free(m, c0)
	a = m.M
	c1 = cZ
	goto e
b:
	if uint32(aa) < 2 {
		cp = aa
		goto g
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	c = d8
C:
	Fn3004(m, b+56, b+24, 10000)
	a = m.M
	d9 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = d9
	fd = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = fd
	ab = *(*int32)(unsafe.Add(a, uint32(b)+68))
	b3 = 10
	b4 = base.I32_div_u_s(ab, b3)
	ea = ab - b4*b3
	b5 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if c != b5 {
		aI = b5
		goto h
	}
	ac = b + 12
	eb = m.G0
	t = eb - 16
	m.G0 = t
	b6 = *(*int32)(unsafe.Add(a, uint32(ac)))
	ec = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	b7 = b6 << 1
	b8 = 8
	if uint32(b8) < uint32(b7) {
		goto D
	}
	aH = b8
E:
	Fn2748(m, t+4, b6, ec, aH)
	a = m.M
	ed = *(*int32)(unsafe.Add(a, uint32(t)+4))
	if ed != 1 {
		goto F
	}
	ee = *(*int32)(unsafe.Add(a, uint32(t)+8))
	ef = *(*int32)(unsafe.Add(a, uint32(t)+12))
	Fn257(m, ee, ef)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	A = bl
	O = n
G:
	bm = *(*int32)(unsafe.Add(a, uint32(b)+44))
	bn = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if O != A {
		goto H
	}
	bo = -4
	G = A << 2
I:
	if G == 0 {
		av = A
		goto c
	}
	bp = *(*int32)(unsafe.Add(a, uint32(bn+bo+G)))
	bq = *(*int32)(unsafe.Add(a, uint32(bm+bo+G)))
	if bp == bq {
		G = G + -4
		goto I
	}
	if uint32(bp) <= uint32(bq) {
		av = A
		goto c
	}
J:
	Fn2363(m, b+56, b+24, b+40)
	a = m.M
	do = *(*int32)(unsafe.Add(a, uint32(b)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = do
	fb = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = fb
	br = *(*int32)(unsafe.Add(a, uint32(b)+68))
	bs = *(*int32)(unsafe.Add(a, uint32(b)+72))
	dp = *(*int32)(unsafe.Add(a, uint32(b)+76))
	dq = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if dq == 0 {
		goto K
	}
	m.Env.Free(m, bn)
	a = m.M
K:
	dr = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = dr
	fc = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = fc
	if au == 0 {
		b1 = bs
		b2 = br
		goto j
	}
	g = bs
	h = dp
	H = br
	bt = 0
L:
	aw = 0
	if h == aw {
		o = aw
		d = aw
		goto d
	}
	bu = h << 2
	bv = bu
	bw = 0
M:
	ax = bv + -4
	bx = ax + g
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	P = 16
	bz = int32(uint32(by) >> (uint(P) % 32))
	Q = 10000
	bA = base.I32_div_u_s(bz|bw<<(uint(P)%32), Q)
	bB = (bz-bA*Q)<<(uint(P)%32) | by&65535
	bC = base.I32_div_u_s(bB, Q)
	*(*int32)(unsafe.Add(a, uint32(bx))) = bC | bA<<(uint(P)%32)
	R = bB - bC*Q
	if ax != 0 {
		bv = ax
		bw = R
		goto M
	}
	ds = *(*int32)(unsafe.Add(a, uint32(g+h<<2+-4)))
	if ds == 0 {
		goto N
	}
	o = R
	d = h
d:
	if uint32(int32(uint32(H)>>2)) <= uint32(d) {
		U = g
		V = H
		goto k
	}
	if uint32(H) < uint32(d) {
		goto O
	}
	if H == 0 {
		bE = g
		goto P
	}
	if d != 0 {
		goto Q
	}
	m.Env.Free(m, g)
	a = m.M
	bE = 4
P:
	U = bE
	V = 0
k:
	bI = 10
	bJ = base.I32_div_u_s(o, bI)
	dw = o - bJ*bI
	B = *(*int32)(unsafe.Add(a, uint32(b)+20))
	bK = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if B != bK {
		az = bK
		goto l
	}
	W = b + 12
	dx = m.G0
	p = dx - 16
	m.G0 = p
	bL = *(*int32)(unsafe.Add(a, uint32(W)))
	dy = *(*int32)(unsafe.Add(a, uint32(W)+4))
	bM = bL << 1
	bN = 8
	if uint32(bN) < uint32(bM) {
		goto R
	}
	ay = bN
S:
	Fn2748(m, p+4, bL, dy, ay)
	a = m.M
	dz = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if dz != 1 {
		goto T
	}
	dA = *(*int32)(unsafe.Add(a, uint32(p)+8))
	dB = *(*int32)(unsafe.Add(a, uint32(p)+12))
	Fn257(m, dA, dB)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
U:
	bk = 1
	Fn2746(m, bk, bk)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
x:
	Fn194(m, 4, C)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
V:
	Fn194(m, 1, D)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
W:
	bj = m.G1
	Fn217(m, bj+201954, 35, bj+521316)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
v:
	N = m.Env.Malloc(m, int32(1))
	a = m.M
	if N == 0 {
		goto U
	}
	dk = 48
	*(*uint8)(unsafe.Add(a, uint32(N))) = uint8(dk)
	bh = 0
	bi = 1
	dl = Fn786(m, l1, base.B2i32(a4&255 != bh), bi, bh, N, bi)
	a = m.M
	cZ = dl
	c0 = N
	goto f
w:
	if base.F64_ge(a3, float64(4.294967296e+09)) != 0 {
		I = al
		J = 0
		goto a
	}
	D = base.I32_trunc_f64_u(a3)
	if D <= -1 {
		goto W
	}
	a6 = 0
	if D == a6 {
		I = al
		J = a6
		goto a
	}
	a7 = Fn252(m, D, 1)
	a = m.M
	if a7 == 0 {
		goto V
	}
	I = a7
	J = D
	goto a
X:
	dc = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(dc))) = 10000
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 1
	e9 = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = e9
	n = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if uint32(n) < 4 {
		goto Y
	}
	E = base.I32_trunc_sat_f64_u(base.F64_sqrt(base.F64_convert_i32_u(n)))
	if E == 0 {
		goto Z
	}
	dd = base.I32_div_u_s(n, E)
	ap = int32(uint32(dd+E) >> 1)
	if uint32(E) < uint32(ap) {
		goto aa
	}
	ar = E
	as = ap
ab:
	if uint32(ar) <= uint32(as) {
		L = ar
		goto m
	}
	z = as
ac:
	if z == 0 {
		goto ad
	}
	dg = base.I32_div_u_s(n, z)
	bc = int32(uint32(dg+z) >> 1)
	if uint32(bc) < uint32(z) {
		z = bc
		goto ac
	}
	L = z
m:
	bd = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if uint32(L) <= uint32(bd) {
		bl = bd
		au = 1
		goto i
	}
	be = 1
ae:
	bf = b + 40
	Fn2994(m, b+56, bf, bf)
	a = m.M
	di = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if di == 0 {
		goto af
	}
	dj = *(*int32)(unsafe.Add(a, uint32(b)+44))
	m.Env.Free(m, dj)
	a = m.M
af:
	at = *(*int32)(unsafe.Add(a, uint32(b)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = at
	fa = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = fa
	bg = be << 1
	if uint32(L) <= uint32(at) {
		bl = at
		au = bg
		goto i
	}
	be = bg
	goto ae
z:
	ao = bb
	goto A
B:
	db = *(*int32)(unsafe.Add(a, uint32(l)+8))
	*(*int32)(unsafe.Add(a, uint32(K))) = ao
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = db
	m.G0 = l + 16
	goto X
ad:
	dh = m.G1
	Fn1272(m, dh+525132)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	F = ap
ag:
	df = base.I32_div_u_s(n, F)
	aq = int32(uint32(df+F) >> 1)
	if uint32(F) < uint32(aq) {
		F = aq
		goto ag
	}
	ar = F
	as = aq
	goto ab
Z:
	de = m.G1
	Fn1272(m, de+525132)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	L = base.B2i32(n != 0)
	goto m
c:
	dm = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if dm == 0 {
		aa = av
		goto b
	}
	m.Env.Free(m, bm)
	a = m.M
	dn = *(*int32)(unsafe.Add(a, uint32(b)+32))
	aa = dn
	goto b
H:
	if uint32(A) < uint32(O) {
		goto J
	}
	av = O
	goto c
j:
	if b2 == 0 {
		goto ah
	}
	m.Env.Free(m, b1)
	a = m.M
ah:
	d6 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	d7 = *(*int32)(unsafe.Add(a, uint32(b)+32))
	A = d6
	O = d7
	goto G
ai:
	b1 = U
	b2 = V
	goto j
N:
	S = h & 1073741823
	T = bu
aj:
	if T != 0 {
		goto ak
	}
	o = R
	d = 0
	goto d
al:
	if uint32(S) < uint32(h) {
		goto am
	}
	bD = h
an:
	o = R
	d = bD
	goto d
ak:
	dt = *(*int32)(unsafe.Add(a, uint32(g+-4+T)))
	if dt == 0 {
		S = S + -1
		T = T + -4
		goto aj
	}
	goto al
am:
	bD = S
	goto an
O:
	bH = m.G1
	du = m.G0
	i = du - 32
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = 73
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = bH + 207800
	dv = 1
	*(*uint16)(unsafe.Add(a, uint32(i)+28)) = uint16(dv)
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = bH + 530584
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = i + 12
	Fn2771(m, i+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	bF = d << 2
	bG = m.Env.Realloc(m, g, bF)
	a = m.M
	if bG != 0 {
		U = bG
		V = d
		goto k
	}
	Fn194(m, 4, bF)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	bO = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*uint8)(unsafe.Add(a, uint32(bO+B))) = uint8(dw)
	aA = B + 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aA
	dE = base.I32_rem_u_s(bJ, int32(10))
	if aA != az {
		bS = az
		aC = bO
		goto n
	}
	X = b + 12
	dF = m.G0
	q = dF - 16
	m.G0 = q
	bP = *(*int32)(unsafe.Add(a, uint32(X)))
	dG = *(*int32)(unsafe.Add(a, uint32(X)+4))
	bQ = bP << 1
	bR = 8
	if uint32(bR) < uint32(bQ) {
		goto ao
	}
	aB = bR
ap:
	Fn2748(m, q+4, bP, dG, aB)
	a = m.M
	dH = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if dH != 1 {
		goto aq
	}
	dI = *(*int32)(unsafe.Add(a, uint32(q)+8))
	dJ = *(*int32)(unsafe.Add(a, uint32(q)+12))
	Fn257(m, dI, dJ)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ar:
	dD = *(*int32)(unsafe.Add(a, uint32(b)+12))
	az = dD
	goto l
R:
	ay = bM
	goto S
T:
	dC = *(*int32)(unsafe.Add(a, uint32(p)+8))
	*(*int32)(unsafe.Add(a, uint32(W))) = ay
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = dC
	m.G0 = p + 16
	goto ar
n:
	*(*uint8)(unsafe.Add(a, uint32(aC+aA))) = uint8(dE)
	aD = B + 2
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aD
	dN = base.I32_div_u_s(o, int32(100))
	dO = base.I32_rem_u_s(dN, int32(10))
	if aD != bS {
		bW = aC
		goto o
	}
	Y = b + 12
	dP = m.G0
	r = dP - 16
	m.G0 = r
	bT = *(*int32)(unsafe.Add(a, uint32(Y)))
	dQ = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	bU = bT << 1
	bV = 8
	if uint32(bV) < uint32(bU) {
		goto as
	}
	aE = bV
at:
	Fn2748(m, r+4, bT, dQ, aE)
	a = m.M
	dR = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if dR != 1 {
		goto au
	}
	dS = *(*int32)(unsafe.Add(a, uint32(r)+8))
	dT = *(*int32)(unsafe.Add(a, uint32(r)+12))
	Fn257(m, dS, dT)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
av:
	dL = *(*int32)(unsafe.Add(a, uint32(b)+12))
	dM = *(*int32)(unsafe.Add(a, uint32(b)+16))
	bS = dL
	aC = dM
	goto n
ao:
	aB = bQ
	goto ap
aq:
	dK = *(*int32)(unsafe.Add(a, uint32(q)+8))
	*(*int32)(unsafe.Add(a, uint32(X))) = aB
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = dK
	m.G0 = q + 16
	goto av
o:
	*(*uint8)(unsafe.Add(a, uint32(bW+aD))) = uint8(dO)
	aF = B + 3
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aF
	dW = base.I32_div_u_s(o, int32(1000))
	dX = base.I32_rem_u_s(dW, int32(10))
	dY = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if aF != dY {
		goto p
	}
	Z = b + 12
	dZ = m.G0
	s = dZ - 16
	m.G0 = s
	bX = *(*int32)(unsafe.Add(a, uint32(Z)))
	d0 = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	bY = bX << 1
	bZ = 8
	if uint32(bZ) < uint32(bY) {
		goto aw
	}
	aG = bZ
ax:
	Fn2748(m, s+4, bX, d0, aG)
	a = m.M
	d1 = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if d1 != 1 {
		goto ay
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(s)+8))
	d3 = *(*int32)(unsafe.Add(a, uint32(s)+12))
	Fn257(m, d2, d3)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
az:
	dV = *(*int32)(unsafe.Add(a, uint32(b)+16))
	bW = dV
	goto o
as:
	aE = bU
	goto at
au:
	dU = *(*int32)(unsafe.Add(a, uint32(r)+8))
	*(*int32)(unsafe.Add(a, uint32(Y))) = aE
	*(*int32)(unsafe.Add(a, uint32(Y)+4)) = dU
	m.G0 = r + 16
	goto az
p:
	d5 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*uint8)(unsafe.Add(a, uint32(d5+aF))) = uint8(dX)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = B + 4
	b0 = bt + 1
	if b0 != au {
		g = U
		h = d
		H = V
		bt = b0
		goto L
	}
	goto ai
aw:
	aG = bY
	goto ax
ay:
	d4 = *(*int32)(unsafe.Add(a, uint32(s)+8))
	*(*int32)(unsafe.Add(a, uint32(Z))) = aG
	*(*int32)(unsafe.Add(a, uint32(Z)+4)) = d4
	m.G0 = s + 16
	goto p
g:
	if cp != 0 {
		goto aA
	}
	cq = 0
	eK = m.G1
	eL = m.G0
	cr = 32
	j = eL - cr
	m.G0 = j
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = cq
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = cq
	eM = m.G2
	c2 = base.I64_extend_i32_u(eM+cr) << 32
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = c2 | base.I64_extend_i32_u(j+8)
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = c2 | base.I64_extend_i32_u(j+12)
	eN = m.G1
	Fn217(m, eN+1375, j+16, eK+524956)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aB:
	cp = aN
	goto g
h:
	b9 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*uint8)(unsafe.Add(a, uint32(b9+c))) = uint8(ea)
	ca = c + 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ca
	ei = base.I32_rem_u_s(b4, int32(10))
	if ca != aI {
		ce = aI
		aK = b9
		goto q
	}
	ad = b + 12
	ej = m.G0
	u = ej - 16
	m.G0 = u
	cb = *(*int32)(unsafe.Add(a, uint32(ad)))
	ek = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	cc = cb << 1
	cd = 8
	if uint32(cd) < uint32(cc) {
		goto aC
	}
	aJ = cd
aD:
	Fn2748(m, u+4, cb, ek, aJ)
	a = m.M
	el = *(*int32)(unsafe.Add(a, uint32(u)+4))
	if el != 1 {
		goto aE
	}
	em = *(*int32)(unsafe.Add(a, uint32(u)+8))
	en = *(*int32)(unsafe.Add(a, uint32(u)+12))
	Fn257(m, em, en)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aF:
	eh = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aI = eh
	goto h
D:
	aH = b7
	goto E
F:
	eg = *(*int32)(unsafe.Add(a, uint32(t)+8))
	*(*int32)(unsafe.Add(a, uint32(ac))) = aH
	*(*int32)(unsafe.Add(a, uint32(ac)+4)) = eg
	m.G0 = t + 16
	goto aF
q:
	*(*uint8)(unsafe.Add(a, uint32(aK+c+1))) = uint8(ei)
	cf = c + 2
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cf
	er = base.I32_div_u_s(ab, int32(100))
	es = base.I32_rem_u_s(er, int32(10))
	if cf != ce {
		cj = aK
		goto r
	}
	ae = b + 12
	et = m.G0
	v = et - 16
	m.G0 = v
	cg = *(*int32)(unsafe.Add(a, uint32(ae)))
	eu = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	ch = cg << 1
	ci = 8
	if uint32(ci) < uint32(ch) {
		goto aG
	}
	aL = ci
aH:
	Fn2748(m, v+4, cg, eu, aL)
	a = m.M
	ev = *(*int32)(unsafe.Add(a, uint32(v)+4))
	if ev != 1 {
		goto aI
	}
	ew = *(*int32)(unsafe.Add(a, uint32(v)+8))
	ex = *(*int32)(unsafe.Add(a, uint32(v)+12))
	Fn257(m, ew, ex)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aJ:
	ep = *(*int32)(unsafe.Add(a, uint32(b)+12))
	eq = *(*int32)(unsafe.Add(a, uint32(b)+16))
	ce = ep
	aK = eq
	goto q
aC:
	aJ = cc
	goto aD
aE:
	eo = *(*int32)(unsafe.Add(a, uint32(u)+8))
	*(*int32)(unsafe.Add(a, uint32(ad))) = aJ
	*(*int32)(unsafe.Add(a, uint32(ad)+4)) = eo
	m.G0 = u + 16
	goto aJ
r:
	*(*uint8)(unsafe.Add(a, uint32(cj+c+2))) = uint8(es)
	ck = c + 3
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ck
	eA = base.I32_div_u_s(ab, int32(1000))
	eB = base.I32_rem_u_s(eA, int32(10))
	eC = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if ck != eC {
		goto s
	}
	af = b + 12
	eD = m.G0
	w = eD - 16
	m.G0 = w
	cl = *(*int32)(unsafe.Add(a, uint32(af)))
	eE = *(*int32)(unsafe.Add(a, uint32(af)+4))
	cm = cl << 1
	cn = 8
	if uint32(cn) < uint32(cm) {
		goto aK
	}
	aM = cn
aL:
	Fn2748(m, w+4, cl, eE, aM)
	a = m.M
	eF = *(*int32)(unsafe.Add(a, uint32(w)+4))
	if eF != 1 {
		goto aM
	}
	eG = *(*int32)(unsafe.Add(a, uint32(w)+8))
	eH = *(*int32)(unsafe.Add(a, uint32(w)+12))
	Fn257(m, eG, eH)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aN:
	ez = *(*int32)(unsafe.Add(a, uint32(b)+16))
	cj = ez
	goto r
aG:
	aL = ch
	goto aH
aI:
	ey = *(*int32)(unsafe.Add(a, uint32(v)+8))
	*(*int32)(unsafe.Add(a, uint32(ae))) = aL
	*(*int32)(unsafe.Add(a, uint32(ae)+4)) = ey
	m.G0 = v + 16
	goto aN
s:
	eJ = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*uint8)(unsafe.Add(a, uint32(eJ+c+3))) = uint8(eB)
	co = c + 4
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = co
	aN = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aN
	fe = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = fe
	if 1 < uint32(aN) {
		c = co
		goto C
	}
	goto aB
aK:
	aM = cm
	goto aL
aM:
	eI = *(*int32)(unsafe.Add(a, uint32(w)+8))
	*(*int32)(unsafe.Add(a, uint32(af))) = aM
	*(*int32)(unsafe.Add(a, uint32(af)+4)) = eI
	m.G0 = w + 16
	goto s
aA:
	cs = *(*int32)(unsafe.Add(a, uint32(b)+12))
	eO = *(*int32)(unsafe.Add(a, uint32(b)+28))
	ct = *(*int32)(unsafe.Add(a, uint32(eO)))
	if ct != 0 {
		goto aO
	}
	eP = *(*int32)(unsafe.Add(a, uint32(b)+20))
	eQ = *(*int32)(unsafe.Add(a, uint32(b)+16))
	e = eP
	f = eQ
	cA = cs
aP:
	e0 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if e0 == 0 {
		goto aQ
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	m.Env.Free(m, e1)
	a = m.M
aQ:
	cB = 0
	if e == cB {
		cX = cB
		goto aR
	}
	cC = e & 3
	if cC == 0 {
		cH = f
		goto aS
	}
	aj = f
	cD = cC
aT:
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(aj))))
	if uint32(aS) < 10 {
		goto aU
	}
	cE = aS + 87
aV:
	*(*uint8)(unsafe.Add(a, uint32(aj))) = uint8(cE)
	cF = aj + 1
	cG = cD + -1
	if cG != 0 {
		aj = cF
		cD = cG
		goto aT
	}
	cH = cF
aS:
	aT = f + e
	if uint32(e) < 4 {
		goto aW
	}
	y = cH
aX:
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if uint32(aU) < 10 {
		goto aY
	}
	cI = aU + 87
aZ:
	*(*uint8)(unsafe.Add(a, uint32(y))) = uint8(cI)
	cJ = y + 1
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(cJ))))
	if uint32(aV) < 10 {
		goto a0
	}
	cK = aV + 87
a1:
	*(*uint8)(unsafe.Add(a, uint32(cJ))) = uint8(cK)
	cL = y + 2
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(cL))))
	if uint32(aW) < 10 {
		goto a2
	}
	cM = aW + 87
a3:
	*(*uint8)(unsafe.Add(a, uint32(cL))) = uint8(cM)
	cN = y + 3
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(cN))))
	if uint32(aX) < 10 {
		goto a4
	}
	cO = aX + 87
a5:
	*(*uint8)(unsafe.Add(a, uint32(cN))) = uint8(cO)
	cP = y + 4
	if cP != aT {
		y = cP
		goto aX
	}
aW:
	cQ = int32(uint32(e) >> 1)
	switch cQ {
	case 0:
		goto t
	case 1:
		a1 = 0
		goto a6
	default:
	}
	ak = 0
	aY = e + -1
a7:
	cR = f + aY
	e2 = int32(*(*uint8)(unsafe.Add(a, uint32(cR))))
	aZ = f + ak
	e3 = int32(*(*uint8)(unsafe.Add(a, uint32(aZ))))
	*(*uint8)(unsafe.Add(a, uint32(cR))) = uint8(e3)
	*(*uint8)(unsafe.Add(a, uint32(aZ))) = uint8(e2)
	cS = -2
	cT = aT + (ak ^ cS)
	e4 = int32(*(*uint8)(unsafe.Add(a, uint32(cT))))
	cU = aZ + 1
	e5 = int32(*(*uint8)(unsafe.Add(a, uint32(cU))))
	*(*uint8)(unsafe.Add(a, uint32(cT))) = uint8(e5)
	*(*uint8)(unsafe.Add(a, uint32(cU))) = uint8(e4)
	a0 = ak + 2
	if cQ&2147483646 != a0 {
		ak = a0
		aY = aY + cS
		goto a7
	}
	if e&2 == 0 {
		goto t
	}
	a1 = a0
a6:
	cV = f + a1
	e6 = int32(*(*uint8)(unsafe.Add(a, uint32(cV))))
	cW = aT + (a1 ^ -1)
	e7 = int32(*(*uint8)(unsafe.Add(a, uint32(cW))))
	*(*uint8)(unsafe.Add(a, uint32(cV))) = uint8(e7)
	*(*uint8)(unsafe.Add(a, uint32(cW))) = uint8(e6)
t:
	cX = e
aR:
	a2 = 0
	cY = Fn786(m, l1, base.B2i32(a4&255 != a2), 1, a2, f, cX)
	a = m.M
	if cA == a2 {
		c1 = cY
		goto e
	}
	cZ = cY
	c0 = f
	goto f
aO:
	eR = *(*int32)(unsafe.Add(a, uint32(b)+20))
	ag = ct
	ah = eR
	aO = cs
a8:
	cu = 10
	cv = base.I32_div_u_s(ag, cu)
	eS = ag - cv*cu
	if ah != aO {
		aQ = aO
		goto u
	}
	ai = b + 12
	eT = m.G0
	x = eT - 16
	m.G0 = x
	cw = *(*int32)(unsafe.Add(a, uint32(ai)))
	eU = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	cx = cw << 1
	cy = 8
	if uint32(cy) < uint32(cx) {
		goto a9
	}
	aP = cy
ba:
	Fn2748(m, x+4, cw, eU, aP)
	a = m.M
	eV = *(*int32)(unsafe.Add(a, uint32(x)+4))
	if eV != 1 {
		goto bb
	}
	eW = *(*int32)(unsafe.Add(a, uint32(x)+8))
	eX = *(*int32)(unsafe.Add(a, uint32(x)+12))
	Fn257(m, eW, eX)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bc:
	e = aR
	f = cz
	cA = aQ
	goto aP
u:
	cz = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*uint8)(unsafe.Add(a, uint32(cz+ah))) = uint8(eS)
	aR = ah + 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aR
	if base.B2i32(uint32(ag) < 10) == 0 {
		ag = cv
		ah = aR
		aO = aQ
		goto a8
	}
	goto bc
bd:
	eZ = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aQ = eZ
	goto u
a9:
	aP = cx
	goto ba
bb:
	eY = *(*int32)(unsafe.Add(a, uint32(x)+8))
	*(*int32)(unsafe.Add(a, uint32(ai))) = aP
	*(*int32)(unsafe.Add(a, uint32(ai)+4)) = eY
	m.G0 = x + 16
	goto bd
aU:
	cE = aS | 48
	goto aV
aY:
	cI = aU | 48
	goto aZ
a0:
	cK = aV | 48
	goto a1
a2:
	cM = aW | 48
	goto a3
a4:
	cO = aX | 48
	goto a5
}
func Fn990(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var aX, b, T, U, l, V, q, d, aY, W, aZ, h, B, X, a0, a1 int32
	var Y, Z, a2, a3, a4, aa, ab, a5, a6, a7, a8, a9, n, C, ac, ba int32
	var bb, bc, ad, ae, bd, r, i, be, s, D, bf, bg, bh, af, bi, ag int32
	var bj, bk, ah, bl, bm, E, t, ai, aj, bn, j, F, ak, al, bo, am int32
	var an, G, H, bp, bq, br, bs, bt, I, bu, ao, ap, bv, aq, bw, bx int32
	var ar, by, bz, bA, as, J, bB, bC, bD, e, at, K, u, bE, bF, bG int32
	var bH, bI, au, bJ, av, c, bK, aw, bL, p, v, ax, ay, az, aA, aB int32
	var aC, aD, aE, L, bM, f, aF, aG, bN, w, bO, aH, aI, x, bP, aJ int32
	var aK, N, bQ, g, aL, aM, bR, bS, y, z, A, bT, k, O, aN, aO int32
	var bU, aP, aQ, P, Q, bV, bW, bX, bY, bZ, b0, aR, b1, aS, b2, b3 int32
	var R, b4, b5, b6, b7, b8, b9, ca int32
	var o, aT, aU, S, cb, cc, cd, ce, cf, cg, ch, ci, cj, ck, cl, cm int64
	var cn, co, cp, cq, cr, aV, aW, cs int64
	aX = m.G0
	b = aX - 144
	m.G0 = b
	T = *(*int32)(unsafe.Add(a, uint32(l1)))
	U = 44
	l = m.G2
	o = 32
	V = b + 96
	aT = base.I64_extend_i32_u(V)
	aU = base.I64_extend_i32_u(b + 88)
	S = base.I64_extend_i32_u(l+33) << (uint(o) % 64)
	q = b + 56
	d = b + 104
	aY = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	W = V | 4
	aZ = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	h = T
	B = T + U
q:
	if h == aY {
		goto r
	}
	X = h + 56
	*(*int32)(unsafe.Add(a, uint32(l1))) = X
	a0 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(a0))))
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	a2 = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	a3 = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(a3))))
	aa = m.Env.Malloc(m, int32(200))
	a = m.M
	if aa == 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 200
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = base.I64_extend_i32_u(l+127)<<(uint(o)%64) | base.I64_extend_i32_u(B)
	ab = m.G1
	a5 = Fn421(m, b+4, ab+517956, ab+3861, b+96)
	a = m.M
	if a5 != 0 {
		goto g
	}
	Fn998(m, b+96, h, a1)
	a = m.M
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if a6 != 1 {
		goto t
	}
	cb = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ce
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = base.I64_extend_i32_u(l+59)<<(uint(o)%64) | base.I64_extend_i32_u(b+48)
	a7 = m.G1
	Fn214(m, b+32, a7+33203, b+88)
	a = m.M
	cf = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cf
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = a8
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if a9 == 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+72))
	C = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if C == 0 {
		goto u
	}
	ac = *(*int32)(unsafe.Add(a, uint32(n)))
	if ac == 0 {
		goto v
	}
	m.T0[ac].(func(*base.Module, int32))(m, C)
	a = m.M
v:
	ba = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if ba == 0 {
		goto b
	}
	m.Env.Free(m, C)
	a = m.M
b:
	r = *(*int32)(unsafe.Add(a, uint32(h)))
	if r != -2147483588 {
		goto w
	}
	i = *(*int32)(unsafe.Add(a, uint32(h+12)))
	if i != 0 {
		goto x
	}
	D = 1
h:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = i
y:
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = S | base.I64_extend_i32_u(b+32)
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = S | base.I64_extend_i32_u(b+16)
	af = m.G1
	bi = Fn421(m, b+4, af+517956, af+402, b+96)
	a = m.M
	ag = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if bi == 0 {
		goto z
	}
	if ag == 0 {
		goto a
	}
	bj = *(*int32)(unsafe.Add(a, uint32(b)+36))
	m.Env.Free(m, bj)
	a = m.M
a:
	b6 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if b6 == 0 {
		goto g
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	m.Env.Free(m, b7)
	a = m.M
g:
	b8 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if b8 == 0 {
		goto i
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	m.Env.Free(m, b9)
	a = m.M
i:
	ca = 1
	*(*uint8)(unsafe.Add(a, uint32(aZ))) = uint8(ca)
r:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
A:
	m.G0 = b + 144
	return
B:
	if R == -1 {
		goto i
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = cs
	*(*int32)(unsafe.Add(a, uint32(l0))) = R
	goto A
c:
	bS = *(*int32)(unsafe.Add(a, uint32(b)+4))
	y = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if bS != y {
		goto j
	}
	z = b + 4
	A = 1
	bT = m.G0
	k = bT - 16
	m.G0 = k
	O = A + y
	if uint32(A) <= uint32(O) {
		goto C
	}
	aN = 0
	Fn257(m, aN, aN)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	N = m.G1
	bQ = m.G0
	g = bQ - 32
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(g))) = N + 461777
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = N + 495332
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = b + 143
	aL = m.G2
	aW = 32
	aM = 8
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = base.I64_extend_i32_u(aL+28)<<(uint(aW)%64) | base.I64_extend_i32_u(g+aM)
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = base.I64_extend_i32_u(aL+aM)<<(uint(aW)%64) | base.I64_extend_i32_u(g)
	bR = m.G1
	Fn217(m, bR+3518, g+16, N+594476)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	x = *(*int32)(unsafe.Add(a, uint32(b)+36))
	bP = *(*int32)(unsafe.Add(a, uint32(b)+32))
	switch bP + 1 {
	case 0:
		goto D
	case 1:
		goto a
	default:
	}
	m.Env.Free(m, x)
	a = m.M
	goto a
e:
	w = *(*int32)(unsafe.Add(a, uint32(b)+36))
	bO = *(*int32)(unsafe.Add(a, uint32(b)+32))
	switch bO + 1 {
	case 0:
		goto E
	case 1:
		goto c
	default:
	}
	m.Env.Free(m, w)
	a = m.M
	goto c
l:
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto e
F:
	Fn193(m, u)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
G:
	L = m.G1
	bM = m.G0
	f = bM - 32
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(f))) = L + 461777
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = L + 495332
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = b + 143
	aF = m.G2
	aV = 32
	aG = 8
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = base.I64_extend_i32_u(aF+28)<<(uint(aV)%64) | base.I64_extend_i32_u(f+aG)
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = base.I64_extend_i32_u(aF+aG)<<(uint(aV)%64) | base.I64_extend_i32_u(f)
	bN = m.G1
	Fn217(m, bN+3518, f+16, L+594476)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
H:
	Fn194(m, 1, i)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
s:
	Fn194(m, 1, 200)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
t:
	bd = *(*int32)(unsafe.Add(a, uint32(W)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bd
	cg = *(*int64)(unsafe.Add(a, uint32(W)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cg
	goto b
u:
	bb = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[13])))
	if !(0 < bc) {
		Fn224(m, n)
		a = m.M
		goto b
	}
	ad = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ad {
		goto b
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ae
	if ae != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto b
w:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = 4294967296
	bf = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bf + 517956
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = b + 48
	bg = Fn999(m, r, b+96)
	a = m.M
	if bg != 0 {
		goto G
	}
	bh = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bh
	ch = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ch
	goto y
x:
	be = *(*int32)(unsafe.Add(a, uint32(h+8)))
	s = m.Env.Malloc(m, i)
	a = m.M
	if s == 0 {
		goto H
	}
	if i == 0 {
		D = s
		goto h
	}
	base.MemoryCopy(m, s, be, i)
	D = s
	goto h
z:
	if ag == 0 {
		goto I
	}
	bk = *(*int32)(unsafe.Add(a, uint32(b)+36))
	m.Env.Free(m, bk)
	a = m.M
I:
	if r == -2147483631 {
		goto c
	}
	if a4&1 != 0 {
		goto c
	}
	ah = h + 40
	bl = *(*int32)(unsafe.Add(a, uint32(ah)))
	Fn345(m, b+32, bl)
	a = m.M
	bm = *(*int32)(unsafe.Add(a, uint32(b)+4))
	E = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if 13 < uint32(bm-E) {
		I = E
		goto m
	}
	t = b + 4
	ai = 14
	aj = 1
	bn = m.G0
	j = bn - 16
	m.G0 = j
	F = ai + E
	if uint32(ai) <= uint32(F) {
		goto J
	}
	ak = 0
	Fn257(m, ak, ak)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	bu = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ao = bu + I
	ap = m.G1
	ci = *(*int64)(unsafe.Add(a, uint32(ap)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(ao))) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(ap)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(ao)+6)) = cj
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = I + 14
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = 4294967296
	bv = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if bv == -1 {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = b + 32
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = base.I64_extend_i32_u(l+45)<<(uint(o)%64) | aU
	aq = m.G1
	bw = Fn421(m, b+48, aq+517956, aq+3861, b+96)
	a = m.M
	if bw == 0 {
		goto n
	}
	goto k
L:
	bt = *(*int32)(unsafe.Add(a, uint32(b)+12))
	I = bt
	goto m
J:
	al = *(*int32)(unsafe.Add(a, uint32(t)))
	bo = *(*int32)(unsafe.Add(a, uint32(t)+4))
	am = 8
	an = al << 1
	if uint32(F) < uint32(an) {
		goto M
	}
	G = F
N:
	if uint32(G) < uint32(am) {
		goto O
	}
	H = G
P:
	Fn259(m, j+4, al, bo, H, aj, aj)
	a = m.M
	bp = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if bp != 1 {
		goto Q
	}
	bq = *(*int32)(unsafe.Add(a, uint32(j)+8))
	br = *(*int32)(unsafe.Add(a, uint32(j)+12))
	Fn257(m, bq, br)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
M:
	G = an
	goto N
O:
	H = am
	goto P
Q:
	bs = *(*int32)(unsafe.Add(a, uint32(j)+8))
	*(*int32)(unsafe.Add(a, uint32(t))) = H
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = bs
	m.G0 = j + 16
	goto L
n:
	as = *(*int32)(unsafe.Add(a, uint32(b)+48))
	J = *(*int32)(unsafe.Add(a, uint32(b)+52))
	bB = *(*int32)(unsafe.Add(a, uint32(b)+56))
	bC = Fn425(m, b+4, J, bB)
	a = m.M
	if bC == 0 {
		goto R
	}
	if as == 0 {
		goto d
	}
	m.Env.Free(m, J)
	a = m.M
	goto d
K:
	bx = *(*int32)(unsafe.Add(a, uint32(b)+36))
	Fn423(m, b+96, bx)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = base.I64_extend_i32_u(l+46)<<(uint(o)%64) | aT
	ar = m.G1
	by = Fn421(m, b+48, ar+517956, ar+3861, b+88)
	a = m.M
	bz = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if bz < 1 {
		goto S
	}
	bA = *(*int32)(unsafe.Add(a, uint32(b)+100))
	m.Env.Free(m, bA)
	a = m.M
S:
	if by != 0 {
		goto k
	}
	goto n
R:
	if as == 0 {
		goto T
	}
	m.Env.Free(m, J)
	a = m.M
T:
	bD = *(*int32)(unsafe.Add(a, uint32(ah)))
	e = *(*int32)(unsafe.Add(a, uint32(bD)+4))
	at = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < at {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = at + 1
U:
	K = m.Env.PyType_GetQualName(m, e)
	a = m.M
	if K != 0 {
		goto V
	}
	u = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if u == 0 {
		goto W
	}
	bE = m.G1
	bF = *(*int32)(unsafe.Add(a, uint32(u)+4))
	bG = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[3])))
	if bG == 2 {
		goto X
	}
	Fn187(m, b+143)
	a = m.M
X:
	bH = m.G1
	bI = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[4])))
	if bF == bI {
		goto F
	}
	au = 0
	bJ = m.G0
	av = 48
	c = bJ - av
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = u
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(au)
	*(*uint8)(unsafe.Add(a, uint32(c)+36)) = uint8(au)
	bK = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+47)) = uint8(bK)
	Fn3039(m, c+36, c+47)
	a = m.M
	ck = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(d))) = cn
	m.G0 = c + av
Y:
	co = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(q)+24)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(q)+16)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(q))) = cr
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 1
	Fn437(m, b+48)
	a = m.M
	aD = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aD {
		goto e
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aE
	if aE == 0 {
		goto l
	}
	goto e
W:
	Fn189(m, d)
	a = m.M
	goto Y
V:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = base.I64_extend_i32_u(l+U)<<(uint(o)%64) | aU
	aw = m.G1
	bL = Fn421(m, b+4, aw+517956, aw+386, b+96)
	a = m.M
	p = *(*int32)(unsafe.Add(a, uint32(b)+88))
	v = *(*int32)(unsafe.Add(a, uint32(p)))
	if bL == 0 {
		goto Z
	}
	if 1073741823 < v {
		goto o
	}
	ax = v + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ax
	if ax != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
o:
	ay = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ay {
		goto d
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = az
	if az != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto d
Z:
	if 1073741823 < v {
		goto p
	}
	aA = v + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aA
	if aA != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
p:
	aB = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aB {
		goto e
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aC
	if aC != 0 {
		goto e
	}
	goto l
E:
	aH = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aH {
		goto c
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aI
	if aI != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	goto c
D:
	aJ = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aJ {
		goto a
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aK
	if aK != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	goto a
j:
	bZ = *(*int32)(unsafe.Add(a, uint32(b)+8))
	b0 = 93
	*(*uint8)(unsafe.Add(a, uint32(bZ+y))) = uint8(b0)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = y + 1
	if Z == 0 {
		goto f
	}
	if r == -2147483588 {
		goto f
	}
	Fn1000(m, b+96, h, Z, a2)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = S | aT
	aR = m.G1
	b1 = Fn421(m, b+4, aR+517956, aR+1061, b+48)
	a = m.M
	aS = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if b1 == 0 {
		goto aa
	}
	if aS == 0 {
		goto a
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(b)+100))
	m.Env.Free(m, b2)
	a = m.M
	goto a
C:
	aO = *(*int32)(unsafe.Add(a, uint32(z)))
	bU = *(*int32)(unsafe.Add(a, uint32(z)+4))
	aP = 8
	aQ = aO << 1
	if uint32(O) < uint32(aQ) {
		goto ab
	}
	P = O
ac:
	if uint32(P) < uint32(aP) {
		goto ad
	}
	Q = P
ae:
	Fn259(m, k+4, aO, bU, Q, A, A)
	a = m.M
	bV = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if bV != 1 {
		goto af
	}
	bW = *(*int32)(unsafe.Add(a, uint32(k)+8))
	bX = *(*int32)(unsafe.Add(a, uint32(k)+12))
	Fn257(m, bW, bX)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	P = aQ
	goto ac
ad:
	Q = aP
	goto ae
af:
	bY = *(*int32)(unsafe.Add(a, uint32(k)+8))
	*(*int32)(unsafe.Add(a, uint32(z))) = Q
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = bY
	m.G0 = k + 16
	goto j
f:
	cs = *(*int64)(unsafe.Add(a, uint32(b)+8))
	R = *(*int32)(unsafe.Add(a, uint32(b)+4))
	b4 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if b4 == 0 {
		goto ag
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	m.Env.Free(m, b5)
	a = m.M
ag:
	if R == -2 {
		h = X
		B = B + 56
		goto q
	}
	goto B
aa:
	if aS == 0 {
		goto f
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(b)+100))
	m.Env.Free(m, b3)
	a = m.M
	goto f
}
func Fn1007(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var aQ, b, q, r, n, N, B, aR, aS, s, h, i, O, f, l, aT int32
	var C, aU, aV, c, P, e, Q, aW, aX, aY, R, aZ, S, t, a0, T int32
	var U, a1, D, V, W, a2, a3, a4, p, a5, a6, a7, u, a8, a9, ba int32
	var bb, bc, X, bd, be, bf, Y, bg, Z, E, bh, aa, bi, bj, bk, ab int32
	var ac, ad, ae, bl, af, d, bm, bn, o, F, ag, bo, bp, bq, ah, ai int32
	var aj, br, bs, ak, bt, bu, bv, bw, al, bx, am, by, bz, bA, an, ao int32
	var ap, bB, bC, bD, bE, bF, aq, bG, ar, as, bH, bI, bJ, at, bK, au int32
	var av, aw, ax, bL, j, bM, G, bN, g, ay, az, bO, H, I, J, K int32
	var v, w, x, aA, aB, aC, aD, bP, aE, bQ, aF, bR, k, bS, aG, aH int32
	var aI, aJ, L, aK, aL, y, z, A int32
	var aM, aN, aO, bT, bU, bV, bW, bX, bY, bZ, b0, b1, b2, b3, b4, b5 int64
	var b6, b7, b8, b9, ca, cb, cc, aP int64
	aQ = m.G0
	b = aQ - 144
	m.G0 = b
	if l2 != 0 {
		goto p
	}
	r = 1
g:
	if l3 != 0 {
		goto q
	}
	y = l2
	z = r
	A = l2
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = A
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
h:
	m.G0 = b + 144
	return
a:
	aG = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aG {
		goto i
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aH
	if aH != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
i:
	aI = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aI {
		goto j
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aJ
	if aJ != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
j:
	L = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aK = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < aK {
		goto k
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = aL
	if aL != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
k:
	if i == 0 {
		goto h
	}
	m.Env.Free(m, f)
	a = m.M
	goto h
r:
	Fn194(m, 1, l2)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	q = m.Env.Malloc(m, l2)
	a = m.M
	if q == 0 {
		goto r
	}
	if l2 == 0 {
		r = q
		goto g
	}
	base.MemoryCopy(m, q, l1, l2)
	r = q
	goto g
q:
	n = *(*int32)(unsafe.Add(a, uint32(l3)))
	N = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741824 <= N {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = N + 1
s:
	B = *(*int32)(unsafe.Add(a, uint32(n)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = n
	aR = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if B != aR {
		goto l
	}
	aS = m.G2
	aM = base.I64_extend_i32_u(aS+8) << 32
	aN = aM | base.I64_extend_i32_u(b+24)
	s = b + 56
	h = b + 104
	i = l2
	O = n
	f = r
	l = l2
t:
	aT = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if aT == -1 {
		goto u
	}
	C = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = C
	aU = m.Env.PyDict_Next(m, O, b+12, b+48, b+96)
	a = m.M
	if aU == C {
		goto v
	}
	aV = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aV + -1
	c = *(*int32)(unsafe.Add(a, uint32(b)+48))
	P = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < P {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = P + 1
w:
	e = *(*int32)(unsafe.Add(a, uint32(b)+96))
	Q = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Q {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = Q + 1
x:
	aW = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(aW)+87)))
	if aX&16 != 0 {
		goto y
	}
	aY = m.G6
	R = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < R {
		goto z
	}
	aZ = m.G6
	*(*int32)(unsafe.Add(a, uint32(aZ))) = R + 1
z:
	S = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < S {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = S + 1
A:
	t = m.Env.Malloc(m, int32(8))
	a = m.M
	if t == 0 {
		goto B
	}
	a0 = m.G6
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = a0
	*(*int32)(unsafe.Add(a, uint32(t))) = c
	T = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(T)
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = t
	U = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = U
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(T)
	*(*int32)(unsafe.Add(a, uint32(l0))) = U
	a1 = m.G1
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = a1 + 526372
	goto a
l:
	aF = m.G1
	bR = m.G0
	k = bR - 32
	m.G0 = k
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = 81
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = aF + 50068
	bS = 1
	*(*uint16)(unsafe.Add(a, uint32(k)+28)) = uint16(bS)
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = aF + 495428
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = k + 12
	Fn2771(m, k+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
C:
	goto l
c:
	aA = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aA {
		goto m
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aB
	if aB != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
m:
	aC = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aC {
		goto n
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aD
	if aD != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
n:
	bP = *(*int32)(unsafe.Add(a, uint32(b)+16))
	aE = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bQ = *(*int32)(unsafe.Add(a, uint32(aE)+8))
	if bP == bQ {
		i = v
		O = aE
		f = w
		l = x
		goto t
	}
	goto C
e:
	m.Env.Free(m, K)
	a = m.M
	v = H
	w = I
	x = J
	goto c
D:
	G = m.G1
	bN = m.G0
	g = bN - 32
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(g))) = G + 461777
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = G + 495332
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = b + 143
	ay = m.G2
	aP = 32
	az = 8
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = base.I64_extend_i32_u(ay+28)<<(uint(aP)%64) | base.I64_extend_i32_u(g+az)
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = base.I64_extend_i32_u(ay+az)<<(uint(aP)%64) | base.I64_extend_i32_u(g)
	bO = m.G1
	Fn217(m, bO+3518, g+16, G+594476)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
B:
	Fn2746(m, 8, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
u:
	ax = m.G1
	bL = m.G0
	j = bL - 32
	m.G0 = j
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = 81
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = ax + 50028
	bM = 1
	*(*uint16)(unsafe.Add(a, uint32(j)+28)) = uint16(bM)
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = ax + 495412
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = j + 12
	Fn2771(m, j+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
y:
	a2 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(a2)+87)))
	if a3&16 != 0 {
		goto E
	}
	a4 = m.G6
	p = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < p {
		goto f
	}
	a5 = m.G6
	*(*int32)(unsafe.Add(a, uint32(a5))) = p + 1
	if p == 1073741823 {
		goto f
	}
	a6 = m.G6
	*(*int32)(unsafe.Add(a, uint32(a6))) = p
	if p != 0 {
		goto f
	}
	a7 = m.G6
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
f:
	aO = m.Env.PyLong_AsLongLong(m, e)
	a = m.M
	if aO != -1 {
		goto o
	}
	u = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if u == 0 {
		goto o
	}
	a8 = m.G1
	a9 = *(*int32)(unsafe.Add(a, uint32(u)+4))
	ba = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[3])))
	if ba == 2 {
		goto F
	}
	Fn187(m, b+143)
	a = m.M
F:
	bb = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[4])))
	if a9 != bc {
		goto G
	}
	Fn193(m, u)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
v:
	D = *(*int32)(unsafe.Add(a, uint32(b)+8))
	V = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < V {
		y = i
		z = f
		A = l
		goto d
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = W
	if W != 0 {
		y = i
		z = f
		A = l
		goto d
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	y = i
	z = f
	A = l
	goto d
H:
	bD = *(*int32)(unsafe.Add(a, uint32(b)+92))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bD
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aM | base.I64_extend_i32_u(b+36)
	bE = m.G1
	Fn214(m, b+48, bE+3863, b+96)
	a = m.M
	bF = *(*int32)(unsafe.Add(a, uint32(b)+48))
	aq = *(*int32)(unsafe.Add(a, uint32(b)+52))
	bG = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = 4294967296
	ar = m.Env.PyObject_Str(m, e)
	a = m.M
	if ar != 0 {
		goto I
	}
	Fn239(m, h)
	a = m.M
	b9 = *(*int64)(unsafe.Add(a, uint32(h)+24))
	*(*int64)(unsafe.Add(a, uint32(s)+24)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(h)+16))
	*(*int64)(unsafe.Add(a, uint32(s)+16)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(s))) = cc
	as = 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = as
	bH = m.G1
	bI = Fn422(m, e, b+48, b+36, bH+517956)
	a = m.M
	if bI != 0 {
		goto D
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+36))
	at = *(*int32)(unsafe.Add(a, uint32(b)+40))
	bK = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Fn1011(m, b+24, f, l, aq, bG, at, bK)
	a = m.M
	if i == 0 {
		goto K
	}
	m.Env.Free(m, f)
	a = m.M
K:
	au = *(*int32)(unsafe.Add(a, uint32(b)+32))
	av = *(*int32)(unsafe.Add(a, uint32(b)+28))
	aw = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if bJ == 0 {
		goto L
	}
	m.Env.Free(m, at)
	a = m.M
L:
	if bF != 0 {
		H = aw
		I = av
		J = au
		K = aq
		goto e
	}
	v = aw
	w = av
	x = au
	goto c
o:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	ak = m.Env.PyUnicode_AsUTF8AndSize(m, c, b+92)
	a = m.M
	if ak != 0 {
		goto M
	}
	Fn239(m, b+104)
	a = m.M
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+108))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+116))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+124))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = b8
	bt = *(*int32)(unsafe.Add(a, uint32(b)+132))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = bt
	bu = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = bu
	goto a
G:
	ae = 0
	bl = m.G0
	af = 48
	d = bl - af
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = u
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(ae)
	*(*uint8)(unsafe.Add(a, uint32(d)+36)) = uint8(ae)
	bm = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+47)) = uint8(bm)
	Fn3039(m, d+36, d+47)
	a = m.M
	bZ = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(h))) = b2
	m.G0 = d + af
	bn = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if bn == 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+128))
	F = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if F == 0 {
		goto N
	}
	ag = *(*int32)(unsafe.Add(a, uint32(o)))
	if ag == 0 {
		goto O
	}
	m.T0[ag].(func(*base.Module, int32))(m, F)
	a = m.M
O:
	bo = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if bo == 0 {
		goto b
	}
	m.Env.Free(m, F)
	a = m.M
b:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	aj = m.Env.PyUnicode_AsUTF8AndSize(m, c, b+92)
	a = m.M
	if aj != 0 {
		goto H
	}
	Fn239(m, b+104)
	a = m.M
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+108))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+116))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+124))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = b5
	br = *(*int32)(unsafe.Add(a, uint32(b)+132))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = br
	bs = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = bs
	goto a
E:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	X = m.Env.PyUnicode_AsUTF8AndSize(m, c, b+92)
	a = m.M
	if X == 0 {
		Fn239(m, b+104)
		a = m.M
		bT = *(*int64)(unsafe.Add(a, uint32(b)+108))
		*(*int64)(unsafe.Add(a, uint32(l0)+12)) = bT
		bU = *(*int64)(unsafe.Add(a, uint32(b)+116))
		*(*int64)(unsafe.Add(a, uint32(l0)+20)) = bU
		bV = *(*int64)(unsafe.Add(a, uint32(b)+124))
		*(*int64)(unsafe.Add(a, uint32(l0)+28)) = bV
		bd = *(*int32)(unsafe.Add(a, uint32(b)+132))
		*(*int32)(unsafe.Add(a, uint32(l0)+36)) = bd
		be = *(*int32)(unsafe.Add(a, uint32(b)+104))
		*(*int32)(unsafe.Add(a, uint32(l0))) = 1
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = be
		goto a
	}
	bf = *(*int32)(unsafe.Add(a, uint32(b)+92))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bf
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aN
	Y = b + 48
	bg = m.G1
	Fn214(m, Y, bg+3863, b+96)
	a = m.M
	Z = *(*int32)(unsafe.Add(a, uint32(b)+48))
	E = *(*int32)(unsafe.Add(a, uint32(b)+52))
	bh = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	aa = m.Env.PyUnicode_AsUTF8AndSize(m, e, Y)
	a = m.M
	if aa != 0 {
		goto P
	}
	Fn239(m, b+104)
	a = m.M
	bW = *(*int64)(unsafe.Add(a, uint32(b)+108))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(b)+116))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+124))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = bY
	bi = *(*int32)(unsafe.Add(a, uint32(b)+132))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = bi
	bj = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = bj
	if Z == 0 {
		goto a
	}
	m.Env.Free(m, E)
	a = m.M
	goto a
P:
	bk = *(*int32)(unsafe.Add(a, uint32(b)+48))
	Fn1011(m, b+36, f, l, E, bh, aa, bk)
	a = m.M
	if i == 0 {
		goto Q
	}
	m.Env.Free(m, f)
	a = m.M
Q:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+44))
	ac = *(*int32)(unsafe.Add(a, uint32(b)+40))
	ad = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if Z == 0 {
		v = ad
		w = ac
		x = ab
		goto c
	}
	H = ad
	I = ac
	J = ab
	K = E
	goto e
N:
	bp = m.G1
	bq = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[13])))
	if !(0 < bq) {
		Fn224(m, o)
		a = m.M
		goto b
	}
	ah = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ah {
		goto b
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ai
	if ai != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto b
M:
	bv = *(*int32)(unsafe.Add(a, uint32(b)+92))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bv
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aN
	bw = m.G1
	al = b + 96
	Fn214(m, b+48, bw+3863, al)
	a = m.M
	bx = *(*int32)(unsafe.Add(a, uint32(b)+48))
	am = *(*int32)(unsafe.Add(a, uint32(b)+52))
	by = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn796(m, al, aO)
	a = m.M
	bz = *(*int32)(unsafe.Add(a, uint32(b)+100))
	bA = *(*int32)(unsafe.Add(a, uint32(b)+104))
	Fn1011(m, b+36, f, l, am, by, bz, bA)
	a = m.M
	if i == 0 {
		goto R
	}
	m.Env.Free(m, f)
	a = m.M
R:
	an = *(*int32)(unsafe.Add(a, uint32(b)+44))
	ao = *(*int32)(unsafe.Add(a, uint32(b)+40))
	ap = *(*int32)(unsafe.Add(a, uint32(b)+36))
	bB = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if bB == 0 {
		goto S
	}
	bC = *(*int32)(unsafe.Add(a, uint32(b)+100))
	m.Env.Free(m, bC)
	a = m.M
S:
	if bx != 0 {
		H = ap
		I = ao
		J = an
		K = am
		goto e
	}
	v = ap
	w = ao
	x = an
	goto c
I:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ar
	as = 0
	goto J
}
func Fn1252(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d int64
	switch l1 {
	case 0:
		*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
		*(*int64)(unsafe.Add(a, uint32(l0))) = 2147483648
		return
	case 1:
		*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
		*(*int64)(unsafe.Add(a, uint32(l0))) = 2147483649
		return
	case 2:
		*(*int64)(unsafe.Add(a, uint32(l0))) = 2147483650
		return
	case 3:
		*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
		*(*int64)(unsafe.Add(a, uint32(l0))) = 2147483651
		return
	case 4:
		*(*int64)(unsafe.Add(a, uint32(l0))) = 2147483652
		return
	case 5:
		*(*int64)(unsafe.Add(a, uint32(l0))) = 2147483653
		return
	case 6:
		*(*int64)(unsafe.Add(a, uint32(l0))) = 2147483654
		return
	case 7:
		*(*int64)(unsafe.Add(a, uint32(l0))) = 2147483655
		return
	case 8:
		*(*int64)(unsafe.Add(a, uint32(l0))) = 2147483656
		return
	case 9:
		*(*int64)(unsafe.Add(a, uint32(l0))) = 2147483657
		return
	case 10:
		*(*int64)(unsafe.Add(a, uint32(l0))) = 2147483658
		return
	case 11:
		*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
		*(*int64)(unsafe.Add(a, uint32(l0))) = 2147483659
		return
	case 12:
		*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
		*(*int64)(unsafe.Add(a, uint32(l0))) = 2147483660
		return
	case 13:
		*(*int64)(unsafe.Add(a, uint32(l0))) = 2147483661
		return
	case 14:
		*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
		*(*int64)(unsafe.Add(a, uint32(l0))) = 2147483662
		return
	case 15:
		*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
		*(*int64)(unsafe.Add(a, uint32(l0))) = 2147483663
		return
	case 16:
		*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
		*(*int64)(unsafe.Add(a, uint32(l0))) = 2147483664
		return
	case 17:
		*(*int64)(unsafe.Add(a, uint32(l0))) = 2147483665
		return
	case 18:
		*(*int64)(unsafe.Add(a, uint32(l0))) = 2147483666
		return
	case 19:
		*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = -2147483648
		*(*int32)(unsafe.Add(a, uint32(l0))) = -2147483629
		return
	case 20:
		*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = -2147483648
		*(*int32)(unsafe.Add(a, uint32(l0))) = -2147483628
		return
	case 21:
		*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = -2147483648
		*(*int32)(unsafe.Add(a, uint32(l0))) = -2147483627
		return
	case 22:
		*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = -2147483648
		*(*int32)(unsafe.Add(a, uint32(l0))) = -2147483626
		return
	case 23:
		*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = -2147483648
		*(*int32)(unsafe.Add(a, uint32(l0))) = -2147483625
		return
	case 24:
		*(*int64)(unsafe.Add(a, uint32(l0))) = 2147483672
		return
	case 25:
		b = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+12)) = b
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 1
		*(*int64)(unsafe.Add(a, uint32(l0))) = 2147483673
		*(*int64)(unsafe.Add(a, uint32(l0)+20)) = b
		return
	case 26:
		*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+20)) = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+12)) = 4294967296
		*(*int64)(unsafe.Add(a, uint32(l0))) = 2147483674
		return
	case 27:
		*(*int64)(unsafe.Add(a, uint32(l0))) = 2147483675
		return
	case 28:
		*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
		*(*int64)(unsafe.Add(a, uint32(l0))) = 2147483676
		return
	case 29:
		*(*int64)(unsafe.Add(a, uint32(l0))) = 2147483677
		return
	case 30:
		*(*int64)(unsafe.Add(a, uint32(l0))) = 2147483678
		return
	case 31:
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
		*(*int64)(unsafe.Add(a, uint32(l0))) = 2147483679
		return
	case 32:
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
		*(*int64)(unsafe.Add(a, uint32(l0))) = 2147483680
		return
	case 33:
		*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
		*(*int64)(unsafe.Add(a, uint32(l0))) = 2147483681
		return
	case 34:
		*(*int64)(unsafe.Add(a, uint32(l0))) = 2147483682
		return
	case 35:
		*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
		*(*int64)(unsafe.Add(a, uint32(l0))) = 2147483683
		return
	case 36:
		*(*int64)(unsafe.Add(a, uint32(l0))) = 2147483684
		return
	case 37:
		*(*int64)(unsafe.Add(a, uint32(l0))) = 2147483685
		return
	case 38:
		*(*int64)(unsafe.Add(a, uint32(l0))) = 2147483686
		return
	case 39:
		*(*int64)(unsafe.Add(a, uint32(l0))) = 2147483687
		return
	case 40:
		*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
		*(*int64)(unsafe.Add(a, uint32(l0))) = 2147483688
		return
	case 41:
		*(*int64)(unsafe.Add(a, uint32(l0))) = 2147483689
		return
	case 42:
		*(*int64)(unsafe.Add(a, uint32(l0))) = 2147483690
		return
	case 43:
		*(*int64)(unsafe.Add(a, uint32(l0))) = 2147483691
		return
	case 44:
		*(*int64)(unsafe.Add(a, uint32(l0))) = 2147483692
		return
	case 45:
		*(*int64)(unsafe.Add(a, uint32(l0))) = 2147483693
		return
	case 46:
		*(*int64)(unsafe.Add(a, uint32(l0))) = 2147483694
		return
	case 47:
		*(*int64)(unsafe.Add(a, uint32(l0))) = 2147483695
		return
	case 48:
		*(*int64)(unsafe.Add(a, uint32(l0))) = 2147483696
		return
	case 49:
		*(*int64)(unsafe.Add(a, uint32(l0))) = 2147483697
		return
	case 50:
		*(*int64)(unsafe.Add(a, uint32(l0))) = 2147483698
		return
	case 51:
		*(*int64)(unsafe.Add(a, uint32(l0))) = 2147483699
		return
	case 52:
		*(*int64)(unsafe.Add(a, uint32(l0))) = 2147483700
		return
	case 53:
		*(*int64)(unsafe.Add(a, uint32(l0))) = 2147483701
		return
	case 54:
		*(*int64)(unsafe.Add(a, uint32(l0))) = 2147483702
		return
	case 55:
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
		*(*int64)(unsafe.Add(a, uint32(l0))) = 2147483703
		return
	case 56:
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
		*(*int64)(unsafe.Add(a, uint32(l0))) = 2147483704
		return
	case 57:
		*(*int64)(unsafe.Add(a, uint32(l0)+24)) = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 4294967296
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
		*(*int64)(unsafe.Add(a, uint32(l0))) = 2147483705
		return
	case 58:
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
		*(*int64)(unsafe.Add(a, uint32(l0))) = 2147483706
		return
	case 59:
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
		*(*int64)(unsafe.Add(a, uint32(l0))) = 2147483707
		return
	case 60:
		*(*int64)(unsafe.Add(a, uint32(l0)+24)) = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 4294967296
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
		*(*int64)(unsafe.Add(a, uint32(l0))) = 2147483708
		return
	case 61:
		*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
		*(*int64)(unsafe.Add(a, uint32(l0))) = 2147483709
		return
	case 62:
		*(*int64)(unsafe.Add(a, uint32(l0))) = 2147483710
		return
	case 63:
		*(*int64)(unsafe.Add(a, uint32(l0))) = 2147483711
		return
	case 64:
		*(*int64)(unsafe.Add(a, uint32(l0))) = 2147483712
		return
	case 65:
		*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
		*(*int64)(unsafe.Add(a, uint32(l0))) = 2147483713
		return
	case 66:
		*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
		*(*int64)(unsafe.Add(a, uint32(l0))) = 2147483714
		return
	case 67:
		*(*int64)(unsafe.Add(a, uint32(l0))) = 2147483715
		return
	case 68:
		*(*int64)(unsafe.Add(a, uint32(l0))) = 2147483716
		return
	case 69:
		*(*int64)(unsafe.Add(a, uint32(l0))) = 2147483717
		return
	case 70:
		*(*int64)(unsafe.Add(a, uint32(l0))) = 2147483718
		return
	case 71:
		*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
		*(*int64)(unsafe.Add(a, uint32(l0))) = 2147483719
		return
	case 72:
		*(*int64)(unsafe.Add(a, uint32(l0))) = 2147483720
		return
	case 73:
		*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
		*(*int64)(unsafe.Add(a, uint32(l0))) = 2147483721
		return
	case 74:
		*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
		*(*int64)(unsafe.Add(a, uint32(l0))) = 2147483722
		return
	case 75:
		*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
		*(*int64)(unsafe.Add(a, uint32(l0))) = 2147483723
		return
	case 76:
		*(*int64)(unsafe.Add(a, uint32(l0))) = 2147483724
		return
	case 77:
		*(*int64)(unsafe.Add(a, uint32(l0))) = 2147483725
		return
	case 78:
		*(*int64)(unsafe.Add(a, uint32(l0))) = 2147483726
		return
	case 79:
		*(*int64)(unsafe.Add(a, uint32(l0))) = 2147483727
		return
	case 80:
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 0
		*(*int64)(unsafe.Add(a, uint32(l0))) = 2147483728
		return
	case 81:
		*(*int64)(unsafe.Add(a, uint32(l0))) = 2147483729
		return
	case 82:
		*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
		*(*int64)(unsafe.Add(a, uint32(l0))) = 2147483730
		return
	case 83:
		*(*int64)(unsafe.Add(a, uint32(l0))) = 2147483731
		return
	case 84:
		*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
		*(*int64)(unsafe.Add(a, uint32(l0))) = 2147483732
		return
	case 85:
		*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
		*(*int64)(unsafe.Add(a, uint32(l0))) = 2147483733
		return
	case 86:
		*(*int64)(unsafe.Add(a, uint32(l0))) = 2147483734
		return
	case 87:
		c = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+32)) = c
		d = 4294967296
		*(*int64)(unsafe.Add(a, uint32(l0)+24)) = d
		*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 1
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c
		*(*int64)(unsafe.Add(a, uint32(l0))) = d
		return
	case 88:
		*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
		*(*int64)(unsafe.Add(a, uint32(l0))) = 2147483736
		return
	case 89:
		*(*int64)(unsafe.Add(a, uint32(l0))) = 2147483737
		return
	case 90:
		*(*int64)(unsafe.Add(a, uint32(l0))) = 2147483738
		return
	case 91:
		*(*int64)(unsafe.Add(a, uint32(l0))) = 2147483739
		return
	case 92:
		*(*int64)(unsafe.Add(a, uint32(l0))) = 2147483740
		return
	case 93:
		*(*int64)(unsafe.Add(a, uint32(l0))) = 2147483741
		return
	case 94:
		*(*int64)(unsafe.Add(a, uint32(l0))) = 2147483742
		return
	case 95:
		*(*int64)(unsafe.Add(a, uint32(l0))) = 2147483743
		return
	case 96:
		*(*int64)(unsafe.Add(a, uint32(l0))) = 2147483744
		return
	case 97:
		*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
		*(*int64)(unsafe.Add(a, uint32(l0))) = 2147483745
		return
	case 98:
		*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
		*(*int64)(unsafe.Add(a, uint32(l0))) = 2147483746
		return
	case 99:
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
		*(*int64)(unsafe.Add(a, uint32(l0))) = 2147483747
		return
	case 100:
		*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
		*(*int64)(unsafe.Add(a, uint32(l0))) = 2147483748
		return
	case 101:
		*(*int64)(unsafe.Add(a, uint32(l0))) = 2147483749
		return
	case 102:
		*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
		*(*int64)(unsafe.Add(a, uint32(l0))) = 2147483750
		return
	case 103:
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
		*(*int64)(unsafe.Add(a, uint32(l0))) = 2147483751
		return
	case 104:
		*(*int64)(unsafe.Add(a, uint32(l0))) = 2147483752
		return
	case 105:
		*(*int64)(unsafe.Add(a, uint32(l0))) = 2147483753
		return
	case 106:
		*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 0
		*(*int32)(unsafe.Add(a, uint32(l0))) = -2147483542
		return
	case 107:
		*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 0
		*(*int32)(unsafe.Add(a, uint32(l0))) = -2147483541
		return
	case 108:
		*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 0
		*(*int32)(unsafe.Add(a, uint32(l0))) = -2147483540
		return
	case 109:
		*(*int64)(unsafe.Add(a, uint32(l0))) = 2147483757
		return
	case 110:
		*(*int64)(unsafe.Add(a, uint32(l0))) = 2147483758
		return
	case 111:
		*(*int64)(unsafe.Add(a, uint32(l0))) = 2147483759
		return
	case 112:
		*(*int64)(unsafe.Add(a, uint32(l0))) = 2147483760
		return
	default:
		*(*int32)(unsafe.Add(a, uint32(l0))) = -1
		return
	}
}
func Fn1309(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var bc, b, bd, N, ai, be, bf, A, s, C, bg, bh, bi, bj, bk, D int32
	var aj, bl, ak, d, bm, bn, O, bo, al, P, am, bp, an, ao, bq, br int32
	var bs, ap, bt, bu, bv, bw, Q, bx, by, bz, bA, aq, bB, c, R, ar int32
	var as, at, h, au, S, av, T, aw, ax, ay, bC, g, U, az, aA, t int32
	var bD, aB, l, bE, E, V, n, bF, F, W, aC, G, aD, bG, X, aE int32
	var bH, bI, aF, u, H, bJ, bK, bL, aG, bM, bN, bO, bP, bQ, o, bR int32
	var bS, bT, aH, bU, aI, v, bV, bW, Y, aJ, aK, bX, Z, bY, bZ, b0 int32
	var aL, b1, aa, b2, I, b3, b4, b5, b6, b7, aM, b8, aN, e, b9, aO int32
	var aP, ca, cb, cc, cd, i, j, k, aQ, aR, aS, aT, ce, cf, aU, aV int32
	var cg, ch, ab, aW, aX, ci, ac, aY, cj, ck, ad, aZ, cl, f, ae, cm int32
	var cn, co, af, cp, cq, cr, ag, cs, ct, cu, w, ah, a0, cv, cw, J int32
	var a1, x, a2, a3, K, cx, cy, p, q, r, a4, a5, a6, a7, y, B int32
	var L, a8, cz, z, cA, a9, cB, cC, cD, ba, bb, cE int32
	var cF, cG, cH, cI, cJ, cK, cL, cM, cN, cO, cP, cQ, cR, cS, cT, cU int64
	var cV, cW, cX, cY int64
	_ = b2
	bc = m.G0
	b = bc - 192
	m.G0 = b
	bd = m.G1
	N = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[13])))
	if N <= -1 {
		goto u
	}
	ai = m.G1
	*(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[13]))) = N + 1
	be = int32(*(*uint8)(unsafe.Add(a, uint32(ai)+uint32(_consts[16]))))
	if be == 0 {
		goto v
	}
	Fn186(m)
	a = m.M
v:
	bf = m.G1
	A = m.Env.PyUnicode_FromStringAndSize(m, bf+53045, int32(19))
	a = m.M
	if A == 0 {
		goto w
	}
	s = m.Env.PyObject_GetAttr(m, l0, A)
	a = m.M
	if s != 0 {
		goto e
	}
	C = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if C == 0 {
		goto x
	}
	bg = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(C)+4))
	bi = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[3])))
	if bi == 2 {
		goto y
	}
	Fn187(m, b+191)
	a = m.M
y:
	bj = m.G1
	bk = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[4])))
	if bh == bk {
		goto z
	}
	D = b + 152
	aj = 0
	bl = m.G0
	ak = 48
	d = bl - ak
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = C
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(aj)
	*(*uint8)(unsafe.Add(a, uint32(d)+36)) = uint8(aj)
	bm = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+47)) = uint8(bm)
	Fn3039(m, d+36, d+47)
	a = m.M
	cF = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(D)+24)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(D)+16)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(D)+8)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(D))) = cI
	m.G0 = d + ak
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cM
e:
	an = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < an {
		goto f
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = ao
	if ao != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
f:
	if s != 0 {
		goto A
	}
	bq = *(*int32)(unsafe.Add(a, uint32(b)+104))
	br = *(*int32)(unsafe.Add(a, uint32(b)+100))
	bs = *(*int32)(unsafe.Add(a, uint32(b)+96))
	y = bq
	B = br
	L = bs
d:
	if L != 1 {
		goto B
	}
	if B != 0 {
		goto C
	}
	m.Env.PyErr_SetRaisedException(m, y)
	a = m.M
D:
	ba = 0
E:
	bb = m.G1
	cE = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[13]))) = cE + -1
	m.G0 = b + 192
	return ba
z:
	Fn193(m, C)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
x:
	Fn189(m, b+80)
	a = m.M
	goto e
w:
	bp = m.G1
	Fn167(m, bp+525396)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
u:
	bn = m.G0
	O = bn - 16
	m.G0 = O
	if N != -1 {
		goto F
	}
	bo = m.G2
	al = 8
	P = m.G1
	*(*int64)(unsafe.Add(a, uint32(O)+8)) = base.I64_extend_i32_u(bo+al)<<32 | base.I64_extend_i32_u(P+525684)
	Fn217(m, P+3861, O+al, P+525916)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
F:
	am = m.G1
	Fn217(m, am+205296, 125, am+525932)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
A:
	ap = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < ap {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = ap + 1
G:
	bt = m.G1
	bu = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[17])))
	if bu == 2 {
		goto H
	}
	Fn988(m, b+191)
	a = m.M
H:
	bv = m.G1
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(bv)+uint32(_consts[18]))))
	Q = 1
	Fn1027(m, b+144, l0+36, bw, Q, Q)
	a = m.M
	bx = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if bx != Q {
		goto I
	}
	by = *(*int32)(unsafe.Add(a, uint32(b)+176))
	bz = *(*int32)(unsafe.Add(a, uint32(b)+172))
	bA = *(*int32)(unsafe.Add(a, uint32(b)+168))
	p = by
	q = bz
	r = bA
b:
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < a4 {
		goto g
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = a5
	if a5 != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, l0)
	a = m.M
g:
	a6 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < a6 {
		y = p
		B = q
		L = r
		goto d
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = a7
	if a7 != 0 {
		y = p
		B = q
		L = r
		goto d
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	y = p
	B = q
	L = r
	goto d
I:
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	bB = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	c = *(*int32)(unsafe.Add(a, uint32(b)+148))
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < R {
		as = R
		goto J
	}
	ar = R + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = ar
	as = ar
J:
	if aq == 0 {
		ac = as
		goto h
	}
	at = *(*int32)(unsafe.Add(a, uint32(c)+8))
	h = b + 152
	au = 0
	S = au
	av = -1
	T = au
K:
	aw = av + 1
	ax = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if uint32(at) < uint32(ax) {
		goto L
	}
	ay = ax
M:
	if uint32(ay) <= uint32(aw) {
		goto i
	}
	bC = *(*int32)(unsafe.Add(a, uint32(c)+12))
	g = *(*int32)(unsafe.Add(a, uint32(bC+S)))
	U = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < U {
		aA = U
		goto N
	}
	az = U + 1
	*(*int32)(unsafe.Add(a, uint32(g))) = az
	aA = az
N:
	t = bB + T
	bD = *(*int32)(unsafe.Add(a, uint32(t)))
	if bD != -2147483588 {
		ab = aA
		goto j
	}
	aB = 1
	l = *(*int32)(unsafe.Add(a, uint32(t+12)))
	if l == 0 {
		V = aB
		goto k
	}
	bE = *(*int32)(unsafe.Add(a, uint32(t+8)))
	E = m.Env.Malloc(m, l)
	a = m.M
	if E == 0 {
		goto O
	}
	if l == 0 {
		V = E
		goto k
	}
	base.MemoryCopy(m, E, bE, l)
	V = E
k:
	n = *(*int32)(unsafe.Add(a, uint32(t+24)))
	if n == 0 {
		W = aB
		goto l
	}
	bF = *(*int32)(unsafe.Add(a, uint32(t+20)))
	F = m.Env.Malloc(m, n)
	a = m.M
	if F == 0 {
		goto P
	}
	if n == 0 {
		W = F
		goto l
	}
	base.MemoryCopy(m, F, bF, n)
	W = F
l:
	aC = t + 28
	G = *(*int32)(unsafe.Add(a, uint32(aC)))
	if G != 0 {
		goto Q
	}
	X = 0
m:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = W
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l
	aE = m.G1
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(aE)+uint32(_consts[19]))))
	if bH != 3 {
		goto R
	}
	aG = aE + 513660
S:
	bM = *(*int32)(unsafe.Add(a, uint32(aG)))
	Fn1310(m, b+8, b+52, bM)
	a = m.M
	bN = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if bN == 0 {
		goto T
	}
	bO = *(*int32)(unsafe.Add(a, uint32(b)+40))
	bP = *(*int32)(unsafe.Add(a, uint32(b)+36))
	bQ = *(*int32)(unsafe.Add(a, uint32(b)+32))
	i = bO
	j = bP
	k = bQ
c:
	aQ = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aQ {
		goto n
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aR
	if aR != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
n:
	aS = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aS {
		goto o
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aT
	if aT != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
o:
	ce = m.G1
	cf = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[13])))
	if 0 < cf {
		goto U
	}
	Fn224(m, c)
	a = m.M
	p = i
	q = j
	r = k
	goto b
h:
	if 1073741823 < ac {
		goto p
	}
	aY = ac + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aY
	if aY != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
p:
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+52)))
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+53)))
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	aZ = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < aZ {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = aZ + 1
V:
	cl = m.G0
	f = cl - 16
	m.G0 = f
	switch ck & 255 {
	default:
	case 1:
		goto W
	case 2:
		goto X
	}
	ae = m.G1
	cW = *(*int64)(unsafe.Add(a, uint32(ae)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(f)+4)) = cW
	cm = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(f))) = f + 15
	if cm != 2 {
		goto Y
	}
	w = ae + 506796
a:
	ah = *(*int32)(unsafe.Add(a, uint32(w)))
	m.G0 = f + 16
	a0 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < a0 {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = a0 + 1
Z:
	cv = m.G31
	cw = m.G19
	if cj&1 != 0 {
		goto aa
	}
	J = cv
ab:
	a1 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < a1 {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = a1 + 1
ac:
	x = m.Env.PyTuple_New(m, int32(4))
	a = m.M
	if x == 0 {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(x)+28)) = J
	*(*int32)(unsafe.Add(a, uint32(x)+24)) = ah
	*(*int32)(unsafe.Add(a, uint32(x)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = ad
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < a2 {
		goto q
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = a3
	if a3 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, l0)
	a = m.M
q:
	K = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if K == 0 {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(K)+20)) = x
	*(*int32)(unsafe.Add(a, uint32(K)+16)) = s
	ba = K
	goto E
i:
	ci = *(*int32)(unsafe.Add(a, uint32(c)))
	ac = ci
	goto h
L:
	ay = at
	goto M
j:
	if 1073741823 < ab {
		goto r
	}
	aW = ab + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aW
	if aW != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
r:
	aX = T + 56
	if aq*56 != aX {
		S = S + 4
		av = aw
		T = aX
		goto K
	}
	goto i
af:
	*(*int32)(unsafe.Add(a, uint32(G))) = aD + 1
	bG = *(*int32)(unsafe.Add(a, uint32(aC)))
	X = bG
	goto m
P:
	Fn194(m, 1, n)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
O:
	Fn194(m, 1, l)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	aD = *(*int32)(unsafe.Add(a, uint32(G)))
	if aD < 1073741824 {
		goto af
	}
	X = G
	goto m
ag:
	ch = *(*int32)(unsafe.Add(a, uint32(g)))
	ab = ch
	goto j
ah:
	Fn193(m, I)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ai:
	Fn2746(m, 8, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aj:
	cg = m.G1
	Fn225(m, b+152, cg+40840, 19)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
R:
	bI = m.G0
	aF = 16
	u = bI - aF
	m.G0 = u
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = 0
	H = m.G1
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = H + 514680
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = H + 67804
	bJ = m.G2
	Fn196(m, b+144, H+513620, bJ+5, H+40840, 19, u+4)
	a = m.M
	m.G0 = u + aF
	bK = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if bK != 0 {
		goto aj
	}
	bL = *(*int32)(unsafe.Add(a, uint32(b)+148))
	aG = bL
	goto S
T:
	o = *(*int32)(unsafe.Add(a, uint32(b)+12))
	bR = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(bR)+87)))
	if bS&32 != 0 {
		goto ak
	}
	bT = m.G14
	aH = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < aH {
		goto al
	}
	bU = m.G14
	*(*int32)(unsafe.Add(a, uint32(bU))) = aH + 1
al:
	aI = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aI {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = aI + 1
am:
	v = m.Env.Malloc(m, int32(8))
	a = m.M
	if v == 0 {
		goto ai
	}
	bV = m.G14
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = bV
	*(*int32)(unsafe.Add(a, uint32(v))) = g
	bW = m.G1
	Y = 1
	aJ = *(*int32)(unsafe.Add(a, uint32(o)))
	if aJ <= 1073741823 {
		goto an
	}
	i = bW + 526372
	j = v
	k = Y
	goto c
ao:
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	cd = m.G1
	i = cd + 526372
	j = v
	k = Y
	goto c
ak:
	Z = m.G1
	cN = *(*int64)(unsafe.Add(a, uint32(Z)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+148)) = cN
	bY = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = b + 191
	if bY != 2 {
		goto ap
	}
	aL = Z + 502172
aq:
	b1 = *(*int32)(unsafe.Add(a, uint32(aL)))
	aa = m.Env.PyDict_SetItem(m, g, b1, o)
	a = m.M
	b2 = base.B2i32(-1 < aa)
	if -1 < aa {
		goto s
	}
	I = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if I == 0 {
		goto ar
	}
	b3 = m.G1
	b4 = *(*int32)(unsafe.Add(a, uint32(I)+4))
	b5 = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[3])))
	if b5 == 2 {
		goto as
	}
	Fn187(m, b+191)
	a = m.M
as:
	b6 = m.G1
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[4])))
	if b4 == b7 {
		goto ah
	}
	aM = 0
	b8 = m.G0
	aN = 48
	e = b8 - aN
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = I
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+8)) = uint8(aM)
	*(*uint8)(unsafe.Add(a, uint32(e)+36)) = uint8(aM)
	b9 = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+47)) = uint8(b9)
	Fn3039(m, e+36, e+47)
	a = m.M
	cO = *(*int64)(unsafe.Add(a, uint32(e)+32))
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(e)+24))
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(h))) = cR
	m.G0 = e + aN
	cS = *(*int64)(unsafe.Add(a, uint32(h)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(h)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cV
s:
	aO = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aO {
		goto t
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aP
	if aP != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
t:
	if -1 < aa {
		goto ag
	}
	ca = *(*int32)(unsafe.Add(a, uint32(b)+136))
	cb = *(*int32)(unsafe.Add(a, uint32(b)+132))
	cc = *(*int32)(unsafe.Add(a, uint32(b)+128))
	i = ca
	j = cb
	k = cc
	goto c
an:
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aK
	bX = m.G1
	if aK == 0 {
		goto ao
	}
	i = bX + 526372
	j = v
	k = Y
	goto c
ap:
	bZ = m.G1
	b0 = Fn272(m, bZ+502168, b+144)
	a = m.M
	aL = b0
	goto aq
ar:
	Fn189(m, b+112)
	a = m.M
	goto s
U:
	aU = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aU {
		p = i
		q = j
		r = k
		goto b
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aV
	if aV != 0 {
		p = i
		q = j
		r = k
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	p = i
	q = j
	r = k
	goto b
X:
	ag = m.G1
	cY = *(*int64)(unsafe.Add(a, uint32(ag)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(f)+4)) = cY
	cs = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(f))) = f + 15
	if cs != 2 {
		goto at
	}
	w = ag + 506780
	goto a
W:
	af = m.G1
	cX = *(*int64)(unsafe.Add(a, uint32(af)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(f)+4)) = cX
	cp = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(f))) = f + 15
	if cp != 2 {
		goto au
	}
	w = af + 506764
	goto a
Y:
	cn = m.G1
	co = Fn272(m, cn+506792, f)
	a = m.M
	w = co
	goto a
au:
	cq = m.G1
	cr = Fn272(m, cq+506760, f)
	a = m.M
	w = cr
	goto a
at:
	ct = m.G1
	cu = Fn272(m, ct+506776, f)
	a = m.M
	w = cu
	goto a
aa:
	J = cw
	goto ab
ae:
	cy = m.G1
	Fn167(m, cy+525396)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ad:
	cx = m.G1
	Fn167(m, cx+525396)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
C:
	cC = *(*int32)(unsafe.Add(a, uint32(y+4)))
	cD = *(*int32)(unsafe.Add(a, uint32(y+12)))
	Fn190(m, B, cC, cD)
	a = m.M
	goto D
B:
	a8 = m.G1
	cz = m.G0
	z = cz - 16
	m.G0 = z
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = 60
	*(*int32)(unsafe.Add(a, uint32(z))) = a8 + 205095
	cA = m.G2
	a9 = 8
	*(*int64)(unsafe.Add(a, uint32(z)+8)) = base.I64_extend_i32_u(cA+a9)<<32 | base.I64_extend_i32_u(z)
	cB = m.G1
	Fn217(m, cB+3861, z+a9, a8+525788)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1354(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, t, u, f, v, aF, g, w, aG, x, y, z, aH, A, B, aI int32
	var aJ, h, i, aK, C, aL, aM, aN, j, D, aO, k, E, aP, F, G int32
	var H, aQ, I, J, K, aR, l, L, aS, N, O, aT, aU, aV, aW, aX int32
	var aY, aZ, a0, a1, P, a2, n, Q, a3, R, S, T, a4, U, a5, a6 int32
	var V, W, a7, X, a8, a9, Y, Z, ba, aa, bb, bc, ab, ac, bd, ad int32
	var be, bf, ae, bg, bh, bi, af, ag, ah, bj, bk, bl, bm, bn, bo, bp int32
	var bq, br, bs, bt, bu, bv, bw, bx, by, bz, bA, bB, bC, bD, bE, bF int32
	var bG, bH, bI, bJ, bK, bL, bM, bN, bO, bP, bQ, bR, bS, d, ai, bT int32
	var o, aj, bU, ak, al, am, an, ao, bV, p, ap, aq, bW, q, ar, bX int32
	var as, at, bY, au, bZ, r, av, b0, aw, ax, ay, b1, az, b2, b3, aA int32
	var b4, b5, aB, b6, aC, b7, b8, aD, b9, ca, cb, cc, e, c, s, cd int32
	var aE int32
	b = l0
h:
	t = *(*int32)(unsafe.Add(a, uint32(b)))
	if 2 < t {
		goto i
	}
	u = 44
j:
	switch u {
	default:
	case 1:
		goto k
	case 2:
		goto l
	case 3:
		goto m
	case 4:
		goto n
	case 5:
		goto o
	case 6:
		goto p
	case 7:
		goto q
	case 8:
		goto r
	case 9, 10, 11, 12, 13, 14, 15, 26, 34, 39, 40, 41, 42, 43, 44, 46, 49, 58, 59, 60, 61, 63:
		c = 0
		goto a
	case 16:
		goto s
	case 17:
		goto t
	case 18, 19:
		goto u
	case 20, 45:
		s = 32
		goto b
	case 21:
		goto v
	case 22:
		goto w
	case 23:
		goto x
	case 24:
		goto y
	case 25:
		goto z
	case 27:
		goto A
	case 28:
		goto B
	case 29:
		goto C
	case 30:
		goto D
	case 31:
		goto E
	case 32:
		goto F
	case 33, 57:
		goto G
	case 35:
		goto H
	case 36:
		goto I
	case 37:
		goto J
	case 38:
		goto K
	case 47:
		goto L
	case 48:
		goto M
	case 50:
		goto N
	case 51:
		goto O
	case 52:
		goto P
	case 53:
		goto Q
	case 54:
		goto R
	case 55:
		goto S
	case 56:
		goto T
	case 62:
		goto U
	case 64:
		goto V
	}
	f = b + 4
	v = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if v == 0 {
		goto W
	}
	aF = *(*int32)(unsafe.Add(a, uint32(f)+4))
	g = aF + 68
	w = v * 76
X:
	aG = *(*int32)(unsafe.Add(a, uint32(g)))
	x = Fn1354(m, aG+8, l1)
	a = m.M
	if x != 0 {
		A = x
		goto e
	}
	y = w + -76
	if y != 0 {
		g = g + 76
		w = y
		goto X
	}
W:
	z = *(*int32)(unsafe.Add(a, uint32(f)+24))
	if z != 0 {
		goto Y
	}
	B = 0
Z:
	return B
f:
	b = aE + 8
	goto h
b:
	cd = *(*int32)(unsafe.Add(a, uint32(b+s)))
	aE = cd
	goto f
a:
	return c
c:
	if e != 0 {
		aE = e
		goto f
	}
	c = 0
	goto a
V:
	b9 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ca = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cb = *(*int32)(unsafe.Add(a, uint32(l1)))
	cc = m.T0[cb].(func(*base.Module, int32, int32) int32)(m, b9, ca)
	a = m.M
	c = cc
	goto a
U:
	aB = b + 4
	b6 = *(*int32)(unsafe.Add(a, uint32(aB)+12))
	aC = Fn1354(m, b6+8, l1)
	a = m.M
	if aC != 0 {
		aD = aC
		goto aa
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(aB)+16))
	b8 = Fn1354(m, b7+8, l1)
	a = m.M
	aD = b8
aa:
	return aD
G:
	b5 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	e = b5
	goto c
T:
	s = 48
	goto b
S:
	b4 = *(*int32)(unsafe.Add(a, uint32(b)+32))
	e = b4
	goto c
R:
	ay = b + 4
	b1 = *(*int32)(unsafe.Add(a, uint32(ay)+12))
	az = Fn1354(m, b1+8, l1)
	a = m.M
	if az != 0 {
		aA = az
		goto ab
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(ay)+16))
	b3 = Fn1354(m, b2+8, l1)
	a = m.M
	aA = b3
ab:
	return aA
Q:
	au = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if au != 0 {
		goto ac
	}
	return 0
P:
	bY = Fn1369(m, b+4, l1)
	a = m.M
	return bY
O:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if aq != 0 {
		goto ad
	}
	return 0
N:
	d = b + 4
	ai = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if ai == 0 {
		goto ae
	}
	bT = *(*int32)(unsafe.Add(a, uint32(d)+4))
	o = bT + 68
	aj = ai * 80
af:
	bU = *(*int32)(unsafe.Add(a, uint32(o)))
	ak = Fn1354(m, bU+8, l1)
	a = m.M
	if ak != 0 {
		p = ak
		goto d
	}
	al = aj + -80
	if al != 0 {
		o = o + 80
		aj = al
		goto af
	}
ae:
	am = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if am == 0 {
		goto ag
	}
	an = Fn1354(m, am+8, l1)
	a = m.M
	if an != 0 {
		p = an
		goto d
	}
ag:
	ao = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if ao != 0 {
		goto ah
	}
	ap = 0
ai:
	return ap
M:
	bP = *(*int32)(unsafe.Add(a, uint32(b)+28))
	bQ = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bR = *(*int32)(unsafe.Add(a, uint32(l1)))
	bS = m.T0[bR].(func(*base.Module, int32, int32) int32)(m, bP, bQ)
	a = m.M
	return bS
L:
	bL = *(*int32)(unsafe.Add(a, uint32(b)+28))
	bM = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bN = *(*int32)(unsafe.Add(a, uint32(l1)))
	bO = m.T0[bN].(func(*base.Module, int32, int32) int32)(m, bL, bM)
	a = m.M
	return bO
K:
	bG = *(*int32)(unsafe.Add(a, uint32(b+40)))
	bH = *(*int32)(unsafe.Add(a, uint32(b+44)))
	bI = *(*int32)(unsafe.Add(a, uint32(l1)))
	bJ = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bK = Fn1367(m, bG, bH, bI, bJ)
	a = m.M
	return bK
J:
	bB = *(*int32)(unsafe.Add(a, uint32(b+40)))
	bC = *(*int32)(unsafe.Add(a, uint32(b+44)))
	bD = *(*int32)(unsafe.Add(a, uint32(l1)))
	bE = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bF = Fn1367(m, bB, bC, bD, bE)
	a = m.M
	return bF
I:
	bw = *(*int32)(unsafe.Add(a, uint32(b+40)))
	bx = *(*int32)(unsafe.Add(a, uint32(b+44)))
	by = *(*int32)(unsafe.Add(a, uint32(l1)))
	bz = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bA = Fn1367(m, bw, bx, by, bz)
	a = m.M
	return bA
H:
	br = *(*int32)(unsafe.Add(a, uint32(b+40)))
	bs = *(*int32)(unsafe.Add(a, uint32(b+44)))
	bt = *(*int32)(unsafe.Add(a, uint32(l1)))
	bu = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bv = Fn1367(m, br, bs, bt, bu)
	a = m.M
	return bv
F:
	bn = *(*int32)(unsafe.Add(a, uint32(b+28)))
	bo = *(*int32)(unsafe.Add(a, uint32(l1)))
	bp = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bq = Fn1366(m, bn, bo, bp)
	a = m.M
	return bq
E:
	bm = Fn1365(m, b+4, l1)
	a = m.M
	return bm
D:
	bl = Fn1364(m, b+4, l1)
	a = m.M
	return bl
C:
	bi = *(*int32)(unsafe.Add(a, uint32(b)+16))
	af = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(l1)))
	ah = m.T0[ag].(func(*base.Module, int32, int32) int32)(m, bi, af)
	a = m.M
	if ah != 0 {
		c = ah
		goto a
	}
	bj = *(*int32)(unsafe.Add(a, uint32(b)+20))
	bk = m.T0[ag].(func(*base.Module, int32, int32) int32)(m, bj, af)
	a = m.M
	return bk
B:
	bh = Fn1364(m, b+4, l1)
	a = m.M
	return bh
A:
	bg = Fn1364(m, b+4, l1)
	a = m.M
	return bg
z:
	ac = b + 4
	bd = *(*int32)(unsafe.Add(a, uint32(ac)+28))
	ad = Fn1354(m, bd+8, l1)
	a = m.M
	if ad != 0 {
		ae = ad
		goto aj
	}
	be = *(*int32)(unsafe.Add(a, uint32(ac)+32))
	bf = Fn1354(m, be+8, l1)
	a = m.M
	ae = bf
aj:
	return ae
y:
	Z = b + 4
	ba = *(*int32)(unsafe.Add(a, uint32(Z)+28))
	aa = Fn1354(m, ba+8, l1)
	a = m.M
	if aa != 0 {
		ab = aa
		goto ak
	}
	bb = *(*int32)(unsafe.Add(a, uint32(Z)+32))
	bc = Fn1354(m, bb+8, l1)
	a = m.M
	ab = bc
ak:
	return ab
x:
	W = b + 4
	a7 = *(*int32)(unsafe.Add(a, uint32(W)+28))
	X = Fn1354(m, a7+8, l1)
	a = m.M
	if X != 0 {
		Y = X
		goto al
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(W)+32))
	a9 = Fn1354(m, a8+8, l1)
	a = m.M
	Y = a9
al:
	return Y
w:
	T = b + 4
	a4 = *(*int32)(unsafe.Add(a, uint32(T)+28))
	U = Fn1354(m, a4+8, l1)
	a = m.M
	if U != 0 {
		V = U
		goto am
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(T)+32))
	a6 = Fn1354(m, a5+8, l1)
	a = m.M
	V = a6
am:
	return V
v:
	P = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if P != 0 {
		goto an
	}
	return 0
u:
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	e = a1
	goto c
t:
	aY = *(*int32)(unsafe.Add(a, uint32(l1)))
	aZ = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a0 = Fn1362(m, b+4, aY, aZ)
	a = m.M
	return a0
s:
	aV = *(*int32)(unsafe.Add(a, uint32(l1)))
	aW = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aX = Fn1361(m, b+8, aV, aW)
	a = m.M
	return aX
r:
	aU = Fn1360(m, b+4, l1)
	a = m.M
	return aU
q:
	aT = Fn1359(m, b+4, l1)
	a = m.M
	return aT
p:
	K = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if K != 0 {
		goto ao
	}
	return 0
o:
	j = b + 8
	D = *(*int32)(unsafe.Add(a, uint32(j)+64))
	if D == 0 {
		goto ap
	}
	aO = *(*int32)(unsafe.Add(a, uint32(j)+60))
	k = aO + 68
	E = D * 76
aq:
	aP = *(*int32)(unsafe.Add(a, uint32(k)))
	F = Fn1354(m, aP+8, l1)
	a = m.M
	if F != 0 {
		I = F
		goto g
	}
	G = E + -76
	if G != 0 {
		k = k + 76
		E = G
		goto aq
	}
ap:
	H = *(*int32)(unsafe.Add(a, uint32(j)+80))
	if H != 0 {
		goto ar
	}
	J = 0
as:
	return J
n:
	aN = Fn1357(m, b+4, l1)
	a = m.M
	return aN
m:
	s = 16
	goto b
l:
	aL = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aM = Fn1356(m, aL, l1)
	a = m.M
	return aM
k:
	aI = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+52))
	h = aJ
	i = aI << 4
at:
	if i != 0 {
		goto au
	}
	return 0
i:
	u = t + -3
	goto j
e:
	B = A
	goto Z
Y:
	aH = Fn1354(m, z+8, l1)
	a = m.M
	A = aH
	goto e
au:
	aK = *(*int32)(unsafe.Add(a, uint32(h)))
	C = Fn1354(m, aK+8, l1)
	a = m.M
	if C == 0 {
		h = h + 16
		i = i + -16
		goto at
	}
	c = C
	goto a
g:
	J = I
	goto as
ar:
	aQ = Fn1354(m, H+8, l1)
	a = m.M
	I = aQ
	goto g
ao:
	aR = *(*int32)(unsafe.Add(a, uint32(b)+16))
	l = aR + 68
	L = K * 76
av:
	aS = *(*int32)(unsafe.Add(a, uint32(l)))
	N = Fn1354(m, aS+8, l1)
	a = m.M
	if N != 0 {
		c = N
		goto a
	}
	O = L + -76
	if O != 0 {
		l = l + 76
		L = O
		goto av
	}
	return 0
an:
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+32))
	n = a2
	Q = P << 2
aw:
	a3 = *(*int32)(unsafe.Add(a, uint32(n)))
	R = Fn1354(m, a3+8, l1)
	a = m.M
	if R != 0 {
		c = R
		goto a
	}
	S = Q + -4
	if S != 0 {
		n = n + 4
		Q = S
		goto aw
	}
	return 0
d:
	ap = p
	goto ai
ah:
	bV = Fn1354(m, ao+8, l1)
	a = m.M
	p = bV
	goto d
ad:
	bW = *(*int32)(unsafe.Add(a, uint32(b)+8))
	q = bW + 68
	ar = aq * 76
ax:
	bX = *(*int32)(unsafe.Add(a, uint32(q)))
	as = Fn1354(m, bX+8, l1)
	a = m.M
	if as != 0 {
		c = as
		goto a
	}
	at = ar + -76
	if at != 0 {
		q = q + 76
		ar = at
		goto ax
	}
	return 0
ac:
	bZ = *(*int32)(unsafe.Add(a, uint32(b)+8))
	r = bZ
	av = au << 2
ay:
	b0 = *(*int32)(unsafe.Add(a, uint32(r)))
	aw = Fn1354(m, b0+8, l1)
	a = m.M
	if aw != 0 {
		c = aw
		goto a
	}
	ax = av + -4
	if ax != 0 {
		r = r + 4
		av = ax
		goto ay
	}
	return 0
}
func Fn1355(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, i, b, d, j, e, f, g, k, h int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if c == 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	b = i + 68
	d = c * 76
c:
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	e = Fn1354(m, j+8, l1)
	a = m.M
	if e != 0 {
		h = e
		goto a
	}
	f = d + -76
	if f != 0 {
		b = b + 76
		d = f
		goto c
	}
b:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if g != 0 {
		goto d
	}
	return 0
a:
	return h
d:
	k = Fn1354(m, g+8, l1)
	a = m.M
	h = k
	goto a
}
func Fn1356(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, g, p, q, h, b, i, j, k, r, c, l, s, n, o int32
	var d int32
	e = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	g = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	p = *(*int32)(unsafe.Add(a, uint32(g)))
	if p != 2 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(g)+4))
	h = m.T0[f].(func(*base.Module, int32, int32) int32)(m, q, e)
	a = m.M
	if h != 0 {
		d = h
		goto a
	}
b:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	i = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if i == 0 {
		goto c
	}
	j = m.T0[f].(func(*base.Module, int32, int32) int32)(m, i, e)
	a = m.M
	if j != 0 {
		d = j
		goto a
	}
c:
	k = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if k != 0 {
		goto d
	}
	return 0
a:
	return d
d:
	r = *(*int32)(unsafe.Add(a, uint32(b)+116))
	c = r
	l = k << 2
e:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	n = Fn1354(m, s+8, l1)
	a = m.M
	if n != 0 {
		d = n
		goto a
	}
	o = l + -4
	if o != 0 {
		c = c + 4
		l = o
		goto e
	}
	return 0
}
func Fn1357(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, c, d, e, f, g, i, j, b int32
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	e = m.T0[d].(func(*base.Module, int32, int32) int32)(m, h, c)
	a = m.M
	if e != 0 {
		b = e
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if f == 0 {
		goto b
	}
	g = m.T0[d].(func(*base.Module, int32, int32) int32)(m, f, c)
	a = m.M
	if g != 0 {
		b = g
		goto a
	}
b:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	j = Fn1354(m, i+8, l1)
	a = m.M
	b = j
a:
	return b
}
func Fn1358(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, i, b, d, j, e, f, g, k, h int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if c == 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	b = i + 68
	d = c * 76
c:
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	e = Fn1354(m, j+8, l1)
	a = m.M
	if e != 0 {
		h = e
		goto a
	}
	f = d + -76
	if f != 0 {
		b = b + 76
		d = f
		goto c
	}
b:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if g != 0 {
		goto d
	}
	return 0
a:
	return h
d:
	k = Fn1354(m, g+8, l1)
	a = m.M
	h = k
	goto a
}
func Fn1359(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, c, d, e, f, g, i, j, b int32
	h = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	c = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	e = m.T0[d].(func(*base.Module, int32, int32) int32)(m, h, c)
	a = m.M
	if e != 0 {
		b = e
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if f == 0 {
		goto b
	}
	g = m.T0[d].(func(*base.Module, int32, int32) int32)(m, f, c)
	a = m.M
	if g != 0 {
		b = g
		goto a
	}
b:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	j = Fn1354(m, i+8, l1)
	a = m.M
	b = j
a:
	return b
}
func Fn1360(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, j, k, c, d, l, b, e, n, f, g, h int32
	i = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	j = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	c = m.T0[k].(func(*base.Module, int32, int32) int32)(m, i, j)
	a = m.M
	if c != 0 {
		h = c
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if d != 0 {
		goto b
	}
	return 0
a:
	return h
b:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	b = l + 68
	e = d * 72
c:
	n = *(*int32)(unsafe.Add(a, uint32(b)))
	f = Fn1354(m, n+8, l1)
	a = m.M
	if f != 0 {
		h = f
		goto a
	}
	g = e + -72
	if g != 0 {
		b = b + 72
		e = g
		goto c
	}
	return 0
}
func Fn1363(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, b, e, f, c int32
	d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	b = Fn1354(m, d+8, l1)
	a = m.M
	if b != 0 {
		c = b
	} else {
		e = *(*int32)(unsafe.Add(a, uint32(l0)+32))
		f = Fn1354(m, e+8, l1)
		a = m.M
		c = f
	}
	return c
}
func Fn1364(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, c, h, d, e, f, i, j, b int32
	g = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	c = Fn1354(m, g+8, l1)
	a = m.M
	if c != 0 {
		b = c
	} else {
		h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		e = *(*int32)(unsafe.Add(a, uint32(l1)))
		f = m.T0[e].(func(*base.Module, int32, int32) int32)(m, h, d)
		a = m.M
		if f != 0 {
			b = f
		} else {
			i = *(*int32)(unsafe.Add(a, uint32(l0)+20))
			j = m.T0[e].(func(*base.Module, int32, int32) int32)(m, i, d)
			a = m.M
			b = j
		}
	}
	return b
}
func Fn1365(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, g, h, c, i, d, e, j, b int32
	f = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	g = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	c = m.T0[h].(func(*base.Module, int32, int32) int32)(m, f, g)
	a = m.M
	if c != 0 {
		b = c
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d = Fn1354(m, i+8, l1)
	a = m.M
	if d != 0 {
		b = d
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if e != 0 {
		goto b
	}
	return 0
a:
	return b
b:
	j = Fn1354(m, e+8, l1)
	a = m.M
	b = j
	goto a
}
func Fn1368(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, k, b, e, l, f, g, h, i, j, n, c int32
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if d == 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	b = k + 68
	e = d * 80
c:
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	f = Fn1354(m, l+8, l1)
	a = m.M
	if f != 0 {
		c = f
		goto a
	}
	g = e + -80
	if g != 0 {
		b = b + 80
		e = g
		goto c
	}
b:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if h == 0 {
		goto d
	}
	i = Fn1354(m, h+8, l1)
	a = m.M
	if i != 0 {
		c = i
		goto a
	}
d:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if j != 0 {
		goto e
	}
	return 0
a:
	return c
e:
	n = Fn1354(m, j+8, l1)
	a = m.M
	c = n
	goto a
}
func Fn1369(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, e, f, g, b, h, i, c int32
	d = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+12)))
	if d == 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	b = m.T0[g].(func(*base.Module, int32, int32) int32)(m, e, f)
	a = m.M
	if b != 0 {
		c = b
		goto b
	}
a:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	i = Fn1354(m, h+8, l1)
	a = m.M
	c = i
b:
	return c
}
func Fn1370(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, b, e, f, c int32
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	b = Fn1354(m, d+8, l1)
	a = m.M
	if b != 0 {
		c = b
	} else {
		e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		f = Fn1354(m, e+8, l1)
		a = m.M
		c = f
	}
	return c
}
func Fn1371(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, b, e, f, c int32
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	b = Fn1354(m, d+8, l1)
	a = m.M
	if b != 0 {
		c = b
	} else {
		e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		f = Fn1354(m, e+8, l1)
		a = m.M
		c = f
	}
	return c
}
func Fn1516(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var au, b, e, d, U, V, av, W, i, X, n, aw, ax, t, ay, az int32
	var aA, f, Y, Z, aB, u, aC, aD, v, aE, aF, w, aG, aH, x, aI int32
	var aJ, y, aK, aL, aM, aN, aO, z, aP, o, aQ, g, aa, ab, aR, A int32
	var aS, aT, B, aU, aV, C, aW, aX, D, aY, aZ, E, a0, a1, a2, a3 int32
	var a4, ac, ad, a5, a6, a7, j, ae, p, a8, a9, F, ba, bb, bc, bd int32
	var be, bf, bg, bh, G, bi, bj, bk, bl, bm, bn, bo, af, ag, bp, bq int32
	var br, q, ah, H, bs, I, r, bt, bu, J, ai, bv, bw, bx, by, bz int32
	var aj, K, bA, ak, bB, bC, bD, bE, bF, bG, bH, al, bI, bJ, h, L int32
	var s, bK, bL, N, bM, bN, bO, bP, bQ, bR, bS, O, bT, bU, bV, bW int32
	var bX, bY, bZ, b0, b1, b2, b3, b4, b5, b6, b7, c int32
	var am, b8, P, an, Q, ao, b9, ap, ca, R, aq, S, ar, cb, T int64
	var k, as, l, at float64
	au = m.G0
	b = au - 48
	m.G0 = b
	e = 1
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	U = *(*int32)(unsafe.Add(a, uint32(d)))
	if U < 0 {
		goto h
	}
	V = e
i:
	switch V {
	default:
	case 1:
		goto j
	case 2:
		goto k
	case 3:
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d + 8
	av = m.G1
	W = 1
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	X = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	n = *(*int32)(unsafe.Add(a, uint32(X)+12))
	aw = m.T0[n].(func(*base.Module, int32, int32, int32) int32)(m, i, av+67043, 3)
	a = m.M
	if aw != 0 {
		c = W
		goto a
	}
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if ax&128 != 0 {
		goto m
	}
	t = 1
	ay = m.G1
	az = m.T0[n].(func(*base.Module, int32, int32, int32) int32)(m, i, ay+75101, t)
	a = m.M
	if az != 0 {
		c = t
		goto a
	}
	aA = m.G0
	f = aA - 16
	m.G0 = f
	Y = *(*int32)(unsafe.Add(a, uint32(b+12)))
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if Z&33554432 != 0 {
		goto n
	}
	am = *(*int64)(unsafe.Add(a, uint32(Y)))
	if Z&67108864 != 0 {
		goto o
	}
	aB = Fn911(m, am, l1)
	a = m.M
	y = aB
e:
	m.G0 = f + 16
	if y != 0 {
		c = t
		goto a
	}
	aK = *(*int32)(unsafe.Add(a, uint32(l1)))
	aL = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aM = *(*int32)(unsafe.Add(a, uint32(aL)+12))
	ac = aM
	ad = aK
p:
	a5 = m.G1
	a6 = m.T0[ac].(func(*base.Module, int32, int32, int32) int32)(m, ad, a5+209096, 1)
	a = m.M
	c = a6
a:
	m.G0 = b + 48
	return c
c:
	c = 1
	goto a
b:
	b3 = m.G1
	b4 = *(*int32)(unsafe.Add(a, uint32(l1)))
	b5 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)+12))
	b7 = m.T0[b6].(func(*base.Module, int32, int32, int32) int32)(m, b4, b3+209096, 1)
	a = m.M
	c = b7
	goto a
q:
	b1 = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+14)))
	b2 = Fn1012(m, l1, k, base.B2i32(J != 0), b1)
	a = m.M
	if b2 != 0 {
		c = r
		goto a
	}
	goto b
l:
	bJ = m.G1
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	s = *(*int32)(unsafe.Add(a, uint32(L)+12))
	bK = m.T0[s].(func(*base.Module, int32, int32, int32) int32)(m, h, bJ+42989, 6)
	a = m.M
	if bK != 0 {
		c = e
		goto a
	}
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if bL&128 != 0 {
		goto r
	}
	N = 1
	bM = m.G1
	bN = m.T0[s].(func(*base.Module, int32, int32, int32) int32)(m, h, bM+75101, N)
	a = m.M
	if bN != 0 {
		c = N
		goto a
	}
	bO = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bP = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bQ = Fn783(m, bO, bP, h, L)
	a = m.M
	if bQ == 0 {
		goto d
	}
	c = N
	goto a
k:
	br = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	H = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	bs = m.T0[H].(func(*base.Module, int32, int32, int32) int32)(m, q, br+67046, 5)
	a = m.M
	if bs != 0 {
		c = e
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if I&8388608 != 0 {
		goto s
	}
	r = 1
	bt = m.G1
	bu = m.T0[H].(func(*base.Module, int32, int32, int32) int32)(m, q, bt+75101, r)
	a = m.M
	if bu != 0 {
		c = r
		goto a
	}
	J = I & 2097152
	k = *(*float64)(unsafe.Add(a, uint32(d)+8))
	if I&268435456 != 0 {
		goto q
	}
	as = base.F64_abs(k)
	if base.F64_ge(as, float64(1e+16)) != 0 {
		goto t
	}
	if base.F64_ne(k, float64(0))&base.F64_lt(as, float64(0.0001)) == 0 {
		goto u
	}
t:
	ai = 0
	bv = Fn1521(m, l1, k, base.B2i32(J != ai))
	a = m.M
	if bv == ai {
		goto b
	}
	c = r
	goto a
j:
	a7 = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	p = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	a8 = m.T0[p].(func(*base.Module, int32, int32, int32) int32)(m, j, a7+67820, 6)
	a = m.M
	if a8 != 0 {
		c = e
		goto a
	}
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if a9&128 != 0 {
		goto v
	}
	F = 1
	ba = m.G1
	bb = m.T0[p].(func(*base.Module, int32, int32, int32) int32)(m, j, ba+75101, F)
	a = m.M
	if bb != 0 {
		c = F
		goto a
	}
	bc = Fn756(m, d, l1)
	a = m.M
	if bc != 0 {
		c = F
		goto a
	}
	bd = *(*int32)(unsafe.Add(a, uint32(l1)))
	be = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bf = *(*int32)(unsafe.Add(a, uint32(be)+12))
	af = bf
	ag = bd
w:
	bp = m.G1
	bq = m.T0[af].(func(*base.Module, int32, int32, int32) int32)(m, ag, bp+209096, 1)
	a = m.M
	c = bq
	goto a
h:
	V = U ^ -2147483648
	goto i
m:
	aN = m.G1
	aO = m.T0[n].(func(*base.Module, int32, int32, int32) int32)(m, i, aN+75102, 2)
	a = m.M
	if aO != 0 {
		c = W
		goto a
	}
	z = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+19)) = uint8(z)
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i
	aP = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aP + 521756
	b9 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = b9
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b + 19
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + 20
	o = b + 32
	aQ = m.G0
	g = aQ - 16
	m.G0 = g
	aa = *(*int32)(unsafe.Add(a, uint32(b+12)))
	ab = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if ab&33554432 != 0 {
		goto x
	}
	ap = *(*int64)(unsafe.Add(a, uint32(aa)))
	if ab&67108864 != 0 {
		goto y
	}
	aR = Fn911(m, ap, o)
	a = m.M
	E = aR
f:
	m.G0 = g + 16
	if E != 0 {
		c = z
		goto a
	}
	a0 = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+32))
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+36))
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)+12))
	a4 = m.T0[a3].(func(*base.Module, int32, int32, int32) int32)(m, a1, a0+75099, 2)
	a = m.M
	if a4 != 0 {
		c = z
		goto a
	}
	ac = n
	ad = i
	goto p
o:
	w = 17
	Q = am
z:
	aG = m.G1
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(aG+85823+base.I32_wrap_i64(Q)&15))))
	*(*uint8)(unsafe.Add(a, uint32(f+w+-2))) = uint8(aH)
	x = w + -1
	ao = int64(uint64(Q) >> 4)
	if ao != 0 {
		w = x
		Q = ao
		goto z
	}
	aI = m.G1
	aJ = Fn786(m, l1, 1, aI+476257, 2, f+x+-1, 17-x)
	a = m.M
	y = aJ
	goto e
n:
	b8 = *(*int64)(unsafe.Add(a, uint32(Y)))
	u = 17
	P = b8
A:
	aC = m.G1
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(aC+477012+base.I32_wrap_i64(P)&15))))
	*(*uint8)(unsafe.Add(a, uint32(f+u+-2))) = uint8(aD)
	v = u + -1
	an = int64(uint64(P) >> 4)
	if an != 0 {
		u = v
		P = an
		goto A
	}
	aE = m.G1
	aF = Fn786(m, l1, 1, aE+476257, 2, f+v+-1, 17-v)
	a = m.M
	y = aF
	goto e
y:
	C = 17
	S = ap
B:
	aW = m.G1
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(aW+85823+base.I32_wrap_i64(S)&15))))
	*(*uint8)(unsafe.Add(a, uint32(g+C+-2))) = uint8(aX)
	D = C + -1
	ar = int64(uint64(S) >> 4)
	if ar != 0 {
		C = D
		S = ar
		goto B
	}
	aY = m.G1
	aZ = Fn786(m, o, 1, aY+476257, 2, g+D+-1, 17-D)
	a = m.M
	E = aZ
	goto f
x:
	ca = *(*int64)(unsafe.Add(a, uint32(aa)))
	A = 17
	R = ca
C:
	aS = m.G1
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(aS+477012+base.I32_wrap_i64(R)&15))))
	*(*uint8)(unsafe.Add(a, uint32(g+A+-2))) = uint8(aT)
	B = A + -1
	aq = int64(uint64(R) >> 4)
	if aq != 0 {
		A = B
		R = aq
		goto C
	}
	aU = m.G1
	aV = Fn786(m, o, 1, aU+476257, 2, g+B+-1, 17-B)
	a = m.M
	E = aV
	goto f
v:
	bg = m.G1
	bh = m.T0[p].(func(*base.Module, int32, int32, int32) int32)(m, j, bg+75102, 2)
	a = m.M
	if bh != 0 {
		c = e
		goto a
	}
	G = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(G)
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j
	bi = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bi + 521756
	cb = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cb
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + 20
	bj = Fn756(m, d, b+32)
	a = m.M
	if bj != 0 {
		c = G
		goto a
	}
	bk = m.G1
	bl = *(*int32)(unsafe.Add(a, uint32(b)+32))
	bm = *(*int32)(unsafe.Add(a, uint32(b)+36))
	bn = *(*int32)(unsafe.Add(a, uint32(bm)+12))
	bo = m.T0[bn].(func(*base.Module, int32, int32, int32) int32)(m, bl, bk+75099, 2)
	a = m.M
	if bo != 0 {
		c = G
		goto a
	}
	af = p
	ag = j
	goto w
u:
	al = 1
	bI = Fn806(m, l1, k, base.B2i32(J != 0), al)
	a = m.M
	if bI != 0 {
		c = al
		goto a
	}
	goto b
s:
	bw = m.G1
	bx = m.T0[H].(func(*base.Module, int32, int32, int32) int32)(m, q, bw+75102, 2)
	a = m.M
	if bx != 0 {
		c = e
		goto a
	}
	by = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(by)
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = q
	bz = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bz + 521756
	T = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = T
	aj = base.I32_wrap_i64(T)
	K = aj & 2097152
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + 20
	l = *(*float64)(unsafe.Add(a, uint32(d)+8))
	if aj&268435456 != 0 {
		goto D
	}
	at = base.F64_abs(l)
	if base.F64_ge(at, float64(1e+16)) != 0 {
		goto E
	}
	if base.F64_ne(l, float64(0))&base.F64_lt(at, float64(0.0001)) == 0 {
		goto F
	}
E:
	bA = Fn1521(m, b+32, l, base.B2i32(K != 0))
	a = m.M
	if bA != 0 {
		goto c
	}
g:
	bD = m.G1
	bE = *(*int32)(unsafe.Add(a, uint32(b)+32))
	bF = *(*int32)(unsafe.Add(a, uint32(b)+36))
	bG = *(*int32)(unsafe.Add(a, uint32(bF)+12))
	bH = m.T0[bG].(func(*base.Module, int32, int32, int32) int32)(m, bE, bD+75099, 2)
	a = m.M
	if bH == 0 {
		goto b
	}
	c = 1
	goto a
D:
	bC = Fn1012(m, b+32, l, base.B2i32(K != 0), base.I32_wrap_i64(int64(uint64(T)>>48)))
	a = m.M
	if bC != 0 {
		goto c
	}
	goto g
F:
	ak = 0
	bB = Fn806(m, b+32, l, base.B2i32(K != ak), 1)
	a = m.M
	if bB == ak {
		goto g
	}
	goto c
d:
	bZ = m.G1
	b0 = m.T0[s].(func(*base.Module, int32, int32, int32) int32)(m, h, bZ+209096, 1)
	a = m.M
	c = b0
	goto a
r:
	bR = m.G1
	bS = m.T0[s].(func(*base.Module, int32, int32, int32) int32)(m, h, bR+75102, 2)
	a = m.M
	if bS != 0 {
		c = e
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = h
	O = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+20)) = uint8(O)
	bT = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = b + 20
	bU = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bV = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bW = Fn783(m, bU, bV, b+32, bT+521756)
	a = m.M
	if bW != 0 {
		c = O
		goto a
	}
	bX = m.G1
	bY = Fn838(m, b+32, bX+75099, 2)
	a = m.M
	if bY != 0 {
		c = O
		goto a
	}
	goto d
	goto d
}
func Fn1648(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var aC, b, D, aD, aE, aF, J, r, aG, i, aH, s, E, aI, aJ, aK int32
	var K, aL, L, N, f, aM, O, P, t, aN, aO, aP, aQ, aR, u, Q int32
	var aS, R, c, aT, v, S, w, T, U, g, F, aU, aV, aW, V, aX int32
	var G, j, aY, aZ, a0, W, a1, a2, X, x, a3, k, a4, a5, Y, a6 int32
	var a7, y, a8, l, a9, ba, Z, bb, bc, z, bd, n, be, bf, H, I int32
	var aa, bg, ab, d, bh, bi, bj, ac, bk, bl, ad, ae, p, A, h, bm int32
	var o, bn, bo, af, bp, bq, e, br, bs, bt, ag, bu, bv, ah, ai, aj int32
	var ak, q, al, am, an, ao, B, ap, aq, bw, C, bx, ar, as, at, au int32
	var av, aw, ax, ay, az, aA int32
	var by, bz, bA, bB, bC, bD, bE, bF, bG, bH, bI, bJ, bK, bL, bM, bN int64
	var bO, bP, bQ, bR, bS, bT, bU, bV, bW, bX, bY, bZ, b0, b1, b2, b3 int64
	var b4, b5, b6, b7, b8, b9, ca, cb, aB int64
	aC = m.G0
	b = aC - 256
	m.G0 = b
	D = m.G1
	by = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+68)) = by
	aD = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = b + 255
	if aD != 2 {
		goto m
	}
	J = D + 505404
n:
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	Fn1112(m, b+104, r, J)
	a = m.M
	aG = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aG != 1 {
		goto o
	}
	bz = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bC
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
b:
	m.G0 = b + 256
	return
m:
	aE = m.G1
	aF = Fn272(m, aE+505400, b+64)
	a = m.M
	J = aF
	goto n
o:
	i = *(*int32)(unsafe.Add(a, uint32(b)+108))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = i
	Fn1426(m, b+104, b+8, l2, l3)
	a = m.M
	aH = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aH != 1 {
		goto p
	}
	bD = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bG
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
k:
	az = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < az {
		goto b
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aA
	if aA != 0 {
		goto b
	}
q:
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto b
p:
	s = *(*int32)(unsafe.Add(a, uint32(b)+108))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s
	E = m.G1
	bH = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+108)) = bH
	aI = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = b + 255
	if aI != 2 {
		goto r
	}
	K = E + 505516
s:
	aL = *(*int32)(unsafe.Add(a, uint32(K)))
	L = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = L
	N = m.Env.PyDict_GetItemRef(m, r, aL, b+104)
	a = m.M
	if N < L {
		goto t
	}
	if N == 0 {
		goto u
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f
	Fn1426(m, b+104, b+64, l2, l3)
	a = m.M
	aM = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aM == 0 {
		goto v
	}
	bI = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bL
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	O = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < O {
		goto a
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = P
	if P != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
a:
	ay = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(s))) = ay + -1
	if ay != 1 {
		goto k
	}
	Fn1372(m, b+12)
	a = m.M
	goto k
r:
	aJ = m.G1
	aK = Fn272(m, aJ+505512, b+104)
	a = m.M
	K = aK
	goto s
d:
	F = m.G1
	bU = *(*int64)(unsafe.Add(a, uint32(F)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+68)) = bU
	aU = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = b + 255
	if aU != 2 {
		goto w
	}
	V = F + 505420
x:
	Fn1112(m, b+104, r, V)
	a = m.M
	aX = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aX == 0 {
		goto y
	}
	bV = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bY
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
f:
	if g == 0 {
		goto a
	}
	ax = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = ax + -1
	if ax != 1 {
		goto a
	}
	Fn1372(m, b+16)
	a = m.M
	goto a
z:
	Fn193(m, t)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
v:
	w = *(*int32)(unsafe.Add(a, uint32(b)+108))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = w
	T = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < T {
		g = w
		goto d
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = U
	if U != 0 {
		g = w
		goto d
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	g = w
	goto d
u:
	S = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = S
	g = S
	goto d
t:
	t = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if t == 0 {
		goto A
	}
	aN = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(t)+4))
	aP = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[3])))
	if aP == 2 {
		goto B
	}
	Fn187(m, b+255)
	a = m.M
B:
	aQ = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[4])))
	if aO == aR {
		goto z
	}
	u = b + 216
	Q = 0
	aS = m.G0
	R = 48
	c = aS - R
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = t
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(Q)
	*(*uint8)(unsafe.Add(a, uint32(c)+36)) = uint8(Q)
	aT = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+47)) = uint8(aT)
	Fn3039(m, c+36, c+47)
	a = m.M
	bM = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(u)+24)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(u)+16)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(u))) = bP
	m.G0 = c + R
C:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	v = b + 216
	bQ = *(*int64)(unsafe.Add(a, uint32(v)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(v)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(v)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(v)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bT
	goto a
A:
	Fn189(m, b+216)
	a = m.M
	goto C
w:
	aV = m.G1
	aW = Fn272(m, aV+505416, b+64)
	a = m.M
	V = aW
	goto x
y:
	G = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(b)+108))
	bZ = *(*int64)(unsafe.Add(a, uint32(G)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+68)) = bZ
	aY = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = b + 255
	if aY != 2 {
		goto D
	}
	W = G + 505436
E:
	a1 = *(*int32)(unsafe.Add(a, uint32(W)))
	Fn1705(m, b+104, r, a1)
	a = m.M
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if a2 != 1 {
		goto F
	}
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = b3
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
e:
	av = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < av {
		goto f
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aw
	if aw != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto f
D:
	aZ = m.G1
	a0 = Fn272(m, aZ+505432, b+64)
	a = m.M
	W = a0
	goto E
F:
	X = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if X == 0 {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = X
c:
	an = m.G2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + 20
	aB = 32
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = base.I64_extend_i32_u(an+123)<<(uint(aB)%64) | base.I64_extend_i32_u(b+24)
	ao = m.G1
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = base.I64_extend_i32_u(an+8)<<(uint(aB)%64) | base.I64_extend_i32_u(ao+514924)
	Fn214(m, b+104|4, ao+30406, b+64)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 34
	B = m.Env.Malloc(m, int32(112))
	a = m.M
	if B == 0 {
		goto H
	}
	*(*int64)(unsafe.Add(a, uint32(B))) = 4294967297
	ap = 104
	base.MemoryCopy(m, B+8, b+ap, ap)
	aq = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = aq
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = B
	bw = m.G1
	C = *(*int32)(unsafe.Add(a, uint32(b)+20))
	bx = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[13])))
	if aq < bx {
		goto I
	}
	Fn224(m, C)
	a = m.M
g:
	at = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < at {
		goto b
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = au
	if au != 0 {
		goto b
	}
	goto q
G:
	x = m.G1
	a3 = m.G0
	k = a3 - 16
	m.G0 = k
	b4 = *(*int64)(unsafe.Add(a, uint32(x)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(k)+4)) = b4
	a4 = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(k))) = k + 15
	if a4 != 2 {
		goto J
	}
	Y = x + 505452
K:
	m.G0 = k + 16
	a6 = *(*int32)(unsafe.Add(a, uint32(Y)))
	Fn385(m, b+24, j, a6)
	a = m.M
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if a7 != 1 {
		goto L
	}
	y = m.G1
	a8 = m.G0
	l = a8 - 16
	m.G0 = l
	b5 = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(l)+4)) = b5
	a9 = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(l))) = l + 15
	if a9 != 2 {
		goto M
	}
	Z = y + 505468
N:
	m.G0 = l + 16
	bb = *(*int32)(unsafe.Add(a, uint32(Z)))
	Fn385(m, b+64, j, bb)
	a = m.M
	bc = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if bc == 0 {
		goto O
	}
	z = m.G1
	Fn437(m, b+64)
	a = m.M
	bd = m.G0
	n = bd - 16
	m.G0 = n
	b6 = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(n)+4)) = b6
	be = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(n))) = n + 15
	if be != 2 {
		goto P
	}
	H = z + 505500
Q:
	m.G0 = n + 16
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	aa = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aa {
		ab = I
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = aa + 1
	bg = *(*int32)(unsafe.Add(a, uint32(H)))
	ab = bg
R:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ab
h:
	Fn437(m, b+24)
	a = m.M
	goto c
J:
	a5 = Fn272(m, x+505448, k)
	a = m.M
	Y = a5
	goto K
O:
	A = m.G1
	h = *(*int32)(unsafe.Add(a, uint32(b)+68))
	bm = m.G0
	o = bm - 16
	m.G0 = o
	b7 = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(o)+4)) = b7
	bn = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(o))) = o + 15
	if bn != 2 {
		goto S
	}
	af = A + 505484
T:
	m.G0 = o + 16
	bp = *(*int32)(unsafe.Add(a, uint32(af)))
	Fn385(m, b+104, h, bp)
	a = m.M
	bq = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if bq != 1 {
		goto U
	}
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cb
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
i:
	aj = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aj {
		goto l
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ak
	if ak != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
l:
	Fn437(m, b+24)
	a = m.M
	goto e
L:
	d = *(*int32)(unsafe.Add(a, uint32(b)+28))
	bh = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(bh)+87)))
	if bi&16 != 0 {
		goto V
	}
	bj = m.G6
	ac = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < ac {
		goto W
	}
	bk = m.G6
	*(*int32)(unsafe.Add(a, uint32(bk))) = ac + 1
W:
	bl = m.G6
	Fn274(m, l0+8, d, bl)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	ad = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ad {
		goto e
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ae
	if ae != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto e
M:
	ba = Fn272(m, y+505464, l)
	a = m.M
	Z = ba
	goto N
P:
	bf = Fn272(m, z+505496, n)
	a = m.M
	H = bf
	goto Q
V:
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	if !(p < 1073741824) {
		*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = p + 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	if p == 1073741823 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = p
	if p != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto c
S:
	bo = Fn272(m, A+505480, o)
	a = m.M
	af = bo
	goto T
X:
	q = *(*int32)(unsafe.Add(a, uint32(e)))
	if q < 1073741824 {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
j:
	al = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < al {
		goto h
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = am
	if am != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto h
U:
	e = *(*int32)(unsafe.Add(a, uint32(b)+108))
	br = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(br)+87)))
	if bs&16 != 0 {
		goto X
	}
	bt = m.G6
	ag = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < ag {
		goto Z
	}
	bu = m.G6
	*(*int32)(unsafe.Add(a, uint32(bu))) = ag + 1
Z:
	bv = m.G6
	Fn274(m, l0+8, e, bv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	ah = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ah {
		goto i
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ai
	if ai != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto i
Y:
	*(*int32)(unsafe.Add(a, uint32(e))) = q + 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	if q == 1073741823 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = q
	if q != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto j
H:
	Fn2746(m, 112, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
I:
	ar = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ar {
		goto g
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = as
	if as != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	goto g
}
func Fn1659(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var ai, b, h, aj, ak, al, r, c, am, an, s, t, ao, ap, aq, u int32
	var d, v, w, x, i, ar, as, at, y, au, av, z, A, aw, e, B int32
	var C, D, ax, ay, j, E, az, aA, aB, aC, F, aD, aE, G, H, aF int32
	var aG, aH, k, I, aI, aJ, aK, aL, J, aM, aN, K, L, aO, aP, aQ int32
	var l, N, aR, aS, aT, aU, O, aV, aW, P, Q, aX, aY, aZ, n, R int32
	var a0, a1, a2, a3, S, T, a4, o, a5, a6, a7, f, a8, a9, ba, bb int32
	var bc, bd, be, bf, bg, bh, U, bi, bj, bk, bl, bm, bn, bo, bp, bq int32
	var br, bs, bt, V, bu int32
	var bv, bw, bx, by, p, W, X, Y, Z, aa, g, ab, ac, ad, bz, ae int64
	var bA, bB, bC, bD, bE, bF, bG, bH, bI, bJ, bK, bL, bM, bN, bO, bP int64
	var bQ, bR, bS, bT, bU, bV, bW, bX, bY, bZ, b0, b1, b2, q, af, ag int64
	var ah int64
	ai = m.G0
	b = ai - 368
	m.G0 = b
	h = m.G1
	bv = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+324)) = bv
	aj = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = b + 367
	if aj != 2 {
		goto e
	}
	r = h + 506684
f:
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	Fn1745(m, b+48, c, r)
	a = m.M
	am = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if am != 1 {
		goto g
	}
	bw = *(*int64)(unsafe.Add(a, uint32(b)+68))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+76))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = bx
	an = *(*int32)(unsafe.Add(a, uint32(b)+84))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = an
	s = int32(*(*uint16)(unsafe.Add(a, uint32(b)+65)))
	*(*uint16)(unsafe.Add(a, uint32(b)+280)) = uint16(s)
	t = int32(*(*uint8)(unsafe.Add(a, uint32(b)+67)))
	*(*uint8)(unsafe.Add(a, uint32(b)+282)) = uint8(t)
	by = *(*int64)(unsafe.Add(a, uint32(b)+56))
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(b)+64)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+19)) = uint8(t)
	*(*uint16)(unsafe.Add(a, uint32(l0)+17)) = uint16(s)
	*(*uint8)(unsafe.Add(a, uint32(l0)+16)) = uint8(ao)
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = by
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
a:
	m.G0 = b + 368
	return
e:
	ak = m.G1
	al = Fn272(m, ak+506680, b+320)
	a = m.M
	r = al
	goto f
g:
	ap = int32(*(*uint16)(unsafe.Add(a, uint32(b)+65)))
	*(*uint16)(unsafe.Add(a, uint32(b)+32)) = uint16(ap)
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(b)+67)))
	*(*uint8)(unsafe.Add(a, uint32(b)+34)) = uint8(aq)
	p = *(*int64)(unsafe.Add(a, uint32(b)+56))
	u = *(*int32)(unsafe.Add(a, uint32(b)+52))
	d = int32(*(*uint8)(unsafe.Add(a, uint32(b)+64)))
	if d == 2 {
		goto h
	}
	W = p & 4294967295
	v = 1
	X = base.I64_extend_i32_u(u)
	if d&v != 0 {
		goto i
	}
	Y = X*-86400 - W
	w = -1
	Z = Y
	aa = Y >> 63
j:
	g = 0
	m.Env.X__multi3(m, b, Z, aa, int64(1000000), g)
	a = m.M
	ab = *(*int64)(unsafe.Add(a, uint32(b)))
	ac = base.I64_extend_i32_s(w * base.I32_wrap_i64(int64(uint64(p)>>32)))
	ad = ab + ac
	bz = *(*int64)(unsafe.Add(a, uint32(b)+8))
	ae = bz + ac>>63 + base.I64_extend_i32_u(base.B2i32(uint64(ad) < uint64(ab)))
	if ae == g {
		goto k
	}
	x = base.B2i32(ae < g)
l:
	if x != 0 {
		goto m
	}
h:
	i = m.G1
	bA = *(*int64)(unsafe.Add(a, uint32(i)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+324)) = bA
	ar = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = b + 367
	if ar != 2 {
		goto n
	}
	y = i + 506748
o:
	Fn1745(m, b+48, c, y)
	a = m.M
	au = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if au == 0 {
		goto p
	}
	bB = *(*int64)(unsafe.Add(a, uint32(b)+68))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+76))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = bC
	av = *(*int32)(unsafe.Add(a, uint32(b)+84))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = av
	z = int32(*(*uint16)(unsafe.Add(a, uint32(b)+65)))
	*(*uint16)(unsafe.Add(a, uint32(b)+36)) = uint16(z)
	A = int32(*(*uint8)(unsafe.Add(a, uint32(b)+67)))
	*(*uint8)(unsafe.Add(a, uint32(b)+38)) = uint8(A)
	bD = *(*int64)(unsafe.Add(a, uint32(b)+56))
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(b)+64)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+19)) = uint8(A)
	*(*uint16)(unsafe.Add(a, uint32(l0)+17)) = uint16(z)
	*(*uint8)(unsafe.Add(a, uint32(l0)+16)) = uint8(aw)
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bD
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto a
c:
	q = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = q
	af = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+162)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+170)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+178)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+186)) = q
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = q
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = ah
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = ag
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = af
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto a
q:
	Fn2746(m, 8, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	ax = int32(*(*uint16)(unsafe.Add(a, uint32(b)+65)))
	*(*uint16)(unsafe.Add(a, uint32(b)+36)) = uint16(ax)
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(b)+67)))
	*(*uint8)(unsafe.Add(a, uint32(b)+38)) = uint8(ay)
	j = m.G1
	E = int32(*(*uint8)(unsafe.Add(a, uint32(b)+64)))
	bE = *(*int64)(unsafe.Add(a, uint32(b)+56))
	az = *(*int32)(unsafe.Add(a, uint32(b)+52))
	bF = *(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+324)) = bF
	aA = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = b + 367
	if aA != 2 {
		goto r
	}
	F = j + 506700
s:
	Fn1745(m, b+48, c, F)
	a = m.M
	aD = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if aD != 1 {
		goto t
	}
	bG = *(*int64)(unsafe.Add(a, uint32(b)+68))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+76))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = bH
	aE = *(*int32)(unsafe.Add(a, uint32(b)+84))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = aE
	G = int32(*(*uint16)(unsafe.Add(a, uint32(b)+65)))
	*(*uint16)(unsafe.Add(a, uint32(b)+40)) = uint16(G)
	H = int32(*(*uint8)(unsafe.Add(a, uint32(b)+67)))
	*(*uint8)(unsafe.Add(a, uint32(b)+42)) = uint8(H)
	bI = *(*int64)(unsafe.Add(a, uint32(b)+56))
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(b)+64)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+19)) = uint8(H)
	*(*uint16)(unsafe.Add(a, uint32(l0)+17)) = uint16(G)
	*(*uint8)(unsafe.Add(a, uint32(l0)+16)) = uint8(aF)
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bI
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto a
m:
	e = m.Env.Malloc(m, int32(8))
	a = m.M
	if e == 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 36
	B = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(B)
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = e
	C = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = C
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(B)
	*(*int32)(unsafe.Add(a, uint32(l0))) = C
	D = m.G1
	*(*int32)(unsafe.Add(a, uint32(e))) = D + 59810
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = D + 493488
	goto a
i:
	w = v
	Z = X*86400 + W
	aa = 0
	goto j
k:
	x = base.B2i32(ad == g)
	goto l
n:
	as = m.G1
	at = Fn272(m, as+506744, b+320)
	a = m.M
	y = at
	goto o
r:
	aB = m.G1
	aC = Fn272(m, aB+506696, b+320)
	a = m.M
	F = aC
	goto s
t:
	aG = int32(*(*uint16)(unsafe.Add(a, uint32(b)+65)))
	*(*uint16)(unsafe.Add(a, uint32(b)+40)) = uint16(aG)
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(b)+67)))
	*(*uint8)(unsafe.Add(a, uint32(b)+42)) = uint8(aH)
	k = m.G1
	I = int32(*(*uint8)(unsafe.Add(a, uint32(b)+64)))
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+56))
	aI = *(*int32)(unsafe.Add(a, uint32(b)+52))
	bK = *(*int64)(unsafe.Add(a, uint32(k)+uint32(_consts[50])))
	*(*int64)(unsafe.Add(a, uint32(b)+324)) = bK
	aJ = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[51])))
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = b + 367
	if aJ != 2 {
		goto u
	}
	J = k + 506716
v:
	Fn1745(m, b+48, c, J)
	a = m.M
	aM = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if aM != 1 {
		goto w
	}
	bL = *(*int64)(unsafe.Add(a, uint32(b)+68))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+76))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = bM
	aN = *(*int32)(unsafe.Add(a, uint32(b)+84))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = aN
	K = int32(*(*uint16)(unsafe.Add(a, uint32(b)+65)))
	*(*uint16)(unsafe.Add(a, uint32(b)+44)) = uint16(K)
	L = int32(*(*uint8)(unsafe.Add(a, uint32(b)+67)))
	*(*uint8)(unsafe.Add(a, uint32(b)+46)) = uint8(L)
	bN = *(*int64)(unsafe.Add(a, uint32(b)+56))
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(b)+64)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+19)) = uint8(L)
	*(*uint16)(unsafe.Add(a, uint32(l0)+17)) = uint16(K)
	*(*uint8)(unsafe.Add(a, uint32(l0)+16)) = uint8(aO)
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bN
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto a
u:
	aK = m.G1
	aL = Fn272(m, aK+506712, b+320)
	a = m.M
	J = aL
	goto v
w:
	aP = int32(*(*uint16)(unsafe.Add(a, uint32(b)+65)))
	*(*uint16)(unsafe.Add(a, uint32(b)+44)) = uint16(aP)
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+67)))
	*(*uint8)(unsafe.Add(a, uint32(b)+46)) = uint8(aQ)
	l = m.G1
	N = int32(*(*uint8)(unsafe.Add(a, uint32(b)+64)))
	bO = *(*int64)(unsafe.Add(a, uint32(b)+56))
	aR = *(*int32)(unsafe.Add(a, uint32(b)+52))
	bP = *(*int64)(unsafe.Add(a, uint32(l)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+324)) = bP
	aS = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = b + 367
	if aS != 2 {
		goto x
	}
	O = l + 506732
y:
	Fn1745(m, b+48, c, O)
	a = m.M
	aV = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if aV != 1 {
		goto z
	}
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+68))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b)+76))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = bR
	aW = *(*int32)(unsafe.Add(a, uint32(b)+84))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = aW
	P = int32(*(*uint16)(unsafe.Add(a, uint32(b)+65)))
	*(*uint16)(unsafe.Add(a, uint32(b)+280)) = uint16(P)
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(b)+67)))
	*(*uint8)(unsafe.Add(a, uint32(b)+282)) = uint8(Q)
	bS = *(*int64)(unsafe.Add(a, uint32(b)+56))
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(b)+64)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+19)) = uint8(Q)
	*(*uint16)(unsafe.Add(a, uint32(l0)+17)) = uint16(P)
	*(*uint8)(unsafe.Add(a, uint32(l0)+16)) = uint8(aX)
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bS
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto a
x:
	aT = m.G1
	aU = Fn272(m, aT+506728, b+320)
	a = m.M
	O = aU
	goto y
z:
	aY = int32(*(*uint16)(unsafe.Add(a, uint32(b)+65)))
	*(*uint16)(unsafe.Add(a, uint32(b)+28)) = uint16(aY)
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+67)))
	*(*uint8)(unsafe.Add(a, uint32(b)+30)) = uint8(aZ)
	n = m.G1
	R = int32(*(*uint8)(unsafe.Add(a, uint32(b)+64)))
	bT = *(*int64)(unsafe.Add(a, uint32(b)+56))
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	bU = *(*int64)(unsafe.Add(a, uint32(n)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+324)) = bU
	a1 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = b + 367
	if a1 != 2 {
		goto A
	}
	S = n + 502348
B:
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	Fn971(m, b+320, c, T)
	a = m.M
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+320)))
	if a4 != 1 {
		goto C
	}
	bV = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bY
	goto c
A:
	a2 = m.G1
	a3 = Fn272(m, a2+502344, b+320)
	a = m.M
	S = a3
	goto B
C:
	o = int32(*(*uint8)(unsafe.Add(a, uint32(b)+321)))
	if l2 == 0 {
		f = o
		goto d
	}
	if o&255 != 2 {
		f = o
		goto d
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(l2)))
	Fn971(m, b+280, a5, T)
	a = m.M
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+280)))
	if a6 != 0 {
		goto c
	}
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+281)))
	f = a7
d:
	if d != 2 {
		goto b
	}
	if E&255 != 2 {
		goto b
	}
	if I&255 != 2 {
		goto b
	}
	if N&255 != 2 {
		goto b
	}
	if R&255 != 2 {
		goto b
	}
	U = 255
D:
	Fn1743(m, b+240, l1, l2)
	a = m.M
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(b)+240)))
	if bi != 1 {
		goto E
	}
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = b2
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto a
b:
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+34)))
	*(*uint8)(unsafe.Add(a, uint32(b)+322)) = uint8(a8)
	a9 = int32(*(*uint16)(unsafe.Add(a, uint32(b)+32)))
	*(*uint16)(unsafe.Add(a, uint32(b)+320)) = uint16(a9)
	ba = int32(*(*uint16)(unsafe.Add(a, uint32(b)+36)))
	*(*uint16)(unsafe.Add(a, uint32(b)+280)) = uint16(ba)
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(b)+38)))
	*(*uint8)(unsafe.Add(a, uint32(b)+282)) = uint8(bb)
	bc = int32(*(*uint16)(unsafe.Add(a, uint32(b)+40)))
	*(*uint16)(unsafe.Add(a, uint32(b)+194)) = uint16(bc)
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(b)+42)))
	*(*uint8)(unsafe.Add(a, uint32(b)+196)) = uint8(bd)
	be = int32(*(*uint16)(unsafe.Add(a, uint32(b)+44)))
	*(*uint16)(unsafe.Add(a, uint32(b)+236)) = uint16(be)
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(b)+46)))
	*(*uint8)(unsafe.Add(a, uint32(b)+238)) = uint8(bf)
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(b)+30)))
	*(*uint8)(unsafe.Add(a, uint32(b)+234)) = uint8(bg)
	bh = int32(*(*uint16)(unsafe.Add(a, uint32(b)+28)))
	*(*uint16)(unsafe.Add(a, uint32(b)+232)) = uint16(bh)
	U = R
	goto D
E:
	bj = int32(*(*uint16)(unsafe.Add(a, uint32(b)+320)))
	*(*uint16)(unsafe.Add(a, uint32(b)+65)) = uint16(bj)
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(b)+322)))
	*(*uint8)(unsafe.Add(a, uint32(b)+67)) = uint8(bk)
	bl = int32(*(*uint16)(unsafe.Add(a, uint32(b)+280)))
	*(*uint16)(unsafe.Add(a, uint32(b)+81)) = uint16(bl)
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(b)+282)))
	*(*uint8)(unsafe.Add(a, uint32(b)+83)) = uint8(bm)
	bn = int32(*(*uint16)(unsafe.Add(a, uint32(b)+194)))
	*(*uint16)(unsafe.Add(a, uint32(b)+97)) = uint16(bn)
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(b)+196)))
	*(*uint8)(unsafe.Add(a, uint32(b)+99)) = uint8(bo)
	bp = int32(*(*uint16)(unsafe.Add(a, uint32(b)+236)))
	*(*uint16)(unsafe.Add(a, uint32(b)+113)) = uint16(bp)
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(b)+238)))
	*(*uint8)(unsafe.Add(a, uint32(b)+115)) = uint8(bq)
	br = int32(*(*uint8)(unsafe.Add(a, uint32(b)+234)))
	*(*uint8)(unsafe.Add(a, uint32(b)+131)) = uint8(br)
	bs = int32(*(*uint16)(unsafe.Add(a, uint32(b)+232)))
	*(*uint16)(unsafe.Add(a, uint32(b)+129)) = uint16(bs)
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(b)+241)))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bE
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bJ
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bO
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bT
	*(*uint8)(unsafe.Add(a, uint32(b)+133)) = uint8(bt)
	if f&255 == 2 {
		goto F
	}
	V = f
G:
	*(*uint8)(unsafe.Add(a, uint32(b)+132)) = uint8(V)
	*(*uint8)(unsafe.Add(a, uint32(b)+128)) = uint8(U)
	*(*uint8)(unsafe.Add(a, uint32(b)+112)) = uint8(N)
	*(*uint8)(unsafe.Add(a, uint32(b)+96)) = uint8(I)
	*(*uint8)(unsafe.Add(a, uint32(b)+80)) = uint8(E)
	*(*uint8)(unsafe.Add(a, uint32(b)+64)) = uint8(d)
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 49
	bu = Fn1052(m, b+48)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bu
	goto a
F:
	V = 0
	goto G
}
func Fn1665(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var ap, b, aq, ar, as, u, c, k, at, au, av, B, v, aw, ax, g int32
	var h, ay, p, az, C, aA, aB, aC, aD, aE, l, D, E, q, w, aF int32
	var aG, aH, F, aI, aJ, G, H, e, aK, I, J, n, K, aL, r, aM int32
	var aN, aO, aP, aQ, s, L, aR, N, d, aS, i, aT, j, x, O, aU int32
	var aV, aW, P, Q, f, y, aX, o, R, S, aY, aZ, a0, a1, T, U int32
	var a2, z, a3, a4, a5, t, V, a6, a7, W, a8, A, X, a9, ba, Y int32
	var bb, Z, aa, ab, ac, ad, bc, bd, ae, af, be, bf, ag, ah, ai, aj int32
	var bg, bh, ak, al, bi, bj, am, an int32
	var bk, bl, bm, bn, bo, bp, bq, br, bs, bt, bu, bv, bw, bx, by, bz int64
	var bA, bB, bC, bD, bE, bF, bG, bH, bI, ao, bJ, bK, bL, bM, bN, bO int64
	var bP, bQ, bR int64
	ap = m.G0
	b = ap - 304
	m.G0 = b
	Fn1110(m, b+32, l1)
	a = m.M
	aq = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if aq != 1 {
		goto m
	}
	bk = *(*int64)(unsafe.Add(a, uint32(b)+44))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+52))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+60))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = bm
	ar = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = ar
	as = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = as
a:
	m.G0 = b + 304
	return
m:
	u = m.G1
	c = *(*int32)(unsafe.Add(a, uint32(b)+40))
	k = *(*int32)(unsafe.Add(a, uint32(b)+36))
	bn = *(*int64)(unsafe.Add(a, uint32(u)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+220)) = bn
	at = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = b + 303
	if at != 2 {
		goto n
	}
	B = u + 508116
o:
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	aw = *(*int32)(unsafe.Add(a, uint32(B)))
	Fn961(m, b+32, v, aw)
	a = m.M
	ax = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if ax != 1 {
		goto p
	}
	bo = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = br
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
c:
	switch k & 255 {
	case 0:
		goto a
	case 1:
		goto q
	default:
	}
	bg = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[13])))
	if 0 < bh {
		goto r
	}
	Fn224(m, c)
	a = m.M
	goto a
n:
	au = m.G1
	av = Fn272(m, au+508112, b+216)
	a = m.M
	B = av
	goto o
p:
	g = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if g != 0 {
		goto s
	}
	q = 0
f:
	w = m.G1
	bv = *(*int64)(unsafe.Add(a, uint32(w)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+220)) = bv
	aF = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = b + 303
	if aF != 2 {
		goto t
	}
	F = w + 508148
u:
	Fn1112(m, b+32, v, F)
	a = m.M
	aI = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if aI == 0 {
		goto v
	}
	bw = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bz
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto c
h:
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto a
i:
	bO = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bR
	ac = 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = ad + -1
	if ad != ac {
		goto w
	}
	Fn1372(m, b+24)
	a = m.M
w:
	switch k & 255 {
	case 0:
		goto d
	case 1:
		goto x
	default:
	}
	bc = m.G1
	bd = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[13])))
	if 0 < bd {
		goto y
	}
	Fn224(m, c)
	a = m.M
d:
	if R == 0 {
		goto z
	}
	m.Env.Free(m, S)
	a = m.M
z:
	ai = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ai {
		goto a
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aj
	if aj != 0 {
		goto a
	}
	goto h
A:
	Fn193(m, r)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	ab = m.G1
	Fn217(m, ab+211140, 81, ab+515188)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
v:
	e = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	Fn1426(m, b+32, b+20, l2, l3)
	a = m.M
	aK = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if aK != 1 {
		goto B
	}
	bA = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bD
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	I = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < I {
		goto c
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = J
	if J != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto c
j:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	G = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < G {
		goto c
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = H
	if H != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto c
C:
	aJ = m.G1
	Fn973(m, l0+8, aJ+62166, 125)
	a = m.M
	goto j
s:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	h = m.Env.PyUnicode_AsUTF8AndSize(m, g, b+32)
	a = m.M
	if h == 0 {
		Fn239(m, b+144)
		a = m.M
		ay = *(*int32)(unsafe.Add(a, uint32(b)+144))
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = ay
		p = b + 148
		bs = *(*int64)(unsafe.Add(a, uint32(p)))
		*(*int64)(unsafe.Add(a, uint32(l0)+12)) = bs
		bt = *(*int64)(unsafe.Add(a, uint32(p)+8))
		*(*int64)(unsafe.Add(a, uint32(l0)+20)) = bt
		bu = *(*int64)(unsafe.Add(a, uint32(p)+16))
		*(*int64)(unsafe.Add(a, uint32(l0)+28)) = bu
		az = *(*int32)(unsafe.Add(a, uint32(p)+24))
		*(*int32)(unsafe.Add(a, uint32(l0)+36)) = az
		goto j
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 0
	switch C + -4 {
	case 0:
		goto D
	case 1:
		goto E
	default:
		goto e
	case 3:
		goto F
	}
g:
	D = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < D {
		q = l
		goto f
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = E
	if E != 0 {
		q = l
		goto f
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	q = l
	goto f
F:
	aD = *(*int32)(unsafe.Add(a, uint32(h)))
	aE = *(*int32)(unsafe.Add(a, uint32(h+3)))
	if aD^1634100580|(aE^1953264993) != 0 {
		goto e
	}
	if k&255 == 0 {
		goto C
	}
	l = 2
	goto g
D:
	aC = *(*int32)(unsafe.Add(a, uint32(h)))
	if aC != 1953066351 {
		goto e
	}
	l = 1
	goto g
E:
	aA = *(*int32)(unsafe.Add(a, uint32(h)))
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(h+4))))
	if aA^1936286066|(aB^101) != 0 {
		goto e
	}
	l = 0
	goto g
t:
	aG = m.G1
	aH = Fn272(m, aG+508144, b+216)
	a = m.M
	F = aH
	goto u
B:
	n = *(*int32)(unsafe.Add(a, uint32(b)+36))
	K = 0
	if k&255 != 1 {
		f = K
		goto b
	}
	aL = m.Env.PyObject_Hash(m, c)
	a = m.M
	if aL != -1 {
		f = K
		goto b
	}
	r = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if r == 0 {
		goto G
	}
	aM = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(r)+4))
	aO = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[3])))
	if aO == 2 {
		goto H
	}
	Fn187(m, b+303)
	a = m.M
H:
	aP = m.G1
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[4])))
	if aN == aQ {
		goto A
	}
	s = b + 264
	L = 0
	aR = m.G0
	N = 48
	d = aR - N
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = r
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(L)
	*(*uint8)(unsafe.Add(a, uint32(d)+36)) = uint8(L)
	aS = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+47)) = uint8(aS)
	Fn3039(m, d+36, d+47)
	a = m.M
	bE = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(s)+24)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(s)+16)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(s))) = bH
	m.G0 = d + N
I:
	i = 1
	aT = *(*int32)(unsafe.Add(a, uint32(b)+280))
	if aT == 0 {
		f = i
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+288))
	x = *(*int32)(unsafe.Add(a, uint32(b)+284))
	if x == 0 {
		goto J
	}
	O = *(*int32)(unsafe.Add(a, uint32(j)))
	if O == 0 {
		goto K
	}
	m.T0[O].(func(*base.Module, int32))(m, x)
	a = m.M
K:
	aU = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if aU == 0 {
		f = i
		goto b
	}
	m.Env.Free(m, x)
	a = m.M
	f = i
b:
	y = 8
	Fn1427(m, b+y, n+y)
	a = m.M
	bI = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bI
	aX = m.G2
	ao = base.I64_extend_i32_u(aX+y) << 32
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ao | base.I64_extend_i32_u(b+24)
	o = m.G1
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ao | base.I64_extend_i32_u(o+515204)
	Fn214(m, b+216, o+30406, b+32)
	a = m.M
	R = *(*int32)(unsafe.Add(a, uint32(b)+216))
	S = *(*int32)(unsafe.Add(a, uint32(b)+220))
	aY = *(*int32)(unsafe.Add(a, uint32(b)+224))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = n
	bJ = *(*int64)(unsafe.Add(a, uint32(o)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+220)) = bJ
	aZ = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = b + 303
	if aZ != 2 {
		goto L
	}
	T = o + 508132
M:
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	Fn971(m, b+216, v, U)
	a = m.M
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+216)))
	if a2 != 1 {
		goto N
	}
	bK = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bN
	goto i
G:
	Fn189(m, b+264)
	a = m.M
	goto I
J:
	aV = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[13])))
	if !(0 < aW) {
		Fn224(m, j)
		a = m.M
		f = i
		goto b
	}
	P = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < P {
		f = i
		goto b
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = Q
	if Q != 0 {
		f = i
		goto b
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	f = i
	goto b
L:
	a0 = m.G1
	a1 = Fn272(m, a0+508128, b+216)
	a = m.M
	T = a1
	goto M
N:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(b)+217)))
	if l2 == 0 {
		t = z
		goto k
	}
	if z&255 != 2 {
		t = z
		goto k
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(l2)))
	Fn971(m, b+176, a3, U)
	a = m.M
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+176)))
	if a4 != 0 {
		goto i
	}
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+177)))
	t = a5
k:
	V = 2
	a6 = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[62])))
	if a7 == V {
		goto O
	}
	Fn215(m, b+303)
	a = m.M
O:
	if t&255 == V {
		goto P
	}
	W = t
Q:
	a8 = m.G1
	A = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[63])))
	X = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < X {
		Y = A
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = X + 1
	a9 = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[63])))
	Y = ba
R:
	*(*uint8)(unsafe.Add(a, uint32(b)+66)) = uint8(q)
	*(*uint8)(unsafe.Add(a, uint32(b)+65)) = uint8(f)
	*(*uint8)(unsafe.Add(a, uint32(b)+64)) = uint8(W)
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aY
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 55
	bb = Fn1052(m, b+32)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bb
	Z = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Z {
		goto a
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aa
	if aa == 0 {
		goto h
	}
	goto a
P:
	W = 0
	goto Q
l:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto d
x:
	be = m.G1
	bf = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[13])))
	if 0 < bf {
		goto S
	}
	Fn224(m, c)
	a = m.M
	goto d
y:
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ae {
		goto d
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = af
	if af == 0 {
		goto l
	}
	goto d
S:
	ag = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ag {
		goto d
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ah
	if ah != 0 {
		goto d
	}
	goto l
q:
	bi = m.G1
	bj = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[13])))
	if 0 < bj {
		goto T
	}
	Fn224(m, c)
	a = m.M
	goto a
r:
	ak = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ak {
		goto a
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = al
	if al != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto a
T:
	am = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < am {
		goto a
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = an
	if an != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto a
}
func Fn1672(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var aU, b, aV, f, n, P, k, g, o, t, Q, u, aW, v, aX, aY int32
	var aZ, R, h, S, a0, w, a1, a2, a3, p, x, a4, a5, a6, T, a7 int32
	var a8, a9, ba, y, bb, U, bc, bd, be, V, bf, bg, z, W, bh, bi int32
	var bj, X, bk, bl, A, bm, B, l, bn, bo, bp, Y, bq, br, q, bs int32
	var Z, bt, i, bu, bv, aa, bw, bx, by, ab, C, j, bz, c, D, bA int32
	var bB, bC, ac, E, bD, bE, bF, ad, bG, bH, bI, bJ, ae, bK, bL, bM int32
	var r, af, ag, ah, bN, F, ai, G, bO, aj, ak, bP, d, al, bQ, am int32
	var an, ao, bR, ap, aq, ar, bS, as, at, au, bT, av, aw, e, ax, ay int32
	var bU, H, az, bV, I, J, aA, aB, K, aC, aD, L, aE, aF, aG, bW int32
	var bX, aH, aI int32
	var aJ, aK, aL, aM, aN, aO, bY, bZ, b0, b1, b2, b3, b4, b5, b6, b7 int64
	var b8, b9, ca, cb, cc, cd, ce, cf, cg, ch, ci, cj, ck, cl, cm, cn int64
	var co, cp, cq, cr, cs, ct, cu, cv, cw, cx, cy, cz, cA, cB, cC, cD int64
	var cE, cF, cG, cH, cI, cJ, cK, cL, cM, cN, cO, cP, cQ, cR, N, aP int64
	var aQ, aR, cS, O, cT, aS, aT, s int64
	aU = m.G0
	b = aU - 512
	m.G0 = b
	aV = m.G1
	Fn1752(m, b+120, l1, aV+42147, 3)
	a = m.M
	f = b + 136
	n = *(*int32)(unsafe.Add(a, uint32(b)+132))
	P = *(*int32)(unsafe.Add(a, uint32(b)+128))
	k = *(*int32)(unsafe.Add(a, uint32(b)+124))
	g = *(*int32)(unsafe.Add(a, uint32(b)+120))
	o = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if o != -1 {
		goto i
	}
	aJ = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = aK
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = aJ
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = aK
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = P
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
a:
	m.G0 = b + 512
	return
i:
	aL = *(*int64)(unsafe.Add(a, uint32(f)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(f)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = aO
	t = *(*int32)(unsafe.Add(a, uint32(b)+168))
	Q = *(*int32)(unsafe.Add(a, uint32(b)+172))
	bY = *(*int64)(unsafe.Add(a, uint32(b)+176))
	u = *(*int32)(unsafe.Add(a, uint32(b)+188))
	aW = *(*int32)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aO
	v = m.G1
	bZ = *(*int64)(unsafe.Add(a, uint32(v)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+124)) = bZ
	aX = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = b + 511
	if aX != 2 {
		goto j
	}
	R = v + 502348
k:
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	Fn971(m, b+120, h, S)
	a = m.M
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+120)))
	if a0 != 1 {
		goto l
	}
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = b3
m:
	N = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = N
	aP = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+50)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+58)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+66)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+74)) = N
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = N
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = aR
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = aQ
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aP
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
c:
	if o == 0 {
		goto n
	}
	m.Env.Free(m, u)
	a = m.M
n:
	if t == -1 {
		goto a
	}
	if k == 0 {
		goto e
	}
	if n == 0 {
		goto o
	}
	cS = *(*int64)(unsafe.Add(a, uint32(g)))
	I = g
	J = g + 8
	aA = n
	O = (cS ^ -1) & -9187201950435737472
p:
	if O != 0 {
		L = I
		aE = J
		s = O
		goto q
	}
	aB = I
	K = J
r:
	aC = K + 8
	aD = aB + -96
	cT = *(*int64)(unsafe.Add(a, uint32(K)))
	aS = -9187201950435737472
	aT = cT & aS
	if aT == aS {
		aB = aD
		K = aC
		goto r
	}
	L = aD
	aE = aC
	s = aT ^ -9187201950435737472
q:
	aF = 0
	aG = L + (aF-int32(uint32(base.I32_wrap_i64(base.I64_ctz(s)))>>3))*12
	bW = *(*int32)(unsafe.Add(a, uint32(aG+-12)))
	if bW == aF {
		goto s
	}
	bX = *(*int32)(unsafe.Add(a, uint32(aG+-8)))
	m.Env.Free(m, bX)
	a = m.M
s:
	aH = aA + -1
	if aH != 0 {
		I = L
		J = aE
		aA = aH
		O = (s + -1) & s
		goto p
	}
o:
	aI = k * 12 & -8
	if aI+k == -25 {
		goto e
	}
	m.Env.Free(m, g-aI+-16)
	a = m.M
e:
	if t == 0 {
		goto a
	}
	m.Env.Free(m, Q)
	a = m.M
	goto a
j:
	aY = m.G1
	aZ = Fn272(m, aY+502344, b+120)
	a = m.M
	R = aZ
	goto k
l:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(b)+121)))
	if l2 == 0 {
		p = w
		goto f
	}
	if w&255 != 2 {
		p = w
		goto f
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(l2)))
	Fn971(m, b+464, a1, S)
	a = m.M
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+464)))
	if a2 != 0 {
		goto m
	}
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+465)))
	p = a3
f:
	x = m.G1
	b4 = *(*int64)(unsafe.Add(a, uint32(x)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(a, uint32(b)+468)) = b4
	a4 = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = b + 511
	if a4 != 2 {
		goto t
	}
	T = x + 505324
u:
	a7 = *(*int32)(unsafe.Add(a, uint32(T)))
	Fn1123(m, b+120, h, a7)
	a = m.M
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if a8 != 1 {
		goto v
	}
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+132))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+140))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+148))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = b7
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+156))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = a9
	ba = *(*int32)(unsafe.Add(a, uint32(b)+128))
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = ba
	goto c
t:
	a5 = m.G1
	a6 = Fn272(m, a5+505320, b+464)
	a = m.M
	T = a6
	goto u
v:
	y = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(b)+128))
	U = *(*int32)(unsafe.Add(a, uint32(b)+124))
	b8 = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+124)) = b8
	bc = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = b + 511
	if bc != 2 {
		goto w
	}
	V = y + 505388
x:
	bf = *(*int32)(unsafe.Add(a, uint32(V)))
	Fn971(m, b+344, h, bf)
	a = m.M
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(b)+344)))
	if bg != 1 {
		goto y
	}
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cc
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto c
w:
	bd = m.G1
	be = Fn272(m, bd+505384, b+120)
	a = m.M
	V = be
	goto x
y:
	z = m.G1
	W = int32(*(*uint8)(unsafe.Add(a, uint32(b)+345)))
	cd = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+468)) = cd
	bh = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = b + 511
	if bh != 2 {
		goto z
	}
	X = z + 505340
A:
	bk = *(*int32)(unsafe.Add(a, uint32(X)))
	Fn1089(m, b+120, h, bk)
	a = m.M
	bl = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if bl != 1 {
		goto B
	}
	ce = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ch
	goto c
z:
	bi = m.G1
	bj = Fn272(m, bi+505336, b+464)
	a = m.M
	X = bj
	goto A
B:
	A = m.G1
	bm = *(*int32)(unsafe.Add(a, uint32(b)+132))
	B = *(*int32)(unsafe.Add(a, uint32(b)+128))
	l = *(*int32)(unsafe.Add(a, uint32(b)+124))
	ci = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(a, uint32(b)+124)) = ci
	bn = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[71])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = b + 511
	if bn != 2 {
		goto C
	}
	Y = A + 505356
D:
	bq = *(*int32)(unsafe.Add(a, uint32(Y)))
	Fn1753(m, b+384, h, bq)
	a = m.M
	br = int32(*(*uint16)(unsafe.Add(a, uint32(b)+384)))
	if br != 1 {
		goto E
	}
	cj = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cm
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	if uint32(l+-1) <= 4294967293 {
		goto g
	}
	goto c
C:
	bo = m.G1
	bp = Fn272(m, bo+505352, b+120)
	a = m.M
	Y = bp
	goto D
F:
	by = *(*int32)(unsafe.Add(a, uint32(b)+132))
	ab = *(*int32)(unsafe.Add(a, uint32(b)+128))
	C = *(*int32)(unsafe.Add(a, uint32(b)+124))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = g
	cs = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = cv
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bY
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = t
	j = b + 424
	bz = m.G0
	c = bz - 96
	m.G0 = c
	D = m.G1
	cw = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[74])))
	*(*int64)(unsafe.Add(a, uint32(c)+52)) = cw
	bA = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = c + 95
	if bA != 2 {
		goto G
	}
	ac = D + 503116
H:
	E = m.G1
	cx = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[76])))
	*(*int64)(unsafe.Add(a, uint32(c)+52)) = cx
	bD = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[77])))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = c + 95
	if bD != 2 {
		goto I
	}
	ad = E + 503132
J:
	bG = *(*int32)(unsafe.Add(a, uint32(ad)))
	bH = *(*int32)(unsafe.Add(a, uint32(l1)))
	bI = *(*int32)(unsafe.Add(a, uint32(ac)))
	Fn971(m, c+48, bH, bI)
	a = m.M
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+48)))
	if bJ != 1 {
		goto K
	}
	cy = *(*int64)(unsafe.Add(a, uint32(c)+80))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(c)+72))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(c)+64))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(c)+56))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = cB
L:
	cC = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(j)+32)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = cF
	ah = 1
M:
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(ah)
	m.G0 = c + 96
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(b)+424)))
	if bN != 1 {
		goto N
	}
	cG = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cJ
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	if o == 0 {
		goto O
	}
	m.Env.Free(m, u)
	a = m.M
O:
	Fn1504(m, b+120)
	a = m.M
	if 4294967293 < uint32(C+-1) {
		goto P
	}
	m.Env.Free(m, ab)
	a = m.M
P:
	if 4294967293 < uint32(l+-1) {
		goto a
	}
	m.Env.Free(m, B)
	a = m.M
	goto a
g:
	m.Env.Free(m, B)
	a = m.M
	goto c
E:
	q = m.G1
	bs = int32(*(*uint16)(unsafe.Add(a, uint32(b)+388)))
	Z = int32(*(*uint16)(unsafe.Add(a, uint32(b)+386)))
	bt = m.G0
	i = bt - 16
	m.G0 = i
	cn = *(*int64)(unsafe.Add(a, uint32(q)+uint32(_consts[72])))
	*(*int64)(unsafe.Add(a, uint32(i)+4)) = cn
	bu = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(i))) = i + 15
	if bu != 2 {
		goto Q
	}
	aa = q + 505372
R:
	m.G0 = i + 16
	bw = *(*int32)(unsafe.Add(a, uint32(aa)))
	Fn1089(m, b+120, h, bw)
	a = m.M
	bx = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if bx != 1 {
		goto F
	}
	co = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cr
	if 4294967293 < uint32(l+-1) {
		goto c
	}
	goto g
Q:
	bv = Fn272(m, q+505368, i)
	a = m.M
	aa = bv
	goto R
G:
	bB = m.G1
	bC = Fn272(m, bB+503112, c+48)
	a = m.M
	ac = bC
	goto H
I:
	bE = m.G1
	bF = Fn272(m, bE+503128, c+48)
	a = m.M
	ad = bF
	goto J
K:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(c)+49)))
	if ae != 2 {
		r = ae
		goto h
	}
	if l2 == 0 {
		r = 2
		goto h
	}
	bK = *(*int32)(unsafe.Add(a, uint32(l2)))
	Fn971(m, c+8, bK, bG)
	a = m.M
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if bL != 0 {
		goto L
	}
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	r = bM
h:
	af = 0
	if r&255 == 2 {
		goto S
	}
	ag = r
T:
	*(*uint8)(unsafe.Add(a, uint32(j)+1)) = uint8(ag)
	ah = af
	goto M
S:
	ag = af
	goto T
N:
	if p&255 == 2 {
		goto U
	}
	F = p
V:
	*(*uint8)(unsafe.Add(a, uint32(b)+336)) = uint8(F)
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = bb
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = U
	cK = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = cR
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(b)+425)))
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = l
	if W == 2 {
		goto W
	}
	G = W
X:
	*(*uint8)(unsafe.Add(a, uint32(b)+337)) = uint8(G)
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = bm
	*(*uint16)(unsafe.Add(a, uint32(b)+334)) = uint16(bs)
	*(*uint16)(unsafe.Add(a, uint32(b)+332)) = uint16(Z)
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = by
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = aW
	*(*uint8)(unsafe.Add(a, uint32(b)+338)) = uint8(ai)
	if U != 0 {
		goto d
	}
	if Z&65535 != 0 {
		goto d
	}
	bO = *(*int32)(unsafe.Add(a, uint32(b)+280))
	if bO != -1 {
		goto d
	}
	if G&1 != 0 {
		goto d
	}
	if l != -1 {
		goto d
	}
	if C != -1 {
		goto d
	}
	aj = 1
	ak = ai & aj
	bP = m.G0
	d = bP - 16
	m.G0 = d
	if F&aj != 0 {
		goto Y
	}
	if ak != 0 {
		goto Z
	}
	al = m.G1
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(al)+uint32(_consts[78]))))
	if bQ == 3 {
		e = al + 499896
		goto b
	}
	am = m.G1
	an = am + 499896
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = an
	Fn1056(m, am+499900, d+12)
	a = m.M
	e = an
b:
	m.G0 = d + 16
	ax = *(*int32)(unsafe.Add(a, uint32(e)))
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = ay + 1
	if ay < 0 {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	bU = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bU
	Fn1403(m, b+224)
	a = m.M
	goto a
U:
	F = 0
	goto V
W:
	G = 0
	goto X
d:
	H = 120
	az = Fn289(m, 8, H)
	a = m.M
	base.MemoryCopy(m, az, b+224, H)
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 61
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = az
	bV = Fn1052(m, b+H)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bV
	goto a
Y:
	if ak != 0 {
		goto ab
	}
	ar = m.G1
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(ar)+uint32(_consts[79]))))
	if bS == 3 {
		e = ar + 499904
		goto b
	}
	as = m.G1
	at = as + 499904
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = at
	Fn1056(m, as+499908, d+12)
	a = m.M
	e = at
	goto b
Z:
	ao = m.G1
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(ao)+uint32(_consts[80]))))
	if bR == 3 {
		e = ao + 499944
		goto b
	}
	ap = m.G1
	aq = ap + 499944
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aq
	Fn1056(m, ap+499948, d+12)
	a = m.M
	e = aq
	goto b
ab:
	au = m.G1
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(au)+uint32(_consts[81]))))
	if bT == 3 {
		e = au + 499952
		goto b
	}
	av = m.G1
	aw = av + 499952
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aw
	Fn1056(m, av+499956, d+12)
	a = m.M
	e = aw
	goto b
aa:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1991(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var aB, b, aC, aD, aE, y, aF, z, h, aG, A, aH, B, c, C, d int32
	var D, q, aI, aJ, i, aK, aL, aM, E, aN, F, j, aO, aP, aQ, aR int32
	var aS, k, G, aT, H, e, aU, I, J, aV, K, L, aW, aX, aY, N int32
	var aZ, a0, O, P, Q, l, a1, R, S, r, a2, a3, s, T, t, U int32
	var a4, a5, u, V, W, X, Y, v, Z, aa, a6, ab, a7, a8, ac, a9 int32
	var f, ba, ad, bb, g, bc, bd, ae, w, af, be, bf, bg, ag, bh, bi int32
	var bj, bk, n, ah, ai, o, p, x, aj, ak, al, am, an, ao, ap, aq int32
	var bl, bm, ar, as, at, au, bn, bo, av, aw int32
	var bp, bq, br, bs, bt, bu, bv, bw, bx, by, bz, bA, bB, bC, bD, bE int64
	var bF, bG, bH, bI, ax, ay, az, aA, bJ, bK, bL, bM, bN, bO, bP, bQ int64
	var bR, bS, bT, bU, bV, bW, bX, bY, bZ, b0, b1, b2, b3 int64
	aB = m.G0
	b = aB - 256
	m.G0 = b
	aC = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(aC)+87)))
	if aD&4 != 0 {
		goto r
	}
	aE = m.G16
	y = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < y {
		goto s
	}
	aF = m.G16
	*(*int32)(unsafe.Add(a, uint32(aF))) = y + 1
s:
	z = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 1073741823 < z {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = z + 1
t:
	h = m.Env.Malloc(m, int32(8))
	a = m.M
	if h == 0 {
		goto u
	}
	aG = m.G16
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = aG
	*(*int32)(unsafe.Add(a, uint32(h))) = l4
	A = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+100)) = uint8(A)
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+72)) = uint8(A)
	aH = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aH + 526372
v:
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aJ
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	i = b + 76
	bq = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(i)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(i)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = bs
	aK = *(*int32)(unsafe.Add(a, uint32(i)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = aK
a:
	bn = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[13])))
	if 0 < bo {
		goto w
	}
	Fn224(m, l4)
	a = m.M
b:
	m.G0 = b + 256
	return
f:
	m.Env.X_Py_Dealloc(m, l4)
	a = m.M
	goto b
c:
	at = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < at {
		goto a
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = au
	if au != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto a
i:
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto c
d:
	if l1 == 0 {
		goto e
	}
	bd = m.G15
	if d != bd {
		goto x
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < ae {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = ae + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = l3
	w = 0
	af = m.Env.PyObject_VectorcallMethod(m, l1, b+208, int32(-2147483647), w)
	a = m.M
	if af == w {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = af
	n = w
A:
	ah = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < ah {
		o = n
		goto g
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = ai
	if ai != 0 {
		o = n
		goto g
	}
	m.Env.X_Py_Dealloc(m, l1)
	a = m.M
	o = n
g:
	if o == 0 {
		goto B
	}
	bV = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bY
	Fn2039(m, b+104, b+208, l5)
	a = m.M
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bZ
	p = b + 112
	b0 = *(*int64)(unsafe.Add(a, uint32(p)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(p)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(p)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(p)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = b3
C:
	al = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < al {
		goto j
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = am
	if am != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
j:
	if l2&1 == 0 {
		goto a
	}
	goto c
D:
	ad = m.G1
	bb = m.G0
	g = bb - 32
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = 81
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = ad + 50028
	bc = 1
	*(*uint16)(unsafe.Add(a, uint32(g)+28)) = uint16(bc)
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = ad + 495412
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = g + 12
	Fn2771(m, g+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
E:
	Fn193(m, j)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
u:
	Fn2746(m, 8, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
F:
	aW = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(aW)+87)))
	if aX&32 != 0 {
		goto G
	}
	aY = m.G14
	N = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < N {
		goto H
	}
	aZ = m.G14
	*(*int32)(unsafe.Add(a, uint32(aZ))) = N + 1
H:
	a0 = m.G14
	Fn1982(m, l0, c, a0)
	a = m.M
	O = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < O {
		goto c
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = P
	if P == 0 {
		goto i
	}
	goto c
k:
	aN = *(*int32)(unsafe.Add(a, uint32(E)))
	F = m.Env.PyObject_GenericSetAttr(m, l3, aN, c)
	a = m.M
	if F != -1 {
		goto l
	}
	j = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if j == 0 {
		goto I
	}
	aO = m.G1
	aP = *(*int32)(unsafe.Add(a, uint32(j)+4))
	aQ = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[3])))
	if aQ == 2 {
		goto J
	}
	Fn187(m, b+255)
	a = m.M
J:
	aR = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[4])))
	if aP == aS {
		goto E
	}
	k = b + 216
	G = 0
	aT = m.G0
	H = 48
	e = aT - H
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = j
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+8)) = uint8(G)
	*(*uint8)(unsafe.Add(a, uint32(e)+36)) = uint8(G)
	aU = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+47)) = uint8(aU)
	Fn3039(m, e+36, e+47)
	a = m.M
	bt = *(*int64)(unsafe.Add(a, uint32(e)+32))
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(e)+24))
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(k))) = bw
	m.G0 = e + H
	bx = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bA
l:
	I = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < I {
		goto m
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = J
	if J != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
m:
	if F != -1 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	bB = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+212)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+220)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+228)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+236)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = bI
	aV = *(*int32)(unsafe.Add(a, uint32(b)+240))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = aV
	K = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < K {
		goto a
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = L
	if L != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto a
K:
	aL = m.G1
	aM = Fn272(m, aL+501848, b+208)
	a = m.M
	E = aM
	goto k
r:
	B = *(*int32)(unsafe.Add(a, uint32(l4+8)))
	if B != 2 {
		goto L
	}
	c = *(*int32)(unsafe.Add(a, uint32(l4)+16))
	C = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < C {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = C + 1
M:
	d = *(*int32)(unsafe.Add(a, uint32(l4)+20))
	D = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < D {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = D + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	if l2&1 != 0 {
		goto F
	}
	q = m.G1
	bp = *(*int64)(unsafe.Add(a, uint32(q)+uint32(_consts[82])))
	*(*int64)(unsafe.Add(a, uint32(b)+212)) = bp
	aI = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = b + 255
	if aI != 2 {
		goto K
	}
	E = q + 501852
	goto k
L:
	Fn586(m, b+72, B, 2)
	a = m.M
	goto v
I:
	Fn189(m, b+144)
	a = m.M
	goto l
G:
	Q = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Q {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = Q + 1
O:
	l = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if l != a1 {
		goto n
	}
	R = l
	S = c
P:
	if R == -1 {
		goto D
	}
	r = 0
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = r
	a2 = m.Env.PyDict_Next(m, S, b+12, b+176, b+208)
	a = m.M
	if a2 == r {
		goto Q
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = a3 + -1
	s = *(*int32)(unsafe.Add(a, uint32(b)+176))
	T = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < T {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = T + 1
R:
	t = *(*int32)(unsafe.Add(a, uint32(b)+208))
	U = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < U {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = U + 1
S:
	Fn2366(m, b+208, l3, s, t)
	a = m.M
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+208))
	if a4 == 0 {
		goto T
	}
	ax = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aA
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+212)) = aA
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = bJ
	*(*int64)(unsafe.Add(a, uint32(b)+220)) = az
	bK = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = bK
	*(*int64)(unsafe.Add(a, uint32(b)+228)) = ay
	bL = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = bL
	*(*int64)(unsafe.Add(a, uint32(b)+236)) = ax
	bM = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = bM
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+240))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = a5
	u = *(*int32)(unsafe.Add(a, uint32(b)+8))
	V = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < V {
		goto o
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = W
	if W != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
o:
	X = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < X {
		goto c
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = Y
	if Y != 0 {
		goto c
	}
	goto i
n:
	ac = m.G1
	a9 = m.G0
	f = a9 - 32
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = 81
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = ac + 50068
	ba = 1
	*(*uint16)(unsafe.Add(a, uint32(f)+28)) = uint16(ba)
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = ac + 495428
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = f + 12
	Fn2771(m, f+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
T:
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	ab = *(*int32)(unsafe.Add(a, uint32(b)+8))
	a7 = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	if a6 != a7 {
		goto n
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	R = a8
	S = ab
	goto P
Q:
	v = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < Z {
		goto d
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aa
	if aa != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	goto d
e:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	an = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < an {
		goto p
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ao
	if ao != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
p:
	if l2&1 == 0 {
		goto h
	}
	ap = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ap {
		goto h
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aq
	if aq != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
h:
	bl = m.G1
	bm = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[13])))
	if 0 < bm {
		goto U
	}
	Fn224(m, l4)
	a = m.M
	goto b
q:
	bR = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bU
	n = 1
	goto A
V:
	bN = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bQ
	goto q
W:
	Fn2367(m, b+24, l3, l1, d)
	a = m.M
	bk = *(*int32)(unsafe.Add(a, uint32(b)+24))
	o = bk
	goto g
z:
	Fn286(m, b+208)
	a = m.M
	bj = *(*int32)(unsafe.Add(a, uint32(b)+208))
	if bj != 0 {
		goto V
	}
	Fn189(m, b+176)
	a = m.M
	goto q
x:
	be = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(be)+87)))
	if bf&4 != 0 {
		goto W
	}
	bg = m.G16
	ag = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < ag {
		goto X
	}
	bh = m.G16
	*(*int32)(unsafe.Add(a, uint32(bh))) = ag + 1
X:
	bi = m.G16
	Fn1982(m, l0, d, bi)
	a = m.M
	goto C
B:
	x = *(*int32)(unsafe.Add(a, uint32(b)+28))
	aj = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aj {
		goto e
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = ak
	if ak != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	goto e
U:
	ar = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 1073741823 < ar {
		goto b
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(l4))) = as
	if as != 0 {
		goto b
	}
	goto f
w:
	av = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 1073741823 < av {
		goto b
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(l4))) = aw
	if aw != 0 {
		goto b
	}
	goto f
	goto f
}
func Fn2008(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var aV, b, E, aW, aX, aY, L, aZ, l, N, d, r, a0, a1, a2, a3 int32
	var a4, s, O, a5, P, e, a6, Q, R, a7, a8, a9, ba, S, bb, T int32
	var t, bc, U, bd, V, k, W, c, be, bf, bg, X, bh, Y, u, bi int32
	var Z, bj, aa, ab, ac, i, ad, ae, af, ag, ah, v, ai, F, aj, ak int32
	var G, al, g, am, bk, bl, an, ao, ap, aq, bm, ar, as, at, au, av int32
	var aw, ax, w, bn, bo, bp, bq, br, x, ay, bs, az, f, bt, bu, n int32
	var H, aA, bv, bw, bx, aB, aC, by, bz, bA, aD, aE, aF, aG, aH, aI int32
	var aJ, aK int32
	var bB, bC, bD, bE, bF, bG, bH, bI, bJ, bK, bL, bM, bN, bO, bP, bQ int64
	var bR, j, bS, bT, bU, bV, o, bW, bX, bY, bZ, b0, b1, b2, b3, h int64
	var p, b4, b5, b6, b7, b8, b9, ca, cb, cc, cd, ce, cf, I, q, y int64
	var z, J, K, aL, aM, aN, aO, cg, aP, aQ, aR, aS, aT, aU, A, B int64
	var C, D int64
	_ = bA
	aV = m.G0
	b = aV - 208
	m.G0 = b
	E = m.G1
	bB = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(a, uint32(b)+164)) = bB
	aW = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = b + 207
	if aW != 2 {
		goto r
	}
	L = E + 503228
s:
	aZ = *(*int32)(unsafe.Add(a, uint32(l1)))
	l = *(*int32)(unsafe.Add(a, uint32(L)))
	N = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < N {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = N + 1
t:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = aZ
	d = m.Env.PyObject_VectorcallMethod(m, l, b+160, int32(-2147483647), int32(0))
	a = m.M
	if d != 0 {
		goto g
	}
	r = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if r == 0 {
		goto u
	}
	a0 = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(r)+4))
	a2 = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[3])))
	if a2 == 2 {
		goto v
	}
	Fn187(m, b+207)
	a = m.M
v:
	a3 = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[4])))
	if a1 == a4 {
		goto w
	}
	s = b + 168
	O = 0
	a5 = m.G0
	P = 48
	e = a5 - P
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = r
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+8)) = uint8(O)
	*(*uint8)(unsafe.Add(a, uint32(e)+36)) = uint8(O)
	a6 = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+47)) = uint8(a6)
	Fn3039(m, e+36, e+47)
	a = m.M
	bC = *(*int64)(unsafe.Add(a, uint32(e)+32))
	*(*int64)(unsafe.Add(a, uint32(s)+24)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(e)+24))
	*(*int64)(unsafe.Add(a, uint32(s)+16)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(s))) = bF
	m.G0 = e + P
	bG = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bJ
g:
	Q = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < Q {
		goto h
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = R
	if R != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
h:
	if d != 0 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	bK = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+164)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+172)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+180)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+188)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = bR
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+192))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = a7
a:
	m.G0 = b + 208
	return
r:
	aX = m.G1
	aY = Fn272(m, aX+503224, b+160)
	a = m.M
	L = aY
	goto s
w:
	Fn193(m, r)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
u:
	Fn189(m, b+128)
	a = m.M
	goto g
x:
	a8 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(a8)+87)))
	if a9&4 != 0 {
		goto y
	}
	ba = m.G16
	S = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < S {
		goto z
	}
	bb = m.G16
	*(*int32)(unsafe.Add(a, uint32(bb))) = S + 1
z:
	T = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < T {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = T + 1
A:
	t = m.Env.Malloc(m, int32(8))
	a = m.M
	if t == 0 {
		goto B
	}
	bc = m.G16
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = bc
	*(*int32)(unsafe.Add(a, uint32(t))) = d
	U = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+44)) = uint8(U)
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+16)) = uint8(U)
	bd = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bd + 526372
e:
	bS = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bS
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	F = b + 24
	bT = *(*int64)(unsafe.Add(a, uint32(F)))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(F)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(F)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = bV
	aj = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aj {
		goto a
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ak
	if ak != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto a
i:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto a
f:
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = D
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = A
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = C
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = B
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	aH = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aH {
		goto j
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aI
	if aI != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
j:
	aJ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aJ {
		goto a
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aK
	if aK != 0 {
		goto a
	}
	goto i
C:
	aS = p + j
	if j == h {
		goto D
	}
	aT = aS
E:
	aU = 0
	A = aU
	B = aU
	C = aS
	D = aT
	goto f
c:
	aD = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aD {
		goto k
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aE
	if aE != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
k:
	aF = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aF {
		goto a
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aG
	if aG == 0 {
		goto i
	}
	goto a
d:
	aw = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aw {
		goto l
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ax
	if ax != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
l:
	p = m.Env.PyLong_AsLongLong(m, i)
	a = m.M
	if p != -1 {
		goto F
	}
	w = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if w == 0 {
		goto m
	}
	bn = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(w)+4))
	bp = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[3])))
	if bp == 2 {
		goto G
	}
	Fn187(m, b+207)
	a = m.M
G:
	bq = m.G1
	br = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[4])))
	if bo != br {
		goto H
	}
	Fn193(m, w)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
I:
	Fn2746(m, 8, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
B:
	Fn2746(m, 8, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
J:
	G = v<<2 + c + 12
	al = v
	o = 0
K:
	g = *(*int32)(unsafe.Add(a, uint32(G)))
	am = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < am {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = am + 1
L:
	Fn812(m, b+48, g)
	a = m.M
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(b)+48)))
	if bk == 0 {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	bW = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+164)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+172)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+180)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+188)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = b3
	bl = *(*int32)(unsafe.Add(a, uint32(b)+192))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = bl
	an = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < an {
		goto n
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ao
	if ao != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
n:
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
y:
	V = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if V != 3 {
		goto N
	}
	k = *(*int32)(unsafe.Add(a, uint32(d)+16))
	W = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < W {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = W + 1
O:
	c = *(*int32)(unsafe.Add(a, uint32(d)+20))
	be = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(be)+87)))
	if bf&4 != 0 {
		goto P
	}
	bg = m.G16
	X = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < X {
		goto Q
	}
	bh = m.G16
	*(*int32)(unsafe.Add(a, uint32(bh))) = X + 1
Q:
	Y = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Y {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = Y + 1
R:
	u = m.Env.Malloc(m, int32(8))
	a = m.M
	if u == 0 {
		goto I
	}
	bi = m.G16
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = bi
	*(*int32)(unsafe.Add(a, uint32(u))) = c
	Z = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+44)) = uint8(Z)
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+16)) = uint8(Z)
	bj = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bj + 526372
	aa = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aa {
		goto e
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ab
	if ab != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	goto e
N:
	Fn586(m, b+16, V, 3)
	a = m.M
	goto e
P:
	ac = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ac {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ac + 1
S:
	i = *(*int32)(unsafe.Add(a, uint32(d)+24))
	ad = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ad {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = ad + 1
T:
	ae = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ae {
		goto o
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = af
	if af != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
o:
	ag = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ag {
		goto p
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ah
	if ah != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
p:
	v = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ai = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ai {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ai + 1
U:
	j = base.I64_extend_i32_u(v)
	if v != 0 {
		goto J
	}
	h = 0
	goto d
V:
	au = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < au {
		h = o
		goto d
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = av
	if av != 0 {
		h = o
		goto d
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	h = o
	goto d
W:
	h = j
	goto d
M:
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(b)+49)))
	if bm != 0 {
		goto V
	}
	ar = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ar {
		goto q
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = as
	if as != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
q:
	at = al + -1
	if at != 0 {
		G = G + -4
		al = at
		o = o + 1
		goto K
	}
	goto W
X:
	aO = -1
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = aO
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	cg = int64(*(*uint8)(unsafe.Add(a, uint32(b)+89)))
	aP = 0 - cg
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aP
	bA = base.B2i32(j == h)
	if j == h {
		goto Y
	}
	aQ = aO
Z:
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = aQ
	if j == h {
		goto aa
	}
	aR = aP
ab:
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = aR
	goto c
m:
	I = 0
	q = I - p
	if uint64(q) < uint64(j) {
		goto ac
	}
	y = q
ad:
	if j == h {
		A = I
		B = q
		C = y
		D = 1
		goto f
	}
	z = j - h
	J = p + h
	if -1 < J {
		goto ae
	}
	K = 0 - J
	if uint64(K) < uint64(z) {
		goto af
	}
	aL = K
ag:
	A = K
	B = q
	C = y
	D = aL
	goto f
F:
	if -1 < p {
		goto C
	}
	goto m
H:
	x = b + 168
	ay = 0
	bs = m.G0
	az = 48
	f = bs - az
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = w
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+8)) = uint8(ay)
	*(*uint8)(unsafe.Add(a, uint32(f)+36)) = uint8(ay)
	bt = 1
	*(*uint8)(unsafe.Add(a, uint32(f)+47)) = uint8(bt)
	Fn3039(m, f+36, f+47)
	a = m.M
	b4 = *(*int64)(unsafe.Add(a, uint32(f)+32))
	*(*int64)(unsafe.Add(a, uint32(x)+24)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(f)+24))
	*(*int64)(unsafe.Add(a, uint32(x)+16)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(f)+16))
	*(*int64)(unsafe.Add(a, uint32(x)+8)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(x))) = b7
	m.G0 = f + az
	bu = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if bu == 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+192))
	H = *(*int32)(unsafe.Add(a, uint32(b)+188))
	if H == 0 {
		goto ah
	}
	aA = *(*int32)(unsafe.Add(a, uint32(n)))
	if aA == 0 {
		goto ai
	}
	m.T0[aA].(func(*base.Module, int32))(m, H)
	a = m.M
ai:
	bv = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if bv == 0 {
		goto b
	}
	m.Env.Free(m, H)
	a = m.M
b:
	Fn1244(m, b+88, i)
	a = m.M
	by = int32(*(*uint8)(unsafe.Add(a, uint32(b)+88)))
	if by == 0 {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+164)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+172)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+180)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+188)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = cf
	bz = *(*int32)(unsafe.Add(a, uint32(b)+192))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = bz
	goto c
ah:
	bw = m.G1
	bx = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[13])))
	if !(0 < bx) {
		Fn224(m, n)
		a = m.M
		goto b
	}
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
ac:
	y = j
	goto ad
ae:
	aM = z + J
	if uint64(aM) < uint64(z) {
		goto aj
	}
	aN = aM
ak:
	A = I
	B = q
	C = y
	D = aN
	goto f
af:
	aL = z
	goto ag
aj:
	aN = -1
	goto ak
Y:
	aQ = 1
	goto Z
aa:
	aR = 0
	goto ab
D:
	aT = 1
	goto E
}
func Fn2198(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var aB, b, aC, aD, aE, y, aF, z, h, aG, A, aH, B, c, C, d int32
	var D, q, aI, aJ, i, aK, aL, aM, E, aN, F, j, aO, aP, aQ, aR int32
	var aS, k, G, aT, H, e, aU, I, J, aV, K, L, aW, aX, aY, N int32
	var aZ, a0, O, P, Q, l, a1, R, S, r, a2, a3, s, T, t, U int32
	var a4, a5, u, V, W, X, Y, v, Z, aa, a6, ab, a7, a8, ac, a9 int32
	var f, ba, ad, bb, g, bc, bd, ae, w, af, be, bf, bg, ag, bh, bi int32
	var bj, bk, n, ah, ai, o, p, x, aj, ak, al, am, an, ao, ap, aq int32
	var bl, bm, ar, as, at, au, bn, bo, av, aw int32
	var bp, bq, br, bs, bt, bu, bv, bw, bx, by, bz, bA, bB, bC, bD, bE int64
	var bF, bG, bH, bI, ax, ay, az, aA, bJ, bK, bL, bM, bN, bO, bP, bQ int64
	var bR, bS, bT, bU, bV, bW, bX, bY, bZ, b0, b1, b2, b3 int64
	aB = m.G0
	b = aB - 256
	m.G0 = b
	aC = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(aC)+87)))
	if aD&4 != 0 {
		goto r
	}
	aE = m.G16
	y = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < y {
		goto s
	}
	aF = m.G16
	*(*int32)(unsafe.Add(a, uint32(aF))) = y + 1
s:
	z = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 1073741823 < z {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = z + 1
t:
	h = m.Env.Malloc(m, int32(8))
	a = m.M
	if h == 0 {
		goto u
	}
	aG = m.G16
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = aG
	*(*int32)(unsafe.Add(a, uint32(h))) = l4
	A = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+100)) = uint8(A)
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+72)) = uint8(A)
	aH = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aH + 526372
v:
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aJ
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	i = b + 76
	bq = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(i)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(i)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = bs
	aK = *(*int32)(unsafe.Add(a, uint32(i)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = aK
a:
	bn = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[13])))
	if 0 < bo {
		goto w
	}
	Fn224(m, l4)
	a = m.M
b:
	m.G0 = b + 256
	return
f:
	m.Env.X_Py_Dealloc(m, l4)
	a = m.M
	goto b
c:
	at = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < at {
		goto a
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = au
	if au != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto a
i:
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto c
d:
	if l1 == 0 {
		goto e
	}
	bd = m.G15
	if d != bd {
		goto x
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < ae {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = ae + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = l3
	w = 0
	af = m.Env.PyObject_VectorcallMethod(m, l1, b+208, int32(-2147483647), w)
	a = m.M
	if af == w {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = af
	n = w
A:
	ah = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < ah {
		o = n
		goto g
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = ai
	if ai != 0 {
		o = n
		goto g
	}
	m.Env.X_Py_Dealloc(m, l1)
	a = m.M
	o = n
g:
	if o == 0 {
		goto B
	}
	bV = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bY
	Fn2192(m, b+104, b+208, l5)
	a = m.M
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bZ
	p = b + 112
	b0 = *(*int64)(unsafe.Add(a, uint32(p)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(p)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(p)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(p)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = b3
C:
	al = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < al {
		goto j
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = am
	if am != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
j:
	if l2&1 == 0 {
		goto a
	}
	goto c
D:
	ad = m.G1
	bb = m.G0
	g = bb - 32
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = 81
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = ad + 50028
	bc = 1
	*(*uint16)(unsafe.Add(a, uint32(g)+28)) = uint16(bc)
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = ad + 495412
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = g + 12
	Fn2771(m, g+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
E:
	Fn193(m, j)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
u:
	Fn2746(m, 8, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
F:
	aW = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(aW)+87)))
	if aX&32 != 0 {
		goto G
	}
	aY = m.G14
	N = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < N {
		goto H
	}
	aZ = m.G14
	*(*int32)(unsafe.Add(a, uint32(aZ))) = N + 1
H:
	a0 = m.G14
	Fn1982(m, l0, c, a0)
	a = m.M
	O = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < O {
		goto c
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = P
	if P == 0 {
		goto i
	}
	goto c
k:
	aN = *(*int32)(unsafe.Add(a, uint32(E)))
	F = m.Env.PyObject_GenericSetAttr(m, l3, aN, c)
	a = m.M
	if F != -1 {
		goto l
	}
	j = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if j == 0 {
		goto I
	}
	aO = m.G1
	aP = *(*int32)(unsafe.Add(a, uint32(j)+4))
	aQ = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[3])))
	if aQ == 2 {
		goto J
	}
	Fn187(m, b+255)
	a = m.M
J:
	aR = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[4])))
	if aP == aS {
		goto E
	}
	k = b + 216
	G = 0
	aT = m.G0
	H = 48
	e = aT - H
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = j
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+8)) = uint8(G)
	*(*uint8)(unsafe.Add(a, uint32(e)+36)) = uint8(G)
	aU = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+47)) = uint8(aU)
	Fn3039(m, e+36, e+47)
	a = m.M
	bt = *(*int64)(unsafe.Add(a, uint32(e)+32))
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(e)+24))
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(k))) = bw
	m.G0 = e + H
	bx = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bA
l:
	I = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < I {
		goto m
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = J
	if J != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
m:
	if F != -1 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	bB = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+212)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+220)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+228)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+236)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = bI
	aV = *(*int32)(unsafe.Add(a, uint32(b)+240))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = aV
	K = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < K {
		goto a
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = L
	if L != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto a
K:
	aL = m.G1
	aM = Fn272(m, aL+501848, b+208)
	a = m.M
	E = aM
	goto k
r:
	B = *(*int32)(unsafe.Add(a, uint32(l4+8)))
	if B != 2 {
		goto L
	}
	c = *(*int32)(unsafe.Add(a, uint32(l4)+16))
	C = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < C {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = C + 1
M:
	d = *(*int32)(unsafe.Add(a, uint32(l4)+20))
	D = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < D {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = D + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	if l2&1 != 0 {
		goto F
	}
	q = m.G1
	bp = *(*int64)(unsafe.Add(a, uint32(q)+uint32(_consts[82])))
	*(*int64)(unsafe.Add(a, uint32(b)+212)) = bp
	aI = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = b + 255
	if aI != 2 {
		goto K
	}
	E = q + 501852
	goto k
L:
	Fn586(m, b+72, B, 2)
	a = m.M
	goto v
I:
	Fn189(m, b+144)
	a = m.M
	goto l
G:
	Q = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Q {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = Q + 1
O:
	l = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if l != a1 {
		goto n
	}
	R = l
	S = c
P:
	if R == -1 {
		goto D
	}
	r = 0
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = r
	a2 = m.Env.PyDict_Next(m, S, b+12, b+176, b+208)
	a = m.M
	if a2 == r {
		goto Q
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = a3 + -1
	s = *(*int32)(unsafe.Add(a, uint32(b)+176))
	T = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < T {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = T + 1
R:
	t = *(*int32)(unsafe.Add(a, uint32(b)+208))
	U = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < U {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = U + 1
S:
	Fn2366(m, b+208, l3, s, t)
	a = m.M
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+208))
	if a4 == 0 {
		goto T
	}
	ax = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aA
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+212)) = aA
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = bJ
	*(*int64)(unsafe.Add(a, uint32(b)+220)) = az
	bK = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = bK
	*(*int64)(unsafe.Add(a, uint32(b)+228)) = ay
	bL = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = bL
	*(*int64)(unsafe.Add(a, uint32(b)+236)) = ax
	bM = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = bM
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+240))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = a5
	u = *(*int32)(unsafe.Add(a, uint32(b)+8))
	V = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < V {
		goto o
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = W
	if W != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
o:
	X = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < X {
		goto c
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = Y
	if Y != 0 {
		goto c
	}
	goto i
n:
	ac = m.G1
	a9 = m.G0
	f = a9 - 32
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = 81
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = ac + 50068
	ba = 1
	*(*uint16)(unsafe.Add(a, uint32(f)+28)) = uint16(ba)
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = ac + 495428
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = f + 12
	Fn2771(m, f+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
T:
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	ab = *(*int32)(unsafe.Add(a, uint32(b)+8))
	a7 = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	if a6 != a7 {
		goto n
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	R = a8
	S = ab
	goto P
Q:
	v = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < Z {
		goto d
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aa
	if aa != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	goto d
e:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	an = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < an {
		goto p
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ao
	if ao != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
p:
	if l2&1 == 0 {
		goto h
	}
	ap = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ap {
		goto h
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aq
	if aq != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
h:
	bl = m.G1
	bm = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[13])))
	if 0 < bm {
		goto U
	}
	Fn224(m, l4)
	a = m.M
	goto b
q:
	bR = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bU
	n = 1
	goto A
V:
	bN = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bQ
	goto q
W:
	Fn2367(m, b+24, l3, l1, d)
	a = m.M
	bk = *(*int32)(unsafe.Add(a, uint32(b)+24))
	o = bk
	goto g
z:
	Fn286(m, b+208)
	a = m.M
	bj = *(*int32)(unsafe.Add(a, uint32(b)+208))
	if bj != 0 {
		goto V
	}
	Fn189(m, b+176)
	a = m.M
	goto q
x:
	be = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(be)+87)))
	if bf&4 != 0 {
		goto W
	}
	bg = m.G16
	ag = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < ag {
		goto X
	}
	bh = m.G16
	*(*int32)(unsafe.Add(a, uint32(bh))) = ag + 1
X:
	bi = m.G16
	Fn1982(m, l0, d, bi)
	a = m.M
	goto C
B:
	x = *(*int32)(unsafe.Add(a, uint32(b)+28))
	aj = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aj {
		goto e
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = ak
	if ak != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	goto e
U:
	ar = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 1073741823 < ar {
		goto b
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(l4))) = as
	if as != 0 {
		goto b
	}
	goto f
w:
	av = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 1073741823 < av {
		goto b
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(l4))) = aw
	if aw != 0 {
		goto b
	}
	goto f
	goto f
}
func Fn2268(m *base.Module, l0 int32) int32 {
	a := m.M
	var aH, b, aI, t, G, aJ, j, aK, i, k, aL, H, I, aM, aN, J int32
	var aO, K, aP, aQ, l, aR, aS, L, aT, aU, N, aV, aW, aX, aY, n int32
	var aZ, O, P, u, Q, a0, R, o, a1, a2, a3, a4, a5, p, S, a6 int32
	var T, c, a7, a8, a9, ba, bb, bc, bd, U, be, h, bf, V, bg, W int32
	var bh, bi, X, bj, Y, bk, bl, Z, bm, bn, bo, bp, q, bq, aa, ab int32
	var v, ac, ad, br, bs, ae, bt, af, bu, bv, ag, bw, bx, by, bz, bA int32
	var w, ah, bB, x, bC, ai, y, aj, z, bD, d, ak, al, bE, bF, am int32
	var bG, r, an, ao, ap, bH, bI, bJ, bK, bL, A, aq, ar, bM, bN, bO int32
	var as, bP, at, bQ, bR, B, bS, e, au, av, bT, C, bU, f, aw, ax int32
	var bV, D, s, bW, bX, ay, az, bY, E, bZ, g, aA, aB, b0 int32
	var b1, b2, b3, b4, b5, b6, b7, b8, b9, ca, cb, cc, cd, aC, ce, aD int64
	var F, aE, aF, aG int64
	aH = m.G0
	b = aH - 192
	m.G0 = b
	aI = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[13])))
	if t <= -1 {
		goto l
	}
	G = m.G1
	*(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[13]))) = t + 1
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(G)+uint32(_consts[16]))))
	if aJ == 0 {
		goto m
	}
	Fn186(m)
	a = m.M
m:
	j = b + 152
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	i = aK
n:
	if i == -1 {
		goto o
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	aL = base.B2i32(k == i)
	if k == i {
		goto p
	}
	H = k
q:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = H
	if aL == 0 {
		i = k
		goto n
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if I == 0 {
		goto r
	}
	Fn345(m, b+120, I)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+132)) = 4294967296
	aM = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if aM == -1 {
		goto s
	}
	aN = m.G2
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = b + 120
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = base.I64_extend_i32_u(aN+45)<<32 | base.I64_extend_i32_u(b+72)
	J = m.G1
	aO = Fn421(m, b+132, J+517956, J+3861, b+88)
	a = m.M
	if aO == 0 {
		goto d
	}
t:
	E = m.G1
	bZ = m.G0
	g = bZ - 32
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(g))) = E + 461777
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = E + 495332
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = b + 191
	aA = m.G2
	aG = 32
	aB = 8
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = base.I64_extend_i32_u(aA+28)<<(uint(aG)%64) | base.I64_extend_i32_u(g+aB)
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = base.I64_extend_i32_u(aA+aB)<<(uint(aG)%64) | base.I64_extend_i32_u(g)
	b0 = m.G1
	Fn217(m, b0+3518, g+16, E+594476)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	az = m.G1
	bY = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[13]))) = bY + -1
	m.G0 = b + 192
	return ay
f:
	if D != 0 {
		goto u
	}
	m.Env.PyErr_SetRaisedException(m, s)
	a = m.M
v:
	ay = 0
	goto e
g:
	C = m.G1
	bU = m.G0
	f = bU - 32
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(f))) = C + 461777
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = C + 495332
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = b + 191
	aw = m.G2
	aF = 32
	ax = 8
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = base.I64_extend_i32_u(aw+28)<<(uint(aF)%64) | base.I64_extend_i32_u(f+ax)
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = base.I64_extend_i32_u(aw+ax)<<(uint(aF)%64) | base.I64_extend_i32_u(f)
	bV = m.G1
	Fn217(m, bV+3518, f+16, C+594476)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	B = m.G1
	bS = m.G0
	e = bS - 32
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(e))) = B + 461777
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = B + 495332
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = b + 191
	au = m.G2
	aE = 32
	av = 8
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = base.I64_extend_i32_u(au+28)<<(uint(aE)%64) | base.I64_extend_i32_u(e+av)
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = base.I64_extend_i32_u(au+av)<<(uint(aE)%64) | base.I64_extend_i32_u(e)
	bT = m.G1
	Fn217(m, bT+3518, e+16, B+594476)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	ap = m.G2
	aD = 32
	F = base.I64_extend_i32_u(ap+33) << (uint(aD) % 64)
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = F | base.I64_extend_i32_u(b+72)
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = F | base.I64_extend_i32_u(b+56)
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = F | base.I64_extend_i32_u(b+40)
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = base.I64_extend_i32_u(ap+44)<<(uint(aD)%64) | base.I64_extend_i32_u(b+52)
	bH = m.G1
	Fn214(m, b|4, bH+32467, b+88)
	a = m.M
	bI = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if bI == 0 {
		goto w
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+76))
	m.Env.Free(m, bJ)
	a = m.M
w:
	bK = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if bK == 0 {
		goto x
	}
	bL = *(*int32)(unsafe.Add(a, uint32(b)+60))
	m.Env.Free(m, bL)
	a = m.M
x:
	A = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aq = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aq {
		goto i
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = ar
	if ar != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
i:
	bM = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if bM == 0 {
		goto y
	}
	bN = *(*int32)(unsafe.Add(a, uint32(b)+44))
	m.Env.Free(m, bN)
	a = m.M
y:
	bO = *(*int32)(unsafe.Add(a, uint32(b)+4))
	as = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bP = *(*int32)(unsafe.Add(a, uint32(b)+12))
	at = m.Env.PyUnicode_FromStringAndSize(m, as, bP)
	a = m.M
	if at == 0 {
		goto z
	}
	if bO == 0 {
		goto A
	}
	m.Env.Free(m, as)
	a = m.M
A:
	bQ = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = bQ + -1
	ay = at
	goto e
j:
	an = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < an {
		goto a
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ao
	if ao != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	goto a
B:
	m.Env.Free(m, am)
	a = m.M
	goto a
C:
	Fn194(m, 1, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
D:
	ce = *(*int64)(unsafe.Add(a, uint32(b)+132))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ce
	bF = *(*int32)(unsafe.Add(a, uint32(b)+140))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bF
	am = *(*int32)(unsafe.Add(a, uint32(b)+124))
	bG = *(*int32)(unsafe.Add(a, uint32(b)+120))
	switch bG + 1 {
	case 0:
		r = am
		goto j
	case 1:
		goto a
	default:
		goto B
	}
E:
	Fn194(m, 1, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
F:
	Fn193(m, o)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
G:
	Fn194(m, 1, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
H:
	Fn2746(m, 12, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
I:
	z = m.G1
	bD = m.G0
	d = bD - 32
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(d))) = z + 461777
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = z + 526060
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = b + 191
	ak = m.G2
	aC = 32
	al = 8
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = base.I64_extend_i32_u(ak+28)<<(uint(aC)%64) | base.I64_extend_i32_u(d+al)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = base.I64_extend_i32_u(ak+al)<<(uint(aC)%64) | base.I64_extend_i32_u(d)
	bE = m.G1
	Fn217(m, bE+3518, d+16, z+594476)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	bB = m.G0
	x = bB - 16
	m.G0 = x
	if t != -1 {
		goto J
	}
	bC = m.G2
	ai = 8
	y = m.G1
	*(*int64)(unsafe.Add(a, uint32(x)+8)) = base.I64_extend_i32_u(bC+ai)<<32 | base.I64_extend_i32_u(y+525684)
	Fn217(m, y+3861, x+ai, y+525916)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	R = m.Env.PyObject_Repr(m, a0)
	a = m.M
	if R != 0 {
		goto K
	}
	o = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if o == 0 {
		goto L
	}
	a1 = m.G1
	a2 = *(*int32)(unsafe.Add(a, uint32(o)+4))
	a3 = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[3])))
	if a3 == 2 {
		goto M
	}
	Fn187(m, b+191)
	a = m.M
M:
	a4 = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[4])))
	if a2 == a5 {
		goto F
	}
	p = b + 152
	S = 0
	a6 = m.G0
	T = 48
	c = a6 - T
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = o
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(S)
	*(*uint8)(unsafe.Add(a, uint32(c)+36)) = uint8(S)
	a7 = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+47)) = uint8(a7)
	Fn3039(m, c+36, c+47)
	a = m.M
	b4 = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(p)+24)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(p)+16)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(p))) = b7
	m.G0 = c + T
N:
	b8 = *(*int64)(unsafe.Add(a, uint32(j)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(j)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(j)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(j)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cb
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if a8 == 0 {
		goto O
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	m.Env.Free(m, a9)
	a = m.M
O:
	ba = *(*int32)(unsafe.Add(a, uint32(b)+28))
	bb = *(*int32)(unsafe.Add(a, uint32(b)+32))
	bc = *(*int32)(unsafe.Add(a, uint32(b)+24))
	bd = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = bd + -1
	if bc == 1 {
		D = ba
		s = bb
		goto f
	}
	U = m.G1
	be = m.G0
	h = be - 16
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = 60
	*(*int32)(unsafe.Add(a, uint32(h))) = U + 205095
	bf = m.G2
	V = 8
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = base.I64_extend_i32_u(bf+V)<<32 | base.I64_extend_i32_u(h)
	bg = m.G1
	Fn217(m, bg+3861, h+V, U+525788)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
r:
	u = m.Env.Malloc(m, int32(4))
	a = m.M
	if u == 0 {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = 1701736270
	Q = 4
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = Q
	goto b
d:
	aY = *(*int32)(unsafe.Add(a, uint32(b)+140))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aY
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+132))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = b3
	n = *(*int32)(unsafe.Add(a, uint32(b)+124))
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+120))
	switch aZ + 1 {
	case 0:
		goto P
	case 1:
		goto b
	default:
	}
	m.Env.Free(m, n)
	a = m.M
	goto b
s:
	L = b + 88
	aT = *(*int32)(unsafe.Add(a, uint32(b)+124))
	Fn423(m, L, aT)
	a = m.M
	aU = m.G2
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = base.I64_extend_i32_u(aU+46)<<32 | base.I64_extend_i32_u(L)
	N = m.G1
	aV = Fn421(m, b+132, N+517956, N+3861, b+72)
	a = m.M
	aW = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if aW < 1 {
		goto Q
	}
	aX = *(*int32)(unsafe.Add(a, uint32(b)+92))
	m.Env.Free(m, aX)
	a = m.M
Q:
	if aV != 0 {
		goto t
	}
	goto d
o:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+132)) = 4294967296
	K = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = K + 526436
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = b + 132
	aP = Fn436(m, b+88, K+206318, 24)
	a = m.M
	if aP != 0 {
		goto I
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+140))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aQ
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+132))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = b1
	l = m.Env.Malloc(m, int32(12))
	a = m.M
	if l == 0 {
		goto H
	}
	aR = *(*int32)(unsafe.Add(a, uint32(b)+128))
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = aR
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l))) = b2
	aS = m.G1
	D = l
	s = aS + 526028
	goto f
p:
	H = i + 1
	goto q
P:
	O = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < O {
		goto b
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = P
	if P != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto b
K:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = R
	W = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if W == 0 {
		goto R
	}
	Fn345(m, b+120, W)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+132)) = 4294967296
	bh = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if bh == -1 {
		goto S
	}
	bi = m.G2
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = b + 120
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = base.I64_extend_i32_u(bi+45)<<32 | base.I64_extend_i32_u(b+72)
	X = m.G1
	bj = Fn421(m, b+132, X+517956, X+3861, b+88)
	a = m.M
	if bj == 0 {
		goto k
	}
	goto g
L:
	Fn189(m, b+152)
	a = m.M
	goto N
c:
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if ad == 0 {
		goto T
	}
	Fn345(m, b+120, ad)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+132)) = 4294967296
	br = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if br == -1 {
		goto U
	}
	bs = m.G2
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = b + 120
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = base.I64_extend_i32_u(bs+45)<<32 | base.I64_extend_i32_u(b+72)
	ae = m.G1
	bt = Fn421(m, b+132, ae+517956, ae+3861, b+88)
	a = m.M
	if bt == 0 {
		goto D
	}
	goto h
R:
	v = m.Env.Malloc(m, int32(4))
	a = m.M
	if v == 0 {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = 1701736270
	ac = 4
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ac
	goto c
k:
	bp = *(*int32)(unsafe.Add(a, uint32(b)+140))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bp
	cc = *(*int64)(unsafe.Add(a, uint32(b)+132))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cc
	q = *(*int32)(unsafe.Add(a, uint32(b)+124))
	bq = *(*int32)(unsafe.Add(a, uint32(b)+120))
	switch bq + 1 {
	case 0:
		goto V
	case 1:
		goto c
	default:
	}
	m.Env.Free(m, q)
	a = m.M
	goto c
S:
	Y = b + 88
	bk = *(*int32)(unsafe.Add(a, uint32(b)+124))
	Fn423(m, Y, bk)
	a = m.M
	bl = m.G2
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = base.I64_extend_i32_u(bl+46)<<32 | base.I64_extend_i32_u(Y)
	Z = m.G1
	bm = Fn421(m, b+132, Z+517956, Z+3861, b+72)
	a = m.M
	bn = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if bn < 1 {
		goto W
	}
	bo = *(*int32)(unsafe.Add(a, uint32(b)+92))
	m.Env.Free(m, bo)
	a = m.M
W:
	if bm != 0 {
		goto g
	}
	goto k
V:
	aa = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aa {
		goto c
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ab
	if ab != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	goto c
T:
	w = m.Env.Malloc(m, int32(4))
	a = m.M
	if w == 0 {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = 1701736270
	ah = 4
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ah
	goto a
U:
	af = b + 88
	bu = *(*int32)(unsafe.Add(a, uint32(b)+124))
	Fn423(m, af, bu)
	a = m.M
	bv = m.G2
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = base.I64_extend_i32_u(bv+46)<<32 | base.I64_extend_i32_u(af)
	ag = m.G1
	bw = Fn421(m, b+132, ag+517956, ag+3861, b+72)
	a = m.M
	bx = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if bx < 1 {
		goto X
	}
	by = *(*int32)(unsafe.Add(a, uint32(b)+92))
	m.Env.Free(m, by)
	a = m.M
X:
	if bw != 0 {
		goto h
	}
	bz = *(*int32)(unsafe.Add(a, uint32(b)+140))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bz
	cd = *(*int64)(unsafe.Add(a, uint32(b)+132))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cd
	bA = *(*int32)(unsafe.Add(a, uint32(b)+124))
	r = bA
	goto j
J:
	aj = m.G1
	Fn217(m, aj+205296, 125, aj+525932)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
z:
	bR = m.G1
	Fn167(m, bR+525396)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
u:
	bW = *(*int32)(unsafe.Add(a, uint32(s+4)))
	bX = *(*int32)(unsafe.Add(a, uint32(s+12)))
	Fn190(m, D, bW, bX)
	a = m.M
	goto v
}
func Fn2344(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var aB, b, aC, aD, aE, y, aF, z, h, aG, A, aH, B, c, C, d int32
	var D, q, aI, aJ, i, aK, aL, aM, E, aN, F, j, aO, aP, aQ, aR int32
	var aS, k, G, aT, H, e, aU, I, J, aV, K, L, aW, aX, aY, N int32
	var aZ, a0, O, P, Q, l, a1, R, S, r, a2, a3, s, T, t, U int32
	var a4, a5, u, V, W, X, Y, v, Z, aa, a6, ab, a7, a8, ac, a9 int32
	var f, ba, ad, bb, g, bc, bd, ae, w, af, be, bf, bg, ag, bh, bi int32
	var bj, bk, n, ah, ai, o, p, x, aj, ak, al, am, an, ao, ap, aq int32
	var bl, bm, ar, as, at, au, bn, bo, av, aw int32
	var bp, bq, br, bs, bt, bu, bv, bw, bx, by, bz, bA, bB, bC, bD, bE int64
	var bF, bG, bH, bI, ax, ay, az, aA, bJ, bK, bL, bM, bN, bO, bP, bQ int64
	var bR, bS, bT, bU, bV, bW, bX, bY, bZ, b0, b1, b2, b3 int64
	aB = m.G0
	b = aB - 256
	m.G0 = b
	aC = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(aC)+87)))
	if aD&4 != 0 {
		goto r
	}
	aE = m.G16
	y = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < y {
		goto s
	}
	aF = m.G16
	*(*int32)(unsafe.Add(a, uint32(aF))) = y + 1
s:
	z = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 1073741823 < z {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = z + 1
t:
	h = m.Env.Malloc(m, int32(8))
	a = m.M
	if h == 0 {
		goto u
	}
	aG = m.G16
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = aG
	*(*int32)(unsafe.Add(a, uint32(h))) = l4
	A = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+100)) = uint8(A)
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+72)) = uint8(A)
	aH = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aH + 526372
v:
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aJ
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	i = b + 76
	bq = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(i)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(i)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = bs
	aK = *(*int32)(unsafe.Add(a, uint32(i)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = aK
a:
	bn = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[13])))
	if 0 < bo {
		goto w
	}
	Fn224(m, l4)
	a = m.M
b:
	m.G0 = b + 256
	return
f:
	m.Env.X_Py_Dealloc(m, l4)
	a = m.M
	goto b
c:
	at = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < at {
		goto a
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = au
	if au != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto a
i:
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto c
d:
	if l1 == 0 {
		goto e
	}
	bd = m.G15
	if d != bd {
		goto x
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < ae {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = ae + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = l3
	w = 0
	af = m.Env.PyObject_VectorcallMethod(m, l1, b+208, int32(-2147483647), w)
	a = m.M
	if af == w {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = af
	n = w
A:
	ah = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < ah {
		o = n
		goto g
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = ai
	if ai != 0 {
		o = n
		goto g
	}
	m.Env.X_Py_Dealloc(m, l1)
	a = m.M
	o = n
g:
	if o == 0 {
		goto B
	}
	bV = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bY
	Fn2349(m, b+104, b+208, l5, l6)
	a = m.M
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bZ
	p = b + 112
	b0 = *(*int64)(unsafe.Add(a, uint32(p)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(p)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(p)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(p)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = b3
C:
	al = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < al {
		goto j
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = am
	if am != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
j:
	if l2&1 == 0 {
		goto a
	}
	goto c
D:
	ad = m.G1
	bb = m.G0
	g = bb - 32
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = 81
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = ad + 50028
	bc = 1
	*(*uint16)(unsafe.Add(a, uint32(g)+28)) = uint16(bc)
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = ad + 495412
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = g + 12
	Fn2771(m, g+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
E:
	Fn193(m, j)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
u:
	Fn2746(m, 8, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
F:
	aW = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(aW)+87)))
	if aX&32 != 0 {
		goto G
	}
	aY = m.G14
	N = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < N {
		goto H
	}
	aZ = m.G14
	*(*int32)(unsafe.Add(a, uint32(aZ))) = N + 1
H:
	a0 = m.G14
	Fn1982(m, l0, c, a0)
	a = m.M
	O = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < O {
		goto c
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = P
	if P == 0 {
		goto i
	}
	goto c
k:
	aN = *(*int32)(unsafe.Add(a, uint32(E)))
	F = m.Env.PyObject_GenericSetAttr(m, l3, aN, c)
	a = m.M
	if F != -1 {
		goto l
	}
	j = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if j == 0 {
		goto I
	}
	aO = m.G1
	aP = *(*int32)(unsafe.Add(a, uint32(j)+4))
	aQ = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[3])))
	if aQ == 2 {
		goto J
	}
	Fn187(m, b+255)
	a = m.M
J:
	aR = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[4])))
	if aP == aS {
		goto E
	}
	k = b + 216
	G = 0
	aT = m.G0
	H = 48
	e = aT - H
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = j
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+8)) = uint8(G)
	*(*uint8)(unsafe.Add(a, uint32(e)+36)) = uint8(G)
	aU = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+47)) = uint8(aU)
	Fn3039(m, e+36, e+47)
	a = m.M
	bt = *(*int64)(unsafe.Add(a, uint32(e)+32))
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(e)+24))
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(k))) = bw
	m.G0 = e + H
	bx = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bA
l:
	I = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < I {
		goto m
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = J
	if J != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
m:
	if F != -1 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	bB = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+212)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+220)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+228)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+236)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = bI
	aV = *(*int32)(unsafe.Add(a, uint32(b)+240))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = aV
	K = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < K {
		goto a
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = L
	if L != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto a
K:
	aL = m.G1
	aM = Fn272(m, aL+501848, b+208)
	a = m.M
	E = aM
	goto k
r:
	B = *(*int32)(unsafe.Add(a, uint32(l4+8)))
	if B != 2 {
		goto L
	}
	c = *(*int32)(unsafe.Add(a, uint32(l4)+16))
	C = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < C {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = C + 1
M:
	d = *(*int32)(unsafe.Add(a, uint32(l4)+20))
	D = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < D {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = D + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	if l2&1 != 0 {
		goto F
	}
	q = m.G1
	bp = *(*int64)(unsafe.Add(a, uint32(q)+uint32(_consts[82])))
	*(*int64)(unsafe.Add(a, uint32(b)+212)) = bp
	aI = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = b + 255
	if aI != 2 {
		goto K
	}
	E = q + 501852
	goto k
L:
	Fn586(m, b+72, B, 2)
	a = m.M
	goto v
I:
	Fn189(m, b+144)
	a = m.M
	goto l
G:
	Q = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Q {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = Q + 1
O:
	l = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if l != a1 {
		goto n
	}
	R = l
	S = c
P:
	if R == -1 {
		goto D
	}
	r = 0
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = r
	a2 = m.Env.PyDict_Next(m, S, b+12, b+176, b+208)
	a = m.M
	if a2 == r {
		goto Q
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = a3 + -1
	s = *(*int32)(unsafe.Add(a, uint32(b)+176))
	T = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < T {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = T + 1
R:
	t = *(*int32)(unsafe.Add(a, uint32(b)+208))
	U = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < U {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = U + 1
S:
	Fn2366(m, b+208, l3, s, t)
	a = m.M
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+208))
	if a4 == 0 {
		goto T
	}
	ax = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aA
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+212)) = aA
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = bJ
	*(*int64)(unsafe.Add(a, uint32(b)+220)) = az
	bK = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = bK
	*(*int64)(unsafe.Add(a, uint32(b)+228)) = ay
	bL = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = bL
	*(*int64)(unsafe.Add(a, uint32(b)+236)) = ax
	bM = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = bM
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+240))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = a5
	u = *(*int32)(unsafe.Add(a, uint32(b)+8))
	V = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < V {
		goto o
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = W
	if W != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
o:
	X = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < X {
		goto c
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = Y
	if Y != 0 {
		goto c
	}
	goto i
n:
	ac = m.G1
	a9 = m.G0
	f = a9 - 32
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = 81
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = ac + 50068
	ba = 1
	*(*uint16)(unsafe.Add(a, uint32(f)+28)) = uint16(ba)
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = ac + 495428
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = f + 12
	Fn2771(m, f+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
T:
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	ab = *(*int32)(unsafe.Add(a, uint32(b)+8))
	a7 = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	if a6 != a7 {
		goto n
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	R = a8
	S = ab
	goto P
Q:
	v = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < Z {
		goto d
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aa
	if aa != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	goto d
e:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	an = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < an {
		goto p
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ao
	if ao != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
p:
	if l2&1 == 0 {
		goto h
	}
	ap = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ap {
		goto h
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aq
	if aq != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
h:
	bl = m.G1
	bm = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[13])))
	if 0 < bm {
		goto U
	}
	Fn224(m, l4)
	a = m.M
	goto b
q:
	bR = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bU
	n = 1
	goto A
V:
	bN = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bQ
	goto q
W:
	Fn2367(m, b+24, l3, l1, d)
	a = m.M
	bk = *(*int32)(unsafe.Add(a, uint32(b)+24))
	o = bk
	goto g
z:
	Fn286(m, b+208)
	a = m.M
	bj = *(*int32)(unsafe.Add(a, uint32(b)+208))
	if bj != 0 {
		goto V
	}
	Fn189(m, b+176)
	a = m.M
	goto q
x:
	be = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(be)+87)))
	if bf&4 != 0 {
		goto W
	}
	bg = m.G16
	ag = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < ag {
		goto X
	}
	bh = m.G16
	*(*int32)(unsafe.Add(a, uint32(bh))) = ag + 1
X:
	bi = m.G16
	Fn1982(m, l0, d, bi)
	a = m.M
	goto C
B:
	x = *(*int32)(unsafe.Add(a, uint32(b)+28))
	aj = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aj {
		goto e
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = ak
	if ak != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	goto e
U:
	ar = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 1073741823 < ar {
		goto b
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(l4))) = as
	if as != 0 {
		goto b
	}
	goto f
w:
	av = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 1073741823 < av {
		goto b
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(l4))) = aw
	if aw != 0 {
		goto b
	}
	goto f
	goto f
}
func Fn2512(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var aM, b, c, D, E, k, F, d, G, H, l, I, aN, J, K, r int32
	var y, L, aO, N, O, z, aP, aQ, aR, aS, h, P, Q, R, S, T int32
	var aT, aU, aV, aW, aX, U, V, aY, aZ, s, j, A, a0, a1, a2, a3 int32
	var a4, a5, W, a6, a7, a8, X, a9, ba, bb, bc, i, bd, t, B, f int32
	var Y, Z, aa, e, ab, ac, be, C, ad, ae, bf, bg, af, ag, bh, g int32
	var bi, bj, bk, bl, ah, bm, bn, n, o, p, q, ai, aj, u, v, w int32
	var x int32
	var bo, ak, al, am, an, ao, bp, ap, aq, ar, as, at, bq, br, bs, au int64
	var av, aw, bt, bu, bv, bw, bx, by, bz, bA, ax, ay, az, bB, bC, bD int64
	var bE, bF, bG, bH, aA, aB, aC, aD, aE, aF, aG, aH, aI, bI, bJ, bK int64
	var bL, aJ, aK, aL int64
	aM = m.G0
	b = aM - 336
	m.G0 = b
	if l2 != 1 {
		goto j
	}
	c = m.Env.Malloc(m, int32(72))
	a = m.M
	if c == 0 {
		goto k
	}
	D = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 1073741823 < D {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = D + 1
l:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l3
	E = -1
	*(*int32)(unsafe.Add(a, uint32(c))) = E
	bo = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = bo
	k = m.G1
	ak = *(*int64)(unsafe.Add(a, uint32(k)+uint32(_consts[86])))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(k)+uint32(_consts[87])))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = al
	am = *(*int64)(unsafe.Add(a, uint32(k)+uint32(_consts[88])))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = am
	an = *(*int64)(unsafe.Add(a, uint32(k)+uint32(_consts[89])))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(k)+uint32(_consts[90])))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ak
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = c
	F = 1
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = 4294967296
	*(*uint8)(unsafe.Add(a, uint32(b)+312)) = uint8(F)
	Fn1259(m, b+296)
	a = m.M
	d = m.Env.Malloc(m, int32(72))
	a = m.M
	if d == 0 {
		goto m
	}
	G = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 1073741823 < G {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = G + 1
n:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = l3
	H = -1
	*(*int32)(unsafe.Add(a, uint32(d))) = H
	bp = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = bp
	l = m.G1
	ap = *(*int64)(unsafe.Add(a, uint32(l)+uint32(_consts[91])))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(l)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(l)+uint32(_consts[93])))
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(l)+uint32(_consts[94])))
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = as
	at = *(*int64)(unsafe.Add(a, uint32(l)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ap
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = H
	I = 1
	u = I
	v = d
	w = 0
	x = I
b:
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aL
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = aL
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = aK
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = aJ
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = u
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(l0))) = w
a:
	m.G0 = b + 336
	return
c:
	ai = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 1073741823 < ai {
		u = n
		v = o
		w = p
		x = q
		goto b
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(l3))) = aj
	if aj != 0 {
		u = n
		v = o
		w = p
		x = q
		goto b
	}
	m.Env.X_Py_Dealloc(m, l3)
	a = m.M
	u = n
	v = o
	w = p
	x = q
	goto b
o:
	aF = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aI
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+132)) = aI
	bI = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = bI
	*(*int64)(unsafe.Add(a, uint32(b)+140)) = aH
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = bJ
	*(*int64)(unsafe.Add(a, uint32(b)+148)) = aG
	bK = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = bK
	*(*int64)(unsafe.Add(a, uint32(b)+156)) = aF
	bL = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = bL
	bn = *(*int32)(unsafe.Add(a, uint32(b)+160))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = bn
	goto a
p:
	Fn2746(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	Fn2746(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
r:
	Fn194(m, 1, i)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	bm = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bm
	goto a
s:
	Fn2088(m, b+296, b+128)
	a = m.M
	bl = *(*int32)(unsafe.Add(a, uint32(b)+296))
	if bl == 1 {
		goto o
	}
	ah = b + 296 | 4
	goto e
t:
	e = m.Env.Malloc(m, int32(72))
	a = m.M
	if e == 0 {
		goto p
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 1073741823 < ab {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = ab + 1
u:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = l3
	ac = -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ac
	bH = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = bH
	aA = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(e)+48)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aA
	*(*int32)(unsafe.Add(a, uint32(e)+56)) = ac
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	be = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if be != 2 {
		goto v
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ad = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ad {
		goto a
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = ae
	if ae != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	goto a
w:
	i = *(*int32)(unsafe.Add(a, uint32(l1+64)))
	if i != 0 {
		goto x
	}
	B = 1
f:
	f = m.Env.Malloc(m, int32(72))
	a = m.M
	if f == 0 {
		goto q
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 1073741823 < Y {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = Y + 1
y:
	Z = -1
	*(*int32)(unsafe.Add(a, uint32(f)+56)) = Z
	aa = 0
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = aa
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = i
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = B
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = i
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = -2147483548
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = l3
	*(*int32)(unsafe.Add(a, uint32(f))) = Z
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = f
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	if T == aa {
		goto a
	}
	m.Env.Free(m, s)
	a = m.M
	goto a
g:
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+113)))
	a5 = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	if a5 == -1 {
		goto z
	}
	W = l1 + 84
A:
	a6 = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+108)))
	a7 = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+110)))
	a8 = *(*int32)(unsafe.Add(a, uint32(l1)+96))
	if a8 == -1 {
		goto B
	}
	X = l1 + 96
C:
	Fn2087(m, b+224, b+8, a4, W, a6, a7, X)
	a = m.M
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+224))
	if a9 != -1 {
		goto t
	}
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+38)))
	if 253 < uint32((ba+-1)&255) {
		goto D
	}
	bb = 0
	*(*uint8)(unsafe.Add(a, uint32(l4)+38)) = uint8(bb)
D:
	base.MemoryCopy(m, b+128, b+8, int32(92))
	bc = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if bc != 2 {
		goto s
	}
	ah = b + 132
	goto e
d:
	a3 = Fn606(m, l1+8, s, j)
	a = m.M
	if a3 == 0 {
		goto w
	}
	goto g
m:
	Fn2746(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
E:
	Fn2746(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	Fn2746(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+112)))
	J = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 1073741823 < J {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = J + 1
F:
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+14)))
	Fn1263(m, b+8, l3)
	a = m.M
	r = *(*int32)(unsafe.Add(a, uint32(b)+16))
	y = *(*int32)(unsafe.Add(a, uint32(b)+12))
	L = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if L != -1 {
		goto G
	}
	aO = *(*int32)(unsafe.Add(a, uint32(l1)))
	if aO != 1 {
		goto H
	}
	N = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if uint32(N) < uint32(r) {
		goto I
	}
H:
	if K == 2 {
		goto J
	}
	O = K
K:
	Fn2537(m, b+128, y, r, l3, O&1)
	a = m.M
	z = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if z != 2 {
		goto L
	}
	bq = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bs
	aP = *(*int32)(unsafe.Add(a, uint32(b)+148))
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+144))
	aR = *(*int32)(unsafe.Add(a, uint32(b)+140))
	aS = *(*int32)(unsafe.Add(a, uint32(b)+136))
	n = aP
	o = aQ
	p = aS
	q = aR
	goto c
h:
	a2 = m.G1
	Fn2784(m, s, A, 0, j, a2+595832)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
M:
	a1 = int32(*(*int8)(unsafe.Add(a, uint32(s+j))))
	if -65 < a1 {
		goto d
	}
	goto h
G:
	bE = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bG
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	n = a0
	o = r
	p = L
	q = y
	goto c
L:
	au = *(*int64)(unsafe.Add(a, uint32(b)+148))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+156))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+164))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aw
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = z
	bt = *(*int64)(unsafe.Add(a, uint32(b)+132))
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+140))
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = bu
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+44)) = aw
	S = *(*int32)(unsafe.Add(a, uint32(b)+172))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = S
	T = *(*int32)(unsafe.Add(a, uint32(b)+144))
	aT = *(*int32)(unsafe.Add(a, uint32(b)+140))
	aU = *(*int32)(unsafe.Add(a, uint32(b)+136))
	aV = *(*int32)(unsafe.Add(a, uint32(b)+132))
	bv = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bx
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+114)))
	aX = Fn2086(m, b+8, y, r, aW)
	a = m.M
	by = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bA
	U = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 1073741823 < U {
		goto i
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(l3))) = V
	if V != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, l3)
	a = m.M
i:
	ax = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = az
	bB = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bD
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+44)) = az
	*(*uint8)(unsafe.Add(a, uint32(b)+96)) = uint8(aX)
	aY = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+92)) = uint8(aY)
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aT
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aU
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aV
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = z
	aZ = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	if aZ == -1 {
		goto g
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+28))
	j = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if j == 0 {
		goto d
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if uint32(j) < uint32(A) {
		goto M
	}
	if j != A {
		goto h
	}
	goto d
I:
	h = m.Env.Malloc(m, int32(72))
	a = m.M
	if h == 0 {
		goto E
	}
	P = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 1073741823 < P {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = P + 1
N:
	Q = -1
	*(*int32)(unsafe.Add(a, uint32(h)+56)) = Q
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = N
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = 2147483747
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = l3
	*(*int32)(unsafe.Add(a, uint32(h))) = Q
	R = 1
	n = R
	o = h
	p = 0
	q = R
	goto c
J:
	O = aN
	goto K
z:
	W = 0
	goto A
B:
	X = 0
	goto C
x:
	bd = *(*int32)(unsafe.Add(a, uint32(l1+60)))
	t = m.Env.Malloc(m, i)
	a = m.M
	if t == 0 {
		goto r
	}
	if i == 0 {
		B = t
		goto f
	}
	base.MemoryCopy(m, t, bd, i)
	B = t
	goto f
v:
	bf = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if bf == 0 {
		goto O
	}
	bg = *(*int32)(unsafe.Add(a, uint32(b)+28))
	m.Env.Free(m, bg)
	a = m.M
O:
	af = int32(*(*uint8)(unsafe.Add(a, uint32(b)+92)))
	if uint32(af) < 2 {
		goto a
	}
	switch af + -2 {
	default:
	case 1:
		goto P
	}
	ag = m.G1
	bh = m.G0
	g = bh - 32
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = 121
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = ag + 474417
	bi = 1
	*(*uint16)(unsafe.Add(a, uint32(g)+28)) = uint16(bi)
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = ag + 595332
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = g + 12
	Fn2771(m, g+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
P:
	bj = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if bj == 0 {
		goto a
	}
	bk = *(*int32)(unsafe.Add(a, uint32(b)+84))
	m.Env.Free(m, bk)
	a = m.M
	goto a
}
func Fn2636(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, bZ, I, d, G, aw, ax, b0, Z, b1, b2, ay, az, aa, b3, ab int32
	var b4, b5, ac, aA, ad, b6, aB, b7, aC, b8, aD, aE, b9, N, aF, ca int32
	var ae, cb, aG, cc, af, cd, ce, J, ag, cf, cg, ch, ah, aH, ci, cj int32
	var O, ck, aI, cl, aJ, cm, P, aK, cn, aL, co, ai, aM, aj, cp, aN int32
	var cq, aO, cr, aP, aQ, cs, Q, aR, ct, ak, cu, aS, cv, cw, aT, e int32
	var cx, cy, cz, cA, aU, f, cB, cC, aV, cD, g, cE, cF, cG, aW, h int32
	var cH, cI, cJ, cK, aX, i, cL, cM, aY, cN, j, cO, cP, cQ, aZ, k int32
	var cR, cS, cT, cU, a0, l, cV, cW, a1, cX, n, cY, a2, R, S, a3 int32
	var al, o, a4, cZ, c0, am, a5, c1, E, c2, c3, c4, an, a6, c5, a7 int32
	var c6, c7, T, a8, ao, c8, a9, ba, c9, da, db, bb, dc, dd, bc, p int32
	var de, df, dg, dh, bd, q, di, dj, dk, dl, be, r, dm, dn, bf, do int32
	var dp, bg, s, dq, dr, ds, dt, bh, t, du, dv, bi, dw, u, dx, U int32
	var bj, K, dy, dz, ap, bk, dA, dB, V, dC, bl, dD, bm, dE, W, bn int32
	var dF, bo, dG, dH, bp, v, dI, dJ, dK, dL, bq, w, dM, dN, br, dO int32
	var x, dP, bs, H, X, aq, ar, dQ, L, bt, dR, dS, as, bu, dT, F int32
	var dU, dV, at, bv, dW, au, bw, dX, bx, dY, dZ, Y, by, av, d0, bz int32
	var b, d1, d2, bA, y, d3, d4, d5, d6, bB, z, d7, d8, d9, ea, bC int32
	var A, eb, ec, bD, ed, ee, bE, B, ef, eg, eh, ei, bF, C, ej, ek int32
	var bG, el, D, em int32
	var bH, bI, bJ, bK, bL, bM, bN, bO, bP, bQ, bR, bS, bT, bU, bV, bW int64
	var bX, bY int64
	c = 0
	bZ = m.G0
	I = bZ - 16
	m.G0 = I
	*(*int32)(unsafe.Add(a, uint32(l2))) = c
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	G = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if uint32(G) < uint32(d) {
		b = c
		goto a
	}
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if ax == 0 {
		goto k
	}
	if aw&1 == 0 {
		goto l
	}
k:
	b0 = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	if b0 != 1 {
		goto m
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	b1 = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	if b1 != 0 {
		goto n
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(l2)+32))
	H = b2
	X = Z
c:
	if uint32(G) <= uint32(H) {
		bv = X
		goto o
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if uint32(aq) < uint32(H) {
		goto p
	}
	ar = aq
q:
	dQ = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	L = H
	bt = X
r:
	if ar == L {
		goto s
	}
	dR = int32(*(*uint8)(unsafe.Add(a, uint32(dQ+L))))
	dS = int32(*(*uint8)(unsafe.Add(a, uint32(l0+64+dR))))
	as = bt + dS
	bu = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(bu) <= uint32(as) {
		goto t
	}
	dT = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	F = *(*int32)(unsafe.Add(a, uint32(dT+as<<2)))
	dU = *(*int32)(unsafe.Add(a, uint32(l0)+328))
	if uint32(dU) < uint32(F) {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+20)) = F
	*(*int32)(unsafe.Add(a, uint32(l2)+16)) = 1
	if F == 0 {
		b = c
		goto a
	}
	dV = *(*int32)(unsafe.Add(a, uint32(l0)+332))
	if uint32(F) <= uint32(dV) {
		goto v
	}
u:
	at = L + 1
	*(*int32)(unsafe.Add(a, uint32(l2)+32)) = at
	if G != at {
		L = at
		bt = F
		goto r
	}
	bv = F
o:
	*(*int32)(unsafe.Add(a, uint32(l2)+20)) = bv
	*(*int32)(unsafe.Add(a, uint32(l2)+16)) = 1
	b = c
a:
	m.G0 = I + 16
	return b
w:
	bG = m.G1
	el = m.G0
	D = el - 32
	m.G0 = D
	*(*int32)(unsafe.Add(a, uint32(D)+16)) = 37
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = bG + 206488
	em = 1
	*(*uint16)(unsafe.Add(a, uint32(D)+28)) = uint16(em)
	*(*int32)(unsafe.Add(a, uint32(D)+24)) = bG + 527376
	*(*int32)(unsafe.Add(a, uint32(D)+20)) = D + 12
	Fn2771(m, D+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
x:
	eh = m.G1
	ei = m.G0
	bF = 32
	C = ei - bF
	m.G0 = C
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = by
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = Y
	ej = m.G2
	bY = base.I64_extend_i32_u(ej+bF) << 32
	*(*int64)(unsafe.Add(a, uint32(C)+24)) = bY | base.I64_extend_i32_u(C+8)
	*(*int64)(unsafe.Add(a, uint32(C)+16)) = bY | base.I64_extend_i32_u(C+12)
	ek = m.G1
	Fn217(m, ek+1375, C+16, eh+532836)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
y:
	bD = 0
	ed = m.G1
	ee = m.G0
	bE = 32
	B = ee - bE
	m.G0 = B
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = bD
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = bD
	ef = m.G2
	bX = base.I64_extend_i32_u(ef+bE) << 32
	*(*int64)(unsafe.Add(a, uint32(B)+24)) = bX | base.I64_extend_i32_u(B+8)
	*(*int64)(unsafe.Add(a, uint32(B)+16)) = bX | base.I64_extend_i32_u(B+12)
	eg = m.G1
	Fn217(m, eg+1375, B+16, ed+532868)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
z:
	d9 = m.G1
	ea = m.G0
	bC = 32
	A = ea - bC
	m.G0 = A
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = bw
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = au
	eb = m.G2
	bW = base.I64_extend_i32_u(eb+bC) << 32
	*(*int64)(unsafe.Add(a, uint32(A)+24)) = bW | base.I64_extend_i32_u(A+8)
	*(*int64)(unsafe.Add(a, uint32(A)+16)) = bW | base.I64_extend_i32_u(A+12)
	ec = m.G1
	Fn217(m, ec+1375, A+16, d9+532852)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
s:
	d5 = m.G1
	d6 = m.G0
	bB = 32
	z = d6 - bB
	m.G0 = z
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = aq
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = ar
	d7 = m.G2
	bV = base.I64_extend_i32_u(d7+bB) << 32
	*(*int64)(unsafe.Add(a, uint32(z)+24)) = bV | base.I64_extend_i32_u(z+8)
	*(*int64)(unsafe.Add(a, uint32(z)+16)) = bV | base.I64_extend_i32_u(z+12)
	d8 = m.G1
	Fn217(m, d8+1375, z+16, d5+518740)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
t:
	d1 = m.G1
	d2 = m.G0
	bA = 32
	y = d2 - bA
	m.G0 = y
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = bu
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = as
	d3 = m.G2
	bU = base.I64_extend_i32_u(d3+bA) << 32
	*(*int64)(unsafe.Add(a, uint32(y)+24)) = bU | base.I64_extend_i32_u(y+8)
	*(*int64)(unsafe.Add(a, uint32(y)+16)) = bU | base.I64_extend_i32_u(y+12)
	d4 = m.G1
	Fn217(m, d4+1375, y+16, d1+532820)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bs = 0
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = bs
	*(*int32)(unsafe.Add(a, uint32(l2)+20)) = K
	*(*int32)(unsafe.Add(a, uint32(l2)+16)) = 1
	*(*int32)(unsafe.Add(a, uint32(l2)+32)) = d
	*(*int32)(unsafe.Add(a, uint32(l2))) = bs
	H = d
	X = K
	goto c
A:
	br = m.G1
	dO = m.G0
	x = dO - 32
	m.G0 = x
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = 37
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = br + 206488
	dP = 1
	*(*uint16)(unsafe.Add(a, uint32(x)+28)) = uint16(dP)
	*(*int32)(unsafe.Add(a, uint32(x)+24)) = br + 527376
	*(*int32)(unsafe.Add(a, uint32(x)+20)) = x + 12
	Fn2771(m, x+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
B:
	dK = m.G1
	dL = m.G0
	bq = 32
	w = dL - bq
	m.G0 = w
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = bn
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = W
	dM = m.G2
	bT = base.I64_extend_i32_u(dM+bq) << 32
	*(*int64)(unsafe.Add(a, uint32(w)+24)) = bT | base.I64_extend_i32_u(w+8)
	*(*int64)(unsafe.Add(a, uint32(w)+16)) = bT | base.I64_extend_i32_u(w+12)
	dN = m.G1
	Fn217(m, dN+1375, w+16, dK+532836)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
C:
	dG = m.G1
	dH = m.G0
	bp = 32
	v = dH - bp
	m.G0 = v
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = bk
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = ap
	dI = m.G2
	bS = base.I64_extend_i32_u(dI+bp) << 32
	*(*int64)(unsafe.Add(a, uint32(v)+24)) = bS | base.I64_extend_i32_u(v+8)
	*(*int64)(unsafe.Add(a, uint32(v)+16)) = bS | base.I64_extend_i32_u(v+12)
	dJ = m.G1
	Fn217(m, dJ+1375, v+16, dG+532884)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	b = 0
	goto a
f:
	dy = *(*int32)(unsafe.Add(a, uint32(l0)+332))
	if uint32(dy) < uint32(K) {
		goto d
	}
	dz = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	ap = int32(uint32(K)>>(uint(dz)%32)) + -2
	bk = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(bk) <= uint32(ap) {
		goto C
	}
	dA = *(*int32)(unsafe.Add(a, uint32(l2)+28))
	dB = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	if dB != 0 {
		goto D
	}
	V = 0
E:
	dC = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bl = dC + ap*12
	dD = *(*int32)(unsafe.Add(a, uint32(bl)+8))
	if uint32(dD) <= uint32(V) {
		goto d
	}
	bm = 1
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = bm
	*(*int32)(unsafe.Add(a, uint32(l2)+28)) = V + bm
	dE = *(*int32)(unsafe.Add(a, uint32(bl)+4))
	W = *(*int32)(unsafe.Add(a, uint32(dE+V<<2)))
	bn = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if uint32(bn) <= uint32(W) {
		goto B
	}
	dF = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	bo = *(*int32)(unsafe.Add(a, uint32(dF+W<<2)))
	if uint32(d) < uint32(bo) {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+12)) = W
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = d - bo
	goto e
b:
	if uint32(G) <= uint32(R) {
		bj = S
		goto g
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	al = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	o = R
	a4 = S
F:
	if uint32(al) <= uint32(o) {
		goto G
	}
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(a3+o))))
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(l0+64+cZ))))
	am = a4 + c0
	a5 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(a5) <= uint32(am) {
		goto H
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	E = *(*int32)(unsafe.Add(a, uint32(c1+am<<2)))
	c2 = *(*int32)(unsafe.Add(a, uint32(l0)+328))
	if uint32(c2) < uint32(E) {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+20)) = E
	*(*int32)(unsafe.Add(a, uint32(l2)+16)) = 1
	if E == 0 {
		b = c
		goto a
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(l0)+332))
	if uint32(c3) < uint32(E) {
		goto I
	}
	*(*int64)(unsafe.Add(a, uint32(l2)+24)) = 4294967297
	c4 = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	an = int32(uint32(E)>>(uint(c4)%32)) + -2
	a6 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(a6) <= uint32(an) {
		goto J
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	a7 = c5 + an*12
	c6 = *(*int32)(unsafe.Add(a, uint32(a7)+8))
	if c6 == 0 {
		goto K
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(a7)+4))
	T = *(*int32)(unsafe.Add(a, uint32(c7)))
	a8 = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if uint32(a8) <= uint32(T) {
		goto L
	}
	ao = o + 1
	c8 = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	a9 = *(*int32)(unsafe.Add(a, uint32(c8+T<<2)))
	if uint32(ao) < uint32(a9) {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+12)) = T
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = ao
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = ao - a9
	b = c
	goto a
i:
	a2 = 0
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = a2
	*(*int32)(unsafe.Add(a, uint32(l2)+20)) = J
	*(*int32)(unsafe.Add(a, uint32(l2)+16)) = 1
	*(*int32)(unsafe.Add(a, uint32(l2)+32)) = d
	*(*int32)(unsafe.Add(a, uint32(l2))) = a2
	R = d
	S = J
	goto b
N:
	a1 = m.G1
	cX = m.G0
	n = cX - 32
	m.G0 = n
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = 37
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = a1 + 206488
	cY = 1
	*(*uint16)(unsafe.Add(a, uint32(n)+28)) = uint16(cY)
	*(*int32)(unsafe.Add(a, uint32(n)+24)) = a1 + 527376
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = n + 12
	Fn2771(m, n+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
O:
	cT = m.G1
	cU = m.G0
	a0 = 32
	l = cU - a0
	m.G0 = l
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = aR
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = Q
	cV = m.G2
	bM = base.I64_extend_i32_u(cV+a0) << 32
	*(*int64)(unsafe.Add(a, uint32(l)+24)) = bM | base.I64_extend_i32_u(l+8)
	*(*int64)(unsafe.Add(a, uint32(l)+16)) = bM | base.I64_extend_i32_u(l+12)
	cW = m.G1
	Fn217(m, cW+1375, l+16, cT+532836)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
P:
	cP = m.G1
	cQ = m.G0
	aZ = 32
	k = cQ - aZ
	m.G0 = k
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = aM
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = ai
	cR = m.G2
	bL = base.I64_extend_i32_u(cR+aZ) << 32
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = bL | base.I64_extend_i32_u(k+8)
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = bL | base.I64_extend_i32_u(k+12)
	cS = m.G1
	Fn217(m, cS+1375, k+16, cP+532884)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	aY = m.G1
	cN = m.G0
	j = cN - 32
	m.G0 = j
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = 37
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = aY + 206488
	cO = 1
	*(*uint16)(unsafe.Add(a, uint32(j)+28)) = uint16(cO)
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = aY + 527376
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = j + 12
	Fn2771(m, j+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
R:
	cJ = m.G1
	cK = m.G0
	aX = 32
	i = cK - aX
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = aK
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = P
	cL = m.G2
	bK = base.I64_extend_i32_u(cL+aX) << 32
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = bK | base.I64_extend_i32_u(i+8)
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = bK | base.I64_extend_i32_u(i+12)
	cM = m.G1
	Fn217(m, cM+1375, i+16, cJ+532836)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
S:
	cF = m.G1
	cG = m.G0
	aW = 32
	h = cG - aW
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = aH
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = ah
	cH = m.G2
	bJ = base.I64_extend_i32_u(cH+aW) << 32
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = bJ | base.I64_extend_i32_u(h+8)
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = bJ | base.I64_extend_i32_u(h+12)
	cI = m.G1
	Fn217(m, cI+1375, h+16, cF+532884)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
T:
	Fn2746(m, 2, 1)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
U:
	aV = m.G1
	cD = m.G0
	g = cD - 32
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = 37
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = aV + 206488
	cE = 1
	*(*uint16)(unsafe.Add(a, uint32(g)+28)) = uint16(cE)
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = aV + 527376
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = g + 12
	Fn2771(m, g+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
V:
	cz = m.G1
	cA = m.G0
	aU = 32
	f = cA - aU
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = aF
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = N
	cB = m.G2
	bI = base.I64_extend_i32_u(cB+aU) << 32
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = bI | base.I64_extend_i32_u(f+8)
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = bI | base.I64_extend_i32_u(f+12)
	cC = m.G1
	Fn217(m, cC+1375, f+16, cz+532836)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
W:
	cv = m.G1
	cw = m.G0
	aT = 32
	e = cw - aT
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = aA
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = ac
	cx = m.G2
	bH = base.I64_extend_i32_u(cx+aT) << 32
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = bH | base.I64_extend_i32_u(e+8)
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = bH | base.I64_extend_i32_u(e+12)
	cy = m.G1
	Fn217(m, cy+1375, e+16, cv+532884)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
X:
	Fn2746(m, 2, 1)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	Fn2746(m, 2, 1)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	cc = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	if cc != 1 {
		goto Z
	}
	af = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	cd = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	if cd != 0 {
		goto aa
	}
	ce = *(*int32)(unsafe.Add(a, uint32(l2)+32))
	R = ce
	S = af
	goto b
n:
	b5 = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	ac = int32(uint32(Z)>>(uint(b5)%32)) + -2
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(aA) <= uint32(ac) {
		goto W
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l2)+28))
	b6 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aB = b6 + ac*12
	b7 = *(*int32)(unsafe.Add(a, uint32(aB)+8))
	if uint32(ad) < uint32(b7) {
		goto ab
	}
	aC = 0
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = aC
	*(*int32)(unsafe.Add(a, uint32(l2))) = aC
	b8 = *(*int32)(unsafe.Add(a, uint32(l2)+32))
	aD = b8 + 1
	*(*int32)(unsafe.Add(a, uint32(l2)+32)) = aD
	H = aD
	X = Z
	goto c
m:
	if aw&1 == 0 {
		goto ac
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+340))
	if ay != 0 {
		K = ay
		goto f
	}
	ab = m.Env.Malloc(m, int32(2))
	a = m.M
	if ab == 0 {
		goto X
	}
	b4 = 0
	*(*uint8)(unsafe.Add(a, uint32(ab))) = uint8(b4)
	b = ab
	goto a
ac:
	az = *(*int32)(unsafe.Add(a, uint32(l0)+336))
	if az != 0 {
		K = az
		goto f
	}
	aa = m.Env.Malloc(m, int32(2))
	a = m.M
	if aa == 0 {
		goto Y
	}
	b3 = 1
	*(*uint8)(unsafe.Add(a, uint32(aa))) = uint8(b3)
	b = aa
	goto a
ab:
	aE = 1
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = aE
	*(*int32)(unsafe.Add(a, uint32(l2)+28)) = ad + aE
	b9 = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	N = *(*int32)(unsafe.Add(a, uint32(b9+ad<<2)))
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if uint32(aF) <= uint32(N) {
		goto V
	}
	ca = *(*int32)(unsafe.Add(a, uint32(l2)+32))
	ae = ca + 1
	cb = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	aG = *(*int32)(unsafe.Add(a, uint32(cb+N<<2)))
	if uint32(ae) < uint32(aG) {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+12)) = N
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = ae
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = ae - aG
	b = c
	goto a
aa:
	co = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	ai = int32(uint32(af)>>(uint(co)%32)) + -2
	aM = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(aM) <= uint32(ai) {
		goto P
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l2)+28))
	cp = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aN = cp + ai*12
	cq = *(*int32)(unsafe.Add(a, uint32(aN)+8))
	if uint32(aj) < uint32(cq) {
		goto ad
	}
	aO = 0
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = aO
	*(*int32)(unsafe.Add(a, uint32(l2))) = aO
	cr = *(*int32)(unsafe.Add(a, uint32(l2)+32))
	aP = cr + 1
	*(*int32)(unsafe.Add(a, uint32(l2)+32)) = aP
	R = aP
	S = af
	goto b
Z:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+336))
	if J != 0 {
		goto ae
	}
	ag = m.Env.Malloc(m, int32(2))
	a = m.M
	if ag == 0 {
		goto T
	}
	cf = 1
	*(*uint8)(unsafe.Add(a, uint32(ag))) = uint8(cf)
	b = ag
	goto a
ae:
	cg = *(*int32)(unsafe.Add(a, uint32(l0)+332))
	if uint32(cg) < uint32(J) {
		goto i
	}
	ch = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	ah = int32(uint32(J)>>(uint(ch)%32)) + -2
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(aH) <= uint32(ah) {
		goto S
	}
	ci = *(*int32)(unsafe.Add(a, uint32(l2)+28))
	cj = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	if cj != 0 {
		goto af
	}
	O = 0
ag:
	ck = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aI = ck + ah*12
	cl = *(*int32)(unsafe.Add(a, uint32(aI)+8))
	if uint32(cl) <= uint32(O) {
		goto i
	}
	aJ = 1
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = aJ
	*(*int32)(unsafe.Add(a, uint32(l2)+28)) = O + aJ
	cm = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	P = *(*int32)(unsafe.Add(a, uint32(cm+O<<2)))
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if uint32(aK) <= uint32(P) {
		goto R
	}
	cn = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	aL = *(*int32)(unsafe.Add(a, uint32(cn+P<<2)))
	if uint32(d) < uint32(aL) {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+12)) = P
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = d - aL
	goto e
af:
	O = ci
	goto ag
ad:
	aQ = 1
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = aQ
	*(*int32)(unsafe.Add(a, uint32(l2)+28)) = aj + aQ
	cs = *(*int32)(unsafe.Add(a, uint32(aN)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(cs+aj<<2)))
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if uint32(aR) <= uint32(Q) {
		goto O
	}
	ct = *(*int32)(unsafe.Add(a, uint32(l2)+32))
	ak = ct + 1
	cu = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	aS = *(*int32)(unsafe.Add(a, uint32(cu+Q<<2)))
	if uint32(ak) < uint32(aS) {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+12)) = Q
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = ak
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = ak - aS
	b = c
	goto a
g:
	*(*int32)(unsafe.Add(a, uint32(l2)+20)) = bj
	*(*int32)(unsafe.Add(a, uint32(l2)+16)) = 1
	b = c
	goto a
ah:
	bj = E
	goto g
j:
	*(*int32)(unsafe.Add(a, uint32(l2)+32)) = U
	if uint32(U) < uint32(G) {
		o = U
		a4 = E
		goto F
	}
	goto ah
h:
	U = o + 1
	goto j
M:
	bi = m.G1
	dw = m.G0
	u = dw - 32
	m.G0 = u
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = 37
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = bi + 206488
	dx = 1
	*(*uint16)(unsafe.Add(a, uint32(u)+28)) = uint16(dx)
	*(*int32)(unsafe.Add(a, uint32(u)+24)) = bi + 527376
	*(*int32)(unsafe.Add(a, uint32(u)+20)) = u + 12
	Fn2771(m, u+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
L:
	ds = m.G1
	dt = m.G0
	bh = 32
	t = dt - bh
	m.G0 = t
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = a8
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = T
	du = m.G2
	bR = base.I64_extend_i32_u(du+bh) << 32
	*(*int64)(unsafe.Add(a, uint32(t)+24)) = bR | base.I64_extend_i32_u(t+8)
	*(*int64)(unsafe.Add(a, uint32(t)+16)) = bR | base.I64_extend_i32_u(t+12)
	dv = m.G1
	Fn217(m, dv+1375, t+16, ds+532836)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
K:
	bf = 0
	do = m.G1
	dp = m.G0
	bg = 32
	s = dp - bg
	m.G0 = s
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = bf
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = bf
	dq = m.G2
	bQ = base.I64_extend_i32_u(dq+bg) << 32
	*(*int64)(unsafe.Add(a, uint32(s)+24)) = bQ | base.I64_extend_i32_u(s+8)
	*(*int64)(unsafe.Add(a, uint32(s)+16)) = bQ | base.I64_extend_i32_u(s+12)
	dr = m.G1
	Fn217(m, dr+1375, s+16, do+532868)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
J:
	dk = m.G1
	dl = m.G0
	be = 32
	r = dl - be
	m.G0 = r
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = a6
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = an
	dm = m.G2
	bP = base.I64_extend_i32_u(dm+be) << 32
	*(*int64)(unsafe.Add(a, uint32(r)+24)) = bP | base.I64_extend_i32_u(r+8)
	*(*int64)(unsafe.Add(a, uint32(r)+16)) = bP | base.I64_extend_i32_u(r+12)
	dn = m.G1
	Fn217(m, dn+1375, r+16, dk+532852)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
G:
	dg = m.G1
	dh = m.G0
	bd = 32
	q = dh - bd
	m.G0 = q
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = al
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = o
	di = m.G2
	bO = base.I64_extend_i32_u(di+bd) << 32
	*(*int64)(unsafe.Add(a, uint32(q)+24)) = bO | base.I64_extend_i32_u(q+8)
	*(*int64)(unsafe.Add(a, uint32(q)+16)) = bO | base.I64_extend_i32_u(q+12)
	dj = m.G1
	Fn217(m, dj+1375, q+16, dg+518740)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
H:
	dc = m.G1
	dd = m.G0
	bc = 32
	p = dd - bc
	m.G0 = p
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = a5
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = am
	de = m.G2
	bN = base.I64_extend_i32_u(de+bc) << 32
	*(*int64)(unsafe.Add(a, uint32(p)+24)) = bN | base.I64_extend_i32_u(p+8)
	*(*int64)(unsafe.Add(a, uint32(p)+16)) = bN | base.I64_extend_i32_u(p+12)
	df = m.G1
	Fn217(m, df+1375, p+16, dc+532820)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
I:
	ba = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	c9 = *(*int32)(unsafe.Add(a, uint32(ba)+8))
	da = *(*int32)(unsafe.Add(a, uint32(ba)+16))
	m.T0[da].(func(*base.Module, int32, int32, int32, int32, int32, int32))(m, I, ax+(c9+-1)&-8+8, a3, al, o, G)
	a = m.M
	db = *(*int32)(unsafe.Add(a, uint32(I)))
	if db == 0 {
		b = c
		goto a
	}
	bb = *(*int32)(unsafe.Add(a, uint32(I)+4))
	if uint32(bb) <= uint32(o) {
		goto h
	}
	U = bb
	goto j
D:
	V = dA
	goto E
v:
	*(*int64)(unsafe.Add(a, uint32(l2)+24)) = 4294967297
	dW = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	au = int32(uint32(F)>>(uint(dW)%32)) + -2
	bw = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(bw) <= uint32(au) {
		goto z
	}
	dX = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bx = dX + au*12
	dY = *(*int32)(unsafe.Add(a, uint32(bx)+8))
	if dY == 0 {
		goto y
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(bx)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(dZ)))
	by = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if uint32(by) <= uint32(Y) {
		goto x
	}
	av = L + 1
	d0 = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	bz = *(*int32)(unsafe.Add(a, uint32(d0+Y<<2)))
	if uint32(av) < uint32(bz) {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+12)) = Y
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = av
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = av - bz
	b = c
	goto a
p:
	ar = H
	goto q
}
func Fn2725(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var a5, b, a6, c, e, g, a7, J, aa, r, ab, ac, K, L, ad, y int32
	var s, a8, a9, ae, o, z, ba, bb, bc, bd, N, h, af, be, bf, bg int32
	var bh, bi, bj, bk, bl, bm, bn, A, bo, bp, ag, ah, O, f, B, C int32
	var P, ai, p, aj, ak, D, al, Q, am, an, E, ao, ap, aq, ar, as int32
	var at, t, u, v, bq, br, bs, bt, bu, R, S, T, F, bv, au, bw int32
	var bx, by, bz, G, U, bA, bB, av, bC, bD, bE, bF, aw, ax, bG, bH int32
	var bI, bJ, ay, j, bK, bL, bM, bN, bO, bP, az, k, bQ, bR, aA, aB int32
	var bS, bT, aC, l, bU, bV, aD, aE, V, aF, aG, bW, bX, bY, bZ, aH int32
	var b0, b1, aI, n, b2, b3, b4, b5, b6, aJ, aK, b7, b8, b9, ca, cb int32
	var cc, aL, cd, ce, cf, cg, ch, ci, cj, ck, H, cl, cm, cn, co, cp int32
	var cq, cr, cs, ct, cu, cv, aM, cw, cx, cy, cz, d int32
	var W, aN, aO, I, aP, X, aQ, aR, i, aS, Y, aT, aU, aV, aW, aX int64
	var aY, aZ, q, w, a0, a1, a2, a3, Z, x, a4 int64
	a5 = m.G0
	b = a5 - 48
	m.G0 = b
	a6 = m.G1
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	e = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = *(*int32)(unsafe.Add(a, uint32(e)+12))
	a7 = m.T0[g].(func(*base.Module, int32, int32, int32) int32)(m, c, a6+68904, 10)
	a = m.M
	if a7 == 0 {
		goto m
	}
	d = 1
a:
	m.G0 = b + 48
	return d
m:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if J == 0 {
		goto c
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+319)))
	ab = r + 1
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	K = ac & 31
	L = m.G2
	W = 32
	aN = base.I64_extend_i32_u(L+32) << (uint(W) % 64)
	aO = base.I64_extend_i32_u(b + 44)
	I = aN | aO
	aP = base.I64_extend_i32_u(L+39)<<(uint(W)%64) | aO
	X = base.I64_extend_i32_u(L+335) << (uint(W) % 64)
	aQ = X | base.I64_extend_i32_u(b+15)
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	y = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	s = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	a8 = *(*int32)(unsafe.Add(a, uint32(l0)+340))
	a9 = *(*int32)(unsafe.Add(a, uint32(l0)+336))
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+332))
	aR = X
	o = 0
n:
	z = o << (uint(K) % 32)
	if uint32(J) < 3 {
		goto o
	}
	if o != 1 {
		N = o
		h = z
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = I
	ba = m.G1
	bb = Fn421(m, c, e, ba+68914, b+16)
	a = m.M
	if bb != 0 {
		goto d
	}
	N = 2
	h = int32(2) << (uint(ac) % 32)
g:
	if h == 0 {
		goto p
	}
	af = base.B2i32(h == a9) | base.B2i32(h == a8)
	if uint32(h) <= uint32(ae) {
		goto q
	}
	if af != 0 {
		goto r
	}
	be = m.G1
	bf = m.T0[g].(func(*base.Module, int32, int32, int32) int32)(m, c, be+209292, 2)
	a = m.M
	if bf == 0 {
		goto b
	}
	d = 1
	goto a
c:
	b4 = m.G2
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = base.I64_extend_i32_u(b4+336)<<32 | base.I64_extend_i32_u(l0+344)
	b5 = m.G1
	b6 = Fn421(m, c, e, b5+38772, b+16)
	a = m.M
	if b6 == 0 {
		goto s
	}
	d = 1
	goto a
t:
	b0 = m.G1
	b1 = m.G0
	aI = 32
	n = b1 - aI
	m.G0 = n
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = aH
	b2 = m.G2
	a3 = base.I64_extend_i32_u(b2+aI) << 32
	*(*int64)(unsafe.Add(a, uint32(n)+24)) = a3 | base.I64_extend_i32_u(n+8)
	*(*int64)(unsafe.Add(a, uint32(n)+16)) = a3 | base.I64_extend_i32_u(n+12)
	b3 = m.G1
	Fn217(m, b3+1375, n+16, b0+518948)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aN | base.I64_extend_i32_u(b+8)
	A = 1
	bo = m.G1
	bp = Fn421(m, c, e, bo+68928, b+16)
	a = m.M
	if bp != 0 {
		d = A
		goto a
	}
	ag = 1
	ah = N + ag
	O = 0
	i = aR
	f = O
	B = O
	C = O
h:
	if uint32(r) < uint32(f) {
		goto u
	}
	P = f + h
	if uint32(s) <= uint32(P) {
		aH = P
		goto i
	}
	ai = P << 2
	p = *(*int32)(unsafe.Add(a, uint32(aa+ai)))
	if C&1 != 0 {
		goto v
	}
	aS = base.I64_extend_i32_u(f)
	aj = f
	Y = base.I64_extend_i32_u(p)<<32 | aS<<8 | aS
w:
	ak = 0
	if f != r {
		goto x
	}
	q = Y
	w = Y
	t = ab
	u = ak
e:
	if B != 0 {
		goto y
	}
z:
	aD = B + 1
	aE = base.I32_wrap_i64(int64(uint64(q) >> 32))
	V = base.I32_wrap_i64(q)
	aF = 255
	aG = base.I32_wrap_i64(int64(uint64(q) >> 8))
	if V&aF == aG&aF {
		goto A
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+14)) = uint8(V)
	*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(aG)
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = X | base.I64_extend_i32_u(b+14)
	bW = m.G1
	bX = Fn421(m, c, e, bW+2284, b+16)
	a = m.M
	if bX != 0 {
		d = A
		goto a
	}
	i = w
	f = t
	B = aD
	C = u
	goto h
d:
	d = 1
	goto a
o:
	if o != 1 {
		N = o
		h = z
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = I
	bc = m.G1
	bd = Fn421(m, c, e, bc+68914, b+16)
	a = m.M
	if bd != 0 {
		goto d
	}
	goto c
q:
	if af != 0 {
		goto B
	}
	bk = m.G1
	bl = m.T0[g].(func(*base.Module, int32, int32, int32) int32)(m, c, bk+209294, 2)
	a = m.M
	if bl == 0 {
		goto b
	}
	d = 1
	goto a
r:
	bi = m.G1
	bj = m.T0[g].(func(*base.Module, int32, int32, int32) int32)(m, c, bi+68432, 2)
	a = m.M
	if bj == 0 {
		goto b
	}
	d = 1
	goto a
p:
	bg = m.G1
	bh = m.T0[g].(func(*base.Module, int32, int32, int32) int32)(m, c, bg+209290, 2)
	a = m.M
	if bh == 0 {
		goto b
	}
	d = 1
	goto a
B:
	bm = m.G1
	bn = m.T0[g].(func(*base.Module, int32, int32, int32) int32)(m, c, bm+68434, 2)
	a = m.M
	if bn == 0 {
		goto b
	}
	goto d
i:
	goto t
j:
	if uint32(ah) < uint32(J) {
		aR = i
		o = ah
		goto n
	}
	goto c
k:
	bS = m.G1
	bT = m.G0
	aC = 32
	l = bT - aC
	m.G0 = l
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = aB
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = aA
	bU = m.G2
	a2 = base.I64_extend_i32_u(bU+aC) << 32
	*(*int64)(unsafe.Add(a, uint32(l)+24)) = a2 | base.I64_extend_i32_u(l+8)
	*(*int64)(unsafe.Add(a, uint32(l)+16)) = a2 | base.I64_extend_i32_u(l+12)
	bV = m.G1
	Fn217(m, bV+1375, l+16, bS+532868)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
C:
	bO = m.G1
	bP = m.G0
	az = 32
	k = bP - az
	m.G0 = k
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = y
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = R
	bQ = m.G2
	a1 = base.I64_extend_i32_u(bQ+az) << 32
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = a1 | base.I64_extend_i32_u(k+8)
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = a1 | base.I64_extend_i32_u(k+12)
	bR = m.G1
	Fn217(m, bR+1375, k+16, bO+532884)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
y:
	bM = m.G1
	bN = m.T0[g].(func(*base.Module, int32, int32, int32) int32)(m, c, bM+208540, 2)
	a = m.M
	if bN != 0 {
		d = A
		goto a
	}
	goto z
D:
	v = 1
	bq = m.G1
	br = m.T0[g].(func(*base.Module, int32, int32, int32) int32)(m, c, bq+208868, v)
	a = m.M
	if br != 0 {
		d = v
		goto a
	}
	if uint32(ae) <= uint32(h+-1) {
		goto j
	}
	bs = m.G1
	bt = m.T0[g].(func(*base.Module, int32, int32, int32) int32)(m, c, bs+68939, 10)
	a = m.M
	if bt != 0 {
		d = v
		goto a
	}
	bu = *(*int32)(unsafe.Add(a, uint32(b)+8))
	R = int32(uint32(bu)>>(uint(K)%32)) + -2
	if uint32(y) <= uint32(R) {
		goto C
	}
	S = *(*int32)(unsafe.Add(a, uint32(ad+R*12)+8))
	if S == 0 {
		goto f
	}
	T = int32(uint32(h)>>(uint(K)%32)) + -2
	if uint32(y) <= uint32(T) {
		goto E
	}
	F = ad + T*12
	bv = *(*int32)(unsafe.Add(a, uint32(F)+8))
	if bv != 0 {
		goto F
	}
	au = 0
	aA = au
	aB = au
	goto k
u:
	at = 0
	if C&1 == at {
		goto D
	}
	q = i
	w = i
	t = f
	u = at
	goto e
l:
	aY = base.I64_extend_i32_u(ap & 255)
	aZ = 8
	q = aX | base.I64_extend_i32_u(as)&255<<(uint(aZ)%64) | aW
	w = aY<<(uint(aZ)%64) | base.I64_extend_i32_u(ar)<<32 | aY
	t = aq
	u = 1
	goto e
v:
	if p != base.I32_wrap_i64(int64(uint64(i)>>32)) {
		ap = f
		aW = i & -4294967296
		aq = f + 1
		ar = p
		aX = i & 255
		as = base.I32_wrap_i64(int64(uint64(i) >> 8))
		goto l
	}
	aj = base.I32_wrap_i64(i)
	Y = base.I64_extend_i32_u(p)<<32 | i&255 | base.I64_extend_i32_u(f<<8&65280)
	goto w
x:
	aT = base.I64_extend_i32_u(aj) & 255
	aU = base.I64_extend_i32_u(p) << 32
	D = f
	al = f
	Q = aa + 4 + ai
G:
	if uint32(h+ag+D) < uint32(s) {
		goto H
	}
	am = f + h + 1
	if uint32(am) < uint32(s) {
		goto I
	}
	an = am
J:
	aH = an
	goto i
K:
	ap = E
	aW = aU
	aq = D + 2
	ar = ao
	aX = aT
	as = al
	goto l
L:
	aV = aT | base.I64_extend_i32_u(r)<<8 | aU
	q = aV
	w = aV
	t = ab
	u = ak
	goto e
H:
	E = D + 1
	ao = *(*int32)(unsafe.Add(a, uint32(Q)))
	if p != ao {
		goto K
	}
	if r != E {
		D = E
		al = E
		Q = Q + 4
		goto G
	}
	goto L
I:
	an = s
	goto J
E:
	bI = m.G1
	bJ = m.G0
	ay = 32
	j = bJ - ay
	m.G0 = j
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = y
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = T
	bK = m.G2
	a0 = base.I64_extend_i32_u(bK+ay) << 32
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = a0 | base.I64_extend_i32_u(j+8)
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = a0 | base.I64_extend_i32_u(j+12)
	bL = m.G1
	Fn217(m, bL+1375, j+16, bI+532852)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	ax = 1
	bG = m.G1
	bH = m.T0[g].(func(*base.Module, int32, int32, int32) int32)(m, c, bG+208868, ax)
	a = m.M
	if bH != 0 {
		d = ax
		goto a
	}
	goto j
F:
	bw = *(*int32)(unsafe.Add(a, uint32(F)+4))
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bx
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = I
	by = m.G1
	bz = Fn421(m, c, e, by+3861, b+16)
	a = m.M
	if bz != 0 {
		d = v
		goto a
	}
	if S == 1 {
		goto f
	}
	G = 1
	U = 4
M:
	bA = m.G1
	bB = m.T0[g].(func(*base.Module, int32, int32, int32) int32)(m, c, bA+208540, 2)
	a = m.M
	if bB != 0 {
		d = 1
		goto a
	}
	av = *(*int32)(unsafe.Add(a, uint32(F)+8))
	if uint32(av) <= uint32(G) {
		aA = G
		aB = av
		goto k
	}
	bC = *(*int32)(unsafe.Add(a, uint32(F)+4))
	bD = *(*int32)(unsafe.Add(a, uint32(bC+U)))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bD
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = I
	bE = m.G1
	bF = Fn421(m, c, e, bE+3861, b+16)
	a = m.M
	if bF != 0 {
		d = v
		goto a
	}
	aw = G + 1
	if S != aw {
		G = aw
		U = U + 4
		goto M
	}
	goto f
A:
	*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(V)
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aQ
	bY = m.G1
	bZ = Fn421(m, c, e, bY+2287, b+16)
	a = m.M
	if bZ != 0 {
		d = A
		goto a
	}
	i = w
	f = t
	B = aD
	C = u
	goto h
s:
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	aK = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+44)) = uint8(base.B2i32(aJ != aK))
	b7 = m.G2
	Z = base.I64_extend_i32_u(b + 44)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = base.I64_extend_i32_u(b7+94)<<32 | Z
	b8 = m.G1
	b9 = Fn421(m, c, e, b8+38603, b+16)
	a = m.M
	if b9 != aK {
		d = 1
		goto a
	}
	ca = m.G2
	x = base.I64_extend_i32_u(ca+39) << 32
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = x | base.I64_extend_i32_u(l0+52)
	cb = m.G1
	cc = Fn421(m, c, e, cb+38721, b+16)
	a = m.M
	if cc != 0 {
		d = 1
		goto a
	}
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aL
	a4 = x | Z
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = a4
	cd = m.G1
	ce = Fn421(m, c, e, cd+38700, b+16)
	a = m.M
	if ce != 0 {
		d = 1
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = x | base.I64_extend_i32_u(l0+320)
	cf = m.G1
	cg = Fn2721(m, c, e, cf+38641, b+16)
	a = m.M
	if cg != 0 {
		d = 1
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = x | base.I64_extend_i32_u(l0+324)
	ch = m.G1
	ci = Fn2721(m, c, e, ch+38671, b+16)
	a = m.M
	if ci != 0 {
		d = 1
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = x | base.I64_extend_i32_u(l0+56)
	cj = m.G1
	ck = Fn2721(m, c, e, cj+38619, b+16)
	a = m.M
	if ck != 0 {
		d = 1
		goto a
	}
	H = 1
	cl = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = H << (uint(cl) % 32)
	cm = m.G2
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = base.I64_extend_i32_u(cm+256)<<32 | Z
	cn = m.G1
	co = Fn2721(m, c, e, cn+38759, b+16)
	a = m.M
	if co != 0 {
		d = H
		goto a
	}
	cp = m.G2
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = base.I64_extend_i32_u(cp+337)<<32 | base.I64_extend_i32_u(l0+64)
	cq = m.G1
	cr = Fn2721(m, c, e, cq+38547, b+16)
	a = m.M
	if cr != 0 {
		d = H
		goto a
	}
	cs = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	ct = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	cu = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	cv = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if aJ != 0 {
		goto N
	}
	aM = 0
O:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = cs*12 + (ct+aL)<<2 + cu + aM
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = a4
	cw = m.G1
	cx = Fn2721(m, c, e, cw+38740, b+16)
	a = m.M
	if cx != 0 {
		d = H
		goto a
	}
	cy = m.G1
	cz = m.T0[g].(func(*base.Module, int32, int32, int32) int32)(m, c, cy+208869, 2)
	a = m.M
	d = cz
	goto a
N:
	aM = cv
	goto O
}
func Fn2856(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var dD, b, ad, J, ae, aS, aT, aU, aV, aW, aX, dE, aY, K, aZ, dF int32
	var q, a0, a1, a2, af, a3, a4, dG, dH, a5, dI, dJ, dK, r, a6, a7 int32
	var a8, ag, a9, ba, dL, dM, dN, bb, bc, ah, dO, ai, bd, L, be, dP int32
	var s, bf, bg, bh, aj, bi, bj, dQ, dR, bk, bl, dS, dT, dU, t, bm int32
	var bn, bo, ak, bp, bq, dV, dW, dX, al, br, bs, bt, dY, N, k, n int32
	var O, bu, am, bv, bw, dZ, d0, d1, d2, d3, d4, d5, an, bx, ao, P int32
	var by, d6, u, bz, bA, bB, ap, bC, bD, d7, d8, bE, d9, ea, bF, eb int32
	var v, bG, bH, bI, aq, bJ, bK, ec, ed, ee, bL, bM, ar, ef, bN, eg int32
	var eh, ei, ej, ek, el, h, e, d, i, as, bO, em, bP, bQ, w, Q int32
	var bR, R, bS, en, x, bT, bU, bV, at, bW, bX, eo, ep, bY, eq, er int32
	var es, y, bZ, b0, b1, au, b2, b3, et, eu, ev, b4, av, b5, ew, b6 int32
	var S, b7, ex, z, b8, b9, ca, aw, cb, cc, ey, ez, cd, eA, eB, eC int32
	var A, ce, cf, cg, ax, ch, ci, eD, eE, eF, cj, ay, ck, eG, T, cl int32
	var eH, B, cm, cn, co, az, cp, cq, eI, eJ, cr, eK, eL, eM, C, cs int32
	var ct, cu, aA, cv, cw, eN, eO, eP, cx, aB, cy, eQ, U, cz, eR, D int32
	var cA, cB, cC, aC, cD, cE, eS, eT, cF, eU, eV, eW, E, cG, cH, cI int32
	var aD, cJ, cK, eX, eY, eZ, cL, aE, cM, e0, V, cN, e1, F, cO, cP int32
	var cQ, aF, cR, cS, e2, e3, cT, e4, e5, e6, G, cU, cV, cW, aG, cX int32
	var cY, e7, e8, e9, cZ, aH, c0, fa, g, W, c1, fb, H, c2, c3, c4 int32
	var aI, c5, c6, fc, fd, c7, fe, ff, fg, I, c8, c9, da, aJ, db, dc int32
	var fh, fi, fj, dd, aK, de, fk, fl, fm, X, fn, f, Y, j, df, dg int32
	var fo, dh, l, Z, di, aL, o, fp, dj, fq, dk, fr, fs, ft, fu, fv int32
	var fw, fx, p, fy, fz, dl, dm, dn, do, aM, aN, aO, aP, aQ, aR, dp int32
	var dq, dr, ds, aa, dt, du, dv, dw, dx, dy, dz, fA, ab, fB, c, fC int32
	var fD, fE, fF, fG, fH, fI int32
	var dA, ac, dB, dC int64
	_ = fn
	dD = m.G0
	b = dD - 112
	m.G0 = b
	ad = l1 + -44032
	if 11171 < uint32(ad) {
		goto y
	}
	J = l0 + 4
	ae = l0 + 72
	aS = 65535
	aT = ad & aS
	aU = 28
	aV = base.I32_rem_u_s(aT, aU)
	aW = 588
	aX = base.I32_div_u_s(aT, aW)
	dE = base.I32_div_u_s((ad-aX*aW)&aS, aU)
	aY = dE + 4449
	K = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if uint32(K) < 18 {
		goto z
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if aZ != K {
		a5 = aZ
		goto e
	}
	dF = m.G0
	q = dF - 16
	m.G0 = q
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if uint32(a0) < 18 {
		a2 = a0
		goto A
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if a1 < 0 {
		goto B
	}
	a2 = a1
A:
	Fn2869(m, q+8, l0, int32(1)<<(uint(32-base.I32_clz(a2))%32))
	a = m.M
	af = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if af == -1 {
		goto C
	}
	if af != 0 {
		goto D
	}
	a3 = m.G1
	Fn296(m, a3+201954, 17, a3+523536)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	d = l0 + 4
	i = l0 + 72
	as = l0 + 76
c:
	dA = *(*int64)(unsafe.Add(a, uint32(as)))
	bO = -1
	*(*int32)(unsafe.Add(a, uint32(as))) = bO
	em = *(*int32)(unsafe.Add(a, uint32(as)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = em
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = dA
	bP = base.I32_wrap_i64(dA)
	if bP != bO {
		w = bP
		goto E
	}
	Fn2857(m, b+40, l0)
	a = m.M
	bQ = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if bQ == -1 {
		goto f
	}
	w = bQ
E:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if Q&-256 != 55296 {
		goto F
	}
	bR = Q<<24 | w
	R = *(*int32)(unsafe.Add(a, uint32(i)))
	if uint32(R) < 18 {
		goto G
	}
	bS = *(*int32)(unsafe.Add(a, uint32(d)))
	if bS != R {
		bY = bS
		goto g
	}
	en = m.G0
	x = en - 16
	m.G0 = x
	bT = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if uint32(bT) < 18 {
		bV = bT
		goto H
	}
	bU = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if bU < 0 {
		goto I
	}
	bV = bU
H:
	Fn2869(m, x+8, l0, int32(1)<<(uint(32-base.I32_clz(bV))%32))
	a = m.M
	at = *(*int32)(unsafe.Add(a, uint32(x)+8))
	if at == -1 {
		goto J
	}
	if at != 0 {
		goto K
	}
	bW = m.G1
	Fn296(m, bW+201954, 17, bW+523536)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
y:
	N = 0
	if uint32(l2) < 2 {
		h = l1
		e = N
		goto a
	}
	k = int32(uint32(l2) >> 16)
	if 1 < uint32(l2&65535) {
		goto L
	}
	n = k & 4095
	O = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	if uint32(n) < uint32(O) {
		goto M
	}
	bu = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	am = bu + O
	if uint32(n) < uint32(am) {
		goto N
	}
	bv = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	bw = bv + am
	if uint32(n) < uint32(bw) {
		goto O
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	d0 = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	Fn2864(m, b+32, l0, k, n-bw, dZ, d0)
	a = m.M
	d1 = *(*int32)(unsafe.Add(a, uint32(b)+36))
	d2 = *(*int32)(unsafe.Add(a, uint32(b)+32))
	h = d2
	e = d1
	goto a
h:
	ai = aX | 4352
	if aV != 0 {
		goto P
	}
	h = ai
	e = 1
	goto a
z:
	if K != 17 {
		bb = J
		bc = K
		ah = ae
		goto i
	}
	dK = m.G0
	r = dK - 16
	m.G0 = r
	a6 = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if uint32(a6) < 18 {
		a8 = a6
		goto Q
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if a7 < 0 {
		goto R
	}
	a8 = a7
Q:
	Fn2869(m, r+8, l0, int32(1)<<(uint(32-base.I32_clz(a8))%32))
	a = m.M
	ag = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if ag == -1 {
		goto S
	}
	if ag != 0 {
		goto T
	}
	a9 = m.G1
	Fn296(m, a9+201954, 17, a9+523536)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	dI = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(dI+a5<<2))) = aY
	dJ = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = dJ + 1
	goto h
U:
	dH = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	a5 = dH
	goto e
D:
	dG = *(*int32)(unsafe.Add(a, uint32(q)+12))
	Fn194(m, af, dG)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
B:
	a4 = m.G1
	Fn191(m, a4+201954, 17, a4+523796)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
C:
	m.G0 = q + 16
	goto U
i:
	*(*int32)(unsafe.Add(a, uint32(bb+bc<<2))) = aY
	dO = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = dO + 1
	goto h
V:
	dM = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	dN = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bb = dN
	bc = dM
	ah = J
	goto i
T:
	dL = *(*int32)(unsafe.Add(a, uint32(r)+12))
	Fn194(m, ag, dL)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
R:
	ba = m.G1
	Fn191(m, ba+201954, 17, ba+523796)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
S:
	m.G0 = r + 16
	goto V
P:
	bd = aV + 4519
	L = *(*int32)(unsafe.Add(a, uint32(ae)))
	if uint32(L) < 18 {
		goto W
	}
	be = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if be != L {
		bk = be
		goto j
	}
	dP = m.G0
	s = dP - 16
	m.G0 = s
	bf = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if uint32(bf) < 18 {
		bh = bf
		goto X
	}
	bg = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if bg < 0 {
		goto Y
	}
	bh = bg
X:
	Fn2869(m, s+8, l0, int32(1)<<(uint(32-base.I32_clz(bh))%32))
	a = m.M
	aj = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if aj == -1 {
		goto Z
	}
	if aj != 0 {
		goto aa
	}
	bi = m.G1
	Fn296(m, bi+201954, 17, bi+523536)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
W:
	if L == 17 {
		goto ab
	}
	al = ae
	br = L
	bs = J
ac:
	bt = 2
	*(*int32)(unsafe.Add(a, uint32(bs+br<<(uint(bt)%32)))) = bd
	dY = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(al))) = dY + 1
	h = ai
	e = bt
	goto a
j:
	bl = 2
	dS = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(dS+bk<<(uint(bl)%32)))) = bd
	dT = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = dT + 1
	h = ai
	e = bl
	goto a
ad:
	dR = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bk = dR
	goto j
aa:
	dQ = *(*int32)(unsafe.Add(a, uint32(s)+12))
	Fn194(m, aj, dQ)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	bj = m.G1
	Fn191(m, bj+201954, 17, bj+523796)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	m.G0 = s + 16
	goto ad
ab:
	dU = m.G0
	t = dU - 16
	m.G0 = t
	bm = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if uint32(bm) < 18 {
		bo = bm
		goto ae
	}
	bn = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if bn < 0 {
		goto af
	}
	bo = bn
ae:
	Fn2869(m, t+8, l0, int32(1)<<(uint(32-base.I32_clz(bo))%32))
	a = m.M
	ak = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if ak == -1 {
		goto ag
	}
	if ak != 0 {
		goto ah
	}
	bp = m.G1
	Fn296(m, bp+201954, 17, bp+523536)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ai:
	dW = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	dX = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	al = J
	br = dW
	bs = dX
	goto ac
ah:
	dV = *(*int32)(unsafe.Add(a, uint32(t)+12))
	Fn194(m, ak, dV)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
af:
	bq = m.G1
	Fn191(m, bq+201954, 17, bq+523796)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ag:
	m.G0 = t + 16
	goto ai
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 1605
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = 6889127544371
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = 6906307412000
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 6902012446282
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 6889127544377
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 137438955079
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 6889127544388
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = 6764573491232
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 6910602380868
	Fn2866(m, l0, b+40)
	a = m.M
	h = 1589
	e = 17
	goto a
N:
	ej = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	Fn2864(m, b+16, l0, k, n-O, ej, bu)
	a = m.M
	ek = *(*int32)(unsafe.Add(a, uint32(b)+20))
	el = *(*int32)(unsafe.Add(a, uint32(b)+16))
	h = el
	e = ek
	goto a
M:
	eg = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	Fn2865(m, b+8, l0, k, n, eg, O)
	a = m.M
	eh = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ei = *(*int32)(unsafe.Add(a, uint32(b)+8))
	h = ei
	e = eh
	goto a
L:
	if k == 0 {
		goto ak
	}
	if uint32(k^-1058816) < 4293855232 {
		goto al
	}
	an = k | -16777216
am:
	bx = l2 & 65535
	if uint32(bx^-1058816) < 4293855232 {
		goto an
	}
	ao = bx
ao:
	P = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if uint32(P) < 18 {
		goto ap
	}
	by = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if by != P {
		bE = by
		goto k
	}
	d6 = m.G0
	u = d6 - 16
	m.G0 = u
	bz = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if uint32(bz) < 18 {
		bB = bz
		goto aq
	}
	bA = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if bA < 0 {
		goto ar
	}
	bB = bA
aq:
	Fn2869(m, u+8, l0, int32(1)<<(uint(32-base.I32_clz(bB))%32))
	a = m.M
	ap = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if ap == -1 {
		goto as
	}
	if ap != 0 {
		goto at
	}
	bC = m.G1
	Fn296(m, bC+201954, 17, bC+523536)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
O:
	d3 = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	Fn2865(m, b+24, l0, k, n-am, d3, bv)
	a = m.M
	d4 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	d5 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	h = d5
	e = d4
	goto a
ak:
	if l2&65535 == 3 {
		goto aj
	}
	if uint32(l2^-1058816) < 4293855232 {
		goto au
	}
	bN = l2
av:
	h = bN
	e = N
	goto a
al:
	an = -16711683
	goto am
an:
	ao = 65533
	goto ao
ap:
	bF = l0 + 4
	if P == 17 {
		goto aw
	}
	bL = P
	bM = bF
	ar = l0 + 72
ax:
	*(*int32)(unsafe.Add(a, uint32(bM+bL<<2))) = an
	ef = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = ef + 1
	h = ao
	e = N
	goto a
k:
	d9 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(d9+bE<<2))) = an
	ea = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ea + 1
	h = ao
	e = N
	goto a
ay:
	d8 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bE = d8
	goto k
at:
	d7 = *(*int32)(unsafe.Add(a, uint32(u)+12))
	Fn194(m, ap, d7)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ar:
	bD = m.G1
	Fn191(m, bD+201954, 17, bD+523796)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
as:
	m.G0 = u + 16
	goto ay
aw:
	eb = m.G0
	v = eb - 16
	m.G0 = v
	bG = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if uint32(bG) < 18 {
		bI = bG
		goto az
	}
	bH = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if bH < 0 {
		goto aA
	}
	bI = bH
az:
	Fn2869(m, v+8, l0, int32(1)<<(uint(32-base.I32_clz(bI))%32))
	a = m.M
	aq = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if aq == -1 {
		goto aB
	}
	if aq != 0 {
		goto aC
	}
	bJ = m.G1
	Fn296(m, bJ+201954, 17, bJ+523536)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aD:
	ed = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ee = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bL = ed
	bM = ee
	ar = bF
	goto ax
aC:
	ec = *(*int32)(unsafe.Add(a, uint32(v)+12))
	Fn194(m, aq, ec)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aA:
	bK = m.G1
	Fn191(m, bK+201954, 17, bK+523796)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aB:
	m.G0 = v + 16
	goto aD
au:
	bN = 65533
	goto av
f:
	fm = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	X = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	fn = base.B2i32(17 < uint32(X))
	if 17 < uint32(X) {
		goto aE
	}
	f = X
aF:
	if uint32(f) < uint32(e) {
		goto aG
	}
	Y = f - e
	if uint32(Y) < 2 {
		goto l
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	df = 2
	dg = e << (uint(df) % 32)
	fo = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 17 < uint32(X) {
		goto aH
	}
	dh = d
aI:
	l = dh + dg
	Z = l
	di = f<<(uint(df)%32) - dg
aJ:
	aL = *(*int32)(unsafe.Add(a, uint32(Z)))
	if uint32(aL) < 4278190080 {
		goto aK
	}
	o = aL & 16777215
	fp = int32(*(*uint8)(unsafe.Add(a, uint32(j)+44)))
	if fp != 0 {
		goto aL
	}
	dj = 65535
aM:
	if uint32(o) <= uint32(dj) {
		goto aN
	}
	if uint32(o) < 1114112 {
		goto aO
	}
	fq = *(*int32)(unsafe.Add(a, uint32(j)+20))
	p = fq + -1
d:
	fy = *(*int32)(unsafe.Add(a, uint32(j)+16))
	fz = *(*int32)(unsafe.Add(a, uint32(j)+20))
	if uint32(p) < uint32(fz) {
		goto aP
	}
	dl = j
aQ:
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	if dm&-256 == 55296 {
		goto aR
	}
	dn = 0
aS:
	*(*int32)(unsafe.Add(a, uint32(Z))) = dn | o
aK:
	do = di + -4
	if do != 0 {
		Z = Z + 4
		di = do
		goto aJ
	}
	if uint32(Y) < 21 {
		goto aT
	}
	Fn2829(m, l, Y)
	a = m.M
l:
	m.G0 = b + 112
	return h
aU:
	fl = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = fl
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = Q
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = w
	goto f
F:
	if Q != 2 {
		goto aU
	}
	b6 = -16711683
	switch w + -832 {
	case 0:
		goto aV
	case 1:
		goto aW
	case 2:
		g = b6
		goto b
	case 3:
		goto aX
	case 4:
		goto aY
	default:
	}
	switch w + -3955 {
	case 0:
		goto aZ
	default:
		g = b6
	case 2:
		goto a0
	case 14:
		goto a1
	}
b:
	W = *(*int32)(unsafe.Add(a, uint32(i)))
	if uint32(W) < 18 {
		goto a2
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(d)))
	if c1 != W {
		c7 = c1
		goto m
	}
	fb = m.G0
	H = fb - 16
	m.G0 = H
	c2 = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if uint32(c2) < 18 {
		c4 = c2
		goto a3
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if c3 < 0 {
		goto a4
	}
	c4 = c3
a3:
	Fn2869(m, H+8, l0, int32(1)<<(uint(32-base.I32_clz(c4))%32))
	a = m.M
	aI = *(*int32)(unsafe.Add(a, uint32(H)+8))
	if aI == -1 {
		goto a5
	}
	if aI != 0 {
		goto a6
	}
	c5 = m.G1
	Fn296(m, c5+201954, 17, c5+523536)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
G:
	if R != 17 {
		b4 = R
		av = i
		b5 = d
		goto n
	}
	es = m.G0
	y = es - 16
	m.G0 = y
	bZ = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if uint32(bZ) < 18 {
		b1 = bZ
		goto a7
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if b0 < 0 {
		goto a8
	}
	b1 = b0
a7:
	Fn2869(m, y+8, l0, int32(1)<<(uint(32-base.I32_clz(b1))%32))
	a = m.M
	au = *(*int32)(unsafe.Add(a, uint32(y)+8))
	if au == -1 {
		goto a9
	}
	if au != 0 {
		goto ba
	}
	b2 = m.G1
	Fn296(m, b2+201954, 17, b2+523536)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	eq = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(eq+bY<<2))) = bR
	er = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = er + 1
	goto c
bb:
	ep = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bY = ep
	goto g
K:
	eo = *(*int32)(unsafe.Add(a, uint32(x)+12))
	Fn194(m, at, eo)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
I:
	bX = m.G1
	Fn191(m, bX+201954, 17, bX+523796)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
J:
	m.G0 = x + 16
	goto bb
n:
	*(*int32)(unsafe.Add(a, uint32(b5+b4<<2))) = bR
	ew = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(av))) = ew + 1
	goto c
bc:
	eu = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ev = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	b4 = eu
	av = d
	b5 = ev
	goto n
ba:
	et = *(*int32)(unsafe.Add(a, uint32(y)+12))
	Fn194(m, au, et)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a8:
	b3 = m.G1
	Fn191(m, b3+201954, 17, b3+523796)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a9:
	m.G0 = y + 16
	goto bc
a1:
	V = *(*int32)(unsafe.Add(a, uint32(i)))
	if uint32(V) < 18 {
		goto bd
	}
	cN = *(*int32)(unsafe.Add(a, uint32(d)))
	if cN != V {
		cT = cN
		goto o
	}
	e1 = m.G0
	F = e1 - 16
	m.G0 = F
	cO = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if uint32(cO) < 18 {
		cQ = cO
		goto be
	}
	cP = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if cP < 0 {
		goto bf
	}
	cQ = cP
be:
	Fn2869(m, F+8, l0, int32(1)<<(uint(32-base.I32_clz(cQ))%32))
	a = m.M
	aF = *(*int32)(unsafe.Add(a, uint32(F)+8))
	if aF == -1 {
		goto bg
	}
	if aF != 0 {
		goto bh
	}
	cR = m.G1
	Fn296(m, cR+201954, 17, cR+523536)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a0:
	U = *(*int32)(unsafe.Add(a, uint32(i)))
	if uint32(U) < 18 {
		goto bi
	}
	cz = *(*int32)(unsafe.Add(a, uint32(d)))
	if cz != U {
		cF = cz
		goto p
	}
	eR = m.G0
	D = eR - 16
	m.G0 = D
	cA = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if uint32(cA) < 18 {
		cC = cA
		goto bj
	}
	cB = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if cB < 0 {
		goto bk
	}
	cC = cB
bj:
	Fn2869(m, D+8, l0, int32(1)<<(uint(32-base.I32_clz(cC))%32))
	a = m.M
	aC = *(*int32)(unsafe.Add(a, uint32(D)+8))
	if aC == -1 {
		goto bl
	}
	if aC != 0 {
		goto bm
	}
	cD = m.G1
	Fn296(m, cD+201954, 17, cD+523536)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aZ:
	T = *(*int32)(unsafe.Add(a, uint32(i)))
	if uint32(T) < 18 {
		goto bn
	}
	cl = *(*int32)(unsafe.Add(a, uint32(d)))
	if cl != T {
		cr = cl
		goto q
	}
	eH = m.G0
	B = eH - 16
	m.G0 = B
	cm = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if uint32(cm) < 18 {
		co = cm
		goto bo
	}
	cn = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if cn < 0 {
		goto bp
	}
	co = cn
bo:
	Fn2869(m, B+8, l0, int32(1)<<(uint(32-base.I32_clz(co))%32))
	a = m.M
	az = *(*int32)(unsafe.Add(a, uint32(B)+8))
	if az == -1 {
		goto bq
	}
	if az != 0 {
		goto br
	}
	cp = m.G1
	Fn296(m, cp+201954, 17, cp+523536)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aY:
	S = *(*int32)(unsafe.Add(a, uint32(i)))
	if uint32(S) < 18 {
		goto bs
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(d)))
	if b7 != S {
		cd = b7
		goto r
	}
	ex = m.G0
	z = ex - 16
	m.G0 = z
	b8 = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if uint32(b8) < 18 {
		ca = b8
		goto bt
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if b9 < 0 {
		goto bu
	}
	ca = b9
bt:
	Fn2869(m, z+8, l0, int32(1)<<(uint(32-base.I32_clz(ca))%32))
	a = m.M
	aw = *(*int32)(unsafe.Add(a, uint32(z)+8))
	if aw == -1 {
		goto bv
	}
	if aw != 0 {
		goto bw
	}
	cb = m.G1
	Fn296(m, cb+201954, 17, cb+523536)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aX:
	g = -436206829
	goto b
aW:
	g = -436206847
	goto b
aV:
	g = -436206848
	goto b
bs:
	if S != 17 {
		cj = S
		ay = i
		ck = d
		goto s
	}
	eC = m.G0
	A = eC - 16
	m.G0 = A
	ce = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if uint32(ce) < 18 {
		cg = ce
		goto bx
	}
	cf = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if cf < 0 {
		goto by
	}
	cg = cf
bx:
	Fn2869(m, A+8, l0, int32(1)<<(uint(32-base.I32_clz(cg))%32))
	a = m.M
	ax = *(*int32)(unsafe.Add(a, uint32(A)+8))
	if ax == -1 {
		goto bz
	}
	if ax != 0 {
		goto bA
	}
	ch = m.G1
	Fn296(m, ch+201954, 17, ch+523536)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
r:
	eA = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(eA+cd<<2))) = -436206840
	eB = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = eB + 1
	g = -436206847
	goto b
bB:
	ez = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	cd = ez
	goto r
bw:
	ey = *(*int32)(unsafe.Add(a, uint32(z)+12))
	Fn194(m, aw, ey)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bu:
	cc = m.G1
	Fn191(m, cc+201954, 17, cc+523796)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bv:
	m.G0 = z + 16
	goto bB
s:
	*(*int32)(unsafe.Add(a, uint32(ck+cj<<2))) = -436206840
	eG = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = eG + 1
	g = -436206847
	goto b
bC:
	eE = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	eF = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	cj = eE
	ay = d
	ck = eF
	goto s
bA:
	eD = *(*int32)(unsafe.Add(a, uint32(A)+12))
	Fn194(m, ax, eD)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
by:
	ci = m.G1
	Fn191(m, ci+201954, 17, ci+523796)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bz:
	m.G0 = A + 16
	goto bC
bn:
	if T != 17 {
		cx = T
		aB = i
		cy = d
		goto t
	}
	eM = m.G0
	C = eM - 16
	m.G0 = C
	cs = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if uint32(cs) < 18 {
		cu = cs
		goto bD
	}
	ct = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if ct < 0 {
		goto bE
	}
	cu = ct
bD:
	Fn2869(m, C+8, l0, int32(1)<<(uint(32-base.I32_clz(cu))%32))
	a = m.M
	aA = *(*int32)(unsafe.Add(a, uint32(C)+8))
	if aA == -1 {
		goto bF
	}
	if aA != 0 {
		goto bG
	}
	cv = m.G1
	Fn296(m, cv+201954, 17, cv+523536)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	eK = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(eK+cr<<2))) = -2130702479
	eL = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = eL + 1
	g = -2113925262
	goto b
bH:
	eJ = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	cr = eJ
	goto q
br:
	eI = *(*int32)(unsafe.Add(a, uint32(B)+12))
	Fn194(m, az, eI)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bp:
	cq = m.G1
	Fn191(m, cq+201954, 17, cq+523796)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bq:
	m.G0 = B + 16
	goto bH
t:
	*(*int32)(unsafe.Add(a, uint32(cy+cx<<2))) = -2130702479
	eQ = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = eQ + 1
	g = -2113925262
	goto b
bI:
	eO = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	eP = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	cx = eO
	aB = d
	cy = eP
	goto t
bG:
	eN = *(*int32)(unsafe.Add(a, uint32(C)+12))
	Fn194(m, aA, eN)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bE:
	cw = m.G1
	Fn191(m, cw+201954, 17, cw+523796)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bF:
	m.G0 = C + 16
	goto bI
bi:
	if U != 17 {
		cL = U
		aE = i
		cM = d
		goto u
	}
	eW = m.G0
	E = eW - 16
	m.G0 = E
	cG = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if uint32(cG) < 18 {
		cI = cG
		goto bJ
	}
	cH = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if cH < 0 {
		goto bK
	}
	cI = cH
bJ:
	Fn2869(m, E+8, l0, int32(1)<<(uint(32-base.I32_clz(cI))%32))
	a = m.M
	aD = *(*int32)(unsafe.Add(a, uint32(E)+8))
	if aD == -1 {
		goto bL
	}
	if aD != 0 {
		goto bM
	}
	cJ = m.G1
	Fn296(m, cJ+201954, 17, cJ+523536)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	eU = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(eU+cF<<2))) = -2130702479
	eV = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = eV + 1
	g = -2080370828
	goto b
bN:
	eT = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	cF = eT
	goto p
bm:
	eS = *(*int32)(unsafe.Add(a, uint32(D)+12))
	Fn194(m, aC, eS)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bk:
	cE = m.G1
	Fn191(m, cE+201954, 17, cE+523796)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bl:
	m.G0 = D + 16
	goto bN
u:
	*(*int32)(unsafe.Add(a, uint32(cM+cL<<2))) = -2130702479
	e0 = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = e0 + 1
	g = -2080370828
	goto b
bO:
	eY = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	eZ = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	cL = eY
	aE = d
	cM = eZ
	goto u
bM:
	eX = *(*int32)(unsafe.Add(a, uint32(E)+12))
	Fn194(m, aD, eX)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bK:
	cK = m.G1
	Fn191(m, cK+201954, 17, cK+523796)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bL:
	m.G0 = E + 16
	goto bO
v:
	g = -2113925248
	goto b
bd:
	if V != 17 {
		cZ = V
		aH = i
		c0 = d
		goto w
	}
	e6 = m.G0
	G = e6 - 16
	m.G0 = G
	cU = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if uint32(cU) < 18 {
		cW = cU
		goto bP
	}
	cV = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if cV < 0 {
		goto bQ
	}
	cW = cV
bP:
	Fn2869(m, G+8, l0, int32(1)<<(uint(32-base.I32_clz(cW))%32))
	a = m.M
	aG = *(*int32)(unsafe.Add(a, uint32(G)+8))
	if aG == -1 {
		goto bR
	}
	if aG != 0 {
		goto bS
	}
	cX = m.G1
	Fn296(m, cX+201954, 17, cX+523536)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	e4 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(e4+cT<<2))) = -2130702479
	e5 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = e5 + 1
	goto v
bT:
	e3 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	cT = e3
	goto o
bh:
	e2 = *(*int32)(unsafe.Add(a, uint32(F)+12))
	Fn194(m, aF, e2)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bf:
	cS = m.G1
	Fn191(m, cS+201954, 17, cS+523796)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bg:
	m.G0 = F + 16
	goto bT
w:
	*(*int32)(unsafe.Add(a, uint32(c0+cZ<<2))) = -2130702479
	fa = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = fa + 1
	goto v
bU:
	e8 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	e9 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	cZ = e8
	aH = d
	c0 = e9
	goto w
bS:
	e7 = *(*int32)(unsafe.Add(a, uint32(G)+12))
	Fn194(m, aG, e7)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bQ:
	cY = m.G1
	Fn191(m, cY+201954, 17, cY+523796)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bR:
	m.G0 = G + 16
	goto bU
a2:
	if W != 17 {
		dd = W
		aK = i
		de = d
		goto x
	}
	fg = m.G0
	I = fg - 16
	m.G0 = I
	c8 = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if uint32(c8) < 18 {
		da = c8
		goto bV
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if c9 < 0 {
		goto bW
	}
	da = c9
bV:
	Fn2869(m, I+8, l0, int32(1)<<(uint(32-base.I32_clz(da))%32))
	a = m.M
	aJ = *(*int32)(unsafe.Add(a, uint32(I)+8))
	if aJ == -1 {
		goto bX
	}
	if aJ != 0 {
		goto bY
	}
	db = m.G1
	Fn296(m, db+201954, 17, db+523536)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	fe = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(fe+c7<<2))) = g
	ff = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ff + 1
	goto c
bZ:
	fd = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	c7 = fd
	goto m
a6:
	fc = *(*int32)(unsafe.Add(a, uint32(H)+12))
	Fn194(m, aI, fc)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a4:
	c6 = m.G1
	Fn191(m, c6+201954, 17, c6+523796)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a5:
	m.G0 = H + 16
	goto bZ
x:
	*(*int32)(unsafe.Add(a, uint32(de+dd<<2))) = g
	fk = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = fk + 1
	goto c
b0:
	fi = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	fj = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	dd = fi
	aK = d
	de = fj
	goto x
bY:
	fh = *(*int32)(unsafe.Add(a, uint32(I)+12))
	Fn194(m, aJ, fh)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bW:
	dc = m.G1
	Fn191(m, dc+201954, 17, dc+523796)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bX:
	m.G0 = I + 16
	goto b0
aG:
	fA = m.G1
	ab = fA + 523112
	fB = m.G0
	c = fB - 32
	m.G0 = c
	if uint32(f) < uint32(e) {
		goto b1
	}
	if uint32(f) < uint32(f) {
		goto b2
	}
	fC = m.G2
	ac = base.I64_extend_i32_u(fC+32) << 32
	if uint32(e) <= uint32(f) {
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = ac | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = ac | base.I64_extend_i32_u(c+8)
	fD = m.G1
	Fn217(m, fD+1206, c+16, ab)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aE:
	f = fm
	goto aF
aH:
	dh = fo
	goto aI
aO:
	fv = *(*int32)(unsafe.Add(a, uint32(j)+28))
	if uint32(fv) <= uint32(o) {
		goto b4
	}
	fw = Fn2836(m, j, o)
	a = m.M
	p = fw
	goto d
aN:
	dk = int32(uint32(o) >> 6)
	fr = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if uint32(dk) < uint32(fr) {
		goto b5
	}
	fs = *(*int32)(unsafe.Add(a, uint32(j)+20))
	p = fs + -1
	goto d
aL:
	dj = 4095
	goto aM
b5:
	ft = *(*int32)(unsafe.Add(a, uint32(j)+4))
	fu = int32(*(*uint16)(unsafe.Add(a, uint32(ft+dk<<1))))
	p = aL&63 + fu
	goto d
b4:
	fx = *(*int32)(unsafe.Add(a, uint32(j)+20))
	p = fx + -2
	goto d
aP:
	dl = fy + p<<2
	goto aQ
aR:
	dn = dm << 24
	goto aS
aT:
	aN = l
	aP = l + 4
	aR = 0
	aM = aN
	aO = aP
	aQ = aR
b6:
	dp = *(*int32)(unsafe.Add(a, uint32(aM)+4))
	dq = 24
	dr = int32(uint32(dp) >> (uint(dq) % 32))
	ds = *(*int32)(unsafe.Add(a, uint32(aM)))
	if uint32(int32(uint32(ds)>>(uint(dq)%32))) <= uint32(dr) {
		goto b7
	}
	aa = aQ
	dt = ds
b8:
	*(*int32)(unsafe.Add(a, uint32(l+aa+4))) = dt
	if aa != 0 {
		goto b9
	}
	dx = l
ca:
	*(*int32)(unsafe.Add(a, uint32(dx))) = dp
b7:
	dy = 4
	dz = aO + dy
	if dz != l+Y<<2 {
		aN = aO
		aP = dz
		aR = aQ + dy
		aM = aN
		aO = aP
		aQ = aR
		goto b6
	}
	goto l
cb:
	dx = dv + 4
	goto ca
b9:
	du = aa + -4
	dv = du + l
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	if uint32(dr) < uint32(int32(uint32(dw)>>24)) {
		aa = du
		dt = dw
		goto b8
	}
	goto cb
b3:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = ac | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = ac | base.I64_extend_i32_u(c+8)
	fI = m.G1
	Fn217(m, fI+1881, c+16, ab)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b2:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = f
	fG = m.G2
	dC = base.I64_extend_i32_u(fG+32) << 32
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = dC | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = dC | base.I64_extend_i32_u(c+8)
	fH = m.G1
	Fn217(m, fH+1881, c+16, ab)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b1:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = f
	fE = m.G2
	dB = base.I64_extend_i32_u(fE+32) << 32
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = dB | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = dB | base.I64_extend_i32_u(c+8)
	fF = m.G1
	Fn217(m, fF+1824, c+16, ab)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2861(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var dV, b, ak, P, al, a0, a1, a2, a3, a4, a5, dW, a6, Q, a7, dX int32
	var t, a8, a9, ba, am, bb, bc, dY, dZ, bd, d0, d1, d2, u, be, bf int32
	var bg, an, bh, bi, d3, d4, d5, bj, bk, ao, d6, ap, bl, R, bm, d7 int32
	var v, bn, bo, bp, aq, bq, br, d8, d9, bs, bt, ea, eb, ec, w, bu int32
	var bv, bw, ar, bx, by, ed, ee, ef, as, bz, bA, bB, eg, S, n, p int32
	var T, bC, at, bD, bE, eh, ei, ej, ek, el, em, en, au, bF, av, U int32
	var bG, eo, x, bH, bI, bJ, aw, bK, bL, ep, eq, bM, er, es, bN, et int32
	var y, bO, bP, bQ, ax, bR, bS, eu, ev, ew, bT, bU, ay, ex, bV, ey int32
	var ez, eA, eB, eC, eD, i, e, d, j, az, bW, eE, bX, g, bY, V int32
	var bZ, b0, eF, b1, W, b2, z, eG, eH, aA, b3, b4, q, l, eI, b5 int32
	var b6, eJ, eK, eL, eM, eN, eO, eP, A, eQ, eR, eS, b7, eT, eU, b8 int32
	var B, X, b9, Y, ca, eV, C, cb, cc, cd, aB, ce, cf, eW, eX, cg int32
	var eY, eZ, e0, D, ch, ci, cj, aC, ck, cl, e1, e2, e3, cm, aD, cn int32
	var e4, co, Z, cp, e5, E, cq, cr, cs, aE, ct, cu, e6, e7, cv, e8 int32
	var e9, fa, F, cw, cx, cy, aF, cz, cA, fb, fc, fd, cB, aG, cC, fe int32
	var aa, cD, ff, G, cE, cF, cG, aH, cH, cI, fg, fh, cJ, fi, fj, fk int32
	var H, cK, cL, cM, aI, cN, cO, fl, fm, fn, cP, aJ, cQ, fo, ab, cR int32
	var fp, I, cS, cT, cU, aK, cV, cW, fq, fr, cX, fs, ft, fu, J, cY int32
	var cZ, c0, aL, c1, c2, fv, fw, fx, c3, aM, c4, fy, ac, c5, fz, K int32
	var c6, c7, c8, aN, c9, da, fA, fB, db, fC, fD, fE, L, dc, dd, de int32
	var aO, df, dg, fF, fG, fH, dh, aP, di, fI, h, ad, dj, fJ, N, dk int32
	var dl, dm, aQ, dn, do, fK, fL, dp, fM, fN, fO, O, dq, dr, ds, aR int32
	var dt, du, fP, fQ, fR, dv, aS, dw, fS, fT, fU, ae, fV, f, af, k int32
	var dx, dy, fW, dz, o, ag, dA, aT, r, fX, dB, fY, dC, fZ, f0, f1 int32
	var f2, f3, f4, f5, s, f6, f7, dD, dE, dF, dG, aU, aV, aW, aX, aY int32
	var aZ, dH, dI, dJ, dK, ah, dL, dM, dN, dO, dP, dQ, dR, f8, ai, f9 int32
	var c, ga, gb, gc, gd, ge, gf, gg int32
	var dS, aj, dT, dU int64
	_ = fV
	dV = m.G0
	b = dV - 112
	m.G0 = b
	ak = l1 + -44032
	if 11171 < uint32(ak) {
		goto D
	}
	P = l0 + 4
	al = l0 + 72
	a0 = 65535
	a1 = ak & a0
	a2 = 28
	a3 = base.I32_rem_u_s(a1, a2)
	a4 = 588
	a5 = base.I32_div_u_s(a1, a4)
	dW = base.I32_div_u_s((ak-a5*a4)&a0, a2)
	a6 = dW + 4449
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if uint32(Q) < 18 {
		goto E
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if a7 != Q {
		bd = a7
		goto g
	}
	dX = m.G0
	t = dX - 16
	m.G0 = t
	a8 = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if uint32(a8) < 18 {
		ba = a8
		goto F
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if a9 < 0 {
		goto G
	}
	ba = a9
F:
	Fn2869(m, t+8, l0, int32(1)<<(uint(32-base.I32_clz(ba))%32))
	a = m.M
	am = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if am == -1 {
		goto H
	}
	if am != 0 {
		goto I
	}
	bb = m.G1
	Fn296(m, bb+201954, 17, bb+523536)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	d = l0 + 4
	j = l0 + 72
	az = l0 + 76
d:
	dS = *(*int64)(unsafe.Add(a, uint32(az)))
	bW = -1
	*(*int32)(unsafe.Add(a, uint32(az))) = bW
	eE = *(*int32)(unsafe.Add(a, uint32(az)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = eE
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = dS
	bX = base.I32_wrap_i64(dS)
	if bX != bW {
		B = bX
		goto J
	}
	g = b + 40
	bY = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	V = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	bZ = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	b0 = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	if b0 == 0 {
		goto K
	}
	eF = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+144)))
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+145)))
	W = V
L:
	if W == bZ {
		goto h
	}
	b2 = W + 4
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = b2
	z = *(*int32)(unsafe.Add(a, uint32(W)))
	if uint32(z) < uint32(bY) {
		b3 = z
		goto i
	}
	Fn2872(m, g, eF, z, b0)
	a = m.M
	eG = *(*int32)(unsafe.Add(a, uint32(g)))
	if eG == -1 {
		q = z
		goto j
	}
	eH = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if eH != -1 {
		goto c
	}
	if b1 == 1 {
		W = b2
		goto L
	}
	switch b1 {
	default:
	case 1:
		goto M
	case 2:
		goto N
	}
c:
	b8 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if b8 == -1 {
		goto k
	}
	B = b8
J:
	X = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if X&-256 != 55296 {
		goto O
	}
	b9 = X<<24 | B
	Y = *(*int32)(unsafe.Add(a, uint32(j)))
	if uint32(Y) < 18 {
		goto P
	}
	ca = *(*int32)(unsafe.Add(a, uint32(d)))
	if ca != Y {
		cg = ca
		goto l
	}
	eV = m.G0
	C = eV - 16
	m.G0 = C
	cb = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if uint32(cb) < 18 {
		cd = cb
		goto Q
	}
	cc = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if cc < 0 {
		goto R
	}
	cd = cc
Q:
	Fn2869(m, C+8, l0, int32(1)<<(uint(32-base.I32_clz(cd))%32))
	a = m.M
	aB = *(*int32)(unsafe.Add(a, uint32(C)+8))
	if aB == -1 {
		goto S
	}
	if aB != 0 {
		goto T
	}
	ce = m.G1
	Fn296(m, ce+201954, 17, ce+523536)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
D:
	S = 0
	if uint32(l2) < 2 {
		i = l1
		e = S
		goto a
	}
	n = int32(uint32(l2) >> 16)
	if 1 < uint32(l2&65535) {
		goto U
	}
	p = n & 4095
	T = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	if uint32(p) < uint32(T) {
		goto V
	}
	bC = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	at = bC + T
	if uint32(p) < uint32(at) {
		goto W
	}
	bD = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	bE = bD + at
	if uint32(p) < uint32(bE) {
		goto X
	}
	eh = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	ei = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	Fn2864(m, b+32, l0, n, p-bE, eh, ei)
	a = m.M
	ej = *(*int32)(unsafe.Add(a, uint32(b)+36))
	ek = *(*int32)(unsafe.Add(a, uint32(b)+32))
	i = ek
	e = ej
	goto a
m:
	ap = a5 | 4352
	if a3 != 0 {
		goto Y
	}
	i = ap
	e = 1
	goto a
E:
	if Q != 17 {
		bj = P
		bk = Q
		ao = al
		goto n
	}
	d2 = m.G0
	u = d2 - 16
	m.G0 = u
	be = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if uint32(be) < 18 {
		bg = be
		goto Z
	}
	bf = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if bf < 0 {
		goto aa
	}
	bg = bf
Z:
	Fn2869(m, u+8, l0, int32(1)<<(uint(32-base.I32_clz(bg))%32))
	a = m.M
	an = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if an == -1 {
		goto ab
	}
	if an != 0 {
		goto ac
	}
	bh = m.G1
	Fn296(m, bh+201954, 17, bh+523536)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	d0 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(d0+bd<<2))) = a6
	d1 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = d1 + 1
	goto m
ad:
	dZ = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bd = dZ
	goto g
I:
	dY = *(*int32)(unsafe.Add(a, uint32(t)+12))
	Fn194(m, am, dY)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
G:
	bc = m.G1
	Fn191(m, bc+201954, 17, bc+523796)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
H:
	m.G0 = t + 16
	goto ad
n:
	*(*int32)(unsafe.Add(a, uint32(bj+bk<<2))) = a6
	d6 = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = d6 + 1
	goto m
ae:
	d4 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d5 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bj = d5
	bk = d4
	ao = P
	goto n
ac:
	d3 = *(*int32)(unsafe.Add(a, uint32(u)+12))
	Fn194(m, an, d3)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	bi = m.G1
	Fn191(m, bi+201954, 17, bi+523796)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	m.G0 = u + 16
	goto ae
Y:
	bl = a3 + 4519
	R = *(*int32)(unsafe.Add(a, uint32(al)))
	if uint32(R) < 18 {
		goto af
	}
	bm = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if bm != R {
		bs = bm
		goto o
	}
	d7 = m.G0
	v = d7 - 16
	m.G0 = v
	bn = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if uint32(bn) < 18 {
		bp = bn
		goto ag
	}
	bo = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if bo < 0 {
		goto ah
	}
	bp = bo
ag:
	Fn2869(m, v+8, l0, int32(1)<<(uint(32-base.I32_clz(bp))%32))
	a = m.M
	aq = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if aq == -1 {
		goto ai
	}
	if aq != 0 {
		goto aj
	}
	bq = m.G1
	Fn296(m, bq+201954, 17, bq+523536)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
af:
	if R == 17 {
		goto ak
	}
	as = al
	bz = R
	bA = P
al:
	bB = 2
	*(*int32)(unsafe.Add(a, uint32(bA+bz<<(uint(bB)%32)))) = bl
	eg = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(as))) = eg + 1
	i = ap
	e = bB
	goto a
o:
	bt = 2
	ea = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(ea+bs<<(uint(bt)%32)))) = bl
	eb = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = eb + 1
	i = ap
	e = bt
	goto a
am:
	d9 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bs = d9
	goto o
aj:
	d8 = *(*int32)(unsafe.Add(a, uint32(v)+12))
	Fn194(m, aq, d8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ah:
	br = m.G1
	Fn191(m, br+201954, 17, br+523796)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ai:
	m.G0 = v + 16
	goto am
ak:
	ec = m.G0
	w = ec - 16
	m.G0 = w
	bu = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if uint32(bu) < 18 {
		bw = bu
		goto an
	}
	bv = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if bv < 0 {
		goto ao
	}
	bw = bv
an:
	Fn2869(m, w+8, l0, int32(1)<<(uint(32-base.I32_clz(bw))%32))
	a = m.M
	ar = *(*int32)(unsafe.Add(a, uint32(w)+8))
	if ar == -1 {
		goto ap
	}
	if ar != 0 {
		goto aq
	}
	bx = m.G1
	Fn296(m, bx+201954, 17, bx+523536)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ar:
	ee = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ef = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	as = P
	bz = ee
	bA = ef
	goto al
aq:
	ed = *(*int32)(unsafe.Add(a, uint32(w)+12))
	Fn194(m, ar, ed)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ao:
	by = m.G1
	Fn191(m, by+201954, 17, by+523796)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ap:
	m.G0 = w + 16
	goto ar
as:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 1605
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = 6889127544371
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = 6906307412000
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 6902012446282
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 6889127544377
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 137438955079
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 6889127544388
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = 6764573491232
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 6910602380868
	Fn2866(m, l0, b+40)
	a = m.M
	i = 1589
	e = 17
	goto a
W:
	eB = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	Fn2864(m, b+16, l0, n, p-T, eB, bC)
	a = m.M
	eC = *(*int32)(unsafe.Add(a, uint32(b)+20))
	eD = *(*int32)(unsafe.Add(a, uint32(b)+16))
	i = eD
	e = eC
	goto a
V:
	ey = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	Fn2865(m, b+8, l0, n, p, ey, T)
	a = m.M
	ez = *(*int32)(unsafe.Add(a, uint32(b)+12))
	eA = *(*int32)(unsafe.Add(a, uint32(b)+8))
	i = eA
	e = ez
	goto a
U:
	if n == 0 {
		goto at
	}
	if uint32(n^-1058816) < 4293855232 {
		goto au
	}
	au = n | -16777216
av:
	bF = l2 & 65535
	if uint32(bF^-1058816) < 4293855232 {
		goto aw
	}
	av = bF
ax:
	U = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if uint32(U) < 18 {
		goto ay
	}
	bG = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if bG != U {
		bM = bG
		goto p
	}
	eo = m.G0
	x = eo - 16
	m.G0 = x
	bH = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if uint32(bH) < 18 {
		bJ = bH
		goto az
	}
	bI = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if bI < 0 {
		goto aA
	}
	bJ = bI
az:
	Fn2869(m, x+8, l0, int32(1)<<(uint(32-base.I32_clz(bJ))%32))
	a = m.M
	aw = *(*int32)(unsafe.Add(a, uint32(x)+8))
	if aw == -1 {
		goto aB
	}
	if aw != 0 {
		goto aC
	}
	bK = m.G1
	Fn296(m, bK+201954, 17, bK+523536)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
X:
	el = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	Fn2865(m, b+24, l0, n, p-at, el, bD)
	a = m.M
	em = *(*int32)(unsafe.Add(a, uint32(b)+28))
	en = *(*int32)(unsafe.Add(a, uint32(b)+24))
	i = en
	e = em
	goto a
at:
	if l2&65535 == 3 {
		goto as
	}
	if uint32(l2^-1058816) < 4293855232 {
		goto aD
	}
	bV = l2
aE:
	i = bV
	e = S
	goto a
au:
	au = -16711683
	goto av
aw:
	av = 65533
	goto ax
ay:
	bN = l0 + 4
	if U == 17 {
		goto aF
	}
	bT = U
	bU = bN
	ay = l0 + 72
aG:
	*(*int32)(unsafe.Add(a, uint32(bU+bT<<2))) = au
	ex = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = ex + 1
	i = av
	e = S
	goto a
p:
	er = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(er+bM<<2))) = au
	es = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = es + 1
	i = av
	e = S
	goto a
aH:
	eq = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bM = eq
	goto p
aC:
	ep = *(*int32)(unsafe.Add(a, uint32(x)+12))
	Fn194(m, aw, ep)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aA:
	bL = m.G1
	Fn191(m, bL+201954, 17, bL+523796)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aB:
	m.G0 = x + 16
	goto aH
aF:
	et = m.G0
	y = et - 16
	m.G0 = y
	bO = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if uint32(bO) < 18 {
		bQ = bO
		goto aI
	}
	bP = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if bP < 0 {
		goto aJ
	}
	bQ = bP
aI:
	Fn2869(m, y+8, l0, int32(1)<<(uint(32-base.I32_clz(bQ))%32))
	a = m.M
	ax = *(*int32)(unsafe.Add(a, uint32(y)+8))
	if ax == -1 {
		goto aK
	}
	if ax != 0 {
		goto aL
	}
	bR = m.G1
	Fn296(m, bR+201954, 17, bR+523536)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aM:
	ev = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ew = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bT = ev
	bU = ew
	ay = bN
	goto aG
aL:
	eu = *(*int32)(unsafe.Add(a, uint32(y)+12))
	Fn194(m, ax, eu)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aJ:
	bS = m.G1
	Fn191(m, bS+201954, 17, bS+523796)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aK:
	m.G0 = y + 16
	goto aM
aD:
	bV = 65533
	goto aE
k:
	fU = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	fV = base.B2i32(17 < uint32(ae))
	if 17 < uint32(ae) {
		goto aN
	}
	f = ae
aO:
	if uint32(f) < uint32(e) {
		goto aP
	}
	af = f - e
	if uint32(af) < 2 {
		goto q
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	dx = 2
	dy = e << (uint(dx) % 32)
	fW = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 17 < uint32(ae) {
		goto aQ
	}
	dz = d
aR:
	o = dz + dy
	ag = o
	dA = f<<(uint(dx)%32) - dy
aS:
	aT = *(*int32)(unsafe.Add(a, uint32(ag)))
	if uint32(aT) < 4278190080 {
		goto aT
	}
	r = aT & 16777215
	fX = int32(*(*uint8)(unsafe.Add(a, uint32(k)+44)))
	if fX != 0 {
		goto aU
	}
	dB = 65535
aV:
	if uint32(r) <= uint32(dB) {
		goto aW
	}
	if uint32(r) < 1114112 {
		goto aX
	}
	fY = *(*int32)(unsafe.Add(a, uint32(k)+20))
	s = fY + -1
e:
	f6 = *(*int32)(unsafe.Add(a, uint32(k)+16))
	f7 = *(*int32)(unsafe.Add(a, uint32(k)+20))
	if uint32(s) < uint32(f7) {
		goto aY
	}
	dD = k
aZ:
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	if dE&-256 == 55296 {
		goto a0
	}
	dF = 0
a1:
	*(*int32)(unsafe.Add(a, uint32(ag))) = dF | r
aT:
	dG = dA + -4
	if dG != 0 {
		ag = ag + 4
		dA = dG
		goto aS
	}
	if uint32(af) < 21 {
		goto a2
	}
	Fn2829(m, o, af)
	a = m.M
q:
	m.G0 = b + 112
	return i
a3:
	fT = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = fT
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = X
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = B
	goto k
N:
	eU = 0
	*(*uint8)(unsafe.Add(a, uint32(g)+8)) = uint8(eU)
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = 65533
	*(*int32)(unsafe.Add(a, uint32(g))) = z
	goto c
M:
	base.Wasm_trap_unreachable()
	for {
	}
j:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	eI = int32(*(*uint8)(unsafe.Add(a, uint32(l)+44)))
	if eI != 0 {
		goto a4
	}
	b5 = 65535
a5:
	if uint32(b5) < uint32(q) {
		goto a6
	}
	b6 = int32(uint32(q) >> 6)
	eJ = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if uint32(b6) < uint32(eJ) {
		goto a7
	}
	eK = *(*int32)(unsafe.Add(a, uint32(l)+20))
	A = eK + -1
f:
	eQ = 0
	*(*uint8)(unsafe.Add(a, uint32(g)+8)) = uint8(eQ)
	*(*int32)(unsafe.Add(a, uint32(g))) = q
	eR = *(*int32)(unsafe.Add(a, uint32(l)+16))
	eS = *(*int32)(unsafe.Add(a, uint32(l)+20))
	if uint32(A) < uint32(eS) {
		goto a8
	}
	b7 = l
a9:
	eT = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = eT
	goto c
h:
	*(*int32)(unsafe.Add(a, uint32(g))) = -1
	goto c
i:
	b4 = 0
	*(*uint8)(unsafe.Add(a, uint32(g)+8)) = uint8(b4)
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = b4
	*(*int32)(unsafe.Add(a, uint32(g))) = b3
	goto c
K:
	if V == bZ {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = V + 4
	aA = *(*int32)(unsafe.Add(a, uint32(V)))
	if uint32(bY) <= uint32(aA) {
		q = aA
		goto j
	}
	b3 = aA
	goto i
a6:
	eN = *(*int32)(unsafe.Add(a, uint32(l)+28))
	if uint32(eN) <= uint32(q) {
		goto ba
	}
	eO = Fn2836(m, l, q)
	a = m.M
	A = eO
	goto f
a4:
	b5 = 4095
	goto a5
a7:
	eL = *(*int32)(unsafe.Add(a, uint32(l)+4))
	eM = int32(*(*uint16)(unsafe.Add(a, uint32(eL+b6<<1))))
	A = q&63 + eM
	goto f
ba:
	eP = *(*int32)(unsafe.Add(a, uint32(l)+20))
	A = eP + -2
	goto f
a8:
	b7 = eR + A<<2
	goto a9
O:
	if X != 2 {
		goto a3
	}
	co = -16711683
	switch B + -832 {
	case 0:
		goto bb
	case 1:
		goto bc
	case 2:
		h = co
		goto b
	case 3:
		goto bd
	case 4:
		goto be
	default:
	}
	switch B + -3955 {
	case 0:
		goto bf
	default:
		h = co
	case 2:
		goto bg
	case 14:
		goto bh
	}
b:
	ad = *(*int32)(unsafe.Add(a, uint32(j)))
	if uint32(ad) < 18 {
		goto bi
	}
	dj = *(*int32)(unsafe.Add(a, uint32(d)))
	if dj != ad {
		dp = dj
		goto r
	}
	fJ = m.G0
	N = fJ - 16
	m.G0 = N
	dk = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if uint32(dk) < 18 {
		dm = dk
		goto bj
	}
	dl = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if dl < 0 {
		goto bk
	}
	dm = dl
bj:
	Fn2869(m, N+8, l0, int32(1)<<(uint(32-base.I32_clz(dm))%32))
	a = m.M
	aQ = *(*int32)(unsafe.Add(a, uint32(N)+8))
	if aQ == -1 {
		goto bl
	}
	if aQ != 0 {
		goto bm
	}
	dn = m.G1
	Fn296(m, dn+201954, 17, dn+523536)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
P:
	if Y != 17 {
		cm = Y
		aD = j
		cn = d
		goto s
	}
	e0 = m.G0
	D = e0 - 16
	m.G0 = D
	ch = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if uint32(ch) < 18 {
		cj = ch
		goto bn
	}
	ci = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if ci < 0 {
		goto bo
	}
	cj = ci
bn:
	Fn2869(m, D+8, l0, int32(1)<<(uint(32-base.I32_clz(cj))%32))
	a = m.M
	aC = *(*int32)(unsafe.Add(a, uint32(D)+8))
	if aC == -1 {
		goto bp
	}
	if aC != 0 {
		goto bq
	}
	ck = m.G1
	Fn296(m, ck+201954, 17, ck+523536)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	eY = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(eY+cg<<2))) = b9
	eZ = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = eZ + 1
	goto d
br:
	eX = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	cg = eX
	goto l
T:
	eW = *(*int32)(unsafe.Add(a, uint32(C)+12))
	Fn194(m, aB, eW)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
R:
	cf = m.G1
	Fn191(m, cf+201954, 17, cf+523796)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
S:
	m.G0 = C + 16
	goto br
s:
	*(*int32)(unsafe.Add(a, uint32(cn+cm<<2))) = b9
	e4 = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = e4 + 1
	goto d
bs:
	e2 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	e3 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	cm = e2
	aD = d
	cn = e3
	goto s
bq:
	e1 = *(*int32)(unsafe.Add(a, uint32(D)+12))
	Fn194(m, aC, e1)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bo:
	cl = m.G1
	Fn191(m, cl+201954, 17, cl+523796)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bp:
	m.G0 = D + 16
	goto bs
bh:
	ac = *(*int32)(unsafe.Add(a, uint32(j)))
	if uint32(ac) < 18 {
		goto bt
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(d)))
	if c5 != ac {
		db = c5
		goto t
	}
	fz = m.G0
	K = fz - 16
	m.G0 = K
	c6 = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if uint32(c6) < 18 {
		c8 = c6
		goto bu
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if c7 < 0 {
		goto bv
	}
	c8 = c7
bu:
	Fn2869(m, K+8, l0, int32(1)<<(uint(32-base.I32_clz(c8))%32))
	a = m.M
	aN = *(*int32)(unsafe.Add(a, uint32(K)+8))
	if aN == -1 {
		goto bw
	}
	if aN != 0 {
		goto bx
	}
	c9 = m.G1
	Fn296(m, c9+201954, 17, c9+523536)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bg:
	ab = *(*int32)(unsafe.Add(a, uint32(j)))
	if uint32(ab) < 18 {
		goto by
	}
	cR = *(*int32)(unsafe.Add(a, uint32(d)))
	if cR != ab {
		cX = cR
		goto u
	}
	fp = m.G0
	I = fp - 16
	m.G0 = I
	cS = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if uint32(cS) < 18 {
		cU = cS
		goto bz
	}
	cT = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if cT < 0 {
		goto bA
	}
	cU = cT
bz:
	Fn2869(m, I+8, l0, int32(1)<<(uint(32-base.I32_clz(cU))%32))
	a = m.M
	aK = *(*int32)(unsafe.Add(a, uint32(I)+8))
	if aK == -1 {
		goto bB
	}
	if aK != 0 {
		goto bC
	}
	cV = m.G1
	Fn296(m, cV+201954, 17, cV+523536)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bf:
	aa = *(*int32)(unsafe.Add(a, uint32(j)))
	if uint32(aa) < 18 {
		goto bD
	}
	cD = *(*int32)(unsafe.Add(a, uint32(d)))
	if cD != aa {
		cJ = cD
		goto v
	}
	ff = m.G0
	G = ff - 16
	m.G0 = G
	cE = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if uint32(cE) < 18 {
		cG = cE
		goto bE
	}
	cF = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if cF < 0 {
		goto bF
	}
	cG = cF
bE:
	Fn2869(m, G+8, l0, int32(1)<<(uint(32-base.I32_clz(cG))%32))
	a = m.M
	aH = *(*int32)(unsafe.Add(a, uint32(G)+8))
	if aH == -1 {
		goto bG
	}
	if aH != 0 {
		goto bH
	}
	cH = m.G1
	Fn296(m, cH+201954, 17, cH+523536)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
be:
	Z = *(*int32)(unsafe.Add(a, uint32(j)))
	if uint32(Z) < 18 {
		goto bI
	}
	cp = *(*int32)(unsafe.Add(a, uint32(d)))
	if cp != Z {
		cv = cp
		goto w
	}
	e5 = m.G0
	E = e5 - 16
	m.G0 = E
	cq = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if uint32(cq) < 18 {
		cs = cq
		goto bJ
	}
	cr = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if cr < 0 {
		goto bK
	}
	cs = cr
bJ:
	Fn2869(m, E+8, l0, int32(1)<<(uint(32-base.I32_clz(cs))%32))
	a = m.M
	aE = *(*int32)(unsafe.Add(a, uint32(E)+8))
	if aE == -1 {
		goto bL
	}
	if aE != 0 {
		goto bM
	}
	ct = m.G1
	Fn296(m, ct+201954, 17, ct+523536)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bd:
	h = -436206829
	goto b
bc:
	h = -436206847
	goto b
bb:
	h = -436206848
	goto b
bI:
	if Z != 17 {
		cB = Z
		aG = j
		cC = d
		goto x
	}
	fa = m.G0
	F = fa - 16
	m.G0 = F
	cw = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if uint32(cw) < 18 {
		cy = cw
		goto bN
	}
	cx = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if cx < 0 {
		goto bO
	}
	cy = cx
bN:
	Fn2869(m, F+8, l0, int32(1)<<(uint(32-base.I32_clz(cy))%32))
	a = m.M
	aF = *(*int32)(unsafe.Add(a, uint32(F)+8))
	if aF == -1 {
		goto bP
	}
	if aF != 0 {
		goto bQ
	}
	cz = m.G1
	Fn296(m, cz+201954, 17, cz+523536)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
w:
	e8 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(e8+cv<<2))) = -436206840
	e9 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = e9 + 1
	h = -436206847
	goto b
bR:
	e7 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	cv = e7
	goto w
bM:
	e6 = *(*int32)(unsafe.Add(a, uint32(E)+12))
	Fn194(m, aE, e6)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bK:
	cu = m.G1
	Fn191(m, cu+201954, 17, cu+523796)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bL:
	m.G0 = E + 16
	goto bR
x:
	*(*int32)(unsafe.Add(a, uint32(cC+cB<<2))) = -436206840
	fe = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = fe + 1
	h = -436206847
	goto b
bS:
	fc = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	fd = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	cB = fc
	aG = d
	cC = fd
	goto x
bQ:
	fb = *(*int32)(unsafe.Add(a, uint32(F)+12))
	Fn194(m, aF, fb)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bO:
	cA = m.G1
	Fn191(m, cA+201954, 17, cA+523796)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bP:
	m.G0 = F + 16
	goto bS
bD:
	if aa != 17 {
		cP = aa
		aJ = j
		cQ = d
		goto y
	}
	fk = m.G0
	H = fk - 16
	m.G0 = H
	cK = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if uint32(cK) < 18 {
		cM = cK
		goto bT
	}
	cL = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if cL < 0 {
		goto bU
	}
	cM = cL
bT:
	Fn2869(m, H+8, l0, int32(1)<<(uint(32-base.I32_clz(cM))%32))
	a = m.M
	aI = *(*int32)(unsafe.Add(a, uint32(H)+8))
	if aI == -1 {
		goto bV
	}
	if aI != 0 {
		goto bW
	}
	cN = m.G1
	Fn296(m, cN+201954, 17, cN+523536)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
v:
	fi = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(fi+cJ<<2))) = -2130702479
	fj = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = fj + 1
	h = -2113925262
	goto b
bX:
	fh = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	cJ = fh
	goto v
bH:
	fg = *(*int32)(unsafe.Add(a, uint32(G)+12))
	Fn194(m, aH, fg)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bF:
	cI = m.G1
	Fn191(m, cI+201954, 17, cI+523796)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bG:
	m.G0 = G + 16
	goto bX
y:
	*(*int32)(unsafe.Add(a, uint32(cQ+cP<<2))) = -2130702479
	fo = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = fo + 1
	h = -2113925262
	goto b
bY:
	fm = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	fn = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	cP = fm
	aJ = d
	cQ = fn
	goto y
bW:
	fl = *(*int32)(unsafe.Add(a, uint32(H)+12))
	Fn194(m, aI, fl)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bU:
	cO = m.G1
	Fn191(m, cO+201954, 17, cO+523796)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bV:
	m.G0 = H + 16
	goto bY
by:
	if ab != 17 {
		c3 = ab
		aM = j
		c4 = d
		goto z
	}
	fu = m.G0
	J = fu - 16
	m.G0 = J
	cY = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if uint32(cY) < 18 {
		c0 = cY
		goto bZ
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if cZ < 0 {
		goto b0
	}
	c0 = cZ
bZ:
	Fn2869(m, J+8, l0, int32(1)<<(uint(32-base.I32_clz(c0))%32))
	a = m.M
	aL = *(*int32)(unsafe.Add(a, uint32(J)+8))
	if aL == -1 {
		goto b1
	}
	if aL != 0 {
		goto b2
	}
	c1 = m.G1
	Fn296(m, c1+201954, 17, c1+523536)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
u:
	fs = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(fs+cX<<2))) = -2130702479
	ft = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ft + 1
	h = -2080370828
	goto b
b3:
	fr = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	cX = fr
	goto u
bC:
	fq = *(*int32)(unsafe.Add(a, uint32(I)+12))
	Fn194(m, aK, fq)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bA:
	cW = m.G1
	Fn191(m, cW+201954, 17, cW+523796)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bB:
	m.G0 = I + 16
	goto b3
z:
	*(*int32)(unsafe.Add(a, uint32(c4+c3<<2))) = -2130702479
	fy = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = fy + 1
	h = -2080370828
	goto b
b4:
	fw = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	fx = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	c3 = fw
	aM = d
	c4 = fx
	goto z
b2:
	fv = *(*int32)(unsafe.Add(a, uint32(J)+12))
	Fn194(m, aL, fv)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b0:
	c2 = m.G1
	Fn191(m, c2+201954, 17, c2+523796)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b1:
	m.G0 = J + 16
	goto b4
A:
	h = -2113925248
	goto b
bt:
	if ac != 17 {
		dh = ac
		aP = j
		di = d
		goto B
	}
	fE = m.G0
	L = fE - 16
	m.G0 = L
	dc = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if uint32(dc) < 18 {
		de = dc
		goto b5
	}
	dd = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if dd < 0 {
		goto b6
	}
	de = dd
b5:
	Fn2869(m, L+8, l0, int32(1)<<(uint(32-base.I32_clz(de))%32))
	a = m.M
	aO = *(*int32)(unsafe.Add(a, uint32(L)+8))
	if aO == -1 {
		goto b7
	}
	if aO != 0 {
		goto b8
	}
	df = m.G1
	Fn296(m, df+201954, 17, df+523536)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
t:
	fC = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(fC+db<<2))) = -2130702479
	fD = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = fD + 1
	goto A
b9:
	fB = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	db = fB
	goto t
bx:
	fA = *(*int32)(unsafe.Add(a, uint32(K)+12))
	Fn194(m, aN, fA)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bv:
	da = m.G1
	Fn191(m, da+201954, 17, da+523796)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bw:
	m.G0 = K + 16
	goto b9
B:
	*(*int32)(unsafe.Add(a, uint32(di+dh<<2))) = -2130702479
	fI = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = fI + 1
	goto A
ca:
	fG = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	fH = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	dh = fG
	aP = d
	di = fH
	goto B
b8:
	fF = *(*int32)(unsafe.Add(a, uint32(L)+12))
	Fn194(m, aO, fF)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b6:
	dg = m.G1
	Fn191(m, dg+201954, 17, dg+523796)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b7:
	m.G0 = L + 16
	goto ca
bi:
	if ad != 17 {
		dv = ad
		aS = j
		dw = d
		goto C
	}
	fO = m.G0
	O = fO - 16
	m.G0 = O
	dq = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if uint32(dq) < 18 {
		ds = dq
		goto cb
	}
	dr = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if dr < 0 {
		goto cc
	}
	ds = dr
cb:
	Fn2869(m, O+8, l0, int32(1)<<(uint(32-base.I32_clz(ds))%32))
	a = m.M
	aR = *(*int32)(unsafe.Add(a, uint32(O)+8))
	if aR == -1 {
		goto cd
	}
	if aR != 0 {
		goto ce
	}
	dt = m.G1
	Fn296(m, dt+201954, 17, dt+523536)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
r:
	fM = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(fM+dp<<2))) = h
	fN = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = fN + 1
	goto d
cf:
	fL = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	dp = fL
	goto r
bm:
	fK = *(*int32)(unsafe.Add(a, uint32(N)+12))
	Fn194(m, aQ, fK)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bk:
	do = m.G1
	Fn191(m, do+201954, 17, do+523796)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bl:
	m.G0 = N + 16
	goto cf
C:
	*(*int32)(unsafe.Add(a, uint32(dw+dv<<2))) = h
	fS = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = fS + 1
	goto d
cg:
	fQ = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	fR = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	dv = fQ
	aS = d
	dw = fR
	goto C
ce:
	fP = *(*int32)(unsafe.Add(a, uint32(O)+12))
	Fn194(m, aR, fP)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cc:
	du = m.G1
	Fn191(m, du+201954, 17, du+523796)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cd:
	m.G0 = O + 16
	goto cg
aP:
	f8 = m.G1
	ai = f8 + 523112
	f9 = m.G0
	c = f9 - 32
	m.G0 = c
	if uint32(f) < uint32(e) {
		goto ch
	}
	if uint32(f) < uint32(f) {
		goto ci
	}
	ga = m.G2
	aj = base.I64_extend_i32_u(ga+32) << 32
	if uint32(e) <= uint32(f) {
		goto cj
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = aj | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = aj | base.I64_extend_i32_u(c+8)
	gb = m.G1
	Fn217(m, gb+1206, c+16, ai)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aN:
	f = fU
	goto aO
aQ:
	dz = fW
	goto aR
aX:
	f3 = *(*int32)(unsafe.Add(a, uint32(k)+28))
	if uint32(f3) <= uint32(r) {
		goto ck
	}
	f4 = Fn2836(m, k, r)
	a = m.M
	s = f4
	goto e
aW:
	dC = int32(uint32(r) >> 6)
	fZ = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if uint32(dC) < uint32(fZ) {
		goto cl
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(k)+20))
	s = f0 + -1
	goto e
aU:
	dB = 4095
	goto aV
cl:
	f1 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	f2 = int32(*(*uint16)(unsafe.Add(a, uint32(f1+dC<<1))))
	s = aT&63 + f2
	goto e
ck:
	f5 = *(*int32)(unsafe.Add(a, uint32(k)+20))
	s = f5 + -2
	goto e
aY:
	dD = f6 + s<<2
	goto aZ
a0:
	dF = dE << 24
	goto a1
a2:
	aV = o
	aX = o + 4
	aZ = 0
	aU = aV
	aW = aX
	aY = aZ
cm:
	dH = *(*int32)(unsafe.Add(a, uint32(aU)+4))
	dI = 24
	dJ = int32(uint32(dH) >> (uint(dI) % 32))
	dK = *(*int32)(unsafe.Add(a, uint32(aU)))
	if uint32(int32(uint32(dK)>>(uint(dI)%32))) <= uint32(dJ) {
		goto cn
	}
	ah = aY
	dL = dK
co:
	*(*int32)(unsafe.Add(a, uint32(o+ah+4))) = dL
	if ah != 0 {
		goto cp
	}
	dP = o
cq:
	*(*int32)(unsafe.Add(a, uint32(dP))) = dH
cn:
	dQ = 4
	dR = aW + dQ
	if dR != o+af<<2 {
		aV = aW
		aX = dR
		aZ = aY + dQ
		aU = aV
		aW = aX
		aY = aZ
		goto cm
	}
	goto q
cr:
	dP = dN + 4
	goto cq
cp:
	dM = ah + -4
	dN = dM + o
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	if uint32(dJ) < uint32(int32(uint32(dO)>>24)) {
		ah = dM
		dL = dO
		goto co
	}
	goto cr
cj:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = aj | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = aj | base.I64_extend_i32_u(c+8)
	gg = m.G1
	Fn217(m, gg+1881, c+16, ai)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ci:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = f
	ge = m.G2
	dU = base.I64_extend_i32_u(ge+32) << 32
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = dU | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = dU | base.I64_extend_i32_u(c+8)
	gf = m.G1
	Fn217(m, gf+1881, c+16, ai)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ch:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = f
	gc = m.G2
	dT = base.I64_extend_i32_u(gc+32) << 32
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = dT | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = dT | base.I64_extend_i32_u(c+8)
	gd = m.G1
	Fn217(m, gd+1824, c+16, ai)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2892(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int64, l7 int64) {
	a := m.M
	var cx, b, aV, aW, cy, aX, cz, aY, L, w, N, aZ, x, cA, r, O int32
	var a0, cB, a1, P, cC, cD, cE, cF, cG, cH, a2, Q, cI, a3, cJ, cK int32
	var cL, R, o, a4, a5, a6, S, y, T, a7, U, a8, a9, ba, bb, cM int32
	var bc, cN, bd, z, V, be, W, A, cO, s, X, bf, cP, bg, Y, cQ int32
	var cR, cS, cT, cU, cV, Z, bh, cW, cX, B, cY, c, cZ, c0, c1, c2 int32
	var c3, c4, c5, bi, c6, c7, c8, d, e, c9, aa, da, bj, l, db, bk int32
	var bl, ab, dc, bm, dd, bn, ac, de, bo, df, bp, ad, dg, bq, dh, br int32
	var ae, di, bs, dj, bt, af, dk, bu, dl, bv, ag, dm, bw, dn, bx, ah int32
	var do, by, dp, bz, ai, dq, bA, dr, bB, aj, ds, bC, dt, bD, ak, du int32
	var bE, dv, bF, al, dw, bG, dx, bH, am, dy, bI, dz, bJ, an, dA, bK int32
	var dB, bL, ao, dC, bM, dD, bN, ap, dE, bO, dF, bP, aq, dG, bQ, dH int32
	var bR, ar, dI, f, g, bS, k, h, C, bT, dJ, q, dK, bU, bV, dL int32
	var dM, dN, as, n, D, dO, p, u, bW, bX, bY, bZ, at, t, b0, b1 int32
	var b2, b3, b4, b5, b6, E, b7, b8, dP, dQ, b9, dR, dS, dT, dU, dV int32
	var dW, au, dX, dY, ca, dZ, d0 int32
	var d1, d2, av, cb, d3, d4, cc, F, d5, G, d6, d7, d8, aw, cd, ce int64
	var d9, cf, ax, ea, eb, ay, cg, ec, H, ch, ci, ed, cj, az, aA, aB int64
	var aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, i, j int64
	var aQ, I, J, ck, cl, cm, ee, aR, aS, v, cn, ef, co, eg, K, cp int64
	var eh, cq, ei, cr, aT, cs, ct, ej, cu, cv, aU, ek, el, cw, em, en int64
	var eo, ep, eq, er, es, et int64
	cx = m.G0
	b = cx - 80
	m.G0 = b
	if l6 != 1 {
		goto m
	}
	if l7 != 0 {
		goto n
	}
	aV = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+28)) = uint16(aV)
	*(*uint8)(unsafe.Add(a, uint32(b)+30)) = uint8(aV)
	aW = m.G1
	cy = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = cy
	d1 = *(*int64)(unsafe.Add(a, uint32(aW)+uint32(_consts[97])))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = d1
	a3 = 1
o:
	cJ = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = cJ
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = d4
	*(*uint8)(unsafe.Add(a, uint32(b)+20)) = uint8(a3)
	cK = int32(*(*uint16)(unsafe.Add(a, uint32(b)+28)))
	*(*uint16)(unsafe.Add(a, uint32(b)+21)) = uint16(cK)
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(b)+30)))
	*(*uint8)(unsafe.Add(a, uint32(b)+23)) = uint8(cL)
e:
	if l5 != 0 {
		goto p
	}
	dZ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+20)))
	d0 = 2 - dZ
	*(*uint8)(unsafe.Add(a, uint32(b)+20)) = uint8(d0)
p:
	es = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = es
	et = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = et
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	m.G0 = b + 80
	return
m:
	R = (l4 + (l3 ^ -1)) & 15
	o = l3 + R + 1
	if uint32(o) < uint32(l3) {
		goto f
	}
	if uint32(l2) < uint32(o) {
		goto f
	}
	a4 = R + 1
	a5 = 3
	a6 = a4 & a5
	if uint32(a5) <= uint32(R) {
		goto q
	}
	cd = 0
	a7 = 0
r:
	ce = cd
	U = l1 + (a7 + l3)
	a8 = a6
s:
	d9 = int64(*(*uint8)(unsafe.Add(a, uint32(U))))
	cf = ce*10 + d9&15
	a9 = a8 + -1
	if a9 != 0 {
		ce = cf
		U = U + 1
		a8 = a9
		goto s
	}
	ax = cf
t:
	if ax != 0 {
		goto u
	}
	ba = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+28)) = uint16(ba)
	*(*uint8)(unsafe.Add(a, uint32(b)+30)) = uint8(ba)
	bb = m.G1
	cM = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = cM
	ea = *(*int64)(unsafe.Add(a, uint32(bb)+uint32(_consts[97])))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ea
	bi = 1
v:
	c6 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c6
	ed = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ed
	*(*uint8)(unsafe.Add(a, uint32(b)+20)) = uint8(bi)
	c7 = int32(*(*uint16)(unsafe.Add(a, uint32(b)+28)))
	*(*uint16)(unsafe.Add(a, uint32(b)+21)) = uint16(c7)
	c8 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+30)))
	*(*uint8)(unsafe.Add(a, uint32(b)+23)) = uint8(c8)
	if uint32(l4) <= uint32(o) {
		goto e
	}
	d = o
w:
	if uint32(l2) < uint32(d) {
		goto x
	}
	e = l2
y:
	cj = 1
	if uint32(d) < uint32(l2) {
		goto z
	}
	aR = cj
	as = e
	aS = 0
g:
	n = b + 8
	D = base.I32_wrap_i64(aR)
	dO = m.G0
	p = dO - 16
	m.G0 = p
	switch D {
	case 0:
		goto A
	case 1:
		goto c
	default:
	}
	if base.I32_popcnt(D) == 1 {
		goto B
	}
	u = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if u == 0 {
		goto c
	}
	bW = (u + -1) & 1073741823
	bX = bW + 1
	bY = 3
	bZ = bX & bY
	v = base.I64_extend_i32_u(D)
	at = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if uint32(bW) < uint32(bY) {
		b6 = at
		cs = 0
		goto C
	}
	t = at
	b0 = bX & 2147483644
	cn = 0
D:
	ef = int64(*(*uint32)(unsafe.Add(a, uint32(t))))
	co = ef*v + cn
	*(*uint32)(unsafe.Add(a, uint32(t))) = uint32(co)
	b1 = t + 4
	eg = int64(*(*uint32)(unsafe.Add(a, uint32(b1))))
	K = 32
	cp = eg*v + int64(uint64(co)>>(uint(K)%64))
	*(*uint32)(unsafe.Add(a, uint32(b1))) = uint32(cp)
	b2 = t + 8
	eh = int64(*(*uint32)(unsafe.Add(a, uint32(b2))))
	cq = eh*v + int64(uint64(cp)>>(uint(K)%64))
	*(*uint32)(unsafe.Add(a, uint32(b2))) = uint32(cq)
	b3 = t + 12
	ei = int64(*(*uint32)(unsafe.Add(a, uint32(b3))))
	cr = ei*v + int64(uint64(cq)>>(uint(K)%64))
	*(*uint32)(unsafe.Add(a, uint32(b3))) = uint32(cr)
	aT = int64(uint64(cr) >> (uint(K) % 64))
	b4 = t + 16
	b5 = b0 + -4
	if b5 != 0 {
		t = b4
		b0 = b5
		cn = aT
		goto D
	}
	if bZ == 0 {
		aU = aT
		goto E
	}
	b6 = b4
	cs = aT
C:
	E = b6
	b7 = bZ
	ct = cs
F:
	ej = int64(*(*uint32)(unsafe.Add(a, uint32(E))))
	cu = ej*v + ct
	*(*uint32)(unsafe.Add(a, uint32(E))) = uint32(cu)
	cv = int64(uint64(cu) >> 32)
	b8 = b7 + -1
	if b8 != 0 {
		E = E + 4
		b7 = b8
		ct = cv
		goto F
	}
	aU = cv
E:
	if aU == 0 {
		goto c
	}
	dP = *(*int32)(unsafe.Add(a, uint32(n)))
	if u != dP {
		b9 = at
		goto G
	}
	Fn2893(m, n)
	a = m.M
	dQ = *(*int32)(unsafe.Add(a, uint32(n)+4))
	b9 = dQ
G:
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = u + 1
	*(*int32)(unsafe.Add(a, uint32(b9+u<<2))) = base.I32_wrap_i64(aU)
c:
	m.G0 = p + 16
	au = as
	cw = aS
H:
	dX = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if dX != 0 {
		goto I
	}
	dY = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+20)) = uint8(dY)
I:
	em = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = em
	en = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = en
	ca = m.G1
	eo = *(*int64)(unsafe.Add(a, uint32(ca)+uint32(_consts[97])))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = eo
	ep = *(*int64)(unsafe.Add(a, uint32(ca)+uint32(_consts[96])))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ep
	Fn2897(m, b+64, b+48, cw)
	a = m.M
	eq = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = eq
	er = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = er
	if uint32(au) < uint32(l4) {
		d = au
		goto w
	}
	goto e
n:
	aX = m.G1
	cz = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cz
	d2 = *(*int64)(unsafe.Add(a, uint32(aX)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = d2
	aY = 0
	L = aY
	av = l7
	w = 1
	N = aY
	aZ = 4
J:
	if w+-1 != L {
		a2 = L
		Q = aZ
		goto h
	}
	x = b + 64
	cA = m.G0
	r = cA - 16
	m.G0 = r
	O = 4
	a0 = *(*int32)(unsafe.Add(a, uint32(x)))
	cB = *(*int32)(unsafe.Add(a, uint32(x)+4))
	a1 = a0 << 1
	if uint32(O) < uint32(a1) {
		goto K
	}
	P = O
L:
	Fn2992(m, r+O, a0, cB, P)
	a = m.M
	cC = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if cC != 1 {
		goto M
	}
	cD = *(*int32)(unsafe.Add(a, uint32(r)+8))
	cE = *(*int32)(unsafe.Add(a, uint32(r)+12))
	Fn257(m, cD, cE)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
N:
	cI = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = cI
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = d3
	a3 = 2
	goto o
h:
	*(*int32)(unsafe.Add(a, uint32(Q+N))) = base.I32_wrap_i64(av)
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = w
	cb = int64(uint64(av) >> 32)
	if base.B2i32(cb == 0) == 0 {
		L = a2
		av = cb
		w = w + 1
		N = N + 4
		aZ = Q
		goto J
	}
	goto N
O:
	cG = *(*int32)(unsafe.Add(a, uint32(b)+68))
	cH = *(*int32)(unsafe.Add(a, uint32(b)+64))
	a2 = cH
	Q = cG
	goto h
K:
	P = a1
	goto L
M:
	cF = *(*int32)(unsafe.Add(a, uint32(r)+8))
	*(*int32)(unsafe.Add(a, uint32(x))) = P
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = cF
	m.G0 = r + 16
	goto O
f:
	cX = m.G1
	B = cX + 523940
	cY = m.G0
	c = cY - 32
	m.G0 = c
	if uint32(l2) < uint32(l3) {
		goto P
	}
	if uint32(l2) < uint32(o) {
		goto Q
	}
	cZ = m.G2
	H = base.I64_extend_i32_u(cZ+32) << 32
	if uint32(l3) <= uint32(o) {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l3
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = o
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = H | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = H | base.I64_extend_i32_u(c+8)
	c0 = m.G1
	Fn217(m, c0+1206, c+16, B)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	cc = 0
	S = 0
S:
	F = 10
	y = l1 + l3 + S
	d5 = int64(*(*uint8)(unsafe.Add(a, uint32(y))))
	G = 15
	d6 = int64(*(*uint8)(unsafe.Add(a, uint32(y+1))))
	d7 = int64(*(*uint8)(unsafe.Add(a, uint32(y+2))))
	d8 = int64(*(*uint8)(unsafe.Add(a, uint32(y+3))))
	aw = (((cc*F+d5&G)*F+d6&G)*F+d7&G)*F + d8&G
	T = S + 4
	if a4&28 != T {
		cc = aw
		S = T
		goto S
	}
	if a6 == 0 {
		ax = aw
		goto t
	}
	cd = aw
	a7 = T
	goto r
u:
	bc = m.G1
	cN = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cN
	eb = *(*int64)(unsafe.Add(a, uint32(bc)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = eb
	bd = 0
	ay = ax
	z = 1
	V = bd
	be = 4
	W = bd
T:
	if z+-1 != W {
		Z = be
		bh = W
		goto i
	}
	A = b + 64
	cO = m.G0
	s = cO - 16
	m.G0 = s
	X = 4
	bf = *(*int32)(unsafe.Add(a, uint32(A)))
	cP = *(*int32)(unsafe.Add(a, uint32(A)+4))
	bg = bf << 1
	if uint32(X) < uint32(bg) {
		goto U
	}
	Y = X
V:
	Fn2992(m, s+X, bf, cP, Y)
	a = m.M
	cQ = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if cQ != 1 {
		goto W
	}
	cR = *(*int32)(unsafe.Add(a, uint32(s)+8))
	cS = *(*int32)(unsafe.Add(a, uint32(s)+12))
	Fn257(m, cR, cS)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
X:
	cW = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = cW
	ec = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ec
	bi = 2
	goto v
i:
	*(*int32)(unsafe.Add(a, uint32(Z+V))) = base.I32_wrap_i64(ay)
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = z
	cg = int64(uint64(ay) >> 32)
	if base.B2i32(cg == 0) == 0 {
		ay = cg
		z = z + 1
		V = V + 4
		be = Z
		W = bh
		goto T
	}
	goto X
Y:
	cU = *(*int32)(unsafe.Add(a, uint32(b)+68))
	cV = *(*int32)(unsafe.Add(a, uint32(b)+64))
	Z = cU
	bh = cV
	goto i
U:
	Y = bg
	goto V
W:
	cT = *(*int32)(unsafe.Add(a, uint32(s)+8))
	*(*int32)(unsafe.Add(a, uint32(A))) = Y
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = cT
	m.G0 = s + 16
	goto Y
R:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l2
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = H | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = H | base.I64_extend_i32_u(c+8)
	c5 = m.G1
	Fn217(m, c5+1881, c+16, B)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l2
	c3 = m.G2
	ci = base.I64_extend_i32_u(c3+32) << 32
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = ci | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = ci | base.I64_extend_i32_u(c+8)
	c4 = m.G1
	Fn217(m, c4+1881, c+16, B)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
P:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l3
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l2
	c1 = m.G2
	ch = base.I64_extend_i32_u(c1+32) << 32
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = ch | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = ch | base.I64_extend_i32_u(c+8)
	c2 = m.G1
	Fn217(m, c2+1824, c+16, B)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
x:
	e = d
	goto y
z:
	c9 = m.G1
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l1+d))))
	da = int32(*(*uint8)(unsafe.Add(a, uint32(c9+201186+aa))))
	if da != 0 {
		goto Z
	}
	f = aa
	g = d
	i = 0
a:
	if f == 46 {
		goto d
	}
	if f == 69 {
		goto d
	}
	if f == 101 {
		goto d
	}
	bS = g - d
	if bS == 0 {
		aR = cj
		as = g
		aS = i
		goto g
	}
	k = bS
	h = g
	j = i
b:
	aQ = 1
	I = 10
	C = k
aa:
	if C&1 == 0 {
		ck = aQ
		goto ab
	}
	J = aQ * I
	if C == 1 {
		goto ac
	}
	ck = J
ab:
	aQ = ck
	I = I * I
	C = int32(uint32(C) >> 1)
	goto aa
j:
	bV = *(*int32)(unsafe.Add(a, uint32(b)+12))
	dL = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cl
	Fn2895(m, b+64, bV, dL, b+48, 2)
	a = m.M
	dM = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if dM == 0 {
		goto ad
	}
	m.Env.Free(m, bV)
	a = m.M
ad:
	dN = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = dN
	ee = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ee
	au = bU
	cw = cm
	goto H
ac:
	if uint64(J) < 4294967296 {
		aR = J
		as = h
		aS = j
		goto g
	}
	cl = J
	bU = h
	cm = j
	goto j
d:
	bT = m.G1
	dJ = m.G0
	q = dJ - 32
	m.G0 = q
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = 183
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = bT + 202753
	dK = 1
	*(*uint16)(unsafe.Add(a, uint32(q)+28)) = uint16(dK)
	*(*int32)(unsafe.Add(a, uint32(q)+24)) = bT + 523924
	*(*int32)(unsafe.Add(a, uint32(q)+20)) = q + 12
	Fn2771(m, q+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	az = base.I64_extend_i32_u(aa) & 15
	bj = 1
	l = e - d
	if l == bj {
		k = bj
		h = e
		j = az
		goto b
	}
	db = m.G1
	bk = 1
	bl = d + bk
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(l1+bl))))
	dc = int32(*(*uint8)(unsafe.Add(a, uint32(db+201186+ab))))
	if dc != bk {
		f = ab
		g = bl
		i = az
		goto a
	}
	aA = az*10 + base.I64_extend_i32_u(ab)&15
	bm = 2
	if l == bm {
		k = bm
		h = e
		j = aA
		goto b
	}
	dd = m.G1
	bn = d + 2
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(l1+bn))))
	de = int32(*(*uint8)(unsafe.Add(a, uint32(dd+201186+ac))))
	if de != 1 {
		f = ac
		g = bn
		i = aA
		goto a
	}
	aB = aA*10 + base.I64_extend_i32_u(ac)&15
	bo = 3
	if l == bo {
		k = bo
		h = e
		j = aB
		goto b
	}
	df = m.G1
	bp = d + 3
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(l1+bp))))
	dg = int32(*(*uint8)(unsafe.Add(a, uint32(df+201186+ad))))
	if dg != 1 {
		f = ad
		g = bp
		i = aB
		goto a
	}
	aC = aB*10 + base.I64_extend_i32_u(ad)&15
	bq = 4
	if l == bq {
		k = bq
		h = e
		j = aC
		goto b
	}
	dh = m.G1
	br = d + 4
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(l1+br))))
	di = int32(*(*uint8)(unsafe.Add(a, uint32(dh+201186+ae))))
	if di != 1 {
		f = ae
		g = br
		i = aC
		goto a
	}
	aD = aC*10 + base.I64_extend_i32_u(ae)&15
	bs = 5
	if l == bs {
		k = bs
		h = e
		j = aD
		goto b
	}
	dj = m.G1
	bt = d + 5
	af = int32(*(*uint8)(unsafe.Add(a, uint32(l1+bt))))
	dk = int32(*(*uint8)(unsafe.Add(a, uint32(dj+201186+af))))
	if dk != 1 {
		f = af
		g = bt
		i = aD
		goto a
	}
	aE = aD*10 + base.I64_extend_i32_u(af)&15
	bu = 6
	if l == bu {
		k = bu
		h = e
		j = aE
		goto b
	}
	dl = m.G1
	bv = d + 6
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(l1+bv))))
	dm = int32(*(*uint8)(unsafe.Add(a, uint32(dl+201186+ag))))
	if dm != 1 {
		f = ag
		g = bv
		i = aE
		goto a
	}
	aF = aE*10 + base.I64_extend_i32_u(ag)&15
	bw = 7
	if l == bw {
		k = bw
		h = e
		j = aF
		goto b
	}
	dn = m.G1
	bx = d + 7
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(l1+bx))))
	do = int32(*(*uint8)(unsafe.Add(a, uint32(dn+201186+ah))))
	if do != 1 {
		f = ah
		g = bx
		i = aF
		goto a
	}
	aG = aF*10 + base.I64_extend_i32_u(ah)&15
	by = 8
	if l == by {
		k = by
		h = e
		j = aG
		goto b
	}
	dp = m.G1
	bz = d + 8
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(l1+bz))))
	dq = int32(*(*uint8)(unsafe.Add(a, uint32(dp+201186+ai))))
	if dq != 1 {
		f = ai
		g = bz
		i = aG
		goto a
	}
	aH = aG*10 + base.I64_extend_i32_u(ai)&15
	bA = 9
	if l == bA {
		k = bA
		h = e
		j = aH
		goto b
	}
	dr = m.G1
	bB = d + 9
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l1+bB))))
	ds = int32(*(*uint8)(unsafe.Add(a, uint32(dr+201186+aj))))
	if ds != 1 {
		f = aj
		g = bB
		i = aH
		goto a
	}
	aI = aH*10 + base.I64_extend_i32_u(aj)&15
	bC = 10
	if l == bC {
		k = bC
		h = e
		j = aI
		goto b
	}
	dt = m.G1
	bD = d + 10
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(l1+bD))))
	du = int32(*(*uint8)(unsafe.Add(a, uint32(dt+201186+ak))))
	if du != 1 {
		f = ak
		g = bD
		i = aI
		goto a
	}
	aJ = aI*10 + base.I64_extend_i32_u(ak)&15
	bE = 11
	if l == bE {
		k = bE
		h = e
		j = aJ
		goto b
	}
	dv = m.G1
	bF = d + 11
	al = int32(*(*uint8)(unsafe.Add(a, uint32(l1+bF))))
	dw = int32(*(*uint8)(unsafe.Add(a, uint32(dv+201186+al))))
	if dw != 1 {
		f = al
		g = bF
		i = aJ
		goto a
	}
	aK = aJ*10 + base.I64_extend_i32_u(al)&15
	bG = 12
	if l == bG {
		k = bG
		h = e
		j = aK
		goto b
	}
	dx = m.G1
	bH = d + 12
	am = int32(*(*uint8)(unsafe.Add(a, uint32(l1+bH))))
	dy = int32(*(*uint8)(unsafe.Add(a, uint32(dx+201186+am))))
	if dy != 1 {
		f = am
		g = bH
		i = aK
		goto a
	}
	aL = aK*10 + base.I64_extend_i32_u(am)&15
	bI = 13
	if l == bI {
		k = bI
		h = e
		j = aL
		goto b
	}
	dz = m.G1
	bJ = d + 13
	an = int32(*(*uint8)(unsafe.Add(a, uint32(l1+bJ))))
	dA = int32(*(*uint8)(unsafe.Add(a, uint32(dz+201186+an))))
	if dA != 1 {
		f = an
		g = bJ
		i = aL
		goto a
	}
	aM = aL*10 + base.I64_extend_i32_u(an)&15
	bK = 14
	if l == bK {
		k = bK
		h = e
		j = aM
		goto b
	}
	dB = m.G1
	bL = d + 14
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(l1+bL))))
	dC = int32(*(*uint8)(unsafe.Add(a, uint32(dB+201186+ao))))
	if dC != 1 {
		f = ao
		g = bL
		i = aM
		goto a
	}
	aN = aM*10 + base.I64_extend_i32_u(ao)&15
	bM = 15
	if l == bM {
		k = bM
		h = e
		j = aN
		goto b
	}
	dD = m.G1
	bN = d + 15
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(l1+bN))))
	dE = int32(*(*uint8)(unsafe.Add(a, uint32(dD+201186+ap))))
	if dE != 1 {
		f = ap
		g = bN
		i = aN
		goto a
	}
	aO = aN*10 + base.I64_extend_i32_u(ap)&15
	bO = 16
	if l == bO {
		k = bO
		h = e
		j = aO
		goto b
	}
	dF = m.G1
	bP = d + 16
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(l1+bP))))
	dG = int32(*(*uint8)(unsafe.Add(a, uint32(dF+201186+aq))))
	if dG != 1 {
		f = aq
		g = bP
		i = aO
		goto a
	}
	aP = aO*10 + base.I64_extend_i32_u(aq)&15
	bQ = 17
	if l == bQ {
		k = bQ
		h = e
		j = aP
		goto b
	}
	dH = m.G1
	bR = d + 17
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(l1+bR))))
	dI = int32(*(*uint8)(unsafe.Add(a, uint32(dH+201186+ar))))
	if dI != 1 {
		f = ar
		g = bR
		i = aP
		goto a
	}
	cl = 1000000000000000000
	bU = d + 18
	cm = aP*10 + base.I64_extend_i32_u(ar)&15
	goto j
A:
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = 0
	goto c
B:
	dR = *(*int32)(unsafe.Add(a, uint32(n)))
	if dR == -1 {
		goto ae
	}
	dS = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if dS != 0 {
		goto k
	}
	dT = *(*int32)(unsafe.Add(a, uint32(n)+8))
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = dT
	ek = *(*int64)(unsafe.Add(a, uint32(n)))
	*(*int64)(unsafe.Add(a, uint32(p))) = ek
l:
	dW = *(*int32)(unsafe.Add(a, uint32(p)+8))
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = dW
	el = *(*int64)(unsafe.Add(a, uint32(p)))
	*(*int64)(unsafe.Add(a, uint32(n))) = el
	goto c
k:
	Fn2996(m, p, n, 0, base.I32_ctz(D))
	a = m.M
	goto l
ae:
	dU = *(*int32)(unsafe.Add(a, uint32(n)+4))
	dV = *(*int32)(unsafe.Add(a, uint32(dU)+8))
	if dV != 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(p))) = 17179869184
	goto l
}
func Fn2927(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var bV, dM, b, bW, p, F, ar, dN, bX, dO, dP, bY, bZ, b0, as, dQ int32
	var b1, dR, Q, a1, b2, b3, dS, b4, b5, a2, a3, dT, dU, dV, dW, dX int32
	var at, y, au, ag, b6, b7, ae, dY, b8, dZ, R, a4, b9, ca, d0, cb int32
	var cc, a5, a6, d1, d2, d3, d4, d5, av, d6, a7, c, x, s, ah, cd int32
	var a8, t, aw, ax, ay, ce, d7, d8, a9, d9, ea, ba, cf, cg, eb, az int32
	var bb, ch, ec, bc, ed, bd, ee, be, ai, aA, ef, ci, aj, eg, J, eh int32
	var aB, ei, aC, ej, d, ek, el, em, en, eo, ep, eq, er, es, bf, bg int32
	var cj, ck, et, eu, K, bh, cl, ev, cm, cn, ew, ex, ey, ez, co, G int32
	var bi, eA, S, eB, aD, eC, eD, eE, eF, cp, cq, cr, cs, I, eG, ct int32
	var eH, T, bj, cu, cv, eI, cw, cx, bk, bl, eJ, eK, eL, eM, eN, bm int32
	var cy, cz, eO, eP, U, cA, eQ, cB, cC, bn, eR, eS, eT, eU, cD, cE int32
	var eV, eW, eX, V, cF, eY, cG, cH, bo, eZ, e0, e1, e2, cI, cJ, e3 int32
	var e4, e5, W, cK, e6, cL, cM, bp, e7, e8, e9, fa, cN, cO, fb, fc int32
	var fd, X, cP, fe, cQ, cR, bq, ff, fg, fh, fi, cS, cT, fj, fk, fl int32
	var Y, cU, fm, cV, cW, br, fn, fo, fp, fq, cX, cY, fr, fs, ft, Z int32
	var cZ, fu, c0, c1, bs, fv, fw, fx, fy, c2, c3, aa, ab, z, L, c4 int32
	var c5, q, A, ak, fz, c6, fA, fB, c7, bt, c8, bu, c9, B, bv, fC int32
	var aE, fD, e, fE, fF, fG, fH, fI, fJ, fK, da, db, dc, af, fL, dd int32
	var fM, ac, bw, de, df, fN, dg, dh, bx, by, fO, fP, fQ, fR, fS, fT int32
	var bz, di, fU, dj, r, j, al, dk, bA, u, aF, aG, aH, dl, fV, fW int32
	var bB, fX, fY, bC, dm, dn, fZ, aI, bD, do, f0, bE, f1, bF, f2, bG int32
	var am, aJ, f3, dp, an, f4, N, f5, aK, f6, aL, f7, f, f8, f9, ga int32
	var gb, gc, gd, ge, gf, gg, bH, bI, O, ad, gh, aM, gi, g, gj, gk int32
	var gl, gm, gn, gp, gq, bJ, dq, bK, dr, H, bL, v, k, ds, dt, ao int32
	var du, bM, w, aN, aO, aP, dv, gr, gs, bN, gt, gu, bO, dw, dx, gv int32
	var aQ, bP, dy, gw, bQ, gx, bR, gy, bS, ap, aR, gz, dz, aq, gA, P int32
	var gB, aS, gC, aT, gD, h, gE, gF, gG, gH, gI, gJ, gK, gL, gM, gN int32
	var aU, gO, i, gP, gQ, gR, gS, gT, gU, gV, bT, bU int32
	var C, l, aV, dA, dB, gW, gX, gY, gZ, aW, dC, dD, D, n, aX, dE int64
	var dF, aY, dG, dH, E, o, aZ, dI, dJ, a0, dK, dL int64
	bV = 0
	dM = m.G0
	b = dM - 48
	m.G0 = b
	bW = 1
	p = l3 + bW
	if uint32(l2) <= uint32(p) {
		bK = p
		dr = bW
		goto W
	}
	F = p
	ar = 1
X:
	dN = m.G1
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(l1+F))))
	dO = int32(*(*uint8)(unsafe.Add(a, uint32(dN+201442+bX))))
	if dO == 0 {
		goto Y
	}
	bJ = ar
Z:
	dq = F + 1
	if l2 != dq {
		F = dq
		ar = bJ
		goto X
	}
	bK = l2
	dr = bJ
W:
	if l5 == 0 {
		ds = bK
		dt = 5
		goto v
	}
	H = bK
	bL = dr
aa:
	if uint32(H) < uint32(p) {
		goto w
	}
	if uint32(l2) < uint32(H) {
		goto w
	}
	v = l1 + p
	k = H - p
	if bL&1 == 0 {
		goto ab
	}
	bT = k
	bU = v
x:
	*(*uint8)(unsafe.Add(a, uint32(l0)+16)) = uint8(bL)
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = bT
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = bU
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = H + 1
d:
	m.G0 = b + 48
	return
y:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 64424509441
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = base.I64_extend_i32_u(P+p) << 32
	goto d
w:
	gN = m.G1
	aU = gN + 524188
	gO = m.G0
	i = gO - 32
	m.G0 = i
	if uint32(l2) < uint32(p) {
		goto ac
	}
	if uint32(l2) < uint32(H) {
		goto ad
	}
	gP = m.G2
	a0 = base.I64_extend_i32_u(gP+32) << 32
	if uint32(p) <= uint32(H) {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = H
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = a0 | base.I64_extend_i32_u(i+12)
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = a0 | base.I64_extend_i32_u(i+8)
	gQ = m.G1
	Fn217(m, gQ+1206, i+16, aU)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	ao = b + 28
	if k == 0 {
		goto z
	}
	du = k + -7
	if uint32(k) < uint32(du) {
		goto af
	}
	bM = du
ag:
	w = 0
ah:
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(v+w))))
	aO = base.I32_extend8_s(aN)
	if aO < 0 {
		goto ai
	}
	if ((v+3)&-4-v-w)&3 != 0 {
		goto aj
	}
	if uint32(bM) <= uint32(w) {
		ap = w
		goto A
	}
	aP = w
ak:
	dv = v + aP
	gr = *(*int32)(unsafe.Add(a, uint32(dv+4)))
	gs = *(*int32)(unsafe.Add(a, uint32(dv)))
	if (gr|gs)&-2139062144 != 0 {
		ap = aP
		goto A
	}
	bN = aP + 8
	if uint32(bN) < uint32(bM) {
		aP = bN
		goto ak
	}
	ap = bN
A:
	if uint32(k) <= uint32(ap) {
		aq = ap
		goto f
	}
	aR = ap
al:
	gz = int32(*(*int8)(unsafe.Add(a, uint32(v+aR))))
	if gz < 0 {
		aq = aR
		goto f
	}
	dz = aR + 1
	if k != dz {
		aR = dz
		goto al
	}
z:
	*(*int32)(unsafe.Add(a, uint32(ao)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(ao)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(ao))) = 0
am:
	gA = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if gA != 1 {
		goto an
	}
	P = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if l5 == 0 {
		goto y
	}
	gB = int32(*(*uint8)(unsafe.Add(a, uint32(b)+36)))
	if gB&1 != 0 {
		goto y
	}
	if uint32(P) <= uint32(k) {
		bT = P
		bU = v
		goto x
	}
	aS = 0
	gC = m.G1
	aT = gC + 524004
	gD = m.G0
	h = gD - 32
	m.G0 = h
	if uint32(k) < uint32(aS) {
		goto ao
	}
	if uint32(k) < uint32(P) {
		goto ap
	}
	gE = m.G2
	aZ = base.I64_extend_i32_u(gE+32) << 32
	if uint32(aS) <= uint32(P) {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = aS
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = P
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = aZ | base.I64_extend_i32_u(h+12)
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = aZ | base.I64_extend_i32_u(h+8)
	gF = m.G1
	Fn217(m, gF+1206, h+16, aT)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
v:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = dt
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = base.I64_extend_i32_u(ds) << 32
	goto d
Y:
	dP = m.G1
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(dP+201698+bX))))
	if bY == 3 {
		bJ = 0
		goto Z
	}
	switch bY {
	default:
	case 1:
		H = F
		bL = ar
		goto aa
	case 2:
		goto ar
	}
	ds = F
	dt = 16
	goto v
ar:
	*(*int32)(unsafe.Add(a, uint32(l4)+8)) = 0
	bZ = l2 - p
	b0 = 8192
	if uint32(bZ) < uint32(b0) {
		goto as
	}
	as = b0
at:
	dQ = *(*int32)(unsafe.Add(a, uint32(l4)))
	if uint32(as) <= uint32(dQ) {
		goto B
	}
	b1 = 1
	dR = m.G0
	Q = dR - 16
	m.G0 = Q
	a1 = as + 0
	if uint32(as) <= uint32(a1) {
		goto au
	}
	b2 = 0
	Fn257(m, b2, b2)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
B:
	if uint32(p) <= uint32(F) {
		goto av
	}
	O = F
	ad = p
m:
	gh = m.G1
	aM = gh + 523988
	gi = m.G0
	g = gi - 32
	m.G0 = g
	if uint32(l2) < uint32(ad) {
		goto aw
	}
	if uint32(l2) < uint32(O) {
		goto ax
	}
	gj = m.G2
	aY = base.I64_extend_i32_u(gj+32) << 32
	if uint32(ad) <= uint32(O) {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = ad
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = O
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = aY | base.I64_extend_i32_u(g+12)
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = aY | base.I64_extend_i32_u(g+8)
	gk = m.G1
	Fn217(m, gk+1206, g+16, aM)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
as:
	as = bZ
	goto at
au:
	b3 = *(*int32)(unsafe.Add(a, uint32(l4)))
	dS = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	b4 = 8
	b5 = b3 << 1
	if uint32(a1) < uint32(b5) {
		goto az
	}
	a2 = a1
aA:
	if uint32(a2) < uint32(b4) {
		goto aB
	}
	a3 = a2
aC:
	Fn2967(m, Q+4, b3, dS, a3, b1, b1)
	a = m.M
	dT = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	if dT != 1 {
		goto aD
	}
	dU = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	dV = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	Fn257(m, dU, dV)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
az:
	a2 = b5
	goto aA
aB:
	a3 = b4
	goto aC
aD:
	dW = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	*(*int32)(unsafe.Add(a, uint32(l4))) = a3
	*(*int32)(unsafe.Add(a, uint32(l4)+4)) = dW
	m.G0 = Q + 16
	goto B
av:
	if !(uint32(F) <= uint32(l2)) {
		O = F
		ad = p
		goto m
	}
	dX = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	at = F
	y = ar
	au = p
	ag = dX
	b6 = bV
	b7 = bV
aE:
	ae = at - au
	dY = *(*int32)(unsafe.Add(a, uint32(l4)))
	if uint32(ae) <= uint32(dY-ag) {
		goto aF
	}
	b8 = 1
	dZ = m.G0
	R = dZ - 16
	m.G0 = R
	a4 = ae + ag
	if uint32(ae) <= uint32(a4) {
		goto aG
	}
	b9 = 0
	Fn257(m, b9, b9)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aH:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = x
	*(*int64)(unsafe.Add(a, uint32(l0))) = 51539607553
	goto d
aI:
	af = B - q
	fL = *(*int32)(unsafe.Add(a, uint32(l4)))
	if uint32(af) <= uint32(fL-z) {
		goto aJ
	}
	dd = 1
	fM = m.G0
	ac = fM - 16
	m.G0 = ac
	bw = af + z
	if uint32(af) <= uint32(bw) {
		goto aK
	}
	de = 0
	Fn257(m, de, de)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
C:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b7
	*(*uint8)(unsafe.Add(a, uint32(l0)+9)) = uint8(b6)
	dc = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(dc)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = db
	*(*int32)(unsafe.Add(a, uint32(l0))) = dc
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = base.I64_extend_i32_u(da) << 32
	goto d
D:
	if uint32(B) < uint32(q) {
		goto aL
	}
	if uint32(B) <= uint32(l2) {
		goto aI
	}
aL:
	fC = m.G1
	aE = fC + 523972
	fD = m.G0
	e = fD - 32
	m.G0 = e
	if uint32(l2) < uint32(q) {
		goto aM
	}
	if uint32(l2) < uint32(B) {
		goto aN
	}
	fE = m.G2
	aW = base.I64_extend_i32_u(fE+32) << 32
	if uint32(q) <= uint32(B) {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = B
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = aW | base.I64_extend_i32_u(e+12)
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = aW | base.I64_extend_i32_u(e+8)
	fF = m.G1
	Fn217(m, fF+1206, e+16, aE)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
E:
	if l5 == 0 {
		da = bu
		db = 5
		goto C
	}
	B = bu
	bv = c9
	goto D
aP:
	bu = q
	c9 = c5
	goto E
aQ:
	bu = l2
	c9 = bt
	goto E
n:
	c = a7 + ae
	*(*int32)(unsafe.Add(a, uint32(l4)+8)) = c
	x = at + 1
	if uint32(x) < uint32(l2) {
		goto aR
	}
	if l5 != 0 {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = x
	*(*int64)(unsafe.Add(a, uint32(l0))) = 21474836481
	goto d
F:
	if ae == 0 {
		a7 = av
		goto n
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	base.MemoryCopy(m, d6+av, l1+au, ae)
	a7 = av
	goto n
aF:
	if at == au {
		a7 = ag
		goto n
	}
	av = ag
	goto F
aT:
	d5 = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	av = d5
	goto F
aG:
	ca = *(*int32)(unsafe.Add(a, uint32(l4)))
	d0 = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	cb = 8
	cc = ca << 1
	if uint32(a4) < uint32(cc) {
		goto aU
	}
	a5 = a4
aV:
	if uint32(a5) < uint32(cb) {
		goto aW
	}
	a6 = a5
aX:
	Fn2967(m, R+4, ca, d0, a6, b8, b8)
	a = m.M
	d1 = *(*int32)(unsafe.Add(a, uint32(R)+4))
	if d1 != 1 {
		goto aY
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(R)+8))
	d3 = *(*int32)(unsafe.Add(a, uint32(R)+12))
	Fn257(m, d2, d3)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aU:
	a5 = cc
	goto aV
aW:
	a6 = cb
	goto aX
aY:
	d4 = *(*int32)(unsafe.Add(a, uint32(R)+8))
	*(*int32)(unsafe.Add(a, uint32(l4))) = a6
	*(*int32)(unsafe.Add(a, uint32(l4)+4)) = d4
	m.G0 = R + 16
	goto aT
e:
	c4 = 1
	c5 = ab & c4
	q = aa + c4
	if uint32(l2) <= uint32(q) {
		goto aP
	}
	A = q
	ak = c5
aZ:
	fz = m.G1
	c6 = int32(*(*uint8)(unsafe.Add(a, uint32(l1+A))))
	fA = int32(*(*uint8)(unsafe.Add(a, uint32(fz+201442+c6))))
	if fA == 0 {
		goto a0
	}
	bt = ak
a1:
	c8 = A + 1
	if l2 != c8 {
		A = c8
		ak = bt
		goto aZ
	}
	goto aQ
a2:
	fs = *(*int32)(unsafe.Add(a, uint32(l4)))
	if c != fs {
		goto G
	}
	ft = m.G0
	Z = ft - 16
	m.G0 = Z
	cZ = *(*int32)(unsafe.Add(a, uint32(l4)))
	fu = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	c0 = cZ << 1
	c1 = 8
	if uint32(c1) < uint32(c0) {
		goto a3
	}
	bs = c1
a4:
	Fn2748(m, Z+4, cZ, fu, bs)
	a = m.M
	fv = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	if fv != 1 {
		goto a5
	}
	fw = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	fx = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	Fn257(m, fw, fx)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a6:
	fk = *(*int32)(unsafe.Add(a, uint32(l4)))
	if c != fk {
		goto H
	}
	fl = m.G0
	Y = fl - 16
	m.G0 = Y
	cU = *(*int32)(unsafe.Add(a, uint32(l4)))
	fm = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	cV = cU << 1
	cW = 8
	if uint32(cW) < uint32(cV) {
		goto a7
	}
	br = cW
a8:
	Fn2748(m, Y+4, cU, fm, br)
	a = m.M
	fn = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	if fn != 1 {
		goto a9
	}
	fo = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	fp = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	Fn257(m, fo, fp)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ba:
	fc = *(*int32)(unsafe.Add(a, uint32(l4)))
	if c != fc {
		goto I
	}
	fd = m.G0
	X = fd - 16
	m.G0 = X
	cP = *(*int32)(unsafe.Add(a, uint32(l4)))
	fe = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	cQ = cP << 1
	cR = 8
	if uint32(cR) < uint32(cQ) {
		goto bb
	}
	bq = cR
bc:
	Fn2748(m, X+4, cP, fe, bq)
	a = m.M
	ff = *(*int32)(unsafe.Add(a, uint32(X)+4))
	if ff != 1 {
		goto bd
	}
	fg = *(*int32)(unsafe.Add(a, uint32(X)+8))
	fh = *(*int32)(unsafe.Add(a, uint32(X)+12))
	Fn257(m, fg, fh)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
be:
	e4 = *(*int32)(unsafe.Add(a, uint32(l4)))
	if c != e4 {
		goto J
	}
	e5 = m.G0
	W = e5 - 16
	m.G0 = W
	cK = *(*int32)(unsafe.Add(a, uint32(l4)))
	e6 = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	cL = cK << 1
	cM = 8
	if uint32(cM) < uint32(cL) {
		goto bf
	}
	bp = cM
bg:
	Fn2748(m, W+4, cK, e6, bp)
	a = m.M
	e7 = *(*int32)(unsafe.Add(a, uint32(W)+4))
	if e7 != 1 {
		goto bh
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(W)+8))
	e9 = *(*int32)(unsafe.Add(a, uint32(W)+12))
	Fn257(m, e8, e9)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bi:
	eW = *(*int32)(unsafe.Add(a, uint32(l4)))
	if c != eW {
		goto K
	}
	eX = m.G0
	V = eX - 16
	m.G0 = V
	cF = *(*int32)(unsafe.Add(a, uint32(l4)))
	eY = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	cG = cF << 1
	cH = 8
	if uint32(cH) < uint32(cG) {
		goto bj
	}
	bo = cH
bk:
	Fn2748(m, V+4, cF, eY, bo)
	a = m.M
	eZ = *(*int32)(unsafe.Add(a, uint32(V)+4))
	if eZ != 1 {
		goto bl
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(V)+8))
	e1 = *(*int32)(unsafe.Add(a, uint32(V)+12))
	Fn257(m, e0, e1)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bm:
	eO = *(*int32)(unsafe.Add(a, uint32(l4)))
	if c != eO {
		goto L
	}
	eP = m.G0
	U = eP - 16
	m.G0 = U
	cA = *(*int32)(unsafe.Add(a, uint32(l4)))
	eQ = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	cB = cA << 1
	cC = 8
	if uint32(cC) < uint32(cB) {
		goto bn
	}
	bn = cC
bo:
	Fn2748(m, U+4, cA, eQ, bn)
	a = m.M
	eR = *(*int32)(unsafe.Add(a, uint32(U)+4))
	if eR != 1 {
		goto bp
	}
	eS = *(*int32)(unsafe.Add(a, uint32(U)+8))
	eT = *(*int32)(unsafe.Add(a, uint32(U)+12))
	Fn257(m, eS, eT)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bq:
	Fn2962(m, b+8, l1, l2, x)
	a = m.M
	ck = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if ck == -1 {
		goto br
	}
	if l5 == 0 {
		goto bs
	}
	if ck == 5 {
		goto bt
	}
bs:
	et = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = et
	gW = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = gW
	gX = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = gX
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto d
bu:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 64424509441
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = base.I64_extend_i32_u(J+p) << 32
	goto d
aR:
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(l1+x))))
	switch cj + -34 {
	case 0, 13, 58:
		goto a2
	default:
		goto aH
	case 64:
		goto a6
	case 68:
		goto ba
	case 76:
		goto be
	case 80:
		goto bi
	case 82:
		goto bm
	case 83:
		goto bq
	}
aS:
	s = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	if y&1 == 0 {
		goto bv
	}
	bf = s
	bg = c
M:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = x
	*(*uint8)(unsafe.Add(a, uint32(l0)+16)) = uint8(y)
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = bg
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = bf
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto d
bv:
	ah = b + 28
	if c == 0 {
		goto N
	}
	cd = c + -7
	if uint32(c) < uint32(cd) {
		goto bw
	}
	a8 = cd
bx:
	t = 0
by:
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(s+t))))
	ax = base.I32_extend8_s(aw)
	if ax < 0 {
		goto bz
	}
	if ((s+3)&-4-s-t)&3 != 0 {
		goto bA
	}
	if uint32(a8) <= uint32(t) {
		ai = t
		goto O
	}
	ay = t
bB:
	ce = s + ay
	d7 = *(*int32)(unsafe.Add(a, uint32(ce+4)))
	d8 = *(*int32)(unsafe.Add(a, uint32(ce)))
	if (d7|d8)&-2139062144 != 0 {
		ai = ay
		goto O
	}
	a9 = ay + 8
	if uint32(a9) < uint32(a8) {
		ay = a9
		goto bB
	}
	ai = a9
O:
	if uint32(c) <= uint32(ai) {
		aj = ai
		goto g
	}
	aA = ai
bC:
	ef = int32(*(*int8)(unsafe.Add(a, uint32(s+aA))))
	if ef < 0 {
		aj = aA
		goto g
	}
	ci = aA + 1
	if c != ci {
		aA = ci
		goto bC
	}
N:
	*(*int32)(unsafe.Add(a, uint32(ah)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(ah)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(ah))) = 0
bD:
	eg = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if eg != 1 {
		goto bE
	}
	J = *(*int32)(unsafe.Add(a, uint32(b)+32))
	eh = int32(*(*uint8)(unsafe.Add(a, uint32(b)+36)))
	if eh != 0 {
		goto bu
	}
	if uint32(J) <= uint32(c) {
		bf = s
		bg = J
		goto M
	}
	aB = 0
	ei = m.G1
	aC = ei + 524004
	ej = m.G0
	d = ej - 32
	m.G0 = d
	if uint32(c) < uint32(aB) {
		goto bF
	}
	if uint32(c) < uint32(J) {
		goto bG
	}
	ek = m.G2
	aV = base.I64_extend_i32_u(ek+32) << 32
	if uint32(aB) <= uint32(J) {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aB
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = J
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = aV | base.I64_extend_i32_u(d+12)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = aV | base.I64_extend_i32_u(d+8)
	el = m.G1
	Fn217(m, el+1206, d+16, aC)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bw:
	a8 = 0
	goto bx
g:
	if uint32(aj) < uint32(c) {
		t = aj
		goto by
	}
	goto N
bA:
	aj = t + 1
	goto g
bz:
	C = 1103806595072
	d9 = m.G1
	ea = int32(*(*uint8)(unsafe.Add(a, uint32(d9+76202+aw))))
	switch ea + -2 {
	case 0:
		goto bI
	case 1:
		goto bJ
	case 2:
		goto bK
	default:
		l = C
	}
a:
	*(*int64)(unsafe.Add(a, uint32(ah)+4)) = l | base.I64_extend_i32_u(t)
	*(*int32)(unsafe.Add(a, uint32(ah))) = 1
	goto bD
o:
	aj = be + 1
	goto g
h:
	bd = t + 2
	if uint32(c) <= uint32(bd) {
		l = 0
		goto a
	}
	ee = int32(*(*int8)(unsafe.Add(a, uint32(s+bd))))
	if ee <= -65 {
		be = bd
		goto o
	}
	l = 2203318222848
	goto a
bL:
	bb = int32(*(*int8)(unsafe.Add(a, uint32(s+cg))))
	switch aw + -240 {
	case 0:
		goto bM
	default:
	case 4:
		goto bN
	}
	if 2 < uint32((ax+15)&255) {
		l = C
		goto a
	}
	if bb < -64 {
		goto p
	}
	l = C
	goto a
bO:
	az = int32(*(*int8)(unsafe.Add(a, uint32(s+cf))))
	switch aw + -224 {
	case 0:
		goto bP
	default:
	case 13:
		goto bQ
	}
	if uint32((ax+31)&255) < 12 {
		goto bR
	}
	if ax&-2 != -18 {
		l = C
		goto a
	}
	if az < -64 {
		goto h
	}
	l = C
	goto a
bS:
	eb = int32(*(*int8)(unsafe.Add(a, uint32(s+ba))))
	if -65 < eb {
		l = C
		goto a
	}
	be = ba
	goto o
bK:
	cg = t + 1
	if uint32(cg) < uint32(c) {
		goto bL
	}
	l = 0
	goto a
bJ:
	cf = t + 1
	if uint32(cf) < uint32(c) {
		goto bO
	}
	l = 0
	goto a
bI:
	ba = t + 1
	if uint32(ba) < uint32(c) {
		goto bS
	}
	l = 0
	goto a
bQ:
	if -97 < az {
		l = C
		goto a
	}
	goto h
bP:
	if az&-32 == -96 {
		goto h
	}
	l = C
	goto a
bR:
	if az < -64 {
		goto h
	}
	l = C
	goto a
p:
	ch = t + 2
	if uint32(ch) < uint32(c) {
		goto bT
	}
	l = 0
	goto a
bN:
	if -113 < bb {
		l = C
		goto a
	}
	goto p
bM:
	if uint32((bb+112)&255) < 48 {
		goto p
	}
	l = C
	goto a
bT:
	ec = int32(*(*int8)(unsafe.Add(a, uint32(s+ch))))
	if !(ec <= -65) {
		l = 2203318222848
		goto a
	}
	bc = t + 3
	if uint32(c) <= uint32(bc) {
		l = 0
		goto a
	}
	ed = int32(*(*int8)(unsafe.Add(a, uint32(s+bc))))
	if ed < -64 {
		be = bc
		goto o
	}
	l = 3302829850624
	goto a
bE:
	er = *(*int32)(unsafe.Add(a, uint32(b)+36))
	es = *(*int32)(unsafe.Add(a, uint32(b)+32))
	bf = es
	bg = er
	goto M
bH:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = J
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = aV | base.I64_extend_i32_u(d+12)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = aV | base.I64_extend_i32_u(d+8)
	eq = m.G1
	Fn217(m, eq+1881, d+16, aC)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bG:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = J
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c
	eo = m.G2
	dB = base.I64_extend_i32_u(eo+32) << 32
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = dB | base.I64_extend_i32_u(d+12)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = dB | base.I64_extend_i32_u(d+8)
	ep = m.G1
	Fn217(m, ep+1881, d+16, aC)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bF:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aB
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c
	em = m.G2
	dA = base.I64_extend_i32_u(em+32) << 32
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = dA | base.I64_extend_i32_u(d+12)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = dA | base.I64_extend_i32_u(d+8)
	en = m.G1
	Fn217(m, en+1824, d+16, aC)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	eG = *(*int32)(unsafe.Add(a, uint32(l4)))
	if uint32(I) <= uint32(eG-c) {
		bm = c
		goto P
	}
	ct = 1
	eH = m.G0
	T = eH - 16
	m.G0 = T
	bj = I + c
	if uint32(I) <= uint32(bj) {
		goto bU
	}
	cu = 0
	Fn257(m, cu, cu)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bV:
	*(*uint8)(unsafe.Add(a, uint32(b)+28)) = uint8(K)
	I = 1
	goto i
bt:
	ez = *(*int32)(unsafe.Add(a, uint32(b)+24))
	co = 1
	G = b + 28
	bi = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	eA = m.G0
	S = eA - 16
	m.G0 = S
	if y&co != 0 {
		goto bW
	}
	Fn459(m, S+4, bi, c)
	a = m.M
	eB = *(*int32)(unsafe.Add(a, uint32(S)+4))
	if eB == 0 {
		goto bX
	}
	aD = *(*int32)(unsafe.Add(a, uint32(S)+8))
	eC = int32(*(*uint8)(unsafe.Add(a, uint32(S)+12)))
	if eC == 0 {
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = 15
	*(*int32)(unsafe.Add(a, uint32(G)+16)) = aD + p
q:
	m.G0 = S + 16
	eE = *(*int32)(unsafe.Add(a, uint32(b)+36))
	eF = *(*int32)(unsafe.Add(a, uint32(b)+32))
	cp = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if cp == -1 {
		goto bZ
	}
	gZ = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = gZ
	cr = co
	cs = cp
b0:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = eE
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = eF
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = cs
	*(*int32)(unsafe.Add(a, uint32(l0))) = cr
	Fn2936(m, b+8)
	a = m.M
	goto d
br:
	eu = *(*int32)(unsafe.Add(a, uint32(b)+16))
	K = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	if uint32(K) < 128 {
		goto bV
	}
	bh = K&63 | -128
	cl = int32(uint32(K) >> 6)
	if !(2048 <= uint32(K)) {
		*(*uint8)(unsafe.Add(a, uint32(b)+29)) = uint8(bh)
		ev = cl | 192
		*(*uint8)(unsafe.Add(a, uint32(b)+28)) = uint8(ev)
		I = 2
		goto i
	}
	cm = int32(uint32(K) >> 12)
	cn = cl&63 | -128
	if !(65535 < uint32(K)) {
		*(*uint8)(unsafe.Add(a, uint32(b)+30)) = uint8(bh)
		*(*uint8)(unsafe.Add(a, uint32(b)+29)) = uint8(cn)
		ew = cm | 224
		*(*uint8)(unsafe.Add(a, uint32(b)+28)) = uint8(ew)
		I = 3
		goto i
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+31)) = uint8(bh)
	*(*uint8)(unsafe.Add(a, uint32(b)+30)) = uint8(cn)
	ex = cm&63 | -128
	*(*uint8)(unsafe.Add(a, uint32(b)+29)) = uint8(ex)
	ey = int32(uint32(K)>>18) | -16
	*(*uint8)(unsafe.Add(a, uint32(b)+28)) = uint8(ey)
	I = 4
	goto i
bX:
	gY = *(*int64)(unsafe.Add(a, uint32(S)+8))
	*(*int64)(unsafe.Add(a, uint32(G)+4)) = gY
	*(*int32)(unsafe.Add(a, uint32(G))) = -1
	goto q
bW:
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = bi
	*(*int32)(unsafe.Add(a, uint32(G))) = -1
	goto q
bY:
	if !(uint32(c) < uint32(aD)) {
		*(*int32)(unsafe.Add(a, uint32(G)+8)) = aD
		*(*int32)(unsafe.Add(a, uint32(G)+4)) = bi
		*(*int32)(unsafe.Add(a, uint32(G))) = -1
		goto q
	}
	eD = m.G1
	Fn241(m, 0, aD, c, eD+524004)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bZ:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = ez
	*(*uint8)(unsafe.Add(a, uint32(l0)+16)) = uint8(y)
	cq = 0
	cr = cq
	cs = cq
	goto b0
P:
	cy = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	if I == 0 {
		goto b1
	}
	base.MemoryCopy(m, cy+bm, b+28, I)
b1:
	cz = bm + I
	*(*int32)(unsafe.Add(a, uint32(l4)+8)) = cz
	aa = eu
	ab = 0
	z = cz
	L = cy
	goto e
b2:
	eN = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	bm = eN
	goto P
bU:
	cv = *(*int32)(unsafe.Add(a, uint32(l4)))
	eI = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	cw = 8
	cx = cv << 1
	if uint32(bj) < uint32(cx) {
		goto b3
	}
	bk = bj
b4:
	if uint32(bk) < uint32(cw) {
		goto b5
	}
	bl = bk
b6:
	Fn2967(m, T+4, cv, eI, bl, ct, ct)
	a = m.M
	eJ = *(*int32)(unsafe.Add(a, uint32(T)+4))
	if eJ != 1 {
		goto b7
	}
	eK = *(*int32)(unsafe.Add(a, uint32(T)+8))
	eL = *(*int32)(unsafe.Add(a, uint32(T)+12))
	Fn257(m, eK, eL)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b3:
	bk = cx
	goto b4
b5:
	bl = cw
	goto b6
b7:
	eM = *(*int32)(unsafe.Add(a, uint32(T)+8))
	*(*int32)(unsafe.Add(a, uint32(l4))) = bl
	*(*int32)(unsafe.Add(a, uint32(l4)+4)) = eM
	m.G0 = T + 16
	goto b2
L:
	cD = c + 1
	*(*int32)(unsafe.Add(a, uint32(l4)+8)) = cD
	cE = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	eV = 9
	*(*uint8)(unsafe.Add(a, uint32(cE+c))) = uint8(eV)
	aa = x
	ab = y
	z = cD
	L = cE
	goto e
bn:
	bn = cB
	goto bo
bp:
	eU = *(*int32)(unsafe.Add(a, uint32(U)+8))
	*(*int32)(unsafe.Add(a, uint32(l4))) = bn
	*(*int32)(unsafe.Add(a, uint32(l4)+4)) = eU
	m.G0 = U + 16
	goto L
K:
	cI = c + 1
	*(*int32)(unsafe.Add(a, uint32(l4)+8)) = cI
	cJ = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	e3 = 13
	*(*uint8)(unsafe.Add(a, uint32(cJ+c))) = uint8(e3)
	aa = x
	ab = y
	z = cI
	L = cJ
	goto e
bj:
	bo = cG
	goto bk
bl:
	e2 = *(*int32)(unsafe.Add(a, uint32(V)+8))
	*(*int32)(unsafe.Add(a, uint32(l4))) = bo
	*(*int32)(unsafe.Add(a, uint32(l4)+4)) = e2
	m.G0 = V + 16
	goto K
J:
	cN = c + 1
	*(*int32)(unsafe.Add(a, uint32(l4)+8)) = cN
	cO = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	fb = 10
	*(*uint8)(unsafe.Add(a, uint32(cO+c))) = uint8(fb)
	aa = x
	ab = y
	z = cN
	L = cO
	goto e
bf:
	bp = cL
	goto bg
bh:
	fa = *(*int32)(unsafe.Add(a, uint32(W)+8))
	*(*int32)(unsafe.Add(a, uint32(l4))) = bp
	*(*int32)(unsafe.Add(a, uint32(l4)+4)) = fa
	m.G0 = W + 16
	goto J
I:
	cS = c + 1
	*(*int32)(unsafe.Add(a, uint32(l4)+8)) = cS
	cT = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	fj = 12
	*(*uint8)(unsafe.Add(a, uint32(cT+c))) = uint8(fj)
	aa = x
	ab = y
	z = cS
	L = cT
	goto e
bb:
	bq = cQ
	goto bc
bd:
	fi = *(*int32)(unsafe.Add(a, uint32(X)+8))
	*(*int32)(unsafe.Add(a, uint32(l4))) = bq
	*(*int32)(unsafe.Add(a, uint32(l4)+4)) = fi
	m.G0 = X + 16
	goto I
H:
	cX = c + 1
	*(*int32)(unsafe.Add(a, uint32(l4)+8)) = cX
	cY = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	fr = 8
	*(*uint8)(unsafe.Add(a, uint32(cY+c))) = uint8(fr)
	aa = x
	ab = y
	z = cX
	L = cY
	goto e
a7:
	br = cV
	goto a8
a9:
	fq = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	*(*int32)(unsafe.Add(a, uint32(l4))) = br
	*(*int32)(unsafe.Add(a, uint32(l4)+4)) = fq
	m.G0 = Y + 16
	goto H
G:
	c2 = c + 1
	*(*int32)(unsafe.Add(a, uint32(l4)+8)) = c2
	c3 = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	*(*uint8)(unsafe.Add(a, uint32(c3+c))) = uint8(cj)
	aa = x
	ab = y
	z = c2
	L = c3
	goto e
a3:
	bs = c0
	goto a4
a5:
	fy = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	*(*int32)(unsafe.Add(a, uint32(l4))) = bs
	*(*int32)(unsafe.Add(a, uint32(l4)+4)) = fy
	m.G0 = Z + 16
	goto G
a0:
	fB = m.G1
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(fB+201698+c6))))
	if c7 == 3 {
		bt = 0
		goto a1
	}
	switch c7 {
	default:
	case 1:
		B = A
		bv = ak
		goto D
	case 2:
		goto b8
	}
	da = A
	db = 16
	goto C
b8:
	if uint32(A) < uint32(q) {
		O = A
		ad = q
		goto m
	}
	if uint32(A) <= uint32(l2) {
		at = A
		y = ak
		au = q
		ag = z
		b6 = ak
		b7 = A
		goto aE
	}
	O = A
	ad = q
	goto m
aO:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = B
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = l2
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = aW | base.I64_extend_i32_u(e+12)
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = aW | base.I64_extend_i32_u(e+8)
	fK = m.G1
	Fn217(m, fK+1881, e+16, aE)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aN:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = B
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = l2
	fI = m.G2
	dD = base.I64_extend_i32_u(fI+32) << 32
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = dD | base.I64_extend_i32_u(e+12)
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = dD | base.I64_extend_i32_u(e+8)
	fJ = m.G1
	Fn217(m, fJ+1881, e+16, aE)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aM:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = l2
	fG = m.G2
	dC = base.I64_extend_i32_u(fG+32) << 32
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = dC | base.I64_extend_i32_u(e+12)
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = dC | base.I64_extend_i32_u(e+8)
	fH = m.G1
	Fn217(m, fH+1824, e+16, aE)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	j = dj + af
	*(*int32)(unsafe.Add(a, uint32(l4)+8)) = j
	if bv&1 == 0 {
		goto b9
	}
	bH = j
	bI = r
R:
	*(*uint8)(unsafe.Add(a, uint32(l0)+16)) = uint8(bv)
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = bH
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = bI
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = B + 1
	goto d
S:
	if af == 0 {
		goto ca
	}
	base.MemoryCopy(m, di+bz, l1+q, af)
ca:
	fU = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	dj = bz
	r = fU
	goto Q
aJ:
	if B == q {
		dj = z
		r = L
		goto Q
	}
	bz = z
	di = L
	goto S
cb:
	fS = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	fT = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	bz = fT
	di = fS
	goto S
aK:
	df = *(*int32)(unsafe.Add(a, uint32(l4)))
	fN = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	dg = 8
	dh = df << 1
	if uint32(bw) < uint32(dh) {
		goto cc
	}
	bx = bw
cd:
	if uint32(bx) < uint32(dg) {
		goto ce
	}
	by = bx
cf:
	Fn2967(m, ac+4, df, fN, by, dd, dd)
	a = m.M
	fO = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	if fO != 1 {
		goto cg
	}
	fP = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	fQ = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	Fn257(m, fP, fQ)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cc:
	bx = dh
	goto cd
ce:
	by = dg
	goto cf
cg:
	fR = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	*(*int32)(unsafe.Add(a, uint32(l4))) = by
	*(*int32)(unsafe.Add(a, uint32(l4)+4)) = fR
	m.G0 = ac + 16
	goto cb
T:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 64424509441
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = base.I64_extend_i32_u(N+p) << 32
	goto d
b9:
	al = b + 28
	if j == 0 {
		goto U
	}
	dk = j + -7
	if uint32(j) < uint32(dk) {
		goto ch
	}
	bA = dk
ci:
	u = 0
cj:
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(r+u))))
	aG = base.I32_extend8_s(aF)
	if aG < 0 {
		goto ck
	}
	if ((r+3)&-4-r-u)&3 != 0 {
		goto cl
	}
	if uint32(bA) <= uint32(u) {
		am = u
		goto V
	}
	aH = u
cm:
	dl = r + aH
	fV = *(*int32)(unsafe.Add(a, uint32(dl+4)))
	fW = *(*int32)(unsafe.Add(a, uint32(dl)))
	if (fV|fW)&-2139062144 != 0 {
		am = aH
		goto V
	}
	bB = aH + 8
	if uint32(bB) < uint32(bA) {
		aH = bB
		goto cm
	}
	am = bB
V:
	if uint32(j) <= uint32(am) {
		an = am
		goto j
	}
	aJ = am
cn:
	f3 = int32(*(*int8)(unsafe.Add(a, uint32(r+aJ))))
	if f3 < 0 {
		an = aJ
		goto j
	}
	dp = aJ + 1
	if j != dp {
		aJ = dp
		goto cn
	}
U:
	*(*int32)(unsafe.Add(a, uint32(al)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(al)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(al))) = 0
co:
	f4 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if f4 != 1 {
		goto cp
	}
	N = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if l5 == 0 {
		goto T
	}
	f5 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+36)))
	if f5&1 != 0 {
		goto T
	}
	if uint32(N) <= uint32(j) {
		bH = N
		bI = r
		goto R
	}
	aK = 0
	f6 = m.G1
	aL = f6 + 524004
	f7 = m.G0
	f = f7 - 32
	m.G0 = f
	if uint32(j) < uint32(aK) {
		goto cq
	}
	if uint32(j) < uint32(N) {
		goto cr
	}
	f8 = m.G2
	aX = base.I64_extend_i32_u(f8+32) << 32
	if uint32(aK) <= uint32(N) {
		goto cs
	}
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = aK
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = N
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = aX | base.I64_extend_i32_u(f+12)
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = aX | base.I64_extend_i32_u(f+8)
	f9 = m.G1
	Fn217(m, f9+1206, f+16, aL)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ch:
	bA = 0
	goto ci
j:
	if uint32(an) < uint32(j) {
		u = an
		goto cj
	}
	goto U
cl:
	an = u + 1
	goto j
ck:
	D = 1103806595072
	fX = m.G1
	fY = int32(*(*uint8)(unsafe.Add(a, uint32(fX+76202+aF))))
	switch fY + -2 {
	case 0:
		goto ct
	case 1:
		goto cu
	case 2:
		goto cv
	default:
		n = D
	}
b:
	*(*int64)(unsafe.Add(a, uint32(al)+4)) = n | base.I64_extend_i32_u(u)
	*(*int32)(unsafe.Add(a, uint32(al))) = 1
	goto co
r:
	an = bG + 1
	goto j
k:
	bF = u + 2
	if uint32(j) <= uint32(bF) {
		n = 0
		goto b
	}
	f2 = int32(*(*int8)(unsafe.Add(a, uint32(r+bF))))
	if f2 <= -65 {
		bG = bF
		goto r
	}
	n = 2203318222848
	goto b
cw:
	bD = int32(*(*int8)(unsafe.Add(a, uint32(r+dn))))
	switch aF + -240 {
	case 0:
		goto cx
	default:
	case 4:
		goto cy
	}
	if 2 < uint32((aG+15)&255) {
		n = D
		goto b
	}
	if bD < -64 {
		goto s
	}
	n = D
	goto b
cz:
	aI = int32(*(*int8)(unsafe.Add(a, uint32(r+dm))))
	switch aF + -224 {
	case 0:
		goto cA
	default:
	case 13:
		goto cB
	}
	if uint32((aG+31)&255) < 12 {
		goto cC
	}
	if aG&-2 != -18 {
		n = D
		goto b
	}
	if aI < -64 {
		goto k
	}
	n = D
	goto b
cD:
	fZ = int32(*(*int8)(unsafe.Add(a, uint32(r+bC))))
	if -65 < fZ {
		n = D
		goto b
	}
	bG = bC
	goto r
cv:
	dn = u + 1
	if uint32(dn) < uint32(j) {
		goto cw
	}
	n = 0
	goto b
cu:
	dm = u + 1
	if uint32(dm) < uint32(j) {
		goto cz
	}
	n = 0
	goto b
ct:
	bC = u + 1
	if uint32(bC) < uint32(j) {
		goto cD
	}
	n = 0
	goto b
cB:
	if -97 < aI {
		n = D
		goto b
	}
	goto k
cA:
	if aI&-32 == -96 {
		goto k
	}
	n = D
	goto b
cC:
	if aI < -64 {
		goto k
	}
	n = D
	goto b
s:
	do = u + 2
	if uint32(do) < uint32(j) {
		goto cE
	}
	n = 0
	goto b
cy:
	if -113 < bD {
		n = D
		goto b
	}
	goto s
cx:
	if uint32((bD+112)&255) < 48 {
		goto s
	}
	n = D
	goto b
cE:
	f0 = int32(*(*int8)(unsafe.Add(a, uint32(r+do))))
	if !(f0 <= -65) {
		n = 2203318222848
		goto b
	}
	bE = u + 3
	if uint32(j) <= uint32(bE) {
		n = 0
		goto b
	}
	f1 = int32(*(*int8)(unsafe.Add(a, uint32(r+bE))))
	if f1 < -64 {
		bG = bE
		goto r
	}
	n = 3302829850624
	goto b
cp:
	gf = *(*int32)(unsafe.Add(a, uint32(b)+36))
	gg = *(*int32)(unsafe.Add(a, uint32(b)+32))
	bH = gf
	bI = gg
	goto R
cs:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = N
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = j
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = aX | base.I64_extend_i32_u(f+12)
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = aX | base.I64_extend_i32_u(f+8)
	ge = m.G1
	Fn217(m, ge+1881, f+16, aL)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cr:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = N
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = j
	gc = m.G2
	dF = base.I64_extend_i32_u(gc+32) << 32
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = dF | base.I64_extend_i32_u(f+12)
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = dF | base.I64_extend_i32_u(f+8)
	gd = m.G1
	Fn217(m, gd+1881, f+16, aL)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cq:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = aK
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = j
	ga = m.G2
	dE = base.I64_extend_i32_u(ga+32) << 32
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = dE | base.I64_extend_i32_u(f+12)
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = dE | base.I64_extend_i32_u(f+8)
	gb = m.G1
	Fn217(m, gb+1824, f+16, aL)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ay:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = O
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = l2
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = aY | base.I64_extend_i32_u(g+12)
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = aY | base.I64_extend_i32_u(g+8)
	gq = m.G1
	Fn217(m, gq+1881, g+16, aM)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ax:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = O
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = l2
	gn = m.G2
	dH = base.I64_extend_i32_u(gn+32) << 32
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = dH | base.I64_extend_i32_u(g+12)
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = dH | base.I64_extend_i32_u(g+8)
	gp = m.G1
	Fn217(m, gp+1881, g+16, aM)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aw:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = ad
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = l2
	gl = m.G2
	dG = base.I64_extend_i32_u(gl+32) << 32
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = dG | base.I64_extend_i32_u(g+12)
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = dG | base.I64_extend_i32_u(g+8)
	gm = m.G1
	Fn217(m, gm+1824, g+16, aM)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
af:
	bM = 0
	goto ag
f:
	if uint32(aq) < uint32(k) {
		w = aq
		goto ah
	}
	goto z
aj:
	aq = w + 1
	goto f
ai:
	E = 1103806595072
	gt = m.G1
	gu = int32(*(*uint8)(unsafe.Add(a, uint32(gt+76202+aN))))
	switch gu + -2 {
	case 0:
		goto cF
	case 1:
		goto cG
	case 2:
		goto cH
	default:
		o = E
	}
c:
	*(*int64)(unsafe.Add(a, uint32(ao)+4)) = o | base.I64_extend_i32_u(w)
	*(*int32)(unsafe.Add(a, uint32(ao))) = 1
	goto am
t:
	aq = bS + 1
	goto f
l:
	bR = w + 2
	if uint32(k) <= uint32(bR) {
		o = 0
		goto c
	}
	gy = int32(*(*int8)(unsafe.Add(a, uint32(v+bR))))
	if gy <= -65 {
		bS = bR
		goto t
	}
	o = 2203318222848
	goto c
cI:
	bP = int32(*(*int8)(unsafe.Add(a, uint32(v+dx))))
	switch aN + -240 {
	case 0:
		goto cJ
	default:
	case 4:
		goto cK
	}
	if 2 < uint32((aO+15)&255) {
		o = E
		goto c
	}
	if bP < -64 {
		goto u
	}
	o = E
	goto c
cL:
	aQ = int32(*(*int8)(unsafe.Add(a, uint32(v+dw))))
	switch aN + -224 {
	case 0:
		goto cM
	default:
	case 13:
		goto cN
	}
	if uint32((aO+31)&255) < 12 {
		goto cO
	}
	if aO&-2 != -18 {
		o = E
		goto c
	}
	if aQ < -64 {
		goto l
	}
	o = E
	goto c
cP:
	gv = int32(*(*int8)(unsafe.Add(a, uint32(v+bO))))
	if -65 < gv {
		o = E
		goto c
	}
	bS = bO
	goto t
cH:
	dx = w + 1
	if uint32(dx) < uint32(k) {
		goto cI
	}
	o = 0
	goto c
cG:
	dw = w + 1
	if uint32(dw) < uint32(k) {
		goto cL
	}
	o = 0
	goto c
cF:
	bO = w + 1
	if uint32(bO) < uint32(k) {
		goto cP
	}
	o = 0
	goto c
cN:
	if -97 < aQ {
		o = E
		goto c
	}
	goto l
cM:
	if aQ&-32 == -96 {
		goto l
	}
	o = E
	goto c
cO:
	if aQ < -64 {
		goto l
	}
	o = E
	goto c
u:
	dy = w + 2
	if uint32(dy) < uint32(k) {
		goto cQ
	}
	o = 0
	goto c
cK:
	if -113 < bP {
		o = E
		goto c
	}
	goto u
cJ:
	if uint32((bP+112)&255) < 48 {
		goto u
	}
	o = E
	goto c
cQ:
	gw = int32(*(*int8)(unsafe.Add(a, uint32(v+dy))))
	if !(gw <= -65) {
		o = 2203318222848
		goto c
	}
	bQ = w + 3
	if uint32(k) <= uint32(bQ) {
		o = 0
		goto c
	}
	gx = int32(*(*int8)(unsafe.Add(a, uint32(v+bQ))))
	if gx < -64 {
		bS = bQ
		goto t
	}
	o = 3302829850624
	goto c
an:
	gL = *(*int32)(unsafe.Add(a, uint32(b)+36))
	gM = *(*int32)(unsafe.Add(a, uint32(b)+32))
	bT = gL
	bU = gM
	goto x
aq:
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = P
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = k
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = aZ | base.I64_extend_i32_u(h+12)
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = aZ | base.I64_extend_i32_u(h+8)
	gK = m.G1
	Fn217(m, gK+1881, h+16, aT)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ap:
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = P
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = k
	gI = m.G2
	dJ = base.I64_extend_i32_u(gI+32) << 32
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = dJ | base.I64_extend_i32_u(h+12)
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = dJ | base.I64_extend_i32_u(h+8)
	gJ = m.G1
	Fn217(m, gJ+1881, h+16, aT)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ao:
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = aS
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = k
	gG = m.G2
	dI = base.I64_extend_i32_u(gG+32) << 32
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = dI | base.I64_extend_i32_u(h+12)
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = dI | base.I64_extend_i32_u(h+8)
	gH = m.G1
	Fn217(m, gH+1824, h+16, aT)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ae:
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = H
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = l2
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = a0 | base.I64_extend_i32_u(i+12)
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = a0 | base.I64_extend_i32_u(i+8)
	gV = m.G1
	Fn217(m, gV+1881, i+16, aU)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ad:
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = H
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = l2
	gT = m.G2
	dL = base.I64_extend_i32_u(gT+32) << 32
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = dL | base.I64_extend_i32_u(i+12)
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = dL | base.I64_extend_i32_u(i+8)
	gU = m.G1
	Fn217(m, gU+1881, i+16, aU)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = l2
	gR = m.G2
	dK = base.I64_extend_i32_u(gR+32) << 32
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = dK | base.I64_extend_i32_u(i+12)
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = dK | base.I64_extend_i32_u(i+8)
	gS = m.G1
	Fn217(m, gS+1824, i+16, aU)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3202(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var bk, b, bl, q, y, X, bm, f, bn, H, z, bo, ax, Y, bp, ay int32
	var bq, az, br, A, bs, g, aA, aB, aC, aD, aE, aF, Z, d, e, c int32
	var I, J, bt, bu, bv, r, B, aa, bw, h, bx, K, C, by, aG, ab int32
	var bz, aH, bA, aI, bB, s, bC, bD, bE, bF, L, bG, bH, bI, N, bJ int32
	var i, ac, aJ, bK, aK, ad, bL, bM, bN, bO, bP, D, bQ, bR, aL, bS int32
	var bT, ae, bU, aM, aN, bV, aO, t, af, ag, aP, ah, j, bW, O, E int32
	var bX, aQ, ai, bY, aR, bZ, aj, b0, P, b1, b2, b3, aS, b4, aT, u int32
	var ak, al, aU, am, k, b5, Q, F, b6, aV, an, b7, aW, b8, ao, b9 int32
	var R, ca, cb, cc, aX, cd, aY, v, ap, aq, aZ, ar, l, ce, S, G int32
	var cf, a0, as, cg, a1, ch, at, ci, T, cj, ck, cl, cm, cn, U, co int32
	var cp, a2, a3, a4, w, cq, V, a5, a6, cr, n, cs, a7, a8, au, a9 int32
	var ba, ct, bb, bc, cu, o, cv, cw, W, cx, p, av, bd, cy, be, aw int32
	var cz, cA, cB, cC, cD, bf, bg, bh, cE, x, cF, bi int32
	var bj, cG, cH, cI, cJ, cK, cL, cM, cN, cO, cP, cQ, cR, cS, cT, cU int64
	var cV, cW, cX, cY, cZ, c0, c1, c2, c3, c4, c5, c6, c7, c8, c9, da int64
	var db, dc, dd, de, df, dg, dh, di, dj, dk, dl, dm, dn, do, dp, dq int64
	var dr, ds, dt, du, dv, dw, dx, dy, dz, dA, dB, dC, dD, dE, dF, dG int64
	var dH, dI, dJ, dK, dL, dM, dN, dO, dP, dQ, dR, dS, dT, dU, dV, dW int64
	var dX, dY, dZ, d0, d1, d2, d3, d4, d5, d6, d7, d8, d9, ea, eb, ec int64
	var ed, ee, ef, eg, eh, ei, ej int64
	bk = m.G0
	b = bk - 464
	m.G0 = b
	bl = m.G0
	q = bl - 16
	m.G0 = q
	y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	X = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bm = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = *(*int32)(unsafe.Add(a, uint32(bm)+80))
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = f
	if f == 0 {
		goto i
	}
	if uint32(f) < uint32(y) {
		goto A
	}
	if f == y {
		goto i
	}
B:
	bs = m.G1
	Fn258(m, X, y, f, y, bs+535164)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
C:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = A
	if A != 91 {
		goto D
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	aA = *(*int32)(unsafe.Add(a, uint32(g)+88))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aA
	bj = *(*int64)(unsafe.Add(a, uint32(g)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = bj
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aA
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = 17179869184
	*(*int64)(unsafe.Add(a, uint32(b)+284)) = bj
	cG = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+292)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+300)) = cH
	aB = b + 24
	aC = b + 384
	aD = b + 440
	aE = b + 408
	aF = b + 392
	Z = b + 444
	d = b + 380
	e = b + 108
	c = b + 44
	I = b + 296
	J = b + 284
	bt = *(*int32)(unsafe.Add(a, uint32(l1)+8))
a:
	Fn3195(m, l1)
	a = m.M
	bu = *(*int32)(unsafe.Add(a, uint32(g+80)))
	if bu == bt {
		goto E
	}
	bv = m.G0
	r = bv - 16
	m.G0 = r
	B = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bw = *(*int32)(unsafe.Add(a, uint32(l1)))
	h = *(*int32)(unsafe.Add(a, uint32(bw)+80))
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = h
	if h == 0 {
		goto j
	}
	if uint32(h) < uint32(B) {
		goto F
	}
	if h == B {
		goto j
	}
G:
	bC = m.G1
	Fn258(m, aa, B, h, B, bC+535164)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	if f == y {
		goto H
	}
	H = X + f
	z = int32(*(*int8)(unsafe.Add(a, uint32(H))))
	if z <= -1 {
		goto I
	}
	A = z & 255
k:
	m.G0 = q + 16
	goto C
A:
	bn = int32(*(*int8)(unsafe.Add(a, uint32(X+f))))
	if bn < -64 {
		goto B
	}
	goto i
J:
	br = int32(*(*uint8)(unsafe.Add(a, uint32(H)+3)))
	A = ay<<6 | br&63 | Y<<18&1835008
	goto k
H:
	bq = m.G2
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = base.I64_extend_i32_u(bq+32)<<32 | base.I64_extend_i32_u(q+4)
	az = m.G1
	Fn217(m, az+1099, q+8, az+535180)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
I:
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(H)+1)))
	ax = bo & 63
	Y = z & 31
	if !(4294967263 < uint32(z)) {
		A = Y<<6 | ax
		goto k
	}
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(H)+2)))
	ay = ax<<6 | bp&63
	if 4294967280 <= uint32(z) {
		goto J
	}
	A = ay | Y<<12
	goto k
e:
	m.G0 = b + 464
	return
D:
	bg = m.G1
	bh = 0
	cE = m.G0
	x = cE - 16
	m.G0 = x
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = bg + 211184
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = b + 40
	cF = m.G1
	bi = cF + 534316
	Fn781(m, bh, x+8, bi, x+12, bi, bh, x, bg+535692)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
s:
	if 1114111 < uint32(w) {
		goto K
	}
	bc = 2
L:
	switch bc {
	default:
		o = d
	case 1:
		goto M
	case 2:
		goto N
	case 4:
		goto O
	case 6:
		goto P
	case 7:
		goto Q
	}
c:
	cv = *(*int32)(unsafe.Add(a, uint32(o)+20))
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = cv
	ej = *(*int64)(unsafe.Add(a, uint32(o)+12))
	*(*int64)(unsafe.Add(a, uint32(I))) = ej
	cw = *(*int32)(unsafe.Add(a, uint32(b)+272))
	if V != cw {
		goto t
	}
	W = b + 272
	cx = m.G0
	p = cx - 16
	m.G0 = p
	av = 4
	bd = *(*int32)(unsafe.Add(a, uint32(W)))
	cy = *(*int32)(unsafe.Add(a, uint32(W)+4))
	be = bd << 1
	if uint32(av) < uint32(be) {
		goto R
	}
	aw = av
S:
	Fn3691(m, p+av, bd, cy, aw, 4, 88)
	a = m.M
	cz = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if cz != 1 {
		goto T
	}
	cA = *(*int32)(unsafe.Add(a, uint32(p)+8))
	cB = *(*int32)(unsafe.Add(a, uint32(p)+12))
	Fn257(m, cA, cB)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
u:
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+276))
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+280))
	if a8 == 0 {
		goto U
	}
	au = a7
	a9 = a8
V:
	Fn3767(m, au)
	a = m.M
	ba = a9 + -1
	if ba != 0 {
		au = au + 88
		a9 = ba
		goto V
	}
U:
	ct = *(*int32)(unsafe.Add(a, uint32(b)+272))
	if ct == 0 {
		goto e
	}
	m.Env.Free(m, a7)
	a = m.M
	goto e
b:
	Fn3790(m, b+40, l1)
	a = m.M
	dS = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = dS
	dT = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = dT
	dU = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = dU
	dV = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = dV
	dW = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = dW
	dX = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = dX
	dY = *(*int64)(unsafe.Add(a, uint32(c)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = dY
	dZ = *(*int64)(unsafe.Add(a, uint32(c)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = dZ
	w = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if w != -1 {
		goto W
	}
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(l0)+60)) = d0
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(l0)+52)) = d1
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(l0)+44)) = d2
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(l0)+36)) = d3
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = d4
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = d5
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = d6
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = d7
	*(*int32)(unsafe.Add(a, uint32(l0))) = -2
	goto u
X:
	a4 = m.G1
	Fn217(m, a4+211840, 73, a4+535676)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	a3 = m.G1
	Fn217(m, a3+211804, 73, a3+535660)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	a2 = m.G1
	Fn217(m, a2+211768, 73, a2+535644)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	cm = m.G1
	cn = m.G0
	U = cn - 16
	m.G0 = U
	co = m.G2
	*(*int64)(unsafe.Add(a, uint32(U))) = base.I64_extend_i32_u(co+339)<<32 | base.I64_extend_i32_u(U+15)
	cp = m.G1
	Fn217(m, cp+3861, U, cm+535628)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
E:
	Fn3789(m, l0+4, l1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0))) = -2
	goto u
ab:
	aX = -1
	cd = *(*int32)(unsafe.Add(a, uint32(l1)))
	aY = *(*int32)(unsafe.Add(a, uint32(cd)+80))
	v = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if aY == v {
		at = aX
		goto l
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aq = Fn3196(m, l1)
	a = m.M
	if 128 <= uint32(aq) {
		goto ac
	}
	ar = 1
v:
	l = ar + aY
	if l == 0 {
		goto m
	}
	if uint32(l) < uint32(v) {
		goto ad
	}
	if l == v {
		goto m
	}
ae:
	ci = m.G1
	Fn258(m, ap, v, l, v, ci+535132)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
af:
	aS = -1
	b4 = *(*int32)(unsafe.Add(a, uint32(l1)))
	aT = *(*int32)(unsafe.Add(a, uint32(b4)+80))
	u = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if aT == u {
		ao = aS
		goto n
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	al = Fn3196(m, l1)
	a = m.M
	if 128 <= uint32(al) {
		goto ag
	}
	am = 1
w:
	k = am + aT
	if k == 0 {
		goto o
	}
	if uint32(k) < uint32(u) {
		goto ah
	}
	if k == u {
		goto o
	}
ai:
	b9 = m.G1
	Fn258(m, ak, u, k, u, b9+535132)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aj:
	aN = -1
	bV = *(*int32)(unsafe.Add(a, uint32(l1)))
	aO = *(*int32)(unsafe.Add(a, uint32(bV)+80))
	t = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if aO == t {
		aj = aN
		goto p
	}
	af = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ag = Fn3196(m, l1)
	a = m.M
	if 128 <= uint32(ag) {
		goto ak
	}
	ah = 1
x:
	j = ah + aO
	if j == 0 {
		goto q
	}
	if uint32(j) < uint32(t) {
		goto al
	}
	if j == t {
		goto q
	}
am:
	b0 = m.G1
	Fn258(m, af, t, j, t, b0+535132)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
an:
	switch s + -91 {
	case 0:
		goto ao
	case 1:
		goto b
	case 2:
		goto ap
	default:
	}
	if s == 126 {
		goto ab
	}
	goto b
aq:
	switch s + -38 {
	case 0:
		goto aj
	case 1, 2, 3, 4, 5, 6:
		goto b
	case 7:
		goto af
	default:
		goto an
	}
j:
	if h == B {
		goto ar
	}
	K = aa + h
	C = int32(*(*int8)(unsafe.Add(a, uint32(K))))
	if C <= -1 {
		goto as
	}
	s = C & 255
r:
	m.G0 = r + 16
	goto aq
F:
	bx = int32(*(*int8)(unsafe.Add(a, uint32(aa+h))))
	if bx < -64 {
		goto G
	}
	goto j
at:
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(K)+3)))
	s = aH<<6 | bB&63 | ab<<18&1835008
	goto r
ar:
	bA = m.G2
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = base.I64_extend_i32_u(bA+32)<<32 | base.I64_extend_i32_u(r+4)
	aI = m.G1
	Fn217(m, aI+1099, r+8, aI+535180)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
as:
	by = int32(*(*uint8)(unsafe.Add(a, uint32(K)+1)))
	aG = by & 63
	ab = C & 31
	if !(4294967263 < uint32(C)) {
		s = ab<<6 | aG
		goto r
	}
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(K)+2)))
	aH = aG<<6 | bz&63
	if 4294967280 <= uint32(C) {
		goto at
	}
	s = aH | ab<<12
	goto r
ap:
	Fn3785(m, b+40, l1, b+272)
	a = m.M
	c2 = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(c)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(c)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = c9
	ae = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if ae == -3 {
		goto au
	}
	da = *(*int64)(unsafe.Add(a, uint32(e)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = da
	db = *(*int64)(unsafe.Add(a, uint32(e)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = db
	dc = *(*int64)(unsafe.Add(a, uint32(e)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = de
	df = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = df
	if ae == -2 {
		goto av
	}
	dg = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(l0)+60)) = dg
	dh = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(l0)+52)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(l0)+44)) = di
	dj = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(l0)+36)) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = dk
	dl = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = dm
	dn = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = dn
	do = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(l0)+68)) = do
	dp = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(l0)+76)) = dp
	dq = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(l0)+84)) = dq
	dr = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(l0)+92)) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(l0)+100)) = ds
	dt = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(l0)+108)) = dt
	aM = ae
aw:
	*(*int32)(unsafe.Add(a, uint32(l0))) = aM
	goto e
ao:
	bD = *(*int32)(unsafe.Add(a, uint32(g)+32))
	if 2147483647 <= uint32(bD) {
		goto aa
	}
	bE = *(*int32)(unsafe.Add(a, uint32(g)+44))
	if bE == 0 {
		goto y
	}
	Fn3782(m, b+12, l1)
	a = m.M
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(b)+37)))
	if bF == 2 {
		goto y
	}
	L = *(*int32)(unsafe.Add(a, uint32(b)+280))
	if L != 0 {
		goto ax
	}
	bG = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = bG
	cI = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(J))) = cI
ax:
	bH = *(*int32)(unsafe.Add(a, uint32(aB)+8))
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = bH
	cJ = *(*int64)(unsafe.Add(a, uint32(aB)))
	*(*int64)(unsafe.Add(a, uint32(I))) = cJ
	bI = *(*int32)(unsafe.Add(a, uint32(b)+272))
	if L != bI {
		goto z
	}
	N = b + 272
	bJ = m.G0
	i = bJ - 16
	m.G0 = i
	ac = 4
	aJ = *(*int32)(unsafe.Add(a, uint32(N)))
	bK = *(*int32)(unsafe.Add(a, uint32(N)+4))
	aK = aJ << 1
	if uint32(ac) < uint32(aK) {
		goto ay
	}
	ad = ac
az:
	Fn3691(m, i+ac, aJ, bK, ad, 4, 88)
	a = m.M
	bL = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if bL != 1 {
		goto aA
	}
	bM = *(*int32)(unsafe.Add(a, uint32(i)+8))
	bN = *(*int32)(unsafe.Add(a, uint32(i)+12))
	Fn257(m, bM, bN)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
y:
	Fn3784(m, b+40, l1, b+272)
	a = m.M
	cN = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = cQ
	bR = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = bR
	aL = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if aL == -1 {
		goto aB
	}
	cR = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0)+60)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+52)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(l0)+44)) = cT
	bS = *(*int32)(unsafe.Add(a, uint32(b)+344))
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = bS
	cU = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cX
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aL
	*(*int32)(unsafe.Add(a, uint32(l0))) = -2
	goto e
z:
	bP = *(*int32)(unsafe.Add(a, uint32(b)+276))
	D = bP + L*88
	*(*int32)(unsafe.Add(a, uint32(D))) = 1114115
	cK = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(D)+4)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(D)+12)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(b)+28))
	*(*int64)(unsafe.Add(a, uint32(D)+20)) = cM
	bQ = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(D)+28)) = bQ
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = L + 1
	goto a
ay:
	ad = aK
	goto az
aA:
	bO = *(*int32)(unsafe.Add(a, uint32(i)+8))
	*(*int32)(unsafe.Add(a, uint32(N))) = ad
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = bO
	m.G0 = i + 16
	goto z
aB:
	cY = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = c1
	bT = *(*int32)(unsafe.Add(a, uint32(b)+344))
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = bT
	goto a
au:
	dy = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(l0)+60)) = dy
	dz = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(l0)+52)) = dz
	dA = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(l0)+44)) = dA
	dB = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(l0)+36)) = dB
	dC = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = dC
	dD = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = dD
	dE = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = dE
	dF = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = dF
	aM = -2
	goto aw
av:
	bU = *(*int32)(unsafe.Add(a, uint32(b)+240))
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = bU
	du = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = du
	dv = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = dv
	dw = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = dw
	dx = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = dx
	goto a
f:
	if P != 38 {
		goto b
	}
	b1 = m.G1
	b2 = Fn3787(m, l1, b1+211312, 2)
	a = m.M
	if b2 == 0 {
		goto Z
	}
	Fn3788(m, b+40, g, 0, b+272)
	a = m.M
	b3 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = b3
	dG = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = dG
	dH = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = dH
	dI = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = dI
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = dJ
	goto a
p:
	P = aj
	goto f
ak:
	if !(2048 <= uint32(ag)) {
		ah = 2
		goto x
	}
	if uint32(ag) < 65536 {
		goto aC
	}
	aP = 4
aD:
	ah = aP
	goto x
aC:
	aP = 3
	goto aD
q:
	if j == t {
		aj = aN
		goto p
	}
	O = af + j
	E = int32(*(*int8)(unsafe.Add(a, uint32(O))))
	if E <= -1 {
		goto aE
	}
	P = E & 255
	goto f
al:
	bW = int32(*(*int8)(unsafe.Add(a, uint32(af+j))))
	if bW < -64 {
		goto am
	}
	goto q
aE:
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(O)+1)))
	aQ = bX & 63
	ai = E & 31
	if !(4294967263 < uint32(E)) {
		P = ai<<6 | aQ
		goto f
	}
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(O)+2)))
	aR = aQ<<6 | bY&63
	if !(4294967280 <= uint32(E)) {
		P = aR | ai<<12
		goto f
	}
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(O)+3)))
	aj = aR<<6 | bZ&63 | ai<<18&1835008
	goto p
g:
	if R != 45 {
		goto b
	}
	ca = m.G1
	cb = Fn3787(m, l1, ca+211314, 2)
	a = m.M
	if cb == 0 {
		goto Y
	}
	Fn3788(m, b+40, g, 1, b+272)
	a = m.M
	cc = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = cc
	dK = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = dK
	dL = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = dL
	dM = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = dM
	dN = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = dN
	goto a
n:
	R = ao
	goto g
ag:
	if !(2048 <= uint32(al)) {
		am = 2
		goto w
	}
	if uint32(al) < 65536 {
		goto aF
	}
	aU = 4
aG:
	am = aU
	goto w
aF:
	aU = 3
	goto aG
o:
	if k == u {
		ao = aS
		goto n
	}
	Q = ak + k
	F = int32(*(*int8)(unsafe.Add(a, uint32(Q))))
	if F <= -1 {
		goto aH
	}
	R = F & 255
	goto g
ah:
	b5 = int32(*(*int8)(unsafe.Add(a, uint32(ak+k))))
	if b5 < -64 {
		goto ai
	}
	goto o
aH:
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+1)))
	aV = b6 & 63
	an = F & 31
	if !(4294967263 < uint32(F)) {
		R = an<<6 | aV
		goto g
	}
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+2)))
	aW = aV<<6 | b7&63
	if !(4294967280 <= uint32(F)) {
		R = aW | an<<12
		goto g
	}
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+3)))
	ao = aW<<6 | b8&63 | an<<18&1835008
	goto n
h:
	if T != 126 {
		goto b
	}
	cj = m.G1
	ck = Fn3787(m, l1, cj+211316, 2)
	a = m.M
	if ck == 0 {
		goto X
	}
	Fn3788(m, b+40, g, 2, b+272)
	a = m.M
	cl = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = cl
	dO = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = dO
	dP = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = dP
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = dQ
	dR = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = dR
	goto a
l:
	T = at
	goto h
ac:
	if !(2048 <= uint32(aq)) {
		ar = 2
		goto v
	}
	if uint32(aq) < 65536 {
		goto aI
	}
	aZ = 4
aJ:
	ar = aZ
	goto v
aI:
	aZ = 3
	goto aJ
m:
	if l == v {
		at = aX
		goto l
	}
	S = ap + l
	G = int32(*(*int8)(unsafe.Add(a, uint32(S))))
	if G <= -1 {
		goto aK
	}
	T = G & 255
	goto h
ad:
	ce = int32(*(*int8)(unsafe.Add(a, uint32(ap+l))))
	if ce < -64 {
		goto ae
	}
	goto m
aK:
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(S)+1)))
	a0 = cf & 63
	as = G & 31
	if !(4294967263 < uint32(G)) {
		T = as<<6 | a0
		goto h
	}
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(S)+2)))
	a1 = a0<<6 | cg&63
	if !(4294967280 <= uint32(G)) {
		T = a1 | as<<12
		goto h
	}
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(S)+3)))
	at = a1<<6 | ch&63 | as<<18&1835008
	goto l
W:
	cq = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(Z)+16)) = cq
	d8 = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(Z)+8)) = d8
	d9 = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(Z))) = d9
	ea = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(d))) = ea
	eb = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = eb
	ec = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = ec
	ed = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = ed
	ee = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = ee
	ef = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = ef
	eg = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = eg
	eh = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(d)+56)) = eh
	*(*int32)(unsafe.Add(a, uint32(b)+376)) = w
	V = *(*int32)(unsafe.Add(a, uint32(b)+280))
	if V != 0 {
		bb = w + -1114112
		goto s
	}
	a5 = w + -1114112
	if 1114111 < uint32(w) {
		goto aL
	}
	a6 = 2
aM:
	switch a6 {
	default:
		n = d
	case 1:
		goto aN
	case 2:
		goto aO
	case 4:
		goto aP
	case 6:
		goto aQ
	case 7:
		goto aR
	}
d:
	cs = *(*int32)(unsafe.Add(a, uint32(n)+8))
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = cs
	ei = *(*int64)(unsafe.Add(a, uint32(n)))
	*(*int64)(unsafe.Add(a, uint32(J))) = ei
	bb = a5
	goto s
aR:
	n = aF
	goto d
aQ:
	cr = *(*int32)(unsafe.Add(a, uint32(b)+380))
	n = cr + 88
	goto d
aP:
	n = aE
	goto d
aO:
	n = aD
	goto d
aN:
	n = aC
	goto d
aL:
	a6 = a5
	goto aM
Q:
	o = aF
	goto c
P:
	cu = *(*int32)(unsafe.Add(a, uint32(b)+380))
	o = cu + 88
	goto c
O:
	o = aE
	goto c
N:
	o = aD
	goto c
M:
	o = aC
	goto c
K:
	bc = bb
	goto L
t:
	cD = *(*int32)(unsafe.Add(a, uint32(b)+276))
	bf = 88
	base.MemoryCopy(m, cD+V*bf, b+376, bf)
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = V + 1
	goto a
R:
	aw = be
	goto S
T:
	cC = *(*int32)(unsafe.Add(a, uint32(p)+8))
	*(*int32)(unsafe.Add(a, uint32(W))) = aw
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = cC
	m.G0 = p + 16
	goto t
}
func Fn3468(m *base.Module, l0 int32) int32 {
	return 0
}
func Fn3803(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var w, dy, b, d, b0, c, aI, e, bb, b1, bc, bd, be, dz, D, aa int32
	var bf, dA, f, dB, aJ, ab, dC, b2, bg, dD, b3, dE, b4, dF, aK, dG int32
	var dH, E, ac, bh, dI, g, dJ, aL, ad, dK, b5, bi, dL, b6, dM, b7 int32
	var dN, aM, dO, b8, x, dP, aN, bj, dQ, dR, F, ae, bk, dS, h, dT int32
	var aO, af, dU, b9, bl, dV, ca, dW, cb, dX, ag, dY, dZ, d0, d1, G int32
	var ah, bm, d2, i, d3, aP, ai, d4, cc, bn, d5, cd, d6, ce, d7, H int32
	var d8, cf, aQ, cg, ch, d9, ea, I, aj, bo, eb, j, ec, aR, ak, ed int32
	var ci, bp, ee, cj, ef, ck, eg, al, eh, ei, bq, cl, ej, ek, br, am int32
	var cm, el, cn, co, em, cp, en, aS, eo, y, bs, cq, ep, cr, bt, eq int32
	var er, es, et, eu, bu, J, ev, ew, ex, K, an, bv, ey, k, ez, aT int32
	var ao, eA, cs, bw, eB, ct, eC, cu, eD, L, eE, cv, aU, cw, cx, eF int32
	var eG, N, ap, bx, eH, l, eI, aV, aq, eJ, cy, by, eK, cz, eL, cA int32
	var eM, ar, eN, eO, bz, z, eP, aW, bA, eQ, cB, eR, cC, eS, eT, cD int32
	var n, eU, eV, cE, eW, eX, eY, eZ, e0, e1, e2, e3, e4, e5, O, as int32
	var bB, e6, o, e7, aX, at, e8, cF, bC, e9, cG, fa, cH, fb, P, fc int32
	var cI, aY, cJ, cK, fd, fe, Q, au, bD, ff, p, fg, aZ, av, fh, cL int32
	var bE, fi, cM, fj, cN, fk, aw, fl, fm, fn, fo, R, ax, bF, fp, q int32
	var fq, a0, ay, fr, cO, bG, fs, cP, ft, cQ, fu, S, fv, cR, a1, cS int32
	var cT, fw, fx, T, az, bH, fy, r, fz, a2, aA, fA, cU, bI, fB, cV int32
	var fC, cW, fD, aB, fE, fF, bJ, cX, bK, aC, fG, cY, bL, a3, fH, fI int32
	var cZ, fJ, a4, fK, A, bM, c0, fL, c1, bN, fM, fN, fO, fP, fQ, bO int32
	var c2, U, fR, fS, fT, fU, V, aD, bP, fV, s, fW, a5, aE, fX, c3 int32
	var bQ, fY, c4, fZ, c5, f0, W, f1, c6, a6, c7, c8, f2, f3, X, aF int32
	var bR, f4, t, f5, a7, aG, f6, c9, bS, f7, da, f8, db, f9, aH, ga int32
	var bT, B, gb, a8, bU, gc, dc, gd, dd, ge, gf, de, u, gg, gh, df int32
	var dg, dh, di, dj, dk, Y, dl, Z, dm, bV, gi, dn, gj, gk, do, dp int32
	var bW, dq, bX, v, bY, gl, dr, gm, a9, gn, ds, C, gp, ba, bZ, gq int32
	var gr, gs, gt, gu, gv, gw, gx, gy, gz, gA, gB, gC, gD int32
	var dt, gE, gF, gG, gH, gI, gJ, gK, gL, gM, gN, gO, gP, gQ, gR, gS int64
	var gT, gU, gV, gW, gX, du, gY, gZ, g0, dv, g1, g2, g3, g4, g5, g6 int64
	var g7, g8, g9, ha, dw, dx, hb, hc, hd int64
	w = 0
	dy = m.G0
	b = dy - 160
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	b0 = *(*int32)(unsafe.Add(a, uint32(d)+88))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = b0
	dt = *(*int64)(unsafe.Add(a, uint32(d)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+92)) = dt
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = b0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 17179869184
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = dt
	gE = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = gE
	gF = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = gF
	c = d + 80
	aI = w
	e = w
	bb = 4
	b1 = w
	bc = w
	bd = w
	be = w
S:
	dz = m.G0
	D = dz - 16
	m.G0 = D
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bf = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	dA = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = *(*int32)(unsafe.Add(a, uint32(dA)+80))
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = f
	if f == 0 {
		goto c
	}
	if uint32(f) < uint32(aa) {
		goto T
	}
	if f == aa {
		goto c
	}
U:
	dG = m.G1
	Fn258(m, bf, aa, f, aa, dG+535164)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	m.G0 = b + 160
	return
a:
	gC = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if gC == 0 {
		goto d
	}
	gD = *(*int32)(unsafe.Add(a, uint32(b)+16))
	m.Env.Free(m, gD)
	a = m.M
	goto d
V:
	Fn194(m, 1, C)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
W:
	Fn194(m, 1, B)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
X:
	gA = m.G1
	gB = m.G1
	Fn296(m, gB+76155, 43, gA+535292)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	gy = m.G1
	gz = m.G1
	Fn296(m, gz+76155, 43, gy+535308)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	gw = m.G1
	gx = m.G1
	Fn296(m, gx+76155, 43, gw+535292)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	gu = m.G1
	gv = m.G1
	Fn296(m, gv+76155, 43, gu+535308)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	gs = m.G1
	gt = m.G1
	Fn296(m, gt+76155, 43, gs+535292)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	gq = m.G1
	gr = m.G1
	Fn296(m, gr+76155, 43, gq+535308)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ad:
	ds = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ds
	dx = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(b)+92)) = dx
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = dx
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ds
	C = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if C != 0 {
		goto ae
	}
	bZ = 1
J:
	hb = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = hb
	hc = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = hc
	hd = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = hd
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = C
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = bZ
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = C
	*(*int32)(unsafe.Add(a, uint32(l0))) = 15
	goto a
K:
	dj = e + 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = dj
	dk = 0
	Y = *(*int32)(unsafe.Add(a, uint32(l1)))
	dl = *(*int32)(unsafe.Add(a, uint32(Y)+80))
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if dl == Z {
		a9 = dk
		goto b
	}
	dm = *(*int32)(unsafe.Add(a, uint32(Y)+88))
	bV = *(*int32)(unsafe.Add(a, uint32(Y)+84))
	gi = Fn3196(m, l1)
	a = m.M
	if gi != 10 {
		goto af
	}
	if bV == -1 {
		goto ag
	}
	dn = 1
	do = dn
	dp = bV + dn
ah:
	bW = Fn3196(m, l1)
	a = m.M
	if 128 <= uint32(bW) {
		goto ai
	}
	bX = 1
L:
	*(*int32)(unsafe.Add(a, uint32(Y)+88)) = do
	*(*int32)(unsafe.Add(a, uint32(Y)+84)) = dp
	v = bX + dl
	*(*int32)(unsafe.Add(a, uint32(Y)+80)) = v
	bY = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if v == 0 {
		goto e
	}
	if uint32(v) < uint32(Z) {
		goto aj
	}
	if v == Z {
		goto e
	}
ak:
	gn = m.G1
	Fn258(m, bY, Z, v, Z, gn+535100)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
al:
	e4 = *(*int32)(unsafe.Add(a, uint32(c)))
	e5 = m.G0
	O = e5 - 16
	m.G0 = O
	as = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bB = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e6 = *(*int32)(unsafe.Add(a, uint32(l1)))
	o = *(*int32)(unsafe.Add(a, uint32(e6)+80))
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = o
	if o == 0 {
		goto f
	}
	if uint32(o) < uint32(as) {
		goto am
	}
	if o == as {
		goto f
	}
an:
	fc = m.G1
	Fn258(m, bB, as, o, as, fc+535164)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ao:
	Fn194(m, 1, z)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ap:
	e2 = m.G1
	e3 = m.G1
	Fn296(m, e3+76155, 43, e2+535292)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aq:
	e0 = m.G1
	e1 = m.G1
	Fn296(m, e1+76155, 43, e0+535308)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ar:
	eY = m.G1
	eZ = m.G1
	Fn296(m, eZ+76155, 43, eY+535292)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
as:
	eW = m.G1
	eX = m.G1
	Fn296(m, eX+76155, 43, eW+535308)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
at:
	gY = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = gY
	gZ = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = gZ
	g0 = *(*int64)(unsafe.Add(a, uint32(b)+28))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = g0
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	dv = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = dv
	cE = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = cE
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = cE
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = dv
	goto d
au:
	Fn194(m, 1, x)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
av:
	dR = m.G0
	F = dR - 16
	m.G0 = F
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bk = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	dS = *(*int32)(unsafe.Add(a, uint32(l1)))
	h = *(*int32)(unsafe.Add(a, uint32(dS)+80))
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = h
	if h == 0 {
		goto g
	}
	if uint32(h) < uint32(ae) {
		goto aw
	}
	if h == ae {
		goto g
	}
ax:
	dY = m.G1
	Fn258(m, bk, ae, h, ae, dY+535164)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
M:
	b8 = 1
	if b1&b8 == 0 {
		goto at
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if x == 0 {
		bj = b8
		goto N
	}
	dP = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aN = m.Env.Malloc(m, x)
	a = m.M
	if aN == 0 {
		goto au
	}
	if x == 0 {
		bj = aN
		goto N
	}
	base.MemoryCopy(m, aN, dP, x)
	bj = aN
N:
	dQ = *(*int32)(unsafe.Add(a, uint32(b)+152))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = dQ
	gG = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = gG
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = bc
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = bd
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = be
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = x
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = bj
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = x
	*(*int32)(unsafe.Add(a, uint32(l0))) = 12
	goto a
ay:
	if aK == 58 {
		goto M
	}
	dH = m.G0
	E = dH - 16
	m.G0 = E
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bh = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	dI = *(*int32)(unsafe.Add(a, uint32(l1)))
	g = *(*int32)(unsafe.Add(a, uint32(dI)+80))
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = g
	if g == 0 {
		goto h
	}
	if uint32(g) < uint32(ac) {
		goto az
	}
	if g == ac {
		goto h
	}
aA:
	dO = m.G1
	Fn258(m, bh, ac, g, ac, dO+535164)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	if f == aa {
		goto aB
	}
	aJ = bf + f
	ab = int32(*(*int8)(unsafe.Add(a, uint32(aJ))))
	if ab <= -1 {
		goto aC
	}
	aK = ab & 255
i:
	m.G0 = D + 16
	goto ay
T:
	dB = int32(*(*int8)(unsafe.Add(a, uint32(bf+f))))
	if dB < -64 {
		goto U
	}
	goto c
aD:
	dF = int32(*(*uint8)(unsafe.Add(a, uint32(aJ)+3)))
	aK = b3<<6 | dF&63 | bg<<18&1835008
	goto i
aB:
	dE = m.G2
	*(*int64)(unsafe.Add(a, uint32(D)+8)) = base.I64_extend_i32_u(dE+32)<<32 | base.I64_extend_i32_u(D+4)
	b4 = m.G1
	Fn217(m, b4+1099, D+8, b4+535180)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aC:
	dC = int32(*(*uint8)(unsafe.Add(a, uint32(aJ)+1)))
	b2 = dC & 63
	bg = ab & 31
	if !(4294967263 < uint32(ab)) {
		aK = bg<<6 | b2
		goto i
	}
	dD = int32(*(*uint8)(unsafe.Add(a, uint32(aJ)+2)))
	b3 = b2<<6 | dD&63
	if 4294967280 <= uint32(ab) {
		goto aD
	}
	aK = b3 | bg<<12
	goto i
aE:
	if aM != 41 {
		goto av
	}
	goto M
h:
	if g == ac {
		goto aF
	}
	aL = bh + g
	ad = int32(*(*int8)(unsafe.Add(a, uint32(aL))))
	if ad <= -1 {
		goto aG
	}
	aM = ad & 255
j:
	m.G0 = E + 16
	goto aE
az:
	dJ = int32(*(*int8)(unsafe.Add(a, uint32(bh+g))))
	if dJ < -64 {
		goto aA
	}
	goto h
aH:
	dN = int32(*(*uint8)(unsafe.Add(a, uint32(aL)+3)))
	aM = b6<<6 | dN&63 | bi<<18&1835008
	goto j
aF:
	dM = m.G2
	*(*int64)(unsafe.Add(a, uint32(E)+8)) = base.I64_extend_i32_u(dM+32)<<32 | base.I64_extend_i32_u(E+4)
	b7 = m.G1
	Fn217(m, b7+1099, E+8, b7+535180)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aG:
	dK = int32(*(*uint8)(unsafe.Add(a, uint32(aL)+1)))
	b5 = dK & 63
	bi = ad & 31
	if !(4294967263 < uint32(ad)) {
		aM = bi<<6 | b5
		goto j
	}
	dL = int32(*(*uint8)(unsafe.Add(a, uint32(aL)+2)))
	b6 = b5<<6 | dL&63
	if 4294967280 <= uint32(ad) {
		goto aH
	}
	aM = b6 | bi<<12
	goto j
aI:
	dZ = base.B2i32(ag == 45)
	if ag == 45 {
		goto al
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(c)))
	d1 = m.G0
	G = d1 - 16
	m.G0 = G
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bm = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d2 = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = *(*int32)(unsafe.Add(a, uint32(d2)+80))
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = i
	if i == 0 {
		goto k
	}
	if uint32(i) < uint32(ah) {
		goto aJ
	}
	if i == ah {
		goto k
	}
aK:
	d8 = m.G1
	Fn258(m, bm, ah, i, ah, d8+535164)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	if h == ae {
		goto aL
	}
	aO = bk + h
	af = int32(*(*int8)(unsafe.Add(a, uint32(aO))))
	if af <= -1 {
		goto aM
	}
	ag = af & 255
l:
	m.G0 = F + 16
	goto aI
aw:
	dT = int32(*(*int8)(unsafe.Add(a, uint32(bk+h))))
	if dT < -64 {
		goto ax
	}
	goto g
aN:
	dX = int32(*(*uint8)(unsafe.Add(a, uint32(aO)+3)))
	ag = ca<<6 | dX&63 | bl<<18&1835008
	goto l
aL:
	dW = m.G2
	*(*int64)(unsafe.Add(a, uint32(F)+8)) = base.I64_extend_i32_u(dW+32)<<32 | base.I64_extend_i32_u(F+4)
	cb = m.G1
	Fn217(m, cb+1099, F+8, cb+535180)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aM:
	dU = int32(*(*uint8)(unsafe.Add(a, uint32(aO)+1)))
	b9 = dU & 63
	bl = af & 31
	if !(4294967263 < uint32(af)) {
		ag = bl<<6 | b9
		goto l
	}
	dV = int32(*(*uint8)(unsafe.Add(a, uint32(aO)+2)))
	ca = b9<<6 | dV&63
	if 4294967280 <= uint32(af) {
		goto aN
	}
	ag = ca | bl<<12
	goto l
m:
	cg = aQ + d0
	if uint32(cg) < uint32(aQ) {
		goto as
	}
	ch = *(*int32)(unsafe.Add(a, uint32(d)+88))
	if ch == -1 {
		goto ar
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(d)+84))
	ea = m.G0
	I = ea - 16
	m.G0 = I
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bo = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	eb = *(*int32)(unsafe.Add(a, uint32(l1)))
	j = *(*int32)(unsafe.Add(a, uint32(eb)+80))
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = j
	if j == 0 {
		goto n
	}
	if uint32(j) < uint32(aj) {
		goto aO
	}
	if j == aj {
		goto n
	}
aP:
	eh = m.G1
	Fn258(m, bo, aj, j, aj, eh+535164)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aQ:
	if 2048 <= uint32(H) {
		goto aR
	}
	aQ = 2
	goto m
aS:
	if 128 <= uint32(H) {
		goto aQ
	}
	aQ = 1
	goto m
k:
	if i == ah {
		goto aT
	}
	aP = bm + i
	ai = int32(*(*int8)(unsafe.Add(a, uint32(aP))))
	if ai <= -1 {
		goto aU
	}
	H = ai & 255
o:
	m.G0 = G + 16
	goto aS
aJ:
	d3 = int32(*(*int8)(unsafe.Add(a, uint32(bm+i))))
	if d3 < -64 {
		goto aK
	}
	goto k
aV:
	d7 = int32(*(*uint8)(unsafe.Add(a, uint32(aP)+3)))
	H = cd<<6 | d7&63 | bn<<18&1835008
	goto o
aT:
	d6 = m.G2
	*(*int64)(unsafe.Add(a, uint32(G)+8)) = base.I64_extend_i32_u(d6+32)<<32 | base.I64_extend_i32_u(G+4)
	ce = m.G1
	Fn217(m, ce+1099, G+8, ce+535180)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aU:
	d4 = int32(*(*uint8)(unsafe.Add(a, uint32(aP)+1)))
	cc = d4 & 63
	bn = ai & 31
	if !(4294967263 < uint32(ai)) {
		H = bn<<6 | cc
		goto o
	}
	d5 = int32(*(*uint8)(unsafe.Add(a, uint32(aP)+2)))
	cd = cc<<6 | d5&63
	if 4294967280 <= uint32(ai) {
		goto aV
	}
	H = cd | bn<<12
	goto o
aR:
	if uint32(H) < 65536 {
		goto aW
	}
	cf = 4
aX:
	aQ = cf
	goto m
aW:
	cf = 3
	goto aX
aY:
	ei = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ei
	gH = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = gH
	Fn3806(m, b+80, l1)
	a = m.M
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(b)+84)))
	cl = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if cl == -1 {
		goto aZ
	}
	ej = *(*int32)(unsafe.Add(a, uint32(b)+140))
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = ej
	gI = *(*int64)(unsafe.Add(a, uint32(b)+133))
	*(*int64)(unsafe.Add(a, uint32(l0)+53)) = gI
	gJ = *(*int64)(unsafe.Add(a, uint32(b)+125))
	*(*int64)(unsafe.Add(a, uint32(l0)+45)) = gJ
	gK = *(*int64)(unsafe.Add(a, uint32(b)+117))
	*(*int64)(unsafe.Add(a, uint32(l0)+37)) = gK
	gL = *(*int64)(unsafe.Add(a, uint32(b)+109))
	*(*int64)(unsafe.Add(a, uint32(l0)+29)) = gL
	gM = *(*int64)(unsafe.Add(a, uint32(b)+101))
	*(*int64)(unsafe.Add(a, uint32(l0)+21)) = gM
	gN = *(*int64)(unsafe.Add(a, uint32(b)+93))
	*(*int64)(unsafe.Add(a, uint32(l0)+13)) = gN
	gO = *(*int64)(unsafe.Add(a, uint32(b)+85))
	*(*int64)(unsafe.Add(a, uint32(l0)+5)) = gO
	*(*uint8)(unsafe.Add(a, uint32(l0)+4)) = uint8(bq)
	*(*int32)(unsafe.Add(a, uint32(l0))) = cl
	goto a
n:
	if j == aj {
		goto a0
	}
	aR = bo + j
	ak = int32(*(*int8)(unsafe.Add(a, uint32(aR))))
	if ak <= -1 {
		goto a1
	}
	al = ak & 255
p:
	m.G0 = I + 16
	goto aY
aO:
	ec = int32(*(*int8)(unsafe.Add(a, uint32(bo+j))))
	if ec < -64 {
		goto aP
	}
	goto n
a2:
	eg = int32(*(*uint8)(unsafe.Add(a, uint32(aR)+3)))
	al = cj<<6 | eg&63 | bp<<18&1835008
	goto p
a0:
	ef = m.G2
	*(*int64)(unsafe.Add(a, uint32(I)+8)) = base.I64_extend_i32_u(ef+32)<<32 | base.I64_extend_i32_u(I+4)
	ck = m.G1
	Fn217(m, ck+1099, I+8, ck+535180)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a1:
	ed = int32(*(*uint8)(unsafe.Add(a, uint32(aR)+1)))
	ci = ed & 63
	bp = ak & 31
	if !(4294967263 < uint32(ak)) {
		al = bp<<6 | ci
		goto p
	}
	ee = int32(*(*uint8)(unsafe.Add(a, uint32(aR)+2)))
	cj = ci<<6 | ee&63
	if 4294967280 <= uint32(ak) {
		goto a2
	}
	al = cj | bp<<12
	goto p
aZ:
	gP = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = gP
	ek = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ek
	if e == 0 {
		goto a3
	}
	br = bb + 24
	am = 0
	cm = aI
a4:
	el = int32(*(*uint8)(unsafe.Add(a, uint32(br))))
	if el == bq&255 {
		goto a5
	}
	cn = cm + -28
	if cn != 0 {
		br = br + 28
		am = am + 1
		cm = cn
		goto a4
	}
a3:
	co = 1
	em = base.B2i32(al == 10)
	if al == 10 {
		goto a6
	}
	cp = ch + co
a7:
	en = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if e != en {
		bu = bb
		goto O
	}
	aS = b + 12
	eo = m.G0
	y = eo - 16
	m.G0 = y
	bs = 4
	cq = *(*int32)(unsafe.Add(a, uint32(aS)))
	ep = *(*int32)(unsafe.Add(a, uint32(aS)+4))
	cr = cq << 1
	if uint32(bs) < uint32(cr) {
		goto a8
	}
	bt = bs
a9:
	Fn3691(m, y+bs, cq, ep, bt, 4, 28)
	a = m.M
	eq = *(*int32)(unsafe.Add(a, uint32(y)+4))
	if eq != 1 {
		goto ba
	}
	er = *(*int32)(unsafe.Add(a, uint32(y)+8))
	es = *(*int32)(unsafe.Add(a, uint32(y)+12))
	Fn257(m, er, es)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a5:
	ew = *(*int32)(unsafe.Add(a, uint32(c)))
	ex = m.G0
	K = ex - 16
	m.G0 = K
	an = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bv = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ey = *(*int32)(unsafe.Add(a, uint32(l1)))
	k = *(*int32)(unsafe.Add(a, uint32(ey)+80))
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = k
	if k == 0 {
		goto q
	}
	if uint32(k) < uint32(an) {
		goto bb
	}
	if k == an {
		goto q
	}
bc:
	eE = m.G1
	Fn258(m, bv, an, k, an, eE+535164)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a6:
	cp = co
	goto a7
O:
	J = bu + e*28
	ev = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = ev
	gQ = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(J))) = gQ
	*(*uint8)(unsafe.Add(a, uint32(J)+24)) = uint8(bq)
	*(*int32)(unsafe.Add(a, uint32(J)+20)) = cp
	*(*int32)(unsafe.Add(a, uint32(J)+16)) = d9 + em
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = cg
	df = bu
	dg = bc
	dh = bd
	di = be
	goto K
bd:
	eu = *(*int32)(unsafe.Add(a, uint32(b)+16))
	bu = eu
	goto O
a8:
	bt = cr
	goto a9
ba:
	et = *(*int32)(unsafe.Add(a, uint32(y)+8))
	*(*int32)(unsafe.Add(a, uint32(aS))) = bt
	*(*int32)(unsafe.Add(a, uint32(aS)+4)) = et
	m.G0 = y + 16
	goto bd
r:
	cw = aU + ew
	if uint32(cw) < uint32(aU) {
		goto aq
	}
	cx = *(*int32)(unsafe.Add(a, uint32(d)+88))
	if cx == -1 {
		goto ap
	}
	eF = *(*int32)(unsafe.Add(a, uint32(d)+84))
	eG = m.G0
	N = eG - 16
	m.G0 = N
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bx = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	eH = *(*int32)(unsafe.Add(a, uint32(l1)))
	l = *(*int32)(unsafe.Add(a, uint32(eH)+80))
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = l
	if l == 0 {
		goto s
	}
	if uint32(l) < uint32(ap) {
		goto be
	}
	if l == ap {
		goto s
	}
bf:
	eN = m.G1
	Fn258(m, bx, ap, l, ap, eN+535164)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bg:
	if 2048 <= uint32(L) {
		goto bh
	}
	aU = 2
	goto r
bi:
	if 128 <= uint32(L) {
		goto bg
	}
	aU = 1
	goto r
q:
	if k == an {
		goto bj
	}
	aT = bv + k
	ao = int32(*(*int8)(unsafe.Add(a, uint32(aT))))
	if ao <= -1 {
		goto bk
	}
	L = ao & 255
t:
	m.G0 = K + 16
	goto bi
bb:
	ez = int32(*(*int8)(unsafe.Add(a, uint32(bv+k))))
	if ez < -64 {
		goto bc
	}
	goto q
bl:
	eD = int32(*(*uint8)(unsafe.Add(a, uint32(aT)+3)))
	L = ct<<6 | eD&63 | bw<<18&1835008
	goto t
bj:
	eC = m.G2
	*(*int64)(unsafe.Add(a, uint32(K)+8)) = base.I64_extend_i32_u(eC+32)<<32 | base.I64_extend_i32_u(K+4)
	cu = m.G1
	Fn217(m, cu+1099, K+8, cu+535180)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bk:
	eA = int32(*(*uint8)(unsafe.Add(a, uint32(aT)+1)))
	cs = eA & 63
	bw = ao & 31
	if !(4294967263 < uint32(ao)) {
		L = bw<<6 | cs
		goto t
	}
	eB = int32(*(*uint8)(unsafe.Add(a, uint32(aT)+2)))
	ct = cs<<6 | eB&63
	if 4294967280 <= uint32(ao) {
		goto bl
	}
	L = ct | bw<<12
	goto t
bh:
	if uint32(L) < 65536 {
		goto bm
	}
	cv = 4
bn:
	aU = cv
	goto r
bm:
	cv = 3
	goto bn
bo:
	if uint32(e) <= uint32(am) {
		goto bp
	}
	eO = *(*int32)(unsafe.Add(a, uint32(b)+16))
	bz = eO + am*28
	gR = *(*int64)(unsafe.Add(a, uint32(bz)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = gR
	gS = *(*int64)(unsafe.Add(a, uint32(bz)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = gS
	gT = *(*int64)(unsafe.Add(a, uint32(bz)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = gT
	z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if z == 0 {
		bA = 1
		goto P
	}
	eP = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aW = m.Env.Malloc(m, z)
	a = m.M
	if aW == 0 {
		goto ao
	}
	if z == 0 {
		bA = aW
		goto P
	}
	base.MemoryCopy(m, aW, eP, z)
	bA = aW
P:
	gU = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = gU
	gV = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = gV
	gW = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = gW
	gX = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = gX
	eQ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = eQ
	cB = 1
	eR = base.B2i32(ar == 10)
	if ar == 10 {
		goto bq
	}
	cC = cx + cB
br:
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = cC
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = eF + eR
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = cw
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = z
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = bA
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = z
	*(*int32)(unsafe.Add(a, uint32(l0))) = 13
	goto a
s:
	if l == ap {
		goto bs
	}
	aV = bx + l
	aq = int32(*(*int8)(unsafe.Add(a, uint32(aV))))
	if aq <= -1 {
		goto bt
	}
	ar = aq & 255
u:
	m.G0 = N + 16
	goto bo
be:
	eI = int32(*(*int8)(unsafe.Add(a, uint32(bx+l))))
	if eI < -64 {
		goto bf
	}
	goto s
bu:
	eM = int32(*(*uint8)(unsafe.Add(a, uint32(aV)+3)))
	ar = cz<<6 | eM&63 | by<<18&1835008
	goto u
bs:
	eL = m.G2
	*(*int64)(unsafe.Add(a, uint32(N)+8)) = base.I64_extend_i32_u(eL+32)<<32 | base.I64_extend_i32_u(N+4)
	cA = m.G1
	Fn217(m, cA+1099, N+8, cA+535180)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bt:
	eJ = int32(*(*uint8)(unsafe.Add(a, uint32(aV)+1)))
	cy = eJ & 63
	by = aq & 31
	if !(4294967263 < uint32(aq)) {
		ar = by<<6 | cy
		goto u
	}
	eK = int32(*(*uint8)(unsafe.Add(a, uint32(aV)+2)))
	cz = cy<<6 | eK&63
	if 4294967280 <= uint32(aq) {
		goto bu
	}
	ar = cz | by<<12
	goto u
bp:
	eS = m.G1
	eT = m.G0
	cD = 32
	n = eT - cD
	m.G0 = n
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = am
	eU = m.G2
	du = base.I64_extend_i32_u(eU+cD) << 32
	*(*int64)(unsafe.Add(a, uint32(n)+24)) = du | base.I64_extend_i32_u(n+8)
	*(*int64)(unsafe.Add(a, uint32(n)+16)) = du | base.I64_extend_i32_u(n+12)
	eV = m.G1
	Fn217(m, eV+1375, n+16, eS+535420)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bq:
	cC = cB
	goto br
v:
	cJ = aY + e4
	if uint32(cJ) < uint32(aY) {
		goto ac
	}
	cK = *(*int32)(unsafe.Add(a, uint32(d)+88))
	if cK == -1 {
		goto ab
	}
	fd = *(*int32)(unsafe.Add(a, uint32(d)+84))
	fe = m.G0
	Q = fe - 16
	m.G0 = Q
	au = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bD = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ff = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = *(*int32)(unsafe.Add(a, uint32(ff)+80))
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = p
	if p == 0 {
		goto w
	}
	if uint32(p) < uint32(au) {
		goto bv
	}
	if p == au {
		goto w
	}
bw:
	fl = m.G1
	Fn258(m, bD, au, p, au, fl+535164)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bx:
	if 2048 <= uint32(P) {
		goto by
	}
	aY = 2
	goto v
bz:
	if 128 <= uint32(P) {
		goto bx
	}
	aY = 1
	goto v
f:
	if o == as {
		goto bA
	}
	aX = bB + o
	at = int32(*(*int8)(unsafe.Add(a, uint32(aX))))
	if at <= -1 {
		goto bB
	}
	P = at & 255
x:
	m.G0 = O + 16
	goto bz
am:
	e7 = int32(*(*int8)(unsafe.Add(a, uint32(bB+o))))
	if e7 < -64 {
		goto an
	}
	goto f
bC:
	fb = int32(*(*uint8)(unsafe.Add(a, uint32(aX)+3)))
	P = cG<<6 | fb&63 | bC<<18&1835008
	goto x
bA:
	fa = m.G2
	*(*int64)(unsafe.Add(a, uint32(O)+8)) = base.I64_extend_i32_u(fa+32)<<32 | base.I64_extend_i32_u(O+4)
	cH = m.G1
	Fn217(m, cH+1099, O+8, cH+535180)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bB:
	e8 = int32(*(*uint8)(unsafe.Add(a, uint32(aX)+1)))
	cF = e8 & 63
	bC = at & 31
	if !(4294967263 < uint32(at)) {
		P = bC<<6 | cF
		goto x
	}
	e9 = int32(*(*uint8)(unsafe.Add(a, uint32(aX)+2)))
	cG = cF<<6 | e9&63
	if 4294967280 <= uint32(at) {
		goto bC
	}
	P = cG | bC<<12
	goto x
by:
	if uint32(P) < 65536 {
		goto bD
	}
	cI = 4
bE:
	aY = cI
	goto v
bD:
	cI = 3
	goto bE
bF:
	fm = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = fm
	g1 = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = g1
	fn = *(*int32)(unsafe.Add(a, uint32(d)+80))
	fo = m.G0
	R = fo - 16
	m.G0 = R
	ax = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bF = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	fp = *(*int32)(unsafe.Add(a, uint32(l1)))
	q = *(*int32)(unsafe.Add(a, uint32(fp)+80))
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = q
	if q == 0 {
		goto y
	}
	if uint32(q) < uint32(ax) {
		goto bG
	}
	if q == ax {
		goto y
	}
bH:
	fv = m.G1
	Fn258(m, bF, ax, q, ax, fv+535164)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
w:
	if p == au {
		goto bI
	}
	aZ = bD + p
	av = int32(*(*int8)(unsafe.Add(a, uint32(aZ))))
	if av <= -1 {
		goto bJ
	}
	aw = av & 255
z:
	m.G0 = Q + 16
	goto bF
bv:
	fg = int32(*(*int8)(unsafe.Add(a, uint32(bD+p))))
	if fg < -64 {
		goto bw
	}
	goto w
bK:
	fk = int32(*(*uint8)(unsafe.Add(a, uint32(aZ)+3)))
	aw = cM<<6 | fk&63 | bE<<18&1835008
	goto z
bI:
	fj = m.G2
	*(*int64)(unsafe.Add(a, uint32(Q)+8)) = base.I64_extend_i32_u(fj+32)<<32 | base.I64_extend_i32_u(Q+4)
	cN = m.G1
	Fn217(m, cN+1099, Q+8, cN+535180)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bJ:
	fh = int32(*(*uint8)(unsafe.Add(a, uint32(aZ)+1)))
	cL = fh & 63
	bE = av & 31
	if !(4294967263 < uint32(av)) {
		aw = bE<<6 | cL
		goto z
	}
	fi = int32(*(*uint8)(unsafe.Add(a, uint32(aZ)+2)))
	cM = cL<<6 | fi&63
	if 4294967280 <= uint32(av) {
		goto bK
	}
	aw = cM | bE<<12
	goto z
A:
	cS = a1 + fn
	if uint32(cS) < uint32(a1) {
		goto aa
	}
	cT = *(*int32)(unsafe.Add(a, uint32(d)+88))
	if cT == -1 {
		goto Z
	}
	fw = *(*int32)(unsafe.Add(a, uint32(d)+84))
	fx = m.G0
	T = fx - 16
	m.G0 = T
	az = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bH = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	fy = *(*int32)(unsafe.Add(a, uint32(l1)))
	r = *(*int32)(unsafe.Add(a, uint32(fy)+80))
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = r
	if r == 0 {
		goto B
	}
	if uint32(r) < uint32(az) {
		goto bL
	}
	if r == az {
		goto B
	}
bM:
	fE = m.G1
	Fn258(m, bH, az, r, az, fE+535164)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bN:
	if uint32(S) < 128 {
		a1 = 1
		goto A
	}
	if uint32(S) < 2048 {
		a1 = 2
		goto A
	}
	if uint32(S) < 65536 {
		goto bO
	}
	cR = 4
bP:
	a1 = cR
	goto A
y:
	if q == ax {
		goto bQ
	}
	a0 = bF + q
	ay = int32(*(*int8)(unsafe.Add(a, uint32(a0))))
	if ay <= -1 {
		goto bR
	}
	S = ay & 255
C:
	m.G0 = R + 16
	goto bN
bG:
	fq = int32(*(*int8)(unsafe.Add(a, uint32(bF+q))))
	if fq < -64 {
		goto bH
	}
	goto y
bS:
	fu = int32(*(*uint8)(unsafe.Add(a, uint32(a0)+3)))
	S = cP<<6 | fu&63 | bG<<18&1835008
	goto C
bQ:
	ft = m.G2
	*(*int64)(unsafe.Add(a, uint32(R)+8)) = base.I64_extend_i32_u(ft+32)<<32 | base.I64_extend_i32_u(R+4)
	cQ = m.G1
	Fn217(m, cQ+1099, R+8, cQ+535180)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bR:
	fr = int32(*(*uint8)(unsafe.Add(a, uint32(a0)+1)))
	cO = fr & 63
	bG = ay & 31
	if !(4294967263 < uint32(ay)) {
		S = bG<<6 | cO
		goto C
	}
	fs = int32(*(*uint8)(unsafe.Add(a, uint32(a0)+2)))
	cP = cO<<6 | fs&63
	if 4294967280 <= uint32(ay) {
		goto bS
	}
	S = cP | bG<<12
	goto C
bO:
	cR = 3
	goto bP
bT:
	fF = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = fF
	g2 = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = g2
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if e == 0 {
		goto bU
	}
	cX = 0
	bK = cX
	aC = cX
bV:
	fG = int32(*(*uint8)(unsafe.Add(a, uint32(bJ+24+bK))))
	if fG == 255 {
		goto bW
	}
	cY = bK + 28
	if aI != cY {
		bK = cY
		aC = aC + 1
		goto bV
	}
bU:
	bL = 1
	a3 = 10
	fH = base.B2i32(aw == a3)
	fI = base.B2i32(aB == a3)
	if aB == a3 {
		goto bX
	}
	cZ = cT + bL
bY:
	fJ = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if e != fJ {
		bO = bJ
		goto Q
	}
	a4 = b + 12
	fK = m.G0
	A = fK - 16
	m.G0 = A
	bM = 4
	c0 = *(*int32)(unsafe.Add(a, uint32(a4)))
	fL = *(*int32)(unsafe.Add(a, uint32(a4)+4))
	c1 = c0 << 1
	if uint32(bM) < uint32(c1) {
		goto bZ
	}
	bN = bM
b0:
	Fn3691(m, A+bM, c0, fL, bN, 4, 28)
	a = m.M
	fM = *(*int32)(unsafe.Add(a, uint32(A)+4))
	if fM != 1 {
		goto b1
	}
	fN = *(*int32)(unsafe.Add(a, uint32(A)+8))
	fO = *(*int32)(unsafe.Add(a, uint32(A)+12))
	Fn257(m, fN, fO)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
B:
	if r == az {
		goto b2
	}
	a2 = bH + r
	aA = int32(*(*int8)(unsafe.Add(a, uint32(a2))))
	if aA <= -1 {
		goto b3
	}
	aB = aA & 255
D:
	m.G0 = T + 16
	goto bT
bL:
	fz = int32(*(*int8)(unsafe.Add(a, uint32(bH+r))))
	if fz < -64 {
		goto bM
	}
	goto B
b4:
	fD = int32(*(*uint8)(unsafe.Add(a, uint32(a2)+3)))
	aB = cV<<6 | fD&63 | bI<<18&1835008
	goto D
b2:
	fC = m.G2
	*(*int64)(unsafe.Add(a, uint32(T)+8)) = base.I64_extend_i32_u(fC+32)<<32 | base.I64_extend_i32_u(T+4)
	cW = m.G1
	Fn217(m, cW+1099, T+8, cW+535180)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b3:
	fA = int32(*(*uint8)(unsafe.Add(a, uint32(a2)+1)))
	cU = fA & 63
	bI = aA & 31
	if !(4294967263 < uint32(aA)) {
		aB = bI<<6 | cU
		goto D
	}
	fB = int32(*(*uint8)(unsafe.Add(a, uint32(a2)+2)))
	cV = cU<<6 | fB&63
	if 4294967280 <= uint32(aA) {
		goto b4
	}
	aB = cV | bI<<12
	goto D
bW:
	fT = *(*int32)(unsafe.Add(a, uint32(c)))
	fU = m.G0
	V = fU - 16
	m.G0 = V
	aD = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bP = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	fV = *(*int32)(unsafe.Add(a, uint32(l1)))
	s = *(*int32)(unsafe.Add(a, uint32(fV)+80))
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = s
	if s == 0 {
		goto E
	}
	if uint32(s) < uint32(aD) {
		goto b5
	}
	if s == aD {
		goto E
	}
b6:
	f1 = m.G1
	Fn258(m, bP, aD, s, aD, f1+535164)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bX:
	cZ = bL
	goto bY
Q:
	if aw == a3 {
		goto b7
	}
	c2 = cK + bL
b8:
	U = bO + e*28
	fR = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(U)+8)) = fR
	g3 = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(U))) = g3
	fS = 255
	*(*uint8)(unsafe.Add(a, uint32(U)+24)) = uint8(fS)
	*(*int32)(unsafe.Add(a, uint32(U)+20)) = cZ
	*(*int32)(unsafe.Add(a, uint32(U)+16)) = fw + fI
	*(*int32)(unsafe.Add(a, uint32(U)+12)) = cS
	df = bO
	dg = c2
	dh = fd + fH
	di = cJ
	goto K
b9:
	fQ = *(*int32)(unsafe.Add(a, uint32(b)+16))
	bO = fQ
	goto Q
bZ:
	bN = c1
	goto b0
b1:
	fP = *(*int32)(unsafe.Add(a, uint32(A)+8))
	*(*int32)(unsafe.Add(a, uint32(a4))) = bN
	*(*int32)(unsafe.Add(a, uint32(a4)+4)) = fP
	m.G0 = A + 16
	goto b9
b7:
	c2 = 1
	goto b8
F:
	c7 = a6 + fT
	if uint32(c7) < uint32(a6) {
		goto Y
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(d)+88))
	if c8 == -1 {
		goto X
	}
	f2 = *(*int32)(unsafe.Add(a, uint32(d)+84))
	f3 = m.G0
	X = f3 - 16
	m.G0 = X
	aF = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bR = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	f4 = *(*int32)(unsafe.Add(a, uint32(l1)))
	t = *(*int32)(unsafe.Add(a, uint32(f4)+80))
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = t
	if t == 0 {
		goto G
	}
	if uint32(t) < uint32(aF) {
		goto ca
	}
	if t == aF {
		goto G
	}
cb:
	ga = m.G1
	Fn258(m, bR, aF, t, aF, ga+535164)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cc:
	if 2048 <= uint32(W) {
		goto cd
	}
	a6 = 2
	goto F
ce:
	if 128 <= uint32(W) {
		goto cc
	}
	a6 = 1
	goto F
E:
	if s == aD {
		goto cf
	}
	a5 = bP + s
	aE = int32(*(*int8)(unsafe.Add(a, uint32(a5))))
	if aE <= -1 {
		goto cg
	}
	W = aE & 255
H:
	m.G0 = V + 16
	goto ce
b5:
	fW = int32(*(*int8)(unsafe.Add(a, uint32(bP+s))))
	if fW < -64 {
		goto b6
	}
	goto E
ch:
	f0 = int32(*(*uint8)(unsafe.Add(a, uint32(a5)+3)))
	W = c4<<6 | f0&63 | bQ<<18&1835008
	goto H
cf:
	fZ = m.G2
	*(*int64)(unsafe.Add(a, uint32(V)+8)) = base.I64_extend_i32_u(fZ+32)<<32 | base.I64_extend_i32_u(V+4)
	c5 = m.G1
	Fn217(m, c5+1099, V+8, c5+535180)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cg:
	fX = int32(*(*uint8)(unsafe.Add(a, uint32(a5)+1)))
	c3 = fX & 63
	bQ = aE & 31
	if !(4294967263 < uint32(aE)) {
		W = bQ<<6 | c3
		goto H
	}
	fY = int32(*(*uint8)(unsafe.Add(a, uint32(a5)+2)))
	c4 = c3<<6 | fY&63
	if 4294967280 <= uint32(aE) {
		goto ch
	}
	W = c4 | bQ<<12
	goto H
cd:
	if uint32(W) < 65536 {
		goto ci
	}
	c6 = 4
cj:
	a6 = c6
	goto F
ci:
	c6 = 3
	goto cj
ck:
	if uint32(e) <= uint32(aC) {
		goto cl
	}
	bT = bJ + aC*28
	g4 = *(*int64)(unsafe.Add(a, uint32(bT)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = g4
	g5 = *(*int64)(unsafe.Add(a, uint32(bT)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = g5
	g6 = *(*int64)(unsafe.Add(a, uint32(bT)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = g6
	B = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if B == 0 {
		bU = 1
		goto R
	}
	gb = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a8 = m.Env.Malloc(m, B)
	a = m.M
	if a8 == 0 {
		goto W
	}
	if B == 0 {
		bU = a8
		goto R
	}
	base.MemoryCopy(m, a8, gb, B)
	bU = a8
R:
	g7 = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = g7
	g8 = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = g8
	g9 = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = g9
	ha = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = ha
	gc = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = gc
	dc = 1
	gd = base.B2i32(aH == 10)
	if aH == 10 {
		goto cm
	}
	dd = c8 + dc
cn:
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = dd
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = f2 + gd
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = c7
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = B
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = bU
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = B
	*(*int32)(unsafe.Add(a, uint32(l0))) = 14
	goto a
G:
	if t == aF {
		goto co
	}
	a7 = bR + t
	aG = int32(*(*int8)(unsafe.Add(a, uint32(a7))))
	if aG <= -1 {
		goto cp
	}
	aH = aG & 255
I:
	m.G0 = X + 16
	goto ck
ca:
	f5 = int32(*(*int8)(unsafe.Add(a, uint32(bR+t))))
	if f5 < -64 {
		goto cb
	}
	goto G
cq:
	f9 = int32(*(*uint8)(unsafe.Add(a, uint32(a7)+3)))
	aH = da<<6 | f9&63 | bS<<18&1835008
	goto I
co:
	f8 = m.G2
	*(*int64)(unsafe.Add(a, uint32(X)+8)) = base.I64_extend_i32_u(f8+32)<<32 | base.I64_extend_i32_u(X+4)
	db = m.G1
	Fn217(m, db+1099, X+8, db+535180)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cp:
	f6 = int32(*(*uint8)(unsafe.Add(a, uint32(a7)+1)))
	c9 = f6 & 63
	bS = aG & 31
	if !(4294967263 < uint32(aG)) {
		aH = bS<<6 | c9
		goto I
	}
	f7 = int32(*(*uint8)(unsafe.Add(a, uint32(a7)+2)))
	da = c9<<6 | f7&63
	if 4294967280 <= uint32(aG) {
		goto cq
	}
	aH = da | bS<<12
	goto I
cl:
	ge = m.G1
	gf = m.G0
	de = 32
	u = gf - de
	m.G0 = u
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = aC
	gg = m.G2
	dw = base.I64_extend_i32_u(gg+de) << 32
	*(*int64)(unsafe.Add(a, uint32(u)+24)) = dw | base.I64_extend_i32_u(u+8)
	*(*int64)(unsafe.Add(a, uint32(u)+16)) = dw | base.I64_extend_i32_u(u+12)
	gh = m.G1
	Fn217(m, gh+1375, u+16, ge+535404)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cm:
	dd = dc
	goto cn
cr:
	if a9 != 0 {
		aI = aI + 28
		e = dj
		bb = df
		b1 = dZ
		bc = dg
		bd = dh
		be = di
		goto S
	}
	goto ad
b:
	goto cr
ag:
	gk = m.G1
	Fn247(m, gk+535084)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
af:
	if dm != -1 {
		do = dm + 1
		dp = bV
		goto ah
	}
	gj = m.G1
	Fn247(m, gj+535116)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ai:
	if !(2048 <= uint32(bW)) {
		bX = 2
		goto L
	}
	if uint32(bW) < 65536 {
		goto cs
	}
	dq = 4
ct:
	bX = dq
	goto L
cs:
	dq = 3
	goto ct
e:
	if v == Z {
		a9 = dk
		goto b
	}
	dr = 1
	gm = int32(*(*int8)(unsafe.Add(a, uint32(bY+v))))
	if -1 < gm {
		a9 = dr
		goto b
	}
	a9 = dr
	goto b
aj:
	gl = int32(*(*int8)(unsafe.Add(a, uint32(bY+v))))
	if gl < -64 {
		goto ak
	}
	goto e
ae:
	gp = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ba = m.Env.Malloc(m, C)
	a = m.M
	if ba == 0 {
		goto V
	}
	if C == 0 {
		bZ = ba
		goto J
	}
	base.MemoryCopy(m, ba, gp, C)
	bZ = ba
	goto J
}
