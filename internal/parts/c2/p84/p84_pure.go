//go:build !arm64 && !amd64

package p84

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p83"
	"unsafe"
)

func Fn433(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cG, b, aC, cH, P, aD, af, aE, ag, aF, ah, cI, cJ, ai, aG, aj int32
	var aH, Q, cK, cL, cM, ak, cN, cO, aI, al, am, aJ, cP, aK, aL, an int32
	var v, w, cQ, cR, cS, cT, aM, d, g, aN, cU, aO, cV, aP, cW, cX int32
	var h, cY, cZ, c0, c1, aQ, aR, aS, c2, aT, c3, aU, c4, c5, n, A int32
	var aV, aW, aX, aY, c6, aZ, c7, a0, c8, c9, j, da, db, dc, dd, a1 int32
	var a2, a3, a4, de, a5, df, a6, dg, dh, o, a7, a8, a9, di, ba, dj int32
	var dk, dl, dm, B, ao, bb, bc, dn, bd, do, dp, dq, dr, ds, be, dt int32
	var bf, du, C, bg, dv, bh, dw, bi, R, dx, dy, dz, bj, bk, x, dA int32
	var dB, y, bl, bm, ap, dC, dD, D, bn, bo, S, bp, bq, br, bs, dE int32
	var bt, dF, bu, dG, dH, i, bv, bw, bx, dI, dJ, c, by, bz, bA, bB int32
	var dK, dL, dM, dN, bC, bD, dO, T, dP, dQ, dR, bE, z, dS, bF, bG int32
	var dT, bH, aq, bI, bJ, dU, dV, dW, dX, E, ar, bK, bL, dY, bM, bN int32
	var bO, F, as, bP, bQ, U, dZ, bR, bS, bT, d0, d1, d2, at, d3, d4 int32
	var bU, bV, d5, G, au, bW, bX, k, bY, d6, bZ, d7, b0, d8, d9, l int32
	var V, ea, b1, eb, b2, ec, ed, p, ee, ef, b3, b4, b5, b6, b7, b8 int32
	var b9, ca, cb, q, r, s, cc, cd, av, eg, eh, H, aw, ce, cf, ax int32
	var ei, ej, I, cg, ch, ay, ci, cj, ck, az, aA, cl, J, cm, cn, co int32
	var cp, W, X, Y, e, f, Z, cq, cr, cs, aB, K, L, ct, cu, t int32
	var u, cv, cw, aa, cx, cy, ab, cz, cA, N, ac, ek, el, em, ad, cB int32
	var cC, ae, cD, cE, cF, O int32
	var en int64
	_, _ = cM, em
	cG = m.G0
	b = cG - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	aC = m.G1
	cH = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cH
	en = *(*int64)(unsafe.Add(a, uint32(aC)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = en
	if l3 == 0 {
		goto w
	}
	P = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if P < 0 {
		goto f
	}
	if P == 0 {
		goto w
	}
	aD = l1 + l2<<2
	switch l2 {
	case 0:
		goto U
	case 1:
		goto x
	case 2:
		goto V
	default:
	}
W:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	Q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = Q + 51209
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = Q + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = Q + 21106
	cK = m.G13
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	cM = m.Env.PyErr_Format(m, cL, Q+104387, b)
	a = m.M
g:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if ae == 0 {
		goto n
	}
	cD = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cD {
		goto n
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = cE
	if cE != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
n:
	cF = m.G1
	Fn225(m, cF+51154, 409, cF+2828)
	a = m.M
	O = 0
h:
	m.G0 = b + 96
	return O
f:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if ad == 0 {
		goto g
	}
	cB = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cB {
		goto g
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = cC
	if cC != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
	goto g
d:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	ac = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ac + 51209
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ac + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ac + 21106
	ek = m.G13
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	em = m.Env.PyErr_Format(m, el, ac+104387, b+32)
	a = m.M
	goto f
X:
	N = v + 2
	goto d
Y:
	N = v + 3
	goto d
i:
	d = *(*int32)(unsafe.Add(a, uint32(b)+60))
	g = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aN
	cU = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[2])))
	cV = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aP = *(*int32)(unsafe.Add(a, uint32(cV)+72))
	if aP == aN {
		goto Z
	}
	cW = m.T0[aP].(func(*base.Module, int32, int32) int32)(m, g, aO)
	a = m.M
	h = cW
aa:
	if h != 0 {
		goto ab
	}
	e = 0
	f = 411
a:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if Z == 0 {
		goto o
	}
	cq = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cq {
		goto o
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = cr
	if cr != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
o:
	cs = m.G1
	Fn225(m, cs+51154, f, cs+2828)
	a = m.M
	aB = 0
	if h == aB {
		t = aB
		u = e
		goto p
	}
	K = aB
	L = e
y:
	ct = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ct {
		t = K
		u = L
		goto p
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cu
	if cu != 0 {
		t = K
		u = L
		goto p
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	t = K
	u = L
p:
	if u == 0 {
		goto q
	}
	cv = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cv {
		goto q
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cw
	if cw != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
q:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if aa == 0 {
		goto r
	}
	cx = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cx {
		goto r
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = cy
	if cy != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
r:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if ab == 0 {
		O = t
		goto h
	}
	cz = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cz {
		O = t
		goto h
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = cA
	if cA != 0 {
		O = t
		goto h
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
	O = t
	goto h
z:
	aI = (2 - l2) & 3
	if aI == 0 {
		an = l2
		goto ac
	}
	al = l2
	am = b + 56 + l2<<2
	aJ = aI
ad:
	cP = *(*int32)(unsafe.Add(a, uint32(am)))
	if cP == 0 {
		N = al
		goto d
	}
	aK = al + 1
	aL = aJ + -1
	if aL != 0 {
		al = aK
		am = am + 4
		aJ = aL
		goto ad
	}
	an = aK
ac:
	if uint32(l2+1) < 3 {
		goto i
	}
	v = an
	w = b + 56 + an<<2
ae:
	cQ = *(*int32)(unsafe.Add(a, uint32(w)))
	if cQ == 0 {
		N = v
		goto d
	}
	cR = *(*int32)(unsafe.Add(a, uint32(w+4)))
	if cR != 0 {
		goto af
	}
	N = v + 1
	goto d
U:
	ak = 0
	cN = m.G1
	cO = Fn351(m, l3, aD, b+64, ak, b+56, l2, P, cN+51209, ak)
	a = m.M
	if cO < ak {
		goto f
	}
	goto z
w:
	if l2 != 2 {
		goto W
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l1)))
	aG = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < aG {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = aG + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ai
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < aH {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = aH + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aj
	goto i
x:
	ag = *(*int32)(unsafe.Add(a, uint32(l1)))
	aF = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < aF {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = aF + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ag
	ah = 0
	cI = m.G1
	cJ = Fn351(m, l3, aD, b+64, ah, b+56, l2, P, cI+51209, ah)
	a = m.M
	if cJ < ah {
		goto f
	}
	if 1 < uint32(l2) {
		goto i
	}
	goto z
V:
	af = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < aE {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = aE + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = af
	goto x
af:
	cS = *(*int32)(unsafe.Add(a, uint32(w+8)))
	if cS == 0 {
		goto X
	}
	cT = *(*int32)(unsafe.Add(a, uint32(w+12)))
	if cT == 0 {
		goto Y
	}
	aM = v + 4
	if aM != 2 {
		v = aM
		w = w + 16
		goto ae
	}
	goto i
Z:
	cX = m.Env.PyObject_GetAttr(m, g, aO)
	a = m.M
	h = cX
	goto aa
ab:
	cY = m.G12
	if d == cY {
		goto A
	}
	cZ = m.G11
	if d == cZ {
		goto A
	}
	c0 = m.G5
	if d != c0 {
		goto ak
	}
A:
	c1 = m.G12
	aS = base.B2i32(d == c1)
al:
	if aS == 0 {
		goto c
	}
	c2 = m.G1
	aT = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[3])))
	c3 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aU = *(*int32)(unsafe.Add(a, uint32(c3)+72))
	if aU == 0 {
		goto am
	}
	c4 = m.T0[aU].(func(*base.Module, int32, int32) int32)(m, h, aT)
	a = m.M
	n = c4
an:
	A = 412
	if n != 0 {
		goto ao
	}
	e = 0
	f = A
	goto a
ak:
	aQ = 0
	aR = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if aQ <= aR {
		aS = aR
		goto al
	}
	e = aQ
	f = 412
	goto a
j:
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
	e = W
	f = Y
	goto a
s:
	cm = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < cm {
		e = aV
		f = A
		goto a
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = cn
	co = 0
	cp = 412
	if cn != 0 {
		e = co
		f = cp
		goto a
	}
	W = co
	X = J
	Y = cp
	goto j
t:
	cl = m.G1
	Fn225(m, cl+51154, aA, cl+2828)
	a = m.M
	K = 0
	L = az
	goto y
B:
	az = c
	aA = 416
	goto t
C:
	av = 416
	eg = m.G1
	eh = *(*int32)(unsafe.Add(a, uint32(eg)+uint32(_consts[4])))
	H = Fn435(m, b+92, eh)
	a = m.M
	if H == 0 {
		e = c
		f = av
		goto a
	}
	aw = *(*int32)(unsafe.Add(a, uint32(b)+92))
	ce = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < ce {
		goto D
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = cf
	if cf != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
D:
	ax = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = H
	ei = m.G26
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	I = Fn236(m, ej, b+68, -2147483647, ax)
	a = m.M
	cg = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < cg {
		goto E
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = ch
	if ch != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
E:
	if I == 0 {
		e = c
		f = av
		goto a
	}
	ay = 0
	Fn273(m, I, ay, ay, ay)
	a = m.M
	ci = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ci {
		e = c
		f = av
		goto a
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = cj
	ck = 416
	if cj == 0 {
		W = c
		X = I
		Y = ck
		goto j
	}
	e = c
	f = ck
	goto a
e:
	cc = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cc {
		e = q
		f = s
		goto a
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cd
	if cd == 0 {
		W = q
		X = r
		Y = s
		goto j
	}
	e = q
	f = s
	goto a
k:
	dE = m.G1
	bt = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[5])))
	dF = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bu = *(*int32)(unsafe.Add(a, uint32(dF)+72))
	if bu == 0 {
		goto ap
	}
	dG = m.T0[bu].(func(*base.Module, int32, int32) int32)(m, g, bt)
	a = m.M
	i = dG
aq:
	bv = 414
	if i != 0 {
		goto ar
	}
	e = 0
	f = bv
	goto a
c:
	dw = m.G1
	bi = 413
	R = m.Env.PyObject_Repr(m, d)
	a = m.M
	if R != 0 {
		goto as
	}
	e = 0
	f = bi
	goto a
am:
	c5 = m.Env.PyObject_GetAttr(m, h, aT)
	a = m.M
	n = c5
	goto an
ao:
	aV = 0
	aW = m.Env.PySequence_Contains(m, d, n)
	a = m.M
	if !(aV <= aW) {
		J = n
		goto s
	}
	aX = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aX {
		goto F
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aY
	if aY != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
F:
	if aW == 1 {
		goto c
	}
	c6 = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[6])))
	c7 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	a0 = *(*int32)(unsafe.Add(a, uint32(c7)+72))
	if a0 == 0 {
		goto at
	}
	c8 = m.T0[a0].(func(*base.Module, int32, int32) int32)(m, h, aZ)
	a = m.M
	j = c8
au:
	if j != 0 {
		goto av
	}
	e = 0
	f = A
	goto a
at:
	c9 = m.Env.PyObject_GetAttr(m, h, aZ)
	a = m.M
	j = c9
	goto au
av:
	da = m.G12
	if j == da {
		goto G
	}
	db = m.G11
	if j == db {
		goto G
	}
	dc = m.G5
	if j != dc {
		goto aw
	}
G:
	dd = m.G12
	a2 = base.B2i32(j == dd)
ax:
	a3 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < a3 {
		goto H
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = a4
	if a4 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
H:
	if a2 == 0 {
		goto I
	}
	de = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[6])))
	df = *(*int32)(unsafe.Add(a, uint32(h)+4))
	a6 = *(*int32)(unsafe.Add(a, uint32(df)+72))
	if a6 == 0 {
		goto ay
	}
	dg = m.T0[a6].(func(*base.Module, int32, int32) int32)(m, h, a5)
	a = m.M
	o = dg
az:
	if o != 0 {
		goto aA
	}
	e = 0
	f = A
	goto a
aw:
	a1 = m.Env.PyObject_IsTrue(m, j)
	a = m.M
	if 0 <= a1 {
		a2 = a1
		goto ax
	}
	J = j
	goto s
I:
	di = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[7])))
	if d == ba {
		goto c
	}
	dj = m.G5
	if d == dj {
		goto k
	}
	dk = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dl = m.G25
	if dk != dl {
		goto aB
	}
	dm = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if dm != 1 {
		goto k
	}
	B = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ao = B & 32
	bb = int32(uint32(B)>>2) & 7
	if bb == 1 {
		goto aC
	}
	if bb != 2 {
		goto aD
	}
	if ao == 0 {
		goto aE
	}
	if B&64 != 0 {
		goto aF
	}
	bc = 28
aG:
	dn = int32(*(*uint16)(unsafe.Add(a, uint32(d+bc))))
	C = dn
l:
	if C == 46 {
		goto c
	}
	goto k
ay:
	dh = m.Env.PyObject_GetAttr(m, h, a5)
	a = m.M
	o = dh
	goto az
aA:
	a7 = m.Env.PySequence_Contains(m, d, o)
	a = m.M
	if !(0 <= a7) {
		J = o
		goto s
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < a8 {
		goto J
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = a9
	if a9 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
J:
	if a7 == 1 {
		goto c
	}
	goto I
aB:
	bg = 0
	dv = m.Env.PyObject_RichCompare(m, d, ba, int32(2))
	a = m.M
	bh = Fn359(m, dv)
	a = m.M
	if bh < bg {
		e = bg
		f = A
		goto a
	}
	if bh == 0 {
		goto k
	}
	goto c
aD:
	if ao == 0 {
		goto aH
	}
	if B&64 != 0 {
		goto aI
	}
	be = 28
aJ:
	bf = d + be
aK:
	du = *(*int32)(unsafe.Add(a, uint32(bf)))
	C = du
	goto l
aE:
	dr = *(*int32)(unsafe.Add(a, uint32(d)+28))
	ds = int32(*(*uint16)(unsafe.Add(a, uint32(dr))))
	C = ds
	goto l
aC:
	if ao == 0 {
		goto aL
	}
	if B&64 != 0 {
		goto aM
	}
	bd = 28
aN:
	do = int32(*(*uint8)(unsafe.Add(a, uint32(d+bd))))
	C = do
	goto l
aF:
	bc = 20
	goto aG
aL:
	dp = *(*int32)(unsafe.Add(a, uint32(d)+28))
	dq = int32(*(*uint8)(unsafe.Add(a, uint32(dp))))
	C = dq
	goto l
aM:
	bd = 20
	goto aN
aH:
	dt = *(*int32)(unsafe.Add(a, uint32(d)+28))
	bf = dt
	goto aK
aI:
	be = 20
	goto aJ
as:
	dx = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[8])))
	dy = *(*int32)(unsafe.Add(a, uint32(R)+4))
	dz = m.G25
	if dy == dz {
		x = R
		goto aO
	}
	bj = 0
	bk = Fn375(m, R, dx)
	a = m.M
	if bk == bj {
		e = bj
		f = bi
		goto a
	}
	x = bk
aO:
	dA = m.G1
	dB = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[9])))
	y = m.Env.PyUnicode_Concat(m, dB, x)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = y
	if y == 0 {
		q = 0
		r = x
		s = 413
		goto e
	}
	bl = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bl {
		goto K
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bm
	if bm != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
K:
	ap = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = y
	dC = m.G26
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	D = Fn236(m, dD, b+68, -2147483647, ap)
	a = m.M
	bn = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bn {
		goto L
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bo
	if bo != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
L:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	if D == 0 {
		az = ap
		aA = 413
		goto t
	}
	S = 0
	Fn273(m, D, S, S, S)
	a = m.M
	bp = *(*int32)(unsafe.Add(a, uint32(D)))
	if !(bp <= 1073741823) {
		e = S
		f = 413
		goto a
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bq
	br = 0
	bs = 413
	if bq != 0 {
		e = br
		f = bs
		goto a
	}
	W = br
	X = D
	Y = bs
	goto j
ap:
	dH = m.Env.PyObject_GetAttr(m, g, bt)
	a = m.M
	i = dH
	goto aq
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = i
	bw = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bw {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = bw + 1
aP:
	bx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bx
	dI = m.G1
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[10])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = i
	c = m.Env.PyObject_VectorcallMethod(m, dJ, b+64, int32(-2147483647), bx)
	a = m.M
	by = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < by {
		goto M
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bz
	if bz != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
M:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	bA = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bA {
		goto N
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bB
	if bB != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
N:
	if c == 0 {
		e = 0
		f = bv
		goto a
	}
	dK = m.G12
	if c == dK {
		goto O
	}
	dL = m.G11
	if c == dL {
		goto O
	}
	dM = m.G5
	if c != dM {
		goto aQ
	}
O:
	dN = m.G12
	bD = base.B2i32(c == dN)
aR:
	if bD != 0 {
		goto aS
	}
	dO = m.G1
	T = m.Env.PyObject_Repr(m, g)
	a = m.M
	if T != 0 {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	goto B
aQ:
	bC = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if 0 <= bC {
		bD = bC
		goto aR
	}
	e = c
	f = 415
	goto a
aS:
	z = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dS = m.G37
	if z != dS {
		goto aU
	}
	bF = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bF == 0 {
		goto m
	}
	bG = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bG {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bG + 1
aV:
	dT = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bH = dT + bF<<2 + -4
	aq = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = d
	bI = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < bI {
		goto u
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = bJ
	if bJ != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
u:
	bY = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bY {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = bY + 1
aW:
	d6 = m.G1
	bZ = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[11])))
	d7 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	b0 = *(*int32)(unsafe.Add(a, uint32(d7)+72))
	if b0 == 0 {
		goto aX
	}
	d8 = m.T0[b0].(func(*base.Module, int32, int32) int32)(m, g, bZ)
	a = m.M
	l = d8
aY:
	V = 418
	if l == 0 {
		q = c
		r = g
		s = V
		goto e
	}
	ea = m.G1
	b1 = *(*int32)(unsafe.Add(a, uint32(ea)+uint32(_consts[12])))
	eb = *(*int32)(unsafe.Add(a, uint32(g)+4))
	b2 = *(*int32)(unsafe.Add(a, uint32(eb)+72))
	if b2 == 0 {
		goto aZ
	}
	ec = m.T0[b2].(func(*base.Module, int32, int32) int32)(m, g, b1)
	a = m.M
	p = ec
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = p
	if p == 0 {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = l
	ee = m.G1
	ef = *(*int32)(unsafe.Add(a, uint32(ee)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = g
	b3 = m.Env.PyObject_VectorcallMethod(m, ef, b+64, int32(-2147483644), int32(0))
	a = m.M
	b4 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < b4 {
		goto P
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = b5
	if b5 != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
P:
	b6 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < b6 {
		goto Q
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = b7
	if b7 != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
Q:
	b8 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < b8 {
		goto R
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = b9
	if b9 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
R:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	if b3 != 0 {
		K = b3
		L = c
		goto y
	}
	az = c
	aA = 418
	goto t
aT:
	dP = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[8])))
	dQ = *(*int32)(unsafe.Add(a, uint32(T)+4))
	dR = m.G25
	if dQ == dR {
		*(*int32)(unsafe.Add(a, uint32(b)+92)) = T
		goto C
	}
	bE = Fn375(m, T, dP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bE
	if bE == 0 {
		goto B
	}
	goto C
b:
	if 0 <= k {
		goto u
	}
	e = c
	f = 417
	goto a
m:
	G = m.Env.PyLong_FromSsize_t(m, int32(-1))
	a = m.M
	if G != 0 {
		goto a2
	}
	e = c
	f = 417
	goto a
aU:
	dU = m.G10
	if z != dU {
		goto a3
	}
	dV = m.G10
	dW = *(*int32)(unsafe.Add(a, uint32(dV)+56))
	dX = *(*int32)(unsafe.Add(a, uint32(dW)+8))
	E = m.Env.PyLong_FromSsize_t(m, int32(-1))
	a = m.M
	if E != 0 {
		goto a4
	}
	e = c
	f = 417
	goto a
a3:
	dY = *(*int32)(unsafe.Add(a, uint32(z)+84))
	bM = dY & 96
	if bM == 32 {
		goto v
	}
	bN = *(*int32)(unsafe.Add(a, uint32(z)+56))
	if bN == 0 {
		goto v
	}
	bO = *(*int32)(unsafe.Add(a, uint32(bN)+8))
	if bO == 0 {
		goto v
	}
	F = m.Env.PyLong_FromSsize_t(m, int32(-1))
	a = m.M
	if F != 0 {
		goto a5
	}
	e = c
	f = 417
	goto a
a4:
	ar = m.T0[dX].(func(*base.Module, int32, int32, int32) int32)(m, c, E, d)
	a = m.M
	bK = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bK {
		k = ar
		goto b
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bL
	if bL != 0 {
		k = ar
		goto b
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	k = ar
	goto b
v:
	U = *(*int32)(unsafe.Add(a, uint32(z)+52))
	if U == 0 {
		goto S
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(U)+20))
	if dZ == 0 {
		goto S
	}
	bR = -1
	bS = *(*int32)(unsafe.Add(a, uint32(U)))
	if bS == 0 {
		at = bR
		goto T
	}
	bT = m.T0[bS].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	if bT < 0 {
		goto a6
	}
	at = bT + -1
T:
	d3 = *(*int32)(unsafe.Add(a, uint32(U)+20))
	d4 = m.T0[d3].(func(*base.Module, int32, int32, int32) int32)(m, c, at, d)
	a = m.M
	k = d4
	goto b
a5:
	as = m.T0[bO].(func(*base.Module, int32, int32, int32) int32)(m, c, F, d)
	a = m.M
	bP = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bP {
		k = as
		goto b
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bQ
	if bQ != 0 {
		k = as
		goto b
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	k = as
	goto b
S:
	if bM != 32 {
		goto m
	}
	bU = *(*int32)(unsafe.Add(a, uint32(z)+56))
	if bU == 0 {
		goto m
	}
	bV = *(*int32)(unsafe.Add(a, uint32(bU)+8))
	if bV == 0 {
		goto m
	}
	d5 = Fn434(m, c, bV, -1, d)
	a = m.M
	k = d5
	goto b
a6:
	d0 = m.G36
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	d2 = m.Env.PyErr_ExceptionMatches(m, d1)
	a = m.M
	if d2 == 0 {
		e = c
		f = 417
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	at = bR
	goto T
a2:
	au = m.Env.PyObject_SetItem(m, c, G, d)
	a = m.M
	bW = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bW {
		k = au
		goto b
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bX
	if bX != 0 {
		k = au
		goto b
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	k = au
	goto b
aX:
	d9 = m.Env.PyObject_GetAttr(m, g, bZ)
	a = m.M
	l = d9
	goto aY
aZ:
	ed = m.Env.PyObject_GetAttr(m, g, b1)
	a = m.M
	p = ed
	goto a0
a1:
	ca = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ca {
		q = c
		r = g
		s = V
		goto e
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cb
	if cb != 0 {
		q = c
		r = g
		s = V
		goto e
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	q = c
	r = g
	s = V
	goto e
}
func Fn451(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var a5, dk, b, a6, aH, aI, a7, aJ, a8, aK, dl, dm, a9, dn, ba, do int32
	var bb, al, dp, aL, dq, aM, bc, aN, bd, dr, be, ds, bf, am, dt, du int32
	var dv, n, k, bg, c, bh, aO, dw, dx, dy, bi, dz, dA, bj, bk, bl int32
	var bm, bn, bo, d, dB, dC, bp, dD, bq, dE, dF, v, dG, br, dH, aP int32
	var dI, X, bs, bt, dJ, dK, dL, dM, dN, bu, z, bv, bw, bx, by, dO int32
	var dP, A, bz, dQ, bA, dR, bB, dS, e, dT, bC, dU, bD, dV, dW, g int32
	var dX, dY, dZ, d0, bE, bF, bG, bH, bI, bJ, d1, d2, bK, bL, d3, aQ int32
	var bM, d4, d5, f, d6, bN, d7, bO, d8, d9, h, bP, ea, eb, ec, ed int32
	var bQ, bR, bS, bT, bU, ee, ef, bV, bW, bX, eg, aR, bY, eh, ei, aS int32
	var ej, bZ, aT, b0, l, b1, ek, aU, el, Y, b2, b3, em, en, eo, b4 int32
	var i, ep, b5, eq, b6, er, es, o, b7, b8, et, b9, eu, ca, ev, ew int32
	var w, cb, cc, ex, ey, aV, aW, cd, ce, cf, cg, x, ch, B, ci, ez int32
	var eA, y, cj, j, ck, cl, cm, cn, co, cp, cq, cr, aX, cs, ct, cu int32
	var an, ao, ap, aq, ar, as, cv, eB, eC, p, cw, cx, cy, eD, eE, aY int32
	var aZ, cz, cA, cB, cC, C, Z, cD, cE, cF, aa, cG, cH, cI, cJ, cK int32
	var cL, eF, eG, eH, ab, cM, cN, a0, at, au, av, aw, ax, ay, az, cO int32
	var cP, ac, ad, ae, af, ag, ah, cQ, D, E, F, ai, G, H, I, cR int32
	var cS, cT, cU, q, r, s, t, u, cV, cW, J, K, L, N, a1, a2 int32
	var a3, a4, O, P, Q, R, S, cX, T, U, aj, V, W, cY, cZ, c0 int32
	var c1, c2, c3, c4, c5, aA, c6, c7, aB, c8, c9, aC, da, db, dc, aD int32
	var eI, eJ, eK, aE, dd, de, aF, df, dg, aG, dh, di, dj, ak int32
	var eL, eM int64
	_, _ = dv, eK
	a5 = 0
	dk = m.G0
	b = dk - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	a6 = m.G1
	eL = *(*int64)(unsafe.Add(a, uint32(a6)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = eL
	eM = *(*int64)(unsafe.Add(a, uint32(a6)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = eM
	if l3 == a5 {
		goto w
	}
	aH = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aH < 0 {
		goto j
	}
	if aH == 0 {
		goto w
	}
	switch l2 {
	case 0:
		goto x
	case 1:
		goto y
	case 2:
		goto ac
	default:
	}
ad:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	am = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = am + 42969
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = am + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = am + 21106
	dt = m.G13
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	dv = m.Env.PyErr_Format(m, du, am+104387, b)
	a = m.M
d:
	aF = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if aF == 0 {
		goto k
	}
	df = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < df {
		goto k
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = dg
	if dg != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
k:
	aG = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aG == 0 {
		goto l
	}
	dh = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < dh {
		goto l
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = di
	if di != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
l:
	dj = m.G1
	Fn225(m, dj+42913, 547, dj+2828)
	a = m.M
	ak = 0
e:
	m.G0 = b + 96
	return ak
j:
	aE = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if aE == 0 {
		goto d
	}
	dd = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < dd {
		goto d
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = de
	if de != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
	goto d
z:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = dc
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	aD = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aD + 42969
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aD + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aD + 21106
	eI = m.G13
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	eK = m.Env.PyErr_Format(m, eJ, aD+104387, b+32)
	a = m.M
	goto j
f:
	k = *(*int32)(unsafe.Add(a, uint32(b)+68))
	bg = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bg {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = bg + 1
ae:
	c = *(*int32)(unsafe.Add(a, uint32(b)+64))
	bh = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bh {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = bh + 1
af:
	aO = 0
	dw = m.G1
	dx = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[16])))
	dy = m.Env.PyObject_HasAttrWithError(m, k, dx)
	a = m.M
	switch dy + 1 {
	case 0:
		O = k
		P = aO
		Q = n
		R = 552
		S = aO
		goto b
	case 1:
		goto ag
	default:
		d = k
	}
ah:
	dB = m.G5
	if n != dB {
		e = n
		goto g
	}
	dC = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[2])))
	dD = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bq = *(*int32)(unsafe.Add(a, uint32(dD)+72))
	if bq == 0 {
		goto ai
	}
	dE = m.T0[bq].(func(*base.Module, int32, int32) int32)(m, c, bp)
	a = m.M
	v = dE
aj:
	dG = m.G5
	if v != 0 {
		goto ak
	}
	a1 = d
	a2 = 0
	a3 = dG
	a4 = 555
A:
	O = a1
	P = a2
	Q = a3
	R = a4
	S = 0
b:
	cX = m.G1
	Fn225(m, cX+42913, R, cX+2828)
	a = m.M
	T = O
	U = P
	aj = Q
	V = aO
	W = S
B:
	if W == 0 {
		goto m
	}
	cY = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cY {
		goto m
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = cZ
	if cZ != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
m:
	if U == 0 {
		goto n
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < c0 {
		goto n
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = c1
	if c1 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
n:
	if T == 0 {
		goto o
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < c2 {
		goto o
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = c3
	if c3 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
o:
	c4 = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < c4 {
		goto C
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = c5
	if c5 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
C:
	aA = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if aA == 0 {
		goto p
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < c6 {
		goto p
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = c7
	if c7 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
p:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if aB == 0 {
		goto q
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < c8 {
		goto q
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = c9
	if c9 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
q:
	aC = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aC == 0 {
		ak = V
		goto e
	}
	da = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < da {
		ak = V
		goto e
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = db
	if db != 0 {
		ak = V
		goto e
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
	ak = V
	goto e
w:
	if l2 != 2 {
		goto ad
	}
	aM = *(*int32)(unsafe.Add(a, uint32(l1)))
	bc = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < bc {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = bc + 1
al:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aM
	aN = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bd = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < bd {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = bd + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aN
	dr = m.G5
	be = *(*int32)(unsafe.Add(a, uint32(dr)))
	if 1073741823 < be {
		goto an
	}
	ds = m.G5
	*(*int32)(unsafe.Add(a, uint32(ds))) = be + 1
an:
	bf = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bf
	n = bf
	goto f
x:
	aK = 0
	dl = m.G1
	dm = Fn351(m, l3, l1+l2<<2, b+80, aK, b+64, l2, aH, dl+42969, aK)
	a = m.M
	if dm < aK {
		goto j
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if a9 != 0 {
		al = a9
		goto ao
	}
	dn = m.G5
	ba = *(*int32)(unsafe.Add(a, uint32(dn)))
	if 1073741823 < ba {
		goto ap
	}
	do = m.G5
	*(*int32)(unsafe.Add(a, uint32(do))) = ba + 1
ap:
	bb = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bb
	al = bb
ao:
	if 1 < uint32(l2) {
		n = al
		goto f
	}
	dp = *(*int32)(unsafe.Add(a, uint32(b+64+l2<<2)))
	if dp == 0 {
		dc = l2
		goto z
	}
	aL = l2 + 1
	if aL == 2 {
		n = al
		goto f
	}
	dq = *(*int32)(unsafe.Add(a, uint32(b+64+aL<<2)))
	if dq == 0 {
		dc = aL
		goto z
	}
	n = al
	goto f
y:
	aJ = *(*int32)(unsafe.Add(a, uint32(l1)))
	a8 = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < a8 {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = a8 + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aJ
	goto x
ac:
	aI = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a7 = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < a7 {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = a7 + 1
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aI
	goto y
ag:
	bi = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bi {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bi + 1
as:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = k
	dz = m.G1
	dA = *(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[16])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	bj = 0
	bk = m.Env.PyObject_VectorcallMethod(m, dA, b+80, int32(-2147483646), bj)
	a = m.M
	bl = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bl {
		goto D
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bm
	if bm != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
D:
	if bk == 0 {
		a1 = k
		a2 = bj
		a3 = n
		a4 = 553
		goto A
	}
	bn = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bn {
		goto E
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bo
	if bo != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
E:
	d = bk
	goto ah
a:
	O = J
	P = 0
	Q = K
	R = L
	S = N
	goto b
c:
	if u == 0 {
		J = q
		K = r
		L = s
		N = t
		goto a
	}
	cV = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cV {
		J = q
		K = r
		L = s
		N = t
		goto a
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cW
	if cW != 0 {
		J = q
		K = r
		L = s
		N = t
		goto a
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	J = q
	K = r
	L = s
	N = t
	goto a
r:
	cR = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < cR {
		goto F
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = cS
	if cS != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
F:
	if D == 0 {
		q = E
		r = F
		s = G
		t = H
		u = I
		goto c
	}
	cT = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cT {
		q = E
		r = F
		s = G
		t = H
		u = I
		goto c
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = cU
	if cU != 0 {
		q = E
		r = F
		s = G
		t = H
		u = I
		goto c
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	q = E
	r = F
	s = G
	t = H
	u = I
	goto c
h:
	cQ = 0
	if ae == cQ {
		q = ac
		r = ad
		s = af
		t = ag
		u = ah
		goto c
	}
	D = cQ
	E = ac
	F = ad
	ai = ae
	G = af
	H = ag
	I = ah
	goto r
G:
	cO = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < cO {
		ac = au
		ad = av
		ae = aw
		af = ax
		ag = ay
		ah = az
		goto h
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = cP
	if cP != 0 {
		ac = au
		ad = av
		ae = aw
		af = ax
		ag = ay
		ah = az
		goto h
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
	ac = au
	ad = av
	ae = aw
	af = ax
	ag = ay
	ah = az
	goto h
H:
	a0 = 0
	at = v
	au = d
	av = cN
	aw = a0
	ax = 555
	ay = a0
	az = a0
	goto G
g:
	dT = m.G1
	bC = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[17])))
	dU = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bD = *(*int32)(unsafe.Add(a, uint32(dU)+72))
	if bD == 0 {
		goto at
	}
	dV = m.T0[bD].(func(*base.Module, int32, int32) int32)(m, c, bC)
	a = m.M
	g = dV
au:
	if g == 0 {
		goto I
	}
	dX = m.G12
	if g == dX {
		goto J
	}
	dY = m.G11
	if g == dY {
		goto J
	}
	dZ = m.G5
	if g != dZ {
		goto av
	}
J:
	d0 = m.G12
	bH = base.B2i32(g == d0)
aw:
	bI = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bI {
		goto K
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bJ
	if bJ != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
K:
	if bH == 0 {
		goto ax
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d2 = m.G25
	if d1 != d2 {
		goto ay
	}
	bK = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bK {
		f = c
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bK + 1
	f = c
i:
	d6 = m.G1
	bN = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[17])))
	d7 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bO = *(*int32)(unsafe.Add(a, uint32(d7)+72))
	if bO == 0 {
		goto az
	}
	d8 = m.T0[bO].(func(*base.Module, int32, int32) int32)(m, d, bN)
	a = m.M
	h = d8
aA:
	bP = 560
	if h == 0 {
		J = d
		K = e
		L = bP
		N = f
		goto a
	}
	ea = m.G12
	if h == ea {
		goto L
	}
	eb = m.G11
	if h == eb {
		goto L
	}
	ec = m.G5
	if h != ec {
		goto aB
	}
L:
	ed = m.G12
	bS = base.B2i32(h == ed)
aC:
	bT = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bT {
		goto M
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bU
	if bU != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
M:
	if bS == 0 {
		goto aD
	}
	ee = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ef = m.G25
	if ee != ef {
		goto aE
	}
	bV = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bV {
		l = d
		goto aF
	}
	bW = bV + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = bW
	bZ = d
	aT = bW
aG:
	if 1073741823 < aT {
		goto N
	}
	b0 = aT + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = b0
	if b0 != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
N:
	l = bZ
aF:
	b1 = m.G1
	ek = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[18])))
	aU = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[19])))
	el = *(*int32)(unsafe.Add(a, uint32(aU)+12))
	Y = m.Env.X_PyDict_GetItem_KnownHash(m, ek, aU, el)
	a = m.M
	if Y == 0 {
		goto aH
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < b2 {
		i = Y
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = b2 + 1
	i = Y
O:
	ep = m.G1
	b5 = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[2])))
	eq = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b6 = *(*int32)(unsafe.Add(a, uint32(eq)+72))
	if b6 == 0 {
		goto aI
	}
	er = m.T0[b6].(func(*base.Module, int32, int32) int32)(m, c, b5)
	a = m.M
	o = er
aJ:
	b7 = 561
	if o != 0 {
		goto aK
	}
	b8 = 0
	D = b8
	E = l
	F = e
	ai = i
	G = b7
	H = f
	I = b8
	goto r
ai:
	dF = m.Env.PyObject_GetAttr(m, c, bp)
	a = m.M
	v = dF
	goto aj
ak:
	br = m.G1
	dH = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[18])))
	aP = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[20])))
	dI = *(*int32)(unsafe.Add(a, uint32(aP)+12))
	X = m.Env.X_PyDict_GetItem_KnownHash(m, dH, aP, dI)
	a = m.M
	if X == 0 {
		goto aL
	}
	bs = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bs {
		z = X
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = bs + 1
	z = X
P:
	bv = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bv {
		goto Q
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bw
	if bw != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
Q:
	bx = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bx {
		goto R
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = by
	if by != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
R:
	dO = m.G11
	dP = m.G12
	if v == z {
		goto aM
	}
	A = dO
aN:
	bz = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bz {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = bz + 1
aO:
	dQ = m.G5
	bA = *(*int32)(unsafe.Add(a, uint32(dQ)))
	if 1073741823 < bA {
		e = A
		goto g
	}
	dR = m.G5
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(dR))) = bB
	if bB != 0 {
		e = A
		goto g
	}
	dS = m.G5
	m.Env.X_Py_Dealloc(m, dS)
	a = m.M
	e = A
	goto g
aL:
	bt = m.Env.PyErr_Occurred(m)
	a = m.M
	if bt == 0 {
		goto aP
	}
	dJ = m.G17
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	dL = m.G5
	dM = m.Env.PyErr_GivenExceptionMatches(m, bt, dK)
	a = m.M
	if dM == 0 {
		cN = dL
		goto H
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aP:
	dN = m.G5
	bu = Fn244(m, aP)
	a = m.M
	if bu == 0 {
		cN = dN
		goto H
	}
	z = bu
	goto P
aM:
	A = dP
	goto aN
at:
	dW = m.Env.PyObject_GetAttr(m, c, bC)
	a = m.M
	g = dW
	goto au
I:
	a1 = d
	a2 = 0
	a3 = e
	a4 = 559
	goto A
S:
	O = l
	P = 0
	Q = e
	R = 561
	S = f
	goto b
aQ:
	cv = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cv {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = cv + 1
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = l
	eB = m.G1
	eC = *(*int32)(unsafe.Add(a, uint32(eB)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = j
	p = m.Env.PyObject_VectorcallMethod(m, eC, b+80, int32(-2147483646), int32(0))
	a = m.M
	cw = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cw {
		goto T
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cx
	if cx != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
T:
	cy = 562
	if p == 0 {
		O = l
		P = j
		Q = e
		R = cy
		S = f
		goto b
	}
	eD = *(*int32)(unsafe.Add(a, uint32(p)+4))
	eE = m.G22
	if eD == eE {
		goto aS
	}
	C = 0
	Z = p
	cD = b + 84
	cE = -2147483647
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = C
	cF = 0
	aa = Fn236(m, Z, cD, cE, cF)
	a = m.M
	if C == cF {
		goto s
	}
	cG = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < cG {
		goto s
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = cH
	if cH != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
s:
	cI = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cI {
		goto U
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = cJ
	if cJ != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
U:
	if aa == 0 {
		O = l
		P = j
		Q = e
		R = cy
		S = f
		goto b
	}
	cK = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cK {
		goto V
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = cL
	if cL != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
V:
	eF = m.G5
	eG = m.G12
	eH = m.G11
	if aa == eF {
		goto aU
	}
	ab = eG
aV:
	cM = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cM {
		T = l
		U = j
		aj = e
		V = ab
		W = f
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = cM + 1
	T = l
	U = j
	aj = e
	V = ab
	W = f
	goto B
t:
	if an == 0 {
		ac = ao
		ad = e
		ae = ap
		af = aq
		ag = ar
		ah = as
		goto h
	}
	at = an
	au = ao
	av = e
	aw = ap
	ax = aq
	ay = ar
	az = as
	goto G
av:
	bE = 0
	bF = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	if bE <= bF {
		bH = bF
		goto aw
	}
	bG = 0
	an = g
	ao = d
	ap = bE
	aq = 559
	ar = bG
	as = bG
	goto t
ax:
	d3 = m.G1
	aQ = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[22])))
	bM = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < bM {
		f = aQ
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = bM + 1
	d4 = m.G1
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[22])))
	f = d5
	goto i
ay:
	bL = m.Env.PyObject_Str(m, c)
	a = m.M
	if bL == 0 {
		goto I
	}
	f = bL
	goto i
az:
	d9 = m.Env.PyObject_GetAttr(m, d, bN)
	a = m.M
	h = d9
	goto aA
aB:
	bQ = 0
	bR = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	if bQ <= bR {
		bS = bR
		goto aC
	}
	an = h
	ao = d
	ap = bQ
	aq = 560
	ar = f
	as = 0
	goto t
u:
	ej = *(*int32)(unsafe.Add(a, uint32(d)))
	bZ = aS
	aT = ej
	goto aG
aD:
	eg = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(eg)+uint32(_consts[22])))
	bY = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < bY {
		aS = aR
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = bY + 1
	eh = m.G1
	ei = *(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[22])))
	aS = ei
	goto u
aE:
	bX = m.Env.PyObject_Str(m, d)
	a = m.M
	if bX != 0 {
		aS = bX
		goto u
	}
	J = d
	K = e
	L = bP
	N = f
	goto a
aH:
	b3 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b3 == 0 {
		goto aW
	}
	em = m.G17
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	eo = m.Env.PyErr_GivenExceptionMatches(m, b3, en)
	a = m.M
	if eo == 0 {
		goto S
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aW:
	b4 = Fn244(m, aU)
	a = m.M
	if b4 == 0 {
		goto S
	}
	i = b4
	goto O
aI:
	es = m.Env.PyObject_GetAttr(m, c, b5)
	a = m.M
	o = es
	goto aJ
aK:
	et = m.G1
	b9 = *(*int32)(unsafe.Add(a, uint32(et)+uint32(_consts[3])))
	eu = *(*int32)(unsafe.Add(a, uint32(o)+4))
	ca = *(*int32)(unsafe.Add(a, uint32(eu)+72))
	if ca == 0 {
		goto aX
	}
	ev = m.T0[ca].(func(*base.Module, int32, int32) int32)(m, o, b9)
	a = m.M
	w = ev
aY:
	if w != 0 {
		goto aZ
	}
	D = o
	E = l
	F = e
	ai = i
	G = b7
	H = f
	I = 0
	goto r
aX:
	ew = m.Env.PyObject_GetAttr(m, o, b9)
	a = m.M
	w = ew
	goto aY
aZ:
	cb = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cb {
		goto W
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cc
	if cc != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
W:
	ex = *(*int32)(unsafe.Add(a, uint32(i)+4))
	ey = m.G22
	if ex == ey {
		goto a0
	}
	x = 0
	ch = b + 80 | 4
	B = i
	ci = -2147483646
a1:
	ez = m.G12
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ez
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = x
	eA = m.G1
	y = *(*int32)(unsafe.Add(a, uint32(eA)+uint32(_consts[23])))
	if y == 0 {
		cs = x
		ct = B
		cu = w
		goto a2
	}
	cj = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cj {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = cj + 1
a3:
	j = m.Env.PyObject_Vectorcall(m, B, ch, ci, y)
	a = m.M
	if x == 0 {
		goto v
	}
	ck = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ck {
		goto v
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cl
	if cl != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
v:
	cm = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cm {
		goto X
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cn
	if cn != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
X:
	co = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < co {
		goto Y
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = cp
	if cp != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
Y:
	cq = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cq {
		goto Z
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = cr
	if cr != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
Z:
	if j != 0 {
		goto aQ
	}
	aX = 0
	cs = aX
	ct = aX
	cu = aX
a2:
	an = cs
	ao = l
	ap = ct
	aq = 561
	ar = f
	as = cu
	goto t
a0:
	aV = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aW = *(*int32)(unsafe.Add(a, uint32(i)+12))
	cd = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < cd {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = cd + 1
a4:
	ce = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < ce {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = ce + 1
a5:
	cf = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cf {
		goto aa
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cg
	if cg != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
aa:
	x = aW
	ch = b + 80
	B = aV
	ci = 3
	goto a1
aS:
	aY = *(*int32)(unsafe.Add(a, uint32(p)+8))
	aZ = *(*int32)(unsafe.Add(a, uint32(p)+12))
	cz = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < cz {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = cz + 1
a6:
	cA = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < cA {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = cA + 1
a7:
	cB = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cB {
		goto ab
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cC
	if cC != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
ab:
	C = aZ
	Z = aY
	cD = b + 80
	cE = 2
	goto aT
aU:
	ab = eH
	goto aV
}
func Fn865(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cK, b, aA, cL, K, aB, af, aC, ag, aD, ah, cM, cN, ai, aE, aj int32
	var aF, L, cO, cP, cQ, ak, cR, cS, aG, al, am, aH, cT, aI, aJ, an int32
	var t, u, cU, cV, cW, cX, aK, cY, cZ, ao, l, ap, aL, c0, aq, c1 int32
	var C, aM, aN, c2, c3, c4, aO, ar, k, c5, c6, N, O, aP, aQ, aR int32
	var aS, D, v, aT, aU, aV, c7, n, aW, aX, aY, aZ, a0, a1, a2, a3 int32
	var a4, c8, o, a5, a6, p, c9, a7, a8, a9, d, da, ba, bb, q, bc int32
	var bd, be, P, db, bf, r, dc, Q, as, bg, bh, bi, bj, w, E, bk int32
	var bl, at, c, bm, bn, bo, bp, bq, br, bs, F, dd, au, s, de, bt int32
	var av, bu, aw, bv, df, R, e, f, bw, dg, dh, S, bx, by, bz, bA int32
	var T, bB, bC, bD, bE, bF, bG, bH, di, bI, dj, bJ, dk, bK, x, y int32
	var z, A, dl, bL, dm, dn, do, bM, dp, dq, dr, ds, h, bN, bO, bP int32
	var bQ, dt, du, dv, dw, dx, ax, bR, bS, dy, ay, bT, U, bU, bV, bW int32
	var bX, bY, bZ, b0, b1, b2, b3, b4, b5, b6, b7, b8, V, b9, ca, cb int32
	var cc, cd, ce, cf, cg, ch, ci, dz, dA, cj, dB, dC, dD, dE, B, ck int32
	var cl, cm, cn, dF, dG, az, co, cp, dH, dI, g, W, X, cq, cr, G int32
	var H, Y, cs, ct, Z, cu, cv, cw, i, j, cx, cy, cz, cA, aa, cB int32
	var cC, ab, cD, cE, I, ac, dJ, dK, dL, ad, cF, cG, ae, cH, cI, cJ int32
	var J int32
	var dM int64
	_, _ = cQ, dL
	cK = m.G0
	b = cK - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	aA = m.G1
	cL = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cL
	dM = *(*int64)(unsafe.Add(a, uint32(aA)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = dM
	if l3 == 0 {
		goto E
	}
	K = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if K < 0 {
		goto e
	}
	if K == 0 {
		goto E
	}
	aB = l1 + l2<<2
	switch l2 {
	case 0:
		goto Z
	case 1:
		goto F
	case 2:
		goto aa
	default:
	}
ab:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	L = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = L + 17931
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = L + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = L + 21106
	cO = m.G13
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	cQ = m.Env.PyErr_Format(m, cP, L+104387, b)
	a = m.M
f:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if ae == 0 {
		goto j
	}
	cH = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cH {
		goto j
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = cI
	if cI != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
j:
	cJ = m.G1
	Fn702(m, cJ+17878, 431, cJ+1578)
	a = m.M
	J = 0
g:
	m.G0 = b + 96
	return J
e:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if ad == 0 {
		goto f
	}
	cF = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cF {
		goto f
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = cG
	if cG != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
	goto f
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	ac = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ac + 17931
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ac + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ac + 21106
	dJ = m.G13
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	dL = m.Env.PyErr_Format(m, dK, ac+104387, b+32)
	a = m.M
	goto e
ac:
	I = t + 2
	goto b
ad:
	I = t + 3
	goto b
h:
	cY = *(*int32)(unsafe.Add(a, uint32(b)+64))
	cZ = *(*int32)(unsafe.Add(a, uint32(b)+68))
	ao = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ao
	l = m.Env.PyMemoryView_FromObject(m, cZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = l
	if l != 0 {
		goto ae
	}
	G = 436
	H = ao
i:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if Y == 0 {
		goto k
	}
	cs = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cs {
		goto k
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = ct
	if ct != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
k:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if Z == 0 {
		goto l
	}
	cu = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cu {
		goto l
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = cv
	if cv != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
l:
	cw = m.G1
	Fn702(m, cw+17878, G, cw+1578)
	a = m.M
	i = 0
	j = H
c:
	if l == 0 {
		goto m
	}
	cx = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cx {
		goto m
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cy
	if cy != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
m:
	if j == 0 {
		goto n
	}
	cz = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cz {
		goto n
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cA
	if cA != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
n:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if aa == 0 {
		goto o
	}
	cB = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cB {
		goto o
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = cC
	if cC != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
o:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if ab == 0 {
		J = i
		goto g
	}
	cD = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cD {
		J = i
		goto g
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = cE
	if cE != 0 {
		J = i
		goto g
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
	J = i
	goto g
G:
	aG = (2 - l2) & 3
	if aG == 0 {
		an = l2
		goto af
	}
	al = l2
	am = b + 64 + l2<<2
	aH = aG
ag:
	cT = *(*int32)(unsafe.Add(a, uint32(am)))
	if cT == 0 {
		I = al
		goto b
	}
	aI = al + 1
	aJ = aH + -1
	if aJ != 0 {
		al = aI
		am = am + 4
		aH = aJ
		goto ag
	}
	an = aI
af:
	if uint32(l2+1) < 3 {
		goto h
	}
	t = an
	u = b + 64 + an<<2
ah:
	cU = *(*int32)(unsafe.Add(a, uint32(u)))
	if cU == 0 {
		I = t
		goto b
	}
	cV = *(*int32)(unsafe.Add(a, uint32(u+4)))
	if cV != 0 {
		goto ai
	}
	I = t + 1
	goto b
Z:
	ak = 0
	cR = m.G1
	cS = Fn785(m, l3, aB, b+72, ak, b+64, l2, K, cR+17931, ak)
	a = m.M
	if cS < ak {
		goto e
	}
	goto G
E:
	if l2 != 2 {
		goto ab
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l1)))
	aE = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < aE {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = aE + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ai
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < aF {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = aF + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aj
	goto h
F:
	ag = *(*int32)(unsafe.Add(a, uint32(l1)))
	aD = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < aD {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = aD + 1
al:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ag
	ah = 0
	cM = m.G1
	cN = Fn785(m, l3, aB, b+72, ah, b+64, l2, K, cM+17931, ah)
	a = m.M
	if cN < ah {
		goto e
	}
	if 1 < uint32(l2) {
		goto h
	}
	goto G
aa:
	af = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < aC {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = aC + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = af
	goto F
ai:
	cW = *(*int32)(unsafe.Add(a, uint32(u+8)))
	if cW == 0 {
		goto ac
	}
	cX = *(*int32)(unsafe.Add(a, uint32(u+12)))
	if cX == 0 {
		goto ad
	}
	aK = t + 4
	if aK != 2 {
		t = aK
		u = u + 16
		goto ah
	}
	goto h
ae:
	ap = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ap
	aL = m.G1
	c0 = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[26])))
	aq = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[27])))
	c1 = *(*int32)(unsafe.Add(a, uint32(aq)+12))
	C = m.Env.X_PyDict_GetItem_KnownHash(m, c0, aq, c1)
	a = m.M
	if C == ap {
		goto an
	}
	aM = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aM {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = aM + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = C
	k = C
ap:
	c5 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	c6 = m.G22
	if c5 == c6 {
		goto aq
	}
	D = k
	v = 0
	aT = b + 76
	aU = -2147483647
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cY
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = v
	aV = m.G1
	c7 = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c7
	n = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[29])))
	if n == 0 {
		goto d
	}
	aW = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aW {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = aW + 1
as:
	aX = m.Env.PyObject_Vectorcall(m, D, aT, aU, n)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aX
	if v == 0 {
		goto p
	}
	aY = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aY {
		goto p
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aZ
	if aZ != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
p:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	a0 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < a0 {
		goto H
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = a1
	if a1 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
H:
	a2 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < a2 {
		goto I
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = a3
	if a3 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
I:
	a4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = a4
	if aX == a4 {
		goto d
	}
	c8 = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(b)+92))
	a5 = *(*int32)(unsafe.Add(a, uint32(o)+4))
	a6 = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[30])))
	p = m.Env.X_PyType_Lookup(m, a5, a6)
	a = m.M
	if p == 0 {
		goto at
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	a7 = *(*int32)(unsafe.Add(a, uint32(c9)+136))
	if a7 != 0 {
		goto au
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < a8 {
		d = p
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = a8 + 1
	d = p
J:
	da = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(o)+4))
	bb = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[31])))
	q = m.Env.X_PyType_Lookup(m, ba, bb)
	a = m.M
	if q == 0 {
		goto av
	}
	bc = *(*int32)(unsafe.Add(a, uint32(q)+4))
	bd = *(*int32)(unsafe.Add(a, uint32(bc)+136))
	if bd != 0 {
		goto aw
	}
	be = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < be {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = be + 1
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = q
	bf = bc
	r = q
ay:
	dc = m.G22
	if bf == dc {
		goto az
	}
	w = 0
	E = r
	bk = b + 76
	bl = -2147483648
aA:
	at = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = at
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = w
	c = Fn701(m, E, bk, bl, at)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = c
	if w == at {
		goto q
	}
	bm = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bm {
		goto q
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bn
	if bn != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
q:
	bo = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bo {
		goto K
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bp
	if bp != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
K:
	bq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bq
	if c == bq {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	br = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < br {
		goto L
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bs
	if bs != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
L:
	F = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	dd = *(*int32)(unsafe.Add(a, uint32(F)+92))
	au = dd
aB:
	s = *(*int32)(unsafe.Add(a, uint32(au)))
	if s == 0 {
		goto aC
	}
	de = m.G5
	if s != de {
		goto aD
	}
aC:
	bt = *(*int32)(unsafe.Add(a, uint32(au)+4))
	if bt != 0 {
		au = bt
		goto aB
	}
	av = 0
	R = av
	e = av
	f = av
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = c
	bw = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bw {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bw + 1
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l
	dg = m.G1
	dh = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	S = m.Env.PyObject_VectorcallMethod(m, dh, b+72, int32(-2147483646), int32(0))
	a = m.M
	bx = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bx {
		goto M
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = by
	if by != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
M:
	bz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bz
	if S == bz {
		goto aG
	}
	bA = *(*int32)(unsafe.Add(a, uint32(F)+92))
	T = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = R
	bB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bB
	if T == bB {
		goto s
	}
	bC = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bC {
		goto s
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = bD
	if bD != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
s:
	if e == 0 {
		goto t
	}
	bE = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bE {
		goto t
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bF
	if bF != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
t:
	if f == 0 {
		goto u
	}
	bG = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bG {
		goto u
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bH
	if bH != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
u:
	di = m.G1
	bI = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[33])))
	dj = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bJ = *(*int32)(unsafe.Add(a, uint32(dj)+64))
	if bJ != 0 {
		goto aH
	}
	dk = m.Env.PyObject_Call(m, d, bI, int32(0))
	a = m.M
	B = dk
N:
	ck = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ck {
		goto O
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cl
	if cl != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
O:
	if B == 0 {
		g = c
		goto a
	}
	cm = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cm {
		i = S
		j = c
		goto c
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = cn
	if cn != 0 {
		i = S
		j = c
		goto c
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	i = S
	j = c
	goto c
a:
	W = 437
	X = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if X == 0 {
		G = W
		H = g
		goto i
	}
	cq = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cq {
		G = W
		H = g
		goto i
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = cr
	if cr != 0 {
		G = W
		H = g
		goto i
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
	G = W
	H = g
	goto i
d:
	g = 0
	goto a
an:
	aN = m.Env.PyErr_Occurred(m)
	a = m.M
	if aN == 0 {
		goto P
	}
	c2 = m.G17
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	c4 = m.Env.PyErr_GivenExceptionMatches(m, aN, c3)
	a = m.M
	if c4 != 0 {
		goto aI
	}
	aO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aO
	g = aO
	goto a
P:
	ar = Fn709(m, aq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ar
	if ar == 0 {
		goto d
	}
	k = ar
	goto ap
aI:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto P
aq:
	N = *(*int32)(unsafe.Add(a, uint32(k)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = N
	O = *(*int32)(unsafe.Add(a, uint32(k)+8))
	aP = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < aP {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = aP + 1
aJ:
	aQ = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < aQ {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = aQ + 1
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = O
	aR = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aR {
		goto Q
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aS
	if aS != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
Q:
	D = O
	v = N
	aT = b + 72
	aU = 2
	goto ar
at:
	dH = m.G4
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	m.Env.PyErr_SetObject(m, dI, a6)
	a = m.M
	goto d
au:
	a9 = m.T0[a7].(func(*base.Module, int32, int32, int32) int32)(m, p, o, a5)
	a = m.M
	if a9 == 0 {
		goto d
	}
	d = a9
	goto J
r:
	az = 0
	co = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < co {
		g = az
		goto a
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cp
	if cp != 0 {
		g = az
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	g = az
	goto a
av:
	dF = m.G4
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	m.Env.PyErr_SetObject(m, dG, bb)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	goto r
aw:
	P = m.T0[bd].(func(*base.Module, int32, int32, int32) int32)(m, q, o, ba)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = P
	if P == 0 {
		goto r
	}
	db = *(*int32)(unsafe.Add(a, uint32(P)+4))
	bf = db
	r = P
	goto ay
az:
	Q = *(*int32)(unsafe.Add(a, uint32(r)+8))
	as = *(*int32)(unsafe.Add(a, uint32(r)+12))
	bg = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < bg {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = bg + 1
aL:
	bh = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bh {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = bh + 1
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = Q
	bi = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bi {
		goto R
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bj
	if bj != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
R:
	w = as
	E = Q
	bk = b + 72
	bl = 1
	goto aA
aD:
	bu = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bu {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = bu + 1
aN:
	aw = *(*int32)(unsafe.Add(a, uint32(s)+4))
	bv = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < bv {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = bv + 1
aO:
	df = m.Env.PyException_GetTraceback(m, s)
	a = m.M
	R = s
	e = aw
	f = df
	goto aE
aH:
	dz = m.G1
	dA = m.Env.Py_EnterRecursiveCall(m, dz+8445)
	a = m.M
	if dA != 0 {
		goto S
	}
	cj = m.T0[bJ].(func(*base.Module, int32, int32, int32) int32)(m, d, bI, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if cj != 0 {
		B = cj
		goto N
	}
	dB = m.Env.PyErr_Occurred(m)
	a = m.M
	if dB != 0 {
		goto S
	}
	dC = m.G1
	dD = m.G18
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	m.Env.PyErr_SetString(m, dE, dC+40250)
	a = m.M
S:
	B = 0
	goto N
aG:
	bK = m.G1
	Fn702(m, bK+17878, 438, bK+1578)
	a = m.M
	Fn810(m, F, b+88, b+92, b+84)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = x
	y = *(*int32)(unsafe.Add(a, uint32(b)+92))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = y
	z = *(*int32)(unsafe.Add(a, uint32(b)+84))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = z
	A = m.Env.PyTuple_FromArray(m, b+72, int32(3))
	a = m.M
	if A == 0 {
		goto v
	}
	dl = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bL = *(*int32)(unsafe.Add(a, uint32(dl)+64))
	if bL != 0 {
		goto aP
	}
	dm = m.Env.PyObject_Call(m, d, A, int32(0))
	a = m.M
	h = dm
T:
	bN = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bN {
		goto U
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bO
	if bO != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
U:
	bP = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bP {
		goto V
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bQ
	if bQ != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
V:
	if h == 0 {
		goto v
	}
	dt = m.G12
	if h == dt {
		goto W
	}
	du = m.G11
	if h == du {
		goto W
	}
	dv = m.G5
	if h != dv {
		goto aQ
	}
W:
	dw = m.G12
	ax = base.B2i32(h == dw)
aR:
	bR = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bR {
		goto X
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bS
	if bS != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
X:
	if ax < 0 {
		goto v
	}
	if ax != 0 {
		goto aS
	}
	dy = m.Env.PyThreadState_Get(m)
	a = m.M
	Fn725(m, dy, x, y, z)
	a = m.M
	ay = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ay
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ay
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ay
v:
	bT = *(*int32)(unsafe.Add(a, uint32(F)+92))
	U = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = R
	if U == 0 {
		goto w
	}
	bU = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bU {
		goto w
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = bV
	if bV != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
w:
	if e == 0 {
		goto x
	}
	bW = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bW {
		goto x
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bX
	if bX != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
x:
	if f == 0 {
		g = c
		goto a
	}
	bY = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bY {
		g = c
		goto a
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bZ
	if bZ != 0 {
		g = c
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	g = c
	goto a
aS:
	if x == 0 {
		goto y
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < b0 {
		goto y
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = b1
	if b1 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
y:
	b2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = b2
	if y == b2 {
		goto z
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < b3 {
		goto z
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = b4
	if b4 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
z:
	b5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = b5
	if z == b5 {
		goto A
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < b6 {
		goto A
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = b7
	if b7 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
A:
	b8 = *(*int32)(unsafe.Add(a, uint32(F)+92))
	V = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = R
	b9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = b9
	if V == b9 {
		goto B
	}
	ca = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < ca {
		goto B
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = cb
	if cb != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
B:
	if e == 0 {
		goto C
	}
	cc = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cc {
		goto C
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cd
	if cd != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
C:
	if f == 0 {
		goto D
	}
	ce = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ce {
		goto D
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cf
	if cf != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
D:
	cg = m.G5
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < ch {
		i = cg
		j = c
		goto c
	}
	ci = m.G5
	*(*int32)(unsafe.Add(a, uint32(ci))) = ch + 1
	i = ci
	j = c
	goto c
aP:
	dn = m.G1
	do = m.Env.Py_EnterRecursiveCall(m, dn+8445)
	a = m.M
	if do != 0 {
		goto Y
	}
	bM = m.T0[bL].(func(*base.Module, int32, int32, int32) int32)(m, d, A, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if bM != 0 {
		h = bM
		goto T
	}
	dp = m.Env.PyErr_Occurred(m)
	a = m.M
	if dp != 0 {
		goto Y
	}
	dq = m.G1
	dr = m.G18
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	m.Env.PyErr_SetString(m, ds, dq+40250)
	a = m.M
Y:
	h = 0
	goto T
aQ:
	dx = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	ax = dx
	goto aR
}
func Fn3982(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cN, b, aH, cO, Y, aI, ah, aJ, ai, aK, cP, cQ, aj, aL, ak, aM int32
	var Z, cR, cS, cT, cU, cV, aN, al, am, aO, cW, aP, aQ, an, C, D int32
	var cX, cY, cZ, c0, aR, ao, c1, d, c2, c3, c4, E, aS, c5, c6, i int32
	var ap, K, aT, aU, c7, aV, c8, aW, c9, da, e, aX, db, dc, aY, dd int32
	var aZ, de, df, f, dg, w, dh, a0, aq, di, dj, dk, dl, a1, a2, o int32
	var dm, dn, do, dp, dq, ar, a3, a4, a5, a6, dr, ds, F, dt, du, dv int32
	var L, a7, a8, dw, dx, dy, a9, as, ba, bb, g, dz, bc, dA, bd, dB int32
	var dC, c, be, dD, at, dE, N, bf, bg, bh, dF, dG, dH, au, dI, O int32
	var av, bi, dJ, bj, dK, bk, dL, dM, G, bl, bm, dN, dO, dP, q, dQ int32
	var bn, dR, bo, dS, dT, P, bp, bq, br, bs, bt, dU, aw, dV, Q, bu int32
	var bv, dW, dX, dY, bw, p, dZ, bx, d0, by, d1, d2, R, bz, bA, bB int32
	var bC, bD, bE, h, bF, bG, d3, ax, d4, S, bH, bI, d5, d6, d7, bJ int32
	var j, d8, bK, d9, bL, ea, eb, H, bM, ec, ed, ay, az, bN, bO, bP int32
	var bQ, T, bR, I, bS, J, bT, bU, bV, bW, bX, bY, aA, ee, x, bZ int32
	var ef, eg, b0, b1, b2, b3, b4, b5, b6, b7, b8, b9, ca, cb, cc, cd int32
	var ce, cf, cg, U, V, aa, ch, ci, cj, ck, cl, cm, cn, co, aB, aC int32
	var cp, cq, k, l, n, cr, aD, aE, aF, cs, ab, ct, cu, cv, aG, r int32
	var s, t, u, cw, cx, y, z, A, B, cy, cz, cA, cB, cC, cD, v int32
	var ac, cE, cF, ad, cG, cH, W, ae, eh, ei, ej, af, cI, cJ, ag, cK int32
	var cL, cM, X int32
	var ek int64
	_, _ = cT, ej
	cN = m.G0
	b = cN - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	aH = m.G1
	cO = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cO
	ek = *(*int64)(unsafe.Add(a, uint32(aH)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ek
	if l3 == 0 {
		goto w
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if Y < 0 {
		goto e
	}
	if Y == 0 {
		goto w
	}
	aI = l1 + l2<<2
	switch l2 {
	case 0:
		goto ab
	case 1:
		goto x
	case 2:
		goto ac
	default:
	}
ad:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	Z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = Z + 11143
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = Z + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = Z + 21106
	cR = m.G13
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	cT = m.Env.PyErr_Format(m, cS, Z+104387, b)
	a = m.M
f:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if ag == 0 {
		goto l
	}
	cK = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cK {
		goto l
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = cL
	if cL != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
l:
	cM = m.G1
	Fn3936(m, cM+11113, 50, cM+2407)
	a = m.M
	X = 0
g:
	m.G0 = b + 80
	return X
e:
	af = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if af == 0 {
		goto f
	}
	cI = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < cI {
		goto f
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = cJ
	if cJ != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
	goto f
c:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = W
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	ae = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ae + 11143
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ae + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ae + 21106
	eh = m.G13
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	ej = m.Env.PyErr_Format(m, ei, ae+104387, b+32)
	a = m.M
	goto e
ae:
	W = C + 2
	goto c
af:
	W = C + 3
	goto c
h:
	ao = m.G1
	c1 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	d = *(*int32)(unsafe.Add(a, uint32(b)+56))
	c2 = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c2
	c3 = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[37])))
	c4 = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[38])))
	E = Fn3929(m, c3, b+64, 1, c4, 2)
	a = m.M
	if E != 0 {
		goto ag
	}
	aS = m.G1
	Fn3936(m, aS+11113, 60, aS+2407)
	a = m.M
	v = 0
i:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if ac == 0 {
		goto m
	}
	cE = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cE {
		goto m
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = cF
	if cF != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
m:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if ad == 0 {
		X = v
		goto g
	}
	cG = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cG {
		X = v
		goto g
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = cH
	if cH != 0 {
		X = v
		goto g
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
	X = v
	goto g
y:
	aN = (2 - l2) & 3
	if aN == 0 {
		an = l2
		goto ah
	}
	al = l2
	am = b + 56 + l2<<2
	aO = aN
ai:
	cW = *(*int32)(unsafe.Add(a, uint32(am)))
	if cW == 0 {
		W = al
		goto c
	}
	aP = al + 1
	aQ = aO + -1
	if aQ != 0 {
		al = aP
		am = am + 4
		aO = aQ
		goto ai
	}
	an = aP
ah:
	if uint32(l2+1) < 3 {
		goto h
	}
	C = an
	D = b + 56 + an<<2
aj:
	cX = *(*int32)(unsafe.Add(a, uint32(D)))
	if cX == 0 {
		W = C
		goto c
	}
	cY = *(*int32)(unsafe.Add(a, uint32(D+4)))
	if cY != 0 {
		goto ak
	}
	W = C + 1
	goto c
ab:
	cU = m.G1
	cV = Fn3976(m, l3, aI, b+64, b+56, l2, Y, cU+11143)
	a = m.M
	if cV < 0 {
		goto e
	}
	goto y
w:
	if l2 != 2 {
		goto ad
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l1)))
	aL = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < aL {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = aL + 1
al:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aj
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aM = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < aM {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = aM + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ak
	goto h
x:
	ai = *(*int32)(unsafe.Add(a, uint32(l1)))
	aK = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < aK {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = aK + 1
an:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ai
	cP = m.G1
	cQ = Fn3976(m, l3, aI, b+64, b+56, l2, Y, cP+11143)
	a = m.M
	if cQ < 0 {
		goto e
	}
	if 1 < uint32(l2) {
		goto h
	}
	goto y
ac:
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aJ = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < aJ {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = aJ + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ah
	goto x
ak:
	cZ = *(*int32)(unsafe.Add(a, uint32(D+8)))
	if cZ == 0 {
		goto ae
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(D+12)))
	if c0 == 0 {
		goto af
	}
	aR = C + 4
	if aR != 2 {
		C = aR
		D = D + 16
		goto aj
	}
	goto h
ag:
	c5 = m.G1
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[36])))
	i = Fn3930(m, E, c6)
	a = m.M
	if i != 0 {
		goto ap
	}
	ap = 0
	aD = ap
	aE = ap
	aF = ap
	cs = 60
	ab = E
aq:
	ct = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < ct {
		goto z
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = cu
	if cu != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
z:
	cv = m.G1
	Fn3936(m, cv+11113, cs, cv+2407)
	a = m.M
	aG = 0
	if i == aG {
		y = aD
		z = aE
		A = aF
		B = aG
		goto n
	}
	r = aD
	s = aE
	t = aF
	u = aG
d:
	cw = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cw {
		y = r
		z = s
		A = t
		B = u
		goto n
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cx
	if cx != 0 {
		y = r
		z = s
		A = t
		B = u
		goto n
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	y = r
	z = s
	A = t
	B = u
n:
	if y == 0 {
		goto o
	}
	cy = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cy {
		goto o
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = cz
	if cz != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
o:
	if A == 0 {
		goto p
	}
	cA = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cA {
		goto p
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = cB
	if cB != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
p:
	if z == 0 {
		v = B
		goto i
	}
	cC = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < cC {
		v = B
		goto i
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = cD
	if cD != 0 {
		v = B
		goto i
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	v = B
	goto i
ap:
	K = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < K {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = K + 1
	if K == 1073741823 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = K
	if K != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
q:
	aT = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aT {
		goto A
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = aU
	if aU != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
A:
	c7 = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[39])))
	c8 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aW = *(*int32)(unsafe.Add(a, uint32(c8)+72))
	if aW == 0 {
		goto ar
	}
	c9 = m.T0[aW].(func(*base.Module, int32, int32) int32)(m, d, aV)
	a = m.M
	e = c9
as:
	if e != 0 {
		goto at
	}
	cp = 62
au:
	cq = 0
	k = cq
	l = cq
	n = cp
a:
	cr = m.G1
	Fn3936(m, cr+11113, n, cr+2407)
	a = m.M
	r = e
	s = k
	t = l
	u = 0
	goto d
ar:
	da = m.Env.PyObject_GetAttr(m, d, aV)
	a = m.M
	e = da
	goto as
at:
	aX = 0
	db = m.Env.PyObject_IsInstance(m, e, i)
	a = m.M
	switch db + 1 {
	case 0:
		k = aX
		l = aX
		n = 63
		goto a
	case 1:
		goto av
	default:
	}
	dc = m.G1
	aY = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[40])))
	dd = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aZ = *(*int32)(unsafe.Add(a, uint32(dd)+72))
	if aZ == 0 {
		goto aw
	}
	de = m.T0[aZ].(func(*base.Module, int32, int32) int32)(m, d, aY)
	a = m.M
	f = de
ax:
	if f != 0 {
		goto ay
	}
	cp = 64
	goto au
r:
	k = 0
	l = aB
	n = aC
	goto a
B:
	aB = f
	aC = 69
	goto r
C:
	dz = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[39])))
	dA = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bd = *(*int32)(unsafe.Add(a, uint32(dA)+72))
	if bd == 0 {
		goto az
	}
	dB = m.T0[bd].(func(*base.Module, int32, int32) int32)(m, e, bc)
	a = m.M
	c = dB
aA:
	if c != 0 {
		goto aB
	}
	aB = g
	aC = 72
	goto r
j:
	dt = m.G1
	du = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[41])))
	dv = *(*int32)(unsafe.Add(a, uint32(F)+12))
	L = m.Env.X_PyDict_GetItem_KnownHash(m, du, F, dv)
	a = m.M
	if L == 0 {
		goto aC
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < a7 {
		as = L
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = a7 + 1
	as = L
D:
	ba = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ba {
		goto E
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bb
	if bb != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
E:
	g = as
	goto C
F:
	if a6 == 0 {
		g = f
		goto C
	}
	dr = m.G1
	ds = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[42])))
	F = ds
	goto j
k:
	a2 = 68
	o = m.Env.PyObject_RichCompare(m, f, w, int32(2))
	a = m.M
	if o == 0 {
		aB = f
		aC = a2
		goto r
	}
	dm = m.G12
	if o == dm {
		goto G
	}
	dn = m.G11
	if o == dn {
		goto G
	}
	do = m.G5
	if o != do {
		goto aD
	}
G:
	dp = m.G12
	ar = base.B2i32(o == dp)
aE:
	a3 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < a3 {
		goto H
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = a4
	if a4 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
H:
	a5 = 0
	if ar < a5 {
		k = a5
		l = f
		n = a2
		goto a
	}
	a6 = ar
	goto F
av:
	a1 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a1 {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = a1 + 1
aF:
	r = e
	s = 0
	t = 0
	u = d
	goto d
aw:
	df = m.Env.PyObject_GetAttr(m, d, aY)
	a = m.M
	f = df
	goto ax
ay:
	dg = m.G1
	w = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[42])))
	dh = m.G5
	if w != dh {
		goto aG
	}
	a0 = m.G5
	if f == a0 {
		F = a0
		goto j
	}
	goto k
aG:
	aq = *(*int32)(unsafe.Add(a, uint32(f)+4))
	di = m.G23
	if aq == di {
		goto k
	}
	dj = m.G24
	if aq != dj {
		goto aH
	}
	if f != w {
		goto k
	}
	F = w
	goto j
aH:
	dk = m.G25
	if aq != dk {
		goto k
	}
	if f == w {
		F = w
		goto j
	}
	dl = m.Env.PyUnicode_Equal(m, f, w)
	a = m.M
	a6 = base.B2i32(dl != 0)
	goto F
aD:
	dq = m.Env.PyObject_IsTrue(m, o)
	a = m.M
	ar = dq
	goto aE
aC:
	a8 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a8 == 0 {
		goto aI
	}
	dw = m.G17
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	dy = m.Env.PyErr_GivenExceptionMatches(m, a8, dx)
	a = m.M
	if dy == 0 {
		goto B
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aI:
	a9 = Fn3938(m, F)
	a = m.M
	if a9 == 0 {
		goto B
	}
	as = a9
	goto D
az:
	dC = m.Env.PyObject_GetAttr(m, e, bc)
	a = m.M
	c = dC
	goto aA
aB:
	be = m.G1
	dD = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[41])))
	at = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[43])))
	dE = *(*int32)(unsafe.Add(a, uint32(at)+12))
	N = m.Env.X_PyDict_GetItem_KnownHash(m, dD, at, dE)
	a = m.M
	if N == 0 {
		goto aJ
	}
	bf = *(*int32)(unsafe.Add(a, uint32(N)))
	if bf < 1073741824 {
		goto aK
	}
	if c == N {
		goto s
	}
	h = c
b:
	bF = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bF {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bF + 1
aL:
	bG = m.G1
	d3 = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[41])))
	ax = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[44])))
	d4 = *(*int32)(unsafe.Add(a, uint32(ax)+12))
	S = m.Env.X_PyDict_GetItem_KnownHash(m, d3, ax, d4)
	a = m.M
	if S == 0 {
		goto aM
	}
	bH = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bH {
		j = S
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = bH + 1
	j = S
I:
	d8 = m.G1
	bK = *(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[45])))
	d9 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bL = *(*int32)(unsafe.Add(a, uint32(d9)+72))
	if bL == 0 {
		goto aN
	}
	ea = m.T0[bL].(func(*base.Module, int32, int32) int32)(m, d, bK)
	a = m.M
	H = ea
aO:
	bM = 81
	if H != 0 {
		goto aP
	}
	b8 = j
	b9 = 0
	ca = bM
aQ:
	cd = b8
	ce = b9
	cf = ca
aR:
	cg = h
	U = cd
	V = ce
	aa = d
	ch = cf
aS:
	ci = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < ci {
		goto J
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = cj
	if cj != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
J:
	if V == 0 {
		goto t
	}
	ck = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < ck {
		goto t
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = cl
	if cl != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
t:
	if U == 0 {
		goto u
	}
	cm = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < cm {
		goto u
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = cn
	if cn != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
u:
	co = m.G1
	Fn3936(m, co+11113, ch, co+2407)
	a = m.M
	r = e
	s = cg
	t = g
	u = 0
	goto d
s:
	dJ = m.G1
	bj = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[46])))
	dK = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bk = *(*int32)(unsafe.Add(a, uint32(dK)+72))
	if bk == 0 {
		goto aT
	}
	dL = m.T0[bk].(func(*base.Module, int32, int32) int32)(m, e, bj)
	a = m.M
	G = dL
aU:
	if G != 0 {
		goto aV
	}
	k = c
	l = g
	n = 74
	goto a
K:
	if 1073741823 < av {
		goto L
	}
	bi = av + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bi
	if bi != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	if c == O {
		goto s
	}
	h = c
	goto b
aJ:
	bh = m.Env.PyErr_Occurred(m)
	a = m.M
	if bh == 0 {
		goto M
	}
	dF = m.G17
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	dH = m.Env.PyErr_GivenExceptionMatches(m, bh, dG)
	a = m.M
	if dH != 0 {
		goto aW
	}
	k = c
	l = g
	n = 73
	goto a
aK:
	bg = bf + 1
	*(*int32)(unsafe.Add(a, uint32(N))) = bg
	O = N
	av = bg
	goto K
M:
	au = Fn3938(m, at)
	a = m.M
	if au != 0 {
		goto aX
	}
	k = c
	l = g
	n = 73
	goto a
aW:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto M
aX:
	dI = *(*int32)(unsafe.Add(a, uint32(au)))
	O = au
	av = dI
	goto K
L:
	if c == O {
		goto s
	}
	h = c
	goto b
aT:
	dM = m.Env.PyObject_GetAttr(m, e, bj)
	a = m.M
	G = dM
	goto aU
aV:
	bl = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bl {
		goto N
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bm
	if bm != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
N:
	dN = m.G5
	if G != dN {
		goto aY
	}
	dO = m.G1
	dP = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[47])))
	q = Fn3931(m, dP)
	a = m.M
	if q != 0 {
		goto aZ
	}
	k = c
	l = g
	n = 75
	goto a
O:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	h = bE
	goto b
aY:
	bt = m.G1
	dU = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[41])))
	aw = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[48])))
	dV = *(*int32)(unsafe.Add(a, uint32(aw)+12))
	Q = m.Env.X_PyDict_GetItem_KnownHash(m, dU, aw, dV)
	a = m.M
	if Q == 0 {
		goto a0
	}
	bu = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bu {
		p = Q
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = bu + 1
	p = Q
P:
	dZ = m.G1
	bx = *(*int32)(unsafe.Add(a, uint32(dZ)+uint32(_consts[49])))
	d0 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	by = *(*int32)(unsafe.Add(a, uint32(d0)+72))
	if by == 0 {
		goto a1
	}
	d1 = m.T0[by].(func(*base.Module, int32, int32) int32)(m, p, bx)
	a = m.M
	R = d1
a2:
	if R != 0 {
		goto a3
	}
	bz = 0
	cg = c
	U = bz
	V = bz
	aa = p
	ch = 78
	goto aS
aZ:
	dQ = m.G1
	bn = *(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[50])))
	dR = *(*int32)(unsafe.Add(a, uint32(q)+4))
	bo = *(*int32)(unsafe.Add(a, uint32(dR)+72))
	if bo == 0 {
		goto a4
	}
	dS = m.T0[bo].(func(*base.Module, int32, int32) int32)(m, q, bn)
	a = m.M
	P = dS
a5:
	if P != 0 {
		goto a6
	}
	aD = e
	aE = c
	aF = g
	cs = 75
	ab = q
	goto aq
a4:
	dT = m.Env.PyObject_GetAttr(m, q, bn)
	a = m.M
	P = dT
	goto a5
a6:
	bp = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bp {
		goto Q
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bq
	if bq != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
Q:
	br = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < br {
		h = P
		goto b
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bs
	if bs == 0 {
		bE = P
		goto O
	}
	h = P
	goto b
a0:
	bv = m.Env.PyErr_Occurred(m)
	a = m.M
	if bv == 0 {
		goto R
	}
	dW = m.G17
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	dY = m.Env.PyErr_GivenExceptionMatches(m, bv, dX)
	a = m.M
	if dY != 0 {
		goto a7
	}
	k = c
	l = g
	n = 78
	goto a
R:
	bw = Fn3938(m, aw)
	a = m.M
	if bw != 0 {
		p = bw
		goto P
	}
	k = c
	l = g
	n = 78
	goto a
a7:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto R
a1:
	d2 = m.Env.PyObject_GetAttr(m, p, bx)
	a = m.M
	R = d2
	goto a2
a3:
	bA = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bA {
		goto S
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bB
	if bB != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
S:
	bC = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bC {
		h = R
		goto b
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bD
	if bD != 0 {
		h = R
		goto b
	}
	bE = R
	goto O
T:
	cd = cb
	ce = 0
	cf = cc
	goto aR
U:
	cb = 0
	cc = 81
	goto T
aM:
	bI = m.Env.PyErr_Occurred(m)
	a = m.M
	if bI == 0 {
		goto a8
	}
	d5 = m.G17
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	d7 = m.Env.PyErr_GivenExceptionMatches(m, bI, d6)
	a = m.M
	if d7 == 0 {
		goto U
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a8:
	bJ = Fn3938(m, ax)
	a = m.M
	if bJ == 0 {
		goto U
	}
	j = bJ
	goto I
aN:
	eb = m.Env.PyObject_GetAttr(m, d, bK)
	a = m.M
	H = eb
	goto aO
aP:
	ec = *(*int32)(unsafe.Add(a, uint32(j)+4))
	ed = m.G22
	if ec == ed {
		goto a9
	}
	T = j
	bR = b + 64 | 4
	I = 0
	bS = -2147483645
ba:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = c1
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = I
	J = Fn3935(m, T, bR, bS)
	a = m.M
	if I == 0 {
		goto v
	}
	bT = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bT {
		goto v
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bU
	if bU != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
v:
	bV = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bV {
		goto V
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bW
	if bW != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
V:
	bX = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bX {
		goto W
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = bY
	if bY != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
W:
	aA = 0
	if J == aA {
		cb = aA
		cc = bM
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	ee = m.G1
	x = *(*int32)(unsafe.Add(a, uint32(ee)+uint32(_consts[51])))
	if x == 0 {
		goto bb
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bZ {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = bZ + 1
bc:
	ef = m.G1
	eg = *(*int32)(unsafe.Add(a, uint32(ef)+uint32(_consts[52])))
	b0 = m.Env.PyObject_VectorcallMethod(m, eg, b+64, int32(-2147483647), x)
	a = m.M
	b1 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < b1 {
		goto X
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = b2
	if b2 != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
X:
	b3 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < b3 {
		goto Y
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = b4
	if b4 != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
Y:
	b5 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < b5 {
		goto Z
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = b6
	if b6 != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
Z:
	if b0 == 0 {
		goto bd
	}
	r = e
	s = h
	t = g
	u = b0
	goto d
a9:
	ay = *(*int32)(unsafe.Add(a, uint32(j)+8))
	az = *(*int32)(unsafe.Add(a, uint32(j)+12))
	bN = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < bN {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = bN + 1
be:
	bO = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < bO {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = bO + 1
bf:
	bP = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bP {
		goto aa
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bQ
	if bQ != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
aa:
	T = ay
	bR = b + 64
	I = az
	bS = 4
	goto ba
bb:
	b8 = aA
	b9 = J
	ca = 79
	goto aQ
bd:
	b7 = m.G1
	Fn3936(m, b7+11113, 79, b7+2407)
	a = m.M
	r = e
	s = h
	t = g
	u = 0
	goto d
}
func Fn4000(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aM, cV, b, am, an, cW, cX, cY, aN, cZ, aO, c0, aP, w, ao, aQ int32
	var ap, aR, O, aS, c1, c2, c3, c4, c5, z, aT, aU, aq, c6, c7, c8 int32
	var c9, ar, aV, da, as, db, A, aW, aX, dc, dd, de, aY, f, df, dg int32
	var P, at, aZ, a0, a1, a2, B, a3, a4, a5, c, Q, a6, a7, R, a8 int32
	var a9, dh, di, dj, dk, ba, S, dl, dm, dn, bb, bc, x, bd, do, be int32
	var dp, dq, dr, bf, ds, dt, bg, du, bh, bi, bj, bk, o, bl, bm, dv int32
	var dw, au, av, bn, bo, dx, T, U, C, aw, ax, g, bp, bq, ay, p int32
	var q, dy, az, br, bs, aA, bt, bu, aB, bv, dz, aC, dA, D, bw, bx int32
	var dB, dC, dD, by, h, dE, dF, V, aD, bz, bA, bB, bC, E, bD, bE int32
	var bF, dG, W, bG, bH, bI, bJ, F, dH, bK, bL, bM, bN, bO, bP, d int32
	var bQ, dI, aE, dJ, G, bR, bS, dK, dL, dM, bT, aF, n, bU, aG, dN int32
	var dO, e, bV, bW, bX, bY, dP, dQ, dR, aH, bZ, b0, aI, dS, aJ, H int32
	var b1, dT, dU, X, aK, b2, b3, b4, b5, I, r, b6, b7, dV, dW, s int32
	var b8, b9, ca, cb, cc, cd, ce, cf, cg, ch, ci, Y, J, K, cj, ck int32
	var cl, cm, t, cn, co, cp, i, j, k, Z, cq, cr, L, cs, ct, u int32
	var l, y, aa, cu, cv, cw, cx, cy, aL, ab, ac, cz, cA, v, ad, cB int32
	var cC, ae, cD, cE, af, cF, cG, ag, cH, cI, ah, cJ, cK, ai, cL, cM int32
	var aj, cN, cO, ak, cP, cQ, al, cR, cS, cT, N int32
	var cU, dX, dY, dZ int64
	_, _, _, _ = c5, c9, dn, dr
	aM = 0
	cV = m.G0
	b = cV - 144
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aM
	cU = 0
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cU
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cU
	am = m.G1
	dX = *(*int64)(unsafe.Add(a, uint32(am)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = dX
	dY = *(*int64)(unsafe.Add(a, uint32(am)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = dY
	dZ = *(*int64)(unsafe.Add(a, uint32(am)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = dZ
	if l3 == aM {
		goto B
	}
	an = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if an < 0 {
		goto a
	}
	if an == 0 {
		goto B
	}
	if l2 != 0 {
		goto C
	}
	cW = m.G1
	cX = Fn3976(m, l3, l1+l2<<2, b+80, b+112, 0, an, cW+48810)
	a = m.M
	if -1 < cX {
		goto ae
	}
	cY = *(*int32)(unsafe.Add(a, uint32(b)+112))
	z = cY
af:
	if z == 0 {
		goto a
	}
	aT = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aT {
		goto a
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aU
	if aU != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
a:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if ai == 0 {
		goto i
	}
	cL = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < cL {
		goto i
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = cM
	if cM != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
i:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if aj == 0 {
		goto j
	}
	cN = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < cN {
		goto j
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = cO
	if cO != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
j:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if ak == 0 {
		goto k
	}
	cP = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < cP {
		goto k
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = cQ
	if cQ != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
k:
	al = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if al == 0 {
		goto l
	}
	cR = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < cR {
		goto l
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = cS
	if cS != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
l:
	cT = m.G1
	Fn3936(m, cT+48780, 168, cT+2407)
	a = m.M
	N = 0
e:
	m.G0 = b + 144
	return N
f:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if ad == 0 {
		goto m
	}
	cB = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cB {
		goto m
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = cC
	if cC != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
m:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if ae == 0 {
		goto n
	}
	cD = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cD {
		goto n
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = cE
	if cE != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
n:
	af = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if af == 0 {
		goto o
	}
	cF = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < cF {
		goto o
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = cG
	if cG != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
o:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if ag == 0 {
		goto p
	}
	cH = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cH {
		goto p
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = cI
	if cI != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
p:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if ah == 0 {
		N = v
		goto e
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cJ {
		N = v
		goto e
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = cK
	if cK != 0 {
		N = v
		goto e
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
	N = v
	goto e
D:
	cz = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cz {
		v = ac
		goto f
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = cA
	if cA != 0 {
		v = ac
		goto f
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
	v = ac
	goto f
b:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if aa == 0 {
		goto q
	}
	cu = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cu {
		goto q
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = cv
	if cv != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
q:
	if l == 0 {
		goto r
	}
	cw = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cw {
		goto r
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cx
	if cx != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
r:
	cy = m.G1
	Fn3936(m, cy+48780, y, cy+2407)
	a = m.M
	aL = 0
	if u == aL {
		v = aL
		goto f
	}
	ab = u
	ac = aL
	goto D
c:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if Z == 0 {
		goto s
	}
	cq = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cq {
		goto s
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = cr
	if cr != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
s:
	L = 0
	if i == L {
		u = j
		l = L
		y = k
		goto b
	}
	cs = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cs {
		u = j
		l = L
		y = k
		goto b
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ct
	if ct != 0 {
		u = j
		l = L
		y = k
		goto b
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	u = j
	l = L
	y = k
	goto b
E:
	cp = 0
	i = cp
	j = cp
	k = 188
	goto c
F:
	if bb == 0 {
		d = c
		goto G
	}
	bc = 191
	x = m.Env.PyDict_New(m)
	a = m.M
	if x == 0 {
		i = R
		j = c
		k = bc
		goto c
	}
	bd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bd
	do = m.G5
	if c != do {
		goto ag
	}
	be = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = be + 14935
	dp = m.G4
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	dr = m.Env.PyErr_Format(m, dq, be+104551, b+64)
	a = m.M
	t = bd
d:
	cn = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cn {
		goto H
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = co
	if co != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
H:
	i = t
	j = c
	k = bc
	goto c
C:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	S = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = S + 48810
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = S + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = S + 21106
	dl = m.G13
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	dn = m.Env.PyErr_Format(m, dm, S+104387, b+16)
	a = m.M
	goto a
ah:
	ar = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ar
	aV = m.G1
	da = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[41])))
	as = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[56])))
	db = *(*int32)(unsafe.Add(a, uint32(as)+12))
	A = m.Env.X_PyDict_GetItem_KnownHash(m, da, as, db)
	a = m.M
	if A == ar {
		goto ai
	}
	aW = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aW {
		f = A
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = aW + 1
	f = A
I:
	df = *(*int32)(unsafe.Add(a, uint32(f)+4))
	dg = m.G22
	if df == dg {
		goto aj
	}
	B = f
	a3 = 0
	a4 = b + 80 | 4
	a5 = -2147483644
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aR
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aQ
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = a3
	c = Fn3935(m, B, a4, a5)
	a = m.M
	Q = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if Q == 0 {
		goto t
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < a6 {
		goto t
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = a7
	if a7 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
t:
	R = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = R
	a8 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < a8 {
		goto J
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = a9
	if a9 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
J:
	if c != 0 {
		goto al
	}
	i = R
	j = 0
	k = 188
	goto c
B:
	if l2 != 0 {
		goto C
	}
	aq = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aq + 48810
	c6 = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = c6
	c7 = m.G13
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	c9 = m.Env.PyErr_Format(m, c8, aq+91793, b)
	a = m.M
	goto a
ae:
	aN = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if aN != 0 {
		w = aN
		goto am
	}
	cZ = m.G11
	aO = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if 1073741823 < aO {
		goto an
	}
	c0 = m.G11
	*(*int32)(unsafe.Add(a, uint32(c0))) = aO + 1
an:
	aP = m.G11
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aP
	w = aP
am:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if ao != 0 {
		goto ao
	}
	O = b + 80
u:
	aS = m.G1
	c1 = *(*int32)(unsafe.Add(a, uint32(O)))
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aS + 48810
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = c2
	c3 = m.G13
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	c5 = m.Env.PyErr_Format(m, c4, aS+91793, b+48)
	a = m.M
	z = ao
	goto af
ao:
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if aQ == 0 {
		O = b + 80 | 4
		goto u
	}
	ap = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if ap == 0 {
		O = b + 80 | 8
		goto u
	}
	aR = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if aR != 0 {
		goto ah
	}
	O = b + 80 | 12
	goto u
ai:
	aX = m.Env.PyErr_Occurred(m)
	a = m.M
	if aX == 0 {
		goto ap
	}
	dc = m.G17
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	de = m.Env.PyErr_GivenExceptionMatches(m, aX, dd)
	a = m.M
	if de == 0 {
		goto E
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ap:
	aY = Fn3938(m, as)
	a = m.M
	if aY == 0 {
		goto E
	}
	f = aY
	goto I
aj:
	P = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = P
	at = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aZ = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < aZ {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = aZ + 1
aq:
	a0 = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < a0 {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = a0 + 1
ar:
	a1 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < a1 {
		goto K
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = a2
	if a2 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
K:
	B = at
	a3 = P
	a4 = b + 80
	a5 = 5
	goto ak
al:
	dh = m.G12
	if w == dh {
		goto L
	}
	di = m.G11
	if w == di {
		goto L
	}
	dj = m.G5
	if w != dj {
		goto as
	}
L:
	dk = m.G12
	bb = base.B2i32(w == dk)
	goto F
as:
	ba = m.Env.PyObject_IsTrue(m, w)
	a = m.M
	if 0 <= ba {
		bb = ba
		goto F
	}
	i = 0
	j = c
	k = 190
	goto c
M:
	if K == 0 {
		goto v
	}
	cj = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < cj {
		goto v
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = ck
	if ck != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
v:
	if J == 0 {
		t = g
		goto d
	}
	cl = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < cl {
		t = g
		goto d
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = cm
	if cm != 0 {
		t = g
		goto d
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	t = g
	goto d
g:
	J = aA
	K = az
	goto M
G:
	bQ = m.G1
	dI = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[41])))
	aE = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[47])))
	dJ = *(*int32)(unsafe.Add(a, uint32(aE)+12))
	G = m.Env.X_PyDict_GetItem_KnownHash(m, dI, aE, dJ)
	a = m.M
	if G == 0 {
		goto at
	}
	bR = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bR {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = bR + 1
au:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = G
	n = G
av:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = d
	bU = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bU {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bU + 1
aw:
	aG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aG
	dN = m.G1
	dO = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = d
	e = m.Env.PyObject_VectorcallMethod(m, dO, b+80, int32(-2147483647), aG)
	a = m.M
	bV = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bV {
		goto N
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bW
	if bW != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
N:
	bX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bX
	bY = 193
	if e == bX {
		u = d
		l = aG
		y = bY
		goto b
	}
	dP = *(*int32)(unsafe.Add(a, uint32(e)+4))
	dQ = m.G37
	if dP != dQ {
		goto O
	}
	dR = m.Env.PyUnstable_Object_IsUniquelyReferenced(m, e)
	a = m.M
	if dR == 0 {
		goto O
	}
	aH = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aH {
		b0 = aH
		goto ax
	}
	bZ = aH + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = bZ
	b0 = bZ
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = e
	aJ = b0
	H = e
ay:
	if 1073741823 < aJ {
		goto P
	}
	b1 = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = b1
	if b1 != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
P:
	dT = *(*int32)(unsafe.Add(a, uint32(n)+4))
	dU = m.G22
	if dT == dU {
		goto az
	}
	I = n
	r = 0
	b6 = b + 84
	b7 = -2147483648
aA:
	dV = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = dV
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = r
	dW = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[59])))
	if s == 0 {
		Y = r
		goto w
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < b8 {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = b8 + 1
aB:
	b9 = m.Env.PyObject_Vectorcall(m, I, b6, b7, s)
	a = m.M
	if r == 0 {
		goto x
	}
	ca = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ca {
		goto x
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cb
	if cb != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
x:
	cc = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < cc {
		goto Q
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = cd
	if cd != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	ce = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ce {
		goto R
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cf
	if cf != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
R:
	cg = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < cg {
		goto S
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = ch
	if ch != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
S:
	ci = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ci
	if b9 != 0 {
		ab = d
		ac = b9
		goto D
	}
	Y = ci
w:
	i = Y
	j = d
	k = 193
	goto c
ag:
	bf = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ds = m.G10
	dt = m.G1
	if bf == ds {
		goto aC
	}
	bg = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[60])))
	du = m.G38
	if bf != du {
		goto aD
	}
aC:
	bh = m.Env.PyDict_Size(m, c)
	a = m.M
	bi = *(*int32)(unsafe.Add(a, uint32(c)))
	if bi <= 1073741823 {
		goto aE
	}
	C = c
	aw = 1
	ax = bh
T:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = C
	if C != 0 {
		g = C
		bp = aw
		bq = ax
		goto U
	}
	t = 0
	goto d
U:
	ay = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = ay
	p = ay
	q = ay
aF:
	dy = Fn3989(m, g, bq, b+136, b+140, b+132, bp)
	a = m.M
	switch dy + 1 {
	case 0:
		J = p
		K = q
		goto M
	case 1:
		goto aG
	default:
	}
	az = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if q == 0 {
		goto y
	}
	br = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < br {
		goto y
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bs
	if bs != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
y:
	aA = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if p == 0 {
		goto z
	}
	bt = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bt {
		goto z
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bu
	if bu != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
z:
	aB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aB
	bv = m.G1
	dz = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[41])))
	aC = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[61])))
	dA = *(*int32)(unsafe.Add(a, uint32(aC)+12))
	D = m.Env.X_PyDict_GetItem_KnownHash(m, dz, aC, dA)
	a = m.M
	if D == aB {
		goto aH
	}
	bw = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bw {
		h = D
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = bw + 1
	h = D
V:
	dE = *(*int32)(unsafe.Add(a, uint32(h)+4))
	dF = m.G22
	if dE == dF {
		goto aI
	}
	E = h
	bD = 0
	bE = -2147483646
	bF = b + 84
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aA
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bD
	dG = Fn3935(m, E, bF, bE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = dG
	W = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if W == 0 {
		goto A
	}
	bG = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < bG {
		goto A
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = bH
	if bH != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
A:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	bI = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bI {
		goto W
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bJ
	if bJ != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
W:
	F = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if F == 0 {
		goto g
	}
	dH = m.Env.PyDict_SetItem(m, x, az, F)
	a = m.M
	if dH != 0 {
		goto g
	}
	bK = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bK {
		goto X
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bL
	if bL != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
X:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = 0
	p = aA
	q = az
	goto aF
Y:
	g = o
	bp = bk
	bq = 0
	goto U
aD:
	if bg == 0 {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	bk = 0
	o = m.Env.PyObject_VectorcallMethod(m, bg, b+80, int32(-2147483647), bk)
	a = m.M
	if o != 0 {
		goto aL
	}
	bl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bl
	t = bl
	goto d
aE:
	bj = 1
	*(*int32)(unsafe.Add(a, uint32(c))) = bi + bj
	C = c
	aw = bj
	ax = bh
	goto T
h:
	C = T
	aw = 0
	ax = U
	goto T
aK:
	dx = m.Env.PyObject_GetIter(m, c)
	a = m.M
	T = dx
	U = 0
	goto h
aL:
	bm = *(*int32)(unsafe.Add(a, uint32(o)+4))
	dv = m.G32
	if bm == dv {
		goto Y
	}
	dw = m.G37
	if bm == dw {
		goto Y
	}
	au = m.Env.PyObject_GetIter(m, o)
	a = m.M
	av = 0
	bn = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bn {
		T = au
		U = av
		goto h
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bo
	if bo != 0 {
		T = au
		U = av
		goto h
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	T = au
	U = av
	goto h
aG:
	bM = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bM {
		goto Z
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bN
	if bN != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
Z:
	Fn3923(m, q)
	a = m.M
	Fn3923(m, p)
	a = m.M
	bO = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bO {
		goto aa
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bP
	if bP != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aa:
	d = x
	goto G
aH:
	bx = m.Env.PyErr_Occurred(m)
	a = m.M
	if bx == 0 {
		goto aM
	}
	dB = m.G17
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	dD = m.Env.PyErr_GivenExceptionMatches(m, bx, dC)
	a = m.M
	if dD == 0 {
		goto g
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aM:
	by = Fn3938(m, aC)
	a = m.M
	if by == 0 {
		goto g
	}
	h = by
	goto V
aI:
	V = *(*int32)(unsafe.Add(a, uint32(h)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = V
	aD = *(*int32)(unsafe.Add(a, uint32(h)+8))
	bz = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bz {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = bz + 1
aN:
	bA = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < bA {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = bA + 1
aO:
	bB = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bB {
		goto ab
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bC
	if bC != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
ab:
	E = aD
	bD = V
	bE = 3
	bF = b + 80
	goto aJ
at:
	bS = m.Env.PyErr_Occurred(m)
	a = m.M
	if bS == 0 {
		goto ac
	}
	dK = m.G17
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	dM = m.Env.PyErr_GivenExceptionMatches(m, bS, dL)
	a = m.M
	if dM != 0 {
		goto aP
	}
	bT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bT
	Y = bT
	goto w
ac:
	aF = Fn3938(m, aE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aF
	if aF == 0 {
		Y = R
		goto w
	}
	n = aF
	goto av
aP:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ac
O:
	aI = m.Env.PySequence_List(m, e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aI
	if aI == 0 {
		u = d
		l = e
		y = bY
		goto b
	}
	dS = *(*int32)(unsafe.Add(a, uint32(e)))
	aJ = dS
	H = aI
	goto ay
az:
	X = *(*int32)(unsafe.Add(a, uint32(n)+8))
	aK = *(*int32)(unsafe.Add(a, uint32(n)+12))
	b2 = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < b2 {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = b2 + 1
aQ:
	b3 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < b3 {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = b3 + 1
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = X
	b4 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < b4 {
		goto ad
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = b5
	if b5 != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
ad:
	I = X
	r = aK
	b6 = b + 80
	b7 = 1
	goto aA
}
func Fn4812(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cA, b, aD, cB, af, ag, aE, cC, cD, aF, cE, aG, cF, aH, ah, cG int32
	var P, cH, cI, cJ, Q, aI, aJ, ai, aK, cK, aL, cL, aM, s, c, j int32
	var cM, aN, cN, aO, cO, R, cP, cQ, cR, S, aP, aQ, aR, cS, k, aS int32
	var aT, cT, aU, cU, aV, cV, cW, t, T, aW, aX, aY, cX, aZ, cY, aj int32
	var cZ, H, a0, a1, c0, c1, c2, ak, al, a2, a3, am, c3, c4, an, a4 int32
	var a5, a6, ao, a7, o, h, a8, ap, c5, z, c6, a9, c7, ba, c8, c9 int32
	var da, bb, bc, bd, be, db, dc, dd, de, df, dg, dh, p, bf, bg, bh int32
	var aq, di, dj, A, bi, bj, dk, dl, U, ar, bk, bl, bm, bn, I, B int32
	var bo, bp, d, bq, br, bs, bt, bu, bv, bw, bx, dm, C, dn, as, u int32
	var do, by, at, bz, au, bA, dp, V, v, w, bB, dq, av, dr, J, bC int32
	var bD, ds, dt, du, bE, aw, bF, l, bG, bH, bI, bJ, dv, dw, dx, dy int32
	var q, bK, bL, bM, W, ax, bN, bO, bP, bQ, bR, bS, ay, X, dz, dA int32
	var dB, dC, bT, i, bU, dD, dE, dF, dG, bV, bW, bX, bY, dH, dI, bZ int32
	var b0, b1, b2, b3, az, b4, b5, aA, b6, b7, b8, b9, ca, dJ, dK, Y int32
	var dL, dM, K, cb, cc, cd, D, Z, ce, cf, dN, dO, dP, dQ, dR, dS int32
	var E, cg, ch, L, N, aa, ci, cj, ck, cl, cm, e, f, g, ab, cn int32
	var co, n, F, G, ac, cp, cq, cr, cs, ct, aB, aC, x, y, cu, cv int32
	var r, ad, cw, cx, ae, cy, cz, O int32
	var dT int64
	_, _ = cJ, cR
	cA = m.G0
	b = cA - 112
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	aD = m.G1
	cB = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[62])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cB
	dT = *(*int64)(unsafe.Add(a, uint32(aD)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dT
	if l3 == 0 {
		goto q
	}
	af = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if af < 0 {
		goto h
	}
	if af == 0 {
		goto q
	}
	switch l2 {
	case 0:
		goto r
	case 1:
		goto T
	default:
	}
U:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	R = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = R + 56987
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = R + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = R + 104795
	cP = m.G13
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	cR = m.Env.PyErr_Format(m, cQ, R+104387, b)
	a = m.M
d:
	S = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if S == 0 {
		goto i
	}
	aP = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < aP {
		goto i
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = aQ
	if aQ != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
i:
	aR = m.G1
	Fn4675(m, aR+56933, 113, aR+1805)
	a = m.M
	O = 0
e:
	m.G0 = b + 112
	return O
s:
	aS = 0
	aT = 127
	if k != 0 {
		goto V
	}
	e = aS
	f = 0
	g = aT
a:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if ab == 0 {
		n = e
		F = f
		G = g
		goto b
	}
	cn = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cn {
		n = e
		F = f
		G = g
		goto b
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = co
	if co != 0 {
		n = e
		F = f
		G = g
		goto b
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
	n = e
	F = f
	G = g
b:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if ac == 0 {
		goto j
	}
	cp = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cp {
		goto j
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = cq
	if cq != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
j:
	if n == 0 {
		goto k
	}
	cr = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cr {
		goto k
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cs
	if cs != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
k:
	ct = m.G1
	Fn4675(m, ct+56933, G, ct+1805)
	a = m.M
	aB = 0
	aC = F
W:
	if aC == 0 {
		r = aB
		goto f
	}
	x = aB
	y = aC
g:
	cu = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cu {
		r = x
		goto f
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = cv
	if cv != 0 {
		r = x
		goto f
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	r = x
f:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if ad == 0 {
		goto l
	}
	cw = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cw {
		goto l
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = cx
	if cx != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
l:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if ae == 0 {
		O = r
		goto e
	}
	cy = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cy {
		O = r
		goto e
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = cz
	if cz != 0 {
		O = r
		goto e
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
	O = r
	goto e
X:
	cS = m.Env.PyObject_GetAttr(m, c, aN)
	a = m.M
	k = cS
	goto s
m:
	c = *(*int32)(unsafe.Add(a, uint32(b)+56))
	j = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = j
	cM = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[64])))
	cN = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aO = *(*int32)(unsafe.Add(a, uint32(cN)+72))
	if aO == j {
		goto X
	}
	cO = m.T0[aO].(func(*base.Module, int32, int32) int32)(m, c, aN)
	a = m.M
	k = cO
	goto s
q:
	if l2 != 1 {
		goto U
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l1)))
	aK = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < aK {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = aK + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ai
	cK = m.G11
	aL = *(*int32)(unsafe.Add(a, uint32(cK)))
	if 1073741823 < aL {
		goto Z
	}
	cL = m.G11
	*(*int32)(unsafe.Add(a, uint32(cL))) = aL + 1
Z:
	aM = m.G11
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aM
	s = aM
	goto m
h:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if Q == 0 {
		goto d
	}
	aI = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < aI {
		goto d
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = aJ
	if aJ != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	goto d
r:
	cC = m.G1
	cD = Fn4803(m, l3, l1+l2<<2, b+64, b+56, l2, af, cC+56987)
	a = m.M
	if cD < 0 {
		goto h
	}
	aF = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aF != 0 {
		ah = aF
		goto aa
	}
	cE = m.G11
	aG = *(*int32)(unsafe.Add(a, uint32(cE)))
	if 1073741823 < aG {
		goto ab
	}
	cF = m.G11
	*(*int32)(unsafe.Add(a, uint32(cF))) = aG + 1
ab:
	aH = m.G11
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aH
	ah = aH
aa:
	if l2 != 0 {
		s = ah
		goto m
	}
	cG = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if cG != 0 {
		s = ah
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	P = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = P + 56987
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = P + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = P + 104795
	cH = m.G13
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	cJ = m.Env.PyErr_Format(m, cI, P+104387, b+32)
	a = m.M
	goto h
T:
	ag = *(*int32)(unsafe.Add(a, uint32(l1)))
	aE = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < aE {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = aE + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ag
	goto r
V:
	cT = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[65])))
	cU = *(*int32)(unsafe.Add(a, uint32(k)+4))
	aV = *(*int32)(unsafe.Add(a, uint32(cU)+72))
	if aV == 0 {
		goto ad
	}
	cV = m.T0[aV].(func(*base.Module, int32, int32) int32)(m, k, aU)
	a = m.M
	t = cV
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = t
	T = *(*int32)(unsafe.Add(a, uint32(k)))
	if t == 0 {
		goto af
	}
	if 1073741823 < T {
		goto t
	}
	aW = T + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aW
	if aW != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
t:
	aX = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aX {
		goto u
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aY
	if aY != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
u:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	cX = m.G5
	if t != cX {
		goto ag
	}
	aZ = m.G1
	cY = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[66])))
	aj = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[67])))
	cZ = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	H = m.Env.X_PyDict_GetItem_KnownHash(m, cY, aj, cZ)
	a = m.M
	if H == 0 {
		goto ah
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < a0 {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = a0 + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = H
	o = H
aj:
	h = m.Env.PyTuple_New(m, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = h
	a8 = 0
	ap = 128
	if h != 0 {
		goto ak
	}
	e = a8
	f = 0
	g = ap
	goto a
ad:
	cW = m.Env.PyObject_GetAttr(m, k, aU)
	a = m.M
	t = cW
	goto ae
v:
	m.Env.X_Py_Dealloc(m, ck)
	a = m.M
	e = 0
	f = cl
	g = cm
	goto a
af:
	if T <= 1073741823 {
		goto al
	}
	e = aS
	f = 0
	g = aT
	goto a
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = c
	a3 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a3 {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = a3 + 1
am:
	am = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = am
	c3 = m.G1
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	an = m.Env.PyObject_VectorcallMethod(m, c4, b+64, int32(-2147483647), am)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = an
	a4 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a4 {
		goto w
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a5
	if a5 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
w:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	if an != 0 {
		r = an
		goto f
	}
	e = am
	f = 0
	g = 137
	goto a
ah:
	a1 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a1 == 0 {
		goto x
	}
	c0 = m.G17
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	c2 = m.Env.PyErr_GivenExceptionMatches(m, a1, c1)
	a = m.M
	if c2 != 0 {
		goto an
	}
	ak = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ak
	n = ak
	F = ak
	G = 128
	goto b
x:
	al = Fn4680(m, aj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = al
	if al != 0 {
		o = al
		goto aj
	}
	a2 = 0
	n = a2
	F = a2
	G = 128
	goto b
an:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto x
al:
	a6 = T + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = a6
	ao = 0
	a7 = 127
	if a6 != 0 {
		e = ao
		f = ao
		g = a7
		goto a
	}
	ck = k
	cl = ao
	cm = a7
	goto v
ak:
	c5 = m.G24
	z = *(*int32)(unsafe.Add(a, uint32(c5)))
	if z < 1073741824 {
		goto ao
	}
	c6 = m.G24
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = c6
ap:
	c7 = m.G24
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = c7
y:
	c9 = m.G24
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = c9
	da = m.G32
	bb = *(*int32)(unsafe.Add(a, uint32(da)+4))
	bc = *(*int32)(unsafe.Add(a, uint32(bb)+52))
	bd = *(*int32)(unsafe.Add(a, uint32(bb)+56))
	if bd == 0 {
		goto z
	}
	be = *(*int32)(unsafe.Add(a, uint32(bd)+4))
	if be == 0 {
		goto z
	}
	db = m.G32
	dc = m.T0[be].(func(*base.Module, int32, int32) int32)(m, db, h)
	a = m.M
	p = dc
A:
	if p != 0 {
		goto aq
	}
	e = a8
	f = 0
	g = ap
	goto a
ar:
	ba = m.G24
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = ba
	*(*int32)(unsafe.Add(a, uint32(ba))) = z + 2
	if 1073741821 < z {
		goto y
	}
	c8 = m.G24
	*(*int32)(unsafe.Add(a, uint32(c8))) = z + 3
	goto y
ao:
	a9 = m.G24
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = a9
	*(*int32)(unsafe.Add(a, uint32(a9))) = z + 1
	if z != 1073741823 {
		goto ar
	}
	goto ap
z:
	if bc == 0 {
		goto as
	}
	dd = *(*int32)(unsafe.Add(a, uint32(bc)+12))
	if dd != 0 {
		de = m.G32
		df = Fn4678(m, de, h)
		a = m.M
		p = df
		goto A
	}
as:
	dg = m.G32
	dh = Fn4679(m, dg, h)
	a = m.M
	p = dh
	goto A
aq:
	bf = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bf {
		goto B
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bg
	if bg != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
B:
	bh = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bh {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bh + 1
at:
	aq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aq
	di = m.G1
	dj = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	A = m.Env.PyObject_VectorcallMethod(m, dj, b+64, int32(-2147483647), aq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = A
	bi = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bi {
		goto C
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bj
	if bj != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
C:
	if A == 0 {
		e = p
		f = aq
		g = ap
		goto a
	}
	dk = *(*int32)(unsafe.Add(a, uint32(o)+4))
	dl = m.G22
	if dk == dl {
		goto au
	}
	I = o
	B = 0
	bo = b + 68
	bp = -2147483646
av:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = B
	d = Fn4668(m, I, bo, bp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = d
	if B == 0 {
		goto n
	}
	bq = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bq {
		goto n
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = br
	if br != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
n:
	bs = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bs {
		goto D
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bt
	if bt != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
D:
	bu = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bu {
		goto E
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bv
	if bv != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
E:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	bw = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bw {
		goto F
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bx
	if bx != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
F:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	if d != 0 {
		goto aw
	}
	dm = *(*int32)(unsafe.Add(a, uint32(b)+108))
	L = dm
	N = 128
ax:
	aa = 0
	if L == aa {
		e = aa
		f = d
		g = N
		goto a
	}
	ci = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ci {
		e = aa
		f = d
		g = N
		goto a
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = cj
	if cj != 0 {
		e = aa
		f = d
		g = N
		goto a
	}
	ck = L
	cl = d
	cm = N
	goto v
au:
	U = *(*int32)(unsafe.Add(a, uint32(o)+8))
	ar = *(*int32)(unsafe.Add(a, uint32(o)+12))
	bk = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < bk {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = bk + 1
ay:
	bl = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bl {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = bl + 1
az:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = U
	bm = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bm {
		goto G
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bn
	if bn != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
G:
	I = U
	B = ar
	bo = b + 64
	bp = 3
	goto av
aw:
	C = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	dn = *(*int32)(unsafe.Add(a, uint32(C)+92))
	as = dn
aA:
	u = *(*int32)(unsafe.Add(a, uint32(as)))
	if u == 0 {
		goto aB
	}
	do = m.G5
	if u != do {
		goto aC
	}
aB:
	by = *(*int32)(unsafe.Add(a, uint32(as)+4))
	if by != 0 {
		as = by
		goto aA
	}
	at = 0
	V = at
	v = at
	w = at
aD:
	bB = m.G1
	dq = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[66])))
	av = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[70])))
	dr = *(*int32)(unsafe.Add(a, uint32(av)+12))
	J = m.Env.X_PyDict_GetItem_KnownHash(m, dq, av, dr)
	a = m.M
	if J == 0 {
		goto aE
	}
	bC = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bC {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = bC + 1
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = J
	l = J
aG:
	bG = *(*int32)(unsafe.Add(a, uint32(l)+4))
	bH = *(*int32)(unsafe.Add(a, uint32(bG)+52))
	bI = *(*int32)(unsafe.Add(a, uint32(bG)+56))
	if bI == 0 {
		goto H
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)+4))
	if bJ == 0 {
		goto H
	}
	dv = m.T0[bJ].(func(*base.Module, int32, int32) int32)(m, l, d)
	a = m.M
	q = dv
I:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = q
	if q != 0 {
		goto aH
	}
	ay = l
J:
	Fn4641(m, ay)
	a = m.M
	X = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = X
	dz = *(*int32)(unsafe.Add(a, uint32(b)+104))
	Fn4641(m, dz)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = X
	dA = m.G51
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	dC = Fn4813(m, C, dB)
	a = m.M
	if dC != 0 {
		goto aI
	}
	cg = X
	ch = 130
aJ:
	Fn4815(m, C, v, V, w)
	a = m.M
	L = cg
	N = ch
	goto ax
aC:
	bz = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bz {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = bz + 1
aK:
	au = *(*int32)(unsafe.Add(a, uint32(u)+4))
	bA = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < bA {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = bA + 1
aL:
	dp = m.Env.PyException_GetTraceback(m, u)
	a = m.M
	V = u
	v = au
	w = dp
	goto aD
aE:
	bD = m.Env.PyErr_Occurred(m)
	a = m.M
	if bD == 0 {
		goto K
	}
	ds = m.G17
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	du = m.Env.PyErr_GivenExceptionMatches(m, bD, dt)
	a = m.M
	if du != 0 {
		goto aM
	}
	bE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bE
	ay = bE
	goto J
K:
	aw = Fn4680(m, av)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aw
	bF = 0
	if aw == bF {
		ay = bF
		goto J
	}
	l = aw
	goto aG
aM:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto K
H:
	if bH == 0 {
		goto aN
	}
	dw = *(*int32)(unsafe.Add(a, uint32(bH)+12))
	if dw != 0 {
		dx = Fn4678(m, l, d)
		a = m.M
		q = dx
		goto I
	}
aN:
	dy = Fn4679(m, l, d)
	a = m.M
	q = dy
	goto I
aH:
	bK = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bK {
		goto L
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bL
	if bL != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
L:
	bM = *(*int32)(unsafe.Add(a, uint32(C)+92))
	W = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = V
	ax = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ax
	if W == ax {
		goto o
	}
	bN = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < bN {
		goto o
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = bO
	if bO != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
o:
	if v == 0 {
		goto p
	}
	bP = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bP {
		goto p
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bQ
	if bQ != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
p:
	if w == 0 {
		x = q
		y = d
		goto g
	}
	bR = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bR {
		x = q
		y = d
		goto g
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bS
	if bS != 0 {
		x = q
		y = d
		goto g
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	x = q
	y = d
	goto g
aI:
	bT = m.G1
	Fn4675(m, bT+56933, 130, bT+1805)
	a = m.M
	Fn4814(m, C, b+104, b+108, b+100)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(b)+108))
	bU = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bU {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = bU + 1
aO:
	dD = m.G12
	if s == dD {
		goto M
	}
	dE = m.G11
	if s == dE {
		goto M
	}
	dF = m.G5
	if s != dF {
		goto aP
	}
M:
	dG = m.G12
	bW = base.B2i32(s == dG)
aQ:
	if bW == 0 {
		goto aR
	}
	bX = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bX {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bX + 1
aS:
	bY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bY
	dH = m.G1
	dI = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	bZ = m.Env.PyObject_VectorcallMethod(m, dI, b+64, int32(-2147483647), bY)
	a = m.M
	b0 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < b0 {
		goto N
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = b1
	if b1 != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
N:
	if bZ != 0 {
		goto aT
	}
	D = 133
c:
	Z = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
	Fn4816(m, Z, b+84, b+80, b+76)
	a = m.M
	Fn4814(m, Z, b+96, b+92, b+88)
	a = m.M
	ce = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ce {
		goto O
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cf
	if cf != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
O:
	dN = *(*int32)(unsafe.Add(a, uint32(b)+84))
	dO = *(*int32)(unsafe.Add(a, uint32(b)+80))
	dP = *(*int32)(unsafe.Add(a, uint32(b)+76))
	Fn4815(m, Z, dN, dO, dP)
	a = m.M
	dQ = *(*int32)(unsafe.Add(a, uint32(b)+96))
	dR = *(*int32)(unsafe.Add(a, uint32(b)+92))
	dS = *(*int32)(unsafe.Add(a, uint32(b)+88))
	Fn4703(m, Z, dQ, dR, dS)
	a = m.M
	E = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = E
	cg = i
	ch = D
	goto aJ
aP:
	bV = m.Env.PyObject_IsTrue(m, s)
	a = m.M
	if 0 <= bV {
		bW = bV
		goto aQ
	}
	D = 132
	goto c
aR:
	ca = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ca
	dJ = m.G1
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[71])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dK
	Y = 135
	dL = m.G26
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	K = Fn4668(m, dM, b+68, -2147483647)
	a = m.M
	if K == ca {
		D = Y
		goto c
	}
	cb = 0
	Fn4713(m, K, cb, cb, i)
	a = m.M
	cc = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < cc {
		D = Y
		goto c
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = cd
	if cd != 0 {
		D = Y
		goto c
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	D = Y
	goto c
aT:
	b2 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < b2 {
		goto P
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = b3
	if b3 != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
P:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	az = *(*int32)(unsafe.Add(a, uint32(b)+104))
	b4 = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < b4 {
		goto Q
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = b5
	if b5 != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	aA = *(*int32)(unsafe.Add(a, uint32(b)+100))
	b6 = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < b6 {
		goto R
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = b7
	if b7 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
R:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	b8 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < b8 {
		goto S
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = b9
	if b9 != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
S:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	Fn4815(m, C, v, V, w)
	a = m.M
	aB = bZ
	aC = d
	goto W
}
func Fn5265(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aH, ca, b, cb, c, d, cc, cd, aI, i, j, aJ, aK, k, l, aL int32
	var ce, aM, aN, aO, cf, cg, n, aP, o, aQ, ch, aR, aS, ci, cj, ck int32
	var p, aT, cl, q, aU, cm, r, aV, cn, s, aW, co, t, aX, cp, u int32
	var aY, cq, v, aZ, cr, w, a0, cs, x, a1, ct, y, a2, cu, z, a3 int32
	var cv, A, a4, cw, B, a5, cx, C, a6, cy, D, a7, cz, E, a8, cA int32
	var F, a9, cB, G, ba, cC, H, bb, cD, I, bc, cE, J, bd, cF, K int32
	var be, cG, L, bf, cH, N, bg, cI, O, bh, cJ, P, bi, cK, Q, bj int32
	var cL, R, bk, cM, S, bl, cN, T, bm, cO, U, bn, cP, V, bo, cQ int32
	var W, bp, cR, X, bq, e, br, cS, Y, bs, cT, Z, bt, cU, aa, bu int32
	var cV, ab, bv, cW, ac, bw, cX, ad, bx, cY, ae, by, cZ, af, bz, c0 int32
	var ag, bA, c1, ah, bB, c2, ai, bC, c3, aj, bD, c4, ak, bE, c5, al int32
	var bF, c6, am, bG, c7, an, bH, c8, ao, bI, c9, ap, bJ, da, aq, bK int32
	var db, ar, bL, dc, as, bM, dd, at, bN, de, au, bO, df, av, bP, dg int32
	var aw, bQ, dh, ax, bR, di, ay, bS, dj, az, bT, dk, aA, bU, dl, aB int32
	var bV, dm, aC, bW, dn, aD, bX, do, aE, bY, bZ, f, dp, dq, dr, b0 int32
	var aF, g, b1, b2, b3, b4, ds, b5, dt, aG, h, b6, b7, du, b8, b9 int32
	_ = dr
	aH = 0
	ca = m.G0
	b = ca - 320
	m.G0 = b
	base.MemoryFill(m, b+176, aH, int32(136))
	cb = m.G1
	base.MemoryCopy(m, b+32, cb+718016, int32(140))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == aH {
		goto e
	}
	d = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if d < 0 {
		goto a
	}
	if d == 0 {
		goto e
	}
	if l2 != 0 {
		goto f
	}
	cc = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(cc)+87)))
	if cd&4 == 0 {
		goto j
	}
	aI = l1 + l2<<2
	i = 0
k:
	j = i << 2
	aJ = *(*int32)(unsafe.Add(a, uint32(l3+16+j)))
	aK = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if aK == 0 {
		goto l
	}
	k = b + 176
	l = b + 32 | 4
	aL = aK
m:
	ce = *(*int32)(unsafe.Add(a, uint32(aL)))
	if ce == aJ {
		goto n
	}
	aM = 4
	aN = *(*int32)(unsafe.Add(a, uint32(l)))
	if aN != 0 {
		k = k + aM
		l = l + aM
		aL = aN
		goto m
	}
l:
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = 0
	aO = b + 32
	cf = m.G1
	cg = Fn5205(m, aJ, aO, aO, b+316, cf+56344)
	a = m.M
	switch cg + 1 {
	case 0:
		goto a
	default:
	case 2:
		goto o
	}
g:
	aR = i + 1
	if aR != d {
		i = aR
		goto k
	}
p:
	ck = *(*int32)(unsafe.Add(a, uint32(b)+176))
	if ck != 0 {
		goto q
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aT = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aT {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = aT + 1
r:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = p
q:
	cl = *(*int32)(unsafe.Add(a, uint32(b)+180))
	if cl != 0 {
		goto s
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aU = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aU {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = aU + 1
t:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = q
s:
	cm = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if cm != 0 {
		goto u
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aV = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aV {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = aV + 1
v:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = r
u:
	cn = *(*int32)(unsafe.Add(a, uint32(b)+188))
	if cn != 0 {
		goto w
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aW = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aW {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = aW + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = s
w:
	co = *(*int32)(unsafe.Add(a, uint32(b)+192))
	if co != 0 {
		goto y
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aX = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aX {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = aX + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = t
y:
	cp = *(*int32)(unsafe.Add(a, uint32(b)+196))
	if cp != 0 {
		goto A
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)+28))
	aY = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aY {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = aY + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = u
A:
	cq = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if cq != 0 {
		goto C
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)+32))
	aZ = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aZ {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = aZ + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = v
C:
	cr = *(*int32)(unsafe.Add(a, uint32(b)+204))
	if cr != 0 {
		goto E
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)+36))
	a0 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < a0 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = a0 + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = w
E:
	cs = *(*int32)(unsafe.Add(a, uint32(b)+208))
	if cs != 0 {
		goto G
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)+40))
	a1 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < a1 {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = a1 + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = x
G:
	ct = *(*int32)(unsafe.Add(a, uint32(b)+212))
	if ct != 0 {
		goto I
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)+44))
	a2 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < a2 {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = a2 + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = y
I:
	cu = *(*int32)(unsafe.Add(a, uint32(b)+216))
	if cu != 0 {
		goto K
	}
	z = *(*int32)(unsafe.Add(a, uint32(c)+48))
	a3 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < a3 {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = a3 + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = z
K:
	cv = *(*int32)(unsafe.Add(a, uint32(b)+220))
	if cv != 0 {
		goto M
	}
	A = *(*int32)(unsafe.Add(a, uint32(c)+52))
	a4 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < a4 {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = a4 + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = A
M:
	cw = *(*int32)(unsafe.Add(a, uint32(b)+224))
	if cw != 0 {
		goto O
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)+56))
	a5 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < a5 {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = a5 + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = B
O:
	cx = *(*int32)(unsafe.Add(a, uint32(b)+228))
	if cx != 0 {
		goto Q
	}
	C = *(*int32)(unsafe.Add(a, uint32(c)+60))
	a6 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < a6 {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = a6 + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = C
Q:
	cy = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if cy != 0 {
		goto S
	}
	D = *(*int32)(unsafe.Add(a, uint32(c)+64))
	a7 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < a7 {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = a7 + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = D
S:
	cz = *(*int32)(unsafe.Add(a, uint32(b)+236))
	if cz != 0 {
		goto U
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)+68))
	a8 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < a8 {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = a8 + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = E
U:
	cA = *(*int32)(unsafe.Add(a, uint32(b)+240))
	if cA != 0 {
		goto W
	}
	F = *(*int32)(unsafe.Add(a, uint32(c)+72))
	a9 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < a9 {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = a9 + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = F
W:
	cB = *(*int32)(unsafe.Add(a, uint32(b)+244))
	if cB != 0 {
		goto Y
	}
	G = *(*int32)(unsafe.Add(a, uint32(c)+76))
	ba = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ba {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = ba + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = G
Y:
	cC = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if cC != 0 {
		goto aa
	}
	H = *(*int32)(unsafe.Add(a, uint32(c)+80))
	bb = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bb {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = bb + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = H
aa:
	cD = *(*int32)(unsafe.Add(a, uint32(b)+252))
	if cD != 0 {
		goto ac
	}
	I = *(*int32)(unsafe.Add(a, uint32(c)+84))
	bc = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bc {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = bc + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = I
ac:
	cE = *(*int32)(unsafe.Add(a, uint32(b)+256))
	if cE != 0 {
		goto ae
	}
	J = *(*int32)(unsafe.Add(a, uint32(c)+88))
	bd = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bd {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = bd + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = J
ae:
	cF = *(*int32)(unsafe.Add(a, uint32(b)+260))
	if cF != 0 {
		goto ag
	}
	K = *(*int32)(unsafe.Add(a, uint32(c)+92))
	be = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < be {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = be + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = K
ag:
	cG = *(*int32)(unsafe.Add(a, uint32(b)+264))
	if cG != 0 {
		goto ai
	}
	L = *(*int32)(unsafe.Add(a, uint32(c)+96))
	bf = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bf {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = bf + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = L
ai:
	cH = *(*int32)(unsafe.Add(a, uint32(b)+268))
	if cH != 0 {
		goto ak
	}
	N = *(*int32)(unsafe.Add(a, uint32(c)+100))
	bg = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bg {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = bg + 1
al:
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = N
ak:
	cI = *(*int32)(unsafe.Add(a, uint32(b)+272))
	if cI != 0 {
		goto am
	}
	O = *(*int32)(unsafe.Add(a, uint32(c)+104))
	bh = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bh {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = bh + 1
an:
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = O
am:
	cJ = *(*int32)(unsafe.Add(a, uint32(b)+276))
	if cJ != 0 {
		goto ao
	}
	P = *(*int32)(unsafe.Add(a, uint32(c)+108))
	bi = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bi {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = bi + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = P
ao:
	cK = *(*int32)(unsafe.Add(a, uint32(b)+280))
	if cK != 0 {
		goto aq
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c)+112))
	bj = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bj {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = bj + 1
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = Q
aq:
	cL = *(*int32)(unsafe.Add(a, uint32(b)+284))
	if cL != 0 {
		goto as
	}
	R = *(*int32)(unsafe.Add(a, uint32(c)+116))
	bk = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bk {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = bk + 1
at:
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = R
as:
	cM = *(*int32)(unsafe.Add(a, uint32(b)+288))
	if cM != 0 {
		goto au
	}
	S = *(*int32)(unsafe.Add(a, uint32(c)+120))
	bl = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bl {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = bl + 1
av:
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = S
au:
	cN = *(*int32)(unsafe.Add(a, uint32(b)+292))
	if cN != 0 {
		goto aw
	}
	T = *(*int32)(unsafe.Add(a, uint32(c)+124))
	bm = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bm {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = bm + 1
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = T
aw:
	cO = *(*int32)(unsafe.Add(a, uint32(b)+296))
	if cO != 0 {
		goto ay
	}
	U = *(*int32)(unsafe.Add(a, uint32(c)+128))
	bn = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bn {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = bn + 1
az:
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = U
ay:
	cP = *(*int32)(unsafe.Add(a, uint32(b)+300))
	if cP != 0 {
		goto aA
	}
	V = *(*int32)(unsafe.Add(a, uint32(c)+132))
	bo = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bo {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = bo + 1
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = V
aA:
	cQ = *(*int32)(unsafe.Add(a, uint32(b)+304))
	if cQ != 0 {
		goto aC
	}
	W = *(*int32)(unsafe.Add(a, uint32(c)+136))
	bp = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < bp {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = bp + 1
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = W
aC:
	cR = *(*int32)(unsafe.Add(a, uint32(b)+308))
	if cR != 0 {
		goto b
	}
	X = *(*int32)(unsafe.Add(a, uint32(c)+140))
	bq = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bq {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = bq + 1
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = X
b:
	ds = m.G5
	b5 = *(*int32)(unsafe.Add(a, uint32(ds)))
	if 1073741823 < b5 {
		goto aF
	}
	dt = m.G5
	*(*int32)(unsafe.Add(a, uint32(dt))) = b5 + 1
aF:
	aG = 0
aG:
	h = *(*int32)(unsafe.Add(a, uint32(b+176+aG)))
	if h == 0 {
		goto c
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < b6 {
		goto c
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = b7
	if b7 != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
c:
	du = m.G5
	b8 = aG + 4
	if b8 != 136 {
		aG = b8
		goto aG
	}
	b9 = du
aH:
	m.G0 = b + 320
	return b9
h:
	aF = b0
aI:
	g = *(*int32)(unsafe.Add(a, uint32(b+176+aF)))
	if g == 0 {
		goto d
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < b1 {
		goto d
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = b2
	if b2 != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
d:
	b3 = aF + 4
	if b3 != 136 {
		aF = b3
		goto aI
	}
	b4 = m.G1
	Fn5078(m, b4+56303, 1288, b4+1639)
	a = m.M
	b9 = 0
	goto aH
a:
	b0 = 0
	goto h
f:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	bZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bZ
	f = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = f + 56344
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = f + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f + 21106
	dp = m.G13
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	dr = m.Env.PyErr_Format(m, dq, f+104387, b)
	a = m.M
	b0 = bZ
	goto h
e:
	if l2 != 0 {
		goto f
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)+8))
	br = *(*int32)(unsafe.Add(a, uint32(e)))
	if br < 1073741824 {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = e
i:
	Y = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bs = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < bs {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = bs + 1
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = Y
aL:
	cT = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if cT != 0 {
		goto aM
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bt = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < bt {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = bt + 1
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = Z
aM:
	cU = *(*int32)(unsafe.Add(a, uint32(b)+188))
	if cU != 0 {
		goto aO
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c)+20))
	bu = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < bu {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = bu + 1
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = aa
aO:
	cV = *(*int32)(unsafe.Add(a, uint32(b)+192))
	if cV != 0 {
		goto aQ
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c)+24))
	bv = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < bv {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = bv + 1
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = ab
aQ:
	cW = *(*int32)(unsafe.Add(a, uint32(b)+196))
	if cW != 0 {
		goto aS
	}
	ac = *(*int32)(unsafe.Add(a, uint32(c)+28))
	bw = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < bw {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = bw + 1
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = ac
aS:
	cX = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if cX != 0 {
		goto aU
	}
	ad = *(*int32)(unsafe.Add(a, uint32(c)+32))
	bx = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < bx {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = bx + 1
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = ad
aU:
	cY = *(*int32)(unsafe.Add(a, uint32(b)+204))
	if cY != 0 {
		goto aW
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c)+36))
	by = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < by {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = by + 1
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = ae
aW:
	cZ = *(*int32)(unsafe.Add(a, uint32(b)+208))
	if cZ != 0 {
		goto aY
	}
	af = *(*int32)(unsafe.Add(a, uint32(c)+40))
	bz = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < bz {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = bz + 1
aZ:
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = af
aY:
	c0 = *(*int32)(unsafe.Add(a, uint32(b)+212))
	if c0 != 0 {
		goto a0
	}
	ag = *(*int32)(unsafe.Add(a, uint32(c)+44))
	bA = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < bA {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = bA + 1
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = ag
a0:
	c1 = *(*int32)(unsafe.Add(a, uint32(b)+216))
	if c1 != 0 {
		goto a2
	}
	ah = *(*int32)(unsafe.Add(a, uint32(c)+48))
	bB = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < bB {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = bB + 1
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = ah
a2:
	c2 = *(*int32)(unsafe.Add(a, uint32(b)+220))
	if c2 != 0 {
		goto a4
	}
	ai = *(*int32)(unsafe.Add(a, uint32(c)+52))
	bC = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < bC {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = bC + 1
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = ai
a4:
	c3 = *(*int32)(unsafe.Add(a, uint32(b)+224))
	if c3 != 0 {
		goto a6
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c)+56))
	bD = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < bD {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = bD + 1
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = aj
a6:
	c4 = *(*int32)(unsafe.Add(a, uint32(b)+228))
	if c4 != 0 {
		goto a8
	}
	ak = *(*int32)(unsafe.Add(a, uint32(c)+60))
	bE = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < bE {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = bE + 1
a9:
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = ak
a8:
	c5 = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if c5 != 0 {
		goto ba
	}
	al = *(*int32)(unsafe.Add(a, uint32(c)+64))
	bF = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < bF {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = bF + 1
bb:
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = al
ba:
	c6 = *(*int32)(unsafe.Add(a, uint32(b)+236))
	if c6 != 0 {
		goto bc
	}
	am = *(*int32)(unsafe.Add(a, uint32(c)+68))
	bG = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < bG {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = bG + 1
bd:
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = am
bc:
	c7 = *(*int32)(unsafe.Add(a, uint32(b)+240))
	if c7 != 0 {
		goto be
	}
	an = *(*int32)(unsafe.Add(a, uint32(c)+72))
	bH = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < bH {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = bH + 1
bf:
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = an
be:
	c8 = *(*int32)(unsafe.Add(a, uint32(b)+244))
	if c8 != 0 {
		goto bg
	}
	ao = *(*int32)(unsafe.Add(a, uint32(c)+76))
	bI = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < bI {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = bI + 1
bh:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = ao
bg:
	c9 = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if c9 != 0 {
		goto bi
	}
	ap = *(*int32)(unsafe.Add(a, uint32(c)+80))
	bJ = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < bJ {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = bJ + 1
bj:
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = ap
bi:
	da = *(*int32)(unsafe.Add(a, uint32(b)+252))
	if da != 0 {
		goto bk
	}
	aq = *(*int32)(unsafe.Add(a, uint32(c)+84))
	bK = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < bK {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = bK + 1
bl:
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = aq
bk:
	db = *(*int32)(unsafe.Add(a, uint32(b)+256))
	if db != 0 {
		goto bm
	}
	ar = *(*int32)(unsafe.Add(a, uint32(c)+88))
	bL = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < bL {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = bL + 1
bn:
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = ar
bm:
	dc = *(*int32)(unsafe.Add(a, uint32(b)+260))
	if dc != 0 {
		goto bo
	}
	as = *(*int32)(unsafe.Add(a, uint32(c)+92))
	bM = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < bM {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = bM + 1
bp:
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = as
bo:
	dd = *(*int32)(unsafe.Add(a, uint32(b)+264))
	if dd != 0 {
		goto bq
	}
	at = *(*int32)(unsafe.Add(a, uint32(c)+96))
	bN = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < bN {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = bN + 1
br:
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = at
bq:
	de = *(*int32)(unsafe.Add(a, uint32(b)+268))
	if de != 0 {
		goto bs
	}
	au = *(*int32)(unsafe.Add(a, uint32(c)+100))
	bO = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < bO {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = bO + 1
bt:
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = au
bs:
	df = *(*int32)(unsafe.Add(a, uint32(b)+272))
	if df != 0 {
		goto bu
	}
	av = *(*int32)(unsafe.Add(a, uint32(c)+104))
	bP = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < bP {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = bP + 1
bv:
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = av
bu:
	dg = *(*int32)(unsafe.Add(a, uint32(b)+276))
	if dg != 0 {
		goto bw
	}
	aw = *(*int32)(unsafe.Add(a, uint32(c)+108))
	bQ = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < bQ {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = bQ + 1
bx:
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = aw
bw:
	dh = *(*int32)(unsafe.Add(a, uint32(b)+280))
	if dh != 0 {
		goto by
	}
	ax = *(*int32)(unsafe.Add(a, uint32(c)+112))
	bR = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < bR {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = bR + 1
bz:
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = ax
by:
	di = *(*int32)(unsafe.Add(a, uint32(b)+284))
	if di != 0 {
		goto bA
	}
	ay = *(*int32)(unsafe.Add(a, uint32(c)+116))
	bS = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < bS {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = bS + 1
bB:
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = ay
bA:
	dj = *(*int32)(unsafe.Add(a, uint32(b)+288))
	if dj != 0 {
		goto bC
	}
	az = *(*int32)(unsafe.Add(a, uint32(c)+120))
	bT = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < bT {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = bT + 1
bD:
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = az
bC:
	dk = *(*int32)(unsafe.Add(a, uint32(b)+292))
	if dk != 0 {
		goto bE
	}
	aA = *(*int32)(unsafe.Add(a, uint32(c)+124))
	bU = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < bU {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = bU + 1
bF:
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = aA
bE:
	dl = *(*int32)(unsafe.Add(a, uint32(b)+296))
	if dl != 0 {
		goto bG
	}
	aB = *(*int32)(unsafe.Add(a, uint32(c)+128))
	bV = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < bV {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = bV + 1
bH:
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = aB
bG:
	dm = *(*int32)(unsafe.Add(a, uint32(b)+300))
	if dm != 0 {
		goto bI
	}
	aC = *(*int32)(unsafe.Add(a, uint32(c)+132))
	bW = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < bW {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = bW + 1
bJ:
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = aC
bI:
	dn = *(*int32)(unsafe.Add(a, uint32(b)+304))
	if dn != 0 {
		goto bK
	}
	aD = *(*int32)(unsafe.Add(a, uint32(c)+136))
	bX = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < bX {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = bX + 1
bL:
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = aD
bK:
	do = *(*int32)(unsafe.Add(a, uint32(b)+308))
	if do != 0 {
		goto b
	}
	aE = *(*int32)(unsafe.Add(a, uint32(c)+140))
	bY = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < bY {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = bY + 1
bM:
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = aE
	goto b
j:
	aS = 0
	ci = m.G1
	cj = Fn5207(m, l3, b+32, b+176, aS, d, ci+56344, 1)
	a = m.M
	if cj < aS {
		goto a
	}
	goto p
o:
	o = *(*int32)(unsafe.Add(a, uint32(aI+j)))
	aQ = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aQ {
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = aQ + 1
bN:
	ch = *(*int32)(unsafe.Add(a, uint32(b)+316))
	*(*int32)(unsafe.Add(a, uint32(b+176+ch<<2))) = o
	goto g
n:
	n = *(*int32)(unsafe.Add(a, uint32(aI+j)))
	aP = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aP {
		goto bO
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = aP + 1
bO:
	*(*int32)(unsafe.Add(a, uint32(k))) = n
	goto g
aJ:
	*(*int32)(unsafe.Add(a, uint32(e))) = br + 1
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = e
	cS = *(*int32)(unsafe.Add(a, uint32(b)+180))
	if cS != 0 {
		goto aL
	}
	goto i
	goto i
}
func Fn5824(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cJ, b, aH, cK, Z, aI, aq, aJ, ar, aK, cL, cM, as, aL, at, aM int32
	var aa, cN, cO, cP, cQ, cR, aN, au, av, aO, cS, aP, aQ, aw, D, E int32
	var cT, cU, cV, cW, aR, cX, aS, ax, c, cY, aT, cZ, c0, ab, aU, e int32
	var ay, aV, c1, aW, c2, aX, c3, c4, n, aY, aZ, c5, c6, f, a0, az int32
	var a1, a2, a3, aA, c7, c8, a4, c9, a5, da, db, p, a6, a7, a8, a9 int32
	var ba, dc, dd, de, df, q, bb, bc, bd, be, F, bf, dg, dh, di, ac int32
	var bg, bh, bi, dj, dk, aB, d, bj, bk, dl, dm, bl, dn, bm, do, dp int32
	var y, dq, bn, dr, bo, bp, ds, bq, dt, br, du, dv, z, dw, bs, dx int32
	var bt, bu, bv, dy, aC, dz, O, bw, bx, dA, dB, dC, dD, dE, by, bz int32
	var bA, bB, bC, o, dF, bD, dG, bE, dH, dI, k, dJ, bF, bG, dK, A int32
	var bH, dL, dM, P, bI, bJ, bK, bL, bM, bN, bO, dN, Q, ad, r, ae int32
	var aD, bP, bQ, bR, aE, bS, bT, bU, bV, G, dO, dP, aF, aG, bW, bX int32
	var bY, bZ, R, b0, H, b1, l, b2, b3, b4, b5, b6, b7, b8, dQ, dR int32
	var b9, dS, ca, dT, dU, B, dV, dW, cb, cc, dX, cd, dY, ce, dZ, d0 int32
	var C, d1, d2, cf, cg, d3, s, d4, d5, d6, d7, af, ch, ci, d8, t int32
	var u, v, w, cj, ck, cl, cm, cn, co, g, h, i, j, I, J, K int32
	var L, N, cp, ag, ah, ai, aj, ak, cq, cr, S, T, U, V, W, cs int32
	var ct, cu, cv, cw, cx, cy, cz, x, al, cA, cB, am, cC, cD, X, an int32
	var d9, ea, eb, ao, cE, cF, ap, cG, cH, cI, Y int32
	var ec int64
	_, _ = cP, eb
	cJ = m.G0
	b = cJ - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	aH = m.G1
	cK = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[72])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cK
	ec = *(*int64)(unsafe.Add(a, uint32(aH)+uint32(_consts[73])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ec
	if l3 == 0 {
		goto t
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if Z < 0 {
		goto e
	}
	if Z == 0 {
		goto t
	}
	aI = l1 + l2<<2
	switch l2 {
	case 0:
		goto Q
	case 1:
		goto u
	case 2:
		goto R
	default:
	}
S:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	aa = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aa + 66681
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aa + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aa + 21106
	cN = m.G13
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	cP = m.Env.PyErr_Format(m, cO, aa+104387, b)
	a = m.M
f:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ap == 0 {
		goto l
	}
	cG = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < cG {
		goto l
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = cH
	if cH != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
l:
	cI = m.G1
	Fn5516(m, cI+66641, 2474, cI+2659)
	a = m.M
	Y = 0
g:
	m.G0 = b + 80
	return Y
e:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ao == 0 {
		goto f
	}
	cE = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < cE {
		goto f
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = cF
	if cF != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
	goto f
d:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = X
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	an = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = an + 66681
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = an + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = an + 21106
	d9 = m.G13
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	eb = m.Env.PyErr_Format(m, ea, an+104387, b+32)
	a = m.M
	goto e
T:
	X = D + 2
	goto d
U:
	X = D + 3
	goto d
h:
	cX = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[74])))
	ax = *(*int32)(unsafe.Add(a, uint32(b)+76))
	c = *(*int32)(unsafe.Add(a, uint32(b)+72))
	cY = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aT = *(*int32)(unsafe.Add(a, uint32(cY)+72))
	if aT == 0 {
		goto V
	}
	cZ = m.T0[aT].(func(*base.Module, int32, int32) int32)(m, c, aS)
	a = m.M
	ab = cZ
W:
	if ab != 0 {
		goto X
	}
	aU = m.G1
	Fn5516(m, aU+66641, 2484, aU+2659)
	a = m.M
	x = 0
i:
	al = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if al == 0 {
		goto m
	}
	cA = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < cA {
		goto m
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = cB
	if cB != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
m:
	am = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if am == 0 {
		Y = x
		goto g
	}
	cC = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < cC {
		Y = x
		goto g
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = cD
	if cD != 0 {
		Y = x
		goto g
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
	Y = x
	goto g
v:
	aN = (2 - l2) & 3
	if aN == 0 {
		aw = l2
		goto Y
	}
	au = l2
	av = b + 72 + l2<<2
	aO = aN
Z:
	cS = *(*int32)(unsafe.Add(a, uint32(av)))
	if cS == 0 {
		X = au
		goto d
	}
	aP = au + 1
	aQ = aO + -1
	if aQ != 0 {
		au = aP
		av = av + 4
		aO = aQ
		goto Z
	}
	aw = aP
Y:
	if uint32(l2+1) < 3 {
		goto h
	}
	D = aw
	E = b + 72 + aw<<2
aa:
	cT = *(*int32)(unsafe.Add(a, uint32(E)))
	if cT == 0 {
		X = D
		goto d
	}
	cU = *(*int32)(unsafe.Add(a, uint32(E+4)))
	if cU != 0 {
		goto ab
	}
	X = D + 1
	goto d
Q:
	cQ = m.G1
	cR = Fn5653(m, l3, aI, b+56, b+72, l2, Z, cQ+66681)
	a = m.M
	if cR < 0 {
		goto e
	}
	goto v
t:
	if l2 != 2 {
		goto S
	}
	as = *(*int32)(unsafe.Add(a, uint32(l1)))
	aL = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < aL {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = aL + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = as
	at = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aM = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < aM {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = aM + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = at
	goto h
u:
	ar = *(*int32)(unsafe.Add(a, uint32(l1)))
	aK = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < aK {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = aK + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ar
	cL = m.G1
	cM = Fn5653(m, l3, aI, b+56, b+72, l2, Z, cL+66681)
	a = m.M
	if cM < 0 {
		goto e
	}
	if 1 < uint32(l2) {
		goto h
	}
	goto v
R:
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aJ = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < aJ {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = aJ + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aq
	goto u
ab:
	cV = *(*int32)(unsafe.Add(a, uint32(E+8)))
	if cV == 0 {
		goto T
	}
	cW = *(*int32)(unsafe.Add(a, uint32(E+12)))
	if cW == 0 {
		goto U
	}
	aR = D + 4
	if aR != 2 {
		D = aR
		E = E + 16
		goto aa
	}
	goto h
V:
	c0 = m.Env.PyObject_GetAttr(m, c, aS)
	a = m.M
	ab = c0
	goto W
X:
	e = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if e != 0 {
		goto ag
	}
	ay = 0
	Q = ab
	ad = ay
	r = ay
	ae = ay
	aD = 2484
w:
	bP = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bP {
		goto x
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bQ
	if bQ != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
x:
	if r == 0 {
		goto j
	}
	bR = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bR {
		goto j
	}
	aE = bR + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aE
	if aE != 0 {
		bT = aE
		goto ah
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	bS = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bS {
		goto j
	}
	bT = bS
ah:
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bU
	if bU != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
j:
	bV = m.G1
	Fn5516(m, bV+66641, aD, bV+2659)
	a = m.M
	G = 0
	if e != 0 {
		ag = ad
		ah = G
		ai = ae
		aj = G
		ak = G
		goto k
	}
	S = G
	T = ad
	U = G
	V = G
	W = ae
ai:
	if T == 0 {
		goto n
	}
	cs = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < cs {
		goto n
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = ct
	if ct != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
n:
	if V == 0 {
		goto o
	}
	cu = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < cu {
		goto o
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = cv
	if cv != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
o:
	if W == 0 {
		goto p
	}
	cw = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cw {
		goto p
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = cx
	if cx != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
p:
	if U == 0 {
		x = S
		goto i
	}
	cy = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < cy {
		x = S
		goto i
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = cz
	if cz != 0 {
		x = S
		goto i
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	x = S
	goto i
k:
	cq = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cq {
		goto y
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cr
	if cr != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
y:
	S = ak
	T = ag
	U = aj
	V = ah
	W = ai
	goto ai
b:
	cp = m.G1
	Fn5516(m, cp+66641, N, cp+2659)
	a = m.M
	ag = I
	ah = J
	ai = K
	aj = L
	ak = aY
	goto k
a:
	I = g
	J = h
	K = i
	L = 0
	N = j
	goto b
z:
	m.Env.X_Py_Dealloc(m, cl)
	a = m.M
	g = f
	h = cm
	i = cn
	j = co
	goto a
c:
	cj = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cj {
		g = f
		h = u
		i = v
		j = w
		goto a
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ck
	if ck != 0 {
		g = f
		h = u
		i = v
		j = w
		goto a
	}
	cl = t
	cm = u
	cn = v
	co = w
	goto z
aj:
	dO = *(*int32)(unsafe.Add(a, uint32(o)+4))
	dP = m.G22
	if dO == dP {
		goto ak
	}
	R = o
	b0 = b + 60
	H = 0
	b1 = -2147483647
al:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = H
	l = Fn5509(m, R, b0, b1)
	a = m.M
	if H == 0 {
		goto q
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < b2 {
		goto q
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = b3
	if b3 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
q:
	b4 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < b4 {
		goto A
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = b5
	if b5 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
A:
	b6 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < b6 {
		goto B
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = b7
	if b7 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
B:
	b8 = 0
	dQ = m.G5
	if l != 0 {
		goto am
	}
	I = dQ
	J = 0
	K = d
	L = b8
	N = 2496
	goto b
ag:
	aV = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < aV {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = aV + 1
an:
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = ab
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = ax
	c1 = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[75])))
	c2 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aX = *(*int32)(unsafe.Add(a, uint32(c2)+72))
	if aX == 0 {
		goto ao
	}
	c3 = m.T0[aX].(func(*base.Module, int32, int32) int32)(m, c, aW)
	a = m.M
	n = c3
ap:
	aY = 0
	if n == aY {
		goto aq
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aZ {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = aZ + 1
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = e
	c5 = m.G1
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = n
	f = m.Env.PyObject_VectorcallMethod(m, c6, b+56, int32(-2147483646), int32(0))
	a = m.M
	a0 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < a0 {
		goto r
	}
	az = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = az
	if az != 0 {
		a2 = az
		goto as
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	a1 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < a1 {
		goto r
	}
	a2 = a1
as:
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = a3
	if a3 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
r:
	if f != 0 {
		goto at
	}
aq:
	aA = 0
	g = aA
	h = aA
	i = aA
	j = 2485
	goto a
ao:
	c4 = m.Env.PyObject_GetAttr(m, c, aW)
	a = m.M
	n = c4
	goto ap
at:
	c7 = m.G5
	if f == c7 {
		goto au
	}
	c8 = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[77])))
	c9 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a5 = *(*int32)(unsafe.Add(a, uint32(c9)+72))
	if a5 == 0 {
		goto av
	}
	da = m.T0[a5].(func(*base.Module, int32, int32) int32)(m, c, a4)
	a = m.M
	p = da
aw:
	if p != 0 {
		goto ax
	}
	a6 = 0
	g = f
	h = a6
	i = a6
	j = 2487
	goto a
s:
	dF = m.G1
	bD = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[78])))
	dG = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bE = *(*int32)(unsafe.Add(a, uint32(dG)+72))
	if bE == 0 {
		goto ay
	}
	dH = m.T0[bE].(func(*base.Module, int32, int32) int32)(m, c, bD)
	a = m.M
	k = dH
az:
	dJ = m.G5
	bF = 2496
	if k != 0 {
		goto aA
	}
	Q = o
	ad = dJ
	r = 0
	ae = d
	aD = bF
	goto w
C:
	bz = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bz {
		g = f
		h = q
		i = bf
		j = be
		goto a
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bA
	bB = 2488
	bC = 0
	if bA != 0 {
		g = f
		h = q
		i = bC
		j = bB
		goto a
	}
	cl = F
	cm = q
	cn = bC
	co = bB
	goto z
au:
	bi = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bi {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bi + 1
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = e
	dj = m.G1
	dk = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	aB = 0
	d = m.Env.PyObject_VectorcallMethod(m, dk, b+56, int32(-2147483646), aB)
	a = m.M
	bj = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bj {
		goto D
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bk
	if bk != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
D:
	dl = m.G5
	if d != 0 {
		goto aC
	}
	g = dl
	h = aB
	i = 0
	j = 2490
	goto a
av:
	db = m.Env.PyObject_GetAttr(m, c, a4)
	a = m.M
	p = db
	goto aw
ax:
	a7 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)+52))
	a9 = *(*int32)(unsafe.Add(a, uint32(a7)+56))
	if a9 == 0 {
		goto E
	}
	ba = *(*int32)(unsafe.Add(a, uint32(a9)+4))
	if ba == 0 {
		goto E
	}
	dc = m.T0[ba].(func(*base.Module, int32, int32) int32)(m, p, e)
	a = m.M
	q = dc
F:
	if q != 0 {
		goto aD
	}
	bb = 0
	t = p
	u = bb
	v = bb
	w = 2487
	goto c
E:
	if a8 == 0 {
		goto aE
	}
	dd = *(*int32)(unsafe.Add(a, uint32(a8)+12))
	if dd != 0 {
		de = Fn5520(m, p, e)
		a = m.M
		q = de
		goto F
	}
aE:
	df = Fn5521(m, p, e)
	a = m.M
	q = df
	goto F
aD:
	bc = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bc {
		goto G
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bd
	if bd != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
G:
	be = 2488
	F = m.Env.PyDict_New(m)
	a = m.M
	if F == 0 {
		g = f
		h = q
		i = 0
		j = be
		goto a
	}
	bf = 0
	dg = m.G1
	dh = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[80])))
	di = m.Env.PyDict_SetItem(m, F, dh, q)
	a = m.M
	if di < bf {
		goto C
	}
	ac = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if ac == 0 {
		goto C
	}
	bg = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bg {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = bg + 1
aF:
	*(*int32)(unsafe.Add(a, uint32(ac)+20)) = F
	*(*int32)(unsafe.Add(a, uint32(ac)+16)) = f
	bh = 0
	ag = f
	ah = q
	ai = bh
	aj = bh
	ak = ac
	goto k
aC:
	dm = m.G1
	bl = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[75])))
	dn = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bm = *(*int32)(unsafe.Add(a, uint32(dn)+72))
	if bm == 0 {
		goto aG
	}
	do = m.T0[bm].(func(*base.Module, int32, int32) int32)(m, c, bl)
	a = m.M
	y = do
aH:
	dq = m.G5
	if y != 0 {
		goto aI
	}
	g = dq
	h = aB
	i = d
	j = 2493
	goto a
aG:
	dp = m.Env.PyObject_GetAttr(m, c, bl)
	a = m.M
	y = dp
	goto aH
aI:
	bn = 0
	dr = m.Env.PyObject_SetItem(m, y, e, d)
	a = m.M
	if !(bn <= dr) {
		t = y
		u = bn
		v = d
		w = 2493
		goto c
	}
	bo = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bo {
		goto H
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bp
	if bp != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
H:
	ds = m.G1
	bq = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[81])))
	dt = *(*int32)(unsafe.Add(a, uint32(c)+4))
	br = *(*int32)(unsafe.Add(a, uint32(dt)+72))
	if br == 0 {
		goto aJ
	}
	du = m.T0[br].(func(*base.Module, int32, int32) int32)(m, c, bq)
	a = m.M
	z = du
aK:
	dw = m.G5
	if z != 0 {
		goto aL
	}
	g = dw
	h = 0
	i = d
	j = 2494
	goto a
aJ:
	dv = m.Env.PyObject_GetAttr(m, c, bq)
	a = m.M
	z = dv
	goto aK
aL:
	bs = 0
	dx = m.Env.PyObject_SetItem(m, z, d, e)
	a = m.M
	if !(bs <= dx) {
		t = z
		u = bs
		v = d
		w = 2494
		goto c
	}
	bt = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bt {
		goto I
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bu
	if bu != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
I:
	bv = m.G1
	dy = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[82])))
	aC = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[83])))
	dz = *(*int32)(unsafe.Add(a, uint32(aC)+12))
	O = m.Env.X_PyDict_GetItem_KnownHash(m, dy, aC, dz)
	a = m.M
	if O == 0 {
		goto aM
	}
	bw = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bw {
		o = O
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = bw + 1
	o = O
	goto s
aM:
	bx = m.Env.PyErr_Occurred(m)
	a = m.M
	if bx == 0 {
		goto J
	}
	dA = m.G17
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	dC = m.G5
	dD = m.Env.PyErr_GivenExceptionMatches(m, bx, dB)
	a = m.M
	if dD != 0 {
		goto aN
	}
	g = dC
	h = 0
	i = d
	j = 2496
	goto a
J:
	dE = m.G5
	by = Fn5519(m, aC)
	a = m.M
	if by != 0 {
		o = by
		goto s
	}
	g = dE
	h = 0
	i = d
	j = 2496
	goto a
aN:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto J
ay:
	dI = m.Env.PyObject_GetAttr(m, c, bD)
	a = m.M
	k = dI
	goto az
aA:
	bG = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bG {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = bG + 1
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = k
	dK = m.G1
	A = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[84])))
	if A == 0 {
		bO = k
		goto aP
	}
	bH = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bH {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = bH + 1
aQ:
	dL = m.G1
	dM = *(*int32)(unsafe.Add(a, uint32(dL)+uint32(_consts[85])))
	P = m.Env.PyObject_VectorcallMethod(m, dM, b+56, int32(-2147483647), A)
	a = m.M
	bI = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bI {
		goto K
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bJ
	if bJ != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
K:
	bK = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bK {
		goto L
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bL
	if bL != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
L:
	bM = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bM {
		goto M
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bN
	if bN != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
M:
	if P != 0 {
		goto aj
	}
	bO = 0
aP:
	dN = m.G5
	Q = o
	ad = dN
	r = bO
	ae = d
	aD = bF
	goto w
ak:
	aF = *(*int32)(unsafe.Add(a, uint32(o)+8))
	aG = *(*int32)(unsafe.Add(a, uint32(o)+12))
	bW = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < bW {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = bW + 1
aR:
	bX = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < bX {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = bX + 1
aS:
	bY = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bY {
		goto N
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bZ
	if bZ != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
N:
	R = aF
	b0 = b + 56
	H = aG
	b1 = 2
	goto al
am:
	dR = m.G1
	b9 = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[77])))
	dS = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ca = *(*int32)(unsafe.Add(a, uint32(dS)+72))
	if ca == 0 {
		goto aT
	}
	dT = m.T0[ca].(func(*base.Module, int32, int32) int32)(m, c, b9)
	a = m.M
	B = dT
aU:
	dV = m.G5
	if B != 0 {
		goto aV
	}
	I = dV
	J = l
	K = d
	L = b8
	N = 2497
	goto b
aT:
	dU = m.Env.PyObject_GetAttr(m, c, b9)
	a = m.M
	B = dU
	goto aU
aV:
	dW = m.Env.PyObject_SetItem(m, B, e, l)
	a = m.M
	if !(0 <= dW) {
		t = B
		u = l
		v = d
		w = 2497
		goto c
	}
	cb = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cb {
		goto O
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = cc
	if cc != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
O:
	dX = m.G1
	cd = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[86])))
	dY = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ce = *(*int32)(unsafe.Add(a, uint32(dY)+72))
	if ce == 0 {
		goto aW
	}
	dZ = m.T0[ce].(func(*base.Module, int32, int32) int32)(m, c, cd)
	a = m.M
	C = dZ
aX:
	d1 = m.G5
	if C != 0 {
		goto aY
	}
	I = d1
	J = l
	K = d
	L = 0
	N = 2498
	goto b
aW:
	d0 = m.Env.PyObject_GetAttr(m, c, cd)
	a = m.M
	C = d0
	goto aX
aY:
	d2 = m.Env.PyObject_SetItem(m, C, l, d)
	a = m.M
	if !(0 <= d2) {
		t = C
		u = l
		v = d
		w = 2498
		goto c
	}
	cf = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < cf {
		goto P
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = cg
	if cg != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
P:
	d3 = m.G5
	s = m.Env.PyDict_New(m)
	a = m.M
	if s == 0 {
		I = d3
		J = l
		K = d
		L = 0
		N = 2499
		goto b
	}
	d4 = m.G1
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[80])))
	d6 = m.Env.PyDict_SetItem(m, s, d5, l)
	a = m.M
	if !(0 <= d6) {
		t = s
		u = l
		v = d
		w = 2499
		goto c
	}
	d7 = m.G5
	af = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if af == 0 {
		I = d7
		J = l
		K = d
		L = s
		N = 2500
		goto b
	}
	ch = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ch {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ch + 1
aZ:
	*(*int32)(unsafe.Add(a, uint32(af)+16)) = d
	ci = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ci {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = ci + 1
a0:
	*(*int32)(unsafe.Add(a, uint32(af)+20)) = s
	d8 = m.G5
	ag = d8
	ah = l
	ai = d
	aj = s
	ak = af
	goto k
}
func Fn6519(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ac, bP, b, ad, L, ae, bQ, bR, q, bS, af, bT, ag, N, ah, bU int32
	var ai, bV, aj, O, ak, bW, al, bX, am, bY, r, bZ, an, b0, ao, b1 int32
	var D, E, b2, b3, b4, ap, aq, F, ar, as, G, at, au, av, d, H int32
	var P, aw, b5, Q, b6, x, ax, ay, b7, b8, b9, az, c, ca, aA, cb int32
	var R, cc, y, aB, aC, cd, ce, cf, aD, g, cg, ch, S, T, aE, aF int32
	var aG, aH, z, aI, s, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, o, aS int32
	var ci, U, cj, A, aT, aU, ck, cl, cm, aV, h, cn, aW, co, aX, cp int32
	var cq, e, V, aY, aZ, cr, cs, ct, cu, a0, a1, a2, a3, a4, a5, t int32
	var cv, cw, W, X, a6, a7, a8, a9, B, u, ba, bb, Y, bc, bd, be int32
	var bf, bg, bh, Z, bi, f, cx, bj, cy, cz, bk, bl, bm, bn, cA, cB int32
	var cC, cD, v, aa, bo, bp, bq, br, bs, bt, bu, bv, bw, bx, ab, i int32
	var j, k, l, n, by, bz, bA, bB, bC, bD, bE, bF, bG, bH, w, bI int32
	var p, I, bJ, bK, J, bL, bM, K, bN, bO, C int32
	var cE, cF int64
	_ = b4
	ac = 0
	bP = m.G0
	b = bP - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = 0
	ad = m.G1
	cE = *(*int64)(unsafe.Add(a, uint32(ad)+uint32(_consts[87])))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(ad)+uint32(_consts[88])))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cF
	if l3 == ac {
		goto p
	}
	L = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if L <= -1 {
		goto a
	}
	if L == 0 {
		goto p
	}
	if l2 != 0 {
		goto q
	}
	ae = 0
	bQ = m.G1
	bR = Fn6510(m, l3, l1+l2<<2, b+32, b+48, ae, L, bQ+17739)
	a = m.M
	q = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if bR < ae {
		goto O
	}
	if q != 0 {
		N = q
		goto P
	}
	bS = m.G5
	af = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < af {
		goto Q
	}
	bT = m.G5
	*(*int32)(unsafe.Add(a, uint32(bT))) = af + 1
Q:
	ag = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ag
	N = ag
P:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if ah != 0 {
		O = ah
		goto R
	}
	bU = m.G5
	ai = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < ai {
		goto S
	}
	bV = m.G5
	*(*int32)(unsafe.Add(a, uint32(bV))) = ai + 1
S:
	aj = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aj
	O = aj
R:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if ak != 0 {
		d = N
		H = ak
		P = O
		goto r
	}
	bW = m.G5
	al = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < al {
		goto T
	}
	bX = m.G5
	*(*int32)(unsafe.Add(a, uint32(bX))) = al + 1
T:
	am = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = am
	d = N
	H = am
	P = O
r:
	aw = m.G1
	b5 = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[89])))
	Q = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[90])))
	b6 = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	x = m.Env.X_PyDict_GetItem_KnownHash(m, b5, Q, b6)
	a = m.M
	if x == 0 {
		goto U
	}
	ax = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ax {
		c = x
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = ax + 1
	c = x
s:
	ca = m.G5
	if H == ca {
		goto V
	}
	aA = m.G1
	cb = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[89])))
	R = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[91])))
	cc = *(*int32)(unsafe.Add(a, uint32(R)+12))
	y = m.Env.X_PyDict_GetItem_KnownHash(m, cb, R, cc)
	a = m.M
	if y == 0 {
		goto W
	}
	aB = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aB {
		g = y
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = aB + 1
	g = y
t:
	cg = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ch = m.G22
	if cg == ch {
		goto X
	}
	z = g
	aI = -2147483647
	s = 0
	aJ = b + 36
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s
	aK = Fn6392(m, z, aJ, aI)
	a = m.M
	if s == 0 {
		goto e
	}
	aL = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aL {
		goto e
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aM
	if aM != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
e:
	aN = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aN {
		goto u
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aO
	if aO != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
u:
	if aK == 0 {
		goto f
	}
	o = aK
v:
	aS = m.G1
	ci = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[89])))
	U = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[92])))
	cj = *(*int32)(unsafe.Add(a, uint32(U)+12))
	A = m.Env.X_PyDict_GetItem_KnownHash(m, ci, U, cj)
	a = m.M
	if A == 0 {
		goto Z
	}
	aT = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aT {
		h = A
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = aT + 1
	h = A
w:
	cn = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[93])))
	co = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aX = *(*int32)(unsafe.Add(a, uint32(co)+72))
	if aX == 0 {
		goto aa
	}
	cp = m.T0[aX].(func(*base.Module, int32, int32) int32)(m, h, aW)
	a = m.M
	e = cp
ab:
	V = 688
	if e == 0 {
		bs = h
		goto x
	}
	aY = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aY {
		goto y
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aZ
	if aZ != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
y:
	cr = m.G12
	if d == cr {
		goto z
	}
	cs = m.G11
	if d == cs {
		goto z
	}
	ct = m.G5
	if d != ct {
		goto ac
	}
z:
	cu = m.G12
	a2 = base.B2i32(d == cu)
ad:
	if a2 == 0 {
		goto ae
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a3 {
		t = d
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = a3 + 1
	t = d
A:
	cv = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cw = m.G22
	if cv == cw {
		goto af
	}
	B = e
	u = 0
	ba = b + 36
	bb = -2147483646
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u
	Y = Fn6392(m, B, ba, bb)
	a = m.M
	if u == 0 {
		goto g
	}
	bc = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bc {
		goto g
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bd
	if bd != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
g:
	be = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < be {
		goto B
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bf
	if bf != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
B:
	bg = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bg {
		goto C
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bh
	if bh != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
C:
	Z = 0
	if Y == Z {
		bs = Z
		goto x
	}
	bi = 685
	f = m.Env.PyTuple_New(m, int32(3))
	a = m.M
	if f == 0 {
		bt = Z
		bu = bi
		bv = Y
		goto D
	}
	cx = m.G39
	bj = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < bj {
		goto ah
	}
	cy = m.G39
	*(*int32)(unsafe.Add(a, uint32(cy))) = bj + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = Y
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = o
	cz = m.G39
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = cz
	bk = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bl = *(*int32)(unsafe.Add(a, uint32(bk)+52))
	bm = *(*int32)(unsafe.Add(a, uint32(bk)+56))
	if bm == 0 {
		goto E
	}
	bn = *(*int32)(unsafe.Add(a, uint32(bm)+4))
	if bn == 0 {
		goto E
	}
	cA = m.T0[bn].(func(*base.Module, int32, int32) int32)(m, c, f)
	a = m.M
	v = cA
F:
	if v != 0 {
		goto ai
	}
	aa = 0
	i = f
	j = aa
	k = bi
	l = aa
	n = aa
c:
	by = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < by {
		goto G
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bz
	if bz != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
G:
	if n == 0 {
		goto h
	}
	bA = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bA {
		goto h
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bB
	if bB != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
h:
	if l == 0 {
		goto i
	}
	bC = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bC {
		goto i
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bD
	if bD != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
i:
	if j == 0 {
		goto j
	}
	bE = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bE {
		goto j
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bF
	if bF != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
j:
	if i == 0 {
		w = k
		goto b
	}
	bG = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bG {
		w = k
		goto b
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bH
	if bH != 0 {
		w = k
		goto b
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	w = k
b:
	bI = m.G1
	Fn6406(m, bI+17724, w, bI+1553)
	a = m.M
	p = 0
k:
	I = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if I == 0 {
		goto l
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bJ {
		goto l
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bK
	if bK != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
l:
	J = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if J == 0 {
		goto m
	}
	bL = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bL {
		goto m
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bM
	if bM != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
m:
	K = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if K == 0 {
		C = p
		goto d
	}
	bN = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bN {
		C = p
		goto d
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bO
	if bO != 0 {
		C = p
		goto d
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	C = p
d:
	m.G0 = b + 64
	return C
a:
	F = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if F == 0 {
		goto n
	}
	ar = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ar {
		goto n
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = as
	if as != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
n:
	G = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if G == 0 {
		goto o
	}
	at = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < at {
		goto o
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = au
	if au != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
o:
	av = m.G1
	Fn6406(m, av+17724, 669, av+1553)
	a = m.M
	C = 0
	goto d
O:
	if q == 0 {
		goto a
	}
	ap = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ap {
		goto a
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aq
	if aq != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	goto a
q:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	E = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = E + 17739
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = E + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = E + 21106
	b2 = m.G13
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	b4 = m.Env.PyErr_Format(m, b3, E+104387, b)
	a = m.M
	goto a
p:
	if l2 != 0 {
		goto q
	}
	bY = m.G5
	r = *(*int32)(unsafe.Add(a, uint32(bY)))
	if r < 1073741824 {
		goto aj
	}
	bZ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bZ
ak:
	b0 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = b0
H:
	D = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = D
	d = D
	H = D
	P = D
	goto r
al:
	ao = m.G5
	*(*int32)(unsafe.Add(a, uint32(ao))) = r + 2
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ao
	if 1073741821 < r {
		goto H
	}
	b1 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b1))) = r + 3
	goto H
aj:
	an = m.G5
	*(*int32)(unsafe.Add(a, uint32(an))) = r + 1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = an
	if r != 1073741823 {
		goto al
	}
	goto ak
U:
	ay = m.Env.PyErr_Occurred(m)
	a = m.M
	if ay == 0 {
		goto I
	}
	b7 = m.G17
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	b9 = m.Env.PyErr_GivenExceptionMatches(m, ay, b8)
	a = m.M
	if b9 != 0 {
		goto am
	}
	w = 685
	goto b
I:
	az = Fn6409(m, Q)
	a = m.M
	if az != 0 {
		c = az
		goto s
	}
	w = 685
	goto b
am:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto I
J:
	ab = 0
	i = ab
	j = ab
	k = bw
	l = ab
	n = bx
	goto c
f:
	bw = 687
	bx = 0
	goto J
V:
	aP = m.G5
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < aQ {
		o = aP
		goto v
	}
	aR = m.G5
	*(*int32)(unsafe.Add(a, uint32(aR))) = aQ + 1
	o = aR
	goto v
W:
	aC = m.Env.PyErr_Occurred(m)
	a = m.M
	if aC == 0 {
		goto an
	}
	cd = m.G17
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	cf = m.Env.PyErr_GivenExceptionMatches(m, aC, ce)
	a = m.M
	if cf == 0 {
		goto f
	}
	m.Env.PyErr_Clear(m)
	a = m.M
an:
	aD = Fn6409(m, R)
	a = m.M
	if aD == 0 {
		goto f
	}
	g = aD
	goto t
X:
	S = *(*int32)(unsafe.Add(a, uint32(g)+8))
	T = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aE = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < aE {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = aE + 1
ao:
	aF = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < aF {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = aF + 1
ap:
	aG = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aG {
		goto K
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aH
	if aH != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
K:
	z = S
	aI = 2
	s = T
	aJ = b + 32
	goto Y
L:
	bw = 688
	bx = o
	goto J
Z:
	aU = m.Env.PyErr_Occurred(m)
	a = m.M
	if aU == 0 {
		goto aq
	}
	ck = m.G17
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	cm = m.Env.PyErr_GivenExceptionMatches(m, aU, cl)
	a = m.M
	if cm == 0 {
		goto L
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aq:
	aV = Fn6409(m, U)
	a = m.M
	if aV == 0 {
		goto L
	}
	h = aV
	goto w
aa:
	cq = m.Env.PyObject_GetAttr(m, h, aW)
	a = m.M
	e = cq
	goto ab
D:
	i = 0
	j = bt
	k = bu
	l = bv
	n = o
	goto c
x:
	bt = bs
	bu = V
	bv = 0
	goto D
ac:
	a0 = 0
	a1 = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if a0 <= a1 {
		a2 = a1
		goto ad
	}
	i = e
	j = 0
	k = V
	l = a0
	n = o
	goto c
ae:
	a4 = 0
	a5 = m.Env.PyLong_FromLong(m, a4)
	a = m.M
	if a5 != 0 {
		t = a5
		goto A
	}
	i = e
	j = 0
	k = V
	l = a4
	n = o
	goto c
af:
	W = *(*int32)(unsafe.Add(a, uint32(e)+8))
	X = *(*int32)(unsafe.Add(a, uint32(e)+12))
	a6 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < a6 {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = a6 + 1
ar:
	a7 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < a7 {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = a7 + 1
as:
	a8 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a8 {
		goto M
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a9
	if a9 != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
M:
	B = W
	u = X
	ba = b + 32
	bb = 3
	goto ag
E:
	if bl == 0 {
		goto at
	}
	cB = *(*int32)(unsafe.Add(a, uint32(bl)+12))
	if cB != 0 {
		cC = Fn6414(m, c, f)
		a = m.M
		v = cC
		goto F
	}
at:
	cD = Fn6415(m, c, f)
	a = m.M
	v = cD
	goto F
ai:
	bo = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bo {
		goto N
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bp
	if bp != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
N:
	bq = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bq {
		p = v
		goto k
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = br
	if br != 0 {
		p = v
		goto k
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	p = v
	goto k
}
func Fn6639(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cY, b, aM, cZ, R, aN, aq, aO, ar, aP, c0, c1, as, aQ, at, aR int32
	var S, c2, c3, c4, c5, c6, aS, au, av, aT, c7, aU, aV, aw, v, w int32
	var c8, c9, da, db, aW, dc, B, C, dd, ax, p, de, aX, ay, aY, az int32
	var aZ, df, aA, g, h, a0, a1, dg, aB, dh, D, a2, a3, di, dj, dk int32
	var a4, i, dl, a5, dm, a6, dn, do, e, a7, a8, dp, dq, T, U, a9 int32
	var ba, bb, bc, bd, x, E, be, y, bf, bg, bh, bi, bj, bk, V, bl int32
	var bm, bn, bo, bp, bq, F, W, br, bs, f, bt, X, bu, bv, bw, bx int32
	var by, Y, bz, bA, bB, bC, dr, Z, q, k, ds, bD, dt, du, dv, dw int32
	var dx, aC, bE, aD, bF, dy, bG, aE, bH, dz, dA, aF, bI, d, bJ, bK int32
	var dB, aG, dC, G, bL, bM, dD, dE, dF, bN, c, bO, l, dG, dH, bP int32
	var bQ, r, dI, dJ, dK, bR, bS, dL, dM, aH, aI, bT, bU, bV, bW, H int32
	var z, bX, bY, bZ, dN, dO, I, b0, b1, b2, b3, b4, b5, J, b6, b7 int32
	var aa, b8, s, t, u, K, ab, b9, ca, cb, cc, cd, ce, cf, j, aJ int32
	var dP, cg, ch, aK, ci, L, cj, aL, ck, N, cl, O, cm, cn, co, ac int32
	var cp, cq, cr, cs, ct, cu, A, ad, ae, dQ, dR, af, cv, cw, cx, cy int32
	var ag, cz, cA, n, cB, ah, cC, cD, cE, cF, cG, cH, ai, cI, cJ, aj int32
	var cK, cL, ak, cM, cN, cO, o, al, cP, cQ, am, cR, cS, P, an, dS int32
	var dT, dU, ao, cT, cU, ap, cV, cW, cX, Q int32
	var dV int64
	_, _, _ = c4, dR, dU
	cY = m.G0
	b = cY - 112
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	aM = m.G1
	cZ = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cZ
	dV = *(*int64)(unsafe.Add(a, uint32(aM)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dV
	if l3 == 0 {
		goto L
	}
	R = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if R < 0 {
		goto d
	}
	if R == 0 {
		goto L
	}
	aN = l1 + l2<<2
	switch l2 {
	case 0:
		goto ad
	case 1:
		goto M
	case 2:
		goto ae
	default:
	}
af:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	S = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = S + 53662
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = S + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = S + 21106
	c2 = m.G13
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	c4 = m.Env.PyErr_Format(m, c3, S+104387, b)
	a = m.M
e:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if ap == 0 {
		goto k
	}
	cV = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < cV {
		goto k
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = cW
	if cW != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
k:
	cX = m.G1
	Fn6406(m, cX+53595, 2442, cX+1553)
	a = m.M
	Q = 0
f:
	m.G0 = b + 112
	return Q
d:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if ao == 0 {
		goto e
	}
	cT = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < cT {
		goto e
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = cU
	if cU != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
	goto e
c:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	an = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = an + 53662
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = an + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = an + 21106
	dS = m.G13
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	dU = m.Env.PyErr_Format(m, dT, an+104387, b+32)
	a = m.M
	goto d
ag:
	P = v + 2
	goto c
ah:
	P = v + 3
	goto c
g:
	dc = *(*int32)(unsafe.Add(a, uint32(b)+60))
	B = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = B
	C = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	dd = *(*int32)(unsafe.Add(a, uint32(C)+92))
	ax = dd
ai:
	p = *(*int32)(unsafe.Add(a, uint32(ax)))
	if p == 0 {
		goto aj
	}
	de = m.G5
	if p != de {
		goto ak
	}
aj:
	aX = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	if aX != 0 {
		ax = aX
		goto ai
	}
	ay = 0
	aA = ay
	g = ay
	h = ay
al:
	a0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = a0
	a1 = m.G1
	dg = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[89])))
	aB = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[96])))
	dh = *(*int32)(unsafe.Add(a, uint32(aB)+12))
	D = m.Env.X_PyDict_GetItem_KnownHash(m, dg, aB, dh)
	a = m.M
	if D == a0 {
		goto am
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < a2 {
		i = D
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = a2 + 1
	i = D
N:
	dl = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[97])))
	dm = *(*int32)(unsafe.Add(a, uint32(i)+4))
	a6 = *(*int32)(unsafe.Add(a, uint32(dm)+72))
	if a6 == 0 {
		goto an
	}
	dn = m.T0[a6].(func(*base.Module, int32, int32) int32)(m, i, a5)
	a = m.M
	e = dn
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = e
	if e == 0 {
		f = i
		goto a
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < a7 {
		goto O
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = a8
	if a8 != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
O:
	dp = *(*int32)(unsafe.Add(a, uint32(e)+4))
	dq = m.G22
	if dp == dq {
		goto ap
	}
	bd = b + 68
	x = 0
	E = e
	be = -2147483647
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dc
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = x
	y = Fn6392(m, E, bd, be)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = y
	if x == 0 {
		goto l
	}
	bf = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bf {
		goto l
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bg
	if bg != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
l:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	bh = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bh {
		goto P
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bi
	if bi != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
P:
	bj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bj
	if y == bj {
		goto ar
	}
	bk = *(*int32)(unsafe.Add(a, uint32(C)+92))
	V = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = aA
	if V == 0 {
		goto m
	}
	bl = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bl {
		goto m
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = bm
	if bm != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
m:
	if g == 0 {
		goto n
	}
	bn = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bn {
		goto n
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bo
	if bo != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
n:
	if h == 0 {
		o = y
		goto h
	}
	bp = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bp {
		o = y
		goto h
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bq
	if bq != 0 {
		o = y
		goto h
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	o = y
h:
	al = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if al == 0 {
		goto o
	}
	cP = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < cP {
		goto o
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = cQ
	if cQ != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
o:
	am = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if am == 0 {
		Q = o
		goto f
	}
	cR = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < cR {
		Q = o
		goto f
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = cS
	if cS != 0 {
		Q = o
		goto f
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
	Q = o
	goto f
Q:
	aS = (2 - l2) & 3
	if aS == 0 {
		aw = l2
		goto as
	}
	au = l2
	av = b + 56 + l2<<2
	aT = aS
at:
	c7 = *(*int32)(unsafe.Add(a, uint32(av)))
	if c7 == 0 {
		P = au
		goto c
	}
	aU = au + 1
	aV = aT + -1
	if aV != 0 {
		au = aU
		av = av + 4
		aT = aV
		goto at
	}
	aw = aU
as:
	if uint32(l2+1) < 3 {
		goto g
	}
	v = aw
	w = b + 56 + aw<<2
au:
	c8 = *(*int32)(unsafe.Add(a, uint32(w)))
	if c8 == 0 {
		P = v
		goto c
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(w+4)))
	if c9 != 0 {
		goto av
	}
	P = v + 1
	goto c
ad:
	c5 = m.G1
	c6 = Fn6510(m, l3, aN, b+64, b+56, l2, R, c5+53662)
	a = m.M
	if c6 < 0 {
		goto d
	}
	goto Q
L:
	if l2 != 2 {
		goto af
	}
	as = *(*int32)(unsafe.Add(a, uint32(l1)))
	aQ = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < aQ {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = aQ + 1
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = as
	at = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aR = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < aR {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = aR + 1
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = at
	goto g
M:
	ar = *(*int32)(unsafe.Add(a, uint32(l1)))
	aP = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < aP {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = aP + 1
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ar
	c0 = m.G1
	c1 = Fn6510(m, l3, aN, b+64, b+56, l2, R, c0+53662)
	a = m.M
	if c1 < 0 {
		goto d
	}
	if 1 < uint32(l2) {
		goto g
	}
	goto Q
ae:
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aO = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < aO {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = aO + 1
az:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aq
	goto M
av:
	da = *(*int32)(unsafe.Add(a, uint32(w+8)))
	if da == 0 {
		goto ag
	}
	db = *(*int32)(unsafe.Add(a, uint32(w+12)))
	if db == 0 {
		goto ah
	}
	aW = v + 4
	if aW != 2 {
		v = aW
		w = w + 16
		goto au
	}
	goto g
ak:
	aY = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aY {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = aY + 1
aA:
	az = *(*int32)(unsafe.Add(a, uint32(p)+4))
	aZ = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < aZ {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = aZ + 1
aB:
	df = m.Env.PyException_GetTraceback(m, p)
	a = m.M
	aA = p
	g = az
	h = df
	goto al
a:
	bt = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bt
	X = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if X == bt {
		goto p
	}
	bu = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bu {
		goto p
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = bv
	if bv != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
p:
	bw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bw
	if f == bw {
		goto q
	}
	bx = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bx {
		goto q
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = by
	if by != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
q:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if Y == 0 {
		goto r
	}
	bz = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < bz {
		goto r
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = bA
	if bA != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
r:
	bB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bB
	bC = *(*int32)(unsafe.Add(a, uint32(C)+88))
	dr = m.G26
	Z = 2453
	if bC == bB {
		n = Z
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(bC)+4))
	k = *(*int32)(unsafe.Add(a, uint32(dr)))
	if q == k {
		goto s
	}
	ds = *(*int32)(unsafe.Add(a, uint32(k)+4))
	bD = *(*int32)(unsafe.Add(a, uint32(ds)+84))
	if bD&67108864 == 0 {
		goto aC
	}
	dt = Fn6604(m, q, k)
	a = m.M
	aF = dt
R:
	if aF == 0 {
		n = Z
		goto b
	}
s:
	bI = m.G1
	Fn6406(m, bI+53595, 2453, bI+1553)
	a = m.M
	Fn6522(m, C, b+108, b+100, b+104)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+100))
	bJ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bJ {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bJ + 1
aD:
	bK = m.G1
	dB = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[89])))
	aG = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[98])))
	dC = *(*int32)(unsafe.Add(a, uint32(aG)+12))
	G = m.Env.X_PyDict_GetItem_KnownHash(m, dB, aG, dC)
	a = m.M
	if G == 0 {
		goto aE
	}
	bL = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bL {
		c = G
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = bL + 1
	c = G
S:
	bO = 0
	l = m.Env.PyDict_New(m)
	a = m.M
	if l != 0 {
		goto aF
	}
	s = 0
	t = c
	u = bO
t:
	K = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	ab = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ab
	if t == ab {
		goto u
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < b9 {
		goto u
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ca
	if ca != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
u:
	if s == 0 {
		goto v
	}
	cb = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cb {
		goto v
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cc
	if cc != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
v:
	if u == 0 {
		goto w
	}
	cd = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cd {
		goto w
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ce
	if ce != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
w:
	cf = *(*int32)(unsafe.Add(a, uint32(K)+92))
	j = *(*int32)(unsafe.Add(a, uint32(cf)))
	aJ = 0
	*(*int32)(unsafe.Add(a, uint32(cf))) = aJ
	if j == aJ {
		goto aG
	}
	dP = m.G5
	if j != dP {
		goto aH
	}
aG:
	if j == 0 {
		goto x
	}
	cg = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cg {
		goto x
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ch
	if ch != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
x:
	ck = 0
	N = ck
	cl = aJ
	O = ck
aI:
	Fn6522(m, K, b+96, b+92, b+88)
	a = m.M
	cm = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cm {
		goto T
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cn
	if cn != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
T:
	co = *(*int32)(unsafe.Add(a, uint32(K)+92))
	ac = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(co))) = cl
	if ac == 0 {
		goto y
	}
	cp = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cp {
		goto y
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = cq
	if cq != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
y:
	if O == 0 {
		goto z
	}
	cr = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < cr {
		goto z
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = cs
	if cs != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
z:
	if N == 0 {
		goto A
	}
	ct = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ct {
		goto A
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = cu
	if cu != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
A:
	A = *(*int32)(unsafe.Add(a, uint32(b)+88))
	ad = *(*int32)(unsafe.Add(a, uint32(b)+96))
	ae = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if ae == 0 {
		goto U
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(ae)+20))
	if dQ == A {
		goto U
	}
	dR = m.Env.PyException_SetTraceback(m, ae, A)
	a = m.M
U:
	af = *(*int32)(unsafe.Add(a, uint32(K)+88))
	*(*int32)(unsafe.Add(a, uint32(K)+88)) = ae
	if af == 0 {
		goto B
	}
	cv = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < cv {
		goto B
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = cw
	if cw != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
B:
	if ad == 0 {
		goto C
	}
	cx = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cx {
		goto C
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = cy
	if cy != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
C:
	ag = 2455
	if A == 0 {
		n = ag
		goto b
	}
	cz = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cz {
		n = ag
		goto b
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = cA
	if cA != 0 {
		n = ag
		goto b
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	n = ag
b:
	cB = *(*int32)(unsafe.Add(a, uint32(C)+92))
	ah = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = aA
	if ah == 0 {
		goto D
	}
	cC = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cC {
		goto D
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = cD
	if cD != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
D:
	if g == 0 {
		goto E
	}
	cE = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cE {
		goto E
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cF
	if cF != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
E:
	if h == 0 {
		goto F
	}
	cG = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cG {
		goto F
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cH
	if cH != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
F:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if ai == 0 {
		goto G
	}
	cI = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < cI {
		goto G
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = cJ
	if cJ != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
G:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aj == 0 {
		goto H
	}
	cK = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < cK {
		goto H
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = cL
	if cL != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
H:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if ak == 0 {
		goto I
	}
	cM = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < cM {
		goto I
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = cN
	if cN != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
I:
	cO = m.G1
	Fn6406(m, cO+53595, n, cO+1553)
	a = m.M
	o = 0
	goto h
am:
	a3 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a3 == 0 {
		goto V
	}
	di = m.G17
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	dk = m.Env.PyErr_GivenExceptionMatches(m, a3, dj)
	a = m.M
	if dk != 0 {
		goto aJ
	}
	f = 0
	goto a
V:
	a4 = Fn6409(m, aB)
	a = m.M
	if a4 != 0 {
		i = a4
		goto N
	}
	f = 0
	goto a
aJ:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto V
an:
	do = m.Env.PyObject_GetAttr(m, i, a5)
	a = m.M
	e = do
	goto ao
ap:
	T = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = T
	U = *(*int32)(unsafe.Add(a, uint32(e)+8))
	a9 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < a9 {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = a9 + 1
aK:
	ba = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < ba {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = ba + 1
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = U
	bb = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bb {
		goto W
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bc
	if bc != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
W:
	bd = b + 64
	x = T
	E = U
	be = 2
	goto aq
ar:
	F = 0
	W = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if W == F {
		f = F
		goto a
	}
	br = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < br {
		f = F
		goto a
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = bs
	if bs != 0 {
		f = F
		goto a
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
	f = F
	goto a
aC:
	du = *(*int32)(unsafe.Add(a, uint32(q)+4))
	dv = *(*int32)(unsafe.Add(a, uint32(du)+84))
	if -1 < dv {
		goto i
	}
	if -1 < bD {
		goto i
	}
	dw = *(*int32)(unsafe.Add(a, uint32(q)+84))
	if dw&1073741824 == 0 {
		goto i
	}
	dx = int32(*(*uint8)(unsafe.Add(a, uint32(k)+87)))
	if dx&64 == 0 {
		goto i
	}
	aC = *(*int32)(unsafe.Add(a, uint32(q)+172))
	if aC == 0 {
		goto aM
	}
	bE = *(*int32)(unsafe.Add(a, uint32(aC)+8))
	if bE < 1 {
		n = Z
		goto b
	}
	aD = aC + 16
	bF = bE
aN:
	dy = *(*int32)(unsafe.Add(a, uint32(aD)))
	if dy == k {
		goto s
	}
	bG = bF + -1
	if bG == 0 {
		n = Z
		goto b
	}
	aD = aD + 4
	bF = bG
	goto aN
i:
	dA = m.Env.PyErr_GivenExceptionMatches(m, q, k)
	a = m.M
	aF = dA
	goto R
aM:
	aE = q
aO:
	if aE == 0 {
		goto aP
	}
	bH = *(*int32)(unsafe.Add(a, uint32(aE)+128))
	if bH != k {
		aE = bH
		goto aO
	}
	goto s
aP:
	dz = m.G19
	aF = base.B2i32(k == dz)
	goto R
j:
	b8 = 0
	s = b8
	t = b8
	u = aa
	goto t
J:
	aa = 0
	goto j
aE:
	bM = m.Env.PyErr_Occurred(m)
	a = m.M
	if bM == 0 {
		goto aQ
	}
	dD = m.G17
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	dF = m.Env.PyErr_GivenExceptionMatches(m, bM, dE)
	a = m.M
	if dF == 0 {
		goto J
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aQ:
	bN = Fn6409(m, aG)
	a = m.M
	if bN == 0 {
		goto J
	}
	c = bN
	goto S
aF:
	dG = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dH = m.G25
	if dG != dH {
		goto aR
	}
	bP = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bP {
		r = d
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bP + 1
	r = d
X:
	dI = m.G1
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[99])))
	dK = m.Env.PyDict_SetItem(m, l, dJ, r)
	a = m.M
	if 0 <= dK {
		goto aS
	}
	s = l
	t = c
	u = r
	goto t
aR:
	bQ = m.Env.PyObject_Str(m, d)
	a = m.M
	if bQ == 0 {
		s = l
		t = c
		u = bO
		goto t
	}
	r = bQ
	goto X
aS:
	bR = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bR {
		goto Y
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bS
	if bS != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
Y:
	dL = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dM = m.G22
	if dL == dM {
		goto aT
	}
	H = c
	z = 0
	bX = b + 64 | 4
	bY = -2147483645
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l
	bZ = m.G1
	dN = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[100])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dN
	dO = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[101])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = dO
	I = Fn6392(m, H, bX, bY)
	a = m.M
	if z == 0 {
		goto K
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < b0 {
		goto K
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = b1
	if b1 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
K:
	b2 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < b2 {
		goto Z
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = b3
	if b3 != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
Z:
	b4 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < b4 {
		goto aa
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = b5
	if b5 != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
aa:
	if I == 0 {
		goto J
	}
	J = 0
	Fn6447(m, I, J, J)
	a = m.M
	b6 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < b6 {
		aa = J
		goto j
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = b7
	if b7 != 0 {
		aa = J
		goto j
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	aa = J
	goto j
aT:
	aH = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aI = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bT = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < bT {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = bT + 1
aV:
	bU = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < bU {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = bU + 1
aW:
	bV = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bV {
		goto ab
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bW
	if bW != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ab:
	H = aH
	z = aI
	bX = b + 64
	bY = 4
	goto aU
aH:
	aK = *(*int32)(unsafe.Add(a, uint32(j)+4))
	ci = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < ci {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = ci + 1
aX:
	L = *(*int32)(unsafe.Add(a, uint32(j)+20))
	if L != 0 {
		goto aY
	}
	aL = 0
ac:
	N = aL
	cl = j
	O = aK
	goto aI
aY:
	cj = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < cj {
		aL = L
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = cj + 1
	aL = L
	goto ac
}
func Fn6780(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aj, c4, b, f, c5, aI, aJ, a6, c6, c7, z, ak, c8, c9, da, al int32
	var a7, n, O, db, dc, dd, de, a8, df, dg, am, dh, di, dj, a9, ba int32
	var k, bb, bc, aK, dk, dl, bd, be, bf, bg, bh, P, e, A, bi, l int32
	var dm, bj, dn, bk, do, dp, g, Q, bl, dq, dr, bm, bn, an, ds, bo int32
	var G, aL, bp, bq, h, dt, du, br, H, dv, aM, bs, aN, bt, aO, bu int32
	var dw, aP, aQ, bv, bw, bx, dx, dy, dz, aR, by, bz, bA, bB, bC, R int32
	var I, bD, bE, bF, dA, aS, dB, S, bG, bH, dC, dD, dE, bI, B, dF int32
	var bJ, bK, bL, J, K, aT, c, d, bM, dG, bN, dH, dI, dJ, bO, dK int32
	var dL, bP, dM, bQ, bR, bS, bT, C, bU, bV, dN, dO, aU, aV, bW, bX int32
	var dP, ao, ap, T, aW, aX, o, bY, bZ, b0, i, j, dQ, U, b1, b2 int32
	var b3, D, b4, b5, b6, dR, aq, dS, V, b7, b8, dT, dU, dV, dW, dX int32
	var dY, b9, dZ, d0, d1, d2, d3, ca, cb, cc, cd, ce, cf, cg, d4, aY int32
	var d5, W, ch, ci, d6, d7, d8, cj, aZ, p, d9, ck, ea, cl, eb, ec int32
	var q, r, a0, ed, ee, ef, eg, eh, ei, cm, cn, co, ej, ek, L, X int32
	var cp, cq, a1, a2, cr, cs, s, E, ar, as, ct, cu, cv, cw, cx, cy int32
	var cz, cA, cB, cC, at, t, cD, el, cE, cF, Y, Z, cG, cH, cI, cJ int32
	var F, cK, cL, a3, a4, a5, au, av, aw, cM, cN, ax, ay, u, v, w int32
	var x, cO, az, aA, aB, aC, aD, cP, cQ, aa, N, ab, ac, y, ad, aE int32
	var cR, cS, cT, cU, cV, ae, af, aF, aG, ag, cW, cX, cY, cZ, aH, c0 int32
	var c1, c2, c3, ah, ai int32
	var em int64
	_, _, _, _, _ = da, dj, dJ, dY, d3
	aj = 0
	c4 = m.G0
	b = c4 - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aj
	f = m.Env.PyDict_New(m)
	a = m.M
	if f == aj {
		ah = b
		ai = aj
		goto h
	}
	c5 = m.G1
	em = *(*int64)(unsafe.Add(a, uint32(c5)+uint32(_consts[102])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = em
	if l3 == 0 {
		goto D
	}
	aI = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aI < 0 {
		goto c
	}
	if aI == 0 {
		goto D
	}
	switch l2 {
	case 0:
		goto E
	case 1:
		goto af
	default:
	}
ag:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	am = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = am + 51741
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = am + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = am + 104795
	dh = m.G13
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	dj = m.Env.PyErr_Format(m, di, am+104387, b+32)
	a = m.M
c:
	bf = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bf {
		goto F
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bg
	if bg != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
F:
	bh = m.G1
	Fn6689(m, bh+51713, 58, bh+1515)
	a = m.M
	ah = b
	ai = aj
h:
	m.G0 = ah + 112
	return ai
G:
	if ag == 0 {
		goto k
	}
	cW = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cW {
		goto k
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = cX
	if cX != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
k:
	if ae == 0 {
		goto l
	}
	cY = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cY {
		goto l
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = cZ
	if cZ != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
l:
	aH = *(*int32)(unsafe.Add(a, uint32(af)+84))
	if aH == 0 {
		goto m
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < c0 {
		goto m
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = c1
	if c1 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
m:
	c2 = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < c2 {
		ah = af
		ai = aF
		goto h
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = c3
	if c3 != 0 {
		ah = af
		ai = aF
		goto h
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
	ah = af
	ai = aF
	goto h
e:
	aE = *(*int32)(unsafe.Add(a, uint32(N)+104))
	if aE == 0 {
		goto n
	}
	cR = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < cR {
		goto n
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = cS
	if cS != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
n:
	if y == 0 {
		goto o
	}
	cT = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cT {
		goto o
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = cU
	if cU != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
o:
	cV = m.G1
	Fn6689(m, cV+51713, ad, cV+1515)
	a = m.M
	ae = aa
	af = N
	aF = 0
	aG = ab
	ag = ac
	goto G
H:
	cP = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < cP {
		aa = aA
		N = b
		ab = f
		ac = aB
		y = aC
		ad = aD
		goto e
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = cQ
	if cQ != 0 {
		aa = aA
		N = b
		ab = f
		ac = aB
		y = aC
		ad = aD
		goto e
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
	aa = aA
	N = b
	ab = f
	ac = aB
	y = aC
	ad = aD
	goto e
a:
	cO = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if cO == 0 {
		aa = u
		N = b
		ab = f
		ac = v
		y = w
		ad = x
		goto e
	}
	az = cO
	aA = u
	aB = v
	aC = w
	aD = x
	goto H
i:
	u = 0
	v = ay
	w = O
	x = ax
	goto a
I:
	cM = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < cM {
		ax = av
		ay = aw
		goto i
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = cN
	if cN != 0 {
		ax = av
		ay = aw
		goto i
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
	ax = av
	ay = aw
	goto i
f:
	A = *(*int32)(unsafe.Add(a, uint32(e)))
	if P != 0 {
		goto ah
	}
	if 1073741823 < A {
		goto J
	}
	bi = A + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bi
	if bi != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
J:
	l = m.Env.PyDict_New(m)
	a = m.M
	if l != 0 {
		goto ai
	}
	J = 0
	K = 66
g:
	Fn6677(m, J)
	a = m.M
	a3 = l
	a4 = K
	a5 = 0
aj:
	if a3 == 0 {
		ax = a4
		ay = a5
		goto i
	}
	au = a3
	av = a4
	aw = a5
	goto I
ak:
	k = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if k != 0 {
		goto al
	}
	bb = 0
	u = bb
	v = bb
	w = O
	x = 66
	goto a
am:
	if z == 0 {
		goto c
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < a9 {
		goto c
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = ba
	if ba != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	goto c
p:
	O = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = O
	db = m.G1
	dc = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[103])))
	dd = m.Env.PyObject_GetOptionalAttr(m, n, dc, b+88)
	a = m.M
	if dd != 0 {
		goto ak
	}
	de = m.G5
	a8 = *(*int32)(unsafe.Add(a, uint32(de)))
	if 1073741823 < a8 {
		goto an
	}
	df = m.G5
	*(*int32)(unsafe.Add(a, uint32(df))) = a8 + 1
an:
	dg = m.G5
	P = 0
	e = dg
	goto f
D:
	if l2 != 1 {
		goto ag
	}
	al = *(*int32)(unsafe.Add(a, uint32(l1)))
	a7 = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < a7 {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = a7 + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = al
	n = al
	goto p
E:
	c6 = m.G1
	c7 = Fn6765(m, l3, l1+l2<<2, b+88, f, b+84, l2, aI, c6+51741, 1)
	a = m.M
	z = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if c7 < 0 {
		goto am
	}
	if l2 != 0 {
		n = z
		goto p
	}
	if z != 0 {
		n = z
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(b+80))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 1
	ak = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ak + 51741
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ak + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ak + 104795
	c8 = m.G13
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	da = m.Env.PyErr_Format(m, c9, ak+104387, b+64)
	a = m.M
	goto c
af:
	aJ = *(*int32)(unsafe.Add(a, uint32(l1)))
	a6 = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < a6 {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = a6 + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aJ
	goto E
al:
	bc = m.G12
	aK = base.B2i32(k == bc)
	if k == bc {
		P = aK
		e = k
		goto f
	}
	dk = m.G11
	if k == dk {
		P = aK
		e = k
		goto f
	}
	dl = m.G5
	if k == dl {
		P = aK
		e = k
		goto f
	}
	bd = 0
	be = m.Env.PyObject_IsTrue(m, k)
	a = m.M
	if bd <= be {
		P = be
		e = k
		goto f
	}
	au = k
	av = 66
	aw = bd
	goto I
b:
	d = m.Env.PyDict_New(m)
	a = m.M
	if d != 0 {
		goto aq
	}
	u = 0
	v = c
	w = O
	x = 69
	goto a
K:
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
	c = aT
	goto b
ai:
	dm = m.G1
	bj = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[104])))
	dn = *(*int32)(unsafe.Add(a, uint32(n)+4))
	bk = *(*int32)(unsafe.Add(a, uint32(dn)+72))
	if bk == 0 {
		goto ar
	}
	do = m.T0[bk].(func(*base.Module, int32, int32) int32)(m, n, bj)
	a = m.M
	g = do
as:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = g
	Q = 67
	if g != 0 {
		goto at
	}
	J = 0
	K = Q
	goto g
ah:
	if 1073741823 < A {
		c = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = A + 1
	if A == 1073741823 {
		c = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = A
	if A == 0 {
		aT = e
		goto K
	}
	c = e
	goto b
ar:
	dp = m.Env.PyObject_GetAttr(m, n, bj)
	a = m.M
	g = dp
	goto as
at:
	bl = *(*int32)(unsafe.Add(a, uint32(g)+4))
	dq = m.G37
	if bl == dq {
		goto au
	}
	dr = m.G32
	if bl != dr {
		goto av
	}
au:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = g
	bm = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bm {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = bm + 1
aw:
	bn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bn
	G = g
	aL = bn
ax:
	bp = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bp {
		goto L
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bq
	if bq != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
L:
	h = 0
q:
	if aL != 0 {
		goto ay
	}
	dt = *(*int32)(unsafe.Add(a, uint32(G)+4))
	du = m.G37
	br = *(*int32)(unsafe.Add(a, uint32(G)+8))
	H = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if dt != du {
		goto az
	}
	if br <= H {
		goto M
	}
	dv = *(*int32)(unsafe.Add(a, uint32(G)+12))
	aM = *(*int32)(unsafe.Add(a, uint32(dv+H<<2)))
	bs = *(*int32)(unsafe.Add(a, uint32(aM)))
	if bs < 1073741824 {
		aO = aM
		bu = bs
		goto N
	}
	aP = aM
	aQ = H
O:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aQ + 1
	I = aP
aA:
	if h == 0 {
		goto r
	}
	bD = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bD {
		goto r
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bE
	if bE != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
r:
	bF = m.G1
	dA = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[105])))
	aS = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[106])))
	dB = *(*int32)(unsafe.Add(a, uint32(aS)+12))
	S = m.Env.X_PyDict_GetItem_KnownHash(m, dA, aS, dB)
	a = m.M
	if S == 0 {
		goto aB
	}
	bG = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bG {
		B = S
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = bG + 1
	B = S
P:
	dF = m.Env.PyDict_SetItem(m, l, I, B)
	a = m.M
	if dF != 0 {
		bL = B
		goto Q
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bJ {
		h = I
		goto q
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bK
	if bK != 0 {
		h = I
		goto q
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	h = I
	goto q
av:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = -1
	an = m.Env.PyObject_GetIter(m, g)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = an
	if an == 0 {
		J = 0
		K = Q
		goto g
	}
	ds = *(*int32)(unsafe.Add(a, uint32(an)+4))
	bo = *(*int32)(unsafe.Add(a, uint32(ds)+112))
	if bo != 0 {
		G = an
		aL = bo
		goto ax
	}
	J = 0
	K = Q
	goto g
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bL
	J = I
	K = Q
	goto g
s:
	aR = *(*int32)(unsafe.Add(a, uint32(b)+104))
	by = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < by {
		goto R
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = bz
	if bz != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
R:
	bA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bA
	if h == bA {
		goto t
	}
	bB = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bB {
		goto t
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bC
	if bC != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
t:
	R = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < R {
		c = l
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = R + 1
	if R == 1073741823 {
		c = l
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = R
	if R != 0 {
		c = l
		goto b
	}
	aT = l
	goto K
M:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	goto s
ay:
	bv = m.T0[aL].(func(*base.Module, int32) int32)(m, G)
	a = m.M
	if bv != 0 {
		I = bv
		goto aA
	}
	bw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bw
	bx = m.Env.PyErr_Occurred(m)
	a = m.M
	if bx == bw {
		goto s
	}
	dx = m.G27
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	dz = Fn6710(m, bx, dy)
	a = m.M
	if dz != 0 {
		goto aD
	}
	J = h
	K = Q
	goto g
N:
	*(*int32)(unsafe.Add(a, uint32(aO))) = bu + 1
	dw = *(*int32)(unsafe.Add(a, uint32(b)+100))
	aP = aO
	aQ = dw
	goto O
az:
	if br <= H {
		goto M
	}
	aN = *(*int32)(unsafe.Add(a, uint32(G+16+H<<2)))
	bt = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < bt {
		aP = aN
		aQ = H
		goto O
	}
	aO = aN
	bu = bt
	goto N
aD:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto s
Q:
	goto aC
aB:
	bH = m.Env.PyErr_Occurred(m)
	a = m.M
	if bH == 0 {
		goto aE
	}
	dC = m.G17
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	dE = m.Env.PyErr_GivenExceptionMatches(m, bH, dD)
	a = m.M
	if dE == 0 {
		goto aF
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aE:
	bI = Fn6691(m, aS)
	a = m.M
	if bI != 0 {
		B = bI
		goto P
	}
aF:
	bL = 0
	goto Q
aq:
	bM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bM
	dG = m.G5
	if c != dG {
		goto aG
	}
	bN = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = bN + 14935
	dH = m.G4
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	dJ = m.Env.PyErr_Format(m, dI, bN+104551, b)
	a = m.M
	F = bM
d:
	cK = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cK {
		goto S
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cL
	if cL != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
S:
	a3 = F
	a4 = 70
	a5 = c
	goto aj
aG:
	bO = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dK = m.G10
	dL = m.G1
	if bO == dK {
		goto aH
	}
	bP = *(*int32)(unsafe.Add(a, uint32(dL)+uint32(_consts[107])))
	dM = m.G38
	if bO != dM {
		goto aI
	}
aH:
	bQ = m.Env.PyDict_Size(m, c)
	a = m.M
	bR = *(*int32)(unsafe.Add(a, uint32(c)))
	if bR <= 1073741823 {
		goto aJ
	}
	T = c
	aW = 1
	aX = bQ
T:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = T
	if T != 0 {
		o = T
		bY = aW
		bZ = aX
		goto U
	}
	F = 0
	goto d
U:
	b0 = 0
	i = b0
	j = b0
u:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	dQ = Fn6774(m, o, bZ, b+100, b+104, b+108, bY)
	a = m.M
	switch dQ + 1 {
	case 0:
		Y = i
		Z = j
		goto V
	case 1:
		goto aK
	default:
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if i == 0 {
		goto v
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < b1 {
		goto v
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = b2
	if b2 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
v:
	b3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = b3
	D = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if j == b3 {
		goto w
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < b4 {
		goto w
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = b5
	if b5 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
w:
	b6 = m.G1
	dR = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[105])))
	aq = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[108])))
	dS = *(*int32)(unsafe.Add(a, uint32(aq)+12))
	V = m.Env.X_PyDict_GetItem_KnownHash(m, dR, aq, dS)
	a = m.M
	if V == 0 {
		goto aL
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < b7 {
		at = V
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = b7 + 1
	at = V
W:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = at
	t = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = t
	if t == 0 {
		goto x
	}
	cD = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cD {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = cD + 1
aM:
	*(*int32)(unsafe.Add(a, uint32(t)+20)) = at
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	el = m.Env.PyDict_SetItem(m, d, U, t)
	a = m.M
	if el != 0 {
		goto x
	}
	cE = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cE {
		i = U
		j = D
		goto u
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cF
	if cF != 0 {
		i = U
		j = D
		goto u
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	i = U
	j = D
	goto u
X:
	o = C
	bY = bT
	bZ = 0
	goto U
aI:
	if bP == 0 {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = c
	bT = 0
	C = m.Env.PyObject_VectorcallMethod(m, bP, b+88, int32(-2147483647), bT)
	a = m.M
	if C != 0 {
		goto aO
	}
	bU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bU
	F = bU
	goto d
aJ:
	bS = 1
	*(*int32)(unsafe.Add(a, uint32(c))) = bR + bS
	T = c
	aW = bS
	aX = bQ
	goto T
j:
	T = ao
	aW = 0
	aX = ap
	goto T
aN:
	dP = m.Env.PyObject_GetIter(m, c)
	a = m.M
	ao = dP
	ap = 0
	goto j
aO:
	bV = *(*int32)(unsafe.Add(a, uint32(C)+4))
	dN = m.G32
	if bV == dN {
		goto X
	}
	dO = m.G37
	if bV == dO {
		goto X
	}
	aU = m.Env.PyObject_GetIter(m, C)
	a = m.M
	aV = 0
	bW = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bW {
		ao = aU
		ap = aV
		goto j
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bX
	if bX != 0 {
		ao = aU
		ap = aV
		goto j
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	ao = aU
	ap = aV
	goto j
V:
	if Y == 0 {
		goto y
	}
	cG = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cG {
		goto y
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = cH
	if cH != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
y:
	if Z == 0 {
		F = o
		goto d
	}
	cI = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cI {
		F = o
		goto d
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = cJ
	if cJ != 0 {
		F = o
		goto d
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
	F = o
	goto d
x:
	Y = U
	Z = D
	goto V
aK:
	ca = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ca {
		goto Y
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cb
	if cb != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
Y:
	if i == 0 {
		goto z
	}
	cc = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cc {
		goto z
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cd
	if cd != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
z:
	if j == 0 {
		goto A
	}
	ce = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ce {
		goto A
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cf
	if cf != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
A:
	cg = m.G1
	d4 = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[105])))
	aY = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[109])))
	d5 = *(*int32)(unsafe.Add(a, uint32(aY)+12))
	W = m.Env.X_PyDict_GetItem_KnownHash(m, d4, aY, d5)
	a = m.M
	if W == 0 {
		goto aP
	}
	ch = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < ch {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = ch + 1
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = W
	p = W
aR:
	d9 = m.G1
	ck = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[110])))
	ea = *(*int32)(unsafe.Add(a, uint32(n)+4))
	cl = *(*int32)(unsafe.Add(a, uint32(ea)+72))
	if cl == 0 {
		goto aS
	}
	eb = m.T0[cl].(func(*base.Module, int32, int32) int32)(m, n, ck)
	a = m.M
	q = eb
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = q
	if q != 0 {
		goto aU
	}
	aa = d
	N = b
	ab = f
	ac = c
	y = 0
	ad = 72
	goto e
aL:
	b8 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b8 == 0 {
		goto aV
	}
	dT = m.G17
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	dV = m.Env.PyErr_GivenExceptionMatches(m, b8, dU)
	a = m.M
	if dV == 0 {
		goto Z
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aV:
	dW = m.G1
	dX = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[111])))
	dY = m.Env.PyObject_GetOptionalAttr(m, dX, aq, b+88)
	a = m.M
	b9 = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if b9 != 0 {
		at = b9
		goto W
	}
	dZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if dZ != 0 {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aq
	d0 = m.G1
	d1 = m.G14
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	d3 = m.Env.PyErr_Format(m, d2, d0+56908, b+16)
	a = m.M
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	goto x
aP:
	ci = m.Env.PyErr_Occurred(m)
	a = m.M
	if ci == 0 {
		goto aa
	}
	d6 = m.G17
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	d8 = m.Env.PyErr_GivenExceptionMatches(m, ci, d7)
	a = m.M
	if d8 != 0 {
		goto aW
	}
	cj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cj
	u = d
	v = c
	w = cj
	x = 72
	goto a
aa:
	aZ = Fn6691(m, aY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aZ
	if aZ != 0 {
		p = aZ
		goto aR
	}
	u = d
	v = c
	w = 0
	x = 72
	goto a
aW:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aa
aS:
	ec = m.Env.PyObject_GetAttr(m, n, ck)
	a = m.M
	q = ec
	goto aT
aU:
	r = m.Env.PyDict_Copy(m, f)
	a = m.M
	if r == 0 {
		az = q
		aA = d
		aB = c
		aC = 0
		aD = 72
		goto H
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ed = *(*int32)(unsafe.Add(a, uint32(a0)+84))
	ee = m.G38
	if a0 == ee {
		goto ab
	}
	if ed&536870912 != 0 {
		goto ab
	}
	ef = m.G38
	eg = m.Env.PyType_IsSubtype(m, a0, ef)
	a = m.M
	if eg == 0 {
		goto aX
	}
ab:
	eh = Fn6775(m, r, d)
	a = m.M
	cm = eh
aY:
	cn = 0
	co = 72
	if cm < cn {
		u = d
		v = c
		w = r
		x = co
		goto a
	}
	ej = *(*int32)(unsafe.Add(a, uint32(p)+4))
	ek = m.G22
	if ej == ek {
		goto aZ
	}
	s = cn
	E = p
	ar = -2147483647
	as = b + 92
B:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = s
	ct = m.Env.PyObject_VectorcallDict(m, E, as, ar, r)
	a = m.M
	if s == 0 {
		goto C
	}
	cu = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cu {
		goto C
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cv
	if cv != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
C:
	cw = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cw {
		goto ac
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cx
	if cx != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	cy = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cy {
		goto ad
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cz
	if cz != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
ad:
	cA = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < cA {
		goto ae
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = cB
	if cB != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
ae:
	cC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cC
	if ct != 0 {
		ae = d
		af = b
		aF = ct
		aG = f
		ag = c
		goto G
	}
	u = d
	v = c
	w = cC
	x = co
	goto a
aX:
	ei = Fn6776(m, r, d)
	a = m.M
	cm = ei
	goto aY
aZ:
	L = *(*int32)(unsafe.Add(a, uint32(p)+8))
	X = *(*int32)(unsafe.Add(a, uint32(p)+12))
	cp = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cp {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = cp + 1
a0:
	cq = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < cq {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = cq + 1
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = L
	a1 = 2
	a2 = b + 88
	cr = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cr {
		s = X
		E = L
		ar = a1
		as = a2
		goto B
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cs
	if cs != 0 {
		s = X
		E = L
		ar = a1
		as = a2
		goto B
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	s = X
	E = L
	ar = a1
	as = a2
	goto B
}
func Fn6958(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bg, dj, b, dk, aQ, aR, bh, dl, dm, H, ai, dn, do, dp, aj, bi int32
	var k, aS, h, ak, dq, dr, ds, bj, bk, bl, dt, bm, du, dv, dw, bn int32
	var dx, dy, bo, dz, bp, bq, br, bs, I, bt, bu, dA, dB, aT, aU, bv int32
	var bw, dC, al, am, R, aV, aW, q, bx, by, J, f, bz, d, e, bA int32
	var bB, r, s, o, t, dD, aX, bC, bD, bE, an, bF, bG, bH, dE, aY int32
	var dF, S, bI, bJ, dG, dH, dI, bK, aZ, bL, bM, bN, bO, T, dJ, dK int32
	var bP, dL, bQ, a0, c, bR, bS, bT, bU, bV, dM, dN, dO, dP, bW, bX int32
	var bY, dQ, dR, bZ, b0, ao, b1, dS, b2, a1, b3, b4, U, dT, dU, dV int32
	var dW, a2, b5, b6, b7, dX, dY, dZ, V, b8, a3, b9, ap, i, d0, a4 int32
	var P, ca, d1, d2, cb, cc, g, cd, ce, cf, l, cg, ch, ci, d3, d4 int32
	var cj, ck, cl, aq, cm, d5, cn, a5, a6, ar, K, p, L, d6, d7, co int32
	var d8, a7, cp, a8, cq, a9, cr, as, ba, cs, d9, ea, eb, ct, cu, n int32
	var cv, cw, cx, cy, cz, ec, ed, ee, W, ef, eg, cA, cB, eh, ei, j int32
	var bb, ej, ek, cC, at, cD, el, em, en, eo, cE, au, cF, cG, cH, cI int32
	var N, cJ, cK, ep, eq, cL, cM, cN, er, X, Y, Z, aa, cO, cP, cQ int32
	var cR, es, cS, cT, et, eu, ev, bc, bd, be, u, v, w, x, y, z int32
	var av, aw, ax, ay, az, aA, aB, aC, cU, cV, cW, aD, aE, Q, ab, ac int32
	var ad, ae, aF, af, ag, O, aG, cX, cY, aH, cZ, c0, c1, c2, c3, ew int32
	var aI, aJ, aK, bf, aL, aM, aN, aO, c4, A, B, C, D, E, F, G int32
	var c5, c6, c7, c8, c9, da, db, dc, dd, de, df, dg, aP, dh, di, ah int32
	var ex int64
	_, _, _, _, _, _ = dp, ds, dw, dW, dZ, ev
	bg = 0
	dj = m.G0
	b = dj - 160
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bg
	dk = m.G1
	ex = *(*int64)(unsafe.Add(a, uint32(dk)+uint32(_consts[112])))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ex
	if l3 == bg {
		goto G
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aQ < 0 {
		goto b
	}
	if aQ == 0 {
		goto G
	}
	switch l2 {
	case 0:
		goto H
	case 1:
		goto Z
	default:
	}
aa:
	*(*int32)(unsafe.Add(a, uint32(b+96))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 1
	ak = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ak + 12559
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ak + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ak + 104795
	dq = m.G13
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	ds = m.Env.PyErr_Format(m, dr, ak+104387, b+80)
	a = m.M
b:
	cW = m.G1
	Fn6807(m, cW+12530, 195, cW+839)
	a = m.M
	ah = 0
g:
	m.G0 = b + 160
	return ah
c:
	if B == 0 {
		goto o
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < c5 {
		goto o
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = c6
	if c6 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
o:
	if D == 0 {
		goto p
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < c7 {
		goto p
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = c8
	if c8 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
p:
	if E == 0 {
		goto q
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < c9 {
		goto q
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = da
	if da != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
q:
	if F == 0 {
		goto r
	}
	db = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < db {
		goto r
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = dc
	if dc != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
r:
	if G == 0 {
		goto s
	}
	dd = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < dd {
		goto s
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = de
	if de != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
s:
	if A == 0 {
		goto t
	}
	df = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < df {
		goto t
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = dg
	if dg != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
t:
	aP = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if aP == 0 {
		ah = C
		goto g
	}
	dh = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < dh {
		ah = C
		goto g
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = di
	if di != 0 {
		ah = C
		goto g
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
	ah = C
	goto g
I:
	if 1073741823 < bf {
		A = aI
		B = aJ
		C = aK
		D = aL
		E = aM
		F = aN
		G = aO
		goto c
	}
	c4 = bf + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = c4
	if c4 != 0 {
		A = aI
		B = aJ
		C = aK
		D = aL
		E = aM
		F = aN
		G = aO
		goto c
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	A = aI
	B = aJ
	C = aK
	D = aL
	E = aM
	F = aN
	G = aO
	goto c
h:
	aG = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if aG == 0 {
		goto u
	}
	cX = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < cX {
		goto u
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = cY
	if cY != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
u:
	aH = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if aH == 0 {
		goto v
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < cZ {
		goto v
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = c0
	if c0 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
v:
	if O == 0 {
		goto w
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < c1 {
		goto w
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = c2
	if c2 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
w:
	c3 = m.G1
	Fn6807(m, c3+12530, aF, c3+839)
	a = m.M
	if h != 0 {
		goto ab
	}
	A = ab
	B = ac
	C = 0
	D = ad
	E = ae
	F = af
	G = ag
	goto c
i:
	Q = 0
	ab = Q
	ac = aD
	ad = Q
	ae = Q
	aF = aE
	af = Q
	ag = Q
	O = Q
	goto h
ac:
	bl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bl
	dt = m.G5
	if k != dt {
		goto ad
	}
	bm = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = bm + 14935
	du = m.G4
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	dw = m.Env.PyErr_Format(m, dv, bm+104551, b)
	a = m.M
	aD = bl
	aE = 197
	goto i
ae:
	if H == 0 {
		goto b
	}
	bj = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bj {
		goto b
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bk
	if bk != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	goto b
x:
	aS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aS
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aS
	h = m.Env.PyDict_New(m)
	a = m.M
	if h != 0 {
		goto ac
	}
	aD = aS
	aE = 196
	goto i
G:
	if l2 != 1 {
		goto aa
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l1)))
	bi = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < bi {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = bi + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aj
	k = aj
	goto x
H:
	dl = m.G1
	dm = Fn6927(m, l3, l1+l2<<2, b+152, b+136, l2, aQ, dl+12559)
	a = m.M
	H = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if dm < 0 {
		goto ae
	}
	if l2 != 0 {
		k = H
		goto x
	}
	if H != 0 {
		k = H
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(b+128))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 1
	ai = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ai + 12559
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ai + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ai + 104795
	dn = m.G13
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	dp = m.Env.PyErr_Format(m, do, ai+104387, b+112)
	a = m.M
	goto b
Z:
	aR = *(*int32)(unsafe.Add(a, uint32(l1)))
	bh = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < bh {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = bh + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aR
	goto H
ad:
	bn = *(*int32)(unsafe.Add(a, uint32(k)+4))
	dx = m.G10
	dy = m.G1
	if bn == dx {
		goto ah
	}
	bo = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[113])))
	dz = m.G38
	if bn != dz {
		goto ai
	}
ah:
	bp = m.Env.PyDict_Size(m, k)
	a = m.M
	bq = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bq {
		R = k
		aV = bp
		aW = 1
		goto J
	}
	br = 1
	*(*int32)(unsafe.Add(a, uint32(k))) = bq + br
	R = k
	aV = bp
	aW = br
J:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = R
	if R != 0 {
		q = R
		bx = aV
		by = aW
		goto K
	}
	aD = 0
	aE = 197
	goto i
K:
	J = 0
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = J
	f = J
	bz = J
	d = J
	e = J
	bA = J
	bB = J
aj:
	r = bB
	s = bA
	o = bz
ak:
	t = 0
	dD = Fn6959(m, q, bx, b+148, b+144, b+140, by)
	a = m.M
	switch dD + 1 {
	case 0:
		av = f
		aw = r
		ax = s
		ay = o
		az = 197
		aA = e
		aB = d
		aC = t
		goto al
	case 1:
		goto am
	default:
	}
	aX = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if r == 0 {
		goto y
	}
	bC = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bC {
		goto y
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bD
	if bD != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
y:
	bE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bE
	an = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if s == bE {
		goto z
	}
	bF = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bF {
		goto z
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bG
	if bG != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
z:
	bH = m.G1
	dE = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[114])))
	aY = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[115])))
	dF = *(*int32)(unsafe.Add(a, uint32(aY)+12))
	S = m.Env.X_PyDict_GetItem_KnownHash(m, dE, aY, dF)
	a = m.M
	if S == 0 {
		goto an
	}
	bI = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bI {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = bI + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = S
	T = S
ap:
	dJ = m.Env.PyObject_GetOptionalAttr(m, an, T, b+152)
	a = m.M
	if dJ != 0 {
		goto aq
	}
	dK = m.G5
	bP = *(*int32)(unsafe.Add(a, uint32(dK)))
	if 1073741823 < bP {
		goto ar
	}
	dL = m.G5
	*(*int32)(unsafe.Add(a, uint32(dL))) = bP + 1
ar:
	bQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bQ
	c = bQ
as:
	bR = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bR {
		goto L
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = bS
	if bS != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
L:
	bT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bT
	if o == bT {
		goto A
	}
	bU = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bU {
		goto A
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bV
	if bV != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
A:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = 0
	dM = m.G12
	if c == dM {
		goto M
	}
	dN = m.G11
	if c == dN {
		goto M
	}
	dO = m.G5
	if c != dO {
		goto at
	}
M:
	dP = m.G12
	bX = base.B2i32(c == dP)
au:
	if bX == 0 {
		r = aX
		s = an
		o = c
		goto ak
	}
	bY = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dQ = m.G32
	if bY == dQ {
		goto av
	}
	dR = m.G37
	if bY != dR {
		goto aw
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bZ != 2 {
		U = bZ
		goto N
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ao = *(*int32)(unsafe.Add(a, uint32(b0)))
	b1 = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < b1 {
		b2 = b0
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = b1 + 1
	dS = *(*int32)(unsafe.Add(a, uint32(c)+12))
	b2 = dS
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = ao
	a1 = *(*int32)(unsafe.Add(a, uint32(b2)+4))
	b3 = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < b3 {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = b3 + 1
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = a1
	g = ao
d:
	if e == 0 {
		goto B
	}
	cd = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cd {
		goto B
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ce
	if ce != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
B:
	cf = 0
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = cf
	l = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if d == cf {
		goto C
	}
	cg = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cg {
		goto C
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ch
	if ch != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
C:
	ci = *(*int32)(unsafe.Add(a, uint32(g)+4))
	d3 = m.G37
	if ci == d3 {
		goto az
	}
	d4 = m.G32
	if ci != d4 {
		goto aA
	}
az:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = g
	cj = 0
	ck = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ck {
		a5 = g
		a6 = cj
		ar = cj
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = ck + 1
	cl = 0
	a5 = g
	a6 = cl
	ar = cl
O:
	K = f
	p = a5
	L = a6
aB:
	if ar != 0 {
		goto aC
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	d7 = m.G37
	co = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if d6 != d7 {
		goto aD
	}
	if co <= L {
		goto j
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(p)+12))
	a7 = *(*int32)(unsafe.Add(a, uint32(d8+L<<2)))
	cp = *(*int32)(unsafe.Add(a, uint32(a7)))
	if cp < 1073741824 {
		a9 = a7
		cr = cp
		goto P
	}
	as = a7
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = as
	n = as
	cv = L + 1
aE:
	if K == 0 {
		goto D
	}
	cw = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < cw {
		goto D
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = cx
	if cx != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
D:
	cy = 0
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = cy
	cz = m.Env.PyDict_Contains(m, h, n)
	a = m.M
	if cy <= cz {
		goto aF
	}
	Y = n
	Z = 202
	aa = 0
k:
	u = Y
	v = c
	w = Z
	x = g
	y = l
	z = aa
a:
	av = u
	aw = aX
	ax = an
	ay = v
	az = w
	aA = x
	aB = y
	aC = z
al:
	cU = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cU {
		ab = av
		ac = aw
		ad = ax
		ae = ay
		aF = az
		af = aA
		ag = aB
		O = aC
		goto h
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cV
	if cV != 0 {
		ab = av
		ac = aw
		ad = ax
		ae = ay
		aF = az
		af = aA
		ag = aB
		O = aC
		goto h
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	ab = av
	ac = aw
	ad = ax
	ae = ay
	aF = az
	af = aA
	ag = aB
	O = aC
	goto h
R:
	q = I
	bx = 0
	by = bs
	goto K
ai:
	if bo == 0 {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = k
	bs = 0
	I = m.Env.PyObject_VectorcallMethod(m, bo, b+152, int32(-2147483647), bs)
	a = m.M
	if I != 0 {
		goto aH
	}
	bt = 0
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bt
	aD = bt
	aE = 197
	goto i
l:
	R = al
	aV = am
	aW = 0
	goto J
aG:
	dC = m.Env.PyObject_GetIter(m, k)
	a = m.M
	al = dC
	am = 0
	goto l
aH:
	bu = *(*int32)(unsafe.Add(a, uint32(I)+4))
	dA = m.G32
	if bu == dA {
		goto R
	}
	dB = m.G37
	if bu == dB {
		goto R
	}
	aT = m.Env.PyObject_GetIter(m, I)
	a = m.M
	aU = 0
	bv = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bv {
		al = aT
		am = aU
		goto l
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bw
	if bw != 0 {
		al = aT
		am = aU
		goto l
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	al = aT
	am = aU
	goto l
E:
	u = f
	v = o
	w = 198
	x = e
	y = d
	z = be
	goto a
F:
	u = f
	v = c
	w = bc
	x = e
	y = d
	z = bd
	goto a
S:
	cP = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cP {
		goto T
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cQ
	if cQ != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
T:
	cR = 0
	es = Fn6961(m)
	a = m.M
	if es != 0 {
		bc = ap
		bd = cR
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cO
	cS = m.G1
	if P != 0 {
		goto aI
	}
	cT = 21106
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cS + cT
	et = m.G26
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	ev = m.Env.PyErr_Format(m, eu, cS+41674, b+64)
	a = m.M
	u = f
	v = c
	w = ap
	x = e
	y = d
	z = cR
	goto a
aK:
	Y = n
	Z = X
	aa = 0
	goto k
am:
	bL = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bL {
		goto U
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bM
	if bM != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
U:
	bN = *(*int32)(unsafe.Add(a, uint32(h)))
	if bN <= 1073741823 {
		goto aL
	}
	A = f
	B = r
	C = h
	D = s
	E = o
	F = e
	G = d
	goto c
an:
	bJ = m.Env.PyErr_Occurred(m)
	a = m.M
	if bJ == 0 {
		goto V
	}
	dG = m.G17
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	dI = m.Env.PyErr_GivenExceptionMatches(m, bJ, dH)
	a = m.M
	if dI != 0 {
		goto aM
	}
	bK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bK
	be = bK
	goto E
V:
	aZ = Fn6810(m, aY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aZ
	if aZ != 0 {
		T = aZ
		goto ap
	}
	be = t
	goto E
aM:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto V
aL:
	bO = bN + 1
	*(*int32)(unsafe.Add(a, uint32(h))) = bO
	aI = f
	aJ = r
	aK = h
	bf = bO
	aL = s
	aM = o
	aN = e
	aO = d
	goto I
aq:
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+152))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = a0
	if a0 == 0 {
		be = t
		goto E
	}
	c = a0
	goto as
at:
	bW = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if 0 <= bW {
		bX = bW
		goto au
	}
	u = f
	v = c
	w = 199
	x = e
	y = d
	z = 0
	goto a
aw:
	ap = 200
	i = m.Env.PyObject_GetIter(m, c)
	a = m.M
	if i == 0 {
		bc = ap
		bd = t
		goto F
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	a4 = *(*int32)(unsafe.Add(a, uint32(d0)+112))
	P = m.T0[a4].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = P
	if P != 0 {
		goto aN
	}
	cO = 0
	goto S
aO:
	V = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = V
	b8 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < b8 {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = b8 + 1
aP:
	a3 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = a3
	b9 = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < b9 {
		g = V
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(a3))) = b9 + 1
	g = V
	goto d
N:
	if U < 3 {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 2
	dT = m.G1
	dU = m.G26
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	dW = m.Env.PyErr_Format(m, dV, dT+104471, b+32)
	a = m.M
	u = f
	v = c
	w = 200
	x = e
	y = d
	z = t
	goto a
av:
	b4 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if b4 == 2 {
		goto aO
	}
	U = b4
	goto N
aQ:
	a2 = 0
	b5 = 200
	if U < a2 {
		bc = b5
		bd = a2
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = U
	b6 = m.G1
	if U == 1 {
		goto aR
	}
	b7 = 21106
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = b6 + b7
	dX = m.G26
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	dZ = m.Env.PyErr_Format(m, dY, b6+41674, b+48)
	a = m.M
	u = f
	v = c
	w = b5
	x = e
	y = d
	z = a2
	goto a
aR:
	b7 = 104795
	goto aS
aN:
	ca = m.T0[a4].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = ca
	if ca == 0 {
		cO = 1
		goto S
	}
	d1 = m.T0[a4].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	d2 = Fn6960(m, d1)
	a = m.M
	if !(0 <= d2) {
		u = f
		v = c
		w = ap
		x = e
		y = d
		z = i
		goto a
	}
	cb = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cb {
		g = P
		goto d
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cc
	if cc != 0 {
		g = P
		goto d
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	g = P
	goto d
aA:
	aq = m.Env.PyObject_GetIter(m, g)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aq
	cm = 201
	if aq == 0 {
		Y = f
		Z = cm
		aa = t
		goto k
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	cn = *(*int32)(unsafe.Add(a, uint32(d5)+112))
	if cn == 0 {
		Y = f
		Z = cm
		aa = t
		goto k
	}
	a5 = aq
	a6 = -1
	ar = cn
	goto O
j:
	ct = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ct {
		goto W
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cu
	if cu != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
W:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	f = K
	bz = c
	d = l
	e = g
	bA = an
	bB = aX
	goto aj
aC:
	ba = m.T0[ar].(func(*base.Module, int32) int32)(m, p)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = ba
	if ba != 0 {
		n = ba
		cv = L
		goto aE
	}
	cs = m.Env.PyErr_Occurred(m)
	a = m.M
	if cs == 0 {
		goto j
	}
	d9 = m.G27
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	eb = Fn6831(m, cs, ea)
	a = m.M
	if eb != 0 {
		goto aT
	}
	Y = K
	Z = 201
	aa = t
	goto k
P:
	*(*int32)(unsafe.Add(a, uint32(a9))) = cr + 1
	as = a9
	goto Q
aD:
	if co <= L {
		goto j
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(p+L<<2+16)))
	cq = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < cq {
		as = a8
		goto Q
	}
	a9 = a8
	cr = cq
	goto P
aT:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto j
aF:
	if cz != 1 {
		goto aU
	}
	ec = m.Env.PyDict_GetItemRef(m, h, n, b+152)
	a = m.M
	if ec != 0 {
		goto e
	}
	ed = *(*int32)(unsafe.Add(a, uint32(n)+4))
	ee = int32(*(*uint8)(unsafe.Add(a, uint32(ed)+87)))
	if ee&4 == 0 {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = n
	W = m.Env.PyTuple_Pack(m, int32(1), b+16)
	a = m.M
	if W == 0 {
		goto e
	}
	ef = m.G51
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	m.Env.PyErr_SetObject(m, eg, W)
	a = m.M
	cA = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cA {
		goto e
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = cB
	if cB != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
e:
	j = *(*int32)(unsafe.Add(a, uint32(b)+152))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = j
	bb = 203
	if j == 0 {
		X = bb
		goto f
	}
	ej = *(*int32)(unsafe.Add(a, uint32(j)+4))
	ek = m.G37
	if ej != ek {
		goto aW
	}
	cC = *(*int32)(unsafe.Add(a, uint32(j)+16))
	at = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if cC <= at {
		goto X
	}
	if at <= cC>>1 {
		goto X
	}
	cD = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cD {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = cD + 1
aX:
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = at + 1
	el = *(*int32)(unsafe.Add(a, uint32(j)+12))
	*(*int32)(unsafe.Add(a, uint32(el+at<<2))) = l
m:
	cH = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cH {
		goto n
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cI
	if cI == 0 {
		cN = j
		goto Y
	}
n:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = 0
	er = *(*int32)(unsafe.Add(a, uint32(b)+140))
	K = n
	p = er
	L = cv
	goto aB
f:
	goto aK
Y:
	m.Env.X_Py_Dealloc(m, cN)
	a = m.M
	goto n
aU:
	N = m.Env.PyList_New(m, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = N
	cJ = 205
	if N == 0 {
		X = cJ
		goto f
	}
	cK = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cK {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = cK + 1
aY:
	ep = *(*int32)(unsafe.Add(a, uint32(N)+12))
	*(*int32)(unsafe.Add(a, uint32(ep))) = l
	eq = m.Env.PyDict_SetItem(m, h, n, N)
	a = m.M
	if eq < 0 {
		X = cJ
		goto f
	}
	cL = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < cL {
		goto n
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = cM
	if cM != 0 {
		goto n
	}
	cN = N
	goto Y
aV:
	eh = m.G51
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	m.Env.PyErr_SetObject(m, ei, n)
	a = m.M
	goto e
aW:
	en = m.G1
	eo = *(*int32)(unsafe.Add(a, uint32(en)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = j
	cE = 0
	au = m.Env.PyObject_VectorcallMethod(m, eo, b+152, int32(-2147483646), cE)
	a = m.M
	if au == cE {
		X = bb
		goto f
	}
	cF = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < cF {
		goto m
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = cG
	if cG != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
	goto m
X:
	em = m.Env.PyList_Append(m, j, l)
	a = m.M
	if 0 <= em {
		goto m
	}
	X = bb
	goto f
aI:
	cT = 104795
	goto aJ
ab:
	ew = *(*int32)(unsafe.Add(a, uint32(h)))
	aI = ab
	aJ = ac
	aK = 0
	bf = ew
	aL = ad
	aM = ae
	aN = af
	aO = ag
	goto I
}
func Fn7322(m *base.Module) int32 {
	a := m.M
	var aE, b, O, c, k, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP int32
	var P, q, aQ, aR, aS, aT, aU, aV, aW, Q, p, aX, aY, aZ, J, K int32
	var a0, a1, a2, a3, R, r, a4, a5, a6, a7, a8, a9, ba, S, n, bb int32
	var bc, bd, be, bf, bg, bh, bi, bj, bk, T, E, bl, bm, bn, bo, bp int32
	var U, v, bq, br, bs, bt, bu, bv, V, s, bw, bx, by, bz, bA, bB int32
	var bC, W, F, bD, bE, bF, bG, bH, X, w, bI, bJ, bK, bL, bM, bN int32
	var Y, f, bO, bP, bQ, bR, bS, bT, bU, bV, bW, bX, bY, bZ, b0, b1 int32
	var Z, e, b2, b3, b4, b5, b6, b7, b8, b9, ca, cb, cc, cd, ce, cf int32
	var cg, aa, h, ch, ci, cj, ck, cl, cm, cn, co, cp, cq, cr, cs, ct int32
	var ab, g, cu, cv, cw, cx, cy, cz, cA, cB, cC, cD, cE, cF, cG, cH int32
	var ac, d, cI, cJ, cK, cL, cM, cN, cO, cP, cQ, cR, cS, cT, ad, cU int32
	var cV, cW, cX, ae, x, cY, cZ, c0, c1, c2, c3, af, t, c4, c5, c6 int32
	var c7, c8, c9, da, ag, y, db, dc, dd, de, df, dg, ah, u, dh, di int32
	var dj, dk, dl, dm, dn, ai, z, do, dp, dq, dr, ds, dt, aj, G, du int32
	var dv, dw, dx, dy, ak, A, dz, dA, dB, dC, dD, dE, al, i, dF, dG int32
	var dH, dI, dJ, am, dK, an, ao, dL, dM, dN, dO, ap, B, dP, dQ, dR int32
	var dS, dT, dU, aq, j, dV, dW, dX, dY, dZ, d0, d1, d2, d3, d4, ar int32
	var C, d5, d6, d7, d8, d9, ea, as, D, eb, ec, ed, ee, ef, eg, at int32
	var l, eh, ei, ej, ek, el, au, av, em, en, eo, ep, aw, o, eq, er int32
	var es, et, eu, ev, ew, ex, ey, ez, ax, H, eA, eB, eC, eD, eE, ay int32
	var az, aA, L, aB, N, aC, aD, I int32
	var eF, eG int64
	aE = m.G0
	b = aE - 192
	m.G0 = b
	O = -1
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		I = O
		goto b
	}
	k = m.G1
	aF = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aF
	aG = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[118])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aG
	aH = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[119])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aH
	aI = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aI
	aJ = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aJ
	aK = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aK
	aL = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = aL
	aM = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[124])))
	aN = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[125])))
	aO = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[126])))
	aP = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[127])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aP
	P = Fn7347(m, b+124, b+128, aM, aN, aO, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[128]))) = P
	if P == 0 {
		goto a
	}
	q = m.G1
	aQ = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aQ
	aR = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[129])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aR
	aS = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[130])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aS
	aT = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aT
	aU = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[124])))
	aV = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[132])))
	aW = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[133])))
	Q = Fn7347(m, b+120, b+128, aU, aV, aW, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[134]))) = Q
	if Q == 0 {
		goto a
	}
	p = m.G1
	aX = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[135])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aX
	aY = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aY
	aZ = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aZ
	J = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = J
	K = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[139])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = K
	a0 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[124])))
	a1 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[140])))
	a2 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[141])))
	a3 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[142])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = a3
	R = Fn7347(m, b+116, b+128, a0, a1, a2, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[143]))) = R
	if R == 0 {
		goto a
	}
	r = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[135])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = a4
	a5 = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = a5
	a6 = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = a6
	a7 = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = a7
	a8 = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[124])))
	a9 = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[145])))
	ba = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[146])))
	S = Fn7347(m, b+112, b+128, a8, a9, ba, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[147]))) = S
	if S == 0 {
		goto a
	}
	n = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[135])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bb
	bc = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bc
	bd = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bd
	be = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = be
	bf = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[149])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bf
	bg = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bg
	bh = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[151])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bh
	bi = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[124])))
	bj = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[152])))
	bk = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[153])))
	T = Fn7347(m, b+108, b+128, bi, bj, bk, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[154]))) = T
	if T == 0 {
		goto a
	}
	E = m.G1
	bl = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bl
	bm = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bm
	bn = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[124])))
	bo = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[156])))
	bp = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[157])))
	U = Fn7347(m, b+104, b+128, bn, bo, bp, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[158]))) = U
	if U == 0 {
		goto a
	}
	v = m.G1
	bq = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bq
	br = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[159])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = br
	bs = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[160])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bs
	bt = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[124])))
	bu = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[161])))
	bv = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[162])))
	V = Fn7347(m, b+100, b+128, bt, bu, bv, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[163]))) = V
	if V == 0 {
		goto a
	}
	s = m.G1
	bw = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[135])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bw
	bx = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bx
	by = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = by
	bz = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[164])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bz
	bA = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[124])))
	bB = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[165])))
	bC = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[166])))
	W = Fn7347(m, b+96, b+128, bA, bB, bC, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[167]))) = W
	if W == 0 {
		goto a
	}
	F = m.G1
	bD = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bD
	bE = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[168])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bE
	bF = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[124])))
	bG = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[169])))
	bH = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[170])))
	X = Fn7347(m, b+92, b+128, bF, bG, bH, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[171]))) = X
	if X == 0 {
		goto a
	}
	w = m.G1
	bI = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bI
	bJ = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[139])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bJ
	bK = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[172])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bK
	bL = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[124])))
	bM = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[173])))
	bN = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[174])))
	Y = Fn7347(m, b+88, b+128, bL, bM, bN, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[175]))) = Y
	if Y == 0 {
		goto a
	}
	f = m.G1
	bO = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[176])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bO
	bP = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[177])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bP
	bQ = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[178])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bQ
	bR = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[179])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bR
	bS = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bS
	bT = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[181])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bT
	bU = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[159])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bU
	bV = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[182])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = bV
	bW = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[183])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bW
	bX = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[184])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bX
	bY = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[185])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bY
	bZ = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[124])))
	b0 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[186])))
	b1 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[187])))
	Z = Fn7347(m, b+84, b+128, bZ, b0, b1, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[188]))) = Z
	if Z == 0 {
		goto a
	}
	e = m.G1
	b2 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[189])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = b2
	b3 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[176])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = b3
	b4 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[177])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = b4
	b5 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[178])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = b5
	b6 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[179])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = b6
	b7 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = b7
	b8 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[181])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = b8
	b9 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[159])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = b9
	ca = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[182])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = ca
	cb = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[183])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = cb
	cc = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[184])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = cc
	cd = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[190])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cd
	ce = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[124])))
	cf = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[186])))
	cg = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[191])))
	aa = Fn7347(m, b+80, b+128, ce, cf, cg, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[192]))) = aa
	if aa == 0 {
		goto a
	}
	h = m.G1
	ch = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[176])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ch
	ci = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[177])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ci
	cj = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[178])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = cj
	ck = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[179])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = ck
	cl = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = cl
	cm = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[181])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = cm
	cn = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[159])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = cn
	co = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[182])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = co
	cp = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[183])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = cp
	cq = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[193])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cq
	cr = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[124])))
	cs = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[186])))
	ct = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[194])))
	ab = Fn7347(m, b+76, b+128, cr, cs, ct, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[195]))) = ab
	if ab == 0 {
		goto a
	}
	g = m.G1
	cu = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[189])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cu
	cv = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[176])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cv
	cw = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[177])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = cw
	cx = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[178])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = cx
	cy = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[179])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = cy
	cz = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = cz
	cA = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[181])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = cA
	cB = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[159])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = cB
	cC = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[182])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = cC
	cD = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[183])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = cD
	cE = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[196])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cE
	cF = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[124])))
	cG = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[186])))
	cH = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[197])))
	ac = Fn7347(m, b+72, b+128, cF, cG, cH, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[198]))) = ac
	if ac == 0 {
		goto a
	}
	d = m.G1
	cI = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[189])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cI
	cJ = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[176])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cJ
	cK = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[177])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = cK
	cL = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[178])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = cL
	cM = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[179])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = cM
	cN = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = cN
	cO = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[181])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = cO
	cP = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[159])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = cP
	cQ = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[182])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = cQ
	cR = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[183])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = cR
	cS = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[184])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = cS
	cT = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[199])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = cT
	ad = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = ad
	cU = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[200])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cU
	cV = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[124])))
	cW = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[186])))
	cX = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[201])))
	ae = Fn7347(m, b+68, b+128, cV, cW, cX, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[202]))) = ae
	if ae == 0 {
		goto a
	}
	x = m.G1
	cY = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[135])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cY
	cZ = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cZ
	c0 = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[203])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c0
	c1 = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[124])))
	c2 = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[165])))
	c3 = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[204])))
	af = Fn7347(m, b+64, b+128, c1, c2, c3, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[205]))) = af
	if af == 0 {
		goto a
	}
	t = m.G1
	c4 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[135])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = c4
	c5 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = c5
	c6 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = c6
	c7 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[206])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = c7
	c8 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[124])))
	c9 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[207])))
	da = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[208])))
	ag = Fn7347(m, b+60, b+128, c8, c9, da, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[209]))) = ag
	if ag == 0 {
		goto a
	}
	y = m.G1
	db = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[135])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = db
	dc = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[210])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = dc
	dd = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[211])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = dd
	de = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[124])))
	df = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[212])))
	dg = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[213])))
	ah = Fn7347(m, b+56, b+128, de, df, dg, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[214]))) = ah
	if ah == 0 {
		goto a
	}
	u = m.G1
	dh = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[135])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = dh
	di = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[215])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = di
	dj = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[216])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = dj
	dk = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[217])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dk
	dl = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[124])))
	dm = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[218])))
	dn = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[219])))
	ai = Fn7347(m, b+52, b+128, dl, dm, dn, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[220]))) = ai
	if ai == 0 {
		goto a
	}
	z = m.G1
	do = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[135])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = do
	dp = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[221])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = dp
	dq = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[222])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = dq
	dr = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[124])))
	ds = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[223])))
	dt = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[224])))
	aj = Fn7347(m, b+48, b+128, dr, ds, dt, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[225]))) = aj
	if aj == 0 {
		goto a
	}
	G = m.G1
	du = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[135])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = du
	dv = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[226])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = dv
	dw = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[124])))
	dx = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[227])))
	dy = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[228])))
	ak = Fn7347(m, b+44, b+128, dw, dx, dy, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[229]))) = ak
	if ak == 0 {
		goto a
	}
	A = m.G1
	dz = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[135])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = dz
	dA = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[230])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = dA
	dB = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[231])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = dB
	dC = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[124])))
	dD = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[232])))
	dE = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[233])))
	al = Fn7347(m, b+40, b+128, dC, dD, dE, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[234]))) = al
	if al == 0 {
		goto a
	}
	i = m.G1
	dF = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = dF
	dG = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[159])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = dG
	dH = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[182])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = dH
	dI = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[119])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = dI
	dJ = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[176])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = dJ
	am = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[140])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = am
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = am
	dK = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[235])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = dK
	an = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[145])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = an
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = an
	ao = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[152])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = ao
	dL = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[236])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = dL
	dM = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[124])))
	dN = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[237])))
	dO = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[238])))
	ap = Fn7347(m, b+36, b+128, dM, dN, dO, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[239]))) = ap
	if ap == 0 {
		goto a
	}
	B = m.G1
	dP = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = dP
	dQ = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[139])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = dQ
	dR = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[240])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = dR
	dS = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[124])))
	dT = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[241])))
	dU = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[242])))
	aq = Fn7347(m, b+32, b+128, dS, dT, dU, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[243]))) = aq
	if aq == 0 {
		goto a
	}
	j = m.G1
	dV = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = dV
	dW = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[159])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = dW
	dX = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[119])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = dX
	eF = *(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[244])))
	*(*int64)(unsafe.Add(a, uint32(b)+148)) = eF
	dY = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[245])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = dY
	dZ = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[246])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = dZ
	d0 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[247])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = d0
	eG = *(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[248])))
	*(*int64)(unsafe.Add(a, uint32(b)+140)) = base.I64_rotl(eG, int64(32))
	d1 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[249])))
	d2 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[250])))
	d3 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[124])))
	d4 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[251])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d4
	ar = Fn7347(m, b+28, b+128, d3, d2, d1, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[252]))) = ar
	if ar == 0 {
		goto a
	}
	C = m.G1
	d5 = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[253])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = d5
	d6 = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = d6
	d7 = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[254])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d7
	d8 = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[124])))
	d9 = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[255])))
	ea = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[256])))
	as = Fn7347(m, b+24, b+128, d8, d9, ea, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[257]))) = as
	if as == 0 {
		goto a
	}
	D = m.G1
	eb = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[253])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = eb
	ec = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ec
	ed = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[258])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ed
	ee = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[124])))
	ef = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[255])))
	eg = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[259])))
	at = Fn7347(m, b+20, b+128, ee, ef, eg, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[260]))) = at
	if at == 0 {
		goto a
	}
	l = m.G1
	eh = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[135])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = eh
	ei = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[261])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ei
	ej = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[262])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = ej
	ek = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[263])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = ek
	el = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[264])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = el
	au = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = au
	av = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[139])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = av
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = au
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = av
	em = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[124])))
	en = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[265])))
	eo = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[266])))
	ep = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[267])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ep
	aw = Fn7347(m, b+16, b+128, em, en, eo, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[268]))) = aw
	if aw == 0 {
		goto a
	}
	o = m.G1
	eq = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[135])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = eq
	er = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[210])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = er
	es = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[129])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = es
	et = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[262])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = et
	eu = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[269])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = eu
	ev = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[270])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = ev
	ew = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[271])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ew
	ex = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[124])))
	ey = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[272])))
	ez = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[273])))
	ax = Fn7347(m, b+12, b+128, ex, ey, ez, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[274]))) = ax
	if ax == 0 {
		goto a
	}
	H = m.G1
	eA = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[189])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = eA
	eB = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[275])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = eB
	eC = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[124])))
	eD = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[276])))
	eE = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[277])))
	ay = Fn7347(m, b+8, b+128, eC, eD, eE, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[278]))) = ay
	if ay == 0 {
		goto a
	}
	az = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < az {
		I = 0
		goto b
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aA
	L = 0
	if aA == L {
		aD = L
		goto c
	}
	I = L
b:
	m.G0 = b + 192
	return I
c:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	I = aD
	goto b
a:
	aB = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aB {
		I = O
		goto b
	}
	N = -1
	aC = aB + N
	*(*int32)(unsafe.Add(a, uint32(c))) = aC
	if aC != 0 {
		I = N
		goto b
	}
	aD = N
	goto c
}
func Fn8497(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aX, cS, b, aY, V, aZ, ao, a0, ap, a1, aq, a2, ar, cT, cU, as int32
	var a3, at, a4, au, a5, W, cV, cW, cX, av, cY, cZ, a6, a7, aw, ax int32
	var c0, ay, az, w, x, c1, c2, c3, c4, a8, y, aA, aB, z, c5, a9 int32
	var c6, ba, c7, c8, c, aC, c9, d, da, db, dc, dd, de, aD, bb, bc int32
	var bd, be, bf, df, aE, dg, H, bg, bh, dh, di, dj, bi, aF, I, aG int32
	var bj, bk, bl, bm, bn, bo, dk, aH, dl, J, bp, bq, dm, dn, do, br int32
	var o, bs, X, bt, bu, bv, bw, dp, aI, dq, K, bx, by, dr, ds, dt int32
	var bz, p, bA, bB, bC, bD, bE, bF, L, bG, du, dv, bH, bI, bJ, dw int32
	var aJ, dx, N, bK, bL, dy, dz, dA, bM, aK, A, B, bN, bO, aL, aM int32
	var bP, bQ, q, O, Y, Z, bR, aN, bS, bT, aa, dB, dC, dD, aO, bU int32
	var dE, bV, dF, dG, g, h, dH, ab, dI, dJ, dK, bW, C, bX, bY, dL int32
	var dM, P, bZ, b0, aP, dN, dO, Q, b1, b2, R, dP, b3, b4, r, s int32
	var aQ, aR, aS, dQ, dR, dS, dT, dU, dV, i, dW, b5, dX, b6, dY, dZ int32
	var t, b7, d0, d1, ac, aT, b8, b9, ca, cb, S, D, cc, cd, ce, aU int32
	var cf, cg, ch, ci, cj, ck, cl, ad, aV, E, F, cm, j, k, l, n int32
	var ae, cn, co, cp, cq, cr, cs, ct, e, f, G, af, cu, cv, ag, cw int32
	var cx, cy, cz, cA, cB, cC, aW, u, cD, cE, v, ah, cF, cG, ai, cH int32
	var cI, aj, cJ, cK, T, ak, d2, d3, d4, al, cL, cM, am, cN, cO, an int32
	var cP, cQ, cR, U int32
	var d5, d6 int64
	_, _ = cX, d4
	aX = 0
	cS = m.G0
	b = cS - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = 0
	aY = m.G1
	d5 = *(*int64)(unsafe.Add(a, uint32(aY)+uint32(_consts[279])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = d5
	d6 = *(*int64)(unsafe.Add(a, uint32(aY)+uint32(_consts[280])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = d6
	if l3 == aX {
		goto x
	}
	V = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if V < 0 {
		goto f
	}
	if V == 0 {
		goto x
	}
	aZ = l1 + l2<<2
	switch l2 {
	case 0:
		goto Z
	case 1:
		goto y
	case 2:
		goto z
	case 3:
		goto aa
	default:
	}
ab:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	W = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = W + 46883
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = W + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = W + 21106
	cV = m.G13
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	cX = m.Env.PyErr_Format(m, cW, W+104387, b)
	a = m.M
g:
	am = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if am == 0 {
		goto l
	}
	cN = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < cN {
		goto l
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = cO
	if cO != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
l:
	an = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if an == 0 {
		goto m
	}
	cP = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < cP {
		goto m
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = cQ
	if cQ != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
m:
	cR = m.G1
	Fn8287(m, cR+46853, 1035, cR+1665)
	a = m.M
	U = 0
h:
	m.G0 = b + 128
	return U
f:
	al = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if al == 0 {
		goto g
	}
	cL = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < cL {
		goto g
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = cM
	if cM != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
	goto g
c:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = T
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	ak = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ak + 46883
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ak + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ak + 21106
	d2 = m.G13
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	d4 = m.Env.PyErr_Format(m, d3, ak+104387, b+32)
	a = m.M
	goto f
ac:
	T = x + 2
	goto c
ad:
	T = x + 3
	goto c
ae:
	T = l2 + ax
	goto c
i:
	y = *(*int32)(unsafe.Add(a, uint32(b)+96))
	aA = *(*int32)(unsafe.Add(a, uint32(b)+88))
	aB = *(*int32)(unsafe.Add(a, uint32(b)+92))
	z = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = z
	c5 = m.G1
	a9 = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[281])))
	c6 = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	ba = *(*int32)(unsafe.Add(a, uint32(c6)+72))
	if ba == z {
		goto af
	}
	c7 = m.T0[ba].(func(*base.Module, int32, int32) int32)(m, aB, a9)
	a = m.M
	c = c7
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = c
	if c != 0 {
		goto ah
	}
	cs = 1040
ai:
	ct = 0
	e = ct
	f = ct
	G = cs
d:
	af = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if af == 0 {
		goto n
	}
	cu = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < cu {
		goto n
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = cv
	if cv != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
n:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if ag == 0 {
		goto o
	}
	cw = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cw {
		goto o
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = cx
	if cx != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
o:
	if e == 0 {
		goto p
	}
	cy = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cy {
		goto p
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cz
	if cz != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
p:
	if f == 0 {
		goto q
	}
	cA = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cA {
		goto q
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cB
	if cB != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
q:
	cC = m.G1
	Fn8287(m, cC+46853, G, cC+1665)
	a = m.M
	aW = 0
	if c == aW {
		v = aW
		goto r
	}
	u = aW
j:
	cD = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cD {
		v = u
		goto r
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cE
	if cE != 0 {
		v = u
		goto r
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	v = u
r:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if ah == 0 {
		goto s
	}
	cF = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cF {
		goto s
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = cG
	if cG != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
s:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if ai == 0 {
		goto t
	}
	cH = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < cH {
		goto t
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = cI
	if cI != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
t:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if aj == 0 {
		U = v
		goto h
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < cJ {
		U = v
		goto h
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = cK
	if cK != 0 {
		U = v
		goto h
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
	U = v
	goto h
A:
	a6 = 3
	a7 = l2 & a6
	if a7 == a6 {
		az = l2
		goto aj
	}
	aw = b + 88 + l2<<2
	ax = 0
ak:
	c0 = *(*int32)(unsafe.Add(a, uint32(aw)))
	if c0 == 0 {
		goto ae
	}
	ay = ax + 1
	if a7^ay != 3 {
		aw = aw + 4
		ax = ay
		goto ak
	}
	az = l2 + ay
aj:
	if uint32(l2) < 3 {
		goto i
	}
	w = b + 88 + az<<2
	x = az
al:
	c1 = *(*int32)(unsafe.Add(a, uint32(w)))
	if c1 == 0 {
		T = x
		goto c
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(w+4)))
	if c2 != 0 {
		goto am
	}
	T = x + 1
	goto c
Z:
	av = 0
	cY = m.G1
	cZ = Fn8405(m, l3, aZ, b+64, av, b+88, l2, V, cY+46883, av)
	a = m.M
	if cZ < av {
		goto f
	}
	goto A
x:
	if l2 != 3 {
		goto ab
	}
	as = *(*int32)(unsafe.Add(a, uint32(l1)))
	a3 = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < a3 {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = a3 + 1
an:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = as
	at = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a4 = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < a4 {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = a4 + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = at
	au = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	a5 = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < a5 {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = a5 + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = au
	goto i
y:
	aq = *(*int32)(unsafe.Add(a, uint32(l1)))
	a2 = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < a2 {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = a2 + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aq
	ar = 0
	cT = m.G1
	cU = Fn8405(m, l3, aZ, b+64, ar, b+88, l2, V, cT+46883, ar)
	a = m.M
	if cU < ar {
		goto f
	}
	if 2 < uint32(l2) {
		goto i
	}
	goto A
z:
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a1 = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < a1 {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = a1 + 1
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ap
	goto y
aa:
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	a0 = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < a0 {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = a0 + 1
as:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ao
	goto z
am:
	c3 = *(*int32)(unsafe.Add(a, uint32(w+8)))
	if c3 == 0 {
		goto ac
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(w+12)))
	if c4 == 0 {
		goto ad
	}
	a8 = x + 4
	if a8 != 3 {
		w = w + 16
		x = a8
		goto al
	}
	goto i
af:
	c8 = m.Env.PyObject_GetAttr(m, aB, a9)
	a = m.M
	c = c8
	goto ag
ah:
	aC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aC
	c9 = m.G10
	d = m.Env.PyObject_RichCompare(m, c, c9, int32(2))
	a = m.M
	if d == aC {
		cr = aC
		goto B
	}
	da = m.G12
	if d == da {
		goto C
	}
	db = m.G11
	if d == db {
		goto C
	}
	dc = m.G5
	if d != dc {
		goto at
	}
C:
	dd = m.G12
	aD = base.B2i32(d == dd)
au:
	bb = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bb {
		goto D
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bc
	if bc != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
D:
	bd = 0
	be = 1042
	if aD < bd {
		E = bd
		F = be
		goto a
	}
	if aD != 0 {
		goto av
	}
	bf = m.G1
	df = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[282])))
	aE = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[283])))
	dg = *(*int32)(unsafe.Add(a, uint32(aE)+12))
	H = m.Env.X_PyDict_GetItem_KnownHash(m, df, aE, dg)
	a = m.M
	if H == 0 {
		goto aw
	}
	bg = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bg {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = bg + 1
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = H
	I = H
ay:
	aG = 0
	bj = Fn8472(m, c, I)
	a = m.M
	if bj < aG {
		E = aG
		F = be
		goto a
	}
	bk = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bk {
		goto E
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bl
	if bl != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
E:
	if bj == 0 {
		goto az
	}
av:
	bm = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bm {
		u = y
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = bm + 1
	u = y
	goto j
B:
	e = 0
	f = cr
	G = 1042
	goto d
at:
	de = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	aD = de
	goto au
e:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if ae == 0 {
		goto u
	}
	cn = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cn {
		goto u
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = co
	if co != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
u:
	if j == 0 {
		e = k
		f = l
		G = n
		goto d
	}
	cp = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cp {
		e = k
		f = l
		G = n
		goto d
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cq
	if cq != 0 {
		e = k
		f = l
		G = n
		goto d
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	e = k
	f = l
	G = n
	goto d
a:
	cm = 0
	j = cm
	k = cm
	l = E
	n = F
	goto e
az:
	bn = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bn {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bn + 1
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = c
	bo = m.G1
	dk = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[282])))
	aH = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[284])))
	dl = *(*int32)(unsafe.Add(a, uint32(aH)+12))
	J = m.Env.X_PyDict_GetItem_KnownHash(m, dk, aH, dl)
	a = m.M
	if J == 0 {
		goto aB
	}
	bp = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bp {
		o = J
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = bp + 1
	o = J
F:
	bs = 0
	X = 1044
	bt = Fn8472(m, c, o)
	a = m.M
	if bs <= bt {
		goto aC
	}
	j = o
	k = 0
	l = bs
	n = X
	goto e
aw:
	bh = m.Env.PyErr_Occurred(m)
	a = m.M
	if bh == 0 {
		goto G
	}
	dh = m.G17
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	dj = m.Env.PyErr_GivenExceptionMatches(m, bh, di)
	a = m.M
	if dj != 0 {
		goto aD
	}
	bi = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bi
	cr = bi
	goto B
G:
	aF = Fn8290(m, aE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aF
	if aF != 0 {
		I = aF
		goto ay
	}
	cs = 1042
	goto ai
aD:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto G
H:
	E = aG
	F = 1044
	goto a
aB:
	bq = m.Env.PyErr_Occurred(m)
	a = m.M
	if bq == 0 {
		goto aE
	}
	dm = m.G17
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	do = m.Env.PyErr_GivenExceptionMatches(m, bq, dn)
	a = m.M
	if do == 0 {
		goto H
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aE:
	br = Fn8290(m, aH)
	a = m.M
	if br == 0 {
		goto H
	}
	o = br
	goto F
aC:
	bu = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bu {
		goto I
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bv
	if bv != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
I:
	if bt != 0 {
		goto aF
	}
	bw = m.G1
	dp = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[282])))
	aI = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[285])))
	dq = *(*int32)(unsafe.Add(a, uint32(aI)+12))
	K = m.Env.X_PyDict_GetItem_KnownHash(m, dp, aI, dq)
	a = m.M
	if K == 0 {
		goto aG
	}
	bx = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bx {
		p = K
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = bx + 1
	p = K
J:
	bA = 0
	bB = Fn8472(m, c, p)
	a = m.M
	if bA <= bB {
		goto aH
	}
	j = p
	k = 0
	l = bA
	n = X
	goto e
v:
	E = 0
	F = aV
	goto a
K:
	dW = m.G1
	b5 = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[286])))
	dX = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	b6 = *(*int32)(unsafe.Add(a, uint32(dX)+72))
	if b6 == 0 {
		goto aI
	}
	dY = m.T0[b6].(func(*base.Module, int32, int32) int32)(m, aA, b5)
	a = m.M
	t = dY
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = t
	b7 = 1045
	if t == 0 {
		aV = b7
		goto v
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	d1 = m.G22
	if d0 == d1 {
		goto aK
	}
	S = i
	D = 0
	cc = b + 68
	cd = -2147483646
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = D
	ce = 0
	aU = Fn8274(m, S, cc, cd, ce)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aU
	if D == ce {
		goto w
	}
	cf = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cf {
		goto w
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = cg
	if cg != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
w:
	ch = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ch {
		goto L
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ci
	if ci != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
L:
	cj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cj
	ck = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ck {
		goto M
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = cl
	if cl != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
M:
	ad = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ad
	if aU == ad {
		j = ad
		k = ad
		l = cj
		n = b7
		goto e
	}
	u = aU
	goto j
k:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = O
	bR = 0
	aN = Fn8274(m, q, Y, Z, bR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aN
	Fn8256(m, O)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bR
	bS = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bS {
		goto N
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bT
	if bT != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
N:
	if aN != 0 {
		goto aM
	}
	aa = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aa
	dB = m.G13
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	dD = Fn8440(m, L, dC)
	a = m.M
	if dD != 0 {
		goto aN
	}
	r = 0
	s = 1049
b:
	aQ = 0
	aR = r
	aS = s
O:
	dQ = *(*int32)(unsafe.Add(a, uint32(b)+112))
	dR = *(*int32)(unsafe.Add(a, uint32(b)+108))
	dS = *(*int32)(unsafe.Add(a, uint32(b)+104))
	Fn8441(m, L, dQ, dR, dS)
	a = m.M
	j = aa
	k = aQ
	l = aR
	n = aS
	goto e
aO:
	A = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = A
	B = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bN = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bN {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = bN + 1
aP:
	bO = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bO {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = bO + 1
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = B
	aL = 2
	aM = b + 64
	bP = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bP {
		q = B
		O = A
		Y = aM
		Z = aL
		goto k
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bQ
	if bQ != 0 {
		q = B
		O = A
		Y = aM
		Z = aL
		goto k
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	q = B
	O = A
	Y = aM
	Z = aL
	goto k
P:
	bJ = m.G1
	dw = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[282])))
	aJ = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[284])))
	dx = *(*int32)(unsafe.Add(a, uint32(aJ)+12))
	N = m.Env.X_PyDict_GetItem_KnownHash(m, dw, aJ, dx)
	a = m.M
	if N == 0 {
		goto aR
	}
	bK = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bK {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = bK + 1
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = N
	i = N
	goto K
aF:
	bH = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bH {
		goto Q
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bI
	if bI != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	goto P
aG:
	by = m.Env.PyErr_Occurred(m)
	a = m.M
	if by == 0 {
		goto aT
	}
	dr = m.G17
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	dt = m.Env.PyErr_GivenExceptionMatches(m, by, ds)
	a = m.M
	if dt == 0 {
		aV = X
		goto v
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aT:
	bz = Fn8290(m, aI)
	a = m.M
	if bz == 0 {
		aV = X
		goto v
	}
	p = bz
	goto J
aH:
	bC = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bC {
		goto R
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bD
	if bD != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
R:
	bE = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bE {
		goto S
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bF
	if bF != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
S:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	if bB != 0 {
		goto P
	}
	L = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	Fn8442(m, L, b+112, b+108, b+104)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	bG = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bG {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bG + 1
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = c
	du = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dv = m.G22
	if du == dv {
		goto aO
	}
	q = c
	O = 0
	Y = b + 68
	Z = -2147483647
	goto k
aR:
	bL = m.Env.PyErr_Occurred(m)
	a = m.M
	if bL == 0 {
		goto T
	}
	dy = m.G17
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	dA = m.Env.PyErr_GivenExceptionMatches(m, bL, dz)
	a = m.M
	if dA != 0 {
		goto aV
	}
	bM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bM
	E = bM
	F = 1045
	goto a
T:
	aK = Fn8290(m, aJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aK
	if aK != 0 {
		i = aK
		goto K
	}
	E = 0
	F = 1045
	goto a
aV:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto T
aM:
	dT = *(*int32)(unsafe.Add(a, uint32(b)+112))
	dU = *(*int32)(unsafe.Add(a, uint32(b)+108))
	dV = *(*int32)(unsafe.Add(a, uint32(b)+104))
	Fn8441(m, L, dT, dU, dV)
	a = m.M
	u = aN
	goto j
aN:
	aO = m.G1
	Fn8287(m, aO+46853, 1049, aO+1665)
	a = m.M
	Fn8433(m, L, b+124, b+116, b+120)
	a = m.M
	bU = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[287])))
	dE = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bV = *(*int32)(unsafe.Add(a, uint32(dE)+72))
	if bV == 0 {
		goto aW
	}
	dF = m.T0[bV].(func(*base.Module, int32, int32) int32)(m, c, bU)
	a = m.M
	g = dF
aX:
	h = 1051
	if g != 0 {
		goto aY
	}
	r = 0
	s = h
	goto b
aW:
	dG = m.Env.PyObject_GetAttr(m, c, bU)
	a = m.M
	g = dG
	goto aX
aY:
	dH = m.G1
	ab = m.Env.PyObject_Repr(m, g)
	a = m.M
	if ab == 0 {
		aQ = g
		aR = 0
		aS = h
		goto O
	}
	dI = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[288])))
	dJ = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	dK = m.G25
	if dJ == dK {
		C = ab
		goto U
	}
	bW = Fn8452(m, ab, dI)
	a = m.M
	if bW != 0 {
		C = bW
		goto U
	}
	aQ = g
	aR = 0
	aS = h
	goto O
U:
	bX = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bX {
		goto V
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bY
	if bY != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
V:
	dL = m.G1
	dM = *(*int32)(unsafe.Add(a, uint32(dL)+uint32(_consts[289])))
	P = m.Env.PyUnicode_Concat(m, dM, C)
	a = m.M
	if P == 0 {
		r = C
		s = h
		goto b
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bZ {
		goto W
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = b0
	if b0 != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
W:
	aP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aP
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = P
	dN = m.G6
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	Q = Fn8274(m, dO, b+68, -2147483647, aP)
	a = m.M
	b1 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < b1 {
		goto X
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = b2
	if b2 != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
X:
	if Q == 0 {
		r = aP
		s = h
		goto b
	}
	R = 0
	dP = m.G5
	Fn8322(m, Q, R, R, dP)
	a = m.M
	b3 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < b3 {
		r = R
		s = h
		goto b
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = b4
	if b4 != 0 {
		r = R
		s = h
		goto b
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	r = R
	s = h
	goto b
aI:
	dZ = m.Env.PyObject_GetAttr(m, aA, b5)
	a = m.M
	t = dZ
	goto aJ
aK:
	ac = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aT = *(*int32)(unsafe.Add(a, uint32(i)+12))
	b8 = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < b8 {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = b8 + 1
aZ:
	b9 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < b9 {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = b9 + 1
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ac
	ca = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ca {
		goto Y
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cb
	if cb != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
Y:
	S = ac
	D = aT
	cc = b + 64
	cd = 3
	goto aL
}
func Fn8833(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cV, b, aN, cW, O, aO, am, aP, an, aQ, ao, cX, cY, ap, aR, aq int32
	var aS, P, cZ, c0, c1, ar, c2, c3, aT, as, at, aU, c4, aV, aW, au int32
	var v, w, c5, c6, c7, c8, aX, c, av, aY, aZ, c9, aw, da, E, a0 int32
	var a1, db, dc, dd, a2, ax, i, a3, de, df, a4, dg, dh, di, r, dj int32
	var dk, Q, ay, a5, a6, a7, a8, x, F, a9, ba, dl, dm, bb, R, bc int32
	var bd, be, bf, bg, bh, bi, bj, bk, bl, bm, bn, dn, az, do, G, bo int32
	var bp, dp, dq, dr, bq, aA, j, br, ds, dt, bs, du, dv, dw, y, bt int32
	var dx, dy, S, T, bu, bv, bw, bx, H, z, by, bz, dz, dA, bA, U int32
	var bB, bC, bD, bE, bF, bG, V, bH, bI, bJ, A, bK, dB, dC, d, bL int32
	var bM, bN, bO, aB, aC, dD, bP, dE, dF, dG, bQ, dH, dI, bR, dJ, bS int32
	var bT, bU, bV, s, aD, bW, dK, dL, aE, aF, bX, bY, dM, W, X, I int32
	var aG, aH, bZ, b0, b1, b2, b3, t, u, k, b4, b5, b6, b7, Y, l int32
	var n, dN, aI, b8, b9, aJ, ca, cb, aK, cc, dO, aL, dP, J, cd, ce int32
	var dQ, dR, dS, cf, e, dT, dU, Z, aM, cg, ch, ci, cj, ck, K, cl int32
	var cm, cn, dV, aa, co, cp, cq, cr, ab, cs, ct, cu, cv, cw, cx, cy int32
	var ac, ad, ae, cz, cA, o, p, q, af, cB, cC, cD, cE, f, g, h int32
	var ag, cF, cG, cH, B, C, D, cI, cJ, cK, cL, ah, cM, cN, ai, cO int32
	var cP, L, aj, dW, dX, dY, ak, cQ, cR, al, cS, cT, cU, N int32
	var dZ int64
	_, _, _ = c1, dG, dY
	cV = m.G0
	b = cV - 112
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	aN = m.G1
	cW = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[290])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cW
	dZ = *(*int64)(unsafe.Add(a, uint32(aN)+uint32(_consts[291])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = dZ
	if l3 == 0 {
		goto u
	}
	O = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if O < 0 {
		goto d
	}
	if O == 0 {
		goto u
	}
	aO = l1 + l2<<2
	switch l2 {
	case 0:
		goto W
	case 1:
		goto v
	case 2:
		goto X
	default:
	}
Y:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 2
	P = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = P + 87142
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = P + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = P + 21106
	cZ = m.G13
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	c1 = m.Env.PyErr_Format(m, c0, P+104387, b+16)
	a = m.M
e:
	al = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if al == 0 {
		goto j
	}
	cS = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < cS {
		goto j
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = cT
	if cT != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
j:
	cU = m.G1
	Fn8637(m, cU+87115, 438, cU+2181)
	a = m.M
	N = 0
f:
	m.G0 = b + 112
	return N
d:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ak == 0 {
		goto e
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < cQ {
		goto e
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = cR
	if cR != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
	goto e
c:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 2
	aj = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aj + 87142
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aj + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aj + 21106
	dW = m.G13
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	dY = m.Env.PyErr_Format(m, dX, aj+104387, b+48)
	a = m.M
	goto d
Z:
	L = v + 2
	goto c
aa:
	L = v + 3
	goto c
g:
	c = *(*int32)(unsafe.Add(a, uint32(b)+76))
	av = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aY
	aZ = m.G1
	c9 = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[292])))
	aw = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[293])))
	da = *(*int32)(unsafe.Add(a, uint32(aw)+12))
	E = m.Env.X_PyDict_GetItem_KnownHash(m, c9, aw, da)
	a = m.M
	if E == aY {
		goto ab
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < a0 {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = a0 + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = E
	i = E
ad:
	a3 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	de = m.G10
	df = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[294])))
	if a3 == de {
		goto ae
	}
	dg = m.G38
	if a3 != dg {
		goto af
	}
ae:
	dh = Fn8782(m, c, a4)
	a = m.M
	r = dh
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = r
	if r != 0 {
		goto ah
	}
	t = 439
	u = 0
b:
	o = t
	p = u
	q = 0
h:
	af = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if af == 0 {
		f = o
		g = p
		h = q
		goto a
	}
	cB = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < cB {
		f = o
		g = p
		h = q
		goto a
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = cC
	if cC != 0 {
		f = o
		g = p
		h = q
		goto a
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
	f = o
	g = p
	h = q
a:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if ag == 0 {
		goto k
	}
	cF = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cF {
		goto k
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = cG
	if cG != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
k:
	cH = m.G1
	Fn8637(m, cH+87115, f, cH+2181)
	a = m.M
	B = 0
	C = g
	D = h
w:
	if D == 0 {
		goto l
	}
	cI = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cI {
		goto l
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = cJ
	if cJ != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
l:
	if C == 0 {
		goto m
	}
	cK = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < cK {
		goto m
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = cL
	if cL != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
m:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ah == 0 {
		goto n
	}
	cM = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cM {
		goto n
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = cN
	if cN != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
n:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ai == 0 {
		N = B
		goto f
	}
	cO = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < cO {
		N = B
		goto f
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = cP
	if cP != 0 {
		N = B
		goto f
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
	N = B
	goto f
x:
	aT = (2 - l2) & 3
	if aT == 0 {
		au = l2
		goto ai
	}
	as = l2
	at = b + 72 + l2<<2
	aU = aT
aj:
	c4 = *(*int32)(unsafe.Add(a, uint32(at)))
	if c4 == 0 {
		L = as
		goto c
	}
	aV = as + 1
	aW = aU + -1
	if aW != 0 {
		as = aV
		at = at + 4
		aU = aW
		goto aj
	}
	au = aV
ai:
	if uint32(l2+1) < 3 {
		goto g
	}
	v = au
	w = b + 72 + au<<2
ak:
	c5 = *(*int32)(unsafe.Add(a, uint32(w)))
	if c5 == 0 {
		L = v
		goto c
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(w+4)))
	if c6 != 0 {
		goto al
	}
	L = v + 1
	goto c
W:
	ar = 0
	c2 = m.G1
	c3 = Fn8768(m, l3, aO, b+80, ar, b+72, l2, O, c2+87142, ar)
	a = m.M
	if c3 < ar {
		goto d
	}
	goto x
u:
	if l2 != 2 {
		goto Y
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l1)))
	aR = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < aR {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = aR + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ap
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aS = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < aS {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = aS + 1
an:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aq
	goto g
v:
	an = *(*int32)(unsafe.Add(a, uint32(l1)))
	aQ = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < aQ {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = aQ + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = an
	ao = 0
	cX = m.G1
	cY = Fn8768(m, l3, aO, b+80, ao, b+72, l2, O, cX+87142, ao)
	a = m.M
	if cY < ao {
		goto d
	}
	if 1 < uint32(l2) {
		goto g
	}
	goto x
X:
	am = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aP = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < aP {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = aP + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = am
	goto v
al:
	c7 = *(*int32)(unsafe.Add(a, uint32(w+8)))
	if c7 == 0 {
		goto Z
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(w+12)))
	if c8 == 0 {
		goto aa
	}
	aX = v + 4
	if aX != 2 {
		v = aX
		w = w + 16
		goto ak
	}
	goto g
y:
	cE = 0
	f = cD
	g = cE
	h = cE
	goto a
z:
	b6 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < b6 {
		goto A
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = b7
	if b7 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
A:
	Y = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = Y
	l = Y
	n = Y
aq:
	dN = Fn8780(m, k, b5, b+100, b+108, b+104, b4)
	a = m.M
	switch dN + 1 {
	case 0:
		ac = 441
		ad = l
		ae = n
		goto B
	case 1:
		goto ar
	default:
	}
	aI = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if n == 0 {
		goto o
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < b8 {
		goto o
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = b9
	if b9 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
o:
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if l == 0 {
		goto p
	}
	ca = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ca {
		goto p
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cb
	if cb != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
p:
	aK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aK
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aK
	cc = m.G1
	dO = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[292])))
	aL = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[293])))
	dP = *(*int32)(unsafe.Add(a, uint32(aL)+12))
	J = m.Env.X_PyDict_GetItem_KnownHash(m, dO, aL, dP)
	a = m.M
	if J == aK {
		goto as
	}
	cd = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < cd {
		e = J
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = cd + 1
	e = J
C:
	dT = *(*int32)(unsafe.Add(a, uint32(e)+4))
	dU = m.G22
	if dT == dU {
		goto at
	}
	ck = 0
	K = e
	cl = -2147483645
	cm = b + 80 | 4
au:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aJ
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aI
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = av
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ck
	cn = 0
	dV = Fn8623(m, K, cm, cl, cn)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = dV
	aa = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aa == cn {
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
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
q:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	cq = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < cq {
		goto D
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = cr
	if cr != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
D:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if ab == 0 {
		goto r
	}
	cs = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cs {
		goto E
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = ct
	if ct != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
E:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	l = aJ
	n = aI
	goto aq
F:
	k = s
	b4 = bV
	b5 = 0
	goto z
av:
	bk = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bk {
		goto G
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bl
	if bl != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
G:
	bm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bm
	bn = m.G1
	dn = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[292])))
	az = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[293])))
	do = *(*int32)(unsafe.Add(a, uint32(az)+12))
	G = m.Env.X_PyDict_GetItem_KnownHash(m, dn, az, do)
	a = m.M
	if G == bm {
		goto aw
	}
	bo = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bo {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = bo + 1
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = G
	j = G
ay:
	br = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ds = m.G10
	dt = m.G1
	bs = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[295])))
	if br == ds {
		goto az
	}
	du = m.G38
	if br != du {
		goto aA
	}
az:
	dv = Fn8782(m, c, bs)
	a = m.M
	y = dv
aB:
	bt = 440
	if y != 0 {
		goto aC
	}
	t = bt
	u = 0
	goto b
H:
	f = 439
	g = 0
	h = bj
	goto a
ab:
	a1 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a1 == 0 {
		goto I
	}
	db = m.G17
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	dd = m.Env.PyErr_GivenExceptionMatches(m, a1, dc)
	a = m.M
	if dd != 0 {
		goto aD
	}
	a2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = a2
	bj = a2
	goto H
I:
	ax = Fn8640(m, aw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ax
	if ax != 0 {
		i = ax
		goto ad
	}
	cD = 439
	goto y
aD:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto I
af:
	di = m.Env.PyObject_GetItem(m, c, a4)
	a = m.M
	r = di
	goto ag
ah:
	dj = *(*int32)(unsafe.Add(a, uint32(i)+4))
	dk = m.G22
	if dj == dk {
		goto aE
	}
	x = 0
	F = i
	a9 = b + 80 | 4
	ba = -2147483645
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = av
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = r
	dl = m.G1
	dm = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[294])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = dm
	bb = 0
	R = Fn8623(m, F, a9, ba, bb)
	a = m.M
	if x == bb {
		goto s
	}
	bc = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bc {
		goto s
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bd
	if bd != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
s:
	be = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < be {
		goto J
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bf
	if bf != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
J:
	bg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bg
	bh = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bh {
		goto K
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bi
	if bi != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
K:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	if R != 0 {
		goto av
	}
	bj = bg
	goto H
aE:
	Q = *(*int32)(unsafe.Add(a, uint32(i)+8))
	ay = *(*int32)(unsafe.Add(a, uint32(i)+12))
	a5 = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < a5 {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = a5 + 1
aG:
	a6 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < a6 {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = a6 + 1
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = Q
	a7 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < a7 {
		goto L
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = a8
	if a8 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
L:
	x = ay
	F = Q
	a9 = b + 80
	ba = 4
	goto aF
aw:
	bp = m.Env.PyErr_Occurred(m)
	a = m.M
	if bp == 0 {
		goto M
	}
	dp = m.G17
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	dr = m.Env.PyErr_GivenExceptionMatches(m, bp, dq)
	a = m.M
	if dr != 0 {
		goto aI
	}
	bq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bq
	t = 440
	u = bq
	goto b
M:
	aA = Fn8640(m, az)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aA
	if aA != 0 {
		j = aA
		goto ay
	}
	t = 440
	u = 0
	goto b
aI:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto M
aA:
	dw = m.Env.PyObject_GetItem(m, c, bs)
	a = m.M
	y = dw
	goto aB
aC:
	dx = *(*int32)(unsafe.Add(a, uint32(j)+4))
	dy = m.G22
	if dx == dy {
		goto aJ
	}
	H = j
	z = 0
	by = b + 80 | 4
	bz = -2147483645
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = av
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = y
	dz = m.G1
	dA = *(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[295])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = dA
	bA = 0
	U = Fn8623(m, H, by, bz, bA)
	a = m.M
	if z == bA {
		goto t
	}
	bB = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bB {
		goto t
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bC
	if bC != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
t:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	bD = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bD {
		goto N
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bE
	if bE != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
N:
	bF = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bF {
		goto O
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bG
	if bG != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
O:
	V = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = V
	if U == V {
		o = bt
		p = V
		q = V
		goto h
	}
	bH = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bH {
		goto P
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = bI
	if bI != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
P:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	bJ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bJ {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bJ + 1
aL:
	A = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = A
	if A == 0 {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = A
	bK = m.G1
	dB = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[296])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = dB
	dC = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[297])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	d = m.Env.PyObject_VectorcallMethod(m, dC, b+80, int32(-2147483645), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = d
	bL = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bL {
		goto Q
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bM
	if bM != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
Q:
	bN = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bN {
		goto R
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bO
	if bO != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
R:
	aB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aB
	aC = 441
	if d != 0 {
		goto aN
	}
	f = aC
	g = 0
	h = aB
	goto a
aJ:
	S = *(*int32)(unsafe.Add(a, uint32(j)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = S
	T = *(*int32)(unsafe.Add(a, uint32(j)+8))
	bu = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bu {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = bu + 1
aO:
	bv = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bv {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = bv + 1
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = T
	bw = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bw {
		goto S
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bx
	if bx != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
S:
	H = T
	z = S
	by = b + 80
	bz = 4
	goto aK
aM:
	b0 = *(*int32)(unsafe.Add(a, uint32(c)))
	if b0 <= 1073741823 {
		goto aQ
	}
	cD = 441
	goto y
aN:
	dD = m.G5
	if d == dD {
		bP = m.G1
		*(*int32)(unsafe.Add(a, uint32(b))) = bP + 14935
		dE = m.G4
		dF = *(*int32)(unsafe.Add(a, uint32(dE)))
		dG = m.Env.PyErr_Format(m, dF, bP+104551, b)
		a = m.M
		t = 441
		u = 0
		goto b
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dH = m.G10
	dI = m.G1
	if bQ == dH {
		goto aR
	}
	bR = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[298])))
	dJ = m.G38
	if bQ != dJ {
		goto aS
	}
aR:
	bS = m.Env.PyDict_Size(m, d)
	a = m.M
	bT = *(*int32)(unsafe.Add(a, uint32(d)))
	if bT <= 1073741823 {
		goto aT
	}
	I = d
	aG = 1
	aH = bS
T:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = I
	bZ = 0
	if I == bZ {
		f = aC
		g = bZ
		h = aB
		goto a
	}
	k = I
	b4 = aG
	b5 = aH
	goto z
aS:
	if bR == 0 {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = d
	bV = 0
	s = m.Env.PyObject_VectorcallMethod(m, bR, b+80, int32(-2147483647), bV)
	a = m.M
	if s != 0 {
		goto aV
	}
	aD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aD
	f = aC
	g = aD
	h = aD
	goto a
aT:
	bU = 1
	*(*int32)(unsafe.Add(a, uint32(d))) = bT + bU
	I = d
	aG = bU
	aH = bS
	goto T
i:
	I = W
	aG = 0
	aH = X
	goto T
aU:
	dM = m.Env.PyObject_GetIter(m, d)
	a = m.M
	W = dM
	X = 0
	goto i
aV:
	bW = *(*int32)(unsafe.Add(a, uint32(s)+4))
	dK = m.G32
	if bW == dK {
		goto F
	}
	dL = m.G37
	if bW == dL {
		goto F
	}
	aE = m.Env.PyObject_GetIter(m, s)
	a = m.M
	aF = 0
	bX = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bX {
		W = aE
		X = aF
		goto i
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bY
	if bY != 0 {
		W = aE
		X = aF
		goto i
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	W = aE
	X = aF
	goto i
aQ:
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = b1
	b2 = 0
	b3 = 441
	if b1 != 0 {
		t = b3
		u = b2
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	t = b3
	u = b2
	goto b
B:
	cz = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cz {
		o = ac
		p = ad
		q = ae
		goto h
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cA
	if cA != 0 {
		o = ac
		p = ad
		q = ae
		goto h
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	o = ac
	p = ad
	q = ae
	goto h
r:
	ac = 442
	ad = aJ
	ae = aI
	goto B
ar:
	cu = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cu {
		goto U
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cv
	if cv != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
U:
	cw = m.G5
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < cx {
		B = cw
		C = l
		D = n
		goto w
	}
	cy = m.G5
	*(*int32)(unsafe.Add(a, uint32(cy))) = cx + 1
	B = cy
	C = l
	D = n
	goto w
as:
	ce = m.Env.PyErr_Occurred(m)
	a = m.M
	if ce == 0 {
		goto aW
	}
	dQ = m.G17
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	dS = m.Env.PyErr_GivenExceptionMatches(m, ce, dR)
	a = m.M
	if dS == 0 {
		goto r
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aW:
	cf = Fn8640(m, aL)
	a = m.M
	if cf == 0 {
		goto r
	}
	e = cf
	goto C
at:
	Z = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = Z
	aM = *(*int32)(unsafe.Add(a, uint32(e)+8))
	cg = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cg {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = cg + 1
aX:
	ch = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < ch {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = ch + 1
aY:
	ci = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ci {
		goto V
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cj
	if cj != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
V:
	ck = Z
	K = aM
	cl = 4
	cm = b + 80
	goto au
}
