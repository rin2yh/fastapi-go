//go:build !arm64 && !amd64

package p82

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p81"
	"unsafe"
)

func Fn1303(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c2, b, a0, c3, ai, aj, a1, ak, a2, c4, c5, a3, c6, a4, c7, a5 int32
	var al, c8, N, c9, da, db, O, a6, a7, P, a8, am, an, a9, dc, ba int32
	var dd, bb, l, Q, bc, de, df, dg, dh, w, di, bd, be, bf, dj, dk int32
	var dl, R, bg, bh, bi, bj, bk, bl, dm, ao, bm, dn, do, S, i, dp int32
	var ap, bn, dq, dr, bo, bp, ds, aq, bq, dt, du, dv, ar, br, dw, as int32
	var bs, dx, dy, dz, at, bt, dA, au, bu, dB, dC, dD, av, bv, dE, aw int32
	var bw, dF, dG, dH, ax, bx, dI, ay, by, dJ, dK, dL, bz, bA, bB, az int32
	var bC, dM, aA, bD, dN, dO, T, j, dP, aB, bE, dQ, dR, bF, bG, dS int32
	var aC, bH, dT, dU, dV, aD, bI, dW, aE, bJ, dX, dY, dZ, aF, bK, d0 int32
	var aG, bL, d1, d2, d3, aH, bM, d4, aI, bN, d5, d6, d7, aJ, bO, d8 int32
	var aK, bP, d9, ea, eb, bQ, bR, bS, aL, bT, bU, bV, bW, bX, bY, ec int32
	var d, c, f, bZ, ed, ee, ef, aM, b0, b1, eg, aN, C, aO, b2, eh int32
	var e, b3, b4, b5, h, x, aP, ei, ej, aQ, ek, b6, b7, k, el, em int32
	var en, eo, ep, U, b8, b9, eq, er, D, es, n, y, ca, cb, g, V int32
	var et, eu, cc, cd, ce, aR, ev, cf, ew, ex, ey, ez, eA, eB, eC, eD int32
	var eE, eF, eG, E, aS, cg, ch, ci, z, eH, eI, eJ, cj, ck, cl, eK int32
	var eL, W, aT, cm, A, eM, eN, cn, co, cp, cq, aU, cr, cs, ct, X int32
	var aV, cu, cv, aW, cw, cx, cy, cz, Y, u, v, Z, aa, ab, ac, cA int32
	var cB, aX, aY, cC, cD, cE, cF, cG, cH, F, G, H, I, J, o, ad int32
	var cI, cJ, ae, cK, cL, cM, cN, cO, p, q, r, s, t, cP, cQ, cR int32
	var cS, cT, cU, cV, cW, af, cX, cY, ag, cZ, c0, K int32
	var eO int64
	var eP, eQ, eR, L, aZ, B, eS, eT, ah, c1 float64
	_, _, _ = db, di, dl
	c2 = m.G0
	b = c2 - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	a0 = m.G1
	c3 = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c3
	eO = *(*int64)(unsafe.Add(a, uint32(a0)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = eO
	if l3 == 0 {
		goto x
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ai < 0 {
		goto k
	}
	if ai == 0 {
		goto x
	}
	switch l2 {
	case 0:
		goto y
	case 1:
		goto z
	case 2:
		goto V
	default:
	}
W:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = w + 58443
	di = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto X
	}
	bd = w + 4790
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bd
	if l2 < 1 {
		goto Z
	}
	be = 2
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = be
	if l2 < 1 {
		goto ab
	}
	bf = w + 20997
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bf
	dj = m.G15
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	dl = m.Env.PyErr_Format(m, dk, w+99579, b)
	a = m.M
e:
	R = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if R == 0 {
		goto l
	}
	bg = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bg {
		goto l
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bh
	if bh != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
l:
	bi = m.G1
	Fn942(m, bi+58416, 1127, bi+1742)
	a = m.M
	K = 0
f:
	m.G0 = b + 96
	return K
b:
	if q == 0 {
		goto m
	}
	cP = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cP {
		goto m
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cQ
	if cQ != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
m:
	if s == 0 {
		goto n
	}
	cR = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cR {
		goto n
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cS
	if cS != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
n:
	if t == 0 {
		goto o
	}
	cT = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cT {
		goto o
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cU
	if cU != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
o:
	if p == 0 {
		goto p
	}
	cV = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cV {
		goto p
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cW
	if cW != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
p:
	af = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if af == 0 {
		goto q
	}
	cX = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < cX {
		goto q
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = cY
	if cY != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
q:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if ag == 0 {
		K = r
		goto f
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cZ {
		K = r
		goto f
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = c0
	if c0 != 0 {
		K = r
		goto f
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
	K = r
	goto f
c:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if ad == 0 {
		goto r
	}
	cI = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cI {
		goto r
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = cJ
	if cJ != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
r:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if ae == 0 {
		goto s
	}
	cK = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cK {
		goto s
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = cL
	if cL != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
s:
	if o == 0 {
		goto t
	}
	cM = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cM {
		goto t
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cN
	if cN != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
t:
	cO = m.G1
	Fn942(m, cO+58416, I, cO+1742)
	a = m.M
	p = F
	q = G
	r = 0
	s = H
	t = J
	goto b
A:
	cH = 0
	F = cH
	G = cD
	H = cE
	I = cF
	J = cG
	o = cH
	goto c
u:
	cC = 0
	cD = aX
	cE = cC
	cF = aY
	cG = cC
	goto A
B:
	if bl == 0 {
		goto ad
	}
	dm = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[2])))
	bm = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < bm {
		S = ao
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = bm + 1
	dn = m.G1
	do = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[2])))
	S = do
ae:
	i = m.Env.PyList_New(m, int32(6))
	a = m.M
	if i != 0 {
		goto af
	}
	aX = S
	aY = 1130
	goto u
ag:
	bj = 0
	bk = m.Env.PyObject_IsTrue(m, l)
	a = m.M
	if bj <= bk {
		bl = bk
		goto B
	}
	aX = bj
	aY = 1128
	goto u
g:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+80))
	bc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bc
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bc
	de = m.G9
	if l == de {
		goto C
	}
	df = m.G10
	if l == df {
		goto C
	}
	dg = m.G5
	if l != dg {
		goto ag
	}
C:
	dh = m.G9
	bl = base.B2i32(l == dh)
	goto B
x:
	switch l2 + -1 {
	case 0:
		am = 0
		goto D
	case 1:
		goto ah
	default:
		goto W
	}
k:
	O = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if O == 0 {
		goto e
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < a6 {
		goto e
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = a7
	if a7 != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	goto e
y:
	c4 = m.G1
	c5 = Fn1153(m, l3, l1+l2<<2, b+64, b+80, l2, ai, c4+58443)
	a = m.M
	if c5 < 0 {
		goto k
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if a3 != 0 {
		al = a3
		goto ai
	}
	c6 = m.G10
	a4 = *(*int32)(unsafe.Add(a, uint32(c6)))
	if 1073741823 < a4 {
		goto aj
	}
	c7 = m.G10
	*(*int32)(unsafe.Add(a, uint32(c7))) = a4 + 1
aj:
	a5 = m.G10
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = a5
	al = a5
ai:
	if l2 != 0 {
		l = al
		goto g
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if c8 != 0 {
		l = al
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	N = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = N + 58443
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = N + 5543
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = N + 100125
	c9 = m.G15
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	db = m.Env.PyErr_Format(m, da, N+99579, b+32)
	a = m.M
	goto k
z:
	ak = *(*int32)(unsafe.Add(a, uint32(l1)))
	a2 = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < a2 {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = a2 + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ak
	goto y
V:
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a1 = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < a1 {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = a1 + 1
al:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aj
	goto z
D:
	an = *(*int32)(unsafe.Add(a, uint32(l1)))
	a9 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < a9 {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = a9 + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = an
	if am != 0 {
		l = am
		goto g
	}
	dc = m.G10
	ba = *(*int32)(unsafe.Add(a, uint32(dc)))
	if 1073741823 < ba {
		goto an
	}
	dd = m.G10
	*(*int32)(unsafe.Add(a, uint32(dd))) = ba + 1
an:
	bb = m.G10
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bb
	l = bb
	goto g
ah:
	P = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a8 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < a8 {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = a8 + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = P
	am = P
	goto D
X:
	bd = w + 5543
	goto Y
Z:
	be = 1
	goto aa
ab:
	bf = w + 100125
	goto ac
v:
	bZ = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	ed = m.G34
	if bZ != ed {
		goto ap
	}
	eP = *(*float64)(unsafe.Add(a, uint32(Q)+8))
	L = eP
E:
	if base.F64_ne(L, float64(-1)) != 0 {
		goto F
	}
	ef = m.Env.PyErr_Occurred(m)
	a = m.M
	if ef == 0 {
		goto F
	}
	cD = d
	cE = c
	cF = 1137
	cG = f
	goto A
G:
	*(*int32)(unsafe.Add(a, uint32(bY))) = bV + 1
	ec = *(*int32)(unsafe.Add(a, uint32(bX)))
	d = bU
	c = bW
	f = ec
	goto v
ad:
	dM = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[3])))
	bD = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < bD {
		T = aA
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = bD + 1
	dN = m.G1
	dO = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[3])))
	T = dO
aq:
	j = m.Env.PyList_New(m, int32(6))
	a = m.M
	if j != 0 {
		goto ar
	}
	aX = T
	aY = 1134
	goto u
af:
	dp = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[4])))
	bn = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < bn {
		bo = ap
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = bn + 1
	dq = m.G1
	dr = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[4])))
	bo = dr
as:
	bp = *(*int32)(unsafe.Add(a, uint32(i)+12))
	*(*int32)(unsafe.Add(a, uint32(bp))) = bo
	ds = m.G1
	aq = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[5])))
	bq = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < bq {
		ar = bp
		br = aq
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = bq + 1
	dt = m.G1
	du = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[5])))
	dv = *(*int32)(unsafe.Add(a, uint32(i)+12))
	ar = dv
	br = du
at:
	*(*int32)(unsafe.Add(a, uint32(ar)+4)) = br
	dw = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[6])))
	bs = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < bs {
		at = ar
		bt = as
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = bs + 1
	dx = m.G1
	dy = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[6])))
	dz = *(*int32)(unsafe.Add(a, uint32(i)+12))
	at = dz
	bt = dy
au:
	*(*int32)(unsafe.Add(a, uint32(at)+8)) = bt
	dA = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[7])))
	bu = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < bu {
		av = at
		bv = au
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = bu + 1
	dB = m.G1
	dC = *(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[7])))
	dD = *(*int32)(unsafe.Add(a, uint32(i)+12))
	av = dD
	bv = dC
av:
	*(*int32)(unsafe.Add(a, uint32(av)+12)) = bv
	dE = m.G1
	aw = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[8])))
	bw = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < bw {
		ax = av
		bx = aw
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = bw + 1
	dF = m.G1
	dG = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[8])))
	dH = *(*int32)(unsafe.Add(a, uint32(i)+12))
	ax = dH
	bx = dG
aw:
	*(*int32)(unsafe.Add(a, uint32(ax)+16)) = bx
	dI = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[9])))
	by = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < by {
		bz = ax
		bA = ay
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = by + 1
	dJ = m.G1
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[9])))
	dL = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bz = dL
	bA = dK
ax:
	*(*int32)(unsafe.Add(a, uint32(bz)+20)) = bA
	bB = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[10])))
	bC = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741824 <= bC {
		d = S
		c = i
		f = az
		goto v
	}
	bU = S
	bV = bC
	bW = i
	bX = bB + 841852
	bY = az
	goto G
ar:
	dP = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(dP)+uint32(_consts[4])))
	bE = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < bE {
		bF = aB
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = bE + 1
	dQ = m.G1
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[4])))
	bF = dR
ay:
	bG = *(*int32)(unsafe.Add(a, uint32(j)+12))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bF
	dS = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(dS)+uint32(_consts[11])))
	bH = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < bH {
		aD = bG
		bI = aC
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = bH + 1
	dT = m.G1
	dU = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[11])))
	dV = *(*int32)(unsafe.Add(a, uint32(j)+12))
	aD = dV
	bI = dU
az:
	*(*int32)(unsafe.Add(a, uint32(aD)+4)) = bI
	dW = m.G1
	aE = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[12])))
	bJ = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < bJ {
		aF = aD
		bK = aE
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = bJ + 1
	dX = m.G1
	dY = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[12])))
	dZ = *(*int32)(unsafe.Add(a, uint32(j)+12))
	aF = dZ
	bK = dY
aA:
	*(*int32)(unsafe.Add(a, uint32(aF)+8)) = bK
	d0 = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(d0)+uint32(_consts[13])))
	bL = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < bL {
		aH = aF
		bM = aG
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = bL + 1
	d1 = m.G1
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)+uint32(_consts[13])))
	d3 = *(*int32)(unsafe.Add(a, uint32(j)+12))
	aH = d3
	bM = d2
aB:
	*(*int32)(unsafe.Add(a, uint32(aH)+12)) = bM
	d4 = m.G1
	aI = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[14])))
	bN = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < bN {
		aJ = aH
		bO = aI
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = bN + 1
	d5 = m.G1
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[14])))
	d7 = *(*int32)(unsafe.Add(a, uint32(j)+12))
	aJ = d7
	bO = d6
aC:
	*(*int32)(unsafe.Add(a, uint32(aJ)+16)) = bO
	d8 = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[15])))
	bP = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < bP {
		bQ = aJ
		bR = aK
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = bP + 1
	d9 = m.G1
	ea = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[15])))
	eb = *(*int32)(unsafe.Add(a, uint32(j)+12))
	bQ = eb
	bR = ea
aD:
	*(*int32)(unsafe.Add(a, uint32(bQ)+20)) = bR
	bS = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[16])))
	bT = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < bT {
		d = T
		c = j
		f = aL
		goto v
	}
	bU = T
	bV = bT
	bW = j
	bX = bS + 841856
	bY = aL
	goto G
ap:
	ee = m.G12
	if bZ == ee {
		eQ = m.Env.PyLong_AsDouble(m, Q)
		a = m.M
		L = eQ
		goto E
	}
	eR = Fn1304(m, Q)
	a = m.M
	L = eR
	goto E
F:
	aM = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aM {
		b1 = aM
		goto aE
	}
	b0 = aM + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = b0
	b1 = b0
aE:
	eg = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 1 <= eg {
		goto aF
	}
	W = 0
	aT = b1
	c1 = L
aG:
	if 1073741823 < aT {
		goto H
	}
	cm = aT + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cm
	if cm != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
H:
	A = m.Env.PyFloat_FromDouble(m, c1)
	a = m.M
	if A == 0 {
		goto I
	}
	eM = m.G1
	eN = *(*int32)(unsafe.Add(a, uint32(eM)+uint32(_consts[17])))
	cn = m.Env.PyObject_Format(m, A, eN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cn
	if cn != 0 {
		goto aH
	}
	Z = W
	aa = A
	ab = 1143
	ac = 0
aI:
	cA = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cA {
		F = Z
		G = d
		H = c
		I = ab
		J = f
		o = ac
		goto c
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = cB
	if cB != 0 {
		F = Z
		G = d
		H = c
		I = ab
		J = f
		o = ac
		goto c
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
	F = Z
	G = d
	H = c
	I = ab
	J = f
	o = ac
	goto c
a:
	Z = e
	aa = c
	ab = u
	ac = v
	goto aI
h:
	u = Y
	v = 0
	goto a
J:
	X = Fn1305(m, b+92, ct)
	a = m.M
	if X == 0 {
		Y = V
		goto h
	}
	aV = *(*int32)(unsafe.Add(a, uint32(b)+92))
	cu = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < cu {
		goto K
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = cv
	if cv != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
K:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	aW = *(*int32)(unsafe.Add(a, uint32(b)+64))
	cw = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < cw {
		goto L
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = cx
	if cx != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
L:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	cy = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cy {
		p = e
		q = d
		r = X
		s = c
		t = f
		goto b
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cz
	if cz != 0 {
		p = e
		q = d
		r = X
		s = c
		t = f
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	p = e
	q = d
	r = X
	s = c
	t = f
	goto b
aF:
	aN = 0
	C = aN
	aO = aN
	aZ = L
	b2 = aN
aJ:
	eh = *(*int32)(unsafe.Add(a, uint32(c)+12))
	e = *(*int32)(unsafe.Add(a, uint32(eh+aO)))
	b3 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < b3 {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = b3 + 1
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	if C == 0 {
		goto w
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < b4 {
		goto w
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = b5
	if b5 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
w:
	h = m.Env.PyFloat_FromDouble(m, base.F64_abs(aZ))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = h
	x = 0
	aP = 1139
	if h == x {
		u = aP
		v = x
		goto a
	}
	ei = m.G5
	if d == ei {
		goto M
	}
	ej = m.G5
	if h == ej {
		goto M
	}
	B = *(*float64)(unsafe.Add(a, uint32(h)+8))
	aQ = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 15 < uint32(aQ) {
		goto aL
	}
	ek = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if base.F64_lt(B, base.F64_convert_i32_s(ek*(1-aQ&3))) == 0 {
		goto i
	}
	n = h
	y = 0
d:
	ca = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ca {
		goto N
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cb
	if cb != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
N:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	g = m.Env.PyFloat_FromDouble(m, aZ)
	a = m.M
	if y != 0 {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = g
	V = 1140
	if g == 0 {
		u = V
		v = x
		goto a
	}
	et = m.G1
	eu = *(*int32)(unsafe.Add(a, uint32(et)+uint32(_consts[17])))
	cc = m.Env.PyObject_Format(m, g, eu)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cc
	if cc == 0 {
		u = V
		v = x
		goto a
	}
	cd = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cd {
		goto O
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ce
	if ce != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
O:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	aR = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ev = m.G14
	if aR != ev {
		goto aN
	}
	cf = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cf {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = cf + 1
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	ct = e
	goto J
aP:
	eL = *(*int32)(unsafe.Add(a, uint32(c)))
	W = e
	aT = eL
	c1 = ah
	goto aG
j:
	if D < 0 {
		Y = aP
		goto h
	}
	es = *(*int32)(unsafe.Add(a, uint32(b)+64))
	n = es
	y = base.B2i32(D == 0)
	goto d
M:
	eq = m.Env.PyObject_RichCompare(m, h, d, int32(0))
	a = m.M
	er = Fn1178(m, eq)
	a = m.M
	D = er
	goto j
i:
	n = h
	y = 1
	goto d
aL:
	if uint64(base.I64_reinterpret_f64(B)<<1) < 18437736874454810624 {
		goto aQ
	}
	if base.F64_lt(B, float64(0)) == 0 {
		goto i
	}
	n = h
	y = 0
	goto d
aQ:
	b6 = aQ & 3
	if base.F64_ge(B, float64(0)) == 0 {
		goto aR
	}
	if 1 < uint32(b6) {
		goto i
	}
	if base.F64_lt(B, float64(1.073741824e+09)) != 0 {
		n = h
		y = 0
		goto d
	}
aS:
	b7 = 0
	k = m.Env.PyObject_RichCompare(m, h, d, b7)
	a = m.M
	if k == b7 {
		Y = aP
		goto h
	}
	el = m.G9
	if k == el {
		goto P
	}
	em = m.G10
	if k == em {
		goto P
	}
	en = m.G5
	if k != en {
		goto aT
	}
P:
	eo = m.G9
	U = base.B2i32(k == eo)
aU:
	b8 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < b8 {
		D = U
		goto j
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = b9
	if b9 != 0 {
		D = U
		goto j
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	D = U
	goto j
aR:
	if b6 == 0 {
		n = h
		y = 0
		goto d
	}
	if base.F64_gt(B, float64(-1.073741824e+09)) != 0 {
		goto i
	}
	goto aS
aT:
	ep = m.Env.PyObject_IsTrue(m, k)
	a = m.M
	U = ep
	goto aU
aM:
	aS = 1141
	if g == 0 {
		u = aS
		v = x
		goto a
	}
	cg = m.Env.PyNumber_InPlaceTrueDivide(m, g, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cg
	if cg != 0 {
		goto aV
	}
	u = aS
	v = g
	goto a
aN:
	ew = m.G12
	if aR != ew {
		goto aW
	}
	ex = m.G12
	ey = *(*int32)(unsafe.Add(a, uint32(ex)+44))
	ez = m.T0[ey].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	E = ez
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = E
	if E != 0 {
		ct = E
		goto J
	}
	Y = V
	goto h
aW:
	eA = m.G34
	if aR == eA {
		eB = m.G34
		eC = *(*int32)(unsafe.Add(a, uint32(eB)+44))
		eD = m.T0[eC].(func(*base.Module, int32) int32)(m, e)
		a = m.M
		E = eD
		goto Q
	}
	eE = m.G1
	eF = *(*int32)(unsafe.Add(a, uint32(eE)+uint32(_consts[18])))
	eG = m.Env.PyObject_Format(m, e, eF)
	a = m.M
	E = eG
	goto Q
aV:
	ch = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ch {
		goto R
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ci
	if ci != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
R:
	z = *(*int32)(unsafe.Add(a, uint32(b)+64))
	eH = *(*int32)(unsafe.Add(a, uint32(z)+4))
	eI = m.G34
	if eH != eI {
		goto aX
	}
	eS = *(*float64)(unsafe.Add(a, uint32(z)+8))
	ah = eS
aY:
	if base.F64_ne(ah, float64(-1)) != 0 {
		goto aZ
	}
	eJ = m.Env.PyErr_Occurred(m)
	a = m.M
	if eJ != 0 {
		u = aS
		v = x
		goto a
	}
aZ:
	cj = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < cj {
		goto S
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = ck
	if ck != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
S:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	cl = b2 + 1
	eK = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if cl < eK {
		C = e
		aO = aO + 4
		aZ = ah
		b2 = cl
		goto aJ
	}
	goto aP
aX:
	eT = m.Env.PyFloat_AsDouble(m, z)
	a = m.M
	ah = eT
	goto aY
I:
	F = W
	G = d
	H = c
	I = 1143
	J = f
	o = 0
	goto c
aH:
	co = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < co {
		goto T
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = cp
	if cp != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
T:
	cq = Fn1305(m, b+64, f)
	a = m.M
	if cq == 0 {
		goto I
	}
	aU = *(*int32)(unsafe.Add(a, uint32(b)+64))
	cr = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < cr {
		goto U
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = cs
	if cs != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
U:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	p = W
	q = d
	r = cq
	s = c
	t = f
	goto b
}
func Fn1998(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aY, cS, b, aZ, Y, a0, as, a1, at, a2, au, a3, cT, cU, av, a4 int32
	var aw, a5, ax, a6, Z, cV, cW, cX, cY, cZ, a7, a8, ay, az, c0, aA int32
	var aB, x, y, c1, c2, c3, c4, a9, aC, g, c5, ba, aa, c6, aD, s int32
	var c7, bb, aE, bc, aF, bd, c8, z, i, j, be, c9, da, d, bf, bg int32
	var bh, db, bi, bj, bk, bl, bm, bn, dc, bo, dd, bp, de, bq, A, df int32
	var br, dg, aG, aH, t, l, dh, bs, di, dj, dk, dl, dm, aI, dn, bt int32
	var aJ, bu, do, bv, aK, bw, dp, dq, aL, aM, dr, aN, ds, J, bx, by int32
	var dt, du, dv, dw, dx, bz, dy, e, dz, dA, dB, dC, dD, dE, bA, bB int32
	var bC, bD, bE, bF, dF, bG, dG, bH, dH, dI, ab, dJ, bI, aO, bJ, bK int32
	var bL, aP, k, dK, bM, dL, bN, dM, dN, f, dO, K, bO, bP, dP, bQ int32
	var dQ, bR, dR, dS, c, dT, dU, dV, dW, bS, bT, dX, bU, dY, aQ, ac int32
	var bV, n, dZ, d0, aR, aS, bW, bX, bY, bZ, u, b0, B, b1, d1, v int32
	var b2, L, b3, b4, b5, b6, b7, b8, b9, ca, aT, cb, cc, cd, d2, aU int32
	var d3, ce, cf, d4, d5, aV, cg, aW, ad, ae, ch, N, O, P, Q, R int32
	var C, D, E, F, G, H, ci, af, cj, ck, cl, cm, S, cn, co, I int32
	var o, p, q, T, r, U, ag, cp, cq, ah, cr, cs, ai, ct, cu, cv int32
	var cw, cx, cy, cz, cA, cB, cC, d6, aX, aj, ak, cD, cE, w, h, al int32
	var cF, cG, am, cH, cI, an, cJ, cK, V, ao, d7, d8, d9, ap, cL, cM int32
	var aq, cN, cO, ar, cP, cQ, cR, W, X int32
	var ea, eb int64
	_, _ = cX, d9
	aY = 0
	cS = m.G0
	b = cS - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = 0
	aZ = m.G1
	ea = *(*int64)(unsafe.Add(a, uint32(aZ)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ea
	eb = *(*int64)(unsafe.Add(a, uint32(aZ)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = eb
	if l3 == aY {
		goto G
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if Y < 0 {
		goto c
	}
	if Y == 0 {
		goto G
	}
	a0 = l1 + l2<<2
	switch l2 {
	case 0:
		goto Y
	case 1:
		goto H
	case 2:
		goto I
	case 3:
		goto Z
	default:
	}
aa:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	Z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = Z + 27217
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = Z + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = Z + 20997
	cV = m.G15
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	cX = m.Env.PyErr_Format(m, cW, Z+99579, b)
	a = m.M
d:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if aq == 0 {
		goto j
	}
	cN = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < cN {
		goto j
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = cO
	if cO != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
j:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if ar == 0 {
		goto k
	}
	cP = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < cP {
		goto k
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = cQ
	if cQ != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
k:
	cR = m.G1
	Fn1806(m, cR+27194, 307, cR+1136)
	a = m.M
	W = 0
	X = b
e:
	m.G0 = X + 112
	return W
c:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if ap == 0 {
		goto d
	}
	cL = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < cL {
		goto d
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = cM
	if cM != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = V
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	ao = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ao + 27217
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ao + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ao + 20997
	d7 = m.G15
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	d9 = m.Env.PyErr_Format(m, d8, ao+99579, b+32)
	a = m.M
	goto c
ab:
	V = y + 2
	goto a
ac:
	V = y + 3
	goto a
ad:
	V = l2 + az
	goto a
f:
	aC = *(*int32)(unsafe.Add(a, uint32(b)+96))
	g = *(*int32)(unsafe.Add(a, uint32(b)+92))
	c5 = *(*int32)(unsafe.Add(a, uint32(b)+88))
	ba = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ba
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ba
	aa = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	c6 = *(*int32)(unsafe.Add(a, uint32(aa)+92))
	aD = c6
ae:
	s = *(*int32)(unsafe.Add(a, uint32(aD)))
	if s == 0 {
		goto af
	}
	c7 = m.G5
	if s != c7 {
		goto ag
	}
af:
	bb = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	if bb != 0 {
		aD = bb
		goto ae
	}
	aE = 0
	z = aE
	i = aE
	j = aE
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = g
	be = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < be {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = be + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c5
	c9 = m.G1
	da = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = g
	d = m.Env.PyObject_VectorcallMethod(m, da, b+64, int32(-2147483646), int32(0))
	a = m.M
	bf = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bf {
		goto J
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bg
	if bg != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
J:
	bh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bh
	db = m.G1
	if d == bh {
		goto aj
	}
	if i == 0 {
		goto l
	}
	bi = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bi {
		goto l
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bj
	if bj != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
l:
	if z == 0 {
		goto m
	}
	bk = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bk {
		goto m
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bl
	if bl != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
m:
	if j == 0 {
		goto n
	}
	bm = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bm {
		goto n
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bn
	if bn != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
n:
	dc = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[22])))
	dd = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	bp = *(*int32)(unsafe.Add(a, uint32(dd)+72))
	if bp == 0 {
		goto ak
	}
	de = m.T0[bp].(func(*base.Module, int32, int32) int32)(m, aC, bo)
	a = m.M
	e = de
al:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = e
	dz = m.G1
	if e != 0 {
		goto am
	}
	bJ = dz + 1136
an:
	bK = 0
	bL = bJ
ao:
	aP = 0
	I = d
	o = bK
	p = aP
	q = aP
	T = 313
	r = aP
	U = bL
g:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if ag == 0 {
		goto o
	}
	cp = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cp {
		goto o
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = cq
	if cq != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
o:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if ah == 0 {
		goto p
	}
	cr = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cr {
		goto p
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = cs
	if cs != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
p:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if ai == 0 {
		goto q
	}
	ct = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < ct {
		goto q
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = cu
	if cu != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
q:
	if o == 0 {
		goto r
	}
	cv = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cv {
		goto r
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cw
	if cw != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
r:
	if p == 0 {
		goto s
	}
	cx = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cx {
		goto s
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cy
	if cy != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
s:
	if q == 0 {
		goto t
	}
	cz = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cz {
		goto t
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cA
	if cA != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
t:
	if r == 0 {
		goto u
	}
	cB = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cB {
		goto u
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cC
	if cC != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
u:
	d6 = m.G1
	Fn1806(m, d6+27194, T, U)
	a = m.M
	aX = 0
	if I == aX {
		w = aX
		h = b
		goto v
	}
	aj = I
	ak = aX
ap:
	cD = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < cD {
		w = ak
		h = b
		goto v
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = cE
	if cE != 0 {
		w = ak
		h = b
		goto v
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
	w = ak
	h = b
v:
	al = *(*int32)(unsafe.Add(a, uint32(h)+88))
	if al == 0 {
		goto w
	}
	cF = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < cF {
		goto w
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = cG
	if cG != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
w:
	am = *(*int32)(unsafe.Add(a, uint32(h)+92))
	if am == 0 {
		goto x
	}
	cH = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < cH {
		goto x
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = cI
	if cI != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
x:
	an = *(*int32)(unsafe.Add(a, uint32(h)+96))
	if an == 0 {
		W = w
		X = h
		goto e
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < cJ {
		W = w
		X = h
		goto e
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = cK
	if cK != 0 {
		W = w
		X = h
		goto e
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
	W = w
	X = h
	goto e
K:
	a7 = 3
	a8 = l2 & a7
	if a8 == a7 {
		aB = l2
		goto aq
	}
	ay = b + 88 + l2<<2
	az = 0
ar:
	c0 = *(*int32)(unsafe.Add(a, uint32(ay)))
	if c0 == 0 {
		goto ad
	}
	aA = az + 1
	if a8^aA != 3 {
		ay = ay + 4
		az = aA
		goto ar
	}
	aB = l2 + aA
aq:
	if uint32(l2) < 3 {
		goto f
	}
	x = b + 88 + aB<<2
	y = aB
as:
	c1 = *(*int32)(unsafe.Add(a, uint32(x)))
	if c1 == 0 {
		V = y
		goto a
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(x+4)))
	if c2 != 0 {
		goto at
	}
	V = y + 1
	goto a
Y:
	cY = m.G1
	cZ = Fn1933(m, l3, a0, b+64, b+88, l2, Y, cY+27217)
	a = m.M
	if cZ < 0 {
		goto c
	}
	goto K
G:
	if l2 != 3 {
		goto aa
	}
	av = *(*int32)(unsafe.Add(a, uint32(l1)))
	a4 = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < a4 {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = a4 + 1
au:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = av
	aw = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a5 = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < a5 {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = a5 + 1
av:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aw
	ax = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	a6 = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < a6 {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = a6 + 1
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ax
	goto f
H:
	au = *(*int32)(unsafe.Add(a, uint32(l1)))
	a3 = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < a3 {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = a3 + 1
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = au
	cT = m.G1
	cU = Fn1933(m, l3, a0, b+64, b+88, l2, Y, cT+27217)
	a = m.M
	if cU < 0 {
		goto c
	}
	if 2 < uint32(l2) {
		goto f
	}
	goto K
I:
	at = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a2 = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < a2 {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = a2 + 1
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = at
	goto H
Z:
	as = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	a1 = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < a1 {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = a1 + 1
az:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = as
	goto I
at:
	c3 = *(*int32)(unsafe.Add(a, uint32(x+8)))
	if c3 == 0 {
		goto ab
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(x+12)))
	if c4 == 0 {
		goto ac
	}
	a9 = y + 4
	if a9 != 3 {
		x = x + 16
		y = a9
		goto as
	}
	goto f
ag:
	bc = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bc {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = bc + 1
aA:
	aF = *(*int32)(unsafe.Add(a, uint32(s)+4))
	bd = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < bd {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = bd + 1
aB:
	c8 = m.Env.PyException_GetTraceback(m, s)
	a = m.M
	z = s
	i = aF
	j = c8
	goto ah
y:
	ci = *(*int32)(unsafe.Add(a, uint32(aa)+92))
	af = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = z
	if af == 0 {
		goto z
	}
	cj = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < cj {
		goto z
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = ck
	if ck != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
z:
	if i == 0 {
		goto A
	}
	cl = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cl {
		goto A
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cm
	if cm != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
A:
	S = 0
	if j == S {
		I = S
		o = C
		p = D
		q = E
		T = F
		r = G
		U = H
		goto g
	}
	cn = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cn {
		I = S
		o = C
		p = D
		q = E
		T = F
		r = G
		U = H
		goto g
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = co
	if co != 0 {
		I = S
		o = C
		p = D
		q = E
		T = F
		r = G
		U = H
		goto g
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	I = S
	o = C
	p = D
	q = E
	T = F
	r = G
	U = H
	goto g
b:
	C = 0
	D = N
	E = O
	F = P
	G = Q
	H = R
	goto y
h:
	ch = 0
	N = ch
	O = ch
	P = ad
	Q = A
	R = ae
	goto b
L:
	aW = 0
	C = aW
	D = aW
	E = aW
	F = aG
	G = A
	H = aH
	goto y
B:
	dK = m.G1
	bM = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[23])))
	dL = *(*int32)(unsafe.Add(a, uint32(k)+4))
	bN = *(*int32)(unsafe.Add(a, uint32(dL)+72))
	if bN == 0 {
		goto aC
	}
	dM = m.T0[bN].(func(*base.Module, int32, int32) int32)(m, k, bM)
	a = m.M
	f = dM
aD:
	dO = m.G1
	K = 312
	if f != 0 {
		goto aE
	}
	N = k
	O = 0
	P = K
	Q = A
	R = dO + 1136
	goto b
ak:
	dy = m.Env.PyObject_GetAttr(m, aC, bo)
	a = m.M
	e = dy
	goto al
aj:
	bq = 309
	A = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = A
	df = m.G1
	br = *(*int32)(unsafe.Add(a, uint32(aa)+88))
	dg = m.G26
	if br == 0 {
		ad = bq
		ae = df + 1136
		goto h
	}
	if d != 0 {
		goto aF
	}
	aG = 309
aG:
	if d != 0 {
		goto aH
	}
	aH = db + 1136
aI:
	t = *(*int32)(unsafe.Add(a, uint32(br)+4))
	l = *(*int32)(unsafe.Add(a, uint32(dg)))
	if t == l {
		goto C
	}
	dh = *(*int32)(unsafe.Add(a, uint32(l)+4))
	bs = *(*int32)(unsafe.Add(a, uint32(dh)+84))
	if bs&67108864 == 0 {
		goto aJ
	}
	di = Fn1946(m, t, l)
	a = m.M
	aL = di
M:
	if aL == 0 {
		goto L
	}
C:
	aM = m.G1
	Fn1806(m, aM+27194, aG, aH)
	a = m.M
	Fn1943(m, aa, b+108, b+104, b+100)
	a = m.M
	dr = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[24])))
	aN = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[25])))
	ds = *(*int32)(unsafe.Add(a, uint32(aN)+12))
	J = m.Env.X_PyDict_GetItem_KnownHash(m, dr, aN, ds)
	a = m.M
	if J == 0 {
		goto aK
	}
	bx = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bx {
		k = J
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = bx + 1
	k = J
	goto B
aF:
	aG = 0
	goto aG
aH:
	aH = 0
	goto aI
aJ:
	dj = *(*int32)(unsafe.Add(a, uint32(t)+4))
	dk = *(*int32)(unsafe.Add(a, uint32(dj)+84))
	if -1 < dk {
		goto i
	}
	if -1 < bs {
		goto i
	}
	dl = *(*int32)(unsafe.Add(a, uint32(t)+84))
	if dl&1073741824 == 0 {
		goto i
	}
	dm = int32(*(*uint8)(unsafe.Add(a, uint32(l)+87)))
	if dm&64 == 0 {
		goto i
	}
	aI = *(*int32)(unsafe.Add(a, uint32(t)+172))
	if aI == 0 {
		goto aL
	}
	dn = m.G1
	bt = *(*int32)(unsafe.Add(a, uint32(aI)+8))
	if 1 <= bt {
		goto aM
	}
	ad = bq
	ae = dn + 1136
	goto h
i:
	dq = m.Env.PyErr_GivenExceptionMatches(m, t, l)
	a = m.M
	aL = dq
	goto M
aL:
	aK = t
aN:
	if aK == 0 {
		goto aO
	}
	bw = *(*int32)(unsafe.Add(a, uint32(aK)+128))
	if bw != l {
		aK = bw
		goto aN
	}
	goto C
aM:
	aJ = aI + 16
	bu = bt
aP:
	do = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if do == l {
		goto C
	}
	bv = bu + -1
	if bv != 0 {
		aJ = aJ + 4
		bu = bv
		goto aP
	}
	goto L
aO:
	dp = m.G21
	aL = base.B2i32(l == dp)
	goto M
aK:
	by = m.Env.PyErr_Occurred(m)
	a = m.M
	if by == 0 {
		goto N
	}
	dt = m.G1
	du = m.G18
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	dw = m.Env.PyErr_GivenExceptionMatches(m, by, dv)
	a = m.M
	if dw != 0 {
		goto aQ
	}
	ad = 312
	ae = dt + 1136
	goto h
N:
	dx = m.G1
	bz = Fn1809(m, aN)
	a = m.M
	if bz != 0 {
		k = bz
		goto B
	}
	ad = 312
	ae = dx + 1136
	goto h
aQ:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto N
am:
	dA = m.G9
	if e == dA {
		goto O
	}
	dB = m.G10
	if e == dB {
		goto O
	}
	dC = m.G5
	if e != dC {
		goto aR
	}
O:
	dD = m.G9
	bC = base.B2i32(e == dD)
aS:
	bD = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bD {
		goto P
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bE
	if bE != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
P:
	bF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bF
	if bC == bF {
		goto aT
	}
	dF = m.G1
	bG = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[26])))
	dG = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bH = *(*int32)(unsafe.Add(a, uint32(dG)+72))
	if bH == 0 {
		goto aU
	}
	dH = m.T0[bH].(func(*base.Module, int32, int32) int32)(m, d, bG)
	a = m.M
	ab = dH
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ab
	dJ = m.G1
	if ab != 0 {
		goto aW
	}
	bJ = dJ + 1136
	goto an
aR:
	dE = m.G1
	bA = 0
	bB = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if bA <= bB {
		bC = bB
		goto aS
	}
	bK = bA
	bL = dE + 1136
	goto ao
D:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	aj = d
	ak = aO
	goto ap
aT:
	bI = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bI {
		aO = d
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bI + 1
	aO = d
	goto D
aU:
	dI = m.Env.PyObject_GetAttr(m, d, bG)
	a = m.M
	ab = dI
	goto aV
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	aO = ab
	goto D
aC:
	dN = m.Env.PyObject_GetAttr(m, k, bM)
	a = m.M
	f = dN
	goto aD
aE:
	bO = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bO {
		goto Q
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bP
	if bP != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
Q:
	dP = m.G1
	bQ = *(*int32)(unsafe.Add(a, uint32(dP)+uint32(_consts[21])))
	dQ = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bR = *(*int32)(unsafe.Add(a, uint32(dQ)+72))
	if bR == 0 {
		goto aX
	}
	dR = m.T0[bR].(func(*base.Module, int32, int32) int32)(m, g, bQ)
	a = m.M
	c = dR
aY:
	dT = m.G1
	if c != 0 {
		goto aZ
	}
	N = 0
	O = f
	P = K
	Q = A
	R = dT + 1136
	goto b
aX:
	dS = m.Env.PyObject_GetAttr(m, g, bQ)
	a = m.M
	c = dS
	goto aY
aZ:
	dU = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dV = m.G31
	if dU != dV {
		goto R
	}
	dW = m.Env.PyUnstable_Object_IsUniquelyReferenced(m, c)
	a = m.M
	if dW == 0 {
		goto R
	}
	bS = *(*int32)(unsafe.Add(a, uint32(c)))
	if bS <= 1073741823 {
		goto a0
	}
	n = c
E:
	dZ = *(*int32)(unsafe.Add(a, uint32(f)+4))
	d0 = m.G23
	if dZ == d0 {
		goto a1
	}
	u = 0
	b0 = -2147483648
	B = f
	b1 = b + 68
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = u
	d1 = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(d1)+uint32(_consts[27])))
	if v != 0 {
		goto a3
	}
	cb = u
	cc = B
	cd = n
a4:
	d2 = m.G1
	C = cb
	D = 0
	E = cc
	F = K
	G = cd
	H = d2 + 1136
	goto y
S:
	if 1073741823 < aQ {
		n = ac
		goto E
	}
	bV = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bV
	if bV != 0 {
		n = ac
		goto E
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	n = ac
	goto E
R:
	dX = m.G1
	bU = m.Env.PySequence_List(m, c)
	a = m.M
	if bU != 0 {
		goto a5
	}
	N = c
	O = f
	P = K
	Q = A
	R = dX + 1136
	goto b
a0:
	bT = bS + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = bT
	aQ = bT
	ac = c
	goto S
a5:
	dY = *(*int32)(unsafe.Add(a, uint32(c)))
	aQ = dY
	ac = bU
	goto S
a1:
	aR = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aS = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bW = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < bW {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = bW + 1
a6:
	bX = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < bX {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = bX + 1
a7:
	bY = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bY {
		goto T
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bZ
	if bZ != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
T:
	u = aS
	b0 = 1
	B = aR
	b1 = b + 64
	goto a2
a8:
	aU = 0
	Fn1843(m, L, aU, aU)
	a = m.M
	d3 = m.G1
	ce = *(*int32)(unsafe.Add(a, uint32(L)))
	if ce <= 1073741823 {
		goto a9
	}
	aV = d3 + 1136
U:
	cg = 0
	N = aU
	O = cg
	P = K
	Q = cg
	R = aV
	goto b
a3:
	b2 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < b2 {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = b2 + 1
ba:
	L = m.Env.PyObject_Vectorcall(m, B, b1, b0, v)
	a = m.M
	if u == 0 {
		goto F
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < b3 {
		goto F
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = b4
	if b4 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
F:
	b5 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < b5 {
		goto V
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = b6
	if b6 != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
V:
	b7 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < b7 {
		goto W
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = b8
	if b8 != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
W:
	b9 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < b9 {
		goto X
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = ca
	if ca != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
X:
	if L != 0 {
		goto a8
	}
	aT = 0
	cb = aT
	cc = aT
	cd = aT
	goto a4
a9:
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = cf
	d4 = m.G1
	if cf != 0 {
		aV = d4 + 1136
		goto U
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	d5 = m.G1
	aV = d5 + 1136
	goto U
}
func Fn2544(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aT, da, b, W, aq, ar, aU, as, aV, at, db, dc, aW, dd, aX, de int32
	var aY, v, aZ, df, a0, dg, a1, w, a2, dh, a3, di, a4, x, a5, dj int32
	var a6, dk, a7, y, a8, dl, a9, dm, ba, z, dn, au, do, bb, X, Y int32
	var g, av, bc, aw, bd, dp, p, dq, be, bf, dr, bg, ds, dt, bh, ax int32
	var du, dv, bi, Z, dw, dx, dy, bj, dz, ay, dA, A, bk, bl, dB, dC int32
	var dD, bm, d, dE, bn, dF, bo, dG, dH, e, bp, bq, dI, dJ, az, aA int32
	var br, bs, bt, bu, i, bv, q, bw, dK, dL, aB, dM, dN, j, bx, aa int32
	var by, bz, bA, bB, bC, bD, bE, bF, bG, bH, bI, dO, dP, aC, dQ, dR int32
	var r, dS, dT, bJ, B, C, D, E, F, G, H, I, J, bK, dU, aD int32
	var dV, K, bL, bM, dW, dX, dY, bN, c, bO, dZ, aE, d0, L, bP, bQ int32
	var d1, d2, d3, bR, f, d4, d5, aF, aG, bS, bT, bU, bV, bW, s, k int32
	var bX, bY, d6, l, bZ, t, b0, b1, b2, b3, b4, b5, b6, b7, b8, d7 int32
	var d8, aH, aI, b9, ca, cb, cc, cd, u, n, ce, cf, d9, o, cg, ch int32
	var ci, cj, ck, cl, cm, cn, co, cp, aJ, cq, cr, cs, N, aK, aL, aM int32
	var ct, cu, O, cv, cw, aN, aO, P, aP, aQ, aR, cx, cy, Q, R, S int32
	var T, cz, cA, cB, cC, cD, cE, h, cF, U, ab, cG, cH, ac, cI, cJ int32
	var ad, cK, cL, ae, cM, cN, af, cO, cP, ag, cQ, cR, ah, cS, cT, cU int32
	var ai, ea, eb, ec, aj, cV, cW, ak, cX, cY, al, cZ, c0, am, c1, c2 int32
	var an, c3, c4, ao, c5, c6, ap, c7, c8, c9, V int32
	var aS, ed, ee, ef, eg int64
	_, _ = dy, ec
	aT = 0
	da = m.G0
	b = da - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aT
	aS = 0
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aS
	W = m.G1
	ed = *(*int64)(unsafe.Add(a, uint32(W)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ed
	ee = *(*int64)(unsafe.Add(a, uint32(W)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ee
	ef = *(*int64)(unsafe.Add(a, uint32(W)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ef
	eg = *(*int64)(unsafe.Add(a, uint32(W)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = eg
	if l3 == aT {
		goto y
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aq < 0 {
		goto e
	}
	if aq == 0 {
		goto y
	}
	switch l2 {
	case 0:
		goto z
	case 1:
		goto A
	case 2:
		goto ab
	default:
	}
ac:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	Z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = Z + 36995
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = Z + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = Z + 20997
	dw = m.G15
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	dy = m.Env.PyErr_Format(m, dx, Z+99579, b)
	a = m.M
c:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if ak == 0 {
		goto f
	}
	cX = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < cX {
		goto f
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = cY
	if cY != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
f:
	al = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if al == 0 {
		goto g
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < cZ {
		goto g
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = c0
	if c0 != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
g:
	am = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if am == 0 {
		goto h
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < c1 {
		goto h
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = c2
	if c2 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
h:
	an = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if an == 0 {
		goto i
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < c3 {
		goto i
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = c4
	if c4 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
i:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if ao == 0 {
		goto j
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < c5 {
		goto j
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = c6
	if c6 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
j:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if ap == 0 {
		goto k
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < c7 {
		goto k
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = c8
	if c8 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
k:
	c9 = m.G1
	Fn2362(m, c9+36969, 2549, c9+2486)
	a = m.M
	V = 0
d:
	m.G0 = b + 128
	return V
e:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if aj == 0 {
		goto c
	}
	cV = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < cV {
		goto c
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = cW
	if cW != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
	goto c
B:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = cU
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	ai = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ai + 36995
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ai + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ai + 20997
	ea = m.G15
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	ec = m.Env.PyErr_Format(m, eb, ai+99579, b+32)
	a = m.M
	goto e
C:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if ab == 0 {
		goto l
	}
	cG = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cG {
		goto l
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = cH
	if cH != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
l:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if ac == 0 {
		goto m
	}
	cI = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cI {
		goto m
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = cJ
	if cJ != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
m:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ad == 0 {
		goto n
	}
	cK = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cK {
		goto n
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = cL
	if cL != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
n:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ae == 0 {
		goto o
	}
	cM = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cM {
		goto o
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = cN
	if cN != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
o:
	af = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if af == 0 {
		goto p
	}
	cO = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < cO {
		goto p
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = cP
	if cP != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
p:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if ag == 0 {
		goto q
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cQ {
		goto q
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = cR
	if cR != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
q:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if ah == 0 {
		V = U
		goto d
	}
	cS = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cS {
		V = U
		goto d
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = cT
	if cT != 0 {
		V = U
		goto d
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
	V = U
	goto d
a:
	cF = m.G1
	Fn2362(m, cF+36969, h, cF+2486)
	a = m.M
	U = 0
	goto C
D:
	if S == 0 {
		goto r
	}
	cz = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cz {
		goto r
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = cA
	if cA != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
r:
	if R == 0 {
		goto s
	}
	cB = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < cB {
		goto s
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = cC
	if cC != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
s:
	if Q == 0 {
		h = T
		goto a
	}
	cD = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < cD {
		h = T
		goto a
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = cE
	if cE != 0 {
		h = T
		goto a
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	h = T
	goto a
t:
	cx = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < cx {
		goto E
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = cy
	if cy != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
E:
	Q = aO
	R = aQ
	S = aP
	T = aR
	goto D
F:
	aN = 0
	aO = aN
	P = cv
	aP = aN
	aQ = aN
	aR = cw
	goto t
G:
	cv = c
	cw = 2598
	goto F
H:
	if N == 0 {
		goto u
	}
	ct = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ct {
		goto u
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = cu
	if cu != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
u:
	O = 0
	if aK == O {
		Q = O
		R = O
		S = aL
		T = aM
		goto D
	}
	aO = O
	P = aK
	aP = aL
	aQ = O
	aR = aM
	goto t
b:
	bK = m.G1
	dU = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[32])))
	aD = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[33])))
	dV = *(*int32)(unsafe.Add(a, uint32(aD)+12))
	K = m.Env.X_PyDict_GetItem_KnownHash(m, dU, aD, dV)
	a = m.M
	if K == 0 {
		goto ad
	}
	bL = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bL {
		c = K
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = bL + 1
	c = K
I:
	bO = m.G1
	dZ = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[32])))
	aE = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[33])))
	d0 = *(*int32)(unsafe.Add(a, uint32(aE)+12))
	L = m.Env.X_PyDict_GetItem_KnownHash(m, dZ, aE, d0)
	a = m.M
	if L == 0 {
		goto ae
	}
	bP = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bP {
		f = L
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = bP + 1
	f = L
J:
	d4 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	d5 = m.G23
	if d4 == d5 {
		goto af
	}
	bW = -2147483648
	s = f
	k = 0
	bX = I
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = H
	bY = m.G1
	d6 = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = d6
	l = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[35])))
	if l == 0 {
		b7 = s
		b8 = k
		goto ah
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bZ {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = bZ + 1
ai:
	t = m.Env.PyObject_Vectorcall(m, s, bX, bW, l)
	a = m.M
	if k == 0 {
		goto v
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < b0 {
		goto v
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = b1
	if b1 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
v:
	b2 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < b2 {
		goto K
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = b3
	if b3 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
K:
	b4 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < b4 {
		goto L
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = b5
	if b5 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
L:
	if t != 0 {
		goto aj
	}
	b6 = 0
	b7 = b6
	b8 = b6
ah:
	aO = b7
	P = c
	aP = 0
	aQ = b8
	aR = 2598
	goto t
M:
	dQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = dQ
	if 1073741823 < aC {
		goto ak
	}
	dR = m.G5
	*(*int32)(unsafe.Add(a, uint32(dR))) = aC + 1
ak:
	r = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = r
	dS = *(*int32)(unsafe.Add(a, uint32(b)+64))
	dT = *(*int32)(unsafe.Add(a, uint32(b)+68))
	bJ = b + 96 | 4
	B = r
	C = r
	D = r
	E = r
	F = r
	G = dT
	H = dS
	I = bJ
	J = bJ
	goto b
N:
	dO = m.G5
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	aC = dP
	goto M
al:
	bj = m.G1
	dz = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[32])))
	ay = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[36])))
	dA = *(*int32)(unsafe.Add(a, uint32(ay)+12))
	A = m.Env.X_PyDict_GetItem_KnownHash(m, dz, ay, dA)
	a = m.M
	if A == 0 {
		goto am
	}
	bk = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bk {
		d = A
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = bk + 1
	d = A
O:
	dE = m.G1
	bn = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[37])))
	dF = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bo = *(*int32)(unsafe.Add(a, uint32(dF)+72))
	if bo == 0 {
		goto an
	}
	dG = m.T0[bo].(func(*base.Module, int32, int32) int32)(m, d, bn)
	a = m.M
	e = dG
ao:
	if e != 0 {
		goto ap
	}
	cv = d
	cw = 2590
	goto F
y:
	if l2 != 2 {
		goto ac
	}
	av = *(*int32)(unsafe.Add(a, uint32(l1)))
	bc = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < bc {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = bc + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = av
	aw = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bd = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < bd {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = bd + 1
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aw
	dp = m.G5
	p = *(*int32)(unsafe.Add(a, uint32(dp)))
	if p < 1073741824 {
		goto as
	}
	dq = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = dq
at:
	bf = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bf
	dr = *(*int32)(unsafe.Add(a, uint32(bf)))
	ax = dr
au:
	du = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = du
	if 1073741823 < ax {
		goto N
	}
	dv = m.G5
	bi = ax + 1
	*(*int32)(unsafe.Add(a, uint32(dv))) = bi
	aC = bi
	goto M
z:
	at = 0
	db = m.G1
	dc = Fn2467(m, l3, l1+l2<<2, b+96, at, b+64, l2, aq, db+36995, at)
	a = m.M
	if dc < at {
		goto e
	}
	aW = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aW != 0 {
		v = aW
		goto av
	}
	dd = m.G5
	aX = *(*int32)(unsafe.Add(a, uint32(dd)))
	if 1073741823 < aX {
		goto aw
	}
	de = m.G5
	*(*int32)(unsafe.Add(a, uint32(de))) = aX + 1
aw:
	aY = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aY
	v = aY
av:
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aZ != 0 {
		w = aZ
		goto ax
	}
	df = m.G5
	a0 = *(*int32)(unsafe.Add(a, uint32(df)))
	if 1073741823 < a0 {
		goto ay
	}
	dg = m.G5
	*(*int32)(unsafe.Add(a, uint32(dg))) = a0 + 1
ay:
	a1 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = a1
	w = a1
ax:
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if a2 != 0 {
		x = a2
		goto az
	}
	dh = m.G5
	a3 = *(*int32)(unsafe.Add(a, uint32(dh)))
	if 1073741823 < a3 {
		goto aA
	}
	di = m.G5
	*(*int32)(unsafe.Add(a, uint32(di))) = a3 + 1
aA:
	a4 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = a4
	x = a4
az:
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if a5 != 0 {
		y = a5
		goto aB
	}
	dj = m.G5
	a6 = *(*int32)(unsafe.Add(a, uint32(dj)))
	if 1073741823 < a6 {
		goto aC
	}
	dk = m.G5
	*(*int32)(unsafe.Add(a, uint32(dk))) = a6 + 1
aC:
	a7 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = a7
	y = a7
aB:
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if a8 != 0 {
		z = a8
		goto aD
	}
	dl = m.G5
	a9 = *(*int32)(unsafe.Add(a, uint32(dl)))
	if 1073741823 < a9 {
		goto aE
	}
	dm = m.G5
	*(*int32)(unsafe.Add(a, uint32(dm))) = a9 + 1
aE:
	ba = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ba
	z = ba
aD:
	if 1 < uint32(l2) {
		goto P
	}
	dn = *(*int32)(unsafe.Add(a, uint32(b+64+l2<<2)))
	if dn == 0 {
		cU = l2
		goto B
	}
	au = l2 + 1
	if au == 2 {
		goto P
	}
	do = *(*int32)(unsafe.Add(a, uint32(b+64+au<<2)))
	if do == 0 {
		cU = au
		goto B
	}
P:
	bb = m.G5
	X = *(*int32)(unsafe.Add(a, uint32(b)+68))
	Y = *(*int32)(unsafe.Add(a, uint32(b)+64))
	g = b + 96 | 4
	if v != bb {
		goto al
	}
	B = bb
	C = w
	D = x
	E = y
	F = z
	G = X
	H = Y
	I = g
	J = g
	goto b
A:
	as = *(*int32)(unsafe.Add(a, uint32(l1)))
	aV = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < aV {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = aV + 1
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = as
	goto z
ab:
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aU = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < aU {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = aU + 1
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ar
	goto A
aH:
	bg = m.G5
	*(*int32)(unsafe.Add(a, uint32(bg))) = p + 2
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bg
	if p < 1073741822 {
		goto aI
	}
	ds = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ds
	goto N
as:
	be = m.G5
	*(*int32)(unsafe.Add(a, uint32(be))) = p + 1
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = be
	if p != 1073741823 {
		goto aH
	}
	goto at
aI:
	dt = m.G5
	bh = p + 3
	*(*int32)(unsafe.Add(a, uint32(dt))) = bh
	ax = bh
	goto au
am:
	bl = m.Env.PyErr_Occurred(m)
	a = m.M
	if bl == 0 {
		goto Q
	}
	dB = m.G18
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	dD = m.Env.PyErr_GivenExceptionMatches(m, bl, dC)
	a = m.M
	if dD != 0 {
		goto aJ
	}
	h = 2590
	goto a
Q:
	bm = Fn2378(m, ay)
	a = m.M
	if bm != 0 {
		d = bm
		goto O
	}
	h = 2590
	goto a
aJ:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto Q
an:
	dH = m.Env.PyObject_GetAttr(m, d, bn)
	a = m.M
	e = dH
	goto ao
ap:
	bp = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bp {
		goto R
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bq
	if bq != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
R:
	dI = *(*int32)(unsafe.Add(a, uint32(e)+4))
	dJ = m.G23
	if dI == dJ {
		goto aK
	}
	i = 0
	bv = b + 96 | 4
	q = e
	bw = -2147483646
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = i
	dK = m.G48
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = dL
	aB = m.G1
	dM = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = dM
	dN = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = dN
	j = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[40])))
	if j == 0 {
		bF = i
		bG = q
		goto aM
	}
	bx = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bx {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = bx + 1
aN:
	aa = m.Env.PyObject_Vectorcall(m, q, bv, bw, j)
	a = m.M
	if i == 0 {
		goto w
	}
	by = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < by {
		goto w
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bz
	if bz != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
w:
	bA = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bA {
		goto S
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bB
	if bB != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
S:
	bC = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bC {
		goto T
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bD
	if bD != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
T:
	if aa != 0 {
		goto aO
	}
	bE = 0
	bF = bE
	bG = bE
aM:
	N = bF
	aK = 0
	aL = bG
	aM = 2590
	goto H
aK:
	az = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aA = *(*int32)(unsafe.Add(a, uint32(e)+12))
	br = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < br {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = br + 1
aP:
	bs = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < bs {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = bs + 1
aQ:
	bt = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bt {
		goto U
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bu
	if bu != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
U:
	i = aA
	bv = b + 96
	q = az
	bw = 3
	goto aL
aO:
	bH = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < bH {
		B = v
		C = w
		D = x
		E = y
		F = z
		G = X
		H = Y
		I = g
		J = g
		goto b
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = bI
	if bI != 0 {
		B = v
		C = w
		D = x
		E = y
		F = z
		G = X
		H = Y
		I = g
		J = g
		goto b
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
	B = v
	C = w
	D = x
	E = y
	F = z
	G = X
	H = Y
	I = g
	J = g
	goto b
ad:
	bM = m.Env.PyErr_Occurred(m)
	a = m.M
	if bM == 0 {
		goto V
	}
	dW = m.G18
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	dY = m.Env.PyErr_GivenExceptionMatches(m, bM, dX)
	a = m.M
	if dY != 0 {
		goto aR
	}
	h = 2596
	goto a
V:
	bN = Fn2378(m, aD)
	a = m.M
	if bN != 0 {
		c = bN
		goto I
	}
	h = 2596
	goto a
aR:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto V
ae:
	bQ = m.Env.PyErr_Occurred(m)
	a = m.M
	if bQ == 0 {
		goto aS
	}
	d1 = m.G18
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	d3 = m.Env.PyErr_GivenExceptionMatches(m, bQ, d2)
	a = m.M
	if d3 == 0 {
		goto G
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aS:
	bR = Fn2378(m, aE)
	a = m.M
	if bR == 0 {
		goto G
	}
	f = bR
	goto J
af:
	aF = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aG = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bS = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < bS {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = bS + 1
aT:
	bT = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < bT {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = bT + 1
aU:
	bU = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bU {
		goto W
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bV
	if bV != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
W:
	bW = 1
	s = aF
	k = aG
	bX = b + 96
	goto ag
aj:
	d7 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d8 = m.G23
	if d7 == d8 {
		goto aV
	}
	cd = -2147483648
	u = c
	n = 0
	ce = J
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = t
	cf = m.G1
	d9 = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = d9
	o = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[42])))
	if o == 0 {
		cq = t
		cr = u
		cs = n
		goto aX
	}
	cg = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cg {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = cg + 1
aY:
	ch = m.Env.PyObject_Vectorcall(m, u, ce, cd, o)
	a = m.M
	if n == 0 {
		goto x
	}
	ci = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ci {
		goto x
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cj
	if cj != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
x:
	ck = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ck {
		goto X
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cl
	if cl != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
X:
	cm = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cm {
		goto Y
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cn
	if cn != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
Y:
	co = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < co {
		goto Z
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cp
	if cp != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
Z:
	if ch != 0 {
		U = ch
		goto C
	}
	aJ = 0
	cq = aJ
	cr = aJ
	cs = aJ
aX:
	N = cq
	aK = cr
	aL = cs
	aM = 2596
	goto H
aV:
	aH = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aI = *(*int32)(unsafe.Add(a, uint32(c)+12))
	b9 = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < b9 {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = b9 + 1
aZ:
	ca = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < ca {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = ca + 1
a0:
	cb = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cb {
		goto aa
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cc
	if cc != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aa:
	cd = 1
	u = aH
	n = aI
	ce = b + 96
	goto aW
}
func Fn4897(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ae, af, e, A, ag, B, j, C, D, E, F, ah, ai, G, H, aj int32
	var o, I, J, ak, f, b, al, d, am, an, ao, h, p, q, K, L int32
	var r, s, N, t, ap, u, O, aq, P, v, Q, w, x, R, S, y int32
	var T, ar, c, k, as, at, U, l, i, V, W, X, au, Y, av, n int32
	var Z, aa, z, aw, ab, ax, ay, az, ac, ad, aA, g int32
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+60)))
	af = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(af)
	if ae == 0 {
		goto i
	}
	Fn4899(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
j:
	g = -1
b:
	return g
i:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if e == 0 {
		goto k
	}
	A = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < A {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = A + 1
l:
	ag = Fn4913(m, e)
	a = m.M
	B = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = B
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if j == B {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	C = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < C {
		goto c
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = D
	if D != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
c:
	E = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < E {
		goto f
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = F
	if F != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
f:
	if ag != 0 {
		goto m
	}
k:
	ah = m.G28
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	m.Env.PyErr_SetNone(m, ai)
	a = m.M
m:
	G = 0
	H = 1
	aj = Fn4902(m, l0, G, l1, H)
	a = m.M
	switch aj + H {
	case 0:
		goto n
	case 1:
		goto o
	default:
	}
	av = *(*int32)(unsafe.Add(a, uint32(l1)))
	n = av
p:
	Z = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < Z {
		goto g
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aa
	if aa != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
g:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
	z = m.G1
	aw = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[43])))
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[44])))
	ay = m.G6
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	if ab == aw {
		goto q
	}
	ac = 7935
r:
	if ab == ax {
		goto s
	}
	ad = ac
t:
	m.Env.PyErr_SetString(m, az, z+ad)
	a = m.M
	aA = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(aA)
	goto j
o:
	X = *(*int32)(unsafe.Add(a, uint32(l1)))
	au = m.G5
	if X != au {
		n = X
		goto p
	}
	Y = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(Y)
	return Y
n:
	o = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	I = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(I)
	J = *(*int32)(unsafe.Add(a, uint32(o)+88))
	if J == I {
		g = G
		goto b
	}
	ak = m.G28
	f = *(*int32)(unsafe.Add(a, uint32(ak)))
	b = *(*int32)(unsafe.Add(a, uint32(J)+4))
	al = m.G27
	if b == f {
		goto d
	}
	d = *(*int32)(unsafe.Add(a, uint32(al)))
	if b == d {
		goto d
	}
	am = *(*int32)(unsafe.Add(a, uint32(b)+4))
	an = *(*int32)(unsafe.Add(a, uint32(am)+84))
	if -1 < an {
		goto h
	}
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if ao&64 == 0 {
		goto h
	}
	if f == 0 {
		goto u
	}
	h = 1
	if b == f {
		c = h
		goto a
	}
	if b == d {
		c = h
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if p != 0 {
		goto v
	}
	q = b
w:
	if q == 0 {
		goto x
	}
	K = *(*int32)(unsafe.Add(a, uint32(q)+128))
	if K != f {
		q = K
		goto w
	}
	c = h
a:
	k = c
e:
	U = k
y:
	if U == 0 {
		g = -1
		goto b
	}
d:
	l = *(*int32)(unsafe.Add(a, uint32(o)+88))
	i = 0
	*(*int32)(unsafe.Add(a, uint32(o)+88)) = i
	if l == i {
		g = i
		goto b
	}
	V = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < V {
		g = i
		goto b
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = W
	if W != 0 {
		g = i
		goto b
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	return 0
h:
	as = m.Env.PyErr_GivenExceptionMatches(m, b, f)
	a = m.M
	if as != 0 {
		goto d
	}
	at = m.Env.PyErr_GivenExceptionMatches(m, b, d)
	a = m.M
	U = at
	goto y
u:
	P = 1
	if b == d {
		c = P
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if v == 0 {
		goto z
	}
	Q = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if 1 <= Q {
		goto A
	}
	k = 0
	goto e
x:
	ap = m.G21
	if f == ap {
		c = h
		goto a
	}
	u = b
B:
	if u == 0 {
		goto C
	}
	O = *(*int32)(unsafe.Add(a, uint32(u)+128))
	if O != d {
		u = O
		goto B
	}
	c = h
	goto a
v:
	L = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if !(1 <= L) {
		k = 0
		goto e
	}
	r = p + 16
	s = L + -1
D:
	N = *(*int32)(unsafe.Add(a, uint32(r)))
	t = base.B2i32(N == f) | base.B2i32(N == d)
	if t != 0 {
		c = t
		goto a
	}
	if s != 0 {
		r = r + 4
		s = s + -1
		goto D
	}
	c = t
	goto a
C:
	aq = m.G21
	k = base.B2i32(d == aq)
	goto e
z:
	y = b
E:
	if y == 0 {
		goto F
	}
	T = *(*int32)(unsafe.Add(a, uint32(y)+128))
	if T != d {
		y = T
		goto E
	}
	c = P
	goto a
A:
	w = v + 16
	x = Q + -1
G:
	R = *(*int32)(unsafe.Add(a, uint32(w)))
	S = base.B2i32(R == d)
	if R == d {
		c = S
		goto a
	}
	if x != 0 {
		w = w + 4
		x = x + -1
		goto G
	}
	c = S
	goto a
F:
	ar = m.G21
	c = base.B2i32(d == ar)
	goto a
q:
	ac = 7929
	goto r
s:
	ad = 7967
	goto t
}
func Fn4907(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var aA, b, aB, aC, c, G, aD, d, aE, aF, aG, aH, H, aI, I, u int32
	var J, v, w, K, L, x, N, aJ, k, O, y, z, P, aK, Q, A int32
	var g, aL, aM, aN, p, B, R, C, S, aO, T, D, U, aP, V, l int32
	var E, aQ, q, aR, W, X, Y, r, Z, aa, aS, ab, aT, ac, aU, aV int32
	var aW, ad, aX, aY, aZ, e, ae, af, a0, ag, a1, ah, a2, a3, a4, ai int32
	var a5, a6, a7, a8, aj, a9, f, ak, al, h, am, an, ba, F, s, ao int32
	var ap, bb, bc, n, aq, bd, ar, as, be, i, bf, bg, bh, at, au, av int32
	var t, bi, j, bj, bk, bl, aw, ax, ay, az, o int32
	_, _ = aZ, bc
	aA = m.G0
	b = aA - 32
	m.G0 = b
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+60)))
	aC = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(aC)
	if aB == 0 {
		goto v
	}
	Fn4899(m, l0)
	a = m.M
a:
	o = 0
e:
	m.G0 = b + 32
	return o
v:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if c == 0 {
		goto g
	}
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < G {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = G + 1
w:
	aD = m.G28
	d = *(*int32)(unsafe.Add(a, uint32(aD)))
	if l1 == d {
		q = 1
		goto h
	}
	aE = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(aE)+84))
	if -1 < aF {
		goto i
	}
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+87)))
	if aG&64 == 0 {
		goto i
	}
	aH = *(*int32)(unsafe.Add(a, uint32(d)+4))
	H = *(*int32)(unsafe.Add(a, uint32(aH)+84))
	if -1 < H {
		goto n
	}
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(d)+87)))
	if aI&64 == 0 {
		goto n
	}
	I = 1
	if l1 == d {
		k = I
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)+172))
	if u == 0 {
		goto x
	}
	J = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if 1 <= J {
		goto y
	}
	O = 0
z:
	q = O
h:
	if l5 == 0 {
		goto o
	}
	if q == 0 {
		goto o
	}
	aR = Fn4913(m, c)
	a = m.M
	W = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < W {
		goto p
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = X
	if X != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
p:
	Y = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = Y
	r = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if r == Y {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	Z = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < Z {
		goto j
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aa
	if aa != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
j:
	if 0 <= aR {
		goto g
	}
A:
	t = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = t
	bi = Fn4902(m, l0, t, b, t)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(t)
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	switch bi {
	case 0:
		goto B
	case 1:
		o = j
		goto e
	default:
		goto a
	}
q:
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
	goto a
g:
	Fn4915(m, l1, l2, l3, 0)
	a = m.M
	goto A
i:
	aQ = m.Env.PyErr_GivenExceptionMatches(m, l1, d)
	a = m.M
	q = aQ
	goto h
n:
	if H&67108864 == 0 {
		goto i
	}
	y = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 1 <= y {
		goto C
	}
	E = 0
r:
	q = E
	goto h
b:
	O = k
	goto z
x:
	x = l1
D:
	if x == 0 {
		goto E
	}
	N = *(*int32)(unsafe.Add(a, uint32(x)+128))
	if N != d {
		x = N
		goto D
	}
	k = I
	goto b
y:
	v = u + 16
	w = J + -1
F:
	K = *(*int32)(unsafe.Add(a, uint32(v)))
	L = base.B2i32(K == d)
	if K == d {
		k = L
		goto b
	}
	if w != 0 {
		v = v + 4
		w = w + -1
		goto F
	}
	k = L
	goto b
E:
	aJ = m.G21
	k = base.B2i32(d == aJ)
	goto b
C:
	z = d + 16
	P = y
G:
	aK = *(*int32)(unsafe.Add(a, uint32(z)))
	if l1 == aK {
		goto H
	}
	Q = P + -1
	if Q != 0 {
		z = z + 4
		P = Q
		goto G
	}
	A = 0
I:
	g = *(*int32)(unsafe.Add(a, uint32(d+16+A<<2)))
	aL = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aM = *(*int32)(unsafe.Add(a, uint32(aL)+84))
	if -1 < aM {
		goto c
	}
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(g)+87)))
	if aN&64 == 0 {
		goto c
	}
	p = 1
	if l1 == g {
		l = p
		goto d
	}
	B = *(*int32)(unsafe.Add(a, uint32(l1)+172))
	if B == 0 {
		goto J
	}
	R = *(*int32)(unsafe.Add(a, uint32(B)+8))
	if R < 1 {
		goto c
	}
	C = B + 16
	S = R
K:
	aO = *(*int32)(unsafe.Add(a, uint32(C)))
	if aO == g {
		l = p
		goto d
	}
	T = S + -1
	if T == 0 {
		goto c
	}
	C = C + 4
	S = T
	goto K
H:
	E = 1
	goto r
d:
	E = l
	goto r
L:
	l = 0
	goto d
c:
	V = A + 1
	if V != y {
		A = V
		goto I
	}
	goto L
J:
	D = l1
M:
	if D == 0 {
		goto N
	}
	U = *(*int32)(unsafe.Add(a, uint32(D)+128))
	if U != g {
		D = U
		goto M
	}
	l = p
	goto d
N:
	aP = m.G21
	if g == aP {
		l = p
		goto d
	}
	goto c
o:
	aS = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aT = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[44])))
	if ab != aT {
		goto O
	}
	ac = Fn4907(m, c, l1, l2, l3, l4, l5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ac
	h = ac
f:
	am = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < am {
		goto s
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = an
	if an != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
s:
	if h == 0 {
		goto P
	}
	ba = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(ba)
	o = h
	goto e
Q:
	Fn4903(m, l0)
	a = m.M
	goto g
O:
	aU = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[45])))
	if ab == aV {
		aW = *(*int32)(unsafe.Add(a, uint32(c)+8))
		ad = Fn4907(m, aW, l1, l2, l3, l4, l5)
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(b)+28)) = ad
		h = ad
		goto f
	}
	aX = m.G1
	aY = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[46])))
	aZ = m.Env.PyObject_GetOptionalAttr(m, c, aY, b)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if e != 0 {
		goto R
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ae {
		goto t
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = af
	if af != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
t:
	a0 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a0 == 0 {
		goto Q
	}
	ag = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(ag)
	o = ag
	goto e
R:
	if l4 == 0 {
		goto S
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(a1)+64))
	if ah != 0 {
		goto T
	}
	a2 = m.Env.PyObject_Call(m, e, l4, int32(0))
	a = m.M
	f = a2
k:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	ak = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ak {
		h = f
		goto f
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = al
	if al != 0 {
		h = f
		goto f
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	h = f
	goto f
S:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l3
	if l2 != 0 {
		goto U
	}
	aj = 1
V:
	a9 = Fn4873(m, e, b|4, aj+base.B2i32(l3 != 0)|-2147483648)
	a = m.M
	f = a9
	goto k
T:
	a3 = m.G1
	a4 = m.Env.Py_EnterRecursiveCall(m, a3+10430)
	a = m.M
	if a4 != 0 {
		goto u
	}
	ai = m.T0[ah].(func(*base.Module, int32, int32, int32) int32)(m, e, l4, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if ai != 0 {
		f = ai
		goto k
	}
	a5 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a5 != 0 {
		goto u
	}
	a6 = m.G1
	a7 = m.G19
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	m.Env.PyErr_SetString(m, a8, a6+41256)
	a = m.M
u:
	f = 0
	goto k
U:
	aj = 2
	goto V
P:
	F = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = F
	*(*int32)(unsafe.Add(a, uint32(b))) = F
	s = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if s == F {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	ao = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ao {
		goto l
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ap
	if ap != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
l:
	bb = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	bc = Fn4914(m, bb, b)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(b)))
	aq = 0
	bd = Fn4902(m, l0, n, b+28, aq)
	a = m.M
	if n == aq {
		goto m
	}
	ar = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ar {
		goto m
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = as
	if as != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
m:
	be = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(be)
	i = *(*int32)(unsafe.Add(a, uint32(b)+28))
	switch bd {
	case 0:
	case 1:
		o = i
		goto e
	default:
		goto a
	}
	bf = m.G1
	bg = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bh = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[43])))
	at = 0
	Fn4905(m, i, base.B2i32(bg == bh), at)
	a = m.M
	if i == at {
		goto a
	}
	au = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < au {
		goto a
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = av
	if av == 0 {
		az = i
		goto q
	}
	goto a
B:
	bj = m.G1
	bk = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bl = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[43])))
	aw = 0
	Fn4905(m, j, base.B2i32(bk == bl), aw)
	a = m.M
	if j == aw {
		goto a
	}
	ax = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ax {
		goto a
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ay
	if ay != 0 {
		goto a
	}
	az = j
	goto q
}
func Fn4913(m *base.Module, l0 int32) int32 {
	a := m.M
	var y, b, z, h, A, B, C, D, E, e, F, i, j, o, p, G int32
	var H, I, J, K, L, N, O, P, f, k, Q, q, l, r, s, c int32
	var d, t, u, n, v, g, w, x int32
	_ = P
	y = m.G0
	b = y - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
	z = m.G1
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	A = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[44])))
	if h != A {
		goto e
	}
	B = Fn4897(m, l0, b+4)
	a = m.M
	C = *(*int32)(unsafe.Add(a, uint32(b)+4))
	c = B
	d = C
a:
	t = -1
	if c == t {
		goto f
	}
	u = 0
g:
	v = u
	g = d
h:
	if g == 0 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < w {
		goto b
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = x
	if x != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
b:
	m.G0 = b + 16
	return v
c:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n
	v = 0
	g = n
	goto h
e:
	D = m.G1
	E = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[45])))
	if h != E {
		goto i
	}
	e = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = e
	F = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	i = Fn4897(m, F, b+8)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if j == e {
		c = i
		d = e
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < o {
		c = i
		d = e
		goto a
	}
	p = o + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = p
	if p != 0 {
		c = i
		d = e
		goto a
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	c = i
	d = e
	goto a
i:
	G = m.G1
	H = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[47])))
	if h == H {
		I = Fn4917(m, l0, b)
		a = m.M
		n = I
		goto c
	}
	J = m.G1
	K = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[48])))
	if h == K {
		L = Fn4918(m, l0, b)
		a = m.M
		n = L
		goto c
	}
	N = m.G1
	O = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[49])))
	P = m.Env.PyObject_GetOptionalAttr(m, l0, O, b+8)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if f != 0 {
		goto j
	}
	k = 0
	Q = m.Env.PyErr_Occurred(m)
	a = m.M
	if Q == k {
		c = k
		d = k
		goto a
	}
	m.Env.PyErr_WriteUnraisable(m, l0)
	a = m.M
	q = 0
	c = q
	d = q
	goto a
j:
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 0
	l = Fn4873(m, f, b+8|4, -2147483648)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l
	r = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < r {
		goto d
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = s
	if s != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
d:
	if l != 0 {
		c = 0
		d = l
		goto a
	}
	c = -1
	d = 0
	goto a
f:
	u = t
	goto g
}
func Fn4917(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var an, ao, ap, k, aq, b, f, ar, e, as, at, au, h, o, p, L int32
	var N, q, r, O, s, av, t, P, aw, Q, u, R, v, w, S, T int32
	var x, U, ax, c, l, ay, az, V, aA, d, aB, aC, aD, aE, W, aF int32
	var X, y, Y, z, A, Z, aa, B, ab, aG, i, ac, C, D, ad, aH int32
	var ae, E, g, aI, aJ, aK, n, F, af, G, ag, aL, ah, H, ai, aM int32
	var aj, j, I, aN, J, ak, aO, al, am, aP, aQ, aR, K int32
	an = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ao = m.G5
	if an == 2 {
		K = ao
		goto f
	}
	ap = m.G28
	k = Fn4922(m, l0, ap, 1)
	a = m.M
	if k != 0 {
		goto n
	}
	aq = m.G27
	b = m.Env.PyErr_Occurred(m)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(aq)))
	ar = m.G28
	if b == f {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(ar)))
	if b == e {
		goto c
	}
	as = *(*int32)(unsafe.Add(a, uint32(b)+4))
	at = *(*int32)(unsafe.Add(a, uint32(as)+84))
	if -1 < at {
		goto i
	}
	au = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if au&64 == 0 {
		goto i
	}
	if f == 0 {
		goto o
	}
	h = 1
	if b == f {
		c = h
		goto a
	}
	if b == e {
		c = h
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if o != 0 {
		goto p
	}
	p = b
q:
	if p == 0 {
		goto r
	}
	L = *(*int32)(unsafe.Add(a, uint32(p)+128))
	if L != f {
		p = L
		goto q
	}
	c = h
a:
	l = c
g:
	V = l
s:
	if V != 0 {
		goto c
	}
	aA = m.G74
	d = *(*int32)(unsafe.Add(a, uint32(aA)))
	if b == d {
		goto c
	}
	aB = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+84))
	if -1 < aC {
		goto h
	}
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if aD&64 == 0 {
		goto h
	}
	aE = *(*int32)(unsafe.Add(a, uint32(d)+4))
	W = *(*int32)(unsafe.Add(a, uint32(aE)+84))
	if -1 < W {
		goto j
	}
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(d)+87)))
	if aF&64 == 0 {
		goto j
	}
	X = 1
	if b == d {
		i = X
		goto d
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if y == 0 {
		goto t
	}
	Y = *(*int32)(unsafe.Add(a, uint32(y)+8))
	if 1 <= Y {
		goto u
	}
	ac = 0
v:
	J = ac
k:
	ak = 0
	if J == ak {
		K = ak
		goto f
	}
c:
	m.Env.PyErr_Clear(m)
	a = m.M
	aO = m.G5
	return aO
f:
	return K
n:
	al = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < al {
		goto l
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = am
	if am != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
l:
	aP = m.G1
	aQ = m.G6
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	m.Env.PyErr_SetString(m, aR, aP+7967)
	a = m.M
	K = 0
	goto f
i:
	ay = m.Env.PyErr_GivenExceptionMatches(m, b, f)
	a = m.M
	if ay != 0 {
		goto c
	}
	az = m.Env.PyErr_GivenExceptionMatches(m, b, e)
	a = m.M
	V = az
	goto s
o:
	Q = 1
	if b == e {
		c = Q
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if u == 0 {
		goto w
	}
	R = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if 1 <= R {
		goto x
	}
	l = 0
	goto g
r:
	av = m.G21
	if f == av {
		c = h
		goto a
	}
	t = b
y:
	if t == 0 {
		goto z
	}
	P = *(*int32)(unsafe.Add(a, uint32(t)+128))
	if P != e {
		t = P
		goto y
	}
	c = h
	goto a
p:
	N = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if !(1 <= N) {
		l = 0
		goto g
	}
	q = o + 16
	r = N + -1
A:
	O = *(*int32)(unsafe.Add(a, uint32(q)))
	s = base.B2i32(O == f) | base.B2i32(O == e)
	if s != 0 {
		c = s
		goto a
	}
	if r != 0 {
		q = q + 4
		r = r + -1
		goto A
	}
	c = s
	goto a
z:
	aw = m.G21
	l = base.B2i32(e == aw)
	goto g
w:
	x = b
B:
	if x == 0 {
		goto C
	}
	U = *(*int32)(unsafe.Add(a, uint32(x)+128))
	if U != e {
		x = U
		goto B
	}
	c = Q
	goto a
x:
	v = u + 16
	w = R + -1
D:
	S = *(*int32)(unsafe.Add(a, uint32(v)))
	T = base.B2i32(S == e)
	if S == e {
		c = T
		goto a
	}
	if w != 0 {
		v = v + 4
		w = w + -1
		goto D
	}
	c = T
	goto a
C:
	ax = m.G21
	c = base.B2i32(e == ax)
	goto a
h:
	aN = m.Env.PyErr_GivenExceptionMatches(m, b, d)
	a = m.M
	J = aN
	goto k
j:
	if W&67108864 == 0 {
		goto h
	}
	C = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 1 <= C {
		goto E
	}
	I = 0
m:
	J = I
	goto k
d:
	ac = i
	goto v
t:
	B = b
F:
	if B == 0 {
		goto G
	}
	ab = *(*int32)(unsafe.Add(a, uint32(B)+128))
	if ab != d {
		B = ab
		goto F
	}
	i = X
	goto d
u:
	z = y + 16
	A = Y + -1
H:
	Z = *(*int32)(unsafe.Add(a, uint32(z)))
	aa = base.B2i32(Z == d)
	if Z == d {
		i = aa
		goto d
	}
	if A != 0 {
		z = z + 4
		A = A + -1
		goto H
	}
	i = aa
	goto d
G:
	aG = m.G21
	i = base.B2i32(d == aG)
	goto d
E:
	D = d + 16
	ad = C
I:
	aH = *(*int32)(unsafe.Add(a, uint32(D)))
	if b == aH {
		goto J
	}
	ae = ad + -1
	if ae != 0 {
		D = D + 4
		ad = ae
		goto I
	}
	E = 0
K:
	g = *(*int32)(unsafe.Add(a, uint32(d+16+E<<2)))
	aI = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)+84))
	if -1 < aJ {
		goto b
	}
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(g)+87)))
	if aK&64 == 0 {
		goto b
	}
	n = 1
	if b == g {
		j = n
		goto e
	}
	F = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if F == 0 {
		goto L
	}
	af = *(*int32)(unsafe.Add(a, uint32(F)+8))
	if af < 1 {
		goto b
	}
	G = F + 16
	ag = af
M:
	aL = *(*int32)(unsafe.Add(a, uint32(G)))
	if aL == g {
		j = n
		goto e
	}
	ah = ag + -1
	if ah == 0 {
		goto b
	}
	G = G + 4
	ag = ah
	goto M
J:
	I = 1
	goto m
e:
	I = j
	goto m
N:
	j = 0
	goto e
b:
	aj = E + 1
	if aj != C {
		E = aj
		goto K
	}
	goto N
L:
	H = b
O:
	if H == 0 {
		goto P
	}
	ai = *(*int32)(unsafe.Add(a, uint32(H)+128))
	if ai != g {
		H = ai
		goto O
	}
	j = n
	goto e
P:
	aM = m.G21
	if g == aM {
		j = n
		goto e
	}
	goto b
	goto b
}
func Fn4918(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var an, ao, ap, k, aq, b, f, ar, e, as, at, au, h, o, p, L int32
	var N, q, r, O, s, av, t, P, aw, Q, u, R, v, w, S, T int32
	var x, U, ax, c, l, ay, az, V, aA, d, aB, aC, aD, aE, W, aF int32
	var X, y, Y, z, A, Z, aa, B, ab, aG, i, ac, C, D, ad, aH int32
	var ae, E, g, aI, aJ, aK, n, F, af, G, ag, aL, ah, H, ai, aM int32
	var aj, j, I, aN, J, ak, aO, al, am, aP, aQ, aR, K int32
	an = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ao = m.G5
	if an == 2 {
		K = ao
		goto f
	}
	ap = m.G28
	k = Fn4923(m, l0, ap, 1)
	a = m.M
	if k != 0 {
		goto n
	}
	aq = m.G27
	b = m.Env.PyErr_Occurred(m)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(aq)))
	ar = m.G28
	if b == f {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(ar)))
	if b == e {
		goto c
	}
	as = *(*int32)(unsafe.Add(a, uint32(b)+4))
	at = *(*int32)(unsafe.Add(a, uint32(as)+84))
	if -1 < at {
		goto i
	}
	au = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if au&64 == 0 {
		goto i
	}
	if f == 0 {
		goto o
	}
	h = 1
	if b == f {
		c = h
		goto a
	}
	if b == e {
		c = h
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if o != 0 {
		goto p
	}
	p = b
q:
	if p == 0 {
		goto r
	}
	L = *(*int32)(unsafe.Add(a, uint32(p)+128))
	if L != f {
		p = L
		goto q
	}
	c = h
a:
	l = c
g:
	V = l
s:
	if V != 0 {
		goto c
	}
	aA = m.G74
	d = *(*int32)(unsafe.Add(a, uint32(aA)))
	if b == d {
		goto c
	}
	aB = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+84))
	if -1 < aC {
		goto h
	}
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if aD&64 == 0 {
		goto h
	}
	aE = *(*int32)(unsafe.Add(a, uint32(d)+4))
	W = *(*int32)(unsafe.Add(a, uint32(aE)+84))
	if -1 < W {
		goto j
	}
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(d)+87)))
	if aF&64 == 0 {
		goto j
	}
	X = 1
	if b == d {
		i = X
		goto d
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if y == 0 {
		goto t
	}
	Y = *(*int32)(unsafe.Add(a, uint32(y)+8))
	if 1 <= Y {
		goto u
	}
	ac = 0
v:
	J = ac
k:
	ak = 0
	if J == ak {
		K = ak
		goto f
	}
c:
	m.Env.PyErr_Clear(m)
	a = m.M
	aO = m.G5
	return aO
f:
	return K
n:
	al = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < al {
		goto l
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = am
	if am != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
l:
	aP = m.G1
	aQ = m.G6
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	m.Env.PyErr_SetString(m, aR, aP+7967)
	a = m.M
	K = 0
	goto f
i:
	ay = m.Env.PyErr_GivenExceptionMatches(m, b, f)
	a = m.M
	if ay != 0 {
		goto c
	}
	az = m.Env.PyErr_GivenExceptionMatches(m, b, e)
	a = m.M
	V = az
	goto s
o:
	Q = 1
	if b == e {
		c = Q
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if u == 0 {
		goto w
	}
	R = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if 1 <= R {
		goto x
	}
	l = 0
	goto g
r:
	av = m.G21
	if f == av {
		c = h
		goto a
	}
	t = b
y:
	if t == 0 {
		goto z
	}
	P = *(*int32)(unsafe.Add(a, uint32(t)+128))
	if P != e {
		t = P
		goto y
	}
	c = h
	goto a
p:
	N = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if !(1 <= N) {
		l = 0
		goto g
	}
	q = o + 16
	r = N + -1
A:
	O = *(*int32)(unsafe.Add(a, uint32(q)))
	s = base.B2i32(O == f) | base.B2i32(O == e)
	if s != 0 {
		c = s
		goto a
	}
	if r != 0 {
		q = q + 4
		r = r + -1
		goto A
	}
	c = s
	goto a
z:
	aw = m.G21
	l = base.B2i32(e == aw)
	goto g
w:
	x = b
B:
	if x == 0 {
		goto C
	}
	U = *(*int32)(unsafe.Add(a, uint32(x)+128))
	if U != e {
		x = U
		goto B
	}
	c = Q
	goto a
x:
	v = u + 16
	w = R + -1
D:
	S = *(*int32)(unsafe.Add(a, uint32(v)))
	T = base.B2i32(S == e)
	if S == e {
		c = T
		goto a
	}
	if w != 0 {
		v = v + 4
		w = w + -1
		goto D
	}
	c = T
	goto a
C:
	ax = m.G21
	c = base.B2i32(e == ax)
	goto a
h:
	aN = m.Env.PyErr_GivenExceptionMatches(m, b, d)
	a = m.M
	J = aN
	goto k
j:
	if W&67108864 == 0 {
		goto h
	}
	C = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 1 <= C {
		goto E
	}
	I = 0
m:
	J = I
	goto k
d:
	ac = i
	goto v
t:
	B = b
F:
	if B == 0 {
		goto G
	}
	ab = *(*int32)(unsafe.Add(a, uint32(B)+128))
	if ab != d {
		B = ab
		goto F
	}
	i = X
	goto d
u:
	z = y + 16
	A = Y + -1
H:
	Z = *(*int32)(unsafe.Add(a, uint32(z)))
	aa = base.B2i32(Z == d)
	if Z == d {
		i = aa
		goto d
	}
	if A != 0 {
		z = z + 4
		A = A + -1
		goto H
	}
	i = aa
	goto d
G:
	aG = m.G21
	i = base.B2i32(d == aG)
	goto d
E:
	D = d + 16
	ad = C
I:
	aH = *(*int32)(unsafe.Add(a, uint32(D)))
	if b == aH {
		goto J
	}
	ae = ad + -1
	if ae != 0 {
		D = D + 4
		ad = ae
		goto I
	}
	E = 0
K:
	g = *(*int32)(unsafe.Add(a, uint32(d+16+E<<2)))
	aI = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)+84))
	if -1 < aJ {
		goto b
	}
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(g)+87)))
	if aK&64 == 0 {
		goto b
	}
	n = 1
	if b == g {
		j = n
		goto e
	}
	F = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if F == 0 {
		goto L
	}
	af = *(*int32)(unsafe.Add(a, uint32(F)+8))
	if af < 1 {
		goto b
	}
	G = F + 16
	ag = af
M:
	aL = *(*int32)(unsafe.Add(a, uint32(G)))
	if aL == g {
		j = n
		goto e
	}
	ah = ag + -1
	if ah == 0 {
		goto b
	}
	G = G + 4
	ag = ah
	goto M
J:
	I = 1
	goto m
e:
	I = j
	goto m
N:
	j = 0
	goto e
b:
	aj = E + 1
	if aj != C {
		E = aj
		goto K
	}
	goto N
L:
	H = b
O:
	if H == 0 {
		goto P
	}
	ai = *(*int32)(unsafe.Add(a, uint32(H)+128))
	if ai != g {
		H = ai
		goto O
	}
	j = n
	goto e
P:
	aM = m.G21
	if g == aM {
		j = n
		goto e
	}
	goto b
	goto b
}
func Fn4922(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var o, b, p, q, r, s, t, c, u, e, v, w, x, f, g, d int32
	var y, h, z, i, j, A, B, C, D, E, k, F, l, n int32
	_ = x
	o = m.G0
	b = o - 16
	m.G0 = b
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	switch p {
	case 0:
		goto d
	default:
	case 2:
		goto e
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	g = q
f:
	d = 0
	switch l2 + -1 {
	case 0:
		i = d
		j = d
		goto a
	case 1:
		h = d
		goto b
	case 2:
		goto g
	default:
	}
	C = m.G1
	D = m.G15
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	m.Env.PyErr_SetString(m, E, C+12433)
	a = m.M
	k = 0
h:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	l = Fn4924(m, F, k, 0)
	a = m.M
	if l != 0 {
		n = l
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 2
c:
	n = 0
i:
	m.G0 = b + 16
	return n
d:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(c)+70)))
	if u == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 2
	e = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 4593
	v = m.G6
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	x = m.Env.PyErr_Format(m, w, e+44664, b)
	a = m.M
	goto c
e:
	r = m.G1
	s = m.G6
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	m.Env.PyErr_SetString(m, t, r+99781)
	a = m.M
	goto c
j:
	f = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+70)) = uint8(f)
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = f
	g = c
	goto f
a:
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = Fn4907(m, g, A, i, j, 0, 1)
	a = m.M
	k = B
	goto h
b:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	i = z
	j = h
	goto a
g:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	h = y
	goto b
}
func Fn4923(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var Y, i, Z, aa, ab, ac, ad, l, ae, af, y, z, ag, ah, ai, A int32
	var B, n, aj, C, ak, D, E, al, f, am, an, ao, ap, aq, ar, as int32
	var F, at, G, au, H, av, I, J, aw, K, L, ax, ay, az, N, aA int32
	var j, b, aB, g, aC, d, aD, aE, aF, h, o, p, O, P, q, r int32
	var Q, s, aG, t, R, aH, S, u, T, v, w, U, V, x, W, aI int32
	var c, k, aJ, aK, X, aL, aM, e int32
	_ = ai
	Y = m.G0
	i = Y - 16
	m.G0 = i
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	switch Z {
	case 0:
		goto k
	default:
	case 2:
		goto l
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	B = aa
m:
	n = 0
	switch l2 + -1 {
	case 0:
		D = n
		E = n
		goto e
	case 1:
		C = n
		goto f
	case 2:
		goto n
	default:
	}
	aq = m.G1
	ar = m.G15
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	m.Env.PyErr_SetString(m, as, aq+12433)
	a = m.M
	F = 0
	at = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if at == F {
		goto g
	}
	G = F
o:
	au = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	H = Fn4924(m, au, G, 0)
	a = m.M
	if H != 0 {
		e = H
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 2
	av = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	I = 0
	*(*uint8)(unsafe.Add(a, uint32(av)+70)) = uint8(I)
	e = I
b:
	m.G0 = i + 16
	return e
k:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(l)+70)))
	if ae == 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 2
	af = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	y = m.G1
	if af != 0 {
		goto q
	}
	z = 50418
r:
	*(*int32)(unsafe.Add(a, uint32(i))) = y + z
	ag = m.G6
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	ai = m.Env.PyErr_Format(m, ah, y+44664, i)
	a = m.M
	e = 0
	goto b
l:
	ab = m.G1
	ac = m.G6
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	m.Env.PyErr_SetString(m, ad, ab+99734)
	a = m.M
	e = 0
	goto b
p:
	A = 1
	*(*uint8)(unsafe.Add(a, uint32(l)+70)) = uint8(A)
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = A
	B = l
	goto m
q:
	z = 3771
	goto r
h:
	b = m.Env.PyErr_Occurred(m)
	a = m.M
	if b == 0 {
		e = j
		goto b
	}
	aB = m.G74
	g = *(*int32)(unsafe.Add(a, uint32(aB)))
	aC = m.G28
	if b == g {
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32(aC)))
	if b == d {
		goto c
	}
	aD = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(aD)+84))
	if -1 < aE {
		goto i
	}
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if aF&64 == 0 {
		goto i
	}
	if g == 0 {
		goto s
	}
	h = 1
	if b == g {
		c = h
		goto a
	}
	if b == d {
		c = h
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if o != 0 {
		goto t
	}
	p = b
u:
	if p == 0 {
		goto v
	}
	O = *(*int32)(unsafe.Add(a, uint32(p)+128))
	if O != g {
		p = O
		goto u
	}
	c = h
a:
	k = c
d:
	X = k
w:
	if X == 0 {
		e = j
		goto b
	}
c:
	m.Env.PyErr_Clear(m)
	a = m.M
	aL = m.G27
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	m.Env.PyErr_SetNone(m, aM)
	a = m.M
	e = j
	goto b
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 2
	N = 0
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(aA)+70)) = uint8(N)
	j = N
	goto h
x:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 2
	J = 0
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(aw)+70)) = uint8(J)
	K = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < K {
		goto j
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = L
	if L != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
j:
	ax = m.G1
	ay = m.G6
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	m.Env.PyErr_SetString(m, az, ax+7929)
	a = m.M
	e = J
	goto b
e:
	al = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = Fn4907(m, B, al, D, E, 0, 1)
	a = m.M
	am = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if am != 0 {
		G = f
		goto o
	}
	if f == 0 {
		goto g
	}
	an = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[50])))
	if ao == ap {
		goto x
	}
	j = f
	goto h
f:
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	D = ak
	E = C
	goto e
n:
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	C = aj
	goto f
i:
	aJ = m.Env.PyErr_GivenExceptionMatches(m, b, g)
	a = m.M
	if aJ != 0 {
		goto c
	}
	aK = m.Env.PyErr_GivenExceptionMatches(m, b, d)
	a = m.M
	X = aK
	goto w
s:
	S = 1
	if b == d {
		c = S
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if u == 0 {
		goto y
	}
	T = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if 1 <= T {
		goto z
	}
	k = 0
	goto d
v:
	aG = m.G21
	if g == aG {
		c = h
		goto a
	}
	t = b
A:
	if t == 0 {
		goto B
	}
	R = *(*int32)(unsafe.Add(a, uint32(t)+128))
	if R != d {
		t = R
		goto A
	}
	c = h
	goto a
t:
	P = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if !(1 <= P) {
		k = 0
		goto d
	}
	q = o + 16
	r = P + -1
C:
	Q = *(*int32)(unsafe.Add(a, uint32(q)))
	s = base.B2i32(Q == g) | base.B2i32(Q == d)
	if s != 0 {
		c = s
		goto a
	}
	if r != 0 {
		q = q + 4
		r = r + -1
		goto C
	}
	c = s
	goto a
B:
	aH = m.G21
	k = base.B2i32(d == aH)
	goto d
y:
	x = b
D:
	if x == 0 {
		goto E
	}
	W = *(*int32)(unsafe.Add(a, uint32(x)+128))
	if W != d {
		x = W
		goto D
	}
	c = S
	goto a
z:
	v = u + 16
	w = T + -1
F:
	U = *(*int32)(unsafe.Add(a, uint32(v)))
	V = base.B2i32(U == d)
	if U == d {
		c = V
		goto a
	}
	if w != 0 {
		v = v + 4
		w = w + -1
		goto F
	}
	c = V
	goto a
E:
	aI = m.G21
	c = base.B2i32(d == aI)
	goto a
}
func Fn5666(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cV, b, af, cW, ag, ah, aJ, ai, aK, aj, aL, ak, aM, al, cX, cY int32
	var aN, cZ, aO, c0, aP, am, aQ, c1, aR, c2, aS, an, aT, c3, aU, c4 int32
	var aV, ao, c5, O, c6, c7, c8, P, aW, aX, A, Q, aY, aZ, R, a0 int32
	var a1, a2, S, a3, ap, aq, ar, as, a4, c9, a5, da, a6, at, db, a7 int32
	var dc, a8, au, dd, a9, de, ba, i, y, k, j, T, z, B, df, bb int32
	var bc, bd, dg, dh, di, U, be, bf, V, bg, bh, W, bi, bj, bk, dj int32
	var bl, dk, bm, dl, dm, bn, bo, bp, bq, dn, do, dp, dq, dr, ds, br int32
	var dt, du, dv, dw, dx, bs, dy, dz, bt, c, bu, dA, dB, bv, dC, bw int32
	var bx, by, av, t, bz, bA, dD, dE, aw, bB, bC, dF, C, bD, ax, ay int32
	var l, az, aA, bE, o, p, dG, e, bF, bG, bH, d, bI, bJ, bK, bL int32
	var dH, dI, n, bM, bN, aB, bO, bP, dJ, dK, aC, bQ, aD, bR, bS, bT int32
	var bU, bV, dL, dM, aE, bW, bX, X, q, dN, aF, dO, dP, bY, bZ, b0 int32
	var b1, dQ, b2, dR, b3, dS, dT, b4, b5, aG, aH, D, E, u, b6, b7 int32
	var G, H, Y, b8, b9, ca, cb, dU, dV, dW, dX, dY, dZ, cc, d0, d1 int32
	var d2, cd, d3, ce, d4, d5, cf, cg, d6, ch, d7, d8, ci, d9, ea, eb int32
	var f, ec, ed, ee, cj, ck, cl, cm, ef, cn, aI, co, r, eg, cp, eh int32
	var cq, ei, ej, cr, cs, ct, cu, ek, el, em, cv, cw, cx, cy, cz, cA int32
	var s, v, w, x, cB, cC, I, J, K, cD, cE, g, h, Z, cF, cG int32
	var aa, cH, cI, cJ, cK, L, cL, F, ab, cM, cN, ac, cO, cP, ad, cQ int32
	var cR, ae, cS, cT, N int32
	var cU, en, eo int64
	_, _, _ = c8, df, di
	cV = m.G0
	b = cV - 128
	m.G0 = b
	cU = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cU
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cU
	af = m.G1
	cW = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[51])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cW
	en = *(*int64)(unsafe.Add(a, uint32(af)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = en
	eo = *(*int64)(unsafe.Add(a, uint32(af)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = eo
	if l3 == 0 {
		goto y
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ag < 0 {
		goto j
	}
	if ag == 0 {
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
		goto C
	case 4:
		goto V
	default:
	}
W:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	B = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = B + 76841
	df = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto X
	}
	bb = B + 4790
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bb
	if l2 < 1 {
		goto Z
	}
	bc = 4
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bc
	if l2 < 1 {
		goto ab
	}
	bd = B + 20997
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bd
	dg = m.G15
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	di = m.Env.PyErr_Format(m, dh, B+99579, b)
	a = m.M
f:
	U = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if U == 0 {
		goto k
	}
	be = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < be {
		goto k
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = bf
	if bf != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
k:
	V = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if V == 0 {
		goto l
	}
	bg = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bg {
		goto l
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = bh
	if bh != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
l:
	W = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if W == 0 {
		goto m
	}
	bi = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < bi {
		goto m
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = bj
	if bj != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
m:
	bk = m.G1
	Fn5423(m, bk+71857, 529, bk+1681)
	a = m.M
	N = 0
g:
	m.G0 = b + 128
	return N
n:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if ab == 0 {
		goto o
	}
	cM = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cM {
		goto o
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = cN
	if cN != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
o:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if ac == 0 {
		goto p
	}
	cO = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cO {
		goto p
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = cP
	if cP != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
p:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if ad == 0 {
		goto q
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cQ {
		goto q
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = cR
	if cR != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
q:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if ae == 0 {
		N = F
		goto g
	}
	cS = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cS {
		N = F
		goto g
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = cT
	if cT != 0 {
		N = F
		goto g
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
	N = F
	goto g
d:
	cL = m.G1
	Fn5423(m, cL+71857, L, cL+1681)
	a = m.M
	F = T
	goto n
ad:
	dj = m.G1
	bl = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[54])))
	dk = *(*int32)(unsafe.Add(a, uint32(j)+4))
	bm = *(*int32)(unsafe.Add(a, uint32(dk)+76))
	if bm == 0 {
		goto ae
	}
	dl = m.T0[bm].(func(*base.Module, int32, int32, int32) int32)(m, j, bl, z)
	a = m.M
	bn = dl
af:
	bo = 0
	if bo <= bn {
		goto ag
	}
	s = z
	v = bo
	w = 535
	x = 0
c:
	cB = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cB {
		goto D
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cC
	if cC != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
D:
	if x == 0 {
		g = v
		h = w
		goto a
	}
	I = v
	J = w
	K = x
E:
	cD = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < cD {
		g = I
		h = J
		goto a
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = cE
	if cE != 0 {
		g = I
		h = J
		goto a
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	g = I
	h = J
a:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if Z == 0 {
		goto r
	}
	cF = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cF {
		goto r
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = cG
	if cG != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
r:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if aa == 0 {
		goto s
	}
	cH = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cH {
		goto s
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = cI
	if cI != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
s:
	if g == 0 {
		L = h
		goto d
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cJ {
		L = h
		goto d
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cK
	if cK != 0 {
		L = h
		goto d
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	L = h
	goto d
h:
	j = *(*int32)(unsafe.Add(a, uint32(b)+96))
	T = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = T
	z = m.Env.PyList_New(m, T)
	a = m.M
	if z != 0 {
		goto ad
	}
	L = 535
	goto d
y:
	A = 0
	switch l2 + -1 {
	case 0:
		ap = A
		aq = A
		ar = A
		goto F
	case 1:
		a1 = A
		a2 = A
		goto G
	case 2:
		aZ = A
		goto H
	case 3:
		goto ah
	default:
		goto W
	}
j:
	P = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if P == 0 {
		goto f
	}
	aW = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < aW {
		goto f
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = aX
	if aX != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	goto f
z:
	al = 0
	cX = m.G1
	cY = Fn5541(m, l3, l1+l2<<2, b+64, al, b+96, l2, ag, cX+76841, al)
	a = m.M
	if cY < al {
		goto j
	}
	aN = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if aN != 0 {
		am = aN
		goto ai
	}
	cZ = m.G5
	aO = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if 1073741823 < aO {
		goto aj
	}
	c0 = m.G5
	*(*int32)(unsafe.Add(a, uint32(c0))) = aO + 1
aj:
	aP = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aP
	am = aP
ai:
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aQ != 0 {
		an = aQ
		goto ak
	}
	c1 = m.G5
	aR = *(*int32)(unsafe.Add(a, uint32(c1)))
	if 1073741823 < aR {
		goto al
	}
	c2 = m.G5
	*(*int32)(unsafe.Add(a, uint32(c2))) = aR + 1
al:
	aS = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aS
	an = aS
ak:
	aT = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aT != 0 {
		ao = aT
		goto am
	}
	c3 = m.G5
	aU = *(*int32)(unsafe.Add(a, uint32(c3)))
	if 1073741823 < aU {
		goto an
	}
	c4 = m.G5
	*(*int32)(unsafe.Add(a, uint32(c4))) = aU + 1
an:
	aV = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aV
	ao = aV
am:
	if l2 != 0 {
		i = am
		y = an
		k = ao
		goto h
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if c5 != 0 {
		i = am
		y = an
		k = ao
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	O = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = O + 76841
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = O + 5543
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = O + 100125
	c6 = m.G15
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	c8 = m.Env.PyErr_Format(m, c7, O+99579, b+32)
	a = m.M
	goto j
A:
	ak = *(*int32)(unsafe.Add(a, uint32(l1)))
	aM = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < aM {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = aM + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ak
	goto z
B:
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < aL {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = aL + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aj
	goto A
C:
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aK = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < aK {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = aK + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ai
	goto B
V:
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aJ = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < aJ {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = aJ + 1
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ah
	goto C
F:
	as = *(*int32)(unsafe.Add(a, uint32(l1)))
	a4 = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < a4 {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = a4 + 1
as:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = as
	if ap != 0 {
		at = ap
		goto at
	}
	c9 = m.G5
	a5 = *(*int32)(unsafe.Add(a, uint32(c9)))
	if 1073741823 < a5 {
		goto au
	}
	da = m.G5
	*(*int32)(unsafe.Add(a, uint32(da))) = a5 + 1
au:
	a6 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = a6
	at = a6
at:
	if aq != 0 {
		au = aq
		goto av
	}
	db = m.G5
	a7 = *(*int32)(unsafe.Add(a, uint32(db)))
	if 1073741823 < a7 {
		goto aw
	}
	dc = m.G5
	*(*int32)(unsafe.Add(a, uint32(dc))) = a7 + 1
aw:
	a8 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = a8
	au = a8
av:
	if ar != 0 {
		i = at
		y = au
		k = ar
		goto h
	}
	dd = m.G5
	a9 = *(*int32)(unsafe.Add(a, uint32(dd)))
	if 1073741823 < a9 {
		goto ax
	}
	de = m.G5
	*(*int32)(unsafe.Add(a, uint32(de))) = a9 + 1
ax:
	ba = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ba
	i = at
	y = au
	k = ba
	goto h
G:
	S = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a3 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < a3 {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = a3 + 1
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = S
	ap = S
	aq = a1
	ar = a2
	goto F
H:
	R = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	a0 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < a0 {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = a0 + 1
az:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = R
	a1 = R
	a2 = aZ
	goto G
ah:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aY = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < aY {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = aY + 1
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = Q
	aZ = Q
	goto H
X:
	bb = B + 5543
	goto Y
Z:
	bc = 1
	goto aa
ab:
	bd = B + 100125
	goto ac
ae:
	dm = m.Env.PyObject_SetAttr(m, j, bl, z)
	a = m.M
	bn = dm
	goto af
ag:
	bp = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bp {
		goto I
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bq
	if bq != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
I:
	dn = m.G5
	if i == dn {
		goto aB
	}
	do = m.G1
	dp = *(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[55])))
	if dp == 0 {
		goto J
	}
	dq = m.G5
	if y == dq {
		goto aC
	}
	dr = m.G1
	ds = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[56])))
	br = 0
	dt = m.G37
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	Fn5457(m, du, ds, br)
	a = m.M
	g = br
	h = 537
	goto a
b:
	cy = m.G5
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < cz {
		F = cy
		goto n
	}
	cA = m.G5
	*(*int32)(unsafe.Add(a, uint32(cA))) = cz + 1
	F = cA
	goto n
K:
	m.Env.X_Py_Dealloc(m, cx)
	a = m.M
	goto b
aB:
	dU = m.G5
	if y == dU {
		goto aD
	}
	dV = m.G1
	dW = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[55])))
	if dW == 0 {
		goto L
	}
	dX = m.G5
	if k == dX {
		goto L
	}
	dY = m.G1
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)+uint32(_consts[57])))
	cc = 0
	d0 = m.G37
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	Fn5457(m, d1, dZ, cc)
	a = m.M
	g = cc
	h = 541
	goto a
J:
	bt = 0
	c = m.Env.PyList_New(m, bt)
	a = m.M
	if c != 0 {
		goto aE
	}
	g = bt
	h = 539
	goto a
aC:
	dv = m.G5
	if k == dv {
		goto J
	}
	dw = m.G1
	dx = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[58])))
	bs = 0
	dy = m.G37
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	Fn5457(m, dz, dx, bs)
	a = m.M
	g = bs
	h = 538
	goto a
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	bu = *(*int32)(unsafe.Add(a, uint32(i)+4))
	dA = m.G11
	dB = m.G1
	if bu == dA {
		goto aF
	}
	bv = *(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[59])))
	dC = m.G33
	if bu != dC {
		goto aG
	}
aF:
	bw = m.Env.PyDict_Size(m, i)
	a = m.M
	bx = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bx {
		l = i
		az = bw
		aA = 1
		goto M
	}
	by = 1
	*(*int32)(unsafe.Add(a, uint32(i))) = bx + by
	l = i
	az = bw
	aA = by
M:
	bE = 0
	o = bE
	p = bE
N:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	dG = Fn5580(m, l, az, b+124, b+120, b+116, aA)
	a = m.M
	switch dG + 1 {
	case 0:
		goto aH
	case 1:
		goto aI
	default:
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if p == 0 {
		goto t
	}
	bF = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bF {
		goto t
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bG
	if bG != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
t:
	bH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bH
	d = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if o == bH {
		goto u
	}
	bI = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bI {
		goto u
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bJ
	if bJ != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
u:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	bK = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bK {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = bK + 1
aJ:
	bL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bL
	dH = m.G1
	dI = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	n = m.Env.PyObject_VectorcallMethod(m, dI, b+64, int32(-2147483647), bL)
	a = m.M
	bM = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bM {
		goto O
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bN
	if bN != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
O:
	aB = 0
	if n == aB {
		D = aB
		E = d
		u = e
		goto e
	}
	bO = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bO {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = bO + 1
aK:
	bP = m.G1
	dJ = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dJ
	dK = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[62])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = n
	aC = m.Env.PyObject_VectorcallMethod(m, dK, b+64, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aC
	bQ = *(*int32)(unsafe.Add(a, uint32(n)))
	if bQ < 1073741824 {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
v:
	if aC == 0 {
		D = aB
		E = d
		u = e
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = d
	bU = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bU {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bU + 1
aM:
	bV = m.G1
	dL = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dL
	dM = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[62])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	aE = m.Env.PyObject_VectorcallMethod(m, dM, b+64, int32(-2147483646), int32(0))
	a = m.M
	bW = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bW {
		goto P
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bX
	if bX != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
P:
	X = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = X
	if aE == X {
		D = X
		E = d
		u = e
		goto e
	}
	q = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = q
	if q != 0 {
		goto aN
	}
	D = aE
	E = d
	u = e
e:
	b6 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < b6 {
		goto Q
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = b7
	if b7 != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
Q:
	G = D
	H = E
aO:
	Y = 539
	if H == 0 {
		s = c
		v = G
		w = Y
		x = l
		goto c
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < b8 {
		s = c
		v = G
		w = Y
		x = l
		goto c
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = b9
	if b9 != 0 {
		s = c
		v = G
		w = Y
		x = l
		goto c
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	s = c
	v = G
	w = Y
	x = l
	goto c
aP:
	ca = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ca {
		goto b
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cb
	if cb == 0 {
		cx = c
		goto K
	}
	goto b
aH:
	aH = 0
	if p == aH {
		G = aH
		H = o
		goto aO
	}
	D = aH
	E = o
	u = p
	goto e
w:
	s = c
	v = aG
	w = 539
	x = 0
	goto c
aG:
	if bv == 0 {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = i
	av = 0
	t = m.Env.PyObject_VectorcallMethod(m, bv, b+64, int32(-2147483647), av)
	a = m.M
	if t != 0 {
		goto aR
	}
	bz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bz
	aG = bz
	goto w
x:
	l = ax
	az = 0
	aA = ay
	goto M
i:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = C
	bD = 0
	if C == bD {
		aG = bD
		goto w
	}
	ax = C
	ay = 0
	goto x
aQ:
	dF = m.Env.PyObject_GetIter(m, i)
	a = m.M
	C = dF
	goto i
aR:
	bA = *(*int32)(unsafe.Add(a, uint32(t)+4))
	dD = m.G32
	if bA == dD {
		ax = t
		ay = av
		goto x
	}
	dE = m.G31
	if bA == dE {
		ax = t
		ay = av
		goto x
	}
	aw = m.Env.PyObject_GetIter(m, t)
	a = m.M
	bB = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bB {
		C = aw
		goto i
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bC
	if bC != 0 {
		C = aw
		goto i
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	C = aw
	goto i
aI:
	b0 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < b0 {
		goto R
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = b1
	if b1 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
R:
	Fn5398(m, p)
	a = m.M
	Fn5398(m, o)
	a = m.M
	dQ = m.G1
	b2 = *(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[54])))
	dR = *(*int32)(unsafe.Add(a, uint32(j)+4))
	b3 = *(*int32)(unsafe.Add(a, uint32(dR)+76))
	if b3 == 0 {
		goto aS
	}
	dS = m.T0[b3].(func(*base.Module, int32, int32, int32) int32)(m, j, b2, c)
	a = m.M
	b4 = dS
aT:
	b5 = 0
	if b5 <= b4 {
		goto aP
	}
	aG = b5
	goto w
aL:
	aD = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aD
	if aD == 0 {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	bS = aD
aV:
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bT
	if bT != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto v
aU:
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	bR = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bR {
		goto v
	}
	bS = bR
	goto aV
aN:
	*(*int32)(unsafe.Add(a, uint32(q)+20)) = aE
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = aC
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	dN = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aF = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if !(dN <= aF) {
		*(*int32)(unsafe.Add(a, uint32(c)+8)) = aF + 1
		dO = *(*int32)(unsafe.Add(a, uint32(c)+12))
		*(*int32)(unsafe.Add(a, uint32(dO+aF<<2))) = q
		o = d
		p = e
		goto N
	}
	dP = m.Env.PyList_Append(m, c, q)
	a = m.M
	bY = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bY {
		goto S
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bZ
	if bZ != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
S:
	if dP == 0 {
		o = d
		p = e
		goto N
	}
	D = X
	E = d
	u = e
	goto e
aS:
	dT = m.Env.PyObject_SetAttr(m, j, b2, c)
	a = m.M
	b4 = dT
	goto aT
aD:
	d6 = m.G5
	if k == d6 {
		goto b
	}
	ch = *(*int32)(unsafe.Add(a, uint32(k)+4))
	d7 = m.G11
	d8 = m.G1
	ci = *(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[63])))
	if ch == d7 {
		goto aW
	}
	d9 = m.G33
	if ch != d9 {
		goto aX
	}
aW:
	ea = Fn5546(m, k, ci)
	a = m.M
	f = ea
aY:
	if f != 0 {
		goto aZ
	}
	g = 0
	h = 546
	goto a
L:
	d2 = m.G1
	cd = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[54])))
	d3 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	ce = *(*int32)(unsafe.Add(a, uint32(d3)+76))
	if ce == 0 {
		goto a0
	}
	d4 = m.T0[ce].(func(*base.Module, int32, int32, int32) int32)(m, j, cd, y)
	a = m.M
	cf = d4
a1:
	cg = 0
	if cg <= cf {
		goto b
	}
	g = cg
	h = 542
	goto a
a0:
	d5 = m.Env.PyObject_SetAttr(m, j, cd, y)
	a = m.M
	cf = d5
	goto a1
aX:
	eb = m.Env.PyObject_GetItem(m, k, ci)
	a = m.M
	f = eb
	goto aY
aZ:
	ec = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ed = m.G31
	if ec != ed {
		goto T
	}
	ee = m.Env.PyUnstable_Object_IsUniquelyReferenced(m, f)
	a = m.M
	if ee == 0 {
		goto T
	}
	cj = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cj {
		r = f
		goto a2
	}
	ck = cj + 1
	*(*int32)(unsafe.Add(a, uint32(f))) = ck
	cn = f
	aI = ck
a3:
	if 1073741823 < aI {
		goto U
	}
	co = aI + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = co
	if co != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
U:
	r = cn
a2:
	eg = m.G1
	cp = *(*int32)(unsafe.Add(a, uint32(eg)+uint32(_consts[54])))
	eh = *(*int32)(unsafe.Add(a, uint32(j)+4))
	cq = *(*int32)(unsafe.Add(a, uint32(eh)+76))
	if cq == 0 {
		goto a4
	}
	ei = m.T0[cq].(func(*base.Module, int32, int32, int32) int32)(m, j, cp, r)
	a = m.M
	cr = ei
a5:
	cs = 0
	ct = 546
	if cs <= cr {
		goto a6
	}
	I = cs
	J = ct
	K = r
	goto E
T:
	cl = m.Env.PySequence_List(m, f)
	a = m.M
	if cl == 0 {
		cm = 0
		s = f
		v = cm
		w = 546
		x = cm
		goto c
	}
	ef = *(*int32)(unsafe.Add(a, uint32(f)))
	cn = cl
	aI = ef
	goto a3
a4:
	ej = m.Env.PyObject_SetAttr(m, j, cp, r)
	a = m.M
	cr = ej
	goto a5
a6:
	cu = 0
	ek = m.G1
	el = *(*int32)(unsafe.Add(a, uint32(ek)+uint32(_consts[63])))
	em = m.Env.PyObject_SetItem(m, k, el, r)
	a = m.M
	if !(cu <= em) {
		I = cu
		J = ct
		K = r
		goto E
	}
	cv = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cv {
		goto b
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cw
	if cw != 0 {
		goto b
	}
	cx = r
	goto K
}
func Fn7118(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ae, af, e, A, ag, B, j, C, D, E, F, ah, ai, G, H, aj int32
	var o, I, J, ak, f, b, al, d, am, an, ao, h, p, q, K, L int32
	var r, s, N, t, ap, u, O, aq, P, v, Q, w, x, R, S, y int32
	var T, ar, c, k, as, at, U, l, i, V, W, X, au, Y, av, n int32
	var Z, aa, z, aw, ab, ax, ay, az, ac, ad, aA, g int32
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+60)))
	af = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(af)
	if ae == 0 {
		goto i
	}
	Fn7120(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
j:
	g = -1
b:
	return g
i:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if e == 0 {
		goto k
	}
	A = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < A {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = A + 1
l:
	ag = Fn7134(m, e)
	a = m.M
	B = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = B
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if j == B {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	C = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < C {
		goto c
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = D
	if D != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
c:
	E = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < E {
		goto f
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = F
	if F != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
f:
	if ag != 0 {
		goto m
	}
k:
	ah = m.G28
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	m.Env.PyErr_SetNone(m, ai)
	a = m.M
m:
	G = 0
	H = 1
	aj = Fn7123(m, l0, G, l1, H)
	a = m.M
	switch aj + H {
	case 0:
		goto n
	case 1:
		goto o
	default:
	}
	av = *(*int32)(unsafe.Add(a, uint32(l1)))
	n = av
p:
	Z = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < Z {
		goto g
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aa
	if aa != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
g:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
	z = m.G1
	aw = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[64])))
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[65])))
	ay = m.G6
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	if ab == aw {
		goto q
	}
	ac = 7935
r:
	if ab == ax {
		goto s
	}
	ad = ac
t:
	m.Env.PyErr_SetString(m, az, z+ad)
	a = m.M
	aA = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(aA)
	goto j
o:
	X = *(*int32)(unsafe.Add(a, uint32(l1)))
	au = m.G5
	if X != au {
		n = X
		goto p
	}
	Y = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(Y)
	return Y
n:
	o = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	I = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(I)
	J = *(*int32)(unsafe.Add(a, uint32(o)+88))
	if J == I {
		g = G
		goto b
	}
	ak = m.G28
	f = *(*int32)(unsafe.Add(a, uint32(ak)))
	b = *(*int32)(unsafe.Add(a, uint32(J)+4))
	al = m.G27
	if b == f {
		goto d
	}
	d = *(*int32)(unsafe.Add(a, uint32(al)))
	if b == d {
		goto d
	}
	am = *(*int32)(unsafe.Add(a, uint32(b)+4))
	an = *(*int32)(unsafe.Add(a, uint32(am)+84))
	if -1 < an {
		goto h
	}
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if ao&64 == 0 {
		goto h
	}
	if f == 0 {
		goto u
	}
	h = 1
	if b == f {
		c = h
		goto a
	}
	if b == d {
		c = h
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if p != 0 {
		goto v
	}
	q = b
w:
	if q == 0 {
		goto x
	}
	K = *(*int32)(unsafe.Add(a, uint32(q)+128))
	if K != f {
		q = K
		goto w
	}
	c = h
a:
	k = c
e:
	U = k
y:
	if U == 0 {
		g = -1
		goto b
	}
d:
	l = *(*int32)(unsafe.Add(a, uint32(o)+88))
	i = 0
	*(*int32)(unsafe.Add(a, uint32(o)+88)) = i
	if l == i {
		g = i
		goto b
	}
	V = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < V {
		g = i
		goto b
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = W
	if W != 0 {
		g = i
		goto b
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	return 0
h:
	as = m.Env.PyErr_GivenExceptionMatches(m, b, f)
	a = m.M
	if as != 0 {
		goto d
	}
	at = m.Env.PyErr_GivenExceptionMatches(m, b, d)
	a = m.M
	U = at
	goto y
u:
	P = 1
	if b == d {
		c = P
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if v == 0 {
		goto z
	}
	Q = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if 1 <= Q {
		goto A
	}
	k = 0
	goto e
x:
	ap = m.G21
	if f == ap {
		c = h
		goto a
	}
	u = b
B:
	if u == 0 {
		goto C
	}
	O = *(*int32)(unsafe.Add(a, uint32(u)+128))
	if O != d {
		u = O
		goto B
	}
	c = h
	goto a
v:
	L = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if !(1 <= L) {
		k = 0
		goto e
	}
	r = p + 16
	s = L + -1
D:
	N = *(*int32)(unsafe.Add(a, uint32(r)))
	t = base.B2i32(N == f) | base.B2i32(N == d)
	if t != 0 {
		c = t
		goto a
	}
	if s != 0 {
		r = r + 4
		s = s + -1
		goto D
	}
	c = t
	goto a
C:
	aq = m.G21
	k = base.B2i32(d == aq)
	goto e
z:
	y = b
E:
	if y == 0 {
		goto F
	}
	T = *(*int32)(unsafe.Add(a, uint32(y)+128))
	if T != d {
		y = T
		goto E
	}
	c = P
	goto a
A:
	w = v + 16
	x = Q + -1
G:
	R = *(*int32)(unsafe.Add(a, uint32(w)))
	S = base.B2i32(R == d)
	if R == d {
		c = S
		goto a
	}
	if x != 0 {
		w = w + 4
		x = x + -1
		goto G
	}
	c = S
	goto a
F:
	ar = m.G21
	c = base.B2i32(d == ar)
	goto a
q:
	ac = 7929
	goto r
s:
	ad = 7967
	goto t
}
func Fn7129(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var aB, b, aC, aD, c, G, aE, d, aF, aG, aH, aI, H, aJ, I, u int32
	var J, v, w, K, L, x, N, aK, k, O, y, z, P, aL, Q, A int32
	var g, aM, aN, aO, p, B, R, C, S, aP, T, D, U, aQ, V, l int32
	var E, aR, q, aS, W, X, Y, r, Z, aa, aT, ab, aU, ac, aV, aW int32
	var aX, ad, aY, aZ, a0, e, ae, af, a1, ag, a2, ah, a3, a4, a5, ai int32
	var a6, a7, a8, a9, aj, ak, ba, f, al, am, h, an, ao, bb, F, s int32
	var ap, aq, bc, bd, n, ar, be, as, at, bf, i, bg, bh, bi, au, av int32
	var aw, t, bj, j, bk, bl, bm, ax, ay, az, aA, o int32
	_, _ = a0, bd
	aB = m.G0
	b = aB - 32
	m.G0 = b
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+60)))
	aD = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(aD)
	if aC == 0 {
		goto v
	}
	Fn7120(m, l0)
	a = m.M
a:
	o = 0
e:
	m.G0 = b + 32
	return o
v:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if c == 0 {
		goto g
	}
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < G {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = G + 1
w:
	aE = m.G28
	d = *(*int32)(unsafe.Add(a, uint32(aE)))
	if l1 == d {
		q = 1
		goto h
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aG = *(*int32)(unsafe.Add(a, uint32(aF)+84))
	if -1 < aG {
		goto i
	}
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+87)))
	if aH&64 == 0 {
		goto i
	}
	aI = *(*int32)(unsafe.Add(a, uint32(d)+4))
	H = *(*int32)(unsafe.Add(a, uint32(aI)+84))
	if -1 < H {
		goto n
	}
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(d)+87)))
	if aJ&64 == 0 {
		goto n
	}
	I = 1
	if l1 == d {
		k = I
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)+172))
	if u == 0 {
		goto x
	}
	J = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if 1 <= J {
		goto y
	}
	O = 0
z:
	q = O
h:
	if l5 == 0 {
		goto o
	}
	if q == 0 {
		goto o
	}
	aS = Fn7134(m, c)
	a = m.M
	W = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < W {
		goto p
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = X
	if X != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
p:
	Y = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = Y
	r = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if r == Y {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	Z = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < Z {
		goto j
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aa
	if aa != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
j:
	if 0 <= aS {
		goto g
	}
A:
	t = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = t
	bj = Fn7123(m, l0, t, b, t)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(t)
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	switch bj {
	case 0:
		goto B
	case 1:
		o = j
		goto e
	default:
		goto a
	}
q:
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
	goto a
g:
	Fn7136(m, l1, l2, l3)
	a = m.M
	goto A
i:
	aR = m.Env.PyErr_GivenExceptionMatches(m, l1, d)
	a = m.M
	q = aR
	goto h
n:
	if H&67108864 == 0 {
		goto i
	}
	y = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 1 <= y {
		goto C
	}
	E = 0
r:
	q = E
	goto h
b:
	O = k
	goto z
x:
	x = l1
D:
	if x == 0 {
		goto E
	}
	N = *(*int32)(unsafe.Add(a, uint32(x)+128))
	if N != d {
		x = N
		goto D
	}
	k = I
	goto b
y:
	v = u + 16
	w = J + -1
F:
	K = *(*int32)(unsafe.Add(a, uint32(v)))
	L = base.B2i32(K == d)
	if K == d {
		k = L
		goto b
	}
	if w != 0 {
		v = v + 4
		w = w + -1
		goto F
	}
	k = L
	goto b
E:
	aK = m.G21
	k = base.B2i32(d == aK)
	goto b
C:
	z = d + 16
	P = y
G:
	aL = *(*int32)(unsafe.Add(a, uint32(z)))
	if l1 == aL {
		goto H
	}
	Q = P + -1
	if Q != 0 {
		z = z + 4
		P = Q
		goto G
	}
	A = 0
I:
	g = *(*int32)(unsafe.Add(a, uint32(d+16+A<<2)))
	aM = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aN = *(*int32)(unsafe.Add(a, uint32(aM)+84))
	if -1 < aN {
		goto c
	}
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(g)+87)))
	if aO&64 == 0 {
		goto c
	}
	p = 1
	if l1 == g {
		l = p
		goto d
	}
	B = *(*int32)(unsafe.Add(a, uint32(l1)+172))
	if B == 0 {
		goto J
	}
	R = *(*int32)(unsafe.Add(a, uint32(B)+8))
	if R < 1 {
		goto c
	}
	C = B + 16
	S = R
K:
	aP = *(*int32)(unsafe.Add(a, uint32(C)))
	if aP == g {
		l = p
		goto d
	}
	T = S + -1
	if T == 0 {
		goto c
	}
	C = C + 4
	S = T
	goto K
H:
	E = 1
	goto r
d:
	E = l
	goto r
L:
	l = 0
	goto d
c:
	V = A + 1
	if V != y {
		A = V
		goto I
	}
	goto L
J:
	D = l1
M:
	if D == 0 {
		goto N
	}
	U = *(*int32)(unsafe.Add(a, uint32(D)+128))
	if U != g {
		D = U
		goto M
	}
	l = p
	goto d
N:
	aQ = m.G21
	if g == aQ {
		l = p
		goto d
	}
	goto c
o:
	aT = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aU = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[65])))
	if ab != aU {
		goto O
	}
	ac = Fn7129(m, c, l1, l2, l3, l4, l5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ac
	h = ac
f:
	an = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < an {
		goto s
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ao
	if ao != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
s:
	if h == 0 {
		goto P
	}
	bb = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(bb)
	o = h
	goto e
Q:
	Fn7124(m, l0)
	a = m.M
	goto g
O:
	aV = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[66])))
	if ab == aW {
		aX = *(*int32)(unsafe.Add(a, uint32(c)+8))
		ad = Fn7129(m, aX, l1, l2, l3, l4, l5)
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(b)+28)) = ad
		h = ad
		goto f
	}
	aY = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[67])))
	a0 = m.Env.PyObject_GetOptionalAttr(m, c, aZ, b)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if e != 0 {
		goto R
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ae {
		goto t
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = af
	if af != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
t:
	a1 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a1 == 0 {
		goto Q
	}
	ag = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(ag)
	o = ag
	goto e
R:
	if l4 == 0 {
		goto S
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(a2)+64))
	if ah != 0 {
		goto T
	}
	a3 = m.Env.PyObject_Call(m, e, l4, int32(0))
	a = m.M
	f = a3
k:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	al = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < al {
		h = f
		goto f
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = am
	if am != 0 {
		h = f
		goto f
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	h = f
	goto f
S:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l3
	if l2 != 0 {
		goto U
	}
	aj = 1
V:
	ak = 0
	ba = Fn7097(m, e, b|4, aj+base.B2i32(l3 != ak)|-2147483648, ak)
	a = m.M
	f = ba
	goto k
T:
	a4 = m.G1
	a5 = m.Env.Py_EnterRecursiveCall(m, a4+10430)
	a = m.M
	if a5 != 0 {
		goto u
	}
	ai = m.T0[ah].(func(*base.Module, int32, int32, int32) int32)(m, e, l4, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if ai != 0 {
		f = ai
		goto k
	}
	a6 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a6 != 0 {
		goto u
	}
	a7 = m.G1
	a8 = m.G19
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	m.Env.PyErr_SetString(m, a9, a7+41256)
	a = m.M
u:
	f = 0
	goto k
U:
	aj = 2
	goto V
P:
	F = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = F
	*(*int32)(unsafe.Add(a, uint32(b))) = F
	s = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if s == F {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	ap = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ap {
		goto l
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aq
	if aq != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
l:
	bc = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	bd = Fn7135(m, bc, b)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(b)))
	ar = 0
	be = Fn7123(m, l0, n, b+28, ar)
	a = m.M
	if n == ar {
		goto m
	}
	as = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < as {
		goto m
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = at
	if at != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
m:
	bf = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(bf)
	i = *(*int32)(unsafe.Add(a, uint32(b)+28))
	switch be {
	case 0:
	case 1:
		o = i
		goto e
	default:
		goto a
	}
	bg = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bi = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[64])))
	au = 0
	Fn7127(m, i, base.B2i32(bh == bi), au)
	a = m.M
	if i == au {
		goto a
	}
	av = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < av {
		goto a
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aw
	if aw == 0 {
		aA = i
		goto q
	}
	goto a
B:
	bk = m.G1
	bl = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bm = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[64])))
	ax = 0
	Fn7127(m, j, base.B2i32(bl == bm), ax)
	a = m.M
	if j == ax {
		goto a
	}
	ay = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ay {
		goto a
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = az
	if az != 0 {
		goto a
	}
	aA = j
	goto q
}
func Fn7134(m *base.Module, l0 int32) int32 {
	a := m.M
	var z, b, A, h, B, C, D, E, F, e, G, i, j, o, p, H int32
	var I, J, K, L, N, O, P, Q, f, k, R, q, r, l, s, t int32
	var c, d, u, v, n, w, g, x, y int32
	_ = Q
	z = m.G0
	b = z - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
	A = m.G1
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	B = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[65])))
	if h != B {
		goto e
	}
	C = Fn7118(m, l0, b+4)
	a = m.M
	D = *(*int32)(unsafe.Add(a, uint32(b)+4))
	c = C
	d = D
a:
	u = -1
	if c == u {
		goto f
	}
	v = 0
g:
	w = v
	g = d
h:
	if g == 0 {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < x {
		goto b
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = y
	if y != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
b:
	m.G0 = b + 16
	return w
c:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n
	w = 0
	g = n
	goto h
e:
	E = m.G1
	F = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[66])))
	if h != F {
		goto i
	}
	e = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = e
	G = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	i = Fn7118(m, G, b+8)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if j == e {
		c = i
		d = e
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < o {
		c = i
		d = e
		goto a
	}
	p = o + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = p
	if p != 0 {
		c = i
		d = e
		goto a
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	c = i
	d = e
	goto a
i:
	H = m.G1
	I = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[68])))
	if h == I {
		J = Fn7138(m, l0, b)
		a = m.M
		n = J
		goto c
	}
	K = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[69])))
	if h == L {
		N = Fn7139(m, l0, b)
		a = m.M
		n = N
		goto c
	}
	O = m.G1
	P = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[70])))
	Q = m.Env.PyObject_GetOptionalAttr(m, l0, P, b+8)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if f != 0 {
		goto j
	}
	k = 0
	R = m.Env.PyErr_Occurred(m)
	a = m.M
	if R == k {
		c = k
		d = k
		goto a
	}
	m.Env.PyErr_WriteUnraisable(m, l0)
	a = m.M
	q = 0
	c = q
	d = q
	goto a
j:
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 0
	r = 0
	l = Fn7097(m, f, b+8|4, -2147483648, r)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l
	s = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < s {
		goto d
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = t
	if t != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
d:
	if l != 0 {
		c = r
		d = l
		goto a
	}
	c = -1
	d = 0
	goto a
f:
	v = u
	goto g
}
func Fn7138(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var an, ao, ap, k, aq, b, f, ar, e, as, at, au, h, o, p, L int32
	var N, q, r, O, s, av, t, P, aw, Q, u, R, v, w, S, T int32
	var x, U, ax, c, l, ay, az, V, aA, d, aB, aC, aD, aE, W, aF int32
	var X, y, Y, z, A, Z, aa, B, ab, aG, i, ac, C, D, ad, aH int32
	var ae, E, g, aI, aJ, aK, n, F, af, G, ag, aL, ah, H, ai, aM int32
	var aj, j, I, aN, J, ak, aO, al, am, aP, aQ, aR, K int32
	an = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ao = m.G5
	if an == 2 {
		K = ao
		goto f
	}
	ap = m.G28
	k = Fn7143(m, l0, ap, 1)
	a = m.M
	if k != 0 {
		goto n
	}
	aq = m.G27
	b = m.Env.PyErr_Occurred(m)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(aq)))
	ar = m.G28
	if b == f {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(ar)))
	if b == e {
		goto c
	}
	as = *(*int32)(unsafe.Add(a, uint32(b)+4))
	at = *(*int32)(unsafe.Add(a, uint32(as)+84))
	if -1 < at {
		goto i
	}
	au = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if au&64 == 0 {
		goto i
	}
	if f == 0 {
		goto o
	}
	h = 1
	if b == f {
		c = h
		goto a
	}
	if b == e {
		c = h
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if o != 0 {
		goto p
	}
	p = b
q:
	if p == 0 {
		goto r
	}
	L = *(*int32)(unsafe.Add(a, uint32(p)+128))
	if L != f {
		p = L
		goto q
	}
	c = h
a:
	l = c
g:
	V = l
s:
	if V != 0 {
		goto c
	}
	aA = m.G74
	d = *(*int32)(unsafe.Add(a, uint32(aA)))
	if b == d {
		goto c
	}
	aB = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+84))
	if -1 < aC {
		goto h
	}
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if aD&64 == 0 {
		goto h
	}
	aE = *(*int32)(unsafe.Add(a, uint32(d)+4))
	W = *(*int32)(unsafe.Add(a, uint32(aE)+84))
	if -1 < W {
		goto j
	}
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(d)+87)))
	if aF&64 == 0 {
		goto j
	}
	X = 1
	if b == d {
		i = X
		goto d
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if y == 0 {
		goto t
	}
	Y = *(*int32)(unsafe.Add(a, uint32(y)+8))
	if 1 <= Y {
		goto u
	}
	ac = 0
v:
	J = ac
k:
	ak = 0
	if J == ak {
		K = ak
		goto f
	}
c:
	m.Env.PyErr_Clear(m)
	a = m.M
	aO = m.G5
	return aO
f:
	return K
n:
	al = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < al {
		goto l
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = am
	if am != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
l:
	aP = m.G1
	aQ = m.G6
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	m.Env.PyErr_SetString(m, aR, aP+7967)
	a = m.M
	K = 0
	goto f
i:
	ay = m.Env.PyErr_GivenExceptionMatches(m, b, f)
	a = m.M
	if ay != 0 {
		goto c
	}
	az = m.Env.PyErr_GivenExceptionMatches(m, b, e)
	a = m.M
	V = az
	goto s
o:
	Q = 1
	if b == e {
		c = Q
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if u == 0 {
		goto w
	}
	R = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if 1 <= R {
		goto x
	}
	l = 0
	goto g
r:
	av = m.G21
	if f == av {
		c = h
		goto a
	}
	t = b
y:
	if t == 0 {
		goto z
	}
	P = *(*int32)(unsafe.Add(a, uint32(t)+128))
	if P != e {
		t = P
		goto y
	}
	c = h
	goto a
p:
	N = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if !(1 <= N) {
		l = 0
		goto g
	}
	q = o + 16
	r = N + -1
A:
	O = *(*int32)(unsafe.Add(a, uint32(q)))
	s = base.B2i32(O == f) | base.B2i32(O == e)
	if s != 0 {
		c = s
		goto a
	}
	if r != 0 {
		q = q + 4
		r = r + -1
		goto A
	}
	c = s
	goto a
z:
	aw = m.G21
	l = base.B2i32(e == aw)
	goto g
w:
	x = b
B:
	if x == 0 {
		goto C
	}
	U = *(*int32)(unsafe.Add(a, uint32(x)+128))
	if U != e {
		x = U
		goto B
	}
	c = Q
	goto a
x:
	v = u + 16
	w = R + -1
D:
	S = *(*int32)(unsafe.Add(a, uint32(v)))
	T = base.B2i32(S == e)
	if S == e {
		c = T
		goto a
	}
	if w != 0 {
		v = v + 4
		w = w + -1
		goto D
	}
	c = T
	goto a
C:
	ax = m.G21
	c = base.B2i32(e == ax)
	goto a
h:
	aN = m.Env.PyErr_GivenExceptionMatches(m, b, d)
	a = m.M
	J = aN
	goto k
j:
	if W&67108864 == 0 {
		goto h
	}
	C = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 1 <= C {
		goto E
	}
	I = 0
m:
	J = I
	goto k
d:
	ac = i
	goto v
t:
	B = b
F:
	if B == 0 {
		goto G
	}
	ab = *(*int32)(unsafe.Add(a, uint32(B)+128))
	if ab != d {
		B = ab
		goto F
	}
	i = X
	goto d
u:
	z = y + 16
	A = Y + -1
H:
	Z = *(*int32)(unsafe.Add(a, uint32(z)))
	aa = base.B2i32(Z == d)
	if Z == d {
		i = aa
		goto d
	}
	if A != 0 {
		z = z + 4
		A = A + -1
		goto H
	}
	i = aa
	goto d
G:
	aG = m.G21
	i = base.B2i32(d == aG)
	goto d
E:
	D = d + 16
	ad = C
I:
	aH = *(*int32)(unsafe.Add(a, uint32(D)))
	if b == aH {
		goto J
	}
	ae = ad + -1
	if ae != 0 {
		D = D + 4
		ad = ae
		goto I
	}
	E = 0
K:
	g = *(*int32)(unsafe.Add(a, uint32(d+16+E<<2)))
	aI = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)+84))
	if -1 < aJ {
		goto b
	}
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(g)+87)))
	if aK&64 == 0 {
		goto b
	}
	n = 1
	if b == g {
		j = n
		goto e
	}
	F = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if F == 0 {
		goto L
	}
	af = *(*int32)(unsafe.Add(a, uint32(F)+8))
	if af < 1 {
		goto b
	}
	G = F + 16
	ag = af
M:
	aL = *(*int32)(unsafe.Add(a, uint32(G)))
	if aL == g {
		j = n
		goto e
	}
	ah = ag + -1
	if ah == 0 {
		goto b
	}
	G = G + 4
	ag = ah
	goto M
J:
	I = 1
	goto m
e:
	I = j
	goto m
N:
	j = 0
	goto e
b:
	aj = E + 1
	if aj != C {
		E = aj
		goto K
	}
	goto N
L:
	H = b
O:
	if H == 0 {
		goto P
	}
	ai = *(*int32)(unsafe.Add(a, uint32(H)+128))
	if ai != g {
		H = ai
		goto O
	}
	j = n
	goto e
P:
	aM = m.G21
	if g == aM {
		j = n
		goto e
	}
	goto b
	goto b
}
func Fn7139(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var an, ao, ap, k, aq, b, f, ar, e, as, at, au, h, o, p, L int32
	var N, q, r, O, s, av, t, P, aw, Q, u, R, v, w, S, T int32
	var x, U, ax, c, l, ay, az, V, aA, d, aB, aC, aD, aE, W, aF int32
	var X, y, Y, z, A, Z, aa, B, ab, aG, i, ac, C, D, ad, aH int32
	var ae, E, g, aI, aJ, aK, n, F, af, G, ag, aL, ah, H, ai, aM int32
	var aj, j, I, aN, J, ak, aO, al, am, aP, aQ, aR, K int32
	an = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ao = m.G5
	if an == 2 {
		K = ao
		goto f
	}
	ap = m.G28
	k = Fn7144(m, l0, ap, 1)
	a = m.M
	if k != 0 {
		goto n
	}
	aq = m.G27
	b = m.Env.PyErr_Occurred(m)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(aq)))
	ar = m.G28
	if b == f {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(ar)))
	if b == e {
		goto c
	}
	as = *(*int32)(unsafe.Add(a, uint32(b)+4))
	at = *(*int32)(unsafe.Add(a, uint32(as)+84))
	if -1 < at {
		goto i
	}
	au = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if au&64 == 0 {
		goto i
	}
	if f == 0 {
		goto o
	}
	h = 1
	if b == f {
		c = h
		goto a
	}
	if b == e {
		c = h
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if o != 0 {
		goto p
	}
	p = b
q:
	if p == 0 {
		goto r
	}
	L = *(*int32)(unsafe.Add(a, uint32(p)+128))
	if L != f {
		p = L
		goto q
	}
	c = h
a:
	l = c
g:
	V = l
s:
	if V != 0 {
		goto c
	}
	aA = m.G74
	d = *(*int32)(unsafe.Add(a, uint32(aA)))
	if b == d {
		goto c
	}
	aB = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+84))
	if -1 < aC {
		goto h
	}
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if aD&64 == 0 {
		goto h
	}
	aE = *(*int32)(unsafe.Add(a, uint32(d)+4))
	W = *(*int32)(unsafe.Add(a, uint32(aE)+84))
	if -1 < W {
		goto j
	}
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(d)+87)))
	if aF&64 == 0 {
		goto j
	}
	X = 1
	if b == d {
		i = X
		goto d
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if y == 0 {
		goto t
	}
	Y = *(*int32)(unsafe.Add(a, uint32(y)+8))
	if 1 <= Y {
		goto u
	}
	ac = 0
v:
	J = ac
k:
	ak = 0
	if J == ak {
		K = ak
		goto f
	}
c:
	m.Env.PyErr_Clear(m)
	a = m.M
	aO = m.G5
	return aO
f:
	return K
n:
	al = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < al {
		goto l
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = am
	if am != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
l:
	aP = m.G1
	aQ = m.G6
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	m.Env.PyErr_SetString(m, aR, aP+7967)
	a = m.M
	K = 0
	goto f
i:
	ay = m.Env.PyErr_GivenExceptionMatches(m, b, f)
	a = m.M
	if ay != 0 {
		goto c
	}
	az = m.Env.PyErr_GivenExceptionMatches(m, b, e)
	a = m.M
	V = az
	goto s
o:
	Q = 1
	if b == e {
		c = Q
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if u == 0 {
		goto w
	}
	R = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if 1 <= R {
		goto x
	}
	l = 0
	goto g
r:
	av = m.G21
	if f == av {
		c = h
		goto a
	}
	t = b
y:
	if t == 0 {
		goto z
	}
	P = *(*int32)(unsafe.Add(a, uint32(t)+128))
	if P != e {
		t = P
		goto y
	}
	c = h
	goto a
p:
	N = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if !(1 <= N) {
		l = 0
		goto g
	}
	q = o + 16
	r = N + -1
A:
	O = *(*int32)(unsafe.Add(a, uint32(q)))
	s = base.B2i32(O == f) | base.B2i32(O == e)
	if s != 0 {
		c = s
		goto a
	}
	if r != 0 {
		q = q + 4
		r = r + -1
		goto A
	}
	c = s
	goto a
z:
	aw = m.G21
	l = base.B2i32(e == aw)
	goto g
w:
	x = b
B:
	if x == 0 {
		goto C
	}
	U = *(*int32)(unsafe.Add(a, uint32(x)+128))
	if U != e {
		x = U
		goto B
	}
	c = Q
	goto a
x:
	v = u + 16
	w = R + -1
D:
	S = *(*int32)(unsafe.Add(a, uint32(v)))
	T = base.B2i32(S == e)
	if S == e {
		c = T
		goto a
	}
	if w != 0 {
		v = v + 4
		w = w + -1
		goto D
	}
	c = T
	goto a
C:
	ax = m.G21
	c = base.B2i32(e == ax)
	goto a
h:
	aN = m.Env.PyErr_GivenExceptionMatches(m, b, d)
	a = m.M
	J = aN
	goto k
j:
	if W&67108864 == 0 {
		goto h
	}
	C = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 1 <= C {
		goto E
	}
	I = 0
m:
	J = I
	goto k
d:
	ac = i
	goto v
t:
	B = b
F:
	if B == 0 {
		goto G
	}
	ab = *(*int32)(unsafe.Add(a, uint32(B)+128))
	if ab != d {
		B = ab
		goto F
	}
	i = X
	goto d
u:
	z = y + 16
	A = Y + -1
H:
	Z = *(*int32)(unsafe.Add(a, uint32(z)))
	aa = base.B2i32(Z == d)
	if Z == d {
		i = aa
		goto d
	}
	if A != 0 {
		z = z + 4
		A = A + -1
		goto H
	}
	i = aa
	goto d
G:
	aG = m.G21
	i = base.B2i32(d == aG)
	goto d
E:
	D = d + 16
	ad = C
I:
	aH = *(*int32)(unsafe.Add(a, uint32(D)))
	if b == aH {
		goto J
	}
	ae = ad + -1
	if ae != 0 {
		D = D + 4
		ad = ae
		goto I
	}
	E = 0
K:
	g = *(*int32)(unsafe.Add(a, uint32(d+16+E<<2)))
	aI = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)+84))
	if -1 < aJ {
		goto b
	}
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(g)+87)))
	if aK&64 == 0 {
		goto b
	}
	n = 1
	if b == g {
		j = n
		goto e
	}
	F = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if F == 0 {
		goto L
	}
	af = *(*int32)(unsafe.Add(a, uint32(F)+8))
	if af < 1 {
		goto b
	}
	G = F + 16
	ag = af
M:
	aL = *(*int32)(unsafe.Add(a, uint32(G)))
	if aL == g {
		j = n
		goto e
	}
	ah = ag + -1
	if ah == 0 {
		goto b
	}
	G = G + 4
	ag = ah
	goto M
J:
	I = 1
	goto m
e:
	I = j
	goto m
N:
	j = 0
	goto e
b:
	aj = E + 1
	if aj != C {
		E = aj
		goto K
	}
	goto N
L:
	H = b
O:
	if H == 0 {
		goto P
	}
	ai = *(*int32)(unsafe.Add(a, uint32(H)+128))
	if ai != g {
		H = ai
		goto O
	}
	j = n
	goto e
P:
	aM = m.G21
	if g == aM {
		j = n
		goto e
	}
	goto b
	goto b
}
func Fn7143(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var o, b, p, q, r, s, t, c, u, e, v, w, x, f, g, d int32
	var y, h, z, i, j, A, B, C, D, E, k, F, l, n int32
	_ = x
	o = m.G0
	b = o - 16
	m.G0 = b
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	switch p {
	case 0:
		goto d
	default:
	case 2:
		goto e
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	g = q
f:
	d = 0
	switch l2 + -1 {
	case 0:
		i = d
		j = d
		goto a
	case 1:
		h = d
		goto b
	case 2:
		goto g
	default:
	}
	C = m.G1
	D = m.G15
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	m.Env.PyErr_SetString(m, E, C+12433)
	a = m.M
	k = 0
h:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	l = Fn7145(m, F, k, 0)
	a = m.M
	if l != 0 {
		n = l
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 2
c:
	n = 0
i:
	m.G0 = b + 16
	return n
d:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(c)+70)))
	if u == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 2
	e = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 4593
	v = m.G6
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	x = m.Env.PyErr_Format(m, w, e+44664, b)
	a = m.M
	goto c
e:
	r = m.G1
	s = m.G6
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	m.Env.PyErr_SetString(m, t, r+99781)
	a = m.M
	goto c
j:
	f = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+70)) = uint8(f)
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = f
	g = c
	goto f
a:
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = Fn7129(m, g, A, i, j, 0, 1)
	a = m.M
	k = B
	goto h
b:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	i = z
	j = h
	goto a
g:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	h = y
	goto b
}
func Fn7144(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var Y, i, Z, aa, ab, ac, ad, l, ae, af, y, z, ag, ah, ai, A int32
	var B, n, aj, C, ak, D, E, al, f, am, an, ao, ap, aq, ar, as int32
	var F, at, G, au, H, av, I, J, aw, K, L, ax, ay, az, N, aA int32
	var j, b, aB, g, aC, d, aD, aE, aF, h, o, p, O, P, q, r int32
	var Q, s, aG, t, R, aH, S, u, T, v, w, U, V, x, W, aI int32
	var c, k, aJ, aK, X, aL, aM, e int32
	_ = ai
	Y = m.G0
	i = Y - 16
	m.G0 = i
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	switch Z {
	case 0:
		goto k
	default:
	case 2:
		goto l
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	B = aa
m:
	n = 0
	switch l2 + -1 {
	case 0:
		D = n
		E = n
		goto e
	case 1:
		C = n
		goto f
	case 2:
		goto n
	default:
	}
	aq = m.G1
	ar = m.G15
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	m.Env.PyErr_SetString(m, as, aq+12433)
	a = m.M
	F = 0
	at = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if at == F {
		goto g
	}
	G = F
o:
	au = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	H = Fn7145(m, au, G, 0)
	a = m.M
	if H != 0 {
		e = H
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 2
	av = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	I = 0
	*(*uint8)(unsafe.Add(a, uint32(av)+70)) = uint8(I)
	e = I
b:
	m.G0 = i + 16
	return e
k:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(l)+70)))
	if ae == 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 2
	af = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	y = m.G1
	if af != 0 {
		goto q
	}
	z = 50418
r:
	*(*int32)(unsafe.Add(a, uint32(i))) = y + z
	ag = m.G6
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	ai = m.Env.PyErr_Format(m, ah, y+44664, i)
	a = m.M
	e = 0
	goto b
l:
	ab = m.G1
	ac = m.G6
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	m.Env.PyErr_SetString(m, ad, ab+99734)
	a = m.M
	e = 0
	goto b
p:
	A = 1
	*(*uint8)(unsafe.Add(a, uint32(l)+70)) = uint8(A)
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = A
	B = l
	goto m
q:
	z = 3771
	goto r
h:
	b = m.Env.PyErr_Occurred(m)
	a = m.M
	if b == 0 {
		e = j
		goto b
	}
	aB = m.G74
	g = *(*int32)(unsafe.Add(a, uint32(aB)))
	aC = m.G28
	if b == g {
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32(aC)))
	if b == d {
		goto c
	}
	aD = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(aD)+84))
	if -1 < aE {
		goto i
	}
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if aF&64 == 0 {
		goto i
	}
	if g == 0 {
		goto s
	}
	h = 1
	if b == g {
		c = h
		goto a
	}
	if b == d {
		c = h
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if o != 0 {
		goto t
	}
	p = b
u:
	if p == 0 {
		goto v
	}
	O = *(*int32)(unsafe.Add(a, uint32(p)+128))
	if O != g {
		p = O
		goto u
	}
	c = h
a:
	k = c
d:
	X = k
w:
	if X == 0 {
		e = j
		goto b
	}
c:
	m.Env.PyErr_Clear(m)
	a = m.M
	aL = m.G27
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	m.Env.PyErr_SetNone(m, aM)
	a = m.M
	e = j
	goto b
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 2
	N = 0
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(aA)+70)) = uint8(N)
	j = N
	goto h
x:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 2
	J = 0
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(aw)+70)) = uint8(J)
	K = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < K {
		goto j
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = L
	if L != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
j:
	ax = m.G1
	ay = m.G6
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	m.Env.PyErr_SetString(m, az, ax+7929)
	a = m.M
	e = J
	goto b
e:
	al = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = Fn7129(m, B, al, D, E, 0, 1)
	a = m.M
	am = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if am != 0 {
		G = f
		goto o
	}
	if f == 0 {
		goto g
	}
	an = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[71])))
	if ao == ap {
		goto x
	}
	j = f
	goto h
f:
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	D = ak
	E = C
	goto e
n:
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	C = aj
	goto f
i:
	aJ = m.Env.PyErr_GivenExceptionMatches(m, b, g)
	a = m.M
	if aJ != 0 {
		goto c
	}
	aK = m.Env.PyErr_GivenExceptionMatches(m, b, d)
	a = m.M
	X = aK
	goto w
s:
	S = 1
	if b == d {
		c = S
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if u == 0 {
		goto y
	}
	T = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if 1 <= T {
		goto z
	}
	k = 0
	goto d
v:
	aG = m.G21
	if g == aG {
		c = h
		goto a
	}
	t = b
A:
	if t == 0 {
		goto B
	}
	R = *(*int32)(unsafe.Add(a, uint32(t)+128))
	if R != d {
		t = R
		goto A
	}
	c = h
	goto a
t:
	P = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if !(1 <= P) {
		k = 0
		goto d
	}
	q = o + 16
	r = P + -1
C:
	Q = *(*int32)(unsafe.Add(a, uint32(q)))
	s = base.B2i32(Q == g) | base.B2i32(Q == d)
	if s != 0 {
		c = s
		goto a
	}
	if r != 0 {
		q = q + 4
		r = r + -1
		goto C
	}
	c = s
	goto a
B:
	aH = m.G21
	k = base.B2i32(d == aH)
	goto d
y:
	x = b
D:
	if x == 0 {
		goto E
	}
	W = *(*int32)(unsafe.Add(a, uint32(x)+128))
	if W != d {
		x = W
		goto D
	}
	c = S
	goto a
z:
	v = u + 16
	w = T + -1
F:
	U = *(*int32)(unsafe.Add(a, uint32(v)))
	V = base.B2i32(U == d)
	if U == d {
		c = V
		goto a
	}
	if w != 0 {
		v = v + 4
		w = w + -1
		goto F
	}
	c = V
	goto a
E:
	aI = m.G21
	c = base.B2i32(d == aI)
	goto a
}
func Fn7329(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var I, cx, b, d, cy, cz, aA, cA, cB, cC, cD, aB, ad, cE, aC, cF int32
	var cG, e, cH, cI, cJ, cK, aD, ae, af, ag, ah, aE, aF, aG, aH, aI int32
	var aJ, aK, cL, ai, cM, J, aL, aM, cN, cO, cP, aj, o, cQ, aN, cR int32
	var aO, cS, cT, g, p, aP, aQ, cU, cV, T, ak, aR, aS, aT, aU, K int32
	var y, aV, aW, al, j, aX, aY, aZ, a0, a1, cW, a2, a3, q, cX, a4 int32
	var a5, a6, h, cY, a7, a8, r, a9, ba, bb, U, cZ, bc, s, c0, V int32
	var am, bd, be, bf, bg, z, L, bh, bi, an, i, bj, bk, bl, bm, bn int32
	var bo, bp, c1, ao, t, c2, bq, ap, br, aq, bs, c3, A, B, C, bt int32
	var bu, c4, c5, W, bv, bw, bx, by, u, bz, bA, c6, c7, D, bB, bC int32
	var bD, bE, bF, bG, bH, c8, ar, E, F, k, G, as, bI, bJ, bK, bL int32
	var bM, bN, bO, bP, bQ, c9, bR, da, bS, db, dc, dd, bT, de, df, dg int32
	var dh, H, bU, bV, bW, bX, di, dj, bY, bZ, dk, dl, X, N, O, v int32
	var P, b0, dm, dn, do, Q, l, b1, b2, b3, b4, dp, dq, dr, ds, dt int32
	var at, b5, b6, du, dv, dw, dx, au, dy, av, dz, dA, w, b7, b8, dB int32
	var dC, f, b9, ca, dD, R, dE, dF, aw, dG, dH, dI, dJ, cb, n, dK int32
	var dL, dM, dN, dO, ax, cc, cd, S, ce, cf, cg, dP, ch, ay, dQ, ci int32
	var dR, dS, dT, dU, cj, dV, ck, az, dW, cl, dX, dY, Y, Z, cm, cn int32
	var c, aa, co, cp, x, ab, cq, cr, ac, cs, ct, dZ, cu, d0, cv int32
	var cw int64
	I = 0
	cx = m.G0
	b = cx - 32
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = I
	cy = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch cy {
	case 0:
		goto U
	case 1:
		goto V
	default:
		cv = I
	}
W:
	m.G0 = b + 32
	return cv
s:
	d0 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	cv = d0
	goto W
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn7114(m, l0)
	a = m.M
	goto s
b:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if ab == 0 {
		goto h
	}
	cq = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cq {
		goto h
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = cr
	if cr != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
h:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if ac == 0 {
		goto i
	}
	cs = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cs {
		goto i
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = ct
	if ct != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
i:
	dZ = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if dZ == 0 {
		goto c
	}
	Fn7306(m, 0)
	a = m.M
	cu = m.G1
	Fn7086(m, cu+63897, x, cu+964)
	a = m.M
	goto c
a:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if aa == 0 {
		x = c
		goto b
	}
	co = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < co {
		x = c
		goto b
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = cp
	if cp != 0 {
		x = c
		goto b
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
	x = c
	goto b
j:
	dV = m.G1
	ck = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[72])))
	az = *(*int32)(unsafe.Add(a, uint32(d)+16))
	dW = *(*int32)(unsafe.Add(a, uint32(az)+4))
	cl = *(*int32)(unsafe.Add(a, uint32(dW)+72))
	if cl == 0 {
		goto X
	}
	dX = m.T0[cl].(func(*base.Module, int32, int32) int32)(m, az, ck)
	a = m.M
	Y = dX
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = Y
	if Y != 0 {
		goto Z
	}
	c = 346
	goto a
d:
	w = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = w
	b7 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < b7 {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = b7 + 1
aa:
	b8 = m.G1
	dB = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = dB
	dC = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[74])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = w
	f = m.Env.PyObject_VectorcallMethod(m, dC, b+4, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = f
	b9 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < b9 {
		goto t
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = ca
	if ca != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
t:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	if f != 0 {
		goto ab
	}
	x = 343
	goto b
e:
	b0 = m.G1
	Fn7086(m, b0+63870, X, b0+964)
	a = m.M
	Fn7087(m, l1, b+20, b+24, b+16)
	a = m.M
	dm = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dm
	dn = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = dn
	do = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = do
	Q = m.Env.PyTuple_FromArray(m, b+4, int32(3))
	a = m.M
	if Q == 0 {
		goto k
	}
	l = Fn7140(m, v, Q, 0)
	a = m.M
	b1 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < b1 {
		goto u
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = b2
	if b2 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
u:
	b3 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < b3 {
		goto v
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = b4
	if b4 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
v:
	if l == 0 {
		goto k
	}
	dp = m.G9
	if l == dp {
		goto w
	}
	dq = m.G10
	if l == dq {
		goto w
	}
	dr = m.G5
	if l != dr {
		goto ac
	}
w:
	ds = m.G9
	at = base.B2i32(l == ds)
ad:
	b5 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < b5 {
		goto x
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = b6
	if b6 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
x:
	if at < 0 {
		goto k
	}
	if at != 0 {
		goto ae
	}
	du = m.Env.PyThreadState_Get(m)
	a = m.M
	dv = *(*int32)(unsafe.Add(a, uint32(b)+20))
	dw = *(*int32)(unsafe.Add(a, uint32(b)+24))
	dx = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Fn7132(m, du, dv, dw, dx)
	a = m.M
	au = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = au
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = au
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = au
k:
	Fn7088(m, l1, O, N, P)
	a = m.M
	c = 339
	goto a
af:
	dk = m.G4
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	m.Env.PyErr_SetObject(m, dl, a3)
	a = m.M
	c = p
	goto a
l:
	bY = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bY {
		c = p
		goto a
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bZ
	if bZ != 0 {
		c = p
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	c = p
	goto a
ag:
	di = m.G4
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	m.Env.PyErr_SetObject(m, dj, a8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	goto l
m:
	as = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = ar
	bI = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < bI {
		goto y
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = bJ
	if bJ != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
y:
	bK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bK
	if F == bK {
		goto n
	}
	bL = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bL {
		goto n
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bM
	if bM != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
n:
	if E == 0 {
		goto o
	}
	bN = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bN {
		goto o
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bO
	if bO != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
o:
	if G == 0 {
		goto p
	}
	bP = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bP {
		goto p
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bQ
	if bQ != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
p:
	if k == 0 {
		goto d
	}
	c9 = m.G1
	bR = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[75])))
	da = *(*int32)(unsafe.Add(a, uint32(k)+4))
	bS = *(*int32)(unsafe.Add(a, uint32(da)+64))
	if bS != 0 {
		goto ah
	}
	db = m.Env.PyObject_Call(m, k, bR, int32(0))
	a = m.M
	H = db
z:
	bU = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bU {
		goto A
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bV
	if bV != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
A:
	if H != 0 {
		goto ai
	}
	c = 339
	goto a
B:
	aG = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aG {
		goto C
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aH
	if aH != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
C:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	if aF != 0 {
		goto j
	}
	aI = m.Env.PyDict_New(m)
	a = m.M
	if aI != 0 {
		goto aj
	}
	x = 336
	goto b
V:
	ae = *(*int32)(unsafe.Add(a, uint32(d)+24))
	af = *(*int32)(unsafe.Add(a, uint32(d)+20))
	cw = 0
	*(*int64)(unsafe.Add(a, uint32(d)+20)) = cw
	ag = *(*int32)(unsafe.Add(a, uint32(d)+32))
	ah = *(*int32)(unsafe.Add(a, uint32(d)+28))
	*(*int64)(unsafe.Add(a, uint32(d)+28)) = cw
	if l2 != 0 {
		goto ak
	}
	X = 341
	N = ah
	O = ae
	v = af
	P = ag
	goto e
U:
	cz = m.G5
	if l2 == cz {
		goto al
	}
	aA = 334
	if l2 == 0 {
		c = aA
		goto a
	}
	cA = m.G1
	cB = m.G15
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	m.Env.PyErr_SetString(m, cC, cA+54604)
	a = m.M
	c = aA
	goto a
al:
	cD = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[72])))
	ad = *(*int32)(unsafe.Add(a, uint32(d)+16))
	cE = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(cE)+72))
	if aC == 0 {
		goto am
	}
	cF = m.T0[aC].(func(*base.Module, int32, int32) int32)(m, ad, aB)
	a = m.M
	e = cF
an:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	if e != 0 {
		goto ao
	}
	x = 335
	goto b
am:
	cG = m.Env.PyObject_GetAttr(m, ad, aB)
	a = m.M
	e = cG
	goto an
ao:
	cH = m.G9
	if e == cH {
		goto D
	}
	cI = m.G10
	if e == cI {
		goto D
	}
	cJ = m.G5
	if e != cJ {
		goto ap
	}
D:
	cK = m.G9
	aF = base.B2i32(e == cK)
	goto B
ap:
	aD = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if 0 <= aD {
		aF = aD
		goto B
	}
	c = 335
	goto a
ak:
	aE = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < aE {
		ar = l2
		E = ah
		F = ae
		k = af
		G = ag
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = aE + 1
	ar = l2
	E = ah
	F = ae
	k = af
	G = ag
	goto m
aj:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aI
	aJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aJ
	aK = m.G1
	cL = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[76])))
	ai = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[77])))
	cM = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	J = m.Env.X_PyDict_GetItem_KnownHash(m, cL, ai, cM)
	a = m.M
	if J == aJ {
		goto aq
	}
	aL = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < aL {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = aL + 1
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = J
	o = J
as:
	cQ = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[78])))
	cR = *(*int32)(unsafe.Add(a, uint32(o)+4))
	aO = *(*int32)(unsafe.Add(a, uint32(cR)+72))
	if aO == 0 {
		goto at
	}
	cS = m.T0[aO].(func(*base.Module, int32, int32) int32)(m, o, aN)
	a = m.M
	g = cS
au:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = g
	p = 339
	if g == 0 {
		c = p
		goto a
	}
	aP = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aP {
		goto E
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aQ
	if aQ != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
E:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	cU = *(*int32)(unsafe.Add(a, uint32(g)+4))
	cV = m.G23
	if cU == cV {
		goto av
	}
	K = g
	y = 0
	aV = b + 8
	aW = -2147483648
aw:
	al = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = al
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = y
	j = Fn7097(m, K, aV, aW, al)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	if y == al {
		goto q
	}
	aX = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aX {
		goto q
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aY
	if aY != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
q:
	aZ = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < aZ {
		goto F
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = a0
	if a0 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
F:
	a1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = a1
	if j == a1 {
		c = p
		goto a
	}
	cW = m.G1
	a2 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	a3 = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[79])))
	q = m.Env.X_PyType_Lookup(m, a2, a3)
	a = m.M
	if q == 0 {
		goto af
	}
	cX = *(*int32)(unsafe.Add(a, uint32(q)+4))
	a4 = *(*int32)(unsafe.Add(a, uint32(cX)+136))
	if a4 != 0 {
		goto ax
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < a5 {
		h = q
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = a5 + 1
	h = q
G:
	cY = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	a8 = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[80])))
	r = m.Env.X_PyType_Lookup(m, a7, a8)
	a = m.M
	if r == 0 {
		goto ag
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(r)+4))
	ba = *(*int32)(unsafe.Add(a, uint32(a9)+136))
	if ba != 0 {
		goto ay
	}
	bb = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bb {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = bb + 1
az:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = r
	bc = a9
	s = r
aA:
	c0 = m.G23
	if bc == c0 {
		goto aB
	}
	z = 0
	L = s
	bh = b + 8
	bi = -2147483648
aC:
	an = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = an
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = z
	i = Fn7097(m, L, bh, bi, an)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = i
	if z == an {
		goto r
	}
	bj = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bj {
		goto r
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bk
	if bk != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
r:
	bl = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bl {
		goto H
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bm
	if bm != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
H:
	bn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bn
	if i == bn {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	bo = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bo {
		goto I
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bp
	if bp != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
I:
	c1 = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	ao = c1
aD:
	t = *(*int32)(unsafe.Add(a, uint32(ao)))
	if t == 0 {
		goto aE
	}
	c2 = m.G5
	if t != c2 {
		goto aF
	}
aE:
	bq = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	if bq != 0 {
		ao = bq
		goto aD
	}
	ap = 0
	A = ap
	B = ap
	C = ap
aG:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	bt = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bt {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = bt + 1
aH:
	bu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bu
	c4 = m.G1
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i
	W = m.Env.PyObject_VectorcallMethod(m, c5, b+4, int32(-2147483647), bu)
	a = m.M
	bv = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bv {
		goto J
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bw
	if bw != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
J:
	if W != 0 {
		goto aI
	}
	X = 340
	N = A
	O = B
	v = h
	P = C
	goto e
aq:
	aM = m.Env.PyErr_Occurred(m)
	a = m.M
	if aM == 0 {
		goto K
	}
	cN = m.G18
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	cP = m.Env.PyErr_GivenExceptionMatches(m, aM, cO)
	a = m.M
	if cP != 0 {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	c = 339
	goto a
K:
	aj = Fn7102(m, ai)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aj
	if aj != 0 {
		o = aj
		goto as
	}
	c = 339
	goto a
aJ:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto K
at:
	cT = m.Env.PyObject_GetAttr(m, o, aN)
	a = m.M
	g = cT
	goto au
av:
	T = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ak = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aR = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < aR {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = aR + 1
aK:
	aS = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < aS {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = aS + 1
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = T
	aT = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aT {
		goto L
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aU
	if aU != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
L:
	K = T
	y = ak
	aV = b + 4
	aW = 1
	goto aw
ax:
	a6 = m.T0[a4].(func(*base.Module, int32, int32, int32) int32)(m, q, j, a2)
	a = m.M
	if a6 == 0 {
		c = p
		goto a
	}
	h = a6
	goto G
ay:
	U = m.T0[ba].(func(*base.Module, int32, int32, int32) int32)(m, r, j, a7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = U
	if U == 0 {
		goto l
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(U)+4))
	bc = cZ
	s = U
	goto aA
aB:
	V = *(*int32)(unsafe.Add(a, uint32(s)+8))
	am = *(*int32)(unsafe.Add(a, uint32(s)+12))
	bd = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < bd {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = bd + 1
aM:
	be = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < be {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = be + 1
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = V
	bf = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bf {
		goto M
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bg
	if bg != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
M:
	z = am
	L = V
	bh = b + 4
	bi = 1
	goto aC
aF:
	br = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < br {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = br + 1
aO:
	aq = *(*int32)(unsafe.Add(a, uint32(t)+4))
	bs = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < bs {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = bs + 1
aP:
	c3 = m.Env.PyException_GetTraceback(m, t)
	a = m.M
	A = t
	B = aq
	C = c3
	goto aG
aI:
	bx = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < bx {
		goto N
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = by
	if by != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
N:
	u = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = u
	bz = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bz {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = bz + 1
aQ:
	bA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bA
	c6 = m.G1
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = u
	D = m.Env.PyObject_VectorcallMethod(m, c7, b+4, int32(-2147483647), bA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = D
	bB = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bB {
		goto O
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bC
	if bC != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
O:
	bD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bD
	bE = 341
	if D == bD {
		X = bE
		N = A
		O = B
		v = h
		P = C
		goto e
	}
	bF = Fn7314(m, l0, D, b+28)
	a = m.M
	bG = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bG {
		goto P
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bH
	if bH != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
P:
	if bF == 1 {
		goto aR
	}
	if bF != 0 {
		X = bE
		N = A
		O = B
		v = h
		P = C
		goto e
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	ar = c8
	E = A
	F = B
	k = h
	G = C
	goto m
aR:
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = C
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = A
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = B
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = h
	Fn7125(m, l0+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto s
ah:
	dc = m.G1
	dd = m.Env.Py_EnterRecursiveCall(m, dc+10430)
	a = m.M
	if dd != 0 {
		goto Q
	}
	bT = m.T0[bS].(func(*base.Module, int32, int32, int32) int32)(m, k, bR, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if bT != 0 {
		H = bT
		goto z
	}
	de = m.Env.PyErr_Occurred(m)
	a = m.M
	if de != 0 {
		goto Q
	}
	df = m.G1
	dg = m.G19
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	m.Env.PyErr_SetString(m, dh, df+41256)
	a = m.M
Q:
	H = 0
	goto z
ai:
	bW = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bW {
		goto d
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bX
	if bX != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	goto d
ae:
	dy = *(*int32)(unsafe.Add(a, uint32(b)+20))
	Fn7063(m, dy)
	a = m.M
	av = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = av
	dz = *(*int32)(unsafe.Add(a, uint32(b)+24))
	Fn7063(m, dz)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = av
	dA = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Fn7063(m, dA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = av
	Fn7088(m, l1, O, N, P)
	a = m.M
	goto d
ac:
	dt = m.Env.PyObject_IsTrue(m, l)
	a = m.M
	at = dt
	goto ad
ab:
	dD = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[83])))
	dE = m.G5
	if R != dE {
		goto aS
	}
	dF = m.G5
	if f != dF {
		goto f
	}
	S = 1
g:
	ce = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ce {
		goto R
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cf
	if cf != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
R:
	cg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = cg
	if S == cg {
		goto j
	}
	dP = m.G1
	ch = *(*int32)(unsafe.Add(a, uint32(dP)+uint32(_consts[72])))
	ay = *(*int32)(unsafe.Add(a, uint32(d)+16))
	dQ = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	ci = *(*int32)(unsafe.Add(a, uint32(dQ)+76))
	if ci == 0 {
		goto aT
	}
	dR = m.G9
	dS = m.T0[ci].(func(*base.Module, int32, int32, int32) int32)(m, ay, ch, dR)
	a = m.M
	cj = dS
aU:
	if 0 <= cj {
		goto j
	}
	c = 344
	goto a
f:
	cb = 343
	n = m.Env.PyObject_RichCompare(m, f, R, int32(2))
	a = m.M
	if n == 0 {
		c = cb
		goto a
	}
	dK = m.G9
	if n == dK {
		goto S
	}
	dL = m.G10
	if n == dL {
		goto S
	}
	dM = m.G5
	if n != dM {
		goto aV
	}
S:
	dN = m.G9
	ax = base.B2i32(n == dN)
aW:
	cc = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cc {
		goto T
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cd
	if cd != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
T:
	if ax < 0 {
		c = cb
		goto a
	}
	S = ax
	goto g
aS:
	aw = *(*int32)(unsafe.Add(a, uint32(f)+4))
	dG = m.G34
	if aw == dG {
		goto f
	}
	dH = m.G12
	if aw != dH {
		goto aX
	}
	if f != R {
		goto f
	}
	S = 1
	goto g
aX:
	dI = m.G14
	if aw != dI {
		goto f
	}
	if f == R {
		S = 1
		goto g
	}
	dJ = m.Env.PyUnicode_Equal(m, f, R)
	a = m.M
	S = base.B2i32(dJ != 0)
	goto g
aV:
	dO = m.Env.PyObject_IsTrue(m, n)
	a = m.M
	ax = dO
	goto aW
aT:
	dT = m.G9
	dU = m.Env.PyObject_SetAttr(m, ay, ch, dT)
	a = m.M
	cj = dU
	goto aU
X:
	dY = m.Env.PyObject_GetAttr(m, az, ck)
	a = m.M
	Y = dY
	goto Y
Z:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = Y
	if Z == 0 {
		goto c
	}
	cm = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cm {
		goto c
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = cn
	if cn != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
	goto c
}
func Fn7391(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ae, af, e, A, ag, B, j, C, D, E, F, ah, ai, G, H, aj int32
	var o, I, J, ak, f, b, al, d, am, an, ao, h, p, q, K, L int32
	var r, s, N, t, ap, u, O, aq, P, v, Q, w, x, R, S, y int32
	var T, ar, c, k, as, at, U, l, i, V, W, X, au, Y, av, n int32
	var Z, aa, z, aw, ab, ax, ay, az, ac, ad, aA, g int32
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+60)))
	af = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(af)
	if ae == 0 {
		goto i
	}
	Fn7393(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
j:
	g = -1
b:
	return g
i:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if e == 0 {
		goto k
	}
	A = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < A {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = A + 1
l:
	ag = Fn7408(m, e)
	a = m.M
	B = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = B
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if j == B {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	C = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < C {
		goto c
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = D
	if D != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
c:
	E = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < E {
		goto f
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = F
	if F != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
f:
	if ag != 0 {
		goto m
	}
k:
	ah = m.G28
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	m.Env.PyErr_SetNone(m, ai)
	a = m.M
m:
	G = 0
	H = 1
	aj = Fn7396(m, l0, G, l1, H)
	a = m.M
	switch aj + H {
	case 0:
		goto n
	case 1:
		goto o
	default:
	}
	av = *(*int32)(unsafe.Add(a, uint32(l1)))
	n = av
p:
	Z = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < Z {
		goto g
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aa
	if aa != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
g:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
	z = m.G1
	aw = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[84])))
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[85])))
	ay = m.G6
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	if ab == aw {
		goto q
	}
	ac = 7935
r:
	if ab == ax {
		goto s
	}
	ad = ac
t:
	m.Env.PyErr_SetString(m, az, z+ad)
	a = m.M
	aA = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(aA)
	goto j
o:
	X = *(*int32)(unsafe.Add(a, uint32(l1)))
	au = m.G5
	if X != au {
		n = X
		goto p
	}
	Y = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(Y)
	return Y
n:
	o = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	I = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(I)
	J = *(*int32)(unsafe.Add(a, uint32(o)+88))
	if J == I {
		g = G
		goto b
	}
	ak = m.G28
	f = *(*int32)(unsafe.Add(a, uint32(ak)))
	b = *(*int32)(unsafe.Add(a, uint32(J)+4))
	al = m.G27
	if b == f {
		goto d
	}
	d = *(*int32)(unsafe.Add(a, uint32(al)))
	if b == d {
		goto d
	}
	am = *(*int32)(unsafe.Add(a, uint32(b)+4))
	an = *(*int32)(unsafe.Add(a, uint32(am)+84))
	if -1 < an {
		goto h
	}
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if ao&64 == 0 {
		goto h
	}
	if f == 0 {
		goto u
	}
	h = 1
	if b == f {
		c = h
		goto a
	}
	if b == d {
		c = h
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if p != 0 {
		goto v
	}
	q = b
w:
	if q == 0 {
		goto x
	}
	K = *(*int32)(unsafe.Add(a, uint32(q)+128))
	if K != f {
		q = K
		goto w
	}
	c = h
a:
	k = c
e:
	U = k
y:
	if U == 0 {
		g = -1
		goto b
	}
d:
	l = *(*int32)(unsafe.Add(a, uint32(o)+88))
	i = 0
	*(*int32)(unsafe.Add(a, uint32(o)+88)) = i
	if l == i {
		g = i
		goto b
	}
	V = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < V {
		g = i
		goto b
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = W
	if W != 0 {
		g = i
		goto b
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	return 0
h:
	as = m.Env.PyErr_GivenExceptionMatches(m, b, f)
	a = m.M
	if as != 0 {
		goto d
	}
	at = m.Env.PyErr_GivenExceptionMatches(m, b, d)
	a = m.M
	U = at
	goto y
u:
	P = 1
	if b == d {
		c = P
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if v == 0 {
		goto z
	}
	Q = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if 1 <= Q {
		goto A
	}
	k = 0
	goto e
x:
	ap = m.G21
	if f == ap {
		c = h
		goto a
	}
	u = b
B:
	if u == 0 {
		goto C
	}
	O = *(*int32)(unsafe.Add(a, uint32(u)+128))
	if O != d {
		u = O
		goto B
	}
	c = h
	goto a
v:
	L = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if !(1 <= L) {
		k = 0
		goto e
	}
	r = p + 16
	s = L + -1
D:
	N = *(*int32)(unsafe.Add(a, uint32(r)))
	t = base.B2i32(N == f) | base.B2i32(N == d)
	if t != 0 {
		c = t
		goto a
	}
	if s != 0 {
		r = r + 4
		s = s + -1
		goto D
	}
	c = t
	goto a
C:
	aq = m.G21
	k = base.B2i32(d == aq)
	goto e
z:
	y = b
E:
	if y == 0 {
		goto F
	}
	T = *(*int32)(unsafe.Add(a, uint32(y)+128))
	if T != d {
		y = T
		goto E
	}
	c = P
	goto a
A:
	w = v + 16
	x = Q + -1
G:
	R = *(*int32)(unsafe.Add(a, uint32(w)))
	S = base.B2i32(R == d)
	if R == d {
		c = S
		goto a
	}
	if x != 0 {
		w = w + 4
		x = x + -1
		goto G
	}
	c = S
	goto a
F:
	ar = m.G21
	c = base.B2i32(d == ar)
	goto a
q:
	ac = 7929
	goto r
s:
	ad = 7967
	goto t
}
func Fn7402(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var aB, b, aC, aD, c, H, aE, d, aF, aG, aH, aI, I, aJ, J, u int32
	var K, v, w, L, N, x, O, aK, k, P, y, z, Q, aL, R, A int32
	var g, aM, aN, aO, p, B, S, C, T, aP, U, D, V, aQ, W, l int32
	var E, aR, q, aS, X, Y, Z, r, aa, ab, ac, F, aT, aU, ad, aV int32
	var aW, aX, ae, aY, aZ, a0, f, af, ag, a1, ah, a2, ai, a3, a4, a5 int32
	var aj, a6, a7, a8, a9, ak, ba, e, al, am, h, an, ao, bb, G, s int32
	var ap, aq, bc, bd, n, ar, be, as, at, bf, i, bg, bh, bi, au, av int32
	var aw, t, bj, j, bk, bl, bm, ax, ay, az, aA, o int32
	_, _ = a0, bd
	aB = m.G0
	b = aB - 32
	m.G0 = b
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+60)))
	aD = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(aD)
	if aC == 0 {
		goto u
	}
	Fn7393(m, l0)
	a = m.M
a:
	o = 0
f:
	m.G0 = b + 32
	return o
u:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if c == 0 {
		goto h
	}
	H = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < H {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = H + 1
v:
	aE = m.G28
	d = *(*int32)(unsafe.Add(a, uint32(aE)))
	if l1 == d {
		q = 1
		goto i
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aG = *(*int32)(unsafe.Add(a, uint32(aF)+84))
	if -1 < aG {
		goto j
	}
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+87)))
	if aH&64 == 0 {
		goto j
	}
	aI = *(*int32)(unsafe.Add(a, uint32(d)+4))
	I = *(*int32)(unsafe.Add(a, uint32(aI)+84))
	if -1 < I {
		goto n
	}
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(d)+87)))
	if aJ&64 == 0 {
		goto n
	}
	J = 1
	if l1 == d {
		k = J
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)+172))
	if u == 0 {
		goto w
	}
	K = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if 1 <= K {
		goto x
	}
	P = 0
y:
	q = P
i:
	if l5 == 0 {
		goto o
	}
	if q == 0 {
		goto o
	}
	aS = Fn7408(m, c)
	a = m.M
	X = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < X {
		goto p
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Y
	if Y != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
p:
	Z = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = Z
	r = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if r == Z {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	aa = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aa {
		goto k
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ab
	if ab != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
k:
	if 0 <= aS {
		goto h
	}
z:
	t = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = t
	bj = Fn7396(m, l0, t, b, t)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(t)
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	switch bj {
	case 0:
		goto A
	case 1:
		o = j
		goto f
	default:
		goto a
	}
q:
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
	goto a
h:
	Fn7410(m, l1, l2, l3)
	a = m.M
	goto z
j:
	aR = m.Env.PyErr_GivenExceptionMatches(m, l1, d)
	a = m.M
	q = aR
	goto i
n:
	if I&67108864 == 0 {
		goto j
	}
	y = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 1 <= y {
		goto B
	}
	E = 0
r:
	q = E
	goto i
b:
	P = k
	goto y
w:
	x = l1
C:
	if x == 0 {
		goto D
	}
	O = *(*int32)(unsafe.Add(a, uint32(x)+128))
	if O != d {
		x = O
		goto C
	}
	k = J
	goto b
x:
	v = u + 16
	w = K + -1
E:
	L = *(*int32)(unsafe.Add(a, uint32(v)))
	N = base.B2i32(L == d)
	if L == d {
		k = N
		goto b
	}
	if w != 0 {
		v = v + 4
		w = w + -1
		goto E
	}
	k = N
	goto b
D:
	aK = m.G21
	k = base.B2i32(d == aK)
	goto b
B:
	z = d + 16
	Q = y
F:
	aL = *(*int32)(unsafe.Add(a, uint32(z)))
	if l1 == aL {
		goto G
	}
	R = Q + -1
	if R != 0 {
		z = z + 4
		Q = R
		goto F
	}
	A = 0
H:
	g = *(*int32)(unsafe.Add(a, uint32(d+16+A<<2)))
	aM = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aN = *(*int32)(unsafe.Add(a, uint32(aM)+84))
	if -1 < aN {
		goto c
	}
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(g)+87)))
	if aO&64 == 0 {
		goto c
	}
	p = 1
	if l1 == g {
		l = p
		goto d
	}
	B = *(*int32)(unsafe.Add(a, uint32(l1)+172))
	if B == 0 {
		goto I
	}
	S = *(*int32)(unsafe.Add(a, uint32(B)+8))
	if S < 1 {
		goto c
	}
	C = B + 16
	T = S
J:
	aP = *(*int32)(unsafe.Add(a, uint32(C)))
	if aP == g {
		l = p
		goto d
	}
	U = T + -1
	if U == 0 {
		goto c
	}
	C = C + 4
	T = U
	goto J
G:
	E = 1
	goto r
d:
	E = l
	goto r
K:
	l = 0
	goto d
c:
	W = A + 1
	if W != y {
		A = W
		goto H
	}
	goto K
I:
	D = l1
L:
	if D == 0 {
		goto M
	}
	V = *(*int32)(unsafe.Add(a, uint32(D)+128))
	if V != g {
		D = V
		goto L
	}
	l = p
	goto d
M:
	aQ = m.G21
	if g == aQ {
		l = p
		goto d
	}
	goto c
o:
	ac = m.G1
	F = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aT = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[86])))
	if F == aT {
		goto N
	}
	aU = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[85])))
	if F != aU {
		goto O
	}
N:
	ad = Fn7402(m, c, l1, l2, l3, l4, l5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ad
	h = ad
g:
	an = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < an {
		goto s
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ao
	if ao != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
s:
	if h == 0 {
		goto P
	}
	bb = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(bb)
	o = h
	goto f
Q:
	Fn7397(m, l0)
	a = m.M
	goto h
O:
	aV = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[87])))
	if F == aW {
		aX = *(*int32)(unsafe.Add(a, uint32(c)+8))
		ae = Fn7402(m, aX, l1, l2, l3, l4, l5)
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(b)+28)) = ae
		h = ae
		goto g
	}
	aY = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[88])))
	a0 = m.Env.PyObject_GetOptionalAttr(m, c, aZ, b)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(b)))
	if f != 0 {
		goto R
	}
	af = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < af {
		goto t
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ag
	if ag != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
t:
	a1 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a1 == 0 {
		goto Q
	}
	ah = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(ah)
	o = ah
	goto f
R:
	if l4 == 0 {
		goto S
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(a2)+64))
	if ai != 0 {
		goto T
	}
	a3 = m.Env.PyObject_Call(m, f, l4, int32(0))
	a = m.M
	e = a3
e:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	al = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < al {
		h = e
		goto g
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = am
	if am != 0 {
		h = e
		goto g
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	h = e
	goto g
S:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l3
	if l2 != 0 {
		goto U
	}
	ak = 1
V:
	ba = Fn7365(m, f, b|4, ak+base.B2i32(l3 != 0)|-2147483648)
	a = m.M
	e = ba
	goto e
T:
	a4 = m.G1
	a5 = m.Env.Py_EnterRecursiveCall(m, a4+10430)
	a = m.M
	if a5 != 0 {
		e = 0
		goto e
	}
	aj = m.T0[ai].(func(*base.Module, int32, int32, int32) int32)(m, f, l4, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if aj != 0 {
		e = aj
		goto e
	}
	a6 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a6 != 0 {
		e = 0
		goto e
	}
	a7 = m.G1
	a8 = m.G19
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	m.Env.PyErr_SetString(m, a9, a7+41256)
	a = m.M
	e = 0
	goto e
U:
	ak = 2
	goto V
P:
	G = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = G
	*(*int32)(unsafe.Add(a, uint32(b))) = G
	s = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if s == G {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	ap = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ap {
		goto l
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aq
	if aq != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
l:
	bc = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	bd = Fn7409(m, bc, b)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(b)))
	ar = 0
	be = Fn7396(m, l0, n, b+28, ar)
	a = m.M
	if n == ar {
		goto m
	}
	as = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < as {
		goto m
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = at
	if at != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
m:
	bf = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(bf)
	i = *(*int32)(unsafe.Add(a, uint32(b)+28))
	switch be {
	case 0:
	case 1:
		o = i
		goto f
	default:
		goto a
	}
	bg = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bi = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[84])))
	au = 0
	Fn7400(m, i, base.B2i32(bh == bi), au)
	a = m.M
	if i == au {
		goto a
	}
	av = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < av {
		goto a
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aw
	if aw == 0 {
		aA = i
		goto q
	}
	goto a
A:
	bk = m.G1
	bl = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bm = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[84])))
	ax = 0
	Fn7400(m, j, base.B2i32(bl == bm), ax)
	a = m.M
	if j == ax {
		goto a
	}
	ay = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ay {
		goto a
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = az
	if az != 0 {
		goto a
	}
	aA = j
	goto q
}
func Fn7408(m *base.Module, l0 int32) int32 {
	a := m.M
	var v, b, w, e, x, y, z, A, B, C, D, k, E, g, h, l int32
	var n, F, G, H, I, J, K, L, N, O, f, i, P, o, p, q int32
	var c, r, s, Q, d, j, t, u int32
	_ = O
	v = m.G0
	b = v - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
	w = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	x = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[86])))
	if e != x {
		goto e
	}
	y = Fn7391(m, l0, b+4)
	a = m.M
	c = y
a:
	r = -1
	if c == r {
		goto f
	}
	s = 0
g:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+4))
	d = Q
	j = s
c:
	if d == 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < t {
		goto b
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = u
	if u != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
b:
	m.G0 = b + 16
	return j
e:
	z = m.G1
	A = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[85])))
	if e == A {
		B = Fn7391(m, l0, b+4)
		a = m.M
		c = B
		goto a
	}
	C = m.G1
	D = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[87])))
	if e != D {
		goto h
	}
	k = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = k
	E = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	g = Fn7391(m, E, b+8)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if h == k {
		c = g
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < l {
		c = g
		goto a
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = n
	if n != 0 {
		c = g
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	c = g
	goto a
h:
	F = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[89])))
	if e == G {
		H = Fn7412(m, l0, b)
		a = m.M
		d = H
		j = 0
		goto c
	}
	I = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[90])))
	if e == J {
		K = Fn7413(m, l0, b)
		a = m.M
		d = K
		j = 0
		goto c
	}
	L = m.G1
	N = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[91])))
	O = m.Env.PyObject_GetOptionalAttr(m, l0, N, b+8)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if f != 0 {
		goto i
	}
	i = 0
	P = m.Env.PyErr_Occurred(m)
	a = m.M
	if P == i {
		c = i
		goto a
	}
	m.Env.PyErr_WriteUnraisable(m, l0)
	a = m.M
	c = i
	goto a
i:
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 0
	o = Fn7365(m, f, b+8|4, -2147483648)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < p {
		goto d
	}
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = q
	if q != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
d:
	if o != 0 {
		c = 0
		goto a
	}
	c = -1
	goto a
f:
	s = r
	goto g
}
func Fn7412(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var an, ao, ap, k, aq, b, f, ar, e, as, at, au, h, o, p, L int32
	var N, q, r, O, s, av, t, P, aw, Q, u, R, v, w, S, T int32
	var x, U, ax, c, l, ay, az, V, aA, d, aB, aC, aD, aE, W, aF int32
	var X, y, Y, z, A, Z, aa, B, ab, aG, i, ac, C, D, ad, aH int32
	var ae, E, g, aI, aJ, aK, n, F, af, G, ag, aL, ah, H, ai, aM int32
	var aj, j, I, aN, J, ak, aO, al, am, aP, aQ, aR, K int32
	an = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ao = m.G5
	if an == 2 {
		K = ao
		goto f
	}
	ap = m.G28
	k = Fn7417(m, l0, ap, 1)
	a = m.M
	if k != 0 {
		goto n
	}
	aq = m.G27
	b = m.Env.PyErr_Occurred(m)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(aq)))
	ar = m.G28
	if b == f {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(ar)))
	if b == e {
		goto c
	}
	as = *(*int32)(unsafe.Add(a, uint32(b)+4))
	at = *(*int32)(unsafe.Add(a, uint32(as)+84))
	if -1 < at {
		goto i
	}
	au = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if au&64 == 0 {
		goto i
	}
	if f == 0 {
		goto o
	}
	h = 1
	if b == f {
		c = h
		goto a
	}
	if b == e {
		c = h
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if o != 0 {
		goto p
	}
	p = b
q:
	if p == 0 {
		goto r
	}
	L = *(*int32)(unsafe.Add(a, uint32(p)+128))
	if L != f {
		p = L
		goto q
	}
	c = h
a:
	l = c
g:
	V = l
s:
	if V != 0 {
		goto c
	}
	aA = m.G74
	d = *(*int32)(unsafe.Add(a, uint32(aA)))
	if b == d {
		goto c
	}
	aB = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+84))
	if -1 < aC {
		goto h
	}
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if aD&64 == 0 {
		goto h
	}
	aE = *(*int32)(unsafe.Add(a, uint32(d)+4))
	W = *(*int32)(unsafe.Add(a, uint32(aE)+84))
	if -1 < W {
		goto j
	}
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(d)+87)))
	if aF&64 == 0 {
		goto j
	}
	X = 1
	if b == d {
		i = X
		goto d
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if y == 0 {
		goto t
	}
	Y = *(*int32)(unsafe.Add(a, uint32(y)+8))
	if 1 <= Y {
		goto u
	}
	ac = 0
v:
	J = ac
k:
	ak = 0
	if J == ak {
		K = ak
		goto f
	}
c:
	m.Env.PyErr_Clear(m)
	a = m.M
	aO = m.G5
	return aO
f:
	return K
n:
	al = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < al {
		goto l
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = am
	if am != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
l:
	aP = m.G1
	aQ = m.G6
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	m.Env.PyErr_SetString(m, aR, aP+7967)
	a = m.M
	K = 0
	goto f
i:
	ay = m.Env.PyErr_GivenExceptionMatches(m, b, f)
	a = m.M
	if ay != 0 {
		goto c
	}
	az = m.Env.PyErr_GivenExceptionMatches(m, b, e)
	a = m.M
	V = az
	goto s
o:
	Q = 1
	if b == e {
		c = Q
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if u == 0 {
		goto w
	}
	R = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if 1 <= R {
		goto x
	}
	l = 0
	goto g
r:
	av = m.G21
	if f == av {
		c = h
		goto a
	}
	t = b
y:
	if t == 0 {
		goto z
	}
	P = *(*int32)(unsafe.Add(a, uint32(t)+128))
	if P != e {
		t = P
		goto y
	}
	c = h
	goto a
p:
	N = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if !(1 <= N) {
		l = 0
		goto g
	}
	q = o + 16
	r = N + -1
A:
	O = *(*int32)(unsafe.Add(a, uint32(q)))
	s = base.B2i32(O == f) | base.B2i32(O == e)
	if s != 0 {
		c = s
		goto a
	}
	if r != 0 {
		q = q + 4
		r = r + -1
		goto A
	}
	c = s
	goto a
z:
	aw = m.G21
	l = base.B2i32(e == aw)
	goto g
w:
	x = b
B:
	if x == 0 {
		goto C
	}
	U = *(*int32)(unsafe.Add(a, uint32(x)+128))
	if U != e {
		x = U
		goto B
	}
	c = Q
	goto a
x:
	v = u + 16
	w = R + -1
D:
	S = *(*int32)(unsafe.Add(a, uint32(v)))
	T = base.B2i32(S == e)
	if S == e {
		c = T
		goto a
	}
	if w != 0 {
		v = v + 4
		w = w + -1
		goto D
	}
	c = T
	goto a
C:
	ax = m.G21
	c = base.B2i32(e == ax)
	goto a
h:
	aN = m.Env.PyErr_GivenExceptionMatches(m, b, d)
	a = m.M
	J = aN
	goto k
j:
	if W&67108864 == 0 {
		goto h
	}
	C = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 1 <= C {
		goto E
	}
	I = 0
m:
	J = I
	goto k
d:
	ac = i
	goto v
t:
	B = b
F:
	if B == 0 {
		goto G
	}
	ab = *(*int32)(unsafe.Add(a, uint32(B)+128))
	if ab != d {
		B = ab
		goto F
	}
	i = X
	goto d
u:
	z = y + 16
	A = Y + -1
H:
	Z = *(*int32)(unsafe.Add(a, uint32(z)))
	aa = base.B2i32(Z == d)
	if Z == d {
		i = aa
		goto d
	}
	if A != 0 {
		z = z + 4
		A = A + -1
		goto H
	}
	i = aa
	goto d
G:
	aG = m.G21
	i = base.B2i32(d == aG)
	goto d
E:
	D = d + 16
	ad = C
I:
	aH = *(*int32)(unsafe.Add(a, uint32(D)))
	if b == aH {
		goto J
	}
	ae = ad + -1
	if ae != 0 {
		D = D + 4
		ad = ae
		goto I
	}
	E = 0
K:
	g = *(*int32)(unsafe.Add(a, uint32(d+16+E<<2)))
	aI = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)+84))
	if -1 < aJ {
		goto b
	}
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(g)+87)))
	if aK&64 == 0 {
		goto b
	}
	n = 1
	if b == g {
		j = n
		goto e
	}
	F = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if F == 0 {
		goto L
	}
	af = *(*int32)(unsafe.Add(a, uint32(F)+8))
	if af < 1 {
		goto b
	}
	G = F + 16
	ag = af
M:
	aL = *(*int32)(unsafe.Add(a, uint32(G)))
	if aL == g {
		j = n
		goto e
	}
	ah = ag + -1
	if ah == 0 {
		goto b
	}
	G = G + 4
	ag = ah
	goto M
J:
	I = 1
	goto m
e:
	I = j
	goto m
N:
	j = 0
	goto e
b:
	aj = E + 1
	if aj != C {
		E = aj
		goto K
	}
	goto N
L:
	H = b
O:
	if H == 0 {
		goto P
	}
	ai = *(*int32)(unsafe.Add(a, uint32(H)+128))
	if ai != g {
		H = ai
		goto O
	}
	j = n
	goto e
P:
	aM = m.G21
	if g == aM {
		j = n
		goto e
	}
	goto b
	goto b
}
func Fn7413(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var an, ao, ap, k, aq, b, f, ar, e, as, at, au, h, o, p, L int32
	var N, q, r, O, s, av, t, P, aw, Q, u, R, v, w, S, T int32
	var x, U, ax, c, l, ay, az, V, aA, d, aB, aC, aD, aE, W, aF int32
	var X, y, Y, z, A, Z, aa, B, ab, aG, i, ac, C, D, ad, aH int32
	var ae, E, g, aI, aJ, aK, n, F, af, G, ag, aL, ah, H, ai, aM int32
	var aj, j, I, aN, J, ak, aO, al, am, aP, aQ, aR, K int32
	an = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ao = m.G5
	if an == 2 {
		K = ao
		goto f
	}
	ap = m.G28
	k = Fn7418(m, l0, ap, 1)
	a = m.M
	if k != 0 {
		goto n
	}
	aq = m.G27
	b = m.Env.PyErr_Occurred(m)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(aq)))
	ar = m.G28
	if b == f {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(ar)))
	if b == e {
		goto c
	}
	as = *(*int32)(unsafe.Add(a, uint32(b)+4))
	at = *(*int32)(unsafe.Add(a, uint32(as)+84))
	if -1 < at {
		goto i
	}
	au = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if au&64 == 0 {
		goto i
	}
	if f == 0 {
		goto o
	}
	h = 1
	if b == f {
		c = h
		goto a
	}
	if b == e {
		c = h
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if o != 0 {
		goto p
	}
	p = b
q:
	if p == 0 {
		goto r
	}
	L = *(*int32)(unsafe.Add(a, uint32(p)+128))
	if L != f {
		p = L
		goto q
	}
	c = h
a:
	l = c
g:
	V = l
s:
	if V != 0 {
		goto c
	}
	aA = m.G74
	d = *(*int32)(unsafe.Add(a, uint32(aA)))
	if b == d {
		goto c
	}
	aB = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+84))
	if -1 < aC {
		goto h
	}
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if aD&64 == 0 {
		goto h
	}
	aE = *(*int32)(unsafe.Add(a, uint32(d)+4))
	W = *(*int32)(unsafe.Add(a, uint32(aE)+84))
	if -1 < W {
		goto j
	}
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(d)+87)))
	if aF&64 == 0 {
		goto j
	}
	X = 1
	if b == d {
		i = X
		goto d
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if y == 0 {
		goto t
	}
	Y = *(*int32)(unsafe.Add(a, uint32(y)+8))
	if 1 <= Y {
		goto u
	}
	ac = 0
v:
	J = ac
k:
	ak = 0
	if J == ak {
		K = ak
		goto f
	}
c:
	m.Env.PyErr_Clear(m)
	a = m.M
	aO = m.G5
	return aO
f:
	return K
n:
	al = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < al {
		goto l
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = am
	if am != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
l:
	aP = m.G1
	aQ = m.G6
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	m.Env.PyErr_SetString(m, aR, aP+7967)
	a = m.M
	K = 0
	goto f
i:
	ay = m.Env.PyErr_GivenExceptionMatches(m, b, f)
	a = m.M
	if ay != 0 {
		goto c
	}
	az = m.Env.PyErr_GivenExceptionMatches(m, b, e)
	a = m.M
	V = az
	goto s
o:
	Q = 1
	if b == e {
		c = Q
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if u == 0 {
		goto w
	}
	R = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if 1 <= R {
		goto x
	}
	l = 0
	goto g
r:
	av = m.G21
	if f == av {
		c = h
		goto a
	}
	t = b
y:
	if t == 0 {
		goto z
	}
	P = *(*int32)(unsafe.Add(a, uint32(t)+128))
	if P != e {
		t = P
		goto y
	}
	c = h
	goto a
p:
	N = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if !(1 <= N) {
		l = 0
		goto g
	}
	q = o + 16
	r = N + -1
A:
	O = *(*int32)(unsafe.Add(a, uint32(q)))
	s = base.B2i32(O == f) | base.B2i32(O == e)
	if s != 0 {
		c = s
		goto a
	}
	if r != 0 {
		q = q + 4
		r = r + -1
		goto A
	}
	c = s
	goto a
z:
	aw = m.G21
	l = base.B2i32(e == aw)
	goto g
w:
	x = b
B:
	if x == 0 {
		goto C
	}
	U = *(*int32)(unsafe.Add(a, uint32(x)+128))
	if U != e {
		x = U
		goto B
	}
	c = Q
	goto a
x:
	v = u + 16
	w = R + -1
D:
	S = *(*int32)(unsafe.Add(a, uint32(v)))
	T = base.B2i32(S == e)
	if S == e {
		c = T
		goto a
	}
	if w != 0 {
		v = v + 4
		w = w + -1
		goto D
	}
	c = T
	goto a
C:
	ax = m.G21
	c = base.B2i32(e == ax)
	goto a
h:
	aN = m.Env.PyErr_GivenExceptionMatches(m, b, d)
	a = m.M
	J = aN
	goto k
j:
	if W&67108864 == 0 {
		goto h
	}
	C = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 1 <= C {
		goto E
	}
	I = 0
m:
	J = I
	goto k
d:
	ac = i
	goto v
t:
	B = b
F:
	if B == 0 {
		goto G
	}
	ab = *(*int32)(unsafe.Add(a, uint32(B)+128))
	if ab != d {
		B = ab
		goto F
	}
	i = X
	goto d
u:
	z = y + 16
	A = Y + -1
H:
	Z = *(*int32)(unsafe.Add(a, uint32(z)))
	aa = base.B2i32(Z == d)
	if Z == d {
		i = aa
		goto d
	}
	if A != 0 {
		z = z + 4
		A = A + -1
		goto H
	}
	i = aa
	goto d
G:
	aG = m.G21
	i = base.B2i32(d == aG)
	goto d
E:
	D = d + 16
	ad = C
I:
	aH = *(*int32)(unsafe.Add(a, uint32(D)))
	if b == aH {
		goto J
	}
	ae = ad + -1
	if ae != 0 {
		D = D + 4
		ad = ae
		goto I
	}
	E = 0
K:
	g = *(*int32)(unsafe.Add(a, uint32(d+16+E<<2)))
	aI = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)+84))
	if -1 < aJ {
		goto b
	}
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(g)+87)))
	if aK&64 == 0 {
		goto b
	}
	n = 1
	if b == g {
		j = n
		goto e
	}
	F = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if F == 0 {
		goto L
	}
	af = *(*int32)(unsafe.Add(a, uint32(F)+8))
	if af < 1 {
		goto b
	}
	G = F + 16
	ag = af
M:
	aL = *(*int32)(unsafe.Add(a, uint32(G)))
	if aL == g {
		j = n
		goto e
	}
	ah = ag + -1
	if ah == 0 {
		goto b
	}
	G = G + 4
	ag = ah
	goto M
J:
	I = 1
	goto m
e:
	I = j
	goto m
N:
	j = 0
	goto e
b:
	aj = E + 1
	if aj != C {
		E = aj
		goto K
	}
	goto N
L:
	H = b
O:
	if H == 0 {
		goto P
	}
	ai = *(*int32)(unsafe.Add(a, uint32(H)+128))
	if ai != g {
		H = ai
		goto O
	}
	j = n
	goto e
P:
	aM = m.G21
	if g == aM {
		j = n
		goto e
	}
	goto b
	goto b
}
func Fn7417(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var o, b, p, q, r, s, t, c, u, e, v, w, x, f, g, d int32
	var y, h, z, i, j, A, B, C, D, E, k, F, l, n int32
	_ = x
	o = m.G0
	b = o - 16
	m.G0 = b
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	switch p {
	case 0:
		goto d
	default:
	case 2:
		goto e
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	g = q
f:
	d = 0
	switch l2 + -1 {
	case 0:
		i = d
		j = d
		goto a
	case 1:
		h = d
		goto b
	case 2:
		goto g
	default:
	}
	C = m.G1
	D = m.G15
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	m.Env.PyErr_SetString(m, E, C+12433)
	a = m.M
	k = 0
h:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	l = Fn7419(m, F, k, 0)
	a = m.M
	if l != 0 {
		n = l
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 2
c:
	n = 0
i:
	m.G0 = b + 16
	return n
d:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(c)+70)))
	if u == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 2
	e = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 4593
	v = m.G6
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	x = m.Env.PyErr_Format(m, w, e+44664, b)
	a = m.M
	goto c
e:
	r = m.G1
	s = m.G6
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	m.Env.PyErr_SetString(m, t, r+99781)
	a = m.M
	goto c
j:
	f = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+70)) = uint8(f)
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = f
	g = c
	goto f
a:
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = Fn7402(m, g, A, i, j, 0, 1)
	a = m.M
	k = B
	goto h
b:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	i = z
	j = h
	goto a
g:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	h = y
	goto b
}
func Fn7418(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var Y, i, Z, aa, ab, ac, ad, l, ae, af, y, z, ag, ah, ai, A int32
	var B, n, aj, C, ak, D, E, al, f, am, an, ao, ap, aq, ar, as int32
	var F, at, G, au, H, av, I, J, aw, K, L, ax, ay, az, N, aA int32
	var j, b, aB, g, aC, d, aD, aE, aF, h, o, p, O, P, q, r int32
	var Q, s, aG, t, R, aH, S, u, T, v, w, U, V, x, W, aI int32
	var c, k, aJ, aK, X, aL, aM, e int32
	_ = ai
	Y = m.G0
	i = Y - 16
	m.G0 = i
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	switch Z {
	case 0:
		goto k
	default:
	case 2:
		goto l
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	B = aa
m:
	n = 0
	switch l2 + -1 {
	case 0:
		D = n
		E = n
		goto e
	case 1:
		C = n
		goto f
	case 2:
		goto n
	default:
	}
	aq = m.G1
	ar = m.G15
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	m.Env.PyErr_SetString(m, as, aq+12433)
	a = m.M
	F = 0
	at = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if at == F {
		goto g
	}
	G = F
o:
	au = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	H = Fn7419(m, au, G, 0)
	a = m.M
	if H != 0 {
		e = H
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 2
	av = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	I = 0
	*(*uint8)(unsafe.Add(a, uint32(av)+70)) = uint8(I)
	e = I
b:
	m.G0 = i + 16
	return e
k:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(l)+70)))
	if ae == 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 2
	af = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	y = m.G1
	if af != 0 {
		goto q
	}
	z = 50418
r:
	*(*int32)(unsafe.Add(a, uint32(i))) = y + z
	ag = m.G6
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	ai = m.Env.PyErr_Format(m, ah, y+44664, i)
	a = m.M
	e = 0
	goto b
l:
	ab = m.G1
	ac = m.G6
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	m.Env.PyErr_SetString(m, ad, ab+99734)
	a = m.M
	e = 0
	goto b
p:
	A = 1
	*(*uint8)(unsafe.Add(a, uint32(l)+70)) = uint8(A)
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = A
	B = l
	goto m
q:
	z = 3771
	goto r
h:
	b = m.Env.PyErr_Occurred(m)
	a = m.M
	if b == 0 {
		e = j
		goto b
	}
	aB = m.G74
	g = *(*int32)(unsafe.Add(a, uint32(aB)))
	aC = m.G28
	if b == g {
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32(aC)))
	if b == d {
		goto c
	}
	aD = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(aD)+84))
	if -1 < aE {
		goto i
	}
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if aF&64 == 0 {
		goto i
	}
	if g == 0 {
		goto s
	}
	h = 1
	if b == g {
		c = h
		goto a
	}
	if b == d {
		c = h
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if o != 0 {
		goto t
	}
	p = b
u:
	if p == 0 {
		goto v
	}
	O = *(*int32)(unsafe.Add(a, uint32(p)+128))
	if O != g {
		p = O
		goto u
	}
	c = h
a:
	k = c
d:
	X = k
w:
	if X == 0 {
		e = j
		goto b
	}
c:
	m.Env.PyErr_Clear(m)
	a = m.M
	aL = m.G27
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	m.Env.PyErr_SetNone(m, aM)
	a = m.M
	e = j
	goto b
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 2
	N = 0
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(aA)+70)) = uint8(N)
	j = N
	goto h
x:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 2
	J = 0
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(aw)+70)) = uint8(J)
	K = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < K {
		goto j
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = L
	if L != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
j:
	ax = m.G1
	ay = m.G6
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	m.Env.PyErr_SetString(m, az, ax+7929)
	a = m.M
	e = J
	goto b
e:
	al = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = Fn7402(m, B, al, D, E, 0, 1)
	a = m.M
	am = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if am != 0 {
		G = f
		goto o
	}
	if f == 0 {
		goto g
	}
	an = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[92])))
	if ao == ap {
		goto x
	}
	j = f
	goto h
f:
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	D = ak
	E = C
	goto e
n:
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	C = aj
	goto f
i:
	aJ = m.Env.PyErr_GivenExceptionMatches(m, b, g)
	a = m.M
	if aJ != 0 {
		goto c
	}
	aK = m.Env.PyErr_GivenExceptionMatches(m, b, d)
	a = m.M
	X = aK
	goto w
s:
	S = 1
	if b == d {
		c = S
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if u == 0 {
		goto y
	}
	T = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if 1 <= T {
		goto z
	}
	k = 0
	goto d
v:
	aG = m.G21
	if g == aG {
		c = h
		goto a
	}
	t = b
A:
	if t == 0 {
		goto B
	}
	R = *(*int32)(unsafe.Add(a, uint32(t)+128))
	if R != d {
		t = R
		goto A
	}
	c = h
	goto a
t:
	P = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if !(1 <= P) {
		k = 0
		goto d
	}
	q = o + 16
	r = P + -1
C:
	Q = *(*int32)(unsafe.Add(a, uint32(q)))
	s = base.B2i32(Q == g) | base.B2i32(Q == d)
	if s != 0 {
		c = s
		goto a
	}
	if r != 0 {
		q = q + 4
		r = r + -1
		goto C
	}
	c = s
	goto a
B:
	aH = m.G21
	k = base.B2i32(d == aH)
	goto d
y:
	x = b
D:
	if x == 0 {
		goto E
	}
	W = *(*int32)(unsafe.Add(a, uint32(x)+128))
	if W != d {
		x = W
		goto D
	}
	c = S
	goto a
z:
	v = u + 16
	w = T + -1
F:
	U = *(*int32)(unsafe.Add(a, uint32(v)))
	V = base.B2i32(U == d)
	if U == d {
		c = V
		goto a
	}
	if w != 0 {
		v = v + 4
		w = w + -1
		goto F
	}
	c = V
	goto a
E:
	aI = m.G21
	c = base.B2i32(d == aI)
	goto a
}
func Fn8369(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ae, af, e, A, ag, B, j, C, D, E, F, ah, ai, G, H, aj int32
	var o, I, J, ak, f, b, al, d, am, an, ao, h, p, q, K, L int32
	var r, s, N, t, ap, u, O, aq, P, v, Q, w, x, R, S, y int32
	var T, ar, c, k, as, at, U, l, i, V, W, X, au, Y, av, n int32
	var Z, aa, z, aw, ab, ax, ay, az, ac, ad, aA, g int32
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+60)))
	af = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(af)
	if ae == 0 {
		goto i
	}
	Fn8371(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
j:
	g = -1
b:
	return g
i:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if e == 0 {
		goto k
	}
	A = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < A {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = A + 1
l:
	ag = Fn8386(m, e)
	a = m.M
	B = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = B
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if j == B {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	C = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < C {
		goto c
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = D
	if D != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
c:
	E = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < E {
		goto f
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = F
	if F != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
f:
	if ag != 0 {
		goto m
	}
k:
	ah = m.G28
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	m.Env.PyErr_SetNone(m, ai)
	a = m.M
m:
	G = 0
	H = 1
	aj = Fn8374(m, l0, G, l1, H)
	a = m.M
	switch aj + H {
	case 0:
		goto n
	case 1:
		goto o
	default:
	}
	av = *(*int32)(unsafe.Add(a, uint32(l1)))
	n = av
p:
	Z = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < Z {
		goto g
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aa
	if aa != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
g:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
	z = m.G1
	aw = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[93])))
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[94])))
	ay = m.G6
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	if ab == aw {
		goto q
	}
	ac = 7935
r:
	if ab == ax {
		goto s
	}
	ad = ac
t:
	m.Env.PyErr_SetString(m, az, z+ad)
	a = m.M
	aA = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(aA)
	goto j
o:
	X = *(*int32)(unsafe.Add(a, uint32(l1)))
	au = m.G5
	if X != au {
		n = X
		goto p
	}
	Y = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(Y)
	return Y
n:
	o = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	I = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(I)
	J = *(*int32)(unsafe.Add(a, uint32(o)+88))
	if J == I {
		g = G
		goto b
	}
	ak = m.G28
	f = *(*int32)(unsafe.Add(a, uint32(ak)))
	b = *(*int32)(unsafe.Add(a, uint32(J)+4))
	al = m.G27
	if b == f {
		goto d
	}
	d = *(*int32)(unsafe.Add(a, uint32(al)))
	if b == d {
		goto d
	}
	am = *(*int32)(unsafe.Add(a, uint32(b)+4))
	an = *(*int32)(unsafe.Add(a, uint32(am)+84))
	if -1 < an {
		goto h
	}
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if ao&64 == 0 {
		goto h
	}
	if f == 0 {
		goto u
	}
	h = 1
	if b == f {
		c = h
		goto a
	}
	if b == d {
		c = h
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if p != 0 {
		goto v
	}
	q = b
w:
	if q == 0 {
		goto x
	}
	K = *(*int32)(unsafe.Add(a, uint32(q)+128))
	if K != f {
		q = K
		goto w
	}
	c = h
a:
	k = c
e:
	U = k
y:
	if U == 0 {
		g = -1
		goto b
	}
d:
	l = *(*int32)(unsafe.Add(a, uint32(o)+88))
	i = 0
	*(*int32)(unsafe.Add(a, uint32(o)+88)) = i
	if l == i {
		g = i
		goto b
	}
	V = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < V {
		g = i
		goto b
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = W
	if W != 0 {
		g = i
		goto b
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	return 0
h:
	as = m.Env.PyErr_GivenExceptionMatches(m, b, f)
	a = m.M
	if as != 0 {
		goto d
	}
	at = m.Env.PyErr_GivenExceptionMatches(m, b, d)
	a = m.M
	U = at
	goto y
u:
	P = 1
	if b == d {
		c = P
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if v == 0 {
		goto z
	}
	Q = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if 1 <= Q {
		goto A
	}
	k = 0
	goto e
x:
	ap = m.G21
	if f == ap {
		c = h
		goto a
	}
	u = b
B:
	if u == 0 {
		goto C
	}
	O = *(*int32)(unsafe.Add(a, uint32(u)+128))
	if O != d {
		u = O
		goto B
	}
	c = h
	goto a
v:
	L = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if !(1 <= L) {
		k = 0
		goto e
	}
	r = p + 16
	s = L + -1
D:
	N = *(*int32)(unsafe.Add(a, uint32(r)))
	t = base.B2i32(N == f) | base.B2i32(N == d)
	if t != 0 {
		c = t
		goto a
	}
	if s != 0 {
		r = r + 4
		s = s + -1
		goto D
	}
	c = t
	goto a
C:
	aq = m.G21
	k = base.B2i32(d == aq)
	goto e
z:
	y = b
E:
	if y == 0 {
		goto F
	}
	T = *(*int32)(unsafe.Add(a, uint32(y)+128))
	if T != d {
		y = T
		goto E
	}
	c = P
	goto a
A:
	w = v + 16
	x = Q + -1
G:
	R = *(*int32)(unsafe.Add(a, uint32(w)))
	S = base.B2i32(R == d)
	if R == d {
		c = S
		goto a
	}
	if x != 0 {
		w = w + 4
		x = x + -1
		goto G
	}
	c = S
	goto a
F:
	ar = m.G21
	c = base.B2i32(d == ar)
	goto a
q:
	ac = 7929
	goto r
s:
	ad = 7967
	goto t
}
func Fn8380(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var aA, b, aB, aC, c, G, aD, d, aE, aF, aG, aH, H, aI, I, u int32
	var J, v, w, K, L, x, N, aJ, k, O, y, z, P, aK, Q, A int32
	var g, aL, aM, aN, p, B, R, C, S, aO, T, D, U, aP, V, l int32
	var E, aQ, q, aR, W, X, Y, r, Z, aa, aS, ab, aT, ac, aU, aV int32
	var aW, ad, aX, aY, aZ, e, ae, af, a0, ag, a1, ah, a2, a3, a4, ai int32
	var a5, a6, a7, a8, aj, a9, f, ak, al, h, am, an, ba, F, s, ao int32
	var ap, bb, bc, n, aq, bd, ar, as, be, i, bf, bg, bh, at, au, av int32
	var t, bi, j, bj, bk, bl, aw, ax, ay, az, o int32
	_, _ = aZ, bc
	aA = m.G0
	b = aA - 32
	m.G0 = b
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+60)))
	aC = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(aC)
	if aB == 0 {
		goto v
	}
	Fn8371(m, l0)
	a = m.M
a:
	o = 0
e:
	m.G0 = b + 32
	return o
v:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if c == 0 {
		goto g
	}
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < G {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = G + 1
w:
	aD = m.G28
	d = *(*int32)(unsafe.Add(a, uint32(aD)))
	if l1 == d {
		q = 1
		goto h
	}
	aE = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(aE)+84))
	if -1 < aF {
		goto i
	}
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+87)))
	if aG&64 == 0 {
		goto i
	}
	aH = *(*int32)(unsafe.Add(a, uint32(d)+4))
	H = *(*int32)(unsafe.Add(a, uint32(aH)+84))
	if -1 < H {
		goto n
	}
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(d)+87)))
	if aI&64 == 0 {
		goto n
	}
	I = 1
	if l1 == d {
		k = I
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)+172))
	if u == 0 {
		goto x
	}
	J = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if 1 <= J {
		goto y
	}
	O = 0
z:
	q = O
h:
	if l5 == 0 {
		goto o
	}
	if q == 0 {
		goto o
	}
	aR = Fn8386(m, c)
	a = m.M
	W = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < W {
		goto p
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = X
	if X != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
p:
	Y = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = Y
	r = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if r == Y {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	Z = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < Z {
		goto j
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aa
	if aa != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
j:
	if 0 <= aR {
		goto g
	}
A:
	t = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = t
	bi = Fn8374(m, l0, t, b, t)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(t)
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	switch bi {
	case 0:
		goto B
	case 1:
		o = j
		goto e
	default:
		goto a
	}
q:
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
	goto a
g:
	Fn8388(m, l1, l2, l3)
	a = m.M
	goto A
i:
	aQ = m.Env.PyErr_GivenExceptionMatches(m, l1, d)
	a = m.M
	q = aQ
	goto h
n:
	if H&67108864 == 0 {
		goto i
	}
	y = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 1 <= y {
		goto C
	}
	E = 0
r:
	q = E
	goto h
b:
	O = k
	goto z
x:
	x = l1
D:
	if x == 0 {
		goto E
	}
	N = *(*int32)(unsafe.Add(a, uint32(x)+128))
	if N != d {
		x = N
		goto D
	}
	k = I
	goto b
y:
	v = u + 16
	w = J + -1
F:
	K = *(*int32)(unsafe.Add(a, uint32(v)))
	L = base.B2i32(K == d)
	if K == d {
		k = L
		goto b
	}
	if w != 0 {
		v = v + 4
		w = w + -1
		goto F
	}
	k = L
	goto b
E:
	aJ = m.G21
	k = base.B2i32(d == aJ)
	goto b
C:
	z = d + 16
	P = y
G:
	aK = *(*int32)(unsafe.Add(a, uint32(z)))
	if l1 == aK {
		goto H
	}
	Q = P + -1
	if Q != 0 {
		z = z + 4
		P = Q
		goto G
	}
	A = 0
I:
	g = *(*int32)(unsafe.Add(a, uint32(d+16+A<<2)))
	aL = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aM = *(*int32)(unsafe.Add(a, uint32(aL)+84))
	if -1 < aM {
		goto c
	}
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(g)+87)))
	if aN&64 == 0 {
		goto c
	}
	p = 1
	if l1 == g {
		l = p
		goto d
	}
	B = *(*int32)(unsafe.Add(a, uint32(l1)+172))
	if B == 0 {
		goto J
	}
	R = *(*int32)(unsafe.Add(a, uint32(B)+8))
	if R < 1 {
		goto c
	}
	C = B + 16
	S = R
K:
	aO = *(*int32)(unsafe.Add(a, uint32(C)))
	if aO == g {
		l = p
		goto d
	}
	T = S + -1
	if T == 0 {
		goto c
	}
	C = C + 4
	S = T
	goto K
H:
	E = 1
	goto r
d:
	E = l
	goto r
L:
	l = 0
	goto d
c:
	V = A + 1
	if V != y {
		A = V
		goto I
	}
	goto L
J:
	D = l1
M:
	if D == 0 {
		goto N
	}
	U = *(*int32)(unsafe.Add(a, uint32(D)+128))
	if U != g {
		D = U
		goto M
	}
	l = p
	goto d
N:
	aP = m.G21
	if g == aP {
		l = p
		goto d
	}
	goto c
o:
	aS = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aT = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[94])))
	if ab != aT {
		goto O
	}
	ac = Fn8380(m, c, l1, l2, l3, l4, l5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ac
	h = ac
f:
	am = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < am {
		goto s
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = an
	if an != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
s:
	if h == 0 {
		goto P
	}
	ba = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(ba)
	o = h
	goto e
Q:
	Fn8375(m, l0)
	a = m.M
	goto g
O:
	aU = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[95])))
	if ab == aV {
		aW = *(*int32)(unsafe.Add(a, uint32(c)+8))
		ad = Fn8380(m, aW, l1, l2, l3, l4, l5)
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(b)+28)) = ad
		h = ad
		goto f
	}
	aX = m.G1
	aY = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[96])))
	aZ = m.Env.PyObject_GetOptionalAttr(m, c, aY, b)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if e != 0 {
		goto R
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ae {
		goto t
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = af
	if af != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
t:
	a0 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a0 == 0 {
		goto Q
	}
	ag = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(ag)
	o = ag
	goto e
R:
	if l4 == 0 {
		goto S
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(a1)+64))
	if ah != 0 {
		goto T
	}
	a2 = m.Env.PyObject_Call(m, e, l4, int32(0))
	a = m.M
	f = a2
k:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	ak = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ak {
		h = f
		goto f
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = al
	if al != 0 {
		h = f
		goto f
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	h = f
	goto f
S:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l3
	if l2 != 0 {
		goto U
	}
	aj = 1
V:
	a9 = Fn8355(m, e, b|4, aj+base.B2i32(l3 != 0)|-2147483648)
	a = m.M
	f = a9
	goto k
T:
	a3 = m.G1
	a4 = m.Env.Py_EnterRecursiveCall(m, a3+10430)
	a = m.M
	if a4 != 0 {
		goto u
	}
	ai = m.T0[ah].(func(*base.Module, int32, int32, int32) int32)(m, e, l4, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if ai != 0 {
		f = ai
		goto k
	}
	a5 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a5 != 0 {
		goto u
	}
	a6 = m.G1
	a7 = m.G19
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	m.Env.PyErr_SetString(m, a8, a6+41256)
	a = m.M
u:
	f = 0
	goto k
U:
	aj = 2
	goto V
P:
	F = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = F
	*(*int32)(unsafe.Add(a, uint32(b))) = F
	s = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if s == F {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	ao = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ao {
		goto l
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ap
	if ap != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
l:
	bb = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	bc = Fn8387(m, bb, b)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(b)))
	aq = 0
	bd = Fn8374(m, l0, n, b+28, aq)
	a = m.M
	if n == aq {
		goto m
	}
	ar = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ar {
		goto m
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = as
	if as != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
m:
	be = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(be)
	i = *(*int32)(unsafe.Add(a, uint32(b)+28))
	switch bd {
	case 0:
	case 1:
		o = i
		goto e
	default:
		goto a
	}
	bf = m.G1
	bg = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bh = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[93])))
	at = 0
	Fn8378(m, i, base.B2i32(bg == bh), at)
	a = m.M
	if i == at {
		goto a
	}
	au = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < au {
		goto a
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = av
	if av == 0 {
		az = i
		goto q
	}
	goto a
B:
	bj = m.G1
	bk = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bl = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[93])))
	aw = 0
	Fn8378(m, j, base.B2i32(bk == bl), aw)
	a = m.M
	if j == aw {
		goto a
	}
	ax = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ax {
		goto a
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ay
	if ay != 0 {
		goto a
	}
	az = j
	goto q
}
func Fn8386(m *base.Module, l0 int32) int32 {
	a := m.M
	var y, b, z, h, A, B, C, D, E, e, F, i, j, o, p, G int32
	var H, I, J, K, L, N, O, P, f, k, Q, q, l, r, s, c int32
	var d, t, u, n, v, g, w, x int32
	_ = P
	y = m.G0
	b = y - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
	z = m.G1
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	A = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[94])))
	if h != A {
		goto e
	}
	B = Fn8369(m, l0, b+4)
	a = m.M
	C = *(*int32)(unsafe.Add(a, uint32(b)+4))
	c = B
	d = C
a:
	t = -1
	if c == t {
		goto f
	}
	u = 0
g:
	v = u
	g = d
h:
	if g == 0 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < w {
		goto b
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = x
	if x != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
b:
	m.G0 = b + 16
	return v
c:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n
	v = 0
	g = n
	goto h
e:
	D = m.G1
	E = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[95])))
	if h != E {
		goto i
	}
	e = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = e
	F = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	i = Fn8369(m, F, b+8)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if j == e {
		c = i
		d = e
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < o {
		c = i
		d = e
		goto a
	}
	p = o + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = p
	if p != 0 {
		c = i
		d = e
		goto a
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	c = i
	d = e
	goto a
i:
	G = m.G1
	H = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[97])))
	if h == H {
		I = Fn8390(m, l0, b)
		a = m.M
		n = I
		goto c
	}
	J = m.G1
	K = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[98])))
	if h == K {
		L = Fn8391(m, l0, b)
		a = m.M
		n = L
		goto c
	}
	N = m.G1
	O = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[99])))
	P = m.Env.PyObject_GetOptionalAttr(m, l0, O, b+8)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if f != 0 {
		goto j
	}
	k = 0
	Q = m.Env.PyErr_Occurred(m)
	a = m.M
	if Q == k {
		c = k
		d = k
		goto a
	}
	m.Env.PyErr_WriteUnraisable(m, l0)
	a = m.M
	q = 0
	c = q
	d = q
	goto a
j:
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 0
	l = Fn8355(m, f, b+8|4, -2147483648)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l
	r = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < r {
		goto d
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = s
	if s != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
d:
	if l != 0 {
		c = 0
		d = l
		goto a
	}
	c = -1
	d = 0
	goto a
f:
	u = t
	goto g
}
func Fn8390(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var an, ao, ap, k, aq, b, f, ar, e, as, at, au, h, o, p, L int32
	var N, q, r, O, s, av, t, P, aw, Q, u, R, v, w, S, T int32
	var x, U, ax, c, l, ay, az, V, aA, d, aB, aC, aD, aE, W, aF int32
	var X, y, Y, z, A, Z, aa, B, ab, aG, i, ac, C, D, ad, aH int32
	var ae, E, g, aI, aJ, aK, n, F, af, G, ag, aL, ah, H, ai, aM int32
	var aj, j, I, aN, J, ak, aO, al, am, aP, aQ, aR, K int32
	an = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ao = m.G5
	if an == 2 {
		K = ao
		goto f
	}
	ap = m.G28
	k = Fn8394(m, l0, ap, 1)
	a = m.M
	if k != 0 {
		goto n
	}
	aq = m.G27
	b = m.Env.PyErr_Occurred(m)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(aq)))
	ar = m.G28
	if b == f {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(ar)))
	if b == e {
		goto c
	}
	as = *(*int32)(unsafe.Add(a, uint32(b)+4))
	at = *(*int32)(unsafe.Add(a, uint32(as)+84))
	if -1 < at {
		goto i
	}
	au = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if au&64 == 0 {
		goto i
	}
	if f == 0 {
		goto o
	}
	h = 1
	if b == f {
		c = h
		goto a
	}
	if b == e {
		c = h
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if o != 0 {
		goto p
	}
	p = b
q:
	if p == 0 {
		goto r
	}
	L = *(*int32)(unsafe.Add(a, uint32(p)+128))
	if L != f {
		p = L
		goto q
	}
	c = h
a:
	l = c
g:
	V = l
s:
	if V != 0 {
		goto c
	}
	aA = m.G74
	d = *(*int32)(unsafe.Add(a, uint32(aA)))
	if b == d {
		goto c
	}
	aB = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+84))
	if -1 < aC {
		goto h
	}
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if aD&64 == 0 {
		goto h
	}
	aE = *(*int32)(unsafe.Add(a, uint32(d)+4))
	W = *(*int32)(unsafe.Add(a, uint32(aE)+84))
	if -1 < W {
		goto j
	}
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(d)+87)))
	if aF&64 == 0 {
		goto j
	}
	X = 1
	if b == d {
		i = X
		goto d
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if y == 0 {
		goto t
	}
	Y = *(*int32)(unsafe.Add(a, uint32(y)+8))
	if 1 <= Y {
		goto u
	}
	ac = 0
v:
	J = ac
k:
	ak = 0
	if J == ak {
		K = ak
		goto f
	}
c:
	m.Env.PyErr_Clear(m)
	a = m.M
	aO = m.G5
	return aO
f:
	return K
n:
	al = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < al {
		goto l
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = am
	if am != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
l:
	aP = m.G1
	aQ = m.G6
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	m.Env.PyErr_SetString(m, aR, aP+7967)
	a = m.M
	K = 0
	goto f
i:
	ay = m.Env.PyErr_GivenExceptionMatches(m, b, f)
	a = m.M
	if ay != 0 {
		goto c
	}
	az = m.Env.PyErr_GivenExceptionMatches(m, b, e)
	a = m.M
	V = az
	goto s
o:
	Q = 1
	if b == e {
		c = Q
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if u == 0 {
		goto w
	}
	R = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if 1 <= R {
		goto x
	}
	l = 0
	goto g
r:
	av = m.G21
	if f == av {
		c = h
		goto a
	}
	t = b
y:
	if t == 0 {
		goto z
	}
	P = *(*int32)(unsafe.Add(a, uint32(t)+128))
	if P != e {
		t = P
		goto y
	}
	c = h
	goto a
p:
	N = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if !(1 <= N) {
		l = 0
		goto g
	}
	q = o + 16
	r = N + -1
A:
	O = *(*int32)(unsafe.Add(a, uint32(q)))
	s = base.B2i32(O == f) | base.B2i32(O == e)
	if s != 0 {
		c = s
		goto a
	}
	if r != 0 {
		q = q + 4
		r = r + -1
		goto A
	}
	c = s
	goto a
z:
	aw = m.G21
	l = base.B2i32(e == aw)
	goto g
w:
	x = b
B:
	if x == 0 {
		goto C
	}
	U = *(*int32)(unsafe.Add(a, uint32(x)+128))
	if U != e {
		x = U
		goto B
	}
	c = Q
	goto a
x:
	v = u + 16
	w = R + -1
D:
	S = *(*int32)(unsafe.Add(a, uint32(v)))
	T = base.B2i32(S == e)
	if S == e {
		c = T
		goto a
	}
	if w != 0 {
		v = v + 4
		w = w + -1
		goto D
	}
	c = T
	goto a
C:
	ax = m.G21
	c = base.B2i32(e == ax)
	goto a
h:
	aN = m.Env.PyErr_GivenExceptionMatches(m, b, d)
	a = m.M
	J = aN
	goto k
j:
	if W&67108864 == 0 {
		goto h
	}
	C = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 1 <= C {
		goto E
	}
	I = 0
m:
	J = I
	goto k
d:
	ac = i
	goto v
t:
	B = b
F:
	if B == 0 {
		goto G
	}
	ab = *(*int32)(unsafe.Add(a, uint32(B)+128))
	if ab != d {
		B = ab
		goto F
	}
	i = X
	goto d
u:
	z = y + 16
	A = Y + -1
H:
	Z = *(*int32)(unsafe.Add(a, uint32(z)))
	aa = base.B2i32(Z == d)
	if Z == d {
		i = aa
		goto d
	}
	if A != 0 {
		z = z + 4
		A = A + -1
		goto H
	}
	i = aa
	goto d
G:
	aG = m.G21
	i = base.B2i32(d == aG)
	goto d
E:
	D = d + 16
	ad = C
I:
	aH = *(*int32)(unsafe.Add(a, uint32(D)))
	if b == aH {
		goto J
	}
	ae = ad + -1
	if ae != 0 {
		D = D + 4
		ad = ae
		goto I
	}
	E = 0
K:
	g = *(*int32)(unsafe.Add(a, uint32(d+16+E<<2)))
	aI = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)+84))
	if -1 < aJ {
		goto b
	}
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(g)+87)))
	if aK&64 == 0 {
		goto b
	}
	n = 1
	if b == g {
		j = n
		goto e
	}
	F = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if F == 0 {
		goto L
	}
	af = *(*int32)(unsafe.Add(a, uint32(F)+8))
	if af < 1 {
		goto b
	}
	G = F + 16
	ag = af
M:
	aL = *(*int32)(unsafe.Add(a, uint32(G)))
	if aL == g {
		j = n
		goto e
	}
	ah = ag + -1
	if ah == 0 {
		goto b
	}
	G = G + 4
	ag = ah
	goto M
J:
	I = 1
	goto m
e:
	I = j
	goto m
N:
	j = 0
	goto e
b:
	aj = E + 1
	if aj != C {
		E = aj
		goto K
	}
	goto N
L:
	H = b
O:
	if H == 0 {
		goto P
	}
	ai = *(*int32)(unsafe.Add(a, uint32(H)+128))
	if ai != g {
		H = ai
		goto O
	}
	j = n
	goto e
P:
	aM = m.G21
	if g == aM {
		j = n
		goto e
	}
	goto b
	goto b
}
func Fn8391(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var an, ao, ap, k, aq, b, f, ar, e, as, at, au, h, o, p, L int32
	var N, q, r, O, s, av, t, P, aw, Q, u, R, v, w, S, T int32
	var x, U, ax, c, l, ay, az, V, aA, d, aB, aC, aD, aE, W, aF int32
	var X, y, Y, z, A, Z, aa, B, ab, aG, i, ac, C, D, ad, aH int32
	var ae, E, g, aI, aJ, aK, n, F, af, G, ag, aL, ah, H, ai, aM int32
	var aj, j, I, aN, J, ak, aO, al, am, aP, aQ, aR, K int32
	an = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ao = m.G5
	if an == 2 {
		K = ao
		goto f
	}
	ap = m.G28
	k = Fn8395(m, l0, ap, 1)
	a = m.M
	if k != 0 {
		goto n
	}
	aq = m.G27
	b = m.Env.PyErr_Occurred(m)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(aq)))
	ar = m.G28
	if b == f {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(ar)))
	if b == e {
		goto c
	}
	as = *(*int32)(unsafe.Add(a, uint32(b)+4))
	at = *(*int32)(unsafe.Add(a, uint32(as)+84))
	if -1 < at {
		goto i
	}
	au = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if au&64 == 0 {
		goto i
	}
	if f == 0 {
		goto o
	}
	h = 1
	if b == f {
		c = h
		goto a
	}
	if b == e {
		c = h
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if o != 0 {
		goto p
	}
	p = b
q:
	if p == 0 {
		goto r
	}
	L = *(*int32)(unsafe.Add(a, uint32(p)+128))
	if L != f {
		p = L
		goto q
	}
	c = h
a:
	l = c
g:
	V = l
s:
	if V != 0 {
		goto c
	}
	aA = m.G74
	d = *(*int32)(unsafe.Add(a, uint32(aA)))
	if b == d {
		goto c
	}
	aB = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+84))
	if -1 < aC {
		goto h
	}
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if aD&64 == 0 {
		goto h
	}
	aE = *(*int32)(unsafe.Add(a, uint32(d)+4))
	W = *(*int32)(unsafe.Add(a, uint32(aE)+84))
	if -1 < W {
		goto j
	}
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(d)+87)))
	if aF&64 == 0 {
		goto j
	}
	X = 1
	if b == d {
		i = X
		goto d
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if y == 0 {
		goto t
	}
	Y = *(*int32)(unsafe.Add(a, uint32(y)+8))
	if 1 <= Y {
		goto u
	}
	ac = 0
v:
	J = ac
k:
	ak = 0
	if J == ak {
		K = ak
		goto f
	}
c:
	m.Env.PyErr_Clear(m)
	a = m.M
	aO = m.G5
	return aO
f:
	return K
n:
	al = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < al {
		goto l
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = am
	if am != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
l:
	aP = m.G1
	aQ = m.G6
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	m.Env.PyErr_SetString(m, aR, aP+7967)
	a = m.M
	K = 0
	goto f
i:
	ay = m.Env.PyErr_GivenExceptionMatches(m, b, f)
	a = m.M
	if ay != 0 {
		goto c
	}
	az = m.Env.PyErr_GivenExceptionMatches(m, b, e)
	a = m.M
	V = az
	goto s
o:
	Q = 1
	if b == e {
		c = Q
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if u == 0 {
		goto w
	}
	R = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if 1 <= R {
		goto x
	}
	l = 0
	goto g
r:
	av = m.G21
	if f == av {
		c = h
		goto a
	}
	t = b
y:
	if t == 0 {
		goto z
	}
	P = *(*int32)(unsafe.Add(a, uint32(t)+128))
	if P != e {
		t = P
		goto y
	}
	c = h
	goto a
p:
	N = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if !(1 <= N) {
		l = 0
		goto g
	}
	q = o + 16
	r = N + -1
A:
	O = *(*int32)(unsafe.Add(a, uint32(q)))
	s = base.B2i32(O == f) | base.B2i32(O == e)
	if s != 0 {
		c = s
		goto a
	}
	if r != 0 {
		q = q + 4
		r = r + -1
		goto A
	}
	c = s
	goto a
z:
	aw = m.G21
	l = base.B2i32(e == aw)
	goto g
w:
	x = b
B:
	if x == 0 {
		goto C
	}
	U = *(*int32)(unsafe.Add(a, uint32(x)+128))
	if U != e {
		x = U
		goto B
	}
	c = Q
	goto a
x:
	v = u + 16
	w = R + -1
D:
	S = *(*int32)(unsafe.Add(a, uint32(v)))
	T = base.B2i32(S == e)
	if S == e {
		c = T
		goto a
	}
	if w != 0 {
		v = v + 4
		w = w + -1
		goto D
	}
	c = T
	goto a
C:
	ax = m.G21
	c = base.B2i32(e == ax)
	goto a
h:
	aN = m.Env.PyErr_GivenExceptionMatches(m, b, d)
	a = m.M
	J = aN
	goto k
j:
	if W&67108864 == 0 {
		goto h
	}
	C = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 1 <= C {
		goto E
	}
	I = 0
m:
	J = I
	goto k
d:
	ac = i
	goto v
t:
	B = b
F:
	if B == 0 {
		goto G
	}
	ab = *(*int32)(unsafe.Add(a, uint32(B)+128))
	if ab != d {
		B = ab
		goto F
	}
	i = X
	goto d
u:
	z = y + 16
	A = Y + -1
H:
	Z = *(*int32)(unsafe.Add(a, uint32(z)))
	aa = base.B2i32(Z == d)
	if Z == d {
		i = aa
		goto d
	}
	if A != 0 {
		z = z + 4
		A = A + -1
		goto H
	}
	i = aa
	goto d
G:
	aG = m.G21
	i = base.B2i32(d == aG)
	goto d
E:
	D = d + 16
	ad = C
I:
	aH = *(*int32)(unsafe.Add(a, uint32(D)))
	if b == aH {
		goto J
	}
	ae = ad + -1
	if ae != 0 {
		D = D + 4
		ad = ae
		goto I
	}
	E = 0
K:
	g = *(*int32)(unsafe.Add(a, uint32(d+16+E<<2)))
	aI = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)+84))
	if -1 < aJ {
		goto b
	}
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(g)+87)))
	if aK&64 == 0 {
		goto b
	}
	n = 1
	if b == g {
		j = n
		goto e
	}
	F = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if F == 0 {
		goto L
	}
	af = *(*int32)(unsafe.Add(a, uint32(F)+8))
	if af < 1 {
		goto b
	}
	G = F + 16
	ag = af
M:
	aL = *(*int32)(unsafe.Add(a, uint32(G)))
	if aL == g {
		j = n
		goto e
	}
	ah = ag + -1
	if ah == 0 {
		goto b
	}
	G = G + 4
	ag = ah
	goto M
J:
	I = 1
	goto m
e:
	I = j
	goto m
N:
	j = 0
	goto e
b:
	aj = E + 1
	if aj != C {
		E = aj
		goto K
	}
	goto N
L:
	H = b
O:
	if H == 0 {
		goto P
	}
	ai = *(*int32)(unsafe.Add(a, uint32(H)+128))
	if ai != g {
		H = ai
		goto O
	}
	j = n
	goto e
P:
	aM = m.G21
	if g == aM {
		j = n
		goto e
	}
	goto b
	goto b
}
func Fn8394(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var o, b, p, q, r, s, t, c, u, e, v, w, x, f, g, d int32
	var y, h, z, i, j, A, B, C, D, E, k, F, l, n int32
	_ = x
	o = m.G0
	b = o - 16
	m.G0 = b
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	switch p {
	case 0:
		goto d
	default:
	case 2:
		goto e
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	g = q
f:
	d = 0
	switch l2 + -1 {
	case 0:
		i = d
		j = d
		goto a
	case 1:
		h = d
		goto b
	case 2:
		goto g
	default:
	}
	C = m.G1
	D = m.G15
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	m.Env.PyErr_SetString(m, E, C+12433)
	a = m.M
	k = 0
h:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	l = Fn8396(m, F, k, 0)
	a = m.M
	if l != 0 {
		n = l
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 2
c:
	n = 0
i:
	m.G0 = b + 16
	return n
d:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(c)+70)))
	if u == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 2
	e = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 4593
	v = m.G6
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	x = m.Env.PyErr_Format(m, w, e+44664, b)
	a = m.M
	goto c
e:
	r = m.G1
	s = m.G6
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	m.Env.PyErr_SetString(m, t, r+99781)
	a = m.M
	goto c
j:
	f = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+70)) = uint8(f)
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = f
	g = c
	goto f
a:
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = Fn8380(m, g, A, i, j, 0, 1)
	a = m.M
	k = B
	goto h
b:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	i = z
	j = h
	goto a
g:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	h = y
	goto b
}
func Fn8395(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var Y, i, Z, aa, ab, ac, ad, l, ae, af, y, z, ag, ah, ai, A int32
	var B, n, aj, C, ak, D, E, al, f, am, an, ao, ap, aq, ar, as int32
	var F, at, G, au, H, av, I, J, aw, K, L, ax, ay, az, N, aA int32
	var j, b, aB, g, aC, d, aD, aE, aF, h, o, p, O, P, q, r int32
	var Q, s, aG, t, R, aH, S, u, T, v, w, U, V, x, W, aI int32
	var c, k, aJ, aK, X, aL, aM, e int32
	_ = ai
	Y = m.G0
	i = Y - 16
	m.G0 = i
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	switch Z {
	case 0:
		goto k
	default:
	case 2:
		goto l
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	B = aa
m:
	n = 0
	switch l2 + -1 {
	case 0:
		D = n
		E = n
		goto e
	case 1:
		C = n
		goto f
	case 2:
		goto n
	default:
	}
	aq = m.G1
	ar = m.G15
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	m.Env.PyErr_SetString(m, as, aq+12433)
	a = m.M
	F = 0
	at = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if at == F {
		goto g
	}
	G = F
o:
	au = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	H = Fn8396(m, au, G, 0)
	a = m.M
	if H != 0 {
		e = H
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 2
	av = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	I = 0
	*(*uint8)(unsafe.Add(a, uint32(av)+70)) = uint8(I)
	e = I
b:
	m.G0 = i + 16
	return e
k:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(l)+70)))
	if ae == 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 2
	af = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	y = m.G1
	if af != 0 {
		goto q
	}
	z = 50418
r:
	*(*int32)(unsafe.Add(a, uint32(i))) = y + z
	ag = m.G6
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	ai = m.Env.PyErr_Format(m, ah, y+44664, i)
	a = m.M
	e = 0
	goto b
l:
	ab = m.G1
	ac = m.G6
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	m.Env.PyErr_SetString(m, ad, ab+99734)
	a = m.M
	e = 0
	goto b
p:
	A = 1
	*(*uint8)(unsafe.Add(a, uint32(l)+70)) = uint8(A)
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = A
	B = l
	goto m
q:
	z = 3771
	goto r
h:
	b = m.Env.PyErr_Occurred(m)
	a = m.M
	if b == 0 {
		e = j
		goto b
	}
	aB = m.G74
	g = *(*int32)(unsafe.Add(a, uint32(aB)))
	aC = m.G28
	if b == g {
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32(aC)))
	if b == d {
		goto c
	}
	aD = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(aD)+84))
	if -1 < aE {
		goto i
	}
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if aF&64 == 0 {
		goto i
	}
	if g == 0 {
		goto s
	}
	h = 1
	if b == g {
		c = h
		goto a
	}
	if b == d {
		c = h
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if o != 0 {
		goto t
	}
	p = b
u:
	if p == 0 {
		goto v
	}
	O = *(*int32)(unsafe.Add(a, uint32(p)+128))
	if O != g {
		p = O
		goto u
	}
	c = h
a:
	k = c
d:
	X = k
w:
	if X == 0 {
		e = j
		goto b
	}
c:
	m.Env.PyErr_Clear(m)
	a = m.M
	aL = m.G27
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	m.Env.PyErr_SetNone(m, aM)
	a = m.M
	e = j
	goto b
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 2
	N = 0
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(aA)+70)) = uint8(N)
	j = N
	goto h
x:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 2
	J = 0
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(aw)+70)) = uint8(J)
	K = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < K {
		goto j
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = L
	if L != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
j:
	ax = m.G1
	ay = m.G6
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	m.Env.PyErr_SetString(m, az, ax+7929)
	a = m.M
	e = J
	goto b
e:
	al = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = Fn8380(m, B, al, D, E, 0, 1)
	a = m.M
	am = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if am != 0 {
		G = f
		goto o
	}
	if f == 0 {
		goto g
	}
	an = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[100])))
	if ao == ap {
		goto x
	}
	j = f
	goto h
f:
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	D = ak
	E = C
	goto e
n:
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	C = aj
	goto f
i:
	aJ = m.Env.PyErr_GivenExceptionMatches(m, b, g)
	a = m.M
	if aJ != 0 {
		goto c
	}
	aK = m.Env.PyErr_GivenExceptionMatches(m, b, d)
	a = m.M
	X = aK
	goto w
s:
	S = 1
	if b == d {
		c = S
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if u == 0 {
		goto y
	}
	T = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if 1 <= T {
		goto z
	}
	k = 0
	goto d
v:
	aG = m.G21
	if g == aG {
		c = h
		goto a
	}
	t = b
A:
	if t == 0 {
		goto B
	}
	R = *(*int32)(unsafe.Add(a, uint32(t)+128))
	if R != d {
		t = R
		goto A
	}
	c = h
	goto a
t:
	P = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if !(1 <= P) {
		k = 0
		goto d
	}
	q = o + 16
	r = P + -1
C:
	Q = *(*int32)(unsafe.Add(a, uint32(q)))
	s = base.B2i32(Q == g) | base.B2i32(Q == d)
	if s != 0 {
		c = s
		goto a
	}
	if r != 0 {
		q = q + 4
		r = r + -1
		goto C
	}
	c = s
	goto a
B:
	aH = m.G21
	k = base.B2i32(d == aH)
	goto d
y:
	x = b
D:
	if x == 0 {
		goto E
	}
	W = *(*int32)(unsafe.Add(a, uint32(x)+128))
	if W != d {
		x = W
		goto D
	}
	c = S
	goto a
z:
	v = u + 16
	w = T + -1
F:
	U = *(*int32)(unsafe.Add(a, uint32(v)))
	V = base.B2i32(U == d)
	if U == d {
		c = V
		goto a
	}
	if w != 0 {
		v = v + 4
		w = w + -1
		goto F
	}
	c = V
	goto a
E:
	aI = m.G21
	c = base.B2i32(d == aI)
	goto a
}
func Fn8550(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bO, b, N, bP, x, ae, O, af, P, ag, Q, ah, R, ai, bQ, bR int32
	var S, aj, T, ak, U, al, V, am, y, bS, bT, bU, bV, bW, an, ao int32
	var W, ap, X, bX, aq, ar, Y, n, o, bY, bZ, b0, b1, as, at, j int32
	var b2, b3, b4, d, au, av, aw, z, ax, ay, A, Z, b5, b6, b7, az int32
	var aA, b8, b9, e, aB, aC, aD, aE, ca, cb, B, aF, aa, aG, aH, aI int32
	var aJ, aK, cc, cd, aL, ce, cf, aM, cg, ch, ci, k, cj, ck, aN, aO int32
	var aP, cl, cm, aQ, cn, aR, co, aS, cp, cq, aT, cr, aU, cs, aV, ct int32
	var cu, aW, aX, cv, ab, cw, p, aY, aZ, cx, cy, cz, a0, f, cA, a1 int32
	var cB, a2, cC, cD, h, a3, a4, cE, a5, cF, a6, cG, cH, a7, a8, a9 int32
	var ba, cI, ac, cJ, q, bb, bc, cK, cL, cM, bd, g, cN, be, cO, bf int32
	var cP, cQ, i, bg, bh, cR, bi, cS, bj, cT, cU, bk, bl, bm, bn, bo int32
	var bp, C, D, bq, br, r, s, bs, bt, c, bu, ad, bv, t, u, bw int32
	var bx, l, E, by, bz, F, bA, bB, G, bC, bD, v, H, cV, cW, cX int32
	var I, bE, bF, J, bG, bH, K, bI, bJ, L, bK, bL, bM, w int32
	var bN, cY, cZ int64
	_, _ = bU, cX
	bO = m.G0
	b = bO - 112
	m.G0 = b
	bN = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bN
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bN
	N = m.G1
	bP = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[101])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bP
	cY = *(*int64)(unsafe.Add(a, uint32(N)+uint32(_consts[102])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(N)+uint32(_consts[103])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cZ
	if l3 == 0 {
		goto n
	}
	x = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if x < 0 {
		goto c
	}
	if x == 0 {
		goto n
	}
	ae = l1 + l2<<2
	switch l2 {
	case 0:
		goto I
	case 1:
		goto o
	case 2:
		goto p
	case 3:
		goto q
	case 4:
		goto J
	default:
	}
K:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 4
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = y + 76841
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = y + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = y + 20997
	bS = m.G15
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	bU = m.Env.PyErr_Format(m, bT, y+99579, b)
	a = m.M
d:
	J = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if J == 0 {
		goto g
	}
	bG = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bG {
		goto g
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bH
	if bH != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
g:
	K = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if K == 0 {
		goto h
	}
	bI = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bI {
		goto h
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bJ
	if bJ != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
h:
	L = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if L == 0 {
		goto i
	}
	bK = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bK {
		goto i
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bL
	if bL != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
i:
	bM = m.G1
	Fn8351(m, bM+71676, 33, bM+1011)
	a = m.M
	w = 0
e:
	m.G0 = b + 112
	return w
c:
	I = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if I == 0 {
		goto d
	}
	bE = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bE {
		goto d
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bF
	if bF != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 4
	H = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = H + 76841
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = H + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = H + 20997
	cV = m.G15
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	cX = m.Env.PyErr_Format(m, cW, H+99579, b+32)
	a = m.M
	goto c
L:
	v = o + 2
	goto b
M:
	v = o + 3
	goto b
f:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if j != 0 {
		goto N
	}
	b2 = m.G1
	b3 = m.G6
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	m.Env.PyErr_SetString(m, b4, b2+41105)
	a = m.M
	c = 34
a:
	bu = m.G1
	Fn8351(m, bu+71676, c, bu+1011)
	a = m.M
	ad = 0
	bv = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if bv == ad {
		l = ad
		goto j
	}
	t = bv
	u = ad
r:
	bw = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bw {
		l = u
		goto j
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bx
	if bx != 0 {
		l = u
		goto j
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	l = u
j:
	E = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if E == 0 {
		goto k
	}
	by = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < by {
		goto k
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bz
	if bz != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
k:
	F = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if F == 0 {
		goto l
	}
	bA = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bA {
		goto l
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bB
	if bB != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
l:
	G = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if G == 0 {
		w = l
		goto e
	}
	bC = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bC {
		w = l
		goto e
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bD
	if bD != 0 {
		w = l
		goto e
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	w = l
	goto e
s:
	an = 0
	ao = (an - l2) & 3
	if ao == an {
		Y = l2
		goto O
	}
	W = b + 96 + l2<<2
	ap = ao
	X = l2
P:
	bX = *(*int32)(unsafe.Add(a, uint32(W)))
	if bX == 0 {
		v = X
		goto b
	}
	aq = X + 1
	ar = ap + -1
	if ar != 0 {
		W = W + 4
		ap = ar
		X = aq
		goto P
	}
	Y = aq
O:
	if uint32(l2+-1) < 3 {
		goto f
	}
	n = b + 96 + Y<<2
	o = Y
Q:
	bY = *(*int32)(unsafe.Add(a, uint32(n)))
	if bY == 0 {
		v = o
		goto b
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(n+4)))
	if bZ != 0 {
		goto R
	}
	v = o + 1
	goto b
I:
	bV = m.G1
	bW = Fn8542(m, l3, ae, b+64, b+96, l2, x, bV+76841)
	a = m.M
	if bW < 0 {
		goto c
	}
	goto s
n:
	if l2 != 4 {
		goto K
	}
	S = *(*int32)(unsafe.Add(a, uint32(l1)))
	aj = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < aj {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = aj + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = S
	T = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ak {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = ak + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = T
	U = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	al = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < al {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = al + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = U
	V = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	am = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < am {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = am + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = V
	goto f
o:
	R = *(*int32)(unsafe.Add(a, uint32(l1)))
	ai = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ai {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = ai + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = R
	bQ = m.G1
	bR = Fn8542(m, l3, ae, b+64, b+96, l2, x, bQ+76841)
	a = m.M
	if bR < 0 {
		goto c
	}
	if 3 < uint32(l2) {
		goto f
	}
	goto s
p:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ah {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = ah + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = Q
	goto o
q:
	P = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ag = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ag {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = ag + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = P
	goto p
J:
	O = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	af = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < af {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = af + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = O
	goto q
R:
	b0 = *(*int32)(unsafe.Add(a, uint32(n+8)))
	if b0 == 0 {
		goto L
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(n+12)))
	if b1 == 0 {
		goto M
	}
	as = 4
	at = o + as
	if at != as {
		n = n + 16
		o = at
		goto Q
	}
	goto f
N:
	d = *(*int32)(unsafe.Add(a, uint32(b)+96))
	au = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < au {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = au + 1
aa:
	av = *(*int32)(unsafe.Add(a, uint32(b)+108))
	aw = *(*int32)(unsafe.Add(a, uint32(b)+104))
	z = *(*int32)(unsafe.Add(a, uint32(b)+100))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	ax = b + 68
	ay = m.G1
	A = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[104])))
	Z = *(*int32)(unsafe.Add(a, uint32(A)+4))
	b5 = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[105])))
	if Z != b5 {
		goto ab
	}
	az = 24
ac:
	aA = *(*int32)(unsafe.Add(a, uint32(A+az)))
	if aA == 0 {
		goto t
	}
	b8 = m.T0[aA].(func(*base.Module, int32, int32, int32, int32) int32)(m, A, ax, -2147483646, 0)
	a = m.M
	e = b8
ad:
	aB = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aB {
		goto u
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aC
	if aC != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
u:
	aD = 34
	if e == 0 {
		c = aD
		goto a
	}
	aE = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aE {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = aE + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = z
	ca = m.G1
	cb = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	B = m.Env.PyObject_VectorcallMethod(m, cb, b+64, int32(-2147483646), int32(0))
	a = m.M
	aF = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aF {
		goto m
	}
	aa = aF + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aa
	if aa != 0 {
		aH = aa
		goto af
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	aG = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aG {
		goto m
	}
	aH = aG
af:
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aI
	if aI != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
m:
	if B == 0 {
		c = aD
		goto a
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aJ {
		goto v
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aK
	if aK != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
v:
	cc = m.G1
	cd = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[107])))
	if cd == 0 {
		goto w
	}
	aL = *(*int32)(unsafe.Add(a, uint32(z)+4))
	ce = m.G11
	cf = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[108])))
	if aL == ce {
		goto ag
	}
	cg = m.G33
	if aL != cg {
		goto ah
	}
ag:
	ch = Fn8551(m, z, aM)
	a = m.M
	k = ch
ai:
	if k == 0 {
		goto x
	}
	cj = m.G1
	ck = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[109])))
	aN = Fn8552(m, k, ck)
	a = m.M
	if 0 <= aN {
		goto aj
	}
	r = k
	s = 35
y:
	bs = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bs {
		c = s
		goto a
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bt
	if bt != 0 {
		c = s
		goto a
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	c = s
	goto a
t:
	b9 = m.Env.PyObject_VectorcallDict(m, A, ax, int32(-2147483646), int32(0))
	a = m.M
	e = b9
	goto ad
ab:
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+85)))
	if b6&8 == 0 {
		goto t
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(Z)+28))
	az = b7
	goto ac
w:
	cn = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[110])))
	co = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aS = *(*int32)(unsafe.Add(a, uint32(co)+76))
	if aS == 0 {
		goto ak
	}
	cp = m.T0[aS].(func(*base.Module, int32, int32, int32) int32)(m, d, aR, aw)
	a = m.M
	aT = cp
al:
	if 0 <= aT {
		goto am
	}
	c = 36
	goto a
ah:
	ci = m.Env.PyObject_GetItem(m, z, aM)
	a = m.M
	k = ci
	goto ai
x:
	c = 35
	goto a
aj:
	aO = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aO {
		goto z
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aP
	if aP != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
z:
	if aN != 0 {
		goto w
	}
	cl = m.G37
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	aQ = 0
	Fn8388(m, cm, aQ, aQ)
	a = m.M
	goto x
ak:
	cq = m.Env.PyObject_SetAttr(m, d, aR, aw)
	a = m.M
	aT = cq
	goto al
am:
	cr = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[111])))
	cs = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aV = *(*int32)(unsafe.Add(a, uint32(cs)+76))
	if aV == 0 {
		goto an
	}
	ct = m.T0[aV].(func(*base.Module, int32, int32, int32) int32)(m, d, aU, av)
	a = m.M
	aW = ct
ao:
	if 0 <= aW {
		goto ap
	}
	c = 37
	goto a
an:
	cu = m.Env.PyObject_SetAttr(m, d, aU, av)
	a = m.M
	aW = cu
	goto ao
ap:
	aX = m.G1
	cv = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[112])))
	ab = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[113])))
	cw = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	p = m.Env.X_PyDict_GetItem_KnownHash(m, cv, ab, cw)
	a = m.M
	if p == 0 {
		goto aq
	}
	aY = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aY {
		f = p
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = aY + 1
	f = p
A:
	cA = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[114])))
	cB = *(*int32)(unsafe.Add(a, uint32(f)+4))
	a2 = *(*int32)(unsafe.Add(a, uint32(cB)+72))
	if a2 == 0 {
		goto ar
	}
	cC = m.T0[a2].(func(*base.Module, int32, int32) int32)(m, f, a1)
	a = m.M
	h = cC
as:
	if h != 0 {
		goto at
	}
	r = f
	s = 38
	goto y
aq:
	aZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if aZ == 0 {
		goto B
	}
	cx = m.G18
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	cz = m.Env.PyErr_GivenExceptionMatches(m, aZ, cy)
	a = m.M
	if cz != 0 {
		goto au
	}
	c = 38
	goto a
B:
	a0 = Fn8354(m, ab)
	a = m.M
	if a0 != 0 {
		f = a0
		goto A
	}
	c = 38
	goto a
au:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto B
ar:
	cD = m.Env.PyObject_GetAttr(m, f, a1)
	a = m.M
	h = cD
	goto as
at:
	a3 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < a3 {
		goto C
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = a4
	if a4 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
C:
	cE = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[115])))
	cF = *(*int32)(unsafe.Add(a, uint32(d)+4))
	a6 = *(*int32)(unsafe.Add(a, uint32(cF)+76))
	if a6 == 0 {
		goto av
	}
	cG = m.T0[a6].(func(*base.Module, int32, int32, int32) int32)(m, d, a5, h)
	a = m.M
	a7 = cG
aw:
	if 0 <= a7 {
		goto ax
	}
	C = h
	D = 38
ay:
	bq = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bq {
		c = D
		goto a
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = br
	if br != 0 {
		c = D
		goto a
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	c = D
	goto a
av:
	cH = m.Env.PyObject_SetAttr(m, d, a5, h)
	a = m.M
	a7 = cH
	goto aw
ax:
	a8 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < a8 {
		goto D
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = a9
	if a9 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
D:
	ba = m.G1
	cI = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[112])))
	ac = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[113])))
	cJ = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	q = m.Env.X_PyDict_GetItem_KnownHash(m, cI, ac, cJ)
	a = m.M
	if q == 0 {
		goto az
	}
	bb = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bb {
		g = q
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = bb + 1
	g = q
E:
	cN = m.G1
	be = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[114])))
	cO = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bf = *(*int32)(unsafe.Add(a, uint32(cO)+72))
	if bf == 0 {
		goto aA
	}
	cP = m.T0[bf].(func(*base.Module, int32, int32) int32)(m, g, be)
	a = m.M
	i = cP
aB:
	if i != 0 {
		goto aC
	}
	C = g
	D = 39
	goto ay
az:
	bc = m.Env.PyErr_Occurred(m)
	a = m.M
	if bc == 0 {
		goto F
	}
	cK = m.G18
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	cM = m.Env.PyErr_GivenExceptionMatches(m, bc, cL)
	a = m.M
	if cM != 0 {
		goto aD
	}
	c = 39
	goto a
F:
	bd = Fn8354(m, ac)
	a = m.M
	if bd != 0 {
		g = bd
		goto E
	}
	c = 39
	goto a
aD:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto F
aA:
	cQ = m.Env.PyObject_GetAttr(m, g, be)
	a = m.M
	i = cQ
	goto aB
aC:
	bg = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bg {
		goto G
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bh
	if bh != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
G:
	cR = m.G1
	bi = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[116])))
	cS = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bj = *(*int32)(unsafe.Add(a, uint32(cS)+76))
	if bj == 0 {
		goto aE
	}
	cT = m.T0[bj].(func(*base.Module, int32, int32, int32) int32)(m, d, bi, i)
	a = m.M
	bk = cT
aF:
	if 0 <= bk {
		goto aG
	}
	r = i
	s = 39
	goto y
aE:
	cU = m.Env.PyObject_SetAttr(m, d, bi, i)
	a = m.M
	bk = cU
	goto aF
aG:
	bl = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bl {
		goto H
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bm
	if bm != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
H:
	bn = m.G5
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < bo {
		t = d
		u = bn
		goto r
	}
	bp = m.G5
	*(*int32)(unsafe.Add(a, uint32(bp))) = bo + 1
	t = d
	u = bp
	goto r
}
func Fn11134(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aV, da, b, db, au, av, aW, dc, dd, t, W, de, df, dg, X, aX int32
	var c, Y, dh, aY, di, aZ, dj, Z, dk, dl, dm, a0, a1, dn, u, a2 int32
	var do, aw, dp, N, a3, a4, dq, dr, ds, a5, ax, O, k, a6, a7, a8 int32
	var a9, dt, du, dv, dw, ba, bb, ay, bc, bd, be, bf, az, bg, bh, bi int32
	var bj, bk, aA, bl, bm, aB, bn, bo, bp, bq, dx, e, H, dy, aC, v int32
	var dz, br, aD, bs, aE, bt, dA, aa, d, f, dB, bu, dC, bv, dD, dE int32
	var g, bw, dF, dG, aF, bx, aG, by, bz, bA, dH, bB, dI, bC, dJ, dK int32
	var l, bD, dL, aH, dM, P, bE, bF, dN, dO, dP, bG, aI, I, J, bH int32
	var bI, ab, Q, bJ, bK, bL, bM, bN, bO, o, bP, ac, ad, bQ, bR, bS int32
	var bT, bU, bV, ae, bW, bX, bY, af, bZ, b0, b1, ag, b2, b3, w, b4 int32
	var dQ, ah, x, p, dR, b5, dS, dT, dU, dV, dW, aJ, b6, aK, b7, dX int32
	var b8, aL, b9, dY, dZ, aM, aN, ca, d0, cb, d1, d2, h, y, cc, cd int32
	var d3, d4, R, z, ce, aO, cf, cg, ch, d5, ci, d6, cj, d7, d8, n int32
	var ck, cl, d9, aP, ea, S, cm, cn, eb, ec, ed, co, A, aQ, cp, cq int32
	var cr, cs, B, ct, aR, cu, cv, aS, cw, cx, aT, cy, cz, cA, ai, cB int32
	var cC, cD, cE, cF, cG, cH, cI, K, L, aU, C, D, E, F, G, cJ int32
	var aj, cK, cL, cM, cN, cO, cP, ak, al, am, an, ao, ap, cQ, cR, q int32
	var r, T, U, s, aq, cS, cT, ar, cU, cV, as, cW, cX, cY, cZ, c0 int32
	var c1, c2, c3, c4, i, j, c5, c6, at, c7, c8, c9, V int32
	var ee int64
	_, _ = dg, dm
	aV = 0
	da = m.G0
	b = da - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aV
	db = m.G1
	ee = *(*int64)(unsafe.Add(a, uint32(db)+uint32(_consts[117])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ee
	if l3 == aV {
		goto D
	}
	au = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if au < 0 {
		goto b
	}
	if au == 0 {
		goto D
	}
	switch l2 {
	case 0:
		goto E
	case 1:
		goto ae
	default:
	}
af:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	Z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = Z + 17146
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = Z + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = Z + 100125
	dk = m.G15
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	dm = m.Env.PyErr_Format(m, dl, Z+99579, b)
	a = m.M
b:
	c9 = m.G1
	Fn10885(m, c9+17130, 568, c9+2805)
	a = m.M
	V = 0
f:
	m.G0 = b + 80
	return V
F:
	if u != 0 {
		goto ag
	}
	be = 0
	bf = 569
ah:
	az = 0
	q = az
	r = az
	T = be
	U = bf
	s = az
g:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aq == 0 {
		goto i
	}
	cS = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < cS {
		goto i
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = cT
	if cT != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
i:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ar == 0 {
		goto j
	}
	cU = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < cU {
		goto j
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = cV
	if cV != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
j:
	as = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if as == 0 {
		goto k
	}
	cW = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < cW {
		goto k
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = cX
	if cX != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
k:
	if s == 0 {
		goto l
	}
	cY = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cY {
		goto l
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cZ
	if cZ != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
l:
	if r == 0 {
		goto m
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < c0 {
		goto m
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = c1
	if c1 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
m:
	if q == 0 {
		goto n
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < c2 {
		goto n
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = c3
	if c3 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
n:
	c4 = m.G1
	Fn10885(m, c4+17130, U, c4+2805)
	a = m.M
	i = T
	j = 0
a:
	if i == 0 {
		goto o
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < c5 {
		goto o
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = c6
	if c6 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
o:
	at = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if at == 0 {
		V = j
		goto f
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < c7 {
		V = j
		goto f
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = c8
	if c8 != 0 {
		V = j
		goto f
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
	V = j
	goto f
ai:
	dn = m.Env.PyObject_GetAttr(m, c, aY)
	a = m.M
	u = dn
	goto F
aj:
	if t == 0 {
		goto b
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < a0 {
		goto b
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = a1
	if a1 != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	goto b
p:
	Y = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Y
	dh = m.G1
	aY = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[118])))
	di = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aZ = *(*int32)(unsafe.Add(a, uint32(di)+72))
	if aZ == Y {
		goto ai
	}
	dj = m.T0[aZ].(func(*base.Module, int32, int32) int32)(m, c, aY)
	a = m.M
	u = dj
	goto F
D:
	if l2 != 1 {
		goto af
	}
	X = *(*int32)(unsafe.Add(a, uint32(l1)))
	aX = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < aX {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = aX + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = X
	c = X
	goto p
E:
	dc = m.G1
	dd = Fn11038(m, l3, l1+l2<<2, b+56, b+52, l2, au, dc+17146)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if dd < 0 {
		goto aj
	}
	if l2 != 0 {
		c = t
		goto p
	}
	if t != 0 {
		c = t
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	W = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = W + 17146
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = W + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = W + 100125
	de = m.G15
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	dg = m.Env.PyErr_Format(m, df, W+99579, b+32)
	a = m.M
	goto b
ae:
	av = *(*int32)(unsafe.Add(a, uint32(l1)))
	aW = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < aW {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = aW + 1
al:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = av
	goto E
G:
	cQ = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < cQ {
		q = ak
		r = al
		T = an
		U = ao
		s = ap
		goto g
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = cR
	if cR != 0 {
		q = ak
		r = al
		T = an
		U = ao
		s = ap
		goto g
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
	q = ak
	r = al
	T = an
	U = ao
	s = ap
	goto g
H:
	bh = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bh {
		goto I
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bi
	if bi != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
I:
	bj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bj
	if bg == bj {
		goto am
	}
	bk = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[119])))
	bl = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741824 <= bl {
		e = aA
		goto J
	}
	bo = bk + 934040
	bp = bl
	bq = aA
an:
	*(*int32)(unsafe.Add(a, uint32(bq))) = bp + 1
	dx = *(*int32)(unsafe.Add(a, uint32(bo)))
	e = dx
J:
	H = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	dy = *(*int32)(unsafe.Add(a, uint32(H)+92))
	aC = dy
ao:
	v = *(*int32)(unsafe.Add(a, uint32(aC)))
	if v == 0 {
		goto ap
	}
	dz = m.G5
	if v != dz {
		goto aq
	}
ap:
	br = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	if br != 0 {
		aC = br
		goto ao
	}
	aD = 0
	aa = aD
	d = aD
	f = aD
ar:
	dB = m.G1
	bu = *(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[120])))
	dC = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bv = *(*int32)(unsafe.Add(a, uint32(dC)+72))
	if bv == 0 {
		goto as
	}
	dD = m.T0[bv].(func(*base.Module, int32, int32) int32)(m, c, bu)
	a = m.M
	g = dD
at:
	if g == 0 {
		goto c
	}
	bw = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bw {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = bw + 1
au:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = e
	dF = m.G1
	dG = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = g
	aF = m.Env.PyObject_VectorcallMethod(m, dG, b+56, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aF
	bx = *(*int32)(unsafe.Add(a, uint32(g)))
	if bx < 1073741824 {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
q:
	if aF == 0 {
		goto c
	}
	dH = m.G1
	bB = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[118])))
	dI = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bC = *(*int32)(unsafe.Add(a, uint32(dI)+72))
	if bC == 0 {
		goto aw
	}
	dJ = m.T0[bC].(func(*base.Module, int32, int32) int32)(m, c, bB)
	a = m.M
	l = dJ
ax:
	if l == 0 {
		goto c
	}
	bD = m.G1
	dL = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[122])))
	aH = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[123])))
	dM = *(*int32)(unsafe.Add(a, uint32(aH)+12))
	P = m.Env.X_PyDict_GetItem_KnownHash(m, dL, aH, dM)
	a = m.M
	if P == 0 {
		goto ay
	}
	bE = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bE {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = bE + 1
az:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = P
	I = P
aA:
	J = m.Env.PyNumber_Invert(m, I)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = J
	if J == 0 {
		Q = I
		goto r
	}
	bH = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bH {
		goto K
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bI
	if bI != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
K:
	ab = Fn11128(m, l, J)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ab
	if ab != 0 {
		goto aB
	}
	Q = 0
r:
	bJ = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bJ {
		goto L
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bK
	if bK != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
L:
	if Q == 0 {
		goto c
	}
	ae = Q
aC:
	bW = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < bW {
		goto c
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = bX
	if bX != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
c:
	bY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bY
	af = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if af == bY {
		goto s
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < bZ {
		goto s
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = b0
	if b0 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
s:
	b1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = b1
	ag = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if ag == b1 {
		goto t
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < b2 {
		goto t
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = b3
	if b3 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
t:
	w = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = w
	b4 = *(*int32)(unsafe.Add(a, uint32(H)+88))
	dQ = m.G84
	ah = 574
	if b4 == w {
		K = ah
		L = w
		goto d
	}
	x = *(*int32)(unsafe.Add(a, uint32(b4)+4))
	p = *(*int32)(unsafe.Add(a, uint32(dQ)))
	if x == p {
		goto u
	}
	dR = *(*int32)(unsafe.Add(a, uint32(p)+4))
	b5 = *(*int32)(unsafe.Add(a, uint32(dR)+84))
	if b5&67108864 == 0 {
		goto aD
	}
	dS = Fn10905(m, x, p)
	a = m.M
	aM = dS
M:
	if aM == 0 {
		K = ah
		L = w
		goto d
	}
u:
	aN = m.G1
	Fn10885(m, aN+17130, 574, aN+2805)
	a = m.M
	Fn10886(m, H, b+68, b+76, b+72)
	a = m.M
	ca = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[120])))
	d0 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cb = *(*int32)(unsafe.Add(a, uint32(d0)+72))
	if cb == 0 {
		goto aE
	}
	d1 = m.T0[cb].(func(*base.Module, int32, int32) int32)(m, c, ca)
	a = m.M
	h = d1
aF:
	y = 576
	if h == 0 {
		K = y
		L = w
		goto d
	}
	cc = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cc {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = cc + 1
aG:
	cd = m.G1
	d3 = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = d3
	d4 = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = h
	R = 0
	z = m.Env.PyObject_VectorcallMethod(m, d4, b+56, int32(-2147483646), R)
	a = m.M
	ce = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ce {
		goto v
	}
	aO = ce + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aO
	if aO != 0 {
		cg = aO
		goto aH
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	cf = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cf {
		goto v
	}
	cg = cf
aH:
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ch
	if ch != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
v:
	if z == 0 {
		K = y
		L = R
		goto d
	}
	d5 = m.G1
	ci = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[118])))
	d6 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cj = *(*int32)(unsafe.Add(a, uint32(d6)+72))
	if cj == 0 {
		goto aI
	}
	d7 = m.T0[cj].(func(*base.Module, int32, int32) int32)(m, c, ci)
	a = m.M
	n = d7
aJ:
	if n != 0 {
		goto aK
	}
	ck = 0
	C = ck
	D = ck
	E = z
	F = y
	G = R
e:
	cJ = *(*int32)(unsafe.Add(a, uint32(H)+92))
	aj = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = aa
	if aj == 0 {
		goto w
	}
	cK = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < cK {
		goto w
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = cL
	if cL != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
w:
	if d == 0 {
		goto x
	}
	cM = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cM {
		goto x
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cN
	if cN != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
x:
	if f == 0 {
		goto y
	}
	cO = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cO {
		goto y
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cP
	if cP != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
y:
	if E == 0 {
		q = C
		r = D
		T = e
		U = F
		s = G
		goto g
	}
	ak = C
	al = D
	am = E
	an = e
	ao = F
	ap = G
	goto G
ag:
	a2 = m.G1
	do = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[122])))
	aw = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[123])))
	dp = *(*int32)(unsafe.Add(a, uint32(aw)+12))
	N = m.Env.X_PyDict_GetItem_KnownHash(m, do, aw, dp)
	a = m.M
	if N == 0 {
		goto aL
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < a3 {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = a3 + 1
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = N
	O = N
aN:
	k = Fn11128(m, u, O)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = k
	if k == 0 {
		goto N
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < a6 {
		goto O
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = a7
	if a7 != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
O:
	a8 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < a8 {
		goto P
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = a9
	if a9 != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
P:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	dt = m.G9
	if k == dt {
		goto Q
	}
	du = m.G10
	if k == du {
		goto Q
	}
	dv = m.G5
	if k != dv {
		goto aO
	}
Q:
	dw = m.G9
	bg = base.B2i32(k == dw)
	goto H
aO:
	bc = 0
	bd = m.Env.PyObject_IsTrue(m, k)
	a = m.M
	if bc <= bd {
		bg = bd
		goto H
	}
	be = bc
	bf = 569
	goto ah
R:
	ay = 0
	ak = ay
	al = ay
	am = u
	an = ba
	ao = bb
	ap = ay
	goto G
N:
	ba = 0
	bb = 569
	goto R
aL:
	a4 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a4 == 0 {
		goto S
	}
	dq = m.G18
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	ds = m.Env.PyErr_GivenExceptionMatches(m, a4, dr)
	a = m.M
	if ds != 0 {
		goto aP
	}
	a5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = a5
	ba = a5
	bb = 569
	goto R
S:
	ax = Fn10904(m, aw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ax
	if ax == 0 {
		goto N
	}
	O = ax
	goto aN
aP:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto S
am:
	bm = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[125])))
	bn = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < bn {
		e = aB
		goto J
	}
	bo = bm + 934196
	bp = bn
	bq = aB
	goto an
aq:
	bs = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bs {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = bs + 1
aQ:
	aE = *(*int32)(unsafe.Add(a, uint32(v)+4))
	bt = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < bt {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = bt + 1
aR:
	dA = m.Env.PyException_GetTraceback(m, v)
	a = m.M
	aa = v
	d = aE
	f = dA
	goto ar
as:
	dE = m.Env.PyObject_GetAttr(m, c, bu)
	a = m.M
	g = dE
	goto at
d:
	aU = 0
	C = aU
	D = aU
	E = aU
	F = K
	G = L
	goto e
T:
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	i = e
	j = cI
	goto a
av:
	aG = bx + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aG
	if aG == 0 {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	bz = aG
aT:
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bA
	if bA != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto q
aS:
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	by = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < by {
		goto q
	}
	bz = by
	goto aT
aw:
	dK = m.Env.PyObject_GetAttr(m, c, bB)
	a = m.M
	l = dK
	goto ax
aB:
	bL = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bL {
		goto U
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bM
	if bM != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
U:
	bN = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bN {
		goto V
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bO
	if bO != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
V:
	o = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = o
	if o == 0 {
		ae = ab
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = ab
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = aF
	bP = *(*int32)(unsafe.Add(a, uint32(H)+92))
	ac = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = aa
	ad = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ad
	if ac == ad {
		goto z
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < bQ {
		goto z
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = bR
	if bR != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
z:
	if d == 0 {
		goto A
	}
	bS = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bS {
		goto A
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bT
	if bT != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
A:
	if f == 0 {
		i = e
		j = o
		goto a
	}
	bU = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bU {
		i = e
		j = o
		goto a
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bV
	if bV == 0 {
		cI = o
		goto T
	}
	i = e
	j = o
	goto a
ay:
	bF = m.Env.PyErr_Occurred(m)
	a = m.M
	if bF == 0 {
		goto W
	}
	dN = m.G18
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	dP = m.Env.PyErr_GivenExceptionMatches(m, bF, dO)
	a = m.M
	if dP != 0 {
		goto aU
	}
	bG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bG
	Q = bG
	goto r
W:
	aI = Fn10904(m, aH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aI
	if aI != 0 {
		I = aI
		goto aA
	}
	Q = 0
	goto r
aU:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto W
aD:
	dT = *(*int32)(unsafe.Add(a, uint32(x)+4))
	dU = *(*int32)(unsafe.Add(a, uint32(dT)+84))
	if -1 < dU {
		goto h
	}
	if -1 < b5 {
		goto h
	}
	dV = *(*int32)(unsafe.Add(a, uint32(x)+84))
	if dV&1073741824 == 0 {
		goto h
	}
	dW = int32(*(*uint8)(unsafe.Add(a, uint32(p)+87)))
	if dW&64 == 0 {
		goto h
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(x)+172))
	if aJ == 0 {
		goto aV
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(aJ)+8))
	if b6 < 1 {
		K = ah
		L = w
		goto d
	}
	aK = aJ + 16
	b7 = b6
aW:
	dX = *(*int32)(unsafe.Add(a, uint32(aK)))
	if dX == p {
		goto u
	}
	b8 = b7 + -1
	if b8 == 0 {
		K = ah
		L = w
		goto d
	}
	aK = aK + 4
	b7 = b8
	goto aW
h:
	dZ = m.Env.PyErr_GivenExceptionMatches(m, x, p)
	a = m.M
	aM = dZ
	goto M
aV:
	aL = x
aX:
	if aL == 0 {
		goto aY
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(aL)+128))
	if b9 != p {
		aL = b9
		goto aX
	}
	goto u
aY:
	dY = m.G21
	aM = base.B2i32(p == dY)
	goto M
aE:
	d2 = m.Env.PyObject_GetAttr(m, c, ca)
	a = m.M
	h = d2
	goto aF
aI:
	d8 = m.Env.PyObject_GetAttr(m, c, ci)
	a = m.M
	n = d8
	goto aJ
aK:
	cl = m.G1
	d9 = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[122])))
	aP = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[123])))
	ea = *(*int32)(unsafe.Add(a, uint32(aP)+12))
	S = m.Env.X_PyDict_GetItem_KnownHash(m, d9, aP, ea)
	a = m.M
	if S == 0 {
		goto aZ
	}
	cm = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cm {
		A = S
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = cm + 1
	A = S
X:
	aQ = Fn11127(m, n, A, 0)
	a = m.M
	if aQ != 0 {
		goto a0
	}
	C = 0
	D = n
	E = z
	F = y
	G = A
	goto e
aZ:
	cn = m.Env.PyErr_Occurred(m)
	a = m.M
	if cn == 0 {
		goto Y
	}
	eb = m.G18
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	ed = m.Env.PyErr_GivenExceptionMatches(m, cn, ec)
	a = m.M
	if ed != 0 {
		goto a1
	}
	C = 0
	D = n
	E = z
	F = y
	G = R
	goto e
Y:
	co = Fn10904(m, aP)
	a = m.M
	if co != 0 {
		A = co
		goto X
	}
	C = 0
	D = n
	E = z
	F = y
	G = R
	goto e
a1:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto Y
a0:
	cp = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cp {
		goto Z
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cq
	if cq != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
Z:
	cr = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cr {
		goto aa
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = cs
	if cs != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
aa:
	B = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if B == 0 {
		ct = 0
		C = aQ
		D = ct
		E = z
		F = y
		G = ct
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(B)+20)) = aQ
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = z
	aR = *(*int32)(unsafe.Add(a, uint32(b)+76))
	cu = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < cu {
		goto ab
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = cv
	if cv != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	aS = *(*int32)(unsafe.Add(a, uint32(b)+72))
	cw = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < cw {
		goto ac
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = cx
	if cx != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	aT = *(*int32)(unsafe.Add(a, uint32(b)+68))
	cy = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < cy {
		goto ad
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = cz
	if cz != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
ad:
	cA = *(*int32)(unsafe.Add(a, uint32(H)+92))
	ai = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = aa
	cB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cB
	if ai == cB {
		goto B
	}
	cC = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < cC {
		goto B
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = cD
	if cD != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
B:
	if d == 0 {
		goto C
	}
	cE = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cE {
		goto C
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cF
	if cF != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
C:
	if f == 0 {
		i = e
		j = B
		goto a
	}
	cG = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cG {
		i = e
		j = B
		goto a
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cH
	if cH != 0 {
		i = e
		j = B
		goto a
	}
	cI = B
	goto T
}
func Fn11176(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aT, cX, c, cY, aH, aI, aU, cZ, c0, y, as, c1, c2, c3, at, aV int32
	var d, c4, aW, c5, aX, c6, au, c7, c8, c9, aY, aZ, da, i, a0, db int32
	var a1, dc, a2, dd, de, z, aJ, a3, a4, df, a5, av, dg, dh, di, a6 int32
	var e, a7, a8, dj, a9, dk, ba, dl, dm, j, aK, aw, bb, dn, bc, do int32
	var bd, dp, dq, A, be, bf, dr, ax, ds, dt, du, bg, o, bh, bi, bj int32
	var dv, dw, bk, dx, dy, aL, bl, bm, bn, bo, aM, bp, bq, br, bs, b int32
	var bt, dz, dA, bu, dB, bv, dC, dD, f, dE, dF, dG, dH, bw, bx, by int32
	var bz, bA, dI, bB, dJ, bC, dK, dL, p, dM, bD, bE, ay, dN, dO, dP int32
	var bF, D, bG, bH, dQ, dR, k, bI, bJ, bK, az, bL, dS, dT, bM, aA int32
	var dU, aB, bN, dV, dW, bO, bP, dX, bQ, dY, bR, dZ, d0, q, bS, d1 int32
	var aN, d2, K, bT, bU, d3, d4, d5, bV, B, bW, bX, bY, bZ, b0, b1 int32
	var b2, d6, aO, d7, L, b3, b4, d8, d9, ea, b5, l, eb, b6, ec, b7 int32
	var ed, ee, g, b8, b9, ca, cb, ef, cc, eg, cd, eh, ei, C, ej, ce int32
	var ek, cf, el, em, E, en, eo, aP, aQ, cg, ch, ci, cj, ck, F, N int32
	var cl, r, cm, cn, co, cp, cq, cr, cs, ct, ep, aR, eq, cu, er, es int32
	var et, eu, h, cv, cw, cx, aC, cy, ev, ew, cz, cA, cB, aD, ex, aE int32
	var cC, ey, ez, eA, eB, cD, n, cE, cF, cG, cH, cI, O, P, Q, R int32
	var S, T, U, V, W, X, Y, cJ, cK, Z, aa, ab, ac, ad, s, t int32
	var u, v, w, cL, cM, ae, af, ag, ah, G, H, I, J, cN, cO, ai int32
	var aj, ak, al, am, an, cP, cQ, ao, aF, cR, aS, ap, aq, cS, cT, x int32
	var aG, cU, cV, cW, ar int32
	var eC int64
	_, _ = c3, c9
	aT = 0
	cX = m.G0
	c = cX - 96
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = aT
	cY = m.G1
	eC = *(*int64)(unsafe.Add(a, uint32(cY)+uint32(_consts[117])))
	*(*int64)(unsafe.Add(a, uint32(c)+80)) = eC
	if l3 == aT {
		goto o
	}
	aH = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aH < 0 {
		goto b
	}
	if aH == 0 {
		goto o
	}
	switch l2 {
	case 0:
		goto p
	case 1:
		goto ab
	default:
	}
ac:
	*(*int32)(unsafe.Add(a, uint32(c+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
	au = m.G1
	*(*int32)(unsafe.Add(a, uint32(c))) = au + 84038
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = au + 2893
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = au + 100125
	c7 = m.G15
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	c9 = m.Env.PyErr_Format(m, c8, au+99579, c)
	a = m.M
b:
	cW = m.G1
	Fn10885(m, cW+83783, 1041, cW+2805)
	a = m.M
	ar = 0
e:
	m.G0 = c + 96
	return ar
q:
	if i != 0 {
		goto ad
	}
	a0 = m.G1
	Fn10885(m, a0+83783, 1042, a0+2805)
	a = m.M
	x = 0
f:
	aG = *(*int32)(unsafe.Add(a, uint32(c)+64))
	if aG == 0 {
		ar = x
		goto e
	}
	cU = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < cU {
		ar = x
		goto e
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = cV
	if cV != 0 {
		ar = x
		goto e
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
	ar = x
	goto e
ae:
	da = m.Env.PyObject_GetAttr(m, d, aW)
	a = m.M
	i = da
	goto q
af:
	if y == 0 {
		goto b
	}
	aY = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aY {
		goto b
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aZ
	if aZ != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	goto b
h:
	c4 = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[126])))
	c5 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aX = *(*int32)(unsafe.Add(a, uint32(c5)+72))
	if aX == 0 {
		goto ae
	}
	c6 = m.T0[aX].(func(*base.Module, int32, int32) int32)(m, d, aW)
	a = m.M
	i = c6
	goto q
o:
	if l2 != 1 {
		goto ac
	}
	at = *(*int32)(unsafe.Add(a, uint32(l1)))
	aV = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < aV {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = aV + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = at
	d = at
	goto h
p:
	cZ = m.G1
	c0 = Fn11038(m, l3, l1+l2<<2, c+80, c+64, l2, aH, cZ+84038)
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(c)+64))
	if c0 < 0 {
		goto af
	}
	if l2 != 0 {
		d = y
		goto h
	}
	if y != 0 {
		d = y
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 1
	as = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = as + 84038
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = as + 2893
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = as + 100125
	c1 = m.G15
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	c3 = m.Env.PyErr_Format(m, c2, as+99579, c+32)
	a = m.M
	goto b
ab:
	aI = *(*int32)(unsafe.Add(a, uint32(l1)))
	aU = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < aU {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = aU + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = aI
	goto p
ad:
	db = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[127])))
	dc = *(*int32)(unsafe.Add(a, uint32(i)+4))
	a2 = *(*int32)(unsafe.Add(a, uint32(dc)+72))
	if a2 == 0 {
		goto ai
	}
	dd = m.T0[a2].(func(*base.Module, int32, int32) int32)(m, i, a1)
	a = m.M
	z = dd
aj:
	if z != 0 {
		goto ak
	}
	aJ = 0
	O = aJ
	P = i
	Q = aJ
	R = aJ
	S = 1042
g:
	T = O
	U = P
	V = Q
	W = 0
	X = R
	Y = S
r:
	cJ = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < cJ {
		Z = T
		aa = V
		ab = W
		ac = X
		ad = Y
		goto i
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = cK
	if cK != 0 {
		Z = T
		aa = V
		ab = W
		ac = X
		ad = Y
		goto i
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	Z = T
	aa = V
	ab = W
	ac = X
	ad = Y
i:
	if aa == 0 {
		ae = Z
		af = ab
		ag = ac
		ah = ad
		goto j
	}
	s = Z
	t = aa
	u = ab
	v = ac
	w = ad
d:
	cL = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cL {
		ae = s
		af = u
		ag = v
		ah = w
		goto j
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cM
	if cM != 0 {
		ae = s
		af = u
		ag = v
		ah = w
		goto j
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	ae = s
	af = u
	ag = v
	ah = w
j:
	if ae == 0 {
		ai = af
		aj = ag
		ak = ah
		goto k
	}
	G = ae
	H = af
	I = ag
	J = ah
l:
	cN = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < cN {
		ai = H
		aj = I
		ak = J
		goto k
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = cO
	if cO != 0 {
		ai = H
		aj = I
		ak = J
		goto k
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	ai = H
	aj = I
	ak = J
k:
	if aj == 0 {
		ao = ai
		aF = ak
		goto m
	}
	al = ai
	am = aj
	an = ak
s:
	cP = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < cP {
		ao = al
		aF = an
		goto m
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = cQ
	if cQ != 0 {
		ao = al
		aF = an
		goto m
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
	ao = al
	aF = an
m:
	cR = m.G1
	Fn10885(m, cR+83783, aF, cR+2805)
	a = m.M
	aS = 0
	if ao == aS {
		x = aS
		goto f
	}
	ap = aS
	aq = ao
t:
	cS = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < cS {
		x = ap
		goto f
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = cT
	if cT != 0 {
		x = ap
		goto f
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
	x = ap
	goto f
ai:
	de = m.Env.PyObject_GetAttr(m, i, a1)
	a = m.M
	z = de
	goto aj
ak:
	a3 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < a3 {
		goto u
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = a4
	if a4 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
u:
	df = m.G1
	a5 = 0
	av = m.Env.PyObject_Str(m, z)
	a = m.M
	if av == a5 {
		goto v
	}
	dg = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[128])))
	dh = *(*int32)(unsafe.Add(a, uint32(av)+4))
	di = m.G14
	if dh == di {
		e = av
		goto al
	}
	a6 = Fn11120(m, av, dg)
	a = m.M
	if a6 == 0 {
		goto v
	}
	e = a6
al:
	a7 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < a7 {
		goto w
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = a8
	if a8 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
w:
	dj = m.G1
	a9 = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[126])))
	dk = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ba = *(*int32)(unsafe.Add(a, uint32(dk)+72))
	if ba == 0 {
		goto am
	}
	dl = m.T0[ba].(func(*base.Module, int32, int32) int32)(m, d, a9)
	a = m.M
	j = dl
an:
	aK = 1043
	aw = 0
	if j != 0 {
		goto ao
	}
	bb = 0
	O = bb
	P = e
	Q = bb
	R = aw
	S = aK
	goto g
v:
	cI = 0
	s = a5
	t = z
	u = cI
	v = cI
	w = 1042
	goto d
am:
	dm = m.Env.PyObject_GetAttr(m, d, a9)
	a = m.M
	j = dm
	goto an
ao:
	dn = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[129])))
	do = *(*int32)(unsafe.Add(a, uint32(j)+4))
	bd = *(*int32)(unsafe.Add(a, uint32(do)+72))
	if bd == 0 {
		goto ap
	}
	dp = m.T0[bd].(func(*base.Module, int32, int32) int32)(m, j, bc)
	a = m.M
	A = dp
aq:
	if A != 0 {
		goto ar
	}
	O = 0
	P = e
	Q = j
	R = aw
	S = aK
	goto g
ap:
	dq = m.Env.PyObject_GetAttr(m, j, bc)
	a = m.M
	A = dq
	goto aq
ar:
	be = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < be {
		goto x
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bf
	if bf != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
x:
	dr = m.G1
	ax = m.Env.PyObject_Str(m, A)
	a = m.M
	if ax == 0 {
		goto y
	}
	ds = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[128])))
	dt = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	du = m.G14
	if dt == du {
		o = ax
		goto as
	}
	bg = Fn11120(m, ax, ds)
	a = m.M
	if bg == 0 {
		goto y
	}
	o = bg
as:
	bh = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bh {
		goto z
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bi
	if bi != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
z:
	bj = m.G1
	dv = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[130])))
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = dv
	dw = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = dw
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = e
	bk = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = o
	dx = *(*int32)(unsafe.Add(a, uint32(e)+8))
	dy = *(*int32)(unsafe.Add(a, uint32(o)+8))
	aL = 2
	bl = *(*int32)(unsafe.Add(a, uint32(o)+16))
	bm = 25
	bn = 31
	bo = 7
	aM = Fn11121(m, c+80, 4, dx+dy+aL, bl<<(uint(bm)%32)>>(uint(bn)%32)+int32(uint32(bl)>>(uint(aL)%32))&bo|(bk<<(uint(bm)%32)>>(uint(bn)%32)+int32(uint32(bk)>>(uint(aL)%32))&bo))
	a = m.M
	if aM != 0 {
		goto at
	}
	O = 0
	P = e
	Q = o
	R = aw
	S = 1042
	goto g
y:
	O = A
	P = e
	Q = 0
	R = aw
	S = aK
	goto g
at:
	bp = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bp {
		goto A
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bq
	if bq != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
A:
	br = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < br {
		goto B
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bs
	if bs != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
B:
	b = m.Env.PyList_New(m, int32(1))
	a = m.M
	if b == 0 {
		bt = 0
		G = aM
		H = bt
		I = bt
		J = 1042
		goto l
	}
	dz = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(dz))) = aM
	dA = m.G1
	bu = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[132])))
	dB = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bv = *(*int32)(unsafe.Add(a, uint32(dB)+72))
	if bv == 0 {
		goto au
	}
	dC = m.T0[bv].(func(*base.Module, int32, int32) int32)(m, d, bu)
	a = m.M
	f = dC
av:
	if f != 0 {
		goto aw
	}
	n = 1044
a:
	cE = m.G1
	Fn10885(m, cE+83783, n, cE+2805)
	a = m.M
	ap = 0
	aq = b
	goto t
au:
	dD = m.Env.PyObject_GetAttr(m, d, bu)
	a = m.M
	f = dD
	goto av
C:
	cH = 0
	s = cH
	t = cF
	u = b
	v = cH
	w = cG
	goto d
D:
	cF = q
	cG = 1046
	goto C
aw:
	dE = m.G9
	if f == dE {
		goto E
	}
	dF = m.G10
	if f == dF {
		goto E
	}
	dG = m.G5
	if f != dG {
		goto ax
	}
E:
	dH = m.G9
	by = base.B2i32(f == dH)
ay:
	bz = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bz {
		goto F
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bA
	if bA != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
F:
	if by != 0 {
		goto az
	}
	dI = m.G1
	bB = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[133])))
	dJ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bC = *(*int32)(unsafe.Add(a, uint32(dJ)+72))
	if bC == 0 {
		goto aA
	}
	dK = m.T0[bC].(func(*base.Module, int32, int32) int32)(m, d, bB)
	a = m.M
	p = dK
aB:
	if p != 0 {
		goto aC
	}
	n = 1045
	goto a
ax:
	bw = 0
	bx = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if bw <= bx {
		by = bx
		goto ay
	}
	Z = 0
	aa = f
	ab = b
	ac = bw
	ad = 1044
	goto i
c:
	cB = *(*int32)(unsafe.Add(a, uint32(b)+16))
	aD = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ex = m.G1
	aE = *(*int32)(unsafe.Add(a, uint32(ex)+uint32(_consts[134])))
	if cB <= aD {
		goto G
	}
	if aD <= cB>>1 {
		goto G
	}
	cC = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < cC {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = cC + 1
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aD + 1
	ey = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(ey+aD<<2))) = aE
aE:
	eA = m.G1
	eB = *(*int32)(unsafe.Add(a, uint32(eA)+uint32(_consts[135])))
	cD = m.Env.PyUnicode_Join(m, eB, b)
	a = m.M
	if cD != 0 {
		ap = cD
		aq = b
		goto t
	}
	n = 1053
	goto a
H:
	bO = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bO {
		goto I
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bP
	if bP != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
I:
	dX = m.G1
	bQ = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[136])))
	dY = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bR = *(*int32)(unsafe.Add(a, uint32(dY)+72))
	if bR == 0 {
		goto aF
	}
	dZ = m.T0[bR].(func(*base.Module, int32, int32) int32)(m, d, bQ)
	a = m.M
	q = dZ
aG:
	if q != 0 {
		goto aH
	}
	n = 1046
	goto a
az:
	bM = *(*int32)(unsafe.Add(a, uint32(b)+16))
	aA = *(*int32)(unsafe.Add(a, uint32(b)+8))
	dU = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[137])))
	if bM <= aA {
		goto J
	}
	if aA <= bM>>1 {
		goto J
	}
	bN = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < bN {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = bN + 1
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aA + 1
	dV = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(dV+aA<<2))) = aB
	goto c
aA:
	dL = m.Env.PyObject_GetAttr(m, d, bB)
	a = m.M
	p = dL
	goto aB
aC:
	dM = m.G1
	bD = 1045
	bE = 0
	ay = m.Env.PyObject_Repr(m, p)
	a = m.M
	if ay == 0 {
		s = 0
		t = p
		u = b
		v = bE
		w = bD
		goto d
	}
	dN = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[128])))
	dO = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	dP = m.G14
	if dO == dP {
		D = ay
		goto K
	}
	bF = Fn11120(m, ay, dN)
	a = m.M
	if bF != 0 {
		D = bF
		goto K
	}
	s = 0
	t = p
	u = b
	v = bE
	w = bD
	goto d
K:
	bG = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bG {
		goto L
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bH
	if bH != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
L:
	dQ = m.G1
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[138])))
	k = m.Env.PyUnicode_Concat(m, dR, D)
	a = m.M
	if k == 0 {
		G = D
		H = b
		I = 0
		J = 1045
		goto l
	}
	bI = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bI {
		goto M
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bJ
	if bJ != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
M:
	bK = *(*int32)(unsafe.Add(a, uint32(b)+16))
	az = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if bK <= az {
		goto N
	}
	if az <= bK>>1 {
		goto N
	}
	bL = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bL {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = bL + 1
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = az + 1
	dS = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(dS+az<<2))) = k
	goto H
N:
	dT = m.Env.PyList_Append(m, b, k)
	a = m.M
	if dT != -1 {
		goto H
	}
	cF = k
	cG = 1045
	goto C
J:
	dW = m.Env.PyList_Append(m, b, aB)
	a = m.M
	if dW != -1 {
		goto c
	}
	n = 1051
	goto a
aF:
	d0 = m.Env.PyObject_GetAttr(m, d, bQ)
	a = m.M
	q = d0
	goto aG
aH:
	bS = m.G1
	d1 = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[122])))
	aN = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[139])))
	d2 = *(*int32)(unsafe.Add(a, uint32(aN)+12))
	K = m.Env.X_PyDict_GetItem_KnownHash(m, d1, aN, d2)
	a = m.M
	if K == 0 {
		goto aK
	}
	bT = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bT {
		B = K
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = bT + 1
	B = K
O:
	bW = 0
	bX = Fn11093(m, q, B)
	a = m.M
	if bW <= bX {
		goto aL
	}
	s = B
	t = q
	u = b
	v = bW
	w = 1046
	goto d
aK:
	bU = m.Env.PyErr_Occurred(m)
	a = m.M
	if bU == 0 {
		goto aM
	}
	d3 = m.G18
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	d5 = m.Env.PyErr_GivenExceptionMatches(m, bU, d4)
	a = m.M
	if d5 == 0 {
		goto D
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aM:
	bV = Fn10904(m, aN)
	a = m.M
	if bV == 0 {
		goto D
	}
	B = bV
	goto O
aL:
	bY = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bY {
		goto P
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bZ
	if bZ != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
P:
	b0 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < b0 {
		goto Q
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = b1
	if b1 != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
Q:
	if bX == 0 {
		goto c
	}
	b2 = m.G1
	d6 = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[122])))
	aO = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[140])))
	d7 = *(*int32)(unsafe.Add(a, uint32(aO)+12))
	L = m.Env.X_PyDict_GetItem_KnownHash(m, d6, aO, d7)
	a = m.M
	if L == 0 {
		goto aN
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < b3 {
		l = L
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = b3 + 1
	l = L
R:
	eb = m.G1
	b6 = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[141])))
	ec = *(*int32)(unsafe.Add(a, uint32(l)+4))
	b7 = *(*int32)(unsafe.Add(a, uint32(ec)+72))
	if b7 == 0 {
		goto aO
	}
	ed = m.T0[b7].(func(*base.Module, int32, int32) int32)(m, l, b6)
	a = m.M
	g = ed
aP:
	b8 = 0
	if g != 0 {
		goto aQ
	}
	b9 = 0
	T = b8
	U = l
	V = b9
	W = b
	X = b9
	Y = 1048
	goto r
aN:
	b4 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b4 == 0 {
		goto S
	}
	d8 = m.G18
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	ea = m.Env.PyErr_GivenExceptionMatches(m, b4, d9)
	a = m.M
	if ea != 0 {
		goto aR
	}
	n = 1048
	goto a
S:
	b5 = Fn10904(m, aO)
	a = m.M
	if b5 != 0 {
		l = b5
		goto R
	}
	n = 1048
	goto a
aR:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto S
aO:
	ee = m.Env.PyObject_GetAttr(m, l, b6)
	a = m.M
	g = ee
	goto aP
aQ:
	ca = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ca {
		goto T
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cb
	if cb != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
T:
	ef = m.G1
	cc = *(*int32)(unsafe.Add(a, uint32(ef)+uint32(_consts[136])))
	eg = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cd = *(*int32)(unsafe.Add(a, uint32(eg)+72))
	if cd == 0 {
		goto aS
	}
	eh = m.T0[cd].(func(*base.Module, int32, int32) int32)(m, d, cc)
	a = m.M
	C = eh
aT:
	if C != 0 {
		goto aU
	}
	al = b
	am = g
	an = 1048
	goto s
aS:
	ei = m.Env.PyObject_GetAttr(m, d, cc)
	a = m.M
	C = ei
	goto aT
aU:
	ej = m.G1
	ce = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[136])))
	ek = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cf = *(*int32)(unsafe.Add(a, uint32(ek)+72))
	if cf == 0 {
		goto aV
	}
	el = m.T0[cf].(func(*base.Module, int32, int32) int32)(m, d, ce)
	a = m.M
	E = el
aW:
	if E != 0 {
		goto aX
	}
	T = b8
	U = C
	V = 0
	W = b
	X = g
	Y = 1049
	goto r
aV:
	em = m.Env.PyObject_GetAttr(m, d, ce)
	a = m.M
	E = em
	goto aW
aX:
	en = *(*int32)(unsafe.Add(a, uint32(g)+4))
	eo = m.G23
	if en == eo {
		goto aY
	}
	ck = c + 72
	F = 0
	N = g
	cl = -2147483646
aZ:
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = E
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = C
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = F
	r = Fn10894(m, N, ck, cl)
	a = m.M
	if F == 0 {
		goto n
	}
	cm = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < cm {
		goto n
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = cn
	if cn != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
n:
	co = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < co {
		goto U
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = cp
	if cp != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
U:
	cq = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < cq {
		goto V
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = cr
	if cr != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
V:
	cs = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < cs {
		goto W
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = ct
	if ct != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
W:
	if r != 0 {
		goto a0
	}
	n = 1048
	goto a
aY:
	aP = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aQ = *(*int32)(unsafe.Add(a, uint32(g)+12))
	cg = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < cg {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = cg + 1
a1:
	ch = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < ch {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = ch + 1
a2:
	ci = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ci {
		goto X
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cj
	if cj != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
X:
	ck = c + 68
	F = aQ
	N = aP
	cl = 3
	goto aZ
a0:
	ep = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[142])))
	eq = m.G5
	if aR == eq {
		goto a3
	}
	cu = *(*int32)(unsafe.Add(a, uint32(r)+4))
	er = *(*int32)(unsafe.Add(a, uint32(cu)+84))
	es = m.G14
	if cu == es {
		goto Y
	}
	if er&268435456 == 0 {
		goto Y
	}
a3:
	et = m.Env.PyNumber_Remainder(m, aR, r)
	a = m.M
	h = et
a4:
	if h != 0 {
		goto a5
	}
	G = r
	H = b
	I = 0
	J = 1047
	goto l
Y:
	eu = m.Env.PyUnicode_Format(m, aR, r)
	a = m.M
	h = eu
	goto a4
a5:
	cv = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cv {
		goto Z
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cw
	if cw != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
Z:
	cx = *(*int32)(unsafe.Add(a, uint32(b)+16))
	aC = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if cx <= aC {
		goto aa
	}
	if aC <= cx>>1 {
		goto aa
	}
	cy = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cy {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = cy + 1
a6:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aC + 1
	ev = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(ev+aC<<2))) = h
a7:
	cz = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cz {
		goto c
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cA
	if cA != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto c
aa:
	ew = m.Env.PyList_Append(m, b, h)
	a = m.M
	if ew != -1 {
		goto a7
	}
	al = b
	am = h
	an = 1047
	goto s
G:
	ez = m.Env.PyList_Append(m, b, aE)
	a = m.M
	if ez != -1 {
		goto aE
	}
	n = 1052
	goto a
}
func Fn11178(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cV, c, aH, cW, ay, az, aI, aA, aJ, cX, cY, aK, cZ, ag, aL, aB int32
	var c0, ah, c1, c2, c3, ai, aM, aN, aj, aO, aC, aD, aP, c4, ak, aQ int32
	var V, c5, aR, b, c6, aS, c7, Q, c8, aT, aU, aV, c9, da, db, al int32
	var aW, aX, aY, dc, H, aZ, a0, a1, a2, e, dd, a3, de, a4, df, dg int32
	var g, a5, a6, dh, di, dj, a7, a8, dk, a9, ba, dl, dm, dn, bb, do int32
	var bc, bd, dp, dq, dr, ds, h, be, bf, bg, bh, bi, bj, bk, bl, bm int32
	var dt, du, bn, d, bo, bp, bq, br, I, dv, bs, dw, bt, dx, dy, J int32
	var bu, bv, bw, bx, by, bz, dz, am, dA, bA, dB, dC, k, dD, bB, dE int32
	var bC, dF, dG, u, an, ao, bD, aE, dH, bE, W, dI, R, bF, bG, bH int32
	var bI, bJ, bK, bL, K, bM, bN, dJ, bO, dK, bP, dL, dM, bQ, bR, bS int32
	var bT, bU, bV, bW, dN, bX, dO, dP, bY, dQ, bZ, dR, dS, v, b0, b1 int32
	var b2, S, L, b3, b4, b5, b6, b7, dT, b8, dU, b9, dV, dW, ca, cb int32
	var cc, cd, j, dX, ce, dY, cf, dZ, d0, i, d1, cg, d2, ch, d3, d4 int32
	var l, ci, d5, cj, d6, ck, d7, d8, f, ap, X, cl, d9, ea, T, aF int32
	var cm, cn, co, eb, ec, ed, ee, ef, eg, eh, ei, ej, ek, el, em, en int32
	var cp, cq, eo, U, w, cr, cs, ct, aG, ep, eq, Y, er, cu, cv, cw int32
	var cx, cy, cz, cA, cB, cC, es, et, eu, ev, ew, aq, ar, as, at, cD int32
	var x, y, z, A, B, C, cE, cF, n, o, p, q, r, cG, cH, Z int32
	var aa, ab, ac, D, E, F, G, cI, cJ, N, O, P, cK, cL, s, t int32
	var au, av, cM, ad, ae, cN, cO, aw, cP, cQ, ax, cR, cS, af int32
	var ex, ey, ez, cT, cU int64
	var eA float64
	_, _, _, _, _ = c3, c8, db, en, ew
	cV = m.G0
	c = cV - 112
	m.G0 = c
	*(*int64)(unsafe.Add(a, uint32(c)+104)) = 0
	aH = m.G1
	cW = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[143])))
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = cW
	ex = *(*int64)(unsafe.Add(a, uint32(aH)+uint32(_consts[144])))
	*(*int64)(unsafe.Add(a, uint32(c)+88)) = ex
	if l3 == 0 {
		goto u
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ay < 0 {
		goto k
	}
	if ay == 0 {
		goto u
	}
	switch l2 {
	case 0:
		goto v
	case 1:
		goto w
	case 2:
		goto W
	default:
	}
X:
	*(*int32)(unsafe.Add(a, uint32(c+16))) = l2
	Q = m.G1
	*(*int32)(unsafe.Add(a, uint32(c))) = Q + 42540
	c8 = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto Y
	}
	aT = Q + 4790
Z:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aT
	if l2 < 1 {
		goto aa
	}
	aU = 2
ab:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aU
	if l2 < 1 {
		goto ac
	}
	aV = Q + 20997
ad:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aV
	c9 = m.G15
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	db = m.Env.PyErr_Format(m, da, Q+99579, c)
	a = m.M
g:
	al = *(*int32)(unsafe.Add(a, uint32(c)+108))
	if al == 0 {
		goto l
	}
	aW = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < aW {
		goto l
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = aX
	if aX != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
l:
	aY = m.G1
	Fn10885(m, aY+42521, 1071, aY+2805)
	a = m.M
	af = 0
h:
	m.G0 = c + 112
	return af
x:
	if H != 0 {
		goto ae
	}
	au = 0
	av = 1073
m:
	cM = m.G1
	Fn10885(m, cM+42521, av, cM+2805)
	a = m.M
	ad = au
	ae = 0
af:
	if ad == 0 {
		goto n
	}
	cN = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cN {
		goto n
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = cO
	if cO != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
n:
	aw = *(*int32)(unsafe.Add(a, uint32(c)+104))
	if aw == 0 {
		goto o
	}
	cP = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < cP {
		goto o
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = cQ
	if cQ != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
o:
	ax = *(*int32)(unsafe.Add(a, uint32(c)+108))
	if ax == 0 {
		af = ae
		goto h
	}
	cR = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < cR {
		af = ae
		goto h
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = cS
	if cS != 0 {
		af = ae
		goto h
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
	af = ae
	goto h
ag:
	dc = m.Env.PyObject_GetAttr(m, b, aR)
	a = m.M
	H = dc
	goto x
i:
	c5 = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[146])))
	b = *(*int32)(unsafe.Add(a, uint32(c)+104))
	c6 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aS = *(*int32)(unsafe.Add(a, uint32(c6)+72))
	if aS == 0 {
		goto ag
	}
	c7 = m.T0[aS].(func(*base.Module, int32, int32) int32)(m, b, aR)
	a = m.M
	H = c7
	goto x
u:
	switch l2 + -1 {
	case 0:
		aC = 0
		goto y
	case 1:
		goto ah
	default:
		goto X
	}
k:
	ai = *(*int32)(unsafe.Add(a, uint32(c)+104))
	if ai == 0 {
		goto g
	}
	aM = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < aM {
		goto g
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = aN
	if aN != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
	goto g
v:
	cX = m.G1
	cY = Fn11038(m, l3, l1+l2<<2, c+88, c+104, l2, ay, cX+42540)
	a = m.M
	if cY < 0 {
		goto k
	}
	aK = *(*int32)(unsafe.Add(a, uint32(c)+108))
	if aK != 0 {
		aB = aK
		goto ai
	}
	cZ = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[145])))
	aL = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < aL {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = aL + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = ag
	aB = ag
ai:
	if l2 != 0 {
		V = aB
		goto i
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(c)+104))
	if c0 != 0 {
		V = aB
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(c+80))) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = 1
	ah = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = ah + 42540
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = ah + 5543
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = ah + 100125
	c1 = m.G15
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	c3 = m.Env.PyErr_Format(m, c2, ah+99579, c+64)
	a = m.M
	goto k
w:
	aA = *(*int32)(unsafe.Add(a, uint32(l1)))
	aJ = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < aJ {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = aJ + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = aA
	goto v
W:
	az = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < aI {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = aI + 1
al:
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = az
	goto w
y:
	aD = *(*int32)(unsafe.Add(a, uint32(l1)))
	aP = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < aP {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = aP + 1
am:
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = aD
	if aC != 0 {
		V = aC
		goto i
	}
	c4 = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[145])))
	aQ = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < aQ {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = aQ + 1
an:
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = ak
	V = ak
	goto i
ah:
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aO = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < aO {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = aO + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = aj
	aC = aj
	goto y
Y:
	aT = Q + 5543
	goto Z
aa:
	aU = 1
	goto ab
ac:
	aV = Q + 100125
	goto ad
ae:
	aZ = m.Env.PyObject_Size(m, H)
	a = m.M
	if aZ != -1 {
		goto ap
	}
	a0 = 0
	aq = H
	ar = a0
	as = a0
	at = 1073
p:
	cD = 0
	x = aq
	y = ar
	z = cD
	A = cD
	B = as
	C = at
d:
	cE = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cE {
		goto z
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cF
	if cF != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
z:
	if y == 0 {
		Z = z
		aa = A
		ab = B
		ac = C
		goto q
	}
	n = y
	o = z
	p = A
	q = B
	r = C
b:
	cG = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cG {
		Z = o
		aa = p
		ab = q
		ac = r
		goto q
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cH
	if cH != 0 {
		Z = o
		aa = p
		ab = q
		ac = r
		goto q
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	Z = o
	aa = p
	ab = q
	ac = r
q:
	if Z == 0 {
		N = aa
		O = ab
		P = ac
		goto r
	}
	D = Z
	E = aa
	F = ab
	G = ac
e:
	cI = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cI {
		N = E
		O = F
		P = G
		goto r
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = cJ
	if cJ != 0 {
		N = E
		O = F
		P = G
		goto r
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	N = E
	O = F
	P = G
r:
	if N == 0 {
		s = O
		t = P
		goto a
	}
	cK = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < cK {
		s = O
		t = P
		goto a
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = cL
	if cL != 0 {
		s = O
		t = P
		goto a
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	s = O
	t = P
a:
	au = s
	av = t
	goto m
ap:
	a1 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < a1 {
		goto A
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = a2
	if a2 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
A:
	e = m.Env.PyLong_FromSsize_t(m, aZ)
	a = m.M
	if e == 0 {
		au = 0
		av = 1073
		goto m
	}
	dd = m.G1
	a3 = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[147])))
	de = *(*int32)(unsafe.Add(a, uint32(b)+4))
	a4 = *(*int32)(unsafe.Add(a, uint32(de)+72))
	if a4 == 0 {
		goto aq
	}
	df = m.T0[a4].(func(*base.Module, int32, int32) int32)(m, b, a3)
	a = m.M
	g = df
ar:
	a5 = 1073
	a6 = 0
	if g != 0 {
		goto as
	}
	aq = e
	ar = 0
	as = a6
	at = a5
	goto p
aq:
	dg = m.Env.PyObject_GetAttr(m, b, a3)
	a = m.M
	g = dg
	goto ar
as:
	dh = m.G5
	if e == dh {
		goto at
	}
	di = *(*int32)(unsafe.Add(a, uint32(g)+4))
	dj = m.G12
	if di != dj {
		goto s
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if 15 < uint32(a7) {
		goto au
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if 15 < uint32(a8) {
		goto B
	}
	dk = *(*int32)(unsafe.Add(a, uint32(g)+12))
	a9 = dk * (1 - a8&3)
	if a9 != 0 {
		goto av
	}
	ba = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ba {
		h = e
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = ba + 1
	h = e
c:
	if h == 0 {
		aq = e
		ar = g
		as = a6
		at = a5
		goto p
	}
	be = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < be {
		goto C
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bf
	if bf != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
C:
	bg = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bg {
		goto D
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bh
	if bh != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
D:
	bi = 0
	bj = Fn11095(m, V, h)
	a = m.M
	if bi <= bj {
		goto aw
	}
	D = h
	E = 0
	F = bi
	G = 1073
	goto e
at:
	dr = m.G5
	ds = m.Env.PyNumber_Subtract(m, dr, g)
	a = m.M
	h = ds
	goto c
s:
	dq = Fn11086(m, e, g, 0)
	a = m.M
	h = dq
	goto c
B:
	do = m.G12
	bc = *(*int32)(unsafe.Add(a, uint32(do)+48))
	if bc == 0 {
		goto s
	}
	bd = *(*int32)(unsafe.Add(a, uint32(bc)+4))
	if bd == 0 {
		goto s
	}
	dp = m.T0[bd].(func(*base.Module, int32, int32) int32)(m, e, g)
	a = m.M
	h = dp
	goto c
au:
	dn = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if dn&1 == 0 {
		goto B
	}
	bb = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bb {
		h = e
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = bb + 1
	h = e
	goto c
av:
	dl = *(*int32)(unsafe.Add(a, uint32(e)+12))
	dm = m.Env.PyLong_FromSsize_t(m, dl*(1-a7&3)-a9)
	a = m.M
	h = dm
	goto c
aw:
	bk = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bk {
		goto E
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bl
	if bl != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
E:
	if bj != 0 {
		goto ax
	}
	j = 0
j:
	dX = m.G1
	ce = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[146])))
	dY = *(*int32)(unsafe.Add(a, uint32(b)+4))
	cf = *(*int32)(unsafe.Add(a, uint32(dY)+72))
	if cf == 0 {
		goto ay
	}
	dZ = m.T0[cf].(func(*base.Module, int32, int32) int32)(m, b, ce)
	a = m.M
	i = dZ
az:
	if i != 0 {
		goto aA
	}
	s = j
	t = 1082
	goto a
t:
	cr = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cr {
		goto F
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cs
	if cs != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
F:
	ct = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aG = *(*int32)(unsafe.Add(a, uint32(ct)+56))
	if aG == 0 {
		goto G
	}
	ep = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	if ep == 0 {
		goto G
	}
	eq = m.G5
	Y = m.Env.PySlice_New(m, l, w, eq)
	a = m.M
	if Y == 0 {
		x = l
		y = i
		z = ap
		A = w
		B = j
		C = X
		goto d
	}
	er = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	cu = m.T0[er].(func(*base.Module, int32, int32) int32)(m, i, Y)
	a = m.M
	cv = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cv {
		goto H
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = cw
	if cw != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
H:
	if cu == 0 {
		x = l
		y = i
		z = ap
		A = w
		B = j
		C = X
		goto d
	}
	cx = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cx {
		goto I
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cy
	if cy != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
I:
	cz = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cz {
		goto J
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cA
	if cA != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
J:
	cB = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cB {
		goto K
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cC
	if cC != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
K:
	ad = j
	ae = cu
	goto af
f:
	if U != 0 {
		w = U
		goto t
	}
	x = l
	y = i
	z = f
	A = 0
	B = j
	C = X
	goto d
aB:
	cp = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if cn != 0 {
		goto aC
	}
	cq = cp
aD:
	eo = m.Env.PyLong_FromLong(m, cq+512)
	a = m.M
	U = eo
	goto f
L:
	ej = *(*int32)(unsafe.Add(a, uint32(bD)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = ej
	ek = m.G1
	el = m.G15
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	en = m.Env.PyErr_Format(m, em, ek+58385, c+48)
	a = m.M
	n = k
	o = u
	p = ao
	q = d
	r = an
	goto b
ax:
	bm = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < bm {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = bm + 1
aE:
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = V
	dt = m.G1
	du = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = b
	bn = 0
	d = m.Env.PyObject_VectorcallMethod(m, du, c+88, int32(-2147483646), bn)
	a = m.M
	bo = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < bo {
		goto M
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = bp
	if bp != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
M:
	if d == 0 {
		au = bn
		av = 1074
		goto m
	}
	bq = 1075
	br = m.Env.PyObject_Size(m, d)
	a = m.M
	if br == -1 {
		s = d
		t = bq
		goto a
	}
	I = m.Env.PyLong_FromSsize_t(m, br)
	a = m.M
	if I == 0 {
		s = d
		t = bq
		goto a
	}
	dv = m.G1
	bs = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[147])))
	dw = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bt = *(*int32)(unsafe.Add(a, uint32(dw)+72))
	if bt == 0 {
		goto aF
	}
	dx = m.T0[bt].(func(*base.Module, int32, int32) int32)(m, b, bs)
	a = m.M
	J = dx
aG:
	bu = 0
	if J != 0 {
		goto aH
	}
	D = I
	E = bu
	F = d
	G = 1075
	goto e
aF:
	dy = m.Env.PyObject_GetAttr(m, b, bs)
	a = m.M
	J = dy
	goto aG
aH:
	bv = Fn11111(m, I, J)
	a = m.M
	if !(0 <= bv) {
		n = J
		o = I
		p = bu
		q = d
		r = 1075
		goto b
	}
	bw = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bw {
		goto N
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bx
	if bx != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
N:
	by = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < by {
		goto O
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bz
	if bz != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
O:
	dz = *(*int32)(unsafe.Add(a, uint32(b)+4))
	am = *(*int32)(unsafe.Add(a, uint32(dz)+72))
	if bv == 0 {
		goto aI
	}
	dA = m.G1
	bA = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[146])))
	if am == 0 {
		goto aJ
	}
	dB = m.T0[am].(func(*base.Module, int32, int32) int32)(m, b, bA)
	a = m.M
	k = dB
aK:
	if k != 0 {
		goto aL
	}
	s = d
	t = 1076
	goto a
aI:
	dQ = m.G1
	bZ = *(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[147])))
	if am == 0 {
		goto aM
	}
	dR = m.T0[am].(func(*base.Module, int32, int32) int32)(m, b, bZ)
	a = m.M
	v = dR
aN:
	if v != 0 {
		goto aO
	}
	s = d
	t = 1079
	goto a
aJ:
	dC = m.Env.PyObject_GetAttr(m, b, bA)
	a = m.M
	k = dC
	goto aK
aL:
	dD = m.G1
	bB = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[147])))
	dE = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bC = *(*int32)(unsafe.Add(a, uint32(dE)+72))
	if bC == 0 {
		goto aP
	}
	dF = m.T0[bC].(func(*base.Module, int32, int32) int32)(m, b, bB)
	a = m.M
	u = dF
aQ:
	an = 1076
	ao = 0
	if u != 0 {
		goto aR
	}
	n = k
	o = 0
	p = ao
	q = d
	r = an
	goto b
aP:
	dG = m.Env.PyObject_GetAttr(m, b, bB)
	a = m.M
	u = dG
	goto aQ
aR:
	bD = *(*int32)(unsafe.Add(a, uint32(k)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(bD)+56))
	if aE == 0 {
		goto L
	}
	dH = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	if dH == 0 {
		goto L
	}
	bE = m.G5
	W = m.Env.PySlice_New(m, u, bE, bE)
	a = m.M
	if W == 0 {
		n = k
		o = u
		p = ao
		q = d
		r = an
		goto b
	}
	dI = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	R = m.T0[dI].(func(*base.Module, int32, int32) int32)(m, k, W)
	a = m.M
	bF = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < bF {
		goto P
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = bG
	if bG != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
P:
	if R == 0 {
		n = k
		o = u
		p = ao
		q = d
		r = an
		goto b
	}
	bH = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bH {
		goto Q
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bI
	if bI != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
Q:
	bJ = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bJ {
		goto R
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bK
	if bK != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
R:
	bL = 0
	K = Fn11085(m, d, R, bL)
	a = m.M
	if K == 0 {
		aq = R
		ar = bL
		as = d
		at = 1076
		goto p
	}
	bM = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bM {
		goto S
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bN
	if bN != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
S:
	dJ = m.G1
	bO = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[146])))
	dK = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bP = *(*int32)(unsafe.Add(a, uint32(dK)+76))
	if bP == 0 {
		goto aS
	}
	dL = m.T0[bP].(func(*base.Module, int32, int32, int32) int32)(m, b, bO, K)
	a = m.M
	bQ = dL
aT:
	bR = 0
	if bR <= bQ {
		goto aU
	}
	D = K
	E = bR
	F = d
	G = 1076
	goto e
aS:
	dM = m.Env.PyObject_SetAttr(m, b, bO, K)
	a = m.M
	bQ = dM
	goto aT
aU:
	bS = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bS {
		goto T
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bT
	if bT != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
T:
	bU = m.G1
	bV = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[149])))
	bW = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[147])))
	dN = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bX = *(*int32)(unsafe.Add(a, uint32(dN)+76))
	if bX == 0 {
		goto aV
	}
	dO = m.T0[bX].(func(*base.Module, int32, int32, int32) int32)(m, b, bW, bV)
	a = m.M
	bY = dO
aW:
	if 0 <= bY {
		j = d
		goto j
	}
	s = d
	t = 1077
	goto a
aV:
	dP = m.Env.PyObject_SetAttr(m, b, bW, bV)
	a = m.M
	bY = dP
	goto aW
aM:
	dS = m.Env.PyObject_GetAttr(m, b, bZ)
	a = m.M
	v = dS
	goto aN
aO:
	b0 = 0
	b1 = 1079
	b2 = m.Env.PyObject_Size(m, d)
	a = m.M
	if b2 == -1 {
		D = v
		E = b0
		F = d
		G = b1
		goto e
	}
	S = m.Env.PyLong_FromSsize_t(m, b2)
	a = m.M
	if S == 0 {
		D = v
		E = b0
		F = d
		G = b1
		goto e
	}
	L = Fn11179(m, v, S, 1)
	a = m.M
	if L == 0 {
		b3 = 0
		x = S
		y = b3
		z = v
		A = b3
		B = d
		C = 1079
		goto d
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < b4 {
		goto U
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = b5
	if b5 != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
U:
	b6 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < b6 {
		goto V
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = b7
	if b7 != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
V:
	dT = m.G1
	b8 = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[147])))
	dU = *(*int32)(unsafe.Add(a, uint32(b)+4))
	b9 = *(*int32)(unsafe.Add(a, uint32(dU)+76))
	if b9 == 0 {
		goto aX
	}
	dV = m.T0[b9].(func(*base.Module, int32, int32, int32) int32)(m, b, b8, L)
	a = m.M
	ca = dV
aY:
	cb = 0
	if cb <= ca {
		goto aZ
	}
	n = L
	o = cb
	p = 0
	q = d
	r = 1079
	goto b
aX:
	dW = m.Env.PyObject_SetAttr(m, b, b8, L)
	a = m.M
	ca = dW
	goto aY
aZ:
	cc = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < cc {
		j = d
		goto j
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = cd
	if cd != 0 {
		j = d
		goto j
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	j = d
	goto j
ay:
	d0 = m.Env.PyObject_GetAttr(m, b, ce)
	a = m.M
	i = d0
	goto az
aA:
	d1 = m.G1
	cg = *(*int32)(unsafe.Add(a, uint32(d1)+uint32(_consts[147])))
	d2 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ch = *(*int32)(unsafe.Add(a, uint32(d2)+72))
	if ch == 0 {
		goto a0
	}
	d3 = m.T0[ch].(func(*base.Module, int32, int32) int32)(m, b, cg)
	a = m.M
	l = d3
a1:
	if l != 0 {
		goto a2
	}
	ci = 0
	n = i
	o = ci
	p = ci
	q = j
	r = 1082
	goto b
a0:
	d4 = m.Env.PyObject_GetAttr(m, b, cg)
	a = m.M
	l = d4
	goto a1
a2:
	d5 = m.G1
	cj = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[147])))
	d6 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ck = *(*int32)(unsafe.Add(a, uint32(d6)+72))
	if ck == 0 {
		goto a3
	}
	d7 = m.T0[ck].(func(*base.Module, int32, int32) int32)(m, b, cj)
	a = m.M
	f = d7
a4:
	ap = 0
	X = 1082
	if f != 0 {
		goto a5
	}
	x = l
	y = i
	z = ap
	A = 0
	B = j
	C = X
	goto d
a3:
	d8 = m.Env.PyObject_GetAttr(m, b, cj)
	a = m.M
	f = d8
	goto a4
a5:
	cl = *(*int32)(unsafe.Add(a, uint32(f)+4))
	d9 = m.G12
	ea = m.G1
	T = *(*int32)(unsafe.Add(a, uint32(ea)+uint32(_consts[150])))
	if cl != d9 {
		goto a6
	}
	aF = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if aF&1 == 0 {
		goto a7
	}
	cm = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < cm {
		w = T
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = cm + 1
	w = T
	goto t
a6:
	eg = m.G34
	if cl != eg {
		goto a8
	}
	eA = *(*float64)(unsafe.Add(a, uint32(f)+8))
	eh = m.Env.PyFloat_FromDouble(m, base.F64_add(eA, float64(512)))
	a = m.M
	U = eh
	goto f
a7:
	cn = aF & 2
	co = int32(uint32(aF) >> 3)
	if co == 1 {
		goto aB
	}
	if co != 2 {
		goto a9
	}
	ey = int64(*(*uint32)(unsafe.Add(a, uint32(f)+16)))
	ez = int64(*(*uint32)(unsafe.Add(a, uint32(f)+12)))
	cT = ey<<30 | ez
	if cn != 0 {
		goto ba
	}
	cU = cT
bb:
	eb = m.Env.PyLong_FromLongLong(m, cU+512)
	a = m.M
	U = eb
	goto f
a9:
	ec = m.G12
	ed = *(*int32)(unsafe.Add(a, uint32(ec)+48))
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	ef = m.T0[ee].(func(*base.Module, int32, int32) int32)(m, f, T)
	a = m.M
	U = ef
	goto f
ba:
	cU = 0 - cT
	goto bb
a8:
	ei = m.Env.PyNumber_Add(m, f, T)
	a = m.M
	U = ei
	goto f
aC:
	cq = 0 - cp
	goto aD
G:
	es = *(*int32)(unsafe.Add(a, uint32(ct)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = es
	et = m.G1
	eu = m.G15
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	ew = m.Env.PyErr_Format(m, ev, et+58385, c+32)
	a = m.M
	x = l
	y = i
	z = ap
	A = w
	B = j
	C = X
	goto d
}
func Fn11220(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var dR, b, bk, dS, aU, aV, bl, aW, bm, dT, dU, bn, dV, bo, dW, bp int32
	var aX, dX, at, dY, dZ, d0, au, bq, br, av, bs, aY, aZ, bt, d1, bu int32
	var d2, bv, ad, bw, a0, k, d3, d4, l, bx, Q, d5, by, bz, bA, d6 int32
	var d7, d8, aw, bB, bC, bD, bE, bF, bG, d9, ea, n, bH, eb, ec, p int32
	var bI, bJ, ed, bK, bL, bM, ee, ef, eg, ax, a1, a2, a3, bN, R, bO int32
	var bP, bQ, bR, bS, bT, a4, eh, v, bU, ei, ej, ay, bV, bW, bX, bY int32
	var bZ, b0, b1, ek, b2, el, b3, em, en, g, b4, b5, eo, ep, b6, b7 int32
	var b8, b9, ca, az, cb, eq, cc, er, a5, aA, aB, aC, cd, aD, d, ae int32
	var ce, j, h, o, es, et, cf, eu, a6, cg, a7, ch, a8, ci, a9, cj int32
	var ck, ev, ew, ex, cl, cm, cn, co, cp, c, aE, cq, cr, ey, cs, ez int32
	var ct, eA, eB, q, cu, cv, cw, cx, eC, eD, eE, eF, eG, eH, eI, r int32
	var cy, cz, eJ, ba, eK, cA, eL, eM, eN, eO, f, cB, cC, cD, cE, eP int32
	var cF, eQ, cG, eR, eS, s, af, eT, eU, i, cH, cI, cJ, cK, eV, cL int32
	var eW, cM, eX, eY, e, cN, eZ, cO, cP, cQ, aF, e0, e1, cR, e2, e3 int32
	var e4, e5, w, e6, e7, t, cS, cT, cU, cV, e8, cW, cX, cY, e9, fa int32
	var fb, aG, bb, bc, bd, cZ, S, c0, c1, c2, c3, c4, fc, x, c5, fd int32
	var fe, aH, c6, c7, c8, c9, da, db, be, y, z, dc, dd, de, ag, ah int32
	var ai, aj, ak, al, df, dg, dh, di, dj, dk, dl, dm, bf, bg, bh, bi int32
	var bj, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, dn, do, dp, am, an int32
	var ao, ap, aq, dq, dr, ds, dt, du, dv, dw, A, B, C, D, dx, dy int32
	var dz, dA, dB, dC, dD, T, U, V, W, X, Y, Z, dE, dF, E, F int32
	var G, H, I, J, dG, dH, K, L, N, O, P, dI, aa, u, ab, ac int32
	var dJ, dK, dL, dM, aS, dN, dO, aT, dP, dQ, ar, as int32
	var ff int64
	_, _, _, _ = d0, d5, d8, eG
	dR = m.G0
	b = dR - 128
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	bk = m.G1
	dS = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[151])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = dS
	ff = *(*int64)(unsafe.Add(a, uint32(bk)+uint32(_consts[152])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ff
	if l3 == 0 {
		goto x
	}
	aU = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aU < 0 {
		goto j
	}
	if aU == 0 {
		goto x
	}
	switch l2 {
	case 0:
		goto y
	case 1:
		goto z
	case 2:
		goto ac
	default:
	}
ad:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	Q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = Q + 29430
	d5 = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto ae
	}
	by = Q + 4790
af:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = by
	if l2 < 1 {
		goto ag
	}
	bz = 2
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bz
	if l2 < 1 {
		goto ai
	}
	bA = Q + 20997
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bA
	d6 = m.G15
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	d8 = m.Env.PyErr_Format(m, d7, Q+99579, b)
	a = m.M
d:
	aw = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aw == 0 {
		goto k
	}
	bB = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < bB {
		goto k
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = bC
	if bC != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
k:
	bD = m.G1
	Fn10885(m, bD+29414, 1651, bD+2805)
	a = m.M
	ar = b
	as = 0
e:
	m.G0 = ar + 128
	return as
l:
	if aa == 0 {
		goto m
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < dJ {
		goto m
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = dK
	if dK != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
m:
	if ab == 0 {
		goto n
	}
	dL = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < dL {
		goto n
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = dM
	if dM != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
n:
	aS = *(*int32)(unsafe.Add(a, uint32(u)+72))
	if aS == 0 {
		goto o
	}
	dN = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < dN {
		goto o
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = dO
	if dO != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
o:
	aT = *(*int32)(unsafe.Add(a, uint32(u)+76))
	if aT == 0 {
		ar = u
		as = ac
		goto e
	}
	dP = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < dP {
		ar = u
		as = ac
		goto e
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = dQ
	if dQ != 0 {
		ar = u
		as = ac
		goto e
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
	ar = u
	as = ac
	goto e
a:
	dI = m.G1
	Fn10885(m, dI+29414, P, dI+2805)
	a = m.M
	aa = K
	u = L
	ab = N
	ac = O
	goto l
ak:
	bE = 1653
	bF = 0
	bG = m.G1
	d9 = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[153])))
	ea = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[154])))
	n = m.Env.PyObject_Format(m, d9, ea)
	a = m.M
	if n != 0 {
		goto al
	}
	bI = 0
am:
	bJ = 0
	ag = bJ
	ah = l
	ai = bI
	aj = bF
	ak = bE
	al = bJ
A:
	df = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < df {
		bf = ag
		bg = ai
		bh = aj
		bi = ak
		bj = al
		goto B
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = dg
	if dg != 0 {
		aI = ag
		aJ = ai
		aK = aj
		aL = ak
		aM = al
		goto C
	}
	dh = ag
	di = ah
	dj = ai
	dk = aj
	dl = ak
	dm = al
an:
	m.Env.X_Py_Dealloc(m, di)
	a = m.M
	bf = dh
	bg = dj
	bh = dk
	bi = dl
	bj = dm
B:
	aI = bf
	aJ = bg
	aK = bh
	aL = bi
	aM = bj
C:
	if aJ == 0 {
		A = aI
		B = aK
		C = aL
		D = aM
		goto b
	}
	aN = aI
	aO = aJ
	aP = aK
	aQ = aL
	aR = aM
ao:
	dn = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < dn {
		A = aN
		B = aP
		C = aQ
		D = aR
		goto b
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = do
	if do != 0 {
		A = aN
		B = aP
		C = aQ
		D = aR
		goto b
	}
	ds = aN
	dt = aO
	du = aP
	dv = aQ
	dw = aR
ap:
	m.Env.X_Py_Dealloc(m, dt)
	a = m.M
	A = ds
	B = du
	C = dv
	D = dw
b:
	if D != 0 {
		goto aq
	}
	K = A
	L = b
	N = B
	O = k
	P = C
	goto a
f:
	bw = m.G1
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	k = 0
	d3 = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[155])))
	d4 = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[156])))
	l = m.Env.PyObject_Format(m, d3, d4)
	a = m.M
	if l != 0 {
		goto ak
	}
	bx = 0
	K = bx
	L = b
	N = bx
	O = k
	P = 1653
	goto a
x:
	switch l2 + -1 {
	case 0:
		aY = 0
		goto D
	case 1:
		goto ar
	default:
		goto ad
	}
j:
	au = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if au == 0 {
		goto d
	}
	bq = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < bq {
		goto d
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = br
	if br != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
	goto d
y:
	dT = m.G1
	dU = Fn11038(m, l3, l1+l2<<2, b+96, b+72, l2, aU, dT+29430)
	a = m.M
	if dU < 0 {
		goto j
	}
	bn = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if bn != 0 {
		aX = bn
		goto as
	}
	dV = m.G5
	bo = *(*int32)(unsafe.Add(a, uint32(dV)))
	if 1073741823 < bo {
		goto at
	}
	dW = m.G5
	*(*int32)(unsafe.Add(a, uint32(dW))) = bo + 1
at:
	bp = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bp
	aX = bp
as:
	if l2 != 0 {
		ad = aX
		goto f
	}
	dX = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if dX != 0 {
		ad = aX
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+64))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	at = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = at + 29430
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = at + 5543
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = at + 100125
	dY = m.G15
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	d0 = m.Env.PyErr_Format(m, dZ, at+99579, b+48)
	a = m.M
	goto j
z:
	aW = *(*int32)(unsafe.Add(a, uint32(l1)))
	bm = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < bm {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = bm + 1
au:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aW
	goto y
ac:
	aV = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bl = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < bl {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = bl + 1
av:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aV
	goto z
D:
	aZ = *(*int32)(unsafe.Add(a, uint32(l1)))
	bt = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < bt {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = bt + 1
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aZ
	if aY != 0 {
		ad = aY
		goto f
	}
	d1 = m.G5
	bu = *(*int32)(unsafe.Add(a, uint32(d1)))
	if 1073741823 < bu {
		goto ax
	}
	d2 = m.G5
	*(*int32)(unsafe.Add(a, uint32(d2))) = bu + 1
ax:
	bv = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bv
	ad = bv
	goto f
ar:
	av = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bs = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < bs {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = bs + 1
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = av
	aY = av
	goto D
ae:
	by = Q + 5543
	goto af
ag:
	bz = 1
	goto ah
ai:
	bA = Q + 100125
	goto aj
g:
	if J == 0 {
		K = E
		L = F
		N = G
		O = H
		P = I
		goto a
	}
	dG = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < dG {
		K = E
		L = F
		N = G
		O = H
		P = I
		goto a
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = dH
	if dH != 0 {
		K = E
		L = F
		N = G
		O = H
		P = I
		goto a
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	K = E
	L = F
	N = G
	O = H
	P = I
	goto a
h:
	dE = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < dE {
		E = T
		F = U
		G = V
		H = W
		I = X
		J = Z
		goto g
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = dF
	if dF != 0 {
		E = T
		F = U
		G = V
		H = W
		I = X
		J = Z
		goto g
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
	E = T
	F = U
	G = V
	H = W
	I = X
	J = Z
	goto g
E:
	T = dx
	U = dy
	V = dz
	W = dA
	X = dB
	Y = dC
	Z = dD
	goto h
p:
	dq = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < dq {
		A = am
		B = ao
		C = ap
		D = aq
		goto b
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = dr
	if dr != 0 {
		A = am
		B = ao
		C = ap
		D = aq
		goto b
	}
	ds = am
	dt = an
	du = ao
	dv = ap
	dw = aq
	goto ap
F:
	am = c
	an = q
	ao = h
	ap = 1656
	aq = d
	goto p
G:
	T = c
	U = b
	V = f
	W = k
	X = 1657
	Y = d
	Z = dp
	goto h
az:
	ed = m.G1
	bK = *(*int32)(unsafe.Add(a, uint32(ed)+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bK
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bK
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = l
	bL = *(*int32)(unsafe.Add(a, uint32(l)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = n
	bM = *(*int32)(unsafe.Add(a, uint32(n)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = p
	ee = *(*int32)(unsafe.Add(a, uint32(l)+8))
	ef = *(*int32)(unsafe.Add(a, uint32(n)+8))
	eg = *(*int32)(unsafe.Add(a, uint32(p)+8))
	ax = 2
	a1 = 25
	a2 = 31
	a3 = 7
	bN = *(*int32)(unsafe.Add(a, uint32(p)+16))
	R = Fn11121(m, b+96, 5, ee+ef+eg+ax, bM<<(uint(a1)%32)>>(uint(a2)%32)+int32(uint32(bM)>>(uint(ax)%32))&a3|(bL<<(uint(a1)%32)>>(uint(a2)%32)+int32(uint32(bL)>>(uint(ax)%32))&a3)|(bN<<(uint(a1)%32)>>(uint(a2)%32)+int32(uint32(bN)>>(uint(ax)%32))&a3))
	a = m.M
	if R != 0 {
		goto aA
	}
	ag = 0
	ah = l
	ai = n
	aj = bF
	ak = bE
	al = p
	goto A
al:
	bH = m.G1
	eb = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[158])))
	ec = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[159])))
	p = m.Env.PyObject_Format(m, eb, ec)
	a = m.M
	if p != 0 {
		goto az
	}
	bI = n
	goto am
aA:
	bO = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bO {
		goto H
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bP
	if bP != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
H:
	bQ = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bQ {
		goto I
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bR
	if bR != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
I:
	bS = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bS {
		goto J
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bT
	if bT != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
J:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = R
	a4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = a4
	eh = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[160])))
	if v == a4 {
		bZ = R
		goto aB
	}
	bU = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bU {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = bU + 1
aC:
	ei = m.G1
	ej = *(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[161])))
	ay = m.Env.PyObject_Vectorcall(m, ej, b+88, int32(-2147483647), v)
	a = m.M
	bV = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bV {
		goto K
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bW
	if bW != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
K:
	bX = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bX {
		goto L
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bY
	if bY != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
L:
	if ay != 0 {
		goto aD
	}
	bZ = 0
aB:
	E = a4
	F = b
	G = 0
	H = k
	I = 1653
	J = bZ
	goto g
aD:
	b0 = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < b0 {
		goto M
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = b1
	if b1 != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
M:
	ek = m.G1
	b2 = *(*int32)(unsafe.Add(a, uint32(ek)+uint32(_consts[162])))
	el = *(*int32)(unsafe.Add(a, uint32(a0)+4))
	b3 = *(*int32)(unsafe.Add(a, uint32(el)+72))
	if b3 == 0 {
		goto aE
	}
	em = m.T0[b3].(func(*base.Module, int32, int32) int32)(m, a0, b2)
	a = m.M
	g = em
aF:
	if g != 0 {
		goto aG
	}
	b4 = 0
	K = b4
	L = b
	N = b4
	O = k
	P = 1655
	goto a
aE:
	en = m.Env.PyObject_GetAttr(m, a0, b2)
	a = m.M
	g = en
	goto aF
aG:
	b5 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	eo = m.G31
	if b5 == eo {
		goto aH
	}
	ep = m.G32
	if b5 != ep {
		goto aI
	}
aH:
	b6 = *(*int32)(unsafe.Add(a, uint32(g)))
	if b6 <= 1073741823 {
		goto aJ
	}
	aD = 0
	d = g
	ae = 0
q:
	ce = 0
	j = ce
	h = ce
	o = aD
r:
	if ae != 0 {
		goto aK
	}
	es = *(*int32)(unsafe.Add(a, uint32(d)+4))
	et = m.G31
	cf = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if es != et {
		goto aL
	}
	if cf <= o {
		goto i
	}
	eu = *(*int32)(unsafe.Add(a, uint32(d)+12))
	a6 = *(*int32)(unsafe.Add(a, uint32(eu+o<<2)))
	cg = *(*int32)(unsafe.Add(a, uint32(a6)))
	if cg < 1073741824 {
		a8 = a6
		ci = cg
		goto N
	}
	a9 = a6
O:
	c = a9
	aE = o + 1
aM:
	if j == 0 {
		goto s
	}
	cq = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cq {
		goto s
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cr
	if cr != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
s:
	ey = m.G1
	cs = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[163])))
	ez = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ct = *(*int32)(unsafe.Add(a, uint32(ez)+72))
	if ct == 0 {
		goto aN
	}
	eA = m.T0[ct].(func(*base.Module, int32, int32) int32)(m, c, cs)
	a = m.M
	q = eA
aO:
	cu = 0
	if q != 0 {
		goto aP
	}
	dx = c
	dy = b
	dz = h
	dA = k
	dB = 1656
	dC = d
	dD = cu
	goto E
P:
	if 1073741823 < a5 {
		aD = aA
		d = aB
		ae = aC
		goto q
	}
	cd = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cd
	if cd != 0 {
		aD = aA
		d = aB
		ae = aC
		goto q
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	aD = aA
	d = aB
	ae = aC
	goto q
aI:
	b9 = 1655
	ca = 0
	az = m.Env.PyObject_GetIter(m, g)
	a = m.M
	if az != 0 {
		goto aQ
	}
	cb = 0
	am = cb
	an = g
	ao = ca
	ap = b9
	aq = cb
	goto p
aJ:
	b7 = b6 + 1
	*(*int32)(unsafe.Add(a, uint32(g))) = b7
	b8 = 0
	a5 = b7
	aA = b8
	aB = g
	aC = b8
	goto P
aQ:
	eq = *(*int32)(unsafe.Add(a, uint32(az)+4))
	cc = *(*int32)(unsafe.Add(a, uint32(eq)+112))
	if cc == 0 {
		am = 0
		an = g
		ao = ca
		ap = b9
		aq = az
		goto p
	}
	er = *(*int32)(unsafe.Add(a, uint32(g)))
	a5 = er
	aA = -1
	aB = az
	aC = cc
	goto P
c:
	dc = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < dc {
		bf = c
		bg = z
		bh = f
		bi = 1657
		bj = d
		goto B
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = dd
	de = 1657
	if dd != 0 {
		aI = c
		aJ = z
		aK = f
		aL = de
		aM = d
		goto C
	}
	dh = c
	di = y
	dj = z
	dk = f
	dl = de
	dm = d
	goto an
aR:
	y = be
	z = 0
	goto c
i:
	cl = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cl {
		goto Q
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cm
	if cm != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
Q:
	cn = m.G5
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < co {
		aa = j
		u = b
		ab = h
		ac = cn
		goto l
	}
	cp = m.G5
	*(*int32)(unsafe.Add(a, uint32(cp))) = co + 1
	aa = j
	u = b
	ab = h
	ac = cp
	goto l
aK:
	cj = m.T0[ae].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	if cj != 0 {
		c = cj
		aE = o
		goto aM
	}
	ck = m.Env.PyErr_Occurred(m)
	a = m.M
	if ck == 0 {
		goto i
	}
	ev = m.G27
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	ex = Fn10925(m, ck, ew)
	a = m.M
	if ex != 0 {
		goto aS
	}
	T = j
	U = b
	V = h
	W = k
	X = 1655
	Y = d
	Z = 0
	goto h
N:
	*(*int32)(unsafe.Add(a, uint32(a8))) = ci + 1
	a9 = a8
	goto O
aL:
	if cf <= o {
		goto i
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(d+16+o<<2)))
	ch = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < ch {
		a9 = a7
		goto O
	}
	a8 = a7
	ci = ch
	goto N
aS:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto i
aN:
	eB = m.Env.PyObject_GetAttr(m, c, cs)
	a = m.M
	q = eB
	goto aO
aP:
	cv = *(*int32)(unsafe.Add(a, uint32(q)+4))
	cw = *(*int32)(unsafe.Add(a, uint32(cv)+56))
	if cw == 0 {
		goto aT
	}
	cx = *(*int32)(unsafe.Add(a, uint32(cw)+4))
	if cx != 0 {
		goto aU
	}
aT:
	eC = *(*int32)(unsafe.Add(a, uint32(cv)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = eC
	eD = m.G1
	eE = m.G15
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	eG = m.Env.PyErr_Format(m, eF, eD+58385, b+32)
	a = m.M
	goto F
aU:
	eH = m.G1
	eI = *(*int32)(unsafe.Add(a, uint32(eH)+uint32(_consts[164])))
	r = m.T0[cx].(func(*base.Module, int32, int32) int32)(m, q, eI)
	a = m.M
	if r == 0 {
		goto F
	}
	cy = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cy {
		goto R
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cz
	if cz != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
R:
	eJ = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(eJ)+uint32(_consts[165])))
	eK = m.G5
	if ba == eK {
		goto aV
	}
	cA = *(*int32)(unsafe.Add(a, uint32(r)+4))
	eL = *(*int32)(unsafe.Add(a, uint32(cA)+84))
	eM = m.G14
	if cA == eM {
		goto S
	}
	if eL&268435456 == 0 {
		goto S
	}
aV:
	eN = m.Env.PyNumber_Remainder(m, ba, r)
	a = m.M
	f = eN
aW:
	if f != 0 {
		goto aX
	}
	T = c
	U = b
	V = h
	W = k
	X = 1656
	Y = d
	Z = r
	goto h
S:
	eO = m.Env.PyUnicode_Format(m, ba, r)
	a = m.M
	f = eO
	goto aW
aX:
	cB = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cB {
		goto T
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cC
	if cC != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
T:
	if h == 0 {
		goto t
	}
	cD = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cD {
		goto t
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cE
	if cE != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
t:
	eP = m.G1
	cF = *(*int32)(unsafe.Add(a, uint32(eP)+uint32(_consts[120])))
	eQ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cG = *(*int32)(unsafe.Add(a, uint32(eQ)+72))
	if cG == 0 {
		goto aY
	}
	eR = m.T0[cG].(func(*base.Module, int32, int32) int32)(m, c, cF)
	a = m.M
	s = eR
aZ:
	if s == 0 {
		dp = cu
		goto G
	}
	af = m.Env.PyObject_Str(m, s)
	a = m.M
	if af == 0 {
		be = s
		goto u
	}
	eT = m.G1
	eU = *(*int32)(unsafe.Add(a, uint32(eT)+uint32(_consts[156])))
	i = m.Env.PyObject_Format(m, af, eU)
	a = m.M
	cH = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < cH {
		goto U
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = cI
	if cI != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
U:
	if i == 0 {
		be = s
		goto u
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cJ {
		goto V
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cK
	if cK != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
V:
	eV = m.G1
	cL = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[166])))
	eW = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cM = *(*int32)(unsafe.Add(a, uint32(eW)+72))
	if cM == 0 {
		goto a0
	}
	eX = m.T0[cM].(func(*base.Module, int32, int32) int32)(m, c, cL)
	a = m.M
	e = eX
a1:
	if e != 0 {
		goto a2
	}
	aN = c
	aO = i
	aP = f
	aQ = 1657
	aR = d
	goto ao
aY:
	eS = m.Env.PyObject_GetAttr(m, c, cF)
	a = m.M
	s = eS
	goto aZ
u:
	goto aR
a0:
	eY = m.Env.PyObject_GetAttr(m, c, cL)
	a = m.M
	e = eY
	goto a1
a2:
	cN = *(*int32)(unsafe.Add(a, uint32(e)+4))
	eZ = int32(*(*uint8)(unsafe.Add(a, uint32(cN)+87)))
	if eZ&1 == 0 {
		goto a3
	}
	cO = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cO {
		w = e
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = cO + 1
	w = e
v:
	e6 = m.G1
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)+uint32(_consts[167])))
	t = m.Env.PyObject_Format(m, w, e7)
	a = m.M
	cS = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cS {
		goto W
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cT
	if cT != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
W:
	if t == 0 {
		y = e
		z = i
		goto c
	}
	cU = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cU {
		goto X
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cV
	if cV != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
X:
	e8 = m.G1
	cW = *(*int32)(unsafe.Add(a, uint32(e8)+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cW
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cW
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = i
	cX = *(*int32)(unsafe.Add(a, uint32(i)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = f
	cY = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = t
	e9 = *(*int32)(unsafe.Add(a, uint32(i)+8))
	fa = *(*int32)(unsafe.Add(a, uint32(f)+8))
	fb = *(*int32)(unsafe.Add(a, uint32(t)+8))
	aG = 2
	bb = 25
	bc = 31
	bd = 7
	cZ = *(*int32)(unsafe.Add(a, uint32(t)+16))
	S = Fn11121(m, b+96, 5, e9+fa+fb+aG, cY<<(uint(bb)%32)>>(uint(bc)%32)+int32(uint32(cY)>>(uint(aG)%32))&bd|(cX<<(uint(bb)%32)>>(uint(bc)%32)+int32(uint32(cX)>>(uint(aG)%32))&bd)|(cZ<<(uint(bb)%32)>>(uint(bc)%32)+int32(uint32(cZ)>>(uint(aG)%32))&bd))
	a = m.M
	if S != 0 {
		goto a4
	}
	ag = c
	ah = t
	ai = i
	aj = f
	ak = 1657
	al = d
	goto A
a3:
	cP = *(*int32)(unsafe.Add(a, uint32(cN)+48))
	if cP == 0 {
		goto w
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)+64))
	if cQ == 0 {
		goto w
	}
	aF = m.T0[cQ].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	if aF == 0 {
		goto w
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	e1 = m.G12
	if e0 == e1 {
		w = aF
		goto v
	}
	cR = Fn11138(m, aF)
	a = m.M
	if cR != 0 {
		w = cR
		goto v
	}
	y = e
	z = i
	goto c
w:
	e2 = m.Env.PyErr_Occurred(m)
	a = m.M
	if e2 != 0 {
		y = e
		z = i
		goto c
	}
	e3 = m.G1
	e4 = m.G15
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	m.Env.PyErr_SetString(m, e5, e3+64093)
	a = m.M
	y = e
	z = i
	goto c
a4:
	c0 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < c0 {
		goto Y
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = c1
	if c1 != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
Y:
	c2 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < c2 {
		goto Z
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = c3
	if c3 != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = S
	c4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = c4
	fc = m.G1
	x = *(*int32)(unsafe.Add(a, uint32(fc)+uint32(_consts[160])))
	if x == c4 {
		be = S
		goto u
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < c5 {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = c5 + 1
a5:
	fd = m.G1
	fe = *(*int32)(unsafe.Add(a, uint32(fd)+uint32(_consts[161])))
	aH = m.Env.PyObject_Vectorcall(m, fe, b+88, int32(-2147483647), x)
	a = m.M
	c6 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < c6 {
		goto aa
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = c7
	if c7 != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
aa:
	c8 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < c8 {
		goto ab
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = c9
	if c9 != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
ab:
	if aH == 0 {
		dp = 0
		goto G
	}
	da = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < da {
		j = c
		h = f
		o = aE
		goto r
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = db
	if db != 0 {
		j = c
		h = f
		o = aE
		goto r
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
	j = c
	h = f
	o = aE
	goto r
aq:
	dx = A
	dy = b
	dz = B
	dA = k
	dB = C
	dC = D
	dD = 0
	goto E
}
func Fn11265(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c6, b, aQ, c7, c8, aq, c9, G, aR, aS, da, db, dc, aT, l, dd int32
	var aU, de, aV, df, dg, g, V, aW, aX, dh, di, W, n, aY, ar, aZ int32
	var a0, a1, dj, dk, dl, dm, a2, a3, as, at, a4, a5, a6, a7, a8, a9 int32
	var dn, au, do, H, ba, bb, dp, dq, dr, bc, x, ds, dt, X, bd, be int32
	var bf, bg, bh, bi, av, bj, du, aw, dv, I, bk, bl, dw, dx, dy, bm int32
	var p, dz, bn, dA, bo, dB, dC, h, bp, bq, br, bs, dD, dE, bt, o int32
	var bu, ax, bv, bw, bx, dF, dG, dH, dI, by, bz, bA, bB, bC, dJ, dK int32
	var dL, dM, bD, bE, bF, bG, dN, dO, bH, Y, bI, bJ, bK, bL, bM, dP int32
	var ay, dQ, J, bN, bO, dR, dS, dT, bP, q, dU, bQ, dV, bR, dW, dX int32
	var r, az, bS, bT, dY, dZ, aA, aB, bU, bV, bW, bX, y, bY, K, bZ int32
	var z, b0, b1, b2, b3, c, b4, b5, b6, d0, L, d1, aC, N, aD, b7 int32
	var d2, i, b8, b9, ca, cb, d3, aE, d4, O, cc, cd, d5, d6, d7, ce int32
	var s, d8, cf, d9, cg, ea, eb, j, aF, ch, ci, cj, ec, ed, u, ck int32
	var aG, cl, cm, cn, co, ee, aH, ef, P, cp, cq, eg, eh, ei, cr, t int32
	var ej, cs, ek, ct, el, em, k, cu, cv, cw, en, eo, A, cx, aI, cy int32
	var cz, cA, cB, cC, ep, eq, er, Z, cD, cE, cF, cG, cH, cI, cJ, es int32
	var aa, cK, cL, cM, cN, v, cO, cP, cQ, cR, cS, cT, ab, ac, ad, cU int32
	var aJ, aK, aL, aM, aN, ae, af, Q, ag, ah, ai, cV, cW, aj, ak, al int32
	var am, an, cX, cY, R, S, T, U, B, C, D, E, cZ, c0, ao, ap int32
	var w, c1, c2, d, e, f, c3, aO, aP, F, c4, c5 int32
	_ = er
	c6 = m.G0
	b = c6 - 32
	m.G0 = b
	aQ = m.G1
	c7 = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	c8 = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[122])))
	aq = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[168])))
	c9 = *(*int32)(unsafe.Add(a, uint32(aq)+12))
	G = m.Env.X_PyDict_GetItem_KnownHash(m, c8, aq, c9)
	a = m.M
	if G == 0 {
		goto ad
	}
	aR = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aR {
		l = G
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = aR + 1
	l = G
u:
	dd = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[169])))
	de = *(*int32)(unsafe.Add(a, uint32(l)+4))
	aV = *(*int32)(unsafe.Add(a, uint32(de)+72))
	if aV == 0 {
		goto ae
	}
	df = m.T0[aV].(func(*base.Module, int32, int32) int32)(m, l, aU)
	a = m.M
	g = df
af:
	V = *(*int32)(unsafe.Add(a, uint32(l)))
	if g == 0 {
		goto ag
	}
	if 1073741823 < V {
		goto v
	}
	aW = V + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aW
	if aW != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
v:
	aX = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aX {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = aX + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l2
	dh = m.G1
	di = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[170])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = g
	W = 0
	n = m.Env.PyObject_VectorcallMethod(m, di, b+16, int32(-2147483646), W)
	a = m.M
	aY = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aY {
		goto h
	}
	ar = aY + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ar
	if ar != 0 {
		a0 = ar
		goto ai
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	aZ = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aZ {
		goto h
	}
	a0 = aZ
ai:
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a1
	if a1 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
h:
	if n != 0 {
		goto aj
	}
	d = b
	e = W
	f = 2419
a:
	c3 = m.G1
	Fn10885(m, c3+33839, f, c3+2805)
	a = m.M
	aO = 0
	aP = d
	F = e
w:
	if F == 0 {
		goto i
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < c4 {
		goto i
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = c5
	if c5 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
i:
	m.G0 = aP + 32
	return aO
x:
	d = b
	e = 0
	f = 2419
	goto a
ad:
	aS = m.Env.PyErr_Occurred(m)
	a = m.M
	if aS == 0 {
		goto ak
	}
	da = m.G18
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	dc = m.Env.PyErr_GivenExceptionMatches(m, aS, db)
	a = m.M
	if dc == 0 {
		goto x
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ak:
	aT = Fn10904(m, aq)
	a = m.M
	if aT == 0 {
		goto x
	}
	l = aT
	goto u
ae:
	dg = m.Env.PyObject_GetAttr(m, l, aU)
	a = m.M
	g = dg
	goto af
c:
	if w == 0 {
		goto j
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < c1 {
		goto j
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = c2
	if c2 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
j:
	d = b
	e = ao
	f = ap
	goto a
d:
	cZ = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cZ {
		ao = C
		ap = D
		w = E
		goto c
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = c0
	if c0 != 0 {
		ao = C
		ap = D
		w = E
		goto c
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	ao = C
	ap = D
	w = E
	goto c
e:
	if R == 0 {
		ao = S
		ap = T
		w = U
		goto c
	}
	B = R
	C = S
	D = T
	E = U
	goto d
y:
	cX = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < cX {
		R = ak
		S = al
		T = am
		U = an
		goto e
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = cY
	if cY != 0 {
		R = ak
		S = al
		T = am
		U = an
		goto e
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
	R = ak
	S = al
	T = am
	U = an
	goto e
k:
	cV = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < cV {
		goto z
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = cW
	if cW != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
z:
	if ae == 0 {
		R = af
		S = ag
		T = ah
		U = ai
		goto e
	}
	aj = ae
	ak = af
	al = ag
	am = ah
	an = ai
	goto y
l:
	ae = aJ
	af = 0
	Q = aK
	ag = aL
	ah = aM
	ai = aN
	goto k
f:
	cU = 0
	aJ = cU
	aK = ab
	aL = ac
	aM = ad
	aN = cU
	goto l
A:
	a6 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < a6 {
		goto B
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = a7
	if a7 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
B:
	if a5 == 0 {
		goto al
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < a8 {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = a8 + 1
am:
	a9 = m.G1
	dn = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[122])))
	au = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[171])))
	do = *(*int32)(unsafe.Add(a, uint32(au)+12))
	H = m.Env.X_PyDict_GetItem_KnownHash(m, dn, au, do)
	a = m.M
	if H == 0 {
		goto an
	}
	ba = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ba {
		x = H
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = ba + 1
	x = H
C:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l2
	ds = m.G1
	dt = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[172])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
	X = m.Env.PyObject_VectorcallMethod(m, dt, b+16, int32(-2147483644), int32(0))
	a = m.M
	bd = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < bd {
		goto D
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = be
	if be != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, l1)
	a = m.M
D:
	bf = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bf {
		goto E
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bg
	if bg != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
E:
	if X != 0 {
		goto ao
	}
	d = b
	e = 0
	f = 2420
	goto a
ag:
	as = 2419
	at = 0
	if 1073741823 < V {
		d = b
		e = at
		f = as
		goto a
	}
	a4 = V + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = a4
	if a4 != 0 {
		d = b
		e = at
		f = as
		goto a
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	d = b
	e = at
	f = as
	goto a
aj:
	dj = m.G9
	if n == dj {
		goto F
	}
	dk = m.G10
	if n == dk {
		goto F
	}
	dl = m.G5
	if n != dl {
		goto ap
	}
F:
	dm = m.G9
	a5 = base.B2i32(n == dm)
	goto A
ap:
	a2 = 0
	a3 = m.Env.PyObject_IsTrue(m, n)
	a = m.M
	if a2 <= a3 {
		a5 = a3
		goto A
	}
	ab = n
	ac = a2
	ad = 2419
	goto f
G:
	cT = 0
	B = l1
	C = cT
	D = 2420
	E = cT
	goto d
m:
	d = b
	e = 0
	f = 2424
	goto a
H:
	cS = 0
	aJ = cS
	aK = c
	aL = i
	aM = 2426
	aN = cS
	goto l
I:
	ae = cR
	af = u
	Q = c
	ag = i
	ah = aF
	ai = 0
	goto k
n:
	cR = 0
	goto I
b:
	cO = m.G5
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	if cP <= 1073741823 {
		goto aq
	}
	aO = cO
	aP = b
	F = v
	goto w
J:
	m.Env.X_Py_Dealloc(m, cM)
	a = m.M
	v = cN
	goto b
al:
	bj = m.G1
	du = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[122])))
	aw = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[168])))
	dv = *(*int32)(unsafe.Add(a, uint32(aw)+12))
	I = m.Env.X_PyDict_GetItem_KnownHash(m, du, aw, dv)
	a = m.M
	if I == 0 {
		goto ar
	}
	bk = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bk {
		p = I
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = bk + 1
	p = I
K:
	dz = m.G1
	bn = *(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[169])))
	dA = *(*int32)(unsafe.Add(a, uint32(p)+4))
	bo = *(*int32)(unsafe.Add(a, uint32(dA)+72))
	if bo == 0 {
		goto as
	}
	dB = m.T0[bo].(func(*base.Module, int32, int32) int32)(m, p, bn)
	a = m.M
	h = dB
at:
	if h != 0 {
		goto au
	}
	bp = 0
	B = p
	C = bp
	D = 2421
	E = bp
	goto d
an:
	bb = m.Env.PyErr_Occurred(m)
	a = m.M
	if bb == 0 {
		goto av
	}
	dp = m.G18
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	dr = m.Env.PyErr_GivenExceptionMatches(m, bb, dq)
	a = m.M
	if dr == 0 {
		goto G
	}
	m.Env.PyErr_Clear(m)
	a = m.M
av:
	bc = Fn10904(m, au)
	a = m.M
	if bc == 0 {
		goto G
	}
	x = bc
	goto C
ao:
	bh = *(*int32)(unsafe.Add(a, uint32(X)))
	if !(bh <= 1073741823) {
		v = 0
		goto b
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = bi
	av = 0
	if bi == av {
		cM = X
		cN = av
		goto J
	}
	v = av
	goto b
ar:
	bl = m.Env.PyErr_Occurred(m)
	a = m.M
	if bl == 0 {
		goto L
	}
	dw = m.G18
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	dy = m.Env.PyErr_GivenExceptionMatches(m, bl, dx)
	a = m.M
	if dy != 0 {
		goto aw
	}
	d = b
	e = W
	f = 2421
	goto a
L:
	bm = Fn10904(m, aw)
	a = m.M
	if bm != 0 {
		p = bm
		goto K
	}
	d = b
	e = W
	f = 2421
	goto a
aw:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto L
as:
	dC = m.Env.PyObject_GetAttr(m, p, bn)
	a = m.M
	h = dC
	goto at
au:
	bq = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bq {
		goto M
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = br
	if br != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
M:
	bs = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bs {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = bs + 1
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l2
	dD = m.G1
	dE = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = h
	bt = 0
	o = m.Env.PyObject_VectorcallMethod(m, dE, b+16, int32(-2147483646), bt)
	a = m.M
	bu = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bu {
		goto o
	}
	ax = bu + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ax
	if ax != 0 {
		bw = ax
		goto ay
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	bv = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bv {
		goto o
	}
	bw = bv
ay:
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bx
	if bx != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
o:
	if o == 0 {
		d = b
		e = bt
		f = 2421
		goto a
	}
	dF = m.G9
	if o == dF {
		goto N
	}
	dG = m.G10
	if o == dG {
		goto N
	}
	dH = m.G5
	if o != dH {
		goto az
	}
N:
	dI = m.G9
	bA = base.B2i32(o == dI)
aA:
	bB = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bB {
		goto O
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bC
	if bC != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
O:
	if bA != 0 {
		goto aB
	}
	v = 0
	goto b
az:
	by = 0
	bz = m.Env.PyObject_IsTrue(m, o)
	a = m.M
	if by <= bz {
		bA = bz
		goto aA
	}
	ab = o
	ac = by
	ad = 2421
	goto f
aB:
	dJ = m.G9
	if l3 == dJ {
		goto P
	}
	dK = m.G10
	if l3 == dK {
		goto P
	}
	dL = m.G5
	if l3 != dL {
		goto aC
	}
P:
	dM = m.G9
	bF = base.B2i32(l3 == dM)
aD:
	if bF == 0 {
		goto g
	}
	bG = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < bG {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = bG + 1
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l2
	dN = m.G1
	dO = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[172])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
	bH = 0
	Y = m.Env.PyObject_VectorcallMethod(m, dO, b+16, int32(-2147483645), bH)
	a = m.M
	bI = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < bI {
		goto Q
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = bJ
	if bJ != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, l1)
	a = m.M
Q:
	if Y != 0 {
		goto aF
	}
	d = b
	e = bH
	f = 2423
	goto a
aC:
	bD = 0
	bE = m.Env.PyObject_IsTrue(m, l3)
	a = m.M
	if bD <= bE {
		bF = bE
		goto aD
	}
	d = b
	e = bD
	f = 2422
	goto a
g:
	bM = m.G1
	dP = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[122])))
	ay = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[168])))
	dQ = *(*int32)(unsafe.Add(a, uint32(ay)+12))
	J = m.Env.X_PyDict_GetItem_KnownHash(m, dP, ay, dQ)
	a = m.M
	if J == 0 {
		goto aG
	}
	bN = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bN {
		q = J
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = bN + 1
	q = J
R:
	dU = m.G1
	bQ = *(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[174])))
	dV = *(*int32)(unsafe.Add(a, uint32(q)+4))
	bR = *(*int32)(unsafe.Add(a, uint32(dV)+72))
	if bR == 0 {
		goto aH
	}
	dW = m.T0[bR].(func(*base.Module, int32, int32) int32)(m, q, bQ)
	a = m.M
	r = dW
aI:
	if r != 0 {
		goto aJ
	}
	az = 0
	aj = q
	ak = az
	al = az
	am = 2424
	an = az
	goto y
aF:
	bK = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < bK {
		goto g
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = bL
	if bL != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
	goto g
aG:
	bO = m.Env.PyErr_Occurred(m)
	a = m.M
	if bO == 0 {
		goto aK
	}
	dR = m.G18
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	dT = m.Env.PyErr_GivenExceptionMatches(m, bO, dS)
	a = m.M
	if dT == 0 {
		goto m
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aK:
	bP = Fn10904(m, ay)
	a = m.M
	if bP == 0 {
		goto m
	}
	q = bP
	goto R
aH:
	dX = m.Env.PyObject_GetAttr(m, q, bQ)
	a = m.M
	r = dX
	goto aI
aJ:
	bS = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bS {
		goto S
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bT
	if bT != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
S:
	dY = *(*int32)(unsafe.Add(a, uint32(r)+4))
	dZ = m.G23
	if dY == dZ {
		goto aL
	}
	y = 0
	bY = b + 20
	K = r
	bZ = -2147483647
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = y
	z = Fn10894(m, K, bY, bZ)
	a = m.M
	if y == 0 {
		goto p
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < b0 {
		goto p
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = b1
	if b1 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
p:
	b2 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < b2 {
		goto T
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = b3
	if b3 != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
T:
	if z == 0 {
		goto m
	}
	c = m.Env.PySequence_List(m, z)
	a = m.M
	if c != 0 {
		goto aN
	}
	ab = z
	ac = 0
	ad = 2424
	goto f
aL:
	aA = *(*int32)(unsafe.Add(a, uint32(r)+8))
	aB = *(*int32)(unsafe.Add(a, uint32(r)+12))
	bU = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < bU {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = bU + 1
aO:
	bV = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < bV {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = bV + 1
aP:
	bW = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bW {
		goto U
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bX
	if bX != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
U:
	y = aB
	bY = b + 16
	K = aA
	bZ = 2
	goto aM
aN:
	b4 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < b4 {
		goto V
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = b5
	if b5 != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
V:
	b6 = 0
	d0 = m.Env.PyList_Sort(m, c)
	a = m.M
	if !(b6 <= d0) {
		B = c
		C = 0
		D = 2424
		E = b6
		goto d
	}
	L = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < L {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = L + 1
	if L == 1073741823 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = L
	if L != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
q:
	d1 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 1 <= d1 {
		goto aQ
	}
	aa = 0
aR:
	cK = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cK {
		v = aa
		goto b
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cL
	if cL != 0 {
		v = aa
		goto b
	}
	cM = c
	cN = aa
	goto J
aQ:
	aC = 0
	N = aC
	aD = aC
	b7 = aC
aS:
	d2 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	i = *(*int32)(unsafe.Add(a, uint32(d2+aD)))
	b8 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < b8 {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = b8 + 1
aT:
	if N == 0 {
		goto r
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < b9 {
		goto r
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = ca
	if ca != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
r:
	cb = m.G1
	d3 = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[122])))
	aE = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[168])))
	d4 = *(*int32)(unsafe.Add(a, uint32(aE)+12))
	O = m.Env.X_PyDict_GetItem_KnownHash(m, d3, aE, d4)
	a = m.M
	if O == 0 {
		goto aU
	}
	cc = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < cc {
		s = O
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = cc + 1
	s = O
W:
	d8 = m.G1
	cf = *(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[169])))
	d9 = *(*int32)(unsafe.Add(a, uint32(s)+4))
	cg = *(*int32)(unsafe.Add(a, uint32(d9)+72))
	if cg == 0 {
		goto aV
	}
	ea = m.T0[cg].(func(*base.Module, int32, int32) int32)(m, s, cf)
	a = m.M
	j = ea
aW:
	aF = 2426
	if j != 0 {
		goto aX
	}
	aJ = s
	aK = c
	aL = i
	aM = aF
	aN = 0
	goto l
aY:
	aa = i
	goto aR
aU:
	cd = m.Env.PyErr_Occurred(m)
	a = m.M
	if cd == 0 {
		goto aZ
	}
	d5 = m.G18
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	d7 = m.Env.PyErr_GivenExceptionMatches(m, cd, d6)
	a = m.M
	if d7 == 0 {
		goto H
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aZ:
	ce = Fn10904(m, aE)
	a = m.M
	if ce == 0 {
		goto H
	}
	s = ce
	goto W
aV:
	eb = m.Env.PyObject_GetAttr(m, s, cf)
	a = m.M
	j = eb
	goto aW
aX:
	ch = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ch {
		goto X
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ci
	if ci != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
X:
	cj = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cj {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = cj + 1
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l2
	ec = m.G1
	ed = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[175])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = j
	u = m.Env.PyObject_VectorcallMethod(m, ed, b+16, int32(-2147483645), int32(0))
	a = m.M
	ck = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ck {
		goto s
	}
	aG = ck + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aG
	if aG != 0 {
		cm = aG
		goto a1
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	cl = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cl {
		goto s
	}
	cm = cl
a1:
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cn
	if cn != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
s:
	if u == 0 {
		ab = c
		ac = i
		ad = aF
		goto f
	}
	co = m.G1
	ee = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[122])))
	aH = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[168])))
	ef = *(*int32)(unsafe.Add(a, uint32(aH)+12))
	P = m.Env.X_PyDict_GetItem_KnownHash(m, ee, aH, ef)
	a = m.M
	if P == 0 {
		goto a2
	}
	cp = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < cp {
		t = P
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = cp + 1
	t = P
Y:
	ej = m.G1
	cs = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[169])))
	ek = *(*int32)(unsafe.Add(a, uint32(t)+4))
	ct = *(*int32)(unsafe.Add(a, uint32(ek)+72))
	if ct == 0 {
		goto a3
	}
	el = m.T0[ct].(func(*base.Module, int32, int32) int32)(m, t, cs)
	a = m.M
	k = el
a4:
	if k != 0 {
		goto a5
	}
	cR = t
	goto I
a2:
	cq = m.Env.PyErr_Occurred(m)
	a = m.M
	if cq == 0 {
		goto a6
	}
	eg = m.G18
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	ei = m.Env.PyErr_GivenExceptionMatches(m, cq, eh)
	a = m.M
	if ei == 0 {
		goto n
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a6:
	cr = Fn10904(m, aH)
	a = m.M
	if cr == 0 {
		goto n
	}
	t = cr
	goto Y
a3:
	em = m.Env.PyObject_GetAttr(m, t, cs)
	a = m.M
	k = em
	goto a4
a5:
	cu = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cu {
		goto Z
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cv
	if cv != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
Z:
	cw = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cw {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = cw + 1
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l3
	en = m.G1
	eo = *(*int32)(unsafe.Add(a, uint32(en)+uint32(_consts[175])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = k
	A = m.Env.PyObject_VectorcallMethod(m, eo, b+16, int32(-2147483645), int32(0))
	a = m.M
	cx = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cx {
		goto t
	}
	aI = cx + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aI
	if aI != 0 {
		cz = aI
		goto a8
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	cy = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cy {
		goto t
	}
	cz = cy
a8:
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cA
	if cA != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
t:
	if A == 0 {
		goto n
	}
	cB = *(*int32)(unsafe.Add(a, uint32(c7)+8))
	if cB != 0 {
		goto a9
	}
	cC = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = cC + 33852
	ep = m.G16
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	er = m.Env.PyErr_Format(m, eq, cC+54049, b)
	a = m.M
ba:
	ae = 0
	af = u
	Q = c
	ag = i
	ah = 2425
	ai = A
	goto k
bb:
	cD = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cD {
		goto aa
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cE
	if cE != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
aa:
	cF = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cF {
		goto ab
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = cG
	if cG != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
ab:
	cH = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cH {
		goto ac
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = cI
	if cI != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
ac:
	cJ = b7 + 1
	es = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if cJ < es {
		N = i
		aD = aD + 4
		b7 = cJ
		goto aS
	}
	goto aY
a9:
	Z = Fn11265(m, cB, l1, u, A)
	a = m.M
	if Z != 0 {
		goto bb
	}
	goto ba
aq:
	cQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(cQ))) = cP + 1
	aO = cQ
	aP = b
	F = v
	goto w
}
