//go:build !arm64 && !amd64

package p78

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p77"
	"unsafe"
)

func Fn759(m *base.Module, l0 int32) int32 {
	a := m.M
	var dK, b, dL, a2, dM, dN, dO, a3, a4, ai, az, a5, a6, a7, a8, a9 int32
	var ba, aA, dP, dQ, dR, dS, aB, bb, aC, bc, dT, bd, aD, dU, be, dV int32
	var bf, bg, bh, bi, aE, bj, bk, aF, aj, aG, aH, bl, dW, bm, bn, ak int32
	var dX, al, dY, bo, bp, bq, br, bs, am, aI, dZ, bt, aJ, d0, d1, d2 int32
	var bu, d3, bv, W, bw, bx, by, bz, d4, d5, bA, d6, d7, d8, d9, aK int32
	var ea, eb, ec, ed, aL, ee, ef, bB, eg, eh, z, aM, ei, ej, ek, el int32
	var an, em, en, K, bC, eo, ep, eq, bD, bE, ao, er, es, L, bF, et int32
	var eu, ev, bG, bH, bI, ew, bJ, ex, E, bK, ey, bL, N, bM, ez, eA int32
	var eB, bN, bO, bP, bQ, bR, eC, aN, eD, F, bS, eE, bT, O, bU, eF int32
	var eG, eH, bV, bW, bX, bY, aO, eI, eJ, u, aP, bZ, b0, P, b1, Q int32
	var b2, eK, eL, eM, b3, b4, R, b5, eN, eO, eP, b6, b7, S, b8, eQ int32
	var eR, eS, b9, ca, cb, cc, cd, eT, X, eU, G, ce, eV, cf, T, cg int32
	var eW, eX, eY, ch, ci, cj, ck, eZ, e0, U, e1, aQ, cl, l, cm, cn int32
	var co, o, cp, cq, y, ap, cr, cs, e2, n, e3, e4, ct, cu, e5, e6 int32
	var e7, aq, e8, e9, cv, cw, fa, fb, fc, ar, fd, fe, cx, aR, ff, fg int32
	var H, fh, cy, fi, fj, fk, cz, cA, cB, cC, cD, cE, cF, cG, e, cH int32
	var B, cI, fl, fm, fn, cJ, cK, fo, fp, fq, cL, cM, fr, fs, ft, cN int32
	var cO, fu, fv, fw, cP, cQ, fx, fy, fz, cR, cS, fA, fB, fC, aS, cT int32
	var fD, fE, fF, Y, fG, fH, fI, fJ, p, fK, Z, fL, fM, cU, cV, fN int32
	var fO, C, fP, cW, fQ, cX, fR, fS, aT, cY, cZ, fT, fU, aa, c0, c1 int32
	var fV, fW, fX, c2, c3, f, c4, A, c5, fY, fZ, f0, c6, c7, f1, f2 int32
	var f3, c8, c9, f4, f5, f6, da, db, f7, f8, f9, dc, dd, ga, gb, gc int32
	var de, df, gd, ge, gf, aU, dg, gg, gh, gi, ab, gj, gk, gl, gm, q int32
	var gn, as, gp, gq, dh, di, gr, gs, D, gt, dj, gu, dk, gv, gw, aV int32
	var dl, dm, gx, gy, ac, dn, do, gz, gA, gB, dp, dq, V, dr, ds, gC int32
	var gD, gE, dt, du, aW, aX, aY, aZ, ad, ae, r, s, t, dv, g, h int32
	var i, j, k, dw, dx, at, au, av, aw, dy, dz, af, ag, ah, v, w int32
	var x, dA, dB, I, J, ax, dC, dD, dE, c, d, gF, dF, gG, gH, a0 int32
	var dG, ay, gI, dH, dI, gJ, gK, gL, gM, gN, gO, dJ, a1 int32
	var gP int64
	_, _, _, _ = dT, fh, fK, gn
	dK = m.G0
	b = dK - 256
	m.G0 = b
	dL = m.G1
	a2 = *(*int32)(unsafe.Add(a, uint32(dL)+uint32(_consts[0])))
	if a2 == 0 {
		goto N
	}
	if a2 != l0 {
		goto O
	}
	a1 = 0
m:
	m.G0 = b + 256
	return a1
N:
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < a3 {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = a3 + 1
P:
	a4 = m.G1
	*(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[0]))) = l0
	ai = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[1]))) = ai
	az = 0
	if ai != 0 {
		goto Q
	}
	c = az
	d = 1
a:
	gF = m.G1
	dF = *(*int32)(unsafe.Add(a, uint32(gF)+uint32(_consts[0])))
	if dF == 0 {
		goto R
	}
	gG = m.G1
	gH = *(*int32)(unsafe.Add(a, uint32(gG)+uint32(_consts[1])))
	if c^1|base.B2i32(gH == 0) != 0 {
		ay = dF
		goto S
	}
	a0 = m.G1
	Fn775(m, a0+53366, d, a0+2437)
	a = m.M
	dG = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[0])))
	if dG == 0 {
		goto f
	}
	ay = dG
S:
	gI = m.G1
	*(*int32)(unsafe.Add(a, uint32(gI)+uint32(_consts[0]))) = 0
	dH = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < dH {
		goto f
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = dI
	if dI != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
f:
	gN = m.G1
	gO = *(*int32)(unsafe.Add(a, uint32(gN)+uint32(_consts[0])))
	if gO != 0 {
		goto T
	}
	dJ = -1
U:
	a1 = dJ
	goto m
O:
	dM = m.G1
	dN = m.G6
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	m.Env.PyErr_SetString(m, dO, dM+103234)
	a = m.M
	a1 = -1
	goto m
Q:
	a5 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < a5 {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = a5 + 1
V:
	a6 = m.G1
	a7 = m.Env.PyImport_AddModuleRef(m, a6+15978)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[2]))) = a7
	if a7 == 0 {
		c = az
		d = 1
		goto a
	}
	a8 = m.G1
	a9 = m.Env.PyImport_AddModuleRef(m, a8+57963)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[3]))) = a9
	if a9 == 0 {
		c = az
		d = 1
		goto a
	}
	ba = 0
	aA = m.G1
	dP = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[0])))
	dQ = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[2])))
	dR = m.Env.PyObject_SetAttrString(m, dP, aA+84169, dQ)
	a = m.M
	if !(ba <= dR) {
		c = ba
		d = 1
		goto a
	}
	dS = m.G7
	aB = *(*int32)(unsafe.Add(a, uint32(dS)))
	if aB&-65536 == 51314688 {
		goto W
	}
	bb = 16
	*(*int32)(unsafe.Add(a, uint32(b+32))) = int32(uint32(aB) >> 24)
	*(*int32)(unsafe.Add(a, uint32(b+36))) = int32(uint32(aB)>>(uint(bb)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 64424509443
	aC = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aC + 53371
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aC + 46433
	bc = b + 48
	dT = m.Env.PyOS_snprintf(m, bc, int32(200), aC+68343, b+bb)
	a = m.M
	bd = 1
	aD = 0
	dU = m.Env.PyErr_WarnEx(m, aD, bc, bd)
	a = m.M
	if dU < aD {
		c = aD
		d = bd
		goto a
	}
W:
	be = 0
	dV = m.G1
	bf = m.Env.PyTuple_New(m, be)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[4]))) = bf
	if bf == 0 {
		c = be
		d = 1
		goto a
	}
	bg = 0
	bh = m.G1
	bi = m.Env.PyBytes_FromStringAndSize(m, bh+104833, bg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[5]))) = bi
	if bi == 0 {
		c = bg
		d = 1
		goto a
	}
	aE = 0
	bj = m.G1
	bk = m.Env.PyUnicode_FromStringAndSize(m, bj+104833, aE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[6]))) = bk
	if bk == aE {
		c = aE
		d = 1
		goto a
	}
	aF = 0
	aj = aF
	aG = aF
	aH = aF
X:
	bl = m.G1
	dW = int32(*(*uint8)(unsafe.Add(a, uint32(bl+127152+aj))))
	bm = dW & 63
	bn = 0
	ak = m.Env.PyUnicode_DecodeUTF8(m, bl+127440+aG, bm, bn)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ak
	if ak == bn {
		al = ak
		goto n
	}
	if uint32(aH) < 15 {
		al = ak
		goto n
	}
	m.Env.PyUnicode_InternInPlace(m, b+48)
	a = m.M
	dX = *(*int32)(unsafe.Add(a, uint32(b)+48))
	al = dX
n:
	if al != 0 {
		goto Y
	}
	c = 0
	d = 1
	goto a
Z:
	bq = m.G1
	br = bq + 127440 + bo
	bs = m.Env.PyBytes_FromStringAndSize(m, br, int32(217))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[7]))) = bs
	am = 0
	aI = 1
	if bs == am {
		c = am
		d = aI
		goto a
	}
	dZ = m.G1
	bt = m.Env.PyBytes_FromStringAndSize(m, br+217, int32(131))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dZ)+uint32(_consts[8]))) = bt
	if bt == 0 {
		c = am
		d = aI
		goto a
	}
	aJ = 108
aa:
	d0 = m.G1
	d1 = *(*int32)(unsafe.Add(a, uint32(d0+877956+aJ)))
	d2 = m.Env.PyObject_Hash(m, d1)
	a = m.M
	if d2 == -1 {
		c = am
		d = aI
		goto a
	}
	bu = aJ + 4
	if bu != 392 {
		aJ = bu
		goto aa
	}
	d3 = m.G8
	*(*int32)(unsafe.Add(a, uint32(b))) = d3
	bv = 1
	W = m.Env.PyTuple_Pack(m, bv, b)
	a = m.M
	if W == 0 {
		goto ab
	}
	bw = m.G1
	bx = Fn760(m, 0, bw+684912, W)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[9]))) = bx
	by = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < by {
		bA = bx
		goto ac
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = bz
	if bz != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
ad:
	d4 = m.G1
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[9])))
	bA = d5
ac:
	if bA != 0 {
		goto o
	}
ab:
	d6 = m.Env.PyErr_Occurred(m)
	a = m.M
	if d6 == 0 {
		goto o
	}
	c = 1
	d = bv
	goto a
Y:
	dY = m.G1
	*(*int32)(unsafe.Add(a, uint32(dY+877956+aj+108))) = al
	bo = aG + bm
	bp = aH + 1
	if bp != 69 {
		aj = aj + 4
		aG = bo
		aH = bp
		goto X
	}
	goto Z
o:
	d7 = m.Env.PyErr_Occurred(m)
	a = m.M
	if d7 != 0 {
		goto d
	}
	d8 = m.G1
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[10])))
	if d9 == 0 {
		goto ae
	}
	aK = m.G1
	ea = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[0])))
	eb = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[11])))
	ec = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[12])))
	ed = m.Env.PyObject_SetAttr(m, ea, eb, ec)
	a = m.M
	if ed < 0 {
		goto d
	}
ae:
	aL = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if aL == 0 {
		goto d
	}
	ee = m.G1
	ef = m.Env.PyDict_GetItemString(m, aL, ee+53371)
	a = m.M
	if ef != 0 {
		goto af
	}
	bB = m.G1
	eg = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[0])))
	eh = m.Env.PyDict_SetItemString(m, aL, bB+53371, eg)
	a = m.M
	if eh < 0 {
		goto d
	}
af:
	z = m.G1
	aM = m.G11
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[13]))) = aM
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[14]))) = aM
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[15]))) = aM
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[16]))) = z + 878336
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[17]))) = z + 878292
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[18]))) = z + 878252
	ei = Fn761(m)
	a = m.M
	if ei < 0 {
		goto d
	}
	ej = Fn762(m)
	a = m.M
	if ej < 0 {
		goto d
	}
	ek = Fn763(m)
	a = m.M
	if ek < 0 {
		goto d
	}
	el = Fn764(m)
	a = m.M
	if el < 0 {
		goto d
	}
	an = 0
	em = m.G1
	en = *(*int32)(unsafe.Add(a, uint32(em)+uint32(_consts[19])))
	K = Fn765(m, en, an, an)
	a = m.M
	if K == an {
		goto d
	}
	bC = m.G1
	eo = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[1])))
	ep = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[19])))
	eq = m.Env.PyDict_SetItem(m, eo, ep, K)
	a = m.M
	if 0 <= eq {
		goto ag
	}
	r = K
	s = 1
	t = an
c:
	dv = 0
	g = r
	h = s
	i = t
	j = dv
	k = dv
b:
	dw = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dw {
		goto p
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dx
	if dx != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
p:
	if j == 0 {
		af = h
		ag = i
		ah = k
		goto h
	}
	at = h
	au = i
	av = j
	aw = k
ah:
	dy = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < dy {
		af = at
		ag = au
		ah = aw
		goto h
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = dz
	if dz != 0 {
		af = at
		ag = au
		ah = aw
		goto h
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
	af = at
	ag = au
	ah = aw
h:
	if ah == 0 {
		I = af
		J = ag
		goto i
	}
	v = af
	w = ag
	x = ah
e:
	dA = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < dA {
		I = v
		J = w
		goto i
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = dB
	if dB != 0 {
		I = v
		J = w
		goto i
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	I = v
	J = w
i:
	ax = 1
	if J == 0 {
		c = ax
		d = I
		goto a
	}
	dC = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < dC {
		c = ax
		d = I
		goto a
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = dD
	if dD != 0 {
		c = ax
		d = I
		goto a
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	c = ax
	d = I
	goto a
d:
	dE = 1
	c = dE
	d = dE
	goto a
ag:
	bD = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bD {
		goto q
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bE
	if bE != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
q:
	ao = 0
	er = m.G1
	es = *(*int32)(unsafe.Add(a, uint32(er)+uint32(_consts[20])))
	L = Fn765(m, es, ao, ao)
	a = m.M
	if L == 0 {
		c = 1
		d = 2
		goto a
	}
	bF = m.G1
	et = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[1])))
	eu = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[20])))
	ev = m.Env.PyDict_SetItem(m, et, eu, L)
	a = m.M
	if !(0 <= ev) {
		r = L
		s = 2
		t = ao
		goto c
	}
	bG = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bG {
		goto r
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bH
	if bH != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
r:
	bI = m.G1
	ew = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ew
	bJ = 1
	ex = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[22])))
	E = Fn765(m, ex, b+48, bJ)
	a = m.M
	if E == 0 {
		c = bJ
		d = 3
		goto a
	}
	bK = 3
	ey = m.G1
	bL = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[21])))
	N = Fn766(m, E, bL)
	a = m.M
	if N == 0 {
		r = E
		s = bK
		t = ao
		goto c
	}
	bM = 0
	ez = m.G1
	eA = *(*int32)(unsafe.Add(a, uint32(ez)+uint32(_consts[1])))
	eB = m.Env.PyDict_SetItem(m, eA, bL, N)
	a = m.M
	if !(bM <= eB) {
		g = E
		h = bK
		i = bM
		j = N
		k = 0
		goto b
	}
	bN = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bN {
		goto s
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bO
	if bO != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
s:
	bP = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bP {
		goto t
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bQ
	if bQ != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
t:
	bR = m.G1
	eC = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = eC
	aN = 1
	eD = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[24])))
	F = Fn765(m, eD, b+48, aN)
	a = m.M
	if F == 0 {
		c = aN
		d = 4
		goto a
	}
	bS = 4
	eE = m.G1
	bT = *(*int32)(unsafe.Add(a, uint32(eE)+uint32(_consts[23])))
	O = Fn766(m, F, bT)
	a = m.M
	if O == 0 {
		ad = F
		ae = bS
		goto g
	}
	bU = 0
	eF = m.G1
	eG = *(*int32)(unsafe.Add(a, uint32(eF)+uint32(_consts[1])))
	eH = m.Env.PyDict_SetItem(m, eG, bT, O)
	a = m.M
	if bU <= eH {
		goto ai
	}
	g = F
	h = bS
	i = bU
	j = O
	k = 0
	goto b
g:
	r = ad
	s = ae
	t = 0
	goto c
ai:
	bV = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bV {
		goto u
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bW
	if bW != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
u:
	bX = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bX {
		goto v
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bY
	if bY != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
v:
	aO = m.G1
	gP = *(*int64)(unsafe.Add(a, uint32(aO)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = gP
	eI = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = eI
	eJ = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[27])))
	u = Fn765(m, eJ, b+48, 3)
	a = m.M
	if u == 0 {
		c = aN
		d = 5
		goto a
	}
	aP = m.G1
	bZ = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[26])))
	b0 = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[28])))
	P = 5
	b1 = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[25])))
	Q = Fn766(m, u, b1)
	a = m.M
	if Q == 0 {
		ad = u
		ae = P
		goto g
	}
	b2 = 0
	eK = m.G1
	eL = *(*int32)(unsafe.Add(a, uint32(eK)+uint32(_consts[1])))
	eM = m.Env.PyDict_SetItem(m, eL, b1, Q)
	a = m.M
	if !(b2 <= eM) {
		g = u
		h = P
		i = b2
		j = Q
		k = 0
		goto b
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < b3 {
		goto w
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = b4
	if b4 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
w:
	R = Fn766(m, u, b0)
	a = m.M
	if R == 0 {
		ad = u
		ae = P
		goto g
	}
	b5 = 0
	eN = m.G1
	eO = *(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[1])))
	eP = m.Env.PyDict_SetItem(m, eO, b0, R)
	a = m.M
	if !(b5 <= eP) {
		g = u
		h = P
		i = b5
		j = R
		k = 0
		goto b
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < b6 {
		goto x
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = b7
	if b7 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
x:
	S = Fn766(m, u, bZ)
	a = m.M
	if S == 0 {
		ad = u
		ae = P
		goto g
	}
	b8 = 0
	eQ = m.G1
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)+uint32(_consts[1])))
	eS = m.Env.PyDict_SetItem(m, eR, bZ, S)
	a = m.M
	if !(b8 <= eS) {
		g = u
		h = P
		i = b8
		j = S
		k = 0
		goto b
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < b9 {
		goto y
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = ca
	if ca != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
y:
	cb = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cb {
		goto z
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cc
	if cc != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
z:
	cd = m.G1
	eT = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = eT
	X = 1
	eU = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[30])))
	G = Fn765(m, eU, b+48, X)
	a = m.M
	if G == 0 {
		c = X
		d = 7
		goto a
	}
	ce = 7
	eV = m.G1
	cf = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[29])))
	T = Fn766(m, G, cf)
	a = m.M
	if T == 0 {
		ad = G
		ae = ce
		goto g
	}
	cg = 0
	eW = m.G1
	eX = *(*int32)(unsafe.Add(a, uint32(eW)+uint32(_consts[1])))
	eY = m.Env.PyDict_SetItem(m, eX, cf, T)
	a = m.M
	if !(cg <= eY) {
		g = G
		h = ce
		i = cg
		j = T
		k = 0
		goto b
	}
	ch = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ch {
		goto A
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = ci
	if ci != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
A:
	cj = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < cj {
		goto B
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = ck
	if ck != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
B:
	eZ = m.G1
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)+uint32(_consts[21])))
	U = Fn767(m, e0)
	a = m.M
	if U == 0 {
		c = X
		d = 10
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = U
	e1 = m.G27
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = e1
	aQ = 0
	cl = 10
	l = m.Env.PyTuple_FromArray(m, b+48, int32(2))
	a = m.M
	if l == aQ {
		r = U
		s = cl
		t = aQ
		goto c
	}
	cm = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < cm {
		goto C
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = cn
	if cn != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
C:
	co = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < co {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = co + 1
aj:
	o = Fn768(m, l)
	a = m.M
	if o == 0 {
		g = l
		h = cl
		i = aQ
		j = l
		k = 0
		goto b
	}
	cp = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cp {
		goto D
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cq
	if cq != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
D:
	y = Fn769(m, o)
	a = m.M
	if y == 0 {
		at = 10
		au = 0
		av = l
		aw = o
		goto ah
	}
	ap = 10
	cr = m.G1
	cs = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[31])))
	e2 = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[32])))
	n = Fn770(m, y, o, cs, cs, e2)
	a = m.M
	if n == 0 {
		aW = y
		aX = ap
		aY = l
		aZ = o
		goto j
	}
	if o == l {
		goto ak
	}
	e3 = m.G1
	e4 = m.Env.PyDict_SetItemString(m, n, e3+84701, l)
	a = m.M
	if e4 < 0 {
		g = y
		h = ap
		i = n
		j = l
		k = o
		goto b
	}
ak:
	ct = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ct {
		goto E
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cu
	if cu != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
E:
	e5 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	e6 = m.G11
	e7 = m.G1
	aq = *(*int32)(unsafe.Add(a, uint32(e7)+uint32(_consts[19])))
	if e5 != e6 {
		goto al
	}
	e8 = m.Env.PyDict_SetItem(m, n, aq, aq)
	a = m.M
	cv = e8
am:
	cw = 0
	if cw <= cv {
		goto an
	}
	g = y
	h = 11
	i = n
	j = cw
	k = o
	goto b
j:
	g = aW
	h = aX
	i = 0
	j = aY
	k = aZ
	goto b
al:
	e9 = m.Env.PyObject_SetItem(m, n, aq, aq)
	a = m.M
	cv = e9
	goto am
an:
	fa = *(*int32)(unsafe.Add(a, uint32(n)+4))
	fb = m.G11
	fc = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(fc)+uint32(_consts[20])))
	if fa != fb {
		goto ao
	}
	fd = m.Env.PyDict_SetItem(m, n, ar, ar)
	a = m.M
	cx = fd
ap:
	aR = 0
	if aR <= cx {
		goto aq
	}
	g = y
	h = 12
	i = n
	j = aR
	k = o
	goto b
ao:
	fe = m.Env.PyObject_SetItem(m, n, ar, ar)
	a = m.M
	cx = fe
	goto ap
aq:
	ff = m.G1
	fg = *(*int32)(unsafe.Add(a, uint32(ff)+uint32(_consts[31])))
	H = Fn771(m, y, fg, o, n)
	a = m.M
	if H == 0 {
		g = y
		h = ap
		i = n
		j = aR
		k = o
		goto b
	}
	fh = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, H)
	a = m.M
	cy = m.G1
	fi = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[1])))
	fj = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[31])))
	fk = m.Env.PyDict_SetItem(m, fi, fj, H)
	a = m.M
	if !(0 <= fk) {
		g = y
		h = ap
		i = n
		j = H
		k = o
		goto b
	}
	cz = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < cz {
		goto F
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = cA
	if cA != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
F:
	cB = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cB {
		goto G
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cC
	if cC != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
G:
	cD = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cD {
		goto H
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = cE
	if cE != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
H:
	cF = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cF {
		goto I
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cG
	if cG != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
I:
	e = m.Env.PyDict_New(m)
	a = m.M
	if e == 0 {
		c = X
		d = 15
		goto a
	}
	cH = 0
	B = 15
	cI = m.G1
	fl = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[33])))
	fm = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[29])))
	fn = m.Env.PyDict_SetItem(m, e, fl, fm)
	a = m.M
	if fn < cH {
		v = B
		w = cH
		x = e
		goto e
	}
	cJ = 0
	cK = m.G1
	fo = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[34])))
	fp = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[35])))
	fq = m.Env.PyDict_SetItem(m, e, fo, fp)
	a = m.M
	if fq < cJ {
		v = B
		w = cJ
		x = e
		goto e
	}
	cL = 0
	cM = m.G1
	fr = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[36])))
	fs = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[35])))
	ft = m.Env.PyDict_SetItem(m, e, fr, fs)
	a = m.M
	if ft < cL {
		v = B
		w = cL
		x = e
		goto e
	}
	cN = 0
	cO = m.G1
	fu = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[37])))
	fv = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[31])))
	fw = m.Env.PyDict_SetItem(m, e, fu, fv)
	a = m.M
	if fw < cN {
		v = B
		w = cN
		x = e
		goto e
	}
	cP = 0
	cQ = m.G1
	fx = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[38])))
	fy = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[39])))
	fz = m.Env.PyDict_SetItem(m, e, fx, fy)
	a = m.M
	if fz < cP {
		v = B
		w = cP
		x = e
		goto e
	}
	cR = 0
	cS = m.G1
	fA = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[40])))
	fB = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[41])))
	fC = m.Env.PyDict_SetItem(m, e, fA, fB)
	a = m.M
	if fC < cR {
		v = B
		w = cR
		x = e
		goto e
	}
	aS = 0
	cT = m.G1
	fD = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[42])))
	fE = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[25])))
	fF = m.Env.PyDict_SetItem(m, e, fD, fE)
	a = m.M
	if fF < aS {
		v = B
		w = aS
		x = e
		goto e
	}
	Y = m.G1
	fG = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[43])))
	fH = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[32])))
	fI = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[1])))
	fJ = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[44])))
	p = Fn772(m, Y+684880, fG, fH, fI, fJ)
	a = m.M
	if p == 0 {
		v = B
		w = aS
		x = e
		goto e
	}
	fK = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, p)
	a = m.M
	Z = 0
	fL = m.G1
	fM = *(*int32)(unsafe.Add(a, uint32(fL)+uint32(_consts[45])))
	cU = m.Env.PyObject_CallObject(m, fM, Z)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+56)) = cU
	cV = 15
	if cU == Z {
		aW = p
		aX = cV
		aY = Z
		aZ = e
		goto j
	}
	fN = m.G1
	fO = *(*int32)(unsafe.Add(a, uint32(fN)+uint32(_consts[19])))
	C = Fn767(m, fO)
	a = m.M
	if C == 0 {
		aW = p
		aX = 22
		aY = Z
		aZ = e
		goto j
	}
	fP = m.G1
	cW = *(*int32)(unsafe.Add(a, uint32(fP)+uint32(_consts[46])))
	fQ = *(*int32)(unsafe.Add(a, uint32(C)+4))
	cX = *(*int32)(unsafe.Add(a, uint32(fQ)+72))
	if cX == 0 {
		goto ar
	}
	fR = m.T0[cX].(func(*base.Module, int32, int32) int32)(m, C, cW)
	a = m.M
	aT = fR
as:
	if aT != 0 {
		goto at
	}
	g = p
	h = 22
	i = C
	j = Z
	k = e
	goto b
ar:
	fS = m.Env.PyObject_GetAttr(m, C, cW)
	a = m.M
	aT = fS
	goto as
at:
	cY = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < cY {
		goto J
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = cZ
	if cZ != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
J:
	*(*int32)(unsafe.Add(a, uint32(p)+76)) = e
	fT = *(*int32)(unsafe.Add(a, uint32(p)+56))
	*(*int32)(unsafe.Add(a, uint32(fT)+8)) = aT
	fU = m.G2
	*(*int32)(unsafe.Add(a, uint32(p)+72)) = fU + 299
	aa = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aa {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = aa + 1
	if aa == 1073741823 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = aa
	if aa != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
k:
	c0 = 0
	c1 = m.G1
	fV = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[1])))
	fW = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[43])))
	fX = m.Env.PyDict_SetItem(m, fV, fW, p)
	a = m.M
	if fX < c0 {
		r = p
		s = cV
		t = c0
		goto c
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < c2 {
		goto K
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = c3
	if c3 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
K:
	f = m.Env.PyDict_New(m)
	a = m.M
	if f == 0 {
		c = X
		d = 47
		goto a
	}
	c4 = 0
	A = 47
	c5 = m.G1
	fY = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[47])))
	fZ = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[48])))
	f0 = m.Env.PyDict_SetItem(m, f, fY, fZ)
	a = m.M
	if f0 < c4 {
		r = f
		s = A
		t = c4
		goto c
	}
	c6 = 0
	c7 = m.G1
	f1 = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[34])))
	f2 = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[35])))
	f3 = m.Env.PyDict_SetItem(m, f, f1, f2)
	a = m.M
	if f3 < c6 {
		r = f
		s = A
		t = c6
		goto c
	}
	c8 = 0
	c9 = m.G1
	f4 = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[36])))
	f5 = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[35])))
	f6 = m.Env.PyDict_SetItem(m, f, f4, f5)
	a = m.M
	if f6 < c8 {
		r = f
		s = A
		t = c8
		goto c
	}
	da = 0
	db = m.G1
	f7 = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[37])))
	f8 = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[31])))
	f9 = m.Env.PyDict_SetItem(m, f, f7, f8)
	a = m.M
	if f9 < da {
		r = f
		s = A
		t = da
		goto c
	}
	dc = 0
	dd = m.G1
	ga = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[38])))
	gb = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[39])))
	gc = m.Env.PyDict_SetItem(m, f, ga, gb)
	a = m.M
	if gc < dc {
		r = f
		s = A
		t = dc
		goto c
	}
	de = 0
	df = m.G1
	gd = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[40])))
	ge = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[41])))
	gf = m.Env.PyDict_SetItem(m, f, gd, ge)
	a = m.M
	if gf < de {
		r = f
		s = A
		t = de
		goto c
	}
	aU = 0
	dg = m.G1
	gg = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[42])))
	gh = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[25])))
	gi = m.Env.PyDict_SetItem(m, f, gg, gh)
	a = m.M
	if gi < aU {
		r = f
		s = A
		t = aU
		goto c
	}
	ab = m.G1
	gj = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[49])))
	gk = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[32])))
	gl = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[1])))
	gm = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[50])))
	q = Fn772(m, ab+684896, gj, gk, gl, gm)
	a = m.M
	if q == 0 {
		r = f
		s = A
		t = aU
		goto c
	}
	gn = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, q)
	a = m.M
	as = 0
	gp = m.G1
	gq = *(*int32)(unsafe.Add(a, uint32(gp)+uint32(_consts[45])))
	dh = m.Env.PyObject_CallObject(m, gq, as)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+56)) = dh
	if dh == 0 {
		g = f
		h = A
		i = as
		j = 0
		k = q
		goto b
	}
	di = 54
	gr = m.G1
	gs = *(*int32)(unsafe.Add(a, uint32(gr)+uint32(_consts[19])))
	D = Fn767(m, gs)
	a = m.M
	if D == 0 {
		g = f
		h = di
		i = as
		j = 0
		k = q
		goto b
	}
	gt = m.G1
	dj = *(*int32)(unsafe.Add(a, uint32(gt)+uint32(_consts[46])))
	gu = *(*int32)(unsafe.Add(a, uint32(D)+4))
	dk = *(*int32)(unsafe.Add(a, uint32(gu)+72))
	if dk == 0 {
		goto au
	}
	gv = m.T0[dk].(func(*base.Module, int32, int32) int32)(m, D, dj)
	a = m.M
	aV = gv
av:
	if aV == 0 {
		g = f
		h = di
		i = as
		j = D
		k = q
		goto b
	}
	dl = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < dl {
		goto L
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = dm
	if dm != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
L:
	*(*int32)(unsafe.Add(a, uint32(q)+76)) = f
	gx = *(*int32)(unsafe.Add(a, uint32(q)+56))
	*(*int32)(unsafe.Add(a, uint32(gx)+8)) = aV
	gy = m.G2
	*(*int32)(unsafe.Add(a, uint32(q)+72)) = gy + 300
	ac = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ac {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = ac + 1
	if ac == 1073741823 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = ac
	if ac != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
l:
	dn = 0
	do = m.G1
	gz = *(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[1])))
	gA = *(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[49])))
	gB = m.Env.PyDict_SetItem(m, gz, gA, q)
	a = m.M
	if dn <= gB {
		goto aw
	}
	v = 47
	w = dn
	x = q
	goto e
au:
	gw = m.Env.PyObject_GetAttr(m, D, dj)
	a = m.M
	aV = gw
	goto av
aw:
	dp = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < dp {
		goto M
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = dq
	if dq != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
M:
	V = m.Env.PyDict_New(m)
	a = m.M
	if V == 0 {
		goto d
	}
	dr = 0
	ds = m.G1
	gC = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[1])))
	gD = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[51])))
	gE = m.Env.PyDict_SetItem(m, gC, gD, V)
	a = m.M
	if !(dr <= gE) {
		v = 1
		w = dr
		x = V
		goto e
	}
	dt = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < dt {
		goto f
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = du
	if du != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
	goto f
R:
	gJ = m.Env.PyErr_Occurred(m)
	a = m.M
	if gJ != 0 {
		goto f
	}
	gK = m.G1
	gL = m.G3
	gM = *(*int32)(unsafe.Add(a, uint32(gL)))
	m.Env.PyErr_SetString(m, gM, gK+53366)
	a = m.M
	goto f
T:
	dJ = 0
	goto U
}
func Fn2423(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var G, eK, b, eL, eM, g, bO, eN, eO, bP, k, bQ, eP, eQ, H, eR int32
	var eS, c, Y, bR, bS, bT, bU, eT, eU, I, a9, eV, eW, d, Z, bV int32
	var bW, bX, f, bY, eX, r, bZ, b0, b1, J, ba, e, b2, b3, eY, eZ int32
	var b4, e0, e1, e2, e3, b5, b6, b7, aa, e4, bb, x, e5, b8, bc, b9 int32
	var bd, ca, e6, y, h, i, cb, e7, cc, e8, e9, fa, cd, fb, fc, ab int32
	var fd, fe, K, ac, ce, cf, be, bf, cg, ch, s, z, ar, as, ad, ci int32
	var cj, ck, cl, cm, cn, co, cp, cq, cr, cs, ct, cu, cv, cw, cx, cy int32
	var at, cz, ff, fg, cA, cB, bg, cC, fh, A, t, fi, cD, fj, fk, fl int32
	var fm, fn, bh, cE, bi, cF, fo, cG, bj, cH, fp, fq, bk, cI, bl, cJ int32
	var cK, bm, cL, cM, cN, au, cO, cP, cQ, av, cR, cS, cT, cU, cV, cW int32
	var cX, cY, aw, cZ, c0, c1, c2, ax, ae, c3, c4, af, ag, c5, c6, j int32
	var c7, fr, bn, fs, ah, c8, c9, ft, fu, fv, bo, bp, da, L, db, dc int32
	var fw, fx, fy, dd, de, df, fz, bq, fA, ai, dg, dh, fB, fC, fD, br int32
	var bs, di, N, dj, fE, fF, fG, dk, dl, dm, dn, fH, bt, fI, aj, do int32
	var dp, fJ, fK, fL, dq, O, fM, fN, ak, al, dr, ds, bu, bv, dt, du int32
	var ay, B, u, az, l, dv, dw, dx, dy, dz, dA, bw, dB, dC, dD, fO int32
	var fP, q, dE, bx, dF, dG, dH, by, fQ, dI, fR, dJ, fS, fT, v, dK int32
	var dL, bz, fU, fV, fW, dM, dN, fX, dO, fY, dP, fZ, f0, w, dQ, dR int32
	var f1, f2, f3, dS, dT, dU, bA, f4, f5, C, dV, dW, dX, f6, f7, f8 int32
	var dY, dZ, aA, f9, ga, gb, P, D, d0, d1, d2, gc, gd, d3, d4, d5 int32
	var d6, aB, aC, d7, bB, n, o, p, d8, bC, bD, bE, bF, bG, d9, ea int32
	var am, bH, bI, bJ, bK, bL, bM, bN, eb, aD, an, aE, aF, aG, aH, aI int32
	var aJ, aK, ec, ed, aL, aM, aN, aO, aP, aQ, aR, aS, ee, ef, aT, aU int32
	var aV, aW, aX, aY, aZ, a0, E, F, a1, eg, eh, ei, ej, ek, el, em int32
	var en, eo, ep, eq, er, es, et, eu, a2, a3, a4, a5, a6, a7, a8, ev int32
	var Q, R, ao, S, T, U, V, W, X, ew, ex, ey, ez, eA, eB, eC int32
	var eD, eE, eF, eG, eH, eI, eJ, ap, aq int32
	_, _ = e3, fa
	G = 0
	eK = m.G0
	b = eK - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = G
	eL = m.G1
	eM = *(*int32)(unsafe.Add(a, uint32(eL)+uint32(_consts[52])))
	g = Fn2424(m, eM, G, G)
	a = m.M
	if g != 0 {
		goto ao
	}
	bO = m.G1
	Fn2344(m, bO+36613, 17, bO+2121)
	a = m.M
	ap = b
	aq = 0
d:
	m.G0 = ap + 48
	return aq
ao:
	eN = m.G1
	eO = *(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[53])))
	bP = 0
	k = Fn2424(m, eO, bP, bP)
	a = m.M
	if k != 0 {
		goto ap
	}
	eu = 18
aq:
	a2 = 0
	a3 = G
	a4 = eu
	a5 = a2
	a6 = a2
	a7 = a2
	a8 = a2
g:
	ev = m.G1
	Fn2344(m, ev+36613, a4, ev+2121)
	a = m.M
	Q = b
	R = a3
	ao = g
	S = 0
	T = k
	U = a5
	V = a6
	W = a7
	X = a8
I:
	ew = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < ew {
		goto J
	}
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = ex
	if ex != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
J:
	if T == 0 {
		goto h
	}
	ey = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ey {
		goto h
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = ez
	if ez != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
h:
	if U == 0 {
		goto i
	}
	eA = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < eA {
		goto i
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = eB
	if eB != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
i:
	if X == 0 {
		goto j
	}
	eC = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < eC {
		goto j
	}
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = eD
	if eD != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
j:
	if W == 0 {
		goto k
	}
	eE = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < eE {
		goto k
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = eF
	if eF != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
k:
	if V == 0 {
		goto l
	}
	eG = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < eG {
		goto l
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = eH
	if eH != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
l:
	if R == 0 {
		ap = Q
		aq = S
		goto d
	}
	eI = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < eI {
		ap = Q
		aq = S
		goto d
	}
	eJ = eI + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = eJ
	if eJ != 0 {
		ap = Q
		aq = S
		goto d
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	ap = Q
	aq = S
	goto d
ap:
	bQ = m.G1
	eP = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = eP
	eQ = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[55])))
	H = Fn2424(m, eQ, b+28, 1)
	a = m.M
	if H == 0 {
		eu = 19
		goto aq
	}
	eR = m.G1
	eS = *(*int32)(unsafe.Add(a, uint32(eR)+uint32(_consts[54])))
	c = Fn2425(m, H, eS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = c
	if c != 0 {
		goto ar
	}
	d9 = H
	ea = 19
as:
	am = 0
	bH = am
	bI = d9
	bJ = ea
	bK = am
	bL = am
	bM = am
	bN = am
K:
	eb = 0
	aD = bH
	an = bI
	aE = bJ
	aF = bK
	aG = bL
	aH = eb
	aI = bM
	aJ = bN
	aK = eb
L:
	ec = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < ec {
		goto M
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = ed
	if ed != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
M:
	if aJ == 0 {
		aT = b
		aU = g
		aV = aD
		aW = k
		aX = c
		aY = aE
		aZ = aF
		a0 = aG
		E = aH
		F = aI
		a1 = aK
		goto m
	}
	aL = aD
	aM = aE
	aN = aF
	aO = aG
	aP = aH
	aQ = aI
	aR = aJ
	aS = aK
at:
	ee = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < ee {
		aT = b
		aU = g
		aV = aL
		aW = k
		aX = c
		aY = aM
		aZ = aN
		a0 = aO
		E = aP
		F = aQ
		a1 = aS
		goto m
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = ef
	if ef != 0 {
		aT = b
		aU = g
		aV = aL
		aW = k
		aX = c
		aY = aM
		aZ = aN
		a0 = aO
		E = aP
		F = aQ
		a1 = aS
		goto m
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
	aT = b
	aU = g
	aV = aL
	aW = k
	aX = c
	aY = aM
	aZ = aN
	a0 = aO
	E = aP
	F = aQ
	a1 = aS
m:
	if F == 0 {
		goto n
	}
	eg = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < eg {
		goto n
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = eh
	if eh != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
n:
	if E == 0 {
		goto o
	}
	ei = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ei {
		goto o
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = ej
	if ej != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
o:
	ek = aT
	el = a1
	em = aU
	en = aW
	eo = aX
	ep = aY
	eq = aV
	er = aZ
	es = a0
au:
	et = m.G1
	Fn2344(m, et+36613, ep, et+2121)
	a = m.M
	Q = ek
	R = el
	ao = em
	S = 0
	T = en
	U = eo
	V = eq
	W = er
	X = es
	goto I
ar:
	Y = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Y {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = Y + 1
	if Y == 1073741823 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = Y
	if Y != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
p:
	bR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bR
	bS = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bS {
		goto N
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bT
	if bT != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
N:
	bU = m.G1
	eT = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = eT
	eU = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[57])))
	I = Fn2424(m, eU, b+28, 1)
	a = m.M
	if I == 0 {
		a9 = 0
		a3 = bR
		a4 = 20
		a5 = c
		a6 = a9
		a7 = a9
		a8 = a9
		goto g
	}
	eV = m.G1
	eW = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[56])))
	d = Fn2425(m, I, eW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = d
	if d == 0 {
		d9 = I
		ea = 20
		goto as
	}
	Z = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < Z {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = Z + 1
	if Z == 1073741823 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = Z
	if Z != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
q:
	bV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bV
	bW = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bW {
		goto O
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bX
	if bX != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
O:
	f = m.Env.PyList_New(m, int32(0))
	a = m.M
	if f == 0 {
		bY = 0
		a3 = bV
		a4 = 22
		a5 = c
		a6 = bY
		a7 = bY
		a8 = d
		goto g
	}
	eX = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(eX)+uint32(_consts[58])))
	bZ = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bZ {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = bZ + 1
av:
	b0 = b + 32
	b1 = 0
	J = b1
	ba = b1
aw:
	e = *(*int32)(unsafe.Add(a, uint32(r+16+ba<<2)))
	b2 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < b2 {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = b2 + 1
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = e
	b3 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	eY = m.G27
	if b3 == eY {
		goto P
	}
	eZ = m.G5
	if e == eZ {
		goto P
	}
	b4 = m.G1
	e0 = *(*int32)(unsafe.Add(a, uint32(b3)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b4 + 22063
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e0
	e1 = m.G12
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)))
	e3 = m.Env.PyErr_Format(m, e2, b4+21685, b+16)
	a = m.M
	bH = J
	bI = r
	bJ = 23
	bK = f
	bL = d
	bM = 0
	bN = e
	goto K
ay:
	c5 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < c5 {
		goto Q
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = c6
	if c6 != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
Q:
	j = m.Env.PyDict_New(m)
	a = m.M
	if j != 0 {
		goto az
	}
	ek = b
	el = 0
	em = g
	en = k
	eo = c
	ep = 31
	eq = e
	er = f
	es = d
	goto au
P:
	if J == 0 {
		goto r
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < b5 {
		goto r
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = b6
	if b6 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
r:
	b7 = ba + 1
	aa = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	e4 = *(*int32)(unsafe.Add(a, uint32(aa)+92))
	bb = e4
aA:
	x = *(*int32)(unsafe.Add(a, uint32(bb)))
	if x == 0 {
		goto aB
	}
	e5 = m.G5
	if x != e5 {
		goto aC
	}
aB:
	b8 = *(*int32)(unsafe.Add(a, uint32(bb)+4))
	if b8 != 0 {
		bb = b8
		goto aA
	}
	bc = 0
	y = bc
	h = bc
	i = bc
aD:
	cb = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cb {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cb + 1
aE:
	e7 = m.G5
	if e != e7 {
		goto aF
	}
	cc = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = cc + 63736
	e8 = m.G4
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)))
	fa = m.Env.PyErr_Format(m, e9, cc+104538, b)
	a = m.M
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	cA = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cA {
		goto s
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cB
	if cB != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
s:
	bg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bg
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bg
	cC = *(*int32)(unsafe.Add(a, uint32(aa)+88))
	fh = m.G3
	if cC == bg {
		goto e
	}
	A = *(*int32)(unsafe.Add(a, uint32(cC)+4))
	t = *(*int32)(unsafe.Add(a, uint32(fh)))
	if A == t {
		goto t
	}
	fi = *(*int32)(unsafe.Add(a, uint32(t)+4))
	cD = *(*int32)(unsafe.Add(a, uint32(fi)+84))
	if cD&67108864 == 0 {
		goto aH
	}
	fj = Fn2349(m, A, t)
	a = m.M
	bk = fj
R:
	if bk == 0 {
		goto e
	}
t:
	cI = m.G1
	Fn2344(m, cI+36613, 25, cI+2121)
	a = m.M
	Fn2345(m, aa, b+44, b+40, b+36)
	a = m.M
	bl = *(*int32)(unsafe.Add(a, uint32(b)+44))
	cJ = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < cJ {
		goto S
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = cK
	if cK != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
S:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	bm = *(*int32)(unsafe.Add(a, uint32(b)+40))
	cL = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < cL {
		goto T
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = cM
	if cM != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
T:
	cN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = cN
	au = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if au == cN {
		goto u
	}
	cO = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < cO {
		goto u
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = cP
	if cP != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
u:
	cQ = *(*int32)(unsafe.Add(a, uint32(aa)+92))
	av = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = y
	cR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = cR
	if av == cR {
		goto v
	}
	cS = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < cS {
		goto v
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = cT
	if cT != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
v:
	if h == 0 {
		goto w
	}
	cU = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cU {
		goto w
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cV
	if cV != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
w:
	if i == 0 {
		goto b
	}
	cW = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cW {
		goto b
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cX
	if cX != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
b:
	if b7 != 4 {
		J = e
		ba = b7
		goto aw
	}
	goto ay
aC:
	b9 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < b9 {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = b9 + 1
aI:
	bd = *(*int32)(unsafe.Add(a, uint32(x)+4))
	ca = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < ca {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(bd))) = ca + 1
aJ:
	e6 = m.Env.PyException_GetTraceback(m, x)
	a = m.M
	y = x
	h = bd
	i = e6
	goto aD
c:
	bH = e
	bI = r
	bJ = af
	bK = f
	bL = d
	bM = 0
	bN = ag
	goto K
aF:
	cd = m.G1
	fb = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[59])))
	fc = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[60])))
	ab = m.Env.PyUnicode_Replace(m, e, fb, fc, int32(-1))
	a = m.M
	if ab == 0 {
		goto aG
	}
	fd = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fe = m.G21
	if fd == fe {
		goto aK
	}
	s = 0
	z = c
	ar = -2147483647
	as = b0
x:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = s
	ad = Fn2372(m, z, as, ar)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ad
	if s == 0 {
		goto y
	}
	ci = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ci {
		goto y
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cj
	if cj != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
y:
	ck = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < ck {
		goto U
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = cl
	if cl != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
U:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	cm = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < cm {
		goto V
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = cn
	if cn != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
V:
	co = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = co
	if ad == co {
		goto aL
	}
	cp = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cp {
		goto W
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = cq
	if cq != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
W:
	cr = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = cr
	if h == cr {
		goto z
	}
	cs = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cs {
		goto z
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ct
	if ct != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
z:
	if y == 0 {
		goto A
	}
	cu = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cu {
		goto A
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = cv
	if cv != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
A:
	if i == 0 {
		goto B
	}
	cw = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cw {
		goto B
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cx
	if cx != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
B:
	cy = *(*int32)(unsafe.Add(a, uint32(f)+16))
	at = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if cy <= at {
		goto X
	}
	if at <= cy>>1 {
		goto X
	}
	cz = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cz {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = cz + 1
aM:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = at + 1
	ff = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(ff+at<<2))) = e
	goto b
aK:
	K = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ac = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ce = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < ce {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = ce + 1
aN:
	cf = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < cf {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = cf + 1
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = K
	be = 2
	bf = b + 28
	cg = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cg {
		s = ac
		z = K
		ar = be
		as = bf
		goto x
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ch
	if ch != 0 {
		s = ac
		z = K
		ar = be
		as = bf
		goto x
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	s = ac
	z = K
	ar = be
	as = bf
	goto x
X:
	fg = m.Env.PyList_Append(m, f, e)
	a = m.M
	if fg != -1 {
		goto b
	}
	af = 28
	ag = 0
	goto c
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	goto s
e:
	cY = *(*int32)(unsafe.Add(a, uint32(aa)+92))
	aw = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = y
	if aw == 0 {
		goto C
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < cZ {
		goto C
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = c0
	if c0 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
C:
	if h == 0 {
		goto D
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < c1 {
		goto D
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = c2
	if c2 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
D:
	ax = 25
	ae = 0
	if i == ae {
		af = ax
		ag = ae
		goto c
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < c3 {
		af = ax
		ag = ae
		goto c
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = c4
	if c4 != 0 {
		af = ax
		ag = ae
		goto c
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	af = ax
	ag = ae
	goto c
aH:
	fk = *(*int32)(unsafe.Add(a, uint32(A)+4))
	fl = *(*int32)(unsafe.Add(a, uint32(fk)+84))
	if -1 < fl {
		goto f
	}
	if -1 < cD {
		goto f
	}
	fm = *(*int32)(unsafe.Add(a, uint32(A)+84))
	if fm&1073741824 == 0 {
		goto f
	}
	fn = int32(*(*uint8)(unsafe.Add(a, uint32(t)+87)))
	if fn&64 == 0 {
		goto f
	}
	bh = *(*int32)(unsafe.Add(a, uint32(A)+172))
	if bh == 0 {
		goto aP
	}
	cE = *(*int32)(unsafe.Add(a, uint32(bh)+8))
	if cE < 1 {
		goto e
	}
	bi = bh + 16
	cF = cE
aQ:
	fo = *(*int32)(unsafe.Add(a, uint32(bi)))
	if fo == t {
		goto t
	}
	cG = cF + -1
	if cG == 0 {
		goto e
	}
	bi = bi + 4
	cF = cG
	goto aQ
f:
	fq = m.Env.PyErr_GivenExceptionMatches(m, A, t)
	a = m.M
	bk = fq
	goto R
aP:
	bj = A
aR:
	if bj == 0 {
		goto aS
	}
	cH = *(*int32)(unsafe.Add(a, uint32(bj)+128))
	if cH != t {
		bj = cH
		goto aR
	}
	goto t
aS:
	fp = m.G18
	bk = base.B2i32(t == fp)
	goto R
az:
	c7 = m.G1
	fr = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[61])))
	bn = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[62])))
	fs = *(*int32)(unsafe.Add(a, uint32(bn)+12))
	ah = m.Env.X_PyDict_GetItem_KnownHash(m, fr, bn, fs)
	a = m.M
	if ah == 0 {
		goto aT
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < c8 {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = c8 + 1
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ah
	L = ah
aV:
	db = 0
	dc = 31
	fw = m.G1
	fx = *(*int32)(unsafe.Add(a, uint32(fw)+uint32(_consts[63])))
	fy = m.Env.PyDict_SetItem(m, j, fx, L)
	a = m.M
	if fy < db {
		n = dc
		o = L
		p = db
		goto a
	}
	dd = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < dd {
		goto Y
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = de
	if de != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
Y:
	df = m.G1
	fz = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[61])))
	bq = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[64])))
	fA = *(*int32)(unsafe.Add(a, uint32(bq)+12))
	ai = m.Env.X_PyDict_GetItem_KnownHash(m, fz, bq, fA)
	a = m.M
	if ai == 0 {
		goto aW
	}
	dg = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < dg {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = dg + 1
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ai
	N = ai
aY:
	dj = 0
	fE = m.G1
	fF = *(*int32)(unsafe.Add(a, uint32(fE)+uint32(_consts[65])))
	fG = m.Env.PyDict_SetItem(m, j, fF, N)
	a = m.M
	if fG < dj {
		n = dc
		o = N
		p = dj
		goto a
	}
	dk = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < dk {
		goto Z
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = dl
	if dl != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	dm = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dm {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = dm + 1
aZ:
	dn = m.G1
	fH = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[61])))
	bt = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[66])))
	fI = *(*int32)(unsafe.Add(a, uint32(bt)+12))
	aj = m.Env.X_PyDict_GetItem_KnownHash(m, fH, bt, fI)
	a = m.M
	if aj == 0 {
		goto a0
	}
	do = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < do {
		O = aj
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = do + 1
	O = aj
aa:
	fM = *(*int32)(unsafe.Add(a, uint32(d)+4))
	fN = m.G21
	if fM == fN {
		goto a1
	}
	ay = b0
	B = d
	u = 0
	az = -2147483647
E:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = u
	l = Fn2372(m, B, ay, az)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l
	if u == 0 {
		goto F
	}
	dv = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < dv {
		goto F
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = dw
	if dw != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
F:
	dx = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < dx {
		goto ab
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = dy
	if dy != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
ab:
	dz = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < dz {
		goto ac
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = dA
	if dA != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
ac:
	bw = 33
	if l != 0 {
		goto a2
	}
	dB = 0
	n = bw
	o = dB
	p = dB
a:
	d8 = 0
	bC = n
	bD = d8
	bE = o
	bF = p
	bG = d8
ad:
	aD = e
	an = j
	aE = bC
	aF = f
	aG = d
	aH = bD
	aI = bE
	aJ = bF
	aK = bG
	goto L
aT:
	c9 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c9 == 0 {
		goto ae
	}
	ft = m.G16
	fu = *(*int32)(unsafe.Add(a, uint32(ft)))
	fv = m.Env.PyErr_GivenExceptionMatches(m, c9, fu)
	a = m.M
	if fv != 0 {
		goto a3
	}
	bo = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bo
	n = 31
	o = bo
	p = bo
	goto a
ae:
	bp = Fn2373(m, bn)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bp
	if bp != 0 {
		L = bp
		goto aV
	}
	da = 0
	n = 31
	o = da
	p = da
	goto a
a3:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ae
aW:
	dh = m.Env.PyErr_Occurred(m)
	a = m.M
	if dh == 0 {
		goto af
	}
	fB = m.G16
	fC = *(*int32)(unsafe.Add(a, uint32(fB)))
	fD = m.Env.PyErr_GivenExceptionMatches(m, dh, fC)
	a = m.M
	if fD != 0 {
		goto a4
	}
	br = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = br
	n = 32
	o = br
	p = br
	goto a
af:
	bs = Fn2373(m, bq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bs
	if bs != 0 {
		N = bs
		goto aY
	}
	di = 0
	n = 32
	o = di
	p = di
	goto a
a4:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto af
ag:
	bB = 0
	bC = 33
	bD = d
	bE = bB
	bF = bB
	bG = bB
	goto ad
a0:
	dp = m.Env.PyErr_Occurred(m)
	a = m.M
	if dp == 0 {
		goto a5
	}
	fJ = m.G16
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)))
	fL = m.Env.PyErr_GivenExceptionMatches(m, dp, fK)
	a = m.M
	if fL == 0 {
		goto ag
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a5:
	dq = Fn2373(m, bt)
	a = m.M
	if dq == 0 {
		goto ag
	}
	O = dq
	goto aa
a1:
	ak = *(*int32)(unsafe.Add(a, uint32(d)+8))
	al = *(*int32)(unsafe.Add(a, uint32(d)+12))
	dr = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < dr {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = dr + 1
a6:
	ds = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < ds {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = ds + 1
a7:
	bu = 2
	bv = b + 28
	dt = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dt {
		ay = bv
		B = ak
		u = al
		az = bu
		goto E
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = du
	if du != 0 {
		ay = bv
		B = ak
		u = al
		az = bu
		goto E
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	ay = bv
	B = ak
	u = al
	az = bu
	goto E
a2:
	dC = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < dC {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = dC + 1
a8:
	dD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = dD
	fO = m.G1
	fP = *(*int32)(unsafe.Add(a, uint32(fO)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l
	q = m.Env.PyObject_VectorcallMethod(m, fP, b+28, int32(-2147483647), dD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q
	dE = *(*int32)(unsafe.Add(a, uint32(l)))
	if dE < 1073741824 {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
G:
	by = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = by
	if q != 0 {
		goto ba
	}
	n = bw
	o = 0
	p = by
	goto a
a9:
	bx = dE + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bx
	if bx == 0 {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	dG = bx
bc:
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = dH
	if dH != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto G
bb:
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	dF = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < dF {
		goto G
	}
	dG = dF
	goto bc
ba:
	fQ = m.G1
	dI = *(*int32)(unsafe.Add(a, uint32(fQ)+uint32(_consts[68])))
	fR = *(*int32)(unsafe.Add(a, uint32(q)+4))
	dJ = *(*int32)(unsafe.Add(a, uint32(fR)+72))
	if dJ == 0 {
		goto bd
	}
	fS = m.T0[dJ].(func(*base.Module, int32, int32) int32)(m, q, dI)
	a = m.M
	v = fS
be:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = v
	if v == 0 {
		n = bw
		o = q
		p = by
		goto a
	}
	dK = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < dK {
		goto ah
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = dL
	if dL != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
ah:
	bz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bz
	fU = m.G1
	fV = *(*int32)(unsafe.Add(a, uint32(fU)+uint32(_consts[69])))
	fW = m.Env.PyDict_SetItem(m, j, fV, v)
	a = m.M
	if bz <= fW {
		goto bf
	}
	aB = bz
	aC = v
H:
	d7 = 0
	bC = 31
	bD = d7
	bE = aB
	bF = aC
	bG = d7
	goto ad
bd:
	fT = m.Env.PyObject_GetAttr(m, q, dI)
	a = m.M
	v = fT
	goto be
bf:
	dM = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < dM {
		goto ai
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = dN
	if dN != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
ai:
	fX = m.G1
	dO = *(*int32)(unsafe.Add(a, uint32(fX)+uint32(_consts[70])))
	fY = *(*int32)(unsafe.Add(a, uint32(k)+4))
	dP = *(*int32)(unsafe.Add(a, uint32(fY)+72))
	if dP == 0 {
		goto bg
	}
	fZ = m.T0[dP].(func(*base.Module, int32, int32) int32)(m, k, dO)
	a = m.M
	w = fZ
bh:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = w
	if w != 0 {
		goto bi
	}
	dQ = 0
	n = 34
	o = dQ
	p = dQ
	goto a
bg:
	f0 = m.Env.PyObject_GetAttr(m, k, dO)
	a = m.M
	w = f0
	goto bh
bi:
	dR = 0
	f1 = m.G1
	f2 = *(*int32)(unsafe.Add(a, uint32(f1)+uint32(_consts[71])))
	f3 = m.Env.PyDict_SetItem(m, j, f2, w)
	a = m.M
	if f3 < dR {
		aB = dR
		aC = w
		goto H
	}
	dS = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < dS {
		goto aj
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = dT
	if dT != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
aj:
	dU = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dU {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = dU + 1
bj:
	bA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bA
	f4 = m.G1
	f5 = *(*int32)(unsafe.Add(a, uint32(f4)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	C = m.Env.PyObject_VectorcallMethod(m, f5, b+28, int32(-2147483647), bA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = C
	dV = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dV {
		goto ak
	}
	dW = dV + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dW
	if dW != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	if C == 0 {
		n = 35
		o = 0
		p = bA
		goto a
	}
	dX = 0
	f6 = m.G1
	f7 = *(*int32)(unsafe.Add(a, uint32(f6)+uint32(_consts[52])))
	f8 = m.Env.PyDict_SetItem(m, j, f7, C)
	a = m.M
	if !(dX <= f8) {
		aB = dX
		aC = C
		goto H
	}
	dY = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < dY {
		goto al
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = dZ
	if dZ != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
al:
	aA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aA
	f9 = m.G1
	ga = *(*int32)(unsafe.Add(a, uint32(f9)+uint32(_consts[72])))
	gb = m.Env.PyDict_SetItem(m, j, ga, f)
	a = m.M
	if !(aA <= gb) {
		aB = 0
		aC = aA
		goto H
	}
	P = Fn2426(m, j)
	a = m.M
	if P == 0 {
		a3 = j
		a4 = 38
		a5 = c
		a6 = e
		a7 = f
		a8 = d
		goto g
	}
	D = Fn2427(m, P)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = D
	if D == 0 {
		d0 = 0
		aD = e
		an = P
		aE = 38
		aF = f
		aG = d
		aH = d0
		aI = d0
		aJ = aA
		aK = j
		goto L
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < d1 {
		goto am
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = d2
	if d2 != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
am:
	gc = m.G1
	gd = *(*int32)(unsafe.Add(a, uint32(gc)+uint32(_consts[73])))
	d3 = m.Env.PyUnicode_Join(m, gd, D)
	a = m.M
	if d3 == 0 {
		d4 = 0
		aL = e
		aM = 38
		aN = f
		aO = d
		aP = d4
		aQ = d4
		aR = D
		aS = j
		goto at
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < d5 {
		goto an
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = d6
	if d6 != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
an:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	Q = b
	R = j
	ao = g
	S = d3
	T = k
	U = c
	V = e
	W = f
	X = d
	goto I
}
func Fn4922(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var al, eq, b, bv, bw, aU, aV, bx, aW, by, aX, bz, er, es, y, et int32
	var bA, eu, bB, am, bC, an, bD, ao, bE, ev, ap, bF, aq, bG, bH, ar int32
	var bI, aY, aZ, O, bJ, ew, bK, ex, bL, bM, bN, as, bO, at, a0, au int32
	var ey, av, bP, P, ez, bQ, bR, eA, eB, eC, bS, bT, aw, bU, bV, ax int32
	var bW, bX, bY, ay, Q, az, z, R, S, a1, bZ, eD, T, eE, a2, l int32
	var eF, b0, a3, b1, a4, b2, eG, n, o, p, b3, eH, a5, eI, U, b4 int32
	var b5, eJ, eK, eL, b6, b7, eM, eN, eO, a6, eP, b8, eQ, b9, eR, ca int32
	var eS, eT, eU, eV, cb, eW, A, eX, cc, eY, cd, eZ, ce, cf, cg, ch int32
	var ci, cj, ck, c, cl, cm, e0, a7, e1, V, cn, co, e2, e3, e4, cp int32
	var a8, q, e5, cq, e6, cr, e7, e8, i, aA, cs, ct, cu, cv, e9, fa int32
	var aB, a9, cw, cx, cy, cz, W, cA, cB, cC, fb, aC, cD, cE, ba, cF int32
	var cG, f, cH, fc, fd, cI, cJ, aD, cK, fe, cL, bb, cM, cN, X, ff int32
	var fg, fh, fi, bc, cO, cP, fj, fk, fl, aE, cQ, bd, cR, cS, cT, be int32
	var Y, Z, cU, g, cV, cW, cX, cY, cZ, c0, c1, bf, fm, bg, r, aa int32
	var c2, c3, c4, bh, fn, c5, fo, fp, c6, c7, c8, c9, da, fq, fr, fs int32
	var db, dc, dd, de, df, dg, ab, e, d, bi, dh, ft, bj, fu, ac, di int32
	var dj, fv, fw, fx, dk, h, dl, dm, fy, fz, dn, do, dp, fA, bk, dq int32
	var fB, fC, fD, aF, bl, dr, ds, dt, du, ad, dv, dw, dx, fE, aG, dy int32
	var dz, bm, dA, dB, dC, dD, j, dE, dF, dG, dH, fF, bn, fG, ae, dI int32
	var dJ, fH, fI, fJ, dK, bo, s, dL, bp, fK, fL, B, dM, dN, fM, fN int32
	var fO, C, af, dO, dP, bq, br, dQ, dR, k, aH, t, aI, u, dS, dT int32
	var dU, dV, dW, dX, dY, dZ, d0, ag, d1, d2, bs, bt, d3, d4, D, E int32
	var F, G, H, I, J, K, L, aJ, d5, d6, ah, v, ai, aj, aK, aL int32
	var d7, d8, aM, d9, ea, eb, ec, ed, bu, aN, aO, aP, aQ, ee, ef, N int32
	var w, x, eg, eh, ei, ej, aR, ek, el, aS, em, en, aT, eo, ep, ak int32
	var fP, fQ int64
	_, _, _, _, _ = ez, eC, fi, fl, fs
	al = 0
	eq = m.G0
	b = eq - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	bv = m.G1
	fP = *(*int64)(unsafe.Add(a, uint32(bv)+uint32(_consts[74])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = fP
	fQ = *(*int64)(unsafe.Add(a, uint32(bv)+uint32(_consts[75])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = fQ
	bw = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == al {
		goto A
	}
	aU = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aU <= -1 {
		goto a
	}
	if aU == 0 {
		goto A
	}
	switch l2 {
	case 0:
		goto B
	case 1:
		goto C
	case 2:
		goto D
	case 3:
		goto al
	default:
	}
am:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	P = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = P + 31054
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = P + 21920
	ez = base.B2i32(l2 < 0)
	if l2 < 0 {
		goto an
	}
	bQ = P + 5130
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bQ
	if l2 < 0 {
		goto ap
	}
	bR = 3
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bR
	eA = m.G12
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	eC = m.Env.PyErr_Format(m, eB, P+104287, b)
	a = m.M
a:
	aw = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if aw == 0 {
		goto h
	}
	bU = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < bU {
		goto h
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = bV
	if bV != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
h:
	ax = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if ax == 0 {
		goto i
	}
	bW = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < bW {
		goto i
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = bX
	if bX != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
i:
	bY = m.G1
	Fn4766(m, bY+31047, 672, bY+922)
	a = m.M
	ak = 0
f:
	m.G0 = b + 128
	return ak
j:
	a1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = a1
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = a1
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = a1
	bZ = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bZ {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = bZ + 1
ar:
	eD = m.G5
	if z != eD {
		c = z
		goto b
	}
	T = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	eE = *(*int32)(unsafe.Add(a, uint32(T)+92))
	a2 = eE
as:
	l = *(*int32)(unsafe.Add(a, uint32(a2)))
	if l == 0 {
		goto at
	}
	eF = m.G5
	if l != eF {
		goto au
	}
at:
	b0 = *(*int32)(unsafe.Add(a, uint32(a2)+4))
	if b0 != 0 {
		a2 = b0
		goto as
	}
	a3 = 0
	n = a3
	o = a3
	p = a3
av:
	b3 = m.G1
	eH = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[76])))
	a5 = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[77])))
	eI = *(*int32)(unsafe.Add(a, uint32(a5)+12))
	U = m.Env.X_PyDict_GetItem_KnownHash(m, eH, a5, eI)
	a = m.M
	if U == 0 {
		goto aw
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < b4 {
		A = U
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = b4 + 1
	A = U
E:
	eX = m.G5
	cc = *(*int32)(unsafe.Add(a, uint32(eX)))
	if 1073741823 < cc {
		goto F
	}
	eY = m.G5
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(eY))) = cd
	if cd != 0 {
		goto F
	}
	eZ = m.G5
	m.Env.X_Py_Dealloc(m, eZ)
	a = m.M
F:
	ce = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ce
	if n == ce {
		goto k
	}
	cf = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cf {
		goto k
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cg
	if cg != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
k:
	if o == 0 {
		goto l
	}
	ch = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ch {
		goto l
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ci
	if ci != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
l:
	if p == 0 {
		c = A
		goto b
	}
	cj = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cj {
		c = A
		goto b
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ck
	if ck != 0 {
		c = A
		goto b
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	c = A
b:
	cl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cl
	cm = m.G1
	e0 = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[76])))
	a7 = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[78])))
	e1 = *(*int32)(unsafe.Add(a, uint32(a7)+12))
	V = m.Env.X_PyDict_GetItem_KnownHash(m, e0, a7, e1)
	a = m.M
	if V == cl {
		goto ax
	}
	cn = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < cn {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = cn + 1
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = V
	q = V
az:
	e5 = m.G1
	cq = *(*int32)(unsafe.Add(a, uint32(e5)+uint32(_consts[79])))
	e6 = *(*int32)(unsafe.Add(a, uint32(q)+4))
	cr = *(*int32)(unsafe.Add(a, uint32(e6)+72))
	if cr == 0 {
		goto aA
	}
	e7 = m.T0[cr].(func(*base.Module, int32, int32) int32)(m, q, cq)
	a = m.M
	i = e7
aB:
	aA = 678
	if i != 0 {
		goto aC
	}
	cs = 0
	D = cs
	E = c
	F = cs
	G = aA
c:
	H = D
	I = E
	J = 0
	K = F
	L = G
d:
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if aJ == 0 {
		goto m
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < d5 {
		goto m
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = d6
	if d6 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
m:
	ah = J
	v = H
	ai = I
	aj = K
	aK = L
n:
	aL = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if aL == 0 {
		goto o
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < d7 {
		goto o
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = d8
	if d8 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
o:
	aM = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if aM == 0 {
		goto p
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < d9 {
		goto p
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = ea
	if ea != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
p:
	if v == 0 {
		goto q
	}
	eb = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < eb {
		goto q
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ec
	if ec != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
q:
	ed = m.G1
	Fn4766(m, ed+31047, aK, ed+922)
	a = m.M
	bu = 0
	if ah == bu {
		N = ai
		w = bu
		x = aj
		goto r
	}
	aN = ah
	aO = ai
	aP = bu
	aQ = aj
aD:
	ee = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < ee {
		N = aO
		w = aP
		x = aQ
		goto r
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = ef
	if ef != 0 {
		N = aO
		w = aP
		x = aQ
		goto r
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
	N = aO
	w = aP
	x = aQ
r:
	if x == 0 {
		goto s
	}
	eg = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < eg {
		goto s
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = eh
	if eh != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
s:
	ei = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ei {
		goto G
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = ej
	if ej != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
G:
	aR = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if aR == 0 {
		goto t
	}
	ek = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < ek {
		goto t
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = el
	if el != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
t:
	aS = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if aS == 0 {
		goto u
	}
	em = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < em {
		goto u
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = en
	if en != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
u:
	aT = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if aT == 0 {
		ak = w
		goto f
	}
	eo = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < eo {
		ak = w
		goto f
	}
	ep = eo + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = ep
	if ep != 0 {
		ak = w
		goto f
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
	ak = w
	goto f
g:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = Q
	z = ay
	R = Q
	S = az
	goto j
aE:
	if y == 0 {
		goto a
	}
	bS = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bS {
		goto a
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bT
	if bT != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	goto a
A:
	switch l2 {
	case 0:
		goto aF
	case 1:
		aY = al
		aZ = 0
		goto H
	case 2:
		bH = al
		goto I
	case 3:
		goto aG
	default:
		goto am
	}
B:
	er = m.G1
	es = Fn4845(m, l3, l1+l2<<2, b+96, b+80, l2, aU, er+31054)
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if es < 0 {
		goto aE
	}
	if y != 0 {
		am = y
		goto aH
	}
	et = m.G5
	bA = *(*int32)(unsafe.Add(a, uint32(et)))
	if 1073741823 < bA {
		goto aI
	}
	eu = m.G5
	*(*int32)(unsafe.Add(a, uint32(eu))) = bA + 1
aI:
	bB = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bB
	am = bB
aH:
	bC = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if bC != 0 {
		ao = bC
		goto aJ
	}
	an = *(*int32)(unsafe.Add(a, uint32(bw)+8))
	bD = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < bD {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = bD + 1
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = an
	ao = an
aJ:
	bE = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if bE != 0 {
		z = am
		R = bE
		S = ao
		goto j
	}
	ev = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(ev)+uint32(_consts[80])))
	bF = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < bF {
		ay = am
		Q = ap
		az = ao
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = bF + 1
	ay = am
	Q = ap
	az = ao
	goto g
C:
	aX = *(*int32)(unsafe.Add(a, uint32(l1)))
	bz = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < bz {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = bz + 1
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aX
	goto B
D:
	aW = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	by = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < by {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = by + 1
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aW
	goto C
al:
	aV = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bx = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < bx {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = bx + 1
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aV
	goto D
J:
	if a0 != 0 {
		z = at
		R = a0
		S = au
		goto j
	}
	ey = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[80])))
	bP = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < bP {
		ay = at
		Q = av
		az = au
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = bP + 1
	ay = at
	Q = av
	az = au
	goto g
K:
	as = *(*int32)(unsafe.Add(a, uint32(bw)+8))
	bO = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < bO {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = bO + 1
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = as
	at = bM
	a0 = bN
	au = as
	goto J
aF:
	ew = m.G5
	bK = *(*int32)(unsafe.Add(a, uint32(ew)))
	if 1073741823 < bK {
		goto aP
	}
	ex = m.G5
	*(*int32)(unsafe.Add(a, uint32(ex))) = bK + 1
aP:
	bL = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bL
	bM = bL
	bN = 0
	goto K
H:
	O = *(*int32)(unsafe.Add(a, uint32(l1)))
	bJ = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bJ {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = bJ + 1
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = O
	if aZ == 0 {
		bM = O
		bN = aY
		goto K
	}
	at = O
	a0 = aY
	au = aZ
	goto J
I:
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bI = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < bI {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = bI + 1
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ar
	aY = bH
	aZ = ar
	goto H
aG:
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bG = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < bG {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = bG + 1
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aq
	bH = aq
	goto I
an:
	bQ = P + 5883
	goto ao
ap:
	bR = 0
	goto aq
au:
	b1 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < b1 {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = b1 + 1
aT:
	a4 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	b2 = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < b2 {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(a4))) = b2 + 1
aU:
	eG = m.Env.PyException_GetTraceback(m, l)
	a = m.M
	n = a4
	o = l
	p = eG
	goto av
aw:
	b5 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b5 == 0 {
		goto aV
	}
	eJ = m.G16
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	eL = m.Env.PyErr_GivenExceptionMatches(m, b5, eK)
	a = m.M
	if eL == 0 {
		goto aW
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aV:
	b6 = Fn4790(m, a5)
	a = m.M
	if b6 != 0 {
		A = b6
		goto E
	}
aW:
	b7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = b7
	eM = m.G13
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	eO = Fn4765(m, T, eN)
	a = m.M
	if eO != 0 {
		goto aX
	}
	cb = 675
aY:
	Fn4768(m, T, n, o, p)
	a = m.M
	eW = m.G5
	D = b7
	E = eW
	F = 0
	G = cb
	goto c
aX:
	a6 = m.G1
	Fn4766(m, a6+31047, 675, a6+922)
	a = m.M
	Fn4767(m, T, b+124, b+120, b+116)
	a = m.M
	eP = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[81])))
	b8 = Fn4769(m, eP)
	a = m.M
	if b8 == 0 {
		cb = 677
		goto aY
	}
	eQ = m.G5
	b9 = *(*int32)(unsafe.Add(a, uint32(eQ)))
	if 1073741823 < b9 {
		goto L
	}
	eR = m.G5
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(eR))) = ca
	if ca != 0 {
		goto L
	}
	eS = m.G5
	m.Env.X_Py_Dealloc(m, eS)
	a = m.M
L:
	eT = *(*int32)(unsafe.Add(a, uint32(b)+124))
	Fn4752(m, eT)
	a = m.M
	eU = *(*int32)(unsafe.Add(a, uint32(b)+120))
	Fn4752(m, eU)
	a = m.M
	eV = *(*int32)(unsafe.Add(a, uint32(b)+116))
	Fn4752(m, eV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	Fn4768(m, T, n, o, p)
	a = m.M
	c = b8
	goto b
M:
	D = d4
	E = c
	F = 0
	G = aA
	goto c
N:
	D = r
	E = c
	F = d3
	G = 678
	goto c
e:
	bi = 0
	*(*int32)(unsafe.Add(a, uint32(ab))) = bi
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bi
	dh = m.G1
	ft = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[76])))
	bj = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[82])))
	fu = *(*int32)(unsafe.Add(a, uint32(bj)+12))
	ac = m.Env.X_PyDict_GetItem_KnownHash(m, ft, bj, fu)
	a = m.M
	if ac == bi {
		goto aZ
	}
	di = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < di {
		h = ac
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = di + 1
	h = ac
O:
	dl = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dl {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = dl + 1
a0:
	dm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = dm
	fy = m.G1
	fz = *(*int32)(unsafe.Add(a, uint32(fy)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = e
	dn = m.Env.PyObject_VectorcallMethod(m, fz, b+96, int32(-2147483647), dm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = dn
	do = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < do {
		bk = dn
		goto a1
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = dp
	if dp != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
a2:
	fA = *(*int32)(unsafe.Add(a, uint32(b)+124))
	bk = fA
a1:
	dq = 679
	if bk != 0 {
		goto a3
	}
	H = h
	I = c
	J = e
	K = d
	L = dq
	goto d
P:
	m.Env.X_Py_Dealloc(m, dd)
	a = m.M
	ab = de
	e = df
	d = dg
	goto e
a4:
	db = cU + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = db
	dc = b + 116
	if db != 0 {
		ab = dc
		e = Y
		d = Z
		goto e
	}
	dd = f
	de = dc
	df = Y
	dg = Z
	goto P
a5:
	c0 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < c0 {
		goto Q
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = c1
	if c1 != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
Q:
	bf = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bf
	fm = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bg = *(*int32)(unsafe.Add(a, uint32(fm)+112))
	r = m.T0[bg].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	if r == bf {
		c2 = bf
		goto a6
	}
	aa = m.T0[bg].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aa
	if aa != 0 {
		goto a7
	}
	c2 = 1
a6:
	c3 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < c3 {
		goto R
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = c4
	if c4 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
R:
	bh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bh
	fn = Fn4869(m)
	a = m.M
	if fn == bh {
		goto a8
	}
	ah = bh
	v = r
	ai = c
	aj = 0
	aK = cV
	goto n
S:
	cZ = 0
	ah = cX
	v = cZ
	ai = c
	aj = cZ
	aK = cY
	goto n
T:
	cX = 0
	cY = cW
	goto S
ax:
	co = m.Env.PyErr_Occurred(m)
	a = m.M
	if co == 0 {
		goto U
	}
	e2 = m.G16
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	e4 = m.Env.PyErr_GivenExceptionMatches(m, co, e3)
	a = m.M
	if e4 != 0 {
		goto a9
	}
	cp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cp
	cX = cp
	cY = 678
	goto S
U:
	a8 = Fn4790(m, a7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = a8
	if a8 != 0 {
		q = a8
		goto az
	}
	cW = 678
	goto T
a9:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto U
aA:
	e8 = m.Env.PyObject_GetAttr(m, q, cq)
	a = m.M
	i = e8
	goto aB
aC:
	ct = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ct {
		goto V
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cu
	if cu != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
V:
	cv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cv
	e9 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	fa = m.G21
	if e9 == fa {
		goto ba
	}
	W = i
	cA = b + 96 | 4
	cB = cv
	cC = -2147483645
bb:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cB
	fb = Fn4772(m, W, cA, cC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = fb
	aC = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if aC == 0 {
		goto v
	}
	cD = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < cD {
		goto v
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = cE
	if cE != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
v:
	ba = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ba
	cF = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cF {
		goto W
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = cG
	if cG != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
W:
	f = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if f == 0 {
		d4 = ba
		goto M
	}
	cH = *(*int32)(unsafe.Add(a, uint32(f)+4))
	fc = m.G31
	if cH == fc {
		goto bc
	}
	fd = m.G32
	if cH != fd {
		goto bd
	}
	cI = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if cI != 2 {
		X = cI
		goto X
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aD = *(*int32)(unsafe.Add(a, uint32(cJ)))
	cK = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < cK {
		cL = cJ
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = cK + 1
	fe = *(*int32)(unsafe.Add(a, uint32(f)+12))
	cL = fe
be:
	bb = *(*int32)(unsafe.Add(a, uint32(cL)+4))
	cM = *(*int32)(unsafe.Add(a, uint32(bb)))
	if cM <= 1073741823 {
		cS = cM
		cT = aD
		be = bb
		goto Y
	}
	Y = aD
	Z = bb
Z:
	cU = *(*int32)(unsafe.Add(a, uint32(f)))
	if cU <= 1073741823 {
		goto a4
	}
	ab = b + 116
	e = Y
	d = Z
	goto e
ba:
	aB = *(*int32)(unsafe.Add(a, uint32(i)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aB
	a9 = *(*int32)(unsafe.Add(a, uint32(i)+8))
	cw = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < cw {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = cw + 1
bf:
	cx = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < cx {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = cx + 1
bg:
	cy = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cy {
		goto aa
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cz
	if cz != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
aa:
	W = a9
	cA = b + 96
	cB = aB
	cC = 4
	goto bb
bd:
	g = m.Env.PyObject_GetIter(m, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = g
	cV = 678
	if g != 0 {
		goto a5
	}
	cW = cV
	goto T
Y:
	*(*int32)(unsafe.Add(a, uint32(be))) = cS + 1
	Y = cT
	Z = be
	goto Z
bh:
	aE = *(*int32)(unsafe.Add(a, uint32(f)+16))
	cQ = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < cQ {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = cQ + 1
bi:
	bd = *(*int32)(unsafe.Add(a, uint32(f)+20))
	cR = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741824 <= cR {
		Y = aE
		Z = bd
		goto Z
	}
	cS = cR
	cT = aE
	be = bd
	goto Y
X:
	if X < 3 {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 2
	ff = m.G1
	fg = m.G22
	fh = *(*int32)(unsafe.Add(a, uint32(fg)))
	fi = m.Env.PyErr_Format(m, fh, ff+104371, b+32)
	a = m.M
	D = ba
	E = c
	F = 0
	G = aA
	goto c
bc:
	cN = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if cN == 2 {
		goto bh
	}
	X = cN
	goto X
bj:
	bc = 0
	if X < bc {
		d4 = bc
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = X
	cO = m.G1
	if X == 1 {
		goto bk
	}
	cP = 21920
bl:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cO + cP
	fj = m.G22
	fk = *(*int32)(unsafe.Add(a, uint32(fj)))
	fl = m.Env.PyErr_Format(m, fk, cO+45284, b+48)
	a = m.M
	D = bc
	E = c
	F = 0
	G = aA
	goto c
bk:
	cP = 104833
	goto bl
a8:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c2
	c9 = m.G1
	if r != 0 {
		goto bm
	}
	da = 21920
bn:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c9 + da
	fq = m.G22
	fr = *(*int32)(unsafe.Add(a, uint32(fq)))
	fs = m.Env.PyErr_Format(m, fr, c9+45284, b+64)
	a = m.M
	d3 = 0
	goto N
a7:
	c5 = 0
	fo = m.T0[bg].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	fp = Fn4868(m, fo, 2)
	a = m.M
	if fp < c5 {
		d3 = c5
		goto N
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(g)))
	if !(c6 <= 1073741823) {
		ab = b + 124
		e = r
		d = aa
		goto e
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = c7
	c8 = b + 124
	if c7 == 0 {
		dd = g
		de = c8
		df = r
		dg = aa
		goto P
	}
	ab = c8
	e = r
	d = aa
	goto e
bm:
	da = 104833
	goto bn
ab:
	H = 0
	I = c
	J = e
	K = d
	L = 679
	goto d
aZ:
	dj = m.Env.PyErr_Occurred(m)
	a = m.M
	if dj == 0 {
		goto bo
	}
	fv = m.G16
	fw = *(*int32)(unsafe.Add(a, uint32(fv)))
	fx = m.Env.PyErr_GivenExceptionMatches(m, dj, fw)
	a = m.M
	if fx == 0 {
		goto ab
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bo:
	dk = Fn4790(m, bj)
	a = m.M
	if dk == 0 {
		goto ab
	}
	h = dk
	goto O
a3:
	fB = *(*int32)(unsafe.Add(a, uint32(h)+4))
	fC = m.G21
	if fB == fC {
		goto bp
	}
	fD = *(*int32)(unsafe.Add(a, uint32(b)+120))
	ad = h
	dv = fD
	dw = b + 96 | 4
	dx = -2147483644
bq:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bk
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = dv
	fE = Fn4772(m, ad, dw, dx)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = fE
	aG = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if aG == 0 {
		goto w
	}
	dy = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < dy {
		goto w
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = dz
	if dz != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
w:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	bm = *(*int32)(unsafe.Add(a, uint32(b)+124))
	dA = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < dA {
		goto ac
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = dB
	if dB != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	dC = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < dC {
		goto ad
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = dD
	if dD != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
ad:
	j = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if j != 0 {
		goto br
	}
	H = 0
	I = c
	J = e
	K = d
	L = dq
	goto d
bp:
	aF = *(*int32)(unsafe.Add(a, uint32(h)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aF
	bl = *(*int32)(unsafe.Add(a, uint32(h)+8))
	dr = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < dr {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = dr + 1
bs:
	ds = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < ds {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(bl))) = ds + 1
bt:
	dt = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dt {
		goto ae
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = du
	if du != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
ae:
	ad = bl
	dv = aF
	dw = b + 96
	dx = 5
	goto bq
br:
	dE = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dE {
		goto af
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = dF
	if dF != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
af:
	dG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = dG
	dH = m.G1
	fF = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[76])))
	bn = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[82])))
	fG = *(*int32)(unsafe.Add(a, uint32(bn)+12))
	ae = m.Env.X_PyDict_GetItem_KnownHash(m, fF, bn, fG)
	a = m.M
	if ae == dG {
		goto bu
	}
	dI = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < dI {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = dI + 1
bv:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ae
	s = ae
bw:
	dL = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dL {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = dL + 1
bx:
	bp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bp
	fK = m.G1
	fL = *(*int32)(unsafe.Add(a, uint32(fK)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = d
	B = m.Env.PyObject_VectorcallMethod(m, fL, b+96, int32(-2147483647), bp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = B
	dM = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dM {
		goto ag
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dN
	if dN != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
ag:
	if B != 0 {
		goto by
	}
	H = bp
	I = c
	J = j
	K = d
	L = 680
	goto d
x:
	ah = j
	v = bs
	ai = c
	aj = d
	aK = bt
	goto n
bu:
	dJ = m.Env.PyErr_Occurred(m)
	a = m.M
	if dJ == 0 {
		goto ah
	}
	fH = m.G16
	fI = *(*int32)(unsafe.Add(a, uint32(fH)))
	fJ = m.Env.PyErr_GivenExceptionMatches(m, dJ, fI)
	a = m.M
	if fJ != 0 {
		goto bz
	}
	dK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = dK
	bs = dK
	bt = 680
	goto x
ah:
	bo = Fn4790(m, bn)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bo
	if bo != 0 {
		s = bo
		goto bw
	}
	bs = 0
	bt = 680
	goto x
bz:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ah
by:
	fM = *(*int32)(unsafe.Add(a, uint32(s)+4))
	fN = m.G21
	if fM == fN {
		goto bA
	}
	fO = *(*int32)(unsafe.Add(a, uint32(b)+124))
	k = 0
	aH = b + 96 | 4
	t = fO
	aI = -2147483644
y:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = k
	u = Fn4772(m, t, aH, aI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = u
	if k == 0 {
		goto z
	}
	dS = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < dS {
		goto z
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = dT
	if dT != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
z:
	dU = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < dU {
		goto ai
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = dV
	if dV != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
ai:
	dW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = dW
	dX = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < dX {
		goto aj
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = dY
	if dY != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	if u != 0 {
		goto bB
	}
	bs = dW
	bt = 680
	goto x
bA:
	C = *(*int32)(unsafe.Add(a, uint32(s)+8))
	af = *(*int32)(unsafe.Add(a, uint32(s)+12))
	dO = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < dO {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = dO + 1
bC:
	dP = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < dP {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = dP + 1
bD:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = C
	bq = 5
	br = b + 96
	dQ = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < dQ {
		k = af
		aH = br
		t = C
		aI = bq
		goto y
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = dR
	if dR != 0 {
		k = af
		aH = br
		t = C
		aI = bq
		goto y
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	k = af
	aH = br
	t = C
	aI = bq
	goto y
bB:
	dZ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dZ {
		goto ak
	}
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = d0
	if d0 != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
ak:
	ag = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ag
	if ag == 0 {
		H = 0
		I = c
		J = j
		K = u
		L = 681
		goto d
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < d1 {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = d1 + 1
bE:
	*(*int32)(unsafe.Add(a, uint32(ag)+16)) = j
	d2 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < d2 {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = d2 + 1
bF:
	*(*int32)(unsafe.Add(a, uint32(ag)+20)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	aN = j
	aO = c
	aP = ag
	aQ = u
	goto aD
}
func Fn5010(m *base.Module, l0 int32) int32 {
	a := m.M
	var dd, b, de, aP, df, dg, dh, aQ, aR, ab, an, aS, aT, aU, aV, aW int32
	var aX, ao, di, dj, dk, dl, ap, aY, aq, aZ, dm, a0, ar, dn, a1, do int32
	var a2, a3, a4, a5, a6, a7, a8, as, h, T, a9, ba, at, dp, dq, A int32
	var ac, r, dr, ds, bb, bc, dt, bd, be, au, U, du, dv, av, ad, aw int32
	var ax, ae, af, ay, ag, az, aA, dw, dx, bf, bg, ah, dy, ai, bh, bi int32
	var dz, bj, bk, dA, aj, bl, dB, bm, dC, bn, dD, bo, bp, bq, aB, dE int32
	var dF, dG, br, dH, dI, bs, V, bt, bu, bv, bw, dJ, dK, aC, dL, dM int32
	var dN, bx, by, bz, bA, bB, bC, bD, dO, dP, dQ, dR, dS, aD, dT, dU int32
	var dV, dW, aE, dX, dY, bE, dZ, d0, n, aF, d1, d2, d3, d4, d5, bF int32
	var d6, B, d7, s, bG, d8, bH, C, d9, ea, eb, bI, bJ, bK, bL, bM int32
	var ec, ed, t, bN, ee, bO, D, ef, eg, eh, bP, bQ, bR, bS, bT, ei int32
	var ej, u, bU, ek, bV, E, el, em, en, bW, bX, bY, bZ, b0, eo, ep int32
	var v, b1, eq, b2, F, er, es, et, b3, b4, b5, b6, b7, eu, ev, w int32
	var b8, ew, b9, G, ex, ey, ez, ca, cb, cc, cd, H, eA, eB, eC, eD int32
	var eE, I, W, eF, eG, eH, eI, aG, ce, J, eJ, eK, eL, cf, cg, ch int32
	var ci, cj, ck, eM, eN, x, cl, eO, cm, K, eP, eQ, eR, cn, co, cp int32
	var cq, eS, eT, y, cr, eU, eV, L, N, cs, ct, cu, cv, eW, O, cw int32
	var cx, cy, eX, eY, eZ, cz, cA, e0, e1, P, e2, Q, cB, cC, e3, R int32
	var cD, cE, cF, e4, e5, e6, cG, cH, i, ak, cI, e7, e8, e9, cJ, fa int32
	var fb, fc, cK, fd, fe, ff, X, aH, fg, fh, fi, fj, p, fk, Y, cL int32
	var fl, fm, fn, cM, cN, j, al, cO, fo, fp, fq, cP, fr, fs, ft, cQ int32
	var fu, fv, fw, Z, aI, fx, fy, fz, fA, q, fB, aa, cR, fC, fD, fE int32
	var cS, cT, S, cU, fF, fG, fH, cV, cW, e, f, g, cX, cY, k, l int32
	var cZ, c0, z, o, c1, c2, c3, aJ, aK, c4, c5, fI, fJ, fK, aL, aM int32
	var c6, c7, c, d, fL, c8, fM, fN, aN, c9, am, fO, da, db, fP, fQ int32
	var fR, fS, fT, fU, dc, aO int32
	var fV, fW int64
	_, _, _ = dm, fk, fB
	dd = m.G0
	b = dd - 256
	m.G0 = b
	de = m.G1
	aP = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[84])))
	if aP == 0 {
		goto P
	}
	if aP != l0 {
		goto Q
	}
	aO = 0
k:
	m.G0 = b + 256
	return aO
P:
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < aQ {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = aQ + 1
R:
	aR = m.G1
	*(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[84]))) = l0
	ab = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[85]))) = ab
	an = 0
	if ab != 0 {
		goto S
	}
	c = an
	d = 1
a:
	fL = m.G1
	c8 = *(*int32)(unsafe.Add(a, uint32(fL)+uint32(_consts[84])))
	if c8 == 0 {
		goto T
	}
	fM = m.G1
	fN = *(*int32)(unsafe.Add(a, uint32(fM)+uint32(_consts[85])))
	if c^1|base.B2i32(fN == 0) != 0 {
		am = c8
		goto U
	}
	aN = m.G1
	Fn5022(m, aN+32931, d, aN+1866)
	a = m.M
	c9 = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[84])))
	if c9 == 0 {
		goto e
	}
	am = c9
U:
	fO = m.G1
	*(*int32)(unsafe.Add(a, uint32(fO)+uint32(_consts[84]))) = 0
	da = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < da {
		goto e
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = db
	if db != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
e:
	fT = m.G1
	fU = *(*int32)(unsafe.Add(a, uint32(fT)+uint32(_consts[84])))
	if fU != 0 {
		goto V
	}
	dc = -1
W:
	aO = dc
	goto k
Q:
	df = m.G1
	dg = m.G6
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	m.Env.PyErr_SetString(m, dh, df+101230)
	a = m.M
	aO = -1
	goto k
S:
	aS = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < aS {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = aS + 1
X:
	aT = m.G1
	aU = m.Env.PyImport_AddModuleRef(m, aT+15978)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[86]))) = aU
	if aU == 0 {
		c = an
		d = 1
		goto a
	}
	aV = m.G1
	aW = m.Env.PyImport_AddModuleRef(m, aV+57963)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[87]))) = aW
	if aW == 0 {
		c = an
		d = 1
		goto a
	}
	aX = 0
	ao = m.G1
	di = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[84])))
	dj = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[86])))
	dk = m.Env.PyObject_SetAttrString(m, di, ao+84169, dj)
	a = m.M
	if !(aX <= dk) {
		c = aX
		d = 1
		goto a
	}
	dl = m.G7
	ap = *(*int32)(unsafe.Add(a, uint32(dl)))
	if ap&-65536 == 51314688 {
		goto Y
	}
	aY = 16
	*(*int32)(unsafe.Add(a, uint32(b+32))) = int32(uint32(ap) >> 24)
	*(*int32)(unsafe.Add(a, uint32(b+36))) = int32(uint32(ap)>>(uint(aY)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 64424509443
	aq = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aq + 32936
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aq + 46433
	aZ = b + 48
	dm = m.Env.PyOS_snprintf(m, aZ, int32(200), aq+68343, b+aY)
	a = m.M
	a0 = 1
	ar = 0
	dn = m.Env.PyErr_WarnEx(m, ar, aZ, a0)
	a = m.M
	if dn < ar {
		c = ar
		d = a0
		goto a
	}
Y:
	a1 = 0
	do = m.G1
	a2 = m.Env.PyTuple_New(m, a1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[88]))) = a2
	if a2 == 0 {
		c = a1
		d = 1
		goto a
	}
	a3 = 0
	a4 = m.G1
	a5 = m.Env.PyBytes_FromStringAndSize(m, a4+104833, a3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[89]))) = a5
	if a5 == 0 {
		c = a3
		d = 1
		goto a
	}
	a6 = 0
	a7 = m.G1
	a8 = m.Env.PyUnicode_FromStringAndSize(m, a7+104833, a6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[90]))) = a8
	if a8 == 0 {
		c = a6
		d = 1
		goto a
	}
	as = 0
	h = m.Env.PyBytes_FromStringAndSize(m, as, int32(1185))
	a = m.M
	if h == as {
		c = as
		d = 1
		goto a
	}
	T = h + 16
	a9 = 0
	ba = a9
	at = a9
Z:
	dp = m.G1
	dq = int32(*(*uint8)(unsafe.Add(a, uint32(dp+416496+at))))
	A = ba
	ac = dq | 65280
	r = at + 1
aa:
	if ac&1 == 0 {
		goto ab
	}
	dr = m.G1
	ds = int32(*(*uint8)(unsafe.Add(a, uint32(dr+416496+r))))
	*(*uint8)(unsafe.Add(a, uint32(T+A))) = uint8(ds)
	bb = 1
	ae = A + bb
	af = r + bb
ac:
	if 1185 <= uint32(ae) {
		goto ad
	}
	if ac&512 == 0 {
		ba = ae
		at = af
		goto Z
	}
	A = ae
	ac = int32(uint32(ac) >> 1)
	r = af
	goto aa
ad:
	if af != 770 {
		goto ae
	}
	ay = 0
	ag = ay
	az = ay
	aA = ay
af:
	dw = m.G1
	dx = int32(*(*uint8)(unsafe.Add(a, uint32(dw+416160+ag))))
	bf = dx & 127
	bg = 0
	ah = m.Env.PyUnicode_DecodeUTF8(m, T+az, bf, bg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ah
	if ah == bg {
		ai = ah
		goto l
	}
	if uint32(aA) < 12 {
		ai = ah
		goto l
	}
	m.Env.PyUnicode_InternInPlace(m, b+48)
	a = m.M
	dy = *(*int32)(unsafe.Add(a, uint32(b)+48))
	ai = dy
l:
	if ai != 0 {
		goto ag
	}
	bh = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bh {
		goto h
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bi
	if bi != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
h:
	c = 0
	d = 1
	goto a
ab:
	bc = r + 2
	dt = m.G1
	bd = dt + 416496 + r
	be = int32(*(*int8)(unsafe.Add(a, uint32(bd))))
	au = be & 255
	U = int32(*(*uint8)(unsafe.Add(a, uint32(bd+1))))
	if be <= -1 {
		goto ah
	}
	av = bc
	ad = U
	aw = au
m:
	ax = ad + 3
	if ax == 0 {
		goto ai
	}
	base.MemoryCopy(m, T+A, T+(A-(aw+ad))+-3, ax)
ai:
	ae = ax + A
	af = av
	goto ac
ah:
	if !(base.I32_extend8_s(U) < 0) {
		av = bc
		ad = U & 31
		aw = U<<2&384 + au
		goto m
	}
	du = m.G1
	dv = int32(*(*uint8)(unsafe.Add(a, uint32(du+416496+r+2))))
	av = r + 3
	ad = dv
	aw = U<<7&16256 + au
	goto m
ae:
	fI = m.G1
	fJ = m.G6
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)))
	m.Env.PyErr_SetString(m, fK, fI+67512)
	a = m.M
	aL = 1
	aM = 0
	c6 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < c6 {
		c = aM
		d = aL
		goto a
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = c7
	if c7 != 0 {
		c = aM
		d = aL
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	c = aM
	d = aL
	goto a
aj:
	dA = m.G1
	aj = T + bj
	bl = m.Env.PyBytes_FromStringAndSize(m, aj, int32(67))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[91]))) = bl
	if bl == 0 {
		goto g
	}
	dB = m.G1
	bm = m.Env.PyBytes_FromStringAndSize(m, aj+67, int32(47))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[92]))) = bm
	if bm == 0 {
		goto g
	}
	dC = m.G1
	bn = m.Env.PyBytes_FromStringAndSize(m, aj+114, int32(12))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[93]))) = bn
	if bn == 0 {
		goto g
	}
	dD = m.G1
	bo = m.Env.PyBytes_FromStringAndSize(m, aj+126, int32(7))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[94]))) = bo
	if bo == 0 {
		goto g
	}
	bp = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bp {
		goto n
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bq
	if bq != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
n:
	aB = 124
ak:
	dE = m.G1
	dF = *(*int32)(unsafe.Add(a, uint32(dE+920036+aB)))
	dG = m.Env.PyObject_Hash(m, dF)
	a = m.M
	if dG == -1 {
		goto h
	}
	br = aB + 4
	if br != 472 {
		aB = br
		goto ak
	}
	dH = m.Env.PyErr_Occurred(m)
	a = m.M
	if dH != 0 {
		goto c
	}
	dI = m.G8
	*(*int32)(unsafe.Add(a, uint32(b))) = dI
	bs = 1
	V = m.Env.PyTuple_Pack(m, bs, b)
	a = m.M
	if V == 0 {
		goto al
	}
	bt = m.G1
	bu = Fn5011(m, 0, bt+749536, V)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[95]))) = bu
	bv = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bv {
		aC = bu
		goto am
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = bw
	if bw != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
an:
	dJ = m.G1
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[95])))
	aC = dK
am:
	if aC != 0 {
		bx = aC
		goto o
	}
al:
	dL = m.Env.PyErr_Occurred(m)
	a = m.M
	if dL == 0 {
		goto ao
	}
	c = bs
	d = 1
	goto a
ag:
	dz = m.G1
	*(*int32)(unsafe.Add(a, uint32(dz+920036+ag+124))) = ai
	bj = az + bf
	bk = aA + 1
	if bk != 83 {
		ag = ag + 4
		az = bj
		aA = bk
		goto af
	}
	goto aj
g:
	aJ = 1
	aK = 0
	c4 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < c4 {
		c = aK
		d = aJ
		goto a
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = c5
	if c5 != 0 {
		c = aK
		d = aJ
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	c = aK
	d = aJ
	goto a
c:
	c3 = 1
	c = c3
	d = c3
	goto a
o:
	by = m.G1
	bz = 0
	bA = Fn5011(m, bx, by+749624, bz)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[96]))) = bA
	if bA == bz {
		goto ap
	}
	bB = m.G1
	bC = 0
	bD = Fn5011(m, bC, bB+749644, bC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[97]))) = bD
	if bD != 0 {
		goto aq
	}
ap:
	dO = m.Env.PyErr_Occurred(m)
	a = m.M
	if dO != 0 {
		goto c
	}
aq:
	dP = m.Env.PyErr_Occurred(m)
	a = m.M
	if dP != 0 {
		goto c
	}
	dQ = m.Env.PyErr_Occurred(m)
	a = m.M
	if dQ != 0 {
		goto c
	}
	dR = m.G1
	dS = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[98])))
	if dS == 0 {
		goto ar
	}
	aD = m.G1
	dT = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[84])))
	dU = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[99])))
	dV = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[100])))
	dW = m.Env.PyObject_SetAttr(m, dT, dU, dV)
	a = m.M
	if dW < 0 {
		goto c
	}
ar:
	aE = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if aE == 0 {
		goto c
	}
	dX = m.G1
	dY = m.Env.PyDict_GetItemString(m, aE, dX+32936)
	a = m.M
	if dY != 0 {
		goto as
	}
	bE = m.G1
	dZ = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[84])))
	d0 = m.Env.PyDict_SetItemString(m, aE, bE+32936, dZ)
	a = m.M
	if d0 < 0 {
		goto c
	}
as:
	n = m.G1
	aF = m.G11
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[101]))) = aF
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[102]))) = aF
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[103]))) = aF
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[104]))) = n + 920472
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[105]))) = n + 920380
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[106]))) = n + 920368
	d1 = Fn5012(m)
	a = m.M
	if d1 < 0 {
		goto c
	}
	d2 = Fn5013(m)
	a = m.M
	if d2 < 0 {
		goto c
	}
	d3 = Fn5014(m)
	a = m.M
	if d3 < 0 {
		goto c
	}
	d4 = Fn5015(m)
	a = m.M
	if d4 < 0 {
		goto c
	}
	d5 = Fn5016(m)
	a = m.M
	if d5 < 0 {
		goto c
	}
	bF = m.G1
	d6 = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[107])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = d6
	B = 1
	d7 = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[108])))
	s = Fn5017(m, d7, b+48, B)
	a = m.M
	if s != 0 {
		goto at
	}
	c = B
	d = 3
	goto a
ao:
	dM = m.G1
	dN = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[95])))
	bx = dN
	goto o
at:
	bG = 3
	d8 = m.G1
	bH = *(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[107])))
	C = Fn5018(m, s, bH)
	a = m.M
	if C != 0 {
		goto au
	}
	e = s
	f = bG
	g = 0
b:
	cX = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cX {
		goto p
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cY
	if cY != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
p:
	if g == 0 {
		c = B
		d = f
		goto a
	}
	k = f
	l = g
d:
	cZ = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cZ {
		c = B
		d = k
		goto a
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = c0
	if c0 != 0 {
		c = B
		d = k
		goto a
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	c = B
	d = k
	goto a
f:
	c1 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < c1 {
		goto q
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = c2
	if c2 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
q:
	c = 1
	d = z
	goto a
au:
	d9 = m.G1
	ea = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[85])))
	eb = m.Env.PyDict_SetItem(m, ea, bH, C)
	a = m.M
	if eb < 0 {
		e = s
		f = bG
		g = C
		goto b
	}
	bI = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bI {
		goto r
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bJ
	if bJ != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
r:
	bK = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bK {
		goto s
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bL
	if bL != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
s:
	bM = m.G1
	ec = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ec
	ed = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[110])))
	t = Fn5017(m, ed, b+48, 1)
	a = m.M
	if t == 0 {
		c = 1
		d = 5
		goto a
	}
	bN = 5
	ee = m.G1
	bO = *(*int32)(unsafe.Add(a, uint32(ee)+uint32(_consts[109])))
	D = Fn5018(m, t, bO)
	a = m.M
	if D == 0 {
		e = t
		f = bN
		g = 0
		goto b
	}
	ef = m.G1
	eg = *(*int32)(unsafe.Add(a, uint32(ef)+uint32(_consts[85])))
	eh = m.Env.PyDict_SetItem(m, eg, bO, D)
	a = m.M
	if eh < 0 {
		e = t
		f = bN
		g = D
		goto b
	}
	bP = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bP {
		goto t
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bQ
	if bQ != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
t:
	bR = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bR {
		goto u
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bS
	if bS != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
u:
	bT = m.G1
	ei = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ei
	ej = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[112])))
	u = Fn5017(m, ej, b+48, 1)
	a = m.M
	if u == 0 {
		c = 1
		d = 6
		goto a
	}
	bU = 6
	ek = m.G1
	bV = *(*int32)(unsafe.Add(a, uint32(ek)+uint32(_consts[111])))
	E = Fn5018(m, u, bV)
	a = m.M
	if E == 0 {
		e = u
		f = bU
		g = 0
		goto b
	}
	el = m.G1
	em = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[85])))
	en = m.Env.PyDict_SetItem(m, em, bV, E)
	a = m.M
	if en < 0 {
		e = u
		f = bU
		g = E
		goto b
	}
	bW = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bW {
		goto v
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bX
	if bX != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
v:
	bY = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bY {
		goto w
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bZ
	if bZ != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
w:
	b0 = m.G1
	eo = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = eo
	ep = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[114])))
	v = Fn5017(m, ep, b+48, 1)
	a = m.M
	if v == 0 {
		c = 1
		d = 7
		goto a
	}
	b1 = 7
	eq = m.G1
	b2 = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[113])))
	F = Fn5018(m, v, b2)
	a = m.M
	if F == 0 {
		e = v
		f = b1
		g = 0
		goto b
	}
	er = m.G1
	es = *(*int32)(unsafe.Add(a, uint32(er)+uint32(_consts[85])))
	et = m.Env.PyDict_SetItem(m, es, b2, F)
	a = m.M
	if et < 0 {
		e = v
		f = b1
		g = F
		goto b
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < b3 {
		goto x
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = b4
	if b4 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
x:
	b5 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < b5 {
		goto y
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = b6
	if b6 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
y:
	b7 = m.G1
	eu = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = eu
	ev = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[116])))
	w = Fn5017(m, ev, b+48, 1)
	a = m.M
	if w == 0 {
		c = 1
		d = 8
		goto a
	}
	b8 = 8
	ew = m.G1
	b9 = *(*int32)(unsafe.Add(a, uint32(ew)+uint32(_consts[115])))
	G = Fn5018(m, w, b9)
	a = m.M
	if G == 0 {
		e = w
		f = b8
		g = 0
		goto b
	}
	ex = m.G1
	ey = *(*int32)(unsafe.Add(a, uint32(ex)+uint32(_consts[85])))
	ez = m.Env.PyDict_SetItem(m, ey, b9, G)
	a = m.M
	if ez < 0 {
		e = w
		f = b8
		g = G
		goto b
	}
	ca = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ca {
		goto z
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = cb
	if cb != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
z:
	cc = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cc {
		goto A
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cd
	if cd != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
A:
	H = m.G1
	eA = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = eA
	eB = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[118])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = eB
	eC = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[119])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = eC
	eD = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = eD
	fV = *(*int64)(unsafe.Add(a, uint32(H)+uint32(_consts[121])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = fV
	eE = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[122])))
	I = Fn5017(m, eE, b+48, 6)
	a = m.M
	if I == 0 {
		c = 1
		d = 9
		goto a
	}
	W = m.G1
	eF = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = eF
	eG = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[118])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = eG
	eH = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[119])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = eH
	eI = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = eI
	fW = *(*int64)(unsafe.Add(a, uint32(W)+uint32(_consts[121])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = fW
	aG = 0
av:
	ce = *(*int32)(unsafe.Add(a, uint32(b+48+aG)))
	J = Fn5018(m, I, ce)
	a = m.M
	if J == 0 {
		goto B
	}
	eJ = m.G1
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)+uint32(_consts[85])))
	eL = m.Env.PyDict_SetItem(m, eK, ce, J)
	a = m.M
	if eL < 0 {
		goto B
	}
	cf = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < cf {
		goto C
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = cg
	if cg != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
C:
	ch = aG + 4
	if ch != 24 {
		aG = ch
		goto av
	}
	ci = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ci {
		goto D
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = cj
	if cj != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
D:
	ck = m.G1
	eM = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = eM
	eN = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[124])))
	x = Fn5017(m, eN, b+48, 1)
	a = m.M
	if x != 0 {
		goto aw
	}
	c = 1
	d = 10
	goto a
B:
	e = I
	f = 9
	g = J
	goto b
aw:
	cl = 10
	eO = m.G1
	cm = *(*int32)(unsafe.Add(a, uint32(eO)+uint32(_consts[123])))
	K = Fn5018(m, x, cm)
	a = m.M
	if K == 0 {
		e = x
		f = cl
		g = 0
		goto b
	}
	eP = m.G1
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)+uint32(_consts[85])))
	eR = m.Env.PyDict_SetItem(m, eQ, cm, K)
	a = m.M
	if eR < 0 {
		e = x
		f = cl
		g = K
		goto b
	}
	cn = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < cn {
		goto E
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = co
	if co != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
E:
	cp = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cp {
		goto F
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cq
	if cq != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
F:
	eS = m.G1
	eT = *(*int32)(unsafe.Add(a, uint32(eS)+uint32(_consts[107])))
	y = Fn5019(m, eT)
	a = m.M
	if y == 0 {
		c = 1
		d = 12
		goto a
	}
	cr = 12
	eU = m.G1
	eV = *(*int32)(unsafe.Add(a, uint32(eU)+uint32(_consts[118])))
	L = Fn5019(m, eV)
	a = m.M
	if L == 0 {
		e = y
		f = cr
		g = 0
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = y
	N = m.Env.PyTuple_FromArray(m, b+48, int32(2))
	a = m.M
	if N == 0 {
		e = y
		f = cr
		g = L
		goto b
	}
	cs = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cs {
		goto G
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = ct
	if ct != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
G:
	cu = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < cu {
		goto H
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = cv
	if cv != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
H:
	eW = m.G11
	O = Fn5020(m, eW, N)
	a = m.M
	if O == 0 {
		z = 12
		o = N
		goto f
	}
	cw = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < cw {
		goto I
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = cx
	if cx != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
I:
	cy = m.G1
	eX = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[85])))
	eY = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[125])))
	eZ = m.Env.PyDict_SetItem(m, eX, eY, O)
	a = m.M
	if !(0 <= eZ) {
		k = 12
		l = O
		goto d
	}
	cz = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < cz {
		goto J
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = cA
	if cA != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
J:
	e0 = m.G1
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)+uint32(_consts[118])))
	P = Fn5019(m, e1)
	a = m.M
	if P == 0 {
		c = 1
		d = 13
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = P
	e2 = m.G28
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = e2
	Q = m.Env.PyTuple_FromArray(m, b+48, int32(2))
	a = m.M
	if Q == 0 {
		k = 13
		l = P
		goto d
	}
	cB = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < cB {
		goto K
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = cC
	if cC != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
K:
	e3 = m.G11
	R = Fn5020(m, e3, Q)
	a = m.M
	if R == 0 {
		z = 13
		o = Q
		goto f
	}
	cD = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < cD {
		goto L
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = cE
	if cE != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
L:
	cF = m.G1
	e4 = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[85])))
	e5 = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[126])))
	e6 = m.Env.PyDict_SetItem(m, e4, e5, R)
	a = m.M
	if !(0 <= e6) {
		k = 13
		l = R
		goto d
	}
	cG = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < cG {
		goto M
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = cH
	if cH != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
M:
	i = m.Env.PyDict_New(m)
	a = m.M
	if i == 0 {
		c = 1
		d = 16
		goto a
	}
	ak = 16
	cI = m.G1
	e7 = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[127])))
	e8 = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[125])))
	e9 = m.Env.PyDict_SetItem(m, i, e7, e8)
	a = m.M
	if e9 < 0 {
		k = ak
		l = i
		goto d
	}
	cJ = m.G1
	fa = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[128])))
	fb = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[129])))
	fc = m.Env.PyDict_SetItem(m, i, fa, fb)
	a = m.M
	if fc < 0 {
		k = ak
		l = i
		goto d
	}
	cK = m.G1
	fd = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[130])))
	fe = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[131])))
	ff = m.Env.PyDict_SetItem(m, i, fd, fe)
	a = m.M
	if ff < 0 {
		k = ak
		l = i
		goto d
	}
	X = m.G1
	aH = 0
	fg = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[132])))
	fh = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[133])))
	fi = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[85])))
	fj = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[134])))
	p = Fn5021(m, X+749504, aH, fg, aH, fh, fi, fj)
	a = m.M
	if p == aH {
		k = ak
		l = i
		goto d
	}
	fk = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, p)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+76)) = i
	Y = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < Y {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = Y + 1
	if Y == 1073741823 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = Y
	if Y != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
i:
	cL = m.G1
	fl = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[85])))
	fm = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[132])))
	fn = m.Env.PyDict_SetItem(m, fl, fm, p)
	a = m.M
	if !(0 <= fn) {
		z = 16
		o = p
		goto f
	}
	cM = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cM {
		goto N
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cN
	if cN != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
N:
	j = m.Env.PyDict_New(m)
	a = m.M
	if j == 0 {
		c = 1
		d = 23
		goto a
	}
	al = 23
	cO = m.G1
	fo = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[135])))
	fp = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[117])))
	fq = m.Env.PyDict_SetItem(m, j, fo, fp)
	a = m.M
	if fq < 0 {
		z = al
		o = j
		goto f
	}
	cP = m.G1
	fr = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[136])))
	fs = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[137])))
	ft = m.Env.PyDict_SetItem(m, j, fr, fs)
	a = m.M
	if ft < 0 {
		z = al
		o = j
		goto f
	}
	cQ = m.G1
	fu = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[130])))
	fv = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[117])))
	fw = m.Env.PyDict_SetItem(m, j, fu, fv)
	a = m.M
	if fw < 0 {
		z = al
		o = j
		goto f
	}
	Z = m.G1
	aI = 0
	fx = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[138])))
	fy = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[133])))
	fz = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[85])))
	fA = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[139])))
	q = Fn5021(m, Z+749520, aI, fx, aI, fy, fz, fA)
	a = m.M
	if q == aI {
		z = al
		o = j
		goto f
	}
	fB = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, q)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+76)) = j
	aa = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aa {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = aa + 1
	if aa == 1073741823 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = aa
	if aa != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
j:
	cR = m.G1
	fC = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[85])))
	fD = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[138])))
	fE = m.Env.PyDict_SetItem(m, fC, fD, q)
	a = m.M
	if !(0 <= fE) {
		k = 23
		l = q
		goto d
	}
	cS = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cS {
		goto O
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cT
	if cT != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
O:
	S = m.Env.PyDict_New(m)
	a = m.M
	if S == 0 {
		goto c
	}
	cU = m.G1
	fF = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[85])))
	fG = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[140])))
	fH = m.Env.PyDict_SetItem(m, fF, fG, S)
	a = m.M
	if !(0 <= fH) {
		k = 1
		l = S
		goto d
	}
	cV = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cV {
		goto e
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = cW
	if cW != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	goto e
T:
	fP = m.Env.PyErr_Occurred(m)
	a = m.M
	if fP != 0 {
		goto e
	}
	fQ = m.G1
	fR = m.G3
	fS = *(*int32)(unsafe.Add(a, uint32(fR)))
	m.Env.PyErr_SetString(m, fS, fQ+32931)
	a = m.M
	goto e
V:
	dc = 0
	goto W
}
func Fn7674(m *base.Module, l0 int32) int32 {
	a := m.M
	var dO, b, dP, aZ, dQ, dR, dS, a0, a1, ac, ad, a2, a3, a4, a5, a6 int32
	var a7, ap, dT, dU, dV, dW, aq, a8, ar, a9, dX, ba, as, dY, at, dZ int32
	var bb, au, bc, bd, av, be, bf, aw, p, T, bg, bh, ax, d0, d1, D int32
	var ae, x, d2, d3, bi, bj, d4, bk, bl, ay, U, d5, d6, az, af, aA int32
	var aB, ag, ah, aC, ai, aD, aE, d7, d8, bm, bn, aj, d9, ak, bo, bp int32
	var ea, bq, br, eb, bs, bt, ec, bu, bv, bw, aF, aG, ed, ee, ef, bx int32
	var aH, eg, by, eh, bz, bA, ei, V, W, bB, bC, bD, bE, bF, ej, bG int32
	var ek, el, em, en, bH, X, bI, bJ, bK, bL, eo, ep, aI, eq, er, es int32
	var bM, bN, bO, bP, bQ, bR, bS, et, eu, ev, ew, ex, aJ, ey, ez, eA int32
	var eB, aK, eC, eD, bT, eE, eF, u, aL, eG, eH, eI, eJ, bU, eK, E int32
	var eL, y, bV, eM, bW, F, bX, eN, eO, eP, bY, bZ, b0, b1, b2, eQ int32
	var eR, z, b3, eS, b4, G, b5, eT, eU, eV, b6, b7, b8, b9, aM, eW int32
	var eX, eY, s, ca, cb, al, cc, H, cd, eZ, e0, e1, ce, cf, I, cg int32
	var e2, e3, e4, ch, ci, cj, ck, aN, e5, e6, q, aO, cl, cm, J, cn int32
	var K, co, e7, e8, e9, cp, cq, L, cr, fa, fb, fc, cs, ct, N, cu int32
	var fd, fe, ff, cv, cw, cx, cy, am, fg, fh, fi, j, an, cz, cA, cB int32
	var w, cC, O, cD, fj, fk, fl, cE, cF, P, cG, fm, fn, fo, cH, cI int32
	var Q, cJ, fp, fq, fr, cK, cL, R, cM, fs, ft, fu, cN, cO, cP, cQ int32
	var aP, fv, fw, fx, fy, cR, fz, fA, f, A, k, cS, cT, fB, fC, fD int32
	var cU, cV, fE, fF, fG, cW, cX, fH, fI, fJ, cY, cZ, fK, fL, fM, aQ int32
	var Y, fN, fO, fP, fQ, t, fR, fS, aR, c0, Z, fT, fU, fV, c1, fW int32
	var fX, c2, c3, c4, c5, B, l, c6, c7, fY, fZ, f0, c8, c9, f1, f2 int32
	var f3, da, db, f4, f5, f6, aS, dc, f7, f8, f9, aa, ga, gb, gc, gd int32
	var v, ge, ab, gf, gg, gh, dd, gi, gj, de, df, dg, dh, di, dj, gk int32
	var gl, C, gm, dk, dl, gn, gp, gq, dm, dn, do, dp, S, dq, dr, gr int32
	var gs, gt, ds, dt, n, o, du, dv, dw, c, g, d, e, dx, dy, dz int32
	var dA, dB, dC, r, aT, aU, dD, dE, gu, gv, gw, aV, aW, dF, dG, dH int32
	var dI, h, i, gx, dJ, gy, gz, aX, dK, ao, gA, dL, dM, gB, gC, gD int32
	var gE, gF, gG, dN, aY int32
	var gH, gI int64
	_, _, _, _ = dX, fR, ge, gm
	dO = m.G0
	b = dO - 256
	m.G0 = b
	dP = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(dP)+uint32(_consts[141])))
	if aZ == 0 {
		goto P
	}
	if aZ != l0 {
		goto Q
	}
	aY = 0
k:
	m.G0 = b + 256
	return aY
P:
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < a0 {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = a0 + 1
R:
	a1 = m.G1
	*(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[141]))) = l0
	ac = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[142]))) = ac
	ad = 0
	if ac == ad {
		r = ad
		goto e
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < a2 {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = a2 + 1
S:
	a3 = m.G1
	a4 = m.Env.PyImport_AddModuleRef(m, a3+15978)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[143]))) = a4
	if a4 == 0 {
		r = ad
		goto e
	}
	a5 = m.G1
	a6 = m.Env.PyImport_AddModuleRef(m, a5+57963)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[144]))) = a6
	if a6 == 0 {
		r = ad
		goto e
	}
	a7 = 0
	ap = m.G1
	dT = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[141])))
	dU = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[143])))
	dV = m.Env.PyObject_SetAttrString(m, dT, ap+84169, dU)
	a = m.M
	if dV < a7 {
		r = a7
		goto e
	}
	dW = m.G7
	aq = *(*int32)(unsafe.Add(a, uint32(dW)))
	if aq&-65536 == 51314688 {
		goto T
	}
	a8 = 16
	*(*int32)(unsafe.Add(a, uint32(b+32))) = int32(uint32(aq) >> 24)
	*(*int32)(unsafe.Add(a, uint32(b+36))) = int32(uint32(aq)>>(uint(a8)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 64424509443
	ar = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ar + 5190
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ar + 46433
	a9 = b + 48
	dX = m.Env.PyOS_snprintf(m, a9, int32(200), ar+68343, b+a8)
	a = m.M
	ba = 1
	as = 0
	dY = m.Env.PyErr_WarnEx(m, as, a9, ba)
	a = m.M
	if dY < as {
		h = ba
		i = as
		goto b
	}
T:
	at = 0
	dZ = m.G1
	bb = m.Env.PyTuple_New(m, at)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dZ)+uint32(_consts[145]))) = bb
	if bb == at {
		r = at
		goto e
	}
	au = 0
	bc = m.G1
	bd = m.Env.PyBytes_FromStringAndSize(m, bc+104833, au)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[146]))) = bd
	if bd == au {
		r = au
		goto e
	}
	av = 0
	be = m.G1
	bf = m.Env.PyUnicode_FromStringAndSize(m, be+104833, av)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[147]))) = bf
	if bf == av {
		r = av
		goto e
	}
	aw = 0
	p = m.Env.PyBytes_FromStringAndSize(m, aw, int32(1093))
	a = m.M
	if p == aw {
		h = 1
		i = aw
		goto b
	}
	T = p + 16
	bg = 0
	bh = bg
	ax = bg
U:
	d0 = m.G1
	d1 = int32(*(*uint8)(unsafe.Add(a, uint32(d0+460000+ax))))
	D = bh
	ae = d1 | 65280
	x = ax + 1
V:
	if ae&1 == 0 {
		goto W
	}
	d2 = m.G1
	d3 = int32(*(*uint8)(unsafe.Add(a, uint32(d2+460000+x))))
	*(*uint8)(unsafe.Add(a, uint32(T+D))) = uint8(d3)
	bi = 1
	ag = D + bi
	ah = x + bi
X:
	if 1093 <= uint32(ag) {
		goto Y
	}
	if ae&512 == 0 {
		bh = ag
		ax = ah
		goto U
	}
	D = ag
	ae = int32(uint32(ae) >> 1)
	x = ah
	goto V
Q:
	dQ = m.G1
	dR = m.G6
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	m.Env.PyErr_SetString(m, dS, dQ+98690)
	a = m.M
	aY = -1
	goto k
f:
	gF = m.G1
	gG = *(*int32)(unsafe.Add(a, uint32(gF)+uint32(_consts[141])))
	if gG != 0 {
		goto Z
	}
	dN = -1
aa:
	aY = dN
	goto k
b:
	gx = m.G1
	dJ = *(*int32)(unsafe.Add(a, uint32(gx)+uint32(_consts[141])))
	if dJ == 0 {
		goto ab
	}
	gy = m.G1
	gz = *(*int32)(unsafe.Add(a, uint32(gy)+uint32(_consts[142])))
	if i^1|base.B2i32(gz == 0) != 0 {
		ao = dJ
		goto ac
	}
	aX = m.G1
	Fn7685(m, aX+5185, h, aX+800)
	a = m.M
	dK = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[141])))
	if dK == 0 {
		goto f
	}
	ao = dK
ac:
	gA = m.G1
	*(*int32)(unsafe.Add(a, uint32(gA)+uint32(_consts[141]))) = 0
	dL = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < dL {
		goto f
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = dM
	if dM != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
	goto f
l:
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	h = dH
	i = dI
	goto b
ad:
	gu = m.G1
	gv = m.G6
	gw = *(*int32)(unsafe.Add(a, uint32(gv)))
	m.Env.PyErr_SetString(m, gw, gu+67512)
	a = m.M
	aV = 1
	aW = 0
	dF = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < dF {
		h = aV
		i = aW
		goto b
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = dG
	if dG != 0 {
		h = aV
		i = aW
		goto b
	}
	dH = aV
	dI = aW
	goto l
m:
	aT = 1
	aU = 0
	dD = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < dD {
		h = aT
		i = aU
		goto b
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = dE
	if dE == 0 {
		dH = aT
		dI = aU
		goto l
	}
	h = aT
	i = aU
	goto b
e:
	h = 1
	i = r
	goto b
Y:
	if ah != 866 {
		goto ad
	}
	aC = 0
	ai = aC
	aD = aC
	aE = aC
ae:
	d7 = m.G1
	d8 = int32(*(*uint8)(unsafe.Add(a, uint32(d7+459632+ai))))
	bm = d8 & 63
	bn = 0
	aj = m.Env.PyUnicode_DecodeUTF8(m, T+aD, bm, bn)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aj
	if aj == bn {
		ak = aj
		goto n
	}
	if uint32(aE) < 13 {
		ak = aj
		goto n
	}
	m.Env.PyUnicode_InternInPlace(m, b+48)
	a = m.M
	d9 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	ak = d9
n:
	if ak != 0 {
		goto af
	}
	bo = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bo {
		goto o
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bp
	if bp != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
o:
	h = 1
	i = 0
	goto b
W:
	bj = x + 2
	d4 = m.G1
	bk = d4 + 460000 + x
	bl = int32(*(*int8)(unsafe.Add(a, uint32(bk))))
	ay = bl & 255
	U = int32(*(*uint8)(unsafe.Add(a, uint32(bk+1))))
	if bl <= -1 {
		goto ag
	}
	az = bj
	af = U
	aA = ay
p:
	aB = af + 3
	if aB == 0 {
		goto ah
	}
	base.MemoryCopy(m, T+D, T+(D-(aA+af))+-3, aB)
ah:
	ag = aB + D
	ah = az
	goto X
ag:
	if !(base.I32_extend8_s(U) < 0) {
		az = bj
		af = U & 31
		aA = U<<2&384 + ay
		goto p
	}
	d5 = m.G1
	d6 = int32(*(*uint8)(unsafe.Add(a, uint32(d5+460000+x+2))))
	az = x + 3
	af = d6
	aA = U<<7&16256 + ay
	goto p
ai:
	eb = m.G1
	bs = T + bq
	bt = m.Env.PyBytes_FromStringAndSize(m, bs, int32(134))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[148]))) = bt
	if bt == 0 {
		goto m
	}
	ec = m.G1
	bu = m.Env.PyBytes_FromStringAndSize(m, bs+134, int32(12))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[149]))) = bu
	if bu == 0 {
		goto m
	}
	bv = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bv {
		goto q
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bw
	if bw != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
q:
	aF = 124
aj:
	aG = 0
	ed = m.G1
	ee = *(*int32)(unsafe.Add(a, uint32(ed+938660+aF)))
	ef = m.Env.PyObject_Hash(m, ee)
	a = m.M
	if ef == -1 {
		r = aG
		goto e
	}
	bx = aF + 4
	if bx != 488 {
		aF = bx
		goto aj
	}
	aH = 1
	eg = m.G1
	by = m.Env.PyLong_FromLong(m, aH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eg)+uint32(_consts[150]))) = by
	if by == 0 {
		h = aH
		i = aG
		goto b
	}
	eh = m.G1
	bz = m.Env.PyLong_FromLong(m, int32(400))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[151]))) = bz
	if bz == 0 {
		h = aH
		i = aG
		goto b
	}
	bA = m.Env.PyEval_GetBuiltins(m)
	a = m.M
	if bA == 0 {
		goto g
	}
	ei = m.G1
	V = m.Env.PyUnicode_FromStringAndSize(m, ei+94257, int32(9))
	a = m.M
	if V == 0 {
		goto g
	}
	W = m.Env.PyObject_GetItem(m, bA, V)
	a = m.M
	bB = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bB {
		goto r
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = bC
	if bC != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
r:
	if W == 0 {
		goto g
	}
	bD = m.Env.PyObject_IsTrue(m, W)
	a = m.M
	bE = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < bE {
		goto s
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = bF
	if bF != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
s:
	if bD == -1 {
		goto g
	}
	ej = m.G1
	*(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[152]))) = bD
ak:
	em = m.Env.PyErr_Occurred(m)
	a = m.M
	if em != 0 {
		goto d
	}
	en = m.G8
	*(*int32)(unsafe.Add(a, uint32(b))) = en
	bH = 1
	X = m.Env.PyTuple_Pack(m, bH, b)
	a = m.M
	if X == 0 {
		goto al
	}
	bI = m.G1
	bJ = Fn7675(m, 0, bI+792528, X)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[153]))) = bJ
	bK = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bK {
		aI = bJ
		goto am
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = bL
	if bL != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
an:
	eo = m.G1
	ep = *(*int32)(unsafe.Add(a, uint32(eo)+uint32(_consts[153])))
	aI = ep
am:
	if aI != 0 {
		bM = aI
		goto ao
	}
al:
	eq = m.Env.PyErr_Occurred(m)
	a = m.M
	if eq != 0 {
		r = bH
		goto e
	}
	er = m.G1
	es = *(*int32)(unsafe.Add(a, uint32(er)+uint32(_consts[153])))
	bM = es
ao:
	bN = m.G1
	bO = 0
	bP = Fn7675(m, bM, bN+792616, bO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[154]))) = bP
	if bP == bO {
		goto ap
	}
	bQ = m.G1
	bR = 0
	bS = Fn7675(m, bR, bQ+792636, bR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[155]))) = bS
	if bS != 0 {
		goto aq
	}
ap:
	et = m.Env.PyErr_Occurred(m)
	a = m.M
	if et != 0 {
		goto d
	}
aq:
	eu = m.Env.PyErr_Occurred(m)
	a = m.M
	if eu != 0 {
		goto d
	}
	ev = m.Env.PyErr_Occurred(m)
	a = m.M
	if ev != 0 {
		goto d
	}
	ew = m.G1
	ex = *(*int32)(unsafe.Add(a, uint32(ew)+uint32(_consts[156])))
	if ex == 0 {
		goto ar
	}
	aJ = m.G1
	ey = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[141])))
	ez = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[157])))
	eA = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[158])))
	eB = m.Env.PyObject_SetAttr(m, ey, ez, eA)
	a = m.M
	if eB < 0 {
		goto d
	}
ar:
	aK = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if aK == 0 {
		goto d
	}
	eC = m.G1
	eD = m.Env.PyDict_GetItemString(m, aK, eC+5190)
	a = m.M
	if eD != 0 {
		goto as
	}
	bT = m.G1
	eE = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[141])))
	eF = m.Env.PyDict_SetItemString(m, aK, bT+5190, eE)
	a = m.M
	if eF < 0 {
		goto d
	}
as:
	u = m.G1
	aL = m.G11
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[159]))) = aL
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[160]))) = aL
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[161]))) = aL
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[162]))) = u + 939128
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[163]))) = u + 939044
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[164]))) = u + 939016
	eG = Fn7676(m)
	a = m.M
	if eG < 0 {
		goto d
	}
	eH = Fn7677(m)
	a = m.M
	if eH < 0 {
		goto d
	}
	eI = Fn7678(m)
	a = m.M
	if eI < 0 {
		goto d
	}
	eJ = Fn7679(m)
	a = m.M
	if eJ < 0 {
		goto d
	}
	bU = m.G1
	eK = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[165])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = eK
	E = 1
	eL = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[166])))
	y = Fn7680(m, eL, b+48, E)
	a = m.M
	if y != 0 {
		goto at
	}
	h = 3
	i = E
	goto b
af:
	ea = m.G1
	*(*int32)(unsafe.Add(a, uint32(ea+938660+ai+124))) = ak
	bq = aD + bm
	br = aE + 1
	if br != 89 {
		ai = ai + 4
		aD = bq
		aE = br
		goto ae
	}
	goto ai
g:
	bG = 1
	ek = m.G1
	*(*int32)(unsafe.Add(a, uint32(ek)+uint32(_consts[152]))) = bG
	el = m.Env.PyErr_Occurred(m)
	a = m.M
	if el != 0 {
		r = bG
		goto e
	}
	goto ak
d:
	r = 1
	goto e
at:
	bV = 3
	eM = m.G1
	bW = *(*int32)(unsafe.Add(a, uint32(eM)+uint32(_consts[165])))
	F = Fn7681(m, y, bW)
	a = m.M
	if F == 0 {
		n = bV
		o = y
		goto c
	}
	bX = 0
	eN = m.G1
	eO = *(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[142])))
	eP = m.Env.PyDict_SetItem(m, eO, bW, F)
	a = m.M
	if eP < bX {
		c = bV
		g = y
		d = bX
		e = F
		goto a
	}
	bY = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bY {
		goto t
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bZ
	if bZ != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
t:
	b0 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < b0 {
		goto u
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = b1
	if b1 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
u:
	b2 = m.G1
	eQ = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[167])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = eQ
	eR = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[168])))
	z = Fn7680(m, eR, b+48, 1)
	a = m.M
	if z != 0 {
		goto au
	}
	h = 5
	i = 1
	goto b
a:
	dx = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dx {
		goto v
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dy
	if dy != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
v:
	if e == 0 {
		goto h
	}
	dz = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dz {
		goto h
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = dA
	if dA != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
h:
	if d == 0 {
		h = c
		i = E
		goto b
	}
	dB = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dB {
		h = c
		i = E
		goto b
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dC
	if dC != 0 {
		h = c
		i = E
		goto b
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	h = c
	i = E
	goto b
w:
	c = du
	g = dv
	d = dw
	e = 0
	goto a
c:
	du = n
	dv = o
	dw = 0
	goto w
au:
	b3 = 5
	eS = m.G1
	b4 = *(*int32)(unsafe.Add(a, uint32(eS)+uint32(_consts[167])))
	G = Fn7681(m, z, b4)
	a = m.M
	if G == 0 {
		n = b3
		o = z
		goto c
	}
	b5 = 0
	eT = m.G1
	eU = *(*int32)(unsafe.Add(a, uint32(eT)+uint32(_consts[142])))
	eV = m.Env.PyDict_SetItem(m, eU, b4, G)
	a = m.M
	if eV < b5 {
		c = b3
		g = z
		d = b5
		e = G
		goto a
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < b6 {
		goto x
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = b7
	if b7 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
x:
	b8 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < b8 {
		goto y
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = b9
	if b9 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
y:
	aM = m.G1
	eW = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[169])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = eW
	eX = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[170])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = eX
	eY = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[171])))
	s = Fn7680(m, eY, b+48, 2)
	a = m.M
	if s == 0 {
		h = 6
		i = 1
		goto b
	}
	ca = m.G1
	cb = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[170])))
	al = 6
	cc = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[169])))
	H = Fn7681(m, s, cc)
	a = m.M
	if H == 0 {
		n = al
		o = s
		goto c
	}
	cd = 0
	eZ = m.G1
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)+uint32(_consts[142])))
	e1 = m.Env.PyDict_SetItem(m, e0, cc, H)
	a = m.M
	if e1 < cd {
		c = al
		g = s
		d = cd
		e = H
		goto a
	}
	ce = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ce {
		goto z
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = cf
	if cf != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
z:
	I = Fn7681(m, s, cb)
	a = m.M
	if I == 0 {
		n = al
		o = s
		goto c
	}
	cg = 0
	e2 = m.G1
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)+uint32(_consts[142])))
	e4 = m.Env.PyDict_SetItem(m, e3, cb, I)
	a = m.M
	if e4 < cg {
		c = al
		g = s
		d = cg
		e = I
		goto a
	}
	ch = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ch {
		goto A
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = ci
	if ci != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
A:
	cj = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cj {
		goto B
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ck
	if ck != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
B:
	aN = m.G1
	e5 = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[172])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = e5
	gH = *(*int64)(unsafe.Add(a, uint32(aN)+uint32(_consts[173])))
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = gH
	e6 = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[174])))
	q = Fn7680(m, e6, b+48, 3)
	a = m.M
	if q == 0 {
		h = 7
		i = 1
		goto b
	}
	aO = m.G1
	cl = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[175])))
	cm = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[173])))
	J = 7
	cn = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[172])))
	K = Fn7681(m, q, cn)
	a = m.M
	if K == 0 {
		n = J
		o = q
		goto c
	}
	co = 0
	e7 = m.G1
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)+uint32(_consts[142])))
	e9 = m.Env.PyDict_SetItem(m, e8, cn, K)
	a = m.M
	if e9 < co {
		c = J
		g = q
		d = co
		e = K
		goto a
	}
	cp = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < cp {
		goto C
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = cq
	if cq != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
C:
	L = Fn7681(m, q, cm)
	a = m.M
	if L == 0 {
		n = J
		o = q
		goto c
	}
	cr = 0
	fa = m.G1
	fb = *(*int32)(unsafe.Add(a, uint32(fa)+uint32(_consts[142])))
	fc = m.Env.PyDict_SetItem(m, fb, cm, L)
	a = m.M
	if fc < cr {
		c = J
		g = q
		d = cr
		e = L
		goto a
	}
	cs = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < cs {
		goto D
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = ct
	if ct != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
D:
	N = Fn7681(m, q, cl)
	a = m.M
	if N == 0 {
		n = J
		o = q
		goto c
	}
	cu = 0
	fd = m.G1
	fe = *(*int32)(unsafe.Add(a, uint32(fd)+uint32(_consts[142])))
	ff = m.Env.PyDict_SetItem(m, fe, cl, N)
	a = m.M
	if ff < cu {
		c = J
		g = q
		d = cu
		e = N
		goto a
	}
	cv = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < cv {
		goto E
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = cw
	if cw != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
E:
	cx = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cx {
		goto F
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cy
	if cy != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
F:
	am = m.G1
	fg = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[176])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = fg
	fh = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[177])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = fh
	gI = *(*int64)(unsafe.Add(a, uint32(am)+uint32(_consts[178])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = gI
	fi = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[179])))
	j = Fn7680(m, fi, b+48, 4)
	a = m.M
	if j == 0 {
		h = 8
		i = 1
		goto b
	}
	an = m.G1
	cz = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[180])))
	cA = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[178])))
	cB = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[177])))
	w = 8
	cC = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[176])))
	O = Fn7681(m, j, cC)
	a = m.M
	if O == 0 {
		n = w
		o = j
		goto c
	}
	cD = 0
	fj = m.G1
	fk = *(*int32)(unsafe.Add(a, uint32(fj)+uint32(_consts[142])))
	fl = m.Env.PyDict_SetItem(m, fk, cC, O)
	a = m.M
	if fl < cD {
		c = w
		g = j
		d = cD
		e = O
		goto a
	}
	cE = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < cE {
		goto G
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = cF
	if cF != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
G:
	P = Fn7681(m, j, cB)
	a = m.M
	if P == 0 {
		n = w
		o = j
		goto c
	}
	cG = 0
	fm = m.G1
	fn = *(*int32)(unsafe.Add(a, uint32(fm)+uint32(_consts[142])))
	fo = m.Env.PyDict_SetItem(m, fn, cB, P)
	a = m.M
	if fo < cG {
		c = w
		g = j
		d = cG
		e = P
		goto a
	}
	cH = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < cH {
		goto H
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = cI
	if cI != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
H:
	Q = Fn7681(m, j, cA)
	a = m.M
	if Q == 0 {
		n = w
		o = j
		goto c
	}
	cJ = 0
	fp = m.G1
	fq = *(*int32)(unsafe.Add(a, uint32(fp)+uint32(_consts[142])))
	fr = m.Env.PyDict_SetItem(m, fq, cA, Q)
	a = m.M
	if fr < cJ {
		c = w
		g = j
		d = cJ
		e = Q
		goto a
	}
	cK = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < cK {
		goto I
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = cL
	if cL != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
I:
	R = Fn7681(m, j, cz)
	a = m.M
	if R == 0 {
		n = w
		o = j
		goto c
	}
	cM = 0
	fs = m.G1
	ft = *(*int32)(unsafe.Add(a, uint32(fs)+uint32(_consts[142])))
	fu = m.Env.PyDict_SetItem(m, ft, cz, R)
	a = m.M
	if fu < cM {
		c = w
		g = j
		d = cM
		e = R
		goto a
	}
	cN = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < cN {
		goto J
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = cO
	if cO != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
J:
	cP = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cP {
		goto K
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cQ
	if cQ != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
K:
	aP = m.G1
	fv = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[142])))
	fw = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[181])))
	fx = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[182])))
	fy = m.Env.PyDict_SetItem(m, fv, fw, fx)
	a = m.M
	if !(0 <= fy) {
		h = 10
		i = 1
		goto b
	}
	cR = m.G1
	fz = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[183])))
	fA = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[184])))
	f = Fn7682(m, fz, fA)
	a = m.M
	if f == 0 {
		h = 13
		i = 1
		goto b
	}
	A = 14
	k = m.Env.PyDict_New(m)
	a = m.M
	if k == 0 {
		n = A
		o = f
		goto c
	}
	cS = 0
	cT = m.G1
	fB = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[185])))
	fC = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[176])))
	fD = m.Env.PyDict_SetItem(m, k, fB, fC)
	a = m.M
	if fD < cS {
		c = A
		g = f
		d = cS
		e = k
		goto a
	}
	cU = 0
	cV = m.G1
	fE = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[186])))
	fF = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[187])))
	fG = m.Env.PyDict_SetItem(m, k, fE, fF)
	a = m.M
	if fG < cU {
		c = A
		g = f
		d = cU
		e = k
		goto a
	}
	cW = 0
	cX = m.G1
	fH = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[188])))
	fI = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[189])))
	fJ = m.Env.PyDict_SetItem(m, k, fH, fI)
	a = m.M
	if fJ < cW {
		c = A
		g = f
		d = cW
		e = k
		goto a
	}
	cY = 0
	cZ = m.G1
	fK = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[190])))
	fL = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[191])))
	fM = m.Env.PyDict_SetItem(m, k, fK, fL)
	a = m.M
	if fM < cY {
		c = A
		g = f
		d = cY
		e = k
		goto a
	}
	aQ = 0
	Y = m.G1
	fN = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[192])))
	fO = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[184])))
	fP = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[142])))
	fQ = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[193])))
	t = Fn7683(m, Y+792496, aQ, fN, fO, fP, fQ)
	a = m.M
	if t == aQ {
		c = A
		g = f
		d = aQ
		e = k
		goto a
	}
	fR = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, t)
	a = m.M
	fS = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(fS)+uint32(_consts[194])))
	*(*int32)(unsafe.Add(a, uint32(t)+64)) = aR
	c0 = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < c0 {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = c0 + 1
av:
	*(*int32)(unsafe.Add(a, uint32(t)+76)) = k
	Z = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < Z {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = Z + 1
	if Z == 1073741823 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = Z
	if Z != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
i:
	fT = *(*int32)(unsafe.Add(a, uint32(f)+4))
	fU = m.G11
	fV = m.G1
	c1 = *(*int32)(unsafe.Add(a, uint32(fV)+uint32(_consts[195])))
	if fT != fU {
		goto aw
	}
	fW = m.Env.PyDict_SetItem(m, f, c1, t)
	a = m.M
	c2 = fW
ax:
	c3 = 0
	if c3 <= c2 {
		goto ay
	}
	c = A
	g = f
	d = t
	e = c3
	goto a
aw:
	fX = m.Env.PyObject_SetItem(m, f, c1, t)
	a = m.M
	c2 = fX
	goto ax
ay:
	c4 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < c4 {
		goto L
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = c5
	if c5 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
L:
	B = 32
	l = m.Env.PyDict_New(m)
	a = m.M
	if l == 0 {
		n = B
		o = f
		goto c
	}
	c6 = 0
	c7 = m.G1
	fY = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[196])))
	fZ = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[178])))
	f0 = m.Env.PyDict_SetItem(m, l, fY, fZ)
	a = m.M
	if f0 < c6 {
		c = B
		g = f
		d = l
		e = c6
		goto a
	}
	c8 = 0
	c9 = m.G1
	f1 = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[197])))
	f2 = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[177])))
	f3 = m.Env.PyDict_SetItem(m, l, f1, f2)
	a = m.M
	if f3 < c8 {
		c = B
		g = f
		d = l
		e = c8
		goto a
	}
	da = 0
	db = m.G1
	f4 = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[198])))
	f5 = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[180])))
	f6 = m.Env.PyDict_SetItem(m, l, f4, f5)
	a = m.M
	if f6 < da {
		c = B
		g = f
		d = l
		e = da
		goto a
	}
	aS = 0
	dc = m.G1
	f7 = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[190])))
	f8 = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[191])))
	f9 = m.Env.PyDict_SetItem(m, l, f7, f8)
	a = m.M
	if f9 < aS {
		c = B
		g = f
		d = l
		e = aS
		goto a
	}
	aa = m.G1
	ga = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[199])))
	gb = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[184])))
	gc = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[142])))
	gd = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[200])))
	v = Fn7683(m, aa+792512, 8, ga, gb, gc, gd)
	a = m.M
	if v == 0 {
		c = B
		g = f
		d = l
		e = aS
		goto a
	}
	ge = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, v)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v)+76)) = l
	ab = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ab {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = ab + 1
	if ab == 1073741823 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = ab
	if ab != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
j:
	gf = *(*int32)(unsafe.Add(a, uint32(f)+4))
	gg = m.G11
	gh = m.G1
	dd = *(*int32)(unsafe.Add(a, uint32(gh)+uint32(_consts[201])))
	if gf != gg {
		goto az
	}
	gi = m.Env.PyDict_SetItem(m, f, dd, v)
	a = m.M
	de = gi
aA:
	df = 0
	if df <= de {
		goto aB
	}
	c = B
	g = f
	d = df
	e = v
	goto a
az:
	gj = m.Env.PyObject_SetItem(m, f, dd, v)
	a = m.M
	de = gj
	goto aA
aB:
	dg = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < dg {
		goto M
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = dh
	if dh != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
M:
	di = 13
	dj = m.G1
	gk = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[183])))
	gl = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[145])))
	C = Fn7684(m, gk, gl, f)
	a = m.M
	if C == 0 {
		n = di
		o = f
		goto c
	}
	gm = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, C)
	a = m.M
	dk = 0
	dl = m.G1
	gn = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[142])))
	gp = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[183])))
	gq = m.Env.PyDict_SetItem(m, gn, gp, C)
	a = m.M
	if gq < dk {
		c = di
		g = f
		d = dk
		e = C
		goto a
	}
	dm = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < dm {
		goto N
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = dn
	if dn != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
N:
	do = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < do {
		goto O
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = dp
	if dp != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
O:
	S = m.Env.PyDict_New(m)
	a = m.M
	if S == 0 {
		goto d
	}
	dq = 0
	dr = m.G1
	gr = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[142])))
	gs = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[202])))
	gt = m.Env.PyDict_SetItem(m, gr, gs, S)
	a = m.M
	if !(dq <= gt) {
		du = 1
		dv = S
		dw = dq
		goto w
	}
	ds = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ds {
		goto f
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = dt
	if dt != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	goto f
ab:
	gB = m.Env.PyErr_Occurred(m)
	a = m.M
	if gB != 0 {
		goto f
	}
	gC = m.G1
	gD = m.G3
	gE = *(*int32)(unsafe.Add(a, uint32(gD)))
	m.Env.PyErr_SetString(m, gE, gC+5185)
	a = m.M
	goto f
Z:
	dN = 0
	goto aa
}
func Fn8049(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ag, d5, b, c, d6, d7, bp, d8, d9, ea, eb, ec, ed, ee, bq, a0 int32
	var br, ef, a1, eg, ah, bs, bt, eh, ei, ej, a2, a3, a4, bu, bv, E int32
	var F, G, H, ai, bw, aj, ek, bx, el, em, en, eo, ep, by, eq, er int32
	var bz, es, a5, a6, a7, bA, bB, bC, y, S, bD, bE, et, eu, ak, bF int32
	var bG, az, ev, ew, aA, aB, bH, bI, bJ, bK, bL, al, T, bM, bN, I int32
	var bO, bP, bQ, bR, bS, bT, bU, ex, bV, bW, J, ey, bX, bY, bZ, z int32
	var ez, b0, b1, K, b2, b3, b4, aC, eA, L, b5, eB, aD, a8, b6, b7 int32
	var b8, b9, am, U, ca, cb, a9, V, cc, cd, ce, cf, cg, ch, ci, cj int32
	var eC, eD, aE, ck, cl, v, an, ao, cm, cn, eE, ba, N, eF, co, bb int32
	var cp, bc, cq, eG, aF, aG, aH, eH, bd, eI, cr, cs, ct, eJ, ap, eK int32
	var eL, eM, eN, eO, eP, eQ, O, be, cu, cv, eR, eS, cw, l, n, o int32
	var cx, p, t, bf, eT, bg, eU, eV, eW, eX, cy, cz, cA, cB, eY, eZ int32
	var cC, W, cD, cE, cF, e0, e1, e2, e3, e4, bh, cG, cH, bi, cI, cJ int32
	var e5, e6, aI, cK, cL, e7, aq, e8, e9, fa, fb, ar, cM, as, fc, cN int32
	var fd, fe, ff, fg, fh, fi, cO, cP, aJ, at, cQ, aK, cR, fj, fk, fl int32
	var X, Y, Z, aa, q, h, i, k, j, cS, fm, fn, cT, fo, fp, fq int32
	var au, av, cU, cV, cW, cX, cY, cZ, c0, fr, c1, fs, ft, c2, fu, u int32
	var A, aw, ab, B, fv, fw, fx, fy, fz, bj, c3, c4, fA, fB, fC, fD int32
	var bk, w, ac, x, c5, aL, c6, c7, c8, c9, aM, da, db, aN, dc, dd int32
	var de, aO, df, dg, dh, aP, di, dj, dk, aQ, dl, dm, dn, do, dp, dq int32
	var dr, ds, dt, du, aR, dv, dw, dx, r, fE, dy, fF, dz, fG, fH, fI int32
	var dA, fJ, fK, fL, fM, P, dB, dC, dD, dE, dF, dG, dH, fN, aS, dI int32
	var dJ, bl, bm, dK, fO, fP, fQ, Q, dL, fR, dM, bn, fS, dN, fT, fU int32
	var dO, dP, dQ, C, aT, s, fV, dR, bo, fW, dS, fX, fY, aU, aV, dT int32
	var dU, e, f, d, g, aW, dV, dW, ad, ax, D, ay, aX, dX, dY, aY int32
	var dZ, d0, fZ, d1, R, ae, af, f0, d2, d3 int32
	var d4, aZ int64
	_, _ = eO, e4
	ag = 0
	d5 = m.G0
	b = d5 - 48
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ag
	d6 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch d6 {
	case 0:
		goto ag
	case 1:
		goto ah
	case 2:
		goto ai
	case 3:
		goto aj
	case 4:
		goto ak
	default:
		d2 = b
		d3 = ag
	}
al:
	m.G0 = d2 + 48
	return d3
f:
	f0 = *(*int32)(unsafe.Add(a, uint32(af)+44))
	d2 = af
	d3 = f0
	goto al
c:
	*(*int32)(unsafe.Add(a, uint32(R)+56)) = -1
	Fn7844(m, R)
	a = m.M
	af = ae
	goto f
g:
	aX = *(*int32)(unsafe.Add(a, uint32(D)+36))
	if aX == 0 {
		goto l
	}
	dX = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < dX {
		goto l
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = dY
	if dY != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
l:
	aY = *(*int32)(unsafe.Add(a, uint32(D)+32))
	if aY == 0 {
		goto m
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < dZ {
		goto m
	}
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = d0
	if d0 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
m:
	fZ = *(*int32)(unsafe.Add(a, uint32(ax)+88))
	if fZ == 0 {
		R = ad
		ae = D
		goto c
	}
	Fn8037(m, 0)
	a = m.M
	d1 = m.G1
	Fn7816(m, d1+3381, ay, d1+1028)
	a = m.M
	R = ad
	ae = D
	goto c
a:
	aW = *(*int32)(unsafe.Add(a, uint32(d)+40))
	if aW == 0 {
		ad = e
		ax = f
		D = d
		ay = g
		goto g
	}
	dV = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < dV {
		ad = e
		ax = f
		D = d
		ay = g
		goto g
	}
	dW = dV + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = dW
	if dW != 0 {
		ad = e
		ax = f
		D = d
		ay = g
		goto g
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
	ad = e
	ax = f
	D = d
	ay = g
	goto g
k:
	fV = m.G1
	dR = *(*int32)(unsafe.Add(a, uint32(fV)+uint32(_consts[203])))
	bo = *(*int32)(unsafe.Add(a, uint32(c)+16))
	fW = *(*int32)(unsafe.Add(a, uint32(bo)+4))
	dS = *(*int32)(unsafe.Add(a, uint32(fW)+72))
	if dS == 0 {
		goto am
	}
	fX = m.T0[dS].(func(*base.Module, int32, int32) int32)(m, bo, dR)
	a = m.M
	aU = fX
an:
	*(*int32)(unsafe.Add(a, uint32(s)+32)) = aU
	if aU != 0 {
		goto ao
	}
	e = C
	f = aT
	d = s
	g = 264
	goto a
h:
	fO = m.G1
	fP = *(*int32)(unsafe.Add(a, uint32(fO)+uint32(_consts[204])))
	fQ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Q = m.Env.PyBytes_Join(m, fP, fQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = Q
	dL = 263
	if Q == 0 {
		e = l0
		f = l1
		d = b
		g = dL
		goto a
	}
	fR = m.G1
	dM = *(*int32)(unsafe.Add(a, uint32(fR)+uint32(_consts[203])))
	bn = *(*int32)(unsafe.Add(a, uint32(c)+16))
	fS = *(*int32)(unsafe.Add(a, uint32(bn)+4))
	dN = *(*int32)(unsafe.Add(a, uint32(fS)+76))
	if dN == 0 {
		goto ap
	}
	fT = m.T0[dN].(func(*base.Module, int32, int32, int32) int32)(m, bn, dM, Q)
	a = m.M
	dO = fT
aq:
	if dO < 0 {
		e = l0
		f = l1
		d = b
		g = dL
		goto a
	}
	dP = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < dP {
		C = l0
		aT = l1
		s = b
		goto k
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = dQ
	if dQ != 0 {
		C = l0
		aT = l1
		s = b
		goto k
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	C = l0
	aT = l1
	s = b
	goto k
B:
	if 1073741823 < bm {
		goto h
	}
	dK = bm + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = dK
	if dK != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
	goto h
i:
	if r == 0 {
		goto h
	}
	fE = m.G1
	dy = *(*int32)(unsafe.Add(a, uint32(fE)+uint32(_consts[205])))
	fF = *(*int32)(unsafe.Add(a, uint32(r)+4))
	dz = *(*int32)(unsafe.Add(a, uint32(fF)+64))
	if dz != 0 {
		goto ar
	}
	fG = m.Env.PyObject_Call(m, r, dy, int32(0))
	a = m.M
	P = fG
C:
	dB = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < dB {
		goto D
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = dC
	if dC != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
D:
	dD = 258
	if P == 0 {
		e = l0
		f = l1
		d = b
		g = dD
		goto a
	}
	dE = Fn8045(m, l0, P, b+44)
	a = m.M
	dF = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < dF {
		goto E
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = dG
	if dG != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
E:
	if dE == 1 {
		goto as
	}
	if dE != 0 {
		e = l0
		f = l1
		d = b
		g = dD
		goto a
	}
	dH = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	fN = *(*int32)(unsafe.Add(a, uint32(dH)))
	bl = dH
	bm = fN
	goto B
F:
	dw = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < dw {
		goto G
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = dx
	if dx != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
G:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	Fn7793(m, ds)
	a = m.M
	Fn7793(m, dt)
	a = m.M
	Fn7793(m, dv)
	a = m.M
	r = du
	goto i
at:
	aN = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if aN == 0 {
		goto n
	}
	dc = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < dc {
		goto n
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = dd
	if dd != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
n:
	de = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = de
	aO = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if aO == de {
		goto o
	}
	df = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < df {
		goto o
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = dg
	if dg != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
o:
	dh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = dh
	aP = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if aP == dh {
		goto p
	}
	di = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < di {
		goto p
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = dj
	if dj != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
p:
	dk = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	aQ = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = aw
	dl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = dl
	if aQ == dl {
		goto q
	}
	dm = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < dm {
		goto q
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = dn
	if dn != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
q:
	if A == 0 {
		goto r
	}
	do = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < do {
		goto r
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = dp
	if dp != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
r:
	if B == 0 {
		r = ab
		goto i
	}
	dq = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < dq {
		r = ab
		goto i
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = dr
	if dr != 0 {
		r = ab
		goto i
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	r = ab
	goto i
d:
	c5 = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	aL = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = ac
	if aL == 0 {
		goto s
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < c6 {
		goto s
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = c7
	if c7 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
s:
	if w == 0 {
		goto t
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < c8 {
		goto t
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = c9
	if c9 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
t:
	aM = 258
	if x == 0 {
		e = l0
		f = l1
		d = b
		g = aM
		goto a
	}
	da = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < da {
		e = l0
		f = l1
		d = b
		g = aM
		goto a
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = db
	if db != 0 {
		e = l0
		f = l1
		d = b
		g = aM
		goto a
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	e = l0
	f = l1
	d = b
	g = aM
	goto a
u:
	fv = m.G9
	if u == fv {
		goto H
	}
	fw = m.G10
	if u == fw {
		goto H
	}
	fx = m.G5
	if u != fx {
		goto au
	}
H:
	fy = m.G9
	bj = base.B2i32(u == fy)
av:
	c3 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < c3 {
		goto I
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = c4
	if c4 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
I:
	if bj < 0 {
		w = A
		ac = aw
		x = B
		goto d
	}
	if bj != 0 {
		goto at
	}
	fA = m.Env.PyThreadState_Get(m)
	a = m.M
	fB = *(*int32)(unsafe.Add(a, uint32(b)+36))
	fC = *(*int32)(unsafe.Add(a, uint32(b)+40))
	fD = *(*int32)(unsafe.Add(a, uint32(b)+32))
	Fn7862(m, fA, fB, fC, fD)
	a = m.M
	bk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bk
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bk
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bk
	w = A
	ac = aw
	x = B
	goto d
b:
	cS = 0
	Fn7793(m, cS)
	a = m.M
	fm = *(*int32)(unsafe.Add(a, uint32(b)+36))
	Fn7793(m, fm)
	a = m.M
	fn = *(*int32)(unsafe.Add(a, uint32(b)+32))
	Fn7793(m, fn)
	a = m.M
	cT = m.G1
	Fn7816(m, cT+3354, q, cT+1028)
	a = m.M
	Fn7817(m, l1, b+36, b+40, b+32)
	a = m.M
	fo = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = fo
	fp = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = fp
	fq = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = fq
	au = m.Env.PyTuple_FromArray(m, b+20, int32(3))
	a = m.M
	if au == cS {
		w = h
		ac = i
		x = j
		goto d
	}
	av = Fn7870(m, k, au, 0)
	a = m.M
	cU = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cU {
		goto J
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cV
	if cV != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
J:
	cW = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < cW {
		goto K
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = cX
	if cX != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
K:
	if av == 0 {
		w = h
		ac = i
		x = j
		goto d
	}
	cY = Fn8045(m, l0, av, b+44)
	a = m.M
	cZ = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < cZ {
		goto L
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = c0
	if c0 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
L:
	if cY == 1 {
		goto aw
	}
	if cY != 0 {
		w = h
		ac = i
		x = j
		goto d
	}
	fr = *(*int32)(unsafe.Add(a, uint32(b)+44))
	c1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = c1
	u = fr
	A = h
	aw = i
	ab = c1
	B = j
	goto u
e:
	q = 259
	h = X
	i = Y
	k = Z
	j = aa
	goto b
M:
	t = cw
	bf = cx
N:
	switch bf {
	case 0:
		goto ax
	default:
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = t
	Fn7793(m, e7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	aq = *(*int32)(unsafe.Add(a, uint32(c)+8))
	e8 = m.G9
	if aq == e8 {
		goto O
	}
	e9 = m.G10
	if aq == e9 {
		goto O
	}
	fa = m.G5
	if aq != fa {
		goto ay
	}
O:
	fb = m.G9
	cP = base.B2i32(aq == fb)
az:
	if cP == 0 {
		goto P
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	at = *(*int32)(unsafe.Add(a, uint32(c)+12))
	cQ = *(*int32)(unsafe.Add(a, uint32(at)+16))
	aK = *(*int32)(unsafe.Add(a, uint32(at)+8))
	if cQ <= aK {
		goto Q
	}
	if aK <= cQ>>1 {
		goto Q
	}
	cR = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < cR {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = cR + 1
aA:
	*(*int32)(unsafe.Add(a, uint32(at)+8)) = aK + 1
	fj = *(*int32)(unsafe.Add(a, uint32(at)+12))
	*(*int32)(unsafe.Add(a, uint32(fj+aK<<2))) = aJ
P:
	fl = *(*int32)(unsafe.Add(a, uint32(b)+36))
	t = fl
	bf = 0
	goto N
aB:
	eR = m.G4
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	m.Env.PyErr_SetObject(m, eS, bW)
	a = m.M
	e = l0
	f = l1
	d = b
	g = az
	goto a
j:
	be = 258
	cu = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < cu {
		e = l0
		f = l1
		d = b
		g = be
		goto a
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = cv
	if cv != 0 {
		e = l0
		f = l1
		d = b
		g = be
		goto a
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	e = l0
	f = l1
	d = b
	g = be
	goto a
aC:
	eP = m.G4
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	m.Env.PyErr_SetObject(m, eQ, b1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	O = z
	goto j
v:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	cm = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < cm {
		goto R
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = cn
	if cn != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
R:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	eE = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	ba = eE
aD:
	N = *(*int32)(unsafe.Add(a, uint32(ba)))
	if N == 0 {
		goto aE
	}
	eF = m.G5
	if N != eF {
		goto aF
	}
aE:
	co = *(*int32)(unsafe.Add(a, uint32(ba)+4))
	if co != 0 {
		ba = co
		goto aD
	}
	bb = 0
	aF = bb
	aG = bb
	aH = bb
aG:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = v
	eH = m.G1
	bd = *(*int32)(unsafe.Add(a, uint32(v)+4))
	eI = *(*int32)(unsafe.Add(a, uint32(eH)+uint32(_consts[206])))
	if bd != eI {
		goto aH
	}
	cr = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cr {
		ap = v
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = cr + 1
	ap = v
S:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ap
	if ap == 0 {
		X = aF
		Y = aG
		Z = ao
		aa = aH
		goto e
	}
	cw = ap
	l = aF
	n = aG
	o = ao
	cx = 0
	p = aH
	goto M
T:
	S = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bD = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bD {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = bD + 1
aI:
	bE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bE
	et = m.G1
	eu = *(*int32)(unsafe.Add(a, uint32(et)+uint32(_consts[207])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = S
	ak = m.Env.PyObject_VectorcallMethod(m, eu, b+20, int32(-2147483647), bE)
	a = m.M
	bF = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bF {
		goto U
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bG
	if bG != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
U:
	az = 258
	if ak == 0 {
		e = l0
		f = l1
		d = b
		g = az
		goto a
	}
	ev = *(*int32)(unsafe.Add(a, uint32(y)+4))
	ew = m.G21
	if ev == ew {
		goto aJ
	}
	bL = b + 24
	al = y
	T = 0
	bM = -2147483647
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = T
	bN = 0
	I = Fn7827(m, al, bL, bM, bN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = I
	if T == bN {
		goto w
	}
	bO = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bO {
		goto w
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = bP
	if bP != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
w:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	bQ = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < bQ {
		goto V
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = bR
	if bR != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
V:
	bS = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < bS {
		goto W
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = bT
	if bT != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
W:
	bU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bU
	if I == bU {
		e = l0
		f = l1
		d = b
		g = az
		goto a
	}
	ex = m.G1
	bV = *(*int32)(unsafe.Add(a, uint32(I)+4))
	bW = *(*int32)(unsafe.Add(a, uint32(ex)+uint32(_consts[208])))
	J = m.Env.X_PyType_Lookup(m, bV, bW)
	a = m.M
	if J == 0 {
		goto aB
	}
	ey = *(*int32)(unsafe.Add(a, uint32(J)+4))
	bX = *(*int32)(unsafe.Add(a, uint32(ey)+136))
	if bX != 0 {
		goto aL
	}
	bY = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bY {
		z = J
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = bY + 1
	z = J
X:
	ez = m.G1
	b0 = *(*int32)(unsafe.Add(a, uint32(I)+4))
	b1 = *(*int32)(unsafe.Add(a, uint32(ez)+uint32(_consts[209])))
	K = m.Env.X_PyType_Lookup(m, b0, b1)
	a = m.M
	if K == 0 {
		goto aC
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(K)+4))
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)+136))
	if b3 != 0 {
		goto aM
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < b4 {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = b4 + 1
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = K
	L = K
	b5 = b2
aO:
	eB = m.G21
	if b5 == eB {
		goto aP
	}
	am = L
	U = 0
	ca = b + 24
	cb = -2147483648
aQ:
	a9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = a9
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = U
	V = Fn7827(m, am, ca, cb, a9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = V
	if U == a9 {
		goto x
	}
	cc = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < cc {
		goto x
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = cd
	if cd != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
x:
	ce = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < ce {
		goto Y
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = cf
	if cf != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
Y:
	cg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = cg
	if V == cg {
		O = z
		goto j
	}
	ch = Fn8045(m, l0, V, b+44)
	a = m.M
	ci = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < ci {
		goto Z
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = cj
	if cj != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	if ch == 1 {
		goto aR
	}
	if ch != 0 {
		O = z
		goto j
	}
	eC = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	eD = *(*int32)(unsafe.Add(a, uint32(b)+40))
	v = eC
	an = eD
	ao = z
	goto v
ak:
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 0
	if l2 != 0 {
		goto aS
	}
	e = l0
	f = l1
	d = b
	g = 258
	goto a
aj:
	eq = *(*int32)(unsafe.Add(a, uint32(c)+28))
	er = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aZ = 0
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = aZ
	bz = *(*int32)(unsafe.Add(a, uint32(c)+36))
	es = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = aZ
	a5 = *(*int32)(unsafe.Add(a, uint32(c)+44))
	a6 = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = aZ
	a7 = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = aZ
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = er
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = eq
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = es
	if l2 == 0 {
		w = a6
		ac = a5
		x = a7
		goto d
	}
	bA = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < bA {
		u = l2
		A = a6
		aw = a5
		ab = bz
		B = a7
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = bA + 1
	u = l2
	A = a6
	aw = a5
	ab = bz
	B = a7
	goto u
ai:
	bv = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 0
	E = *(*int32)(unsafe.Add(a, uint32(c)+32))
	F = *(*int32)(unsafe.Add(a, uint32(c)+28))
	d4 = 0
	*(*int64)(unsafe.Add(a, uint32(c)+28)) = d4
	G = *(*int32)(unsafe.Add(a, uint32(c)+40))
	H = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int64)(unsafe.Add(a, uint32(c)+36)) = d4
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bv
	if l2 != 0 {
		goto aT
	}
	ai = 259
	bw = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if bw == 0 {
		q = ai
		h = E
		i = H
		k = F
		j = G
		goto b
	}
	aj = *(*int32)(unsafe.Add(a, uint32(bw)+4))
	if aj == 0 {
		q = ai
		h = E
		i = H
		k = F
		j = G
		goto b
	}
	ek = m.G75
	bx = *(*int32)(unsafe.Add(a, uint32(ek)))
	if aj == bx {
		goto aU
	}
	el = m.G23
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	en = m.G24
	if aj == em {
		q = ai
		h = E
		i = H
		k = F
		j = G
		goto b
	}
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	if aj == eo {
		q = ai
		h = E
		i = H
		k = F
		j = G
		goto b
	}
	ep = Fn7867(m, aj, bx)
	a = m.M
	if ep == 0 {
		q = ai
		h = E
		i = H
		k = F
		j = G
		goto b
	}
aU:
	m.Env.PyErr_Clear(m)
	a = m.M
	ds = E
	dt = H
	du = F
	aR = bv
	dv = G
	goto F
ah:
	a3 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	a4 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = a4
	if l2 == 0 {
		O = a3
		goto j
	}
	bu = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < bu {
		v = l2
		an = a4
		ao = a3
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = bu + 1
	v = l2
	an = a4
	ao = a3
	goto v
ag:
	d7 = m.G5
	if l2 == d7 {
		goto aV
	}
	bp = 255
	if l2 == 0 {
		e = l0
		f = l1
		d = b
		g = bp
		goto a
	}
	d8 = m.G1
	d9 = m.G12
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	m.Env.PyErr_SetString(m, ea, d8+57674)
	a = m.M
	e = l0
	f = l1
	d = b
	g = bp
	goto a
aV:
	eb = m.G1
	ec = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ed = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[203])))
	ee = m.Env.PyObject_HasAttrWithError(m, ec, ed)
	a = m.M
	switch ee + 1 {
	case 0:
		e = l0
		f = l1
		d = b
		g = 256
		goto a
	case 1:
	default:
		C = l0
		aT = l1
		s = b
		goto k
	}
	bq = m.Env.PyList_New(m, int32(0))
	a = m.M
	if bq == 0 {
		ad = l0
		ax = l1
		D = b
		ay = 257
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bq
	a0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = a0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = a0
	br = m.G1
	ef = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[210])))
	a1 = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[211])))
	eg = *(*int32)(unsafe.Add(a, uint32(a1)+12))
	ah = m.Env.X_PyDict_GetItem_KnownHash(m, ef, a1, eg)
	a = m.M
	if ah == a0 {
		goto aW
	}
	bs = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < bs {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = bs + 1
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ah
	y = ah
	goto T
aW:
	bt = m.Env.PyErr_Occurred(m)
	a = m.M
	if bt == 0 {
		goto aa
	}
	eh = m.G16
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	ej = m.Env.PyErr_GivenExceptionMatches(m, bt, ei)
	a = m.M
	if ej != 0 {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	e = l0
	f = l1
	d = b
	g = 258
	goto a
aa:
	a2 = Fn7832(m, a1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = a2
	if a2 != 0 {
		y = a2
		goto T
	}
	e = l0
	f = l1
	d = b
	g = 258
	goto a
aY:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aa
aT:
	by = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < by {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = by + 1
aZ:
	cw = l2
	l = E
	n = H
	o = F
	cx = 1
	p = G
	goto M
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l2
	bB = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < bB {
		goto h
	}
	bC = bB + 1
	*(*int32)(unsafe.Add(a, uint32(l2))) = bC
	bl = l2
	bm = bC
	goto B
aJ:
	aA = *(*int32)(unsafe.Add(a, uint32(y)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aA
	aB = *(*int32)(unsafe.Add(a, uint32(y)+8))
	bH = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < bH {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = bH + 1
a0:
	bI = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < bI {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = bI + 1
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aB
	bJ = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bJ {
		goto ab
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bK
	if bK != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
ab:
	bL = b + 20
	al = aB
	T = aA
	bM = 2
	goto aK
aL:
	bZ = m.T0[bX].(func(*base.Module, int32, int32, int32) int32)(m, J, I, bV)
	a = m.M
	if bZ == 0 {
		e = l0
		f = l1
		d = b
		g = az
		goto a
	}
	z = bZ
	goto X
aM:
	aC = m.T0[b3].(func(*base.Module, int32, int32, int32) int32)(m, K, I, b0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aC
	if aC == 0 {
		O = z
		goto j
	}
	eA = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	L = aC
	b5 = eA
	goto aO
aP:
	aD = *(*int32)(unsafe.Add(a, uint32(L)+8))
	a8 = *(*int32)(unsafe.Add(a, uint32(L)+12))
	b6 = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < b6 {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(a8))) = b6 + 1
a2:
	b7 = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < b7 {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = b7 + 1
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aD
	b8 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < b8 {
		goto ac
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = b9
	if b9 != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
ac:
	am = aD
	U = a8
	ca = b + 20
	cb = 1
	goto aQ
aR:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = z
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = I
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if aE == 0 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	ck = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < ck {
		goto y
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = cl
	if cl != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
y:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	af = b
	goto f
aF:
	cp = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < cp {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = cp + 1
a4:
	bc = *(*int32)(unsafe.Add(a, uint32(N)+4))
	cq = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < cq {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(bc))) = cq + 1
a5:
	eG = m.Env.PyException_GetTraceback(m, N)
	a = m.M
	aF = bc
	aG = N
	aH = eG
	goto aG
ad:
	eK = *(*int32)(unsafe.Add(a, uint32(bd)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = eK
	eL = m.G1
	eM = m.G12
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	eO = m.Env.PyErr_Format(m, eN, eL+21777, b+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	X = aF
	Y = aG
	Z = ao
	aa = aH
	goto e
aH:
	cs = *(*int32)(unsafe.Add(a, uint32(bd)+40))
	if cs == 0 {
		goto ad
	}
	ct = *(*int32)(unsafe.Add(a, uint32(cs)+4))
	if ct == 0 {
		goto ad
	}
	eJ = m.T0[ct].(func(*base.Module, int32) int32)(m, v)
	a = m.M
	ap = eJ
	goto S
a6:
	t = e5
	bf = 1
	goto N
a7:
	q = 262
	h = l
	i = n
	k = o
	j = p
	goto b
Q:
	fk = m.Env.PyList_Append(m, at, aJ)
	a = m.M
	if fk == -1 {
		goto a7
	}
	goto P
a8:
	q = 261
	h = l
	i = n
	k = o
	j = p
	goto b
ay:
	cO = m.Env.PyObject_IsTrue(m, aq)
	a = m.M
	if cO < 0 {
		goto a8
	}
	cP = cO
	goto az
a9:
	ar = 259
	cM = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if cM == 0 {
		q = ar
		h = l
		i = n
		k = o
		j = p
		goto b
	}
	as = *(*int32)(unsafe.Add(a, uint32(cM)+4))
	if as == 0 {
		q = ar
		h = l
		i = n
		k = o
		j = p
		goto b
	}
	fc = m.G75
	cN = *(*int32)(unsafe.Add(a, uint32(fc)))
	if as == cN {
		goto ba
	}
	fd = m.G23
	fe = *(*int32)(unsafe.Add(a, uint32(fd)))
	ff = m.G24
	if as == fe {
		q = ar
		h = l
		i = n
		k = o
		j = p
		goto b
	}
	fg = *(*int32)(unsafe.Add(a, uint32(ff)))
	if as == fg {
		q = ar
		h = l
		i = n
		k = o
		j = p
		goto b
	}
	fh = Fn7867(m, as, cN)
	a = m.M
	if fh == 0 {
		q = ar
		h = l
		i = n
		k = o
		j = p
		goto b
	}
ba:
	m.Env.PyErr_Clear(m)
	a = m.M
	fi = *(*int32)(unsafe.Add(a, uint32(b)+36))
	ds = l
	dt = n
	du = o
	aR = fi
	dv = p
	goto F
ax:
	eT = m.G1
	bg = *(*int32)(unsafe.Add(a, uint32(t)+4))
	eU = *(*int32)(unsafe.Add(a, uint32(eT)+uint32(_consts[206])))
	if bg != eU {
		goto bb
	}
	eV = int32(*(*uint8)(unsafe.Add(a, uint32(t)+68)))
	if eV != 0 {
		goto bc
	}
	eW = Fn7894(m, t)
	a = m.M
	if eW != 0 {
		X = l
		Y = n
		Z = o
		aa = p
		goto e
	}
bc:
	eX = m.G1
	cy = *(*int32)(unsafe.Add(a, uint32(eX)+uint32(_consts[212])))
	if cy == 0 {
		goto bd
	}
	cz = m.G1
	cA = cy + -1
	*(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[212]))) = cA
	cB = *(*int32)(unsafe.Add(a, uint32(cz+939252+cA<<2+2352)))
	m.Env.X_Py_NewReference(m, cB)
	a = m.M
	W = cB
be:
	cD = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cD {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = cD + 1
bf:
	*(*int64)(unsafe.Add(a, uint32(W)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(W)+8)) = t
	m.Env.PyObject_GC_Track(m, W)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = W
	cG = W
bg:
	cH = Fn8045(m, l0, cG, b+44)
	a = m.M
	bi = *(*int32)(unsafe.Add(a, uint32(b)+40))
	cI = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < cI {
		goto ae
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = cJ
	if cJ != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	if cH == 1 {
		goto bh
	}
	if cH != 0 {
		goto a9
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	goto a6
bb:
	cE = *(*int32)(unsafe.Add(a, uint32(bg)+40))
	if cE == 0 {
		goto bi
	}
	cF = *(*int32)(unsafe.Add(a, uint32(cE)+8))
	if cF != 0 {
		goto bj
	}
bi:
	e0 = *(*int32)(unsafe.Add(a, uint32(bg)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = e0
	e1 = m.G1
	e2 = m.G12
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	e4 = m.Env.PyErr_Format(m, e3, e1+21712, b)
	a = m.M
	X = l
	Y = n
	Z = o
	aa = p
	goto e
bd:
	eY = m.G1
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)+uint32(_consts[213])))
	cC = m.Env.X_PyObject_GC_New(m, eZ)
	a = m.M
	if cC == 0 {
		X = l
		Y = n
		Z = o
		aa = p
		goto e
	}
	W = cC
	goto be
bj:
	bh = m.T0[cF].(func(*base.Module, int32) int32)(m, t)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bh
	if bh == 0 {
		X = l
		Y = n
		Z = o
		aa = p
		goto e
	}
	cG = bh
	goto bg
bh:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = p
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = n
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = o
	e6 = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = e6
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if aI == 0 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	cK = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < cK {
		goto z
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = cL
	if cL != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
z:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 2
	af = b
	goto f
aw:
	fs = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = fs
	ft = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = ft
	c2 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = c2
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = c2
	fu = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = fu
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 3
	af = b
	goto f
au:
	fz = m.Env.PyObject_IsTrue(m, u)
	a = m.M
	bj = fz
	goto av
ar:
	fH = m.G1
	fI = m.Env.Py_EnterRecursiveCall(m, fH+11065)
	a = m.M
	if fI != 0 {
		goto af
	}
	dA = m.T0[dz].(func(*base.Module, int32, int32, int32) int32)(m, r, dy, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if dA != 0 {
		P = dA
		goto C
	}
	fJ = m.Env.PyErr_Occurred(m)
	a = m.M
	if fJ != 0 {
		goto af
	}
	fK = m.G1
	fL = m.G19
	fM = *(*int32)(unsafe.Add(a, uint32(fL)))
	m.Env.PyErr_SetString(m, fM, fK+43629)
	a = m.M
af:
	P = 0
	goto C
as:
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 0
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if aS == 0 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	dI = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < dI {
		goto A
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = dJ
	if dJ != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
A:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 4
	af = b
	goto f
ap:
	fU = m.Env.PyObject_SetAttr(m, bn, dM, Q)
	a = m.M
	dO = fU
	goto aq
am:
	fY = m.Env.PyObject_GetAttr(m, bo, dR)
	a = m.M
	aU = fY
	goto an
ao:
	aV = *(*int32)(unsafe.Add(a, uint32(s)+44))
	*(*int32)(unsafe.Add(a, uint32(s)+44)) = aU
	if aV == 0 {
		R = C
		ae = s
		goto c
	}
	dT = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < dT {
		R = C
		ae = s
		goto c
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = dU
	if dU != 0 {
		R = C
		ae = s
		goto c
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
	R = C
	ae = s
	goto c
}
func Fn10950(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aK, ek, b, ae, aL, aM, bs, aN, bt, aO, bu, aP, bv, aQ, bw, aR int32
	var bx, aS, by, aT, el, em, en, eo, bz, ep, eq, er, es, bA, et, eu int32
	var ev, ew, aU, bB, ex, ey, aV, bC, ez, eA, bD, eB, eC, bE, eD, af int32
	var bF, aW, eE, ag, eF, eG, eH, ah, bG, bH, aX, bI, aY, bJ, aZ, bK int32
	var a0, bL, a1, bM, ai, bN, bO, a2, bP, eI, bQ, eJ, bR, eK, eL, eM int32
	var eN, bS, eO, eP, eQ, eR, a3, bT, eS, eT, a4, bU, eU, eV, bV, eW int32
	var eX, bW, eY, aj, bX, ak, eZ, e0, e1, e2, e3, e4, l, bY, P, e5 int32
	var bZ, b0, b1, e6, e7, e8, al, b2, b3, am, b4, b5, an, b6, b7, ao int32
	var b8, b9, ap, ca, cb, aq, cc, cd, ce, cf, e9, a5, fa, X, cg, ch int32
	var fb, fc, fd, ci, o, fe, ff, a6, a7, cj, ck, cl, cm, Q, cn, q int32
	var co, cp, fg, r, cq, h, cr, cs, ct, cu, cv, cw, cx, cy, cz, Y int32
	var cA, fh, fi, cB, cC, cD, ar, cE, fj, cF, R, a8, e, as, cG, n int32
	var f, g, fk, fl, cH, fm, a9, cI, ba, cJ, bb, cK, bc, cL, cM, fn int32
	var fo, fp, cN, cO, cP, cQ, cR, d, S, cS, fq, fr, cT, cU, at, cV int32
	var fs, cW, bd, cX, cY, Z, ft, fu, fv, fw, be, cZ, c0, c1, fx, fy int32
	var fz, au, c2, bf, c3, c4, bg, c5, aa, ab, c6, c7, bh, k, c8, c9 int32
	var fA, bi, s, ac, da, fB, fC, db, dc, dd, de, df, i, c, dg, dh int32
	var di, dj, dk, dl, bj, j, fD, fE, dm, av, dn, fF, do, fG, fH, fI int32
	var bk, aw, dp, dq, dr, ds, dt, t, bl, du, dv, fJ, dw, fK, bm, bn int32
	var bo, dx, dy, dz, dA, dB, dC, dD, dE, dF, dG, fL, dH, dI, fM, fN int32
	var fO, dJ, dK, dL, dM, ax, ay, dN, u, v, w, x, y, z, A, B int32
	var dO, dP, C, D, E, F, G, H, I, J, dQ, dR, dS, dT, dU, dV int32
	var dW, dX, bp, T, U, V, W, dY, fP, az, aA, bq, aB, aC, dZ, K int32
	var L, N, O, d0, d1, d2, d3, d4, d5, p, aD, d6, d7, aE, d8, d9 int32
	var aF, ea, eb, aG, ec, ed, aH, ee, ef, aI, eg, eh, aJ, ei, ej, ad int32
	var br, fQ, fR, fS, fT int64
	_, _, _, _, _, _ = eH, e5, e8, fw, fz, fO
	aK = 0
	ek = m.G0
	b = ek - 192
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aK
	br = 0
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = br
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = br
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = br
	ae = m.G1
	fQ = *(*int64)(unsafe.Add(a, uint32(ae)+uint32(_consts[214])))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = fQ
	fR = *(*int64)(unsafe.Add(a, uint32(ae)+uint32(_consts[215])))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = fR
	fS = *(*int64)(unsafe.Add(a, uint32(ae)+uint32(_consts[216])))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = fS
	fT = *(*int64)(unsafe.Add(a, uint32(ae)+uint32(_consts[217])))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = fT
	if l3 == aK {
		goto J
	}
	aL = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aL < 0 {
		goto l
	}
	if aL == 0 {
		goto J
	}
	switch l2 {
	case 0:
		goto K
	case 1:
		goto L
	case 2:
		goto M
	case 3:
		goto N
	case 4:
		goto O
	case 5:
		goto P
	case 6:
		goto Q
	case 7:
		goto ar
	default:
	}
as:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	P = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = P + 15379
	e5 = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto at
	}
	bZ = P + 5130
au:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bZ
	if l2 < 1 {
		goto av
	}
	b0 = 7
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b0
	if l2 < 1 {
		goto ax
	}
	b1 = P + 21920
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b1
	e6 = m.G12
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)))
	e8 = m.Env.PyErr_Format(m, e7, P+104287, b)
	a = m.M
d:
	al = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if al == 0 {
		goto m
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < b2 {
		goto m
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = b3
	if b3 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
m:
	am = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if am == 0 {
		goto n
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < b4 {
		goto n
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = b5
	if b5 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
n:
	an = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if an == 0 {
		goto o
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < b6 {
		goto o
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = b7
	if b7 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
o:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if ao == 0 {
		goto p
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < b8 {
		goto p
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = b9
	if b9 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
p:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if ap == 0 {
		goto q
	}
	ca = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < ca {
		goto q
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = cb
	if cb != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
q:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if aq == 0 {
		goto r
	}
	cc = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < cc {
		goto r
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = cd
	if cd != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
r:
	ce = m.G1
	Fn10711(m, ce+15366, 859, ce+2414)
	a = m.M
	ad = 0
e:
	m.G0 = b + 192
	return ad
a:
	aD = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if aD == 0 {
		goto s
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < d6 {
		goto s
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = d7
	if d7 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
s:
	aE = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if aE == 0 {
		goto t
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < d8 {
		goto t
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = d9
	if d9 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
t:
	aF = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if aF == 0 {
		goto u
	}
	ea = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < ea {
		goto u
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = eb
	if eb != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
u:
	aG = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if aG == 0 {
		goto v
	}
	ec = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < ec {
		goto v
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = ed
	if ed != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
v:
	aH = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if aH == 0 {
		goto w
	}
	ee = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < ee {
		goto w
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = ef
	if ef != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
w:
	aI = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if aI == 0 {
		goto x
	}
	eg = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < eg {
		goto x
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = eh
	if eh != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
x:
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if aJ == 0 {
		ad = p
		goto e
	}
	ei = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < ei {
		ad = p
		goto e
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = ej
	if ej != 0 {
		ad = p
		goto e
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
	ad = p
	goto e
az:
	cf = m.G1
	e9 = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[218])))
	a5 = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[219])))
	fa = *(*int32)(unsafe.Add(a, uint32(a5)+12))
	X = m.Env.X_PyDict_GetItem_KnownHash(m, e9, a5, fa)
	a = m.M
	if X == 0 {
		goto aA
	}
	cg = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cg {
		o = X
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = cg + 1
	o = X
R:
	fe = *(*int32)(unsafe.Add(a, uint32(o)+4))
	ff = m.G21
	if fe == ff {
		goto aB
	}
	Q = o
	cn = b + 144 | 4
	q = 0
	co = -2147483645
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = eZ
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = e0
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = e1
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = e2
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = e3
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = e4
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = q
	cp = m.G1
	fg = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[220])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = fg
	r = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[221])))
	if r == 0 {
		cy = Q
		cz = q
		goto aD
	}
	cq = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cq {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = cq + 1
aE:
	h = m.Env.PyObject_Vectorcall(m, Q, cn, co, r)
	a = m.M
	if q == 0 {
		goto y
	}
	cr = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cr {
		goto y
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cs
	if cs != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
y:
	ct = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ct {
		goto S
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cu
	if cu != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
S:
	cv = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < cv {
		goto T
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = cw
	if cw != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
T:
	if h != 0 {
		goto aF
	}
	cx = 0
	cy = cx
	cz = cx
aD:
	Y = 0
	C = cy
	D = cz
	E = Y
	F = Y
	G = Y
	H = Y
	I = 890
	J = Y
z:
	if D == 0 {
		goto A
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < dQ {
		goto A
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = dR
	if dR != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
A:
	if C == 0 {
		goto B
	}
	dS = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < dS {
		goto B
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = dT
	if dT != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
B:
	if H == 0 {
		goto C
	}
	dU = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < dU {
		goto C
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = dV
	if dV != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
C:
	if G == 0 {
		T = E
		U = F
		V = I
		W = J
		goto b
	}
	dW = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < dW {
		T = E
		U = F
		V = I
		W = J
		goto b
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = dX
	if dX != 0 {
		T = E
		U = F
		V = I
		W = J
		goto b
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	T = E
	U = F
	V = I
	W = J
b:
	dY = m.G1
	Fn10711(m, dY+15366, V, dY+2414)
	a = m.M
	fP = *(*int32)(unsafe.Add(a, uint32(l)))
	az = 0
	aA = T
	bq = fP
	aB = U
	aC = W
aG:
	if 1073741823 < bq {
		K = az
		L = aA
		N = aB
		O = aC
		goto D
	}
	dZ = bq + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = dZ
	if dZ != 0 {
		K = az
		L = aA
		N = aB
		O = aC
		goto D
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	K = az
	L = aA
	N = aB
	O = aC
D:
	if O == 0 {
		goto E
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < d0 {
		goto E
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = d1
	if d1 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
E:
	if L == 0 {
		goto F
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < d2 {
		goto F
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = d3
	if d3 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
F:
	if N == 0 {
		p = K
		goto a
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < d4 {
		p = K
		goto a
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = d5
	if d5 != 0 {
		p = K
		goto a
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	p = K
	goto a
f:
	eZ = *(*int32)(unsafe.Add(a, uint32(b)+132))
	e0 = *(*int32)(unsafe.Add(a, uint32(b)+128))
	e1 = *(*int32)(unsafe.Add(a, uint32(b)+124))
	e2 = *(*int32)(unsafe.Add(a, uint32(b)+120))
	e3 = *(*int32)(unsafe.Add(a, uint32(b)+116))
	e4 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	l = m.Env.PyDict_New(m)
	a = m.M
	if l != 0 {
		goto az
	}
	bY = m.G1
	Fn10711(m, bY+15366, 889, bY+2414)
	a = m.M
	p = 0
	goto a
J:
	switch l2 + -1 {
	case 0:
		bO = aK
		goto U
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
		goto aH
	default:
		goto as
	}
l:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if ah == 0 {
		goto d
	}
	bG = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < bG {
		goto d
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = bH
	if bH != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
	goto d
K:
	aT = 0
	el = m.G1
	em = Fn10842(m, l3, l1+l2<<2, b+144, aT, b+112, l2, aL, el+15379, aT)
	a = m.M
	if em < aT {
		goto l
	}
	en = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if en != 0 {
		goto aI
	}
	eo = m.G10
	bz = *(*int32)(unsafe.Add(a, uint32(eo)))
	if 1073741823 < bz {
		goto aJ
	}
	ep = m.G10
	*(*int32)(unsafe.Add(a, uint32(ep))) = bz + 1
aJ:
	eq = m.G10
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = eq
aI:
	er = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if er != 0 {
		goto aK
	}
	es = m.G10
	bA = *(*int32)(unsafe.Add(a, uint32(es)))
	if 1073741823 < bA {
		goto aL
	}
	et = m.G10
	*(*int32)(unsafe.Add(a, uint32(et))) = bA + 1
aL:
	eu = m.G10
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = eu
aK:
	ev = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if ev != 0 {
		goto aM
	}
	ew = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(ew)+uint32(_consts[222])))
	bB = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < bB {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = bB + 1
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aU
aM:
	ex = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if ex != 0 {
		goto aO
	}
	ey = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[223])))
	bC = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < bC {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = bC + 1
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aV
aO:
	ez = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if ez != 0 {
		goto aQ
	}
	eA = m.G5
	bD = *(*int32)(unsafe.Add(a, uint32(eA)))
	if 1073741823 < bD {
		goto aR
	}
	eB = m.G5
	*(*int32)(unsafe.Add(a, uint32(eB))) = bD + 1
aR:
	eC = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = eC
aQ:
	bE = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if bE != 0 {
		aW = bE
		goto aS
	}
	eD = m.G1
	af = *(*int32)(unsafe.Add(a, uint32(eD)+uint32(_consts[224])))
	bF = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < bF {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = bF + 1
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = af
	aW = af
aS:
	if l2 != 0 {
		ak = aW
		goto f
	}
	eE = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if eE != 0 {
		ak = aW
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+96))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 1
	ag = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ag + 15379
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ag + 5883
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ag + 104833
	eF = m.G12
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	eH = m.Env.PyErr_Format(m, eG, ag+104287, b+80)
	a = m.M
	goto l
L:
	aS = *(*int32)(unsafe.Add(a, uint32(l1)))
	by = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < by {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = by + 1
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aS
	goto K
M:
	aR = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bx = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < bx {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = bx + 1
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aR
	goto L
N:
	aQ = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bw = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < bw {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = bw + 1
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aQ
	goto M
O:
	aP = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	bv = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < bv {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = bv + 1
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aP
	goto N
P:
	aO = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	bu = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < bu {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = bu + 1
aY:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aO
	goto O
Q:
	aN = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	bt = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < bt {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = bt + 1
aZ:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aN
	goto P
ar:
	aM = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	bs = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < bs {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = bs + 1
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aM
	goto Q
U:
	a2 = *(*int32)(unsafe.Add(a, uint32(l1)))
	bP = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < bP {
		bQ = bO
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = bP + 1
	eI = *(*int32)(unsafe.Add(a, uint32(b)+116))
	bQ = eI
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = a2
	if bQ != 0 {
		goto a2
	}
	eJ = m.G10
	bR = *(*int32)(unsafe.Add(a, uint32(eJ)))
	if 1073741823 < bR {
		goto a3
	}
	eK = m.G10
	*(*int32)(unsafe.Add(a, uint32(eK))) = bR + 1
a3:
	eL = m.G10
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = eL
a2:
	eM = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if eM != 0 {
		goto a4
	}
	eN = m.G10
	bS = *(*int32)(unsafe.Add(a, uint32(eN)))
	if 1073741823 < bS {
		goto a5
	}
	eO = m.G10
	*(*int32)(unsafe.Add(a, uint32(eO))) = bS + 1
a5:
	eP = m.G10
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = eP
a4:
	eQ = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if eQ != 0 {
		goto a6
	}
	eR = m.G1
	a3 = *(*int32)(unsafe.Add(a, uint32(eR)+uint32(_consts[222])))
	bT = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < bT {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(a3))) = bT + 1
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = a3
a6:
	eS = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if eS != 0 {
		goto a8
	}
	eT = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(eT)+uint32(_consts[223])))
	bU = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < bU {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(a4))) = bU + 1
a9:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = a4
a8:
	eU = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if eU != 0 {
		goto ba
	}
	eV = m.G5
	bV = *(*int32)(unsafe.Add(a, uint32(eV)))
	if 1073741823 < bV {
		goto bb
	}
	eW = m.G5
	*(*int32)(unsafe.Add(a, uint32(eW))) = bV + 1
bb:
	eX = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = eX
ba:
	bW = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if bW != 0 {
		ak = bW
		goto f
	}
	eY = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(eY)+uint32(_consts[224])))
	bX = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < bX {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = bX + 1
bc:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aj
	ak = aj
	goto f
V:
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bN = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < bN {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = bN + 1
bd:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ai
	bO = ai
	goto U
W:
	a1 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bM = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < bM {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = bM + 1
be:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = a1
	goto V
X:
	a0 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	bL = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < bL {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = bL + 1
bf:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = a0
	goto W
Y:
	aZ = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	bK = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < bK {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = bK + 1
bg:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aZ
	goto X
Z:
	aY = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	bJ = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < bJ {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = bJ + 1
bh:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aY
	goto Y
aH:
	aX = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	bI = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < bI {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = bI + 1
bi:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aX
	goto Z
at:
	bZ = P + 5883
	goto au
av:
	b0 = 1
	goto aw
ax:
	b1 = P + 104833
	goto ay
aa:
	bp = 0
	T = bp
	U = bp
	V = 890
	W = bp
	goto b
aA:
	ch = m.Env.PyErr_Occurred(m)
	a = m.M
	if ch == 0 {
		goto bj
	}
	fb = m.G16
	fc = *(*int32)(unsafe.Add(a, uint32(fb)))
	fd = m.Env.PyErr_GivenExceptionMatches(m, ch, fc)
	a = m.M
	if fd == 0 {
		goto aa
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bj:
	ci = Fn10718(m, a5)
	a = m.M
	if ci == 0 {
		goto aa
	}
	o = ci
	goto R
aB:
	a6 = *(*int32)(unsafe.Add(a, uint32(o)+8))
	a7 = *(*int32)(unsafe.Add(a, uint32(o)+12))
	cj = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < cj {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(a7))) = cj + 1
bk:
	ck = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < ck {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = ck + 1
bl:
	cl = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cl {
		goto ab
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cm
	if cm != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
ab:
	Q = a6
	cn = b + 144
	q = a7
	co = 4
	goto aC
aF:
	cA = *(*int32)(unsafe.Add(a, uint32(h)+4))
	fh = m.G32
	if cA == fh {
		goto bm
	}
	fi = m.G31
	if cA != fi {
		goto bn
	}
bm:
	cB = 0
	cC = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cC {
		a8 = cB
		e = h
		as = cB
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = cC + 1
	cD = 0
	a8 = cD
	e = h
	as = cD
ac:
	cG = 0
	n = a8
	f = cG
	g = cG
c:
	if as != 0 {
		goto bo
	}
	fk = *(*int32)(unsafe.Add(a, uint32(e)+4))
	fl = m.G32
	cH = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if fk != fl {
		goto bp
	}
	if cH <= n {
		goto g
	}
	fm = *(*int32)(unsafe.Add(a, uint32(e)+12))
	a9 = *(*int32)(unsafe.Add(a, uint32(fm+n<<2)))
	cI = *(*int32)(unsafe.Add(a, uint32(a9)))
	if cI < 1073741824 {
		bb = a9
		cK = cI
		goto ad
	}
	bc = a9
ae:
	d = bc
	S = n + 1
bq:
	cS = *(*int32)(unsafe.Add(a, uint32(d)+4))
	fq = m.G31
	if cS == fq {
		goto br
	}
	fr = m.G32
	if cS != fr {
		goto bs
	}
	cT = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if cT != 2 {
		Z = cT
		goto af
	}
	cU = *(*int32)(unsafe.Add(a, uint32(d)+12))
	at = *(*int32)(unsafe.Add(a, uint32(cU)))
	cV = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < cV {
		cW = cU
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = cV + 1
	fs = *(*int32)(unsafe.Add(a, uint32(d)+12))
	cW = fs
bt:
	bd = *(*int32)(unsafe.Add(a, uint32(cW)+4))
	cX = *(*int32)(unsafe.Add(a, uint32(bd)))
	if cX <= 1073741823 {
		c4 = at
		bg = bd
		c5 = cX
		goto ag
	}
	aa = at
	ab = bd
ah:
	c6 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < c6 {
		i = aa
		c = ab
		goto h
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = c7
	if c7 == 0 {
		dd = d
		de = aa
		df = ab
		goto ai
	}
	i = aa
	c = ab
h:
	if f == 0 {
		goto G
	}
	dg = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dg {
		goto G
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = dh
	if dh != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
G:
	if g == 0 {
		goto H
	}
	di = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < di {
		goto H
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dj
	if dj != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
H:
	dk = 0
	dl = m.Env.PyDict_Contains(m, l, i)
	a = m.M
	if dk <= dl {
		goto bu
	}
	bl = 895
aj:
	du = 0
	dx = du
	dy = dk
	dz = du
	dA = bl
bv:
	u = dx
	v = 0
	w = i
	x = c
	y = e
	z = dy
	A = dz
	B = dA
i:
	dO = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < dO {
		C = u
		D = v
		E = w
		F = x
		G = z
		H = A
		I = B
		J = h
		goto z
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = dP
	if dP != 0 {
		C = u
		D = v
		E = w
		F = x
		G = z
		H = A
		I = B
		J = h
		goto z
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	C = u
	D = v
	E = w
	F = x
	G = z
	H = A
	I = B
	J = h
	goto z
bn:
	ar = m.Env.PyObject_GetIter(m, h)
	a = m.M
	if ar == 0 {
		cE = 0
		T = cE
		U = cE
		V = 894
		W = h
		goto b
	}
	fj = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	cF = *(*int32)(unsafe.Add(a, uint32(fj)+112))
	if cF != 0 {
		a8 = -1
		e = ar
		as = cF
		goto ac
	}
	R = 0
	u = R
	v = R
	w = R
	x = R
	y = ar
	z = R
	A = R
	B = 894
	goto i
j:
	dN = 0
	u = d
	v = dN
	w = f
	x = g
	y = e
	z = ax
	A = dN
	B = ay
	goto i
ak:
	dM = 0
	u = dM
	v = dM
	w = f
	x = g
	y = e
	z = dJ
	A = dK
	B = dL
	goto i
bw:
	dF = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < dF {
		goto al
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = dG
	if dG != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
al:
	fL = Fn10874(m)
	a = m.M
	if fL != 0 {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = dE
	dH = m.G1
	if s != 0 {
		goto by
	}
	dI = 21920
bz:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dH + dI
	fM = m.G22
	fN = *(*int32)(unsafe.Add(a, uint32(fM)))
	fO = m.Env.PyErr_Format(m, fN, dH+45284, b+64)
	a = m.M
bx:
	dJ = 0
	dK = s
	dL = bh
	goto ak
g:
	cO = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cO {
		goto am
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cP
	if cP != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
am:
	cQ = *(*int32)(unsafe.Add(a, uint32(l)))
	if cQ <= 1073741823 {
		goto bA
	}
	K = l
	L = f
	N = g
	O = h
	goto D
bo:
	cL = m.T0[as].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	if cL != 0 {
		d = cL
		S = n
		goto bq
	}
	cM = m.Env.PyErr_Occurred(m)
	a = m.M
	if cM == 0 {
		goto g
	}
	fn = m.G23
	fo = *(*int32)(unsafe.Add(a, uint32(fn)))
	fp = Fn10733(m, cM, fo)
	a = m.M
	if fp != 0 {
		goto bB
	}
	cN = 0
	dJ = cN
	dK = cN
	dL = 894
	goto ak
ad:
	*(*int32)(unsafe.Add(a, uint32(bb))) = cK + 1
	bc = bb
	goto ae
bp:
	if cH <= n {
		goto g
	}
	ba = *(*int32)(unsafe.Add(a, uint32(e+16+n<<2)))
	cJ = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < cJ {
		bc = ba
		goto ae
	}
	bb = ba
	cK = cJ
	goto ad
bB:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto g
bA:
	cR = cQ + 1
	*(*int32)(unsafe.Add(a, uint32(l))) = cR
	az = l
	aA = f
	bq = cR
	aB = g
	aC = h
	goto aG
an:
	goto bw
ai:
	m.Env.X_Py_Dealloc(m, dd)
	a = m.M
	i = de
	c = df
	goto h
bs:
	bh = 894
	k = m.Env.PyObject_GetIter(m, d)
	a = m.M
	if k != 0 {
		goto bC
	}
	ax = 0
	ay = bh
	goto j
ag:
	*(*int32)(unsafe.Add(a, uint32(bg))) = c5 + 1
	aa = c4
	ab = bg
	goto ah
bD:
	au = *(*int32)(unsafe.Add(a, uint32(d)+16))
	c2 = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < c2 {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = c2 + 1
bE:
	bf = *(*int32)(unsafe.Add(a, uint32(d)+20))
	c3 = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741824 <= c3 {
		aa = au
		ab = bf
		goto ah
	}
	c4 = au
	bg = bf
	c5 = c3
	goto ag
af:
	if Z < 3 {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 2
	ft = m.G1
	fu = m.G22
	fv = *(*int32)(unsafe.Add(a, uint32(fu)))
	fw = m.Env.PyErr_Format(m, fv, ft+104371, b+32)
	a = m.M
	ax = 0
	ay = 894
	goto j
br:
	cY = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if cY == 2 {
		goto bD
	}
	Z = cY
	goto af
bF:
	be = 0
	cZ = 894
	if Z < be {
		ax = be
		ay = cZ
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Z
	c0 = m.G1
	if Z == 1 {
		goto bG
	}
	c1 = 21920
bH:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = c0 + c1
	fx = m.G22
	fy = *(*int32)(unsafe.Add(a, uint32(fx)))
	fz = m.Env.PyErr_Format(m, fy, c0+45284, b+48)
	a = m.M
	ax = be
	ay = cZ
	goto j
bG:
	c1 = 104833
	goto bH
bC:
	c8 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < c8 {
		goto ao
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = c9
	if c9 != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
ao:
	fA = *(*int32)(unsafe.Add(a, uint32(k)+4))
	bi = *(*int32)(unsafe.Add(a, uint32(fA)+112))
	s = m.T0[bi].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	if s == 0 {
		dE = 0
		goto an
	}
	ac = m.T0[bi].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	if ac == 0 {
		dE = 1
		goto an
	}
	da = 0
	fB = m.T0[bi].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	fC = Fn10872(m, fB, 2)
	a = m.M
	if !(da <= fC) {
		u = da
		v = ac
		w = f
		x = g
		y = e
		z = k
		A = s
		B = bh
		goto i
	}
	db = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < db {
		i = s
		c = ac
		goto h
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = dc
	if dc != 0 {
		i = s
		c = ac
		goto h
	}
	dd = k
	de = s
	df = ac
	goto ai
ap:
	m.Env.X_Py_Dealloc(m, dD)
	a = m.M
	n = S
	f = i
	g = c
	goto c
bI:
	dB = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < dB {
		n = S
		f = i
		g = c
		goto c
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = dC
	if dC != 0 {
		n = S
		f = i
		g = c
		goto c
	}
	dD = t
	goto ap
I:
	dx = bm
	dy = bn
	dz = 0
	dA = bo
	goto bv
bJ:
	dv = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dv {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = dv + 1
bK:
	fJ = *(*int32)(unsafe.Add(a, uint32(t)+12))
	*(*int32)(unsafe.Add(a, uint32(fJ))) = c
	dw = 0
	fK = m.Env.PyDict_SetItem(m, l, i, t)
	a = m.M
	if dw <= fK {
		goto bI
	}
	bm = t
	bn = dw
	bo = dt
	goto I
bu:
	if dl != 1 {
		goto bL
	}
	bj = 896
	j = Fn10887(m, l, i)
	a = m.M
	if j == 0 {
		bl = bj
		goto aj
	}
	fD = *(*int32)(unsafe.Add(a, uint32(j)+4))
	fE = m.G32
	if fD != fE {
		goto bM
	}
	dm = *(*int32)(unsafe.Add(a, uint32(j)+16))
	av = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if dm <= av {
		goto aq
	}
	if av <= dm>>1 {
		goto aq
	}
	dn = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dn {
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = dn + 1
bN:
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = av + 1
	fF = *(*int32)(unsafe.Add(a, uint32(j)+12))
	*(*int32)(unsafe.Add(a, uint32(fF+av<<2))) = c
k:
	dr = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < dr {
		n = S
		f = i
		g = c
		goto c
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ds
	if ds != 0 {
		n = S
		f = i
		g = c
		goto c
	}
	dD = j
	goto ap
bL:
	dt = 898
	t = m.Env.PyList_New(m, int32(1))
	a = m.M
	if t != 0 {
		goto bJ
	}
	bl = dt
	goto aj
bM:
	fH = m.G1
	fI = *(*int32)(unsafe.Add(a, uint32(fH)+uint32(_consts[225])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = j
	bk = 0
	aw = m.Env.PyObject_VectorcallMethod(m, fI, b+144, int32(-2147483646), bk)
	a = m.M
	if aw == bk {
		bm = j
		bn = bk
		bo = bj
		goto I
	}
	dp = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < dp {
		goto k
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = dq
	if dq != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
	goto k
aq:
	do = 0
	fG = m.Env.PyList_Append(m, j, c)
	a = m.M
	if do <= fG {
		goto k
	}
	bm = j
	bn = do
	bo = bj
	goto I
by:
	dI = 104833
	goto bz
}
func Fn11786(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var fd, b, bX, fe, ap, bY, a6, bZ, a7, b0, ff, fg, a8, b1, a9, b2 int32
	var aq, fh, fi, fj, fk, fl, b3, ba, bb, b4, fm, b5, b6, bc, D, E int32
	var fn, fo, fp, fq, b7, F, g, o, fr, bd, w, fs, b8, be, b9, bf int32
	var ca, ft, x, i, k, fu, cb, fv, cc, fw, fx, j, cd, ce, cf, cg int32
	var fy, fz, fA, fB, fC, fD, fE, P, fF, fG, e, ch, ci, cj, ck, cl int32
	var cm, cn, fH, fI, co, cp, ar, cq, fJ, cr, bg, cs, ct, Q, fK, fL int32
	var fM, fN, cu, cv, fO, fP, fQ, as, cw, bh, cx, bi, cy, cz, R, S int32
	var cA, cB, l, cC, cD, fR, bj, r, T, fS, fT, cE, cF, cG, cH, cI int32
	var s, t, cJ, cK, cL, cM, cN, cO, cP, cQ, cR, fU, cS, cT, fV, fW int32
	var fX, cU, cV, cW, at, au, av, cX, cY, y, G, cZ, c0, c1, c2, c3 int32
	var u, c4, U, c5, V, c6, d, n, c7, fY, bk, fZ, W, c8, c9, f0 int32
	var f1, f2, da, p, f3, db, f4, dc, f5, f6, f, dd, de, f7, f8, f9 int32
	var ga, df, gb, dg, bl, dh, bm, bn, di, dj, bo, dk, gc, X, dl, bp int32
	var bq, dm, gd, dn, br, H, ge, gf, gg, aw, bs, do, bt, dp, gh, dq int32
	var bu, dr, gi, ds, Y, bv, gj, ax, dt, du, gk, gl, ay, dv, dw, dx int32
	var dy, dz, dA, az, aA, dB, dC, dD, gm, dE, gn, gp, bw, dF, gq, gr int32
	var Z, dG, aB, dH, dI, dJ, dK, gs, dL, gt, dM, dN, dO, dP, c, h int32
	var dQ, dR, gu, gv, I, bx, dS, dT, dU, gw, gx, gy, gz, gA, gB, gC int32
	var gD, dV, dW, gE, J, by, v, dX, dY, bz, gF, dZ, d0, aa, gG, ab int32
	var d1, d2, d3, d4, gH, gI, bA, bB, d5, d6, d7, d8, K, ac, d9, ea int32
	var z, eb, ec, ed, ee, ef, eg, eh, gJ, gK, L, bC, ei, ej, ek, gL int32
	var gM, gN, gO, gP, gQ, gR, gS, el, em, gT, N, en, q, bD, bE, bF int32
	var gU, eo, ep, ad, gV, bG, eq, er, es, et, aC, eu, ev, ew, ex, ey int32
	var ez, bH, bI, bJ, bK, gW, gX, gY, gZ, g0, eA, bL, bM, bN, bO, bP int32
	var eB, aD, eC, eD, eE, eF, eG, eH, A, aE, aF, aG, O, aH, aI, aJ int32
	var aK, eI, eJ, bQ, bR, bS, bT, bU, bV, bW, aL, aM, aN, aO, aP, aQ int32
	var aR, eK, eL, ae, af, ag, ah, ai, aj, aS, aT, aU, aV, aW, aX, eM int32
	var eN, B, aY, aZ, C, a0, eO, eP, eQ, eR, eS, eT, eU, eV, ak, al int32
	var am, eW, eX, eY, eZ, a1, e0, e1, a2, e2, e3, an, a3, g1, g2, g3 int32
	var a4, e4, e5, a5, e6, e7, e8, ao int32
	var g4, g5, g6, e9, fa, g7, g8, fb, fc int64
	var g9, ha float64
	_, _, _, _, _, _, _, _ = fj, fC, fN, fQ, fX, gl, g0, g3
	fd = m.G0
	b = fd - 160
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = 0
	bX = m.G1
	fe = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[226])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = fe
	g4 = *(*int64)(unsafe.Add(a, uint32(bX)+uint32(_consts[227])))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = g4
	if l3 == 0 {
		goto O
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ap < 0 {
		goto i
	}
	if ap == 0 {
		goto O
	}
	bY = l1 + l2<<2
	switch l2 {
	case 0:
		goto az
	case 1:
		goto P
	case 2:
		goto aA
	default:
	}
aB:
	*(*int32)(unsafe.Add(a, uint32(b+96))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 2
	aq = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aq + 57397
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aq + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aq + 21920
	fh = m.G12
	fi = *(*int32)(unsafe.Add(a, uint32(fh)))
	fj = m.Env.PyErr_Format(m, fi, aq+104287, b+80)
	a = m.M
j:
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if a5 == 0 {
		goto o
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < e6 {
		goto o
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = e7
	if e7 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
o:
	e8 = m.G1
	Fn11626(m, e8+57382, 208, e8+2932)
	a = m.M
	ao = 0
k:
	m.G0 = b + 160
	return ao
i:
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if a4 == 0 {
		goto j
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < e4 {
		goto j
	}
	e5 = e4 + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = e5
	if e5 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
	goto j
c:
	*(*int32)(unsafe.Add(a, uint32(b+128))) = an
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 2
	a3 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = a3 + 57397
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = a3 + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = a3 + 21920
	g1 = m.G12
	g2 = *(*int32)(unsafe.Add(a, uint32(g1)))
	g3 = m.Env.PyErr_Format(m, g2, a3+104287, b+112)
	a = m.M
	goto i
aC:
	an = D + 2
	goto c
aD:
	an = D + 3
	goto c
l:
	F = *(*int32)(unsafe.Add(a, uint32(b)+140))
	g = *(*int32)(unsafe.Add(a, uint32(b)+136))
	o = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	fr = *(*int32)(unsafe.Add(a, uint32(o)+92))
	bd = fr
aE:
	w = *(*int32)(unsafe.Add(a, uint32(bd)))
	if w == 0 {
		goto aF
	}
	fs = m.G5
	if w != fs {
		goto aG
	}
aF:
	b8 = *(*int32)(unsafe.Add(a, uint32(bd)+4))
	if b8 != 0 {
		bd = b8
		goto aE
	}
	be = 0
	x = be
	i = be
	k = be
aH:
	fu = m.G1
	cb = *(*int32)(unsafe.Add(a, uint32(fu)+uint32(_consts[228])))
	fv = *(*int32)(unsafe.Add(a, uint32(g)+4))
	cc = *(*int32)(unsafe.Add(a, uint32(fv)+72))
	if cc == 0 {
		goto aI
	}
	fw = m.T0[cc].(func(*base.Module, int32, int32) int32)(m, g, cb)
	a = m.M
	j = fw
aJ:
	if j == 0 {
		goto a
	}
	cd = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cd {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = cd + 1
aK:
	ce = *(*int32)(unsafe.Add(a, uint32(F)+4))
	cf = *(*int32)(unsafe.Add(a, uint32(ce)+56))
	if cf == 0 {
		goto aL
	}
	cg = *(*int32)(unsafe.Add(a, uint32(cf)+4))
	if cg != 0 {
		goto aM
	}
aL:
	fy = *(*int32)(unsafe.Add(a, uint32(ce)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = fy
	fz = m.G1
	fA = m.G12
	fB = *(*int32)(unsafe.Add(a, uint32(fA)))
	fC = m.Env.PyErr_Format(m, fB, fz+61493, b+16)
	a = m.M
aN:
	at = j
	au = 0
	av = j
aO:
	cX = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < cX {
		y = au
		G = av
		goto p
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = cY
	if cY != 0 {
		y = au
		G = av
		goto p
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
	y = au
	G = av
p:
	cZ = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < cZ {
		goto Q
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = c0
	if c0 != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
Q:
	if y == 0 {
		goto a
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < c1 {
		goto a
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = c2
	if c2 != 0 {
		goto a
	}
	c3 = y
aP:
	m.Env.X_Py_Dealloc(m, c3)
	a = m.M
a:
	u = *(*int32)(unsafe.Add(a, uint32(o)+88))
	*(*int32)(unsafe.Add(a, uint32(o)+88)) = 0
	if u != 0 {
		goto aQ
	}
	c4 = 0
	d = c4
	n = c4
q:
	c7 = m.G1
	fY = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[229])))
	bk = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[230])))
	fZ = *(*int32)(unsafe.Add(a, uint32(bk)+12))
	W = m.Env.X_PyDict_GetItem_KnownHash(m, fY, bk, fZ)
	a = m.M
	if W == 0 {
		goto aR
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < c8 {
		p = W
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = c8 + 1
	p = W
R:
	f3 = m.G1
	db = *(*int32)(unsafe.Add(a, uint32(f3)+uint32(_consts[231])))
	f4 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	dc = *(*int32)(unsafe.Add(a, uint32(f4)+72))
	if dc == 0 {
		goto aS
	}
	f5 = m.T0[dc].(func(*base.Module, int32, int32) int32)(m, p, db)
	a = m.M
	f = f5
aT:
	if f == 0 {
		eA = p
		goto S
	}
	dd = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < dd {
		goto T
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = de
	if de != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
T:
	if d == f {
		ax = 1
		goto r
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)+84))
	if -1 < f8 {
		goto s
	}
	f9 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+87)))
	if f9&64 == 0 {
		goto s
	}
	ga = *(*int32)(unsafe.Add(a, uint32(f)+4))
	df = *(*int32)(unsafe.Add(a, uint32(ga)+84))
	if -1 < df {
		goto U
	}
	gb = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if gb&64 == 0 {
		goto U
	}
	dg = 1
	if d == f {
		X = dg
		goto d
	}
	bl = *(*int32)(unsafe.Add(a, uint32(d)+172))
	if bl == 0 {
		goto aU
	}
	dh = *(*int32)(unsafe.Add(a, uint32(bl)+8))
	if 1 <= dh {
		goto aV
	}
	dl = 0
aW:
	ax = dl
r:
	dt = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dt {
		goto V
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = du
	if du != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
V:
	if u == 0 {
		goto W
	}
	gk = *(*int32)(unsafe.Add(a, uint32(u)+20))
	if gk == n {
		goto W
	}
	gl = m.Env.PyException_SetTraceback(m, u, n)
	a = m.M
W:
	ay = *(*int32)(unsafe.Add(a, uint32(o)+88))
	*(*int32)(unsafe.Add(a, uint32(o)+88)) = u
	if ay == 0 {
		goto t
	}
	dv = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < dv {
		goto t
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = dw
	if dw != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
t:
	if d == 0 {
		goto u
	}
	dx = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dx {
		goto u
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dy
	if dy != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
u:
	if n == 0 {
		goto v
	}
	dz = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < dz {
		goto v
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = dA
	if dA != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
v:
	if ax != 0 {
		goto aX
	}
	az = 0
	bL = az
	bM = az
	bN = az
	bO = az
	bP = 211
aY:
	eB = *(*int32)(unsafe.Add(a, uint32(o)+92))
	aD = *(*int32)(unsafe.Add(a, uint32(eB)))
	*(*int32)(unsafe.Add(a, uint32(eB))) = x
	if aD == 0 {
		goto w
	}
	eC = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < eC {
		goto w
	}
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = eD
	if eD != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
w:
	if i == 0 {
		goto x
	}
	eE = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < eE {
		goto x
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = eF
	if eF != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
x:
	if k == 0 {
		goto y
	}
	eG = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < eG {
		goto y
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = eH
	if eH != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
y:
	A = 0
	if bM == A {
		bQ = A
		bR = A
		bS = bL
		bT = A
		bU = bN
		bV = bO
		bW = bP
		goto aZ
	}
	aE = A
	aF = A
	aG = bL
	O = bM
	aH = A
	aI = bN
	aJ = bO
	aK = bP
z:
	eI = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < eI {
		goto X
	}
	eJ = eI + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = eJ
	if eJ != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
X:
	bQ = aE
	bR = aF
	bS = aG
	bT = aH
	bU = aI
	bV = aJ
	bW = aK
aZ:
	if bS == 0 {
		ae = bQ
		af = bR
		ag = bT
		ah = bU
		ai = bV
		aj = bW
		goto A
	}
	aL = bQ
	aM = bR
	aN = bS
	aO = bT
	aP = bU
	aQ = bV
	aR = bW
a0:
	eK = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < eK {
		ae = aL
		af = aM
		ag = aO
		ah = aP
		ai = aQ
		aj = aR
		goto A
	}
	eL = eK + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = eL
	if eL != 0 {
		ae = aL
		af = aM
		ag = aO
		ah = aP
		ai = aQ
		aj = aR
		goto A
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
	ae = aL
	af = aM
	ag = aO
	ah = aP
	ai = aQ
	aj = aR
A:
	if ah == 0 {
		B = ae
		aY = af
		aZ = ag
		C = ai
		a0 = aj
		goto B
	}
	aS = ae
	aT = af
	aU = ag
	aV = ah
	aW = ai
	aX = aj
a1:
	eM = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < eM {
		B = aS
		aY = aT
		aZ = aU
		C = aW
		a0 = aX
		goto B
	}
	eN = eM + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = eN
	if eN != 0 {
		B = aS
		aY = aT
		aZ = aU
		C = aW
		a0 = aX
		goto B
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
	B = aS
	aY = aT
	aZ = aU
	C = aW
	a0 = aX
B:
	if C == 0 {
		goto C
	}
	eO = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < eO {
		goto C
	}
	eP = eO + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = eP
	if eP != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
C:
	if B == 0 {
		goto D
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < eQ {
		goto D
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = eR
	if eR != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
D:
	eS = aY
	eT = aZ
	eU = a0
a2:
	eV = m.G1
	Fn11626(m, eV+57382, eU, eV+2932)
	a = m.M
	ak = 0
	al = eS
	am = eT
a3:
	if am == 0 {
		goto E
	}
	eW = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < eW {
		goto E
	}
	eX = eW + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = eX
	if eX != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
E:
	if al == 0 {
		goto F
	}
	eY = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < eY {
		goto F
	}
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = eZ
	if eZ != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
F:
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if a1 == 0 {
		goto G
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < e0 {
		goto G
	}
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = e1
	if e1 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
G:
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if a2 == 0 {
		ao = ak
		goto k
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < e2 {
		ao = ak
		goto k
	}
	e3 = e2 + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = e3
	if e3 != 0 {
		ao = ak
		goto k
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
	ao = ak
	goto k
Y:
	b3 = (2 - l2) & 3
	if b3 == 0 {
		bc = l2
		goto a4
	}
	ba = l2
	bb = b + 136 + l2<<2
	b4 = b3
a5:
	fm = *(*int32)(unsafe.Add(a, uint32(bb)))
	if fm == 0 {
		an = ba
		goto c
	}
	b5 = ba + 1
	b6 = b4 + -1
	if b6 != 0 {
		ba = b5
		bb = bb + 4
		b4 = b6
		goto a5
	}
	bc = b5
a4:
	if uint32(l2+1) < 3 {
		goto l
	}
	D = bc
	E = b + 136 + bc<<2
a6:
	fn = *(*int32)(unsafe.Add(a, uint32(E)))
	if fn == 0 {
		an = D
		goto c
	}
	fo = *(*int32)(unsafe.Add(a, uint32(E+4)))
	if fo != 0 {
		goto a7
	}
	an = D + 1
	goto c
az:
	fk = m.G1
	fl = Fn11780(m, l3, bY, b+144, b+136, l2, ap, fk+57397)
	a = m.M
	if fl < 0 {
		goto i
	}
	goto Y
O:
	if l2 != 2 {
		goto aB
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(l1)))
	b1 = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < b1 {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(a8))) = b1 + 1
a8:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = a8
	a9 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	b2 = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < b2 {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = b2 + 1
a9:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = a9
	goto l
P:
	a7 = *(*int32)(unsafe.Add(a, uint32(l1)))
	b0 = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < b0 {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(a7))) = b0 + 1
ba:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = a7
	ff = m.G1
	fg = Fn11780(m, l3, bY, b+144, b+136, l2, ap, ff+57397)
	a = m.M
	if fg < 0 {
		goto i
	}
	if 1 < uint32(l2) {
		goto l
	}
	goto Y
aA:
	a6 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bZ = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < bZ {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = bZ + 1
bb:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = a6
	goto P
a7:
	fp = *(*int32)(unsafe.Add(a, uint32(E+8)))
	if fp == 0 {
		goto aC
	}
	fq = *(*int32)(unsafe.Add(a, uint32(E+12)))
	if fq == 0 {
		goto aD
	}
	b7 = D + 4
	if b7 != 2 {
		D = b7
		E = E + 16
		goto a6
	}
	goto l
aG:
	b9 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < b9 {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = b9 + 1
bc:
	bf = *(*int32)(unsafe.Add(a, uint32(w)+4))
	ca = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < ca {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(bf))) = ca + 1
bd:
	ft = m.Env.PyException_GetTraceback(m, w)
	a = m.M
	x = w
	i = bf
	k = ft
	goto aH
aI:
	fx = m.Env.PyObject_GetAttr(m, g, cb)
	a = m.M
	j = fx
	goto aJ
S:
	bL = eA
	bM = d
	bN = n
	bO = u
	bP = 212
	goto aY
Z:
	eA = 0
	goto S
b:
	dQ = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dQ {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = dQ + 1
be:
	dR = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gu = m.G28
	gv = m.G1
	I = *(*int32)(unsafe.Add(a, uint32(gv)+uint32(_consts[232])))
	if dR != gu {
		goto bf
	}
	bx = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bx&1 == 0 {
		goto bg
	}
	dS = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < dS {
		v = I
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = dS + 1
	v = I
aa:
	dX = 0
	dY = *(*int32)(unsafe.Add(a, uint32(F)+4))
	bz = *(*int32)(unsafe.Add(a, uint32(dY)+56))
	if bz == dX {
		goto ab
	}
	gF = *(*int32)(unsafe.Add(a, uint32(bz)+4))
	if gF == 0 {
		goto ab
	}
	dZ = 0
	d0 = m.G5
	aa = m.Env.PySlice_New(m, d0, v, d0)
	a = m.M
	if aa == dZ {
		goto ac
	}
	gG = *(*int32)(unsafe.Add(a, uint32(bz)+4))
	ab = m.T0[gG].(func(*base.Module, int32, int32) int32)(m, F, aa)
	a = m.M
	d1 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < d1 {
		goto ad
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = d2
	if d2 != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
ad:
	if ab == 0 {
		goto ac
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < d3 {
		goto ae
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = d4
	if d4 != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
ae:
	gH = *(*int32)(unsafe.Add(a, uint32(g)+4))
	gI = m.G21
	if gH == gI {
		goto bh
	}
	K = 0
	ac = g
	d9 = b + 148
	ea = -2147483646
bi:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = K
	z = Fn11635(m, ac, d9, ea)
	a = m.M
	if K == 0 {
		goto H
	}
	eb = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < eb {
		goto H
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = ec
	if ec != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
H:
	ed = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < ed {
		goto af
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = ee
	if ee != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
af:
	ef = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < ef {
		goto ag
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = eg
	if eg != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
ag:
	if z != 0 {
		goto bj
	}
	eS = c
	eT = h
	eU = 215
	goto a2
ah:
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	c = dO
	h = dP
	goto b
bk:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = P
	fF = m.G1
	fG = *(*int32)(unsafe.Add(a, uint32(fF)+uint32(_consts[233])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = j
	e = m.Env.PyObject_VectorcallMethod(m, fG, b+144, int32(-2147483646), int32(0))
	a = m.M
	ch = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ch {
		goto ai
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ci
	if ci != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
ai:
	cj = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < cj {
		goto aj
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = ck
	if ck != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
aj:
	cl = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cl {
		goto ak
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cm
	if cm != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
ak:
	if e == 0 {
		goto a
	}
	cn = *(*int32)(unsafe.Add(a, uint32(e)+4))
	fH = m.G31
	if cn == fH {
		goto bl
	}
	fI = m.G32
	if cn != fI {
		goto bm
	}
	co = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if co != 2 {
		Q = co
		goto al
	}
	cp = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ar = *(*int32)(unsafe.Add(a, uint32(cp)))
	cq = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < cq {
		cr = cp
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = cq + 1
	fJ = *(*int32)(unsafe.Add(a, uint32(e)+12))
	cr = fJ
bn:
	bg = *(*int32)(unsafe.Add(a, uint32(cr)+4))
	cs = *(*int32)(unsafe.Add(a, uint32(bg)))
	if cs <= 1073741823 {
		bi = bg
		cy = cs
		cz = ar
		goto am
	}
	R = bg
	S = ar
an:
	cA = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cA {
		s = R
		t = S
		goto m
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cB
	if cB == 0 {
		cG = R
		cH = e
		cI = S
		goto ao
	}
	s = R
	t = S
m:
	if i == 0 {
		goto I
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cJ {
		goto I
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cK
	if cK != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
I:
	if x == 0 {
		goto J
	}
	cL = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cL {
		goto J
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cM
	if cM != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
J:
	if k == 0 {
		c = s
		h = t
		goto b
	}
	cN = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cN {
		c = s
		h = t
		goto b
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cO
	if cO == 0 {
		dO = s
		dP = t
		goto ah
	}
	c = s
	h = t
	goto b
aM:
	fD = m.G1
	fE = *(*int32)(unsafe.Add(a, uint32(fD)+uint32(_consts[234])))
	P = m.T0[cg].(func(*base.Module, int32, int32) int32)(m, F, fE)
	a = m.M
	if P != 0 {
		goto bk
	}
	goto aN
n:
	cV = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cV {
		goto a
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cW
	if cW != 0 {
		goto a
	}
	c3 = e
	goto aP
ap:
	cQ = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cQ {
		goto aq
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cR
	if cR != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
aq:
	fU = Fn11788(m)
	a = m.M
	if fU != 0 {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cP
	cS = m.G1
	if r != 0 {
		goto bp
	}
	cT = 21920
bq:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cS + cT
	fV = m.G22
	fW = *(*int32)(unsafe.Add(a, uint32(fV)))
	fX = m.Env.PyErr_Format(m, fW, cS+45284, b+64)
	a = m.M
bo:
	cU = 0
	if r == cU {
		goto a
	}
	y = cU
	G = r
	goto p
ao:
	m.Env.X_Py_Dealloc(m, cH)
	a = m.M
	s = cG
	t = cI
	goto m
bm:
	l = m.Env.PyObject_GetIter(m, e)
	a = m.M
	if l == 0 {
		goto n
	}
	cC = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cC {
		goto ar
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cD
	if cD != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
ar:
	fR = *(*int32)(unsafe.Add(a, uint32(l)+4))
	bj = *(*int32)(unsafe.Add(a, uint32(fR)+112))
	r = m.T0[bj].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	if r != 0 {
		goto br
	}
	cP = 0
	goto ap
am:
	*(*int32)(unsafe.Add(a, uint32(bi))) = cy + 1
	R = bi
	S = cz
	goto an
bs:
	as = *(*int32)(unsafe.Add(a, uint32(e)+16))
	cw = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < cw {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = cw + 1
bt:
	bh = *(*int32)(unsafe.Add(a, uint32(e)+20))
	cx = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741824 <= cx {
		R = bh
		S = as
		goto an
	}
	bi = bh
	cy = cx
	cz = as
	goto am
al:
	if Q < 3 {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 2
	fK = m.G1
	fL = m.G22
	fM = *(*int32)(unsafe.Add(a, uint32(fL)))
	fN = m.Env.PyErr_Format(m, fM, fK+104371, b+32)
	a = m.M
	goto n
bl:
	ct = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if ct == 2 {
		goto bs
	}
	Q = ct
	goto al
bu:
	if Q < 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Q
	cu = m.G1
	if Q == 1 {
		goto bv
	}
	cv = 21920
bw:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cu + cv
	fO = m.G22
	fP = *(*int32)(unsafe.Add(a, uint32(fO)))
	fQ = m.Env.PyErr_Format(m, fP, cu+45284, b+48)
	a = m.M
	goto n
bv:
	cv = 104833
	goto bw
br:
	T = m.T0[bj].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	if T == 0 {
		cP = 1
		goto ap
	}
	fS = m.T0[bj].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	fT = Fn11787(m, fS, 2)
	a = m.M
	if !(0 <= fT) {
		at = l
		au = T
		av = r
		goto aO
	}
	cE = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cE {
		s = T
		t = r
		goto m
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cF
	if cF != 0 {
		s = T
		t = r
		goto m
	}
	cG = T
	cH = l
	cI = r
	goto ao
bp:
	cT = 104833
	goto bq
aQ:
	U = *(*int32)(unsafe.Add(a, uint32(u)+4))
	c5 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < c5 {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = c5 + 1
bx:
	V = *(*int32)(unsafe.Add(a, uint32(u)+20))
	if V == 0 {
		d = U
		n = 0
		goto q
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < c6 {
		d = U
		n = V
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = c6 + 1
	d = U
	n = V
	goto q
aR:
	c9 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c9 == 0 {
		goto by
	}
	f0 = m.G16
	f1 = *(*int32)(unsafe.Add(a, uint32(f0)))
	f2 = m.Env.PyErr_GivenExceptionMatches(m, c9, f1)
	a = m.M
	if f2 == 0 {
		goto Z
	}
	m.Env.PyErr_Clear(m)
	a = m.M
by:
	da = Fn11645(m, bk)
	a = m.M
	if da == 0 {
		goto Z
	}
	p = da
	goto R
aS:
	f6 = m.Env.PyObject_GetAttr(m, p, db)
	a = m.M
	f = f6
	goto aT
s:
	gj = m.Env.PyErr_GivenExceptionMatches(m, d, f)
	a = m.M
	ax = gj
	goto r
U:
	if df&67108864 == 0 {
		goto s
	}
	bp = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if 1 <= bp {
		goto bz
	}
	bv = 0
as:
	ax = bv
	goto r
d:
	dl = X
	goto aW
aU:
	bo = d
bA:
	if bo == 0 {
		goto bB
	}
	dk = *(*int32)(unsafe.Add(a, uint32(bo)+128))
	if dk != f {
		bo = dk
		goto bA
	}
	X = dg
	goto d
aV:
	bm = bl + 16
	bn = dh + -1
bC:
	di = *(*int32)(unsafe.Add(a, uint32(bm)))
	dj = base.B2i32(di == f)
	if di == f {
		X = dj
		goto d
	}
	if bn != 0 {
		bm = bm + 4
		bn = bn + -1
		goto bC
	}
	X = dj
	goto d
bB:
	gc = m.G18
	X = base.B2i32(f == gc)
	goto d
bz:
	bq = f + 16
	dm = bp
bD:
	gd = *(*int32)(unsafe.Add(a, uint32(bq)))
	if d == gd {
		goto bE
	}
	dn = dm + -1
	if dn != 0 {
		bq = bq + 4
		dm = dn
		goto bD
	}
	br = 0
bF:
	H = *(*int32)(unsafe.Add(a, uint32(f+16+br<<2)))
	ge = *(*int32)(unsafe.Add(a, uint32(H)+4))
	gf = *(*int32)(unsafe.Add(a, uint32(ge)+84))
	if -1 < gf {
		goto e
	}
	gg = int32(*(*uint8)(unsafe.Add(a, uint32(H)+87)))
	if gg&64 == 0 {
		goto e
	}
	aw = 1
	if d == H {
		Y = aw
		goto f
	}
	bs = *(*int32)(unsafe.Add(a, uint32(d)+172))
	if bs == 0 {
		goto bG
	}
	do = *(*int32)(unsafe.Add(a, uint32(bs)+8))
	if do < 1 {
		goto e
	}
	bt = bs + 16
	dp = do
bH:
	gh = *(*int32)(unsafe.Add(a, uint32(bt)))
	if gh == H {
		Y = aw
		goto f
	}
	dq = dp + -1
	if dq == 0 {
		goto e
	}
	bt = bt + 4
	dp = dq
	goto bH
bE:
	bv = 1
	goto as
f:
	bv = Y
	goto as
bI:
	Y = 0
	goto f
e:
	ds = br + 1
	if ds != bp {
		br = ds
		goto bF
	}
	goto bI
bG:
	bu = d
bJ:
	if bu == 0 {
		goto bK
	}
	dr = *(*int32)(unsafe.Add(a, uint32(bu)+128))
	if dr != H {
		bu = dr
		goto bJ
	}
	Y = aw
	goto f
bK:
	gi = m.G18
	if H == gi {
		Y = aw
		goto f
	}
	goto e
aX:
	aA = *(*int32)(unsafe.Add(a, uint32(o)+88))
	dB = 0
	*(*int32)(unsafe.Add(a, uint32(o)+88)) = dB
	if aA == dB {
		goto K
	}
	dC = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < dC {
		goto K
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = dD
	if dD != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
K:
	gm = m.G5
	dE = *(*int32)(unsafe.Add(a, uint32(gm)))
	if 1073741823 < dE {
		goto bL
	}
	gn = m.G5
	*(*int32)(unsafe.Add(a, uint32(gn))) = dE + 1
bL:
	gp = m.G1
	bw = *(*int32)(unsafe.Add(a, uint32(gp)+uint32(_consts[235])))
	dF = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < dF {
		Z = bw
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(bw))) = dF + 1
	gq = m.G1
	gr = *(*int32)(unsafe.Add(a, uint32(gq)+uint32(_consts[235])))
	Z = gr
bM:
	dG = *(*int32)(unsafe.Add(a, uint32(o)+92))
	aB = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(dG))) = x
	if aB == 0 {
		goto L
	}
	dH = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < dH {
		goto L
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = dI
	if dI != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
L:
	if i == 0 {
		goto M
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dJ {
		goto M
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = dK
	if dK != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
M:
	gs = m.G5
	if k == 0 {
		c = Z
		h = gs
		goto b
	}
	dL = *(*int32)(unsafe.Add(a, uint32(k)))
	gt = m.G5
	if 1073741823 < dL {
		c = Z
		h = gt
		goto b
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = dM
	dN = m.G5
	if dM != 0 {
		c = Z
		h = dN
		goto b
	}
	dO = Z
	dP = dN
	goto ah
N:
	gW = *(*int32)(unsafe.Add(a, uint32(bK)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = gW
	gX = m.G1
	gY = m.G12
	gZ = *(*int32)(unsafe.Add(a, uint32(gY)))
	g0 = m.Env.PyErr_Format(m, gZ, gX+61493, b)
	a = m.M
	aE = bH
	aF = c
	aG = dX
	O = bI
	aH = h
	aI = bJ
	aJ = 0
	aK = 215
	goto z
ab:
	bH = v
	bI = g
	bJ = 0
	bK = dY
	goto N
at:
	aE = ew
	aF = c
	aG = ex
	O = g
	aH = h
	aI = 0
	aJ = ey
	aK = ez
	goto z
g:
	if J != 0 {
		v = J
		goto aa
	}
	by = 0
	ew = by
	ex = by
	ey = by
	ez = 215
	goto at
bN:
	dV = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if dT != 0 {
		goto bO
	}
	dW = dV
bP:
	gE = m.Env.PyLong_FromLong(m, dW+4)
	a = m.M
	J = gE
	goto g
bf:
	gB = m.G29
	if dR != gB {
		goto bQ
	}
	g9 = *(*float64)(unsafe.Add(a, uint32(c)+8))
	gC = m.Env.PyFloat_FromDouble(m, base.F64_add(g9, float64(4)))
	a = m.M
	J = gC
	goto g
bg:
	dT = bx & 2
	dU = int32(uint32(bx) >> 3)
	if dU == 1 {
		goto bN
	}
	if dU != 2 {
		goto bR
	}
	g5 = int64(*(*uint32)(unsafe.Add(a, uint32(c)+16)))
	g6 = int64(*(*uint32)(unsafe.Add(a, uint32(c)+12)))
	e9 = g5<<30 | g6
	if dT != 0 {
		goto bS
	}
	fa = e9
bT:
	gw = m.Env.PyLong_FromLongLong(m, fa+4)
	a = m.M
	J = gw
	goto g
bR:
	gx = m.G28
	gy = *(*int32)(unsafe.Add(a, uint32(gx)+48))
	gz = *(*int32)(unsafe.Add(a, uint32(gy)))
	gA = m.T0[gz].(func(*base.Module, int32, int32) int32)(m, I, c)
	a = m.M
	J = gA
	goto g
bS:
	fa = 0 - e9
	goto bT
bQ:
	gD = m.Env.PyNumber_Add(m, I, c)
	a = m.M
	J = gD
	goto g
bO:
	dW = 0 - dV
	goto bP
ac:
	ew = v
	ex = 0
	ey = dZ
	ez = 215
	goto at
bh:
	bA = *(*int32)(unsafe.Add(a, uint32(g)+8))
	bB = *(*int32)(unsafe.Add(a, uint32(g)+12))
	d5 = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < d5 {
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(bB))) = d5 + 1
bU:
	d6 = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < d6 {
		goto bV
	}
	*(*int32)(unsafe.Add(a, uint32(bA))) = d6 + 1
bV:
	d7 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < d7 {
		goto au
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = d8
	if d8 != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
au:
	K = bB
	ac = bA
	d9 = b + 144
	ea = 3
	goto bi
bj:
	eh = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gJ = m.G28
	gK = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(gK)+uint32(_consts[232])))
	if eh != gJ {
		goto bW
	}
	bC = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bC&1 == 0 {
		goto bX
	}
	ei = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ei {
		q = L
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ei + 1
	q = L
av:
	bD = 0
	bE = *(*int32)(unsafe.Add(a, uint32(F)+4))
	bF = *(*int32)(unsafe.Add(a, uint32(bE)+56))
	if bF == bD {
		bH = bD
		bI = q
		bJ = z
		bK = bE
		goto N
	}
	gU = *(*int32)(unsafe.Add(a, uint32(bF)+4))
	if gU == 0 {
		bH = bD
		bI = q
		bJ = z
		bK = bE
		goto N
	}
	eo = 0
	ep = m.G5
	ad = m.Env.PySlice_New(m, q, ep, ep)
	a = m.M
	if ad == eo {
		goto aw
	}
	gV = *(*int32)(unsafe.Add(a, uint32(bF)+4))
	bG = m.T0[gV].(func(*base.Module, int32, int32) int32)(m, F, ad)
	a = m.M
	eq = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < eq {
		goto ax
	}
	er = eq + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = er
	if er != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
ax:
	if bG == 0 {
		goto aw
	}
	es = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < es {
		goto ay
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = et
	if et != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
ay:
	aC = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if aC != 0 {
		goto bY
	}
	eu = 0
	aL = eu
	aM = c
	aN = bG
	aO = h
	aP = z
	aQ = eu
	aR = 215
	goto a0
h:
	if N != 0 {
		q = N
		goto av
	}
	en = 0
	aS = en
	aT = c
	aU = h
	aV = z
	aW = en
	aX = 215
	goto a1
bZ:
	el = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if ej != 0 {
		goto b0
	}
	em = el
b1:
	gT = m.Env.PyLong_FromLong(m, em+4)
	a = m.M
	N = gT
	goto h
bW:
	gQ = m.G29
	if eh != gQ {
		goto b2
	}
	ha = *(*float64)(unsafe.Add(a, uint32(c)+8))
	gR = m.Env.PyFloat_FromDouble(m, base.F64_add(ha, float64(4)))
	a = m.M
	N = gR
	goto h
bX:
	ej = bC & 2
	ek = int32(uint32(bC) >> 3)
	if ek == 1 {
		goto bZ
	}
	if ek != 2 {
		goto b3
	}
	g7 = int64(*(*uint32)(unsafe.Add(a, uint32(c)+16)))
	g8 = int64(*(*uint32)(unsafe.Add(a, uint32(c)+12)))
	fb = g7<<30 | g8
	if ej != 0 {
		goto b4
	}
	fc = fb
b5:
	gL = m.Env.PyLong_FromLongLong(m, fc+4)
	a = m.M
	N = gL
	goto h
b3:
	gM = m.G28
	gN = *(*int32)(unsafe.Add(a, uint32(gM)+48))
	gO = *(*int32)(unsafe.Add(a, uint32(gN)))
	gP = m.T0[gO].(func(*base.Module, int32, int32) int32)(m, L, c)
	a = m.M
	N = gP
	goto h
b4:
	fc = 0 - fb
	goto b5
b2:
	gS = m.Env.PyNumber_Add(m, L, c)
	a = m.M
	N = gS
	goto h
b0:
	em = 0 - el
	goto b1
aw:
	ev = 0
	aE = eo
	aF = c
	aG = ev
	O = q
	aH = h
	aI = z
	aJ = ev
	aK = 215
	goto z
bY:
	*(*int32)(unsafe.Add(a, uint32(aC)+20)) = bG
	*(*int32)(unsafe.Add(a, uint32(aC)+16)) = z
	ak = aC
	al = c
	am = h
	goto a3
}
func Fn11883(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var dy, b, aE, dz, aa, aF, an, aG, ao, aH, dA, dB, ap, aI, aq, aJ int32
	var ab, dC, dD, dE, dF, dG, aK, ar, as, aL, dH, aM, aN, at, D, E int32
	var dI, dJ, dK, dL, aO, aP, F, d, dM, au, dN, Q, aQ, aR, dO, dP int32
	var dQ, aS, p, dR, aT, dS, aU, dT, dU, h, aV, aW, aX, aY, dV, dW int32
	var c, aZ, av, a0, a1, a2, dX, dY, dZ, d0, a3, a4, a5, d1, ac, d2 int32
	var j, a6, a7, d3, d4, d5, a8, a9, ba, d6, d7, d8, bb, q, d9, bc int32
	var ea, bd, eb, ec, g, be, bf, bg, ed, aw, ee, R, bh, bi, ef, eg int32
	var eh, bj, r, ei, bk, ej, bl, ek, el, s, bm, bn, bo, em, en, ax int32
	var ay, bp, bq, br, bs, G, S, bt, bu, bv, T, bw, bx, by, bz, eo int32
	var ep, az, aA, bA, bB, bC, bD, bE, U, H, bF, y, bG, bH, bI, bJ int32
	var bK, bL, bM, bN, bO, eq, er, es, et, eu, ev, ew, z, bP, bQ, ex int32
	var bR, ey, bS, ez, eA, bT, bU, bV, bW, bX, bY, t, eB, bZ, eC, b0 int32
	var eD, eE, k, b1, b2, eF, eG, b3, b4, I, eH, eI, aB, aC, b5, b6 int32
	var b7, b8, b9, V, J, ca, u, cb, cc, cd, ce, cf, cg, ch, ci, cj int32
	var ck, eJ, eK, eL, eM, eN, eO, eP, A, cl, cm, eQ, cn, eR, co, eS int32
	var eT, cp, cq, cr, K, L, N, cs, ct, cu, eU, cv, eV, cw, eW, eX int32
	var w, eY, cx, eZ, cy, e0, e1, cz, cA, cB, cC, e2, cD, e3, cE, e4 int32
	var e5, x, e6, cF, e7, cG, e8, e9, cH, cI, cJ, cK, fa, cL, fb, cM int32
	var fc, fd, i, cN, cO, cP, fe, ff, l, cQ, aD, cR, cS, cT, fg, fh int32
	var fi, fj, cU, cV, cW, cX, cY, fk, ad, fl, ae, fm, cZ, fn, fo, c0 int32
	var fp, c1, fq, c2, fr, fs, B, ft, fu, C, c3, c4, fv, c5, fw, c6 int32
	var fx, fy, c7, c8, c9, fz, da, fA, fB, db, dc, n, v, o, dd, de int32
	var df, dg, dh, di, dj, W, X, dk, dl, af, ag, ah, e, f, dm, O int32
	var P, dn, do, ai, dp, dq, aj, dr, ds, Y, ak, fC, fD, fE, al, dt int32
	var du, am, dv, dw, dx, Z int32
	var fF int64
	_, _, _, _ = dE, eu, eN, fE
	dy = m.G0
	b = dy - 112
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = 0
	aE = m.G1
	dz = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[236])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = dz
	fF = *(*int64)(unsafe.Add(a, uint32(aE)+uint32(_consts[237])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = fF
	if l3 == 0 {
		goto v
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aa < 0 {
		goto e
	}
	if aa == 0 {
		goto v
	}
	aF = l1 + l2<<2
	switch l2 {
	case 0:
		goto af
	case 1:
		goto w
	case 2:
		goto ag
	default:
	}
ah:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	ab = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ab + 48940
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ab + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ab + 21920
	dC = m.G12
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	dE = m.Env.PyErr_Format(m, dD, ab+104287, b+32)
	a = m.M
f:
	am = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if am == 0 {
		goto k
	}
	dv = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < dv {
		goto k
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = dw
	if dw != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
k:
	dx = m.G1
	Fn11626(m, dx+48924, 662, dx+2932)
	a = m.M
	Z = 0
g:
	m.G0 = b + 112
	return Z
e:
	al = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if al == 0 {
		goto f
	}
	dt = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < dt {
		goto f
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = du
	if du != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
	goto f
c:
	*(*int32)(unsafe.Add(a, uint32(b+80))) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 2
	ak = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ak + 48940
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ak + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ak + 21920
	fC = m.G12
	fD = *(*int32)(unsafe.Add(a, uint32(fC)))
	fE = m.Env.PyErr_Format(m, fD, ak+104287, b+64)
	a = m.M
	goto e
ai:
	Y = D + 2
	goto c
aj:
	Y = D + 3
	goto c
h:
	aP = m.G1
	F = *(*int32)(unsafe.Add(a, uint32(b)+108))
	d = *(*int32)(unsafe.Add(a, uint32(b)+104))
	dM = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[229])))
	au = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[238])))
	dN = *(*int32)(unsafe.Add(a, uint32(au)+12))
	Q = m.Env.X_PyDict_GetItem_KnownHash(m, dM, au, dN)
	a = m.M
	if Q == 0 {
		goto ak
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < aQ {
		p = Q
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = aQ + 1
	p = Q
x:
	dR = m.G1
	aT = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[239])))
	dS = *(*int32)(unsafe.Add(a, uint32(p)+4))
	aU = *(*int32)(unsafe.Add(a, uint32(dS)+72))
	if aU == 0 {
		goto al
	}
	dT = m.T0[aU].(func(*base.Module, int32, int32) int32)(m, p, aT)
	a = m.M
	h = dT
am:
	if h != 0 {
		goto an
	}
	K = 0
	L = p
	N = 671
l:
	cs = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < cs {
		e = K
		f = N
		goto a
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = ct
	if ct == 0 {
		af = K
		ag = L
		ah = N
		goto i
	}
	e = K
	f = N
a:
	dm = m.G1
	Fn11626(m, dm+48924, f, dm+2932)
	a = m.M
	O = e
	P = 0
y:
	if O == 0 {
		goto m
	}
	dn = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < dn {
		goto m
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = do
	if do != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
m:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if ai == 0 {
		goto n
	}
	dp = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < dp {
		goto n
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = dq
	if dq != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
n:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aj == 0 {
		Z = P
		goto g
	}
	dr = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < dr {
		Z = P
		goto g
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = ds
	if ds != 0 {
		Z = P
		goto g
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
	Z = P
	goto g
z:
	aK = (2 - l2) & 3
	if aK == 0 {
		at = l2
		goto ao
	}
	ar = l2
	as = b + 104 + l2<<2
	aL = aK
ap:
	dH = *(*int32)(unsafe.Add(a, uint32(as)))
	if dH == 0 {
		Y = ar
		goto c
	}
	aM = ar + 1
	aN = aL + -1
	if aN != 0 {
		ar = aM
		as = as + 4
		aL = aN
		goto ap
	}
	at = aM
ao:
	if uint32(l2+1) < 3 {
		goto h
	}
	D = at
	E = b + 104 + at<<2
aq:
	dI = *(*int32)(unsafe.Add(a, uint32(E)))
	if dI == 0 {
		Y = D
		goto c
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(E+4)))
	if dJ != 0 {
		goto ar
	}
	Y = D + 1
	goto c
af:
	dF = m.G1
	dG = Fn11780(m, l3, aF, b+88, b+104, l2, aa, dF+48940)
	a = m.M
	if dG < 0 {
		goto e
	}
	goto z
v:
	if l2 != 2 {
		goto ah
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l1)))
	aI = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < aI {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = aI + 1
as:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ap
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aJ = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < aJ {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = aJ + 1
at:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aq
	goto h
w:
	ao = *(*int32)(unsafe.Add(a, uint32(l1)))
	aH = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < aH {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = aH + 1
au:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ao
	dA = m.G1
	dB = Fn11780(m, l3, aF, b+88, b+104, l2, aa, dA+48940)
	a = m.M
	if dB < 0 {
		goto e
	}
	if 1 < uint32(l2) {
		goto h
	}
	goto z
ag:
	an = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aG = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < aG {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = aG + 1
av:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = an
	goto w
ar:
	dK = *(*int32)(unsafe.Add(a, uint32(E+8)))
	if dK == 0 {
		goto ai
	}
	dL = *(*int32)(unsafe.Add(a, uint32(E+12)))
	if dL == 0 {
		goto aj
	}
	aO = D + 4
	if aO != 2 {
		D = aO
		E = E + 16
		goto aq
	}
	goto h
o:
	e = 0
	f = 671
	goto a
ak:
	aR = m.Env.PyErr_Occurred(m)
	a = m.M
	if aR == 0 {
		goto aw
	}
	dO = m.G16
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	dQ = m.Env.PyErr_GivenExceptionMatches(m, aR, dP)
	a = m.M
	if dQ == 0 {
		goto o
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aw:
	aS = Fn11645(m, au)
	a = m.M
	if aS == 0 {
		goto o
	}
	p = aS
	goto x
al:
	dU = m.Env.PyObject_GetAttr(m, p, aT)
	a = m.M
	h = dU
	goto am
i:
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
	e = af
	f = ah
	goto a
p:
	dk = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < dk {
		e = c
		f = X
		goto a
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = dl
	if dl != 0 {
		e = c
		f = X
		goto a
	}
	af = c
	ag = W
	ah = X
	goto i
A:
	dh = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < dh {
		e = c
		f = ch
		goto a
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = di
	dj = 674
	if di != 0 {
		e = c
		f = dj
		goto a
	}
	af = c
	ag = u
	ah = dj
	goto i
b:
	dd = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < dd {
		goto B
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = de
	if de != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
B:
	if n == 0 {
		e = c
		f = o
		goto a
	}
	df = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < df {
		e = c
		f = o
		goto a
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = dg
	if dg == 0 {
		af = c
		ag = n
		ah = o
		goto i
	}
	e = c
	f = o
	goto a
d:
	eU = m.G1
	cv = *(*int32)(unsafe.Add(a, uint32(eU)+uint32(_consts[240])))
	eV = *(*int32)(unsafe.Add(a, uint32(F)+4))
	cw = *(*int32)(unsafe.Add(a, uint32(eV)+72))
	if cw == 0 {
		goto ax
	}
	eW = m.T0[cw].(func(*base.Module, int32, int32) int32)(m, F, cv)
	a = m.M
	w = eW
ay:
	if w != 0 {
		goto az
	}
	e = c
	f = 678
	goto a
C:
	m.Env.X_Py_Dealloc(m, cu)
	a = m.M
	goto d
an:
	aV = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aV {
		goto D
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aW
	if aW != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
D:
	aX = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aX {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = aX + 1
aA:
	aY = m.G1
	dV = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[241])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = dV
	dW = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[242])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = h
	c = m.Env.PyObject_VectorcallMethod(m, dW, b+88, int32(-2147483646), int32(0))
	a = m.M
	aZ = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aZ {
		goto q
	}
	av = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = av
	if av != 0 {
		a1 = av
		goto aB
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	a0 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < a0 {
		goto q
	}
	a1 = a0
aB:
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = a2
	if a2 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
q:
	if c == 0 {
		goto o
	}
	dX = m.G9
	if c == dX {
		goto E
	}
	dY = m.G10
	if c == dY {
		goto E
	}
	dZ = m.G5
	if c != dZ {
		goto aC
	}
E:
	d0 = m.G9
	a4 = base.B2i32(c == d0)
aD:
	a5 = m.G1
	d1 = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[229])))
	ac = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[243])))
	d2 = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	j = m.Env.X_PyDict_GetItem_KnownHash(m, d1, ac, d2)
	a = m.M
	if a4 == 0 {
		goto aE
	}
	if j == 0 {
		goto aF
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < a6 {
		t = j
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = a6 + 1
	t = j
F:
	eB = m.G1
	bZ = *(*int32)(unsafe.Add(a, uint32(eB)+uint32(_consts[244])))
	eC = *(*int32)(unsafe.Add(a, uint32(t)+4))
	b0 = *(*int32)(unsafe.Add(a, uint32(eC)+72))
	if b0 == 0 {
		goto aG
	}
	eD = m.T0[b0].(func(*base.Module, int32, int32) int32)(m, t, bZ)
	a = m.M
	k = eD
aH:
	if k != 0 {
		goto aI
	}
	W = t
	X = 674
	goto p
aC:
	a3 = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if 0 <= a3 {
		a4 = a3
		goto aD
	}
	e = c
	f = 673
	goto a
aE:
	if j == 0 {
		goto aJ
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < a9 {
		q = j
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = a9 + 1
	q = j
G:
	d9 = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[245])))
	ea = *(*int32)(unsafe.Add(a, uint32(q)+4))
	bd = *(*int32)(unsafe.Add(a, uint32(ea)+72))
	if bd == 0 {
		goto aK
	}
	eb = m.T0[bd].(func(*base.Module, int32, int32) int32)(m, q, bc)
	a = m.M
	g = eb
aL:
	if g != 0 {
		goto aM
	}
	W = q
	X = 676
	goto p
aF:
	a7 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a7 == 0 {
		goto H
	}
	d3 = m.G16
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	d5 = m.Env.PyErr_GivenExceptionMatches(m, a7, d4)
	a = m.M
	if d5 != 0 {
		goto aN
	}
	e = c
	f = 674
	goto a
H:
	a8 = Fn11645(m, ac)
	a = m.M
	if a8 != 0 {
		t = a8
		goto F
	}
	e = c
	f = 674
	goto a
aN:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto H
aJ:
	ba = m.Env.PyErr_Occurred(m)
	a = m.M
	if ba == 0 {
		goto I
	}
	d6 = m.G16
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	d8 = m.Env.PyErr_GivenExceptionMatches(m, ba, d7)
	a = m.M
	if d8 != 0 {
		goto aO
	}
	e = c
	f = 676
	goto a
I:
	bb = Fn11645(m, ac)
	a = m.M
	if bb != 0 {
		q = bb
		goto G
	}
	e = c
	f = 676
	goto a
aO:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto I
aK:
	ec = m.Env.PyObject_GetAttr(m, q, bc)
	a = m.M
	g = ec
	goto aL
aM:
	be = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < be {
		goto J
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bf
	if bf != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
J:
	bg = m.G1
	ed = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[229])))
	aw = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[243])))
	ee = *(*int32)(unsafe.Add(a, uint32(aw)+12))
	R = m.Env.X_PyDict_GetItem_KnownHash(m, ed, aw, ee)
	a = m.M
	if R == 0 {
		goto aP
	}
	bh = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bh {
		r = R
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = bh + 1
	r = R
K:
	ei = m.G1
	bk = *(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[243])))
	ej = *(*int32)(unsafe.Add(a, uint32(r)+4))
	bl = *(*int32)(unsafe.Add(a, uint32(ej)+72))
	if bl == 0 {
		goto aQ
	}
	ek = m.T0[bl].(func(*base.Module, int32, int32) int32)(m, r, bk)
	a = m.M
	s = ek
aR:
	bm = 676
	if s == 0 {
		n = r
		v = g
		o = bm
		goto b
	}
	bn = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bn {
		goto L
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bo
	if bo != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
L:
	em = *(*int32)(unsafe.Add(a, uint32(s)+4))
	en = m.G21
	if em == en {
		goto aS
	}
	G = 0
	S = s
	bt = b + 92
	bu = -2147483648
aT:
	bv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bv
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = G
	T = Fn11635(m, S, bt, bu)
	a = m.M
	if G == bv {
		goto r
	}
	bw = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bw {
		goto r
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bx
	if bx != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
r:
	by = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < by {
		goto M
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bz
	if bz != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
M:
	if T != 0 {
		goto aU
	}
	n = 0
	v = g
	o = bm
	goto b
N:
	n = bX
	v = bY
	o = 676
	goto b
O:
	bX = 0
	bY = g
	goto N
aP:
	bi = m.Env.PyErr_Occurred(m)
	a = m.M
	if bi == 0 {
		goto aV
	}
	ef = m.G16
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	eh = m.Env.PyErr_GivenExceptionMatches(m, bi, eg)
	a = m.M
	if eh == 0 {
		goto O
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aV:
	bj = Fn11645(m, aw)
	a = m.M
	if bj == 0 {
		goto O
	}
	r = bj
	goto K
aQ:
	el = m.Env.PyObject_GetAttr(m, r, bk)
	a = m.M
	s = el
	goto aR
aS:
	ax = *(*int32)(unsafe.Add(a, uint32(s)+8))
	ay = *(*int32)(unsafe.Add(a, uint32(s)+12))
	bp = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < bp {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = bp + 1
aW:
	bq = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < bq {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = bq + 1
aX:
	br = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < br {
		goto P
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bs
	if bs != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
P:
	G = ay
	S = ax
	bt = b + 88
	bu = 1
	goto aT
aU:
	eo = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ep = m.G21
	if eo == ep {
		goto aY
	}
	bE = b + 92
	U = g
	H = 0
	bF = -2147483647
aZ:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = H
	y = Fn11635(m, U, bE, bF)
	a = m.M
	if H == 0 {
		goto s
	}
	bG = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bG {
		goto s
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bH
	if bH != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
s:
	bI = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bI {
		goto Q
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = bJ
	if bJ != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
Q:
	bK = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bK {
		goto R
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = bL
	if bL != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
R:
	if y != 0 {
		goto a0
	}
	e = c
	f = 676
	goto a
aY:
	az = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aA = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bA = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < bA {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = bA + 1
a1:
	bB = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < bB {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = bB + 1
a2:
	bC = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bC {
		goto S
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bD
	if bD != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
S:
	bE = b + 88
	U = az
	H = aA
	bF = 2
	goto aZ
a0:
	bM = *(*int32)(unsafe.Add(a, uint32(y)+4))
	bN = *(*int32)(unsafe.Add(a, uint32(bM)+56))
	if bN == 0 {
		goto a3
	}
	bO = *(*int32)(unsafe.Add(a, uint32(bN)+4))
	if bO != 0 {
		goto a4
	}
a3:
	eq = *(*int32)(unsafe.Add(a, uint32(bM)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = eq
	er = m.G1
	es = m.G12
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	eu = m.Env.PyErr_Format(m, et, er+61493, b)
	a = m.M
a5:
	K = c
	L = y
	N = 676
	goto l
a4:
	ev = m.G1
	ew = *(*int32)(unsafe.Add(a, uint32(ev)+uint32(_consts[246])))
	z = m.T0[bO].(func(*base.Module, int32, int32) int32)(m, y, ew)
	a = m.M
	if z == 0 {
		goto a5
	}
	bP = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bP {
		goto T
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bQ
	if bQ != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
T:
	ex = m.G1
	bR = *(*int32)(unsafe.Add(a, uint32(ex)+uint32(_consts[247])))
	ey = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bS = *(*int32)(unsafe.Add(a, uint32(ey)+76))
	if bS == 0 {
		goto a6
	}
	ez = m.T0[bS].(func(*base.Module, int32, int32, int32) int32)(m, d, bR, z)
	a = m.M
	bT = ez
a7:
	bU = 0
	if bT < bU {
		bX = bU
		bY = z
		goto N
	}
	bV = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bV {
		goto d
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bW
	if bW != 0 {
		goto d
	}
	cu = z
	goto C
a6:
	eA = m.Env.PyObject_SetAttr(m, d, bR, z)
	a = m.M
	bT = eA
	goto a7
aG:
	eE = m.Env.PyObject_GetAttr(m, t, bZ)
	a = m.M
	k = eE
	goto aH
aI:
	b1 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < b1 {
		goto U
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = b2
	if b2 != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
U:
	eF = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eG = m.G28
	if eF != eG {
		goto a8
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < b3 {
		I = c
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = b3 + 1
	I = c
V:
	eH = *(*int32)(unsafe.Add(a, uint32(k)+4))
	eI = m.G21
	if eH == eI {
		goto a9
	}
	b9 = b + 92
	V = k
	J = 0
	ca = -2147483647
ba:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = J
	u = Fn11635(m, V, b9, ca)
	a = m.M
	if J == 0 {
		goto t
	}
	cb = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < cb {
		goto t
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = cc
	if cc != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
t:
	cd = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < cd {
		goto W
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = ce
	if ce != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
W:
	cf = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < cf {
		goto X
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = cg
	if cg != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
X:
	ch = 674
	if u == 0 {
		e = c
		f = ch
		goto a
	}
	ci = *(*int32)(unsafe.Add(a, uint32(u)+4))
	cj = *(*int32)(unsafe.Add(a, uint32(ci)+56))
	if cj == 0 {
		goto bb
	}
	ck = *(*int32)(unsafe.Add(a, uint32(cj)+4))
	if ck != 0 {
		goto bc
	}
bb:
	eJ = *(*int32)(unsafe.Add(a, uint32(ci)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = eJ
	eK = m.G1
	eL = m.G12
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	eN = m.Env.PyErr_Format(m, eM, eK+61493, b+16)
	a = m.M
	goto A
a8:
	b4 = m.Env.PyNumber_Long(m, c)
	a = m.M
	if b4 != 0 {
		I = b4
		goto V
	}
	K = c
	L = k
	N = 674
	goto l
a9:
	aB = *(*int32)(unsafe.Add(a, uint32(k)+8))
	aC = *(*int32)(unsafe.Add(a, uint32(k)+12))
	b5 = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < b5 {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = b5 + 1
bd:
	b6 = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < b6 {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = b6 + 1
be:
	b7 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < b7 {
		goto Y
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = b8
	if b8 != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
Y:
	b9 = b + 88
	V = aB
	J = aC
	ca = 2
	goto ba
bc:
	eO = m.G1
	eP = *(*int32)(unsafe.Add(a, uint32(eO)+uint32(_consts[246])))
	A = m.T0[ck].(func(*base.Module, int32, int32) int32)(m, u, eP)
	a = m.M
	if A == 0 {
		goto A
	}
	cl = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cl {
		goto Z
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cm
	if cm != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
Z:
	eQ = m.G1
	cn = *(*int32)(unsafe.Add(a, uint32(eQ)+uint32(_consts[247])))
	eR = *(*int32)(unsafe.Add(a, uint32(d)+4))
	co = *(*int32)(unsafe.Add(a, uint32(eR)+76))
	if co == 0 {
		goto bf
	}
	eS = m.T0[co].(func(*base.Module, int32, int32, int32) int32)(m, d, cn, A)
	a = m.M
	cp = eS
bg:
	if 0 <= cp {
		goto bh
	}
	K = c
	L = A
	N = 674
	goto l
bf:
	eT = m.Env.PyObject_SetAttr(m, d, cn, A)
	a = m.M
	cp = eT
	goto bg
bh:
	cq = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cq {
		goto d
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = cr
	if cr == 0 {
		cu = A
		goto C
	}
	goto d
ax:
	eX = m.Env.PyObject_GetAttr(m, F, cv)
	a = m.M
	w = eX
	goto ay
az:
	eY = m.G1
	cx = *(*int32)(unsafe.Add(a, uint32(eY)+uint32(_consts[248])))
	eZ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cy = *(*int32)(unsafe.Add(a, uint32(eZ)+76))
	if cy == 0 {
		goto bi
	}
	e0 = m.T0[cy].(func(*base.Module, int32, int32, int32) int32)(m, d, cx, w)
	a = m.M
	cz = e0
bj:
	cA = 0
	if cA <= cz {
		goto bk
	}
	n = cA
	v = w
	o = 678
	goto b
bi:
	e1 = m.Env.PyObject_SetAttr(m, d, cx, w)
	a = m.M
	cz = e1
	goto bj
bk:
	cB = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cB {
		goto aa
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cC
	if cC != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
aa:
	e2 = m.G1
	cD = *(*int32)(unsafe.Add(a, uint32(e2)+uint32(_consts[249])))
	e3 = *(*int32)(unsafe.Add(a, uint32(F)+4))
	cE = *(*int32)(unsafe.Add(a, uint32(e3)+72))
	if cE == 0 {
		goto bl
	}
	e4 = m.T0[cE].(func(*base.Module, int32, int32) int32)(m, F, cD)
	a = m.M
	x = e4
bm:
	if x != 0 {
		goto bn
	}
	e = c
	f = 679
	goto a
bl:
	e5 = m.Env.PyObject_GetAttr(m, F, cD)
	a = m.M
	x = e5
	goto bm
bn:
	e6 = m.G1
	cF = *(*int32)(unsafe.Add(a, uint32(e6)+uint32(_consts[250])))
	e7 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cG = *(*int32)(unsafe.Add(a, uint32(e7)+76))
	if cG == 0 {
		goto bo
	}
	e8 = m.T0[cG].(func(*base.Module, int32, int32, int32) int32)(m, d, cF, x)
	a = m.M
	cH = e8
bp:
	cI = 0
	if cI <= cH {
		goto bq
	}
	n = cI
	v = x
	o = 679
	goto b
bo:
	e9 = m.Env.PyObject_SetAttr(m, d, cF, x)
	a = m.M
	cH = e9
	goto bp
bq:
	cJ = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cJ {
		goto ab
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cK
	if cK != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
ab:
	fa = m.G1
	cL = *(*int32)(unsafe.Add(a, uint32(fa)+uint32(_consts[251])))
	fb = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cM = *(*int32)(unsafe.Add(a, uint32(fb)+72))
	if cM == 0 {
		goto br
	}
	fc = m.T0[cM].(func(*base.Module, int32, int32) int32)(m, d, cL)
	a = m.M
	i = fc
bs:
	cN = 680
	if i == 0 {
		e = c
		f = cN
		goto a
	}
	cO = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cO {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = cO + 1
bt:
	cP = m.G1
	fe = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[252])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = fe
	ff = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[253])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = i
	l = m.Env.PyObject_VectorcallMethod(m, ff, b+88, int32(-2147483646), int32(0))
	a = m.M
	cQ = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cQ {
		goto u
	}
	aD = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aD
	if aD != 0 {
		cS = aD
		goto bu
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	cR = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cR {
		goto u
	}
	cS = cR
bu:
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cT
	if cT != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
u:
	if l == 0 {
		e = c
		f = cN
		goto a
	}
	fg = m.G9
	if l == fg {
		goto ac
	}
	fh = m.G10
	if l == fh {
		goto ac
	}
	fi = m.G5
	if l != fi {
		goto bv
	}
ac:
	fj = m.G9
	cW = base.B2i32(l == fj)
bw:
	cX = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cX {
		goto ad
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cY
	if cY != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
ad:
	fk = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(fk)+uint32(_consts[254])))
	fl = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(fl)+76))
	if cW == 0 {
		goto bx
	}
	fm = m.G1
	cZ = *(*int32)(unsafe.Add(a, uint32(fm)+uint32(_consts[255])))
	if ae == 0 {
		goto by
	}
	fn = m.T0[ae].(func(*base.Module, int32, int32, int32) int32)(m, d, ad, cZ)
	a = m.M
	c0 = fn
bz:
	if 0 <= c0 {
		goto bA
	}
	e = c
	f = 681
	goto a
br:
	fd = m.Env.PyObject_GetAttr(m, d, cL)
	a = m.M
	i = fd
	goto bs
bv:
	cU = 0
	cV = m.Env.PyObject_IsTrue(m, l)
	a = m.M
	if cU <= cV {
		cW = cV
		goto bw
	}
	n = cU
	v = l
	o = 680
	goto b
j:
	dc = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dc {
		O = c
		P = d
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = dc + 1
	O = c
	P = d
	goto y
bx:
	fz = m.G1
	da = *(*int32)(unsafe.Add(a, uint32(fz)+uint32(_consts[256])))
	if ae == 0 {
		goto bB
	}
	fA = m.T0[ae].(func(*base.Module, int32, int32, int32) int32)(m, d, ad, da)
	a = m.M
	db = fA
bC:
	if 0 <= db {
		goto j
	}
	e = c
	f = 684
	goto a
by:
	fo = m.Env.PyObject_SetAttr(m, d, ad, cZ)
	a = m.M
	c0 = fo
	goto bz
bA:
	fp = m.G1
	c1 = *(*int32)(unsafe.Add(a, uint32(fp)+uint32(_consts[254])))
	fq = *(*int32)(unsafe.Add(a, uint32(d)+4))
	c2 = *(*int32)(unsafe.Add(a, uint32(fq)+72))
	if c2 == 0 {
		goto bD
	}
	fr = m.T0[c2].(func(*base.Module, int32, int32) int32)(m, d, c1)
	a = m.M
	B = fr
bE:
	if B != 0 {
		goto bF
	}
	e = c
	f = 682
	goto a
bD:
	fs = m.Env.PyObject_GetAttr(m, d, c1)
	a = m.M
	B = fs
	goto bE
bF:
	ft = m.G1
	fu = *(*int32)(unsafe.Add(a, uint32(ft)+uint32(_consts[257])))
	C = Fn11882(m, B, fu, 16, 1)
	a = m.M
	if C == 0 {
		n = 0
		v = B
		o = 682
		goto b
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < c3 {
		goto ae
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = c4
	if c4 != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
ae:
	fv = m.G1
	c5 = *(*int32)(unsafe.Add(a, uint32(fv)+uint32(_consts[254])))
	fw = *(*int32)(unsafe.Add(a, uint32(d)+4))
	c6 = *(*int32)(unsafe.Add(a, uint32(fw)+76))
	if c6 == 0 {
		goto bG
	}
	fx = m.T0[c6].(func(*base.Module, int32, int32, int32) int32)(m, d, c5, C)
	a = m.M
	c7 = fx
bH:
	if 0 <= c7 {
		goto bI
	}
	W = C
	X = 682
	goto p
bG:
	fy = m.Env.PyObject_SetAttr(m, d, c5, C)
	a = m.M
	c7 = fy
	goto bH
bI:
	c8 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < c8 {
		goto j
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = c9
	if c9 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	goto j
bB:
	fB = m.Env.PyObject_SetAttr(m, d, ad, da)
	a = m.M
	db = fB
	goto bC
}
func Fn11909(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var dF, b, aM, dG, as, at, aN, au, aO, dH, dI, aP, dJ, T, aQ, av int32
	var dK, U, dL, dM, dN, V, aR, aS, W, aT, aw, ax, aU, dO, X, aV int32
	var Y, c, ay, dP, aW, dQ, aX, dR, B, dS, aY, aZ, a0, dT, dU, dV int32
	var Z, a1, a2, a3, dW, o, a4, dX, a5, a6, u, dY, a7, a8, dZ, d0 int32
	var a9, d, ba, d1, bb, bc, v, bd, be, bf, aa, d2, w, bg, d3, ab int32
	var ac, bh, bi, bj, bk, L, C, bl, bm, bn, ad, bo, bp, bq, br, bs int32
	var bt, bu, bv, bw, N, d4, az, x, d5, bx, aA, by, aB, bz, d6, ae int32
	var g, h, bA, aC, d7, d8, j, bB, bC, d9, ea, eb, ec, bD, bE, ed int32
	var ee, aD, bF, bG, O, bH, bI, bJ, bK, bL, ef, eg, eh, ei, P, aE int32
	var bM, bN, aF, ej, bO, ek, bP, el, em, e, bQ, bR, bS, en, bT, eo int32
	var bU, ep, eq, y, er, es, Q, bV, bW, bX, bY, bZ, b0, b1, aG, b2 int32
	var b3, b4, et, b5, eu, b6, ev, ew, k, b7, b8, ex, ey, f, b9, aH int32
	var ca, cb, cc, aI, cd, ez, ce, eA, cf, eB, eC, i, cg, ch, ci, eD int32
	var eE, r, cj, aJ, ck, cl, cm, aK, eF, cn, eG, co, eH, eI, cp, cq int32
	var cr, cs, ct, af, cu, cv, cw, cx, cy, cz, eJ, cA, eK, cB, eL, cC int32
	var cD, eM, eN, cE, eO, eP, eQ, eR, D, cF, cG, cH, cI, cJ, ag, cK int32
	var cL, cM, cN, s, l, t, ah, cO, cP, cQ, cR, p, ai, cS, E, q int32
	var F, G, eS, cT, eT, eU, eV, cU, eW, eX, eY, eZ, n, cV, cW, cX int32
	var cY, e0, e1, e2, e3, e4, aL, cZ, c0, e5, aj, z, c1, ak, c2, c3 int32
	var c4, c5, c6, c7, c8, c9, da, db, dc, dd, de, df, dg, al, dh, di int32
	var dj, dk, dl, dm, dn, do, dp, H, I, am, dq, dr, R, ds, an, dt int32
	var du, dv, dw, dx, dy, ao, ap, J, K, dz, dA, A, aq, dB, dC, ar int32
	var dD, dE, S int32
	var e6 int64
	_, _, _ = dN, dS, dV
	dF = m.G0
	b = dF - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	aM = m.G1
	dG = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[258])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = dG
	e6 = *(*int64)(unsafe.Add(a, uint32(aM)+uint32(_consts[259])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = e6
	if l3 == 0 {
		goto J
	}
	as = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if as < 0 {
		goto g
	}
	if as == 0 {
		goto J
	}
	switch l2 {
	case 0:
		goto K
	case 1:
		goto L
	case 2:
		goto an
	default:
	}
ao:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	B = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = B + 68338
	dS = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto ap
	}
	aY = B + 5130
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aY
	if l2 < 1 {
		goto ar
	}
	aZ = 2
as:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aZ
	if l2 < 1 {
		goto at
	}
	a0 = B + 21920
au:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = a0
	dT = m.G12
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	dV = m.Env.PyErr_Format(m, dU, B+104287, b)
	a = m.M
d:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if Z == 0 {
		goto h
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < a1 {
		goto h
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = a2
	if a2 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
h:
	a3 = m.G1
	Fn11626(m, a3+68232, 926, a3+2932)
	a = m.M
	S = 0
e:
	m.G0 = b + 96
	return S
M:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = o
	if o != 0 {
		goto av
	}
	a4 = 0
	R = a4
	ds = a4
aw:
	an = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if an == 0 {
		goto i
	}
	dt = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < dt {
		goto i
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = du
	if du != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
i:
	if R == 0 {
		goto j
	}
	dv = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < dv {
		goto j
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = dw
	if dw != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
j:
	dx = m.G1
	Fn11626(m, dx+68232, 927, dx+2932)
	a = m.M
	ao = ds
	ap = 0
N:
	if ao == 0 {
		A = ap
		goto k
	}
	J = ao
	K = ap
l:
	dz = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < dz {
		A = K
		goto k
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = dA
	if dA != 0 {
		A = K
		goto k
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	A = K
k:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if aq == 0 {
		goto m
	}
	dB = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < dB {
		goto m
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = dC
	if dC != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
m:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if ar == 0 {
		S = A
		goto e
	}
	dD = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < dD {
		S = A
		goto e
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = dE
	if dE != 0 {
		S = A
		goto e
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
	S = A
	goto e
ax:
	dW = m.Env.PyObject_GetAttr(m, c, aW)
	a = m.M
	o = dW
	goto M
f:
	c = *(*int32)(unsafe.Add(a, uint32(b)+64))
	ay = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ay
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ay
	dP = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(dP)+uint32(_consts[260])))
	dQ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aX = *(*int32)(unsafe.Add(a, uint32(dQ)+72))
	if aX == ay {
		goto ax
	}
	dR = m.T0[aX].(func(*base.Module, int32, int32) int32)(m, c, aW)
	a = m.M
	o = dR
	goto M
J:
	switch l2 + -1 {
	case 0:
		aw = 0
		goto O
	case 1:
		goto ay
	default:
		goto ao
	}
g:
	V = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if V == 0 {
		goto d
	}
	aR = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < aR {
		goto d
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = aS
	if aS != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
	goto d
K:
	dH = m.G1
	dI = Fn11780(m, l3, l1+l2<<2, b+72, b+64, l2, as, dH+68338)
	a = m.M
	if dI < 0 {
		goto g
	}
	aP = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if aP != 0 {
		av = aP
		goto az
	}
	dJ = m.G1
	T = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[261])))
	aQ = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < aQ {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = aQ + 1
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = T
	av = T
az:
	if l2 != 0 {
		Y = av
		goto f
	}
	dK = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if dK != 0 {
		Y = av
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	U = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = U + 68338
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = U + 5883
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = U + 104833
	dL = m.G12
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	dN = m.Env.PyErr_Format(m, dM, U+104287, b+32)
	a = m.M
	goto g
L:
	au = *(*int32)(unsafe.Add(a, uint32(l1)))
	aO = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < aO {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = aO + 1
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = au
	goto K
an:
	at = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aN = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < aN {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = aN + 1
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = at
	goto L
O:
	ax = *(*int32)(unsafe.Add(a, uint32(l1)))
	aU = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < aU {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = aU + 1
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ax
	if aw != 0 {
		Y = aw
		goto f
	}
	dO = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[261])))
	aV = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < aV {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = aV + 1
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = X
	Y = X
	goto f
ay:
	W = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aT = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < aT {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = aT + 1
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = W
	aw = W
	goto O
ap:
	aY = B + 5883
	goto aq
ar:
	aZ = 1
	goto as
at:
	a0 = B + 104833
	goto au
aG:
	dy = m.G5
	*(*int32)(unsafe.Add(a, uint32(dy))) = dp + 1
	ao = p
	ap = dy
	goto N
av:
	dX = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(o)+4))
	a6 = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[262])))
	u = m.Env.X_PyType_Lookup(m, a5, a6)
	a = m.M
	if u == 0 {
		goto aH
	}
	dY = *(*int32)(unsafe.Add(a, uint32(u)+4))
	a7 = *(*int32)(unsafe.Add(a, uint32(dY)+136))
	if a7 != 0 {
		goto aI
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < a8 {
		d = u
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = a8 + 1
	d = u
P:
	ba = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ba
	d1 = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(o)+4))
	bc = *(*int32)(unsafe.Add(a, uint32(d1)+uint32(_consts[263])))
	v = m.Env.X_PyType_Lookup(m, bb, bc)
	a = m.M
	if v == ba {
		goto aJ
	}
	bd = *(*int32)(unsafe.Add(a, uint32(v)+4))
	be = *(*int32)(unsafe.Add(a, uint32(bd)+136))
	if be != 0 {
		goto aK
	}
	bf = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bf {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = bf + 1
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = v
	w = v
	bg = bd
aM:
	d3 = m.G21
	if bg == d3 {
		goto aN
	}
	L = w
	C = 0
	bl = b + 76
	bm = -2147483648
aO:
	bn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bn
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = C
	ad = Fn11635(m, L, bl, bm)
	a = m.M
	if C == bn {
		goto n
	}
	bo = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bo {
		goto n
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bp
	if bp != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
n:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	bq = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bq {
		goto Q
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = br
	if br != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
Q:
	bs = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bs
	if ad == bs {
		goto o
	}
	bt = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < bt {
		goto R
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = bu
	if bu != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
R:
	bv = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bv {
		goto S
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bw
	if bw != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
S:
	N = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	d4 = *(*int32)(unsafe.Add(a, uint32(N)+92))
	az = d4
aP:
	x = *(*int32)(unsafe.Add(a, uint32(az)))
	if x == 0 {
		goto aQ
	}
	d5 = m.G5
	if x != d5 {
		goto aR
	}
aQ:
	bx = *(*int32)(unsafe.Add(a, uint32(az)+4))
	if bx != 0 {
		az = bx
		goto aP
	}
	aA = 0
	ae = aA
	g = aA
	h = aA
aS:
	bA = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bA {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bA + 1
aT:
	aC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aC
	d7 = m.G1
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)+uint32(_consts[264])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	j = m.Env.PyObject_VectorcallMethod(m, d8, b+72, int32(-2147483647), aC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = j
	bB = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bB {
		goto T
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bC
	if bC != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
T:
	if j != 0 {
		goto aU
	}
	s = 0
	l = aC
	t = 928
a:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if ah == 0 {
		goto p
	}
	cO = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cO {
		goto p
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = cP
	if cP != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
p:
	if l == 0 {
		goto q
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cQ {
		goto q
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cR
	if cR != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
q:
	p = s
	ai = t
r:
	cS = m.G1
	Fn11626(m, cS+68232, ai, cS+2932)
	a = m.M
	Fn11627(m, N, b+92, b+84, b+88)
	a = m.M
	E = *(*int32)(unsafe.Add(a, uint32(b)+92))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = E
	q = *(*int32)(unsafe.Add(a, uint32(b)+84))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = q
	F = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = F
	G = m.Env.PyTuple_FromArray(m, b+72, int32(3))
	a = m.M
	if G == 0 {
		z = q
		goto s
	}
	eS = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cT = *(*int32)(unsafe.Add(a, uint32(eS)+64))
	if cT != 0 {
		goto aV
	}
	eT = m.Env.PyObject_Call(m, d, G, int32(0))
	a = m.M
	n = eT
U:
	cV = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cV {
		goto V
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cW
	if cW != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
V:
	cX = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < cX {
		goto W
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = cY
	if cY != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
W:
	if n == 0 {
		z = q
		goto s
	}
	e0 = m.G9
	if n == e0 {
		goto X
	}
	e1 = m.G10
	if n == e1 {
		goto X
	}
	e2 = m.G5
	if n != e2 {
		goto aW
	}
X:
	e3 = m.G9
	aL = base.B2i32(n == e3)
aX:
	cZ = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cZ {
		goto Y
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = c0
	if c0 != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
Y:
	if aL < 0 {
		z = q
		goto s
	}
	if aL != 0 {
		goto aY
	}
	e5 = m.Env.PyThreadState_Get(m)
	a = m.M
	Fn11667(m, e5, E, q, F)
	a = m.M
	aj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aj
	z = aj
s:
	c1 = *(*int32)(unsafe.Add(a, uint32(N)+92))
	ak = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = ae
	if ak == 0 {
		goto t
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < c2 {
		goto t
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = c3
	if c3 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
t:
	if g == 0 {
		goto u
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < c4 {
		goto u
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = c5
	if c5 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
u:
	if h == 0 {
		H = z
		I = p
		goto b
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < c6 {
		H = z
		I = p
		goto b
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = c7
	if c7 != 0 {
		H = z
		I = p
		goto b
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	H = z
	I = p
b:
	am = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if am == 0 {
		goto v
	}
	dq = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < dq {
		goto v
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = dr
	if dr != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
v:
	R = H
	ds = I
	goto aw
Z:
	cL = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cL {
		goto aa
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = cM
	if cM != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
aa:
	cN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cN
	s = cJ
	l = cN
	t = cK
	goto a
ab:
	bI = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bI {
		goto ac
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bJ
	if bJ != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
ac:
	bK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bK
	if bH == bK {
		goto aZ
	}
	bL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bL
	ef = m.G1
	eg = *(*int32)(unsafe.Add(a, uint32(ef)+uint32(_consts[265])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = eg
	eh = m.G22
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	P = Fn11635(m, ei, b+76, -2147483647)
	a = m.M
	if P == bL {
		goto w
	}
	aE = 0
	Fn11676(m, P, aE, aE, aE)
	a = m.M
	bM = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bM {
		goto w
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bN
	if bN != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
w:
	aF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aF
	s = aF
	l = aF
	t = 929
	goto a
c:
	H = O
	I = 0
	goto b
aI:
	a9 = m.T0[a7].(func(*base.Module, int32, int32, int32) int32)(m, u, o, a5)
	a = m.M
	if a9 != 0 {
		d = a9
		goto P
	}
	O = 0
	goto c
aH:
	dZ = m.G4
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	m.Env.PyErr_SetObject(m, d0, a6)
	a = m.M
	O = 0
	goto c
o:
	aD = 0
	bF = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bF {
		O = aD
		goto c
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bG
	if bG != 0 {
		O = aD
		goto c
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	O = aD
	goto c
aJ:
	ed = m.G4
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	m.Env.PyErr_SetObject(m, ee, bc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	goto o
aK:
	aa = m.T0[be].(func(*base.Module, int32, int32, int32) int32)(m, v, o, bb)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aa
	if aa == 0 {
		goto o
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	w = aa
	bg = d2
	goto aM
aN:
	ab = *(*int32)(unsafe.Add(a, uint32(w)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ab
	ac = *(*int32)(unsafe.Add(a, uint32(w)+8))
	bh = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < bh {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = bh + 1
a0:
	bi = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < bi {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = bi + 1
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ac
	bj = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bj {
		goto ad
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bk
	if bk != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
ad:
	L = ac
	C = ab
	bl = b + 72
	bm = 1
	goto aO
aR:
	by = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < by {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = by + 1
a2:
	aB = *(*int32)(unsafe.Add(a, uint32(x)+4))
	bz = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < bz {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = bz + 1
a3:
	d6 = m.Env.PyException_GetTraceback(m, x)
	a = m.M
	ae = x
	g = aB
	h = d6
	goto aS
aU:
	d9 = m.G9
	if j == d9 {
		goto ae
	}
	ea = m.G10
	if j == ea {
		goto ae
	}
	eb = m.G5
	if j != eb {
		goto a4
	}
ae:
	ec = m.G9
	bH = base.B2i32(j == ec)
	goto ab
a4:
	bD = 0
	bE = m.Env.PyObject_IsTrue(m, j)
	a = m.M
	if bD <= bE {
		bH = bE
		goto ab
	}
	cJ = bD
	ag = j
	cK = 928
	goto Z
aZ:
	ej = m.G1
	bO = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[266])))
	ek = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bP = *(*int32)(unsafe.Add(a, uint32(ek)+72))
	if bP == 0 {
		goto a5
	}
	el = m.T0[bP].(func(*base.Module, int32, int32) int32)(m, c, bO)
	a = m.M
	e = el
a6:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = e
	bQ = 932
	if e != 0 {
		goto a7
	}
	bR = 0
	s = bR
	l = bR
	t = bQ
	goto a
a5:
	em = m.Env.PyObject_GetAttr(m, c, bO)
	a = m.M
	e = em
	goto a6
a7:
	bS = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bS {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = bS + 1
a8:
	en = m.G1
	bT = *(*int32)(unsafe.Add(a, uint32(en)+uint32(_consts[267])))
	eo = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bU = *(*int32)(unsafe.Add(a, uint32(eo)+72))
	if bU == 0 {
		goto a9
	}
	ep = m.T0[bU].(func(*base.Module, int32, int32) int32)(m, c, bT)
	a = m.M
	y = ep
ba:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = y
	if y == 0 {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = y
	er = m.G1
	es = *(*int32)(unsafe.Add(a, uint32(er)+uint32(_consts[268])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = e
	Q = m.Env.PyObject_VectorcallMethod(m, es, b+72, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = Q
	bV = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bV {
		goto af
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bW
	if bW != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
af:
	bX = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bX {
		goto ag
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bY
	if bY != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
ag:
	bZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bZ
	b0 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < b0 {
		goto ah
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = b1
	if b1 != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
ah:
	aG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aG
	if Q == aG {
		s = aG
		l = bZ
		t = bQ
		goto a
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < b2 {
		goto ai
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = b3
	if b3 != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
ai:
	b4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = b4
	et = m.G1
	b5 = *(*int32)(unsafe.Add(a, uint32(et)+uint32(_consts[266])))
	eu = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b6 = *(*int32)(unsafe.Add(a, uint32(eu)+72))
	if b6 == b4 {
		goto bc
	}
	ev = m.T0[b6].(func(*base.Module, int32, int32) int32)(m, c, b5)
	a = m.M
	k = ev
bd:
	b7 = 933
	if k != 0 {
		goto be
	}
	p = 0
	ai = b7
	goto r
a9:
	eq = m.Env.PyObject_GetAttr(m, c, bT)
	a = m.M
	y = eq
	goto ba
x:
	cF = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cF {
		goto aj
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cG
	if cG != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aj:
	if D != 0 {
		goto bf
	}
	H = 0
	I = f
	goto b
bg:
	eM = m.G1
	eN = m.Env.Py_EnterRecursiveCall(m, eM+11065)
	a = m.M
	if eN != 0 {
		goto ak
	}
	cE = m.T0[cB].(func(*base.Module, int32, int32, int32) int32)(m, d, cA, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if cE != 0 {
		D = cE
		goto x
	}
	eO = m.Env.PyErr_Occurred(m)
	a = m.M
	if eO != 0 {
		goto ak
	}
	eP = m.G1
	eQ = m.G19
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	m.Env.PyErr_SetString(m, eR, eP+43629)
	a = m.M
ak:
	D = 0
	goto x
bb:
	cC = *(*int32)(unsafe.Add(a, uint32(e)))
	if cC <= 1073741823 {
		goto bh
	}
	p = 0
	ai = 932
	goto r
bc:
	ew = m.Env.PyObject_GetAttr(m, c, b5)
	a = m.M
	k = ew
	goto bd
be:
	b8 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < b8 {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = b8 + 1
bi:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = Y
	ex = m.G1
	ey = *(*int32)(unsafe.Add(a, uint32(ex)+uint32(_consts[269])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = k
	f = m.Env.PyObject_VectorcallMethod(m, ey, b+72, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = f
	b9 = *(*int32)(unsafe.Add(a, uint32(k)))
	if b9 < 1073741824 {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
y:
	aI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aI
	if f == aI {
		p = aI
		ai = b7
		goto r
	}
	cd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cd
	ez = m.G1
	ce = *(*int32)(unsafe.Add(a, uint32(ez)+uint32(_consts[266])))
	eA = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cf = *(*int32)(unsafe.Add(a, uint32(eA)+72))
	if cf == cd {
		goto bk
	}
	eB = m.T0[cf].(func(*base.Module, int32, int32) int32)(m, c, ce)
	a = m.M
	i = eB
bl:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = i
	cg = 934
	if i != 0 {
		goto bm
	}
	s = f
	l = 0
	t = cg
	goto a
bj:
	aH = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aH
	if aH == 0 {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	cb = aH
bo:
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cc
	if cc != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	goto y
bn:
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	ca = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ca {
		goto y
	}
	cb = ca
	goto bo
bk:
	eC = m.Env.PyObject_GetAttr(m, c, ce)
	a = m.M
	i = eC
	goto bl
bm:
	ch = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ch {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = ch + 1
bp:
	ci = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ci
	eD = m.G1
	eE = *(*int32)(unsafe.Add(a, uint32(eD)+uint32(_consts[270])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = i
	r = m.Env.PyObject_VectorcallMethod(m, eE, b+72, int32(-2147483647), ci)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = r
	cj = *(*int32)(unsafe.Add(a, uint32(i)))
	if cj < 1073741824 {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
z:
	aK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aK
	if r == aK {
		s = f
		l = aK
		t = cg
		goto a
	}
	eF = m.G1
	cn = *(*int32)(unsafe.Add(a, uint32(eF)+uint32(_consts[267])))
	eG = *(*int32)(unsafe.Add(a, uint32(c)+4))
	co = *(*int32)(unsafe.Add(a, uint32(eG)+76))
	if co == 0 {
		goto br
	}
	eH = m.T0[co].(func(*base.Module, int32, int32, int32) int32)(m, c, cn, r)
	a = m.M
	cp = eH
bs:
	if 0 <= cp {
		goto bt
	}
	cJ = f
	ag = r
	cK = 934
	goto Z
bq:
	aJ = cj + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aJ
	if aJ == 0 {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	cl = aJ
bv:
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cm
	if cm != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto z
bu:
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	ck = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ck {
		goto z
	}
	cl = ck
	goto bv
br:
	eI = m.Env.PyObject_SetAttr(m, c, cn, r)
	a = m.M
	cp = eI
	goto bs
bt:
	cq = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cq {
		goto al
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cr
	if cr != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
al:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	cs = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cs {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = cs + 1
bw:
	ct = *(*int32)(unsafe.Add(a, uint32(N)+92))
	af = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = ae
	if af == 0 {
		goto A
	}
	cu = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < cu {
		goto A
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = cv
	if cv != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
A:
	if g == 0 {
		goto B
	}
	cw = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cw {
		goto B
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cx
	if cx != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
B:
	if h == 0 {
		goto C
	}
	cy = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cy {
		goto C
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cz
	if cz != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
C:
	eJ = m.G1
	cA = *(*int32)(unsafe.Add(a, uint32(eJ)+uint32(_consts[271])))
	eK = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cB = *(*int32)(unsafe.Add(a, uint32(eK)+64))
	if cB != 0 {
		goto bg
	}
	eL = m.Env.PyObject_Call(m, d, cA, int32(0))
	a = m.M
	D = eL
	goto x
bh:
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cD
	if cD != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
bx:
	s = 0
	l = e
	t = 932
	goto a
bf:
	cH = *(*int32)(unsafe.Add(a, uint32(D)))
	if !(cH <= 1073741823) {
		J = f
		K = f
		goto l
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = cI
	if cI != 0 {
		J = f
		K = f
		goto l
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	J = f
	K = f
	goto l
aY:
	if E == 0 {
		goto D
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < c8 {
		goto D
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = c9
	if c9 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
D:
	da = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = da
	if q == da {
		goto E
	}
	db = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < db {
		goto E
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = dc
	if dc != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
E:
	dd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = dd
	if F == dd {
		goto F
	}
	de = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < de {
		goto F
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = df
	if df != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
F:
	dg = *(*int32)(unsafe.Add(a, uint32(N)+92))
	al = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = ae
	dh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = dh
	if al == dh {
		goto G
	}
	di = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < di {
		goto G
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = dj
	if dj != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
G:
	if g == 0 {
		goto H
	}
	dk = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dk {
		goto H
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dl
	if dl != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
H:
	if h == 0 {
		goto I
	}
	dm = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dm {
		goto I
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = dn
	if dn != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
I:
	do = m.G5
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	if dp <= 1073741823 {
		goto aG
	}
	ao = p
	ap = do
	goto N
aV:
	eU = m.G1
	eV = m.Env.Py_EnterRecursiveCall(m, eU+11065)
	a = m.M
	if eV != 0 {
		goto am
	}
	cU = m.T0[cT].(func(*base.Module, int32, int32, int32) int32)(m, d, G, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if cU != 0 {
		n = cU
		goto U
	}
	eW = m.Env.PyErr_Occurred(m)
	a = m.M
	if eW != 0 {
		goto am
	}
	eX = m.G1
	eY = m.G19
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	m.Env.PyErr_SetString(m, eZ, eX+43629)
	a = m.M
am:
	n = 0
	goto U
aW:
	e4 = m.Env.PyObject_IsTrue(m, n)
	a = m.M
	aL = e4
	goto aX
}
func Fn11965(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aB, b, J, aC, q, K, z, L, A, N, aD, aE, B, O, C, P int32
	var r, aF, aG, aH, aI, aJ, Q, D, E, R, aK, S, T, F, i, j int32
	var aL, aM, aN, aO, U, aP, c, aQ, aR, e, V, aS, W, X, s, aT int32
	var aU, Y, aV, Z, aW, aX, d, g, aY, G, aZ, aa, a0, a1, a2, a3 int32
	var k, t, ab, a4, a5, n, ac, ad, H, ae, af, a6, ag, ah, ai, f int32
	var aj, I, ak, a7, u, a8, v, a9, ba, al, bb, bc, bd, be, am, an int32
	var ao, ap, aq, ar, l, as, at, h, au, av, o, w, bf, bg, bh, x int32
	var aw, ax, y, ay, az, aA, p int32
	var bi int64
	_, _ = aH, bh
	aB = m.G0
	b = aB - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	J = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[272])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aC
	bi = *(*int64)(unsafe.Add(a, uint32(J)+uint32(_consts[273])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bi
	if l3 == 0 {
		goto j
	}
	q = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if q < 0 {
		goto c
	}
	if q == 0 {
		goto j
	}
	K = l1 + l2<<2
	switch l2 {
	case 0:
		goto t
	case 1:
		goto k
	case 2:
		goto u
	default:
	}
v:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = r + 63921
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r + 21920
	aF = m.G12
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	aH = m.Env.PyErr_Format(m, aG, r+104287, b)
	a = m.M
d:
	y = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if y == 0 {
		goto g
	}
	ay = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ay {
		goto g
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = az
	if az != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
g:
	aA = m.G1
	Fn11626(m, aA+63905, 1685, aA+2932)
	a = m.M
	p = 0
e:
	m.G0 = b + 80
	return p
c:
	x = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if x == 0 {
		goto d
	}
	aw = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aw {
		goto d
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = ax
	if ax != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = w + 63921
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = w + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = w + 21920
	bf = m.G12
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	bh = m.Env.PyErr_Format(m, bg, w+104287, b+32)
	a = m.M
	goto c
w:
	o = i + 2
	goto b
x:
	o = i + 3
	goto b
f:
	aP = m.G5
	c = *(*int32)(unsafe.Add(a, uint32(b)+76))
	aQ = m.G10
	aR = m.G9
	e = *(*int32)(unsafe.Add(a, uint32(b)+72))
	V = base.B2i32(c == aR) | (base.B2i32(c == aQ) | base.B2i32(c == aP))
	if V != 1 {
		goto y
	}
	aS = m.G9
	X = base.B2i32(c == aS)
z:
	if X == 0 {
		goto l
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(s)+87)))
	if aT&8 != 0 {
		goto l
	}
	aU = m.G1
	Y = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[274])))
	aV = *(*int32)(unsafe.Add(a, uint32(s)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(aV)+72))
	if Z == 0 {
		goto A
	}
	aW = m.T0[Z].(func(*base.Module, int32, int32) int32)(m, s, Y)
	a = m.M
	d = aW
B:
	g = 1688
	if d == 0 {
		f = g
		goto a
	}
	aY = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[275])))
	aZ = m.G5
	if G == aZ {
		goto C
	}
	aa = *(*int32)(unsafe.Add(a, uint32(d)+4))
	a0 = *(*int32)(unsafe.Add(a, uint32(aa)+84))
	a1 = m.G27
	if aa == a1 {
		goto m
	}
	if a0&268435456 == 0 {
		goto m
	}
C:
	a2 = m.Env.PyNumber_Remainder(m, G, d)
	a = m.M
	k = a2
D:
	t = *(*int32)(unsafe.Add(a, uint32(d)))
	if k == 0 {
		goto E
	}
	if 1073741823 < t {
		goto n
	}
	ab = t + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ab
	if ab != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
n:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = k
	a4 = m.G12
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	n = Fn11635(m, a5, b+60, -2147483647)
	a = m.M
	ac = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ac {
		goto o
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ad
	if ad != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
o:
	if n == 0 {
		f = g
		goto a
	}
	H = 0
	Fn11676(m, n, H, H, H)
	a = m.M
	ae = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ae {
		f = g
		goto a
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = af
	if af == 0 {
		ai = n
		goto p
	}
	f = g
a:
	aj = m.G1
	Fn11626(m, aj+63905, f, aj+2932)
	a = m.M
	I = 0
	if e == I {
		h = I
		goto h
	}
	l = I
i:
	as = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < as {
		h = l
		goto h
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = at
	if at != 0 {
		h = l
		goto h
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	h = l
h:
	if c == 0 {
		p = h
		goto e
	}
	au = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < au {
		p = h
		goto e
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = av
	if av != 0 {
		p = h
		goto e
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	p = h
	goto e
q:
	Q = (2 - l2) & 3
	if Q == 0 {
		F = l2
		goto F
	}
	D = l2
	E = b + 72 + l2<<2
	R = Q
G:
	aK = *(*int32)(unsafe.Add(a, uint32(E)))
	if aK == 0 {
		o = D
		goto b
	}
	S = D + 1
	T = R + -1
	if T != 0 {
		D = S
		E = E + 4
		R = T
		goto G
	}
	F = S
F:
	if uint32(l2+1) < 3 {
		goto f
	}
	i = F
	j = b + 72 + F<<2
H:
	aL = *(*int32)(unsafe.Add(a, uint32(j)))
	if aL == 0 {
		o = i
		goto b
	}
	aM = *(*int32)(unsafe.Add(a, uint32(j+4)))
	if aM != 0 {
		goto I
	}
	o = i + 1
	goto b
t:
	aI = m.G1
	aJ = Fn11780(m, l3, K, b+56, b+72, l2, q, aI+63921)
	a = m.M
	if aJ < 0 {
		goto c
	}
	goto q
j:
	if l2 != 2 {
		goto v
	}
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < O {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = O + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = B
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	P = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < P {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = P + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = C
	goto f
k:
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < N {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = N + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = A
	aD = m.G1
	aE = Fn11780(m, l3, K, b+56, b+72, l2, q, aD+63921)
	a = m.M
	if aE < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto q
u:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	L = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < L {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = L + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = z
	goto k
I:
	aN = *(*int32)(unsafe.Add(a, uint32(j+8)))
	if aN == 0 {
		goto w
	}
	aO = *(*int32)(unsafe.Add(a, uint32(j+12)))
	if aO == 0 {
		goto x
	}
	U = i + 4
	if U != 2 {
		i = U
		j = j + 16
		goto H
	}
	goto f
r:
	a7 = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[276])))
	a8 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	v = *(*int32)(unsafe.Add(a, uint32(a8)+76))
	if ak == 0 {
		goto N
	}
	if v == 0 {
		goto O
	}
	a9 = m.T0[v].(func(*base.Module, int32, int32, int32) int32)(m, e, u, c)
	a = m.M
	al = a9
P:
	if 0 <= al {
		goto s
	}
	aq = 1690
Q:
	ar = m.G1
	Fn11626(m, ar+63905, aq, ar+2932)
	a = m.M
	l = 0
	goto i
y:
	W = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if 0 <= W {
		X = W
		goto z
	}
	f = 1687
	goto a
p:
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
	f = g
	goto a
E:
	if 1073741823 < t {
		f = g
		goto a
	}
	ah = t + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ah
	if ah != 0 {
		f = g
		goto a
	}
	ai = d
	goto p
l:
	if V == 0 {
		goto R
	}
	a6 = m.G9
	ak = base.B2i32(c == a6)
	goto r
A:
	aX = m.Env.PyObject_GetAttr(m, s, Y)
	a = m.M
	d = aX
	goto B
m:
	a3 = m.Env.PyUnicode_Format(m, G, d)
	a = m.M
	k = a3
	goto D
R:
	ag = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if 0 <= ag {
		ak = ag
		goto r
	}
	f = 1689
	goto a
s:
	an = m.G5
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < ao {
		l = an
		goto i
	}
	ap = m.G5
	*(*int32)(unsafe.Add(a, uint32(ap))) = ao + 1
	l = ap
	goto i
N:
	if v == 0 {
		goto S
	}
	bb = m.G5
	bc = m.T0[v].(func(*base.Module, int32, int32, int32) int32)(m, e, u, bb)
	a = m.M
	am = bc
T:
	if 0 <= am {
		goto s
	}
	aq = 1692
	goto Q
O:
	ba = m.Env.PyObject_SetAttr(m, e, u, c)
	a = m.M
	al = ba
	goto P
S:
	bd = m.G5
	be = m.Env.PyObject_SetAttr(m, e, u, bd)
	a = m.M
	am = be
	goto T
}
func Fn12547(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bE, eb, b, ec, a3, a4, bF, ed, ee, F, aH, ef, eg, eh, aI, bG int32
	var f, aJ, bH, ei, ej, Y, aK, ek, el, em, bI, bJ, en, aL, eo, bK int32
	var ep, eq, a5, er, es, et, a6, bL, aj, eu, ev, aM, a7, ew, bM, bN int32
	var a8, aN, a9, ba, ak, bO, Z, bP, bQ, e, bb, bR, bS, bT, bU, ex int32
	var ey, al, c, bV, bW, am, G, ez, bc, bX, eA, eB, bY, eC, bZ, b0 int32
	var b1, eD, eE, eF, eG, eH, b2, eI, eJ, aa, ab, b3, b4, b5, b6, b7 int32
	var eK, eL, p, b8, b9, z, eM, ca, eN, bd, cb, eO, cc, be, cd, ce int32
	var bf, eP, eQ, eR, eS, eT, an, bg, cf, cg, eU, eV, eW, eX, ao, bh int32
	var ch, ci, eY, cj, ck, cl, eZ, aO, e0, e1, e2, e3, e4, cm, cn, e5 int32
	var e6, co, e7, g, cp, cq, bi, e8, e9, fa, fb, cr, q, A, fc, bj int32
	var H, fd, cs, bk, ct, bl, cu, fe, bm, s, t, cv, ff, fg, i, cw int32
	var cx, cy, fh, fi, d, cz, bn, cA, cB, cC, cD, cE, fj, fk, r, cF int32
	var cG, cH, fl, fm, fn, fo, cI, cJ, cK, cL, fp, fq, bo, cM, cN, fr int32
	var fs, ac, cO, cP, cQ, aP, cR, cS, cT, cU, cV, cW, cX, ap, aQ, aR int32
	var cY, cZ, j, k, c0, aS, c1, c2, ad, ae, c3, aT, c4, c5, c6, aU int32
	var ft, I, B, fu, c7, fv, fw, fx, fy, fz, bp, c8, bq, c9, fA, da int32
	var br, db, fB, fC, bs, fD, bt, dc, fE, J, C, fF, dd, fG, fH, fI int32
	var fJ, fK, bu, de, bv, df, fL, dg, bw, dh, fM, fN, bx, fO, fP, fQ int32
	var fR, fS, fT, aV, fU, by, fV, aq, di, dj, fW, fX, fY, dk, l, bz int32
	var fZ, dl, f0, f1, f2, f3, f4, f5, f6, f7, f8, f9, ga, aW, K, ar int32
	var gb, gc, as, dm, dn, gd, ge, bA, bB, do, dp, dq, dr, af, at, ds int32
	var dt, au, du, dv, dw, dx, dy, dz, av, dA, dB, dC, ag, ah, aw, ax int32
	var ay, az, aA, aB, aC, aD, aE, dD, aX, dE, dF, dG, dH, dI, dJ, aY int32
	var dK, dL, bC, dM, dN, ai, n, o, h, u, v, w, D, x, y, aZ int32
	var dO, dP, a0, dQ, dR, a1, dS, dT, dU, dV, dW, dX, dY, bD, L, N int32
	var O, P, Q, R, S, dZ, d0, T, E, U, V, W, X, d1, d2, d3 int32
	var d4, d5, d6, d7, d8, a2, d9, ea, aF, aG int32
	var gf int64
	_, _, _, _ = eh, em, eH, fb
	bE = 0
	eb = m.G0
	b = eb - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bE
	ec = m.G1
	gf = *(*int64)(unsafe.Add(a, uint32(ec)+uint32(_consts[277])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = gf
	if l3 == bE {
		goto I
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if a3 < 0 {
		goto e
	}
	if a3 == 0 {
		goto I
	}
	switch l2 {
	case 0:
		goto J
	case 1:
		goto aq
	default:
	}
ar:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	aK = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aK + 69065
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aK + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aK + 104833
	ek = m.G12
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	em = m.Env.PyErr_Format(m, el, aK+104287, b+32)
	a = m.M
e:
	dM = m.G1
	Fn12457(m, dM+69048, 4, dM+1960)
	a = m.M
	aF = 0
	aG = b
h:
	m.G0 = aG + 112
	return aF
i:
	if U == 0 {
		goto p
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < d1 {
		goto p
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = d2
	if d2 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
p:
	if X == 0 {
		goto q
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < d3 {
		goto q
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = d4
	if d4 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
q:
	if W == 0 {
		goto r
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < d5 {
		goto r
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = d6
	if d6 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
r:
	if V == 0 {
		goto s
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < d7 {
		goto s
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = d8
	if d8 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
s:
	a2 = *(*int32)(unsafe.Add(a, uint32(E)+84))
	if a2 == 0 {
		aF = T
		aG = E
		goto h
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < d9 {
		aF = T
		aG = E
		goto h
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = ea
	if ea != 0 {
		aF = T
		aG = E
		goto h
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
	aF = T
	aG = E
	goto h
f:
	dZ = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < dZ {
		T = L
		E = N
		U = P
		V = Q
		W = R
		X = S
		goto i
	}
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = d0
	if d0 != 0 {
		T = L
		E = N
		U = P
		V = Q
		W = R
		X = S
		goto i
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	T = L
	E = N
	U = P
	V = Q
	W = R
	X = S
	goto i
c:
	aZ = *(*int32)(unsafe.Add(a, uint32(h)+108))
	if aZ == 0 {
		goto t
	}
	dO = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < dO {
		goto t
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = dP
	if dP != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
t:
	a0 = *(*int32)(unsafe.Add(a, uint32(h)+104))
	if a0 == 0 {
		goto u
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < dQ {
		goto u
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = dR
	if dR != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
u:
	a1 = *(*int32)(unsafe.Add(a, uint32(h)+100))
	if a1 == 0 {
		goto v
	}
	dS = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < dS {
		goto v
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = dT
	if dT != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
v:
	if o == 0 {
		goto w
	}
	dU = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < dU {
		goto w
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = dV
	if dV != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
w:
	if n == 0 {
		goto x
	}
	dW = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < dW {
		goto x
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = dX
	if dX != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
x:
	dY = m.G1
	Fn12457(m, dY+69048, D, dY+1960)
	a = m.M
	bD = 0
	if u == bD {
		T = bD
		E = h
		U = v
		V = w
		W = x
		X = y
		goto i
	}
	L = bD
	N = h
	O = u
	P = v
	Q = w
	R = x
	S = y
	goto f
K:
	ai = 0
	n = ai
	o = ai
	h = b
	u = ai
	v = ai
	w = dN
	D = 5
	x = ai
	y = ai
	goto c
as:
	en = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(en)+uint32(_consts[278])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = Y
	eo = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	bK = *(*int32)(unsafe.Add(a, uint32(eo)+72))
	if bK == 0 {
		goto at
	}
	ep = m.T0[bK].(func(*base.Module, int32, int32) int32)(m, Y, aL)
	a = m.M
	a5 = ep
au:
	if a5 != 0 {
		ak = a5
		goto av
	}
	er = m.G4
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	et = m.Env.PyErr_ExceptionMatches(m, es)
	a = m.M
	if et == 0 {
		goto L
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	a6 = 0
	bL = m.Env.PyModule_GetName(m, Y)
	a = m.M
	if bL == a6 {
		goto M
	}
	aj = m.Env.PyUnicode_FromString(m, bL)
	a = m.M
	if aj == 0 {
		goto M
	}
	eu = m.G1
	ev = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[279])))
	aM = m.Env.PyUnicode_Concat(m, aj, ev)
	a = m.M
	if aM == 0 {
		bM = aj
		goto N
	}
	a7 = m.Env.PyUnicode_Concat(m, aM, aL)
	a = m.M
	if a7 != 0 {
		goto aw
	}
	a8 = aj
	aN = a6
	a9 = aM
	ba = 0
O:
	Fn12439(m, ba)
	a = m.M
	Fn12439(m, a9)
	a = m.M
	Fn12439(m, a8)
	a = m.M
	if aN == 0 {
		goto L
	}
	ak = aN
av:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ak
	bO = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < bO {
		e = ak
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = bO + 1
	Z = *(*int32)(unsafe.Add(a, uint32(b)+104))
	bP = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < bP {
		e = Z
		goto y
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = bQ
	if bQ != 0 {
		e = Z
		goto y
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
	e = Z
y:
	bb = *(*int32)(unsafe.Add(a, uint32(b)+108))
	bR = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < bR {
		goto P
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = bS
	if bS != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
P:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = f
	bT = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bT {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = bT + 1
ax:
	bU = m.G1
	ex = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[280])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ex
	ey = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[281])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = f
	al = 0
	c = m.Env.PyObject_VectorcallMethod(m, ey, b+88, int32(-2147483646), al)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = c
	bV = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bV {
		goto Q
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bW
	if bW != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	if c != 0 {
		goto ay
	}
	am = 0
	n = am
	o = am
	h = b
	u = e
	v = am
	w = al
	D = 7
	x = am
	y = am
	goto c
az:
	if F == 0 {
		goto e
	}
	bI = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bI {
		goto e
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bJ
	if bJ != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	goto e
z:
	aJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aJ
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aJ
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aJ
	bH = m.G1
	ei = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[278])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ei
	ej = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[282])))
	Y = Fn12449(m, ej, b+88, 1)
	a = m.M
	if Y != 0 {
		goto as
	}
	dN = aJ
	goto K
I:
	if l2 != 1 {
		goto ar
	}
	aI = *(*int32)(unsafe.Add(a, uint32(l1)))
	bG = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < bG {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = bG + 1
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aI
	f = aI
	goto z
J:
	ed = m.G1
	ee = Fn12548(m, l3, l1+l2<<2, b+88, b+84, l2, a3, ed+69065)
	a = m.M
	F = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if ee < 0 {
		goto az
	}
	if l2 != 0 {
		f = F
		goto z
	}
	if F != 0 {
		f = F
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(b+80))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 1
	aH = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aH + 69065
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aH + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aH + 104833
	ef = m.G12
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	eh = m.Env.PyErr_Format(m, eg, aH+104287, b+64)
	a = m.M
	goto e
aq:
	a4 = *(*int32)(unsafe.Add(a, uint32(l1)))
	bF = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < bF {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(a4))) = bF + 1
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = a4
	goto J
at:
	eq = m.Env.PyObject_GetAttr(m, Y, aL)
	a = m.M
	a5 = eq
	goto au
R:
	bC = 0
	n = bC
	o = dK
	h = b
	u = e
	v = c
	w = dL
	D = 8
	x = bC
	y = bC
	goto c
j:
	dK = 0
	dL = aY
	goto R
k:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	A = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	fc = *(*int32)(unsafe.Add(a, uint32(A)+92))
	bj = fc
aC:
	H = *(*int32)(unsafe.Add(a, uint32(bj)))
	if H == 0 {
		goto aD
	}
	fd = m.G5
	if H != fd {
		goto aE
	}
aD:
	cs = *(*int32)(unsafe.Add(a, uint32(bj)+4))
	if cs != 0 {
		bj = cs
		goto aC
	}
	bk = 0
	bm = bk
	s = bk
	t = bk
aF:
	cv = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cv {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = cv + 1
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = p
	ff = m.G1
	fg = *(*int32)(unsafe.Add(a, uint32(ff)+uint32(_consts[283])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = e
	i = m.Env.PyObject_VectorcallMethod(m, fg, b+88, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = i
	cw = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cw {
		goto S
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cx
	if cx != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
S:
	if i == 0 {
		goto aH
	}
	cy = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cy {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = cy + 1
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = q
	fh = m.G1
	fi = *(*int32)(unsafe.Add(a, uint32(fh)+uint32(_consts[284])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = i
	d = m.Env.PyObject_VectorcallMethod(m, fi, b+88, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = d
	cz = *(*int32)(unsafe.Add(a, uint32(i)))
	if cz < 1073741824 {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
A:
	if d != 0 {
		goto aK
	}
	j = 0
	k = 12
d:
	c0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = c0
	aS = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aS == c0 {
		ad = j
		ae = k
		goto l
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < c1 {
		ad = j
		ae = k
		goto l
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = c2
	if c2 != 0 {
		ad = j
		ae = k
		goto l
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
	ad = j
	ae = k
l:
	c3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = c3
	aT = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if aT == c3 {
		goto B
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < c4 {
		goto B
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = c5
	if c5 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
B:
	c6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = c6
	aU = *(*int32)(unsafe.Add(a, uint32(A)+88))
	ft = m.G3
	if aU == c6 {
		goto m
	}
	I = *(*int32)(unsafe.Add(a, uint32(aU)+4))
	B = *(*int32)(unsafe.Add(a, uint32(ft)))
	if I == B {
		goto b
	}
	fu = *(*int32)(unsafe.Add(a, uint32(B)+4))
	c7 = *(*int32)(unsafe.Add(a, uint32(fu)+84))
	if c7&67108864 == 0 {
		goto aL
	}
	fv = Fn12552(m, I, B)
	a = m.M
	bs = fv
T:
	if bs != 0 {
		goto b
	}
	fD = *(*int32)(unsafe.Add(a, uint32(A)+88))
	bt = fD
aM:
	if bt == 0 {
		goto m
	}
	dc = bt
aN:
	fE = m.G63
	J = *(*int32)(unsafe.Add(a, uint32(dc)+4))
	C = *(*int32)(unsafe.Add(a, uint32(fE)))
	if J == C {
		goto b
	}
	fF = *(*int32)(unsafe.Add(a, uint32(C)+4))
	dd = *(*int32)(unsafe.Add(a, uint32(fF)+84))
	if dd&67108864 == 0 {
		goto aO
	}
	fG = Fn12552(m, J, C)
	a = m.M
	bx = fG
U:
	if bx != 0 {
		goto b
	}
m:
	fO = m.G84
	fP = *(*int32)(unsafe.Add(a, uint32(fO)))
	fQ = Fn12553(m, A, fP)
	a = m.M
	if fQ != 0 {
		goto b
	}
	fR = m.G62
	fS = *(*int32)(unsafe.Add(a, uint32(fR)))
	fT = Fn12553(m, A, fS)
	a = m.M
	if fT == 0 {
		dC = ae
		goto V
	}
b:
	aV = m.G1
	Fn12457(m, aV+69048, ae, aV+1960)
	a = m.M
	Fn12554(m, A, b+104, b+108, b+100)
	a = m.M
	fU = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[285])))
	by = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[286])))
	fV = *(*int32)(unsafe.Add(a, uint32(by)+12))
	aq = m.Env.X_PyDict_GetItem_KnownHash(m, fU, by, fV)
	a = m.M
	if aq == 0 {
		goto aP
	}
	di = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < di {
		l = aq
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = di + 1
	l = aq
W:
	bz = *(*int32)(unsafe.Add(a, uint32(f)+4))
	fZ = m.G27
	if bz != fZ {
		goto aQ
	}
	dl = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dl {
		K = f
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = dl + 1
	K = f
X:
	ar = 29
	gb = m.G1
	gc = *(*int32)(unsafe.Add(a, uint32(gb)+uint32(_consts[287])))
	as = m.Env.PyUnicode_Concat(m, gc, K)
	a = m.M
	if as == 0 {
		aw = K
		ax = l
		ay = b
		az = e
		aA = c
		aB = ad
		aC = ar
		aD = q
		aE = p
		goto aR
	}
	dm = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < dm {
		goto Y
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = dn
	if dn != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
Y:
	gd = *(*int32)(unsafe.Add(a, uint32(l)+4))
	ge = m.G21
	if gd == ge {
		goto aS
	}
	af = 0
	at = l
	ds = b + 92
	dt = -2147483647
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = as
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = af
	au = Fn12464(m, at, ds, dt)
	a = m.M
	if af == 0 {
		goto C
	}
	du = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < du {
		goto C
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = dv
	if dv != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
C:
	dw = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < dw {
		goto Z
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = dx
	if dx != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
Z:
	dy = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < dy {
		goto aa
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = dz
	if dz != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
aa:
	if au == 0 {
		dC = ar
		goto V
	}
	av = 0
	Fn12491(m, au, av, av)
	a = m.M
	dA = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < dA {
		ag = av
		ah = ar
		goto g
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = dB
	if dB != 0 {
		ag = av
		ah = ar
		goto g
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
	ag = av
	ah = ar
g:
	aw = 0
	ax = ag
	ay = b
	az = e
	aA = c
	aB = ad
	aC = ah
	aD = q
	aE = p
aR:
	dD = *(*int32)(unsafe.Add(a, uint32(A)+92))
	aX = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(dD))) = bm
	if aX == 0 {
		goto D
	}
	dE = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < dE {
		goto D
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = dF
	if dF != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
D:
	if s == 0 {
		goto E
	}
	dG = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < dG {
		goto E
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = dH
	if dH != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
E:
	if t == 0 {
		n = aw
		o = ax
		h = ay
		u = az
		v = aA
		w = aB
		D = aC
		x = aD
		y = aE
		goto c
	}
	dI = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < dI {
		n = aw
		o = ax
		h = ay
		u = az
		v = aA
		w = aB
		D = aC
		x = aD
		y = aE
		goto c
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = dJ
	if dJ != 0 {
		n = aw
		o = ax
		h = ay
		u = az
		v = aA
		w = aB
		D = aC
		x = aD
		y = aE
		goto c
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	n = aw
	o = ax
	h = ay
	u = az
	v = aA
	w = aB
	D = aC
	x = aD
	y = aE
	goto c
L:
	*(*int32)(unsafe.Add(a, uint32(b))) = aL
	e8 = m.G1
	e9 = m.G3
	fa = *(*int32)(unsafe.Add(a, uint32(e9)))
	fb = m.Env.PyErr_Format(m, fa, e8+96126, b)
	a = m.M
	cr = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cr
	dN = cr
	goto K
N:
	bN = 0
	a8 = bM
	aN = a6
	a9 = bN
	ba = bN
	goto O
M:
	bM = 0
	goto N
aw:
	ew = m.Env.PyImport_GetModule(m, a7)
	a = m.M
	a8 = aj
	aN = ew
	a9 = aM
	ba = a7
	goto O
ay:
	G = m.Env.PyList_New(m, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = G
	if G == 0 {
		aY = al
		goto j
	}
	ez = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(ez)+uint32(_consts[288])))
	bX = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < bX {
		bY = bc
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(bc))) = bX + 1
	eA = m.G1
	eB = *(*int32)(unsafe.Add(a, uint32(eA)+uint32(_consts[288])))
	bY = eB
aU:
	eC = *(*int32)(unsafe.Add(a, uint32(G)+12))
	*(*int32)(unsafe.Add(a, uint32(eC))) = bY
	bZ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)+56))
	if b0 == 0 {
		goto aV
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)+4))
	if b1 != 0 {
		goto aW
	}
aV:
	eD = *(*int32)(unsafe.Add(a, uint32(bZ)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = eD
	eE = m.G1
	eF = m.G12
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	eH = m.Env.PyErr_Format(m, eG, eE+61493, b+16)
	a = m.M
	b2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = b2
	aY = b2
	goto j
aW:
	eI = m.G1
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)+uint32(_consts[289])))
	aa = m.T0[b1].(func(*base.Module, int32, int32) int32)(m, c, eJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aa
	if aa == 0 {
		aY = al
		goto j
	}
	ab = m.Env.PyNumber_Add(m, G, aa)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ab
	if ab == 0 {
		aY = al
		goto j
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < b3 {
		goto ab
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = b4
	if b4 != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
ab:
	b5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = b5
	b6 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < b6 {
		goto ac
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = b7
	if b7 != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
ac:
	eK = m.G1
	eL = *(*int32)(unsafe.Add(a, uint32(eK)+uint32(_consts[279])))
	p = m.Env.PyUnicode_Join(m, eL, ab)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = p
	if p == 0 {
		dK = b5
		dL = 0
		goto R
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < b8 {
		goto ad
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = b9
	if b9 != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = -1
	z = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eM = m.G32
	if z != eM {
		goto aX
	}
	ca = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ca == 0 {
		goto aY
	}
	eN = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bd = *(*int32)(unsafe.Add(a, uint32(eN+ca<<2+-4)))
	cb = *(*int32)(unsafe.Add(a, uint32(bd)))
	if cb < 1073741824 {
		ce = cb
		bf = bd
		goto ae
	}
	q = bd
	goto k
af:
	bi = 0
	n = bi
	o = bi
	h = b
	u = e
	v = c
	w = cp
	D = cq
	x = bi
	y = p
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = g
	if g != 0 {
		q = g
		goto k
	}
	cp = 0
	cq = 9
	goto af
aY:
	e7 = Fn12549(m, c, -1)
	a = m.M
	g = e7
	goto a
aZ:
	eQ = m.G11
	if z != eQ {
		goto a0
	}
	eR = m.G11
	eS = *(*int32)(unsafe.Add(a, uint32(eR)+56))
	eT = *(*int32)(unsafe.Add(a, uint32(eS)+4))
	an = m.Env.PyLong_FromSsize_t(m, int32(-1))
	a = m.M
	if an == 0 {
		goto F
	}
	bg = m.T0[eT].(func(*base.Module, int32, int32) int32)(m, c, an)
	a = m.M
	cf = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < cf {
		g = bg
		goto a
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = cg
	if cg != 0 {
		g = bg
		goto a
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
	g = bg
	goto a
a1:
	eP = Fn12549(m, c, -1)
	a = m.M
	g = eP
	goto a
ae:
	*(*int32)(unsafe.Add(a, uint32(bf))) = ce + 1
	q = bf
	goto k
aX:
	eO = m.G31
	if z != eO {
		goto aZ
	}
	cc = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if cc == 0 {
		goto a1
	}
	be = *(*int32)(unsafe.Add(a, uint32(c+cc<<2+12)))
	cd = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741824 <= cd {
		q = be
		goto k
	}
	ce = cd
	bf = be
	goto ae
F:
	co = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = co
	cp = co
	cq = 9
	goto af
a0:
	eU = m.G33
	if z != eU {
		goto a2
	}
	eV = m.G33
	eW = *(*int32)(unsafe.Add(a, uint32(eV)+56))
	eX = *(*int32)(unsafe.Add(a, uint32(eW)+4))
	ao = m.Env.PyLong_FromSsize_t(m, int32(-1))
	a = m.M
	if ao == 0 {
		goto F
	}
	bh = m.T0[eX].(func(*base.Module, int32, int32) int32)(m, c, ao)
	a = m.M
	ch = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < ch {
		g = bh
		goto a
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = ci
	if ci != 0 {
		g = bh
		goto a
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
	g = bh
	goto a
a2:
	eY = *(*int32)(unsafe.Add(a, uint32(z)+84))
	cj = eY & 96
	if cj == 32 {
		goto ag
	}
	ck = *(*int32)(unsafe.Add(a, uint32(z)+56))
	if ck == 0 {
		goto ag
	}
	cl = *(*int32)(unsafe.Add(a, uint32(ck)+4))
	if cl != 0 {
		eZ = Fn12550(m, c, cl, -1)
		a = m.M
		g = eZ
		goto a
	}
ag:
	aO = *(*int32)(unsafe.Add(a, uint32(z)+52))
	if aO == 0 {
		goto ah
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(aO)+12))
	if e0 == 0 {
		goto ah
	}
	e1 = Fn12551(m, c, aO, b+88)
	a = m.M
	if e1 == -1 {
		goto F
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(b)+88))
	e3 = *(*int32)(unsafe.Add(a, uint32(aO)+12))
	e4 = m.T0[e3].(func(*base.Module, int32, int32) int32)(m, c, e2)
	a = m.M
	g = e4
	goto a
ah:
	if cj != 32 {
		goto ai
	}
	cm = *(*int32)(unsafe.Add(a, uint32(z)+56))
	if cm == 0 {
		goto ai
	}
	cn = *(*int32)(unsafe.Add(a, uint32(cm)+4))
	if cn != 0 {
		e5 = Fn12550(m, c, cn, -1)
		a = m.M
		g = e5
		goto a
	}
ai:
	e6 = Fn12549(m, c, -1)
	a = m.M
	g = e6
	goto a
aE:
	ct = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ct {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = ct + 1
a3:
	bl = *(*int32)(unsafe.Add(a, uint32(H)+4))
	cu = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < cu {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(bl))) = cu + 1
a4:
	fe = m.Env.PyException_GetTraceback(m, H)
	a = m.M
	bm = H
	s = bl
	t = fe
	goto aF
aH:
	ap = 0
	aQ = 12
	aR = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aR == ap {
		j = ap
		k = aQ
		goto d
	}
	cY = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < cY {
		j = ap
		k = aQ
		goto d
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = cZ
	if cZ != 0 {
		j = ap
		k = aQ
		goto d
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
	j = ap
	k = aQ
	goto d
aJ:
	bn = cz + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bn
	if bn == 0 {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	cB = bn
a6:
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cC
	if cC != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto A
a5:
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	cA = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cA {
		goto A
	}
	cB = cA
	goto a6
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = d
	cD = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cD {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = cD + 1
a7:
	cE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cE
	fj = m.G1
	fk = *(*int32)(unsafe.Add(a, uint32(fj)+uint32(_consts[290])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = d
	r = m.Env.PyObject_VectorcallMethod(m, fk, b+88, int32(-2147483647), cE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = r
	cF = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cF {
		goto aj
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cG
	if cG != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aj:
	cH = 14
	if r == 0 {
		j = d
		k = cH
		goto d
	}
	fl = m.G9
	if r == fl {
		goto ak
	}
	fm = m.G10
	if r == fm {
		goto ak
	}
	fn = m.G5
	if r != fn {
		goto a8
	}
ak:
	fo = m.G9
	cJ = base.B2i32(r == fo)
a9:
	cK = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cK {
		goto al
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cL
	if cL != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
al:
	if cJ == 0 {
		goto ba
	}
	fp = m.G62
	fq = *(*int32)(unsafe.Add(a, uint32(fp)))
	bo = 0
	Fn12491(m, fq, bo, bo)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bo
	ad = d
	ae = 15
	goto l
a8:
	cI = m.Env.PyObject_IsTrue(m, r)
	a = m.M
	if cI < 0 {
		j = d
		k = cH
		goto d
	}
	cJ = cI
	goto a9
ba:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = d
	cM = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cM {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = cM + 1
bb:
	cN = m.G1
	fr = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[291])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = fr
	fs = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[292])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = d
	ac = m.Env.PyObject_VectorcallMethod(m, fs, b+88, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ac
	cO = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cO {
		goto am
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cP
	if cP != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
am:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	if ac == 0 {
		j = d
		k = 16
		goto d
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(A)+92))
	aP = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = bm
	cR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cR
	if aP == cR {
		goto G
	}
	cS = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < cS {
		goto G
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = cT
	if cT != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
G:
	if s == 0 {
		goto H
	}
	cU = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cU {
		goto H
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cV
	if cV != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
H:
	if t == 0 {
		L = ac
		N = b
		O = e
		P = c
		Q = d
		R = q
		S = p
		goto f
	}
	cW = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cW {
		L = ac
		N = b
		O = e
		P = c
		Q = d
		R = q
		S = p
		goto f
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cX
	if cX != 0 {
		L = ac
		N = b
		O = e
		P = c
		Q = d
		R = q
		S = p
		goto f
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	L = ac
	N = b
	O = e
	P = c
	Q = d
	R = q
	S = p
	goto f
V:
	ag = 0
	ah = dC
	goto g
aL:
	fw = *(*int32)(unsafe.Add(a, uint32(I)+4))
	fx = *(*int32)(unsafe.Add(a, uint32(fw)+84))
	if -1 < fx {
		goto n
	}
	if -1 < c7 {
		goto n
	}
	fy = *(*int32)(unsafe.Add(a, uint32(I)+84))
	if fy&1073741824 == 0 {
		goto n
	}
	fz = int32(*(*uint8)(unsafe.Add(a, uint32(B)+87)))
	if fz&64 == 0 {
		goto n
	}
	bp = *(*int32)(unsafe.Add(a, uint32(I)+172))
	if bp == 0 {
		goto bc
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(bp)+8))
	if c8 < 1 {
		dc = aU
		goto aN
	}
	bq = bp + 16
	c9 = c8
bd:
	fA = *(*int32)(unsafe.Add(a, uint32(bq)))
	if fA == B {
		goto b
	}
	da = c9 + -1
	if da == 0 {
		bt = aU
		goto aM
	}
	bq = bq + 4
	c9 = da
	goto bd
n:
	fC = m.Env.PyErr_GivenExceptionMatches(m, I, B)
	a = m.M
	bs = fC
	goto T
bc:
	br = I
be:
	if br == 0 {
		goto bf
	}
	db = *(*int32)(unsafe.Add(a, uint32(br)+128))
	if db == B {
		goto b
	}
	br = db
	goto be
bf:
	fB = m.G18
	bs = base.B2i32(B == fB)
	goto T
aO:
	fH = *(*int32)(unsafe.Add(a, uint32(J)+4))
	fI = *(*int32)(unsafe.Add(a, uint32(fH)+84))
	if -1 < fI {
		goto o
	}
	if -1 < dd {
		goto o
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(J)+84))
	if fJ&1073741824 == 0 {
		goto o
	}
	fK = int32(*(*uint8)(unsafe.Add(a, uint32(C)+87)))
	if fK&64 == 0 {
		goto o
	}
	bu = *(*int32)(unsafe.Add(a, uint32(J)+172))
	if bu == 0 {
		goto bg
	}
	de = *(*int32)(unsafe.Add(a, uint32(bu)+8))
	if de < 1 {
		goto m
	}
	bv = bu + 16
	df = de
bh:
	fL = *(*int32)(unsafe.Add(a, uint32(bv)))
	if fL == C {
		goto b
	}
	dg = df + -1
	if dg == 0 {
		goto m
	}
	bv = bv + 4
	df = dg
	goto bh
o:
	fN = m.Env.PyErr_GivenExceptionMatches(m, J, C)
	a = m.M
	bx = fN
	goto U
bg:
	bw = J
bi:
	if bw == 0 {
		goto bj
	}
	dh = *(*int32)(unsafe.Add(a, uint32(bw)+128))
	if dh == C {
		goto b
	}
	bw = dh
	goto bi
bj:
	fM = m.G18
	bx = base.B2i32(C == fM)
	goto U
an:
	ag = 0
	ah = 29
	goto g
aP:
	dj = m.Env.PyErr_Occurred(m)
	a = m.M
	if dj == 0 {
		goto bk
	}
	fW = m.G16
	fX = *(*int32)(unsafe.Add(a, uint32(fW)))
	fY = m.Env.PyErr_GivenExceptionMatches(m, dj, fX)
	a = m.M
	if fY == 0 {
		goto an
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bk:
	dk = Fn12482(m, by)
	a = m.M
	if dk == 0 {
		goto an
	}
	l = dk
	goto W
aQ:
	f0 = m.G28
	if bz != f0 {
		goto bl
	}
	f1 = m.G28
	f2 = *(*int32)(unsafe.Add(a, uint32(f1)+44))
	f3 = m.T0[f2].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	aW = f3
ao:
	if aW != 0 {
		K = aW
		goto X
	}
	ag = l
	ah = 29
	goto g
bl:
	f4 = m.G29
	if bz == f4 {
		f5 = m.G29
		f6 = *(*int32)(unsafe.Add(a, uint32(f5)+44))
		f7 = m.T0[f6].(func(*base.Module, int32) int32)(m, f)
		a = m.M
		aW = f7
		goto ao
	}
	f8 = m.G1
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)+uint32(_consts[293])))
	ga = m.Env.PyObject_Format(m, f, f9)
	a = m.M
	aW = ga
	goto ao
aS:
	bA = *(*int32)(unsafe.Add(a, uint32(l)+8))
	bB = *(*int32)(unsafe.Add(a, uint32(l)+12))
	do = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < do {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(bB))) = do + 1
bm:
	dp = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < dp {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(bA))) = dp + 1
bn:
	dq = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < dq {
		goto ap
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = dr
	if dr != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
ap:
	af = bB
	at = bA
	ds = b + 88
	dt = 2
	goto aT
}
