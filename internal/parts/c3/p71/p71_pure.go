//go:build !arm64 && !amd64

package p71

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p70"
	"unsafe"
)

func Fn724(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(b))) = w + 52163
	di = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto X
	}
	bd = w + 4318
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
	bf = w + 18628
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bf
	dj = m.G13
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	dl = m.Env.PyErr_Format(m, dk, w+88888, b)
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
	Fn363(m, bi+52136, 1127, bi+1587)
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
	Fn363(m, cO+52136, I, cO+1587)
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
	de = m.G11
	if l == de {
		goto C
	}
	df = m.G12
	if l == df {
		goto C
	}
	dg = m.G5
	if l != dg {
		goto ag
	}
C:
	dh = m.G11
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
	c5 = Fn574(m, l3, l1+l2<<2, b+64, b+80, l2, ai, c4+52163)
	a = m.M
	if c5 < 0 {
		goto k
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if a3 != 0 {
		al = a3
		goto ai
	}
	c6 = m.G12
	a4 = *(*int32)(unsafe.Add(a, uint32(c6)))
	if 1073741823 < a4 {
		goto aj
	}
	c7 = m.G12
	*(*int32)(unsafe.Add(a, uint32(c7))) = a4 + 1
aj:
	a5 = m.G12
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = N + 52163
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = N + 5029
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = N + 89434
	c9 = m.G13
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	db = m.Env.PyErr_Format(m, da, N+88888, b+32)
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
	dc = m.G12
	ba = *(*int32)(unsafe.Add(a, uint32(dc)))
	if 1073741823 < ba {
		goto an
	}
	dd = m.G12
	*(*int32)(unsafe.Add(a, uint32(dd))) = ba + 1
an:
	bb = m.G12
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
	bd = w + 5029
	goto Y
Z:
	be = 1
	goto aa
ab:
	bf = w + 89434
	goto ac
v:
	bZ = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	ed = m.G27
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
	bX = bB + 755004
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
	bX = bS + 755008
	bY = aL
	goto G
ap:
	ee = m.G26
	if bZ == ee {
		eQ = m.Env.PyLong_AsDouble(m, Q)
		a = m.M
		L = eQ
		goto E
	}
	eR = Fn725(m, Q)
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
	X = Fn726(m, b+92, ct)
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
	ev = m.G10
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
	er = Fn599(m, eq)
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
	el = m.G11
	if k == el {
		goto P
	}
	em = m.G12
	if k == em {
		goto P
	}
	en = m.G5
	if k != en {
		goto aT
	}
P:
	eo = m.G11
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
	ew = m.G26
	if aR != ew {
		goto aW
	}
	ex = m.G26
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
	eA = m.G27
	if aR == eA {
		eB = m.G27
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
	eI = m.G27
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
	cq = Fn726(m, b+64, f)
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
func Fn3701(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cU, b, F, cV, ah, ai, aD, aj, aE, ak, aF, cW, aG, cX, aH, cY int32
	var aI, cZ, aJ, al, aK, c0, aL, c1, aM, am, aN, c2, aO, c3, aP, an int32
	var aQ, c4, aR, c5, aS, ao, aT, c6, aU, c7, aV, ap, c8, G, c9, da int32
	var db, H, aW, aX, aq, I, aY, aZ, J, a0, ar, as, at, a1, dc, a2 int32
	var dd, a3, a4, de, a5, df, a6, a7, dg, K, dh, a8, di, dj, dk, a9 int32
	var dl, ba, bb, c, s, l, L, n, bc, N, bd, be, dm, bf, bg, t int32
	var dn, o, do, bh, bi, bj, dp, dq, dr, O, bk, bl, P, bm, bn, Q int32
	var bo, bp, R, bq, br, S, bs, bt, bu, ds, bv, bw, bx, by, bz, d int32
	var bA, bB, bC, dt, au, du, u, bD, bE, dv, dw, dx, bF, i, dy, bG int32
	var dz, bH, dA, dB, j, T, bI, dC, dD, av, aw, bJ, bK, bL, bM, v int32
	var p, bN, bO, dE, dF, bP, U, bQ, bR, bS, bT, bU, bV, dG, dH, dI int32
	var dJ, bW, ax, bX, bY, w, dK, dL, dM, dN, V, bZ, b0, dO, b1, dP int32
	var x, dQ, dR, dS, dT, dU, W, dV, b2, dW, b3, dX, dY, ay, b4, b5 int32
	var b6, b7, dZ, d0, X, d1, b8, d2, b9, ca, d3, d4, Y, d5, cb, d6 int32
	var cc, d7, d8, d9, ea, cd, ce, cf, y, eb, ec, ed, ee, Z, cg, ch int32
	var z, h, ci, ef, az, eg, A, cj, ck, eh, ei, ej, cl, k, ek, el int32
	var aA, aB, cm, cn, co, cp, q, cq, B, cr, cs, aa, ct, cu, cv, cw int32
	var cx, cy, cz, cA, cB, e, f, g, cC, C, r, D, cD, cE, cF, cG int32
	var ab, cH, cI, ac, cJ, cK, ad, cL, cM, ae, cN, cO, af, cP, cQ, ag int32
	var cR, cS, E int32
	var aC, em, en, eo, cT int64
	_, _, _, _ = db, dn, do, dr
	cU = m.G0
	b = cU - 128
	m.G0 = b
	aC = 0
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aC
	F = m.G1
	cV = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cV
	em = *(*int64)(unsafe.Add(a, uint32(F)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = em
	en = *(*int64)(unsafe.Add(a, uint32(F)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = en
	eo = *(*int64)(unsafe.Add(a, uint32(F)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = eo
	if l3 == 0 {
		goto v
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ah < 0 {
		goto f
	}
	if ah == 0 {
		goto v
	}
	switch l2 {
	case 0:
		goto w
	case 1:
		goto x
	case 2:
		goto y
	case 3:
		goto U
	default:
	}
V:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 52819
	do = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto W
	}
	bh = o + 4318
X:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bh
	if l2 < 1 {
		goto Y
	}
	bi = 3
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bi
	if l2 < 1 {
		goto aa
	}
	bj = o + 18628
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bj
	dp = m.G13
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	dr = m.Env.PyErr_Format(m, dq, o+88888, b)
	a = m.M
d:
	O = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if O == 0 {
		goto g
	}
	bk = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bk {
		goto g
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bl
	if bl != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
g:
	P = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if P == 0 {
		goto h
	}
	bm = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bm {
		goto h
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bn
	if bn != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
h:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if Q == 0 {
		goto i
	}
	bo = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bo {
		goto i
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bp
	if bp != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
i:
	R = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if R == 0 {
		goto j
	}
	bq = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bq {
		goto j
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = br
	if br != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
j:
	S = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if S == 0 {
		goto k
	}
	bs = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bs {
		goto k
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bt
	if bt != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
k:
	bu = m.G1
	Fn3477(m, bu+52812, 811, bu+1979)
	a = m.M
	E = 0
e:
	m.G0 = b + 128
	return E
l:
	cD = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < cD {
		goto z
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = cE
	if cE != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
z:
	cF = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cF {
		goto A
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = cG
	if cG != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
A:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if ab == 0 {
		goto m
	}
	cH = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cH {
		goto m
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = cI
	if cI != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
m:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if ac == 0 {
		goto n
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cJ {
		goto n
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = cK
	if cK != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
n:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if ad == 0 {
		goto o
	}
	cL = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cL {
		goto o
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = cM
	if cM != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
o:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if ae == 0 {
		goto p
	}
	cN = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cN {
		goto p
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = cO
	if cO != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
p:
	af = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if af == 0 {
		goto q
	}
	cP = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < cP {
		goto q
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = cQ
	if cQ != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
q:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if ag == 0 {
		E = r
		goto e
	}
	cR = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cR {
		E = r
		goto e
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = cS
	if cS != 0 {
		E = r
		goto e
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
	E = r
	goto e
a:
	cC = m.G1
	Fn3477(m, cC+52812, f, cC+1979)
	a = m.M
	C = e
	r = 0
	D = g
	goto l
B:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = s
	bA = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bA {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = bA + 1
ac:
	bB = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bB {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bB + 1
ad:
	bC = m.G1
	dt = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[25])))
	au = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[26])))
	du = *(*int32)(unsafe.Add(a, uint32(au)+12))
	u = m.Env.X_PyDict_GetItem_KnownHash(m, dt, au, du)
	a = m.M
	if u == 0 {
		goto ae
	}
	bD = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bD {
		i = u
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = bD + 1
	i = u
C:
	dy = m.G1
	bG = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[27])))
	dz = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bH = *(*int32)(unsafe.Add(a, uint32(dz)+72))
	if bH == 0 {
		goto af
	}
	dA = m.T0[bH].(func(*base.Module, int32, int32) int32)(m, i, bG)
	a = m.M
	j = dA
ag:
	T = *(*int32)(unsafe.Add(a, uint32(i)))
	if j == 0 {
		goto ah
	}
	if 1073741823 < T {
		goto D
	}
	bI = T + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bI
	if bI != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
D:
	dC = *(*int32)(unsafe.Add(a, uint32(j)+4))
	dD = m.G28
	if dC == dD {
		goto ai
	}
	v = j
	p = 0
	bN = b + 64 | 4
	bO = -2147483645
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bd
	dE = m.G1
	dF = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dF
	bP = 0
	U = Fn3502(m, v, bN, bO, bP)
	a = m.M
	if p == bP {
		goto r
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bQ {
		goto r
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bR
	if bR != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
r:
	bS = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bS {
		goto E
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bT
	if bT != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
E:
	if U != 0 {
		goto ak
	}
	e = c
	f = 833
	g = d
	goto a
F:
	ds = *(*int32)(unsafe.Add(a, uint32(N)+152))
	bv = m.T0[ds].(func(*base.Module, int32, int32) int32)(m, N, 0)
	a = m.M
	if bv != 0 {
		d = bv
		goto B
	}
	bw = 811
	bx = m.G5
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < by {
		e = c
		f = bw
		g = bx
		goto a
	}
	bz = m.G5
	*(*int32)(unsafe.Add(a, uint32(bz))) = by + 1
	e = c
	f = bw
	g = bz
	goto a
s:
	bc = m.G1
	N = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[23])))
	bd = *(*int32)(unsafe.Add(a, uint32(b)+96))
	be = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[24])))
	if be < 1 {
		goto F
	}
	dm = *(*int32)(unsafe.Add(a, uint32(N)+16))
	if dm != 16 {
		goto F
	}
	bf = m.G1
	bg = be + -1
	*(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[24]))) = bg
	t = *(*int32)(unsafe.Add(a, uint32(bf+784916+bg<<2)+3144))
	cT = 0
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = cT
	*(*int64)(unsafe.Add(a, uint32(t))) = cT
	dn = m.Env.PyObject_Init(m, t, N)
	a = m.M
	m.Env.PyObject_GC_Track(m, t)
	a = m.M
	d = t
	goto B
v:
	aq = 0
	switch l2 + -1 {
	case 0:
		ar = aq
		as = aq
		goto G
	case 1:
		aZ = aq
		goto H
	case 2:
		goto al
	default:
		goto V
	}
f:
	H = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if H == 0 {
		goto d
	}
	aW = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aW {
		goto d
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = aX
	if aX != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	goto d
w:
	cW = m.G1
	aG = 0
	cX = Fn3620(m, l3, l1+l2<<2, b+64, b+96, l2, ah, cW+52819, aG)
	a = m.M
	if cX < aG {
		goto f
	}
	aH = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if aH != 0 {
		al = aH
		goto am
	}
	cY = m.G12
	aI = *(*int32)(unsafe.Add(a, uint32(cY)))
	if 1073741823 < aI {
		goto an
	}
	cZ = m.G12
	*(*int32)(unsafe.Add(a, uint32(cZ))) = aI + 1
an:
	aJ = m.G12
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aJ
	al = aJ
am:
	aK = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aK != 0 {
		am = aK
		goto ao
	}
	c0 = m.G5
	aL = *(*int32)(unsafe.Add(a, uint32(c0)))
	if 1073741823 < aL {
		goto ap
	}
	c1 = m.G5
	*(*int32)(unsafe.Add(a, uint32(c1))) = aL + 1
ap:
	aM = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aM
	am = aM
ao:
	aN = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aN != 0 {
		an = aN
		goto aq
	}
	c2 = m.G5
	aO = *(*int32)(unsafe.Add(a, uint32(c2)))
	if 1073741823 < aO {
		goto ar
	}
	c3 = m.G5
	*(*int32)(unsafe.Add(a, uint32(c3))) = aO + 1
ar:
	aP = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aP
	an = aP
aq:
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if aQ != 0 {
		ao = aQ
		goto as
	}
	c4 = m.G5
	aR = *(*int32)(unsafe.Add(a, uint32(c4)))
	if 1073741823 < aR {
		goto at
	}
	c5 = m.G5
	*(*int32)(unsafe.Add(a, uint32(c5))) = aR + 1
at:
	aS = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aS
	ao = aS
as:
	aT = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if aT != 0 {
		ap = aT
		goto au
	}
	c6 = m.G12
	aU = *(*int32)(unsafe.Add(a, uint32(c6)))
	if 1073741823 < aU {
		goto av
	}
	c7 = m.G12
	*(*int32)(unsafe.Add(a, uint32(c7))) = aU + 1
av:
	aV = m.G12
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aV
	ap = aV
au:
	if l2 != 0 {
		c = an
		s = am
		l = al
		L = ao
		n = ap
		goto s
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if c8 != 0 {
		c = an
		s = am
		l = al
		L = ao
		n = ap
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	G = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = G + 52819
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = G + 5029
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = G + 89434
	c9 = m.G13
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	db = m.Env.PyErr_Format(m, da, G+88888, b+32)
	a = m.M
	goto f
x:
	ak = *(*int32)(unsafe.Add(a, uint32(l1)))
	aF = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < aF {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = aF + 1
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ak
	goto w
y:
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < aE {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = aE + 1
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aj
	goto x
U:
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aD = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < aD {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = aD + 1
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ai
	goto y
G:
	at = *(*int32)(unsafe.Add(a, uint32(l1)))
	a1 = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < a1 {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = a1 + 1
az:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = at
	if as != 0 {
		a4 = as
		goto aA
	}
	dc = m.G12
	a2 = *(*int32)(unsafe.Add(a, uint32(dc)))
	if 1073741823 < a2 {
		goto aB
	}
	dd = m.G12
	*(*int32)(unsafe.Add(a, uint32(dd))) = a2 + 1
aB:
	a3 = m.G12
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = a3
	a4 = a3
aA:
	if ar != 0 {
		a7 = ar
		goto aC
	}
	de = m.G5
	a5 = *(*int32)(unsafe.Add(a, uint32(de)))
	if 1073741823 < a5 {
		goto aD
	}
	df = m.G5
	*(*int32)(unsafe.Add(a, uint32(df))) = a5 + 1
aD:
	a6 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = a6
	a7 = a6
aC:
	dg = m.G5
	K = *(*int32)(unsafe.Add(a, uint32(dg)))
	if K < 1073741824 {
		goto aE
	}
	dh = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = dh
I:
	dj = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = dj
	dk = m.G12
	a9 = *(*int32)(unsafe.Add(a, uint32(dk)))
	if 1073741823 < a9 {
		goto aF
	}
	dl = m.G12
	*(*int32)(unsafe.Add(a, uint32(dl))) = a9 + 1
aF:
	ba = m.G12
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ba
	bb = m.G5
	c = bb
	s = a7
	l = a4
	L = bb
	n = ba
	goto s
H:
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a0 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < a0 {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = a0 + 1
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = J
	ar = aZ
	as = J
	goto G
al:
	I = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aY = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aY {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = aY + 1
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = I
	aZ = I
	goto H
aE:
	a8 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a8))) = K + 1
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = a8
	if K == 1073741823 {
		goto I
	}
	di = m.G5
	*(*int32)(unsafe.Add(a, uint32(di))) = K + 2
	goto I
W:
	bh = o + 5029
	goto X
Y:
	bi = 1
	goto Z
aa:
	bj = o + 89434
	goto ab
ae:
	bE = m.Env.PyErr_Occurred(m)
	a = m.M
	if bE == 0 {
		goto J
	}
	dv = m.G15
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	dx = m.Env.PyErr_GivenExceptionMatches(m, bE, dw)
	a = m.M
	if dx != 0 {
		goto aI
	}
	e = c
	f = 833
	g = d
	goto a
J:
	bF = Fn3501(m, au)
	a = m.M
	if bF != 0 {
		i = bF
		goto C
	}
	e = c
	f = 833
	g = d
	goto a
aI:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto J
af:
	dB = m.Env.PyObject_GetAttr(m, i, bG)
	a = m.M
	j = dB
	goto ag
K:
	if bY == 0 {
		goto aJ
	}
	w = m.G1
	dK = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[29])))
	dL = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[30])))
	dM = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[25])))
	dN = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[33])))
	V = Fn3489(m, w+648524, dK, 0, dL, dM, dN)
	a = m.M
	if V != 0 {
		goto aK
	}
	e = c
	f = 835
	g = d
	goto a
ah:
	ax = 833
	if 1073741823 < T {
		e = c
		f = ax
		g = d
		goto a
	}
	bX = T + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bX
	if bX != 0 {
		e = c
		f = ax
		g = d
		goto a
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	e = c
	f = ax
	g = d
	goto a
ai:
	av = *(*int32)(unsafe.Add(a, uint32(j)+8))
	aw = *(*int32)(unsafe.Add(a, uint32(j)+12))
	bJ = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < bJ {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = bJ + 1
aL:
	bK = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < bK {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = bK + 1
aM:
	bL = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bL {
		goto L
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bM
	if bM != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
L:
	v = av
	p = aw
	bN = b + 64
	bO = 4
	goto aj
ak:
	bU = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bU {
		goto M
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = bV
	if bV != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
M:
	dG = m.G11
	if l == dG {
		goto N
	}
	dH = m.G12
	if l == dH {
		goto N
	}
	dI = m.G5
	if l != dI {
		goto aN
	}
N:
	dJ = m.G11
	bY = base.B2i32(l == dJ)
	goto K
aN:
	bW = m.Env.PyObject_IsTrue(m, l)
	a = m.M
	if 0 <= bW {
		bY = bW
		goto K
	}
	e = c
	f = 834
	g = d
	goto a
b:
	ci = m.G1
	ef = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[25])))
	az = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[32])))
	eg = *(*int32)(unsafe.Add(a, uint32(az)+12))
	A = m.Env.X_PyDict_GetItem_KnownHash(m, ef, az, eg)
	a = m.M
	if A == 0 {
		goto aO
	}
	cj = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cj {
		k = A
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = cj + 1
	k = A
O:
	ek = *(*int32)(unsafe.Add(a, uint32(k)+4))
	el = m.G28
	if ek == el {
		goto aP
	}
	q = 0
	cq = b + 64 | 4
	B = k
	cr = -2147483645
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bd
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = q
	cs = 0
	aa = Fn3502(m, B, cq, cr, cs)
	a = m.M
	if q == cs {
		goto t
	}
	ct = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ct {
		goto t
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cu
	if cu != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
t:
	cv = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cv {
		goto P
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = cw
	if cw != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
P:
	if aa == 0 {
		goto u
	}
	cx = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cx {
		goto Q
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = cy
	if cy != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
Q:
	cz = m.G5
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	if cA <= 1073741823 {
		goto aR
	}
	C = h
	r = cz
	D = d
	goto l
c:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	h = z
	goto b
aJ:
	dO = m.G5
	b1 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if c != dO {
		goto R
	}
	dP = m.G5
	if b1 != dP {
		goto R
	}
	x = m.G1
	dQ = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[34])))
	dR = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[25])))
	dS = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[30])))
	dT = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[29])))
	dU = m.G5
	W = Fn3489(m, x+648540, dT, 0, dS, dR, dQ)
	a = m.M
	if W != 0 {
		goto aS
	}
	e = dU
	f = 838
	g = d
	goto a
aK:
	bZ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bZ {
		h = V
		goto b
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = b0
	if b0 == 0 {
		z = V
		goto c
	}
	h = V
	goto b
R:
	dX = m.G5
	if c != dX {
		goto aT
	}
	dY = m.G5
	ay = m.G1
	b4 = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[25])))
	b5 = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[30])))
	b6 = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[29])))
	if b1 != dY {
		goto aU
	}
	b7 = m.G1
	dZ = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[35])))
	d0 = m.G5
	X = Fn3489(m, b7+648556, b6, 0, b5, b4, dZ)
	a = m.M
	if X != 0 {
		goto aV
	}
	e = d0
	f = 842
	g = d
	goto a
aS:
	dV = m.G5
	b2 = *(*int32)(unsafe.Add(a, uint32(dV)))
	if 1073741823 < b2 {
		h = W
		goto b
	}
	dW = m.G5
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(dW))) = b3
	if b3 == 0 {
		z = W
		goto c
	}
	h = W
	goto b
aT:
	d7 = m.G11
	if n == d7 {
		goto S
	}
	d8 = m.G12
	if n == d8 {
		goto S
	}
	d9 = m.G5
	if n != d9 {
		goto aW
	}
S:
	ea = m.G11
	ce = base.B2i32(n == ea)
aX:
	if ce == 0 {
		goto aY
	}
	h = c
	goto b
aU:
	ca = m.G1
	d3 = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[36])))
	d4 = m.G5
	Y = Fn3489(m, ca+648572, b6, d, b5, b4, d3)
	a = m.M
	if Y != 0 {
		goto aZ
	}
	e = d4
	f = 846
	g = d
	goto a
aV:
	d1 = m.G5
	b8 = *(*int32)(unsafe.Add(a, uint32(d1)))
	if 1073741823 < b8 {
		h = X
		goto b
	}
	d2 = m.G5
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(d2))) = b9
	if b9 == 0 {
		z = X
		goto c
	}
	h = X
	goto b
aZ:
	d5 = m.G5
	cb = *(*int32)(unsafe.Add(a, uint32(d5)))
	if 1073741823 < cb {
		h = Y
		goto b
	}
	d6 = m.G5
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(d6))) = cc
	if cc == 0 {
		z = Y
		goto c
	}
	h = Y
	goto b
aW:
	cd = m.Env.PyObject_IsTrue(m, n)
	a = m.M
	if 0 <= cd {
		ce = cd
		goto aX
	}
	e = c
	f = 853
	g = d
	goto a
aY:
	cf = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cf {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cf + 1
a0:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = c
	y = m.G1
	eb = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[29])))
	ec = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[30])))
	ed = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[25])))
	ee = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[31])))
	Z = Fn3489(m, y+648588, eb, d, ec, ed, ee)
	a = m.M
	if Z == 0 {
		e = c
		f = 856
		g = d
		goto a
	}
	cg = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cg {
		h = Z
		goto b
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ch
	if ch != 0 {
		h = Z
		goto b
	}
	z = Z
	goto c
u:
	e = h
	f = 859
	g = d
	goto a
aO:
	ck = m.Env.PyErr_Occurred(m)
	a = m.M
	if ck == 0 {
		goto a1
	}
	eh = m.G15
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	ej = m.Env.PyErr_GivenExceptionMatches(m, ck, ei)
	a = m.M
	if ej == 0 {
		goto u
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a1:
	cl = Fn3501(m, az)
	a = m.M
	if cl == 0 {
		goto u
	}
	k = cl
	goto O
aP:
	aA = *(*int32)(unsafe.Add(a, uint32(k)+8))
	aB = *(*int32)(unsafe.Add(a, uint32(k)+12))
	cm = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < cm {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = cm + 1
a2:
	cn = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < cn {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = cn + 1
a3:
	co = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < co {
		goto T
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cp
	if cp != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
T:
	q = aB
	cq = b + 64
	B = aA
	cr = 4
	goto aQ
aR:
	cB = m.G5
	*(*int32)(unsafe.Add(a, uint32(cB))) = cA + 1
	C = h
	r = cB
	D = d
	goto l
}
func Fn4805(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ac, dd, b, d, de, au, av, aV, df, dg, o, ad, dh, di, dj, ae int32
	var aW, e, aX, dk, aw, dl, F, aY, af, dm, dn, do, aZ, a0, a1, dp int32
	var dq, dr, a2, h, a3, ds, ax, dt, G, a4, a5, du, dv, dw, a6, i int32
	var dx, a7, dy, a8, dz, dA, p, a9, dB, dC, ay, az, ba, bb, bc, bd int32
	var z, q, be, bf, dD, dE, r, bg, H, bh, bi, bj, bk, bl, bm, bn int32
	var bo, aA, bp, bq, br, dF, dG, aB, aC, bs, bt, bu, bv, bw, A, I int32
	var bx, by, c, bz, bA, bB, bC, bD, bE, bF, s, B, bG, bH, dH, bI int32
	var k, l, dI, aD, bJ, dJ, g, aE, bK, dK, f, bL, bM, bN, bO, dL int32
	var dM, bP, bQ, n, dN, dO, bR, bS, bT, bU, bV, bW, bX, bY, dP, dQ int32
	var ag, bZ, b0, b1, b2, b3, b4, b5, dR, aF, dS, J, b6, b7, dT, dU int32
	var dV, b8, j, b9, aG, dW, dX, K, ca, cb, L, dY, dZ, N, O, cc int32
	var cd, aH, aI, ce, cf, P, t, ah, ai, aj, cg, ch, ci, cj, ck, d0 int32
	var u, cl, d1, d2, cm, cn, co, cp, cq, cr, aJ, ak, cs, ct, v, d3 int32
	var cu, cv, cw, cx, d4, d5, d6, d7, cy, C, D, cz, cA, cB, cC, cD int32
	var d8, d9, ea, cE, Q, R, cF, cG, aK, aL, aM, aN, aO, aP, S, cH int32
	var cI, aQ, cJ, cK, cL, cM, cN, aR, al, am, E, an, ao, ap, aq, ar int32
	var as, cO, cP, T, U, V, W, cQ, X, aS, aT, cR, cS, cT, cU, cV int32
	var cW, cX, cY, cZ, c0, c1, aU, Y, Z, aa, c2, c3, w, x, c4, c5 int32
	var y, at, c6, c7, c8, c9, da, db, dc, ab int32
	var eb int64
	_, _ = dj, do
	ac = 0
	dd = m.G0
	b = dd - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ac
	d = m.Env.PyDict_New(m)
	a = m.M
	if d == ac {
		ab = ac
		goto d
	}
	de = m.G1
	eb = *(*int64)(unsafe.Add(a, uint32(de)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = eb
	if l3 == 0 {
		goto y
	}
	au = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if au < 0 {
		goto a
	}
	if au == 0 {
		goto y
	}
	switch l2 {
	case 0:
		goto z
	case 1:
		goto ah
	default:
	}
ai:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	af = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = af + 13918
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = af + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = af + 89434
	dm = m.G13
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	do = m.Env.PyErr_Format(m, dn, af+88888, b)
	a = m.M
a:
	da = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < da {
		goto A
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = db
	if db != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
A:
	dc = m.G1
	Fn4649(m, dc+13889, 163, dc+1526)
	a = m.M
	ab = ac
d:
	m.G0 = b + 80
	return ab
b:
	at = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if at == 0 {
		goto g
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < c6 {
		goto g
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = c7
	if c7 != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
g:
	c8 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < c8 {
		ab = y
		goto d
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = c9
	if c9 != 0 {
		ab = y
		goto d
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	ab = y
	goto d
e:
	if x == 0 {
		y = w
		goto b
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < c4 {
		y = w
		goto b
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = c5
	if c5 != 0 {
		y = w
		goto b
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	y = w
	goto b
h:
	c2 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < c2 {
		w = Y
		x = aa
		goto e
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = c3
	if c3 != 0 {
		w = Y
		x = aa
		goto e
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
	w = Y
	x = aa
	goto e
B:
	if W == 0 {
		goto i
	}
	cR = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cR {
		goto i
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = cS
	if cS != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
i:
	if X == 0 {
		goto j
	}
	cT = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cT {
		goto j
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = cU
	if cU != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
j:
	if V == 0 {
		goto k
	}
	cV = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < cV {
		goto k
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = cW
	if cW != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
k:
	if U == 0 {
		goto l
	}
	cX = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < cX {
		goto l
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = cY
	if cY != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
l:
	if T == 0 {
		goto m
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < cZ {
		goto m
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = c0
	if c0 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
m:
	c1 = m.G1
	Fn4649(m, c1+13889, cQ, c1+1526)
	a = m.M
	aU = 0
	if aS == aU {
		w = aU
		x = aT
		goto e
	}
	Y = aU
	Z = aS
	aa = aT
	goto h
f:
	cO = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < cO {
		goto C
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = cP
	if cP != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
C:
	T = al
	U = am
	V = an
	W = ap
	cQ = aq
	X = ao
	aS = ar
	aT = as
	goto B
D:
	aR = 0
	al = cJ
	am = cK
	E = h
	an = cL
	ao = cM
	ap = aR
	aq = cN
	ar = aR
	as = aR
	goto f
E:
	aQ = 0
	cJ = aQ
	cK = aQ
	cL = cH
	cM = aQ
	cN = cI
	goto D
F:
	cH = 0
	cI = 164
	goto E
G:
	S = 0
	if aL == S {
		T = aK
		U = S
		V = aM
		W = aN
		cQ = aO
		X = S
		aS = c
		aT = aP
		goto B
	}
	al = aK
	am = S
	E = aL
	an = aM
	ao = S
	ap = aN
	aq = aO
	ar = c
	as = aP
	goto f
c:
	cF = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cF {
		goto H
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cG
	if cG != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
H:
	aK = Q
	aL = c
	aM = R
	aN = s
	aO = 165
	aP = 0
	goto G
aj:
	d8 = m.G1
	d9 = m.G6
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	m.Env.PyErr_SetString(m, ea, d8+33398)
	a = m.M
	cE = 0
	Q = cE
	R = cE
	goto c
n:
	cD = m.G1
	Fn4649(m, cD+13889, 164, cD+1526)
	a = m.M
	y = 0
	goto b
o:
	a3 = m.G1
	ds = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[38])))
	ax = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[39])))
	dt = *(*int32)(unsafe.Add(a, uint32(ax)+12))
	G = m.Env.X_PyDict_GetItem_KnownHash(m, ds, ax, dt)
	a = m.M
	if G == 0 {
		goto ak
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < a4 {
		i = G
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = a4 + 1
	i = G
I:
	dx = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[40])))
	dy = *(*int32)(unsafe.Add(a, uint32(e)+4))
	a8 = *(*int32)(unsafe.Add(a, uint32(dy)+72))
	if a8 == 0 {
		goto al
	}
	dz = m.T0[a8].(func(*base.Module, int32, int32) int32)(m, e, a7)
	a = m.M
	p = dz
am:
	a9 = 164
	if p == 0 {
		cH = i
		cI = a9
		goto E
	}
	dB = *(*int32)(unsafe.Add(a, uint32(i)+4))
	dC = m.G28
	if dB == dC {
		goto an
	}
	z = i
	q = 0
	be = b + 60
	bf = -2147483647
ao:
	dD = m.G11
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = dD
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = q
	dE = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[41])))
	if r == 0 {
		bp = p
		bq = z
		br = q
		goto ap
	}
	bg = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bg {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = bg + 1
aq:
	H = m.Env.PyObject_Vectorcall(m, z, be, bf, r)
	a = m.M
	if q == 0 {
		goto p
	}
	bh = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bh {
		goto p
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bi
	if bi != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
p:
	bj = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bj {
		goto J
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bk
	if bk != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
J:
	bl = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bl {
		goto K
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bm
	if bm != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
K:
	bn = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bn {
		goto L
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bo
	if bo != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
L:
	if H != 0 {
		goto ar
	}
	aA = 0
	bp = aA
	bq = aA
	br = aA
ap:
	cJ = 0
	cK = bp
	cL = bq
	cM = br
	cN = a9
	goto D
as:
	a1 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a1 == 0 {
		goto at
	}
	dp = m.G15
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	dr = m.Env.PyErr_GivenExceptionMatches(m, a1, dq)
	a = m.M
	if dr == 0 {
		goto n
	}
	m.Env.PyErr_Clear(m)
	a = m.M
at:
	a2 = Fn4652(m, aw)
	a = m.M
	if a2 == 0 {
		goto n
	}
	h = a2
	goto o
au:
	if o == 0 {
		goto a
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aZ {
		goto a
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = a0
	if a0 != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto a
q:
	aX = m.G1
	dk = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[38])))
	aw = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[42])))
	dl = *(*int32)(unsafe.Add(a, uint32(aw)+12))
	F = m.Env.X_PyDict_GetItem_KnownHash(m, dk, aw, dl)
	a = m.M
	if F == 0 {
		goto as
	}
	aY = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aY {
		h = F
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = aY + 1
	h = F
	goto o
y:
	if l2 != 1 {
		goto ai
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l1)))
	aW = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < aW {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = aW + 1
av:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ae
	e = ae
	goto q
z:
	df = m.G1
	dg = Fn4767(m, l3, l1+l2<<2, b+56, d, b+52, l2, au, df+13918, 1)
	a = m.M
	o = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if dg < 0 {
		goto au
	}
	if l2 != 0 {
		e = o
		goto q
	}
	if o != 0 {
		e = o
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	ad = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ad + 13918
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ad + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ad + 89434
	dh = m.G13
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	dj = m.Env.PyErr_Format(m, di, ad+88888, b+32)
	a = m.M
	goto a
ah:
	av = *(*int32)(unsafe.Add(a, uint32(l1)))
	aV = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < aV {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = aV + 1
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = av
	goto z
ak:
	a5 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a5 == 0 {
		goto ax
	}
	du = m.G15
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	dw = m.Env.PyErr_GivenExceptionMatches(m, a5, dv)
	a = m.M
	if dw == 0 {
		goto F
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ax:
	a6 = Fn4652(m, ax)
	a = m.M
	if a6 == 0 {
		goto F
	}
	i = a6
	goto I
al:
	dA = m.Env.PyObject_GetAttr(m, e, a7)
	a = m.M
	p = dA
	goto am
an:
	ay = *(*int32)(unsafe.Add(a, uint32(i)+8))
	az = *(*int32)(unsafe.Add(a, uint32(i)+12))
	ba = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < ba {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = ba + 1
ay:
	bb = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < bb {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = bb + 1
az:
	bc = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bc {
		goto M
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bd
	if bd != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
M:
	z = ay
	q = az
	be = b + 56
	bf = 2
	goto ao
ar:
	dF = *(*int32)(unsafe.Add(a, uint32(h)+4))
	dG = m.G28
	if dF == dG {
		goto aA
	}
	bw = -2147483647
	A = 0
	I = h
	bx = b + 60
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = A
	by = 0
	c = Fn4644(m, I, bx, bw, by)
	a = m.M
	if A == by {
		goto r
	}
	bz = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bz {
		goto r
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bA
	if bA != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
r:
	bB = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bB {
		goto N
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bC
	if bC != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
N:
	bD = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bD {
		goto O
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bE
	if bE != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
O:
	if c == 0 {
		goto n
	}
	bF = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bF {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bF + 1
aC:
	s = m.Env.PyDict_New(m)
	a = m.M
	if s != 0 {
		goto aD
	}
	B = 0
	al = B
	am = B
	E = c
	an = B
	ao = B
	ap = B
	aq = 165
	ar = c
	as = B
	goto f
aA:
	aB = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aC = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bs = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < bs {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = bs + 1
aE:
	bt = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < bt {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = bt + 1
aF:
	bu = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bu {
		goto P
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bv
	if bv != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
P:
	bw = 2
	A = aC
	I = aB
	bx = b + 56
	goto aB
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	bG = m.Env.PyDict_Size(m, d)
	a = m.M
	bH = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bH {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bH + 1
aG:
	dH = m.Env.PyDict_Size(m, d)
	a = m.M
	if bG != dH {
		goto aj
	}
	bI = 0
	k = bI
	l = bI
aH:
	dI = m.Env.PyDict_Next(m, d, b+72, b+56, b+76)
	a = m.M
	if dI == 0 {
		goto aI
	}
	aD = *(*int32)(unsafe.Add(a, uint32(b)+56))
	bJ = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < bJ {
		g = aD
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = bJ + 1
	dJ = *(*int32)(unsafe.Add(a, uint32(b)+56))
	g = dJ
aJ:
	aE = *(*int32)(unsafe.Add(a, uint32(b)+76))
	bK = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < bK {
		f = aE
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = bK + 1
	dK = *(*int32)(unsafe.Add(a, uint32(b)+76))
	f = dK
aK:
	if l == 0 {
		goto s
	}
	bL = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bL {
		goto s
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bM
	if bM != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
s:
	if k == 0 {
		goto t
	}
	bN = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bN {
		goto t
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bO
	if bO != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
t:
	dL = *(*int32)(unsafe.Add(a, uint32(g)+4))
	dM = m.G10
	if dL != dM {
		goto aL
	}
	bP = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bP {
		n = g
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = bP + 1
	n = g
Q:
	dN = *(*int32)(unsafe.Add(a, uint32(f)+4))
	dO = m.G10
	if dN != dO {
		goto aM
	}
	bR = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bR {
		v = f
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = bR + 1
	v = f
R:
	d3 = m.Env.PyDict_SetItem(m, s, n, v)
	a = m.M
	if d3 != 0 {
		C = n
		D = v
		goto S
	}
	cu = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cu {
		goto T
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cv
	if cv != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
T:
	cw = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cw {
		goto U
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cx
	if cx != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
U:
	d4 = m.Env.PyDict_Size(m, d)
	a = m.M
	if bG == d4 {
		k = f
		l = g
		goto aH
	}
	d5 = m.G1
	d6 = m.G6
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	m.Env.PyErr_SetString(m, d7, d5+33398)
	a = m.M
aN:
	cy = 0
	C = cy
	D = cy
S:
	cz = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cz {
		goto V
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cA
	if cA != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
V:
	if f == 0 {
		Q = C
		R = D
		goto c
	}
	cB = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cB {
		Q = C
		R = D
		goto c
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cC
	if cC != 0 {
		Q = C
		R = D
		goto c
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	Q = C
	R = D
	goto c
aI:
	bT = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bT {
		goto W
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bU
	if bU != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
W:
	if l == 0 {
		goto u
	}
	bV = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bV {
		goto u
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bW
	if bW != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
u:
	if k == 0 {
		goto v
	}
	bX = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bX {
		goto v
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bY
	if bY != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
v:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = s
	dP = m.G1
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	ag = m.Env.PyObject_VectorcallMethod(m, dQ, b+56, int32(-2147483646), int32(0))
	a = m.M
	bZ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bZ {
		goto X
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = b0
	if b0 != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
X:
	b1 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < b1 {
		goto Y
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = b2
	if b2 != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
Y:
	if ag != 0 {
		goto aO
	}
	ak = 165
w:
	cs = m.G1
	Fn4649(m, cs+13889, ak, cs+1526)
	a = m.M
	ct = 0
	Y = ct
	Z = c
	aa = ct
	goto h
aL:
	bQ = m.Env.PyObject_Str(m, g)
	a = m.M
	if bQ == 0 {
		goto aN
	}
	n = bQ
	goto Q
aM:
	bS = m.Env.PyObject_Str(m, f)
	a = m.M
	if bS != 0 {
		v = bS
		goto R
	}
	C = n
	D = 0
	goto S
aO:
	b3 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < b3 {
		goto Z
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = b4
	if b4 != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
Z:
	b5 = m.G1
	dR = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[38])))
	aF = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[44])))
	dS = *(*int32)(unsafe.Add(a, uint32(aF)+12))
	J = m.Env.X_PyDict_GetItem_KnownHash(m, dR, aF, dS)
	a = m.M
	if J == 0 {
		goto aP
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < b6 {
		j = J
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = b6 + 1
	j = J
aa:
	b9 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < b9 {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = b9 + 1
aQ:
	aG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aG
	dW = m.G1
	dX = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	K = m.Env.PyObject_VectorcallMethod(m, dX, b+56, int32(-2147483647), aG)
	a = m.M
	ca = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ca {
		goto ab
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cb
	if cb != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ab:
	if K != 0 {
		goto aR
	}
	L = 0
	al = L
	am = L
	E = j
	an = aG
	ao = L
	ap = L
	aq = 166
	ar = c
	as = L
	goto f
aP:
	b7 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b7 == 0 {
		goto ac
	}
	dT = m.G15
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	dV = m.Env.PyErr_GivenExceptionMatches(m, b7, dU)
	a = m.M
	if dV != 0 {
		goto aS
	}
	ak = 166
	goto w
ac:
	b8 = Fn4652(m, aF)
	a = m.M
	if b8 != 0 {
		j = b8
		goto aa
	}
	ak = 166
	goto w
aS:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ac
aR:
	dY = *(*int32)(unsafe.Add(a, uint32(j)+4))
	dZ = m.G28
	if dY == dZ {
		goto aT
	}
	P = 0
	t = j
	ah = -2147483647
	ai = b + 60
x:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = K
	aj = Fn4644(m, t, ai, ah, 0)
	a = m.M
	Fn4624(m, P)
	a = m.M
	cg = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < cg {
		goto ad
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = ch
	if ch != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
ad:
	ci = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ci {
		goto ae
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cj
	if cj != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
ae:
	if aj != 0 {
		goto aU
	}
	ak = 166
	goto w
aT:
	N = *(*int32)(unsafe.Add(a, uint32(j)+8))
	O = *(*int32)(unsafe.Add(a, uint32(j)+12))
	cc = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < cc {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = cc + 1
aV:
	cd = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < cd {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = cd + 1
aW:
	aH = 2
	aI = b + 56
	ce = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ce {
		P = O
		t = N
		ah = aH
		ai = aI
		goto x
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cf
	if cf != 0 {
		P = O
		t = N
		ah = aH
		ai = aI
		goto x
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	P = O
	t = N
	ah = aH
	ai = aI
	goto x
aU:
	ck = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ck {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = ck + 1
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = e
	d0 = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(d0)+uint32(_consts[46])))
	if u != 0 {
		goto aY
	}
	cr = e
aZ:
	aJ = 0
	aK = aJ
	aL = cr
	aM = aJ
	aN = aJ
	aO = 167
	aP = aj
	goto G
aY:
	cl = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cl {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = cl + 1
a0:
	d1 = m.G1
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)+uint32(_consts[47])))
	cm = m.Env.PyObject_VectorcallMethod(m, d2, b+56, int32(-2147483647), u)
	a = m.M
	cn = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cn {
		goto af
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = co
	if co != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
af:
	cp = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cp {
		goto ag
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cq
	if cq != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
ag:
	if cm != 0 {
		Y = cm
		Z = c
		aa = aj
		goto h
	}
	cr = 0
	goto aZ
}
func Fn4810(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c6, b, aQ, c7, Y, aR, ap, aS, aq, aT, ar, c8, c9, as, aU, at int32
	var aV, Z, da, db, dc, au, dd, de, aW, av, aw, aX, df, aY, aZ, ax int32
	var y, z, dg, dh, di, dj, a0, h, a1, j, dk, dl, ay, a2, dm, a3 int32
	var a4, d, a5, dn, az, do, D, a6, a7, dp, dq, dr, a8, f, a9, ds int32
	var aA, dt, E, ba, bb, du, dv, dw, bc, k, dx, bd, dy, be, dz, dA int32
	var t, dB, dC, aB, aC, bf, bg, bh, bi, A, bj, u, bk, dD, dE, v int32
	var bl, F, bm, bn, bo, bp, bq, br, bs, bt, dF, dG, aD, aE, bu, bv int32
	var bw, bx, G, by, bz, B, bA, c, bB, bC, bD, bE, bF, bG, bH, dH int32
	var dI, bI, bJ, bK, aa, bL, dJ, bM, aF, g, ab, e, l, dK, dL, bN int32
	var dM, aG, bO, aH, bP, aI, bQ, aJ, bR, bS, dN, dO, dP, bT, bU, bV int32
	var dQ, aK, dR, H, bW, bX, dS, dT, dU, bY, i, bZ, b0, dV, dW, I int32
	var b1, b2, dX, dY, dZ, J, K, b3, b4, aL, aM, b5, b6, ac, o, w int32
	var ad, b7, L, b8, b9, ca, cb, cc, cd, aN, ce, cf, d0, x, cg, d1 int32
	var d2, ch, ci, cj, ck, cl, aO, ae, af, aP, cm, C, ag, cn, co, cp int32
	var d3, d4, d5, ah, cq, cr, cs, ct, N, O, P, cu, cv, cw, cx, cy int32
	var cz, cA, p, q, r, cB, Q, R, S, cC, cD, cE, cF, cG, cH, cI int32
	var cJ, cK, T, U, V, cL, cM, cN, cO, cP, cQ, cR, cS, cT, ai, aj int32
	var cU, n, s, cV, cW, ak, cX, cY, al, cZ, c0, W, am, d6, d7, d8 int32
	var an, c1, c2, ao, c3, c4, c5, X int32
	var d9 int64
	_, _ = dc, d8
	c6 = m.G0
	b = c6 - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	aQ = m.G1
	c7 = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c7
	d9 = *(*int64)(unsafe.Add(a, uint32(aQ)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = d9
	if l3 == 0 {
		goto x
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if Y < 0 {
		goto d
	}
	if Y == 0 {
		goto x
	}
	aR = l1 + l2<<2
	switch l2 {
	case 0:
		goto ac
	case 1:
		goto y
	case 2:
		goto ad
	default:
	}
ae:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	Z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = Z + 13869
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = Z + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = Z + 18628
	da = m.G13
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	dc = m.Env.PyErr_Format(m, db, Z+88888, b)
	a = m.M
e:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if ao == 0 {
		goto i
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < c3 {
		goto i
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = c4
	if c4 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
i:
	c5 = m.G1
	Fn4649(m, c5+13840, 173, c5+1526)
	a = m.M
	X = 0
f:
	m.G0 = b + 80
	return X
d:
	an = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if an == 0 {
		goto e
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < c1 {
		goto e
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = c2
	if c2 != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
	goto e
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = W
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	am = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = am + 13869
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = am + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = am + 18628
	d6 = m.G13
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	d8 = m.Env.PyErr_Format(m, d7, am+88888, b+32)
	a = m.M
	goto d
af:
	W = y + 2
	goto b
ag:
	W = y + 3
	goto b
g:
	h = *(*int32)(unsafe.Add(a, uint32(b)+60))
	a1 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < a1 {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = a1 + 1
ah:
	j = *(*int32)(unsafe.Add(a, uint32(b)+56))
	dk = *(*int32)(unsafe.Add(a, uint32(h)+4))
	dl = int32(*(*uint8)(unsafe.Add(a, uint32(dk)+87)))
	if dl&16 == 0 {
		d = h
		goto z
	}
	ay = m.Env.PyList_New(m, int32(1))
	a = m.M
	if ay != 0 {
		goto ai
	}
	ai = 175
	aj = h
j:
	cU = m.G1
	Fn4649(m, cU+13840, ai, cU+1526)
	a = m.M
	n = 0
	s = aj
c:
	cV = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cV {
		goto A
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cW
	if cW != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
A:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if ak == 0 {
		goto k
	}
	cX = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < cX {
		goto k
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = cY
	if cY != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
k:
	al = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if al == 0 {
		X = n
		goto f
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < cZ {
		X = n
		goto f
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = c0
	if c0 != 0 {
		X = n
		goto f
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
	X = n
	goto f
B:
	aW = (2 - l2) & 3
	if aW == 0 {
		ax = l2
		goto aj
	}
	av = l2
	aw = b + 56 + l2<<2
	aX = aW
ak:
	df = *(*int32)(unsafe.Add(a, uint32(aw)))
	if df == 0 {
		W = av
		goto b
	}
	aY = av + 1
	aZ = aX + -1
	if aZ != 0 {
		av = aY
		aw = aw + 4
		aX = aZ
		goto ak
	}
	ax = aY
aj:
	if uint32(l2+1) < 3 {
		goto g
	}
	y = ax
	z = b + 56 + ax<<2
al:
	dg = *(*int32)(unsafe.Add(a, uint32(z)))
	if dg == 0 {
		W = y
		goto b
	}
	dh = *(*int32)(unsafe.Add(a, uint32(z+4)))
	if dh != 0 {
		goto am
	}
	W = y + 1
	goto b
ac:
	au = 0
	dd = m.G1
	de = Fn4767(m, l3, aR, b+64, au, b+56, l2, Y, dd+13869, au)
	a = m.M
	if de < au {
		goto d
	}
	goto B
x:
	if l2 != 2 {
		goto ae
	}
	as = *(*int32)(unsafe.Add(a, uint32(l1)))
	aU = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < aU {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = aU + 1
an:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = as
	at = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aV = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < aV {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = aV + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = at
	goto g
y:
	aq = *(*int32)(unsafe.Add(a, uint32(l1)))
	aT = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < aT {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = aT + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aq
	ar = 0
	c8 = m.G1
	c9 = Fn4767(m, l3, aR, b+64, ar, b+56, l2, Y, c8+13869, ar)
	a = m.M
	if c9 < ar {
		goto d
	}
	if 1 < uint32(l2) {
		goto g
	}
	goto B
ad:
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aS = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < aS {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = aS + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ap
	goto y
am:
	di = *(*int32)(unsafe.Add(a, uint32(z+8)))
	if di == 0 {
		goto af
	}
	dj = *(*int32)(unsafe.Add(a, uint32(z+12)))
	if dj == 0 {
		goto ag
	}
	a0 = y + 4
	if a0 != 2 {
		y = a0
		z = z + 16
		goto al
	}
	goto g
z:
	a5 = m.G1
	dn = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[38])))
	az = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[42])))
	do = *(*int32)(unsafe.Add(a, uint32(az)+12))
	D = m.Env.X_PyDict_GetItem_KnownHash(m, dn, az, do)
	a = m.M
	if D == 0 {
		goto ar
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < a6 {
		f = D
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = a6 + 1
	f = D
C:
	a9 = m.G1
	ds = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[38])))
	aA = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[39])))
	dt = *(*int32)(unsafe.Add(a, uint32(aA)+12))
	E = m.Env.X_PyDict_GetItem_KnownHash(m, ds, aA, dt)
	a = m.M
	if E == 0 {
		goto as
	}
	ba = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ba {
		k = E
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = ba + 1
	k = E
D:
	dx = m.G1
	bd = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[40])))
	dy = *(*int32)(unsafe.Add(a, uint32(j)+4))
	be = *(*int32)(unsafe.Add(a, uint32(dy)+72))
	if be == 0 {
		goto at
	}
	dz = m.T0[be].(func(*base.Module, int32, int32) int32)(m, j, bd)
	a = m.M
	t = dz
au:
	if t != 0 {
		goto av
	}
	cJ = 0
	cK = k
aw:
	T = cJ
	U = cK
	V = 0
ax:
	cL = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cL {
		goto E
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cM
	if cM != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
E:
	if V == 0 {
		goto l
	}
	cN = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < cN {
		goto l
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = cO
	if cO != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
l:
	if U == 0 {
		goto m
	}
	cP = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < cP {
		goto m
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = cQ
	if cQ != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
m:
	if T == 0 {
		goto n
	}
	cR = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < cR {
		goto n
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = cS
	if cS != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
n:
	cT = m.G1
	Fn4649(m, cT+13840, 176, cT+1526)
	a = m.M
	n = 0
	s = d
	goto c
ai:
	a2 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < a2 {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = a2 + 1
ay:
	dm = *(*int32)(unsafe.Add(a, uint32(ay)+12))
	*(*int32)(unsafe.Add(a, uint32(dm))) = h
	a3 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < a3 {
		goto F
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = a4
	if a4 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
F:
	d = ay
	goto z
ar:
	a7 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a7 == 0 {
		goto G
	}
	dp = m.G15
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	dr = m.Env.PyErr_GivenExceptionMatches(m, a7, dq)
	a = m.M
	if dr != 0 {
		goto az
	}
	ai = 176
	aj = d
	goto j
G:
	a8 = Fn4652(m, az)
	a = m.M
	if a8 != 0 {
		f = a8
		goto C
	}
	ai = 176
	aj = d
	goto j
az:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto G
o:
	cI = 0
	cJ = cI
	cK = cI
	goto aw
as:
	bb = m.Env.PyErr_Occurred(m)
	a = m.M
	if bb == 0 {
		goto aA
	}
	du = m.G15
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	dw = m.Env.PyErr_GivenExceptionMatches(m, bb, dv)
	a = m.M
	if dw == 0 {
		goto o
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aA:
	bc = Fn4652(m, aA)
	a = m.M
	if bc == 0 {
		goto o
	}
	k = bc
	goto D
at:
	dA = m.Env.PyObject_GetAttr(m, j, bd)
	a = m.M
	t = dA
	goto au
av:
	dB = *(*int32)(unsafe.Add(a, uint32(k)+4))
	dC = m.G28
	if dB == dC {
		goto aB
	}
	A = k
	bj = b + 68
	u = 0
	bk = -2147483647
aC:
	dD = m.G11
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = dD
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = u
	dE = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[41])))
	if v == 0 {
		T = t
		U = A
		V = u
		goto ax
	}
	bl = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bl {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = bl + 1
aD:
	F = m.Env.PyObject_Vectorcall(m, A, bj, bk, v)
	a = m.M
	if u == 0 {
		goto p
	}
	bm = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bm {
		goto p
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bn
	if bn != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
p:
	bo = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bo {
		goto H
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bp
	if bp != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
H:
	bq = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bq {
		goto I
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = br
	if br != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
I:
	bs = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bs {
		goto J
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bt
	if bt != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
J:
	if F == 0 {
		goto o
	}
	dF = *(*int32)(unsafe.Add(a, uint32(f)+4))
	dG = m.G28
	if dF == dG {
		goto aE
	}
	G = f
	by = -2147483647
	bz = b + 68
	B = 0
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = B
	bA = 0
	c = Fn4644(m, G, bz, by, bA)
	a = m.M
	if B == bA {
		goto q
	}
	bB = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bB {
		goto q
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bC
	if bC != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
q:
	bD = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bD {
		goto K
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bE
	if bE != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
K:
	bF = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bF {
		goto L
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bG
	if bG != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
L:
	if c != 0 {
		goto aG
	}
	ai = 176
	aj = d
	goto j
aB:
	aB = *(*int32)(unsafe.Add(a, uint32(k)+8))
	aC = *(*int32)(unsafe.Add(a, uint32(k)+12))
	bf = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < bf {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = bf + 1
aH:
	bg = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < bg {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = bg + 1
aI:
	bh = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bh {
		goto M
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bi
	if bi != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
M:
	A = aB
	bj = b + 64
	u = aC
	bk = 2
	goto aC
aE:
	aD = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aE = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bu = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < bu {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = bu + 1
aJ:
	bv = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < bv {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = bv + 1
aK:
	bw = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bw {
		goto N
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bx
	if bx != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
N:
	G = aD
	by = 2
	bz = b + 64
	B = aE
	goto aF
aG:
	bH = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dH = m.G20
	if bH == dH {
		goto aL
	}
	dI = m.G21
	if bH != dI {
		goto aM
	}
aL:
	bI = 0
	bJ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bJ {
		aF = bI
		g = d
		ab = bI
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bJ + 1
	bK = 0
	aF = bK
	g = d
	ab = bK
O:
	e = 0
	l = aF
r:
	if ab != 0 {
		goto aN
	}
	dK = *(*int32)(unsafe.Add(a, uint32(g)+4))
	dL = m.G20
	bN = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if dK != dL {
		goto aO
	}
	if bN <= l {
		goto h
	}
	dM = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aG = *(*int32)(unsafe.Add(a, uint32(dM+l<<2)))
	bO = *(*int32)(unsafe.Add(a, uint32(aG)))
	if bO < 1073741824 {
		aI = aG
		bQ = bO
		goto P
	}
	aJ = aG
Q:
	C = aJ
	ag = l + 1
aP:
	if e == 0 {
		goto s
	}
	cn = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cn {
		goto s
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = co
	if co != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
s:
	cp = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cp {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cp + 1
aQ:
	d3 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = d3
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = C
	d4 = m.G1
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[50])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	ah = m.Env.PyObject_VectorcallMethod(m, d5, b+64, int32(-2147483645), int32(0))
	a = m.M
	cq = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cq {
		goto R
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cr
	if cr != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
R:
	if ah != 0 {
		goto aR
	}
	N = C
	O = 178
	P = g
S:
	cu = *(*int32)(unsafe.Add(a, uint32(P)))
	if cu <= 1073741823 {
		goto aS
	}
	p = N
	q = 0
	r = O
a:
	cB = m.G1
	Fn4649(m, cB+13840, r, cB+1526)
	a = m.M
	Q = 0
	R = p
	S = q
aT:
	cC = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cC {
		goto T
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cD
	if cD != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
T:
	if R == 0 {
		goto t
	}
	cE = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < cE {
		goto t
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = cF
	if cF != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
t:
	if S == 0 {
		n = Q
		s = d
		goto c
	}
	cG = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cG {
		n = Q
		s = d
		goto c
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = cH
	if cH != 0 {
		n = Q
		s = d
		goto c
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	n = Q
	s = d
	goto c
U:
	m.Env.X_Py_Dealloc(m, cA)
	a = m.M
	p = cx
	q = cy
	r = cz
	goto a
aM:
	aa = m.Env.PyObject_GetIter(m, d)
	a = m.M
	if aa == 0 {
		bL = 0
		p = bL
		q = bL
		r = 177
		goto a
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	bM = *(*int32)(unsafe.Add(a, uint32(dJ)+112))
	if bM != 0 {
		aF = -1
		g = aa
		ab = bM
		goto O
	}
	N = 0
	O = 177
	P = aa
	goto S
h:
	bT = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bT {
		goto V
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bU
	if bU != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
V:
	bV = m.G1
	dQ = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[38])))
	aK = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[44])))
	dR = *(*int32)(unsafe.Add(a, uint32(aK)+12))
	H = m.Env.X_PyDict_GetItem_KnownHash(m, dQ, aK, dR)
	a = m.M
	if H == 0 {
		goto aU
	}
	bW = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bW {
		i = H
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = bW + 1
	i = H
W:
	bZ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bZ {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bZ + 1
aV:
	b0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = b0
	dV = m.G1
	dW = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	I = m.Env.PyObject_VectorcallMethod(m, dW, b+64, int32(-2147483647), b0)
	a = m.M
	b1 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < b1 {
		goto X
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = b2
	if b2 != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
X:
	if I != 0 {
		goto aW
	}
	dX = *(*int32)(unsafe.Add(a, uint32(i)))
	aO = dX
	ae = 0
	af = 179
	aP = i
aX:
	if 1073741823 < aO {
		p = e
		q = ae
		r = af
		goto a
	}
	cm = aO + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = cm
	if cm == 0 {
		cx = e
		cy = ae
		cz = af
		cA = aP
		goto U
	}
	p = e
	q = ae
	r = af
	goto a
aN:
	bR = m.T0[ab].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	if bR != 0 {
		C = bR
		ag = l
		goto aP
	}
	bS = m.Env.PyErr_Occurred(m)
	a = m.M
	if bS == 0 {
		goto h
	}
	dN = m.G37
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	dP = Fn4684(m, bS, dO)
	a = m.M
	if dP != 0 {
		goto aY
	}
	N = e
	O = 177
	P = g
	goto S
P:
	*(*int32)(unsafe.Add(a, uint32(aI))) = bQ + 1
	aJ = aI
	goto Q
aO:
	if bN <= l {
		goto h
	}
	aH = *(*int32)(unsafe.Add(a, uint32(g+16+l<<2)))
	bP = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < bP {
		aJ = aH
		goto Q
	}
	aI = aH
	bQ = bP
	goto P
aY:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto h
u:
	p = e
	q = 0
	r = 179
	goto a
aU:
	bX = m.Env.PyErr_Occurred(m)
	a = m.M
	if bX == 0 {
		goto aZ
	}
	dS = m.G15
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	dU = m.Env.PyErr_GivenExceptionMatches(m, bX, dT)
	a = m.M
	if dU == 0 {
		goto u
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aZ:
	bY = Fn4652(m, aK)
	a = m.M
	if bY == 0 {
		goto u
	}
	i = bY
	goto W
aW:
	dY = *(*int32)(unsafe.Add(a, uint32(i)+4))
	dZ = m.G28
	if dY == dZ {
		goto a0
	}
	ac = -2147483647
	o = 0
	w = i
	ad = b + 68
v:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = o
	b7 = 0
	L = Fn4644(m, w, ad, ac, b7)
	a = m.M
	if o == b7 {
		goto w
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < b8 {
		goto w
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = b9
	if b9 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
w:
	ca = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ca {
		goto Y
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = cb
	if cb != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
Y:
	cc = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cc {
		goto Z
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cd
	if cd != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
Z:
	if L == 0 {
		goto u
	}
	aN = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aN {
		cf = aN
		goto a1
	}
	ce = aN + 1
	*(*int32)(unsafe.Add(a, uint32(j))) = ce
	cf = ce
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = j
	d0 = m.G1
	x = *(*int32)(unsafe.Add(a, uint32(d0)+uint32(_consts[46])))
	if x == 0 {
		goto a2
	}
	cg = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cg {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = cg + 1
a3:
	d1 = m.G1
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)+uint32(_consts[47])))
	ch = m.Env.PyObject_VectorcallMethod(m, d2, b+64, int32(-2147483647), x)
	a = m.M
	ci = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ci {
		goto aa
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cj
	if cj != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
aa:
	ck = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ck {
		goto ab
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cl
	if cl != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
ab:
	if ch != 0 {
		Q = ch
		R = e
		S = L
		goto aT
	}
	p = e
	q = L
	r = 180
	goto a
a0:
	J = *(*int32)(unsafe.Add(a, uint32(i)+8))
	K = *(*int32)(unsafe.Add(a, uint32(i)+12))
	b3 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < b3 {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = b3 + 1
a4:
	b4 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < b4 {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = b4 + 1
a5:
	aL = 2
	aM = b + 64
	b5 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < b5 {
		ac = aL
		o = K
		w = J
		ad = aM
		goto v
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = b6
	if b6 != 0 {
		ac = aL
		o = K
		w = J
		ad = aM
		goto v
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	ac = aL
	o = K
	w = J
	ad = aM
	goto v
a2:
	aO = cf
	ae = L
	af = 180
	aP = j
	goto aX
aR:
	cs = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cs {
		e = C
		l = ag
		goto r
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = ct
	if ct != 0 {
		e = C
		l = ag
		goto r
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
	e = C
	l = ag
	goto r
aS:
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = cv
	cw = 0
	if cv != 0 {
		p = N
		q = cw
		r = O
		goto a
	}
	cx = N
	cy = cw
	cz = O
	cA = P
	goto U
}
func Fn4892(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(b))) = B + 68419
	df = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto X
	}
	bb = B + 4318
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
	bd = B + 18628
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bd
	dg = m.G13
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	di = m.Env.PyErr_Format(m, dh, B+88888, b)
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
	Fn4649(m, bk+64009, 529, bk+1526)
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
	Fn4649(m, cL+64009, L, cL+1526)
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
	cY = Fn4767(m, l3, l1+l2<<2, b+64, al, b+96, l2, ag, cX+68419, al)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = O + 68419
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = O + 5029
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = O + 89434
	c6 = m.G13
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	c8 = m.Env.PyErr_Format(m, c7, O+88888, b+32)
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
	bb = B + 5029
	goto Y
Z:
	bc = 1
	goto aa
ab:
	bd = B + 89434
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
	dt = m.G50
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	Fn4683(m, du, ds, br)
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
	d0 = m.G50
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	Fn4683(m, d1, dZ, cc)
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
	dy = m.G50
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	Fn4683(m, dz, dx, bs)
	a = m.M
	g = bs
	h = 538
	goto a
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	bu = *(*int32)(unsafe.Add(a, uint32(i)+4))
	dA = m.G9
	dB = m.G1
	if bu == dA {
		goto aF
	}
	bv = *(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[59])))
	dC = m.G22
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
	dG = Fn4806(m, l, az, b+124, b+120, b+116, aA)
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
	dD = m.G21
	if bA == dD {
		ax = t
		ay = av
		goto x
	}
	dE = m.G20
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
	Fn4624(m, p)
	a = m.M
	Fn4624(m, o)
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
	d7 = m.G9
	d8 = m.G1
	ci = *(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[63])))
	if ch == d7 {
		goto aW
	}
	d9 = m.G22
	if ch != d9 {
		goto aX
	}
aW:
	ea = Fn4772(m, k, ci)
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
	ed = m.G20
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
func Fn5821(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c0, b, ah, c1, ai, aj, aP, ak, aQ, al, aR, am, aS, c2, c3, aT int32
	var c4, aU, c5, aV, Q, aW, c6, aX, c7, aY, R, c8, an, c9, ao, S int32
	var aZ, a0, T, a1, ap, aq, ar, a2, as, a3, da, a4, db, a5, at, dc int32
	var a6, dd, a7, D, de, a8, a9, df, dg, dh, y, f, ba, c, au, di int32
	var bb, dj, bc, dk, dl, bd, be, dm, bf, dn, bg, do, dp, bh, av, v int32
	var dq, bi, dr, bj, ds, dt, bk, bl, bm, bn, e, bo, bp, du, aw, dv int32
	var E, bq, br, dw, dx, dy, bs, ax, F, dz, bt, dA, bu, dB, dC, w int32
	var ay, bv, dD, bw, bx, by, bz, bA, dE, az, dF, G, bB, bC, dG, dH int32
	var dI, bD, aA, H, dJ, bE, dK, bF, dL, dM, x, bG, dN, bH, bI, bJ int32
	var bK, bL, dO, bM, dP, bN, dQ, dR, bO, bP, bQ, bR, dS, bS, bT, dT int32
	var dU, dV, bU, dW, bV, bW, aB, q, bX, bY, dX, dY, aC, bZ, b0, dZ int32
	var z, b1, d, U, aD, g, h, d0, d1, d2, d3, d4, aE, b2, d5, b3 int32
	var aF, b4, d6, b5, b6, d7, aG, d8, aH, b7, d9, aI, ea, eb, aJ, b8 int32
	var b9, aK, ca, ec, V, cb, cc, i, ed, ee, cd, aL, ce, aM, cf, cg int32
	var ch, ci, ef, aN, cj, ck, aO, cl, cm, cn, eg, eh, I, co, cp, cq int32
	var cr, J, K, cs, ct, cu, cv, n, o, p, r, s, t, u, cw, cx int32
	var j, k, l, W, cy, cz, L, N, O, X, cA, cB, cC, A, B, C int32
	var cD, cE, cF, cG, Y, cH, cI, Z, cJ, cK, aa, cL, cM, ab, cN, cO int32
	var cP, ac, ei, ej, ek, ad, cQ, cR, ae, cS, cT, af, cU, cV, ag, cW int32
	var cX, cY, P int32
	var cZ, el, em int64
	_, _, _ = de, dh, ek
	c0 = m.G0
	b = c0 - 128
	m.G0 = b
	cZ = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cZ
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cZ
	ah = m.G1
	c1 = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c1
	el = *(*int64)(unsafe.Add(a, uint32(ah)+uint32(_consts[65])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = el
	em = *(*int64)(unsafe.Add(a, uint32(ah)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = em
	if l3 == 0 {
		goto z
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ai < 0 {
		goto j
	}
	if ai == 0 {
		goto z
	}
	switch l2 {
	case 0:
		goto A
	case 1:
		goto B
	case 2:
		goto C
	case 3:
		goto D
	case 4:
		goto X
	default:
	}
Y:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	D = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = D + 68419
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = D + 18628
	de = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto Z
	}
	a8 = D + 4318
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = a8
	if l2 < 2 {
		goto ab
	}
	a9 = 4
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = a9
	df = m.G13
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	dh = m.Env.PyErr_Format(m, dg, D+88888, b)
	a = m.M
e:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if ae == 0 {
		goto k
	}
	cS = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cS {
		goto k
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = cT
	if cT != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
k:
	af = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if af == 0 {
		goto l
	}
	cU = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < cU {
		goto l
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = cV
	if cV != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
l:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if ag == 0 {
		goto m
	}
	cW = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cW {
		goto m
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = cX
	if cX != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
m:
	cY = m.G1
	Fn5721(m, cY+67166, 19, cY+1313)
	a = m.M
	P = 0
f:
	m.G0 = b + 128
	return P
j:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if ad == 0 {
		goto e
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cQ {
		goto e
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = cR
	if cR != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
	goto e
E:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = cP
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	ac = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ac + 68419
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ac + 5029
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ac + 18628
	ei = m.G13
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	ek = m.Env.PyErr_Format(m, ej, ac+88888, b+32)
	a = m.M
	goto j
c:
	ba = *(*int32)(unsafe.Add(a, uint32(b)+100))
	c = *(*int32)(unsafe.Add(a, uint32(b)+96))
	au = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = au
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = au
	di = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[67])))
	dj = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bc = *(*int32)(unsafe.Add(a, uint32(dj)+76))
	if bc == au {
		goto ad
	}
	dk = m.T0[bc].(func(*base.Module, int32, int32, int32) int32)(m, c, bb, ba)
	a = m.M
	bd = dk
ae:
	be = 0
	if be <= bd {
		goto af
	}
	j = be
	k = 0
	l = 25
b:
	W = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if W == 0 {
		L = j
		N = k
		O = l
		goto g
	}
	cy = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cy {
		L = j
		N = k
		O = l
		goto g
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = cz
	if cz != 0 {
		L = j
		N = k
		O = l
		goto g
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
	L = j
	N = k
	O = l
g:
	X = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if X == 0 {
		goto n
	}
	cA = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cA {
		goto n
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = cB
	if cB != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
n:
	cC = m.G1
	Fn5721(m, cC+67166, O, cC+1313)
	a = m.M
	A = L
	B = 0
	C = N
F:
	if A == 0 {
		goto o
	}
	cD = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cD {
		goto o
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = cE
	if cE != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
o:
	if C == 0 {
		goto p
	}
	cF = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < cF {
		goto p
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = cG
	if cG != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
p:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if Y == 0 {
		goto q
	}
	cH = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cH {
		goto q
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = cI
	if cI != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
q:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if Z == 0 {
		goto r
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cJ {
		goto r
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = cK
	if cK != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
r:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aa == 0 {
		goto s
	}
	cL = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cL {
		goto s
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = cM
	if cM != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
s:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if ab == 0 {
		P = B
		goto f
	}
	cN = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cN {
		P = B
		goto f
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = cO
	if cO != 0 {
		P = B
		goto f
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
	P = B
	goto f
z:
	ao = 0
	switch l2 + -2 {
	case 0:
		ap = ao
		aq = ao
		goto G
	case 1:
		a0 = ao
		goto H
	case 2:
		goto ag
	default:
		goto Y
	}
A:
	c2 = m.G1
	c3 = Fn5822(m, l3, l1+l2<<2, b+64, b+96, l2, ai, c2+68419)
	a = m.M
	if c3 < 0 {
		goto j
	}
	aT = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aT != 0 {
		Q = aT
		goto ah
	}
	c4 = m.G5
	aU = *(*int32)(unsafe.Add(a, uint32(c4)))
	if 1073741823 < aU {
		goto ai
	}
	c5 = m.G5
	*(*int32)(unsafe.Add(a, uint32(c5))) = aU + 1
ai:
	aV = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aV
	Q = aV
ah:
	aW = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aW != 0 {
		R = aW
		goto aj
	}
	c6 = m.G12
	aX = *(*int32)(unsafe.Add(a, uint32(c6)))
	if 1073741823 < aX {
		goto ak
	}
	c7 = m.G12
	*(*int32)(unsafe.Add(a, uint32(c7))) = aX + 1
ak:
	aY = m.G12
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aY
	R = aY
aj:
	if 1 < uint32(l2) {
		y = R
		f = Q
		goto c
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(b+96+l2<<2)))
	if c8 == 0 {
		cP = l2
		goto E
	}
	an = l2 + 1
	if an == 2 {
		y = R
		f = Q
		goto c
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(b+96+an<<2)))
	if c9 == 0 {
		cP = an
		goto E
	}
	y = R
	f = Q
	goto c
B:
	am = *(*int32)(unsafe.Add(a, uint32(l1)))
	aS = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < aS {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = aS + 1
al:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = am
	goto A
C:
	al = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aR = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < aR {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = aR + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = al
	goto B
D:
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aQ = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < aQ {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = aQ + 1
an:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ak
	goto C
X:
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aP = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < aP {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = aP + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aj
	goto D
G:
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a2 = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < a2 {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = a2 + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ar
	as = *(*int32)(unsafe.Add(a, uint32(l1)))
	a3 = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < a3 {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = a3 + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = as
	if aq != 0 {
		at = aq
		goto ar
	}
	da = m.G5
	a4 = *(*int32)(unsafe.Add(a, uint32(da)))
	if 1073741823 < a4 {
		goto as
	}
	db = m.G5
	*(*int32)(unsafe.Add(a, uint32(db))) = a4 + 1
as:
	a5 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = a5
	at = a5
ar:
	if ap != 0 {
		y = ap
		f = at
		goto c
	}
	dc = m.G12
	a6 = *(*int32)(unsafe.Add(a, uint32(dc)))
	if 1073741823 < a6 {
		goto at
	}
	dd = m.G12
	*(*int32)(unsafe.Add(a, uint32(dd))) = a6 + 1
at:
	a7 = m.G12
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = a7
	y = a7
	f = at
	goto c
H:
	T = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	a1 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < a1 {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = a1 + 1
au:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = T
	ap = a0
	aq = T
	goto G
ag:
	S = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aZ = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < aZ {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = aZ + 1
av:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = S
	a0 = S
	goto H
Z:
	a8 = D + 5029
	goto aa
ab:
	a9 = 2
	goto ac
ad:
	dl = m.Env.PyObject_SetAttr(m, c, bb, ba)
	a = m.M
	bd = dl
	goto ae
af:
	dm = m.G1
	bf = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[68])))
	dn = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bg = *(*int32)(unsafe.Add(a, uint32(dn)+76))
	if bg == 0 {
		goto aw
	}
	do = m.T0[bg].(func(*base.Module, int32, int32, int32) int32)(m, c, bf, y)
	a = m.M
	bh = do
ax:
	av = 0
	if av <= bh {
		goto ay
	}
	j = av
	k = 0
	l = 26
	goto b
aw:
	dp = m.Env.PyObject_SetAttr(m, c, bf, y)
	a = m.M
	bh = dp
	goto ax
ay:
	v = m.Env.PyDict_New(m)
	a = m.M
	if v == 0 {
		j = av
		k = 0
		l = 27
		goto b
	}
	dq = m.G1
	bi = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[69])))
	dr = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bj = *(*int32)(unsafe.Add(a, uint32(dr)+76))
	if bj == 0 {
		goto az
	}
	ds = m.T0[bj].(func(*base.Module, int32, int32, int32) int32)(m, c, bi, v)
	a = m.M
	bk = ds
aA:
	bl = 0
	if bl <= bk {
		goto aB
	}
	n = bl
	o = v
	p = 27
a:
	r = n
	s = o
	t = 0
	u = p
d:
	cw = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cw {
		j = r
		k = t
		l = u
		goto b
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cx
	if cx != 0 {
		j = r
		k = t
		l = u
		goto b
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	j = r
	k = t
	l = u
	goto b
az:
	dt = m.Env.PyObject_SetAttr(m, c, bi, v)
	a = m.M
	bk = dt
	goto aA
aB:
	bm = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bm {
		goto I
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bn
	if bn != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
I:
	e = m.Env.PyDict_New(m)
	a = m.M
	if e == 0 {
		bo = 0
		j = bo
		k = bo
		l = 29
		goto b
	}
	bp = m.G1
	du = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[70])))
	aw = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[71])))
	dv = *(*int32)(unsafe.Add(a, uint32(aw)+12))
	E = m.Env.X_PyDict_GetItem_KnownHash(m, du, aw, dv)
	a = m.M
	if E == 0 {
		goto aC
	}
	bq = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bq {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = bq + 1
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = E
	F = E
aE:
	dz = m.G1
	bt = *(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[72])))
	dA = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bu = *(*int32)(unsafe.Add(a, uint32(dA)+72))
	if bu == 0 {
		goto aF
	}
	dB = m.T0[bu].(func(*base.Module, int32, int32) int32)(m, c, bt)
	a = m.M
	w = dB
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = w
	ay = 29
	if w != 0 {
		goto aH
	}
	n = 0
	o = e
	p = ay
	goto a
aC:
	br = m.Env.PyErr_Occurred(m)
	a = m.M
	if br == 0 {
		goto J
	}
	dw = m.G15
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	dy = m.Env.PyErr_GivenExceptionMatches(m, br, dx)
	a = m.M
	if dy != 0 {
		goto aI
	}
	bs = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bs
	n = bs
	o = e
	p = 29
	goto a
J:
	ax = Fn5763(m, aw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ax
	if ax != 0 {
		F = ax
		goto aE
	}
	n = 0
	o = e
	p = 29
	goto a
aI:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto J
aF:
	dC = m.Env.PyObject_GetAttr(m, c, bt)
	a = m.M
	w = dC
	goto aG
aH:
	bv = 0
	dD = m.Env.PyDict_SetItem(m, e, F, w)
	a = m.M
	if dD < bv {
		n = bv
		o = e
		p = ay
		goto a
	}
	bw = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bw {
		goto K
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bx
	if bx != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
K:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	by = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < by {
		goto L
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bz
	if bz != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
L:
	bA = m.G1
	dE = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[70])))
	az = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[73])))
	dF = *(*int32)(unsafe.Add(a, uint32(az)+12))
	G = m.Env.X_PyDict_GetItem_KnownHash(m, dE, az, dF)
	a = m.M
	if G == 0 {
		goto aJ
	}
	bB = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bB {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = bB + 1
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = G
	H = G
aL:
	dJ = m.G1
	bE = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[74])))
	dK = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bF = *(*int32)(unsafe.Add(a, uint32(dK)+72))
	if bF == 0 {
		goto aM
	}
	dL = m.T0[bF].(func(*base.Module, int32, int32) int32)(m, c, bE)
	a = m.M
	x = dL
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = x
	if x == 0 {
		goto M
	}
	bG = 0
	dN = m.Env.PyDict_SetItem(m, e, H, x)
	a = m.M
	if dN < bG {
		n = bG
		o = e
		p = ay
		goto a
	}
	bH = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bH {
		goto N
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bI
	if bI != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
N:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	bJ = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bJ {
		goto O
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bK
	if bK != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
O:
	bL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bL
	dO = m.G1
	bM = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[75])))
	dP = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bN = *(*int32)(unsafe.Add(a, uint32(dP)+76))
	if bN == bL {
		goto aO
	}
	dQ = m.T0[bN].(func(*base.Module, int32, int32, int32) int32)(m, c, bM, e)
	a = m.M
	bO = dQ
aP:
	bP = 0
	if bP <= bO {
		goto aQ
	}
	n = bP
	o = e
	p = 28
	goto a
M:
	n = 0
	o = e
	p = 30
	goto a
aJ:
	bC = m.Env.PyErr_Occurred(m)
	a = m.M
	if bC == 0 {
		goto P
	}
	dG = m.G15
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	dI = m.Env.PyErr_GivenExceptionMatches(m, bC, dH)
	a = m.M
	if dI != 0 {
		goto aR
	}
	bD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bD
	n = bD
	o = e
	p = 30
	goto a
P:
	aA = Fn5763(m, az)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aA
	if aA == 0 {
		goto M
	}
	H = aA
	goto aL
aR:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto P
aM:
	dM = m.Env.PyObject_GetAttr(m, c, bE)
	a = m.M
	x = dM
	goto aN
aO:
	dR = m.Env.PyObject_SetAttr(m, c, bM, e)
	a = m.M
	bO = dR
	goto aP
aQ:
	bQ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bQ {
		goto Q
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bR
	if bR != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
Q:
	dS = m.G5
	if f != dS {
		goto aS
	}
	bS = 0
	J = bS
	K = bS
t:
	cs = m.G5
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < ct {
		A = J
		B = cs
		C = K
		goto F
	}
	cu = m.G5
	*(*int32)(unsafe.Add(a, uint32(cu))) = ct + 1
	A = J
	B = cu
	C = K
	goto F
R:
	L = 0
	N = cv
	O = 33
	goto g
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 0
	bT = *(*int32)(unsafe.Add(a, uint32(f)+4))
	dT = m.G22
	dU = m.G9
	dV = m.G1
	bU = base.B2i32(bT != dU) & base.B2i32(bT != dT)
	if bU != 0 {
		goto aT
	}
	dW = m.Env.PyDict_Size(m, f)
	a = m.M
	bV = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bV {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = bV + 1
aU:
	d = f
	U = dW
u:
	aD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aD
	g = aD
	h = aD
aV:
	if bU != 0 {
		goto aW
	}
	d0 = m.Env.PyDict_Size(m, d)
	a = m.M
	if U == d0 {
		goto aX
	}
	d1 = m.G1
	d2 = m.G6
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	m.Env.PyErr_SetString(m, d3, d1+33398)
	a = m.M
	V = -1
v:
	switch V + 1 {
	case 0:
		r = g
		s = d
		t = h
		u = 33
		goto d
	case 1:
		goto w
	default:
	}
S:
	aN = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if g == 0 {
		goto x
	}
	cj = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cj {
		goto x
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ck
	if ck != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
x:
	aO = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if h == 0 {
		goto y
	}
	cl = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cl {
		goto y
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cm
	if cm != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
y:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = c
	cn = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cn {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cn + 1
aY:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aO
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aN
	eg = m.G1
	eh = *(*int32)(unsafe.Add(a, uint32(eg)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	I = m.Env.PyObject_VectorcallMethod(m, eh, b+64, int32(-2147483645), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = I
	co = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < co {
		goto T
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cp
	if cp != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
T:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	if I != 0 {
		goto aZ
	}
	r = aN
	s = d
	t = aO
	u = 34
	goto d
aT:
	bW = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[77])))
	if bW == 0 {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f
	aB = 0
	q = m.Env.PyObject_VectorcallMethod(m, bW, b+64, int32(-2147483647), aB)
	a = m.M
	if q != 0 {
		goto a1
	}
	bX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bX
	cv = bX
	goto R
h:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = z
	b1 = 0
	if z == b1 {
		cv = b1
		goto R
	}
	d = z
	U = 0
	goto u
a0:
	dZ = m.Env.PyObject_GetIter(m, f)
	a = m.M
	z = dZ
	goto h
a1:
	bY = *(*int32)(unsafe.Add(a, uint32(q)+4))
	dX = m.G21
	if bY == dX {
		d = q
		U = aB
		goto u
	}
	dY = m.G20
	if bY == dY {
		d = q
		U = aB
		goto u
	}
	aC = m.Env.PyObject_GetIter(m, q)
	a = m.M
	bZ = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bZ {
		z = aC
		goto h
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = b0
	if b0 != 0 {
		z = aC
		goto h
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	z = aC
	goto h
i:
	ed = *(*int32)(unsafe.Add(a, uint32(i)+4))
	ee = int32(*(*uint8)(unsafe.Add(a, uint32(ed)+87)))
	if ee&4 == 0 {
		goto a2
	}
	cd = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if cd != 2 {
		goto a3
	}
	aL = *(*int32)(unsafe.Add(a, uint32(i)+16))
	ce = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < ce {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = ce + 1
a4:
	aM = *(*int32)(unsafe.Add(a, uint32(i)+20))
	cf = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < cf {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = cf + 1
a5:
	cg = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cg {
		goto U
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ch
	if ch != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
U:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aM
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aL
	goto S
w:
	cb = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cb {
		J = g
		K = h
		goto t
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cc
	if cc != 0 {
		J = g
		K = h
		goto t
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	J = g
	K = h
	goto t
aW:
	b6 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	d7 = m.G21
	if b6 != d7 {
		goto a6
	}
	aG = *(*int32)(unsafe.Add(a, uint32(b)+112))
	d8 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if d8 <= aG {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aG + 1
	aH = *(*int32)(unsafe.Add(a, uint32(d+16+aG<<2)))
	b7 = *(*int32)(unsafe.Add(a, uint32(aH)))
	if b7 < 1073741824 {
		b9 = b7
		aK = aH
		goto V
	}
	i = aH
	goto i
aX:
	d4 = m.Env.PyDict_Next(m, d, b+112, b+64, b+124)
	a = m.M
	if d4 == 0 {
		V = 0
		goto v
	}
	aE = *(*int32)(unsafe.Add(a, uint32(b)+64))
	b2 = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < b2 {
		b3 = aE
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = b2 + 1
	d5 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	b3 = d5
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = b3
	aF = *(*int32)(unsafe.Add(a, uint32(b)+124))
	b4 = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < b4 {
		b5 = aF
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = b4 + 1
	d6 = *(*int32)(unsafe.Add(a, uint32(b)+124))
	b5 = d6
a8:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = b5
	V = 1
	goto v
a9:
	ca = m.Env.PyIter_Next(m, d)
	a = m.M
	if ca != 0 {
		i = ca
		goto i
	}
	ec = Fn5823(m)
	a = m.M
	V = ec
	goto v
V:
	*(*int32)(unsafe.Add(a, uint32(aK))) = b9 + 1
	i = aK
	goto i
a6:
	d9 = m.G20
	if b6 != d9 {
		goto a9
	}
	aI = *(*int32)(unsafe.Add(a, uint32(b)+112))
	ea = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if ea <= aI {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aI + 1
	eb = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aJ = *(*int32)(unsafe.Add(a, uint32(eb+aI<<2)))
	b8 = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741824 <= b8 {
		i = aJ
		goto i
	}
	b9 = b8
	aK = aJ
	goto V
a2:
	ef = Fn5825(m, i, b+120, b+116)
	a = m.M
	if ef == 0 {
		goto S
	}
	r = g
	s = d
	t = h
	u = 33
	goto d
a3:
	ci = 33
	if cd < 0 {
		r = g
		s = d
		t = h
		u = ci
		goto d
	}
	Fn5824(m, i)
	a = m.M
	r = g
	s = d
	t = h
	u = ci
	goto d
aZ:
	cq = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < cq {
		goto W
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = cr
	if cr != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
W:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	g = aN
	h = aO
	goto aV
}
func Fn7669(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var br, b, p, bs, I, J, ac, K, ad, L, ae, N, af, O, ag, P int32
	var ah, bt, bu, ai, bv, aj, bw, ak, i, al, bx, am, by, an, j, ao int32
	var bz, q, ap, k, bA, Q, bB, R, bC, g, r, aq, ar, s, as, at int32
	var au, t, av, S, T, U, V, aw, W, ax, X, ay, bD, az, bE, aA int32
	var Y, bF, aB, bG, aC, Z, bH, u, aD, l, bI, aE, aF, bJ, bK, bL int32
	var d, e, f, bM, aG, aH, aI, c, bN, aJ, bO, bP, aK, aL, bQ, aM int32
	var bR, aN, bS, bT, aO, bU, aP, bV, aQ, bW, bX, aR, bY, aS, bZ, aT int32
	var b0, b1, aU, b2, aV, b3, aW, b4, b5, aX, aY, aZ, a0, n, a1, h int32
	var v, a2, a3, w, a4, a5, x, a6, a7, y, a8, a9, z, ba, bb, A int32
	var bc, bd, aa, B, b6, b7, b8, C, be, bf, D, bg, bh, E, bi, bj int32
	var F, bk, bl, G, bm, bn, H, bo, bp, bq, o int32
	var ab, b9, ca, cb int64
	_, _, _ = bI, bL, b8
	br = m.G0
	b = br - 128
	m.G0 = b
	ab = 0
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ab
	p = m.G1
	bs = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bs
	b9 = *(*int64)(unsafe.Add(a, uint32(p)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(p)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(p)+uint32(_consts[81])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cb
	if l3 == 0 {
		goto q
	}
	I = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if I < 0 {
		goto e
	}
	if I == 0 {
		goto q
	}
	switch l2 {
	case 0:
		goto r
	case 1:
		goto s
	case 2:
		goto t
	case 3:
		goto u
	case 4:
		goto v
	case 5:
		goto w
	case 6:
		goto B
	default:
	}
C:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 68419
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 18628
	bI = base.B2i32(l2 < 3)
	if l2 < 3 {
		goto D
	}
	aE = l + 4318
E:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aE
	if l2 < 3 {
		goto F
	}
	aF = 6
G:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aF
	bJ = m.G13
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	bL = m.Env.PyErr_Format(m, bK, l+88888, b)
	a = m.M
b:
	D = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if D == 0 {
		goto f
	}
	bg = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bg {
		goto f
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bh
	if bh != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
f:
	E = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if E == 0 {
		goto g
	}
	bi = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bi {
		goto g
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bj
	if bj != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
g:
	F = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if F == 0 {
		goto h
	}
	bk = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bk {
		goto h
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bl
	if bl != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
h:
	G = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if G == 0 {
		goto i
	}
	bm = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bm {
		goto i
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bn
	if bn != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
i:
	H = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if H == 0 {
		goto j
	}
	bo = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bo {
		goto j
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bp
	if bp != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
j:
	bq = m.G1
	Fn7499(m, bq+65081, 495, bq+2191)
	a = m.M
	o = 0
c:
	m.G0 = b + 128
	return o
e:
	C = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if C == 0 {
		goto b
	}
	be = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < be {
		goto b
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bf
	if bf != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	goto b
k:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	B = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B + 68419
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = B + 5029
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = B + 18628
	b6 = m.G13
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	b8 = m.Env.PyErr_Format(m, b7, B+88888, b+32)
	a = m.M
	goto e
a:
	bM = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[83])))
	aH = *(*int32)(unsafe.Add(a, uint32(b)+104))
	aI = *(*int32)(unsafe.Add(a, uint32(b)+100))
	c = *(*int32)(unsafe.Add(a, uint32(b)+96))
	bN = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aJ = *(*int32)(unsafe.Add(a, uint32(bN)+76))
	if aJ == 0 {
		goto H
	}
	bO = m.T0[aJ].(func(*base.Module, int32, int32, int32) int32)(m, c, aG, aI)
	a = m.M
	aK = bO
I:
	aL = 0
	if aL <= aK {
		goto J
	}
	n = 503
d:
	a1 = m.G1
	Fn7499(m, a1+65081, n, a1+2191)
	a = m.M
	h = aL
x:
	v = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if v == 0 {
		goto l
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < a2 {
		goto l
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = a3
	if a3 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
l:
	w = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if w == 0 {
		goto m
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < a4 {
		goto m
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = a5
	if a5 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
m:
	x = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if x == 0 {
		goto n
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < a6 {
		goto n
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = a7
	if a7 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
n:
	y = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if y == 0 {
		goto o
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < a8 {
		goto o
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = a9
	if a9 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
o:
	z = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if z == 0 {
		goto p
	}
	ba = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ba {
		goto p
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bb
	if bb != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
p:
	A = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if A == 0 {
		o = h
		goto c
	}
	bc = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bc {
		o = h
		goto c
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bd
	if bd != 0 {
		o = h
		goto c
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	o = h
	goto c
q:
	g = 0
	switch l2 + -3 {
	case 0:
		S = g
		T = g
		U = g
		goto y
	case 1:
		at = g
		au = g
		goto z
	case 2:
		ar = g
		goto A
	case 3:
		goto K
	default:
		goto C
	}
r:
	bt = m.G1
	bu = Fn7624(m, l3, l1+l2<<2, b+64, b+96, l2, I, bt+68419)
	a = m.M
	if bu < 0 {
		goto e
	}
	ai = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if ai != 0 {
		i = ai
		goto L
	}
	bv = m.G11
	aj = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < aj {
		goto M
	}
	bw = m.G11
	*(*int32)(unsafe.Add(a, uint32(bw))) = aj + 1
M:
	ak = m.G11
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ak
	i = ak
L:
	al = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if al != 0 {
		j = al
		goto N
	}
	bx = m.G11
	am = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < am {
		goto O
	}
	by = m.G11
	*(*int32)(unsafe.Add(a, uint32(by))) = am + 1
O:
	an = m.G11
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = an
	j = an
N:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if ao != 0 {
		k = ao
		goto P
	}
	bz = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[82])))
	ap = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ap {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = ap + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = q
	k = q
P:
	if 2 < uint32(l2) {
		d = k
		e = i
		f = j
		goto a
	}
	bA = *(*int32)(unsafe.Add(a, uint32(b+96+l2<<2)))
	if bA != 0 {
		goto R
	}
	aa = l2
	goto k
s:
	P = *(*int32)(unsafe.Add(a, uint32(l1)))
	ah = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ah {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = ah + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = P
	goto r
t:
	O = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ag {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = ag + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = O
	goto s
u:
	N = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	af = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < af {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = af + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = N
	goto t
v:
	L = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ae = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ae {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ae + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = L
	goto u
w:
	K = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ad = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ad {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ad + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = K
	goto v
B:
	J = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	ac = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ac {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ac + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = J
	goto w
R:
	Q = l2 + 1
	if Q == 3 {
		d = k
		e = i
		f = j
		goto a
	}
	bB = *(*int32)(unsafe.Add(a, uint32(b+96+Q<<2)))
	if bB == 0 {
		aa = Q
		goto k
	}
	R = l2 + 2
	if R == 3 {
		d = k
		e = i
		f = j
		goto a
	}
	bC = *(*int32)(unsafe.Add(a, uint32(b+96+R<<2)))
	if bC == 0 {
		aa = R
		goto k
	}
	d = k
	e = i
	f = j
	goto a
y:
	V = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aw = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < aw {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = aw + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = V
	W = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < ax {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = ax + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = W
	X = *(*int32)(unsafe.Add(a, uint32(l1)))
	ay = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < ay {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = ay + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = X
	if T != 0 {
		Y = T
		goto ab
	}
	bD = m.G11
	az = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < az {
		goto ac
	}
	bE = m.G11
	*(*int32)(unsafe.Add(a, uint32(bE))) = az + 1
ac:
	aA = m.G11
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aA
	Y = aA
ab:
	if U != 0 {
		Z = U
		goto ad
	}
	bF = m.G11
	aB = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < aB {
		goto ae
	}
	bG = m.G11
	*(*int32)(unsafe.Add(a, uint32(bG))) = aB + 1
ae:
	aC = m.G11
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aC
	Z = aC
ad:
	if S != 0 {
		d = S
		e = Y
		f = Z
		goto a
	}
	bH = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[82])))
	aD = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aD {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = aD + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = u
	d = u
	e = Y
	f = Z
	goto a
z:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	av = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < av {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = av + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = t
	S = at
	T = t
	U = au
	goto y
A:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	as = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < as {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = as + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = s
	at = ar
	au = s
	goto z
K:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	aq = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aq {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = aq + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = r
	ar = r
	goto A
D:
	aE = l + 5029
	goto E
F:
	aF = 3
	goto G
H:
	bP = m.Env.PyObject_SetAttr(m, c, aG, aI)
	a = m.M
	aK = bP
	goto I
J:
	bQ = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[84])))
	bR = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aN = *(*int32)(unsafe.Add(a, uint32(bR)+76))
	if aN == 0 {
		goto aj
	}
	bS = m.T0[aN].(func(*base.Module, int32, int32, int32) int32)(m, c, aM, aH)
	a = m.M
	aO = bS
ak:
	if 0 <= aO {
		goto al
	}
	n = 504
	goto d
aj:
	bT = m.Env.PyObject_SetAttr(m, c, aM, aH)
	a = m.M
	aO = bT
	goto ak
al:
	bU = m.G1
	aP = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[85])))
	bV = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aQ = *(*int32)(unsafe.Add(a, uint32(bV)+76))
	if aQ == 0 {
		goto am
	}
	bW = m.T0[aQ].(func(*base.Module, int32, int32, int32) int32)(m, c, aP, e)
	a = m.M
	aR = bW
an:
	if 0 <= aR {
		goto ao
	}
	n = 505
	goto d
am:
	bX = m.Env.PyObject_SetAttr(m, c, aP, e)
	a = m.M
	aR = bX
	goto an
ao:
	bY = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[86])))
	bZ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aT = *(*int32)(unsafe.Add(a, uint32(bZ)+76))
	if aT == 0 {
		goto ap
	}
	b0 = m.T0[aT].(func(*base.Module, int32, int32, int32) int32)(m, c, aS, f)
	a = m.M
	aU = b0
aq:
	if 0 <= aU {
		goto ar
	}
	n = 506
	goto d
ap:
	b1 = m.Env.PyObject_SetAttr(m, c, aS, f)
	a = m.M
	aU = b1
	goto aq
ar:
	b2 = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[87])))
	b3 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aW = *(*int32)(unsafe.Add(a, uint32(b3)+76))
	if aW == 0 {
		goto as
	}
	b4 = m.T0[aW].(func(*base.Module, int32, int32, int32) int32)(m, c, aV, d)
	a = m.M
	aX = b4
at:
	if 0 <= aX {
		goto au
	}
	n = 507
	goto d
as:
	b5 = m.Env.PyObject_SetAttr(m, c, aV, d)
	a = m.M
	aX = b5
	goto at
au:
	aY = m.G5
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < aZ {
		h = aY
		goto x
	}
	a0 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a0))) = aZ + 1
	h = a0
	goto x
}
func Fn7839(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var p, bZ, b, e, q, r, aa, s, ab, t, ac, u, ad, v, ae, w int32
	var af, x, ag, y, ah, z, ai, A, aj, B, ak, C, b0, b1, b2, b3 int32
	var D, al, b4, b5, E, am, b6, b7, F, an, b8, b9, ao, ca, cb, cc int32
	var cd, ap, ce, cf, cg, ch, aq, ci, cj, ck, cl, ar, cm, cn, co, cp int32
	var as, cq, cr, cs, ct, at, cu, cv, cw, cx, G, au, cy, cz, av, cA int32
	var cB, aw, cC, i, ax, H, cD, j, cE, cF, cG, I, ay, J, az, K int32
	var aA, L, aB, N, aC, O, aD, P, aE, Q, aF, R, aG, k, aH, aI int32
	var S, aJ, cH, aK, cI, T, aL, cJ, cK, U, aM, cL, cM, V, aN, cN int32
	var cO, aO, cP, cQ, cR, cS, aP, cT, cU, cV, cW, aQ, cX, cY, cZ, c0 int32
	var aR, c1, c2, c3, c4, aS, c5, c6, c7, c8, aT, c9, da, db, dc, W int32
	var aU, dd, de, aV, df, dg, aW, dh, l, aX, h, di, aY, aZ, a0, a1 int32
	var a2, a3, a4, a5, a6, a7, a8, a9, c, dj, ba, dk, f, dl, bb, bc int32
	var bd, dm, dn, do, X, n, be, bf, bg, bh, dp, bi, bj, dq, bk, dr int32
	var bl, ds, dt, bm, du, bn, dv, bo, dw, dx, bp, dy, bq, dz, br, dA int32
	var dB, bs, dC, bt, dD, bu, dE, dF, bv, dG, bw, dH, bx, dI, dJ, by int32
	var dK, bz, dL, bA, dM, dN, bB, dO, bC, dP, bD, dQ, dR, bE, dS, bF int32
	var dT, bG, dU, dV, bH, dW, bI, dX, bJ, dY, dZ, bK, d0, bL, d1, bM int32
	var d2, d3, bN, d4, bO, d5, bP, d6, d7, bQ, bR, bS, bT, d, bU, Y int32
	var Z, o, bV, bW, bX, bY int32
	var g, d8, d9, ea, eb, ec, ed, ee int64
	_, _, _ = cG, dl, do
	p = 0
	bZ = m.G0
	b = bZ - 192
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = p
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = g
	e = m.G1
	d8 = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[88])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = d8
	d9 = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[89])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = d9
	ea = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[90])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ea
	eb = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[91])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = eb
	ec = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ec
	ed = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[93])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ed
	ee = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[94])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ee
	if l3 == p {
		goto f
	}
	q = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if q < 0 {
		goto c
	}
	if q == 0 {
		goto f
	}
	switch l2 {
	case 0:
		goto g
	case 1:
		goto h
	case 2:
		goto i
	case 3:
		goto j
	case 4:
		goto k
	case 5:
		goto l
	case 6:
		goto m
	case 7:
		goto n
	case 8:
		goto o
	case 9:
		goto p
	case 10:
		goto q
	case 11:
		goto D
	default:
	}
E:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	f = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = f + 68419
	dl = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto F
	}
	bb = f + 4318
G:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bb
	if l2 < 1 {
		goto H
	}
	bc = 11
I:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bc
	if l2 < 1 {
		goto J
	}
	bd = f + 18628
K:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bd
	dm = m.G13
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	do = m.Env.PyErr_Format(m, dn, f+88888, b)
	a = m.M
c:
	X = 0
L:
	n = *(*int32)(unsafe.Add(a, uint32(b+128+X)))
	if n == 0 {
		goto d
	}
	be = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < be {
		goto d
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bf
	if bf != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
d:
	bg = X + 4
	if bg != 52 {
		X = bg
		goto L
	}
	bh = m.G1
	Fn7766(m, bh+65120, 112, bh+1722)
	a = m.M
	bY = 0
M:
	m.G0 = b + 192
	return bY
r:
	bj = 0
	if bj <= bi {
		goto N
	}
	d = 126
a:
	bU = m.G1
	Fn7766(m, bU+65120, d, bU+1722)
	a = m.M
	Y = bj
s:
	Z = 0
O:
	o = *(*int32)(unsafe.Add(a, uint32(b+128+Z)))
	if o == 0 {
		goto e
	}
	bV = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bV {
		goto e
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bW
	if bW != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
e:
	bX = Z + 4
	if bX != 52 {
		Z = bX
		goto O
	}
	bY = Y
	goto M
P:
	dp = m.Env.PyObject_SetAttr(m, c, aY, a9)
	a = m.M
	bi = dp
	goto r
b:
	di = m.G1
	aY = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[99])))
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+172))
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+168))
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+164))
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+160))
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+156))
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+152))
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+148))
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+144))
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+140))
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+136))
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+132))
	c = *(*int32)(unsafe.Add(a, uint32(b)+128))
	dj = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ba = *(*int32)(unsafe.Add(a, uint32(dj)+76))
	if ba == 0 {
		goto P
	}
	dk = m.T0[ba].(func(*base.Module, int32, int32, int32) int32)(m, c, aY, a9)
	a = m.M
	bi = dk
	goto r
f:
	switch l2 + -1 {
	case 0:
		aI = p
		goto t
	case 1:
		goto u
	case 2:
		goto v
	case 3:
		goto w
	case 4:
		goto x
	case 5:
		goto y
	case 6:
		goto z
	case 7:
		goto A
	case 8:
		goto B
	case 9:
		goto C
	case 10:
		goto Q
	default:
		goto E
	}
g:
	C = 0
	b0 = m.G1
	b1 = Fn7840(m, l3, l1+l2<<2, b+64, C, b+128, l2, q, b0+68419, C)
	a = m.M
	if b1 < C {
		goto c
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if b2 != 0 {
		goto R
	}
	b3 = m.G1
	D = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[95])))
	al = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < al {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = al + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = D
R:
	b4 = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if b4 != 0 {
		goto T
	}
	b5 = m.G1
	E = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[96])))
	am = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < am {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = am + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = E
T:
	b6 = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if b6 != 0 {
		goto V
	}
	b7 = m.G1
	F = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[96])))
	an = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < an {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = an + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = F
V:
	b8 = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if b8 != 0 {
		goto X
	}
	b9 = m.G11
	ao = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < ao {
		goto Y
	}
	ca = m.G11
	*(*int32)(unsafe.Add(a, uint32(ca))) = ao + 1
Y:
	cb = m.G11
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = cb
X:
	cc = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if cc != 0 {
		goto Z
	}
	cd = m.G11
	ap = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < ap {
		goto aa
	}
	ce = m.G11
	*(*int32)(unsafe.Add(a, uint32(ce))) = ap + 1
aa:
	cf = m.G11
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = cf
Z:
	cg = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if cg != 0 {
		goto ab
	}
	ch = m.G12
	aq = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < aq {
		goto ac
	}
	ci = m.G12
	*(*int32)(unsafe.Add(a, uint32(ci))) = aq + 1
ac:
	cj = m.G12
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = cj
ab:
	ck = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if ck != 0 {
		goto ad
	}
	cl = m.G11
	ar = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < ar {
		goto ae
	}
	cm = m.G11
	*(*int32)(unsafe.Add(a, uint32(cm))) = ar + 1
ae:
	cn = m.G11
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = cn
ad:
	co = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if co != 0 {
		goto af
	}
	cp = m.G11
	as = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < as {
		goto ag
	}
	cq = m.G11
	*(*int32)(unsafe.Add(a, uint32(cq))) = as + 1
ag:
	cr = m.G11
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = cr
af:
	cs = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if cs != 0 {
		goto ah
	}
	ct = m.G11
	at = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < at {
		goto ai
	}
	cu = m.G11
	*(*int32)(unsafe.Add(a, uint32(cu))) = at + 1
ai:
	cv = m.G11
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = cv
ah:
	cw = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if cw != 0 {
		goto aj
	}
	cx = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[97])))
	au = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < au {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = au + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = G
aj:
	cy = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if cy != 0 {
		goto al
	}
	cz = m.G5
	av = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < av {
		goto am
	}
	cA = m.G5
	*(*int32)(unsafe.Add(a, uint32(cA))) = av + 1
am:
	cB = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = cB
al:
	aw = *(*int32)(unsafe.Add(a, uint32(b)+176))
	if aw != 0 {
		H = aw
		goto an
	}
	cC = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[98])))
	ax = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ax {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = ax + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = i
	H = i
an:
	if l2 != 0 {
		h = H
		goto b
	}
	cD = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if cD != 0 {
		h = H
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j + 68419
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = j + 5029
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = j + 89434
	cE = m.G13
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	cG = m.Env.PyErr_Format(m, cF, j+88888, b+32)
	a = m.M
	goto c
h:
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	ak = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ak {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = ak + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = B
	goto g
i:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aj {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = aj + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = A
	goto h
j:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ai = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ai {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = ai + 1
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = z
	goto i
k:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ah = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ah {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = ah + 1
as:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = y
	goto j
l:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ag = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ag {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = ag + 1
at:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = x
	goto k
m:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	af = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < af {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = af + 1
au:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = w
	goto l
n:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	ae = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ae {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = ae + 1
av:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = v
	goto m
o:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	ad = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ad {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = ad + 1
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = u
	goto n
p:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	ac = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ac {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = ac + 1
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = t
	goto o
q:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	ab = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ab {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = ab + 1
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = s
	goto p
D:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	aa = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aa {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = aa + 1
az:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = r
	goto q
t:
	S = *(*int32)(unsafe.Add(a, uint32(l1)))
	aJ = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < aJ {
		aK = aI
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = aJ + 1
	cH = *(*int32)(unsafe.Add(a, uint32(b)+132))
	aK = cH
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = S
	if aK != 0 {
		goto aB
	}
	cI = m.G1
	T = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[95])))
	aL = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < aL {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = aL + 1
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = T
aB:
	cJ = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if cJ != 0 {
		goto aD
	}
	cK = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[96])))
	aM = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < aM {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = aM + 1
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = U
aD:
	cL = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if cL != 0 {
		goto aF
	}
	cM = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[96])))
	aN = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < aN {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = aN + 1
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = V
aF:
	cN = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if cN != 0 {
		goto aH
	}
	cO = m.G11
	aO = *(*int32)(unsafe.Add(a, uint32(cO)))
	if 1073741823 < aO {
		goto aI
	}
	cP = m.G11
	*(*int32)(unsafe.Add(a, uint32(cP))) = aO + 1
aI:
	cQ = m.G11
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = cQ
aH:
	cR = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if cR != 0 {
		goto aJ
	}
	cS = m.G11
	aP = *(*int32)(unsafe.Add(a, uint32(cS)))
	if 1073741823 < aP {
		goto aK
	}
	cT = m.G11
	*(*int32)(unsafe.Add(a, uint32(cT))) = aP + 1
aK:
	cU = m.G11
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = cU
aJ:
	cV = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if cV != 0 {
		goto aL
	}
	cW = m.G12
	aQ = *(*int32)(unsafe.Add(a, uint32(cW)))
	if 1073741823 < aQ {
		goto aM
	}
	cX = m.G12
	*(*int32)(unsafe.Add(a, uint32(cX))) = aQ + 1
aM:
	cY = m.G12
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = cY
aL:
	cZ = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if cZ != 0 {
		goto aN
	}
	c0 = m.G11
	aR = *(*int32)(unsafe.Add(a, uint32(c0)))
	if 1073741823 < aR {
		goto aO
	}
	c1 = m.G11
	*(*int32)(unsafe.Add(a, uint32(c1))) = aR + 1
aO:
	c2 = m.G11
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = c2
aN:
	c3 = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if c3 != 0 {
		goto aP
	}
	c4 = m.G11
	aS = *(*int32)(unsafe.Add(a, uint32(c4)))
	if 1073741823 < aS {
		goto aQ
	}
	c5 = m.G11
	*(*int32)(unsafe.Add(a, uint32(c5))) = aS + 1
aQ:
	c6 = m.G11
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = c6
aP:
	c7 = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if c7 != 0 {
		goto aR
	}
	c8 = m.G11
	aT = *(*int32)(unsafe.Add(a, uint32(c8)))
	if 1073741823 < aT {
		goto aS
	}
	c9 = m.G11
	*(*int32)(unsafe.Add(a, uint32(c9))) = aT + 1
aS:
	da = m.G11
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = da
aR:
	db = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if db != 0 {
		goto aT
	}
	dc = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[97])))
	aU = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < aU {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = aU + 1
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = W
aT:
	dd = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if dd != 0 {
		goto aV
	}
	de = m.G5
	aV = *(*int32)(unsafe.Add(a, uint32(de)))
	if 1073741823 < aV {
		goto aW
	}
	df = m.G5
	*(*int32)(unsafe.Add(a, uint32(df))) = aV + 1
aW:
	dg = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = dg
aV:
	aW = *(*int32)(unsafe.Add(a, uint32(b)+176))
	if aW != 0 {
		h = aW
		goto b
	}
	dh = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[98])))
	aX = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aX {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = aX + 1
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = l
	h = l
	goto b
u:
	k = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aH {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = aH + 1
aY:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = k
	aI = k
	goto t
v:
	R = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aG = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < aG {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = aG + 1
aZ:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = R
	goto u
w:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aF = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < aF {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = aF + 1
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = Q
	goto v
x:
	P = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aE = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < aE {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = aE + 1
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = P
	goto w
y:
	O = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	aD = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < aD {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = aD + 1
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = O
	goto x
z:
	N = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	aC = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < aC {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = aC + 1
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = N
	goto y
A:
	L = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	aB = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < aB {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = aB + 1
a4:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = L
	goto z
B:
	K = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	aA = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < aA {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = aA + 1
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = K
	goto A
C:
	J = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	az = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < az {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = az + 1
a6:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = J
	goto B
Q:
	I = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	ay = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ay {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = ay + 1
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = I
	goto C
F:
	bb = f + 5029
	goto G
H:
	bc = 1
	goto I
J:
	bd = f + 89434
	goto K
N:
	dq = m.G1
	bk = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[100])))
	dr = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bl = *(*int32)(unsafe.Add(a, uint32(dr)+76))
	if bl == 0 {
		goto a8
	}
	ds = m.T0[bl].(func(*base.Module, int32, int32, int32) int32)(m, c, bk, a8)
	a = m.M
	bm = ds
a9:
	if 0 <= bm {
		goto ba
	}
	d = 127
	goto a
a8:
	dt = m.Env.PyObject_SetAttr(m, c, bk, a8)
	a = m.M
	bm = dt
	goto a9
ba:
	du = m.G1
	bn = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[101])))
	dv = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bo = *(*int32)(unsafe.Add(a, uint32(dv)+76))
	if bo == 0 {
		goto bb
	}
	dw = m.T0[bo].(func(*base.Module, int32, int32, int32) int32)(m, c, bn, a7)
	a = m.M
	bp = dw
bc:
	if 0 <= bp {
		goto bd
	}
	d = 128
	goto a
bb:
	dx = m.Env.PyObject_SetAttr(m, c, bn, a7)
	a = m.M
	bp = dx
	goto bc
bd:
	dy = m.G1
	bq = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[102])))
	dz = *(*int32)(unsafe.Add(a, uint32(c)+4))
	br = *(*int32)(unsafe.Add(a, uint32(dz)+76))
	if br == 0 {
		goto be
	}
	dA = m.T0[br].(func(*base.Module, int32, int32, int32) int32)(m, c, bq, a6)
	a = m.M
	bs = dA
bf:
	if 0 <= bs {
		goto bg
	}
	d = 129
	goto a
be:
	dB = m.Env.PyObject_SetAttr(m, c, bq, a6)
	a = m.M
	bs = dB
	goto bf
bg:
	dC = m.G1
	bt = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[103])))
	dD = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bu = *(*int32)(unsafe.Add(a, uint32(dD)+76))
	if bu == 0 {
		goto bh
	}
	dE = m.T0[bu].(func(*base.Module, int32, int32, int32) int32)(m, c, bt, a5)
	a = m.M
	bv = dE
bi:
	if 0 <= bv {
		goto bj
	}
	d = 130
	goto a
bh:
	dF = m.Env.PyObject_SetAttr(m, c, bt, a5)
	a = m.M
	bv = dF
	goto bi
bj:
	dG = m.G1
	bw = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[104])))
	dH = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bx = *(*int32)(unsafe.Add(a, uint32(dH)+76))
	if bx == 0 {
		goto bk
	}
	dI = m.T0[bx].(func(*base.Module, int32, int32, int32) int32)(m, c, bw, a4)
	a = m.M
	by = dI
bl:
	if 0 <= by {
		goto bm
	}
	d = 131
	goto a
bk:
	dJ = m.Env.PyObject_SetAttr(m, c, bw, a4)
	a = m.M
	by = dJ
	goto bl
bm:
	dK = m.G1
	bz = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[105])))
	dL = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bA = *(*int32)(unsafe.Add(a, uint32(dL)+76))
	if bA == 0 {
		goto bn
	}
	dM = m.T0[bA].(func(*base.Module, int32, int32, int32) int32)(m, c, bz, a3)
	a = m.M
	bB = dM
bo:
	if 0 <= bB {
		goto bp
	}
	d = 132
	goto a
bn:
	dN = m.Env.PyObject_SetAttr(m, c, bz, a3)
	a = m.M
	bB = dN
	goto bo
bp:
	dO = m.G1
	bC = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[106])))
	dP = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bD = *(*int32)(unsafe.Add(a, uint32(dP)+76))
	if bD == 0 {
		goto bq
	}
	dQ = m.T0[bD].(func(*base.Module, int32, int32, int32) int32)(m, c, bC, a2)
	a = m.M
	bE = dQ
br:
	if 0 <= bE {
		goto bs
	}
	d = 133
	goto a
bq:
	dR = m.Env.PyObject_SetAttr(m, c, bC, a2)
	a = m.M
	bE = dR
	goto br
bs:
	dS = m.G1
	bF = *(*int32)(unsafe.Add(a, uint32(dS)+uint32(_consts[107])))
	dT = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bG = *(*int32)(unsafe.Add(a, uint32(dT)+76))
	if bG == 0 {
		goto bt
	}
	dU = m.T0[bG].(func(*base.Module, int32, int32, int32) int32)(m, c, bF, a1)
	a = m.M
	bH = dU
bu:
	if 0 <= bH {
		goto bv
	}
	d = 134
	goto a
bt:
	dV = m.Env.PyObject_SetAttr(m, c, bF, a1)
	a = m.M
	bH = dV
	goto bu
bv:
	dW = m.G1
	bI = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[108])))
	dX = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bJ = *(*int32)(unsafe.Add(a, uint32(dX)+76))
	if bJ == 0 {
		goto bw
	}
	dY = m.T0[bJ].(func(*base.Module, int32, int32, int32) int32)(m, c, bI, a0)
	a = m.M
	bK = dY
bx:
	if 0 <= bK {
		goto by
	}
	d = 135
	goto a
bw:
	dZ = m.Env.PyObject_SetAttr(m, c, bI, a0)
	a = m.M
	bK = dZ
	goto bx
by:
	d0 = m.G1
	bL = *(*int32)(unsafe.Add(a, uint32(d0)+uint32(_consts[109])))
	d1 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bM = *(*int32)(unsafe.Add(a, uint32(d1)+76))
	if bM == 0 {
		goto bz
	}
	d2 = m.T0[bM].(func(*base.Module, int32, int32, int32) int32)(m, c, bL, aZ)
	a = m.M
	bN = d2
bA:
	if 0 <= bN {
		goto bB
	}
	d = 136
	goto a
bz:
	d3 = m.Env.PyObject_SetAttr(m, c, bL, aZ)
	a = m.M
	bN = d3
	goto bA
bB:
	d4 = m.G1
	bO = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[110])))
	d5 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bP = *(*int32)(unsafe.Add(a, uint32(d5)+76))
	if bP == 0 {
		goto bC
	}
	d6 = m.T0[bP].(func(*base.Module, int32, int32, int32) int32)(m, c, bO, h)
	a = m.M
	bQ = d6
bD:
	if 0 <= bQ {
		goto bE
	}
	d = 137
	goto a
bC:
	d7 = m.Env.PyObject_SetAttr(m, c, bO, h)
	a = m.M
	bQ = d7
	goto bD
bE:
	bR = m.G5
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < bS {
		Y = bR
		goto s
	}
	bT = m.G5
	*(*int32)(unsafe.Add(a, uint32(bT))) = bS + 1
	Y = bT
	goto s
}
func Fn7848(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cX, c, aP, cY, Z, aQ, am, aR, an, aS, ao, cZ, c0, ap, aT, aq int32
	var aU, aa, c1, c2, c3, ar, c4, c5, aV, as, at, aW, c6, aX, aY, au int32
	var t, u, c7, c8, c9, da, aZ, db, i, av, aw, a0, dc, dd, K, de int32
	var a1, df, a2, dg, dh, l, di, a3, dj, a4, dk, dl, d, a5, a6, ax int32
	var a7, b, a8, j, dm, dn, ay, L, az, a9, aA, ba, bb, bc, bd, N int32
	var be, bf, aB, aC, aD, do, dp, aE, bg, bh, dq, bi, dr, ds, O, bj int32
	var ab, P, bk, bl, bm, dt, du, v, aF, bn, bo, bp, dv, dw, dx, dy int32
	var dz, dA, dB, dC, bq, br, bs, bt, bu, dD, w, n, bv, bw, bx, by int32
	var dE, dF, dG, dH, e, ac, ad, bz, bA, bB, bC, bD, dI, bE, dJ, dK int32
	var dL, dM, Q, aG, bF, bG, dN, bH, dO, dP, dQ, dR, dS, bI, dT, bJ int32
	var dU, R, dV, bK, ae, bL, bM, bN, bO, bP, bQ, bR, dW, dX, dY, dZ int32
	var q, d0, d1, S, T, bS, bT, aH, aI, bU, bV, af, r, o, ag, k int32
	var bW, bX, bY, bZ, b0, b1, d2, d3, d4, d5, b2, b3, b4, b5, b6, b7 int32
	var b8, b9, d6, d7, x, aJ, ca, cb, cc, d8, d9, ea, eb, ec, ed, ee int32
	var ef, cd, eg, eh, y, aK, ce, cf, cg, ei, ej, ek, el, em, en, eo int32
	var ep, ch, ci, eq, cj, ck, er, z, U, cl, cm, A, s, es, et, eu int32
	var cn, co, cp, ev, ew, B, aL, cq, cr, cs, ex, ey, ez, eA, eB, eC int32
	var eD, eE, ct, cu, eF, C, V, cv, cw, cx, D, cy, E, F, G, cz int32
	var cA, aM, aN, aO, f, g, h, cB, H, p, I, J, cC, cD, cE, cF int32
	var ah, cG, cH, ai, cI, cJ, W, aj, eG, eH, eI, ak, cK, cL, al, cM int32
	var cN, cO, X, Y int32
	var eJ, eK, eL, cP, cQ, eM, eN, cR, cS, eO, eP, cT, cU, eQ, eR, cV int64
	var cW int64
	var eS, eT, eU, eV float64
	_, _ = c3, eI
	cX = m.G0
	c = cX - 80
	m.G0 = c
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = 0
	aP = m.G1
	cY = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = cY
	eJ = *(*int64)(unsafe.Add(a, uint32(aP)+uint32(_consts[112])))
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = eJ
	if l3 == 0 {
		goto y
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if Z < 0 {
		goto h
	}
	if Z == 0 {
		goto y
	}
	aQ = l1 + l2<<2
	switch l2 {
	case 0:
		goto Y
	case 1:
		goto z
	case 2:
		goto Z
	default:
	}
aa:
	*(*int32)(unsafe.Add(a, uint32(c+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 2
	aa = m.G1
	*(*int32)(unsafe.Add(a, uint32(c))) = aa + 15035
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aa + 2681
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aa + 18628
	c1 = m.G13
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	c3 = m.Env.PyErr_Format(m, c2, aa+88888, c)
	a = m.M
i:
	al = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if al == 0 {
		goto n
	}
	cM = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < cM {
		goto n
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = cN
	if cN != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
n:
	cO = m.G1
	Fn7766(m, cO+15014, 179, cO+1722)
	a = m.M
	X = c
	Y = 0
j:
	m.G0 = X + 80
	return Y
h:
	ak = *(*int32)(unsafe.Add(a, uint32(c)+72))
	if ak == 0 {
		goto i
	}
	cK = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < cK {
		goto i
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = cL
	if cL != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
	goto i
b:
	*(*int32)(unsafe.Add(a, uint32(c+48))) = W
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 2
	aj = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = aj + 15035
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = aj + 2681
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = aj + 18628
	eG = m.G13
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	eI = m.Env.PyErr_Format(m, eH, aj+88888, c+32)
	a = m.M
	goto h
ab:
	W = t + 2
	goto b
ac:
	W = t + 3
	goto b
k:
	db = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(c)+76))
	av = *(*int32)(unsafe.Add(a, uint32(c)+72))
	aw = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[113])))
	a0 = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < a0 {
		K = aw
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = a0 + 1
	dc = m.G1
	dd = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[113])))
	K = dd
ad:
	de = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[114])))
	df = *(*int32)(unsafe.Add(a, uint32(av)+4))
	a2 = *(*int32)(unsafe.Add(a, uint32(df)+72))
	if a2 == 0 {
		goto ae
	}
	dg = m.T0[a2].(func(*base.Module, int32, int32) int32)(m, av, a1)
	a = m.M
	l = dg
af:
	if l != 0 {
		goto ag
	}
	f = K
	g = 189
	h = 0
a:
	cB = m.G1
	Fn7766(m, cB+15014, g, cB+1722)
	a = m.M
	H = f
	p = c
	I = 0
	J = h
A:
	if H == 0 {
		goto o
	}
	cC = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < cC {
		goto o
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = cD
	if cD != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
o:
	if J == 0 {
		goto p
	}
	cE = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < cE {
		goto p
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = cF
	if cF != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
p:
	ah = *(*int32)(unsafe.Add(a, uint32(p)+72))
	if ah == 0 {
		goto q
	}
	cG = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cG {
		goto q
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = cH
	if cH != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
q:
	ai = *(*int32)(unsafe.Add(a, uint32(p)+76))
	if ai == 0 {
		X = p
		Y = I
		goto j
	}
	cI = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < cI {
		X = p
		Y = I
		goto j
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = cJ
	if cJ != 0 {
		X = p
		Y = I
		goto j
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
	X = p
	Y = I
	goto j
B:
	aV = (2 - l2) & 3
	if aV == 0 {
		au = l2
		goto ah
	}
	as = l2
	at = c + 72 + l2<<2
	aW = aV
ai:
	c6 = *(*int32)(unsafe.Add(a, uint32(at)))
	if c6 == 0 {
		W = as
		goto b
	}
	aX = as + 1
	aY = aW + -1
	if aY != 0 {
		as = aX
		at = at + 4
		aW = aY
		goto ai
	}
	au = aX
ah:
	if uint32(l2+1) < 3 {
		goto k
	}
	t = au
	u = c + 72 + au<<2
aj:
	c7 = *(*int32)(unsafe.Add(a, uint32(u)))
	if c7 == 0 {
		W = t
		goto b
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(u+4)))
	if c8 != 0 {
		goto ak
	}
	W = t + 1
	goto b
Y:
	ar = 0
	c4 = m.G1
	c5 = Fn7840(m, l3, aQ, c+56, ar, c+72, l2, Z, c4+15035, ar)
	a = m.M
	if c5 < ar {
		goto h
	}
	goto B
y:
	if l2 != 2 {
		goto aa
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l1)))
	aT = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < aT {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = aT + 1
al:
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = ap
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aU = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < aU {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = aU + 1
am:
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = aq
	goto k
z:
	an = *(*int32)(unsafe.Add(a, uint32(l1)))
	aS = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < aS {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = aS + 1
an:
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = an
	ao = 0
	cZ = m.G1
	c0 = Fn7840(m, l3, aQ, c+56, ao, c+72, l2, Z, cZ+15035, ao)
	a = m.M
	if c0 < ao {
		goto h
	}
	if 1 < uint32(l2) {
		goto k
	}
	goto B
Z:
	am = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aR = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < aR {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = aR + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = am
	goto z
ak:
	c9 = *(*int32)(unsafe.Add(a, uint32(u+8)))
	if c9 == 0 {
		goto ab
	}
	da = *(*int32)(unsafe.Add(a, uint32(u+12)))
	if da == 0 {
		goto ac
	}
	aZ = t + 4
	if aZ != 2 {
		t = aZ
		u = u + 16
		goto aj
	}
	goto k
ae:
	dh = m.Env.PyObject_GetAttr(m, av, a1)
	a = m.M
	l = dh
	goto af
ag:
	di = m.G1
	a3 = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[115])))
	dj = *(*int32)(unsafe.Add(a, uint32(l)+4))
	a4 = *(*int32)(unsafe.Add(a, uint32(dj)+72))
	if a4 == 0 {
		goto ap
	}
	dk = m.T0[a4].(func(*base.Module, int32, int32) int32)(m, l, a3)
	a = m.M
	d = dk
aq:
	if d != 0 {
		goto ar
	}
	E = K
	F = l
	G = 189
r:
	cz = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < cz {
		f = E
		g = G
		h = d
		goto a
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = cA
	if cA != 0 {
		f = E
		g = G
		h = d
		goto a
	}
	aM = E
	aN = F
	aO = G
C:
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
	f = aM
	g = aO
	h = d
	goto a
ap:
	dl = m.Env.PyObject_GetAttr(m, l, a3)
	a = m.M
	d = dl
	goto aq
ar:
	a5 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < a5 {
		goto D
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = a6
	if a6 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
D:
	ax = 190
	a7 = m.Env.PyObject_Size(m, i)
	a = m.M
	if a7 == -1 {
		f = K
		g = ax
		h = d
		goto a
	}
	b = K
	a8 = a7
as:
	j = m.Env.PyLong_FromSsize_t(m, a8+-1)
	a = m.M
	if j == 0 {
		f = b
		g = ax
		h = d
		goto a
	}
	dm = m.G5
	if b == dm {
		goto E
	}
	dn = m.G5
	if j == dn {
		goto E
	}
	ay = 0
	if b == j {
		P = ay
		goto l
	}
	L = *(*int32)(unsafe.Add(a, uint32(b)+8))
	az = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if L != az {
		goto at
	}
	N = int32(uint32(L) >> 3)
au:
	if N == 0 {
		P = ay
		goto l
	}
	if N == 1 {
		goto av
	}
	be = N << 2
	bf = 8
	aB = b + be + bf
	aC = N
	aD = j + be + bf
aw:
	do = *(*int32)(unsafe.Add(a, uint32(aB)))
	dp = *(*int32)(unsafe.Add(a, uint32(aD)))
	aE = do - dp
	if uint32(aC) < 2 {
		O = aE
		goto F
	}
	bg = -4
	if aE == 0 {
		aB = aB + bg
		aC = aC + -1
		aD = aD + bg
		goto aw
	}
	O = aE
F:
	if O == 0 {
		P = ay
		goto l
	}
	if L&2 != 0 {
		goto ax
	}
	bj = O
ay:
	ab = bj
s:
	P = int32(uint32(ab) >> 31)
l:
	bk = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bk {
		goto G
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bl
	if bl != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
G:
	if P == 0 {
		goto az
	}
	bm = *(*int32)(unsafe.Add(a, uint32(b)+4))
	dt = m.G26
	du = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[116])))
	if bm != dt {
		goto aA
	}
	aF = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if aF&1 == 0 {
		goto aB
	}
	bn = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bn {
		n = v
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = bn + 1
	n = v
H:
	bv = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bw = *(*int32)(unsafe.Add(a, uint32(bv)+52))
	bx = *(*int32)(unsafe.Add(a, uint32(bv)+56))
	if bx == 0 {
		goto I
	}
	by = *(*int32)(unsafe.Add(a, uint32(bx)+4))
	if by == 0 {
		goto I
	}
	dE = m.T0[by].(func(*base.Module, int32, int32) int32)(m, i, n)
	a = m.M
	e = dE
J:
	if e != 0 {
		goto aC
	}
	ac = n
	ad = 191
aD:
	bz = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < bz {
		f = b
		g = ad
		h = d
		goto a
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = bA
	if bA == 0 {
		aM = b
		aN = ac
		aO = ad
		goto C
	}
	f = b
	g = ad
	h = d
	goto a
aE:
	f = D
	g = ax
	h = d
	goto a
aC:
	bB = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bB {
		goto K
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bC
	if bC != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
K:
	bD = 1
	dI = m.G1
	bE = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[117])))
	if e == bE {
		ae = bD
		goto t
	}
	dJ = m.G5
	if e == dJ {
		goto L
	}
	dK = *(*int32)(unsafe.Add(a, uint32(e)+4))
	dL = m.G10
	if dK != dL {
		goto aF
	}
	dM = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if dM != 1 {
		goto L
	}
	Q = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aG = Q & 32
	bF = int32(uint32(Q)>>2) & 7
	if bF == 1 {
		goto aG
	}
	if bF != 2 {
		goto aH
	}
	if aG == 0 {
		goto aI
	}
	if Q&64 != 0 {
		goto aJ
	}
	bG = 28
aK:
	dN = int32(*(*uint16)(unsafe.Add(a, uint32(e+bG))))
	R = dN
m:
	if R == 32 {
		ae = bD
		goto t
	}
L:
	ae = 0
t:
	bL = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bL {
		goto M
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bM
	if bM != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
M:
	if ae == 0 {
		goto N
	}
	bN = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bN {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bN + 1
aL:
	bO = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bP = *(*int32)(unsafe.Add(a, uint32(bO)+52))
	bQ = *(*int32)(unsafe.Add(a, uint32(bO)+56))
	if bQ == 0 {
		goto O
	}
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)+4))
	if bR == 0 {
		goto O
	}
	dW = m.T0[bR].(func(*base.Module, int32, int32) int32)(m, i, b)
	a = m.M
	q = dW
P:
	if q == 0 {
		goto aM
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	d1 = m.G28
	if d0 == d1 {
		goto aN
	}
	af = -2147483647
	r = d
	o = 0
	ag = c + 60
u:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = q
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = o
	k = Fn7762(m, r, ag, af)
	a = m.M
	if o == 0 {
		goto v
	}
	bW = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bW {
		goto v
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bX
	if bX != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
v:
	bY = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bY {
		goto Q
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bZ
	if bZ != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
Q:
	b0 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < b0 {
		goto R
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = b1
	if b1 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
R:
	if k != 0 {
		goto aO
	}
	f = b
	g = 191
	h = d
	goto a
av:
	dr = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ds = *(*int32)(unsafe.Add(a, uint32(j)+12))
	O = dr - ds
	goto F
E:
	bh = 0
	dq = m.Env.PyObject_RichCompare(m, b, j, bh)
	a = m.M
	bi = Fn7849(m, dq)
	a = m.M
	if bh <= bi {
		P = bi
		goto l
	}
	ac = j
	ad = 190
	goto aD
at:
	a9 = 3
	aA = L & a9
	ba = az & a9
	if !(uint32(aA) <= uint32(ba)) {
		ab = -1
		goto s
	}
	if !(uint32(ba) <= uint32(aA)) {
		ab = 1
		goto s
	}
	bb = 3
	bc = int32(uint32(L) >> (uint(bb) % 32))
	bd = (bc - int32(uint32(az)>>(uint(bb)%32))) * (1 - aA)
	if bd != 0 {
		ab = bd
		goto s
	}
	N = bc
	goto au
ax:
	bj = 0 - O
	goto ay
c:
	if w != 0 {
		n = w
		goto H
	}
	f = b
	g = 191
	h = d
	goto a
aP:
	bt = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if bo != 0 {
		goto aQ
	}
	bu = bt
aR:
	dD = m.Env.PyLong_FromLong(m, bu+1)
	a = m.M
	w = dD
	goto c
az:
	bq = m.G5
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < br {
		H = b
		p = c
		I = bq
		J = d
		goto A
	}
	bs = m.G5
	*(*int32)(unsafe.Add(a, uint32(bs))) = br + 1
	H = b
	p = c
	I = bs
	J = d
	goto A
aA:
	dA = m.G27
	if bm != dA {
		goto aS
	}
	eS = *(*float64)(unsafe.Add(a, uint32(b)+8))
	dB = m.Env.PyFloat_FromDouble(m, base.F64_add(eS, float64(1)))
	a = m.M
	w = dB
	goto c
aB:
	bo = aF & 2
	bp = int32(uint32(aF) >> 3)
	if bp == 1 {
		goto aP
	}
	if bp != 2 {
		goto aT
	}
	eK = int64(*(*uint32)(unsafe.Add(a, uint32(b)+16)))
	eL = int64(*(*uint32)(unsafe.Add(a, uint32(b)+12)))
	cP = eK<<30 | eL
	if bo != 0 {
		goto aU
	}
	cQ = cP
aV:
	dv = m.Env.PyLong_FromLongLong(m, cQ+1)
	a = m.M
	w = dv
	goto c
aT:
	dw = m.G26
	dx = *(*int32)(unsafe.Add(a, uint32(dw)+48))
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	dz = m.T0[dy].(func(*base.Module, int32, int32) int32)(m, b, v)
	a = m.M
	w = dz
	goto c
aU:
	cQ = 0 - cP
	goto aV
aS:
	dC = m.Env.PyNumber_Add(m, b, v)
	a = m.M
	w = dC
	goto c
aQ:
	bu = 0 - bt
	goto aR
I:
	if bw == 0 {
		goto aW
	}
	dF = *(*int32)(unsafe.Add(a, uint32(bw)+12))
	if dF != 0 {
		dG = Fn7850(m, i, n)
		a = m.M
		e = dG
		goto J
	}
aW:
	dH = Fn7851(m, i, n)
	a = m.M
	e = dH
	goto J
aF:
	dV = m.Env.PyObject_RichCompare(m, e, bE, int32(2))
	a = m.M
	bK = Fn7849(m, dV)
	a = m.M
	if 0 <= bK {
		ae = bK
		goto t
	}
	E = b
	F = e
	G = 191
	goto r
aH:
	if aG == 0 {
		goto aX
	}
	if Q&64 != 0 {
		goto aY
	}
	bI = 28
aZ:
	bJ = e + bI
a0:
	dU = *(*int32)(unsafe.Add(a, uint32(bJ)))
	R = dU
	goto m
aI:
	dR = *(*int32)(unsafe.Add(a, uint32(e)+28))
	dS = int32(*(*uint16)(unsafe.Add(a, uint32(dR))))
	R = dS
	goto m
aG:
	if aG == 0 {
		goto a1
	}
	if Q&64 != 0 {
		goto a2
	}
	bH = 28
a3:
	dO = int32(*(*uint8)(unsafe.Add(a, uint32(e+bH))))
	R = dO
	goto m
aJ:
	bG = 20
	goto aK
a1:
	dP = *(*int32)(unsafe.Add(a, uint32(e)+28))
	dQ = int32(*(*uint8)(unsafe.Add(a, uint32(dP))))
	R = dQ
	goto m
a2:
	bH = 20
	goto a3
aX:
	dT = *(*int32)(unsafe.Add(a, uint32(e)+28))
	bJ = dT
	goto a0
aY:
	bI = 20
	goto aZ
d:
	cy = m.Env.PyObject_Size(m, i)
	a = m.M
	if cy != -1 {
		b = D
		a8 = cy
		goto as
	}
	goto aE
S:
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	D = cx
	goto d
w:
	es = m.G1
	et = *(*int32)(unsafe.Add(a, uint32(es)+uint32(_consts[118])))
	eu = m.Env.PyObject_SetItem(m, i, s, et)
	a = m.M
	if 0 <= eu {
		goto a4
	}
	E = b
	F = s
	G = 192
	goto r
e:
	if A != 0 {
		s = A
		goto w
	}
	f = b
	g = 192
	h = d
	goto a
x:
	cl = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < cl {
		D = U
		goto d
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = cm
	if cm == 0 {
		cx = U
		goto S
	}
	D = U
	goto d
f:
	if z != 0 {
		U = z
		goto x
	}
	f = b
	g = 195
	h = d
	goto a
a5:
	cj = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if cf != 0 {
		goto a6
	}
	ck = cj
a7:
	er = m.Env.PyLong_FromLong(m, ck+1)
	a = m.M
	z = er
	goto f
a8:
	ch = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if cb != 0 {
		goto a9
	}
	ci = ch
ba:
	eq = m.Env.PyLong_FromLong(m, ci+1)
	a = m.M
	A = eq
	goto e
N:
	cd = *(*int32)(unsafe.Add(a, uint32(b)+4))
	eg = m.G26
	eh = m.G1
	y = *(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[116])))
	if cd != eg {
		goto bb
	}
	aK = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if aK&1 == 0 {
		goto bc
	}
	ce = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ce {
		U = y
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = ce + 1
	U = y
	goto x
O:
	if bP == 0 {
		goto bd
	}
	dX = *(*int32)(unsafe.Add(a, uint32(bP)+12))
	if dX != 0 {
		dY = Fn7850(m, i, b)
		a = m.M
		q = dY
		goto P
	}
bd:
	dZ = Fn7851(m, i, b)
	a = m.M
	q = dZ
	goto P
T:
	b7 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < b7 {
		goto U
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = b8
	if b8 != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
U:
	if b6 == 0 {
		goto N
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	d6 = m.G26
	d7 = m.G1
	x = *(*int32)(unsafe.Add(a, uint32(d7)+uint32(_consts[116])))
	if b9 != d6 {
		goto be
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if aJ&1 == 0 {
		goto bf
	}
	ca = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ca {
		s = x
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = ca + 1
	s = x
	goto w
aM:
	b3 = *(*int32)(unsafe.Add(a, uint32(d)))
	if b3 <= 1073741823 {
		goto bg
	}
	f = b
	g = 191
	h = d
	goto a
aN:
	S = *(*int32)(unsafe.Add(a, uint32(d)+8))
	T = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bS = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bS {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = bS + 1
bh:
	bT = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bT {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = bT + 1
bi:
	aH = 2
	aI = c + 56
	bU = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bU {
		af = aH
		r = S
		o = T
		ag = aI
		goto u
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bV
	if bV != 0 {
		af = aH
		r = S
		o = T
		ag = aI
		goto u
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	af = aH
	r = S
	o = T
	ag = aI
	goto u
aO:
	d2 = m.G11
	if k == d2 {
		goto V
	}
	d3 = m.G12
	if k == d3 {
		goto V
	}
	d4 = m.G5
	if k != d4 {
		goto bj
	}
V:
	d5 = m.G11
	b6 = base.B2i32(k == d5)
	goto T
bj:
	b2 = m.Env.PyObject_IsTrue(m, k)
	a = m.M
	if 0 <= b2 {
		b6 = b2
		goto T
	}
	E = b
	F = k
	G = 191
	goto r
bg:
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = b4
	b5 = 191
	if b4 != 0 {
		f = b
		g = b5
		h = d
		goto a
	}
	aM = b
	aN = d
	aO = b5
	goto C
be:
	ed = m.G27
	if b9 != ed {
		goto bk
	}
	eT = *(*float64)(unsafe.Add(a, uint32(b)+8))
	ee = m.Env.PyFloat_FromDouble(m, base.F64_add(eT, float64(1)))
	a = m.M
	A = ee
	goto e
bf:
	cb = aJ & 2
	cc = int32(uint32(aJ) >> 3)
	if cc == 1 {
		goto a8
	}
	if cc != 2 {
		goto bl
	}
	eM = int64(*(*uint32)(unsafe.Add(a, uint32(b)+16)))
	eN = int64(*(*uint32)(unsafe.Add(a, uint32(b)+12)))
	cR = eM<<30 | eN
	if cb != 0 {
		goto bm
	}
	cS = cR
bn:
	d8 = m.Env.PyLong_FromLongLong(m, cS+1)
	a = m.M
	A = d8
	goto e
bl:
	d9 = m.G26
	ea = *(*int32)(unsafe.Add(a, uint32(d9)+48))
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	ec = m.T0[eb].(func(*base.Module, int32, int32) int32)(m, b, x)
	a = m.M
	A = ec
	goto e
bm:
	cS = 0 - cR
	goto bn
bk:
	ef = m.Env.PyNumber_Add(m, b, x)
	a = m.M
	A = ef
	goto e
bb:
	en = m.G27
	if cd != en {
		goto bo
	}
	eU = *(*float64)(unsafe.Add(a, uint32(b)+8))
	eo = m.Env.PyFloat_FromDouble(m, base.F64_add(eU, float64(1)))
	a = m.M
	z = eo
	goto f
bc:
	cf = aK & 2
	cg = int32(uint32(aK) >> 3)
	if cg == 1 {
		goto a5
	}
	if cg != 2 {
		goto bp
	}
	eO = int64(*(*uint32)(unsafe.Add(a, uint32(b)+16)))
	eP = int64(*(*uint32)(unsafe.Add(a, uint32(b)+12)))
	cT = eO<<30 | eP
	if cf != 0 {
		goto bq
	}
	cU = cT
br:
	ei = m.Env.PyLong_FromLongLong(m, cU+1)
	a = m.M
	z = ei
	goto f
bp:
	ej = m.G26
	ek = *(*int32)(unsafe.Add(a, uint32(ej)+48))
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	em = m.T0[el].(func(*base.Module, int32, int32) int32)(m, b, y)
	a = m.M
	z = em
	goto f
bq:
	cU = 0 - cT
	goto br
bo:
	ep = m.Env.PyNumber_InPlaceAdd(m, b, y)
	a = m.M
	z = ep
	goto f
a9:
	ci = 0 - ch
	goto ba
a6:
	ck = 0 - cj
	goto a7
a4:
	cn = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cn {
		goto W
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = co
	if co != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
W:
	cp = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ev = m.G26
	ew = m.G1
	B = *(*int32)(unsafe.Add(a, uint32(ew)+uint32(_consts[119])))
	if cp != ev {
		goto bs
	}
	aL = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if aL&1 == 0 {
		goto bt
	}
	cq = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cq {
		V = B
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = cq + 1
	V = B
X:
	cv = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < cv {
		D = V
		goto d
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = cw
	if cw != 0 {
		D = V
		goto d
	}
	cx = V
	goto S
g:
	if C != 0 {
		V = C
		goto X
	}
	f = b
	g = 193
	h = d
	goto a
bu:
	ct = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if cr != 0 {
		goto bv
	}
	cu = ct
bw:
	eF = m.Env.PyLong_FromLong(m, cu+2)
	a = m.M
	C = eF
	goto g
bs:
	eC = m.G27
	if cp != eC {
		goto bx
	}
	eV = *(*float64)(unsafe.Add(a, uint32(b)+8))
	eD = m.Env.PyFloat_FromDouble(m, base.F64_add(eV, float64(2)))
	a = m.M
	C = eD
	goto g
bt:
	cr = aL & 2
	cs = int32(uint32(aL) >> 3)
	if cs == 1 {
		goto bu
	}
	if cs != 2 {
		goto by
	}
	eQ = int64(*(*uint32)(unsafe.Add(a, uint32(b)+16)))
	eR = int64(*(*uint32)(unsafe.Add(a, uint32(b)+12)))
	cV = eQ<<30 | eR
	if cr != 0 {
		goto bz
	}
	cW = cV
bA:
	ex = m.Env.PyLong_FromLongLong(m, cW+2)
	a = m.M
	C = ex
	goto g
by:
	ey = m.G26
	ez = *(*int32)(unsafe.Add(a, uint32(ey)+48))
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	eB = m.T0[eA].(func(*base.Module, int32, int32) int32)(m, b, B)
	a = m.M
	C = eB
	goto g
bz:
	cW = 0 - cV
	goto bA
bx:
	eE = m.Env.PyNumber_InPlaceAdd(m, b, B)
	a = m.M
	C = eE
	goto g
bv:
	cu = 0 - ct
	goto bw
}
func Fn8185(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ak, c4, b, aK, c5, al, c6, F, aL, aM, c7, c8, c9, am, G, da int32
	var aN, aO, s, db, aP, aQ, aR, c, aS, dc, aT, aU, t, an, aV, aW int32
	var ao, dd, o, ap, de, Q, aq, aX, aY, aZ, a0, H, a1, a2, a3, a4 int32
	var R, S, a5, a6, a7, a8, a9, ba, ar, bb, bc, bd, I, df, as, u int32
	var dg, be, at, bf, au, bg, dh, T, d, e, bh, di, av, dj, J, bi int32
	var bj, dk, dl, dm, bk, l, dn, bl, do, bm, dp, dq, i, bn, bo, dr int32
	var ds, x, K, bp, bq, aw, ax, br, bs, p, v, U, V, bt, f, bu int32
	var bv, bw, bx, W, dt, du, dv, ay, by, bz, az, dw, aA, L, bA, bB int32
	var bC, dx, aB, dy, N, bD, bE, dz, dA, dB, bF, n, dC, bG, dD, bH int32
	var dE, dF, j, bI, bJ, dG, dH, y, O, bK, bL, aC, aD, bM, bN, q int32
	var w, X, Y, bO, g, bP, bQ, bR, bS, Z, dI, dJ, dK, aE, bT, bU int32
	var aF, dL, aG, P, bV, aa, bW, bX, bY, bZ, b0, ab, aH, b1, b2, b3 int32
	var b4, b5, b6, dM, b7, dN, b8, dO, dP, dQ, b9, dR, dS, dT, dU, z int32
	var ca, cb, cc, cd, dV, dW, ce, cf, dX, dY, k, ac, cg, ch, r, ci int32
	var ad, cj, ck, cl, ae, cm, cn, co, cp, cq, cr, A, B, C, D, dZ int32
	var cs, d0, d1, d2, ct, d3, d4, d5, d6, h, cu, cv, cw, cx, d7, d8 int32
	var d9, ea, eb, aI, cy, cz, ec, aJ, cA, cB, cC, cD, cE, cF, cG, af int32
	var cH, cI, cJ, cK, cL, cM, cN, cO, cP, cQ, ag, cR, cS, cT, cU, cV int32
	var cW, ah, cX, cY, ai, cZ, c0, aj, c1, c2, c3, E int32
	ak = 0
	c4 = m.G0
	b = c4 - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ak
	aK = m.G1
	c5 = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[120])))
	al = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[121])))
	c6 = *(*int32)(unsafe.Add(a, uint32(al)+12))
	F = m.Env.X_PyDict_GetItem_KnownHash(m, c5, al, c6)
	a = m.M
	if F == ak {
		goto ae
	}
	aL = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aL {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = aL + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = F
	G = F
ag:
	da = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(G)+4))
	aO = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[122])))
	s = m.Env.X_PyType_Lookup(m, aN, aO)
	a = m.M
	if s == 0 {
		goto ah
	}
	db = *(*int32)(unsafe.Add(a, uint32(s)+4))
	aP = *(*int32)(unsafe.Add(a, uint32(db)+136))
	if aP != 0 {
		goto ai
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aQ {
		c = s
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = aQ + 1
	c = s
D:
	aS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aS
	dc = m.G1
	aT = *(*int32)(unsafe.Add(a, uint32(G)+4))
	aU = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[123])))
	t = m.Env.X_PyType_Lookup(m, aT, aU)
	a = m.M
	if t == aS {
		goto aj
	}
	an = *(*int32)(unsafe.Add(a, uint32(t)+4))
	aV = *(*int32)(unsafe.Add(a, uint32(an)+136))
	if aV != 0 {
		goto ak
	}
	aW = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aW {
		o = t
		ap = an
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = aW + 1
	o = t
	ap = an
E:
	de = m.G28
	if ap == de {
		goto al
	}
	H = o
	a1 = 0
	a2 = b + 12
	a3 = -2147483648
am:
	a4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = a4
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = a1
	R = Fn7937(m, H, a2, a3)
	a = m.M
	S = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if S == a4 {
		goto g
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < a5 {
		goto g
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = a6
	if a6 != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
g:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	a7 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < a7 {
		goto F
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = a8
	if a8 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
F:
	if R == 0 {
		goto h
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < a9 {
		goto G
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = ba
	if ba != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
G:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+28))
	bb = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < bb {
		goto H
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = bc
	if bc != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
H:
	bd = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	I = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	df = *(*int32)(unsafe.Add(a, uint32(I)+92))
	as = df
an:
	u = *(*int32)(unsafe.Add(a, uint32(as)))
	if u == 0 {
		goto ao
	}
	dg = m.G5
	if u != dg {
		goto ap
	}
ao:
	be = *(*int32)(unsafe.Add(a, uint32(as)+4))
	if be != 0 {
		as = be
		goto an
	}
	at = 0
	T = at
	d = at
	e = at
aq:
	bh = m.G1
	di = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[120])))
	av = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[124])))
	dj = *(*int32)(unsafe.Add(a, uint32(av)+12))
	J = m.Env.X_PyDict_GetItem_KnownHash(m, di, av, dj)
	a = m.M
	if J == 0 {
		goto ar
	}
	bi = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bi {
		l = J
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = bi + 1
	l = J
I:
	dn = m.G1
	bl = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[125])))
	do = *(*int32)(unsafe.Add(a, uint32(l)+4))
	bm = *(*int32)(unsafe.Add(a, uint32(do)+72))
	if bm == 0 {
		goto as
	}
	dp = m.T0[bm].(func(*base.Module, int32, int32) int32)(m, l, bl)
	a = m.M
	i = dp
at:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	if i == 0 {
		k = l
		goto b
	}
	bn = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bn {
		goto J
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bo
	if bo != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
J:
	dr = *(*int32)(unsafe.Add(a, uint32(i)+4))
	ds = m.G28
	if dr == ds {
		goto au
	}
	p = 0
	v = i
	U = bd
	V = -2147483648
i:
	bt = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bt
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = p
	f = Fn7937(m, v, U, V)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if p == bt {
		goto j
	}
	bu = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bu {
		goto j
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bv
	if bv != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
j:
	bw = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bw {
		goto K
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bx
	if bx != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
K:
	W = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = W
	if f == W {
		k = W
		goto b
	}
	dt = *(*int32)(unsafe.Add(a, uint32(f)+4))
	du = m.G20
	if dt != du {
		goto L
	}
	dv = m.Env.PyUnstable_Object_IsUniquelyReferenced(m, f)
	a = m.M
	if dv == 0 {
		goto L
	}
	ay = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ay {
		bz = ay
		goto av
	}
	by = ay + 1
	*(*int32)(unsafe.Add(a, uint32(f))) = by
	bz = by
av:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	aA = bz
	L = f
aw:
	if 1073741823 < aA {
		goto M
	}
	bA = aA + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bA
	if bA != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
M:
	bB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bB
	bC = m.G1
	dx = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[120])))
	aB = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[126])))
	dy = *(*int32)(unsafe.Add(a, uint32(aB)+12))
	N = m.Env.X_PyDict_GetItem_KnownHash(m, dx, aB, dy)
	a = m.M
	if N == bB {
		goto ax
	}
	bD = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bD {
		n = N
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = bD + 1
	n = N
N:
	dC = m.G1
	bG = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[125])))
	dD = *(*int32)(unsafe.Add(a, uint32(n)+4))
	bH = *(*int32)(unsafe.Add(a, uint32(dD)+72))
	if bH == 0 {
		goto ay
	}
	dE = m.T0[bH].(func(*base.Module, int32, int32) int32)(m, n, bG)
	a = m.M
	j = dE
az:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j
	if j == 0 {
		k = n
		goto b
	}
	bI = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bI {
		goto O
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bJ
	if bJ != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
O:
	dG = *(*int32)(unsafe.Add(a, uint32(j)+4))
	dH = m.G28
	if dG == dH {
		goto aA
	}
	q = 0
	w = j
	X = bd
	Y = -2147483648
k:
	bO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bO
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = q
	g = Fn7937(m, w, X, Y)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	if q == bO {
		goto l
	}
	bP = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bP {
		goto l
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bQ
	if bQ != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
l:
	bR = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bR {
		goto P
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bS
	if bS != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
P:
	Z = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = Z
	if g == Z {
		k = Z
		goto b
	}
	dI = *(*int32)(unsafe.Add(a, uint32(g)+4))
	dJ = m.G20
	if dI != dJ {
		goto Q
	}
	dK = m.Env.PyUnstable_Object_IsUniquelyReferenced(m, g)
	a = m.M
	if dK == 0 {
		goto Q
	}
	aE = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aE {
		bU = aE
		goto aB
	}
	bT = aE + 1
	*(*int32)(unsafe.Add(a, uint32(g))) = bT
	bU = bT
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	aG = bU
	P = g
aC:
	if 1073741823 < aG {
		goto R
	}
	bV = aG + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bV
	if bV != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
R:
	aa = m.Env.PyNumber_Add(m, L, P)
	a = m.M
	if aa != 0 {
		goto aD
	}
	r = 0
e:
	ci = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ci
	ad = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if ad == ci {
		goto m
	}
	cj = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cj {
		goto m
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = ck
	if ck != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
m:
	cl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cl
	ae = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if ae == cl {
		goto n
	}
	cm = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cm {
		goto n
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = cn
	if cn != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
n:
	co = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = co
	if r == co {
		goto o
	}
	cp = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cp {
		goto o
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cq
	if cq != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
o:
	cr = m.G1
	Fn7925(m, cr+43630, 1666, cr+2114)
	a = m.M
	Fn7926(m, I, b+28, b+20, b+24)
	a = m.M
	A = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = A
	B = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = B
	C = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = C
	D = m.Env.PyTuple_FromArray(m, b+8, int32(3))
	a = m.M
	if D == 0 {
		goto p
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cs = *(*int32)(unsafe.Add(a, uint32(dZ)+64))
	if cs != 0 {
		goto aE
	}
	d0 = m.Env.PyObject_Call(m, c, D, int32(0))
	a = m.M
	h = d0
S:
	cu = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cu {
		goto T
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cv
	if cv != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
T:
	cw = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cw {
		goto U
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = cx
	if cx != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
U:
	if h == 0 {
		goto p
	}
	d7 = m.G11
	if h == d7 {
		goto V
	}
	d8 = m.G12
	if h == d8 {
		goto V
	}
	d9 = m.G5
	if h != d9 {
		goto aF
	}
V:
	ea = m.G11
	aI = base.B2i32(h == ea)
aG:
	cy = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cy {
		goto W
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cz
	if cz != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
W:
	if aI < 0 {
		goto p
	}
	if aI != 0 {
		goto aH
	}
	ec = m.Env.PyThreadState_Get(m)
	a = m.M
	Fn8015(m, ec, A, B, C)
	a = m.M
	aJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aJ
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aJ
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aJ
p:
	cQ = *(*int32)(unsafe.Add(a, uint32(I)+92))
	ag = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = T
	if ag == 0 {
		goto q
	}
	cR = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cR {
		goto q
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = cS
	if cS != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
q:
	if d == 0 {
		goto r
	}
	cT = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cT {
		goto r
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cU
	if cU != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
r:
	if e == 0 {
		goto a
	}
	cV = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cV {
		goto a
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cW
	if cW != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
a:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if ah == 0 {
		goto c
	}
	cX = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cX {
		goto c
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = cY
	if cY != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
c:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if ai == 0 {
		goto s
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < cZ {
		goto s
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = c0
	if c0 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
s:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if aj == 0 {
		goto t
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < c1 {
		goto t
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = c2
	if c2 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
t:
	c3 = m.G1
	Fn7925(m, c3+43630, 1665, c3+2114)
	a = m.M
	E = 0
d:
	m.G0 = b + 32
	return E
ae:
	aM = m.Env.PyErr_Occurred(m)
	a = m.M
	if aM == 0 {
		goto aI
	}
	c7 = m.G15
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	c9 = m.Env.PyErr_GivenExceptionMatches(m, aM, c8)
	a = m.M
	if c9 == 0 {
		goto c
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aI:
	am = Fn7944(m, al)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = am
	if am == 0 {
		goto c
	}
	G = am
	goto ag
b:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if ac == 0 {
		r = k
		goto e
	}
	cg = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cg {
		r = k
		goto e
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = ch
	if ch != 0 {
		r = k
		goto e
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
	r = k
	goto e
f:
	k = 0
	goto b
ah:
	dX = m.G4
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	m.Env.PyErr_SetObject(m, dY, aO)
	a = m.M
	goto a
ai:
	aR = m.T0[aP].(func(*base.Module, int32, int32, int32) int32)(m, s, G, aN)
	a = m.M
	if aR == 0 {
		goto a
	}
	c = aR
	goto D
h:
	ce = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ce {
		goto a
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cf
	if cf != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto a
aj:
	dV = m.G4
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	m.Env.PyErr_SetObject(m, dW, aU)
	a = m.M
	goto h
ak:
	ao = m.T0[aV].(func(*base.Module, int32, int32, int32) int32)(m, t, G, aT)
	a = m.M
	if ao == 0 {
		goto h
	}
	dd = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	o = ao
	ap = dd
	goto E
al:
	Q = *(*int32)(unsafe.Add(a, uint32(o)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = Q
	aq = *(*int32)(unsafe.Add(a, uint32(o)+8))
	aX = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < aX {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = aX + 1
aJ:
	aY = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < aY {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = aY + 1
aK:
	aZ = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aZ {
		goto X
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = a0
	if a0 != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
X:
	H = aq
	a1 = Q
	a2 = b + 8
	a3 = 1
	goto am
ap:
	bf = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bf {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = bf + 1
aL:
	au = *(*int32)(unsafe.Add(a, uint32(u)+4))
	bg = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < bg {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = bg + 1
aM:
	dh = m.Env.PyException_GetTraceback(m, u)
	a = m.M
	T = u
	d = au
	e = dh
	goto aq
ar:
	bj = m.Env.PyErr_Occurred(m)
	a = m.M
	if bj == 0 {
		goto aN
	}
	dk = m.G15
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	dm = m.Env.PyErr_GivenExceptionMatches(m, bj, dl)
	a = m.M
	if dm == 0 {
		goto f
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aN:
	bk = Fn7944(m, av)
	a = m.M
	if bk == 0 {
		goto f
	}
	l = bk
	goto I
as:
	dq = m.Env.PyObject_GetAttr(m, l, bl)
	a = m.M
	i = dq
	goto at
au:
	x = *(*int32)(unsafe.Add(a, uint32(i)+8))
	K = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bp = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bp {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = bp + 1
aO:
	bq = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bq {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = bq + 1
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = x
	aw = 1
	ax = b + 8
	br = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < br {
		p = K
		v = x
		U = ax
		V = aw
		goto i
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bs
	if bs != 0 {
		p = K
		v = x
		U = ax
		V = aw
		goto i
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	p = K
	v = x
	U = ax
	V = aw
	goto i
L:
	az = m.Env.PySequence_List(m, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = az
	if az == 0 {
		k = W
		goto b
	}
	dw = *(*int32)(unsafe.Add(a, uint32(f)))
	aA = dw
	L = az
	goto aw
ax:
	bE = m.Env.PyErr_Occurred(m)
	a = m.M
	if bE == 0 {
		goto aQ
	}
	dz = m.G15
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	dB = m.Env.PyErr_GivenExceptionMatches(m, bE, dA)
	a = m.M
	if dB == 0 {
		goto f
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aQ:
	bF = Fn7944(m, aB)
	a = m.M
	if bF == 0 {
		goto f
	}
	n = bF
	goto N
ay:
	dF = m.Env.PyObject_GetAttr(m, n, bG)
	a = m.M
	j = dF
	goto az
aA:
	y = *(*int32)(unsafe.Add(a, uint32(j)+8))
	O = *(*int32)(unsafe.Add(a, uint32(j)+12))
	bK = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bK {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = bK + 1
aR:
	bL = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bL {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = bL + 1
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = y
	aC = 1
	aD = b + 8
	bM = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bM {
		q = O
		w = y
		X = aD
		Y = aC
		goto k
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bN
	if bN != 0 {
		q = O
		w = y
		X = aD
		Y = aC
		goto k
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	q = O
	w = y
	X = aD
	Y = aC
	goto k
Q:
	aF = m.Env.PySequence_List(m, g)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aF
	if aF == 0 {
		k = Z
		goto b
	}
	dL = *(*int32)(unsafe.Add(a, uint32(g)))
	aG = dL
	P = aF
	goto aC
aD:
	bW = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bW {
		goto Y
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bX
	if bX != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	bY = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bY {
		goto Z
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bZ
	if bZ != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
Z:
	b0 = *(*int32)(unsafe.Add(a, uint32(I)+92))
	ab = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = T
	aH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aH
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aH
	if ab == aH {
		goto u
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < b1 {
		goto u
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = b2
	if b2 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
u:
	if d == 0 {
		goto v
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < b3 {
		goto v
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = b4
	if b4 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
v:
	if e == 0 {
		goto w
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < b5 {
		goto w
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = b6
	if b6 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
w:
	dM = m.G1
	b7 = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[127])))
	dN = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b8 = *(*int32)(unsafe.Add(a, uint32(dN)+64))
	if b8 != 0 {
		goto aT
	}
	dO = m.Env.PyObject_Call(m, c, b7, int32(0))
	a = m.M
	z = dO
aa:
	ca = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ca {
		goto ab
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cb
	if cb != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ab:
	if z == 0 {
		goto a
	}
	cc = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < cc {
		E = aa
		goto d
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = cd
	if cd != 0 {
		E = aa
		goto d
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	E = aa
	goto d
aT:
	dP = m.G1
	dQ = m.Env.Py_EnterRecursiveCall(m, dP+9520)
	a = m.M
	if dQ != 0 {
		goto ac
	}
	b9 = m.T0[b8].(func(*base.Module, int32, int32, int32) int32)(m, c, b7, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if b9 != 0 {
		z = b9
		goto aa
	}
	dR = m.Env.PyErr_Occurred(m)
	a = m.M
	if dR != 0 {
		goto ac
	}
	dS = m.G1
	dT = m.G16
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	m.Env.PyErr_SetString(m, dU, dS+36487)
	a = m.M
ac:
	z = 0
	goto aa
aE:
	d1 = m.G1
	d2 = m.Env.Py_EnterRecursiveCall(m, d1+9520)
	a = m.M
	if d2 != 0 {
		goto ad
	}
	ct = m.T0[cs].(func(*base.Module, int32, int32, int32) int32)(m, c, D, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if ct != 0 {
		h = ct
		goto S
	}
	d3 = m.Env.PyErr_Occurred(m)
	a = m.M
	if d3 != 0 {
		goto ad
	}
	d4 = m.G1
	d5 = m.G16
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	m.Env.PyErr_SetString(m, d6, d4+36487)
	a = m.M
ad:
	h = 0
	goto S
aF:
	eb = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	aI = eb
	goto aG
aH:
	if A == 0 {
		goto x
	}
	cA = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cA {
		goto x
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = cB
	if cB != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
x:
	if B == 0 {
		goto y
	}
	cC = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cC {
		goto y
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = cD
	if cD != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
y:
	if C == 0 {
		goto z
	}
	cE = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < cE {
		goto z
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = cF
	if cF != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
z:
	cG = *(*int32)(unsafe.Add(a, uint32(I)+92))
	af = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = T
	if af == 0 {
		goto A
	}
	cH = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < cH {
		goto A
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = cI
	if cI != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
A:
	if d == 0 {
		goto B
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cJ {
		goto B
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cK
	if cK != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
B:
	if e == 0 {
		goto C
	}
	cL = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cL {
		goto C
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cM
	if cM != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
C:
	cN = m.G5
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	if 1073741823 < cO {
		E = cN
		goto d
	}
	cP = m.G5
	*(*int32)(unsafe.Add(a, uint32(cP))) = cO + 1
	E = cP
	goto d
}
func Fn8816(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var a4, dx, b, dy, aF, aG, a5, aH, dz, dA, t, ag, dB, dC, dD, ah int32
	var a6, y, a7, dE, aI, dF, N, a8, dG, ai, dH, dI, dJ, a9, ba, bb int32
	var bc, dK, dL, dM, aJ, dN, aK, O, bd, dO, dP, be, dQ, aL, dR, P int32
	var bf, bg, dS, dT, dU, bh, o, dV, bi, dW, bj, dX, dY, k, bk, bl int32
	var bm, dZ, aM, d0, Q, bn, bo, d1, d2, d3, bp, p, d4, bq, d5, br int32
	var d6, d7, z, bs, bt, d8, d9, aN, aO, bu, bv, bw, bx, by, A, R int32
	var bz, ea, eb, B, bA, bB, bC, bD, bE, bF, bG, bH, ec, ed, ee, bI int32
	var bJ, bK, bL, ef, aP, eg, S, bM, bN, eh, ei, ej, bO, q, ek, bP int32
	var el, bQ, em, en, r, bR, bS, eo, ep, aQ, aR, bT, bU, bV, bW, bX int32
	var C, T, bY, c, bZ, b0, b1, b2, b3, b4, eq, er, es, et, b5, b6 int32
	var aj, b7, b8, b9, ca, ak, cb, cc, aS, eu, ev, e, cd, ce, cf, ew int32
	var ex, cg, ch, al, ci, ey, cj, aT, ck, cl, U, ez, eA, eB, eC, cm int32
	var cn, co, eD, eE, eF, am, cp, aU, cq, cr, aV, cs, V, W, ct, cu int32
	var n, cv, cw, cx, eG, aW, s, X, eH, eI, cy, cz, cA, cB, cC, l int32
	var d, eJ, eK, eL, eM, cD, an, eN, cE, eO, eP, cF, cG, cH, aX, f int32
	var eQ, cI, eR, eS, eT, eU, Y, aY, cJ, cK, eV, cL, eW, eX, eY, eZ int32
	var e0, cM, e1, cN, e2, Z, cO, e3, cP, D, E, F, G, H, cQ, cR int32
	var ao, cS, cT, e4, e5, cU, cV, cW, u, ap, cX, cY, cZ, c0, c1, e6 int32
	var c2, c3, e7, e8, e9, aZ, aq, ar, c4, c5, c6, c7, c8, c9, da, db int32
	var I, J, K, L, dc, as, at, au, av, dd, de, aa, ab, ac, aw, ax int32
	var ay, df, dg, az, dh, di, dj, dk, dl, ad, ae, dm, g, h, i, j int32
	var dn, a0, a1, a2, a3, aA, aB, aC, aD, do, dp, v, w, x, dq, dr int32
	var ds, dt, aE, du, dv, dw, af int32
	var fa int64
	_, _, _, _, _ = dD, dJ, eC, eF, e9
	a4 = 0
	dx = m.G0
	b = dx - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = a4
	dy = m.G1
	fa = *(*int64)(unsafe.Add(a, uint32(dy)+uint32(_consts[128])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = fa
	if l3 == a4 {
		goto u
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aF < 0 {
		goto b
	}
	if aF == 0 {
		goto u
	}
	switch l2 {
	case 0:
		goto v
	case 1:
		goto aj
	default:
	}
ak:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	ai = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ai + 4339
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ai + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ai + 89434
	dH = m.G13
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	dJ = m.Env.PyErr_Format(m, dI, ai+88888, b+48)
	a = m.M
b:
	dw = m.G1
	Fn8555(m, dw+4326, 1265, dw+2168)
	a = m.M
	af = 0
f:
	m.G0 = b + 128
	return af
g:
	if w == 0 {
		goto m
	}
	dq = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < dq {
		goto m
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = dr
	if dr != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
m:
	if x == 0 {
		goto n
	}
	ds = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ds {
		goto n
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = dt
	if dt != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
n:
	aE = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aE == 0 {
		af = v
		goto f
	}
	du = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < du {
		af = v
		goto f
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = dv
	if dv != 0 {
		af = v
		goto f
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
	af = v
	goto f
w:
	do = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < do {
		v = aB
		w = aC
		x = aD
		goto g
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = dp
	if dp != 0 {
		v = aB
		w = aC
		x = aD
		goto g
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
	v = aB
	w = aC
	x = aD
	goto g
x:
	if a0 == 0 {
		v = a1
		w = a2
		x = a3
		goto g
	}
	aA = a0
	aB = a1
	aC = a2
	aD = a3
	goto w
a:
	dn = m.G1
	Fn8555(m, dn+4326, j, dn+2168)
	a = m.M
	a0 = g
	a1 = 0
	a2 = h
	a3 = i
	goto x
d:
	dm = 0
	g = ad
	h = dm
	i = dm
	j = ae
	goto a
y:
	ad = 0
	ae = 1268
	goto d
o:
	ad = 0
	ae = 1269
	goto d
z:
	m.Env.X_Py_Dealloc(m, di)
	a = m.M
	g = dh
	h = dj
	i = dk
	j = dl
	goto a
A:
	df = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < df {
		ad = aw
		ae = ay
		goto d
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = dg
	az = 0
	if dg != 0 {
		g = aw
		h = az
		i = az
		j = ay
		goto a
	}
	dh = aw
	di = ax
	dj = az
	dk = az
	dl = ay
	goto z
h:
	if ac == 0 {
		ad = aa
		ae = ab
		goto d
	}
	aw = aa
	ax = ac
	ay = ab
	goto A
B:
	dd = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < dd {
		aa = as
		ab = au
		ac = av
		goto h
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = de
	if de != 0 {
		aa = as
		ab = au
		ac = av
		goto h
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
	aa = as
	ab = au
	ac = av
	goto h
C:
	dc = 0
	as = dc
	at = k
	au = 1269
	av = dc
	goto B
D:
	ad = 0
	ae = 1271
	goto d
e:
	if J == 0 {
		aa = I
		ab = K
		ac = L
		goto h
	}
	as = I
	at = J
	au = K
	av = L
	goto B
E:
	m.Env.X_Py_Dealloc(m, c8)
	a = m.M
	I = c7
	J = c9
	K = da
	L = db
	goto e
al:
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = c5
	c6 = 1273
	if c5 != 0 {
		I = c
		J = aq
		K = c6
		L = ar
		goto e
	}
	c7 = c
	c8 = s
	c9 = aq
	da = c6
	db = ar
	goto E
am:
	g = c
	h = 0
	i = aZ
	j = 1273
	goto a
F:
	c4 = *(*int32)(unsafe.Add(a, uint32(s)))
	if c4 <= 1073741823 {
		goto al
	}
	I = c
	J = aq
	K = 1273
	L = ar
	goto e
G:
	c0 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < c0 {
		goto H
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = c1
	if c1 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
H:
	e6 = Fn8717(m)
	a = m.M
	if e6 != 0 {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = cZ
	c2 = m.G1
	if s != 0 {
		goto ao
	}
	c3 = 18628
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = c2 + c3
	e7 = m.G38
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)))
	e9 = m.Env.PyErr_Format(m, e8, c2+37992, b+32)
	a = m.M
an:
	aZ = 0
	if s == aZ {
		goto am
	}
	aq = aZ
	ar = 0
	goto F
p:
	ap = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if ap != 0 {
		goto aq
	}
	g = c
	h = l
	i = u
	j = 1276
	goto a
i:
	cS = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cS {
		goto I
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cT
	if cT != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
I:
	if ao == 0 {
		u = d
		goto p
	}
	e4 = m.G1
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)+uint32(_consts[131])))
	cU = m.Env.PyNumber_Add(m, e5, d)
	a = m.M
	if cU != 0 {
		goto ar
	}
	g = c
	h = l
	i = d
	j = 1275
	goto a
j:
	cQ = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < cQ {
		g = D
		h = F
		i = G
		j = H
		goto a
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = cR
	if cR == 0 {
		dh = D
		di = E
		dj = F
		dk = G
		dl = H
		goto z
	}
	g = D
	h = F
	i = G
	j = H
	goto a
J:
	if cb == 0 {
		goto as
	}
	cc = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cc {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cc + 1
at:
	aS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aS
	eu = m.G1
	ev = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = c
	e = m.Env.PyObject_VectorcallMethod(m, ev, b+112, int32(-2147483647), aS)
	a = m.M
	cd = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cd {
		goto K
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ce
	if ce != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
K:
	if e != 0 {
		goto au
	}
	g = c
	h = aS
	i = 0
	j = 1273
	goto a
L:
	b7 = *(*int32)(unsafe.Add(a, uint32(aj)))
	if b7 <= 1073741823 {
		goto av
	}
	b8 = 0
	I = b8
	J = k
	K = 1269
	L = b8
	goto e
c:
	bL = m.G1
	ef = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[129])))
	aP = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[130])))
	eg = *(*int32)(unsafe.Add(a, uint32(aP)+12))
	S = m.Env.X_PyDict_GetItem_KnownHash(m, ef, aP, eg)
	a = m.M
	if S == 0 {
		goto aw
	}
	bM = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bM {
		q = S
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = bM + 1
	q = S
M:
	ek = m.G1
	bP = *(*int32)(unsafe.Add(a, uint32(ek)+uint32(_consts[133])))
	el = *(*int32)(unsafe.Add(a, uint32(q)+4))
	bQ = *(*int32)(unsafe.Add(a, uint32(el)+72))
	if bQ == 0 {
		goto ax
	}
	em = m.T0[bQ].(func(*base.Module, int32, int32) int32)(m, q, bP)
	a = m.M
	r = em
ay:
	if r != 0 {
		goto az
	}
	aw = 0
	ax = q
	ay = 1271
	goto A
q:
	be = m.G1
	dQ = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[129])))
	aL = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[134])))
	dR = *(*int32)(unsafe.Add(a, uint32(aL)+12))
	P = m.Env.X_PyDict_GetItem_KnownHash(m, dQ, aL, dR)
	a = m.M
	if P == 0 {
		goto aA
	}
	bf = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bf {
		o = P
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = bf + 1
	o = P
N:
	dV = m.G1
	bi = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[135])))
	dW = *(*int32)(unsafe.Add(a, uint32(o)+4))
	bj = *(*int32)(unsafe.Add(a, uint32(dW)+72))
	if bj == 0 {
		goto aB
	}
	dX = m.T0[bj].(func(*base.Module, int32, int32) int32)(m, o, bi)
	a = m.M
	k = dX
aC:
	if k == 0 {
		aj = o
		goto L
	}
	bk = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bk {
		goto O
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bl
	if bl != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
O:
	bm = m.G1
	dZ = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[129])))
	aM = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[134])))
	d0 = *(*int32)(unsafe.Add(a, uint32(aM)+12))
	Q = m.Env.X_PyDict_GetItem_KnownHash(m, dZ, aM, d0)
	a = m.M
	if Q == 0 {
		goto aD
	}
	bn = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bn {
		p = Q
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = bn + 1
	p = Q
P:
	d4 = m.G1
	bq = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[136])))
	d5 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	br = *(*int32)(unsafe.Add(a, uint32(d5)+72))
	if br == 0 {
		goto aE
	}
	d6 = m.T0[br].(func(*base.Module, int32, int32) int32)(m, p, bq)
	a = m.M
	z = d6
aF:
	if z == 0 {
		aj = p
		goto L
	}
	bs = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bs {
		goto Q
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bt
	if bt != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
Q:
	d8 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	d9 = m.G28
	if d8 == d9 {
		goto aG
	}
	by = b + 116
	A = 0
	R = k
	bz = -2147483646
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = z
	ea = m.G1
	eb = *(*int32)(unsafe.Add(a, uint32(ea)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = eb
	B = Fn8545(m, R, by, bz)
	a = m.M
	if A == 0 {
		goto r
	}
	bA = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bA {
		goto r
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bB
	if bB != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
r:
	bC = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bC {
		goto R
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bD
	if bD != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
R:
	bE = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bE {
		goto S
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bF
	if bF != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
S:
	if B == 0 {
		goto o
	}
	bG = 0
	bH = m.G1
	ec = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[129])))
	ed = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[130])))
	ee = m.Env.PyDict_SetItem(m, ec, ed, B)
	a = m.M
	if bG <= ee {
		goto aI
	}
	bI = 0
	D = bG
	E = B
	F = bI
	G = bI
	H = 1269
	goto j
T:
	if 1073741823 < aK {
		goto U
	}
	bd = aK + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bd
	if bd != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	dO = m.G5
	if O == dO {
		goto q
	}
	goto c
aJ:
	bc = m.Env.PyErr_Occurred(m)
	a = m.M
	if bc == 0 {
		goto aK
	}
	dK = m.G15
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	dM = m.Env.PyErr_GivenExceptionMatches(m, bc, dL)
	a = m.M
	if dM == 0 {
		goto y
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aK:
	aJ = Fn8562(m, aI)
	a = m.M
	if aJ == 0 {
		goto y
	}
	dN = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aK = dN
	O = aJ
	goto T
aL:
	bb = a8 + 1
	*(*int32)(unsafe.Add(a, uint32(N))) = bb
	aK = bb
	O = N
	goto T
aM:
	if t == 0 {
		goto b
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < a9 {
		goto b
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ba
	if ba != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	goto b
s:
	a7 = m.G1
	dE = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[129])))
	aI = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[130])))
	dF = *(*int32)(unsafe.Add(a, uint32(aI)+12))
	N = m.Env.X_PyDict_GetItem_KnownHash(m, dE, aI, dF)
	a = m.M
	if N == 0 {
		goto aJ
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(N)))
	if a8 < 1073741824 {
		goto aL
	}
	dG = m.G5
	if N == dG {
		goto q
	}
	goto c
u:
	if l2 != 1 {
		goto ak
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l1)))
	a6 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < a6 {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = a6 + 1
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ah
	y = ah
	goto s
v:
	aH = 0
	dz = m.G1
	dA = Fn8685(m, l3, l1+l2<<2, b+112, aH, b+108, l2, aF, dz+4339, aH)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if dA < aH {
		goto aM
	}
	if l2 != 0 {
		y = t
		goto s
	}
	if t != 0 {
		y = t
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(b+96))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 1
	ag = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ag + 4339
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ag + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ag + 89434
	dB = m.G13
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	dD = m.Env.PyErr_Format(m, dC, ag+88888, b+80)
	a = m.M
	goto b
aj:
	aG = *(*int32)(unsafe.Add(a, uint32(l1)))
	a5 = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < a5 {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = a5 + 1
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aG
	goto v
U:
	dP = m.G5
	if O != dP {
		goto c
	}
	goto q
aA:
	bg = m.Env.PyErr_Occurred(m)
	a = m.M
	if bg == 0 {
		goto aP
	}
	dS = m.G15
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	dU = m.Env.PyErr_GivenExceptionMatches(m, bg, dT)
	a = m.M
	if dU == 0 {
		goto o
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aP:
	bh = Fn8562(m, aL)
	a = m.M
	if bh == 0 {
		goto o
	}
	o = bh
	goto N
aB:
	dY = m.Env.PyObject_GetAttr(m, o, bi)
	a = m.M
	k = dY
	goto aC
aD:
	bo = m.Env.PyErr_Occurred(m)
	a = m.M
	if bo == 0 {
		goto aQ
	}
	d1 = m.G15
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	d3 = m.Env.PyErr_GivenExceptionMatches(m, bo, d2)
	a = m.M
	if d3 == 0 {
		goto C
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aQ:
	bp = Fn8562(m, aM)
	a = m.M
	if bp == 0 {
		goto C
	}
	p = bp
	goto P
aE:
	d7 = m.Env.PyObject_GetAttr(m, p, bq)
	a = m.M
	z = d7
	goto aF
aG:
	aN = *(*int32)(unsafe.Add(a, uint32(k)+8))
	aO = *(*int32)(unsafe.Add(a, uint32(k)+12))
	bu = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < bu {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = bu + 1
aR:
	bv = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < bv {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = bv + 1
aS:
	bw = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bw {
		goto V
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bx
	if bx != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
V:
	by = b + 112
	A = aO
	R = aN
	bz = 3
	goto aH
aI:
	bJ = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bJ {
		goto c
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bK
	if bK != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	goto c
aw:
	bN = m.Env.PyErr_Occurred(m)
	a = m.M
	if bN == 0 {
		goto aT
	}
	eh = m.G15
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	ej = m.Env.PyErr_GivenExceptionMatches(m, bN, ei)
	a = m.M
	if ej == 0 {
		goto D
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aT:
	bO = Fn8562(m, aP)
	a = m.M
	if bO == 0 {
		goto D
	}
	q = bO
	goto M
ax:
	en = m.Env.PyObject_GetAttr(m, q, bP)
	a = m.M
	r = en
	goto ay
az:
	bR = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bR {
		goto W
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bS
	if bS != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
W:
	eo = *(*int32)(unsafe.Add(a, uint32(r)+4))
	ep = m.G28
	if eo == ep {
		goto aU
	}
	bX = b + 116
	C = 0
	T = r
	bY = -2147483647
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = C
	c = Fn8545(m, T, bX, bY)
	a = m.M
	if C == 0 {
		goto t
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bZ {
		goto t
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = b0
	if b0 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
t:
	b1 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < b1 {
		goto X
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = b2
	if b2 != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
X:
	b3 = 0
	if c != 0 {
		goto aW
	}
	b4 = 0
	g = b4
	h = b3
	i = b4
	j = 1271
	goto a
aU:
	aQ = *(*int32)(unsafe.Add(a, uint32(r)+8))
	aR = *(*int32)(unsafe.Add(a, uint32(r)+12))
	bT = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < bT {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = bT + 1
aX:
	bU = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < bU {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = bU + 1
aY:
	bV = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bV {
		goto Y
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bW
	if bW != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
Y:
	bX = b + 112
	C = aR
	T = aQ
	bY = 2
	goto aV
aW:
	eq = m.G11
	if c == eq {
		goto Z
	}
	er = m.G12
	if c == er {
		goto Z
	}
	es = m.G5
	if c != es {
		goto aZ
	}
Z:
	et = m.G11
	cb = base.B2i32(c == et)
	goto J
aZ:
	b5 = 0
	b6 = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if b5 <= b6 {
		cb = b6
		goto J
	}
	g = c
	h = 0
	i = b5
	j = 1272
	goto a
av:
	b9 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = b9
	ca = 1269
	ak = 0
	if b9 != 0 {
		I = ak
		J = k
		K = ca
		L = ak
		goto e
	}
	c7 = ak
	c8 = aj
	c9 = k
	da = ca
	db = ak
	goto E
aa:
	if cH == 0 {
		u = d
		goto p
	}
	aX = 0
	f = Fn8709(m, d, aX, aX)
	a = m.M
	if f != 0 {
		goto a0
	}
	g = c
	h = l
	i = d
	j = 1274
	goto a
as:
	an = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if an != 0 {
		goto a1
	}
	g = c
	h = b3
	i = 0
	j = 1277
	goto a
au:
	cf = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ew = m.G21
	if cf == ew {
		goto a2
	}
	ex = m.G20
	if cf != ex {
		goto a3
	}
	cg = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if cg != 2 {
		U = cg
		goto ab
	}
	ch = *(*int32)(unsafe.Add(a, uint32(e)+12))
	al = *(*int32)(unsafe.Add(a, uint32(ch)))
	ci = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < ci {
		cj = ch
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = ci + 1
	ey = *(*int32)(unsafe.Add(a, uint32(e)+12))
	cj = ey
a4:
	aT = *(*int32)(unsafe.Add(a, uint32(cj)+4))
	ck = *(*int32)(unsafe.Add(a, uint32(aT)))
	if ck <= 1073741823 {
		cr = al
		aV = aT
		cs = ck
		goto ac
	}
	V = al
	W = aT
ad:
	ct = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ct {
		l = V
		d = W
		goto k
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cu
	if cu == 0 {
		cA = e
		cB = V
		cC = W
		goto ae
	}
	l = V
	d = W
k:
	eJ = m.G11
	if d == eJ {
		goto af
	}
	eK = m.G12
	if d == eK {
		goto af
	}
	eL = m.G5
	if d != eL {
		goto a5
	}
af:
	eM = m.G11
	cH = base.B2i32(d == eM)
	goto aa
ae:
	m.Env.X_Py_Dealloc(m, cA)
	a = m.M
	l = cB
	d = cC
	goto k
a6:
	cw = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cw {
		goto ag
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cx
	if cx != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
ag:
	eG = *(*int32)(unsafe.Add(a, uint32(n)+4))
	aW = *(*int32)(unsafe.Add(a, uint32(eG)+112))
	s = m.T0[aW].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	if s != 0 {
		goto a7
	}
	cZ = 0
	goto G
ah:
	cv = 0
	D = c
	E = e
	F = cv
	G = cv
	H = 1273
	goto j
a3:
	n = m.Env.PyObject_GetIter(m, e)
	a = m.M
	if n != 0 {
		goto a6
	}
	goto ah
ac:
	*(*int32)(unsafe.Add(a, uint32(aV))) = cs + 1
	V = cr
	W = aV
	goto ad
a8:
	am = *(*int32)(unsafe.Add(a, uint32(e)+16))
	cp = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < cp {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = cp + 1
a9:
	aU = *(*int32)(unsafe.Add(a, uint32(e)+20))
	cq = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741824 <= cq {
		V = am
		W = aU
		goto ad
	}
	cr = am
	aV = aU
	cs = cq
	goto ac
ab:
	if U < 3 {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	ez = m.G1
	eA = m.G38
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	eC = m.Env.PyErr_Format(m, eB, ez+88972, b)
	a = m.M
	goto ah
a2:
	cl = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if cl == 2 {
		goto a8
	}
	U = cl
	goto ab
ba:
	cm = 0
	if U < cm {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = U
	cn = m.G1
	if U == 1 {
		goto bc
	}
	co = 18628
bd:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cn + co
	eD = m.G38
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	eF = m.Env.PyErr_Format(m, eE, cn+37992, b+16)
	a = m.M
bb:
	D = c
	E = e
	F = cm
	G = 0
	H = 1273
	goto j
bc:
	co = 89434
	goto bd
a7:
	X = m.T0[aW].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	if X == 0 {
		cZ = 1
		goto G
	}
	eH = m.T0[aW].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	eI = Fn8715(m, eH, 2)
	a = m.M
	if eI < 0 {
		aq = X
		ar = n
		goto F
	}
	cy = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cy {
		l = s
		d = X
		goto k
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cz
	if cz != 0 {
		l = s
		d = X
		goto k
	}
	cA = n
	cB = s
	cC = X
	goto ae
a5:
	cD = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if 0 <= cD {
		cH = cD
		goto aa
	}
	g = c
	h = l
	i = d
	j = 1274
	goto a
a1:
	eN = m.G5
	cE = *(*int32)(unsafe.Add(a, uint32(eN)))
	if 1073741823 < cE {
		goto be
	}
	eO = m.G5
	*(*int32)(unsafe.Add(a, uint32(eO))) = cE + 1
be:
	eP = m.G5
	*(*int32)(unsafe.Add(a, uint32(an)+16)) = eP
	cF = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cF {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = cF + 1
bf:
	*(*int32)(unsafe.Add(a, uint32(an)+20)) = y
	cG = 0
	a0 = c
	a1 = an
	a2 = cG
	a3 = cG
	goto x
a0:
	eQ = m.G1
	cI = *(*int32)(unsafe.Add(a, uint32(eQ)+uint32(_consts[131])))
	if f == cI {
		ao = aX
		goto i
	}
	eR = m.G5
	if f == eR {
		ao = 1
		goto i
	}
	eS = *(*int32)(unsafe.Add(a, uint32(f)+4))
	eT = m.G10
	if eS != eT {
		goto bg
	}
	eU = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if eU != 1 {
		goto bh
	}
	Y = *(*int32)(unsafe.Add(a, uint32(f)+16))
	aY = Y & 32
	cJ = int32(uint32(Y)>>2) & 7
	if cJ == 1 {
		goto bi
	}
	if cJ != 2 {
		goto bj
	}
	if aY == 0 {
		goto bk
	}
	if Y&64 != 0 {
		goto bl
	}
	cK = 28
bm:
	eV = int32(*(*uint16)(unsafe.Add(a, uint32(f+cK))))
	Z = eV
l:
	if Z == 47 {
		cO = 2
		goto bn
	}
bh:
	cO = 3
bn:
	ao = base.B2i32(3 == cO)
	goto i
bg:
	e3 = m.Env.PyObject_RichCompare(m, f, cI, int32(3))
	a = m.M
	cP = Fn8699(m, e3)
	a = m.M
	if 0 <= cP {
		ao = cP
		goto i
	}
	D = c
	E = f
	F = l
	G = d
	H = 1274
	goto j
bj:
	if aY == 0 {
		goto bo
	}
	if Y&64 != 0 {
		goto bp
	}
	cM = 28
bq:
	cN = f + cM
br:
	e2 = *(*int32)(unsafe.Add(a, uint32(cN)))
	Z = e2
	goto l
bk:
	eZ = *(*int32)(unsafe.Add(a, uint32(f)+28))
	e0 = int32(*(*uint16)(unsafe.Add(a, uint32(eZ))))
	Z = e0
	goto l
bi:
	if aY == 0 {
		goto bs
	}
	if Y&64 != 0 {
		goto bt
	}
	cL = 28
bu:
	eW = int32(*(*uint8)(unsafe.Add(a, uint32(f+cL))))
	Z = eW
	goto l
bl:
	cK = 20
	goto bm
bs:
	eX = *(*int32)(unsafe.Add(a, uint32(f)+28))
	eY = int32(*(*uint8)(unsafe.Add(a, uint32(eX))))
	Z = eY
	goto l
bt:
	cL = 20
	goto bu
bo:
	e1 = *(*int32)(unsafe.Add(a, uint32(f)+28))
	cN = e1
	goto br
bp:
	cM = 20
	goto bq
ar:
	cV = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cV {
		goto ai
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cW
	if cW != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
ai:
	u = cU
	goto p
aq:
	cX = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cX {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = cX + 1
bv:
	*(*int32)(unsafe.Add(a, uint32(ap)+16)) = l
	cY = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cY {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = cY + 1
bw:
	*(*int32)(unsafe.Add(a, uint32(ap)+20)) = u
	aA = c
	aB = ap
	aC = l
	aD = u
	goto w
ao:
	c3 = 89434
	goto ap
}
func Fn9716(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	ee = *(*int64)(unsafe.Add(a, uint32(db)+uint32(_consts[138])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = Z + 15094
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = Z + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = Z + 89434
	dk = m.G13
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	dm = m.Env.PyErr_Format(m, dl, Z+88888, b)
	a = m.M
b:
	c9 = m.G1
	Fn9467(m, c9+15078, 568, c9+2593)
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
	Fn9467(m, c4+15078, U, c4+2593)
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
	aY = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[139])))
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
	dd = Fn9620(m, l3, l1+l2<<2, b+56, b+52, l2, au, dc+15094)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = W + 15094
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = W + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = W + 89434
	de = m.G13
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	dg = m.Env.PyErr_Format(m, df, W+88888, b+32)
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
	aA = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[140])))
	bl = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741824 <= bl {
		e = aA
		goto J
	}
	bo = bk + 839064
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
	bu = *(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[141])))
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
	dG = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[142])))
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
	bB = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[139])))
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
	dL = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[143])))
	aH = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[144])))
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
	ab = Fn9710(m, l, J)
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
	dQ = m.G83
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
	dS = Fn9487(m, x, p)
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
	Fn9467(m, aN+15078, 574, aN+2593)
	a = m.M
	Fn9468(m, H, b+68, b+76, b+72)
	a = m.M
	ca = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[141])))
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
	d3 = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[145])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = d3
	d4 = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[142])))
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
	ci = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[139])))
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
	do = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[143])))
	aw = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[144])))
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
	k = Fn9710(m, u, O)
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
	dt = m.G11
	if k == dt {
		goto Q
	}
	du = m.G12
	if k == du {
		goto Q
	}
	dv = m.G5
	if k != dv {
		goto aO
	}
Q:
	dw = m.G11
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
	dq = m.G15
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
	ax = Fn9486(m, aw)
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
	aB = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[146])))
	bn = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < bn {
		e = aB
		goto J
	}
	bo = bm + 839220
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
	dN = m.G15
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
	aI = Fn9486(m, aH)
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
	dY = m.G18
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
	d9 = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[143])))
	aP = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[144])))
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
	aQ = Fn9709(m, n, A, 0)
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
	eb = m.G15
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
	co = Fn9486(m, aP)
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
func Fn9758(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	eC = *(*int64)(unsafe.Add(a, uint32(cY)+uint32(_consts[138])))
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
	*(*int32)(unsafe.Add(a, uint32(c))) = au + 74669
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = au + 2681
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = au + 89434
	c7 = m.G13
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	c9 = m.Env.PyErr_Format(m, c8, au+88888, c)
	a = m.M
b:
	cW = m.G1
	Fn9467(m, cW+74414, 1041, cW+2593)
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
	Fn9467(m, a0+74414, 1042, a0+2593)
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
	aW = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[147])))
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
	c0 = Fn9620(m, l3, l1+l2<<2, c+80, c+64, l2, aH, cZ+74669)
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
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = as + 74669
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = as + 2681
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = as + 89434
	c1 = m.G13
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	c3 = m.Env.PyErr_Format(m, c2, as+88888, c+32)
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
	a1 = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[148])))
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
	Fn9467(m, cR+74414, aF, cR+2593)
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
	dg = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[149])))
	dh = *(*int32)(unsafe.Add(a, uint32(av)+4))
	di = m.G10
	if dh == di {
		e = av
		goto al
	}
	a6 = Fn9702(m, av, dg)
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
	a9 = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[147])))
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
	bc = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[150])))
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
	ds = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[149])))
	dt = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	du = m.G10
	if dt == du {
		o = ax
		goto as
	}
	bg = Fn9702(m, ax, ds)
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
	dv = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[151])))
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = dv
	dw = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[152])))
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
	aM = Fn9703(m, c+80, 4, dx+dy+aL, bl<<(uint(bm)%32)>>(uint(bn)%32)+int32(uint32(bl)>>(uint(aL)%32))&bo|(bk<<(uint(bm)%32)>>(uint(bn)%32)+int32(uint32(bk)>>(uint(aL)%32))&bo))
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
	bu = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[153])))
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
	Fn9467(m, cE+74414, n, cE+2593)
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
	dE = m.G11
	if f == dE {
		goto E
	}
	dF = m.G12
	if f == dF {
		goto E
	}
	dG = m.G5
	if f != dG {
		goto ax
	}
E:
	dH = m.G11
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
	bB = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[154])))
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
	aE = *(*int32)(unsafe.Add(a, uint32(ex)+uint32(_consts[155])))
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
	eB = *(*int32)(unsafe.Add(a, uint32(eA)+uint32(_consts[156])))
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
	bQ = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[157])))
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
	aB = *(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[158])))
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
	dN = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[149])))
	dO = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	dP = m.G10
	if dO == dP {
		D = ay
		goto K
	}
	bF = Fn9702(m, ay, dN)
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
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[159])))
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
	d1 = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[143])))
	aN = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[160])))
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
	bX = Fn9675(m, q, B)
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
	d3 = m.G15
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	d5 = m.Env.PyErr_GivenExceptionMatches(m, bU, d4)
	a = m.M
	if d5 == 0 {
		goto D
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aM:
	bV = Fn9486(m, aN)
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
	d6 = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[143])))
	aO = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[161])))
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
	b6 = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[162])))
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
	d8 = m.G15
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	ea = m.Env.PyErr_GivenExceptionMatches(m, b4, d9)
	a = m.M
	if ea != 0 {
		goto aR
	}
	n = 1048
	goto a
S:
	b5 = Fn9486(m, aO)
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
	cc = *(*int32)(unsafe.Add(a, uint32(ef)+uint32(_consts[157])))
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
	ce = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[157])))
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
	eo = m.G28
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
	r = Fn9476(m, N, ck, cl)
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
	aR = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[163])))
	eq = m.G5
	if aR == eq {
		goto a3
	}
	cu = *(*int32)(unsafe.Add(a, uint32(r)+4))
	er = *(*int32)(unsafe.Add(a, uint32(cu)+84))
	es = m.G10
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
func Fn9760(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	cW = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[164])))
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = cW
	ex = *(*int64)(unsafe.Add(a, uint32(aH)+uint32(_consts[165])))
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
	*(*int32)(unsafe.Add(a, uint32(c))) = Q + 37689
	c8 = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto Y
	}
	aT = Q + 4318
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
	aV = Q + 18628
ad:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aV
	c9 = m.G13
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	db = m.Env.PyErr_Format(m, da, Q+88888, c)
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
	Fn9467(m, aY+37670, 1071, aY+2593)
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
	Fn9467(m, cM+37670, av, cM+2593)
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
	aR = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[167])))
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
	cY = Fn9620(m, l3, l1+l2<<2, c+88, c+104, l2, ay, cX+37689)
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
	ag = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[166])))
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
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = ah + 37689
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = ah + 5029
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = ah + 89434
	c1 = m.G13
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	c3 = m.Env.PyErr_Format(m, c2, ah+88888, c+64)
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
	ak = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[166])))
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
	aT = Q + 5029
	goto Z
aa:
	aU = 1
	goto ab
ac:
	aV = Q + 89434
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
	a3 = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[168])))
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
	dj = m.G26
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
	bj = Fn9677(m, V, h)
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
	dq = Fn9668(m, e, g, 0)
	a = m.M
	h = dq
	goto c
B:
	do = m.G26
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
	ce = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[167])))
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
	el = m.G13
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	en = m.Env.PyErr_Format(m, em, ek+52105, c+48)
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
	du = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[169])))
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
	bs = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[168])))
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
	bv = Fn9693(m, I, J)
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
	bA = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[167])))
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
	bZ = *(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[168])))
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
	bB = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[168])))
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
	K = Fn9667(m, d, R, bL)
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
	bO = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[167])))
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
	bV = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[170])))
	bW = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[168])))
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
	L = Fn9761(m, v, S, 1)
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
	b8 = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[168])))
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
	cg = *(*int32)(unsafe.Add(a, uint32(d1)+uint32(_consts[168])))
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
	cj = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[168])))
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
	d9 = m.G26
	ea = m.G1
	T = *(*int32)(unsafe.Add(a, uint32(ea)+uint32(_consts[171])))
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
	eg = m.G27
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
	ec = m.G26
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
	eu = m.G13
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	ew = m.Env.PyErr_Format(m, ev, et+52105, c+32)
	a = m.M
	x = l
	y = i
	z = ap
	A = w
	B = j
	C = X
	goto d
}
func Fn9978(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cV, b, aI, cW, L, aJ, ai, aK, aj, aL, ak, cX, cY, al, aM, am int32
	var aN, N, cZ, c0, c1, an, c2, c3, aO, ao, ap, aP, c4, aQ, aR, aq int32
	var z, A, c5, c6, c7, c8, aS, h, t, B, c9, ar, u, da, aT, as int32
	var aU, at, aV, db, O, c, d, v, dc, dd, de, aW, aX, aY, P, au int32
	var df, dg, dh, aZ, a0, di, dj, e, a1, a2, a3, dk, dl, F, a4, av int32
	var a5, a6, a7, a8, Q, a9, ba, bb, bc, bd, be, k, bf, dm, R, w int32
	var l, dn, bg, do, dp, dq, dr, ds, aw, bh, ax, bi, dt, bj, ay, bk int32
	var du, dv, az, S, bl, bm, bn, dw, dx, bo, g, bp, bq, T, dy, dz int32
	var dA, dB, br, bs, bt, bu, bv, bw, bx, aA, dC, dD, C, by, bz, bA int32
	var bB, bC, bD, bE, bF, D, U, V, dE, dF, W, bG, bH, bI, bJ, bK int32
	var bL, X, bM, dG, aB, dH, G, bN, bO, dI, dJ, dK, bP, i, dL, bQ int32
	var dM, bR, dN, dO, j, bS, bT, bU, dP, dQ, aC, aD, bV, bW, bX, bY int32
	var x, bZ, E, b0, dR, y, b1, H, b2, b3, b4, b5, b6, b7, b8, b9 int32
	var ca, cb, aE, cc, cd, aF, ce, cf, aG, cg, ch, ci, Y, cj, ck, cl int32
	var cm, cn, co, cp, n, o, aH, p, q, r, s, I, cq, Z, cr, cs int32
	var ct, cu, cv, cw, aa, cx, cy, ab, cz, cA, ac, cB, cC, cD, cE, cF int32
	var cG, cH, cI, cJ, cK, cL, f, ad, cM, cN, ae, cO, cP, J, af, dS int32
	var dT, dU, ag, cQ, cR, ah, cS, cT, cU, K int32
	var dV int64
	_, _, _ = c1, dF, dU
	cV = m.G0
	b = cV - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	aI = m.G1
	cW = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[172])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cW
	dV = *(*int64)(unsafe.Add(a, uint32(aI)+uint32(_consts[173])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = dV
	if l3 == 0 {
		goto F
	}
	L = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if L < 0 {
		goto d
	}
	if L == 0 {
		goto F
	}
	aJ = l1 + l2<<2
	switch l2 {
	case 0:
		goto ad
	case 1:
		goto G
	case 2:
		goto ae
	default:
	}
af:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	N = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = N + 30670
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = N + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = N + 18628
	cZ = m.G13
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	c1 = m.Env.PyErr_Format(m, c0, N+88888, b)
	a = m.M
e:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if ah == 0 {
		goto j
	}
	cS = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cS {
		goto j
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = cT
	if cT != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
j:
	cU = m.G1
	Fn9872(m, cU+30619, 135, cU+2403)
	a = m.M
	K = 0
f:
	m.G0 = b + 96
	return K
d:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if ag == 0 {
		goto e
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cQ {
		goto e
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = cR
	if cR != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
	goto e
c:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	af = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = af + 30670
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = af + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = af + 18628
	dS = m.G13
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	dU = m.Env.PyErr_Format(m, dT, af+88888, b+32)
	a = m.M
	goto d
ag:
	J = z + 2
	goto c
ah:
	J = z + 3
	goto c
g:
	h = *(*int32)(unsafe.Add(a, uint32(b)+68))
	t = *(*int32)(unsafe.Add(a, uint32(b)+64))
	B = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	c9 = *(*int32)(unsafe.Add(a, uint32(B)+92))
	ar = c9
ai:
	u = *(*int32)(unsafe.Add(a, uint32(ar)))
	if u == 0 {
		goto aj
	}
	da = m.G5
	if u != da {
		goto ak
	}
aj:
	aT = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	if aT != 0 {
		ar = aT
		goto ai
	}
	as = 0
	O = as
	c = as
	d = as
al:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if v != 0 {
		goto am
	}
	dc = m.G1
	dd = m.G6
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	m.Env.PyErr_SetString(m, de, dc+36336)
	a = m.M
H:
	k = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = k
	bf = *(*int32)(unsafe.Add(a, uint32(B)+88))
	dm = m.G46
	R = 140
	if bf == k {
		n = k
		o = R
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(bf)+4))
	l = *(*int32)(unsafe.Add(a, uint32(dm)))
	if w == l {
		goto k
	}
	dn = *(*int32)(unsafe.Add(a, uint32(l)+4))
	bg = *(*int32)(unsafe.Add(a, uint32(dn)+84))
	if bg&67108864 == 0 {
		goto an
	}
	do = Fn9979(m, w, l)
	a = m.M
	az = do
I:
	S = 0
	if az == S {
		p = k
		q = S
		r = S
		s = S
		I = R
		goto h
	}
k:
	bl = m.G1
	Fn9872(m, bl+30619, 140, bl+2403)
	a = m.M
	Fn9967(m, B, b+92, b+84, b+88)
	a = m.M
	bm = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bm {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = bm + 1
ao:
	bn = m.G1
	dw = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[174])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = dw
	dx = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[175])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = h
	bo = 0
	g = m.Env.PyObject_VectorcallMethod(m, dx, b+72, int32(-2147483646), bo)
	a = m.M
	bp = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bp {
		goto J
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bq
	if bq != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
J:
	T = 142
	if g == 0 {
		n = bo
		o = T
		goto a
	}
	dy = m.G11
	if g == dy {
		goto K
	}
	dz = m.G12
	if g == dz {
		goto K
	}
	dA = m.G5
	if g != dA {
		goto ap
	}
K:
	dB = m.G11
	bu = base.B2i32(g == dB)
aq:
	bv = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bv {
		goto L
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bw
	if bw != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
L:
	if bu == 0 {
		goto M
	}
	bx = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bx {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = bx + 1
ar:
	aA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aA
	dC = m.G1
	dD = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[176])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = t
	C = m.Env.PyObject_VectorcallMethod(m, dD, b+72, int32(-2147483647), aA)
	a = m.M
	by = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < by {
		goto N
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bz
	if bz != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
N:
	if C == 0 {
		n = aA
		o = T
		goto a
	}
	bA = 0
	bB = m.Env.PySequence_Contains(m, C, h)
	a = m.M
	if bA <= bB {
		goto as
	}
	bC = 0
	p = bC
	q = bC
	r = C
	s = bA
	I = T
h:
	cq = *(*int32)(unsafe.Add(a, uint32(B)+92))
	Z = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = O
	if Z == 0 {
		goto l
	}
	cr = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cr {
		goto l
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = cs
	if cs != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
l:
	if c == 0 {
		goto m
	}
	ct = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ct {
		goto m
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cu
	if cu != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
m:
	if d == 0 {
		goto n
	}
	cv = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cv {
		goto n
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cw
	if cw != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
n:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if aa == 0 {
		goto o
	}
	cx = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cx {
		goto o
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = cy
	if cy != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
o:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if ab == 0 {
		goto p
	}
	cz = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cz {
		goto p
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = cA
	if cA != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
p:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if ac == 0 {
		goto q
	}
	cB = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cB {
		goto q
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = cC
	if cC != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
q:
	if q == 0 {
		goto r
	}
	cD = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cD {
		goto r
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cE
	if cE != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
r:
	if r == 0 {
		goto s
	}
	cF = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cF {
		goto s
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cG
	if cG != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
s:
	if p == 0 {
		goto t
	}
	cH = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cH {
		goto t
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cI
	if cI != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
t:
	if s == 0 {
		goto u
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cJ {
		goto u
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cK
	if cK != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
u:
	cL = m.G1
	Fn9872(m, cL+30619, I, cL+2403)
	a = m.M
	f = 0
b:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if ad == 0 {
		goto v
	}
	cM = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cM {
		goto v
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = cN
	if cN != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
v:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if ae == 0 {
		K = f
		goto f
	}
	cO = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cO {
		K = f
		goto f
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = cP
	if cP != 0 {
		K = f
		goto f
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
	K = f
	goto f
O:
	aO = (2 - l2) & 3
	if aO == 0 {
		aq = l2
		goto at
	}
	ao = l2
	ap = b + 64 + l2<<2
	aP = aO
au:
	c4 = *(*int32)(unsafe.Add(a, uint32(ap)))
	if c4 == 0 {
		J = ao
		goto c
	}
	aQ = ao + 1
	aR = aP + -1
	if aR != 0 {
		ao = aQ
		ap = ap + 4
		aP = aR
		goto au
	}
	aq = aQ
at:
	if uint32(l2+1) < 3 {
		goto g
	}
	z = aq
	A = b + 64 + aq<<2
av:
	c5 = *(*int32)(unsafe.Add(a, uint32(A)))
	if c5 == 0 {
		J = z
		goto c
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(A+4)))
	if c6 != 0 {
		goto aw
	}
	J = z + 1
	goto c
ad:
	an = 0
	c2 = m.G1
	c3 = Fn9955(m, l3, aJ, b+72, an, b+64, l2, L, c2+30670, an)
	a = m.M
	if c3 < an {
		goto d
	}
	goto O
F:
	if l2 != 2 {
		goto af
	}
	al = *(*int32)(unsafe.Add(a, uint32(l1)))
	aM = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < aM {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = aM + 1
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = al
	am = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aN = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < aN {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = aN + 1
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = am
	goto g
G:
	aj = *(*int32)(unsafe.Add(a, uint32(l1)))
	aL = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < aL {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = aL + 1
az:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aj
	ak = 0
	cX = m.G1
	cY = Fn9955(m, l3, aJ, b+72, ak, b+64, l2, L, cX+30670, ak)
	a = m.M
	if cY < ak {
		goto d
	}
	if 1 < uint32(l2) {
		goto g
	}
	goto O
ae:
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aK = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < aK {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = aK + 1
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ai
	goto G
aw:
	c7 = *(*int32)(unsafe.Add(a, uint32(A+8)))
	if c7 == 0 {
		goto ag
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(A+12)))
	if c8 == 0 {
		goto ah
	}
	aS = z + 4
	if aS != 2 {
		z = aS
		A = A + 16
		goto av
	}
	goto g
ak:
	aU = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aU {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = aU + 1
aB:
	at = *(*int32)(unsafe.Add(a, uint32(u)+4))
	aV = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < aV {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = aV + 1
aC:
	db = m.Env.PyException_GetTraceback(m, u)
	a = m.M
	O = u
	c = at
	d = db
	goto al
a:
	aH = 0
	p = n
	q = aH
	r = aH
	s = aH
	I = o
	goto h
P:
	n = 0
	o = 144
	goto a
Q:
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	f = cp
	goto b
am:
	aW = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aW {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = aW + 1
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	aX = b + 76
	aY = m.G1
	P = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[177])))
	au = *(*int32)(unsafe.Add(a, uint32(P)+4))
	df = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[178])))
	if au != df {
		goto aE
	}
	aZ = 24
aF:
	a0 = *(*int32)(unsafe.Add(a, uint32(P+aZ)))
	if a0 == 0 {
		goto R
	}
	di = m.T0[a0].(func(*base.Module, int32, int32, int32, int32) int32)(m, P, aX, -2147483646, 0)
	a = m.M
	e = di
aG:
	a1 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < a1 {
		goto S
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = a2
	if a2 != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
S:
	if e == 0 {
		goto H
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a3 {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = a3 + 1
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = h
	dk = m.G1
	dl = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[179])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = e
	F = m.Env.PyObject_VectorcallMethod(m, dl, b+72, int32(-2147483646), int32(0))
	a = m.M
	a4 = *(*int32)(unsafe.Add(a, uint32(e)))
	if a4 < 1073741824 {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
w:
	if F == 0 {
		goto H
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(B)+92))
	Q = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = O
	if Q == 0 {
		goto x
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < a9 {
		goto x
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = ba
	if ba != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
x:
	if c == 0 {
		goto y
	}
	bb = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bb {
		goto y
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bc
	if bc != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
y:
	if d == 0 {
		f = F
		goto b
	}
	bd = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bd {
		f = F
		goto b
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = be
	if be == 0 {
		cp = F
		goto Q
	}
	f = F
	goto b
R:
	dj = m.Env.PyObject_VectorcallDict(m, P, aX, int32(-2147483646), int32(0))
	a = m.M
	e = dj
	goto aG
aE:
	dg = int32(*(*uint8)(unsafe.Add(a, uint32(au)+85)))
	if dg&8 == 0 {
		goto R
	}
	dh = *(*int32)(unsafe.Add(a, uint32(au)+28))
	aZ = dh
	goto aF
aI:
	av = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = av
	if av == 0 {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	a6 = av
aK:
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a7
	if a7 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto w
aJ:
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	a5 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a5 {
		goto w
	}
	a6 = a5
	goto aK
an:
	dp = *(*int32)(unsafe.Add(a, uint32(w)+4))
	dq = *(*int32)(unsafe.Add(a, uint32(dp)+84))
	if -1 < dq {
		goto i
	}
	if -1 < bg {
		goto i
	}
	dr = *(*int32)(unsafe.Add(a, uint32(w)+84))
	if dr&1073741824 == 0 {
		goto i
	}
	ds = int32(*(*uint8)(unsafe.Add(a, uint32(l)+87)))
	if ds&64 == 0 {
		goto i
	}
	aw = *(*int32)(unsafe.Add(a, uint32(w)+172))
	if aw == 0 {
		goto aL
	}
	bh = *(*int32)(unsafe.Add(a, uint32(aw)+8))
	if bh < 1 {
		n = k
		o = R
		goto a
	}
	ax = aw + 16
	bi = bh
aM:
	dt = *(*int32)(unsafe.Add(a, uint32(ax)))
	if dt == l {
		goto k
	}
	bj = bi + -1
	if bj == 0 {
		n = k
		o = R
		goto a
	}
	ax = ax + 4
	bi = bj
	goto aM
i:
	dv = m.Env.PyErr_GivenExceptionMatches(m, w, l)
	a = m.M
	az = dv
	goto I
aL:
	ay = w
aN:
	if ay == 0 {
		goto aO
	}
	bk = *(*int32)(unsafe.Add(a, uint32(ay)+128))
	if bk != l {
		ay = bk
		goto aN
	}
	goto k
aO:
	du = m.G18
	az = base.B2i32(l == du)
	goto I
ap:
	br = 0
	bs = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	if br <= bs {
		bu = bs
		goto aq
	}
	bt = 0
	p = br
	q = bt
	r = g
	s = bt
	I = T
	goto h
aP:
	bM = m.G1
	dG = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[180])))
	aB = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[181])))
	dH = *(*int32)(unsafe.Add(a, uint32(aB)+12))
	G = m.Env.X_PyDict_GetItem_KnownHash(m, dG, aB, dH)
	a = m.M
	if G == 0 {
		goto aQ
	}
	bN = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bN {
		i = G
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = bN + 1
	i = G
T:
	dL = m.G1
	bQ = *(*int32)(unsafe.Add(a, uint32(dL)+uint32(_consts[182])))
	dM = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bR = *(*int32)(unsafe.Add(a, uint32(dM)+72))
	if bR == 0 {
		goto aR
	}
	dN = m.T0[bR].(func(*base.Module, int32, int32) int32)(m, i, bQ)
	a = m.M
	j = dN
aS:
	bS = 144
	if j == 0 {
		n = i
		o = bS
		goto a
	}
	bT = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bT {
		goto U
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bU
	if bU != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
U:
	dP = *(*int32)(unsafe.Add(a, uint32(j)+4))
	dQ = m.G28
	if dP == dQ {
		goto aT
	}
	x = 0
	bZ = -2147483648
	E = j
	b0 = b + 76
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = x
	dR = m.G1
	y = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[183])))
	if y == 0 {
		b9 = x
		ca = E
		goto aV
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < b1 {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = b1 + 1
aW:
	H = m.Env.PyObject_Vectorcall(m, E, b0, bZ, y)
	a = m.M
	if x == 0 {
		goto z
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < b2 {
		goto z
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = b3
	if b3 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
z:
	b4 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < b4 {
		goto V
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = b5
	if b5 != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
V:
	b6 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < b6 {
		goto W
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = b7
	if b7 != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
W:
	if H != 0 {
		goto aX
	}
	b8 = 0
	b9 = b8
	ca = b8
aV:
	cb = 0
	p = cb
	q = b9
	r = cb
	s = ca
	I = bS
	goto h
M:
	bF = m.Env.PyThreadState_Get(m)
	a = m.M
	D = *(*int32)(unsafe.Add(a, uint32(b)+88))
	U = *(*int32)(unsafe.Add(a, uint32(b)+92))
	V = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if V == 0 {
		goto X
	}
	dE = *(*int32)(unsafe.Add(a, uint32(V)+20))
	if dE == D {
		goto X
	}
	dF = m.Env.PyException_SetTraceback(m, V, D)
	a = m.M
X:
	W = *(*int32)(unsafe.Add(a, uint32(bF)+88))
	*(*int32)(unsafe.Add(a, uint32(bF)+88)) = V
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
	if U == 0 {
		goto B
	}
	bI = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bI {
		goto B
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = bJ
	if bJ != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
B:
	if D == 0 {
		goto C
	}
	bK = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bK {
		goto C
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bL
	if bL != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
C:
	X = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = X
	n = X
	o = 143
	goto a
as:
	bD = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bD {
		goto Y
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bE
	if bE != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
Y:
	if bB != 0 {
		goto aP
	}
	goto M
aQ:
	bO = m.Env.PyErr_Occurred(m)
	a = m.M
	if bO == 0 {
		goto aY
	}
	dI = m.G15
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	dK = m.Env.PyErr_GivenExceptionMatches(m, bO, dJ)
	a = m.M
	if dK == 0 {
		goto P
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aY:
	bP = Fn9879(m, aB)
	a = m.M
	if bP == 0 {
		goto P
	}
	i = bP
	goto T
aR:
	dO = m.Env.PyObject_GetAttr(m, i, bQ)
	a = m.M
	j = dO
	goto aS
aT:
	aC = *(*int32)(unsafe.Add(a, uint32(j)+8))
	aD = *(*int32)(unsafe.Add(a, uint32(j)+12))
	bV = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < bV {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = bV + 1
aZ:
	bW = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < bW {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = bW + 1
a0:
	bX = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bX {
		goto Z
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bY
	if bY != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
Z:
	x = aD
	bZ = 1
	E = aC
	b0 = b + 72
	goto aU
aX:
	aE = *(*int32)(unsafe.Add(a, uint32(b)+92))
	cc = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < cc {
		goto aa
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = cd
	if cd != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
aa:
	aF = *(*int32)(unsafe.Add(a, uint32(b)+88))
	ce = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < ce {
		goto ab
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = cf
	if cf != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
ab:
	aG = *(*int32)(unsafe.Add(a, uint32(b)+84))
	cg = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < cg {
		goto ac
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = ch
	if ch != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
ac:
	ci = *(*int32)(unsafe.Add(a, uint32(B)+92))
	Y = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = O
	if Y == 0 {
		goto D
	}
	cj = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cj {
		goto D
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = ck
	if ck != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
D:
	if c == 0 {
		goto E
	}
	cl = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cl {
		goto E
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cm
	if cm != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
E:
	if d == 0 {
		f = H
		goto b
	}
	cn = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cn {
		f = H
		goto b
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = co
	if co != 0 {
		f = H
		goto b
	}
	cp = H
	goto Q
}
