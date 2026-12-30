//go:build !arm64 && !amd64

package p28

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p27"
	"unsafe"
)

func Fn480(m *base.Module, l0 int32) int32 {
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
	Fn496(m, a0+50370, d, a0+2346)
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
	m.Env.PyErr_SetString(m, dO, dM+98603)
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
	a7 = m.Env.PyImport_AddModuleRef(m, a6+15224)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[2]))) = a7
	if a7 == 0 {
		c = az
		d = 1
		goto a
	}
	a8 = m.G1
	a9 = m.Env.PyImport_AddModuleRef(m, a8+54893)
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
	dR = m.Env.PyObject_SetAttrString(m, dP, aA+80526, dQ)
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
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aC + 50375
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aC + 43845
	bc = b + 48
	dT = m.Env.PyOS_snprintf(m, bc, int32(200), aC+65154, b+bb)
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
	bi = m.Env.PyBytes_FromStringAndSize(m, bh+100125, bg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[5]))) = bi
	if bi == 0 {
		c = bg
		d = 1
		goto a
	}
	aE = 0
	bj = m.G1
	bk = m.Env.PyUnicode_FromStringAndSize(m, bj+100125, aE)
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
	dW = int32(*(*uint8)(unsafe.Add(a, uint32(bl+107680+aj))))
	bm = dW & 63
	bn = 0
	ak = m.Env.PyUnicode_DecodeUTF8(m, bl+107968+aG, bm, bn)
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
	br = bq + 107968 + bo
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
	d1 = *(*int32)(unsafe.Add(a, uint32(d0+836884+aJ)))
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
	bx = Fn481(m, 0, bw+655696, W)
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
	*(*int32)(unsafe.Add(a, uint32(dY+836884+aj+108))) = al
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
	ef = m.Env.PyDict_GetItemString(m, aL, ee+50375)
	a = m.M
	if ef != 0 {
		goto af
	}
	bB = m.G1
	eg = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[0])))
	eh = m.Env.PyDict_SetItemString(m, aL, bB+50375, eg)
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
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[16]))) = z + 837264
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[17]))) = z + 837220
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[18]))) = z + 837180
	ei = Fn482(m)
	a = m.M
	if ei < 0 {
		goto d
	}
	ej = Fn483(m)
	a = m.M
	if ej < 0 {
		goto d
	}
	ek = Fn484(m)
	a = m.M
	if ek < 0 {
		goto d
	}
	el = Fn485(m)
	a = m.M
	if el < 0 {
		goto d
	}
	an = 0
	em = m.G1
	en = *(*int32)(unsafe.Add(a, uint32(em)+uint32(_consts[19])))
	K = Fn486(m, en, an, an)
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
	L = Fn486(m, es, ao, ao)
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
	E = Fn486(m, ex, b+48, bJ)
	a = m.M
	if E == 0 {
		c = bJ
		d = 3
		goto a
	}
	bK = 3
	ey = m.G1
	bL = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[21])))
	N = Fn487(m, E, bL)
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
	F = Fn486(m, eD, b+48, aN)
	a = m.M
	if F == 0 {
		c = aN
		d = 4
		goto a
	}
	bS = 4
	eE = m.G1
	bT = *(*int32)(unsafe.Add(a, uint32(eE)+uint32(_consts[23])))
	O = Fn487(m, F, bT)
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
	u = Fn486(m, eJ, b+48, 3)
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
	Q = Fn487(m, u, b1)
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
	R = Fn487(m, u, b0)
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
	S = Fn487(m, u, bZ)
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
	G = Fn486(m, eU, b+48, X)
	a = m.M
	if G == 0 {
		c = X
		d = 7
		goto a
	}
	ce = 7
	eV = m.G1
	cf = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[29])))
	T = Fn487(m, G, cf)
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
	U = Fn488(m, e0)
	a = m.M
	if U == 0 {
		c = X
		d = 10
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = U
	e1 = m.G14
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
	o = Fn489(m, l)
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
	y = Fn490(m, o)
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
	n = Fn491(m, y, o, cs, cs, e2)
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
	e4 = m.Env.PyDict_SetItemString(m, n, e3+80962, l)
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
	H = Fn492(m, y, fg, o, n)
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
	p = Fn493(m, Y+655664, fG, fH, fI, fJ)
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
	C = Fn488(m, fO)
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
	*(*int32)(unsafe.Add(a, uint32(p)+72)) = fU + 143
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
	q = Fn493(m, ab+655680, gj, gk, gl, gm)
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
	D = Fn488(m, gs)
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
	*(*int32)(unsafe.Add(a, uint32(q)+72)) = gy + 144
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
	m.Env.PyErr_SetString(m, gM, gK+50370)
	a = m.M
	goto f
T:
	dJ = 0
	goto U
}
func Fn637(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	c = m.T0[b].(func(*base.Module, int32, int32) int32)(m, l0, 0)
	a = m.M
	return c
}
func Fn2999(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var rz, c, rA, gO, rB, gP, rC, rD, P, rE, gQ, rF, gR, rG, rH, n int32
	var gS, gT, rI, gU, rJ, gV, rK, rL, T, gW, rM, fi, rN, bL, gX, gY int32
	var rO, rP, rQ, gZ, Y, rR, g0, rS, g1, rT, rU, a7, U, rV, rW, fj int32
	var fk, g2, g3, g4, g5, a8, bM, g6, g7, rX, rY, g8, f, g9, ha, hb int32
	var hc, hd, he, hf, hg, hh, rZ, r0, hi, a9, hj, hk, hl, hm, r1, r2 int32
	var hn, ba, ho, hp, hq, hr, r3, r4, hs, bb, ht, hu, hv, hw, r5, r6 int32
	var bc, bd, hx, hy, r7, hz, r8, fl, r9, bN, hA, hB, sa, sb, sc, sd int32
	var se, hC, fm, sf, hD, sg, hE, sh, j, si, hF, sj, fn, sk, bO, hG int32
	var hH, sl, sm, sn, so, sp, hI, fo, sq, hJ, sr, hK, ss, d, st, hL int32
	var su, fp, sv, bP, hM, hN, sw, sx, sy, sz, sA, hO, fq, sB, hP, sC int32
	var hQ, sD, k, sE, hR, sF, fr, sG, bQ, hS, hT, sH, sI, sJ, sK, sL int32
	var hU, fs, sM, hV, sN, hW, sO, l, sP, ft, hX, sQ, sR, dO, sS, fu int32
	var hY, sT, sU, fv, hZ, h0, fw, be, aD, sV, sW, sX, dP, fx, fy, b int32
	var g, e, p, af, h, i, h1, h2, h3, h4, h5, sY, sZ, s0, s1, q int32
	var fz, h6, h7, h8, s2, fA, s3, bR, h9, ia, s4, s5, s6, ib, s7, ic int32
	var s8, id, s9, ta, ie, ig, tb, ih, tc, ii, td, te, ij, ik, il, aE int32
	var im, in, io, tf, ip, tg, fB, th, bS, iq, ir, ti, tj, tk, is, aF int32
	var it, iu, iv, iw, tl, tm, tn, to, ix, iy, iz, tp, tq, bT, bU, iA int32
	var iB, fC, fD, iC, iD, at, dQ, dR, aG, fE, dS, iE, iF, iG, iH, fF int32
	var iI, iJ, iK, tr, ts, iL, fG, tt, iM, iN, tu, tv, tw, tx, ty, tz int32
	var tA, tB, tC, fH, tD, bV, iO, iP, tE, tF, tG, iQ, aH, iR, iS, iT int32
	var iU, iV, iW, tH, tI, G, iX, iY, dT, iZ, i0, tJ, i1, i2, tK, tL int32
	var tM, tN, tO, i3, i4, tP, fI, tQ, bW, i5, i6, tR, tS, tT, i7, aI int32
	var i8, i9, ja, jb, fJ, jc, jd, je, tU, tV, jf, jg, jh, ji, jj, o int32
	var tW, jk, jl, tX, tY, tZ, t0, jm, t1, jn, t2, t3, t4, ag, t5, jo int32
	var jp, t6, t7, au, jq, t8, t9, jr, ua, ub, js, jt, ju, jv, jw, Z int32
	var jx, jy, jz, jA, uc, jB, ud, jC, ue, uf, X, jD, jE, ug, uh, dU int32
	var jF, fK, jG, jH, jI, jJ, jK, jL, ui, uj, av, uk, ul, fL, fM, jM int32
	var jN, jO, jP, dV, bf, jQ, jR, um, aJ, jS, bX, jT, jU, jV, jW, jX int32
	var jY, jZ, j0, j1, j2, j3, j4, j5, un, fN, j6, j7, j8, uo, up, bY int32
	var bZ, j9, ka, fO, fP, kb, kc, aw, dW, dX, aK, kd, dY, ke, kf, kg int32
	var kh, ki, kj, kk, uq, ur, b0, b1, kl, km, fQ, fR, kn, ko, ax, dZ int32
	var d0, aL, fS, d1, kp, kq, kr, ks, kt, ku, kv, kw, us, ut, bg, fT int32
	var kx, ky, kz, uu, uv, uw, ux, uy, uz, uA, uB, kA, kB, kC, uC, uD int32
	var b2, b3, kD, kE, fU, fV, kF, kG, ay, d2, d3, aM, kH, d4, kI, kJ int32
	var kK, kL, kM, kN, kO, kP, kQ, kR, kS, uE, bh, aN, fW, fX, kT, kU int32
	var kV, kW, uF, uG, bi, fY, kX, kY, kZ, uH, uI, uJ, uK, uL, uM, uN int32
	var uO, k0, k1, uP, bj, ah, k2, k3, k4, k5, uQ, uR, uS, uT, ai, k6 int32
	var k7, k8, uU, fZ, uV, b4, k9, la, uW, uX, uY, lb, aO, lc, ld, le int32
	var lf, lg, lh, li, uZ, u0, b5, b6, lj, lk, f0, f1, ll, lm, az, d5 int32
	var d6, aP, f2, d7, ln, lo, lp, lq, lr, ls, lt, lu, lv, lw, lx, u1 int32
	var f3, u2, b7, ly, lz, u3, u4, u5, lA, b8, lB, lC, lD, u6, u7, lE int32
	var f4, u8, lF, lG, u9, va, vb, vc, vd, ve, vf, vg, lH, lI, vh, aa int32
	var lJ, lK, lL, lM, vi, f5, vj, b9, lN, lO, vk, vl, vm, lP, ca, lQ int32
	var lR, lS, f6, lT, lU, vn, vo, cb, lV, lW, lX, lY, lZ, l3, vp, vq int32
	var cc, l4, l5, l6, l7, l8, H, vr, l9, ma, vs, vt, vu, vv, vw, mb int32
	var f7, f8, mc, md, vx, vy, cd, ce, me, mf, f9, ga, mg, mh, aA, aQ int32
	var d8, d9, mi, ea, mj, mk, ml, mm, mn, mo, mp, mq, mr, ms, vz, gb int32
	var vA, cf, mt, mu, vB, vC, vD, mv, cg, mw, mx, my, mz, vE, eb, mA int32
	var vF, vG, vH, vI, mB, vJ, mC, mD, vK, vL, vM, vN, vO, mE, gc, gd int32
	var vP, vQ, ab, vR, mF, vS, vT, bk, vU, vV, bl, mG, mH, vW, vX, ge int32
	var gf, mI, mJ, mK, mL, ec, bm, mM, mN, vY, aR, mO, ch, mP, mQ, mR int32
	var mS, mT, mU, gg, mV, mW, mX, mY, mZ, m0, m1, vZ, v0, ci, cj, m2 int32
	var m3, gh, gi, m4, m5, aB, ed, ee, aS, m6, ef, m7, m8, m9, na, nb int32
	var nc, nd, ne, nf, gj, ng, nh, ni, v1, v2, ck, cl, nj, nk, gk, gl int32
	var nl, nm, aT, cm, eg, eh, ei, nn, no, np, nq, nr, v3, v4, cn, co int32
	var ns, nt, gm, gn, nu, nv, aC, ej, ek, aU, gp, el, nw, nx, ny, nz int32
	var gq, nA, nB, nC, v5, v6, nD, gr, v7, nE, nF, v8, v9, wa, wb, wc int32
	var wd, we, wf, nG, nH, nI, wg, wh, cp, cq, nJ, nK, gs, gt, nL, nM int32
	var aV, cr, em, en, eo, nN, nO, nP, nQ, nR, nS, nT, nU, nV, wi, ac int32
	var nW, nX, nY, wj, gu, wk, cs, nZ, n0, wl, wm, wn, n1, ct, n2, n3 int32
	var Q, R, S, gv, ad, n4, n5, n6, wo, gw, wp, cu, n7, n8, wq, wr int32
	var ws, n9, cv, oa, ob, wt, oc, wu, od, wv, oe, of, og, oh, oi, oj int32
	var ww, wx, aj, wy, gx, wz, ok, wA, wB, wC, wD, aW, ol, wE, wF, gy int32
	var gz, om, on, oo, op, ep, bn, oq, or, wG, aX, os, cw, ot, ou, ov int32
	var ow, ox, oy, gA, oz, oA, oB, gB, gC, gD, gE, gF, gG, oC, oD, oE int32
	var gH, wH, oF, wI, oG, oH, oI, oJ, wJ, oK, wK, oL, wL, gI, wM, cx int32
	var oM, oN, wN, wO, wP, wQ, wR, oO, ak, wS, oP, wT, oQ, wU, wV, ae int32
	var wW, oR, oS, oT, wX, wY, bo, gJ, oU, oV, oW, wZ, w0, w1, w2, w3 int32
	var w4, w5, w6, oX, oY, w7, bp, w8, cy, cz, cA, cB, cC, oZ, o0, o1 int32
	var o2, o3, o4, bq, br, bs, bt, bu, bv, bw, o5, o6, o7, bx, w9, xa int32
	var gK, gL, o8, o9, pa, pb, cD, by, pc, pd, pe, V, pf, pg, ph, pi int32
	var pj, pk, pl, xb, pm, pn, po, xc, pp, pq, xd, xe, W, pr, ps, xf int32
	var pt, xg, xh, pu, gM, xi, pv, pw, xj, xk, xl, xm, xn, xo, xp, xq int32
	var px, py, xr, al, xs, pz, pA, pB, xt, pC, pD, am, an, ao, ap, aq int32
	var ar, as, J, K, L, N, O, I, pE, xu, xv, bz, gN, pF, pG, pH int32
	var xw, xx, xy, xz, xA, xB, xC, xD, pI, pJ, xE, bA, cE, pK, pL, pM int32
	var pN, pO, eq, er, es, et, eu, ev, ew, pP, cF, cG, cH, cI, cJ, cK int32
	var cL, cM, cN, pQ, pR, pS, pT, pU, pV, pW, pX, pY, pZ, p0, p1, p2 int32
	var aY, aZ, a0, a1, a2, a3, a4, a5, a6, ex, ey, ez, eA, eB, eC, eD int32
	var eE, eF, eG, eH, eI, eJ, eK, eL, eM, eN, p3, p4, cO, cP, cQ, cR int32
	var cS, cT, cU, cV, cW, cX, cY, cZ, c0, c1, c2, c3, c4, c5, c6, c7 int32
	var c8, c9, da, db, dc, dd, de, df, dg, dh, di, dj, p5, p6, dk, dl int32
	var dm, dn, do, dp, dq, dr, ds, dt, du, dv, dw, dx, dy, eO, eP, eQ int32
	var eR, eS, eT, eU, eV, eW, eX, eY, eZ, e0, e1, e2, p7, p8, e3, e4 int32
	var e5, e6, e7, e8, e9, fa, fb, fc, fd, fe, ff, fg, fh, p9, qa, qb int32
	var qc, qd, qe, qf, qg, qh, qi, qj, qk, ql, qm, qn, qo, qp, qq, qr int32
	var qs, qt, qu, qv, qw, qx, qy, qz, qA, qB, qC, qD, qE, qF, qG, qH int32
	var qI, qJ, qK, qL, qM, qN, qO, bB, bC, bD, bE, bF, bG, bH, bI, bJ int32
	var bK, dz, r, s, t, u, v, w, x, y, z, A, B, C, D, E int32
	var F, qP, dA, dB, qQ, dC, dD, dE, dF, dG, dH, dI, dJ, dK, dL, dM int32
	var dN, qR, qS, qT, qU, qV, qW, qX, qY, qZ, q0, q1, q2, q3, q4, q5 int32
	var q6, q7, q8, q9, ra, rb, rc, rd, re, rf, rg, rh, ri int32
	var xF, xG, rj, rk, xH, xI, rl, rm, xJ, xK, rn, ro, xL, xM, rp, rq int64
	var xN, xO, rr, rs, xP, xQ, rt, ru, xR, xS, rv, rw, xT, xU, rx, ry int64
	var xV, xW, xX, xY, xZ, x0, x1, x2, x3, x4, x5, x6, x7 float64
	rz = m.G0
	c = rz - 32
	m.G0 = c
	rA = m.G1
	gO = *(*int32)(unsafe.Add(a, uint32(rA)+uint32(_consts[52])))
	rB = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	gP = *(*int32)(unsafe.Add(a, uint32(rB)+72))
	if gP == 0 {
		goto cz
	}
	rC = m.T0[gP].(func(*base.Module, int32, int32) int32)(m, l0, gO)
	a = m.M
	P = rC
cA:
	if P != 0 {
		goto cB
	}
	gS = 0
	gT = 882
cC:
	qd = gS
	qe = gT
	qf = 0
cD:
	qg = qd
	qh = qe
	qi = qf
	qj = 0
cE:
	qk = 0
	ql = qg
	qm = qh
	qn = qi
	qo = qj
	qp = qk
	qq = qk
cF:
	qr = ql
	qs = qm
	qt = qn
	qu = qo
	qv = qp
	qw = qq
	qx = 0
cG:
	qy = qr
	qz = qs
	qA = qt
	qB = qu
	qC = qv
	qD = qw
	qE = qx
	qF = 0
cH:
	qG = qy
	qH = qz
	qI = qA
	qJ = qB
	qK = qC
	qL = qD
	qM = qE
	qN = qF
	qO = 0
cI:
	bB = 0
	bC = qG
	bD = qH
	bE = qI
	bF = qJ
	bG = qK
	bH = qL
	bI = qM
	bJ = qN
	bK = qO
i:
	dz = 0
	r = bB
	s = bC
	t = bD
	u = bE
	v = bF
	w = bG
	x = bH
	y = bI
	z = bJ
	A = bK
	B = dz
	C = dz
	D = dz
	E = dz
	F = dz
a:
	qP = m.G1
	Fn2794(m, qP+47884, t, qP+779)
	a = m.M
	dA = r
	dB = s
	qQ = 0
	dC = u
	dD = v
	dE = w
	dF = x
	dG = y
	dH = z
	dI = A
	dJ = B
	dK = C
	dL = D
	dM = E
	dN = F
cJ:
	if dB == 0 {
		goto y
	}
	qR = *(*int32)(unsafe.Add(a, uint32(dB)))
	if 1073741823 < qR {
		goto y
	}
	qS = qR + -1
	*(*int32)(unsafe.Add(a, uint32(dB))) = qS
	if qS != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, dB)
	a = m.M
y:
	if dC == 0 {
		goto z
	}
	qT = *(*int32)(unsafe.Add(a, uint32(dC)))
	if 1073741823 < qT {
		goto z
	}
	qU = qT + -1
	*(*int32)(unsafe.Add(a, uint32(dC))) = qU
	if qU != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, dC)
	a = m.M
z:
	if dD == 0 {
		goto A
	}
	qV = *(*int32)(unsafe.Add(a, uint32(dD)))
	if 1073741823 < qV {
		goto A
	}
	qW = qV + -1
	*(*int32)(unsafe.Add(a, uint32(dD))) = qW
	if qW != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, dD)
	a = m.M
A:
	if dE == 0 {
		goto B
	}
	qX = *(*int32)(unsafe.Add(a, uint32(dE)))
	if 1073741823 < qX {
		goto B
	}
	qY = qX + -1
	*(*int32)(unsafe.Add(a, uint32(dE))) = qY
	if qY != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, dE)
	a = m.M
B:
	if dF == 0 {
		goto C
	}
	qZ = *(*int32)(unsafe.Add(a, uint32(dF)))
	if 1073741823 < qZ {
		goto C
	}
	q0 = qZ + -1
	*(*int32)(unsafe.Add(a, uint32(dF))) = q0
	if q0 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, dF)
	a = m.M
C:
	if dG == 0 {
		goto D
	}
	q1 = *(*int32)(unsafe.Add(a, uint32(dG)))
	if 1073741823 < q1 {
		goto D
	}
	q2 = q1 + -1
	*(*int32)(unsafe.Add(a, uint32(dG))) = q2
	if q2 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, dG)
	a = m.M
D:
	if dH == 0 {
		goto E
	}
	q3 = *(*int32)(unsafe.Add(a, uint32(dH)))
	if 1073741823 < q3 {
		goto E
	}
	q4 = q3 + -1
	*(*int32)(unsafe.Add(a, uint32(dH))) = q4
	if q4 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, dH)
	a = m.M
E:
	if dI == 0 {
		goto F
	}
	q5 = *(*int32)(unsafe.Add(a, uint32(dI)))
	if 1073741823 < q5 {
		goto F
	}
	q6 = q5 + -1
	*(*int32)(unsafe.Add(a, uint32(dI))) = q6
	if q6 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, dI)
	a = m.M
F:
	if dA == 0 {
		goto G
	}
	q7 = *(*int32)(unsafe.Add(a, uint32(dA)))
	if 1073741823 < q7 {
		goto G
	}
	q8 = q7 + -1
	*(*int32)(unsafe.Add(a, uint32(dA))) = q8
	if q8 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, dA)
	a = m.M
G:
	if dJ == 0 {
		goto H
	}
	q9 = *(*int32)(unsafe.Add(a, uint32(dJ)))
	if 1073741823 < q9 {
		goto H
	}
	ra = q9 + -1
	*(*int32)(unsafe.Add(a, uint32(dJ))) = ra
	if ra != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, dJ)
	a = m.M
H:
	if dK == 0 {
		goto I
	}
	rb = *(*int32)(unsafe.Add(a, uint32(dK)))
	if 1073741823 < rb {
		goto I
	}
	rc = rb + -1
	*(*int32)(unsafe.Add(a, uint32(dK))) = rc
	if rc != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, dK)
	a = m.M
I:
	if dL == 0 {
		goto J
	}
	rd = *(*int32)(unsafe.Add(a, uint32(dL)))
	if 1073741823 < rd {
		goto J
	}
	re = rd + -1
	*(*int32)(unsafe.Add(a, uint32(dL))) = re
	if re != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, dL)
	a = m.M
J:
	if dM == 0 {
		goto K
	}
	rf = *(*int32)(unsafe.Add(a, uint32(dM)))
	if 1073741823 < rf {
		goto K
	}
	rg = rf + -1
	*(*int32)(unsafe.Add(a, uint32(dM))) = rg
	if rg != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, dM)
	a = m.M
K:
	if dN == 0 {
		goto L
	}
	rh = *(*int32)(unsafe.Add(a, uint32(dN)))
	if 1073741823 < rh {
		goto L
	}
	ri = rh + -1
	*(*int32)(unsafe.Add(a, uint32(dN))) = ri
	if ri != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, dN)
	a = m.M
L:
	m.G0 = c + 32
	return qQ
cz:
	rD = m.Env.PyObject_GetAttr(m, l0, gO)
	a = m.M
	P = rD
	goto cA
cK:
	rI = m.G1
	gU = *(*int32)(unsafe.Add(a, uint32(rI)+uint32(_consts[53])))
	rJ = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	gV = *(*int32)(unsafe.Add(a, uint32(rJ)+72))
	if gV == 0 {
		goto cL
	}
	rK = m.T0[gV].(func(*base.Module, int32, int32) int32)(m, l0, gU)
	a = m.M
	T = rK
cM:
	if T != 0 {
		goto cN
	}
	qd = P
	qe = 884
	qf = n
	goto cD
cB:
	rE = m.G1
	gQ = *(*int32)(unsafe.Add(a, uint32(rE)+uint32(_consts[54])))
	rF = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	gR = *(*int32)(unsafe.Add(a, uint32(rF)+72))
	if gR == 0 {
		goto cO
	}
	rG = m.T0[gR].(func(*base.Module, int32, int32) int32)(m, l0, gQ)
	a = m.M
	n = rG
cP:
	if n != 0 {
		goto cK
	}
	gS = P
	gT = 883
	goto cC
cO:
	rH = m.Env.PyObject_GetAttr(m, l0, gQ)
	a = m.M
	n = rH
	goto cP
cL:
	rL = m.Env.PyObject_GetAttr(m, l0, gU)
	a = m.M
	T = rL
	goto cM
cN:
	gW = m.G1
	rM = *(*int32)(unsafe.Add(a, uint32(gW)+uint32(_consts[55])))
	fi = *(*int32)(unsafe.Add(a, uint32(gW)+uint32(_consts[56])))
	rN = *(*int32)(unsafe.Add(a, uint32(fi)+12))
	bL = m.Env.X_PyDict_GetItem_KnownHash(m, rM, fi, rN)
	a = m.M
	if bL == 0 {
		goto cQ
	}
	gX = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < gX {
		Y = bL
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(bL))) = gX + 1
	Y = bL
at:
	rR = m.G1
	g0 = *(*int32)(unsafe.Add(a, uint32(rR)+uint32(_consts[57])))
	rS = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	g1 = *(*int32)(unsafe.Add(a, uint32(rS)+72))
	if g1 == 0 {
		goto cR
	}
	rT = m.T0[g1].(func(*base.Module, int32, int32) int32)(m, l0, g0)
	a = m.M
	a7 = rT
cS:
	if a7 != 0 {
		goto cT
	}
	U = 0
	ex = U
	ey = P
	ez = 885
	eA = T
	eB = Y
	eC = U
	eD = U
	eE = U
	eF = U
	eG = U
	eH = U
	eI = U
	eJ = U
	eK = U
	eL = U
	eM = U
	eN = U
cU:
	p3 = *(*int32)(unsafe.Add(a, uint32(eB)))
	if 1073741823 < p3 {
		cO = ex
		cP = ey
		cQ = ez
		cR = eA
		cS = eC
		cT = eD
		cU = eE
		cV = eF
		cW = eG
		cX = eH
		cY = eI
		cZ = eJ
		c0 = eK
		c1 = eL
		c2 = eM
		c3 = eN
		goto M
	}
	p4 = p3 + -1
	*(*int32)(unsafe.Add(a, uint32(eB))) = p4
	if p4 != 0 {
		cO = ex
		cP = ey
		cQ = ez
		cR = eA
		cS = eC
		cT = eD
		cU = eE
		cV = eF
		cW = eG
		cX = eH
		cY = eI
		cZ = eJ
		c0 = eK
		c1 = eL
		c2 = eM
		c3 = eN
		goto M
	}
	m.Env.X_Py_Dealloc(m, eB)
	a = m.M
	cO = ex
	cP = ey
	cQ = ez
	cR = eA
	cS = eC
	cT = eD
	cU = eE
	cV = eF
	cW = eG
	cX = eH
	cY = eI
	cZ = eJ
	c0 = eK
	c1 = eL
	c2 = eM
	c3 = eN
M:
	if c2 == 0 {
		dk = cO
		dl = cP
		dm = cQ
		dn = cR
		do = cS
		dp = cT
		dq = cU
		dr = cV
		ds = cW
		dt = cX
		du = cY
		dv = cZ
		dw = c0
		dx = c1
		dy = c3
		goto N
	}
	c4 = cO
	c5 = cP
	c6 = cQ
	c7 = cR
	c8 = cS
	c9 = cT
	da = cU
	db = cV
	dc = cW
	dd = cX
	de = cY
	df = cZ
	dg = c0
	dh = c1
	di = c2
	dj = c3
au:
	p5 = *(*int32)(unsafe.Add(a, uint32(di)))
	if 1073741823 < p5 {
		dk = c4
		dl = c5
		dm = c6
		dn = c7
		do = c8
		dp = c9
		dq = da
		dr = db
		ds = dc
		dt = dd
		du = de
		dv = df
		dw = dg
		dx = dh
		dy = dj
		goto N
	}
	p6 = p5 + -1
	*(*int32)(unsafe.Add(a, uint32(di))) = p6
	if p6 != 0 {
		dk = c4
		dl = c5
		dm = c6
		dn = c7
		do = c8
		dp = c9
		dq = da
		dr = db
		ds = dc
		dt = dd
		du = de
		dv = df
		dw = dg
		dx = dh
		dy = dj
		goto N
	}
	m.Env.X_Py_Dealloc(m, di)
	a = m.M
	dk = c4
	dl = c5
	dm = c6
	dn = c7
	do = c8
	dp = c9
	dq = da
	dr = db
	ds = dc
	dt = dd
	du = de
	dv = df
	dw = dg
	dx = dh
	dy = dj
N:
	if dy == 0 {
		r = dk
		s = dl
		t = dm
		u = n
		v = dn
		w = do
		x = dp
		y = dq
		z = dr
		A = ds
		B = dt
		C = du
		D = dv
		E = dw
		F = dx
		goto a
	}
	eO = dk
	eP = dl
	eQ = dm
	eR = dn
	eS = do
	eT = dp
	eU = dq
	eV = dr
	eW = ds
	eX = dt
	eY = du
	eZ = dv
	e0 = dw
	e1 = dx
	e2 = dy
cV:
	p7 = *(*int32)(unsafe.Add(a, uint32(e2)))
	if 1073741823 < p7 {
		r = eO
		s = eP
		t = eQ
		u = n
		v = eR
		w = eS
		x = eT
		y = eU
		z = eV
		A = eW
		B = eX
		C = eY
		D = eZ
		E = e0
		F = e1
		goto a
	}
	p8 = p7 + -1
	*(*int32)(unsafe.Add(a, uint32(e2))) = p8
	if p8 != 0 {
		r = eO
		s = eP
		t = eQ
		u = n
		v = eR
		w = eS
		x = eT
		y = eU
		z = eV
		A = eW
		B = eX
		C = eY
		D = eZ
		E = e0
		F = e1
		goto a
	}
	e3 = eO
	e4 = eP
	e5 = eQ
	e6 = eR
	e7 = eS
	e8 = eT
	e9 = eU
	fa = eV
	fb = eW
	fc = eX
	fd = eY
	fe = eZ
	ff = e0
	fg = e1
	fh = e2
O:
	m.Env.X_Py_Dealloc(m, fh)
	a = m.M
	r = e3
	s = e4
	t = e5
	u = n
	v = e6
	w = e7
	x = e8
	y = e9
	z = fa
	A = fb
	B = fc
	C = fd
	D = fe
	E = ff
	F = fg
	goto a
av:
	qg = P
	qh = 885
	qi = n
	qj = T
	goto cE
cQ:
	gY = m.Env.PyErr_Occurred(m)
	a = m.M
	if gY == 0 {
		goto cW
	}
	rO = m.G18
	rP = *(*int32)(unsafe.Add(a, uint32(rO)))
	rQ = m.Env.PyErr_GivenExceptionMatches(m, gY, rP)
	a = m.M
	if rQ == 0 {
		goto av
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cW:
	gZ = Fn2797(m, fi)
	a = m.M
	if gZ == 0 {
		goto av
	}
	Y = gZ
	goto at
cR:
	rU = m.Env.PyObject_GetAttr(m, l0, g0)
	a = m.M
	a7 = rU
	goto cS
aw:
	bB = bc
	bC = P
	bD = 891
	bE = n
	bF = T
	bG = f
	bH = qc
	bI = ba
	bJ = bb
	bK = bd
	goto i
ax:
	bB = bc
	bC = P
	bD = 893
	bE = n
	bF = T
	bG = f
	bH = j
	bI = qb
	bJ = bb
	bK = bd
	goto i
ay:
	bB = bc
	bC = P
	bD = 895
	bE = n
	bF = T
	bG = f
	bH = j
	bI = d
	bJ = qa
	bK = bd
	goto i
az:
	bB = bc
	bC = P
	bD = 897
	bE = n
	bF = T
	bG = f
	bH = j
	bI = d
	bJ = k
	bK = p9
	goto i
aA:
	r = b
	s = g
	t = 912
	u = n
	v = e
	w = f
	x = j
	y = d
	z = k
	A = l
	B = p
	C = q
	D = h
	E = i
	F = 0
	goto a
cT:
	rV = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	rW = m.G23
	if rV == rW {
		goto cX
	}
	a8 = 0
	bM = Y
	g6 = c + 20
	g7 = -2147483646
cY:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = a8
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = a7
	rX = m.G1
	rY = *(*int32)(unsafe.Add(a, uint32(rX)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = rY
	g8 = 0
	f = Fn2784(m, bM, g6, g7, g8)
	a = m.M
	if a8 == g8 {
		goto P
	}
	g9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < g9 {
		goto P
	}
	ha = g9 + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = ha
	if ha != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
P:
	hb = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < hb {
		goto aB
	}
	hc = hb + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = hc
	if hc != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
aB:
	hd = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < hd {
		goto aC
	}
	he = hd + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = he
	if he != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
aC:
	if f != 0 {
		goto cZ
	}
	hf = 0
	ql = P
	qm = 885
	qn = n
	qo = T
	qp = hf
	qq = hf
	goto cF
cX:
	fj = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	fk = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	g2 = *(*int32)(unsafe.Add(a, uint32(fk)))
	if 1073741823 < g2 {
		goto c0
	}
	*(*int32)(unsafe.Add(a, uint32(fk))) = g2 + 1
c0:
	g3 = *(*int32)(unsafe.Add(a, uint32(fj)))
	if 1073741823 < g3 {
		goto c1
	}
	*(*int32)(unsafe.Add(a, uint32(fj))) = g3 + 1
c1:
	g4 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < g4 {
		goto aD
	}
	g5 = g4 + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = g5
	if g5 != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
aD:
	a8 = fk
	bM = fj
	g6 = c + 16
	g7 = 3
	goto cY
cZ:
	hg = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < hg {
		goto c2
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = hg + 1
c2:
	hh = m.G1
	rZ = *(*int32)(unsafe.Add(a, uint32(hh)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = rZ
	r0 = *(*int32)(unsafe.Add(a, uint32(hh)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = f
	hi = 0
	a9 = m.Env.PyObject_VectorcallMethod(m, r0, c+16, int32(-2147483646), hi)
	a = m.M
	hj = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < hj {
		goto aE
	}
	hk = hj + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = hk
	if hk != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
aE:
	if a9 == 0 {
		qr = P
		qs = 886
		qt = n
		qu = T
		qv = f
		qw = 0
		qx = hi
		goto cG
	}
	hl = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < hl {
		goto c3
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = hl + 1
c3:
	hm = m.G1
	r1 = *(*int32)(unsafe.Add(a, uint32(hm)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = r1
	r2 = *(*int32)(unsafe.Add(a, uint32(hm)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = f
	hn = 0
	ba = m.Env.PyObject_VectorcallMethod(m, r2, c+16, int32(-2147483646), hn)
	a = m.M
	ho = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ho {
		goto aF
	}
	hp = ho + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = hp
	if hp != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
aF:
	if ba == 0 {
		qy = P
		qz = 887
		qA = n
		qB = T
		qC = f
		qD = a9
		qE = 0
		qF = hn
		goto cH
	}
	hq = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < hq {
		goto c4
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = hq + 1
c4:
	hr = m.G1
	r3 = *(*int32)(unsafe.Add(a, uint32(hr)+uint32(_consts[62])))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = r3
	r4 = *(*int32)(unsafe.Add(a, uint32(hr)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = f
	hs = 0
	bb = m.Env.PyObject_VectorcallMethod(m, r4, c+16, int32(-2147483646), hs)
	a = m.M
	ht = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ht {
		goto aG
	}
	hu = ht + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = hu
	if hu != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
aG:
	if bb == 0 {
		qG = P
		qH = 888
		qI = n
		qJ = T
		qK = f
		qL = a9
		qM = ba
		qN = 0
		qO = hs
		goto cI
	}
	hv = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < hv {
		goto c5
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = hv + 1
c5:
	hw = m.G1
	r5 = *(*int32)(unsafe.Add(a, uint32(hw)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = r5
	r6 = *(*int32)(unsafe.Add(a, uint32(hw)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = f
	bc = 0
	bd = m.Env.PyObject_VectorcallMethod(m, r6, c+16, int32(-2147483646), bc)
	a = m.M
	hx = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < hx {
		goto aH
	}
	hy = hx + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = hy
	if hy != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
aH:
	if bd == 0 {
		bB = bc
		bC = P
		bD = 889
		bE = n
		bF = T
		bG = f
		bH = a9
		bI = ba
		bJ = bb
		bK = 0
		goto i
	}
	r7 = m.G5
	if a9 != r7 {
		j = a9
		goto c6
	}
	hz = m.G1
	r8 = *(*int32)(unsafe.Add(a, uint32(hz)+uint32(_consts[55])))
	fl = *(*int32)(unsafe.Add(a, uint32(hz)+uint32(_consts[64])))
	r9 = *(*int32)(unsafe.Add(a, uint32(fl)+12))
	bN = m.Env.X_PyDict_GetItem_KnownHash(m, r8, fl, r9)
	a = m.M
	if bN == 0 {
		goto c7
	}
	hA = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < hA {
		fm = bN
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(bN))) = hA + 1
	fm = bN
aI:
	sf = m.G5
	hD = *(*int32)(unsafe.Add(a, uint32(sf)))
	if 1073741823 < hD {
		goto aJ
	}
	sg = m.G5
	hE = hD + -1
	*(*int32)(unsafe.Add(a, uint32(sg))) = hE
	if hE != 0 {
		goto aJ
	}
	sh = m.G5
	m.Env.X_Py_Dealloc(m, sh)
	a = m.M
aJ:
	j = fm
c6:
	si = m.G5
	if ba != si {
		d = ba
		goto c8
	}
	hF = m.G1
	sj = *(*int32)(unsafe.Add(a, uint32(hF)+uint32(_consts[55])))
	fn = *(*int32)(unsafe.Add(a, uint32(hF)+uint32(_consts[65])))
	sk = *(*int32)(unsafe.Add(a, uint32(fn)+12))
	bO = m.Env.X_PyDict_GetItem_KnownHash(m, sj, fn, sk)
	a = m.M
	if bO == 0 {
		goto c9
	}
	hG = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < hG {
		fo = bO
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(bO))) = hG + 1
	fo = bO
aK:
	sq = m.G5
	hJ = *(*int32)(unsafe.Add(a, uint32(sq)))
	if 1073741823 < hJ {
		goto aL
	}
	sr = m.G5
	hK = hJ + -1
	*(*int32)(unsafe.Add(a, uint32(sr))) = hK
	if hK != 0 {
		goto aL
	}
	ss = m.G5
	m.Env.X_Py_Dealloc(m, ss)
	a = m.M
aL:
	d = fo
c8:
	st = m.G5
	if bb != st {
		k = bb
		goto da
	}
	hL = m.G1
	su = *(*int32)(unsafe.Add(a, uint32(hL)+uint32(_consts[55])))
	fp = *(*int32)(unsafe.Add(a, uint32(hL)+uint32(_consts[65])))
	sv = *(*int32)(unsafe.Add(a, uint32(fp)+12))
	bP = m.Env.X_PyDict_GetItem_KnownHash(m, su, fp, sv)
	a = m.M
	if bP == 0 {
		goto db
	}
	hM = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < hM {
		fq = bP
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(bP))) = hM + 1
	fq = bP
aM:
	sB = m.G5
	hP = *(*int32)(unsafe.Add(a, uint32(sB)))
	if 1073741823 < hP {
		goto aN
	}
	sC = m.G5
	hQ = hP + -1
	*(*int32)(unsafe.Add(a, uint32(sC))) = hQ
	if hQ != 0 {
		goto aN
	}
	sD = m.G5
	m.Env.X_Py_Dealloc(m, sD)
	a = m.M
aN:
	k = fq
da:
	sE = m.G5
	if bd != sE {
		l = bd
		goto dc
	}
	hR = m.G1
	sF = *(*int32)(unsafe.Add(a, uint32(hR)+uint32(_consts[55])))
	fr = *(*int32)(unsafe.Add(a, uint32(hR)+uint32(_consts[64])))
	sG = *(*int32)(unsafe.Add(a, uint32(fr)+12))
	bQ = m.Env.X_PyDict_GetItem_KnownHash(m, sF, fr, sG)
	a = m.M
	if bQ == 0 {
		goto dd
	}
	hS = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < hS {
		fs = bQ
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(bQ))) = hS + 1
	fs = bQ
aO:
	sM = m.G5
	hV = *(*int32)(unsafe.Add(a, uint32(sM)))
	if 1073741823 < hV {
		goto aP
	}
	sN = m.G5
	hW = hV + -1
	*(*int32)(unsafe.Add(a, uint32(sN))) = hW
	if hW != 0 {
		goto aP
	}
	sO = m.G5
	m.Env.X_Py_Dealloc(m, sO)
	a = m.M
aP:
	l = fs
dc:
	sP = m.G1
	ft = *(*int32)(unsafe.Add(a, uint32(sP)+uint32(_consts[66])))
	hX = *(*int32)(unsafe.Add(a, uint32(ft)))
	if 1073741823 < hX {
		dO = ft
		goto de
	}
	*(*int32)(unsafe.Add(a, uint32(ft))) = hX + 1
	sQ = m.G1
	sR = *(*int32)(unsafe.Add(a, uint32(sQ)+uint32(_consts[66])))
	dO = sR
de:
	sS = m.G1
	fu = *(*int32)(unsafe.Add(a, uint32(sS)+uint32(_consts[67])))
	hY = *(*int32)(unsafe.Add(a, uint32(fu)))
	if 1073741823 < hY {
		fv = fu
		goto df
	}
	*(*int32)(unsafe.Add(a, uint32(fu))) = hY + 1
	sT = m.G1
	sU = *(*int32)(unsafe.Add(a, uint32(sT)+uint32(_consts[67])))
	fv = sU
df:
	hZ = 0
	h0 = Fn3000(m, dO, l2)
	a = m.M
	if hZ <= h0 {
		goto dg
	}
	fw = 0
	r = dO
	s = P
	t = 901
	u = n
	v = T
	w = f
	x = j
	y = d
	z = k
	A = l
	B = fv
	C = hZ
	D = fw
	E = fw
	F = fw
	goto a
c7:
	hB = m.Env.PyErr_Occurred(m)
	a = m.M
	if hB == 0 {
		goto dh
	}
	sa = m.G18
	sb = *(*int32)(unsafe.Add(a, uint32(sa)))
	sc = m.G5
	sd = m.Env.PyErr_GivenExceptionMatches(m, hB, sb)
	a = m.M
	if sd == 0 {
		qc = sc
		goto aw
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dh:
	se = m.G5
	hC = Fn2797(m, fl)
	a = m.M
	if hC == 0 {
		qc = se
		goto aw
	}
	fm = hC
	goto aI
c9:
	hH = m.Env.PyErr_Occurred(m)
	a = m.M
	if hH == 0 {
		goto di
	}
	sl = m.G18
	sm = *(*int32)(unsafe.Add(a, uint32(sl)))
	sn = m.G5
	so = m.Env.PyErr_GivenExceptionMatches(m, hH, sm)
	a = m.M
	if so == 0 {
		qb = sn
		goto ax
	}
	m.Env.PyErr_Clear(m)
	a = m.M
di:
	sp = m.G5
	hI = Fn2797(m, fn)
	a = m.M
	if hI == 0 {
		qb = sp
		goto ax
	}
	fo = hI
	goto aK
db:
	hN = m.Env.PyErr_Occurred(m)
	a = m.M
	if hN == 0 {
		goto dj
	}
	sw = m.G18
	sx = *(*int32)(unsafe.Add(a, uint32(sw)))
	sy = m.G5
	sz = m.Env.PyErr_GivenExceptionMatches(m, hN, sx)
	a = m.M
	if sz == 0 {
		qa = sy
		goto ay
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dj:
	sA = m.G5
	hO = Fn2797(m, fp)
	a = m.M
	if hO == 0 {
		qa = sA
		goto ay
	}
	fq = hO
	goto aM
dd:
	hT = m.Env.PyErr_Occurred(m)
	a = m.M
	if hT == 0 {
		goto dk
	}
	sH = m.G18
	sI = *(*int32)(unsafe.Add(a, uint32(sH)))
	sJ = m.G5
	sK = m.Env.PyErr_GivenExceptionMatches(m, hT, sI)
	a = m.M
	if sK == 0 {
		p9 = sJ
		goto az
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dk:
	sL = m.G5
	hU = Fn2797(m, fr)
	a = m.M
	if hU == 0 {
		p9 = sL
		goto az
	}
	fs = hU
	goto aO
dg:
	be = c + 20
	aD = c + 16 | 4
	sV = m.G5
	sW = m.G10
	sX = m.G9
	dP = base.B2i32(n == sX)
	fx = dP | (base.B2i32(n == sW) | base.B2i32(n == sV))
	fy = 0
	b = dO
	g = P
	e = T
	p = fv
	af = fy
	h = fy
	i = fy
	h1 = h0
dl:
	if h1 == 0 {
		goto dm
	}
	h2 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	h3 = *(*int32)(unsafe.Add(a, uint32(h2)+52))
	h4 = *(*int32)(unsafe.Add(a, uint32(h2)+56))
	if h4 == 0 {
		goto aQ
	}
	h5 = *(*int32)(unsafe.Add(a, uint32(h4)+4))
	if h5 == 0 {
		goto aQ
	}
	sY = m.T0[h5].(func(*base.Module, int32, int32) int32)(m, l1, b)
	a = m.M
	q = sY
aR:
	fz = 0
	if q != 0 {
		goto dn
	}
	r = b
	s = g
	t = 902
	u = n
	v = e
	w = f
	x = j
	y = d
	z = k
	A = l
	B = p
	C = af
	D = h
	E = i
	F = fz
	goto a
f:
	if a0 == 0 {
		cO = b
		cP = g
		cQ = aY
		cR = aZ
		cS = f
		cT = j
		cU = d
		cV = k
		cW = l
		cX = a1
		cY = q
		cZ = a2
		c0 = a3
		c1 = a4
		c2 = a5
		c3 = a6
		goto M
	}
	ex = b
	ey = g
	ez = aY
	eA = aZ
	eB = a0
	eC = f
	eD = j
	eE = d
	eF = k
	eG = l
	eH = a1
	eI = q
	eJ = a2
	eK = a3
	eL = a4
	eM = a5
	eN = a6
	goto cU
aS:
	m.Env.X_Py_Dealloc(m, pT)
	a = m.M
	aY = pU
	aZ = pV
	a0 = pW
	a1 = pX
	a2 = pY
	a3 = pZ
	a4 = p0
	a5 = p1
	a6 = p2
	goto f
Q:
	pQ = *(*int32)(unsafe.Add(a, uint32(cF)))
	if pQ <= 1073741823 {
		goto do
	}
	aY = cG
	aZ = cH
	a0 = cI
	a1 = cJ
	a2 = cK
	a3 = cL
	a4 = 0
	a5 = cM
	a6 = cN
	goto f
q:
	pP = 0
	cF = eq
	cG = er
	cH = es
	cI = et
	cJ = eu
	cK = ev
	cL = ew
	cM = pP
	cN = pP
	goto Q
aT:
	r = b
	s = g
	t = 917
	u = n
	v = pO
	w = f
	x = j
	y = d
	z = k
	A = l
	B = p
	C = q
	D = h
	E = i
	F = 0
	goto a
dp:
	r = cE
	s = J
	t = 901
	u = n
	v = K
	w = f
	x = j
	y = d
	z = k
	A = l
	B = L
	C = q
	D = N
	E = O
	F = pM
	goto a
R:
	im = Fn2976(m, g, aE)
	a = m.M
	if 0 <= im {
		goto dq
	}
	eq = aE
	er = 905
	es = e
	et = 0
	eu = p
	ev = h
	ew = i
	goto q
dm:
	s7 = m.G1
	ic = *(*int32)(unsafe.Add(a, uint32(s7)+uint32(_consts[52])))
	s8 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	id = *(*int32)(unsafe.Add(a, uint32(s8)+76))
	if id == 0 {
		goto dr
	}
	s9 = m.T0[id].(func(*base.Module, int32, int32, int32) int32)(m, l0, ic, g)
	a = m.M
	ie = s9
ds:
	ig = 0
	if ig <= ie {
		goto dt
	}
	r = b
	s = g
	t = 1024
	u = n
	v = e
	w = f
	x = j
	y = d
	z = k
	A = l
	B = p
	C = af
	D = h
	E = i
	F = ig
	goto a
aQ:
	if h3 == 0 {
		goto du
	}
	sZ = *(*int32)(unsafe.Add(a, uint32(h3)+12))
	if sZ != 0 {
		s0 = Fn2802(m, l1, b)
		a = m.M
		q = s0
		goto aR
	}
du:
	s1 = Fn2803(m, l1, b)
	a = m.M
	q = s1
	goto aR
dn:
	if af == 0 {
		goto S
	}
	h6 = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < h6 {
		goto S
	}
	h7 = h6 + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = h7
	if h7 != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
S:
	h8 = m.G1
	s2 = *(*int32)(unsafe.Add(a, uint32(h8)+uint32(_consts[55])))
	fA = *(*int32)(unsafe.Add(a, uint32(h8)+uint32(_consts[68])))
	s3 = *(*int32)(unsafe.Add(a, uint32(fA)+12))
	bR = m.Env.X_PyDict_GetItem_KnownHash(m, s2, fA, s3)
	a = m.M
	if bR == 0 {
		goto dv
	}
	h9 = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < h9 {
		aE = bR
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(bR))) = h9 + 1
	aE = bR
	goto R
dv:
	ia = m.Env.PyErr_Occurred(m)
	a = m.M
	if ia == 0 {
		goto aU
	}
	s4 = m.G18
	s5 = *(*int32)(unsafe.Add(a, uint32(s4)))
	s6 = m.Env.PyErr_GivenExceptionMatches(m, ia, s5)
	a = m.M
	if s6 != 0 {
		goto dw
	}
	r = b
	s = g
	t = 905
	u = n
	v = e
	w = f
	x = j
	y = d
	z = k
	A = l
	B = p
	C = q
	D = h
	E = i
	F = fz
	goto a
aU:
	ib = Fn2797(m, fA)
	a = m.M
	if ib != 0 {
		aE = ib
		goto R
	}
	r = b
	s = g
	t = 905
	u = n
	v = e
	w = f
	x = j
	y = d
	z = k
	A = l
	B = p
	C = q
	D = h
	E = i
	F = fz
	goto a
dw:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aU
dr:
	ta = m.Env.PyObject_SetAttr(m, l0, ic, g)
	a = m.M
	ie = ta
	goto ds
dt:
	tb = m.G1
	ih = *(*int32)(unsafe.Add(a, uint32(tb)+uint32(_consts[53])))
	tc = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ii = *(*int32)(unsafe.Add(a, uint32(tc)+76))
	if ii == 0 {
		goto dx
	}
	td = m.T0[ii].(func(*base.Module, int32, int32, int32) int32)(m, l0, ih, e)
	a = m.M
	ij = td
dy:
	ik = 0
	if ik <= ij {
		goto dz
	}
	r = b
	s = g
	t = 1025
	u = n
	v = e
	w = f
	x = j
	y = d
	z = k
	A = l
	B = p
	C = af
	D = h
	E = i
	F = ik
	goto a
dx:
	te = m.Env.PyObject_SetAttr(m, l0, ih, e)
	a = m.M
	ij = te
	goto dy
dz:
	il = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < il {
		goto dA
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = il + 1
dA:
	dA = b
	dB = g
	qQ = l2
	dC = n
	dD = e
	dE = f
	dF = j
	dG = d
	dH = k
	dI = l
	dJ = p
	dK = af
	dL = h
	dM = i
	dN = 0
	goto cJ
dq:
	in = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < in {
		goto aV
	}
	io = in + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = io
	if io != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
aV:
	tf = m.G1
	ip = *(*int32)(unsafe.Add(a, uint32(tf)+uint32(_consts[55])))
	if im == 0 {
		goto dB
	}
	tg = m.G1
	fB = *(*int32)(unsafe.Add(a, uint32(tg)+uint32(_consts[69])))
	th = *(*int32)(unsafe.Add(a, uint32(fB)+12))
	bS = m.Env.X_PyDict_GetItem_KnownHash(m, ip, fB, th)
	a = m.M
	if bS == 0 {
		goto dC
	}
	iq = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < iq {
		aF = bS
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(bS))) = iq + 1
	aF = bS
aW:
	it = 0
	iu = Fn2976(m, q, aF)
	a = m.M
	if it <= iu {
		goto dD
	}
	eq = aF
	er = 912
	es = e
	et = it
	eu = p
	ev = h
	ew = i
	goto q
b:
	pE = *(*int32)(unsafe.Add(a, uint32(I)+4))
	xu = m.G12
	xv = m.G1
	bz = *(*int32)(unsafe.Add(a, uint32(xv)+uint32(_consts[70])))
	if pE != xu {
		goto dE
	}
	gN = *(*int32)(unsafe.Add(a, uint32(I)+8))
	if gN&1 == 0 {
		goto dF
	}
	pF = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < pF {
		cE = bz
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(bz))) = pF + 1
	cE = bz
aX:
	pK = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < pK {
		goto aY
	}
	pL = pK + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = pL
	if pL != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
aY:
	pM = 0
	pN = Fn3000(m, cE, l2)
	a = m.M
	if pM <= pN {
		b = cE
		g = J
		e = K
		p = L
		af = q
		h = N
		i = O
		h1 = pN
		goto dl
	}
	goto dp
d:
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
	J = an
	K = ao
	L = ap
	N = aq
	O = ar
	I = as
	goto b
T:
	w9 = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	xa = m.G23
	if w9 == xa {
		goto dG
	}
	cD = ae
	by = 0
	pc = aD
	pd = -2147483645
dH:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = bx
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = by
	pe = 0
	V = Fn2784(m, cD, pc, pd, pe)
	a = m.M
	if by == pe {
		goto U
	}
	pf = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < pf {
		goto U
	}
	pg = pf + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = pg
	if pg != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
U:
	ph = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < ph {
		goto aZ
	}
	pi = ph + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = pi
	if pi != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
aZ:
	pj = *(*int32)(unsafe.Add(a, uint32(cD)))
	if 1073741823 < pj {
		goto a0
	}
	pk = pj + -1
	*(*int32)(unsafe.Add(a, uint32(cD))) = pk
	if pk != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, cD)
	a = m.M
a0:
	pl = 0
	xb = m.G9
	if V != 0 {
		goto dI
	}
	r = b
	s = g
	t = 917
	u = n
	v = xb
	w = f
	x = j
	y = d
	z = k
	A = l
	B = p
	C = q
	D = h
	E = i
	F = pl
	goto a
r:
	o5 = *(*int32)(unsafe.Add(a, uint32(bq)))
	if o5 <= 1073741823 {
		goto dJ
	}
	aY = br
	aZ = bs
	a0 = bt
	a1 = bu
	a2 = h
	a3 = i
	a4 = bv
	a5 = bw
	a6 = 0
	goto f
a1:
	bq = oZ
	br = o0
	bs = o1
	bt = o2
	bu = o3
	bv = o4
	bw = 0
	goto r
j:
	oZ = cy
	o0 = cz
	o1 = cA
	o2 = 0
	o3 = cB
	o4 = cC
	goto a1
a2:
	wH = m.G9
	oF = *(*int32)(unsafe.Add(a, uint32(wH)))
	if 1073741823 < oF {
		goto dK
	}
	wI = m.G9
	*(*int32)(unsafe.Add(a, uint32(wI))) = oF + 1
dK:
	oG = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < oG {
		goto a3
	}
	oH = oG + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = oH
	if oH != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
a3:
	if fx != 0 {
		oK = dP
		goto a4
	}
	oI = 0
	oJ = m.Env.PyObject_IsTrue(m, n)
	a = m.M
	wJ = m.G9
	if oI <= oJ {
		oK = oJ
		goto a4
	}
	r = b
	s = g
	t = 916
	u = n
	v = wJ
	w = f
	x = j
	y = d
	z = k
	A = l
	B = p
	C = q
	D = h
	E = i
	F = oI
	goto a
dL:
	gG = 0
	Fn2831(m, cw, gG, gG)
	a = m.M
	oC = *(*int32)(unsafe.Add(a, uint32(cw)))
	if oC <= 1073741823 {
		goto dM
	}
	r = b
	s = g
	t = 914
	u = n
	v = e
	w = f
	x = j
	y = d
	z = k
	A = l
	B = p
	C = q
	D = h
	E = i
	F = gG
	goto a
a5:
	if gB != 0 {
		bq = gB
		br = gC
		bs = e
		bt = gD
		bu = p
		bv = gE
		bw = gF
		goto r
	}
	aY = gC
	aZ = e
	a0 = gD
	a1 = p
	a2 = h
	a3 = i
	a4 = gE
	a5 = gF
	a6 = 0
	goto f
a6:
	if og == 0 {
		goto a2
	}
	if fx != 0 {
		oj = dP
		goto a7
	}
	oh = 0
	oi = m.Env.PyObject_IsTrue(m, n)
	a = m.M
	if oh <= oi {
		oj = oi
		goto a7
	}
	r = b
	s = g
	t = 913
	u = n
	v = e
	w = f
	x = j
	y = d
	z = k
	A = l
	B = p
	C = q
	D = h
	E = i
	F = oh
	goto a
g:
	if ad != 0 {
		goto dN
	}
	r = b
	s = g
	t = 925
	u = n
	v = e
	w = f
	x = j
	y = d
	z = k
	A = l
	B = p
	C = q
	D = h
	E = i
	F = fF
	goto a
a8:
	r = b
	s = g
	t = 929
	u = n
	v = e
	w = f
	x = j
	y = d
	z = k
	A = l
	B = p
	C = q
	D = h
	E = i
	F = 0
	goto a
e:
	vr = m.G1
	l9 = *(*int32)(unsafe.Add(a, uint32(vr)+uint32(_consts[67])))
	if H == l9 {
		goto a9
	}
	ma = *(*int32)(unsafe.Add(a, uint32(H)+4))
	vs = m.G12
	if ma != vs {
		goto dO
	}
	vt = *(*int32)(unsafe.Add(a, uint32(H)+8))
	if vt&-6 != 10 {
		goto dP
	}
	vu = *(*int32)(unsafe.Add(a, uint32(H)+12))
	f7 = base.B2i32(vu != 1)
ba:
	if f7 == 0 {
		goto a9
	}
dP:
	f8 = 0
	mc = Fn3002(m, b, H)
	a = m.M
	if f8 <= mc {
		goto dQ
	}
	Q = b
	R = 944
	S = f8
c:
	r = Q
	s = g
	t = R
	u = n
	v = e
	w = f
	x = j
	y = d
	z = k
	A = l
	B = G
	C = q
	D = h
	E = H
	F = S
	goto a
bb:
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	H = l8
	goto e
bc:
	lZ = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < lZ {
		goto dR
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = lZ + 1
dR:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = b
	l3 = m.G1
	vp = *(*int32)(unsafe.Add(a, uint32(l3)+uint32(_consts[71])))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = vp
	vq = *(*int32)(unsafe.Add(a, uint32(l3)+uint32(_consts[72])))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l1
	cc = m.Env.PyObject_VectorcallMethod(m, vq, c+16, int32(-2147483644), int32(0))
	a = m.M
	l4 = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < l4 {
		goto bd
	}
	l5 = l4 + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = l5
	if l5 != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, l1)
	a = m.M
bd:
	if cc != 0 {
		goto dS
	}
	r = b
	s = g
	t = 940
	u = n
	v = e
	w = f
	x = j
	y = d
	z = k
	A = l
	B = G
	C = q
	D = h
	E = i
	F = dT
	goto a
be:
	lT = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < lT {
		goto dT
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = lT + 1
dT:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = G
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = b
	lU = m.G1
	vn = *(*int32)(unsafe.Add(a, uint32(lU)+uint32(_consts[71])))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = vn
	vo = *(*int32)(unsafe.Add(a, uint32(lU)+uint32(_consts[72])))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l1
	cb = m.Env.PyObject_VectorcallMethod(m, vo, c+16, int32(-2147483644), int32(0))
	a = m.M
	lV = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < lV {
		goto bf
	}
	lW = lV + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = lW
	if lW != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, l1)
	a = m.M
bf:
	if cb != 0 {
		goto dU
	}
	r = b
	s = g
	t = 938
	u = n
	v = e
	w = f
	x = j
	y = d
	z = k
	A = l
	B = G
	C = q
	D = h
	E = i
	F = dT
	goto a
V:
	if f6 == 0 {
		goto bc
	}
	goto be
bg:
	r = b
	s = g
	t = 990
	u = n
	v = e
	w = f
	x = j
	y = d
	z = k
	A = l
	B = p
	C = q
	D = h
	E = i
	F = 0
	goto a
W:
	fW = 0
	fX = 1003
	kT = Fn3000(m, aN, l2)
	a = m.M
	if kT < fW {
		cy = aN
		cz = fX
		cA = e
		cB = o
		cC = fW
		goto j
	}
	kU = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < kU {
		goto bh
	}
	kV = kU + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = kV
	if kV != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
bh:
	if kT == 0 {
		goto bi
	}
	kW = *(*int32)(unsafe.Add(a, uint32(o)+4))
	uF = m.G12
	uG = m.G1
	bi = *(*int32)(unsafe.Add(a, uint32(uG)+uint32(_consts[70])))
	if kW != uF {
		goto dV
	}
	fY = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if fY&1 == 0 {
		goto dW
	}
	kX = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < kX {
		ah = bi
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(bi))) = kX + 1
	ah = bi
bj:
	k2 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	k3 = *(*int32)(unsafe.Add(a, uint32(k2)+52))
	k4 = *(*int32)(unsafe.Add(a, uint32(k2)+56))
	if k4 == 0 {
		goto bk
	}
	k5 = *(*int32)(unsafe.Add(a, uint32(k4)+4))
	if k5 == 0 {
		goto bk
	}
	uQ = m.T0[k5].(func(*base.Module, int32, int32) int32)(m, l1, ah)
	a = m.M
	ai = uQ
bl:
	if ai == 0 {
		cy = ah
		cz = fX
		cA = e
		cB = o
		cC = fW
		goto j
	}
	k6 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < k6 {
		goto bm
	}
	k7 = k6 + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = k7
	if k7 != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
bm:
	k8 = m.G1
	uU = *(*int32)(unsafe.Add(a, uint32(k8)+uint32(_consts[55])))
	fZ = *(*int32)(unsafe.Add(a, uint32(k8)+uint32(_consts[69])))
	uV = *(*int32)(unsafe.Add(a, uint32(fZ)+12))
	b4 = m.Env.X_PyDict_GetItem_KnownHash(m, uU, fZ, uV)
	a = m.M
	if b4 == 0 {
		goto dX
	}
	k9 = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < k9 {
		aO = b4
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(b4))) = k9 + 1
	aO = b4
bn:
	lc = 0
	ld = Fn3002(m, ai, aO)
	a = m.M
	if lc <= ld {
		goto dY
	}
	bq = aO
	br = fX
	bs = e
	bt = 0
	bu = o
	bv = lc
	bw = ai
	goto r
k:
	if bh != 0 {
		aN = bh
		goto W
	}
	r = b
	s = g
	t = 1003
	u = n
	v = e
	w = f
	x = j
	y = d
	z = k
	A = l
	B = o
	C = q
	D = h
	E = i
	F = kt
	goto a
dZ:
	kR = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if ky != 0 {
		goto d0
	}
	kS = kR
d1:
	uE = m.Env.PyLong_FromLong(m, kS+1)
	a = m.M
	bh = uE
	goto k
bo:
	kA = 0
	kB = Fn3002(m, b, l2)
	a = m.M
	if kA <= kB {
		goto d2
	}
	r = b
	s = g
	t = 1013
	u = n
	v = e
	w = f
	x = j
	y = d
	z = k
	A = l
	B = o
	C = q
	D = h
	E = i
	F = kA
	goto a
bp:
	j6 = 0
	j7 = Fn3002(m, b, o)
	a = m.M
	if j6 <= j7 {
		goto d3
	}
	r = b
	s = g
	t = 998
	u = n
	v = e
	w = f
	x = j
	y = d
	z = k
	A = l
	B = o
	C = q
	D = h
	E = i
	F = j6
	goto a
X:
	if fN == 0 {
		goto bo
	}
	goto bp
d4:
	j4 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if iM != 0 {
		goto d5
	}
	j5 = j4
d6:
	un = m.Env.PyLong_FromLong(m, j5+-1)
	a = m.M
	ad = un
	goto g
dB:
	tC = m.G1
	fH = *(*int32)(unsafe.Add(a, uint32(tC)+uint32(_consts[73])))
	tD = *(*int32)(unsafe.Add(a, uint32(fH)+12))
	bV = m.Env.X_PyDict_GetItem_KnownHash(m, ip, fH, tD)
	a = m.M
	if bV == 0 {
		goto d7
	}
	iO = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < iO {
		aH = bV
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(bV))) = iO + 1
	aH = bV
bq:
	iR = 0
	iS = Fn2976(m, g, aH)
	a = m.M
	if iR <= iS {
		goto d8
	}
	cy = aH
	cz = 929
	cA = e
	cB = p
	cC = iR
	goto j
dC:
	ir = m.Env.PyErr_Occurred(m)
	a = m.M
	if ir == 0 {
		goto d9
	}
	ti = m.G18
	tj = *(*int32)(unsafe.Add(a, uint32(ti)))
	tk = m.Env.PyErr_GivenExceptionMatches(m, ir, tj)
	a = m.M
	if tk == 0 {
		goto aA
	}
	m.Env.PyErr_Clear(m)
	a = m.M
d9:
	is = Fn2797(m, fB)
	a = m.M
	if is == 0 {
		goto aA
	}
	aF = is
	goto aW
dD:
	iv = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < iv {
		goto br
	}
	iw = iv + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = iw
	if iw != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
br:
	if iu == 0 {
		goto ea
	}
	tl = m.G9
	if e == tl {
		goto bs
	}
	tm = m.G10
	if e == tm {
		goto bs
	}
	tn = m.G5
	if e != tn {
		goto eb
	}
bs:
	to = m.G9
	og = base.B2i32(e == to)
	goto a6
ea:
	iz = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < iz {
		goto ec
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = iz + 1
ec:
	tp = *(*int32)(unsafe.Add(a, uint32(j)+4))
	tq = m.G23
	if tp == tq {
		goto ed
	}
	at = 0
	dQ = be
	dR = -2147483648
	aG = j
Y:
	fE = 0
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = fE
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = at
	dS = Fn2784(m, aG, dQ, dR, fE)
	a = m.M
	if at == fE {
		goto Z
	}
	iE = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < iE {
		goto Z
	}
	iF = iE + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = iF
	if iF != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
Z:
	iG = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < iG {
		goto bt
	}
	iH = iG + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = iH
	if iH != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
bt:
	fF = 0
	if dS != 0 {
		goto ee
	}
	r = b
	s = g
	t = 924
	u = n
	v = e
	w = f
	x = j
	y = d
	z = k
	A = l
	B = p
	C = q
	D = h
	E = i
	F = fF
	goto a
eb:
	ix = 0
	iy = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if ix <= iy {
		og = iy
		goto a6
	}
	r = b
	s = g
	t = 913
	u = n
	v = e
	w = f
	x = j
	y = d
	z = k
	A = l
	B = p
	C = q
	D = h
	E = i
	F = ix
	goto a
ed:
	bT = *(*int32)(unsafe.Add(a, uint32(j)+8))
	bU = *(*int32)(unsafe.Add(a, uint32(j)+12))
	iA = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < iA {
		goto ef
	}
	*(*int32)(unsafe.Add(a, uint32(bU))) = iA + 1
ef:
	iB = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < iB {
		goto eg
	}
	*(*int32)(unsafe.Add(a, uint32(bT))) = iB + 1
eg:
	fC = 1
	fD = c + 16
	iC = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < iC {
		at = bU
		dQ = fD
		dR = fC
		aG = bT
		goto Y
	}
	iD = iC + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = iD
	if iD != 0 {
		at = bU
		dQ = fD
		dR = fC
		aG = bT
		goto Y
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	at = bU
	dQ = fD
	dR = fC
	aG = bT
	goto Y
ee:
	iI = *(*int32)(unsafe.Add(a, uint32(dS)))
	if 1073741823 < iI {
		goto bu
	}
	iJ = iI + -1
	*(*int32)(unsafe.Add(a, uint32(dS))) = iJ
	if iJ != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, dS)
	a = m.M
bu:
	iK = *(*int32)(unsafe.Add(a, uint32(b)+4))
	tr = m.G12
	ts = m.G1
	iL = *(*int32)(unsafe.Add(a, uint32(ts)+uint32(_consts[70])))
	if iK != tr {
		goto eh
	}
	fG = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if fG&1 == 0 {
		goto ei
	}
	tt = m.Env.PyLong_FromLong(m, int32(-1))
	a = m.M
	ad = tt
	goto g
eh:
	tz = m.G34
	if iK != tz {
		goto ej
	}
	xV = *(*float64)(unsafe.Add(a, uint32(b)+8))
	tA = m.Env.PyFloat_FromDouble(m, base.F64_add(xV, float64(-1)))
	a = m.M
	ad = tA
	goto g
ei:
	iM = fG & 2
	iN = int32(uint32(fG) >> 3)
	if iN == 1 {
		goto d4
	}
	if iN != 2 {
		goto ek
	}
	xF = int64(*(*uint32)(unsafe.Add(a, uint32(b)+16)))
	xG = int64(*(*uint32)(unsafe.Add(a, uint32(b)+12)))
	rj = xF<<30 | xG
	if iM != 0 {
		goto el
	}
	rk = rj
em:
	tu = m.Env.PyLong_FromLongLong(m, rk+-1)
	a = m.M
	ad = tu
	goto g
ek:
	tv = m.G12
	tw = *(*int32)(unsafe.Add(a, uint32(tv)+48))
	tx = *(*int32)(unsafe.Add(a, uint32(tw)+4))
	ty = m.T0[tx].(func(*base.Module, int32, int32) int32)(m, b, iL)
	a = m.M
	ad = ty
	goto g
el:
	rk = 0 - rj
	goto em
ej:
	tB = m.Env.PyNumber_InPlaceSubtract(m, b, iL)
	a = m.M
	ad = tB
	goto g
d7:
	iP = m.Env.PyErr_Occurred(m)
	a = m.M
	if iP == 0 {
		goto en
	}
	tE = m.G18
	tF = *(*int32)(unsafe.Add(a, uint32(tE)))
	tG = m.Env.PyErr_GivenExceptionMatches(m, iP, tF)
	a = m.M
	if tG == 0 {
		goto a8
	}
	m.Env.PyErr_Clear(m)
	a = m.M
en:
	iQ = Fn2797(m, fH)
	a = m.M
	if iQ == 0 {
		goto a8
	}
	aH = iQ
	goto bq
d8:
	iT = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < iT {
		goto bv
	}
	iU = iT + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = iU
	if iU != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
bv:
	if iS == 0 {
		goto eo
	}
	iV = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < iV {
		goto ep
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = iV + 1
ep:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = b
	iW = m.G1
	tH = *(*int32)(unsafe.Add(a, uint32(iW)+uint32(_consts[74])))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = tH
	tI = *(*int32)(unsafe.Add(a, uint32(iW)+uint32(_consts[72])))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l1
	G = m.Env.PyObject_VectorcallMethod(m, tI, c+16, int32(-2147483644), int32(0))
	a = m.M
	iX = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < iX {
		goto bw
	}
	iY = iX + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = iY
	if iY != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, l1)
	a = m.M
bw:
	dT = 0
	if G != 0 {
		goto eq
	}
	r = b
	s = g
	t = 932
	u = n
	v = e
	w = f
	x = j
	y = d
	z = k
	A = l
	B = p
	C = q
	D = h
	E = i
	F = dT
	goto a
eo:
	i4 = m.G1
	tP = *(*int32)(unsafe.Add(a, uint32(i4)+uint32(_consts[55])))
	fI = *(*int32)(unsafe.Add(a, uint32(i4)+uint32(_consts[75])))
	tQ = *(*int32)(unsafe.Add(a, uint32(fI)+12))
	bW = m.Env.X_PyDict_GetItem_KnownHash(m, tP, fI, tQ)
	a = m.M
	if bW == 0 {
		goto er
	}
	i5 = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < i5 {
		aI = bW
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(bW))) = i5 + 1
	aI = bW
bx:
	i8 = 0
	i9 = Fn2976(m, g, aI)
	a = m.M
	if i8 <= i9 {
		goto es
	}
	cy = aI
	cz = 990
	cA = e
	cB = p
	cC = i8
	goto j
eq:
	iZ = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < iZ {
		goto by
	}
	i0 = iZ + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = i0
	if i0 != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
by:
	tJ = m.G1
	i1 = *(*int32)(unsafe.Add(a, uint32(tJ)+uint32(_consts[67])))
	if G == i1 {
		goto bc
	}
	i2 = *(*int32)(unsafe.Add(a, uint32(G)+4))
	tK = m.G12
	if i2 != tK {
		goto et
	}
	tL = *(*int32)(unsafe.Add(a, uint32(G)+8))
	if tL&-6 != 10 {
		goto be
	}
	tM = *(*int32)(unsafe.Add(a, uint32(G)+12))
	f6 = base.B2i32(tM != 1)
	goto V
et:
	tN = m.G34
	if i2 == tN {
		xW = *(*float64)(unsafe.Add(a, uint32(G)+8))
		f6 = base.F64_ne(xW, float64(-1))
		goto V
	}
	tO = m.Env.PyObject_RichCompare(m, G, i1, int32(3))
	a = m.M
	i3 = Fn2917(m, tO)
	a = m.M
	if 0 <= i3 {
		f6 = i3
		goto V
	}
	r = b
	s = g
	t = 937
	u = n
	v = e
	w = f
	x = j
	y = d
	z = k
	A = l
	B = G
	C = q
	D = h
	E = i
	F = 0
	goto a
er:
	i6 = m.Env.PyErr_Occurred(m)
	a = m.M
	if i6 == 0 {
		goto eu
	}
	tR = m.G18
	tS = *(*int32)(unsafe.Add(a, uint32(tR)))
	tT = m.Env.PyErr_GivenExceptionMatches(m, i6, tS)
	a = m.M
	if tT == 0 {
		goto bg
	}
	m.Env.PyErr_Clear(m)
	a = m.M
eu:
	i7 = Fn2797(m, fI)
	a = m.M
	if i7 == 0 {
		goto bg
	}
	aI = i7
	goto bx
es:
	ja = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < ja {
		goto bz
	}
	jb = ja + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = jb
	if jb != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
bz:
	if i9 == 0 {
		goto ev
	}
	fJ = 0
	jc = Fn3000(m, p, b)
	a = m.M
	if fJ <= jc {
		goto ew
	}
	r = b
	s = g
	t = 992
	u = n
	v = e
	w = f
	x = j
	y = d
	z = k
	A = l
	B = p
	C = q
	D = h
	E = i
	F = fJ
	goto a
ev:
	t2 = m.G1
	t3 = Fn3001(m, g)
	a = m.M
	t4 = *(*int32)(unsafe.Add(a, uint32(t2)+uint32(_consts[76])))
	ag = Fn2941(m, t3, t4)
	a = m.M
	if ag != 0 {
		goto ex
	}
	r = b
	s = g
	t = 1018
	u = n
	v = e
	w = f
	x = j
	y = d
	z = k
	A = l
	B = p
	C = q
	D = h
	E = i
	F = 0
	goto a
ew:
	if jc == 0 {
		o = p
		goto bA
	}
	jd = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < jd {
		goto ey
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = jd + 1
ey:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = b
	je = m.G1
	tU = *(*int32)(unsafe.Add(a, uint32(je)+uint32(_consts[74])))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = tU
	tV = *(*int32)(unsafe.Add(a, uint32(je)+uint32(_consts[72])))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l1
	jf = m.Env.PyObject_VectorcallMethod(m, tV, c+16, int32(-2147483644), int32(0))
	a = m.M
	jg = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < jg {
		goto bB
	}
	jh = jg + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = jh
	if jh != 0 {
		goto bB
	}
	m.Env.X_Py_Dealloc(m, l1)
	a = m.M
bB:
	if jf != 0 {
		goto ez
	}
	r = b
	s = g
	t = 993
	u = n
	v = e
	w = f
	x = j
	y = d
	z = k
	A = l
	B = p
	C = q
	D = h
	E = i
	F = fJ
	goto a
bA:
	tW = m.G1
	jk = *(*int32)(unsafe.Add(a, uint32(tW)+uint32(_consts[67])))
	if o == jk {
		goto bo
	}
	jl = *(*int32)(unsafe.Add(a, uint32(o)+4))
	tX = m.G12
	if jl != tX {
		goto eA
	}
	tY = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if tY&-6 != 10 {
		goto bp
	}
	tZ = *(*int32)(unsafe.Add(a, uint32(o)+12))
	fN = base.B2i32(tZ != 1)
	goto X
ez:
	ji = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ji {
		goto bC
	}
	jj = ji + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = jj
	if jj != 0 {
		goto bC
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
bC:
	o = jf
	goto bA
eA:
	t0 = m.G34
	if jl == t0 {
		xX = *(*float64)(unsafe.Add(a, uint32(o)+8))
		fN = base.F64_ne(xX, float64(-1))
		goto X
	}
	jm = 0
	t1 = m.Env.PyObject_RichCompare(m, o, jk, int32(3))
	a = m.M
	jn = Fn2917(m, t1)
	a = m.M
	if jm <= jn {
		fN = jn
		goto X
	}
	r = b
	s = g
	t = 997
	u = n
	v = e
	w = f
	x = j
	y = d
	z = k
	A = l
	B = o
	C = q
	D = h
	E = i
	F = jm
	goto a
ex:
	t5 = m.G1
	jo = 1018
	jp = 0
	t6 = Fn3001(m, b)
	a = m.M
	t7 = *(*int32)(unsafe.Add(a, uint32(t5)+uint32(_consts[76])))
	au = Fn2941(m, t6, t7)
	a = m.M
	if au == 0 {
		oZ = ag
		o0 = jo
		o1 = e
		o2 = jp
		o3 = p
		o4 = 0
		goto a1
	}
	jq = m.G1
	t8 = *(*int32)(unsafe.Add(a, uint32(jq)+uint32(_consts[77])))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = t8
	t9 = *(*int32)(unsafe.Add(a, uint32(jq)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = t9
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = ag
	jr = *(*int32)(unsafe.Add(a, uint32(ag)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = au
	ua = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	ub = *(*int32)(unsafe.Add(a, uint32(au)+8))
	js = *(*int32)(unsafe.Add(a, uint32(au)+16))
	jt = 25
	ju = 31
	jv = 2
	jw = 7
	Z = Fn2942(m, c+16, 4, ua+ub+29, js<<(uint(jt)%32)>>(uint(ju)%32)+int32(uint32(js)>>(uint(jv)%32))&jw|(jr<<(uint(jt)%32)>>(uint(ju)%32)+int32(uint32(jr)>>(uint(jv)%32))&jw))
	a = m.M
	if Z == 0 {
		bq = ag
		br = jo
		bs = e
		bt = jp
		bu = p
		bv = 0
		bw = au
		goto r
	}
	jx = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < jx {
		goto bD
	}
	jy = jx + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = jy
	if jy != 0 {
		goto bD
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
bD:
	jz = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < jz {
		goto bE
	}
	jA = jz + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = jA
	if jA != 0 {
		goto bE
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
bE:
	uc = m.G1
	jB = *(*int32)(unsafe.Add(a, uint32(uc)+uint32(_consts[79])))
	ud = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	jC = *(*int32)(unsafe.Add(a, uint32(ud)+72))
	if jC == 0 {
		goto eB
	}
	ue = m.T0[jC].(func(*base.Module, int32, int32) int32)(m, l0, jB)
	a = m.M
	X = ue
eC:
	jD = 1019
	if X == 0 {
		r = b
		s = g
		t = jD
		u = n
		v = e
		w = f
		x = j
		y = d
		z = k
		A = l
		B = p
		C = q
		D = h
		E = i
		F = Z
		goto a
	}
	jE = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < jE {
		goto eD
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = jE + 1
eD:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = Z
	ug = m.G1
	uh = *(*int32)(unsafe.Add(a, uint32(ug)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = X
	dU = m.Env.PyObject_VectorcallMethod(m, uh, c+4, int32(-2147483646), int32(0))
	a = m.M
	jF = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < jF {
		goto aa
	}
	fK = jF + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = fK
	if fK != 0 {
		jH = fK
		goto eE
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
	jG = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < jG {
		goto aa
	}
	jH = jG
eE:
	jI = jH + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = jI
	if jI != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
aa:
	if dU == 0 {
		r = b
		s = g
		t = jD
		u = n
		v = e
		w = f
		x = j
		y = d
		z = k
		A = l
		B = p
		C = q
		D = h
		E = i
		F = Z
		goto a
	}
	jJ = *(*int32)(unsafe.Add(a, uint32(dU)))
	if 1073741823 < jJ {
		goto bF
	}
	jK = jJ + -1
	*(*int32)(unsafe.Add(a, uint32(dU))) = jK
	if jK != 0 {
		goto bF
	}
	m.Env.X_Py_Dealloc(m, dU)
	a = m.M
bF:
	jL = 1020
	ui = m.G1
	uj = *(*int32)(unsafe.Add(a, uint32(ui)+uint32(_consts[81])))
	av = Fn2776(m, uj)
	a = m.M
	if av == 0 {
		r = b
		s = g
		t = jL
		u = n
		v = e
		w = f
		x = j
		y = d
		z = k
		A = l
		B = p
		C = q
		D = h
		E = i
		F = Z
		goto a
	}
	uk = *(*int32)(unsafe.Add(a, uint32(av)+4))
	ul = m.G23
	if uk == ul {
		goto eF
	}
	dV = 0
	bf = av
	jQ = -2147483647
	jR = c + 8
eG:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = Z
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = dV
	um = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(um)+uint32(_consts[82])))
	if aJ == 0 {
		jY = dV
		jZ = bf
		goto eH
	}
	jS = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < jS {
		goto eI
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = jS + 1
eI:
	bX = m.Env.PyObject_Vectorcall(m, bf, jR, jQ, aJ)
	a = m.M
	Fn2762(m, dV)
	a = m.M
	jT = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < jT {
		goto bG
	}
	jU = jT + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = jU
	if jU != 0 {
		goto bG
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
bG:
	jV = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < jV {
		goto bH
	}
	jW = jV + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = jW
	if jW != 0 {
		goto bH
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
bH:
	if bX != 0 {
		goto eJ
	}
	jX = 0
	jY = jX
	jZ = jX
eH:
	gB = jY
	gC = 1020
	gD = 0
	gE = Z
	gF = jZ
	goto a5
eB:
	uf = m.Env.PyObject_GetAttr(m, l0, jB)
	a = m.M
	X = uf
	goto eC
eF:
	fL = *(*int32)(unsafe.Add(a, uint32(av)+8))
	fM = *(*int32)(unsafe.Add(a, uint32(av)+12))
	jM = *(*int32)(unsafe.Add(a, uint32(fM)))
	if 1073741823 < jM {
		goto eK
	}
	*(*int32)(unsafe.Add(a, uint32(fM))) = jM + 1
eK:
	jN = *(*int32)(unsafe.Add(a, uint32(fL)))
	if 1073741823 < jN {
		goto eL
	}
	*(*int32)(unsafe.Add(a, uint32(fL))) = jN + 1
eL:
	jO = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < jO {
		goto bI
	}
	jP = jO + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = jP
	if jP != 0 {
		goto bI
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
bI:
	dV = fM
	bf = fL
	jQ = 2
	jR = c + 4
	goto eG
eJ:
	j0 = 0
	Fn2831(m, bX, j0, j0)
	a = m.M
	j1 = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < j1 {
		r = b
		s = g
		t = jL
		u = n
		v = e
		w = f
		x = j
		y = d
		z = k
		A = l
		B = p
		C = q
		D = h
		E = i
		F = Z
		goto a
	}
	j2 = j1 + -1
	*(*int32)(unsafe.Add(a, uint32(bX))) = j2
	j3 = 1020
	if j2 == 0 {
		e3 = b
		e4 = g
		e5 = j3
		e6 = e
		e7 = f
		e8 = j
		e9 = d
		fa = k
		fb = l
		fc = p
		fd = q
		fe = h
		ff = i
		fg = Z
		fh = bX
		goto O
	}
	r = b
	s = g
	t = j3
	u = n
	v = e
	w = f
	x = j
	y = d
	z = k
	A = l
	B = p
	C = q
	D = h
	E = i
	F = Z
	goto a
d5:
	j5 = 0 - j4
	goto d6
d3:
	if j7 == 0 {
		goto s
	}
	j8 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < j8 {
		goto eM
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = j8 + 1
eM:
	uo = *(*int32)(unsafe.Add(a, uint32(k)+4))
	up = m.G23
	if uo == up {
		goto eN
	}
	aw = 0
	dW = aD
	dX = -2147483645
	aK = k
ab:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = o
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = b
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aw
	kd = 0
	dY = Fn2784(m, aK, dW, dX, kd)
	a = m.M
	if aw == kd {
		goto ac
	}
	ke = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < ke {
		goto ac
	}
	kf = ke + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = kf
	if kf != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
ac:
	kg = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < kg {
		goto bJ
	}
	kh = kg + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = kh
	if kh != 0 {
		goto bJ
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
bJ:
	if dY != 0 {
		goto eO
	}
	r = b
	s = g
	t = 999
	u = n
	v = e
	w = f
	x = j
	y = d
	z = k
	A = l
	B = o
	C = q
	D = h
	E = i
	F = 0
	goto a
s:
	kk = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < kk {
		goto eP
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = kk + 1
eP:
	uq = *(*int32)(unsafe.Add(a, uint32(l)+4))
	ur = m.G23
	if uq == ur {
		goto eQ
	}
	ax = 0
	dZ = be
	d0 = -2147483648
	aL = l
ad:
	fS = 0
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = fS
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = ax
	d1 = Fn2784(m, aL, dZ, d0, fS)
	a = m.M
	if ax == fS {
		goto ae
	}
	kp = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < kp {
		goto ae
	}
	kq = kp + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = kq
	if kq != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
ae:
	kr = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < kr {
		goto bK
	}
	ks = kr + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = ks
	if ks != 0 {
		goto bK
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
bK:
	kt = 0
	if d1 != 0 {
		goto eR
	}
	r = b
	s = g
	t = 1000
	u = n
	v = e
	w = f
	x = j
	y = d
	z = k
	A = l
	B = o
	C = q
	D = h
	E = i
	F = kt
	goto a
eN:
	bY = *(*int32)(unsafe.Add(a, uint32(k)+8))
	bZ = *(*int32)(unsafe.Add(a, uint32(k)+12))
	j9 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < j9 {
		goto eS
	}
	*(*int32)(unsafe.Add(a, uint32(bZ))) = j9 + 1
eS:
	ka = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < ka {
		goto eT
	}
	*(*int32)(unsafe.Add(a, uint32(bY))) = ka + 1
eT:
	fO = 4
	fP = c + 16
	kb = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < kb {
		aw = bZ
		dW = fP
		dX = fO
		aK = bY
		goto ab
	}
	kc = kb + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = kc
	if kc != 0 {
		aw = bZ
		dW = fP
		dX = fO
		aK = bY
		goto ab
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	aw = bZ
	dW = fP
	dX = fO
	aK = bY
	goto ab
eO:
	ki = *(*int32)(unsafe.Add(a, uint32(dY)))
	if 1073741823 < ki {
		goto s
	}
	kj = ki + -1
	*(*int32)(unsafe.Add(a, uint32(dY))) = kj
	if kj != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, dY)
	a = m.M
	goto s
eQ:
	b0 = *(*int32)(unsafe.Add(a, uint32(l)+8))
	b1 = *(*int32)(unsafe.Add(a, uint32(l)+12))
	kl = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < kl {
		goto eU
	}
	*(*int32)(unsafe.Add(a, uint32(b1))) = kl + 1
eU:
	km = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < km {
		goto eV
	}
	*(*int32)(unsafe.Add(a, uint32(b0))) = km + 1
eV:
	fQ = 1
	fR = c + 16
	kn = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < kn {
		ax = b1
		dZ = fR
		d0 = fQ
		aL = b0
		goto ad
	}
	ko = kn + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ko
	if ko != 0 {
		ax = b1
		dZ = fR
		d0 = fQ
		aL = b0
		goto ad
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	ax = b1
	dZ = fR
	d0 = fQ
	aL = b0
	goto ad
eR:
	ku = *(*int32)(unsafe.Add(a, uint32(d1)))
	if 1073741823 < ku {
		goto bL
	}
	kv = ku + -1
	*(*int32)(unsafe.Add(a, uint32(d1))) = kv
	if kv != 0 {
		goto bL
	}
	m.Env.X_Py_Dealloc(m, d1)
	a = m.M
bL:
	kw = *(*int32)(unsafe.Add(a, uint32(o)+4))
	us = m.G12
	ut = m.G1
	bg = *(*int32)(unsafe.Add(a, uint32(ut)+uint32(_consts[70])))
	if kw != us {
		goto eW
	}
	fT = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if fT&1 == 0 {
		goto eX
	}
	kx = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < kx {
		aN = bg
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(bg))) = kx + 1
	aN = bg
	goto W
eW:
	uz = m.G34
	if kw != uz {
		goto eY
	}
	xY = *(*float64)(unsafe.Add(a, uint32(o)+8))
	uA = m.Env.PyFloat_FromDouble(m, base.F64_add(xY, float64(1)))
	a = m.M
	bh = uA
	goto k
eX:
	ky = fT & 2
	kz = int32(uint32(fT) >> 3)
	if kz == 1 {
		goto dZ
	}
	if kz != 2 {
		goto eZ
	}
	xH = int64(*(*uint32)(unsafe.Add(a, uint32(o)+16)))
	xI = int64(*(*uint32)(unsafe.Add(a, uint32(o)+12)))
	rl = xH<<30 | xI
	if ky != 0 {
		goto e0
	}
	rm = rl
e1:
	uu = m.Env.PyLong_FromLongLong(m, rm+1)
	a = m.M
	bh = uu
	goto k
eZ:
	uv = m.G12
	uw = *(*int32)(unsafe.Add(a, uint32(uv)+48))
	ux = *(*int32)(unsafe.Add(a, uint32(uw)))
	uy = m.T0[ux].(func(*base.Module, int32, int32) int32)(m, o, bg)
	a = m.M
	bh = uy
	goto k
e0:
	rm = 0 - rl
	goto e1
eY:
	uB = m.Env.PyNumber_Add(m, o, bg)
	a = m.M
	bh = uB
	goto k
d2:
	if kB == 0 {
		goto t
	}
	kC = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < kC {
		goto e2
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = kC + 1
e2:
	uC = *(*int32)(unsafe.Add(a, uint32(k)+4))
	uD = m.G23
	if uC == uD {
		goto e3
	}
	ay = 0
	d2 = aD
	d3 = -2147483645
	aM = k
af:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = b
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = ay
	kH = 0
	d4 = Fn2784(m, aM, d2, d3, kH)
	a = m.M
	if ay == kH {
		goto ag
	}
	kI = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < kI {
		goto ag
	}
	kJ = kI + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = kJ
	if kJ != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
ag:
	kK = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < kK {
		goto bM
	}
	kL = kK + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = kL
	if kL != 0 {
		goto bM
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
bM:
	if d4 != 0 {
		goto e4
	}
	r = b
	s = g
	t = 1014
	u = n
	v = e
	w = f
	x = j
	y = d
	z = k
	A = l
	B = o
	C = q
	D = h
	E = i
	F = 0
	goto a
t:
	kO = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < kO {
		goto e5
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = kO + 1
e5:
	kP = *(*int32)(unsafe.Add(a, uint32(b)))
	if kP <= 1073741823 {
		goto e6
	}
	J = g
	K = e
	L = o
	N = h
	O = i
	I = l2
	goto b
e3:
	b2 = *(*int32)(unsafe.Add(a, uint32(k)+8))
	b3 = *(*int32)(unsafe.Add(a, uint32(k)+12))
	kD = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < kD {
		goto e7
	}
	*(*int32)(unsafe.Add(a, uint32(b3))) = kD + 1
e7:
	kE = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < kE {
		goto e8
	}
	*(*int32)(unsafe.Add(a, uint32(b2))) = kE + 1
e8:
	fU = 4
	fV = c + 16
	kF = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < kF {
		ay = b3
		d2 = fV
		d3 = fU
		aM = b2
		goto af
	}
	kG = kF + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = kG
	if kG != 0 {
		ay = b3
		d2 = fV
		d3 = fU
		aM = b2
		goto af
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	ay = b3
	d2 = fV
	d3 = fU
	aM = b2
	goto af
e4:
	kM = *(*int32)(unsafe.Add(a, uint32(d4)))
	if 1073741823 < kM {
		goto t
	}
	kN = kM + -1
	*(*int32)(unsafe.Add(a, uint32(d4))) = kN
	if kN != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, d4)
	a = m.M
	goto t
e6:
	kQ = kP + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = kQ
	if kQ == 0 {
		am = b
		an = g
		ao = e
		ap = o
		aq = h
		ar = i
		as = l2
		goto d
	}
	J = g
	K = e
	L = o
	N = h
	O = i
	I = l2
	goto b
d0:
	kS = 0 - kR
	goto d1
bN:
	lS = 0
	c4 = b
	c5 = g
	c6 = 1003
	c7 = e
	c8 = f
	c9 = j
	da = d
	db = k
	dc = l
	dd = o
	de = q
	df = h
	dg = i
	dh = lS
	di = ai
	dj = lS
	goto au
bO:
	r = o
	s = g
	t = 1006
	u = n
	v = e
	w = f
	x = j
	y = d
	z = k
	A = l
	B = o
	C = q
	D = h
	E = i
	F = lr
	goto a
bi:
	lD = *(*int32)(unsafe.Add(a, uint32(o)+4))
	u6 = m.G12
	u7 = m.G1
	lE = *(*int32)(unsafe.Add(a, uint32(u7)+uint32(_consts[70])))
	if lD != u6 {
		goto e9
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if f4&1 == 0 {
		goto fa
	}
	u8 = m.Env.PyLong_FromLong(m, int32(-1))
	a = m.M
	aa = u8
l:
	lJ = 0
	if aa != 0 {
		goto fb
	}
	r = b
	s = g
	t = 1008
	u = n
	v = e
	w = f
	x = j
	y = d
	z = k
	A = l
	B = o
	C = q
	D = h
	E = i
	F = lJ
	goto a
m:
	if bj != 0 {
		ah = bj
		goto bj
	}
	r = b
	s = g
	t = 1003
	u = n
	v = e
	w = f
	x = j
	y = d
	z = k
	A = l
	B = o
	C = q
	D = h
	E = i
	F = 0
	goto a
fc:
	k0 = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if kY != 0 {
		goto fd
	}
	k1 = k0
fe:
	uP = m.Env.PyLong_FromLong(m, k1+1)
	a = m.M
	bj = uP
	goto m
dV:
	uM = m.G34
	if kW != uM {
		goto ff
	}
	xZ = *(*float64)(unsafe.Add(a, uint32(o)+8))
	uN = m.Env.PyFloat_FromDouble(m, base.F64_add(xZ, float64(1)))
	a = m.M
	bj = uN
	goto m
dW:
	kY = fY & 2
	kZ = int32(uint32(fY) >> 3)
	if kZ == 1 {
		goto fc
	}
	if kZ != 2 {
		goto fg
	}
	xJ = int64(*(*uint32)(unsafe.Add(a, uint32(o)+16)))
	xK = int64(*(*uint32)(unsafe.Add(a, uint32(o)+12)))
	rn = xJ<<30 | xK
	if kY != 0 {
		goto fh
	}
	ro = rn
fi:
	uH = m.Env.PyLong_FromLongLong(m, ro+1)
	a = m.M
	bj = uH
	goto m
fg:
	uI = m.G12
	uJ = *(*int32)(unsafe.Add(a, uint32(uI)+48))
	uK = *(*int32)(unsafe.Add(a, uint32(uJ)))
	uL = m.T0[uK].(func(*base.Module, int32, int32) int32)(m, o, bi)
	a = m.M
	bj = uL
	goto m
fh:
	ro = 0 - rn
	goto fi
ff:
	uO = m.Env.PyNumber_Add(m, o, bi)
	a = m.M
	bj = uO
	goto m
fd:
	k1 = 0 - k0
	goto fe
bk:
	if k3 == 0 {
		goto fj
	}
	uR = *(*int32)(unsafe.Add(a, uint32(k3)+12))
	if uR != 0 {
		uS = Fn2802(m, l1, ah)
		a = m.M
		ai = uS
		goto bl
	}
fj:
	uT = Fn2803(m, l1, ah)
	a = m.M
	ai = uT
	goto bl
dX:
	la = m.Env.PyErr_Occurred(m)
	a = m.M
	if la == 0 {
		goto fk
	}
	uW = m.G18
	uX = *(*int32)(unsafe.Add(a, uint32(uW)))
	uY = m.Env.PyErr_GivenExceptionMatches(m, la, uX)
	a = m.M
	if uY == 0 {
		goto bN
	}
	m.Env.PyErr_Clear(m)
	a = m.M
fk:
	lb = Fn2797(m, fZ)
	a = m.M
	if lb == 0 {
		goto bN
	}
	aO = lb
	goto bn
dY:
	le = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < le {
		goto bP
	}
	lf = le + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = lf
	if lf != 0 {
		goto bP
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
bP:
	lg = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < lg {
		goto bQ
	}
	lh = lg + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = lh
	if lh != 0 {
		goto bQ
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
bQ:
	if ld == 0 {
		goto bi
	}
	li = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < li {
		goto fl
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = li + 1
fl:
	uZ = *(*int32)(unsafe.Add(a, uint32(j)+4))
	u0 = m.G23
	if uZ == u0 {
		goto fm
	}
	az = 0
	d5 = be
	d6 = -2147483648
	aP = j
ah:
	f2 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = f2
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = az
	d7 = Fn2784(m, aP, d5, d6, f2)
	a = m.M
	if az == f2 {
		goto ai
	}
	ln = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < ln {
		goto ai
	}
	lo = ln + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = lo
	if lo != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
ai:
	lp = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < lp {
		goto bR
	}
	lq = lp + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = lq
	if lq != 0 {
		goto bR
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
bR:
	lr = 0
	if d7 != 0 {
		goto fn
	}
	r = b
	s = g
	t = 1004
	u = n
	v = e
	w = f
	x = j
	y = d
	z = k
	A = l
	B = o
	C = q
	D = h
	E = i
	F = lr
	goto a
fm:
	b5 = *(*int32)(unsafe.Add(a, uint32(j)+8))
	b6 = *(*int32)(unsafe.Add(a, uint32(j)+12))
	lj = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < lj {
		goto fo
	}
	*(*int32)(unsafe.Add(a, uint32(b6))) = lj + 1
fo:
	lk = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < lk {
		goto fp
	}
	*(*int32)(unsafe.Add(a, uint32(b5))) = lk + 1
fp:
	f0 = 1
	f1 = c + 16
	ll = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ll {
		az = b6
		d5 = f1
		d6 = f0
		aP = b5
		goto ah
	}
	lm = ll + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = lm
	if lm != 0 {
		az = b6
		d5 = f1
		d6 = f0
		aP = b5
		goto ah
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	az = b6
	d5 = f1
	d6 = f0
	aP = b5
	goto ah
fn:
	ls = *(*int32)(unsafe.Add(a, uint32(d7)))
	if 1073741823 < ls {
		goto bS
	}
	lt = ls + -1
	*(*int32)(unsafe.Add(a, uint32(d7))) = lt
	if lt != 0 {
		goto bS
	}
	m.Env.X_Py_Dealloc(m, d7)
	a = m.M
bS:
	lu = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < lu {
		goto fq
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = lu + 1
fq:
	lv = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < lv {
		goto bT
	}
	lw = lv + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = lw
	if lw != 0 {
		goto bT
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
bT:
	lx = m.G1
	u1 = *(*int32)(unsafe.Add(a, uint32(lx)+uint32(_consts[55])))
	f3 = *(*int32)(unsafe.Add(a, uint32(lx)+uint32(_consts[73])))
	u2 = *(*int32)(unsafe.Add(a, uint32(f3)+12))
	b7 = m.Env.X_PyDict_GetItem_KnownHash(m, u1, f3, u2)
	a = m.M
	if b7 == 0 {
		goto fr
	}
	ly = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < ly {
		b8 = b7
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(b7))) = ly + 1
	b8 = b7
bU:
	lB = *(*int32)(unsafe.Add(a, uint32(g)))
	if lB <= 1073741823 {
		goto fs
	}
	J = b8
	K = e
	L = o
	N = h
	O = i
	I = o
	goto b
fr:
	lz = m.Env.PyErr_Occurred(m)
	a = m.M
	if lz == 0 {
		goto ft
	}
	u3 = m.G18
	u4 = *(*int32)(unsafe.Add(a, uint32(u3)))
	u5 = m.Env.PyErr_GivenExceptionMatches(m, lz, u4)
	a = m.M
	if u5 == 0 {
		goto bO
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ft:
	lA = Fn2797(m, f3)
	a = m.M
	if lA == 0 {
		goto bO
	}
	b8 = lA
	goto bU
fs:
	lC = lB + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = lC
	if lC == 0 {
		am = g
		an = b8
		ao = e
		ap = o
		aq = h
		ar = i
		as = o
		goto d
	}
	J = b8
	K = e
	L = o
	N = h
	O = i
	I = o
	goto b
fu:
	lH = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if lF != 0 {
		goto fv
	}
	lI = lH
fw:
	vh = m.Env.PyLong_FromLong(m, lI+-1)
	a = m.M
	aa = vh
	goto l
e9:
	ve = m.G34
	if lD != ve {
		goto fx
	}
	x0 = *(*float64)(unsafe.Add(a, uint32(o)+8))
	vf = m.Env.PyFloat_FromDouble(m, base.F64_add(x0, float64(-1)))
	a = m.M
	aa = vf
	goto l
fa:
	lF = f4 & 2
	lG = int32(uint32(f4) >> 3)
	if lG == 1 {
		goto fu
	}
	if lG != 2 {
		goto fy
	}
	xL = int64(*(*uint32)(unsafe.Add(a, uint32(o)+16)))
	xM = int64(*(*uint32)(unsafe.Add(a, uint32(o)+12)))
	rp = xL<<30 | xM
	if lF != 0 {
		goto fz
	}
	rq = rp
fA:
	u9 = m.Env.PyLong_FromLongLong(m, rq+-1)
	a = m.M
	aa = u9
	goto l
fy:
	va = m.G12
	vb = *(*int32)(unsafe.Add(a, uint32(va)+48))
	vc = *(*int32)(unsafe.Add(a, uint32(vb)+4))
	vd = m.T0[vc].(func(*base.Module, int32, int32) int32)(m, o, lE)
	a = m.M
	aa = vd
	goto l
fz:
	rq = 0 - rp
	goto fA
fx:
	vg = m.Env.PyNumber_Subtract(m, o, lE)
	a = m.M
	aa = vg
	goto l
fv:
	lI = 0 - lH
	goto fw
fb:
	lK = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < lK {
		goto bV
	}
	lL = lK + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = lL
	if lL != 0 {
		goto bV
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
bV:
	lM = m.G1
	vi = *(*int32)(unsafe.Add(a, uint32(lM)+uint32(_consts[55])))
	f5 = *(*int32)(unsafe.Add(a, uint32(lM)+uint32(_consts[68])))
	vj = *(*int32)(unsafe.Add(a, uint32(f5)+12))
	b9 = m.Env.X_PyDict_GetItem_KnownHash(m, vi, f5, vj)
	a = m.M
	if b9 == 0 {
		goto fB
	}
	lN = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < lN {
		ca = b9
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(b9))) = lN + 1
	ca = b9
bW:
	lQ = *(*int32)(unsafe.Add(a, uint32(g)))
	if lQ <= 1073741823 {
		goto fC
	}
	J = ca
	K = e
	L = o
	N = h
	O = i
	I = aa
	goto b
bX:
	r = aa
	s = g
	t = 1009
	u = n
	v = e
	w = f
	x = j
	y = d
	z = k
	A = l
	B = o
	C = q
	D = h
	E = i
	F = lJ
	goto a
fB:
	lO = m.Env.PyErr_Occurred(m)
	a = m.M
	if lO == 0 {
		goto fD
	}
	vk = m.G18
	vl = *(*int32)(unsafe.Add(a, uint32(vk)))
	vm = m.Env.PyErr_GivenExceptionMatches(m, lO, vl)
	a = m.M
	if vm == 0 {
		goto bX
	}
	m.Env.PyErr_Clear(m)
	a = m.M
fD:
	lP = Fn2797(m, f5)
	a = m.M
	if lP == 0 {
		goto bX
	}
	ca = lP
	goto bW
fC:
	lR = lQ + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = lR
	if lR == 0 {
		am = g
		an = ca
		ao = e
		ap = o
		aq = h
		ar = i
		as = aa
		goto d
	}
	J = ca
	K = e
	L = o
	N = h
	O = i
	I = aa
	goto b
dU:
	if i == 0 {
		H = cb
		goto e
	}
	lX = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < lX {
		H = cb
		goto e
	}
	lY = lX + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = lY
	if lY == 0 {
		l8 = cb
		goto bb
	}
	H = cb
	goto e
dS:
	if i == 0 {
		H = cc
		goto e
	}
	l6 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < l6 {
		H = cc
		goto e
	}
	l7 = l6 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = l7
	if l7 != 0 {
		H = cc
		goto e
	}
	l8 = cc
	goto bb
aj:
	r = b
	s = g
	t = gv
	u = n
	v = e
	w = f
	x = j
	y = d
	z = k
	A = l
	B = G
	C = q
	D = h
	E = H
	F = 0
	goto a
bY:
	Q = H
	R = 951
	S = f8
	goto c
a9:
	if fx != 0 {
		mz = dP
		goto bZ
	}
	my = m.Env.PyObject_IsTrue(m, n)
	a = m.M
	if 0 <= my {
		mz = my
		goto bZ
	}
	gv = 954
	goto aj
dO:
	vv = m.G34
	if ma == vv {
		x1 = *(*float64)(unsafe.Add(a, uint32(H)+8))
		f7 = base.F64_ne(x1, float64(-1))
		goto ba
	}
	vw = m.Env.PyObject_RichCompare(m, H, l9, int32(3))
	a = m.M
	mb = Fn2917(m, vw)
	a = m.M
	if 0 <= mb {
		f7 = mb
		goto ba
	}
	gv = 942
	goto aj
dQ:
	if mc == 0 {
		goto u
	}
	md = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < md {
		goto fE
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = md + 1
fE:
	vx = *(*int32)(unsafe.Add(a, uint32(d)+4))
	vy = m.G23
	if vx == vy {
		goto fF
	}
	aA = 0
	aQ = d
	d8 = -2147483645
	d9 = aD
ak:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = H
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = b
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aA
	mi = 0
	ea = Fn2784(m, aQ, d9, d8, mi)
	a = m.M
	if aA == mi {
		goto al
	}
	mj = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < mj {
		goto al
	}
	mk = mj + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = mk
	if mk != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
al:
	ml = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < ml {
		goto b0
	}
	mm = ml + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = mm
	if mm != 0 {
		goto b0
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
b0:
	if ea != 0 {
		goto fG
	}
	Q = b
	R = 945
	S = 0
	goto c
u:
	mp = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < mp {
		goto fH
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = mp + 1
fH:
	mq = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < mq {
		goto b1
	}
	mr = mq + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = mr
	if mr != 0 {
		goto b1
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
b1:
	ms = m.G1
	vz = *(*int32)(unsafe.Add(a, uint32(ms)+uint32(_consts[55])))
	gb = *(*int32)(unsafe.Add(a, uint32(ms)+uint32(_consts[75])))
	vA = *(*int32)(unsafe.Add(a, uint32(gb)+12))
	cf = m.Env.X_PyDict_GetItem_KnownHash(m, vz, gb, vA)
	a = m.M
	if cf == 0 {
		goto fI
	}
	mt = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < mt {
		cg = cf
		goto b2
	}
	*(*int32)(unsafe.Add(a, uint32(cf))) = mt + 1
	cg = cf
b2:
	mw = *(*int32)(unsafe.Add(a, uint32(g)))
	if mw <= 1073741823 {
		goto fJ
	}
	J = cg
	K = e
	L = G
	N = h
	O = H
	I = H
	goto b
fF:
	cd = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ce = *(*int32)(unsafe.Add(a, uint32(d)+12))
	me = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < me {
		goto fK
	}
	*(*int32)(unsafe.Add(a, uint32(ce))) = me + 1
fK:
	mf = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < mf {
		goto fL
	}
	*(*int32)(unsafe.Add(a, uint32(cd))) = mf + 1
fL:
	f9 = 4
	ga = c + 16
	mg = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < mg {
		aA = ce
		aQ = cd
		d8 = f9
		d9 = ga
		goto ak
	}
	mh = mg + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = mh
	if mh != 0 {
		aA = ce
		aQ = cd
		d8 = f9
		d9 = ga
		goto ak
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	aA = ce
	aQ = cd
	d8 = f9
	d9 = ga
	goto ak
fG:
	mn = *(*int32)(unsafe.Add(a, uint32(ea)))
	if 1073741823 < mn {
		goto u
	}
	mo = mn + -1
	*(*int32)(unsafe.Add(a, uint32(ea))) = mo
	if mo != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, ea)
	a = m.M
	goto u
fI:
	mu = m.Env.PyErr_Occurred(m)
	a = m.M
	if mu == 0 {
		goto fM
	}
	vB = m.G18
	vC = *(*int32)(unsafe.Add(a, uint32(vB)))
	vD = m.Env.PyErr_GivenExceptionMatches(m, mu, vC)
	a = m.M
	if vD == 0 {
		goto bY
	}
	m.Env.PyErr_Clear(m)
	a = m.M
fM:
	mv = Fn2797(m, gb)
	a = m.M
	if mv == 0 {
		goto bY
	}
	cg = mv
	goto b2
fJ:
	mx = mw + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = mx
	if mx == 0 {
		am = g
		an = cg
		ao = e
		ap = G
		aq = h
		ar = H
		as = H
		goto d
	}
	J = cg
	K = e
	L = G
	N = h
	O = H
	I = H
	goto b
bZ:
	vE = m.G1
	eb = *(*int32)(unsafe.Add(a, uint32(vE)+uint32(_consts[67])))
	if mz != 0 {
		goto fN
	}
	if G == eb {
		goto b3
	}
	mA = *(*int32)(unsafe.Add(a, uint32(G)+4))
	vF = m.G12
	if mA != vF {
		goto fO
	}
	vG = *(*int32)(unsafe.Add(a, uint32(G)+8))
	if vG&-6 != 10 {
		goto fP
	}
	vH = *(*int32)(unsafe.Add(a, uint32(G)+12))
	gj = base.B2i32(vH != 1)
b4:
	if gj == 0 {
		goto b3
	}
fP:
	ng = 0
	nh = Fn3002(m, b, G)
	a = m.M
	if ng <= nh {
		goto fQ
	}
	Q = b
	R = 960
	S = ng
	goto c
h:
	if ac != 0 {
		goto fR
	}
	Q = b
	R = 964
	S = gq
	goto c
fS:
	nU = *(*int32)(unsafe.Add(a, uint32(G)+12))
	if nE != 0 {
		goto fT
	}
	nV = nU
fU:
	wi = m.Env.PyLong_FromLong(m, nV+-1)
	a = m.M
	ac = wi
	goto h
b5:
	J = g
	K = e
	L = G
	N = h
	O = H
	I = l2
	goto b
b3:
	nG = 0
	nH = Fn3002(m, b, l2)
	a = m.M
	if nG <= nH {
		goto fV
	}
	Q = b
	R = 969
	S = nG
	goto c
fN:
	if G == eb {
		goto b6
	}
	mD = *(*int32)(unsafe.Add(a, uint32(G)+4))
	vK = m.G12
	if mD != vK {
		goto fW
	}
	vL = *(*int32)(unsafe.Add(a, uint32(G)+8))
	if vL&-6 != 10 {
		goto fX
	}
	vM = *(*int32)(unsafe.Add(a, uint32(G)+12))
	gc = base.B2i32(vM != 1)
b7:
	if gc == 0 {
		goto b6
	}
fX:
	gd = 977
	vP = m.G1
	vQ = *(*int32)(unsafe.Add(a, uint32(vP)+uint32(_consts[81])))
	ab = Fn2776(m, vQ)
	a = m.M
	if ab == 0 {
		Q = b
		R = gd
		S = dT
		goto c
	}
	vR = m.G1
	mF = 0
	vS = Fn3001(m, b)
	a = m.M
	vT = *(*int32)(unsafe.Add(a, uint32(vR)+uint32(_consts[76])))
	bk = Fn2941(m, vS, vT)
	a = m.M
	if bk != 0 {
		goto fY
	}
	eq = ab
	er = 980
	es = e
	et = mF
	eu = G
	ev = h
	ew = H
	goto q
fO:
	vI = m.G34
	if mA == vI {
		x2 = *(*float64)(unsafe.Add(a, uint32(G)+8))
		gj = base.F64_ne(x2, float64(-1))
		goto b4
	}
	mB = 0
	vJ = m.Env.PyObject_RichCompare(m, G, eb, int32(3))
	a = m.M
	mC = Fn2917(m, vJ)
	a = m.M
	if mB <= mC {
		gj = mC
		goto b4
	}
	Q = b
	R = 959
	S = mB
	goto c
fZ:
	cF = bm
	cG = 977
	cH = e
	cI = bl
	cJ = G
	cK = h
	cL = H
	cM = 0
	cN = ec
	goto Q
b6:
	mZ = 0
	m0 = Fn3002(m, b, l2)
	a = m.M
	if mZ <= m0 {
		goto f0
	}
	Q = b
	R = 986
	S = mZ
	goto c
fW:
	vN = m.G34
	if mD == vN {
		x3 = *(*float64)(unsafe.Add(a, uint32(G)+8))
		gc = base.F64_ne(x3, float64(-1))
		goto b7
	}
	vO = m.Env.PyObject_RichCompare(m, G, eb, int32(3))
	a = m.M
	mE = Fn2917(m, vO)
	a = m.M
	if 0 <= mE {
		gc = mE
		goto b7
	}
	gv = 976
	goto aj
fY:
	vU = m.G1
	vV = *(*int32)(unsafe.Add(a, uint32(vU)+uint32(_consts[83])))
	bl = m.Env.PyUnicode_Concat(m, vV, bk)
	a = m.M
	if bl == 0 {
		cF = ab
		cG = 978
		cH = e
		cI = mF
		cJ = G
		cK = h
		cL = H
		cM = bk
		cN = 0
		goto Q
	}
	mG = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < mG {
		goto b8
	}
	mH = mG + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = mH
	if mH != 0 {
		goto b8
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
b8:
	vW = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	vX = m.G23
	if vW == vX {
		goto f1
	}
	ec = 0
	bm = ab
	mM = -2147483647
	mN = be
f2:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = b
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = bl
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = ec
	vY = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(vY)+uint32(_consts[82])))
	if aR == 0 {
		goto fZ
	}
	mO = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < mO {
		goto f3
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = mO + 1
f3:
	ch = m.Env.PyObject_Vectorcall(m, bm, mN, mM, aR)
	a = m.M
	Fn2762(m, ec)
	a = m.M
	mP = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < mP {
		goto b9
	}
	mQ = mP + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = mQ
	if mQ != 0 {
		goto b9
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
b9:
	mR = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < mR {
		goto ca
	}
	mS = mR + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = mS
	if mS != 0 {
		goto ca
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
ca:
	mT = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < mT {
		goto cb
	}
	mU = mT + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = mU
	if mU != 0 {
		goto cb
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
cb:
	if ch != 0 {
		goto f4
	}
	Q = b
	R = gd
	S = 0
	goto c
f1:
	ge = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	gf = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	mI = *(*int32)(unsafe.Add(a, uint32(gf)))
	if 1073741823 < mI {
		goto f5
	}
	*(*int32)(unsafe.Add(a, uint32(gf))) = mI + 1
f5:
	mJ = *(*int32)(unsafe.Add(a, uint32(ge)))
	if 1073741823 < mJ {
		goto f6
	}
	*(*int32)(unsafe.Add(a, uint32(ge))) = mJ + 1
f6:
	mK = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < mK {
		goto cc
	}
	mL = mK + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = mL
	if mL != 0 {
		goto cc
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
cc:
	ec = gf
	bm = ge
	mM = 2
	mN = c + 16
	goto f2
f4:
	gg = 0
	Fn2831(m, ch, gg, gg)
	a = m.M
	mV = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < mV {
		Q = b
		R = gd
		S = gg
		goto c
	}
	mW = mV + -1
	*(*int32)(unsafe.Add(a, uint32(ch))) = mW
	mX = 977
	mY = 0
	if mW != 0 {
		Q = b
		R = mX
		S = mY
		goto c
	}
	e3 = b
	e4 = g
	e5 = mX
	e6 = e
	e7 = f
	e8 = j
	e9 = d
	fa = k
	fb = l
	fc = G
	fd = q
	fe = h
	ff = H
	fg = mY
	fh = ch
	goto O
f0:
	if m0 == 0 {
		goto v
	}
	m1 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < m1 {
		goto f7
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = m1 + 1
f7:
	vZ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	v0 = m.G23
	if vZ == v0 {
		goto f8
	}
	aB = 0
	ed = -2147483645
	ee = aD
	aS = d
am:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = b
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aB
	m6 = 0
	ef = Fn2784(m, aS, ee, ed, m6)
	a = m.M
	if aB == m6 {
		goto an
	}
	m7 = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < m7 {
		goto an
	}
	m8 = m7 + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = m8
	if m8 != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
an:
	m9 = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < m9 {
		goto cd
	}
	na = m9 + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = na
	if na != 0 {
		goto cd
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
cd:
	if ef != 0 {
		goto f9
	}
	Q = b
	R = 987
	S = 0
	goto c
v:
	nd = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < nd {
		goto ga
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = nd + 1
ga:
	ne = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < ne {
		goto b5
	}
	nf = ne + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = nf
	if nf == 0 {
		am = b
		an = g
		ao = e
		ap = G
		aq = h
		ar = H
		as = l2
		goto d
	}
	J = g
	K = e
	L = G
	N = h
	O = H
	I = l2
	goto b
f8:
	ci = *(*int32)(unsafe.Add(a, uint32(d)+8))
	cj = *(*int32)(unsafe.Add(a, uint32(d)+12))
	m2 = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < m2 {
		goto gb
	}
	*(*int32)(unsafe.Add(a, uint32(cj))) = m2 + 1
gb:
	m3 = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < m3 {
		goto gc
	}
	*(*int32)(unsafe.Add(a, uint32(ci))) = m3 + 1
gc:
	gh = 4
	gi = c + 16
	m4 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < m4 {
		aB = cj
		ed = gh
		ee = gi
		aS = ci
		goto am
	}
	m5 = m4 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = m5
	if m5 != 0 {
		aB = cj
		ed = gh
		ee = gi
		aS = ci
		goto am
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	aB = cj
	ed = gh
	ee = gi
	aS = ci
	goto am
f9:
	nb = *(*int32)(unsafe.Add(a, uint32(ef)))
	if 1073741823 < nb {
		goto v
	}
	nc = nb + -1
	*(*int32)(unsafe.Add(a, uint32(ef))) = nc
	if nc != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, ef)
	a = m.M
	goto v
fQ:
	if nh == 0 {
		goto w
	}
	ni = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ni {
		goto gd
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ni + 1
gd:
	v1 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	v2 = m.G23
	if v1 == v2 {
		goto ge
	}
	aT = d
	cm = 0
	eg = aD
	eh = -2147483645
ao:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = G
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = b
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = cm
	ei = Fn2784(m, aT, eg, eh, 0)
	a = m.M
	Fn2762(m, cm)
	a = m.M
	nn = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < nn {
		goto ce
	}
	no = nn + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = no
	if no != 0 {
		goto ce
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
ce:
	if ei != 0 {
		goto gf
	}
	Q = b
	R = 961
	S = 0
	goto c
w:
	nr = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < nr {
		goto gg
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = nr + 1
gg:
	v3 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	v4 = m.G23
	if v3 == v4 {
		goto gh
	}
	aC = 0
	ej = -2147483648
	ek = be
	aU = l
ap:
	gp = 0
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = gp
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aC
	el = Fn2784(m, aU, ek, ej, gp)
	a = m.M
	if aC == gp {
		goto aq
	}
	nw = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < nw {
		goto aq
	}
	nx = nw + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = nx
	if nx != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
aq:
	ny = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < ny {
		goto cf
	}
	nz = ny + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = nz
	if nz != 0 {
		goto cf
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
cf:
	gq = 0
	if el != 0 {
		goto gi
	}
	Q = b
	R = 962
	S = gq
	goto c
ge:
	ck = *(*int32)(unsafe.Add(a, uint32(d)+8))
	cl = *(*int32)(unsafe.Add(a, uint32(d)+12))
	nj = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < nj {
		goto gj
	}
	*(*int32)(unsafe.Add(a, uint32(cl))) = nj + 1
gj:
	nk = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < nk {
		goto gk
	}
	*(*int32)(unsafe.Add(a, uint32(ck))) = nk + 1
gk:
	gk = 4
	gl = c + 16
	nl = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < nl {
		aT = ck
		cm = cl
		eg = gl
		eh = gk
		goto ao
	}
	nm = nl + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = nm
	if nm != 0 {
		aT = ck
		cm = cl
		eg = gl
		eh = gk
		goto ao
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	aT = ck
	cm = cl
	eg = gl
	eh = gk
	goto ao
gf:
	np = *(*int32)(unsafe.Add(a, uint32(ei)))
	if 1073741823 < np {
		goto w
	}
	nq = np + -1
	*(*int32)(unsafe.Add(a, uint32(ei))) = nq
	if nq != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, ei)
	a = m.M
	goto w
gh:
	cn = *(*int32)(unsafe.Add(a, uint32(l)+8))
	co = *(*int32)(unsafe.Add(a, uint32(l)+12))
	ns = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < ns {
		goto gl
	}
	*(*int32)(unsafe.Add(a, uint32(co))) = ns + 1
gl:
	nt = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < nt {
		goto gm
	}
	*(*int32)(unsafe.Add(a, uint32(cn))) = nt + 1
gm:
	gm = 1
	gn = c + 16
	nu = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < nu {
		aC = co
		ej = gm
		ek = gn
		aU = cn
		goto ap
	}
	nv = nu + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = nv
	if nv != 0 {
		aC = co
		ej = gm
		ek = gn
		aU = cn
		goto ap
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	aC = co
	ej = gm
	ek = gn
	aU = cn
	goto ap
gi:
	nA = *(*int32)(unsafe.Add(a, uint32(el)))
	if 1073741823 < nA {
		goto cg
	}
	nB = nA + -1
	*(*int32)(unsafe.Add(a, uint32(el))) = nB
	if nB != 0 {
		goto cg
	}
	m.Env.X_Py_Dealloc(m, el)
	a = m.M
cg:
	nC = *(*int32)(unsafe.Add(a, uint32(G)+4))
	v5 = m.G12
	v6 = m.G1
	nD = *(*int32)(unsafe.Add(a, uint32(v6)+uint32(_consts[70])))
	if nC != v5 {
		goto gn
	}
	gr = *(*int32)(unsafe.Add(a, uint32(G)+8))
	if gr&1 == 0 {
		goto gp
	}
	v7 = m.Env.PyLong_FromLong(m, int32(-1))
	a = m.M
	ac = v7
	goto h
gn:
	wd = m.G34
	if nC != wd {
		goto gq
	}
	x4 = *(*float64)(unsafe.Add(a, uint32(G)+8))
	we = m.Env.PyFloat_FromDouble(m, base.F64_add(x4, float64(-1)))
	a = m.M
	ac = we
	goto h
gp:
	nE = gr & 2
	nF = int32(uint32(gr) >> 3)
	if nF == 1 {
		goto fS
	}
	if nF != 2 {
		goto gr
	}
	xN = int64(*(*uint32)(unsafe.Add(a, uint32(G)+16)))
	xO = int64(*(*uint32)(unsafe.Add(a, uint32(G)+12)))
	rr = xN<<30 | xO
	if nE != 0 {
		goto gs
	}
	rs = rr
gt:
	v8 = m.Env.PyLong_FromLongLong(m, rs+-1)
	a = m.M
	ac = v8
	goto h
gr:
	v9 = m.G12
	wa = *(*int32)(unsafe.Add(a, uint32(v9)+48))
	wb = *(*int32)(unsafe.Add(a, uint32(wa)+4))
	wc = m.T0[wb].(func(*base.Module, int32, int32) int32)(m, G, nD)
	a = m.M
	ac = wc
	goto h
gs:
	rs = 0 - rr
	goto gt
gq:
	wf = m.Env.PyNumber_Subtract(m, G, nD)
	a = m.M
	ac = wf
	goto h
fV:
	if nH == 0 {
		goto x
	}
	nI = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < nI {
		goto gu
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = nI + 1
gu:
	wg = *(*int32)(unsafe.Add(a, uint32(d)+4))
	wh = m.G23
	if wg == wh {
		goto gv
	}
	aV = d
	cr = 0
	em = aD
	en = -2147483645
ar:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = b
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = cr
	eo = Fn2784(m, aV, em, en, 0)
	a = m.M
	Fn2762(m, cr)
	a = m.M
	nN = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < nN {
		goto ch
	}
	nO = nN + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = nO
	if nO != 0 {
		goto ch
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
ch:
	if eo != 0 {
		goto gw
	}
	Q = b
	R = 970
	S = 0
	goto c
x:
	nR = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < nR {
		goto gx
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = nR + 1
gx:
	nS = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < nS {
		goto b5
	}
	nT = nS + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = nT
	if nT == 0 {
		am = b
		an = g
		ao = e
		ap = G
		aq = h
		ar = H
		as = l2
		goto d
	}
	J = g
	K = e
	L = G
	N = h
	O = H
	I = l2
	goto b
gv:
	cp = *(*int32)(unsafe.Add(a, uint32(d)+8))
	cq = *(*int32)(unsafe.Add(a, uint32(d)+12))
	nJ = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < nJ {
		goto gy
	}
	*(*int32)(unsafe.Add(a, uint32(cq))) = nJ + 1
gy:
	nK = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < nK {
		goto gz
	}
	*(*int32)(unsafe.Add(a, uint32(cp))) = nK + 1
gz:
	gs = 4
	gt = c + 16
	nL = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < nL {
		aV = cp
		cr = cq
		em = gt
		en = gs
		goto ar
	}
	nM = nL + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = nM
	if nM != 0 {
		aV = cp
		cr = cq
		em = gt
		en = gs
		goto ar
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	aV = cp
	cr = cq
	em = gt
	en = gs
	goto ar
gw:
	nP = *(*int32)(unsafe.Add(a, uint32(eo)))
	if 1073741823 < nP {
		goto x
	}
	nQ = nP + -1
	*(*int32)(unsafe.Add(a, uint32(eo))) = nQ
	if nQ != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, eo)
	a = m.M
	goto x
fT:
	nV = 0 - nU
	goto fU
fR:
	nW = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < nW {
		goto ci
	}
	nX = nW + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = nX
	if nX != 0 {
		goto ci
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
ci:
	nY = m.G1
	wj = *(*int32)(unsafe.Add(a, uint32(nY)+uint32(_consts[55])))
	gu = *(*int32)(unsafe.Add(a, uint32(nY)+uint32(_consts[68])))
	wk = *(*int32)(unsafe.Add(a, uint32(gu)+12))
	cs = m.Env.X_PyDict_GetItem_KnownHash(m, wj, gu, wk)
	a = m.M
	if cs == 0 {
		goto gA
	}
	nZ = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < nZ {
		ct = cs
		goto cj
	}
	*(*int32)(unsafe.Add(a, uint32(cs))) = nZ + 1
	ct = cs
cj:
	n2 = *(*int32)(unsafe.Add(a, uint32(g)))
	if n2 <= 1073741823 {
		goto gB
	}
	J = ct
	K = e
	L = G
	N = h
	O = H
	I = ac
	goto b
ck:
	Q = ac
	R = 965
	S = gq
	goto c
gA:
	n0 = m.Env.PyErr_Occurred(m)
	a = m.M
	if n0 == 0 {
		goto gC
	}
	wl = m.G18
	wm = *(*int32)(unsafe.Add(a, uint32(wl)))
	wn = m.Env.PyErr_GivenExceptionMatches(m, n0, wm)
	a = m.M
	if wn == 0 {
		goto ck
	}
	m.Env.PyErr_Clear(m)
	a = m.M
gC:
	n1 = Fn2797(m, gu)
	a = m.M
	if n1 == 0 {
		goto ck
	}
	ct = n1
	goto cj
gB:
	n3 = n2 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = n3
	if n3 == 0 {
		am = g
		an = ct
		ao = e
		ap = G
		aq = h
		ar = H
		as = ac
		goto d
	}
	J = ct
	K = e
	L = G
	N = h
	O = H
	I = ac
	goto b
dN:
	n4 = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < n4 {
		goto cl
	}
	n5 = n4 + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = n5
	if n5 != 0 {
		goto cl
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
cl:
	n6 = m.G1
	wo = *(*int32)(unsafe.Add(a, uint32(n6)+uint32(_consts[55])))
	gw = *(*int32)(unsafe.Add(a, uint32(n6)+uint32(_consts[73])))
	wp = *(*int32)(unsafe.Add(a, uint32(gw)+12))
	cu = m.Env.X_PyDict_GetItem_KnownHash(m, wo, gw, wp)
	a = m.M
	if cu == 0 {
		goto gD
	}
	n7 = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < n7 {
		cv = cu
		goto cm
	}
	*(*int32)(unsafe.Add(a, uint32(cu))) = n7 + 1
	cv = cu
cm:
	oa = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < oa {
		goto cn
	}
	ob = oa + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ob
	if ob != 0 {
		goto cn
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
cn:
	wt = m.G10
	oc = *(*int32)(unsafe.Add(a, uint32(wt)))
	if 1073741823 < oc {
		goto gE
	}
	wu = m.G10
	*(*int32)(unsafe.Add(a, uint32(wu))) = oc + 1
gE:
	od = *(*int32)(unsafe.Add(a, uint32(e)))
	wv = m.G10
	if od <= 1073741823 {
		goto gF
	}
	J = cv
	K = wv
	L = p
	N = h
	O = i
	I = ad
	goto b
co:
	r = ad
	s = g
	t = 926
	u = n
	v = e
	w = f
	x = j
	y = d
	z = k
	A = l
	B = p
	C = q
	D = h
	E = i
	F = fF
	goto a
gD:
	n8 = m.Env.PyErr_Occurred(m)
	a = m.M
	if n8 == 0 {
		goto gG
	}
	wq = m.G18
	wr = *(*int32)(unsafe.Add(a, uint32(wq)))
	ws = m.Env.PyErr_GivenExceptionMatches(m, n8, wr)
	a = m.M
	if ws == 0 {
		goto co
	}
	m.Env.PyErr_Clear(m)
	a = m.M
gG:
	n9 = Fn2797(m, gw)
	a = m.M
	if n9 == 0 {
		goto co
	}
	cv = n9
	goto cm
gF:
	oe = od + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = oe
	of = m.G10
	if oe == 0 {
		am = e
		an = cv
		ao = of
		ap = p
		aq = h
		ar = i
		as = ad
		goto d
	}
	J = cv
	K = of
	L = p
	N = h
	O = i
	I = ad
	goto b
a7:
	if oj == 0 {
		goto a2
	}
	ww = m.G1
	wx = *(*int32)(unsafe.Add(a, uint32(ww)+uint32(_consts[81])))
	aj = Fn2776(m, wx)
	a = m.M
	if aj == 0 {
		r = b
		s = g
		t = 914
		u = n
		v = e
		w = f
		x = j
		y = d
		z = k
		A = l
		B = p
		C = q
		D = h
		E = i
		F = 0
		goto a
	}
	wy = m.G1
	gx = *(*int32)(unsafe.Add(a, uint32(wy)+uint32(_consts[84])))
	wz = m.G5
	if gx == wz {
		goto gH
	}
	ok = *(*int32)(unsafe.Add(a, uint32(b)+4))
	wA = *(*int32)(unsafe.Add(a, uint32(ok)+84))
	wB = m.G14
	if ok == wB {
		goto cp
	}
	if wA&268435456 == 0 {
		goto cp
	}
gH:
	wC = m.Env.PyNumber_Remainder(m, gx, b)
	a = m.M
	aW = wC
gI:
	if aW != 0 {
		goto gJ
	}
	ol = 0
	c4 = b
	c5 = g
	c6 = 914
	c7 = e
	c8 = f
	c9 = j
	da = d
	db = k
	dc = l
	dd = p
	de = q
	df = h
	dg = i
	dh = ol
	di = aj
	dj = ol
	goto au
cp:
	wD = m.Env.PyUnicode_Format(m, gx, b)
	a = m.M
	aW = wD
	goto gI
gJ:
	wE = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	wF = m.G23
	if wE == wF {
		goto gK
	}
	ep = 0
	bn = aj
	oq = -2147483647
	or = be
gL:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = b
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = aW
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = ep
	wG = m.G1
	aX = *(*int32)(unsafe.Add(a, uint32(wG)+uint32(_consts[82])))
	if aX == 0 {
		oz = aW
		oA = ep
		oB = bn
		goto gM
	}
	os = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < os {
		goto gN
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = os + 1
gN:
	cw = m.Env.PyObject_Vectorcall(m, bn, or, oq, aX)
	a = m.M
	Fn2762(m, ep)
	a = m.M
	ot = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < ot {
		goto cq
	}
	ou = ot + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = ou
	if ou != 0 {
		goto cq
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
cq:
	ov = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < ov {
		goto cr
	}
	ow = ov + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = ow
	if ow != 0 {
		goto cr
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
cr:
	ox = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < ox {
		goto cs
	}
	oy = ox + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = oy
	if oy != 0 {
		goto cs
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
cs:
	if cw != 0 {
		goto dL
	}
	gA = 0
	oz = gA
	oA = gA
	oB = gA
gM:
	gB = oz
	gC = 914
	gD = oA
	gE = 0
	gF = oB
	goto a5
gK:
	gy = *(*int32)(unsafe.Add(a, uint32(aj)+8))
	gz = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	om = *(*int32)(unsafe.Add(a, uint32(gz)))
	if 1073741823 < om {
		goto gO
	}
	*(*int32)(unsafe.Add(a, uint32(gz))) = om + 1
gO:
	on = *(*int32)(unsafe.Add(a, uint32(gy)))
	if 1073741823 < on {
		goto gP
	}
	*(*int32)(unsafe.Add(a, uint32(gy))) = on + 1
gP:
	oo = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < oo {
		goto ct
	}
	op = oo + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = op
	if op != 0 {
		goto ct
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
ct:
	ep = gz
	bn = gy
	oq = 2
	or = c + 16
	goto gL
dM:
	oD = oC + -1
	*(*int32)(unsafe.Add(a, uint32(cw))) = oD
	oE = 914
	gH = 0
	if oD == gH {
		e3 = b
		e4 = g
		e5 = oE
		e6 = e
		e7 = f
		e8 = j
		e9 = d
		fa = k
		fb = l
		fc = p
		fd = q
		fe = h
		ff = i
		fg = gH
		fh = cw
		goto O
	}
	r = b
	s = g
	t = oE
	u = n
	v = e
	w = f
	x = j
	y = d
	z = k
	A = l
	B = p
	C = q
	D = h
	E = i
	F = gH
	goto a
a4:
	wK = m.G9
	if oK != 0 {
		J = g
		K = wK
		L = p
		N = h
		O = i
		I = b
		goto b
	}
	oL = m.G1
	wL = *(*int32)(unsafe.Add(a, uint32(oL)+uint32(_consts[55])))
	gI = *(*int32)(unsafe.Add(a, uint32(oL)+uint32(_consts[85])))
	wM = *(*int32)(unsafe.Add(a, uint32(gI)+12))
	cx = m.Env.X_PyDict_GetItem_KnownHash(m, wL, gI, wM)
	a = m.M
	if cx == 0 {
		goto gQ
	}
	oM = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < oM {
		ak = cx
		goto cu
	}
	*(*int32)(unsafe.Add(a, uint32(cx))) = oM + 1
	ak = cx
cu:
	wS = m.G1
	oP = *(*int32)(unsafe.Add(a, uint32(wS)+uint32(_consts[86])))
	wT = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	oQ = *(*int32)(unsafe.Add(a, uint32(wT)+72))
	if oQ == 0 {
		goto gR
	}
	wU = m.T0[oQ].(func(*base.Module, int32, int32) int32)(m, ak, oP)
	a = m.M
	ae = wU
gS:
	wW = m.G9
	if ae != 0 {
		goto gT
	}
	eO = b
	eP = g
	eQ = 917
	eR = wW
	eS = f
	eT = j
	eU = d
	eV = k
	eW = l
	eX = p
	eY = q
	eZ = h
	e0 = i
	e1 = 0
	e2 = ak
	goto cV
gQ:
	oN = m.Env.PyErr_Occurred(m)
	a = m.M
	if oN == 0 {
		goto gU
	}
	wN = m.G18
	wO = *(*int32)(unsafe.Add(a, uint32(wN)))
	wP = m.G9
	wQ = m.Env.PyErr_GivenExceptionMatches(m, oN, wO)
	a = m.M
	if wQ == 0 {
		pO = wP
		goto aT
	}
	m.Env.PyErr_Clear(m)
	a = m.M
gU:
	wR = m.G9
	oO = Fn2797(m, gI)
	a = m.M
	if oO == 0 {
		pO = wR
		goto aT
	}
	ak = oO
	goto cu
gR:
	wV = m.Env.PyObject_GetAttr(m, ak, oP)
	a = m.M
	ae = wV
	goto gS
gT:
	oR = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < oR {
		goto cv
	}
	oS = oR + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = oS
	if oS != 0 {
		goto cv
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
cv:
	oT = *(*int32)(unsafe.Add(a, uint32(b)+4))
	wX = m.G12
	wY = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(wY)+uint32(_consts[70])))
	if oT != wX {
		goto gV
	}
	gJ = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if gJ&1 == 0 {
		goto gW
	}
	oU = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < oU {
		bx = bo
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(bo))) = oU + 1
	bx = bo
	goto T
n:
	w8 = m.G9
	if bp != 0 {
		bx = bp
		goto T
	}
	cy = ae
	cz = 917
	cA = w8
	cB = p
	cC = 0
	goto j
gX:
	oX = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if oV != 0 {
		goto gY
	}
	oY = oX
gZ:
	w7 = m.Env.PyLong_FromLong(m, oY+1)
	a = m.M
	bp = w7
	goto n
gV:
	w4 = m.G34
	if oT != w4 {
		goto g0
	}
	x5 = *(*float64)(unsafe.Add(a, uint32(b)+8))
	w5 = m.Env.PyFloat_FromDouble(m, base.F64_add(x5, float64(1)))
	a = m.M
	bp = w5
	goto n
gW:
	oV = gJ & 2
	oW = int32(uint32(gJ) >> 3)
	if oW == 1 {
		goto gX
	}
	if oW != 2 {
		goto g1
	}
	xP = int64(*(*uint32)(unsafe.Add(a, uint32(b)+16)))
	xQ = int64(*(*uint32)(unsafe.Add(a, uint32(b)+12)))
	rt = xP<<30 | xQ
	if oV != 0 {
		goto g2
	}
	ru = rt
g3:
	wZ = m.Env.PyLong_FromLongLong(m, ru+1)
	a = m.M
	bp = wZ
	goto n
g1:
	w0 = m.G12
	w1 = *(*int32)(unsafe.Add(a, uint32(w0)+48))
	w2 = *(*int32)(unsafe.Add(a, uint32(w1)))
	w3 = m.T0[w2].(func(*base.Module, int32, int32) int32)(m, b, bo)
	a = m.M
	bp = w3
	goto n
g2:
	ru = 0 - rt
	goto g3
g0:
	w6 = m.Env.PyNumber_Add(m, b, bo)
	a = m.M
	bp = w6
	goto n
gY:
	oY = 0 - oX
	goto gZ
dJ:
	o6 = o5 + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = o6
	o7 = 0
	if o6 != 0 {
		aY = br
		aZ = bs
		a0 = bt
		a1 = bu
		a2 = h
		a3 = i
		a4 = bv
		a5 = bw
		a6 = o7
		goto f
	}
	pT = bq
	pU = br
	pV = bs
	pW = bt
	pX = bu
	pY = h
	pZ = i
	p0 = bv
	p1 = bw
	p2 = o7
	goto aS
dG:
	gK = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	gL = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	o8 = *(*int32)(unsafe.Add(a, uint32(gL)))
	if 1073741823 < o8 {
		goto g4
	}
	*(*int32)(unsafe.Add(a, uint32(gL))) = o8 + 1
g4:
	o9 = *(*int32)(unsafe.Add(a, uint32(gK)))
	if 1073741823 < o9 {
		goto g5
	}
	*(*int32)(unsafe.Add(a, uint32(gK))) = o9 + 1
g5:
	pa = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < pa {
		goto cw
	}
	pb = pa + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = pb
	if pb != 0 {
		goto cw
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
cw:
	cD = gK
	by = gL
	pc = c + 16
	pd = 4
	goto dH
dI:
	if h == 0 {
		goto as
	}
	pm = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < pm {
		goto as
	}
	pn = pm + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = pn
	if pn != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
as:
	po = m.G5
	xc = m.G9
	if V == po {
		J = g
		K = xc
		L = p
		N = po
		O = i
		I = b
		goto b
	}
	pp = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < pp {
		goto g6
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = pp + 1
g6:
	pq = 0
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = pq
	xd = m.G1
	xe = *(*int32)(unsafe.Add(a, uint32(xd)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = V
	W = m.Env.PyObject_VectorcallMethod(m, xe, c+16, int32(-2147483647), pq)
	a = m.M
	pr = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < pr {
		goto cx
	}
	ps = pr + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = ps
	if ps != 0 {
		goto cx
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
cx:
	xf = m.G9
	if W == 0 {
		r = b
		s = g
		t = 919
		u = n
		v = xf
		w = f
		x = j
		y = d
		z = k
		A = l
		B = p
		C = q
		D = V
		E = i
		F = pl
		goto a
	}
	pt = *(*int32)(unsafe.Add(a, uint32(W)+4))
	xg = m.G12
	xh = m.G1
	pu = *(*int32)(unsafe.Add(a, uint32(xh)+uint32(_consts[70])))
	if pt != xg {
		goto g7
	}
	gM = *(*int32)(unsafe.Add(a, uint32(W)+8))
	if gM&1 == 0 {
		goto g8
	}
	xi = m.Env.PyLong_FromLong(m, int32(-1))
	a = m.M
	al = xi
o:
	xs = m.G9
	if al != 0 {
		goto g9
	}
	eq = W
	er = 919
	es = xs
	et = 0
	eu = p
	ev = V
	ew = i
	goto q
ha:
	px = *(*int32)(unsafe.Add(a, uint32(W)+12))
	if pv != 0 {
		goto hb
	}
	py = px
hc:
	xr = m.Env.PyLong_FromLong(m, py+-1)
	a = m.M
	al = xr
	goto o
g7:
	xo = m.G34
	if pt != xo {
		goto hd
	}
	x6 = *(*float64)(unsafe.Add(a, uint32(W)+8))
	xp = m.Env.PyFloat_FromDouble(m, base.F64_add(x6, float64(-1)))
	a = m.M
	al = xp
	goto o
g8:
	pv = gM & 2
	pw = int32(uint32(gM) >> 3)
	if pw == 1 {
		goto ha
	}
	if pw != 2 {
		goto he
	}
	xR = int64(*(*uint32)(unsafe.Add(a, uint32(W)+16)))
	xS = int64(*(*uint32)(unsafe.Add(a, uint32(W)+12)))
	rv = xR<<30 | xS
	if pv != 0 {
		goto hf
	}
	rw = rv
hg:
	xj = m.Env.PyLong_FromLongLong(m, rw+-1)
	a = m.M
	al = xj
	goto o
he:
	xk = m.G12
	xl = *(*int32)(unsafe.Add(a, uint32(xk)+48))
	xm = *(*int32)(unsafe.Add(a, uint32(xl)+4))
	xn = m.T0[xm].(func(*base.Module, int32, int32) int32)(m, W, pu)
	a = m.M
	al = xn
	goto o
hf:
	rw = 0 - rv
	goto hg
hd:
	xq = m.Env.PyNumber_Subtract(m, W, pu)
	a = m.M
	al = xq
	goto o
hb:
	py = 0 - px
	goto hc
g9:
	pz = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < pz {
		goto cy
	}
	pA = pz + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = pA
	if pA != 0 {
		goto cy
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
cy:
	pB = *(*int32)(unsafe.Add(a, uint32(b)))
	xt = m.G9
	if !(pB <= 1073741823) {
		J = g
		K = xt
		L = p
		N = V
		O = i
		I = al
		goto b
	}
	pC = pB + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = pC
	pD = m.G9
	if pC != 0 {
		J = g
		K = pD
		L = p
		N = V
		O = i
		I = al
		goto b
	}
	am = b
	an = g
	ao = pD
	ap = p
	aq = V
	ar = i
	as = al
	goto d
p:
	if bA != 0 {
		cE = bA
		goto aX
	}
	r = I
	s = J
	t = 1022
	u = n
	v = K
	w = f
	x = j
	y = d
	z = k
	A = l
	B = L
	C = q
	D = N
	E = O
	F = 0
	goto a
hh:
	pI = *(*int32)(unsafe.Add(a, uint32(I)+12))
	if pG != 0 {
		goto hi
	}
	pJ = pI
hj:
	xE = m.Env.PyLong_FromLong(m, pJ+1)
	a = m.M
	bA = xE
	goto p
dE:
	xB = m.G34
	if pE != xB {
		goto hk
	}
	x7 = *(*float64)(unsafe.Add(a, uint32(I)+8))
	xC = m.Env.PyFloat_FromDouble(m, base.F64_add(x7, float64(1)))
	a = m.M
	bA = xC
	goto p
dF:
	pG = gN & 2
	pH = int32(uint32(gN) >> 3)
	if pH == 1 {
		goto hh
	}
	if pH != 2 {
		goto hl
	}
	xT = int64(*(*uint32)(unsafe.Add(a, uint32(I)+16)))
	xU = int64(*(*uint32)(unsafe.Add(a, uint32(I)+12)))
	rx = xT<<30 | xU
	if pG != 0 {
		goto hm
	}
	ry = rx
hn:
	xw = m.Env.PyLong_FromLongLong(m, ry+1)
	a = m.M
	bA = xw
	goto p
hl:
	xx = m.G12
	xy = *(*int32)(unsafe.Add(a, uint32(xx)+48))
	xz = *(*int32)(unsafe.Add(a, uint32(xy)))
	xA = m.T0[xz].(func(*base.Module, int32, int32) int32)(m, I, bz)
	a = m.M
	bA = xA
	goto p
hm:
	ry = 0 - rx
	goto hn
hk:
	xD = m.Env.PyNumber_InPlaceAdd(m, I, bz)
	a = m.M
	bA = xD
	goto p
hi:
	pJ = 0 - pI
	goto hj
do:
	pR = pQ + -1
	*(*int32)(unsafe.Add(a, uint32(cF))) = pR
	pS = 0
	if pR != 0 {
		aY = cG
		aZ = cH
		a0 = cI
		a1 = cJ
		a2 = cK
		a3 = cL
		a4 = pS
		a5 = cM
		a6 = cN
		goto f
	}
	pT = cF
	pU = cG
	pV = cH
	pW = cI
	pX = cJ
	pY = cK
	pZ = cL
	p0 = pS
	p1 = cM
	p2 = cN
	goto aS
}
func Fn3293(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g0, qX, c, g1, qY, ef, qZ, bH, g2, q0, g3, g4, q1, q2, q3, eg int32
	var q4, bI, eh, g5, q5, q6, g6, c9, q7, q8, aN, g7, g8, g9, q9, ei int32
	var ra, bJ, ha, hb, rb, rc, rd, hc, ej, hd, am, an, re, rf, da, ek int32
	var he, hf, hg, hh, bK, hi, hj, az, rg, aA, hk, db, hl, hm, hn, ho int32
	var hp, hq, hr, hs, aO, ht, rh, ri, hu, dc, hv, hw, ao, hx, hy, hz int32
	var hA, hB, hC, dd, hD, hE, ap, rj, el, hF, rk, rl, hG, de, rm, rn int32
	var ro, hH, df, o, D, r, s, t, hI, hJ, rp, rq, g, hK, hL, hM int32
	var em, hN, hO, hP, rr, rs, rt, ru, hQ, hR, hS, hT, hU, rv, u, hV int32
	var hW, hX, en, rw, rx, hY, ry, hZ, h0, j, h1, h2, rz, rA, aP, rB int32
	var eo, ep, bL, eq, h3, er, h4, h5, h6, h7, bM, h8, h9, es, et, eu int32
	var rC, rD, ev, ia, ib, rE, ic, rF, rG, rH, rI, id, ie, rJ, rK, ig int32
	var ih, rL, rM, ii, dg, ij, ik, il, im, in, io, ip, bN, iq, dh, ir int32
	var is, rN, rO, it, ew, rP, iu, iv, rQ, rR, rS, rT, rU, rV, rW, rX int32
	var iw, ix, rY, z, di, bO, iy, ex, rZ, r0, bP, r1, aQ, iz, iA, iB int32
	var iC, ey, r2, r3, iD, iE, iF, iG, r4, r5, iH, ez, r6, iI, iJ, r7 int32
	var r8, r9, sa, sb, sc, sd, se, sf, sg, sh, si, sj, iK, iL, sk, aB int32
	var iM, iN, i, sl, sm, aR, sn, eA, eB, bQ, eC, iO, eD, iP, iQ, iR int32
	var iS, bR, iT, iU, eE, eF, eG, so, sp, eH, iV, iW, sq, iX, sr, ss int32
	var bS, iY, dj, iZ, i0, st, su, i1, eI, sv, i2, i3, sw, sx, sy, sz int32
	var sA, sB, sC, sD, i4, i5, sE, A, i6, eJ, sF, sG, bT, sH, aS, i7 int32
	var i8, sI, sJ, sK, sL, sM, i9, ja, jb, jc, jd, sN, sO, je, jf, jg int32
	var jh, ji, jj, sP, sQ, jk, eK, sR, jl, jm, sS, sT, sU, sV, sW, sX int32
	var sY, sZ, jn, jo, s0, aq, jp, jq, jr, js, dk, dl, f, aT, U, dm int32
	var b, p, e, s1, s2, bU, eL, jt, eM, ju, jv, jw, jx, bV, jy, eN int32
	var eO, eP, s3, s4, eQ, jz, eR, s5, jA, s6, s7, bW, jB, dn, jC, jD int32
	var s8, s9, aU, eS, jE, jF, jG, ta, tb, tc, td, te, tf, tg, th, jH int32
	var jI, ti, aC, jJ, jK, eT, tj, jL, eU, tk, bX, tl, d, jM, jN, eV int32
	var jO, jP, jQ, jR, jS, V, jT, tm, tn, jU, jV, jW, jX, jY, to, tp int32
	var bY, jZ, j0, j1, tq, tr, aV, eW, j2, j3, j4, ts, tt, tu, tv, tw int32
	var tx, ty, tz, j5, tA, eX, tB, bZ, j6, j7, tC, tD, tE, j8, h, b0 int32
	var tF, j9, tG, tH, eY, ka, tI, eZ, kb, e0, W, tJ, tK, tL, tM, tN int32
	var do, kc, kd, tO, ke, tP, dp, e1, kf, kg, kh, ki, kj, b1, kk, kl int32
	var e2, e3, e4, tQ, tR, km, kn, tS, e5, ko, tT, e6, kp, e7, X, tU int32
	var tV, tW, tX, tY, dq, kq, kr, tZ, t0, t1, t2, t3, ks, t4, e8, e9 int32
	var t5, t6, t7, kt, t8, t9, fa, fb, ua, ub, ku, uc, ud, ue, kv, uf int32
	var fc, dr, ug, kw, uh, kx, ui, uj, uk, fd, ds, ul, ky, um, kz, un int32
	var uo, Y, up, uq, ur, us, ut, dt, kA, kB, fe, ff, ar, kC, uu, uv int32
	var uw, ux, uy, kD, kE, uz, uA, uB, k, kF, kG, kH, b2, kI, kJ, kK int32
	var uC, uD, aW, fg, kL, kM, kN, uE, uF, uG, uH, uI, uJ, uK, uL, kO int32
	var uM, uN, aX, fh, kP, kQ, kR, uO, uP, uQ, uR, uS, uT, uU, uV, kS int32
	var kT, uW, kU, kV, uX, aY, E, uY, uZ, u0, du, fi, kW, kX, kY, kZ int32
	var k0, b3, k1, fj, fk, fl, u1, u2, fm, k2, u3, u4, fn, aD, k3, k4 int32
	var k5, u5, u6, aZ, fo, k6, k7, k8, u7, u8, u9, va, vb, vc, vd, ve int32
	var k9, la, vf, a0, x, vg, vh, fp, b4, fq, lb, fr, lc, ld, le, lf int32
	var b5, lg, fs, ft, fu, vi, vj, fv, lh, fw, vk, li, vl, vm, b6, lj int32
	var dv, b7, lk, ll, fx, vn, vo, a1, fy, lm, ln, lo, vp, vq, vr, vs int32
	var vt, vu, vv, vw, lp, lq, vx, a2, Z, lr, vy, vz, a3, fz, ls, lt int32
	var lu, vA, vB, vC, vD, vE, vF, vG, vH, lv, lw, vI, aE, b8, lx, fA int32
	var vJ, fB, ly, vK, b9, vL, l, lz, lA, lB, lC, lD, lE, lF, vM, fC int32
	var vN, ca, lG, lH, vO, vP, vQ, lI, fD, vR, vS, vT, vU, vV, n, cb int32
	var vW, lJ, vX, vY, fE, lK, vZ, lL, aa, v0, v1, v2, v3, v4, dw, lM int32
	var lN, v5, lO, v6, dx, fF, lP, lQ, lR, lS, lT, cc, lU, lV, fG, fH int32
	var fI, v7, v8, lW, lX, v9, fJ, lY, wa, lZ, ab, wb, wc, wd, we, wf int32
	var dy, l3, l4, wg, wh, wi, wj, wk, l5, wl, fK, wm, wn, wo, fL, l6 int32
	var wp, wq, fM, wr, ws, l7, wt, fN, wu, wv, fO, l8, ww, dz, wx, l9 int32
	var wy, ma, wz, fP, wA, wB, dA, wC, mb, wD, mc, wE, fQ, wF, ac, wG int32
	var wH, wI, wJ, wK, dB, md, me, fR, fS, as, mf, wL, wM, q, mg, mh int32
	var mi, mj, wN, fT, wO, wP, a4, fU, mk, ml, wQ, fV, wR, cd, mm, mn int32
	var wS, wT, wU, mo, fW, mp, mq, wV, wW, wX, wY, wZ, w0, w1, w2, mr int32
	var ms, w3, a5, mt, mu, fX, ce, fY, mv, mw, mx, my, mz, w4, w5, a6 int32
	var fZ, mA, mB, mC, w6, w7, w8, w9, xa, xb, xc, xd, mD, mE, xe, a7 int32
	var f0, cf, mF, mG, y, xf, xg, f1, cg, f2, mH, f3, mI, mJ, mK, mL int32
	var ch, mM, f4, f5, f6, xh, xi, f7, mN, f8, xj, mO, xk, xl, ci, mP int32
	var dC, cj, mQ, mR, mS, mT, xm, f9, xn, ck, mU, mV, xo, xp, xq, mW int32
	var B, mX, xr, xs, a8, ga, mY, mZ, m0, xt, xu, xv, xw, xx, xy, xz int32
	var xA, m1, m2, xB, a9, aF, m3, xC, xD, ba, gb, m4, m5, m6, xE, xF int32
	var xG, xH, xI, xJ, xK, xL, m7, m8, xM, bb, ad, m9, gc, xN, na, xO int32
	var cl, xP, cm, nb, nc, nd, ne, nf, ng, xQ, xR, xS, xT, xU, xV, xW int32
	var xX, dD, gd, nh, ni, nj, nk, cn, nl, nm, nn, F, dE, no, np, nq int32
	var nr, ns, nt, G, xY, xZ, x0, x1, nu, nv, nw, nx, ny, nz, x2, ge int32
	var x3, co, nA, nB, x4, x5, x6, nC, v, nD, x7, x8, cp, gf, nE, nF int32
	var nG, x9, ya, yb, yc, yd, ye, yf, yg, nH, nI, yh, bc, nJ, yi, yj int32
	var bd, gg, nK, nL, nM, yk, yl, ym, yn, yo, yp, yq, yr, nN, nO, ys int32
	var be, ae, nP, gh, yt, yu, yv, cq, yw, cr, nQ, nR, gi, nS, nT, nU int32
	var nV, yx, yy, gj, gk, nW, nX, nY, nZ, cs, bf, n0, n1, H, n2, n3 int32
	var n4, n5, n6, n7, ct, yz, yA, yB, yC, n8, n9, oa, ob, oc, od, yD int32
	var gl, yE, cu, oe, of, yF, yG, yH, og, w, oh, yI, yJ, cv, gm, oi int32
	var oj, ok, yK, yL, yM, yN, yO, yP, yQ, yR, ol, om, yS, bg, yT, yU int32
	var yV, yW, yX, on, yY, yZ, bh, gn, oo, op, oq, y0, y1, y2, y3, y4 int32
	var y5, y6, y7, or, os, y8, bi, af, ot, gp, y9, gq, za, zb, cw, zc int32
	var cx, ou, ov, gr, ow, ox, oy, oz, zd, ze, gs, gt, oA, oB, oC, oD int32
	var bj, cy, oE, oF, gu, oG, oH, oI, oJ, oK, oL, bk, oM, zf, bl, oN int32
	var oO, gv, dF, cz, oP, oQ, oR, oS, oT, zg, zh, bm, gw, oU, oV, oW int32
	var zi, zj, zk, zl, zm, zn, zo, zp, zq, zr, zs, zt, zu, oX, oY, zv int32
	var bn, gx, cA, oZ, o0, o1, o2, o3, bo, bp, bq, br, o4, gy, gz, o5 int32
	var cB, o6, o7, o8, zw, zx, bs, gA, o9, pa, pb, zy, zz, zA, zB, zC int32
	var zD, zE, zF, pc, pd, zG, bt, gB, cC, pe, pf, aG, aH, aI, pg, bu int32
	var gC, cD, ph, pi, aJ, aK, aL, bv, gD, cE, pj, pk, cF, cG, bw, bx int32
	var pl, C, pm, cH, cI, cJ, cK, pn, po, pp, pq, pr, ps, pt, zH, zI int32
	var cL, gE, zJ, zK, dG, pu, pv, pw, px, py, pz, zL, gF, pA, zM, zN int32
	var dH, pB, pC, at, au, av, aw, ax, ay, ag, ah, ai, aj, ak, al, gG int32
	var I, J, K, L, N, O, P, Q, R, S, T, pD, gH, dI, dJ, dK int32
	var dL, dM, dN, dO, dP, cM, cN, cO, cP, cQ, cR, cS, cT, gI, pE, pF int32
	var cU, cV, cW, cX, cY, cZ, c0, c1, c2, c3, pG, pH, pI, pJ, pK, dQ int32
	var pL, pM, pN, pO, pP, pQ, pR, gJ, gK, gL, gM, gN, gO, gP, gQ, gR int32
	var gS, gT, gU, gV, c4, by, dR, dS, dT, gW, dU, bz, bA, bB, dV, dW int32
	var dX, dY, pS, pT, pU, pV, pW, pX, pY, pZ, p0, p1, p2, gX, dZ, d0 int32
	var d1, d2, d3, d4, d5, d6, d7, p3, p4, d8, d9, aM, ea, eb, ec, ed int32
	var ee, p5, p6, gY, gZ, bC, bD, bE, bF, bG, p7, p8, p9, qa, qb, qc int32
	var qd, qe, qf, qg int32
	var zO, zP, qh, qi, zQ, zR, qj, qk, zS, zT, ql, qm, zU, zV, qn, qo int64
	var zW, zX, qp, qq, zY, zZ, qr, qs, z0, z1, qt, qu, z2, z3, qv, qw int64
	var z4, z5, qx, qy, z6, z7, qz, qA, z8, z9, qB, qC, Aa, Ab, qD, qE int64
	var Ac, Ad, qF, qG, Ae, Af, qH, qI, Ag, Ah, qJ, qK, Ai, Aj, qL, qM int64
	var Ak, Al, qN, qO, Am, An, qP, qQ, Ao, Ap, qR, qS, Aq, Ar, qT, qU int64
	var As, At, qV, qW int64
	var Au, Av, Aw, Ax, Ay, Az, AA, AB, c5, c6, AC, AD, AE, AF, AG, AH float64
	var AI, c7, c8, AJ, AK, AL, AM, AN, AO, AP, AQ, AR, AS float64
	_, _, _, _, _, _, _ = sj, sM, uy, vV, xX, yX, zu
	g0 = 0
	qX = m.G0
	c = qX - 128
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = g0
	g1 = m.G1
	qY = *(*int32)(unsafe.Add(a, uint32(g1)+uint32(_consts[88])))
	ef = *(*int32)(unsafe.Add(a, uint32(g1)+uint32(_consts[89])))
	qZ = *(*int32)(unsafe.Add(a, uint32(ef)+12))
	bH = m.Env.X_PyDict_GetItem_KnownHash(m, qY, ef, qZ)
	a = m.M
	if bH == g0 {
		goto cQ
	}
	g2 = *(*int32)(unsafe.Add(a, uint32(bH)))
	if g2 < 1073741824 {
		goto cR
	}
	q0 = m.G5
	if bH != q0 {
		goto Z
	}
aK:
	rj = m.G1
	el = *(*int32)(unsafe.Add(a, uint32(rj)+uint32(_consts[90])))
	hF = *(*int32)(unsafe.Add(a, uint32(el)))
	if 1073741823 < hF {
		hG = el
		goto cS
	}
	*(*int32)(unsafe.Add(a, uint32(el))) = hF + 1
	rk = m.G1
	rl = *(*int32)(unsafe.Add(a, uint32(rk)+uint32(_consts[90])))
	hG = rl
cS:
	de = c + 116
	rm = m.G5
	rn = m.G10
	ro = m.G9
	hH = base.B2i32(l2 == ro)
	df = 0
	o = hG
	D = df
	r = df
	s = df
	t = df
u:
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = l0
	hI = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < hI {
		goto cT
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = hI + 1
cT:
	hJ = 0
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = hJ
	rp = m.G1
	rq = *(*int32)(unsafe.Add(a, uint32(rp)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = l0
	g = m.Env.PyObject_VectorcallMethod(m, rq, c+112, int32(-2147483647), hJ)
	a = m.M
	hK = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < hK {
		goto aL
	}
	hL = hK + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = hL
	if hL != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, l0)
	a = m.M
aL:
	hM = 0
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = hM
	if g != 0 {
		goto cU
	}
	em = 0
	I = c
	J = em
	K = s
	L = 124
	N = t
	O = hM
	P = em
	Q = em
	R = D
	S = r
	T = o
g:
	pD = 0
	c4 = I
	by = J
	dR = pD
	dS = K
	dT = pD
	gW = L
	dU = N
	bz = O
	bA = P
	bB = Q
	dV = R
	dW = S
	dX = T
aM:
	dY = *(*int32)(unsafe.Add(a, uint32(c4)+124))
	if dY == 0 {
		goto aa
	}
	pS = *(*int32)(unsafe.Add(a, uint32(dY)))
	if 1073741823 < pS {
		goto aa
	}
	pT = pS + -1
	*(*int32)(unsafe.Add(a, uint32(dY))) = pT
	if pT != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, dY)
	a = m.M
aa:
	if bB == 0 {
		goto ab
	}
	pU = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < pU {
		goto ab
	}
	pV = pU + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = pV
	if pV != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
ab:
	if bz == 0 {
		goto ac
	}
	pW = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < pW {
		goto ac
	}
	pX = pW + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = pX
	if pX != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
ac:
	if by == 0 {
		goto ad
	}
	pY = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < pY {
		goto ad
	}
	pZ = pY + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = pZ
	if pZ != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
ad:
	if bA == 0 {
		goto ae
	}
	p0 = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < p0 {
		goto ae
	}
	p1 = p0 + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = p1
	if p1 != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
ae:
	p2 = m.G1
	Fn3208(m, p2+60079, gW, p2+2168)
	a = m.M
	gX = 0
	if dT == gX {
		d8 = c4
		d9 = gX
		aM = dR
		ea = dS
		eb = dU
		ec = dV
		ed = dW
		ee = dX
		goto af
	}
	dZ = c4
	d0 = gX
	d1 = dR
	d2 = dS
	d3 = dT
	d4 = dU
	d5 = dV
	d6 = dW
	d7 = dX
cV:
	p3 = *(*int32)(unsafe.Add(a, uint32(d3)))
	if 1073741823 < p3 {
		d8 = dZ
		d9 = d0
		aM = d1
		ea = d2
		eb = d4
		ec = d5
		ed = d6
		ee = d7
		goto af
	}
	p4 = p3 + -1
	*(*int32)(unsafe.Add(a, uint32(d3))) = p4
	if p4 != 0 {
		d8 = dZ
		d9 = d0
		aM = d1
		ea = d2
		eb = d4
		ec = d5
		ed = d6
		ee = d7
		goto af
	}
	m.Env.X_Py_Dealloc(m, d3)
	a = m.M
	d8 = dZ
	d9 = d0
	aM = d1
	ea = d2
	eb = d4
	ec = d5
	ed = d6
	ee = d7
af:
	if aM == 0 {
		goto ag
	}
	p5 = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < p5 {
		goto ag
	}
	p6 = p5 + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = p6
	if p6 != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
ag:
	gY = d8
	gZ = d9
	bC = ec
	bD = ed
	bE = ee
	bF = ea
	bG = eb
aN:
	if bE == 0 {
		goto ah
	}
	p7 = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < p7 {
		goto ah
	}
	p8 = p7 + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = p8
	if p8 != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
ah:
	if bF == 0 {
		goto ai
	}
	p9 = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < p9 {
		goto ai
	}
	qa = p9 + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = qa
	if qa != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
ai:
	if bG == 0 {
		goto aj
	}
	qb = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < qb {
		goto aj
	}
	qc = qb + -1
	*(*int32)(unsafe.Add(a, uint32(bG))) = qc
	if qc != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
aj:
	if bD == 0 {
		goto ak
	}
	qd = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < qd {
		goto ak
	}
	qe = qd + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = qe
	if qe != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
ak:
	if bC == 0 {
		goto al
	}
	qf = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < qf {
		goto al
	}
	qg = qf + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = qg
	if qg != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
al:
	m.G0 = gY + 128
	return gZ
am:
	c4 = gK
	by = gL
	dR = 0
	dS = gM
	dT = gN
	gW = gO
	dU = gP
	bz = gQ
	bA = gR
	bB = gS
	dV = gT
	dW = gU
	dX = gV
	goto aM
cW:
	gJ = 0
	gK = cU
	gL = gJ
	gM = cV
	gN = cW
	gO = cX
	gP = c3
	gQ = cY
	gR = gJ
	gS = gJ
	gT = c0
	gU = c1
	gV = c2
	goto am
aO:
	pP = *(*int32)(unsafe.Add(a, uint32(dQ)))
	if 1073741823 < pP {
		goto aP
	}
	pQ = pP + -1
	*(*int32)(unsafe.Add(a, uint32(dQ))) = pQ
	if pQ != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, dQ)
	a = m.M
aP:
	pR = 0
	gK = pG
	gL = pR
	gM = pN
	gN = pI
	gO = pJ
	gP = pO
	gQ = pK
	gR = 0
	gS = pR
	gT = pL
	gU = pH
	gV = pM
	goto am
Q:
	if cZ == 0 {
		goto cW
	}
	pG = cU
	pH = c1
	pI = cW
	pJ = cX
	pK = cY
	dQ = cZ
	pL = c0
	pM = c2
	pN = cV
	pO = c3
	goto aO
an:
	gI = 0
	pE = *(*int32)(unsafe.Add(a, uint32(cM)))
	if 1073741823 < pE {
		cU = c
		cV = cN
		cW = gI
		cX = cO
		cY = cP
		cZ = cQ
		c0 = g
		c1 = cR
		c2 = cS
		c3 = cT
		goto Q
	}
	pF = pE + -1
	*(*int32)(unsafe.Add(a, uint32(cM))) = pF
	if pF != 0 {
		cU = c
		cV = cN
		cW = gI
		cX = cO
		cY = cP
		cZ = cQ
		c0 = g
		c1 = cR
		c2 = cS
		c3 = cT
		goto Q
	}
	m.Env.X_Py_Dealloc(m, cM)
	a = m.M
	cU = c
	cV = cN
	cW = gI
	cX = cO
	cY = cP
	cZ = cQ
	c0 = g
	c1 = cR
	c2 = cS
	c3 = cT
	goto Q
R:
	cM = dI
	cN = dO
	cO = dJ
	cP = dK
	cQ = dL
	cR = dM
	cS = dN
	cT = dP
	goto an
ao:
	dI = u
	dJ = 125
	dK = gH
	dL = 0
	dM = r
	dN = o
	dO = s
	dP = t
	goto R
aQ:
	ap = 0
	I = c
	J = ap
	K = hD
	L = hE
	N = ap
	O = ap
	P = ap
	Q = ap
	R = ap
	S = ap
	T = ap
	goto g
aR:
	hD = 0
	hE = 117
	goto aQ
Z:
	g6 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < g6 {
		goto cX
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = g6 + 1
cX:
	c9 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = c9
	q7 = m.G1
	q8 = *(*int32)(unsafe.Add(a, uint32(q7)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = l0
	aN = m.Env.PyObject_VectorcallMethod(m, q8, c+112, int32(-2147483647), c9)
	a = m.M
	g7 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < g7 {
		goto aS
	}
	g8 = g7 + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = g8
	if g8 != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, l0)
	a = m.M
aS:
	if aN != 0 {
		goto cY
	}
	hD = c9
	hE = 118
	goto aQ
aT:
	if 1073741823 < eh {
		goto aU
	}
	g5 = eh + -1
	*(*int32)(unsafe.Add(a, uint32(bI))) = g5
	if g5 != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, bI)
	a = m.M
	q5 = m.G5
	if bI == q5 {
		goto aK
	}
	goto Z
cQ:
	g4 = m.Env.PyErr_Occurred(m)
	a = m.M
	if g4 == 0 {
		goto cZ
	}
	q1 = m.G18
	q2 = *(*int32)(unsafe.Add(a, uint32(q1)))
	q3 = m.Env.PyErr_GivenExceptionMatches(m, g4, q2)
	a = m.M
	if q3 == 0 {
		goto aR
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cZ:
	eg = Fn3222(m, ef)
	a = m.M
	if eg == 0 {
		goto aR
	}
	q4 = *(*int32)(unsafe.Add(a, uint32(eg)))
	bI = eg
	eh = q4
	goto aT
cR:
	g3 = g2 + 1
	*(*int32)(unsafe.Add(a, uint32(bH))) = g3
	bI = bH
	eh = g3
	goto aT
aU:
	q6 = m.G5
	if bI == q6 {
		goto aK
	}
	goto Z
cY:
	g9 = m.G1
	q9 = *(*int32)(unsafe.Add(a, uint32(g9)+uint32(_consts[88])))
	ei = *(*int32)(unsafe.Add(a, uint32(g9)+uint32(_consts[89])))
	ra = *(*int32)(unsafe.Add(a, uint32(ei)+12))
	bJ = m.Env.X_PyDict_GetItem_KnownHash(m, q9, ei, ra)
	a = m.M
	if bJ == 0 {
		goto c0
	}
	ha = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < ha {
		goto c1
	}
	*(*int32)(unsafe.Add(a, uint32(bJ))) = ha + 1
c1:
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = bJ
	an = bJ
c2:
	re = *(*int32)(unsafe.Add(a, uint32(an)+4))
	rf = m.G23
	if re == rf {
		goto c3
	}
	bK = an
	hi = c + 116
	hj = -2147483647
	az = 0
c4:
	*(*int32)(unsafe.Add(a, uint32(c)+120)) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = aN
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = az
	rg = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(rg)+uint32(_consts[93])))
	if aA == 0 {
		hs = az
		goto c5
	}
	hk = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < hk {
		goto c6
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = hk + 1
c6:
	db = m.Env.PyObject_Vectorcall(m, bK, hi, hj, aA)
	a = m.M
	if az == 0 {
		goto ap
	}
	hl = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < hl {
		goto ap
	}
	hm = hl + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = hm
	if hm != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
ap:
	hn = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < hn {
		goto aV
	}
	ho = hn + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = ho
	if ho != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
aV:
	hp = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < hp {
		goto aW
	}
	hq = hp + -1
	*(*int32)(unsafe.Add(a, uint32(bK))) = hq
	if hq != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, bK)
	a = m.M
aW:
	hr = 0
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = hr
	if db != 0 {
		goto c7
	}
	hs = hr
c5:
	aO = 0
	cU = c
	cV = aO
	cW = aN
	cX = 119
	cY = aO
	cZ = hs
	c0 = aO
	c1 = aO
	c2 = aO
	c3 = aO
	goto Q
c0:
	hb = m.Env.PyErr_Occurred(m)
	a = m.M
	if hb == 0 {
		goto aX
	}
	rb = m.G18
	rc = *(*int32)(unsafe.Add(a, uint32(rb)))
	rd = m.Env.PyErr_GivenExceptionMatches(m, hb, rc)
	a = m.M
	if rd != 0 {
		goto c8
	}
	hc = 0
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = hc
	hd = hc
c9:
	am = 0
	gK = c
	gL = am
	gM = hd
	gN = aN
	gO = 119
	gP = am
	gQ = am
	gR = am
	gS = am
	gT = am
	gU = am
	gV = am
	goto am
aX:
	ej = Fn3222(m, ei)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = ej
	if ej != 0 {
		an = ej
		goto c2
	}
	hd = c9
	goto c9
c8:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aX
c3:
	da = *(*int32)(unsafe.Add(a, uint32(an)+8))
	ek = *(*int32)(unsafe.Add(a, uint32(an)+12))
	he = *(*int32)(unsafe.Add(a, uint32(ek)))
	if 1073741823 < he {
		goto da
	}
	*(*int32)(unsafe.Add(a, uint32(ek))) = he + 1
da:
	hf = *(*int32)(unsafe.Add(a, uint32(da)))
	if 1073741823 < hf {
		goto db
	}
	*(*int32)(unsafe.Add(a, uint32(da))) = hf + 1
db:
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = da
	hg = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < hg {
		goto aY
	}
	hh = hg + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = hh
	if hh != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
aY:
	bK = da
	hi = c + 112
	hj = 2
	az = ek
	goto c4
c7:
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = l1
	ht = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < ht {
		goto dc
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = ht + 1
dc:
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = db
	rh = m.G1
	ri = *(*int32)(unsafe.Add(a, uint32(rh)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = l1
	hu = 0
	dc = m.Env.PyObject_VectorcallMethod(m, ri, c+112, int32(-2147483646), hu)
	a = m.M
	hv = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < hv {
		goto aZ
	}
	hw = hv + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = hw
	if hw != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, l1)
	a = m.M
aZ:
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = 0
	if dc == 0 {
		ao = 0
		c4 = c
		by = ao
		dR = db
		dS = hu
		dT = aN
		gW = 120
		dU = ao
		bz = ao
		bA = ao
		bB = ao
		dV = ao
		dW = ao
		dX = ao
		goto aM
	}
	hx = *(*int32)(unsafe.Add(a, uint32(dc)))
	if 1073741823 < hx {
		goto a0
	}
	hy = hx + -1
	*(*int32)(unsafe.Add(a, uint32(dc))) = hy
	if hy != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, dc)
	a = m.M
a0:
	hz = m.G5
	hA = *(*int32)(unsafe.Add(a, uint32(hz)))
	if 1073741823 < hA {
		hC = hz
		goto dd
	}
	hB = m.G5
	*(*int32)(unsafe.Add(a, uint32(hB))) = hA + 1
	hC = hB
dd:
	dd = 0
	dZ = c
	d0 = hC
	d1 = db
	d2 = dd
	d3 = aN
	d4 = dd
	d5 = dd
	d6 = dd
	d7 = 0
	goto cV
h:
	gG = 0
	I = c
	J = gG
	K = ag
	L = ah
	N = ai
	O = aj
	P = gG
	Q = gG
	R = g
	S = ak
	T = al
	goto g
de:
	ag = ax
	ah = at
	ai = ay
	aj = au
	ak = av
	al = aw
	goto h
cU:
	hN = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < hN {
		goto df
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = hN + 1
df:
	if D == 0 {
		goto aq
	}
	hO = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < hO {
		goto aq
	}
	hP = hO + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = hP
	if hP != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
aq:
	rr = m.G9
	if g == rr {
		goto a1
	}
	rs = m.G10
	if g == rs {
		goto a1
	}
	rt = m.G5
	if g != rt {
		goto dg
	}
a1:
	ru = m.G9
	hS = base.B2i32(g == ru)
dh:
	hT = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < hT {
		goto a2
	}
	hU = hT + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = hU
	if hU != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
a2:
	if hS == 0 {
		goto di
	}
	rv = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(rv)+uint32(_consts[95])))
	hV = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < hV {
		goto dj
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = hV + 1
dj:
	hW = 0
	hX = m.Env.PyObject_Size(m, g)
	a = m.M
	if hX == -1 {
		gH = hW
		goto ao
	}
	en = m.Env.PyLong_FromSsize_t(m, hX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = en
	if en == 0 {
		gH = hW
		goto ao
	}
	rw = *(*int32)(unsafe.Add(a, uint32(en)+4))
	rx = m.G12
	if rw == rx {
		goto dk
	}
	hY = 0
	ry = Fn3294(m, c+124)
	a = m.M
	if ry < hY {
		gH = hY
		goto ao
	}
dk:
	if s == 0 {
		goto ar
	}
	hZ = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < hZ {
		goto ar
	}
	h0 = hZ + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = h0
	if h0 != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
ar:
	j = *(*int32)(unsafe.Add(a, uint32(c)+124))
	if t == 0 {
		goto as
	}
	h1 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < h1 {
		goto as
	}
	h2 = h1 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = h2
	if h2 != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
as:
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = 0
	rz = m.G5
	rA = m.G1
	aP = *(*int32)(unsafe.Add(a, uint32(rA)+uint32(_consts[95])))
	if j == rz {
		goto a3
	}
	rB = m.G5
	if aP == rB {
		goto a3
	}
	eo = 0
	ep = 1
	if j == aP {
		dk = eo
		dl = ep
		goto S
	}
	bL = *(*int32)(unsafe.Add(a, uint32(j)+8))
	eq = *(*int32)(unsafe.Add(a, uint32(aP)+8))
	if bL != eq {
		goto dl
	}
	bM = int32(uint32(bL) >> 3)
dm:
	if bM == 0 {
		dk = eo
		dl = ep
		goto S
	}
	if bM == 1 {
		goto dn
	}
	h8 = bM << 2
	h9 = 8
	es = bM
	et = j + h8 + h9
	eu = aP + h8 + h9
do:
	rC = *(*int32)(unsafe.Add(a, uint32(et)))
	rD = *(*int32)(unsafe.Add(a, uint32(eu)))
	ev = rC - rD
	if uint32(es) < 2 {
		bN = ev
		goto a4
	}
	ia = -4
	if ev == 0 {
		es = es + -1
		et = et + ia
		eu = eu + ia
		goto do
	}
	bN = ev
a4:
	if bN == 0 {
		dk = eo
		dl = ep
		goto S
	}
	if bL&2 != 0 {
		goto dp
	}
	iq = bN
dq:
	dh = iq
at:
	ir = base.B2i32(0 < dh)
dr:
	if ir == 0 {
		goto a5
	}
	is = *(*int32)(unsafe.Add(a, uint32(j)+4))
	rN = m.G12
	rO = m.G1
	it = *(*int32)(unsafe.Add(a, uint32(rO)+uint32(_consts[96])))
	if is != rN {
		goto ds
	}
	ew = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if ew&1 == 0 {
		goto dt
	}
	rP = m.Env.PyLong_FromLong(m, int32(-1))
	a = m.M
	z = rP
v:
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = z
	di = 126
	bO = 0
	if z == bO {
		ag = u
		ah = di
		ai = j
		aj = bO
		ak = r
		al = o
		goto h
	}
	iy = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ex = *(*int32)(unsafe.Add(a, uint32(iy)+56))
	if ex == 0 {
		goto a6
	}
	rZ = *(*int32)(unsafe.Add(a, uint32(ex)+4))
	if rZ == 0 {
		goto a6
	}
	r0 = m.G5
	bP = m.Env.PySlice_New(m, z, j, r0)
	a = m.M
	if bP == 0 {
		ag = u
		ah = di
		ai = j
		aj = bO
		ak = r
		al = o
		goto h
	}
	r1 = *(*int32)(unsafe.Add(a, uint32(ex)+4))
	aQ = m.T0[r1].(func(*base.Module, int32, int32) int32)(m, g, bP)
	a = m.M
	iz = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < iz {
		goto a7
	}
	iA = iz + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = iA
	if iA != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
a7:
	if aQ == 0 {
		ag = u
		ah = di
		ai = j
		aj = bO
		ak = r
		al = o
		goto h
	}
	iB = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < iB {
		goto a8
	}
	iC = iB + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = iC
	if iC != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
a8:
	ey = 0
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = ey
	r2 = m.G1
	r3 = *(*int32)(unsafe.Add(a, uint32(r2)+uint32(_consts[97])))
	iD = Fn3266(m, aQ, r3)
	a = m.M
	if ey <= iD {
		goto du
	}
	cM = aQ
	cN = u
	cO = 126
	cP = ey
	cQ = 0
	cR = r
	cS = o
	cT = j
	goto an
dg:
	hQ = 0
	hR = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	if hQ <= hR {
		hS = hR
		goto dh
	}
	dI = g
	dJ = 124
	dK = hQ
	dL = 0
	dM = r
	dN = o
	dO = s
	dP = t
	goto R
i:
	goto de
n:
	dm = f + 8
	b = u
	p = r
	e = o
e:
	s1 = m.G5
	if f == s1 {
		goto a9
	}
	s2 = m.G5
	if b == s2 {
		goto a9
	}
	if b == f {
		goto T
	}
	bU = *(*int32)(unsafe.Add(a, uint32(b)+8))
	eL = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if bU != eL {
		goto dv
	}
	bV = int32(uint32(bU) >> 3)
dw:
	if bV == 0 {
		goto T
	}
	if bV == 1 {
		goto dx
	}
	jy = bV << 2
	eN = bV
	eO = dm + jy
	eP = b + jy + 8
dy:
	s3 = *(*int32)(unsafe.Add(a, uint32(eP)))
	s4 = *(*int32)(unsafe.Add(a, uint32(eO)))
	eQ = s3 - s4
	if uint32(eN) < 2 {
		bW = eQ
		goto ba
	}
	jz = -4
	if eQ == 0 {
		eN = eN + -1
		eO = eO + jz
		eP = eP + jz
		goto dy
	}
	bW = eQ
ba:
	if bW == 0 {
		goto T
	}
	if bU&2 != 0 {
		goto dz
	}
	jB = bW
dA:
	dn = jB
au:
	jC = int32(uint32(dn) >> 31)
dB:
	if jC == 0 {
		goto T
	}
	jD = *(*int32)(unsafe.Add(a, uint32(b)+4))
	s8 = m.G12
	s9 = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(s9)+uint32(_consts[96])))
	if jD != s8 {
		goto dC
	}
	eS = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if eS&1 == 0 {
		goto dD
	}
	jE = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < jE {
		goto dE
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = jE + 1
dE:
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = aU
	jJ = aU
dF:
	jK = *(*int32)(unsafe.Add(a, uint32(g)+4))
	eT = *(*int32)(unsafe.Add(a, uint32(jK)+56))
	if eT == 0 {
		goto bb
	}
	tj = *(*int32)(unsafe.Add(a, uint32(eT)+4))
	if tj == 0 {
		goto bb
	}
	jL = 134
	eU = 0
	tk = m.G5
	bX = m.Env.PySlice_New(m, b, jJ, tk)
	a = m.M
	if bX == eU {
		at = jL
		au = eU
		av = p
		aw = e
		ax = b
		ay = f
		goto i
	}
	tl = *(*int32)(unsafe.Add(a, uint32(eT)+4))
	d = m.T0[tl].(func(*base.Module, int32, int32) int32)(m, g, bX)
	a = m.M
	jM = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < jM {
		goto bc
	}
	jN = jM + -1
	*(*int32)(unsafe.Add(a, uint32(bX))) = jN
	if jN != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, bX)
	a = m.M
bc:
	if d == 0 {
		at = jL
		au = eU
		av = p
		aw = e
		ax = b
		ay = f
		goto i
	}
	eV = *(*int32)(unsafe.Add(a, uint32(c)+124))
	jO = *(*int32)(unsafe.Add(a, uint32(eV)))
	if 1073741823 < jO {
		goto bd
	}
	jP = jO + -1
	*(*int32)(unsafe.Add(a, uint32(eV))) = jP
	if jP != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, eV)
	a = m.M
bd:
	jQ = 0
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = jQ
	if p == jQ {
		goto av
	}
	jR = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < jR {
		goto av
	}
	jS = jR + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = jS
	if jS != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
av:
	V = 0
	jT = 135
	tm = m.G1
	tn = *(*int32)(unsafe.Add(a, uint32(tm)+uint32(_consts[98])))
	jU = Fn3266(m, d, tn)
	a = m.M
	if jU < V {
		C = jT
		goto f
	}
	if jU == 0 {
		goto be
	}
	if hH|(base.B2i32(l2 == rn)|base.B2i32(l2 == rm)) != 0 {
		jX = hH
		goto dG
	}
	jV = 0
	jW = m.Env.PyObject_IsTrue(m, l2)
	a = m.M
	if jW < jV {
		bw = jT
		bx = jV
		goto o
	}
	jX = jW
dG:
	if jX == 0 {
		goto be
	}
	jY = 136
	to = m.G1
	tp = *(*int32)(unsafe.Add(a, uint32(to)+uint32(_consts[99])))
	bY = m.Env.PyNumber_Add(m, e, tp)
	a = m.M
	if bY == 0 {
		C = jY
		goto f
	}
	jZ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < jZ {
		goto bf
	}
	j0 = jZ + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = j0
	if j0 != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
bf:
	j1 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	tq = m.G12
	tr = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(tr)+uint32(_consts[96])))
	if j1 != tq {
		goto dH
	}
	eW = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if eW&1 == 0 {
		goto dI
	}
	j2 = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < j2 {
		cE = aV
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = j2 + 1
	cE = aV
bg:
	pj = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < pj {
		b = cE
		p = d
		e = bY
		goto e
	}
	pk = pj + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = pk
	if pk != 0 {
		b = cE
		p = d
		e = bY
		goto e
	}
	cF = cE
	cG = bY
U:
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	b = cF
	p = d
	e = cG
	goto e
S:
	f = j
	aT = dk
	U = dl
	goto n
bh:
	if ig == 0 {
		goto V
	}
	ih = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < ih {
		goto dJ
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = ih + 1
dJ:
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = o
	rL = m.G1
	rM = *(*int32)(unsafe.Add(a, uint32(rL)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = l1
	ii = 0
	dg = m.Env.PyObject_VectorcallMethod(m, rM, c+112, int32(-2147483646), ii)
	a = m.M
	ij = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < ij {
		goto bi
	}
	ik = ij + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = ik
	if ik != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, l1)
	a = m.M
bi:
	if dg != 0 {
		goto dK
	}
	at = 151
	au = ii
	av = r
	aw = o
	ax = s
	ay = t
	goto i
dn:
	rJ = *(*int32)(unsafe.Add(a, uint32(j)+12))
	rK = *(*int32)(unsafe.Add(a, uint32(aP)+12))
	bN = rJ - rK
	goto a4
di:
	rF = m.G9
	if o == rF {
		goto bj
	}
	rG = m.G10
	if o == rG {
		goto bj
	}
	rH = m.G5
	if o != rH {
		goto dL
	}
bj:
	rI = m.G9
	ig = base.B2i32(o == rI)
	goto bh
a3:
	ib = 0
	rE = m.Env.PyObject_RichCompare(m, j, aP, int32(4))
	a = m.M
	ic = Fn3272(m, rE)
	a = m.M
	if ib <= ic {
		ir = ic
		goto dr
	}
	ag = u
	ah = 126
	ai = j
	aj = ib
	ak = r
	al = o
	goto h
dl:
	h3 = 3
	er = bL & h3
	h4 = eq & h3
	if !(uint32(er) <= uint32(h4)) {
		dh = -1
		goto at
	}
	if !(uint32(h4) <= uint32(er)) {
		dh = 1
		goto at
	}
	h5 = 3
	h6 = int32(uint32(bL) >> (uint(h5) % 32))
	h7 = (h6 - int32(uint32(eq)>>(uint(h5)%32))) * (1 - er)
	if h7 != 0 {
		dh = h7
		goto at
	}
	bM = h6
	goto dm
dL:
	id = 0
	ie = m.Env.PyObject_IsTrue(m, o)
	a = m.M
	if id <= ie {
		ig = ie
		goto bh
	}
	at = 150
	au = id
	av = r
	aw = o
	ax = s
	ay = t
	goto i
V:
	in = m.G5
	io = *(*int32)(unsafe.Add(a, uint32(in)))
	if 1073741823 < io {
		gY = c
		gZ = in
		bC = g
		bD = r
		bE = o
		bF = s
		bG = t
		goto aN
	}
	ip = m.G5
	*(*int32)(unsafe.Add(a, uint32(ip))) = io + 1
	gY = c
	gZ = ip
	bC = g
	bD = r
	bE = o
	bF = s
	bG = t
	goto aN
dK:
	il = *(*int32)(unsafe.Add(a, uint32(dg)))
	if 1073741823 < il {
		goto V
	}
	im = il + -1
	*(*int32)(unsafe.Add(a, uint32(dg))) = im
	if im != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, dg)
	a = m.M
	goto V
dp:
	iq = 0 - bN
	goto dq
a5:
	dk = 0
	dl = 1
	goto S
dM:
	iw = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if iu != 0 {
		goto dN
	}
	ix = iw
dO:
	rY = m.Env.PyLong_FromLong(m, ix+-1)
	a = m.M
	z = rY
	goto v
ds:
	rV = m.G34
	if is != rV {
		goto dP
	}
	Au = *(*float64)(unsafe.Add(a, uint32(j)+8))
	rW = m.Env.PyFloat_FromDouble(m, base.F64_add(Au, float64(-1)))
	a = m.M
	z = rW
	goto v
dt:
	iu = ew & 2
	iv = int32(uint32(ew) >> 3)
	if iv == 1 {
		goto dM
	}
	if iv != 2 {
		goto dQ
	}
	zO = int64(*(*uint32)(unsafe.Add(a, uint32(j)+16)))
	zP = int64(*(*uint32)(unsafe.Add(a, uint32(j)+12)))
	qh = zO<<30 | zP
	if iu != 0 {
		goto dR
	}
	qi = qh
dS:
	rQ = m.Env.PyLong_FromLongLong(m, qi+-1)
	a = m.M
	z = rQ
	goto v
dQ:
	rR = m.G12
	rS = *(*int32)(unsafe.Add(a, uint32(rR)+48))
	rT = *(*int32)(unsafe.Add(a, uint32(rS)+4))
	rU = m.T0[rT].(func(*base.Module, int32, int32) int32)(m, j, it)
	a = m.M
	z = rU
	goto v
dR:
	qi = 0 - qh
	goto dS
dP:
	rX = m.Env.PyNumber_Subtract(m, j, it)
	a = m.M
	z = rX
	goto v
dN:
	ix = 0 - iw
	goto dO
p:
	if aB != 0 {
		goto dT
	}
	ag = u
	ah = 127
	ai = j
	aj = 0
	ak = r
	al = o
	goto h
dU:
	iK = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if iI != 0 {
		goto dV
	}
	iL = iK
dW:
	sk = m.Env.PyLong_FromLong(m, iL+-1)
	a = m.M
	aB = sk
	goto p
a6:
	sf = *(*int32)(unsafe.Add(a, uint32(iy)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = sf
	sg = m.G1
	sh = m.G15
	si = *(*int32)(unsafe.Add(a, uint32(sh)))
	sj = m.Env.PyErr_Format(m, si, sg+58385, c+80)
	a = m.M
	ag = u
	ah = di
	ai = j
	aj = bO
	ak = r
	al = o
	goto h
du:
	iE = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < iE {
		goto bk
	}
	iF = iE + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = iF
	if iF != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
bk:
	if iD == 0 {
		goto a5
	}
	iG = *(*int32)(unsafe.Add(a, uint32(j)+4))
	r4 = m.G12
	r5 = m.G1
	iH = *(*int32)(unsafe.Add(a, uint32(r5)+uint32(_consts[96])))
	if iG != r4 {
		goto dX
	}
	ez = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if ez&1 == 0 {
		goto dY
	}
	r6 = m.Env.PyLong_FromLong(m, int32(-1))
	a = m.M
	aB = r6
	goto p
dX:
	sc = m.G34
	if iG != sc {
		goto dZ
	}
	Av = *(*float64)(unsafe.Add(a, uint32(j)+8))
	sd = m.Env.PyFloat_FromDouble(m, base.F64_add(Av, float64(-1)))
	a = m.M
	aB = sd
	goto p
dY:
	iI = ez & 2
	iJ = int32(uint32(ez) >> 3)
	if iJ == 1 {
		goto dU
	}
	if iJ != 2 {
		goto d0
	}
	zQ = int64(*(*uint32)(unsafe.Add(a, uint32(j)+16)))
	zR = int64(*(*uint32)(unsafe.Add(a, uint32(j)+12)))
	qj = zQ<<30 | zR
	if iI != 0 {
		goto d1
	}
	qk = qj
d2:
	r7 = m.Env.PyLong_FromLongLong(m, qk+-1)
	a = m.M
	aB = r7
	goto p
d0:
	r8 = m.G12
	r9 = *(*int32)(unsafe.Add(a, uint32(r8)+48))
	sa = *(*int32)(unsafe.Add(a, uint32(r9)+4))
	sb = m.T0[sa].(func(*base.Module, int32, int32) int32)(m, j, iH)
	a = m.M
	aB = sb
	goto p
d1:
	qk = 0 - qj
	goto d2
dZ:
	se = m.Env.PyNumber_Subtract(m, j, iH)
	a = m.M
	aB = se
	goto p
dV:
	iL = 0 - iK
	goto dW
dT:
	iM = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < iM {
		goto bl
	}
	iN = iM + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = iN
	if iN != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
bl:
	i = aB
d3:
	sl = m.G5
	sm = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(sm)+uint32(_consts[95])))
	if i == sl {
		goto bm
	}
	sn = m.G5
	if aR == sn {
		goto bm
	}
	eA = 1
	eB = 0
	if i == aR {
		f = i
		aT = eA
		U = eB
		goto n
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(i)+8))
	eC = *(*int32)(unsafe.Add(a, uint32(aR)+8))
	if bQ != eC {
		goto d4
	}
	bR = int32(uint32(bQ) >> 3)
d5:
	if bR == 0 {
		f = i
		aT = eA
		U = eB
		goto n
	}
	if bR == 1 {
		goto d6
	}
	iT = bR << 2
	iU = 8
	eE = bR
	eF = i + iT + iU
	eG = aR + iT + iU
d7:
	so = *(*int32)(unsafe.Add(a, uint32(eF)))
	sp = *(*int32)(unsafe.Add(a, uint32(eG)))
	eH = so - sp
	if uint32(eE) < 2 {
		bS = eH
		goto bn
	}
	iV = -4
	if eH == 0 {
		eE = eE + -1
		eF = eF + iV
		eG = eG + iV
		goto d7
	}
	bS = eH
bn:
	if bS == 0 {
		f = i
		aT = eA
		U = eB
		goto n
	}
	if bQ&2 != 0 {
		goto d8
	}
	iY = bS
d9:
	dj = iY
aw:
	iZ = base.B2i32(0 < dj)
ea:
	if iZ != 0 {
		goto eb
	}
	f = i
	aT = 1
	U = 0
	goto n
bo:
	ag = u
	ah = 129
	ai = i
	aj = js
	ak = r
	al = o
	goto h
ec:
	ag = u
	ah = jr
	ai = i
	aj = 0
	ak = r
	al = o
	goto h
d6:
	sr = *(*int32)(unsafe.Add(a, uint32(i)+12))
	ss = *(*int32)(unsafe.Add(a, uint32(aR)+12))
	bS = sr - ss
	goto bn
bm:
	iW = 0
	sq = m.Env.PyObject_RichCompare(m, i, aR, int32(4))
	a = m.M
	iX = Fn3272(m, sq)
	a = m.M
	if iW <= iX {
		iZ = iX
		goto ea
	}
	js = iW
	goto bo
d4:
	iO = 3
	eD = bQ & iO
	iP = eC & iO
	if !(uint32(eD) <= uint32(iP)) {
		dj = -1
		goto aw
	}
	if !(uint32(iP) <= uint32(eD)) {
		dj = 1
		goto aw
	}
	iQ = 3
	iR = int32(uint32(bQ) >> (uint(iQ) % 32))
	iS = (iR - int32(uint32(eC)>>(uint(iQ)%32))) * (1 - eD)
	if iS != 0 {
		dj = iS
		goto aw
	}
	bR = iR
	goto d5
d8:
	iY = 0 - bS
	goto d9
eb:
	i0 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	st = m.G12
	su = m.G1
	i1 = *(*int32)(unsafe.Add(a, uint32(su)+uint32(_consts[96])))
	if i0 != st {
		goto ed
	}
	eI = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if eI&1 == 0 {
		goto ee
	}
	sv = m.Env.PyLong_FromLong(m, int32(-1))
	a = m.M
	A = sv
w:
	if A != 0 {
		goto ef
	}
	jr = 129
eg:
	goto ec
eh:
	i4 = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if i2 != 0 {
		goto ei
	}
	i5 = i4
ej:
	sE = m.Env.PyLong_FromLong(m, i5+-1)
	a = m.M
	A = sE
	goto w
ed:
	sB = m.G34
	if i0 != sB {
		goto ek
	}
	Aw = *(*float64)(unsafe.Add(a, uint32(i)+8))
	sC = m.Env.PyFloat_FromDouble(m, base.F64_add(Aw, float64(-1)))
	a = m.M
	A = sC
	goto w
ee:
	i2 = eI & 2
	i3 = int32(uint32(eI) >> 3)
	if i3 == 1 {
		goto eh
	}
	if i3 != 2 {
		goto el
	}
	zS = int64(*(*uint32)(unsafe.Add(a, uint32(i)+16)))
	zT = int64(*(*uint32)(unsafe.Add(a, uint32(i)+12)))
	ql = zS<<30 | zT
	if i2 != 0 {
		goto em
	}
	qm = ql
en:
	sw = m.Env.PyLong_FromLongLong(m, qm+-1)
	a = m.M
	A = sw
	goto w
el:
	sx = m.G12
	sy = *(*int32)(unsafe.Add(a, uint32(sx)+48))
	sz = *(*int32)(unsafe.Add(a, uint32(sy)+4))
	sA = m.T0[sz].(func(*base.Module, int32, int32) int32)(m, i, i1)
	a = m.M
	A = sA
	goto w
em:
	qm = 0 - ql
	goto en
ek:
	sD = m.Env.PyNumber_Subtract(m, i, i1)
	a = m.M
	A = sD
	goto w
ei:
	i5 = 0 - i4
	goto ej
ef:
	i6 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	eJ = *(*int32)(unsafe.Add(a, uint32(i6)+56))
	if eJ == 0 {
		goto bp
	}
	sF = *(*int32)(unsafe.Add(a, uint32(eJ)+4))
	if sF == 0 {
		goto bp
	}
	sG = m.G5
	bT = m.Env.PySlice_New(m, A, i, sG)
	a = m.M
	if bT == 0 {
		goto bq
	}
	sH = *(*int32)(unsafe.Add(a, uint32(eJ)+4))
	aS = m.T0[sH].(func(*base.Module, int32, int32) int32)(m, g, bT)
	a = m.M
	i7 = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < i7 {
		goto br
	}
	i8 = i7 + -1
	*(*int32)(unsafe.Add(a, uint32(bT))) = i8
	if i8 != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, bT)
	a = m.M
br:
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = aS
	if aS != 0 {
		goto eo
	}
	ja = 0
ep:
	cM = A
	cN = u
	cO = 129
	cP = ja
	cQ = 0
	cR = r
	cS = o
	cT = i
	goto an
eo:
	jb = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < jb {
		goto bs
	}
	jc = jb + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = jc
	if jc != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
bs:
	jd = 0
	sN = m.G1
	sO = *(*int32)(unsafe.Add(a, uint32(sN)+uint32(_consts[100])))
	je = m.Env.PySequence_Contains(m, sO, aS)
	a = m.M
	if je < jd {
		js = jd
		goto bo
	}
	jf = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < jf {
		goto bt
	}
	jg = jf + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = jg
	if jg != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
bt:
	jh = 0
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = jh
	ji = 1
	if je != ji {
		f = i
		aT = ji
		U = jh
		goto n
	}
	jj = *(*int32)(unsafe.Add(a, uint32(i)+4))
	sP = m.G12
	sQ = m.G1
	jk = *(*int32)(unsafe.Add(a, uint32(sQ)+uint32(_consts[96])))
	if jj != sP {
		goto eq
	}
	eK = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if eK&1 == 0 {
		goto er
	}
	sR = m.Env.PyLong_FromLong(m, int32(-1))
	a = m.M
	aq = sR
x:
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = aq
	if aq != 0 {
		goto es
	}
	jr = 130
	goto eg
bq:
	i9 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = i9
	ja = i9
	goto ep
bp:
	sI = *(*int32)(unsafe.Add(a, uint32(i6)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = sI
	sJ = m.G1
	sK = m.G15
	sL = *(*int32)(unsafe.Add(a, uint32(sK)))
	sM = m.Env.PyErr_Format(m, sL, sJ+58385, c+96)
	a = m.M
	goto bq
et:
	jn = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if jl != 0 {
		goto eu
	}
	jo = jn
ev:
	s0 = m.Env.PyLong_FromLong(m, jo+-1)
	a = m.M
	aq = s0
	goto x
eq:
	sX = m.G34
	if jj != sX {
		goto ew
	}
	Ax = *(*float64)(unsafe.Add(a, uint32(i)+8))
	sY = m.Env.PyFloat_FromDouble(m, base.F64_add(Ax, float64(-1)))
	a = m.M
	aq = sY
	goto x
er:
	jl = eK & 2
	jm = int32(uint32(eK) >> 3)
	if jm == 1 {
		goto et
	}
	if jm != 2 {
		goto ex
	}
	zU = int64(*(*uint32)(unsafe.Add(a, uint32(i)+16)))
	zV = int64(*(*uint32)(unsafe.Add(a, uint32(i)+12)))
	qn = zU<<30 | zV
	if jl != 0 {
		goto ey
	}
	qo = qn
ez:
	sS = m.Env.PyLong_FromLongLong(m, qo+-1)
	a = m.M
	aq = sS
	goto x
ex:
	sT = m.G12
	sU = *(*int32)(unsafe.Add(a, uint32(sT)+48))
	sV = *(*int32)(unsafe.Add(a, uint32(sU)+4))
	sW = m.T0[sV].(func(*base.Module, int32, int32) int32)(m, i, jk)
	a = m.M
	aq = sW
	goto x
ey:
	qo = 0 - qn
	goto ez
ew:
	sZ = m.Env.PyNumber_Subtract(m, i, jk)
	a = m.M
	aq = sZ
	goto x
eu:
	jo = 0 - jn
	goto ev
es:
	jp = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < jp {
		goto bu
	}
	jq = jp + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = jq
	if jq != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
bu:
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = 0
	i = aq
	goto d3
T:
	if aT == 0 {
		o = e
		D = g
		r = p
		s = b
		t = f
		goto u
	}
	ps = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < ps {
		goto eA
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = ps + 1
eA:
	pt = 148
	zH = m.G1
	zI = *(*int32)(unsafe.Add(a, uint32(zH)+uint32(_consts[97])))
	cL = m.Env.PyNumber_Add(m, e, zI)
	a = m.M
	if cL != 0 {
		goto eB
	}
	gE = 0
	I = c
	J = gE
	K = b
	L = pt
	N = f
	O = gE
	P = gE
	Q = l1
	R = g
	S = p
	T = e
	goto g
bv:
	I = c
	J = pn
	K = b
	L = po
	N = f
	O = pp
	P = pq
	Q = pr
	R = g
	S = d
	T = e
	goto g
y:
	pn = cH
	po = cI
	pp = cJ
	pq = cK
	pr = 0
	goto bv
f:
	pm = 0
	cH = pm
	cI = C
	cJ = pm
	cK = V
	goto y
eC:
	pl = 0
	cH = pl
	cI = bw
	cJ = bx
	cK = pl
	goto y
dx:
	s6 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	s7 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bW = s6 - s7
	goto ba
a9:
	eR = 0
	s5 = m.Env.PyObject_RichCompare(m, b, f, eR)
	a = m.M
	jA = Fn3272(m, s5)
	a = m.M
	if eR <= jA {
		jC = jA
		goto dB
	}
	at = 133
	au = eR
	av = p
	aw = e
	ax = b
	ay = f
	goto i
dv:
	jt = 3
	eM = bU & jt
	ju = eL & jt
	if !(uint32(eM) <= uint32(ju)) {
		dn = -1
		goto au
	}
	if !(uint32(ju) <= uint32(eM)) {
		dn = 1
		goto au
	}
	jv = 3
	jw = int32(uint32(bU) >> (uint(jv) % 32))
	jx = (jw - int32(uint32(eL)>>(uint(jv)%32))) * (1 - eM)
	if jx != 0 {
		dn = jx
		goto au
	}
	bV = jw
	goto dw
dz:
	jB = 0 - bW
	goto dA
z:
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = aC
	if aC != 0 {
		jJ = aC
		goto dF
	}
	at = 134
	au = 0
	av = p
	aw = e
	ax = b
	ay = f
	goto i
eD:
	jH = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if jF != 0 {
		goto eE
	}
	jI = jH
eF:
	ti = m.Env.PyLong_FromLong(m, jI+1)
	a = m.M
	aC = ti
	goto z
dC:
	tf = m.G34
	if jD != tf {
		goto eG
	}
	Ay = *(*float64)(unsafe.Add(a, uint32(b)+8))
	tg = m.Env.PyFloat_FromDouble(m, base.F64_add(Ay, float64(1)))
	a = m.M
	aC = tg
	goto z
dD:
	jF = eS & 2
	jG = int32(uint32(eS) >> 3)
	if jG == 1 {
		goto eD
	}
	if jG != 2 {
		goto eH
	}
	zW = int64(*(*uint32)(unsafe.Add(a, uint32(b)+16)))
	zX = int64(*(*uint32)(unsafe.Add(a, uint32(b)+12)))
	qp = zW<<30 | zX
	if jF != 0 {
		goto eI
	}
	qq = qp
eJ:
	ta = m.Env.PyLong_FromLongLong(m, qq+1)
	a = m.M
	aC = ta
	goto z
eH:
	tb = m.G12
	tc = *(*int32)(unsafe.Add(a, uint32(tb)+48))
	td = *(*int32)(unsafe.Add(a, uint32(tc)))
	te = m.T0[td].(func(*base.Module, int32, int32) int32)(m, b, aU)
	a = m.M
	aC = te
	goto z
eI:
	qq = 0 - qp
	goto eJ
eG:
	th = m.Env.PyNumber_Add(m, b, aU)
	a = m.M
	aC = th
	goto z
eE:
	jI = 0 - jH
	goto eF
o:
	goto eC
A:
	if bv != 0 {
		cE = bv
		goto bg
	}
	gD = 0
	I = c
	J = gD
	K = b
	L = jY
	N = f
	O = gD
	P = V
	Q = gD
	R = g
	S = d
	T = bY
	goto g
bw:
	C = 137
	goto f
j:
	dI = aJ
	dJ = aK
	dK = aL
	dL = 0
	dM = d
	dN = e
	dO = b
	dP = f
	goto R
ax:
	aJ = h
	aK = 137
	aL = 0
	goto j
a:
	kF = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < kF {
		goto bx
	}
	kG = kF + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = kG
	if kG != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
bx:
	if k == 0 {
		goto eK
	}
	kH = 138
	b2 = Fn3290(m, e, d)
	a = m.M
	if b2 == 0 {
		C = kH
		goto f
	}
	kI = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < kI {
		goto by
	}
	kJ = kI + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = kJ
	if kJ != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
by:
	kK = *(*int32)(unsafe.Add(a, uint32(b)+4))
	uC = m.G12
	uD = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(uD)+uint32(_consts[96])))
	if kK != uC {
		goto eL
	}
	fg = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if fg&1 == 0 {
		goto eM
	}
	kL = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < kL {
		cD = aW
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = kL + 1
	cD = aW
bz:
	ph = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < ph {
		b = cD
		p = d
		e = b2
		goto e
	}
	pi = ph + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = pi
	if pi != 0 {
		b = cD
		p = d
		e = b2
		goto e
	}
	cF = cD
	cG = b2
	goto U
eN:
	uA = *(*int32)(unsafe.Add(a, uint32(d)+12))
	uB = *(*int32)(unsafe.Add(a, uint32(h)+12))
	k = base.B2i32(uA-uB != 0)
	goto a
eO:
	kD = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if j3 != 0 {
		goto eP
	}
	kE = kD
eQ:
	uz = m.Env.PyLong_FromLong(m, kE+1)
	a = m.M
	bv = uz
	goto A
bb:
	uu = *(*int32)(unsafe.Add(a, uint32(jK)+12))
	*(*int32)(unsafe.Add(a, uint32(c))) = uu
	uv = m.G1
	uw = m.G15
	ux = *(*int32)(unsafe.Add(a, uint32(uw)))
	uy = m.Env.PyErr_Format(m, ux, uv+58385, c)
	a = m.M
	at = 134
	au = 0
	av = p
	aw = e
	ax = b
	ay = f
	goto i
be:
	j5 = m.G1
	tA = *(*int32)(unsafe.Add(a, uint32(j5)+uint32(_consts[88])))
	eX = *(*int32)(unsafe.Add(a, uint32(j5)+uint32(_consts[101])))
	tB = *(*int32)(unsafe.Add(a, uint32(eX)+12))
	bZ = m.Env.X_PyDict_GetItem_KnownHash(m, tA, eX, tB)
	a = m.M
	if bZ == 0 {
		goto eR
	}
	j6 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < j6 {
		h = bZ
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(bZ))) = j6 + 1
	h = bZ
bA:
	b0 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	tF = m.G34
	if b0 != tF {
		goto eS
	}
	j9 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	tG = m.G34
	if j9 != tG {
		goto eT
	}
	AA = *(*float64)(unsafe.Add(a, uint32(d)+8))
	AB = *(*float64)(unsafe.Add(a, uint32(h)+8))
	if base.F64_eq(AA, AB) != 0 {
		goto d
	}
	k = 1
	goto a
dH:
	tx = m.G34
	if j1 != tx {
		goto eU
	}
	Az = *(*float64)(unsafe.Add(a, uint32(b)+8))
	ty = m.Env.PyFloat_FromDouble(m, base.F64_add(Az, float64(1)))
	a = m.M
	bv = ty
	goto A
dI:
	j3 = eW & 2
	j4 = int32(uint32(eW) >> 3)
	if j4 == 1 {
		goto eO
	}
	if j4 != 2 {
		goto eV
	}
	zY = int64(*(*uint32)(unsafe.Add(a, uint32(b)+16)))
	zZ = int64(*(*uint32)(unsafe.Add(a, uint32(b)+12)))
	qr = zY<<30 | zZ
	if j3 != 0 {
		goto eW
	}
	qs = qr
eX:
	ts = m.Env.PyLong_FromLongLong(m, qs+1)
	a = m.M
	bv = ts
	goto A
eV:
	tt = m.G12
	tu = *(*int32)(unsafe.Add(a, uint32(tt)+48))
	tv = *(*int32)(unsafe.Add(a, uint32(tu)))
	tw = m.T0[tv].(func(*base.Module, int32, int32) int32)(m, b, aV)
	a = m.M
	bv = tw
	goto A
eW:
	qs = 0 - qr
	goto eX
eU:
	tz = m.Env.PyNumber_Add(m, b, aV)
	a = m.M
	bv = tz
	goto A
eR:
	j7 = m.Env.PyErr_Occurred(m)
	a = m.M
	if j7 == 0 {
		goto eY
	}
	tC = m.G18
	tD = *(*int32)(unsafe.Add(a, uint32(tC)))
	tE = m.Env.PyErr_GivenExceptionMatches(m, j7, tD)
	a = m.M
	if tE == 0 {
		goto bw
	}
	m.Env.PyErr_Clear(m)
	a = m.M
eY:
	j8 = Fn3222(m, eX)
	a = m.M
	if j8 == 0 {
		goto bw
	}
	h = j8
	goto bA
k:
	kC = 0
	if kC <= ar {
		k = ar
		goto a
	}
	aJ = h
	aK = 137
	aL = kC
	goto j
ay:
	m.Env.X_Py_Dealloc(m, fe)
	a = m.M
	ar = ff
	goto k
q:
	Y = m.Env.PyObject_RichCompare(m, d, h, int32(3))
	a = m.M
	if Y == 0 {
		goto ax
	}
	up = m.G9
	if Y == up {
		goto bB
	}
	uq = m.G10
	if Y == uq {
		goto bB
	}
	ur = m.G5
	if Y != ur {
		goto eZ
	}
bB:
	us = m.G9
	dt = base.B2i32(Y == us)
e0:
	kA = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < kA {
		ar = dt
		goto k
	}
	kB = kA + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = kB
	if kB != 0 {
		ar = dt
		goto k
	}
	fe = Y
	ff = dt
	goto ay
d:
	k = 0
	goto a
eS:
	tO = m.G12
	if b0 != tO {
		goto e1
	}
	if d == h {
		goto d
	}
	ke = *(*int32)(unsafe.Add(a, uint32(h)+4))
	tP = m.G12
	if ke != tP {
		goto e2
	}
	dp = *(*int32)(unsafe.Add(a, uint32(d)+8))
	e1 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if dp != e1 {
		goto e3
	}
	b1 = int32(uint32(dp) >> 3)
e4:
	if b1 != 0 {
		goto e5
	}
	k = 0
	goto a
eT:
	tH = m.G12
	if j9 != tH {
		goto q
	}
	c5 = *(*float64)(unsafe.Add(a, uint32(d)+8))
	eY = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if 15 < uint32(eY) {
		goto e6
	}
	ka = 1
	tI = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if base.F64_ne(c5, base.F64_convert_i32_s(tI*(ka-eY&3))) != 0 {
		k = ka
		goto a
	}
	goto d
e6:
	eZ = 1
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(c5)<<1) {
		k = eZ
		goto a
	}
	kb = eY & 3
	if base.F64_ge(c5, float64(0)) == 0 {
		goto e7
	}
	e0 = 1
	if uint32(e0) < uint32(kb) {
		k = e0
		goto a
	}
	if base.F64_lt(c5, float64(1.073741824e+09)) != 0 {
		k = e0
		goto a
	}
e8:
	W = m.Env.PyObject_RichCompare(m, d, h, int32(3))
	a = m.M
	if W == 0 {
		goto ax
	}
	tJ = m.G9
	if W == tJ {
		goto bC
	}
	tK = m.G10
	if W == tK {
		goto bC
	}
	tL = m.G5
	if W != tL {
		goto e9
	}
bC:
	tM = m.G9
	do = base.B2i32(W == tM)
fa:
	kc = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < kc {
		ar = do
		goto k
	}
	kd = kc + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = kd
	if kd == 0 {
		fe = W
		ff = do
		goto ay
	}
	ar = do
	goto k
e7:
	if kb == 0 {
		k = eZ
		goto a
	}
	if base.F64_gt(c5, float64(-1.073741824e+09)) != 0 {
		k = eZ
		goto a
	}
	goto e8
e9:
	tN = m.Env.PyObject_IsTrue(m, W)
	a = m.M
	do = tN
	goto fa
e1:
	tZ = m.G14
	if b0 != tZ {
		goto fb
	}
	if d == h {
		goto d
	}
	t0 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	t1 = m.G14
	if t0 != t1 {
		goto q
	}
	t2 = m.Env.PyUnicode_Equal(m, d, h)
	a = m.M
	k = base.B2i32(t2 == 0)
	goto a
e2:
	tS = m.G34
	if ke != tS {
		goto q
	}
	c6 = *(*float64)(unsafe.Add(a, uint32(h)+8))
	e5 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 15 < uint32(e5) {
		goto fc
	}
	ko = 1
	tT = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if base.F64_ne(c6, base.F64_convert_i32_s(tT*(ko-e5&3))) != 0 {
		k = ko
		goto a
	}
	goto d
e3:
	kf = 3
	kg = dp & kf
	if kg != e1&kf {
		k = 1
		goto a
	}
	kh = 1
	ki = 3
	kj = int32(uint32(dp) >> (uint(ki) % 32))
	if base.B2i32(kj-int32(uint32(e1)>>(uint(ki)%32)) != 0)&base.B2i32(kg != kh) != 0 {
		k = kh
		goto a
	}
	b1 = kj
	goto e4
e5:
	if b1 == 1 {
		goto eN
	}
	kk = b1 << 2
	kl = 8
	e2 = b1
	e3 = d + kk + kl
	e4 = h + kk + kl
fd:
	tQ = *(*int32)(unsafe.Add(a, uint32(e3)))
	tR = *(*int32)(unsafe.Add(a, uint32(e4)))
	km = tQ - tR
	if uint32(e2) < 2 {
		goto fe
	}
	kn = -4
	if km == 0 {
		e2 = e2 + -1
		e3 = e3 + kn
		e4 = e4 + kn
		goto fd
	}
fe:
	k = base.B2i32(km != 0)
	goto a
fc:
	e6 = 1
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(c6)<<1) {
		k = e6
		goto a
	}
	kp = e5 & 3
	if base.F64_ge(c6, float64(0)) == 0 {
		goto ff
	}
	e7 = 1
	if uint32(e7) < uint32(kp) {
		k = e7
		goto a
	}
	if base.F64_lt(c6, float64(1.073741824e+09)) != 0 {
		k = e7
		goto a
	}
fg:
	X = m.Env.PyObject_RichCompare(m, d, h, int32(3))
	a = m.M
	if X == 0 {
		goto ax
	}
	tU = m.G9
	if X == tU {
		goto bD
	}
	tV = m.G10
	if X == tV {
		goto bD
	}
	tW = m.G5
	if X != tW {
		goto fh
	}
bD:
	tX = m.G9
	dq = base.B2i32(X == tX)
fi:
	kq = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < kq {
		ar = dq
		goto k
	}
	kr = kq + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = kr
	if kr == 0 {
		fe = X
		ff = dq
		goto ay
	}
	ar = dq
	goto k
ff:
	if kp == 0 {
		k = e6
		goto a
	}
	if base.F64_gt(c6, float64(-1.073741824e+09)) != 0 {
		k = e6
		goto a
	}
	goto fg
fh:
	tY = m.Env.PyObject_IsTrue(m, X)
	a = m.M
	dq = tY
	goto fi
fb:
	t3 = m.G13
	if b0 != t3 {
		goto fj
	}
	if d == h {
		goto d
	}
	ks = *(*int32)(unsafe.Add(a, uint32(h)+4))
	t4 = m.G13
	if ks != t4 {
		goto fk
	}
	e8 = 1
	e9 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	t5 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if e9 != t5 {
		k = e8
		goto a
	}
	t6 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	t7 = int32(*(*uint8)(unsafe.Add(a, uint32(h)+16)))
	if t6 != t7 {
		k = e8
		goto a
	}
	if e9 == 1 {
		goto d
	}
	kt = 16
	t8 = m.Env.Memcmp(m, d+kt, h+kt, e9)
	a = m.M
	if t8 != 0 {
		k = e8
		goto a
	}
	goto d
fj:
	ue = m.G36
	if b0 != ue {
		goto q
	}
	if d == h {
		goto d
	}
	kv = *(*int32)(unsafe.Add(a, uint32(h)+4))
	uf = m.G36
	if kv != uf {
		goto fl
	}
	fc = 1
	dr = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ug = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if dr != ug {
		k = fc
		goto a
	}
	if dr == 0 {
		goto d
	}
	kw = *(*int32)(unsafe.Add(a, uint32(d)+20))
	uh = int32(*(*uint8)(unsafe.Add(a, uint32(kw))))
	kx = *(*int32)(unsafe.Add(a, uint32(h)+20))
	ui = int32(*(*uint8)(unsafe.Add(a, uint32(kx))))
	if uh != ui {
		k = fc
		goto a
	}
	if dr == 1 {
		goto d
	}
	uj = m.Env.Memcmp(m, kw, kx, dr)
	a = m.M
	if uj == 0 {
		goto d
	}
	k = fc
	goto a
fk:
	t9 = m.G36
	if ks != t9 {
		goto q
	}
	fa = 1
	fb = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ua = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if fb != ua {
		k = fa
		goto a
	}
	ub = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	ku = *(*int32)(unsafe.Add(a, uint32(h)+20))
	uc = int32(*(*uint8)(unsafe.Add(a, uint32(ku))))
	if ub != uc {
		k = fa
		goto a
	}
	if fb == 1 {
		goto d
	}
	ud = m.Env.Memcmp(m, d+16, ku, fb)
	a = m.M
	if ud != 0 {
		k = fa
		goto a
	}
	goto d
fl:
	uk = m.G13
	if kv != uk {
		goto q
	}
	fd = 1
	ds = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ul = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if ds != ul {
		k = fd
		goto a
	}
	if ds == 0 {
		goto d
	}
	ky = *(*int32)(unsafe.Add(a, uint32(d)+20))
	um = int32(*(*uint8)(unsafe.Add(a, uint32(ky))))
	kz = h + 16
	un = int32(*(*uint8)(unsafe.Add(a, uint32(kz))))
	if um != un {
		k = fd
		goto a
	}
	if ds == 1 {
		goto d
	}
	uo = m.Env.Memcmp(m, ky, kz, ds)
	a = m.M
	if uo != 0 {
		k = fd
		goto a
	}
	goto d
eZ:
	ut = m.Env.PyObject_IsTrue(m, Y)
	a = m.M
	dt = ut
	goto e0
eP:
	kE = 0 - kD
	goto eQ
B:
	if bu != 0 {
		cD = bu
		goto bz
	}
	gC = 0
	I = c
	J = gC
	K = b
	L = kH
	N = f
	O = gC
	P = V
	Q = gC
	R = g
	S = d
	T = b2
	goto g
az:
	uY = m.G5
	if E != uY {
		goto fm
	}
	uZ = m.G5
	if f == uZ {
		aD = U
		goto r
	}
fn:
	aD = 1
r:
	k3 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < k3 {
		goto bE
	}
	k4 = k3 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = k4
	if k4 != 0 {
		goto bE
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
bE:
	if aD != 0 {
		goto fo
	}
	o = e
	D = g
	r = d
	s = b
	t = f
	goto u
C:
	if aY != 0 {
		E = aY
		goto az
	}
	C = 139
	goto f
fp:
	kU = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if kQ != 0 {
		goto fq
	}
	kV = kU
fr:
	uX = m.Env.PyLong_FromLong(m, kV+1)
	a = m.M
	aY = uX
	goto C
fs:
	kS = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if kM != 0 {
		goto ft
	}
	kT = kS
fu:
	uW = m.Env.PyLong_FromLong(m, kT+1)
	a = m.M
	bu = uW
	goto B
eK:
	kO = *(*int32)(unsafe.Add(a, uint32(b)+4))
	uM = m.G12
	uN = m.G1
	aX = *(*int32)(unsafe.Add(a, uint32(uN)+uint32(_consts[96])))
	if kO != uM {
		goto fv
	}
	fh = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if fh&1 == 0 {
		goto fw
	}
	kP = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < kP {
		E = aX
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = kP + 1
	E = aX
	goto az
eL:
	uJ = m.G34
	if kK != uJ {
		goto fx
	}
	AC = *(*float64)(unsafe.Add(a, uint32(b)+8))
	uK = m.Env.PyFloat_FromDouble(m, base.F64_add(AC, float64(1)))
	a = m.M
	bu = uK
	goto B
eM:
	kM = fg & 2
	kN = int32(uint32(fg) >> 3)
	if kN == 1 {
		goto fs
	}
	if kN != 2 {
		goto fy
	}
	z0 = int64(*(*uint32)(unsafe.Add(a, uint32(b)+16)))
	z1 = int64(*(*uint32)(unsafe.Add(a, uint32(b)+12)))
	qt = z0<<30 | z1
	if kM != 0 {
		goto fz
	}
	qu = qt
fA:
	uE = m.Env.PyLong_FromLongLong(m, qu+1)
	a = m.M
	bu = uE
	goto B
fy:
	uF = m.G12
	uG = *(*int32)(unsafe.Add(a, uint32(uF)+48))
	uH = *(*int32)(unsafe.Add(a, uint32(uG)))
	uI = m.T0[uH].(func(*base.Module, int32, int32) int32)(m, b, aW)
	a = m.M
	bu = uI
	goto B
fz:
	qu = 0 - qt
	goto fA
fx:
	uL = m.Env.PyNumber_Add(m, b, aW)
	a = m.M
	bu = uL
	goto B
fv:
	uT = m.G34
	if kO != uT {
		goto fB
	}
	AD = *(*float64)(unsafe.Add(a, uint32(b)+8))
	uU = m.Env.PyFloat_FromDouble(m, base.F64_add(AD, float64(1)))
	a = m.M
	aY = uU
	goto C
fw:
	kQ = fh & 2
	kR = int32(uint32(fh) >> 3)
	if kR == 1 {
		goto fp
	}
	if kR != 2 {
		goto fC
	}
	z2 = int64(*(*uint32)(unsafe.Add(a, uint32(b)+16)))
	z3 = int64(*(*uint32)(unsafe.Add(a, uint32(b)+12)))
	qv = z2<<30 | z3
	if kQ != 0 {
		goto fD
	}
	qw = qv
fE:
	uO = m.Env.PyLong_FromLongLong(m, qw+1)
	a = m.M
	aY = uO
	goto C
fC:
	uP = m.G12
	uQ = *(*int32)(unsafe.Add(a, uint32(uP)+48))
	uR = *(*int32)(unsafe.Add(a, uint32(uQ)))
	uS = m.T0[uR].(func(*base.Module, int32, int32) int32)(m, b, aX)
	a = m.M
	aY = uS
	goto C
fD:
	qw = 0 - qv
	goto fE
fB:
	uV = m.Env.PyNumber_Add(m, b, aX)
	a = m.M
	aY = uV
	goto C
ft:
	kT = 0 - kS
	goto fu
fq:
	kV = 0 - kU
	goto fr
fm:
	u0 = m.G5
	if f == u0 {
		goto fn
	}
	if E == f {
		aD = U
		goto r
	}
	du = *(*int32)(unsafe.Add(a, uint32(E)+8))
	fi = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if du != fi {
		goto fF
	}
	b3 = int32(uint32(du) >> 3)
fG:
	if b3 == 0 {
		aD = U
		goto r
	}
	if b3 == 1 {
		goto fH
	}
	k1 = b3 << 2
	fj = b3
	fk = dm + k1
	fl = E + k1 + 8
fI:
	u1 = *(*int32)(unsafe.Add(a, uint32(fl)))
	u2 = *(*int32)(unsafe.Add(a, uint32(fk)))
	fm = u1 - u2
	if uint32(fj) < 2 {
		fn = fm
		goto bF
	}
	k2 = -4
	if fm == 0 {
		fj = fj + -1
		fk = fk + k2
		fl = fl + k2
		goto fI
	}
	fn = fm
bF:
	aD = U | base.B2i32(fn != 0)
	goto r
fF:
	kW = 3
	kX = du & kW
	if kX != fi&kW {
		aD = 1
		goto r
	}
	kY = 1
	kZ = 3
	k0 = int32(uint32(du) >> (uint(kZ) % 32))
	if base.B2i32(k0-int32(uint32(fi)>>(uint(kZ)%32)) != 0)&base.B2i32(kX != kY) != 0 {
		aD = kY
		goto r
	}
	b3 = k0
	goto fG
fH:
	u3 = *(*int32)(unsafe.Add(a, uint32(E)+12))
	u4 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	fn = u3 - u4
	goto bF
fo:
	k5 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	u5 = m.G12
	u6 = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(u6)+uint32(_consts[96])))
	if k5 != u5 {
		goto fJ
	}
	fo = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if fo&1 == 0 {
		goto fK
	}
	k6 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < k6 {
		x = aZ
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = k6 + 1
	x = aZ
bG:
	vg = m.G5
	if f == vg {
		goto bH
	}
	vh = m.G5
	if x == vh {
		goto bH
	}
	fp = 0
	if x == f {
		b7 = fp
		goto W
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(x)+8))
	fq = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if b4 != fq {
		goto fL
	}
	b5 = int32(uint32(b4) >> 3)
fM:
	if b5 == 0 {
		b7 = fp
		goto W
	}
	if b5 == 1 {
		goto fN
	}
	lg = b5 << 2
	fs = b5
	ft = dm + lg
	fu = x + lg + 8
fO:
	vi = *(*int32)(unsafe.Add(a, uint32(fu)))
	vj = *(*int32)(unsafe.Add(a, uint32(ft)))
	fv = vi - vj
	if uint32(fs) < 2 {
		b6 = fv
		goto bI
	}
	lh = -4
	if fv == 0 {
		fs = fs + -1
		ft = ft + lh
		fu = fu + lh
		goto fO
	}
	b6 = fv
bI:
	if b6 == 0 {
		b7 = fp
		goto W
	}
	if b4&2 != 0 {
		goto fP
	}
	lj = b6
fQ:
	dv = lj
aA:
	b7 = int32(uint32(dv) >> 31)
W:
	lk = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < lk {
		goto bJ
	}
	ll = lk + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = ll
	if ll != 0 {
		goto bJ
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
bJ:
	fx = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if b7 == 0 {
		fT = fx
		goto fR
	}
	vn = m.G12
	vo = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(vo)+uint32(_consts[96])))
	if fx != vn {
		goto fS
	}
	fy = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if fy&1 == 0 {
		goto fT
	}
	lm = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < lm {
		Z = a1
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = lm + 1
	Z = a1
bK:
	lr = *(*int32)(unsafe.Add(a, uint32(b)+4))
	vy = m.G12
	vz = m.G1
	a3 = *(*int32)(unsafe.Add(a, uint32(vz)+uint32(_consts[102])))
	if lr != vy {
		goto fU
	}
	fz = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if fz&1 == 0 {
		goto fV
	}
	ls = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < ls {
		goto fW
	}
	*(*int32)(unsafe.Add(a, uint32(a3))) = ls + 1
fW:
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = a3
	b8 = a3
fX:
	lx = *(*int32)(unsafe.Add(a, uint32(g)+4))
	fA = *(*int32)(unsafe.Add(a, uint32(lx)+56))
	if fA == 0 {
		goto bL
	}
	vJ = *(*int32)(unsafe.Add(a, uint32(fA)+4))
	if vJ == 0 {
		goto bL
	}
	fB = 0
	ly = 141
	vK = m.G5
	b9 = m.Env.PySlice_New(m, Z, b8, vK)
	a = m.M
	if b9 == fB {
		aJ = Z
		aK = ly
		aL = fB
		goto j
	}
	vL = *(*int32)(unsafe.Add(a, uint32(fA)+4))
	l = m.T0[vL].(func(*base.Module, int32, int32) int32)(m, g, b9)
	a = m.M
	lz = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < lz {
		goto bM
	}
	lA = lz + -1
	*(*int32)(unsafe.Add(a, uint32(b9))) = lA
	if lA != 0 {
		goto bM
	}
	m.Env.X_Py_Dealloc(m, b9)
	a = m.M
bM:
	if l == 0 {
		aJ = Z
		aK = ly
		aL = fB
		goto j
	}
	lB = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < lB {
		goto bN
	}
	lC = lB + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = lC
	if lC != 0 {
		goto bN
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
bN:
	lD = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < lD {
		goto bO
	}
	lE = lD + -1
	*(*int32)(unsafe.Add(a, uint32(b8))) = lE
	if lE != 0 {
		goto bO
	}
	m.Env.X_Py_Dealloc(m, b8)
	a = m.M
bO:
	lF = m.G1
	vM = *(*int32)(unsafe.Add(a, uint32(lF)+uint32(_consts[88])))
	fC = *(*int32)(unsafe.Add(a, uint32(lF)+uint32(_consts[101])))
	vN = *(*int32)(unsafe.Add(a, uint32(fC)+12))
	ca = m.Env.X_PyDict_GetItem_KnownHash(m, vM, fC, vN)
	a = m.M
	if ca == 0 {
		goto fY
	}
	lG = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < lG {
		goto fZ
	}
	*(*int32)(unsafe.Add(a, uint32(ca))) = lG + 1
fZ:
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = ca
	n = ca
f0:
	cb = *(*int32)(unsafe.Add(a, uint32(l)+4))
	vW = m.G34
	if cb != vW {
		goto f1
	}
	lJ = *(*int32)(unsafe.Add(a, uint32(n)+4))
	vX = m.G34
	if lJ != vX {
		goto f2
	}
	AH = *(*float64)(unsafe.Add(a, uint32(l)+8))
	AI = *(*float64)(unsafe.Add(a, uint32(n)+8))
	if base.F64_ne(AH, AI) != 0 {
		goto b
	}
	q = 1
c:
	mg = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < mg {
		goto bP
	}
	mh = mg + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = mh
	if mh != 0 {
		goto bP
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
bP:
	mi = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < mi {
		goto bQ
	}
	mj = mi + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = mj
	if mj != 0 {
		goto bQ
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
bQ:
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = 0
	if q != 0 {
		goto f3
	}
	wN = *(*int32)(unsafe.Add(a, uint32(b)+4))
	fT = wN
fR:
	wO = m.G12
	wP = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(wP)+uint32(_consts[102])))
	if fT != wO {
		goto f4
	}
	fU = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if fU&1 == 0 {
		goto f5
	}
	mk = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < mk {
		y = a4
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(a4))) = mk + 1
	y = a4
bR:
	xf = m.G5
	if f == xf {
		goto bS
	}
	xg = m.G5
	if y == xg {
		goto bS
	}
	f1 = 0
	if y == f {
		cj = f1
		goto X
	}
	cg = *(*int32)(unsafe.Add(a, uint32(y)+8))
	f2 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if cg != f2 {
		goto f6
	}
	ch = int32(uint32(cg) >> 3)
f7:
	if ch == 0 {
		cj = f1
		goto X
	}
	if ch == 1 {
		goto f8
	}
	mM = ch << 2
	f4 = ch
	f5 = dm + mM
	f6 = y + mM + 8
f9:
	xh = *(*int32)(unsafe.Add(a, uint32(f6)))
	xi = *(*int32)(unsafe.Add(a, uint32(f5)))
	f7 = xh - xi
	if uint32(f4) < 2 {
		ci = f7
		goto bT
	}
	mN = -4
	if f7 == 0 {
		f4 = f4 + -1
		f5 = f5 + mN
		f6 = f6 + mN
		goto f9
	}
	ci = f7
bT:
	if ci == 0 {
		cj = f1
		goto X
	}
	if cg&2 != 0 {
		goto ga
	}
	mP = ci
gb:
	dC = mP
aB:
	cj = int32(uint32(dC) >> 31)
X:
	mQ = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < mQ {
		goto bU
	}
	mR = mQ + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = mR
	if mR != 0 {
		goto bU
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
bU:
	if cj == 0 {
		goto aC
	}
	mS = 0
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = mS
	mT = m.G1
	xm = *(*int32)(unsafe.Add(a, uint32(mT)+uint32(_consts[88])))
	f9 = *(*int32)(unsafe.Add(a, uint32(mT)+uint32(_consts[103])))
	xn = *(*int32)(unsafe.Add(a, uint32(f9)+12))
	ck = m.Env.X_PyDict_GetItem_KnownHash(m, xm, f9, xn)
	a = m.M
	if ck == mS {
		goto gc
	}
	mU = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < mU {
		B = ck
		goto bV
	}
	*(*int32)(unsafe.Add(a, uint32(ck))) = mU + 1
	B = ck
bV:
	mX = *(*int32)(unsafe.Add(a, uint32(b)+4))
	xr = m.G12
	xs = m.G1
	a8 = *(*int32)(unsafe.Add(a, uint32(xs)+uint32(_consts[96])))
	if mX != xr {
		goto gd
	}
	ga = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if ga&1 == 0 {
		goto ge
	}
	mY = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < mY {
		aF = a8
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(a8))) = mY + 1
	aF = a8
bW:
	m3 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	xC = m.G12
	xD = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(xD)+uint32(_consts[102])))
	if m3 != xC {
		goto gf
	}
	gb = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if gb&1 == 0 {
		goto gg
	}
	m4 = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < m4 {
		ad = ba
		goto bX
	}
	*(*int32)(unsafe.Add(a, uint32(ba))) = m4 + 1
	ad = ba
bX:
	m9 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	gc = *(*int32)(unsafe.Add(a, uint32(m9)+56))
	if gc == 0 {
		goto bY
	}
	xN = *(*int32)(unsafe.Add(a, uint32(gc)+4))
	if xN == 0 {
		goto bY
	}
	na = 143
	xO = m.G5
	cl = m.Env.PySlice_New(m, aF, ad, xO)
	a = m.M
	if cl == 0 {
		gy = na
		gz = ad
		goto aD
	}
	xP = *(*int32)(unsafe.Add(a, uint32(gc)+4))
	cm = m.T0[xP].(func(*base.Module, int32, int32) int32)(m, g, cl)
	a = m.M
	nb = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < nb {
		goto bZ
	}
	nc = nb + -1
	*(*int32)(unsafe.Add(a, uint32(cl))) = nc
	if nc != 0 {
		goto bZ
	}
	m.Env.X_Py_Dealloc(m, cl)
	a = m.M
bZ:
	if cm == 0 {
		gy = na
		gz = ad
		goto aD
	}
	nd = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < nd {
		goto b0
	}
	ne = nd + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = ne
	if ne != 0 {
		goto b0
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
b0:
	nf = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < nf {
		goto b1
	}
	ng = nf + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = ng
	if ng != 0 {
		goto b1
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
b1:
	xQ = *(*int32)(unsafe.Add(a, uint32(B)+4))
	xR = m.G23
	if xQ == xR {
		goto gh
	}
	xS = *(*int32)(unsafe.Add(a, uint32(c)+124))
	cn = B
	nl = de
	nm = xS
	nn = -2147483647
gi:
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = cm
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = nm
	F = Fn3214(m, cn, nl, nn)
	a = m.M
	dE = *(*int32)(unsafe.Add(a, uint32(c)+124))
	if dE == 0 {
		goto aE
	}
	no = *(*int32)(unsafe.Add(a, uint32(dE)))
	if 1073741823 < no {
		goto aE
	}
	np = no + -1
	*(*int32)(unsafe.Add(a, uint32(dE))) = np
	if np != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, dE)
	a = m.M
aE:
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = 0
	nq = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < nq {
		goto b2
	}
	nr = nq + -1
	*(*int32)(unsafe.Add(a, uint32(cm))) = nr
	if nr != 0 {
		goto b2
	}
	m.Env.X_Py_Dealloc(m, cm)
	a = m.M
b2:
	ns = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < ns {
		goto b3
	}
	nt = ns + -1
	*(*int32)(unsafe.Add(a, uint32(cn))) = nt
	if nt != 0 {
		goto b3
	}
	m.Env.X_Py_Dealloc(m, cn)
	a = m.M
b3:
	G = 143
	if F == 0 {
		C = G
		goto f
	}
	xY = m.G9
	if F == xY {
		goto b4
	}
	xZ = m.G10
	if F == xZ {
		goto b4
	}
	x0 = m.G5
	if F != x0 {
		goto gj
	}
b4:
	x1 = m.G9
	nw = base.B2i32(F == x1)
gk:
	nx = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < nx {
		goto b5
	}
	ny = nx + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = ny
	if ny != 0 {
		goto b5
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
b5:
	if nw == 0 {
		goto aC
	}
	nz = m.G1
	x2 = *(*int32)(unsafe.Add(a, uint32(nz)+uint32(_consts[88])))
	ge = *(*int32)(unsafe.Add(a, uint32(nz)+uint32(_consts[103])))
	x3 = *(*int32)(unsafe.Add(a, uint32(ge)+12))
	co = m.Env.X_PyDict_GetItem_KnownHash(m, x2, ge, x3)
	a = m.M
	if co == 0 {
		goto gl
	}
	nA = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < nA {
		v = co
		goto b6
	}
	*(*int32)(unsafe.Add(a, uint32(co))) = nA + 1
	v = co
b6:
	nD = *(*int32)(unsafe.Add(a, uint32(b)+4))
	x7 = m.G12
	x8 = m.G1
	cp = *(*int32)(unsafe.Add(a, uint32(x8)+uint32(_consts[102])))
	if nD != x7 {
		goto gm
	}
	gf = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if gf&1 == 0 {
		goto gn
	}
	nE = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < nE {
		goto gp
	}
	*(*int32)(unsafe.Add(a, uint32(cp))) = nE + 1
gp:
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = cp
gq:
	nJ = *(*int32)(unsafe.Add(a, uint32(b)+4))
	yi = m.G12
	yj = m.G1
	bd = *(*int32)(unsafe.Add(a, uint32(yj)+uint32(_consts[104])))
	if nJ != yi {
		goto gr
	}
	gg = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if gg&1 == 0 {
		goto gs
	}
	nK = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < nK {
		ae = bd
		goto b7
	}
	*(*int32)(unsafe.Add(a, uint32(bd))) = nK + 1
	ae = bd
b7:
	nP = *(*int32)(unsafe.Add(a, uint32(g)+4))
	gh = *(*int32)(unsafe.Add(a, uint32(nP)+56))
	if gh == 0 {
		goto b8
	}
	yt = *(*int32)(unsafe.Add(a, uint32(gh)+4))
	if yt == 0 {
		goto b8
	}
	yu = *(*int32)(unsafe.Add(a, uint32(c)+124))
	yv = m.G5
	cq = m.Env.PySlice_New(m, yu, ae, yv)
	a = m.M
	if cq == 0 {
		bo = v
		bp = G
		bq = ae
		br = V
		goto s
	}
	yw = *(*int32)(unsafe.Add(a, uint32(gh)+4))
	cr = m.T0[yw].(func(*base.Module, int32, int32) int32)(m, g, cq)
	a = m.M
	nQ = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < nQ {
		goto b9
	}
	nR = nQ + -1
	*(*int32)(unsafe.Add(a, uint32(cq))) = nR
	if nR != 0 {
		goto b9
	}
	m.Env.X_Py_Dealloc(m, cq)
	a = m.M
b9:
	if cr == 0 {
		bo = v
		bp = G
		bq = ae
		br = V
		goto s
	}
	gi = *(*int32)(unsafe.Add(a, uint32(c)+124))
	nS = *(*int32)(unsafe.Add(a, uint32(gi)))
	if 1073741823 < nS {
		goto ca
	}
	nT = nS + -1
	*(*int32)(unsafe.Add(a, uint32(gi))) = nT
	if nT != 0 {
		goto ca
	}
	m.Env.X_Py_Dealloc(m, gi)
	a = m.M
ca:
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = 0
	nU = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < nU {
		goto cb
	}
	nV = nU + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = nV
	if nV != 0 {
		goto cb
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
cb:
	yx = *(*int32)(unsafe.Add(a, uint32(v)+4))
	yy = m.G23
	if yx == yy {
		goto gt
	}
	cs = v
	bf = 0
	n0 = de
	n1 = -2147483647
gu:
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = cr
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = bf
	H = Fn3214(m, cs, n0, n1)
	a = m.M
	if bf == 0 {
		goto aF
	}
	n2 = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < n2 {
		goto aF
	}
	n3 = n2 + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = n3
	if n3 != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
aF:
	n4 = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < n4 {
		goto cc
	}
	n5 = n4 + -1
	*(*int32)(unsafe.Add(a, uint32(cr))) = n5
	if n5 != 0 {
		goto cc
	}
	m.Env.X_Py_Dealloc(m, cr)
	a = m.M
cc:
	n6 = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < n6 {
		goto cd
	}
	n7 = n6 + -1
	*(*int32)(unsafe.Add(a, uint32(cs))) = n7
	if n7 != 0 {
		goto cd
	}
	m.Env.X_Py_Dealloc(m, cs)
	a = m.M
cd:
	ct = 0
	if H == ct {
		o1 = G
		goto ce
	}
	yz = m.G9
	if H == yz {
		goto cf
	}
	yA = m.G10
	if H == yA {
		goto cf
	}
	yB = m.G5
	if H != yB {
		goto gv
	}
cf:
	yC = m.G9
	oa = base.B2i32(H == yC)
gw:
	ob = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ob {
		goto cg
	}
	oc = ob + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = oc
	if oc != 0 {
		goto cg
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
cg:
	if oa == 0 {
		goto aC
	}
	od = m.G1
	yD = *(*int32)(unsafe.Add(a, uint32(od)+uint32(_consts[88])))
	gl = *(*int32)(unsafe.Add(a, uint32(od)+uint32(_consts[105])))
	yE = *(*int32)(unsafe.Add(a, uint32(gl)+12))
	cu = m.Env.X_PyDict_GetItem_KnownHash(m, yD, gl, yE)
	a = m.M
	if cu == 0 {
		goto gx
	}
	oe = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < oe {
		w = cu
		goto ch
	}
	*(*int32)(unsafe.Add(a, uint32(cu))) = oe + 1
	w = cu
ch:
	oh = *(*int32)(unsafe.Add(a, uint32(b)+4))
	yI = m.G12
	yJ = m.G1
	cv = *(*int32)(unsafe.Add(a, uint32(yJ)+uint32(_consts[96])))
	if oh != yI {
		goto gy
	}
	gm = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if gm&1 == 0 {
		goto gz
	}
	oi = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < oi {
		goto gA
	}
	*(*int32)(unsafe.Add(a, uint32(cv))) = oi + 1
gA:
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = cv
gB:
	on = *(*int32)(unsafe.Add(a, uint32(b)+4))
	yY = m.G12
	yZ = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(yZ)+uint32(_consts[104])))
	if on != yY {
		goto gC
	}
	gn = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if gn&1 == 0 {
		goto gD
	}
	oo = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < oo {
		af = bh
		goto ci
	}
	*(*int32)(unsafe.Add(a, uint32(bh))) = oo + 1
	af = bh
ci:
	ot = *(*int32)(unsafe.Add(a, uint32(g)+4))
	gp = *(*int32)(unsafe.Add(a, uint32(ot)+56))
	if gp == 0 {
		goto cj
	}
	y9 = *(*int32)(unsafe.Add(a, uint32(gp)+4))
	if y9 == 0 {
		goto cj
	}
	gq = 144
	za = *(*int32)(unsafe.Add(a, uint32(c)+124))
	zb = m.G5
	cw = m.Env.PySlice_New(m, za, af, zb)
	a = m.M
	if cw == 0 {
		bo = ct
		bp = gq
		bq = w
		br = af
		goto s
	}
	zc = *(*int32)(unsafe.Add(a, uint32(gp)+4))
	cx = m.T0[zc].(func(*base.Module, int32, int32) int32)(m, g, cw)
	a = m.M
	ou = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < ou {
		goto ck
	}
	ov = ou + -1
	*(*int32)(unsafe.Add(a, uint32(cw))) = ov
	if ov != 0 {
		goto ck
	}
	m.Env.X_Py_Dealloc(m, cw)
	a = m.M
ck:
	if cx == 0 {
		bo = ct
		bp = gq
		bq = w
		br = af
		goto s
	}
	gr = *(*int32)(unsafe.Add(a, uint32(c)+124))
	ow = *(*int32)(unsafe.Add(a, uint32(gr)))
	if 1073741823 < ow {
		goto cl
	}
	ox = ow + -1
	*(*int32)(unsafe.Add(a, uint32(gr))) = ox
	if ox != 0 {
		goto cl
	}
	m.Env.X_Py_Dealloc(m, gr)
	a = m.M
cl:
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = 0
	oy = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < oy {
		goto cm
	}
	oz = oy + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = oz
	if oz != 0 {
		goto cm
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
cm:
	zd = *(*int32)(unsafe.Add(a, uint32(w)+4))
	ze = m.G23
	if zd == ze {
		goto gE
	}
	bj = 0
	cy = w
	oE = de
	oF = -2147483647
gF:
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = cx
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = bj
	gu = Fn3214(m, cy, oE, oF)
	a = m.M
	if bj == 0 {
		goto aG
	}
	oG = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < oG {
		goto aG
	}
	oH = oG + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = oH
	if oH != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
aG:
	oI = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < oI {
		goto cn
	}
	oJ = oI + -1
	*(*int32)(unsafe.Add(a, uint32(cx))) = oJ
	if oJ != 0 {
		goto cn
	}
	m.Env.X_Py_Dealloc(m, cx)
	a = m.M
cn:
	oK = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < oK {
		goto co
	}
	oL = oK + -1
	*(*int32)(unsafe.Add(a, uint32(cy))) = oL
	if oL != 0 {
		goto co
	}
	m.Env.X_Py_Dealloc(m, cy)
	a = m.M
co:
	if gu != 0 {
		goto gG
	}
	bw = gq
	bx = 0
	goto o
cp:
	C = 141
	goto f
D:
	if a0 == 0 {
		goto cp
	}
	x = a0
	goto bG
gH:
	k9 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if k7 != 0 {
		goto gI
	}
	la = k9
gJ:
	vf = m.Env.PyLong_FromLong(m, la+1)
	a = m.M
	a0 = vf
	goto D
fJ:
	vc = m.G34
	if k5 != vc {
		goto gK
	}
	AE = *(*float64)(unsafe.Add(a, uint32(b)+8))
	vd = m.Env.PyFloat_FromDouble(m, base.F64_add(AE, float64(1)))
	a = m.M
	a0 = vd
	goto D
fK:
	k7 = fo & 2
	k8 = int32(uint32(fo) >> 3)
	if k8 == 1 {
		goto gH
	}
	if k8 != 2 {
		goto gL
	}
	z4 = int64(*(*uint32)(unsafe.Add(a, uint32(b)+16)))
	z5 = int64(*(*uint32)(unsafe.Add(a, uint32(b)+12)))
	qx = z4<<30 | z5
	if k7 != 0 {
		goto gM
	}
	qy = qx
gN:
	u7 = m.Env.PyLong_FromLongLong(m, qy+1)
	a = m.M
	a0 = u7
	goto D
gL:
	u8 = m.G12
	u9 = *(*int32)(unsafe.Add(a, uint32(u8)+48))
	va = *(*int32)(unsafe.Add(a, uint32(u9)))
	vb = m.T0[va].(func(*base.Module, int32, int32) int32)(m, b, aZ)
	a = m.M
	a0 = vb
	goto D
gM:
	qy = 0 - qx
	goto gN
gK:
	ve = m.Env.PyNumber_Add(m, b, aZ)
	a = m.M
	a0 = ve
	goto D
gI:
	la = 0 - k9
	goto gJ
fN:
	vl = *(*int32)(unsafe.Add(a, uint32(x)+12))
	vm = *(*int32)(unsafe.Add(a, uint32(f)+12))
	b6 = vl - vm
	goto bI
bH:
	fw = 0
	vk = m.Env.PyObject_RichCompare(m, x, f, fw)
	a = m.M
	li = Fn3272(m, vk)
	a = m.M
	if fw <= li {
		b7 = li
		goto W
	}
	aJ = x
	aK = 141
	aL = fw
	goto j
fL:
	lb = 3
	fr = b4 & lb
	lc = fq & lb
	if !(uint32(fr) <= uint32(lc)) {
		dv = -1
		goto aA
	}
	if !(uint32(lc) <= uint32(fr)) {
		dv = 1
		goto aA
	}
	ld = 3
	le = int32(uint32(b4) >> (uint(ld) % 32))
	lf = (le - int32(uint32(fq)>>(uint(ld)%32))) * (1 - fr)
	if lf != 0 {
		dv = lf
		goto aA
	}
	b5 = le
	goto fM
fP:
	lj = 0 - b6
	goto fQ
cq:
	aJ = Z
	aK = 141
	aL = 0
	goto j
l:
	pg = 0
	pn = pg
	po = aG
	pp = aH
	pq = pg
	pr = aI
	goto bv
Y:
	aG = 141
	aH = 0
	aI = l
	goto l
aH:
	C = 143
	goto f
cr:
	mu = 142
	fX = 0
	ce = Fn3290(m, e, mt)
	a = m.M
	if ce == fX {
		bw = mu
		bx = fX
		goto o
	}
	fY = *(*int32)(unsafe.Add(a, uint32(c)+124))
	mv = *(*int32)(unsafe.Add(a, uint32(fY)))
	if 1073741823 < mv {
		goto cs
	}
	mw = mv + -1
	*(*int32)(unsafe.Add(a, uint32(fY))) = mw
	if mw != 0 {
		goto cs
	}
	m.Env.X_Py_Dealloc(m, fY)
	a = m.M
cs:
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = 0
	mx = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < mx {
		goto ct
	}
	my = mx + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = my
	if my != 0 {
		goto ct
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
ct:
	mz = *(*int32)(unsafe.Add(a, uint32(b)+4))
	w4 = m.G12
	w5 = m.G1
	a6 = *(*int32)(unsafe.Add(a, uint32(w5)+uint32(_consts[102])))
	if mz != w4 {
		goto gO
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if fZ&1 == 0 {
		goto gP
	}
	mA = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < mA {
		cf = a6
		goto cu
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = mA + 1
	cf = a6
cu:
	mF = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < mF {
		b = cf
		p = d
		e = ce
		goto e
	}
	mG = mF + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = mG
	if mG != 0 {
		b = cf
		p = d
		e = ce
		goto e
	}
	cF = cf
	cG = ce
	goto U
E:
	if a5 != 0 {
		y = a5
		goto bR
	}
	goto aH
gQ:
	mr = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if mp != 0 {
		goto gR
	}
	ms = mr
gS:
	w3 = m.Env.PyLong_FromLong(m, ms+2)
	a = m.M
	a5 = w3
	goto E
f4:
	w0 = m.G34
	if fT != w0 {
		goto gT
	}
	AJ = *(*float64)(unsafe.Add(a, uint32(b)+8))
	w1 = m.Env.PyFloat_FromDouble(m, base.F64_add(AJ, float64(2)))
	a = m.M
	a5 = w1
	goto E
f5:
	mp = fU & 2
	mq = int32(uint32(fU) >> 3)
	if mq == 1 {
		goto gQ
	}
	if mq != 2 {
		goto gU
	}
	Aa = int64(*(*uint32)(unsafe.Add(a, uint32(b)+16)))
	Ab = int64(*(*uint32)(unsafe.Add(a, uint32(b)+12)))
	qD = Aa<<30 | Ab
	if mp != 0 {
		goto gV
	}
	qE = qD
gW:
	wV = m.Env.PyLong_FromLongLong(m, qE+2)
	a = m.M
	a5 = wV
	goto E
f3:
	ml = m.G1
	wQ = *(*int32)(unsafe.Add(a, uint32(ml)+uint32(_consts[88])))
	fV = *(*int32)(unsafe.Add(a, uint32(ml)+uint32(_consts[101])))
	wR = *(*int32)(unsafe.Add(a, uint32(fV)+12))
	cd = m.Env.X_PyDict_GetItem_KnownHash(m, wQ, fV, wR)
	a = m.M
	if cd == 0 {
		goto gX
	}
	mm = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < mm {
		goto gY
	}
	*(*int32)(unsafe.Add(a, uint32(cd))) = mm + 1
gY:
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = cd
	mt = cd
	goto cr
F:
	if a2 == 0 {
		goto cp
	}
	Z = a2
	goto bK
gZ:
	lp = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if ln != 0 {
		goto g0
	}
	lq = lp
g1:
	vx = m.Env.PyLong_FromLong(m, lq+1)
	a = m.M
	a2 = vx
	goto F
fS:
	vu = m.G34
	if fx != vu {
		goto g2
	}
	AF = *(*float64)(unsafe.Add(a, uint32(b)+8))
	vv = m.Env.PyFloat_FromDouble(m, base.F64_add(AF, float64(1)))
	a = m.M
	a2 = vv
	goto F
fT:
	ln = fy & 2
	lo = int32(uint32(fy) >> 3)
	if lo == 1 {
		goto gZ
	}
	if lo != 2 {
		goto g3
	}
	z6 = int64(*(*uint32)(unsafe.Add(a, uint32(b)+16)))
	z7 = int64(*(*uint32)(unsafe.Add(a, uint32(b)+12)))
	qz = z6<<30 | z7
	if ln != 0 {
		goto g4
	}
	qA = qz
g5:
	vp = m.Env.PyLong_FromLongLong(m, qA+1)
	a = m.M
	a2 = vp
	goto F
g3:
	vq = m.G12
	vr = *(*int32)(unsafe.Add(a, uint32(vq)+48))
	vs = *(*int32)(unsafe.Add(a, uint32(vr)))
	vt = m.T0[vs].(func(*base.Module, int32, int32) int32)(m, b, a1)
	a = m.M
	a2 = vt
	goto F
g4:
	qA = 0 - qz
	goto g5
g2:
	vw = m.Env.PyNumber_Add(m, b, a1)
	a = m.M
	a2 = vw
	goto F
g0:
	lq = 0 - lp
	goto g1
G:
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = aE
	if aE == 0 {
		goto cq
	}
	b8 = aE
	goto fX
g6:
	lv = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if lt != 0 {
		goto g7
	}
	lw = lv
g8:
	vI = m.Env.PyLong_FromLong(m, lw+2)
	a = m.M
	aE = vI
	goto G
fU:
	vF = m.G34
	if lr != vF {
		goto g9
	}
	AG = *(*float64)(unsafe.Add(a, uint32(b)+8))
	vG = m.Env.PyFloat_FromDouble(m, base.F64_add(AG, float64(2)))
	a = m.M
	aE = vG
	goto G
fV:
	lt = fz & 2
	lu = int32(uint32(fz) >> 3)
	if lu == 1 {
		goto g6
	}
	if lu != 2 {
		goto ha
	}
	z8 = int64(*(*uint32)(unsafe.Add(a, uint32(b)+16)))
	z9 = int64(*(*uint32)(unsafe.Add(a, uint32(b)+12)))
	qB = z8<<30 | z9
	if lt != 0 {
		goto hb
	}
	qC = qB
hc:
	vA = m.Env.PyLong_FromLongLong(m, qC+2)
	a = m.M
	aE = vA
	goto G
ha:
	vB = m.G12
	vC = *(*int32)(unsafe.Add(a, uint32(vB)+48))
	vD = *(*int32)(unsafe.Add(a, uint32(vC)))
	vE = m.T0[vD].(func(*base.Module, int32, int32) int32)(m, b, a3)
	a = m.M
	aE = vE
	goto G
hb:
	qC = 0 - qB
	goto hc
g9:
	vH = m.Env.PyNumber_Add(m, b, a3)
	a = m.M
	aE = vH
	goto G
g7:
	lw = 0 - lv
	goto g8
bL:
	vR = *(*int32)(unsafe.Add(a, uint32(lx)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = vR
	vS = m.G1
	vT = m.G15
	vU = *(*int32)(unsafe.Add(a, uint32(vT)))
	vV = m.Env.PyErr_Format(m, vU, vS+58385, c+64)
	a = m.M
	goto cq
fY:
	lH = m.Env.PyErr_Occurred(m)
	a = m.M
	if lH == 0 {
		goto cv
	}
	vO = m.G18
	vP = *(*int32)(unsafe.Add(a, uint32(vO)))
	vQ = m.Env.PyErr_GivenExceptionMatches(m, lH, vP)
	a = m.M
	if vQ != 0 {
		goto hd
	}
	lI = 0
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = lI
	aG = 141
	aH = lI
	aI = l
	goto l
cv:
	fD = Fn3222(m, fC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = fD
	if fD != 0 {
		n = fD
		goto f0
	}
	goto Y
hd:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto cv
he:
	wL = *(*int32)(unsafe.Add(a, uint32(l)+12))
	wM = *(*int32)(unsafe.Add(a, uint32(n)+12))
	q = base.B2i32(wL-wM == 0)
	goto c
m:
	mf = 0
	if mf <= as {
		q = as
		goto c
	}
	aG = 141
	aH = mf
	aI = l
	goto l
aI:
	m.Env.X_Py_Dealloc(m, fS)
	a = m.M
	as = fR
	goto m
t:
	ac = m.Env.PyObject_RichCompare(m, l, n, int32(2))
	a = m.M
	if ac == 0 {
		goto Y
	}
	wG = m.G9
	if ac == wG {
		goto cw
	}
	wH = m.G10
	if ac == wH {
		goto cw
	}
	wI = m.G5
	if ac != wI {
		goto hf
	}
cw:
	wJ = m.G9
	dB = base.B2i32(ac == wJ)
hg:
	md = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < md {
		as = dB
		goto m
	}
	me = md + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = me
	if me != 0 {
		as = dB
		goto m
	}
	fR = dB
	fS = ac
	goto aI
b:
	q = 0
	goto c
f1:
	v5 = m.G12
	if cb != v5 {
		goto hh
	}
	if l == n {
		q = 1
		goto c
	}
	lO = *(*int32)(unsafe.Add(a, uint32(n)+4))
	v6 = m.G12
	if lO != v6 {
		goto hi
	}
	dx = *(*int32)(unsafe.Add(a, uint32(l)+8))
	fF = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if dx != fF {
		goto hj
	}
	cc = int32(uint32(dx) >> 3)
hk:
	if cc == 0 {
		q = 1
		goto c
	}
	if cc == 1 {
		goto he
	}
	lU = cc << 2
	lV = 8
	fG = l + lU + lV
	fH = cc
	fI = n + lU + lV
hl:
	v7 = *(*int32)(unsafe.Add(a, uint32(fG)))
	v8 = *(*int32)(unsafe.Add(a, uint32(fI)))
	lW = v7 - v8
	if uint32(fH) < 2 {
		goto hm
	}
	lX = -4
	if lW == 0 {
		fG = fG + lX
		fH = fH + -1
		fI = fI + lX
		goto hl
	}
hm:
	q = base.B2i32(lW == 0)
	goto c
f2:
	vY = m.G12
	if lJ != vY {
		goto t
	}
	c7 = *(*float64)(unsafe.Add(a, uint32(l)+8))
	fE = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if 15 < uint32(fE) {
		goto hn
	}
	lK = 1
	vZ = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if base.F64_eq(c7, base.F64_convert_i32_s(vZ*(lK-fE&3))) != 0 {
		q = lK
		goto c
	}
	goto b
hn:
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(c7)<<1) {
		goto b
	}
	lL = fE & 3
	if base.F64_ge(c7, float64(0)) == 0 {
		goto ho
	}
	if 1 < uint32(lL) {
		goto b
	}
	if base.F64_lt(c7, float64(1.073741824e+09)) != 0 {
		goto b
	}
hp:
	aa = m.Env.PyObject_RichCompare(m, l, n, int32(2))
	a = m.M
	if aa == 0 {
		goto Y
	}
	v0 = m.G9
	if aa == v0 {
		goto cx
	}
	v1 = m.G10
	if aa == v1 {
		goto cx
	}
	v2 = m.G5
	if aa != v2 {
		goto hq
	}
cx:
	v3 = m.G9
	dw = base.B2i32(aa == v3)
hr:
	lM = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < lM {
		as = dw
		goto m
	}
	lN = lM + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = lN
	if lN == 0 {
		fR = dw
		fS = aa
		goto aI
	}
	as = dw
	goto m
ho:
	if lL == 0 {
		goto b
	}
	if base.F64_gt(c7, float64(-1.073741824e+09)) != 0 {
		goto b
	}
	goto hp
hq:
	v4 = m.Env.PyObject_IsTrue(m, aa)
	a = m.M
	dw = v4
	goto hr
hh:
	wg = m.G14
	if cb != wg {
		goto hs
	}
	if l != n {
		goto ht
	}
	q = 1
	goto c
hi:
	v9 = m.G34
	if lO != v9 {
		goto t
	}
	c8 = *(*float64)(unsafe.Add(a, uint32(n)+8))
	fJ = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if 15 < uint32(fJ) {
		goto hu
	}
	lY = 1
	wa = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if base.F64_eq(c8, base.F64_convert_i32_s(wa*(lY-fJ&3))) != 0 {
		q = lY
		goto c
	}
	goto b
hj:
	lP = 3
	lQ = dx & lP
	if lQ != fF&lP {
		q = 0
		goto c
	}
	lR = 0
	lS = 3
	lT = int32(uint32(dx) >> (uint(lS) % 32))
	if base.B2i32(lT-int32(uint32(fF)>>(uint(lS)%32)) != lR)&base.B2i32(lQ != 1) != 0 {
		q = lR
		goto c
	}
	cc = lT
	goto hk
hu:
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(c8)<<1) {
		goto b
	}
	lZ = fJ & 3
	if base.F64_ge(c8, float64(0)) == 0 {
		goto hv
	}
	if 1 < uint32(lZ) {
		goto b
	}
	if base.F64_lt(c8, float64(1.073741824e+09)) != 0 {
		goto b
	}
hw:
	ab = m.Env.PyObject_RichCompare(m, l, n, int32(2))
	a = m.M
	if ab == 0 {
		goto Y
	}
	wb = m.G9
	if ab == wb {
		goto cy
	}
	wc = m.G10
	if ab == wc {
		goto cy
	}
	wd = m.G5
	if ab != wd {
		goto hx
	}
cy:
	we = m.G9
	dy = base.B2i32(ab == we)
hy:
	l3 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < l3 {
		as = dy
		goto m
	}
	l4 = l3 + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = l4
	if l4 == 0 {
		fR = dy
		fS = ab
		goto aI
	}
	as = dy
	goto m
hv:
	if lZ == 0 {
		goto b
	}
	if base.F64_gt(c8, float64(-1.073741824e+09)) != 0 {
		goto b
	}
	goto hw
hx:
	wf = m.Env.PyObject_IsTrue(m, ab)
	a = m.M
	dy = wf
	goto hy
hs:
	wk = m.G13
	if cb != wk {
		goto hz
	}
	if l != n {
		goto hA
	}
	q = 1
	goto c
ht:
	wh = *(*int32)(unsafe.Add(a, uint32(n)+4))
	wi = m.G14
	if wh != wi {
		goto t
	}
	wj = m.Env.PyUnicode_Equal(m, l, n)
	a = m.M
	q = base.B2i32(wj != 0)
	goto c
hz:
	wv = m.G36
	if cb != wv {
		goto t
	}
	fO = 1
	if l == n {
		q = fO
		goto c
	}
	l8 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	ww = m.G36
	if l8 != ww {
		goto hB
	}
	dz = *(*int32)(unsafe.Add(a, uint32(l)+8))
	wx = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if dz != wx {
		goto b
	}
	if dz == 0 {
		q = fO
		goto c
	}
	l9 = *(*int32)(unsafe.Add(a, uint32(l)+20))
	wy = int32(*(*uint8)(unsafe.Add(a, uint32(l9))))
	ma = *(*int32)(unsafe.Add(a, uint32(n)+20))
	wz = int32(*(*uint8)(unsafe.Add(a, uint32(ma))))
	if wy != wz {
		goto b
	}
	fP = 1
	if dz == fP {
		q = fP
		goto c
	}
	wA = m.Env.Memcmp(m, l9, ma, dz)
	a = m.M
	if wA != 0 {
		goto b
	}
	q = fP
	goto c
hA:
	l5 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	wl = m.G13
	if l5 != wl {
		goto hC
	}
	fK = *(*int32)(unsafe.Add(a, uint32(l)+8))
	wm = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if fK != wm {
		goto b
	}
	wn = int32(*(*uint8)(unsafe.Add(a, uint32(l)+16)))
	wo = int32(*(*uint8)(unsafe.Add(a, uint32(n)+16)))
	if wn != wo {
		goto b
	}
	fL = 1
	if fK == fL {
		q = fL
		goto c
	}
	l6 = 16
	wp = m.Env.Memcmp(m, l+l6, n+l6, fK)
	a = m.M
	if wp == 0 {
		q = fL
		goto c
	}
	goto b
hC:
	wq = m.G36
	if l5 != wq {
		goto t
	}
	fM = *(*int32)(unsafe.Add(a, uint32(l)+8))
	wr = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if fM != wr {
		goto b
	}
	ws = int32(*(*uint8)(unsafe.Add(a, uint32(l)+16)))
	l7 = *(*int32)(unsafe.Add(a, uint32(n)+20))
	wt = int32(*(*uint8)(unsafe.Add(a, uint32(l7))))
	if ws != wt {
		goto b
	}
	fN = 1
	if fM == fN {
		q = fN
		goto c
	}
	wu = m.Env.Memcmp(m, l+16, l7, fM)
	a = m.M
	if wu == 0 {
		q = fN
		goto c
	}
	goto b
hB:
	wB = m.G13
	if l8 != wB {
		goto t
	}
	dA = *(*int32)(unsafe.Add(a, uint32(l)+8))
	wC = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if dA != wC {
		goto b
	}
	if dA == 0 {
		q = fO
		goto c
	}
	mb = *(*int32)(unsafe.Add(a, uint32(l)+20))
	wD = int32(*(*uint8)(unsafe.Add(a, uint32(mb))))
	mc = n + 16
	wE = int32(*(*uint8)(unsafe.Add(a, uint32(mc))))
	if wD != wE {
		goto b
	}
	fQ = 1
	if dA == fQ {
		q = fQ
		goto c
	}
	wF = m.Env.Memcmp(m, mb, mc, dA)
	a = m.M
	if wF == 0 {
		q = fQ
		goto c
	}
	goto b
hf:
	wK = m.Env.PyObject_IsTrue(m, ac)
	a = m.M
	dB = wK
	goto hg
gX:
	mn = m.Env.PyErr_Occurred(m)
	a = m.M
	if mn == 0 {
		goto cz
	}
	wS = m.G18
	wT = *(*int32)(unsafe.Add(a, uint32(wS)))
	wU = m.Env.PyErr_GivenExceptionMatches(m, mn, wT)
	a = m.M
	if wU != 0 {
		goto hD
	}
	mo = 0
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = mo
	bw = 142
	bx = mo
	goto o
cz:
	fW = Fn3222(m, fV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = fW
	if fW != 0 {
		mt = fW
		goto cr
	}
	bw = 142
	bx = 0
	goto o
hD:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto cz
gU:
	wW = m.G12
	wX = *(*int32)(unsafe.Add(a, uint32(wW)+48))
	wY = *(*int32)(unsafe.Add(a, uint32(wX)))
	wZ = m.T0[wY].(func(*base.Module, int32, int32) int32)(m, b, a4)
	a = m.M
	a5 = wZ
	goto E
gV:
	qE = 0 - qD
	goto gW
gT:
	w2 = m.Env.PyNumber_Add(m, b, a4)
	a = m.M
	a5 = w2
	goto E
gR:
	ms = 0 - mr
	goto gS
H:
	if a7 != 0 {
		cf = a7
		goto cu
	}
	f0 = 0
	I = c
	J = f0
	K = b
	L = mu
	N = f
	O = fX
	P = f0
	Q = f0
	R = g
	S = d
	T = ce
	goto g
hE:
	mD = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if mB != 0 {
		goto hF
	}
	mE = mD
hG:
	xe = m.Env.PyLong_FromLong(m, mE+2)
	a = m.M
	a7 = xe
	goto H
gO:
	xb = m.G34
	if mz != xb {
		goto hH
	}
	AK = *(*float64)(unsafe.Add(a, uint32(b)+8))
	xc = m.Env.PyFloat_FromDouble(m, base.F64_add(AK, float64(2)))
	a = m.M
	a7 = xc
	goto H
gP:
	mB = fZ & 2
	mC = int32(uint32(fZ) >> 3)
	if mC == 1 {
		goto hE
	}
	if mC != 2 {
		goto hI
	}
	Ac = int64(*(*uint32)(unsafe.Add(a, uint32(b)+16)))
	Ad = int64(*(*uint32)(unsafe.Add(a, uint32(b)+12)))
	qF = Ac<<30 | Ad
	if mB != 0 {
		goto hJ
	}
	qG = qF
hK:
	w6 = m.Env.PyLong_FromLongLong(m, qG+2)
	a = m.M
	a7 = w6
	goto H
hI:
	w7 = m.G12
	w8 = *(*int32)(unsafe.Add(a, uint32(w7)+48))
	w9 = *(*int32)(unsafe.Add(a, uint32(w8)))
	xa = m.T0[w9].(func(*base.Module, int32, int32) int32)(m, b, a6)
	a = m.M
	a7 = xa
	goto H
hJ:
	qG = 0 - qF
	goto hK
hH:
	xd = m.Env.PyNumber_Add(m, b, a6)
	a = m.M
	a7 = xd
	goto H
hF:
	mE = 0 - mD
	goto hG
f8:
	xk = *(*int32)(unsafe.Add(a, uint32(y)+12))
	xl = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ci = xk - xl
	goto bT
bS:
	f8 = 0
	xj = m.Env.PyObject_RichCompare(m, y, f, f8)
	a = m.M
	mO = Fn3272(m, xj)
	a = m.M
	if f8 <= mO {
		cj = mO
		goto X
	}
	aG = 143
	aH = f8
	aI = y
	goto l
f6:
	mH = 3
	f3 = cg & mH
	mI = f2 & mH
	if !(uint32(f3) <= uint32(mI)) {
		dC = -1
		goto aB
	}
	if !(uint32(mI) <= uint32(f3)) {
		dC = 1
		goto aB
	}
	mJ = 3
	mK = int32(uint32(cg) >> (uint(mJ) % 32))
	mL = (mK - int32(uint32(f2)>>(uint(mJ)%32))) * (1 - f3)
	if mL != 0 {
		dC = mL
		goto aB
	}
	ch = mK
	goto f7
ga:
	mP = 0 - ci
	goto gb
aC:
	o5 = 146
	cB = Fn3290(m, e, d)
	a = m.M
	if cB == 0 {
		C = o5
		goto f
	}
	o6 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < o6 {
		goto cA
	}
	o7 = o6 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = o7
	if o7 != 0 {
		goto cA
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
cA:
	o8 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	zw = m.G12
	zx = m.G1
	bs = *(*int32)(unsafe.Add(a, uint32(zx)+uint32(_consts[96])))
	if o8 != zw {
		goto hL
	}
	gA = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if gA&1 == 0 {
		goto hM
	}
	o9 = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < o9 {
		cC = bs
		goto cB
	}
	*(*int32)(unsafe.Add(a, uint32(bs))) = o9 + 1
	cC = bs
cB:
	pe = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < pe {
		b = cC
		p = d
		e = cB
		goto e
	}
	pf = pe + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = pf
	if pf != 0 {
		b = cC
		p = d
		e = cB
		goto e
	}
	cF = cC
	cG = cB
	goto U
gc:
	mV = m.Env.PyErr_Occurred(m)
	a = m.M
	if mV == 0 {
		goto hN
	}
	xo = m.G18
	xp = *(*int32)(unsafe.Add(a, uint32(xo)))
	xq = m.Env.PyErr_GivenExceptionMatches(m, mV, xp)
	a = m.M
	if xq == 0 {
		goto aH
	}
	m.Env.PyErr_Clear(m)
	a = m.M
hN:
	mW = Fn3222(m, f9)
	a = m.M
	if mW == 0 {
		goto aH
	}
	B = mW
	goto bV
I:
	if a9 != 0 {
		aF = a9
		goto bW
	}
	aJ = B
	aK = 143
	aL = 0
	goto j
hO:
	m1 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if mZ != 0 {
		goto hP
	}
	m2 = m1
hQ:
	xB = m.Env.PyLong_FromLong(m, m2+1)
	a = m.M
	a9 = xB
	goto I
gd:
	xy = m.G34
	if mX != xy {
		goto hR
	}
	AL = *(*float64)(unsafe.Add(a, uint32(b)+8))
	xz = m.Env.PyFloat_FromDouble(m, base.F64_add(AL, float64(1)))
	a = m.M
	a9 = xz
	goto I
ge:
	mZ = ga & 2
	m0 = int32(uint32(ga) >> 3)
	if m0 == 1 {
		goto hO
	}
	if m0 != 2 {
		goto hS
	}
	Ae = int64(*(*uint32)(unsafe.Add(a, uint32(b)+16)))
	Af = int64(*(*uint32)(unsafe.Add(a, uint32(b)+12)))
	qH = Ae<<30 | Af
	if mZ != 0 {
		goto hT
	}
	qI = qH
hU:
	xt = m.Env.PyLong_FromLongLong(m, qI+1)
	a = m.M
	a9 = xt
	goto I
hS:
	xu = m.G12
	xv = *(*int32)(unsafe.Add(a, uint32(xu)+48))
	xw = *(*int32)(unsafe.Add(a, uint32(xv)))
	xx = m.T0[xw].(func(*base.Module, int32, int32) int32)(m, b, a8)
	a = m.M
	a9 = xx
	goto I
hT:
	qI = 0 - qH
	goto hU
hR:
	xA = m.Env.PyNumber_Add(m, b, a8)
	a = m.M
	a9 = xA
	goto I
hP:
	m2 = 0 - m1
	goto hQ
aD:
	dI = B
	dJ = gy
	dK = gz
	dL = aF
	dM = d
	dN = e
	dO = b
	dP = f
	goto R
cC:
	gy = 143
	gz = o4
	goto aD
J:
	if bb != 0 {
		ad = bb
		goto bX
	}
	o4 = 0
	goto cC
hV:
	m7 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if m5 != 0 {
		goto hW
	}
	m8 = m7
hX:
	xM = m.Env.PyLong_FromLong(m, m8+2)
	a = m.M
	bb = xM
	goto J
gf:
	xJ = m.G34
	if m3 != xJ {
		goto hY
	}
	AM = *(*float64)(unsafe.Add(a, uint32(b)+8))
	xK = m.Env.PyFloat_FromDouble(m, base.F64_add(AM, float64(2)))
	a = m.M
	bb = xK
	goto J
gg:
	m5 = gb & 2
	m6 = int32(uint32(gb) >> 3)
	if m6 == 1 {
		goto hV
	}
	if m6 != 2 {
		goto hZ
	}
	Ag = int64(*(*uint32)(unsafe.Add(a, uint32(b)+16)))
	Ah = int64(*(*uint32)(unsafe.Add(a, uint32(b)+12)))
	qJ = Ag<<30 | Ah
	if m5 != 0 {
		goto h0
	}
	qK = qJ
h1:
	xE = m.Env.PyLong_FromLongLong(m, qK+2)
	a = m.M
	bb = xE
	goto J
hZ:
	xF = m.G12
	xG = *(*int32)(unsafe.Add(a, uint32(xF)+48))
	xH = *(*int32)(unsafe.Add(a, uint32(xG)))
	xI = m.T0[xH].(func(*base.Module, int32, int32) int32)(m, b, ba)
	a = m.M
	bb = xI
	goto J
h0:
	qK = 0 - qJ
	goto h1
hY:
	xL = m.Env.PyNumber_Add(m, b, ba)
	a = m.M
	bb = xL
	goto J
hW:
	m8 = 0 - m7
	goto hX
gh:
	dD = *(*int32)(unsafe.Add(a, uint32(B)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = dD
	gd = *(*int32)(unsafe.Add(a, uint32(B)+8))
	nh = *(*int32)(unsafe.Add(a, uint32(dD)))
	if 1073741823 < nh {
		goto h2
	}
	*(*int32)(unsafe.Add(a, uint32(dD))) = nh + 1
h2:
	ni = *(*int32)(unsafe.Add(a, uint32(gd)))
	if 1073741823 < ni {
		goto h3
	}
	*(*int32)(unsafe.Add(a, uint32(gd))) = ni + 1
h3:
	nj = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < nj {
		goto cD
	}
	nk = nj + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = nk
	if nk != 0 {
		goto cD
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
cD:
	cn = gd
	nl = c + 112
	nm = dD
	nn = 2
	goto gi
bY:
	xT = *(*int32)(unsafe.Add(a, uint32(m9)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = xT
	xU = m.G1
	xV = m.G15
	xW = *(*int32)(unsafe.Add(a, uint32(xV)))
	xX = m.Env.PyErr_Format(m, xW, xU+58385, c+16)
	a = m.M
	o4 = ad
	goto cC
gj:
	nu = 0
	nv = m.Env.PyObject_IsTrue(m, F)
	a = m.M
	if nv < nu {
		aG = G
		aH = nu
		aI = F
		goto l
	}
	nw = nv
	goto gk
gl:
	nB = m.Env.PyErr_Occurred(m)
	a = m.M
	if nB == 0 {
		goto h4
	}
	x4 = m.G18
	x5 = *(*int32)(unsafe.Add(a, uint32(x4)))
	x6 = m.Env.PyErr_GivenExceptionMatches(m, nB, x5)
	a = m.M
	if x6 == 0 {
		C = G
		goto f
	}
	m.Env.PyErr_Clear(m)
	a = m.M
h4:
	nC = Fn3222(m, ge)
	a = m.M
	if nC == 0 {
		C = G
		goto f
	}
	v = nC
	goto b6
cE:
	cH = v
	cI = G
	cJ = 0
	cK = V
	goto y
K:
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = bc
	if bc == 0 {
		goto cE
	}
	goto gq
h5:
	nH = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if nF != 0 {
		goto h6
	}
	nI = nH
h7:
	yh = m.Env.PyLong_FromLong(m, nI+2)
	a = m.M
	bc = yh
	goto K
gm:
	ye = m.G34
	if nD != ye {
		goto h8
	}
	AN = *(*float64)(unsafe.Add(a, uint32(b)+8))
	yf = m.Env.PyFloat_FromDouble(m, base.F64_add(AN, float64(2)))
	a = m.M
	bc = yf
	goto K
gn:
	nF = gf & 2
	nG = int32(uint32(gf) >> 3)
	if nG == 1 {
		goto h5
	}
	if nG != 2 {
		goto h9
	}
	Ai = int64(*(*uint32)(unsafe.Add(a, uint32(b)+16)))
	Aj = int64(*(*uint32)(unsafe.Add(a, uint32(b)+12)))
	qL = Ai<<30 | Aj
	if nF != 0 {
		goto ia
	}
	qM = qL
ib:
	x9 = m.Env.PyLong_FromLongLong(m, qM+2)
	a = m.M
	bc = x9
	goto K
h9:
	ya = m.G12
	yb = *(*int32)(unsafe.Add(a, uint32(ya)+48))
	yc = *(*int32)(unsafe.Add(a, uint32(yb)))
	yd = m.T0[yc].(func(*base.Module, int32, int32) int32)(m, b, cp)
	a = m.M
	bc = yd
	goto K
ia:
	qM = 0 - qL
	goto ib
h8:
	yg = m.Env.PyNumber_Add(m, b, cp)
	a = m.M
	bc = yg
	goto K
h6:
	nI = 0 - nH
	goto h7
L:
	if be == 0 {
		goto cE
	}
	ae = be
	goto b7
ic:
	nN = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if nL != 0 {
		goto id
	}
	nO = nN
ie:
	ys = m.Env.PyLong_FromLong(m, nO+3)
	a = m.M
	be = ys
	goto L
gr:
	yp = m.G34
	if nJ != yp {
		goto ig
	}
	AO = *(*float64)(unsafe.Add(a, uint32(b)+8))
	yq = m.Env.PyFloat_FromDouble(m, base.F64_add(AO, float64(3)))
	a = m.M
	be = yq
	goto L
gs:
	nL = gg & 2
	nM = int32(uint32(gg) >> 3)
	if nM == 1 {
		goto ic
	}
	if nM != 2 {
		goto ih
	}
	Ak = int64(*(*uint32)(unsafe.Add(a, uint32(b)+16)))
	Al = int64(*(*uint32)(unsafe.Add(a, uint32(b)+12)))
	qN = Ak<<30 | Al
	if nL != 0 {
		goto ii
	}
	qO = qN
ij:
	yk = m.Env.PyLong_FromLongLong(m, qO+3)
	a = m.M
	be = yk
	goto L
ih:
	yl = m.G12
	ym = *(*int32)(unsafe.Add(a, uint32(yl)+48))
	yn = *(*int32)(unsafe.Add(a, uint32(ym)))
	yo = m.T0[yn].(func(*base.Module, int32, int32) int32)(m, b, bd)
	a = m.M
	be = yo
	goto L
ii:
	qO = 0 - qN
	goto ij
ig:
	yr = m.Env.PyNumber_Add(m, b, bd)
	a = m.M
	be = yr
	goto L
id:
	nO = 0 - nN
	goto ie
s:
	cH = bo
	cI = bp
	cJ = bq
	cK = br
	goto y
cF:
	cH = ct
	cI = o2
	cJ = o3
	cK = 0
	goto y
ce:
	o2 = o1
	o3 = 0
	goto cF
cG:
	o1 = 144
	goto ce
cH:
	o2 = 144
	o3 = w
	goto cF
b8:
	yT = *(*int32)(unsafe.Add(a, uint32(nP)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = yT
	yU = m.G1
	yV = m.G15
	yW = *(*int32)(unsafe.Add(a, uint32(yV)))
	yX = m.Env.PyErr_Format(m, yW, yU+58385, c+32)
	a = m.M
	bo = v
	bp = G
	bq = ae
	br = V
	goto s
gt:
	gj = *(*int32)(unsafe.Add(a, uint32(v)+8))
	gk = *(*int32)(unsafe.Add(a, uint32(v)+12))
	nW = *(*int32)(unsafe.Add(a, uint32(gk)))
	if 1073741823 < nW {
		goto ik
	}
	*(*int32)(unsafe.Add(a, uint32(gk))) = nW + 1
ik:
	nX = *(*int32)(unsafe.Add(a, uint32(gj)))
	if 1073741823 < nX {
		goto il
	}
	*(*int32)(unsafe.Add(a, uint32(gj))) = nX + 1
il:
	nY = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < nY {
		goto cI
	}
	nZ = nY + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = nZ
	if nZ != 0 {
		goto cI
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
cI:
	cs = gj
	bf = gk
	n0 = c + 112
	n1 = 2
	goto gu
gv:
	n8 = 0
	n9 = m.Env.PyObject_IsTrue(m, H)
	a = m.M
	if n9 < n8 {
		aG = G
		aH = n8
		aI = H
		goto l
	}
	oa = n9
	goto gw
gx:
	of = m.Env.PyErr_Occurred(m)
	a = m.M
	if of == 0 {
		goto im
	}
	yF = m.G18
	yG = *(*int32)(unsafe.Add(a, uint32(yF)))
	yH = m.Env.PyErr_GivenExceptionMatches(m, of, yG)
	a = m.M
	if yH == 0 {
		goto cG
	}
	m.Env.PyErr_Clear(m)
	a = m.M
im:
	og = Fn3222(m, gl)
	a = m.M
	if og == 0 {
		goto cG
	}
	w = og
	goto ch
M:
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = bg
	if bg != 0 {
		goto gB
	}
	goto cH
in:
	ol = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if oj != 0 {
		goto io
	}
	om = ol
ip:
	yS = m.Env.PyLong_FromLong(m, om+1)
	a = m.M
	bg = yS
	goto M
gy:
	yP = m.G34
	if oh != yP {
		goto iq
	}
	AP = *(*float64)(unsafe.Add(a, uint32(b)+8))
	yQ = m.Env.PyFloat_FromDouble(m, base.F64_add(AP, float64(1)))
	a = m.M
	bg = yQ
	goto M
gz:
	oj = gm & 2
	ok = int32(uint32(gm) >> 3)
	if ok == 1 {
		goto in
	}
	if ok != 2 {
		goto ir
	}
	Am = int64(*(*uint32)(unsafe.Add(a, uint32(b)+16)))
	An = int64(*(*uint32)(unsafe.Add(a, uint32(b)+12)))
	qP = Am<<30 | An
	if oj != 0 {
		goto is
	}
	qQ = qP
it:
	yK = m.Env.PyLong_FromLongLong(m, qQ+1)
	a = m.M
	bg = yK
	goto M
ir:
	yL = m.G12
	yM = *(*int32)(unsafe.Add(a, uint32(yL)+48))
	yN = *(*int32)(unsafe.Add(a, uint32(yM)))
	yO = m.T0[yN].(func(*base.Module, int32, int32) int32)(m, b, cv)
	a = m.M
	bg = yO
	goto M
is:
	qQ = 0 - qP
	goto it
iq:
	yR = m.Env.PyNumber_Add(m, b, cv)
	a = m.M
	bg = yR
	goto M
io:
	om = 0 - ol
	goto ip
N:
	if bi == 0 {
		goto cH
	}
	af = bi
	goto ci
iu:
	or = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if op != 0 {
		goto iv
	}
	os = or
iw:
	y8 = m.Env.PyLong_FromLong(m, os+3)
	a = m.M
	bi = y8
	goto N
gC:
	y5 = m.G34
	if on != y5 {
		goto ix
	}
	AQ = *(*float64)(unsafe.Add(a, uint32(b)+8))
	y6 = m.Env.PyFloat_FromDouble(m, base.F64_add(AQ, float64(3)))
	a = m.M
	bi = y6
	goto N
gD:
	op = gn & 2
	oq = int32(uint32(gn) >> 3)
	if oq == 1 {
		goto iu
	}
	if oq != 2 {
		goto iy
	}
	Ao = int64(*(*uint32)(unsafe.Add(a, uint32(b)+16)))
	Ap = int64(*(*uint32)(unsafe.Add(a, uint32(b)+12)))
	qR = Ao<<30 | Ap
	if op != 0 {
		goto iz
	}
	qS = qR
iA:
	y0 = m.Env.PyLong_FromLongLong(m, qS+3)
	a = m.M
	bi = y0
	goto N
iy:
	y1 = m.G12
	y2 = *(*int32)(unsafe.Add(a, uint32(y1)+48))
	y3 = *(*int32)(unsafe.Add(a, uint32(y2)))
	y4 = m.T0[y3].(func(*base.Module, int32, int32) int32)(m, b, bh)
	a = m.M
	bi = y4
	goto N
iz:
	qS = 0 - qR
	goto iA
ix:
	y7 = m.Env.PyNumber_Add(m, b, bh)
	a = m.M
	bi = y7
	goto N
iv:
	os = 0 - or
	goto iw
aJ:
	oZ = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < oZ {
		b = cA
		p = d
		e = cz
		goto e
	}
	o0 = oZ + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = o0
	if o0 != 0 {
		b = cA
		p = d
		e = cz
		goto e
	}
	cF = cA
	cG = cz
	goto U
O:
	if bn != 0 {
		cA = bn
		goto aJ
	}
	gx = 0
	I = c
	J = gx
	K = b
	L = gv
	N = f
	O = dF
	P = gx
	Q = gx
	R = g
	S = d
	T = cz
	goto g
iB:
	oX = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if oV != 0 {
		goto iC
	}
	oY = oX
iD:
	zv = m.Env.PyLong_FromLong(m, oY+3)
	a = m.M
	bn = zv
	goto O
cj:
	zq = *(*int32)(unsafe.Add(a, uint32(ot)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = zq
	zr = m.G1
	zs = m.G15
	zt = *(*int32)(unsafe.Add(a, uint32(zs)))
	zu = m.Env.PyErr_Format(m, zt, zr+58385, c+48)
	a = m.M
	bo = ct
	bp = 144
	bq = w
	br = af
	goto s
gE:
	gs = *(*int32)(unsafe.Add(a, uint32(w)+8))
	gt = *(*int32)(unsafe.Add(a, uint32(w)+12))
	oA = *(*int32)(unsafe.Add(a, uint32(gt)))
	if 1073741823 < oA {
		goto iE
	}
	*(*int32)(unsafe.Add(a, uint32(gt))) = oA + 1
iE:
	oB = *(*int32)(unsafe.Add(a, uint32(gs)))
	if 1073741823 < oB {
		goto iF
	}
	*(*int32)(unsafe.Add(a, uint32(gs))) = oB + 1
iF:
	oC = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < oC {
		goto cJ
	}
	oD = oC + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = oD
	if oD != 0 {
		goto cJ
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
cJ:
	bj = gt
	cy = gs
	oE = c + 112
	oF = 2
	goto gF
gG:
	bk = m.Env.PyTuple_New(m, int32(1))
	a = m.M
	if bk == 0 {
		oM = 0
		pG = c
		pH = d
		pI = oM
		pJ = 144
		pK = oM
		dQ = gu
		pL = g
		pM = e
		pN = b
		pO = f
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(bk)+16)) = gu
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = bk
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = 0
	zf = m.G13
	bl = Fn3214(m, zf, de, -2147483647)
	a = m.M
	oN = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < oN {
		goto cK
	}
	oO = oN + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = oO
	if oO != 0 {
		goto cK
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
cK:
	gv = 144
	dF = 0
	if bl == dF {
		bw = gv
		bx = dF
		goto o
	}
	cz = m.Env.PyNumber_Add(m, e, bl)
	a = m.M
	if cz == 0 {
		aG = gv
		aH = dF
		aI = bl
		goto l
	}
	oP = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < oP {
		goto cL
	}
	oQ = oP + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = oQ
	if oQ != 0 {
		goto cL
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
cL:
	oR = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < oR {
		goto cM
	}
	oS = oR + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = oS
	if oS != 0 {
		goto cM
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
cM:
	oT = *(*int32)(unsafe.Add(a, uint32(b)+4))
	zg = m.G12
	zh = m.G1
	bm = *(*int32)(unsafe.Add(a, uint32(zh)+uint32(_consts[104])))
	if oT != zg {
		goto iG
	}
	gw = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if gw&1 == 0 {
		goto iH
	}
	oU = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < oU {
		cA = bm
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(bm))) = oU + 1
	cA = bm
	goto aJ
iG:
	zn = m.G34
	if oT != zn {
		goto iI
	}
	AR = *(*float64)(unsafe.Add(a, uint32(b)+8))
	zo = m.Env.PyFloat_FromDouble(m, base.F64_add(AR, float64(3)))
	a = m.M
	bn = zo
	goto O
iH:
	oV = gw & 2
	oW = int32(uint32(gw) >> 3)
	if oW == 1 {
		goto iB
	}
	if oW != 2 {
		goto iJ
	}
	Aq = int64(*(*uint32)(unsafe.Add(a, uint32(b)+16)))
	Ar = int64(*(*uint32)(unsafe.Add(a, uint32(b)+12)))
	qT = Aq<<30 | Ar
	if oV != 0 {
		goto iK
	}
	qU = qT
iL:
	zi = m.Env.PyLong_FromLongLong(m, qU+3)
	a = m.M
	bn = zi
	goto O
iJ:
	zj = m.G12
	zk = *(*int32)(unsafe.Add(a, uint32(zj)+48))
	zl = *(*int32)(unsafe.Add(a, uint32(zk)))
	zm = m.T0[zl].(func(*base.Module, int32, int32) int32)(m, b, bm)
	a = m.M
	bn = zm
	goto O
iK:
	qU = 0 - qT
	goto iL
iI:
	zp = m.Env.PyNumber_Add(m, b, bm)
	a = m.M
	bn = zp
	goto O
iC:
	oY = 0 - oX
	goto iD
P:
	if bt != 0 {
		cC = bt
		goto cB
	}
	gB = 0
	I = c
	J = gB
	K = b
	L = o5
	N = f
	O = gB
	P = V
	Q = gB
	R = g
	S = d
	T = cB
	goto g
iM:
	pc = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if pa != 0 {
		goto iN
	}
	pd = pc
iO:
	zG = m.Env.PyLong_FromLong(m, pd+1)
	a = m.M
	bt = zG
	goto P
hL:
	zD = m.G34
	if o8 != zD {
		goto iP
	}
	AS = *(*float64)(unsafe.Add(a, uint32(b)+8))
	zE = m.Env.PyFloat_FromDouble(m, base.F64_add(AS, float64(1)))
	a = m.M
	bt = zE
	goto P
hM:
	pa = gA & 2
	pb = int32(uint32(gA) >> 3)
	if pb == 1 {
		goto iM
	}
	if pb != 2 {
		goto iQ
	}
	As = int64(*(*uint32)(unsafe.Add(a, uint32(b)+16)))
	At = int64(*(*uint32)(unsafe.Add(a, uint32(b)+12)))
	qV = As<<30 | At
	if pa != 0 {
		goto iR
	}
	qW = qV
iS:
	zy = m.Env.PyLong_FromLongLong(m, qW+1)
	a = m.M
	bt = zy
	goto P
iQ:
	zz = m.G12
	zA = *(*int32)(unsafe.Add(a, uint32(zz)+48))
	zB = *(*int32)(unsafe.Add(a, uint32(zA)))
	zC = m.T0[zB].(func(*base.Module, int32, int32) int32)(m, b, bs)
	a = m.M
	bt = zC
	goto P
iR:
	qW = 0 - qV
	goto iS
iP:
	zF = m.Env.PyNumber_Add(m, b, bs)
	a = m.M
	bt = zF
	goto P
iN:
	pd = 0 - pc
	goto iO
eB:
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = cL
	zJ = m.G1
	zK = *(*int32)(unsafe.Add(a, uint32(zJ)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = l1
	dG = m.Env.PyObject_VectorcallMethod(m, zK, c+112, int32(-2147483646), int32(0))
	a = m.M
	pu = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < pu {
		goto cN
	}
	pv = pu + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = pv
	if pv != 0 {
		goto cN
	}
	m.Env.X_Py_Dealloc(m, l1)
	a = m.M
cN:
	pw = *(*int32)(unsafe.Add(a, uint32(cL)))
	if 1073741823 < pw {
		goto cO
	}
	px = pw + -1
	*(*int32)(unsafe.Add(a, uint32(cL))) = px
	if px != 0 {
		goto cO
	}
	m.Env.X_Py_Dealloc(m, cL)
	a = m.M
cO:
	if dG == 0 {
		at = pt
		au = 0
		av = p
		aw = e
		ax = b
		ay = f
		goto i
	}
	py = *(*int32)(unsafe.Add(a, uint32(dG)))
	if 1073741823 < py {
		goto cP
	}
	pz = py + -1
	*(*int32)(unsafe.Add(a, uint32(dG))) = pz
	if pz != 0 {
		goto cP
	}
	m.Env.X_Py_Dealloc(m, dG)
	a = m.M
cP:
	zL = m.G1
	gF = *(*int32)(unsafe.Add(a, uint32(zL)+uint32(_consts[90])))
	pA = *(*int32)(unsafe.Add(a, uint32(gF)))
	if 1073741823 < pA {
		dH = gF
		goto iT
	}
	*(*int32)(unsafe.Add(a, uint32(gF))) = pA + 1
	zM = m.G1
	zN = *(*int32)(unsafe.Add(a, uint32(zM)+uint32(_consts[90])))
	dH = zN
iT:
	pB = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < pB {
		o = dH
		D = g
		r = p
		s = b
		t = f
		goto u
	}
	pC = pB + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = pC
	if pC != 0 {
		o = dH
		D = g
		r = p
		s = b
		t = f
		goto u
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	o = dH
	D = g
	r = p
	s = b
	t = f
	goto u
}
func Fn11270(m *base.Module, l0 int32) int32 {
	a := m.M
	var oY, c, oZ, ff, o0, o1, o2, fg, fh, c7, c8, fi, fj, fk, fl, fm int32
	var fn, dU, o3, o4, o5, o6, dV, fo, dW, fp, o7, fq, dX, o8, dY, o9 int32
	var fr, dZ, fs, ft, d0, fu, fv, d1, C, bW, fw, fx, d2, pa, pb, bs int32
	var c9, aT, pc, pd, fy, fz, pe, fA, fB, d3, bX, pf, pg, d4, da, d5 int32
	var d6, db, dc, d7, d8, dd, d9, ph, pi, fC, fD, de, pj, df, fE, fF int32
	var pk, fG, fH, ea, dg, fI, fJ, fK, eb, ec, fL, fM, fN, fO, fP, ed int32
	var bt, pl, pm, pn, fQ, bu, po, fR, pp, fS, pq, fT, pr, fU, ps, fV int32
	var pt, pu, fW, bY, fX, fY, fZ, f0, pv, pw, f1, px, py, ee, pz, f2 int32
	var pA, pB, pC, ef, pD, pE, pF, pG, eg, pH, pI, f3, pJ, pK, pL, pM int32
	var pN, pO, pP, z, pQ, bZ, pR, pS, bv, f4, pT, pU, pV, f5, f6, b0 int32
	var pW, pX, bw, f7, pY, pZ, p0, f8, f9, b1, p1, p2, bx, ga, p3, p4 int32
	var p5, gb, gc, b2, p6, p7, by, gd, p8, p9, qa, ge, gf, b3, qb, qc int32
	var bz, gg, qd, qe, qf, gh, gi, b4, qg, qh, bA, gj, qi, qj, qk, gk int32
	var gl, b5, ql, qm, bB, gm, qn, qo, qp, gn, gp, b6, qq, qr, bC, gq int32
	var qs, qt, qu, gr, gs, bD, qv, qw, bE, gt, qx, qy, qz, gu, gv, dh int32
	var qA, qB, qC, qD, O, gw, gx, di, gy, bF, gz, qE, qF, qG, gA, gB int32
	var bG, gC, qH, qI, qJ, gD, gE, gF, gG, eh, qK, qL, gH, qM, aU, gI int32
	var qN, gJ, bH, gK, qO, qP, qQ, gL, gM, gN, gO, qR, qS, bI, gP, gQ int32
	var qT, qU, qV, gR, gS, gT, b7, qW, qX, qY, qZ, aV, q0, gU, q1, q2 int32
	var q3, gV, gW, gX, b8, q4, q5, q6, q7, aW, q8, gY, q9, ra, rb, gZ int32
	var g0, rc, g1, rd, re, g2, rf, rg, rh, ri, aX, g3, g4, rj, rk, rl int32
	var g5, g6, g7, b9, rm, rn, ro, rp, aY, rq, g8, rr, rs, rt, g9, ha int32
	var ei, dj, ru, hb, rv, rw, r, A, dk, rx, ry, bJ, hc, ca, rz, rA int32
	var rB, rC, aZ, rD, rE, a0, hd, he, hf, hg, rF, rG, rH, hh, rI, rJ int32
	var hi, hj, hk, hl, ej, hm, cb, rK, rL, rM, rN, Z, rO, rP, rQ, rR int32
	var hn, rS, rT, ho, hp, hq, hr, ek, hs, cc, rU, rV, rW, rX, T, rY int32
	var rZ, r0, r1, r2, ht, r3, r4, hu, hv, hw, hx, hy, r5, r6, r7, aa int32
	var r8, hz, hA, hB, hC, r9, sa, sb, hD, hE, hF, hG, sc, sd, ab, dl int32
	var el, se, sf, ac, sg, hH, sh, hI, si, sj, a1, hJ, hK, hL, hM, hN int32
	var em, hO, hP, y, cd, hQ, hR, hS, hT, hU, D, hV, hW, hX, hY, P int32
	var dm, en, hZ, sk, sl, j, eo, h0, sm, sn, h1, h2, h3, h4, h5, h6 int32
	var h7, h8, ep, U, h9, eq, ce, so, sp, sq, sr, bK, ss, ia, st, su int32
	var a2, ib, ic, sv, sw, sx, id, sy, sz, ie, ig, ih, ii, er, ij, cf int32
	var sA, sB, sC, sD, V, sE, sF, sG, sH, sI, ik, sJ, sK, il, im, in int32
	var io, es, ip, cg, sL, sM, sN, sO, ad, sP, sQ, sR, sS, iq, sT, sU int32
	var ir, is, it, iu, et, iv, ch, sV, sW, sX, sY, ae, sZ, s0, s1, s2 int32
	var iw, s3, s4, ix, iy, iz, iA, eu, iB, ci, s5, s6, s7, s8, W, s9 int32
	var ta, tb, tc, td, iC, te, tf, iD, iE, iF, iG, ev, ew, cj, tg, th int32
	var ti, tj, a3, tk, a4, iH, iI, tl, tm, tn, iJ, to, tp, iK, iL, iM int32
	var iN, ck, Q, iO, iP, tq, tr, ts, iQ, iR, tt, tu, tv, cl, tw, tx int32
	var ty, tz, af, tA, cm, a5, iS, iT, iU, tB, tC, tD, iV, tE, tF, iW int32
	var iX, iY, iZ, tG, tH, ag, tI, i0, i1, i2, i3, tJ, tK, tL, i4, i5 int32
	var i6, i7, i8, i9, ja, jb, jc, jd, je, jf, jg, tM, tN, bL, jh, ji int32
	var x, jj, jk, jl, q, cn, jm, jn, s, jo, jp, jq, jr, js, jt, ex int32
	var co, ey, ju, tO, tP, i, jv, jw, tQ, tR, jx, jy, jz, t, jA, cp int32
	var tS, tT, tU, tV, ah, tW, tX, tY, tZ, jB, t0, t1, jC, jD, jE, jF int32
	var jG, t2, t3, ai, t4, jH, t5, jI, t6, t7, a6, jJ, jK, jL, cq, t8 int32
	var t9, ua, ub, a7, uc, ud, a8, jM, jN, jO, jP, ue, uf, ug, jQ, uh int32
	var ui, jR, jS, jT, jU, jV, cr, uj, uk, ul, um, aj, un, uo, up, uq int32
	var jW, ur, us, jX, jY, jZ, j0, j1, ut, uu, ak, uv, j2, uw, j3, ux int32
	var uy, a9, j4, j5, j6, cs, uz, uA, uB, uC, ba, j7, uD, uE, bb, j8 int32
	var j9, ka, kb, uF, uG, uH, kc, uI, uJ, kd, ke, kf, kg, uK, uL, al int32
	var ct, cu, cv, cw, cx, cy, uM, kh, ki, kj, kk, uN, uO, uP, kl, km int32
	var kn, ko, kp, kq, kr, ks, kt, cz, uQ, uR, uS, uT, am, uU, uV, ez int32
	var ku, kv, kw, uW, uX, uY, kx, ky, dn, uZ, kz, u0, u1, b, u2, u3 int32
	var kA, kB, kC, u4, u5, kD, kE, kF, cA, u6, u7, u8, u9, X, va, vb int32
	var eA, kG, vc, vd, ve, kH, vf, vg, kI, kJ, kK, kL, kM, cB, vh, vi int32
	var vj, vk, an, vl, vm, vn, vo, kN, vp, vq, kO, kP, kQ, kR, kS, cC int32
	var vr, vs, vt, vu, ao, vv, vw, vx, vy, kT, vz, vA, kU, kV, kW, kX int32
	var Y, kY, kZ, vB, vC, vD, vE, k0, cD, vF, vG, vH, vI, R, k1, vJ int32
	var vK, eB, k2, cE, vL, vM, vN, k3, vO, vP, k4, k5, k6, k7, eC, k8 int32
	var cF, vQ, vR, vS, vT, ap, vU, vV, vW, vX, k9, vY, vZ, la, lb, lc int32
	var ld, eD, eE, cG, v0, v1, v2, v3, bM, v4, le, v5, v6, bc, lf, lg int32
	var v7, v8, v9, lh, wa, wb, li, lj, lk, ll, eF, eG, cH, wc, wd, we int32
	var wf, bN, wg, lm, wh, wi, bd, ln, lo, wj, wk, wl, lp, wm, wn, lq int32
	var lr, ls, lt, eH, eI, cI, wo, wp, wq, wr, bO, ws, lu, wt, wu, be int32
	var lv, lw, wv, ww, wx, lx, wy, wz, ly, lz, lA, lB, eJ, eK, cJ, wA int32
	var wB, wC, wD, bP, wE, lC, wF, wG, bf, lD, lE, wH, wI, wJ, lF, wK int32
	var wL, lG, lH, lI, lJ, eL, eM, cK, wM, wN, wO, wP, bQ, wQ, lK, wR int32
	var wS, bg, lL, lM, wT, wU, wV, lN, wW, wX, lO, lP, lQ, lR, eN, lS int32
	var cL, wY, wZ, w0, w1, aq, w2, w3, w4, w5, lT, w6, w7, lU, lV, lW int32
	var lX, eO, lY, cM, w8, w9, xa, xb, ar, xc, xd, xe, xf, lZ, xg, xh int32
	var l1, l2, l3, l4, eP, l5, cN, xi, xj, xk, xl, as, xm, xn, xo, xp int32
	var l6, xq, xr, l7, l8, l9, ma, eQ, mb, cO, xs, xt, xu, xv, at, xw int32
	var xx, xy, xz, mc, xA, xB, md, me, mf, mg, eR, mh, cP, xC, xD, xE int32
	var xF, au, xG, xH, xI, xJ, mi, xK, xL, mj, mk, ml, mm, eS, mn, cQ int32
	var xM, xN, xO, xP, av, xQ, xR, xS, xT, mo, xU, xV, mp, mq, mr, ms int32
	var eT, mt, cR, xW, xX, xY, xZ, aw, x0, x1, x2, x3, mu, x4, x5, mv int32
	var mw, mx, my, eU, mz, cS, x6, x7, x8, x9, ax, ya, yb, yc, yd, mA int32
	var ye, yf, mB, mC, mD, mE, eV, mF, cT, yg, yh, yi, yj, ay, yk, yl int32
	var ym, yn, mG, yo, yp, mH, mI, mJ, mK, eW, mL, cU, yq, yr, ys, yt int32
	var az, yu, yv, yw, yx, mM, yy, yz, mN, mO, mP, mQ, eX, mR, cV, yA int32
	var yB, yC, yD, aA, yE, yF, yG, yH, mS, yI, yJ, mT, mU, mV, mW, eY int32
	var mX, cW, yK, yL, yM, yN, aB, yO, yP, yQ, yR, mY, yS, yT, mZ, m0 int32
	var m1, m2, eZ, m3, cX, yU, yV, yW, yX, aC, yY, yZ, y0, y1, m4, y2 int32
	var y3, m5, m6, m7, m8, e0, m9, cY, y4, y5, y6, y7, aD, y8, y9, za int32
	var zb, na, zc, zd, nb, nc, nd, ne, e1, nf, cZ, ze, zf, zg, zh, aE int32
	var zi, zj, zk, zl, ng, zm, zn, nh, ni, nj, nk, e2, nl, c0, zo, zp int32
	var zq, zr, aF, zs, zt, zu, zv, nm, zw, zx, nn, no, np, nq, zy, zz int32
	var nr, zA, zB, ns, bh, zC, zD, zE, nt, zF, zG, nu, nv, nw, nx, e3 int32
	var e4, c1, zH, zI, zJ, zK, bR, zL, ny, zM, zN, bi, nz, nA, zO, zP int32
	var zQ, nB, zR, zS, nC, nD, nE, nF, nG, zT, zU, nH, zV, bj, zW, nI int32
	var nJ, zX, zY, zZ, nK, nL, nM, nN, N, nO, do, nP, z0, z1, z2, nQ int32
	var nR, z3, z4, z5, nS, nT, z6, z7, z8, nU, nV, z9, Aa, Ab, nW, nX int32
	var f, g, h, nY, e5, e6, e7, nZ, n0, n1, n2, aG, aH, aI, n3, n4 int32
	var n5, n6, n7, dp, dq, dr, n8, n9, oa, ob, aJ, aK, aL, bk, bl, oc int32
	var od, oe, ds, dt, du, dv, e8, e9, fa, dw, of, og, oh, oi, oj, ok int32
	var bS, bT, bU, bV, ol, om, on, oo, op, oq, aM, aN, aO, aP, aQ, aR int32
	var aS, or, u, v, w, os, ot, ou, ov, ow, dx, dy, dz, dA, dB, dC int32
	var ox, dD, dE, dF, dG, dH, dI, dJ, dK, E, B, F, G, H, I, J int32
	var K, L, oy, oz, dL, dM, dN, dO, dP, dQ, dR, dS, oA, oB, c2, c3 int32
	var c4, c5, c6, bm, bn, oC, oD, oE, oF, k, l, n, o, p, oG, oH int32
	var bo, bp, bq, br, oI, oJ, oK, oL, oM, oN, oO, Ac, Ad, Ae, fb, fc int32
	var oP, oQ, oR, oS, S, d, e, Af, oT, Ag, Ah, fd, oU, dT, Ai, oV int32
	var oW, Aj, Ak, Al, Am, An, Ao, oX, fe int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = o7, q0, q8, rq, rD, rE, rO, rY, rZ, r8, ss, sE, sF, sP, sZ, s9
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = ta, tk, tA, tI, tW, uc, ud, un, uD, uE, uM, uU, va, vl, vv, vJ
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = vU, v4, wg, ws, wE, wQ, w2, xc, xm, xw, xG, xQ, x0, ya, yk, yu
	_, _, _, _, _, _, _, _ = yE, yO, yY, y8, zi, zs, zL, zW
	oY = m.G0
	c = oY - 256
	m.G0 = c
	oZ = m.G1
	ff = *(*int32)(unsafe.Add(a, uint32(oZ)+uint32(_consts[106])))
	if ff == 0 {
		goto bH
	}
	if ff != l0 {
		goto bI
	}
	fe = 0
B:
	m.G0 = c + 256
	return fe
bH:
	fg = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < fg {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = fg + 1
bJ:
	fh = m.G1
	*(*int32)(unsafe.Add(a, uint32(fh)+uint32(_consts[106]))) = l0
	c7 = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fh)+uint32(_consts[107]))) = c7
	c8 = 0
	if c7 == c8 {
		S = c8
		goto g
	}
	fi = *(*int32)(unsafe.Add(a, uint32(c7)))
	if 1073741823 < fi {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(c7))) = fi + 1
bK:
	fj = m.G1
	fk = m.Env.PyImport_AddModuleRef(m, fj+15224)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fj)+uint32(_consts[108]))) = fk
	if fk == 0 {
		S = c8
		goto g
	}
	fl = m.G1
	fm = m.Env.PyImport_AddModuleRef(m, fl+54893)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fl)+uint32(_consts[109]))) = fm
	if fm == 0 {
		S = c8
		goto g
	}
	fn = 0
	dU = m.G1
	o3 = *(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[106])))
	o4 = *(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[108])))
	o5 = m.Env.PyObject_SetAttrString(m, o3, dU+80526, o4)
	a = m.M
	if o5 < fn {
		S = fn
		goto g
	}
	o6 = m.G7
	dV = *(*int32)(unsafe.Add(a, uint32(o6)))
	if dV&-65536 == 51314688 {
		goto bL
	}
	fo = 16
	*(*int32)(unsafe.Add(a, uint32(c+32))) = int32(uint32(dV) >> 24)
	*(*int32)(unsafe.Add(a, uint32(c+36))) = int32(uint32(dV)>>(uint(fo)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 64424509443
	dW = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = dW + 43683
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = dW + 43845
	fp = c + 48
	o7 = m.Env.PyOS_snprintf(m, fp, int32(200), dW+65154, c+fo)
	a = m.M
	fq = 1
	dX = 0
	o8 = m.Env.PyErr_WarnEx(m, dX, fp, fq)
	a = m.M
	if o8 < dX {
		d = fq
		e = dX
		goto a
	}
bL:
	dY = 0
	o9 = m.G1
	fr = m.Env.PyTuple_New(m, dY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o9)+uint32(_consts[110]))) = fr
	if fr == dY {
		S = dY
		goto g
	}
	dZ = 0
	fs = m.G1
	ft = m.Env.PyBytes_FromStringAndSize(m, fs+100125, dZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fs)+uint32(_consts[111]))) = ft
	if ft == dZ {
		S = dZ
		goto g
	}
	d0 = 0
	fu = m.G1
	fv = m.Env.PyUnicode_FromStringAndSize(m, fu+100125, d0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fu)+uint32(_consts[112]))) = fv
	if fv == d0 {
		S = d0
		goto g
	}
	d1 = 0
	C = m.Env.PyBytes_FromStringAndSize(m, d1, int32(7160))
	a = m.M
	if C == d1 {
		d = 1
		e = d1
		goto a
	}
	bW = C + 16
	fw = 0
	fx = fw
	d2 = fw
bM:
	pa = m.G1
	pb = int32(*(*uint8)(unsafe.Add(a, uint32(pa+634848+d2))))
	bs = fx
	c9 = pb | 65280
	aT = d2 + 1
bN:
	if c9&1 == 0 {
		goto bO
	}
	pc = m.G1
	pd = int32(*(*uint8)(unsafe.Add(a, uint32(pc+634848+aT))))
	*(*uint8)(unsafe.Add(a, uint32(bW+bs))) = uint8(pd)
	fy = 1
	db = bs + fy
	dc = aT + fy
bP:
	if 7160 <= uint32(db) {
		goto bQ
	}
	if c9&512 == 0 {
		fx = db
		d2 = dc
		goto bM
	}
	bs = db
	c9 = int32(uint32(c9) >> 1)
	aT = dc
	goto bN
bI:
	o0 = m.G1
	o1 = m.G6
	o2 = *(*int32)(unsafe.Add(a, uint32(o1)))
	m.Env.PyErr_SetString(m, o2, o0+97883)
	a = m.M
	fe = -1
	goto B
h:
	An = m.G1
	Ao = *(*int32)(unsafe.Add(a, uint32(An)+uint32(_consts[106])))
	if Ao != 0 {
		goto bR
	}
	oX = -1
bS:
	fe = oX
	goto B
a:
	Af = m.G1
	oT = *(*int32)(unsafe.Add(a, uint32(Af)+uint32(_consts[106])))
	if oT == 0 {
		goto bT
	}
	Ag = m.G1
	Ah = *(*int32)(unsafe.Add(a, uint32(Ag)+uint32(_consts[107])))
	if e^1|base.B2i32(Ah == 0) != 0 {
		dT = oT
		goto bU
	}
	fd = m.G1
	Fn11290(m, fd+43678, d, fd+2615)
	a = m.M
	oU = *(*int32)(unsafe.Add(a, uint32(fd)+uint32(_consts[106])))
	if oU == 0 {
		goto h
	}
	dT = oU
bU:
	Ai = m.G1
	*(*int32)(unsafe.Add(a, uint32(Ai)+uint32(_consts[106]))) = 0
	oV = *(*int32)(unsafe.Add(a, uint32(dT)))
	if 1073741823 < oV {
		goto h
	}
	oW = oV + -1
	*(*int32)(unsafe.Add(a, uint32(dT))) = oW
	if oW != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, dT)
	a = m.M
	goto h
g:
	d = 1
	e = S
	goto a
bQ:
	if dc != 4321 {
		goto bV
	}
	d7 = 0
	d8 = d7
	dd = d7
	d9 = d7
bW:
	ph = m.G1
	pi = int32(*(*uint16)(unsafe.Add(a, uint32(ph+633696+dd))))
	fC = pi & 4095
	fD = 0
	de = m.Env.PyUnicode_DecodeUTF8(m, bW+d8, fC, fD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = de
	if de == fD {
		df = de
		goto C
	}
	if uint32(d9) < 29 {
		df = de
		goto C
	}
	m.Env.PyUnicode_InternInPlace(m, c+48)
	a = m.M
	pj = *(*int32)(unsafe.Add(a, uint32(c)+48))
	df = pj
C:
	if df != 0 {
		goto bX
	}
	fE = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < fE {
		goto D
	}
	fF = fE + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = fF
	if fF != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
D:
	S = 0
	goto g
bO:
	fz = aT + 2
	pe = m.G1
	fA = pe + 634848 + aT
	fB = int32(*(*int8)(unsafe.Add(a, uint32(fA))))
	d3 = fB & 255
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(fA+1))))
	if fB <= -1 {
		goto bY
	}
	d4 = fz
	da = bX
	d5 = d3
E:
	d6 = da + 3
	if d6 == 0 {
		goto bZ
	}
	base.MemoryCopy(m, bW+bs, bW+(bs-(d5+da))+-3, d6)
bZ:
	db = d6 + bs
	dc = d4
	goto bP
bY:
	if !(base.I32_extend8_s(bX) < 0) {
		d4 = fz
		da = bX & 31
		d5 = bX<<2&384 + d3
		goto E
	}
	pf = m.G1
	pg = int32(*(*uint8)(unsafe.Add(a, uint32(pf+634848+aT+2))))
	d4 = aT + 3
	da = pg
	d5 = bX<<7&16256 + d3
	goto E
F:
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	d = oR
	e = oS
	goto a
bV:
	Ac = m.G1
	Ad = m.G6
	Ae = *(*int32)(unsafe.Add(a, uint32(Ad)))
	m.Env.PyErr_SetString(m, Ae, Ac+64376)
	a = m.M
	fb = 0
	fc = 1
	oP = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < oP {
		d = fc
		e = fb
		goto a
	}
	oQ = oP + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = oQ
	if oQ != 0 {
		d = fc
		e = fb
		goto a
	}
	oR = fc
	oS = fb
	goto F
b0:
	ea = fG
	dg = -172
b1:
	fI = m.G1
	fJ = int32(*(*uint8)(unsafe.Add(a, uint32(fI+634672+dg+172))))
	fK = m.Env.PyBytes_FromStringAndSize(m, bW+ea, fJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fI+936740+dg+1464))) = fK
	if fK != 0 {
		goto b2
	}
	eb = 0
	ec = 1
	fL = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < fL {
		d = ec
		e = eb
		goto a
	}
	fM = fL + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = fM
	if fM == 0 {
		oR = ec
		oS = eb
		goto F
	}
	d = ec
	e = eb
	goto a
bX:
	pk = m.G1
	*(*int32)(unsafe.Add(a, uint32(pk+936740+dd+320))) = df
	fG = d8 + fC
	fH = d9 + 1
	if fH != 243 {
		d8 = fG
		dd = dd + 4
		d9 = fH
		goto bW
	}
	goto b0
b3:
	fO = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < fO {
		goto G
	}
	fP = fO + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = fP
	if fP != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
G:
	ed = 320
b4:
	bt = 0
	pl = m.G1
	pm = *(*int32)(unsafe.Add(a, uint32(pl+936740+ed)))
	pn = m.Env.PyObject_Hash(m, pm)
	a = m.M
	if pn == -1 {
		S = bt
		goto g
	}
	fQ = ed + 4
	if fQ != 1464 {
		ed = fQ
		goto b4
	}
	bu = 1
	po = m.G1
	fR = m.Env.PyLong_FromLong(m, bu)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(po)+uint32(_consts[113]))) = fR
	if fR == 0 {
		d = bu
		e = bt
		goto a
	}
	pp = m.G1
	fS = m.Env.PyLong_FromLong(m, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(pp)+uint32(_consts[114]))) = fS
	if fS == 0 {
		d = bu
		e = bt
		goto a
	}
	pq = m.G1
	fT = m.Env.PyLong_FromLong(m, int32(7))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(pq)+uint32(_consts[115]))) = fT
	if fT == 0 {
		d = bu
		e = bt
		goto a
	}
	pr = m.G1
	fU = m.Env.PyLong_FromLong(m, int32(16))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(pr)+uint32(_consts[116]))) = fU
	if fU == 0 {
		d = bu
		e = bt
		goto a
	}
	ps = m.G1
	fV = m.Env.PyLong_FromLong(m, int32(19))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ps)+uint32(_consts[117]))) = fV
	if fV == 0 {
		d = bu
		e = bt
		goto a
	}
	pt = m.Env.PyErr_Occurred(m)
	a = m.M
	if pt != 0 {
		goto e
	}
	pu = m.G8
	*(*int32)(unsafe.Add(a, uint32(c))) = pu
	fW = 1
	bY = m.Env.PyTuple_Pack(m, fW, c)
	a = m.M
	if bY == 0 {
		goto b5
	}
	fX = m.G1
	fY = Fn11271(m, 0, fX+824976, bY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fX)+uint32(_consts[118]))) = fY
	fZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < fZ {
		f1 = fY
		goto b6
	}
	f0 = fZ + -1
	*(*int32)(unsafe.Add(a, uint32(bY))) = f0
	if f0 != 0 {
		goto b7
	}
	m.Env.X_Py_Dealloc(m, bY)
	a = m.M
b7:
	pv = m.G1
	pw = *(*int32)(unsafe.Add(a, uint32(pv)+uint32(_consts[118])))
	f1 = pw
b6:
	if f1 != 0 {
		goto H
	}
b5:
	px = m.Env.PyErr_Occurred(m)
	a = m.M
	if px == 0 {
		goto H
	}
	d = fW
	e = 1
	goto a
b2:
	fN = dg + 4
	if fN != 0 {
		ea = ea + fJ
		dg = fN
		goto b1
	}
	goto b3
e:
	oO = 1
	d = oO
	e = oO
	goto a
H:
	py = m.Env.PyErr_Occurred(m)
	a = m.M
	if py != 0 {
		goto e
	}
	ee = m.G1
	pz = *(*int32)(unsafe.Add(a, uint32(ee)+uint32(_consts[118])))
	f2 = Fn11271(m, pz, ee+825064, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ee)+uint32(_consts[119]))) = f2
	if f2 != 0 {
		goto b8
	}
	pA = m.Env.PyErr_Occurred(m)
	a = m.M
	if pA != 0 {
		goto e
	}
b8:
	pB = m.G1
	pC = *(*int32)(unsafe.Add(a, uint32(pB)+uint32(_consts[120])))
	if pC == 0 {
		goto b9
	}
	ef = m.G1
	pD = *(*int32)(unsafe.Add(a, uint32(ef)+uint32(_consts[106])))
	pE = *(*int32)(unsafe.Add(a, uint32(ef)+uint32(_consts[121])))
	pF = *(*int32)(unsafe.Add(a, uint32(ef)+uint32(_consts[122])))
	pG = m.Env.PyObject_SetAttr(m, pD, pE, pF)
	a = m.M
	if pG < 0 {
		goto e
	}
b9:
	eg = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if eg == 0 {
		goto e
	}
	pH = m.G1
	pI = m.Env.PyDict_GetItemString(m, eg, pH+43683)
	a = m.M
	if pI != 0 {
		goto ca
	}
	f3 = m.G1
	pJ = *(*int32)(unsafe.Add(a, uint32(f3)+uint32(_consts[106])))
	pK = m.Env.PyDict_SetItemString(m, eg, f3+43683, pJ)
	a = m.M
	if pK < 0 {
		goto e
	}
ca:
	pL = Fn11272(m)
	a = m.M
	if pL < 0 {
		goto e
	}
	pM = Fn11273(m)
	a = m.M
	if pM < 0 {
		goto e
	}
	pN = Fn11274(m)
	a = m.M
	if pN < 0 {
		goto e
	}
	pO = Fn11275(m)
	a = m.M
	if pO < 0 {
		goto e
	}
	pP = Fn11276(m)
	a = m.M
	if pP < 0 {
		goto e
	}
	z = 1
	pQ = Fn11277(m)
	a = m.M
	if pQ < 0 {
		S = z
		goto g
	}
	bZ = 0
	pR = m.G1
	pS = *(*int32)(unsafe.Add(a, uint32(pR)+uint32(_consts[123])))
	bv = Fn11278(m, pS, bZ, bZ, bZ, bZ)
	a = m.M
	if bv == 0 {
		d = 10
		e = z
		goto a
	}
	f4 = m.G1
	pT = *(*int32)(unsafe.Add(a, uint32(f4)+uint32(_consts[107])))
	pU = *(*int32)(unsafe.Add(a, uint32(f4)+uint32(_consts[123])))
	pV = m.Env.PyDict_SetItem(m, pT, pU, bv)
	a = m.M
	if 0 <= pV {
		goto cb
	}
	u = 10
	v = bv
	w = bZ
d:
	os = u
	ot = v
	ou = w
	ov = 0
cc:
	ow = 0
	dx = os
	dy = ot
	dz = ow
	dA = ou
	dB = ow
	dC = ov
q:
	ox = 0
	dD = dx
	dE = dy
	dF = dz
	dG = dA
	dH = dB
	dI = dC
	dJ = ox
	dK = ox
r:
	E = dD
	B = dE
	F = dF
	G = dG
	H = dH
	I = 0
	J = dI
	K = dJ
	L = dK
f:
	oy = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < oy {
		goto I
	}
	oz = oy + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = oz
	if oz != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
I:
	if I == 0 {
		c2 = E
		c3 = F
		c4 = G
		c5 = H
		c6 = J
		bm = K
		bn = L
		goto s
	}
	dL = E
	dM = F
	dN = G
	dO = H
	dP = I
	dQ = J
	dR = K
	dS = L
cd:
	oA = *(*int32)(unsafe.Add(a, uint32(dP)))
	if 1073741823 < oA {
		c2 = dL
		c3 = dM
		c4 = dN
		c5 = dO
		c6 = dQ
		bm = dR
		bn = dS
		goto s
	}
	oB = oA + -1
	*(*int32)(unsafe.Add(a, uint32(dP))) = oB
	if oB != 0 {
		c2 = dL
		c3 = dM
		c4 = dN
		c5 = dO
		c6 = dQ
		bm = dR
		bn = dS
		goto s
	}
	m.Env.X_Py_Dealloc(m, dP)
	a = m.M
	c2 = dL
	c3 = dM
	c4 = dN
	c5 = dO
	c6 = dQ
	bm = dR
	bn = dS
s:
	if bm == 0 {
		goto t
	}
	oC = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < oC {
		goto t
	}
	oD = oC + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = oD
	if oD != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
t:
	if bn == 0 {
		goto u
	}
	oE = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < oE {
		goto u
	}
	oF = oE + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = oF
	if oF != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
u:
	if c5 == 0 {
		bo = c2
		bp = c3
		bq = c4
		br = c6
		goto v
	}
	k = c2
	l = c3
	n = c4
	o = c5
	p = c6
c:
	oG = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < oG {
		bo = k
		bp = l
		bq = n
		br = p
		goto v
	}
	oH = oG + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = oH
	if oH != 0 {
		bo = k
		bp = l
		bq = n
		br = p
		goto v
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	bo = k
	bp = l
	bq = n
	br = p
v:
	if bp == 0 {
		goto w
	}
	oI = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < oI {
		goto w
	}
	oJ = oI + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = oJ
	if oJ != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
w:
	if br == 0 {
		goto x
	}
	oK = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < oK {
		goto x
	}
	oL = oK + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = oL
	if oL != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
x:
	if bq == 0 {
		d = bo
		e = z
		goto a
	}
	oM = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < oM {
		d = bo
		e = z
		goto a
	}
	oN = oM + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = oN
	if oN != 0 {
		d = bo
		e = z
		goto a
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
	d = bo
	e = z
	goto a
cb:
	f5 = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < f5 {
		goto J
	}
	f6 = f5 + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = f6
	if f6 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
J:
	b0 = 0
	pW = m.G1
	pX = *(*int32)(unsafe.Add(a, uint32(pW)+uint32(_consts[124])))
	bw = Fn11278(m, pX, b0, b0, b0, b0)
	a = m.M
	if bw == 0 {
		d = 11
		e = z
		goto a
	}
	f7 = m.G1
	pY = *(*int32)(unsafe.Add(a, uint32(f7)+uint32(_consts[107])))
	pZ = *(*int32)(unsafe.Add(a, uint32(f7)+uint32(_consts[124])))
	p0 = m.Env.PyDict_SetItem(m, pY, pZ, bw)
	a = m.M
	if !(0 <= p0) {
		u = 11
		v = bw
		w = b0
		goto d
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < f8 {
		goto K
	}
	f9 = f8 + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = f9
	if f9 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
K:
	b1 = 0
	p1 = m.G1
	p2 = *(*int32)(unsafe.Add(a, uint32(p1)+uint32(_consts[125])))
	bx = Fn11278(m, p2, b1, b1, b1, b1)
	a = m.M
	if bx == 0 {
		d = 12
		e = z
		goto a
	}
	ga = m.G1
	p3 = *(*int32)(unsafe.Add(a, uint32(ga)+uint32(_consts[107])))
	p4 = *(*int32)(unsafe.Add(a, uint32(ga)+uint32(_consts[125])))
	p5 = m.Env.PyDict_SetItem(m, p3, p4, bx)
	a = m.M
	if !(0 <= p5) {
		u = 12
		v = bx
		w = b1
		goto d
	}
	gb = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < gb {
		goto L
	}
	gc = gb + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = gc
	if gc != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
L:
	b2 = 0
	p6 = m.G1
	p7 = *(*int32)(unsafe.Add(a, uint32(p6)+uint32(_consts[126])))
	by = Fn11278(m, p7, b2, b2, b2, b2)
	a = m.M
	if by == 0 {
		d = 13
		e = z
		goto a
	}
	gd = m.G1
	p8 = *(*int32)(unsafe.Add(a, uint32(gd)+uint32(_consts[107])))
	p9 = *(*int32)(unsafe.Add(a, uint32(gd)+uint32(_consts[126])))
	qa = m.Env.PyDict_SetItem(m, p8, p9, by)
	a = m.M
	if !(0 <= qa) {
		u = 13
		v = by
		w = b2
		goto d
	}
	ge = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < ge {
		goto M
	}
	gf = ge + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = gf
	if gf != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
M:
	b3 = 0
	qb = m.G1
	qc = *(*int32)(unsafe.Add(a, uint32(qb)+uint32(_consts[127])))
	bz = Fn11278(m, qc, b3, b3, b3, b3)
	a = m.M
	if bz == 0 {
		d = 14
		e = z
		goto a
	}
	gg = m.G1
	qd = *(*int32)(unsafe.Add(a, uint32(gg)+uint32(_consts[107])))
	qe = *(*int32)(unsafe.Add(a, uint32(gg)+uint32(_consts[127])))
	qf = m.Env.PyDict_SetItem(m, qd, qe, bz)
	a = m.M
	if !(0 <= qf) {
		u = 14
		v = bz
		w = b3
		goto d
	}
	gh = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < gh {
		goto N
	}
	gi = gh + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = gi
	if gi != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
N:
	b4 = 0
	qg = m.G1
	qh = *(*int32)(unsafe.Add(a, uint32(qg)+uint32(_consts[128])))
	bA = Fn11278(m, qh, b4, b4, b4, b4)
	a = m.M
	if bA == 0 {
		d = 15
		e = z
		goto a
	}
	gj = m.G1
	qi = *(*int32)(unsafe.Add(a, uint32(gj)+uint32(_consts[107])))
	qj = *(*int32)(unsafe.Add(a, uint32(gj)+uint32(_consts[128])))
	qk = m.Env.PyDict_SetItem(m, qi, qj, bA)
	a = m.M
	if !(0 <= qk) {
		u = 15
		v = bA
		w = b4
		goto d
	}
	gk = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < gk {
		goto O
	}
	gl = gk + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = gl
	if gl != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
O:
	b5 = 0
	ql = m.G1
	qm = *(*int32)(unsafe.Add(a, uint32(ql)+uint32(_consts[129])))
	bB = Fn11278(m, qm, b5, b5, b5, b5)
	a = m.M
	if bB == 0 {
		d = 16
		e = z
		goto a
	}
	gm = m.G1
	qn = *(*int32)(unsafe.Add(a, uint32(gm)+uint32(_consts[107])))
	qo = *(*int32)(unsafe.Add(a, uint32(gm)+uint32(_consts[129])))
	qp = m.Env.PyDict_SetItem(m, qn, qo, bB)
	a = m.M
	if !(0 <= qp) {
		u = 16
		v = bB
		w = b5
		goto d
	}
	gn = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < gn {
		goto P
	}
	gp = gn + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = gp
	if gp != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
P:
	b6 = 0
	qq = m.G1
	qr = *(*int32)(unsafe.Add(a, uint32(qq)+uint32(_consts[130])))
	bC = Fn11278(m, qr, b6, b6, b6, b6)
	a = m.M
	if bC == 0 {
		d = 17
		e = z
		goto a
	}
	gq = m.G1
	qs = *(*int32)(unsafe.Add(a, uint32(gq)+uint32(_consts[107])))
	qt = *(*int32)(unsafe.Add(a, uint32(gq)+uint32(_consts[130])))
	qu = m.Env.PyDict_SetItem(m, qs, qt, bC)
	a = m.M
	if !(0 <= qu) {
		u = 17
		v = bC
		w = b6
		goto d
	}
	gr = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < gr {
		goto Q
	}
	gs = gr + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = gs
	if gs != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
Q:
	bD = 0
	qv = m.G1
	qw = *(*int32)(unsafe.Add(a, uint32(qv)+uint32(_consts[131])))
	bE = Fn11278(m, qw, bD, bD, bD, bD)
	a = m.M
	if bE == 0 {
		d = 18
		e = z
		goto a
	}
	gt = m.G1
	qx = *(*int32)(unsafe.Add(a, uint32(gt)+uint32(_consts[107])))
	qy = *(*int32)(unsafe.Add(a, uint32(gt)+uint32(_consts[131])))
	qz = m.Env.PyDict_SetItem(m, qx, qy, bE)
	a = m.M
	if !(0 <= qz) {
		u = 18
		v = bE
		w = bD
		goto d
	}
	gu = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < gu {
		goto R
	}
	gv = gu + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = gv
	if gv != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
R:
	dh = m.G1
	qA = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = qA
	qB = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[133])))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = qB
	qC = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[134])))
	qD = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[135])))
	O = Fn11278(m, qC, c+48, 2, qD, 1)
	a = m.M
	if O == 0 {
		d = 20
		e = 1
		goto a
	}
	gw = m.G1
	gx = *(*int32)(unsafe.Add(a, uint32(gw)+uint32(_consts[133])))
	di = 20
	gy = *(*int32)(unsafe.Add(a, uint32(gw)+uint32(_consts[132])))
	bF = Fn11279(m, O, gy)
	a = m.M
	if bF == 0 {
		u = di
		v = O
		w = bD
		goto d
	}
	gz = 0
	qE = m.G1
	qF = *(*int32)(unsafe.Add(a, uint32(qE)+uint32(_consts[107])))
	qG = m.Env.PyDict_SetItem(m, qF, gy, bF)
	a = m.M
	if qG < gz {
		bS = di
		bT = O
		bU = gz
		bV = bF
		goto m
	}
	gA = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < gA {
		goto S
	}
	gB = gA + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = gB
	if gB != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
S:
	bG = Fn11279(m, O, gx)
	a = m.M
	if bG == 0 {
		oj = di
		ok = O
		goto T
	}
	gC = 0
	qH = m.G1
	qI = *(*int32)(unsafe.Add(a, uint32(qH)+uint32(_consts[107])))
	qJ = m.Env.PyDict_SetItem(m, qI, gx, bG)
	a = m.M
	if qJ < gC {
		of = di
		og = O
		oh = bG
		oi = gC
		goto U
	}
	gD = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < gD {
		goto V
	}
	gE = gD + -1
	*(*int32)(unsafe.Add(a, uint32(bG))) = gE
	if gE != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
V:
	gF = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < gF {
		goto W
	}
	gG = gF + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = gG
	if gG != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
W:
	eh = m.G1
	qK = *(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = qK
	qL = *(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[137])))
	gH = 1
	qM = *(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[138])))
	aU = Fn11278(m, qL, c+48, gH, qM, gH)
	a = m.M
	if aU != 0 {
		goto ce
	}
	d = 21
	e = 1
	goto a
i:
	or = 0
	E = aM
	B = aN
	F = aO
	G = aP
	H = aQ
	I = aR
	J = aS
	K = or
	L = or
	goto f
X:
	oq = 0
	aM = ol
	aN = om
	aO = oq
	aP = on
	aQ = oq
	aR = oo
	aS = op
	goto i
m:
	ol = bS
	om = bT
	on = bU
	oo = bV
	op = 0
	goto X
T:
	u = oj
	v = ok
	w = 0
	goto d
U:
	ol = of
	om = og
	on = 0
	oo = oh
	op = oi
	goto X
ce:
	gI = 21
	qN = m.G1
	gJ = *(*int32)(unsafe.Add(a, uint32(qN)+uint32(_consts[136])))
	bH = Fn11279(m, aU, gJ)
	a = m.M
	if bH == 0 {
		oj = gI
		ok = aU
		goto T
	}
	gK = 0
	qO = m.G1
	qP = *(*int32)(unsafe.Add(a, uint32(qO)+uint32(_consts[107])))
	qQ = m.Env.PyDict_SetItem(m, qP, gJ, bH)
	a = m.M
	if qQ < gK {
		of = gI
		og = aU
		oh = bH
		oi = gK
		goto U
	}
	gL = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < gL {
		goto Y
	}
	gM = gL + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = gM
	if gM != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
Y:
	gN = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < gN {
		goto Z
	}
	gO = gN + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = gO
	if gO != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
Z:
	qR = m.G1
	qS = *(*int32)(unsafe.Add(a, uint32(qR)+uint32(_consts[139])))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = qS
	bI = Fn11280(m, c+48, 1)
	a = m.M
	if bI == 0 {
		d = 23
		e = 1
		goto a
	}
	gP = 0
	gQ = m.G1
	qT = *(*int32)(unsafe.Add(a, uint32(gQ)+uint32(_consts[107])))
	qU = *(*int32)(unsafe.Add(a, uint32(gQ)+uint32(_consts[140])))
	qV = m.Env.PyDict_SetItem(m, qT, qU, bI)
	a = m.M
	if !(gP <= qV) {
		u = 23
		v = bI
		w = gP
		goto d
	}
	gR = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < gR {
		goto aa
	}
	gS = gR + -1
	*(*int32)(unsafe.Add(a, uint32(bI))) = gS
	if gS != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, bI)
	a = m.M
aa:
	gT = 0
	b7 = m.G1
	qW = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[141])))
	qX = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[142])))
	qY = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[107])))
	qZ = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[143])))
	aV = Fn11281(m, b7+824256, gT, qW, qX, qY, qZ)
	a = m.M
	if aV == 0 {
		d = 26
		e = 1
		goto a
	}
	q0 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aV)
	a = m.M
	gU = m.G1
	q1 = *(*int32)(unsafe.Add(a, uint32(gU)+uint32(_consts[107])))
	q2 = *(*int32)(unsafe.Add(a, uint32(gU)+uint32(_consts[141])))
	q3 = m.Env.PyDict_SetItem(m, q1, q2, aV)
	a = m.M
	if !(0 <= q3) {
		u = 26
		v = aV
		w = gT
		goto d
	}
	gV = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < gV {
		goto ab
	}
	gW = gV + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = gW
	if gW != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
ab:
	gX = 0
	b8 = m.G1
	q4 = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[144])))
	q5 = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[142])))
	q6 = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[107])))
	q7 = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[145])))
	aW = Fn11281(m, b8+824272, gX, q4, q5, q6, q7)
	a = m.M
	if aW == 0 {
		d = 45
		e = 1
		goto a
	}
	q8 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aW)
	a = m.M
	gY = m.G1
	q9 = *(*int32)(unsafe.Add(a, uint32(gY)+uint32(_consts[107])))
	ra = *(*int32)(unsafe.Add(a, uint32(gY)+uint32(_consts[144])))
	rb = m.Env.PyDict_SetItem(m, q9, ra, aW)
	a = m.M
	if !(0 <= rb) {
		u = 45
		v = aW
		w = gX
		goto d
	}
	gZ = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < gZ {
		goto ac
	}
	g0 = gZ + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = g0
	if g0 != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
ac:
	rc = m.G1
	g1 = *(*int32)(unsafe.Add(a, uint32(rc)+uint32(_consts[146])))
	rd = m.G11
	re = *(*int32)(unsafe.Add(a, uint32(rd)+4))
	g2 = *(*int32)(unsafe.Add(a, uint32(re)+72))
	if g2 == 0 {
		goto cf
	}
	rf = m.G11
	rg = m.T0[g2].(func(*base.Module, int32, int32) int32)(m, rf, g1)
	a = m.M
	aX = rg
cg:
	if aX != 0 {
		goto ch
	}
	d = 72
	e = 1
	goto a
cf:
	rh = m.G11
	ri = m.Env.PyObject_GetAttr(m, rh, g1)
	a = m.M
	aX = ri
	goto cg
ch:
	g3 = 0
	g4 = m.G1
	rj = *(*int32)(unsafe.Add(a, uint32(g4)+uint32(_consts[107])))
	rk = *(*int32)(unsafe.Add(a, uint32(g4)+uint32(_consts[147])))
	rl = m.Env.PyDict_SetItem(m, rj, rk, aX)
	a = m.M
	if !(g3 <= rl) {
		u = 72
		v = aX
		w = g3
		goto d
	}
	g5 = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < g5 {
		goto ad
	}
	g6 = g5 + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = g6
	if g6 != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
ad:
	g7 = 0
	b9 = m.G1
	rm = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[148])))
	rn = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[142])))
	ro = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[107])))
	rp = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[149])))
	aY = Fn11281(m, b9+824288, g7, rm, rn, ro, rp)
	a = m.M
	if aY == 0 {
		d = 76
		e = 1
		goto a
	}
	rq = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aY)
	a = m.M
	g8 = m.G1
	rr = *(*int32)(unsafe.Add(a, uint32(g8)+uint32(_consts[107])))
	rs = *(*int32)(unsafe.Add(a, uint32(g8)+uint32(_consts[148])))
	rt = m.Env.PyDict_SetItem(m, rr, rs, aY)
	a = m.M
	if !(0 <= rt) {
		u = 76
		v = aY
		w = g7
		goto d
	}
	g9 = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < g9 {
		goto ae
	}
	ha = g9 + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = ha
	if ha != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
ae:
	ei = 0
	dj = m.G1
	ru = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[110])))
	hb = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[150])))
	rv = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[142])))
	rw = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[151])))
	r = Fn11282(m, ei, ru, hb, hb, rv, rw)
	a = m.M
	if r == 0 {
		d = 84
		e = 1
		goto a
	}
	A = m.Env.PyList_New(m, int32(0))
	a = m.M
	if A == 0 {
		u = 84
		v = r
		w = ei
		goto d
	}
	dk = 89
	rx = m.G1
	ry = *(*int32)(unsafe.Add(a, uint32(rx)+uint32(_consts[133])))
	bJ = Fn11283(m, ry)
	a = m.M
	if bJ == 0 {
		bS = dk
		bT = r
		bU = ei
		bV = A
		goto m
	}
	hc = 0
	ca = m.G1
	rz = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[152])))
	rA = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[142])))
	rB = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[107])))
	rC = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[153])))
	aZ = Fn11281(m, ca+824304, hc, rz, rA, rB, rC)
	a = m.M
	if aZ != 0 {
		goto ci
	}
	ct = dk
	cu = r
	cv = hc
	cw = bJ
	cx = A
	cy = 0
n:
	aM = ct
	aN = cu
	aO = 0
	aP = cv
	aQ = cw
	aR = cx
	aS = cy
	goto i
y:
	dw = 0
	E = e8
	B = r
	F = dw
	G = dw
	H = dw
	I = A
	J = e9
	K = fa
	L = dw
	goto f
o:
	E = ds
	B = D
	F = dt
	G = du
	H = j
	I = P
	J = dv
	K = U
	L = 0
	goto f
af:
	ds = oc
	dt = 0
	du = od
	dv = oe
	goto o
k:
	oc = bk
	od = 0
	oe = bl
	goto af
j:
	ds = aJ
	dt = aK
	du = 0
	dv = aL
	goto o
ag:
	oc = oa
	od = ob
	oe = 0
	goto af
ah:
	n9 = 0
	E = ck
	B = D
	F = n9
	G = n9
	H = j
	I = P
	J = Q
	K = U
	L = iQ
	goto f
p:
	n8 = 0
	E = dp
	B = s
	F = dq
	G = n8
	H = q
	I = t
	J = i
	K = dr
	L = n8
	goto f
ai:
	n7 = 0
	E = n4
	B = s
	F = n5
	G = n7
	H = q
	I = t
	J = i
	K = n7
	L = n6
	goto f
cj:
	uM = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, al)
	a = m.M
	Fn11286(m, t, al)
	a = m.M
	kh = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < kh {
		goto aj
	}
	ki = kh + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ki
	if ki != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
aj:
	kj = 0
	kk = m.G1
	uN = *(*int32)(unsafe.Add(a, uint32(kk)+uint32(_consts[107])))
	uO = *(*int32)(unsafe.Add(a, uint32(kk)+uint32(_consts[154])))
	uP = m.Env.PyDict_SetItem(m, uN, uO, al)
	a = m.M
	if kj <= uP {
		goto ck
	}
	kl = 0
	dD = co
	dE = s
	dF = kj
	dG = kl
	dH = q
	dI = i
	dJ = al
	dK = kl
	goto r
ci:
	rD = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aZ)
	a = m.M
	rE = m.Env.PyList_Append(m, A, aZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = aZ
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 0
	a0 = Fn11284(m, bJ, c+52, -2147483647)
	a = m.M
	hd = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < hd {
		goto ak
	}
	he = hd + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = he
	if he != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
ak:
	hf = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < hf {
		goto al
	}
	hg = hf + -1
	*(*int32)(unsafe.Add(a, uint32(bJ))) = hg
	if hg != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, bJ)
	a = m.M
al:
	if a0 == 0 {
		bS = dk
		bT = r
		bU = 0
		bV = A
		goto m
	}
	rF = *(*int32)(unsafe.Add(a, uint32(r)+4))
	rG = m.G11
	rH = m.G1
	hh = *(*int32)(unsafe.Add(a, uint32(rH)+uint32(_consts[155])))
	if rF != rG {
		goto cl
	}
	rI = m.Env.PyDict_SetItem(m, r, hh, a0)
	a = m.M
	hi = rI
cm:
	hj = 0
	if hi < hj {
		e8 = dk
		e9 = hj
		fa = a0
		goto y
	}
	hk = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < hk {
		goto am
	}
	hl = hk + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = hl
	if hl != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
am:
	ej = 0
	hm = 93
	cb = m.G1
	rK = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[156])))
	rL = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[142])))
	rM = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[107])))
	rN = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[157])))
	Z = Fn11281(m, cb+824320, ej, rK, rL, rM, rN)
	a = m.M
	if Z == ej {
		bS = hm
		bT = r
		bU = ej
		bV = A
		goto m
	}
	rO = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, Z)
	a = m.M
	rP = *(*int32)(unsafe.Add(a, uint32(r)+4))
	rQ = m.G11
	rR = m.G1
	hn = *(*int32)(unsafe.Add(a, uint32(rR)+uint32(_consts[158])))
	if rP != rQ {
		goto cn
	}
	rS = m.Env.PyDict_SetItem(m, r, hn, Z)
	a = m.M
	ho = rS
co:
	hp = 0
	if ho < hp {
		e8 = hm
		e9 = hp
		fa = Z
		goto y
	}
	hq = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < hq {
		goto an
	}
	hr = hq + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = hr
	if hr != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
an:
	ek = 0
	hs = 96
	cc = m.G1
	rU = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[159])))
	rV = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[142])))
	rW = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[107])))
	rX = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[160])))
	T = Fn11281(m, cc+824336, ek, rU, rV, rW, rX)
	a = m.M
	if T == ek {
		bS = hs
		bT = r
		bU = ek
		bV = A
		goto m
	}
	rY = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, T)
	a = m.M
	rZ = m.Env.PyList_Append(m, A, T)
	a = m.M
	r0 = *(*int32)(unsafe.Add(a, uint32(r)+4))
	r1 = m.G11
	r2 = m.G1
	ht = *(*int32)(unsafe.Add(a, uint32(r2)+uint32(_consts[161])))
	if r0 != r1 {
		goto cp
	}
	r3 = m.Env.PyDict_SetItem(m, r, ht, T)
	a = m.M
	hu = r3
cq:
	hv = 0
	if hu < hv {
		e8 = hs
		e9 = hv
		fa = T
		goto y
	}
	hw = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < hw {
		goto ao
	}
	hx = hw + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = hx
	if hx != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
ao:
	hy = m.G1
	r5 = *(*int32)(unsafe.Add(a, uint32(hy)+uint32(_consts[110])))
	r6 = *(*int32)(unsafe.Add(a, uint32(hy)+uint32(_consts[150])))
	r7 = m.G8
	aa = Fn11285(m, r7, r6, r5, r)
	a = m.M
	if aa != 0 {
		goto cr
	}
	bS = 84
	bT = r
	bU = 0
	bV = A
	goto m
cl:
	rJ = m.Env.PyObject_SetItem(m, r, hh, a0)
	a = m.M
	hi = rJ
	goto cm
cn:
	rT = m.Env.PyObject_SetItem(m, r, hn, Z)
	a = m.M
	ho = rT
	goto co
cp:
	r4 = m.Env.PyObject_SetItem(m, r, ht, T)
	a = m.M
	hu = r4
	goto cq
cr:
	r8 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aa)
	a = m.M
	Fn11286(m, A, aa)
	a = m.M
	hz = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < hz {
		goto ap
	}
	hA = hz + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = hA
	if hA != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
ap:
	hB = 0
	hC = m.G1
	r9 = *(*int32)(unsafe.Add(a, uint32(hC)+uint32(_consts[107])))
	sa = *(*int32)(unsafe.Add(a, uint32(hC)+uint32(_consts[150])))
	sb = m.Env.PyDict_SetItem(m, r9, sa, aa)
	a = m.M
	if hB <= sb {
		goto cs
	}
	hJ = 84
	hK = r
	hL = 0
	hM = hB
	hN = aa
ct:
	em = 0
	dD = hJ
	dE = hK
	dF = em
	dG = hL
	dH = em
	dI = hM
	dJ = hN
	dK = em
	goto r
cu:
	hO = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < hO {
		goto aq
	}
	hP = hO + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = hP
	if hP != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
aq:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = a1
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = ab
	y = m.Env.PyTuple_FromArray(m, c+48, int32(2))
	a = m.M
	if y != 0 {
		goto cv
	}
	cd = 0
	E = el
	B = ab
	F = cd
	G = dl
	H = cd
	I = a1
	J = cd
	K = cd
	L = cd
	goto f
cs:
	hD = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < hD {
		goto ar
	}
	hE = hD + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = hE
	if hE != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
ar:
	hF = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < hF {
		goto as
	}
	hG = hF + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = hG
	if hG != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
as:
	sc = m.G1
	sd = *(*int32)(unsafe.Add(a, uint32(sc)+uint32(_consts[150])))
	ab = Fn11283(m, sd)
	a = m.M
	if ab == 0 {
		d = 101
		e = 1
		goto a
	}
	dl = 0
	el = 101
	se = m.G1
	sf = *(*int32)(unsafe.Add(a, uint32(se)+uint32(_consts[131])))
	ac = Fn11283(m, sf)
	a = m.M
	if ac == dl {
		u = el
		v = ab
		w = dl
		goto d
	}
	sg = m.G1
	hH = *(*int32)(unsafe.Add(a, uint32(sg)+uint32(_consts[162])))
	sh = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	hI = *(*int32)(unsafe.Add(a, uint32(sh)+72))
	if hI == 0 {
		goto cw
	}
	si = m.T0[hI].(func(*base.Module, int32, int32) int32)(m, ac, hH)
	a = m.M
	a1 = si
cx:
	if a1 != 0 {
		goto cu
	}
	hJ = el
	hK = ab
	hL = dl
	hM = 0
	hN = ac
	goto ct
cw:
	sj = m.Env.PyObject_GetAttr(m, ac, hH)
	a = m.M
	a1 = sj
	goto cx
cv:
	hQ = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < hQ {
		goto at
	}
	hR = hQ + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = hR
	if hR != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
at:
	hS = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < hS {
		goto au
	}
	hT = hS + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = hT
	if hT != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
au:
	hU = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < hU {
		goto cy
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = hU + 1
cy:
	D = Fn11287(m, y)
	a = m.M
	if D != 0 {
		goto cz
	}
	hV = 0
	jp = 101
	jq = hV
	jr = y
	js = y
	jt = hV
cA:
	ex = 0
	dL = jp
	dM = ex
	dN = ex
	dO = jq
	dP = jr
	dQ = ex
	dR = js
	dS = jt
	goto cd
cB:
	co = 176
	ey = m.G1
	ju = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[154])))
	tO = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[142])))
	tP = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[163])))
	i = Fn11282(m, s, q, ju, ju, tO, tP)
	a = m.M
	if i != 0 {
		goto cC
	}
	jv = 0
	ct = co
	cu = s
	cv = jv
	cw = q
	cx = x
	cy = jv
	goto n
cz:
	hW = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < hW {
		goto av
	}
	hX = hW + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = hX
	if hX != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
av:
	hY = 0
	P = Fn11288(m, D)
	a = m.M
	if P == 0 {
		dm = 0
		dD = 101
		dE = D
		dF = dm
		dG = hY
		dH = dm
		dI = dm
		dJ = y
		dK = dm
		goto r
	}
	en = m.G1
	hZ = *(*int32)(unsafe.Add(a, uint32(en)+uint32(_consts[164])))
	sk = *(*int32)(unsafe.Add(a, uint32(en)+uint32(_consts[142])))
	sl = *(*int32)(unsafe.Add(a, uint32(en)+uint32(_consts[165])))
	j = Fn11282(m, P, D, hZ, hZ, sk, sl)
	a = m.M
	if j != 0 {
		goto cD
	}
	eo = 0
	h2 = 101
	h3 = eo
	h4 = hY
	h5 = eo
	h6 = eo
cE:
	E = h2
	B = D
	F = h3
	G = h4
	H = h5
	I = P
	J = h6
	K = y
	L = 0
	goto f
aw:
	h7 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < h7 {
		goto ax
	}
	h8 = h7 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = h8
	if h8 != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
ax:
	ep = 0
	U = m.Env.PyList_New(m, ep)
	a = m.M
	if U != 0 {
		goto cF
	}
	h9 = 0
	i4 = 101
	i5 = h9
	i6 = h9
	i7 = ep
cG:
	i8 = 0
	E = i4
	B = D
	F = i5
	G = i6
	H = j
	I = P
	J = i7
	K = i8
	L = i8
	goto f
cD:
	if D == y {
		goto aw
	}
	h0 = 0
	sm = m.G1
	sn = m.Env.PyDict_SetItemString(m, j, sm+80962, y)
	a = m.M
	if h0 <= sn {
		goto aw
	}
	h1 = 0
	h2 = 101
	h3 = h1
	h4 = h1
	h5 = j
	h6 = h0
	goto cE
cH:
	i9 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < i9 {
		goto ay
	}
	ja = i9 + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = ja
	if ja != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
ay:
	jb = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < jb {
		goto az
	}
	jc = jb + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = jc
	if jc != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
az:
	jd = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < jd {
		goto aA
	}
	je = jd + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = je
	if je != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
aA:
	jf = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < jf {
		goto aB
	}
	jg = jf + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = jg
	if jg != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
aB:
	tM = m.G1
	tN = *(*int32)(unsafe.Add(a, uint32(tM)+uint32(_consts[164])))
	bL = Fn11283(m, tN)
	a = m.M
	if bL != 0 {
		goto cI
	}
	d = 176
	e = 1
	goto a
cF:
	eq = 112
	ce = m.G1
	so = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[166])))
	sp = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[142])))
	sq = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[107])))
	sr = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[167])))
	bK = Fn11281(m, ce+824352, 1, so, sp, sq, sr)
	a = m.M
	if bK == 0 {
		bk = eq
		bl = ep
		goto k
	}
	ss = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = bK
	ia = 0
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = ia
	st = m.G1
	su = *(*int32)(unsafe.Add(a, uint32(st)+uint32(_consts[168])))
	a2 = Fn11284(m, su, c+52, -2147483647)
	a = m.M
	ib = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < ib {
		goto aC
	}
	ic = ib + -1
	*(*int32)(unsafe.Add(a, uint32(bK))) = ic
	if ic != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, bK)
	a = m.M
aC:
	if a2 == 0 {
		bk = eq
		bl = ia
		goto k
	}
	sv = *(*int32)(unsafe.Add(a, uint32(j)+4))
	sw = m.G11
	sx = m.G1
	id = *(*int32)(unsafe.Add(a, uint32(sx)+uint32(_consts[169])))
	if sv != sw {
		goto cJ
	}
	sy = m.Env.PyDict_SetItem(m, j, id, a2)
	a = m.M
	ie = sy
cK:
	ig = 0
	if ie < ig {
		aJ = eq
		aK = a2
		aL = ig
		goto j
	}
	ih = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < ih {
		goto aD
	}
	ii = ih + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = ii
	if ii != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
aD:
	er = 0
	ij = 118
	cf = m.G1
	sA = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[170])))
	sB = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[142])))
	sC = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[107])))
	sD = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[171])))
	V = Fn11281(m, cf+824368, er, sA, sB, sC, sD)
	a = m.M
	if V == er {
		bk = ij
		bl = er
		goto k
	}
	sE = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, V)
	a = m.M
	sF = m.Env.PyList_Append(m, U, V)
	a = m.M
	sG = *(*int32)(unsafe.Add(a, uint32(j)+4))
	sH = m.G11
	sI = m.G1
	ik = *(*int32)(unsafe.Add(a, uint32(sI)+uint32(_consts[172])))
	if sG != sH {
		goto cL
	}
	sJ = m.Env.PyDict_SetItem(m, j, ik, V)
	a = m.M
	il = sJ
cM:
	im = 0
	if il < im {
		aJ = ij
		aK = V
		aL = im
		goto j
	}
	in = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < in {
		goto aE
	}
	io = in + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = io
	if io != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
aE:
	es = 0
	ip = 122
	cg = m.G1
	sL = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[173])))
	sM = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[142])))
	sN = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[107])))
	sO = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[174])))
	ad = Fn11281(m, cg+824384, es, sL, sM, sN, sO)
	a = m.M
	if ad == es {
		bk = ip
		bl = es
		goto k
	}
	sP = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ad)
	a = m.M
	sQ = *(*int32)(unsafe.Add(a, uint32(j)+4))
	sR = m.G11
	sS = m.G1
	iq = *(*int32)(unsafe.Add(a, uint32(sS)+uint32(_consts[175])))
	if sQ != sR {
		goto cN
	}
	sT = m.Env.PyDict_SetItem(m, j, iq, ad)
	a = m.M
	ir = sT
cO:
	is = 0
	if ir < is {
		aJ = ip
		aK = ad
		aL = is
		goto j
	}
	it = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < it {
		goto aF
	}
	iu = it + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = iu
	if iu != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
aF:
	et = 0
	iv = 125
	ch = m.G1
	sV = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[176])))
	sW = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[142])))
	sX = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[107])))
	sY = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[177])))
	ae = Fn11281(m, ch+824400, et, sV, sW, sX, sY)
	a = m.M
	if ae == et {
		bk = iv
		bl = et
		goto k
	}
	sZ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ae)
	a = m.M
	s0 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	s1 = m.G11
	s2 = m.G1
	iw = *(*int32)(unsafe.Add(a, uint32(s2)+uint32(_consts[178])))
	if s0 != s1 {
		goto cP
	}
	s3 = m.Env.PyDict_SetItem(m, j, iw, ae)
	a = m.M
	ix = s3
cQ:
	iy = 0
	if ix < iy {
		aJ = iv
		aK = ae
		aL = iy
		goto j
	}
	iz = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < iz {
		goto aG
	}
	iA = iz + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = iA
	if iA != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
aG:
	eu = 0
	iB = 135
	ci = m.G1
	s5 = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[179])))
	s6 = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[142])))
	s7 = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[107])))
	s8 = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[180])))
	W = Fn11281(m, ci+824416, eu, s5, s6, s7, s8)
	a = m.M
	if W == eu {
		bk = iB
		bl = eu
		goto k
	}
	s9 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, W)
	a = m.M
	ta = m.Env.PyList_Append(m, U, W)
	a = m.M
	tb = *(*int32)(unsafe.Add(a, uint32(j)+4))
	tc = m.G11
	td = m.G1
	iC = *(*int32)(unsafe.Add(a, uint32(td)+uint32(_consts[181])))
	if tb != tc {
		goto cR
	}
	te = m.Env.PyDict_SetItem(m, j, iC, W)
	a = m.M
	iD = te
cS:
	iE = 0
	if iD < iE {
		aJ = iB
		aK = W
		aL = iE
		goto j
	}
	iF = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < iF {
		goto aH
	}
	iG = iF + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = iG
	if iG != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
aH:
	ev = 0
	ew = 146
	cj = m.G1
	tg = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[182])))
	th = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[142])))
	ti = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[107])))
	tj = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[183])))
	a3 = Fn11281(m, cj+824432, 2, tg, th, ti, tj)
	a = m.M
	if a3 == ev {
		bk = ew
		bl = ev
		goto k
	}
	tk = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a3)
	a = m.M
	a4 = Fn11289(m, a3)
	a = m.M
	if a4 == 0 {
		aJ = ew
		aK = a3
		aL = ev
		goto j
	}
	iH = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < iH {
		goto aI
	}
	iI = iH + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = iI
	if iI != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
aI:
	tl = *(*int32)(unsafe.Add(a, uint32(j)+4))
	tm = m.G11
	tn = m.G1
	iJ = *(*int32)(unsafe.Add(a, uint32(tn)+uint32(_consts[184])))
	if tl != tm {
		goto cT
	}
	to = m.Env.PyDict_SetItem(m, j, iJ, a4)
	a = m.M
	iK = to
cU:
	iL = 0
	if iL <= iK {
		goto cV
	}
	ds = ew
	dt = iL
	du = 0
	dv = a4
	goto o
cJ:
	sz = m.Env.PyObject_SetItem(m, j, id, a2)
	a = m.M
	ie = sz
	goto cK
cL:
	sK = m.Env.PyObject_SetItem(m, j, ik, V)
	a = m.M
	il = sK
	goto cM
cN:
	sU = m.Env.PyObject_SetItem(m, j, iq, ad)
	a = m.M
	ir = sU
	goto cO
cP:
	s4 = m.Env.PyObject_SetItem(m, j, iw, ae)
	a = m.M
	ix = s4
	goto cQ
cR:
	tf = m.Env.PyObject_SetItem(m, j, iC, W)
	a = m.M
	iD = tf
	goto cS
cT:
	tp = m.Env.PyObject_SetItem(m, j, iJ, a4)
	a = m.M
	iK = tp
	goto cU
cV:
	iM = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < iM {
		goto aJ
	}
	iN = iM + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = iN
	if iN != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
aJ:
	ck = 165
	Q = m.Env.PyDict_New(m)
	a = m.M
	if Q == 0 {
		oa = ck
		ob = 0
		goto ag
	}
	iO = 0
	iP = m.G1
	tq = *(*int32)(unsafe.Add(a, uint32(iP)+uint32(_consts[185])))
	tr = *(*int32)(unsafe.Add(a, uint32(iP)+uint32(_consts[186])))
	ts = m.Env.PyDict_SetItem(m, Q, tq, tr)
	a = m.M
	if ts < iO {
		aJ = ck
		aK = iO
		aL = Q
		goto j
	}
	iQ = 0
	iR = m.G1
	tt = *(*int32)(unsafe.Add(a, uint32(iR)+uint32(_consts[187])))
	tu = *(*int32)(unsafe.Add(a, uint32(iR)+uint32(_consts[186])))
	tv = m.Env.PyDict_SetItem(m, Q, tt, tu)
	a = m.M
	if tv < iQ {
		goto ah
	}
	cl = m.G1
	tw = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[188])))
	tx = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[142])))
	ty = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[107])))
	tz = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[189])))
	af = Fn11281(m, cl+824448, 2, tw, tx, ty, tz)
	a = m.M
	if af == 0 {
		goto ah
	}
	tA = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, af)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(af)+76)) = Q
	cm = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < cm {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = cm + 1
	if cm == 1073741823 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = cm
	if cm != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
z:
	a5 = Fn11289(m, af)
	a = m.M
	if a5 == 0 {
		iS = 0
		ds = ck
		dt = af
		du = iS
		dv = iS
		goto o
	}
	iT = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < iT {
		goto aK
	}
	iU = iT + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = iU
	if iU != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
aK:
	tB = *(*int32)(unsafe.Add(a, uint32(j)+4))
	tC = m.G11
	tD = m.G1
	iV = *(*int32)(unsafe.Add(a, uint32(tD)+uint32(_consts[190])))
	if tB != tC {
		goto cW
	}
	tE = m.Env.PyDict_SetItem(m, j, iV, a5)
	a = m.M
	iW = tE
cX:
	iX = 0
	if iW < iX {
		aJ = ck
		aK = iX
		aL = a5
		goto j
	}
	iY = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < iY {
		goto aL
	}
	iZ = iY + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = iZ
	if iZ != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
aL:
	tG = m.G1
	tH = *(*int32)(unsafe.Add(a, uint32(tG)+uint32(_consts[164])))
	ag = Fn11285(m, P, tH, D, j)
	a = m.M
	if ag != 0 {
		goto cY
	}
	oa = 101
	ob = 0
	goto ag
cW:
	tF = m.Env.PyObject_SetItem(m, j, iV, a5)
	a = m.M
	iW = tF
	goto cX
cY:
	tI = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ag)
	a = m.M
	Fn11286(m, U, ag)
	a = m.M
	i0 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < i0 {
		goto aM
	}
	i1 = i0 + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = i1
	if i1 != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
aM:
	i2 = 0
	i3 = m.G1
	tJ = *(*int32)(unsafe.Add(a, uint32(i3)+uint32(_consts[107])))
	tK = *(*int32)(unsafe.Add(a, uint32(i3)+uint32(_consts[164])))
	tL = m.Env.PyDict_SetItem(m, tJ, tK, ag)
	a = m.M
	if i2 <= tL {
		goto cH
	}
	i4 = 101
	i5 = i2
	i6 = 0
	i7 = ag
	goto cG
cI:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = bL
	jh = 0
	ji = 176
	x = m.Env.PyTuple_FromArray(m, c+48, int32(1))
	a = m.M
	if x == 0 {
		os = ji
		ot = bL
		ou = 0
		ov = jh
		goto cc
	}
	jj = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < jj {
		goto aN
	}
	jk = jj + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = jk
	if jk != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
aN:
	jl = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < jl {
		goto cZ
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = jl + 1
cZ:
	q = Fn11287(m, x)
	a = m.M
	if q == 0 {
		cn = 0
		E = ji
		B = x
		F = cn
		G = cn
		H = cn
		I = x
		J = jh
		K = cn
		L = cn
		goto f
	}
	jm = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < jm {
		goto aO
	}
	jn = jm + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = jn
	if jn != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
aO:
	s = Fn11288(m, q)
	a = m.M
	if s != 0 {
		goto cB
	}
	jo = 0
	jp = 176
	jq = q
	jr = x
	js = jo
	jt = jo
	goto cA
cC:
	if q == x {
		goto c0
	}
	jw = 0
	tQ = m.G1
	tR = m.Env.PyDict_SetItemString(m, i, tQ+80962, x)
	a = m.M
	if !(jw <= tR) {
		aM = co
		aN = s
		aO = jw
		aP = 0
		aQ = q
		aR = x
		aS = i
		goto i
	}
c0:
	jx = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < jx {
		goto aP
	}
	jy = jx + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = jy
	if jy != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
aP:
	jz = 0
	t = m.Env.PyList_New(m, jz)
	a = m.M
	if t == 0 {
		dx = co
		dy = s
		dz = jz
		dA = 0
		dB = q
		dC = i
		goto q
	}
	jA = 0
	cp = m.G1
	tS = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[191])))
	tT = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[142])))
	tU = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[107])))
	tV = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[192])))
	ah = Fn11281(m, cp+824464, jA, tS, tT, tU, tV)
	a = m.M
	if ah == 0 {
		aM = 182
		aN = s
		aO = jA
		aP = 0
		aQ = q
		aR = t
		aS = i
		goto i
	}
	tW = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ah)
	a = m.M
	tX = *(*int32)(unsafe.Add(a, uint32(i)+4))
	tY = m.G11
	tZ = m.G1
	jB = *(*int32)(unsafe.Add(a, uint32(tZ)+uint32(_consts[172])))
	if tX != tY {
		goto c1
	}
	t0 = m.Env.PyDict_SetItem(m, i, jB, ah)
	a = m.M
	jC = t0
c2:
	jD = 0
	if jD <= jC {
		goto c3
	}
	dp = 182
	dq = jD
	dr = ah
	goto p
c1:
	t1 = m.Env.PyObject_SetItem(m, i, jB, ah)
	a = m.M
	jC = t1
	goto c2
c3:
	jE = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < jE {
		goto aQ
	}
	jF = jE + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = jF
	if jF != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
aQ:
	jG = 0
	t2 = m.G1
	t3 = *(*int32)(unsafe.Add(a, uint32(t2)+uint32(_consts[123])))
	ai = Fn11283(m, t3)
	a = m.M
	if ai == 0 {
		aM = 185
		aN = s
		aO = jG
		aP = 0
		aQ = q
		aR = t
		aS = i
		goto i
	}
	t4 = m.G1
	jH = *(*int32)(unsafe.Add(a, uint32(t4)+uint32(_consts[193])))
	t5 = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	jI = *(*int32)(unsafe.Add(a, uint32(t5)+72))
	if jI == 0 {
		goto c4
	}
	t6 = m.T0[jI].(func(*base.Module, int32, int32) int32)(m, ai, jH)
	a = m.M
	a6 = t6
c5:
	if a6 != 0 {
		goto c6
	}
	n4 = 185
	n5 = jG
	n6 = ai
	goto ai
c4:
	t7 = m.Env.PyObject_GetAttr(m, ai, jH)
	a = m.M
	a6 = t7
	goto c5
c6:
	jJ = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < jJ {
		goto aR
	}
	jK = jJ + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = jK
	if jK != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
aR:
	jL = 0
	cq = m.G1
	t8 = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[194])))
	t9 = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[142])))
	ua = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[107])))
	ub = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[195])))
	a7 = Fn11281(m, cq+824480, jL, t8, t9, ua, ub)
	a = m.M
	if a7 == 0 {
		aM = 185
		aN = s
		aO = jL
		aP = a6
		aQ = q
		aR = t
		aS = i
		goto i
	}
	uc = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a7)
	a = m.M
	ud = m.Env.PyList_Append(m, t, a7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = a7
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 0
	a8 = Fn11284(m, a6, c+52, -2147483647)
	a = m.M
	jM = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < jM {
		goto aS
	}
	jN = jM + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = jN
	if jN != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
aS:
	jO = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < jO {
		goto aT
	}
	jP = jO + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = jP
	if jP != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
aT:
	if a8 == 0 {
		ct = 185
		cu = s
		cv = 0
		cw = q
		cx = t
		cy = i
		goto n
	}
	ue = *(*int32)(unsafe.Add(a, uint32(i)+4))
	uf = m.G11
	ug = m.G1
	jQ = *(*int32)(unsafe.Add(a, uint32(ug)+uint32(_consts[196])))
	if ue != uf {
		goto c7
	}
	uh = m.Env.PyDict_SetItem(m, i, jQ, a8)
	a = m.M
	jR = uh
c8:
	jS = 0
	if jS <= jR {
		goto c9
	}
	dp = 185
	dq = jS
	dr = a8
	goto p
c7:
	ui = m.Env.PyObject_SetItem(m, i, jQ, a8)
	a = m.M
	jR = ui
	goto c8
c9:
	jT = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < jT {
		goto aU
	}
	jU = jT + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = jU
	if jU != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
aU:
	jV = 0
	cr = m.G1
	uj = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[197])))
	uk = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[142])))
	ul = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[107])))
	um = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[198])))
	aj = Fn11281(m, cr+824496, jV, uj, uk, ul, um)
	a = m.M
	if aj == 0 {
		aM = 189
		aN = s
		aO = jV
		aP = 0
		aQ = q
		aR = t
		aS = i
		goto i
	}
	un = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aj)
	a = m.M
	uo = *(*int32)(unsafe.Add(a, uint32(i)+4))
	up = m.G11
	uq = m.G1
	jW = *(*int32)(unsafe.Add(a, uint32(uq)+uint32(_consts[175])))
	if uo != up {
		goto da
	}
	ur = m.Env.PyDict_SetItem(m, i, jW, aj)
	a = m.M
	jX = ur
db:
	jY = 0
	if jY <= jX {
		goto dc
	}
	dp = 189
	dq = jY
	dr = aj
	goto p
da:
	us = m.Env.PyObject_SetItem(m, i, jW, aj)
	a = m.M
	jX = us
	goto db
dc:
	jZ = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < jZ {
		goto aV
	}
	j0 = jZ + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = j0
	if j0 != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
aV:
	j1 = 0
	ut = m.G1
	uu = *(*int32)(unsafe.Add(a, uint32(ut)+uint32(_consts[123])))
	ak = Fn11283(m, uu)
	a = m.M
	if ak == 0 {
		aM = 192
		aN = s
		aO = j1
		aP = 0
		aQ = q
		aR = t
		aS = i
		goto i
	}
	uv = m.G1
	j2 = *(*int32)(unsafe.Add(a, uint32(uv)+uint32(_consts[193])))
	uw = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	j3 = *(*int32)(unsafe.Add(a, uint32(uw)+72))
	if j3 == 0 {
		goto dd
	}
	ux = m.T0[j3].(func(*base.Module, int32, int32) int32)(m, ak, j2)
	a = m.M
	a9 = ux
de:
	if a9 != 0 {
		goto df
	}
	n4 = 192
	n5 = j1
	n6 = ak
	goto ai
dd:
	uy = m.Env.PyObject_GetAttr(m, ak, j2)
	a = m.M
	a9 = uy
	goto de
df:
	j4 = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < j4 {
		goto aW
	}
	j5 = j4 + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = j5
	if j5 != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
aW:
	j6 = 0
	cs = m.G1
	uz = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[199])))
	uA = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[142])))
	uB = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[107])))
	uC = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[200])))
	ba = Fn11281(m, cs+824512, j6, uz, uA, uB, uC)
	a = m.M
	if ba == 0 {
		j7 = 0
		E = 192
		B = s
		F = a9
		G = j7
		H = q
		I = t
		J = i
		K = j7
		L = j6
		goto f
	}
	uD = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ba)
	a = m.M
	uE = m.Env.PyList_Append(m, t, ba)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = ba
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 0
	bb = Fn11284(m, a9, c+52, -2147483647)
	a = m.M
	j8 = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < j8 {
		goto aX
	}
	j9 = j8 + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = j9
	if j9 != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
aX:
	ka = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < ka {
		goto aY
	}
	kb = ka + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = kb
	if kb != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
aY:
	if bb == 0 {
		ct = 192
		cu = s
		cv = 0
		cw = q
		cx = t
		cy = i
		goto n
	}
	uF = *(*int32)(unsafe.Add(a, uint32(i)+4))
	uG = m.G11
	uH = m.G1
	kc = *(*int32)(unsafe.Add(a, uint32(uH)+uint32(_consts[201])))
	if uF != uG {
		goto dg
	}
	uI = m.Env.PyDict_SetItem(m, i, kc, bb)
	a = m.M
	kd = uI
dh:
	ke = 0
	if ke <= kd {
		goto di
	}
	dp = 192
	dq = ke
	dr = bb
	goto p
dg:
	uJ = m.Env.PyObject_SetItem(m, i, kc, bb)
	a = m.M
	kd = uJ
	goto dh
di:
	kf = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < kf {
		goto aZ
	}
	kg = kf + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = kg
	if kg != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
aZ:
	uK = m.G1
	uL = *(*int32)(unsafe.Add(a, uint32(uK)+uint32(_consts[154])))
	al = Fn11285(m, s, uL, q, i)
	a = m.M
	if al != 0 {
		goto cj
	}
	ct = co
	cu = s
	cv = 0
	cw = q
	cx = t
	cy = i
	goto n
ck:
	km = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < km {
		goto a0
	}
	kn = km + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = kn
	if kn != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
a0:
	ko = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ko {
		goto a1
	}
	kp = ko + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = kp
	if kp != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
a1:
	kq = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < kq {
		goto a2
	}
	kr = kq + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = kr
	if kr != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
a2:
	ks = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ks {
		goto a3
	}
	kt = ks + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = kt
	if kt != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
a3:
	cz = m.G1
	uQ = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[202])))
	uR = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[142])))
	uS = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[107])))
	uT = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[203])))
	am = Fn11281(m, cz+824528, 0, uQ, uR, uS, uT)
	a = m.M
	if am == 0 {
		d = 197
		e = 1
		goto a
	}
	uU = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, am)
	a = m.M
	uV = m.G1
	ez = *(*int32)(unsafe.Add(a, uint32(uV)+uint32(_consts[204])))
	*(*int32)(unsafe.Add(a, uint32(am)+64)) = ez
	ku = *(*int32)(unsafe.Add(a, uint32(ez)))
	if 1073741823 < ku {
		goto dj
	}
	*(*int32)(unsafe.Add(a, uint32(ez))) = ku + 1
dj:
	kv = 0
	kw = m.G1
	uW = *(*int32)(unsafe.Add(a, uint32(kw)+uint32(_consts[107])))
	uX = *(*int32)(unsafe.Add(a, uint32(kw)+uint32(_consts[202])))
	uY = m.Env.PyDict_SetItem(m, uW, uX, am)
	a = m.M
	if kv <= uY {
		goto dk
	}
	aG = 197
	aH = kv
	aI = am
l:
	n3 = 0
	k = aG
	l = n3
	n = aH
	o = aI
	p = n3
	goto c
dk:
	kx = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < kx {
		goto a4
	}
	ky = kx + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = ky
	if ky != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
a4:
	dn = m.G1
	uZ = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[110])))
	kz = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[139])))
	u0 = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[142])))
	u1 = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[205])))
	b = Fn11282(m, 0, uZ, kz, kz, u0, u1)
	a = m.M
	if b == 0 {
		d = 207
		e = 1
		goto a
	}
	u2 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	u3 = m.G11
	kA = m.G1
	kB = *(*int32)(unsafe.Add(a, uint32(kA)+uint32(_consts[206])))
	kC = *(*int32)(unsafe.Add(a, uint32(kA)+uint32(_consts[207])))
	if u2 != u3 {
		goto dl
	}
	u4 = m.Env.PyDict_SetItem(m, b, kC, kB)
	a = m.M
	kD = u4
dm:
	kE = 0
	if kE <= kD {
		goto dn
	}
	aG = 310
	aH = kE
	aI = b
	goto l
dl:
	u5 = m.Env.PyObject_SetItem(m, b, kC, kB)
	a = m.M
	kD = u5
	goto dm
dn:
	kF = 0
	cA = m.G1
	u6 = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[208])))
	u7 = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[142])))
	u8 = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[107])))
	u9 = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[209])))
	X = Fn11281(m, cA+824544, kF, u6, u7, u8, u9)
	a = m.M
	if X == 0 {
		aG = 312
		aH = kF
		aI = b
		goto l
	}
	va = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, X)
	a = m.M
	vb = m.G1
	eA = *(*int32)(unsafe.Add(a, uint32(vb)+uint32(_consts[210])))
	*(*int32)(unsafe.Add(a, uint32(X)+64)) = eA
	kG = *(*int32)(unsafe.Add(a, uint32(eA)))
	if 1073741823 < kG {
		goto do
	}
	*(*int32)(unsafe.Add(a, uint32(eA))) = kG + 1
do:
	vc = *(*int32)(unsafe.Add(a, uint32(b)+4))
	vd = m.G11
	ve = m.G1
	kH = *(*int32)(unsafe.Add(a, uint32(ve)+uint32(_consts[155])))
	if vc != vd {
		goto dp
	}
	vf = m.Env.PyDict_SetItem(m, b, kH, X)
	a = m.M
	kI = vf
dq:
	kJ = 0
	if kJ <= kI {
		goto dr
	}
	e5 = 312
	e6 = X
	e7 = kJ
a5:
	nZ = e5
	n0 = e6
	n1 = e7
	n2 = 0
ds:
	dx = nZ
	dy = n0
	dz = 0
	dA = n1
	dB = b
	dC = n2
	goto q
dp:
	vg = m.Env.PyObject_SetItem(m, b, kH, X)
	a = m.M
	kI = vg
	goto dq
dr:
	kK = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < kK {
		goto a6
	}
	kL = kK + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = kL
	if kL != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
a6:
	kM = 0
	cB = m.G1
	vh = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[211])))
	vi = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[142])))
	vj = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[107])))
	vk = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[212])))
	an = Fn11281(m, cB+824560, kM, vh, vi, vj, vk)
	a = m.M
	if an == 0 {
		aG = 325
		aH = kM
		aI = b
		goto l
	}
	vl = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, an)
	a = m.M
	vm = *(*int32)(unsafe.Add(a, uint32(b)+4))
	vn = m.G11
	vo = m.G1
	kN = *(*int32)(unsafe.Add(a, uint32(vo)+uint32(_consts[213])))
	if vm != vn {
		goto dt
	}
	vp = m.Env.PyDict_SetItem(m, b, kN, an)
	a = m.M
	kO = vp
du:
	kP = 0
	if kP <= kO {
		goto dv
	}
	e5 = 325
	e6 = an
	e7 = kP
	goto a5
dt:
	vq = m.Env.PyObject_SetItem(m, b, kN, an)
	a = m.M
	kO = vq
	goto du
dv:
	kQ = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < kQ {
		goto a7
	}
	kR = kQ + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = kR
	if kR != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
a7:
	kS = 0
	cC = m.G1
	vr = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[214])))
	vs = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[142])))
	vt = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[107])))
	vu = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[215])))
	ao = Fn11281(m, cC+824576, kS, vr, vs, vt, vu)
	a = m.M
	if ao == 0 {
		aG = 334
		aH = kS
		aI = b
		goto l
	}
	vv = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ao)
	a = m.M
	vw = *(*int32)(unsafe.Add(a, uint32(b)+4))
	vx = m.G11
	vy = m.G1
	kT = *(*int32)(unsafe.Add(a, uint32(vy)+uint32(_consts[216])))
	if vw != vx {
		goto dw
	}
	vz = m.Env.PyDict_SetItem(m, b, kT, ao)
	a = m.M
	kU = vz
dx:
	kV = 0
	if kV <= kU {
		goto dy
	}
	e5 = 334
	e6 = ao
	e7 = kV
	goto a5
dw:
	vA = m.Env.PyObject_SetItem(m, b, kT, ao)
	a = m.M
	kU = vA
	goto dx
dy:
	kW = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < kW {
		goto a8
	}
	kX = kW + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = kX
	if kX != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
a8:
	Y = m.Env.PyDict_New(m)
	a = m.M
	if Y == 0 {
		aG = 337
		aH = 0
		aI = b
		goto l
	}
	kY = 0
	kZ = 337
	vB = m.G1
	vC = *(*int32)(unsafe.Add(a, uint32(vB)+uint32(_consts[217])))
	vD = m.G5
	vE = m.Env.PyDict_SetItem(m, Y, vC, vD)
	a = m.M
	if !(kY <= vE) {
		nZ = kZ
		n0 = Y
		n1 = 0
		n2 = kY
		goto ds
	}
	k0 = 0
	cD = m.G1
	vF = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[218])))
	vG = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[142])))
	vH = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[107])))
	vI = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[219])))
	R = Fn11281(m, cD+824592, k0, vF, vG, vH, vI)
	a = m.M
	if R == 0 {
		k1 = 0
		dx = kZ
		dy = Y
		dz = k0
		dA = k1
		dB = b
		dC = k1
		goto q
	}
	vJ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, R)
	a = m.M
	vK = m.G1
	eB = *(*int32)(unsafe.Add(a, uint32(vK)+uint32(_consts[220])))
	*(*int32)(unsafe.Add(a, uint32(R)+64)) = eB
	k2 = *(*int32)(unsafe.Add(a, uint32(eB)))
	if 1073741823 < k2 {
		goto dz
	}
	*(*int32)(unsafe.Add(a, uint32(eB))) = k2 + 1
dz:
	*(*int32)(unsafe.Add(a, uint32(R)+68)) = Y
	cE = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cE {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = cE + 1
	if cE == 1073741823 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = cE
	if cE != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
A:
	vL = *(*int32)(unsafe.Add(a, uint32(b)+4))
	vM = m.G11
	vN = m.G1
	k3 = *(*int32)(unsafe.Add(a, uint32(vN)+uint32(_consts[221])))
	if vL != vM {
		goto dA
	}
	vO = m.Env.PyDict_SetItem(m, b, k3, R)
	a = m.M
	k4 = vO
dB:
	k5 = 0
	if k5 <= k4 {
		goto dC
	}
	k = 337
	l = 0
	n = k5
	o = b
	p = R
	goto c
dA:
	vP = m.Env.PyObject_SetItem(m, b, k3, R)
	a = m.M
	k4 = vP
	goto dB
dC:
	k6 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < k6 {
		goto a9
	}
	k7 = k6 + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = k7
	if k7 != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
a9:
	eC = 0
	k8 = 357
	cF = m.G1
	vQ = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[222])))
	vR = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[142])))
	vS = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[107])))
	vT = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[223])))
	ap = Fn11281(m, cF+824608, eC, vQ, vR, vS, vT)
	a = m.M
	if ap == eC {
		f = k8
		g = b
		h = eC
		goto b
	}
	vU = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ap)
	a = m.M
	vV = *(*int32)(unsafe.Add(a, uint32(b)+4))
	vW = m.G11
	vX = m.G1
	k9 = *(*int32)(unsafe.Add(a, uint32(vX)+uint32(_consts[224])))
	if vV != vW {
		goto dD
	}
	vY = m.Env.PyDict_SetItem(m, b, k9, ap)
	a = m.M
	la = vY
dE:
	lb = 0
	if lb <= la {
		goto dF
	}
	k = k8
	l = lb
	n = 0
	o = b
	p = ap
	goto c
b:
	nY = 0
	k = f
	l = nY
	n = nY
	o = g
	p = h
	goto c
dD:
	vZ = m.Env.PyObject_SetItem(m, b, k9, ap)
	a = m.M
	la = vZ
	goto dE
dF:
	lc = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < lc {
		goto ba
	}
	ld = lc + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = ld
	if ld != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
ba:
	eD = 0
	eE = 360
	cG = m.G1
	v0 = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[225])))
	v1 = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[142])))
	v2 = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[107])))
	v3 = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[226])))
	bM = Fn11281(m, cG+824624, eD, v0, v1, v2, v3)
	a = m.M
	if bM == eD {
		f = eE
		g = b
		h = eD
		goto b
	}
	v4 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = bM
	le = 0
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = le
	v5 = m.G1
	v6 = *(*int32)(unsafe.Add(a, uint32(v5)+uint32(_consts[227])))
	bc = Fn11284(m, v6, c+52, -2147483647)
	a = m.M
	lf = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < lf {
		goto bb
	}
	lg = lf + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = lg
	if lg != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
bb:
	if bc == 0 {
		f = eE
		g = b
		h = le
		goto b
	}
	v7 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	v8 = m.G11
	v9 = m.G1
	lh = *(*int32)(unsafe.Add(a, uint32(v9)+uint32(_consts[228])))
	if v7 != v8 {
		goto dG
	}
	wa = m.Env.PyDict_SetItem(m, b, lh, bc)
	a = m.M
	li = wa
dH:
	lj = 0
	if lj <= li {
		goto dI
	}
	k = eE
	l = lj
	n = 0
	o = b
	p = bc
	goto c
dG:
	wb = m.Env.PyObject_SetItem(m, b, lh, bc)
	a = m.M
	li = wb
	goto dH
dI:
	lk = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < lk {
		goto bc
	}
	ll = lk + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = ll
	if ll != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
bc:
	eF = 0
	eG = 364
	cH = m.G1
	wc = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[229])))
	wd = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[142])))
	we = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[107])))
	wf = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[230])))
	bN = Fn11281(m, cH+824640, eF, wc, wd, we, wf)
	a = m.M
	if bN == eF {
		f = eG
		g = b
		h = eF
		goto b
	}
	wg = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = bN
	lm = 0
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = lm
	wh = m.G1
	wi = *(*int32)(unsafe.Add(a, uint32(wh)+uint32(_consts[227])))
	bd = Fn11284(m, wi, c+52, -2147483647)
	a = m.M
	ln = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < ln {
		goto bd
	}
	lo = ln + -1
	*(*int32)(unsafe.Add(a, uint32(bN))) = lo
	if lo != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, bN)
	a = m.M
bd:
	if bd == 0 {
		f = eG
		g = b
		h = lm
		goto b
	}
	wj = *(*int32)(unsafe.Add(a, uint32(b)+4))
	wk = m.G11
	wl = m.G1
	lp = *(*int32)(unsafe.Add(a, uint32(wl)+uint32(_consts[231])))
	if wj != wk {
		goto dJ
	}
	wm = m.Env.PyDict_SetItem(m, b, lp, bd)
	a = m.M
	lq = wm
dK:
	lr = 0
	if lr <= lq {
		goto dL
	}
	k = eG
	l = lr
	n = 0
	o = b
	p = bd
	goto c
dJ:
	wn = m.Env.PyObject_SetItem(m, b, lp, bd)
	a = m.M
	lq = wn
	goto dK
dL:
	ls = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < ls {
		goto be
	}
	lt = ls + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = lt
	if lt != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
be:
	eH = 0
	eI = 368
	cI = m.G1
	wo = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[232])))
	wp = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[142])))
	wq = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[107])))
	wr = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[233])))
	bO = Fn11281(m, cI+824656, eH, wo, wp, wq, wr)
	a = m.M
	if bO == eH {
		f = eI
		g = b
		h = eH
		goto b
	}
	ws = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = bO
	lu = 0
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = lu
	wt = m.G1
	wu = *(*int32)(unsafe.Add(a, uint32(wt)+uint32(_consts[227])))
	be = Fn11284(m, wu, c+52, -2147483647)
	a = m.M
	lv = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < lv {
		goto bf
	}
	lw = lv + -1
	*(*int32)(unsafe.Add(a, uint32(bO))) = lw
	if lw != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, bO)
	a = m.M
bf:
	if be == 0 {
		f = eI
		g = b
		h = lu
		goto b
	}
	wv = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ww = m.G11
	wx = m.G1
	lx = *(*int32)(unsafe.Add(a, uint32(wx)+uint32(_consts[234])))
	if wv != ww {
		goto dM
	}
	wy = m.Env.PyDict_SetItem(m, b, lx, be)
	a = m.M
	ly = wy
dN:
	lz = 0
	if lz <= ly {
		goto dO
	}
	k = eI
	l = lz
	n = 0
	o = b
	p = be
	goto c
dM:
	wz = m.Env.PyObject_SetItem(m, b, lx, be)
	a = m.M
	ly = wz
	goto dN
dO:
	lA = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < lA {
		goto bg
	}
	lB = lA + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = lB
	if lB != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
bg:
	eJ = 0
	eK = 372
	cJ = m.G1
	wA = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[235])))
	wB = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[142])))
	wC = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[107])))
	wD = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[236])))
	bP = Fn11281(m, cJ+824672, eJ, wA, wB, wC, wD)
	a = m.M
	if bP == eJ {
		f = eK
		g = b
		h = eJ
		goto b
	}
	wE = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = bP
	lC = 0
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = lC
	wF = m.G1
	wG = *(*int32)(unsafe.Add(a, uint32(wF)+uint32(_consts[227])))
	bf = Fn11284(m, wG, c+52, -2147483647)
	a = m.M
	lD = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < lD {
		goto bh
	}
	lE = lD + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = lE
	if lE != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
bh:
	if bf == 0 {
		f = eK
		g = b
		h = lC
		goto b
	}
	wH = *(*int32)(unsafe.Add(a, uint32(b)+4))
	wI = m.G11
	wJ = m.G1
	lF = *(*int32)(unsafe.Add(a, uint32(wJ)+uint32(_consts[237])))
	if wH != wI {
		goto dP
	}
	wK = m.Env.PyDict_SetItem(m, b, lF, bf)
	a = m.M
	lG = wK
dQ:
	lH = 0
	if lH <= lG {
		goto dR
	}
	k = eK
	l = lH
	n = 0
	o = b
	p = bf
	goto c
dP:
	wL = m.Env.PyObject_SetItem(m, b, lF, bf)
	a = m.M
	lG = wL
	goto dQ
dR:
	lI = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < lI {
		goto bi
	}
	lJ = lI + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = lJ
	if lJ != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
bi:
	eL = 0
	eM = 376
	cK = m.G1
	wM = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[238])))
	wN = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[142])))
	wO = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[107])))
	wP = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[239])))
	bQ = Fn11281(m, cK+824688, eL, wM, wN, wO, wP)
	a = m.M
	if bQ == eL {
		f = eM
		g = b
		h = eL
		goto b
	}
	wQ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = bQ
	lK = 0
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = lK
	wR = m.G1
	wS = *(*int32)(unsafe.Add(a, uint32(wR)+uint32(_consts[227])))
	bg = Fn11284(m, wS, c+52, -2147483647)
	a = m.M
	lL = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < lL {
		goto bj
	}
	lM = lL + -1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = lM
	if lM != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, bQ)
	a = m.M
bj:
	if bg == 0 {
		f = eM
		g = b
		h = lK
		goto b
	}
	wT = *(*int32)(unsafe.Add(a, uint32(b)+4))
	wU = m.G11
	wV = m.G1
	lN = *(*int32)(unsafe.Add(a, uint32(wV)+uint32(_consts[240])))
	if wT != wU {
		goto dS
	}
	wW = m.Env.PyDict_SetItem(m, b, lN, bg)
	a = m.M
	lO = wW
dT:
	lP = 0
	if lP <= lO {
		goto dU
	}
	k = eM
	l = lP
	n = 0
	o = b
	p = bg
	goto c
dS:
	wX = m.Env.PyObject_SetItem(m, b, lN, bg)
	a = m.M
	lO = wX
	goto dT
dU:
	lQ = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < lQ {
		goto bk
	}
	lR = lQ + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = lR
	if lR != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
bk:
	eN = 0
	lS = 380
	cL = m.G1
	wY = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[241])))
	wZ = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[142])))
	w0 = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[107])))
	w1 = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[242])))
	aq = Fn11281(m, cL+824704, eN, wY, wZ, w0, w1)
	a = m.M
	if aq == eN {
		f = lS
		g = b
		h = eN
		goto b
	}
	w2 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aq)
	a = m.M
	w3 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	w4 = m.G11
	w5 = m.G1
	lT = *(*int32)(unsafe.Add(a, uint32(w5)+uint32(_consts[243])))
	if w3 != w4 {
		goto dV
	}
	w6 = m.Env.PyDict_SetItem(m, b, lT, aq)
	a = m.M
	lU = w6
dW:
	lV = 0
	if lV <= lU {
		goto dX
	}
	k = lS
	l = lV
	n = 0
	o = b
	p = aq
	goto c
dV:
	w7 = m.Env.PyObject_SetItem(m, b, lT, aq)
	a = m.M
	lU = w7
	goto dW
dX:
	lW = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < lW {
		goto bl
	}
	lX = lW + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = lX
	if lX != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
bl:
	eO = 0
	lY = 385
	cM = m.G1
	w8 = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[244])))
	w9 = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[142])))
	xa = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[107])))
	xb = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[245])))
	ar = Fn11281(m, cM+824720, eO, w8, w9, xa, xb)
	a = m.M
	if ar == eO {
		f = lY
		g = b
		h = eO
		goto b
	}
	xc = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ar)
	a = m.M
	xd = *(*int32)(unsafe.Add(a, uint32(b)+4))
	xe = m.G11
	xf = m.G1
	lZ = *(*int32)(unsafe.Add(a, uint32(xf)+uint32(_consts[246])))
	if xd != xe {
		goto dY
	}
	xg = m.Env.PyDict_SetItem(m, b, lZ, ar)
	a = m.M
	l1 = xg
dZ:
	l2 = 0
	if l2 <= l1 {
		goto d0
	}
	k = lY
	l = l2
	n = 0
	o = b
	p = ar
	goto c
dY:
	xh = m.Env.PyObject_SetItem(m, b, lZ, ar)
	a = m.M
	l1 = xh
	goto dZ
d0:
	l3 = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < l3 {
		goto bm
	}
	l4 = l3 + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = l4
	if l4 != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
bm:
	eP = 0
	l5 = 389
	cN = m.G1
	xi = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[247])))
	xj = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[142])))
	xk = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[107])))
	xl = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[248])))
	as = Fn11281(m, cN+824736, eP, xi, xj, xk, xl)
	a = m.M
	if as == eP {
		f = l5
		g = b
		h = eP
		goto b
	}
	xm = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, as)
	a = m.M
	xn = *(*int32)(unsafe.Add(a, uint32(b)+4))
	xo = m.G11
	xp = m.G1
	l6 = *(*int32)(unsafe.Add(a, uint32(xp)+uint32(_consts[249])))
	if xn != xo {
		goto d1
	}
	xq = m.Env.PyDict_SetItem(m, b, l6, as)
	a = m.M
	l7 = xq
d2:
	l8 = 0
	if l8 <= l7 {
		goto d3
	}
	k = l5
	l = l8
	n = 0
	o = b
	p = as
	goto c
d1:
	xr = m.Env.PyObject_SetItem(m, b, l6, as)
	a = m.M
	l7 = xr
	goto d2
d3:
	l9 = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < l9 {
		goto bn
	}
	ma = l9 + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = ma
	if ma != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
bn:
	eQ = 0
	mb = 392
	cO = m.G1
	xs = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[250])))
	xt = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[142])))
	xu = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[107])))
	xv = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[251])))
	at = Fn11281(m, cO+824752, eQ, xs, xt, xu, xv)
	a = m.M
	if at == eQ {
		f = mb
		g = b
		h = eQ
		goto b
	}
	xw = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, at)
	a = m.M
	xx = *(*int32)(unsafe.Add(a, uint32(b)+4))
	xy = m.G11
	xz = m.G1
	mc = *(*int32)(unsafe.Add(a, uint32(xz)+uint32(_consts[252])))
	if xx != xy {
		goto d4
	}
	xA = m.Env.PyDict_SetItem(m, b, mc, at)
	a = m.M
	md = xA
d5:
	me = 0
	if me <= md {
		goto d6
	}
	k = mb
	l = me
	n = 0
	o = b
	p = at
	goto c
d4:
	xB = m.Env.PyObject_SetItem(m, b, mc, at)
	a = m.M
	md = xB
	goto d5
d6:
	mf = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < mf {
		goto bo
	}
	mg = mf + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = mg
	if mg != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
bo:
	eR = 0
	mh = 395
	cP = m.G1
	xC = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[253])))
	xD = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[142])))
	xE = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[107])))
	xF = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[254])))
	au = Fn11281(m, cP+824768, eR, xC, xD, xE, xF)
	a = m.M
	if au == eR {
		f = mh
		g = b
		h = eR
		goto b
	}
	xG = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, au)
	a = m.M
	xH = *(*int32)(unsafe.Add(a, uint32(b)+4))
	xI = m.G11
	xJ = m.G1
	mi = *(*int32)(unsafe.Add(a, uint32(xJ)+uint32(_consts[255])))
	if xH != xI {
		goto d7
	}
	xK = m.Env.PyDict_SetItem(m, b, mi, au)
	a = m.M
	mj = xK
d8:
	mk = 0
	if mk <= mj {
		goto d9
	}
	k = mh
	l = mk
	n = 0
	o = b
	p = au
	goto c
d7:
	xL = m.Env.PyObject_SetItem(m, b, mi, au)
	a = m.M
	mj = xL
	goto d8
d9:
	ml = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < ml {
		goto bp
	}
	mm = ml + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = mm
	if mm != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
bp:
	eS = 0
	mn = 398
	cQ = m.G1
	xM = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[256])))
	xN = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[142])))
	xO = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[107])))
	xP = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[257])))
	av = Fn11281(m, cQ+824784, eS, xM, xN, xO, xP)
	a = m.M
	if av == eS {
		f = mn
		g = b
		h = eS
		goto b
	}
	xQ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, av)
	a = m.M
	xR = *(*int32)(unsafe.Add(a, uint32(b)+4))
	xS = m.G11
	xT = m.G1
	mo = *(*int32)(unsafe.Add(a, uint32(xT)+uint32(_consts[258])))
	if xR != xS {
		goto ea
	}
	xU = m.Env.PyDict_SetItem(m, b, mo, av)
	a = m.M
	mp = xU
eb:
	mq = 0
	if mq <= mp {
		goto ec
	}
	k = mn
	l = mq
	n = 0
	o = b
	p = av
	goto c
ea:
	xV = m.Env.PyObject_SetItem(m, b, mo, av)
	a = m.M
	mp = xV
	goto eb
ec:
	mr = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < mr {
		goto bq
	}
	ms = mr + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = ms
	if ms != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
bq:
	eT = 0
	mt = 401
	cR = m.G1
	xW = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[259])))
	xX = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[142])))
	xY = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[107])))
	xZ = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[260])))
	aw = Fn11281(m, cR+824800, eT, xW, xX, xY, xZ)
	a = m.M
	if aw == eT {
		f = mt
		g = b
		h = eT
		goto b
	}
	x0 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aw)
	a = m.M
	x1 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	x2 = m.G11
	x3 = m.G1
	mu = *(*int32)(unsafe.Add(a, uint32(x3)+uint32(_consts[261])))
	if x1 != x2 {
		goto ed
	}
	x4 = m.Env.PyDict_SetItem(m, b, mu, aw)
	a = m.M
	mv = x4
ee:
	mw = 0
	if mw <= mv {
		goto ef
	}
	k = mt
	l = mw
	n = 0
	o = b
	p = aw
	goto c
ed:
	x5 = m.Env.PyObject_SetItem(m, b, mu, aw)
	a = m.M
	mv = x5
	goto ee
ef:
	mx = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < mx {
		goto br
	}
	my = mx + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = my
	if my != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
br:
	eU = 0
	mz = 404
	cS = m.G1
	x6 = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[262])))
	x7 = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[142])))
	x8 = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[107])))
	x9 = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[263])))
	ax = Fn11281(m, cS+824816, eU, x6, x7, x8, x9)
	a = m.M
	if ax == eU {
		f = mz
		g = b
		h = eU
		goto b
	}
	ya = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ax)
	a = m.M
	yb = *(*int32)(unsafe.Add(a, uint32(b)+4))
	yc = m.G11
	yd = m.G1
	mA = *(*int32)(unsafe.Add(a, uint32(yd)+uint32(_consts[264])))
	if yb != yc {
		goto eg
	}
	ye = m.Env.PyDict_SetItem(m, b, mA, ax)
	a = m.M
	mB = ye
eh:
	mC = 0
	if mC <= mB {
		goto ei
	}
	k = mz
	l = mC
	n = 0
	o = b
	p = ax
	goto c
eg:
	yf = m.Env.PyObject_SetItem(m, b, mA, ax)
	a = m.M
	mB = yf
	goto eh
ei:
	mD = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < mD {
		goto bs
	}
	mE = mD + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = mE
	if mE != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
bs:
	eV = 0
	mF = 410
	cT = m.G1
	yg = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[265])))
	yh = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[142])))
	yi = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[107])))
	yj = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[266])))
	ay = Fn11281(m, cT+824832, eV, yg, yh, yi, yj)
	a = m.M
	if ay == eV {
		f = mF
		g = b
		h = eV
		goto b
	}
	yk = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ay)
	a = m.M
	yl = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ym = m.G11
	yn = m.G1
	mG = *(*int32)(unsafe.Add(a, uint32(yn)+uint32(_consts[267])))
	if yl != ym {
		goto ej
	}
	yo = m.Env.PyDict_SetItem(m, b, mG, ay)
	a = m.M
	mH = yo
ek:
	mI = 0
	if mI <= mH {
		goto el
	}
	k = mF
	l = mI
	n = 0
	o = b
	p = ay
	goto c
ej:
	yp = m.Env.PyObject_SetItem(m, b, mG, ay)
	a = m.M
	mH = yp
	goto ek
el:
	mJ = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < mJ {
		goto bt
	}
	mK = mJ + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = mK
	if mK != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
bt:
	eW = 0
	mL = 413
	cU = m.G1
	yq = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[268])))
	yr = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[142])))
	ys = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[107])))
	yt = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[269])))
	az = Fn11281(m, cU+824848, eW, yq, yr, ys, yt)
	a = m.M
	if az == eW {
		f = mL
		g = b
		h = eW
		goto b
	}
	yu = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, az)
	a = m.M
	yv = *(*int32)(unsafe.Add(a, uint32(b)+4))
	yw = m.G11
	yx = m.G1
	mM = *(*int32)(unsafe.Add(a, uint32(yx)+uint32(_consts[270])))
	if yv != yw {
		goto em
	}
	yy = m.Env.PyDict_SetItem(m, b, mM, az)
	a = m.M
	mN = yy
en:
	mO = 0
	if mO <= mN {
		goto eo
	}
	k = mL
	l = mO
	n = 0
	o = b
	p = az
	goto c
em:
	yz = m.Env.PyObject_SetItem(m, b, mM, az)
	a = m.M
	mN = yz
	goto en
eo:
	mP = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < mP {
		goto bu
	}
	mQ = mP + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = mQ
	if mQ != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
bu:
	eX = 0
	mR = 421
	cV = m.G1
	yA = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[271])))
	yB = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[142])))
	yC = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[107])))
	yD = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[272])))
	aA = Fn11281(m, cV+824864, eX, yA, yB, yC, yD)
	a = m.M
	if aA == eX {
		f = mR
		g = b
		h = eX
		goto b
	}
	yE = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aA)
	a = m.M
	yF = *(*int32)(unsafe.Add(a, uint32(b)+4))
	yG = m.G11
	yH = m.G1
	mS = *(*int32)(unsafe.Add(a, uint32(yH)+uint32(_consts[137])))
	if yF != yG {
		goto ep
	}
	yI = m.Env.PyDict_SetItem(m, b, mS, aA)
	a = m.M
	mT = yI
eq:
	mU = 0
	if mU <= mT {
		goto er
	}
	k = mR
	l = mU
	n = 0
	o = b
	p = aA
	goto c
ep:
	yJ = m.Env.PyObject_SetItem(m, b, mS, aA)
	a = m.M
	mT = yJ
	goto eq
er:
	mV = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < mV {
		goto bv
	}
	mW = mV + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = mW
	if mW != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
bv:
	eY = 0
	mX = 430
	cW = m.G1
	yK = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[273])))
	yL = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[142])))
	yM = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[107])))
	yN = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[274])))
	aB = Fn11281(m, cW+824880, eY, yK, yL, yM, yN)
	a = m.M
	if aB == eY {
		f = mX
		g = b
		h = eY
		goto b
	}
	yO = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aB)
	a = m.M
	yP = *(*int32)(unsafe.Add(a, uint32(b)+4))
	yQ = m.G11
	yR = m.G1
	mY = *(*int32)(unsafe.Add(a, uint32(yR)+uint32(_consts[275])))
	if yP != yQ {
		goto es
	}
	yS = m.Env.PyDict_SetItem(m, b, mY, aB)
	a = m.M
	mZ = yS
et:
	m0 = 0
	if m0 <= mZ {
		goto eu
	}
	k = mX
	l = m0
	n = 0
	o = b
	p = aB
	goto c
es:
	yT = m.Env.PyObject_SetItem(m, b, mY, aB)
	a = m.M
	mZ = yT
	goto et
eu:
	m1 = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < m1 {
		goto bw
	}
	m2 = m1 + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = m2
	if m2 != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
bw:
	eZ = 0
	m3 = 433
	cX = m.G1
	yU = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[276])))
	yV = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[142])))
	yW = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[107])))
	yX = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[277])))
	aC = Fn11281(m, cX+824896, eZ, yU, yV, yW, yX)
	a = m.M
	if aC == eZ {
		f = m3
		g = b
		h = eZ
		goto b
	}
	yY = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aC)
	a = m.M
	yZ = *(*int32)(unsafe.Add(a, uint32(b)+4))
	y0 = m.G11
	y1 = m.G1
	m4 = *(*int32)(unsafe.Add(a, uint32(y1)+uint32(_consts[278])))
	if yZ != y0 {
		goto ev
	}
	y2 = m.Env.PyDict_SetItem(m, b, m4, aC)
	a = m.M
	m5 = y2
ew:
	m6 = 0
	if m6 <= m5 {
		goto ex
	}
	k = m3
	l = m6
	n = 0
	o = b
	p = aC
	goto c
ev:
	y3 = m.Env.PyObject_SetItem(m, b, m4, aC)
	a = m.M
	m5 = y3
	goto ew
ex:
	m7 = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < m7 {
		goto bx
	}
	m8 = m7 + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = m8
	if m8 != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
bx:
	e0 = 0
	m9 = 436
	cY = m.G1
	y4 = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[279])))
	y5 = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[142])))
	y6 = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[107])))
	y7 = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[280])))
	aD = Fn11281(m, cY+824912, e0, y4, y5, y6, y7)
	a = m.M
	if aD == e0 {
		f = m9
		g = b
		h = e0
		goto b
	}
	y8 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aD)
	a = m.M
	y9 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	za = m.G11
	zb = m.G1
	na = *(*int32)(unsafe.Add(a, uint32(zb)+uint32(_consts[281])))
	if y9 != za {
		goto ey
	}
	zc = m.Env.PyDict_SetItem(m, b, na, aD)
	a = m.M
	nb = zc
ez:
	nc = 0
	if nc <= nb {
		goto eA
	}
	k = m9
	l = nc
	n = 0
	o = b
	p = aD
	goto c
ey:
	zd = m.Env.PyObject_SetItem(m, b, na, aD)
	a = m.M
	nb = zd
	goto ez
eA:
	nd = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < nd {
		goto by
	}
	ne = nd + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = ne
	if ne != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
by:
	e1 = 0
	nf = 440
	cZ = m.G1
	ze = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[282])))
	zf = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[142])))
	zg = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[107])))
	zh = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[283])))
	aE = Fn11281(m, cZ+824928, e1, ze, zf, zg, zh)
	a = m.M
	if aE == e1 {
		f = nf
		g = b
		h = e1
		goto b
	}
	zi = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aE)
	a = m.M
	zj = *(*int32)(unsafe.Add(a, uint32(b)+4))
	zk = m.G11
	zl = m.G1
	ng = *(*int32)(unsafe.Add(a, uint32(zl)+uint32(_consts[284])))
	if zj != zk {
		goto eB
	}
	zm = m.Env.PyDict_SetItem(m, b, ng, aE)
	a = m.M
	nh = zm
eC:
	ni = 0
	if ni <= nh {
		goto eD
	}
	k = nf
	l = ni
	n = 0
	o = b
	p = aE
	goto c
eB:
	zn = m.Env.PyObject_SetItem(m, b, ng, aE)
	a = m.M
	nh = zn
	goto eC
eD:
	nj = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < nj {
		goto bz
	}
	nk = nj + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = nk
	if nk != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
bz:
	e2 = 0
	nl = 443
	c0 = m.G1
	zo = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[285])))
	zp = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[142])))
	zq = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[107])))
	zr = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[286])))
	aF = Fn11281(m, c0+824944, e2, zo, zp, zq, zr)
	a = m.M
	if aF == e2 {
		f = nl
		g = b
		h = e2
		goto b
	}
	zs = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aF)
	a = m.M
	zt = *(*int32)(unsafe.Add(a, uint32(b)+4))
	zu = m.G11
	zv = m.G1
	nm = *(*int32)(unsafe.Add(a, uint32(zv)+uint32(_consts[287])))
	if zt != zu {
		goto eE
	}
	zw = m.Env.PyDict_SetItem(m, b, nm, aF)
	a = m.M
	nn = zw
eF:
	no = 0
	if no <= nn {
		goto eG
	}
	k = nl
	l = no
	n = 0
	o = b
	p = aF
	goto c
eE:
	zx = m.Env.PyObject_SetItem(m, b, nm, aF)
	a = m.M
	nn = zx
	goto eF
eG:
	np = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < np {
		goto bA
	}
	nq = np + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = nq
	if nq != 0 {
		goto bA
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
bA:
	zy = m.G1
	zz = *(*int32)(unsafe.Add(a, uint32(zy)+uint32(_consts[287])))
	nr = m.Env.PyObject_GetItem(m, b, zz)
	a = m.M
	if nr != 0 {
		bh = nr
		goto bB
	}
	zA = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	zB = *(*int32)(unsafe.Add(a, uint32(zA)+uint32(_consts[287])))
	ns = Fn11283(m, zB)
	a = m.M
	if ns != 0 {
		bh = ns
		goto bB
	}
	aG = 447
	aH = 0
	aI = b
	goto l
bB:
	zC = *(*int32)(unsafe.Add(a, uint32(b)+4))
	zD = m.G11
	zE = m.G1
	nt = *(*int32)(unsafe.Add(a, uint32(zE)+uint32(_consts[288])))
	if zC != zD {
		goto eH
	}
	zF = m.Env.PyDict_SetItem(m, b, nt, bh)
	a = m.M
	nu = zF
eI:
	nv = 0
	if nv <= nu {
		goto eJ
	}
	k = 447
	l = 0
	n = nv
	o = b
	p = bh
	goto c
eH:
	zG = m.Env.PyObject_SetItem(m, b, nt, bh)
	a = m.M
	nu = zG
	goto eI
eJ:
	nw = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < nw {
		goto bC
	}
	nx = nw + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = nx
	if nx != 0 {
		goto bC
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
bC:
	e3 = 0
	e4 = 449
	c1 = m.G1
	zH = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[289])))
	zI = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[142])))
	zJ = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[107])))
	zK = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[290])))
	bR = Fn11281(m, c1+824960, e3, zH, zI, zJ, zK)
	a = m.M
	if bR == e3 {
		f = e4
		g = b
		h = e3
		goto b
	}
	zL = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = bR
	ny = 0
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = ny
	zM = m.G1
	zN = *(*int32)(unsafe.Add(a, uint32(zM)+uint32(_consts[227])))
	bi = Fn11284(m, zN, c+52, -2147483647)
	a = m.M
	nz = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < nz {
		goto bD
	}
	nA = nz + -1
	*(*int32)(unsafe.Add(a, uint32(bR))) = nA
	if nA != 0 {
		goto bD
	}
	m.Env.X_Py_Dealloc(m, bR)
	a = m.M
bD:
	if bi == 0 {
		f = e4
		g = b
		h = ny
		goto b
	}
	zO = *(*int32)(unsafe.Add(a, uint32(b)+4))
	zP = m.G11
	zQ = m.G1
	nB = *(*int32)(unsafe.Add(a, uint32(zQ)+uint32(_consts[291])))
	if zO != zP {
		goto eK
	}
	zR = m.Env.PyDict_SetItem(m, b, nB, bi)
	a = m.M
	nC = zR
eL:
	nD = 0
	if nD <= nC {
		goto eM
	}
	k = e4
	l = nD
	n = 0
	o = b
	p = bi
	goto c
eK:
	zS = m.Env.PyObject_SetItem(m, b, nB, bi)
	a = m.M
	nC = zS
	goto eL
eM:
	nE = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < nE {
		goto bE
	}
	nF = nE + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = nF
	if nF != 0 {
		goto bE
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
bE:
	nG = m.G1
	zT = *(*int32)(unsafe.Add(a, uint32(nG)+uint32(_consts[110])))
	zU = *(*int32)(unsafe.Add(a, uint32(nG)+uint32(_consts[139])))
	nH = 207
	zV = m.G8
	bj = Fn11285(m, zV, zU, zT, b)
	a = m.M
	if bj == 0 {
		aG = nH
		aH = 0
		aI = b
		goto l
	}
	zW = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bj)
	a = m.M
	nI = 0
	nJ = m.G1
	zX = *(*int32)(unsafe.Add(a, uint32(nJ)+uint32(_consts[107])))
	zY = *(*int32)(unsafe.Add(a, uint32(nJ)+uint32(_consts[139])))
	zZ = m.Env.PyDict_SetItem(m, zX, zY, bj)
	a = m.M
	if !(nI <= zZ) {
		k = nH
		l = nI
		n = 0
		o = b
		p = bj
		goto c
	}
	nK = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < nK {
		goto bF
	}
	nL = nK + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = nL
	if nL != 0 {
		goto bF
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
bF:
	nM = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < nM {
		goto bG
	}
	nN = nM + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = nN
	if nN != 0 {
		goto bG
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
bG:
	N = m.Env.PyDict_New(m)
	a = m.M
	if N == 0 {
		goto e
	}
	nO = 0
	do = 1
	nP = m.G1
	z0 = *(*int32)(unsafe.Add(a, uint32(nP)+uint32(_consts[292])))
	z1 = *(*int32)(unsafe.Add(a, uint32(nP)+uint32(_consts[293])))
	z2 = m.Env.PyDict_SetItem(m, N, z0, z1)
	a = m.M
	if z2 < nO {
		f = do
		g = N
		h = nO
		goto b
	}
	nQ = 0
	nR = m.G1
	z3 = *(*int32)(unsafe.Add(a, uint32(nR)+uint32(_consts[294])))
	z4 = *(*int32)(unsafe.Add(a, uint32(nR)+uint32(_consts[295])))
	z5 = m.Env.PyDict_SetItem(m, N, z3, z4)
	a = m.M
	if z5 < nQ {
		f = do
		g = N
		h = nQ
		goto b
	}
	nS = 0
	nT = m.G1
	z6 = *(*int32)(unsafe.Add(a, uint32(nT)+uint32(_consts[296])))
	z7 = *(*int32)(unsafe.Add(a, uint32(nT)+uint32(_consts[297])))
	z8 = m.Env.PyDict_SetItem(m, N, z6, z7)
	a = m.M
	if z8 < nS {
		f = do
		g = N
		h = nS
		goto b
	}
	nU = 0
	nV = m.G1
	z9 = *(*int32)(unsafe.Add(a, uint32(nV)+uint32(_consts[107])))
	Aa = *(*int32)(unsafe.Add(a, uint32(nV)+uint32(_consts[298])))
	Ab = m.Env.PyDict_SetItem(m, z9, Aa, N)
	a = m.M
	if Ab < nU {
		f = do
		g = N
		h = nU
		goto b
	}
	nW = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < nW {
		goto h
	}
	nX = nW + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = nX
	if nX != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	goto h
bT:
	Aj = m.Env.PyErr_Occurred(m)
	a = m.M
	if Aj != 0 {
		goto h
	}
	Ak = m.G1
	Al = m.G3
	Am = *(*int32)(unsafe.Add(a, uint32(Al)))
	m.Env.PyErr_SetString(m, Am, Ak+43678)
	a = m.M
	goto h
bR:
	oX = 0
	goto bS
}
