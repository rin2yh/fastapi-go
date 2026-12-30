//go:build !arm64 && !amd64

package p87

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p86"
	"unsafe"
)

func Fn1212(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cx, b, aC, cy, Q, aD, ai, aE, aj, aF, cz, cA, ak, aG, al, aH int32
	var R, cB, cC, cD, cE, cF, aI, am, an, aJ, cG, aK, aL, ao, w, x int32
	var cH, cI, cJ, cK, aM, aN, S, T, aO, cL, aP, aQ, D, cM, ap, cN int32
	var aR, aS, aT, aU, aV, c, aW, cO, E, cP, aX, aY, aZ, a0, U, a1 int32
	var cQ, a2, a3, F, cR, cS, a4, a5, a6, a7, t, a8, cT, G, cU, cV int32
	var cW, cX, cY, k, a9, ba, cZ, c0, aq, c1, c2, c3, H, V, bb, ar int32
	var bc, bd, c4, c5, as, i, be, bf, c6, c7, c8, c9, bg, bh, bi, bj int32
	var da, y, bk, bl, bm, bn, u, bo, bp, bq, br, db, dc, I, bs, at int32
	var dd, bt, de, v, bu, df, dg, j, bv, bw, bx, W, by, dh, bz, bA int32
	var z, di, dj, bB, bC, bD, bE, o, bF, bG, dk, J, dl, dm, dn, do int32
	var dp, h, bH, bI, bJ, bK, dq, dr, bL, ds, dt, du, K, X, bM, bN int32
	var bO, p, q, au, bP, bQ, dv, dw, bR, Y, bS, bT, g, dx, dy, dz int32
	var dA, bU, bV, dB, dC, r, dD, bW, dE, bX, dF, dG, l, bY, bZ, dH int32
	var dI, av, aw, b0, b1, b2, b3, L, b4, ax, b5, b6, N, b7, b8, Z int32
	var b9, ca, cb, ay, cc, dJ, az, aA, cd, ce, cf, aa, ab, ac, cg, ch int32
	var d, e, f, ci, A, B, C, cj, ck, n, s, cl, cm, ad, cn, co int32
	var ae, cp, cq, O, af, dK, dL, dM, ag, cr, cs, ah, ct, cu, cv, P int32
	var dN, cw, aB int64
	_, _, _, _, _, _, _ = cD, cM, cR, c5, di, dw, dM
	cx = m.G0
	b = cx - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	aC = m.G1
	cy = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cy
	dN = *(*int64)(unsafe.Add(a, uint32(aC)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dN
	if l3 == 0 {
		goto o
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if Q < 0 {
		goto f
	}
	if Q == 0 {
		goto o
	}
	aD = l1 + l2<<2
	switch l2 {
	case 0:
		goto J
	case 1:
		goto p
	case 2:
		goto K
	default:
	}
L:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	R = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = R + 27005
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = R + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = R + 20997
	cB = m.G15
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	cD = m.Env.PyErr_Format(m, cC, R+99579, b)
	a = m.M
g:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if ah == 0 {
		goto j
	}
	ct = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < ct {
		goto j
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = cu
	if cu != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
j:
	cv = m.G1
	Fn942(m, cv+26971, 614, cv+1742)
	a = m.M
	P = 0
h:
	m.G0 = b + 80
	return P
f:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if ag == 0 {
		goto g
	}
	cr = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cr {
		goto g
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = cs
	if cs != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
	goto g
c:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = O
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	af = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = af + 27005
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = af + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = af + 20997
	dK = m.G15
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	dM = m.Env.PyErr_Format(m, dL, af+99579, b+32)
	a = m.M
	goto f
M:
	O = w + 2
	goto c
N:
	O = w + 3
	goto c
i:
	aN = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[2])))
	T = *(*int32)(unsafe.Add(a, uint32(b)+60))
	aO = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[3])))
	if aO < 1 {
		goto q
	}
	cL = *(*int32)(unsafe.Add(a, uint32(S)+16))
	if cL != 12 {
		goto q
	}
	aP = m.G1
	aQ = aO + -1
	*(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[3]))) = aQ
	D = *(*int32)(unsafe.Add(a, uint32(aP+840532+aQ<<2)+3632))
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(D))) = 0
	cM = m.Env.PyObject_Init(m, D, S)
	a = m.M
	m.Env.PyObject_GC_Track(m, D)
	a = m.M
	c = D
O:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = T
	aW = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < aW {
		E = T
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = aW + 1
	cO = *(*int32)(unsafe.Add(a, uint32(c)+8))
	E = cO
P:
	cP = m.G5
	if E != cP {
		goto Q
	}
	aX = m.G5
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < aY {
		n = aX
		s = c
		goto d
	}
	aZ = m.G5
	*(*int32)(unsafe.Add(a, uint32(aZ))) = aY + 1
	n = aZ
	s = c
d:
	cl = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cl {
		goto r
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cm
	if cm != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
r:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if ad == 0 {
		goto k
	}
	cn = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cn {
		goto k
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = co
	if co != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
k:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if ae == 0 {
		P = n
		goto h
	}
	cp = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cp {
		P = n
		goto h
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = cq
	if cq != 0 {
		P = n
		goto h
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
	P = n
	goto h
s:
	aI = (2 - l2) & 3
	if aI == 0 {
		ao = l2
		goto R
	}
	am = l2
	an = b + 56 + l2<<2
	aJ = aI
S:
	cG = *(*int32)(unsafe.Add(a, uint32(an)))
	if cG == 0 {
		O = am
		goto c
	}
	aK = am + 1
	aL = aJ + -1
	if aL != 0 {
		am = aK
		an = an + 4
		aJ = aL
		goto S
	}
	ao = aK
R:
	if uint32(l2+1) < 3 {
		goto i
	}
	w = ao
	x = b + 56 + ao<<2
T:
	cH = *(*int32)(unsafe.Add(a, uint32(x)))
	if cH == 0 {
		O = w
		goto c
	}
	cI = *(*int32)(unsafe.Add(a, uint32(x+4)))
	if cI != 0 {
		goto U
	}
	O = w + 1
	goto c
J:
	cE = m.G1
	cF = Fn1153(m, l3, aD, b+64, b+56, l2, Q, cE+27005)
	a = m.M
	if cF < 0 {
		goto f
	}
	goto s
o:
	if l2 != 2 {
		goto L
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l1)))
	aG = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < aG {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = aG + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ak
	al = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < aH {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = aH + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = al
	goto i
p:
	aj = *(*int32)(unsafe.Add(a, uint32(l1)))
	aF = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < aF {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = aF + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aj
	cz = m.G1
	cA = Fn1153(m, l3, aD, b+64, b+56, l2, Q, cz+27005)
	a = m.M
	if cA < 0 {
		goto f
	}
	if 1 < uint32(l2) {
		goto i
	}
	goto s
K:
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < aE {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = aE + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ai
	goto p
U:
	cJ = *(*int32)(unsafe.Add(a, uint32(x+8)))
	if cJ == 0 {
		goto M
	}
	cK = *(*int32)(unsafe.Add(a, uint32(x+12)))
	if cK == 0 {
		goto N
	}
	aM = w + 4
	if aM != 2 {
		w = aM
		x = x + 16
		goto T
	}
	goto i
l:
	if C == 0 {
		n = A
		s = B
		goto d
	}
	cj = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < cj {
		n = A
		s = B
		goto d
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = ck
	if ck != 0 {
		n = A
		s = B
		goto d
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	n = A
	s = B
	goto d
a:
	ci = m.G1
	Fn942(m, ci+26971, f, ci+1742)
	a = m.M
	A = 0
	B = d
	C = e
	goto l
q:
	ap = 0
	cN = *(*int32)(unsafe.Add(a, uint32(S)+152))
	aR = m.T0[cN].(func(*base.Module, int32, int32) int32)(m, S, ap)
	a = m.M
	if aR != 0 {
		c = aR
		goto O
	}
	aS = 614
	aT = m.G5
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < aU {
		d = aT
		e = ap
		f = aS
		goto a
	}
	aV = m.G5
	*(*int32)(unsafe.Add(a, uint32(aV))) = aU + 1
	d = aV
	e = ap
	f = aS
	goto a
Q:
	a0 = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[4])))
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[5])))
	if a1 < 1 {
		goto t
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(U)+16))
	if cQ != 16 {
		goto t
	}
	a2 = m.G1
	a3 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[5]))) = a3
	F = *(*int32)(unsafe.Add(a, uint32(a2+840532+a3<<2)+3668))
	cw = 0
	*(*int64)(unsafe.Add(a, uint32(F)+8)) = cw
	*(*int64)(unsafe.Add(a, uint32(F))) = cw
	cR = m.Env.PyObject_Init(m, F, U)
	a = m.M
	m.Env.PyObject_GC_Track(m, F)
	a = m.M
	t = F
Z:
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = E
	a8 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < a8 {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = a8 + 1
aa:
	cT = m.G2
	G = m.G1
	cU = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[6])))
	cV = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[7])))
	cW = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[8])))
	cX = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[9])))
	cY = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[10])))
	k = Fn1164(m, cU, cT+441, cV, t, cW, cX, cY)
	a = m.M
	if k == 0 {
		H = t
		goto m
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < a9 {
		goto u
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ba
	if ba != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
u:
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(k)+60)))
	c0 = 1
	*(*uint8)(unsafe.Add(a, uint32(k)+60)) = uint8(c0)
	aq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aq
	if cZ == aq {
		goto ab
	}
	c1 = m.G1
	c2 = m.G26
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	m.Env.PyErr_SetString(m, c3, c1+44080)
	a = m.M
	cf = aq
ac:
	aa = cf
	ab = k
	ac = 619
ad:
	cg = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cg {
		d = c
		e = aa
		f = ac
		goto a
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = ch
	if ch != 0 {
		d = c
		e = aa
		f = ac
		goto a
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
	d = c
	e = aa
	f = ac
	goto a
ab:
	c4 = m.G5
	c5 = Fn966(m, k, c4, b+64)
	a = m.M
	as = 0
	*(*uint8)(unsafe.Add(a, uint32(k)+60)) = uint8(as)
	i = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if i == as {
		cf = as
		goto ac
	}
	be = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < be {
		goto v
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bf
	if bf != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
v:
	c6 = m.G9
	if i == c6 {
		goto w
	}
	c7 = m.G10
	if i == c7 {
		goto w
	}
	c8 = m.G5
	if i != c8 {
		goto ae
	}
w:
	c9 = m.G9
	bh = base.B2i32(i == c9)
af:
	bi = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bi {
		goto x
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bj
	if bj != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
x:
	if bh == 0 {
		goto ag
	}
	da = *(*int32)(unsafe.Add(a, uint32(c)+8))
	y = m.Env.PySet_New(m, da)
	a = m.M
	if y != 0 {
		goto ah
	}
	d = c
	e = 0
	f = 621
	goto a
m:
	V = 619
	bb = m.G1
	Fn942(m, bb+23982, V, bb+1742)
	a = m.M
	ar = 0
	bc = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bc {
		d = c
		e = ar
		f = V
		goto a
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bd
	if bd != 0 {
		d = c
		e = ar
		f = V
		goto a
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	d = c
	e = ar
	f = V
	goto a
t:
	cS = *(*int32)(unsafe.Add(a, uint32(U)+152))
	a4 = m.T0[cS].(func(*base.Module, int32, int32) int32)(m, U, 0)
	a = m.M
	if a4 != 0 {
		t = a4
		goto Z
	}
	a5 = m.G5
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < a6 {
		H = a5
		goto m
	}
	a7 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a7))) = a6 + 1
	H = a7
	goto m
y:
	az = 623
	aA = 0
	cd = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cd {
		d = c
		e = aA
		f = az
		goto a
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ce
	if ce != 0 {
		d = c
		e = aA
		f = az
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	d = c
	e = aA
	f = az
	goto a
e:
	dx = m.G9
	if g == dx {
		goto z
	}
	dy = m.G10
	if g == dy {
		goto z
	}
	dz = m.G5
	if g != dz {
		goto ai
	}
z:
	dA = m.G9
	bV = base.B2i32(g == dA)
aj:
	if bV == 0 {
		goto ak
	}
	dB = m.G1
	dC = *(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[11])))
	r = Fn929(m, dC)
	a = m.M
	if r != 0 {
		goto al
	}
	d = c
	e = g
	f = 626
	goto a
am:
	dv = m.G5
	dw = Fn966(m, h, dv, b+64)
	a = m.M
	bR = 0
	*(*uint8)(unsafe.Add(a, uint32(h)+60)) = uint8(bR)
	Y = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if Y == bR {
		goto y
	}
	bS = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bS {
		g = Y
		goto e
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bT
	if bT != 0 {
		g = Y
		goto e
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	g = Y
	goto e
b:
	au = 0
	bP = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bP {
		d = c
		e = au
		f = q
		goto a
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bQ
	if bQ != 0 {
		d = c
		e = au
		f = q
		goto a
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	d = c
	e = au
	f = q
	goto a
ae:
	bg = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	if 0 <= bg {
		bh = bg
		goto af
	}
	p = i
	q = 619
	goto b
ag:
	at = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = at
	dd = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dd
	bt = m.G1
	de = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = de
	v = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[13])))
	if v == at {
		goto an
	}
	bu = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bu {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = bu + 1
ao:
	df = m.G1
	dg = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[14])))
	j = m.Env.PyObject_Vectorcall(m, dg, b+68, int32(-2147483647), v)
	a = m.M
	bv = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bv {
		goto A
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bw
	if bw != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
A:
	if j != 0 {
		goto ap
	}
an:
	d = c
	e = at
	f = 623
	goto a
ah:
	bk = 621
	bl = *(*int32)(unsafe.Add(a, uint32(y)+12))
	if bl == -1 {
		p = y
		q = bk
		goto b
	}
	bm = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bm {
		goto B
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bn
	if bn != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
B:
	u = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bo = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bo {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = bo + 1
aq:
	bp = m.Env.PyObject_Size(m, u)
	a = m.M
	if bp == -1 {
		p = u
		q = bk
		goto b
	}
	bq = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bq {
		goto C
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = br
	if br != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
C:
	db = m.G9
	dc = m.G10
	if bl == bp {
		goto ar
	}
	I = db
as:
	bs = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bs {
		g = I
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = bs + 1
	g = I
	goto e
ar:
	I = dc
	goto as
ap:
	bx = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[15])))
	by = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[16])))
	if by < 1 {
		goto D
	}
	dh = *(*int32)(unsafe.Add(a, uint32(W)+16))
	if dh != 24 {
		goto D
	}
	bz = m.G1
	bA = by + -1
	*(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[16]))) = bA
	z = *(*int32)(unsafe.Add(a, uint32(bz+840532+bA<<2)+3704))
	aB = 0
	*(*int64)(unsafe.Add(a, uint32(z)+16)) = aB
	*(*int64)(unsafe.Add(a, uint32(z)+8)) = aB
	*(*int64)(unsafe.Add(a, uint32(z))) = aB
	di = m.Env.PyObject_Init(m, z, W)
	a = m.M
	m.Env.PyObject_GC_Track(m, z)
	a = m.M
	o = z
at:
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = c
	bF = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bF {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bF + 1
au:
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = j
	bG = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bG {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = bG + 1
av:
	dk = m.G2
	J = m.G1
	dl = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[6])))
	dm = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[17])))
	dn = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[8])))
	do = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[9])))
	dp = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[10])))
	h = Fn1164(m, dl, dk+442, dm, o, dn, do, dp)
	a = m.M
	if h == 0 {
		K = o
		goto n
	}
	bH = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bH {
		goto E
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bI
	if bI != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
E:
	bJ = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bJ {
		goto F
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bK
	if bK != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
F:
	dq = int32(*(*uint8)(unsafe.Add(a, uint32(h)+60)))
	dr = 1
	*(*uint8)(unsafe.Add(a, uint32(h)+60)) = uint8(dr)
	bL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bL
	if dq == bL {
		goto am
	}
	ds = m.G1
	dt = m.G26
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	m.Env.PyErr_SetString(m, du, ds+44080)
	a = m.M
	goto y
n:
	X = 623
	bM = m.G1
	Fn942(m, bM+23982, X, bM+1742)
	a = m.M
	bN = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bN {
		p = j
		q = X
		goto b
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bO
	if bO != 0 {
		p = j
		q = X
		goto b
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	p = j
	q = X
	goto b
D:
	dj = *(*int32)(unsafe.Add(a, uint32(W)+152))
	bB = m.T0[dj].(func(*base.Module, int32, int32) int32)(m, W, 0)
	a = m.M
	if bB != 0 {
		o = bB
		goto at
	}
	bC = m.G5
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < bD {
		K = bC
		goto n
	}
	bE = m.G5
	*(*int32)(unsafe.Add(a, uint32(bE))) = bD + 1
	K = bE
	goto n
ai:
	bU = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	if 0 <= bU {
		bV = bU
		goto aj
	}
	d = c
	e = g
	f = 625
	goto a
ak:
	ay = *(*int32)(unsafe.Add(a, uint32(c)+8))
	cc = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < cc {
		A = ay
		B = c
		C = g
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = cc + 1
	dJ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	A = dJ
	B = c
	C = g
	goto l
al:
	dD = m.G1
	bW = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[18])))
	dE = *(*int32)(unsafe.Add(a, uint32(r)+4))
	bX = *(*int32)(unsafe.Add(a, uint32(dE)+72))
	if bX == 0 {
		goto aw
	}
	dF = m.T0[bX].(func(*base.Module, int32, int32) int32)(m, r, bW)
	a = m.M
	l = dF
ax:
	if l != 0 {
		goto ay
	}
	aa = g
	ab = r
	ac = 626
	goto ad
aw:
	dG = m.Env.PyObject_GetAttr(m, r, bW)
	a = m.M
	l = dG
	goto ax
ay:
	bY = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bY {
		goto G
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bZ
	if bZ != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
G:
	dH = *(*int32)(unsafe.Add(a, uint32(l)+4))
	dI = m.G23
	if dH == dI {
		goto az
	}
	L = l
	b4 = b + 68
	ax = 0
	b5 = -2147483648
aA:
	b6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = b6
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ax
	N = Fn931(m, L, b4, b5, b6)
	a = m.M
	Fn894(m, ax)
	a = m.M
	b7 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < b7 {
		goto H
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = b8
	if b8 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
H:
	Z = 626
	if N == 0 {
		d = c
		e = g
		f = Z
		goto a
	}
	b9 = 0
	Fn983(m, N, b9, b9)
	a = m.M
	ca = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ca {
		d = c
		e = g
		f = Z
		goto a
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = cb
	if cb != 0 {
		d = c
		e = g
		f = Z
		goto a
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	d = c
	e = g
	f = Z
	goto a
az:
	av = *(*int32)(unsafe.Add(a, uint32(l)+8))
	aw = *(*int32)(unsafe.Add(a, uint32(l)+12))
	b0 = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < b0 {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = b0 + 1
aB:
	b1 = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < b1 {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = b1 + 1
aC:
	b2 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < b2 {
		goto I
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = b3
	if b3 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
I:
	L = av
	b4 = b + 64
	ax = aw
	b5 = 1
	goto aA
}
func Fn2961(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ct, b, ar, cu, J, as, Z, at, aa, au, cv, cw, ab, av, ac, aw int32
	var K, cx, cy, cz, cA, cB, ax, ad, ae, ay, cC, az, aA, af, z, A int32
	var cD, cE, cF, cG, aB, cH, aC, ag, c, cI, aD, cJ, cK, i, aE, cL int32
	var cM, d, aF, ah, aG, aH, aI, aJ, aK, aL, h, cN, cO, aM, cP, cQ int32
	var cR, L, ai, aN, aO, aP, aQ, aR, C, aS, aT, aj, ak, al, cS, cT int32
	var am, aU, cU, cV, an, aV, cW, cX, ao, q, aW, aX, cY, N, cZ, aY int32
	var c0, c1, g, aZ, a0, a1, a2, D, a3, c2, c3, O, a4, a5, a6, a7 int32
	var a8, a9, ba, bb, bc, bd, c4, be, c5, c6, r, s, bf, bg, c7, bh int32
	var c8, bi, c9, da, bj, bk, bl, bm, db, bn, dc, bo, dd, de, j, bp int32
	var bq, br, df, dg, bs, k, bt, ap, bu, bv, bw, dh, bx, di, by, dj int32
	var dk, l, bz, dl, dm, dn, do, bA, bB, bC, bD, bE, dp, dq, bF, dr int32
	var bG, ds, dt, t, bH, bI, bJ, bK, du, bL, dv, bM, dw, dx, n, bN int32
	var bO, bP, dy, dz, P, bQ, aq, bR, bS, bT, bU, bV, bW, bX, dA, dB int32
	var Q, bY, bZ, b0, b1, b2, b3, b4, b5, u, v, w, B, b6, b7, b8 int32
	var b9, R, S, ca, cb, cc, cd, ce, cf, e, f, cg, dC, T, E, F int32
	var ch, x, y, ci, cj, o, p, U, ck, cl, V, cm, cn, G, W, dD int32
	var dE, dF, X, co, cp, Y, cq, cr, cs, H, I int32
	var dG int64
	_, _ = cz, dF
	ct = m.G0
	b = ct - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	ar = m.G1
	cu = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cu
	dG = *(*int64)(unsafe.Add(a, uint32(ar)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dG
	if l3 == 0 {
		goto r
	}
	J = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if J < 0 {
		goto f
	}
	if J == 0 {
		goto r
	}
	as = l1 + l2<<2
	switch l2 {
	case 0:
		goto O
	case 1:
		goto s
	case 2:
		goto P
	default:
	}
Q:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	K = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = K + 66186
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = K + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = K + 20997
	cx = m.G15
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	cz = m.Env.PyErr_Format(m, cy, K+99579, b)
	a = m.M
g:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if Y == 0 {
		goto k
	}
	cq = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cq {
		goto k
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = cr
	if cr != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
k:
	cs = m.G1
	Fn2794(m, cs+66058, 605, cs+779)
	a = m.M
	H = b
	I = 0
h:
	m.G0 = H + 80
	return I
f:
	X = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if X == 0 {
		goto g
	}
	co = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < co {
		goto g
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = cp
	if cp != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
	goto g
d:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	W = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = W + 66186
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = W + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = W + 20997
	dD = m.G15
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	dF = m.Env.PyErr_Format(m, dE, W+99579, b+32)
	a = m.M
	goto f
R:
	G = z + 2
	goto d
S:
	G = z + 3
	goto d
i:
	cH = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[21])))
	ag = *(*int32)(unsafe.Add(a, uint32(b)+60))
	c = *(*int32)(unsafe.Add(a, uint32(b)+56))
	cI = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(cI)+72))
	if aD == 0 {
		goto T
	}
	cJ = m.T0[aD].(func(*base.Module, int32, int32) int32)(m, c, aC)
	a = m.M
	i = cJ
U:
	if i == 0 {
		goto t
	}
	aE = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aE {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = aE + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ag
	cL = m.G1
	cM = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = i
	d = m.Env.PyObject_VectorcallMethod(m, cM, b+64, int32(-2147483646), int32(0))
	a = m.M
	aF = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aF {
		goto l
	}
	ah = aF + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ah
	if ah != 0 {
		aH = ah
		goto W
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	aG = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aG {
		goto l
	}
	aH = aG
W:
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aI
	if aI != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
l:
	if d == 0 {
		goto t
	}
	aJ = 618
	aK = m.Env.PyObject_Size(m, ag)
	a = m.M
	if aK != -1 {
		goto X
	}
	e = 0
	f = aJ
a:
	cg = m.G1
	Fn2794(m, cg+66058, f, cg+779)
	a = m.M
	dC = *(*int32)(unsafe.Add(a, uint32(d)))
	T = dC
	E = e
	F = 0
u:
	if 1073741823 < T {
		x = E
		y = F
		goto m
	}
	ch = T + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ch
	if ch != 0 {
		x = E
		y = F
		goto m
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	x = E
	y = F
m:
	if x == 0 {
		o = b
		p = y
		goto e
	}
	ci = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ci {
		o = b
		p = y
		goto e
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cj
	if cj != 0 {
		o = b
		p = y
		goto e
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	o = b
	p = y
e:
	U = *(*int32)(unsafe.Add(a, uint32(o)+56))
	if U == 0 {
		goto n
	}
	ck = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < ck {
		goto n
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = cl
	if cl != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
n:
	V = *(*int32)(unsafe.Add(a, uint32(o)+60))
	if V == 0 {
		H = o
		I = p
		goto h
	}
	cm = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < cm {
		H = o
		I = p
		goto h
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = cn
	if cn != 0 {
		H = o
		I = p
		goto h
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
	H = o
	I = p
	goto h
v:
	ax = (2 - l2) & 3
	if ax == 0 {
		af = l2
		goto Y
	}
	ad = l2
	ae = b + 56 + l2<<2
	ay = ax
Z:
	cC = *(*int32)(unsafe.Add(a, uint32(ae)))
	if cC == 0 {
		G = ad
		goto d
	}
	az = ad + 1
	aA = ay + -1
	if aA != 0 {
		ad = az
		ae = ae + 4
		ay = aA
		goto Z
	}
	af = az
Y:
	if uint32(l2+1) < 3 {
		goto i
	}
	z = af
	A = b + 56 + af<<2
aa:
	cD = *(*int32)(unsafe.Add(a, uint32(A)))
	if cD == 0 {
		G = z
		goto d
	}
	cE = *(*int32)(unsafe.Add(a, uint32(A+4)))
	if cE != 0 {
		goto ab
	}
	G = z + 1
	goto d
O:
	cA = m.G1
	cB = Fn2901(m, l3, as, b+64, b+56, l2, J, cA+66186)
	a = m.M
	if cB < 0 {
		goto f
	}
	goto v
r:
	if l2 != 2 {
		goto Q
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l1)))
	av = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < av {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = av + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ab
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < aw {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = aw + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ac
	goto i
s:
	aa = *(*int32)(unsafe.Add(a, uint32(l1)))
	au = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < au {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = au + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aa
	cv = m.G1
	cw = Fn2901(m, l3, as, b+64, b+56, l2, J, cv+66186)
	a = m.M
	if cw < 0 {
		goto f
	}
	if 1 < uint32(l2) {
		goto i
	}
	goto v
P:
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	at = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < at {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = at + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = Z
	goto s
ab:
	cF = *(*int32)(unsafe.Add(a, uint32(A+8)))
	if cF == 0 {
		goto R
	}
	cG = *(*int32)(unsafe.Add(a, uint32(A+12)))
	if cG == 0 {
		goto S
	}
	aB = z + 4
	if aB != 2 {
		z = aB
		A = A + 16
		goto aa
	}
	goto i
T:
	cK = m.Env.PyObject_GetAttr(m, c, aC)
	a = m.M
	i = cK
	goto U
w:
	m.Env.X_Py_Dealloc(m, cd)
	a = m.M
	e = ce
	f = cf
	goto a
x:
	ca = *(*int32)(unsafe.Add(a, uint32(R)))
	if ca <= 1073741823 {
		goto ag
	}
	e = 0
	f = S
	goto a
b:
	aW = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aW {
		goto y
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aX
	if aX != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
y:
	cY = *(*int32)(unsafe.Add(a, uint32(c)+4))
	N = *(*int32)(unsafe.Add(a, uint32(cY)+72))
	if q == 0 {
		goto ah
	}
	cZ = m.G1
	aY = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[23])))
	if N == 0 {
		goto ai
	}
	c0 = m.T0[N].(func(*base.Module, int32, int32) int32)(m, c, aY)
	a = m.M
	g = c0
aj:
	if g != 0 {
		goto ak
	}
	e = 0
	f = 619
	goto a
o:
	q = base.B2i32(ao != 0)
	goto b
al:
	cW = *(*int32)(unsafe.Add(a, uint32(d)+12))
	cX = *(*int32)(unsafe.Add(a, uint32(h)+12))
	ao = cW - cX
	goto o
t:
	aV = m.G1
	Fn2794(m, aV+66058, 615, aV+779)
	a = m.M
	o = b
	p = 0
	goto e
X:
	aL = 0
	h = m.Env.PyLong_FromSsize_t(m, aK)
	a = m.M
	if h == aL {
		e = aL
		f = aJ
		goto a
	}
	cN = m.G5
	if h != cN {
		goto am
	}
	cO = m.G5
	if d != cO {
		goto z
	}
	q = 0
	goto b
A:
	if 0 <= an {
		q = an
		goto b
	}
	R = h
	S = 618
	goto x
z:
	cU = m.Env.PyObject_RichCompare(m, d, h, int32(3))
	a = m.M
	cV = Fn2917(m, cU)
	a = m.M
	an = cV
	goto A
am:
	if d == h {
		q = 0
		goto b
	}
	aM = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cP = m.G34
	if aM == cP {
		cQ = Fn2962(m, d, h)
		a = m.M
		an = cQ
		goto A
	}
	cR = m.G12
	if aM != cR {
		goto z
	}
	L = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ai = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if L != ai {
		goto an
	}
	C = int32(uint32(L) >> 3)
ao:
	aS = 0
	if C == aS {
		q = aS
		goto b
	}
	if C == 1 {
		goto al
	}
	aT = C<<2 + 8
	aj = C
	ak = d + aT
	al = h + aT
ap:
	cS = *(*int32)(unsafe.Add(a, uint32(ak)))
	cT = *(*int32)(unsafe.Add(a, uint32(al)))
	am = cS - cT
	if uint32(aj) < 2 {
		ao = am
		goto o
	}
	aU = -4
	if am == 0 {
		aj = aj + -1
		ak = ak + aU
		al = al + aU
		goto ap
	}
	ao = am
	goto o
an:
	aN = 3
	aO = L & aN
	if aO != ai&aN {
		q = 1
		goto b
	}
	aP = 1
	aQ = 3
	aR = int32(uint32(L) >> (uint(aQ) % 32))
	if base.B2i32(aR-int32(uint32(ai)>>(uint(aQ)%32)) != 0)&base.B2i32(aO != aP) != 0 {
		q = aP
		goto b
	}
	C = aR
	goto ao
j:
	b6 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < b6 {
		goto B
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = b7
	if b7 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
B:
	if u == 0 {
		e = v
		f = w
		goto a
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < b8 {
		e = v
		f = w
		goto a
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = b9
	if b9 == 0 {
		cd = u
		ce = v
		cf = w
		goto w
	}
	e = v
	f = w
	goto a
ah:
	c4 = m.G1
	be = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[24])))
	if N == 0 {
		goto aq
	}
	c5 = m.T0[N].(func(*base.Module, int32, int32) int32)(m, c, be)
	a = m.M
	r = c5
ar:
	if r != 0 {
		goto as
	}
	e = 0
	f = 623
	goto a
ai:
	c1 = m.Env.PyObject_GetAttr(m, c, aY)
	a = m.M
	g = c1
	goto aj
ak:
	aZ = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aZ {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = aZ + 1
at:
	a0 = 619
	a1 = 0
	a2 = m.Env.PyObject_Size(m, ag)
	a = m.M
	if a2 == -1 {
		u = g
		v = a1
		w = a0
		B = g
		goto j
	}
	D = m.Env.PyLong_FromSsize_t(m, a2)
	a = m.M
	if D == 0 {
		u = g
		v = a1
		w = a0
		B = g
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = d
	a3 = m.G1
	c2 = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c2
	c3 = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = g
	O = m.Env.PyObject_VectorcallMethod(m, c3, b+64, int32(-2147483644), int32(0))
	a = m.M
	a4 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a4 {
		goto C
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a5
	if a5 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
C:
	a6 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < a6 {
		goto D
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = a7
	if a7 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
D:
	a8 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a8 {
		goto E
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a9
	if a9 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
E:
	if O == 0 {
		e = 0
		f = 619
		goto a
	}
	ba = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ba {
		goto F
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bb
	if bb != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
F:
	bc = *(*int32)(unsafe.Add(a, uint32(d)))
	if !(bc <= 1073741823) {
		o = b
		p = d
		goto e
	}
	bd = bc + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = bd
	T = bd
	E = 0
	F = d
	goto u
aq:
	c6 = m.Env.PyObject_GetAttr(m, c, be)
	a = m.M
	r = c6
	goto ar
as:
	s = Fn2915(m, r, d, 1)
	a = m.M
	if s == 0 {
		R = r
		S = 623
		goto x
	}
	bf = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bf {
		goto G
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bg
	if bg != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
G:
	c7 = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[24])))
	c8 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bi = *(*int32)(unsafe.Add(a, uint32(c8)+76))
	if bi == 0 {
		goto au
	}
	c9 = m.T0[bi].(func(*base.Module, int32, int32, int32) int32)(m, c, bh, s)
	a = m.M
	bj = c9
av:
	bk = 0
	if bk <= bj {
		goto aw
	}
	u = 0
	v = bk
	w = 623
	B = s
	goto j
au:
	da = m.Env.PyObject_SetAttr(m, c, bh, s)
	a = m.M
	bj = da
	goto av
aw:
	bl = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bl {
		goto H
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bm
	if bm != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
H:
	db = m.G1
	bn = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[27])))
	dc = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bo = *(*int32)(unsafe.Add(a, uint32(dc)+72))
	if bo == 0 {
		goto ax
	}
	dd = m.T0[bo].(func(*base.Module, int32, int32) int32)(m, c, bn)
	a = m.M
	j = dd
ay:
	bp = 626
	if j != 0 {
		goto az
	}
	e = 0
	f = bp
	goto a
ax:
	de = m.Env.PyObject_GetAttr(m, c, bn)
	a = m.M
	j = de
	goto ay
az:
	bq = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bq {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = bq + 1
aA:
	br = m.G1
	df = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = df
	dg = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = j
	bs = 0
	k = m.Env.PyObject_VectorcallMethod(m, dg, b+64, int32(-2147483646), bs)
	a = m.M
	bt = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bt {
		goto p
	}
	ap = bt + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ap
	if ap != 0 {
		bv = ap
		goto aB
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	bu = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bu {
		goto p
	}
	bv = bu
aB:
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bw
	if bw != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
p:
	if k == 0 {
		e = bs
		f = bp
		goto a
	}
	dh = m.G1
	bx = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[30])))
	di = *(*int32)(unsafe.Add(a, uint32(c)+4))
	by = *(*int32)(unsafe.Add(a, uint32(di)+72))
	if by == 0 {
		goto aC
	}
	dj = m.T0[by].(func(*base.Module, int32, int32) int32)(m, c, bx)
	a = m.M
	l = dj
aD:
	bz = 627
	if l != 0 {
		goto aE
	}
	e = k
	f = bz
	goto a
aC:
	dk = m.Env.PyObject_GetAttr(m, c, bx)
	a = m.M
	l = dk
	goto aD
aE:
	dl = m.G9
	if l == dl {
		goto I
	}
	dm = m.G10
	if l == dm {
		goto I
	}
	dn = m.G5
	if l != dn {
		goto aF
	}
I:
	do = m.G9
	bC = base.B2i32(l == do)
aG:
	bD = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bD {
		goto J
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bE
	if bE != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
J:
	if bC == 0 {
		goto c
	}
	dp = m.G5
	if k == dp {
		goto c
	}
	dq = m.G1
	bF = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[24])))
	dr = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bG = *(*int32)(unsafe.Add(a, uint32(dr)+72))
	if bG == 0 {
		goto aH
	}
	ds = m.T0[bG].(func(*base.Module, int32, int32) int32)(m, c, bF)
	a = m.M
	t = ds
aI:
	if t != 0 {
		goto aJ
	}
	e = k
	f = bz
	goto a
K:
	u = b4
	v = k
	w = 627
	B = b5
	goto j
aF:
	bA = 0
	bB = m.Env.PyObject_IsTrue(m, l)
	a = m.M
	if bB < bA {
		b4 = bA
		b5 = l
		goto K
	}
	bC = bB
	goto aG
c:
	b2 = *(*int32)(unsafe.Add(a, uint32(d)))
	if b2 <= 1073741823 {
		goto aK
	}
	x = k
	y = d
	goto m
aH:
	dt = m.Env.PyObject_GetAttr(m, c, bF)
	a = m.M
	t = dt
	goto aI
aJ:
	bH = 0
	bI = Fn2963(m, t, k)
	a = m.M
	if bI < bH {
		b4 = bH
		b5 = t
		goto K
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bJ {
		goto L
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bK
	if bK != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
L:
	if bI == 0 {
		goto c
	}
	du = m.G1
	bL = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[23])))
	dv = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bM = *(*int32)(unsafe.Add(a, uint32(dv)+72))
	if bM == 0 {
		goto aL
	}
	dw = m.T0[bM].(func(*base.Module, int32, int32) int32)(m, c, bL)
	a = m.M
	n = dw
aM:
	bN = 628
	if n != 0 {
		goto aN
	}
	e = k
	f = bN
	goto a
aL:
	dx = m.Env.PyObject_GetAttr(m, c, bL)
	a = m.M
	n = dx
	goto aM
aN:
	bO = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bO {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = bO + 1
aO:
	bP = m.G1
	dy = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dy
	dz = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = n
	P = m.Env.PyObject_VectorcallMethod(m, dz, b+64, int32(-2147483646), int32(0))
	a = m.M
	bQ = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bQ {
		goto q
	}
	aq = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aq
	if aq != 0 {
		bS = aq
		goto aP
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	bR = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bR {
		goto q
	}
	bS = bR
aP:
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bT
	if bT != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
q:
	if P == 0 {
		e = k
		f = bN
		goto a
	}
	bU = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bU {
		goto M
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bV
	if bV != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
M:
	bW = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bW {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bW + 1
aQ:
	bX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bX
	dA = m.G1
	dB = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	Q = m.Env.PyObject_VectorcallMethod(m, dB, b+64, int32(-2147483647), bX)
	a = m.M
	bY = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bY {
		goto N
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bZ
	if bZ != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
N:
	if Q == 0 {
		e = k
		f = 629
		goto a
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < b0 {
		goto c
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = b1
	if b1 != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	goto c
aK:
	b3 = b2 + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = b3
	T = b3
	E = k
	F = d
	goto u
ag:
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = cb
	cc = 0
	if cb != 0 {
		e = cc
		f = S
		goto a
	}
	cd = R
	ce = cc
	cf = S
	goto w
}
func Fn3289(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var L, cH, b, aL, aM, aq, ar, aN, as, aO, at, aP, cI, cJ, aQ, N int32
	var aR, au, aS, cK, O, aT, av, cL, P, cM, cN, cO, Q, aU, aV, R int32
	var aW, aX, S, aY, aw, ax, ay, aZ, T, a0, az, cP, U, a1, c, n int32
	var cQ, d, cR, cS, cT, o, cU, a2, a3, a4, cV, cW, cX, V, a5, a6 int32
	var W, a7, a8, a9, ba, bb, bc, bd, be, cY, cZ, c0, c1, c2, X, c3 int32
	var c4, i, c5, c6, bf, Y, bg, bh, aA, bi, bj, aB, bk, aC, c7, c8 int32
	var g, bl, c9, aD, da, z, bm, bn, db, dc, dd, bo, f, aE, bp, bq int32
	var de, df, A, dg, dh, aF, aG, br, bs, bt, bu, bv, B, p, bw, q int32
	var bx, by, bz, bA, bB, bC, r, bD, bE, bF, bG, C, bH, bI, di, dj int32
	var Z, bJ, bK, bL, bM, bN, bO, dk, dl, bP, aa, bQ, dm, aH, dn, D int32
	var bR, bS, do, dp, dq, bT, h, dr, ds, aI, aJ, bU, bV, bW, bX, s int32
	var E, bY, bZ, t, b0, b1, b2, b3, F, b4, b5, b6, dt, du, ab, b7 int32
	var b8, b9, ca, cb, cc, G, cd, dv, dw, ac, ce, cf, cg, ch, ci, cj int32
	var aK, ck, cl, cm, cn, co, cp, cq, cr, ad, ae, af, dx, dy, dz, dA int32
	var dB, u, v, j, w, x, cs, ct, ag, ah, ai, aj, cu, cv, H, I int32
	var J, ak, al, am, cw, cx, k, l, cy, cz, e, cA, y, an, cB, cC int32
	var ao, cD, cE, ap, cF, cG, K int32
	var dC, dD int64
	_, _, _, _, _ = cO, cU, cX, c2, dB
	L = 0
	cH = m.G0
	b = cH - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = 0
	aL = m.G1
	dC = *(*int64)(unsafe.Add(a, uint32(aL)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = dC
	dD = *(*int64)(unsafe.Add(a, uint32(aL)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = dD
	aM = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == L {
		goto u
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aq < 0 {
		goto j
	}
	if aq == 0 {
		goto u
	}
	switch l2 {
	case 0:
		goto v
	case 1:
		goto w
	case 2:
		goto x
	case 3:
		goto aa
	default:
	}
ab:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 48604
	cU = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto ac
	}
	a2 = o + 4790
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = a2
	if l2 < 1 {
		goto ae
	}
	a3 = 3
af:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = a3
	if l2 < 1 {
		goto ag
	}
	a4 = o + 20997
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = a4
	cV = m.G15
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	cX = m.Env.PyErr_Format(m, cW, o+99579, b)
	a = m.M
d:
	V = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if V == 0 {
		goto k
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < a5 {
		goto k
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = a6
	if a6 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
k:
	W = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if W == 0 {
		goto l
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < a7 {
		goto l
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = a8
	if a8 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
l:
	a9 = m.G1
	Fn3208(m, a9+48529, 57, a9+2168)
	a = m.M
	K = 0
e:
	m.G0 = b + 128
	return K
m:
	an = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if an == 0 {
		goto n
	}
	cB = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < cB {
		goto n
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = cC
	if cC != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
n:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if ao == 0 {
		goto o
	}
	cD = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < cD {
		goto o
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = cE
	if cE != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
o:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if ap == 0 {
		K = y
		goto e
	}
	cF = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < cF {
		K = y
		goto e
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = cG
	if cG != 0 {
		K = y
		goto e
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
	K = y
	goto e
a:
	cA = m.G1
	Fn3208(m, cA+48529, e, cA+2168)
	a = m.M
	y = 0
	goto m
y:
	if bb == 0 {
		goto z
	}
	bc = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bd = *(*int32)(unsafe.Add(a, uint32(bc)+56))
	if bd == 0 {
		goto ai
	}
	be = *(*int32)(unsafe.Add(a, uint32(bd)+4))
	if be != 0 {
		goto aj
	}
ai:
	cY = *(*int32)(unsafe.Add(a, uint32(bc)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = cY
	cZ = m.G1
	c0 = m.G15
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	c2 = m.Env.PyErr_Format(m, c1, cZ+58385, b+32)
	a = m.M
	e = 60
	goto a
ak:
	ba = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if 0 <= ba {
		bb = ba
		goto y
	}
	e = 60
	goto a
f:
	cQ = m.G9
	d = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if cQ == d {
		goto A
	}
	cR = m.G10
	if d == cR {
		goto A
	}
	cS = m.G5
	if d != cS {
		goto ak
	}
A:
	cT = m.G9
	bb = base.B2i32(d == cT)
	goto y
u:
	switch l2 + -1 {
	case 0:
		aw = 0
		ax = L
		goto B
	case 1:
		aX = L
		goto C
	case 2:
		goto al
	default:
		goto ab
	}
j:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if Q == 0 {
		goto d
	}
	aU = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < aU {
		goto d
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = aV
	if aV != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	goto d
v:
	cI = m.G1
	cJ = Fn3264(m, l3, l1+l2<<2, b+96, b+112, l2, aq, cI+48604)
	a = m.M
	if cJ < 0 {
		goto j
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if aQ != 0 {
		au = aQ
		goto am
	}
	N = *(*int32)(unsafe.Add(a, uint32(aM)+8))
	aR = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < aR {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = aR + 1
an:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = N
	au = N
am:
	aS = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if aS != 0 {
		av = aS
		goto ao
	}
	cK = m.G1
	O = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[36])))
	aT = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < aT {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = aT + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = O
	av = O
ao:
	if l2 != 0 {
		c = au
		n = av
		goto f
	}
	cL = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if cL != 0 {
		c = au
		n = av
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+80))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 1
	P = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = P + 48604
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = P + 5543
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = P + 100125
	cM = m.G15
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	cO = m.Env.PyErr_Format(m, cN, P+99579, b+64)
	a = m.M
	goto j
w:
	at = *(*int32)(unsafe.Add(a, uint32(l1)))
	aP = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < aP {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = aP + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = at
	goto v
x:
	as = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aO = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < aO {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = aO + 1
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = as
	goto w
aa:
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aN = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < aN {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = aN + 1
as:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ar
	goto x
B:
	ay = *(*int32)(unsafe.Add(a, uint32(l1)))
	aZ = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < aZ {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = aZ + 1
at:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ay
	if aw != 0 {
		az = aw
		goto au
	}
	T = *(*int32)(unsafe.Add(a, uint32(aM)+8))
	a0 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < a0 {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = a0 + 1
av:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = T
	az = T
au:
	if ax != 0 {
		c = az
		n = ax
		goto f
	}
	cP = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[36])))
	a1 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < a1 {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = a1 + 1
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = U
	c = az
	n = U
	goto f
C:
	S = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aY = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < aY {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = aY + 1
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = S
	aw = S
	ax = aX
	goto B
al:
	R = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aW = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < aW {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = aW + 1
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = R
	aX = R
	goto C
ac:
	a2 = o + 5543
	goto ad
ae:
	a3 = 1
	goto af
ag:
	a4 = o + 100125
	goto ah
g:
	if k == 0 {
		e = l
		goto a
	}
	cy = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cy {
		e = l
		goto a
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cz
	if cz != 0 {
		e = l
		goto a
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	e = l
	goto a
D:
	cw = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < cw {
		k = al
		l = am
		goto g
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = cx
	if cx != 0 {
		k = al
		l = am
		goto g
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
	k = al
	l = am
	goto g
h:
	if H == 0 {
		k = I
		l = J
		goto g
	}
	ak = H
	al = I
	am = J
	goto D
E:
	cu = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < cu {
		H = ag
		I = ah
		J = ai
		goto h
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = cv
	if cv != 0 {
		H = ag
		I = ah
		J = ai
		goto h
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
	H = ag
	I = ah
	J = ai
	goto h
c:
	cs = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cs {
		goto F
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ct
	if ct != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
F:
	if x == 0 {
		H = u
		I = v
		J = w
		goto h
	}
	ag = u
	ah = v
	ai = w
	aj = x
	goto E
i:
	dx = *(*int32)(unsafe.Add(a, uint32(af)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = dx
	dy = m.G1
	dz = m.G15
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	dB = m.Env.PyErr_Format(m, dA, dy+58385, b+48)
	a = m.M
	u = 0
	v = ad
	j = c
	w = 61
	x = ae
	goto c
G:
	cr = 0
	u = cr
	v = cr
	j = c
	w = aC
	x = cq
	goto c
p:
	cq = g
	goto G
H:
	u = 0
	v = co
	j = c
	w = aC
	x = cp
	goto c
q:
	ak = c
	al = 0
	am = 63
	goto D
az:
	if 1073741823 < Y {
		e = X
		goto a
	}
	cn = Y + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cn
	if cn != 0 {
		e = X
		goto a
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	e = X
	goto a
b:
	ck = m.G5
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < cl {
		y = ck
		goto m
	}
	cm = m.G5
	*(*int32)(unsafe.Add(a, uint32(cm))) = cl + 1
	y = cm
	goto m
r:
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
	goto b
z:
	dk = m.G1
	dl = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[37])))
	bP = Fn3266(m, d, dl)
	a = m.M
	if 0 <= bP {
		goto aA
	}
	e = 62
	goto a
aj:
	X = 60
	c3 = m.G1
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[39])))
	i = m.T0[be].(func(*base.Module, int32, int32) int32)(m, d, c4)
	a = m.M
	if i == 0 {
		e = X
		goto a
	}
	c5 = m.G1
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[40])))
	bf = m.Env.PySequence_Contains(m, c6, i)
	a = m.M
	Y = *(*int32)(unsafe.Add(a, uint32(i)))
	if bf < 0 {
		goto az
	}
	if 1073741823 < Y {
		goto I
	}
	bg = Y + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bg
	if bg != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
I:
	if bf != 1 {
		goto z
	}
	bh = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bh {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bh + 1
aB:
	aA = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bi = *(*int32)(unsafe.Add(a, uint32(aA)+56))
	if bi == 0 {
		bj = 0
		ad = bj
		ae = bj
		af = aA
		goto i
	}
	aB = 0
	bk = *(*int32)(unsafe.Add(a, uint32(bi)+4))
	if bk == aB {
		ad = aB
		ae = aB
		af = aA
		goto i
	}
	aC = 61
	c7 = m.G1
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[41])))
	g = m.T0[bk].(func(*base.Module, int32, int32) int32)(m, d, c8)
	a = m.M
	if g == 0 {
		cq = 0
		goto G
	}
	bl = m.G1
	c9 = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[42])))
	aD = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[43])))
	da = *(*int32)(unsafe.Add(a, uint32(aD)+12))
	z = m.Env.X_PyDict_GetItem_KnownHash(m, c9, aD, da)
	a = m.M
	if z == 0 {
		goto aC
	}
	bm = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bm {
		f = z
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = bm + 1
	f = z
J:
	aE = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bp = *(*int32)(unsafe.Add(a, uint32(aE)+56))
	if bp == 0 {
		ad = f
		ae = g
		af = aE
		goto i
	}
	bq = *(*int32)(unsafe.Add(a, uint32(bp)+4))
	if bq == 0 {
		ad = f
		ae = g
		af = aE
		goto i
	}
	de = m.G1
	df = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[39])))
	A = m.T0[bq].(func(*base.Module, int32, int32) int32)(m, d, df)
	a = m.M
	if A == 0 {
		co = f
		cp = g
		goto H
	}
	dg = *(*int32)(unsafe.Add(a, uint32(f)+4))
	dh = m.G23
	if dg == dh {
		goto aD
	}
	bv = b + 100
	B = f
	p = 0
	bw = -2147483647
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = p
	q = Fn3214(m, B, bv, bw)
	a = m.M
	if p == 0 {
		goto s
	}
	bx = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bx {
		goto s
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = by
	if by != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
s:
	bz = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bz {
		goto K
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bA
	if bA != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
K:
	bB = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bB {
		goto L
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bC
	if bC != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
L:
	if q == 0 {
		goto p
	}
	r = Fn3290(m, g, q)
	a = m.M
	if r != 0 {
		goto aF
	}
	u = q
	v = 0
	j = c
	w = aC
	x = g
	goto c
aC:
	bn = m.Env.PyErr_Occurred(m)
	a = m.M
	if bn == 0 {
		goto aG
	}
	db = m.G18
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	dd = m.Env.PyErr_GivenExceptionMatches(m, bn, dc)
	a = m.M
	if dd == 0 {
		goto p
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aG:
	bo = Fn3222(m, aD)
	a = m.M
	if bo == 0 {
		goto p
	}
	f = bo
	goto J
aD:
	aF = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aG = *(*int32)(unsafe.Add(a, uint32(f)+12))
	br = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < br {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = br + 1
aH:
	bs = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < bs {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = bs + 1
aI:
	bt = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bt {
		goto M
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bu
	if bu != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
M:
	bv = b + 96
	B = aF
	p = aG
	bw = 2
	goto aE
aF:
	bD = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bD {
		goto N
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bE
	if bE != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
N:
	bF = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bF {
		goto O
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bG
	if bG != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
O:
	C = Fn3290(m, r, n)
	a = m.M
	if C == 0 {
		co = r
		cp = 0
		goto H
	}
	bH = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bH {
		goto P
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bI
	if bI != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
P:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = C
	di = m.G1
	dj = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = c
	Z = m.Env.PyObject_VectorcallMethod(m, dj, b+96, int32(-2147483646), int32(0))
	a = m.M
	bJ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bJ {
		goto Q
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bK
	if bK != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
Q:
	bL = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bL {
		goto R
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bM
	if bM != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
R:
	if Z == 0 {
		e = 61
		goto a
	}
	bN = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < bN {
		goto b
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = bO
	if bO == 0 {
		aK = Z
		goto r
	}
	goto b
aA:
	aa = *(*int32)(unsafe.Add(a, uint32(c)))
	if bP == 0 {
		goto aJ
	}
	if 1073741823 < aa {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aa + 1
aK:
	bQ = m.G1
	dm = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[42])))
	aH = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[43])))
	dn = *(*int32)(unsafe.Add(a, uint32(aH)+12))
	D = m.Env.X_PyDict_GetItem_KnownHash(m, dm, aH, dn)
	a = m.M
	if D == 0 {
		goto aL
	}
	bR = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bR {
		h = D
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = bR + 1
	h = D
S:
	dr = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ds = m.G23
	if dr == ds {
		goto aM
	}
	s = 0
	E = h
	bY = b + 100
	bZ = -2147483647
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = s
	t = Fn3214(m, E, bY, bZ)
	a = m.M
	if s == 0 {
		goto t
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < b0 {
		goto t
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = b1
	if b1 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
t:
	b2 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < b2 {
		goto T
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = b3
	if b3 != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
T:
	if t == 0 {
		goto q
	}
	F = Fn3290(m, t, n)
	a = m.M
	if F != 0 {
		goto aO
	}
	b4 = 0
	u = c
	v = b4
	j = t
	w = 63
	x = b4
	goto c
aJ:
	if 1073741823 < aa {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aa + 1
aP:
	G = Fn3290(m, d, n)
	a = m.M
	if G != 0 {
		goto aQ
	}
	cd = 0
	ag = cd
	ah = cd
	ai = 65
	aj = c
	goto E
aL:
	bS = m.Env.PyErr_Occurred(m)
	a = m.M
	if bS == 0 {
		goto aR
	}
	do = m.G18
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	dq = m.Env.PyErr_GivenExceptionMatches(m, bS, dp)
	a = m.M
	if dq == 0 {
		goto q
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aR:
	bT = Fn3222(m, aH)
	a = m.M
	if bT == 0 {
		goto q
	}
	h = bT
	goto S
aM:
	aI = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aJ = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bU = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < bU {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = bU + 1
aS:
	bV = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < bV {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = bV + 1
aT:
	bW = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bW {
		goto U
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bX
	if bX != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
U:
	s = aJ
	E = aI
	bY = b + 96
	bZ = 2
	goto aN
aO:
	b5 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < b5 {
		goto V
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = b6
	if b6 != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
V:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = F
	dt = m.G1
	du = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = c
	ab = m.Env.PyObject_VectorcallMethod(m, du, b+96, int32(-2147483646), int32(0))
	a = m.M
	b7 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < b7 {
		goto W
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = b8
	if b8 != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
W:
	b9 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < b9 {
		goto X
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = ca
	if ca != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
X:
	if ab == 0 {
		e = 63
		goto a
	}
	cb = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cb {
		goto b
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = cc
	if cc == 0 {
		aK = ab
		goto r
	}
	goto b
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = G
	dv = m.G1
	dw = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = c
	ac = m.Env.PyObject_VectorcallMethod(m, dw, b+96, int32(-2147483646), int32(0))
	a = m.M
	ce = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ce {
		goto Y
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cf
	if cf != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
Y:
	cg = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < cg {
		goto Z
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = ch
	if ch != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
Z:
	if ac == 0 {
		e = 65
		goto a
	}
	ci = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < ci {
		goto b
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = cj
	if cj != 0 {
		goto b
	}
	aK = ac
	goto r
}
func Fn3291(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var L, cv, b, az, ac, ad, aA, ae, aB, af, aC, cw, cx, aD, cy, aE int32
	var cz, aF, ag, aG, cA, aH, cB, aI, ah, cC, N, cD, cE, cF, O, aJ int32
	var aK, P, aL, aM, Q, aN, ai, aj, ak, aO, cG, aP, cH, aQ, al, cI int32
	var aR, cJ, aS, w, x, aT, aU, cK, am, cL, y, aV, cM, q, cN, aW int32
	var aX, aY, cO, cP, cQ, R, aZ, a0, S, a1, a2, a3, a4, a5, cR, cS int32
	var cT, an, cU, ao, z, a6, cV, cW, a7, cX, ap, cY, A, a8, a9, cZ int32
	var c0, c1, ba, g, c2, c3, aq, ar, bb, bc, bd, be, bf, i, e, bg int32
	var c4, n, bh, bi, bj, bk, bl, bm, bn, bo, bp, bq, br, bs, bt, bu int32
	var c5, c6, j, T, bv, c7, c8, c, B, bw, bx, by, c9, da, C, D int32
	var bz, bA, as, at, bB, bC, o, k, U, V, r, bD, bE, bF, bG, bH int32
	var db, dc, E, F, bI, bJ, au, av, bK, bL, W, l, p, X, bM, d int32
	var bN, bO, bP, bQ, bR, dd, aw, de, G, bS, bT, df, dg, dh, bU, bV int32
	var bW, bX, bY, bZ, s, b0, h, di, dj, ax, ay, b1, b2, b3, b4, H int32
	var t, b5, b6, Y, b7, b8, b9, ca, cb, cc, cd, ce, dk, dl, cf, cg int32
	var ch, u, v, ci, I, J, cj, ck, cl, cm, cn, co, f, Z, cp, cq int32
	var aa, cr, cs, ab, ct, cu, K int32
	var dm, dn int64
	_, _, _ = cF, cN, cQ
	L = 0
	cv = m.G0
	b = cv - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	az = m.G1
	dm = *(*int64)(unsafe.Add(a, uint32(az)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = dm
	dn = *(*int64)(unsafe.Add(a, uint32(az)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = dn
	if l3 == L {
		goto y
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ac < 0 {
		goto h
	}
	if ac == 0 {
		goto y
	}
	switch l2 {
	case 0:
		goto z
	case 1:
		goto A
	case 2:
		goto B
	case 3:
		goto X
	default:
	}
Y:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = q + 44191
	cN = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto Z
	}
	aW = q + 4790
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aW
	if l2 < 1 {
		goto ab
	}
	aX = 3
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aX
	if l2 < 1 {
		goto ad
	}
	aY = q + 20997
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aY
	cO = m.G15
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	cQ = m.Env.PyErr_Format(m, cP, q+99579, b)
	a = m.M
d:
	R = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if R == 0 {
		goto i
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < aZ {
		goto i
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = a0
	if a0 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
i:
	S = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if S == 0 {
		goto j
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < a1 {
		goto j
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = a2
	if a2 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
j:
	a3 = m.G1
	Fn3208(m, a3+44184, 101, a3+2168)
	a = m.M
	K = 0
e:
	m.G0 = b + 112
	return K
a:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if Z == 0 {
		goto k
	}
	cp = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cp {
		goto k
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = cq
	if cq != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
k:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if aa == 0 {
		goto l
	}
	cr = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cr {
		goto l
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = cs
	if cs != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
l:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ab == 0 {
		K = f
		goto e
	}
	ct = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < ct {
		K = f
		goto e
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = cu
	if cu != 0 {
		K = f
		goto e
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
	K = f
	goto e
C:
	cj = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cj {
		goto D
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ck
	if ck != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
D:
	if r == 0 {
		goto m
	}
	cl = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cl {
		goto m
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cm
	if cm != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
m:
	if J == 0 {
		f = I
		goto a
	}
	cn = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < cn {
		f = I
		goto a
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = co
	if co != 0 {
		f = I
		goto a
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	f = I
	goto a
b:
	ci = m.G1
	Fn3208(m, ci+44184, v, ci+2168)
	a = m.M
	I = 0
	J = u
	goto C
n:
	di = *(*int32)(unsafe.Add(a, uint32(h)+4))
	dj = m.G23
	if di == dj {
		goto af
	}
	H = h
	t = 0
	b5 = b + 80 | 4
	b6 = -2147483644
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = t
	Y = Fn3214(m, H, b5, b6)
	a = m.M
	if t == 0 {
		goto o
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < b7 {
		goto o
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = b8
	if b8 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
o:
	b9 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < b9 {
		goto E
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = ca
	if ca != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
E:
	if Y != 0 {
		goto ah
	}
	u = d
	v = 107
	goto b
c:
	b0 = m.G1
	Fn3208(m, b0+44184, s, b0+2168)
	a = m.M
	f = 0
	goto a
F:
	m.Env.X_Py_Dealloc(m, bY)
	a = m.M
	s = bZ
	goto c
ai:
	c7 = m.G1
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[47])))
	c = Fn3206(m, j, c8)
	a = m.M
	if c == 0 {
		goto aj
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < B {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = B + 1
	if B == 1073741823 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = B
	if B != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
p:
	bw = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bw {
		goto G
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bx
	if bx != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
G:
	by = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < by {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = by + 1
ak:
	c9 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	da = m.G23
	if c9 == da {
		goto al
	}
	o = c
	k = 0
	U = b + 84
	V = -2147483647
q:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aU
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = k
	r = Fn3214(m, o, U, V)
	a = m.M
	if k == 0 {
		goto r
	}
	bD = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bD {
		goto r
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bE
	if bE != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
r:
	bF = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bF {
		goto H
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bG
	if bG != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
H:
	if r != 0 {
		goto am
	}
	u = 0
	v = 105
	goto b
f:
	bv = m.G1
	Fn3208(m, bv+44184, T, bv+2168)
	a = m.M
	f = 0
	goto a
s:
	bu = m.G1
	c5 = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c5
	c6 = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[48])))
	j = Fn3205(m, c6, b+80, 1)
	a = m.M
	if j != 0 {
		goto ai
	}
	T = 104
	goto f
I:
	T = 102
	goto f
t:
	a7 = m.G1
	cX = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[42])))
	ap = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[46])))
	cY = *(*int32)(unsafe.Add(a, uint32(ap)+12))
	A = m.Env.X_PyDict_GetItem_KnownHash(m, cX, ap, cY)
	a = m.M
	if A == 0 {
		goto an
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < a8 {
		g = A
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = a8 + 1
	g = A
J:
	c2 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	c3 = m.G23
	if c2 == c3 {
		goto ao
	}
	bf = b + 80 | 4
	i = g
	e = 0
	bg = -2147483647
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aU
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = e
	c4 = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[51])))
	if n == 0 {
		goto aq
	}
	bh = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bh {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = bh + 1
ar:
	bi = m.Env.PyObject_Vectorcall(m, i, bf, bg, n)
	a = m.M
	if e == 0 {
		goto u
	}
	bj = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bj {
		goto u
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bk
	if bk != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
u:
	bl = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bl {
		goto K
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bm
	if bm != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
K:
	bn = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bn {
		goto L
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bo
	if bo != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
L:
	if bi != 0 {
		f = bi
		goto a
	}
	s = 103
	goto c
M:
	if 1073741823 < ao {
		goto N
	}
	a6 = ao + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = a6
	if a6 != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	cV = m.G5
	if z == cV {
		goto s
	}
	goto t
as:
	a5 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a5 == 0 {
		goto at
	}
	cR = m.G18
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	cT = m.Env.PyErr_GivenExceptionMatches(m, a5, cS)
	a = m.M
	if cT == 0 {
		goto I
	}
	m.Env.PyErr_Clear(m)
	a = m.M
at:
	an = Fn3222(m, am)
	a = m.M
	if an == 0 {
		goto I
	}
	cU = *(*int32)(unsafe.Add(a, uint32(an)))
	ao = cU
	z = an
	goto M
au:
	a4 = aV + 1
	*(*int32)(unsafe.Add(a, uint32(y))) = a4
	ao = a4
	z = y
	goto M
g:
	aT = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(b)+64))
	cK = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[42])))
	am = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[46])))
	cL = *(*int32)(unsafe.Add(a, uint32(am)+12))
	y = m.Env.X_PyDict_GetItem_KnownHash(m, cK, am, cL)
	a = m.M
	if y == 0 {
		goto as
	}
	aV = *(*int32)(unsafe.Add(a, uint32(y)))
	if aV < 1073741824 {
		goto au
	}
	cM = m.G5
	if y != cM {
		goto t
	}
	goto s
y:
	switch l2 + -1 {
	case 0:
		ai = 0
		aj = L
		goto O
	case 1:
		aM = L
		goto P
	case 2:
		goto av
	default:
		goto Y
	}
h:
	O = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if O == 0 {
		goto d
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < aJ {
		goto d
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = aK
	if aK != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	goto d
z:
	cw = m.G1
	cx = Fn3264(m, l3, l1+l2<<2, b+80, b+64, l2, ac, cw+44191)
	a = m.M
	if cx < 0 {
		goto h
	}
	aD = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if aD != 0 {
		ag = aD
		goto aw
	}
	cy = m.G10
	aE = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < aE {
		goto ax
	}
	cz = m.G10
	*(*int32)(unsafe.Add(a, uint32(cz))) = aE + 1
ax:
	aF = m.G10
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aF
	ag = aF
aw:
	aG = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aG != 0 {
		ah = aG
		goto ay
	}
	cA = m.G10
	aH = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < aH {
		goto az
	}
	cB = m.G10
	*(*int32)(unsafe.Add(a, uint32(cB))) = aH + 1
az:
	aI = m.G10
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aI
	ah = aI
ay:
	if l2 != 0 {
		w = ag
		x = ah
		goto g
	}
	cC = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if cC != 0 {
		w = ag
		x = ah
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	N = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = N + 44191
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = N + 5543
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = N + 100125
	cD = m.G15
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	cF = m.Env.PyErr_Format(m, cE, N+99579, b+32)
	a = m.M
	goto h
A:
	af = *(*int32)(unsafe.Add(a, uint32(l1)))
	aC = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < aC {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = aC + 1
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = af
	goto z
B:
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aB = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < aB {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = aB + 1
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ae
	goto A
X:
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aA = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < aA {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = aA + 1
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ad
	goto B
O:
	ak = *(*int32)(unsafe.Add(a, uint32(l1)))
	aO = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < aO {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = aO + 1
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ak
	if ai != 0 {
		al = ai
		goto aE
	}
	cG = m.G10
	aP = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741823 < aP {
		goto aF
	}
	cH = m.G10
	*(*int32)(unsafe.Add(a, uint32(cH))) = aP + 1
aF:
	aQ = m.G10
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aQ
	al = aQ
aE:
	if aj != 0 {
		w = al
		x = aj
		goto g
	}
	cI = m.G10
	aR = *(*int32)(unsafe.Add(a, uint32(cI)))
	if 1073741823 < aR {
		goto aG
	}
	cJ = m.G10
	*(*int32)(unsafe.Add(a, uint32(cJ))) = aR + 1
aG:
	aS = m.G10
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aS
	w = al
	x = aS
	goto g
P:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aN = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < aN {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = aN + 1
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Q
	ai = Q
	aj = aM
	goto O
av:
	P = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aL = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < aL {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = aL + 1
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = P
	aM = P
	goto P
Z:
	aW = q + 5543
	goto aa
ab:
	aX = 1
	goto ac
ad:
	aY = q + 100125
	goto ae
N:
	cW = m.G5
	if z == cW {
		goto s
	}
	goto t
an:
	a9 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a9 == 0 {
		goto Q
	}
	cZ = m.G18
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	c1 = m.Env.PyErr_GivenExceptionMatches(m, a9, c0)
	a = m.M
	if c1 != 0 {
		goto aJ
	}
	T = 103
	goto f
Q:
	ba = Fn3222(m, ap)
	a = m.M
	if ba != 0 {
		g = ba
		goto J
	}
	T = 103
	goto f
aJ:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto Q
ao:
	aq = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ar = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bb = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < bb {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = bb + 1
aK:
	bc = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < bc {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = bc + 1
aL:
	bd = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bd {
		goto R
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = be
	if be != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
R:
	bf = b + 80
	i = aq
	e = ar
	bg = 2
	goto ap
aq:
	if e == 0 {
		goto v
	}
	bp = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bp {
		goto v
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bq
	if bq != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
v:
	br = *(*int32)(unsafe.Add(a, uint32(i)))
	if !(br <= 1073741823) {
		s = 103
		goto c
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bs
	bt = 103
	if bs != 0 {
		s = bt
		goto c
	}
	bY = i
	bZ = bt
	goto F
aj:
	bV = *(*int32)(unsafe.Add(a, uint32(j)))
	if bV <= 1073741823 {
		goto aM
	}
	s = 104
	goto c
al:
	C = *(*int32)(unsafe.Add(a, uint32(c)+8))
	D = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bz = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bz {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = bz + 1
aN:
	bA = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bA {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = bA + 1
aO:
	as = 2
	at = b + 80
	bB = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bB {
		o = C
		k = D
		U = at
		V = as
		goto q
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bC
	if bC != 0 {
		o = C
		k = D
		U = at
		V = as
		goto q
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	o = C
	k = D
	U = at
	V = as
	goto q
am:
	bH = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bH {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bH + 1
aP:
	db = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dc = m.G23
	if db == dc {
		goto aQ
	}
	W = b + 84
	l = 0
	p = c
	X = -2147483648
w:
	bM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bM
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = l
	d = Fn3214(m, p, W, X)
	a = m.M
	if l == bM {
		goto x
	}
	bN = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bN {
		goto x
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bO
	if bO != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
x:
	bP = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bP {
		goto S
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bQ
	if bQ != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
S:
	if d != 0 {
		goto aR
	}
	u = 0
	v = 106
	goto b
aQ:
	E = *(*int32)(unsafe.Add(a, uint32(c)+8))
	F = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bI = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bI {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = bI + 1
aS:
	bJ = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bJ {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = bJ + 1
aT:
	au = 1
	av = b + 80
	bK = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bK {
		W = av
		l = F
		p = E
		X = au
		goto w
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bL
	if bL != 0 {
		W = av
		l = F
		p = E
		X = au
		goto w
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	W = av
	l = F
	p = E
	X = au
	goto w
aR:
	bR = m.G1
	dd = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[42])))
	aw = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[49])))
	de = *(*int32)(unsafe.Add(a, uint32(aw)+12))
	G = m.Env.X_PyDict_GetItem_KnownHash(m, dd, aw, de)
	a = m.M
	if G == 0 {
		goto aU
	}
	bS = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bS {
		h = G
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = bS + 1
	h = G
	goto n
aU:
	bT = m.Env.PyErr_Occurred(m)
	a = m.M
	if bT == 0 {
		goto T
	}
	df = m.G18
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	dh = m.Env.PyErr_GivenExceptionMatches(m, bT, dg)
	a = m.M
	if dh != 0 {
		goto aV
	}
	u = d
	v = 107
	goto b
T:
	bU = Fn3222(m, aw)
	a = m.M
	if bU != 0 {
		h = bU
		goto n
	}
	u = d
	v = 107
	goto b
aV:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto T
aM:
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bW
	bX = 104
	if bW != 0 {
		s = bX
		goto c
	}
	bY = j
	bZ = bX
	goto F
af:
	ax = *(*int32)(unsafe.Add(a, uint32(h)+8))
	ay = *(*int32)(unsafe.Add(a, uint32(h)+12))
	b1 = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < b1 {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = b1 + 1
aW:
	b2 = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < b2 {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = b2 + 1
aX:
	b3 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < b3 {
		goto U
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = b4
	if b4 != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
U:
	H = ax
	t = ay
	b5 = b + 80
	b6 = 5
	goto ag
ah:
	cb = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cb {
		goto V
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = cc
	if cc != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
V:
	cd = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cd {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = cd + 1
aY:
	ce = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ce
	dk = m.G1
	dl = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[50])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = d
	cf = m.Env.PyObject_VectorcallMethod(m, dl, b+80, int32(-2147483647), ce)
	a = m.M
	cg = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cg {
		goto W
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ch
	if ch != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
W:
	if cf != 0 {
		I = cf
		J = d
		goto C
	}
	u = d
	v = 108
	goto b
}
func Fn3473(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var av, co, b, aw, K, ax, aa, ay, ab, az, ac, aA, cp, aB, cq, ad int32
	var aC, ae, aD, af, aE, L, cr, cs, ct, cu, aF, cv, aG, aH, ag, ah int32
	var cw, ai, aj, s, t, cx, cy, cz, cA, aI, o, p, aJ, aK, j, aL int32
	var cB, ak, cC, B, aM, aN, cD, cE, cF, aO, k, cG, cH, al, am, aP int32
	var aQ, aR, aS, C, aT, u, aU, c, aV, aW, aX, aY, aZ, a0, a1, cI int32
	var an, cJ, D, a2, a3, cK, cL, cM, a4, l, cN, cO, ao, ap, a5, a6 int32
	var a7, a8, a9, E, v, ba, d, bb, bc, bd, be, bf, bg, bh, aq, cP int32
	var bi, cQ, cR, cS, cT, cU, cV, cW, cX, cY, cZ, c0, N, bj, h, bk int32
	var c1, c2, w, ar, bl, bm, bn, c3, c4, c5, c6, c7, c8, c9, da, bo int32
	var bp, db, x, y, bq, br, dc, dd, q, bs, bt, bu, bv, bw, bx, O int32
	var P, by, bz, bA, bB, bC, bD, bE, bF, i, as, de, bG, df, dg, dh int32
	var di, dj, dk, dl, dm, dn, do, dp, Q, bH, n, at, dq, dr, ds, bI int32
	var dt, du, bJ, bK, bL, bM, bN, F, G, bO, bP, bQ, bR, bS, bT, bU int32
	var bV, bW, bX, dv, dw, H, bY, bZ, b0, au, b1, b2, b3, R, S, e int32
	var f, g, b4, z, r, A, b5, b6, b7, b8, T, b9, ca, U, cb, cc int32
	var V, cd, ce, I, W, dx, dy, dz, X, cf, cg, Y, ch, ci, Z, cj int32
	var ck, cl, J int32
	var dA, dB, dC, dD, cm, cn int64
	var dE float64
	_, _ = ct, dz
	av = 0
	co = m.G0
	b = co - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	aw = m.G1
	dA = *(*int64)(unsafe.Add(a, uint32(aw)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = dA
	dB = *(*int64)(unsafe.Add(a, uint32(aw)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = dB
	if l3 == av {
		goto s
	}
	K = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if K < 0 {
		goto d
	}
	if K == 0 {
		goto s
	}
	ax = l1 + l2<<2
	switch l2 {
	case 0:
		goto S
	case 1:
		goto t
	case 2:
		goto u
	case 3:
		goto T
	default:
	}
U:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	L = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = L + 6874
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = L + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = L + 20997
	cr = m.G15
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	ct = m.Env.PyErr_Format(m, cs, L+99579, b)
	a = m.M
e:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if Y == 0 {
		goto j
	}
	ch = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < ch {
		goto j
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = ci
	if ci != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
j:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if Z == 0 {
		goto k
	}
	cj = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cj {
		goto k
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = ck
	if ck != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
k:
	cl = m.G1
	Fn3334(m, cl+6860, 335, cl+2103)
	a = m.M
	J = 0
f:
	m.G0 = b + 112
	return J
d:
	X = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if X == 0 {
		goto e
	}
	cf = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cf {
		goto e
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = cg
	if cg != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
	goto e
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	W = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = W + 6874
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = W + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = W + 20997
	dx = m.G15
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	dz = m.Env.PyErr_Format(m, dy, W+99579, b+32)
	a = m.M
	goto d
V:
	I = t + 2
	goto b
W:
	I = t + 3
	goto b
X:
	I = l2 + ah
	goto b
g:
	o = *(*int32)(unsafe.Add(a, uint32(b)+64))
	p = *(*int32)(unsafe.Add(a, uint32(b)+60))
	aJ = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aJ {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = aJ + 1
Y:
	aK = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aK {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = aK + 1
Z:
	j = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aL = m.G1
	cB = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[54])))
	ak = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[55])))
	cC = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	B = m.Env.X_PyDict_GetItem_KnownHash(m, cB, ak, cC)
	a = m.M
	if B == 0 {
		goto aa
	}
	aM = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aM {
		k = B
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = aM + 1
	k = B
v:
	cG = *(*int32)(unsafe.Add(a, uint32(k)+4))
	cH = m.G23
	if cG == cH {
		goto ab
	}
	C = k
	aT = b + 84
	u = 0
	aU = -2147483647
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = u
	c = Fn3320(m, C, aT, aU)
	a = m.M
	if u == 0 {
		goto l
	}
	aV = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aV {
		goto l
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aW
	if aW != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
l:
	aX = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aX {
		goto w
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aY
	if aY != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
w:
	if c == 0 {
		goto m
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aZ {
		goto x
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = a0
	if a0 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
x:
	a1 = m.G1
	cI = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[54])))
	an = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[55])))
	cJ = *(*int32)(unsafe.Add(a, uint32(an)+12))
	D = m.Env.X_PyDict_GetItem_KnownHash(m, cI, an, cJ)
	a = m.M
	if D == 0 {
		goto ad
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < a2 {
		l = D
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = a2 + 1
	l = D
y:
	cN = *(*int32)(unsafe.Add(a, uint32(l)+4))
	cO = m.G23
	if cN == cO {
		goto ae
	}
	a9 = b + 84
	E = l
	v = 0
	ba = -2147483647
af:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = v
	d = Fn3320(m, E, a9, ba)
	a = m.M
	if v == 0 {
		goto n
	}
	bb = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bb {
		goto n
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bc
	if bc != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
n:
	bd = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bd {
		goto z
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = be
	if be != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
z:
	if d == 0 {
		goto o
	}
	bf = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bf {
		goto A
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bg
	if bg != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
A:
	bh = Fn3474(m, d, c)
	a = m.M
	if 0 <= bh {
		goto ag
	}
	e = d
	f = c
	g = 340
a:
	b4 = m.G1
	Fn3334(m, b4+6860, g, b4+2103)
	a = m.M
	z = e
	r = 0
	A = f
p:
	b5 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < b5 {
		goto B
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = b6
	if b6 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
B:
	b7 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < b7 {
		goto C
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = b8
	if b8 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
C:
	T = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if T == 0 {
		goto q
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < b9 {
		goto q
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = ca
	if ca != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
q:
	U = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if U == 0 {
		goto r
	}
	cb = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < cb {
		goto r
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = cc
	if cc != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
r:
	V = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if V == 0 {
		J = r
		goto f
	}
	cd = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < cd {
		J = r
		goto f
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = ce
	if ce != 0 {
		J = r
		goto f
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
	J = r
	goto f
D:
	aG = 3
	aH = l2 & aG
	if aH == aG {
		aj = l2
		goto ah
	}
	ag = b + 56 + l2<<2
	ah = 0
ai:
	cw = *(*int32)(unsafe.Add(a, uint32(ag)))
	if cw == 0 {
		goto X
	}
	ai = ah + 1
	if aH^ai != 3 {
		ag = ag + 4
		ah = ai
		goto ai
	}
	aj = l2 + ai
ah:
	if uint32(l2) < 3 {
		goto g
	}
	s = b + 56 + aj<<2
	t = aj
aj:
	cx = *(*int32)(unsafe.Add(a, uint32(s)))
	if cx == 0 {
		I = t
		goto b
	}
	cy = *(*int32)(unsafe.Add(a, uint32(s+4)))
	if cy != 0 {
		goto ak
	}
	I = t + 1
	goto b
S:
	cu = m.G1
	aF = 0
	cv = Fn3419(m, l3, ax, b+80, b+56, l2, K, cu+6874, aF)
	a = m.M
	if cv < aF {
		goto d
	}
	goto D
s:
	if l2 != 3 {
		goto U
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l1)))
	aC = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < aC {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = aC + 1
al:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < aD {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = aD + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ae
	af = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aE = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < aE {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = aE + 1
an:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = af
	goto g
t:
	ac = *(*int32)(unsafe.Add(a, uint32(l1)))
	aA = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < aA {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = aA + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ac
	cp = m.G1
	aB = 0
	cq = Fn3419(m, l3, ax, b+80, b+56, l2, K, cp+6874, aB)
	a = m.M
	if cq < aB {
		goto d
	}
	if 2 < uint32(l2) {
		goto g
	}
	goto D
u:
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	az = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < az {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = az + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ab
	goto t
T:
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ay = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < ay {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = ay + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aa
	goto u
ak:
	cz = *(*int32)(unsafe.Add(a, uint32(s+8)))
	if cz == 0 {
		goto V
	}
	cA = *(*int32)(unsafe.Add(a, uint32(s+12)))
	if cA == 0 {
		goto W
	}
	aI = t + 4
	if aI != 3 {
		s = s + 16
		t = aI
		goto aj
	}
	goto g
m:
	e = o
	f = p
	g = 338
	goto a
aa:
	aN = m.Env.PyErr_Occurred(m)
	a = m.M
	if aN == 0 {
		goto ar
	}
	cD = m.G18
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	cF = m.Env.PyErr_GivenExceptionMatches(m, aN, cE)
	a = m.M
	if cF == 0 {
		goto m
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ar:
	aO = Fn3337(m, ak)
	a = m.M
	if aO == 0 {
		goto m
	}
	k = aO
	goto v
ab:
	al = *(*int32)(unsafe.Add(a, uint32(k)+8))
	am = *(*int32)(unsafe.Add(a, uint32(k)+12))
	aP = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < aP {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = aP + 1
as:
	aQ = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < aQ {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = aQ + 1
at:
	aR = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aR {
		goto E
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aS
	if aS != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
E:
	C = al
	aT = b + 80
	u = am
	aU = 2
	goto ac
o:
	e = o
	f = c
	g = 339
	goto a
ad:
	a3 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a3 == 0 {
		goto au
	}
	cK = m.G18
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	cM = m.Env.PyErr_GivenExceptionMatches(m, a3, cL)
	a = m.M
	if cM == 0 {
		goto o
	}
	m.Env.PyErr_Clear(m)
	a = m.M
au:
	a4 = Fn3337(m, an)
	a = m.M
	if a4 == 0 {
		goto o
	}
	l = a4
	goto y
ae:
	ao = *(*int32)(unsafe.Add(a, uint32(l)+8))
	ap = *(*int32)(unsafe.Add(a, uint32(l)+12))
	a5 = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < a5 {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = a5 + 1
av:
	a6 = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < a6 {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = a6 + 1
aw:
	a7 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < a7 {
		goto F
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = a8
	if a8 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
F:
	a9 = b + 80
	E = ao
	v = ap
	ba = 2
	goto af
ag:
	if bh == 0 {
		goto ax
	}
	aq = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cP = m.G14
	if aq != cP {
		goto ay
	}
	bi = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bi {
		i = c
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bi + 1
	i = c
G:
	as = *(*int32)(unsafe.Add(a, uint32(d)+4))
	de = m.G14
	if as != de {
		goto az
	}
	bG = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bG {
		n = d
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bG + 1
	n = d
H:
	at = m.G1
	dq = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = dq
	dr = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = dr
	ds = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ds
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = i
	bI = *(*int32)(unsafe.Add(a, uint32(i)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = n
	dt = *(*int32)(unsafe.Add(a, uint32(i)+8))
	du = *(*int32)(unsafe.Add(a, uint32(n)+8))
	bJ = *(*int32)(unsafe.Add(a, uint32(n)+16))
	bK = 25
	bL = 31
	bM = 2
	bN = 7
	F = Fn3443(m, b+80, 5, dt+du+26, bJ<<(uint(bK)%32)>>(uint(bL)%32)+int32(uint32(bJ)>>(uint(bM)%32))&bN|(bI<<(uint(bK)%32)>>(uint(bL)%32)+int32(uint32(bI)>>(uint(bM)%32))&bN))
	a = m.M
	if F != 0 {
		goto aA
	}
	G = n
aB:
	bO = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bO {
		goto I
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bP
	if bP != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
I:
	bQ = 341
	if G == 0 {
		e = d
		f = c
		g = bQ
		goto a
	}
	bR = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bR {
		e = d
		f = c
		g = bQ
		goto a
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bS
	bT = 341
	if bS == 0 {
		R = bT
		S = G
		goto h
	}
	e = d
	f = c
	g = bT
	goto a
h:
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	e = d
	f = c
	g = R
	goto a
ax:
	bj = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bj {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = bj + 1
aC:
	h = Fn3461(m, d, c)
	a = m.M
	if h == 0 {
		goto i
	}
	bk = *(*int32)(unsafe.Add(a, uint32(h)+4))
	c1 = m.G12
	c2 = m.G1
	w = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[59])))
	if bk != c1 {
		goto aD
	}
	ar = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if ar&1 == 0 {
		goto aE
	}
	bl = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bl {
		y = w
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = bl + 1
	y = w
J:
	bq = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bq {
		goto K
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = br
	if br != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
K:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = y
	dc = m.G1
	dd = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = j
	q = m.Env.PyObject_VectorcallMethod(m, dd, b+80, int32(-2147483646), int32(0))
	a = m.M
	bs = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bs {
		goto L
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bt
	if bt != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
L:
	bu = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bu {
		goto M
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bv
	if bv != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
M:
	bw = 342
	if q == 0 {
		e = d
		f = c
		g = bw
		goto a
	}
	bx = 0
	O = Fn3431(m, c, q, bx)
	a = m.M
	P = *(*int32)(unsafe.Add(a, uint32(q)))
	if O == bx {
		goto aF
	}
	if 1073741823 < P {
		z = d
		r = O
		A = c
		goto p
	}
	by = P + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = by
	if by != 0 {
		z = d
		r = O
		A = c
		goto p
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	z = d
	r = O
	A = c
	goto p
ay:
	cQ = m.G12
	if aq != cQ {
		goto aG
	}
	cR = m.G12
	cS = *(*int32)(unsafe.Add(a, uint32(cR)+44))
	cT = m.T0[cS].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	N = cT
N:
	if N != 0 {
		i = N
		goto G
	}
	e = d
	f = c
	g = 341
	goto a
aG:
	cU = m.G34
	if aq == cU {
		cV = m.G34
		cW = *(*int32)(unsafe.Add(a, uint32(cV)+44))
		cX = m.T0[cW].(func(*base.Module, int32) int32)(m, c)
		a = m.M
		N = cX
		goto N
	}
	cY = m.G1
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[61])))
	c0 = m.Env.PyObject_Format(m, c, cZ)
	a = m.M
	N = c0
	goto N
i:
	bD = *(*int32)(unsafe.Add(a, uint32(j)))
	if bD <= 1073741823 {
		goto aH
	}
	e = d
	f = c
	g = 342
	goto a
aI:
	bB = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bB {
		goto i
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bC
	if bC != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto i
c:
	if x == 0 {
		goto aI
	}
	y = x
	goto J
aJ:
	bo = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if bm != 0 {
		goto aK
	}
	bp = bo
aL:
	db = m.Env.PyLong_FromLong(m, bp+1)
	a = m.M
	x = db
	goto c
aD:
	c8 = m.G34
	if bk != c8 {
		goto aM
	}
	dE = *(*float64)(unsafe.Add(a, uint32(h)+8))
	c9 = m.Env.PyFloat_FromDouble(m, base.F64_add(dE, float64(1)))
	a = m.M
	x = c9
	goto c
aE:
	bm = ar & 2
	bn = int32(uint32(ar) >> 3)
	if bn == 1 {
		goto aJ
	}
	if bn != 2 {
		goto aN
	}
	dC = int64(*(*uint32)(unsafe.Add(a, uint32(h)+16)))
	dD = int64(*(*uint32)(unsafe.Add(a, uint32(h)+12)))
	cm = dC<<30 | dD
	if bm != 0 {
		goto aO
	}
	cn = cm
aP:
	c3 = m.Env.PyLong_FromLongLong(m, cn+1)
	a = m.M
	x = c3
	goto c
aN:
	c4 = m.G12
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)+48))
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	c7 = m.T0[c6].(func(*base.Module, int32, int32) int32)(m, h, w)
	a = m.M
	x = c7
	goto c
aO:
	cn = 0 - cm
	goto aP
aM:
	da = m.Env.PyNumber_Add(m, h, w)
	a = m.M
	x = da
	goto c
aK:
	bp = 0 - bo
	goto aL
aF:
	if 1073741823 < P {
		e = d
		f = c
		g = bw
		goto a
	}
	bz = P + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bz
	bA = 342
	if bz == 0 {
		R = bA
		S = q
		goto h
	}
	e = d
	f = c
	g = bA
	goto a
aH:
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bE
	bF = 342
	if bE != 0 {
		e = d
		f = c
		g = bF
		goto a
	}
	R = bF
	S = j
	goto h
aA:
	bU = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bU {
		goto O
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bV
	if bV != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
O:
	bW = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bW {
		goto P
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bX
	if bX != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
P:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = F
	dv = m.G26
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	H = Fn3320(m, dw, b+76, -2147483647)
	a = m.M
	bY = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bY {
		goto Q
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bZ
	if bZ != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
Q:
	b0 = 341
	if H == 0 {
		e = d
		f = c
		g = b0
		goto a
	}
	au = 0
	Fn3367(m, H, au, au, au)
	a = m.M
	b1 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < b1 {
		e = d
		f = c
		g = b0
		goto a
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = b2
	b3 = 341
	if b2 != 0 {
		e = d
		f = c
		g = b3
		goto a
	}
	R = b3
	S = H
	goto h
az:
	df = m.G12
	if as != df {
		goto aQ
	}
	dg = m.G12
	dh = *(*int32)(unsafe.Add(a, uint32(dg)+44))
	di = m.T0[dh].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	Q = di
R:
	bH = 0
	if Q == bH {
		G = bH
		goto aB
	}
	n = Q
	goto H
aQ:
	dj = m.G34
	if as == dj {
		dk = m.G34
		dl = *(*int32)(unsafe.Add(a, uint32(dk)+44))
		dm = m.T0[dl].(func(*base.Module, int32) int32)(m, d)
		a = m.M
		Q = dm
		goto R
	}
	dn = m.G1
	do = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[61])))
	dp = m.Env.PyObject_Format(m, d, do)
	a = m.M
	Q = dp
	goto R
}
func Fn3819(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var r, P, b, Q, o, p, s, R, S, d, g, T, U, V, h, t int32
	var f, W, u, X, v, Y, i, Z, aa, ab, w, x, ac, c, j, ad int32
	var y, ae, z, af, ag, e, A, B, C, D, E, F, G, k, l, H int32
	var I, J, n, K, L, N, O, q int32
	var ah int64
	_, _ = V, ab
	r = 0
	P = m.G0
	b = P - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = r
	Q = m.G1
	ah = *(*int64)(unsafe.Add(a, uint32(Q)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ah
	if l3 == r {
		goto d
	}
	o = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if o < 0 {
		goto a
	}
	if o == 0 {
		goto d
	}
	switch l2 {
	case 0:
		goto e
	case 1:
		goto k
	default:
	}
l:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = i + 86597
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i + 100125
	Z = m.G15
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	ab = m.Env.PyErr_Format(m, aa, i+99579, b)
	a = m.M
a:
	O = m.G1
	Fn3764(m, O+86531, 66, O+1116)
	a = m.M
	q = 0
f:
	m.G0 = b + 80
	return q
g:
	j = 0
	if c == j {
		k = j
		l = j
		goto b
	}
	ad = m.G1
	y = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[64])))
	ae = *(*int32)(unsafe.Add(a, uint32(c)+4))
	z = *(*int32)(unsafe.Add(a, uint32(ae)+72))
	if z == 0 {
		goto m
	}
	af = m.T0[z].(func(*base.Module, int32, int32) int32)(m, c, y)
	a = m.M
	e = af
n:
	if e != 0 {
		goto o
	}
	k = 0
	l = c
b:
	Fn3745(m, l)
	a = m.M
	Fn3745(m, k)
	a = m.M
	H = m.G1
	Fn3764(m, H+86531, 67, H+1116)
	a = m.M
	I = 0
	J = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if J == I {
		q = j
		goto f
	}
	n = J
	K = I
p:
	L = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < L {
		goto h
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = N
	if N != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
h:
	q = K
	goto f
q:
	ac = m.Env.PyObject_GetAttr(m, f, u)
	a = m.M
	c = ac
	goto g
r:
	if d == 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < w {
		goto a
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = x
	if x != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto a
c:
	W = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[63])))
	X = *(*int32)(unsafe.Add(a, uint32(f)+4))
	v = *(*int32)(unsafe.Add(a, uint32(X)+72))
	if v == 0 {
		goto q
	}
	Y = m.T0[v].(func(*base.Module, int32, int32) int32)(m, f, u)
	a = m.M
	c = Y
	goto g
d:
	if l2 != 1 {
		goto l
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	t = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < t {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = t + 1
s:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = h
	f = h
	goto c
e:
	R = m.G1
	S = Fn3804(m, l3, l1+l2<<2, b+64, b+76, l2, o, R+86597)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if S < 0 {
		goto r
	}
	if l2 != 0 {
		f = d
		goto c
	}
	if d != 0 {
		f = d
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = g + 86597
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = g + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = g + 100125
	T = m.G15
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	V = m.Env.PyErr_Format(m, U, g+99579, b+32)
	a = m.M
	goto a
k:
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	s = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < s {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = s + 1
t:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = p
	goto e
m:
	ag = m.Env.PyObject_GetAttr(m, c, y)
	a = m.M
	e = ag
	goto n
o:
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < A {
		goto i
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = B
	if B != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
i:
	C = m.Env.PyObject_Size(m, e)
	a = m.M
	if C == -1 {
		k = e
		l = 0
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < D {
		goto j
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = E
	if E != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
j:
	F = 0
	G = m.Env.PyLong_FromSsize_t(m, C)
	a = m.M
	if G != 0 {
		n = f
		K = G
		goto p
	}
	k = F
	l = F
	goto b
}
func Fn4562(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var s, cA, b, ag, ah, ai, aI, aj, aJ, ak, aK, al, aL, am, aM, cB int32
	var cC, aN, cD, F, aO, an, aP, cE, G, aQ, ao, aR, cF, H, aS, ap int32
	var aT, cG, aU, cH, aV, aq, cI, I, cJ, cK, cL, J, aW, aX, t, K int32
	var aY, aZ, L, a0, a1, a2, N, a3, a4, a5, a6, O, a7, ar, as, at int32
	var au, av, a8, cM, P, a9, aw, cN, Q, ba, ax, cO, R, bb, ay, cP int32
	var bc, cQ, bd, c, w, e, d, n, be, bf, bg, cR, u, cS, bh, bi int32
	var bj, cT, cU, cV, S, bk, bl, T, bm, bn, U, bo, bp, V, bq, br int32
	var bs, cW, bt, bu, cX, cY, cZ, c0, bv, c1, az, bw, c2, aA, c3, x int32
	var bx, by, c4, c5, c6, bz, y, bA, bB, f, c7, bC, bD, c8, c9, da int32
	var db, bE, dc, aB, bF, dd, aC, de, z, bG, bH, df, dg, dh, bI, A int32
	var bJ, bK, h, di, bL, bM, dj, dk, dl, dm, bN, dn, aD, do, aE, bO int32
	var dp, dq, W, bP, bQ, j, k, l, bR, dr, aF, ds, B, bS, bT, dt int32
	var du, dv, bU, i, dw, bV, dx, bW, dy, dz, g, X, bX, bY, dA, dB int32
	var Y, bZ, aG, b0, b1, b2, b3, b4, b5, b6, b7, dC, b8, dD, dE, b9 int32
	var dF, ca, dG, cb, dH, dI, dJ, dK, cc, cd, ce, cf, aH, cg, ch, v int32
	var o, p, q, r, ci, C, D, Z, aa, cj, ck, cl, cm, cn, co, ab int32
	var cp, cq, ac, cr, cs, ad, ct, cu, ae, cv, cw, af, cx, cy, E int32
	var cz, dL, dM, dN int64
	var dO, dP, dQ float64
	_, _, _ = cL, cS, cV
	s = 0
	cA = m.G0
	b = cA - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = s
	cz = 0
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cz
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cz
	ag = m.G1
	dL = *(*int64)(unsafe.Add(a, uint32(ag)+uint32(_consts[65])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = dL
	dM = *(*int64)(unsafe.Add(a, uint32(ag)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = dM
	dN = *(*int64)(unsafe.Add(a, uint32(ag)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = dN
	if l3 == s {
		goto x
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ah < 0 {
		goto i
	}
	if ah == 0 {
		goto x
	}
	switch l2 {
	case 0:
		goto y
	case 1:
		goto z
	case 2:
		goto A
	case 3:
		goto B
	case 4:
		goto C
	case 5:
		goto V
	default:
	}
W:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = u + 76841
	cS = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto X
	}
	bh = u + 4790
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bh
	if l2 < 1 {
		goto Z
	}
	bi = 5
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bi
	if l2 < 1 {
		goto ab
	}
	bj = u + 20997
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bj
	cT = m.G15
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	cV = m.Env.PyErr_Format(m, cU, u+99579, b)
	a = m.M
d:
	S = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if S == 0 {
		goto j
	}
	bk = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bk {
		goto j
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bl
	if bl != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
j:
	T = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if T == 0 {
		goto k
	}
	bm = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bm {
		goto k
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = bn
	if bn != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
k:
	U = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if U == 0 {
		goto l
	}
	bo = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bo {
		goto l
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = bp
	if bp != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
l:
	V = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if V == 0 {
		goto m
	}
	bq = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bq {
		goto m
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = br
	if br != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
m:
	bs = m.G1
	Fn4474(m, bs+71653, 225, bs+858)
	a = m.M
	E = 0
e:
	m.G0 = b + 128
	return E
D:
	cj = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cj {
		goto E
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = ck
	if ck != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
E:
	cl = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cl {
		goto F
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = cm
	if cm != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
F:
	if D == 0 {
		goto n
	}
	cn = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cn {
		goto n
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = co
	if co != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
n:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if ab == 0 {
		goto o
	}
	cp = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cp {
		goto o
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = cq
	if cq != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
o:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if ac == 0 {
		goto p
	}
	cr = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cr {
		goto p
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = cs
	if cs != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
p:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ad == 0 {
		goto q
	}
	ct = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < ct {
		goto q
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = cu
	if cu != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
q:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ae == 0 {
		goto r
	}
	cv = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cv {
		goto r
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = cw
	if cw != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
r:
	af = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if af == 0 {
		E = C
		goto e
	}
	cx = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < cx {
		E = C
		goto e
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = cy
	if cy != 0 {
		E = C
		goto e
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
	E = C
	goto e
a:
	ci = m.G1
	Fn4474(m, ci+71653, o, ci+858)
	a = m.M
	C = 0
	D = p
	Z = q
	aa = r
	goto D
G:
	o = 234
	p = c
	q = f
	r = d
	goto a
b:
	bR = m.G1
	dr = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[69])))
	aF = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[73])))
	ds = *(*int32)(unsafe.Add(a, uint32(aF)+12))
	B = m.Env.X_PyDict_GetItem_KnownHash(m, dr, aF, ds)
	a = m.M
	if B == 0 {
		goto ad
	}
	bS = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bS {
		i = B
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = bS + 1
	i = B
H:
	dw = m.G1
	bV = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[74])))
	dx = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bW = *(*int32)(unsafe.Add(a, uint32(dx)+72))
	if bW == 0 {
		goto ae
	}
	dy = m.T0[bW].(func(*base.Module, int32, int32) int32)(m, i, bV)
	a = m.M
	g = dy
af:
	X = *(*int32)(unsafe.Add(a, uint32(i)))
	if g == 0 {
		goto ag
	}
	if 1073741823 < X {
		goto I
	}
	bX = X + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bX
	if bX != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
I:
	bY = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bY {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = bY + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = n
	dA = m.G1
	dB = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = g
	Y = m.Env.PyObject_VectorcallMethod(m, dB, b+96, int32(-2147483642), int32(0))
	a = m.M
	bZ = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bZ {
		goto s
	}
	aG = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aG
	if aG != 0 {
		b1 = aG
		goto ai
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	b0 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < b0 {
		goto s
	}
	b1 = b0
ai:
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = b2
	if b2 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
s:
	if Y == 0 {
		goto t
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < b3 {
		goto J
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = b4
	if b4 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
J:
	b5 = m.G1
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[72])))
	b7 = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[76])))
	dC = *(*int32)(unsafe.Add(a, uint32(n)+4))
	b8 = *(*int32)(unsafe.Add(a, uint32(dC)+76))
	if b8 == 0 {
		goto aj
	}
	dD = m.T0[b8].(func(*base.Module, int32, int32, int32) int32)(m, n, b7, b6)
	a = m.M
	b9 = dD
ak:
	if 0 <= b9 {
		goto al
	}
	v = 238
c:
	o = v
	p = k
	q = j
	r = l
	goto a
am:
	cW = m.G1
	bt = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[68])))
	if e == bt {
		goto K
	}
	bu = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cX = m.G12
	if bu != cX {
		goto an
	}
	cY = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if cY&-6 == 10 {
		goto ao
	}
	f = e
f:
	c7 = m.G1
	bC = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[68])))
	if d == bC {
		goto L
	}
	bD = *(*int32)(unsafe.Add(a, uint32(d)+4))
	c8 = m.G12
	if bD != c8 {
		goto ap
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if c9&-6 == 10 {
		goto aq
	}
	h = d
g:
	di = m.G1
	bL = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[68])))
	if c == bL {
		goto M
	}
	bM = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dj = m.G12
	if bM != dj {
		goto ar
	}
	dk = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if dk&-6 == 10 {
		goto as
	}
	j = f
	k = c
	l = h
	goto b
h:
	n = *(*int32)(unsafe.Add(a, uint32(b)+64))
	be = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < be {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = be + 1
at:
	bf = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bf {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bf + 1
au:
	bg = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bg {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bg + 1
av:
	cR = m.G5
	if w == cR {
		goto am
	}
	j = e
	k = c
	l = d
	goto b
x:
	t = 0
	switch l2 + -1 {
	case 0:
		ar = t
		as = s
		at = t
		au = t
		goto N
	case 1:
		a4 = s
		a5 = t
		a6 = t
		goto O
	case 2:
		a1 = s
		a2 = t
		goto P
	case 3:
		aZ = s
		goto Q
	case 4:
		goto aw
	default:
		goto W
	}
i:
	J = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if J == 0 {
		goto d
	}
	aW = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < aW {
		goto d
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = aX
	if aX != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	goto d
y:
	cB = m.G1
	cC = Fn4553(m, l3, l1+l2<<2, b+96, b+64, l2, ah, cB+76841)
	a = m.M
	if cC < 0 {
		goto i
	}
	aN = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if aN != 0 {
		an = aN
		goto ax
	}
	cD = m.G1
	F = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[68])))
	aO = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aO {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = aO + 1
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = F
	an = F
ax:
	aP = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aP != 0 {
		ao = aP
		goto az
	}
	cE = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[68])))
	aQ = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aQ {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = aQ + 1
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = G
	ao = G
az:
	aR = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aR != 0 {
		ap = aR
		goto aB
	}
	cF = m.G1
	H = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[68])))
	aS = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aS {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = aS + 1
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = H
	ap = H
aB:
	aT = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if aT != 0 {
		aq = aT
		goto aD
	}
	cG = m.G5
	aU = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741823 < aU {
		goto aE
	}
	cH = m.G5
	*(*int32)(unsafe.Add(a, uint32(cH))) = aU + 1
aE:
	aV = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aV
	aq = aV
aD:
	if l2 != 0 {
		c = ap
		w = aq
		e = an
		d = ao
		goto h
	}
	cI = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if cI != 0 {
		c = ap
		w = aq
		e = an
		d = ao
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	I = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = I + 76841
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = I + 5543
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = I + 100125
	cJ = m.G15
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	cL = m.Env.PyErr_Format(m, cK, I+99579, b+32)
	a = m.M
	goto i
z:
	am = *(*int32)(unsafe.Add(a, uint32(l1)))
	aM = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < aM {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = aM + 1
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = am
	goto y
A:
	al = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < aL {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = aL + 1
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = al
	goto z
B:
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aK = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < aK {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = aK + 1
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ak
	goto A
C:
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aJ = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < aJ {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = aJ + 1
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aj
	goto B
V:
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aI = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < aI {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = aI + 1
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ai
	goto C
N:
	av = *(*int32)(unsafe.Add(a, uint32(l1)))
	a8 = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < a8 {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = a8 + 1
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = av
	if at != 0 {
		aw = at
		goto aL
	}
	cM = m.G1
	P = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[68])))
	a9 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < a9 {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = a9 + 1
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = P
	aw = P
aL:
	if au != 0 {
		ax = au
		goto aN
	}
	cN = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[68])))
	ba = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ba {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = ba + 1
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Q
	ax = Q
aN:
	if ar != 0 {
		ay = ar
		goto aP
	}
	cO = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[68])))
	bb = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bb {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = bb + 1
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = R
	ay = R
aP:
	if as != 0 {
		c = ay
		w = as
		e = aw
		d = ax
		goto h
	}
	cP = m.G5
	bc = *(*int32)(unsafe.Add(a, uint32(cP)))
	if 1073741823 < bc {
		goto aR
	}
	cQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(cQ))) = bc + 1
aR:
	bd = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bd
	c = ay
	w = bd
	e = aw
	d = ax
	goto h
O:
	O = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a7 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < a7 {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = a7 + 1
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = O
	ar = a5
	as = a4
	at = O
	au = a6
	goto N
P:
	N = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	a3 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < a3 {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = a3 + 1
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = N
	a4 = a1
	a5 = a2
	a6 = N
	goto O
Q:
	L = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	a0 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < a0 {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = a0 + 1
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = L
	a1 = aZ
	a2 = L
	goto P
aw:
	K = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aY = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < aY {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = aY + 1
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = K
	aZ = K
	goto Q
X:
	bh = u + 5543
	goto Y
Z:
	bi = 1
	goto aa
ab:
	bj = u + 100125
	goto ac
K:
	bw = m.G1
	c2 = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[69])))
	aA = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[70])))
	c3 = *(*int32)(unsafe.Add(a, uint32(aA)+12))
	x = m.Env.X_PyDict_GetItem_KnownHash(m, c2, aA, c3)
	a = m.M
	if x == 0 {
		goto aW
	}
	bx = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bx {
		y = x
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = bx + 1
	y = x
R:
	bA = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bA {
		f = y
		goto f
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bB
	if bB != 0 {
		f = y
		goto f
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	f = y
	goto f
u:
	if az != 0 {
		goto K
	}
	f = e
	goto f
ao:
	c1 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	az = base.B2i32(c1 == 1)
	goto u
an:
	cZ = m.G34
	if bu == cZ {
		dO = *(*float64)(unsafe.Add(a, uint32(e)+8))
		az = base.F64_eq(dO, float64(-1))
		goto u
	}
	c0 = m.Env.PyObject_RichCompare(m, e, bt, int32(2))
	a = m.M
	bv = Fn4563(m, c0)
	a = m.M
	if 0 <= bv {
		az = bv
		goto u
	}
	o = 231
	p = c
	q = e
	r = d
	goto a
aW:
	by = m.Env.PyErr_Occurred(m)
	a = m.M
	if by == 0 {
		goto S
	}
	c4 = m.G18
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	c6 = m.Env.PyErr_GivenExceptionMatches(m, by, c5)
	a = m.M
	if c6 != 0 {
		goto aX
	}
	o = 232
	p = c
	q = e
	r = d
	goto a
S:
	bz = Fn4498(m, aA)
	a = m.M
	if bz != 0 {
		y = bz
		goto R
	}
	o = 232
	p = c
	q = e
	r = d
	goto a
aX:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto S
L:
	bF = m.G1
	dd = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[69])))
	aC = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[71])))
	de = *(*int32)(unsafe.Add(a, uint32(aC)+12))
	z = m.Env.X_PyDict_GetItem_KnownHash(m, dd, aC, de)
	a = m.M
	if z == 0 {
		goto aY
	}
	bG = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bG {
		A = z
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = bG + 1
	A = z
T:
	bJ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bJ {
		h = A
		goto g
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bK
	if bK != 0 {
		h = A
		goto g
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	h = A
	goto g
v:
	if aB != 0 {
		goto L
	}
	h = d
	goto g
aq:
	dc = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aB = base.B2i32(dc == 1)
	goto v
ap:
	da = m.G34
	if bD == da {
		dP = *(*float64)(unsafe.Add(a, uint32(d)+8))
		aB = base.F64_eq(dP, float64(-1))
		goto v
	}
	db = m.Env.PyObject_RichCompare(m, d, bC, int32(2))
	a = m.M
	bE = Fn4563(m, db)
	a = m.M
	if 0 <= bE {
		aB = bE
		goto v
	}
	o = 233
	p = c
	q = f
	r = d
	goto a
aY:
	bH = m.Env.PyErr_Occurred(m)
	a = m.M
	if bH == 0 {
		goto aZ
	}
	df = m.G18
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	dh = m.Env.PyErr_GivenExceptionMatches(m, bH, dg)
	a = m.M
	if dh == 0 {
		goto G
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aZ:
	bI = Fn4498(m, aC)
	a = m.M
	if bI == 0 {
		goto G
	}
	A = bI
	goto T
M:
	do = m.G1
	aE = *(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[72])))
	bO = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < bO {
		W = aE
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = bO + 1
	dp = m.G1
	dq = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[72])))
	W = dq
a0:
	bP = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bP {
		j = f
		k = W
		l = h
		goto b
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bQ
	if bQ != 0 {
		j = f
		k = W
		l = h
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	j = f
	k = W
	l = h
	goto b
w:
	if aD != 0 {
		goto M
	}
	j = f
	k = c
	l = h
	goto b
as:
	dn = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aD = base.B2i32(dn == 1)
	goto w
ar:
	dl = m.G34
	if bM == dl {
		dQ = *(*float64)(unsafe.Add(a, uint32(c)+8))
		aD = base.F64_eq(dQ, float64(-1))
		goto w
	}
	dm = m.Env.PyObject_RichCompare(m, c, bL, int32(2))
	a = m.M
	bN = Fn4563(m, dm)
	a = m.M
	if 0 <= bN {
		aD = bN
		goto w
	}
	o = 235
	p = c
	q = f
	r = h
	goto a
t:
	v = 237
	goto c
ad:
	bT = m.Env.PyErr_Occurred(m)
	a = m.M
	if bT == 0 {
		goto a1
	}
	dt = m.G18
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	dv = m.Env.PyErr_GivenExceptionMatches(m, bT, du)
	a = m.M
	if dv == 0 {
		goto t
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a1:
	bU = Fn4498(m, aF)
	a = m.M
	if bU == 0 {
		goto t
	}
	i = bU
	goto H
ae:
	dz = m.Env.PyObject_GetAttr(m, i, bV)
	a = m.M
	g = dz
	goto af
U:
	C = ch
	D = k
	Z = j
	aa = l
	goto D
ag:
	aH = 237
	if 1073741823 < X {
		v = aH
		goto c
	}
	cg = X + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cg
	if cg != 0 {
		v = aH
		goto c
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	v = aH
	goto c
aj:
	dE = m.Env.PyObject_SetAttr(m, n, b7, b6)
	a = m.M
	b9 = dE
	goto ak
al:
	dF = m.G1
	ca = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[77])))
	dG = *(*int32)(unsafe.Add(a, uint32(n)+4))
	cb = *(*int32)(unsafe.Add(a, uint32(dG)+76))
	if cb == 0 {
		goto a2
	}
	dH = m.G10
	dI = m.T0[cb].(func(*base.Module, int32, int32, int32) int32)(m, n, ca, dH)
	a = m.M
	cc = dI
a3:
	if 0 <= cc {
		goto a4
	}
	v = 239
	goto c
a2:
	dJ = m.G10
	dK = m.Env.PyObject_SetAttr(m, n, ca, dJ)
	a = m.M
	cc = dK
	goto a3
a4:
	cd = m.G5
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < ce {
		ch = cd
		goto U
	}
	cf = m.G5
	*(*int32)(unsafe.Add(a, uint32(cf))) = ce + 1
	ch = cf
	goto U
}
func Fn4601(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ca, b, U, cb, G, al, V, am, W, an, X, ao, Y, ap, cc, cd int32
	var Z, aq, aa, ar, ab, as, ac, at, H, ce, cf, cg, ch, ci, au, av int32
	var ad, aw, ae, cj, ax, ay, af, k, l, ck, cl, cm, cn, az, aA, aB int32
	var I, s, ag, co, cp, cq, aC, aD, i, cr, cs, aE, aF, aG, aH, ct int32
	var cu, aI, cv, cw, t, aJ, aK, aL, cx, aM, cy, aN, cz, cA, e, aO int32
	var aP, cB, ah, cC, u, aQ, aR, cD, cE, cF, aS, d, cG, cH, aT, cI int32
	var aU, cJ, aV, aW, aX, aY, cK, aZ, a0, cL, cM, a1, cN, a2, a3, cO int32
	var a4, a5, cP, a6, cQ, a7, cR, a8, cS, cT, cU, cV, cW, cX, cY, cZ int32
	var c0, c1, v, ai, c2, a9, c3, w, J, ba, f, bb, bc, c4, c5, c6 int32
	var c7, c8, bd, aj, ak, be, bf, bg, c9, da, bh, db, dc, x, bi, bj int32
	var bk, dd, de, df, dg, n, bl, dh, di, g, bm, bn, bo, dj, dk, dl int32
	var dm, y, bp, bq, br, bs, bt, bu, dn, do, bv, dp, o, bw, dq, dr int32
	var h, bx, by, bz, ds, dt, bA, du, dv, dw, dx, dy, dz, z, bB, bC int32
	var bD, bE, bF, bG, bH, bI, bJ, bK, dA, dB, dC, dD, bL, bM, j, A int32
	var B, bN, bO, C, D, bP, bQ, p, q, c, bR, r, K, bS, bT, L int32
	var bU, bV, N, bW, bX, O, bY, bZ, E, P, dE, dF, dG, Q, b0, b1 int32
	var R, b2, b3, S, b4, b5, T, b6, b7, b8, F int32
	var b9, dH, dI int64
	_, _, _, _, _ = cg, c0, dx, dD, dG
	ca = m.G0
	b = ca - 160
	m.G0 = b
	b9 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = b9
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = b9
	U = m.G1
	cb = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cb
	dH = *(*int64)(unsafe.Add(a, uint32(U)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = dH
	dI = *(*int64)(unsafe.Add(a, uint32(U)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = dI
	if l3 == 0 {
		goto u
	}
	G = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if G < 0 {
		goto d
	}
	if G == 0 {
		goto u
	}
	al = l1 + l2<<2
	switch l2 {
	case 0:
		goto P
	case 1:
		goto v
	case 2:
		goto w
	case 3:
		goto x
	case 4:
		goto Q
	default:
	}
R:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 4
	H = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = H + 16035
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = H + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = H + 20997
	ce = m.G15
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	cg = m.Env.PyErr_Format(m, cf, H+99579, b+48)
	a = m.M
e:
	R = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if R == 0 {
		goto k
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < b2 {
		goto k
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = b3
	if b3 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
k:
	S = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if S == 0 {
		goto l
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < b4 {
		goto l
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = b5
	if b5 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
l:
	T = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if T == 0 {
		goto m
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < b6 {
		goto m
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = b7
	if b7 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
m:
	b8 = m.G1
	Fn4474(m, b8+16021, 470, b8+858)
	a = m.M
	F = 0
f:
	m.G0 = b + 160
	return F
d:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if Q == 0 {
		goto e
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < b0 {
		goto e
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = b1
	if b1 != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	goto e
b:
	*(*int32)(unsafe.Add(a, uint32(b+96))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 4
	P = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = P + 16035
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = P + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = P + 20997
	dE = m.G15
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	dG = m.Env.PyErr_Format(m, dF, P+99579, b+80)
	a = m.M
	goto d
S:
	E = l + 2
	goto b
T:
	E = l + 3
	goto b
g:
	aB = m.G1
	I = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[81])))
	s = *(*int32)(unsafe.Add(a, uint32(b)+156))
	ag = *(*int32)(unsafe.Add(a, uint32(b)+144))
	co = *(*int32)(unsafe.Add(a, uint32(b)+148))
	cp = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[82])))
	cq = m.Env.PyObject_GetOptionalAttr(m, co, cp, b+112)
	a = m.M
	if cq != 0 {
		goto U
	}
	aC = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aC {
		i = I
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = aC + 1
	i = I
y:
	cr = m.G1
	cs = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[81])))
	aE = m.Env.PySequence_Contains(m, i, cs)
	a = m.M
	if 0 <= aE {
		goto V
	}
	j = i
	A = 0
	B = 471
h:
	bN = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bN {
		goto z
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bO
	if bO != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
z:
	C = A
	D = B
W:
	if C == 0 {
		c = D
		goto a
	}
	bP = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bP {
		c = D
		goto a
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bQ
	if bQ != 0 {
		c = D
		goto a
	}
	p = C
	q = D
c:
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	c = q
a:
	bR = m.G1
	Fn4474(m, bR+16021, c, bR+858)
	a = m.M
	r = 0
A:
	K = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if K == 0 {
		goto n
	}
	bS = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bS {
		goto n
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bT
	if bT != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
n:
	L = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if L == 0 {
		goto o
	}
	bU = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bU {
		goto o
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bV
	if bV != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
o:
	N = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if N == 0 {
		goto p
	}
	bW = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bW {
		goto p
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bX
	if bX != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
p:
	O = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if O == 0 {
		F = r
		goto f
	}
	bY = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bY {
		F = r
		goto f
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bZ
	if bZ != 0 {
		F = r
		goto f
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	F = r
	goto f
B:
	au = 0
	av = (au - l2) & 3
	if av == au {
		af = l2
		goto X
	}
	ad = b + 144 + l2<<2
	aw = av
	ae = l2
Y:
	cj = *(*int32)(unsafe.Add(a, uint32(ad)))
	if cj == 0 {
		E = ae
		goto b
	}
	ax = ae + 1
	ay = aw + -1
	if ay != 0 {
		ad = ad + 4
		aw = ay
		ae = ax
		goto Y
	}
	af = ax
X:
	if uint32(l2+-1) < 3 {
		goto g
	}
	k = b + 144 + af<<2
	l = af
Z:
	ck = *(*int32)(unsafe.Add(a, uint32(k)))
	if ck == 0 {
		E = l
		goto b
	}
	cl = *(*int32)(unsafe.Add(a, uint32(k+4)))
	if cl != 0 {
		goto aa
	}
	E = l + 1
	goto b
P:
	ch = m.G1
	ci = Fn4553(m, l3, al, b+112, b+144, l2, G, ch+16035)
	a = m.M
	if ci < 0 {
		goto d
	}
	goto B
u:
	if l2 != 4 {
		goto R
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l1)))
	aq = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < aq {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = aq + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = Z
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < ar {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = ar + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aa
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	as = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < as {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = as + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = ab
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	at = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < at {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = at + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = ac
	goto g
v:
	Y = *(*int32)(unsafe.Add(a, uint32(l1)))
	ap = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < ap {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = ap + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = Y
	cc = m.G1
	cd = Fn4553(m, l3, al, b+112, b+144, l2, G, cc+16035)
	a = m.M
	if cd < 0 {
		goto d
	}
	if 3 < uint32(l2) {
		goto g
	}
	goto B
w:
	X = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < ao {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = ao + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = X
	goto v
x:
	W = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	an = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < an {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = an + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = W
	goto w
Q:
	V = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	am = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < am {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = am + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = V
	goto x
aa:
	cm = *(*int32)(unsafe.Add(a, uint32(k+8)))
	if cm == 0 {
		goto S
	}
	cn = *(*int32)(unsafe.Add(a, uint32(k+12)))
	if cn == 0 {
		goto T
	}
	az = 4
	aA = l + az
	if aA != az {
		k = k + 16
		l = aA
		goto Z
	}
	goto g
U:
	aD = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if aD != 0 {
		i = aD
		goto y
	}
	c = 471
	goto a
V:
	aF = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aF {
		goto C
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aG
	if aG != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
C:
	if aE != 0 {
		goto aj
	}
	aH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aH
	ct = m.G1
	cu = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cu
	aI = 472
	cv = m.G26
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	t = Fn4480(m, cw, b+116, -2147483647)
	a = m.M
	if t == aH {
		c = aI
		goto a
	}
	Fn4573(m, t, 0)
	a = m.M
	aJ = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aJ {
		c = aI
		goto a
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aK
	aL = 472
	if aK == 0 {
		p = t
		q = aL
		goto c
	}
	c = aL
	goto a
aj:
	cx = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[84])))
	cy = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	aN = *(*int32)(unsafe.Add(a, uint32(cy)+72))
	if aN == 0 {
		goto ak
	}
	cz = m.T0[aN].(func(*base.Module, int32, int32) int32)(m, ag, aM)
	a = m.M
	e = cz
al:
	aO = 473
	if e == 0 {
		c = aO
		goto a
	}
	aP = m.G1
	cB = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[69])))
	ah = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[71])))
	cC = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	u = m.Env.X_PyDict_GetItem_KnownHash(m, cB, ah, cC)
	a = m.M
	if u == 0 {
		goto am
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aQ {
		d = u
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = aQ + 1
	d = u
D:
	cG = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cH = m.G12
	if cG != cH {
		goto an
	}
	aT = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cI = m.G12
	if aT != cI {
		goto q
	}
	aU = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if 15 < uint32(aU) {
		goto ao
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aV = cJ * (1 - aU&3)
	if aV != 0 {
		goto ap
	}
	aW = *(*int32)(unsafe.Add(a, uint32(e)))
	if aW <= 1073741823 {
		goto aq
	}
	f = e
r:
	bb = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bb {
		goto E
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bc
	if bc != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
E:
	c4 = m.G9
	if f == c4 {
		goto F
	}
	c5 = m.G10
	if f == c5 {
		goto F
	}
	c6 = m.G5
	if f != c6 {
		goto ar
	}
F:
	c7 = m.G9
	c8 = *(*int32)(unsafe.Add(a, uint32(f)))
	ak = c8
	be = base.B2i32(f == c7)
as:
	if 1073741823 < ak {
		goto G
	}
	bf = ak + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bf
	if bf != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
G:
	if be != 0 {
		goto at
	}
	bg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bg
	c9 = m.G1
	da = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = da
	bh = 474
	db = m.G26
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	x = Fn4480(m, dc, b+116, -2147483647)
	a = m.M
	if x == bg {
		c = bh
		goto a
	}
	Fn4573(m, x, 0)
	a = m.M
	bi = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bi {
		c = bh
		goto a
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bj
	bk = 474
	if bj == 0 {
		p = x
		q = bk
		goto c
	}
	c = bk
	goto a
ak:
	cA = m.Env.PyObject_GetAttr(m, ag, aM)
	a = m.M
	e = cA
	goto al
H:
	j = e
	A = 0
	B = 473
	goto h
am:
	aR = m.Env.PyErr_Occurred(m)
	a = m.M
	if aR == 0 {
		goto au
	}
	cD = m.G18
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	cF = m.Env.PyErr_GivenExceptionMatches(m, aR, cE)
	a = m.M
	if cF == 0 {
		goto H
	}
	m.Env.PyErr_Clear(m)
	a = m.M
au:
	aS = Fn4498(m, ah)
	a = m.M
	if aS == 0 {
		goto H
	}
	d = aS
	goto D
s:
	if 1073741823 < J {
		f = w
		goto r
	}
	ba = J + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ba
	if ba != 0 {
		f = w
		goto r
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	f = w
	goto r
I:
	*(*int32)(unsafe.Add(a, uint32(d))) = a9 + 1
	c3 = *(*int32)(unsafe.Add(a, uint32(e)))
	w = d
	J = c3
	goto s
t:
	c2 = *(*int32)(unsafe.Add(a, uint32(e)))
	w = ai
	J = c2
	goto s
i:
	if v != 0 {
		ai = v
		goto t
	}
	j = e
	A = d
	B = 473
	goto h
an:
	c1 = m.Env.PyNumber_And(m, e, d)
	a = m.M
	v = c1
	goto i
q:
	a4 = *(*int32)(unsafe.Add(a, uint32(aT)+48))
	if a4 == 0 {
		goto j
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)+52))
	if a5 == 0 {
		goto j
	}
	cP = m.G35
	a6 = m.T0[a5].(func(*base.Module, int32, int32) int32)(m, e, d)
	a = m.M
	if cP != a6 {
		v = a6
		goto i
	}
	cQ = m.G35
	a7 = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if 1073741823 < a7 {
		goto j
	}
	cR = m.G35
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(cR))) = a8
	if a8 != 0 {
		goto j
	}
	cS = m.G35
	m.Env.X_Py_Dealloc(m, cS)
	a = m.M
j:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 38
	cT = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cU = *(*int32)(unsafe.Add(a, uint32(cT)+12))
	cV = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cW = *(*int32)(unsafe.Add(a, uint32(cV)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cW
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cU
	cX = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 112
	cY = m.G15
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	c0 = m.Env.PyErr_Format(m, cZ, cX+99970, b)
	a = m.M
	j = e
	A = d
	B = 473
	goto h
J:
	cN = m.G12
	a2 = *(*int32)(unsafe.Add(a, uint32(cN)+48))
	if a2 == 0 {
		goto q
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)+52))
	if a3 == 0 {
		goto q
	}
	cO = m.T0[a3].(func(*base.Module, int32, int32) int32)(m, e, d)
	a = m.M
	v = cO
	goto i
ao:
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if cM&1 == 0 {
		goto J
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(d)))
	if a1 < 1073741824 {
		a9 = a1
		goto I
	}
	ai = d
	goto t
ap:
	aY = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 15 < uint32(aY) {
		goto J
	}
	cK = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aZ = cK * (1 - aY&3)
	if aZ != 0 {
		goto av
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741824 <= a0 {
		ai = d
		goto t
	}
	a9 = a0
	goto I
aq:
	aX = aW + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = aX
	w = e
	J = aX
	goto s
av:
	cL = m.Env.PyLong_FromSsize_t(m, aZ&aV)
	a = m.M
	v = cL
	goto i
aw:
	if 1073741823 < aj {
		c = aO
		goto a
	}
	bL = aj + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bL
	bM = 473
	if bL != 0 {
		c = bM
		goto a
	}
	p = f
	q = bM
	goto c
ar:
	bd = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	aj = *(*int32)(unsafe.Add(a, uint32(f)))
	if bd < 0 {
		goto aw
	}
	ak = aj
	be = bd
	goto as
at:
	dd = m.G5
	if s == dd {
		goto K
	}
	de = *(*int32)(unsafe.Add(a, uint32(s)+4))
	df = int32(*(*uint8)(unsafe.Add(a, uint32(de)+87)))
	if df&1 != 0 {
		goto ax
	}
	dg = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[86])))
	bl = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bl {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = bl + 1
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = s
	dh = m.G1
	di = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = n
	g = m.Env.PyObject_VectorcallMethod(m, di, b+112, int32(-2147483646), int32(0))
	a = m.M
	bm = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bm {
		goto L
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bn
	if bn != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
L:
	if g != 0 {
		goto az
	}
	c = 478
	goto a
aA:
	bK = m.G1
	dA = *(*int32)(unsafe.Add(a, uint32(bo)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bK + 21140
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = dA
	dB = m.G15
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	dD = m.Env.PyErr_Format(m, dC, bK+20768, b+16)
	a = m.M
	j = g
	A = 0
	B = 478
	goto h
K:
	bH = m.G5
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < bI {
		r = bH
		goto A
	}
	bJ = m.G5
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bI + 1
	r = bJ
	goto A
ax:
	dn = m.G1
	do = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[72])))
	bv = Fn4586(m, s, do)
	a = m.M
	if 0 <= bv {
		goto aB
	}
	c = 479
	goto a
az:
	bo = *(*int32)(unsafe.Add(a, uint32(g)+4))
	dj = m.G14
	if bo == dj {
		goto aC
	}
	dk = m.G5
	if g != dk {
		goto aA
	}
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = g
	dl = m.G15
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	y = Fn4480(m, dm, b+116, -2147483647)
	a = m.M
	bp = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bp {
		goto M
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bq
	if bq != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
M:
	br = 477
	if y == 0 {
		c = br
		goto a
	}
	Fn4573(m, y, 0)
	a = m.M
	bs = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bs {
		c = br
		goto a
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bt
	bu = 477
	if bt == 0 {
		p = y
		q = bu
		goto c
	}
	c = bu
	goto a
aB:
	if bv == 0 {
		goto K
	}
	dp = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[86])))
	bw = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bw {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = bw + 1
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = s
	dq = m.G1
	dr = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = o
	h = m.Env.PyObject_VectorcallMethod(m, dr, b+112, int32(-2147483646), int32(0))
	a = m.M
	bx = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bx {
		goto N
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = by
	if by != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
N:
	if h == 0 {
		c = 481
		goto a
	}
	bz = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ds = m.G14
	if bz == ds {
		goto aE
	}
	dt = m.G5
	if h != dt {
		bA = m.G1
		du = *(*int32)(unsafe.Add(a, uint32(bz)+12))
		*(*int32)(unsafe.Add(a, uint32(b)+32)) = bA + 21140
		*(*int32)(unsafe.Add(a, uint32(b)+36)) = du
		dv = m.G15
		dw = *(*int32)(unsafe.Add(a, uint32(dv)))
		dx = m.Env.PyErr_Format(m, dw, bA+20768, b+32)
		a = m.M
		C = h
		D = 481
		goto W
	}
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = h
	dy = m.G26
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	z = Fn4480(m, dz, b+116, -2147483647)
	a = m.M
	bB = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bB {
		goto O
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bC
	if bC != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
O:
	bD = 480
	if z == 0 {
		c = bD
		goto a
	}
	Fn4573(m, z, 0)
	a = m.M
	bE = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bE {
		c = bD
		goto a
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bF
	bG = 480
	if bF == 0 {
		p = z
		q = bG
		goto c
	}
	c = bG
	goto a
}
func Fn5917(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ce, b, x, cf, T, U, ah, V, ai, W, aj, cg, ch, ak, ci, y int32
	var al, r, am, cj, z, an, s, ao, ck, A, ap, t, cl, X, cm, Y int32
	var cn, Z, aq, aa, ar, ab, as, co, B, at, cp, C, au, cq, D, av int32
	var E, cr, cs, ct, n, o, p, cu, aw, ax, c, cv, ay, cw, cx, u int32
	var az, aA, cy, cz, cA, cB, cC, aB, cD, aC, cE, aD, cF, cG, aE, cH int32
	var aF, cI, aG, cJ, cK, aH, cL, aI, cM, aJ, cN, cO, aK, cP, aL, cQ int32
	var aM, cR, cS, aN, f, cT, aO, cU, aP, cV, cW, aQ, aR, aS, aT, aU int32
	var aV, cX, aW, cY, cZ, aX, aY, aZ, a0, c0, a1, c1, c2, a2, a3, a4 int32
	var a5, c3, a6, c4, c5, a7, a8, a9, ba, c6, bb, c7, c8, bc, bd, c9 int32
	var da, e, db, dc, ac, ad, be, bf, bg, bh, bi, v, ae, bj, g, bk int32
	var bl, dd, bm, de, bn, df, dg, bo, bp, bq, h, dh, br, di, bs, dj int32
	var dk, bt, bu, bv, i, dl, bw, dm, bx, dn, do, by, bz, bA, j, dp int32
	var bB, dq, bC, dr, ds, bD, bE, bF, dt, bG, du, bH, dv, dw, bI, bJ int32
	var bK, bL, k, l, bM, bN, d, bO, q, F, bP, bQ, G, bR, bS, H int32
	var bT, bU, I, bV, bW, J, bX, bY, K, bZ, b0, af, L, dx, dy, dz int32
	var N, b1, b2, O, b3, b4, P, b5, b6, Q, b7, b8, R, b9, ca, S int32
	var cb, cc, cd, w int32
	var ag, dA, dB, dC int64
	_, _ = ct, dz
	ce = m.G0
	b = ce - 128
	m.G0 = b
	ag = 0
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ag
	x = m.G1
	cf = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cf
	dA = *(*int64)(unsafe.Add(a, uint32(x)+uint32(_consts[89])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = dA
	dB = *(*int64)(unsafe.Add(a, uint32(x)+uint32(_consts[90])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = dB
	dC = *(*int64)(unsafe.Add(a, uint32(x)+uint32(_consts[91])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dC
	if l3 == 0 {
		goto r
	}
	T = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if T < 0 {
		goto f
	}
	if T == 0 {
		goto r
	}
	switch l2 {
	case 0:
		goto s
	case 1:
		goto t
	case 2:
		goto u
	case 3:
		goto F
	default:
	}
G:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	E = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = E + 76841
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = E + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = E + 20997
	cr = m.G15
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	ct = m.Env.PyErr_Format(m, cs, E+99579, b)
	a = m.M
c:
	O = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if O == 0 {
		goto g
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < b3 {
		goto g
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = b4
	if b4 != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
g:
	P = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if P == 0 {
		goto h
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < b5 {
		goto h
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = b6
	if b6 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
h:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if Q == 0 {
		goto i
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < b7 {
		goto i
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = b8
	if b8 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
i:
	R = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if R == 0 {
		goto j
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < b9 {
		goto j
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = ca
	if ca != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
j:
	S = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if S == 0 {
		goto k
	}
	cb = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cb {
		goto k
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = cc
	if cc != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
k:
	cd = m.G1
	Fn5784(m, cd+72638, 139, cd+1243)
	a = m.M
	w = 0
d:
	m.G0 = b + 128
	return w
f:
	N = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if N == 0 {
		goto c
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < b1 {
		goto c
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = b2
	if b2 != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	goto c
l:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = af
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	L = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = L + 76841
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = L + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = L + 20997
	dx = m.G15
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	dz = m.Env.PyErr_Format(m, dy, L+99579, b+32)
	a = m.M
	goto f
b:
	cu = m.G1
	aw = *(*int32)(unsafe.Add(a, uint32(b)+104))
	ax = *(*int32)(unsafe.Add(a, uint32(b)+100))
	c = *(*int32)(unsafe.Add(a, uint32(b)+96))
	cv = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[94])))
	if cv == 0 {
		goto v
	}
	ay = 148
	cw = m.G1
	cx = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[107])))
	u = Fn5780(m, cx)
	a = m.M
	if u == 0 {
		d = ay
		goto a
	}
	az = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < az {
		goto w
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aA
	if aA != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
w:
	cy = m.G5
	if u != cy {
		goto v
	}
	cz = m.G1
	cA = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[108])))
	cB = m.G37
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	aB = 0
	Fn5825(m, cC, cA, aB, aB)
	a = m.M
	d = ay
a:
	bO = m.G1
	Fn5784(m, bO+72638, d, bO+1243)
	a = m.M
	q = 0
x:
	F = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if F == 0 {
		goto m
	}
	bP = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bP {
		goto m
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bQ
	if bQ != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
m:
	G = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if G == 0 {
		goto n
	}
	bR = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bR {
		goto n
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bS
	if bS != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
n:
	H = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if H == 0 {
		goto o
	}
	bT = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bT {
		goto o
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bU
	if bU != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
o:
	I = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if I == 0 {
		goto p
	}
	bV = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bV {
		goto p
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bW
	if bW != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
p:
	J = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if J == 0 {
		goto q
	}
	bX = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bX {
		goto q
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bY
	if bY != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
q:
	K = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if K == 0 {
		w = q
		goto d
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bZ {
		w = q
		goto d
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = b0
	if b0 != 0 {
		w = q
		goto d
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	w = q
	goto d
r:
	if l2 != 3 {
		goto G
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l1)))
	aq = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < aq {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = aq + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = Z
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < ar {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = ar + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aa
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	as = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < as {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = as + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ab
	co = m.G1
	B = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[92])))
	at = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < at {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = at + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = B
	cp = m.G1
	C = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[92])))
	au = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < au {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = au + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = C
	cq = m.G1
	D = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[93])))
	av = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < av {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = av + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = D
	n = B
	o = C
	p = D
	goto b
s:
	cg = m.G1
	ch = Fn5888(m, l3, l1+l2<<2, b+64, b+96, l2, T, cg+76841)
	a = m.M
	if ch < 0 {
		goto f
	}
	ak = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if ak != 0 {
		r = ak
		goto N
	}
	ci = m.G1
	y = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[92])))
	al = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < al {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = al + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = y
	r = y
N:
	am = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if am != 0 {
		s = am
		goto P
	}
	cj = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[92])))
	an = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < an {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = an + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = z
	s = z
P:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if ao != 0 {
		t = ao
		goto R
	}
	ck = m.G1
	A = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[93])))
	ap = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ap {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = ap + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = A
	t = A
R:
	if 2 < uint32(l2) {
		n = r
		o = s
		p = t
		goto b
	}
	cl = *(*int32)(unsafe.Add(a, uint32(b+96+l2<<2)))
	if cl != 0 {
		goto T
	}
	af = l2
	goto l
t:
	W = *(*int32)(unsafe.Add(a, uint32(l1)))
	aj = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < aj {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = aj + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = W
	goto s
u:
	V = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < ai {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = ai + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = V
	goto t
F:
	U = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ah = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < ah {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = ah + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = U
	goto u
T:
	X = l2 + 1
	if X == 3 {
		n = r
		o = s
		p = t
		goto b
	}
	cm = *(*int32)(unsafe.Add(a, uint32(b+96+X<<2)))
	if cm == 0 {
		af = X
		goto l
	}
	Y = l2 + 2
	if Y == 3 {
		n = r
		o = s
		p = t
		goto b
	}
	cn = *(*int32)(unsafe.Add(a, uint32(b+96+Y<<2)))
	if cn == 0 {
		af = Y
		goto l
	}
	n = r
	o = s
	p = t
	goto b
v:
	cD = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[95])))
	cE = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(cE)+76))
	if aD == 0 {
		goto X
	}
	cF = m.T0[aD].(func(*base.Module, int32, int32, int32) int32)(m, c, aC, ax)
	a = m.M
	aE = cF
Y:
	if 0 <= aE {
		goto Z
	}
	d = 149
	goto a
X:
	cG = m.Env.PyObject_SetAttr(m, c, aC, ax)
	a = m.M
	aE = cG
	goto Y
Z:
	cH = m.G1
	aF = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[96])))
	cI = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aG = *(*int32)(unsafe.Add(a, uint32(cI)+76))
	if aG == 0 {
		goto aa
	}
	cJ = m.T0[aG].(func(*base.Module, int32, int32, int32) int32)(m, c, aF, aw)
	a = m.M
	aH = cJ
ab:
	if 0 <= aH {
		goto ac
	}
	d = 150
	goto a
aa:
	cK = m.Env.PyObject_SetAttr(m, c, aF, aw)
	a = m.M
	aH = cK
	goto ab
ac:
	cL = m.G1
	aI = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[97])))
	cM = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aJ = *(*int32)(unsafe.Add(a, uint32(cM)+76))
	if aJ == 0 {
		goto ad
	}
	cN = m.T0[aJ].(func(*base.Module, int32, int32, int32) int32)(m, c, aI, n)
	a = m.M
	aK = cN
ae:
	if 0 <= aK {
		goto af
	}
	d = 151
	goto a
ad:
	cO = m.Env.PyObject_SetAttr(m, c, aI, n)
	a = m.M
	aK = cO
	goto ae
af:
	cP = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[98])))
	cQ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aM = *(*int32)(unsafe.Add(a, uint32(cQ)+76))
	if aM == 0 {
		goto ag
	}
	cR = m.T0[aM].(func(*base.Module, int32, int32, int32) int32)(m, c, aL, o)
	a = m.M
	aN = cR
ah:
	if 0 <= aN {
		goto ai
	}
	d = 152
	goto a
ag:
	cS = m.Env.PyObject_SetAttr(m, c, aL, o)
	a = m.M
	aN = cS
	goto ah
ai:
	f = m.Env.PyList_New(m, int32(0))
	a = m.M
	if f == 0 {
		d = 153
		goto a
	}
	cT = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[99])))
	cU = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aP = *(*int32)(unsafe.Add(a, uint32(cU)+76))
	if aP == 0 {
		goto aj
	}
	cV = m.T0[aP].(func(*base.Module, int32, int32, int32) int32)(m, c, aO, f)
	a = m.M
	aQ = cV
ak:
	if 0 <= aQ {
		goto al
	}
	k = f
	l = 153
e:
	bM = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bM {
		d = l
		goto a
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bN
	if bN != 0 {
		d = l
		goto a
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	d = l
	goto a
aj:
	cW = m.Env.PyObject_SetAttr(m, c, aO, f)
	a = m.M
	aQ = cW
	goto ak
al:
	aR = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aR {
		goto y
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aS
	if aS != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
y:
	aT = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[100])))
	aV = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[101])))
	cX = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aW = *(*int32)(unsafe.Add(a, uint32(cX)+76))
	if aW == 0 {
		goto am
	}
	cY = m.T0[aW].(func(*base.Module, int32, int32, int32) int32)(m, c, aV, aU)
	a = m.M
	aX = cY
an:
	if 0 <= aX {
		goto ao
	}
	d = 154
	goto a
am:
	cZ = m.Env.PyObject_SetAttr(m, c, aV, aU)
	a = m.M
	aX = cZ
	goto an
ao:
	aY = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[100])))
	a0 = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[102])))
	c0 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a1 = *(*int32)(unsafe.Add(a, uint32(c0)+76))
	if a1 == 0 {
		goto ap
	}
	c1 = m.T0[a1].(func(*base.Module, int32, int32, int32) int32)(m, c, a0, aZ)
	a = m.M
	a2 = c1
aq:
	if 0 <= a2 {
		goto ar
	}
	d = 155
	goto a
ap:
	c2 = m.Env.PyObject_SetAttr(m, c, a0, aZ)
	a = m.M
	a2 = c2
	goto aq
ar:
	a3 = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[103])))
	a5 = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[104])))
	c3 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a6 = *(*int32)(unsafe.Add(a, uint32(c3)+76))
	if a6 == 0 {
		goto as
	}
	c4 = m.T0[a6].(func(*base.Module, int32, int32, int32) int32)(m, c, a5, a4)
	a = m.M
	a7 = c4
at:
	if 0 <= a7 {
		goto au
	}
	d = 156
	goto a
as:
	c5 = m.Env.PyObject_SetAttr(m, c, a5, a4)
	a = m.M
	a7 = c5
	goto at
au:
	a8 = m.G1
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[103])))
	ba = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[105])))
	c6 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bb = *(*int32)(unsafe.Add(a, uint32(c6)+76))
	if bb == 0 {
		goto av
	}
	c7 = m.T0[bb].(func(*base.Module, int32, int32, int32) int32)(m, c, ba, a9)
	a = m.M
	bc = c7
aw:
	if 0 <= bc {
		goto ax
	}
	d = 157
	goto a
av:
	c8 = m.Env.PyObject_SetAttr(m, c, ba, a9)
	a = m.M
	bc = c8
	goto aw
ax:
	bd = 158
	c9 = m.G1
	da = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[106])))
	e = Fn5780(m, da)
	a = m.M
	if e == 0 {
		d = bd
		goto a
	}
	db = *(*int32)(unsafe.Add(a, uint32(e)+4))
	dc = m.G23
	if db == dc {
		goto ay
	}
	bi = b + 68
	v = e
	ae = 0
	bj = -2147483648
az:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ae
	g = Fn5791(m, v, bi, bj)
	a = m.M
	Fn5770(m, ae)
	a = m.M
	bk = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bk {
		goto z
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bl
	if bl != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
z:
	if g == 0 {
		d = bd
		goto a
	}
	dd = m.G1
	bm = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[109])))
	de = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bn = *(*int32)(unsafe.Add(a, uint32(de)+76))
	if bn == 0 {
		goto aA
	}
	df = m.T0[bn].(func(*base.Module, int32, int32, int32) int32)(m, c, bm, g)
	a = m.M
	bo = df
aB:
	if 0 <= bo {
		goto aC
	}
	k = g
	l = 158
	goto e
ay:
	ac = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ad = *(*int32)(unsafe.Add(a, uint32(e)+12))
	be = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < be {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = be + 1
aD:
	bf = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < bf {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = bf + 1
aE:
	bg = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bg {
		goto A
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bh
	if bh != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
A:
	bi = b + 64
	v = ac
	ae = ad
	bj = 1
	goto az
aA:
	dg = m.Env.PyObject_SetAttr(m, c, bm, g)
	a = m.M
	bo = dg
	goto aB
aC:
	bp = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bp {
		goto B
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bq
	if bq != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
B:
	h = m.Env.PyList_New(m, int32(0))
	a = m.M
	if h == 0 {
		d = 159
		goto a
	}
	dh = m.G1
	br = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[110])))
	di = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bs = *(*int32)(unsafe.Add(a, uint32(di)+76))
	if bs == 0 {
		goto aF
	}
	dj = m.T0[bs].(func(*base.Module, int32, int32, int32) int32)(m, c, br, h)
	a = m.M
	bt = dj
aG:
	if 0 <= bt {
		goto aH
	}
	k = h
	l = 159
	goto e
aF:
	dk = m.Env.PyObject_SetAttr(m, c, br, h)
	a = m.M
	bt = dk
	goto aG
aH:
	bu = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bu {
		goto C
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bv
	if bv != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
C:
	i = m.Env.PyList_New(m, int32(0))
	a = m.M
	if i == 0 {
		d = 160
		goto a
	}
	dl = m.G1
	bw = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[111])))
	dm = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bx = *(*int32)(unsafe.Add(a, uint32(dm)+76))
	if bx == 0 {
		goto aI
	}
	dn = m.T0[bx].(func(*base.Module, int32, int32, int32) int32)(m, c, bw, i)
	a = m.M
	by = dn
aJ:
	if 0 <= by {
		goto aK
	}
	k = i
	l = 160
	goto e
aI:
	do = m.Env.PyObject_SetAttr(m, c, bw, i)
	a = m.M
	by = do
	goto aJ
aK:
	bz = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bz {
		goto D
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bA
	if bA != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
D:
	j = m.Env.PyList_New(m, int32(0))
	a = m.M
	if j == 0 {
		d = 161
		goto a
	}
	dp = m.G1
	bB = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[112])))
	dq = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bC = *(*int32)(unsafe.Add(a, uint32(dq)+76))
	if bC == 0 {
		goto aL
	}
	dr = m.T0[bC].(func(*base.Module, int32, int32, int32) int32)(m, c, bB, j)
	a = m.M
	bD = dr
aM:
	if 0 <= bD {
		goto aN
	}
	k = j
	l = 161
	goto e
aL:
	ds = m.Env.PyObject_SetAttr(m, c, bB, j)
	a = m.M
	bD = ds
	goto aM
aN:
	bE = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bE {
		goto E
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bF
	if bF != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
E:
	dt = m.G1
	bG = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[113])))
	du = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bH = *(*int32)(unsafe.Add(a, uint32(du)+76))
	if bH == 0 {
		goto aO
	}
	dv = m.T0[bH].(func(*base.Module, int32, int32, int32) int32)(m, c, bG, p)
	a = m.M
	bI = dv
aP:
	if 0 <= bI {
		goto aQ
	}
	d = 162
	goto a
aO:
	dw = m.Env.PyObject_SetAttr(m, c, bG, p)
	a = m.M
	bI = dw
	goto aP
aQ:
	bJ = m.G5
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < bK {
		q = bJ
		goto x
	}
	bL = m.G5
	*(*int32)(unsafe.Add(a, uint32(bL))) = bK + 1
	q = bL
	goto x
}
func Fn8201(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cT, b, aQ, cU, R, aR, aj, aS, ak, aT, cV, cW, al, aU, am, aV int32
	var S, cX, cY, cZ, c0, c1, aW, an, ao, aX, c2, aY, aZ, ap, A, B int32
	var c3, c4, c5, c6, a0, s, c7, c8, c9, T, a1, j, a2, a3, U, aq int32
	var da, db, dc, a4, a5, dd, de, d, a6, a7, a8, h, a9, ba, df, bb int32
	var dg, dh, di, bc, dj, dk, bd, dl, be, bf, bg, ar, t, bh, dm, dn int32
	var as, at, bi, bj, do, V, W, X, au, av, e, bk, bl, bm, f, g int32
	var dp, dq, dr, ds, dt, aw, ax, bn, du, ay, az, bo, bp, dv, bq, dw int32
	var aA, dx, dy, aB, dz, dA, aC, br, bs, dB, bt, bu, C, D, Y, aD int32
	var bv, bw, aE, c, dC, dD, bx, G, by, H, bz, bA, bB, bC, k, bD int32
	var bE, bF, dE, aF, u, I, bG, dF, bH, bI, dG, dH, dI, dJ, dK, aG int32
	var aH, aI, bJ, bK, bL, bM, bN, i, l, bO, bP, bQ, bR, dL, bS, dM int32
	var bT, dN, dO, v, bU, bV, bW, bX, dP, bY, bZ, b0, w, Z, x, aa int32
	var b1, b2, b3, b4, b5, b6, b7, b8, b9, ca, cb, cc, cd, ce, dQ, y int32
	var cf, dR, dS, ab, cg, ch, ci, cj, ck, cl, cm, cn, co, cp, cq, aJ int32
	var aK, aL, aM, aN, aO, cr, cs, ct, cu, cv, ac, ad, cw, J, K, L int32
	var N, z, O, cx, aP, cy, cz, cA, n, o, p, q, r, cB, cC, cD int32
	var cE, cF, cG, cH, cI, E, cJ, F, ae, cK, cL, af, cM, cN, P, ag int32
	var dT, dU, dV, ah, cO, cP, ai, cQ, cR, cS, Q int32
	var dW int64
	_, _, _, _ = cZ, di, dI, dV
	cT = m.G0
	b = cT - 128
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = 0
	aQ = m.G1
	cU = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = cU
	dW = *(*int64)(unsafe.Add(a, uint32(aQ)+uint32(_consts[115])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = dW
	if l3 == 0 {
		goto y
	}
	R = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if R < 0 {
		goto d
	}
	if R == 0 {
		goto y
	}
	aR = l1 + l2<<2
	switch l2 {
	case 0:
		goto V
	case 1:
		goto z
	case 2:
		goto W
	default:
	}
X:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	S = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = S + 76841
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = S + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = S + 20997
	cX = m.G15
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	cZ = m.Env.PyErr_Format(m, cY, S+99579, b+32)
	a = m.M
e:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if ai == 0 {
		goto j
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < cQ {
		goto j
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = cR
	if cR != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
j:
	cS = m.G1
	Fn8095(m, cS+74996, 33, cS+1770)
	a = m.M
	Q = 0
f:
	m.G0 = b + 128
	return Q
d:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if ah == 0 {
		goto e
	}
	cO = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cO {
		goto e
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = cP
	if cP != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
	goto e
a:
	*(*int32)(unsafe.Add(a, uint32(b+80))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 2
	ag = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ag + 76841
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ag + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ag + 20997
	dT = m.G15
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	dV = m.Env.PyErr_Format(m, dU, ag+99579, b+64)
	a = m.M
	goto d
Y:
	P = A + 2
	goto a
Z:
	P = A + 3
	goto a
g:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if s != 0 {
		goto aa
	}
	c7 = m.G1
	c8 = m.G6
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	m.Env.PyErr_SetString(m, c9, c7+41105)
	a = m.M
	E = 34
b:
	cJ = m.G1
	Fn8095(m, cJ+74996, E, cJ+1770)
	a = m.M
	F = 0
A:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if ae == 0 {
		goto k
	}
	cK = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cK {
		goto k
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = cL
	if cL != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
k:
	af = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if af == 0 {
		Q = F
		goto f
	}
	cM = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < cM {
		Q = F
		goto f
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = cN
	if cN != 0 {
		Q = F
		goto f
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
	Q = F
	goto f
B:
	aW = (2 - l2) & 3
	if aW == 0 {
		ap = l2
		goto ab
	}
	an = l2
	ao = b + 96 + l2<<2
	aX = aW
ac:
	c2 = *(*int32)(unsafe.Add(a, uint32(ao)))
	if c2 == 0 {
		P = an
		goto a
	}
	aY = an + 1
	aZ = aX + -1
	if aZ != 0 {
		an = aY
		ao = ao + 4
		aX = aZ
		goto ac
	}
	ap = aY
ab:
	if uint32(l2+1) < 3 {
		goto g
	}
	A = ap
	B = b + 96 + ap<<2
ad:
	c3 = *(*int32)(unsafe.Add(a, uint32(B)))
	if c3 == 0 {
		P = A
		goto a
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(B+4)))
	if c4 != 0 {
		goto ae
	}
	P = A + 1
	goto a
V:
	c0 = m.G1
	c1 = Fn8202(m, l3, aR, b+104, b+96, l2, R, c0+76841)
	a = m.M
	if c1 < 0 {
		goto d
	}
	goto B
y:
	if l2 != 2 {
		goto X
	}
	al = *(*int32)(unsafe.Add(a, uint32(l1)))
	aU = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < aU {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = aU + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = al
	am = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aV = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < aV {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = aV + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = am
	goto g
z:
	ak = *(*int32)(unsafe.Add(a, uint32(l1)))
	aT = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < aT {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = aT + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ak
	cV = m.G1
	cW = Fn8202(m, l3, aR, b+104, b+96, l2, R, cV+76841)
	a = m.M
	if cW < 0 {
		goto d
	}
	if 1 < uint32(l2) {
		goto g
	}
	goto B
W:
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aS = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < aS {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = aS + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aj
	goto z
ae:
	c5 = *(*int32)(unsafe.Add(a, uint32(B+8)))
	if c5 == 0 {
		goto Y
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(B+12)))
	if c6 == 0 {
		goto Z
	}
	a0 = A + 4
	if a0 != 2 {
		A = a0
		B = B + 16
		goto ad
	}
	goto g
aa:
	T = *(*int32)(unsafe.Add(a, uint32(b)+96))
	a1 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < a1 {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = a1 + 1
aj:
	j = *(*int32)(unsafe.Add(a, uint32(b)+100))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	a2 = b + 108
	a3 = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[116])))
	aq = *(*int32)(unsafe.Add(a, uint32(U)+4))
	da = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[117])))
	if aq != da {
		goto ak
	}
	a4 = 24
al:
	a5 = *(*int32)(unsafe.Add(a, uint32(U+a4)))
	if a5 == 0 {
		goto C
	}
	dd = m.T0[a5].(func(*base.Module, int32, int32, int32, int32) int32)(m, U, a2, -2147483646, 0)
	a = m.M
	d = dd
am:
	a6 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < a6 {
		goto D
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = a7
	if a7 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
D:
	if d != 0 {
		goto an
	}
	E = 34
	goto b
C:
	de = m.Env.PyObject_VectorcallDict(m, U, a2, int32(-2147483646), int32(0))
	a = m.M
	d = de
	goto am
ak:
	db = int32(*(*uint8)(unsafe.Add(a, uint32(aq)+85)))
	if db&8 == 0 {
		goto C
	}
	dc = *(*int32)(unsafe.Add(a, uint32(aq)+28))
	a4 = dc
	goto al
an:
	a8 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a8 {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = a8 + 1
ao:
	h = m.Env.PyDict_New(m)
	a = m.M
	if h != 0 {
		goto ap
	}
	a9 = 0
	ac = a9
	ad = a9
l:
	cw = 0
	J = cw
	K = ac
	L = cw
	N = 36
	z = d
	O = ad
aq:
	cx = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < cx {
		n = J
		o = K
		p = L
		q = N
		r = O
		goto h
	}
	aP = cx + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aP
	if aP != 0 {
		cz = aP
		goto ar
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	cy = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < cy {
		n = J
		o = K
		p = L
		q = N
		r = O
		goto h
	}
	cz = cy
ar:
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = cA
	if cA != 0 {
		n = J
		o = K
		p = L
		q = N
		r = O
		goto h
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	n = J
	o = K
	p = L
	q = N
	r = O
h:
	if o == 0 {
		goto m
	}
	cB = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cB {
		goto m
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cC
	if cC != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
m:
	if r == 0 {
		goto n
	}
	cD = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cD {
		goto n
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cE
	if cE != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
n:
	if n == 0 {
		goto o
	}
	cF = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cF {
		goto o
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cG
	if cG != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
o:
	if p == 0 {
		E = q
		goto b
	}
	cH = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cH {
		E = q
		goto b
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cI
	if cI != 0 {
		E = q
		goto b
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	E = q
	goto b
ap:
	ba = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ba
	df = m.G5
	if j == df {
		bb = m.G1
		*(*int32)(unsafe.Add(a, uint32(b))) = bb + 15672
		dg = m.G4
		dh = *(*int32)(unsafe.Add(a, uint32(dg)))
		di = m.Env.PyErr_Format(m, dh, bb+99830, b)
		a = m.M
		ac = ba
		ad = h
		goto l
	}
	bc = *(*int32)(unsafe.Add(a, uint32(j)+4))
	dj = m.G11
	dk = m.G1
	if bc == dj {
		goto as
	}
	bd = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[118])))
	dl = m.G33
	if bc != dl {
		goto at
	}
as:
	be = m.Env.PyDict_Size(m, j)
	a = m.M
	bf = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bf {
		X = j
		au = be
		av = 1
		goto E
	}
	bg = 1
	*(*int32)(unsafe.Add(a, uint32(j))) = bf + bg
	X = j
	au = be
	av = bg
E:
	if X != 0 {
		e = X
		bk = au
		bl = av
		goto F
	}
	ac = 0
	ad = h
	goto l
F:
	bm = 0
	f = bm
	g = bm
G:
	if bl == 0 {
		goto au
	}
	dp = m.Env.PyDict_Size(m, e)
	a = m.M
	if bk == dp {
		goto av
	}
	dq = m.G1
	dr = m.G6
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	m.Env.PyErr_SetString(m, ds, dq+37622)
	a = m.M
	bt = 0
	bu = -1
aw:
	C = bt
	D = 0
	Y = bu
p:
	switch Y + 1 {
	case 0:
		w = f
		Z = D
		x = g
		aa = C
		goto q
	case 1:
		b6 = C
		b7 = D
		goto H
	default:
		i = C
		l = D
	}
c:
	if g == 0 {
		goto r
	}
	bO = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bO {
		goto r
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bP
	if bP != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
r:
	if f == 0 {
		goto s
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bQ {
		goto s
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bR
	if bR != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
s:
	dL = m.G1
	bS = *(*int32)(unsafe.Add(a, uint32(dL)+uint32(_consts[119])))
	dM = *(*int32)(unsafe.Add(a, uint32(T)+4))
	bT = *(*int32)(unsafe.Add(a, uint32(dM)+72))
	if bT == 0 {
		goto ax
	}
	dN = m.T0[bT].(func(*base.Module, int32, int32) int32)(m, T, bS)
	a = m.M
	v = dN
ay:
	if v == 0 {
		goto az
	}
	bU = 0
	bV = m.Env.PySequence_Contains(m, v, i)
	a = m.M
	if bV < bU {
		bZ = v
		b0 = bU
		goto aA
	}
	bW = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bW {
		goto I
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bX
	if bX != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
I:
	if bV != 1 {
		f = l
		g = i
		goto G
	}
	dP = m.Env.PyDict_SetItem(m, h, i, l)
	a = m.M
	if dP == 0 {
		f = l
		g = i
		goto G
	}
az:
	bY = 0
	bZ = bY
	b0 = bY
aA:
	w = l
	Z = bZ
	x = i
	aa = b0
q:
	if x == 0 {
		goto t
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < b1 {
		goto t
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = b2
	if b2 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
t:
	if w == 0 {
		goto u
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < b3 {
		goto u
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = b4
	if b4 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
u:
	aJ = aa
	aK = e
	aL = Z
	aM = 36
	aN = d
	aO = h
aB:
	if aN == 0 {
		n = aJ
		o = aK
		p = aL
		q = aM
		r = aO
		goto h
	}
	J = aJ
	K = aK
	L = aL
	N = aM
	z = aN
	O = aO
	goto aq
J:
	e = t
	bk = 0
	bl = 0
	goto F
at:
	if bd == 0 {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = j
	ar = 0
	t = m.Env.PyObject_VectorcallMethod(m, bd, b+104, int32(-2147483647), ar)
	a = m.M
	if t == ar {
		ac = ar
		ad = h
		goto l
	}
	bh = *(*int32)(unsafe.Add(a, uint32(t)+4))
	dm = m.G32
	if bh == dm {
		goto J
	}
	dn = m.G31
	if bh == dn {
		goto J
	}
	as = m.Env.PyObject_GetIter(m, t)
	a = m.M
	at = 0
	bi = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bi {
		V = as
		W = at
		goto v
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bj
	if bj != 0 {
		V = as
		W = at
		goto v
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	V = as
	W = at
v:
	X = V
	au = W
	av = 0
	goto E
aC:
	do = m.Env.PyObject_GetIter(m, j)
	a = m.M
	V = do
	W = 0
	goto v
aD:
	cr = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cr {
		goto K
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = cs
	if cs != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
K:
	ct = m.G5
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < cu {
		F = ct
		goto A
	}
	cv = m.G5
	*(*int32)(unsafe.Add(a, uint32(cv))) = cu + 1
	F = cv
	goto A
H:
	b8 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < b8 {
		goto L
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = b9
	if b9 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
L:
	if g == 0 {
		goto w
	}
	ca = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ca {
		goto w
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cb
	if cb != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
w:
	if f == 0 {
		goto x
	}
	cc = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cc {
		goto x
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cd
	if cd != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
x:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = h
	ce = m.G1
	dQ = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = dQ
	y = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[121])))
	if y == 0 {
		cp = d
		cq = h
		goto aE
	}
	cf = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cf {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = cf + 1
aF:
	dR = m.G1
	dS = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[122])))
	ab = m.Env.PyObject_VectorcallMethod(m, dS, b+104, int32(-2147483647), y)
	a = m.M
	cg = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cg {
		goto M
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ch
	if ch != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
M:
	ci = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ci {
		goto N
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cj
	if cj != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
N:
	ck = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ck {
		goto O
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = cl
	if cl != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
O:
	cm = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cm {
		goto P
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cn
	if cn != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
P:
	if ab != 0 {
		goto aD
	}
	co = 0
	cp = co
	cq = co
aE:
	aJ = b6
	aK = 0
	aL = b7
	aM = 34
	aN = cp
	aO = cq
	goto aB
Q:
	b5 = 0
	b6 = b5
	b7 = b5
	goto H
i:
	dC = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dD = int32(*(*uint8)(unsafe.Add(a, uint32(dC)+87)))
	if dD&4 == 0 {
		goto aG
	}
	bx = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bx != 2 {
		goto aH
	}
	G = *(*int32)(unsafe.Add(a, uint32(c)+16))
	by = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < by {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = by + 1
aI:
	H = *(*int32)(unsafe.Add(a, uint32(c)+20))
	bz = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bz {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = bz + 1
aJ:
	bA = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bA {
		i = G
		l = H
		goto c
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bB
	if bB == 0 {
		bL = G
		bM = c
		bN = H
		goto R
	}
	i = G
	l = H
	goto c
S:
	*(*int32)(unsafe.Add(a, uint32(aE))) = bw + 1
	c = aE
	goto i
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aA + 1
	aD = *(*int32)(unsafe.Add(a, uint32(e+16+aA<<2)))
	bv = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741824 <= bv {
		c = aD
		goto i
	}
	bw = bv
	aE = aD
	goto S
au:
	bq = *(*int32)(unsafe.Add(a, uint32(e)+4))
	dw = m.G32
	if bq != dw {
		goto aL
	}
	aA = *(*int32)(unsafe.Add(a, uint32(b)+120))
	dx = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if aA < dx {
		goto aK
	}
	goto Q
av:
	dt = m.Env.PyDict_Next(m, e, b+120, b+104, b+124)
	a = m.M
	if dt == 0 {
		aw = 0
		C = aw
		D = aw
		Y = aw
		goto p
	}
	ax = *(*int32)(unsafe.Add(a, uint32(b)+104))
	bn = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < bn {
		ay = ax
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = bn + 1
	du = *(*int32)(unsafe.Add(a, uint32(b)+104))
	ay = du
aM:
	az = *(*int32)(unsafe.Add(a, uint32(b)+124))
	bo = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < bo {
		C = ay
		D = az
		Y = 1
		goto p
	}
	bp = 1
	*(*int32)(unsafe.Add(a, uint32(az))) = bo + bp
	dv = *(*int32)(unsafe.Add(a, uint32(b)+124))
	C = ay
	D = dv
	Y = bp
	goto p
aL:
	dy = m.G31
	if bq != dy {
		goto aN
	}
	aB = *(*int32)(unsafe.Add(a, uint32(b)+120))
	dz = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if dz <= aB {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aB + 1
	dA = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aC = *(*int32)(unsafe.Add(a, uint32(dA+aB<<2)))
	br = *(*int32)(unsafe.Add(a, uint32(aC)))
	if br < 1073741824 {
		bw = br
		aE = aC
		goto S
	}
	c = aC
	goto i
aN:
	bs = m.Env.PyIter_Next(m, e)
	a = m.M
	if bs != 0 {
		c = bs
		goto i
	}
	dB = Fn8203(m)
	a = m.M
	bt = 0
	bu = dB
	goto aw
R:
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
	i = bL
	l = bN
	goto c
aG:
	k = m.Env.PyObject_GetIter(m, c)
	a = m.M
	if k != 0 {
		goto aO
	}
	bD = 0
	aG = bD
	aH = c
	aI = bD
T:
	Fn8075(m, k)
	a = m.M
	Fn8075(m, aG)
	a = m.M
	Fn8075(m, aI)
	a = m.M
	Fn8075(m, aH)
	a = m.M
	w = f
	Z = 0
	x = g
	aa = 0
	goto q
aH:
	bC = 0
	if bx < bC {
		goto aP
	}
	Fn8204(m, c)
	a = m.M
aP:
	w = f
	Z = 0
	x = g
	aa = bC
	goto q
aQ:
	bJ = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bJ {
		i = u
		l = I
		goto c
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bK
	if bK != 0 {
		i = u
		l = I
		goto c
	}
	bL = u
	bM = k
	bN = I
	goto R
aO:
	bE = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bE {
		goto U
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bF
	if bF != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
U:
	dE = *(*int32)(unsafe.Add(a, uint32(k)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(dE)+112))
	u = m.T0[aF].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	if u != 0 {
		goto aR
	}
	bG = 0
aS:
	dF = Fn8203(m)
	a = m.M
	if dF != 0 {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bG
	bH = m.G1
	if u != 0 {
		goto aU
	}
	bI = 20997
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bH + bI
	dG = m.G26
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	dI = m.Env.PyErr_Format(m, dH, bH+42843, b+16)
	a = m.M
aT:
	aG = u
	aH = 0
	aI = 0
	goto T
aW:
	dJ = m.T0[aF].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	dK = Fn8205(m, dJ)
	a = m.M
	if dK == 0 {
		goto aQ
	}
	aG = u
	aH = 0
	aI = I
	goto T
aR:
	I = m.T0[aF].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	if I != 0 {
		goto aW
	}
	bG = 1
	goto aS
aU:
	bI = 100125
	goto aV
ax:
	dO = m.Env.PyObject_GetAttr(m, T, bS)
	a = m.M
	v = dO
	goto ay
}
func Fn9147(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cA, b, x, cB, Y, Z, aA, aa, aB, ab, aC, ac, aD, ad, aE, ae int32
	var aF, cC, cD, aG, cE, aH, cF, aI, y, aJ, cG, aK, cH, aL, z, aM int32
	var cI, aN, cJ, aO, A, aP, cK, aQ, cL, aR, B, cM, af, cN, d, C int32
	var aS, aT, D, aU, aV, aW, E, aX, aY, aZ, a0, F, a1, ag, ah, ai int32
	var aj, ak, a2, al, a3, cO, a4, cP, a5, am, cQ, a6, cR, a7, an, cS int32
	var a8, cT, a9, ao, cU, ba, cV, bb, r, cW, bc, bd, cX, cY, cZ, j int32
	var h, k, s, be, G, ap, aq, bf, c0, bg, bh, l, c1, c2, bi, bj int32
	var bk, bl, bm, c, bn, bo, bp, bq, br, c3, bs, c4, ar, bt, c5, c6 int32
	var c7, bu, H, bv, bw, t, c8, c9, da, db, p, as, at, bx, dc, au int32
	var by, bz, dd, av, de, u, bA, bB, df, dg, dh, bC, e, di, bD, dj int32
	var bE, dk, dl, g, I, bF, dm, dn, aw, ax, bG, bH, bI, bJ, f, i int32
	var bK, bL, do, dp, dq, n, bM, J, bN, bO, bP, bQ, bR, bS, bT, bU int32
	var bV, bW, bX, bY, bZ, b0, b1, b2, b3, b4, b5, v, b6, b7, q, o int32
	var b8, b9, K, ca, cb, L, cc, cd, N, ce, cf, O, cg, ch, P, ci int32
	var cj, Q, ck, cl, cm, R, dr, ds, dt, S, cn, co, T, cp, cq, U int32
	var cr, cs, V, ct, cu, W, cv, cw, X, cx, cy, cz, w int32
	var ay, du, dv, dw, az int64
	_, _, _, _ = cW, cZ, c1, dt
	cA = m.G0
	b = cA - 128
	m.G0 = b
	ay = 0
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ay
	x = m.G1
	cB = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cB
	du = *(*int64)(unsafe.Add(a, uint32(x)+uint32(_consts[124])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = du
	dv = *(*int64)(unsafe.Add(a, uint32(x)+uint32(_consts[125])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = dv
	dw = *(*int64)(unsafe.Add(a, uint32(x)+uint32(_consts[126])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dw
	if l3 == 0 {
		goto u
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if Y < 0 {
		goto e
	}
	if Y == 0 {
		goto u
	}
	switch l2 {
	case 0:
		goto v
	case 1:
		goto w
	case 2:
		goto x
	case 3:
		goto y
	case 4:
		goto z
	case 5:
		goto A
	case 6:
		goto S
	default:
	}
T:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = r + 59335
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r + 20997
	cW = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto U
	}
	bc = r + 4790
V:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bc
	if l2 < 2 {
		goto W
	}
	bd = 6
X:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bd
	cX = m.G15
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	cZ = m.Env.PyErr_Format(m, cY, r+99579, b)
	a = m.M
b:
	T = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if T == 0 {
		goto f
	}
	cp = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < cp {
		goto f
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = cq
	if cq != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
f:
	U = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if U == 0 {
		goto g
	}
	cr = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < cr {
		goto g
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = cs
	if cs != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
g:
	V = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if V == 0 {
		goto h
	}
	ct = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < ct {
		goto h
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = cu
	if cu != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
h:
	W = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if W == 0 {
		goto i
	}
	cv = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cv {
		goto i
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = cw
	if cw != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
i:
	X = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if X == 0 {
		goto j
	}
	cx = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cx {
		goto j
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = cy
	if cy != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
j:
	cz = m.G1
	Fn8917(m, cz+59307, 969, cz+2374)
	a = m.M
	w = 0
c:
	m.G0 = b + 128
	return w
e:
	S = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if S == 0 {
		goto b
	}
	cn = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cn {
		goto b
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = co
	if co != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	goto b
B:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = cm
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	R = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = R + 59335
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = R + 5543
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = R + 20997
	dr = m.G15
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	dt = m.Env.PyErr_Format(m, ds, R+99579, b+32)
	a = m.M
	goto e
a:
	be = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[127])))
	ap = *(*int32)(unsafe.Add(a, uint32(b)+100))
	aq = *(*int32)(unsafe.Add(a, uint32(b)+96))
	bf = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[128])))
	if bf < 1 {
		goto C
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(G)+16))
	if c0 != 28 {
		goto C
	}
	bg = m.G1
	bh = bf + -1
	*(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[128]))) = bh
	l = *(*int32)(unsafe.Add(a, uint32(bg+912356+bh<<2)+2492))
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = 0
	az = 0
	*(*int64)(unsafe.Add(a, uint32(l)+16)) = az
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = az
	*(*int64)(unsafe.Add(a, uint32(l))) = az
	c1 = m.Env.PyObject_Init(m, l, G)
	a = m.M
	m.Env.PyObject_GC_Track(m, l)
	a = m.M
	c = l
Y:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aq
	bn = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < bn {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = bn + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = ap
	bo = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < bo {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = bo + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = j
	bp = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bp {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = bp + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = k
	bq = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bq {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = bq + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = h
	br = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < br {
		bs = h
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = br + 1
	c3 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bs = c3
ad:
	c4 = m.G5
	if bs != c4 {
		goto k
	}
	ar = *(*int32)(unsafe.Add(a, uint32(c)+20))
	bt = *(*int32)(unsafe.Add(a, uint32(ar)))
	c5 = m.G5
	if 1073741823 < bt {
		bu = ar
		H = c5
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = bt + 1
	c6 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	c7 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bu = c6
	H = c7
ae:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bu
	bv = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bv {
		goto k
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bw
	if bw != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
k:
	t = m.G1
	c8 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[129])))
	c9 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[130])))
	da = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[131])))
	db = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[132])))
	p = Fn8912(m, t+793948, 0, c8, c, c9, da, db)
	a = m.M
	if p != 0 {
		goto af
	}
	as = c
	at = 975
D:
	bx = m.G1
	Fn8917(m, bx+59307, at, bx+2374)
	a = m.M
	q = as
	o = 0
l:
	b8 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < b8 {
		goto E
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = b9
	if b9 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
E:
	K = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if K == 0 {
		goto m
	}
	ca = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ca {
		goto m
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = cb
	if cb != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
m:
	L = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if L == 0 {
		goto n
	}
	cc = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < cc {
		goto n
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = cd
	if cd != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
n:
	N = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if N == 0 {
		goto o
	}
	ce = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ce {
		goto o
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = cf
	if cf != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
o:
	O = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if O == 0 {
		goto p
	}
	cg = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < cg {
		goto p
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = ch
	if ch != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
p:
	P = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if P == 0 {
		goto q
	}
	ci = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ci {
		goto q
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = cj
	if cj != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
q:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if Q == 0 {
		w = o
		goto c
	}
	ck = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ck {
		w = o
		goto c
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = cl
	if cl != 0 {
		w = o
		goto c
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	w = o
	goto c
u:
	d = 0
	switch l2 + -2 {
	case 0:
		ag = d
		ah = d
		ai = d
		aj = d
		goto F
	case 1:
		aY = d
		aZ = d
		a0 = d
		goto G
	case 2:
		aV = d
		aW = d
		goto H
	case 3:
		aT = d
		goto I
	case 4:
		goto ag
	default:
		goto T
	}
v:
	cC = m.G1
	cD = Fn9042(m, l3, l1+l2<<2, b+64, b+96, l2, Y, cC+59335)
	a = m.M
	if cD < 0 {
		goto e
	}
	aG = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aG != 0 {
		y = aG
		goto ah
	}
	cE = m.G10
	aH = *(*int32)(unsafe.Add(a, uint32(cE)))
	if 1073741823 < aH {
		goto ai
	}
	cF = m.G10
	*(*int32)(unsafe.Add(a, uint32(cF))) = aH + 1
ai:
	aI = m.G10
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aI
	y = aI
ah:
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aJ != 0 {
		z = aJ
		goto aj
	}
	cG = m.G10
	aK = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741823 < aK {
		goto ak
	}
	cH = m.G10
	*(*int32)(unsafe.Add(a, uint32(cH))) = aK + 1
ak:
	aL = m.G10
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aL
	z = aL
aj:
	aM = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if aM != 0 {
		A = aM
		goto al
	}
	cI = m.G5
	aN = *(*int32)(unsafe.Add(a, uint32(cI)))
	if 1073741823 < aN {
		goto am
	}
	cJ = m.G5
	*(*int32)(unsafe.Add(a, uint32(cJ))) = aN + 1
am:
	aO = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aO
	A = aO
al:
	aP = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if aP != 0 {
		B = aP
		goto an
	}
	cK = m.G5
	aQ = *(*int32)(unsafe.Add(a, uint32(cK)))
	if 1073741823 < aQ {
		goto ao
	}
	cL = m.G5
	*(*int32)(unsafe.Add(a, uint32(cL))) = aQ + 1
ao:
	aR = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aR
	B = aR
an:
	if 1 < uint32(l2) {
		j = y
		h = B
		k = z
		s = A
		goto a
	}
	cM = *(*int32)(unsafe.Add(a, uint32(b+96+l2<<2)))
	if cM == 0 {
		cm = l2
		goto B
	}
	af = l2 + 1
	if af == 2 {
		j = y
		h = B
		k = z
		s = A
		goto a
	}
	cN = *(*int32)(unsafe.Add(a, uint32(b+96+af<<2)))
	if cN == 0 {
		cm = af
		goto B
	}
	j = y
	h = B
	k = z
	s = A
	goto a
w:
	ae = *(*int32)(unsafe.Add(a, uint32(l1)))
	aF = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < aF {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = aF + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ae
	goto v
x:
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < aE {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = aE + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ad
	goto w
y:
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aD = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < aD {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = aD + 1
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ac
	goto x
z:
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aC = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < aC {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = aC + 1
as:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ab
	goto y
A:
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aB = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < aB {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = aB + 1
at:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aa
	goto z
S:
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	aA = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < aA {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = aA + 1
au:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = Z
	goto A
F:
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a2 = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < a2 {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = a2 + 1
av:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ak
	al = *(*int32)(unsafe.Add(a, uint32(l1)))
	a3 = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < a3 {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = a3 + 1
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = al
	if ag != 0 {
		am = ag
		goto ax
	}
	cO = m.G10
	a4 = *(*int32)(unsafe.Add(a, uint32(cO)))
	if 1073741823 < a4 {
		goto ay
	}
	cP = m.G10
	*(*int32)(unsafe.Add(a, uint32(cP))) = a4 + 1
ay:
	a5 = m.G10
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = a5
	am = a5
ax:
	if ai != 0 {
		an = ai
		goto az
	}
	cQ = m.G10
	a6 = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if 1073741823 < a6 {
		goto aA
	}
	cR = m.G10
	*(*int32)(unsafe.Add(a, uint32(cR))) = a6 + 1
aA:
	a7 = m.G10
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = a7
	an = a7
az:
	if aj != 0 {
		ao = aj
		goto aB
	}
	cS = m.G5
	a8 = *(*int32)(unsafe.Add(a, uint32(cS)))
	if 1073741823 < a8 {
		goto aC
	}
	cT = m.G5
	*(*int32)(unsafe.Add(a, uint32(cT))) = a8 + 1
aC:
	a9 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = a9
	ao = a9
aB:
	if ah != 0 {
		j = am
		h = ah
		k = an
		s = ao
		goto a
	}
	cU = m.G5
	ba = *(*int32)(unsafe.Add(a, uint32(cU)))
	if 1073741823 < ba {
		goto aD
	}
	cV = m.G5
	*(*int32)(unsafe.Add(a, uint32(cV))) = ba + 1
aD:
	bb = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bb
	j = am
	h = bb
	k = an
	s = ao
	goto a
G:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	a1 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < a1 {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = a1 + 1
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = F
	ag = F
	ah = aY
	ai = a0
	aj = aZ
	goto F
H:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aX = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aX {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = aX + 1
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = E
	aY = aV
	aZ = aW
	a0 = E
	goto G
I:
	D = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aU = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aU {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = aU + 1
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = D
	aV = aT
	aW = D
	goto H
ag:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	aS = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aS {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = aS + 1
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = C
	aT = C
	goto I
U:
	bc = r + 5543
	goto V
W:
	bd = 2
	goto X
af:
	dc = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[133])))
	*(*int32)(unsafe.Add(a, uint32(p)+64)) = au
	by = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < by {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = by + 1
aI:
	bz = m.G1
	dd = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[131])))
	av = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[134])))
	de = *(*int32)(unsafe.Add(a, uint32(av)+12))
	u = m.Env.X_PyDict_GetItem_KnownHash(m, dd, av, de)
	a = m.M
	if u == 0 {
		goto aJ
	}
	bA = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bA {
		e = u
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = bA + 1
	e = u
J:
	di = m.G1
	bD = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[135])))
	dj = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bE = *(*int32)(unsafe.Add(a, uint32(dj)+72))
	if bE == 0 {
		goto aK
	}
	dk = m.T0[bE].(func(*base.Module, int32, int32) int32)(m, e, bD)
	a = m.M
	g = dk
aL:
	I = *(*int32)(unsafe.Add(a, uint32(e)))
	if g == 0 {
		goto aM
	}
	if 1073741823 < I {
		goto K
	}
	bF = I + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bF
	if bF != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
K:
	dm = *(*int32)(unsafe.Add(a, uint32(g)+4))
	dn = m.G23
	if dm == dn {
		goto aN
	}
	f = 0
	i = g
	bK = -2147483647
	bL = b + 64 | 4
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f
	do = m.G9
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = do
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = p
	dp = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dp
	dq = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[136])))
	if n == 0 {
		goto aP
	}
	bM = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bM {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = bM + 1
aQ:
	J = m.Env.PyObject_Vectorcall(m, i, bL, bK, n)
	a = m.M
	if f == 0 {
		goto r
	}
	bN = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bN {
		goto r
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bO
	if bO != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
r:
	bP = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bP {
		goto L
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bQ
	if bQ != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
L:
	bR = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bR {
		goto M
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bS
	if bS != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
M:
	if J == 0 {
		goto d
	}
	bT = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bT {
		goto N
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bU
	if bU != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
N:
	bV = m.G5
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < bW {
		v = bV
		goto O
	}
	bX = m.G5
	*(*int32)(unsafe.Add(a, uint32(bX))) = bW + 1
	v = bX
O:
	b6 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < b6 {
		q = c
		o = v
		goto l
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = b7
	if b7 != 0 {
		q = c
		o = v
		goto l
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	q = c
	o = v
	goto l
C:
	c2 = *(*int32)(unsafe.Add(a, uint32(G)+152))
	bi = m.T0[c2].(func(*base.Module, int32, int32) int32)(m, G, 0)
	a = m.M
	if bi != 0 {
		c = bi
		goto Y
	}
	bj = 969
	bk = m.G5
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < bl {
		as = bk
		at = bj
		goto D
	}
	bm = m.G5
	*(*int32)(unsafe.Add(a, uint32(bm))) = bl + 1
	as = bm
	at = bj
	goto D
s:
	v = 0
	goto O
P:
	b5 = m.G1
	Fn8917(m, b5+59307, 1035, b5+2374)
	a = m.M
	goto s
aJ:
	bB = m.Env.PyErr_Occurred(m)
	a = m.M
	if bB == 0 {
		goto aR
	}
	df = m.G18
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	dh = m.Env.PyErr_GivenExceptionMatches(m, bB, dg)
	a = m.M
	if dh == 0 {
		goto P
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aR:
	bC = Fn8930(m, av)
	a = m.M
	if bC == 0 {
		goto P
	}
	e = bC
	goto J
aK:
	dl = m.Env.PyObject_GetAttr(m, e, bD)
	a = m.M
	g = dl
	goto aL
aM:
	if 1073741823 < I {
		goto Q
	}
	b3 = I + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = b3
	if b3 != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
Q:
	b4 = m.G1
	Fn8917(m, b4+59307, 1035, b4+2374)
	a = m.M
	goto s
aN:
	aw = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ax = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bG = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < bG {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = bG + 1
aS:
	bH = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < bH {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = bH + 1
aT:
	bI = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bI {
		goto R
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bJ
	if bJ != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
R:
	f = ax
	i = aw
	bK = 2
	bL = b + 64
	goto aO
d:
	b2 = m.G1
	Fn8917(m, b2+59307, 1035, b2+2374)
	a = m.M
	goto s
aP:
	if f == 0 {
		goto t
	}
	bY = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bY {
		goto t
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bZ
	if bZ != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
t:
	b0 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < b0 {
		goto d
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = b1
	if b1 != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto d
}
func Fn10118(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var H, cE, b, aG, ah, ai, aH, aj, aI, ak, aJ, al, cF, cG, aK, cH int32
	var I, aL, am, aM, cI, J, aN, an, cJ, K, cK, cL, cM, L, aO, aP int32
	var N, aQ, aR, O, aS, ao, ap, aq, aT, cN, P, aU, ar, cO, Q, aV int32
	var y, z, aW, R, k, aX, cP, aY, aZ, B, cQ, A, cR, a0, a1, a2 int32
	var cS, cT, cU, S, a3, a4, T, a5, a6, a7, cV, a8, a9, ba, bb, bc int32
	var d, bd, be, cW, bf, cX, bg, cY, cZ, h, bh, U, bi, c0, bj, bk int32
	var t, c1, c2, bl, bm, bn, bo, o, bp, bq, c3, C, c4, c5, c6, c7 int32
	var c8, i, br, bs, c9, da, bt, D, bu, as, bv, bw, bx, by, db, V int32
	var at, bz, e, dc, bA, dd, de, au, bB, df, dg, dh, di, av, bC, j int32
	var bD, bE, bF, bG, u, dj, aw, v, dk, bH, ax, bI, ay, bJ, dl, w int32
	var c, f, dm, bK, dn, bL, do, dp, l, dq, bM, dr, bN, ds, dt, bO int32
	var W, bP, bQ, bR, bS, bT, bU, bV, bW, E, du, x, p, dv, bX, dw int32
	var dx, dy, dz, dA, az, bY, bZ, aA, dB, b0, aB, b1, dC, dD, aC, dE int32
	var X, b2, Y, b3, b4, b5, Z, b6, b7, b8, b9, ca, cb, cc, aa, cd int32
	var ce, cf, cg, ch, ci, cj, dF, ck, cl, ab, aD, cm, ac, q, r, cn int32
	var co, cp, cq, cr, cs, ct, aE, aF, cu, s, n, g, cv, cw, ad, cx int32
	var cy, ae, cz, cA, af, cB, cC, F, G int32
	var dG, dH, cD, ag int64
	_, _, _, _, _ = cM, cQ, cR, cU, c1
	H = 0
	cE = m.G0
	b = cE - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	aG = m.G1
	dG = *(*int64)(unsafe.Add(a, uint32(aG)+uint32(_consts[137])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = dG
	dH = *(*int64)(unsafe.Add(a, uint32(aG)+uint32(_consts[138])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dH
	if l3 == H {
		goto C
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ah < 0 {
		goto k
	}
	if ah == 0 {
		goto C
	}
	switch l2 {
	case 0:
		goto D
	case 1:
		goto E
	case 2:
		goto F
	case 3:
		goto W
	default:
	}
X:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	A = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = A + 59953
	cR = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto Y
	}
	a0 = A + 4790
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = a0
	if l2 < 1 {
		goto aa
	}
	a1 = 3
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = a1
	if l2 < 1 {
		goto ac
	}
	a2 = A + 20997
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = a2
	cS = m.G15
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	cU = m.Env.PyErr_Format(m, cT, A+99579, b)
	a = m.M
c:
	S = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if S == 0 {
		goto l
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < a3 {
		goto l
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = a4
	if a4 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
l:
	T = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if T == 0 {
		goto m
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < a5 {
		goto m
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = a6
	if a6 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
m:
	a7 = m.G1
	Fn9973(m, a7+59910, 148, a7+2323)
	a = m.M
	F = 0
	G = b
d:
	m.G0 = G + 96
	return F
a:
	cv = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cv {
		goto G
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cw
	if cw != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
G:
	ad = *(*int32)(unsafe.Add(a, uint32(g)+80))
	if ad == 0 {
		goto n
	}
	cx = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cx {
		goto n
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = cy
	if cy != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
n:
	ae = *(*int32)(unsafe.Add(a, uint32(g)+84))
	if ae == 0 {
		goto o
	}
	cz = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cz {
		goto o
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = cA
	if cA != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
o:
	af = *(*int32)(unsafe.Add(a, uint32(g)+88))
	if af == 0 {
		F = n
		G = g
		goto d
	}
	cB = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < cB {
		F = n
		G = g
		goto d
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = cC
	if cC != 0 {
		F = n
		G = g
		goto d
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
	F = n
	G = g
	goto d
p:
	cu = m.G1
	Fn9973(m, cu+59910, aF, cu+2323)
	a = m.M
	s = aE
	n = 0
	g = b
	goto a
H:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = y
	bd = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bd {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = bd + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = z
	be = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < be {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = be + 1
af:
	cW = m.G1
	bf = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[139])))
	cX = *(*int32)(unsafe.Add(a, uint32(k)+4))
	bg = *(*int32)(unsafe.Add(a, uint32(cX)+72))
	if bg == 0 {
		goto ag
	}
	cY = m.T0[bg].(func(*base.Module, int32, int32) int32)(m, k, bf)
	a = m.M
	h = cY
ah:
	if h != 0 {
		goto ai
	}
	aE = d
	aF = 149
	goto p
I:
	cV = *(*int32)(unsafe.Add(a, uint32(R)+152))
	a8 = m.T0[cV].(func(*base.Module, int32, int32) int32)(m, R, 0)
	a = m.M
	if a8 != 0 {
		d = a8
		goto H
	}
	a9 = 148
	ba = m.G5
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < bb {
		aE = ba
		aF = a9
		goto p
	}
	bc = m.G5
	*(*int32)(unsafe.Add(a, uint32(bc))) = bb + 1
	aE = bc
	aF = a9
	goto p
e:
	aW = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[140])))
	k = *(*int32)(unsafe.Add(a, uint32(b)+80))
	aX = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[141])))
	if aX < 1 {
		goto I
	}
	cP = *(*int32)(unsafe.Add(a, uint32(R)+16))
	if cP != 16 {
		goto I
	}
	aY = m.G1
	aZ = aX + -1
	*(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[141]))) = aZ
	B = *(*int32)(unsafe.Add(a, uint32(aY+922708+aZ<<2)+2976))
	cD = 0
	*(*int64)(unsafe.Add(a, uint32(B)+8)) = cD
	*(*int64)(unsafe.Add(a, uint32(B))) = cD
	cQ = m.Env.PyObject_Init(m, B, R)
	a = m.M
	m.Env.PyObject_GC_Track(m, B)
	a = m.M
	d = B
	goto H
C:
	switch l2 + -1 {
	case 0:
		ao = 0
		ap = H
		goto J
	case 1:
		aR = H
		goto K
	case 2:
		goto aj
	default:
		goto X
	}
k:
	L = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if L == 0 {
		goto c
	}
	aO = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < aO {
		goto c
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = aP
	if aP != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	goto c
D:
	al = 0
	cF = m.G1
	cG = Fn10103(m, l3, l1+l2<<2, b+64, al, b+80, l2, ah, cF+59953, al)
	a = m.M
	if cG < al {
		goto k
	}
	aK = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if aK != 0 {
		am = aK
		goto ak
	}
	cH = m.G1
	I = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[142])))
	aL = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aL {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = aL + 1
al:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = I
	am = I
ak:
	aM = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if aM != 0 {
		an = aM
		goto am
	}
	cI = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[143])))
	aN = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < aN {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = aN + 1
an:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = J
	an = J
am:
	if l2 != 0 {
		y = am
		z = an
		goto e
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if cJ != 0 {
		y = am
		z = an
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	K = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = K + 59953
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = K + 5543
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = K + 100125
	cK = m.G15
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	cM = m.Env.PyErr_Format(m, cL, K+99579, b+32)
	a = m.M
	goto k
E:
	ak = *(*int32)(unsafe.Add(a, uint32(l1)))
	aJ = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < aJ {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = aJ + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ak
	goto D
F:
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < aI {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = aI + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aj
	goto E
W:
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aH = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < aH {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = aH + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ai
	goto F
J:
	aq = *(*int32)(unsafe.Add(a, uint32(l1)))
	aT = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < aT {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = aT + 1
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aq
	if ao != 0 {
		ar = ao
		goto as
	}
	cN = m.G1
	P = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[142])))
	aU = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < aU {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = aU + 1
at:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = P
	ar = P
as:
	if ap != 0 {
		y = ar
		z = ap
		goto e
	}
	cO = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[143])))
	aV = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < aV {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = aV + 1
au:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = Q
	y = ar
	z = Q
	goto e
K:
	O = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aS = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < aS {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = aS + 1
av:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = O
	ao = O
	ap = aR
	goto J
aj:
	N = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aQ = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < aQ {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = aQ + 1
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = N
	aR = N
	goto K
Y:
	a0 = A + 5543
	goto Z
aa:
	a1 = 1
	goto ab
ac:
	a2 = A + 100125
	goto ad
ag:
	cZ = m.Env.PyObject_GetAttr(m, k, bf)
	a = m.M
	h = cZ
	goto ah
ai:
	bh = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[144])))
	bi = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[145])))
	if bi < 1 {
		goto L
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(U)+16))
	if c0 != 32 {
		goto L
	}
	bj = m.G1
	bk = bi + -1
	*(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[145]))) = bk
	t = *(*int32)(unsafe.Add(a, uint32(bj+922708+bk<<2)+3012))
	ag = 0
	*(*int64)(unsafe.Add(a, uint32(t)+24)) = ag
	*(*int64)(unsafe.Add(a, uint32(t)+16)) = ag
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = ag
	*(*int64)(unsafe.Add(a, uint32(t))) = ag
	c1 = m.Env.PyObject_Init(m, t, U)
	a = m.M
	m.Env.PyObject_GC_Track(m, t)
	a = m.M
	o = t
ax:
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = d
	bp = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bp {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bp + 1
ay:
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = k
	bq = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bq {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = bq + 1
az:
	c3 = m.G2
	C = m.G1
	c4 = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[146])))
	c5 = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[147])))
	c6 = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[148])))
	c7 = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[149])))
	c8 = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[150])))
	i = Fn10112(m, c4, c3+5555, c5, o, c6, c7, c8)
	a = m.M
	if i == 0 {
		D = o
		goto q
	}
	br = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < br {
		goto M
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bs
	if bs != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
M:
	c9 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	da = m.G32
	if c9 != da {
		goto aA
	}
	bt = *(*int32)(unsafe.Add(a, uint32(i)))
	if bt <= 1073741823 {
		goto aB
	}
	e = i
r:
	dc = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bA = *(*int32)(unsafe.Add(a, uint32(dc)+64))
	if bA == 0 {
		goto aC
	}
	dd = m.G1
	de = m.Env.Py_EnterRecursiveCall(m, dd+10430)
	a = m.M
	if de == 0 {
		goto aD
	}
	q = e
	r = 0
f:
	cn = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cn {
		goto N
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = co
	if co != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
N:
	if r == 0 {
		goto s
	}
	cp = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cp {
		goto s
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cq
	if cq != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
s:
	if q == 0 {
		goto t
	}
	cr = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cr {
		goto t
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cs
	if cs != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
t:
	ct = m.G1
	Fn9973(m, ct+59910, 149, ct+2323)
	a = m.M
	s = d
	n = 0
	g = b
	goto a
g:
	q = 0
	r = ac
	goto f
O:
	if 1073741823 < at {
		e = V
		goto r
	}
	bz = at + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bz
	if bz != 0 {
		e = V
		goto r
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	e = V
	goto r
aA:
	by = m.Env.PySequence_Tuple(m, i)
	a = m.M
	if by == 0 {
		ac = i
		goto g
	}
	db = *(*int32)(unsafe.Add(a, uint32(i)))
	V = by
	at = db
	goto O
aB:
	bx = bt + 1
	*(*int32)(unsafe.Add(a, uint32(i))) = bx
	V = i
	at = bx
	goto O
q:
	bu = m.G1
	Fn9973(m, bu+24784, 149, bu+2323)
	a = m.M
	as = 0
	bv = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bv {
		ac = as
		goto g
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bw
	if bw != 0 {
		ac = as
		goto g
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	ac = as
	goto g
L:
	c2 = *(*int32)(unsafe.Add(a, uint32(U)+152))
	bl = m.T0[c2].(func(*base.Module, int32, int32) int32)(m, U, 0)
	a = m.M
	if bl != 0 {
		o = bl
		goto ax
	}
	bm = m.G5
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < bn {
		D = bm
		goto q
	}
	bo = m.G5
	*(*int32)(unsafe.Add(a, uint32(bo))) = bn + 1
	D = bo
	goto q
P:
	bD = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bD {
		goto Q
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bE
	if bE != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
Q:
	bF = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bF {
		goto R
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bG
	if bG != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
R:
	u = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	dj = *(*int32)(unsafe.Add(a, uint32(u)+92))
	aw = dj
aE:
	v = *(*int32)(unsafe.Add(a, uint32(aw)))
	if v == 0 {
		goto aF
	}
	dk = m.G5
	if v != dk {
		goto aG
	}
aF:
	bH = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	if bH != 0 {
		aw = bH
		goto aE
	}
	ax = 0
	w = ax
	c = ax
	f = ax
aH:
	dm = m.G1
	bK = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[151])))
	dn = *(*int32)(unsafe.Add(a, uint32(k)+4))
	bL = *(*int32)(unsafe.Add(a, uint32(dn)+72))
	if bL == 0 {
		goto aI
	}
	do = m.T0[bL].(func(*base.Module, int32, int32) int32)(m, k, bK)
	a = m.M
	l = do
aJ:
	if l == 0 {
		goto h
	}
	dq = m.G1
	bM = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[151])))
	dr = *(*int32)(unsafe.Add(a, uint32(j)+4))
	bN = *(*int32)(unsafe.Add(a, uint32(dr)+76))
	if bN == 0 {
		goto aK
	}
	ds = m.T0[bN].(func(*base.Module, int32, int32, int32) int32)(m, j, bM, l)
	a = m.M
	bO = ds
aL:
	W = *(*int32)(unsafe.Add(a, uint32(l)))
	if bO < 0 {
		goto aM
	}
	if 1073741823 < W {
		goto S
	}
	bP = W + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bP
	if bP != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
S:
	if c == 0 {
		goto u
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bQ {
		goto u
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bR
	if bR != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
u:
	if w == 0 {
		goto v
	}
	bS = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bS {
		goto v
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bT
	if bT != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
v:
	if f == 0 {
		goto b
	}
	bU = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bU {
		goto b
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bV
	if bV != 0 {
		goto b
	}
aN:
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
b:
	ck = *(*int32)(unsafe.Add(a, uint32(j)))
	if ck <= 1073741823 {
		goto aO
	}
	s = d
	n = j
	g = b
	goto a
aC:
	av = 0
	bC = m.Env.PyObject_Call(m, h, e, av)
	a = m.M
	if bC == av {
		q = e
		r = av
		goto f
	}
	j = bC
	goto P
aD:
	au = 0
	bB = m.T0[bA].(func(*base.Module, int32, int32, int32) int32)(m, h, e, au)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if bB != 0 {
		j = bB
		goto P
	}
	df = m.Env.PyErr_Occurred(m)
	a = m.M
	if df != 0 {
		q = e
		r = au
		goto f
	}
	dg = m.G1
	dh = m.G19
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	m.Env.PyErr_SetString(m, di, dg+41256)
	a = m.M
	q = e
	r = au
	goto f
aG:
	bI = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bI {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = bI + 1
aP:
	ay = *(*int32)(unsafe.Add(a, uint32(v)+4))
	bJ = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < bJ {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = bJ + 1
aQ:
	dl = m.Env.PyException_GetTraceback(m, v)
	a = m.M
	w = v
	c = ay
	f = dl
	goto aH
aI:
	dp = m.Env.PyObject_GetAttr(m, k, bK)
	a = m.M
	l = dp
	goto aJ
T:
	if 1073741823 < aD {
		s = d
		n = ab
		g = b
		goto a
	}
	cm = aD + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cm
	if cm != 0 {
		s = d
		n = ab
		g = b
		goto a
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	s = d
	n = ab
	g = b
	goto a
h:
	E = *(*int32)(unsafe.Add(a, uint32(u)+88))
	du = m.G4
	if E == 0 {
		goto i
	}
	x = *(*int32)(unsafe.Add(a, uint32(E)+4))
	p = *(*int32)(unsafe.Add(a, uint32(du)))
	if x != p {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(u)+88)) = 0
	Y = E
aS:
	b3 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < b3 {
		goto w
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = b4
	if b4 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
w:
	b5 = *(*int32)(unsafe.Add(a, uint32(u)+92))
	Z = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = w
	if Z == 0 {
		goto x
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < b6 {
		goto x
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = b7
	if b7 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
x:
	if c == 0 {
		goto y
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < b8 {
		goto y
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = b9
	if b9 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
y:
	if f == 0 {
		goto b
	}
	ca = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ca {
		goto b
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cb
	if cb == 0 {
		goto aN
	}
	goto b
aK:
	dt = m.Env.PyObject_SetAttr(m, j, bM, l)
	a = m.M
	bO = dt
	goto aL
aM:
	if 1073741823 < W {
		goto h
	}
	bW = W + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bW
	if bW != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto h
i:
	cc = *(*int32)(unsafe.Add(a, uint32(u)+92))
	aa = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = w
	if aa == 0 {
		goto z
	}
	cd = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cd {
		goto z
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = ce
	if ce != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
z:
	if c == 0 {
		goto A
	}
	cf = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cf {
		goto A
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cg
	if cg != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
A:
	if f == 0 {
		goto B
	}
	ch = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ch {
		goto B
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ci
	if ci != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
B:
	cj = m.G1
	Fn9973(m, cj+59910, 153, cj+2323)
	a = m.M
	dF = *(*int32)(unsafe.Add(a, uint32(j)))
	ab = 0
	aD = dF
	goto T
aR:
	dv = *(*int32)(unsafe.Add(a, uint32(p)+4))
	bX = *(*int32)(unsafe.Add(a, uint32(dv)+84))
	if bX&67108864 == 0 {
		goto aT
	}
	dw = Fn10120(m, x, p)
	a = m.M
	aC = dw
U:
	if aC == 0 {
		goto i
	}
	dE = *(*int32)(unsafe.Add(a, uint32(u)+88))
	X = dE
V:
	b2 = 0
	*(*int32)(unsafe.Add(a, uint32(u)+88)) = b2
	if X == b2 {
		goto w
	}
	Y = X
	goto aS
aT:
	dx = *(*int32)(unsafe.Add(a, uint32(x)+4))
	dy = *(*int32)(unsafe.Add(a, uint32(dx)+84))
	if -1 < dy {
		goto j
	}
	if -1 < bX {
		goto j
	}
	dz = *(*int32)(unsafe.Add(a, uint32(x)+84))
	if dz&1073741824 == 0 {
		goto j
	}
	dA = int32(*(*uint8)(unsafe.Add(a, uint32(p)+87)))
	if dA&64 == 0 {
		goto j
	}
	az = *(*int32)(unsafe.Add(a, uint32(x)+172))
	if az == 0 {
		goto aU
	}
	bY = *(*int32)(unsafe.Add(a, uint32(az)+8))
	if bY < 1 {
		goto i
	}
	bZ = bY
	aA = az + 16
aV:
	dB = *(*int32)(unsafe.Add(a, uint32(aA)))
	if dB == p {
		X = E
		goto V
	}
	b0 = bZ + -1
	if b0 == 0 {
		goto i
	}
	bZ = b0
	aA = aA + 4
	goto aV
j:
	dD = m.Env.PyErr_GivenExceptionMatches(m, x, p)
	a = m.M
	aC = dD
	goto U
aU:
	aB = x
aW:
	if aB == 0 {
		goto aX
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(aB)+128))
	if b1 != p {
		aB = b1
		goto aW
	}
	X = E
	goto V
aX:
	dC = m.G21
	aC = base.B2i32(p == dC)
	goto U
aO:
	cl = ck + 1
	*(*int32)(unsafe.Add(a, uint32(j))) = cl
	ab = j
	aD = cl
	goto T
}
func Fn10124(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var H, cE, b, aG, ah, ai, aH, aj, aI, ak, aJ, al, cF, cG, aK, cH int32
	var I, aL, am, aM, cI, J, aN, an, cJ, K, cK, cL, cM, L, aO, aP int32
	var N, aQ, aR, O, aS, ao, ap, aq, aT, cN, P, aU, ar, cO, Q, aV int32
	var y, z, aW, R, k, aX, cP, aY, aZ, B, cQ, A, cR, a0, a1, a2 int32
	var cS, cT, cU, S, a3, a4, T, a5, a6, a7, cV, a8, a9, ba, bb, bc int32
	var d, bd, be, cW, bf, cX, bg, cY, cZ, h, bh, U, bi, c0, bj, bk int32
	var t, c1, c2, bl, bm, bn, bo, o, bp, bq, c3, C, c4, c5, c6, c7 int32
	var c8, i, br, bs, c9, da, bt, D, bu, as, bv, bw, bx, by, db, V int32
	var at, bz, e, dc, bA, dd, de, au, bB, df, dg, dh, di, av, bC, j int32
	var bD, bE, bF, bG, u, dj, aw, v, dk, bH, ax, bI, ay, bJ, dl, w int32
	var c, f, dm, bK, dn, bL, do, dp, l, dq, bM, dr, bN, ds, dt, bO int32
	var W, bP, bQ, bR, bS, bT, bU, bV, bW, E, du, x, p, dv, bX, dw int32
	var dx, dy, dz, dA, az, bY, bZ, aA, dB, b0, aB, b1, dC, dD, aC, dE int32
	var X, b2, Y, b3, b4, b5, Z, b6, b7, b8, b9, ca, cb, cc, aa, cd int32
	var ce, cf, cg, ch, ci, cj, dF, ck, cl, ab, aD, cm, ac, q, r, cn int32
	var co, cp, cq, cr, cs, ct, aE, aF, cu, s, n, g, cv, cw, ad, cx int32
	var cy, ae, cz, cA, af, cB, cC, F, G int32
	var dG, dH, cD, ag int64
	_, _, _, _, _ = cM, cQ, cR, cU, c1
	H = 0
	cE = m.G0
	b = cE - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	aG = m.G1
	dG = *(*int64)(unsafe.Add(a, uint32(aG)+uint32(_consts[137])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = dG
	dH = *(*int64)(unsafe.Add(a, uint32(aG)+uint32(_consts[138])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dH
	if l3 == H {
		goto C
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ah < 0 {
		goto k
	}
	if ah == 0 {
		goto C
	}
	switch l2 {
	case 0:
		goto D
	case 1:
		goto E
	case 2:
		goto F
	case 3:
		goto W
	default:
	}
X:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	A = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = A + 60086
	cR = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto Y
	}
	a0 = A + 4790
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = a0
	if l2 < 1 {
		goto aa
	}
	a1 = 3
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = a1
	if l2 < 1 {
		goto ac
	}
	a2 = A + 20997
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = a2
	cS = m.G15
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	cU = m.Env.PyErr_Format(m, cT, A+99579, b)
	a = m.M
c:
	S = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if S == 0 {
		goto l
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < a3 {
		goto l
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = a4
	if a4 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
l:
	T = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if T == 0 {
		goto m
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < a5 {
		goto m
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = a6
	if a6 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
m:
	a7 = m.G1
	Fn9973(m, a7+60041, 163, a7+2323)
	a = m.M
	F = 0
	G = b
d:
	m.G0 = G + 96
	return F
a:
	cv = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cv {
		goto G
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cw
	if cw != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
G:
	ad = *(*int32)(unsafe.Add(a, uint32(g)+80))
	if ad == 0 {
		goto n
	}
	cx = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cx {
		goto n
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = cy
	if cy != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
n:
	ae = *(*int32)(unsafe.Add(a, uint32(g)+84))
	if ae == 0 {
		goto o
	}
	cz = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cz {
		goto o
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = cA
	if cA != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
o:
	af = *(*int32)(unsafe.Add(a, uint32(g)+88))
	if af == 0 {
		F = n
		G = g
		goto d
	}
	cB = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < cB {
		F = n
		G = g
		goto d
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = cC
	if cC != 0 {
		F = n
		G = g
		goto d
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
	F = n
	G = g
	goto d
p:
	cu = m.G1
	Fn9973(m, cu+60041, aF, cu+2323)
	a = m.M
	s = aE
	n = 0
	g = b
	goto a
H:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = y
	bd = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bd {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = bd + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = z
	be = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < be {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = be + 1
af:
	cW = m.G1
	bf = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[152])))
	cX = *(*int32)(unsafe.Add(a, uint32(k)+4))
	bg = *(*int32)(unsafe.Add(a, uint32(cX)+72))
	if bg == 0 {
		goto ag
	}
	cY = m.T0[bg].(func(*base.Module, int32, int32) int32)(m, k, bf)
	a = m.M
	h = cY
ah:
	if h != 0 {
		goto ai
	}
	aE = d
	aF = 164
	goto p
I:
	cV = *(*int32)(unsafe.Add(a, uint32(R)+152))
	a8 = m.T0[cV].(func(*base.Module, int32, int32) int32)(m, R, 0)
	a = m.M
	if a8 != 0 {
		d = a8
		goto H
	}
	a9 = 163
	ba = m.G5
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < bb {
		aE = ba
		aF = a9
		goto p
	}
	bc = m.G5
	*(*int32)(unsafe.Add(a, uint32(bc))) = bb + 1
	aE = bc
	aF = a9
	goto p
e:
	aW = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[153])))
	k = *(*int32)(unsafe.Add(a, uint32(b)+80))
	aX = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[154])))
	if aX < 1 {
		goto I
	}
	cP = *(*int32)(unsafe.Add(a, uint32(R)+16))
	if cP != 16 {
		goto I
	}
	aY = m.G1
	aZ = aX + -1
	*(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[154]))) = aZ
	B = *(*int32)(unsafe.Add(a, uint32(aY+922708+aZ<<2)+3048))
	cD = 0
	*(*int64)(unsafe.Add(a, uint32(B)+8)) = cD
	*(*int64)(unsafe.Add(a, uint32(B))) = cD
	cQ = m.Env.PyObject_Init(m, B, R)
	a = m.M
	m.Env.PyObject_GC_Track(m, B)
	a = m.M
	d = B
	goto H
C:
	switch l2 + -1 {
	case 0:
		ao = 0
		ap = H
		goto J
	case 1:
		aR = H
		goto K
	case 2:
		goto aj
	default:
		goto X
	}
k:
	L = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if L == 0 {
		goto c
	}
	aO = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < aO {
		goto c
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = aP
	if aP != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	goto c
D:
	al = 0
	cF = m.G1
	cG = Fn10103(m, l3, l1+l2<<2, b+64, al, b+80, l2, ah, cF+60086, al)
	a = m.M
	if cG < al {
		goto k
	}
	aK = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if aK != 0 {
		am = aK
		goto ak
	}
	cH = m.G1
	I = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[142])))
	aL = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aL {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = aL + 1
al:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = I
	am = I
ak:
	aM = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if aM != 0 {
		an = aM
		goto am
	}
	cI = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[143])))
	aN = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < aN {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = aN + 1
an:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = J
	an = J
am:
	if l2 != 0 {
		y = am
		z = an
		goto e
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if cJ != 0 {
		y = am
		z = an
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	K = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = K + 60086
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = K + 5543
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = K + 100125
	cK = m.G15
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	cM = m.Env.PyErr_Format(m, cL, K+99579, b+32)
	a = m.M
	goto k
E:
	ak = *(*int32)(unsafe.Add(a, uint32(l1)))
	aJ = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < aJ {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = aJ + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ak
	goto D
F:
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < aI {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = aI + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aj
	goto E
W:
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aH = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < aH {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = aH + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ai
	goto F
J:
	aq = *(*int32)(unsafe.Add(a, uint32(l1)))
	aT = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < aT {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = aT + 1
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aq
	if ao != 0 {
		ar = ao
		goto as
	}
	cN = m.G1
	P = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[142])))
	aU = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < aU {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = aU + 1
at:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = P
	ar = P
as:
	if ap != 0 {
		y = ar
		z = ap
		goto e
	}
	cO = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[143])))
	aV = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < aV {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = aV + 1
au:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = Q
	y = ar
	z = Q
	goto e
K:
	O = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aS = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < aS {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = aS + 1
av:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = O
	ao = O
	ap = aR
	goto J
aj:
	N = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aQ = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < aQ {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = aQ + 1
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = N
	aR = N
	goto K
Y:
	a0 = A + 5543
	goto Z
aa:
	a1 = 1
	goto ab
ac:
	a2 = A + 100125
	goto ad
ag:
	cZ = m.Env.PyObject_GetAttr(m, k, bf)
	a = m.M
	h = cZ
	goto ah
ai:
	bh = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[155])))
	bi = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[156])))
	if bi < 1 {
		goto L
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(U)+16))
	if c0 != 32 {
		goto L
	}
	bj = m.G1
	bk = bi + -1
	*(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[156]))) = bk
	t = *(*int32)(unsafe.Add(a, uint32(bj+922708+bk<<2)+3084))
	ag = 0
	*(*int64)(unsafe.Add(a, uint32(t)+24)) = ag
	*(*int64)(unsafe.Add(a, uint32(t)+16)) = ag
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = ag
	*(*int64)(unsafe.Add(a, uint32(t))) = ag
	c1 = m.Env.PyObject_Init(m, t, U)
	a = m.M
	m.Env.PyObject_GC_Track(m, t)
	a = m.M
	o = t
ax:
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = d
	bp = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bp {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bp + 1
ay:
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = k
	bq = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bq {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = bq + 1
az:
	c3 = m.G2
	C = m.G1
	c4 = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[146])))
	c5 = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[157])))
	c6 = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[148])))
	c7 = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[158])))
	c8 = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[150])))
	i = Fn10112(m, c4, c3+5556, c5, o, c6, c7, c8)
	a = m.M
	if i == 0 {
		D = o
		goto q
	}
	br = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < br {
		goto M
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bs
	if bs != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
M:
	c9 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	da = m.G32
	if c9 != da {
		goto aA
	}
	bt = *(*int32)(unsafe.Add(a, uint32(i)))
	if bt <= 1073741823 {
		goto aB
	}
	e = i
r:
	dc = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bA = *(*int32)(unsafe.Add(a, uint32(dc)+64))
	if bA == 0 {
		goto aC
	}
	dd = m.G1
	de = m.Env.Py_EnterRecursiveCall(m, dd+10430)
	a = m.M
	if de == 0 {
		goto aD
	}
	q = e
	r = 0
f:
	cn = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cn {
		goto N
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = co
	if co != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
N:
	if r == 0 {
		goto s
	}
	cp = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cp {
		goto s
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cq
	if cq != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
s:
	if q == 0 {
		goto t
	}
	cr = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cr {
		goto t
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cs
	if cs != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
t:
	ct = m.G1
	Fn9973(m, ct+60041, 164, ct+2323)
	a = m.M
	s = d
	n = 0
	g = b
	goto a
g:
	q = 0
	r = ac
	goto f
O:
	if 1073741823 < at {
		e = V
		goto r
	}
	bz = at + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bz
	if bz != 0 {
		e = V
		goto r
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	e = V
	goto r
aA:
	by = m.Env.PySequence_Tuple(m, i)
	a = m.M
	if by == 0 {
		ac = i
		goto g
	}
	db = *(*int32)(unsafe.Add(a, uint32(i)))
	V = by
	at = db
	goto O
aB:
	bx = bt + 1
	*(*int32)(unsafe.Add(a, uint32(i))) = bx
	V = i
	at = bx
	goto O
q:
	bu = m.G1
	Fn9973(m, bu+24828, 164, bu+2323)
	a = m.M
	as = 0
	bv = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bv {
		ac = as
		goto g
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bw
	if bw != 0 {
		ac = as
		goto g
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	ac = as
	goto g
L:
	c2 = *(*int32)(unsafe.Add(a, uint32(U)+152))
	bl = m.T0[c2].(func(*base.Module, int32, int32) int32)(m, U, 0)
	a = m.M
	if bl != 0 {
		o = bl
		goto ax
	}
	bm = m.G5
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < bn {
		D = bm
		goto q
	}
	bo = m.G5
	*(*int32)(unsafe.Add(a, uint32(bo))) = bn + 1
	D = bo
	goto q
P:
	bD = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bD {
		goto Q
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bE
	if bE != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
Q:
	bF = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bF {
		goto R
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bG
	if bG != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
R:
	u = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	dj = *(*int32)(unsafe.Add(a, uint32(u)+92))
	aw = dj
aE:
	v = *(*int32)(unsafe.Add(a, uint32(aw)))
	if v == 0 {
		goto aF
	}
	dk = m.G5
	if v != dk {
		goto aG
	}
aF:
	bH = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	if bH != 0 {
		aw = bH
		goto aE
	}
	ax = 0
	w = ax
	c = ax
	f = ax
aH:
	dm = m.G1
	bK = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[151])))
	dn = *(*int32)(unsafe.Add(a, uint32(k)+4))
	bL = *(*int32)(unsafe.Add(a, uint32(dn)+72))
	if bL == 0 {
		goto aI
	}
	do = m.T0[bL].(func(*base.Module, int32, int32) int32)(m, k, bK)
	a = m.M
	l = do
aJ:
	if l == 0 {
		goto h
	}
	dq = m.G1
	bM = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[151])))
	dr = *(*int32)(unsafe.Add(a, uint32(j)+4))
	bN = *(*int32)(unsafe.Add(a, uint32(dr)+76))
	if bN == 0 {
		goto aK
	}
	ds = m.T0[bN].(func(*base.Module, int32, int32, int32) int32)(m, j, bM, l)
	a = m.M
	bO = ds
aL:
	W = *(*int32)(unsafe.Add(a, uint32(l)))
	if bO < 0 {
		goto aM
	}
	if 1073741823 < W {
		goto S
	}
	bP = W + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bP
	if bP != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
S:
	if c == 0 {
		goto u
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bQ {
		goto u
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bR
	if bR != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
u:
	if w == 0 {
		goto v
	}
	bS = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bS {
		goto v
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bT
	if bT != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
v:
	if f == 0 {
		goto b
	}
	bU = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bU {
		goto b
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bV
	if bV != 0 {
		goto b
	}
aN:
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
b:
	ck = *(*int32)(unsafe.Add(a, uint32(j)))
	if ck <= 1073741823 {
		goto aO
	}
	s = d
	n = j
	g = b
	goto a
aC:
	av = 0
	bC = m.Env.PyObject_Call(m, h, e, av)
	a = m.M
	if bC == av {
		q = e
		r = av
		goto f
	}
	j = bC
	goto P
aD:
	au = 0
	bB = m.T0[bA].(func(*base.Module, int32, int32, int32) int32)(m, h, e, au)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if bB != 0 {
		j = bB
		goto P
	}
	df = m.Env.PyErr_Occurred(m)
	a = m.M
	if df != 0 {
		q = e
		r = au
		goto f
	}
	dg = m.G1
	dh = m.G19
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	m.Env.PyErr_SetString(m, di, dg+41256)
	a = m.M
	q = e
	r = au
	goto f
aG:
	bI = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bI {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = bI + 1
aP:
	ay = *(*int32)(unsafe.Add(a, uint32(v)+4))
	bJ = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < bJ {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = bJ + 1
aQ:
	dl = m.Env.PyException_GetTraceback(m, v)
	a = m.M
	w = v
	c = ay
	f = dl
	goto aH
aI:
	dp = m.Env.PyObject_GetAttr(m, k, bK)
	a = m.M
	l = dp
	goto aJ
T:
	if 1073741823 < aD {
		s = d
		n = ab
		g = b
		goto a
	}
	cm = aD + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cm
	if cm != 0 {
		s = d
		n = ab
		g = b
		goto a
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	s = d
	n = ab
	g = b
	goto a
h:
	E = *(*int32)(unsafe.Add(a, uint32(u)+88))
	du = m.G4
	if E == 0 {
		goto i
	}
	x = *(*int32)(unsafe.Add(a, uint32(E)+4))
	p = *(*int32)(unsafe.Add(a, uint32(du)))
	if x != p {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(u)+88)) = 0
	Y = E
aS:
	b3 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < b3 {
		goto w
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = b4
	if b4 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
w:
	b5 = *(*int32)(unsafe.Add(a, uint32(u)+92))
	Z = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = w
	if Z == 0 {
		goto x
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < b6 {
		goto x
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = b7
	if b7 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
x:
	if c == 0 {
		goto y
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < b8 {
		goto y
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = b9
	if b9 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
y:
	if f == 0 {
		goto b
	}
	ca = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ca {
		goto b
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cb
	if cb == 0 {
		goto aN
	}
	goto b
aK:
	dt = m.Env.PyObject_SetAttr(m, j, bM, l)
	a = m.M
	bO = dt
	goto aL
aM:
	if 1073741823 < W {
		goto h
	}
	bW = W + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bW
	if bW != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto h
i:
	cc = *(*int32)(unsafe.Add(a, uint32(u)+92))
	aa = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = w
	if aa == 0 {
		goto z
	}
	cd = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cd {
		goto z
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = ce
	if ce != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
z:
	if c == 0 {
		goto A
	}
	cf = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cf {
		goto A
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cg
	if cg != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
A:
	if f == 0 {
		goto B
	}
	ch = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ch {
		goto B
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ci
	if ci != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
B:
	cj = m.G1
	Fn9973(m, cj+60041, 168, cj+2323)
	a = m.M
	dF = *(*int32)(unsafe.Add(a, uint32(j)))
	ab = 0
	aD = dF
	goto T
aR:
	dv = *(*int32)(unsafe.Add(a, uint32(p)+4))
	bX = *(*int32)(unsafe.Add(a, uint32(dv)+84))
	if bX&67108864 == 0 {
		goto aT
	}
	dw = Fn10120(m, x, p)
	a = m.M
	aC = dw
U:
	if aC == 0 {
		goto i
	}
	dE = *(*int32)(unsafe.Add(a, uint32(u)+88))
	X = dE
V:
	b2 = 0
	*(*int32)(unsafe.Add(a, uint32(u)+88)) = b2
	if X == b2 {
		goto w
	}
	Y = X
	goto aS
aT:
	dx = *(*int32)(unsafe.Add(a, uint32(x)+4))
	dy = *(*int32)(unsafe.Add(a, uint32(dx)+84))
	if -1 < dy {
		goto j
	}
	if -1 < bX {
		goto j
	}
	dz = *(*int32)(unsafe.Add(a, uint32(x)+84))
	if dz&1073741824 == 0 {
		goto j
	}
	dA = int32(*(*uint8)(unsafe.Add(a, uint32(p)+87)))
	if dA&64 == 0 {
		goto j
	}
	az = *(*int32)(unsafe.Add(a, uint32(x)+172))
	if az == 0 {
		goto aU
	}
	bY = *(*int32)(unsafe.Add(a, uint32(az)+8))
	if bY < 1 {
		goto i
	}
	bZ = bY
	aA = az + 16
aV:
	dB = *(*int32)(unsafe.Add(a, uint32(aA)))
	if dB == p {
		X = E
		goto V
	}
	b0 = bZ + -1
	if b0 == 0 {
		goto i
	}
	bZ = b0
	aA = aA + 4
	goto aV
j:
	dD = m.Env.PyErr_GivenExceptionMatches(m, x, p)
	a = m.M
	aC = dD
	goto U
aU:
	aB = x
aW:
	if aB == 0 {
		goto aX
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(aB)+128))
	if b1 != p {
		aB = b1
		goto aW
	}
	X = E
	goto V
aX:
	dC = m.G21
	aC = base.B2i32(p == dC)
	goto U
aO:
	cl = ck + 1
	*(*int32)(unsafe.Add(a, uint32(j))) = cl
	ab = j
	aD = cl
	goto T
}
func Fn10501(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cw, b, ay, cx, U, az, ae, aA, af, aB, cy, cz, ag, aC, ah, aD int32
	var V, cA, cB, cC, cD, cE, aE, ai, aj, aF, cF, aG, aH, ak, C, D int32
	var cG, cH, cI, cJ, aI, i, aJ, al, cK, cL, aK, cM, aL, cN, cO, am int32
	var cP, cQ, aM, cR, aN, cS, cT, cU, cV, H, aO, aP, E, cW, cX, aQ int32
	var g, aR, cY, aS, cZ, aT, c0, c1, o, aU, F, aV, aW, aX, c2, c3 int32
	var p, aY, c4, c5, c, aZ, a0, a1, a2, a3, a4, a5, c6, a6, c7, a7 int32
	var I, c8, c9, l, a8, a9, da, an, ba, bb, bc, db, dc, dd, de, df int32
	var dg, dh, di, dj, J, bd, be, dk, dl, bf, h, bg, dm, bh, dn, bi int32
	var bj, bk, do, ao, dp, K, bl, bm, dq, dr, ds, bn, bo, bp, bq, br int32
	var bs, n, q, W, bt, bu, bv, bw, dt, ap, du, L, bx, by, dv, dw int32
	var dx, bz, r, s, bA, bB, bC, bD, bE, bF, dy, aq, dz, N, bG, bH int32
	var dA, dB, dC, bI, ar, as, at, au, av, X, bJ, bK, bL, bM, j, dD int32
	var bN, dE, bO, dF, dG, k, bP, bQ, dH, dI, aw, ax, bR, bS, bT, bU int32
	var bV, O, G, bW, bX, bY, bZ, b0, b1, t, u, v, w, x, b2, b3 int32
	var y, z, A, B, b4, b5, b6, b7, b8, b9, d, e, f, ca, cb, P int32
	var Q, cc, cd, ce, cf, cg, ch, ci, cj, ck, R, Y, cl, cm, Z, cn int32
	var co, aa, cp, cq, S, ab, dJ, dK, dL, ac, cr, cs, ad, ct, cu, cv int32
	var T int32
	var dM int64
	_, _, _ = cC, df, dL
	cw = m.G0
	b = cw - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	ay = m.G1
	cx = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[159])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cx
	dM = *(*int64)(unsafe.Add(a, uint32(ay)+uint32(_consts[160])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = dM
	if l3 == 0 {
		goto q
	}
	U = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if U < 0 {
		goto c
	}
	if U == 0 {
		goto q
	}
	az = l1 + l2<<2
	switch l2 {
	case 0:
		goto Q
	case 1:
		goto r
	case 2:
		goto R
	default:
	}
S:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 2
	V = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = V + 92172
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = V + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = V + 20997
	cA = m.G15
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	cC = m.Env.PyErr_Format(m, cB, V+99579, b+16)
	a = m.M
d:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ad == 0 {
		goto h
	}
	ct = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < ct {
		goto h
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = cu
	if cu != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
h:
	cv = m.G1
	Fn10278(m, cv+92167, 782, cv+2424)
	a = m.M
	T = 0
e:
	m.G0 = b + 96
	return T
c:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ac == 0 {
		goto d
	}
	cr = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cr {
		goto d
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = cs
	if cs != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = S
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 2
	ab = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ab + 92172
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ab + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ab + 20997
	dJ = m.G15
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	dL = m.Env.PyErr_Format(m, dK, ab+99579, b+48)
	a = m.M
	goto c
T:
	S = C + 2
	goto b
U:
	S = C + 3
	goto b
f:
	i = *(*int32)(unsafe.Add(a, uint32(b)+76))
	aJ = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aJ {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = aJ + 1
V:
	al = *(*int32)(unsafe.Add(a, uint32(b)+72))
	cK = *(*int32)(unsafe.Add(a, uint32(i)+4))
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(cK)+87)))
	if cL&16 != 0 {
		goto W
	}
	E = i
i:
	cW = m.G1
	cX = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[161])))
	aQ = 0
	g = Fn10264(m, cX, aQ, aQ)
	a = m.M
	if g != 0 {
		goto X
	}
	ci = 786
	cj = E
Y:
	ck = m.G1
	Fn10278(m, ck+92167, ci, ck+2424)
	a = m.M
	R = 0
	Y = cj
Z:
	cl = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cl {
		goto s
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = cm
	if cm != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
s:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if Z == 0 {
		goto j
	}
	cn = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cn {
		goto j
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = co
	if co != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
j:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aa == 0 {
		T = R
		goto e
	}
	cp = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cp {
		T = R
		goto e
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = cq
	if cq != 0 {
		T = R
		goto e
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
	T = R
	goto e
t:
	aE = (2 - l2) & 3
	if aE == 0 {
		ak = l2
		goto aa
	}
	ai = l2
	aj = b + 72 + l2<<2
	aF = aE
ab:
	cF = *(*int32)(unsafe.Add(a, uint32(aj)))
	if cF == 0 {
		S = ai
		goto b
	}
	aG = ai + 1
	aH = aF + -1
	if aH != 0 {
		ai = aG
		aj = aj + 4
		aF = aH
		goto ab
	}
	ak = aG
aa:
	if uint32(l2+1) < 3 {
		goto f
	}
	C = ak
	D = b + 72 + ak<<2
ac:
	cG = *(*int32)(unsafe.Add(a, uint32(D)))
	if cG == 0 {
		S = C
		goto b
	}
	cH = *(*int32)(unsafe.Add(a, uint32(D+4)))
	if cH != 0 {
		goto ad
	}
	S = C + 1
	goto b
Q:
	cD = m.G1
	cE = Fn10378(m, l3, az, b+80, b+72, l2, U, cD+92172)
	a = m.M
	if cE < 0 {
		goto c
	}
	goto t
q:
	if l2 != 2 {
		goto S
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l1)))
	aC = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < aC {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = aC + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ag
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < aD {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = aD + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ah
	goto f
r:
	af = *(*int32)(unsafe.Add(a, uint32(l1)))
	aB = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < aB {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = aB + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = af
	cy = m.G1
	cz = Fn10378(m, l3, az, b+80, b+72, l2, U, cy+92172)
	a = m.M
	if cz < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto t
R:
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < aA {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = aA + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ae
	goto r
ad:
	cI = *(*int32)(unsafe.Add(a, uint32(D+8)))
	if cI == 0 {
		goto T
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(D+12)))
	if cJ == 0 {
		goto U
	}
	aI = C + 4
	if aI != 2 {
		C = aI
		D = D + 16
		goto ac
	}
	goto f
W:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
	aK = m.G1
	cM = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[162])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cM
	aL = b + 84
	cN = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[163])))
	cO = m.G13
	am = *(*int32)(unsafe.Add(a, uint32(cO)+4))
	if cN != am {
		goto ai
	}
	aM = 24
aj:
	cR = m.G13
	aN = *(*int32)(unsafe.Add(a, uint32(cR+aM)))
	if aN == 0 {
		goto u
	}
	cS = m.G13
	cT = m.T0[aN].(func(*base.Module, int32, int32, int32, int32) int32)(m, cS, aL, -2147483646, 0)
	a = m.M
	H = cT
ak:
	if H != 0 {
		goto al
	}
	ci = 785
	cj = i
	goto Y
u:
	cU = m.G13
	cV = m.Env.PyObject_VectorcallDict(m, cU, aL, int32(-2147483646), int32(0))
	a = m.M
	H = cV
	goto ak
ai:
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(am)+85)))
	if cP&8 == 0 {
		goto u
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(am)+28))
	aM = cQ
	goto aj
al:
	aO = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aO {
		E = H
		goto i
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aP
	if aP != 0 {
		E = H
		goto i
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	E = H
	goto i
X:
	aR = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aR {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = aR + 1
am:
	cY = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[164])))
	cZ = *(*int32)(unsafe.Add(a, uint32(al)+4))
	aT = *(*int32)(unsafe.Add(a, uint32(cZ)+72))
	if aT == 0 {
		goto an
	}
	c0 = m.T0[aT].(func(*base.Module, int32, int32) int32)(m, al, aS)
	a = m.M
	o = c0
ao:
	if o != 0 {
		goto ap
	}
	aU = 0
	bo = aU
	bp = aU
aq:
	bq = 0
	br = bo
	bs = bp
ar:
	ar = bq
	as = br
	at = 0
	au = bs
	av = 787
	X = g
as:
	bJ = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bJ {
		goto v
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = bK
	if bK != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
v:
	if ar == 0 {
		y = as
		z = at
		A = au
		B = av
		goto k
	}
	t = ar
	u = as
	v = at
	w = au
	x = av
g:
	b2 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < b2 {
		y = u
		z = v
		A = w
		B = x
		goto k
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = b3
	if b3 != 0 {
		y = u
		z = v
		A = w
		B = x
		goto k
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	y = u
	z = v
	A = w
	B = x
k:
	if y == 0 {
		d = z
		e = A
		f = B
		goto a
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < b4 {
		d = z
		e = A
		f = B
		goto a
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = b5
	if b5 != 0 {
		d = z
		e = A
		f = B
		goto a
	}
	b6 = y
	b7 = z
	b8 = A
	b9 = B
at:
	m.Env.X_Py_Dealloc(m, b6)
	a = m.M
	d = b7
	e = b8
	f = b9
a:
	ca = m.G1
	Fn10278(m, ca+92167, f, ca+2424)
	a = m.M
	cb = 0
	P = d
	Q = e
au:
	cc = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cc {
		goto w
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cd
	if cd != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
w:
	if P == 0 {
		goto l
	}
	ce = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ce {
		goto l
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = cf
	if cf != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
l:
	if Q == 0 {
		goto m
	}
	cg = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < cg {
		goto m
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = ch
	if ch != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
m:
	R = cb
	Y = E
	goto Z
an:
	c1 = m.Env.PyObject_GetAttr(m, al, aS)
	a = m.M
	o = c1
	goto ao
x:
	d = c
	e = q
	f = 790
	goto a
n:
	dD = m.G1
	bN = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[165])))
	dE = *(*int32)(unsafe.Add(a, uint32(j)+4))
	bO = *(*int32)(unsafe.Add(a, uint32(dE)+72))
	if bO == 0 {
		goto av
	}
	dF = m.T0[bO].(func(*base.Module, int32, int32) int32)(m, j, bN)
	a = m.M
	k = dF
aw:
	if k != 0 {
		goto ax
	}
	t = j
	u = 0
	v = c
	w = s
	x = 791
	goto g
ay:
	bL = W + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bL
	bM = 789
	if bL != 0 {
		d = c
		e = h
		f = bM
		goto a
	}
	b6 = n
	b7 = c
	b8 = h
	b9 = bM
	goto at
o:
	q = Fn10395(m, h, n, 1)
	a = m.M
	W = *(*int32)(unsafe.Add(a, uint32(n)))
	if q == 0 {
		goto az
	}
	if 1073741823 < W {
		goto y
	}
	bt = W + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bt
	if bt != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
y:
	bu = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bu {
		goto z
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bv
	if bv != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
z:
	bw = m.G1
	dt = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[166])))
	ap = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[167])))
	du = *(*int32)(unsafe.Add(a, uint32(ap)+12))
	L = m.Env.X_PyDict_GetItem_KnownHash(m, dt, ap, du)
	a = m.M
	if L == 0 {
		goto aA
	}
	bx = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bx {
		r = L
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = bx + 1
	r = L
A:
	s = Fn10392(m, q, r, 1)
	a = m.M
	if s != 0 {
		goto aB
	}
	bA = 0
	ar = bA
	as = bA
	at = c
	au = q
	av = 790
	X = r
	goto as
ap:
	F = Fn10385(m, o, E)
	a = m.M
	if F == 0 {
		aV = 0
		bq = o
		br = aV
		bs = aV
		goto ar
	}
	aW = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aW {
		goto B
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aX
	if aX != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
B:
	c2 = m.G10
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = c2
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = g
	c3 = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[168])))
	if p == 0 {
		goto aC
	}
	aY = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aY {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = aY + 1
aD:
	c4 = m.G1
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[169])))
	c = m.Env.PyObject_VectorcallMethod(m, c5, b+80, int32(-2147483646), p)
	a = m.M
	aZ = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aZ {
		goto C
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a0
	if a0 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
C:
	a1 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < a1 {
		goto D
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = a2
	if a2 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
D:
	a3 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < a3 {
		goto E
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = a4
	if a4 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
E:
	if c != 0 {
		goto aE
	}
	a5 = 0
	d = a5
	e = a5
	f = 787
	goto a
aC:
	bo = F
	bp = 0
	goto aq
aE:
	c6 = m.G12
	a6 = *(*int32)(unsafe.Add(a, uint32(c6)))
	if 1073741823 < a6 {
		goto aF
	}
	c7 = m.G12
	*(*int32)(unsafe.Add(a, uint32(c7))) = a6 + 1
aF:
	a7 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a7 {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = a7 + 1
aG:
	I = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = I
	c8 = m.G1
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[170])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	l = m.Env.PyObject_VectorcallMethod(m, c9, b+80, int32(-2147483647), I)
	a = m.M
	a8 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a8 {
		goto F
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a9
	if a9 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
F:
	da = m.G12
	an = 788
	if l == 0 {
		t = da
		u = 0
		v = c
		w = I
		x = an
		goto g
	}
	ba = *(*int32)(unsafe.Add(a, uint32(l)+4))
	bb = *(*int32)(unsafe.Add(a, uint32(ba)+56))
	if bb == 0 {
		goto aH
	}
	bc = *(*int32)(unsafe.Add(a, uint32(bb)+4))
	if bc != 0 {
		goto aI
	}
aH:
	db = *(*int32)(unsafe.Add(a, uint32(ba)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = db
	dc = m.G1
	dd = m.G15
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	df = m.Env.PyErr_Format(m, de, dc+58385, b)
	a = m.M
	dg = m.G12
	t = dg
	u = l
	v = c
	w = I
	x = an
	goto g
aI:
	dh = m.G1
	di = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[171])))
	dj = m.G12
	J = m.T0[bc].(func(*base.Module, int32, int32) int32)(m, l, di)
	a = m.M
	if J == 0 {
		t = dj
		u = l
		v = c
		w = I
		x = an
		goto g
	}
	bd = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bd {
		goto G
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = be
	if be != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
G:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = J
	dk = m.G1
	dl = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[172])))
	bf = m.G12
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bf
	h = m.Env.PyObject_VectorcallMethod(m, dl, b+80, int32(-2147483646), int32(0))
	a = m.M
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < bg {
		goto H
	}
	dm = m.G12
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(dm))) = bh
	if bh != 0 {
		goto H
	}
	dn = m.G12
	m.Env.X_Py_Dealloc(m, dn)
	a = m.M
H:
	bi = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bi {
		goto I
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bj
	if bj != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
I:
	if h == 0 {
		d = c
		e = 0
		f = 788
		goto a
	}
	bk = m.G1
	do = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[166])))
	ao = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[173])))
	dp = *(*int32)(unsafe.Add(a, uint32(ao)+12))
	K = m.Env.X_PyDict_GetItem_KnownHash(m, do, ao, dp)
	a = m.M
	if K == 0 {
		goto aJ
	}
	bl = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bl {
		n = K
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = bl + 1
	n = K
	goto o
aJ:
	bm = m.Env.PyErr_Occurred(m)
	a = m.M
	if bm == 0 {
		goto J
	}
	dq = m.G18
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	ds = m.Env.PyErr_GivenExceptionMatches(m, bm, dr)
	a = m.M
	if ds != 0 {
		goto aK
	}
	d = c
	e = h
	f = 789
	goto a
J:
	bn = Fn10284(m, ao)
	a = m.M
	if bn != 0 {
		n = bn
		goto o
	}
	d = c
	e = h
	f = 789
	goto a
aK:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto J
az:
	if W <= 1073741823 {
		goto ay
	}
	d = c
	e = h
	f = 789
	goto a
aA:
	by = m.Env.PyErr_Occurred(m)
	a = m.M
	if by == 0 {
		goto aL
	}
	dv = m.G18
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	dx = m.Env.PyErr_GivenExceptionMatches(m, by, dw)
	a = m.M
	if dx == 0 {
		goto x
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aL:
	bz = Fn10284(m, ap)
	a = m.M
	if bz == 0 {
		goto x
	}
	r = bz
	goto A
aB:
	bB = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bB {
		goto K
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bC
	if bC != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
K:
	bD = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bD {
		goto L
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bE
	if bE != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
L:
	bF = m.G1
	dy = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[166])))
	aq = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[174])))
	dz = *(*int32)(unsafe.Add(a, uint32(aq)+12))
	N = m.Env.X_PyDict_GetItem_KnownHash(m, dy, aq, dz)
	a = m.M
	if N == 0 {
		goto aM
	}
	bG = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bG {
		j = N
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = bG + 1
	j = N
	goto n
aM:
	bH = m.Env.PyErr_Occurred(m)
	a = m.M
	if bH == 0 {
		goto M
	}
	dA = m.G18
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	dC = m.Env.PyErr_GivenExceptionMatches(m, bH, dB)
	a = m.M
	if dC != 0 {
		goto aN
	}
	d = c
	e = s
	f = 791
	goto a
M:
	bI = Fn10284(m, aq)
	a = m.M
	if bI != 0 {
		j = bI
		goto n
	}
	d = c
	e = s
	f = 791
	goto a
aN:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto M
av:
	dG = m.Env.PyObject_GetAttr(m, j, bN)
	a = m.M
	k = dG
	goto aw
ax:
	bP = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bP {
		goto N
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bQ
	if bQ != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
N:
	dH = *(*int32)(unsafe.Add(a, uint32(k)+4))
	dI = m.G23
	if dH == dI {
		goto aO
	}
	bV = b + 84
	O = k
	G = 0
	bW = -2147483647
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = G
	bX = Fn10268(m, O, bV, bW)
	a = m.M
	if G == 0 {
		goto p
	}
	bY = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bY {
		goto p
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bZ
	if bZ != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
p:
	b0 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < b0 {
		goto O
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = b1
	if b1 != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
O:
	if bX != 0 {
		cb = bX
		P = c
		Q = s
		goto au
	}
	d = c
	e = s
	f = 791
	goto a
aO:
	aw = *(*int32)(unsafe.Add(a, uint32(k)+8))
	ax = *(*int32)(unsafe.Add(a, uint32(k)+12))
	bR = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < bR {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = bR + 1
aQ:
	bS = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < bS {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = bS + 1
aR:
	bT = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bT {
		goto P
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bU
	if bU != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
P:
	bV = b + 80
	O = aw
	G = ax
	bW = 2
	goto aP
}
func Fn10763(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b2, b, at, b3, K, au, W, av, X, aw, Y, b4, b5, Z, ax, aa int32
	var ay, L, b6, b7, b8, ab, b9, ca, az, ac, ad, aA, cb, aB, aC, ae int32
	var r, s, cc, cd, ce, cf, aD, aE, l, o, cg, af, ch, w, aF, aG int32
	var ci, cj, ck, aH, p, aI, aJ, aK, cl, aL, cm, aM, cn, co, i, aN int32
	var cp, cq, cr, cs, aO, ct, N, aP, aQ, aR, aS, cu, aT, cv, aU, cw int32
	var cx, j, cy, cz, cA, cB, aV, aW, aX, aY, aZ, cC, ag, cD, x, a0 int32
	var a1, cE, cF, cG, a2, k, cH, a3, cI, a4, cJ, cK, n, O, a5, cL int32
	var cM, ah, ai, a6, a7, a8, a9, ba, t, y, bb, bc, f, bd, be, bf int32
	var bg, P, cN, cO, cP, cQ, bh, bi, bj, bk, bl, q, bm, cR, bn, cS int32
	var bo, cT, cU, d, cV, bp, cW, bq, cX, cY, c, z, cZ, br, c0, c1 int32
	var c2, aj, c3, c4, bs, c5, c6, bt, c7, Q, ak, bu, bv, bw, bx, A int32
	var c8, by, al, am, an, c9, da, ao, bz, db, ap, dc, dd, bA, de, df int32
	var dg, dh, di, dj, dk, dl, bB, dm, dn, bC, do, dp, dq, dr, ds, dt int32
	var bD, du, dv, dw, dx, dy, dz, bE, aq, dA, dB, u, bF, e, bG, bH int32
	var bI, bJ, B, C, v, bK, bL, bM, bN, bO, dC, dD, D, bP, E, F int32
	var bQ, bR, ar, as, g, bS, h, R, bT, bU, S, bV, bW, G, T, dE int32
	var dF, dG, U, bX, bY, V, bZ, b0, b1, H int32
	var dH int64
	var dI, dJ, I, J float64
	_, _ = b8, dG
	b2 = m.G0
	b = b2 - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	at = m.G1
	b3 = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[175])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = b3
	dH = *(*int64)(unsafe.Add(a, uint32(at)+uint32(_consts[176])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dH
	if l3 == 0 {
		goto q
	}
	K = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if K < 0 {
		goto g
	}
	if K == 0 {
		goto q
	}
	au = l1 + l2<<2
	switch l2 {
	case 0:
		goto O
	case 1:
		goto r
	case 2:
		goto P
	default:
	}
Q:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	L = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = L + 86133
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = L + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = L + 20997
	b6 = m.G15
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	b8 = m.Env.PyErr_Format(m, b7, L+99579, b)
	a = m.M
h:
	V = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if V == 0 {
		goto k
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bZ {
		goto k
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = b0
	if b0 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
k:
	b1 = m.G1
	Fn10624(m, b1+85984, 75, b1+2289)
	a = m.M
	H = 0
i:
	m.G0 = b + 80
	return H
g:
	U = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if U == 0 {
		goto h
	}
	bX = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bX {
		goto h
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = bY
	if bY != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	goto h
f:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	T = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = T + 86133
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = T + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = T + 20997
	dE = m.G15
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	dG = m.Env.PyErr_Format(m, dF, T+99579, b+32)
	a = m.M
	goto g
R:
	G = r + 2
	goto f
S:
	G = r + 3
	goto f
j:
	aE = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(b)+60))
	o = *(*int32)(unsafe.Add(a, uint32(b)+56))
	cg = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[177])))
	af = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[178])))
	ch = *(*int32)(unsafe.Add(a, uint32(af)+12))
	w = m.Env.X_PyDict_GetItem_KnownHash(m, cg, af, ch)
	a = m.M
	if w == 0 {
		goto T
	}
	aF = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aF {
		p = w
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = aF + 1
	p = w
s:
	aI = m.Env.PyObject_IsInstance(m, l, p)
	a = m.M
	if aI != -1 {
		goto U
	}
	E = p
	F = 76
t:
	bQ = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bQ {
		g = F
		goto a
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bR
	if bR != 0 {
		g = F
		goto a
	}
	ar = E
	as = F
u:
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
	g = as
a:
	bS = m.G1
	Fn10624(m, bS+85984, g, bS+2289)
	a = m.M
	h = 0
d:
	R = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if R == 0 {
		goto l
	}
	bT = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bT {
		goto l
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bU
	if bU != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
l:
	S = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if S == 0 {
		H = h
		goto i
	}
	bV = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bV {
		H = h
		goto i
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bW
	if bW != 0 {
		H = h
		goto i
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	H = h
	goto i
v:
	az = (2 - l2) & 3
	if az == 0 {
		ae = l2
		goto V
	}
	ac = l2
	ad = b + 56 + l2<<2
	aA = az
W:
	cb = *(*int32)(unsafe.Add(a, uint32(ad)))
	if cb == 0 {
		G = ac
		goto f
	}
	aB = ac + 1
	aC = aA + -1
	if aC != 0 {
		ac = aB
		ad = ad + 4
		aA = aC
		goto W
	}
	ae = aB
V:
	if uint32(l2+1) < 3 {
		goto j
	}
	r = ae
	s = b + 56 + ae<<2
X:
	cc = *(*int32)(unsafe.Add(a, uint32(s)))
	if cc == 0 {
		G = r
		goto f
	}
	cd = *(*int32)(unsafe.Add(a, uint32(s+4)))
	if cd != 0 {
		goto Y
	}
	G = r + 1
	goto f
O:
	ab = 0
	b9 = m.G1
	ca = Fn10751(m, l3, au, b+64, ab, b+56, l2, K, b9+86133, ab)
	a = m.M
	if ca < ab {
		goto g
	}
	goto v
q:
	if l2 != 2 {
		goto Q
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l1)))
	ax = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < ax {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = ax + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Z
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < ay {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = ay + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aa
	goto j
r:
	X = *(*int32)(unsafe.Add(a, uint32(l1)))
	aw = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < aw {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = aw + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = X
	Y = 0
	b4 = m.G1
	b5 = Fn10751(m, l3, au, b+64, Y, b+56, l2, K, b4+86133, Y)
	a = m.M
	if b5 < Y {
		goto g
	}
	if 1 < uint32(l2) {
		goto j
	}
	goto v
P:
	W = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	av = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < av {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = av + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = W
	goto r
Y:
	ce = *(*int32)(unsafe.Add(a, uint32(s+8)))
	if ce == 0 {
		goto R
	}
	cf = *(*int32)(unsafe.Add(a, uint32(s+12)))
	if cf == 0 {
		goto S
	}
	aD = r + 4
	if aD != 2 {
		r = aD
		s = s + 16
		goto X
	}
	goto j
T:
	aG = m.Env.PyErr_Occurred(m)
	a = m.M
	if aG == 0 {
		goto w
	}
	ci = m.G18
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	ck = m.Env.PyErr_GivenExceptionMatches(m, aG, cj)
	a = m.M
	if ck != 0 {
		goto ad
	}
	g = 76
	goto a
w:
	aH = Fn10627(m, af)
	a = m.M
	if aH != 0 {
		p = aH
		goto s
	}
	g = 76
	goto a
ad:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto w
U:
	aJ = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aJ {
		goto x
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aK
	if aK != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
x:
	if aI == 0 {
		goto ae
	}
	cl = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[179])))
	cm = *(*int32)(unsafe.Add(a, uint32(o)+4))
	aM = *(*int32)(unsafe.Add(a, uint32(cm)+72))
	if aM == 0 {
		goto af
	}
	cn = m.T0[aM].(func(*base.Module, int32, int32) int32)(m, o, aL)
	a = m.M
	i = cn
ag:
	aN = 77
	if i == 0 {
		g = aN
		goto a
	}
	cp = m.G9
	if i == cp {
		goto y
	}
	cq = m.G10
	if i == cq {
		goto y
	}
	cr = m.G5
	if i != cr {
		goto ah
	}
y:
	cs = m.G9
	aQ = base.B2i32(i == cs)
ai:
	aR = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aR {
		goto z
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aS
	if aS != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
z:
	if aQ == 0 {
		goto A
	}
	cu = m.G1
	aT = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[179])))
	cv = *(*int32)(unsafe.Add(a, uint32(l)+4))
	aU = *(*int32)(unsafe.Add(a, uint32(cv)+72))
	if aU == 0 {
		goto aj
	}
	cw = m.T0[aU].(func(*base.Module, int32, int32) int32)(m, l, aT)
	a = m.M
	j = cw
ak:
	if j == 0 {
		g = aN
		goto a
	}
	cy = m.G9
	if j == cy {
		goto B
	}
	cz = m.G10
	if j == cz {
		goto B
	}
	cA = m.G5
	if j != cA {
		goto al
	}
B:
	cB = m.G9
	aW = base.B2i32(j == cB)
am:
	aX = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aX {
		goto C
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aY
	if aY != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
C:
	if aW == 0 {
		goto A
	}
	aZ = m.G1
	cC = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[177])))
	ag = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[180])))
	cD = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	x = m.Env.X_PyDict_GetItem_KnownHash(m, cC, ag, cD)
	a = m.M
	if x == 0 {
		goto an
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < a0 {
		k = x
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = a0 + 1
	k = x
D:
	cH = m.G1
	a3 = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[181])))
	cI = *(*int32)(unsafe.Add(a, uint32(k)+4))
	a4 = *(*int32)(unsafe.Add(a, uint32(cI)+72))
	if a4 == 0 {
		goto ao
	}
	cJ = m.T0[a4].(func(*base.Module, int32, int32) int32)(m, k, a3)
	a = m.M
	n = cJ
ap:
	O = *(*int32)(unsafe.Add(a, uint32(k)))
	if n == 0 {
		goto aq
	}
	if 1073741823 < O {
		goto E
	}
	a5 = O + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = a5
	if a5 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
E:
	cL = *(*int32)(unsafe.Add(a, uint32(n)+4))
	cM = m.G23
	if cL == cM {
		goto ar
	}
	ba = b + 68
	t = 0
	y = n
	bb = -2147483646
as:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = t
	bc = 0
	f = Fn10622(m, y, ba, bb, bc)
	a = m.M
	if t == bc {
		goto m
	}
	bd = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bd {
		goto m
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = be
	if be != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
m:
	bf = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bf {
		goto F
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bg
	if bg != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
F:
	P = 79
	if f == 0 {
		g = P
		goto a
	}
	cN = m.G9
	if f == cN {
		goto G
	}
	cO = m.G10
	if f == cO {
		goto G
	}
	cP = m.G5
	if f != cP {
		goto at
	}
G:
	cQ = m.G9
	bl = base.B2i32(f == cQ)
au:
	q = *(*int32)(unsafe.Add(a, uint32(f)))
	if bl == 0 {
		goto av
	}
	if 1073741823 < q {
		goto H
	}
	bm = q + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bm
	if bm != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
H:
	cR = m.G1
	bn = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[182])))
	cS = *(*int32)(unsafe.Add(a, uint32(o)+4))
	bo = *(*int32)(unsafe.Add(a, uint32(cS)+72))
	if bo == 0 {
		goto aw
	}
	cT = m.T0[bo].(func(*base.Module, int32, int32) int32)(m, o, bn)
	a = m.M
	d = cT
ax:
	if d == 0 {
		g = P
		goto a
	}
	cV = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[182])))
	cW = *(*int32)(unsafe.Add(a, uint32(l)+4))
	bq = *(*int32)(unsafe.Add(a, uint32(cW)+72))
	if bq == 0 {
		goto ay
	}
	cX = m.T0[bq].(func(*base.Module, int32, int32) int32)(m, l, bp)
	a = m.M
	c = cX
az:
	if c != 0 {
		goto aA
	}
	C = d
	v = 0
I:
	bK = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bK {
		goto J
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bL
	if bL != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
J:
	if v == 0 {
		g = P
		goto a
	}
	bM = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bM {
		g = P
		goto a
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bN
	bO = 79
	if bN == 0 {
		ar = v
		as = bO
		goto u
	}
	g = bO
	goto a
ae:
	ct = m.G1
	N = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[183])))
	aP = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < aP {
		h = N
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = aP + 1
	h = N
	goto d
af:
	co = m.Env.PyObject_GetAttr(m, o, aL)
	a = m.M
	i = co
	goto ag
ah:
	aO = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	if 0 <= aO {
		aQ = aO
		goto ai
	}
	E = i
	F = 77
	goto t
A:
	dC = m.G10
	dD = m.G9
	if o == l {
		goto aB
	}
	D = dC
aC:
	bP = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bP {
		h = D
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = bP + 1
	h = D
	goto d
aj:
	cx = m.Env.PyObject_GetAttr(m, l, aT)
	a = m.M
	j = cx
	goto ak
al:
	aV = m.Env.PyObject_IsTrue(m, j)
	a = m.M
	if 0 <= aV {
		aW = aV
		goto am
	}
	E = j
	F = 77
	goto t
an:
	a1 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a1 == 0 {
		goto K
	}
	cE = m.G18
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	cG = m.Env.PyErr_GivenExceptionMatches(m, a1, cF)
	a = m.M
	if cG != 0 {
		goto aD
	}
	g = 79
	goto a
K:
	a2 = Fn10627(m, ag)
	a = m.M
	if a2 != 0 {
		k = a2
		goto D
	}
	g = 79
	goto a
aD:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto K
ao:
	cK = m.Env.PyObject_GetAttr(m, k, a3)
	a = m.M
	n = cK
	goto ap
aq:
	if O <= 1073741823 {
		goto aE
	}
	g = 79
	goto a
ar:
	ah = *(*int32)(unsafe.Add(a, uint32(n)+8))
	ai = *(*int32)(unsafe.Add(a, uint32(n)+12))
	a6 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < a6 {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = a6 + 1
aF:
	a7 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < a7 {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = a7 + 1
aG:
	a8 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < a8 {
		goto L
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = a9
	if a9 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
L:
	ba = b + 64
	t = ai
	y = ah
	bb = 3
	goto as
at:
	bh = 0
	bi = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if bh <= bi {
		bl = bi
		goto au
	}
	C = f
	v = bh
	goto I
aE:
	bj = O + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bj
	bk = 79
	if bj != 0 {
		g = bk
		goto a
	}
	ar = k
	as = bk
	goto u
ay:
	cY = m.Env.PyObject_GetAttr(m, l, bp)
	a = m.M
	c = cY
	goto az
av:
	if 1073741823 < q {
		h = f
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = q + 1
	if q == 1073741823 {
		h = f
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = q
	if q != 0 {
		h = f
		goto d
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	h = f
	goto d
aw:
	cU = m.Env.PyObject_GetAttr(m, o, bn)
	a = m.M
	d = cU
	goto ax
aA:
	z = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cZ = m.G34
	if z != cZ {
		goto aH
	}
	br = *(*int32)(unsafe.Add(a, uint32(c)+4))
	c0 = m.G34
	if br != c0 {
		goto aI
	}
	dI = *(*float64)(unsafe.Add(a, uint32(c)+8))
	dJ = *(*float64)(unsafe.Add(a, uint32(d)+8))
	c1 = m.G9
	if base.F64_ne(dJ, dI) != 0 {
		goto c
	}
	e = c1
b:
	bG = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bG {
		goto M
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bH
	if bH != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
M:
	bI = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bI {
		goto N
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bJ
	if bJ != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
N:
	B = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < B {
		h = e
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = B + 1
	if B == 1073741823 {
		h = e
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = B
	if B != 0 {
		h = e
		goto d
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	h = e
	goto d
n:
	bF = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bF {
		e = u
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = bF + 1
	e = u
	goto b
o:
	dB = m.G10
	u = dB
	goto n
p:
	dA = m.G9
	if aq == 0 {
		u = dA
		goto n
	}
	goto o
e:
	bE = m.Env.PyObject_RichCompare(m, d, c, int32(2))
	a = m.M
	if bE == 0 {
		C = d
		v = c
		goto I
	}
	e = bE
	goto b
aJ:
	dy = *(*int32)(unsafe.Add(a, uint32(d)+12))
	dz = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aq = dy - dz
	goto p
aK:
	df = m.G14
	if z != df {
		goto aL
	}
	dg = m.G9
	if d == c {
		e = dg
		goto b
	}
	dh = *(*int32)(unsafe.Add(a, uint32(c)+4))
	di = m.G14
	if dh != di {
		goto e
	}
	dj = m.G10
	dk = m.G9
	dl = m.Env.PyUnicode_Equal(m, d, c)
	a = m.M
	if dl != 0 {
		goto aM
	}
	bB = dj
aN:
	e = bB
	goto b
c:
	de = m.G10
	e = de
	goto b
aH:
	c5 = m.G12
	if z != c5 {
		goto aK
	}
	c6 = m.G9
	if d == c {
		e = c6
		goto b
	}
	bt = *(*int32)(unsafe.Add(a, uint32(c)+4))
	c7 = m.G12
	if bt != c7 {
		goto aO
	}
	Q = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ak = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if Q != ak {
		goto aP
	}
	A = int32(uint32(Q) >> 3)
aQ:
	c8 = m.G9
	if A == 0 {
		u = c8
		goto n
	}
	if A == 1 {
		goto aJ
	}
	by = A<<2 + 8
	al = d + by
	am = A
	an = c + by
aR:
	c9 = *(*int32)(unsafe.Add(a, uint32(al)))
	da = *(*int32)(unsafe.Add(a, uint32(an)))
	ao = c9 - da
	if uint32(am) < 2 {
		aq = ao
		goto p
	}
	bz = -4
	if ao == 0 {
		al = al + bz
		am = am + -1
		an = an + bz
		goto aR
	}
	aq = ao
	goto p
aI:
	c2 = m.G12
	if br != c2 {
		goto e
	}
	I = *(*float64)(unsafe.Add(a, uint32(d)+8))
	aj = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 15 < uint32(aj) {
		goto aS
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	c4 = m.G9
	if base.F64_ne(I, base.F64_convert_i32_s(c3*(1-aj&3))) != 0 {
		goto c
	}
	e = c4
	goto b
aS:
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(I)<<1) {
		goto c
	}
	bs = aj & 3
	if base.F64_ge(I, float64(0)) == 0 {
		goto aT
	}
	if 1 < uint32(bs) {
		goto c
	}
	if base.F64_lt(I, float64(1.073741824e+09)) == 0 {
		goto e
	}
	goto c
aT:
	if bs == 0 {
		goto c
	}
	if base.F64_gt(I, float64(-1.073741824e+09)) == 0 {
		goto e
	}
	goto c
aO:
	db = m.G34
	if bt != db {
		goto e
	}
	J = *(*float64)(unsafe.Add(a, uint32(c)+8))
	ap = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 15 < uint32(ap) {
		goto aU
	}
	dc = *(*int32)(unsafe.Add(a, uint32(d)+12))
	dd = m.G9
	if base.F64_ne(J, base.F64_convert_i32_s(dc*(1-ap&3))) != 0 {
		goto c
	}
	e = dd
	goto b
aP:
	bu = 3
	bv = Q & bu
	if bv != ak&bu {
		goto o
	}
	bw = 3
	bx = int32(uint32(Q) >> (uint(bw) % 32))
	if base.B2i32(bx-int32(uint32(ak)>>(uint(bw)%32)) != 0)&base.B2i32(bv != 1) != 0 {
		goto o
	}
	A = bx
	goto aQ
aU:
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(J)<<1) {
		goto c
	}
	bA = ap & 3
	if base.F64_ge(J, float64(0)) == 0 {
		goto aV
	}
	if 1 < uint32(bA) {
		goto c
	}
	if base.F64_lt(J, float64(1.073741824e+09)) != 0 {
		goto c
	}
	goto e
aV:
	if bA == 0 {
		goto c
	}
	if base.F64_gt(J, float64(-1.073741824e+09)) == 0 {
		goto e
	}
	goto c
aL:
	dm = m.G13
	if z != dm {
		goto aW
	}
	dn = m.G9
	if d == c {
		e = dn
		goto b
	}
	bC = *(*int32)(unsafe.Add(a, uint32(c)+4))
	do = m.G13
	if bC != do {
		goto aX
	}
	dp = Fn10764(m, d, c)
	a = m.M
	e = dp
	goto b
aM:
	bB = dk
	goto aN
aW:
	ds = m.G36
	if z != ds {
		goto e
	}
	dt = m.G9
	if d == c {
		e = dt
		goto b
	}
	bD = *(*int32)(unsafe.Add(a, uint32(c)+4))
	du = m.G36
	if bD != du {
		goto aY
	}
	dv = Fn10766(m, d, c)
	a = m.M
	e = dv
	goto b
aX:
	dq = m.G36
	if bC != dq {
		goto e
	}
	dr = Fn10765(m, d, c)
	a = m.M
	e = dr
	goto b
aY:
	dw = m.G13
	if bD != dw {
		goto e
	}
	dx = Fn10767(m, d, c)
	a = m.M
	e = dx
	goto b
aB:
	D = dD
	goto aC
}
func Fn10768(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b6, b, at, b7, K, au, W, av, X, aw, Y, b8, b9, Z, ax, aa int32
	var ay, L, ca, cb, cc, ab, cd, ce, az, ac, ad, aA, cf, aB, aC, ae int32
	var s, t, cg, ch, ci, cj, aD, aE, l, o, ck, af, cl, w, aF, aG int32
	var cm, cn, co, aH, p, aI, aJ, aK, cp, aL, cq, aM, cr, cs, i, aN int32
	var ct, cu, cv, cw, aO, cx, N, aP, aQ, aR, aS, cy, aT, cz, aU, cA int32
	var cB, j, cC, cD, cE, cF, aV, aW, aX, aY, aZ, cG, ag, cH, x, a0 int32
	var a1, cI, cJ, cK, a2, k, cL, a3, cM, a4, cN, cO, n, O, a5, cP int32
	var cQ, ah, ai, a6, a7, a8, a9, ba, u, y, bb, bc, f, bd, be, bf int32
	var bg, P, cR, cS, cT, cU, bh, bi, bj, bk, bl, q, bm, cV, bn, cW int32
	var bo, cX, cY, e, cZ, bp, c0, bq, c1, c2, d, z, c3, br, c4, c5 int32
	var c6, aj, c7, c8, c9, bs, bt, bu, da, bv, db, Q, ak, dc, bw, bx int32
	var dd, by, bz, A, bA, al, am, an, de, df, ao, bB, dg, ap, dh, di int32
	var dj, bC, bD, bE, dk, dl, dm, dn, do, dp, bF, dq, bG, dr, ds, dt int32
	var du, dv, bH, dw, dx, dy, dz, dA, dB, bI, dC, aq, dD, dE, r, bJ int32
	var c, bK, bL, bM, bN, B, C, v, bO, bP, bQ, bR, bS, dF, dG, D int32
	var bT, E, F, bU, bV, ar, as, g, bW, h, R, bX, bY, S, bZ, b0 int32
	var G, T, dH, dI, dJ, U, b1, b2, V, b3, b4, b5, H int32
	var dK int64
	var dL, dM, I, J float64
	_, _ = cc, dJ
	b6 = m.G0
	b = b6 - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	at = m.G1
	b7 = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[175])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = b7
	dK = *(*int64)(unsafe.Add(a, uint32(at)+uint32(_consts[176])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dK
	if l3 == 0 {
		goto p
	}
	K = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if K < 0 {
		goto g
	}
	if K == 0 {
		goto p
	}
	au = l1 + l2<<2
	switch l2 {
	case 0:
		goto O
	case 1:
		goto q
	case 2:
		goto P
	default:
	}
Q:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	L = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = L + 90432
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = L + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = L + 20997
	ca = m.G15
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	cc = m.Env.PyErr_Format(m, cb, L+99579, b)
	a = m.M
h:
	V = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if V == 0 {
		goto l
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < b3 {
		goto l
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = b4
	if b4 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
l:
	b5 = m.G1
	Fn10624(m, b5+90413, 82, b5+2289)
	a = m.M
	H = 0
i:
	m.G0 = b + 80
	return H
g:
	U = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if U == 0 {
		goto h
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < b1 {
		goto h
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = b2
	if b2 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	goto h
f:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	T = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = T + 90432
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = T + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = T + 20997
	dH = m.G15
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	dJ = m.Env.PyErr_Format(m, dI, T+99579, b+32)
	a = m.M
	goto g
R:
	G = s + 2
	goto f
S:
	G = s + 3
	goto f
j:
	aE = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(b)+60))
	o = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ck = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[177])))
	af = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[178])))
	cl = *(*int32)(unsafe.Add(a, uint32(af)+12))
	w = m.Env.X_PyDict_GetItem_KnownHash(m, ck, af, cl)
	a = m.M
	if w == 0 {
		goto T
	}
	aF = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aF {
		p = w
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = aF + 1
	p = w
r:
	aI = m.Env.PyObject_IsInstance(m, l, p)
	a = m.M
	if aI != -1 {
		goto U
	}
	E = p
	F = 83
s:
	bU = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bU {
		g = F
		goto b
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bV
	if bV != 0 {
		g = F
		goto b
	}
	ar = E
	as = F
t:
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
	g = as
b:
	bW = m.G1
	Fn10624(m, bW+90413, g, bW+2289)
	a = m.M
	h = 0
c:
	R = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if R == 0 {
		goto m
	}
	bX = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bX {
		goto m
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bY
	if bY != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
m:
	S = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if S == 0 {
		H = h
		goto i
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bZ {
		H = h
		goto i
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = b0
	if b0 != 0 {
		H = h
		goto i
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	H = h
	goto i
u:
	az = (2 - l2) & 3
	if az == 0 {
		ae = l2
		goto V
	}
	ac = l2
	ad = b + 56 + l2<<2
	aA = az
W:
	cf = *(*int32)(unsafe.Add(a, uint32(ad)))
	if cf == 0 {
		G = ac
		goto f
	}
	aB = ac + 1
	aC = aA + -1
	if aC != 0 {
		ac = aB
		ad = ad + 4
		aA = aC
		goto W
	}
	ae = aB
V:
	if uint32(l2+1) < 3 {
		goto j
	}
	s = ae
	t = b + 56 + ae<<2
X:
	cg = *(*int32)(unsafe.Add(a, uint32(t)))
	if cg == 0 {
		G = s
		goto f
	}
	ch = *(*int32)(unsafe.Add(a, uint32(t+4)))
	if ch != 0 {
		goto Y
	}
	G = s + 1
	goto f
O:
	ab = 0
	cd = m.G1
	ce = Fn10751(m, l3, au, b+64, ab, b+56, l2, K, cd+90432, ab)
	a = m.M
	if ce < ab {
		goto g
	}
	goto u
p:
	if l2 != 2 {
		goto Q
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l1)))
	ax = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < ax {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = ax + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Z
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < ay {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = ay + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aa
	goto j
q:
	X = *(*int32)(unsafe.Add(a, uint32(l1)))
	aw = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < aw {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = aw + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = X
	Y = 0
	b8 = m.G1
	b9 = Fn10751(m, l3, au, b+64, Y, b+56, l2, K, b8+90432, Y)
	a = m.M
	if b9 < Y {
		goto g
	}
	if 1 < uint32(l2) {
		goto j
	}
	goto u
P:
	W = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	av = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < av {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = av + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = W
	goto q
Y:
	ci = *(*int32)(unsafe.Add(a, uint32(t+8)))
	if ci == 0 {
		goto R
	}
	cj = *(*int32)(unsafe.Add(a, uint32(t+12)))
	if cj == 0 {
		goto S
	}
	aD = s + 4
	if aD != 2 {
		s = aD
		t = t + 16
		goto X
	}
	goto j
T:
	aG = m.Env.PyErr_Occurred(m)
	a = m.M
	if aG == 0 {
		goto v
	}
	cm = m.G18
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	co = m.Env.PyErr_GivenExceptionMatches(m, aG, cn)
	a = m.M
	if co != 0 {
		goto ad
	}
	g = 83
	goto b
v:
	aH = Fn10627(m, af)
	a = m.M
	if aH != 0 {
		p = aH
		goto r
	}
	g = 83
	goto b
ad:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto v
U:
	aJ = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aJ {
		goto w
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aK
	if aK != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
w:
	if aI == 0 {
		goto ae
	}
	cp = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[179])))
	cq = *(*int32)(unsafe.Add(a, uint32(o)+4))
	aM = *(*int32)(unsafe.Add(a, uint32(cq)+72))
	if aM == 0 {
		goto af
	}
	cr = m.T0[aM].(func(*base.Module, int32, int32) int32)(m, o, aL)
	a = m.M
	i = cr
ag:
	aN = 84
	if i == 0 {
		g = aN
		goto b
	}
	ct = m.G9
	if i == ct {
		goto x
	}
	cu = m.G10
	if i == cu {
		goto x
	}
	cv = m.G5
	if i != cv {
		goto ah
	}
x:
	cw = m.G9
	aQ = base.B2i32(i == cw)
ai:
	aR = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aR {
		goto y
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aS
	if aS != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
y:
	if aQ == 0 {
		goto z
	}
	cy = m.G1
	aT = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[179])))
	cz = *(*int32)(unsafe.Add(a, uint32(l)+4))
	aU = *(*int32)(unsafe.Add(a, uint32(cz)+72))
	if aU == 0 {
		goto aj
	}
	cA = m.T0[aU].(func(*base.Module, int32, int32) int32)(m, l, aT)
	a = m.M
	j = cA
ak:
	if j == 0 {
		g = aN
		goto b
	}
	cC = m.G9
	if j == cC {
		goto A
	}
	cD = m.G10
	if j == cD {
		goto A
	}
	cE = m.G5
	if j != cE {
		goto al
	}
A:
	cF = m.G9
	aW = base.B2i32(j == cF)
am:
	aX = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aX {
		goto B
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aY
	if aY != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
B:
	if aW == 0 {
		goto z
	}
	aZ = m.G1
	cG = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[177])))
	ag = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[180])))
	cH = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	x = m.Env.X_PyDict_GetItem_KnownHash(m, cG, ag, cH)
	a = m.M
	if x == 0 {
		goto an
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < a0 {
		k = x
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = a0 + 1
	k = x
C:
	cL = m.G1
	a3 = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[184])))
	cM = *(*int32)(unsafe.Add(a, uint32(k)+4))
	a4 = *(*int32)(unsafe.Add(a, uint32(cM)+72))
	if a4 == 0 {
		goto ao
	}
	cN = m.T0[a4].(func(*base.Module, int32, int32) int32)(m, k, a3)
	a = m.M
	n = cN
ap:
	O = *(*int32)(unsafe.Add(a, uint32(k)))
	if n == 0 {
		goto aq
	}
	if 1073741823 < O {
		goto D
	}
	a5 = O + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = a5
	if a5 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
D:
	cP = *(*int32)(unsafe.Add(a, uint32(n)+4))
	cQ = m.G23
	if cP == cQ {
		goto ar
	}
	ba = b + 68
	u = 0
	y = n
	bb = -2147483646
as:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = u
	bc = 0
	f = Fn10622(m, y, ba, bb, bc)
	a = m.M
	if u == bc {
		goto n
	}
	bd = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bd {
		goto n
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = be
	if be != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
n:
	bf = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bf {
		goto E
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bg
	if bg != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
E:
	P = 86
	if f == 0 {
		g = P
		goto b
	}
	cR = m.G9
	if f == cR {
		goto F
	}
	cS = m.G10
	if f == cS {
		goto F
	}
	cT = m.G5
	if f != cT {
		goto at
	}
F:
	cU = m.G9
	bl = base.B2i32(f == cU)
au:
	q = *(*int32)(unsafe.Add(a, uint32(f)))
	if bl != 0 {
		goto av
	}
	if 1073741823 < q {
		goto G
	}
	bm = q + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bm
	if bm != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
G:
	cV = m.G1
	bn = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[182])))
	cW = *(*int32)(unsafe.Add(a, uint32(o)+4))
	bo = *(*int32)(unsafe.Add(a, uint32(cW)+72))
	if bo == 0 {
		goto aw
	}
	cX = m.T0[bo].(func(*base.Module, int32, int32) int32)(m, o, bn)
	a = m.M
	e = cX
ax:
	if e == 0 {
		g = P
		goto b
	}
	cZ = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[182])))
	c0 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	bq = *(*int32)(unsafe.Add(a, uint32(c0)+72))
	if bq == 0 {
		goto ay
	}
	c1 = m.T0[bq].(func(*base.Module, int32, int32) int32)(m, l, bp)
	a = m.M
	d = c1
az:
	if d != 0 {
		goto aA
	}
	C = e
	v = 0
H:
	bO = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bO {
		goto I
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bP
	if bP != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
I:
	if v == 0 {
		g = P
		goto b
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bQ {
		g = P
		goto b
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bR
	bS = 86
	if bR == 0 {
		ar = v
		as = bS
		goto t
	}
	g = bS
	goto b
ae:
	cx = m.G1
	N = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[183])))
	aP = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < aP {
		h = N
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = aP + 1
	h = N
	goto c
af:
	cs = m.Env.PyObject_GetAttr(m, o, aL)
	a = m.M
	i = cs
	goto ag
ah:
	aO = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	if 0 <= aO {
		aQ = aO
		goto ai
	}
	E = i
	F = 84
	goto s
z:
	dF = m.G9
	dG = m.G10
	if o == l {
		goto aB
	}
	D = dF
aC:
	bT = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bT {
		h = D
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = bT + 1
	h = D
	goto c
aj:
	cB = m.Env.PyObject_GetAttr(m, l, aT)
	a = m.M
	j = cB
	goto ak
al:
	aV = m.Env.PyObject_IsTrue(m, j)
	a = m.M
	if 0 <= aV {
		aW = aV
		goto am
	}
	E = j
	F = 84
	goto s
an:
	a1 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a1 == 0 {
		goto J
	}
	cI = m.G18
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	cK = m.Env.PyErr_GivenExceptionMatches(m, a1, cJ)
	a = m.M
	if cK != 0 {
		goto aD
	}
	g = 86
	goto b
J:
	a2 = Fn10627(m, ag)
	a = m.M
	if a2 != 0 {
		k = a2
		goto C
	}
	g = 86
	goto b
aD:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto J
ao:
	cO = m.Env.PyObject_GetAttr(m, k, a3)
	a = m.M
	n = cO
	goto ap
aq:
	if O <= 1073741823 {
		goto aE
	}
	g = 86
	goto b
ar:
	ah = *(*int32)(unsafe.Add(a, uint32(n)+8))
	ai = *(*int32)(unsafe.Add(a, uint32(n)+12))
	a6 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < a6 {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = a6 + 1
aF:
	a7 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < a7 {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = a7 + 1
aG:
	a8 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < a8 {
		goto K
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = a9
	if a9 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
K:
	ba = b + 64
	u = ai
	y = ah
	bb = 3
	goto as
at:
	bh = 0
	bi = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if bh <= bi {
		bl = bi
		goto au
	}
	C = f
	v = bh
	goto H
aE:
	bj = O + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bj
	bk = 86
	if bj != 0 {
		g = bk
		goto b
	}
	ar = k
	as = bk
	goto t
ay:
	c2 = m.Env.PyObject_GetAttr(m, l, bp)
	a = m.M
	d = c2
	goto az
av:
	if 1073741823 < q {
		h = f
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = q + 1
	if q == 1073741823 {
		h = f
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = q
	if q != 0 {
		h = f
		goto c
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	h = f
	goto c
aw:
	cY = m.Env.PyObject_GetAttr(m, o, bn)
	a = m.M
	e = cY
	goto ax
aA:
	z = *(*int32)(unsafe.Add(a, uint32(e)+4))
	c3 = m.G34
	if z != c3 {
		goto aH
	}
	br = *(*int32)(unsafe.Add(a, uint32(d)+4))
	c4 = m.G34
	if br != c4 {
		goto aI
	}
	dL = *(*float64)(unsafe.Add(a, uint32(d)+8))
	dM = *(*float64)(unsafe.Add(a, uint32(e)+8))
	c5 = m.G9
	if base.F64_eq(dM, dL) != 0 {
		goto e
	}
	c = c5
a:
	bK = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bK {
		goto L
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bL
	if bL != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
L:
	bM = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bM {
		goto M
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bN
	if bN != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
M:
	B = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < B {
		h = c
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = B + 1
	if B == 1073741823 {
		h = c
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = B
	if B != 0 {
		h = c
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	h = c
	goto c
k:
	bJ = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bJ {
		c = r
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = bJ + 1
	c = r
	goto a
N:
	dE = m.G10
	r = dE
	goto k
o:
	dD = m.G9
	if aq != 0 {
		r = dD
		goto k
	}
	goto N
e:
	dC = m.G10
	c = dC
	goto a
d:
	bI = m.Env.PyObject_RichCompare(m, e, d, int32(3))
	a = m.M
	if bI == 0 {
		C = e
		v = d
		goto H
	}
	c = bI
	goto a
aH:
	da = m.G12
	if z != da {
		goto aJ
	}
	if e == d {
		goto e
	}
	bv = *(*int32)(unsafe.Add(a, uint32(d)+4))
	db = m.G12
	if bv != db {
		goto aK
	}
	Q = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ak = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if Q != ak {
		goto aL
	}
	A = int32(uint32(Q) >> 3)
aM:
	if A == 0 {
		goto N
	}
	if A == 1 {
		goto aN
	}
	bA = A<<2 + 8
	al = e + bA
	am = A
	an = d + bA
aO:
	de = *(*int32)(unsafe.Add(a, uint32(al)))
	df = *(*int32)(unsafe.Add(a, uint32(an)))
	ao = de - df
	if uint32(am) < 2 {
		aq = ao
		goto o
	}
	bB = -4
	if ao == 0 {
		al = al + bB
		am = am + -1
		an = an + bB
		goto aO
	}
	aq = ao
	goto o
aI:
	c6 = m.G12
	if br != c6 {
		goto d
	}
	I = *(*float64)(unsafe.Add(a, uint32(e)+8))
	aj = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 15 < uint32(aj) {
		goto aP
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	c8 = m.G9
	if base.F64_eq(I, base.F64_convert_i32_s(c7*(1-aj&3))) != 0 {
		goto e
	}
	c = c8
	goto a
aP:
	c9 = m.G9
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(I)<<1) {
		c = c9
		goto a
	}
	bs = aj & 3
	if base.F64_ge(I, float64(0)) == 0 {
		goto aQ
	}
	bt = m.G9
	if 1 < uint32(bs) {
		c = bt
		goto a
	}
	if base.F64_lt(I, float64(1.073741824e+09)) == 0 {
		goto d
	}
	c = bt
	goto a
aQ:
	bu = m.G9
	if bs == 0 {
		c = bu
		goto a
	}
	if base.F64_gt(I, float64(-1.073741824e+09)) == 0 {
		goto d
	}
	c = bu
	goto a
aN:
	dA = *(*int32)(unsafe.Add(a, uint32(e)+12))
	dB = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aq = dA - dB
	goto o
aJ:
	dk = m.G14
	if z != dk {
		goto aR
	}
	if e == d {
		goto e
	}
	dl = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dm = m.G14
	if dl != dm {
		goto d
	}
	dn = m.G9
	do = m.G10
	dp = m.Env.PyUnicode_Equal(m, e, d)
	a = m.M
	if dp != 0 {
		goto aS
	}
	bF = dn
aT:
	c = bF
	goto a
aK:
	dg = m.G34
	if bv != dg {
		goto d
	}
	J = *(*float64)(unsafe.Add(a, uint32(d)+8))
	ap = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if 15 < uint32(ap) {
		goto aU
	}
	dh = *(*int32)(unsafe.Add(a, uint32(e)+12))
	di = m.G9
	if base.F64_ne(J, base.F64_convert_i32_s(dh*(1-ap&3))) != 0 {
		c = di
		goto a
	}
	goto e
aL:
	dc = m.G9
	bw = 3
	bx = Q & bw
	if bx != ak&bw {
		r = dc
		goto k
	}
	dd = m.G9
	by = 3
	bz = int32(uint32(Q) >> (uint(by) % 32))
	if base.B2i32(bz-int32(uint32(ak)>>(uint(by)%32)) != 0)&base.B2i32(bx != 1) != 0 {
		r = dd
		goto k
	}
	A = bz
	goto aM
aU:
	dj = m.G9
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(J)<<1) {
		c = dj
		goto a
	}
	bC = ap & 3
	if base.F64_ge(J, float64(0)) == 0 {
		goto aV
	}
	bD = m.G9
	if 1 < uint32(bC) {
		c = bD
		goto a
	}
	if base.F64_lt(J, float64(1.073741824e+09)) != 0 {
		c = bD
		goto a
	}
	goto d
aV:
	bE = m.G9
	if bC == 0 {
		c = bE
		goto a
	}
	if base.F64_gt(J, float64(-1.073741824e+09)) == 0 {
		goto d
	}
	c = bE
	goto a
aR:
	dq = m.G13
	if z != dq {
		goto aW
	}
	if e == d {
		goto e
	}
	bG = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dr = m.G13
	if bG != dr {
		goto aX
	}
	ds = Fn10769(m, e, d)
	a = m.M
	c = ds
	goto a
aS:
	bF = do
	goto aT
aW:
	dv = m.G36
	if z != dv {
		goto d
	}
	if e == d {
		goto e
	}
	bH = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dw = m.G36
	if bH != dw {
		goto aY
	}
	dx = Fn10771(m, e, d)
	a = m.M
	c = dx
	goto a
aX:
	dt = m.G36
	if bG != dt {
		goto d
	}
	du = Fn10770(m, e, d)
	a = m.M
	c = du
	goto a
aY:
	dy = m.G13
	if bH != dy {
		goto d
	}
	dz = Fn10772(m, e, d)
	a = m.M
	c = dz
	goto a
aB:
	D = dG
	goto aC
}
func Fn11620(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cD, b, aB, cE, N, aC, ak, aD, al, aE, cF, cG, am, aF, an, aG int32
	var O, cH, cI, cJ, cK, cL, aH, ao, ap, aI, cM, aJ, aK, aq, u, v int32
	var cN, cO, cP, cQ, aL, aM, cR, ar, cS, as, cT, C, aN, aO, cU, cV int32
	var cW, aP, h, cX, aQ, cY, aR, cZ, c0, l, aS, aT, c1, aU, c2, aV int32
	var c3, c4, o, aW, e, aX, aY, aZ, a0, at, c5, a1, a2, c6, c7, c8 int32
	var c9, da, db, dc, dd, de, df, dg, P, a3, dh, Q, au, a4, g, a5 int32
	var di, dj, dk, a6, p, a7, a8, a9, dl, av, dm, D, ba, bb, dn, do int32
	var dp, bc, i, dq, bd, dr, be, ds, dt, j, bf, bg, du, dv, aw, ax int32
	var bh, bi, bj, bk, bl, w, E, bm, d, bn, bo, bp, bq, br, R, bs int32
	var dw, bt, bu, F, dx, dy, bv, bw, bx, by, k, bz, G, S, T, U int32
	var V, dz, c, dA, bA, W, bB, bC, bD, bE, bF, bG, dB, dC, bH, dD int32
	var dE, dF, H, bI, bJ, bK, bL, bM, dG, dH, bN, f, bO, bP, dI, dJ int32
	var dK, dL, bQ, bR, bS, bT, bU, dM, dN, bV, dO, dP, I, bW, bX, bY int32
	var bZ, b0, b1, b2, b3, b4, b5, b6, b7, q, r, b8, b9, X, Y, Z int32
	var aa, ca, cb, cc, ab, ay, cd, ce, cf, ac, ad, ae, cg, ch, az, ci int32
	var cj, ck, cl, cm, x, y, J, cn, aA, z, A, B, co, cp, s, t int32
	var cq, cr, n, af, cs, ct, ag, cu, cv, K, ah, dQ, dR, dS, ai, cw int32
	var cx, aj, cy, cz, cA, L int32
	var dT, cB, cC int64
	_, _, _, _ = cJ, dx, dH, dS
	cD = m.G0
	b = cD - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	aB = m.G1
	cE = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[185])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cE
	dT = *(*int64)(unsafe.Add(a, uint32(aB)+uint32(_consts[186])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = dT
	if l3 == 0 {
		goto r
	}
	N = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if N < 0 {
		goto c
	}
	if N == 0 {
		goto r
	}
	aC = l1 + l2<<2
	switch l2 {
	case 0:
		goto X
	case 1:
		goto s
	case 2:
		goto Y
	default:
	}
Z:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	O = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = O + 65719
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = O + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = O + 20997
	cH = m.G15
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	cJ = m.Env.PyErr_Format(m, cI, O+99579, b)
	a = m.M
d:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aj == 0 {
		goto i
	}
	cy = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < cy {
		goto i
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = cz
	if cz != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
i:
	cA = m.G1
	Fn11523(m, cA+65689, 77, cA+2439)
	a = m.M
	L = 0
e:
	m.G0 = b + 96
	return L
c:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if ai == 0 {
		goto d
	}
	cw = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < cw {
		goto d
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = cx
	if cx != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	ah = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ah + 65719
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ah + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ah + 20997
	dQ = m.G15
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	dS = m.Env.PyErr_Format(m, dR, ah+99579, b+32)
	a = m.M
	goto c
aa:
	K = u + 2
	goto b
ab:
	K = u + 3
	goto b
f:
	aM = m.G1
	cR = *(*int32)(unsafe.Add(a, uint32(b)+60))
	ar = *(*int32)(unsafe.Add(a, uint32(b)+56))
	cS = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[187])))
	as = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[188])))
	cT = *(*int32)(unsafe.Add(a, uint32(as)+12))
	C = m.Env.X_PyDict_GetItem_KnownHash(m, cS, as, cT)
	a = m.M
	if C == 0 {
		goto ac
	}
	aN = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aN {
		h = C
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = aN + 1
	h = C
t:
	cX = m.G1
	aQ = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[189])))
	cY = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aR = *(*int32)(unsafe.Add(a, uint32(cY)+72))
	if aR == 0 {
		goto ad
	}
	cZ = m.T0[aR].(func(*base.Module, int32, int32) int32)(m, h, aQ)
	a = m.M
	l = cZ
ae:
	if l == 0 {
		cc = h
		goto u
	}
	aS = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aS {
		goto v
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aT
	if aT != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
v:
	c1 = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[190])))
	c2 = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	aV = *(*int32)(unsafe.Add(a, uint32(c2)+72))
	if aV == 0 {
		goto af
	}
	c3 = m.T0[aV].(func(*base.Module, int32, int32) int32)(m, ar, aU)
	a = m.M
	o = c3
ag:
	if o == 0 {
		cf = l
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = o
	aW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aW
	e = Fn11548(m, l, b+84, -2147483647)
	a = m.M
	if e == aW {
		ab = o
		ay = l
		goto x
	}
	aX = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aX {
		goto y
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aY
	if aY != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
y:
	aZ = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aZ {
		goto z
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = a0
	if a0 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
z:
	at = *(*int32)(unsafe.Add(a, uint32(e)+4))
	c5 = m.G14
	if at != c5 {
		goto ah
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(e)))
	if a1 <= 1073741823 {
		goto ai
	}
	g = e
j:
	a5 = m.G1
	di = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[191])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = di
	dj = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[192])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = dj
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = g
	dk = *(*int32)(unsafe.Add(a, uint32(g)+8))
	a6 = *(*int32)(unsafe.Add(a, uint32(g)+16))
	p = Fn11616(m, b+80, dk+3, a6<<25>>31+int32(uint32(a6)>>2)&7)
	a = m.M
	if p == 0 {
		cc = g
		goto u
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a7 {
		goto A
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a8
	if a8 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
A:
	a9 = m.G1
	dl = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[187])))
	av = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[188])))
	dm = *(*int32)(unsafe.Add(a, uint32(av)+12))
	D = m.Env.X_PyDict_GetItem_KnownHash(m, dl, av, dm)
	a = m.M
	if D == 0 {
		goto aj
	}
	ba = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < ba {
		i = D
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = ba + 1
	i = D
B:
	dq = m.G1
	bd = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[193])))
	dr = *(*int32)(unsafe.Add(a, uint32(i)+4))
	be = *(*int32)(unsafe.Add(a, uint32(dr)+72))
	if be == 0 {
		goto ak
	}
	ds = m.T0[be].(func(*base.Module, int32, int32) int32)(m, i, bd)
	a = m.M
	j = ds
al:
	if j != 0 {
		goto am
	}
	ac = p
	ad = i
	ae = 87
an:
	cg = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cg {
		x = 0
		y = ac
		J = ae
		goto g
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = ch
	az = 0
	if ch == az {
		cj = az
		ck = ac
		cl = ad
		cm = ae
		goto C
	}
	x = az
	y = ac
	J = ae
g:
	cn = m.G1
	Fn11523(m, cn+65689, J, cn+2439)
	a = m.M
	aA = 0
	if y == aA {
		s = x
		t = aA
		goto k
	}
	z = x
	A = y
	B = aA
l:
	co = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < co {
		s = z
		t = B
		goto k
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = cp
	if cp != 0 {
		s = z
		t = B
		goto k
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	s = z
	t = B
k:
	if s == 0 {
		n = t
		goto h
	}
	cq = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cq {
		n = t
		goto h
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cr
	if cr != 0 {
		n = t
		goto h
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	n = t
h:
	af = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if af == 0 {
		goto m
	}
	cs = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < cs {
		goto m
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = ct
	if ct != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
m:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if ag == 0 {
		L = n
		goto e
	}
	cu = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cu {
		L = n
		goto e
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = cv
	if cv != 0 {
		L = n
		goto e
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
	L = n
	goto e
D:
	aH = (2 - l2) & 3
	if aH == 0 {
		aq = l2
		goto ao
	}
	ao = l2
	ap = b + 56 + l2<<2
	aI = aH
ap:
	cM = *(*int32)(unsafe.Add(a, uint32(ap)))
	if cM == 0 {
		K = ao
		goto b
	}
	aJ = ao + 1
	aK = aI + -1
	if aK != 0 {
		ao = aJ
		ap = ap + 4
		aI = aK
		goto ap
	}
	aq = aJ
ao:
	if uint32(l2+1) < 3 {
		goto f
	}
	u = aq
	v = b + 56 + aq<<2
aq:
	cN = *(*int32)(unsafe.Add(a, uint32(v)))
	if cN == 0 {
		K = u
		goto b
	}
	cO = *(*int32)(unsafe.Add(a, uint32(v+4)))
	if cO != 0 {
		goto ar
	}
	K = u + 1
	goto b
X:
	cK = m.G1
	cL = Fn11608(m, l3, aC, b+80, b+56, l2, N, cK+65719)
	a = m.M
	if cL < 0 {
		goto c
	}
	goto D
r:
	if l2 != 2 {
		goto Z
	}
	am = *(*int32)(unsafe.Add(a, uint32(l1)))
	aF = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < aF {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = aF + 1
as:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = am
	an = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aG = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < aG {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = aG + 1
at:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = an
	goto f
s:
	al = *(*int32)(unsafe.Add(a, uint32(l1)))
	aE = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < aE {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = aE + 1
au:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = al
	cF = m.G1
	cG = Fn11608(m, l3, aC, b+80, b+56, l2, N, cF+65719)
	a = m.M
	if cG < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto D
Y:
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < aD {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = aD + 1
av:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ak
	goto s
ar:
	cP = *(*int32)(unsafe.Add(a, uint32(v+8)))
	if cP == 0 {
		goto aa
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(v+12)))
	if cQ == 0 {
		goto ab
	}
	aL = u + 4
	if aL != 2 {
		u = aL
		v = v + 16
		goto aq
	}
	goto f
C:
	m.Env.X_Py_Dealloc(m, cl)
	a = m.M
	x = cj
	y = ck
	J = cm
	goto g
n:
	ci = m.G1
	Fn11523(m, ci+65689, 86, ci+2439)
	a = m.M
	n = 0
	goto h
ac:
	aO = m.Env.PyErr_Occurred(m)
	a = m.M
	if aO == 0 {
		goto aw
	}
	cU = m.G18
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	cW = m.Env.PyErr_GivenExceptionMatches(m, aO, cV)
	a = m.M
	if cW == 0 {
		goto n
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aw:
	aP = Fn11526(m, as)
	a = m.M
	if aP == 0 {
		goto n
	}
	h = aP
	goto t
ad:
	c0 = m.Env.PyObject_GetAttr(m, h, aQ)
	a = m.M
	l = c0
	goto ae
w:
	ac = 0
	ad = cf
	ae = 86
	goto an
x:
	cd = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cd {
		goto E
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = ce
	if ce != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
E:
	if ay == 0 {
		goto n
	}
	cf = ay
	goto w
u:
	ab = cc
	ay = 0
	goto x
af:
	c4 = m.Env.PyObject_GetAttr(m, ar, aU)
	a = m.M
	o = c4
	goto ag
F:
	ca = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < ca {
		x = X
		y = Y
		J = aa
		goto g
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = cb
	if cb != 0 {
		x = X
		y = Y
		J = aa
		goto g
	}
	cj = X
	ck = Y
	cl = Z
	cm = aa
	goto C
G:
	if 1073741823 < au {
		g = Q
		goto j
	}
	a4 = au + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a4
	if a4 != 0 {
		g = Q
		goto j
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	g = Q
	goto j
ah:
	c6 = m.G12
	if at != c6 {
		goto ax
	}
	c7 = m.G12
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)+44))
	c9 = m.T0[c8].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	P = c9
H:
	if P != 0 {
		goto ay
	}
	a3 = 0
	X = a3
	Y = a3
	Z = e
	aa = 86
	goto F
ai:
	a2 = a1 + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = a2
	Q = e
	au = a2
	goto G
ax:
	da = m.G34
	if at == da {
		db = m.G34
		dc = *(*int32)(unsafe.Add(a, uint32(db)+44))
		dd = m.T0[dc].(func(*base.Module, int32) int32)(m, e)
		a = m.M
		P = dd
		goto H
	}
	de = m.G1
	df = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[194])))
	dg = m.Env.PyObject_Format(m, e, df)
	a = m.M
	P = dg
	goto H
ay:
	dh = *(*int32)(unsafe.Add(a, uint32(e)))
	Q = P
	au = dh
	goto G
I:
	z = b9
	A = p
	B = 0
	goto l
a:
	b8 = m.G1
	Fn11523(m, b8+65689, r, b8+2439)
	a = m.M
	b9 = q
	goto I
o:
	q = 0
	r = 87
	goto a
aj:
	bb = m.Env.PyErr_Occurred(m)
	a = m.M
	if bb == 0 {
		goto az
	}
	dn = m.G18
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	dp = m.Env.PyErr_GivenExceptionMatches(m, bb, do)
	a = m.M
	if dp == 0 {
		goto o
	}
	m.Env.PyErr_Clear(m)
	a = m.M
az:
	bc = Fn11526(m, av)
	a = m.M
	if bc == 0 {
		goto o
	}
	i = bc
	goto B
ak:
	dt = m.Env.PyObject_GetAttr(m, i, bd)
	a = m.M
	j = dt
	goto al
am:
	bf = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bf {
		goto J
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bg
	if bg != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
J:
	du = *(*int32)(unsafe.Add(a, uint32(j)+4))
	dv = m.G23
	if du == dv {
		goto aA
	}
	bl = b + 72
	w = 0
	E = j
	bm = -2147483646
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cR
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = w
	d = Fn11548(m, E, bl, bm)
	a = m.M
	if w == 0 {
		goto p
	}
	bn = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bn {
		goto p
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bo
	if bo != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
p:
	bp = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bp {
		goto K
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bq
	if bq != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
K:
	if d == 0 {
		goto o
	}
	br = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[195])))
	bs = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[196])))
	if bs < 1 {
		goto L
	}
	dw = *(*int32)(unsafe.Add(a, uint32(R)+16))
	if dw != 16 {
		goto L
	}
	bt = m.G1
	bu = bs + -1
	*(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[196]))) = bu
	F = *(*int32)(unsafe.Add(a, uint32(bt+938756+bu<<2)+608))
	cB = 0
	*(*int64)(unsafe.Add(a, uint32(F)+8)) = cB
	*(*int64)(unsafe.Add(a, uint32(F))) = cB
	dx = m.Env.PyObject_Init(m, F, R)
	a = m.M
	m.Env.PyObject_GC_Track(m, F)
	a = m.M
	k = F
aC:
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = d
	bz = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bz {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bz + 1
aD:
	G = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[197])))
	T = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[198])))
	U = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[199])))
	V = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[200])))
	dz = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[201])))
	c = m.Env.X_PyObject_GC_New(m, dz)
	a = m.M
	if c == 0 {
		H = k
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = k
	dA = m.G2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = dA + 6427
	bA = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bA {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = bA + 1
aE:
	W = 0
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = W
	*(*uint8)(unsafe.Add(a, uint32(c)+60)) = uint8(W)
	cC = 0
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = cC
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = cC
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = W
	if T == W {
		goto M
	}
	bB = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bB {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = bB + 1
M:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = T
	if U == 0 {
		goto N
	}
	bC = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bC {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = bC + 1
N:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = U
	if S == 0 {
		goto O
	}
	bD = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bD {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = bD + 1
O:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = S
	if V == 0 {
		goto P
	}
	bE = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bE {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = bE + 1
P:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = V
	m.Env.PyObject_GC_Track(m, c)
	a = m.M
	bF = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bF {
		goto Q
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bG
	if bG != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
Q:
	dB = int32(*(*uint8)(unsafe.Add(a, uint32(c)+60)))
	dC = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+60)) = uint8(dC)
	bH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bH
	if dB == bH {
		goto aF
	}
	dD = m.G1
	dE = m.G26
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	m.Env.PyErr_SetString(m, dF, dD+44080)
	a = m.M
aG:
	X = d
	Y = p
	Z = c
	aa = 88
	goto F
aA:
	aw = *(*int32)(unsafe.Add(a, uint32(j)+8))
	ax = *(*int32)(unsafe.Add(a, uint32(j)+12))
	bh = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < bh {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = bh + 1
aH:
	bi = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < bi {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = bi + 1
aI:
	bj = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bj {
		goto R
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bk
	if bk != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
R:
	bl = b + 68
	w = ax
	E = aw
	bm = 3
	goto aB
aJ:
	b5 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < b5 {
		goto S
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = b6
	if b6 != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
S:
	b7 = m.G1
	Fn11523(m, b7+65689, 88, b7+2439)
	a = m.M
	b9 = d
	goto I
aK:
	b2 = m.G5
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < b3 {
		z = d
		A = p
		B = b2
		goto l
	}
	b4 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b4))) = b3 + 1
	z = d
	A = p
	B = b4
	goto l
T:
	m.Env.X_Py_Dealloc(m, b1)
	a = m.M
	q = d
	r = b0
	goto a
aF:
	dG = m.G5
	dH = Fn11539(m, c, dG, b+68)
	a = m.M
	bN = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+60)) = uint8(bN)
	f = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if f == bN {
		goto aG
	}
	bO = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bO {
		goto U
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bP
	if bP != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
U:
	dI = m.G9
	if f == dI {
		goto V
	}
	dJ = m.G10
	if f == dJ {
		goto V
	}
	dK = m.G5
	if f != dK {
		goto aL
	}
V:
	dL = m.G9
	bR = base.B2i32(f == dL)
aM:
	bS = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bS {
		goto W
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bT
	if bT != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
W:
	if bR == 0 {
		goto aK
	}
	bU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bU
	dM = m.G1
	dN = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[202])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = dN
	bV = 89
	dO = m.G26
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	I = Fn11548(m, dP, b+72, -2147483647)
	a = m.M
	if I == bU {
		q = d
		r = bV
		goto a
	}
	bW = 0
	Fn11557(m, I, bW, bW)
	a = m.M
	bX = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bX {
		q = d
		r = bV
		goto a
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bY
	bZ = 89
	if bY != 0 {
		q = d
		r = bZ
		goto a
	}
	b0 = bZ
	b1 = I
	goto T
q:
	bI = 88
	bJ = m.G1
	Fn11523(m, bJ+24945, bI, bJ+2439)
	a = m.M
	bK = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bK {
		q = d
		r = bI
		goto a
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bL
	bM = 88
	if bL == 0 {
		b0 = bM
		b1 = H
		goto T
	}
	q = d
	r = bM
	goto a
L:
	dy = *(*int32)(unsafe.Add(a, uint32(R)+152))
	bv = m.T0[dy].(func(*base.Module, int32, int32) int32)(m, R, 0)
	a = m.M
	if bv != 0 {
		k = bv
		goto aC
	}
	bw = m.G5
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < bx {
		H = bw
		goto q
	}
	by = m.G5
	*(*int32)(unsafe.Add(a, uint32(by))) = bx + 1
	H = by
	goto q
aL:
	bQ = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if bQ < 0 {
		goto aJ
	}
	bR = bQ
	goto aM
}
